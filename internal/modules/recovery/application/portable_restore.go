package application

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"time"

	"github.com/JochiRaider/cartulary/internal/modules/recovery"
	"github.com/JochiRaider/cartulary/internal/platform/canonicaljson"
	"github.com/google/uuid"
)

const portableRestoreIntentSchemaID = "cartulary.portable_restore_intent.v1"
const portableJournalMaximumBytes = 16 << 20

// PortableRecordKind names one of a portable restore's two journal records.
type PortableRecordKind string

const (
	PortableRecordIntent     PortableRecordKind = "intent"
	PortableRecordCompletion PortableRecordKind = "completion"
)

func (kind PortableRecordKind) Valid() bool {
	return kind == PortableRecordIntent || kind == PortableRecordCompletion
}

// ErrPortableRecordNotFound reports a portable restore record that was never
// appended.
var ErrPortableRecordNotFound = errors.New("portable restore record not found")

// PortableRestoreJournal is the append-only portable restore journal in the
// target database's Recovery-owned recovery metadata, which restore never
// writes. Recovery seals each record and owns its authenticated contents and
// replay decisions.
type PortableRestoreJournal interface {
	// ReadRecord returns the sealed record, ErrPortableRecordNotFound, or a
	// storage failure.
	ReadRecord(context.Context, uuid.UUID, PortableRecordKind) (recovery.OperatorRecoveryJournalEnvelope, error)
	AppendIntent(context.Context, uuid.UUID, recovery.OperatorRecoveryJournalEnvelope) error
	// AppendCompletion commits the sealed terminal record, the operator
	// journal's terminal record and its administrative-audit summary in one
	// transaction, or commits none of them.
	AppendCompletion(context.Context, recovery.OperatorRecoveryJournalEnvelope, RecoveryCompletionRecord) error
}

type PortableRestoreJournalFactory func(PostgresPool) (PortableRestoreJournal, error)

type portableRestoreIntent struct {
	BackupSetID        uuid.UUID                     `json:"backup_set_id"`
	ConsistencyPointAt time.Time                     `json:"consistency_point_at"`
	SchemaID           string                        `json:"schema_id"`
	OperationID        uuid.UUID                     `json:"operation_id"`
	TransferSHA256     string                        `json:"transfer_sha256"`
	TargetGenerationID uuid.UUID                     `json:"target_generation_id"`
	TargetBindings     recovery.TargetBindingDigests `json:"target_binding_digests"`
	StartedAt          time.Time                     `json:"started_at"`
}

func (service Service) RestoreBundle(ctx context.Context, request RestoreBundleRequest, progress ProgressSink) (Result, error) {
	result, err := service.restoreBundle(ctx, request, progress)
	return result, operationFailure(ctx, OperationRestoreBundle, err)
}

func (service Service) restoreBundle(ctx context.Context, request RestoreBundleRequest, progress ProgressSink) (outcome Result, operationErr error) {
	reportProgress(progress, "preflight", 0, nil)
	if request.OperationID == uuid.Nil || service.OpenTransferDirectory == nil || service.NewPortableJournal == nil || service.LoadRecoveryKey == nil || service.ReleaseIdentity == nil || service.ProjectFailureEvidence == nil {
		return Result{}, NewFailure(FailureLocalConfigInvalid, errors.New("portable restore composition unavailable"))
	}
	deployment, err := service.loadDeployment(request.TargetConfigPath)
	if err != nil {
		return Result{}, NewFailure(FailureLocalConfigInvalid, err)
	}
	if err := service.requireRestoreTargetOpeners(deployment); err != nil {
		return Result{}, NewFailure(FailureLocalConfigInvalid, err)
	}
	// The transfer input must not overlap a target writable root, temporary
	// work included, and the owner roots must never contain each other.
	roots := []recovery.RootBinding{deployment.BackupStorage, deployment.ReferencePackStorage, deployment.ExportOutputs, deployment.ObjectStorage}
	inputRoot := recovery.RootBinding{BindingKind: "filesystem_root", Path: request.BundleDirectory}
	if restoreRootsOverlap(recovery.RootBinding{BindingKind: "filesystem_root", Path: deployment.TemporaryWorkPath}, inputRoot) {
		return Result{}, NewFailure(FailureSameObjectStoreBinding, recovery.ErrInvalidTransfer)
	}
	for i, root := range roots {
		if restoreRootsOverlap(root, inputRoot) {
			return Result{}, NewFailure(FailureSameObjectStoreBinding, recovery.ErrInvalidTransfer)
		}
		for _, other := range roots[i+1:] {
			if restoreRootsOverlap(root, other) {
				return Result{}, NewFailure(FailureSameObjectStoreBinding, recovery.ErrInvalidTransfer)
			}
		}
	}
	key, err := service.LoadRecoveryKey()
	if err != nil {
		return Result{}, classifyConfigOrSecretFailure(err)
	}
	release, err := service.ReleaseIdentity()
	if err != nil {
		return Result{}, NewFailure(FailureTransferReleaseMismatch, err)
	}
	input, err := service.OpenTransferDirectory(request.BundleDirectory)
	if err != nil {
		return Result{}, NewFailure(FailureTransferInvalid, err)
	}
	defer input.Close()
	// The verified copy of the input, and every plaintext read spool of it,
	// are unnamed files in the target's temporary work. They have no path, so
	// the process reclaims them however it ends and no operation leaves any.
	work, err := service.OpenTemporaryWork(deployment.TemporaryWorkPath)
	if err != nil {
		return Result{}, NewFailure(FailureLocalConfigInvalid, err)
	}
	var captured *recovery.CapturedTransfer
	// Each success path closes the staged copy before it decides its result,
	// so a recorded outcome is never changed by cleanup. A failure path keeps
	// its own failure.
	stagedOpen := true
	closeStaged := func() error {
		if !stagedOpen {
			return nil
		}
		stagedOpen = false
		return errors.Join(captured.Close(), work.Close())
	}
	defer func() { _ = closeStaged() }()
	reportProgress(progress, "artifact_validate", 0, nil)
	catalog := recovery.NewBackupCatalog(nil, nil, service.ExtensionBackups, service.RecoveryStateCatalog)
	captured, manifest, digest, err := catalog.CaptureTransfer(ctx, input, work, key, release)
	if err != nil {
		if errors.Is(err, recovery.ErrTransferReleaseMismatch) {
			return Result{}, NewFailure(FailureTransferReleaseMismatch, err)
		}
		return Result{}, NewFailure(FailureTransferInvalid, err)
	}
	backup := manifest.Selection.BackupSet()
	outcome = resultForStoredBackupSet(backup)
	if backup.BackupSetID != request.ConfirmedBackupSet {
		return outcome, NewFailure(FailureConfirmationMismatch, errors.New("confirmed selection differs"))
	}
	if err := admitPortableAge(backup, request.AcknowledgedStaleBackup, service.now()); err != nil {
		return outcome, err
	}
	storage, err := recovery.NewEncryptedBackupStorage(captured, key)
	if err != nil {
		return outcome, NewFailure(FailureTransferInvalid, err)
	}
	// Only target services are opened, after the immutable encrypted input passes.
	pool, err := service.setupPostgres(ctx, deployment)
	if err != nil {
		return outcome, acquisitionFailure("target postgres", err)
	}
	defer pool.Close()
	if err := service.requireStoppedTarget(ctx, pool); err != nil {
		return outcome, err
	}
	journal, err := service.NewPortableJournal(pool)
	if err != nil {
		return outcome, NewFailure(FailureRestoreJournalWrite, err)
	}
	bindings := deployment.targetBindings()
	intentBody, intentErr := readPortableRecord(ctx, journal, key, request.OperationID, PortableRecordIntent)
	if intentErr != nil && !errors.Is(intentErr, ErrPortableRecordNotFound) {
		return outcome, NewFailure(FailureRestoreJournalWrite, intentErr)
	}
	objects, err := service.setupObjectStore(ctx, deployment)
	if err != nil {
		return outcome, acquisitionFailure("target object store", err)
	}
	defer objects.Close()
	// A completed exact retry has its own authenticated completion proof. A
	// new restore must pass full stopped/empty preflight before mutation leases.
	if errors.Is(intentErr, ErrPortableRecordNotFound) {
		if err := service.inspectPristineTarget(ctx, deployment, pool, objects); err != nil {
			return outcome, err
		}
	}
	lock, err := service.acquireOperationLock(ctx, pool)
	if err != nil {
		return outcome, err
	}
	defer lock.release()
	if service.NewTargetAdmission == nil {
		return outcome, NewFailure(FailureTargetServingTraffic, errors.New("target admission unavailable"))
	}
	admission, err := service.NewTargetAdmission(ctx, pool, minPositiveDuration(deployment.ServingLeaseAcquireTimeout, restoreTargetServingLeaseAcquireMax), deployment.ServingLeaseLossDetection)
	if err != nil {
		return outcome, NewFailure(FailureTargetServingTraffic, err)
	}
	defer func() { releaseTargetAdmission(admission, deployment.ServingLeaseLossDetection) }()
	currentIntent, currentErr := readPortableRecord(admission.Context(), journal, key, request.OperationID, PortableRecordIntent)
	if !bytes.Equal(currentIntent, intentBody) || (currentErr == nil) != (intentErr == nil) || (currentErr != nil && !errors.Is(currentErr, ErrPortableRecordNotFound)) {
		return outcome, NewFailure(FailureTargetMarkerInvalid, errors.New("portable admission changed during exclusion acquisition"))
	}
	err = intentErr
	if err == nil {
		intent, err := decodePortableIntent(intentBody)
		if err != nil || intent.OperationID != request.OperationID || intent.TransferSHA256 != digest || intent.TargetBindings != bindings || intent.BackupSetID != backup.BackupSetID || !intent.ConsistencyPointAt.Equal(backup.ConsistencyPointAt) {
			return outcome, NewFailure(FailureTargetMarkerInvalid, recovery.ErrInvalidTransfer)
		}
		// A terminal retry checks the original admission instant; expiry cannot make
		// the same completed target look pristine or create a new generation.
		marker, err := recovery.ReadTargetMarker(admission.Context(), admission.TargetDatabase())
		if err != nil {
			return outcome, NewFailure(FailureTargetMarkerInvalid, err)
		}
		generation, err := admitRestoreTargetMarker(marker, RestoreTargetPurpose, bindings, intent.StartedAt)
		if err != nil || generation != intent.TargetGenerationID {
			return outcome, NewFailure(FailureTargetMarkerInvalid, recovery.ErrInvalidTransfer)
		}
		// A missing or unauthenticated completion leaves the restore
		// indeterminate. A failed read says nothing about the target.
		body, err := readPortableRecord(admission.Context(), journal, key, request.OperationID, PortableRecordCompletion)
		if err != nil && !errors.Is(err, ErrPortableRecordNotFound) && !errors.Is(err, recovery.ErrInvalidTransfer) {
			return outcome, journalLookupFailure(ctx, FailureRestoreJournalWrite, err)
		}
		if err != nil {
			return outcome, NewFailure(FailureTargetDatabaseNotFresh, fmt.Errorf("indeterminate portable restore requires a fresh target: %w", err))
		}
		record, err := DecodeRecoveryCompletion(body)
		if err != nil || record.OperationID != intent.OperationID || record.Operation != OperationRestoreBundle || !record.StartedAt.Equal(intent.StartedAt) || record.BackupSetID == nil || *record.BackupSetID != backup.BackupSetID || record.TargetBindings == nil || *record.TargetBindings != bindings {
			return outcome, NewFailure(FailureRestoreJournalWrite, recovery.ErrInvalidTransfer)
		}
		if record.Result != ResultSucceeded {
			return outcome, NewFailure(FailureTargetDatabaseNotFresh, errors.New("failed portable restore requires a fresh target"))
		}
		completion := record.RestoreGeneration
		generationIdentity, err := catalogForCaptured(service, storage).RecoveryGenerationIdentity(ctx, backup)
		if err != nil {
			return outcome, classifyAdmissionFailure(err)
		}
		if completion == nil || completion.TargetGenerationID != generation || !generationIdentity.AdmitsRestoreGeneration(*completion) {
			return outcome, NewFailure(FailureRestoreJournalWrite, recovery.ErrInvalidTransfer)
		}
		if err := closeStaged(); err != nil {
			return outcome, NewFailure(FailureTransferInvalid, err)
		}
		if err := admission.AssertHeld(); err != nil {
			return outcome, NewFailure(FailureTargetServingTraffic, err)
		}
		identity := restoreControlIdentity(operationRequest{OperationID: request.OperationID, Operation: OperationRestoreBundle}, backup, generationIdentity, deployment, generation, RestoreTargetPurpose)
		proof, err := targetCompletionProof(record, identity, generationIdentity)
		if err == nil {
			err = recovery.CheckTargetCompletion(admission.Context(), admission, proof)
		}
		if err != nil {
			return outcome, NewFailure(FailureRestoreJournalWrite, err)
		}
		if err := lock.assertHeld(admission.Context()); err != nil {
			return outcome, err
		}
		// The terminal record committed with its audit summary; only the
		// target state may still have to reach complete.
		if err := recovery.ReconcileTargetCompletion(admission.Context(), admission, proof); err != nil {
			return outcome, NewFailure(FailureRestoreJournalWrite, err)
		}
		reportProgress(progress, "journal_write", 1, intPtr(1))
		reportProgress(progress, "finalize", 1, intPtr(1))
		return portableResult(backup, record), nil
	}
	if !errors.Is(err, ErrPortableRecordNotFound) {
		return outcome, NewFailure(FailureRestoreJournalWrite, err)
	}
	admission, err = service.prepareAdmittedTarget(deployment, RestoreTargetPurpose, objects, admission)
	if err != nil {
		return outcome, err
	}
	generation, ok := admittedTargetGenerationID(admission)
	if !ok {
		return outcome, NewFailure(FailureTargetMarkerInvalid, recovery.ErrInvalidTransfer)
	}
	target, err := service.restoreTarget(deployment, admission.TargetDatabase(), objects, request.OperationID, generation)
	if err != nil {
		return outcome, NewFailure(FailureRestoreProjectionRebuild, err)
	}
	defer target.ReferencePacks.Close()
	defer target.ExportOutputs.Close()
	defer target.ProofScratch.Close()
	// A still-valid proof is not evidence that target data remained empty.
	if err := recovery.InspectPristineRestoreTarget(admission.Context(), target, service.ExtensionBackups, service.RecoveryStateCatalog); err != nil {
		return outcome, NewFailure(FailureTargetDatabaseNotFresh, err)
	}
	intent := portableRestoreIntent{BackupSetID: backup.BackupSetID, ConsistencyPointAt: backup.ConsistencyPointAt, SchemaID: portableRestoreIntentSchemaID, OperationID: request.OperationID, TransferSHA256: digest, TargetGenerationID: generation, TargetBindings: bindings, StartedAt: service.now()}
	body, err := canonicaljson.Marshal(intent)
	if err != nil {
		return outcome, NewFailure(FailureRestoreJournalWrite, err)
	}
	generationIdentity, err := catalogForCaptured(service, storage).RecoveryGenerationIdentity(admission.Context(), backup)
	if err != nil {
		return outcome, classifyAdmissionFailure(err)
	}
	identity := restoreControlIdentity(operationRequest{OperationID: request.OperationID, Operation: OperationRestoreBundle}, backup, generationIdentity, deployment, generation, RestoreTargetPurpose)
	runner := recovery.NewRestoreRunner(storage, service.ExtensionBackups, service.RecoveryStateCatalog)
	fence, err := runner.AdmitRestore(admission.Context(), admission, target, backup, identity, func(work context.Context) error {
		return writePortableIntent(work, journal, key, request.OperationID, body)
	})
	if err != nil {
		return outcome, classifyRestoreFailure(err, false)
	}
	defer fence.Close()
	target = fence.Target()
	var terminal *RecoveryCompletionRecord
	defer func() {
		if operationErr == nil || terminal != nil {
			return
		}
		record, decided := service.failedBundleCompletion(ctx, operationErr, RecoveryCompletionRecord{OperationID: request.OperationID, Operation: OperationRestoreBundle, StartedAt: intent.StartedAt, CompletedAt: service.now(), BackupSetID: outcome.BackupSetID, ConsistencyPointAt: outcome.ConsistencyPointAt, ArtifactCounts: artifactCountsFor(outcome.ArtifactRefs), TargetBindings: &bindings})
		operationErr = decided
		// The terminal record and its audit summary share target tables that
		// an open restore transaction still locks, so roll it back first. A
		// rollback that fails leaves only the write below to decide.
		_ = fence.Close()
		terminalCtx, cancel := context.WithTimeout(context.WithoutCancel(ctx), terminalEvidenceTimeout)
		defer cancel()
		if writeErr := writePortableCompletion(terminalCtx, journal, key, record); writeErr != nil {
			replaceWithJournalFailure(&operationErr, OperationRestoreBundle, writeErr)
			return
		}
		operationErr = recordedFailure(operationErr)
	}()

	for _, phase := range []string{"postgres_restore", "object_restore", "projection_rebuild", "invariant_check"} {
		reportProgress(progress, phase, 0, nil)
	}
	result, err := runner.RestoreBackupSet(admission.Context(), target, backup)
	if err != nil {
		return outcome, classifyRestoreFailure(err, false)
	}
	if err := closeStaged(); err != nil {
		return outcome, NewFailure(FailureTransferInvalid, err)
	}
	completed := resultForBackupSet(result.BackupSet, "restore_operation", "cartulary.restore_operation.v1")
	record := RecoveryCompletionRecord{OperationID: request.OperationID, Operation: OperationRestoreBundle, StartedAt: intent.StartedAt, CompletedAt: service.now(), Result: ResultSucceeded, BackupSetID: completed.BackupSetID, ConsistencyPointAt: completed.ConsistencyPointAt, ArtifactCounts: artifactCountsFor(completed.ArtifactRefs), RestoreGeneration: result.RestoreGeneration, TargetBindings: &bindings}
	if err := lock.assertHeld(admission.Context()); err != nil {
		return outcome, err
	}
	if err := writePortableCompletion(admission.Context(), journal, key, record); err != nil {
		return outcome, NewFailure(FailureRestoreJournalWrite, err)
	}
	terminal = &record
	if err := admission.AssertHeld(); err != nil {
		return outcome, NewFailure(FailureTargetServingTraffic, err)
	}
	reportProgress(progress, "journal_write", 0, nil)
	proof, err := targetCompletionProof(*terminal, identity, generationIdentity)
	if err == nil {
		err = fence.Complete(admission.Context(), proof)
	}
	if err != nil {
		return outcome, NewFailure(FailureRestoreJournalWrite, err)
	}
	reportProgress(progress, "finalize", 1, intPtr(1))
	return portableResult(backup, *terminal), nil
}

// failedBundleCompletion decides the failure a restore bundle reports and
// builds the failed terminal record that holds it, from base.
func (service Service) failedBundleCompletion(ctx context.Context, operationErr error, base RecoveryCompletionRecord) (RecoveryCompletionRecord, error) {
	operationErr = operationFailure(ctx, OperationRestoreBundle, operationErr)
	kind, _ := FailureKindOf(operationErr)
	code, reason := service.failureEvidenceFields(kind)
	base.Result = ResultFailed
	base.ErrorCode, base.ErrorReason = &code, &reason
	return base, operationErr
}

func catalogForCaptured(service Service, storage recovery.BackupStorage) *recovery.BackupCatalog {
	return recovery.NewBackupCatalog(nil, storage, service.ExtensionBackups, service.RecoveryStateCatalog)
}
func portableResult(backup recovery.BackupSet, record RecoveryCompletionRecord) Result {
	result := resultForBackupSet(backup, "restore_operation", "cartulary.restore_operation.v1")
	result.restoreGeneration, result.targetBindings = record.RestoreGeneration, record.TargetBindings
	result.StartedAt, result.CompletedAt = &record.StartedAt, &record.CompletedAt
	return result
}
func portableJournalAAD(operation uuid.UUID, kind PortableRecordKind) string {
	return portableRestoreIntentSchemaID + ":" + operation.String() + ":" + string(kind)
}

// readPortableRecord returns ErrPortableRecordNotFound or a storage failure
// unchanged. A record that does not authenticate wraps
// recovery.ErrInvalidTransfer.
func readPortableRecord(ctx context.Context, journal PortableRestoreJournal, key recovery.RecoveryEncryptionKey, operation uuid.UUID, kind PortableRecordKind) ([]byte, error) {
	envelope, err := journal.ReadRecord(ctx, operation, kind)
	if err != nil {
		return nil, err
	}
	plaintext, err := recovery.DecryptOperatorRecoveryJournalPayload(key, portableJournalAAD(operation, kind), envelope)
	if err != nil {
		return nil, fmt.Errorf("%w: portable %s record: %w", recovery.ErrInvalidTransfer, kind, err)
	}
	return plaintext, nil
}

func sealPortableRecord(key recovery.RecoveryEncryptionKey, operation uuid.UUID, kind PortableRecordKind, body []byte) (recovery.OperatorRecoveryJournalEnvelope, error) {
	if len(body) > portableJournalMaximumBytes {
		return recovery.OperatorRecoveryJournalEnvelope{}, recovery.ErrInvalidTransfer
	}
	return recovery.EncryptOperatorRecoveryJournalPayload(key, uuid.NewString(), portableJournalAAD(operation, kind), body)
}

func writePortableIntent(ctx context.Context, journal PortableRestoreJournal, key recovery.RecoveryEncryptionKey, operation uuid.UUID, body []byte) error {
	sealed, err := sealPortableRecord(key, operation, PortableRecordIntent, body)
	if err != nil {
		return err
	}
	if err := journal.AppendIntent(ctx, operation, sealed); err != nil {
		return err
	}
	return verifyPortableRecord(ctx, journal, key, operation, PortableRecordIntent, body)
}

// writePortableCompletion commits the terminal record with its operator-journal
// and audit derivative in one target transaction, then reads it back.
func writePortableCompletion(ctx context.Context, journal PortableRestoreJournal, key recovery.RecoveryEncryptionKey, record RecoveryCompletionRecord) error {
	body, err := EncodeRecoveryCompletion(record)
	if err != nil {
		return err
	}
	sealed, err := sealPortableRecord(key, record.OperationID, PortableRecordCompletion, body)
	if err != nil {
		return err
	}
	if err := journal.AppendCompletion(ctx, sealed, record); err != nil {
		return err
	}
	return verifyPortableRecord(ctx, journal, key, record.OperationID, PortableRecordCompletion, body)
}

func verifyPortableRecord(ctx context.Context, journal PortableRestoreJournal, key recovery.RecoveryEncryptionKey, operation uuid.UUID, kind PortableRecordKind, body []byte) error {
	readback, err := readPortableRecord(ctx, journal, key, operation, kind)
	if err != nil {
		return fmt.Errorf("read back portable %s record: %w", kind, err)
	}
	if !bytes.Equal(readback, body) {
		return recovery.ErrInvalidTransfer
	}
	return nil
}
func decodePortableStrict(body []byte, value any) error {
	admitted, err := canonicaljson.Canonicalize(body)
	if err != nil {
		return err
	}
	decoder := json.NewDecoder(bytes.NewReader(body))
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(value); err != nil {
		return err
	}
	projected, err := canonicaljson.Marshal(value)
	if err != nil || !bytes.Equal(admitted, projected) {
		return recovery.ErrInvalidTransfer
	}
	return nil
}
func decodePortableIntent(body []byte) (portableRestoreIntent, error) {
	var intent portableRestoreIntent
	if err := decodePortableStrict(body, &intent); err != nil {
		return intent, err
	}
	if intent.SchemaID != portableRestoreIntentSchemaID || intent.OperationID == uuid.Nil || intent.TargetGenerationID == uuid.Nil || intent.StartedAt.IsZero() || intent.BackupSetID == uuid.Nil || intent.ConsistencyPointAt.IsZero() || !isLowerSHA256(intent.TransferSHA256) {
		return intent, recovery.ErrInvalidTransfer
	}
	return intent, nil
}

func admitPortableAge(backup recovery.BackupSet, acknowledged uuid.UUID, now time.Time) error {
	age := now.Sub(backup.ConsistencyPointAt)
	if age < 0 {
		return NewFailure(FailureTransferInvalid, recovery.ErrInvalidTransfer)
	}
	if (age > 24*time.Hour && acknowledged != backup.BackupSetID) || (acknowledged != uuid.Nil && acknowledged != backup.BackupSetID) {
		return NewFailure(FailureStaleBackupUnacknowledged, errors.New("exact stale selection acknowledgement required"))
	}
	return nil
}
