#!/usr/bin/env node
import { spawn } from "node:child_process";
import { closeSync, openSync, readdirSync, readFileSync } from "node:fs";
import path from "node:path";
import { fileURLToPath } from "node:url";

import { secureMkdir } from "../contract/artifact-writer.mjs";
import { resolveRetainedArtifactIdentity } from "../contract/harness-contract.mjs";
import { runContextEnvironment } from "../contract/run-context.mjs";
import { consistencyViolations, executionComparison, formatExecutionComparison } from "../observability/execution-comparison.mjs";
import { ProbeUsageError, loadProbes, probeCommands, recoverProbes, runProbes, selectProbes, unchangedConsistency } from "./cache-probe.mjs";

const repoRoot = path.resolve(import.meta.dirname, "../../..");
const usage = "usage: make cache-probe [TARGET=check|ci] [PROBE=all|<probe-id>]";

// A probe's run is a fresh top-level Make invocation of the measured command
// in normal cache mode: no inherited Make state or harness identity, and its
// own run ID under the same results directory. That is the command a
// developer runs, which is what the metric measures. Its output goes to a
// log beside this command's summary.
function checkRunner({ root, env, resultsDir, logRoot, runID, command, interrupt }) {
  return (stage) => new Promise((resolve) => {
    const stageRunID = `${runID}.${stage}`;
    const environment = Object.fromEntries(Object.entries(env).filter(([name]) =>
      !/^(?:MAKEFLAGS|MFLAGS|GNUMAKEFLAGS|MAKEOVERRIDES|MAKELEVEL|PROBE|TARGET)$/u.test(name) && !/^CARTULARY_(?:TEST|HARNESS|MAKE)_/u.test(name)));
    Object.assign(environment, runContextEnvironment({ runID: stageRunID, resultsDir }));
    const log = openSync(path.join(logRoot, `${stage}.log`), "wx", 0o600);
    // The check leads its own process group, so an interrupt reaches the
    // whole run and only through this command, which restores the probe
    // file once the run has ended.
    const child = spawn(env.MAKE || "make", ["--no-print-directory", command], { cwd: root, env: environment, stdio: ["ignore", log, log], detached: true });
    const stop = interrupt.onSignal((signal) => { try { process.kill(-child.pid, signal); } catch { /* the run has ended */ } });
    const finish = (status) => { stop(); closeSync(log); resolve({ status, runRoot: path.join(resultsDir, stageRunID) }); };
    child.once("error", () => finish(1));
    child.once("exit", (code, signal) => finish(code ?? (signal ? 130 : 1)));
  });
}

// What a finished check says about the cache: its graph wall, how many of
// its cache-eligible units ran again, and how many of their items ran, as
// each unit's result names them (G127).
function measure(runRoot) {
  try {
    const summary = JSON.parse(readFileSync(path.join(runRoot, "run-summary.json"), "utf8"));
    let items = 0;
    for (const name of readdirSync(path.join(runRoot, "unit-results"))) {
      items += JSON.parse(readFileSync(path.join(runRoot, "unit-results", name), "utf8")).items_run.length;
    }
    return { graphMS: summary.wall_duration_ms, reran: summary.cache.miss, items, eligible: summary.cache.hit + summary.cache.miss };
  } catch {
    return null;
  }
}

// A root inside the repository prints relative to it; any other as given.
function display(root, file) {
  const relative = path.relative(root, file);
  return relative.startsWith("..") ? file : relative;
}

// Interrupts are forwarded to the running check and remembered, so the
// sequence stops once that check has ended and its file is restored.
function interrupts() {
  const listeners = new Set();
  const state = { signalled: null };
  const handlers = ["SIGINT", "SIGTERM", "SIGHUP"].map((signal) => {
    const handler = () => { state.signalled ??= signal; for (const listener of listeners) listener(signal); };
    process.on(signal, handler);
    return [signal, handler];
  });
  return { state,
    onSignal(listener) { listeners.add(listener); return () => listeners.delete(listener); },
    dispose() { for (const [signal, handler] of handlers) process.off(signal, handler); } };
}

// compare is the execution comparison of two run roots, a port for a caller
// whose checks leave no evidence to compare.
export async function main({ root = repoRoot, argv = process.argv.slice(2), env = process.env, stdout = process.stdout, stderr = process.stderr,
  compare = (runDir, referenceDir) => executionComparison({ runDir, referenceDir }) } = {}) {
  let selector = "all", command = probeCommands[0];
  for (let index = 0; index < argv.length; index += 2) {
    const value = argv[index + 1];
    if (argv[index] === "--probe" && value) selector = value;
    else if (argv[index] === "--target" && probeCommands.includes(value)) command = value;
    else { stderr.write(`${usage}\n`); return 2; }
  }
  try {
    const registry = loadProbes(root);
    const probes = selectProbes(registry, selector, command);
    for (const restored of recoverProbes(root, registry)) stdout.write(`[CACHE-PROBE] restored=${restored} an earlier probe ended without restoring it\n`);
    const identity = resolveRetainedArtifactIdentity("cache-probe", env);
    const logRoot = path.join(identity.run_root, "cache-probe");
    secureMkdir(logRoot);
    const interrupt = interrupts();
    let outcome;
    try {
      outcome = await runProbes({ root, probes, run: identity.run_id,
      runCheck: checkRunner({ root, env, resultsDir: identity.result_root, logRoot, runID: identity.run_id, command, interrupt }),
      report: ({ probe, outcome: run }) => {
        const measured = measure(run.runRoot);
        const facts = measured ? ` graph_ms=${measured.graphMS} reran=${measured.reran} items_reran=${measured.items} eligible=${measured.eligible}` : "";
        const changed = probe.path ? ` file=${probe.path}` : "";
        stdout.write(`[CACHE-PROBE] probe=${probe.probe_id} status=${run.status === 0 ? "pass" : "fail"}${facts}${changed} root=${display(root, run.runRoot)}\n`);
      } });
    } finally {
      interrupt.dispose();
    }
    if (outcome.status !== 0) {
      const reason = interrupt.state.signalled ? `interrupted by ${interrupt.state.signalled}` : `${command} failed`;
      stderr.write(`cache-probe stopped at ${outcome.failed}: ${reason}; every probe file is restored (log: ${display(root, path.join(logRoot, `${outcome.failed}.log`))})\n`);
      return interrupt.state.signalled ? 130 : outcome.status;
    }
    // An unchanged tree ran twice: every unit both runs executed did the same
    // work in the same time, within the band (TH-HARNESS-REQ-879).
    const consistency = await unchangedConsistency({ outcomes: outcome.outcomes, violations: consistencyViolations, compare });
    if (consistency) {
      stdout.write(`[CACHE-PROBE] consistency=${consistency.broken ? "fail" : "pass"} units_compared=${consistency.compared} units_inconsistent=${consistency.broken}\n`);
      if (consistency.report) {
        stdout.write(formatExecutionComparison(consistency.report));
        stderr.write("cache-probe: an unchanged tree executed differently on its second run\n");
        return 1;
      }
    }
    return 0;
  } catch (error) {
    stderr.write(`cache-probe failed: ${error.message}\n`);
    if (error instanceof ProbeUsageError) stderr.write(`${usage}\n`);
    return 2;
  }
}

if (process.argv[1] && path.resolve(process.argv[1]) === fileURLToPath(import.meta.url)) {
  process.exitCode = await main();
}
