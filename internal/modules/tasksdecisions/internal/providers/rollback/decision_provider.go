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

type DecisionProvider struct{ facts linkfacts.Capability }

var _ rollbackcontract.RowSourceProvider = DecisionProvider{}

func NewDecisionProvider(facts linkfacts.Capability) DecisionProvider {
	return DecisionProvider{facts: facts}
}

func (DecisionProvider) ValidateRollbackValue(value map[string]any) error {
	source, ok := decisionSourceForRollbackValue(value)
	if !ok || !validDecisionSource(source) {
		return rollbackcontract.ErrTargetNotReversible
	}
	return nil
}

type decisionMachine struct {
	incidentID         uuid.UUID
	status             string
	ownerUserID        *uuid.UUID
	decidedAt          *time.Time
	incomingSupersedes int
	outgoingSupersedes int
}

func (p DecisionProvider) RestoreRowsTx(ctx context.Context, tx pgx.Tx, requests []rollbackcontract.RestoreRequest) error {
	sources := make([]map[string]any, len(requests))
	recordIDs := make([]uuid.UUID, len(requests))
	for index, request := range requests {
		source, ok := decisionSourceForRollbackValue(request.RetainedValue)
		if !ok || !validDecisionSource(source) {
			return rollbackcontract.ErrTargetNotReversible
		}
		sources[index] = source
		recordIDs[index] = request.RecordID
	}
	machines, err := loadDecisionMachinesTx(ctx, tx, recordIDs)
	if err != nil {
		return err
	}
	rows := make([][]any, 0, len(requests))
	for index, request := range requests {
		source := sources[index]
		machine, found := machines[request.RecordID]
		if !found {
			return rollbackcontract.ErrTargetNotFound
		}
		if p.facts == nil {
			return errors.New("tasks/decisions: Links facts are required")
		}
		facts, err := p.facts.LoadRecordLinkFactsTx(ctx, tx, machine.incidentID, request.RecordID)
		if err != nil {
			return err
		}
		for _, fact := range facts {
			if fact.LinkType != "supersedes" {
				continue
			}
			if fact.DestinationRecordID == request.RecordID {
				machine.incomingSupersedes++
			}
			if fact.SourceRecordID == request.RecordID {
				machine.outgoingSupersedes++
			}
		}
		if raw, present := source["status"]; present {
			machine.status = raw.(string)
		}
		if value, present, err := nullableUUID(source, "owner_user_id"); err != nil {
			return rollbackcontract.ErrTargetNotReversible
		} else if present {
			machine.ownerUserID = value
		}
		if value, present, err := nullableTime(source, "decided_at"); err != nil {
			return rollbackcontract.ErrTargetNotReversible
		} else if present {
			machine.decidedAt = value
		}
		if !validDecisionMachine(machine) {
			return rollbackcontract.ErrTargetNotReversible
		}
		values, err := typedValues(source, []fieldSpec{
			{"summary", fieldText}, {"status", fieldText}, {"owner_user_id", fieldUUID},
			{"decision_type", fieldText}, {"decided_at", fieldTime}, {"rationale", fieldText},
		})
		if err != nil {
			return rollbackcontract.ErrTargetNotReversible
		}
		rows = append(rows, append(append([]any{request.RecordID}, values...), request.Now.UTC()))
	}
	columns, err := rollbackcontract.RestoreColumns(rows)
	if err != nil {
		return err
	}
	_, err = tx.Exec(ctx, `
UPDATE decisions d
   SET summary = CASE WHEN v.has_summary THEN v.summary ELSE d.summary END,
       status = CASE WHEN v.has_status THEN v.status ELSE d.status END,
       owner_user_id = CASE WHEN v.has_owner_user_id THEN v.owner_user_id ELSE d.owner_user_id END,
       decision_type = CASE WHEN v.has_decision_type THEN v.decision_type ELSE d.decision_type END,
       decided_at = CASE WHEN v.has_decided_at THEN v.decided_at ELSE d.decided_at END,
       rationale = CASE WHEN v.has_rationale THEN v.rationale ELSE d.rationale END,
       updated_at = v.updated_at
  FROM unnest($1::uuid[], $2::boolean[], $3::text[], $4::boolean[], $5::text[], $6::boolean[], $7::uuid[], $8::boolean[], $9::text[],
              $10::boolean[], $11::timestamptz[], $12::boolean[], $13::text[], $14::timestamptz[])
       AS v(record_id, has_summary, summary, has_status, status, has_owner_user_id, owner_user_id, has_decision_type, decision_type,
            has_decided_at, decided_at, has_rationale, rationale, updated_at)
 WHERE d.record_id = v.record_id
`, columns...)
	return err
}

// loadDecisionMachinesTx reads the incident, status, owner and decision time
// of every requested Decision with one statement; a record without a source
// row is absent.
func loadDecisionMachinesTx(ctx context.Context, tx pgx.Tx, recordIDs []uuid.UUID) (map[uuid.UUID]decisionMachine, error) {
	rows, err := tx.Query(ctx, `
SELECT d.record_id, d.incident_id, d.status, d.owner_user_id, d.decided_at
  FROM decisions d
 WHERE d.record_id = ANY($1::uuid[])
`, recordIDs)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	machines := make(map[uuid.UUID]decisionMachine, len(recordIDs))
	for rows.Next() {
		var recordID uuid.UUID
		var machine decisionMachine
		if err := rows.Scan(&recordID, &machine.incidentID, &machine.status, &machine.ownerUserID, &machine.decidedAt); err != nil {
			return nil, err
		}
		machines[recordID] = machine
	}
	return machines, rows.Err()
}

func decisionSourceForRollbackValue(value map[string]any) (map[string]any, bool) {
	return sourceForRollbackValue(value)
}

func validDecisionSource(source map[string]any) bool {
	if raw, present := source["summary"]; present && !nonEmptyText(raw) {
		return false
	}
	if raw, present := source["status"]; present && !policyText(raw, policy.ValidDecisionStatus) {
		return false
	}
	if raw, present := source["decision_type"]; present && !policyText(raw, policy.ValidDecisionType) {
		return false
	}
	return validTypedFields(source, []fieldSpec{{"owner_user_id", fieldUUID}, {"decided_at", fieldTime}})
}

func validDecisionMachine(state decisionMachine) bool {
	return policy.ValidateDecisionMachineState(policy.DecisionMachineState{
		Status: state.status, OwnerUserID: nullableSQLUUID(state.ownerUserID),
		DecidedAt: nullableSQLTime(state.decidedAt), IncomingSupersedes: state.incomingSupersedes,
		OutgoingSupersedes: state.outgoingSupersedes,
	}) == nil
}
