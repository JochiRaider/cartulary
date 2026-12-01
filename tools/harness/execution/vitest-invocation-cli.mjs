#!/usr/bin/env node
import { randomUUID } from "node:crypto";
import { mkdirSync, rmSync } from "node:fs";
import { Writable } from "node:stream";
import path from "node:path";
import { fileURLToPath } from "node:url";
import { primaryPublicFailure, publicExitCodeForFailure, publicExitCodeForFailures } from "../contract/failure-taxonomy.mjs";
import { redactString } from "../contract/harness-contract.mjs";
import { createVitestEvidence, diagnosticFailure, readVitestJSON } from "../diagnostics/vitest-failure-details.mjs";
import VitestCollector from "../diagnostics/vitest-collector.mjs";
import { adaptVitestInvocation, validateVitestRequest, vitestInvocation } from "./runners/vitest.mjs";
import { publishRowResult } from "./runners/row-results.mjs";
import { loadVitest, selectionPattern } from "./vitest/adapter.mjs";
import { forkModules, settledForkPool } from "./vitest/pool.mjs";
import { confinedLaunch, fileClosures, outside, violation } from "./vitest/file-closure.mjs";
import { reportCommandFailure } from "../runtime/command-failure.mjs";
import { borrowRuntime } from "../runtime/session-client.mjs";
import { beginActivity } from "../runtime/local-activity.mjs";
import validateHarnessRowResult from "../contract/generated/schema-validators/validateCartularyHarnessRowResult.cjs";

const root = path.resolve(path.dirname(fileURLToPath(import.meta.url)), "../../..");

// Vitest pipes each fork's stderr with end=true. The destination belongs to the
// invocation, so a worker's EOF must not close the coordinator's diagnostic sink.
class InvocationStderr extends Writable {
  end(chunk, encoding, callback) {
    if (typeof chunk === "function") { callback = chunk; chunk = undefined; }
    else if (typeof encoding === "function") { callback = encoding; encoding = undefined; }
    if (chunk !== undefined && chunk !== null) this.write(chunk, encoding, callback);
    else callback?.();
    return this;
  }
  close() { super.end(); }
}

async function main() {
  const [reportFile, detailsFile, requestFile, ...extra] = process.argv.slice(2);
  if (!reportFile || !detailsFile || !requestFile || extra.length) throw diagnosticFailure("Vitest invocation requires report, diagnostics, and exact request paths");
  const request = readVitestJSON(requestFile);
  validateVitestRequest(request);
  const invocation = vitestInvocation(root, request);
  const runID = process.env.CARTULARY_TEST_RUN_ID;
  const runRoot = path.resolve(root, process.env.CARTULARY_TEST_RESULTS_DIR, runID);
  for (const file of [reportFile, detailsFile, requestFile]) {
    const relative = path.relative(runRoot, path.resolve(file));
    if (relative.startsWith("..") || path.isAbsolute(relative)) throw diagnosticFailure("Vitest artifact escapes its run root");
  }
  const runtime = borrowRuntime({ repoRoot: root, runRoot });
  const invocationID = randomUUID();
  const privateRoot = runtime.privatePath(`vitest-${invocationID}`);
  mkdirSync(privateRoot, { mode: 0o700 });
  const rawReport = path.join(privateRoot, "runner.json");
  const startedAt = new Date().toISOString(), started = Date.now();
  const activity = (name) => beginActivity({ repoRoot: root, environment: process.env, activity: name });
  const collector = new VitestCollector(root, invocationID, runID, activity);
  let evidence, ctx, signal = "", closing = false, closeOutput = "";
  let cleanup;
  const close = async () => {
    if (!ctx) return;
    cleanup ??= activity("runner_cleanup");
    try { await ctx.close(); cleanup.finish(closeOutput ? "failed" : "passed"); }
    catch (error) { cleanup.finish("failed"); throw error; }
  };
  const publishRows = (results) => {
    if (!request.publish_rows) return;
    for (const result of results) publishRowResult(runRoot, { schema_id: validateHarnessRowResult.schemaID, ...result, runner: "vitest",
      started_at: startedAt, finished_at: new Date().toISOString(), wall_duration_ms: Date.now() - started }, { preserveEquivalent: true });
  };
  const cancel = (value) => { signal ||= value; if (ctx) void ctx.cancelCurrentRun("keyboard-input").catch(() => {}); };
  const onInterrupt = () => cancel("SIGINT"), onTerminate = () => cancel("SIGTERM");
  process.on("SIGINT", onInterrupt); process.on("SIGTERM", onTerminate);
  const stderr = new InvocationStderr({ write(chunk, _encoding, done) {
    if (closing) closeOutput = (closeOutput + chunk.toString()).slice(0, 262144);
    process.stderr.write(chunk); done();
  } });
  const startup = activity("runner_startup");
  try {
    evidence = createVitestEvidence({ root, request, reportFile, detailsFile, runID, invocationID, startedAt });
    const vitest = await loadVitest(root);
    const { createVitest, workerURL } = vitest;
    const workers = settledForkPool(workerURL, () => activity("file_teardown"));
    // Every Vitest invocation loads the web application's configuration and
    // setup files, whatever workspace its files belong to.
    //cartulary:reads apps/web/package.json apps/web/vite.config.ts apps/web/tsconfig.json apps/web/src/testing/testSetup.ts apps/web/src/testing/testSetup.dom.ts tsconfig.base.json tsconfig.json
    ctx = await createVitest("test", {
      root: request.config ? path.dirname(path.resolve(root, request.config)) : path.join(root, "apps/web"),
      config: request.config ? path.resolve(root, request.config) : path.join(root, "apps/web/vite.config.ts"),
      ...(request.project ? { project: [request.project] } : {}), watch: false, run: true, maxWorkers: 1, fileParallelism: false, isolate: true, pool: workers.policy,
      reporters: [collector, ["json", { outputFile: rawReport }]],
    }, {}, { stderr });
    await ctx.standalone();
    const project = ctx.projects.find((candidate) => candidate.name === request.project);
    if (!project || project.config.isolate !== true || (project.config.maxWorkers ?? ctx.config.maxWorkers) !== 1 || ctx.config.maxWorkers !== 1 || ctx.config.fileParallelism !== false || project.config.pool !== workers.policy.name) throw diagnosticFailure(`Vitest project does not satisfy isolated single-worker execution: ${JSON.stringify({ selected: request.project, projects: ctx.projects.map((item) => item.name), isolate: project?.config.isolate, maxWorkers: project?.config.maxWorkers ?? ctx.config.maxWorkers, fileParallelism: ctx.config.fileParallelism, pool: project?.config.pool })}`, "scheduler_accounting_error");
    // Files the runtime keys apart are each held to their own closure (G115).
    const closures = fileClosures(request);
    const specifications = request.files.map((file) => {
      const absolute = path.resolve(root, file.file);
      if (!ctx.getModuleSpecifications(absolute).some((spec) => spec.project === project)) throw diagnosticFailure("Selected Vitest file is excluded from its registered project", "scheduler_accounting_error");
      return project.createSpecification(absolute, { testNamePattern: selectionPattern(vitest, file.rows.flatMap((row) => row.selectors)) });
    });
    startup.finish("passed");
    for (let index = 0; index < specifications.length && !signal; index++) {
      collector.latest = undefined;
      const file = request.files[index].file, granted = closures.get(file);
      const settleFile = workers.beginFile(granted ? confinedLaunch({ root, launcher: process.env.CARTULARY_HARNESS_RUNTIME_BIN, roots: request.reads.roots,
        granted, listFile: path.join(privateRoot, `read-list-${index}`), forkModules }) : null);
      await ctx.runTestSpecifications([specifications[index]]);
      const current = collector.latest;
      if (!current) throw diagnosticFailure("Vitest did not settle a file report");
      if (current.run_status === "interrupted") { signal ||= "SIGINT"; break; }
      const { teardownError, observed, modules } = await settleFile();
      // A held file's fork reports the modules it evaluated; one outside the
      // file's closure fails the file, naming it, and a fork that reports
      // none cannot show the file kept to its closure (G115).
      const outsideModules = granted ? [...new Set(modules.map((module) => outside(root, granted, module)).filter(Boolean))].sort() : [];
      if (granted && !observed) outsideModules.push("(the fork reported no modules)");
      for (const module of outsideModules) {
        process.stderr.write(`[FILE-CLOSURE] file=${file} imported=${module}: the file imports a module its cache key does not hold (TH-HARNESS-REQ-876)\n`);
      }
      if (signal) break;
      if (current.completed_files.length !== 1 || current.completed_files[0].owner_path !== request.files[index].file || current.completed_files[0].project !== request.project) throw diagnosticFailure("Vitest settled a different file", "scheduler_accounting_error");
      if (teardownError) {
        const error = { name: String(teardownError.name ?? "Error"), message: String(teardownError.message ?? ""), stack: String(teardownError.stack ?? "") };
        // Depending on when the fork's teardown settles, Vitest can also report
        // this error as an unhandled runner error. It is this file's teardown
        // failure, not a run failure that would stop the remaining files.
        current.observations = current.observations.flatMap((item) => {
          if (item.scope !== "run") return [item];
          const errors = item.errors.filter((other) => other.name !== error.name || other.message !== error.message || other.stack !== error.stack);
          return errors.length ? [{ ...item, errors }] : [];
        });
        current.observations.push({ project: request.project, owner_path: request.files[index].file, title: "(environment teardown)", test_name: "", scope: "suite", status: "failed", duration_ms: 0, timeout_ms: null, errors: [error] });
      }
      if (outsideModules.length) {
        current.observations.push({ project: request.project, owner_path: file, title: "(file closure)", test_name: "", scope: "suite", status: "failed", duration_ms: 0, timeout_ms: null, errors: [violation(file, outsideModules)] });
      }
      const runObservations = current.observations.filter((item) => item.scope === "run");
      evidence.recordRunFailures(runObservations);
      const settled = evidence.settleFile(index, current, readVitestJSON(rawReport));
      if (runObservations.length) {
        publishRows(adaptVitestInvocation(invocation, evidence.snapshot()));
        break;
      }
      const fileInvocation = vitestInvocation(root, { ...request, files: [request.files[index]] });
      publishRows(adaptVitestInvocation(fileInvocation, settled));
    }
    closing = true;
    await close();
    if (closeOutput) {
      evidence.recordRunFailures([{ project: "", owner_path: "", title: "(invocation teardown)", test_name: "", scope: "run", status: "failed", duration_ms: 0, timeout_ms: null,
        errors: [{ name: "Error", message: redactString(closeOutput), stack: "" }] }]);
    }
    const terminal = evidence.finish(signal);
    const outcomes = adaptVitestInvocation(invocation, { ...terminal, signal });
    publishRows(outcomes);
    if (signal) return signal === "SIGTERM" ? 143 : 130;
    const failures = outcomes.filter((row) => row.failure_class);
    if (failures.length) {
      const primary = primaryPublicFailure(failures);
      process.stderr.write(`[FAIL] failure_class=${primary.failure_class} failure_reason=${primary.failure_reason} diagnostic=${path.relative(root, detailsFile)}\n`);
      return publicExitCodeForFailures(failures);
    }
    if (terminal.details.run_status !== "passed" || terminal.report.reports.some(({ report }) => report.success !== true)) throw diagnosticFailure("Vitest native status contradicts successful observations", "scheduler_accounting_error");
    return 0;
  } catch (error) {
    const failure = error.failure_reason ? error : diagnosticFailure("Vitest invocation failed to settle", "scheduler_accounting_error");
    evidence?.fail(failure);
    publishRows(adaptVitestInvocation(invocation, { commandFailure: failure }));
    throw error;
  } finally {
    startup.finish(signal ? "cancelled" : "failed");
    closing = true;
    try { await close(); }
    finally {
      process.removeListener("SIGINT", onInterrupt); process.removeListener("SIGTERM", onTerminate);
      stderr.close();
      rmSync(privateRoot, { recursive: true, force: true });
    }
  }
}

try { process.exitCode = await main(); }
catch (error) {
  const failure = error.failure_reason ? error : diagnosticFailure("Vitest invocation could not retain complete diagnostic evidence");
  process.stderr.write(`[FAIL] failure_class=${failure.failure_class} failure_reason=${failure.failure_reason} message=${failure.message} cause=${redactString(error.message ?? "unknown")}\n`);
  process.exitCode = publicExitCodeForFailure(reportCommandFailure(root, error, failure));
}
