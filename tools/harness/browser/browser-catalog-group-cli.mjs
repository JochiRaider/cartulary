#!/usr/bin/env node
import { beginActivity } from "../runtime/local-activity.mjs";
import { workspaceLayout } from "../../workspace_layout.generated.mjs";

import { readFileSync } from "node:fs";
import path from "node:path";
import process from "node:process";
import { fileURLToPath } from "node:url";

import { secureMkdir, secureWriteFile } from "../contract/artifact-writer.mjs";
import { publicExitCodeForFailure } from "../contract/failure-taxonomy.mjs";
import { redactString, redactValue } from "../contract/harness-contract.mjs";
import { parseStrictJSON } from "../contract/strict-json.mjs";
import {
  adaptPlaywrightReport,
  playwrightTestList,
  playwrightGroupExitCode,
  playwrightGroupFailure,
  playwrightReportMaximumBytes,
} from "../execution/runners/playwright.mjs";
import { activePerformanceFixtureProfile, loadPerformanceFixtureSnapshotRegistry } from "../performance-fixture/index.mjs";
import { publishCommandFailure, reportCommandFailure } from "../runtime/command-failure.mjs";
import { runPrivateCapturedProcess } from "../runtime/private-child-process.mjs";
import { enforcePrivateProcessUmask } from "../runtime/private-process.mjs";
import { playwrightLeafTitle, playwrightSelection } from "../test-catalog/playwright-titles.mjs";
import { resolveBrowserBatchPartition } from "./browser-batch-manifest.mjs";
import { removePrivateFile, removePrivateTree, readReplacedLocalFile } from "../runtime/secure-local-files.mjs";
import { publishRowResult } from "../execution/runners/row-results.mjs";
import { browserCohort, playwrightBindingRows, playwrightBindings, playwrightFailureArguments } from "./browser-cohorts.mjs";
import { attachmentAssignments } from "./browser-session-evidence.mjs";
import { collectFrontendMeasurementObservations } from "./frontend-measurement-evidence.mjs";
import { readRendererAttachment } from "./renderer-attachment.mjs";
import { stageVisualSnapshotCandidate } from "./visual-snapshot-promotion.mjs";
import { removePlaywrightWorkingTraces } from "./playwright-output-cleanup.mjs";
import { cohortRetainsRawOutput } from "./browser-compatibility.mjs";
import { browserBindingEnvironment } from "./browser-binding.mjs";
import validateBrowserGroupResult from "../contract/generated/schema-validators/validateCartularyBrowserGroupResult.cjs";
import validateHarnessRowResult from "../contract/generated/schema-validators/validateCartularyHarnessRowResult.cjs";
import { assertSchema } from "../contract/schema-validation.mjs";

const scriptDir = path.dirname(fileURLToPath(import.meta.url));
const root = path.resolve(scriptDir, "../../..");

function usage() {
  return "usage: browser-catalog-group-cli.mjs --manifest <path> --stage <stage> --partition <partition> --group <group> (the group's Playwright bindings on standard input)";
}

function parseArgs(argv) {
  const options = { manifest: "", stage: "", partition: "", group: "" };
  for (let index = 0; index < argv.length; index += 1) {
    const arg = argv[index];
    if (arg === "--manifest") options.manifest = argv[++index] ?? "";
    else if (arg === "--stage") options.stage = argv[++index] ?? "";
    else if (arg === "--partition") options.partition = argv[++index] ?? "";
    else if (arg === "--group") options.group = argv[++index] ?? "";
    else throw new Error(usage());
  }
  if (!options.manifest || !options.stage || !options.partition || !options.group) throw new Error(usage());
  return options;
}

function runRoot() {
  const results = process.env.CARTULARY_TEST_RESULTS_DIR;
  const runID = process.env.CARTULARY_TEST_RUN_ID;
  if (!results || !runID) {
    throw new Error("CARTULARY_TEST_RESULTS_DIR and CARTULARY_TEST_RUN_ID are required");
  }
  return path.resolve(root, results, runID);
}

function groupArtifactRoot(target, groupName) {
  const safeName = groupName.replaceAll(/[^a-zA-Z0-9_.-]+/gu, "-");
  return path.join(runRoot(), target, "browser-groups", safeName);
}

function writeRowResults(rowResults, runner, startedAt, finishedAt, wallDurationMs) {
  const rowsRoot = path.join(runRoot(), "rows");
  secureMkdir(rowsRoot);
  for (const row of rowResults) {
    const payload = {
      schema_id: validateHarnessRowResult.schemaID,
      ...row,
      runner,
      started_at: startedAt,
      finished_at: finishedAt,
      wall_duration_ms: wallDurationMs,
    };
    assertSchema(validateHarnessRowResult, payload);
    publishRowResult(runRoot(), payload);
  }
}

function sessionArtifacts() {
  const stackPath = process.env.CARTULARY_WEB_E2E_STACK_JSON_FILE;
  const stackDigest = process.env.CARTULARY_WEB_E2E_STACK_SHA256;
  const diagnosticRef = process.env.CARTULARY_WEB_E2E_STARTUP_DIAGNOSTICS_REF;
  const diagnosticDigest =
    process.env.CARTULARY_WEB_E2E_STARTUP_DIAGNOSTICS_SHA256;
  if (!stackPath || !stackDigest || !diagnosticRef || !diagnosticDigest) {
    throw new Error("browser group requires validated v4 session artifact evidence");
  }
  return [
    {
      kind: "stack_v7",
      ref: path.relative(runRoot(), stackPath).replaceAll("\\", "/"),
      sha256: stackDigest,
    },
    {
      kind: "startup_diagnostics_v2",
      ref: diagnosticRef,
      sha256: diagnosticDigest,
    },
  ];
}

function validateCurrentSessionAttachment() {
  const stackPath = process.env.CARTULARY_WEB_E2E_STACK_JSON_FILE?.trim() ?? "";
  if (!stackPath) {
    throw new Error(
      "browser group requires CARTULARY_WEB_E2E_STACK_JSON_FILE",
    );
  }
  // The fixture broker proved the stack's processes for this lease; a
  // group confined to its key checks the broker's attestation (G116).
  const assignments = attachmentAssignments(stackPath, { processes: "attested" });
  if (
    !assignments ||
    typeof assignments !== "object" ||
    Array.isArray(assignments) ||
    Object.values(assignments).some((value) => typeof value !== "string")
  ) {
    throw new Error("browser v5 attachment validator returned invalid environment");
  }
  Object.assign(process.env, assignments);
}

function executionTarget(group) {
  const mode = process.env.CARTULARY_BROWSER_MAINTENANCE_MODE ?? "";
  if (mode === "") return group.target;
  if (mode !== "snapshot_update" || group.kind !== "visual") {
    throw new Error(`unsupported browser maintenance mode ${mode || "(empty)"} for ${group.kind}`);
  }
  if (process.env.CARTULARY_TEST_TARGET !== "browser-e2e-visual-update") {
    throw new Error("snapshot_update mode requires CARTULARY_TEST_TARGET=browser-e2e-visual-update");
  }
  return process.env.CARTULARY_TEST_TARGET;
}

function readPlaywrightReport(reportPath) {
  return parseStrictJSON(readReplacedLocalFile(reportPath, {
    maximum: playwrightReportMaximumBytes, privateFile: false,
  }).toString("utf8"));
}

const maximumBindingsBytes = 16 * 1024 * 1024;

// A browser group takes its rows from the plan (TH-HARNESS-REQ-807): the
// runtime hands the unit's Playwright bindings to it on standard input, and
// it reads no catalog file.
function readGroupRows() {
  let document;
  try {
    const input = readFileSync(0);
    if (input.length > maximumBindingsBytes) throw new Error("oversized");
    document = JSON.parse(input.toString("utf8"));
  } catch {
    throw new Error(usage());
  }
  if (document === null || typeof document !== "object" || Array.isArray(document) ||
      JSON.stringify(Object.keys(document)) !== JSON.stringify(["rows"])) {
    throw new Error(usage());
  }
  return playwrightBindingRows(document.rows);
}

// Playwright loads the cohort reporter by path, so the group declares it:
// a cohort's key holds the reporter's module closure (G116).
//cartulary:reads tools/harness/browser/playwright-cohort-reporter.mjs
function commandForGroup(rows, selection, group, artifactRoot) {
  const pnpm = process.env.PNPM || path.join(root, `${workspaceLayout.node_runtime}/bin/pnpm`);
  const selectionFile = path.join(artifactRoot, "playwright-test-list.txt");
  secureWriteFile(selectionFile, playwrightTestList(selection));
  const projectIDs = [...new Set(rows.map((row) => row.selector.project_id))].sort();
  if (projectIDs.length !== 1) {
    throw new Error(`browser group ${group.name} must select exactly one Playwright project`);
  }
  const args = [
    "--dir",
    "apps/web",
    "exec",
    "playwright",
    "test",
    "--config",
    group.config,
    `--reporter=json,${path.join(root, "tools/harness/browser/playwright-cohort-reporter.mjs")}`,
    "--project",
    projectIDs[0],
    "--output",
    path.join(artifactRoot, "playwright-output"),
    ...group.specs,
    "--test-list",
    selectionFile,
  ];
  args.push("--workers=1", ...playwrightFailureArguments(group));
  if (group.kind === "visual" && process.env.CARTULARY_PLAYWRIGHT_UPDATE_SNAPSHOTS === "1") {
    args.push("--update-snapshots=changed");
  }
  return { command: pnpm, args };
}

function visualSnapshotScratch(target) {
  if (target !== "browser-e2e-visual-update") return "";
  const scratch = path.join(runRoot(), target, "snapshot-scratch");
  stageVisualSnapshotCandidate(
    path.join(root, "apps/web/e2e/visual-goldens"),
    scratch,
  );
  return scratch;
}

async function main() {
  enforcePrivateProcessUmask();
  const options = parseArgs(process.argv.slice(2));
  const manifest = path.resolve(root, options.manifest);
  const { partition, invocationPolicy } = resolveBrowserBatchPartition(manifest, options.partition);
  if (partition.stageName !== options.stage) throw new Error("browser execution stage mismatch");
  // A group names its cohort in its command and takes its rows from its
  // bindings; both are validated against the partition.
  if (!/^cohort-[a-f0-9]{64}$/u.test(options.group)) throw new Error("invalid browser cohort identity");
  const rows = readGroupRows();
  const group = { ...browserCohort(partition, rows, invocationPolicy), name: options.group };
  validateCurrentSessionAttachment();
  const attachedSessionID =
    process.env.CARTULARY_BROWSER_SESSION_GROUP?.trim() ?? "";
  const declaredSessionContract =
    process.env.CARTULARY_BROWSER_SESSION_CONTRACT?.trim() ?? attachedSessionID;
  if (
    process.env.CARTULARY_WEB_E2E_ATTACHMENT_VALIDATED !== "1" ||
    !attachedSessionID ||
    declaredSessionContract !== group.browserSessionGroup ||
    process.env.CARTULARY_BROWSER_RUNTIME_PROFILE_ID !==
      group.runtimeProfileID ||
    process.env.CARTULARY_BROWSER_SERVICE_REQUIREMENT !==
      group.serviceRequirement
  ) {
    throw new Error(`browser group ${group.name} session attachment mismatch`);
  }
  const snapshotKey = process.env.CARTULARY_FIXTURE_SNAPSHOT_KEY?.trim() ?? "";
  if (
    group.fixtureProfileID &&
    (
      process.env.CARTULARY_FIXTURE_PROFILE_ID !== group.fixtureProfileID ||
      !/^[a-f0-9]{64}$/u.test(snapshotKey)
    )
  ) {
    throw new Error(`browser group ${group.name} snapshot identity is missing or inconsistent`);
  }
  const target = executionTarget(group);
  const artifactRoot = groupArtifactRoot(target, group.name);
  secureMkdir(artifactRoot);
  const reportPath = path.join(artifactRoot, "playwright-report.json");
  const stdoutPath = path.join(artifactRoot, "stdout.log");
  const stderrPath = path.join(artifactRoot, "stderr.log");
  const selection = playwrightSelection(rows);
  const invocation = commandForGroup(rows, selection, group, artifactRoot);
  const rendererLease = readRendererAttachment(process.env);
  let interruptedSignal;
  const cancellation = new AbortController();
  const onSignal = (signal) => {
    interruptedSignal ??= signal;
    cancellation.abort();
  };
  const onInterrupt = () => onSignal("SIGINT");
  const onTerminate = () => onSignal("SIGTERM");
  process.once("SIGINT", onInterrupt);
  process.once("SIGTERM", onTerminate);
  const startedAt = new Date().toISOString();
  const started = Date.now();
  let child;
  let primaryError;
  let cleanupError;
  try {
    child = await runPrivateCapturedProcess(invocation.command, invocation.args, {
      producer: "playwright", dependencies: JSON.parse(process.env.CARTULARY_HARNESS_RESOURCE_DEPENDENCIES),
      cwd: root,
      signal: cancellation.signal,
      env: {
        ...process.env,
        ...rendererLease.environment,
        PLAYWRIGHT_JSON_OUTPUT_FILE: reportPath,
        // The cohort reporter reads its cohort from here.
        CARTULARY_BROWSER_COHORT: group.name,
        CARTULARY_BROWSER_COHORT_ROWS: JSON.stringify(playwrightBindings(rows)),
        ...browserBindingEnvironment({ runtimeProfile: group.runtimeProfileID }),
        CARTULARY_VISUAL_SELECTED_CASES: group.kind === "visual" ? JSON.stringify(rows.flatMap((row) => row.selector.titles.map((title, index) => ({ row_id: row.row_id, scenario_id: row.selector.scenario_ids[index], file: row.selector.file, title: playwrightLeafTitle(title), project_id: row.selector.project_id })))) : "[]",
        CARTULARY_VISUAL_SNAPSHOT_ROOT: visualSnapshotScratch(target),
        CARTULARY_FRONTEND_ACCESSIBILITY_CONTRAST_DIR:
          group.kind === "a11y" ? path.join(artifactRoot, "contrast-checks") : "",
      },
      repoRoot: root,
      runRoot: runRoot(),
    });
    secureWriteFile(stdoutPath, redactString(child.stdout ?? ""));
    secureWriteFile(stderrPath, redactString(child.stderr ?? ""));
  } catch (error) {
    primaryError = error;
    throw error;
  } finally {
    try {
      if (child || primaryError?.processSettled) removePlaywrightWorkingTraces(path.join(artifactRoot, "playwright-output"));
    } catch (error) { cleanupError ??= error; }
    for (const release of [() => child?.cleanup()]) {
      try { release(); }
      catch (error) { cleanupError ??= error; }
    }
    if (cleanupError) process.stderr.write("private browser resources cleanup failed (cleanup_error)\n");
    process.removeListener("SIGINT", onInterrupt);
    process.removeListener("SIGTERM", onTerminate);
    if (cleanupError && !primaryError && !child) throw cleanupError;
  }
  if (interruptedSignal) child.signal ??= interruptedSignal;
  let report = null;
  const checkpointPath = path.join(artifactRoot, "playwright-checkpoint.json");
  const parsing = beginActivity({ repoRoot: root, environment: process.env, launch: child.launch, activity: "report_parse" });
  try {
    report = readPlaywrightReport(reportPath);
    secureWriteFile(reportPath, `${JSON.stringify(redactValue(report), null, 2)}\n`);
    // The checkpoint is the reporter's fallback for a report that does not
    // parse; once the report parses it only duplicates it (TH-HARNESS-REQ-873).
    removePrivateFile(checkpointPath);
  } catch {
    try { report = readPlaywrightReport(checkpointPath); }
    catch { report = null; }
  }
  let rowResults;
  try { rowResults = adaptPlaywrightReport(
    rows,
    report,
    child.status,
    child.signal,
    selection,
  ); parsing.finish(!report || rowResults.some((row) => row.failure_class === "artifact" || row.failure_class === "harness") ? "failed" : "passed"); }
  catch (error) { parsing.finish("failed"); throw error; }
  let measurementEvidenceError = null;
  // A fixture cohort measures the one predicate its binding names.
  const fixtureGroups = group.fixtureProfileID ? [{
    profile: activePerformanceFixtureProfile(loadPerformanceFixtureSnapshotRegistry(root), group.fixtureProfileID),
    predicate_ids: [process.env.CARTULARY_FIXTURE_PREDICATE_ID ?? ""],
  }] : [];
  if (fixtureGroups.length > 0) {
    try {
      for (const fixtureGroup of fixtureGroups) {
        collectFrontendMeasurementObservations({
          expectedPredicateIDs: fixtureGroup.predicate_ids,
          observationSchemaID: fixtureGroup.profile.artifact_policy.observation_schema_id,
          reportPaths: [reportPath],
          runRoot: runRoot(),
        });
      }
    } catch (error) {
      measurementEvidenceError = error instanceof Error ? error : new Error(String(error));
      secureWriteFile(
        stderrPath,
        `${readFileSync(stderrPath, "utf8")}${redactString(`frontend measurement evidence invalid: ${measurementEvidenceError.message}\n`)}`,
      );
    }
  }
  const primaryExitCode = measurementEvidenceError === null
    ? playwrightGroupExitCode(rowResults, child, report)
    : 11;
  const exitCode = primaryExitCode || (cleanupError ? 12 : 0);
  // A passing cohort keeps its normalized row and group results. Its raw report
  // and Playwright output stay only where a finalizer reads them after the
  // cohort or raw diagnostics are requested (TH-HARNESS-REQ-873).
  const rawRetained = cohortRetainsRawOutput({ exitCode, kind: group.kind });
  if (!rawRetained) {
    removePrivateFile(reportPath);
    removePrivateTree(path.join(artifactRoot, "playwright-output"));
  }
  const finishedAt = new Date().toISOString();
  const wallDurationMs = Date.now() - started;
  writeRowResults(rowResults, "playwright", startedAt, finishedAt, wallDurationMs);
  const result = {
    schema_id: validateBrowserGroupResult.schemaID,
    renderer_borrow: { unit_id: rendererLease.unit_id, borrow_id: rendererLease.borrow_id, allocation_id: rendererLease.allocation_id, generation: rendererLease.generation, attestation_ref: rendererLease.attestation_ref, trust_ref: rendererLease.trust_ref },
    target_id: target,
    stage_id: partition.stageName,
    group_id: group.name,
    // Report the concrete run-scoped lease identity, not the authored logical
    // session contract. Non-stateful groups may intentionally declare the same
    // logical contract while using independent stacks; target projections must
    // never collapse those distinct resources into one session.
    browser_session_id: attachedSessionID,
    runtime_profile_id: group.runtimeProfileID,
    service_requirement: group.serviceRequirement,
    // Every row of a partition shares its compatibility.
    fixture_capabilities: [partition.fixtureCapability],
    service_dependencies: [...partition.serviceDependencies].sort(),
    resource_profile_ids: [partition.resourceProfileID],
    ...(group.fixtureProfileID
      ? {
          fixture_profile_id: group.fixtureProfileID,
          snapshot_key: snapshotKey,
        }
      : {}),
    selected_rows: rows.map((row) => row.row_id).sort(),
    started_at: startedAt,
    finished_at: finishedAt,
    duration_ms: wallDurationMs,
    status: exitCode === 0 ? "pass" : "fail",
    exit_code: exitCode,
    row_results: rowResults,
    session_artifacts: sessionArtifacts(),
    artifacts: {
      playwright_report: rawRetained ? path.relative(runRoot(), reportPath).replaceAll("\\", "/") : null,
      stdout: path.relative(runRoot(), stdoutPath).replaceAll("\\", "/"),
      stderr: path.relative(runRoot(), stderrPath).replaceAll("\\", "/"),
    },
  };
  assertSchema(validateBrowserGroupResult, result);
  secureWriteFile(path.join(artifactRoot, "browser-group-result.json"), `${JSON.stringify(result, null, 2)}\n`);
  if (exitCode === 12 && cleanupError) process.stderr.write("failure_class=harness failure_reason=cleanup_error\n");
  if (exitCode !== 0) {
    const failure = measurementEvidenceError
      ? { failure_class: "artifact", failure_reason: "artifact_error" }
      : playwrightGroupFailure(rowResults, child, report) ?? { failure_class: "harness", failure_reason: "cleanup_error" };
    publishCommandFailure(root, failure);
    process.stderr.write(`failure_class=${failure.failure_class} failure_reason=${failure.failure_reason}\n`);
    process.stderr.write(
      `[FAIL] target=${group.target} group=${group.name} exit_code=${exitCode} failed_rows=${rowResults.filter((row) => row.terminal_state !== "passed").length}\n`,
    );
  }
  return exitCode;
}

try {
  process.exitCode = await main();
} catch (error) {
  process.stderr.write(`${error.message}\n`);
  if (error.message === usage()) process.exitCode = 2;
  else process.exitCode = publicExitCodeForFailure(reportCommandFailure(root, error, { failure_class: "artifact", failure_reason: "artifact_error" }));
}
