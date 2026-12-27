package assessmentassembly

import (
	"context"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/JochiRaider/cartulary/internal/modules/assessments"
	"github.com/JochiRaider/cartulary/internal/modules/records/enveloperead"
)

type recordScopeReader struct {
	envelopes enveloperead.Reader
}

// NewRecordScopeReader adapts the Records envelope reader to the Assessments
// record-scope port. The Records reader returns soft-deleted envelopes, which
// the port requires.
func NewRecordScopeReader() assessments.RecordScopeReader {
	return recordScopeReader{}
}

func (r recordScopeReader) LoadRecordScopesTx(ctx context.Context, tx pgx.Tx, recordIDs []uuid.UUID) (map[uuid.UUID]assessments.RecordScope, error) {
	envelopes, err := r.envelopes.LoadEnvelopesTx(ctx, tx, recordIDs)
	if err != nil {
		return nil, err
	}
	scopes := make(map[uuid.UUID]assessments.RecordScope, len(envelopes))
	for recordID, envelope := range envelopes {
		scopes[recordID] = assessments.RecordScope{IncidentID: envelope.IncidentID, RecordType: envelope.RecordType}
	}
	return scopes, nil
}
