package harnessplan

import (
	"encoding/json"
	"errors"
	"fmt"
	"path"
	"slices"
	"strings"

	"github.com/JochiRaider/cartulary/internal/testutil/gopackages"
)

// Candidate closures (G112). Whether a unit's result may be reused is one
// decision; what its result depends on is another. cache-impact sizes a
// change to the first before it is made, so it derives a closure for every
// unit kind, reused or not, and for the items inside a unit that is reused
// whole: what the unit would be keyed on if its kind were reusable. No
// candidate closure is a key, and planning a run computes none.

// The kinds of candidate.
const (
	// CandidateGoRows are the rows of every Go unit, each keyed on its own
	// package's closure: what records per row would re-run.
	CandidateGoRows = "go_rows"
	// CandidateVitestFiles are the files of every Vitest unit, each keyed on
	// its import graph: what records per file would re-run.
	CandidateVitestFiles = "vitest_files"
	// CandidateBrowserCohorts are browser groups, each keyed on its specs'
	// import graphs, the Playwright configuration, its runner, the binaries
	// and web build it serves, its fixtures and its services.
	CandidateBrowserCohorts = "browser_cohorts"
	// CandidateOperations are operations not reused today. Each names no
	// cache profile, so nothing declares what it reads, and it is fresh.
	CandidateOperations = "operations"
)

// CandidateKinds are the candidate kinds in report order.
var CandidateKinds = []string{CandidateGoRows, CandidateVitestFiles, CandidateBrowserCohorts, CandidateOperations}

// playwrightConfiguration is the configuration every browser group runs
// Playwright with; what it loads is declared beside it.
const playwrightConfiguration = "apps/web/playwright.config.ts"

// cohortRunnerPackages are the Go packages that start, reset and stop a
// browser group's stack: the cohort's result depends on them as a Go row's
// depends on the Go row runner.
var cohortRunnerPackages = []string{"internal/testutil/harnessfixtures"}

// browserLifecycleModule is what the fixture broker runs to start, reset and
// prove a browser stack; stackBinaries are the binaries every stack runs.
const browserLifecycleModule = "tools/harness/browser/fixture-lifecycle.mjs"

var stackBinaries = []string{"server-harness"}

// rendererProfilePath pins the renderer a browser cohort borrows.
const rendererProfilePath = "tools/frontend_visual_renderer_profile.json"

// CandidateUnit is one unit's candidate items.
type CandidateUnit struct {
	Kind   string `json:"kind"`
	UnitID string `json:"unit_id"`
	// OverheadMS is the unit's estimated work beyond its items': startup
	// and cleanup, paid when any item runs.
	OverheadMS int64           `json:"overhead_ms"`
	Items      []CandidateItem `json:"items"`
}

// CandidateItem is the smallest result a candidate could reuse: a Go row, a
// Vitest file, a browser cohort or an operation.
type CandidateItem struct {
	ID string `json:"id"`
	// Closure is the digest of the item's candidate closure, a key of
	// ImpactAnalysis.CandidateInputs; empty for an item that is never
	// reused, which every change re-runs.
	Closure string `json:"closure"`
	WorkMS  int64  `json:"work_ms"`
	// Fresh says why an item is never reused: a visual or measurement row,
	// or a closure the planner cannot follow.
	Fresh string `json:"fresh,omitempty"`
}

// ImpactAnalysis is what cache-impact knows beyond a plan's own closures. A
// plan prepared for a run carries none; Analyze computes it from the
// plan's planning state.
type ImpactAnalysis struct {
	// Contributors are, for each eligible unit's closure and each closure of
	// an item keyed apart from its unit, by dependency digest, the
	// origins beyond the first of every member more than one contributor
	// brought, by the member's snapshot index.
	Contributors map[string]map[int][]Origin
	// Candidates are the candidate items of every unit, in unit order.
	Candidates []CandidateUnit
	// CandidateInputs are candidate closures' snapshot indices, by digest.
	CandidateInputs map[string][]int
	// Product names the units a product owner owns: a unit with a row whose
	// owner is not the harness's, or an operation a product owner owns.
	Product map[string]bool
}

// Analyze computes a plan's impact analysis: every contributor of each
// eligible closure, the candidate closures of every unit, and which units a
// product owner owns. It recomputes the closures with a planner that tracks
// contributors and refuses a plan whose closures it does not reproduce.
func (plan *Plan) Analyze() (*ImpactAnalysis, error) {
	state := plan.planning
	if state == nil {
		return nil, fmt.Errorf("%w: cache impact needs the plan's planning state", ErrPlan)
	}
	p := newCachePlanner(state.root, state.in, plan.SourceInputs, state.context, state.memoize)
	p.track = true
	defer p.save()
	analysis := &ImpactAnalysis{Contributors: map[string]map[int][]Origin{}, CandidateInputs: map[string][]int{}, Product: map[string]bool{}}
	eligible, items := map[string]string{}, map[string][]CacheItem{}
	for _, fact := range plan.Cache {
		if fact.Eligible && fact.DependencyDigest != nil {
			eligible[fact.UnitID], items[fact.UnitID] = *fact.DependencyDigest, fact.Items
		}
	}
	for _, unit := range plan.Graph.Sorted() {
		analysis.Product[unit.ID] = p.productOwned(unit)
		fact, found, err := p.fact(unit)
		if err != nil {
			return nil, err
		}
		if want, ok := eligible[unit.ID]; ok {
			if !fact.Eligible || found.digest != want {
				return nil, fmt.Errorf("%w: cache impact: unit %s's closure differs from the plan's", ErrPlan, unit.ID)
			}
			if _, known := analysis.Contributors[found.digest]; !known && len(found.also) != 0 {
				analysis.Contributors[found.digest] = p.laterOrigins(found)
			}
			if !slices.EqualFunc(fact.Items, items[unit.ID], func(a, b CacheItem) bool { return a.ItemID == b.ItemID && a.DependencyDigest == b.DependencyDigest }) {
				return nil, fmt.Errorf("%w: cache impact: unit %s's items differ from the plan's", ErrPlan, unit.ID)
			}
			for _, item := range fact.Items {
				held, apart := p.itemClosures[item.DependencyDigest]
				if _, known := analysis.Contributors[item.DependencyDigest]; apart && !known && len(held.also) != 0 {
					analysis.Contributors[item.DependencyDigest] = p.laterOrigins(held)
				}
			}
		}
		candidate, err := p.candidate(unit, fact, found, analysis.CandidateInputs)
		if err != nil {
			return nil, fmt.Errorf("unit %s: %w", unit.ID, err)
		}
		if candidate != nil {
			analysis.Candidates = append(analysis.Candidates, *candidate)
		}
	}
	return analysis, nil
}

// laterOrigins converts a closure's later contributors to origins by
// snapshot index.
func (p *cachePlanner) laterOrigins(c closure) map[int][]Origin {
	later := make(map[int][]Origin, len(c.also))
	for position, ids := range c.also {
		for _, id := range ids {
			later[c.indices[position]] = append(later[c.indices[position]], p.origins[id])
		}
	}
	return later
}

// productOwned reports whether a product owner owns a unit: one of its rows,
// or, for a unit without rows, the unit itself.
func (p *cachePlanner) productOwned(unit *Unit) bool {
	product := func(owner string) bool {
		return owner != "" && owner != "harness" && !strings.HasPrefix(owner, "harness.")
	}
	if len(unit.RowBindings) == 0 {
		return product(unit.OwnerID)
	}
	return slices.ContainsFunc(unit.RowBindings, func(binding RowBinding) bool { return product(p.in.row(binding.RowID).OwnerID) })
}

// profileFor is the registered profile whose runner types hold runner.
func (p *cachePlanner) profileFor(runner string) *CacheProfile {
	for i := range p.in.Cache.Profiles {
		if slices.Contains(p.in.Cache.Profiles[i].RunnerTypes, runner) {
			return &p.in.Cache.Profiles[i]
		}
	}
	return nil
}

// candidate is a unit's candidate items, or nil for a unit of no candidate
// kind (a finalizer or a shell row). An eligible unit's rows and files are
// its cache items (G115), keyed on their own closures: its candidates are
// those items, so a candidate kind differs from today's reuse only for the
// units not reused.
func (p *cachePlanner) candidate(unit *Unit, fact CacheFact, found closure, inputs map[string][]int) (*CandidateUnit, error) {
	eligible := fact.Eligible
	keep := func(c closure) string {
		if _, known := inputs[c.digest]; !known {
			inputs[c.digest] = c.indices
		}
		return c.digest
	}
	runner := ""
	if len(unit.RowBindings) != 0 {
		runner = unit.RowBindings[0].Runner
	}
	switch {
	case strings.HasPrefix(unit.ID, "browser_group:"):
		return p.cohortCandidate(unit, keep)
	case runner == RunnerGo || runner == RunnerVitest:
		var keyed map[string]closure
		if eligible {
			keyed = map[string]closure{}
			for _, item := range fact.Items {
				keyed[item.ItemID] = found
				if item.DependencyDigest != found.digest {
					keyed[item.ItemID] = p.itemClosures[item.DependencyDigest]
				}
			}
		}
		return p.rowCandidates(unit, runner, keyed, keep)
	case strings.HasPrefix(unit.ID, "operation:") && !eligible:
		return operationCandidate(unit), nil
	}
	return nil, nil
}

// rowCandidates are a Go unit's rows, each keyed on its package's closure,
// or a Vitest unit's files, each keyed on its import graph; keyed holds an
// eligible unit's items by ID, each with the closure its key holds.
func (p *cachePlanner) rowCandidates(unit *Unit, runner string, keyed map[string]closure, keep func(closure) string) (*CandidateUnit, error) {
	profile := p.profileFor(runner)
	if profile == nil {
		return nil, fmt.Errorf("no cache profile runs %s rows", runner)
	}
	kind := CandidateGoRows
	if runner == RunnerVitest {
		kind = CandidateVitestFiles
	}
	candidate := &CandidateUnit{Kind: kind, UnitID: unit.ID, Items: []CandidateItem{}}
	groups := map[string][]RowBinding{}
	var order []string
	for _, binding := range unit.RowBindings {
		id := binding.RowID
		if runner == RunnerVitest {
			id = binding.File
		}
		if _, seen := groups[id]; !seen {
			order = append(order, id)
		}
		groups[id] = append(groups[id], binding)
	}
	var items int64
	for _, id := range order {
		item := CandidateItem{ID: id}
		for _, binding := range groups[id] {
			item.WorkMS += p.in.rowEstimate(p.in.row(binding.RowID))
		}
		items += item.WorkMS
		single := *unit
		single.RowBindings = groups[id]
		found, held := keyed[id]
		var err error
		switch {
		case held:
		case runner == RunnerGo:
			found, err = p.closure(profile, &single)
		default:
			found, err = p.fileClosure(profile, &single, id)
		}
		if err != nil {
			return nil, err
		}
		if found.digest == "" {
			item.Fresh = "closure_unknown"
		} else {
			item.Closure = keep(found)
		}
		candidate.Items = append(candidate.Items, item)
	}
	// The items share the unit's estimate after its runner's overhead, in
	// proportion to their own, so a unit whose every item re-runs costs what
	// the unit does.
	overhead, _ := p.in.runnerOverhead(runner)
	candidate.OverheadMS = min(max(overhead, 0), unit.EstimatedWorkMS)
	share := unit.EstimatedWorkMS - candidate.OverheadMS
	var given int64
	for i := range candidate.Items {
		if items > 0 {
			candidate.Items[i].WorkMS = candidate.Items[i].WorkMS * share / items
		} else {
			candidate.Items[i].WorkMS = share / int64(len(candidate.Items))
		}
		given += candidate.Items[i].WorkMS
	}
	if len(candidate.Items) != 0 {
		candidate.Items[0].WorkMS += share - given
	}
	return candidate, nil
}

// operationCandidate is an operation not reused today. What an operation
// reads is declared by the cache profile it names (G113); one that names
// none declares no inputs, so every change re-runs it.
func operationCandidate(unit *Unit) *CandidateUnit {
	operation := strings.TrimPrefix(unit.ID, "operation:")
	item := CandidateItem{ID: operation, WorkMS: unit.EstimatedWorkMS, Fresh: "no_declared_inputs"}
	return &CandidateUnit{Kind: CandidateOperations, UnitID: unit.ID, Items: []CandidateItem{item}}
}

// fileClosure is one Vitest file's closure (G115): its import graph, its
// snapshot file, the configuration of every workspace the graph enters, the
// row runner with what the runner reaches inside the workspaces, what the
// file's rows declare, and the package manager's manifests. It is the key of
// the file's record, and the runner holds the file to it. A graph the
// planner cannot follow gives no closure: the file is then keyed as its unit
// is.
func (p *cachePlanner) fileClosure(profile *CacheProfile, unit *Unit, file string) (closure, error) {
	needs := unitNeeds(p.in, unit)
	key := digest(map[string]any{"candidate": CandidateVitestFiles, "profile": profile.ProfileID, "file": file, "fixtures": needs.fixtures, "services": needs.services, "binaries": needs.binaries})
	if cached, ok := p.closures[key]; ok {
		return cached, nil
	}
	set := p.newMembers(0)
	from := p.origin(OriginImportGraph, file, "")
	graph, ok, err := p.importGraph([]string{file}, profile.UnitInputs.RunnerExternalImports, from, true)
	if err != nil || !ok {
		return closure{}, err
	}
	set.merge(graph, reached)
	// Vitest looks for a file's snapshot file beside it whether or not the
	// file asserts a snapshot, so the file's result depends on whether the
	// snapshot holds one.
	p.under(path.Join(path.Dir(file), "__snapshots__", path.Base(file)+".snap"), set, from)
	reach, ok, err := p.runnerReach(profile)
	if err != nil || !ok {
		return closure{}, err
	}
	set.merge(reach, reached)
	metadata := map[string]any{"file": file}
	if err := p.rowInputs(profile, needs, set, metadata); err != nil {
		return closure{}, err
	}
	for _, manifest := range []string{"package.json", "pnpm-lock.yaml", "pnpm-workspace.yaml"} {
		p.under(manifest, set, p.origin(OriginPackageManager, manifest, ""))
	}
	if index, ok := p.index(estimatesPath); ok {
		set.remove(index)
	}
	found := p.digest("typescript_files", metadata, set)
	p.closures[key] = found
	return found, nil
}

// runnerReach is a profile's runner closure and, for each of its modules
// inside a workspace, that module's import graph: the configuration and
// setup files every Vitest invocation loads import workspace code that the
// runner's own closure does not follow.
func (p *cachePlanner) runnerReach(profile *CacheProfile) (members, bool, error) {
	runner, err := p.runnerClosure(profile)
	if err != nil {
		return members{}, false, nil
	}
	set := p.newMembers(0)
	set.merge(runner, reached)
	var roots []string
	for index := range runner.first {
		if file := p.source[index].Path; nodeModule(file) && !testModule(file) {
			if _, inside := p.workspaceOf(file); inside {
				roots = append(roots, file)
			}
		}
	}
	slices.Sort(roots)
	if len(roots) == 0 {
		return set, true, nil
	}
	// The runner declares the configuration it loads.
	graph, ok, err := p.importGraph(roots, profile.UnitInputs.RunnerExternalImports, p.origin(OriginRunner, roots[0], ""), false)
	if err != nil || !ok {
		return members{}, ok, err
	}
	set.merge(graph, reached)
	return set, true, nil
}

// testModule reports whether a module is a test file, which is an item of
// its own and loads for no other file.
func testModule(file string) bool {
	base := path.Base(file)
	return strings.Contains(base, ".test.") || strings.Contains(base, ".spec.")
}

// unitNeeds are the fixture roots, services and runtime binaries of a unit's
// rows.
func unitNeeds(in *Inputs, unit *Unit) rowNeeds {
	var needs rowNeeds
	for _, binding := range unit.RowBindings {
		row := in.row(binding.RowID)
		needs.fixtures = append(needs.fixtures, row.FixtureInputRoots...)
		needs.services = append(needs.services, row.ServiceDependencies...)
		needs.binaries = append(needs.binaries, row.RuntimeBinaryIDs...)
	}
	needs.fixtures, needs.services, needs.binaries = dedupe(needs.fixtures), dedupe(needs.services), dedupe(needs.binaries)
	return needs
}

// cohortCandidate is a browser group keyed as a reusable cohort would be:
// the import graphs of its specs and of the Playwright configuration, the
// group runner's module closure, what its rows declare (the binaries they
// start, which hold the web assets the server embeds; fixtures; services),
// the web build its stage serves, and the package manager's manifests. A
// cohort with a visual or measurement row is never reused.
func (p *cachePlanner) cohortCandidate(unit *Unit, keep func(closure) string) (*CandidateUnit, error) {
	item := CandidateItem{ID: unit.ID, WorkMS: unit.EstimatedWorkMS}
	candidate := &CandidateUnit{Kind: CandidateBrowserCohorts, UnitID: unit.ID, Items: []CandidateItem{}}
	if p.cohortFresh(unit) {
		item.Fresh = "visual_or_measurement"
		candidate.Items = append(candidate.Items, item)
		return candidate, nil
	}
	found, err := p.cohortOf(unit)
	if err != nil {
		return nil, err
	}
	if found.digest == "" {
		item.Fresh = "closure_unknown"
	} else {
		item.Closure = keep(found)
	}
	candidate.Items = append(candidate.Items, item)
	return candidate, nil
}

// cohortFresh reports whether a browser group holds a visual or measurement
// row, which no cohort reuse may replay.
func (p *cachePlanner) cohortFresh(unit *Unit) bool {
	return slices.ContainsFunc(unit.RowBindings, func(binding RowBinding) bool {
		row := p.in.row(binding.RowID)
		return row.EvidenceClass == "visual" || row.EvidenceClass == "measurement" || strings.Contains(row.ResourceProfileID, "measurement")
	})
}

// cohortOf is a browser group's cohort closure: its specs and the web build
// its partition serves. An empty digest says the closure cannot be followed.
func (p *cachePlanner) cohortOf(unit *Unit) (closure, error) {
	var specs []string
	artifact := ""
	for _, binding := range unit.RowBindings {
		specs = append(specs, p.in.row(binding.RowID).Selector.File)
		for _, partition := range p.in.Browser.Partitions {
			if slices.Contains(partition.SelectedRowIDs, binding.RowID) && partition.FrontendArtifactID != "" {
				artifact = partition.FrontendArtifactID
			}
		}
	}
	// The registry's Playwright profile names the services a cohort's
	// stack uses; a registry without one is judged by the Go rows' profile.
	profile := p.profileFor(RunnerPlaywright)
	if profile == nil {
		profile = p.profileFor(RunnerGo)
	}
	if profile == nil {
		return closure{}, errors.New("no cache profile runs Go rows")
	}
	return p.cohortClosure(unit, profile, dedupe(specs), artifact)
}

func (p *cachePlanner) cohortClosure(unit *Unit, profile *CacheProfile, specs []string, artifact string) (closure, error) {
	set := p.newMembers(0)
	externals := profile.UnitInputs.RunnerExternalImports
	graph, ok, err := p.importGraph(append(slices.Clone(specs), playwrightConfiguration), externals, p.origin(OriginImportGraph, specs[0], ""), true)
	if err != nil || !ok {
		return closure{}, err
	}
	set.merge(graph, reached)
	runner, err := p.moduleClosure(browserGroupCLI, externals)
	if err != nil {
		if errors.Is(err, errDeclaration) {
			return closure{}, err
		}
		return closure{}, nil
	}
	set.merge(runner, p.origin(OriginRunner, browserGroupCLI, ""))
	// The stack a cohort attaches to is the broker's resident, which no row
	// declares: its server binary and the lifecycle the broker runs to start,
	// reset and prove it, with the scripts that lifecycle declares (G116).
	lifecycle, err := p.moduleClosure(browserLifecycleModule, externals)
	if err != nil {
		if errors.Is(err, errDeclaration) {
			return closure{}, err
		}
		return closure{}, nil
	}
	set.merge(lifecycle, p.origin(OriginRunner, browserLifecycleModule, ""))
	if _, err := p.binaryInputs(stackBinaries, set); err != nil {
		return closure{}, nil
	}
	stack, err := p.packages.Closure(gopackages.Variant{}, cohortRunnerPackages, false)
	if err != nil {
		return closure{}, nil
	}
	for directory, pkg := range stack {
		p.goFiles(pkg, set, p.origin(OriginRunner, directory, ""))
		p.moduleManifests(directory, set)
	}
	metadata := map[string]any{"specs": specs, "frontend_artifact": artifact}
	if err := p.rowInputs(profile, unitNeeds(p.in, unit), set, metadata); err != nil {
		return closure{}, err
	}
	if artifact != "" {
		inputs, err := p.webBundleInputs(artifact)
		if err != nil {
			return closure{}, err
		}
		for _, input := range inputs {
			p.under(input, set, p.origin(OriginRuntimeBinary, strings.TrimSuffix(input, "/"), ""))
		}
	}
	for _, manifest := range []string{"package.json", "pnpm-lock.yaml", "pnpm-workspace.yaml"} {
		p.under(manifest, set, p.origin(OriginPackageManager, manifest, ""))
	}
	// The renderer a cohort borrows is pinned, image and profile, in the
	// renderer profile; what it renders is in the web bundle above.
	p.under(rendererProfilePath, set, p.origin(OriginRunner, rendererProfilePath, ""))
	if index, ok := p.index(estimatesPath); ok {
		set.remove(index)
	}
	return p.digest(strategyBrowserCohort, metadata, set), nil
}

// webBundleInputs are the declared inputs of the web bundle that builds a
// frontend artifact: the producer whose mode is the artifact's ID.
func (p *cachePlanner) webBundleInputs(artifact string) ([]string, error) {
	text, err := p.text(producerRegistryPath)
	if err != nil {
		return nil, err
	}
	var registry struct {
		Producers []binaryProducer `json:"producers"`
	}
	if err := json.Unmarshal([]byte(text), &registry); err != nil {
		return nil, fmt.Errorf("%s: %w", producerRegistryPath, err)
	}
	for _, producer := range registry.Producers {
		if producer.Kind == "web_bundle" && producer.Mode == artifact {
			return producer.Inputs, nil
		}
	}
	return nil, fmt.Errorf("frontend artifact %s has no web bundle", artifact)
}

// knownWorkspaces reads the frontend workspaces once.
func (p *cachePlanner) knownWorkspaces() bool {
	if p.workspaces == nil {
		workspaces, err := p.readWorkspaces()
		if err != nil {
			return false
		}
		p.workspaces = workspaces
	}
	return true
}

// workspaceOf is the innermost workspace that holds a path.
func (p *cachePlanner) workspaceOf(file string) (workspace, bool) {
	if !p.knownWorkspaces() {
		return workspace{}, false
	}
	var found workspace
	held := false
	for _, candidate := range p.workspaces {
		if strings.HasPrefix(file, candidate.root+"/") && (!held || len(candidate.root) > len(found.root)) {
			found, held = candidate, true
		}
	}
	return found, held
}

// importGraph is the closure of the import graphs of entry modules (G112):
// each module, every module it reaches through a relative specifier, a
// workspace package it imports, a module a test replaces or loads beside its
// imports and a file it resolves against its own URL, what each declares it
// reads, and, when configure is set, the configuration files directly
// beneath each workspace it enters. A module outside every workspace brings its module closure. The
// graph is unknown (ok is false) when it holds a computed import inside a
// workspace, a specifier that cannot be resolved, an export the planner
// cannot read or a module closure that cannot be resolved; a reads directive
// that names nothing is an error.
func (p *cachePlanner) importGraph(entries, externals []string, from originID, configure bool) (members, bool, error) {
	set := p.newMembers(0)
	pending := slices.Clone(entries)
	seen := map[string]bool{}
	entered := map[string]bool{}
	var outside []string
	for len(pending) != 0 {
		module := pending[0]
		pending = pending[1:]
		if seen[module] {
			continue
		}
		seen[module] = true
		index, ok := p.index(module)
		if !ok || p.source[index].Kind != "file" {
			p.unknown = "no file " + module
			return members{}, false, nil
		}
		owner, inside := p.workspaceOf(module)
		if !inside {
			outside = append(outside, module)
			continue
		}
		set.add(index, from)
		entered[owner.root] = true
		if !nodeModule(module) {
			continue
		}
		scan, err := p.moduleScan(index)
		if err != nil {
			return members{}, false, err
		}
		if scan.Computed {
			p.unknown = "computed import in " + module
			return members{}, false, nil
		}
		declared, err := p.declare(module, scan.Reads, set)
		if err != nil {
			return members{}, false, err
		}
		for _, module := range declared {
			pending = append(pending, module.module)
		}
		pending = append(pending, scan.Named...)
		for _, specifier := range slices.Concat(scan.Specifiers, scan.Referenced) {
			resolved, ok := p.resolveModule(path.Join(path.Dir(module), specifier))
			if !ok {
				p.unknown = "unresolvable " + specifier + " in " + module
				return members{}, false, nil
			}
			pending = append(pending, resolved)
		}
		for _, specifier := range scan.Packages {
			target, workspacePackage, ok := p.resolvePackage(specifier)
			if !ok {
				p.unknown = "unresolvable package " + specifier + " in " + module
				return members{}, false, nil
			}
			if workspacePackage {
				pending = append(pending, target)
			}
		}
	}
	for root := range entered {
		if !configure {
			break
		}
		for _, index := range p.rangeOf(root + "/") {
			if !strings.Contains(strings.TrimPrefix(p.source[index].Path, root+"/"), "/") {
				set.add(index, p.origin(OriginWorkspaceConfig, root, ""))
			}
		}
	}
	for _, module := range dedupe(outside) {
		closure, err := p.moduleClosure(module, externals)
		if err != nil {
			if errors.Is(err, errDeclaration) {
				return members{}, false, err
			}
			p.unknown = err.Error()
			return members{}, false, nil
		}
		set.merge(closure, from)
	}
	return set, true, nil
}

// resolvePackage resolves a bare specifier. A workspace package's specifier
// resolves through its exports to a file, and an installed package is bound
// by the lockfile (workspacePackage false). ok is false for a workspace
// package whose export the planner cannot resolve.
func (p *cachePlanner) resolvePackage(specifier string) (target string, workspacePackage, ok bool) {
	if !p.knownWorkspaces() {
		return "", false, false
	}
	for name, candidate := range p.workspaces {
		subpath, matched := ".", specifier == name
		if rest, cut := strings.CutPrefix(specifier, name+"/"); cut {
			subpath, matched = "./"+rest, true
		}
		if !matched {
			continue
		}
		if candidate.opaque {
			return "", true, false
		}
		if file, ok := candidate.exports[subpath]; ok {
			return file, true, true
		}
		if len(candidate.exports) == 0 {
			resolved, ok := p.resolveModule(path.Join(candidate.root, strings.TrimPrefix(subpath, ".")))
			return resolved, true, ok
		}
		return "", true, false
	}
	return "", false, true
}
