package revisions

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"slices"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/JochiRaider/cartulary/internal/modules/revisions/deleterestorecontract"
)

var (
	ErrRowVersionConflict      = errors.New("revisions: row version conflict")
	ErrRecordDeletedUseRestore = errors.New("revisions: record deleted use restore")
	ErrRecordAlreadyDeleted    = errors.New("revisions: record already deleted")
	ErrRecordDeleteBlocked     = errors.New("revisions: record delete blocked")
	ErrRecordRestoreBlocked    = errors.New("revisions: record restore blocked")
	ErrRecordNotDeleted        = errors.New("revisions: record not deleted")
	ErrRecordLocked            = errors.New("revisions: record locked")
	errUnsupportedRecordType   = errors.New("revisions: unsupported record type")
)

type RowVersionConflictError struct {
	RecordID          uuid.UUID
	BaseRowVersion    int64
	CurrentRowVersion int64
}

func (e *RowVersionConflictError) Error() string {
	return ErrRowVersionConflict.Error()
}

func (e *RowVersionConflictError) Unwrap() error {
	return ErrRowVersionConflict
}

func (e *RowVersionConflictError) Details() map[string]any {
	return map[string]any{
		"record_id":           e.RecordID.String(),
		"base_row_version":    e.BaseRowVersion,
		"current_row_version": e.CurrentRowVersion,
	}
}

type RecordLockedError struct {
	RecordID uuid.UUID
}

func (e *RecordLockedError) Error() string {
	return ErrRecordLocked.Error()
}

func (e *RecordLockedError) Unwrap() error {
	return ErrRecordLocked
}

type RecordDeleteBlockedError struct {
	RecordID   uuid.UUID
	ReasonCode string
}

type RecordRestoreBlockedError struct {
	RecordID uuid.UUID
	Block    deleterestorecontract.StateTransitionBlock
}

func (e *RecordRestoreBlockedError) Error() string {
	return ErrRecordRestoreBlocked.Error()
}

func (e *RecordRestoreBlockedError) Unwrap() error {
	return ErrRecordRestoreBlocked
}

func (e *RecordRestoreBlockedError) Details() map[string]any {
	details := map[string]any{
		"record_id":   e.RecordID.String(),
		"reason_code": e.Block.ReasonCode,
	}
	if conflict := e.Block.ActiveIdentifierConflict; conflict != nil {
		details["entity_type"] = conflict.EntityType
		details["identifier_class"] = conflict.IdentifierClass
		details["normalized_value"] = conflict.NormalizedValue
		details["blocking_record_id"] = conflict.BlockingRecordID.String()
	}
	if len(e.Block.ConflictingFieldKeys) > 0 {
		details["conflicting_field_keys"] = append([]string(nil), e.Block.ConflictingFieldKeys...)
	}
	return details
}

func (e *RecordDeleteBlockedError) Error() string {
	return ErrRecordDeleteBlocked.Error()
}

func (e *RecordDeleteBlockedError) Unwrap() error {
	return ErrRecordDeleteBlocked
}

func (e *RecordDeleteBlockedError) Details() map[string]any {
	return map[string]any{
		"record_id":   e.RecordID.String(),
		"reason_code": e.ReasonCode,
	}
}

type deleteRestoreRecord = RecordEnvelope

func (s *commandStore) SoftDeleteRecord(ctx context.Context, command DeleteRestoreCommand) (DeleteRestoreReceipt, error) {
	return s.applyDeleteRestore(ctx, command, deleteRouteKey, true)
}

func (s *commandStore) RestoreRecord(ctx context.Context, command DeleteRestoreCommand) (DeleteRestoreReceipt, error) {
	return s.applyDeleteRestore(ctx, command, restoreRouteKey, false)
}

func (s *commandStore) applyDeleteRestore(ctx context.Context, command DeleteRestoreCommand, routeKey string, deleting bool) (DeleteRestoreReceipt, error) {
	actorID := command.Actor.UUID()
	recordID := command.RecordID
	request := command.Request
	requestHash := command.RequestHash
	requestID := command.RequestID
	now := command.effectiveAt
	idempotencyKey := IdempotencyKey{
		RouteKey:    routeKey,
		ActorID:     command.Actor,
		ScopeKey:    recordID.String(),
		ClientTxnID: request.ClientTxnID,
	}
	if existing, err := s.idempotency.Get(ctx, idempotencyKey); err == nil {
		if !bytes.Equal(existing.RequestHash, requestHash) {
			return DeleteRestoreReceipt{}, ErrClientTxnConflict
		}
		return decodeCommandReceipt[DeleteRestoreReceipt](existing.ResponseJSON)
	} else if !errors.Is(err, ErrIdempotencyNotFound) {
		return DeleteRestoreReceipt{}, fmt.Errorf("query delete restore idempotency: %w", err)
	}

	tx, err := BeginTx(ctx, s.transactions, pgx.TxOptions{})
	if err != nil {
		return DeleteRestoreReceipt{}, fmt.Errorf("begin delete restore transaction: %w", err)
	}
	defer func() { _ = tx.Rollback(ctx) }()

	record, err := s.loadDeleteRestoreRecordTx(ctx, tx, recordID, false)
	if err != nil {
		return DeleteRestoreReceipt{}, err
	}
	projectionRecords, err := s.projectionScopeTx(ctx, tx, record.IncidentID, []uuid.UUID{recordID})
	if err != nil {
		return DeleteRestoreReceipt{}, err
	}
	if !deleting {
		if err := s.lockDestructiveOperationRecordsNowaitTx(ctx, tx, projectionRecords); err != nil {
			return DeleteRestoreReceipt{}, err
		}
		record, err = s.loadDeleteRestoreRecordTx(ctx, tx, recordID, true)
		if err != nil {
			return DeleteRestoreReceipt{}, err
		}
	}
	commandKind := CommandSoftDelete
	if !deleting {
		commandKind = CommandRestore
	}
	if err := s.authorization.AuthorizeCommandTx(ctx, tx, record.IncidentID, command.Actor, commandKind); err != nil {
		return DeleteRestoreReceipt{}, err
	}
	sourceAdapter, ok := s.deleteRestoreSources.Source(record.RecordType)
	if !ok {
		return DeleteRestoreReceipt{}, errUnsupportedRecordType
	}
	viewSchemaID, err := viewSchemaIDTx(ctx, tx, sourceAdapter, record.RecordID)
	if err != nil {
		return DeleteRestoreReceipt{}, err
	}
	if record.RowVersion != request.BaseRowVersion {
		return DeleteRestoreReceipt{}, &RowVersionConflictError{RecordID: recordID, BaseRowVersion: request.BaseRowVersion, CurrentRowVersion: record.RowVersion}
	}
	if deleting && record.DeletedAt != nil {
		return DeleteRestoreReceipt{}, ErrRecordAlreadyDeleted
	}
	if !deleting && record.DeletedAt == nil {
		return DeleteRestoreReceipt{}, ErrRecordNotDeleted
	}
	transitionKind := deleterestorecontract.StateTransitionDelete
	if !deleting {
		transitionKind = deleterestorecontract.StateTransitionRestore
	}
	if err := runStateTransitionPhaseTx(ctx, tx, sourceAdapter.PrepareStateTransitionTx, record, transitionKind); err != nil {
		return DeleteRestoreReceipt{}, err
	}
	if deleting {
		// Ordinary soft-delete retains ordinary transaction locking; it does not
		// acquire the destructive-operation NOWAIT capability.
		for _, id := range projectionRecords {
			if _, err := s.envelopes.LoadEnvelopeTx(ctx, tx, id, true); err != nil {
				return DeleteRestoreReceipt{}, adaptEnvelopeError(err)
			}
		}
		protected, err := s.loadDeleteRestoreRecordTx(ctx, tx, recordID, true)
		if err != nil {
			return DeleteRestoreReceipt{}, err
		}
		if protected.IncidentID != record.IncidentID ||
			protected.RecordType != record.RecordType ||
			protected.RowVersion != request.BaseRowVersion {
			return DeleteRestoreReceipt{}, &RowVersionConflictError{
				RecordID:          recordID,
				BaseRowVersion:    request.BaseRowVersion,
				CurrentRowVersion: protected.RowVersion,
			}
		}
		if protected.DeletedAt != nil {
			return DeleteRestoreReceipt{}, ErrRecordAlreadyDeleted
		}
		record = protected
	}
	if err := runStateTransitionPhaseTx(ctx, tx, sourceAdapter.ValidateStateTransitionTx, record, transitionKind); err != nil {
		return DeleteRestoreReceipt{}, err
	}

	currentProjectionRecords, err := s.projectionScopeTx(ctx, tx, record.IncidentID, []uuid.UUID{recordID})
	if err != nil {
		return DeleteRestoreReceipt{}, err
	}
	if !slices.Equal(projectionRecords, currentProjectionRecords) {
		return DeleteRestoreReceipt{}, fmt.Errorf("projection dependency scope changed during mutation admission")
	}
	beforeSnapshot, err := s.appender.CaptureRecordSnapshotTx(ctx, tx, record.RecordID)
	if err != nil {
		return DeleteRestoreReceipt{}, err
	}
	dependents, err := s.captureDependentsTx(ctx, tx, projectionRecords, record.RecordID)
	if err != nil {
		return DeleteRestoreReceipt{}, err
	}
	nextRowVersion, err := s.envelopes.SetDeleteStateTx(ctx, tx, record.RecordID, actorID, now, deleting)
	if err != nil {
		return DeleteRestoreReceipt{}, adaptEnvelopeError(err)
	}
	if err := sourceAdapter.UpdateSourceDeleteStateTx(ctx, tx, record.RecordID, actorID, now, deleting); err != nil {
		return DeleteRestoreReceipt{}, err
	}
	if err := s.refreshProjectionsTx(ctx, tx, record.IncidentID, projectionRecords); err != nil {
		return DeleteRestoreReceipt{}, err
	}
	afterSnapshot, err := s.appender.CaptureRecordSnapshotTx(ctx, tx, record.RecordID)
	if err != nil {
		return DeleteRestoreReceipt{}, err
	}

	source := deleteRouteKey
	operation := operationSoftDelete
	deleted := true
	changeKind := "remove"
	if !deleting {
		source = restoreRouteKey
		operation = operationRestore
		deleted = false
		changeKind = "invalidate"
	}
	changeSetID, err := s.appender.AppendChangeSetTx(ctx, tx, AppendChangeSetParams{
		IncidentID:  record.IncidentID,
		ActorUserID: actorID,
		Source:      source,
		Reason:      request.Reason,
		ClientTxnID: &request.ClientTxnID,
		RequestID:   &requestID,
		CreatedAt:   now,
	})
	if err != nil {
		return DeleteRestoreReceipt{}, err
	}
	beforeVersionID := fmt.Sprintf("record:%s:%d", record.RecordID, record.RowVersion)
	afterVersionID := fmt.Sprintf("record:%s:%d", record.RecordID, nextRowVersion)
	if err := s.appender.AppendRecordMutationTx(ctx, tx, AppendRecordMutationParams{
		ChangeSetID:     changeSetID,
		SequenceNo:      1,
		TargetKind:      "record",
		RecordID:        record.RecordID,
		OperationKind:   operation,
		BeforeVersionID: &beforeVersionID,
		AfterVersionID:  &afterVersionID,
		BeforeSnapshot:  &beforeSnapshot,
		AfterSnapshot:   &afterSnapshot,
	}); err != nil {
		return DeleteRestoreReceipt{}, err
	}
	// A tombstone transition changes no writable value, so it records no
	// conflict facts, and its public effect names no changed cell: Core 04
	// AC-181/AC-182 publish changed_field_keys present and empty, with change
	// kind remove for delete and invalidate for restore.
	if err := s.appender.AppendLiveRevisionTx(ctx, tx, LiveRevisionInput{
		ChangeSetID:    changeSetID,
		RecordID:       record.RecordID,
		RowVersion:     nextRowVersion,
		BeforeSnapshot: &beforeSnapshot,
		AfterSnapshot:  &afterSnapshot,
	}); err != nil {
		return DeleteRestoreReceipt{}, err
	}
	publication, err := s.recordPublicationEffectTx(ctx, tx, changeSetID, record.RecordID, nextRowVersion, viewSchemaID, changeKind, nil)
	if err != nil {
		return DeleteRestoreReceipt{}, err
	}
	if err := s.recordPublications.AppendRecordChangesTx(ctx, tx, []RecordPublicationEffect{publication}); err != nil {
		return DeleteRestoreReceipt{}, err
	}
	if err := s.publishDependentChangesTx(ctx, tx, changeSetID, dependents); err != nil {
		return DeleteRestoreReceipt{}, err
	}
	current, err := s.loadDeleteRestoreRecordTx(ctx, tx, recordID, true)
	if err != nil {
		return DeleteRestoreReceipt{}, err
	}
	receipt := newDeleteRestoreReceipt(current, changeSetID, deleted)
	responseJSON, err := encodeCommandReceipt(receipt)
	if err != nil {
		return DeleteRestoreReceipt{}, err
	}
	if err := s.idempotency.PutSuccessTx(ctx, tx, idempotencyKey, requestHash, responseJSON); err != nil {
		return DeleteRestoreReceipt{}, err
	}
	if err := tx.Commit(ctx); err != nil {
		return DeleteRestoreReceipt{}, fmt.Errorf("commit delete restore transaction: %w", err)
	}
	return receipt, nil
}

func (s *commandStore) loadDeleteRestoreRecordTx(ctx context.Context, tx pgx.Tx, recordID uuid.UUID, lock bool) (deleteRestoreRecord, error) {
	record, err := s.envelopes.LoadEnvelopeTx(ctx, tx, recordID, lock)
	if err != nil {
		return deleteRestoreRecord{}, adaptEnvelopeError(err)
	}
	return record, nil
}

func runStateTransitionPhaseTx(ctx context.Context, tx pgx.Tx, phase func(context.Context, pgx.Tx, deleterestorecontract.StateTransitionRequest) (deleterestorecontract.StateTransitionPreparation, error), record deleteRestoreRecord, kind deleterestorecontract.StateTransitionKind) error {
	preparation, err := phase(ctx, tx, deleterestorecontract.StateTransitionRequest{
		Kind:       kind,
		IncidentID: record.IncidentID,
		RecordID:   record.RecordID,
	})
	if err != nil {
		return err
	}
	if preparation.Blocked == nil {
		return nil
	}
	if kind == deleterestorecontract.StateTransitionDelete {
		return &RecordDeleteBlockedError{
			RecordID:   record.RecordID,
			ReasonCode: preparation.Blocked.ReasonCode,
		}
	}
	return &RecordRestoreBlockedError{
		RecordID: record.RecordID,
		Block:    *preparation.Blocked,
	}
}

func (s *commandStore) lockDestructiveOperationRecordsNowaitTx(ctx context.Context, tx pgx.Tx, recordIDs []uuid.UUID) error {
	if err := s.envelopes.LockDestructiveRecordsNowaitTx(ctx, tx, recordIDs); err != nil {
		var locked *EnvelopeLockError
		if errors.As(err, &locked) {
			return &RecordLockedError{RecordID: locked.RecordID}
		}
		if errors.Is(err, ErrEnvelopeNotFound) {
			return ErrRecordNotFound
		}
		return err
	}
	return nil
}

func adaptEnvelopeError(err error) error {
	if errors.Is(err, ErrEnvelopeNotFound) {
		return ErrRecordNotFound
	}
	return err
}

// newDeleteRestoreReceipt reports the record as the command left it. The
// tombstone time is reported in UTC.
func newDeleteRestoreReceipt(record deleteRestoreRecord, changeSetID uuid.UUID, deleted bool) DeleteRestoreReceipt {
	receipt := DeleteRestoreReceipt{
		ChangeSetID: changeSetID,
		Deleted:     deleted,
		IncidentID:  record.IncidentID,
		RecordID:    record.RecordID,
		RowVersion:  record.RowVersion,
	}
	if record.DeletedAt != nil {
		deletedAt := record.DeletedAt.UTC()
		receipt.DeletedAt = &deletedAt
	}
	if record.DeletedByUserID != nil {
		deletedBy := *record.DeletedByUserID
		receipt.DeletedByUserID = &deletedBy
	}
	return receipt
}
