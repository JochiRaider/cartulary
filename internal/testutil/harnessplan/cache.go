package harnessplan

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"maps"
	"path"
	"path/filepath"
	"regexp"
	"slices"
	"sort"
	"strings"

	"github.com/JochiRaider/cartulary/internal/testutil/gopackages"
	"github.com/JochiRaider/cartulary/internal/testutil/harnessrows"
	"github.com/JochiRaider/cartulary/internal/testutil/schemaids/harnesscacherecord"
)

const (
	cacheRecordSchema = harnesscacherecord.ID
	// Dependency strategies recorded in cache facts.
	strategyBroad         = "broad"
	strategyBroadFallback = "broad_fallback"
	strategyGoPackages    = "go_packages"
	strategyWorkspaces    = "typescript_workspaces"
	// strategyBrowserCohort keys a browser group on its cohort closure.
	strategyBrowserCohort = "browser_cohort"
	// strategySnapshot keys a unit on the whole source snapshot, which its
	// profile or its row's reuse exception chose: not a fallback.
	strategySnapshot = "snapshot"
)

// CacheContext is what every cache key binds besides the unit and its
// dependency closure.
type CacheContext struct {
	ToolchainDigest string
	// Platform is GOOS/GOARCH of the preparing host.
	Platform string
	// Cryptographic execution settings inherited by units.
	FIPSSelector, GoDebug, GoToolchain string
	// Go is the Go command the planner asks what packages are built from:
	// the executable and the complete environment Go units run under.
	Go gopackages.Tool
	// Suppressed are reads directive paths the plan leaves out of every
	// closure. Only the reads audit sets them, to ask what a directive adds;
	// a plan that suppresses one never reads or records the cache.
	Suppressed []Directive
	// GitIndex is the source snapshot's Index. A unit keyed on the whole
	// snapshot may ask Git which files it tracks, so its key holds it (G122).
	GitIndex string
	// Environment is what every unit starts from (UnitEnvironment). A unit's
	// key holds the values its command takes from it (G123).
	Environment map[string]string
}

// closure is a dependency closure: the source inputs a cached result depends
// on, as indices into the run's source snapshot.
type closure struct {
	strategy string
	indices  []int
	// origins says, for each index, the origin that brought the file.
	origins []originID
	// also holds, for a tracking planner, the later contributors of the
	// members more than one brought, by position in indices.
	also   map[int][]originID
	digest string
	// generated are directories of generated files a declared closure
	// reaches, which no source snapshot holds: their inputs are members.
	generated []string
	// unkeyed are files the unit reads on which no result depends: the Go
	// files a Go unit does not compile in the directories of the packages it
	// loads, which the Go command reads to load them. They are outside the
	// key and inside the read boundary.
	unkeyed []int
}

// cachePlanner computes cache facts for one graph over one source snapshot.
type cachePlanner struct {
	root     string
	in       *Inputs
	source   []SourceInput
	context  CacheContext
	closures map[string]closure
	// itemClosures are the closures of items keyed apart from their units,
	// by dependency digest.
	itemClosures map[string]closure
	// workspaces are the frontend workspaces by package name, once read.
	workspaces map[string]workspace
	// entries holds each snapshot entry's canonical JSON once computed.
	entries map[int][]byte
	// runners holds each profile's runner closure, modules each Node entry
	// module's closure, and literals each Go file's named repository files,
	// all computed once.
	runners map[string]runnerClosure
	modules map[string]moduleSet
	// packages answers what the Go command builds a package from. It is the
	// one authority on build constraints, embedded files and module
	// resolution; the planner keeps no parser of its own beside it.
	packages *gopackages.Provider
	// reaches are what each frontend workspace's files reach outside every
	// workspace, once resolved.
	reaches map[string]runnerClosure
	// scans memoizes file scans by content digest across plans.
	scans *sourceScans
	// origins are the sources named so far, by position, and originIDs
	// their positions.
	origins   []Origin
	originIDs map[Origin]originID
	// suppressed are reads directive paths the plan leaves out, for the
	// reads audit; obeyed are those it followed.
	suppressed map[Directive]bool
	obeyed     map[Directive]bool
	// track keeps every contributor of each closure member, for cache-impact
	// (G112); planning a run leaves it off. unknown says why the last import
	// graph could not be followed.
	track   bool
	unknown string
	// publishers name, for each generated directory a closure reached, the
	// binding of the artifact whose producer publishes it.
	publishers map[string]string
}

// CacheFacts decides each unit's cache eligibility and, for an eligible unit,
// its input digest and dependency closure. It returns the facts in unit order
// and the closures' source indices by dependency digest. With memoize, file
// scans are kept in the graph cache by content digest.
func CacheFacts(root string, in *Inputs, graph *Graph, source []SourceInput, context CacheContext, memoize bool) ([]CacheFact, map[string][]int, error) {
	facts, closures, err := cacheFacts(root, in, graph, source, context, memoize)
	return facts, closures.inputs, err
}

// closures are the dependency closures of a graph's eligible units, by
// dependency digest: the source indices each holds, the files it reads
// outside its key, and why each member is in it.
type closures struct {
	inputs  map[string][]int
	unkeyed map[string][]int
	origins map[string]ClosureOrigins
	// generated are the generated directories a closure reaches, by digest.
	generated map[string][]string
	// publishers name, for each generated directory, the binding of the
	// artifact whose producer publishes it.
	publishers map[string]string
}

// cacheFacts is CacheFacts with everything planning knows about each
// closure.
func cacheFacts(root string, in *Inputs, graph *Graph, source []SourceInput, context CacheContext, memoize bool) ([]CacheFact, closures, error) {
	p := newCachePlanner(root, in, source, context, memoize)
	defer p.save()
	return p.facts(graph)
}

// facts decides the cache facts of a graph's units.
func (p *cachePlanner) facts(graph *Graph) ([]CacheFact, closures, error) {
	found := closures{inputs: map[string][]int{}, unkeyed: map[string][]int{}, origins: map[string]ClosureOrigins{}, generated: map[string][]string{}}
	var facts []CacheFact
	for _, unit := range graph.Sorted() {
		fact, closure, err := p.fact(unit)
		if err != nil {
			return nil, closures{}, err
		}
		if fact.Eligible {
			if _, known := found.inputs[closure.digest]; !known {
				found.inputs[closure.digest], found.origins[closure.digest] = closure.indices, p.closureOrigins(closure)
				if len(closure.generated) != 0 {
					found.generated[closure.digest] = closure.generated
				}
				if len(closure.unkeyed) != 0 {
					found.unkeyed[closure.digest] = closure.unkeyed
				}
			}
			for _, item := range fact.Items {
				if _, known := found.inputs[item.DependencyDigest]; !known {
					held := p.itemClosures[item.DependencyDigest]
					found.inputs[held.digest], found.origins[held.digest] = held.indices, p.closureOrigins(held)
				}
			}
		}
		facts = append(facts, fact)
	}
	found.publishers = p.publishers
	return facts, found, nil
}

// newCachePlanner returns the planner of one graph over one source snapshot.
// With memoize, file scans and the Go command's answers are kept in the graph
// cache between plans.
func newCachePlanner(root string, in *Inputs, source []SourceInput, context CacheContext, memoize bool) *cachePlanner {
	p := &cachePlanner{root: root, in: in, source: source, context: context, closures: map[string]closure{}, itemClosures: map[string]closure{}, entries: map[int][]byte{},
		runners: map[string]runnerClosure{}, modules: map[string]moduleSet{}, scans: loadSourceScans(root, memoize)}
	answers := ""
	if memoize {
		answers = filepath.Join(root, goAnswersDirectory)
	}
	p.packages = gopackages.Open(root, context.Go, snapshotView{p}, answers)
	for _, directive := range context.Suppressed {
		if p.suppressed == nil {
			p.suppressed = map[Directive]bool{}
		}
		p.suppressed[directive] = true
	}
	return p
}

// save keeps the plan's memos.
func (p *cachePlanner) save() {
	p.scans.save(p.root, p.source)
	p.packages.Save()
}

// contentAddressed is the one reuse policy: a result is reused when its key,
// the content of everything it depends on, is unchanged.
var contentAddressed = "content_addressed"

func (p *cachePlanner) fact(unit *Unit) (CacheFact, closure, error) {
	if unit.CachePolicy == "none" {
		reason := "policy_none"
		return CacheFact{UnitID: unit.ID, Reason: &reason}, closure{}, nil
	}
	profile, err := p.profile(unit)
	if err != nil {
		return CacheFact{}, closure{}, err
	}
	// A reuse replays the unit's verdict, its row results and its declared
	// artifacts (G114). No silent refusal (G113): work that names a profile
	// must publish nothing a reuse would leave stale, and a declaration the
	// planner cannot honor fails planning.
	// A browser group's result is launch evidence, its renderer borrow and
	// session: a replay leaves none rather than a stale one, and the
	// target's finalizer takes the replay from the unit's lifecycle (G116).
	for _, output := range unit.EvidenceOutputs {
		launch := len(unit.RowBindings) != 0 && unit.RowBindings[0].Runner == RunnerPlaywright && strings.HasSuffix(output, "/browser-group-result.json")
		if !strings.HasPrefix(output, "rows/") && !strings.HasPrefix(output, "unit-results/") && !launch {
			return CacheFact{}, closure{}, fmt.Errorf("%w: unit %s names cache profile %s but publishes %s fresh", ErrInput, unit.ID, profile.ProfileID, output)
		}
	}
	closure, err := p.closure(profile, unit)
	if err != nil {
		return CacheFact{}, closure, err
	}
	items, err := p.items(profile, unit, closure)
	if err != nil {
		return CacheFact{}, closure, err
	}
	keys := make([][2]string, len(items))
	for i, item := range items {
		keys[i] = [2]string{item.ItemID, item.InputDigest}
	}
	inputDigest := semanticDigest(keys, "")
	fact := CacheFact{UnitID: unit.ID, Eligible: true, ProfileID: &profile.ProfileID, Policy: &contentAddressed,
		InputDigest: &inputDigest, DependencyStrategy: &closure.strategy, DependencyDigest: &closure.digest, Items: items}
	return fact, closure, nil
}

// key is the cache key of one item: what a record of it is kept under. It
// holds the item's identity, its closure and what every result depends on
// besides: the platform, the toolchain, the cryptographic settings, the
// values the unit's command takes from its environment and, for a closure of
// the whole snapshot, Git's index.
func (p *cachePlanner) key(profile *CacheProfile, unit *Unit, identity string, c closure) string {
	key := map[string]any{
		"cache_schema_id":     cacheRecordSchema,
		"profile_id":          profile.ProfileID,
		"dependency_strategy": c.strategy,
		"item_digest":         identity,
		"inputs":              c.digest,
		"platform":            p.context.Platform,
		"toolchain_digest":    p.context.ToolchainDigest,
		"cryptographic_execution": map[string]string{
			"selector": p.context.FIPSSelector, "mode": p.context.GoDebug, "toolchain": p.context.GoToolchain,
		},
	}
	if inherited := p.inherited(unit); len(inherited) != 0 {
		key["inherited_environment"] = inherited
	}
	if c.strategy == strategySnapshot {
		key["git_index"] = p.context.GitIndex
	}
	return semanticDigest(key, "")
}

// items are an eligible unit's cache items (G115), sorted by ID. A Go row is
// an item keyed on its unit's closure, which is its package's (unitClosure).
// A Vitest file is an item keyed on its own closure (fileClosure) when its
// unit is keyed on its workspaces, and on its unit's when the planner cannot
// follow the file's graph or the unit is keyed more broadly. A unit with no
// such rows is one item, keyed as the unit. An item's identity is the unit
// as planned with that item alone, so its key does not depend on how items
// were packed into units.
func (p *cachePlanner) items(profile *CacheProfile, unit *Unit, whole closure) ([]CacheItem, error) {
	runner := ""
	if len(unit.RowBindings) != 0 {
		runner = unit.RowBindings[0].Runner
	}
	if runner != RunnerGo && runner != RunnerVitest {
		rows := make([]string, len(unit.RowBindings))
		for i, binding := range unit.RowBindings {
			rows[i] = binding.RowID
		}
		slices.Sort(rows)
		item := CacheItem{ItemID: unit.ID, RowIDs: rows, InputDigest: p.key(profile, unit, resultIdentity(unit), whole),
			DependencyStrategy: whole.strategy, DependencyDigest: whole.digest}
		return []CacheItem{item}, nil
	}
	groups := map[string][]RowBinding{}
	for _, binding := range unit.RowBindings {
		id := binding.RowID
		if runner == RunnerVitest {
			id = binding.File
		}
		groups[id] = append(groups[id], binding)
	}
	items := make([]CacheItem, 0, len(groups))
	for _, id := range slices.Sorted(maps.Keys(groups)) {
		bindings := groups[id]
		identity, err := itemIdentity(unit, bindings)
		if err != nil {
			return nil, err
		}
		found := whole
		if runner == RunnerVitest && whole.strategy == strategyWorkspaces {
			single := *unit
			single.RowBindings = bindings
			file, err := p.fileClosure(profile, &single, id)
			if err != nil {
				return nil, fmt.Errorf("%w: unit %s: %w", ErrInput, unit.ID, err)
			}
			if file.digest != "" {
				found = file
			}
		}
		rows := make([]string, len(bindings))
		for i, binding := range bindings {
			rows[i] = binding.RowID
		}
		slices.Sort(rows)
		items = append(items, CacheItem{ItemID: id, RowIDs: rows, InputDigest: p.key(profile, unit, identity, found),
			DependencyStrategy: found.strategy, DependencyDigest: found.digest})
		if found.digest != whole.digest {
			p.itemClosures[found.digest] = found
		}
	}
	return items, nil
}

// itemIdentity digests what an item's result depends on besides its
// inputs: its unit as the compiler would plan it with that item alone. The
// unit's ID, its owner and the PostgreSQL cluster its rows share name the
// packing, and a Go unit's -run pattern selects every item it packs, so
// none of them is part of an item's identity; the item's own selection is.
func itemIdentity(unit *Unit, bindings []RowBinding) (string, error) {
	single := *unit
	single.ID, single.OwnerID = "", ""
	single.RowBindings = slices.Clone(bindings)
	single.EvidenceOutputs = make([]string, len(bindings))
	for i, binding := range bindings {
		single.EvidenceOutputs[i] = "rows/" + binding.RowID + ".json"
	}
	slices.Sort(single.EvidenceOutputs)
	single.Command.Environment = maps.Clone(unit.Command.Environment)
	delete(single.Command.Environment, clusterKeyEnvironment)
	if unit.Command.Executable == "go" {
		var tests []string
		for _, binding := range bindings {
			tests = append(tests, binding.Selectors...)
		}
		args, ok := harnessrows.SelectTests(unit.Command.Args, tests)
		if !ok {
			return "", fmt.Errorf("%w: Go unit %s selects no tests by -run", ErrInput, unit.ID)
		}
		single.Command.Args = args
	}
	return resultIdentity(&single), nil
}

// inherited are the values a unit's command takes from the environment it
// starts in, which its key holds (G123): the Node runtime of a unit Node
// runs, and each Make variable its operation's execution names, such as a
// tool's path or flags. A value the unit's planned environment sets is in its
// identity already; a name the environment does not hold is left out.
func (p *cachePlanner) inherited(unit *Unit) map[string]string {
	var names []string
	if unit.Command.Executable == "node" {
		names = append(names, "NODE_BIN")
	}
	if operation, ok := strings.CutPrefix(unit.ID, "operation:"); ok {
		for _, match := range operationBinding.FindAllSubmatch(p.in.Owner.Operations[operation].Execution, -1) {
			names = append(names, string(match[1]))
		}
	}
	values := map[string]string{}
	for _, name := range names {
		if _, planned := unit.Command.Environment[name]; planned {
			continue
		}
		if value, ok := p.context.Environment[name]; ok {
			values[name] = value
		}
	}
	return values
}

// exceptionReasons are the sorted, distinct reuse exceptions of a unit's
// rows, as the catalog states them; none for a unit whose rows the rule
// judges.
func (in *Inputs) exceptionReasons(unit *Unit) []string {
	var reasons []string
	for _, binding := range unit.RowBindings {
		if reason := in.row(binding.RowID).ReuseException; reason != "" {
			reasons = append(reasons, reason)
		}
	}
	return dedupe(reasons)
}

// resultIdentity digests what a unit's result depends on: the unit without
// the fields that only schedule it (P5-3b). Estimates, resource claims,
// residents, locks and the timeout decide when and where a unit runs, and a Go
// unit's CPU budget (GOMAXPROCS and -p) only how many of its tests run at
// once. None of them may change its cache key, so an estimate refresh or a
// host with other capacity keeps every result.
func resultIdentity(unit *Unit) string {
	identity := *unit
	identity.EstimatedWorkMS, identity.TimeoutMS, identity.SemanticDigest = 0, 0, ""
	identity.Claims, identity.Residents, identity.SharedLocks, identity.ExclusiveLocks = nil, nil, nil, nil
	if unit.Command.Executable == "go" {
		identity.Command.Environment = maps.Clone(unit.Command.Environment)
		delete(identity.Command.Environment, "GOMAXPROCS")
		identity.Command.Args = slices.DeleteFunc(slices.Clone(unit.Command.Args), func(argument string) bool { return strings.HasPrefix(argument, "-p=") })
	}
	return semanticDigest(identity, "")
}

// profile finds the registered profile of a cacheable unit: its operation's
// profile, or its rows' runner's. A cacheable unit without one is an
// authoring error.
func (p *cachePlanner) profile(unit *Unit) (*CacheProfile, error) {
	match := func(bound func(CacheProfile) bool) *CacheProfile {
		index := slices.IndexFunc(p.in.Cache.Profiles, bound)
		if index < 0 {
			return nil
		}
		return &p.in.Cache.Profiles[index]
	}
	var profile *CacheProfile
	if operation, ok := strings.CutPrefix(unit.ID, "operation:"); ok {
		named := p.in.Owner.PolicyUnits[operation].CacheProfile
		profile = match(func(c CacheProfile) bool { return named != "" && c.ProfileID == named })
	} else if len(unit.RowBindings) != 0 {
		runner := unit.RowBindings[0].Runner
		profile = match(func(c CacheProfile) bool { return slices.Contains(c.RunnerTypes, runner) })
	}
	if profile == nil {
		return nil, fmt.Errorf("%w: unit %s has cache policy %s but no registered cache profile", ErrInput, unit.ID, unit.CachePolicy)
	}
	return profile, nil
}

// closure resolves a unit's dependency closure. A unit-aware profile narrows
// Go units to their packages and Vitest units to their workspaces; any
// incomplete knowledge selects the profile's broad closure, recorded as a
// fallback. A row exception whose reason says so overrides both with the
// whole source snapshot.
func (p *cachePlanner) closure(profile *CacheProfile, unit *Unit) (closure, error) {
	var snapshot []string
	for _, reason := range p.in.exceptionReasons(unit) {
		if rowExceptionReasons[reason].snapshot {
			snapshot = append(snapshot, reason)
		}
	}
	if len(snapshot) != 0 {
		return p.whole(map[string]any{"reason": "row_exception", "row_exception_reasons": snapshot}), nil
	}
	switch profile.DependencyStrategy {
	case strategySnapshot:
		return p.whole(map[string]any{"reason": "profile", "profile_id": profile.ProfileID}), nil
	case strategyBroad:
		if profile.UnitInputs != nil {
			return p.declared(profile)
		}
	case "unit_aware":
		closure, err := p.unitClosure(profile, unit)
		if err == nil {
			return closure, nil
		}
		// A declaration that names nothing, or a service the profile names
		// no client packages for, is an authoring error, not missing
		// knowledge: it fails planning instead of widening a key.
		if errors.Is(err, errDeclaration) {
			return closure, fmt.Errorf("%w: unit %s: %w", ErrInput, unit.ID, err)
		}
		if errors.Is(err, ErrInput) {
			return closure, fmt.Errorf("unit %s: %w", unit.ID, err)
		}
		return p.broad(profile, strategyBroadFallback, "resolution_incomplete"), nil
	}
	return p.broad(profile, strategyBroad, "registered_broad"), nil
}

// whole is the closure of a unit keyed on the whole source snapshot, every
// file of it, by its profile's strategy or its rows' reuse exceptions; why
// is part of the key.
func (p *cachePlanner) whole(why map[string]any) closure {
	key := "whole\x00" + digest(why)
	if cached, ok := p.closures[key]; ok {
		return cached
	}
	set, whole := p.newMembers(len(p.source)), p.origin(OriginSnapshot, "", "")
	for index := range p.source {
		set.add(index, whole)
	}
	closure := p.digest(strategySnapshot, why, set)
	p.closures[key] = closure
	return closure
}

// declared is the closure of a broad profile that states what its operation
// runs: its registered roots, and the closures of the scripts and Go packages
// its unit inputs name, with what their code declares it reads. A script
// whose imports cannot be followed is an authoring error, not missing
// knowledge: a broad key would hide a read the declaration omits.
func (p *cachePlanner) declared(profile *CacheProfile) (closure, error) {
	key := "declared\x00" + profile.ProfileID
	if cached, ok := p.closures[key]; ok {
		return cached, nil
	}
	set := p.newMembers(0)
	roots := dedupe(profile.InputRoots)
	for _, root := range roots {
		p.under(root, set, p.origin(OriginRegisteredRoot, strings.TrimSuffix(root, "/"), ""))
	}
	runner, err := p.runnerClosure(profile)
	if err != nil {
		return closure{}, fmt.Errorf("%w: cache profile %s: %w", ErrInput, profile.ProfileID, err)
	}
	set.merge(runner, reached)
	// A package that embeds a generated directory, as the server embeds the
	// web assets, depends on what that directory is generated from, as a
	// runtime binary does (binaryInputs); the generated files themselves are
	// in no snapshot.
	producers, layout, err := p.producerDeclarations()
	if err != nil {
		return closure{}, err
	}
	packages, err := p.goClosure(gopackages.Variant{}, profile.UnitInputs.RunnerPackages, false)
	if err != nil {
		return closure{}, fmt.Errorf("%w: cache profile %s: %w", ErrInput, profile.ProfileID, err)
	}
	generated, err := p.embeddedInputs(producers, layout, slices.Sorted(maps.Keys(packages)), set)
	if err != nil {
		return closure{}, err
	}
	if len(generated) != 0 {
		for _, file := range []string{producerRegistryPath, workspaceLayoutPath} {
			p.under(file, set, p.origin(OriginRuntimeBinary, file, ""))
		}
	}
	if index, ok := p.index(estimatesPath); ok {
		set.remove(index)
	}
	found := p.digest(strategyBroad, map[string]any{"reason": "registered_broad", "registered_roots": roots, "runner_entries": profile.UnitInputs.RunnerEntries,
		"runner_packages": profile.UnitInputs.RunnerPackages, "generated": generated}, set)
	found.generated = generated
	p.closures[key] = found
	return found, nil
}

func (p *cachePlanner) broad(profile *CacheProfile, strategy, reason string) closure {
	key := strategy + "\x00" + profile.ProfileID + "\x00" + reason
	if cached, ok := p.closures[key]; ok {
		return cached
	}
	roots := dedupe(profile.InputRoots)
	set := p.newMembers(0)
	for _, root := range roots {
		p.under(root, set, p.origin(OriginRegisteredRoot, strings.TrimSuffix(root, "/"), ""))
	}
	closure := p.digest(strategy, map[string]any{"reason": reason, "registered_roots": roots}, set)
	p.closures[key] = closure
	return closure
}

// unitClosure is the closure of a Go or Vitest unit: what its rows run, the
// inputs the code they run declares, the profile's unit inputs, and the rows'
// fixture roots. A Go unit runs its selected packages, each with everything
// beneath its directory, and the files the Go command compiles and embeds for
// every package of the checkout they import. A Vitest unit runs its frontend
// workspaces and their declared workspace dependencies, with everything
// beneath them.
//
// The closure holds no catalog file. A unit's row bindings carry what each
// row selects, the unit's digest covers them, and no row runner reads the
// catalog; a test that reads it declares it.
func (p *cachePlanner) unitClosure(profile *CacheProfile, unit *Unit) (closure, error) {
	var selected, fixtures, services, binaries []string
	runner := ""
	for _, binding := range unit.RowBindings {
		row := p.in.row(binding.RowID)
		if row.RowID == "" || runner != "" && row.Runner != runner {
			return closure{}, errors.New("a selected row is unknown or the rows mix runners")
		}
		runner = row.Runner
		switch runner {
		case RunnerGo:
			selected = append(selected, strings.TrimPrefix(strings.TrimSuffix(row.Selector.Package, "/"), "./"))
		case RunnerVitest:
			selected = append(selected, row.Selector.File)
		case RunnerPlaywright:
			// A browser cohort is keyed on what its group runs: its specs'
			// and the Playwright configuration's import graphs, the group
			// runner, its stack's binaries and web bundle, its services
			// and the renderer it borrows (G116).
			found, err := p.cohortOf(unit)
			if err != nil || found.digest == "" {
				return closure{}, fmt.Errorf("browser cohort %s has no closure: %v", unit.ID, err)
			}
			return found, nil
		default:
			return closure{}, fmt.Errorf("%s rows have no unit-aware closure", runner)
		}
		fixtures = append(fixtures, row.FixtureInputRoots...)
		services = append(services, row.ServiceDependencies...)
		binaries = append(binaries, row.RuntimeBinaryIDs...)
	}
	selected, fixtures, services, binaries = dedupe(selected), dedupe(fixtures), dedupe(services), dedupe(binaries)
	if runner == RunnerGo {
		// A Go unit's rows share one test process, so one row may read what
		// only another declares. Each row's record is keyed on its unit's
		// closure (G115), so the closure holds the fixture roots of every row
		// of its packages: a row's key is then the same whatever rows it
		// shares its unit with, and holds everything that unit may read.
		fixtures = p.in.packageFixtures(selected)
	}
	race := runner == RunnerGo && slices.Contains(unit.Command.Args, "-race")
	key := digest(map[string]any{"profile": profile.ProfileID, "runner": runner, "selected": selected, "fixtures": fixtures, "services": services, "binaries": binaries, "race": race})
	if cached, ok := p.closures[key]; ok {
		return cached, nil
	}
	set, unkeyed := p.newMembers(0), map[int]bool{}
	// sources are the Go files the unit compiles, whose directives it obeys.
	var sources []int
	strategy, metadata := strategyGoPackages, map[string]any{}
	switch runner {
	case RunnerGo:
		module, _, err := p.in.goModule("./" + selected[0])
		if err != nil {
			return closure{}, err
		}
		packages, err := p.goClosure(gopackages.Variant{Module: module, Race: race}, selected, true)
		if err != nil {
			return closure{}, err
		}
		directories := slices.Sorted(maps.Keys(packages))
		for _, directory := range directories {
			pkg := packages[directory]
			if slices.Contains(selected, directory) {
				// A selected package's tests may read anything beside them.
				from := p.origin(OriginSelectedPackage, directory, "")
				sources = append(sources, p.goFiles(pkg, set, from)...)
				p.under(directory, set, from)
			} else {
				sources = append(sources, p.goFiles(pkg, set, p.origin(OriginImportedPackage, directory, ""))...)
			}
			// The Go command reads the header of every Go file in a
			// directory it loads, compiled or not.
			p.goUnread(pkg, unkeyed)
			p.moduleManifests(directory, set)
		}
		metadata["packages"] = directories
	case RunnerVitest:
		roots, err := p.workspaceRoots(selected)
		if err != nil {
			return closure{}, err
		}
		for _, root := range roots {
			p.under(root, set, p.origin(OriginWorkspace, root, ""))
			reach, err := p.workspaceReach(root, profile.UnitInputs.RunnerExternalImports)
			if err != nil {
				return closure{}, err
			}
			set.merge(reach, p.origin(OriginWorkspaceImport, root, ""))
		}
		// The package manager's manifests fix which workspaces exist and
		// which installed packages every workspace resolves.
		for _, manifest := range []string{"package.json", "pnpm-lock.yaml", "pnpm-workspace.yaml"} {
			p.under(manifest, set, p.origin(OriginPackageManager, manifest, ""))
		}
		strategy, metadata["workspaces"] = strategyWorkspaces, roots
	}
	if err := p.rowInputs(profile, rowNeeds{fixtures: fixtures, services: services, binaries: binaries}, set, metadata); err != nil {
		return closure{}, err
	}
	runnerInputs, err := p.runnerClosure(profile)
	if err != nil {
		return closure{}, err
	}
	set.merge(runnerInputs, reached)
	if runner == RunnerGo {
		if err := p.declaredInputs(sources, profile.UnitInputs, set); err != nil {
			return closure{}, err
		}
	}
	// Planning estimates order work; they never change a result.
	if index, ok := p.index(estimatesPath); ok {
		set.remove(index)
	}
	closure := p.digest(strategy, metadata, set)
	for index := range unkeyed {
		if !set.holds(index) {
			closure.unkeyed = append(closure.unkeyed, index)
		}
	}
	slices.Sort(closure.unkeyed)
	p.closures[key] = closure
	return closure, nil
}

// packageFixtures are the fixture roots every Go row of the packages
// declares, sorted.
func (in *Inputs) packageFixtures(packages []string) []string {
	var fixtures []string
	for _, row := range in.Catalog.Rows {
		if row.Runner == RunnerGo && slices.Contains(packages, strings.TrimPrefix(strings.TrimSuffix(row.Selector.Package, "/"), "./")) {
			fixtures = append(fixtures, row.FixtureInputRoots...)
		}
	}
	return dedupe(fixtures)
}

// rowNeeds are what a unit's rows declare beyond the code they run: fixture
// roots, services and runtime binaries.
type rowNeeds struct {
	fixtures, services, binaries []string
}

// rowInputs adds what rows declare to a closure: what the runtime binaries
// they run are built from, their fixture roots, and, for a service-backed
// row, the client packages of the services it uses and the migrated
// template its databases are cloned from.
func (p *cachePlanner) rowInputs(profile *CacheProfile, needs rowNeeds, set members, metadata map[string]any) error {
	if len(needs.binaries) != 0 {
		packages, err := p.binaryInputs(needs.binaries, set)
		if err != nil {
			return err
		}
		metadata["runtime_binaries"], metadata["runtime_binary_packages"] = needs.binaries, packages
	}
	for _, root := range needs.fixtures {
		held := p.newMembers(0)
		p.under(root, held, p.origin(OriginFixtureRoot, root, ""))
		if held.size() == 0 {
			return fmt.Errorf("fixture root %s is absent", root)
		}
		for index := range held.first {
			if p.source[index].Kind != "file" {
				return fmt.Errorf("fixture root %s holds a non-regular member", root)
			}
		}
		set.merge(held, reached)
	}
	// A service-backed row's result also depends on the services it ran
	// against, as a client observes them: each service's client packages
	// (its image pin, provisioning digest and lease protocol) and the
	// migrated template its databases are cloned from. The service binary
	// takes what a client observes from those packages, so its own
	// implementation is in no client's key; its rows run when it changes
	// (TH-HARNESS-REQ-807, G133).
	if len(needs.services) != 0 {
		for _, service := range needs.services {
			packages, ok := profile.UnitInputs.Services[service]
			if !ok {
				return fmt.Errorf("%w: profile %s names no client packages for service %s", ErrInput, profile.ProfileID, service)
			}
			closure, err := p.goClosure(gopackages.Variant{}, packages, false)
			if err != nil {
				return err
			}
			for _, directory := range slices.Sorted(maps.Keys(closure)) {
				p.goFiles(closure[directory], set, p.origin(OriginServicePackage, directory, ""))
			}
		}
		metadata["services"] = needs.services
		metadata["migration_template_digest"] = p.in.MigrationDigest
	}
	return nil
}

// workspace is one frontend workspace package.
type workspace struct {
	root         string
	dependencies []string
	// exports map each subpath the package exports ("." or "./name") to the
	// file it names, relative to the checkout; opaque is set when the
	// package declares exports the planner does not read, such as
	// conditional ones.
	exports map[string]string
	opaque  bool
}

var workspaceEntry = regexp.MustCompile(`^\s+-\s+["']?([A-Za-z0-9._/*-]+)["']?\s*$`)

// workspaceRoots are the workspaces that contain the selected files and,
// transitively, every workspace they declare as a dependency. pnpm resolves
// only declared dependencies and the frontend import boundary forbids
// reaching another workspace by relative path, so declarations close the
// graph without parsing sources.
func (p *cachePlanner) workspaceRoots(files []string) ([]string, error) {
	if p.workspaces == nil {
		workspaces, err := p.readWorkspaces()
		if err != nil {
			return nil, err
		}
		p.workspaces = workspaces
	}
	pending := []string{}
	for _, file := range files {
		owner := ""
		for name, workspace := range p.workspaces {
			if strings.HasPrefix(file, workspace.root+"/") && (owner == "" || len(workspace.root) > len(p.workspaces[owner].root)) {
				owner = name
			}
		}
		if _, ok := p.index(file); !ok || owner == "" {
			return nil, fmt.Errorf("selected file %s has no workspace", file)
		}
		pending = append(pending, owner)
	}
	selected := map[string]bool{}
	for len(pending) != 0 {
		name := pending[0]
		pending = pending[1:]
		if selected[name] {
			continue
		}
		selected[name] = true
		pending = append(pending, p.workspaces[name].dependencies...)
	}
	var roots []string
	for name := range selected {
		roots = append(roots, p.workspaces[name].root)
	}
	return dedupe(roots), nil
}

// readWorkspaces reads the workspace globs from pnpm-workspace.yaml (its
// packages list: exact directories or "<directory>/*") and each workspace's
// package name and declared workspace dependencies.
func (p *cachePlanner) readWorkspaces() (map[string]workspace, error) {
	manifest, err := p.text("pnpm-workspace.yaml")
	if err != nil {
		return nil, err
	}
	var patterns []string
	listing := false
	for _, line := range strings.Split(manifest, "\n") {
		switch {
		case strings.TrimSpace(line) == "packages:":
			listing = true
		case listing && workspaceEntry.MatchString(line):
			patterns = append(patterns, workspaceEntry.FindStringSubmatch(line)[1])
		case listing && strings.TrimSpace(line) != "" && !strings.HasPrefix(line, " "):
			listing = false
		}
	}
	if len(patterns) == 0 {
		return nil, errors.New("pnpm-workspace.yaml lists no workspaces")
	}
	var manifests []string
	for _, pattern := range patterns {
		directory, wildcard := strings.CutSuffix(pattern, "/*")
		if strings.ContainsAny(directory, "*?[") {
			return nil, fmt.Errorf("unsupported workspace pattern %s", pattern)
		}
		for _, index := range p.rangeOf(directory + "/") {
			relative := strings.TrimPrefix(p.source[index].Path, directory+"/")
			if wildcard && strings.Count(relative, "/") == 1 && strings.HasSuffix(relative, "/package.json") || !wildcard && relative == "package.json" {
				manifests = append(manifests, p.source[index].Path)
			}
		}
	}
	type packageJSON struct {
		Name                 string            `json:"name"`
		Dependencies         map[string]string `json:"dependencies"`
		DevDependencies      map[string]string `json:"devDependencies"`
		OptionalDependencies map[string]string `json:"optionalDependencies"`
		PeerDependencies     map[string]string `json:"peerDependencies"`
		Exports              json.RawMessage   `json:"exports"`
	}
	parsed := map[string]packageJSON{}
	names := map[string]bool{}
	for _, manifest := range manifests {
		text, err := p.text(manifest)
		if err != nil {
			return nil, err
		}
		var value packageJSON
		if err := json.Unmarshal([]byte(text), &value); err != nil || value.Name == "" {
			return nil, fmt.Errorf("%s has no package name", manifest)
		}
		if names[value.Name] {
			return nil, fmt.Errorf("workspace package %s is declared twice", value.Name)
		}
		names[value.Name] = true
		parsed[manifest] = value
	}
	workspaces := map[string]workspace{}
	for manifest, value := range parsed {
		var dependencies []string
		for _, section := range []map[string]string{value.Dependencies, value.DevDependencies, value.OptionalDependencies, value.PeerDependencies} {
			for name := range section {
				if names[name] && name != value.Name {
					dependencies = append(dependencies, name)
				}
			}
		}
		root := path.Dir(manifest)
		exports, opaque := workspaceExports(root, value.Exports)
		workspaces[value.Name] = workspace{root: root, dependencies: dedupe(dependencies), exports: exports, opaque: opaque}
	}
	return workspaces, nil
}

// workspaceExports reads a workspace package's exports: a path for the
// package itself, or a map from subpaths to paths. Anything else, such as a
// conditional export, is opaque.
func workspaceExports(root string, raw json.RawMessage) (map[string]string, bool) {
	exports := map[string]string{}
	if len(raw) == 0 {
		return exports, false
	}
	var single string
	if json.Unmarshal(raw, &single) == nil {
		exports["."] = path.Join(root, single)
		return exports, false
	}
	var listed map[string]string
	if json.Unmarshal(raw, &listed) != nil {
		return exports, true
	}
	for subpath, target := range listed {
		if subpath != "." && !strings.HasPrefix(subpath, "./") || strings.Contains(subpath, "*") || !strings.HasPrefix(target, "./") {
			return exports, true
		}
		exports[subpath] = path.Join(root, target)
	}
	return exports, false
}

// index finds a snapshot path.
func (p *cachePlanner) index(relative string) (int, bool) {
	index := sort.Search(len(p.source), func(i int) bool { return p.source[i].Path >= relative })
	return index, index < len(p.source) && p.source[index].Path == relative
}

// text reads a snapshot file and proves it still has the snapshot's content.
func (p *cachePlanner) text(relative string) (string, error) {
	index, ok := p.index(relative)
	if !ok || p.source[index].Kind != "file" {
		return "", fmt.Errorf("%s is not a snapshot file", relative)
	}
	data, err := readBounded(filepath.Join(p.root, relative))
	if err != nil {
		return "", err
	}
	sum := sha256.Sum256(data)
	if "sha256:"+hex.EncodeToString(sum[:]) != p.source[index].ByteDigest {
		return "", fmt.Errorf("%s changed after the source snapshot", relative)
	}
	return string(data), nil
}

// rangeOf returns the snapshot indices of paths that start with prefix. The
// snapshot is sorted, so they are contiguous.
func (p *cachePlanner) rangeOf(prefix string) []int {
	start := sort.Search(len(p.source), func(i int) bool { return p.source[i].Path >= prefix })
	var indices []int
	for i := start; i < len(p.source) && strings.HasPrefix(p.source[i].Path, prefix); i++ {
		indices = append(indices, i)
	}
	return indices
}

// under adds the snapshot path root and everything beneath it.
func (p *cachePlanner) under(root string, set members, from originID) {
	root = strings.TrimSuffix(root, "/")
	for _, index := range p.rangeOf(root) {
		if path := p.source[index].Path; path == root || strings.HasPrefix(path, root+"/") {
			set.add(index, from)
		}
	}
}

// entry is a snapshot entry's canonical JSON, encoded once.
func (p *cachePlanner) entry(index int) []byte {
	encoded, ok := p.entries[index]
	if !ok {
		encoded = canonicalBytes(p.source[index], "")
		p.entries[index] = encoded
	}
	return encoded
}

// digest names a closure: the semantic digest of {entries, metadata,
// strategy}. The canonical document is assembled from each entry's canonical
// JSON, encoded once per snapshot entry, in canonical key order.
func (p *cachePlanner) digest(strategy string, metadata map[string]any, set members) closure {
	indices := make([]int, 0, set.size())
	for index := range set.first {
		indices = append(indices, index)
	}
	slices.Sort(indices)
	origins := make([]originID, len(indices))
	var also map[int][]originID
	for i, index := range indices {
		origins[i] = set.first[index]
		if later := set.also[index]; len(later) != 0 {
			if also == nil {
				also = map[int][]originID{}
			}
			also[i] = later
		}
	}
	hash := sha256.New()
	hash.Write([]byte(`{"entries":[`))
	for i, index := range indices {
		if i > 0 {
			hash.Write([]byte(","))
		}
		hash.Write(p.entry(index))
	}
	hash.Write([]byte(`],"metadata":`))
	hash.Write(canonicalBytes(metadata, ""))
	hash.Write([]byte(`,"strategy":`))
	hash.Write(canonicalBytes(strategy, ""))
	hash.Write([]byte("}"))
	return closure{strategy: strategy, indices: indices, origins: origins, also: also, digest: "sha256:" + hex.EncodeToString(hash.Sum(nil))}
}

func slicesKeys[K comparable](set map[K]bool) []K {
	keys := make([]K, 0, len(set))
	for key := range set {
		keys = append(keys, key)
	}
	return keys
}
