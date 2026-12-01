//go:build linux

package harnessruntime

import (
	"fmt"
	"os"
	"strconv"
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

// AffectedInvocation plans the invocation as PlanInvocation does and reports
// the units a change affects (TH-HARNESS-REQ-880): the paths changesFile
// lists, or the working tree's difference from HEAD. Nothing is executed or
// published, and no cache record is read.
func AffectedInvocation(root string, args, environment []string, changesFile string) (*harnessplan.AffectedReport, error) {
	set, err := harnessplan.AffectedRequest{ChangesFile: changesFile}.ChangeSet(root)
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
	report, err := plan.Affected(target, set)
	if err != nil {
		return nil, plannerFailure(err)
	}
	return &report, nil
}

// ImpactChanges names the change-sets of a cache-impact report: the paths
// listed in PathsFile, the first-parent commits of Range, the commits that
// hold the last Window product change-sets, or, when all are empty, the
// working tree's difference from HEAD.
type ImpactChanges struct {
	PathsFile, Range, Window string
}

// ImpactInvocation plans the invocation as PlanInvocation does and reports
// which cache-eligible units each change-set would re-run, what owns the
// units it reaches, and what each candidate kind would re-run (G112).
// Nothing is executed or published, and no cache record is read.
func ImpactInvocation(root string, args, environment []string, changes ImpactChanges) (*harnessplan.ImpactReport, error) {
	given := 0
	for _, value := range []string{changes.PathsFile, changes.Range, changes.Window} {
		if value != "" {
			given++
		}
	}
	if given > 1 {
		return nil, plannerFailure(fmt.Errorf("%w: INPUT, RANGE and WINDOW are alternatives", harnessplan.ErrSelection))
	}
	wanted := 0
	if changes.Window != "" {
		count, err := strconv.Atoi(changes.Window)
		if err != nil || count < 1 || count > 500 || strconv.Itoa(count) != changes.Window {
			return nil, plannerFailure(fmt.Errorf("%w: WINDOW must be a count of product change-sets from 1 to 500", harnessplan.ErrSelection))
		}
		wanted = count
	}
	var sets []harnessplan.ChangeSet
	var err error
	switch {
	case changes.PathsFile != "":
		var set harnessplan.ChangeSet
		set, err = harnessplan.FileChangeSet(root, changes.PathsFile)
		sets = []harnessplan.ChangeSet{set}
	case changes.Range != "":
		sets, err = harnessplan.RangeChangeSets(root, changes.Range)
	case wanted != 0:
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
	analysis, err := plan.Analyze()
	if err != nil {
		return nil, plannerFailure(err)
	}
	if wanted != 0 {
		report, err := plan.ImpactWindow(root, target, wanted, analysis)
		if err != nil {
			return nil, plannerFailure(err)
		}
		return &report, nil
	}
	report := plan.Impact(target, sets, analysis)
	return &report, nil
}
