package database_migrations

import (
	"context"
	"database/sql"
	"database/sql/driver"
	"reflect"
	"time"

	gooselock "github.com/pressly/goose/v3/lock"
)

const (
	migrationLockTimeout   = 5 * time.Minute
	migrationUnlockTimeout = 30 * time.Second
)

type validatingSessionLocker struct {
	delegate      gooselock.SessionLocker
	validate      func(context.Context, *sql.Conn) error
	lockTimeout   time.Duration
	unlockTimeout time.Duration
}

func (locker *validatingSessionLocker) SessionLock(ctx context.Context, conn *sql.Conn) (retErr error) {
	if locker == nil || nilMigrationCapability(locker.delegate) || locker.validate == nil {
		return newMigrationFailure(reasonMigrationLockAcquisitionFailed, nil)
	}

	lockCtx, cancel := context.WithTimeout(ctx, locker.effectiveLockTimeout())
	defer cancel()
	if err := locker.acquire(lockCtx, conn); err != nil {
		return err
	}

	release := true
	defer func() {
		if recovered := recover(); recovered != nil {
			retErr = newMigrationFailure(reasonSchemaMigrationExecutionFailed, nil)
		}
		if !release {
			return
		}
		if unlockErr := locker.unlock(ctx, conn); unlockErr != nil && retErr == nil {
			retErr = unlockErr
		}
	}()

	if err := locker.validate(ctx, conn); err != nil {
		return err
	}
	release = false
	return nil
}

func (locker *validatingSessionLocker) SessionUnlock(ctx context.Context, conn *sql.Conn) error {
	if locker == nil || nilMigrationCapability(locker.delegate) {
		return newMigrationFailure(reasonSchemaMigrationCleanupFailed, nil)
	}
	return locker.unlock(ctx, conn)
}

func nilMigrationCapability(value any) bool {
	if value == nil {
		return true
	}
	v := reflect.ValueOf(value)
	switch v.Kind() {
	case reflect.Chan, reflect.Func, reflect.Interface, reflect.Map, reflect.Pointer, reflect.Slice:
		return v.IsNil()
	default:
		return false
	}
}

func (locker *validatingSessionLocker) acquire(ctx context.Context, conn *sql.Conn) (retErr error) {
	defer func() {
		if recover() != nil {
			retErr = newMigrationFailure(reasonMigrationLockAcquisitionFailed, nil)
		}
		if retErr != nil {
			discardMigrationSession(conn)
		}
	}()
	if err := locker.delegate.SessionLock(ctx, conn); err != nil {
		return newMigrationFailure(reasonMigrationLockAcquisitionFailed, err)
	}
	return nil
}

func (locker *validatingSessionLocker) unlock(ctx context.Context, conn *sql.Conn) (retErr error) {
	defer func() {
		if recover() != nil {
			retErr = newMigrationFailure(reasonSchemaMigrationCleanupFailed, nil)
		}
		if retErr != nil {
			discardMigrationSession(conn)
		}
	}()
	detached := context.WithoutCancel(ctx)
	unlockCtx, cancel := context.WithTimeout(detached, locker.effectiveUnlockTimeout())
	defer cancel()
	if err := locker.delegate.SessionUnlock(unlockCtx, conn); err != nil {
		return newMigrationFailure(reasonSchemaMigrationCleanupFailed, err)
	}
	return nil
}

func discardMigrationSession(conn *sql.Conn) {
	if conn != nil {
		// Close alone would return a possibly locked session to the borrowed
		// pool. ErrBadConn retires only this physical connection.
		_ = conn.Raw(func(any) error { return driver.ErrBadConn })
	}
}

func (locker *validatingSessionLocker) effectiveLockTimeout() time.Duration {
	if locker.lockTimeout > 0 {
		return locker.lockTimeout
	}
	return migrationLockTimeout
}

func (locker *validatingSessionLocker) effectiveUnlockTimeout() time.Duration {
	if locker.unlockTimeout > 0 {
		return locker.unlockTimeout
	}
	return migrationUnlockTimeout
}

var _ gooselock.SessionLocker = (*validatingSessionLocker)(nil)
