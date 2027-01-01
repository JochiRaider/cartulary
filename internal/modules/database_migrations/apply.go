package database_migrations

import (
	"context"
	"database/sql"
	"errors"
)

var errNilMigrateContext = errors.New("postgres migrate: nil context")

// Apply advances a database to the head of source. It is the only way to
// migrate, for the product and for test databases alike.
//
// One session of admissionDB holds the admission lock from the inspection of
// the target until its stored formats are committed. The migrations run on a
// session of db under a lock of their own, which still serializes the work if
// the admission session is lost. The two handles must be distinct pools for the
// same database, so that waiting initializers cannot exhaust the one that works.
// Both are borrowed.
//
// The database is judged three times: under the admission lock, on the session
// that migrates, and on the admission session once the work is done.
func Apply(ctx context.Context, db, admissionDB *sql.DB, source *Source, inspectFreshDependencies func(context.Context) error) (retErr error) {
	if ctx == nil {
		return newMigrationFailure(reasonMigrationContextInvalid, errNilMigrateContext)
	}
	if err := ctx.Err(); err != nil {
		return newMigrationFailure(reasonSchemaMigrationExecutionFailed, err)
	}
	if err := validateSource(source); err != nil {
		return newMigrationFailure(reasonMigrationSourceInvalid, err)
	}
	if db == nil || admissionDB == nil || db == admissionDB || inspectFreshDependencies == nil {
		return newMigrationFailure(reasonMigrationDatabaseUnavailable, nil)
	}
	delegate, err := newSessionLocker(admissionLockID)
	if err != nil {
		return newMigrationFailure(reasonMigrationLockAcquisitionFailed, err)
	}
	conn, err := admissionDB.Conn(ctx)
	if err != nil {
		return newMigrationFailure(reasonMigrationDatabaseUnavailable, err)
	}
	defer func() {
		if err := conn.Close(); retErr == nil && err != nil {
			retErr = newMigrationFailure(reasonSchemaMigrationCleanupFailed, err)
		}
	}()
	var fresh, workNeeded bool
	admission := &validatingSessionLocker{delegate: delegate, validate: func(ctx context.Context, conn *sql.Conn) error {
		err := sameCryptoTarget(ctx, conn, db)
		if err != nil {
			return err
		}
		if fresh, err = inspectCryptoInitialization(ctx, conn); err != nil {
			return err
		}
		workNeeded, err = migrationWorkNeeded(ctx, conn, source)
		return err
	}}
	if err := admission.SessionLock(ctx, conn); err != nil {
		return err
	}
	defer func() {
		if recover() != nil {
			retErr = newMigrationFailure(reasonSchemaMigrationExecutionFailed, nil)
		}
		if err := admission.SessionUnlock(ctx, conn); retErr == nil {
			retErr = err
		}
	}()

	if fresh {
		// Application composition supplies a read-only inspection of its storage
		// bindings. It runs inside the exclusion, before anything is written.
		if err := inspectFreshDependencies(ctx); err != nil {
			return ErrIncompatibleCryptoState
		}
		// The ledger is committed on the admission session before the provider
		// starts. If admission is lost later, the target cannot look empty to
		// another initializer.
		if err := initializeLedger(ctx, conn); err != nil {
			return newMigrationFailure(reasonSchemaMigrationExecutionFailed, err)
		}
	}
	if workNeeded {
		if err := runMigrations(ctx, db, source); err != nil {
			return err
		}
	}

	if err := ctx.Err(); err != nil {
		return newMigrationFailure(reasonSchemaMigrationExecutionFailed, err)
	}
	if workNeeded, err = migrationWorkNeeded(ctx, conn, source); err != nil {
		return err
	}
	if workNeeded {
		return newMigrationFailure(reasonSchemaMigrationPostcondition, nil)
	}
	if fresh {
		if err := inspectFreshDependencies(ctx); err != nil {
			return ErrIncompatibleCryptoState
		}
		if _, err := conn.ExecContext(ctx, `INSERT INTO public.application_crypto_format (singleton,format_id) VALUES (true,$1)`, ApplicationCryptoFormat); err != nil {
			return newMigrationFailure(reasonSchemaMigrationPostcondition, err)
		}
	}
	return nil
}

// runMigrations applies the pending migrations on one session of db, which
// holds the migration lock and judges the database again before it starts.
func runMigrations(ctx context.Context, db *sql.DB, source *Source) (retErr error) {
	defer func() {
		if recover() != nil {
			retErr = newMigrationFailure(reasonSchemaMigrationExecutionFailed, nil)
		}
	}()
	delegate, err := newSessionLocker(migrationLockID)
	if err != nil {
		return newMigrationFailure(reasonMigrationLockAcquisitionFailed, err)
	}
	provider, err := newProvider(db, source, &validatingSessionLocker{delegate: delegate, validate: func(ctx context.Context, conn *sql.Conn) error {
		_, err := migrationWorkNeeded(ctx, conn, source)
		return err
	}})
	if err != nil {
		return newMigrationFailure(reasonSchemaMigrationExecutionFailed, err)
	}
	if _, err := provider.Up(ctx); err != nil {
		return normalizeProviderFailure(ctx, err)
	}
	return nil
}
