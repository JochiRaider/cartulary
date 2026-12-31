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
	"github.com/JochiRaider/cartulary/internal/platform/objectstore"
	"github.com/JochiRaider/cartulary/internal/platform/postgres/dbport"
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

type PortableRestoreJournalFactory func(dbport.DB) (PortableRestoreJournal, error)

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

// bundleInput is a portable transfer whose staged copy passed verification:
// the copy, the backup its manifest selects, and the storage that reads it.
// The copy and every plaintext read spool of it are unnamed files in the
// target's temporary work. They have no path, so the process reclaims them
// however it ends and no operation leaves any.
type bundleInput struct {
	source     recovery.TransferDirectory
	work       recovery.TemporaryWork
	captured   *recovery.CapturedTransfer
	key        recovery.RecoveryEncryptionKey
	backup     recovery.BackupSet
	digest     string
	stagedOpen bool
}

// closeStaged closes the staged copy once. A replay closes it before it
// decides its result; after a restore has committed, a failed close is
// ignored. Either way cleanup never changes an outcome that is already
// decided, and a failure path keeps its own failure.
func (input *bundleInput) closeStaged() error {
	if !input.stagedOpen {
		return nil
	}
	input.stagedOpen = false
	return errors.Join(input.captured.Close(), input.work.Close())
}

func (input *bundleInput) close() {
	_ = input.closeStaged()
	_ = input.source.Close()
}

// bundleRestore is a portable restore once its target's services are open.
type bundleRestore struct {
	request    RestoreBundleRequest
	deployment Deployment
	input      *bundleInput
	pool       PostgresPool
	objects    objectstore.Store
	journal    PortableRestoreJournal
	failures   PortableRestoreJournal
	lock       *operationLock
	bindings   recovery.TargetBindingDigests
	progress   ProgressSink
}

func (service Service) restoreBundle(ctx context.Context, request RestoreBundleRequest, progress ProgressSink) (Result, error) {
	reportProgress(progress, "preflight", 0, nil)
	deployment, err := service.bundleDeployment(request)
	if err != nil {
		return Result{}, err
	}
	input, err := service.captureBundle(ctx, request, deployment, progress)
	if err != nil {
		return Result{}, err
	}
	defer input.close()
	stored := resultForStoredBackupSet(input.backup)
	if input.backup.BackupSetID != request.ConfirmedBackupSet {
		return stored, NewFailure(FailureConfirmationMismatch, errors.New("confirmed selection differs"))
	}
	if err := admitPortableAge(input.backup, request.AcknowledgedStaleBackup, service.now()); err != nil {
		return stored, err
	}
	result, err := service.restoreCapturedBundle(ctx, request, deployment, input, progress)
	if err != nil {
		stored.Recorded = result.Recorded
		return stored, err
	}
	return result, nil
}

// bundleDeployment loads the target configuration of a portable restore and
// checks its roots. The transfer input must not overlap a target writable
// root, temporary work included, and the owner roots must never contain each
// other.
func (service Service) bundleDeployment(request RestoreBundleRequest) (Deployment, error) {
	if request.OperationID == uuid.Nil || service.OpenTransferDirectory == nil || service.NewPortableJournal == nil || service.LoadRecoveryKey == nil || service.ReleaseIdentity == nil || service.ProjectFailureEvidence == nil {
		return Deployment{}, NewFailure(FailureLocalConfigInvalid, errors.New("portable restore composition unavailable"))
	}
	deployment, err := service.loadDeployment(request.TargetConfigPath)
	if err != nil {
		return Deployment{}, NewFailure(FailureLocalConfigInvalid, err)
	}
	if err := service.requireRestoreTargetOpeners(deployment); err != nil {
		return Deployment{}, NewFailure(FailureLocalConfigInvalid, err)
	}
	roots := []recovery.RootBinding{deployment.BackupStorage, deployment.ReferencePackStorage, deployment.ExportOutputs, deployment.ObjectStorage}
	inputRoot := recovery.RootBinding{BindingKind: "filesystem_root", Path: request.BundleDirectory}
	if restoreRootsOverlap(recovery.RootBinding{BindingKind: "filesystem_root", Path: deployment.TemporaryWorkPath}, inputRoot) {
		return Deployment{}, NewFailure(FailureSameObjectStoreBinding, recovery.ErrInvalidTransfer)
	}
	for i, root := range roots {
		if restoreRootsOverlap(root, inputRoot) {
			return Deployment{}, NewFailure(FailureSameObjectStoreBinding, recovery.ErrInvalidTransfer)
		}
		for _, other := range roots[i+1:] {
			if restoreRootsOverlap(root, other) {
				return Deployment{}, NewFailure(FailureSameObjectStoreBinding, recovery.ErrInvalidTransfer)
			}
		}
	}
	return deployment, nil
}

// captureBundle copies the transfer into the target's temporary work and
// verifies the copy. No target service is open while it runs.
func (service Service) captureBundle(ctx context.Context, request RestoreBundleRequest, deployment Deployment, progress ProgressSink) (_ *bundleInput, err error) {
	key, err := service.LoadRecoveryKey()
	if err != nil {
		return nil, classifyConfigOrSecretFailure(err)
	}
	release, err := service.ReleaseIdentity()
	if err != nil {
		return nil, NewFailure(FailureTransferReleaseMismatch, err)
	}
	source, err := service.OpenTransferDirectory(request.BundleDirectory)
	if err != nil {
		return nil, NewFailure(FailureTransferInvalid, err)
	}
	input := &bundleInput{source: source, key: key}
	defer func() {
		if err != nil {
			input.close()
		}
	}()
	if input.work, err = service.OpenTemporaryWork(deployment.TemporaryWorkPath); err != nil {
		return nil, NewFailure(FailureLocalConfigInvalid, err)
	}
	input.stagedOpen = true
	reportProgress(progress, "artifact_validate", 0, nil)
	catalog := recovery.NewBackupCatalog(nil, nil, service.ExtensionBackups, service.RecoveryStateCatalog, service.MigrationPosition)
	captured, manifest, digest, err := catalog.CaptureTransfer(ctx, source, input.work, key, release)
	input.captured = captured
	if err != nil {
		if errors.Is(err, recovery.ErrTransferReleaseMismatch) {
			return nil, NewFailure(FailureTransferReleaseMismatch, err)
		}
		return nil, NewFailure(FailureTransferInvalid, err)
	}
	input.backup, input.digest = manifest.Selection.BackupSet(), digest
	return input, nil
}

// restoreCapturedBundle opens the target's services, which happens only after
// the immutable encrypted input has passed, takes the operation lock and the
// serving lease, and then answers an exact retry or runs a new restore.
func (service Service) restoreCapturedBundle(ctx context.Context, request RestoreBundleRequest, deployment Deployment, input *bundleInput, progress ProgressSink) (Result, error) {
	pool, err := service.setupPostgres(ctx, deployment)
	if err != nil {
		return Result{}, acquisitionFailure("target postgres", err)
	}
	defer pool.Close()
	if err := service.requireStoppedTarget(ctx, pool); err != nil {
		return Result{}, err
	}
	journal, err := service.NewPortableJournal(pool)
	if err != nil {
		return Result{}, NewFailure(FailureRestoreJournalWrite, err)
	}
	intentBody, intentErr := readPortableRecord(ctx, journal, input.key, request.OperationID, PortableRecordIntent)
	if intentErr != nil && !errors.Is(intentErr, ErrPortableRecordNotFound) {
		return Result{}, NewFailure(FailureRestoreJournalWrite, intentErr)
	}
	objects, err := service.setupObjectStore(ctx, deployment)
	if err != nil {
		return Result{}, acquisitionFailure("target object store", err)
	}
	defer objects.Close()
	// A completed exact retry has its own authenticated completion proof. A
	// new restore must pass full stopped/empty preflight before mutation leases.
	if intentErr != nil {
		if err := service.inspectPristineTarget(ctx, deployment, pool, objects); err != nil {
			return Result{}, err
		}
	}
	lock, err := service.acquireOperationLock(ctx, pool)
	if err != nil {
		return Result{}, err
	}
	defer lock.release()
	// The intent, the succeeded record and every journal read from here on go
	// through the lock. A failed record goes through the pool.
	locked, err := service.NewPortableJournal(lock)
	if err != nil {
		return Result{}, NewFailure(FailureRestoreJournalWrite, err)
	}
	run := bundleRestore{request: request, deployment: deployment, input: input, pool: pool, objects: objects, journal: locked, failures: journal, lock: lock, bindings: deployment.targetBindings(), progress: progress}
	admitted, err := service.leaseBundleTarget(ctx, run, intentBody, intentErr)
	if err != nil {
		return Result{}, err
	}
	defer admitted.close()
	if intentErr == nil {
		return service.replayBundle(ctx, run, admitted.admission, intentBody)
	}
	return service.restoreNewBundle(ctx, run, admitted)
}

// leaseBundleTarget takes the target's serving lease and confirms that the
// intent record read before the lease is unchanged under it.
func (service Service) leaseBundleTarget(ctx context.Context, run bundleRestore, intentBody []byte, intentErr error) (*admittedTarget, error) {
	deployment := run.deployment
	if service.NewTargetAdmission == nil {
		return nil, NewFailure(FailureTargetServingTraffic, errors.New("target admission unavailable"))
	}
	admission, err := service.NewTargetAdmission(ctx, run.pool, minPositiveDuration(deployment.ServingLeaseAcquireTimeout, restoreTargetServingLeaseAcquireMax), deployment.ServingLeaseLossDetection)
	if err != nil {
		return nil, NewFailure(FailureTargetServingTraffic, err)
	}
	admitted := &admittedTarget{admission: admission, bindings: run.bindings, lossDetection: deployment.ServingLeaseLossDetection, observer: service.Observer}
	currentIntent, currentErr := readPortableRecord(admission.Context(), run.journal, run.input.key, run.request.OperationID, PortableRecordIntent)
	if !bytes.Equal(currentIntent, intentBody) || (currentErr == nil) != (intentErr == nil) || (currentErr != nil && !errors.Is(currentErr, ErrPortableRecordNotFound)) {
		admitted.close()
		return nil, NewFailure(FailureTargetMarkerInvalid, errors.New("portable admission changed during exclusion acquisition"))
	}
	return admitted, nil
}

// replayBundle answers an exact retry of a portable restore from its
// authenticated records and reconciles the target's completion.
func (service Service) replayBundle(ctx context.Context, run bundleRestore, admission TargetServingAdmission, intentBody []byte) (Result, error) {
	request, backup, bindings := run.request, run.input.backup, run.bindings
	intent, err := decodePortableIntent(intentBody)
	if err != nil || intent.OperationID != request.OperationID || intent.TransferSHA256 != run.input.digest || intent.TargetBindings != bindings || intent.BackupSetID != backup.BackupSetID || !intent.ConsistencyPointAt.Equal(backup.ConsistencyPointAt) {
		return Result{}, NewFailure(FailureTargetMarkerInvalid, recovery.ErrInvalidTransfer)
	}
	// A terminal retry checks the original admission instant; expiry cannot make
	// the same completed target look pristine or create a new generation.
	marker, err := recovery.ReadTargetMarker(admission.Context(), admission.TargetDatabase())
	if err != nil {
		return Result{}, NewFailure(FailureTargetMarkerInvalid, err)
	}
	generation, err := admitRestoreTargetMarker(marker, RestoreTargetPurpose, bindings, intent.StartedAt)
	if err != nil || generation != intent.TargetGenerationID {
		return Result{}, NewFailure(FailureTargetMarkerInvalid, recovery.ErrInvalidTransfer)
	}
	record, err := service.readBundleCompletion(ctx, run, admission, intent)
	if err != nil {
		return Result{}, err
	}
	generationIdentity := run.input.captured.Backup().GenerationIdentity()
	completion := record.RestoreGeneration
	if completion == nil || completion.TargetGenerationID != generation || !generationIdentity.AdmitsRestoreGeneration(*completion) {
		return Result{}, NewFailure(FailureRestoreJournalWrite, recovery.ErrInvalidTransfer)
	}
	if err := run.input.closeStaged(); err != nil {
		return Result{}, NewFailure(FailureTransferInvalid, err)
	}
	if err := admission.AssertHeld(); err != nil {
		return Result{}, NewFailure(FailureTargetServingTraffic, err)
	}
	identity := restoreControlIdentity(operationRequest{OperationID: request.OperationID, Operation: OperationRestoreBundle}, backup, generationIdentity, run.deployment, generation, RestoreTargetPurpose)
	proof, err := targetCompletionProof(record, identity, generationIdentity)
	if err == nil {
		err = recovery.CheckTargetCompletion(admission.Context(), admission, proof)
	}
	if err != nil {
		return Result{}, NewFailure(FailureRestoreJournalWrite, err)
	}
	// The terminal record committed with its audit summary; only the
	// target state may still have to reach complete.
	if err := recovery.ReconcileTargetCompletion(admission.Context(), admission, proof); err != nil {
		return Result{}, NewFailure(FailureRestoreJournalWrite, err)
	}
	reportProgress(run.progress, "journal_write", 1, intPtr(1))
	reportProgress(run.progress, "finalize", 1, intPtr(1))
	return portableResult(backup, record), nil
}

// readBundleCompletion returns the succeeded terminal record of the restore
// that intent admitted. A missing or unauthenticated completion leaves the
// restore indeterminate. A failed read says nothing about the target.
func (service Service) readBundleCompletion(ctx context.Context, run bundleRestore, admission TargetServingAdmission, intent portableRestoreIntent) (RecoveryCompletionRecord, error) {
	backup := run.input.backup
	body, err := readPortableRecord(admission.Context(), run.journal, run.input.key, run.request.OperationID, PortableRecordCompletion)
	if err != nil && !errors.Is(err, ErrPortableRecordNotFound) && !errors.Is(err, recovery.ErrInvalidTransfer) {
		return RecoveryCompletionRecord{}, journalLookupFailure(ctx, FailureRestoreJournalWrite, err)
	}
	if err != nil {
		return RecoveryCompletionRecord{}, NewFailure(FailureTargetDatabaseNotFresh, fmt.Errorf("indeterminate portable restore requires a fresh target: %w", err))
	}
	record, err := DecodeRecoveryCompletion(body)
	if err != nil || record.OperationID != intent.OperationID || record.Operation != OperationRestoreBundle || !record.StartedAt.Equal(intent.StartedAt) || record.BackupSetID == nil || *record.BackupSetID != backup.BackupSetID || record.TargetBindings == nil || *record.TargetBindings != run.bindings {
		return RecoveryCompletionRecord{}, NewFailure(FailureRestoreJournalWrite, recovery.ErrInvalidTransfer)
	}
	if record.Result != ResultSucceeded {
		return RecoveryCompletionRecord{}, NewFailure(FailureTargetDatabaseNotFresh, errors.New("failed portable restore requires a fresh target"))
	}
	return record, nil
}

// restoreNewBundle runs a portable restore that has no intent record yet.
func (service Service) restoreNewBundle(ctx context.Context, run bundleRestore, admitted *admittedTarget) (Result, error) {
	request, deployment, backup := run.request, run.deployment, run.input.backup
	prepared, err := service.prepareAdmittedTarget(deployment, RestoreTargetPurpose, run.objects, admitted.admission)
	admitted.admission = prepared
	if err != nil {
		return Result{}, err
	}
	generation, ok := admittedTargetGenerationID(prepared)
	if !ok {
		return Result{}, NewFailure(FailureTargetMarkerInvalid, recovery.ErrInvalidTransfer)
	}
	target, err := service.restoreVerificationTarget(deployment, prepared.TargetDatabase(), run.objects, request.OperationID, generation)
	if err != nil {
		return Result{}, NewFailure(FailureRestoreProjectionRebuild, err)
	}
	admitted.generationID, admitted.target, admitted.opened = generation, target, true
	// A still-valid proof is not evidence that target data remained empty or
	// that the target stayed at its migration position.
	if err := service.requireTargetMigrationPosition(prepared.Context(), prepared.TargetDatabase()); err != nil {
		return Result{}, err
	}
	if err := recovery.InspectPristineRestoreTarget(prepared.Context(), target.RestoreTarget, service.ExtensionBackups, service.RecoveryStateCatalog); err != nil {
		return Result{}, NewFailure(FailureTargetDatabaseNotFresh, err)
	}
	intent := portableRestoreIntent{BackupSetID: backup.BackupSetID, ConsistencyPointAt: backup.ConsistencyPointAt, SchemaID: portableRestoreIntentSchemaID, OperationID: request.OperationID, TransferSHA256: run.input.digest, TargetGenerationID: generation, TargetBindings: run.bindings, StartedAt: service.now()}
	body, err := canonicaljson.Marshal(intent)
	if err != nil {
		return Result{}, NewFailure(FailureRestoreJournalWrite, err)
	}
	// The capture verified the backup in the staged copy. Admission and
	// restore use that read; the runner writes nothing to backup storage.
	verified := run.input.captured.Backup()
	generationIdentity := verified.GenerationIdentity()
	identity := restoreControlIdentity(operationRequest{OperationID: request.OperationID, Operation: OperationRestoreBundle}, backup, generationIdentity, deployment, generation, RestoreTargetPurpose)
	runner := recovery.NewRestoreRunner(service.ExtensionBackups, service.RecoveryStateCatalog)
	runner.ReportPhases(phaseProgress(run.progress))
	settlement := bundleSettlement{run: run, admitted: admitted, startedAt: intent.StartedAt, identity: identity, generation: generationIdentity}
	return service.runAdmittedRestore(admitted, runner, verified, identity, restoreSteps{
		admit: func(work context.Context) error {
			return writePortableIntent(work, run.journal, run.input.key, request.OperationID, body)
		},
		refused: func(err error) error { return classifyRestoreFailure(err, false) },
		run: func(work context.Context, target recovery.RestoreVerificationTarget, _ *recovery.FencedRestore) (Result, error) {
			result, err := runner.RestoreBackupSet(work, target.RestoreTarget, backup)
			if err != nil {
				return resultForStoredBackupSet(backup), classifyRestoreFailure(err, false)
			}
			// The restore is committed. The staged copy is unnamed scratch that
			// the process reclaims however it ends, so a failed close does not
			// turn the restored target into a failed one.
			_ = run.input.closeStaged()
			return resultForBackupSet(result.BackupSet, "restore_operation", "cartulary.restore_operation.v1"), nil
		},
		settle: func(outcome *Result, failure *error, fence *recovery.FencedRestore) {
			service.settleBundle(ctx, settlement, outcome, failure, fence)
		},
	})
}

// bundleSettlement is what the terminal record of a portable restore needs.
type bundleSettlement struct {
	run        bundleRestore
	admitted   *admittedTarget
	startedAt  time.Time
	identity   recovery.RestoreTargetIdentity
	generation recovery.RecoveryGenerationIdentity
}

// record is the terminal record for outcome, without its result. The admitted
// identity gives the backup, the target's bindings and its generation, so a
// failed record names them as a succeeded one does.
func (settlement bundleSettlement) record(service Service, outcome Result) RecoveryCompletionRecord {
	outcome = resultForAdmittedRestore(outcome, settlement.identity, settlement.run.input.backup)
	return RecoveryCompletionRecord{
		OperationID: settlement.run.request.OperationID, Operation: OperationRestoreBundle, StartedAt: settlement.startedAt, CompletedAt: service.now(),
		BackupSetID: outcome.BackupSetID, ConsistencyPointAt: outcome.ConsistencyPointAt, ArtifactCounts: artifactCountsFor(outcome.ArtifactRefs),
		RestoreGeneration: outcome.restoreGeneration, TargetBindings: outcome.targetBindings,
	}
}

// settleBundle writes the terminal record of a portable restore. A restore
// that succeeded gets its succeeded record and the target's completion. Any
// failure before a succeeded record is durable gets a failed record instead.
func (service Service) settleBundle(ctx context.Context, settlement bundleSettlement, outcome *Result, failure *error, fence *recovery.FencedRestore) {
	backup := settlement.run.input.backup
	reportProgress(settlement.run.progress, "journal_write", 0, nil)
	if *failure == nil {
		record, written, err := service.completeBundle(settlement, *outcome, fence)
		if err == nil {
			*outcome = portableResult(backup, record)
			return
		}
		*outcome, *failure = resultForStoredBackupSet(backup), err
		if written {
			return
		}
	}
	record, decided := service.failedBundleCompletion(ctx, *failure, settlement.record(service, *outcome))
	*failure = decided
	// The terminal record and its audit summary share target tables that an
	// open restore transaction still locks, so roll it back first. A rollback
	// that fails leaves only the write below to decide.
	_ = fence.Close()
	terminalCtx, cancel := context.WithTimeout(context.WithoutCancel(ctx), terminalEvidenceTimeout)
	defer cancel()
	if writeErr := writePortableCompletion(terminalCtx, settlement.run.failures, settlement.run.input.key, record); writeErr != nil {
		replaceWithJournalFailure(failure, OperationRestoreBundle, writeErr)
		return
	}
	*failure = recordedFailure(*failure)
	outcome.Recorded = record.times()
}

// completeBundle writes the succeeded terminal record and completes the
// target under its proof. written reports that the record is durable, after
// which no failed record may replace it.
func (service Service) completeBundle(settlement bundleSettlement, completed Result, fence *recovery.FencedRestore) (record RecoveryCompletionRecord, written bool, err error) {
	run, admission := settlement.run, settlement.admitted.admission
	record = settlement.record(service, completed)
	record.Result = ResultSucceeded
	if err := writePortableCompletion(admission.Context(), run.journal, run.input.key, record); err != nil {
		return record, false, NewFailure(FailureRestoreJournalWrite, err)
	}
	if err := admission.AssertHeld(); err != nil {
		return record, true, NewFailure(FailureTargetServingTraffic, err)
	}
	proof, err := targetCompletionProof(record, settlement.identity, settlement.generation)
	if err == nil {
		err = fence.Complete(admission.Context(), proof)
	}
	if err != nil {
		return record, true, NewFailure(FailureRestoreJournalWrite, err)
	}
	reportProgress(run.progress, "finalize", 1, intPtr(1))
	return record, true, nil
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

func portableResult(backup recovery.BackupSet, record RecoveryCompletionRecord) Result {
	result := resultForBackupSet(backup, "restore_operation", "cartulary.restore_operation.v1")
	result.restoreGeneration, result.targetBindings = record.RestoreGeneration, record.TargetBindings
	result.Recorded = record.times()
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
