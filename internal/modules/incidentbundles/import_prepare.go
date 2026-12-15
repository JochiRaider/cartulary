package incidentbundles

// Import preparation: every source family and the reference and artifact
// owners prepare the admitted bundle before the final transaction.

import (
	"context"
	"errors"
	"io"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/JochiRaider/cartulary/internal/modules/incidentbundles/artifactport"
	"github.com/JochiRaider/cartulary/internal/modules/incidentbundles/importfinalizerport"
	"github.com/JochiRaider/cartulary/internal/modules/incidentbundles/sourceport"
	"github.com/JochiRaider/cartulary/internal/modules/incidentportability"
	"github.com/JochiRaider/cartulary/internal/modules/reference_data"
	"github.com/JochiRaider/cartulary/internal/modules/revisions"
	"github.com/JochiRaider/cartulary/internal/modules/stagedobjects"
	"github.com/JochiRaider/cartulary/internal/platform/jobs"
)

type importer struct {
	artifactReferences ArtifactReferenceSource
	pool               *pgxpool.Pool
	blobPort           BlobPortability
	finalizer          importfinalizerport.Finalizer
	projectionRebuild  ImportProjectionRebuilder
	sourceCatalog      sourcePortCatalog
	referencePacks     reference_data.IncidentReferences
}

// incidentSourceFamily is the source family that every other family's
// import depends on; the final transaction applies it first.
const incidentSourceFamily = "incident"

type importParams struct {
	Execution          jobs.Execution
	ExecutionStarted   time.Time
	ReferenceExecution *reference_data.IncidentReferenceExecution
	ActorUserID        uuid.UUID
	PublishedAt        time.Time
	RequestID          *string
	// ClientTxnID is the Job's client transaction identity, read in the final
	// transaction for the imported incident's first membership audit row.
	ClientTxnID *string
	// OperationID is the import job's ID, which names every staged object of
	// the operation.
	OperationID      uuid.UUID
	RewrittenMembers *memberStore
	// PreparationMembers is the operation's core preparation store (Core 01
	// REQ-01-641 steps 4 and 5); it is sealed when preparation completes.
	PreparationMembers *memberStore
	// Payloads admits opaque bundle payloads while preparing and streams
	// only those in the final transaction.
	Payloads *payloadMembers
}

type preparedImport struct {
	IncidentID         uuid.UUID
	rewrittenMembers   incidentportability.MemberReader
	stagedObjects      *stagedobjects.PreparedResources
	sourcePreparations []preparedSource
	importContext      sourceport.ImportContext
	referencePacks     *reference_data.PreparedReferenceImport
	artifacts          artifactport.Prepared
}

type preparedSource struct {
	port     sourceport.Port
	prepared sourceport.Prepared
}

// PreparedSourceValue returns the completed preparation of one core source
// family for this same operation.
func (p *preparedImport) PreparedSourceValue(familyID string) (any, bool) {
	for _, source := range p.sourcePreparations {
		if source.port != nil && source.port.Descriptor().FamilyID == familyID {
			return source.prepared.FamilyValue(familyID)
		}
	}
	return nil, false
}

func (p *preparedImport) cleanup(ctx context.Context) error {
	return p.stagedObjects.Abandon(ctx)
}

// ImportProjectionRebuilder reconstructs imported incident projections inside
// the final publication transaction.
type ImportProjectionRebuilder interface {
	RebuildImportedIncidentTx(ctx context.Context, tx pgx.Tx, incidentID uuid.UUID) error
}

func (i importer) prepareImport(ctx context.Context, verified verifiedBundle, params importParams) (*preparedImport, error) {
	incidentID, err := uuid.Parse(verified.Manifest.IncidentID)
	if err != nil {
		return nil, &verificationError{ReasonCode: "malformed_manifest"}
	}
	// Fail fast before costly preparation. The final transaction is the
	// authority: Write repeats the identity check under the incident
	// serialization lock, and the incident family reports a key another
	// incident took meanwhile when it writes the incident.
	collision, err := incidentCollision(ctx, i.pool, incidentID, verified.Manifest.IncidentKey)
	if err != nil {
		return nil, err
	}
	if collision != "" {
		return nil, &verificationError{ReasonCode: collision}
	}
	// Families prepare in the catalog's recorded order; a family's published
	// facts are readable by later families' preparation only.
	ports := i.sourceCatalog.Ports()
	families := make([]string, 0, len(ports))
	for _, port := range ports {
		families = append(families, port.Descriptor().FamilyID)
	}
	importContext := sourceport.ImportContext{
		IncidentID: incidentID, IncidentKey: verified.Manifest.IncidentKey, ActorUserID: params.ActorUserID,
		BundleVersion: verified.Manifest.BundleVersion, OperationID: params.OperationID.String(),
		Preparation: params.PreparationMembers,
		Facts:       sourceport.NewImportFacts(params.PreparationMembers, families),
		Payloads:    params.Payloads,
	}
	actorCatalog, err := validateImportedActors(ctx, verified.Members, actorRosterControlLimit)
	if err != nil {
		return nil, err
	}
	importContext.Actors = actorCatalog
	references, contentManifest, embeddedPaths, err := admitReferenceMembers(ctx, verified.Members)
	if err != nil {
		return nil, err
	}
	referenceRequest := reference_data.IncidentReferenceImportRequest{References: references, ContentManifest: contentManifest, EmbeddedPaths: embeddedPaths, IncidentID: incidentID, OperationID: params.OperationID, ActorID: params.ActorUserID, At: params.PublishedAt, Execution: params.Execution, ExecutionStarted: params.ExecutionStarted, ExecutionScope: params.ReferenceExecution, OpenContainer: func(readCtx context.Context, path string) (io.ReadCloser, error) {
		if err := readCtx.Err(); err != nil {
			return nil, err
		}
		reader, _, err := verified.Members.OpenMember(readCtx, path)
		return reader, err
	}}
	referencePacks, err := i.referencePacks.PrepareImport(ctx, referenceRequest)
	if err != nil {
		return nil, referenceImportError(err)
	}
	artifacts, err := i.artifactReferences.PrepareArtifactImport(ctx, artifactport.ImportRequest{
		IncidentID: incidentID, OperationID: params.OperationID, References: references, Bundle: verified.Members, Payloads: params.Payloads,
	})
	if err != nil {
		return nil, verificationErrorFromPort(err)
	}
	sourcePreparations := make([]preparedSource, 0, len(i.sourceCatalog.Ports()))
	bundle := verified.Members
	for _, port := range i.sourceCatalog.Ports() {
		prepared, err := port.PrepareImport(ctx, bundle, importContext)
		if err != nil {
			return nil, verificationErrorFromDeclaredPort(port, err)
		}
		sourcePreparations = append(sourcePreparations, preparedSource{port: port, prepared: prepared})
	}
	params.PreparationMembers.Seal()
	stagedObjects, err := i.blobPort.RewriteAndStageObjectBlobs(ctx, verified.Members, params.RewrittenMembers, incidentID, params.OperationID.String())
	if err != nil {
		return nil, verificationErrorFromPort(err)
	}
	params.RewrittenMembers.Seal()
	return &preparedImport{
		IncidentID: incidentID, rewrittenMembers: params.RewrittenMembers,
		stagedObjects:      stagedObjects,
		sourcePreparations: sourcePreparations, importContext: importContext,
		referencePacks: referencePacks, artifacts: artifacts,
	}, nil
}

// incidentExists reports whether the target already holds incidentID. The
// pre-preparation fail-fast and the final transaction's Write share it.
// incidentCollision names the target state an imported incident collides
// with, or "": an incident with its ID, then one holding its key (Core 01
// REQ-01-486). An Incidents key is its own canonical form (REQ-01-673), so the
// bundle's key matches a stored canonical key exactly when the two incidents
// would share it; a key preparation would refuse matches none.
func incidentCollision(ctx context.Context, q incidentportability.Queryer, incidentID uuid.UUID, incidentKey string) (string, error) {
	var idHeld, keyHeld bool
	err := q.QueryRow(ctx, `SELECT EXISTS (SELECT 1 FROM incidents WHERE id = $1), EXISTS (SELECT 1 FROM incidents WHERE incident_key_canonical = $2)`, incidentID, incidentKey).Scan(&idHeld, &keyHeld)
	switch {
	case err != nil:
		return "", err
	case idHeld:
		return "duplicate_incident_id", nil
	case keyHeld:
		return "duplicate_incident_key", nil
	}
	return "", nil
}

func incidentExists(ctx context.Context, q incidentportability.Queryer, incidentID uuid.UUID) (bool, error) {
	var exists bool
	err := q.QueryRow(ctx, `SELECT EXISTS (SELECT 1 FROM incidents WHERE id = $1)`, incidentID).Scan(&exists)
	return exists, err
}

// admitReferenceMembers reads the reference members of an admitted bundle: the
// reference list, which it validates, the optional pack content manifest and
// the paths of embedded pack containers. Both control reads go through
// readControl, so a member over the control bound or unlike its descriptor is
// a verdict on the bundle; a staged-store or context error stays a fault.
func admitReferenceMembers(ctx context.Context, members incidentportability.MemberReader) ([]byte, *[]byte, []string, error) {
	references, err := readControl(ctx, members, "data/reference_pack_refs.json")
	if err != nil {
		return nil, nil, nil, err
	}
	if err := reference_data.ValidateIncidentBundleReferences(references); err != nil {
		invariantID, ok := reference_data.IncidentBundleReferenceInvariant(err)
		if !ok {
			return nil, nil, nil, err
		}
		return nil, nil, nil, &verificationError{
			ReasonCode:     "source_family_invalid",
			SourceFamilyID: "reference_pack_refs",
			InvariantID:    invariantID,
		}
	}
	var contentManifest *[]byte
	var embeddedPaths []string
	for _, member := range members.Members() {
		if member.Path == reference_data.IncidentPackContentPath {
			content, err := readControl(ctx, members, member.Path)
			if err != nil {
				return nil, nil, nil, err
			}
			contentManifest = &content
		} else if strings.HasPrefix(member.Path, "ext/reference_packs/") {
			embeddedPaths = append(embeddedPaths, member.Path)
		}
	}
	return references, contentManifest, embeddedPaths, nil
}

func referenceImportError(err error) error {
	if invariant, ok := reference_data.IncidentBundleReferenceInvariant(err); ok {
		return &verificationError{ReasonCode: "source_family_invalid", SourceFamilyID: "reference_pack_refs", InvariantID: invariant}
	}
	return err
}

// revisionsSequenceError is the revisions family's verdict when Revisions
// proves the imported revisions break its sequence invariant. Every other
// failure of the sequence calls is operational and keeps its cause.
func revisionsSequenceError(err error) error {
	if errors.Is(err, revisions.ErrImportedRevisionSequenceInvariant) {
		return &verificationError{
			ReasonCode:     "source_family_invalid",
			SourceFamilyID: "revisions",
			InvariantID:    revisions.SequenceRepairInvariantID,
		}
	}
	return err
}
