package application

import (
	"context"
	"crypto/sha256"
	"encoding/hex"

	"github.com/google/uuid"

	"github.com/JochiRaider/cartulary/internal/modules/recovery"
)

func restoreControlIdentity(request operationRequest, backup recovery.BackupSet, generation recovery.RecoveryGenerationIdentity, deployment Deployment, targetGeneration uuid.UUID, purpose string) recovery.RestoreTargetIdentity {
	return recovery.RestoreTargetIdentity{
		TargetGenerationID: targetGeneration, Purpose: purpose, Operation: string(request.Operation), OperationID: request.OperationID, AttemptID: request.AttemptID, BackupSetID: backup.BackupSetID,
		RecoveryStateCatalogSHA256: generation.RecoveryStateCatalogSHA256, CodecRegistrySHA256: generation.CodecRegistrySHA256, BindingDigests: deployment.targetBindings(),
	}
}

func targetCompletionProof(record RecoveryCompletionRecord, identity recovery.RestoreTargetIdentity, generation recovery.RecoveryGenerationIdentity) (recovery.TargetCompletionProof, error) {
	canonical, err := EncodeRecoveryCompletion(record)
	if err != nil {
		return recovery.TargetCompletionProof{}, err
	}
	completion := record.RestoreGeneration
	if record.Result != ResultSucceeded || record.OperationID != identity.OperationID || string(record.Operation) != identity.Operation ||
		!sameAttemptID(record.AttemptID, identity.AttemptID) || record.BackupSetID == nil || *record.BackupSetID != identity.BackupSetID ||
		record.TargetBindings == nil || *record.TargetBindings != identity.BindingDigests || completion == nil ||
		completion.TargetGenerationID != identity.TargetGenerationID ||
		generation.RecoveryStateCatalogSHA256 != identity.RecoveryStateCatalogSHA256 || generation.CodecRegistrySHA256 != identity.CodecRegistrySHA256 ||
		!generation.AdmitsRestoreGeneration(*completion) {
		return recovery.TargetCompletionProof{}, recovery.ErrTargetIncomplete
	}
	digest := sha256.Sum256(canonical)
	return recovery.TargetCompletionProof{Identity: identity, EvidenceSHA256: hex.EncodeToString(digest[:])}, nil
}

func sameAttemptID(a, b *string) bool {
	if a == nil || b == nil {
		return a == nil && b == nil
	}
	return *a == *b
}

// finishAdmittedRestore writes a restore's terminal record and completes its
// target under that record's proof. A completion that fails turns the outcome
// into a failure the succeeded record does not hold, so the record's times are
// not the failure's.
func (service Service) finishAdmittedRestore(ctx context.Context, journal journalRoute, request operationRequest, outcome *Result, operationErr *error, fence *recovery.FencedRestore, identity recovery.RestoreTargetIdentity, generation recovery.RecoveryGenerationIdentity) {
	record, written := service.finishJournalAndAudit(ctx, journal, request, outcome, operationErr)
	if !written || *operationErr != nil {
		return
	}
	proof, err := targetCompletionProof(record, identity, generation)
	if err == nil {
		err = fence.Complete(ctx, proof)
	}
	if err != nil {
		outcome.Recorded = nil
		replaceWithJournalFailure(operationErr, request.Operation, err)
	}
}

// Completed or failed operation identities cannot start another payload pass,
// including after a disposable reset has cleared the old control tuple.
// An interrupted restore leaves only an admission; the target marker, not the
// journal, decides whether it may run again.
//
// This is the read-only check a restore makes before it touches its target. It
// also refuses an operation ID that holds another operation's evidence. The
// admission step decides again, atomically, under the same rule.
func (service Service) requireUnusedRestoreOperation(ctx context.Context, journal journalRoute, request operationRequest) error {
	repository, err := service.evidenceRepository(journal.records)
	if err != nil {
		return err
	}
	prior, err := repository.FindEvidence(ctx, request.OperationID, request.Operation, request.AttemptID)
	if err != nil {
		return err
	}
	if prior.Completion != nil {
		return recovery.ErrTargetIncomplete
	}
	return nil
}

// Preserve the admitted identity even when a named return replaces the outcome
// after a payload failure. Call only once durable admission has been journaled.
func resultForAdmittedRestore(result Result, identity recovery.RestoreTargetIdentity, backup recovery.BackupSet) Result {
	result.restoreGeneration = &recovery.RestoreGenerationEvidence{TargetGenerationID: identity.TargetGenerationID, RecoveryStateCatalogSHA256: identity.RecoveryStateCatalogSHA256, CodecRegistrySHA256: identity.CodecRegistrySHA256}
	bindings := identity.BindingDigests
	result.targetBindings = &bindings
	backupID, point := backup.BackupSetID, backup.ConsistencyPointAt
	result.BackupSetID, result.ConsistencyPointAt = &backupID, &point
	return result
}
