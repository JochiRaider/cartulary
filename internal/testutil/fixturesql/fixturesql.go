// Package fixturesql runs the statements of test-support packages on whichever
// database handle a test holds: a pool or another dbport.DB, a pgx
// transaction, or a database/sql handle or transaction. The statements stay in
// the package that owns the table; this package holds none.
package fixturesql

import (
	"context"
	"database/sql"
	"fmt"
	"testing"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/stdlib"

	"github.com/JochiRaider/cartulary/internal/platform/postgres/dbport"
	"github.com/JochiRaider/cartulary/internal/platform/sqlshape"
)

// Exec runs one statement and returns the number of rows it affected.
func Exec(db any, statement sqlshape.Statement, args ...any) (int64, error) {
	ctx := context.Background()
	switch typed := db.(type) {
	case pgx.Tx:
		tag, err := typed.Exec(ctx, sqlshape.CommandText(statement), args...)
		return tag.RowsAffected(), err
	case dbport.DB:
		tag, err := typed.Exec(ctx, sqlshape.CommandText(statement), args...)
		return tag.RowsAffected(), err
	case *sql.Tx:
		return affected(typed.ExecContext(ctx, sqlshape.CommandText(statement), args...))
	case *sql.DB:
		return affected(typed.ExecContext(ctx, sqlshape.CommandText(statement), args...))
	default:
		return 0, fmt.Errorf("unsupported fixture database %T", db)
	}
}

// QueryRow runs one statement that returns a row, such as an INSERT with a
// RETURNING clause, and scans that row.
func QueryRow(db any, statement sqlshape.Statement, args []any, dest ...any) error {
	ctx := context.Background()
	switch typed := db.(type) {
	case pgx.Tx:
		return typed.QueryRow(ctx, sqlshape.CommandText(statement), args...).Scan(dest...)
	case dbport.DB:
		return typed.QueryRow(ctx, sqlshape.CommandText(statement), args...).Scan(dest...)
	case *sql.Tx:
		return typed.QueryRowContext(ctx, sqlshape.CommandText(statement), args...).Scan(dest...)
	case *sql.DB:
		return typed.QueryRowContext(ctx, sqlshape.CommandText(statement), args...).Scan(dest...)
	default:
		return fmt.Errorf("unsupported fixture database %T", db)
	}
}

// Change runs a statement that must affect at least one row. A fixture that
// changes nothing would leave its test proving something else, so it fails.
func Change(t testing.TB, db any, what string, statement sqlshape.Statement, args ...any) {
	t.Helper()
	count, err := Exec(db, statement, args...)
	if err != nil {
		t.Fatalf("%s: %v", what, err)
	}
	if count == 0 {
		t.Fatalf("%s: the statement changed no row", what)
	}
}

// InTransaction runs body in one transaction. A transaction the caller already
// holds is used as it is and stays open; any other handle gets a transaction
// that commits when body succeeds.
func InTransaction(db any, body func(tx any) error) error {
	ctx := context.Background()
	switch typed := db.(type) {
	case pgx.Tx, *sql.Tx:
		return body(typed)
	case dbport.DB:
		tx, err := typed.BeginTx(ctx, pgx.TxOptions{})
		if err != nil {
			return err
		}
		defer func() { _ = tx.Rollback(ctx) }()
		if err := body(tx); err != nil {
			return err
		}
		return tx.Commit(ctx)
	case *sql.DB:
		tx, err := typed.BeginTx(ctx, nil)
		if err != nil {
			return err
		}
		defer func() { _ = tx.Rollback() }()
		if err := body(tx); err != nil {
			return err
		}
		return tx.Commit()
	default:
		return fmt.Errorf("unsupported fixture database %T", db)
	}
}

// WithPort runs body with the port that production stores take. It adapts a
// database/sql pool of the pgx driver through one of its connections.
func WithPort(db any, body func(dbport.DB) error) error {
	switch typed := db.(type) {
	case dbport.DB:
		return body(typed)
	case *sql.DB:
		conn, err := typed.Conn(context.Background())
		if err != nil {
			return err
		}
		defer func() { _ = conn.Close() }()
		return conn.Raw(func(driver any) error {
			native, ok := driver.(*stdlib.Conn)
			if !ok {
				return fmt.Errorf("unsupported fixture database driver %T", driver)
			}
			return body(native.Conn())
		})
	default:
		return fmt.Errorf("unsupported fixture database %T", db)
	}
}

func affected(result sql.Result, err error) (int64, error) {
	if err != nil {
		return 0, err
	}
	return result.RowsAffected()
}
