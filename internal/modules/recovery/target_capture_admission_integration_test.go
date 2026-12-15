package recovery_test

import (
	"context"
	"errors"
	"io/fs"
	"path/filepath"
	"slices"
	"testing"
	"time"

	"github.com/google/uuid"

	"github.com/JochiRaider/cartulary/internal/app/recoveryassembly"
	"github.com/JochiRaider/cartulary/internal/modules/recovery"
	"github.com/JochiRaider/cartulary/internal/platform/postgres"
	"github.com/JochiRaider/cartulary/internal/platform/sqlshape"
	"github.com/JochiRaider/cartulary/internal/testutil/pgtest"
)

func TestCaptureTargetAdmissionUsesSnapshotAndRejectsBeforeArtifacts_Integration(t *testing.T) {
	ctx := t.Context()
	fixture := newCapturedBackupContractFixture(t, ctx, pgtest.Start(t), "capture-control", uuid.New())
	controlDB, err := pgtest.OpenPurposeDatabase(ctx, fixture.source.DSN, postgres.PurposeRecovery)
	if err != nil {
		t.Fatal(err)
	}
	defer controlDB.Close()
	repository := recoveryassembly.NewSnapshotRepository(fixture.sourcePool)
	t.Run("capture holds the capture fence against removal", func(t *testing.T) {
		// A removal of a store-held member takes the fence without waiting:
		// it fails from before the snapshot until stored members are copied.
		requireRemoval := func(want bool) {
			t.Helper()
			fence, acquired, err := recovery.TryRemovalFence(ctx, fixture.sourcePool)
			if err != nil || acquired != want {
				t.Fatalf("removal fence acquired %v (%v), want %v", acquired, err, want)
			}
			if acquired {
				if err := fence.Close(); err != nil {
					t.Fatal(err)
				}
			}
		}
		if err := repository.WithinCapture(ctx, func(recovery.Snapshot, recovery.TargetControl) error {
			requireRemoval(false)
			return nil
		}, func() error {
			requireRemoval(false)
			return nil
		}); err != nil {
			t.Fatal(err)
		}
		requireRemoval(true)
		// A capture waits for a removal that holds the fence, and starts its
		// snapshot once the removal releases it.
		removal, acquired, err := recovery.TryRemovalFence(ctx, fixture.sourcePool)
		if err != nil || !acquired {
			t.Fatalf("removal fence acquired %v: %v", acquired, err)
		}
		waiting, cancel := context.WithTimeout(ctx, 200*time.Millisecond)
		defer cancel()
		read := false
		err = repository.WithinCapture(waiting, func(recovery.Snapshot, recovery.TargetControl) error { read = true; return nil }, func() error { return nil })
		if !errors.Is(err, context.DeadlineExceeded) || read {
			t.Fatalf("capture during a removal read %v: %v, want it to wait", read, err)
		}
		if err := removal.Close(); err != nil {
			t.Fatal(err)
		}
		if err := repository.WithinCapture(ctx, func(recovery.Snapshot, recovery.TargetControl) error { read = true; return nil }, func() error { return nil }); err != nil || !read {
			t.Fatalf("capture after the removal read %v: %v", read, err)
		}
	})
	err = repository.WithinCapture(ctx, func(snapshot recovery.Snapshot, control recovery.TargetControl) error {
		if control.State != recovery.TargetInitialized {
			return errors.New("unexpected initial control state")
		}
		if _, err := controlDB.ExecContext(ctx, `UPDATE public.recovery_target_state SET state='unproven',revision=revision+1`); err != nil {
			return err
		}
		rows, err := snapshot.QueryRows(ctx, sqlshape.Literal(`SELECT state FROM public.recovery_target_state WHERE singleton`))
		if err != nil {
			return err
		}
		defer rows.Close()
		if !rows.Next() {
			return errors.New("snapshot lost its control record")
		}
		var phase string
		if err := rows.Scan(&phase); err != nil {
			return err
		}
		if phase != string(control.State) {
			return errors.New("control and inventory reads used different snapshots")
		}
		return rows.Err()
	}, func() error { return nil })
	if err != nil {
		t.Fatal(err)
	}
	var current string
	if err := controlDB.QueryRowContext(ctx, `SELECT state FROM public.recovery_target_state WHERE singleton`).Scan(&current); err != nil || current != "unproven" {
		t.Fatalf("independent control transition did not commit: %q %v", current, err)
	}
	paths := func() []string {
		t.Helper()
		var entries []string
		if err := filepath.WalkDir(fixture.backupRoot, func(path string, _ fs.DirEntry, err error) error {
			if err != nil {
				return err
			}
			entries = append(entries, path)
			return nil
		}); err != nil {
			t.Fatal(err)
		}
		return entries
	}
	before := paths()
	_, err = fixture.Capture.Capture(ctx, recovery.CaptureParams{
		BackupSetID: uuid.New(), ConsistencyPointAt: fixture.AsOf, CreatedAt: fixture.AsOf,
		RetainedUntil: fixture.AsOf.Add(31 * 24 * time.Hour),
	})
	if !errors.Is(err, recovery.ErrTargetIncomplete) {
		t.Fatalf("unproven capture was not rejected: %v", err)
	}
	if !slices.Equal(before, paths()) {
		t.Fatal("rejected capture created backup artifacts")
	}
}
