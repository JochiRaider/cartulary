#!/usr/bin/env node

import { readFileSync } from "node:fs";
import path from "node:path";
import { fileURLToPath } from "node:url";

import { primaryPublicFailure, publicExitCodeForFailure, publicExitCodeForFailures } from "../../contract/failure-taxonomy.mjs";
import { redactString } from "../../contract/harness-contract.mjs";
import { createLaunchContext } from "../../runtime/launch-context.mjs";
import { beginActivity } from "../../runtime/local-activity.mjs";
import { createCommandFailureContext, reportCommandFailure } from "../../runtime/command-failure.mjs";
import { runPrivateCapturedProcess } from "../../runtime/private-child-process.mjs";
import { adaptShellInvocation, buildShellInvocations } from "./shell.mjs";
import { publishRowResult } from "./row-results.mjs";
import { adaptVitestInvocationFile, buildVitestInvocations, vitestInvocationFailure } from "./vitest.mjs";
import validateHarnessRowResult from "../../contract/generated/schema-validators/validateCartularyHarnessRowResult.cjs";

const root = path.resolve(path.dirname(fileURLToPath(import.meta.url)), "../../../..");

function usage() {
  return "usage: row-runner-cli.mjs < <the unit's row bindings>";
}

// The runner takes its rows from the plan (TH-HARNESS-REQ-872). The harness
// runtime hands it its unit's row bindings on standard input, as the plan
// states them: each names its row and what the row selects. The runner reads
// neither the plan nor the test catalog; planning resolved every selector.
// Beside the rows, the runtime may name the closure each Vitest file is held
// to (G115): the registered roots, a table of paths, and each file's paths
// by position in it.
const maximumBindingsBytes = 16 * 1024 * 1024;
const bindingMembers = { vitest: ["file", "project_id", "row_id", "runner", "selectors"], shell: ["row_id", "runner", "selectors"] };

function text(value) {
  return typeof value === "string" && value !== "";
}

function readReads(reads, rows) {
  if (reads === undefined) return undefined;
  const files = new Set(rows.map((row) => row.file));
  if (reads === null || typeof reads !== "object" || JSON.stringify(Object.keys(reads).sort()) !== JSON.stringify(["files", "paths", "roots"]) ||
    !Array.isArray(reads.roots) || !reads.roots.every(text) || !Array.isArray(reads.paths) || !reads.paths.every(text) ||
    reads.files === null || typeof reads.files !== "object" || Array.isArray(reads.files) || rows[0].runner !== "vitest" ||
    !Object.entries(reads.files).every(([file, positions]) => files.has(file) && Array.isArray(positions) &&
      positions.every((position) => Number.isInteger(position) && position >= 0 && position < reads.paths.length))) {
    throw new Error(usage());
  }
  return reads;
}

function readBindings(argv) {
  if (argv.length !== 0) throw new Error(usage());
  let rows, reads;
  try {
    const input = readFileSync(0);
    if (input.length > maximumBindingsBytes) throw new Error("oversized");
    const document = JSON.parse(input.toString("utf8"));
    if (document === null || typeof document !== "object" || Array.isArray(document) ||
      !Object.keys(document).every((key) => key === "rows" || key === "reads")) throw new Error("malformed");
    ({ rows, reads } = document);
  } catch {
    throw new Error(usage());
  }
  if (!Array.isArray(rows) || !rows.length) throw new Error(usage());
  const members = bindingMembers[rows[0]?.runner];
  for (const row of rows) {
    if (!members || row === null || typeof row !== "object" || row.runner !== rows[0].runner ||
      JSON.stringify(Object.keys(row).sort()) !== JSON.stringify(members) || !text(row.row_id) ||
      !Array.isArray(row.selectors) || !row.selectors.length || !row.selectors.every(text) ||
      row.runner === "vitest" && !(text(row.project_id) && text(row.file))) {
      throw new Error(usage());
    }
  }
  if (new Set(rows.map((row) => row.row_id)).size !== rows.length) throw new Error(usage());
  return { rows: rows.sort((a, b) => a.row_id < b.row_id ? -1 : a.row_id > b.row_id ? 1 : 0), reads: readReads(reads, rows) };
}

function runRoot() {
  const resultsDir = process.env.CARTULARY_TEST_RESULTS_DIR;
  const runID = process.env.CARTULARY_TEST_RUN_ID;
  if (!resultsDir || !runID) {
    throw new Error("row runner requires CARTULARY_TEST_RESULTS_DIR and CARTULARY_TEST_RUN_ID");
  }
  return path.resolve(root, resultsDir, runID);
}

async function execute(invocation, producer) {
  const launch = createLaunchContext({ repoRoot: root, environment: process.env,
    unitID: process.env.CARTULARY_WORK_UNIT_ID || `row:${invocation.rows[0].row_id}`,
    rowIDs: invocation.rows.map((row) => row.row_id), producer });
  const context = launch.identity.command_id ? createCommandFailureContext({ repoRoot: root, environment: process.env, launch }) : null;
  let result;
  try {
    result = await runPrivateCapturedProcess(invocation.command, invocation.args, {
      launch, dependencies: JSON.parse(process.env.CARTULARY_HARNESS_RESOURCE_DEPENDENCIES),
      cwd: root,
      env: { ...process.env, ...invocation.environment, ...context?.environment },
      repoRoot: root,
      runRoot: runRoot(),
      tailBytes: 1024 * 1024,
    });
  } catch (error) {
    launch.settle("spawn_failed");
    try { context?.close(); }
    catch { process.stderr.write("row command context cleanup failed (cleanup_error)\n"); }
    throw error;
  }
  const commandFailure = context?.read() ?? null;
  launch.settle(result.signal ? "cancelled" : result.status === 0 && !commandFailure ? "passed" : "failed");
  return { ...result, commandFailure, cleanup() {
    let failure;
    for (const release of [() => result.cleanup(), () => context?.close()]) {
      try { release(); }
      catch (error) { failure ??= error; }
    }
    if (failure) throw failure;
  } };
}

// The rows are of one runner, Vitest or shell. Go rows run under the harness
// runtime's Go row runner and Playwright rows under a browser group.
function invocationsForRows(rows, reads) {
  if (rows[0].runner === "vitest") {
    return {
      invocations: buildVitestInvocations(root, rows, runRoot(), reads),
      adapt: adaptVitestInvocationFile,
    };
  }
  if (rows.length !== 1) throw new Error("shell units execute exactly one row");
  return {
    invocations: buildShellInvocations(rows),
    adapt: adaptShellInvocation,
  };
}

function canonicalFailure(result) {
  if (result.failure_class && result.failure_reason) {
    return {
      failure_class: result.failure_class,
      failure_reason: result.failure_reason,
      exit_code: publicExitCodeForFailure(result),
    };
  }
  switch (result.terminal_state) {
    case "failed":
      return {
        failure_class: "product",
        failure_reason: "test_assertion_failure",
        exit_code: 10,
      };
    case "infrastructure_failed":
      return {
        failure_class: "infra",
        failure_reason: "preflight_error",
        exit_code: 3,
      };
    case "cancelled":
      return {
        failure_class: "interrupted",
        failure_reason: "cancelled_or_interrupted",
        exit_code: 130,
      };
    default:
      return {
        failure_class: "harness",
        failure_reason: "test_accounting_unmapped",
        exit_code: 11,
      };
  }
}

async function main() {
  const { rows, reads } = readBindings(process.argv.slice(2));
  const { invocations, adapt } = invocationsForRows(rows, reads);
  const startedAt = new Date().toISOString();
  const started = Date.now();
  const results = [], invocationFailures = [];
  let cleanupFailed = false;
  for (const invocation of invocations) {
    const execution = await execute(invocation, rows[0].runner);
    try {
      let failureOutput = "";
      const parsing = beginActivity({ repoRoot: root, environment: process.env, launch: execution.launch, activity: "report_parse" });
      try {
        const adapted = await adapt(invocation, execution, (output) => { failureOutput = output; });
        parsing.finish(adapted.some((row) => row.failure_class === "artifact" || row.failure_class === "harness") ? "failed" : "passed");
        results.push(...adapted);
        if (rows[0].runner === "vitest") {
          const failure = vitestInvocationFailure(execution, adapted);
          if (failure) invocationFailures.push(failure);
        }
      } catch (error) { parsing.finish(error.name === "AbortError" ? "cancelled" : "failed"); throw error; }
      if (execution.status !== 0) {
        if (execution.stdout) process.stderr.write(redactString(execution.stdout));
        if (execution.stderr) process.stderr.write(redactString(execution.stderr));
        if (failureOutput) process.stderr.write(redactString(failureOutput));
      }
    } finally {
      try { execution.cleanup(); }
      catch {
        cleanupFailed = true;
        process.stderr.write("row capture cleanup failed (cleanup_error)\n");
      }
    }
  }
  for (const result of results) {
    publishRowResult(runRoot(), {
      schema_id: validateHarnessRowResult.schemaID,
      ...result,
      runner: rows[0].runner,
      started_at: startedAt,
      finished_at: new Date().toISOString(),
      wall_duration_ms: Date.now() - started,
    }, { preserveEquivalent: rows[0].runner === "vitest" });
    if (result.terminal_state !== "passed") {
      const failure = canonicalFailure(result);
      process.stderr.write(
        `[FAIL] row=${result.row_id} runner=${rows[0].runner} failure_class=${failure.failure_class} failure_reason=${failure.failure_reason} row_reason=${result.failure_reason ?? "unknown"}\n`,
      );
    }
  }
  if (invocationFailures.length) {
    const failure = primaryPublicFailure(invocationFailures);
    reportCommandFailure(root, new Error("Vitest invocation did not complete successfully"), failure);
    process.stderr.write(`[FAIL] runner=vitest failure_class=${failure.failure_class} failure_reason=${failure.failure_reason}\n`);
  }
  const failures = [...results.filter((result) => result.terminal_state !== "passed").map(canonicalFailure), ...invocationFailures];
  if (!failures.length) {
    if (cleanupFailed) process.stderr.write("failure_class=harness failure_reason=cleanup_error\n");
    return cleanupFailed ? 12 : 0;
  }
  return publicExitCodeForFailures(failures);
}

try {
  process.exitCode = await main();
} catch (error) {
  process.stderr.write(`${error.message}\n`);
  if (error.message === usage()) process.exitCode = 2;
  else process.exitCode = publicExitCodeForFailure(reportCommandFailure(root, error, { failure_class: "artifact", failure_reason: "artifact_error" }));
}
