import assert from "node:assert/strict";
import test from "node:test";
import { readFileSync } from "node:fs";
import { resolveCommandInputs } from "../../contract/harness-contract.mjs";
import { validateSchemaSync } from "../../contract/schema-registry.mjs";
import { loadExecutionTopology } from "../../generated-artifacts/execution-topology.mjs";
import { loadTestCatalog } from "../../test-catalog/index.mjs";
import validateBrowserE2eBatchManifest from "../../contract/generated/schema-validators/validateCartularyBrowserE2eBatchManifest.cjs";
import validateTestFamilyManifest from "../../contract/generated/schema-validators/validateCartularyTestFamilyManifest.cjs";
import { assertSchema } from "../../contract/schema-validation.mjs";

const root = new URL("../../../../", import.meta.url).pathname;

test("v16 rejects ownership partitions and preserves exact cross-owner selection", async () => {
  const { normalizeBrowserBatchStages } = await import("../browser-batch-manifest.mjs");
  const { browserCohort } = await import("../browser-cohorts.mjs");
  const { browserCompatibility } = await import("../browser-compatibility.mjs");
  const manifest = JSON.parse(readFileSync(new URL("../../../browser_e2e_batch_manifest.json", import.meta.url), "utf8"));
  assert.equal(manifest.schema_id, validateBrowserE2eBatchManifest.schemaID);
  validateSchemaSync(manifest.schema_id, manifest);
  assert.throws(() => normalizeBrowserBatchStages({ ...manifest, schema_id: "cartulary.browser_e2e_batch_manifest.v14" }), /schema/);
  const legacyOwner = structuredClone(manifest);
  legacyOwner.stages[0].groups[0].owner_id = "harness.browser";
  assert.throws(() => normalizeBrowserBatchStages(legacyOwner), /additional properties/);
  assert.throws(() => validateSchemaSync(manifest.schema_id, legacyOwner));
  const stages = normalizeBrowserBatchStages(manifest);
  const { rowByID } = loadTestCatalog(root);
  const stage = stages.get("support");
  const partition = stage.groups.find((group) => new Set(group.selectedRowIDs.map((id) => rowByID.get(id).owner_id)).size > 1);
  assert.ok(partition);
  assert.equal(Object.hasOwn(partition, "ownerID"), false);
  const all = partition.selectedRowIDs.map((id) => rowByID.get(id));
  const selected = [all[0], all.find((row) => row.owner_id !== all[0].owner_id)];
  const cohort = browserCohort(partition, selected, stage.invocationPolicy);
  assert.deepEqual(cohort.selectedRowIDs, selected.map((row) => row.row_id).sort());
  assert.equal(cohort.name, browserCohort(partition, [...selected].reverse(), stage.invocationPolicy).name);
  for (const group of stages.values()) for (const partition of group.groups) {
    const rows = partition.selectedRowIDs.map((id) => rowByID.get(id));
    // The generator places a row only in the partition of its exact
    // compatibility tuple, which is why the runner checks membership.
    for (const row of rows) {
      assert.deepEqual(browserCompatibility(partition, group.invocationPolicy, row), browserCompatibility(partition, group.invocationPolicy), row.row_id);
      browserCohort(partition, [row], group.invocationPolicy);
    }
    if (partition.stateScope !== "test_owned") assert.equal(rows.length, 1);
  }
});

test("browser manifest admission rejects missing and mistyped execution metadata", async () => {
  const { normalizeBrowserBatchStages, validateBrowserBatchManifestShape } = await import("../browser-batch-manifest.mjs");
  const manifest = JSON.parse(readFileSync(new URL("../../../browser_e2e_batch_manifest.json", import.meta.url), "utf8"));
  for (const field of ["runtime_profile_id", "resource_profile_id", "fixture_capability", "project", "config",
    "state_scope", "postgres_isolation", "workers", "preparation_operations", "selected_row_ids", "specs",
    "service_requirement", "service_dependencies", "browser_session_group"]) {
    const missing = structuredClone(manifest);
    delete missing.partitions[0][field];
    assert.throws(() => validateBrowserBatchManifestShape(missing, "missing execution metadata"), /validation failed/, field);
    assert.throws(() => normalizeBrowserBatchStages(missing), /validation failed/, field);
  }
  for (const [field, value] of [["runtime_profile_id", null], ["resource_profile_id", 12],
    ["project", ["chromium"]], ["workers", 1], ["preparation_operations", {}],
    ["service_dependencies", "postgres"], ["selected_row_ids", []], ["specs", []]]) {
    const malformed = structuredClone(manifest);
    malformed.partitions[0][field] = value;
    assert.throws(() => validateBrowserBatchManifestShape(malformed, "mistyped execution metadata"), /validation failed/, field);
  }
});

test("topology resolves four or six lanes and rejects invalid public controls", () => {
  const { raw, taskSurface } = loadExecutionTopology({ root });
  for (const target of ["test-fast", "check", "ci", "test-slice", "browser-e2e", "browser-e2e-visual-update"]) {
    const scope = target === "test-slice" ? { OWNER: "harness.browser" } : target === "browser-e2e" ? { SUITE: "functional" } : {};
    assert.equal(resolveCommandInputs(target, scope, taskSurface).BROWSER_LANES, "4");
    assert.equal(resolveCommandInputs(target, { ...scope, BROWSER_LANES: "6" }, taskSurface).BROWSER_LANES, "6");
    for (const value of ["0", "7", "1.5", "six", ""]) assert.throws(() => resolveCommandInputs(target, { ...scope, BROWSER_LANES: value }, taskSurface));
    assert.throws(() => resolveCommandInputs(target, { ...scope, PLAYWRIGHT_WORKERS: "1" }, taskSurface));
  }
  for (const stage of raw.browser_e2e_batch.stages) for (const group of stage.groups) assert.equal(group.workers, "1");
});

test("catalog rows declare an aggregate placement", () => {
  const [row] = loadTestCatalog(root).rows;
  const family = (rows) => ({ schema_id: validateTestFamilyManifest.schemaID, owner_id: row.owner_id, rows });
  assertSchema(validateTestFamilyManifest, family([row]));
  const legacy = { ...row, minimum_tier: "fast" };
  delete legacy.aggregate_placement;
  assert.throws(() => assertSchema(validateTestFamilyManifest, family([legacy])));
});

test("browser cohorts bind exact cases and execution compatibility independently of reporting ownership", async () => {
  const { browserCohort } = await import("../browser-cohorts.mjs");
  const rows = ["a", "b", "c"].map((id) => ({ row_id: `fixture.${id}`, owner_id: `fixture.owner_${id}`,
    runner: "playwright", browser_state_scope: "test_owned", runtime_profile_id: "default",
    fixture_capability: "browser_stack", postgres_isolation: "exclusive",
    resource_profile_id: "browser_ordinary", service_dependencies: ["postgres"], evidence_class: "browser",
    selector: { file: `apps/web/e2e/${id}.spec.ts`, project_id: "chromium", stage: "webserver_backed", titles: ["repeated title"] } }));
  const partition = { name: "fixture", stateScope: "test_owned", stageName: "webserver-backed",
    stageTarget: "browser-e2e-webserver-backed", frontendArtifactID: "production", stageScheduleTags: [], stageSchedulerNeeds: [],
    target: "browser-e2e-webserver-backed", kind: "duration_balanced_specs", coverage: "authoritative",
    executionDependency: "browser_ordinary", dependencyTarget: "", workers: "1", config: "playwright.config.ts",
    project: "chromium", runtimeProfileID: "default", runtimeKind: "default", keyRingManifestPath: "",
    resourceProfileID: "browser_ordinary", fixtureCapability: "browser_stack", postgresIsolation: "exclusive",
    fixtureProfileID: "", serviceRequirement: "test-services", serviceDependencies: ["postgres"], preparationOperations: [],
    browserSessionGroup: "fixture-session", selectedRowIDs: rows.map((row) => row.row_id),
    specs: rows.map((row) => row.selector.file) };
  const policy = { startup_ms: 20, cleanup_ms: 10 };
  const subset = browserCohort(partition, [rows[1]], policy);
  for (const key of ["frontendArtifactID", "config", "runtimeKind", "keyRingManifestPath", "serviceRequirement"]) {
    assert.notEqual(subset.name, browserCohort({ ...partition, [key]: "changed" }, [rows[1]], policy).name, key);
  }
  for (const key of ["stageName", "stageTarget", "target", "coverage", "browserSessionGroup", "executionDependency", "dependencyTarget"]) {
    assert.equal(subset.name, browserCohort({ ...partition, [key]: "changed" }, [rows[1]], policy).name, key);
  }
  assert.equal(subset.name, browserCohort({ ...partition, stageScheduleTags: ["changed"] }, [rows[1]], policy).name);
  assert.notEqual(subset.name, browserCohort({ ...partition, stageSchedulerNeeds: ["changed"] }, [rows[1]], policy).name);
  assert.equal(subset.name, browserCohort(partition, [{ ...rows[1], selector: { ...rows[1].selector, stage: "stateful" } }], policy).name);
  assert.deepEqual(subset.specs, [rows[1].selector.file]);
  assert.notEqual(subset.name, browserCohort(partition, rows.slice(0, 2), policy).name);
  for (const key of ["startup_ms", "cleanup_ms"]) {
    assert.notEqual(subset.name, browserCohort(partition, [rows[1]], { ...policy, [key]: 21 }).name);
  }
  assert.equal(subset.name, browserCohort({ ...partition, name: "another-label", selectedRowIDs: ["unselected", ...partition.selectedRowIDs].reverse(),
    specs: ["apps/web/e2e/unselected.spec.ts", ...partition.specs].reverse() }, [{ ...rows[1], owner_id: "changed.owner" }], policy).name);
  // The runner holds a cohort to its partition by membership, file and
  // project; the rest of a row's compatibility is the generator's, which
  // placed the row in the partition (TH-HARNESS-REQ-807).
  for (const changed of [
    { ...rows[0], row_id: "fixture.unselected" },
    { ...rows[0], selector: { ...rows[0].selector, project_id: "other" } },
    { ...rows[0], selector: { ...rows[0].selector, file: "apps/web/e2e/unselected.spec.ts" } },
  ]) assert.throws(() => browserCohort(partition, [changed], policy), /compatibility/);
  for (const scope of ["isolated", "measurement"]) {
    assert.throws(() => browserCohort({ ...partition, stateScope: scope }, rows, policy), /compatibility/);
  }
  assert.throws(() => browserCohort(partition, [rows[0], rows[0]], policy), /compatibility/);
  assert.throws(() => browserCohort(partition, [], policy), /compatibility/);
  const paired = { ...rows[0], selector: { ...rows[0].selector, titles: ["z", "a"], scenario_ids: ["scenario.z", "scenario.a"] } };
  const identity = browserCohort(partition, [paired], policy).name;
  assert.equal(identity, browserCohort(partition, [{ ...paired, selector: { ...paired.selector,
    titles: [...paired.selector.titles].reverse(), scenario_ids: [...paired.selector.scenario_ids].reverse() } }], policy).name);
  assert.notEqual(identity, browserCohort(partition, [{ ...paired, selector: { ...paired.selector,
    scenario_ids: [...paired.selector.scenario_ids].reverse() } }], policy).name, "scenario/title associations remain bound");
});

// Testing Harness NLSpec §12.5: the reset drain exceeds the shutdown deadline
// configured for every started backend by the declared margin. The start
// script reads that deadline from the same authored policy.
test("browser reset drain keeps a declared margin above the configured backend shutdown deadline", () => {
  const topology = JSON.parse(readFileSync(new URL("../../../execution_topology_manifest.json", import.meta.url), "utf8"));
  const policy = topology.browser_reset_policy;
  assert.equal(policy.max_attempts, 1);
  assert.ok(policy.backend_drain_margin_ms > 0);
  assert.ok(policy.backend_drain_timeout_ms > policy.backend_shutdown_drain_seconds * 1000 + policy.backend_drain_margin_ms);
});

test("test-owned cohorts run to completion; shared-state cohorts stop at the first failure", async () => {
  const { normalizeBrowserBatchStages } = await import("../browser-batch-manifest.mjs");
  const { browserCohort, playwrightFailureArguments } = await import("../browser-cohorts.mjs");
  const manifest = JSON.parse(readFileSync(new URL("../../../browser_e2e_batch_manifest.json", import.meta.url), "utf8"));
  const { rowByID } = loadTestCatalog(root);
  const scopes = new Set();
  for (const stage of normalizeBrowserBatchStages(manifest).values()) for (const partition of stage.groups) {
    const cohort = browserCohort(partition, [rowByID.get(partition.selectedRowIDs[0])], stage.invocationPolicy);
    scopes.add(partition.stateScope);
    assert.deepEqual(playwrightFailureArguments(cohort), partition.stateScope === "test_owned" ? [] : ["--max-failures=1"], partition.name);
  }
  assert.ok(scopes.has("test_owned") && scopes.size > 1, "fixture covers both policies");
});

// TH-HARNESS-REQ-807: a browser group takes its rows from the plan's
// Playwright bindings, so its cohort is the same whether it is built from
// the catalog's rows or from their bindings, and the group runner and its
// reporter import no catalog module.
test("browser groups take their rows from Playwright bindings and load no catalog", async () => {
  const { normalizeBrowserBatchStages } = await import("../browser-batch-manifest.mjs");
  const { browserCohort, playwrightBindingRows, playwrightBindings } = await import("../browser-cohorts.mjs");
  const manifest = JSON.parse(readFileSync(new URL("../../../browser_e2e_batch_manifest.json", import.meta.url), "utf8"));
  const { rowByID } = loadTestCatalog(root);
  let visual = 0;
  for (const stage of normalizeBrowserBatchStages(manifest).values()) for (const partition of stage.groups) {
    const rows = partition.selectedRowIDs.map((id) => rowByID.get(id));
    const bound = playwrightBindingRows(playwrightBindings(rows));
    for (const [index, row] of rows.entries()) {
      assert.deepEqual(bound[index].selector.titles, row.selector.titles);
      assert.deepEqual(bound[index].selector.scenario_ids, row.selector.scenario_ids);
      if (row.selector.scenario_ids) visual++;
    }
    const size = partition.stateScope === "test_owned" ? rows.length : 1;
    assert.equal(browserCohort(partition, bound.slice(0, size), stage.invocationPolicy).name,
      browserCohort(partition, rows.slice(0, size), stage.invocationPolicy).name, partition.name);
    // A binding of another project or file is outside the partition.
    assert.throws(() => browserCohort(partition, [{ ...bound[0], selector: { ...bound[0].selector, project_id: "other-project" } }], stage.invocationPolicy), /violates compatibility/u);
    assert.throws(() => browserCohort(partition, [{ ...bound[0], selector: { ...bound[0].selector, file: "apps/web/e2e/other.spec.ts" } }], stage.invocationPolicy), /violates compatibility/u);
  }
  assert.ok(visual > 0, "no binding carried scenario IDs");
  const binding = { row_id: "web.fixture.e2e.a", runner: "playwright", selectors: ["suite › case"], project_id: "chromium", file: "apps/web/e2e/a.spec.ts" };
  assert.deepEqual(playwrightBindingRows([binding]), [{ row_id: binding.row_id, runner: "playwright", selector: { file: binding.file, project_id: "chromium", titles: binding.selectors } }]);
  for (const malformed of [[], [{ ...binding, runner: "vitest" }], [{ ...binding, selectors: [] }], [{ ...binding, extra: 1 }],
    [{ ...binding, scenario_ids: ["one", "two"] }], [binding, binding], [{ ...binding, file: "" }]]) {
    assert.throws(() => playwrightBindingRows(malformed), /Playwright binding/u);
  }
  for (const module of ["../browser-catalog-group-cli.mjs", "../playwright-cohort-reporter.mjs"]) {
    const source = readFileSync(new URL(module, import.meta.url), "utf8");
    assert.doesNotMatch(source, /test-catalog\/index\.mjs|loadTestCatalog|loadCatalogMetadata/u, module);
  }
});
