package bootstrapport

import (
	"context"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
)

// IncidentDefaultInput contains the complete authored state for the
// incident-wide Workbook preference row created with an incident. The caller
// owns the transaction and timestamp.
type IncidentDefaultInput struct {
	IncidentID      uuid.UUID
	UpdatedByUserID uuid.UUID
	CommitTimestamp time.Time
}

// MemberInput contains the complete authored state for the per-user Workbook
// preference row created with an incident membership. The caller owns the
// transaction and timestamp.
type MemberInput struct {
	IncidentID      uuid.UUID
	UserID          uuid.UUID
	CommitTimestamp time.Time
}

// Writer inserts the Workbook preference rows that an incident and each of
// its memberships start with, in a caller-owned transaction. It does not own
// transaction, retry, authorization, or audit behavior.
type Writer interface {
	// InsertIncidentDefaultTx inserts the incident-wide row of a new incident,
	// holding no default surface.
	InsertIncidentDefaultTx(context.Context, pgx.Tx, IncidentDefaultInput) error
	// EnsureMemberTx gives a new member their per-user row, holding no home
	// surface. A row that remains from an earlier membership is left unchanged.
	EnsureMemberTx(context.Context, pgx.Tx, MemberInput) error
}
