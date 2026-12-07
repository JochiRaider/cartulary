package operator

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/JochiRaider/cartulary/internal/app/configassembly"
	"github.com/JochiRaider/cartulary/internal/app/referenceassembly"
	"github.com/JochiRaider/cartulary/internal/modules/reference_data"
	"github.com/JochiRaider/cartulary/internal/platform/jobs"
	"github.com/JochiRaider/cartulary/internal/testutil/configtest"
	"github.com/google/uuid"
)

type referencePackImportFunc func(context.Context, uuid.UUID, string) (referencePackOperatorResult, string)

func (f referencePackImportFunc) importAndObserve(ctx context.Context, id uuid.UUID, name string) (referencePackOperatorResult, string) {
	return f(ctx, id, name)
}

func referencePackTestCode(value *string) string {
	if value == nil {
		return "<null>"
	}
	return *value
}

func TestOperatorReferencePackClosedTransport_Unit(t *testing.T) {
	t.Run("typed staging rejection", testOperatorStagingRejection)
	t.Run("command bound", testOperatorReferencePackCommandBound)
	t.Run("deadline and cancellation", testOperatorReferencePackDeadline)
	t.Run("job observation", testOperatorReferencePackObservation)
	id := uuid.MustParse("60000000-0000-4000-8000-000000000001")
	command := func(args ...string) []string { return append([]string{"reference-pack", "import"}, args...) }
	longest := strings.Repeat("a", 128)
	jobID, digest, key, version := uuid.NewString(), strings.Repeat("a", 64), "type_registry.host", "1"
	// Every reason of the closed registry has a case below.
	reasons := map[string]bool{}
	for _, tc := range []struct {
		name   string
		args   []string
		phase  string
		bundle string
		exit   int
		code   string
		reason string
	}{
		{"missing", command(), "syntax", "", 2, "invalid_operator_request", "<null>"},
		{"extra", command("a.zip", "extra"), "syntax", "", 2, "invalid_operator_request", "<null>"},
		{"escape", command("../SECRET"), "syntax", "", 2, "invalid_operator_request", "<null>"},
		{"leading dot", command(".a"), "syntax", "", 2, "invalid_operator_request", "<null>"},
		{"too long", command(strings.Repeat("a", 129)), "syntax", "", 2, "invalid_operator_request", "<null>"},
		{"flag without bundle", command("--timeout-seconds", "5"), "syntax", "", 2, "invalid_operator_request", "<null>"},
		{"flag value taken from bundle", command("--timeout-seconds", "a.zip"), "syntax", "", 2, "invalid_operator_request", "<null>"},
		{"duplicate flag", command("a.zip", "--timeout-seconds", "5", "--timeout-seconds=6"), "syntax", "", 2, "invalid_operator_request", "<null>"},
		{"unknown flag", command("a.zip", "--config", "/etc/cartulary/config.toml"), "syntax", "", 2, "invalid_operator_request", "<null>"},
		{"single hyphen flag", command("a.zip", "-timeout-seconds", "5"), "syntax", "", 2, "invalid_operator_request", "<null>"},
		{"end of flags marker", command("--", "a.zip"), "syntax", "", 2, "invalid_operator_request", "<null>"},
		{"missing flag value", command("a.zip", "--timeout-seconds"), "syntax", "", 2, "invalid_operator_request", "<null>"},
		{"empty flag value", command("a.zip", "--timeout-seconds="), "syntax", "", 2, "invalid_operator_request", "<null>"},
		{"below range", command("a.zip", "--timeout-seconds=0"), "syntax", "", 2, "invalid_operator_request", "<null>"},
		{"above range", command("a.zip", "--timeout-seconds", "86461"), "syntax", "", 2, "invalid_operator_request", "<null>"},
		{"negative", command("a.zip", "--timeout-seconds", "-5"), "syntax", "", 2, "invalid_operator_request", "<null>"},
		{"signed", command("a.zip", "--timeout-seconds=+5"), "syntax", "", 2, "invalid_operator_request", "<null>"},
		{"leading zero", command("a.zip", "--timeout-seconds=05"), "syntax", "", 2, "invalid_operator_request", "<null>"},
		{"decimal", command("a.zip", "--timeout-seconds", "30.5"), "syntax", "", 2, "invalid_operator_request", "<null>"},
		{"config failure", command("pack.zip"), "config", "", 3, "internal_error", referencePackConfigurationUnavailable},
		{"open failure in configuration", command("pack.zip"), "open", "", 3, "internal_error", referencePackConfigurationUnavailable},
		{"open failure in schema", command("pack.zip"), "open", "", 3, "internal_error", referencePackSchemaNotReady},
		{"open failure in retained state", command("pack.zip"), "open", "", 3, "internal_error", referencePackRetainedStateUnavailable},
		{"open failure in lease", command("pack.zip"), "open", "", 3, "internal_error", referencePackProcessLeaseUnavailable},
		{"open failure in storage", command("pack.zip"), "open", "", 3, "internal_error", referencePackStorageUnavailable},
		{"open failure in admission", command("pack.zip"), "open", "", 3, "internal_error", referencePackAdmissionFailed},
		{"profile not claimed", command("pack.zip"), "unclaimed", "", 3, "extension_profile_not_claimed", "<null>"},
		{"import step failure", command("pack.zip"), "step", "pack.zip", 3, "internal_error", referencePackObservationFailed},
		{"failed Job with an internal error", command("pack.zip"), "job", "pack.zip", 3, "internal_error", referencePackJobExecutionFailed},
		{"rejection", command("pack.zip"), "rejected", "pack.zip", 3, "reference_pack_operation_rejected", "clock_untrusted"},
		{"success", command(longest), "success", longest, 0, "<null>", "<null>"},
		{"success with flag first", command("--timeout-seconds=45", "pack.zip"), "success", "pack.zip", 0, "<null>", "<null>"},
		{"success with flag last", command("pack.zip", "--timeout-seconds", "45"), "success", "pack.zip", 0, "<null>", "<null>"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var stdout, stderr bytes.Buffer
			loads, opens, imports, closes := 0, 0, 0, 0
			e := referencePackExecutor{transport: operatorTransport{stdout: &stdout, stderr: &stderr}, newOperationID: func() uuid.UUID { return id }, now: time.Now, loadConfig: func(string) (configassembly.Loaded, error) {
				loads++
				if tc.phase == "config" {
					return configassembly.Loaded{}, errors.New("SECRET /private/path")
				}
				return configassembly.Loaded{}, nil
			}}
			e.open = func(context.Context, configassembly.Loaded) (referencePackLocalImport, func(), *referencePackOpenFailure) {
				opens++
				if tc.phase == "open" {
					return nil, nil, &referencePackOpenFailure{step: tc.reason, err: errors.New("SECRET database credential")}
				}
				if tc.phase == "unclaimed" {
					// The typed refusal wins over the step it was found in.
					return nil, nil, &referencePackOpenFailure{step: referencePackAdmissionFailed, err: fmt.Errorf("SECRET claims: %w", referenceassembly.ErrImportNotAdmitted)}
				}
				return referencePackImportFunc(func(_ context.Context, got uuid.UUID, name string) (referencePackOperatorResult, string) {
					imports++
					if got != id || name != tc.bundle {
						t.Fatal("operation identity or name changed")
					}
					r := newReferencePackOperatorResult(id)
					switch tc.phase {
					case "rejected":
						r.fail("reference_pack_operation_rejected", "clock_untrusted")
					case "step":
						r.fail("internal_error", tc.reason)
						return r, tc.reason
					case "job":
						// A terminal Job is an outcome, not a failed step.
						r.ContainerSHA256, r.PackKey, r.PackVersion, r.JobID = &digest, &key, &version, &jobID
						r.fail("internal_error", tc.reason)
					default:
						r.ContainerSHA256, r.PackKey, r.PackVersion, r.JobID = &digest, &key, &version, &jobID
						r.Result = "succeeded"
					}
					return r, ""
				}), func() { closes++ }, nil
			}
			if exit := e.runCommand(context.Background(), tc.args); exit != tc.exit {
				t.Fatalf("exit=%d output=%s", exit, stdout.String())
			}
			if strings.Contains(stdout.String()+stderr.String(), "SECRET") || strings.Count(stdout.String(), "\n") != 1 || !strings.HasSuffix(stdout.String(), "\n") {
				t.Fatal("unsafe or non-single result", stdout.String(), stderr.String())
			}
			var result map[string]any
			if err := json.Unmarshal(stdout.Bytes(), &result); err != nil || len(result) != 9 || result["operation_id"] != id.String() {
				t.Fatal("not closed result", result, err)
			}
			for _, field := range []string{"container_sha256", "pack_key", "pack_version", "job_id", "error_code", "reason_code"} {
				if _, ok := result[field]; !ok {
					t.Fatal("nullable member omitted", field)
				}
			}
			if !strings.HasPrefix(stdout.String(), `{"container_sha256":`) {
				t.Fatal("noncanonical member ordering")
			}
			typed := requireReferencePackResult(t, stdout.Bytes())
			if referencePackTestCode(typed.ErrorCode) != tc.code || referencePackTestCode(typed.ReasonCode) != tc.reason || (typed.Result == "succeeded") != (tc.exit == 0) {
				t.Fatal("wrong code, reason or result", stdout.String())
			}
			if tc.code == "internal_error" {
				reasons[tc.reason] = true
			}
			if admitted := tc.phase == "job" || tc.phase == "success"; (typed.JobID != nil) != admitted {
				t.Fatal("a terminal Job lost its attribution, or another result invented one", stdout.String())
			}
			if tc.phase == "syntax" {
				if loads != 0 || opens != 0 || imports != 0 || closes != 0 || stderr.String() != "usage: "+referencePackImportUsage+"\n" {
					t.Fatal("invalid syntax caused effects")
				}
			} else if stderr.Len() != 0 {
				t.Fatal("ordinary result leaked stderr")
			}
			if tc.phase == "success" || tc.phase == "rejected" || tc.phase == "step" || tc.phase == "job" {
				if loads != 1 || opens != 1 || imports != 1 || closes != 1 {
					t.Fatal("operation or ownership repeated")
				}
			}
			if tc.phase == "unclaimed" && (loads != 1 || opens != 1 || imports != 0 || closes != 0) {
				t.Fatal("an unclaimed profile reached the import")
			}
		})
	}
	for _, reason := range referencePackInternalReasons {
		if !reasons[reason] {
			t.Error("registry reason has no case", reason)
		}
	}
	if len(reasons) != len(referencePackInternalReasons) {
		t.Error("a case uses a reason outside the registry", reasons)
	}
}

// The command bound starts at the instant argument parsing succeeded. A
// supplied flag sets it; otherwise it is the configured verification limit
// plus 60 seconds.
func testOperatorReferencePackCommandBound(t *testing.T) {
	started := time.Now()
	configured := configtest.LoadFixture(t, []string{"config", "valid.toml"}, map[string]string{
		"CARTULARY__LIMITS__REFERENCE_PACKS__MAX_VERIFICATION_SECONDS": "120",
	})
	for _, tc := range []struct {
		name   string
		args   []string
		loaded configassembly.Loaded
		want   time.Duration
	}{
		{"flag after name", []string{"pack.zip", "--timeout-seconds", "45"}, configured, 45 * time.Second},
		{"flag before name", []string{"--timeout-seconds", "45", "pack.zip"}, configured, 45 * time.Second},
		{"equals form at the ceiling", []string{"--timeout-seconds=86460", "pack.zip"}, configured, 86460 * time.Second},
		{"floor", []string{"pack.zip", "--timeout-seconds=1"}, configured, time.Second},
		{"default from the verification limit", []string{"pack.zip"}, configured, 180 * time.Second},
		{"default never overflows on an unvalidated limit", []string{"pack.zip"}, configassembly.Loaded{}, 60 * time.Second},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var stdout, stderr bytes.Buffer
			observed := 0
			check := func(ctx context.Context) {
				observed++
				deadline, ok := ctx.Deadline()
				if !ok || !deadline.Equal(started.Add(tc.want)) {
					t.Error("command bound", deadline.Sub(started), ok)
				}
			}
			e := referencePackExecutor{transport: operatorTransport{stdout: &stdout, stderr: &stderr}, newOperationID: uuid.New, now: func() time.Time { return started }, loadConfig: func(string) (configassembly.Loaded, error) { return tc.loaded, nil }}
			e.open = func(ctx context.Context, _ configassembly.Loaded) (referencePackLocalImport, func(), *referencePackOpenFailure) {
				check(ctx)
				return referencePackImportFunc(func(ctx context.Context, id uuid.UUID, name string) (referencePackOperatorResult, string) {
					check(ctx)
					if name != "pack.zip" {
						t.Error("bundle name", name)
					}
					r := newReferencePackOperatorResult(id)
					r.Result = "succeeded"
					return r, ""
				}), func() {}, nil
			}
			if exit := e.runCommand(t.Context(), append([]string{"reference-pack", "import"}, tc.args...)); exit != 0 || observed != 2 || stderr.Len() != 0 {
				t.Fatal(exit, observed, stdout.String(), stderr.String())
			}
		})
	}
}

// A step that stops after the deadline or after caller cancellation reports
// that outcome with exit 4 and keeps the attribution it already had. A typed
// outcome and a terminal Job keep their own code.
func testOperatorReferencePackDeadline(t *testing.T) {
	id := uuid.MustParse("60000000-0000-4000-8000-000000000002")
	jobID, digest, key, version := uuid.NewString(), strings.Repeat("a", 64), "type_registry.host", "1"
	attributed := func() referencePackOperatorResult {
		r := newReferencePackOperatorResult(id)
		r.ContainerSHA256, r.PackKey, r.PackVersion, r.JobID = &digest, &key, &version, &jobID
		return r
	}
	live := time.Now
	expired := func() time.Time {
		return time.Now().Add(-2 * time.Duration(referencePackMaxTimeoutSeconds()) * time.Second)
	}
	for _, tc := range []struct {
		name       string
		now        func() time.Time
		loadFails  bool
		openStep   string
		cancelIn   string
		outcome    func() (referencePackOperatorResult, string)
		exit       int
		code       string
		reason     string
		attributed bool
	}{
		{name: "deadline during observation", now: expired, outcome: func() (referencePackOperatorResult, string) {
			r := attributed()
			r.fail("internal_error", referencePackObservationFailed)
			return r, referencePackObservationFailed
		}, exit: 4, code: "operation_timed_out", reason: "timeout_elapsed", attributed: true},
		{name: "deadline before the runtime opens", now: expired, openStep: referencePackSchemaNotReady, exit: 4, code: "operation_timed_out", reason: "timeout_elapsed"},
		{name: "deadline during configuration load", now: expired, loadFails: true, exit: 4, code: "operation_timed_out", reason: "timeout_elapsed"},
		{name: "caller cancellation during observation", now: live, cancelIn: "import", outcome: func() (referencePackOperatorResult, string) {
			r := attributed()
			r.fail("internal_error", referencePackProcessLeaseUnavailable)
			return r, referencePackProcessLeaseUnavailable
		}, exit: 4, code: "operation_cancelled", reason: "caller_cancelled", attributed: true},
		{name: "caller cancellation before the runtime opens", now: live, cancelIn: "open", openStep: referencePackProcessLeaseUnavailable, exit: 4, code: "operation_cancelled", reason: "caller_cancelled"},
		{name: "caller cancellation wins over a later deadline", now: live, cancelIn: "open", openStep: referencePackStorageUnavailable, exit: 4, code: "operation_cancelled", reason: "caller_cancelled"},
		{name: "a caller deadline is caller cancellation, not the command bound", now: live, cancelIn: "caller deadline", openStep: referencePackSchemaNotReady, exit: 4, code: "operation_cancelled", reason: "caller_cancelled"},
		{name: "typed rejection after the deadline keeps its code", now: expired, outcome: func() (referencePackOperatorResult, string) {
			r := attributed()
			r.JobID = nil
			r.fail("reference_pack_operation_rejected", "verification_pending")
			return r, ""
		}, exit: 3, code: "reference_pack_operation_rejected", reason: "verification_pending"},
		{name: "terminal failure after the deadline keeps its code", now: expired, outcome: func() (referencePackOperatorResult, string) {
			r := attributed()
			r.fail("reference_pack_verification_failed", "signature_invalid")
			return r, ""
		}, exit: 3, code: "reference_pack_verification_failed", reason: "signature_invalid", attributed: true},
		{name: "terminal success after the deadline", now: expired, outcome: func() (referencePackOperatorResult, string) {
			r := attributed()
			r.Result = "succeeded"
			return r, ""
		}, exit: 0, code: "<null>", reason: "<null>", attributed: true},
		{name: "lease loss within the deadline is an internal error", now: live, outcome: func() (referencePackOperatorResult, string) {
			r := attributed()
			r.fail("internal_error", referencePackProcessLeaseUnavailable)
			return r, referencePackProcessLeaseUnavailable
		}, exit: 3, code: "internal_error", reason: referencePackProcessLeaseUnavailable, attributed: true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var stdout, stderr bytes.Buffer
			caller, cancel := context.WithCancel(t.Context())
			defer cancel()
			if tc.cancelIn == "caller deadline" {
				// The caller's own deadline has passed; the command bound has not.
				var release context.CancelFunc
				caller, release = context.WithDeadline(caller, time.Now().Add(-time.Second))
				defer release()
			}
			closes := 0
			e := referencePackExecutor{transport: operatorTransport{stdout: &stdout, stderr: &stderr}, newOperationID: func() uuid.UUID { return id }, now: tc.now, loadConfig: func(string) (configassembly.Loaded, error) {
				if tc.loadFails {
					return configassembly.Loaded{}, errors.New("SECRET /private/path")
				}
				return configassembly.Loaded{}, nil
			}}
			e.open = func(ctx context.Context, _ configassembly.Loaded) (referencePackLocalImport, func(), *referencePackOpenFailure) {
				if tc.cancelIn == "open" {
					cancel()
				}
				if tc.openStep != "" {
					return nil, nil, &referencePackOpenFailure{step: tc.openStep, err: context.Cause(ctx)}
				}
				return referencePackImportFunc(func(ctx context.Context, _ uuid.UUID, _ string) (referencePackOperatorResult, string) {
					if tc.cancelIn == "import" {
						cancel()
					}
					if tc.exit == 4 && ctx.Err() == nil {
						t.Error("the command context did not end")
					}
					return tc.outcome()
				}), func() { closes++ }, nil
			}
			if exit := e.runCommand(caller, []string{"reference-pack", "import", "pack.zip"}); exit != tc.exit {
				t.Fatalf("exit=%d output=%s", exit, stdout.String())
			}
			result := requireReferencePackResult(t, stdout.Bytes())
			if stderr.Len() != 0 || strings.Count(stdout.String(), "\n") != 1 || strings.Contains(stdout.String(), "SECRET") {
				t.Fatal(stdout.String(), stderr.String())
			}
			if referencePackTestCode(result.ErrorCode) != tc.code || referencePackTestCode(result.ReasonCode) != tc.reason || (result.Result == "succeeded") != (tc.exit == 0) || result.OperationID != id.String() {
				t.Fatal("wrong outcome", stdout.String())
			}
			if tc.attributed {
				if referencePackTestCode(result.JobID) != jobID || referencePackTestCode(result.ContainerSHA256) != digest || referencePackTestCode(result.PackKey) != key || referencePackTestCode(result.PackVersion) != version {
					t.Fatal("known attribution dropped", stdout.String())
				}
			} else if result.JobID != nil {
				t.Fatal("attribution invented", stdout.String())
			}
			if tc.outcome != nil && closes != 1 {
				t.Fatal("runtime not closed once", closes)
			}
		})
	}
}

type referencePackJobsFunc func(context.Context, uuid.UUID) (jobs.Resource, error)

func (f referencePackJobsFunc) Get(ctx context.Context, id uuid.UUID) (jobs.Resource, error) {
	return f(ctx, id)
}

// Observation only reads the Job, once per tick of a one-second cadence,
// until the Job is terminal or the context ends.
func testOperatorReferencePackObservation(t *testing.T) {
	jobID := uuid.New()
	runtime := func(t *testing.T, ticks <-chan time.Time, get referencePackJobsFunc) *referencePackLocalRuntime {
		return &referencePackLocalRuntime{ctx: t.Context(), jobs: get, ticker: func(interval time.Duration) (<-chan time.Time, func()) {
			if interval != time.Second {
				t.Error("observation cadence changed", interval)
			}
			return ticks, func() {}
		}}
	}
	failure := func(code string, details map[string]any) *jobs.ErrorSummary {
		return &jobs.ErrorSummary{Code: code, Details: details}
	}
	for _, tc := range []struct {
		name     string
		terminal jobs.Resource
		result   string
		code     string
		reason   string
	}{
		{"succeeded", jobs.Resource{Status: jobs.StatusSucceeded}, "succeeded", "<null>", "<null>"},
		{"failed with a reason", jobs.Resource{Status: jobs.StatusFailed, ErrorSummary: failure("reference_pack_verification_failed", map[string]any{"reason_code": "signature_invalid"})}, "failed", "reference_pack_verification_failed", "signature_invalid"},
		{"failed without a reason", jobs.Resource{Status: jobs.StatusFailed, ErrorSummary: failure("job_lease_lost", nil)}, "failed", "job_lease_lost", "<null>"},
		{"failed with an internal error and no reason", jobs.Resource{Status: jobs.StatusFailed, ErrorSummary: failure("internal_error", map[string]any{})}, "failed", "internal_error", referencePackJobExecutionFailed},
		{"failed with an internal error and an unregistered reason", jobs.Resource{Status: jobs.StatusFailed, ErrorSummary: failure("internal_error", map[string]any{"reason_code": "worker_defect"})}, "failed", "internal_error", referencePackJobExecutionFailed},
		{"failed without a summary", jobs.Resource{Status: jobs.StatusFailed}, "failed", "internal_error", referencePackObservationFailed},
		{"canceled", jobs.Resource{Status: jobs.StatusCanceled}, "failed", "job_canceled", "<null>"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			ticks := make(chan time.Time, 2)
			ticks <- time.Now()
			ticks <- time.Now()
			states := []jobs.Resource{{Status: jobs.StatusQueued}, {Status: jobs.StatusRunning}, tc.terminal}
			reads := 0
			r := runtime(t, ticks, func(_ context.Context, got uuid.UUID) (jobs.Resource, error) {
				if got != jobID {
					t.Error("observed another Job")
				}
				reads++
				return states[reads-1], nil
			})
			result := newReferencePackOperatorResult(jobID)
			result.fail("internal_error", referencePackAdmissionFailed)
			if !r.observe(t.Context(), jobID, &result) || reads != 3 {
				t.Fatal("terminal Job not observed", reads)
			}
			if result.Result != tc.result || referencePackTestCode(result.ErrorCode) != tc.code || referencePackTestCode(result.ReasonCode) != tc.reason {
				t.Fatalf("terminal mapping: %#v", result)
			}
		})
	}
	t.Run("a Job that never ends stops with the context", func(t *testing.T) {
		ctx, cancel := context.WithCancel(t.Context())
		defer cancel()
		ticks := make(chan time.Time, 2)
		ticks <- time.Now()
		ticks <- time.Now()
		reads := 0
		r := runtime(t, ticks, func(context.Context, uuid.UUID) (jobs.Resource, error) {
			reads++
			// The third read is the last tick; the context then ends.
			if reads == 3 {
				cancel()
			}
			return jobs.Resource{Status: jobs.StatusQueued}, nil
		})
		result := newReferencePackOperatorResult(jobID)
		if r.observe(ctx, jobID, &result) || reads != 3 || result.Result != "failed" || result.ErrorCode != nil {
			t.Fatal("unbounded or mutating observation", reads, result)
		}
	})
	t.Run("a failed read stops observation", func(t *testing.T) {
		reads := 0
		r := runtime(t, make(chan time.Time), func(context.Context, uuid.UUID) (jobs.Resource, error) {
			reads++
			return jobs.Resource{}, errors.New("SECRET database credential")
		})
		result := newReferencePackOperatorResult(jobID)
		if r.observe(t.Context(), jobID, &result) || reads != 1 {
			t.Fatal("read failure retried", reads)
		}
	})
}

type referencePackAdmissionFunc func(context.Context, io.Reader) (*reference_data.PendingImport, error)

func (f referencePackAdmissionFunc) PrepareImport(ctx context.Context, reader io.Reader) (*reference_data.PendingImport, error) {
	return f(ctx, reader)
}

func testOperatorStagingRejection(t *testing.T) {
	root := t.TempDir()
	if err := os.Mkdir(filepath.Join(root, "incoming"), 0700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(root, "incoming/pack.zip"), []byte("input"), 0600); err != nil {
		t.Fatal(err)
	}
	storage, err := referenceassembly.NewRootStorage(t.TempDir(), root)
	if err != nil {
		t.Fatal(err)
	}
	defer storage.Close()
	lost, lose := context.WithCancelCause(context.Background())
	lose(errReferencePackLeaseLost)
	bound := &reference_data.ContentRejection{Code: "container_bytes_exceeded", CheckID: "container_bytes"}
	for _, tc := range []struct {
		name    string
		runtime context.Context
		bundle  string
		err     error
		code    string
		reason  string
		step    string
	}{
		{"content rejection", context.Background(), "pack.zip", bound, "reference_pack_verification_failed", "container_bytes_exceeded", ""},
		{"operational preparation failure", context.Background(), "pack.zip", errors.New("preparation unavailable"), "internal_error", referencePackAdmissionFailed, referencePackAdmissionFailed},
		{"storage failure during preparation", context.Background(), "pack.zip", fmt.Errorf("prepare: %w", &reference_data.ImportStorageError{Err: errors.New("read failed")}), "internal_error", referencePackStorageUnavailable, referencePackStorageUnavailable},
		{"rejection joined with a cleanup failure", context.Background(), "pack.zip", errors.Join(bound, errors.New("cleanup unavailable")), "internal_error", referencePackAdmissionFailed, referencePackAdmissionFailed},
		{"incoming file cannot be opened", context.Background(), "absent.zip", nil, "internal_error", referencePackStorageUnavailable, referencePackStorageUnavailable},
		{"lease lost before the failure", lost, "pack.zip", errors.New("storage unavailable"), "internal_error", referencePackProcessLeaseUnavailable, referencePackProcessLeaseUnavailable},
	} {
		t.Run(tc.name, func(t *testing.T) {
			runtime := referencePackLocalRuntime{ctx: tc.runtime, storage: storage, admission: referencePackAdmissionFunc(func(context.Context, io.Reader) (*reference_data.PendingImport, error) { return nil, tc.err })}
			result, step := runtime.importAndObserve(context.Background(), uuid.New(), tc.bundle)
			if result.Result != "failed" || referencePackTestCode(result.ErrorCode) != tc.code || referencePackTestCode(result.ReasonCode) != tc.reason || step != tc.step || result.JobID != nil || result.ContainerSHA256 != nil || result.PackKey != nil {
				t.Fatalf("admission result: %#v step=%q", result, step)
			}
		})
	}
}
