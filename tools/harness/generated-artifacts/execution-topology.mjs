import { createHash } from "node:crypto";
import { readFileSync } from "node:fs";
import path from "node:path";
import { fileURLToPath } from "node:url";

import { normalizeRuntimeBinaryEntries } from "../contract/runtime-binary-registry.mjs";
import { loadTestCatalog } from "../test-catalog/index.mjs";
import { browserBatchManifestSchemaID, browserCompatibility, browserPartitionContract, browserSelectorStage } from "../browser/browser-compatibility.mjs";

const scriptDir = path.dirname(fileURLToPath(import.meta.url));
const repoRoot = path.resolve(scriptDir, "..", "..", "..");
export const executionTopologySchemaID = validateExecutionTopology.schemaID;
import { projectOperationBindings, readOperationOwner } from "../execution/operations.mjs";
import validateExecutionTopology from "../contract/generated/schema-validators/validateCartularyExecutionTopology.cjs";
import validateSchedulerManifest from "../contract/generated/schema-validators/validateCartularySchedulerManifest.cjs";
import validateTaskSurfaceOwner from "../contract/generated/schema-validators/validateCartularyTaskSurfaceOwner.cjs";
import { assertSchema } from "../contract/schema-validation.mjs";
export const taskSurfaceOwnerSchemaID = validateTaskSurfaceOwner.schemaID;
export const taskSurfaceSchemaID = "cartulary.task_surface_manifest.v17";
const schedulerManifestSchemaID = validateSchedulerManifest.schemaID;
export const defaultExecutionTopologyManifestPath = path.join(
  repoRoot,
  "tools",
  "execution_topology_manifest.json",
);

function compareASCII(left, right) {
  return left < right ? -1 : left > right ? 1 : 0;
}

function clone(value) {
  return structuredClone(value);
}

function readJSON(file) {
  return JSON.parse(readFileSync(file, "utf8"));
}

function resolveRepoPath(root, value) {
  return path.isAbsolute(value) ? value : path.join(root, value);
}

function requireSchema(value, schemaID, label) {
  if (!value || typeof value !== "object" || Array.isArray(value)) {
    throw new Error(`${label} must be an object`);
  }
  if (value.schema_id !== schemaID) {
    throw new Error(`${label} must declare schema_id ${schemaID}`);
  }
}

function assertArray(value, label) {
  if (!Array.isArray(value)) throw new Error(`${label} must be an array`);
  return value;
}

function uniqueByID(values, label) {
  const byID = new Map();
  for (const value of assertArray(values, label)) {
    if (!value || typeof value.id !== "string" || value.id === "") {
      throw new Error(`${label} entries must declare id`);
    }
    if (byID.has(value.id)) throw new Error(`${label} contains duplicate id ${value.id}`);
    byID.set(value.id, value);
  }
  return byID;
}

function normalizeExecutionDependencies(raw, targets) {
  const dependencies = assertArray(raw.execution_dependencies, "execution_dependencies")
    .map((entry) => ({
      id: String(entry.id ?? ""),
      target: String(entry.target ?? ""),
      category: String(entry.category ?? ""),
      order: Number(entry.order),
      serviceBacked: entry.service_backed === true,
      supportTarget: entry.support_target === true,
    }))
    .sort((left, right) => left.order - right.order || compareASCII(left.id, right.id));
  const ids = new Set();
  for (const entry of dependencies) {
    if (!/^[a-z][a-z0-9_]*$/u.test(entry.id) || ids.has(entry.id)) {
      throw new Error(`execution_dependencies contains invalid or duplicate id ${entry.id}`);
    }
    ids.add(entry.id);
    if (!/^[a-z][a-z0-9-]*$/u.test(entry.target)) throw new Error(`execution dependency ${entry.id} has unknown target ${entry.target}`);
    if (!new Set(["backend", "frontend", "browser"]).has(entry.category)) {
      throw new Error(`execution dependency ${entry.id} has unknown category ${entry.category}`);
    }
    if (!Number.isInteger(entry.order) || entry.order < 0) {
      throw new Error(`execution dependency ${entry.id} order must be non-negative`);
    }
  }
  return dependencies;
}

function validateBrowserOwner(raw, dependencyIDs, targets, runtimeProfileIDs) {
  const profileIDs = uniqueByID(raw.browser_e2e_batch?.runtime_profiles, "browser_e2e_batch.runtime_profiles");
  for (const id of profileIDs.keys()) {
    if (!runtimeProfileIDs.has(id)) throw new Error(`browser runtime profile ${id} is unknown`);
  }
  const stageNames = new Set();
  for (const stage of assertArray(raw.browser_e2e_batch?.stages, "browser_e2e_batch.stages")) {
    if (stageNames.has(stage.name)) throw new Error(`duplicate browser stage ${stage.name}`);
    stageNames.add(stage.name);
    if (!/^[a-z][a-z0-9-]*$/u.test(stage.target)) throw new Error(`browser stage ${stage.name} has unknown target ${stage.target}`);
    const artifact = raw.browser_e2e_batch.frontend_artifacts?.[stage.frontend_artifact_id];
    if (!artifact || !targets.has(artifact.producer_operation) || !/^[a-z][a-z0-9-]*$/u.test(artifact.producer_report_key) ||
        !/^apps\/web\/dist(?:-measurement)?$/u.test(artifact.path) ||
        !Array.isArray(artifact.entries) || artifact.entries.length === 0 ||
        artifact.entries.some((entry) => !/^[a-z]+\.html$/u.test(entry))) {
      throw new Error(`browser stage ${stage.name} has invalid frontend artifact`);
    }
    const groups = new Set();
    for (const group of assertArray(stage.groups, `browser stage ${stage.name} groups`)) {
      if (groups.has(group.name)) throw new Error(`browser stage ${stage.name} has duplicate group ${group.name}`);
      groups.add(group.name);
      if (group.workers !== "1") throw new Error(`browser group ${group.name} requires exactly one worker`);
      if (!/^[a-z][a-z0-9-]*$/u.test(group.target)) throw new Error(`browser group ${group.name} has unknown target ${group.target}`);
      if (!dependencyIDs.has(group.execution_dependency)) {
        throw new Error(`browser group ${group.name} has unknown execution dependency ${group.execution_dependency}`);
      }
      if (group.selected_row_ids !== undefined || group.specs !== undefined) {
        throw new Error(`browser group ${group.name} must derive selectors from the catalog`);
      }
    }
  }
}

export function serviceRequirementForRuntimeProfile(profile) {
  return (profile.managed_service_ids ?? []).length > 0 ? "test-services" : "none";
}

export function loadExecutionTopology(options = {}) {
  const root = path.resolve(options.root ?? repoRoot);
  const manifestPath = resolveRepoPath(
    root,
    options.manifestPath ?? process.env.CARTULARY_EXECUTION_TOPOLOGY_MANIFEST ?? defaultExecutionTopologyManifestPath,
  );
  const raw = readJSON(manifestPath);
  requireSchema(raw, executionTopologySchemaID, manifestPath);
  assertSchema(validateExecutionTopology, raw);
  if (typeof raw.task_surface_owner !== "string" || raw.task_surface_owner.includes(".generated.")) {
    throw new Error("task_surface_owner must reference an authored owner input");
  }
  const taskSurfaceOwnerPath = resolveRepoPath(root, raw.task_surface_owner);
  const taskSurface = readJSON(taskSurfaceOwnerPath);
  requireSchema(taskSurface, taskSurfaceOwnerSchemaID, taskSurfaceOwnerPath);
  if (raw.browser_lane_policy.default > raw.browser_lane_policy.maximum) throw new Error("invalid browser lane policy");
  for (const target of taskSurface.targets) {
    const input = target.input_contract?.inputs.find((entry) => entry.name === "BROWSER_LANES");
    if (input) Object.assign(input, { default: raw.browser_lane_policy.default, max: raw.browser_lane_policy.maximum });
  }
  const operationOwner = readOperationOwner(root);
  const targets = new Set(Object.keys(operationOwner.operations));
  const runtimeProfiles = uniqueByID(raw.runtime_profiles, "runtime_profiles");
  uniqueByID(raw.resource_profiles, "resource_profiles");
  const executionDependencies = normalizeExecutionDependencies(raw, targets);
  const executionDependencyByID = new Map(executionDependencies.map((entry) => [entry.id, entry]));
  const runtimeBinaries = normalizeRuntimeBinaryEntries(raw.runtime_binaries, { operationIDs: targets });
  validateBrowserOwner(raw, new Set(executionDependencyByID.keys()), targets, new Set(runtimeProfiles.keys()));
  return {
    root,
    manifestPath,
    raw: clone(raw),
    generatedOutputs: clone(raw.generated_outputs),
    executionDependencies,
    executionDependencyByID,
    runtimeBinaries,
    taskSurface: projectOperationBindings(taskSurface, readOperationOwner(root)),
    taskSurfaceOwnerPath,
    browserBatch: clone(raw.browser_e2e_batch),
  };
}

export function resolveBrowserFrontendArtifact(root, stageName, rawTopology) {
  const browser = rawTopology?.browser_e2e_batch ?? loadExecutionTopology({ root }).browserBatch;
  const stage = browser.stages.find((entry) => entry.name === stageName);
  if (!stage) throw new Error(`unknown browser frontend stage ${stageName}`);
  return browser.frontend_artifacts[stage.frontend_artifact_id];
}

export function renderTaskSurfaceManifest(topology) {
  const taskSurface = clone(topology.taskSurface);
  delete taskSurface.schema_id;
  return { schema_id: taskSurfaceSchemaID, ...taskSurface };
}

function runtimeProfileByID(raw) {
  return new Map(raw.runtime_profiles.map((entry) => [entry.id, {
    ...entry,
    browserCapable: entry.browser_capable === true,
    serviceRequirement: serviceRequirementForRuntimeProfile(entry),
  }]));
}

export function renderBrowserBatchManifest(topology) {
  const globalRuntimeProfiles = runtimeProfileByID(topology.raw);
  const catalogRows = loadTestCatalog(topology.root).rows;
  const partitions = new Map();
  const stages = topology.browserBatch.stages.map((stage) => {
    const memberships = new Map();
    for (const policyGroup of stage.groups) {
      const selectorStage = browserSelectorStage(policyGroup.kind);
      const runtimeProfileID = policyGroup.runtime_profile_id ?? "default";
      const runtimeProfile = globalRuntimeProfiles.get(runtimeProfileID);
      if (!runtimeProfile?.browserCapable) throw new Error(`non-browser runtime ${runtimeProfileID}`);
      const browserRuntime = topology.browserBatch.runtime_profiles.find((profile) => profile.id === runtimeProfileID);
      const rows = catalogRows.filter((row) => row.runner === "playwright" &&
        row.selector.stage === selectorStage && row.runtime_profile_id === runtimeProfileID);
      if (!rows.length) throw new Error(`browser policy ${policyGroup.name} selects no rows`);
      const ordinary = ["webserver_backed", "stateful", "support"].includes(selectorStage);
      for (const row of rows) {
        const executionStage = ordinary ? "webserver-backed" : stage.name;
        const group = {
          target: ordinary ? "browser-e2e-webserver-backed" : stage.target,
          kind: ordinary ? "duration_balanced_specs" : policyGroup.kind,
          execution_stage: executionStage,
          frontend_artifact_id: stage.frontend_artifact_id,
          scheduler_needs: [...(stage.scheduler_needs ?? [])].sort(compareASCII),
          workers: "1", state_scope: row.browser_state_scope,
          project: row.selector.project_id, config: "playwright.config.ts",
          runtime_profile_id: runtimeProfileID, resource_profile_id: row.resource_profile_id,
          fixture_capability: row.fixture_capability, service_requirement: runtimeProfile.serviceRequirement,
          service_dependencies: [...row.service_dependencies], postgres_isolation: row.postgres_isolation,
          preparation_operations: [...(row.preparation_operations ?? [])],
          ...(row.fixture_profile_id ? { fixture_profile_id: row.fixture_profile_id } : {}),
        };
        const contract = { ...browserPartitionContract({ ...stage, name: executionStage }, group, browserRuntime), selectedRowIDs: [row.row_id] };
        const key = JSON.stringify(browserCompatibility(contract, topology.browserBatch.invocation_policy, row));
        const name = `partition-${createHash("sha256").update(key).digest("hex")}`;
        const partition = partitions.get(name) ?? { ...group, name, browser_session_group: name, selected_row_ids: [], specs: [] };
        if (!partition.selected_row_ids.includes(row.row_id)) partition.selected_row_ids.push(row.row_id);
        if (!partition.specs.includes(row.selector.file)) partition.specs.push(row.selector.file);
        partitions.set(name, partition);
        const membership = memberships.get(name) ?? { partition: name, selected_row_ids: [] };
        membership.selected_row_ids.push(row.row_id);
        memberships.set(name, membership);
      }
    }
    return { ...clone(stage), groups: [...memberships.values()].map((membership) => ({
      ...membership, selected_row_ids: membership.selected_row_ids.sort(compareASCII),
    })).sort((a, b) => compareASCII(a.partition, b.partition)) };
  });
  return {
    schema_id: browserBatchManifestSchemaID,
    invocation_policy: clone(topology.browserBatch.invocation_policy),
    runtime_profiles: topology.browserBatch.runtime_profiles.map((profile) => ({
      ...clone(profile),
      service_requirement: globalRuntimeProfiles.get(profile.id).serviceRequirement,
    })),
    partitions: [...partitions.values()].map((partition) => ({ ...partition,
      selected_row_ids: partition.selected_row_ids.sort(compareASCII), specs: partition.specs.sort(compareASCII),
    })).sort((a, b) => compareASCII(a.name, b.name)),
    stages,
  };
}
