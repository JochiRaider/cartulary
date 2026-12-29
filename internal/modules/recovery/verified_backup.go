package recovery

import (
	"bytes"
	"context"
	"fmt"
	"io"

	"github.com/JochiRaider/cartulary/internal/platform/recoverystate"
)

const (
	maxIntegrityManifestBytes    = 32 << 20
	maxGraphRestoreArtifactBytes = 1 << 20
)

// VerifiedBackup is one backup set as a single verification pass read it from
// one backup storage: its decoded manifests, and the proof of every artifact
// and object member as that pass found them stored. Generation identity,
// restore admission, restore and export take this value in place of reading
// the backup again. What they read afterwards comes from the same storage
// under these proofs, so bytes that changed after the pass fail the read.
type VerifiedBackup struct {
	backupSet      BackupSet
	service        *restoreService
	generation     *recoveryGeneration
	integrity      BackupIntegrityManifest
	integrityProof BackupArtifactStreamProof
	// listed holds the integrity manifest's proofs by logical reference, and
	// artifacts the envelope each of them was read from.
	listed       map[string]ArtifactProof
	artifacts    map[string]BackupArtifactStreamProof
	graph        graphProjectionRestoreArtifacts
	postgres     PostgresSnapshotArtifact
	objects      ObjectStoreBackupManifest
	objectProofs map[string]BackupArtifactStreamProof
}

// verifyBackup reads a backup set once: every manifest, table unit and object
// member is authenticated against the digests that chain from backup metadata.
func verifyBackup(
	ctx context.Context,
	storage BackupStorage,
	stateCatalog *recoverystate.Catalog,
	extensions *ExtensionBackupCatalog,
	release MigrationPosition,
	backupSet BackupSet,
) (*VerifiedBackup, error) {
	verified, err := openBackup(storage, stateCatalog, extensions, release, backupSet)
	if err != nil {
		return nil, err
	}
	if err := verified.readManifests(ctx); err != nil {
		return nil, err
	}
	if err := verified.readBodies(ctx); err != nil {
		return nil, err
	}
	return verified, nil
}

// readBackupGeneration reads the integrity manifest alone and returns the
// Recovery generation that admits it. It proves nothing else about the backup.
func readBackupGeneration(
	ctx context.Context,
	storage BackupStorage,
	stateCatalog *recoverystate.Catalog,
	extensions *ExtensionBackupCatalog,
	release MigrationPosition,
	backupSet BackupSet,
) (RecoveryGenerationIdentity, error) {
	verified, err := openBackup(storage, stateCatalog, extensions, release, backupSet)
	if err != nil {
		return RecoveryGenerationIdentity{}, err
	}
	if err := verified.readIntegrity(ctx); err != nil {
		return RecoveryGenerationIdentity{}, err
	}
	return verified.generation.identity(), nil
}

func openBackup(
	storage BackupStorage,
	stateCatalog *recoverystate.Catalog,
	extensions *ExtensionBackupCatalog,
	release MigrationPosition,
	backupSet BackupSet,
) (*VerifiedBackup, error) {
	if stateCatalog == nil {
		return nil, fmt.Errorf("%w: current recovery-state catalog is required", ErrInvalidBackup)
	}
	streaming, err := RequireStreamingBackupStorage(storage)
	if err != nil {
		return nil, err
	}
	service, err := newRestoreService(streaming, stateCatalog, extensions, release)
	if err != nil {
		return nil, err
	}
	return &VerifiedBackup{backupSet: backupSet.clone(), service: service}, nil
}

// BackupSet returns the metadata the backup was verified against.
func (verified *VerifiedBackup) BackupSet() BackupSet {
	return verified.backupSet.clone()
}

// GenerationIdentity names the Recovery generation that admits the backup.
func (verified *VerifiedBackup) GenerationIdentity() RecoveryGenerationIdentity {
	return verified.generation.identity()
}

func (verified *VerifiedBackup) evidence() restoreVerificationEvidence {
	return restoreVerificationEvidence{
		ManifestSHA256:        verified.integrity.ManifestSHA256,
		RestoredObjectCount:   int64(len(verified.objects.Objects)),
		GraphRestoreArtifacts: verified.graph,
		stateCatalog:          verified.generation.stateCatalog,
		codecRegistrySHA256:   verified.generation.codecRegistrySHA256,
	}
}

// envelopes lists every stored envelope of the backup by its storage key: the
// integrity manifest, each artifact it lists and each object member.
func (verified *VerifiedBackup) envelopes() (map[string]BackupArtifactStreamProof, error) {
	envelopes := make(map[string]BackupArtifactStreamProof, 1+len(verified.artifacts)+len(verified.objectProofs))
	add := func(proof BackupArtifactStreamProof) error {
		if _, duplicate := envelopes[proof.EnvelopeRef]; duplicate {
			return ErrInvalidTransfer
		}
		envelopes[proof.EnvelopeRef] = proof
		return nil
	}
	if err := add(verified.integrityProof); err != nil {
		return nil, err
	}
	for _, proofs := range []map[string]BackupArtifactStreamProof{verified.artifacts, verified.objectProofs} {
		for _, proof := range proofs {
			if err := add(proof); err != nil {
				return nil, err
			}
		}
	}
	return envelopes, nil
}

func (verified *VerifiedBackup) readIntegrity(ctx context.Context) error {
	backupSet := verified.backupSet
	if err := validateMetadataKey(backupSet.IntegrityManifestKey); err != nil {
		return err
	}
	if backupSet.IntegrityManifestSizeBytes > maxIntegrityManifestBytes {
		return fmt.Errorf("%w: integrity manifest exceeds bound", ErrInvalidBackup)
	}
	var body bytes.Buffer
	proof, err := verified.service.storage.ResolveArtifactStream(ctx, BackupArtifactIdentity{
		LogicalRef: backupSet.IntegrityManifestKey, ContentType: jsonContentType,
		PlaintextBytes: backupSet.IntegrityManifestSizeBytes, PlaintextSHA256: backupSet.IntegrityManifestSHA256,
	}, &body)
	if err != nil {
		return err
	}
	var integrity BackupIntegrityManifest
	if err := decodeBackupDocument(body.Bytes(), &integrity); err != nil {
		return fmt.Errorf("%w: decode integrity manifest: %v", ErrInvalidBackup, err)
	}
	generation, err := verified.service.validateIntegrityManifest(integrity)
	if err != nil {
		return err
	}
	if integrity.BackupSetID != backupSet.BackupSetID.String() ||
		!integrity.ConsistencyPointAt.Equal(backupSet.ConsistencyPointAt) {
		return fmt.Errorf("%w: integrity manifest does not match backup metadata", ErrInvalidBackup)
	}
	listed := make(map[string]ArtifactProof, len(integrity.Artifacts))
	for _, proof := range integrity.Artifacts {
		if _, duplicate := listed[proof.LogicalRef]; duplicate {
			return fmt.Errorf("%w: duplicate artifact proof %q", ErrInvalidBackup, proof.LogicalRef)
		}
		listed[proof.LogicalRef] = proof
	}
	verified.integrity, verified.integrityProof = integrity, proof
	verified.generation, verified.listed = generation, listed
	return nil
}

// readManifests reads the integrity manifest and the metadata artifacts it
// selects: the Graph Projection restore artifacts, the postgres snapshot and
// the object manifest. It reads no table unit and no object member.
func (verified *VerifiedBackup) readManifests(ctx context.Context) error {
	if err := verified.readIntegrity(ctx); err != nil {
		return err
	}
	verified.artifacts = make(map[string]BackupArtifactStreamProof, len(verified.listed))
	if err := verified.readGraphArtifacts(ctx); err != nil {
		return err
	}
	if err := verified.readPostgresSnapshot(ctx); err != nil {
		return err
	}
	return verified.readObjectManifest(ctx)
}

// readGraphArtifacts requires the exact Graph Projection restore artifacts of
// the generation. Artifacts of another generation are refused unread.
func (verified *VerifiedBackup) readGraphArtifacts(ctx context.Context) error {
	registryProof, bindingProof, err := graphRestoreProofs(verified.generation, verified.listed)
	if err != nil {
		return err
	}
	registryBody, err := verified.resolveListedJSON(ctx, registryProof, maxGraphRestoreArtifactBytes)
	if err != nil {
		return err
	}
	bindingBody, err := verified.resolveListedJSON(ctx, bindingProof, maxGraphRestoreArtifactBytes)
	if err != nil {
		return err
	}
	verified.graph, err = graphRestoreArtifacts(verified.generation, registryProof, bindingProof, registryBody, bindingBody)
	return err
}

func (verified *VerifiedBackup) readPostgresSnapshot(ctx context.Context) error {
	backupSet := verified.backupSet
	proof, err := verified.selectedArtifact(
		"postgres", verified.integrity.PostgresSnapshotRef, PostgresSnapshotArtifactV3SchemaID,
		backupSet.PostgresArtifactKey, backupSet.PostgresArtifactSizeBytes, backupSet.PostgresArtifactSHA256,
	)
	if err != nil {
		return err
	}
	body, err := verified.resolveListedJSON(ctx, proof, maxPostgresSnapshotMetadataBytes)
	if err != nil {
		return err
	}
	if err := decodePostgresSnapshot(body, &verified.postgres); err != nil {
		return fmt.Errorf("%w: decode postgres snapshot: %v", ErrInvalidBackup, err)
	}
	return verified.service.validatePostgresArtifact(verified.integrity, verified.generation, verified.postgres, verified.listed)
}

func (verified *VerifiedBackup) readObjectManifest(ctx context.Context) error {
	backupSet := verified.backupSet
	proof, err := verified.selectedArtifact(
		"object", verified.integrity.ObjectStoreManifestRef, ObjectStoreBackupManifestV2SchemaID,
		backupSet.ObjectStoreArtifactKey, backupSet.ObjectStoreArtifactSizeBytes, backupSet.ObjectStoreArtifactSHA256,
	)
	if err != nil {
		return err
	}
	body, err := verified.resolveListedJSON(ctx, proof, maxObjectManifestBytes)
	if err != nil {
		return err
	}
	if err := decodeBackupDocument(body, &verified.objects); err != nil {
		return fmt.Errorf("%w: decode object manifest: %v", ErrInvalidBackup, err)
	}
	return verified.service.validateObjectManifest(verified.integrity, verified.generation, verified.objects)
}

// readBodies reads every artifact readManifests left unread, which is each
// table unit and the object summary, and then each object member.
func (verified *VerifiedBackup) readBodies(ctx context.Context) error {
	for _, listed := range verified.integrity.Artifacts {
		if _, read := verified.artifacts[listed.LogicalRef]; read {
			continue
		}
		if err := verified.resolveListed(ctx, listed, io.Discard); err != nil {
			return err
		}
	}
	verified.objectProofs = make(map[string]BackupArtifactStreamProof, len(verified.objects.Objects))
	for _, object := range verified.objects.Objects {
		// The object manifest records no envelope digest for a member, so the
		// envelope this read found becomes the member's proof.
		proof, err := verified.service.storage.ResolveArtifactStream(ctx, BackupArtifactIdentity{
			LogicalRef: object.ArtifactRef, ContentType: object.ContentType,
			PlaintextBytes: object.PlaintextBytes, PlaintextSHA256: object.PlaintextSHA256,
		}, io.Discard)
		if err != nil {
			return fmt.Errorf("verify object %s: %w", object.ArtifactRef, err)
		}
		verified.objectProofs[object.ArtifactRef] = proof
	}
	return nil
}

// selectedArtifact returns the listed proof the integrity manifest selects,
// and requires that backup metadata records the same artifact.
func (verified *VerifiedBackup) selectedArtifact(
	name string,
	ref string,
	schemaID string,
	metadataKey string,
	metadataBytes int64,
	metadataSHA256 string,
) (ArtifactProof, error) {
	if metadataKey != ref {
		return ArtifactProof{}, fmt.Errorf("%w: %s metadata selector mismatch", ErrInvalidBackup, name)
	}
	proof, listed := verified.listed[ref]
	if !listed || proof.SchemaID != schemaID {
		return ArtifactProof{}, fmt.Errorf("%w: %s proof is missing", ErrInvalidBackup, name)
	}
	if proof.PlaintextBytes != metadataBytes || proof.PlaintextSHA256 != metadataSHA256 {
		return ArtifactProof{}, fmt.Errorf("%w: %s metadata proof mismatch", ErrInvalidBackup, name)
	}
	return proof, nil
}

// resolveListed reads one artifact the integrity manifest lists and requires
// the envelope that manifest records for it.
func (verified *VerifiedBackup) resolveListed(ctx context.Context, listed ArtifactProof, destination io.Writer) error {
	proof, err := verified.service.storage.ResolveArtifactStream(ctx, BackupArtifactIdentity{
		LogicalRef: listed.LogicalRef, ContentType: listed.ContentType,
		PlaintextBytes: listed.PlaintextBytes, PlaintextSHA256: listed.PlaintextSHA256,
	}, destination)
	if err != nil {
		return fmt.Errorf("verify artifact %s: %w", listed.LogicalRef, err)
	}
	if proof.EnvelopeRef != listed.EnvelopeRef || proof.EnvelopeSHA256 != listed.EnvelopeSHA256 {
		return fmt.Errorf("%w: artifact %s is not the envelope its integrity manifest records", ErrInvalidBackupArtifact, listed.LogicalRef)
	}
	verified.artifacts[listed.LogicalRef] = proof
	return nil
}

func (verified *VerifiedBackup) resolveListedJSON(ctx context.Context, listed ArtifactProof, maxBytes int64) ([]byte, error) {
	if listed.PlaintextBytes > maxBytes {
		return nil, fmt.Errorf("%w: JSON artifact exceeds bound", ErrInvalidBackup)
	}
	var body bytes.Buffer
	if err := verified.resolveListed(ctx, listed, &body); err != nil {
		return nil, err
	}
	return body.Bytes(), nil
}

// Restore writes the backup into target. It reads each table unit and each
// object member once more, under the proof the verification pass resolved,
// and reads nothing else from backup storage.
func (verified *VerifiedBackup) Restore(ctx context.Context, target AtomicRestoreTarget, phases PhaseReporter) error {
	if verified == nil || verified.service == nil || verified.objectProofs == nil || target == nil {
		return fmt.Errorf("%w: a verified backup and a restore target are required", ErrInvalidBackup)
	}
	service, generation, postgres := verified.service, verified.generation, verified.postgres
	return target.WithAtomicRestore(ctx, generation.stateCatalog, func(mutation RestoreMutation) error {
		if err := mutation.PreparePostgresTables(ctx, generation.stateCatalog.RequiredTableNames()); err != nil {
			return err
		}
		unitsByTable := make(map[string]PostgresUnitDescriptor, len(postgres.Units))
		for _, unit := range postgres.Units {
			unitsByTable[unit.TableName] = unit
		}
		boundTables := make(map[string]bool, len(service.extensions.bindings))
		for index, binding := range service.extensions.bindings {
			table := binding.CurrentCodec.Postgres.Mapping().TableName
			unit := unitsByTable[table]
			if err := service.restoreUnit(ctx, mutation, unit, verified.artifacts[unit.LogicalRef]); err != nil {
				return err
			}
			if err := mutation.ValidatePostgresBinding(ctx, binding, postgres.ExtensionBindingProofs[index]); err != nil {
				return err
			}
			boundTables[table] = true
		}
		for _, unit := range postgres.Units {
			if boundTables[unit.TableName] {
				continue
			}
			if err := service.restoreUnit(ctx, mutation, unit, verified.artifacts[unit.LogicalRef]); err != nil {
				return err
			}
		}
		phases.start(PhaseObjectRestore)
		for _, object := range verified.objects.Objects {
			if err := service.restoreObject(ctx, mutation, object, verified.objectProofs[object.ArtifactRef]); err != nil {
				return restoreStageFailure(RestoreStepObjectStoreRestore, err)
			}
		}
		for _, algorithmID := range RequiredRestoreAlgorithmIDs(generation.stateCatalog) {
			if err := mutation.RunCatalogAlgorithm(ctx, algorithmID); err != nil {
				return fmt.Errorf("run catalog restore algorithm %s: %w", algorithmID, err)
			}
		}
		return nil
	})
}
