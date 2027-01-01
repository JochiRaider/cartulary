package database_migrations

import (
	"context"
	"database/sql"
	"errors"
)

// ApplicationCryptoFormat identifies stored formats, independently of the binary's module version.
const ApplicationCryptoFormat = "cartulary.application_crypto_format.v1"

var ErrIncompatibleCryptoState = errors.New("application cryptographic state incompatible; provision a fresh target or use its matching release")

const cryptoIdentityPresentSQL = `SELECT to_regclass('public.application_crypto_format') IS NOT NULL`
const cryptoIdentityReadSQL = `SELECT count(*) = 1 AND COALESCE(bool_and(singleton AND format_id = $1), false) FROM public.application_crypto_format`

// RequireApplicationCryptoFormat inspects an already-open read-only capability.
// It never establishes identity, repairs a schema or acquires a serving lease.
func RequireApplicationCryptoFormat(ctx context.Context, reader LedgerReader) error {
	if ctx == nil || nilMigrationCapability(reader) {
		return ErrIncompatibleCryptoState
	}
	var present, current bool
	if err := reader.QueryRow(ctx, cryptoIdentityPresentSQL).Scan(&present); err != nil || !present {
		return ErrIncompatibleCryptoState
	}
	if err := reader.QueryRow(ctx, cryptoIdentityReadSQL, ApplicationCryptoFormat).Scan(&current); err != nil || !current {
		return ErrIncompatibleCryptoState
	}
	return nil
}

// inspectCryptoInitialization reports whether the target is fresh. A target
// that is neither fresh nor of the current format is refused.
func inspectCryptoInitialization(ctx context.Context, conn *sql.Conn) (bool, error) {
	var present bool
	if err := conn.QueryRowContext(ctx, cryptoIdentityPresentSQL).Scan(&present); err != nil {
		return false, ErrIncompatibleCryptoState
	}
	if present {
		var current bool
		if err := conn.QueryRowContext(ctx, cryptoIdentityReadSQL, ApplicationCryptoFormat).Scan(&current); err != nil || !current {
			return false, ErrIncompatibleCryptoState
		}
		return false, nil
	}
	var ledger bool
	if err := conn.QueryRowContext(ctx, `SELECT to_regclass('public.goose_db_version') IS NOT NULL`).Scan(&ledger); err != nil || ledger {
		return false, ErrIncompatibleCryptoState
	}
	contaminated, err := databaseHasPreexistingObjects(ctx, conn)
	if err != nil || contaminated {
		return false, ErrIncompatibleCryptoState
	}
	return true, nil
}

func sameCryptoTarget(ctx context.Context, conn *sql.Conn, db *sql.DB) error {
	const query = `SELECT current_database(), current_user, COALESCE(inet_server_addr()::text,''), COALESCE(inet_server_port(),0)`
	var left, right [4]string
	if err := conn.QueryRowContext(ctx, query).Scan(&left[0], &left[1], &left[2], &left[3]); err != nil {
		return ErrIncompatibleCryptoState
	}
	if err := db.QueryRowContext(ctx, query).Scan(&right[0], &right[1], &right[2], &right[3]); err != nil || left != right {
		return ErrIncompatibleCryptoState
	}
	return nil
}
