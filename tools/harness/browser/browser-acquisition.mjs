import { workspaceLayout } from "../../workspace_layout.generated.mjs";
import { childEnvironment } from "../runtime/child-environment.mjs";
import { spawn, spawnSync } from "../workspace/child-process.mjs";
import { createHash, randomUUID } from "node:crypto";
import { existsSync, mkdirSync, readdirSync } from "node:fs";
import path from "node:path";
import { fileURLToPath } from "node:url";
import { createSecureWriteStream } from "../contract/artifact-writer.mjs";
import { assertSchema } from "../contract/schema-validation.mjs";
import validateAcquisition from "../contract/generated/schema-validators/validateCartularyBrowserAcquisition.cjs";
import validateSuiteLease from "../contract/generated/schema-validators/validateCartularyTestServicesLease.cjs";
import validateRuntimeOwner from "../contract/generated/schema-validators/validateCartularyHarnessSuiteRuntimeOwner.cjs";
import { parseStrictJSON } from "../contract/strict-json.mjs";
import { CommandFailure, publishCommandFailure, readCommandFailure } from "../runtime/command-failure.mjs";
import { drainOwnedProcess, inspectOwnedProcess, ownedProcess, stopOwnedProcess } from "../runtime/owned-process.mjs";
import { parseCleanupDiagnostic, withCleanupDiagnostic } from "../runtime/cleanup-diagnostic.mjs";
import { atomicLocalFile, privateDirectory, removePrivateFile, removePrivateTree, readImmutableLocalFile, readReplacedLocalFile } from "../runtime/secure-local-files.mjs";
import { borrowRuntime, runtimeEnvironment, runtimeHandleEnvironment } from "../runtime/session-client.mjs";
import { suiteAttachmentEnvironment } from "../services/suite-attachment.mjs";
import { retainServerGeneration } from "./server-log-retention.mjs";
import { runContextEnvironment } from "../contract/run-context.mjs";

const schemaID = validateAcquisition.schemaID;
const bytes = (value) => `${JSON.stringify(value)}\n`;
const digest = (value) => createHash("sha256").update(value).digest("hex");
const read = (file) => parseStrictJSON(readImmutableLocalFile(file, { maximum: 1048576 }).toString());
const invalid = (cause) => new CommandFailure("invalid browser acquisition ownership", { failure_class: "artifact", failure_reason: "artifact_error" }, { cause });

function inside(parent, child) {
  const relative = path.relative(parent, child);
  if (!relative || relative.startsWith("..") || path.isAbsolute(relative)) throw invalid();
}

function suiteProof(bytes, runID) {
  try {
    const suite = parseStrictJSON(bytes.toString());
    assertSchema(validateSuiteLease, suite);
    if (suite.run_id !== runID || !path.isAbsolute(suite.result_root) ||
        suite.run_root !== path.join(suite.result_root, suite.run_id)) throw invalid();
    return suite;
  } catch (cause) { throw invalid(cause); }
}

// The immutable attempt precedes launch. Independent resource records avoid a
// shared read/modify/write journal between the producer and detached services.
export function createBrowserAcquisition({ runtime, sessionRoot, leaseFile, suiteLease }) {
  inside(runtime.root, sessionRoot);
  inside(sessionRoot, leaseFile);
  inside(runtime.root, suiteLease);
  const suiteBytes = readReplacedLocalFile(suiteLease, { maximum: 1048576 });
  const suite = suiteProof(suiteBytes, runtime.runID);
  const file = path.join(sessionRoot, "acquisition", "owner.json");
  const value = { schema_id: schemaID, attempt_id: randomUUID(), run_id: runtime.runID,
    runtime_lease_id: runtime.leaseID, runtime_root: runtime.root, session_root: sessionRoot,
    ready_lease: leaseFile, suite_lease: suiteLease, suite_digest: digest(suiteBytes), suite_id: suite.suite_id };
  assertSchema(validateAcquisition, value);
  const dependencies = [suiteLease];
  runtime.record({ kind: "browser_stack", target: file, state: "pending", recovery_files: dependencies });
  atomicLocalFile(file, bytes(value));
  return file;
}

export function readBrowserAcquisition(file, runtime) {
  try {
    const value = read(file);
    assertSchema(validateAcquisition, value);
    if (path.resolve(file) !== path.join(value.session_root, "acquisition", "owner.json")) throw invalid();
    inside(value.runtime_root, value.session_root);
    inside(value.session_root, value.ready_lease);
    inside(value.runtime_root, value.suite_lease);
    const owner = read(path.join(value.runtime_root, "runtime-owner.json"));
    assertSchema(validateRuntimeOwner, owner);
    if (owner.repository !== path.resolve(import.meta.dirname, "../../..")) throw invalid();
    if (owner.run_id !== value.run_id || owner.lease_id !== value.runtime_lease_id ||
        (runtime && (runtime.root !== value.runtime_root || runtime.runID !== value.run_id || runtime.leaseID !== value.runtime_lease_id))) throw invalid();
    return value;
  } catch (cause) { throw invalid(cause); }
}

// objectStoreBinding is the browser group's object-store fixture binding
// (internal/testutil/s3test fixtureInputKeys) that retirement forwards to the
// cleanup child; the binding's suite hash covers every one of these names.
const objectStoreBinding = ["CARTULARY_S3TEST_ENDPOINT", "CARTULARY_S3TEST_ACCESS_KEY_ID", "CARTULARY_S3TEST_SECRET_ACCESS_KEY",
  "CARTULARY_S3TEST_SECURE", "CARTULARY_S3TEST_PROBE_BUCKET", "CARTULARY_HARNESS_SERVICE_DEPENDENCIES",
  "CARTULARY_TEST_SERVICES_LIFECYCLE_MODE", "CARTULARY_TEST_SERVICES_PERSISTENT_BORROWER"];
// postgresBinding is the suite's Postgres administration connection. Retiring
// a performance fixture clone revokes the clone's sessions, proves that no
// connection remains and drops the clone through it
// (internal/testutil/performancefixturelifecycle CleanupLease); an ordinary
// fixture's database goes with its suite and reads none of it.
const postgresBinding = ["CARTULARY_PGTEST_ADMIN_DSN"];

function resourceFile(file, name) { return path.join(path.dirname(file), name); }

function declareRecoveryFiles(file, files, environment = process.env) {
  const owner = readBrowserAcquisition(file);
  const suite = suiteProof(readReplacedLocalFile(owner.suite_lease, { maximum: 1048576 }), owner.run_id);
  const runtime = borrowRuntime({ repoRoot: path.resolve(import.meta.dirname, "../../.."), runRoot: suite.run_root,
    environment: childEnvironment(environment, { pass: runtimeEnvironment,
      set: runtimeHandleEnvironment({ root: owner.runtime_root, leaseID: owner.runtime_lease_id, runID: owner.run_id }) }) });
  runtime.record({ kind: "browser_stack", target: file, state: "pending", recovery_files: [owner.suite_lease, ...files] });
  runtime.close();
}
function receipt(file) {
  try {
    const result = read(resourceFile(file, "settlement.json"));
    const owner = readBrowserAcquisition(file);
    if (Object.keys(result).sort().join(",") !== "attempt_id,state" || result.attempt_id !== owner.attempt_id || result.state !== "released") throw invalid();
    return result;
  } catch (error) { if (error.code === "ENOENT") return null; throw error; }
}

function writeResource(file, name, resource, { duringStop = false, environment = process.env } = {}) {
  const owner = readBrowserAcquisition(file);
  if (receipt(file) || (!duringStop && stopping(file))) throw invalid();
  const value = { attempt_id: owner.attempt_id, ...resource };
  declareRecoveryFiles(file, [resourceFile(file, name)], environment);
  try { atomicLocalFile(resourceFile(file, name), bytes(value)); }
  catch (error) {
    if (error.code !== "EEXIST" || bytes(read(resourceFile(file, name))) !== bytes(value)) throw error;
  }
}

const uuid = /^[0-9a-f]{8}-[0-9a-f]{4}-4[0-9a-f]{3}-[89ab][0-9a-f]{3}-[0-9a-f]{12}$/u;
const roles = ["producer", "backend", "frontend"];
function stopping(file) {
  try {
    const value = read(resourceFile(file, "stopping.json"));
    if (Object.keys(value).join(",") !== "attempt_id" || value.attempt_id !== readBrowserAcquisition(file).attempt_id) throw invalid();
    return true;
  } catch (error) { if (error.code === "ENOENT") return false; throw error; }
}
function launchRecord(file, launchID) {
  try {
    const owner = readBrowserAcquisition(file);
    if (!uuid.test(launchID)) throw invalid();
    const value = read(resourceFile(file, `launch-${launchID}.json`));
    if (Object.keys(value).sort().join(",") !== "attempt_id,launch_id,role" ||
        value.attempt_id !== owner.attempt_id || value.launch_id !== launchID || !roles.includes(value.role)) throw invalid();
    return value;
  } catch (cause) { throw invalid(cause); }
}
export function createAcquisitionLaunch(file, role) {
  if (!roles.includes(role)) throw invalid();
  const launchID = randomUUID();
  writeResource(file, `launch-${launchID}.json`, { launch_id: launchID, role });
  return launchID;
}
// The creator proves no child was created, or the physical owner proves the
// exact group settled. This durable acknowledgement retires process authority;
// recovery never infers it from leader exit or an absent PID journal.
export function closeAcquisitionLaunch(file, launchID, environment = process.env) {
  launchRecord(file, launchID);
  if (receipt(file)) return;
  writeResource(file, `closed-${launchID}.json`, { launch_id: launchID }, { duringStop: true, environment });
}
export function recordAcquisitionProcess(file, launchID, pid = process.pid) {
  const { role } = launchRecord(file, launchID);
  if (resources(file).closed.has(launchID)) throw invalid();
  const proof = ownedProcess(pid);
  writeResource(file, `process-${launchID}-${pid}.json`, { launch_id: launchID, role, proof }, { duringStop: true });
  return proof;
}

export function reserveAcquisitionPort(file, directory, pid) {
  // Publish intent first. Interruption between mkdir and the marker is an
  // unresolved reservation, never permission to infer absence or delete it.
  const journal = resourceFile(file, `port-${digest(directory)}.json`);
  const prior = existsSync(journal);
  writeResource(file, `port-${digest(directory)}.json`, { directory });
  const outcome = resources(file).portOutcomes.get(directory);
  if (outcome === "declined") return false;
  if (outcome === "released") throw invalid();
  if (prior) {
    const marker = read(path.join(directory, "acquisition.json"));
    if (Object.keys(marker).join(",") !== "attempt_id" || marker.attempt_id !== readBrowserAcquisition(file).attempt_id) throw invalid();
    return true;
  }
  try { mkdirSync(directory, { mode: 0o700 }); }
  catch (error) {
    if (error.code !== "EEXIST") throw error;
    writeResource(file, `port-outcome-${digest(directory)}.json`, { directory, state: "declined" });
    return false;
  }
  const owner = readBrowserAcquisition(file);
  atomicLocalFile(path.join(directory, "acquisition.json"), bytes({ attempt_id: owner.attempt_id }));
  atomicLocalFile(path.join(directory, "pid"), `${pid}\n`);
  return true;
}

function resources(file) {
  const owner = readBrowserAcquisition(file);
  const names = readdirSync(path.dirname(file));
  if (names.length > 256) throw invalid();
  const result = { launches: [], closed: new Set(), processes: [], ports: [], portOutcomes: new Map() };
  for (const name of names) {
    if (name === "owner.json" || name === "settlement.json" || name === "stopping.json" || name.startsWith(".publishing-")) continue;
    const value = read(resourceFile(file, name));
    if (value.attempt_id !== owner.attempt_id) throw invalid();
    if (name.startsWith("launch-")) {
      const launch = launchRecord(file, value.launch_id);
      if (name !== `launch-${launch.launch_id}.json`) throw invalid();
      result.launches.push(launch);
    } else if (name.startsWith("closed-")) {
      launchRecord(file, value.launch_id);
      if (Object.keys(value).sort().join(",") !== "attempt_id,launch_id" || name !== `closed-${value.launch_id}.json`) throw invalid();
      result.closed.add(value.launch_id);
    } else if (name.startsWith("process-")) {
      const p = value.proof;
      if (Object.keys(value).sort().join(",") !== "attempt_id,launch_id,proof,role" || launchRecord(file, value.launch_id).role !== value.role ||
          !p || Object.keys(p).sort().join(",") !== "boot,group,pgid,pid,sid,start" || !Number.isSafeInteger(p.pid) || p.pid < 2 ||
          typeof p.boot !== "string" || !Number.isSafeInteger(p.pgid) || p.pgid < 1 || !Number.isSafeInteger(p.sid) || p.sid < 1 || typeof p.group !== "boolean" || !/^\d+$/u.test(p.start) || name !== `process-${value.launch_id}-${p.pid}.json`) throw invalid();
      result.processes.push(value);
    } else if (name.startsWith("port-outcome-")) {
      if (Object.keys(value).sort().join(",") !== "attempt_id,directory,state" || typeof value.directory !== "string" ||
          !path.isAbsolute(value.directory) || name !== `port-outcome-${digest(value.directory)}.json` ||
          !["declined", "released"].includes(value.state)) throw invalid();
      result.portOutcomes.set(value.directory, value.state);
    } else if (name.startsWith("port-")) {
      if (Object.keys(value).sort().join(",") !== "attempt_id,directory" || typeof value.directory !== "string" ||
          !path.isAbsolute(value.directory) || name !== `port-${digest(value.directory)}.json`) throw invalid();
      result.ports.push(value);
    } else throw invalid();
  }
  for (const directory of result.portOutcomes.keys()) {
    if (!result.ports.some((port) => port.directory === directory)) throw invalid();
  }
  result.ports = result.ports.filter(({ directory }) => !result.portOutcomes.has(directory));
  if (new Set(result.processes.map((entry) => entry.launch_id)).size !== result.processes.length) throw invalid();
  return result;
}

export async function stopAcquisitionProcesses(file, { producerActive = false, stop = stopOwnedProcess, environment = process.env } = {}) {
  // Stopping fences new launches. First stop the producer, then rescan because
  // a child can publish its exact identity while its creator is being reaped.
  for (let pass = 0; pass < 4; pass++) {
    const records = resources(file);
    const pending = records.processes.filter((entry) => !(producerActive && entry.role === "producer") &&
      !records.closed.has(entry.launch_id)).sort((a, b) => Number(b.role === "producer") - Number(a.role === "producer"));
    if (pending.length) {
      const failures = [];
      for (const entry of pending) {
        try { await stop(entry.proof, { environment }); }
        catch (error) { failures.push(withCleanupDiagnostic(error, "browser_settlement")); continue; }
        try { closeAcquisitionLaunch(file, entry.launch_id, environment); }
        catch (error) { failures.push(withCleanupDiagnostic(error, "browser_acknowledgement")); }
      }
      if (failures.length) throw new AggregateError(failures, "browser process cleanup failed");
      continue;
    }
    if (records.launches.some((entry) => !records.closed.has(entry.launch_id) &&
        !records.processes.some((p) => p.launch_id === entry.launch_id))) {
      throw new CommandFailure("browser process launch has unresolved ownership", { failure_class: "harness", failure_reason: "cleanup_error" });
    }
    return;
  }
  throw new CommandFailure("browser processes did not settle", { failure_class: "harness", failure_reason: "cleanup_error" });
}

// A reset selects only a service already bound to this acquisition. Native
// settlement, not a shell's leader/listener observation, retires its authority.
export async function settleAcquisitionService(file, pid, { stop = stopOwnedProcess, environment = process.env } = {}) {
  if (!Number.isSafeInteger(pid) || pid < 2) throw invalid();
  const records = resources(file);
  const matches = records.processes.filter((entry) => entry.role !== "producer" && entry.proof.pid === pid && !records.closed.has(entry.launch_id));
  if (matches.length !== 1) throw invalid();
  await stop(matches[0].proof, { environment });
  closeAcquisitionLaunch(file, matches[0].launch_id, environment);
}

export async function drainAcquisitionService(file, pid, { timeoutMS, drain = drainOwnedProcess, environment = process.env } = {}) {
  if (!Number.isSafeInteger(pid) || pid < 2 || !Number.isSafeInteger(timeoutMS) || timeoutMS < 1 || timeoutMS > 86_400_000) throw invalid();
  const records = resources(file);
  const matches = records.processes.filter(entry => entry.proof.pid === pid && !records.closed.has(entry.launch_id));
  if (matches.length !== 1 || matches[0].role !== "backend") throw invalid();
  await drain(matches[0].proof, { timeoutMS, environment });
  closeAcquisitionLaunch(file, matches[0].launch_id, environment);
}

export async function acquisitionServiceRunning(file, pid, { inspect = inspectOwnedProcess, environment = process.env } = {}) {
  if (!Number.isSafeInteger(pid) || pid < 2) throw invalid();
  const records = resources(file);
  const matches = records.processes.filter(entry => entry.role !== "producer" && entry.proof.pid === pid);
  if (matches.length !== 1) throw invalid();
  if (records.closed.has(matches[0].launch_id)) return false;
  return inspect(matches[0].proof, { environment });
}

export function releaseAcquisitionPorts(file, environment = process.env) {
  const owner = readBrowserAcquisition(file);
  const failures = [];
  for (const { directory } of resources(file).ports) {
    try {
      const marker = read(path.join(directory, "acquisition.json"));
      if (Object.keys(marker).join(",") !== "attempt_id" || marker.attempt_id !== owner.attempt_id) throw invalid();
      removePrivateTree(directory);
      writeResource(file, `port-outcome-${digest(directory)}.json`, { directory, state: "released" }, { duringStop: true, environment });
    } catch (error) { failures.push(error); }
  }
  if (failures.length) throw new AggregateError(failures, "browser port cleanup failed");
}

export function acknowledgeBrowserSettlement(file, environment = process.env) {
  const owner = readBrowserAcquisition(file);
  if (!receipt(file)) try {
    declareRecoveryFiles(file, [resourceFile(file, "settlement.json")], environment);
    atomicLocalFile(resourceFile(file, "settlement.json"), bytes({ attempt_id: owner.attempt_id, state: "released" }));
  } catch (error) { if (error.code !== "EEXIST" || !receipt(file)) throw error; }
}

// Only the native dependency evaluator supplies these physical parent leases.
// The browser binding must be exactly their union; a merely reachable endpoint
// or a borrowed service never grants terminal destruction authority.
function validateOwnedServiceRetirement(owner, binding, files) {
  if (files.length < 1 || files.length > 2 || new Set(files).size !== files.length) throw invalid();
  const physical = new Map();
  for (const file of files) {
    inside(owner.runtime_root, file);
    const parent = suiteProof(readReplacedLocalFile(file, { maximum: 1048576 }), owner.run_id);
    if (parent.mode !== "owned" || parent.ownership_mode !== "owned" || parent.cleanup_state !== "not_started" || parent.run_root !== binding.run_root) throw invalid();
    for (const resource of parent.resources) {
      if (resource.kind !== "container" || !resource.container_id || !["postgres", "object_store"].includes(resource.service) ||
          resource.labels["cartulary.test-services.managed"] !== "true" || resource.labels["cartulary.test-services.run-id"] !== owner.run_id ||
          resource.labels["cartulary.test-services.suite-id"] !== parent.suite_id || resource.labels["cartulary.test-services.service"] !== resource.service ||
          physical.has(resource.service)) throw invalid();
      physical.set(resource.service, resource);
    }
  }
  if (physical.size !== 2 || binding.resources.length !== 2) throw invalid();
  const seen = new Set();
  for (const resource of binding.resources) {
    const parent = physical.get(resource.service);
    if (!parent || seen.has(resource.service) || resource.kind !== parent.kind || resource.container_id !== parent.container_id ||
        resource.image !== parent.image || Object.entries(parent.labels).some(([key, value]) => resource.labels[key] !== value) ||
        Object.keys(resource.labels).length !== Object.keys(parent.labels).length) throw invalid();
    seen.add(resource.service);
  }
}

// Service data remains owned by the exact managed suite, including allocations
// interrupted before fixture metadata publication. Releasing this dependent
// permits that suite's existing ledger/container finalizer to run; it never
// deletes or reconstructs database/bucket identities here.
async function settle({ file, runtime, root, environment = {}, producerActive = false, recovery = false, recoveryResultsRoot, ownedServices = [],
  stop = stopOwnedProcess, run = spawnSync } = {}) {
  let stage = "recovery_proof";
  try {
    const owner = readBrowserAcquisition(file, runtime);
    if (receipt(file)) return { state: "released" };
    const suiteBytes = readReplacedLocalFile(owner.suite_lease, { maximum: 1048576 });
    if (digest(suiteBytes) !== owner.suite_digest) throw invalid();
    const suite = suiteProof(suiteBytes, owner.run_id);
    if (suite.suite_id !== owner.suite_id) throw invalid();
    if (ownedServices.length) {
      if (!recovery || producerActive) throw invalid();
      validateOwnedServiceRetirement(owner, suite, ownedServices);
    }
    const metadata = path.join(owner.session_root, "runtime-root", "test-services-web-e2e.json");
    if (recovery && existsSync(metadata)) {
      stage = "detail_authority";
      if (typeof recoveryResultsRoot !== "string") throw invalid();
      const output = path.join(recoveryResultsRoot, owner.run_id);
      const writer = borrowRuntime({ repoRoot: root, runRoot: output, environment: childEnvironment(environment, { pass: runtimeEnvironment,
        set: runtimeHandleEnvironment({ root: owner.runtime_root, leaseID: owner.runtime_lease_id, runID: owner.run_id }) }) });
      try { writer.claimRecoveryOutput(); } finally { writer.close(); }
    }
    stage = "recovery_proof";
    writeResource(file, "stopping.json", {}, { duringStop: true, environment });
    stage = "process_settlement";
    await stopAcquisitionProcesses(file, { producerActive, stop, environment });
    // TH-HARNESS-REQ-861: once its services have settled, the allocation's
    // final server generation keeps its redacted log like every replaced one.
    // Recovery never backfills the original run. A retention failure fails
    // closed after the remaining owned resources are released.
    let retentionFailure;
    if (!recovery) {
      try { retainServerGeneration(path.join(owner.session_root, "logs"), { runRoot: suite.run_root }); }
      catch (cause) { retentionFailure = new CommandFailure("browser server log retention failed", { failure_class: "artifact", failure_reason: "artifact_error" }, { cause }); }
    }
    stage = "browser_ports";
    releaseAcquisitionPorts(file, environment);
    if (existsSync(metadata)) {
      stage = "browser_metadata";
      const fixture = read(metadata);
      const ordinaryFixture = fixture && typeof fixture === "object" && !Array.isArray(fixture) &&
        typeof fixture.database_name === "string" && fixture.database_name.length > 0 && typeof fixture.bucket === "string" && fixture.bucket.length > 0 &&
        Object.keys(fixture).every(key => ["database_name", "bucket", "target"].includes(key)) && (fixture.target === undefined || typeof fixture.target === "string");
      const retireWithParents = ownedServices.length > 0 && ordinaryFixture;
      if (!retireWithParents) {
        // Ordinary retirement belongs to the original run, even when the provider
        // has only tool/service environment. Later recovery must never backfill that
        // run or collide with immutable output from an earlier recovery attempt.
        const resultsRoot = recovery
          ? recoveryResultsRoot
          : suite.result_root;
        if (recovery) {
          stage = "detail_authority";
          if (typeof resultsRoot !== "string") throw invalid();
          const proof = read(path.join(owner.runtime_root, "runtime-owner.json"));
          assertSchema(validateRuntimeOwner, proof);
          const output = path.join(resultsRoot, owner.run_id);
          if (proof.repository !== root || !proof.output_roots.includes(output)) throw invalid();
          privateDirectory(output);
        }
        stage = "browser_data_retirement";
        const result = run(path.join(root, `${workspaceLayout.toolbin}/cartulary-test-services`), ["cleanup-web-e2e", "--metadata-file", metadata, "--process-cleanup", "complete"], {
          cwd: root, env: childEnvironment(environment, { pass: ["CARTULARY_HARNESS_RUNTIME_BIN", ...objectStoreBinding, ...postgresBinding], set: { ...suiteAttachmentEnvironment({ suiteID: owner.suite_id, callMode: "attach" }),
            ...runContextEnvironment({ resultsDir: resultsRoot, runID: owner.run_id, target: suite.target }),
            ...runtimeHandleEnvironment({ root: owner.runtime_root, leaseID: owner.runtime_lease_id, runID: owner.run_id }) } }),
          timeout: 120000, killSignal: "SIGKILL", stdio: ["ignore", "ignore", "pipe"], maxBuffer: 4096,
        });
        if (result.error || result.status !== 0) {
          const failure = new CommandFailure("browser fixture retirement failed", {
            failure_class: "harness", failure_reason: "cleanup_error",
          }, { cause: result.error });
          const diagnostic = parseCleanupDiagnostic(result.stderr);
          if (diagnostic) Object.defineProperty(failure, "cleanupDiagnostic", { value: diagnostic, configurable: true });
          throw failure;
        }
      }
      stage = "detail_remove";
      removePrivateFile(metadata);
    }
    stage = "detail_remove";
    removePrivateTree(path.join(owner.session_root, "runtime-root"));
    if (retentionFailure) {
      stage = "browser_settlement";
      throw retentionFailure;
    }
    // An exit trap can release services but cannot prove its own producer has
    // exited. Only the external owner may publish terminal settlement after reaping.
    if (producerActive) return { state: "recovery_required", acquisition_file: file };
    stage = "browser_acknowledgement";
    acknowledgeBrowserSettlement(file, environment);
    return { state: "released" };
  } catch (error) { throw withCleanupDiagnostic(error, stage); }
}

const settlements = new Map();
export function settleBrowserAcquisition(options) {
  const key = path.resolve(options.file);
  if (!settlements.has(key)) {
    const attempt = settle(options).catch((error) => {
      error.settlement = { state: "recovery_required", acquisition_file: key };
      throw error;
    }).finally(() => settlements.delete(key));
    settlements.set(key, attempt);
  }
  return settlements.get(key);
}

async function launch(file, launchID, command, args) {
  recordAcquisitionProcess(file, launchID);
  if (stopping(file)) return;
  const service = launchRecord(file, launchID).role !== "producer";
  // Install before spawning. A group signal reaches the command as well; keep
  // its supervisor alive to await the command's exit trap and reap it.
  let acknowledgeStop;
  const stopRequested = new Promise((resolve) => { acknowledgeStop = resolve; });
  const signals = new Map(["SIGINT", "SIGTERM"].map((name) => [name, acknowledgeStop]));
  for (const [name, listener] of signals) process.on(name, listener);
  // A service payload can exit while its grandchildren survive. Retain this
  // journaled group anchor until the physical owner begins settlement. Signal
  // handlers alone do not keep Node's event loop alive. Producers instead must
  // report workload completion to their direct native acquisition owner.
  const anchor = service ? setInterval(() => {}, 60_000) : null;
  try {
    const child = spawn(command, args, { stdio: "inherit", env: process.env }); // environment: the unit's own fixture process
    await new Promise((resolve, reject) => { child.once("error", reject); child.once("close", (code, signal) => {
      process.exitCode = code ?? (signal === "SIGINT" ? 130 : signal === "SIGTERM" ? 143 : 1); resolve();
    }); });
    if (service) await stopRequested;
  } finally {
    clearInterval(anchor);
    for (const [name, listener] of signals) process.removeListener(name, listener);
  }
}

// The browser owner constructs its executable protocol; an import facade is not a CLI.
export function browserAcquisitionLaunchArguments(file, launchID, command, args) {
  return ["--", fileURLToPath(import.meta.url), "launch", file, launchID, command, ...args];
}

// The service launcher lives in the producer group until it has published the
// detached child's exact identity. Its ticket survives interruption before that
// publication; the detached wrapper also journals before starting any payload.
async function spawnService(file, role, logFile, command, args) {
  const launchID = createAcquisitionLaunch(file, role);
  let output, child, proof, primary;
  try {
    output = createSecureWriteStream(logFile);
    if (stopping(file)) throw invalid();
    child = spawn(process.execPath, browserAcquisitionLaunchArguments(file, launchID, command, args), {
      detached: true, stdio: ["ignore", output.fd, output.fd], env: process.env, // environment: the unit's own fixture process
    });
    // Attach before returning to the event loop, including failed exec/spawn.
    const spawned = new Promise((resolve, reject) => { child.once("spawn", resolve); child.once("error", reject); });
    spawned.catch(() => {});
    if (child.pid) {
      proof = ownedProcess(child.pid);
      recordAcquisitionProcess(file, launchID, child.pid);
    }
    await spawned;
    if (stopping(file)) throw invalid();
    process.stdout.write(`${child.pid}\n`);
    child.unref();
  } catch (error) {
    primary = error;
    try {
      if (proof) await stopOwnedProcess(proof);
      if (!child?.pid || proof) closeAcquisitionLaunch(file, launchID);
    } catch (cleanupError) { (primary.cleanupFailures ??= []).push(cleanupError); }
  } finally {
    if (output) try {
      await new Promise((resolve, reject) => { output.once("error", reject); output.once("close", resolve); output.end(); });
    } catch (error) { if (primary) (primary.cleanupFailures ??= []).push(error); else primary = error; }
  }
  if (primary) throw primary;
}

if (process.argv[1] && path.resolve(process.argv[1]) === fileURLToPath(import.meta.url)) {
  const [operation, file, ...args] = process.argv.slice(2);
  const root = path.resolve(import.meta.dirname, "../../..");
  try {
    if (operation === "validate-runtime") {
      if (file !== undefined) throw invalid();
      const runtime = borrowRuntime({repoRoot:root,runRoot:path.join(process.env.CARTULARY_TEST_RESULTS_DIR,process.env.CARTULARY_TEST_RUN_ID)});
      runtime.close();
    }
    else if (operation === "declare-fixture") {
      const owner = readBrowserAcquisition(file);
      declareRecoveryFiles(file, [path.join(owner.session_root, "runtime-root", "test-services-web-e2e.json")]);
    }
    else if (operation === "launch") await launch(file, args[0], args[1], args.slice(2));
    else if (operation === "reserve-port") process.exitCode = reserveAcquisitionPort(file, args[0], Number(args[1])) ? 0 : 1;
    else if (operation === "spawn") await spawnService(file, args[0], args[1], args[2], args.slice(3));
    else if (operation === "settle-service" && args.length === 1) await settleAcquisitionService(file, Number(args[0]));
    else if (operation === "drain-service" && args.length === 2) await drainAcquisitionService(file, Number(args[0]), { timeoutMS: Number(args[1]) });
    else if (operation === "running-service" && args.length === 1) process.exitCode = await acquisitionServiceRunning(file, Number(args[0])) ? 0 : 1;
    else if (operation === "settle") await settleBrowserAcquisition({ file, root, environment: process.env, producerActive: args[0] === "producer-active" });
    else throw invalid();
  } catch (error) {
    process.stderr.write(`browser acquisition ${operation} failed\n`);
    process.exitCode = error.failure_reason === "artifact_error" ? 11 : error.failure_reason === "timeout_failure" ? 13 : 12;
    // Startup owners publish their known cause through the existing private
    // channel. An exit-trap settlement is secondary to the producer's outcome.
    if (operation !== "settle" && error instanceof CommandFailure) {
      try { if (!readCommandFailure(root)) publishCommandFailure(root, error); }
      catch { process.exitCode = 11; }
    }
  }
}
