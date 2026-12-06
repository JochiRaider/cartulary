package reference_data

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"io"
	"slices"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/JochiRaider/cartulary/internal/gen/contractreferencepacks"
	"github.com/JochiRaider/cartulary/internal/modules/reference_data/contractadmission"
	"github.com/JochiRaider/cartulary/internal/modules/reference_data/internal/packformat"
	"github.com/JochiRaider/cartulary/internal/modules/reference_data/internal/packstate"
	"github.com/JochiRaider/cartulary/internal/platform/canonicaljson"
	"github.com/JochiRaider/cartulary/internal/platform/postgres/dbport"
)

type builtinRelease struct {
	SchemaID            string        `json:"schema_id"`
	ReleaseID           string        `json:"application_release_id"`
	SourceProfileSHA256 string        `json:"source_profile_sha256"`
	Packs               []builtinPack `json:"packs"`
}

// builtinPack is one Base registry of the compiled release. Its binding is
// admitted once from its canonical bytes, which are also the bytes retained
// as the release binding.
type builtinPack struct {
	Binding          packformat.BuiltinReleaseBinding `json:"-"`
	Members          map[string]string                `json:"members"`
	canonicalBinding []byte
}

const builtinReleaseSchemaID = "cartulary.reference_pack_builtin_release.v1"

type builtinSource map[string]string

func (s builtinSource) Open(_ context.Context, path string) (io.ReadCloser, error) {
	value, ok := s[path]
	if !ok {
		return nil, errors.New("missing built-in release member")
	}
	return io.NopCloser(strings.NewReader(value)), nil
}

type builtinRows []packformat.ContentRow

func (s *builtinRows) Append(_ context.Context, row packformat.ContentRow) error {
	*s = append(*s, row)
	return nil
}

func releaseArtifact(name string) ([]byte, error) {
	for _, artifact := range contractreferencepacks.Artifacts {
		if artifact.Path == "contracts/reference-packs/builtins/"+name {
			return []byte(artifact.JSON), nil
		}
	}
	return nil, errors.New("reference pack: application release binding absent")
}

// loadBuiltinRelease decodes the compiled release and verifies every Base
// registry it carries.
func loadBuiltinRelease(ctx context.Context) (builtinRelease, []preparedVersion, error) {
	data, err := releaseArtifact("release.v3.json")
	if err != nil {
		return builtinRelease{}, nil, err
	}
	release, err := decodeBuiltinRelease(data)
	if err != nil {
		return release, nil, err
	}
	source, err := releaseArtifact("source-profile.v2.json")
	if err != nil || packformat.Digest(source) != release.SourceProfileSHA256 {
		return release, nil, errors.New("reference pack: source-profile binding mismatch")
	}
	prepared := []preparedVersion{}
	for _, pack := range release.Packs {
		content, rows, err := verifyBuiltinPack(ctx, pack, release.SourceProfileSHA256)
		if err != nil {
			return release, nil, err
		}
		prepared = append(prepared, preparedVersion{Content: content, Rows: rows})
	}
	return release, prepared, nil
}

// decodeBuiltinRelease admits the release document once: its closed outer
// shape, each package's strict canonical binding, and exactly the mandatory
// registries in publication order.
func decodeBuiltinRelease(data []byte) (builtinRelease, error) {
	var release builtinRelease
	value, err := canonicaljson.DecodeStrict(data)
	if err != nil {
		return release, err
	}
	object, ok := value.(map[string]any)
	if !ok || len(object) != 4 || object["schema_id"] == nil || object["application_release_id"] == nil || object["source_profile_sha256"] == nil || object["packs"] == nil {
		return release, errors.New("reference pack: invalid Base package shape")
	}
	packages, ok := object["packs"].([]any)
	if !ok {
		return release, errors.New("reference pack: invalid Base package list")
	}
	bindings := make([]builtinPack, 0, len(packages))
	for _, value := range packages {
		p, ok := value.(map[string]any)
		if !ok || len(p) != 2 || p["binding"] == nil || p["members"] == nil {
			return release, errors.New("reference pack: invalid Base package member")
		}
		canonical, err := canonicaljson.Marshal(p["binding"])
		if err != nil {
			return release, err
		}
		binding, err := packformat.DecodeBuiltinReleaseBinding(canonical)
		if err != nil {
			return release, err
		}
		bindings = append(bindings, builtinPack{Binding: binding, canonicalBinding: canonical})
	}
	if err := json.Unmarshal(data, &release); err != nil {
		return release, err
	}
	if release.SchemaID != builtinReleaseSchemaID || release.ReleaseID == "" || len(release.Packs) != len(mandatoryRegistryKeys) || len(bindings) != len(release.Packs) {
		return release, errors.New("reference pack: incomplete Base release")
	}
	for i := range release.Packs {
		if bindings[i].Binding.Key != mandatoryRegistryKeys[i] {
			return release, errors.New("reference pack: unexpected Base registry")
		}
		release.Packs[i].Binding, release.Packs[i].canonicalBinding = bindings[i].Binding, bindings[i].canonicalBinding
	}
	return release, nil
}

// verifyBuiltinPack verifies one Base registry against its release binding:
// manifest, digests, inventory, notices and complete content.
func verifyBuiltinPack(ctx context.Context, pack builtinPack, sourceProfileSHA256 string) (*verifiedContent, builtinRows, error) {
	binding := pack.Binding
	manifestBytes := []byte(pack.Members["manifest.json"])
	manifest, err := packformat.PackagedBuiltin.DecodeManifest(manifestBytes)
	if err != nil {
		return nil, nil, err
	}
	payloadSHA, err := packformat.PayloadDigest(manifest.Files)
	if err != nil || !binding.Matches(manifest, packformat.Digest(manifestBytes), payloadSHA) || manifest.SourceProfileSHA256 != sourceProfileSHA256 {
		return nil, nil, errors.New("reference pack: Base release digest mismatch")
	}
	inventory := packformat.Inventory{}
	for path, data := range pack.Members {
		inventory[path] = packformat.Member{Path: path, Size: int64(len(data)), SHA256: packformat.Digest([]byte(data))}
	}
	if err := packformat.ValidateInventory(manifest, inventory, false); err != nil {
		return nil, nil, err
	}
	for _, file := range manifest.Files {
		if file.Role == "notice" {
			if err := packformat.ValidateNotice([]byte(pack.Members[file.Path])); err != nil {
				return nil, nil, err
			}
		}
	}
	var rows builtinRows
	if err := packformat.ValidateContent(ctx, manifest, builtinSource(pack.Members), &rows); err != nil {
		return nil, nil, err
	}
	if len(rows) == 0 {
		return nil, nil, errors.New("reference pack: empty Base registry")
	}
	return &verifiedContent{Manifest: manifest, ManifestBytes: manifestBytes, ManifestSHA256: binding.ManifestSHA256, PayloadSHA256: binding.PayloadSHA256, Inventory: inventory}, rows, nil
}

// ReconcileBaseRelease runs before readiness in every deployment profile. Its
// input is release-bound canonical content, never runtime-generated empty packs.
type BaseReleaseOptions struct {
	Observer       OperationObserver
	Finalizer      ActionFinalizer
	ProfileClaimed bool
	ClockTrusted   bool
	Limits         Limits
}

// baseReconciliation is one startup reconciliation: the decoded release, the
// objects staged for it, and the state captured before its transaction.
type baseReconciliation struct {
	pool        dbport.DB
	storage     ArtifactStorage
	release     builtinRelease
	prepared    []preparedVersion
	capture     reconciliationCapture
	operationID uuid.UUID
	claimed     bool
	at          time.Time
	frozen      []byte
	created     []StorageRef
	leases      []io.Closer
}

func ReconcileBaseRelease(ctx context.Context, pool dbport.DB, storage ArtifactStorage, options BaseReleaseOptions, at time.Time) (resultErr error) {
	ctx, end := observeReferenceOperation(ctx, options.Observer, "reference_pack.reconcile")
	defer func() { end(referenceOutcome(resultErr)) }()
	if pool == nil || storage == nil || options.Finalizer == nil || at.IsZero() {
		return errors.New("reference pack: incomplete Base startup dependencies")
	}
	if err := contractadmission.Validate(ctx, pool); err != nil {
		return err
	}
	if err := options.Limits.Validate(); err != nil {
		return err
	}
	ctx, cancel := context.WithTimeout(ctx, options.Limits.verificationTimeout())
	defer cancel()
	release, prepared, err := loadBuiltinRelease(ctx)
	if err != nil {
		return err
	}
	r := &baseReconciliation{pool: pool, storage: storage, release: release, prepared: prepared, operationID: uuid.New(), claimed: options.ProfileClaimed, at: at}
	archive := options.Limits.verificationArchiveLimits()
	if r.capture, err = inspectReconciliation(ctx, pool, storage); err != nil {
		return err
	}
	if r.frozen, err = canonicaljson.Marshal(map[string]any{"schema_id": packformat.ReconciliationSchemaID, "pack_contract_version": packformat.ContractID, "application_release_id": release.ReleaseID, "profile_claimed": r.claimed, "clock_trusted": options.ClockTrusted, "max_verification_seconds": options.Limits.ReferencePacks.MaxVerificationSeconds, "max_container_bytes": archive.ContainerBytes, "max_extracted_bytes": archive.ExtractedBytes, "max_compression_ratio": archive.CompressionRatio, "max_members": archive.Members}); err != nil {
		return err
	}
	defer func() {
		for _, lease := range r.leases {
			_ = lease.Close()
		}
	}()
	commitStarted := false
	defer func() {
		if resultErr != nil && !commitStarted {
			for _, ref := range r.created {
				resultErr = errors.Join(resultErr, storage.RemovePublished(ref))
			}
		}
	}()
	if err := r.stageObjects(ctx); err != nil {
		return err
	}
	// Objects survive an uncertain commit. Unreferenced objects are reclaimed
	// only by owner collection after checking all retained reference families.
	tx, err := pool.BeginTx(ctx, pgx.TxOptions{})
	if err != nil {
		return err
	}
	defer rollbackTx(ctx, tx)
	outcome, err := r.publishTx(ctx, tx)
	if err != nil {
		return err
	}
	commitStarted = true
	return options.Finalizer.FinalizeReferencePackAction(ctx, tx, func(proofCtx context.Context) (bool, error) {
		var committed bool
		err := pool.QueryRow(proofCtx, `SELECT EXISTS(SELECT 1 FROM reference_pack_operations WHERE operation_id=$1 AND kind='reconcile' AND actor_kind='application_release' AND terminal_at IS NOT NULL AND frozen_input=$2 AND final_outcome=$3)`, r.operationID, r.frozen, outcome).Scan(&committed)
		return committed, err
	})
}

// stageObjects builds each Base envelope and publishes the objects of every
// version that is not yet retained. A retained version must still be available.
func (r *baseReconciliation) stageObjects(ctx context.Context) error {
	for i := range r.prepared {
		p := &r.prepared[i]
		p.Envelope = builtinEnvelope(r.operationID, p.Content, r.at)
		var exists bool
		if err := r.pool.QueryRow(ctx, `SELECT EXISTS(SELECT 1 FROM reference_pack_versions WHERE pack_key=$1 AND pack_version=$2)`, p.Content.Manifest.Key, p.Content.Manifest.Version).Scan(&exists); err != nil {
			return err
		}
		if exists {
			repository := &canonicalRepository{pool: r.pool, storage: r.storage}
			if err := repository.requireAvailable(ctx, "", provenanceFor("", p.Content.Manifest, p.Envelope)); err != nil {
				return err
			}
			continue
		}
		pack := r.release.Packs[i]
		paths := make([]string, 0, len(pack.Members))
		for path := range pack.Members {
			paths = append(paths, path)
		}
		slices.Sort(paths)
		for _, path := range paths {
			data := pack.Members[path]
			digest := packformat.Digest([]byte(data))
			ref, lease, err := r.storage.PublishStream(ctx, digest, int64(len(data)), strings.NewReader(data))
			if err != nil {
				return err
			}
			r.leases = append(r.leases, lease)
			r.created = append(r.created, ref)
			p.Objects = append(p.Objects, preparedObject{ID: uuid.New(), Path: path, Digest: digest, Size: int64(len(data)), Reference: ref})
		}
	}
	return nil
}

// publishTx records the reconciliation in one transaction and returns its
// final outcome: it locks every key, publishes the Base versions, selects the
// effective set and attests every change.
func (r *baseReconciliation) publishTx(ctx context.Context, tx pgx.Tx) ([]byte, error) {
	if err := lockByteRetentionTx(ctx, tx, false); err != nil {
		return nil, err
	}
	for _, profile := range packformat.Profiles() {
		if _, err := tx.Exec(ctx, `INSERT INTO reference_pack_key_state(pack_key) VALUES($1) ON CONFLICT DO NOTHING`, profile.Key); err != nil {
			return nil, err
		}
		if err := lockKeyStateTx(ctx, tx, profile.Key); err != nil {
			return nil, err
		}
	}
	var currentID *string
	// Establish the singleton in the same transaction as the first usable Base
	// set. A freshly migrated or reset recovery target has no retained pack state.
	inserted, err := tx.Exec(ctx, `INSERT INTO reference_pack_current_set(singleton,revision,configuration_sha256) VALUES(true,1,repeat('0',64)) ON CONFLICT DO NOTHING`)
	if err != nil {
		return nil, err
	}
	var currentRevision int64
	if err := tx.QueryRow(ctx, `SELECT pack_set_id,revision FROM reference_pack_current_set WHERE singleton FOR UPDATE`).Scan(&currentID, &currentRevision); err != nil {
		return nil, err
	}
	if err := r.capture.guard(ctx, tx, inserted.RowsAffected() == 1, currentRevision); err != nil {
		return nil, err
	}
	if _, err := tx.Exec(ctx, `INSERT INTO reference_pack_operations(operation_id,kind,actor_kind,admitted_at,frozen_input) VALUES($1,'reconcile','application_release',$2,$3)`, r.operationID, r.at, r.frozen); err != nil {
		return nil, err
	}
	for _, key := range mandatoryRegistryKeys {
		if _, err := tx.Exec(ctx, `INSERT INTO reference_pack_registry_usage(pack_key,revision) VALUES($1,1) ON CONFLICT DO NOTHING`, key); err != nil {
			return nil, err
		}
	}
	base, err := r.publishVersionsTx(ctx, tx)
	if err != nil {
		return nil, err
	}
	previousSet := ""
	if currentID != nil {
		previousSet = *currentID
	}
	set, effective, err := r.selectSetTx(ctx, tx, base, previousSet)
	if err != nil {
		return nil, err
	}
	if err := r.attestTx(ctx, tx, effective, previousSet, set.ID); err != nil {
		return nil, err
	}
	if _, err := tx.Exec(ctx, `UPDATE reference_pack_current_set SET application_release_id=$1,profile_claimed=$2,configuration_sha256=$3,revision=revision+CASE WHEN configuration_sha256<>$3 THEN 1 ELSE 0 END WHERE singleton`, r.release.ReleaseID, r.claimed, packformat.Digest(r.frozen)); err != nil {
		return nil, err
	}
	outcome, err := canonicaljson.Marshal(map[string]any{"pack_set_id": set.ID})
	if err != nil {
		return nil, err
	}
	if _, err := tx.Exec(ctx, `UPDATE reference_pack_operations SET terminal_at=$2,final_outcome=$3 WHERE operation_id=$1`, r.operationID, r.at, outcome); err != nil {
		return nil, err
	}
	return outcome, nil
}

// publishVersionsTx publishes each Base version that has no envelope yet,
// checks retained ones against the release, and retains the release binding.
func (r *baseReconciliation) publishVersionsTx(ctx context.Context, tx pgx.Tx) ([]packstate.Version, error) {
	base := []packstate.Version{}
	for i, p := range r.prepared {
		var previous *string
		err := tx.QueryRow(ctx, `SELECT current_envelope_id FROM reference_pack_candidates WHERE pack_key=$1 AND pack_version=$2`, p.Content.Manifest.Key, p.Content.Manifest.Version).Scan(&previous)
		if err != nil && !errors.Is(err, pgx.ErrNoRows) {
			return nil, err
		}
		if previous == nil {
			builder, err := newIndexBuilderTx(ctx, tx, r.operationID, p.Content.Manifest, p.Content.ManifestSHA256, p.Content.PayloadSHA256)
			if err != nil {
				return nil, err
			}
			for _, row := range p.Rows {
				if err := builder.Append(ctx, row); err != nil {
					return nil, err
				}
			}
			p.IndexID, err = builder.Complete(ctx)
			if err != nil {
				return nil, err
			}
			id, err := publishVersionTx(ctx, tx, p, r.operationID, nil)
			if err != nil {
				return nil, err
			}
			previous = &id
		} else {
			var manifest, payload string
			if err := tx.QueryRow(ctx, `SELECT manifest_sha256,payload_sha256 FROM reference_pack_versions WHERE pack_key=$1 AND pack_version=$2`, p.Content.Manifest.Key, p.Content.Manifest.Version).Scan(&manifest, &payload); err != nil {
				return nil, err
			}
			if manifest != p.Content.ManifestSHA256 || payload != p.Content.PayloadSHA256 {
				return nil, errors.New("reference pack: retained Base binding collision")
			}
		}
		m := p.Content.Manifest
		base = append(base, packstate.Version{Member: packformat.SetMember(memberFor(p.Content)), Manifest: m, Health: packstate.Available, Builtin: true, Envelope: &packstate.Envelope{ID: *previous, VerifiedAt: r.at}})
		binding := r.release.Packs[i].canonicalBinding
		if _, err := tx.Exec(ctx, `INSERT INTO reference_pack_release_bindings(application_release_id,pack_key,pack_version,canonical_binding) VALUES($1,$2,$3,$4) ON CONFLICT DO NOTHING`, r.release.ReleaseID, m.Key, m.Version, binding); err != nil {
			return nil, err
		}
		var retained []byte
		if err := tx.QueryRow(ctx, `SELECT canonical_binding FROM reference_pack_release_bindings WHERE application_release_id=$1 AND pack_key=$2 AND pack_version=$3`, r.release.ReleaseID, m.Key, m.Version).Scan(&retained); err != nil {
			return nil, err
		}
		if !bytes.Equal(binding, retained) {
			return nil, errors.New("reference pack: retained release binding collision")
		}
	}
	return base, nil
}

// selectSetTx records the captured health changes, resolves the effective
// set over the Base versions and publishes it with its consequences.
func (r *baseReconciliation) selectSetTx(ctx context.Context, tx pgx.Tx, base []packstate.Version, previousSet string) (PackSet, []packstate.Version, error) {
	selected := []packstate.Version{}
	previous := make([]packstate.Version, 0, len(r.capture.versions))
	for _, inspected := range r.capture.versions {
		version := inspected.state
		previous = append(previous, version)
		if inspected.code != "" {
			if _, err := tx.Exec(ctx, `UPDATE reference_pack_candidates SET health=$3,last_failure_code=$4,missing_reason=$5 WHERE pack_key=$1 AND pack_version=$2`, version.Member.Key, version.Member.Version, version.Health, inspected.code, version.MissingReason); err != nil {
				return PackSet{}, nil, err
			}
			if err := bumpKeyRevisionTx(ctx, tx, version.Member.Key); err != nil {
				return PackSet{}, nil, err
			}
		}
		// Current-release built-ins replace old built-ins. Imported healthy
		// required registries remain effective when the profile is claimed.
		if r.claimed && !version.Builtin {
			selected = append(selected, version)
		}
	}
	effective, _, err := packstate.ResolveEffectiveSet(selected, base)
	if err != nil {
		return PackSet{}, nil, err
	}
	members := make([]PackSetMember, 0, len(effective))
	for _, version := range effective {
		members = append(members, PackSetMember(version.Member))
	}
	set, err := publishSetTx(ctx, tx, members, r.operationID)
	if err != nil {
		return PackSet{}, nil, err
	}
	if !r.claimed {
		if _, err := tx.Exec(ctx, `UPDATE reference_pack_candidates SET fallback_from_version=NULL WHERE fallback_from_version IS NOT NULL`); err != nil {
			return PackSet{}, nil, err
		}
	}
	if err := publishSelectionConsequencesTx(ctx, tx, r.operationID, previousSet, set.ID, previous, effective, r.at, r.claimed); err != nil {
		return PackSet{}, nil, err
	}
	return set, effective, nil
}

// attestTx attests each invalidated payload, each import that left the
// effective set, and each Base version of the release.
func (r *baseReconciliation) attestTx(ctx context.Context, tx pgx.Tx, effective []packstate.Version, previousSet, setID string) error {
	for _, inspected := range r.capture.versions {
		if inspected.code != "" {
			member := inspected.state.Member
			if _, err := appendPackAttestationTx(ctx, tx, attestationInput{Operation: r.operationID, Key: member.Key, Version: member.Version, Kind: "payload_invalidation", Result: "failed", At: r.at, PreviousSet: previousSet, ResultingSet: &setID}); err != nil {
				return err
			}
		}
		if !inspected.state.Builtin && !slices.ContainsFunc(effective, func(v packstate.Version) bool { return v.Member == inspected.state.Member }) {
			member := inspected.state.Member
			if _, err := appendPackAttestationTx(ctx, tx, attestationInput{Operation: r.operationID, Key: member.Key, Version: member.Version, Kind: "profile_reconciliation", Result: "succeeded", At: r.at, PreviousSet: previousSet, ResultingSet: &setID}); err != nil {
				return err
			}
		}
	}
	for _, p := range r.prepared {
		if _, err := appendPackAttestationTx(ctx, tx, attestationInput{Operation: r.operationID, Key: p.Content.Manifest.Key, Version: p.Content.Manifest.Version, Kind: "profile_reconciliation", Result: "succeeded", At: r.at, PreviousSet: previousSet, ResultingSet: &setID}); err != nil {
			return err
		}
	}
	return nil
}

func memberFor(content *verifiedContent) PackSetMember {
	m := content.Manifest
	return PackSetMember{Key: m.Key, Version: m.Version, ManifestSHA256: content.ManifestSHA256, PayloadSHA256: content.PayloadSHA256, Contract: m.Contract, ProfileID: m.ProfileID, ProfileVersion: m.ProfileVersion}
}
