//go:build linux

package harnessruntime

import (
	"fmt"
	"os"
	"strings"
	"time"

	"github.com/JochiRaider/cartulary/internal/testutil/harnessplan"
)

// prepare plans the invocation with the Go planner inside the runtime. The
// runtime's own instrumentation mode, and the cache mode an accounted run
// imposes, take precedence over the command's inputs. It performs no unit,
// fixture, retained-publication or cache transaction.
func prepare(root string, args []string, environment map[string]string, mode, imposedCacheMode string, suppressed []harnessplan.Directive) (*Plan, error) {
	request, err := planRequest(args, environment)
	if err != nil {
		return nil, plannerFailure(fmt.Errorf("%w: %v", harnessplan.ErrSelection, err))
	}
	request.InstrumentationMode, request.CacheMode, request.SuppressedReads = mode, imposedCacheMode, suppressed
	source, err := harnessplan.Prepare(root, request, time.Now(), os.Getpid())
	if err != nil {
		return nil, plannerFailure(err)
	}
	return adoptPlan(source)
}

// PlanInvocation plans the invocation the runtime would execute for graph
// arguments args under environment, without executing or publishing
// anything. A rejection carries the closed preparation diagnostic.
func PlanInvocation(root string, args, environment []string) (*harnessplan.Plan, error) {
	env := make(map[string]string, len(environment))
	for _, entry := range environment {
		if name, value, ok := strings.Cut(entry, "="); ok {
			env[name] = value
		}
	}
	request, err := planRequest(args, env)
	if err != nil {
		return nil, plannerFailure(fmt.Errorf("%w: %v", harnessplan.ErrSelection, err))
	}
	plan, err := harnessplan.Prepare(root, request, time.Now(), os.Getpid())
	if err != nil {
		return nil, plannerFailure(err)
	}
	return plan, nil
}

// ImpactInvocation plans the invocation as PlanInvocation does and reports
// which cache-eligible units each change-set would re-run. The change-sets are
// the paths listed in pathsFile, the first-parent commits of revisions, or,
// when both are empty, the working tree's difference from HEAD. Nothing is
// executed or published, and no cache record is read.
func ImpactInvocation(root string, args, environment []string, pathsFile, revisions string) (*harnessplan.ImpactReport, error) {
	if pathsFile != "" && revisions != "" {
		return nil, plannerFailure(fmt.Errorf("%w: INPUT and RANGE are alternatives", harnessplan.ErrSelection))
	}
	var sets []harnessplan.ChangeSet
	var err error
	switch {
	case pathsFile != "":
		var set harnessplan.ChangeSet
		set, err = harnessplan.FileChangeSet(root, pathsFile)
		sets = []harnessplan.ChangeSet{set}
	case revisions != "":
		sets, err = harnessplan.RangeChangeSets(root, revisions)
	default:
		var set harnessplan.ChangeSet
		set, err = harnessplan.WorktreeChangeSet(root)
		sets = []harnessplan.ChangeSet{set}
	}
	if err != nil {
		return nil, plannerFailure(err)
	}
	plan, err := PlanInvocation(root, args, environment)
	if err != nil {
		return nil, err
	}
	target := ""
	for i := 0; i+1 < len(args); i++ {
		if args[i] == "--target" {
			target = args[i+1]
		}
	}
	report := plan.Impact(target, sets)
	return &report, nil
}
