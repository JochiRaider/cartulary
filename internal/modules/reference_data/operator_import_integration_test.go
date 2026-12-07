package reference_data_test

import (
	"bytes"
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/JochiRaider/cartulary/internal/app/operator"
	"github.com/JochiRaider/cartulary/internal/modules/reference_data"
	"github.com/JochiRaider/cartulary/internal/testutil/appsupport"
	"github.com/JochiRaider/cartulary/internal/testutil/configtest"
)

func TestLocalOperatorImportUsesDeploymentWorker_Integration(t *testing.T) {
	runtime := appsupport.StartRuntime(t)
	barrier := &appsupport.ReferencePackVerificationBarrier{}
	harness := startReferencePackServerWithEnv(t, runtime, "reference-pack-operator-import", nil, barrier)
	cfg := harness.Server.Config
	env := harness.Database.Env()
	env["CARTULARY__ROOTS__DATABASE_STORAGE__PATH"] = cfg.Roots.DatabaseStorage.Path
	env["CARTULARY__ROOTS__OBJECT_STORAGE__PATH"] = cfg.Roots.ObjectStorage.Path
	env["CARTULARY__ROOTS__BACKUP_STORAGE__PATH"] = cfg.Roots.BackupStorage.Path
	env["CARTULARY__ROOTS__REFERENCE_PACK_STORAGE__PATH"] = cfg.Roots.ReferencePackStorage.Path
	env["CARTULARY__ROOTS__TEMPORARY_WORK__PATH"] = cfg.Roots.TemporaryWork.Path
	env["CARTULARY__ROOTS__EXPORT_OUTPUTS__PATH"] = cfg.Roots.ExportOutputs.Path
	env["CARTULARY__REFERENCE_PACKS__TRUST_BOOTSTRAP_PATH"] = cfg.ReferencePacks.TrustBootstrapPath
	env["CARTULARY__REFERENCE_PACKS__CLOCK_TRUSTED"] = "true"
	env["CARTULARY__BOOTSTRAP__FIRST_ADMIN_MANIFEST_PATH"] = cfg.Bootstrap.FirstAdminManifestPath
	for key, value := range configtest.EffectiveConfigEnv([]string{"config", "valid.toml"}, env) {
		t.Setenv(key, value)
	}
	incoming := filepath.Join(cfg.Roots.ReferencePackStorage.Path, "incoming")
	if err := os.MkdirAll(incoming, 0700); err != nil {
		t.Fatal(err)
	}
	// A terminal Job reports the same result under a supplied command bound
	// and under the default one.
	for _, tc := range []struct {
		name string
		args []string
		bad  bool
		exit int
	}{
		{"valid.zip", []string{"reference-pack", "import", "--timeout-seconds=120", "valid.zip"}, false, 0},
		{"rejected.zip", []string{"reference-pack", "import", "rejected.zip"}, true, 3},
	} {
		t.Run(tc.name, func(t *testing.T) {
			container := referencePackBundle(t, bundleOptions{PackKey: "type_registry.host", PackVersion: "1", BadSignature: tc.bad})
			if err := os.WriteFile(filepath.Join(incoming, tc.name), container, 0600); err != nil {
				t.Fatal(err)
			}
			ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
			defer cancel()
			var stdout, stderr bytes.Buffer
			exit := operator.RunOperatorCLIContext(ctx, tc.args, &stdout, &stderr)
			if exit != tc.exit || stderr.Len() != 0 {
				t.Fatalf("operator exit=%d stdout=%s stderr=%s", exit, stdout.String(), stderr.String())
			}
			var result struct {
				OperationID string  `json:"operation_id"`
				JobID       string  `json:"job_id"`
				Result      string  `json:"result"`
				SHA         string  `json:"container_sha256"`
				Code        *string `json:"error_code"`
			}
			if err := json.Unmarshal(stdout.Bytes(), &result); err != nil {
				t.Fatal(err)
			}
			if result.SHA != integrationDigest(container) || result.JobID == "" || result.OperationID == "" {
				t.Fatal("incomplete attribution", stdout.String())
			}
			if tc.bad {
				if result.Result != "failed" || result.Code == nil || *result.Code != "reference_pack_verification_failed" {
					t.Fatal("wrong rejection", stdout.String())
				}
			} else if result.Result != "succeeded" || result.Code != nil {
				t.Fatal("wrong success", stdout.String())
			}
			if queryCount(t, harness.DB, `SELECT count(*) FROM jobs j JOIN reference_pack_operations o ON o.job_id=j.job_id WHERE j.job_id=$1 AND j.submitted_by_user_id IS NULL AND o.operation_id=$2 AND o.actor_kind='local_operator' AND o.actor_user_id IS NULL AND o.terminal_at IS NOT NULL`, result.JobID, result.OperationID) != 1 {
				t.Fatal("operator job not attributed")
			}
			if queryCount(t, harness.DB, `SELECT count(*) FROM reference_pack_candidates c WHERE pack_key='type_registry.host' AND pack_version='1' AND health='verified_available' AND NOT EXISTS(SELECT 1 FROM reference_pack_current_set s JOIN reference_pack_set_members m USING(pack_set_id) WHERE m.pack_key=c.pack_key AND m.pack_version=c.pack_version)`) != 1 {
				t.Fatal("renewal rejection changed retained content or import activated")
			}
			if !tc.bad {
				requireReferencePackProof(t, harness.DB, result.JobID, reference_data.ImportJobKind, reference_data.FrozenImportProofOperation)
			}
		})
	}
	// The command stops observing when its caller cancels it or when its
	// deadline passes. It then reports the Job it admitted and leaves that Job
	// to the deployment's worker: the Job is neither cancelled nor replayed,
	// and it completes afterwards. The worker is held at its verification hook,
	// so the Job is running when the command stops.
	for _, tc := range []struct {
		name    string
		file    string
		version string
		args    []string
		bound   time.Duration
		code    string
		reason  string
		// jobs is the number of operator import Jobs once this case ends: one
		// for each invocation of this test so far, and none from a replay.
		jobs int
	}{
		{"caller cancellation keeps the admitted Job", "held.zip", "2", []string{"reference-pack", "import", "held.zip", "--timeout-seconds", "600"}, 0, "operation_cancelled", "caller_cancelled", 3},
		{"command deadline keeps the admitted Job", "deadline.zip", "3", []string{"reference-pack", "import", "--timeout-seconds=10", "deadline.zip"}, 10 * time.Second, "operation_timed_out", "timeout_elapsed", 4},
	} {
		t.Run(tc.name, func(t *testing.T) {
			container := referencePackBundle(t, bundleOptions{PackKey: "type_registry.host", PackVersion: tc.version})
			if err := os.WriteFile(filepath.Join(incoming, tc.file), container, 0600); err != nil {
				t.Fatal(err)
			}
			workerStarted, releaseWorker := make(chan struct{}), make(chan struct{})
			released := false
			defer func() {
				if !released {
					close(releaseWorker)
				}
			}()
			barrier.BlockNext(workerStarted, releaseWorker)
			ctx, cancel := context.WithCancel(context.Background())
			defer cancel()
			var stdout, stderr bytes.Buffer
			exited := make(chan int, 1)
			started := time.Now()
			go func() {
				exited <- operator.RunOperatorCLIContext(ctx, tc.args, &stdout, &stderr)
			}()
			select {
			case <-workerStarted:
			case exit := <-exited:
				t.Fatalf("command ended before its Job ran: exit=%d stdout=%s stderr=%s", exit, stdout.String(), stderr.String())
			case <-time.After(30 * time.Second):
				t.Fatal("worker did not start the operator Job")
			}
			if tc.bound == 0 {
				cancel()
			}
			var exit int
			select {
			case exit = <-exited:
			case <-time.After(30 * time.Second):
				t.Fatal("stopped command kept observing")
			}
			if tc.bound != 0 && time.Since(started) < tc.bound {
				t.Fatal("command ended before its deadline", time.Since(started))
			}
			if exit != 4 || stderr.Len() != 0 || bytes.Count(stdout.Bytes(), []byte("\n")) != 1 {
				t.Fatalf("operator exit=%d stdout=%s stderr=%s", exit, stdout.String(), stderr.String())
			}
			var result struct {
				OperationID string  `json:"operation_id"`
				JobID       *string `json:"job_id"`
				Result      string  `json:"result"`
				SHA         *string `json:"container_sha256"`
				Key         *string `json:"pack_key"`
				Version     *string `json:"pack_version"`
				Code        *string `json:"error_code"`
				Reason      *string `json:"reason_code"`
			}
			if err := json.Unmarshal(stdout.Bytes(), &result); err != nil {
				t.Fatal(err)
			}
			if result.Result != "failed" || result.Code == nil || *result.Code != tc.code || result.Reason == nil || *result.Reason != tc.reason {
				t.Fatal("wrong stop result", stdout.String())
			}
			if result.JobID == nil || result.SHA == nil || *result.SHA != integrationDigest(container) || result.Key == nil || *result.Key != "type_registry.host" || result.Version == nil || *result.Version != tc.version {
				t.Fatal("known attribution dropped", stdout.String())
			}
			if queryCount(t, harness.DB, `SELECT count(*) FROM jobs WHERE job_id=$1 AND status='running'`, *result.JobID) != 1 {
				t.Fatal("the stopped command reached the admitted Job")
			}
			close(releaseWorker)
			released = true
			deadline := time.Now().Add(30 * time.Second)
			for queryCount(t, harness.DB, `SELECT count(*) FROM jobs WHERE job_id=$1 AND status='succeeded'`, *result.JobID) != 1 {
				if time.Now().After(deadline) {
					t.Fatal("admitted Job did not complete under the deployment worker")
				}
				time.Sleep(50 * time.Millisecond)
			}
			if queryCount(t, harness.DB, `SELECT count(*) FROM reference_pack_operations o JOIN jobs j ON j.job_id=o.job_id WHERE o.operation_id=$1 AND o.actor_kind='local_operator' AND o.terminal_at IS NOT NULL`, result.OperationID) != 1 || queryCount(t, harness.DB, `SELECT count(*) FROM jobs WHERE submitted_by_user_id IS NULL AND job_kind=$1`, reference_data.ImportJobKind) != tc.jobs {
				t.Fatal("operator Job replayed or lost")
			}
			if queryCount(t, harness.DB, `SELECT count(*) FROM reference_pack_candidates WHERE pack_key='type_registry.host' AND pack_version=$1 AND health='verified_available'`, tc.version) != 1 {
				t.Fatal("held import did not verify")
			}
		})
	}
}
