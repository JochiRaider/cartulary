package application

import (
	"context"
	"errors"
	"fmt"

	"github.com/JochiRaider/cartulary/internal/modules/recovery"
	"github.com/JochiRaider/cartulary/internal/platform/postgres/dbport"
)

// admissionRule is the one table of what each operation's admission accepts.
// Backup creation, prune, export and a due run that found nothing due record
// only under an unused identity. A restore, a verification and a due attempt
// may be admitted again while they hold no terminal record: an interrupted run
// leaves only its admission, and the target marker decides whether it reruns.
func admissionRule(request operationRequest) AdmissionRule {
	switch request.Operation {
	case OperationRestoreLatest, OperationRestoreVerifyLatest:
		return AdmitUncompleted
	case OperationRestoreVerifyDue:
		if request.AttemptID != nil {
			return AdmitUncompleted
		}
	}
	return AdmitUnused
}

// admitOperation is the admission step of every journaled operation. The
// journal decides whether the identity may be admitted and appends the
// admission record in one serialized step, so the decision holds with or
// without the recovery-operation lock. A refusal writes nothing: the returned
// evidence is what the identity already held, and the failure wraps
// ErrOperationIdentityUsed or ErrOperationIdentityMismatch. A refused restore
// also wraps recovery.ErrTargetIncomplete, as its earlier read-only check
// does. No work runs under an admission that failed, so one that failed after
// the operation deadline is the timeout.
func (service Service) admitOperation(ctx context.Context, journal journalRoute, request operationRequest) (RecoveryOperationEvidence, error) {
	kind := journalFailureKind(request.Operation)
	repository, err := service.evidenceRepository(journal.records)
	if err != nil {
		return RecoveryOperationEvidence{}, NewFailure(kind, err)
	}
	rule := admissionRule(request)
	prior, err := repository.AppendAdmission(ctx, RecoveryAdmissionRecord{
		OperationID:        request.OperationID,
		Operation:          request.Operation,
		AttemptID:          request.AttemptID,
		StartedAt:          request.StartedAt,
		BackupSetID:        request.BackupSetID,
		ConsistencyPointAt: request.ConsistencyPointAt,
		ArtifactKinds:      request.ArtifactKinds,
	}, rule)
	if err == nil {
		return prior, nil
	}
	if rule == AdmitUncompleted && errors.Is(err, ErrOperationIdentityUsed) {
		err = fmt.Errorf("%w: %w", recovery.ErrTargetIncomplete, err)
	}
	return prior, journalLookupFailure(ctx, kind, err)
}

// finishJournalAndAudit writes an operation's terminal record and decides the
// failure it reports. A succeeded record is a publication and commits where
// the operation's other records do. A failed record publishes nothing and
// goes through the route's failure side. An operation that did its work and
// then lost its lock before the succeeded record could commit has failed for
// want of the lock, and that failure is recorded. The record that was written
// gives the outcome its times.
func (service Service) finishJournalAndAudit(ctx context.Context, journal journalRoute, parsed operationRequest, outcome *Result, operationErr *error) (RecoveryCompletionRecord, bool) {
	if *operationErr == nil {
		record, written := service.appendTerminal(ctx, journal.records, parsed, outcome, operationErr)
		if written || !errors.Is(*operationErr, errOperationLockLost) {
			return record, written
		}
	}
	return service.appendTerminal(ctx, journal.failures, parsed, outcome, operationErr)
}

func (service Service) appendTerminal(ctx context.Context, db dbport.DB, parsed operationRequest, outcome *Result, operationErr *error) (RecoveryCompletionRecord, bool) {
	result := outcome.Status
	if result == "" {
		result = ResultSucceeded
	}
	var errorCode *string
	var reasonCode *string
	if *operationErr != nil {
		result = ResultFailed
		*operationErr = operationFailure(ctx, parsed.Operation, *operationErr)
		if kind, ok := FailureKindOf(*operationErr); ok {
			code, reason := service.failureEvidenceFields(kind)
			errorCode = &code
			reasonCode = &reason
		}
	}
	repository, err := service.evidenceRepository(db)
	if err != nil {
		replaceWithJournalFailure(operationErr, parsed.Operation, err)
		return RecoveryCompletionRecord{}, false
	}
	evidenceCtx, cancel := context.WithTimeout(context.WithoutCancel(ctx), terminalEvidenceTimeout)
	defer cancel()
	record, err := NormalizeCompletionRecord(RecoveryCompletionRecord{
		OperationID:        parsed.OperationID,
		Operation:          parsed.Operation,
		AttemptID:          parsed.AttemptID,
		StartedAt:          parsed.StartedAt,
		CompletedAt:        service.now(),
		Result:             result,
		BackupSetID:        outcome.BackupSetID,
		ConsistencyPointAt: outcome.ConsistencyPointAt,
		ArtifactCounts:     artifactCountsFor(outcome.ArtifactRefs),
		ErrorCode:          errorCode,
		ErrorReason:        reasonCode,
		RestoreGeneration:  outcome.restoreGeneration,
		TargetBindings:     outcome.targetBindings,
	})
	if err != nil {
		replaceWithJournalFailure(operationErr, parsed.Operation, err)
		return RecoveryCompletionRecord{}, false
	}
	if err := repository.AppendCompletion(evidenceCtx, record); err != nil {
		replaceWithJournalFailure(operationErr, parsed.Operation, err)
		return RecoveryCompletionRecord{}, false
	}
	if *operationErr != nil {
		*operationErr = recordedFailure(*operationErr)
	}
	outcome.Recorded = record.times()
	return record, true
}

func (service Service) evidenceRepository(db dbport.DB) (RecoveryEvidenceRepository, error) {
	if service.NewEvidenceRepository == nil {
		return nil, errors.New("operator recovery requires evidence repository factory")
	}
	return service.NewEvidenceRepository(db)
}

func replaceWithJournalFailure(operationErr *error, operation Operation, journalErr error) {
	if journalErr == nil {
		return
	}
	cause := journalErr
	if *operationErr != nil {
		cause = fmt.Errorf("operation failed before terminal evidence: %v; terminal evidence failed: %w", *operationErr, journalErr)
	}
	*operationErr = NewFailure(journalFailureKind(operation), cause)
}
