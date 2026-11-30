import {
  repoRoot,
  validateResultRoot,
  validateRunId,
} from "./harness-contract.mjs";
import validateTestRunSummary from "./generated/schema-validators/validateCartularyTestRunSummary.cjs";
import validateTestStepSummary from "./generated/schema-validators/validateCartularyTestStepSummary.cjs";
import validateTestTargetSummary from "./generated/schema-validators/validateCartularyTestTargetSummary.cjs";

export const stepSummarySchemaID = validateTestStepSummary.schemaID;
export const targetTimingSchemaID = "cartulary.test_target_timing.v1";
export const targetSummarySchemaID = validateTestTargetSummary.schemaID;
export const runSummarySchemaID = validateTestRunSummary.schemaID;
export const sharedExecutionGroupSchemaID = "cartulary.test_shared_execution_group.v1";

export const testCoverageBuckets = [
  "authoritative",
  "support",
  "raw",
  "tooling_support",
  "unowned_regression",
  "unmapped",
];
export const testCoverageBucketSet = new Set(testCoverageBuckets);

export const timingBucketOrder = [
  "setup",
  "service_wait",
  "migration",
  "server_startup",
  "frontend_startup",
  "test_command",
  "teardown",
  "report_collation",
];
export const timingBucketSet = new Set(timingBucketOrder);

export const validStepCountingModes = new Set(["counted", "none"]);

export function resolveResultsRoot(env = process.env) {
  return validateResultRoot(env.CARTULARY_TEST_RESULTS_DIR, { root: repoRoot });
}

export function resolveRunId(env = process.env) {
  if (Object.hasOwn(env, "CARTULARY_TEST_RUN_ID")) {
    return validateRunId(env.CARTULARY_TEST_RUN_ID);
  }
  return "adhoc";
}

function createTestOutputContext(env = process.env) {
  return {
    repoRoot,
    resultsRoot: resolveResultsRoot(env),
    runId: resolveRunId(env),
    env,
  };
}
