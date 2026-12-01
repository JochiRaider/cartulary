package harnessplan

import (
	"fmt"
	"slices"
)

// Fixed planning vocabularies.
var (
	postgresIsolations = []string{"none", "shared", "exclusive"}
	processIsolations  = []string{"", "exclusive"}
)

// requiredCapacityPolicies are the capacity rules capture resolves.
var requiredCapacityPolicies = []string{"cpu_tokens", "io_tokens", "memory_bytes", "object_store_lanes", "port_lanes", "postgres_heavy_lanes", "postgres_lanes", "process_slots", "writable_volume"}

// validate checks every invariant planning depends on, so the planner can
// index the model without defensive lookups.
func (in *Inputs) validate() error {
	fail := func(source, format string, args ...any) error {
		return fmt.Errorf("%w: %s: %s", ErrInput, source, fmt.Sprintf(format, args...))
	}
	for _, name := range requiredCapacityPolicies {
		if _, ok := in.Registry.CapacityPolicies[name]; !ok {
			return fail(registryPath, "missing capacity policy %s", name)
		}
	}
	// A browser reset runs once, and its backend drain outlasts the shutdown
	// deadline the harness configures for every backend by the declared
	// margin (NLSpec §12.5).
	reset := in.Topology.BrowserResetPolicy
	for _, name := range []string{"backend_drain_timeout_ms", "backend_shutdown_drain_seconds", "backend_drain_margin_ms",
		"database_reset_timeout_ms", "backend_readiness_timeout_ms", "evidence_overhead_timeout_ms"} {
		if reset[name] <= 0 {
			return fail(topologyPath, "browser reset policy needs a positive %s", name)
		}
	}
	if reset["max_attempts"] != 1 {
		return fail(topologyPath, "browser reset policy must declare one attempt")
	}
	if reset["backend_drain_timeout_ms"] <= reset["backend_shutdown_drain_seconds"]*1000+reset["backend_drain_margin_ms"] {
		return fail(topologyPath, "browser reset drain must exceed the backend shutdown deadline by its margin")
	}
	resources := map[string]bool{}
	for _, profile := range in.Topology.ResourceProfiles {
		if resources[profile.ID] {
			return fail(topologyPath, "duplicate resource profile %s", profile.ID)
		}
		resources[profile.ID] = true
	}
	runtimes := map[string]bool{}
	for _, profile := range in.Topology.RuntimeProfiles {
		runtimes[profile.ID] = true
	}
	binaries := map[string]RuntimeBinary{}
	for _, binary := range in.Topology.RuntimeBinaries {
		binaries[binary.ID] = binary
	}
	for id, binary := range binaries {
		if _, ok := in.Owner.Operations[binary.ProducerOperation]; !ok {
			return fail(topologyPath, "runtime binary %s names unknown producer %s", id, binary.ProducerOperation)
		}
	}
	services := in.Topology.ServiceResourceMinimums
	checkServices := func(source, subject string, deps []string, isolation string) error {
		if !slices.Contains(postgresIsolations, isolation) {
			return fail(source, "%s: unknown postgres_isolation %q", subject, isolation)
		}
		for _, service := range deps {
			if _, ok := services[service]; !ok {
				return fail(source, "%s: unknown service %s", subject, service)
			}
		}
		if slices.Contains(deps, "postgres") != (isolation != "none") {
			return fail(source, "%s: postgres_isolation %q disagrees with its service dependencies", subject, isolation)
		}
		return nil
	}

	owner := in.Owner
	if owner.DefaultTimeoutMS <= 0 || owner.AgingQuantumMS <= 0 || owner.GoUnitTargetMS <= 0 || owner.GoHeavyUnitTargetMS <= 0 {
		return fail(ownerPath, "default timeout, aging quantum and Go unit targets must be positive")
	}
	if _, ok := owner.InvocationPolicies[RunnerGo]; !ok {
		return fail(ownerPath, "missing the go invocation policy")
	}
	for _, runner := range []string{RunnerVitest, RunnerPlaywright} {
		if owner.InvocationPolicies[runner].UnitTargetMS <= 0 {
			return fail(ownerPath, "the %s invocation policy needs a positive unit target", runner)
		}
	}
	for runner, policy := range owner.InvocationPolicies {
		for _, id := range policy.PreparationOperations {
			if _, ok := owner.Operations[id]; !ok {
				return fail(ownerPath, "the %s invocation policy prepares unknown operation %s", runner, id)
			}
		}
	}
	for id, unit := range owner.PolicyUnits {
		subject := "policy unit " + id
		if _, ok := owner.Operations[id]; !ok {
			return fail(ownerPath, "%s has no operation", subject)
		}
		if !resources[unit.ResourceProfileID] {
			return fail(ownerPath, "%s: unknown resource profile %s", subject, unit.ResourceProfileID)
		}
		if unit.EstimatedWorkMS <= 0 {
			return fail(ownerPath, "%s: estimated_work_ms must be positive", subject)
		}
		if err := checkServices(ownerPath, subject, unit.ServiceDependencies, unit.PostgresIsolation); err != nil {
			return err
		}
		for _, need := range unit.Needs {
			_, operation := owner.Operations[need]
			_, union := owner.TargetMembers[need]
			if !operation && !union {
				return fail(ownerPath, "%s needs %s, which is neither an operation nor a target", subject, need)
			}
		}
	}
	tiers := map[string]bool{}
	for _, tier := range owner.TierOrder {
		tiers[tier] = true
	}
	for name, difference := range owner.AggregateDifferences {
		_, operation := owner.Operations[name]
		_, union := owner.TargetMembers[name]
		if operation || union {
			return fail(ownerPath, "aggregate difference %s is also an operation or a target", name)
		}
		// Only work above the lower aggregate's tier can lie beyond it.
		high, known := owner.AggregateTiers[difference.Aggregate]
		low, base := owner.AggregateTiers[difference.Beyond]
		if !known || !base || slices.Index(owner.TierOrder, high) <= slices.Index(owner.TierOrder, low) {
			return fail(ownerPath, "aggregate difference %s needs an aggregate above the one it leaves out", name)
		}
	}
	for target, tier := range owner.AggregateTiers {
		if !tiers[tier] {
			return fail(ownerPath, "aggregate %s uses unknown tier %s", target, tier)
		}
		for _, root := range owner.AggregatePolicyRoots[target] {
			_, scheduled := owner.PolicyUnits[root]
			_, union := owner.TargetMembers[root]
			if !scheduled && !union {
				return fail(ownerPath, "aggregate %s root %s is neither a policy unit nor a target", target, root)
			}
		}
	}

	rows := map[string]bool{}
	owners := map[string]bool{}
	for _, registered := range in.Catalog.Owners {
		owners[registered.OwnerID] = true
	}
	for _, row := range in.Catalog.Rows {
		source := "catalog row " + row.RowID
		if rows[row.RowID] {
			return fail(catalogRegistryPath, "duplicate row %s", row.RowID)
		}
		rows[row.RowID] = true
		if !owners[row.OwnerID] {
			return fail(catalogRegistryPath, "%s: unregistered owner %s", source, row.OwnerID)
		}
		if row.Status != "active" {
			return fail(catalogRegistryPath, "%s: status %q is not active", source, row.Status)
		}
		if err := row.Selector.check(row.Runner, owner.Operations); err != nil {
			return fail(catalogRegistryPath, "%s: %v", source, err)
		}
		if !resources[row.ResourceProfileID] {
			return fail(catalogRegistryPath, "%s: unknown resource profile %s", source, row.ResourceProfileID)
		}
		if !runtimes[row.RuntimeProfileID] {
			return fail(catalogRegistryPath, "%s: unknown runtime profile %s", source, row.RuntimeProfileID)
		}
		if !slices.Contains(processIsolations, row.ProcessIsolation) {
			return fail(catalogRegistryPath, "%s: unknown process_isolation %q", source, row.ProcessIsolation)
		}
		if row.AggregatePlacement != "explicit_only" && !tiers[row.AggregatePlacement] {
			return fail(catalogRegistryPath, "%s: unknown aggregate placement %q", source, row.AggregatePlacement)
		}
		if _, ok := owner.EvidenceEstimatesMS[row.EvidenceClass]; !ok && row.EstimatedWorkMS == 0 {
			return fail(catalogRegistryPath, "%s: evidence class %s has no estimate", source, row.EvidenceClass)
		}
		if err := checkServices(catalogRegistryPath, source, row.ServiceDependencies, row.PostgresIsolation); err != nil {
			return err
		}
		for _, id := range row.RuntimeBinaryIDs {
			if _, ok := binaries[id]; !ok {
				return fail(catalogRegistryPath, "%s: unknown runtime binary %s", source, id)
			}
		}
		for _, id := range row.PreparationOperations {
			if _, ok := owner.Operations[id]; !ok {
				return fail(catalogRegistryPath, "%s: unknown preparation operation %s", source, id)
			}
		}
	}
	for id, unit := range owner.PolicyUnits {
		for _, required := range unit.RequiredRows {
			if !rows[required.RowID] {
				return fail(ownerPath, "policy unit %s requires unknown row %s", id, required.RowID)
			}
		}
	}
	for id := range owner.RowExecutionContexts {
		if !rows[id] {
			return fail(ownerPath, "row execution context names unknown row %s", id)
		}
	}
	for _, name := range owner.ExplicitSelections {
		if _, ok := owner.TargetMembers[name]; !ok {
			return fail(ownerPath, "explicit selection %s is not a target", name)
		}
	}
	for name, members := range owner.TargetMembers {
		for _, member := range members {
			switch {
			case member.Name != "":
				_, operation := owner.Operations[member.Name]
				_, union := owner.TargetMembers[member.Name]
				if !operation && !union {
					return fail(ownerPath, "target %s member %s is neither an operation nor a target", name, member.Name)
				}
			case member.RowID != "":
				if !rows[member.RowID] {
					return fail(ownerPath, "target %s member names unknown row %s", name, member.RowID)
				}
			case member.OperationID != "":
				if _, ok := owner.Operations[member.OperationID]; !ok {
					return fail(ownerPath, "target %s member names unknown operation %s", name, member.OperationID)
				}
			case member.Catalog != nil:
				if !slices.Contains([]string{RunnerGo, RunnerVitest, RunnerPlaywright, RunnerShell}, member.Catalog.Runner) {
					return fail(ownerPath, "target %s member names unknown runner %s", name, member.Catalog.Runner)
				}
			}
		}
	}
	// One home for each reuse fact (G113): the registry says what a profile
	// keys on, an operation names its profile in the owner, a runner's rows
	// take its profile, and a row the rule cannot judge says why in the
	// catalog.
	profiles := map[string]CacheProfile{}
	runners := map[string]string{}
	for _, profile := range in.Cache.Profiles {
		source := "cache profile " + profile.ProfileID
		if _, ok := profiles[profile.ProfileID]; ok {
			return fail(cacheRegistryPath, "duplicate %s", source)
		}
		profiles[profile.ProfileID] = profile
		// A unit-aware profile states its rows' runner; a broad profile may
		// state the scripts and packages an operation runs, whose closures
		// join its roots; a snapshot profile holds everything.
		if !slices.Contains([]string{strategyBroad, strategySnapshot, "unit_aware"}, profile.DependencyStrategy) ||
			profile.DependencyStrategy == "unit_aware" && profile.UnitInputs == nil || profile.DependencyStrategy == strategySnapshot && profile.UnitInputs != nil {
			return fail(cacheRegistryPath, "%s: unknown strategy or unit inputs that disagree with it", source)
		}
		if profile.DependencyStrategy == strategySnapshot && len(profile.InputRoots) != 0 {
			return fail(cacheRegistryPath, "%s: a snapshot profile holds the whole snapshot and names no roots", source)
		}
		// An attested profile keys an operation that builds a sandbox of its
		// own (G120): a broad closure of what it reads, held by the list of
		// inputs its sandbox binds.
		if !slices.Contains([]string{"", enforcementBoundary, enforcementAttested}, profile.Enforcement) ||
			profile.Enforcement == enforcementAttested && (profile.DependencyStrategy != strategyBroad || len(profile.RunnerTypes) != 0) {
			return fail(cacheRegistryPath, "%s: an attested profile is a broad operation profile", source)
		}
		for _, runner := range profile.RunnerTypes {
			if other, ok := runners[runner]; ok {
				return fail(cacheRegistryPath, "%s and %s both cover %s rows", source, other, runner)
			}
			runners[runner] = profile.ProfileID
		}
	}
	named := map[string]bool{}
	for id, unit := range owner.PolicyUnits {
		if unit.CacheProfile == "" {
			continue
		}
		if profile, ok := profiles[unit.CacheProfile]; !ok || len(profile.RunnerTypes) != 0 {
			return fail(ownerPath, "policy unit %s names cache profile %s, which is no registered operation profile", id, unit.CacheProfile)
		}
		named[unit.CacheProfile] = true
	}
	// A profile nothing uses states a reuse that never happens.
	for _, profile := range in.Cache.Profiles {
		if len(profile.RunnerTypes) == 0 && !named[profile.ProfileID] {
			return fail(cacheRegistryPath, "cache profile %s binds no runner and no operation names it", profile.ProfileID)
		}
	}
	for _, row := range in.Catalog.Rows {
		reason := row.ReuseException
		if reason == "" || reason == reasonHostState {
			continue
		}
		if _, known := rowExceptionReasons[reason]; !known {
			return fail(catalogRegistryPath, "row %s gives unknown reuse exception %q", row.RowID, reason)
		}
		if _, covered := runners[row.Runner]; !covered {
			return fail(catalogRegistryPath, "row %s states reuse exception %s, but no cache profile covers %s rows", row.RowID, reason, row.Runner)
		}
	}
	for _, builder := range in.Fixtures.Builders {
		source := "fixture builder " + builder.FixtureProfileID
		if !resources[builder.ResourceProfileID] || !runtimes[builder.RuntimeProfileID] {
			return fail(fixtureBuilderPath, "%s: unknown resource or runtime profile", source)
		}
		if err := checkServices(fixtureBuilderPath, source, builder.ServiceDependencies, builder.PostgresIsolation); err != nil {
			return err
		}
	}
	return in.resolveFixtures()
}

// check enforces the selector fields each runner requires and forbids the
// others, so a row selects exactly one kind of work.
func (s Selector) check(runner string, operations map[string]Operation) error {
	goFields := s.Package != "" || len(s.Tests) != 0
	fileFields := s.File != "" || s.ProjectID != "" || len(s.Titles) != 0
	browserFields := s.Stage != "" || len(s.ScenarioIDs) != 0
	switch runner {
	case RunnerGo:
		if s.Package == "" || len(s.Tests) == 0 || fileFields || browserFields || s.OperationID != "" {
			return fmt.Errorf("go selector needs exactly a package and tests")
		}
	case RunnerVitest:
		if s.File == "" || s.ProjectID == "" || len(s.Titles) == 0 || goFields || browserFields || s.OperationID != "" {
			return fmt.Errorf("vitest selector needs exactly a file, project and titles")
		}
	case RunnerPlaywright:
		if s.File == "" || s.ProjectID == "" || len(s.Titles) == 0 || s.Stage == "" || len(s.ScenarioIDs) == 0 || goFields || s.OperationID != "" {
			return fmt.Errorf("playwright selector needs exactly a file, project, stage, scenarios and titles")
		}
	case RunnerShell:
		if _, ok := operations[s.OperationID]; !ok || goFields || fileFields || browserFields {
			return fmt.Errorf("shell selector needs exactly a known operation")
		}
	default:
		return fmt.Errorf("unknown runner %q", runner)
	}
	return nil
}
