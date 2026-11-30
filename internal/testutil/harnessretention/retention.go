// Package harnessretention bounds the retained test results of one checkout
// (TH-HARNESS-REQ-508). It plans which run roots a retention policy removes,
// and removes them only when asked. It never runs on its own, and it removes
// only roots it can prove the harness wrote and finished.
package harnessretention

import (
	"encoding/json"
	"errors"
	"fmt"
	"github.com/JochiRaider/cartulary/internal/testutil/schemaids/harnessevidencerootmanifest"
	"github.com/JochiRaider/cartulary/internal/testutil/schemaids/harnessretentionpolicy"
	"github.com/JochiRaider/cartulary/internal/testutil/schemaids/harnessretentionreport"
	"github.com/JochiRaider/cartulary/internal/testutil/schemaids/releaseevidenceroots"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"runtime"
	"slices"
	"sort"
	"strings"
	"sync"
	"time"
)

const (
	// ReportSchema identifies a retention report.
	ReportSchema = harnessretentionreport.ID
	// PolicySchema identifies the authored retention policy.
	PolicySchema = harnessretentionpolicy.ID
	// PolicyPath is the authored policy, relative to the repository root.
	PolicyPath = "tools/harness_retention_policy.json"
	// ResultsRoot is the registered default results root, relative to the
	// repository root. The command never prunes another location.
	ResultsRoot = ".cartulary/test-results"
	// PinSuffix names the local pin list beside the results root.
	PinSuffix = ".pins"

	maxInputBytes = 4 << 20
)

// ErrInput reports an unusable policy, pin list or evidence-roots file.
var ErrInput = errors.New("invalid retention input")

// Policy is the authored retention budget.
type Policy struct {
	SchemaID               string `json:"schema_id"`
	MaximumAgeDays         int    `json:"maximum_age_days"`
	MaximumTotalBytes      int64  `json:"maximum_total_bytes"`
	MinimumRecentPerTarget int    `json:"minimum_recent_per_target"`
}

// Decisions and reasons of a report.
const (
	DecisionRemove = "remove"
	DecisionKeep   = "keep"

	ReasonAge          = "age"    // older than the maximum age
	ReasonBudget       = "budget" // removed to bring the total under the budget
	ReasonPinned       = "pinned" // named by the pin list or an evidence-roots file
	ReasonRecent       = "recent" // among the newest of its target
	ReasonWithinPolicy = "within_policy"
	ReasonIncomplete   = "incomplete"   // a run without its terminal publications: live, or awaiting recovery
	ReasonUnrecognized = "unrecognized" // not provably a harness result root
)

// Root is one entry of the results root and what the policy decides for it.
type Root struct {
	ID       string `json:"id"`
	Kind     string `json:"kind"` // "run", "tool" or "unrecognized"
	Target   string `json:"target"`
	AgeDays  int    `json:"age_days"`
	Bytes    int64  `json:"bytes"`
	Decision string `json:"decision"`
	Reason   string `json:"reason"`

	when time.Time
}

// Report is a retention plan and, once applied, its outcome.
type Report struct {
	SchemaID     string `json:"schema_id"`
	ResultsRoot  string `json:"results_root"`
	Applied      bool   `json:"applied"`
	Policy       Policy `json:"policy"`
	Roots        []Root `json:"roots"`
	TotalBytes   int64  `json:"total_bytes"`
	RemoveBytes  int64  `json:"remove_bytes"`
	RemoveRoots  int    `json:"remove_roots"`
	UnknownPins  int    `json:"unknown_pins"`
	OverBudgetBy int64  `json:"over_budget_by"`
}

var rootName = regexp.MustCompile(`^[A-Za-z0-9][A-Za-z0-9_.-]{0,254}$`)

// LoadPolicy reads the authored policy under root.
func LoadPolicy(root string) (Policy, error) {
	var policy Policy
	data, err := readBounded(filepath.Join(root, PolicyPath))
	if err != nil {
		return policy, fmt.Errorf("%w: %s: %v", ErrInput, PolicyPath, err)
	}
	decoder := json.NewDecoder(strings.NewReader(string(data)))
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(&policy); err != nil {
		return policy, fmt.Errorf("%w: %s: %v", ErrInput, PolicyPath, err)
	}
	if policy.SchemaID != PolicySchema || policy.MaximumAgeDays < 1 || policy.MaximumTotalBytes < 1 || policy.MinimumRecentPerTarget < 0 {
		return policy, fmt.Errorf("%w: %s holds an unusable budget", ErrInput, PolicyPath)
	}
	return policy, nil
}

// Pins are the run root names protected from removal.
type Pins map[string]bool

// LoadPins reads the local pin list beside the results root: one run root
// name to a line, with blank lines and lines that start with # ignored. A
// missing list pins nothing.
func LoadPins(resultsRoot string) (Pins, error) {
	pins := Pins{}
	data, err := readBounded(resultsRoot + PinSuffix)
	if errors.Is(err, fs.ErrNotExist) {
		return pins, nil
	}
	if err != nil {
		return nil, fmt.Errorf("%w: pin list: %v", ErrInput, err)
	}
	for number, line := range strings.Split(string(data), "\n") {
		line = strings.TrimSpace(line)
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		if !rootName.MatchString(line) {
			return nil, fmt.Errorf("%w: pin list line %d is not a run root name", ErrInput, number+1)
		}
		pins[line] = true
	}
	return pins, nil
}

// AddEvidenceRoots pins the run roots an evidence-roots file names: an
// evidence root manifest (entries with run_root) or release evidence roots
// (ci, release_check and release_measure). A root outside the results root is
// not this command's to remove, so it is ignored.
func (pins Pins) AddEvidenceRoots(repository, resultsRoot, file string) error {
	if !filepath.IsAbs(file) {
		file = filepath.Join(repository, file)
	}
	data, err := readBounded(file)
	if err != nil {
		return fmt.Errorf("%w: EVIDENCE_ROOTS_FILE: %v", ErrInput, err)
	}
	var document struct {
		SchemaID string `json:"schema_id"`
		Entries  []struct {
			RunRoot string `json:"run_root"`
		} `json:"entries"`
		CI             string `json:"ci"`
		ReleaseCheck   string `json:"release_check"`
		ReleaseMeasure string `json:"release_measure"`
	}
	if err := json.Unmarshal(data, &document); err != nil {
		return fmt.Errorf("%w: EVIDENCE_ROOTS_FILE: %v", ErrInput, err)
	}
	var named []string
	switch document.SchemaID {
	case harnessevidencerootmanifest.ID:
		for _, entry := range document.Entries {
			named = append(named, entry.RunRoot)
		}
	case releaseevidenceroots.ID:
		named = []string{document.CI, document.ReleaseCheck, document.ReleaseMeasure}
	default:
		return fmt.Errorf("%w: EVIDENCE_ROOTS_FILE is neither an evidence root manifest nor release evidence roots", ErrInput)
	}
	absolute, err := filepath.Abs(resultsRoot)
	if err != nil {
		return err
	}
	for _, name := range named {
		if name == "" {
			continue
		}
		if !filepath.IsAbs(name) {
			name = filepath.Join(repository, name)
		}
		relative, err := filepath.Rel(absolute, filepath.Clean(name))
		if err != nil || relative == "." || strings.HasPrefix(relative, "..") {
			continue
		}
		// A path inside a run root pins that run root.
		first, _, _ := strings.Cut(filepath.ToSlash(relative), "/")
		pins[first] = true
	}
	return nil
}

// Plan decides, for every entry of resultsRoot, whether policy removes it.
// Nothing is changed.
func Plan(resultsRoot string, policy Policy, pins Pins, now time.Time) (*Report, error) {
	report := &Report{SchemaID: ReportSchema, ResultsRoot: filepath.ToSlash(resultsRoot), Policy: policy, Roots: []Root{}}
	entries, err := os.ReadDir(resultsRoot)
	if errors.Is(err, fs.ErrNotExist) {
		return report, nil
	}
	if err != nil {
		return nil, err
	}
	roots := make([]Root, len(entries))
	work := make(chan int)
	var wait sync.WaitGroup
	for range runtime.GOMAXPROCS(0) {
		wait.Add(1)
		go func() {
			defer wait.Done()
			for i := range work {
				roots[i] = classify(resultsRoot, entries[i], now)
			}
		}()
	}
	for i := range entries {
		work <- i
	}
	close(work)
	wait.Wait()

	known := map[string]bool{}
	byTarget := map[string][]int{}
	for i := range roots {
		root := &roots[i]
		known[root.ID] = true
		report.TotalBytes += root.Bytes
		switch {
		case root.Reason != "":
			// Unrecognized or incomplete: never a candidate.
		case pins[root.ID]:
			root.Reason = ReasonPinned
		default:
			byTarget[root.Target] = append(byTarget[root.Target], i)
		}
	}
	for name := range pins {
		if !known[name] {
			report.UnknownPins++
		}
	}
	var candidates []int
	for _, indices := range byTarget {
		sort.Slice(indices, func(a, b int) bool { return newer(roots[indices[a]], roots[indices[b]]) })
		for position, index := range indices {
			if position < policy.MinimumRecentPerTarget {
				roots[index].Reason = ReasonRecent
			} else {
				candidates = append(candidates, index)
			}
		}
	}
	// Oldest first: age removes what is past the limit, and the budget then
	// removes the oldest of the rest until the total fits.
	sort.Slice(candidates, func(a, b int) bool { return newer(roots[candidates[b]], roots[candidates[a]]) })
	remaining := report.TotalBytes
	for _, index := range candidates {
		root := &roots[index]
		switch {
		case root.AgeDays > policy.MaximumAgeDays:
			root.Decision, root.Reason = DecisionRemove, ReasonAge
		case remaining > policy.MaximumTotalBytes:
			root.Decision, root.Reason = DecisionRemove, ReasonBudget
		default:
			root.Reason = ReasonWithinPolicy
			continue
		}
		remaining -= root.Bytes
		report.RemoveBytes += root.Bytes
		report.RemoveRoots++
	}
	if remaining > policy.MaximumTotalBytes {
		report.OverBudgetBy = remaining - policy.MaximumTotalBytes
	}
	for i := range roots {
		if roots[i].Decision == "" {
			roots[i].Decision = DecisionKeep
		}
	}
	slices.SortFunc(roots, func(a, b Root) int { return strings.Compare(a.ID, b.ID) })
	report.Roots = roots
	return report, nil
}

// newer orders roots by time, newest first, then by name.
func newer(a, b Root) bool {
	if !a.when.Equal(b.when) {
		return a.when.After(b.when)
	}
	return a.ID > b.ID
}

// classify proves what one entry of the results root is, and sizes it.
func classify(resultsRoot string, entry fs.DirEntry, now time.Time) Root {
	root := Root{ID: entry.Name(), Kind: "unrecognized", Reason: ReasonUnrecognized, when: now}
	path := filepath.Join(resultsRoot, entry.Name())
	info, err := os.Lstat(path)
	if err != nil {
		return root
	}
	root.when = info.ModTime()
	root.Bytes = info.Size()
	if !info.IsDir() || !rootName.MatchString(root.ID) {
		root.AgeDays = ageDays(now, root.when)
		return root
	}
	root.Bytes = treeBytes(path)
	if manifest, ok := readManifest(path, root.ID); ok {
		root.Kind, root.Target, root.Reason = "run", manifest.Target, ""
		if started, err := time.Parse(time.RFC3339Nano, manifest.StartedAt); err == nil {
			root.when = started
		}
		// A run is finished once its summary and cleanup results are published.
		if !regular(filepath.Join(path, "run-summary.json")) || !regular(filepath.Join(path, "cleanup-results.json")) {
			root.Reason = ReasonIncomplete
		}
	} else if target, ok := toolRun(path); ok {
		root.Kind, root.Target, root.Reason = "tool", target, ""
	}
	root.AgeDays = ageDays(now, root.when)
	return root
}

func ageDays(now, when time.Time) int {
	if when.After(now) {
		return 0
	}
	return int(now.Sub(when) / (24 * time.Hour))
}

type manifest struct {
	SchemaID  string `json:"schema_id"`
	RunID     string `json:"run_id"`
	Target    string `json:"target"`
	StartedAt string `json:"started_at"`
}

// readManifest proves a graph run root: its manifest names the directory.
func readManifest(path, id string) (manifest, bool) {
	var document manifest
	data, err := readBounded(filepath.Join(path, "run-manifest.json"))
	if err != nil || json.Unmarshal(data, &document) != nil {
		return document, false
	}
	if !strings.HasPrefix(document.SchemaID, "cartulary.harness_run_manifest.") || document.RunID != id || document.Target == "" {
		return document, false
	}
	return document, true
}

// toolRun proves a tool run root: a child directory holds a tool-run summary.
// The first such child, by name, is the target.
func toolRun(path string) (string, bool) {
	entries, err := os.ReadDir(path)
	if err != nil {
		return "", false
	}
	for _, entry := range entries {
		if entry.IsDir() && regular(filepath.Join(path, entry.Name(), "tool-run-summary.json")) {
			return entry.Name(), true
		}
	}
	return "", false
}

func regular(path string) bool {
	info, err := os.Lstat(path)
	return err == nil && info.Mode().IsRegular()
}

// treeBytes sums the regular files beneath path without following links.
func treeBytes(path string) int64 {
	var total int64
	_ = filepath.WalkDir(path, func(_ string, entry fs.DirEntry, err error) error {
		if err != nil {
			return nil
		}
		if entry.Type().IsRegular() {
			if info, err := entry.Info(); err == nil {
				total += info.Size()
			}
		}
		return nil
	})
	return total
}

// Apply removes the roots report decided to remove, after proving again that
// each is still the finished result root the plan saw. It stops at the first
// root it cannot remove.
func Apply(resultsRoot string, report *Report, now time.Time) error {
	for i := range report.Roots {
		planned := &report.Roots[i]
		if planned.Decision != DecisionRemove {
			continue
		}
		entry, err := os.Lstat(filepath.Join(resultsRoot, planned.ID))
		if err != nil {
			return fmt.Errorf("retention: %s: %w", planned.ID, err)
		}
		current := classify(resultsRoot, fs.FileInfoToDirEntry(entry), now)
		if current.Kind != planned.Kind || current.Target != planned.Target || current.Reason != "" {
			return fmt.Errorf("retention: %s changed since it was planned; nothing more was removed", planned.ID)
		}
		if err := removeTree(filepath.Join(resultsRoot, planned.ID)); err != nil {
			return fmt.Errorf("retention: %s: %w", planned.ID, err)
		}
	}
	report.Applied = true
	return nil
}

// removeTree removes a result root. Retained fixture copies are read-only, so
// directories are made writable first; links are never followed.
func removeTree(path string) error {
	err := filepath.WalkDir(path, func(current string, entry fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if entry.IsDir() {
			return os.Chmod(current, 0o700)
		}
		return nil
	})
	if err != nil {
		return err
	}
	return os.RemoveAll(path)
}

func readBounded(path string) ([]byte, error) {
	info, err := os.Lstat(path)
	if err != nil {
		return nil, err
	}
	if !info.Mode().IsRegular() || info.Size() > maxInputBytes {
		return nil, errors.New("not a bounded regular file")
	}
	return os.ReadFile(path)
}
