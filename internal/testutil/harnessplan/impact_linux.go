//go:build linux

package harnessplan

import (
	"fmt"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
)

// impactCommitLimit bounds the commits one revision range replays.
const impactCommitLimit = 500

// revisionRange accepts one revision or <revision>..<revision>. A revision
// starts with a letter or digit, so it can never be read as a Git option.
var revisionRange = regexp.MustCompile(`^[A-Za-z0-9][A-Za-z0-9._/^~@{}-]*(\.\.[A-Za-z0-9][A-Za-z0-9._/^~@{}-]*)?$`)

// WorktreeChangeSet is the checkout's difference from HEAD: staged and
// unstaged changes to tracked files, deletions, and untracked files Git does
// not ignore.
func WorktreeChangeSet(root string) (ChangeSet, error) {
	status, err := git(root, "status", "--porcelain=v1", "-z", "--untracked-files=all", "--no-renames")
	if err != nil {
		return ChangeSet{}, fmt.Errorf("%w: cache impact: cannot read working tree changes: %v", ErrPlan, err)
	}
	set := ChangeSet{Label: "worktree"}
	for _, entry := range strings.Split(string(status), "\x00") {
		// Each entry is two status letters, a space and the path.
		if len(entry) > 3 {
			set.Paths = append(set.Paths, entry[3:])
		}
	}
	return set, nil
}

// RangeChangeSets returns one change-set for each first-parent commit of a
// revision range, oldest first: the paths the commit changed against its first
// parent. A single revision names that one commit.
func RangeChangeSets(root, revisions string) ([]ChangeSet, error) {
	if !revisionRange.MatchString(revisions) || strings.Count(revisions, "..") > 1 || strings.Contains(revisions, "...") {
		return nil, fmt.Errorf("%w: RANGE must be a revision or <revision>..<revision>", ErrSelection)
	}
	limit := impactCommitLimit + 1
	if !strings.Contains(revisions, "..") {
		limit = 1
	}
	listing, err := git(root, "rev-list", "--reverse", "--first-parent", "--parents", fmt.Sprintf("--max-count=%d", limit), "--end-of-options", revisions)
	if err != nil {
		return nil, fmt.Errorf("%w: RANGE names no commits: %v", ErrSelection, err)
	}
	// Each line is a commit followed by its parents.
	var commits [][]string
	for _, line := range strings.Split(string(listing), "\n") {
		if fields := strings.Fields(line); len(fields) != 0 {
			commits = append(commits, fields)
		}
	}
	if len(commits) > impactCommitLimit {
		return nil, fmt.Errorf("%w: RANGE holds more than %d commits", ErrSelection, impactCommitLimit)
	}
	sets := make([]ChangeSet, 0, len(commits))
	for _, commit := range commits {
		set, err := commitChangeSet(root, commit)
		if err != nil {
			return nil, err
		}
		sets = append(sets, set)
	}
	return sets, nil
}

// commitChangeSet is the paths a commit changed against its first parent;
// commit is the commit followed by its parents.
func commitChangeSet(root string, commit []string) (ChangeSet, error) {
	args := []string{"diff-tree", "-r", "--no-commit-id", "--name-only", "-z"}
	if len(commit) > 1 {
		args = append(args, commit[1], commit[0])
	} else {
		args = append(args, "--root", commit[0])
	}
	names, err := git(root, args...)
	if err != nil {
		return ChangeSet{}, fmt.Errorf("%w: cache impact: cannot read commit %s: %v", ErrPlan, commit[0], err)
	}
	set := ChangeSet{Label: commit[0][:min(len(commit[0]), 9)]}
	for _, name := range strings.Split(string(names), "\x00") {
		if name != "" {
			set.Paths = append(set.Paths, name)
		}
	}
	return set, nil
}

// impactWindowLimit bounds the commits a window reads.
const impactWindowLimit = 2000

// ImpactWindow reports the first-parent commits back from HEAD that hold the
// last wanted product change-sets (D88), however many commits that is, up to
// impactWindowLimit, oldest first. The summary's product distribution is the
// everyday metric.
func (plan *Plan) ImpactWindow(root, target string, wanted int, analysis *ImpactAnalysis) (ImpactReport, error) {
	if wanted < 1 {
		return ImpactReport{}, fmt.Errorf("%w: WINDOW must be a positive count of product change-sets", ErrSelection)
	}
	listing, err := git(root, "rev-list", "--first-parent", "--parents", fmt.Sprintf("--max-count=%d", impactWindowLimit), "HEAD")
	if err != nil {
		return ImpactReport{}, fmt.Errorf("%w: cache impact: cannot list history: %v", ErrPlan, err)
	}
	index := plan.impactIndex(analysis)
	report := index.header(target)
	window := &ImpactWindow{}
	var sets []ChangeSetImpact
	for _, line := range strings.Split(string(listing), "\n") {
		commit := strings.Fields(line)
		if len(commit) == 0 {
			continue
		}
		set, err := commitChangeSet(root, commit)
		if err != nil {
			return ImpactReport{}, err
		}
		impact := index.changeSet(set)
		sets = append(sets, impact)
		if impact.Class == ClassProduct {
			if window.ProductChangeSets++; window.ProductChangeSets == wanted {
				break
			}
		}
	}
	slices.Reverse(sets)
	window.Commits, window.LimitReached = len(sets), window.ProductChangeSets < wanted
	report.Window, report.ChangeSets = window, sets
	if report.ChangeSets == nil {
		report.ChangeSets = []ChangeSetImpact{}
	}
	report.Summary = index.summarize(report.ChangeSets)
	return report, nil
}

// FileChangeSet reads a change-set from a file of repository-relative paths,
// one to a line. Blank lines and lines that start with # are ignored.
func FileChangeSet(root, file string) (ChangeSet, error) {
	paths, err := pathLines(root, "INPUT", file)
	if err != nil {
		return ChangeSet{}, err
	}
	return ChangeSet{Label: "paths", Paths: paths}, nil
}

// pathLines reads the file of paths an input names, one to a line. Blank
// lines and lines that start with # are ignored.
func pathLines(root, input, file string) ([]string, error) {
	if !filepath.IsAbs(file) {
		file = filepath.Join(root, file)
	}
	data, err := readBounded(file)
	if err != nil {
		return nil, fmt.Errorf("%w: %s must name a bounded regular file of paths: %v", ErrSelection, input, err)
	}
	var paths []string
	for _, line := range strings.Split(string(data), "\n") {
		if line = strings.TrimSpace(line); line != "" && !strings.HasPrefix(line, "#") {
			paths = append(paths, line)
		}
	}
	return paths, nil
}
