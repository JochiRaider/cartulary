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
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/JochiRaider/cartulary/internal/modules/incidentbundles/artifactport"
	"github.com/JochiRaider/cartulary/internal/modules/incidentbundles/sourceport"
	"github.com/JochiRaider/cartulary/internal/modules/incidentportability"
	"github.com/JochiRaider/cartulary/internal/modules/reference_data"
	"github.com/JochiRaider/cartulary/internal/modules/stagedobjects"
)

// BlobPortability is the Incident Bundles-owned consumer port for blob data.
// Application assembly supplies the Evidence-owned implementation.
type BlobPortability interface {
	ExportBlobFiles(context.Context, incidentportability.Queryer, uuid.UUID, incidentportability.MemberWriter) error
	RewriteAndStageObjectBlobs(context.Context, incidentportability.MemberReader, incidentportability.MemberWriter, uuid.UUID, string) (*stagedobjects.PreparedResources, error)
}

// ArtifactReferenceSource exposes exact retained bindings in the same export
// snapshot. The source owner is responsible for its artifact identity checks.
type ArtifactReferenceSource interface {
	ReferenceBindingsTx(context.Context, pgx.Tx, uuid.UUID) ([]reference_data.SetBinding, error)
	ExportArtifactsTx(context.Context, pgx.Tx, uuid.UUID, []byte, artifactport.WriteFile) error
	PrepareArtifactImport(context.Context, artifactport.ImportRequest) (artifactport.Prepared, error)
}

type bundleBuilder struct {
	staging            stagedobjects.Allocator
	limits             Limits
	artifactReferences ArtifactReferenceSource
	pool               *pgxpool.Pool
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
// already holds and releases, and returns the sealed archive.
func (b bundleBuilder) build(ctx context.Context, scope *stagedobjects.Scope, incidentID uuid.UUID, request exportSelection, bundleID uuid.UUID, exportedAt time.Time) (bundleArchive, error) {
	tx, err := b.pool.BeginTx(ctx, pgx.TxOptions{IsoLevel: pgx.RepeatableRead, AccessMode: pgx.ReadOnly})
	if err != nil {
		return bundleArchive{}, err
	}
	defer func() { _ = tx.Rollback(ctx) }()

	members, err := newMemberStore(exportOperationID(bundleID), scope, b.limits)
	if err != nil {
		return bundleArchive{}, err
	}
	actorReferences := newActorReferenceSet()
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
				return bundleArchive{}, errNotFound
			}
			return bundleArchive{}, verificationErrorFromDeclaredPort(port, err)
		}
	}
	incidentJSON, err := readControl(ctx, members, "data/incident.json")
	if err != nil {
		return bundleArchive{}, err
	}
	var incidentIdentity struct {
		IncidentKey string `json:"incident_key"`
	}
	if err := json.Unmarshal(incidentJSON, &incidentIdentity); err != nil {
		return bundleArchive{}, err
	}
	incidentKey := incidentIdentity.IncidentKey
	bindings, err := b.artifactReferences.ReferenceBindingsTx(ctx, tx, incidentID)
	if err != nil {
		return bundleArchive{}, err
	}
	references, err := b.referencePacks.ExportTx(ctx, tx, incidentID, bindings)
	if err != nil {
		return bundleArchive{}, err
	}
	if _, err := members.WriteMember(ctx, "data/reference_pack_refs.json", bytes.NewReader(references)); err != nil {
		return bundleArchive{}, err
	}
	if slices.Contains(request.OptionalSections, "snapshots") {
		if err := b.artifactReferences.ExportArtifactsTx(ctx, tx, incidentID, references, boundedContainerSink(members)); err != nil {
			return bundleArchive{}, err
		}
	}
	contentManifest, err := b.referencePacks.ExportContentTx(ctx, tx, reference_data.IncidentReferenceExportRequest{
		IncidentID: incidentID, References: references, Embed: request.ReferencePackMode == referencePackModeEmbedded,
		WriteContainer: boundedContainerSink(members),
	})
	if err != nil {
		return bundleArchive{}, err
	}
	if contentManifest != nil {
		if _, err := members.WriteMember(ctx, reference_data.IncidentPackContentPath, bytes.NewReader(contentManifest)); err != nil {
			return bundleArchive{}, err
		}
	}
	if err := b.portability.export(ctx, tx, incidentID, members, actorReferences); err != nil {
		return bundleArchive{}, err
	}
	actors, err := b.exportActors(ctx, tx, incidentID, actorReferences)
	if err != nil {
		return bundleArchive{}, err
	}
	if _, err := members.WriteMember(ctx, "data/actors.ndjson", bytes.NewReader(actors)); err != nil {
		return bundleArchive{}, err
	}
	if err := b.blobPort.ExportBlobFiles(ctx, tx, incidentID, members); err != nil {
		return bundleArchive{}, verificationErrorFromPort(err)
	}
	archive, err := buildBundleArchive(ctx, manifestInput{
		BundleID:             bundleID.String(),
		IncidentID:           incidentID.String(),
		IncidentKey:          incidentKey,
		ExportedAt:           exportedAt.UTC().Format(time.RFC3339Nano),
		ReferencePackMode:    request.ReferencePackMode,
		OptionalSections:     request.OptionalSections,
		RequiredCapabilities: request.RequiredCapabilities,
	}, members)
	if err != nil {
		return bundleArchive{}, err
	}
	if err := tx.Commit(ctx); err != nil {
		return bundleArchive{}, err
	}
	return archive, nil
}
