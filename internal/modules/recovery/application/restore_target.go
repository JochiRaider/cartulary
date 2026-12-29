package application

import (
	"context"
	"errors"
	"fmt"
	"path/filepath"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/JochiRaider/cartulary/internal/modules/recovery"
	"github.com/JochiRaider/cartulary/internal/platform/objectstore"
	"github.com/JochiRaider/cartulary/internal/platform/postgres/dbport"
	"github.com/JochiRaider/cartulary/internal/platform/recoverystate"
)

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

// requireTargetMigrationPosition holds a restore target to the release's
// migration position. A backup this release selects records that position
// (Core 01 REQ-01-648), so it is the position item 3 of Core 04 REQ-04-113
// names. A target whose position cannot be read is at none this release
// admits.
func (service Service) requireTargetMigrationPosition(ctx context.Context, target dbport.DB) error {
	if service.ReadMigrationPosition == nil || !service.MigrationPosition.Valid() {
		return NewFailure(FailureTargetMigrationPosition, errors.New("restore target migration position inspection is required"))
	}
	position, err := service.ReadMigrationPosition(ctx, target)
	if err != nil {
		return NewFailure(FailureTargetMigrationPosition, err)
	}
	if position != service.MigrationPosition {
		return NewFailure(FailureTargetMigrationPosition, fmt.Errorf("restore target is at %s, the selected backup at %s", position, service.MigrationPosition))
	}
	return nil
}

// inspectPristineTarget proves item 3 of Core 04 REQ-04-113 and the freshness
// of the target's stores. The position is read first: the freshness
// inspection reads the tables of this release's catalog, which a database at
// another position need not have.
func (service Service) inspectPristineTarget(ctx context.Context, deployment Deployment, pool dbport.DB, objects objectstore.Store) error {
	if err := service.requireTargetMigrationPosition(ctx, pool); err != nil {
		return err
	}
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
		releaseTargetAdmission(admission, targetDeployment.ServingLeaseLossDetection, service.Observer)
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

// releaseTargetAdmission releases a target's serving lease. A failed release
// changes no result; it is reported to observer, if any.
func releaseTargetAdmission(admission TargetServingAdmission, lossDetection time.Duration, observer Observer) {
	if admission == nil {
		return
	}
	if lossDetection <= 0 {
		lossDetection = time.Second
	}
	releaseCtx, cancel := context.WithTimeout(context.Background(), lossDetection)
	defer cancel()
	if err := admission.Release(releaseCtx); err != nil && observer != nil {
		observer.TargetReleaseFailed()
	}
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
