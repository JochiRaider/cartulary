package reference_data

import (
	"context"
	"errors"
	"fmt"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgconn"

	"github.com/JochiRaider/cartulary/internal/platform/postgres/dbport"
)

func testRemovedObjectCollection(t *testing.T, c *Coordinator, storage *coordinatorMemoryStorage, key, version string) {
	t.Helper()
	ctx := context.Background()
	var before int
	if err := c.pool.QueryRow(ctx, `SELECT count(*) FROM reference_pack_object_refs WHERE owner_kind='version' AND owner_id=$1`, versionObjectID(key, version)).Scan(&before); err != nil || before == 0 {
		t.Fatal("missing extraction fixture", before, err)
	}
	backup, err := AcquireBackupRetention(ctx, c.pool)
	if err != nil {
		t.Fatal(err)
	}
	// The backup guard must stop retirement itself, not just the final unlink.
	deadline, cancel := context.WithTimeout(ctx, 100*time.Millisecond)
	err = collectUnreferencedObjects(deadline, c.pool, storage)
	cancel()
	if !errors.Is(err, context.DeadlineExceeded) {
		t.Fatal("collection bypassed backup retention", err)
	}
	var after int
	if err := c.pool.QueryRow(ctx, `SELECT count(*) FROM reference_pack_object_refs WHERE owner_kind='version' AND owner_id=$1`, versionObjectID(key, version)).Scan(&after); err != nil || after != before {
		t.Fatal("backup-selected references retired", after, err)
	}
	if err := backup.Close(); err != nil {
		t.Fatal(err)
	}
	if err := backup.Close(); err != nil {
		t.Fatal("retention close not idempotent", err)
	}
	if err := collectUnreferencedObjects(ctx, c.pool, storage); err != nil {
		t.Fatal(err)
	}
	if err := c.pool.QueryRow(ctx, `SELECT count(*) FROM reference_pack_object_refs WHERE owner_kind='version' AND owner_id=$1`, versionObjectID(key, version)).Scan(&after); err != nil || after != 0 {
		t.Fatal("removed extraction retained", after, err)
	}
	var retained, deleted int
	if err := c.pool.QueryRow(ctx, `SELECT count(*) FROM reference_pack_objects WHERE NOT available`).Scan(&deleted); err != nil || deleted == 0 {
		t.Fatal("nothing collected", deleted, err)
	}
	if err := c.pool.QueryRow(ctx, `SELECT count(*) FROM reference_pack_envelopes e JOIN reference_pack_objects o ON o.storage_ref=e.container_ref WHERE e.pack_key=$1 AND e.pack_version=$2 AND o.available`, key, version).Scan(&retained); err != nil || retained == 0 {
		t.Fatal("historical containers lost", retained, err)
	}
	rows, err := c.pool.Query(ctx, `SELECT storage_ref,available FROM reference_pack_objects`)
	if err != nil {
		t.Fatal(err)
	}
	for rows.Next() {
		var ref string
		var available bool
		if err := rows.Scan(&ref, &available); err != nil {
			t.Fatal(err)
		}
		_, exists := storage.objects[ref]
		if exists != available {
			t.Fatal("physical collection differs from authoritative retirement", ref, exists, available)
		}
	}
	err = rows.Err()
	rows.Close()
	if err != nil {
		t.Fatal(err)
	}
	testRemovedGenerationCollection(t, c, storage, key, version)
	if err := RestoreHistoricalState(ctx, c.pool, storage, DefaultLimits(), testVerificationLifetime(t)); err != nil {
		t.Fatal("removed history failed full authentication", err)
	}
	var index *string
	if err := c.pool.QueryRow(ctx, `SELECT current_index_id::text FROM reference_pack_candidates WHERE pack_key=$1 AND pack_version=$2`, key, version).Scan(&index); err != nil || index != nil {
		t.Fatal("restore recreated removed index", index, err)
	}
	if err := collectUnreferencedObjects(ctx, c.pool, storage); err != nil {
		t.Fatal("repeat collection", err)
	}
}

// indexGenerations is the state of the derived index tables by RP-REQ-285
// class. A generation that a candidate names is current; another one is in
// preparation while its operation is nonterminal and collectable after.
type indexGenerations struct {
	current, preparing, collectable int
	// unservedRows counts the index rows and lookup keys of generations that
	// no candidate names.
	unservedRows int
	// served digests every row a consumer, readiness or retention can reach.
	served string
}

func readIndexGenerations(t *testing.T, db dbport.DB) indexGenerations {
	t.Helper()
	var s indexGenerations
	if err := db.QueryRow(context.Background(), `WITH g AS (
 SELECT g.index_id,g.complete,p.terminal_at IS NOT NULL AS terminal,
  EXISTS(SELECT 1 FROM reference_pack_candidates c WHERE c.current_index_id=g.index_id) AS current
 FROM reference_pack_index_generations g JOIN reference_pack_operations p USING(operation_id))
SELECT (SELECT count(*) FROM g WHERE current),
 (SELECT count(*) FROM g WHERE NOT current AND NOT terminal),
 (SELECT count(*) FROM g WHERE NOT current AND terminal),
 (SELECT count(*) FROM reference_pack_indexes i JOIN g USING(index_id) WHERE NOT g.current)
  +(SELECT count(*) FROM reference_pack_lookup_keys k JOIN g USING(index_id) WHERE NOT g.current),
 (SELECT md5(coalesce(string_agg(line,',' ORDER BY line),'')) FROM (
  SELECT 'g:'||index_id||':'||complete AS line FROM g WHERE current
  UNION ALL SELECT 'i:'||i.index_id||':'||i.entry_kind||':'||i.entry_id||':'||md5(i.canonical_item) FROM reference_pack_indexes i JOIN g USING(index_id) WHERE g.current
  UNION ALL SELECT 'k:'||k.index_id||':'||k.entry_kind||':'||k.entry_id||':'||k.lookup_kind||':'||md5(k.lookup_value)||':'||md5(k.sort_key) FROM reference_pack_lookup_keys k JOIN g USING(index_id) WHERE g.current) served)`).Scan(&s.current, &s.preparing, &s.collectable, &s.unservedRows, &s.served); err != nil {
		t.Fatal(err)
	}
	return s
}

// seedPartialGeneration writes what a preparation leaves when it stops
// midway: a generation of the Job's operation with rows and no completion.
func seedPartialGeneration(t *testing.T, db dbport.DB, jobID uuid.UUID, key, version string, rows int) {
	t.Helper()
	ctx, id := context.Background(), uuid.New()
	created, err := db.Exec(ctx, `INSERT INTO reference_pack_index_generations(index_id,operation_id,pack_key,pack_version,manifest_sha256,payload_sha256)
 SELECT $1,operation_id,$3,$4,repeat('a',64),repeat('b',64) FROM reference_pack_operations WHERE job_id=$2`, id, jobID, key, version)
	if err != nil || created.RowsAffected() != 1 {
		t.Fatal("partial generation", created, err)
	}
	for n := range rows {
		entry := fmt.Sprintf("partial-%d", n)
		if _, err := db.Exec(ctx, `INSERT INTO reference_pack_indexes(index_id,entry_kind,entry_id,canonical_item) VALUES($1,'entry',$2,'{}')`, id, entry); err != nil {
			t.Fatal(err)
		}
		if _, err := db.Exec(ctx, `INSERT INTO reference_pack_lookup_keys(index_id,entry_kind,entry_id,lookup_kind,lookup_value,sort_key) VALUES($1,'entry',$2,'id',$3,$3)`, id, entry, []byte(entry)); err != nil {
			t.Fatal(err)
		}
	}
}

// testRemovedGenerationCollection runs while the version is removed. The
// removal cleared the candidate's index, and a refresh had superseded the
// import's generation before that, so every generation of the version is
// collectable. A sweep before serving deletes none; the serving sweep deletes
// them all with their rows (RP-REQ-285, RP-AC-057).
func testRemovedGenerationCollection(t *testing.T, c *Coordinator, storage *coordinatorMemoryStorage, key, version string) {
	t.Helper()
	ctx := context.Background()
	// The lookup keys of an index row leave through the foreign key, so the
	// serving role deletes only generations and their index rows.
	for _, table := range []string{"reference_pack_index_generations", "reference_pack_indexes"} {
		var granted bool
		if err := c.pool.QueryRow(ctx, `SELECT has_table_privilege('cartulary_runtime',$1,'DELETE')`, "public."+table).Scan(&granted); err != nil || !granted {
			t.Fatal("the serving role cannot collect", table, err)
		}
	}
	var generations, named int
	if err := c.pool.QueryRow(ctx, `SELECT count(*),count(*) FILTER (WHERE EXISTS(SELECT 1 FROM reference_pack_candidates c WHERE c.current_index_id=g.index_id))
 FROM reference_pack_index_generations g WHERE g.pack_key=$1 AND g.pack_version=$2`, key, version).Scan(&generations, &named); err != nil || generations < 2 || named != 0 {
		t.Fatal("fixture lacks a superseded and a removed generation", generations, named, err)
	}
	before := readIndexGenerations(t, c.pool)
	if before.collectable < 2 || before.preparing != 0 || before.unservedRows == 0 {
		t.Fatal("removed version left nothing to collect", before)
	}
	collector, err := newObjectCollector(c.pool, storage, collectorScratchFunc(func(context.Context) error { return nil }), nil)
	if err != nil {
		t.Fatal(err)
	}
	if err := collector.sweep(ctx); err != nil {
		t.Fatal(err)
	}
	if got := readIndexGenerations(t, c.pool); got != before {
		t.Fatal("a sweep before serving deleted index generations", got, before)
	}
	if err := collector.servingSweep(ctx); err != nil {
		t.Fatal(err)
	}
	want := indexGenerations{current: before.current, served: before.served}
	if got := readIndexGenerations(t, c.pool); got != want {
		t.Fatal("serving sweep left collectable generations or changed served rows", got, want)
	}
}

// exhaustingDatabase spends the sweep budget after a number of statements.
type exhaustingDatabase struct {
	dbport.DB
	budget    collectionBudget
	remaining *int
}

func (d exhaustingDatabase) Exec(ctx context.Context, sql string, args ...any) (pgconn.CommandTag, error) {
	tag, err := d.DB.Exec(ctx, sql, args...)
	if *d.remaining--; *d.remaining == 0 {
		d.budget.spend()
	}
	return tag, err
}

// testGenerationCollectionBudget runs after the reimport published its own
// generation. The partial generation seeded while that operation was pending
// is collectable now; the published one is current. A sweep whose budget runs
// out after some batches succeeds with the rest left, and the next sweep
// finishes without touching the current generation.
func testGenerationCollectionBudget(t *testing.T, db dbport.DB) {
	t.Helper()
	before := readIndexGenerations(t, db)
	if before.current == 0 || before.collectable != 1 || before.preparing != 0 || before.unservedRows != 10 {
		t.Fatal("fixture lacks a current and a partial generation", before)
	}
	statements := 2
	budget := newCollectionBudget(context.Background())
	if err := collectIndexGenerationsInBatches(budget, exhaustingDatabase{DB: db, budget: budget, remaining: &statements}, 1); err != nil {
		t.Fatal("a spent budget failed the sweep", err)
	}
	// Each one-row batch took an index row and its lookup key.
	want := before
	want.unservedRows -= 4
	if got := readIndexGenerations(t, db); got != want {
		t.Fatal("budget stop", got, want)
	}
	if err := collectIndexGenerationsInBatches(context.Background(), db, 2); err != nil {
		t.Fatal(err)
	}
	want = indexGenerations{current: before.current, served: before.served}
	if got := readIndexGenerations(t, db); got != want {
		t.Fatal("continued sweep left collectable rows or changed served rows", got, want)
	}
}
