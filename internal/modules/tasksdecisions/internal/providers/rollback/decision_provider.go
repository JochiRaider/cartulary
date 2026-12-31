package rollback

import (
	"context"
	"errors"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/JochiRaider/cartulary/internal/modules/revisions/rollbackcontract"
	"github.com/JochiRaider/cartulary/internal/modules/tasksdecisions/internal/linkfacts"
	"github.com/JochiRaider/cartulary/internal/modules/tasksdecisions/internal/policy"
)

// DecisionProvider restores retained Decision source rows. A retained value
// is restored whole or refused.
type DecisionProvider struct {
	admit rollbackcontract.SnapshotAdmission
	facts linkfacts.Capability
}

var _ rollbackcontract.RowSourceProvider = DecisionProvider{}

// NewDecisionProvider restores what admit accepts, which is the admission
// that captures a Decision snapshot.
func NewDecisionProvider(admit rollbackcontract.SnapshotAdmission, facts linkfacts.Capability) DecisionProvider {
	return DecisionProvider{admit: admit, facts: facts}
}

func (p DecisionProvider) ValidateRollbackValue(value map[string]any) error {
	source, err := p.admit.RetainedSource(value)
	if err != nil {
		return err
	}
	_, err = retainedDecisionOf(source)
	return err
}

// retainedDecision is the mutable part of a retained Decision source.
type retainedDecision struct {
	summary, status, kind, rationale *string
	owner                            *uuid.UUID
	decidedAt                        *time.Time
}

func retainedDecisionOf(source map[string]any) (retainedDecision, error) {
	reader := sourceReader{source: source}
	decision := retainedDecision{
		summary: reader.text("summary"), status: reader.text("status"), kind: reader.text("decision_type"), rationale: reader.text("rationale"),
		owner: reader.uuid("owner_user_id"), decidedAt: reader.time("decided_at"),
	}
	return decision, reader.err
}

func (p DecisionProvider) RestoreRowsTx(ctx context.Context, tx pgx.Tx, requests []rollbackcontract.RestoreRequest) error {
	decisions := make([]retainedDecision, len(requests))
	recordIDs := make([]uuid.UUID, len(requests))
	for index, request := range requests {
		source, err := p.admit.RetainedSourceOf(request.RecordID, request.RetainedValue)
		if err != nil {
			return err
		}
		if decisions[index], err = retainedDecisionOf(source); err != nil {
			return err
		}
		recordIDs[index] = request.RecordID
	}
	incidents, err := loadDecisionIncidentsTx(ctx, tx, recordIDs)
	if err != nil {
		return err
	}
	rows := make([][]any, 0, len(requests))
	for index, request := range requests {
		decision := decisions[index]
		incidentID, found := incidents[request.RecordID]
		if !found {
			return rollbackcontract.ErrTargetNotFound
		}
		if p.facts == nil {
			return errors.New("tasks/decisions: Links facts are required")
		}
		facts, err := p.facts.LoadRecordLinkFactsTx(ctx, tx, incidentID, request.RecordID)
		if err != nil {
			return err
		}
		if !validDecisionMachine(request.RecordID, decision, facts) {
			return rollbackcontract.ErrTargetNotReversible
		}
		rows = append(rows, []any{
			request.RecordID, decision.summary, decision.status, decision.owner, decision.kind, decision.decidedAt, decision.rationale, request.Now.UTC(),
		})
	}
	columns, err := rollbackcontract.RestoreColumns(rows)
	if err != nil {
		return err
	}
	_, err = tx.Exec(ctx, `
UPDATE decisions d
   SET summary = v.summary,
       status = v.status,
       owner_user_id = v.owner_user_id,
       decision_type = v.decision_type,
       decided_at = v.decided_at,
       rationale = v.rationale,
       updated_at = v.updated_at
  FROM unnest($1::uuid[], $2::text[], $3::text[], $4::uuid[], $5::text[], $6::timestamptz[], $7::text[], $8::timestamptz[])
       AS v(record_id, summary, status, owner_user_id, decision_type, decided_at, rationale, updated_at)
 WHERE d.record_id = v.record_id
`, columns...)
	return err
}

// loadDecisionIncidentsTx reads the incident of every requested Decision with
// one statement; a record without a source row is absent.
func loadDecisionIncidentsTx(ctx context.Context, tx pgx.Tx, recordIDs []uuid.UUID) (map[uuid.UUID]uuid.UUID, error) {
	rows, err := tx.Query(ctx, `
SELECT d.record_id, d.incident_id
  FROM decisions d
 WHERE d.record_id = ANY($1::uuid[])
`, recordIDs)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	incidents := make(map[uuid.UUID]uuid.UUID, len(recordIDs))
	for rows.Next() {
		var recordID, incidentID uuid.UUID
		if err := rows.Scan(&recordID, &incidentID); err != nil {
			return nil, err
		}
		incidents[recordID] = incidentID
	}
	return incidents, rows.Err()
}

// validDecisionMachine holds the restored Decision to the state machine with
// its live supersession links.
func validDecisionMachine(recordID uuid.UUID, decision retainedDecision, facts []linkfacts.Fact) bool {
	if decision.status == nil {
		return false
	}
	incoming, outgoing := 0, 0
	for _, fact := range facts {
		if fact.LinkType != "supersedes" {
			continue
		}
		if fact.DestinationRecordID == recordID {
			incoming++
		}
		if fact.SourceRecordID == recordID {
			outgoing++
		}
	}
	return policy.ValidateDecisionMachineState(policy.DecisionMachineState{
		Status: *decision.status, OwnerUserID: nullableSQLUUID(decision.owner),
		DecidedAt: nullableSQLTime(decision.decidedAt), IncomingSupersedes: incoming,
		OutgoingSupersedes: outgoing,
	}) == nil
}
