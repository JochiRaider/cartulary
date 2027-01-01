import assert from "node:assert/strict";
import { execFileSync, spawnSync } from "node:child_process";
import childProcess from "node:child_process";
import fs from "node:fs";
import { syncBuiltinESMExports } from "node:module";
import { tmpdir } from "node:os";
import path from "node:path";
import { fileURLToPath } from "node:url";
import { createRuntime } from "../runtime/session-client.mjs";
import { stopOwnedProcess } from "../runtime/owned-process.mjs";
import { workspaceLayout } from "../../workspace_layout.generated.mjs";
import validateHarnessCleanupDiagnostic from "../contract/generated/schema-validators/validateCartularyHarnessCleanupDiagnostic.cjs";

const scenarios = ["capture-limits", "capture-release", "overflow-unresolved", "descendant-exit", "pre-cancelled", "cancel", "retired-options", "unresolved-settlement", "allocation", "status", "second-open", "spawn", "spawn-sync", "tail-read", "read-and-cleanup", "cleanup-retry", "close", "parent-mode", "parent-symlink", "parent-owner", "file-mode", "file-symlink", "tail-limits", "component-length", "component-character", "snapshot-caller", "row-adapter", "registration-rejection", "registration-transport", "environment-signal", "environment-empty", "environment-identity", "environment-outcome"];

// Fault injection lives in isolated subprocesses; importing this case module is inert.
export function assertPrivateChildCaptureBoundary() {
  for (const scenario of scenarios) {
    assert.equal(execFileSync(process.execPath, [fileURLToPath(import.meta.url), scenario], {
      encoding: "utf8", timeout: 30_000,
    }), `${scenario}: pass\n`, scenario);
  }
}

async function exercise(scenario) {
  const fixture = fs.mkdtempSync(path.join(tmpdir(), "cartulary-capture-contract-"));
  let runtime, wrapperRuntime, primaryFailure, captureRecovery, rejectedRegistrationProof;
  const originals = new Map();
  const originalSpawnSync = childProcess.spawnSync;
  const patch = (name, implementation) => {
    if (!originals.has(name)) originals.set(name, fs[name]);
    fs[name] = implementation;
  };
  const restore = () => {
    for (const [name, implementation] of originals) fs[name] = implementation;
    childProcess.spawnSync = originalSpawnSync;
    syncBuiltinESMExports();
  };
  const descriptors = new Map();
  const originalOpen = fs.openSync;
  const originalClose = fs.closeSync;
  const originalRead = fs.readSync;
  const originalUnlink = fs.unlinkSync;
  const originalStat = fs.lstatSync;
  let injected = false;
  let cleanupInjected = false;
  try {
    const repoRoot = ["snapshot-caller", "row-adapter"].includes(scenario) ? path.resolve(import.meta.dirname, "../../..") : path.join(fixture, "repo");
    const runRoot = path.join(fixture, "results", "capture-contract");
    if (!["snapshot-caller", "row-adapter"].includes(scenario)) fs.mkdirSync(repoRoot, { mode: 0o700 });
    fs.mkdirSync(runRoot, { recursive: true, mode: 0o700 });
    runtime = createRuntime({ repoRoot, runRoot, runID: "capture-contract", scratchRoot: path.join(fixture, "scratch") });
    const parent = runtime.privatePath("child-captures");
    fs.writeFileSync(path.join(fixture, "protected"), "protected bytes", { mode: 0o600 });
    const options = { repoRoot, runRoot, cwd: repoRoot, env: {
      ...process.env,
      CARTULARY_HARNESS_RESOURCE_DEPENDENCIES: "[]",
      CARTULARY_HARNESS_SUITE_RUNTIME_ROOT: runtime.root,
      CARTULARY_HARNESS_SUITE_RUNTIME_LEASE_ID: runtime.leaseID,
      CARTULARY_HARNESS_SUITE_RUNTIME_RUN_ID: runtime.runID,
    } };
    if (scenario.startsWith("environment-")) childProcess.spawnSync = (command, args, settings) => {
      if (args?.[0] === "session" && JSON.parse(settings.input).operation === "producer_environment") {
        assert.equal(injected, false, "a failed transaction must never retry");
        injected = true;
        if (scenario === "environment-signal") return { status: null, signal: "SIGKILL", stdout: Buffer.from("private transport payload") };
        if (scenario === "environment-empty") return { status: 11, signal: null, stdout: Buffer.alloc(0) };
        const result = originalSpawnSync(command, args, settings);
        if (scenario === "environment-outcome") return { ...result, status: 11 };
        const reply = JSON.parse(result.stdout);
        reply.request_id = 2;
        return { ...result, stdout: Buffer.from(JSON.stringify(reply)) };
      }
      return originalSpawnSync(command, args, settings);
    };
    if (scenario.startsWith("registration-")) childProcess.spawnSync = (command, args, settings) => {
      if (args?.[0] === "session" && !injected) {
        const request = JSON.parse(settings.input);
        if (request.operation === "record" && request.resource.state === "acquired") {
          injected = true;
          rejectedRegistrationProof = request.resource.target;
          if (scenario === "registration-transport") return { status: null, signal: "SIGKILL", stdout: Buffer.alloc(0), error: Object.assign(new Error("private transport payload"), { code: "ETIMEDOUT" }) };
          return { status: 11, stdout: Buffer.from(JSON.stringify({ schema_id: request.schema_id, request_id: 1, operation: "record", ok: false, result: null,
            error: { reason: "io", errno: 13, process_id: 32101, proof_file: "environ" } })) };
        }
      }
      return originalSpawnSync(command, args, settings);
    };
    patch("openSync", (file, flags, ...rest) => {
      if (scenario === "second-open" && String(file).startsWith(parent) && path.basename(file) === "stderr" && flags & fs.constants.O_CREAT) {
        injected = true;
        throw Object.assign(new Error("injected second stream open with private path and payload"), { code: "private-payload-must-not-escape" });
      }
      const descriptor = originalOpen(file, flags, ...rest);
      if (String(file).startsWith(`${parent}/`)) descriptors.set(descriptor, String(file));
      return descriptor;
    });
    patch("closeSync", (descriptor) => {
      if (scenario === "close" && descriptors.has(descriptor) && !injected) {
        injected = true;
        throw new Error("injected descriptor close");
      }
      originalClose(descriptor);
      descriptors.delete(descriptor);
    });
    patch("readSync", (descriptor, ...args) => {
      if (["tail-read", "read-and-cleanup"].includes(scenario) && descriptors.get(descriptor)?.endsWith("/stderr")) {
        injected = true;
        throw new Error("injected tail read");
      }
      return originalRead(descriptor, ...args);
    });
    patch("unlinkSync", (file) => {
      if (["read-and-cleanup", "cleanup-retry", "capture-release"].includes(scenario) && String(file).startsWith(parent) && path.basename(file) === "stdout" && !cleanupInjected) {
        cleanupInjected = true;
        throw new Error("injected unlink");
      }
      return originalUnlink(file);
    });
    if (["component-length", "component-character"].includes(scenario)) patch("mkdtempSync", (prefix) => {
      const directory = `${prefix}${scenario === "component-length" ? "x".repeat(128) : "unsafe name"}`;
      fs.mkdirSync(directory, { mode: 0o700 });
      return directory;
    });
    if (scenario === "parent-mode") {
      fs.mkdirSync(parent, { mode: 0o755 });
      // This negative fixture must remain unsafe under a restrictive caller mask.
      fs.chmodSync(parent, 0o755);
    }
    if (scenario === "parent-symlink") fs.symlinkSync(repoRoot, parent);
    if (scenario === "parent-owner") patch("lstatSync", (file, ...args) => {
      const stat = originalStat(file, ...args);
      if (file === parent) stat.uid = process.getuid() + 1;
      return stat;
    });
    if (["file-mode", "file-symlink"].includes(scenario)) patch("lstatSync", (file, ...args) => {
      if (String(file).startsWith(parent) && path.basename(file) === "stdout" && !injected) {
        injected = true;
        if (scenario === "file-mode") fs.chmodSync(file, 0o644);
        else { originalUnlink(file); fs.symlinkSync(path.join(fixture, "protected"), file); }
      }
      return originalStat(file, ...args);
    });
    syncBuiltinESMExports();
    const { runPrivateCapturedProcess: capture } = await import("../runtime/private-child-process.mjs");
    const run = (source = 'process.stdout.write("output"); process.stderr.write("diagnostic");', extra = {}) =>
      capture(process.execPath, ["--eval", source], { ...options, dependencies: [], ...extra });
    if (scenario === "descendant-exit") {
      const pidFile = path.join(fixture, "descendant");
      const result = await capture("sh", ["-c", 'sleep 60 </dev/null >/dev/null 2>&1 & echo $! > "$1"; exit 17', "fixture", pidFile], { ...options, dependencies: [] });
      assert.equal(result.status, 17);
      assert.equal(result.signal, null);
      const pid = Number(fs.readFileSync(pidFile, "utf8").trim());
      try { assert.match(fs.readFileSync(`/proc/${pid}/stat`, "utf8").split(") ").at(-1), /^[ZX] /u); }
      catch (error) { if (error.code !== "ENOENT") throw error; }
      result.cleanup();
    } else if (scenario === "pre-cancelled") {
      const cancelled = new AbortController();
      cancelled.abort(new Error("private cancellation payload"));
      const marker = path.join(fixture, "unexpected-launch");
      await assert.rejects(run(`require('node:fs').writeFileSync(${JSON.stringify(marker)},'launched')`, { signal: cancelled.signal }), error => {
        assert.equal(error.failure_class, "interrupted");
        assert.equal(error.failure_reason, "cancelled_or_interrupted");
        assert.equal(error.processSettled, true);
        assert.ok(!error.message.includes("private cancellation payload"));
        return true;
      });
      assert.equal(fs.existsSync(marker), false);
    } else if (scenario === "cancel") {
      for (const external of [false, true]) {
        const cancelled = new AbortController();
        let proof;
        childProcess.spawnSync = (command, args, settings) => {
          const result = originalSpawnSync(command, args, settings);
          if (args?.[0] === "session" && result.status === 0) {
            const request = JSON.parse(settings.input);
            if (request.operation === "record" && request.resource.state === "acquired" && request.resource.kind === "helper_process") {
              proof = request.resource.target;
              // Cancel at the actual successful publication boundary; no
              // external child callback is needed to trigger this observation.
              if (external) cancelled.abort();
              else assert.equal(process.emit("SIGTERM"), true);
            }
          }
          return result;
        };
        syncBuiltinESMExports();
        const result = await run("setInterval(()=>{},1000)", external ? { signal: cancelled.signal } : {});
        assert.equal(result.status, null);
        assert.equal(result.signal, "SIGTERM");
        assert.throws(() => fs.readFileSync(`/proc/${proof.pid}/stat`), { code: "ENOENT" });
        result.cleanup();
      }
    } else if (scenario === "retired-options") {
      for (const extra of [{ detached: false }, { detached: true }, { onSpawn() { assert.fail("retired callback called"); } }, { onReady() { assert.fail("retired callback called"); } }]) {
        await assert.rejects(run(undefined, extra), error => error.failure_reason === "artifact_error" && error.processSettled === true);
      }
    } else if (["unresolved-settlement", "overflow-unresolved"].includes(scenario)) {
      const binary = path.join(fixture, "controller");
      const native = process.env.CARTULARY_HARNESS_RUNTIME_BIN || path.resolve(import.meta.dirname, "../../..", workspaceLayout.toolbin, "cartulary-harness");
      const workspace = new URL("../workspace/child-process.mjs", import.meta.url).href;
      fs.writeFileSync(binary, `#!${process.execPath}
import {spawn,spawnSync} from ${JSON.stringify(workspace)};
import {createInterface} from 'node:readline';import {writeSync} from 'node:fs';
const args=process.argv.slice(2);
if(args[0]!=="owned-command"){const result=spawnSync(${JSON.stringify(native)},args,{stdio:"inherit"});process.exit(result.status??12);}
const child=spawn(${JSON.stringify(native)},args,{stdio:["pipe","inherit","inherit","pipe"]});
process.stdin.pipe(child.stdin);child.stdin.on("error",()=>{});
createInterface({input:child.stdio[3]}).on("line",line=>{let event=JSON.parse(line);if(event.event==="settled") event={...(event.capture_failure ? {capture_failure:event.capture_failure}:{}),event:"failed",cause:"cleanup",diagnostic:{schema_id:"${validateHarnessCleanupDiagnostic.schemaID}",stage:"process_signal",cause:"io",errno:13}};writeSync(3,JSON.stringify(event)+String.fromCharCode(10));});
child.on("error",()=>process.exit(12));child.on("close",()=>process.exit(12));
`, { mode: 0o700 });
      const states = [];
      childProcess.spawnSync = (command, args, settings) => {
        const result = originalSpawnSync(command, args, settings);
        if (args?.[0] === "session") {
          const request = JSON.parse(settings.input);
          if (request.operation === "record" && request.resource.kind === "helper_process") {
            states.push(request.resource.state);
            if (request.resource.state === "acquired" && result.status === 0) {
              const proof = request.resource.target;
              captureRecovery = async () => {
                await stopOwnedProcess(proof, { environment: { ...options.env, ...runtime.producerEnvironment(),
                  CARTULARY_HARNESS_RUNTIME_BIN: native, CARTULARY_HARNESS_PHYSICAL_OUTPUT_ROOT: runRoot } });
                runtime.record({ kind: "helper_process", target: proof, state: "released" });
                captureRecovery = undefined;
              };
            }
          }
        }
        return result;
      };
      syncBuiltinESMExports();
      await assert.rejects(run(scenario === "overflow-unresolved" ? 'process.stdout.write("x".repeat(1025))' : undefined,
        { captureLimitBytes: 1024, env: { ...options.env, CARTULARY_HARNESS_RUNTIME_BIN: binary } }), error => {
        assert.equal(error.failure_reason, scenario === "overflow-unresolved" ? "artifact_error" : "cleanup_error");
        assert.equal(error.processSettled, false);
        if (scenario === "overflow-unresolved") {
          assert.match(error.message, /output_failure=limit/u);
          assert.equal(error.cleanupFailures[0].failure_reason, "cleanup_error");
        }
        return true;
      });
      assert.deepEqual(states, ["acquired"], "unresolved capture retired its process journal");
      const [directory] = fs.readdirSync(parent);
      assert.deepEqual(fs.readdirSync(path.join(parent, directory)).sort(), ["stderr", "stdout"]);
      assert.equal(fs.readFileSync(path.join(parent, directory, "stdout"), "utf8"), scenario === "overflow-unresolved" ? "x".repeat(1024) : "output");
      assert.equal(descriptors.size, 0, "parent duplicates leaked while private files remained owned");
    } else if (["capture-limits", "capture-release"].includes(scenario)) {
      if (scenario === "capture-limits") {
        for (const captureLimitBytes of [0, -1, 1.5, Infinity, "1024", 256 * 1024 * 1024 + 1]) {
          await assert.rejects(run(undefined, { captureLimitBytes }), error => error.failure_reason === "artifact_error" && error.processSettled === true);
        }
        const exact = await run('process.stdout.write("x".repeat(1024));process.stderr.write("y".repeat(1024))', { captureLimitBytes: 2048, tailBytes: 1024 });
        assert.equal(exact.status, 0);
        assert.equal(exact.stdout, "x".repeat(1024)); assert.equal(exact.stderr, "y".repeat(1024));
        assert.equal(fs.statSync(exact.stdoutPath).size + fs.statSync(exact.stderrPath).size, 2048);
        exact.cleanup(); exact.cleanup();
      }
      await assert.rejects(run('process.stdout.write("x".repeat(2049))', { captureLimitBytes: 2048 }), error => {
        assert.equal(error.failure_reason, "artifact_error");
        assert.equal(error.processSettled, true);
        assert.match(error.message, /output_failure=limit/u);
        if (scenario === "capture-release") {
          assert.ok(cleanupInjected);
          assert.match(error.message, /cleanup_error during release/u);
          const [directory] = fs.readdirSync(parent);
          assert.deepEqual(fs.readdirSync(path.join(parent, directory)), ["stdout"]);
          assert.equal(fs.statSync(path.join(parent, directory, "stdout")).size, 2048);
        }
        return true;
      });
    } else if (scenario === "allocation") {
      // Semantic names are the caller's own metadata. Allocation must not depend
      // on their length or uniqueness, so every name runs twice at once and one
      // is longer than an allocation name may be. The names are this case's own,
      // so no other owner's catalog decides how many captures it allocates.
      const names = [
        "module.sample.measurement.grid_scroll.small",
        "module.sample.measurement.grid_scroll.large",
        "module.sample.measurement.window_change",
        `module.sample.measurement.${"long_semantic_name.".repeat(8)}end`,
      ];
      assert.ok(names.some((name) => name.length > 128));
      const labels = [...names, ...names];
      const settled = await Promise.allSettled(labels.map((label) => run("process.stdout.write(process.env.SEMANTIC_LABEL)", { env: { ...options.env, SEMANTIC_LABEL: label } })));
      const failures = settled.filter((result) => result.status === "rejected").map((result) => result.reason);
      if (failures.length) throw new AggregateError(failures, "capture fixture acquisition failed");
      const results = settled.map((result) => result.value);
      assert.equal(new Set(results.map((result) => result.stdoutPath)).size, labels.length);
      for (const [index, result] of results.entries()) {
        assert.equal(result.stdout, labels[index]);
        assert.equal(result.status, 0);
        assert.equal(result.signal, null);
        const directory = path.dirname(result.stdoutPath);
        assert.match(path.basename(directory), /^capture-[A-Za-z0-9_.-]+$/u);
        assert.ok(path.basename(directory).length <= 128);
        assert.equal(fs.lstatSync(directory).mode & 0o777, 0o700);
        for (const file of [result.stdoutPath, result.stderrPath]) assert.equal(fs.lstatSync(file).mode & 0o777, 0o600);
        result.cleanup();
        result.cleanup();
        assert.ok(!fs.existsSync(directory));
      }
      const again = await run();
      assert.ok(!results.some((result) => result.stdoutPath === again.stdoutPath));
      again.cleanup();
    } else if (scenario === "status") {
      const result = await run('process.stdout.write("x".repeat(8192)); process.stderr.write("y".repeat(8192)); process.exitCode = 7;', { tailBytes: 1024 });
      assert.equal(result.status, 7);
      assert.equal(result.stdout, "x".repeat(1024));
      assert.equal(result.stderr, "y".repeat(1024));
      result.cleanup();
      const signal = await run('process.kill(process.pid, "SIGTERM")');
      assert.equal(signal.status, null);
      assert.equal(signal.signal, "SIGTERM");
      signal.cleanup();
    } else if (scenario === "cleanup-retry") {
      const result = await run();
      assert.throws(() => result.cleanup(), { failure_reason: "cleanup_error" });
      assert.ok(!fs.existsSync(result.stderrPath), "remaining release attempted after first unlink failure");
      assert.ok(fs.existsSync(result.stdoutPath));
      result.cleanup();
      result.cleanup();
    } else if (["snapshot-caller", "row-adapter"].includes(scenario)) {
      const root = path.resolve(import.meta.dirname, "../../..");
      const preload = path.join(fixture, "capture-fault.mjs");
      fs.writeFileSync(preload, `
        import fs from "node:fs";
        import { syncBuiltinESMExports } from "node:module";
        const unlink = fs.unlinkSync;
        const open = fs.openSync;
        const mkdtemp = fs.mkdtempSync;
        fs.mkdtempSync = (prefix, ...args) => {
          const directory = mkdtemp(prefix, ...args);
          if (String(prefix).includes("/child-captures/")) fs.writeFileSync(${JSON.stringify(path.join(fixture, "capture-allocation.json"))}, JSON.stringify(directory), { mode: 0o600 });
          return directory;
        };
        const capturedOutput = (file) => String(file).includes("/child-captures/") && String(file).endsWith("/stdout");
        fs.unlinkSync = (file) => {
          if (capturedOutput(file)) throw new Error("injected caller cleanup failure");
          return unlink(file);
        };
        if (${JSON.stringify(scenario)} === "row-adapter") fs.openSync = (file, flags, ...args) => {
          if (capturedOutput(file) && (flags & fs.constants.O_CREAT) === 0) throw new Error("injected caller read failure");
          return open(file, flags, ...args);
        };
        syncBuiltinESMExports();
      `, { mode: 0o600 });
      const environment = { ...process.env };
      for (const key of Object.keys(environment)) {
        if (key.startsWith("CARTULARY_") || key === "TASK_SURFACE_MANIFEST") delete environment[key];
      }
      Object.assign(environment, {
        NODE_OPTIONS: `--import=${preload}`,
        CARTULARY_TEST_RESULTS_DIR: path.dirname(runRoot),
        CARTULARY_TEST_RUN_ID: runtime.runID,
        CARTULARY_HARNESS_RESOURCE_DEPENDENCIES: "[]",
    CARTULARY_HARNESS_SUITE_RUNTIME_ROOT: runtime.root,
        CARTULARY_HARNESS_SUITE_RUNTIME_LEASE_ID: runtime.leaseID,
        CARTULARY_HARNESS_SUITE_RUNTIME_RUN_ID: runtime.runID,
      });
      const execute = (args,extra={},input=undefined) => {
        const result=spawnSync(process.execPath,args,{cwd:root,env:{...environment,...extra},input,encoding:"utf8",timeout:10000,maxBuffer:1048576});
        assert.equal(result.error,undefined);return {...result,exit_code:result.status};
      };
      if (scenario === "snapshot-caller") {
        const { loadPerformanceFixtureSnapshotRegistry, snapshotKey } = await import("../performance-fixture/index.mjs");
        const profile = loadPerformanceFixtureSnapshotRegistry(root).profiles.get("timeline_large_grid_snapshot_v2");
        const migrationDigest = "a".repeat(64);
        const key = snapshotKey(profile, migrationDigest);
        const executable = path.join(fixture, "fixture-builder");
        for (const status of [0, 7]) {
          fs.writeFileSync(executable, `#!${process.execPath}\nif (${status} !== 0) process.stderr.write("fixture primary failure\\n"); process.exitCode = ${status};\n`, { mode: 0o700 });
          const outcome = await execute(["tools/harness/performance-fixture/snapshot-builder-cli.mjs", "--fixture-profile", profile.fixture_profile_id, "--snapshot-key", key], {
            CARTULARY_TEST_SERVICES_BIN: executable,
            CARTULARY_FIXTURE_MIGRATION_DIGEST: migrationDigest,
            CARTULARY_FIXTURE_SNAPSHOT_BUILDER_UNIT_ID: "fixture-builder-contract",
          });
          assert.equal(outcome.exit_code, status === 0 ? 12 : 1, JSON.stringify(outcome));
          assert.ok(outcome.stderr.includes("cleanup_error"), "secondary cleanup failure stays visible");
          if (status === 0) assert.match(outcome.stderr,/failure_reason=cleanup_error/u);
          else {
            assert.ok(outcome.stderr.includes("fixture primary failure"));
          }
          assert.ok(!outcome.stderr.includes(runtime.root));
        }
        for (const directory of fs.readdirSync(parent)) assert.deepEqual(fs.readdirSync(path.join(parent, directory)), ["stdout"]);
      } else {
        const wrapperResults = path.join(fixture, "wrapper-results");
        const wrapperRun = path.join(wrapperResults, "wrapper-run");
        fs.mkdirSync(wrapperRun, { recursive: true, mode: 0o700 });
        wrapperRuntime = createRuntime({ repoRoot: root, runRoot: wrapperRun, runID: "wrapper-run", scratchRoot: path.join(fixture, "scratch") });
        const rowID = "package.protocol_ts.boundary_support.browser_bundle_excludes_protected_audit_and_revi_13733d4a6b";
        // The row runner takes its unit's row bindings on standard input.
        const outcome = await execute(["tools/harness/execution/runners/row-runner-cli.mjs"], {
          CARTULARY_TEST_RESULTS_DIR: wrapperResults,
          CARTULARY_TEST_RUN_ID: "wrapper-run",
          CARTULARY_TEST_TARGET: "harness.protocol_ts_browser_artifact_reachability",
          CARTULARY_HARNESS_SUITE_RUNTIME_ROOT: wrapperRuntime.root,
          CARTULARY_HARNESS_SUITE_RUNTIME_LEASE_ID: wrapperRuntime.leaseID,
          CARTULARY_HARNESS_SUITE_RUNTIME_RUN_ID: wrapperRuntime.runID,
          CARTULARY_OUTPUT_MODE: "summary",
        }, JSON.stringify({ rows: [{ row_id: rowID, runner: "shell", selectors: ["harness.protocol_ts_browser_artifact_reachability"] }] }));
        assert.equal(outcome.exit_code, 11, JSON.stringify(outcome));
        assert.match(outcome.stderr, /cleanup_error/u, "row adapter retains the bounded secondary release failure");
        assert.ok(!outcome.stderr.includes(fixture));
        const allocation = JSON.parse(fs.readFileSync(path.join(fixture, "capture-allocation.json"), "utf8"));
        assert.ok(fs.existsSync(allocation), "borrowed runtime remains owned by its caller after capture cleanup fails");
        assert.ok(allocation.startsWith(`${wrapperRuntime.root}${path.sep}`));

      }
    } else if (scenario === "tail-limits") {
      for (const tailBytes of [0, 1023, 1024 * 1024 + 1, Infinity]) await assert.rejects(run(undefined, { tailBytes }), { failure_reason: "artifact_error" });
      const result = await run(undefined, { tailBytes: 1024 * 1024 });
      result.cleanup();
    } else {
      const invocation = scenario === "spawn" ? capture(path.join(fixture, "absent"), [], options)
        : scenario === "spawn-sync" ? capture(null, [], options) : run(scenario.startsWith("registration-") ? "setInterval(()=>{},1000)" : undefined);
      await assert.rejects(invocation, (error) => {
        assert.equal(error.failure_reason, "artifact_error");
        assert.ok(!error.message.includes(runtime.root));
        assert.ok(!error.message.includes("private-payload-must-not-escape"));
        if (scenario === "second-open") assert.match(error.message, /stage=stderr_open, code=unclassified/u);
        if (["tail-read", "read-and-cleanup"].includes(scenario)) assert.match(error.message, /stage=stderr_read, code=unclassified/u);
        if (scenario === "spawn") assert.match(error.message, /stage=completion, code=ENOENT/u);
        if (scenario.startsWith("registration-")) {
          assert.ok(injected);
          assert.ok(rejectedRegistrationProof);
          assert.throws(() => fs.readFileSync(`/proc/${rejectedRegistrationProof.pid}/stat`), { code: "ENOENT" }, "failed runtime publication returned before native reaping");
          assert.ok(!error.message.includes("32101") && !error.message.includes("environ") && !error.message.includes("private transport payload"));
          assert.match(error.message, scenario === "registration-transport"
            ? /stage=process_registration, code=ETIMEDOUT, native=transport, errno=none/u
            : /stage=process_registration, code=unclassified, native=io, errno=13/u);
        }
        if (scenario.startsWith("environment-")) {
          assert.ok(injected);
          assert.match(error.message, /stage=child_environment, code=unclassified, native=transport/u);
          assert.ok(!error.message.includes("private transport payload"));
          const expected = {
            "environment-signal": "transport_phase=decode, transport_status=none, transport_signal=SIGKILL",
            "environment-empty": "transport_phase=decode, transport_status=11, transport_signal=none",
            "environment-identity": "transport_phase=identity, transport_status=0, transport_signal=none",
            "environment-outcome": "transport_phase=outcome, transport_status=11, transport_signal=none",
          };
          assert.ok(error.message.includes(expected[scenario]), error.message);
        }
        if (scenario === "read-and-cleanup") assert.ok(error.cause.errors.some((cause) => cause.failure_reason === "cleanup_error"));
        return true;
      });
      if (scenario === "parent-mode") assert.equal(fs.lstatSync(parent).mode & 0o777, 0o755, "unsafe mode must not be repaired");
      if (["second-open", "tail-read", "read-and-cleanup", "close", "file-mode", "file-symlink"].includes(scenario)) assert.ok(injected);
    }
    assert.equal(descriptors.size, 0, "all acquired descriptors closed");
    if (fs.existsSync(parent) && !["parent-symlink", "read-and-cleanup", "snapshot-caller", "row-adapter", "unresolved-settlement", "overflow-unresolved", "capture-release"].includes(scenario)) assert.deepEqual(fs.readdirSync(parent), []);
    if (scenario === "read-and-cleanup") {
      const [directory] = fs.readdirSync(parent);
      assert.deepEqual(fs.readdirSync(path.join(parent, directory)), ["stdout"], "only the failed release remains for suite cleanup");
    }
    assert.equal(fs.readFileSync(path.join(fixture, "protected"), "utf8"), "protected bytes");
    assert.ok(fs.existsSync(runtime.root), "capture must not remove borrowed suite root");
    assert.deepEqual(fs.readdirSync(runRoot), [], "raw output and private paths are never retained");
  } catch (error) { primaryFailure = error; throw error; }
  finally {
    const failures = [];
    try { restore(); } catch (error) { failures.push(error); }
    try { await captureRecovery?.(); } catch (error) { failures.push(error); }
    for (const descriptor of descriptors.keys()) {
      try { originalClose(descriptor); } catch (error) { if (error.code !== "EBADF") failures.push(error); }
    }
    for (const owned of [wrapperRuntime, runtime]) {
      if (!owned) continue;
      try { owned.close(); assert.ok(!fs.existsSync(owned.root)); }
      catch (error) { failures.push(error); }
    }
    if (!failures.length) {
      try { fs.rmSync(fixture, { recursive: true, force: true }); } catch (error) { failures.push(error); }
    }
    if (failures.length) throw new AggregateError([...(primaryFailure ? [primaryFailure] : []), ...failures], "capture fixture cleanup failed");
  }
}

if (process.argv[1] && path.resolve(process.argv[1]) === fileURLToPath(import.meta.url)) {
  const scenario = process.argv[2];
  assert.ok(scenarios.includes(scenario));
  await exercise(scenario);
  process.stdout.write(`${scenario}: pass\n`);
}
