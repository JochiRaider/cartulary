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
import { groupRowsByPerformanceFixture } from "../performance-fixture/index.mjs";
import { publishCommandFailure, reportCommandFailure } from "../runtime/command-failure.mjs";
import { runPrivateCapturedProcess } from "../runtime/private-child-process.mjs";
import { enforcePrivateProcessUmask } from "../runtime/private-process.mjs";
import { loadTestCatalog, playwrightLeafTitle, playwrightSelection } from "../test-catalog/index.mjs";
import { resolveBrowserBatchPartition } from "./browser-batch-manifest.mjs";
import { removePrivateFile, removePrivateTree, readReplacedLocalFile } from "../runtime/secure-local-files.mjs";
import { publishRowResult } from "../execution/runners/row-results.mjs";
import { browserCohort, playwrightFailureArguments } from "./browser-cohorts.mjs";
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
  return "usage: browser-catalog-group-cli.mjs --manifest <path> --stage <stage> --partition <partition> --group <group> --rows <row-id,...>";
}

function parseArgs(argv) {
  const options = { manifest: "", stage: "", partition: "", group: "", rows: [] };
  for (let index = 0; index < argv.length; index += 1) {
    const arg = argv[index];
    if (arg === "--manifest") options.manifest = argv[++index] ?? "";
    else if (arg === "--stage") options.stage = argv[++index] ?? "";
    else if (arg === "--partition") options.partition = argv[++index] ?? "";
    else if (arg === "--group") options.group = argv[++index] ?? "";
    else if (arg === "--rows") options.rows = (argv[++index] ?? "").split(",").filter(Boolean);
    else throw new Error(usage());
  }
  if (!options.manifest || !options.stage || !options.partition || !options.group || !options.rows.length) throw new Error(usage());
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
  const assignments = attachmentAssignments(stackPath);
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

function groupRows(catalog, group) {
  const selectedRowIDs = group.selectedRowIDs;
  const rows = selectedRowIDs.map((rowID) => {
    const row = catalog.rowByID.get(rowID);
    if (!row || row.runner !== "playwright") {
      throw new Error(`browser group ${group.name} references non-Playwright catalog row ${rowID}`);
    }
    if (row.runtime_profile_id !== group.runtimeProfileID) {
      throw new Error(`browser group ${group.name} mixes runtime profile ${row.runtime_profile_id}`);
    }
    if ((row.fixture_profile_id ?? "") !== group.fixtureProfileID) {
      throw new Error(
        `browser group ${group.name} fixture profile diverges for ${rowID}`,
      );
    }
    if (!group.specs.includes(row.selector.file)) {
      throw new Error(`browser group ${group.name} omits selector file for ${rowID}`);
    }
    return row;
  });
  const selected = [...selectedRowIDs].sort();
  const resolved = rows.map((row) => row.row_id).sort();
  if (JSON.stringify(selected) !== JSON.stringify(resolved)) {
    throw new Error(`browser group ${group.name} catalog selection is ambiguous`);
  }
  return rows;
}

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
  const catalog = loadTestCatalog(root);
  // A group names its rows and its cohort in its own command; the cohort is
  // validated against the partition, never read from the published plan.
  if (!/^cohort-[a-f0-9]{64}$/u.test(options.group)) throw new Error("invalid browser cohort identity");
  const group = { ...browserCohort(partition, options.rows.map((id) => catalog.rowByID.get(id)), invocationPolicy), name: options.group };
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
  const rows = groupRows(catalog, group);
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
        CARTULARY_BROWSER_COHORT_ROWS: group.selectedRowIDs.join(","),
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
  const fixtureGroups = groupRowsByPerformanceFixture(root, rows);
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
    fixture_capabilities: [...new Set(rows.map((row) => row.fixture_capability))].sort(),
    service_dependencies: [...new Set(rows.flatMap((row) => row.service_dependencies))].sort(),
    resource_profile_ids: [...new Set(rows.map((row) => row.resource_profile_id))].sort(),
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
