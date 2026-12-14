package records

import (
	"context"
	"errors"
	"github.com/jackc/pgx/v5/pgconn"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	recordenvelope "github.com/JochiRaider/cartulary/internal/modules/records/enveloperead"
	"github.com/JochiRaider/cartulary/internal/testutil/pgtest"
)

func TestDestructiveLockContract_Integration(t *testing.T) {
	ctx := context.Background()
	testDB := pgtest.Start(t).PrepareIsolatedDatabaseT(t, "records-destructive-lock-contract")
	lockHolder, err := pgx.Connect(ctx, testDB.DSN)
	if err != nil {
		t.Fatalf("connect lock holder: %v", err)
	}
	t.Cleanup(func() { _ = lockHolder.Close(context.Background()) })
	contender, err := pgx.Connect(ctx, testDB.DSN)
	if err != nil {
		t.Fatalf("connect contender: %v", err)
	}
	t.Cleanup(func() { _ = contender.Close(context.Background()) })

	actorID, incidentID := seedEnvelopeOwnerContext(t, lockHolder, "destructive-lock")
	lowerRecordID := uuid.MustParse("10000000-0000-4000-8000-000000000001")
	higherRecordID := uuid.MustParse("f0000000-0000-4000-8000-000000000001")
	now := time.Date(2026, time.July, 29, 17, 0, 0, 0, time.UTC)
	for _, recordID := range []uuid.UUID{lowerRecordID, higherRecordID} {
		if _, err := lockHolder.Exec(ctx, `
INSERT INTO records (
    record_id, incident_id, record_type,
    created_by_user_id, created_at, updated_by_user_id, updated_at, row_version
) VALUES ($1, $2, 'timeline_event', $3, $4, $3, $4, 1)
`, recordID, incidentID, actorID, now); err != nil {
			t.Fatalf("seed destructive-lock envelope %s: %v", recordID, err)
		}
	}

	t.Run("shared non-waiting envelope port", func(t *testing.T) {
		exerciseSharedEnvelopeLock(t, lockHolder, contender, incidentID, lowerRecordID, actorID, now)
	})

	holderTx, err := lockHolder.Begin(ctx)
	if err != nil {
		t.Fatalf("begin lock holder transaction: %v", err)
	}
	defer func() { _ = holderTx.Rollback(ctx) }()
	if err := LockDestructiveOperationRecordsNowaitTx(ctx, holderTx, []uuid.UUID{
		higherRecordID,
		lowerRecordID,
	}); err != nil {
		t.Fatalf("lock ordered records: %v", err)
	}

	contenderTx, err := contender.Begin(ctx)
	if err != nil {
		t.Fatalf("begin contender transaction: %v", err)
	}
	defer func() { _ = contenderTx.Rollback(ctx) }()
	err = LockDestructiveOperationRecordsNowaitTx(ctx, contenderTx, []uuid.UUID{
		higherRecordID,
		lowerRecordID,
		lowerRecordID,
	})
	var lockedErr *DestructiveOperationRecordLockedError
	if !errors.As(err, &lockedErr) ||
		!errors.Is(err, ErrDestructiveOperationRecordLocked) ||
		lockedErr.RecordID != lowerRecordID {
		t.Fatalf("lock contention error = %#v, %v", lockedErr, err)
	}
	if err := contenderTx.Rollback(ctx); err != nil {
		t.Fatalf("roll back contender transaction: %v", err)
	}
	// The first unavailable record in key order decides the error, whether it
	// is held by another transaction or absent.
	absentBefore := uuid.MustParse("00000000-0000-4000-8000-000000000001")
	absentAfter := uuid.MustParse("ff000000-0000-4000-8000-000000000001")
	for name, order := range map[string]struct {
		recordIDs []uuid.UUID
		locked    bool
	}{
		"absent before held": {recordIDs: []uuid.UUID{lowerRecordID, absentBefore}},
		"held before absent": {recordIDs: []uuid.UUID{absentAfter, lowerRecordID}, locked: true},
	} {
		orderTx, err := contender.Begin(ctx)
		if err != nil {
			t.Fatalf("begin %s transaction: %v", name, err)
		}
		err = LockDestructiveOperationRecordsNowaitTx(ctx, orderTx, order.recordIDs)
		_ = orderTx.Rollback(ctx)
		if order.locked {
			if !errors.As(err, &lockedErr) || lockedErr.RecordID != lowerRecordID {
				t.Fatalf("%s: error = %v; want the held record %s", name, err, lowerRecordID)
			}
		} else if !errors.Is(err, recordenvelope.ErrEnvelopeNotFound) {
			t.Fatalf("%s: error = %v; want %v", name, err, recordenvelope.ErrEnvelopeNotFound)
		}
	}
	for _, recordID := range []uuid.UUID{lowerRecordID, higherRecordID} {
		probeTx, err := contender.Begin(ctx)
		if err != nil {
			t.Fatalf("begin key-share probe transaction: %v", err)
		}
		var probed uuid.UUID
		err = probeTx.QueryRow(ctx, `SELECT record_id FROM records WHERE record_id = $1 FOR KEY SHARE NOWAIT`, recordID).Scan(&probed)
		var pgErr *pgconn.PgError
		if !errors.As(err, &pgErr) || pgErr.Code != "55P03" {
			t.Fatalf("key-share probe on %s = %v; want SQLSTATE 55P03 against the holder's FOR UPDATE", recordID, err)
		}
		if err := probeTx.Rollback(ctx); err != nil {
			t.Fatalf("roll back key-share probe transaction: %v", err)
		}
	}

	checkTx, err := contender.Begin(ctx)
	if err != nil {
		t.Fatalf("begin missing-record transaction: %v", err)
	}
	if err := LockDestructiveOperationRecordsNowaitTx(ctx, checkTx, nil); err != nil {
		_ = checkTx.Rollback(ctx)
		t.Fatalf("empty destructive lock: %v", err)
	}
	if err := LockDestructiveOperationRecordsNowaitTx(ctx, checkTx, []uuid.UUID{uuid.New()}); !errors.Is(err, recordenvelope.ErrEnvelopeNotFound) {
		_ = checkTx.Rollback(ctx)
		t.Fatalf("missing destructive-lock envelope error = %v; want %v", err, recordenvelope.ErrEnvelopeNotFound)
	}
	_ = checkTx.Rollback(ctx)
}
