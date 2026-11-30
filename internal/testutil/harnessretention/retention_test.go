package harnessretention

import (
	"errors"
	"fmt"
	"github.com/JochiRaider/cartulary/internal/testutil/schemaids/harnessevidencerootmanifest"
	"github.com/JochiRaider/cartulary/internal/testutil/schemaids/harnessretentionpolicy"
	"github.com/JochiRaider/cartulary/internal/testutil/schemaids/harnessrunmanifest"
	"github.com/JochiRaider/cartulary/internal/testutil/schemaids/releaseevidenceroots"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

var now = time.Date(2026, 11, 28, 12, 0, 0, 0, time.UTC)

type fixture struct {
	t    *testing.T
	root string
}

func newFixture(t *testing.T) fixture {
	t.Helper()
	return fixture{t: t, root: filepath.Join(t.TempDir(), "test-results")}
}

func (f fixture) write(relative, content string) string {
	f.t.Helper()
	path := filepath.Join(f.root, relative)
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		f.t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		f.t.Fatal(err)
	}
	return path
}

// run writes a finished graph run of a target, started days ago, holding
// bytes of payload.
func (f fixture) run(id, target string, days, bytes int) {
	f.t.Helper()
	started := now.Add(-time.Duration(days)*24*time.Hour - time.Hour).Format(time.RFC3339Nano)
	f.write(id+"/run-manifest.json", fmt.Sprintf(`{"schema_id":"`+harnessrunmanifest.ID+`","run_id":%q,"target":%q,"started_at":%q}`, id, target, started))
	f.write(id+"/run-summary.json", "{}")
	f.write(id+"/cleanup-results.json", "{}")
	f.write(id+"/rows/payload.bin", strings.Repeat("x", bytes))
}

func decisions(report *Report) map[string]string {
	result := map[string]string{}
	for _, root := range report.Roots {
		result[root.ID] = root.Decision + ":" + root.Reason
	}
	return result
}

func TestRetentionPlanAndApply(t *testing.T) {
	f := newFixture(t)
	policy := Policy{SchemaID: PolicySchema, MaximumAgeDays: 14, MaximumTotalBytes: 1 << 30, MinimumRecentPerTarget: 2}
	// Five check runs: the two newest are kept as recent whatever their age.
	f.run("check-30d", "check", 30, 1000)
	f.run("check-20d", "check", 20, 1000)
	f.run("check-16d", "check", 16, 1000)
	f.run("check-3d", "check", 3, 1000)
	f.run("check-1d", "check", 1, 1000)
	// Old runs of another target: both are its newest.
	f.run("ci-40d", "ci", 40, 1000)
	f.run("ci-39d", "ci", 39, 1000)
	// An old pinned run, an incomplete run, a tool run, and entries the
	// harness did not provably write.
	f.run("pinned-50d", "check", 50, 1000)
	f.write("live/run-manifest.json", `{"schema_id":"`+harnessrunmanifest.ID+`","run_id":"live","target":"check","started_at":"2026-10-01T00:00:00Z"}`)
	tool := f.write("20261101T000000Z-p1/generate/tool-run-summary.json", "{}")
	old := now.Add(-27 * 24 * time.Hour)
	if err := os.Chtimes(filepath.Dir(filepath.Dir(tool)), old, old); err != nil {
		t.Fatal(err)
	}
	f.write("someone-elses/notes.txt", "kept")
	f.write("stray.txt", "kept")
	f.write("misnamed/run-manifest.json", `{"schema_id":"`+harnessrunmanifest.ID+`","run_id":"other","target":"check","started_at":"2026-10-01T00:00:00Z"}`)
	if err := os.WriteFile(f.root+PinSuffix, []byte("# kept for the release\npinned-50d\n\nno-such-run\n"), 0o644); err != nil {
		t.Fatal(err)
	}

	pins, err := LoadPins(f.root)
	if err != nil {
		t.Fatal(err)
	}
	report, err := Plan(f.root, policy, pins, now)
	if err != nil {
		t.Fatal(err)
	}
	want := map[string]string{
		"check-30d":           "remove:age",
		"check-20d":           "remove:age",
		"check-16d":           "remove:age",
		"check-3d":            "keep:recent",
		"check-1d":            "keep:recent",
		"ci-40d":              "keep:recent",
		"ci-39d":              "keep:recent",
		"pinned-50d":          "keep:pinned",
		"live":                "keep:incomplete",
		"20261101T000000Z-p1": "keep:recent",
		"someone-elses":       "keep:unrecognized",
		"stray.txt":           "keep:unrecognized",
		"misnamed":            "keep:unrecognized",
	}
	if got := decisions(report); fmt.Sprint(got) != fmt.Sprint(want) {
		t.Fatalf("decisions = %v\nwant %v", got, want)
	}
	if report.RemoveRoots != 3 || report.UnknownPins != 1 || report.Applied || report.OverBudgetBy != 0 || report.SchemaID != ReportSchema {
		t.Fatalf("report = %+v", report)
	}
	for _, root := range report.Roots {
		if root.ID == "check-30d" && (root.Kind != "run" || root.Target != "check" || root.AgeDays != 30 || root.Bytes < 1000) {
			t.Fatalf("root = %+v", root)
		}
		if root.ID == "20261101T000000Z-p1" && (root.Kind != "tool" || root.Target != "generate" || root.AgeDays != 27) {
			t.Fatalf("tool root = %+v", root)
		}
	}

	// A plan changes nothing.
	for id := range want {
		if _, err := os.Lstat(filepath.Join(f.root, id)); err != nil {
			t.Fatalf("plan removed %s: %v", id, err)
		}
	}
	// Retained fixture copies are read-only; removal still succeeds.
	readOnly := filepath.Join(f.root, "check-30d", "fixture")
	f.write("check-30d/fixture/input.bin", "x")
	if err := os.Chmod(readOnly, 0o555); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = os.Chmod(readOnly, 0o755) })
	if err := Apply(f.root, report, now); err != nil {
		t.Fatal(err)
	}
	if !report.Applied {
		t.Fatal("an applied report must say so")
	}
	for id, decision := range want {
		_, err := os.Lstat(filepath.Join(f.root, id))
		if removed := strings.HasPrefix(decision, "remove:"); removed != errors.Is(err, os.ErrNotExist) {
			t.Fatalf("%s (%s) after apply: %v", id, decision, err)
		}
	}
}

func TestRetentionBudgetRemovesOldestFirst(t *testing.T) {
	f := newFixture(t)
	for day := 1; day <= 6; day++ {
		f.run(fmt.Sprintf("check-%dd", day), "check", day, 100_000)
	}
	policy := Policy{SchemaID: PolicySchema, MaximumAgeDays: 14, MaximumTotalBytes: 350_000, MinimumRecentPerTarget: 1}
	report, err := Plan(f.root, policy, Pins{}, now)
	if err != nil {
		t.Fatal(err)
	}
	got := decisions(report)
	// Six runs of about 100 kB against 350 kB: the three oldest go.
	for id, want := range map[string]string{
		"check-6d": "remove:budget", "check-5d": "remove:budget", "check-4d": "remove:budget",
		"check-3d": "keep:within_policy", "check-2d": "keep:within_policy", "check-1d": "keep:recent",
	} {
		if got[id] != want {
			t.Fatalf("%s = %s, want %s (%v)", id, got[id], want, got)
		}
	}
	if report.OverBudgetBy != 0 || report.RemoveBytes < 300_000 {
		t.Fatalf("report = %+v", report)
	}

	// What cannot be removed is reported as still over the budget.
	policy.MinimumRecentPerTarget = 6
	if report, err = Plan(f.root, policy, Pins{}, now); err != nil || report.RemoveRoots != 0 || report.OverBudgetBy <= 0 {
		t.Fatalf("protected runs: %+v, %v", report, err)
	}

	// A root that changed after it was planned stops removal.
	policy.MinimumRecentPerTarget = 1
	if report, err = Plan(f.root, policy, Pins{}, now); err != nil {
		t.Fatal(err)
	}
	if err := os.Remove(filepath.Join(f.root, "check-5d", "cleanup-results.json")); err != nil {
		t.Fatal(err)
	}
	if err := Apply(f.root, report, now); err == nil || !strings.Contains(err.Error(), "changed since it was planned") {
		t.Fatalf("a changed root must stop removal: %v", err)
	}
	if _, err := os.Lstat(filepath.Join(f.root, "check-5d")); err != nil {
		t.Fatalf("the changed root must remain: %v", err)
	}
	if _, err := os.Lstat(filepath.Join(f.root, "check-6d")); err != nil {
		t.Fatalf("removal must stop at the changed root: %v", err)
	}
	if report.Applied {
		t.Fatal("a stopped removal is not applied")
	}
}

func TestRetentionInputs(t *testing.T) {
	repository := t.TempDir()
	results := filepath.Join(repository, ResultsRoot)
	write := func(relative, content string) string {
		t.Helper()
		path := filepath.Join(repository, relative)
		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
			t.Fatal(err)
		}
		return path
	}

	write(PolicyPath, `{"schema_id":"`+harnessretentionpolicy.ID+`","maximum_age_days":14,"maximum_total_bytes":32212254720,"minimum_recent_per_target":5}`)
	policy, err := LoadPolicy(repository)
	if err != nil || policy.MaximumAgeDays != 14 || policy.MaximumTotalBytes != 30<<30 || policy.MinimumRecentPerTarget != 5 {
		t.Fatalf("policy = %+v, %v", policy, err)
	}
	for _, bad := range []string{
		`{"schema_id":"` + harnessretentionpolicy.ID + `","maximum_age_days":0,"maximum_total_bytes":1,"minimum_recent_per_target":5}`,
		`{"schema_id":"cartulary.harness_retention_policy.v0","maximum_age_days":1,"maximum_total_bytes":1,"minimum_recent_per_target":5}`,
		`{"schema_id":"` + harnessretentionpolicy.ID + `","maximum_age_days":1,"maximum_total_bytes":1,"minimum_recent_per_target":5,"force":true}`,
	} {
		write(PolicyPath, bad)
		if _, err := LoadPolicy(repository); !errors.Is(err, ErrInput) {
			t.Fatalf("policy %s: %v", bad, err)
		}
	}

	// No pin list pins nothing; a malformed line is refused.
	if pins, err := LoadPins(results); err != nil || len(pins) != 0 {
		t.Fatalf("missing pin list: %v, %v", pins, err)
	}
	write(ResultsRoot+PinSuffix, "good-run\n../escape\n")
	if _, err := LoadPins(results); !errors.Is(err, ErrInput) {
		t.Fatalf("malformed pin: %v", err)
	}

	// Both evidence-roots forms pin the run roots they name, by root.
	pins := Pins{}
	manifest := write("evidence/audit.json", `{"schema_id":"`+harnessevidencerootmanifest.ID+`","owner_id":"module.example","entries":[{"target":"check","run_root":".cartulary/test-results/audited"},{"target":"ci","run_root":"/elsewhere/outside"}]}`)
	if err := pins.AddEvidenceRoots(repository, results, manifest); err != nil {
		t.Fatal(err)
	}
	release := write("evidence/release.json", fmt.Sprintf(`{"schema_id":"`+releaseevidenceroots.ID+`","ci":%q,"release_check":".cartulary/test-results/release-check-1/release-check","release_measure":".cartulary/test-results"}`, filepath.Join(results, "release-ci")))
	if err := pins.AddEvidenceRoots(repository, results, "evidence/release.json"); err != nil {
		t.Fatal(err)
	}
	if fmt.Sprint(pins) != fmt.Sprint(Pins{"audited": true, "release-ci": true, "release-check-1": true}) {
		t.Fatalf("pins = %v", pins)
	}
	_ = release
	other := write("evidence/other.json", `{"schema_id":"cartulary.something_else.v1"}`)
	if err := pins.AddEvidenceRoots(repository, results, other); !errors.Is(err, ErrInput) {
		t.Fatalf("unknown evidence-roots form: %v", err)
	}
	if err := pins.AddEvidenceRoots(repository, results, "evidence/absent.json"); !errors.Is(err, ErrInput) {
		t.Fatalf("absent evidence-roots file: %v", err)
	}

	// A missing results root is an empty plan.
	if report, err := Plan(filepath.Join(repository, "nowhere"), policy, pins, now); err != nil || len(report.Roots) != 0 {
		t.Fatalf("missing results root: %+v, %v", report, err)
	}
}
