package application

import (
	"context"
	"errors"
	"fmt"
	"sync"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"

	"github.com/JochiRaider/cartulary/internal/modules/recovery"
	"github.com/JochiRaider/cartulary/internal/platform/postgres/dbport"
)

// lockReleaseTimeout bounds the statement that gives the lock back. Ending
// the session frees the lock whether or not that statement ran.
const lockReleaseTimeout = 5 * time.Second

// LockSession is one PostgreSQL session that an operation owns for as long as
// it holds the recovery-operation lock.
type LockSession interface {
	dbport.DB
	// Ended reports whether the server session is gone.
	Ended() bool
	// HoldIdentity takes, for the session, the lock that serializes journal
	// writes for one operation ID. It waits for a writer that holds it.
	HoldIdentity(context.Context, uuid.UUID) error
	// ReleaseIdentity gives that lock back.
	ReleaseIdentity(context.Context, uuid.UUID) error
	// End closes the session. Every lock it holds ends with it.
	End()
}

// errOperationLockLost marks a failure met on the lock's session after that
// session, and with it the lock, was gone. NewFailure reports any failure it
// caused as operation_lock_unavailable.
var errOperationLockLost = errors.New("recovery operation lock was lost")

var errLockSessionInTransaction = errors.New("recovery lock session already has an open transaction")

// operationLock is the recovery-operation lock (Core 04 REQ-04-113) together
// with the one database session that holds it. The lock is a session-level
// advisory lock, so it lasts exactly as long as that session.
//
// The lock is also the database handle of the operation that holds it:
//
//   - Every write to Recovery state commits through it: journal admissions
//     and succeeded terminal records, the candidate register, backup
//     publication, restore-verification runs and disposal. A commit on the
//     lock's session proves the lock was held at that commit, so an operation
//     that lost its lock has no connection left that can publish.
//   - Every read that an operation decides on runs through it, so the read
//     fails once the lock is gone.
//   - A storage step has no transaction to share with the lock. It calls
//     assertHeld first and writes only under a name no later operation uses.
//
// A failed terminal record publishes nothing and must survive the loss of the
// lock that caused it, so it is written through the pool (journalRoute).
type operationLock struct {
	session LockSession
	pool    PostgresPool

	mu   sync.Mutex
	open *sessionTx
}

func (service Service) acquireOperationLock(ctx context.Context, pool PostgresPool) (*operationLock, error) {
	if service.OpenLockSession == nil {
		return nil, errors.New("operator recovery requires a lock session factory")
	}
	session, err := service.OpenLockSession(ctx, pool)
	if err != nil {
		return nil, fmt.Errorf("open recovery operation lock session: %w", err)
	}
	// The session is idle between the operation's statements. A server
	// idle-session timeout would end it, and the lock with it, during any
	// long step.
	if _, err := session.Exec(ctx, `SET idle_session_timeout = 0`); err != nil {
		session.End()
		return nil, fmt.Errorf("keep recovery operation lock session open: %w", err)
	}
	var locked bool
	if err := session.QueryRow(ctx, `SELECT pg_try_advisory_lock($1)`, recoveryOperationAdvisoryLockKey).Scan(&locked); err != nil {
		session.End()
		return nil, fmt.Errorf("acquire recovery operation advisory lock: %w", err)
	}
	if !locked {
		session.End()
		return nil, NewFailure(FailureOperationLockUnavailable, errors.New("recovery operation lock unavailable"))
	}
	return &operationLock{session: session, pool: pool}, nil
}

// release gives the lock back and ends its session. The unlock statement
// waits for the server, so the lock is free when release returns; ending the
// session frees it even when that statement could not run.
func (lock *operationLock) release() {
	ctx, cancel := context.WithTimeout(context.Background(), lockReleaseTimeout)
	defer cancel()
	_, _ = lock.session.Exec(ctx, `SELECT pg_advisory_unlock_all()`)
	lock.session.End()
}

// store is the Recovery store of an operation that holds the lock.
func (lock *operationLock) store() *recovery.Store {
	return recovery.NewStore(lock)
}

// assertHeld proves to a storage step that the lock is still held: a
// statement on the lock's own session fails once that session is gone. A
// cancelled or expired ctx says nothing about the lock, so that error is
// returned as it is.
func (lock *operationLock) assertHeld(ctx context.Context) error {
	var one int
	if err := lock.QueryRow(ctx, `SELECT 1`).Scan(&one); err != nil {
		if ctxErr := ctx.Err(); ctxErr != nil {
			return fmt.Errorf("check recovery operation lock: %w", ctxErr)
		}
		return NewFailure(FailureOperationLockUnavailable, fmt.Errorf("%w: %w", errOperationLockLost, err))
	}
	return nil
}

// reserveIdentity holds the journal's per-ID lock on the lock's session, from
// a restore's first read of its operation ID until its admission record
// commits. A restore publishes its target's restoring state between those two
// (Core 01 REQ-01-648), so without the reservation another operation could
// take the ID in between and leave the target quarantined. A competing
// admission waits, then reads the restore's record and is refused.
func (lock *operationLock) reserveIdentity(ctx context.Context, operationID uuid.UUID) error {
	return lock.lost(ctx, lock.session.HoldIdentity(ctx, operationID))
}

// releaseIdentity ends the reservation. The session's end ends it too.
func (lock *operationLock) releaseIdentity(operationID uuid.UUID) {
	ctx, cancel := context.WithTimeout(context.Background(), lockReleaseTimeout)
	defer cancel()
	_ = lock.session.ReleaseIdentity(ctx, operationID)
}

// lost marks err as caused by the loss of the lock when the session is gone
// and ctx is not the reason.
func (lock *operationLock) lost(ctx context.Context, err error) error {
	if err == nil || ctx.Err() != nil || !lock.session.Ended() {
		return err
	}
	return fmt.Errorf("%w: %w", errOperationLockLost, err)
}

// The session runs one statement or one transaction at a time. A transaction
// begun while another is open would join it on the server and commit with it,
// so that is refused here.
func (lock *operationLock) requireNoTransaction() error {
	lock.mu.Lock()
	defer lock.mu.Unlock()
	if lock.open != nil {
		return errLockSessionInTransaction
	}
	return nil
}

func (lock *operationLock) Exec(ctx context.Context, sql string, arguments ...any) (pgconn.CommandTag, error) {
	if err := lock.requireNoTransaction(); err != nil {
		return pgconn.CommandTag{}, err
	}
	tag, err := lock.session.Exec(ctx, sql, arguments...)
	return tag, lock.lost(ctx, err)
}

func (lock *operationLock) Query(ctx context.Context, sql string, arguments ...any) (pgx.Rows, error) {
	if err := lock.requireNoTransaction(); err != nil {
		return nil, err
	}
	rows, err := lock.session.Query(ctx, sql, arguments...)
	if err != nil {
		return nil, lock.lost(ctx, err)
	}
	return sessionRows{Rows: rows, lock: lock, ctx: ctx}, nil
}

func (lock *operationLock) QueryRow(ctx context.Context, sql string, arguments ...any) pgx.Row {
	if err := lock.requireNoTransaction(); err != nil {
		return sessionRow{err: err}
	}
	return sessionRow{row: lock.session.QueryRow(ctx, sql, arguments...), lock: lock, ctx: ctx}
}

func (lock *operationLock) BeginTx(ctx context.Context, options pgx.TxOptions) (pgx.Tx, error) {
	opened := &sessionTx{lock: lock}
	lock.mu.Lock()
	if lock.open != nil {
		lock.mu.Unlock()
		return nil, errLockSessionInTransaction
	}
	lock.open = opened
	lock.mu.Unlock()
	tx, err := lock.session.BeginTx(ctx, options)
	if err != nil {
		lock.closed(opened)
		return nil, lock.lost(ctx, err)
	}
	opened.Tx = tx
	return opened, nil
}

func (lock *operationLock) closed(tx *sessionTx) {
	lock.mu.Lock()
	defer lock.mu.Unlock()
	if lock.open == tx {
		lock.open = nil
	}
}

// sessionTx is a transaction on the lock's session.
type sessionTx struct {
	pgx.Tx
	lock *operationLock
}

func (tx *sessionTx) Commit(ctx context.Context) error {
	err := tx.Tx.Commit(ctx)
	tx.lock.closed(tx)
	return tx.lock.lost(ctx, err)
}

func (tx *sessionTx) Rollback(ctx context.Context) error {
	err := tx.Tx.Rollback(ctx)
	tx.lock.closed(tx)
	return err
}

func (tx *sessionTx) Exec(ctx context.Context, sql string, arguments ...any) (pgconn.CommandTag, error) {
	tag, err := tx.Tx.Exec(ctx, sql, arguments...)
	return tag, tx.lock.lost(ctx, err)
}

func (tx *sessionTx) Query(ctx context.Context, sql string, arguments ...any) (pgx.Rows, error) {
	rows, err := tx.Tx.Query(ctx, sql, arguments...)
	if err != nil {
		return nil, tx.lock.lost(ctx, err)
	}
	return sessionRows{Rows: rows, lock: tx.lock, ctx: ctx}, nil
}

func (tx *sessionTx) QueryRow(ctx context.Context, sql string, arguments ...any) pgx.Row {
	return sessionRow{row: tx.Tx.QueryRow(ctx, sql, arguments...), lock: tx.lock, ctx: ctx}
}

type sessionRow struct {
	row  pgx.Row
	lock *operationLock
	ctx  context.Context
	err  error
}

func (row sessionRow) Scan(destination ...any) error {
	if row.err != nil {
		return row.err
	}
	return row.lock.lost(row.ctx, row.row.Scan(destination...))
}

type sessionRows struct {
	pgx.Rows
	lock *operationLock
	ctx  context.Context
}

func (rows sessionRows) Err() error {
	return rows.lock.lost(rows.ctx, rows.Rows.Err())
}

// journalRoute is where an operation's journal records are written and read.
type journalRoute struct {
	// records commits admissions and succeeded terminal records, and answers
	// the journal reads an operation decides on.
	records dbport.DB
	// failures commits failed terminal records.
	failures dbport.DB
}

// journal is the route of an operation that holds the lock. A failed record
// goes through the pool, so it is written even when the failure is the loss
// of the lock.
func (lock *operationLock) journal() journalRoute {
	return journalRoute{records: lock, failures: lock.pool}
}

// unlockedJournal is the route of a run that holds no operation lock: a
// restore-verify due run with nothing due (Core 01 REQ-01-595).
func unlockedJournal(pool PostgresPool) journalRoute {
	return journalRoute{records: pool, failures: pool}
}

// unlockedStore reads Recovery state for a caller that holds no operation
// lock and publishes nothing: backup inspect latest, and the listing of
// backups due for verification.
func unlockedStore(pool PostgresPool) *recovery.Store {
	return recovery.NewStore(pool)
}

// selectLatestUnderLock takes the recovery-operation lock and then selects
// the latest successful retained backup (Core 01 REQ-01-595). Restore latest
// and restore-verify latest get their backup only from here, so no backup
// set is published or disposed of between their selection and their end. The
// selection is the operation's one verification pass over the backup: what it
// returns is what admission and restore use. The caller releases the lock. A
// failed selection releases it here.
func (service Service) selectLatestUnderLock(ctx context.Context, live *restoreRuntime) (*operationLock, *recovery.VerifiedBackup, error) {
	lock, err := service.acquireOperationLock(ctx, live.sourcePool)
	if err != nil {
		return nil, nil, err
	}
	verified, err := service.lockedCatalog(lock, live.backups).RestoreCandidateBackup(ctx, service.now())
	if err != nil {
		lock.release()
		return nil, nil, classifyAdmissionFailure(err)
	}
	return lock, verified, nil
}

// lockedCatalog reads backup metadata through the lock and artifacts from
// storage.
func (service Service) lockedCatalog(lock *operationLock, storage recovery.BackupStorage) *recovery.BackupCatalog {
	return recovery.NewBackupCatalog(lock.store(), storage, service.ExtensionBackups, service.RecoveryStateCatalog, service.MigrationPosition)
}
