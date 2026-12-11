package application

import (
	"context"
	"fmt"

	"github.com/JochiRaider/cartulary/internal/modules/recovery"
	"github.com/JochiRaider/cartulary/internal/platform/objectstore"
)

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
