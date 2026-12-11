package recoveryassembly

import (
	"context"
	"errors"
	"strconv"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/JochiRaider/cartulary/internal/modules/recovery"
	"github.com/JochiRaider/cartulary/internal/modules/recovery/application"
	"github.com/JochiRaider/cartulary/internal/platform/postgres"
	"github.com/JochiRaider/cartulary/internal/testutil/pgtest"
)

func TestTargetControlTransactionUsesOriginalLeaseSession_Integration(t *testing.T) {
	ctx := t.Context()
	target := pgtest.Start(t).PrepareIsolatedDatabaseT(t, "control-original-session")
	admin, err := pgxpool.New(ctx, target.DSN)
	if err != nil {
		t.Fatal(err)
	}
	defer admin.Close()
	dsn, err := target.DSNForPurpose(postgres.PurposeRecovery)
	if err != nil {
		t.Fatal(err)
	}
	pool, err := postgres.Setup(ctx, postgres.Settings{BindingKind: "managed_service", DSN: dsn, Purpose: postgres.PurposeRecovery, ExpectedRole: "cartulary_recovery"})
	if err != nil {
		t.Fatal(err)
	}
	defer pool.Close()

	t.Run("a reserved operation ID makes a competing admission wait and then refuses it", func(t *testing.T) {
		// A restore reserves its operation ID on its lock session before it
		// touches its target, and admits only after the target is restoring.
		// A run that holds no lock and uses the same ID in between must not
		// take it: it waits, and then meets the restore's admission.
		key, err := recovery.ParseRecoveryEncryptionKey(recoveryEvidenceTestKey)
		if err != nil {
			t.Fatal(err)
		}
		startedAt := time.Date(2026, 12, 10, 9, 0, 0, 0, time.UTC)
		session, err := OpenLockSession(ctx, pool)
		if err != nil {
			t.Fatal(err)
		}
		defer session.End()
		loadKey := func() (recovery.RecoveryEncryptionKey, error) { return key, nil }
		restore, err := NewRecoveryEvidenceRepository(session, loadKey)
		if err != nil {
			t.Fatal(err)
		}
		unlocked, err := NewRecoveryEvidenceRepository(pool, loadKey)
		if err != nil {
			t.Fatal(err)
		}
		reservedID := uuid.New()
		if err := session.HoldIdentity(ctx, reservedID); err != nil {
			t.Fatalf("reserve the operation ID: %v", err)
		}
		competing := make(chan error, 1)
		go func() {
			_, err := unlocked.AppendAdmission(ctx, application.RecoveryAdmissionRecord{OperationID: reservedID, Operation: application.OperationRestoreVerifyDue, StartedAt: startedAt}, application.AdmitUnused)
			competing <- err
		}()
		waiting := func() bool {
			var found bool
			if err := pool.QueryRow(ctx, `SELECT EXISTS(SELECT 1 FROM pg_locks WHERE locktype = 'advisory' AND NOT granted AND classid::bigint = $1 AND objid::bigint = $2 AND objsubid = 2)`,
				int64(recoveryIdentityLockClass), int64(recoveryIdentityLockKey(reservedID))).Scan(&found); err != nil {
				t.Fatal(err)
			}
			return found
		}
		for deadline := time.Now().Add(30 * time.Second); !waiting(); {
			select {
			case err := <-competing:
				t.Fatalf("competing admission did not wait for the reservation: %v", err)
			case <-time.After(10 * time.Millisecond):
			}
			if time.Now().After(deadline) {
				t.Fatal("competing admission never reached the reservation")
			}
		}
		// The restore's own admission runs on the reserving session and does
		// not wait. The reservation outlives that transaction.
		if prior, err := restore.AppendAdmission(ctx, application.RecoveryAdmissionRecord{OperationID: reservedID, Operation: application.OperationRestoreLatest, StartedAt: startedAt}, application.AdmitUncompleted); err != nil || prior.Exists() {
			t.Fatalf("admission under the restore's own reservation: %#v %v", prior, err)
		}
		if !waiting() {
			t.Fatal("the reservation ended with the admission transaction")
		}
		if err := session.ReleaseIdentity(ctx, reservedID); err != nil {
			t.Fatalf("release the reservation: %v", err)
		}
		select {
		case err := <-competing:
			if !errors.Is(err, application.ErrOperationIdentityMismatch) {
				t.Fatalf("competing admission after the restore's: %v", err)
			}
		case <-time.After(30 * time.Second):
			t.Fatal("competing admission still waits after the reservation ended")
		}
		var history string
		if err := pool.QueryRow(ctx, `SELECT COALESCE(string_agg(operation || ':' || result, ',' ORDER BY created_at), '') FROM operator_recovery_journal WHERE operation_id = $1`, reservedID).Scan(&history); err != nil || history != "restore_latest:started" {
			t.Fatalf("journal of the reserved operation ID: %q %v", history, err)
		}
	})

	lease, err := AcquireTargetServingAdmission(ctx, pool, 5*time.Second, 5*time.Second)
	if err != nil {
		t.Fatal(err)
	}
	defer func() {
		settle, cancel := context.WithTimeout(context.WithoutCancel(ctx), 5*time.Second)
		defer cancel()
		_ = lease.Release(settle)
	}()
	control := lease.(*targetServingAdmission)
	identity := control.admission.SessionIdentity()
	before, err := recovery.ReadTargetControl(ctx, admin)
	if err != nil {
		t.Fatal(err)
	}
	if err := control.WithControlTransaction(ctx, func(work context.Context, tx recovery.TargetControlTransaction) error {
		var session string
		if err := tx.QueryRow(work, `SELECT pg_backend_pid()::text`).Scan(&session); err != nil {
			return err
		}
		if session != identity {
			return errors.New("control transaction escaped original lease session")
		}
		// Cross a monitor interval while the original connection is occupied.
		if _, err := tx.Exec(work, `SELECT pg_sleep(0.6)`); err != nil {
			return err
		}
		_, err := tx.Exec(work, `UPDATE public.recovery_target_state SET revision=revision+1`)
		return err
	}); err != nil {
		t.Fatal(err)
	}
	after, err := recovery.ReadTargetControl(ctx, admin)
	if err != nil || after.Revision != before.Revision+1 {
		t.Fatalf("control commit: revision=%d error=%v", after.Revision, err)
	}
	if err := lease.AssertHeld(); err != nil {
		t.Fatalf("control transaction disrupted lease monitoring: %v", err)
	}
	abort := errors.New("abort control transaction")
	if err := control.WithControlTransaction(ctx, func(work context.Context, tx recovery.TargetControlTransaction) error {
		if _, err := tx.Exec(work, `UPDATE public.recovery_target_state SET revision=revision+1`); err != nil {
			return err
		}
		return abort
	}); !errors.Is(err, abort) {
		t.Fatalf("control rollback error: %v", err)
	}
	rolledBack, err := recovery.ReadTargetControl(ctx, admin)
	if err != nil || rolledBack.Revision != after.Revision {
		t.Fatalf("failed control transaction committed: %+v %v", rolledBack, err)
	}
	pid, err := strconv.ParseInt(identity, 10, 64)
	if err != nil {
		t.Fatal(err)
	}
	err = control.WithControlTransaction(ctx, func(work context.Context, tx recovery.TargetControlTransaction) error {
		if _, err := tx.Exec(work, `UPDATE public.recovery_target_state SET revision=revision+1`); err != nil {
			return err
		}
		var terminated bool
		if err := admin.QueryRow(ctx, `SELECT pg_terminate_backend($1,5000)`, pid).Scan(&terminated); err != nil {
			return err
		}
		if !terminated {
			return errors.New("original lease session was not terminated")
		}
		return nil
	})
	if !errors.Is(err, application.ErrTargetServingLeaseLost) {
		t.Fatalf("lost original session did not close control publication: %v", err)
	}
	lost, err := recovery.ReadTargetControl(ctx, admin)
	if err != nil || lost.Revision != after.Revision {
		t.Fatalf("lost-session control write committed: %+v %v", lost, err)
	}
	called := false
	if err := control.WithControlTransaction(ctx, func(context.Context, recovery.TargetControlTransaction) error { called = true; return nil }); err == nil || called {
		t.Fatal("stale control capability was reused")
	}
}
