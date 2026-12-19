// Package harnessplan builds the harness work plan from authored inputs.
//
// It replaces the JavaScript work-graph compiler (work-graph overhaul,
// Stage 1). The planner is pure: it reads the authored owner model, execution
// topology, scheduler resource registry and owner catalog, validates the
// invariants planning depends on, and turns a selection into a plan. Schema
// validation of authored inputs stays with the source checks; the planner
// decodes only the fields it uses.
package harnessplan

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"

	"github.com/JochiRaider/cartulary/internal/platform/canonicaljson"
	"github.com/JochiRaider/cartulary/internal/testutil/pgschema"
	"github.com/JochiRaider/cartulary/internal/testutil/schemaids/browsere2ebatchmanifest"
	"github.com/JochiRaider/cartulary/internal/testutil/schemaids/executiontopology"
	"github.com/JochiRaider/cartulary/internal/testutil/schemaids/gomodules"
	"github.com/JochiRaider/cartulary/internal/testutil/schemaids/harnesscacheregistry"
	"github.com/JochiRaider/cartulary/internal/testutil/schemaids/harnessworkgraphowner"
	"github.com/JochiRaider/cartulary/internal/testutil/schemaids/performancefixturebuilderpolicy"
	"github.com/JochiRaider/cartulary/internal/testutil/schemaids/schedulerresourceregistry"
	"github.com/JochiRaider/cartulary/internal/testutil/schemaids/tasksurfaceowner"
)

// Authored input locations, relative to the repository root.
const (
	ownerPath           = "tools/harness_work_graph_owner.json"
	topologyPath        = "tools/execution_topology_manifest.json"
	registryPath        = "tools/scheduler_resource_registry.json"
	catalogRegistryPath = "tools/test_catalog_owner.json"
	taskSurfacePath     = "tools/task_surface_owner.json"
	cacheRegistryPath   = "tools/harness_cache_registry.json"
	browserBatchPath    = "tools/browser_e2e_batch_manifest.json"
	fixtureBuilderPath  = "tools/performance_fixture_builder_policy.json"
	goModulesPath       = "tools/go_modules.json"
	maxInputBytes       = 16 << 20
)

// Inputs is the validated authored model a plan is built from.
type Inputs struct {
	Owner       Owner
	Topology    Topology
	Registry    ResourceRegistry
	Catalog     Catalog
	TaskSurface TaskSurface
	Cache       CacheRegistry
	Browser     BrowserBatch
	Fixtures    FixtureBuilderPolicy
	// GoModules are the registered independent Go modules.
	GoModules GoModules
	// Estimates are the observed work estimates (TH-HARNESS-REQ-865).
	Estimates Estimates
	// Environment is the declared harness environment.
	Environment EnvironmentRegistry
	// MigrationDigest identifies the migrated PostgreSQL template every
	// populated fixture snapshot is built from. It is the digest the harness
	// and services binaries embed and verify, not one read under root.
	MigrationDigest string
	// rowIndex finds a catalog row by ID; rowFixtures holds each populated
	// fixture row's resolved snapshot.
	rowIndex    map[string]int
	rowFixtures map[string]*rowFixture
}

// FixtureBuilderPolicy says how each active populated fixture profile's
// snapshot is built.
type FixtureBuilderPolicy struct {
	Builders []FixtureBuilder `json:"builders"`
}

type FixtureBuilder struct {
	FixtureProfileID    string   `json:"fixture_profile_id"`
	RuntimeProfileID    string   `json:"runtime_profile_id"`
	ResourceProfileID   string   `json:"resource_profile_id"`
	FixtureCapability   string   `json:"fixture_capability"`
	ServiceDependencies []string `json:"service_dependencies"`
	PostgresIsolation   string   `json:"postgres_isolation"`
}

// ErrInput reports an authored input that cannot be read or violates a
// planning invariant. Wrapped errors name the file and the violated rule.
var ErrInput = errors.New("invalid harness planning input")

// Load reads and validates every authored planning input under root.
func Load(root string) (*Inputs, error) {
	inputs := &Inputs{}
	if err := readDocument(root, ownerPath, harnessworkgraphowner.ID, &inputs.Owner); err != nil {
		return nil, err
	}
	if err := readDocument(root, topologyPath, executiontopology.ID, &inputs.Topology); err != nil {
		return nil, err
	}
	if err := readDocument(root, registryPath, schedulerresourceregistry.ID, &inputs.Registry); err != nil {
		return nil, err
	}
	if err := readDocument(root, taskSurfacePath, tasksurfaceowner.ID, &inputs.TaskSurface); err != nil {
		return nil, err
	}
	inputs.TaskSurface.projectBrowserLanes(inputs.Topology.BrowserLanePolicy)
	if err := readDocument(root, cacheRegistryPath, harnesscacheregistry.ID, &inputs.Cache); err != nil {
		return nil, err
	}
	if err := readDocument(root, browserBatchPath, browsere2ebatchmanifest.ID, &inputs.Browser); err != nil {
		return nil, err
	}
	if err := readDocument(root, fixtureBuilderPath, performancefixturebuilderpolicy.ID, &inputs.Fixtures); err != nil {
		return nil, err
	}
	if err := readDocument(root, environmentPath, "cartulary.harness_environment_registry.v1", &inputs.Environment); err != nil {
		return nil, err
	}
	if err := readDocument(root, goModulesPath, gomodules.ID, &inputs.GoModules); err != nil {
		return nil, err
	}
	if err := inputs.GoModules.validate(root); err != nil {
		return nil, fmt.Errorf("%w: %s: %v", ErrInput, goModulesPath, err)
	}
	if err := readDocument(root, estimatesPath, EstimatesSchema, &inputs.Estimates); err != nil {
		return nil, err
	}
	if err := inputs.Estimates.validate(); err != nil {
		return nil, fmt.Errorf("%w: %s: %v", ErrInput, estimatesPath, err)
	}
	migrations, err := pgschema.Hash()
	if err != nil {
		return nil, fmt.Errorf("%w: migration digest: %v", ErrInput, err)
	}
	inputs.MigrationDigest = migrations
	catalog, err := loadCatalog(root)
	if err != nil {
		return nil, err
	}
	inputs.Catalog = catalog
	inputs.rowIndex = make(map[string]int, len(catalog.Rows))
	for i, row := range catalog.Rows {
		inputs.rowIndex[row.RowID] = i
	}
	if err := inputs.validate(); err != nil {
		return nil, err
	}
	if err := inputs.validateEstimateBounds(); err != nil {
		return nil, fmt.Errorf("%w: %s: %v", ErrInput, estimatesPath, err)
	}
	return inputs, nil
}

// readDocument decodes one authored JSON document strictly (no duplicate
// keys, valid Unicode), checks its schema identity and fills into.
func readDocument(root, relative, schemaID string, into any) error {
	data, err := readBounded(filepath.Join(root, relative))
	if err != nil {
		return fmt.Errorf("%w: %s: %v", ErrInput, relative, err)
	}
	document, err := canonicaljson.DecodeStrict(data)
	if err != nil {
		return fmt.Errorf("%w: %s: %v", ErrInput, relative, err)
	}
	object, ok := document.(map[string]any)
	if !ok || object["schema_id"] != schemaID {
		return fmt.Errorf("%w: %s: schema_id must be %s", ErrInput, relative, schemaID)
	}
	if err := json.Unmarshal(data, into); err != nil {
		return fmt.Errorf("%w: %s: %v", ErrInput, relative, err)
	}
	return nil
}

func readBounded(path string) ([]byte, error) {
	file, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer file.Close()
	info, err := file.Stat()
	if err != nil {
		return nil, err
	}
	if !info.Mode().IsRegular() || info.Size() > maxInputBytes {
		return nil, errors.New("not a bounded regular file")
	}
	data := make([]byte, info.Size())
	if _, err := file.ReadAt(data, 0); err != nil && info.Size() > 0 {
		return nil, err
	}
	return data, nil
}

// AggregateDifference names two aggregates: the selection is the reusable
// work Aggregate runs that Beyond does not.
type AggregateDifference struct {
	Aggregate string `json:"aggregate"`
	Beyond    string `json:"beyond"`
}

// Owner is the planning part of the harness work-graph owner model.
type Owner struct {
	TierOrder            []string            `json:"tier_order"`
	AggregateTiers       map[string]string   `json:"aggregate_tiers"`
	AggregatePolicyRoots map[string][]string `json:"aggregate_policy_roots"`
	// AggregateDifferences are the private selections the planner derives:
	// the reusable work one aggregate runs that another does not.
	AggregateDifferences map[string]AggregateDifference `json:"aggregate_differences"`
	TargetMembers        map[string][]TargetMember      `json:"target_members"`
	// ExplicitSelections are the private selections that run their
	// explicit-only rows.
	ExplicitSelections  []string              `json:"explicit_selections"`
	PolicyUnits         map[string]PolicyUnit `json:"policy_units"`
	Operations          map[string]Operation  `json:"operations"`
	EvidenceEstimatesMS map[string]int64      `json:"evidence_estimates_ms"`
	// LifecycleEstimatesMS charges browser allocation, reset and finalization
	// work at their lifecycle boundaries.
	LifecycleEstimatesMS map[string]int64               `json:"lifecycle_estimates_ms"`
	DefaultTimeoutMS     int64                          `json:"default_timeout_ms"`
	GoUnitTargetMS       int64                          `json:"go_cohort_packing_bound_ms"`
	GoHeavyUnitTargetMS  int64                          `json:"postgres_heavy_packing_target_ms"`
	AgingQuantumMS       int64                          `json:"aging_quantum_ms"`
	RowExecutionContexts map[string]RowExecutionContext `json:"row_execution_contexts"`
	InvocationPolicies   map[string]InvocationPolicy    `json:"invocation_policies"`
}

// PolicyUnit is the scheduling policy of one operation that runs as a unit.
type PolicyUnit struct {
	Needs []string `json:"needs"`
	// CacheProfile names the registered profile whose rule reuses the
	// operation's result; empty, the operation always runs (G113).
	CacheProfile            string           `json:"cache_profile,omitempty"`
	EstimatedWorkMS         int64            `json:"estimated_work_ms"`
	ResourceProfileID       string           `json:"resource_profile_id"`
	ServiceDependencies     []string         `json:"service_dependencies"`
	PostgresIsolation       string           `json:"postgres_isolation"`
	TimeoutMS               int64            `json:"timeout_ms,omitempty"`
	RequiredRows            []RequiredRow    `json:"required_rows,omitempty"`
	FixtureLease            string           `json:"fixture_lease,omitempty"`
	ReusableArtifactOutputs []ArtifactOutput `json:"reusable_artifact_outputs,omitempty"`
	// EvidenceOutputs are the run-root-relative outputs the operation
	// publishes beyond its row and unit results.
	EvidenceOutputs []string `json:"current_run_evidence_outputs,omitempty"`
}

// RequiredRow is a catalog row an operation requires whatever the aggregate
// tier, with the reason it is required.
type RequiredRow struct {
	RowID     string `json:"row_id"`
	Rationale string `json:"rationale"`
}

// ArtifactOutput is a reusable artifact an operation publishes.
type ArtifactOutput struct {
	ArtifactType     string `json:"artifact_type"`
	RelativePath     string `json:"relative_path"`
	DestinationClass string `json:"destination_class"`
	Mode             string `json:"mode"`
	ProducerIdentity string `json:"producer_identity"`
}

// Operation is an authored harness operation. Its execution definition is
// typed when command construction lands (overhaul milestone 2).
type Operation struct {
	Kind      string          `json:"kind"`
	ReportKey string          `json:"report_key"`
	Execution json.RawMessage `json:"execution"`
}

// TargetMember is one member of a private target selection: an operation or
// union name, an exact row, a runner catalog slice, or an operation ID.
type TargetMember struct {
	Name        string         `json:"-"`
	RowID       string         `json:"row_id,omitempty"`
	OperationID string         `json:"operation_id,omitempty"`
	Catalog     *CatalogMember `json:"catalog,omitempty"`
}

// CatalogMember selects catalog rows by runner and optional stages or suite.
type CatalogMember struct {
	Runner  string   `json:"runner"`
	Stages  []string `json:"stages,omitempty"`
	GoSuite string   `json:"go_suite,omitempty"`
}

// UnmarshalJSON accepts the two authored member forms: a bare name or an
// object naming exactly one of row, operation or catalog slice.
func (m *TargetMember) UnmarshalJSON(data []byte) error {
	var name string
	if err := json.Unmarshal(data, &name); err == nil {
		*m = TargetMember{Name: name}
		return nil
	}
	type plain TargetMember
	var member plain
	if err := json.Unmarshal(data, &member); err != nil {
		return err
	}
	forms := 0
	for _, set := range []bool{member.RowID != "", member.OperationID != "", member.Catalog != nil} {
		if set {
			forms++
		}
	}
	if forms != 1 {
		return errors.New("target member must name exactly one of row_id, operation_id or catalog")
	}
	*m = TargetMember(member)
	return nil
}

// RowExecutionContext fixes an explicit execution context for one row.
type RowExecutionContext struct {
	CPUTokens int64 `json:"cpu_tokens"`
	GoRace    bool  `json:"go_race,omitempty"`
}

// InvocationPolicy is a runner's fixed per-invocation cost and claims.
type InvocationPolicy struct {
	StartupMS         int64            `json:"startup_ms"`
	CleanupMS         int64            `json:"cleanup_ms"`
	CoordinatorClaims map[string]int64 `json:"coordinator_claims,omitempty"`
	// UnitTargetMS sizes a runner's units (Vitest; Go units use the owner's
	// targets).
	UnitTargetMS int64 `json:"unit_target_ms,omitempty"`
	// PreparationOperations are operations every unit of the runner waits for.
	PreparationOperations []string `json:"preparation_operations,omitempty"`
}

// Topology is the planning part of the execution topology.
type Topology struct {
	ResourceProfiles        []ResourceProfile           `json:"resource_profiles"`
	RuntimeProfiles         []RuntimeProfile            `json:"runtime_profiles"`
	ServiceResourceMinimums map[string]map[string]int64 `json:"service_resource_minimums"`
	PhysicalResourceClaims  map[string]map[string]int64 `json:"physical_resource_claims"`
	RuntimeBinaries         []RuntimeBinary             `json:"runtime_binaries"`
	BrowserLanePolicy       BrowserLanePolicy           `json:"browser_lane_policy"`
	BrowserBatch            struct {
		FrontendArtifacts map[string]struct {
			ProducerOperation string `json:"producer_operation"`
		} `json:"frontend_artifacts"`
	} `json:"browser_e2e_batch"`
	BrowserResetPolicy map[string]int64 `json:"browser_reset_policy"`
}

// BrowserLanePolicy bounds the browser lanes a command may request.
type BrowserLanePolicy struct {
	Default int64 `json:"default"`
	Maximum int64 `json:"maximum"`
}

// ResourceProfile is a named set of active claims.
type ResourceProfile struct {
	ID              string           `json:"id"`
	ResourceClaims  map[string]int64 `json:"resource_claims"`
	RunnerTimeoutMS int64            `json:"runner_timeout_ms,omitempty"`
}

// RuntimeProfile is a named application runtime configuration.
type RuntimeProfile struct {
	ID                string   `json:"id"`
	ManagedServiceIDs []string `json:"managed_service_ids"`
	BrowserCapable    bool     `json:"browser_capable"`
}

// RuntimeBinary is a built binary a row may consume, and its producer.
type RuntimeBinary struct {
	ID                 string `json:"id"`
	OutputMakeVariable string `json:"output_make_variable"`
	ConsumerEnv        string `json:"consumer_env"`
	DefaultOutputPath  string `json:"default_output_path"`
	ProducerOperation  string `json:"producer_operation"`
}

// ResourceRegistry holds the authored capacity policies.
type ResourceRegistry struct {
	CapacityPolicies map[string]CapacityPolicy `json:"capacity_policies"`
}

// CapacityPolicy is one resource's authored capacity rule.
type CapacityPolicy struct {
	Source                string `json:"source"`
	Minimum               int64  `json:"minimum"`
	Default               int64  `json:"default"`
	SafetyMarginPercent   int64  `json:"safety_margin_percent"`
	CPUMultiplier         int64  `json:"cpu_multiplier"`
	MaximumCPUMultiplier  int64  `json:"maximum_cpu_multiplier"`
	FallbackCPUMultiplier int64  `json:"fallback_cpu_multiplier"`
}

// CacheRegistry holds what each cache profile keys on. Which work a profile
// covers is said once, by the work: an operation names its profile in the
// work-graph owner, and a row is covered by the profile of its runner (G113).
type CacheRegistry struct {
	Profiles []CacheProfile `json:"profiles"`
}

// CacheProfile is what one reusable kind of work is keyed on.
type CacheProfile struct {
	ProfileID          string      `json:"profile_id"`
	DependencyStrategy string      `json:"dependency_strategy"`
	InputRoots         []string    `json:"input_roots"`
	UnitInputs         *UnitInputs `json:"unit_inputs"`
	RunnerTypes        []string    `json:"runner_types"`
	// Enforcement is how a unit keyed by the profile is held to its
	// closure: the read boundary, or, for an operation that builds a
	// sandbox of its own, the list of inputs that sandbox binds, which the
	// runtime checks before it records a result (G120).
	Enforcement string `json:"enforcement,omitempty"`
}

// The enforcements of a cache profile.
const (
	enforcementBoundary = "boundary"
	enforcementAttested = "attested"
)

// attested reports whether a profile's units are held to their closures by
// the inputs their own sandboxes bind.
func (profile *CacheProfile) attested() bool {
	return profile != nil && profile.Enforcement == enforcementAttested
}

// The row-exception reasons.
const (
	// reasonWholeRepository marks a row that reads the checkout as a whole,
	// as a test that plans the real repository or scans every source file
	// does. Its unit is keyed on the whole source snapshot, confined to it,
	// and may read Git's metadata.
	reasonWholeRepository = "whole_repository"
	// reasonProcessInspection marks a row that inspects processes it did not
	// start, which the kernel refuses across Landlock domains. Such a row
	// supervises real work over the checkout, so its unit is keyed on the
	// whole source snapshot; it runs outside the read boundary.
	reasonProcessInspection = "process_inspection"
	// reasonKernelSandbox marks a row that builds a sandbox of its own,
	// which the kernel refuses inside a Landlock domain. Its unit runs
	// outside the read boundary on its narrow key (D66). Nothing enforces
	// that key, so the row's code must declare everything it reads.
	reasonKernelSandbox = "kernel_sandbox"
	// reasonHostState marks a row whose outcome depends on the host or the
	// clock. Its result is never reused, so it has no key and runs outside
	// the read boundary.
	reasonHostState = "host_state"
)

// rowExceptionTreatment is how a reason treats its unit: whether the key is
// the whole source snapshot, and whether the unit stays confined.
type rowExceptionTreatment struct{ snapshot, confined bool }

var rowExceptionReasons = map[string]rowExceptionTreatment{
	reasonWholeRepository:   {snapshot: true, confined: true},
	reasonProcessInspection: {snapshot: true},
	reasonKernelSandbox:     {},
}

// UnitInputs are what a unit-aware profile says about the runner that
// executes its rows. What a unit's own code reads is never listed here: its
// closure is derived, and the code declares the rest.
type UnitInputs struct {
	// RunnerEntries are the row runner's entry modules; their static module
	// closure joins every unit-aware closure (G36).
	RunnerEntries []string `json:"runner_entries"`
	// RunnerExternalImports are closure modules whose computed imports load
	// only installed packages, which the lockfile binds.
	RunnerExternalImports []string `json:"runner_external_imports"`
	// RunnerPackages are the row runner's Go packages; their import closure,
	// without tests, joins every unit-aware closure (G36).
	RunnerPackages []string `json:"runner_packages"`
	// Services are the client packages of each service, by service ID. A
	// service-backed unit holds the import closure, without tests, of the
	// packages of each service it uses: its image pin, provisioning digest
	// and lease protocol, never the service binary's implementation (G133).
	Services map[string][]string `json:"services"`
}

// BrowserBatch is the generated browser batch manifest: compatibility
// partitions of Playwright rows and the stages that report them.
type BrowserBatch struct {
	InvocationPolicy struct {
		StartupMS int64 `json:"startup_ms"`
		CleanupMS int64 `json:"cleanup_ms"`
	} `json:"invocation_policy"`
	Partitions []BrowserPartition `json:"partitions"`
	Stages     []BrowserStage     `json:"stages"`
}

// BrowserPartition is a set of Playwright rows that can share a browser
// stack: one execution stage, frontend artifact, profiles and services.
type BrowserPartition struct {
	Name                  string   `json:"name"`
	Target                string   `json:"target"`
	Kind                  string   `json:"kind"`
	ExecutionStage        string   `json:"execution_stage"`
	FrontendArtifactID    string   `json:"frontend_artifact_id"`
	SchedulerNeeds        []string `json:"scheduler_needs"`
	StateScope            string   `json:"state_scope"`
	RuntimeProfileID      string   `json:"runtime_profile_id"`
	ResourceProfileID     string   `json:"resource_profile_id"`
	FixtureCapability     string   `json:"fixture_capability"`
	ServiceRequirement    string   `json:"service_requirement"`
	ServiceDependencies   []string `json:"service_dependencies"`
	PostgresIsolation     string   `json:"postgres_isolation"`
	PreparationOperations []string `json:"preparation_operations"`
	FixtureProfileID      string   `json:"fixture_profile_id"`
	BrowserSessionGroup   string   `json:"browser_session_group"`
	SelectedRowIDs        []string `json:"selected_row_ids"`
}

// BrowserStage reports a set of partitions' rows under one target.
type BrowserStage struct {
	Name            string   `json:"name"`
	Target          string   `json:"target"`
	SchedulerNeeds  []string `json:"scheduler_needs"`
	SummaryChildren []string `json:"summary_children"`
	Groups          []struct {
		Partition      string   `json:"partition"`
		SelectedRowIDs []string `json:"selected_row_ids"`
	} `json:"groups"`
}
