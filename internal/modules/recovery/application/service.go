package application

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/google/uuid"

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
	OpenTransferDirectory func(string) (recovery.TransferDirectory, error)
	NewPortableJournal    PortableRestoreJournalFactory
	OpenTemporaryWork     func(path string) (recovery.TemporaryWork, error)
	LoadRecoveryKey       func() (recovery.RecoveryEncryptionKey, error)
	NewTransferDirectory  func(context.Context, string, uuid.UUID, recovery.TransferStageOwner) (recovery.TransferDirectory, error)
	ReleaseIdentity       func() (string, error)
	LoadDeployment        DeploymentLoader
	NewProjectionServices ProjectionServicesFactory
	NewEvidenceProvider   EvidenceRecoveryProviderFactory
	NewEvidenceRepository RecoveryEvidenceRepositoryFactory
	NewTargetAdmission    TargetServingAdmissionFactory
	InspectStoppedTarget  func(context.Context, PostgresPool) error
	// MigrationPosition is the migration position of this release. A backup
	// is captured, selected and restored only at it (Core 01 REQ-01-648).
	MigrationPosition recovery.MigrationPosition
	// ReadMigrationPosition reads a restore target's migration position
	// through the Database Migrations owner.
	ReadMigrationPosition func(context.Context, dbport.DB) (recovery.MigrationPosition, error)
	// OpenLockSession takes one session of its own from the pool, for the
	// recovery-operation lock.
	OpenLockSession        func(context.Context, PostgresPool) (LockSession, error)
	ProjectFailureEvidence FailureEvidenceProjector
	ExtensionBackups       *recovery.ExtensionBackupCatalog
	RecoveryStateCatalog   *recoverystate.Catalog
	ValidateStateCoverage  RecoveryStateCoverageValidator
	NewCapture             CaptureFactory
	Now                    func() time.Time
	// Observer receives what an operation's result does not carry. Nil
	// observes nothing.
	Observer Observer
}

// Observer receives the events of a Recovery operation that its result does
// not carry. The operator binds one to its invocation's telemetry; an
// observer changes no result, exit code, journal record or progress record.
type Observer interface {
	// TargetReleaseFailed reports that releasing a restore target's serving
	// lease failed after the operation's result was decided.
	TargetReleaseFailed()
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
