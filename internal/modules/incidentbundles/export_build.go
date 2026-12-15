package incidentbundles

// Export build: the source ports, owner containers and extension state an
// export writes into its staged member scope.

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"slices"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/JochiRaider/cartulary/internal/modules/incidentbundles/artifactport"
	"github.com/JochiRaider/cartulary/internal/modules/incidentbundles/sourceport"
	"github.com/JochiRaider/cartulary/internal/modules/incidentportability"
	"github.com/JochiRaider/cartulary/internal/modules/reference_data"
	"github.com/JochiRaider/cartulary/internal/modules/stagedobjects"
)

// BlobPortability is the Incident Bundles-owned consumer port for blob data.
// Application assembly supplies the Evidence-owned implementation.
type BlobPortability interface {
	// ExportBlobFiles reads, in the export's snapshot, the blobs the bundle
	// carries and returns their copy, which runs after the snapshot commits:
	// a blob's bytes never change, and the copy checks each against the
	// digest and size the snapshot read. An absent object fails the copy as
	// missing_required_blob; any other store failure is the store's.
	ExportBlobFiles(context.Context, incidentportability.Queryer, uuid.UUID) (func(context.Context, incidentportability.MemberWriter) error, error)
	RewriteAndStageObjectBlobs(context.Context, incidentportability.MemberReader, incidentportability.MemberWriter, uuid.UUID, string) (*stagedobjects.PreparedResources, error)
}

// ArtifactReferenceSource exposes exact retained bindings in the same export
// snapshot. The source owner is responsible for its artifact identity checks.
type ArtifactReferenceSource interface {
	ReferenceBindingsTx(context.Context, pgx.Tx, uuid.UUID) ([]reference_data.SetBinding, error)
	ExportArtifactsTx(context.Context, pgx.Tx, uuid.UUID, []byte, artifactport.WriteFile) error
	PrepareArtifactImport(context.Context, artifactport.ImportRequest) (artifactport.Prepared, error)
}

// snapshotSource opens the export's read snapshot.
type snapshotSource interface {
	BeginTx(context.Context, pgx.TxOptions) (pgx.Tx, error)
}

// exportBuilder builds an export attempt's archive into the staged scope the
// attempt holds. bundleBuilder is the module's one builder; the worker holds
// it through this interface, so a test drives an attempt through publication
// and finalization as production runs it.
type exportBuilder interface {
	build(ctx context.Context, scope *stagedobjects.Scope, incidentID uuid.UUID, request exportSelection, bundleID uuid.UUID, exportedAt time.Time) (bundleArchive, error)
}

type bundleBuilder struct {
	limits             Limits
	artifactReferences ArtifactReferenceSource
	pool               snapshotSource
	blobPort           BlobPortability
	portability        portabilityCoordinator
	sourceCatalog      sourcePortCatalog
	referencePacks     reference_data.IncidentReferences
}

// exportOperationID names the staged-object operation of one export attempt.
func exportOperationID(bundleID uuid.UUID) string {
	return "incident-bundle-export:" + bundleID.String()
}

// build writes the incident's bundle members into scope, which the caller
// already holds and releases, and returns the sealed archive. The database
// reads share one snapshot, which commits before any blob bytes are copied.
func (b bundleBuilder) build(ctx context.Context, scope *stagedobjects.Scope, incidentID uuid.UUID, request exportSelection, bundleID uuid.UUID, exportedAt time.Time) (bundleArchive, error) {
	members, err := newMemberStore(exportOperationID(bundleID), scope, archiveBound{b.limits})
	if err != nil {
		return bundleArchive{}, err
	}
	incidentKey, copyBlobs, err := b.readSnapshot(ctx, members, incidentID, request)
	if err != nil {
		return bundleArchive{}, err
	}
	if err := copyBlobs(ctx, members); err != nil {
		return bundleArchive{}, verificationErrorFromPort(err)
	}
	return buildBundleArchive(ctx, manifestInput{
		BundleID:             bundleID.String(),
		IncidentID:           incidentID.String(),
		IncidentKey:          incidentKey,
		ExportedAt:           exportedAt.UTC().Format(time.RFC3339Nano),
		ReferencePackMode:    request.ReferencePackMode,
		OptionalSections:     request.OptionalSections,
		RequiredCapabilities: request.RequiredCapabilities,
	}, members)
}

// readSnapshot writes every member the export reads from the database, in
// one read-only repeatable-read snapshot, and commits it. It returns the
// incident's key and the copy of the blobs the snapshot listed. The rollback
// of a failed read runs detached, so a cancelled export still ends its
// snapshot on the server.
func (b bundleBuilder) readSnapshot(ctx context.Context, members *memberStore, incidentID uuid.UUID, request exportSelection) (string, func(context.Context, incidentportability.MemberWriter) error, error) {
	tx, err := b.pool.BeginTx(ctx, pgx.TxOptions{IsoLevel: pgx.RepeatableRead, AccessMode: pgx.ReadOnly})
	if err != nil {
		return "", nil, err
	}
	defer func() { _ = tx.Rollback(context.WithoutCancel(ctx)) }()

	actorReferences := newActorReferenceSet(actorRosterControlLimit)
	for _, port := range b.sourceCatalog.Ports() {
		err := port.Export(ctx, sourceport.ExportContext{
			Members:              members,
			Actors:               actorReferences,
			Query:                snapshotReadOnly{tx},
			IncidentID:           incidentID,
			PortableAttributions: importedAttributions{},
		})
		if err != nil {
			if port.Descriptor().FamilyID == incidentSourceFamily && errors.Is(err, pgx.ErrNoRows) {
				return "", nil, errNotFound
			}
			return "", nil, verificationErrorFromDeclaredPort(port, err)
		}
	}
	incidentJSON, err := readControl(ctx, members, "data/incident.json")
	if err != nil {
		return "", nil, err
	}
	var incidentIdentity struct {
		IncidentKey string `json:"incident_key"`
	}
	if err := json.Unmarshal(incidentJSON, &incidentIdentity); err != nil {
		return "", nil, err
	}
	incidentKey := incidentIdentity.IncidentKey
	bindings, err := b.artifactReferences.ReferenceBindingsTx(ctx, tx, incidentID)
	if err != nil {
		return "", nil, err
	}
	references, err := b.referencePacks.ExportTx(ctx, tx, incidentID, bindings)
	if err != nil {
		return "", nil, err
	}
	if _, err := members.WriteMember(ctx, "data/reference_pack_refs.json", bytes.NewReader(references)); err != nil {
		return "", nil, err
	}
	if slices.Contains(request.OptionalSections, "snapshots") {
		if err := b.artifactReferences.ExportArtifactsTx(ctx, tx, incidentID, references, boundedContainerSink(members, b.limits)); err != nil {
			return "", nil, err
		}
	}
	contentManifest, err := b.referencePacks.ExportContentTx(ctx, tx, reference_data.IncidentReferenceExportRequest{
		IncidentID: incidentID, References: references, Embed: request.ReferencePackMode == referencePackModeEmbedded,
		WriteContainer: boundedContainerSink(members, b.limits),
	})
	if err != nil {
		return "", nil, err
	}
	if contentManifest != nil {
		if _, err := members.WriteMember(ctx, reference_data.IncidentPackContentPath, bytes.NewReader(contentManifest)); err != nil {
			return "", nil, err
		}
	}
	if err := b.portability.export(ctx, tx, incidentID, members, actorReferences); err != nil {
		return "", nil, err
	}
	actors, err := b.exportActors(ctx, tx, incidentID, actorReferences)
	if err != nil {
		return "", nil, err
	}
	if _, err := members.WriteMember(ctx, "data/actors.ndjson", bytes.NewReader(actors)); err != nil {
		return "", nil, err
	}
	copyBlobs, err := b.blobPort.ExportBlobFiles(ctx, tx, incidentID)
	if err != nil {
		return "", nil, verificationErrorFromPort(err)
	}
	if err := tx.Commit(ctx); err != nil {
		return "", nil, err
	}
	return incidentKey, copyBlobs, nil
}
