package operatortest

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"os"
	"path/filepath"
	"reflect"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/JochiRaider/cartulary/internal/testutil/referencetest"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/JochiRaider/cartulary/internal/app/projectionassembly"
	"github.com/JochiRaider/cartulary/internal/app/recoveryassembly"
	"github.com/JochiRaider/cartulary/internal/app/referenceassembly"
	"github.com/JochiRaider/cartulary/internal/modules/recovery"
	"github.com/JochiRaider/cartulary/internal/modules/reference_data"
	"github.com/JochiRaider/cartulary/internal/platform/canonicaljson"
	"github.com/JochiRaider/cartulary/internal/platform/postgres"
	"github.com/JochiRaider/cartulary/internal/platform/workbookprobe"
	"github.com/JochiRaider/cartulary/internal/testutil/pgtest"
	"github.com/JochiRaider/cartulary/internal/testutil/recoverytest"
	"github.com/google/uuid"
)

func TestCanonicalOperatorRestoreBundle_Process(t *testing.T) {
	for _, scenario := range []struct {
		name string
		age  time.Duration
	}{{"fresh", time.Minute}, {"expired_source_retention", 40 * 24 * time.Hour}} {
		t.Run(scenario.name, func(t *testing.T) {
			ctx := context.Background()
			harness := pgtest.Start(t)
			sourceDB := harness.PrepareIsolatedDatabaseT(t, "portable-source")
			targetDB := harness.PrepareIsolatedDatabaseT(t, "portable-target")
			sourceCfg := operatorExplicitConfig(t, sourceDB.DSN, postgres.PurposeRecovery)
			targetCfg := operatorExplicitConfig(t, targetDB.DSN, postgres.PurposeRecovery)
			actor := seedOperatorUser(t, sourceDB.DSN, "portable@example.test", true, true)
			incident := seedOperatorIncident(t, sourceDB.DSN, actor, "PORTABLE")
			pool := mustOpenOperatorPool(t, sourceDB.DSN)
			storage := newOperatorEncryptedBackupStorage(t, sourceCfg.backupRoot)
			id := uuid.New()
			point := time.Now().UTC().Add(-scenario.age)
			backup := seedOperatorRecoveryBackupSet(t, ctx, pool, sourceCfg, storage, id, point, "portable")
			state, err := recoveryassembly.CurrentRecoveryStateCatalog()
			if err != nil {
				t.Fatal(err)
			}
			bin := injectedOperatorBinary(t)
			binary, err := os.ReadFile(bin)
			if err != nil {
				t.Fatal(err)
			}
			digest := sha256.Sum256(binary)
			output := filepath.Join(t.TempDir(), "bundle")
			destination, err := recoveryassembly.NewTransferDirectory(ctx, output, uuid.New(), func(context.Context, uuid.UUID) (bool, error) { return false, nil })
			if err != nil {
				t.Fatal(err)
			}
			// Simulate a completed historical export. Its original retention deadline is
			// already past when the real current-time operator is invoked below.
			catalog := recovery.NewBackupCatalog(recovery.NewStore(pool), storage, operatorExtensionBackupCatalog(t), state, recoverytest.MigrationPosition(t))
			verified, err := catalog.VerifyBackupSet(ctx, backup)
			if err != nil {
				t.Fatal(err)
			}
			if err := catalog.ExportTransfer(ctx, verified, hex.EncodeToString(digest[:]), point.Add(time.Second), destination); err != nil {
				t.Fatal(err)
			}
			if err := destination.Publish(ctx); err != nil {
				t.Fatal(err)
			}
			if err := destination.Close(); err != nil {
				t.Fatal(err)
			}
			sourceDeployment := loadOperatorConfig(t, sourceCfg.path)
			pool.Close()
			if err := recovery.CloseBackupStorage(storage); err != nil {
				t.Fatal(err)
			}
			if err := harness.RemoveDatabase(ctx, sourceDB.Name); err != nil {
				t.Fatal(err)
			}
			for _, root := range []string{sourceCfg.objectRoot, sourceCfg.backupRoot, sourceDeployment.Roots.ReferencePackStorage.Path, sourceDeployment.Roots.ExportOutputs.Path} {
				if err := os.RemoveAll(root); err != nil {
					t.Fatal(err)
				}
			}
			if err := os.Remove(sourceCfg.path); err != nil {
				t.Fatal(err)
			}
			op := uuid.NewString()
			args := []string{"restore", "bundle", "--bundle-directory", output, "--target-config-file", targetCfg.path, "--confirm-backup-set-id", id.String(), "--operation-id", op, "--progress", "jsonl"}
			wrong := append([]string{}, args...)
			wrong[7] = uuid.NewString()
			stdout, stderr, status := runOperatorBinary(t, bin, operatorRecoveryEnv(), portableWithoutProgress(wrong)...)
			requireOperatorRecoveryFailure(t, stdout, stderr, status, "restore_bundle", 2, "invalid_operator_request", "confirmation_mismatch")
			requireOperatorRestoreTargetUnmutated(t, targetDB.DSN)
			requireNoStagedTransferInput(t, targetCfg)
			if scenario.age > 24*time.Hour {
				stdout, stderr, status = runOperatorBinary(t, bin, operatorRecoveryEnv(), portableWithoutProgress(args)...)
				requireOperatorRecoveryFailure(t, stdout, stderr, status, "restore_bundle", 2, "invalid_operator_request", "stale_backup_unacknowledged")
				requireOperatorRestoreTargetUnmutated(t, targetDB.DSN)
				args = append(args, "--acknowledge-stale-backup", id.String())
			}
			if scenario.age <= 24*time.Hour {
				requirePortableTerminalFailureIsolatesTarget(t, harness, bin, args)
				requirePortableFailureIsRecorded(t, harness, bin, args)
				// A bundle restores only into a target at the migration
				// position its backup records (Core 04 REQ-04-113 item 3).
				elsewhereDB, elsewhereCfg := operatorDatabaseAtAnotherMigrationPosition(t, harness, "portable-elsewhere")
				elsewhere := slices.Clone(args)
				elsewhere[5], elsewhere[9] = elsewhereCfg.path, uuid.NewString()
				requireOperatorTargetRefusedUntouched(t, elsewhereDB.DSN, "restore_bundle", func() (string, string, int) {
					return runOperatorBinary(t, bin, operatorRecoveryEnv(), portableWithoutProgress(elsewhere)...)
				})
				requireNoStagedTransferInput(t, elsewhereCfg)
			}
			targetPool := mustOpenOperatorPool(t, targetDB.DSN)
			stdout, stderr, status = runOperatorBinary(t, bin, operatorRecoveryEnv(), args...)
			if status != 0 {
				t.Fatalf("source-loss restore: exit=%d stdout=%s stderr=%s", status, stdout, stderr)
			}
			payload := decodeOperatorRecoveryResult(t, stdout)
			requireOperatorRecoverySuccess(t, payload, "restore_bundle", id.String())
			requireNoStagedTransferInput(t, targetCfg)
			completed, err := recovery.ReadTargetControl(ctx, targetPool)
			if err != nil || completed.State != recovery.TargetComplete || completed.CompletionEvidenceSHA256 == nil {
				t.Fatal("portable restore did not complete control", completed, err)
			}
			requireOperatorRecoveryProgress(t, stderr, op, []string{"preflight", "artifact_validate", "postgres_restore", "object_restore", "projection_rebuild", "invariant_check", "journal_write", "finalize"})
			var count int
			if err := targetPool.QueryRow(ctx, `SELECT count(*) FROM users WHERE email='portable@example.test'`).Scan(&count); err != nil || count != 1 {
				t.Fatal("restored user missing", count, err)
			}
			targetDeployment := loadOperatorConfig(t, targetCfg.path)
			packs, err := referenceassembly.NewRootStorage(targetDeployment.Roots.TemporaryWork.Path, targetDeployment.Roots.ReferencePackStorage.Path)
			if err != nil {
				t.Fatal(err)
			}
			defer packs.Close()
			if err := referencetest.NewRuntime(t, reference_data.RuntimeOptions{Postgres: targetPool, Storage: packs}).ValidateRetainedState(ctx); err != nil {
				t.Fatal(err)
			}
			_, query, err := projectionassembly.NewRecoveryServices(targetPool)
			if err != nil {
				t.Fatal(err)
			}
			if _, err := query.ExecuteDefault(ctx, workbookprobe.BaseProfile, incident); err != nil {
				t.Fatal("restored workbook probe", err)
			}
			terminal, terminalCreatedAt := readPortableJournalRow(t, targetPool, op, "completion")
			// Exact replay accepts the committed completion. It must not rerun
			// engine writes or alter the encrypted journal.
			stdout, stderr, status = runOperatorBinary(t, bin, operatorRecoveryEnv(), args...)
			if status != 0 {
				t.Fatalf("exact portable replay: exit=%d stdout=%s stderr=%s", status, stdout, stderr)
			}
			requireOperatorRecoveryProgress(t, stderr, op, []string{"preflight", "artifact_validate", "journal_write", "finalize"})
			replayPayload := decodeOperatorRecoveryResult(t, stdout)
			afterReplay, err := recovery.ReadTargetControl(ctx, targetPool)
			if err != nil || afterReplay.Revision != completed.Revision || afterReplay.State != recovery.TargetComplete {
				t.Fatal("portable exact replay changed control", afterReplay, err)
			}
			requireOperatorReplayedResult(t, payload, replayPayload)
			requireOperatorRecordedTimes(t, payload, readPortableAuditSummary(t, targetPool, op))

			if err := targetPool.QueryRow(ctx, `SELECT count(*) FROM operator_recovery_journal WHERE operation_id=$1 AND operation='restore_bundle'`, op).Scan(&count); err != nil || count != 1 {
				t.Fatal("portable replay duplicated terminal evidence", count, err)
			}
			if after, afterCreatedAt := readPortableJournalRow(t, targetPool, op, "completion"); !reflect.DeepEqual(after, terminal) || !afterCreatedAt.Equal(terminalCreatedAt) {
				t.Fatal("portable replay changed encrypted completion")
			}
			if err := targetPool.QueryRow(ctx, `SELECT count(*) FROM deployment_admin_audit_events WHERE request_id=$1`, op).Scan(&count); err != nil || count != 1 {
				t.Fatal("portable completion has no single audit summary", count, err)
			}
			corrupt := terminal
			corrupt.SealedPayload = slices.Clone(terminal.SealedPayload)
			corrupt.SealedPayload[len(corrupt.SealedPayload)/2] ^= 1
			replacePortableJournalRow(t, targetPool, op, "completion", &corrupt, terminalCreatedAt)
			stdout, stderr, status = runOperatorBinary(t, bin, operatorRecoveryEnv(), portableWithoutProgress(args)...)
			requireOperatorRecoveryFailure(t, stdout, stderr, status, "restore_bundle", 3, "unsafe_restore_target", "target_database_not_fresh")
			// Lost completion is indeterminate, never permission to restore again.
			replacePortableJournalRow(t, targetPool, op, "completion", nil, time.Time{})
			stdout, stderr, status = runOperatorBinary(t, bin, operatorRecoveryEnv(), portableWithoutProgress(args)...)
			requireOperatorRecoveryFailure(t, stdout, stderr, status, "restore_bundle", 3, "unsafe_restore_target", "target_database_not_fresh")
			replacePortableJournalRow(t, targetPool, op, "completion", &terminal, terminalCreatedAt)
			// An unreadable journal is a journal failure, not an unfresh target.
			if _, err := targetPool.Exec(ctx, `REVOKE SELECT ON public.recovery_portable_journal FROM cartulary_recovery`); err != nil {
				t.Fatal(err)
			}
			stdout, stderr, status = runOperatorBinary(t, bin, operatorRecoveryEnv(), portableWithoutProgress(args)...)
			requireOperatorRecoveryFailure(t, stdout, stderr, status, "restore_bundle", 4, "restore_failed", "journal_write_failed")
			requireNoStagedTransferInput(t, targetCfg)
			if _, err := targetPool.Exec(ctx, `GRANT SELECT ON public.recovery_portable_journal TO cartulary_recovery`); err != nil {
				t.Fatal(err)
			}
			// An authentic intent for another transfer does not match this
			// bundle, so the retry reports the target marker invalid.
			intent, intentCreatedAt := readPortableJournalRow(t, targetPool, op, "intent")
			resealed := resealPortableIntent(t, op, intent, strings.Repeat("0", 64))
			replacePortableJournalRow(t, targetPool, op, "intent", &resealed, intentCreatedAt)
			stdout, stderr, status = runOperatorBinary(t, bin, operatorRecoveryEnv(), portableWithoutProgress(args)...)
			requireOperatorRecoveryFailure(t, stdout, stderr, status, "restore_bundle", 3, "unsafe_restore_target", "target_marker_invalid")
			replacePortableJournalRow(t, targetPool, op, "intent", &intent, intentCreatedAt)
			// The append-only journal holds no plaintext completion record.
			if terminal.SchemaID != recovery.OperatorRecoveryJournalSchemaID || bytes.Contains(terminal.SealedPayload, []byte(id.String())) {
				t.Fatal("portable completion is not sealed in the current journal envelope")
			}
			requireOperatorRecoverySafeOutput(t, stdout, stderr, output, targetCfg.path, sourceDB.DSN, targetDB.DSN, operatorRecoveryMasterKey)
			// Completed restore does not manufacture a fresh operational backup.
			stdout, stderr, status = runOperatorBinary(t, bin, operatorRecoveryEnv(), "backup", "inspect", "latest", "--source-config-file", targetCfg.path)
			requireOperatorRecoveryFailure(t, stdout, stderr, status, "backup_inspect_latest", 3, "backup_set_not_found", "no_successful_retained_backup")
		})
	}
}

func portableWithoutProgress(args []string) []string {
	out := []string{}
	for index := 0; index < len(args); index++ {
		if args[index] == "--progress" {
			index++
			continue
		}
		out = append(out, args[index])
	}
	return out
}

// requireNoStagedTransferInput checks that a finished restore bundle, whatever
// its outcome, left no staged input: none in the backup root, and no entry
// at all in temporary work.
func requireNoStagedTransferInput(t *testing.T, cfg operatorExplicitConfigFixture) {
	t.Helper()
	entries, err := os.ReadDir(cfg.backupRoot)
	if err != nil {
		t.Fatal(err)
	}
	for _, entry := range entries {
		if strings.HasPrefix(entry.Name(), "transfer-stage-") || strings.HasPrefix(entry.Name(), "portable-input-") {
			t.Fatalf("restore bundle left its staged input %s", entry.Name())
		}
	}
	// The staged input and its read spools are unnamed files, so temporary
	// work never holds an entry for them, whatever the outcome.
	leftovers, err := os.ReadDir(cfg.temporaryWork)
	if err != nil {
		t.Fatal(err)
	}
	if len(leftovers) != 0 {
		t.Fatalf("restore bundle left %s in temporary work", leftovers[0].Name())
	}
}

// requirePortableTerminalFailureIsolatesTarget restores the bundle into a
// second fresh target whose audit table rejects inserts. The terminal record
// and its audit summary commit together or not at all, so neither commits and
// the target stays isolated. Once the fault is cleared, a retry reports the
// restore indeterminate: it neither completes it nor restores again.
func requirePortableTerminalFailureIsolatesTarget(t *testing.T, harness *pgtest.Harness, bin string, args []string) {
	t.Helper()
	ctx := context.Background()
	target := harness.PrepareIsolatedDatabaseT(t, "portable-terminal-fault")
	cfg := operatorExplicitConfig(t, target.DSN, postgres.PurposeRecovery)
	op := uuid.NewString()
	args = slices.Clone(args)
	if args[4] != "--target-config-file" || args[8] != "--operation-id" {
		t.Fatalf("unexpected restore bundle arguments %q", args)
	}
	args[5], args[9] = cfg.path, op
	pool := mustOpenOperatorPool(t, target.DSN)
	if _, err := pool.Exec(ctx, `CREATE FUNCTION fail_portable_audit() RETURNS trigger LANGUAGE plpgsql AS $$ BEGIN RAISE EXCEPTION 'injected audit publication failure'; END $$;
CREATE TRIGGER fail_portable_audit BEFORE INSERT ON deployment_admin_audit_events FOR EACH ROW EXECUTE FUNCTION fail_portable_audit();`); err != nil {
		t.Fatal(err)
	}
	requireNoTerminalEvidence := func() {
		t.Helper()
		var portable, journal, audit int
		if err := pool.QueryRow(ctx, `SELECT
    (SELECT count(*) FROM recovery_portable_journal WHERE operation_id=$1 AND record_kind='completion'),
    (SELECT count(*) FROM operator_recovery_journal WHERE operation_id=$1),
    (SELECT count(*) FROM deployment_admin_audit_events WHERE request_id=$2)`, op, op).Scan(&portable, &journal, &audit); err != nil || portable+journal+audit != 0 {
			t.Fatal("terminal evidence committed without its audit summary", portable, journal, audit, err)
		}
		var intents int
		if err := pool.QueryRow(ctx, `SELECT count(*) FROM recovery_portable_journal WHERE operation_id=$1 AND record_kind='intent'`, op).Scan(&intents); err != nil || intents != 1 {
			t.Fatal("admitted portable restore has no single intent", intents, err)
		}
	}
	stdout, stderr, status := runOperatorBinary(t, bin, operatorRecoveryEnv(), portableWithoutProgress(args)...)
	requireOperatorRecoveryFailure(t, stdout, stderr, status, "restore_bundle", 4, "restore_failed", "journal_write_failed")
	requireNoStagedTransferInput(t, cfg)
	requireNoTerminalEvidence()
	quarantined, err := recovery.ReadTargetControl(ctx, pool)
	if err != nil || quarantined.State != recovery.TargetRestoring || quarantined.CompletionEvidenceSHA256 != nil {
		t.Fatal("failed portable terminal publication lost quarantine", quarantined, err)
	}
	if _, err := pool.Exec(ctx, `DROP TRIGGER fail_portable_audit ON deployment_admin_audit_events; DROP FUNCTION fail_portable_audit();`); err != nil {
		t.Fatal(err)
	}
	stdout, stderr, status = runOperatorBinary(t, bin, operatorRecoveryEnv(), portableWithoutProgress(args)...)
	requireOperatorRecoveryFailure(t, stdout, stderr, status, "restore_bundle", 3, "unsafe_restore_target", "target_database_not_fresh")
	requireNoStagedTransferInput(t, cfg)
	requireNoTerminalEvidence()
	if after, err := recovery.ReadTargetControl(ctx, pool); err != nil || after.State != recovery.TargetRestoring || after.Revision != quarantined.Revision {
		t.Fatal("indeterminate portable retry changed target control", after, err)
	}
}

// requirePortableFailureIsRecorded restores the bundle into a fresh target
// whose users table rejects the payload. The failure reports its own reason,
// is recorded once with its audit summary and states that record's times. The
// target stays isolated, and a retry neither restores again nor records
// anything. A restore loads rows as a replica, which only an ALWAYS trigger
// sees.
func requirePortableFailureIsRecorded(t *testing.T, harness *pgtest.Harness, bin string, args []string) {
	t.Helper()
	ctx := context.Background()
	target := harness.PrepareIsolatedDatabaseT(t, "portable-payload-fault")
	cfg := operatorExplicitConfig(t, target.DSN, postgres.PurposeRecovery)
	op := uuid.NewString()
	args = slices.Clone(args)
	args[5], args[9] = cfg.path, op
	pool := mustOpenOperatorPool(t, target.DSN)
	if _, err := pool.Exec(ctx, `CREATE FUNCTION reject_portable_payload() RETURNS trigger LANGUAGE plpgsql AS $$ BEGIN RAISE EXCEPTION 'injected payload failure'; END $$;
CREATE TRIGGER reject_portable_payload BEFORE INSERT ON users FOR EACH ROW EXECUTE FUNCTION reject_portable_payload();
ALTER TABLE users ENABLE ALWAYS TRIGGER reject_portable_payload;`); err != nil {
		t.Fatal(err)
	}
	requireOneRecord := func() {
		t.Helper()
		var completions, summaries int
		if err := pool.QueryRow(ctx, `SELECT
    (SELECT count(*) FROM recovery_portable_journal WHERE operation_id=$1 AND record_kind='completion'),
    (SELECT count(*) FROM deployment_admin_audit_events WHERE request_id=$2)`, op, op).Scan(&completions, &summaries); err != nil || completions != 1 || summaries != 1 {
			t.Fatalf("failed portable restore holds %d terminal records and %d audit summaries, err=%v; want one each", completions, summaries, err)
		}
		control, err := recovery.ReadTargetControl(ctx, pool)
		if err != nil || control.State != recovery.TargetRestoring || control.CompletionEvidenceSHA256 != nil {
			t.Fatal("failed portable restore lost quarantine", control, err)
		}
	}
	stdout, stderr, status := runOperatorBinary(t, bin, operatorRecoveryEnv(), portableWithoutProgress(args)...)
	requireOperatorRecoveryFailure(t, stdout, stderr, status, "restore_bundle", 4, "restore_failed", "postgres_restore_failed")
	requireNoStagedTransferInput(t, cfg)
	requireOneRecord()
	summaryJSON := readPortableAuditSummary(t, pool, op)
	requireOperatorRecordedTimes(t, decodeOperatorRecoveryResult(t, stdout), summaryJSON)
	var summary struct {
		Result      string `json:"result"`
		ErrorReason string `json:"error_reason"`
	}
	if err := json.Unmarshal([]byte(summaryJSON), &summary); err != nil || summary.Result != "failed" || summary.ErrorReason != "postgres_restore_failed" {
		t.Fatalf("failed portable restore audit summary %s, err=%v", summaryJSON, err)
	}
	stdout, stderr, status = runOperatorBinary(t, bin, operatorRecoveryEnv(), portableWithoutProgress(args)...)
	requireOperatorRecoveryFailure(t, stdout, stderr, status, "restore_bundle", 3, "unsafe_restore_target", "target_database_not_fresh")
	requireNoStagedTransferInput(t, cfg)
	requireOneRecord()
}

// readPortableAuditSummary reads the audit summary of a portable restore's
// terminal record.
func readPortableAuditSummary(t *testing.T, pool *pgxpool.Pool, op string) string {
	t.Helper()
	var summary string
	if err := pool.QueryRow(context.Background(), `SELECT after_json::text FROM deployment_admin_audit_events WHERE request_id=$1`, op).Scan(&summary); err != nil {
		t.Fatalf("read portable audit summary: %v", err)
	}
	return summary
}

// readPortableJournalRow reads one sealed portable restore record as stored.
func readPortableJournalRow(t *testing.T, pool *pgxpool.Pool, op string, kind string) (recovery.OperatorRecoveryJournalEnvelope, time.Time) {
	t.Helper()
	var envelope recovery.OperatorRecoveryJournalEnvelope
	var createdAt time.Time
	if err := pool.QueryRow(context.Background(), `SELECT recovery_portable_journal_id::text, envelope_schema_id, encryption_mode,
    key_fingerprint_sha256, payload_sha256, sealed_payload, created_at
FROM public.recovery_portable_journal WHERE operation_id=$1 AND record_kind=$2`, op, kind).Scan(
		&envelope.RecordID, &envelope.SchemaID, &envelope.EncryptionMode,
		&envelope.KeyFingerprintSHA256, &envelope.PayloadSHA256, &envelope.SealedPayload, &createdAt); err != nil {
		t.Fatalf("read portable %s record: %v", kind, err)
	}
	return envelope, createdAt
}

// replacePortableJournalRow stands in for someone with owner access to the
// target database: it removes the record and, given an envelope, stores that
// envelope in its place. Recovery itself can only read and append.
func replacePortableJournalRow(t *testing.T, pool *pgxpool.Pool, op string, kind string, envelope *recovery.OperatorRecoveryJournalEnvelope, createdAt time.Time) {
	t.Helper()
	ctx := context.Background()
	if _, err := pool.Exec(ctx, `DELETE FROM public.recovery_portable_journal WHERE operation_id=$1 AND record_kind=$2`, op, kind); err != nil {
		t.Fatalf("remove portable %s record: %v", kind, err)
	}
	if envelope == nil {
		return
	}
	if _, err := pool.Exec(ctx, `INSERT INTO public.recovery_portable_journal (
    recovery_portable_journal_id, operation_id, record_kind, envelope_schema_id, encryption_mode,
    key_fingerprint_sha256, payload_sha256, sealed_payload, created_at
) VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9)`, envelope.RecordID, op, kind, envelope.SchemaID, envelope.EncryptionMode,
		envelope.KeyFingerprintSHA256, envelope.PayloadSHA256, envelope.SealedPayload, createdAt); err != nil {
		t.Fatalf("store portable %s record: %v", kind, err)
	}
}

// resealPortableIntent returns the sealed intent with its transfer digest
// replaced, sealed again under the recovery key so it still authenticates.
// The associated data repeats the portable journal's binding of schema,
// operation and record kind.
func resealPortableIntent(t *testing.T, operation string, envelope recovery.OperatorRecoveryJournalEnvelope, transferSHA256 string) recovery.OperatorRecoveryJournalEnvelope {
	t.Helper()
	key, err := recovery.ParseRecoveryEncryptionKey(operatorRecoveryMasterKey)
	if err != nil {
		t.Fatal(err)
	}
	aad := "cartulary.portable_restore_intent.v1:" + operation + ":intent"
	body, err := recovery.DecryptOperatorRecoveryJournalPayload(key, aad, envelope)
	if err != nil {
		t.Fatal(err)
	}
	var intent map[string]any
	if err := json.Unmarshal(body, &intent); err != nil {
		t.Fatal(err)
	}
	if _, ok := intent["transfer_sha256"]; !ok {
		t.Fatal("portable intent has no transfer digest")
	}
	intent["transfer_sha256"] = transferSHA256
	changed, err := canonicaljson.Marshal(intent)
	if err != nil {
		t.Fatal(err)
	}
	resealed, err := recovery.EncryptOperatorRecoveryJournalPayload(key, uuid.NewString(), aad, changed)
	if err != nil {
		t.Fatal(err)
	}
	return resealed
}
