package harnessplan

import (
	"encoding/json"
	"fmt"
	"maps"
	"path"
	"slices"
	"strings"

	"github.com/JochiRaider/cartulary/internal/testutil/schemaids/harnessaffectedset"
)

// The affected set of a change (TH-HARNESS-REQ-880, G130). Every unit has a
// selection closure, separate from whether its result may be reused: what
// its result depends on, as far as the planner can follow it. A change
// affects a unit when a path it changed is in that closure; a unit whose
// closure cannot be followed is always affected. Selection never changes a
// key or what a unit may read.

// AffectedSchema identifies an affected-set report.
var AffectedSchema = harnessaffectedset.ID

// The reasons a unit is affected by every change.
const (
	// alwaysHostState is a unit with a row whose outcome depends on the
	// host or the clock.
	alwaysHostState = "host_state"
	// alwaysShellCommand is an operation that runs a shell script, whose
	// reads the planner cannot follow.
	alwaysShellCommand = "shell_command"
	// alwaysCommandUnknown is an operation whose command names no
	// repository module the planner can follow.
	alwaysCommandUnknown = "command_unknown"
	// alwaysClosureUnknown is a unit whose closure the planner cannot
	// follow: a computed import or an unresolvable module.
	alwaysClosureUnknown = "closure_unknown"
)

// affectedPathLimit bounds the changed paths a report names for one unit.
const affectedPathLimit = 8

// AffectedReport is the affected set of one change for one target.
type AffectedReport struct {
	SchemaID    string          `json:"schema_id"`
	Target      string          `json:"target"`
	GraphDigest string          `json:"graph_digest"`
	ChangeSet   AffectedChanges `json:"change_set"`
	// Units counts the target's units; AffectedUnits those the change
	// affects, AlwaysUnits those among them affected by every change.
	Units         int `json:"units"`
	AffectedUnits int `json:"affected_units"`
	AlwaysUnits   int `json:"always_units"`
	// Rows and Operations count what a run of the affected set selects.
	Rows            int   `json:"rows"`
	Operations      int   `json:"operations"`
	EstimatedWorkMS int64 `json:"estimated_work_ms"`
	// Affected are the affected units in the target's order.
	Affected []AffectedUnit `json:"affected"`
}

// AffectedChanges describes the change: where its paths came from, how many
// there are, and how many name nothing in the source snapshot (deleted or
// ignored files).
type AffectedChanges struct {
	Label        string `json:"label"`
	Paths        int    `json:"paths"`
	OutsidePaths int    `json:"outside_paths"`
}

// AffectedUnit is one affected unit: the rows a change reaches, the
// operation it runs, why it is always affected if it is, and the first
// changed paths its closure holds.
type AffectedUnit struct {
	UnitID          string   `json:"unit_id"`
	OwnerID         string   `json:"owner_id"`
	Operation       *string  `json:"operation"`
	Always          *string  `json:"always"`
	Rows            []string `json:"rows"`
	Paths           []string `json:"paths"`
	EstimatedWorkMS int64    `json:"estimated_work_ms"`
}

// selectionPart is part of a unit a change can reach on its own: an item,
// a Vitest file or the whole unit, with the rows it covers.
type selectionPart struct {
	rows    []string
	closure closure
}

// changedSource is a change as the snapshot sees it: the indices of the
// files it changed, and the directories of the paths it changed that name
// no file, whose listings it changed.
type changedSource struct {
	indices map[int]bool
	removed map[string]bool
	changes AffectedChanges
}

func newChangedSource(source []SourceInput, set ChangeSet) changedSource {
	changed := changedSource{indices: map[int]bool{}, removed: map[string]bool{}, changes: AffectedChanges{Label: set.Label}}
	for _, entry := range cleanPaths(set.Paths) {
		changed.changes.Paths++
		indices := sourceIndices(source, entry)
		if len(indices) == 0 {
			changed.changes.OutsidePaths++
			changed.removed[path.Dir(entry)] = true
			continue
		}
		for _, index := range indices {
			changed.indices[index] = true
		}
	}
	return changed
}

// holds returns the changed paths a closure holds, at most limit of them: a
// changed file, or a file beside a path the change removed.
func (c changedSource) holds(source []SourceInput, found closure, limit int) []string {
	var paths []string
	for _, index := range found.indices {
		if c.indices[index] || len(c.removed) != 0 && c.removed[path.Dir(source[index].Path)] {
			if paths = append(paths, source[index].Path); len(paths) == limit {
				break
			}
		}
	}
	return paths
}

// Affected reports the units of plan a change affects (REQ-880). The plan
// must carry its planning state, as a plan prepared for this report does.
func (plan *Plan) Affected(target string, set ChangeSet) (AffectedReport, error) {
	state := plan.planning
	if state == nil {
		return AffectedReport{}, fmt.Errorf("%w: the affected set needs the plan's planning state", ErrPlan)
	}
	p := newCachePlanner(state.root, state.in, plan.SourceInputs, state.context, state.memoize)
	defer p.save()
	report, err := p.affected(plan.Graph, newChangedSource(plan.SourceInputs, set))
	report.Target = target
	return report, err
}

// affectedSelection selects the rows and operations of an aggregate that a
// change affects: what a run of the affected set runs, in the aggregate's
// own configuration.
func (in *Inputs) affectedSelection(root string, request AffectedRequest, options Options, source SourceSnapshot, context CacheContext) (Selection, error) {
	selection, err := in.aggregateSelection(request.Aggregate)
	if err != nil {
		return Selection{}, err
	}
	options.GoShuffleSeed = ""
	graph, err := Compile(in, selection, options)
	if err != nil {
		return Selection{}, err
	}
	set, err := request.ChangeSet(root)
	if err != nil {
		return Selection{}, err
	}
	p := newCachePlanner(root, in, source.Inputs, context, source.Memoized)
	defer p.save()
	report, err := p.affected(graph, newChangedSource(source.Inputs, set))
	if err != nil {
		return Selection{}, err
	}
	var rows, operations []string
	for _, unit := range report.Affected {
		rows = append(rows, unit.Rows...)
		if unit.Operation != nil {
			operations = append(operations, *unit.Operation)
		}
	}
	if len(rows)+len(operations) == 0 {
		return Selection{}, fmt.Errorf("%w: the change affects no work of %s", ErrSelection, request.Aggregate)
	}
	return Selection{Rows: dedupe(rows), Targets: dedupe(operations)}, nil
}

// AffectedRequest names an aggregate whose affected work a selection runs
// and the change: the paths a file lists, or the working tree's difference
// from HEAD.
type AffectedRequest struct {
	Aggregate   string
	ChangesFile string
}

// ChangeSet is the request's change.
func (request AffectedRequest) ChangeSet(root string) (ChangeSet, error) {
	if request.ChangesFile != "" {
		return FileChangeSet(root, request.ChangesFile)
	}
	return WorktreeChangeSet(root)
}

// affected is the affected set of a change over graph.
func (p *cachePlanner) affected(graph *Graph, changed changedSource) (AffectedReport, error) {
	report := AffectedReport{SchemaID: AffectedSchema, GraphDigest: graph.Digest, ChangeSet: changed.changes, Affected: []AffectedUnit{}}
	rows, operations := map[string]bool{}, 0
	for _, unit := range graph.Sorted() {
		report.Units++
		parts, always, err := p.selection(unit)
		if err != nil {
			return AffectedReport{}, fmt.Errorf("unit %s: %w", unit.ID, err)
		}
		entry := AffectedUnit{UnitID: unit.ID, OwnerID: unit.OwnerID, Rows: []string{}, Paths: []string{}, EstimatedWorkMS: unit.EstimatedWorkMS}
		if operation, ok := cutOperation(unit.ID); ok {
			entry.Operation = &operation
		}
		switch {
		case always != "":
			entry.Always = &always
			for _, binding := range unit.RowBindings {
				entry.Rows = append(entry.Rows, binding.RowID)
			}
		case parts == nil:
			continue
		default:
			for _, part := range parts {
				held := changed.holds(p.source, part.closure, affectedPathLimit)
				if len(held) == 0 {
					continue
				}
				entry.Rows = append(entry.Rows, part.rows...)
				for _, held := range held {
					if !slices.Contains(entry.Paths, held) && len(entry.Paths) < affectedPathLimit {
						entry.Paths = append(entry.Paths, held)
					}
				}
			}
			if len(entry.Paths) == 0 {
				continue
			}
		}
		entry.Rows = dedupe(entry.Rows)
		slices.Sort(entry.Rows)
		slices.Sort(entry.Paths)
		for _, row := range entry.Rows {
			rows[row] = true
		}
		if entry.Operation != nil {
			operations++
		}
		if entry.Always != nil {
			report.AlwaysUnits++
		}
		report.EstimatedWorkMS += entry.EstimatedWorkMS
		report.Affected = append(report.Affected, entry)
	}
	report.AffectedUnits, report.Rows, report.Operations = len(report.Affected), len(rows), operations
	return report, nil
}

// selection is a unit's selection closure, in parts, or why every change
// affects it. A unit that only produces what other units need (an artifact
// or a finalizer) has neither: it runs when a selected unit needs it.
func (p *cachePlanner) selection(unit *Unit) ([]selectionPart, string, error) {
	if slices.Contains(p.in.exceptionReasons(unit), reasonHostState) {
		return nil, alwaysHostState, nil
	}
	runner := ""
	if len(unit.RowBindings) != 0 {
		runner = unit.RowBindings[0].Runner
	}
	if unit.CachePolicy != "none" {
		fact, found, err := p.fact(unit)
		if err != nil {
			return nil, "", err
		}
		if fact.Eligible {
			parts := make([]selectionPart, 0, len(fact.Items))
			for _, item := range fact.Items {
				held := found
				if item.DependencyDigest != found.digest {
					held = p.itemClosures[item.DependencyDigest]
				}
				parts = append(parts, selectionPart{rows: item.RowIDs, closure: held})
			}
			return parts, "", nil
		}
	}
	switch {
	case strings.HasPrefix(unit.ID, "browser_group:"):
		found, err := p.cohortOf(unit)
		if err != nil {
			return nil, "", err
		}
		if found.digest == "" {
			return nil, alwaysClosureUnknown, nil
		}
		return []selectionPart{{rows: rowsOf(unit.RowBindings), closure: found}}, "", nil
	case runner == RunnerGo || runner == RunnerVitest:
		return p.rowSelection(unit, runner)
	case strings.HasPrefix(unit.ID, "operation:") && unit.Kind != "artifact":
		return p.operationSelection(unit)
	}
	return nil, "", nil
}

// rowSelection is the selection closure of a Go or Vitest unit no record
// keeps: a Go unit's closure, or each Vitest file's import graph, falling
// back to its unit's closure.
func (p *cachePlanner) rowSelection(unit *Unit, runner string) ([]selectionPart, string, error) {
	profile := p.profileFor(runner)
	if profile == nil {
		return nil, alwaysClosureUnknown, nil
	}
	whole, err := p.closure(profile, unit)
	if err != nil {
		return nil, "", err
	}
	if runner == RunnerGo {
		return []selectionPart{{rows: rowsOf(unit.RowBindings), closure: whole}}, "", nil
	}
	files := map[string][]RowBinding{}
	for _, binding := range unit.RowBindings {
		files[binding.File] = append(files[binding.File], binding)
	}
	var parts []selectionPart
	for _, file := range slices.Sorted(maps.Keys(files)) {
		single := *unit
		single.RowBindings = files[file]
		found, err := p.fileClosure(profile, &single, file)
		if err != nil {
			return nil, "", err
		}
		if found.digest == "" {
			found = whole
		}
		parts = append(parts, selectionPart{rows: rowsOf(files[file]), closure: found})
	}
	return parts, "", nil
}

// operationExecution is what selection reads of an operation's authored
// execution.
type operationExecution struct {
	Type          string            `json:"type"`
	Command       []string          `json:"command"`
	Env           map[string]string `json:"env"`
	Prerequisites []string          `json:"prerequisites"`
}

// operationSelection is the selection closure of an operation no record
// keeps: the Node modules its command, environment and prerequisites name,
// each with its module closure, and the other repository files they name. A
// shell command, or a command that names no module, is always affected.
func (p *cachePlanner) operationSelection(unit *Unit) ([]selectionPart, string, error) {
	operation, _ := cutOperation(unit.ID)
	var execution operationExecution
	if err := json.Unmarshal(p.in.Owner.Operations[operation].Execution, &execution); err != nil {
		return nil, "", fmt.Errorf("operation %s: %w", operation, err)
	}
	command := execution.Command
	// An env prefix sets variables and clears others; the program follows.
	if len(command) != 0 && command[0] == "env" {
		command = command[1:]
		for len(command) != 0 && (strings.Contains(command[0], "=") || strings.HasPrefix(command[0], "-")) {
			if command[0] == "-u" && len(command) > 1 {
				command = command[1:]
			}
			command = command[1:]
		}
	}
	if len(command) == 0 {
		return nil, alwaysCommandUnknown, nil
	}
	program := command[0]
	switch {
	case program == "bash" || program == "sh" || strings.HasSuffix(program, ".sh"):
		return nil, alwaysShellCommand, nil
	case program != "$(NODE_BIN)" && program != "node":
		return nil, alwaysCommandUnknown, nil
	}
	named := slices.Concat(command[1:], execution.Prerequisites, slices.Sorted(maps.Values(execution.Env)))
	set, modules := p.newMembers(0), 0
	from := p.origin(OriginRunner, operation, "")
	for _, token := range named {
		candidate := strings.TrimPrefix(strings.Trim(token, `"'`), "./")
		if !safeRelative(candidate) || strings.Contains(candidate, "$(") {
			continue
		}
		if index, ok := p.index(candidate); ok && p.source[index].Kind == "file" && nodeModule(candidate) {
			reach, err := p.moduleClosure(candidate, p.externalImports())
			if err != nil {
				return nil, alwaysClosureUnknown, nil
			}
			set.merge(reach, from)
			modules++
			continue
		}
		p.under(candidate, set, from)
	}
	if modules == 0 {
		return nil, alwaysCommandUnknown, nil
	}
	return []selectionPart{{rows: rowsOf(unit.RowBindings), closure: p.digest("operation_command", map[string]any{"operation": operation}, set)}}, "", nil
}

// externalImports are the modules every registered profile declares may
// compute their imports.
func (p *cachePlanner) externalImports() []string {
	var externals []string
	for _, profile := range p.in.Cache.Profiles {
		if profile.UnitInputs != nil {
			externals = append(externals, profile.UnitInputs.RunnerExternalImports...)
		}
	}
	return dedupe(externals)
}

func rowsOf(bindings []RowBinding) []string {
	rows := make([]string, 0, len(bindings))
	for _, binding := range bindings {
		rows = append(rows, binding.RowID)
	}
	return rows
}
