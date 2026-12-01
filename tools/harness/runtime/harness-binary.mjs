import { spawnSync } from "node:child_process";
import path from "node:path";

import { lifecyclePolicy } from "../contract/generated/lifecycle-policy.mjs";
import { parseStrictJSON } from "../contract/strict-json.mjs";
import { workspaceLayout } from "../../workspace_layout.generated.mjs";
import { inputSourcesEnvironment } from "../contract/run-context.mjs";
import validateHarnessAffectedSet from "../contract/generated/schema-validators/validateCartularyHarnessAffectedSet.cjs";
import validateHarnessCacheImpact from "../contract/generated/schema-validators/validateCartularyHarnessCacheImpact.cjs";
import validateHarnessCapabilitySnapshot from "../contract/generated/schema-validators/validateCartularyHarnessCapabilitySnapshot.cjs";
import validateHarnessRetentionReport from "../contract/generated/schema-validators/validateCartularyHarnessRetentionReport.cjs";
import validateHarnessRuntimePlan from "../contract/generated/schema-validators/validateCartularyHarnessRuntimePlan.cjs";
import { assertSchema } from "../contract/schema-validation.mjs";

const repoRoot = path.resolve(import.meta.dirname, "../../..");

/** The installed harness runtime binary. */
export function harnessBinary(environment = process.env) {
  return environment.CARTULARY_HARNESS_RUNTIME_BIN || path.resolve(repoRoot, workspaceLayout.toolbin, "cartulary-harness");
}

function invoke(args, { root = repoRoot, environment = process.env } = {}) {
  const result = spawnSync(harnessBinary(environment), args, {
    cwd: root, env: environment, encoding: "utf8", maxBuffer: lifecyclePolicy.limits.plan + 1,
  });
  if (result.error) throw result.error;
  if (result.status !== 0) {
    throw Object.assign(new Error(result.stderr.trim() || `cartulary-harness ${args[0]} failed`), { exit_code: result.status ?? 2 });
  }
  return parseStrictJSON(result.stdout);
}

/**
 * The plan the Go planner prepares for graph arguments under environment, as
 * the runtime would execute it. Nothing is launched or published.
 */
export function planInvocation(args, options = {}) {
  const plan = invoke(["plan", ...args], options);
  assertSchema(validateHarnessRuntimePlan, plan);
  return plan;
}

/**
 * The cache-impact report the Go planner computes for graph arguments and
 * change-set arguments under environment: which cached units each change-set
 * would re-run. Nothing is launched or published.
 */
export function impactInvocation(args, options = {}) {
  const report = invoke(["cache-impact", ...args], options);
  assertSchema(validateHarnessCacheImpact, report);
  return report;
}

/**
 * The affected set the Go planner computes for graph arguments and change
 * arguments under environment: the units of the planned target a change
 * affects (TH-HARNESS-REQ-880). Nothing is launched or published.
 */
export function affectedInvocation(args, options = {}) {
  const report = invoke(["affected", ...args], options);
  assertSchema(validateHarnessAffectedSet, report);
  return report;
}

/**
 * The retention report for the registered results root: what the authored
 * retention policy removes, and with apply, what it removed.
 */
export function retentionInvocation({ apply = false, evidenceRoots = "" } = {}, options = {}) {
  const report = invoke(["retention", ...(apply ? ["--apply"] : []), ...(evidenceRoots ? ["--evidence-roots", evidenceRoots] : [])], options);
  assertSchema(validateHarnessRetentionReport, report);
  return report;
}

/** The host's capability snapshot, the scheduler capacities it maps to and the host profile. */
export function hostCapacity({ root, override, environment } = {}) {
  const capacity = invoke(["capacities", ...(override ? ["--override", override] : [])], { root, environment });
  assertSchema(validateHarnessCapabilitySnapshot, capacity.capability_snapshot);
  return capacity;
}

// The selection a public target's Make recipe passes to the runtime. Other
// recipe types run no work graph.
const graphSelections = { work_graph: (recipe) => recipe.selection, operation: () => "target" };

/**
 * The plan of public command target with only inputs supplied, as command-line
 * inputs, under the task surface; every other public input is cleared.
 */
export function planCommand({ root, surface, target, inputs = {}, plan = planInvocation }) {
  const recipe = surface.make_recipes[target];
  const selection = graphSelections[recipe?.type]?.(recipe);
  if (!selection) throw new Error(`${target} runs no work graph`);
  const publicInputs = new Set(surface.targets.flatMap((entry) => entry.input_contract?.inputs ?? []).map((input) => input.name));
  const environment = Object.fromEntries(Object.entries(process.env)
    .filter(([name]) => !publicInputs.has(name) && name !== "CARTULARY_MAKE_INPUT_SOURCES"));
  for (const [name, value] of Object.entries(inputs)) environment[name] = String(value);
  Object.assign(environment, inputSourcesEnvironment(Object.keys(inputs).map((name) => `${name}=cli`)));
  return plan(["--selection", selection, "--target", target], { root, environment });
}
