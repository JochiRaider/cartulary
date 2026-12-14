package rollback

import (
	"context"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/JochiRaider/cartulary/internal/modules/revisions/rollbackcontract"
	"github.com/JochiRaider/cartulary/internal/modules/tasksdecisions/internal/linkfacts"
	"github.com/JochiRaider/cartulary/internal/modules/tasksdecisions/internal/policy"
	"github.com/JochiRaider/cartulary/internal/modules/tasksdecisions/internal/referencefacts"
	tasksource "github.com/JochiRaider/cartulary/internal/modules/tasksdecisions/internal/source"
)

type TaskRequestProvider struct {
	fieldReferences  linkfacts.FieldReferenceReader
	referenceTargets referencefacts.Capability
}

var _ rollbackcontract.RowSourceProvider = TaskRequestProvider{}

func NewTaskRequestProvider(reader linkfacts.FieldReferenceReader, targets referencefacts.Capability) TaskRequestProvider {
	return TaskRequestProvider{fieldReferences: reader, referenceTargets: targets}
}

func (TaskRequestProvider) ValidateRollbackValue(value map[string]any) error {
	source, ok := taskSourceForRollbackValue(value)
	if !ok || !validTaskSource(source) {
		return rollbackcontract.ErrTargetNotReversible
	}
	return nil
}

type taskLifecycle struct {
	incidentID    uuid.UUID
	createdAt     time.Time
	status        string
	blockedReason *string
	completedAt   *time.Time
	ownerUserID   *uuid.UUID
}

func (p TaskRequestProvider) RestoreRowsTx(ctx context.Context, tx pgx.Tx, requests []rollbackcontract.RestoreRequest) error {
	sources := make([]map[string]any, len(requests))
	recordIDs := make([]uuid.UUID, len(requests))
	for index, request := range requests {
		source, ok := taskSourceForRollbackValue(request.RetainedValue)
		if !ok || !validTaskSource(source) {
			return rollbackcontract.ErrTargetNotReversible
		}
		sources[index] = source
		recordIDs[index] = request.RecordID
	}
	lifecycles, err := loadTaskLifecyclesTx(ctx, tx, recordIDs)
	if err != nil {
		return err
	}
	rows := make([][]any, 0, len(requests))
	for index, request := range requests {
		source := sources[index]
		lifecycle, found := lifecycles[request.RecordID]
		if !found {
			return rollbackcontract.ErrTargetNotFound
		}
		if raw, present := source["status"]; present {
			lifecycle.status = raw.(string)
		}
		if value, present, err := nullableText(source, "blocked_reason"); err != nil {
			return rollbackcontract.ErrTargetNotReversible
		} else if present {
			lifecycle.blockedReason = value
		}
		if value, present, err := nullableTime(source, "completed_at"); err != nil {
			return rollbackcontract.ErrTargetNotReversible
		} else if present {
			lifecycle.completedAt = value
		}
		if value, present, err := nullableUUID(source, "owner_user_id"); err != nil {
			return rollbackcontract.ErrTargetNotReversible
		} else if present {
			lifecycle.ownerUserID = value
		}
		if !validTaskLifecycle(lifecycle) {
			return rollbackcontract.ErrTargetNotReversible
		}
		if err := validateTaskReferencesTx(ctx, tx, p.referenceTargets, lifecycle.incidentID, source); err != nil {
			return err
		}
		decision, present, err := nullableUUID(source, "decision_record_id")
		if err != nil {
			return rollbackcontract.ErrTargetNotReversible
		}
		if present {
			if p.fieldReferences == nil {
				return rollbackcontract.ErrTargetNotReversible
			}
			valid, err := tasksource.TaskDecisionFieldLinkValidTx(ctx, tx, p.fieldReferences, request.RecordID, decision, lifecycle.incidentID)
			if err != nil {
				return err
			}
			if !valid {
				return rollbackcontract.ErrTargetNotReversible
			}
		}
		values, err := typedValues(source, []fieldSpec{
			{"title", fieldText}, {"status", fieldText}, {"owner_user_id", fieldUUID}, {"priority", fieldText},
			{"task_kind", fieldText}, {"workstream", fieldText}, {"due_at", fieldTime},
			{"requester_party_text", fieldText}, {"requester_party_id", fieldUUID}, {"blocked_reason", fieldText},
			{"completed_at", fieldTime}, {"external_ticket_ref", fieldText}, {"closure_summary", fieldText},
			{"decision_record_id", fieldUUID},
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
UPDATE task_requests t
   SET title = CASE WHEN v.has_title THEN v.title ELSE t.title END,
       status = CASE WHEN v.has_status THEN v.status ELSE t.status END,
       owner_user_id = CASE WHEN v.has_owner_user_id THEN v.owner_user_id ELSE t.owner_user_id END,
       priority = CASE WHEN v.has_priority THEN v.priority ELSE t.priority END,
       task_kind = CASE WHEN v.has_task_kind THEN v.task_kind ELSE t.task_kind END,
       workstream = CASE WHEN v.has_workstream THEN v.workstream ELSE t.workstream END,
       due_at = CASE WHEN v.has_due_at THEN v.due_at ELSE t.due_at END,
       requester_party_text = CASE WHEN v.has_requester_party_text THEN v.requester_party_text ELSE t.requester_party_text END,
       requester_party_id = CASE WHEN v.has_requester_party_id THEN v.requester_party_id ELSE t.requester_party_id END,
       blocked_reason = CASE WHEN v.has_blocked_reason THEN v.blocked_reason ELSE t.blocked_reason END,
       completed_at = CASE WHEN v.has_completed_at THEN v.completed_at ELSE t.completed_at END,
       external_ticket_ref = CASE WHEN v.has_external_ticket_ref THEN v.external_ticket_ref ELSE t.external_ticket_ref END,
       closure_summary = CASE WHEN v.has_closure_summary THEN v.closure_summary ELSE t.closure_summary END,
       decision_record_id = CASE WHEN v.has_decision_record_id THEN v.decision_record_id ELSE t.decision_record_id END,
       updated_at = v.updated_at
  FROM unnest($1::uuid[], $2::boolean[], $3::text[], $4::boolean[], $5::text[], $6::boolean[], $7::uuid[], $8::boolean[], $9::text[],
              $10::boolean[], $11::text[], $12::boolean[], $13::text[], $14::boolean[], $15::timestamptz[], $16::boolean[], $17::text[],
              $18::boolean[], $19::uuid[], $20::boolean[], $21::text[], $22::boolean[], $23::timestamptz[], $24::boolean[], $25::text[],
              $26::boolean[], $27::text[], $28::boolean[], $29::uuid[], $30::timestamptz[])
       AS v(record_id, has_title, title, has_status, status, has_owner_user_id, owner_user_id, has_priority, priority,
            has_task_kind, task_kind, has_workstream, workstream, has_due_at, due_at, has_requester_party_text, requester_party_text,
            has_requester_party_id, requester_party_id, has_blocked_reason, blocked_reason, has_completed_at, completed_at,
            has_external_ticket_ref, external_ticket_ref, has_closure_summary, closure_summary, has_decision_record_id, decision_record_id, updated_at)
 WHERE t.record_id = v.record_id
`, columns...)
	return err
}

// loadTaskLifecyclesTx reads the lifecycle fields of every requested Task
// with one statement; a record without a source row is absent.
func loadTaskLifecyclesTx(ctx context.Context, tx pgx.Tx, recordIDs []uuid.UUID) (map[uuid.UUID]taskLifecycle, error) {
	rows, err := tx.Query(ctx, `
SELECT record_id, incident_id, created_at, status, NULLIF(blocked_reason, ''), completed_at, owner_user_id
  FROM task_requests
 WHERE record_id = ANY($1::uuid[])
`, recordIDs)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	lifecycles := make(map[uuid.UUID]taskLifecycle, len(recordIDs))
	for rows.Next() {
		var recordID uuid.UUID
		var lifecycle taskLifecycle
		if err := rows.Scan(&recordID, &lifecycle.incidentID, &lifecycle.createdAt, &lifecycle.status, &lifecycle.blockedReason, &lifecycle.completedAt, &lifecycle.ownerUserID); err != nil {
			return nil, err
		}
		lifecycles[recordID] = lifecycle
	}
	return lifecycles, rows.Err()
}

func taskSourceForRollbackValue(value map[string]any) (map[string]any, bool) {
	return sourceForRollbackValue(value)
}

func validTaskSource(source map[string]any) bool {
	if raw, present := source["title"]; present && !nonEmptyText(raw) {
		return false
	}
	if raw, present := source["status"]; present && !policyText(raw, policy.ValidTaskStatus) {
		return false
	}
	if raw, present := source["priority"]; present && raw != nil && !policyText(raw, policy.ValidTaskPriority) {
		return false
	}
	if raw, present := source["task_kind"]; present && !policyText(raw, policy.ValidTaskKind) {
		return false
	}
	return validTypedFields(source, []fieldSpec{{"owner_user_id", fieldUUID}, {"due_at", fieldTime}, {"requester_party_id", fieldUUID}, {"completed_at", fieldTime}, {"decision_record_id", fieldUUID}})
}

func validTaskLifecycle(state taskLifecycle) bool {
	if !policy.ValidTaskStatus(state.status) {
		return false
	}
	return policy.ValidateTaskState(policy.TaskLifecycleState{
		Status: state.status, BlockedReason: nullableSQLString(state.blockedReason),
		CompletedAt: nullableSQLTime(state.completedAt), OwnerUserID: nullableSQLUUID(state.ownerUserID),
		CreatedAt: state.createdAt,
	}) == nil
}

func validateTaskReferencesTx(ctx context.Context, tx pgx.Tx, targets referencefacts.Capability, incidentID uuid.UUID, source map[string]any) error {
	for _, reference := range []struct{ key, recordType string }{
		{"requester_party_id", "party"}, {"decision_record_id", "decision"},
	} {
		value, present, err := nullableUUID(source, reference.key)
		if err != nil {
			return rollbackcontract.ErrTargetNotReversible
		}
		if !present || value == nil {
			continue
		}
		valid, err := tasksource.LockReferenceTargetTx(ctx, tx, targets, incidentID, *value, reference.recordType, false)
		if err != nil {
			return err
		}
		if !valid {
			return rollbackcontract.ErrTargetNotReversible
		}
	}
	return nil
}
