#!/usr/bin/env node

import { createHash } from "node:crypto";
import { existsSync, readdirSync, readFileSync, statSync } from "node:fs";
import path from "node:path";
import { fileURLToPath } from "node:url";

import { readRetainedArtifactBytes } from "../contract/artifact-reader.mjs";
import { failureHeadlineForSummary } from "../contract/failure-taxonomy.mjs";
import { validateSchemaSync } from "../contract/schema-registry.mjs";
import { parseStrictJSON } from "../contract/strict-json.mjs";
import { readCanonicalUnitEvents } from "../evidence-accounting/index.mjs";
import { resolveExactRunDir, printObservabilityPerformance } from "../observability/observability.mjs";
import { resolveRetainedLogArtifacts } from "./retained-artifact-resolver.mjs";
import { criticalPathExplanation, formatCriticalPath } from "../observability/critical-path.mjs";
import { fixtureExplanation } from "../observability/fixture-explanation.mjs";
import { auditEstimates, formatEstimateAudit, readEstimateOwner, readObservedEstimates } from "../observability/estimate-audit.mjs";
import { cacheExplanation, formatCacheExplanation } from "../observability/cache-explanation.mjs";
import { executionComparison, formatExecutionComparison } from "../observability/execution-comparison.mjs";
import { buildSourceSnapshot, loadTestCatalog } from "../test-catalog/index.mjs";
import { buildFixtureReport, fixtureSummaryLine, fixtureSummaryLines } from "./fixture-reporting.mjs";
import { readImmutableLocalFile } from "../runtime/secure-local-files.mjs";
import validateFrontendMeasurementAggregate from "../contract/generated/schema-validators/validateCartularyFrontendMeasurementAggregate.cjs";
import validateFrontendMeasurementObservation from "../contract/generated/schema-validators/validateCartularyFrontendMeasurementObservation.cjs";
import validateFrontendMeasurementSummary from "../contract/generated/schema-validators/validateCartularyFrontendMeasurementSummary.cjs";
import validateHarnessCleanupResults from "../contract/generated/schema-validators/validateCartularyHarnessCleanupResults.cjs";
import validateHarnessRunSummary from "../contract/generated/schema-validators/validateCartularyHarnessRunSummary.cjs";
import validateHarnessTargetSummary from "../contract/generated/schema-validators/validateCartularyHarnessTargetSummary.cjs";
import validateHarnessUnitResult from "../contract/generated/schema-validators/validateCartularyHarnessUnitResult.cjs";
import validatePerformanceFixtureSnapshot from "../contract/generated/schema-validators/validateCartularyPerformanceFixtureSnapshot.cjs";
import validatePerformanceFixtureSnapshotLease from "../contract/generated/schema-validators/validateCartularyPerformanceFixtureSnapshotLease.cjs";
import validateTestRunSummary from "../contract/generated/schema-validators/validateCartularyTestRunSummary.cjs";
import validateToolRunSummary from "../contract/generated/schema-validators/validateCartularyToolRunSummary.cjs";
import validateHarnessExecutionComparison from "../contract/generated/schema-validators/validateCartularyHarnessExecutionComparison.cjs";
import { assertSchema } from "../contract/schema-validation.mjs";

const scriptDir = path.dirname(fileURLToPath(import.meta.url));
const repoRoot = path.resolve(scriptDir, "../../..");
const validDetails = new Set(["summary", "children", "logs", "progress", "accounting", "performance", "resources", "measurement", "fixtures", "critical-path", "estimates", "cache", "execution"]);
const coverageBuckets = [
  "authoritative",
  "support",
  "raw",
  "tooling_support",
  "unowned_regression",
  "unmapped",
];
const toolRunSummarySchemaID = validateToolRunSummary.schemaID;

function usage() {
  process.stderr.write(
    "usage: print-explain-run.mjs --results-dir <root|run-dir> [--run-id <id>] [--target <target>] [--detail summary|children|logs|progress|accounting|performance|resources|measurement|fixtures|critical-path|estimates|cache|execution] [--json] [--compare-results-dir <exact-run-dir> --comparison equivalent|instrumentation]\n",
  );
  process.exit(2);
}

function parseArgs(argv) {
  const options = {
    resultsDir: "",
    runId: "",
    target: "",
    detail: "summary",
    fixtureThresholdMS: 30000, fixtureTop: 5,
  };
  for (let index = 0; index < argv.length; index += 1) {
    const arg = argv[index];
    if (["--view", "--unit-id", "--offset", "--limit"].includes(arg)) {
      options[{ "--view": "view", "--unit-id": "unitID", "--offset": "offset", "--limit": "limit" }[arg]] = argv[++index] ?? "";
      continue;
    }
    if (["--fixture-threshold-ms", "--fixture-top"].includes(arg)) {
      const raw = argv[++index] ?? "";
      if (!/^[1-9][0-9]{0,8}$/u.test(raw)) throw Object.assign(new Error("invalid fixture filter"), { exit_code: 2 });
      options[arg === "--fixture-top" ? "fixtureTop" : "fixtureThresholdMS"] = Number(raw);
      continue;
    }
    if (arg === "--compare-results-dir") { options.comparisonDir = argv[++index] ?? ""; continue; }
    if (arg === "--comparison") { options.comparison = argv[++index] ?? ""; continue; }
    if (arg === "--json") { options.json = true; continue; }
    if (arg === "--results-dir") {
      options.resultsDir = argv[index + 1] ?? "";
      index += 1;
      continue;
    }
    if (arg === "--run-id") {
      options.runId = argv[index + 1] ?? "";
      index += 1;
      continue;
    }
    if (arg === "--target") {
      options.target = argv[index + 1] ?? "";
      index += 1;
      continue;
    }
    if (arg === "--detail") {
      options.detail = argv[index + 1] ?? "";
      index += 1;
      continue;
    }
    usage();
  }
  if (!options.resultsDir || !validDetails.has(options.detail)) {
    usage();
  }
  if ((options.detail === "logs" || options.detail === "progress") && !options.target) {
    throw new Error(`DETAIL=${options.detail} requires TARGET=<target>`);
  }
  if (options.comparison && !["equivalent", "instrumentation"].includes(options.comparison)) usage();
  if (options.detail === "cache" || options.detail === "execution") {
    // DETAIL=cache compares the run's plan with an earlier run's, and
    // DETAIL=execution how the two runs executed.
    if (!options.comparisonDir) throw new Error(`DETAIL=${options.detail} requires COMPARE_RESULTS_DIR=<exact-run-dir>`);
    if (options.comparison) usage();
  } else if ((options.comparisonDir || options.comparison) && (!["performance", "resources"].includes(options.detail) || !options.comparisonDir)) usage();
  if (options.detail !== "critical-path" && ["view", "unitID", "offset", "limit"].some((key) => Object.hasOwn(options, key))) usage();
  if (options.detail === "critical-path" && argv.some((arg) => ["--fixture-top", "--fixture-threshold-ms"].includes(arg))) usage();
  return options;
}

function resolvePath(value) {
  return path.isAbsolute(value) ? value : path.join(repoRoot, value);
}

function relToRepo(value) {
  const relative = path.relative(repoRoot, value).replaceAll("\\", "/");
  if (!relative.startsWith("../") && relative !== "..") {
    return relative;
  }
  return value.replaceAll("\\", "/");
}

function readJSON(file) {
  return JSON.parse(readFileSync(file, "utf8"));
}

function toolSummaryTargets(runDir) {
  if (!existsSync(runDir)) {
    return [];
  }
  return readdirSync(runDir, { withFileTypes: true })
    .filter((entry) => entry.isDirectory())
    .map((entry) => entry.name)
    .filter((target) => existsSync(path.join(runDir, target, "tool-run-summary.json")))
    .sort((left, right) => left.localeCompare(right));
}

function hasRunArtifacts(dir) {
  if (existsSync(path.join(dir, "run-summary.json")) || existsSync(path.join(dir, "cleanup-results.json"))) {
    return true;
  }
  return toolSummaryTargets(dir).length > 0;
}

function newestRunDir(resultsRoot) {
  const candidates = readdirSync(resultsRoot, { withFileTypes: true })
    .filter((entry) => entry.isDirectory())
    .map((entry) => path.join(resultsRoot, entry.name))
    .filter((dir) => hasRunArtifacts(dir))
    .sort((left, right) => statSync(right).mtimeMs - statSync(left).mtimeMs);
  return candidates[0] ?? "";
}

function defaultToolTarget(runDir) {
  const targets = toolSummaryTargets(runDir);
  if (targets.includes("agent-finalize")) {
    return "agent-finalize";
  }
  return targets.length === 1 ? targets[0] : "";
}

function resolveRunContext(options) {
  const resultsDir = resolvePath(options.resultsDir);
  if (options.runId) {
    if (!/^[A-Za-z0-9][A-Za-z0-9_.-]*$/u.test(options.runId)) {
      throw Object.assign(new Error("invalid RUN_ID"), { exit_code: 2 });
    }
    return { runDir: path.basename(resultsDir) === options.runId ? resultsDir : path.join(resultsDir, options.runId), targetFromPath: "" };
  }
  if (existsSync(path.join(resultsDir, "run-summary.json")) || existsSync(path.join(resultsDir, "cleanup-results.json"))) {
    return { runDir: resultsDir, targetFromPath: "" };
  }
  if (existsSync(path.join(resultsDir, "tool-run-summary.json"))) {
    const toolSummary = readJSON(path.join(resultsDir, "tool-run-summary.json"));
    return { runDir: path.dirname(resultsDir), targetFromPath: toolSummary.target ?? path.basename(resultsDir) };
  }
  if (options.target && existsSync(path.join(resultsDir, options.target, "target-summary.json"))) {
    return { runDir: resultsDir, targetFromPath: "" };
  }
  if (options.target && existsSync(path.join(resultsDir, options.target, "tool-run-summary.json"))) {
    return { runDir: resultsDir, targetFromPath: options.target };
  }
  if (toolSummaryTargets(resultsDir).length > 0) {
    return { runDir: resultsDir, targetFromPath: "" };
  }
  const newest = newestRunDir(resultsDir);
  if (newest) {
    return { runDir: newest, targetFromPath: "" };
  }
  throw new Error(`no run-summary.json or target/tool-run-summary.json found under ${resultsDir}; pass RUN_ID for a results root`);
}

function formatDuration(ms) {
  if (!Number.isFinite(ms) || ms <= 0) {
    return "0ms";
  }
  if (ms < 1000) {
    return `${Math.round(ms)}ms`;
  }
  return `${(ms / 1000).toFixed(2)}s`;
}

function counts(summary) {
  return summary?.counts ?? {};
}

function coverageCounts(summary) {
  const c = counts(summary);
  return `authoritative=${c.authoritative ?? 0} support=${c.support ?? 0} raw=${c.raw ?? 0} tooling_support=${c.tooling_support ?? 0} unowned_regression=${c.unowned_regression ?? 0} unmapped=${c.unmapped ?? 0}`;
}

function duration(summary) {
  return formatDuration(
    summary?.critical_path_wall_duration_ms ?? summary?.wall_duration_ms ?? summary?.logical_duration_ms ?? 0,
  );
}

function slowestTarget(summary) {
  const slowest = summary?.slowest_target;
  if (!slowest) {
    return "none";
  }
  return `${slowest.target}(${formatDuration(slowest.critical_path_wall_duration_ms)})`;
}

function slowestChild(targetSummary) {
  const children = targetSummary?.children?.present ?? [];
  let slowest = null;
  for (const child of children) {
    const totals = child.totals ?? child;
    const value =
      totals.critical_path_wall_duration_ms ?? totals.wall_duration_ms ?? totals.logical_duration_ms ?? 0;
    if (!slowest || value > slowest.duration_ms || (value === slowest.duration_ms && child.target < slowest.target)) {
      slowest = { target: child.target, duration_ms: value };
    }
  }
  return slowest ? `${slowest.target}(${formatDuration(slowest.duration_ms)})` : "none";
}

function failureClassField(summary) {
  return summary?.failure_class ? ` failure_class=${summary.failure_class}` : "";
}

function writeFailureHeadline(label, summary) {
  const headline = failureHeadlineForSummary(summary);
  if (headline) {
    process.stdout.write(`[FAILURE] ${label} ${headline}\n`);
  }
}

function loadRunSummary(runDir) {
  const file = path.join(runDir, "run-summary.json");
  if (!existsSync(file)) return null;
  const summary = readJSON(file);
  if (![validateHarnessRunSummary.schemaID, validateTestRunSummary.schemaID].includes(summary.schema_id)) {
    const error = new Error(`unsupported run summary schema ${summary.schema_id ?? "missing"}`);
    error.exit_code = 11;
    throw error;
  }
  validateSchemaSync(summary.schema_id, summary);
  return summary;
}

function loadRunManifest(runDir) {
  const file = path.join(runDir, "run-manifest.json");
  return existsSync(file) ? readJSON(file) : null;
}

function writeRunIdentity(runDir) {
  const manifest = loadRunManifest(runDir);
  if (!manifest) {
    process.stdout.write(`[RUN-IDENTITY] missing artifacts=${relToRepo(runDir)}\n`);
    return;
  }
  process.stdout.write(
    `[RUN-IDENTITY] run_id=${manifest.run_id} command=${manifest.command_id} source_commit=${manifest.source_commit} source_state=${manifest.source_state} source_digest=${manifest.source_digest} toolchain_digest=${manifest.toolchain_digest} system_digest=${manifest.system_digest} graph_digest=${manifest.graph_digest} started_at=${manifest.started_at}\n`,
  );
}

function retainedRunInvestigation(runDir) {
  const manifest = loadRunManifest(runDir);
  const registryFile = path.join(repoRoot, "tools/retained_run_relationships.json");
  if (!manifest || !existsSync(registryFile)) return null;
  const registry = readJSON(registryFile);
  return (registry.investigations ?? []).find((investigation) =>
    investigation.runs.some((run) => run.run_id === manifest.run_id),
  ) ?? null;
}

async function measurementInterval(runDir) {
  const eventsFile = path.join(runDir, "unit-events.ndjson");
  if (!existsSync(eventsFile)) return null;
  const unitID = "browser_group:measurement:measurement-measurement-timeline-grid";
  let start = null;
  let end = null;
  for await (const event of readCanonicalUnitEvents(eventsFile)) {
    if (event.unit_id !== unitID) continue;
    if (event.event === "started") start = event;
    if (
      start !== null &&
      ["completed", "failed", "cancelled"].includes(event.event)
    ) {
      end = event;
    }
  }
  if (!start) return null;
  if (!end) return null;
  return {
    durationMs: end.monotonic_ms - start.monotonic_ms,
    endMs: end.monotonic_ms,
    startMs: start.monotonic_ms,
  };
}

async function writeRetainedRunRelationship(runDir) {
  const investigation = retainedRunInvestigation(runDir);
  if (!investigation) return;
  process.stdout.write(
    `[RETAINED-INVESTIGATION] id=${investigation.investigation_id} historical_row_id=${investigation.historical_row_id}\n`,
  );
  for (const run of investigation.runs) {
    const candidateDir = path.join(path.dirname(runDir), run.run_id);
    const interval = await measurementInterval(candidateDir);
    const intervalFields = interval
      ? ` interval_start_ms=${interval.startMs} interval_end_ms=${interval.endMs} interval_duration=${formatDuration(interval.durationMs)}`
      : " interval=unavailable";
    process.stdout.write(
      `[RETAINED-RUN] run_id=${run.run_id} role=${run.role} outcome=${run.outcome} ordinary_overlap_count=${run.ordinary_overlap_count}${intervalFields} interpretation=${JSON.stringify(run.interpretation)}\n`,
    );
  }
}

function loadTargetSummary(runDir, target) {
  if (!target) {
    return null;
  }
  const canonical = path.join(runDir, "target-summaries", `${target}.json`);
  const file = existsSync(canonical) ? canonical : path.join(runDir, target, "target-summary.json");
  if (!existsSync(file)) return null;
  const summary = readJSON(file);
  if (file === canonical) {
    if (summary.schema_id !== validateHarnessTargetSummary.schemaID) {
      const error = new Error(`unsupported target summary schema ${summary.schema_id ?? "missing"}`);
      error.exit_code = 11;
      throw error;
    }
    validateSchemaSync(summary.schema_id, summary);
    if (summary.target !== target) throw new Error(`target summary identity mismatch: ${target}`);
  }
  return summary;
}

function loadSchedulerSummary(runDir, target) {
  if (!target) {
    return null;
  }
  const file = path.join(runDir, target, "scheduler-summary.json");
  return existsSync(file) ? readJSON(file) : null;
}

function loadToolSummary(runDir, target) {
  if (!target) {
    return null;
  }
  const file = path.join(runDir, target, "tool-run-summary.json");
  return existsSync(file) ? readJSON(file) : null;
}

function artifactByRole(summary, role) {
  return (summary?.summary_artifacts ?? []).find((artifact) => artifact.role === role) ?? null;
}

function structuredArtifactPath(runDir, artifact) {
  if (!artifact?.path) {
    return "";
  }
  return path.join(runDir, artifact.path);
}

function loadFinalizeSummary(runDir, toolSummary) {
  const configured = artifactByRole(toolSummary, "finalize_summary");
  const file = configured ? structuredArtifactPath(runDir, configured) : path.join(runDir, "agent-finalize", "finalize-summary.json");
  return existsSync(file) ? { file, summary: readJSON(file) } : { file, summary: null };
}

function writeBrowserStartupDiagnostics(runDir, toolSummary) {
  const configured = artifactByRole(toolSummary, "browser_startup_diagnostics");
  if (!configured) {
    return;
  }
  const file = structuredArtifactPath(runDir, configured);
  if (!existsSync(file)) {
    process.stdout.write(`[BROWSER-STARTUP] missing artifacts=${configured.path}\n`);
    return;
  }
  const summary = readJSON(file);
  const failure = summary.failure_class
    ? ` failure_class=${summary.failure_class} reason=${summary.failure_reason ?? "unknown_failure"}`
    : "";
  process.stdout.write(
    `[BROWSER-STARTUP] status=${summary.status} step=${summary.startup_step} frontend_mode=${summary.frontend_mode} command_kind=${summary.frontend_command_kind}${failure} message=${summary.message ?? ""} artifacts=${configured.path}\n`,
  );
}

// A failed confined unit's log ends with what the read boundary has to say
// about it (TH-HARNESS-REQ-876): the files the kernel refused, or the hint
// that names the command to run the unit outside the boundary. Those lines
// answer "did the boundary cause this?", so a failed run's summary repeats
// them instead of leaving them in a unit log.
const readBoundaryLineLimit = 8;
function writeReadBoundaryLines(runDir) {
  const logs = path.join(runDir, "unit-logs");
  if (!existsSync(logs)) return;
  const lines = [];
  for (const unit of readdirSync(logs).sort()) {
    const file = path.join(logs, unit, "stderr.log");
    if (!existsSync(file)) continue;
    for (const line of readFileSync(file, "utf8").split("\n")) {
      if (line.startsWith("[READ-BOUNDARY] ") || line.startsWith("[READ-BOUNDARY-HINT] ")) lines.push(line);
    }
  }
  for (const line of lines.slice(0, readBoundaryLineLimit)) process.stdout.write(`${line}\n`);
  if (lines.length > readBoundaryLineLimit) process.stdout.write(`[READ-BOUNDARY] ${lines.length - readBoundaryLineLimit} more lines in ${relToRepo(logs)}\n`);
}

function writeRunSummary(runDir, runSummary) {
  if (!runSummary) {
    process.stdout.write(`[RUN] missing artifacts=${relToRepo(runDir)}\n`);
    return;
  }
  if (runSummary.schema_id === validateHarnessRunSummary.schemaID) {
    const c = runSummary.unit_counts;
    process.stdout.write(
      `[RUN] ${runSummary.target} status=${runSummary.status}${failureClassField(runSummary)} work_units=${c.passed + c.failed + c.skipped + c.cancelled}/${c.total} passed=${c.passed} failed=${c.failed} skipped=${c.skipped} cancelled=${c.cancelled} duration=${duration(runSummary)} artifacts=${relToRepo(runDir)}\n`,
    );
    if (runSummary.failure_class) {
      process.stdout.write(`[FAILURE] ${runSummary.target} ${runSummary.failure_class} reason=${runSummary.failure_reason}\n`);
      writeReadBoundaryLines(runDir);
    }
    writeContractViolations(runSummary.contract_evidence);
    writeServiceStartups(runSummary.service_startups);
    return;
  }
  const c = counts(runSummary);
  const workUnits = runSummary.work_units ?? { completed: 0, total: 0 };
  const summaryTargets = runSummary.summary_targets ?? { expected: [], missing: [] };
  const evidenceTargets = runSummary.evidence_targets ?? { present: [] };
  const helperUnits = runSummary.helper_units ?? { total: 0 };
  const expectedEvidenceTargets = Math.max(
    0,
    summaryTargets.expected.length - (summaryTargets.skipped_after_failure?.length ?? 0),
  );
  process.stdout.write(
    `[RUN] ${runSummary.label} status=${runSummary.status}${failureClassField(runSummary)} work_units=${workUnits.completed}/${workUnits.total} summary_targets=${summaryTargets.expected.length} evidence_targets=${evidenceTargets.present.length}/${expectedEvidenceTargets} helper_units=${helperUnits.total} tests=${c.tests ?? 0} failed=${c.failed ?? 0} ${coverageCounts(runSummary)} duration=${duration(runSummary)} slowest_target=${slowestTarget(runSummary)} artifacts=${runSummary.artifacts?.dir ?? relToRepo(runDir)}\n`,
  );
  writeFailureHeadline(runSummary.label, runSummary);
  const missing = summaryTargets.missing ?? [];
  if (missing.length > 0) {
    process.stdout.write(`[RUN-MISSING] ${missing.join(",")}\n`);
  }
}

// The run summary already bounds and de-duplicates contract violations. A
// server fatal names its reason code and process kind, not an operation.
function writeContractViolations(evidence) {
  for (const v of evidence?.violations ?? []) {
    if (v.kind === "server_fatal") {
      process.stdout.write(`[SERVER-FATAL] reason_code=${v.reason_code} process_kind=${v.process_kind} occurrences=${v.occurrences}\n`);
      continue;
    }
    const fact = v.kind === "security_mismatch" ? `declared=${v.security.declared} observed=${v.security.observed}` : `code=${v.code}`;
    process.stdout.write(`[CONTRACT-VIOLATION] ${v.kind} operation=${v.operation_id} status=${v.status} ${fact} occurrences=${v.occurrences}\n`);
  }
  if (evidence?.omitted_violation_count > 0) process.stdout.write(`[CONTRACT-VIOLATION] omitted=${evidence.omitted_violation_count}\n`);
}

// A service that needed more than one start attempt (TH-HARNESS-REQ-878): the
// run passed because the second attempt worked, and a service that often
// needs one is a defect signal. Each is listed with what its first attempt
// reported and the scope that holds every attempt.
function writeServiceStartups(section) {
  for (const startup of section?.startups ?? []) {
    process.stdout.write(`[SERVICE-STARTUP] service=${startup.service} suite=${startup.suite_id} attempts=${startup.attempts} first_attempt=${JSON.stringify(startup.first_attempt)} scope=${startup.scope_ref}\n`);
  }
  if (section?.omitted > 0) process.stdout.write(`[SERVICE-STARTUP] omitted=${section.omitted}\n`);
}

function writeToolSummary(runDir, target, toolSummary) {
  if (!toolSummary) {
    const targets = toolSummaryTargets(runDir);
    process.stdout.write(`[TOOL] missing target=${target || "none"} available=${targets.join(",") || "none"} artifacts=${relToRepo(runDir)}\n`);
    return;
  }
  const c = counts(toolSummary);
  process.stdout.write(
    `[TOOL] ${toolSummary.target} status=${toolSummary.status}${failureClassField(toolSummary)} exit_code=${toolSummary.exit_code} tests=${c.tests ?? 0} failed=${c.failed ?? 0} duration=${formatDuration(toolSummary.duration_ms ?? 0)} output_mode=${toolSummary.output_mode} summaries=${toolSummary.summary_artifacts?.length ?? 0} logs=${toolSummary.log_artifacts?.length ?? 0} artifacts=${toolSummary.run_root ?? relToRepo(runDir)}\n`,
  );
  writeFailureHeadline(toolSummary.target, toolSummary);
  writeBrowserStartupDiagnostics(runDir, toolSummary);
}

function writeFinalizeSummary(runDir, toolSummary) {
  const { file, summary } = loadFinalizeSummary(runDir, toolSummary);
  if (!summary) {
    process.stdout.write(`[FINALIZE] missing artifacts=${relToRepo(file)}\n`);
    return;
  }
  const actions = summary.actions ?? [];
  process.stdout.write(
    `[FINALIZE] ${summary.target} status=${summary.status} results_dir_status=${summary.results_dir_status} generated=${summary.generated?.status ?? "unknown"} updated_files=${summary.generated?.updated_file_count ?? 0} duration=${summary.duration?.status ?? "unknown"} run_checks=${summary.run_checks?.status ?? "unknown"} actions=${actions.length} failures=${summary.failures?.length ?? 0} artifacts=${relToRepo(file)}\n`,
  );
  for (const action of actions) {
    const substeps = action.substeps ?? [];
    const failed = substeps.filter((substep) => substep.status === "fail").map((substep) => substep.id);
    const skipped = substeps.filter((substep) => substep.status === "skipped").map((substep) => substep.id);
    process.stdout.write(
      `[FINALIZE-ACTION] ${action.action_id} status=${action.status} execution_state=${action.execution_state ?? "unknown"} cache_state=${action.cache?.state ?? "none"} cache_reason=${action.cache?.reason_code ?? "none"} substeps=${substeps.length} failed=${failed.join(",") || "none"} skipped=${skipped.join(",") || "none"} duration=${formatDuration(action.duration_ms ?? 0)}\n`,
    );
  }
  for (const failure of summary.failures ?? []) {
    process.stdout.write(
      `[FINALIZE-FAILURE] action=${failure.action_id} substep=${failure.substep_id ?? "none"} target=${failure.target ?? "none"} failure_class=${failure.failure_class} failure_reason=${failure.failure_reason} headline=${failure.headline} artifact=${failure.summary_json ?? "none"}\n`,
    );
  }
}

function writeTargetSummary(runDir, targetSummary) {
  if (!targetSummary) {
    return;
  }
  if (targetSummary.schema_id === validateHarnessTargetSummary.schemaID) {
    process.stdout.write(`[TARGET] ${targetSummary.target} status=${targetSummary.status}${failureClassField(targetSummary)} units=${targetSummary.unit_ids.length} duration=${formatDuration(targetSummary.inclusive_wall_ms)} children=${targetSummary.children.join(",") || "none"} artifacts=${relToRepo(path.join(runDir, "target-summaries", `${targetSummary.target}.json`))}\n`);
    return;
  }
  const totals = targetSummary.totals ?? targetSummary;
  const c = counts(totals);
  const children = targetSummary.children;
  const childFields = children
    ? ` children=${children.present?.length ?? 0}/${children.expected?.length ?? 0} failed_children=${(children.failed_targets ?? []).join(",") || "none"} missing_children=${(children.missing ?? []).join(",") || "none"} skipped_children=${(children.skipped ?? []).map((child) => child.target).join(",") || "none"} slowest_child=${slowestChild(targetSummary)}`
    : "";
  process.stdout.write(
    `[TARGET] ${targetSummary.target} status=${targetSummary.status}${failureClassField(targetSummary)} kind=${targetSummary.kind ?? "leaf"} tests=${c.tests ?? 0} failed=${c.failed ?? 0} ${coverageCounts(totals)} duration=${duration(totals)}${childFields} artifacts=${targetSummary.own?.artifacts?.dir ?? relToRepo(path.join(runDir, targetSummary.target))}\n`,
  );
  writeFailureHeadline(targetSummary.target, targetSummary);
}

function writeSchedulerSummary(summary) {
  if (!summary) {
    return;
  }
  const slowest = (summary.slowest_work_units ?? [])
    .map((entry) => `${entry.label}(${formatDuration(entry.duration_ms)})`)
    .join(",") || "none";
  const terminal = summary.critical_path_terminal_unit?.label
    ? `${summary.critical_path_terminal_unit.label}(${formatDuration(summary.critical_path_terminal_unit.duration_ms ?? 0)})`
    : "none";
  const blockers = (summary.critical_path_blockers ?? summary.top_blockers ?? [])
    .slice(0, 3)
    .map((entry) => `${entry.kind}:${entry.name}(${entry.count})`)
    .join(",") || "none";
  process.stdout.write(
    `[SCHEDULER] ${summary.target} status=${summary.status}${failureClassField(summary)} completed_work_units=${summary.completed_work_units}/${summary.total_work_units} failed=${summary.failed_work_unit ?? "none"} critical_path=${formatDuration(summary.critical_path_wall_duration_ms ?? 0)} terminal=${terminal} blockers=${blockers} slowest=${slowest} logs=${summary.artifacts?.scheduler_logs_dir ?? ""} progress=${summary.artifacts?.progress_summary_log ?? ""}\n`,
  );
  writeFailureHeadline(summary.target, summary);
  writeSchedulerProgressDigest(summary);
}

function formatSlowestObservation(entry) {
  const scope = entry.source === "nested"
    ? `${entry.work_unit || entry.nested_target || "nested"}`
    : entry.source || "outer";
  return `${scope}:${entry.label}(${formatDuration(entry.duration_ms)})`;
}

function writeSchedulerProgressDigest(summary) {
  const progressLog = summary.artifacts?.progress_summary_log ?? "";
  if (progressLog) {
    process.stdout.write(`[PROGRESS-LOG] ${summary.target} ${progressLog}\n`);
  }
  const snapshots = (summary.progress_snapshots ?? []).slice(-3);
  for (const snapshot of snapshots) {
    if (snapshot.line) {
      process.stdout.write(`[PROGRESS-SNAPSHOT] ${snapshot.line}\n`);
      continue;
    }
    process.stdout.write(
      `[PROGRESS-SNAPSHOT] ${summary.target} completed=${snapshot.completed ?? 0}/${snapshot.total_work_units ?? 0} running=${snapshot.running ?? 0} pending=${snapshot.pending ?? 0} blocked=${snapshot.blocked ?? 0} slowest=${snapshot.slowest_running?.label ?? "none"}\n`,
    );
  }
  const slowest = (summary.slowest_running_observations ?? []).map(formatSlowestObservation);
  if (slowest.length > 0) {
    process.stdout.write(`[SLOWEST-RUNNING] ${summary.target} ${slowest.join(",")}\n`);
  }
}

function helperArtifacts(runSummary, target = "") {
  const helpers = runSummary?.helper_units?.artifacts ?? [];
  if (!target) {
    return helpers;
  }
  return helpers.filter((entry) => entry.target === target);
}

function writeHelperLines(runSummary, target = "") {
  const helpers = helperArtifacts(runSummary, target);
  const sameRunRefs = new Map(
    (runSummary?.helper_units?.same_run_artifact_refs ?? []).map((ref) => [
      ref.target,
      ref,
    ]),
  );
  for (const helper of helpers) {
    const stepSummaries = helper.step_summaries ?? [];
    const failed = stepSummaries.some((summary) => summary.status && summary.status !== "pass");
    process.stdout.write(
      `[HELPER] ${helper.target} status=${failed ? "fail" : "pass"} steps=${stepSummaries.length} latest=${helper.latest || "none"}\n`,
    );
    const sameRunRef = sameRunRefs.get(helper.target);
    const sameRunRefPath = helper.same_run_artifact_ref || sameRunRef?.artifact || "";
    if (sameRunRefPath) {
      const refFile = absoluteArtifactPath(sameRunRefPath);
      if (existsSync(refFile)) {
        const refSummary = readJSON(refFile);
        process.stdout.write(
          `[HELPER-REF] ${helper.target} accounting=${refSummary.accounting_mode ?? "unknown"} scheduler_reused=${String(refSummary.scheduler_reused)} producer_artifacts=${refSummary.producer_artifacts?.length ?? 0} output_digest=${refSummary.output_digest_sha256 ?? "none"} artifact=${sameRunRefPath}\n`,
        );
      } else {
        process.stdout.write(
          `[HELPER-REF] ${helper.target} missing artifact=${sameRunRefPath}\n`,
        );
      }
    }
    for (const step of stepSummaries) {
      process.stdout.write(
        `[HELPER-STEP] ${helper.target} label=${step.label || "unknown"} status=${step.status || "unknown"} artifact=${step.artifact} runner_json=${step.runner_json || "none"} stdout_log=${step.stdout_log || "none"} stderr_log=${step.stderr_log || "none"}\n`,
      );
    }
  }
}

function writeChildren(targetSummary) {
  const children = targetSummary?.children?.present ?? [];
  const skipped = targetSummary?.children?.skipped ?? [];
  if (children.length === 0 && skipped.length === 0) {
    process.stdout.write("[CHILDREN] none\n");
    return;
  }
  for (const child of children) {
    const totals = child.totals ?? child;
    const c = counts(totals);
    process.stdout.write(
      `[CHILD] ${child.target} status=${child.status}${failureClassField(child)} tests=${c.tests ?? 0} failed=${c.failed ?? 0} ${coverageCounts(totals)} duration=${duration(totals)} artifacts=${child.artifacts?.dir ?? child.own?.artifacts?.dir ?? ""}\n`,
    );
    writeFailureHeadline(child.target, child);
  }
  for (const child of skipped) {
    process.stdout.write(
      `[CHILD-SKIPPED] ${child.target} reason=${child.reason} failed_dependency=${child.failed_dependency || "unknown"} work_unit=${child.work_unit}\n`,
    );
  }
}

function writeRunChildren(runSummary) {
  const targets = runSummary?.evidence_targets?.summaries ?? [];
  if (targets.length === 0) {
    if (helperArtifacts(runSummary).length === 0) {
      process.stdout.write("[CHILDREN] none\n");
      return;
    }
  } else {
    for (const summary of targets) {
      const totals = summary.totals ?? summary;
      const c = counts(totals);
      process.stdout.write(
        `[TARGET] ${summary.target} status=${summary.status}${failureClassField(summary)} tests=${c.tests ?? 0} failed=${c.failed ?? 0} ${coverageCounts(totals)} duration=${duration(totals)} artifacts=${summary.own?.artifacts?.dir ?? summary.artifacts?.dir ?? ""}\n`,
      );
      writeFailureHeadline(summary.target, summary);
    }
  }
  writeHelperLines(runSummary);
}

function writeToolChildren(runDir, target, toolSummary) {
  if (target === "agent-finalize" && toolSummary) {
    const { summary } = loadFinalizeSummary(runDir, toolSummary);
    if (!summary) {
      process.stdout.write("[CHILDREN] none\n");
      return;
    }
    for (const action of summary.actions ?? []) {
      for (const substep of action.substeps ?? []) {
        process.stdout.write(
          `[FINALIZE-SUBSTEP] action=${action.action_id} id=${substep.id} target=${substep.target ?? "none"} status=${substep.status} skipped_reason=${substep.skipped_reason ?? "none"} summary_json=${substep.summary_json ?? "none"} stdout_log=${substep.stdout_log ?? "none"} stderr_log=${substep.stderr_log ?? "none"}\n`,
        );
      }
    }
    return;
  }
  const refs = [...(toolSummary?.evidence_targets ?? []), ...(toolSummary?.helper_units ?? [])];
  if (refs.length === 0) {
    process.stdout.write("[CHILDREN] none\n");
    return;
  }
  for (const ref of refs) {
    process.stdout.write(`[TOOL-REF] ${ref.target} status=${ref.status ?? "unknown"} run_root=${ref.run_root ?? relToRepo(runDir)}\n`);
  }
}

function absoluteArtifactPath(value) {
  if (!value) {
    return "";
  }
  return path.isAbsolute(value) ? value : path.join(repoRoot, value);
}

function writeLogFile(target, file) {
  const absolute = absoluteArtifactPath(file);
  if (!absolute || !existsSync(absolute)) {
    return false;
  }
  const content = readFileSync(absolute, "utf8");
  process.stdout.write(`[LOG] ${target} ${relToRepo(absolute)}\n`);
  process.stdout.write(content);
  if (!content.endsWith("\n")) {
    process.stdout.write("\n");
  }
  return true;
}

function writeLogs(runDir, target, runSummary) {
  const logDir = path.join(runDir, target, "scheduler-logs");
  let wrote = false;
  if (existsSync(logDir)) {
    const files = readdirSync(logDir)
      .filter((name) => name.endsWith(".log"))
      .sort((left, right) => left.localeCompare(right));
    for (const name of files) {
      wrote = writeLogFile(target, path.join(logDir, name)) || wrote;
    }
  }
  for (const helper of helperArtifacts(runSummary, target)) {
    for (const step of helper.step_summaries ?? []) {
      wrote = writeLogFile(target, step.stdout_log) || wrote;
      wrote = writeLogFile(target, step.stderr_log) || wrote;
    }
  }
  if (!wrote) {
    process.stdout.write(`[LOGS] ${target} none\n`);
  }
}

function writeToolLogs(runDir, target, toolSummary) {
  const resolved = resolveRetainedLogArtifacts(runDir, toolSummary?.log_artifacts ?? []);
  let wrote = false;
  for (const artifact of resolved) {
    wrote = writeLogFile(target, artifact.file) || wrote;
  }
  if (target === "agent-finalize" && toolSummary) {
    const { summary } = loadFinalizeSummary(runDir, toolSummary);
    for (const action of summary?.actions ?? []) {
      for (const substep of action.substeps ?? []) {
        wrote = writeLogFile(target, substep.stdout_log) || wrote;
        wrote = writeLogFile(target, substep.stderr_log) || wrote;
      }
    }
  }
  if (!wrote) {
    process.stdout.write(`[LOGS] ${target} none\n`);
  }
}

function writeProgress(runDir, target, schedulerSummary) {
  const configured = schedulerSummary?.artifacts?.progress_summary_log ?? "";
  const fallback = path.join(runDir, target, "progress-summary.log");
  const file = configured ? absoluteArtifactPath(configured) : fallback;
  if (!file || !existsSync(file)) {
    process.stdout.write(`[PROGRESS-LOG] ${target} none\n`);
    return;
  }
  const content = readFileSync(file, "utf8");
  process.stdout.write(`[PROGRESS-LOG] ${target} ${relToRepo(file)}\n`);
  process.stdout.write(content);
  if (!content.endsWith("\n")) {
    process.stdout.write("\n");
  }
}

function accountingInventory(summary) {
  return summary?.totals?.inventory_by_coverage ?? summary?.inventory_by_coverage ?? {};
}

function accountingCounts(summary) {
  return summary?.totals?.counts ?? summary?.counts ?? {};
}

function ownerSource(item) {
  if (!item) {
    return "unknown";
  }
  if (item.coverage === "unmapped") {
    return "none";
  }
  if (item.id) {
    return "test_catalog";
  }
  if (item.coverage === "raw") {
    return "execution_topology";
  }
  return "explicit_accounting";
}

function writeAccountingForSummary(target, summary) {
  if (!summary) {
    process.stdout.write(`[ACCOUNTING] target=${target || "none"} missing\n`);
    return;
  }
  const c = accountingCounts(summary);
  const inventory = accountingInventory(summary);
  process.stdout.write(
    `[ACCOUNTING] target=${target || summary.target || "run"} tests=${c.tests ?? 0} ${coverageCounts({ counts: c })}\n`,
  );
  for (const coverage of coverageBuckets) {
    const items = inventory[coverage] ?? [];
    const byFile = new Map();
    for (const item of items) {
      const file = item.package_or_file || "(unknown)";
      if (!byFile.has(file)) {
        byFile.set(file, []);
      }
      byFile.get(file).push(item);
    }
    const catalogRows = items.filter((item) => Boolean(item.id)).length;
    process.stdout.write(
      `[ACCOUNTING-BUCKET] target=${target || summary.target || "run"} coverage=${coverage} entries=${items.length} files=${byFile.size} catalog_rows=${catalogRows}\n`,
    );
    const files = [...byFile.entries()].sort((left, right) => {
      if (right[1].length !== left[1].length) {
        return right[1].length - left[1].length;
      }
      return left[0].localeCompare(right[0]);
    });
    for (const [file, fileItems] of files) {
      const sources = [...new Set(fileItems.map(ownerSource))].sort();
      const sample = String(fileItems[0]?.symbol_or_title ?? "").replaceAll("\n", " ");
      process.stdout.write(
        `[ACCOUNTING-FILE] target=${target || summary.target || "run"} coverage=${coverage} file=${file} entries=${fileItems.length} owner_source=${sources.join("+") || "unknown"} sample=${JSON.stringify(sample)}\n`,
      );
    }
  }
}

function writeAccountingDetail(runSummary, targetSummary) {
  if (targetSummary) {
    writeAccountingForSummary(targetSummary.target, targetSummary);
    return;
  }
  const summaries = runSummary?.evidence_targets?.summaries ?? [];
  if (summaries.length === 0) {
    process.stdout.write("[ACCOUNTING] none\n");
    return;
  }
  for (const summary of summaries) {
    writeAccountingForSummary(summary.target, summary);
  }
}

function measurementAggregate(runDir) {
  try {
    return readMeasurementAggregate(runDir);
  } catch (error) {
    if (error.exit_code === 11) throw error;
    throw Object.assign(new Error("invalid measurement artifact"), { exit_code: 11 });
  }
}

function readMeasurementAggregate(runDir) {
  const file = path.join(
    runDir,
    "browser-e2e-measurement/frontend-measurement-aggregate.json",
  );
  if (!existsSync(file)) return null;
  const bytes = readRetainedArtifactBytes(runDir, "browser-e2e-measurement/frontend-measurement-aggregate.json", 32 * 1024 * 1024);
  const value = parseStrictJSON(bytes.toString("utf8"), "measurement aggregate");
  if (value.schema_id === validateFrontendMeasurementAggregate.schemaID) {
    validateSchemaSync(value.schema_id, value);
    const measurements = value.profile_groups.flatMap((group) =>
      group.summary_artifacts.map((reference) => {
        const summary = readMeasurementReference(runDir, reference);
        assertSchema(validateFrontendMeasurementSummary, summary.value);
        const observation = readMeasurementReference(
          runDir,
          summary.value.observation_artifact,
        );
        assertSchema(validateFrontendMeasurementObservation,
          observation.value,
        );
        const build = readMeasurementReference(runDir, summary.value.build_artifact);
        assertSchema(validatePerformanceFixtureSnapshot, build.value);
        const lease = readMeasurementReference(runDir, summary.value.lease_artifact);
        assertSchema(validatePerformanceFixtureSnapshotLease,
          lease.value,
        );
        return {
          generation: "current",
          observation: observation.value,
          overlap: summary.value.scheduler_overlap_count,
        };
      }),
    );
    return { file, generation: "current", measurements, value };
  }
  throw Object.assign(new Error("unsupported measurement artifact; current diagnostics require frontend measurement aggregate v5"), { exit_code: 11 });
}

function readMeasurementReference(runDir, reference) {
  if (
    reference?.path_kind !== "file" ||
    reference?.format !== "json" ||
    typeof reference.path !== "string"
  ) {
    throw new Error("measurement reference is not a JSON file artifact");
  }
  const bytes = readRetainedArtifactBytes(runDir, reference.path, 8 * 1024 * 1024);
  const digest = `sha256:${createHash("sha256").update(bytes).digest("hex")}`;
  if (digest !== reference.sha256) {
    throw new Error(`measurement reference digest mismatch: ${reference.path}`);
  }
  return { bytes, file: path.join(runDir, reference.path), value: parseStrictJSON(bytes.toString("utf8"), "measurement reference") };
}

function nearestRank(samples, percentile) {
  if (samples.length === 0) return null;
  const sorted = [...samples].sort((left, right) => left - right);
  return sorted[Math.ceil((percentile / 100) * sorted.length) - 1];
}

function stageValue(sample, stage) {
  return sample.stages_ms.find((fact) => fact.fact_id === stage)?.value;
}

function measurementStages(observation) {
  const measured = observation.samples.filter((sample) => !sample.warmup);
  const stageNames = [...new Set(measured.flatMap((sample) =>
    sample.stages_ms.map((fact) => fact.fact_id),
  ))].sort((left, right) => left.localeCompare(right));
  return stageNames.map((stage) => {
    const samples = measured
      .map((sample) => stageValue(sample, stage))
      .filter((sample) => Number.isFinite(sample));
    return {
      name: stage,
      p50: nearestRank(samples, 50),
      p95: nearestRank(samples, 95),
      samples: samples.length,
    };
  });
}

function writeMeasurementDetail(runDir) {
  const aggregate = measurementAggregate(runDir);
  if (!aggregate) {
    process.stdout.write(
      `[MEASUREMENT] missing artifacts=${relToRepo(path.join(runDir, "browser-e2e-measurement/frontend-measurement-aggregate.json"))}\n`,
    );
    return;
  }
  const runID = path.basename(runDir);
  for (const measurement of aggregate.measurements) {
    const summary = measurement.observation;
    process.stdout.write(
      `[MEASUREMENT] run_id=${runID} generation=${measurement.generation} predicate_id=${summary.predicate_id} outcome=${summary.outcome} threshold_ms=${summary.threshold_ms} statistics=${JSON.stringify(summary.statistics)} samples=${summary.samples.length} fixture_digest=${summary.fixture_digest} policy_id=${summary.measurement_policy_id} overlap=${measurement.overlap ?? "none"}\n`,
    );
    for (const stage of measurementStages(summary)) {
      process.stdout.write(
        `[MEASUREMENT-STAGE] run_id=${runID} predicate_id=${summary.predicate_id} stage=${stage.name} samples=${stage.samples} statistics=${JSON.stringify(summary.statistics.kind === "single" ? { kind: "single", elapsed_ms: stage.p50 } : { kind: "percentile", p50_ms: stage.p50, p95_ms: stage.p95 })}\n`,
      );
    }

  }
}

function canonicalUnitResults(runDir, targetSummary) {
  const dir = path.join(runDir, "unit-results");
  const results = existsSync(dir) ? readdirSync(dir).filter((name) => name.endsWith(".json")).map((name) => {
    const value = readJSON(path.join(dir, name));
    if (value.schema_id !== validateHarnessUnitResult.schemaID) {
      const error = new Error(`unsupported unit result schema ${value.schema_id ?? "missing"}`);
      error.exit_code = 11;
      throw error;
    }
    validateSchemaSync(value.schema_id, value);
    return value;
  }) : [];
  const selected = targetSummary ? new Set(targetSummary.unit_ids) : null;
  const units = results.filter((unit) => !selected || selected.has(unit.unit_id)).sort((a, b) => a.unit_id.localeCompare(b.unit_id));
  if (selected) for (const id of selected) {
    if (!units.some((unit) => unit.unit_id === id)) process.stdout.write(`[MISSING-UNIT] ${id}\n`);
  }
  return units;
}

function writeCanonicalDetail(runDir, options, runSummary, targetSummary) {
  if (options.target && !targetSummary) throw new Error(`missing canonical target summary for ${options.target}`);
  if (options.detail === "children") {
    const dir = path.join(runDir, "target-summaries");
    const targets = targetSummary?.children ?? (existsSync(dir) ? readdirSync(dir).filter((name) => name.endsWith(".json")).map((name) => name.slice(0, -5)) : []);
    for (const target of targets) {
      const child = loadTargetSummary(runDir, target);
      if (child) writeTargetSummary(runDir, child);
      else process.stdout.write(`[MISSING-TARGET] ${target}\n`);
    }
    if (!targets.length) process.stdout.write("[CHILDREN] none\n");
    return;
  }
  const units = canonicalUnitResults(runDir, targetSummary);
  if (options.detail === "logs") {
    let wrote = false;
    for (const unit of units) {
      const slug = unit.unit_id.replace(/[^A-Za-z0-9_.-]/g, "-");
      const dir = path.join(runDir, "unit-logs", slug);
      if (!existsSync(dir)) continue;
      for (const name of ["stdout.log", "stderr.log"]) {
        const file = path.join(dir, name);
        if (existsSync(file)) wrote = writeLogFile(unit.unit_id, file) || wrote;
      }
    }
    if (!wrote) process.stdout.write(`[LOGS] ${options.target} no retained unit logs\n`);
    return;
  }
  for (const unit of units) process.stdout.write(`[UNIT] ${unit.unit_id} status=${unit.status} exit_code=${unit.exit_code ?? "none"} failure_class=${unit.failure_class ?? "none"} failure_reason=${unit.failure_reason ?? "none"} missing_outputs=${unit.missing_outputs.length}\n`);
  if (options.detail === "accounting") {
    const timing = targetSummary?.timing_accounting ?? runSummary.timing_accounting;
    process.stdout.write(`[ACCOUNTING] units=${units.length} ${Object.entries(timing).map(([key, value]) => `${key}=${value}`).join(" ")}\n`);
  }
}

async function main() {
  const options = parseArgs(process.argv.slice(2));
  if (options.detail === "critical-path") {
    try {
      const model = await criticalPathExplanation(resolveExactRunDir(options.resultsDir, options.runId), options);
      process.stdout.write(formatCriticalPath(model, { json: options.json }));
    } catch (error) { error.exit_code ??= 11; throw error; }
    return;
  }
  if (options.detail === "estimates") {
    // TH-HARNESS-REQ-866: advisory only. A qualified or rejected run exits 0;
    // only unreadable current planning inputs fail.
    const runDir = resolveExactRunDir(options.resultsDir, options.runId);
    const report = await auditEstimates({ runDir, owner: readEstimateOwner(repoRoot), estimates: readObservedEstimates(repoRoot),
      catalogRows: loadTestCatalog(repoRoot).rows, sourceDigest: buildSourceSnapshot(repoRoot).digest });
    validateSchemaSync(report.schema_id, report);
    process.stdout.write(options.json ? `${JSON.stringify(report)}\n` : formatEstimateAudit(report));
    return;
  }
  if (options.detail === "cache") {
    // Advisory: why this run's units missed the cache, against an earlier run.
    try {
      const report = await cacheExplanation({ runDir: resolveExactRunDir(options.resultsDir, options.runId), referenceDir: resolveExactRunDir(options.comparisonDir) });
      validateSchemaSync(report.schema_id, report);
      process.stdout.write(options.json ? `${JSON.stringify(report)}\n` : formatCacheExplanation(report));
    } catch (error) { error.exit_code ??= 11; throw error; }
    return;
  }
  if (options.detail === "execution") {
    // Advisory: which units executed differently from another run, and how.
    try {
      const report = await executionComparison({ runDir: resolveExactRunDir(options.resultsDir, options.runId), referenceDir: resolveExactRunDir(options.comparisonDir) });
      assertSchema(validateHarnessExecutionComparison, report);
      process.stdout.write(options.json ? `${JSON.stringify(report)}\n` : formatExecutionComparison(report));
    } catch (error) { error.exit_code ??= 11; throw error; }
    return;
  }
  if (options.detail === "fixtures") {
    const runDir = resolveExactRunDir(options.resultsDir, options.runId);
    const view = await fixtureExplanation(runDir, options.target);
    const report = buildFixtureReport({ resultsRoot: path.dirname(runDir), runId: path.basename(runDir),
      target: options.target, thresholdMs: options.fixtureThresholdMS, repoRoot });
    validateSchemaSync(report.schema_id, report);
    if (options.json) process.stdout.write(`${JSON.stringify(report)}\n`);
    else {
      process.stdout.write(`[FIXTURES] run_id=${view.run_id} target=${view.target} leases=${view.leases.length}\n`);
      const filters = { thresholdMs: options.fixtureThresholdMS, top: options.fixtureTop };
      const lines = [fixtureSummaryLine(report.aggregate, filters), ...fixtureSummaryLines(report.targets, filters)].filter(Boolean);
      if (lines.length) process.stdout.write(`${lines.join("\n")}\n`);
      for (const lease of view.leases.slice(0, options.fixtureTop)) process.stdout.write(`[LEASE] unit=${lease.unit_id} held_ms=${lease.held_ms} released=${lease.released ? 1 : 0}\n`);
    }
    return;
  }
  if (["performance", "resources"].includes(options.detail)) {
    try { await printObservabilityPerformance(resolveExactRunDir(options.resultsDir, options.runId), options.target,
      { json: options.json, resourcesOnly: options.detail === "resources",
        comparisonDir: options.comparisonDir ? resolveExactRunDir(options.comparisonDir) : "", comparison: options.comparison }); }
    catch (error) { error.exit_code = 11; throw error; }
    return;
  }
  if (options.json) throw Object.assign(new Error("JSON=1 requires performance or resources detail"), { exit_code: 2 });
  const { runDir, targetFromPath } = resolveRunContext(options);
  const runSummary = loadRunSummary(runDir);
  const target = options.target || targetFromPath || (runSummary ? "" : defaultToolTarget(runDir));
  const targetSummary = loadTargetSummary(runDir, target);
  const schedulerSummary = loadSchedulerSummary(runDir, target);
  const toolSummary = loadToolSummary(runDir, target);
  if (toolSummary && toolSummary.schema_id !== toolRunSummarySchemaID) {
    const error = new Error(
      `unsupported tool summary schema ${toolSummary.schema_id ?? "missing"}; current diagnostics require ${toolRunSummarySchemaID}`,
    );
    error.exit_code = 11;
    throw error;
  }

  const cleanupFile = path.join(runDir, "cleanup-results.json");
  if (existsSync(cleanupFile)) {
    const cleanup = JSON.parse(readImmutableLocalFile(cleanupFile, { maximum: 1048576 }));
    assertSchema(validateHarnessCleanupResults, cleanup);
    if (cleanup.run_id !== path.basename(runDir)) throw new Error("cleanup receipt run identity mismatch");
    const failed = cleanup.results.filter((step) => step.outcome === "failed");
    const blocked = cleanup.results.filter((step) => step.outcome === "blocked");
    process.stdout.write(`[CLEANUP] steps=${cleanup.results.length} failed=${failed.length} blocked=${blocked.length} artifact=${relToRepo(cleanupFile)}\n`);
    for (const step of failed) process.stdout.write(`[CLEANUP-FAILURE] step=${step.sequence} operation=${step.operation} lease=${step.fixture_lease_id ?? "none"} class=${step.failure_class} reason=${step.failure_reason} failures=${step.failures.length}\n`);
    if (!runSummary && !toolSummary) {
      if (options.detail !== "summary") throw new Error("cleanup-only evidence supports summary detail");
      process.stdout.write(`[RUN] cleanup-evidence-only artifacts=${relToRepo(runDir)}\n`);
      return;
    }
  }
  if (options.detail === "summary") {
    writeRunIdentity(runDir);
    await writeRetainedRunRelationship(runDir);
    if (runSummary) {
      writeRunSummary(runDir, runSummary);
    } else if (toolSummary) {
      process.stdout.write(`[RUN] tool-summary-only target=${target || "none"} artifacts=${relToRepo(runDir)}\n`);
    } else {
      writeRunSummary(runDir, runSummary);
    }
    writeTargetSummary(runDir, targetSummary);
    writeSchedulerSummary(schedulerSummary);
    if (toolSummary) {
      writeToolSummary(runDir, target, toolSummary);
      if (target === "agent-finalize") {
        writeFinalizeSummary(runDir, toolSummary);
      }
    }
    writeHelperLines(runSummary, target);
    return;
  }
  if (runSummary?.schema_id === validateHarnessRunSummary.schemaID && !["performance", "resources", "measurement", "fixtures", "critical-path"].includes(options.detail)) {
    writeCanonicalDetail(runDir, { ...options, target }, runSummary, targetSummary);
    return;
  }
  if (options.detail === "children") {
    if (targetSummary) {
      writeChildren(targetSummary);
    } else if (toolSummary) {
      writeToolChildren(runDir, target, toolSummary);
    } else {
      writeRunChildren(runSummary);
    }
    return;
  }
  if (options.detail === "progress") {
    writeProgress(runDir, target, schedulerSummary);
    return;
  }
  if (options.detail === "accounting") {
    writeAccountingDetail(runSummary, targetSummary);
    return;
  }
  if (options.detail === "performance") {
    await printObservabilityPerformance(runDir, target);
    return;
  }
  if (options.detail === "measurement") {
    writeMeasurementDetail(runDir);
    return;
  }
  if (toolSummary) {
    writeToolLogs(runDir, target, toolSummary);
    return;
  }
  writeLogs(runDir, target, runSummary);
}

main().catch((error) => {
  process.stderr.write(`${error.message}\n`);
  process.exit(error.exit_code ?? 1);
});
