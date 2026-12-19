package extensions

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"math"
	"strings"
	"sync"
	"testing"
	"time"

	contractsgen "github.com/JochiRaider/cartulary/internal/gen/contractextensions"
	extensiondeadline "github.com/JochiRaider/cartulary/internal/modules/extensions/deadline"
	"github.com/JochiRaider/cartulary/internal/platform/processlease"
	"github.com/JochiRaider/cartulary/internal/platform/processlifecycle"
	"github.com/JochiRaider/cartulary/internal/testutil/browserbuild"
)

func TestExtensionBC001EmptyStatePolicy_Unit(t *testing.T) {
	assertBC001EmptyStatePolicy(t)
}

func TestExtensionBC002ValidationPrecedence_Unit(t *testing.T) {
	for _, path := range []string{"$", "$.field[0]", `$["field-name"]`, `$["é"]`, `$[""]`} {
		if !validDiagnosticPath(path) {
			t.Fatalf("valid diagnostic path rejected: %s", path)
		}
	}
	for _, path := range []string{"", "/field", "$.", "$[00]", `$["field"]`, `$["\u0061"]`, "$.field]", `$["unterminated]`} {
		if validDiagnosticPath(path) {
			t.Fatalf("noncanonical diagnostic path admitted: %s", path)
		}
	}

	invocation := classifyProtocolByteVector(errors.New("owner failed with secret"), []byte(`{"findings":[]}`))
	requireValidationDisposition(t, invocation, OwnerValidationInvocationFailure, "extension_admission_validation_failed")

	for name, result := range map[string][]byte{
		"invalid_utf8":       {0xff},
		"malformed_json":     []byte(`{"findings":`),
		"trailing_value":     []byte(`{"findings":[]} {}`),
		"non_object":         []byte(`[]`),
		"missing_findings":   []byte(`{}`),
		"null_findings":      []byte(`{"findings":null}`),
		"extra_member":       []byte(`{"findings":[],"extra":true}`),
		"duplicate_member":   []byte(`{"findings":[],"findings":[]}`),
		"unpaired_surrogate": []byte(`{"findings":[],"x":"\ud800"}`),
	} {
		t.Run(name, func(t *testing.T) {
			requireValidationDisposition(t, classifyProtocolByteVector(nil, result), OwnerValidationResultInvalid, "extension_validation_result_invalid")
		})
	}

	for _, count := range []int{0, 256, 257, 4096, 4097} {
		t.Run(fmt.Sprintf("count_%d", count), func(t *testing.T) {
			outcome := classifyProtocolByteVector(nil, ownerValidationResult(t, count, false))
			switch {
			case count == 0:
				requireValidationDisposition(t, outcome, OwnerValidationSuccess, "")
			case count <= OwnerFindingSchemaLimit:
				requireValidationDisposition(t, outcome, OwnerValidationFindings, "")
			case count < OwnerFindingOverflowAt:
				requireValidationDisposition(t, outcome, OwnerValidationResultInvalid, "extension_validation_result_invalid")
			default:
				requireValidationDisposition(t, outcome, OwnerValidationOverflow, "extension_diagnostic_overflow")
				if outcome.Limit != 4096 || outcome.Actual != 4097 {
					t.Fatalf("overflow bounds = %d/%d; want 4096/4097", outcome.Limit, outcome.Actual)
				}
			}
		})
	}
	requireValidationDisposition(t, classifyProtocolByteVector(nil, ownerValidationResult(t, 1, true)), OwnerValidationResultInvalid, "extension_validation_result_invalid")
	requireValidationDisposition(t, classifyProtocolByteVector(nil, ownerValidationResult(t, 4097, true)), OwnerValidationOverflow, "extension_diagnostic_overflow")
}

func TestExtensionBC004DependencyDeclarations_Static(t *testing.T) {
	authored := readGeneratedExtensionObject(t, "contracts/extensions/dependencies.json")
	generated := readGeneratedExtensionObject(t, "contracts/extensions/generated/dependency-snapshot.json")
	if authored["schema_id"] != "cartulary.extension_dependency_declaration_set.v3" || generated["schema_id"] != "cartulary.extension_dependency_snapshot.v3" {
		t.Fatalf("unexpected dependency schema transition %v -> %v", authored["schema_id"], generated["schema_id"])
	}
	authoredRows := authored["dependencies"].([]any)
	generatedRows := generated["dependencies"].([]any)
	if len(authoredRows) != 10 || len(generatedRows) != len(authoredRows) {
		t.Fatalf("dependency declaration/snapshot counts = %d/%d; want 10/10", len(authoredRows), len(generatedRows))
	}
	for index := range authoredRows {
		if !jsonEqual(authoredRows[index], generatedRows[index]) {
			t.Fatalf("generated dependency %d does not exactly preserve the declaration", index)
		}
		row := generatedRows[index].(map[string]any)
		for _, key := range []string{"imported_schema_ids", "imported_algorithm_ids", "imported_artifacts"} {
			if _, ok := row[key].([]any); !ok {
				t.Fatalf("dependency %v does not carry present array %s", row["dependency_id"], key)
			}
		}
	}
}

func TestExtensionBC005DescriptorProjection_Unit(t *testing.T) {
	ownerInput := readGeneratedExtensionObject(t, "contracts/extensions/generated/owner-input-registry.json")
	registry := readGeneratedExtensionObject(t, "contracts/extensions/generated/profile-registry.json")
	fragments := ownerInput["owner_fragments"].([]any)
	recognition := map[string][]map[string]any{}
	for _, rawFragment := range fragments {
		for _, rawFact := range rawFragment.(map[string]any)["facts"].([]any) {
			fact := rawFact.(map[string]any)
			if fact["fact_kind"] == "recognized_profile" {
				profileID := fact["profile_id"].(string)
				recognition[profileID] = append(recognition[profileID], fact)
			}
			if fact["fact_kind"] == "capability" {
				t.Fatalf("prohibited capability fact reached owner input: %v", fact)
			}
		}
	}
	profiles := registry["profiles"].([]any)
	if len(profiles) != 6 {
		t.Fatalf("registry has %d profiles; want 6", len(profiles))
	}
	for _, rawProfile := range profiles {
		descriptor := rawProfile.(map[string]any)
		profileID := descriptor["profile_id"].(string)
		facts := recognition[profileID]
		if len(facts) != 1 {
			t.Fatalf("profile %s has %d recognition sources; want exactly one", profileID, len(facts))
		}
		fact := facts[0]
		for descriptorKey, factKey := range map[string]string{"claimable": "claimable", "contract_major": "contract_major", "owner_id": "primary_owner_id"} {
			if !jsonEqual(descriptor[descriptorKey], fact[factKey]) {
				t.Fatalf("profile %s descriptor %s is not sourced from recognition fact %s", profileID, descriptorKey, factKey)
			}
		}
		if len(descriptor["capability_ids"].([]any)) != 0 {
			t.Fatalf("profile %s generated a prohibited capability", profileID)
		}
	}
}

func TestExtensionBC006ValidationInventory_Unit(t *testing.T) {
	source := readGeneratedExtensionObject(t, "contracts/extensions/validation/surfaces.json")
	registry := readGeneratedExtensionObject(t, "contracts/extensions/generated/validation-condition-registry.json")
	want := map[string]struct{}{}
	for _, rawDeclaration := range source["declarations"].([]any) {
		declaration := rawDeclaration.(map[string]any)
		for _, family := range []string{"schema_surfaces", "procedural_surfaces"} {
			for _, rawSurface := range declaration[family].([]any) {
				for _, rawCondition := range rawSurface.(map[string]any)["conditions"].([]any) {
					conditionID := rawCondition.(map[string]any)["condition_id"].(string)
					if _, duplicate := want[conditionID]; duplicate {
						t.Fatalf("duplicate authored validation condition %s", conditionID)
					}
					want[conditionID] = struct{}{}
				}
			}
		}
	}
	got := registry["conditions"].([]any)
	if len(got) != len(want) {
		t.Fatalf("condition registry has %d rows; authored surfaces have %d", len(got), len(want))
	}
	previous := ""
	for _, rawCondition := range got {
		condition := rawCondition.(map[string]any)
		conditionID := condition["condition_id"].(string)
		order := condition["phase"].(string) + "\x00" + conditionID
		if previous >= order {
			t.Fatalf("condition registry is not strictly ordered at %s", conditionID)
		}
		previous = order
		if _, exists := want[conditionID]; !exists {
			t.Fatalf("generated unregistered condition %s", conditionID)
		}
		if condition["secret_policy"] == "redacted" && condition["actual_formatter_id"] != "diagnostic_redacted_v1" {
			t.Fatalf("redacted condition %s uses unsafe formatter", conditionID)
		}
	}
	coordinator := requireGeneratedCoordinator(t)
	condition, err := coordinator.RequireRegisteredCondition("extension_validation_result_overflow")
	if err != nil || condition.ReasonCode != "extension_diagnostic_overflow" {
		t.Fatalf("registered runtime condition = %#v, %v", condition, err)
	}
	if _, err := coordinator.RequireRegisteredCondition("implementation_invented_condition"); err == nil {
		t.Fatal("runtime accepted an unregistered emitted condition")
	} else {
		requireFinding(t, err, "extension_validation_result_invalid", "profile_preflight")
	}
}

func TestExtensionBC010LeaseLifecycle_Process(t *testing.T) {
	session := newContractLeaseSession("original-session")
	lease, err := processlease.Acquire(context.Background(), contractLeaseBackend{session: session}, 100*time.Millisecond, 20*time.Millisecond)
	if err != nil || lease.State() != processlease.StateHeld || lease.SessionIdentity() != "original-session" {
		t.Fatalf("initial acquisition = %v/%s/%q", err, lease.State(), lease.SessionIdentity())
	}
	monitorCtx, cancel := context.WithCancel(context.Background())
	defer cancel()
	lease.StartMonitor(monitorCtx)
	session.setProof(processlease.ProofUncertain)
	waitForLeaseState(t, lease, processlease.StateUncertain)
	session.setProof(processlease.ProofContinuous)
	waitForLeaseState(t, lease, processlease.StateHeld)
	session.setIdentity("different-session")
	waitForLeaseState(t, lease, processlease.StateLost)
	if err := lease.Release(context.Background()); !errors.Is(err, processlease.ErrInvalidTransition) {
		t.Fatalf("release after loss = %v; want invalid transition", err)
	}
	if lease.State() != processlease.StateLost {
		t.Fatalf("lost lease changed state to %s", lease.State())
	}

	timeoutSession := newContractLeaseSession("contender")
	timeoutSession.acquire = false
	_, err = processlease.Acquire(context.Background(), contractLeaseBackend{session: timeoutSession}, 5*time.Millisecond, time.Second)
	if !errors.Is(err, processlease.ErrApplicationProcessActive) {
		t.Fatalf("acquisition timeout = %v", err)
	}

	releaseSession := newContractLeaseSession("release-session")
	released, err := processlease.Acquire(context.Background(), contractLeaseBackend{session: releaseSession}, 100*time.Millisecond, time.Second)
	if err != nil {
		t.Fatal(err)
	}
	if err := released.Release(context.Background()); err != nil || released.State() != processlease.StateReleased || !releaseSession.wasReleased() {
		t.Fatalf("release = %v/%s/%t", err, released.State(), releaseSession.wasReleased())
	}
}

func TestExtensionBC011DeadlinePrecedence_Integration(t *testing.T) {
	local := extensiondeadline.New(10, 2, nil)
	if local.MonotonicNS != 2_000_000_010 || local.Source != extensiondeadline.SourceLocal || local.Expired(local.MonotonicNS-1) || !local.Expired(local.MonotonicNS) {
		t.Fatalf("local deadline = %#v", local)
	}
	if saturated := extensiondeadline.New(math.MaxInt64-5, 1, nil); saturated.MonotonicNS != math.MaxInt64 {
		t.Fatalf("addition did not saturate: %#v", saturated)
	}
	if saturated := extensiondeadline.New(1, math.MaxInt64, nil); saturated.MonotonicNS != math.MaxInt64 {
		t.Fatalf("multiplication did not saturate: %#v", saturated)
	}
	for name, inherited := range map[string]int64{"earlier": 100, "equal": 2_000_000_010, "later": 3_000_000_000} {
		t.Run(name, func(t *testing.T) {
			result := extensiondeadline.New(10, 2, &extensiondeadline.Deadline{MonotonicNS: inherited, Source: extensiondeadline.SourceInherited})
			if name == "later" && (result.Source != extensiondeadline.SourceLocal || result.MonotonicNS != local.MonotonicNS) {
				t.Fatalf("later inherited deadline won: %#v", result)
			}
			if name != "later" && (result.Source != extensiondeadline.SourceInherited || result.MonotonicNS != inherited) {
				t.Fatalf("inherited minimum lost: %#v", result)
			}
		})
	}
	cancelBefore, cancelEqual, cancelAfter, expiry := int64(9), int64(10), int64(11), int64(10)
	if got := extensiondeadline.Classify(extensiondeadline.CommitProvenAbsent, &cancelBefore, &expiry); got != extensiondeadline.OutcomeCanceled {
		t.Fatalf("cancel before expiry = %s", got)
	}
	for _, sample := range []*int64{&cancelEqual, &cancelAfter, nil} {
		if got := extensiondeadline.Classify(extensiondeadline.CommitProvenAbsent, sample, &expiry); got != extensiondeadline.OutcomeTimedOut {
			t.Fatalf("expiry precedence = %s", got)
		}
	}
	if got := extensiondeadline.Classify(extensiondeadline.CommitProvenSuccessful, &cancelBefore, &expiry); got != extensiondeadline.OutcomeCommitted {
		t.Fatalf("proven commit did not win: %s", got)
	}
	if got := extensiondeadline.Classify(extensiondeadline.CommitIndeterminate, &cancelBefore, &expiry); got != extensiondeadline.OutcomeFatal {
		t.Fatalf("indeterminate commit = %s", got)
	}
}

func TestExtensionBC015BrowserAvailability_Integration(t *testing.T) {
	registry := readGeneratedExtensionObject(t, "contracts/extensions/generated/profile-registry.json")
	var networkFlow, reporting map[string]any
	for _, rawProfile := range registry["profiles"].([]any) {
		profile := rawProfile.(map[string]any)
		switch profile["profile_id"] {
		case "network_flow_activity":
			networkFlow = profile
		case "snapshot_reporting":
			reporting = profile
		}
	}
	if networkFlow == nil || networkFlow["claimable"] != true || networkFlow["contract_major"] != float64(11) {
		t.Fatalf("Network Flow browser descriptor is not claimable major 11: %#v", networkFlow)
	}
	requireJSONStrings(t, networkFlow["workspace_keys"], []string{"network_analysis"}, "Network Flow workspace keys")
	requireJSONStrings(t, networkFlow["capability_ids"], []string{}, "Network Flow capabilities")
	if reporting == nil || reporting["claimable"] != true || reporting["contract_major"] != float64(3) {
		t.Fatalf("Reporting browser descriptor is not claimable major 3: %#v", reporting)
	}
	requireJSONStrings(t, reporting["workspace_keys"], []string{"report_builder"}, "Reporting workspace keys")

	supportSource := readGeneratedExtensionObject(t, "contracts/extensions/build/client-support.json")
	if supportSource["client_build_class"] != "standard" {
		t.Fatalf("client build class = %v; want standard", supportSource["client_build_class"])
	}
	rows := supportSource["rows"].([]any)
	if len(rows) != 3 {
		t.Fatalf("client support rows = %d; want Import, Network Flow and Reporting", len(rows))
	}
	rowsByProfile := map[string]map[string]any{}
	for _, rawRow := range rows {
		row := rawRow.(map[string]any)
		rowsByProfile[row["profile_id"].(string)] = row
	}
	importRow := rowsByProfile["import"]
	if importRow == nil || importRow["contract_major"] != float64(1) ||
		importRow["client_asset_set_id"] != "import.standard.v1" {
		t.Fatalf("client support row does not select Import major 1: %#v", importRow)
	}
	requireJSONStrings(t, importRow["workspace_keys"], []string{}, "Import client support workspaces")
	requireJSONStrings(t, importRow["capability_ids"], []string{}, "Import client support capabilities")
	requireJSONStrings(t, importRow["public_schema_ids"], []string{}, "Import client support public schemas")

	row := rowsByProfile["network_flow_activity"]
	if row == nil || row["profile_id"] != "network_flow_activity" || row["contract_major"] != float64(11) ||
		row["client_asset_set_id"] != "network_flow_activity.standard.v10" {
		t.Fatalf("client support row does not select Network Flow major 11: %#v", row)
	}
	requireJSONStrings(t, row["workspace_keys"], []string{"network_analysis"}, "client support workspaces")
	requireJSONStrings(t, row["capability_ids"], []string{}, "client support capabilities")
	requireJSONStrings(t, row["public_schema_ids"], []string{}, "client support public schemas")

	reportingRow := rowsByProfile["snapshot_reporting"]
	if reportingRow == nil || reportingRow["contract_major"] != float64(3) || reportingRow["client_asset_set_id"] != "snapshot_reporting.standard.v1" {
		t.Fatalf("client support row does not select Reporting major 3: %#v", reportingRow)
	}
	requireJSONStrings(t, reportingRow["workspace_keys"], []string{"report_builder"}, "Reporting client support workspaces")
	requireJSONStrings(t, reportingRow["capability_ids"], []string{}, "Reporting client support capabilities")
	requireJSONStrings(t, reportingRow["public_schema_ids"], []string{}, "Reporting client support public schemas")
	assetSchema := readGeneratedExtensionObject(t, "contracts/extensions/generated/schemas/cartulary.client_asset_set_manifest.v1.schema.json")
	if assetSchema["$id"] != "cartulary.client_asset_set_manifest.v1" {
		t.Fatalf("client asset manifest schema identity = %v", assetSchema["$id"])
	}
	build := browserbuild.New(t).Contracts()
	boundDigest := browserbuild.SHA(build.ClientSupportJSON)
	bound, err := NewPackagedCoordinator(BrowserPackage{IntegrityJSON: build.IntegrityJSON, IntegritySHA256: build.IntegritySHA256, ClientSupportJSON: build.ClientSupportJSON, AssetManifestJSON: build.AssetManifestJSON, BootstrapTemplateJSON: build.BootstrapTemplateJSON})
	if err != nil {
		t.Fatal(err)
	}
	resolution, err := bound.ResolveClaims([]string{"import", "network_flow_activity"})
	if err != nil {
		t.Fatalf("resolve browser claims: %v", err)
	}
	plan, err := bound.BuildPublicationPlan(resolution)
	if err != nil || plan.Summary().ClientSupportRegistrySHA256 != boundDigest {
		t.Fatalf("publication plan client support digest = %q, %v", plan.Summary().ClientSupportRegistrySHA256, err)
	}
}

func TestNetworkFlowV8StateJobsAndReportingProjection_Unit(t *testing.T) {
	coreJobs := readGeneratedExtensionObject(t, "contracts/extensions/fragments/core01.profile-jobs.json")
	for _, rawFact := range coreJobs["facts"].([]any) {
		if rawFact.(map[string]any)["profile_id"] == "network_flow_activity" {
			t.Fatal("Core must not duplicate Network Flow-owned job or worker registrations")
		}
	}
	jobsDocument := readGeneratedExtensionObject(t, "contracts/extensions/fragments/network_flow_activity.profile.json")
	var graphJob map[string]any
	var graphWorker map[string]any
	for _, rawFact := range jobsDocument["facts"].([]any) {
		fact := rawFact.(map[string]any)
		if fact["profile_id"] != "network_flow_activity" {
			continue
		}
		switch fact["fact_kind"] {
		case "job_kind":
			if graphJob != nil {
				t.Fatal("duplicate saved-graph job registration")
			}
			graphJob = fact["job_kind_contract"].(map[string]any)
		case "worker_kind":
			if graphWorker != nil {
				t.Fatal("duplicate saved-graph worker registration")
			}
			graphWorker = fact
		}
	}
	if graphJob == nil || graphJob["job_kind"] != "network_flow_activity.graph_view_materialize_v1" ||
		graphJob["progress_unit_id"] != "network_flow_activity.graph_view_materialize.projection_result.v1" {
		t.Fatalf("Network Flow graph materialization job contract drifted: %#v", graphJob)
	}
	resourceRefs := graphJob["resource_ref_contracts"].([]any)
	if len(resourceRefs) != 1 || resourceRefs[0].(map[string]any)["resource_ref_kind"] != "network_flow_graph_view" {
		t.Fatalf("Network Flow graph materialization resource binding drifted: %#v", resourceRefs)
	}
	if graphWorker == nil || graphWorker["worker_kind"] != "network_flow_activity.graph_view_worker_v1" ||
		graphWorker["max_active_attempts_per_process"] != float64(1) {
		t.Fatalf("Network Flow graph materialization worker contract drifted: %#v", graphWorker)
	}
	workerRuntime := readGeneratedExtensionObject(t, "contracts/extensions/generated/worker-runtime-contracts/network_flow_activity/network_flow_activity.graph_view_worker_v1.json")
	if workerRuntime["schema_id"] != "cartulary.extension_worker_runtime_contract.v1" ||
		workerRuntime["max_active_attempts_per_process"] != float64(1) {
		t.Fatalf("Network Flow generated worker runtime contract drifted: %#v", workerRuntime)
	}

	profile := readGeneratedExtensionObject(t, "contracts/extensions/fragments/network_flow_activity.profile.json")
	var stateOwnership map[string]any
	var migration map[string]any
	contributionKinds := map[string]bool{}
	for _, rawFact := range profile["facts"].([]any) {
		fact := rawFact.(map[string]any)
		switch fact["fact_kind"] {
		case "state_ownership":
			stateOwnership = fact["state_ownership"].(map[string]any)
		case "migration_definition":
			migration = fact["migration_definition"].(map[string]any)
		case "contribution":
			contribution := fact["contribution"].(map[string]any)
			contributionKinds[contribution["contribution_id"].(string)] = true
		}
	}
	if stateOwnership == nil || stateOwnership["current_state_version"] != float64(7) ||
		stateOwnership["minimum_migratable_state_version"] != float64(7) {
		t.Fatalf("Network Flow state ownership is not current state 6 with minimum state 6: %#v", stateOwnership)
	}
	if migration != nil {
		t.Fatalf("fresh-state cutover exposes an executable legacy migration: %#v", migration)
	}

	for _, contributionID := range []string{
		"network_flow_activity.graph_view_resource",
		"network_flow_activity.reporting_graph_source",
	} {
		if !contributionKinds[contributionID] {
			t.Fatalf("Network Flow v9 profile omits contribution %q", contributionID)
		}
	}

	statePresence := readGeneratedExtensionObject(t, "contracts/extensions/profiles/network_flow_activity/state-presence.json")
	families := statePresence["database_family_ids"].([]any)
	if len(families) != 5 || families[0] != "network_flow_activity.graph_views" {
		t.Fatalf("Network Flow authoritative state inventory is not the five-family v2 set: %#v", families)
	}
	participant := readGeneratedExtensionObject(t, "contracts/extensions/profiles/network_flow_activity/reporting-participant.json")
	for key, expected := range map[string]any{
		"schema_id":             "cartulary.extension_reporting_source_contract.v1",
		"profile_id":            "network_flow_activity",
		"participant_id":        "network_flow_activity.reporting_graph_source_v2",
		"participant_kind":      "snapshot_reporting",
		"projection_schema_id":  "graph_projection.v2",
		"label_schema_id":       "cartulary.network_flow.reporting_graph_source.v3",
		"read_algorithm_id":     "network_flow_activity.reporting_graph_source_v2",
		"ordering_algorithm_id": "network_flow_activity.reporting_graph_order_v1",
		"max_vertices":          float64(100000),
		"max_edges":             float64(250000),
		"max_label_bytes":       float64(67108864),
	} {
		if participant[key] != expected {
			t.Errorf("Network Flow Reporting source %s = %v, want %v", key, participant[key], expected)
		}
	}
	requireJSONStrings(t, participant["state_family_ids"], []string{"network_flow_activity.graph_views"}, "Reporting source families")
	if len(participant) != 12 {
		t.Fatalf("Reporting source contract contains unexpected fields: %#v", participant)
	}
	if _, present := participant["operations"]; present {
		t.Fatal("Reporting source contract retains transaction operations")
	}
}

func TestExtensionBC016CapabilitiesDisabled_Unit(t *testing.T) {
	registry := readGeneratedExtensionObject(t, "contracts/extensions/generated/profile-registry.json")
	for _, rawProfile := range registry["profiles"].([]any) {
		profile := rawProfile.(map[string]any)
		requireJSONStrings(t, profile["capability_ids"], []string{}, fmt.Sprintf("%s capabilities", profile["profile_id"]))
	}
	bindings := contractsgen.Index
	for path, artifact := range bindings {
		if !strings.Contains(path, "/implementation-bindings/") {
			continue
		}
		var binding map[string]any
		decoder := json.NewDecoder(strings.NewReader(artifact.JSON))
		decoder.UseNumber()
		if err := decoder.Decode(&binding); err != nil {
			t.Fatalf("decode binding %s: %v", path, err)
		}
		requireJSONStrings(t, binding["supported_capability_ids"], []string{}, path+" supported capabilities")
	}
}

func TestExtensionBC017PublishedComponentLoss_Process(t *testing.T) {
	lifecycle := processlifecycle.New()
	if lifecycle.AdmissionOpen() {
		t.Fatal("admission opened before atomic publication")
	}
	if err := lifecycle.Publish(); err != nil || !lifecycle.AdmissionOpen() || lifecycle.State() != processlifecycle.StateRunning {
		t.Fatalf("publication = %v/%s/%t", err, lifecycle.State(), lifecycle.AdmissionOpen())
	}
	if !lifecycle.Fatal("published_component_lost") || lifecycle.AdmissionOpen() || lifecycle.State() != processlifecycle.StateQuiescing {
		t.Fatalf("fatal transition = %s/%t", lifecycle.State(), lifecycle.AdmissionOpen())
	}
	if lifecycle.RestoreAdmission() || lifecycle.Fatal("published_component_lost") {
		t.Fatal("fatal loss was restartable or non-idempotent")
	}
	if err := lifecycle.Publish(); err == nil {
		t.Fatal("fatal lifecycle republished in process")
	}
	select {
	case signal := <-lifecycle.FatalEvents():
		if signal.ReasonCode != "published_component_lost" || signal.ExitCode != 70 {
			t.Fatalf("fatal signal = %#v", signal)
		}
	case <-time.After(time.Second):
		t.Fatal("fatal signal was not emitted")
	}
}

func requireValidationDisposition(t *testing.T, outcome OwnerValidationOutcome, disposition OwnerValidationDisposition, reason string) {
	t.Helper()
	if outcome.Disposition != disposition || outcome.ReasonCode != reason {
		t.Fatalf("validation outcome = %#v; want %s/%q", outcome, disposition, reason)
	}
}

func ownerValidationResult(t *testing.T, count int, malformed bool) []byte {
	t.Helper()
	findings := make([]any, count)
	for index := range findings {
		findings[index] = map[string]any{
			"path": fmt.Sprintf("$.rows[%06d]", count-index), "reason_code": "invalid_value", "message": "invalid value", "details": map[string]any{"index": index},
		}
	}
	if malformed && count > 0 {
		findings[0] = map[string]any{"path": "$"}
	}
	encoded, err := json.Marshal(map[string]any{"findings": findings})
	if err != nil {
		t.Fatal(err)
	}
	return encoded
}

type contractLeaseBackend struct{ session *contractLeaseSession }

func (b contractLeaseBackend) Open(context.Context) (processlease.Session, error) {
	return b.session, nil
}

type contractLeaseSession struct {
	mu       sync.RWMutex
	identity string
	proof    processlease.Proof
	acquire  bool
	released bool
}

func newContractLeaseSession(identity string) *contractLeaseSession {
	return &contractLeaseSession{identity: identity, proof: processlease.ProofContinuous, acquire: true}
}

func (s *contractLeaseSession) Identity() string {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.identity
}

func (s *contractLeaseSession) TryAcquire(context.Context) (bool, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.acquire, nil
}

func (s *contractLeaseSession) Prove(context.Context) processlease.Proof {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.proof
}

func (s *contractLeaseSession) Release(context.Context) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.released = true
	return nil
}

func (s *contractLeaseSession) Close() {}

func (s *contractLeaseSession) setProof(proof processlease.Proof) {
	s.mu.Lock()
	s.proof = proof
	s.mu.Unlock()
}

func (s *contractLeaseSession) setIdentity(identity string) {
	s.mu.Lock()
	s.identity = identity
	s.mu.Unlock()
}

func (s *contractLeaseSession) wasReleased() bool {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.released
}

func waitForLeaseState(t *testing.T, lease *processlease.Lease, want processlease.State) {
	t.Helper()
	deadline := time.Now().Add(time.Second)
	for time.Now().Before(deadline) {
		if lease.State() == want {
			return
		}
		time.Sleep(time.Millisecond)
	}
	t.Fatalf("lease state = %s; want %s", lease.State(), want)
}

func requireJSONStrings(t testing.TB, value any, want []string, label string) {
	t.Helper()
	raw, ok := value.([]any)
	if !ok {
		t.Fatalf("%s is not an array: %#v", label, value)
	}
	got := make([]string, len(raw))
	for index, item := range raw {
		current, ok := item.(string)
		if !ok {
			t.Fatalf("%s[%d] is not a string: %#v", label, index, item)
		}
		got[index] = current
	}
	requireExactStrings(t, got, want, label)
}

func readGeneratedExtensionObject(t testing.TB, path string) map[string]any {
	t.Helper()
	artifact, ok := contractsgen.Index[path]
	if !ok {
		t.Fatalf("generated Extensions artifact %q is not packaged", path)
	}
	var object map[string]any
	if err := json.Unmarshal([]byte(artifact.JSON), &object); err != nil {
		t.Fatalf("decode generated Extensions artifact %q: %v", path, err)
	}
	return object
}

func jsonEqual(left, right any) bool {
	leftJSON, leftErr := json.Marshal(left)
	rightJSON, rightErr := json.Marshal(right)
	return leftErr == nil && rightErr == nil && string(leftJSON) == string(rightJSON)
}

func requireExactStrings(t testing.TB, got, want []string, label string) {
	t.Helper()
	if len(got) != len(want) {
		t.Fatalf("%s = %v; want %v", label, got, want)
	}
	for index := range got {
		if got[index] != want[index] {
			t.Fatalf("%s = %v; want %v", label, got, want)
		}
	}
}
