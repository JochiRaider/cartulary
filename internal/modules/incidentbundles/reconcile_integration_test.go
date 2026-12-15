package incidentbundles_test

import (
	"context"
	"database/sql"
	"errors"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/JochiRaider/cartulary/internal/app/incidentportabilityassembly"
	"github.com/JochiRaider/cartulary/internal/modules/incidentbundles"
	"github.com/JochiRaider/cartulary/internal/modules/reference_data"
	"github.com/JochiRaider/cartulary/internal/platform/jobs"
	"github.com/JochiRaider/cartulary/internal/testutil/appsupport"
	"github.com/JochiRaider/cartulary/internal/testutil/collaborationsupport"
)

// reconciliationFixture holds bundle jobs and bytes with no server, so no
// runner claims a job and no serving sweep runs except the test's own.
type reconciliationFixture struct {
	pool                *pgxpool.Pool
	transactions        *jobs.TransactionService
	manager             *jobs.Manager
	storage             *incidentportabilityassembly.RootStorage
	temporary, exports  string
	actor, incidentID   uuid.UUID
	reconcile           incidentbundles.ReconciliationForTest
	unfinishedWriteName string
}

func newReconciliationFixture(t *testing.T, runtime *appsupport.Runtime) *reconciliationFixture {
	t.Helper()
	ctx := t.Context()
	database := runtime.PrepareIsolatedDatabase(t, "incident-bundle-reconciliation")
	pool, err := pgxpool.New(ctx, database.DSN)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(pool.Close)
	f := &reconciliationFixture{
		pool: pool, temporary: t.TempDir(), exports: t.TempDir(), actor: uuid.New(), incidentID: uuid.New(),
		unfinishedWriteName: ".cartulary-tmp-0123456789abcdef0123456789abcdef",
	}
	if _, err := pool.Exec(ctx, `INSERT INTO users(id,email,display_name,password_hash,mfa_required,is_active,is_deployment_admin) VALUES($1,$2,'Reconciliation fixture','hash',false,true,true)`, f.actor, f.actor.String()+"@example.test"); err != nil {
		t.Fatal(err)
	}
	if _, err := pool.Exec(ctx, `INSERT INTO incidents (id,incident_key,incident_key_canonical,title,status,created_by_user_id,updated_by_user_id) VALUES ($1,'RECONCILE','reconcile','Reconciliation','active',$2,$2)`, f.incidentID, f.actor); err != nil {
		t.Fatal(err)
	}
	definitions := appsupport.RecognizedJobDefinitions(t)
	catalog, err := jobs.NewCatalog(definitions)
	if err != nil {
		t.Fatal(err)
	}
	f.transactions = collaborationsupport.NewJobTransactionsWithTerminalEffects(catalog, reference_data.JobTerminalEffects{}, collaborationsupport.TestWorkerRuntimeContracts(definitions))
	f.manager, err = jobs.NewManager(jobs.ManagerOptions{Postgres: pool, Transactions: f.transactions, Catalog: catalog, Policy: jobs.ProductionRuntimePolicy(), Now: time.Now})
	if err != nil {
		t.Fatal(err)
	}
	f.storage, err = incidentportabilityassembly.NewRootStorage(f.temporary, f.exports)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(f.storage.Close)
	f.reconcile = incidentbundles.NewReconciliationForTest(pool, f.manager, f.storage)
	return f
}

func (f *reconciliationFixture) claim(t testing.TB, job jobs.Resource) jobs.Execution {
	t.Helper()
	execution, claimed, err := f.manager.Claim(t.Context(), uuid.MustParse(job.JobID))
	if err != nil || !claimed {
		t.Fatal("claim", claimed, err)
	}
	return execution
}

func (f *reconciliationFixture) fail(t testing.TB, execution jobs.Execution) {
	t.Helper()
	if _, err := f.manager.CompleteFailed(t.Context(), execution, incidentbundles.InternalFailureForTest()); err != nil {
		t.Fatal("end job", err)
	}
}

func (f *reconciliationFixture) stage(t testing.TB, body string) incidentbundles.StagedBundle {
	t.Helper()
	staged, err := f.storage.Stage(t.Context(), strings.NewReader(body), 1024)
	if err != nil {
		t.Fatal(err)
	}
	return staged
}

func (f *reconciliationFixture) publish(t testing.TB, bundleID uuid.UUID) incidentbundles.PublishedBundle {
	t.Helper()
	published, err := f.storage.Publish(t.Context(), bundleID, 1024, func(w io.Writer) error {
		_, err := io.WriteString(w, "archive "+bundleID.String())
		return err
	})
	if err != nil {
		t.Fatal(err)
	}
	return published
}

func (f *reconciliationFixture) stagedRef(t testing.TB, job jobs.Resource) *string {
	t.Helper()
	var ref sql.NullString
	if err := f.pool.QueryRow(t.Context(), `SELECT bundle_staging_ref FROM incident_bundle_job_payloads WHERE job_id=$1`, job.JobID).Scan(&ref); err != nil {
		t.Fatal(err)
	}
	if !ref.Valid {
		return nil
	}
	return &ref.String
}

func requireObjects(t testing.TB, root string, present map[string]bool) {
	t.Helper()
	for key, want := range present {
		_, err := os.Lstat(filepath.Join(root, filepath.FromSlash(key)))
		if got := err == nil; got != want || err != nil && !errors.Is(err, os.ErrNotExist) {
			t.Errorf("object %s present=%v, want %v (%v)", key, got, want, err)
		}
	}
	if t.Failed() {
		t.FailNow()
	}
}

func requireUnnamed(t testing.TB, root string, uploads []incidentbundles.StagedBundle, present bool) {
	t.Helper()
	objects := make(map[string]bool, len(uploads))
	for _, upload := range uploads {
		objects[upload.String()] = present
	}
	requireObjects(t, root, objects)
}

// TestStorageReconciliation_Integration proves the reconciler's two passes on
// an isolated database with no server: the in-flight pass over import inputs
// and the published pass over export archives.
func TestStorageReconciliation_Integration(t *testing.T) {
	runtime := appsupport.StartRuntime(t)
	t.Run("reconciliation reclaims the inputs of ended jobs", func(t *testing.T) { testInputReconciliation(t, runtime) })
	t.Run("reconciliation keeps only archives an export can reference", func(t *testing.T) { testArchiveReconciliation(t, runtime) })
}

// testInputReconciliation proves that reconciliation reclaims the input of
// every ended import, whether or not its handler ran, and keeps the input of
// a job that can still run. Uploads that no job names, and unfinished
// uploads, are removed only by the startup sweep.
func testInputReconciliation(t *testing.T, runtime *appsupport.Runtime) {
	f := newReconciliationFixture(t, runtime)
	ctx := t.Context()
	queuedInput := f.stage(t, "queued")
	queued := incidentbundles.AdmitImportForTest(t, f.pool, f.transactions, f.actor, "txn-reconcile-queued", queuedInput)
	runningInput := f.stage(t, "running")
	running := incidentbundles.AdmitImportForTest(t, f.pool, f.transactions, f.actor, "txn-reconcile-running", runningInput)
	runningExecution := f.claim(t, running)
	endedInput := f.stage(t, "ended")
	ended := incidentbundles.AdmitImportForTest(t, f.pool, f.transactions, f.actor, "txn-reconcile-ended", endedInput)
	f.fail(t, f.claim(t, ended))
	// More uploads than one reconciliation batch, so the startup sweep checks
	// a full batch and a partial one.
	unnamed := make([]incidentbundles.StagedBundle, 0, 101)
	for range 101 {
		unnamed = append(unnamed, f.stage(t, "admission never committed"))
	}
	unfinished := "incident-bundles/imports/" + f.unfinishedWriteName
	if err := os.WriteFile(filepath.Join(f.temporary, filepath.FromSlash(unfinished)), []byte("partial"), 0o600); err != nil {
		t.Fatal(err)
	}

	if err := f.reconcile.Serving(ctx); err != nil {
		t.Fatal("serving sweep", err)
	}
	requireObjects(t, f.temporary, map[string]bool{
		queuedInput.String(): true, runningInput.String(): true, endedInput.String(): false,
		unfinished: true,
	})
	requireUnnamed(t, f.temporary, unnamed, true)
	if ref := f.stagedRef(t, ended); ref != nil {
		t.Fatal("an ended job still names its reclaimed input", *ref)
	}
	for _, job := range []jobs.Resource{queued, running} {
		if f.stagedRef(t, job) == nil {
			t.Fatal("a job that can still run lost its input reference", job.JobID)
		}
	}

	if err := f.reconcile.Startup(ctx); err != nil {
		t.Fatal("startup sweep", err)
	}
	requireObjects(t, f.temporary, map[string]bool{
		queuedInput.String(): true, runningInput.String(): true, unfinished: false,
	})
	requireUnnamed(t, f.temporary, unnamed, false)

	t.Run("the serving loop reclaims a job that ends after startup", func(t *testing.T) {
		ticks := make(chan time.Time)
		loops := f.reconcile.Maintenance(t, ticks, func() { t.Error("reconciliation loop lost") })
		serving := make(chan struct{})
		close(serving)
		if err := loops.Start(ctx, serving); err != nil {
			t.Fatal(err)
		}
		defer func() {
			if err := loops.Close(context.Background()); err != nil {
				t.Error(err)
			}
		}()
		f.fail(t, runningExecution)
		// The loop takes the second tick only after the first sweep returns.
		ticks <- time.Now()
		ticks <- time.Now()
		requireObjects(t, f.temporary, map[string]bool{queuedInput.String(): true, runningInput.String(): false})
		if ref := f.stagedRef(t, running); ref != nil {
			t.Fatal("the serving loop left the ended job's reference", *ref)
		}
	})

	// An import that ended and then expired before any sweep reclaimed its
	// upload: Jobs no longer shows it, and one serving sweep removes the
	// upload and then the job's state (Core 01 REQ-01-685).
	t.Run("an expired import's upload goes, then its state", func(t *testing.T) {
		input := f.stage(t, "expired")
		expired := incidentbundles.AdmitImportForTest(t, f.pool, f.transactions, f.actor, "txn-reconcile-expired", input)
		f.fail(t, f.claim(t, expired))
		if _, err := f.pool.Exec(ctx, `UPDATE jobs SET retained_until = now() - interval '1 second' WHERE job_id = $1`, expired.JobID); err != nil {
			t.Fatal("expire job", err)
		}
		if err := f.reconcile.Serving(ctx); err != nil {
			t.Fatal("serving sweep", err)
		}
		requireObjects(t, f.temporary, map[string]bool{input.String(): false, queuedInput.String(): true})
		var payloads int
		if err := f.pool.QueryRow(ctx, `SELECT count(*) FROM incident_bundle_job_payloads WHERE job_id = $1`, expired.JobID).Scan(&payloads); err != nil || payloads != 0 {
			t.Fatalf("the expired import kept %d payload rows: %v", payloads, err)
		}
	})
}

// testArchiveReconciliation proves that an export attempt records its bundle
// before publishing, that an attempt which has lost its job records nothing,
// and that reconciliation keeps exactly the archives an export can still
// reference.
func testArchiveReconciliation(t *testing.T, runtime *appsupport.Runtime) {
	f := newReconciliationFixture(t, runtime)
	ctx := t.Context()
	attempt := incidentbundles.AdmitExportForTest(t, f.pool, f.transactions, f.actor, f.incidentID, "txn-reconcile-running-export")
	attemptExecution := f.claim(t, attempt)
	inFlight := uuid.New()
	if err := incidentbundles.RecordExportIntentForTest(ctx, f.pool, f.transactions, attemptExecution, inFlight); err != nil {
		t.Fatal("record intent", err)
	}
	inFlightArchive := f.publish(t, inFlight)
	// More orphans than one reconciliation batch.
	orphans := make([]incidentbundles.PublishedBundle, 0, 101)
	for range 101 {
		orphans = append(orphans, f.publish(t, uuid.New()))
	}
	orphanArchive := orphans[100]
	described := uuid.New()
	describedArchive := f.publish(t, described)
	describedJob := incidentbundles.AdmitExportForTest(t, f.pool, f.transactions, f.actor, f.incidentID, "txn-reconcile-described-export")
	incidentbundles.DescribeExportForTest(t, f.pool, uuid.MustParse(describedJob.JobID), f.incidentID, described, describedArchive)
	unfinished := "incident-bundles/" + f.unfinishedWriteName
	if err := os.WriteFile(filepath.Join(f.exports, filepath.FromSlash(unfinished)), []byte("partial"), 0o600); err != nil {
		t.Fatal(err)
	}

	if err := f.reconcile.Serving(ctx); err != nil {
		t.Fatal("serving sweep", err)
	}
	requireObjects(t, f.exports, map[string]bool{
		inFlightArchive.String(): true, orphanArchive.String(): false, describedArchive.String(): true, unfinished: true,
	})
	if entries, err := os.ReadDir(filepath.Join(f.exports, "incident-bundles")); err != nil || len(entries) != 3 {
		t.Fatalf("published namespace after the serving sweep holds %d entries, want the in-flight and described archives and one unfinished write: %v", len(entries), err)
	}

	// The attempt loses its job. It can no longer name another bundle, and its
	// archive is no longer referenced.
	f.fail(t, attemptExecution)
	if err := incidentbundles.RecordExportIntentForTest(ctx, f.pool, f.transactions, attemptExecution, uuid.New()); !errors.Is(err, jobs.ErrExecutionLost) {
		t.Fatal("an attempt that lost its job recorded a bundle, or failed for another reason", err)
	}
	var recorded uuid.UUID
	if err := f.pool.QueryRow(ctx, `SELECT bundle_id FROM incident_bundle_job_payloads WHERE job_id=$1`, attempt.JobID).Scan(&recorded); err != nil || recorded != inFlight {
		t.Fatal("the recorded bundle changed", recorded, err)
	}
	if err := f.reconcile.Serving(ctx); err != nil {
		t.Fatal("serving sweep", err)
	}
	if err := f.reconcile.Startup(ctx); err != nil {
		t.Fatal("startup sweep", err)
	}
	entries, err := os.ReadDir(filepath.Join(f.exports, "incident-bundles"))
	if err != nil {
		t.Fatal(err)
	}
	if len(entries) != 1 || "incident-bundles/"+entries[0].Name() != describedArchive.String() {
		t.Fatalf("published namespace after reconciliation = %v, want only %s", entries, describedArchive)
	}
	var descriptors int
	if err := f.pool.QueryRow(ctx, `SELECT count(*) FROM incident_bundle_exports WHERE bundle_id=$1`, described).Scan(&descriptors); err != nil || descriptors != 1 {
		t.Fatal("descriptor changed", descriptors, err)
	}

	// Retention (Core 01 REQ-01-685): once Jobs no longer shows an export's
	// job, the serving sweep deletes its descriptor and payload row and then
	// its archive. A job Jobs still shows keeps its state, and Jobs keeps
	// every job row.
	visible := incidentbundles.AdmitExportForTest(t, f.pool, f.transactions, f.actor, f.incidentID, "txn-reconcile-visible-export")
	f.fail(t, f.claim(t, describedJob))
	expiredJobs := []uuid.UUID{uuid.MustParse(describedJob.JobID), uuid.MustParse(attempt.JobID)}
	if _, err := f.pool.Exec(ctx, `UPDATE jobs SET retained_until = now() - interval '1 second' WHERE job_id = ANY($1::uuid[])`, expiredJobs); err != nil {
		t.Fatal("expire jobs", err)
	}
	if err := f.reconcile.Serving(ctx); err != nil {
		t.Fatal("serving sweep after expiry", err)
	}
	requireObjects(t, f.exports, map[string]bool{describedArchive.String(): false})
	var expiredDescriptors, expiredPayloads, visiblePayloads, jobRows int
	var runtimeDeletes bool
	if err := f.pool.QueryRow(ctx, `
SELECT (SELECT count(*) FROM incident_bundle_exports WHERE export_job_id = ANY($1::uuid[])),
       (SELECT count(*) FROM incident_bundle_job_payloads WHERE job_id = ANY($1::uuid[])),
       (SELECT count(*) FROM incident_bundle_job_payloads WHERE job_id = $2),
       (SELECT count(*) FROM jobs WHERE job_id = ANY($1::uuid[])),
       has_table_privilege('cartulary_runtime', 'public.incident_bundle_job_payloads', 'DELETE')
`, expiredJobs, visible.JobID).Scan(&expiredDescriptors, &expiredPayloads, &visiblePayloads, &jobRows, &runtimeDeletes); err != nil {
		t.Fatal(err)
	}
	if expiredDescriptors != 0 || expiredPayloads != 0 || visiblePayloads != 1 || jobRows != 2 || !runtimeDeletes {
		t.Fatalf("after expiry: descriptors %d, expired payloads %d, visible payloads %d, job rows %d, runtime payload delete %v; want 0, 0, 1, 2, true",
			expiredDescriptors, expiredPayloads, visiblePayloads, jobRows, runtimeDeletes)
	}
}
