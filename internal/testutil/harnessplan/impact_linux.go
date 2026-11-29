//go:build linux

package harnessplan

import (
	"fmt"
	"path/filepath"
	"regexp"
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
		args := []string{"diff-tree", "-r", "--no-commit-id", "--name-only", "-z"}
		if len(commit) > 1 {
			args = append(args, commit[1], commit[0])
		} else {
			args = append(args, "--root", commit[0])
		}
		names, err := git(root, args...)
		if err != nil {
			return nil, fmt.Errorf("%w: cache impact: cannot read commit %s: %v", ErrPlan, commit[0], err)
		}
		set := ChangeSet{Label: commit[0][:min(len(commit[0]), 9)]}
		for _, name := range strings.Split(string(names), "\x00") {
			if name != "" {
				set.Paths = append(set.Paths, name)
			}
		}
		sets = append(sets, set)
	}
	return sets, nil
}

// FileChangeSet reads a change-set from a file of repository-relative paths,
// one to a line. Blank lines and lines that start with # are ignored.
func FileChangeSet(root, file string) (ChangeSet, error) {
	if !filepath.IsAbs(file) {
		file = filepath.Join(root, file)
	}
	data, err := readBounded(file)
	if err != nil {
		return ChangeSet{}, fmt.Errorf("%w: INPUT must name a bounded regular file of paths: %v", ErrSelection, err)
	}
	set := ChangeSet{Label: "paths"}
	for _, line := range strings.Split(string(data), "\n") {
		if line = strings.TrimSpace(line); line != "" && !strings.HasPrefix(line, "#") {
			set.Paths = append(set.Paths, line)
		}
	}
	return set, nil
}
