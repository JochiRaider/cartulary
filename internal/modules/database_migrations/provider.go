package database_migrations

import (
	"context"
	"database/sql"
	"io"
	"log"

	"github.com/pressly/goose/v3"
	"github.com/pressly/goose/v3/database"
	gooselock "github.com/pressly/goose/v3/lock"
)

const (
	gooseLedgerTable = "public.goose_db_version"

	// migrationLockID serializes the work of migrating on the session that runs
	// the migrations. admissionLockID is held on another session from the
	// inspection of a target until its stored formats are committed.
	migrationLockID = int64(4097083626)
	admissionLockID = int64(4097083627)
)

func newSessionLocker(lockID int64) (gooselock.SessionLocker, error) {
	return gooselock.NewPostgresSessionLocker(
		gooselock.WithLockID(lockID),
		gooselock.WithLockTimeout(1, 300),
		gooselock.WithUnlockTimeout(1, 30),
	)
}

// newProvider constructs a Goose provider over source for one invocation, with
// the owner's lock policy and without Goose's global registry or output.
func newProvider(db *sql.DB, source *Source, locker gooselock.SessionLocker) (*goose.Provider, error) {
	return goose.NewProvider(
		goose.DialectPostgres,
		db,
		sourceFiles(source.migrations),
		goose.WithDisableGlobalRegistry(true),
		goose.WithLogger(log.New(io.Discard, "", 0)),
		goose.WithSessionLocker(locker),
		goose.WithTableName(gooseLedgerTable),
	)
}

// initializeLedger creates Goose's ledger on the admission session. A committed
// empty ledger is an interrupted initialization, not a fresh target: if this
// session is lost later, another initializer rejects that retained state.
func initializeLedger(ctx context.Context, conn *sql.Conn) error {
	store, err := database.NewStore(database.DialectPostgres, gooseLedgerTable)
	if err != nil {
		return err
	}
	tx, err := conn.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	if err := store.CreateVersionTable(ctx, tx); err != nil {
		return err
	}
	if err := store.Insert(ctx, tx, database.InsertRequest{Version: 0}); err != nil {
		return err
	}
	return tx.Commit()
}
