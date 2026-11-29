//go:build linux

package harnessruntime

import (
	"cmp"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"unicode"
)

// A service that does not come up at its first attempt is started again, and
// the suite that owns it records the attempts in its service scope. The run
// then passes, which is the point of the second attempt and also what hides
// it: a store or a cluster that often needs one is a defect signal in the
// image or the host. The run summary therefore counts the startups that
// needed more than one attempt (TH-HARNESS-REQ-878), and the run says so
// where its status is read.

const (
	// maximumServiceStartups bounds the startups a summary lists.
	maximumServiceStartups = 8
	// maximumStartupReason bounds the first attempt's message a summary
	// repeats, in runes.
	maximumStartupReason = 240
	// maximumServiceScopeBytes bounds a service scope read for the summary.
	maximumServiceScopeBytes = 8 << 20
)

// retriedStartup is one service startup that needed more than one attempt.
type retriedStartup struct {
	Service  string `json:"service"`
	SuiteID  string `json:"suite_id"`
	Attempts int    `json:"attempts"`
	// FirstAttempt is what the first attempt reported: its message, or its
	// status when it left none.
	FirstAttempt string `json:"first_attempt"`
	// ScopeRef is the service scope that holds every attempt, relative to
	// the run root.
	ScopeRef string `json:"scope_ref"`
}

// scopeStartup is the part of a suite's service scope
// (cartulary.test_services.scope.v2) that records a service's start attempts.
type scopeStartup struct {
	Startup struct {
		AttemptCount int            `json:"attempt_count"`
		Attempts     []scopeAttempt `json:"attempts"`
	} `json:"startup"`
}

type scopeAttempt struct {
	Attempt int    `json:"attempt"`
	Status  string `json:"status"`
	Message string `json:"message"`
}

// collateServiceStartups reads the run's service scopes and returns the
// summary's service_startups section, or nil when no service made a second
// start attempt. A scope that is missing or unreadable is left out: the
// section reports what the scopes say, and no summary fails for it. Every
// value it holds is within the summary schema by construction; a run that is
// cancelled or fails during startup still publishes its summary.
func collateServiceStartups(runRoot string) map[string]any {
	suites, err := os.ReadDir(filepath.Join(runRoot, "_shared", "test-services"))
	if err != nil {
		return nil
	}
	var retried []retriedStartup
	for _, suite := range suites {
		if !suite.IsDir() {
			continue
		}
		reference := filepath.ToSlash(filepath.Join("_shared", "test-services", suite.Name(), "service-scope.json"))
		if !serviceScopeReference.MatchString(reference) {
			continue
		}
		var scope struct {
			SuiteID     string       `json:"suite_id"`
			Postgres    scopeStartup `json:"postgres"`
			ObjectStore scopeStartup `json:"object_store"`
		}
		file, err := os.Open(filepath.Join(runRoot, filepath.FromSlash(reference)))
		if err != nil {
			continue
		}
		data, err := io.ReadAll(io.LimitReader(file, maximumServiceScopeBytes+1))
		file.Close()
		if err != nil || len(data) > maximumServiceScopeBytes || json.Unmarshal(data, &scope) != nil || scope.SuiteID != suite.Name() {
			continue
		}
		for _, service := range []struct {
			name    string
			startup scopeStartup
		}{{"object_store", scope.ObjectStore}, {"postgres", scope.Postgres}} {
			// A startup counts when a second attempt was made. A retry that
			// was scheduled and never made, as when the run is cancelled
			// during the first attempt, is not one.
			startup := service.startup.Startup
			if startup.AttemptCount < 2 {
				continue
			}
			first := ""
			if index := slices.IndexFunc(startup.Attempts, func(a scopeAttempt) bool { return a.Attempt == 1 }); index >= 0 {
				first = cmp.Or(startup.Attempts[index].Message, startup.Attempts[index].Status)
			}
			retried = append(retried, retriedStartup{Service: service.name, SuiteID: scope.SuiteID, Attempts: startup.AttemptCount,
				FirstAttempt: boundedReason(first), ScopeRef: reference})
		}
	}
	if len(retried) == 0 {
		return nil
	}
	slices.SortFunc(retried, func(a, b retriedStartup) int {
		return cmp.Or(cmp.Compare(a.SuiteID, b.SuiteID), cmp.Compare(a.Service, b.Service))
	})
	listed := retried[:min(len(retried), maximumServiceStartups)]
	startups := make([]any, len(listed))
	for i, startup := range listed {
		startups[i] = map[string]any{"service": startup.Service, "suite_id": startup.SuiteID, "attempts": startup.Attempts,
			"first_attempt": startup.FirstAttempt, "scope_ref": startup.ScopeRef}
	}
	return map[string]any{"retried": len(retried), "startups": startups, "omitted": len(retried) - len(listed)}
}

// boundedReason is a first attempt's message as one bounded line.
func boundedReason(message string) string {
	line := strings.Join(strings.FieldsFunc(message, func(r rune) bool { return unicode.IsControl(r) }), " ")
	if runes := []rune(line); len(runes) > maximumStartupReason {
		line = string(runes[:maximumStartupReason-3]) + "..."
	}
	if line == "" {
		return "unknown"
	}
	return line
}

// serviceStartupNotice is the one line a run prints beside its status when a
// service needed more than one start attempt, or "" when none did. It names
// the count, the services, and the command that lists each startup.
func serviceStartupNotice(summary map[string]any, runRoot string) string {
	section, ok := summary["service_startups"].(map[string]any)
	if !ok {
		return ""
	}
	var services []string
	listed, _ := section["startups"].([]any)
	for _, entry := range listed {
		if startup, ok := entry.(map[string]any); ok {
			if name, ok := startup["service"].(string); ok && !slices.Contains(services, name) {
				services = append(services, name)
			}
		}
	}
	slices.Sort(services)
	return fmt.Sprintf("[SERVICE-STARTUP] retried=%v services=%s: a service needed more than one start attempt; make explain-run RESULTS_DIR=%s lists each",
		section["retried"], strings.Join(services, ","), runRoot)
}

// StatusLines are the lines a finished run prints where its status is read,
// under results, the results directory as the caller names it:
//
//   - the status line, which marks a diagnostic run outside the read
//     boundary (TH-HARNESS-REQ-876);
//   - one notice when a service needed more than one start attempt
//     (TH-HARNESS-REQ-878);
//   - the bounded distinct contract violations (TH-HARNESS-REQ-860), where a
//     server fatal (TH-HARNESS-REQ-863) names its reason instead of an
//     operation.
func (r *RunResult) StatusLines(results string) []string {
	summary := r.Summary
	runRoot := filepath.Join(results, fmt.Sprint(summary["run_id"]))
	boundary := ""
	if r.Unconfined {
		boundary = " read_boundary=off"
	}
	lines := []string{fmt.Sprintf("[GRAPH] target=%v status=%v duration_ms=%v%s run_root=%s", summary["target"], summary["status"], summary["wall_duration_ms"], boundary, runRoot)}
	if notice := serviceStartupNotice(summary, runRoot); notice != "" {
		lines = append(lines, notice)
	}
	contract, _ := summary["contract_evidence"].(map[string]any)
	violations, _ := contract["violations"].([]any)
	for _, entry := range violations {
		v, ok := entry.(map[string]any)
		if !ok {
			continue
		}
		if v["kind"] == "server_fatal" {
			lines = append(lines, fmt.Sprintf("[SERVER-FATAL] reason_code=%v process_kind=%v occurrences=%v", v["reason_code"], v["process_kind"], v["occurrences"]))
			continue
		}
		fact := fmt.Sprintf("code=%v", v["code"])
		if security, ok := v["security"].(map[string]any); ok {
			fact = fmt.Sprintf("declared=%v observed=%v", security["declared"], security["observed"])
		}
		lines = append(lines, fmt.Sprintf("[CONTRACT-VIOLATION] %v operation=%v status=%v %s occurrences=%v", v["kind"], v["operation_id"], v["status"], fact, v["occurrences"]))
	}
	return lines
}
