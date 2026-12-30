package harnessplan

import (
	"cmp"
	"encoding/json"
	"errors"
	"fmt"
	"maps"
	"slices"
	"strconv"
	"strings"

	"github.com/JochiRaider/cartulary/internal/testutil/goenv"
	"github.com/JochiRaider/cartulary/internal/testutil/harnessrows"
	"github.com/JochiRaider/cartulary/internal/testutil/runcontext"
)

// ErrSelection reports a selection the planner cannot compile.
var ErrSelection = errors.New("invalid harness selection")

// clusterKeyEnvironment names, in a unit's command environment, the
// PostgreSQL cluster resident its fixture lease uses, so the fixture broker
// allocates exactly the cluster the plan accounts for.
const clusterKeyEnvironment = "CARTULARY_POSTGRES_CLUSTER_KEY"

// rowRunner is the JavaScript row runner, which runs Vitest and shell rows.
// It takes no arguments: the runtime hands it its unit's row bindings.
const rowRunner = "tools/harness/execution/runners/row-runner-cli.mjs"

// Selection names what to compile: catalog rows and operations or private
// target unions. Preparation resolves public commands, owner slices and
// command inputs into this form.
type Selection struct {
	Rows    []string
	Targets []string
	// Forwarded are public command inputs passed to the selected operations'
	// commands (not to the operations they depend on).
	Forwarded map[string]string
	// BrowserMode is set when the command runs browser stages in a mode of
	// its own (snapshot_update).
	BrowserMode string
	// difference is set for a selection the planner derives from two
	// aggregates. Its rows and operations are the difference of two compiled
	// graphs, so preparation settles them once it knows the compile options.
	difference *AggregateDifference
	// affected is set for the affected set of a change in an aggregate
	// (REQ-880). Its rows and operations depend on the source snapshot, so
	// preparation settles them once it has captured it.
	affected *AffectedRequest
}

// Options are the per-invocation facts compilation depends on.
type Options struct {
	// CPUTokens bounds a unit's CPU claim (the snapshot's cpu_tokens).
	CPUTokens int64
	// GoEnvironment is the pinned Go environment builds and tests share
	// (goenv, tools/toolchain_pins.json).
	GoEnvironment map[string]string
	// GoShuffleSeed, when set, orders Go tests with that seed.
	GoShuffleSeed string
	// AttachedServices is set when units borrow a persistent local service
	// session: its shared allocations are held by that session, not the run.
	AttachedServices bool
	// BrowserLanes bounds how many ordinary browser groups run at once; zero
	// takes the topology's default.
	BrowserLanes int
	// BrowserMode is the selection's browser mode.
	BrowserMode string
	// ReplacedGoldens are the committed goldens a snapshot update writes
	// anew although they pass, in order.
	ReplacedGoldens []string
}

// Compile turns a selection into a work graph.
func Compile(in *Inputs, selection Selection, options Options) (*Graph, error) {
	if options.CPUTokens < 1 || options.GoEnvironment["GOTOOLCHAIN"] == "" {
		return nil, fmt.Errorf("%w: compilation needs CPU tokens and the pinned Go environment", ErrSelection)
	}
	if seed := options.GoShuffleSeed; seed != "" {
		if value, err := strconv.ParseInt(seed, 10, 32); err != nil || value < 1 || strconv.FormatInt(value, 10) != seed {
			return nil, fmt.Errorf("%w: GO_SHUFFLE_SEED must be an integer from 1 to 2147483647", ErrSelection)
		}
	}
	if options.BrowserLanes < 1 {
		options.BrowserLanes = int(in.Topology.BrowserLanePolicy.Default)
	}
	options.BrowserMode = selection.BrowserMode
	c := &compiler{in: in, options: options, units: map[string]*Unit{}, targets: map[string][]string{}, rows: map[string]*Row{}, shellRows: map[string][]*Row{},
		selected: map[string]bool{}, forwarded: selection.Forwarded, assigned: map[string]string{}, planned: map[string]plannedUnit{}, browser: map[string]*browserCohort{}}
	for i := range in.Catalog.Rows {
		row := &in.Catalog.Rows[i]
		c.rows[row.RowID] = row
		if row.Runner == RunnerShell {
			c.shellRows[row.Selector.OperationID] = append(c.shellRows[row.Selector.OperationID], row)
		}
	}
	if len(selection.Rows) == 0 && len(selection.Targets) == 0 {
		return nil, fmt.Errorf("%w: the selection is empty", ErrSelection)
	}
	for _, target := range selection.Targets {
		c.selected[target] = true
	}
	// Every Go and Vitest row the selection reaches is packed in one pass, so
	// a row reached twice (selected, required by a policy, named by a union)
	// is bound to exactly one unit.
	reached, err := c.reach(selection)
	if err != nil {
		return nil, err
	}
	if err := c.assign(reached); err != nil {
		return nil, err
	}
	for _, target := range dedupe(selection.Targets) {
		if _, err := c.target(target, nil); err != nil {
			return nil, err
		}
	}
	if len(selection.Rows) != 0 {
		if _, err := c.compileRows(selection.Rows, nil); err != nil {
			return nil, err
		}
	}
	if err := c.browserFinalizers(); err != nil {
		return nil, err
	}
	if err := c.waitForProducers(); err != nil {
		return nil, err
	}
	c.pinGoEnvironment()
	graph := &Graph{Units: c.units}
	if err := graph.validate(); err != nil {
		return nil, err
	}
	graph.finalize()
	return graph, nil
}

// pinGoEnvironment gives every unit that runs a command the whole pinned Go
// environment (G104, G110): the toolchain, the cryptographic module, cgo off,
// no environment file or workspace, the platform and the one flag. Any unit
// may start a Go command at any depth, and what that command builds or
// analyses must follow from the unit's key, not from the host's C compiler or
// the user's Go environment file. A unit that sets a variable itself keeps
// its value (a race unit's cgo), and a tool that sets GOFLAGS extends it.
func (c *compiler) pinGoEnvironment() {
	for _, unit := range c.units {
		if unit.Command.Executable == "" {
			continue
		}
		if unit.Command.Environment == nil {
			unit.Command.Environment = map[string]string{}
		}
		for name, value := range c.options.GoEnvironment {
			if _, set := unit.Command.Environment[name]; !set {
				unit.Command.Environment[name] = value
			}
		}
	}
}

type compiler struct {
	in        *Inputs
	options   Options
	units     map[string]*Unit
	targets   map[string][]string // target name -> its end units
	rows      map[string]*Row
	shellRows map[string][]*Row // operation -> shell rows that report it
	selected  map[string]bool   // operations and unions named by the selection
	forwarded map[string]string // inputs forwarded to selected operations
	// assigned binds each reached Go and Vitest row to its planned unit;
	// planned holds each planned unit's contract key, contract and rows.
	assigned map[string]string
	planned  map[string]plannedUnit
	browser  map[string]*browserCohort
}

// plannedUnit is a runner unit whose rows are assigned but which is built
// only when something needs it.
type plannedUnit struct {
	contract contract
	rows     []*Row
}

// reach collects every row the selection reaches: its rows, union members,
// policies' required rows, and the rows reached through the targets that
// rows and policies wait for. It compiles nothing.
func (c *compiler) reach(selection Selection) ([]*Row, error) {
	var rows []*Row
	seenRows, seenTargets := map[string]bool{}, map[string]bool{}
	var walkTarget func(string) error
	addRow := func(id string) error {
		row, ok := c.rows[id]
		if !ok {
			return fmt.Errorf("%w: unknown row %s", ErrSelection, id)
		}
		if seenRows[id] {
			return nil
		}
		seenRows[id] = true
		if row.Runner == RunnerShell {
			return walkTarget(row.Selector.OperationID)
		}
		rows = append(rows, row)
		if row.Runner != RunnerGo && row.Runner != RunnerVitest {
			return nil
		}
		targets := append(slices.Clone(row.PreparationOperations), c.in.Owner.InvocationPolicies[row.Runner].PreparationOperations...)
		if len(row.ServiceDependencies) != 0 {
			targets = append(targets, "harness.test_service_images")
		}
		for _, binary := range c.in.Topology.RuntimeBinaries {
			if slices.Contains(row.RuntimeBinaryIDs, binary.ID) {
				targets = append(targets, binary.ProducerOperation)
			}
		}
		for _, target := range targets {
			if err := walkTarget(target); err != nil {
				return err
			}
		}
		return nil
	}
	walkPolicy := func(name string) error {
		policy, ok := c.in.Owner.PolicyUnits[name]
		if !ok {
			return nil
		}
		for _, need := range policy.Needs {
			if err := walkTarget(need); err != nil {
				return err
			}
		}
		for _, required := range policy.RequiredRows {
			if err := addRow(required.RowID); err != nil {
				return err
			}
		}
		return nil
	}
	walkTarget = func(name string) error {
		if seenTargets[name] {
			return nil
		}
		seenTargets[name] = true
		if members, ok := c.in.Owner.TargetMembers[name]; ok {
			for _, member := range members {
				var err error
				switch {
				case member.RowID != "":
					err = addRow(member.RowID)
				case member.Catalog != nil:
					for _, id := range c.in.catalogRows(*member.Catalog) {
						if err = addRow(id); err != nil {
							break
						}
					}
				case member.OperationID != "":
					err = walkTarget(member.OperationID)
				default:
					err = walkTarget(member.Name)
				}
				if err != nil {
					return err
				}
			}
			return walkPolicy(name)
		}
		if _, ok := c.in.Owner.Operations[name]; ok {
			for _, row := range c.shellRows[name] {
				seenRows[row.RowID] = true
			}
			return walkPolicy(name)
		}
		return fmt.Errorf("%w: unknown target %s", ErrSelection, name)
	}
	for _, target := range dedupe(selection.Targets) {
		if err := walkTarget(target); err != nil {
			return nil, err
		}
	}
	for _, id := range dedupe(selection.Rows) {
		if err := addRow(id); err != nil {
			return nil, err
		}
	}
	return rows, nil
}

// target compiles an operation or a private union and returns its end units:
// the units in its closure that no other unit of the closure needs.
func (c *compiler) target(name string, stack []string) ([]string, error) {
	if ends, ok := c.targets[name]; ok {
		return ends, nil
	}
	if slices.Contains(stack, name) {
		return nil, fmt.Errorf("%w: dependency cycle %s", ErrSelection, strings.Join(append(stack, name), " -> "))
	}
	stack = append(slices.Clone(stack), name)
	var ends []string
	var err error
	if members, ok := c.in.Owner.TargetMembers[name]; ok {
		ends, err = c.union(name, members, stack)
	} else if _, ok := c.in.Owner.Operations[name]; ok {
		var id string
		id, err = c.operation(name, stack)
		ends = []string{id}
	} else {
		err = fmt.Errorf("%w: unknown target %s", ErrSelection, name)
	}
	if err != nil {
		return nil, err
	}
	c.targets[name] = ends
	return ends, nil
}

// union expands a private target's members and attaches the union's own
// policy needs to the member units that have no needs inside the union.
func (c *compiler) union(name string, members []TargetMember, stack []string) ([]string, error) {
	var rows, ids []string
	for _, member := range members {
		switch {
		case member.RowID != "":
			rows = append(rows, member.RowID)
		case member.Catalog != nil:
			selected := c.in.catalogRows(*member.Catalog)
			if len(selected) == 0 {
				return nil, fmt.Errorf("%w: target %s selects no catalog rows", ErrSelection, name)
			}
			rows = append(rows, selected...)
		default:
			operation := member.Name
			if member.OperationID != "" {
				operation = member.OperationID
			}
			ends, err := c.target(operation, stack)
			if err != nil {
				return nil, err
			}
			ids = append(ids, ends...)
		}
	}
	if len(rows) != 0 {
		units, err := c.compileRows(dedupe(rows), stack)
		if err != nil {
			return nil, err
		}
		ids = append(ids, units...)
	}
	ids = dedupe(ids)
	if policy, ok := c.in.Owner.PolicyUnits[name]; ok {
		needs, err := c.needs(policy, stack)
		if err != nil {
			return nil, err
		}
		for _, id := range ids {
			if unit := c.units[id]; len(unit.Needs) == 0 {
				unit.Needs = needs
			}
		}
	}
	return ends(c.units, ids), nil
}

// catalogRows selects rows by runner and, for Go, by suite.
func (in *Inputs) catalogRows(member CatalogMember) []string {
	var rows []string
	for _, row := range in.Catalog.Rows {
		if row.Runner != member.Runner {
			continue
		}
		if len(member.Stages) != 0 && !slices.Contains(member.Stages, row.Selector.Stage) {
			continue
		}
		if member.GoSuite != "" && goSuite(row) != member.GoSuite {
			continue
		}
		rows = append(rows, row.RowID)
	}
	return rows
}

// goSuite routes a Go row to a backend suite. The catalog encodes the suite
// in the family name's last segment; integration support rows count as
// integration.
func goSuite(row Row) string {
	if row.EvidenceClass == "unit" && row.RuntimeProfileID == "none" {
		return "unit"
	}
	switch family := row.FamilyID[strings.LastIndex(row.FamilyID, ".")+1:]; family {
	case "engine", "fixtures", "support_unit", "unit":
		return "unit"
	case "storage", "store":
		return "store"
	case "process":
		return "process"
	default:
		return "integration"
	}
}

// needs compiles a policy's needs and required rows and returns the end
// units a dependent waits for.
func (c *compiler) needs(policy PolicyUnit, stack []string) ([]string, error) {
	var ids []string
	for _, need := range policy.Needs {
		ends, err := c.target(need, stack)
		if err != nil {
			return nil, err
		}
		ids = append(ids, ends...)
	}
	if len(policy.RequiredRows) != 0 {
		rows := make([]string, len(policy.RequiredRows))
		for i, required := range policy.RequiredRows {
			rows[i] = required.RowID
		}
		units, err := c.compileRows(rows, stack)
		if err != nil {
			return nil, err
		}
		ids = append(ids, units...)
	}
	return dedupe(ids), nil
}

// operation compiles one operation unit. An operation runs under its own
// policy unit; there is no default policy. Shell rows that report the
// operation bind to its unit, and the unit then publishes their evidence.
func (c *compiler) operation(id string, stack []string) (string, error) {
	unitID := "operation:" + id
	if _, ok := c.units[unitID]; ok {
		return unitID, nil
	}
	operation := c.in.Owner.Operations[id]
	policy, ok := c.in.Owner.PolicyUnits[id]
	if !ok {
		return "", fmt.Errorf("%w: operation %s has no policy unit", ErrSelection, id)
	}
	needs, err := c.needs(policy, stack)
	if err != nil {
		return "", err
	}
	claims, err := c.claims(policy.ResourceProfileID, policy.ServiceDependencies)
	if err != nil {
		return "", err
	}
	timeout := policy.TimeoutMS
	if timeout == 0 {
		timeout = c.in.Owner.DefaultTimeoutMS
	}
	lease := policy.FixtureLease
	if lease == "" {
		lease = "none"
	}
	residents, cluster := c.residents(unitID, lease, policy.ServiceDependencies, policy.PostgresIsolation, nil)
	unit := &Unit{
		ID: unitID, OwnerID: "harness.command_surface", Kind: operation.Kind, Needs: needs, Claims: claims,
		Residents: residents, FixtureLease: lease,
		ServiceDependencies: slices.Clone(policy.ServiceDependencies), PostgresIsolation: policy.PostgresIsolation,
		CachePolicy: operationCachePolicy(policy), TimeoutMS: timeout, ArtifactOutputs: policy.ReusableArtifactOutputs,
		EvidenceOutputs: slices.Clone(policy.EvidenceOutputs), FailurePolicy: FailurePolicy{BlockDescendants: true},
		EstimatedWorkMS: c.in.operationEstimate(id),
		Command: Command{Executable: "node", Args: []string{"tools/harness/execution/operation-runner-cli.mjs", id}, Environment: runcontext.Context{
			Target: operation.ReportKey, OperationDigest: "sha256:" + digest(operation.Execution),
		}.Apply(runcontext.Services(policy.ServiceDependencies))},
	}
	if cluster != "" {
		unit.Command.Environment[clusterKeyEnvironment] = cluster
	}
	race, err := raceBuild(operation.Execution)
	if err != nil {
		return "", fmt.Errorf("%w: operation %s execution: %v", ErrInput, id, err)
	}
	if race {
		maps.Copy(unit.Command.Environment, c.goEnvironment(true))
	}
	if c.selected[id] {
		for name, value := range c.forwarded {
			unit.Command.Environment[name] = value
		}
	}
	if rows := c.shellRows[id]; len(rows) != 0 {
		for _, row := range rows {
			if row.ResourceProfileID != policy.ResourceProfileID {
				return "", fmt.Errorf("%w: shell row %s resource profile %s disagrees with operation %s policy %s", ErrSelection, row.RowID, row.ResourceProfileID, id, policy.ResourceProfileID)
			}
			unit.RowBindings = append(unit.RowBindings, RowBinding{RowID: row.RowID, Runner: RunnerShell, Selectors: []string{id}})
			unit.EvidenceOutputs = append(unit.EvidenceOutputs, "rows/"+row.RowID+".json")
		}
		if len(rows) == 1 {
			unit.OwnerID = rows[0].OwnerID
		}
		unit.Command.Args = []string{rowRunner}
	}
	c.lock(unit, policy.ResourceProfileID)
	c.units[unitID] = unit
	return unitID, nil
}

// compileRows compiles catalog rows and returns the IDs of their units: a
// shell row's operation unit, or the planned unit a runner row is assigned to.
func (c *compiler) compileRows(ids []string, stack []string) ([]string, error) {
	var units []string
	for _, id := range dedupe(ids) {
		row, ok := c.rows[id]
		if !ok {
			return nil, fmt.Errorf("%w: unknown row %s", ErrSelection, id)
		}
		var unit string
		var err error
		planned, ok := c.assigned[id]
		switch {
		case row.Runner == RunnerShell:
			unit, err = c.operation(row.Selector.OperationID, stack)
		case ok && c.browser[planned] != nil:
			unit, err = c.browserUnit(planned, stack)
		case ok:
			unit, err = c.runnerUnit(planned, stack)
		default:
			err = fmt.Errorf("%w: row %s was compiled without being reached", ErrSelection, id)
		}
		if err != nil {
			return nil, err
		}
		units = append(units, unit)
	}
	return dedupe(units), nil
}

// assign packs the reached Go and Vitest rows into planned units and the
// reached Playwright rows into browser cohorts.
func (c *compiler) assign(rows []*Row) error {
	var runnerRows, browserRows []*Row
	for _, row := range rows {
		switch {
		case row.Runner == RunnerGo, row.Runner == RunnerVitest:
			runnerRows = append(runnerRows, row)
		case row.Runner == RunnerPlaywright:
			browserRows = append(browserRows, row)
		default:
			return fmt.Errorf("%w: %s row %s cannot be packed", ErrInput, row.Runner, row.RowID)
		}
	}
	if err := c.planBrowser(browserRows); err != nil {
		return err
	}
	groups := map[string][]*Row{}
	contracts := map[string]contract{}
	for _, row := range runnerRows {
		contract, err := c.contract(row)
		if err != nil {
			return err
		}
		key := digest(contract)
		groups[key] = append(groups[key], row)
		contracts[key] = contract
	}
	for _, key := range slices.Sorted(maps.Keys(groups)) {
		contract := contracts[key]
		for _, bin := range c.split(c.items(groups[key], contract), contract) {
			rowIDs := make([]string, len(bin))
			for i, row := range bin {
				rowIDs[i] = row.RowID
			}
			slices.Sort(rowIDs)
			id := contract.Runner + ":" + key[:16] + ":" + digest(rowIDs)[:12]
			c.planned[id] = plannedUnit{contract: contract, rows: bin}
			for _, row := range rowIDs {
				c.assigned[row] = id
			}
		}
	}
	return nil
}

// contract is everything that must be equal for rows to share a runner
// invocation: the runner and what it runs (a Go package or a Vitest project),
// profiles, fixture, services, binaries, preparations, cache policy and CPU.
type contract struct {
	Runner                string
	Package               string
	Project               string
	RuntimeProfileID      string
	ResourceProfileID     string
	FixtureCapability     string
	PostgresIsolation     string
	ServiceDependencies   []string
	RuntimeBinaryIDs      []string
	PreparationOperations []string
	CachePolicy           string
	CPUTokens             int64
	Race                  bool
	// Alone is set for rows that need a process of their own: process
	// isolation, a managed process, an explicit execution context, or
	// measurement, which is exempt from the packing bound. A row exception
	// is also alone, so its key and its place outside the boundary do not
	// become those of the rows it would share a unit with.
	Alone string
}

// item is an indivisible piece of a runner invocation: a Go row, or every
// selected row of one Vitest file (the runner runs a file once). memory is
// its rows' share of a unit generation; a row without one adds nothing, and
// its unit claims the whole unit-generation claim.
type item struct {
	rows   []*Row
	work   int64
	memory int64
}

func (c *compiler) contract(row *Row) (contract, error) {
	result := contract{
		Runner: row.Runner, RuntimeProfileID: row.RuntimeProfileID, ResourceProfileID: row.ResourceProfileID,
		FixtureCapability: row.FixtureCapability, PostgresIsolation: row.PostgresIsolation,
		ServiceDependencies: sortedCopy(row.ServiceDependencies), RuntimeBinaryIDs: sortedCopy(row.RuntimeBinaryIDs),
		PreparationOperations: sortedCopy(append(slices.Clone(row.PreparationOperations), c.in.Owner.InvocationPolicies[row.Runner].PreparationOperations...)),
		CachePolicy:           rowCachePolicy(*row),
	}
	switch row.Runner {
	case RunnerGo:
		result.Package = row.Selector.Package
	case RunnerVitest:
		result.Project = row.Selector.ProjectID
	}
	claims, err := c.claims(row.ResourceProfileID, row.ServiceDependencies)
	if err != nil {
		return result, err
	}
	result.CPUTokens = min(c.options.CPUTokens, max(1, claims["cpu"]))
	if context, ok := c.in.Owner.RowExecutionContexts[row.RowID]; ok {
		result.CPUTokens, result.Race, result.Alone = context.CPUTokens, context.GoRace, row.RowID
	}
	if row.ProcessIsolation == "exclusive" || row.FixtureCapability == "managed_process" || row.EvidenceClass == "measurement" || row.ReuseException != "" {
		result.Alone = row.RowID
	}
	return result, nil
}

// operationCachePolicy is how an operation's result may be reused: by the
// rule of the profile the work-graph owner names for it, or never.
func operationCachePolicy(policy PolicyUnit) string {
	if policy.CacheProfile != "" {
		return "content_addressed"
	}
	return "none"
}

// cacheableServiceFixtures are the fixtures whose state a row owns alone: its
// own PostgreSQL generation, a transaction on the shared one, its own
// migration scratch database, or its own object-store namespace
// (TH-HARNESS-REQ-807, amended 2026-11-25 and 2026-11-30).
var cacheableServiceFixtures = []string{"postgres_dedicated", "postgres_transaction", "postgres_migration", "object_store_namespace"}

// rowCachePolicy: Go, Vitest and Playwright rows outside the measurement,
// security, visual and release classes are cacheable when they are
// service-free and fixture-free; Go integration rows also when their only
// fixture is one they own alone; and Playwright rows on the browser stack
// their group owns, without a performance fixture, whose replay republishes
// their results and no renderer or session evidence (G116). Process
// exclusivity decides where a row runs, not what its result depends on.
// Lifecycle, managed-process and destructive work stays uncached, and so
// does a row whose reuse exception says its outcome depends on the host or
// the clock.
func rowCachePolicy(row Row) string {
	if row.Runner != RunnerGo && row.Runner != RunnerVitest && row.Runner != RunnerPlaywright || row.ReuseException == reasonHostState ||
		slices.Contains([]string{"measurement", "security", "visual", "release"}, row.EvidenceClass) {
		return "none"
	}
	if row.Runner == RunnerPlaywright {
		if row.FixtureCapability == "browser_stack" && row.FixtureProfileID == "" {
			return "content_addressed"
		}
		return "none"
	}
	if row.FixtureCapability == "none" && len(row.ServiceDependencies) == 0 {
		return "content_addressed"
	}
	if row.Runner == RunnerGo && row.EvidenceClass == "integration" && slices.Contains(cacheableServiceFixtures, row.FixtureCapability) {
		return "content_addressed"
	}
	return "none"
}

// items divides a contract group into indivisible items: one per Go row,
// one per Vitest file.
func (c *compiler) items(rows []*Row, contract contract) []item {
	byKey := map[string]*item{}
	var keys []string
	for _, row := range rows {
		key := row.RowID
		if contract.Runner == RunnerVitest {
			key = row.Selector.File
		}
		if byKey[key] == nil {
			byKey[key] = &item{}
			keys = append(keys, key)
		}
		byKey[key].rows = append(byKey[key].rows, row)
		byKey[key].work += c.estimate(*row)
		if share, ok := c.in.generationShare(row.RowID); ok {
			byKey[key].memory += share
		}
	}
	items := make([]item, len(keys))
	for i, key := range keys {
		items[i] = *byKey[key]
	}
	return items
}

// split divides a contract group into balanced units: as many as the work
// needs at the runner's target size and, for units on their own PostgreSQL
// generation, as many as their memory needs within the generation budget,
// each item placed largest-first where it least raises the larger of the two
// loads. Units are added until no unit of more than one item exceeds the
// memory budget (TH-HARNESS-REQ-865).
func (c *compiler) split(items []item, contract contract) [][]*Row {
	target, budget := c.unitTarget(contract), c.memoryBudget(contract)
	size := func(work, memory int64) float64 {
		load := float64(work) / float64(target)
		if budget > 0 {
			load = max(load, float64(memory)/float64(budget))
		}
		return load
	}
	slices.SortFunc(items, func(a, b item) int {
		return cmp.Or(cmp.Compare(size(b.work, b.memory), size(a.work, a.memory)), strings.Compare(a.rows[0].RowID, b.rows[0].RowID))
	})
	var work, memory int64
	for _, item := range items {
		work, memory = work+item.work, memory+item.memory
	}
	count := max(1, int((work+target-1)/target))
	if budget > 0 {
		count = max(count, int((memory+budget-1)/budget))
	}
	if contract.Alone != "" {
		count = len(items)
	}
	for count = min(count, len(items)); ; count++ {
		bins := make([][]*Row, count)
		works, memories, sizes := make([]int64, count), make([]int64, count), make([]int, count)
		for _, item := range items {
			least := 0
			for i := range bins {
				if size(works[i]+item.work, memories[i]+item.memory) < size(works[least]+item.work, memories[least]+item.memory) {
					least = i
				}
			}
			bins[least] = append(bins[least], item.rows...)
			works[least], memories[least], sizes[least] = works[least]+item.work, memories[least]+item.memory, sizes[least]+1
		}
		over := false
		for i := range bins {
			over = over || budget > 0 && sizes[i] > 1 && memories[i] > budget
		}
		if !over || count == len(items) {
			return bins
		}
	}
}

// memoryBudget is the share of memory the rows of one unit generation may
// project: the generation budget less the base. Units without their own
// generation, or before a base is observed, have none.
func (c *compiler) memoryBudget(contract contract) int64 {
	if contract.PostgresIsolation != "exclusive" || !slices.Contains(contract.ServiceDependencies, "postgres") || len(c.in.Estimates.GenerationBase) == 0 {
		return 0
	}
	return max(0, c.in.generationBudget()-slices.Max(c.in.Estimates.GenerationBase))
}

// unitTarget is a unit's size target: the Vitest invocation policy's, or for
// Go the owner's, smaller for units on the heavy PostgreSQL lane.
func (c *compiler) unitTarget(contract contract) int64 {
	if contract.Runner == RunnerVitest {
		return c.in.Owner.InvocationPolicies[RunnerVitest].UnitTargetMS
	}
	claims, _ := c.claims(contract.ResourceProfileID, nil)
	if claims["postgres_heavy"] > 0 {
		return c.in.Owner.GoHeavyUnitTargetMS
	}
	return c.in.Owner.GoUnitTargetMS
}

func (c *compiler) estimate(row Row) int64 { return c.in.rowEstimate(row) }

// runnerUnit builds a planned Go or Vitest unit. Its ID is the digest of
// its contract and row set.
func (c *compiler) runnerUnit(id string, stack []string) (string, error) {
	if _, ok := c.units[id]; ok {
		return id, nil
	}
	contract, rows := c.planned[id].contract, c.planned[id].rows
	rowIDs := make([]string, len(rows))
	owners := map[string]bool{}
	work := int64(0)
	for i, row := range rows {
		rowIDs[i] = row.RowID
		owners[row.OwnerID] = true
		work += c.estimate(*row)
	}
	slices.Sort(rowIDs)
	var needs []string
	targets := slices.Clone(contract.PreparationOperations)
	if len(contract.ServiceDependencies) != 0 {
		targets = append(targets, "harness.test_service_images")
	}
	for _, binary := range c.in.Topology.RuntimeBinaries {
		if slices.Contains(contract.RuntimeBinaryIDs, binary.ID) {
			targets = append(targets, binary.ProducerOperation)
		}
	}
	for _, target := range dedupe(targets) {
		ends, err := c.target(target, stack)
		if err != nil {
			return "", err
		}
		needs = append(needs, ends...)
	}
	claims, err := c.claims(contract.ResourceProfileID, contract.ServiceDependencies)
	if err != nil {
		return "", err
	}
	claims["cpu"] = contract.CPUTokens
	policy := c.in.Owner.InvocationPolicies[contract.Runner]
	for resource, amount := range policy.CoordinatorClaims {
		claims[resource] += amount
	}
	claims["cpu"] = min(claims["cpu"], c.options.CPUTokens)
	environment := fixtureEnvironment(contract.FixtureCapability, contract.ServiceDependencies)
	residents, cluster := c.residents(id, contract.FixtureCapability, contract.ServiceDependencies, contract.PostgresIsolation, rowIDs)
	if cluster != "" {
		environment[clusterKeyEnvironment] = cluster
	}
	switch contract.Runner {
	case RunnerGo:
		maps.Copy(environment, c.goEnvironment(contract.Race))
		environment["GOMAXPROCS"] = strconv.FormatInt(contract.CPUTokens, 10)
	case RunnerVitest:
		runcontext.Context{Target: "frontend-unit"}.Apply(environment)
		environment["VITEST_MAX_WORKERS"] = "1"
	}
	owner := "harness.command_surface"
	if len(owners) == 1 {
		owner = rows[0].OwnerID
	}
	unit := &Unit{
		ID: id, OwnerID: owner, Kind: "runner", Needs: dedupe(needs), Claims: claims,
		Residents: residents, FixtureLease: contract.FixtureCapability,
		ServiceDependencies: contract.ServiceDependencies, PostgresIsolation: contract.PostgresIsolation, CachePolicy: contract.CachePolicy,
		TimeoutMS: c.timeout(contract.ResourceProfileID), RuntimeBinaryIDs: contract.RuntimeBinaryIDs,
		FailurePolicy: FailurePolicy{BlockDescendants: true}, EstimatedWorkMS: policy.StartupMS + work + policy.CleanupMS,
		Command: Command{Executable: "node", Args: []string{rowRunner}, Environment: environment},
	}
	if contract.Runner == RunnerGo {
		if unit.Command, err = c.goCommand(contract, rows, claims["cpu"], environment); err != nil {
			return "", err
		}
	}
	for _, rowID := range rowIDs {
		row := c.rows[rowID]
		binding := RowBinding{RowID: rowID, Runner: contract.Runner}
		switch contract.Runner {
		case RunnerGo:
			binding.Selectors = slices.Clone(row.Selector.Tests)
		case RunnerVitest:
			binding.Selectors, binding.ProjectID, binding.File = slices.Clone(row.Selector.Titles), row.Selector.ProjectID, row.Selector.File
		}
		unit.RowBindings = append(unit.RowBindings, binding)
		unit.EvidenceOutputs = append(unit.EvidenceOutputs, "rows/"+rowID+".json")
	}
	c.lock(unit, contract.ResourceProfileID)
	c.units[id] = unit
	return id, nil
}

// raceBuild reports whether an operation's command is a Go race build. Its
// unit runs under the race environment, as a race Go unit does: the race
// detector needs cgo, and the unit's pinned environment would turn it off.
func raceBuild(raw json.RawMessage) (bool, error) {
	var execution operationExecution
	if err := json.Unmarshal(raw, &execution); err != nil {
		return false, err
	}
	command := execution.Command
	return len(command) > 1 && command[0] == "$(GO)" && slices.Contains(command[1:], "-race"), nil
}

// goEnvironment is the pinned Go environment every Go unit runs under, the
// one store builds use too; a race build enables cgo.
func (c *compiler) goEnvironment(race bool) map[string]string {
	if race {
		return goenv.Race(c.options.GoEnvironment)
	}
	return maps.Clone(c.options.GoEnvironment)
}

// goCommand is a Go unit's exact `go test` invocation (TH-HARNESS-REQ-872):
// its one package, exactly its rows' tests, at most cpu (and never more than
// 16) packages built at once. A package of a registered independent module
// runs inside that module with its own requirements.
func (c *compiler) goCommand(contract contract, rows []*Row, cpu int64, environment map[string]string) (Command, error) {
	var tests []string
	for _, row := range rows {
		tests = append(tests, row.Selector.Tests...)
	}
	directory, pkg, err := c.in.goModule(contract.Package)
	if err != nil {
		return Command{}, err
	}
	var args []string
	if directory != "" {
		args = append(args, "-C", directory)
	}
	args = append(args, "test")
	if directory != "" {
		args = append(args, "-mod=readonly")
	}
	args = append(args, "-json", "-count=1")
	if contract.Race {
		args = append(args, "-race")
	}
	if c.options.GoShuffleSeed != "" {
		args = append(args, "-shuffle="+c.options.GoShuffleSeed)
	}
	args = append(args, fmt.Sprintf("-p=%d", min(cpu, 16)), "-run", harnessrows.RunPattern(tests), pkg)
	return Command{Executable: "go", Args: args, Environment: environment}, nil
}

func fixtureEnvironment(capability string, services []string) map[string]string {
	environment := runcontext.Services(services)
	environment["CARTULARY_FIXTURE_CAPABILITY"] = capability
	switch capability {
	case "postgres_transaction":
		environment["CARTULARY_POSTGRES_FIXTURE_POLICY_DEFAULT"] = "transaction"
	case "postgres_dedicated", "postgres_migration":
		environment["CARTULARY_POSTGRES_FIXTURE_POLICY_DEFAULT"] = "template_clone"
	}
	return environment
}

// claims is a resource profile's claims raised to each service's minimums.
func (c *compiler) claims(profileID string, services []string) (map[string]int64, error) {
	index := slices.IndexFunc(c.in.Topology.ResourceProfiles, func(p ResourceProfile) bool { return p.ID == profileID })
	if index < 0 {
		return nil, fmt.Errorf("%w: unknown resource profile %s", ErrSelection, profileID)
	}
	claims := maps.Clone(c.in.Topology.ResourceProfiles[index].ResourceClaims)
	for _, service := range services {
		for resource, minimum := range c.in.Topology.ServiceResourceMinimums[service] {
			claims[resource] = max(claims[resource], minimum)
		}
	}
	return claims, nil
}

// residents names the physical allocations a unit's fixture lease creates
// or borrows, and returns its PostgreSQL cluster: its own generation or the
// shared one, and the shared object store. Shared allocations of an attached
// service session belong to that session. A unit without a fixture lease
// manages or attaches to its services itself and has no residents.
// An exclusive generation is sized from its rows' observed footprints
// (generationClaims), the shared one by its topology profile.
func (c *compiler) residents(unitID, lease string, services []string, isolation string, rowIDs []string) ([]Resident, string) {
	var residents []Resident
	if lease == "none" {
		return nil, ""
	}
	shared := ScopeGraph
	if c.options.AttachedServices {
		shared = ScopeAttached
	}
	physical := c.in.Topology.PhysicalResourceClaims
	if slices.Contains(services, "object_store") {
		residents = append(residents, Resident{Key: "object_store:shared", Scope: shared, Claims: maps.Clone(physical["object_store"])})
	}
	switch isolation {
	case "exclusive":
		cluster := "postgres:unit:" + unitID
		return append(residents, Resident{Key: cluster, Scope: ScopeUnit, Claims: c.in.generationClaims(rowIDs)}), cluster
	case "shared":
		return append(residents, Resident{Key: "postgres:shared", Scope: shared, Claims: maps.Clone(physical["postgres_shared"])}), "postgres:shared"
	}
	return residents, ""
}

// lock takes the shared host-activity lock for any unit with claims; the
// quiet-capacity profile takes it exclusively.
func (c *compiler) lock(unit *Unit, profileID string) {
	switch {
	case profileID == "credential_capacity_quiet":
		unit.ExclusiveLocks = []string{"host_activity"}
	case len(unit.Claims) != 0:
		unit.SharedLocks = []string{"host_activity"}
	}
}

// ends returns the units among ids that no other unit among ids needs.
func ends(units map[string]*Unit, ids []string) []string {
	needed := map[string]bool{}
	for _, id := range ids {
		for _, need := range units[id].Needs {
			needed[need] = true
		}
	}
	var result []string
	for _, id := range ids {
		if !needed[id] {
			result = append(result, id)
		}
	}
	return result
}

func dedupe(values []string) []string {
	result := slices.Clone(values)
	slices.Sort(result)
	return slices.Compact(result)
}

func sortedCopy(values []string) []string {
	if len(values) == 0 {
		return []string{}
	}
	return dedupe(values)
}
