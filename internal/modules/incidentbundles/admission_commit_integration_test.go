package incidentbundles_test

import (
	"testing"

	"github.com/JochiRaider/cartulary/internal/modules/incidentbundles"
	"github.com/JochiRaider/cartulary/internal/platform/jobs"
	"github.com/JochiRaider/cartulary/internal/testutil/appsupport"
)

// testLostAdmissionCommit proves how an import admission resolves a COMMIT
// whose response was lost. It reads the idempotency receipt under the same
// admission lock: its own job's receipt means the admission committed, and the
// route keeps the upload; no receipt means it did not, and the route removes
// the upload; another admission's receipt replays that admission's job, or
// conflicts with a different request, and the route removes this upload; a
// receipt it cannot read leaves the admission indeterminate, and the route
// keeps the upload for the startup sweep.
func testLostAdmissionCommit(t *testing.T, runtime *appsupport.Runtime) {
	f := newReconciliationFixture(t, runtime)
	request := func(digest string) []byte { return []byte(`{"file_sha256":"` + digest + `"}`) }
	count := func(t *testing.T, query string, arg any) int {
		t.Helper()
		var n int
		if err := f.pool.QueryRow(t.Context(), query, arg).Scan(&n); err != nil {
			t.Fatal(err)
		}
		return n
	}
	receipts := func(t *testing.T, clientTxnID string) int {
		return count(t, `SELECT count(*) FROM route_idempotency WHERE route_key = 'incident_bundles.import' AND client_txn_id = $1`, clientTxnID)
	}
	named := func(t *testing.T, staged incidentbundles.StagedBundle) int {
		return count(t, `SELECT count(*) FROM incident_bundle_job_payloads WHERE bundle_staging_ref = $1`, staged.String())
	}

	t.Run("the commit applied: the admission's own job", func(t *testing.T) {
		staged := f.stage(t, "applied")
		got := incidentbundles.AdmitImportWithLostCommitForTest(t, f.pool, f.transactions, f.actor, "txn-lost-applied", request("applied"), staged, incidentbundles.LostAdmissionCommit{Applied: true})
		if got.Err != nil || got.Replayed || got.Job.JobID == "" {
			t.Fatalf("admission = %+v, want its own job, not replayed", got)
		}
		if receipts(t, "txn-lost-applied") != 1 || named(t, staged) != 1 {
			t.Fatal("the applied admission's receipt or payload is missing")
		}
	})
	t.Run("the commit never applied: the COMMIT's error", func(t *testing.T) {
		staged := f.stage(t, "absent")
		got := incidentbundles.AdmitImportWithLostCommitForTest(t, f.pool, f.transactions, f.actor, "txn-lost-absent", request("absent"), staged, incidentbundles.LostAdmissionCommit{})
		if got.Err == nil || got.Indeterminate || got.Conflict {
			t.Fatalf("admission = %+v, want the COMMIT's own error", got)
		}
		if receipts(t, "txn-lost-absent") != 0 || named(t, staged) != 0 {
			t.Fatal("an admission that never committed left a receipt or payload")
		}
	})
	t.Run("the same request committed first: its job, replayed", func(t *testing.T) {
		staged, first := f.stage(t, "raced"), f.stage(t, "raced first")
		var winner jobs.Resource
		got := incidentbundles.AdmitImportWithLostCommitForTest(t, f.pool, f.transactions, f.actor, "txn-lost-raced", request("raced"), staged, incidentbundles.LostAdmissionCommit{
			Between: func() {
				winner = incidentbundles.AdmitImportRequestForTest(t, f.pool, f.transactions, f.actor, "txn-lost-raced", request("raced"), first)
			},
		})
		if got.Err != nil || !got.Replayed || got.Job.JobID == "" || got.Job.JobID != winner.JobID {
			t.Fatalf("admission = %+v, want the first admission's job %s, replayed", got, winner.JobID)
		}
		if receipts(t, "txn-lost-raced") != 1 || named(t, staged) != 0 || named(t, first) != 1 {
			t.Fatal("a replayed admission's receipt or payloads are not the first admission's")
		}
	})
	t.Run("another request committed first: a conflict", func(t *testing.T) {
		staged, first := f.stage(t, "conflicted"), f.stage(t, "conflicted first")
		got := incidentbundles.AdmitImportWithLostCommitForTest(t, f.pool, f.transactions, f.actor, "txn-lost-conflict", request("conflicted"), staged, incidentbundles.LostAdmissionCommit{
			Between: func() {
				incidentbundles.AdmitImportRequestForTest(t, f.pool, f.transactions, f.actor, "txn-lost-conflict", request("another"), first)
			},
		})
		if !got.Conflict {
			t.Fatalf("admission = %+v, want a client transaction conflict", got)
		}
		if named(t, staged) != 0 {
			t.Fatal("a conflicting admission's upload is named")
		}
	})
	t.Run("the receipt cannot be read: indeterminate", func(t *testing.T) {
		staged := f.stage(t, "unresolvable")
		got := incidentbundles.AdmitImportWithLostCommitForTest(t, f.pool, f.transactions, f.actor, "txn-lost-unresolvable", request("unresolvable"), staged, incidentbundles.LostAdmissionCommit{Applied: true, Unresolvable: true})
		if !got.Indeterminate {
			t.Fatalf("admission = %+v, want an indeterminate admission", got)
		}
		if receipts(t, "txn-lost-unresolvable") != 1 || named(t, staged) != 1 {
			t.Fatal("the committed admission's receipt or payload is missing")
		}
	})
}
