package revisions_test

import (
	"context"
	"errors"
	"math"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"

	authstoretest "github.com/JochiRaider/cartulary/internal/modules/auth/testsupport/storetest"
	"github.com/JochiRaider/cartulary/internal/modules/revisions"
	"github.com/JochiRaider/cartulary/internal/platform/authn"
	"github.com/JochiRaider/cartulary/internal/testutil/pgtest"
	"github.com/JochiRaider/cartulary/internal/testutil/storesupport"
)

type revisionAllocatorHarness struct {
	db         *pgxpool.Pool
	actor      authn.UserRecord
	incidentID uuid.UUID
	recordID   uuid.UUID
}

func TestRevisionsIncidentBundleNextIDsDoNotCollide(t *testing.T) {
	t.Run("last representable next value is preserved", func(t *testing.T) {
		h := newRevisionAllocatorHarness(t, "last-representable")
		tx, err := h.db.BeginTx(t.Context(), pgx.TxOptions{})
		if err != nil {
			t.Fatal(err)
		}
		defer func() { _ = tx.Rollback(context.Background()) }()
		originalNext, err := revisions.BeginIncidentBundleImportedRevisionSequenceTx(t.Context(), tx)
		if err != nil {
			t.Fatal(err)
		}
		insertImportedRevisionTx(t, tx, h, math.MaxInt64-1)
		if err := revisions.FinishIncidentBundleImportedRevisionSequenceTx(t.Context(), tx, originalNext); err != nil {
			t.Fatal(err)
		}
		if err := tx.Commit(t.Context()); err != nil {
			t.Fatal(err)
		}
		if got := readRevisionSequenceNext(t, h.db); got != math.MaxInt64 {
			t.Fatalf("last repaired next=%d want=%d", got, int64(math.MaxInt64))
		}
		if got := consumeRevisionSequenceNext(t, h.db); got != math.MaxInt64 {
			t.Fatalf("last allocated ID=%d want=%d", got, int64(math.MaxInt64))
		}
	})
	t.Run("exhausted import rolls back rows and sequence", func(t *testing.T) {
		h := newRevisionAllocatorHarness(t, "exhausted-import")
		originalNext := readRevisionSequenceNext(t, h.db)
		tx, err := h.db.BeginTx(t.Context(), pgx.TxOptions{})
		if err != nil {
			t.Fatal(err)
		}
		defer func() { _ = tx.Rollback(context.Background()) }()
		lockedNext, err := revisions.BeginIncidentBundleImportedRevisionSequenceTx(t.Context(), tx)
		if err != nil {
			t.Fatal(err)
		}
		if lockedNext != originalNext {
			t.Fatalf("locking changed next=%d want=%d", lockedNext, originalNext)
		}
		insertImportedRevisionTx(t, tx, h, math.MaxInt64)
		err = revisions.FinishIncidentBundleImportedRevisionSequenceTx(t.Context(), tx, lockedNext)
		var exhausted *pgconn.PgError
		if !errors.As(err, &exhausted) || exhausted.Code != "22003" || !errors.Is(err, revisions.ErrImportedRevisionSequenceInvariant) {
			t.Fatalf("exhausted repair error=%v; want the sequence invariant with its numeric range rejection", err)
		}
		if err := tx.Rollback(t.Context()); err != nil {
			t.Fatal(err)
		}
		for _, query := range []string{
			`SELECT count(*) FROM change_sets WHERE incident_id=$1`,
			`SELECT count(*) FROM record_revisions r JOIN records e USING(record_id) WHERE e.incident_id=$1`,
		} {
			var count int
			if err := h.db.QueryRow(t.Context(), query, h.incidentID).Scan(&count); err != nil || count != 0 {
				t.Fatalf("exhausted import retained %d rows: %v", count, err)
			}
		}
		if got := readRevisionSequenceNext(t, h.db); got != originalNext {
			t.Fatalf("exhausted repair changed next=%d want=%d", got, originalNext)
		}
		if got := consumeRevisionSequenceNext(t, h.db); got != originalNext {
			t.Fatalf("allocation after exhausted rollback=%d want=%d", got, originalNext)
		}
	})
	t.Run("imported maximum advances the allocator", func(t *testing.T) {
		harness := newRevisionAllocatorHarness(t, "imported-maximum")
		originalNext := readRevisionSequenceNext(t, harness.db)
		importedID := originalNext + 1000

		tx, err := harness.db.BeginTx(context.Background(), pgx.TxOptions{})
		if err != nil {
			t.Fatalf("begin imported revision transaction: %v", err)
		}
		defer func() { _ = tx.Rollback(context.Background()) }()
		lockedNext, err := revisions.BeginIncidentBundleImportedRevisionSequenceTx(context.Background(), tx)
		if err != nil {
			t.Fatalf("lock imported revision sequence: %v", err)
		}
		if lockedNext != originalNext {
			t.Fatalf("locked original next = %d, want %d", lockedNext, originalNext)
		}
		insertImportedRevisionTx(t, tx, harness, importedID)
		if err := revisions.FinishIncidentBundleImportedRevisionSequenceTx(context.Background(), tx, lockedNext); err != nil {
			t.Fatalf("repair imported revision sequence: %v", err)
		}
		if err := tx.Commit(context.Background()); err != nil {
			t.Fatalf("commit imported revision transaction: %v", err)
		}

		if next := consumeRevisionSequenceNext(t, harness.db); next != importedID+1 {
			t.Fatalf("next revision id = %d, want %d", next, importedID+1)
		}
	})

	t.Run("pre-existing sequence gap is retained", func(t *testing.T) {
		harness := newRevisionAllocatorHarness(t, "preexisting-gap")
		for range 5 {
			consumeRevisionSequenceNext(t, harness.db)
		}
		originalNext := readRevisionSequenceNext(t, harness.db)

		tx, err := harness.db.BeginTx(context.Background(), pgx.TxOptions{})
		if err != nil {
			t.Fatalf("begin gap-preservation transaction: %v", err)
		}
		defer func() { _ = tx.Rollback(context.Background()) }()
		lockedNext, err := revisions.BeginIncidentBundleImportedRevisionSequenceTx(context.Background(), tx)
		if err != nil {
			t.Fatalf("lock gapped revision sequence: %v", err)
		}
		if err := revisions.FinishIncidentBundleImportedRevisionSequenceTx(context.Background(), tx, lockedNext); err != nil {
			t.Fatalf("finish gapped revision sequence: %v", err)
		}
		if err := tx.Commit(context.Background()); err != nil {
			t.Fatalf("commit gap-preservation transaction: %v", err)
		}

		if next := consumeRevisionSequenceNext(t, harness.db); next != originalNext {
			t.Fatalf("next revision id after empty import = %d, want retained %d", next, originalNext)
		}
	})
}

func TestRevisionsIncidentBundleSequenceRepairRollsBackOnLaterFailure(t *testing.T) {
	harness := newRevisionAllocatorHarness(t, "rollback")
	originalNext := readRevisionSequenceNext(t, harness.db)
	tx, err := harness.db.BeginTx(context.Background(), pgx.TxOptions{})
	if err != nil {
		t.Fatalf("begin rollback transaction: %v", err)
	}
	defer func() { _ = tx.Rollback(context.Background()) }()
	lockedNext, err := revisions.BeginIncidentBundleImportedRevisionSequenceTx(context.Background(), tx)
	if err != nil {
		t.Fatalf("lock revision sequence: %v", err)
	}
	insertImportedRevisionTx(t, tx, harness, originalNext+1000)
	if err := revisions.FinishIncidentBundleImportedRevisionSequenceTx(context.Background(), tx, lockedNext); err != nil {
		t.Fatalf("repair revision sequence before injected failure: %v", err)
	}
	if err := tx.Rollback(context.Background()); err != nil {
		t.Fatalf("roll back injected later failure: %v", err)
	}

	if next := readRevisionSequenceNext(t, harness.db); next != originalNext {
		t.Fatalf("rolled-back repair left next revision id %d, want %d", next, originalNext)
	}
}

func TestRevisionsIncidentBundleSequenceLockExcludesConcurrentWriter(t *testing.T) {
	harness := newRevisionAllocatorHarness(t, "concurrent-writer")
	tx, err := harness.db.BeginTx(context.Background(), pgx.TxOptions{})
	if err != nil {
		t.Fatalf("begin sequence lock transaction: %v", err)
	}
	defer func() { _ = tx.Rollback(context.Background()) }()
	originalNext, err := revisions.BeginIncidentBundleImportedRevisionSequenceTx(context.Background(), tx)
	if err != nil {
		t.Fatalf("acquire sequence restart lock: %v", err)
	}
	ctx, cancel := context.WithTimeout(t.Context(), 5*time.Second)
	defer cancel()
	writer, err := harness.db.Acquire(ctx)
	if err != nil {
		t.Fatalf("acquire concurrent writer connection: %v", err)
	}
	defer writer.Release()
	blockerPID := int32(tx.Conn().PgConn().PID())
	writerPID := int32(writer.Conn().PgConn().PID())

	finished := make(chan struct{})
	result := make(chan struct {
		value int64
		err   error
	}, 1)
	go func() {
		defer close(finished)
		var value int64
		err := writer.QueryRow(
			ctx,
			`SELECT nextval('public.record_revisions_revision_id_seq')`,
		).Scan(&value)
		result <- struct {
			value int64
			err   error
		}{value: value, err: err}
	}()
	defer func() {
		cancel()
		<-finished
	}()
	ticker := time.NewTicker(10 * time.Millisecond)
	defer ticker.Stop()
	for {
		var blocked bool
		if err := harness.db.QueryRow(ctx, `SELECT $1::integer = ANY(pg_blocking_pids($2::integer))`, blockerPID, writerPID).Scan(&blocked); err != nil {
			t.Fatalf("observe concurrent sequence lock: %v", err)
		}
		if blocked {
			break
		}
		select {
		case outcome := <-result:
			t.Fatalf("concurrent nextval completed before observed exclusion: value=%d err=%v", outcome.value, outcome.err)
		case <-ctx.Done():
			t.Fatalf("concurrent nextval never blocked on the import transaction: %v", ctx.Err())
		case <-ticker.C:
		}
	}
	if err := revisions.FinishIncidentBundleImportedRevisionSequenceTx(context.Background(), tx, originalNext); err != nil {
		t.Fatalf("finish no-op sequence repair: %v", err)
	}
	if err := tx.Commit(context.Background()); err != nil {
		t.Fatalf("commit sequence lock transaction: %v", err)
	}
	select {
	case outcome := <-result:
		if outcome.err != nil {
			t.Fatalf("concurrent nextval after lock release: %v", outcome.err)
		}
		if outcome.value != originalNext {
			t.Fatalf("concurrent nextval = %d, want %d", outcome.value, originalNext)
		}
	case <-ctx.Done():
		t.Fatal("concurrent nextval remained blocked after import commit")
	}
}

func TestRevisionsIncidentBundleSequenceFunctionsAreHardened(t *testing.T) {
	harness := newRevisionAllocatorHarness(t, "function-privileges")
	rows, err := harness.db.Query(context.Background(), `
SELECT procedure.proname,
       procedure.prosecdef,
       procedure.proconfig,
       has_function_privilege('public', procedure.oid, 'EXECUTE'),
       has_function_privilege(current_user, procedure.oid, 'EXECUTE')
  FROM pg_catalog.pg_proc AS procedure
  JOIN pg_catalog.pg_namespace AS namespace
    ON namespace.oid = procedure.pronamespace
 WHERE namespace.nspname = 'public'
   AND procedure.proname IN (
       'revisions_incident_bundle_sequence_begin_v1',
       'revisions_incident_bundle_sequence_finish_v1'
   )
 ORDER BY procedure.proname
`)
	if err != nil {
		t.Fatalf("query sequence function privileges: %v", err)
	}
	defer rows.Close()
	count := 0
	for rows.Next() {
		var name string
		var securityDefiner bool
		var settings []string
		var publicExecute bool
		var applicationExecute bool
		if err := rows.Scan(&name, &securityDefiner, &settings, &publicExecute, &applicationExecute); err != nil {
			t.Fatalf("scan sequence function privilege: %v", err)
		}
		count++
		if !securityDefiner || publicExecute || !applicationExecute {
			t.Fatalf("function %s privilege posture: security_definer=%t public_execute=%t application_execute=%t", name, securityDefiner, publicExecute, applicationExecute)
		}
		if len(settings) != 1 || settings[0] != "search_path=pg_catalog, public" {
			t.Fatalf("function %s search_path = %#v", name, settings)
		}
	}
	if err := rows.Err(); err != nil {
		t.Fatalf("iterate sequence function privileges: %v", err)
	}
	if count != 2 {
		t.Fatalf("hardened sequence function count = %d, want 2", count)
	}
}

func newRevisionAllocatorHarness(t testing.TB, suffix string) revisionAllocatorHarness {
	t.Helper()
	postgresHarness := pgtest.Start(t)
	testDatabase := postgresHarness.PrepareIsolatedDatabaseT(t, "revisions-allocator-"+suffix)
	db, err := pgxpool.New(context.Background(), testDatabase.DSN)
	if err != nil {
		t.Fatalf("open allocator database: %v", err)
	}
	t.Cleanup(db.Close)
	actor := authstoretest.SeedActor(t, db, authstoretest.ActorAttributes{Email: "revisions-allocator-" + uuid.NewString() + "@example.test", DisplayName: "Revisions Allocator"})
	incident := storesupport.CreateIncidentInStore(
		t,
		db,
		actor,
		"txn-revisions-allocator-"+uuid.NewString(),
		"IR-RA-"+uuid.NewString()[:8],
		"Revisions allocator "+suffix,
	)
	recordID := uuid.New()
	if _, err := db.Exec(context.Background(), `
INSERT INTO records (
    record_id, incident_id, record_type, created_by_user_id,
    updated_by_user_id, row_version
) VALUES ($1, $2, 'host', $3, $3, 1)
`, recordID, incident.ID, actor.ID); err != nil {
		t.Fatalf("seed allocator record: %v", err)
	}
	return revisionAllocatorHarness{
		db: db, actor: actor, incidentID: incident.ID, recordID: recordID,
	}
}

func insertImportedRevisionTx(
	t testing.TB,
	tx pgx.Tx,
	harness revisionAllocatorHarness,
	revisionID int64,
) {
	t.Helper()
	changeSetID := uuid.New()
	if _, err := tx.Exec(context.Background(), `
INSERT INTO change_sets (change_set_id, incident_id, actor_user_id, source)
VALUES ($1, $2, $3, 'incident_bundle.import.test')
`, changeSetID, harness.incidentID, harness.actor.ID); err != nil {
		t.Fatalf("seed imported change set: %v", err)
	}
	afterSnapshot := canonicalRowSnapshot(
		harness.recordID,
		harness.incidentID,
		harness.actor.ID,
		"host",
		"cartulary.revisions.snapshot.host.v1",
		1,
		map[string]any{"display_name": "allocator fixture"},
	)
	if _, err := tx.Exec(context.Background(), `
INSERT INTO record_revisions (
    revision_id, change_set_id, record_id, row_version, before_json, after_json
) VALUES ($1, $2, $3, 1, NULL, $4)
`, revisionID, changeSetID, harness.recordID, jsonOrNil(t, afterSnapshot)); err != nil {
		t.Fatalf("seed imported revision: %v", err)
	}
}

func readRevisionSequenceNext(t testing.TB, db *pgxpool.Pool) int64 {
	t.Helper()
	tx, err := db.BeginTx(context.Background(), pgx.TxOptions{})
	if err != nil {
		t.Fatalf("begin sequence observation transaction: %v", err)
	}
	next, err := revisions.BeginIncidentBundleImportedRevisionSequenceTx(context.Background(), tx)
	if rollbackErr := tx.Rollback(context.Background()); rollbackErr != nil {
		t.Fatalf("roll back sequence observation: %v", rollbackErr)
	}
	if err != nil {
		t.Fatalf("observe sequence next value: %v", err)
	}
	return next
}

func consumeRevisionSequenceNext(t testing.TB, db *pgxpool.Pool) int64 {
	t.Helper()
	var next int64
	if err := db.QueryRow(
		context.Background(),
		`SELECT nextval('public.record_revisions_revision_id_seq')`,
	).Scan(&next); err != nil {
		t.Fatalf("consume revision sequence value: %v", err)
	}
	return next
}
