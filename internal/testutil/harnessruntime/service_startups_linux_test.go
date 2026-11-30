//go:build linux

package harnessruntime

import (
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/JochiRaider/cartulary/internal/testutil/harnessschema"
	"github.com/JochiRaider/cartulary/internal/testutil/schemaids/harnessrunsummary"
	"github.com/JochiRaider/cartulary/internal/testutil/schemaids/testservicesscope"
)

// A service startup that needed more than one attempt is counted in the run
// summary and announced in one line; a run whose services all started at
// their first attempt carries no section and prints nothing.
func TestRuntimeServiceStartups(t *testing.T) {
	type attempt struct {
		Attempt int    `json:"attempt"`
		Status  string `json:"status"`
		Message string `json:"message,omitempty"`
	}
	startup := func(attempts ...attempt) map[string]any {
		return map[string]any{"startup": map[string]any{"attempt_count": len(attempts), "retry_count": len(attempts) - 1, "attempts": attempts}}
	}
	scope := func(t *testing.T, root, directory, suite string, postgres, objectStore map[string]any) {
		t.Helper()
		path := filepath.Join(root, "_shared", "test-services", directory, "service-scope.json")
		if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
			t.Fatal(err)
		}
		data, err := json.Marshal(map[string]any{"schema_id": testservicesscope.ID, "suite_id": suite, "postgres": postgres, "object_store": objectStore})
		if err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, data, 0o600); err != nil {
			t.Fatal(err)
		}
	}
	once := startup(attempt{Attempt: 1, Status: "pass"})
	// A run cancelled during a service's first attempt: the attempt failed,
	// its retry was scheduled and never made.
	interrupted := map[string]any{"startup": map[string]any{"attempt_count": 1, "retry_count": 1, "final_status": "fail",
		"attempts": []attempt{{Attempt: 1, Status: "fail", Message: "container start: context canceled"}}}}
	never := map[string]any{"startup": map[string]any{"attempt_count": 0, "retry_count": 0}}
	long := "the store accepted no connection within 30s\n" + strings.Repeat("x", 400)

	t.Run("a run whose services started at once has no section", func(t *testing.T) {
		root := privateRunRoot(t)
		if section := collateServiceStartups(root); section != nil {
			t.Fatalf("a run with no services = %v", section)
		}
		scope(t, root, "suite-a", "suite-a", once, never)
		scope(t, root, "suite-b", "suite-b", never, interrupted)
		if section := collateServiceStartups(root); section != nil {
			t.Fatalf("startups that made one attempt = %v", section)
		}
		quiet := &RunResult{Summary: map[string]any{"run_id": "run", "target": "test-slice", "status": "pass", "wall_duration_ms": int64(7)}}
		if lines := quiet.StatusLines(".cartulary/test-results"); !slices.Equal(lines, []string{"[GRAPH] target=test-slice status=pass duration_ms=7 run_root=.cartulary/test-results/run"}) {
			t.Fatalf("a run with nothing to announce prints %q", lines)
		}
	})

	t.Run("retried startups are counted, listed in order and bounded", func(t *testing.T) {
		root := privateRunRoot(t)
		scope(t, root, "suite-b", "suite-b", startup(attempt{Attempt: 1, Status: "retry"}, attempt{Attempt: 2, Status: "retry", Message: "second"}, attempt{Attempt: 3, Status: "pass"}), once)
		scope(t, root, "suite-a", "suite-a", once, startup(attempt{Attempt: 2, Status: "pass"}, attempt{Attempt: 1, Status: "retry", Message: long}))
		// A scope that is not this directory's, or not a scope at all, says
		// nothing about this run's services.
		scope(t, root, "suite-c", "suite-elsewhere", once, startup(attempt{Attempt: 1, Status: "retry"}, attempt{Attempt: 2, Status: "pass"}))
		if err := os.MkdirAll(filepath.Join(root, "_shared", "test-services", "suite-d"), 0o700); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(root, "_shared", "test-services", "suite-d", "service-scope.json"), []byte("{"), 0o600); err != nil {
			t.Fatal(err)
		}
		section := collateServiceStartups(root)
		listed, _ := section["startups"].([]any)
		if section["retried"] != 2 || section["omitted"] != 0 || len(listed) != 2 {
			t.Fatalf("section = %v", section)
		}
		store, cluster := listed[0].(map[string]any), listed[1].(map[string]any)
		if store["service"] != "object_store" || store["suite_id"] != "suite-a" || store["attempts"] != 2 || store["scope_ref"] != "_shared/test-services/suite-a/service-scope.json" {
			t.Fatalf("the object store's startup = %v", store)
		}
		// The first attempt's message is one line of at most 240 characters.
		reason := store["first_attempt"].(string)
		if !strings.HasPrefix(reason, "the store accepted no connection within 30s xxx") || strings.ContainsAny(reason, "\n\r") || len([]rune(reason)) != maximumStartupReason || !strings.HasSuffix(reason, "...") {
			t.Fatalf("first attempt = %q (%d characters)", reason, len([]rune(reason)))
		}
		// An attempt that left no message is named by its status.
		if cluster["service"] != "postgres" || cluster["suite_id"] != "suite-b" || cluster["attempts"] != 3 || cluster["first_attempt"] != "retry" {
			t.Fatalf("the cluster's startup = %v", cluster)
		}
		// The run prints one notice beside its status, whatever the status,
		// and before any contract violation.
		announced := &RunResult{Unconfined: true, Summary: map[string]any{"run_id": "run", "target": "test-slice", "status": "fail", "wall_duration_ms": int64(7), "service_startups": section,
			"contract_evidence": map[string]any{"violations": []any{
				map[string]any{"kind": "undeclared_error_code", "operation_id": "createIncident", "status": 409, "code": "record_locked", "occurrences": 2},
				map[string]any{"kind": "server_fatal", "reason_code": "panic", "process_kind": "server", "occurrences": 1}}}}}
		want := []string{
			"[GRAPH] target=test-slice status=fail duration_ms=7 read_boundary=off run_root=.cartulary/test-results/run",
			"[SERVICE-STARTUP] retried=2 services=object_store,postgres: a service needed more than one start attempt; make explain-run RESULTS_DIR=.cartulary/test-results/run lists each",
			"[CONTRACT-VIOLATION] undeclared_error_code operation=createIncident status=409 code=record_locked occurrences=2",
			"[SERVER-FATAL] reason_code=panic process_kind=server occurrences=1",
		}
		if lines := announced.StatusLines(".cartulary/test-results"); !slices.Equal(lines, want) {
			t.Fatalf("status lines = %q\nwant %q", lines, want)
		}

		for i := range 2 * maximumServiceStartups {
			suite := "suite-many-" + string(rune('a'+i))
			scope(t, root, suite, suite, startup(attempt{Attempt: 1, Status: "retry"}, attempt{Attempt: 2, Status: "pass"}), never)
		}
		many := collateServiceStartups(root)
		if many["retried"] != 2+2*maximumServiceStartups || len(many["startups"].([]any)) != maximumServiceStartups || many["omitted"] != 2+maximumServiceStartups {
			t.Fatalf("a run with many retried startups = retried %v, listed %d, omitted %v", many["retried"], len(many["startups"].([]any)), many["omitted"])
		}
	})

	t.Run("the published summary carries the section and stays valid", func(t *testing.T) {
		for _, objectStore := range []map[string]any{startup(attempt{Attempt: 1, Status: "retry", Message: "no first contact"}, attempt{Attempt: 2, Status: "pass"}), once, interrupted} {
			retried := objectStore["startup"].(map[string]any)["attempt_count"] == 2
			p := planFixture(t)
			root := privateRunRoot(t)
			// Whatever a scope holds, the run publishes its summary: a run
			// cancelled during a first attempt has one like any other.
			scope(t, root, "suite-a", "suite-a", once, objectStore)
			publisher, err := newGraphPublication(p, root)
			if err != nil {
				t.Fatal(err)
			}
			defer publisher.Abort()
			result, err := executeGraph(context.Background(), p, enginePorts{Event: publisher.Event, Terminal: publisher.Terminal,
				Execute: func(context.Context, executionRequest) unitResult { return unitResult{Status: "passed"} }})
			if err != nil {
				t.Fatal(err)
			}
			summary, err := publisher.Finish(result)
			if err != nil || summary["status"] != "pass" {
				t.Fatalf("published summary = %v, %v", summary, err)
			}
			data, err := os.ReadFile(filepath.Join(root, "run-summary.json"))
			if err != nil {
				t.Fatal(err)
			}
			value, err := harnessschema.Decode(data)
			if err != nil || harnessschema.Validate(harnessrunsummary.ID, value) != nil {
				t.Fatal("invalid run summary", err)
			}
			section, present := value.(map[string]any)["service_startups"].(map[string]any)
			if present != retried {
				t.Fatalf("a run with retried=%v has section %v", retried, section)
			}
			if retried && (section["retried"] != float64(1) || serviceStartupNotice(summary, root) == "") {
				t.Fatalf("section = %v", section)
			}
			// A passing run stays a passing run: the section reports, it
			// does not gate.
			if value.(map[string]any)["failure_class"] != nil {
				t.Fatalf("summary = %v", value)
			}
		}
	})
}
