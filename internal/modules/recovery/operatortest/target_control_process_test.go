package operatortest

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"os"
	"os/exec"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/JochiRaider/cartulary/internal/app/recoveryassembly"
	"github.com/JochiRaider/cartulary/internal/modules/recovery"
	"github.com/JochiRaider/cartulary/internal/modules/recovery/application"
	"github.com/JochiRaider/cartulary/internal/platform/postgres"
	"github.com/JochiRaider/cartulary/internal/testutil/checkout"
	"github.com/JochiRaider/cartulary/internal/testutil/pgtest"
)

func TestRecoveryRestoreInterruptionAndCompletionReplay_Process(t *testing.T) {
	ctx := t.Context()
	harness := pgtest.Start(t)
	source := harness.PrepareIsolatedDatabaseT(t, "control-process-source")
	sourceConfig := operatorExplicitConfig(t, source.DSN, postgres.PurposeRecovery)
	seedOperatorUser(t, source.DSN, "control-process@example.test", true, true)
	sourcePool := mustOpenOperatorPool(t, source.DSN)
	storage := newOperatorEncryptedBackupStorage(t, sourceConfig.backupRoot)
	backupID := uuid.New()
	seedOperatorRecoveryBackupSet(t, ctx, sourcePool, sourceConfig, storage, backupID, time.Now().UTC().Add(-time.Minute), "control-process")
	bin := injectedOperatorBinary(t)

	for _, scenario := range []string{"interrupted_admission", "terminal_before_control"} {
		t.Run(scenario, func(t *testing.T) {
			ctx := t.Context()
			target := harness.PrepareIsolatedDatabaseT(t, scenario)
			targetConfig := operatorExplicitConfig(t, target.DSN, postgres.PurposeRecovery)
			targetPool := mustOpenOperatorPool(t, target.DSN)
			operationID := uuid.New()
			args := []string{"restore", "latest", "--source-config-file", sourceConfig.path, "--target-config-file", targetConfig.path, "--confirm-backup-set-id", backupID.String(), "--operation-id", operationID.String()}

			if scenario == "interrupted_admission" {
				// Block the real source admission journal after the independently
				// committed target transition. No production fault hook is installed.
				blocker, err := sourcePool.Acquire(ctx)
				if err != nil {
					t.Fatal(err)
				}
				defer blocker.Release()
				if _, err := blocker.Exec(ctx, `SELECT pg_advisory_lock(784193)`); err != nil {
					t.Fatal(err)
				}
				defer func() {
					settle, cancel := context.WithTimeout(context.Background(), 5*time.Second)
					defer cancel()
					if _, err := blocker.Exec(settle, `SELECT pg_advisory_unlock(784193)`); err != nil {
						t.Error(err)
					}
					if _, err := sourcePool.Exec(settle, `DROP TRIGGER block_control_admission ON operator_recovery_journal; DROP FUNCTION block_control_admission()`); err != nil {
						t.Error(err)
					}
				}()
				if _, err := sourcePool.Exec(ctx, `CREATE FUNCTION block_control_admission() RETURNS trigger LANGUAGE plpgsql AS $$ BEGIN IF NEW.operation='restore_latest' AND NEW.result='started' THEN PERFORM pg_advisory_xact_lock(784193); END IF; RETURN NEW; END $$;
CREATE TRIGGER block_control_admission BEFORE INSERT ON operator_recovery_journal FOR EACH ROW EXECUTE FUNCTION block_control_admission()`); err != nil {
					t.Fatal(err)
				}
				commandCtx, cancel := context.WithTimeout(ctx, operatorProcessBound(t))
				defer cancel()
				cmd := exec.CommandContext(commandCtx, bin, args...)
				cmd.Dir, cmd.Env = checkout.Root(t), append(os.Environ(), envPairs(operatorRecoveryEnv())...)
				var stdout, stderr bytes.Buffer
				cmd.Stdout, cmd.Stderr = &stdout, &stderr
				if err := cmd.Start(); err != nil {
					t.Fatal(err)
				}
				waited := false
				defer func() {
					if !waited {
						_ = cmd.Process.Kill()
						_ = cmd.Wait()
					}
				}()
				deadline := time.NewTimer(operatorProcessBound(t))
				defer deadline.Stop()
				tick := time.NewTicker(25 * time.Millisecond)
				defer tick.Stop()
				for {
					control, err := recovery.ReadTargetControl(ctx, targetPool)
					if err != nil {
						t.Fatal(err)
					}
					if control.State == recovery.TargetRestoring {
						break
					}
					select {
					case <-tick.C:
					case <-deadline.C:
						t.Fatal("operator did not durably admit target")
					case <-commandCtx.Done():
						t.Fatal(commandCtx.Err())
					}
				}
				// The process must be blocked on the trigger's lock, so the kill
				// interrupts the fenced journal admission itself.
				var holder int32
				if err := blocker.QueryRow(ctx, `SELECT pg_backend_pid()`).Scan(&holder); err != nil {
					t.Fatal(err)
				}
				for {
					var waiting bool
					if err := sourcePool.QueryRow(ctx, `SELECT EXISTS(SELECT 1 FROM pg_locks l WHERE l.locktype = 'advisory' AND l.objid = 784193 AND NOT l.granted AND $1::integer = ANY(pg_blocking_pids(l.pid)))`, holder).Scan(&waiting); err != nil {
						t.Fatal(err)
					}
					if waiting {
						break
					}
					select {
					case <-tick.C:
					case <-deadline.C:
						t.Fatal("operator did not block on the fenced journal admission")
					case <-commandCtx.Done():
						t.Fatal(commandCtx.Err())
					}
				}
				if err := cmd.Process.Kill(); err != nil {
					t.Fatal(err)
				}
				if err := cmd.Wait(); err == nil {
					t.Fatal("killed operator unexpectedly succeeded")
				}
				waited = true
				control, err := recovery.ReadTargetControl(ctx, targetPool)
				if err != nil || control.State != recovery.TargetRestoring || control.CompletionEvidenceSHA256 != nil {
					t.Fatal("interruption lost quarantine", control, err)
				}
				var users int
				if err := targetPool.QueryRow(ctx, `SELECT count(*) FROM users`).Scan(&users); err != nil || users != 0 {
					t.Fatal("interrupted admission mutated payload", users, err)
				}
				// The killed operator's admission is still in flight on the server.
				// Its session is inside that statement and still holds the
				// operation lock, so no other operation starts beside it.
				out, diagnostic, status := runOperatorBinary(t, bin, operatorRecoveryEnv(), args...)
				requireOperatorRecoveryFailure(t, out, diagnostic, status, "restore_latest", 3, "recovery_operation_in_progress", "operation_lock_unavailable")
				// Once the statement can finish, the server finds its client gone,
				// rolls the admission back and ends the session. The lock ends
				// with the session, and nothing was journaled.
				if _, err := blocker.Exec(ctx, `SELECT pg_advisory_unlock(784193)`); err != nil {
					t.Fatal(err)
				}
				for {
					var held bool
					if err := sourcePool.QueryRow(ctx, `SELECT EXISTS(SELECT 1 FROM pg_locks WHERE locktype = 'advisory' AND classid = 0 AND objid = 401010 AND objsubid = 1)`).Scan(&held); err != nil {
						t.Fatal(err)
					}
					if !held {
						break
					}
					select {
					case <-tick.C:
					case <-deadline.C:
						t.Fatal("the killed operator's session kept the operation lock")
					}
				}
				var journaled int
				if err := sourcePool.QueryRow(ctx, `SELECT count(*) FROM operator_recovery_journal WHERE operation_id = $1`, operationID).Scan(&journaled); err != nil || journaled != 0 {
					t.Fatal("interrupted admission was journaled", journaled, err)
				}
				out, diagnostic, status = runOperatorBinary(t, bin, operatorRecoveryEnv(), args...)
				requireOperatorRecoveryFailure(t, out, diagnostic, status, "restore_latest", 3, "unsafe_restore_target", "target_database_not_fresh")
				after, err := recovery.ReadTargetControl(ctx, targetPool)
				if err != nil || after.State != recovery.TargetRestoring || after.Revision != control.Revision {
					t.Fatal("retry changed an unproven operation", after, err)
				}
				return
			}

			if _, err := targetPool.Exec(ctx, `CREATE FUNCTION reject_control_completion() RETURNS trigger LANGUAGE plpgsql AS $$ BEGIN IF NEW.state='complete' THEN RAISE EXCEPTION 'injected completion interruption'; END IF; RETURN NEW; END $$;
CREATE TRIGGER reject_control_completion BEFORE UPDATE ON recovery_target_state FOR EACH ROW EXECUTE FUNCTION reject_control_completion()`); err != nil {
				t.Fatal(err)
			}
			out, diagnostic, status := runOperatorBinary(t, bin, operatorRecoveryEnv(), args...)
			requireOperatorRecoveryFailure(t, out, diagnostic, status, "restore_latest", 4, "restore_failed", "journal_write_failed")
			failed := decodeOperatorRecoveryResult(t, out)
			before, err := recovery.ReadTargetControl(ctx, targetPool)
			if err != nil || before.State != recovery.TargetRestoring || before.CompletionEvidenceSHA256 != nil {
				t.Fatal("failed completion opened target", before, err)
			}
			if _, err := targetPool.Exec(ctx, `DROP TRIGGER reject_control_completion ON recovery_target_state; DROP FUNCTION reject_control_completion();
CREATE FUNCTION reject_payload_replay() RETURNS trigger LANGUAGE plpgsql AS $$ BEGIN RAISE EXCEPTION 'payload must not replay'; END $$;
CREATE TRIGGER reject_payload_replay BEFORE INSERT OR UPDATE OR DELETE ON users FOR EACH ROW EXECUTE FUNCTION reject_payload_replay()`); err != nil {
				t.Fatal(err)
			}
			out, diagnostic, status = runOperatorBinary(t, bin, operatorRecoveryEnv(), args...)
			if status != 0 {
				t.Fatalf("completion reconciliation failed: exit=%d stdout=%s stderr=%s", status, out, diagnostic)
			}
			reconciled := decodeOperatorRecoveryResult(t, out)
			requireOperatorRecoverySuccess(t, reconciled, "restore_latest", backupID.String())
			completed, err := recovery.ReadTargetControl(ctx, targetPool)
			if err != nil || completed.State != recovery.TargetComplete || completed.Revision != before.Revision+1 || completed.CompletionEvidenceSHA256 == nil {
				t.Fatal("terminal proof did not complete target", completed, err)
			}
			key, err := recovery.ParseRecoveryEncryptionKey(operatorRecoveryMasterKey)
			if err != nil {
				t.Fatal(err)
			}
			repository, err := recoveryassembly.NewRecoveryEvidenceRepository(sourcePool, func() (recovery.RecoveryEncryptionKey, error) { return key, nil })
			if err != nil {
				t.Fatal(err)
			}
			evidence, err := repository.FindEvidence(ctx, operationID, application.OperationRestoreLatest, nil)
			record := evidence.Completion
			if err != nil || record == nil {
				t.Fatal("missing authenticated terminal", err)
			}
			// The succeeded record holds the retry's outcome and not the first
			// answer's, which failed after the record committed.
			if !reconciled.StartedAt.Equal(record.StartedAt) || !reconciled.CompletedAt.Equal(record.CompletedAt) {
				t.Errorf("reconciled restore states %s..%s; want its record's %s..%s", reconciled.StartedAt, reconciled.CompletedAt, record.StartedAt, record.CompletedAt)
			}
			if !failed.StartedAt.Before(record.StartedAt) || !failed.CompletedAt.After(record.CompletedAt) {
				t.Errorf("failed completion states %s..%s; want its own times around the record's %s..%s", failed.StartedAt, failed.CompletedAt, record.StartedAt, record.CompletedAt)
			}
			canonical, err := application.EncodeRecoveryCompletion(*record)
			if err != nil {
				t.Fatal(err)
			}
			digest := sha256.Sum256(canonical)
			if *completed.CompletionEvidenceSHA256 != hex.EncodeToString(digest[:]) {
				t.Fatal("completion did not bind exact terminal plaintext")
			}
			out, diagnostic, status = runOperatorBinary(t, bin, operatorRecoveryEnv(), args...)
			if status != 0 {
				t.Fatalf("completed retry failed: exit=%d stdout=%s stderr=%s", status, out, diagnostic)
			}
			after, err := recovery.ReadTargetControl(ctx, targetPool)
			if err != nil || after.State != recovery.TargetComplete || after.Revision != completed.Revision {
				t.Fatal("exact retry changed completed control", after, err)
			}
		})
	}
	t.Run("progress names the phase that is running", func(t *testing.T) {
		target := harness.PrepareIsolatedDatabaseT(t, "blocked-payload-phase")
		targetConfig := operatorExplicitConfig(t, target.DSN, postgres.PurposeRecovery)
		requireProgressNamesRunningPhase(t, bin, mustOpenOperatorPool(t, target.DSN), "postgres_restore",
			"restore", "latest", "--source-config-file", sourceConfig.path, "--target-config-file", targetConfig.path,
			"--confirm-backup-set-id", backupID.String(), "--operation-id", uuid.NewString(), "--progress", "jsonl")
	})
}

// lockedBuffer collects a running process's output for a concurrent reader.
type lockedBuffer struct {
	mu   sync.Mutex
	data bytes.Buffer
}

func (buffer *lockedBuffer) Write(p []byte) (int, error) {
	buffer.mu.Lock()
	defer buffer.mu.Unlock()
	return buffer.data.Write(p)
}

func (buffer *lockedBuffer) String() string {
	buffer.mu.Lock()
	defer buffer.mu.Unlock()
	return buffer.data.String()
}

// requireProgressNamesRunningPhase holds a restore inside its PostgreSQL
// payload and requires the last progress line at that moment to name
// wantPhase. The hold is a trigger on the target's users table that waits on
// an advisory lock this test owns. The trigger fires always, because restore
// writes its payload with replication-role triggers only. No production fault
// hook is installed.
func requireProgressNamesRunningPhase(t *testing.T, bin string, targetPool *pgxpool.Pool, wantPhase string, args ...string) {
	t.Helper()
	ctx := t.Context()
	const holdKey = 784194
	blocker, err := targetPool.Acquire(ctx)
	if err != nil {
		t.Fatal(err)
	}
	defer blocker.Release()
	if _, err := blocker.Exec(ctx, `SELECT pg_advisory_lock($1)`, int64(holdKey)); err != nil {
		t.Fatal(err)
	}
	held := true
	release := func() {
		if !held {
			return
		}
		held = false
		settle, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		if _, err := blocker.Exec(settle, `SELECT pg_advisory_unlock($1)`, int64(holdKey)); err != nil {
			t.Error(err)
		}
	}
	defer release()
	if _, err := targetPool.Exec(ctx, `CREATE FUNCTION hold_restore_payload() RETURNS trigger LANGUAGE plpgsql AS $$ BEGIN PERFORM pg_advisory_xact_lock(784194); RETURN NEW; END $$;
CREATE TRIGGER hold_restore_payload BEFORE INSERT ON users FOR EACH ROW EXECUTE FUNCTION hold_restore_payload();
ALTER TABLE users ENABLE ALWAYS TRIGGER hold_restore_payload`); err != nil {
		t.Fatal(err)
	}
	commandCtx, cancel := context.WithTimeout(ctx, operatorProcessBound(t))
	defer cancel()
	cmd := exec.CommandContext(commandCtx, bin, args...)
	cmd.Dir, cmd.Env = checkout.Root(t), append(os.Environ(), envPairs(operatorRecoveryEnv())...)
	var stdout bytes.Buffer
	progress := &lockedBuffer{}
	cmd.Stdout, cmd.Stderr = &stdout, progress
	if err := cmd.Start(); err != nil {
		t.Fatal(err)
	}
	waited := false
	defer func() {
		if !waited {
			_ = cmd.Process.Kill()
			_ = cmd.Wait()
		}
	}()
	var holder int32
	if err := blocker.QueryRow(ctx, `SELECT pg_backend_pid()`).Scan(&holder); err != nil {
		t.Fatal(err)
	}
	tick := time.NewTicker(25 * time.Millisecond)
	defer tick.Stop()
	for {
		var waiting bool
		if err := targetPool.QueryRow(ctx, `SELECT EXISTS(SELECT 1 FROM pg_locks l WHERE l.locktype = 'advisory' AND l.objid = $2 AND NOT l.granted AND $1::integer = ANY(pg_blocking_pids(l.pid)))`, holder, int64(holdKey)).Scan(&waiting); err != nil {
			t.Fatal(err)
		}
		if waiting {
			break
		}
		select {
		case <-tick.C:
		case <-commandCtx.Done():
			t.Fatalf("operator never reached the held payload: %v stdout=%s stderr=%s", commandCtx.Err(), stdout.String(), progress.String())
		}
	}
	// The operator is inside the held insert, so every line it will write
	// before the hold ends is already written.
	lines := strings.Split(strings.TrimSpace(progress.String()), "\n")
	var last struct {
		Phase string `json:"phase"`
	}
	if err := json.Unmarshal([]byte(lines[len(lines)-1]), &last); err != nil {
		t.Fatalf("decode last progress line: %v stderr=%s", err, progress.String())
	}
	if last.Phase != wantPhase {
		t.Fatalf("last progress phase while the payload is held got %q want %q; stderr=%s", last.Phase, wantPhase, progress.String())
	}
	release()
	err = cmd.Wait()
	waited = true
	if err != nil {
		t.Fatalf("held restore did not finish: %v stdout=%s stderr=%s", err, stdout.String(), progress.String())
	}
	var final struct {
		Phase string `json:"phase"`
	}
	all := strings.Split(strings.TrimSpace(progress.String()), "\n")
	if err := json.Unmarshal([]byte(all[len(all)-1]), &final); err != nil || final.Phase != "finalize" {
		t.Fatalf("final progress line got %q err=%v; stderr=%s", final.Phase, err, progress.String())
	}
}
