package application

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/JochiRaider/cartulary/internal/modules/recovery"
	"github.com/JochiRaider/cartulary/internal/modules/recovery/restorecontract"
	"github.com/JochiRaider/cartulary/internal/platform/objectstore"
	"github.com/JochiRaider/cartulary/internal/platform/postgres"
	"github.com/JochiRaider/cartulary/internal/platform/postgres/dbport"
	"github.com/JochiRaider/cartulary/internal/platform/recoverystate"
	"github.com/JochiRaider/cartulary/internal/platform/workbookprobe"
)

const (
	recoveryOperationAdvisoryLockKey int64 = 401010
	terminalEvidenceTimeout                = 30 * time.Second
)

type PostgresPool interface {
	dbport.DB
	Close()
}

// Deployment is the recovery-owned projection of an admitted deployment.
// Resource factories are application-owned closures so recovery never receives
// or interprets the complete deployment configuration.
type Deployment struct {
	DatabaseStorage      recovery.RootBinding
	ObjectStorage        recovery.RootBinding
	ReferencePackStorage recovery.RootBinding
	ExportOutputs        recovery.RootBinding
	BackupStorage        recovery.RootBinding
	// BackupSettings is the resolved managed_service BackupStorage, separated
	// from ObjectSettings before any storage access. It is zero for
	// filesystem_root.
	BackupSettings objectstore.Settings
	// TemporaryWorkPath is roots.temporary_work. Service.OpenTemporaryWork
	// opens it for unnamed private files: portable restore's input and read
	// spools, and the binding-proof scratch of capture and restore.
	TemporaryWorkPath          string
	PostgresSettings           postgres.Settings
	ObjectSettings             objectstore.Settings
	OpenPostgres               func(context.Context) (PostgresPool, error)
	OpenObjectStore            func(context.Context) (objectstore.Store, error)
	OpenReferencePacks         func() (recovery.ReferencePackStorage, error)
	OpenExportOutputs          func() (recovery.RootObjectStorage, error)
	OpenBackup                 func(context.Context) (recovery.BackupStorage, error)
	ServingLeaseAcquireTimeout time.Duration
	ServingLeaseLossDetection  time.Duration
}

func (deployment Deployment) targetBindings() recovery.TargetBindingDigests {
	return recovery.TargetBindingDigestsFor(recovery.TargetBindingInputs{
		DatabaseStorage: deployment.DatabaseStorage, ObjectStorage: deployment.ObjectStorage,
		ReferencePackStorage: deployment.ReferencePackStorage, ExportOutputs: deployment.ExportOutputs,
		PostgresSettings: deployment.PostgresSettings, ObjectSettings: deployment.ObjectSettings,
	})
}

// requireRestoreTargetOpeners rejects a target that cannot supply every
// restore participant: the deployment's openers, and the temporary-work opener
// that stages the target's proof scratch. Each restore entry point checks it
// once, after loading the target configuration and before opening any
// resource, so no later stage tests an opener or skips a participant it lacks.
func (service Service) requireRestoreTargetOpeners(deployment Deployment) error {
	switch {
	case deployment.OpenPostgres == nil:
		return errors.New("restore target postgres opener is required")
	case deployment.OpenObjectStore == nil:
		return errors.New("restore target object-store opener is required")
	case deployment.OpenReferencePacks == nil:
		return errors.New("restore target Reference Pack storage opener is required")
	case deployment.OpenExportOutputs == nil:
		return errors.New("restore target export-output storage opener is required")
	case service.OpenTemporaryWork == nil:
		return errors.New("restore target temporary work opener is required")
	}
	return nil
}

type DeploymentLoader func(string) (Deployment, error)
type ProjectionServicesFactory func(dbport.DB) (restorecontract.ProjectionRebuilder, workbookprobe.Executor, error)
type EvidenceRecoveryProviderFactory func(dbport.DB) recovery.EvidenceRecoveryProvider
type FailureEvidenceProjector func(FailureKind) (code string, reasonCode string)
type RecoveryStateCoverageValidator func(context.Context, dbport.DB, *recoverystate.Catalog) error
type CaptureFactory func(
	PostgresPool,
	objectstore.Store,
	recovery.ObjectSource,
	recovery.ObjectSource,
	recovery.BackupStorage,
	*recoverystate.Catalog,
	recovery.PrivateStaging,
) (*recovery.CaptureService, error)

type Service struct {
	OpenTransferDirectory  func(string) (recovery.TransferDirectory, error)
	NewPortableJournal     PortableRestoreJournalFactory
	OpenTemporaryWork      func(path string) (recovery.TemporaryWork, error)
	LoadRecoveryKey        func() (recovery.RecoveryEncryptionKey, error)
	NewTransferDirectory   func(context.Context, string, uuid.UUID, recovery.TransferStageOwner) (recovery.TransferDirectory, error)
	ReleaseIdentity        func() (string, error)
	LoadDeployment         DeploymentLoader
	NewProjectionServices  ProjectionServicesFactory
	NewEvidenceProvider    EvidenceRecoveryProviderFactory
	NewEvidenceRepository  RecoveryEvidenceRepositoryFactory
	NewTargetAdmission     TargetServingAdmissionFactory
	InspectStoppedTarget   func(context.Context, PostgresPool) error
	ProjectFailureEvidence FailureEvidenceProjector
	ExtensionBackups       *recovery.ExtensionBackupCatalog
	RecoveryStateCatalog   *recoverystate.Catalog
	ValidateStateCoverage  RecoveryStateCoverageValidator
	NewCapture             CaptureFactory
	Now                    func() time.Time
}

var _ Facade = Service{}

type operationRequest struct {
	OperationID        uuid.UUID
	Operation          Operation
	AttemptID          *string
	StartedAt          time.Time
	SourceConfigPath   string
	TargetConfigPath   string
	ConfirmedBackupSet uuid.UUID
	AttemptTimeout     time.Duration
	BackupSetID        *uuid.UUID
	ConsistencyPointAt *time.Time
	ArtifactKinds      []string
}

func (service Service) BackupInspectLatest(ctx context.Context, request BackupInspectLatestRequest, progress ProgressSink) (Result, error) {
	result, err := service.backupInspectLatest(ctx, operationRequest{
		OperationID:      request.OperationID,
		Operation:        OperationBackupInspectLatest,
		StartedAt:        service.now(),
		SourceConfigPath: request.SourceConfigPath,
	}, progress)
	return result, operationFailure(ctx, OperationBackupInspectLatest, err)
}

func (service Service) BackupCreate(ctx context.Context, request BackupCreateRequest, progress ProgressSink) (Result, error) {
	result, err := service.backupCreate(ctx, operationRequest{
		OperationID:      request.OperationID,
		Operation:        OperationBackupCreate,
		StartedAt:        service.now(),
		SourceConfigPath: request.SourceConfigPath,
	}, progress)
	return result, operationFailure(ctx, OperationBackupCreate, err)
}

func (service Service) RestoreLatest(ctx context.Context, request RestoreLatestRequest, progress ProgressSink) (Result, error) {
	result, err := service.runRestoreLatest(ctx, operationRequest{
		OperationID:        request.OperationID,
		Operation:          OperationRestoreLatest,
		StartedAt:          service.now(),
		SourceConfigPath:   request.SourceConfigPath,
		TargetConfigPath:   request.TargetConfigPath,
		ConfirmedBackupSet: request.ConfirmedBackupSet,
	}, progress)
	return result, operationFailure(ctx, OperationRestoreLatest, err)
}

func (service Service) RestoreVerifyLatest(ctx context.Context, request RestoreVerifyLatestRequest, progress ProgressSink) (Result, error) {
	result, err := service.runRestoreVerifyLatest(ctx, operationRequest{
		OperationID:      request.OperationID,
		Operation:        OperationRestoreVerifyLatest,
		StartedAt:        service.now(),
		SourceConfigPath: request.SourceConfigPath,
		TargetConfigPath: request.TargetConfigPath,
	}, progress)
	return result, operationFailure(ctx, OperationRestoreVerifyLatest, err)
}

func (service Service) RestoreVerifyDue(ctx context.Context, request RestoreVerifyDueRequest, progress ProgressSink) (Result, error) {
	result, err := service.runRestoreVerifyDue(ctx, operationRequest{
		OperationID:      request.OperationID,
		Operation:        OperationRestoreVerifyDue,
		StartedAt:        service.now(),
		SourceConfigPath: request.SourceConfigPath,
		TargetConfigPath: request.TargetConfigPath,
		AttemptTimeout:   request.AttemptTimeout,
	}, progress)
	return result, operationFailure(ctx, OperationRestoreVerifyDue, err)
}

func (service Service) backupInspectLatest(ctx context.Context, parsed operationRequest, progress ProgressSink) (Result, error) {
	reportProgress(progress, "preflight", 0, nil)
	source, err := service.openSourceRuntime(ctx, parsed.SourceConfigPath)
	if err != nil {
		return Result{}, err
	}
	defer source.Close()
	reportProgress(progress, "catalog_select", 0, nil)
	backupSet, err := recovery.NewBackupCatalog(
		recovery.NewStore(source.pool),
		source.backups,
		service.ExtensionBackups,
		service.RecoveryStateCatalog,
	).RestoreCandidateBackup(ctx, service.now())
	if err != nil {
		return Result{}, classifyAdmissionFailure(err)
	}
	reportProgress(progress, "artifact_validate", 0, nil)
	reportProgress(progress, "finalize", 1, intPtr(1))
	return resultForBackupSet(backupSet, "backup_attestation", "cartulary.backup_attestation.v1"), nil
}

func (service Service) backupCreate(ctx context.Context, parsed operationRequest, progress ProgressSink) (outcome Result, err error) {
	reportProgress(progress, "preflight", 0, nil)
	source, err := service.openSourceRuntime(ctx, parsed.SourceConfigPath)
	if err != nil {
		return Result{}, err
	}
	defer source.Close()
	lock, err := service.acquireOperationLock(ctx, source.pool)
	if err != nil {
		return Result{}, err
	}
	defer lock.release()
	prior, err := service.priorOperationEvidence(ctx, source.pool, parsed)
	if err != nil {
		return Result{}, journalLookupFailure(ctx, FailureBackupJournalWrite, err)
	}
	if prior.Exists() {
		return service.replayBackupCreate(ctx, source.pool, prior, progress)
	}
	// The candidate is allocated, and its ID recorded in the admission record,
	// before any artifact is written under it (Core 01 REQ-01-596 step 2).
	backupSetID := uuid.New()
	parsed.BackupSetID = &backupSetID
	if err := service.recordRecoveryStart(ctx, source.pool, parsed); err != nil {
		return Result{}, err
	}
	defer func() { service.finishJournalAndAudit(ctx, source.pool, parsed, outcome, &err) }()
	if err := service.validateRecoveryStateCatalog(ctx, source.pool); err != nil {
		return Result{}, NewFailure(FailureBackupPublication, err)
	}

	consistencyPointAt := service.now()
	objectStore, err := service.setupObjectStore(ctx, source.deployment)
	if err != nil {
		return resultForCandidate(backupSetID, consistencyPointAt), NewFailure(FailureBackupObject, fmt.Errorf("open object store: %w", err))
	}
	defer func() { _ = objectStore.Close() }()
	if service.NewCapture == nil {
		return resultForCandidate(backupSetID, consistencyPointAt), NewFailure(
			FailureBackupPublication,
			errors.New("backup capture assembly is unavailable"),
		)
	}
	if source.deployment.OpenReferencePacks == nil {
		return resultForCandidate(backupSetID, consistencyPointAt), NewFailure(FailureBackupPublication, errors.New("reference pack recovery storage is required"))
	}
	referencePacks, err := source.deployment.OpenReferencePacks()
	if err != nil {
		return resultForCandidate(backupSetID, consistencyPointAt), NewFailure(FailureBackupObject, err)
	}
	defer referencePacks.Close()
	if source.deployment.OpenExportOutputs == nil {
		return resultForCandidate(backupSetID, consistencyPointAt), NewFailure(FailureBackupPublication, errors.New("export recovery storage is required"))
	}
	exports, err := source.deployment.OpenExportOutputs()
	if err != nil {
		return resultForCandidate(backupSetID, consistencyPointAt), NewFailure(FailureBackupObject, err)
	}
	defer exports.Close()
	if service.OpenTemporaryWork == nil {
		return resultForCandidate(backupSetID, consistencyPointAt), NewFailure(FailureBackupPublication, errors.New("temporary work opener is required"))
	}
	proofScratch, err := service.OpenTemporaryWork(source.deployment.TemporaryWorkPath)
	if err != nil {
		return resultForCandidate(backupSetID, consistencyPointAt), NewFailure(FailureBackupPublication, err)
	}
	defer proofScratch.Close()
	capture, err := service.NewCapture(source.pool, objectStore, referencePacks, exports, source.backups, service.RecoveryStateCatalog, proofScratch)
	if err != nil {
		return resultForCandidate(backupSetID, consistencyPointAt), NewFailure(FailureBackupPublication, err)
	}
	reportProgress(progress, "postgres_backup", 0, nil)
	reportProgress(progress, "object_backup", 0, nil)
	captured, err := capture.Capture(ctx, recovery.CaptureParams{
		SourceBindings:     source.deployment.targetBindings(),
		BackupSetID:        backupSetID,
		ConsistencyPointAt: consistencyPointAt,
		CreatedAt:          consistencyPointAt,
		RetainedUntil:      consistencyPointAt.Add(recovery.MinimumRetentionDuration),
	})
	if err != nil {
		return resultForCandidate(backupSetID, consistencyPointAt), classifyCaptureFailure(fmt.Errorf("capture backup: %w", err))
	}
	reportProgress(progress, "attestation_write", 0, nil)
	if err := lock.assertHeld(ctx); err != nil {
		return resultForCandidate(backupSetID, consistencyPointAt), err
	}
	backupSet, err := recovery.NewStore(source.pool).PublishCapturedBackup(ctx, captured)
	if err != nil {
		return resultForCandidate(backupSetID, consistencyPointAt), NewFailure(FailureBackupAttestationWrite, fmt.Errorf("publish backup attestation: %w", err))
	}
	if err := recovery.NewBackupCatalog(recovery.NewStore(source.pool), source.backups, service.ExtensionBackups, service.RecoveryStateCatalog).VerifyBackupSetDurability(ctx, backupSet); err != nil {
		return resultForBackupSet(backupSet, "backup_attestation", "cartulary.backup_attestation.v1"), NewFailure(FailureBackupArtifactReadback, fmt.Errorf("verify captured backup durability: %w", err))
	}
	reportProgress(progress, "journal_write", 0, nil)
	reportProgress(progress, "finalize", 1, intPtr(1))
	return resultForBackupSet(backupSet, "backup_attestation", "cartulary.backup_attestation.v1"), nil
}

func (service Service) runRestoreLatest(ctx context.Context, parsed operationRequest, progress ProgressSink) (outcome Result, err error) {
	reportProgress(progress, "preflight", 0, nil)
	live, err := service.openRestoreRuntime(ctx, parsed)
	if err != nil {
		return Result{}, err
	}
	defer live.Close()
	var admission TargetServingAdmission
	defer func() { releaseTargetAdmission(admission, live.target.ServingLeaseLossDetection) }()
	if err := service.validateRecoveryStateCatalog(ctx, live.sourcePool); err != nil {
		return Result{}, NewFailure(FailureRestoreInvariantCheck, err)
	}
	sourceStore := recovery.NewStore(live.sourcePool)
	backupSet, err := recovery.NewBackupCatalog(
		sourceStore,
		live.backups,
		service.ExtensionBackups,
		service.RecoveryStateCatalog,
	).RestoreCandidateBackup(ctx, service.now())
	if err != nil {
		return Result{}, classifyAdmissionFailure(err)
	}
	if backupSet.BackupSetID != parsed.ConfirmedBackupSet {
		return resultForStoredBackupSet(backupSet), NewFailure(
			FailureConfirmationMismatch,
			errors.New("confirmed backup_set_id does not match latest retained backup"),
		)
	}
	generationIdentity, err := recovery.NewBackupCatalog(
		sourceStore,
		live.backups,
		service.ExtensionBackups,
		service.RecoveryStateCatalog,
	).RecoveryGenerationIdentity(ctx, backupSet)
	if err != nil {
		return resultForStoredBackupSet(backupSet), classifyAdmissionFailure(err)
	}
	if err := requireDistinctRestoreTarget(parsed.SourceConfigPath, parsed.TargetConfigPath, live.source, live.target); err != nil {
		return resultForStoredBackupSet(backupSet), err
	}
	if err := service.requireStoppedTarget(ctx, live.targetPool); err != nil {
		return resultForStoredBackupSet(backupSet), err
	}
	if replay, found, replayErr := service.replaySuccessfulRestore(ctx, live.sourcePool, parsed, backupSet, generationIdentity, live.target, live.targetPool); replayErr != nil {
		return resultForStoredBackupSet(backupSet), journalLookupFailure(ctx, FailureRestoreJournalWrite, replayErr)
	} else if found {
		reportProgress(progress, "journal_write", 0, nil)
		reportProgress(progress, "finalize", 1, intPtr(1))
		return replay, nil
	}
	if err := service.preflightRestoreTarget(ctx, parsed.SourceConfigPath, parsed.TargetConfigPath, live.source, live.target, live.targetPool, live.targetObjects); err != nil {
		return resultForStoredBackupSet(backupSet), err
	}
	lock, err := service.acquireOperationLock(ctx, live.sourcePool)
	if err != nil {
		return Result{}, err
	}
	defer lock.release()
	if err := service.requireUnusedRestoreOperation(ctx, live.sourcePool, parsed); err != nil {
		return resultForStoredBackupSet(backupSet), journalLookupFailure(ctx, FailureRestoreJournalWrite, err)
	}
	admission, err = service.acquireTargetAdmission(ctx, live.target, live.targetPool, RestoreTargetPurpose, live.targetObjects)
	if err != nil {
		return resultForStoredBackupSet(backupSet), err
	}
	targetGenerationID, ok := admittedTargetGenerationID(admission)
	if !ok {
		return resultForStoredBackupSet(backupSet), NewFailure(FailureTargetMarkerInvalid, errors.New("restore target generation was not retained after admission"))
	}
	if err := service.preflightRestoreTarget(admission.Context(), parsed.SourceConfigPath, parsed.TargetConfigPath, live.source, live.target, live.targetPool, live.targetObjects); err != nil {
		return resultForStoredBackupSet(backupSet), err
	}
	target, err := service.restoreTarget(live.target, admission.TargetDatabase(), live.targetObjects, parsed.OperationID, targetGenerationID)
	if err != nil {
		return resultForStoredBackupSet(backupSet), NewFailure(FailureRestoreProjectionRebuild, err)
	}
	defer target.ReferencePacks.Close()
	defer target.ExportOutputs.Close()
	defer target.ProofScratch.Close()
	runner := recovery.NewRestoreRunner(live.backups, service.ExtensionBackups, service.RecoveryStateCatalog)
	identity := restoreControlIdentity(parsed, backupSet, generationIdentity, live.target, targetGenerationID, RestoreTargetPurpose)
	var fence *recovery.FencedRestore
	started := false
	defer func() {
		if fence != nil {
			_ = fence.Close()
		}
	}()
	defer func() {
		if started {
			outcome = resultForAdmittedRestore(outcome, identity, backupSet)
			service.finishAdmittedRestore(admission.Context(), live.sourcePool, parsed, outcome, &err, fence, identity, generationIdentity)
		}
	}()
	fence, err = runner.AdmitRestore(admission.Context(), admission, target, backupSet, identity, func(work context.Context) error {
		err := service.recordRecoveryStart(work, live.sourcePool, parsed)
		started = err == nil
		return err
	})
	if err != nil {
		return resultForStoredBackupSet(backupSet), classifyRestoreFailure(err, false)
	}
	target = fence.Target()
	reportProgress(progress, "postgres_restore", 0, nil)
	reportProgress(progress, "object_restore", 0, nil)
	reportProgress(progress, "projection_rebuild", 0, nil)
	reportProgress(progress, "invariant_check", 0, nil)
	result, err := runner.RestoreBackupSet(admission.Context(), target, backupSet)
	if admissionErr := admission.AssertHeld(); admissionErr != nil {
		return resultForStoredBackupSet(backupSet), NewFailure(FailureTargetServingTraffic, admissionErr)
	}
	if err != nil {
		return resultForStoredBackupSet(backupSet), classifyRestoreFailure(err, false)
	}
	// The terminal record and the target completion that admits the target
	// to serving follow this return.
	if err := lock.assertHeld(admission.Context()); err != nil {
		return resultForStoredBackupSet(backupSet), err
	}
	reportProgress(progress, "journal_write", 0, nil)
	reportProgress(progress, "finalize", 1, intPtr(1))
	outcome = resultForBackupSet(result.BackupSet, "restore_operation", "cartulary.restore_operation.v1")
	bindings := live.target.targetBindings()
	outcome.targetBindings = &bindings
	return outcome, nil
}

func (service Service) runRestoreVerifyLatest(ctx context.Context, parsed operationRequest, progress ProgressSink) (outcome Result, err error) {
	reportProgress(progress, "preflight", 0, nil)
	live, err := service.openRestoreRuntime(ctx, parsed)
	if err != nil {
		return Result{}, err
	}
	defer live.Close()
	var admission TargetServingAdmission
	defer func() { releaseTargetAdmission(admission, live.target.ServingLeaseLossDetection) }()
	if err := service.validateRecoveryStateCatalog(ctx, live.sourcePool); err != nil {
		return Result{}, NewFailure(FailureVerificationInvariantCheck, err)
	}
	if err := requireDistinctRestoreTarget(parsed.SourceConfigPath, parsed.TargetConfigPath, live.source, live.target); err != nil {
		return Result{}, err
	}
	sourceStore := recovery.NewStore(live.sourcePool)
	backupSet, err := recovery.NewBackupCatalog(sourceStore, live.backups, service.ExtensionBackups, service.RecoveryStateCatalog).RestoreCandidateBackup(ctx, service.now())
	if err != nil {
		return Result{}, classifyAdmissionFailure(err)
	}
	generationIdentity, err := recovery.NewBackupCatalog(sourceStore, live.backups, service.ExtensionBackups, service.RecoveryStateCatalog).RecoveryGenerationIdentity(ctx, backupSet)
	if err != nil {
		return resultForStoredBackupSet(backupSet), classifyAdmissionFailure(err)
	}
	if err := service.requireStoppedTarget(ctx, live.targetPool); err != nil {
		return resultForStoredBackupSet(backupSet), err
	}
	if replay, found, replayErr := service.replaySuccessfulRestore(ctx, live.sourcePool, parsed, backupSet, generationIdentity, live.target, live.targetPool); replayErr != nil {
		return resultForStoredBackupSet(backupSet), journalLookupFailure(ctx, FailureVerificationJournalWrite, replayErr)
	} else if found {
		return replay, nil
	}
	if err := service.preflightRestoreTarget(ctx, parsed.SourceConfigPath, parsed.TargetConfigPath, live.source, live.target, live.targetPool, live.targetObjects); err != nil {
		return resultForStoredBackupSet(backupSet), err
	}
	lock, err := service.acquireOperationLock(ctx, live.sourcePool)
	if err != nil {
		return Result{}, err
	}
	defer lock.release()
	if err := service.requireUnusedRestoreOperation(ctx, live.sourcePool, parsed); err != nil {
		return resultForStoredBackupSet(backupSet), journalLookupFailure(ctx, FailureVerificationJournalWrite, err)
	}
	admission, err = service.acquireTargetAdmission(ctx, live.target, live.targetPool, RestoreVerificationTargetPurpose, live.targetObjects)
	if err != nil {
		return Result{}, err
	}
	if err := service.preflightRestoreTarget(admission.Context(), parsed.SourceConfigPath, parsed.TargetConfigPath, live.source, live.target, live.targetPool, live.targetObjects); err != nil {
		return Result{}, err
	}
	basis, err := service.restoreVerificationBasisForConfigs(live.source, live.target)
	if err != nil {
		return Result{}, NewFailure(FailureVerificationInvariantCheck, err)
	}
	targetGenerationID, ok := admittedTargetGenerationID(admission)
	if !ok {
		return Result{}, NewFailure(FailureTargetMarkerInvalid, errors.New("restore target generation was not retained after admission"))
	}
	target, err := service.restoreVerificationTarget(live.target, admission.TargetDatabase(), live.targetObjects, parsed.OperationID, targetGenerationID)
	if err != nil {
		return Result{}, NewFailure(FailureVerificationProjectionRebuild, err)
	}
	defer target.ReferencePacks.Close()
	defer target.ExportOutputs.Close()
	defer target.ProofScratch.Close()
	reportProgress(progress, "postgres_restore", 0, nil)
	reportProgress(progress, "object_restore", 0, nil)
	reportProgress(progress, "projection_rebuild", 0, nil)
	reportProgress(progress, "invariant_check", 0, nil)
	reportProgress(progress, "workbook_probe", 0, nil)
	runner := recovery.NewRestoreRunner(live.backups, service.ExtensionBackups, service.RecoveryStateCatalog)
	verify := recovery.NewRestoreVerificationService(lockedVerifications{store: sourceStore, lock: lock}, runner)
	identity := restoreControlIdentity(parsed, backupSet, generationIdentity, live.target, targetGenerationID, RestoreVerificationTargetPurpose)
	var fence *recovery.FencedRestore
	started := false
	defer func() {
		if fence != nil {
			_ = fence.Close()
		}
	}()
	defer func() {
		if started {
			outcome = resultForAdmittedRestore(outcome, identity, backupSet)
			service.finishAdmittedRestore(admission.Context(), live.sourcePool, parsed, outcome, &err, fence, identity, generationIdentity)
		}
	}()
	fence, err = runner.AdmitRestore(admission.Context(), admission, target.RestoreTarget, backupSet, identity, func(work context.Context) error {
		err := service.recordRecoveryStart(work, live.sourcePool, parsed)
		started = err == nil
		return err
	})
	if err != nil {
		return resultForStoredBackupSet(backupSet), classifyRestoreFailure(err, true)
	}
	target.RestoreTarget = fence.Target()
	result, err := verify.VerifyBackupSetAttempt(admission.Context(), target, backupSet, basis, parsed.OperationID)
	outcome = resultForStoredBackupSet(result.BackupSet)
	bindings := live.target.targetBindings()
	outcome.targetBindings = &bindings
	if result.RunID != uuid.Nil {
		outcome.ArtifactRefs = append(outcome.ArtifactRefs, artifactRefFor("restore_verification", recovery.RestoreVerificationArtifactSchemaID, "restore_verification:"+result.RunID.String(), outcome.BackupSetID))
	}
	if admissionErr := admission.AssertHeld(); admissionErr != nil {
		return outcome, NewFailure(FailureTargetServingTraffic, admissionErr)
	}
	if err != nil {
		return outcome, classifyRestoreFailure(err, true)
	}
	reportProgress(progress, "attestation_update", 0, nil)
	reportProgress(progress, "journal_write", 0, nil)
	reportProgress(progress, "finalize", 1, intPtr(1))
	return outcome, nil
}

func (service Service) runRestoreVerifyDue(ctx context.Context, parsed operationRequest, progress ProgressSink) (outcome Result, err error) {
	reportProgress(progress, "preflight", 0, nil)
	if parsed.AttemptTimeout <= 0 {
		return Result{}, NewFailure(FailureLocalConfigInvalid, errors.New("restore verification attempt timeout must be positive"))
	}
	live, err := service.openRestoreRuntime(ctx, parsed)
	if err != nil {
		return Result{}, err
	}
	defer live.Close()
	if err := service.validateRecoveryStateCatalog(ctx, live.sourcePool); err != nil {
		return Result{}, NewFailure(FailureVerificationInvariantCheck, err)
	}
	if err := requireDistinctRestoreTarget(parsed.SourceConfigPath, parsed.TargetConfigPath, live.source, live.target); err != nil {
		return Result{}, err
	}
	basis, err := service.restoreVerificationBasisForConfigs(live.source, live.target)
	if err != nil {
		return Result{}, NewFailure(FailureVerificationInvariantCheck, err)
	}
	sourceStore := recovery.NewStore(live.sourcePool)
	catalog := recovery.NewBackupCatalog(
		sourceStore,
		live.backups,
		service.ExtensionBackups,
		service.RecoveryStateCatalog,
	)
	due, err := catalog.ListBackupsDueForRestoreVerification(ctx, service.now(), basis)
	if err != nil {
		return Result{}, classifyAdmissionFailure(err)
	}
	if len(due) == 0 {
		outcome = Result{ArtifactRefs: []ArtifactRef{}, Status: ResultNoOp}
		if err := service.requireUnusedOperation(ctx, live.sourcePool, parsed); err != nil {
			return Result{}, err
		}
		if err := service.recordRecoveryStart(ctx, live.sourcePool, parsed); err != nil {
			return Result{}, err
		}
		defer func() { service.finishJournalAndAudit(ctx, live.sourcePool, parsed, outcome, &err) }()
		reportProgress(progress, "journal_write", 0, nil)
		reportProgress(progress, "finalize", 0, intPtr(0))
		return outcome, nil
	}
	runner := recovery.NewRestoreRunner(live.backups, service.ExtensionBackups, service.RecoveryStateCatalog)
	outcome, err = executeDueVerificationBatch(
		ctx,
		due,
		parsed.AttemptTimeout,
		func() uuid.UUID { return uuid.New() },
		func(attemptCtx context.Context, backupSet recovery.BackupSet, attemptID uuid.UUID) (Result, error, bool) {
			return service.runRestoreVerifyDueAttempt(
				attemptCtx,
				parsed,
				progress,
				live,
				catalog,
				runner,
				backupSet,
				basis,
				attemptID,
			)
		},
	)
	if err == nil {
		reportProgress(progress, "finalize", len(due), intPtr(len(due)))
	}
	return outcome, err
}

func (service Service) runRestoreVerifyDueAttempt(
	ctx context.Context,
	parsed operationRequest,
	progress ProgressSink,
	live *restoreRuntime,
	catalog *recovery.BackupCatalog,
	runner *recovery.RestoreRunner,
	backupSet recovery.BackupSet,
	basis recovery.RestoreVerificationBasis,
	attemptID uuid.UUID,
) (outcome Result, attemptErr error, stop bool) {
	outcome = resultForStoredBackupSet(backupSet)
	attemptIDText := attemptID.String()
	backupSetID := backupSet.BackupSetID
	consistencyPointAt := backupSet.ConsistencyPointAt.UTC()
	attemptRequest := parsed
	attemptRequest.AttemptID = &attemptIDText
	attemptRequest.StartedAt = service.now()
	attemptRequest.BackupSetID = &backupSetID
	attemptRequest.ConsistencyPointAt = &consistencyPointAt
	attemptRequest.ArtifactKinds = []string{"restore_verification"}

	if err := service.requireStoppedTarget(ctx, live.targetPool); err != nil {
		return outcome, dueAttemptContextFailure(ctx, err), true
	}
	if err := service.preflightRestoreTarget(ctx, parsed.SourceConfigPath, parsed.TargetConfigPath, live.source, live.target, live.targetPool, live.targetObjects); err != nil {
		return outcome, dueAttemptContextFailure(ctx, err), true
	}
	lock, err := service.acquireOperationLock(ctx, live.sourcePool)
	if err != nil {
		return outcome, dueAttemptContextFailure(ctx, err), true
	}
	defer lock.release()
	// Each attempt publishes its verification result under its own lock.
	verify := recovery.NewRestoreVerificationService(lockedVerifications{store: recovery.NewStore(live.sourcePool), lock: lock}, runner)
	generationIdentity, ended := service.checkDueBackupBeforeAdmission(ctx, live.sourcePool, attemptRequest, catalog, verify, backupSet, basis, attemptID)
	if ended != nil {
		return outcome, ended.err, ended.stop
	}

	var admission TargetServingAdmission
	defer func() { releaseTargetAdmission(admission, live.target.ServingLeaseLossDetection) }()

	admission, attemptErr = service.acquireTargetAdmission(ctx, live.target, live.targetPool, RestoreVerificationTargetPurpose, live.targetObjects)
	if attemptErr != nil {
		return outcome, dueAttemptContextFailure(ctx, attemptErr), true
	}
	if attemptErr = service.preflightRestoreTarget(
		admission.Context(),
		parsed.SourceConfigPath,
		parsed.TargetConfigPath,
		live.source,
		live.target,
		live.targetPool,
		live.targetObjects,
	); attemptErr != nil {
		return outcome, dueAttemptContextFailure(admission.Context(), attemptErr), true
	}
	targetGenerationID, ok := admittedTargetGenerationID(admission)
	if !ok {
		return outcome, NewFailure(FailureTargetMarkerInvalid, errors.New("restore target generation was not retained after admission")), true
	}

	target, attemptErr := service.restoreVerificationTarget(live.target, admission.TargetDatabase(), live.targetObjects, parsed.OperationID, targetGenerationID)
	if attemptErr != nil {
		attemptErr = NewFailure(FailureVerificationProjectionRebuild, attemptErr)
		return outcome, attemptErr, true
	}
	defer target.ReferencePacks.Close()
	defer target.ExportOutputs.Close()
	defer target.ProofScratch.Close()
	identity := restoreControlIdentity(attemptRequest, backupSet, generationIdentity, live.target, targetGenerationID, RestoreVerificationTargetPurpose)
	var fence *recovery.FencedRestore
	started := false
	defer func() {
		if fence != nil {
			_ = fence.Close()
		}
	}()
	defer func() {
		if !started {
			return
		}
		outcome = resultForAdmittedRestore(outcome, identity, backupSet)
		reportProgress(progress, "journal_write", 0, nil)
		service.finishJournalAndAudit(ctx, live.sourcePool, attemptRequest, outcome, &attemptErr)
		if kind, ok := FailureKindOf(attemptErr); ok && kind == FailureVerificationJournalWrite {
			stop = true
		}
	}()
	fence, attemptErr = verify.AdmitRestore(admission.Context(), admission, target, backupSet, identity, func(work context.Context) error {
		err := service.recordRecoveryStart(work, live.sourcePool, attemptRequest)
		started = err == nil
		return err
	})
	if attemptErr != nil {
		return outcome, dueAttemptContextFailure(admission.Context(), classifyRestoreFailure(attemptErr, true)), true
	}
	target.RestoreTarget = fence.Target()

	reportProgress(progress, "postgres_restore", 0, nil)
	reportProgress(progress, "object_restore", 0, nil)
	reportProgress(progress, "projection_rebuild", 0, nil)
	reportProgress(progress, "invariant_check", 0, nil)
	reportProgress(progress, "workbook_probe", 0, nil)
	result, verifyErr := verify.VerifyBackupSetAttempt(admission.Context(), target, backupSet, basis, attemptID)
	bindings := live.target.targetBindings()
	outcome.targetBindings = &bindings
	if result.ArtifactProof.Key != "" && result.RunID == attemptID {
		outcome.ArtifactRefs = append(outcome.ArtifactRefs, artifactRefFor(
			"restore_verification",
			recovery.RestoreVerificationArtifactSchemaID,
			"restore_verification:"+attemptIDText,
			&backupSetID,
		))
	}
	if admissionErr := admission.AssertHeld(); admissionErr != nil {
		return outcome, NewFailure(FailureTargetServingTraffic, admissionErr), true
	}
	if verifyErr != nil {
		attemptErr = dueAttemptContextFailure(admission.Context(), classifyRestoreFailure(verifyErr, true))
		if dueAttemptMustStop(attemptErr) {
			return outcome, attemptErr, true
		}
	}

	if closeErr := fence.Close(); closeErr != nil {
		return outcome, NewFailure(FailureVerificationInvariantCheck, closeErr), true
	}
	if resetErr := recovery.ResetRestoreVerificationTarget(admission.Context(), admission, target.RestoreTarget, targetGenerationID, live.target.targetBindings(), service.ExtensionBackups, service.RecoveryStateCatalog); resetErr != nil {
		attemptErr = dueAttemptContextFailure(
			admission.Context(),
			NewFailure(FailureVerificationInvariantCheck, fmt.Errorf("reset disposable restore verification target: %w", resetErr)),
		)
		return outcome, attemptErr, true
	}
	if admissionErr := admission.AssertHeld(); admissionErr != nil {
		return outcome, NewFailure(FailureTargetServingTraffic, admissionErr), true
	}
	if verifyErr == nil {
		reportProgress(progress, "attestation_update", 0, nil)
	}
	return outcome, attemptErr, false
}

// releaseStack releases acquired resources once, in reverse acquisition order.
// An opener releases it when a later acquisition fails; on success the stack
// passes to the runtime value the opener returns.
type releaseStack struct {
	releases []func()
}

func (stack *releaseStack) push(release func()) {
	stack.releases = append(stack.releases, release)
}

func (stack *releaseStack) release() {
	for index := len(stack.releases) - 1; index >= 0; index-- {
		stack.releases[index]()
	}
	stack.releases = nil
}

// sourceRuntime owns the source handles of capture, inspection and export.
type sourceRuntime struct {
	deployment Deployment
	pool       PostgresPool
	backups    recovery.BackupStorage
	resources  releaseStack
}

// Close releases the backup storage and then the pool. It is idempotent.
func (runtime *sourceRuntime) Close() {
	runtime.resources.release()
}

func (service Service) openSourceRuntime(ctx context.Context, sourceConfigPath string) (_ *sourceRuntime, err error) {
	deployment, err := service.loadDeployment(sourceConfigPath)
	if err != nil {
		return nil, NewFailure(FailureLocalConfigInvalid, fmt.Errorf("load source deployment configuration: %w", err))
	}
	runtime := &sourceRuntime{deployment: deployment}
	defer func() {
		if err != nil {
			runtime.Close()
		}
	}()
	if runtime.pool, err = service.setupPostgres(ctx, deployment); err != nil {
		return nil, acquisitionFailure("source postgres", err)
	}
	runtime.resources.push(runtime.pool.Close)
	if runtime.backups, err = service.newBackupStorage(ctx, deployment); err != nil {
		return nil, acquisitionFailure("source backup storage", err)
	}
	backups := runtime.backups
	runtime.resources.push(func() { _ = recovery.CloseBackupStorage(backups) })
	return runtime, nil
}

// restoreRuntime owns the live handles of restore latest and restore
// verification: the source pool holding backup metadata and the journal, the
// target pool and object store, and the source backup storage. Restore reads
// no source object bytes, so the source object store is not opened. Callers
// register Close before any other finalizer, so terminal evidence, the fence,
// operation lock and serving lease all settle while these handles are open.
type restoreRuntime struct {
	source        Deployment
	target        Deployment
	sourcePool    PostgresPool
	targetPool    PostgresPool
	targetObjects objectstore.Store
	backups       recovery.BackupStorage
	resources     releaseStack
}

// Close releases the backup storage, target object store, target pool and
// source pool, in that order. It is idempotent. Release errors cannot change
// an outcome whose evidence is already recorded, so they are not reported.
func (runtime *restoreRuntime) Close() {
	runtime.resources.release()
}

func (service Service) openRestoreRuntime(ctx context.Context, parsed operationRequest) (_ *restoreRuntime, err error) {
	source, err := service.loadDeployment(parsed.SourceConfigPath)
	if err != nil {
		return nil, NewFailure(FailureLocalConfigInvalid, fmt.Errorf("load source deployment configuration: %w", err))
	}
	target, err := service.loadDeployment(parsed.TargetConfigPath)
	if err != nil {
		return nil, NewFailure(FailureLocalConfigInvalid, fmt.Errorf("load target deployment configuration: %w", err))
	}
	if err := service.requireRestoreTargetOpeners(target); err != nil {
		return nil, NewFailure(FailureLocalConfigInvalid, err)
	}
	runtime := &restoreRuntime{source: source, target: target}
	defer func() {
		if err != nil {
			runtime.Close()
		}
	}()
	if runtime.sourcePool, err = service.setupPostgres(ctx, source); err != nil {
		return nil, acquisitionFailure("source postgres", err)
	}
	runtime.resources.push(runtime.sourcePool.Close)
	if runtime.targetPool, err = service.setupPostgres(ctx, target); err != nil {
		return nil, acquisitionFailure("target postgres", err)
	}
	runtime.resources.push(runtime.targetPool.Close)
	if runtime.targetObjects, err = service.setupObjectStore(ctx, target); err != nil {
		return nil, acquisitionFailure("target object store", err)
	}
	targetObjects := runtime.targetObjects
	runtime.resources.push(func() { _ = targetObjects.Close() })
	if runtime.backups, err = service.newBackupStorage(ctx, source); err != nil {
		return nil, acquisitionFailure("source backup storage", err)
	}
	backups := runtime.backups
	runtime.resources.push(func() { _ = recovery.CloseBackupStorage(backups) })
	return runtime, nil
}

// acquisitionFailure classifies a failed resource open the same way for every
// handle: deadline expiry is a timeout, a missing or invalid recovery key keeps
// its secret kind, and anything else is invalid local configuration.
func acquisitionFailure(resource string, err error) error {
	return classifyConfigOrSecretFailure(fmt.Errorf("open %s: %w", resource, err))
}

func (service Service) restoreTarget(targetCfg Deployment, targetPool dbport.DB, targetObjectStore objectstore.Store, restoreOperationID, targetGenerationID uuid.UUID) (recovery.RestoreTarget, error) {
	target, err := service.restoreVerificationTarget(targetCfg, targetPool, targetObjectStore, restoreOperationID, targetGenerationID)
	return target.RestoreTarget, err
}

func (service Service) restoreVerificationTarget(
	targetCfg Deployment,
	targetPool dbport.DB,
	targetObjectStore objectstore.Store,
	restoreOperationID uuid.UUID,
	targetGenerationID uuid.UUID,
) (recovery.RestoreVerificationTarget, error) {
	rebuilder, query, err := service.newProjectionServices(targetPool)
	if err != nil {
		return recovery.RestoreVerificationTarget{}, err
	}
	evidenceProvider, err := service.newEvidenceProvider(targetPool)
	if err != nil {
		return recovery.RestoreVerificationTarget{}, err
	}
	packs, err := targetCfg.OpenReferencePacks()
	if err != nil {
		return recovery.RestoreVerificationTarget{}, err
	}
	exports, err := targetCfg.OpenExportOutputs()
	if err != nil {
		packs.Close()
		return recovery.RestoreVerificationTarget{}, err
	}
	proofScratch, err := service.OpenTemporaryWork(targetCfg.TemporaryWorkPath)
	if err != nil {
		packs.Close()
		exports.Close()
		return recovery.RestoreVerificationTarget{}, err
	}
	return recovery.RestoreVerificationTarget{RestoreTarget: recovery.RestoreTarget{
		ProofScratch:       proofScratch,
		RestoreOperationID: restoreOperationID,
		TargetGenerationID: targetGenerationID,
		Postgres:           targetPool,
		ObjectStore:        targetObjectStore,
		ReferencePacks:     packs,
		ExportOutputs:      exports,
		EvidenceObjects:    evidenceProvider,
		Projections:        rebuilder,
	}, Probe: recovery.RestoreVerificationWorkbookProbe{Executor: query}}, nil
}

func (service Service) preflightRestoreTarget(ctx context.Context, sourceConfigPath string, targetConfigPath string, sourceDeployment Deployment, targetDeployment Deployment, targetPool dbport.DB, targetObjectStore objectstore.Store) error {
	if err := requireDistinctRestoreTarget(sourceConfigPath, targetConfigPath, sourceDeployment, targetDeployment); err != nil {
		return err
	}
	return service.inspectPristineTarget(ctx, targetDeployment, targetPool, targetObjectStore)
}

func (service Service) requireStoppedTarget(ctx context.Context, target PostgresPool) error {
	if service.InspectStoppedTarget == nil {
		return NewFailure(FailureTargetServingTraffic, errors.New("stopped target inspection is required"))
	}
	if err := service.InspectStoppedTarget(ctx, target); err != nil {
		return NewFailure(FailureTargetServingTraffic, err)
	}
	return nil
}

func (service Service) inspectPristineTarget(ctx context.Context, deployment Deployment, pool dbport.DB, objects objectstore.Store) error {
	packs, err := deployment.OpenReferencePacks()
	if err != nil {
		return NewFailure(FailureTargetDatabaseNotFresh, err)
	}
	defer packs.Close()
	exports, err := deployment.OpenExportOutputs()
	if err != nil {
		return NewFailure(FailureTargetDatabaseNotFresh, err)
	}
	defer exports.Close()
	if err := recovery.InspectPristineRestoreTarget(ctx, recovery.RestoreTarget{Postgres: pool, ObjectStore: objects, ReferencePacks: packs, ExportOutputs: exports}, service.ExtensionBackups, service.RecoveryStateCatalog); err != nil {
		if errors.Is(err, recovery.ErrRestoreObjectNamespaceNotFresh) {
			return NewFailure(FailureTargetObjectNamespaceNotFresh, err)
		}
		return NewFailure(FailureTargetDatabaseNotFresh, err)
	}
	return nil
}

func requireDistinctRestoreTarget(sourceConfigPath string, targetConfigPath string, sourceDeployment Deployment, targetDeployment Deployment) error {
	if sameConfigPath(sourceConfigPath, targetConfigPath) {
		return NewFailure(FailureSameDatabaseBinding, errors.New("restore target source and target configuration files must differ"))
	}
	sourcePostgres := sourceDeployment.PostgresSettings
	targetPostgres := targetDeployment.PostgresSettings
	sourceDB, sourceParseErr := pgx.ParseConfig(sourcePostgres.DSN)
	targetDB, targetParseErr := pgx.ParseConfig(targetPostgres.DSN)
	samePhysical := sourceParseErr == nil && targetParseErr == nil && strings.EqualFold(sourceDB.Host, targetDB.Host) && sourceDB.Port == targetDB.Port && sourceDB.Database == targetDB.Database
	if samePhysical || strings.TrimSpace(sourcePostgres.DSN) == strings.TrimSpace(targetPostgres.DSN) {
		return NewFailure(FailureSameDatabaseBinding, errors.New("restore target source and target database bindings must differ"))
	}
	sourceObject := sourceDeployment.ObjectSettings
	targetObject := targetDeployment.ObjectSettings
	if objectStoreBindingID(sourceObject) == objectStoreBindingID(targetObject) {
		return NewFailure(FailureSameObjectStoreBinding, errors.New("restore target source and target object-store bindings must differ"))
	}
	if sourceBackup := sourceDeployment.BackupSettings; sourceBackup.BindingKind == "managed_service" && objectStoreBindingID(sourceBackup) == objectStoreBindingID(targetObject) {
		return NewFailure(FailureSameObjectStoreBinding, errors.New("restore target object store must not be the source backup bucket"))
	}
	sourceRoot, targetRoot := sourceDeployment.ReferencePackStorage, targetDeployment.ReferencePackStorage
	if sourceRoot.BindingKind != "filesystem_root" || targetRoot.BindingKind != "filesystem_root" || !filepath.IsAbs(sourceRoot.Path) || !filepath.IsAbs(targetRoot.Path) {
		return NewFailure(FailureSameObjectStoreBinding, errors.New("restore source and target Reference Pack roots must be distinct admitted filesystem roots"))
	}
	for _, root := range []recovery.RootBinding{sourceDeployment.ExportOutputs, targetDeployment.ExportOutputs} {
		if root.BindingKind != "filesystem_root" || !filepath.IsAbs(root.Path) {
			return NewFailure(FailureSameObjectStoreBinding, errors.New("export restore roots must be admitted filesystem roots"))
		}
	}
	// Both restore and disposable-target reset mutate these roots. Compare
	// across storage kinds as well, so target packs cannot alias source
	// objects or backups (nor target objects alias retained source packs).
	for _, destination := range []recovery.RootBinding{targetDeployment.ObjectStorage, targetRoot, targetDeployment.ExportOutputs} {
		for _, source := range []recovery.RootBinding{sourceDeployment.DatabaseStorage, sourceDeployment.ObjectStorage, sourceDeployment.BackupStorage, sourceRoot, sourceDeployment.ExportOutputs} {
			if restoreRootsOverlap(source, destination) {
				return NewFailure(FailureSameObjectStoreBinding, errors.New("restore destination overlaps retained source storage"))
			}
		}
	}
	for _, other := range []recovery.RootBinding{targetDeployment.DatabaseStorage, targetDeployment.ObjectStorage, targetDeployment.BackupStorage, targetRoot} {
		if restoreRootsOverlap(other, targetDeployment.ExportOutputs) {
			return NewFailure(FailureSameObjectStoreBinding, errors.New("export restore root overlaps another target storage binding"))
		}
	}
	if restoreRootsOverlap(targetDeployment.ObjectStorage, targetRoot) || restoreRootsOverlap(targetDeployment.BackupStorage, targetRoot) {
		return NewFailure(FailureSameObjectStoreBinding, errors.New("reference pack restore root overlaps another target storage binding"))
	}
	return nil
}

func restoreRootsOverlap(a, b recovery.RootBinding) bool {
	if a.BindingKind != "filesystem_root" || b.BindingKind != "filesystem_root" {
		return false
	}
	aPath, bPath := filepath.Clean(a.Path), filepath.Clean(b.Path)
	return aPath == bPath || strings.HasPrefix(aPath, strings.TrimRight(bPath, string(filepath.Separator))+string(filepath.Separator)) || strings.HasPrefix(bPath, strings.TrimRight(aPath, string(filepath.Separator))+string(filepath.Separator))
}

func (service Service) acquireTargetAdmission(
	ctx context.Context,
	targetDeployment Deployment,
	targetPool PostgresPool,
	purpose string,
	objects objectstore.Store,
) (TargetServingAdmission, error) {
	if service.NewTargetAdmission == nil {
		return nil, NewFailure(FailureTargetServingTraffic, errors.New("restore target serving admission is unavailable"))
	}
	admission, err := service.NewTargetAdmission(
		ctx,
		targetPool,
		minPositiveDuration(targetDeployment.ServingLeaseAcquireTimeout, restoreTargetServingLeaseAcquireMax),
		targetDeployment.ServingLeaseLossDetection,
	)
	if err != nil {
		return nil, NewFailure(FailureTargetServingTraffic, fmt.Errorf("acquire restore target serving lease: %w", err))
	}
	return service.prepareAdmittedTarget(targetDeployment, purpose, objects, admission)
}

func (service Service) prepareAdmittedTarget(targetDeployment Deployment, purpose string, objects objectstore.Store, admission TargetServingAdmission) (TargetServingAdmission, error) {
	releaseOnError := func() {
		releaseTargetAdmission(admission, targetDeployment.ServingLeaseLossDetection)
	}
	control, err := recovery.ReadTargetControl(admission.Context(), admission.TargetDatabase())
	if err != nil || (control.State != recovery.TargetInitialized && control.State != recovery.TargetVerificationReady) {
		releaseOnError()
		return nil, NewFailure(FailureTargetDatabaseNotFresh, recovery.ErrTargetIncomplete)
	}
	if control.State == recovery.TargetVerificationReady && (purpose != RestoreVerificationTargetPurpose || control.BindingDigests == nil || *control.BindingDigests != targetDeployment.targetBindings()) {
		releaseOnError()
		return nil, NewFailure(FailureTargetMarkerInvalid, recovery.ErrTargetIncomplete)
	}
	marker, err := recovery.ReadTargetMarker(admission.Context(), admission.TargetDatabase())
	targetGenerationID, err := prepareTargetMarker(marker, err, purpose, targetDeployment.targetBindings(), service.now(), func() error {
		if objects == nil {
			return errors.New("target proof preparation unavailable")
		}
		if err := admission.AssertHeld(); err != nil {
			return err
		}
		return service.inspectPristineTarget(admission.Context(), targetDeployment, admission.TargetDatabase(), objects)
	}, func(previous, next recovery.TargetMarker) error {
		if err := admission.AssertHeld(); err != nil {
			return err
		}
		return recovery.PublishTargetMarker(admission.Context(), admission.TargetDatabase(), previous, next)
	})
	if err != nil {
		releaseOnError()
		return nil, NewFailure(FailureTargetMarkerInvalid, err)
	}

	if err := admission.AssertHeld(); err != nil {
		releaseOnError()
		return nil, NewFailure(FailureTargetServingTraffic, err)
	}
	if control.State == recovery.TargetVerificationReady && *control.TargetGenerationID != targetGenerationID.String() {
		packs, err := targetDeployment.OpenReferencePacks()
		if err != nil {
			releaseOnError()
			return nil, NewFailure(FailureTargetMarkerInvalid, err)
		}
		defer packs.Close()
		exports, err := targetDeployment.OpenExportOutputs()
		if err != nil {
			releaseOnError()
			return nil, NewFailure(FailureTargetMarkerInvalid, err)
		}
		defer exports.Close()
		target := recovery.RestoreTarget{ObjectStore: objects, ReferencePacks: packs, ExportOutputs: exports}
		if err := recovery.AdmitVerificationTargetGeneration(admission.Context(), admission, target, targetGenerationID, targetDeployment.targetBindings(), service.ExtensionBackups, service.RecoveryStateCatalog); err != nil {
			releaseOnError()
			return nil, NewFailure(FailureTargetMarkerInvalid, err)
		}
	}
	return targetServingAdmissionWithGeneration{TargetServingAdmission: admission, targetGenerationID: targetGenerationID}, nil
}

type targetServingAdmissionWithGeneration struct {
	TargetServingAdmission
	targetGenerationID uuid.UUID
}

func (admission targetServingAdmissionWithGeneration) TargetGenerationID() uuid.UUID {
	return admission.targetGenerationID
}

func admittedTargetGenerationID(admission TargetServingAdmission) (uuid.UUID, bool) {
	typed, ok := admission.(interface{ TargetGenerationID() uuid.UUID })
	if !ok || typed.TargetGenerationID() == uuid.Nil {
		return uuid.Nil, false
	}
	return typed.TargetGenerationID(), true
}

func minPositiveDuration(configured time.Duration, maximum time.Duration) time.Duration {
	if configured <= 0 || configured > maximum {
		return maximum
	}
	return configured
}

func releaseTargetAdmission(admission TargetServingAdmission, lossDetection time.Duration) {
	if admission == nil {
		return
	}
	if lossDetection <= 0 {
		lossDetection = time.Second
	}
	releaseCtx, cancel := context.WithTimeout(context.Background(), lossDetection)
	defer cancel()
	_ = admission.Release(releaseCtx)
}

func (service Service) validateRecoveryStateCatalog(ctx context.Context, pool PostgresPool) error {
	if err := service.RecoveryStateCatalog.ValidateFrozen(); err != nil {
		return fmt.Errorf("validate frozen recovery state catalog: %w", err)
	}
	if service.ValidateStateCoverage == nil {
		return errors.New("validate frozen recovery state catalog: database coverage validator is unavailable")
	}
	if err := service.ValidateStateCoverage(ctx, pool, service.RecoveryStateCatalog); err != nil {
		return fmt.Errorf("validate frozen recovery state catalog database coverage: %w", err)
	}
	return nil
}

// operationLock is the Core 04 Recovery operation exclusion: a
// transaction-scoped advisory lock on a transaction that stays idle for the
// whole operation. Its session can end silently, through an idle timeout,
// termination, a network drop or a failover, and the lock ends with it. Every
// publication step therefore calls assertHeld first.
type operationLock struct {
	tx pgx.Tx
}

func (service Service) acquireOperationLock(ctx context.Context, pool PostgresPool) (*operationLock, error) {
	tx, err := pool.BeginTx(ctx, pgx.TxOptions{})
	if err != nil {
		return nil, fmt.Errorf("begin recovery operation exclusion transaction: %w", err)
	}
	locked, err := tryRecoveryOperationAdvisoryLock(ctx, tx)
	if err != nil {
		_ = tx.Rollback(context.Background())
		return nil, err
	}
	if !locked {
		_ = tx.Rollback(context.Background())
		return nil, NewFailure(FailureOperationLockUnavailable, errors.New("recovery operation lock unavailable"))
	}
	return &operationLock{tx: tx}, nil
}

// assertHeld runs a trivial query on the lock's own transaction. The query
// fails when that session, and with it the lock, is gone, and the operation
// then stops before it publishes anything.
func (lock *operationLock) assertHeld(ctx context.Context) error {
	var one int
	if err := lock.tx.QueryRow(ctx, `SELECT 1`).Scan(&one); err != nil {
		return NewFailure(FailureOperationLockUnavailable, fmt.Errorf("recovery operation lock was lost: %w", err))
	}
	return nil
}

func (lock *operationLock) release() {
	_ = lock.tx.Rollback(context.Background())
}

// lockedVerifications publishes a restore verification result only while the
// operation lock is held.
type lockedVerifications struct {
	store *recovery.Store
	lock  *operationLock
}

func (verifications lockedVerifications) RecordRestoreVerificationCompletion(ctx context.Context, params recovery.CreateRestoreVerificationRunParams) (recovery.BackupSet, error) {
	if err := verifications.lock.assertHeld(ctx); err != nil {
		return recovery.BackupSet{}, err
	}
	return verifications.store.RecordRestoreVerificationCompletion(ctx, params)
}

type advisoryLockQueryer interface {
	QueryRow(context.Context, string, ...any) pgx.Row
}

func tryRecoveryOperationAdvisoryLock(ctx context.Context, pool advisoryLockQueryer) (bool, error) {
	var locked bool
	if err := pool.QueryRow(ctx, `SELECT pg_try_advisory_xact_lock($1)`, recoveryOperationAdvisoryLockKey).Scan(&locked); err != nil {
		return false, fmt.Errorf("acquire recovery operation advisory lock: %w", err)
	}
	return locked, nil
}

// errOperationIdentityUsed is the cause when a supplied operation ID already
// holds journal evidence that the operation cannot replay.
var errOperationIdentityUsed = errors.New("recovery operation identity already holds journal evidence")

// priorOperationEvidence is the one journal lookup every operation runs before
// it writes its admission record. Callers that publish hold the operation lock,
// so no other run can append evidence for the identity in between.
func (service Service) priorOperationEvidence(ctx context.Context, pool PostgresPool, request operationRequest) (RecoveryOperationEvidence, error) {
	repository, err := service.evidenceRepository(pool)
	if err != nil {
		return RecoveryOperationEvidence{}, err
	}
	return repository.FindEvidence(ctx, request.OperationID, request.Operation, request.AttemptID)
}

// requireUnusedOperation fails closed, and writes nothing, when the operation
// identity already holds any journal evidence. Only backup creation and the
// restore operations replay a prior result.
func (service Service) requireUnusedOperation(ctx context.Context, pool PostgresPool, request operationRequest) error {
	kind := journalFailureKind(request.Operation)
	prior, err := service.priorOperationEvidence(ctx, pool, request)
	if err != nil {
		return journalLookupFailure(ctx, kind, err)
	}
	if prior.Exists() {
		return NewFailure(kind, errOperationIdentityUsed)
	}
	return nil
}

// replayBackupCreate answers an exact retry from its succeeded terminal record,
// while the recorded backup set is still published, that is, not yet disposed
// of. Any other prior evidence fails closed. A replay writes nothing.
func (service Service) replayBackupCreate(ctx context.Context, pool PostgresPool, prior RecoveryOperationEvidence, progress ProgressSink) (Result, error) {
	record := prior.Completion
	if record == nil || record.Result != ResultSucceeded || record.BackupSetID == nil || record.ConsistencyPointAt == nil {
		return Result{}, NewFailure(FailureBackupJournalWrite, errOperationIdentityUsed)
	}
	retained, err := recovery.NewStore(pool).ListRetainedBackupSetMetadata(ctx)
	if err != nil {
		return Result{}, journalLookupFailure(ctx, FailureBackupJournalWrite, err)
	}
	for _, backupSet := range retained {
		if backupSet.BackupSetID != *record.BackupSetID || !backupSet.ConsistencyPointAt.Equal(*record.ConsistencyPointAt) {
			continue
		}
		reportProgress(progress, "journal_write", 0, nil)
		reportProgress(progress, "finalize", 1, intPtr(1))
		result := resultForBackupSet(backupSet, "backup_attestation", "cartulary.backup_attestation.v1")
		result.StartedAt, result.CompletedAt = &record.StartedAt, &record.CompletedAt
		return result, nil
	}
	return Result{}, NewFailure(FailureBackupJournalWrite, fmt.Errorf("%w: its backup set is no longer published", errOperationIdentityUsed))
}

func (service Service) recordRecoveryStart(ctx context.Context, pool PostgresPool, parsed operationRequest) error {
	repository, err := service.evidenceRepository(pool)
	if err != nil {
		return NewFailure(journalFailureKind(parsed.Operation), err)
	}
	if err := repository.AppendAdmission(ctx, RecoveryAdmissionRecord{
		OperationID:        parsed.OperationID,
		Operation:          parsed.Operation,
		AttemptID:          parsed.AttemptID,
		StartedAt:          parsed.StartedAt,
		BackupSetID:        parsed.BackupSetID,
		ConsistencyPointAt: parsed.ConsistencyPointAt,
		ArtifactKinds:      parsed.ArtifactKinds,
	}); err != nil {
		return NewFailure(journalFailureKind(parsed.Operation), err)
	}
	return nil
}

func (service Service) finishJournalAndAudit(ctx context.Context, pool PostgresPool, parsed operationRequest, outcome Result, operationErr *error) (RecoveryCompletionRecord, bool) {
	result := outcome.Status
	if result == "" {
		result = ResultSucceeded
	}
	var errorCode *string
	var reasonCode *string
	if operationErr != nil && *operationErr != nil {
		result = ResultFailed
		*operationErr = operationFailure(ctx, parsed.Operation, *operationErr)
		if kind, ok := FailureKindOf(*operationErr); ok {
			code, reason := service.failureEvidenceFields(kind)
			errorCode = &code
			reasonCode = &reason
		}
	}
	repository, err := service.evidenceRepository(pool)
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
	if operationErr != nil && *operationErr != nil {
		*operationErr = recordedFailure(*operationErr)
	}
	return record, true
}

func (service Service) evidenceRepository(pool PostgresPool) (RecoveryEvidenceRepository, error) {
	if service.NewEvidenceRepository == nil {
		return nil, errors.New("operator recovery requires evidence repository factory")
	}
	return service.NewEvidenceRepository(pool)
}

func (service Service) replaySuccessfulRestore(
	ctx context.Context,
	pool PostgresPool,
	parsed operationRequest,
	backupSet recovery.BackupSet,
	generationIdentity recovery.RecoveryGenerationIdentity,
	targetDeployment Deployment,
	targetPool PostgresPool,
) (Result, bool, error) {
	repository, err := service.evidenceRepository(pool)
	if err != nil {
		return Result{}, false, err
	}
	prior, err := repository.FindEvidence(ctx, parsed.OperationID, parsed.Operation, parsed.AttemptID)
	record := prior.Completion
	if err != nil || record == nil {
		return Result{}, false, err
	}
	if record.Result != ResultSucceeded || record.BackupSetID == nil || *record.BackupSetID != backupSet.BackupSetID {
		return Result{}, false, recovery.ErrTargetIncomplete
	}
	purpose := RestoreTargetPurpose
	if parsed.Operation == OperationRestoreVerifyLatest {
		purpose = RestoreVerificationTargetPurpose
	}
	targetBindings := targetDeployment.targetBindings()
	marker, err := recovery.ReadTargetMarker(ctx, targetPool)
	if err != nil {
		return Result{}, false, err
	}
	targetGenerationID, err := admitCompletedTargetMarker(marker, purpose, targetBindings, record.StartedAt, record.CompletedAt)
	if err != nil {
		return Result{}, false, err
	}
	completion := record.RestoreGeneration
	if completion == nil || record.TargetBindings == nil || *record.TargetBindings != targetBindings || completion.TargetGenerationID != targetGenerationID ||
		record.ConsistencyPointAt == nil || !record.ConsistencyPointAt.Equal(backupSet.ConsistencyPointAt) || !generationIdentity.AdmitsRestoreGeneration(*completion) {
		return Result{}, false, recovery.ErrTargetIncomplete
	}
	lock, err := service.acquireOperationLock(ctx, pool)
	if err != nil {
		return Result{}, false, err
	}
	defer lock.release()
	if service.NewTargetAdmission == nil {
		return Result{}, false, ErrTargetServingLeaseLost
	}
	admission, err := service.NewTargetAdmission(ctx, targetPool, minPositiveDuration(targetDeployment.ServingLeaseAcquireTimeout, restoreTargetServingLeaseAcquireMax), targetDeployment.ServingLeaseLossDetection)
	if err != nil {
		return Result{}, false, err
	}
	defer releaseTargetAdmission(admission, targetDeployment.ServingLeaseLossDetection)
	reread, err := repository.FindEvidence(admission.Context(), parsed.OperationID, parsed.Operation, parsed.AttemptID)
	confirmed := reread.Completion
	if err != nil || confirmed == nil {
		if err == nil {
			err = recovery.ErrTargetIncomplete
		}
		return Result{}, false, err
	}
	original, err := EncodeRecoveryCompletion(*record)
	if err != nil {
		return Result{}, false, err
	}
	current, err := EncodeRecoveryCompletion(*confirmed)
	if err != nil || !bytes.Equal(original, current) {
		return Result{}, false, recovery.ErrTargetIncomplete
	}
	identity := restoreControlIdentity(parsed, backupSet, generationIdentity, targetDeployment, targetGenerationID, purpose)
	proof, err := targetCompletionProof(*confirmed, identity, generationIdentity)
	if err == nil {
		err = lock.assertHeld(admission.Context())
	}
	if err == nil {
		err = recovery.ReconcileTargetCompletion(admission.Context(), admission, proof)
	}
	if err != nil {
		return Result{}, false, err
	}
	result := resultForBackupSet(backupSet, "restore_operation", "cartulary.restore_operation.v1")
	if parsed.Operation == OperationRestoreVerifyLatest {
		result = resultForStoredBackupSet(backupSet)
		result.ArtifactRefs = append(result.ArtifactRefs, artifactRefFor("restore_verification", recovery.RestoreVerificationArtifactSchemaID, "restore_verification:"+parsed.OperationID.String(), result.BackupSetID))
	}
	result.restoreGeneration = completion
	result.targetBindings = &targetBindings
	return result, true, nil
}

func (service Service) restoreVerificationBasisForConfigs(
	source Deployment,
	target Deployment,
) (recovery.RestoreVerificationBasis, error) {
	if service.RecoveryStateCatalog == nil {
		return recovery.RestoreVerificationBasis{}, recoverystate.ErrInvalidCatalog
	}
	basis := recovery.RestoreVerificationBasis{
		ApplicationCryptoFormat:           recovery.ApplicationCryptoFormatID,
		MechanismID:                       recovery.BackupMechanismID,
		CodecRegistrySHA256:               recovery.CodecRegistrySHA256(),
		RecoveryStateCatalogSHA256:        service.RecoveryStateCatalog.DigestSHA256(),
		DatabaseBindingSHA256:             recovery.SHA256String(target.DatabaseStorage.Identity()),
		ObjectStoreBindingSHA256:          recovery.SHA256String(target.ObjectStorage.Identity()),
		ReferencePackStorageBindingSHA256: recovery.SHA256String(target.ReferencePackStorage.Identity()),
		ExportOutputsBindingSHA256:        recovery.SHA256String(target.ExportOutputs.Identity()),
		BackupStorageBindingSHA256:        recovery.SHA256String(source.BackupStorage.Identity()),
	}
	return basis, basis.Validate()
}

func sameConfigPath(sourcePath string, targetPath string) bool {
	sourceAbs, sourceErr := filepath.Abs(strings.TrimSpace(sourcePath))
	targetAbs, targetErr := filepath.Abs(strings.TrimSpace(targetPath))
	if sourceErr == nil && targetErr == nil {
		return filepath.Clean(sourceAbs) == filepath.Clean(targetAbs)
	}
	return filepath.Clean(strings.TrimSpace(sourcePath)) == filepath.Clean(strings.TrimSpace(targetPath))
}

func objectStoreBindingID(settings objectstore.Settings) string {
	switch settings.BindingKind {
	case "filesystem_root":
		return "filesystem_root:" + filepath.Clean(settings.RootPath)
	case "managed_service":
		return fmt.Sprintf("managed_service:%s:%t:%s", settings.Endpoint, settings.Secure, settings.Bucket)
	default:
		return settings.BindingKind
	}
}

func replaceWithJournalFailure(operationErr *error, operation Operation, journalErr error) {
	if operationErr == nil || journalErr == nil {
		return
	}
	cause := journalErr
	if *operationErr != nil {
		cause = fmt.Errorf("operation failed before terminal evidence: %v; terminal evidence failed: %w", *operationErr, journalErr)
	}
	*operationErr = NewFailure(journalFailureKind(operation), cause)
}

func classifyConfigOrSecretFailure(err error) error {
	switch {
	case err == nil:
		return nil
	case errors.Is(err, context.DeadlineExceeded):
		return NewFailure(FailureTimeoutElapsed, err)
	case errors.Is(err, recovery.ErrRecoveryMasterKeyRequired):
		return NewFailure(FailureSecretReferenceMissing, err)
	case errors.Is(err, recovery.ErrRecoveryMasterKeyInvalid):
		return NewFailure(FailureRecoveryKeyInvalid, err)
	default:
		return NewFailure(FailureLocalConfigInvalid, err)
	}
}

func classifyAdmissionFailure(err error) error {
	if err == nil {
		return nil
	}
	if _, ok := FailureKindOf(err); ok {
		return err
	}
	switch {
	case errors.Is(err, context.DeadlineExceeded):
		return NewFailure(FailureTimeoutElapsed, err)
	case errors.Is(err, recovery.ErrRecoveryMasterKeyRequired):
		return NewFailure(FailureSecretReferenceMissing, err)
	case errors.Is(err, recovery.ErrRecoveryMasterKeyInvalid):
		return NewFailure(FailureRecoveryKeyInvalid, err)
	case errors.Is(err, recovery.ErrNoSuccessfulRetainedBackup),
		errors.Is(err, recovery.ErrLatestSuccessfulBackupStale):
		return NewFailure(FailureNoSuccessfulRetainedBackup, err)
	case errors.Is(err, os.ErrNotExist):
		return NewFailure(FailureArtifactMissing, err)
	case errors.Is(err, recovery.ErrEncryptedBackupStorage):
		return NewFailure(FailureIntegrityProofMissing, err)
	case errors.Is(err, recovery.ErrInvalidBackupArtifact):
		return NewFailure(FailureChecksumMismatch, err)
	default:
		return NewFailure(FailureAttestationInvalid, err)
	}
}

func classifyRestoreFailure(err error, verification bool) error {
	if err == nil {
		return nil
	}
	if _, ok := FailureKindOf(err); ok {
		return err
	}
	// The selected backup row is gone. This is checked before the stage,
	// because the completion record reports it inside the attestation update.
	if errors.Is(err, recovery.ErrBackupSetNotFound) {
		return NewFailure(FailureSelectedBackupNotRetained, err)
	}
	if errors.Is(err, recovery.ErrWorkbookProbeFailed) {
		return NewFailure(FailureVerificationWorkbookProbe, err)
	}
	switch {
	case errors.Is(err, recovery.ErrRestoreTargetNotEmpty), errors.Is(err, recovery.ErrTargetIncomplete), errors.Is(err, recovery.ErrTargetControlConflict):
		return NewFailure(FailureTargetDatabaseNotFresh, err)
	}
	var stageErr *recovery.RestoreStageError
	if errors.As(err, &stageErr) {
		if verification {
			switch stageErr.Stage {
			case recovery.RestoreStepPostgresRestore:
				return NewFailure(FailureVerificationPostgres, err)
			case recovery.RestoreStepObjectStoreRestore:
				return NewFailure(FailureVerificationObject, err)
			case recovery.RestoreStepProjectionRebuild:
				return NewFailure(FailureVerificationProjectionRebuild, err)
			case recovery.RestoreStepAttestationUpdate:
				return NewFailure(FailureVerificationAttestationUpdate, err)
			default:
				return NewFailure(FailureVerificationInvariantCheck, err)
			}
		}
		switch stageErr.Stage {
		case recovery.RestoreStepPostgresRestore:
			return NewFailure(FailureRestorePostgres, err)
		case recovery.RestoreStepObjectStoreRestore:
			return NewFailure(FailureRestoreObject, err)
		case recovery.RestoreStepProjectionRebuild:
			return NewFailure(FailureRestoreProjectionRebuild, err)
		default:
			return NewFailure(FailureRestoreInvariantCheck, err)
		}
	}
	switch {
	case errors.Is(err, os.ErrNotExist),
		errors.Is(err, recovery.ErrEncryptedBackupStorage),
		errors.Is(err, recovery.ErrInvalidBackupArtifact):
		return classifyAdmissionFailure(err)
	}
	if verification {
		return NewFailure(FailureVerificationInvariantCheck, err)
	}
	return NewFailure(FailureRestoreInvariantCheck, err)
}

// classifyCaptureFailure reports the backup_create phase whose work failed.
// A failure outside every phase, such as a source that is not serving, stays
// backup_publication_failed.
func classifyCaptureFailure(err error) error {
	var stageErr *recovery.CaptureStageError
	if errors.As(err, &stageErr) {
		switch stageErr.Stage {
		case recovery.CaptureStagePostgresBackup:
			return NewFailure(FailureBackupPostgres, err)
		case recovery.CaptureStageObjectBackup:
			return NewFailure(FailureBackupObject, err)
		case recovery.CaptureStageIntegrityProof:
			return NewFailure(FailureBackupIntegrityProof, err)
		}
	}
	return NewFailure(FailureBackupPublication, err)
}

// dueAttemptEnd is how a due attempt ended before target admission.
type dueAttemptEnd struct {
	err  error
	stop bool
}

// checkDueBackupBeforeAdmission runs the checks a due attempt makes after the
// recovery-operation lock and before target admission. It returns the backup's
// generation when the attempt may go on to admission, and otherwise how the
// attempt ended.
//
// A backup that prune disposed of after selection, or one that cannot be read,
// is a determinate failure that touches no target, so the batch continues.
// Each such attempt still receives its journal admission and terminal record,
// as every selected backup does. An unreadable backup is also recorded as a
// failed verification. A disposed backup is not, because that failure is not a
// verification result. A journal failure, a failed lookup, cancellation or
// timeout stops the batch.
func (service Service) checkDueBackupBeforeAdmission(
	ctx context.Context,
	pool PostgresPool,
	attemptRequest operationRequest,
	catalog *recovery.BackupCatalog,
	verify *recovery.RestoreVerificationService,
	backupSet recovery.BackupSet,
	basis recovery.RestoreVerificationBasis,
	attemptID uuid.UUID,
) (recovery.RecoveryGenerationIdentity, *dueAttemptEnd) {
	if err := service.requireUnusedRestoreOperation(ctx, pool, attemptRequest); err != nil {
		return recovery.RecoveryGenerationIdentity{}, &dueAttemptEnd{err: journalLookupFailure(ctx, FailureVerificationJournalWrite, err), stop: true}
	}
	if err := requireSelectedBackupRetained(ctx, catalog, backupSet); err != nil {
		if kind, _ := FailureKindOf(err); kind != FailureSelectedBackupNotRetained {
			return recovery.RecoveryGenerationIdentity{}, &dueAttemptEnd{err: dueAttemptContextFailure(ctx, err), stop: true}
		}
		return recovery.RecoveryGenerationIdentity{}, service.journalDueAttemptBeforeAdmission(ctx, pool, attemptRequest, backupSet, func() error {
			return err
		})
	}
	generationIdentity, err := readDueBackupGeneration(ctx, catalog, backupSet)
	if err != nil {
		if ctx.Err() != nil {
			return recovery.RecoveryGenerationIdentity{}, &dueAttemptEnd{err: dueAttemptContextFailure(ctx, err), stop: true}
		}
		return recovery.RecoveryGenerationIdentity{}, service.journalDueAttemptBeforeAdmission(ctx, pool, attemptRequest, backupSet, func() error {
			return classifyAdmissionFailure(verify.RecordUnreadableBackup(ctx, backupSet, basis, attemptID, attemptRequest.StartedAt, err))
		})
	}
	return generationIdentity, nil
}

// journalDueAttemptBeforeAdmission writes the journal admission and terminal
// record of a due attempt that failed before target admission. fail runs
// between the two and returns the attempt's failure. Only a journal failure
// stops the batch.
func (service Service) journalDueAttemptBeforeAdmission(
	ctx context.Context,
	pool PostgresPool,
	attemptRequest operationRequest,
	backupSet recovery.BackupSet,
	fail func() error,
) *dueAttemptEnd {
	if err := service.recordRecoveryStart(ctx, pool, attemptRequest); err != nil {
		return &dueAttemptEnd{err: err, stop: true}
	}
	attemptErr := fail()
	service.finishJournalAndAudit(ctx, pool, attemptRequest, resultForStoredBackupSet(backupSet), &attemptErr)
	kind, _ := FailureKindOf(attemptErr)
	return &dueAttemptEnd{err: attemptErr, stop: kind == FailureVerificationJournalWrite}
}

// readDueBackupGeneration proves a due backup readable: its artifacts are
// durable and its Recovery generation can be identified.
func readDueBackupGeneration(ctx context.Context, catalog *recovery.BackupCatalog, backupSet recovery.BackupSet) (recovery.RecoveryGenerationIdentity, error) {
	if err := catalog.VerifyBackupSetDurability(ctx, backupSet); err != nil {
		return recovery.RecoveryGenerationIdentity{}, err
	}
	return catalog.RecoveryGenerationIdentity(ctx, backupSet)
}

// requireSelectedBackupRetained rechecks, under the attempt's operation lock,
// that a backup a due batch selected before its first attempt is still
// published. Each attempt takes the lock on its own, so a prune between two
// attempts may have disposed of it; the attempt then fails before touching the
// target (Core 01 REQ-01-595). retained_until alone never ends selection.
func requireSelectedBackupRetained(ctx context.Context, catalog *recovery.BackupCatalog, backupSet recovery.BackupSet) error {
	retained, err := catalog.BackupSetRetained(ctx, backupSet.BackupSetID)
	if err != nil {
		return classifyAdmissionFailure(err)
	}
	if !retained {
		return NewFailure(FailureSelectedBackupNotRetained, errors.New("selected backup set was disposed of"))
	}
	return nil
}

func defaultFailureKind(operation Operation) FailureKind {
	switch operation {
	case OperationBackupExportLatest:
		return FailureTransferCopy
	case OperationBackupInspectLatest:
		return FailureArtifactMissing
	case OperationBackupCreate:
		return FailureBackupPublication
	case OperationBackupPrune:
		return FailurePruneArtifactSweep
	case OperationRestoreLatest, OperationRestoreBundle:
		return FailureRestoreInvariantCheck
	case OperationRestoreVerifyLatest, OperationRestoreVerifyDue:
		return FailureVerificationInvariantCheck
	default:
		panic(fmt.Sprintf("unsupported recovery operation %q", operation))
	}
}

func journalFailureKind(operation Operation) FailureKind {
	switch operation {
	case OperationBackupExportLatest:
		return FailureExportJournalWrite
	case OperationBackupCreate:
		return FailureBackupJournalWrite
	case OperationBackupPrune:
		return FailurePruneJournalWrite
	case OperationRestoreLatest, OperationRestoreBundle:
		return FailureRestoreJournalWrite
	case OperationRestoreVerifyLatest, OperationRestoreVerifyDue:
		return FailureVerificationJournalWrite
	default:
		return defaultFailureKind(operation)
	}
}

func (service Service) failureEvidenceFields(kind FailureKind) (string, string) {
	if service.ProjectFailureEvidence == nil {
		return "", string(kind)
	}
	return service.ProjectFailureEvidence(kind)
}

func (service Service) loadDeployment(path string) (Deployment, error) {
	if service.LoadDeployment == nil {
		return Deployment{}, errors.New("operator recovery requires deployment loader")
	}
	return service.LoadDeployment(path)
}

func (service Service) setupPostgres(ctx context.Context, deployment Deployment) (PostgresPool, error) {
	if deployment.OpenPostgres == nil {
		return nil, errors.New("operator recovery requires postgres opener")
	}
	return deployment.OpenPostgres(ctx)
}

func (service Service) setupObjectStore(ctx context.Context, deployment Deployment) (objectstore.Store, error) {
	if deployment.OpenObjectStore == nil {
		return nil, errors.New("operator recovery requires object-store opener")
	}
	return deployment.OpenObjectStore(ctx)
}

func (service Service) newBackupStorage(ctx context.Context, deployment Deployment) (recovery.BackupStorage, error) {
	if deployment.OpenBackup == nil {
		return nil, errors.New("operator recovery requires backup-storage opener")
	}
	return deployment.OpenBackup(ctx)
}

func (service Service) newProjectionServices(db dbport.DB) (restorecontract.ProjectionRebuilder, workbookprobe.Executor, error) {
	if service.NewProjectionServices == nil {
		return nil, nil, errors.New("operator recovery requires projection services")
	}
	rebuilder, query, err := service.NewProjectionServices(db)
	if err != nil {
		return nil, nil, err
	}
	if rebuilder == nil {
		return nil, nil, errors.New("operator recovery requires projection rebuilder")
	}
	if query == nil {
		return nil, nil, errors.New("operator recovery requires projection query")
	}
	return rebuilder, query, nil
}

func (service Service) newEvidenceProvider(db dbport.DB) (recovery.EvidenceRecoveryProvider, error) {
	if service.NewEvidenceProvider == nil {
		return nil, errors.New("operator recovery requires Evidence recovery provider")
	}
	provider := service.NewEvidenceProvider(db)
	if provider == nil {
		return nil, errors.New("operator recovery Evidence recovery provider is unavailable")
	}
	return provider, nil
}

func (service Service) now() time.Time {
	if service.Now != nil {
		return service.Now().UTC()
	}
	return time.Now().UTC()
}
