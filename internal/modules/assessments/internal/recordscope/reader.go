// Package recordscope holds the Assessments-owned port for the one fact the
// owner needs from current record envelopes: which incident holds a record
// and what type it is.
package recordscope

import (
	"context"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
)

// Scope is the incident and record type of one current record envelope.
type Scope struct {
	IncidentID uuid.UUID
	RecordType string
}

// Reader reads the scope of current record envelopes in the caller's
// transaction. A soft-deleted envelope is current and is returned; an
// identifier without an envelope is absent from the result.
type Reader interface {
	LoadRecordScopesTx(context.Context, pgx.Tx, []uuid.UUID) (map[uuid.UUID]Scope, error)
}

// Holds reports whether scopes shows recordID as a record of recordType in
// incidentID.
func Holds(scopes map[uuid.UUID]Scope, incidentID, recordID uuid.UUID, recordType string) bool {
	scope, found := scopes[recordID]
	return found && scope.IncidentID == incidentID && scope.RecordType == recordType
}
