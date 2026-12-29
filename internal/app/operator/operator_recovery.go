package operator

import (
	"context"
	"time"

	"github.com/JochiRaider/cartulary/internal/app/configassembly"
	"github.com/JochiRaider/cartulary/internal/app/extensionassembly"
	"github.com/JochiRaider/cartulary/internal/app/incidentportabilityassembly"
	"github.com/JochiRaider/cartulary/internal/app/operator/internal/recoverycli"
	"github.com/JochiRaider/cartulary/internal/app/projectionassembly"
	"github.com/JochiRaider/cartulary/internal/app/recoveryassembly"
	"github.com/JochiRaider/cartulary/internal/app/referenceassembly"
	"github.com/JochiRaider/cartulary/internal/modules/evidence"
	"github.com/JochiRaider/cartulary/internal/modules/recovery"
	"github.com/JochiRaider/cartulary/internal/modules/recovery/application"
	"github.com/JochiRaider/cartulary/internal/modules/recovery/restorecontract"
	"github.com/JochiRaider/cartulary/internal/platform/objectstore"
	"github.com/JochiRaider/cartulary/internal/platform/postgres"
	"github.com/JochiRaider/cartulary/internal/platform/postgres/dbport"
	"github.com/JochiRaider/cartulary/internal/platform/recoverystate"
	"github.com/JochiRaider/cartulary/internal/platform/workbookprobe"
)

type recoveryExecutor struct {
	transport        operatorTransport
	loadConfig       func(string) (configassembly.Loaded, error)
	setupPostgres    func(context.Context, postgres.Settings) (operatorPostgresPool, error)
	setupObjectStore func(context.Context, objectstore.Settings, objectstore.Instrumentation) (objectstore.Store, error)
	newBackupStorage func(ctx context.Context, binding recovery.RootBinding, service objectstore.Settings, temporaryWork string) (recovery.BackupStorage, error)
	now              func() time.Time
}

func (executor recoveryExecutor) runCLI(ctx context.Context, args []string) (bool, int) {
	extensionBackups, err := extensionassembly.GeneratedRecoveryCatalog()
	if err != nil {
		executor.transport.logger().Error("extension recovery catalog is invalid", "error", err)
		return true, 1
	}
	recoveryStateCatalog, err := recoveryassembly.CurrentRecoveryStateCatalog()
	if err != nil {
		executor.transport.logger().Error("recovery state catalog is invalid", "error", err)
		return true, 1
	}
	migrationPosition, err := recoveryassembly.CurrentMigrationPosition()
	if err != nil {
		executor.transport.logger().Error("migration source is invalid", "error", err)
		return true, 1
	}
	telemetryBoundary := recoveryassembly.NewOperatorTelemetry(func(path string) (recoveryassembly.OperatorTelemetrySettings, error) {
		loaded, err := executor.loadConfig(path)
		if err != nil {
			return recoveryassembly.OperatorTelemetrySettings{}, err
		}
		cfg := loaded.Deployment()
		return recoveryassembly.OperatorTelemetrySettings{Telemetry: cfg.Telemetry, DeploymentProfile: cfg.DeploymentProfile, RequestedProfileIDs: loaded.RequestedClaims().ProfileIDs()}, nil
	})
	return recoverycli.Run(
		ctx,
		args,
		executor.transport.stdout,
		executor.transport.stderr,
		executor.now,
		application.Service{
			NewTransferDirectory:  recoveryassembly.NewTransferDirectory,
			OpenTransferDirectory: recoveryassembly.OpenTransferDirectory,
			NewPortableJournal: func(pool dbport.DB) (application.PortableRestoreJournal, error) {
				return recoveryassembly.NewPortableRestoreJournal(pool, func() (recovery.RecoveryEncryptionKey, error) {
					return recovery.LoadRecoveryEncryptionKey(nil)
				})
			},
			OpenTemporaryWork: recoveryassembly.OpenTemporaryWork,
			LoadRecoveryKey:   func() (recovery.RecoveryEncryptionKey, error) { return recovery.LoadRecoveryEncryptionKey(nil) },
			ReleaseIdentity:   recoveryassembly.OperatorReleaseIdentity,
			LoadDeployment:    executor.loadDeployment,
			NewProjectionServices: func(db dbport.DB) (restorecontract.ProjectionRebuilder, workbookprobe.Executor, error) {
				return projectionassembly.NewRecoveryServices(db)
			},
			NewEvidenceProvider: func(db dbport.DB) recovery.EvidenceRecoveryProvider {
				return evidence.NewRecoveryProvider(db)
			},
			NewEvidenceRepository: func(pool dbport.DB) (application.RecoveryEvidenceRepository, error) {
				return recoveryassembly.NewRecoveryEvidenceRepository(pool, func() (recovery.RecoveryEncryptionKey, error) {
					return recovery.LoadRecoveryEncryptionKey(nil)
				})
			},
			NewTargetAdmission:   recoveryassembly.AcquireTargetServingAdmission,
			InspectStoppedTarget: recoveryassembly.InspectStoppedTarget,
			MigrationPosition:    migrationPosition,
			ReadMigrationPosition: func(ctx context.Context, target dbport.DB) (recovery.MigrationPosition, error) {
				return recoveryassembly.ReadMigrationPosition(ctx, target)
			},
			OpenLockSession:        recoveryassembly.OpenLockSession,
			ProjectFailureEvidence: recoverycli.FailureEvidenceFields,
			ExtensionBackups:       extensionBackups,
			RecoveryStateCatalog:   recoveryStateCatalog,
			ValidateStateCoverage:  recoveryassembly.ValidateRecoveryStateDatabaseCoverage,
			NewCapture: func(
				pool application.PostgresPool,
				objects objectstore.Store,
				referencePacks recovery.ObjectSource,
				exportOutputs recovery.ObjectSource,
				storage recovery.BackupStorage,
				state *recoverystate.Catalog,
				proofScratch recovery.PrivateStaging,
			) (*recovery.CaptureService, error) {
				streaming, err := recovery.RequireStreamingBackupStorage(storage)
				if err != nil {
					return nil, err
				}
				inventories, err := recoveryassembly.CurrentObjectInventoryCatalog(
					recoveryassembly.NewObjectSource(objects),
					referencePacks,
					exportOutputs,
				)
				if err != nil {
					return nil, err
				}
				return recovery.NewCaptureService(
					recoveryassembly.NewSnapshotRepository(pool),
					streaming,
					state,
					inventories,
					extensionBackups,
					proofScratch,
					migrationPosition,
				)
			},
			Now:      executor.now,
			Observer: telemetryBoundary,
		},
		telemetryBoundary,
	)
}

func (executor recoveryExecutor) loadDeployment(path string) (application.Deployment, error) {
	loaded, err := executor.loadConfig(path)
	if err != nil {
		return application.Deployment{}, err
	}
	cfg := loaded.Deployment()
	postgresSettings, err := postgres.ResolveSettings(configassembly.PostgresBinding(cfg), postgres.PurposeRecovery, nil)
	if err != nil {
		return application.Deployment{}, err
	}
	objectSettings, err := objectstore.ResolveSettings(configassembly.ObjectStoreBinding(cfg), nil)
	if err != nil {
		return application.Deployment{}, err
	}
	backupBinding := recovery.RootBinding{
		BindingKind: cfg.Roots.BackupStorage.BindingKind,
		Path:        cfg.Roots.BackupStorage.Path,
		ServiceRef:  cfg.Roots.BackupStorage.ServiceRef,
	}
	backupSettings, err := recoveryassembly.ResolveBackupSettings(backupBinding, objectSettings, nil)
	if err != nil {
		return application.Deployment{}, err
	}
	return application.Deployment{
		DatabaseStorage: recovery.RootBinding{
			BindingKind: cfg.Roots.DatabaseStorage.BindingKind,
			Path:        cfg.Roots.DatabaseStorage.Path,
			ServiceRef:  cfg.Roots.DatabaseStorage.ServiceRef,
		},
		ObjectStorage: recovery.RootBinding{
			BindingKind: cfg.Roots.ObjectStorage.BindingKind,
			Path:        cfg.Roots.ObjectStorage.Path,
			ServiceRef:  cfg.Roots.ObjectStorage.ServiceRef,
		},
		ExportOutputs:        recovery.RootBinding{BindingKind: cfg.Roots.ExportOutputs.BindingKind, Path: cfg.Roots.ExportOutputs.Path, ServiceRef: cfg.Roots.ExportOutputs.ServiceRef},
		ReferencePackStorage: recovery.RootBinding{BindingKind: cfg.Roots.ReferencePackStorage.BindingKind, Path: cfg.Roots.ReferencePackStorage.Path, ServiceRef: cfg.Roots.ReferencePackStorage.ServiceRef},
		BackupStorage:        backupBinding,
		BackupSettings:       backupSettings,
		TemporaryWorkPath:    cfg.Roots.TemporaryWork.Path,
		PostgresSettings:     postgresSettings,
		ObjectSettings:       objectSettings,
		OpenPostgres: func(ctx context.Context) (application.PostgresPool, error) {
			return executor.setupPostgres(ctx, postgresSettings)
		},
		OpenObjectStore: func(ctx context.Context) (objectstore.Store, error) {
			return executor.setupObjectStore(ctx, objectSettings, configassembly.ObjectStoreInstrumentation(cfg))
		},
		OpenReferencePacks: func() (recovery.ReferencePackStorage, error) {
			lifetime, err := referenceVerificationLifetime(time.Duration(cfg.Timeouts.Extensions.CancellationGraceSeconds)*time.Second, executor.transport.stderr)
			if err != nil {
				return nil, err
			}
			return referenceassembly.NewRecoveryStorage(cfg.Roots.TemporaryWork.Path, cfg.Roots.ReferencePackStorage.Path, configassembly.ReferencePackLimits(cfg), lifetime)
		},
		OpenExportOutputs: func() (recovery.RootObjectStorage, error) {
			return incidentportabilityassembly.NewRecoveryStorage(cfg.Roots.ExportOutputs.Path)
		},
		OpenBackup: func(ctx context.Context) (recovery.BackupStorage, error) {
			return executor.newBackupStorage(ctx, backupBinding, backupSettings, cfg.Roots.TemporaryWork.Path)
		},
		ServingLeaseAcquireTimeout: time.Duration(cfg.Timeouts.Extensions.ProcessLeaseAcquireSeconds) * time.Second,
		ServingLeaseLossDetection:  time.Duration(cfg.Timeouts.Extensions.ProcessLeaseLossDetectionSeconds) * time.Second,
	}, nil
}
