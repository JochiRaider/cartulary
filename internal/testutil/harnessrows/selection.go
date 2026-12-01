package harnessrows

import (
	"regexp"
	"slices"
	"strings"
)

// RunPattern is the go test -run pattern that selects exactly the named
// top-level tests (TH-HARNESS-REQ-872).
func RunPattern(tests []string) string {
	quoted := slices.Clone(tests)
	slices.Sort(quoted)
	quoted = slices.Compact(quoted)
	for i, test := range quoted {
		quoted[i] = regexp.QuoteMeta(test)
	}
	return "^(?:" + strings.Join(quoted, "|") + ")$"
}

// SelectTests returns a go test command's arguments with its -run pattern
// selecting exactly tests: what the command is with only those tests'
// rows. The planner keys a row as the command that runs it alone, and the
// runtime runs a unit's rows whose records are missing (G115); both narrow
// the command here. ok is false when the arguments hold no single -run
// pattern or no test is named.
func SelectTests(args []string, tests []string) (narrowed []string, ok bool) {
	at := -1
	for i, argument := range args {
		if argument != "-run" {
			continue
		}
		if at >= 0 || i+1 >= len(args) {
			return nil, false
		}
		at = i + 1
	}
	if at < 0 || len(tests) == 0 {
		return nil, false
	}
	narrowed = slices.Clone(args)
	narrowed[at] = RunPattern(tests)
	return narrowed, true
}
