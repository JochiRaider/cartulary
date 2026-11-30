import { readdirSync } from "node:fs";
import path from "node:path";

import { assertMachineEvidencePath } from "../contract/artifact-reader.mjs";
import { HarnessConfigError } from "../contract/harness-contract.mjs";
import { canonicalJSONString, semanticJSONDigest } from "../contract/semantic-json.mjs";
import { normalizeRuntimeBinaryEntries } from "../contract/runtime-binary-registry.mjs";
import { loadPerformanceFixtureSnapshotRegistry } from "../performance-fixture/index.mjs";
import { loadVerificationContracts } from "./verification-contracts.mjs";
import { assertSortedUnique, createRowSelectorResolver } from "./selector-resolution.mjs";
import { assertFixtureServiceDependencies } from "./service-dependencies.mjs";
import { validatePostgresFixturePolicy } from "./postgres-fixture-policy.mjs";
import { inspectExecutableRepositoryPath, readExecutableRepositoryJSON } from "./restricted-input-boundary.mjs";
import validateExecutionTopology from "../contract/generated/schema-validators/validateCartularyExecutionTopology.cjs";
import validateTestCatalogCheckSummary from "../contract/generated/schema-validators/validateCartularyTestCatalogCheckSummary.cjs";
import validateTestCatalogRowMigration from "../contract/generated/schema-validators/validateCartularyTestCatalogRowMigration.cjs";
import validateTestFamilyManifest from "../contract/generated/schema-validators/validateCartularyTestFamilyManifest.cjs";
import validateTestOwnerRegistry from "../contract/generated/schema-validators/validateCartularyTestOwnerRegistry.cjs";
import validateTestRunnerRegistry from "../contract/generated/schema-validators/validateCartularyTestRunnerRegistry.cjs";
import { assertSchema } from "../contract/schema-validation.mjs";

const ownerRegistrySchemaID = validateTestOwnerRegistry.schemaID;
const familyManifestSchemaID = validateTestFamilyManifest.schemaID;
const rowMigrationSchemaID = validateTestCatalogRowMigration.schemaID;
const runnerRegistrySchemaID = validateTestRunnerRegistry.schemaID;
export const evidenceEpoch = "cartulary.test_evidence.nlspec.v1";
const expectedRunners = Object.freeze({
  go: "go_exact_tests",
  playwright: "playwright_exact_scenarios",
  shell: "shell_registered_command",
  vitest: "vitest_exact_titles",
});
const expectedRunnerDefinitions = Object.freeze({
  go: {
    runner: "go",
    selector_kind: "go_exact_tests",
    adapter_path: "internal/testutil/harnessrows/events.go",
    approved_roots: ["cmd", "internal", "referencepacks", "tools/contractgen", "tools/embedwebassets", "tools/objectstoreprobe", "tools/openapi-assemble", "tools/openapi-compatibility", "tools/openapi-operation-catalog", "tools/reference-pack-modules", "tools/testservices"],
  },
  playwright: {
    runner: "playwright",
    selector_kind: "playwright_exact_scenarios",
    adapter_path: "tools/harness/execution/runners/playwright.mjs",
    approved_roots: ["apps/web/e2e"],
    project_ids: ["chromium"],
    stages: ["accessibility", "measurement", "stateful", "support", "visual", "webserver_backed"],
  },
  shell: {
    runner: "shell",
    selector_kind: "shell_registered_command",
    adapter_path: "tools/harness/execution/runners/shell.mjs",
    approved_roots: [],
  },
  vitest: {
    runner: "vitest",
    selector_kind: "vitest_exact_titles",
    adapter_path: "tools/harness/execution/runners/vitest.mjs",
    approved_roots: ["apps/web", "packages"],
    project_ids: ["browser-unit", "harness-node", "node-unit", "renderer-node"],
  },
});
const expectedProfiles = Object.freeze({
  runtime_profiles: ["default", "network_flow_claimed", "none"],
  resource_profiles: [
    "backend_capacity_isolated",
    "backend_capacity_postgres_heavy",
    "browser_measurement_quiet",
    "browser_ordinary",
    "credential_capacity_quiet",
    "go_security_analysis",
    "go_vulnerability_analysis",
    "harness_contract",
    "harness_installed_browser",
    "io_heavy",
    "managed_process",
    "package_qualification",
    "performance_fixture_builder",
    "postgres_catalog_isolated",
    "postgres_heavy",
    "renderer_browser",
    "standard",
    "ui_review_browser",
    "ui_review_browser_pair",
    "ui_review_diagnostic",
    "ui_review_parallel",
    "ui_review_raster",
    "ui_review_report",
  ],
});
function asciiCompare(left, right) {
  return left < right ? -1 : left > right ? 1 : 0;
}

function assertContainedRegularFile(root, relativeFile, expectedRoot, label) {
  if (path.isAbsolute(relativeFile) || relativeFile.includes("\\")) {
    throw new Error(`${label} must be a normalized repository-relative path`);
  }
  const normalized = path.posix.normalize(relativeFile);
  if (normalized !== relativeFile || normalized.startsWith("../")) {
    throw new Error(`${label} contains traversal or normalization drift`);
  }
  if (!relativeFile.startsWith(`${expectedRoot}/`)) {
    throw new Error(`${label} escapes ${expectedRoot}`);
  }
  const candidate = path.resolve(root, relativeFile);
  assertMachineEvidencePath(candidate);
  const admitted = inspectExecutableRepositoryPath(root, relativeFile);
  if (!admitted) throw new Error(`${label} does not exist: ${relativeFile}`);
  if (!admitted.stat.isFile()) {
    throw new Error(`${label} must reference a non-symlink regular file`);
  }
  return candidate;
}

function assertExactIDs(entries, expected, label) {
  const actual = entries.map((entry) => entry.id);
  assertSortedUnique(actual, label);
  if (JSON.stringify(actual) !== JSON.stringify(expected)) {
    throw new Error(`${label} must declare exactly ${expected.join(", ")}`);
  }
}

function loadTopologyProfiles(root) {
  //cartulary:reads tools/execution_topology_manifest.json
  const topologyPath = path.join(root, "tools/execution_topology_manifest.json");
  const topology = readExecutableRepositoryJSON(root, path.relative(root, topologyPath));
  assertSchema(validateExecutionTopology, topology);
  for (const [key, ids] of Object.entries(expectedProfiles)) {
    if (!Array.isArray(topology[key])) {
      throw new Error(`${topologyPath}.${key} must be an array`);
    }
    assertExactIDs(topology[key], ids, `${topologyPath}.${key}`);
  }
  //cartulary:reads tools/scheduler_resource_registry.json
  const resources = readExecutableRepositoryJSON(root, "tools/scheduler_resource_registry.json");
  const knownResources = new Set(resources.resources.map((entry) => entry.name));
  const knownServices = new Set(Object.keys(topology.service_resource_minimums));
  for (const profile of topology.runtime_profiles) {
    assertSortedUnique(
      profile.managed_service_ids,
      `${topologyPath}.runtime_profiles.${profile.id}.managed_service_ids`,
    );
    for (const service of profile.managed_service_ids) {
      if (!knownServices.has(service)) {
        throw new Error(`${topologyPath}.runtime_profiles.${profile.id} has unknown service ${service}`);
      }
    }
  }
  for (const profile of topology.resource_profiles) {
    const claims = Object.keys(profile.resource_claims);
    assertSortedUnique(claims, `${topologyPath}.resource_profiles.${profile.id}.resource_claims`);
    for (const required of ["cpu", "io", "memory_mb", "process"]) {
      if (!Object.hasOwn(profile.resource_claims, required)) {
        throw new Error(
          `${topologyPath}.resource_profiles.${profile.id} must bound executable work with ${required}`,
        );
      }
    }
    for (const [resource, amount] of Object.entries(profile.resource_claims)) {
      if (!knownResources.has(resource) || !Number.isInteger(amount) || amount < 1) {
        throw new Error(`${topologyPath}.resource_profiles.${profile.id} has invalid claim ${resource}`);
      }
    }
  }
  for (const [service, minimums] of Object.entries(topology.service_resource_minimums)) {
    const resourcesForService = Object.keys(minimums);
    assertSortedUnique(resourcesForService, `${topologyPath}.service_resource_minimums.${service}`);
    for (const resource of resourcesForService) {
      if (!knownResources.has(resource)) {
        throw new Error(`${topologyPath}.service_resource_minimums.${service} has unknown resource ${resource}`);
      }
    }
  }
  const runtimeBinaries = normalizeRuntimeBinaryEntries(topology.runtime_binaries);
  return {
    runtimeBinaryIDs: new Set(runtimeBinaries.map((entry) => entry.id)),
    runtimeIDs: new Set(topology.runtime_profiles.map((entry) => entry.id)),
    resourceIDs: new Set(topology.resource_profiles.map((entry) => entry.id)),
    semantic: {
      runtime_binaries: topology.runtime_binaries,
      runtime_profiles: topology.runtime_profiles,
      resource_profiles: topology.resource_profiles,
      service_resource_minimums: topology.service_resource_minimums,
    },
  };
}

function loadRunnerRegistry(root) {
  //cartulary:reads tools/test_runner_registry.json
  const registryPath = path.join(root, "tools/test_runner_registry.json");
  const registry = readExecutableRepositoryJSON(root, path.relative(root, registryPath));
  assertSchema(validateTestRunnerRegistry, registry);
  const runnerIDs = registry.runners.map((entry) => entry.runner);
  assertSortedUnique(runnerIDs, `${registryPath}.runners.runner`);
  if (JSON.stringify(runnerIDs) !== JSON.stringify(Object.keys(expectedRunners).sort(asciiCompare))) {
    throw new Error(`${registryPath} must declare exactly the closed runner set`);
  }
  const byID = new Map();
  for (const runner of registry.runners) {
    if (runner.selector_kind !== expectedRunners[runner.runner]) {
      throw new Error(`${registryPath}.${runner.runner}.selector_kind is inconsistent`);
    }
    if (
      canonicalJSONString(runner) !==
      canonicalJSONString(expectedRunnerDefinitions[runner.runner])
    ) {
      throw new Error(`${registryPath}.${runner.runner} does not match the closed runner definition`);
    }
    assertSortedUnique(runner.approved_roots, `${registryPath}.${runner.runner}.approved_roots`);
    if (runner.project_ids) {
      assertSortedUnique(runner.project_ids, `${registryPath}.${runner.runner}.project_ids`);
    }
    if (runner.stages) {
      assertSortedUnique(runner.stages, `${registryPath}.${runner.runner}.stages`);
    }
    // The Go row runner is the harness runtime's (TH-HARNESS-REQ-872); every
    // other runner's adapter is a Node module.
    assertContainedRegularFile(
      root,
      runner.adapter_path,
      runner.runner === "go" ? "internal/testutil/harnessrows" : "tools/harness/execution/runners",
      `${registryPath}.${runner.runner}.adapter_path`,
    );
    byID.set(runner.runner, runner);
  }
  return { registry, byID };
}

export function validateFixtureProfile({ row, fixtureProfiles, label }) {
  const requiredBindings = row.verification_ids
    .map((verificationID) => fixtureProfiles.verificationBindings.get(verificationID))
    .filter(Boolean);
  const requiredProfileIDs = new Set(requiredBindings.map((entry) => entry.fixture_profile_id));
  if (requiredProfileIDs.size > 1) {
    throw new Error(label + ".verification_ids require incompatible fixture profiles");
  }
  if (requiredProfileIDs.size === 1 && !row.fixture_profile_id) {
    throw new Error(label + ".fixture_profile_id is required by its verification binding");
  }
  if (!row.fixture_profile_id) return;
  const profile = fixtureProfiles.profiles.get(row.fixture_profile_id);
  if (!profile || profile.status !== "active") {
    throw new Error(label + ".fixture_profile_id is unknown or inactive");
  }
  if (requiredProfileIDs.size === 0) {
    throw new Error(label + ".fixture_profile_id has no verification binding");
  }
  if (!requiredProfileIDs.has(row.fixture_profile_id)) {
    throw new Error(label + ".fixture_profile_id diverges from its verification binding");
  }
  const compatibility = profile.compatibility;
  const actual = {
    runner: row.runner,
    evidence_class: row.evidence_class,
    selector_stage: row.selector.stage,
    runtime_profile_id: row.runtime_profile_id,
    resource_profile_id: row.resource_profile_id,
    fixture_capability: row.fixture_capability,
    service_dependencies: row.service_dependencies,
  };
  if (canonicalJSONString(actual) !== canonicalJSONString(compatibility)) {
    throw new Error(label + ".fixture_profile_id is incompatible with the catalog row");
  }
}

function validateRowSemantics({
  row,
  manifest,
  verification,
  runners,
  profiles,
  fixtureProfiles,
  label,
}) {
  if (row.owner_id !== manifest.owner_id) {
    throw new Error(`${label}.owner_id must equal ${manifest.owner_id}`);
  }
  if (!row.family_id.startsWith(`${row.owner_id}.`)) {
    throw new Error(`${label}.family_id must be owner-qualified`);
  }
  if (!row.row_id.startsWith(`${row.family_id}.`)) {
    throw new Error(`${label}.row_id must be family-qualified`);
  }
  assertSortedUnique(row.collaborator_ids, `${label}.collaborator_ids`);
  assertSortedUnique(row.verification_ids, `${label}.verification_ids`);
  assertSortedUnique(row.service_dependencies, `${label}.service_dependencies`);
  for (const [field, values] of [
    ["tests", row.selector.tests],
    ["titles", row.selector.titles],
    // IDs are paired with sorted titles; sorting IDs independently would
    // silently bind an assertion to another stable scenario. Validate uniqueness only.
    ["scenario_ids", row.selector.scenario_ids ? [...row.selector.scenario_ids].sort() : undefined],
  ]) {
    if (values) assertSortedUnique(values, `${label}.selector.${field}`);
  }
  if (row.collaborator_ids.includes(row.owner_id)) {
    throw new Error(`${label}.collaborator_ids must not repeat the primary owner`);
  }
  for (const verificationID of row.verification_ids) {
    const resolved = verification.verificationByID.get(verificationID);
    if (!resolved) {
      throw new Error(`${label}.verification_ids references unknown ${verificationID}`);
    }
    if (resolved.owner_id !== row.owner_id) {
      throw new Error(`${label}.verification_ids ${verificationID} is not owned by ${row.owner_id}`);
    }
    const expectedEvidence = {
      go: "go_test",
      playwright: "playwright",
      shell: "shell",
      vitest: "vitest",
    }[row.runner];
    if (!resolved.verification.evidence_kinds.includes(expectedEvidence)) {
      throw new Error(`${label}.runner ${row.runner} is unsupported by ${verificationID}`);
    }
    if (row.claim_posture.startsWith("claim.") && resolved.verification.profile !== row.claim_posture) {
      throw new Error(`${label}.claim_posture does not match ${verificationID}`);
    }
    if (row.claim_posture === "implementation" && resolved.verification.behavior_class === "claim_publication") {
      throw new Error(`${label} cannot use claim publication for implementation evidence`);
    }
  }
  if (
    row.evidence_class === "measurement" &&
    row.claim_posture === "informative" &&
    new Set(["fast", "standard"]).has(row.aggregate_placement)
  ) {
    throw new Error(`${label} informative measurement must not enter fast or standard tiers`);
  }
  if (!runners.byID.has(row.runner)) {
    throw new Error(`${label}.runner is unsupported`);
  }
  if (!profiles.runtimeIDs.has(row.runtime_profile_id)) {
    throw new Error(`${label}.runtime_profile_id is unresolved`);
  }
  if (row.runner === "playwright" && row.selector.stage !== "measurement" && row.resource_profile_id !== "browser_ordinary") {
    throw new Error(`${label} ordinary browser work must use browser_ordinary`);
  }
  if (!profiles.resourceIDs.has(row.resource_profile_id)) {
    throw new Error(`${label}.resource_profile_id is unresolved`);
  }
  const runtimeProfile = profiles.semantic.runtime_profiles.find(
    (entry) => entry.id === row.runtime_profile_id,
  );
  const resourceProfile = profiles.semantic.resource_profiles.find(
    (entry) => entry.id === row.resource_profile_id,
  );
  for (const dependency of row.service_dependencies) {
    if (!runtimeProfile.managed_service_ids.includes(dependency)) {
      throw new Error(`${label}.service_dependencies ${dependency} is unavailable in ${row.runtime_profile_id}`);
    }
  }
  assertFixtureServiceDependencies(
    row.fixture_capability,
    row.service_dependencies,
    `${label}.fixture_capability`,
  );
  if (
    row.fixture_capability.startsWith("postgres_") &&
    !runtimeProfile.managed_service_ids.includes("postgres")
  ) {
    throw new Error(`${label}.fixture_capability requires a postgres runtime profile`);
  }
  if (row.runner === "playwright" &&
      (!new Set(["test_owned", "isolated", "measurement"]).has(row.browser_state_scope) ||
       (row.browser_state_scope === "measurement") !== (row.selector.stage === "measurement"))) {
    throw new Error(`${label} has an invalid browser state scope`);
  }
  if (row.runner === "playwright" && row.fixture_capability !== "browser_stack") {
    throw new Error(`${label}.fixture_capability must be browser_stack for Playwright`);
  }
  if (row.runner === "vitest" && row.selector.project_id === "renderer-node") {
    if (row.runtime_profile_id !== "none" || row.fixture_capability !== "none" || row.service_dependencies.length !== 0) {
      throw new Error(`${label} renderer-node must not acquire product services or fixtures`);
    }
    if (!new Set(["unit", "integration"]).has(row.evidence_class)) {
      throw new Error(`${label} renderer-node requires an admitted unit or integration context`);
    }
    if (row.evidence_class === "integration" && (row.process_isolation !== "exclusive" || row.resource_profile_id !== "renderer_browser")) {
      throw new Error(`${label} renderer-node integration requires exclusive process and renderer browser capacity`);
    }
  }
  if (row.fixture_capability === "managed_process" && row.runtime_profile_id === "none") {
    throw new Error(`${label}.fixture_capability managed_process requires a runtime profile`);
  }
  if (row.process_isolation !== undefined && !["go", "vitest"].includes(row.runner)) {
    throw new Error(`${label}.process_isolation is supported only for Go and Vitest rows`);
  }
  if (row.runtime_binary_ids !== undefined) {
    if (!["go", "playwright"].includes(row.runner)) throw new Error(`${label}.runtime_binary_ids requires a Go or Playwright row`);
    assertSortedUnique(row.runtime_binary_ids, `${label}.runtime_binary_ids`);
    for (const id of row.runtime_binary_ids) {
      if (!profiles.runtimeBinaryIDs.has(id)) throw new Error(`${label} references unknown runtime binary ${id}`);
    }
  }
  if (row.preparation_operations !== undefined) {
    assertSortedUnique(row.preparation_operations, `${label}.preparation_operations`);
    if (!["go", "vitest"].includes(row.runner)) {
      throw new Error(`${label}.preparation_operations is supported only for Go and Vitest rows`);
    }
    if (row.runner === "go" && row.preparation_operations.includes("harness.playwright_install") &&
      (!row.preparation_operations.includes("harness.frontend_install") || row.resource_profile_id !== "renderer_browser" || row.process_isolation !== "exclusive")) {
      throw new Error(`${label} Go renderer preparation requires frontend installation, exclusive process and renderer browser capacity`);
    }
    if (row.preparation_operations.includes("harness.build_report_renderer") &&
      ((row.runner !== "go" && !(row.runner === "vitest" && row.selector.project_id === "renderer-node" && row.evidence_class === "integration")) || row.resource_profile_id !== "renderer_browser" || row.process_isolation !== "exclusive")) {
      throw new Error(`${label} installed renderer preparation requires an exclusive admitted renderer browser context`);
    }
  }
  if (row.process_isolation !== undefined && row.fixture_capability === "managed_process") {
    throw new Error(`${label}.process_isolation redundantly restates managed_process isolation`);
  }
  if (
    Object.keys(resourceProfile.resource_claims).some((claim) => claim.startsWith("postgres")) &&
    !runtimeProfile.managed_service_ids.includes("postgres")
  ) {
    throw new Error(`${label}.resource_profile_id requires a postgres runtime profile`);
  }
  validateFixtureProfile({ row, fixtureProfiles, label });
}

// Attributes an untyped rejection to a repository subject for the closed
// preparation diagnostic (TH-HARNESS-REQ-854). The message stays for direct
// human output; a typed inner rejection keeps its own cause and subjects.
function attributed(cause, subjects, operation) {
  try {
    return operation();
  } catch (error) {
    if (error instanceof HarnessConfigError && error.diagnostic_cause !== "unclassified") throw error;
    throw new HarnessConfigError(error instanceof Error ? error.message : String(error), {
      reason: error?.failure_reason === "usage_error" ? "usage_error" : "configuration_error",
      diagnosticCause: cause,
      subjects,
    });
  }
}

// Metadata closure is what full preflight and every metadata consumer load.
// It makes no claim about source-selector resolution or complete catalog
// success.
function readCatalogDefinition(root) {
  const registryPath = path.join(root, "tools/test_catalog_owner.json");
  const registry = readExecutableRepositoryJSON(root, path.relative(root, registryPath));
  assertSchema(validateTestOwnerRegistry, registry);
  const ownerIDs = registry.owners.map((entry) => entry.owner_id);
  const manifestPaths = registry.owners.map((entry) => entry.manifest_path);
  assertSortedUnique(ownerIDs, `${registryPath}.owners.owner_id`);
  assertSortedUnique(manifestPaths, `${registryPath}.owners.manifest_path`);

  const verification = loadVerificationContracts(root);
  const knownOwnerIDs = new Set(verification.registry.owners.map((entry) => entry.owner_id));
  const runners = loadRunnerRegistry(root);
  const profiles = loadTopologyProfiles(root);
  const fixtureProfiles = loadPerformanceFixtureSnapshotRegistry(root);
  //cartulary:reads tools/harness_work_graph_owner.json
  const graphOwner = readExecutableRepositoryJSON(root, "tools/harness_work_graph_owner.json");
  if (!(graphOwner.postgres_heavy_packing_target_ms > 0 && graphOwner.postgres_heavy_packing_target_ms <= graphOwner.go_cohort_packing_bound_ms)) {
    throw new Error("postgres_heavy_packing_target_ms must be positive and within the Go packing bound");
  }
  const operationIDs = new Set(Object.keys(graphOwner.operations));
  const manifests = [];
  const rows = [];
  const rowIDs = new Set();

  for (const owner of registry.owners) attributed("catalog_shape", [owner.manifest_path], () => {
    if (owner.manifest_path !== `tools/test_families/${owner.owner_id}.json`) {
      throw new Error(`${registryPath}:${owner.owner_id}.manifest_path must match its owner ID`);
    }
    const manifestFile = assertContainedRegularFile(
      root,
      owner.manifest_path,
      "tools/test_families",
      `${registryPath}:${owner.owner_id}.manifest_path`,
    );
    const manifest = readExecutableRepositoryJSON(root, path.relative(root, manifestFile));
    assertSchema(validateTestFamilyManifest, manifest);
    for (const row of manifest.rows) for (const operationID of row.preparation_operations ?? []) {
      if (!operationIDs.has(operationID)) throw new Error(`${row.row_id} references unknown preparation operation ${operationID}`);
    }
    if (manifest.owner_id !== owner.owner_id) {
      throw new Error(`${owner.manifest_path}.owner_id must equal ${owner.owner_id}`);
    }
    const manifestRowIDs = manifest.rows.map((row) => row.row_id);
    assertSortedUnique(manifestRowIDs, `${owner.manifest_path}.rows.row_id`);
    for (const [index, row] of manifest.rows.entries()) {
      const label = `${owner.manifest_path}.rows[${index + 1}]`;
      validateRowSemantics({
        row,
        manifest,
        verification,
        runners,
        profiles,
        fixtureProfiles,
        label,
      });
      // TH-HARNESS 11.6: a reviewed row estimate stays below the unit timeout.
      if (row.estimated_work_ms !== undefined && row.estimated_work_ms >= graphOwner.default_timeout_ms) {
        throw new Error(`${label}.estimated_work_ms must be below the unit timeout ${graphOwner.default_timeout_ms}`);
      }
      // TH-HARNESS-REQ-865: a Go row must fit one packed cohort, whose estimate
      // includes the invocation's startup and cleanup allowance. Measurement
      // rows run alone under their capacity profile and are exempt.
      if (row.runner === "go" && row.evidence_class !== "measurement") {
        const go = graphOwner.invocation_policies.go;
        const planned = (row.estimated_work_ms ?? graphOwner.evidence_estimates_ms[row.evidence_class]) + go.startup_ms + go.cleanup_ms;
        if (planned > graphOwner.go_cohort_packing_bound_ms) {
          throw new Error(`${label} Go estimate ${planned} ms including startup and cleanup exceeds the packing bound ${graphOwner.go_cohort_packing_bound_ms} ms`);
        }
      }
      if (rowIDs.has(row.row_id)) {
        throw new Error(`duplicate row_id ${row.row_id}`);
      }
      rowIDs.add(row.row_id);
      for (const collaboratorID of row.collaborator_ids) {
        if (!knownOwnerIDs.has(collaboratorID)) {
          throw new Error(`${label}.collaborator_ids references unknown ${collaboratorID}`);
        }
      }
      rows.push(row);
    }
    manifests.push(manifest);
  });

  const familyRoot = path.join(root, "tools/test_families");
  const registeredBasenames = new Set(manifestPaths.map((entry) => path.basename(entry)));
  const actualBasenames = readdirSync(familyRoot)
    .filter((entry) => entry.endsWith(".json"))
    .sort(asciiCompare);
  if (
    JSON.stringify(actualBasenames) !==
    JSON.stringify([...registeredBasenames].sort(asciiCompare))
  ) {
    throw new Error(`${familyRoot} contains an unregistered or missing owner manifest`);
  }

  //cartulary:reads tools/test_catalog_row_migrations.json
  const rowMigrations = readExecutableRepositoryJSON(root, "tools/test_catalog_row_migrations.json");
  assertSchema(validateTestCatalogRowMigration, rowMigrations);
  const retiredRowIDs = rowMigrations.migrations.map((entry) => entry.retired_row_id);
  assertSortedUnique(retiredRowIDs, "tools/test_catalog_row_migrations.json.migrations.retired_row_id");
  for (const migration of rowMigrations.migrations) {
    assertSortedUnique(
      migration.replacement_row_ids,
      `${migration.retired_row_id}.replacement_row_ids`,
    );
    if (rowIDs.has(migration.retired_row_id)) {
      throw new Error(`retired catalog row remains active: ${migration.retired_row_id}`);
    }
    for (const replacement of migration.replacement_row_ids) {
      if (!rowIDs.has(replacement)) {
        throw new Error(`${migration.retired_row_id} has unknown replacement ${replacement}`);
      }
    }
  }

  const postgresFixturePolicy = validatePostgresFixturePolicy(root, rows);
  for (const [verificationID, binding] of fixtureProfiles.verificationBindings) {
    const matchingRows = rows.filter((row) =>
      row.verification_ids.includes(verificationID) &&
      row.fixture_profile_id === binding.fixture_profile_id,
    );
    if (matchingRows.length !== 1) {
      throw new Error(
        "fixture verification binding " + verificationID +
        " must resolve to exactly one catalog row",
      );
    }
  }
  const catalogSemanticDigest = semanticJSONDigest({
    schema_id: registry.schema_id,
    owners: registry.owners.map((owner, index) => ({
      owner_id: owner.owner_id,
      manifest_path: owner.manifest_path,
      status: owner.status,
      manifest: {
        schema_id: manifests[index].schema_id,
        owner_id: manifests[index].owner_id,
        rows: manifests[index].rows,
      },
    })),
    runner_registry: runners.registry,
    profiles: profiles.semantic,
    fixture_profiles: fixtureProfiles.semantic_projection,
    postgres_fixture_policy: postgresFixturePolicy.registry,
    row_migrations: rowMigrations,
  });
  const coveredVerificationIDs = new Set(
    rows.flatMap((row) => row.verification_ids),
  );
  for (const [verificationID, resolved] of verification.verificationByID) {
    if (
      !coveredVerificationIDs.has(verificationID) &&
      !resolved.verification.public_target
    ) {
      throw new Error(
        `active verification ${verificationID} has neither a test catalog row nor a public target`,
      );
    }
  }
  const catalog = {
    registry,
    manifests,
    rows,
    rowByID: new Map(rows.map((row) => [row.row_id, row])),
    verification,
    runners: runners.registry,
    profiles,
    fixtureProfiles,
    postgresFixturePolicy,
    rowMigrations,
    test_catalog_digest: catalogSemanticDigest,
  };
  return { catalog, runners: runners.byID, operationIDs };
}

function resolveSelectors(root, rows, { runners, operationIDs }, complete = false) {
  const resolveSelector = createRowSelectorResolver(root);
  const selectors = new Set();
  const overlaps = [];
  const overlapping = [];
  for (const row of rows) {
    const resolved = attributed("selector_resolution", [row.row_id], () => resolveSelector({ row, runner: runners.get(row.runner), operationIDs }));
    for (const selector of resolved) {
      if (selectors.has(selector)) {
        overlaps.push(`${row.row_id}.selector overlaps ${selector}`);
        overlapping.push(selector);
      }
      selectors.add(selector);
    }
  }
  if (overlaps.length) {
    throw new HarnessConfigError(`${overlaps.length} overlapping catalog selections: ${overlaps.slice(0, 20).join("; ")}`, {
      diagnosticCause: "catalog_coverage",
      subjects: overlapping.sort(asciiCompare),
    });
  }
  resolveSelector.assertTitlePaths(selectors);
  if (complete) resolveSelector.assertSourceCoverage(runners, selectors);
  return [...selectors].filter((selector) => !selector.startsWith("playwright-source:")).length;
}

// Metadata consumers do not acquire source-selector state. This view has no
// complete-catalog success summary; public preflight still uses loadTestCatalog.
export function loadCatalogMetadata(root) {
  return readCatalogDefinition(root).catalog;
}

export function loadTestCatalog(root) {
  const definition = readCatalogDefinition(root);
  const { catalog } = definition;
  const selectorCount = resolveSelectors(root, catalog.rows, definition, true);
  const summary = {
    schema_id: validateTestCatalogCheckSummary.schemaID,
    evidence_epoch: evidenceEpoch,
    status: "pass",
    owner_count: catalog.registry.owners.length,
    family_count: new Set(catalog.rows.map((row) => row.family_id)).size,
    row_count: catalog.rows.length,
    selector_count: selectorCount,
    runner_counts: Object.fromEntries(Object.keys(expectedRunners).sort(asciiCompare).map((runner) => [
      runner, catalog.rows.filter((row) => row.runner === runner).length,
    ])),
    test_catalog_digest: catalog.test_catalog_digest,
    verification_routing_digest: catalog.verification.routing_digest,
  };
  assertSchema(validateTestCatalogCheckSummary, summary);
  return { ...catalog, summary };
}

// Public preflight owns full source closure before setup, and no runner loads
// the catalog: a row runner takes its rows from the plan. This applies the
// complete check's metadata closure and selector resolution to chosen rows
// only, so contract tests can exercise both in a fixture checkout that holds
// those rows' sources and no others. It never returns a complete-success
// summary.
export function loadSelectedTestRows(root, rowIDs) {
  if (!Array.isArray(rowIDs) || rowIDs.length === 0 ||
      rowIDs.some((id) => typeof id !== "string" || id.length === 0) ||
      new Set(rowIDs).size !== rowIDs.length) throw new Error("invalid exact row selection");
  const definition = readCatalogDefinition(root);
  const rows = [...rowIDs].sort(asciiCompare).map((id) => {
    const row = definition.catalog.rowByID.get(id);
    if (!row) throw new Error(`unknown active row ${id}`);
    return row;
  });
  resolveSelectors(root, rows, definition);
  return rows;
}

export function validateTestCatalog(root) {
  return loadTestCatalog(root);
}
