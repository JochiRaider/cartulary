package recovery_test

import (
	"database/sql"
	"errors"
	"testing"

	"github.com/JochiRaider/cartulary/internal/platform/postgres"
	"github.com/JochiRaider/cartulary/internal/testutil/pgtest"
	"github.com/jackc/pgx/v5/pgconn"
)

// TestRecoveryTargetControlInitializationAndPrivileges_Integration proves the
// control record of a fresh target and what each database role can do to it.
func TestRecoveryTargetControlInitializationAndPrivileges_Integration(t *testing.T) {
	target := pgtest.Start(t).PrepareIsolatedDatabaseT(t, "recovery-control-fresh")
	runtime := recoveryControlPurposeDB(t, target.DSN, postgres.PurposeRuntime)
	assertInitialRecoveryControl(t, runtime, "initialized")
	for _, statement := range []string{
		`UPDATE public.recovery_target_state SET revision=revision+1`,
		`DELETE FROM public.recovery_target_state`,
		`TRUNCATE public.recovery_target_state`,
		`INSERT INTO public.recovery_target_state (schema_id,state,revision) VALUES ('cartulary.recovery_target_state.v1','initialized',1)`,
	} {
		_, err := runtime.ExecContext(t.Context(), statement)
		assertRecoveryControlSQLState(t, err, "42501")
	}
	recovery := recoveryControlPurposeDB(t, target.DSN, postgres.PurposeRecovery)
	assertInitialRecoveryControl(t, recovery, "initialized")
	if _, err := recovery.ExecContext(t.Context(), `UPDATE public.recovery_target_state SET revision=revision+1`); err != nil {
		t.Fatalf("Recovery cannot update its control record: %v", err)
	}
	for _, statement := range []string{
		`DELETE FROM public.recovery_target_state`,
		`TRUNCATE public.recovery_target_state`,
		`INSERT INTO public.recovery_target_state (schema_id,state,revision) VALUES ('cartulary.recovery_target_state.v1','initialized',1)`,
	} {
		_, err := recovery.ExecContext(t.Context(), statement)
		assertRecoveryControlSQLState(t, err, "42501")
	}
	for _, statement := range []string{
		`UPDATE public.recovery_target_state SET state='complete'`,
		`UPDATE public.recovery_target_state SET state='restoring'`,
		`UPDATE public.recovery_target_state SET state='resetting'`,
		`UPDATE public.recovery_target_state SET schema_id='retired'`,
		`UPDATE public.recovery_target_state SET revision=0`,
	} {
		_, err := recovery.ExecContext(t.Context(), statement)
		assertRecoveryControlSQLState(t, err, "23514")
	}
}

func recoveryControlPurposeDB(t *testing.T, dsn string, purpose postgres.Purpose) *sql.DB {
	t.Helper()
	db, err := pgtest.OpenPurposeDatabase(t.Context(), dsn, purpose)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = db.Close() })
	return db
}

func assertInitialRecoveryControl(t *testing.T, db *sql.DB, want string) {
	t.Helper()
	var schema, state string
	var revision int64
	var unbound bool
	if err := db.QueryRowContext(t.Context(), `SELECT schema_id,state,revision,
 ROW(target_generation_id,purpose,operation,operation_id,attempt_id,backup_set_id,
 recovery_state_catalog_sha256,codec_registry_sha256,database_sha256,object_store_sha256,
 reference_pack_storage_sha256,export_outputs_sha256,completion_evidence_sha256) IS NULL
 FROM public.recovery_target_state WHERE singleton`).Scan(&schema, &state, &revision, &unbound); err != nil {
		t.Fatal(err)
	}
	if schema != "cartulary.recovery_target_state.v1" || state != want || revision != 1 || !unbound {
		t.Fatalf("unexpected initial control state: schema=%s state=%s revision=%d unbound=%t", schema, state, revision, unbound)
	}
}

func assertRecoveryControlSQLState(t *testing.T, err error, want string) {
	t.Helper()
	var pgErr *pgconn.PgError
	if !errors.As(err, &pgErr) || pgErr.Code != want {
		t.Fatalf("expected SQLSTATE %s, got %v", want, err)
	}
}
