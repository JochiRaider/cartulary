package auth_test

import (
	"errors"
	"testing"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"

	"github.com/JochiRaider/cartulary/internal/modules/auth/testsupport/storetest"
)

// TestAccountAddressKey_Integration proves which two account addresses are one
// for the stored schema: only the letters A to Z fold, and the address keeps the
// form in which it was written.
func TestAccountAddressKey_Integration(t *testing.T) {
	ctx := t.Context()
	db := storetest.StartStore(t, "account-address-key").DB
	const add = `INSERT INTO users(email,display_name,password_hash) VALUES ($1,'Account','unused')`
	if _, err := db.Exec(ctx, add, "Audit.Änne@Example.test"); err != nil {
		t.Fatal(err)
	}
	attempt, err := db.BeginTx(ctx, pgx.TxOptions{})
	if err != nil {
		t.Fatal(err)
	}
	_, err = attempt.Exec(ctx, add, "AUDIT.Änne@example.TEST")
	if rollbackErr := attempt.Rollback(ctx); rollbackErr != nil {
		t.Fatal(rollbackErr)
	}
	var refusal *pgconn.PgError
	if !errors.As(err, &refusal) || refusal.ConstraintName != "users_email_unique_idx" {
		t.Fatalf("an equal address: got %v, want a refusal by users_email_unique_idx", err)
	}
	if _, err := db.Exec(ctx, add, "audit.änne@example.test"); err != nil {
		t.Fatalf("an address that differs in a letter outside A to Z: %v", err)
	}
	if count := storetest.QueryCount(t, db, `SELECT count(*) FROM users WHERE email = 'Audit.Änne@Example.test'`); count != 1 {
		t.Fatalf("accounts with the written address = %d, want 1", count)
	}
}
