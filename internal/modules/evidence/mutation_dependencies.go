package evidence

import (
	"context"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/JochiRaider/cartulary/internal/modules/collaboration"
	evidenceprojection "github.com/JochiRaider/cartulary/internal/modules/evidence/projectionports"
	"github.com/JochiRaider/cartulary/internal/modules/records"
	recordenvelope "github.com/JochiRaider/cartulary/internal/modules/records/enveloperead"
	"github.com/JochiRaider/cartulary/internal/modules/revisions"
	conflicttokens "github.com/JochiRaider/cartulary/internal/modules/revisions/conflicts"
)

type IncidentStateCapability interface {
	RequireOpenTx(context.Context, pgx.Tx, uuid.UUID) error
}

type RecordEnvelopeCapability interface {
	InsertTx(context.Context, pgx.Tx, records.InsertParams) (uuid.UUID, error)
	AdvanceVersionTx(context.Context, pgx.Tx, uuid.UUID, uuid.UUID, time.Time) (int64, error)
	LoadEnvelopeTx(context.Context, pgx.Tx, uuid.UUID, bool) (recordenvelope.Envelope, error)
	ClassifyTargetTx(context.Context, pgx.Tx, uuid.UUID, records.TargetLock) (recordenvelope.Envelope, error)
}

type RevisionCapability interface {
	CaptureRecordSnapshotTx(context.Context, pgx.Tx, uuid.UUID) (revisions.RecordSnapshot, error)
	AppendChangeSetTx(context.Context, pgx.Tx, revisions.AppendChangeSetParams) (uuid.UUID, error)
	AppendRecordMutationTx(context.Context, pgx.Tx, revisions.AppendRecordMutationParams) error
	AppendLiveRevisionTx(context.Context, pgx.Tx, revisions.LiveRevisionInput) error
	LoadRevisionWindowTx(context.Context, pgx.Tx, uuid.UUID, int64, int64) ([]conflicttokens.RevisionWindowRow, error)
}

// MutationDependencies is assembled at the application composition root. The
// Evidence mutation facade never constructs peer-owner stores.
type MutationDependencies struct {
	IncidentState        IncidentStateCapability
	Idempotency          IdempotencyCapability
	LifecycleIdempotency LifecycleIdempotencyCapability
	RecordEnvelopes      RecordEnvelopeCapability
	Revisions            RevisionCapability
	ProjectionRows       evidenceprojection.MutationRows
	AssociationEffects   evidenceprojection.AssociationEffects
	ConflictFields       conflicttokens.FieldResolver
	KeepSavedIdempotency conflicttokens.IdempotencyPort
	Collaboration        collaboration.RecordChangedAppender
	// AnchorFacts and Anchors serve the create-only anchor (Core 01
	// REQ-01-713): merged-record facts for its validation and the owner
	// writes of its one relationship.
	AnchorFacts AnchorFacts
	Anchors     AnchorAttacher
}

func (dependencies MutationDependencies) validate() error {
	required := []struct {
		name  string
		value any
	}{
		{name: "Incident admission", value: dependencies.IncidentState},
		{name: "Route idempotency", value: dependencies.Idempotency},
		{name: "Lifecycle idempotency", value: dependencies.LifecycleIdempotency},
		{name: "Record envelopes", value: dependencies.RecordEnvelopes},
		{name: "Revisions/history", value: dependencies.Revisions},
		{name: "Projection rows", value: dependencies.ProjectionRows},
		{name: "Association effects", value: dependencies.AssociationEffects},
		{name: "Conflict fields", value: dependencies.ConflictFields},
		{name: "Keep-saved idempotency", value: dependencies.KeepSavedIdempotency},
		{name: "Collaboration publication", value: dependencies.Collaboration},
		{name: "Anchor facts", value: dependencies.AnchorFacts},
		{name: "Anchor attachments", value: dependencies.Anchors},
	}
	for _, dependency := range required {
		if isNilCapability(dependency.value) {
			return fmt.Errorf("evidence mutation dependencies: %s is required", dependency.name)
		}
	}
	return nil
}
