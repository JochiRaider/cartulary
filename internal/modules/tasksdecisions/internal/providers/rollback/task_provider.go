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

// TaskRequestProvider restores retained Task Request source rows. A retained
// value is restored whole or refused.
type TaskRequestProvider struct {
	admit            rollbackcontract.SnapshotAdmission
	fieldReferences  linkfacts.FieldReferenceReader
	referenceTargets referencefacts.Capability
}

var _ rollbackcontract.RowSourceProvider = TaskRequestProvider{}

// NewTaskRequestProvider restores what admit accepts, which is the admission
// that captures a Task Request snapshot.
func NewTaskRequestProvider(admit rollbackcontract.SnapshotAdmission, reader linkfacts.FieldReferenceReader, targets referencefacts.Capability) TaskRequestProvider {
	return TaskRequestProvider{admit: admit, fieldReferences: reader, referenceTargets: targets}
}

func (p TaskRequestProvider) ValidateRollbackValue(value map[string]any) error {
	source, err := p.admit.RetainedSource(value)
	if err != nil {
		return err
	}
	_, err = retainedTaskOf(source)
	return err
}

// retainedTask is the mutable part of a retained Task Request source.
type retainedTask struct {
	title, status, priority, kind     *string
	workstream, requesterPartyText    *string
	blockedReason                     *string
	externalTicketRef, closureSummary *string
	owner, requesterParty, decision   *uuid.UUID
	dueAt, completedAt                *time.Time
}

func retainedTaskOf(source map[string]any) (retainedTask, error) {
	reader := sourceReader{source: source}
	task := retainedTask{
		title: reader.text("title"), status: reader.text("status"), priority: reader.text("priority"), kind: reader.text("task_kind"),
		workstream: reader.text("workstream"), requesterPartyText: reader.text("requester_party_text"),
		blockedReason:     reader.text("blocked_reason"),
		externalTicketRef: reader.text("external_ticket_ref"), closureSummary: reader.text("closure_summary"),
		owner: reader.uuid("owner_user_id"), requesterParty: reader.uuid("requester_party_id"), decision: reader.uuid("decision_record_id"),
		dueAt: reader.time("due_at"), completedAt: reader.time("completed_at"),
	}
	return task, reader.err
}

// currentTask is what a restore keeps of the stored row.
type currentTask struct {
	incidentID uuid.UUID
	createdAt  time.Time
}

func (p TaskRequestProvider) RestoreRowsTx(ctx context.Context, tx pgx.Tx, requests []rollbackcontract.RestoreRequest) error {
	tasks := make([]retainedTask, len(requests))
	recordIDs := make([]uuid.UUID, len(requests))
	for index, request := range requests {
		source, err := p.admit.RetainedSourceOf(request.RecordID, request.RetainedValue)
		if err != nil {
			return err
		}
		if tasks[index], err = retainedTaskOf(source); err != nil {
			return err
		}
		recordIDs[index] = request.RecordID
	}
	stored, err := loadCurrentTasksTx(ctx, tx, recordIDs)
	if err != nil {
		return err
	}
	rows := make([][]any, 0, len(requests))
	for index, request := range requests {
		task := tasks[index]
		current, found := stored[request.RecordID]
		if !found {
			return rollbackcontract.ErrTargetNotFound
		}
		if !validTaskLifecycle(task, current) {
			return rollbackcontract.ErrTargetNotReversible
		}
		if err := validateTaskReferencesTx(ctx, tx, p.referenceTargets, current.incidentID, task); err != nil {
			return err
		}
		if p.fieldReferences == nil {
			return rollbackcontract.ErrTargetNotReversible
		}
		valid, err := tasksource.TaskDecisionFieldLinkValidTx(ctx, tx, p.fieldReferences, request.RecordID, task.decision, current.incidentID)
		if err != nil {
			return err
		}
		if !valid {
			return rollbackcontract.ErrTargetNotReversible
		}
		rows = append(rows, []any{
			request.RecordID, task.title, task.status, task.owner, task.priority, task.kind, task.workstream, task.dueAt,
			task.requesterPartyText, task.requesterParty, task.blockedReason, task.completedAt, task.externalTicketRef,
			task.closureSummary, task.decision, request.Now.UTC(),
		})
	}
	columns, err := rollbackcontract.RestoreColumns(rows)
	if err != nil {
		return err
	}
	_, err = tx.Exec(ctx, `
UPDATE task_requests t
   SET title = v.title,
       status = v.status,
       owner_user_id = v.owner_user_id,
       priority = v.priority,
       task_kind = v.task_kind,
       workstream = v.workstream,
       due_at = v.due_at,
       requester_party_text = v.requester_party_text,
       requester_party_id = v.requester_party_id,
       blocked_reason = v.blocked_reason,
       completed_at = v.completed_at,
       external_ticket_ref = v.external_ticket_ref,
       closure_summary = v.closure_summary,
       decision_record_id = v.decision_record_id,
       updated_at = v.updated_at
  FROM unnest($1::uuid[], $2::text[], $3::text[], $4::uuid[], $5::text[], $6::text[], $7::text[], $8::timestamptz[],
              $9::text[], $10::uuid[], $11::text[], $12::timestamptz[], $13::text[], $14::text[], $15::uuid[], $16::timestamptz[])
       AS v(record_id, title, status, owner_user_id, priority, task_kind, workstream, due_at,
            requester_party_text, requester_party_id, blocked_reason, completed_at, external_ticket_ref, closure_summary, decision_record_id, updated_at)
 WHERE t.record_id = v.record_id
`, columns...)
	return err
}

// loadCurrentTasksTx reads what a restore keeps of every requested Task with
// one statement; a record without a source row is absent.
func loadCurrentTasksTx(ctx context.Context, tx pgx.Tx, recordIDs []uuid.UUID) (map[uuid.UUID]currentTask, error) {
	rows, err := tx.Query(ctx, `
SELECT record_id, incident_id, created_at
  FROM task_requests
 WHERE record_id = ANY($1::uuid[])
`, recordIDs)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	tasks := make(map[uuid.UUID]currentTask, len(recordIDs))
	for rows.Next() {
		var recordID uuid.UUID
		var task currentTask
		if err := rows.Scan(&recordID, &task.incidentID, &task.createdAt); err != nil {
			return nil, err
		}
		tasks[recordID] = task
	}
	return tasks, rows.Err()
}

// validTaskLifecycle holds the restored Task to the guards that every write
// path checks. Snapshot admission does not check them (Core 02 REQ-02-109a).
func validTaskLifecycle(task retainedTask, current currentTask) bool {
	return task.status != nil && policy.ValidateTaskState(policy.TaskLifecycleState{
		Status: *task.status, BlockedReason: nullableSQLString(task.blockedReason),
		CompletedAt: nullableSQLTime(task.completedAt), OwnerUserID: nullableSQLUUID(task.owner),
		CreatedAt: current.createdAt,
	}) == nil
}

func validateTaskReferencesTx(ctx context.Context, tx pgx.Tx, targets referencefacts.Capability, incidentID uuid.UUID, task retainedTask) error {
	for _, reference := range []struct {
		target     *uuid.UUID
		recordType string
	}{
		{task.requesterParty, "party"}, {task.decision, "decision"},
	} {
		if reference.target == nil {
			continue
		}
		valid, err := tasksource.LockReferenceTargetTx(ctx, tx, targets, incidentID, *reference.target, reference.recordType, false)
		if err != nil {
			return err
		}
		if !valid {
			return rollbackcontract.ErrTargetNotReversible
		}
	}
	return nil
}
