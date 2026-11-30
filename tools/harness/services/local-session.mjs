import { spawnSync } from "../workspace/child-process.mjs";
import { childEnvironment } from "../runtime/child-environment.mjs";
import { createHash, randomBytes, randomUUID } from "node:crypto";
import {
  chmodSync,
  closeSync,
  existsSync,
  lstatSync,
  mkdirSync,
  openSync,
  readFileSync,
  readdirSync,
  renameSync,
  rmSync,
  statSync,
  writeFileSync,
} from "node:fs";
import path from "node:path";
import { assertMachineEvidencePath } from "../contract/artifact-reader.mjs";
import { validateSchemaSync } from "../contract/schema-registry.mjs";
import { semanticJSONDigest } from "../contract/semantic-json.mjs";
import { acquireHostAdmission, processIdentity, processIdentityAlive, hostClaims, hostAdmissionRoot, inheritedHostLease, transactAdmission } from "../runtime/host-admission.mjs";
import { lifecyclePolicy } from "../contract/generated/lifecycle-policy.mjs";
import { hostCapacity } from "../runtime/harness-binary.mjs";
import { parseStrictJSON } from "../contract/strict-json.mjs";
import { atomicLocalFile, readReplacedLocalFile } from "../runtime/secure-local-files.mjs";
import { recoverRuntime, borrowRuntime, createRuntime, runtimeEnvironment, runtimeHandleEnvironment } from "../runtime/session-client.mjs";
import { postgresAllocationEnvironment, suiteAttachmentEnvironment } from "./suite-attachment.mjs";
import { runContextEnvironment } from "../contract/run-context.mjs";
import validateHarnessResidentAllocation from "../contract/generated/schema-validators/validateCartularyHarnessResidentAllocation.cjs";
import validateTestServicesLease from "../contract/generated/schema-validators/validateCartularyTestServicesLease.cjs";
import validateTestServicesLocalSession from "../contract/generated/schema-validators/validateCartularyTestServicesLocalSession.cjs";
import validateTestServicesLocalSessionBorrower from "../contract/generated/schema-validators/validateCartularyTestServicesLocalSessionBorrower.cjs";
import validateTestServicesLocalSessionStatus from "../contract/generated/schema-validators/validateCartularyTestServicesLocalSessionStatus.cjs";
import validateTestServicesStartResult from "../contract/generated/schema-validators/validateCartularyTestServicesStartResult.cjs";
import { assertSchema } from "../contract/schema-validation.mjs";

const descriptorSchemaID = validateTestServicesLocalSession.schemaID;
const borrowerSchemaID = validateTestServicesLocalSessionBorrower.schemaID;
const statusSchemaID = validateTestServicesLocalSessionStatus.schemaID;
const sessionDurationMS = 24 * 60 * 60 * 1000;
export function attachedSelectionAllowed(target, inputs) {
  return target === "test-slice" && inputs.SCOPE === "services" ||
    target === "browser-e2e" && ["functional", "stateful"].includes(inputs.SUITE);
}
const callerServiceInputs = new Set([
  "CARTULARY_TEST_SERVICES_BIN",
  "CARTULARY_TEST_SERVICES_MODE",
  "CARTULARY_TEST_SERVICES_SESSION_FILE",
]);
// The private schema owns the closed attachment environment; selection is its
// projection so physical TLS bindings cannot drift from descriptor acceptance.
const serviceEnvironmentNames = Object.freeze(JSON.parse(readFileSync(
  new URL(`../../schemas/${validateTestServicesLocalSession.schemaID}.schema.json`, import.meta.url), "utf8",
)).properties.environment.propertyNames.enum);

const configInputs = ["db/migrations", "go.mod", "go.sum", "tools/toolchain_pins.json"];
const identityPattern = /^[A-Za-z0-9_.-]+$/u;

function compareASCII(left, right) {
  return left < right ? -1 : left > right ? 1 : 0;
}

export function assertNoCallerServiceState(environment) {
  const reserved = Object.keys(environment).filter((name) =>
    name.startsWith("CARTULARY_TEST_SERVICES_") && !callerServiceInputs.has(name));
  if (reserved.length > 0) {
    throw new Error(`${reserved.sort(compareASCII).join(",")} is reserved internal service state`);
  }
}

function sha256(bytes) {
  return `sha256:${createHash("sha256").update(bytes).digest("hex")}`;
}

function normalizeDigest(value) {
  const trimmed = String(value).trim();
  if (/^sha256:[a-f0-9]{64}$/u.test(trimmed)) return trimmed;
  if (/^[a-f0-9]{64}$/u.test(trimmed)) return `sha256:${trimmed}`;
  throw new Error("test-services returned an invalid digest");
}

function contained(parent, child) {
  const relative = path.relative(path.resolve(parent), path.resolve(child));
  return relative === "" || (!relative.startsWith("..") && !path.isAbsolute(relative));
}

function assertNoSymlinkComponents(candidate) {
  assertMachineEvidencePath(candidate);
  const resolved = path.resolve(candidate);
  const parsed = path.parse(resolved);
  let current = parsed.root;
  for (const component of resolved.slice(parsed.root.length).split(path.sep).filter(Boolean)) {
    current = path.join(current, component);
    if (!existsSync(current)) break;
    if (lstatSync(current).isSymbolicLink()) {
      throw new Error("local service session path must not traverse symlinks");
    }
  }
}

function assertPrivateDirectory(directory, label) {
  assertNoSymlinkComponents(directory);
  const info = lstatSync(directory);
  if (!info.isDirectory() || info.isSymbolicLink() || (info.mode & 0o777) !== 0o700) {
    throw new Error(`${label} must be a non-symlink owner-only 0700 directory`);
  }
  if (typeof process.getuid === "function" && info.uid !== process.getuid()) {
    throw new Error(`${label} must be owned by the current user`);
  }
}

function ensurePrivateDirectory(directory, label) {
  assertNoSymlinkComponents(path.dirname(directory));
  if (!existsSync(directory)) mkdirSync(directory, { recursive: true, mode: 0o700 });
  assertPrivateDirectory(directory, label);
}

function assertPrivateFile(file, label) {
  assertNoSymlinkComponents(file);
  const info = lstatSync(file);
  if (!info.isFile() || info.isSymbolicLink() || (info.mode & 0o777) !== 0o600) {
    throw new Error(`${label} must be a non-symlink owner-only 0600 regular file`);
  }
  if (typeof process.getuid === "function" && info.uid !== process.getuid()) {
    throw new Error(`${label} must be owned by the current user`);
  }
}

function readPrivateJSON(file) {
  return parseStrictJSON(readReplacedLocalFile(file, { maximum: 1048576 }).toString("utf8"), "local service session artifact");
}

function writePrivateJSON(file, value) {
  ensurePrivateDirectory(path.dirname(file), "local service session directory");
  const temporary = `${file}.tmp-${process.pid}-${randomUUID()}`;
  const descriptor = openSync(temporary, "wx", 0o600);
  try {
    writeFileSync(descriptor, `${JSON.stringify(value, null, 2)}\n`, "utf8");
  } finally {
    closeSync(descriptor);
  }
  chmodSync(temporary, 0o600);
  renameSync(temporary, file);
  assertPrivateFile(file, "local service session descriptor");
}

function walkConfig(root, relative, entries) {
  const absolute = path.join(root, relative);
  const info = lstatSync(absolute);
  if (info.isSymbolicLink()) throw new Error(`session configuration input is a symlink: ${relative}`);
  if (info.isFile()) {
    entries.push({ path: relative, mode: info.mode & 0o777, digest: sha256(readFileSync(absolute)) });
    return;
  }
  if (!info.isDirectory()) throw new Error(`unsupported session configuration input: ${relative}`);
  for (const name of readdirSync(absolute).sort(compareASCII)) {
    walkConfig(root, path.join(relative, name), entries);
  }
}

export function localSessionConfigDigest(root) {
  const entries = [];
  for (const relative of configInputs) walkConfig(root, relative, entries);
  return semanticJSONDigest(entries);
}

function commandResult(command, args, { cwd, environment = {}, quiet = true } = {}) {
  const result = spawnSync(command, args, {
    cwd,
    env: childEnvironment(process.env, { set: environment }),
    encoding: "utf8",
    stdio: quiet ? ["ignore", "pipe", "pipe"] : "inherit",
  });
  if (result.error) throw result.error;
  if (result.status !== 0) {
    throw new Error(`${path.basename(command)} ${args[0] ?? ""} failed with exit ${result.status}`);
  }
  return String(result.stdout ?? "").trim();
}

function dockerObject(kind, identity, dependencies) {
  if (kind === "container" && dependencies.inspectContainer) {
    return dependencies.inspectContainer(identity);
  }
  if (kind === "image" && dependencies.inspectImage) {
    return dependencies.inspectImage(identity);
  }
  const raw = commandResult("docker", ["inspect", identity], { quiet: true });
  const values = JSON.parse(raw);
  if (!Array.isArray(values) || values.length !== 1) throw new Error(`docker ${kind} proof is invalid`);
  return values[0];
}

function containerProjection(value) {
  return {
    id: value.Id,
    image_id: value.Image,
    image_reference: value.Config?.Image,
    labels: value.Config?.Labels ?? {},
    running: value.State?.Running === true,
  };
}

function imageProjection(value) {
  return { id: value.Id };
}

function testservicesOutput(binary, args, { root, environment = {}, dependencies }) {
  if (dependencies.testservicesOutput) {
    return dependencies.testservicesOutput(args, { root, environment });
  }
  return commandResult(binary, args, { cwd: root, environment, quiet: true });
}

function runTestservices(binary, args, { root, environment = {}, dependencies }) {
  if (dependencies.runTestservices) {
    dependencies.runTestservices(args, { root, environment });
    return;
  }
  commandResult(binary, args, { cwd: root, environment, quiet: true });
}

function currentCompatibility({ root, binary, dependencies }) {
  assertPrivateExecutable(binary);
  const schemaDigest = normalizeDigest(
    testservicesOutput(binary, ["schema-hash"], { root, dependencies }),
  );
  const imageReferences = testservicesOutput(binary, ["images"], { root, dependencies })
    .split("\n")
    .map((value) => value.trim())
    .filter(Boolean)
    .sort(compareASCII);
  const images = imageReferences.map((reference) => ({
    reference,
    image_id: imageProjection(dockerObject("image", reference, dependencies)).id,
  }));
  return {
    schemaDigest,
    toolDigest: sha256(readFileSync(binary)),
    configDigest: localSessionConfigDigest(root),
    imageDigest: semanticJSONDigest(images),
    images,
  };
}

function assertPrivateExecutable(binary) {
  assertNoSymlinkComponents(binary);
  const info = statSync(binary);
  if (!info.isFile() || (info.mode & 0o111) === 0) {
    throw new Error("test-services binary must be a regular executable file");
  }
}

function descriptorEnvironment(environment) {
  const selected = {};
  for (const name of serviceEnvironmentNames) {
    if (Object.hasOwn(environment, name)) selected[name] = environment[name];
  }
  return selected;
}

export function resolveLocalSessionFile(environment = process.env) {
  const explicit = String(environment.CARTULARY_TEST_SERVICES_SESSION_FILE ?? "").trim();
  const machineCache = String(environment.CARTULARY_MACHINE_CACHE_DIR ?? "").trim();
  const file = explicit || (machineCache ? path.join(machineCache, "test-services", "session.json") : "");
  if (!file || !path.isAbsolute(file)) {
    throw new Error("CARTULARY_TEST_SERVICES_SESSION_FILE requires an absolute path or machine-cache default");
  }
  assertNoSymlinkComponents(file);
  return path.resolve(file);
}

function validateDescriptorSecurity(sessionFile, descriptor) {
  assertPrivateDirectory(path.dirname(sessionFile), "local service session directory");
  assertPrivateFile(sessionFile, "local service session descriptor");
  assertSchema(validateTestServicesLocalSession, descriptor);
  if (typeof process.getuid === "function" && descriptor.owner_uid !== process.getuid()) {
    throw new Error("local service session descriptor has the wrong owner UID");
  }
  const expectedStateRoot = path.join(path.dirname(sessionFile), "sessions", descriptor.session_id);
  if (path.resolve(descriptor.state_root) !== path.resolve(expectedStateRoot)) {
    throw new Error("local service session state root does not match its descriptor identity");
  }
  assertPrivateDirectory(descriptor.state_root, "local service session state root");
  if (!contained(descriptor.state_root, descriptor.runtime_root)) {
    throw new Error("local service session runtime root escapes session state");
  }
  if (!contained(descriptor.runtime_root, descriptor.resident_allocation.allocation.reference) || descriptor.resident_allocation.admission_root !== hostAdmissionRoot) throw new Error("local service reservation is outside its owner");
  if (!contained(descriptor.state_root, descriptor.service_lease.result_root)) {
    throw new Error("local service session lease result root escapes session state");
  }
  const provisioning = descriptor.service_lease.postgres_provisioning;
  if (!provisioning || provisioning.postgres_isolation!=="shared" || provisioning.postgres_isolation!==descriptor.environment.CARTULARY_PGTEST_ISOLATION || provisioning.allocation_ref!==descriptor.environment.CARTULARY_PGTEST_ALLOCATION_REF || provisioning.generation !== descriptor.environment.CARTULARY_PGTEST_GENERATION ||
      provisioning.policy_digest !== descriptor.environment.CARTULARY_PGTEST_PROVISIONING_DIGEST ||
      provisioning.template_digest !== descriptor.environment.CARTULARY_PGTEST_TEMPLATE_DIGEST) {
    throw new Error("local service session provisioning identity mismatch");
  }
  if (descriptor.service_lease.suite_id !== descriptor.session_id) {
    throw new Error("local service session lease identity does not match the descriptor");
  }
  if (descriptor.environment_digest !== semanticJSONDigest(descriptor.environment)) {
    throw new Error("local service session environment digest does not match");
  }
  const created = Date.parse(descriptor.created_at);
  const expires = Date.parse(descriptor.expires_at);
  if (!Number.isFinite(created) || !Number.isFinite(expires) || expires <= created) {
    throw new Error("local service session timestamps are invalid");
  }
  const leaseResources = new Map(
    descriptor.service_lease.resources.map((resource) => [resource.service, resource]),
  );
  for (const container of descriptor.containers) {
    const leaseResource = leaseResources.get(container.service);
    if (!leaseResource || leaseResource.container_id !== container.container_id) {
      throw new Error("local service session container does not match its lease");
    }
    if (
      container.labels["cartulary.test-services.session-id"] !== descriptor.session_id ||
      container.labels["cartulary.test-services.session-expires-at"] !== descriptor.expires_at
    ) {
      throw new Error("local service session container labels do not match its descriptor");
    }
  }
  return descriptor;
}

export function readLocalSessionDescriptor(sessionFile) {
  assertPrivateDirectory(path.dirname(sessionFile), "local service session directory");
  assertPrivateFile(sessionFile, "local service session descriptor");
  const descriptor = readPrivateJSON(sessionFile);
  return validateDescriptorSecurity(sessionFile, descriptor);
}

function borrowerDirectory(descriptor) {
  return path.join(descriptor.state_root, "borrowers");
}

function validateBorrower(borrower, descriptor) {
  assertSchema(validateTestServicesLocalSessionBorrower, borrower);
  if (borrower.owner_uid !== process.getuid() || borrower.session_id !== descriptor.session_id) {
    throw new Error("invalid borrower binding");
  }
  return borrower;
}

function liveBorrower(record, dependencies) {
  if (dependencies.borrowerAlive) return dependencies.borrowerAlive(record);
  try {
    const owner = processIdentity(record.pid);
    return `linux-proc-start:${owner.start}` === record.process_start_proof && processIdentityAlive(owner);
  } catch { return false; }
}

function detachBorrower(descriptor, borrower) {
  validateBorrower(borrower, descriptor);
  const file = path.join(borrowerDirectory(descriptor), `${borrower.borrower_id}.json`);
  if (!existsSync(file)) return;
  const retained = validateBorrower(readPrivateJSON(file), descriptor);
  if (semanticJSONDigest(retained) !== semanticJSONDigest(borrower)) throw new Error("borrower was replaced");
  rmSync(file, { force: false });
}

function borrowerRecords(descriptor) {
  const directory = borrowerDirectory(descriptor);
  if (!existsSync(directory)) return [];
  assertPrivateDirectory(directory, "local service session borrower directory");
  return readdirSync(directory)
    .filter((name) => name.endsWith(".json"))
    .sort(compareASCII)
    .map((name) => {
      const file = path.join(directory, name);
      assertPrivateFile(file, "local service session borrower lease");
      const value = validateBorrower(readPrivateJSON(file), descriptor);
      if (name !== `${value.borrower_id}.json`) throw new Error("borrower filename does not match its identity");
      return { file, value };
    });
}

function inspectDescriptor(descriptor, { root, binary, dependencies, strictCompatibility }) {
  const reservation = descriptor.resident_allocation;
  if (!(dependencies.admission ?? transactAdmission)({ root: reservation.admission_root, operation: "resident_granted", token: reservation.allocation.token, reference: reservation.allocation.reference })) {
    return { state: "stale", compatible: false, reason: "container_missing", services: [] };
  }
  const services = [];
  const inspected = [];
  for (const declared of descriptor.containers) {
    let current;
    try {
      current = containerProjection(dockerObject("container", declared.container_id, dependencies));
    } catch {
      services.push({ service: declared.service, running: false });
      return { state: "stale", compatible: false, reason: "container_missing", services };
    }
    const identityMatches =
      current.id === declared.container_id &&
      current.image_id === declared.image_id &&
      current.labels["cartulary.test-services.session-id"] === descriptor.session_id &&
      current.labels["cartulary.test-services.session-expires-at"] === descriptor.expires_at;
    services.push({ service: declared.service, running: current.running && identityMatches });
    if (!identityMatches) {
      return { state: "stale", compatible: false, reason: "container_missing", services };
    }
    if (!current.running) {
      return { state: "stale", compatible: false, reason: "container_not_running", services };
    }
    inspected.push(current);
  }
  if (Date.now() >= Date.parse(descriptor.expires_at)) {
    return { state: "expired", compatible: false, reason: "descriptor_expired", services };
  }
  if (strictCompatibility) {
    const current = currentCompatibility({ root, binary, dependencies });
    if (current.schemaDigest !== descriptor.schema_digest) {
      return { state: "stale", compatible: false, reason: "schema_changed", services };
    }
    if (current.toolDigest !== descriptor.tool_digest) {
      return { state: "stale", compatible: false, reason: "tool_changed", services };
    }
    if (current.configDigest !== descriptor.config_digest) {
      return { state: "stale", compatible: false, reason: "configuration_changed", services };
    }
    if (current.imageDigest !== descriptor.image_digest) {
      return { state: "stale", compatible: false, reason: "image_changed", services };
    }
  }
  return { state: "active", compatible: true, services, inspected };
}

function statusValue(assessment, descriptor, borrowerCount) {
  const value = {
    schema_id: statusSchemaID,
    state: assessment.state,
    compatible: assessment.compatible,
    ...(descriptor
      ? {
          session_id: descriptor.session_id,
          created_at: descriptor.created_at,
          expires_at: descriptor.expires_at,
        }
      : {}),
    borrower_count: borrowerCount,
    ...(assessment.reason ? { reason: assessment.reason } : {}),
    services: assessment.services ?? [],
  };
  validateSchemaSync(value.schema_id, value);
  return value;
}

function acquireLifecycleLock(sessionFile) {
  ensurePrivateDirectory(path.dirname(sessionFile), "local service session directory");
  const lock = `${sessionFile}.lock`;
  try {
    mkdirSync(lock, { mode: 0o700 });
  } catch (error) {
    if (error?.code === "EEXIST") throw new Error("local service session lifecycle is already active");
    throw error;
  }
  assertPrivateDirectory(lock, "local service session lifecycle lock");
  return () => rmSync(lock, { recursive: true, force: false });
}

function withLifecycleLock(sessionFile, operation) {
  const unlock = acquireLifecycleLock(sessionFile);
  try {
    return operation();
  } finally {
    unlock();
  }
}

export function localSessionStatus({ root, binary, sessionFile, dependencies = {} }) {
  assertMachineEvidencePath(sessionFile);
  if (!existsSync(sessionFile)) {
    return statusValue(
      { state: "absent", compatible: false, reason: "descriptor_missing", services: [] },
      null,
      0,
    );
  }
  try {
    const descriptor = readLocalSessionDescriptor(sessionFile);
    const assessment = inspectDescriptor(descriptor, {
      root,
      binary,
      dependencies,
      strictCompatibility: true,
    });
    const live = borrowerRecords(descriptor).filter(({ value }) => liveBorrower(value, dependencies));
    return statusValue(assessment, descriptor, live.length);
  } catch {
    return statusValue(
      { state: "invalid", compatible: false, reason: "descriptor_invalid", services: [] },
      null,
      0,
    );
  }
}

export async function createLocalSession({ root, binary, sessionFile, environment = process.env, signal, dependencies = {} }) {
  assertNoCallerServiceState(environment);
  const unlock = acquireLifecycleLock(sessionFile);
  try {
    if (existsSync(sessionFile)) {
      throw new Error("a local service session descriptor already exists; inspect or stop it first");
    }
    const sessionID = dependencies.sessionID?.() ?? randomBytes(12).toString("hex");
    const now = dependencies.now?.() ?? new Date();
    const expiresAt = new Date(now.getTime() + sessionDurationMS).toISOString();
    const stateRoot = path.join(path.dirname(sessionFile), "sessions", sessionID);
    ensurePrivateDirectory(path.dirname(stateRoot), "local service session state directory");
    mkdirSync(stateRoot, { mode: 0o700 });
    assertPrivateDirectory(stateRoot, "local service session state root");
    const resultsRoot = path.join(stateRoot, "results");
    const runRoot = path.join(resultsRoot, "session-up");
    ensurePrivateDirectory(resultsRoot, "local service session result root");
    ensurePrivateDirectory(runRoot, "local service session run root");
    const suiteRuntime = createRuntime({
      repoRoot: root,
      runRoot,
      runID: "session-up",
      scratchRoot: path.join(stateRoot, "scratch"),
    });
    const envFile = path.join(stateRoot, "suite-environment.json");
    const leaseFile = suiteRuntime.recoveryPath("test-services", "persistent-suite.json");
    ensurePrivateDirectory(path.dirname(leaseFile), "persistent suite proof directory");
    const physical = JSON.parse(readFileSync(path.join(root, "tools/execution_topology_manifest.json"))).physical_resource_claims;
    const claims = hostClaims();
    for (const service of ["postgres", "object_store"]) for (const [key, amount] of Object.entries(physical[service])) claims[key] += amount;
    const reservationFile = suiteRuntime.recoveryPath("resident-allocations", "services.json");
    // Keep the starter's admitted envelope in the native weighted tree. The
    // durable allocation remains charged after that ancestor releases or dies.
    const parent = inheritedHostLease(environment);
    const reservation = { schema_id: validateHarnessResidentAllocation.schemaID, admission_root: hostAdmissionRoot, allocation: { token: randomBytes(16).toString("hex"), reference: reservationFile, claims, capacities: hostClaims(hostCapacity({ root }).capacities), parent } };
    writePrivateJSON(reservationFile, reservation);
    const residentRef = suiteRuntime.record({ kind: "resident_allocation", target: reservationFile, state: "pending", depends_on: [], recovery_files: [reservationFile] });
    suiteRuntime.record({ kind: "managed_suite", target: leaseFile, state: "pending", depends_on: [residentRef] });
    const admission = dependencies.admission ?? transactAdmission;
    let active, primary;
    const releaseReservation = () => {
      admission({ root: reservation.admission_root, operation: "release_resident", token: reservation.allocation.token, reference: reservationFile });
      suiteRuntime.record({ kind: "resident_allocation", target: reservationFile, state: "released" });
    };
    const resultFile = path.join(stateRoot, "suite-start-result.json");
    const startEnvironment = {
      CARTULARY_TEST_SERVICES_PERSISTENT_SESSION: "1",
      ...postgresAllocationEnvironment({ isolation: "shared", ref: `session:${sessionID}` }),
      CARTULARY_TEST_SERVICES_SESSION_EXPIRES_AT: expiresAt,
      ...suiteAttachmentEnvironment({ suiteID: sessionID }),
      ...runContextEnvironment({ target: "test-services-session-up", resultsDir: resultsRoot, runID: "session-up" }),
      ...runtimeHandleEnvironment({ root: suiteRuntime.root, leaseID: suiteRuntime.leaseID, runID: "session-up" }),
    };
    try {
      active = await (dependencies.acquireAdmission ?? acquireHostAdmission)({ root: reservation.admission_root, mode: "shared", parent, claims: { cpu: 1, io: 1, memory_mb: 64, process: 1 }, capacities: reservation.allocation.capacities, residents: [reservation.allocation], signal, timeoutMs: lifecyclePolicy.limits.preparation });
      Object.assign(startEnvironment, runContextEnvironment({ admissionLease: active.token }));
      suiteRuntime.record({ kind: "resident_allocation", target: reservationFile, state: "acquired" });
      runTestservices(binary, [
        "start-suite",
        "--env-file", envFile,
        "--lease-file", leaseFile,
        "--result-file", resultFile,
      ], {
        root,
        environment: startEnvironment,
        dependencies,
      });
      assertPrivateFile(envFile, "local service session environment staging file");
      assertPrivateFile(leaseFile, "local service session lease staging file");
      assertPrivateFile(resultFile, "local service session start-result staging file");
      const suiteEnvironment = readPrivateJSON(envFile);
      const serviceLease = readPrivateJSON(leaseFile);
      const startResult = readPrivateJSON(resultFile);
      assertSchema(validateTestServicesLease, serviceLease);
      assertSchema(validateTestServicesStartResult, startResult);
      if (
        startResult.status !== "ready" ||
        startResult.run_id !== "session-up" ||
        startResult.target !== "test-services-session-up" ||
        startResult.suite_id !== sessionID ||
        startResult.service_scope_ref !== `_shared/test-services/${sessionID}/service-scope.json` ||
        startResult.failure_class !== null ||
        startResult.failure_reason !== null
      ) {
        throw new Error("local service session start result does not match the requested suite");
      }
      rmSync(resultFile, { force: true });
      const compatibility = currentCompatibility({ root, binary, dependencies });
      const containers = serviceLease.resources
        .map((resource) => {
          const inspected = containerProjection(
            dockerObject("container", resource.container_id, dependencies),
          );
          if (!inspected.running || inspected.id !== resource.container_id) {
            throw new Error(`persistent ${resource.service} container is not running`);
          }
          if (
            inspected.labels["cartulary.test-services.session-id"] !== sessionID ||
            inspected.labels["cartulary.test-services.session-expires-at"] !== expiresAt
          ) {
            throw new Error(`persistent ${resource.service} container proof labels are invalid`);
          }
          return {
            service: resource.service,
            container_id: inspected.id,
            image_reference: resource.image,
            image_id: inspected.image_id,
            labels: inspected.labels,
          };
        })
        .sort((left, right) => compareASCII(left.service, right.service));
      const selectedEnvironment = descriptorEnvironment(suiteEnvironment);
      const descriptor = {
        schema_id: descriptorSchemaID,
        session_id: sessionID,
        owner_uid: typeof process.getuid === "function" ? process.getuid() : 0,
        created_at: now.toISOString(),
        expires_at: expiresAt,
        state_root: stateRoot,
        runtime_root: suiteRuntime.root,
        runtime_lease_id: suiteRuntime.leaseID,
        schema_digest: compatibility.schemaDigest,
        tool_digest: compatibility.toolDigest,
        config_digest: compatibility.configDigest,
        image_digest: compatibility.imageDigest,
        environment_digest: semanticJSONDigest(selectedEnvironment),
        environment: selectedEnvironment,
        containers,
        service_lease: serviceLease,
        resident_allocation: reservation,
      };
      assertSchema(validateTestServicesLocalSession, descriptor);
      suiteRuntime.registerEnvironment(selectedEnvironment);
      for (const file of startResult.recovery_files) assertPrivateFile(file, "local service cleanup credential");
      suiteRuntime.record({ kind: "managed_suite", target: leaseFile, recovery_files: startResult.recovery_files });
      writePrivateJSON(sessionFile, descriptor);
      rmSync(envFile, { force: true });
      return statusValue(
        { state: "active", compatible: true, services: containers.map((entry) => ({ service: entry.service, running: true })) },
        descriptor,
        0,
      );
    } catch (error) {
      primary = error;
      if (existsSync(leaseFile)) {
        try {
          runTestservices(binary, ["terminate-suite", "--lease", leaseFile], {
            root,
            environment: startEnvironment,
            dependencies,
          });
          suiteRuntime.record({ kind: "managed_suite", target: leaseFile, state: "released" });
          releaseReservation();
        } catch (secondary) {
          (error.cleanupFailures ??= []).push(secondary);
          // Preserve the primary creation failure; the state root remains for exact recovery.
        }
      }
      try {
        suiteRuntime.close();
        rmSync(stateRoot, { recursive: true, force: true });
      } catch (secondary) {
        (error.cleanupFailures ??= []).push(secondary);
        // Preserve exact state for manual recovery if ownership validation fails.
      }
      throw error;
    } finally {
      try { await active?.release(); }
      catch (error) { if (primary) (primary.cleanupFailures ??= []).push(error); else throw error; }
    }
  } finally { unlock(); }
}

export function attachLocalSession({
  root,
  binary,
  sessionFile,
  target,
  runID,
  suiteRuntime,
  dependencies = {},
  onContainerProof = () => {},
  borrowerOwner,
  selection = {},
}) {
  if (!attachedSelectionAllowed(target, selection)) {
    throw new Error(`${target} is owned-only and rejects local service attachment`);
  }
  if (!identityPattern.test(runID)) throw new Error("local service borrower requires a safe run ID");
  if (borrowerOwner && (borrowerOwner.pid !== process.ppid || !processIdentityAlive(borrowerOwner) || JSON.stringify(processIdentity(borrowerOwner.pid)) !== JSON.stringify(borrowerOwner))) throw new Error("invalid native borrower owner");
  return withLifecycleLock(sessionFile, () => {
    const descriptor = readLocalSessionDescriptor(sessionFile);
    const assessment = inspectDescriptor(descriptor, {
      root,
      binary,
      dependencies,
      strictCompatibility: true,
    });
    if (assessment.state !== "active" || !assessment.compatible) {
      throw new Error(`local service session is not attachable: ${assessment.reason ?? assessment.state}`);
    }
    const borrowers = borrowerDirectory(descriptor);
    ensurePrivateDirectory(borrowers, "local service session borrower directory");
    const borrowerID = (dependencies.borrowerID?.() ?? randomUUID()).replaceAll("-", "");
    const borrowerFile = path.join(borrowers, `${borrowerID}.json`);
    const borrower = {
      schema_id: borrowerSchemaID,
      session_id: descriptor.session_id,
      borrower_id: borrowerID,
      owner_uid: process.getuid(),
      run_id: runID,
      pid: borrowerOwner?.pid ?? process.pid,
      process_start_proof: `linux-proc-start:${(borrowerOwner ?? processIdentity()).start}`,
      created_at: new Date().toISOString(),
    };
    validateBorrower(borrower, descriptor);
    atomicLocalFile(borrowerFile, `${JSON.stringify(borrower)}\n`);
    const runSuiteID = createHash("sha256")
      .update(`${descriptor.session_id}\0${runID}`)
      .digest("hex")
      .slice(0, 24);
    const environment = {
      ...descriptor.environment,
      ...suiteAttachmentEnvironment({ suiteID: runSuiteID, callMode: "attach", lifecycleMode: "attach", persistentBorrower: true }),
      ...runContextEnvironment({ target }),
      ...runtimeHandleEnvironment({ root: suiteRuntime.root, leaseID: suiteRuntime.leaseID, runID }),
    };
    try { suiteRuntime.registerEnvironment(environment); }
    catch (error) {
      try { detachBorrower(descriptor, borrower); }
      catch (secondary) { (error.cleanupFailures ??= []).push(secondary); }
      throw error;
    }
    try { onContainerProof({ lease: descriptor.service_lease, ownership: "borrowed", borrower_file: borrowerFile, borrower_id: borrowerID }); } catch { /* Optional observation cannot change attachment. */ }
    let closed = false;
    return {
      environment,
      session_id: descriptor.session_id,
      borrower_id: borrowerID,
      borrower_file: borrowerFile,
      borrower_proof: borrower,
      ownership: "borrowed",
      close() {
        if (closed) return;
        detachLocalBorrower({ sessionFile, borrower });
        closed = true;
        try { onContainerProof(null); } catch { /* Observational revocation. */ }
      },
    };
  });
}

export function detachLocalBorrower({ sessionFile, borrower }) {
  return withLifecycleLock(sessionFile, () => {
    const current = readLocalSessionDescriptor(sessionFile);
    detachBorrower(current, borrower);
  });
}

export async function stopLocalSession({ root, binary, sessionFile, signal, dependencies = {} }) {
  const unlock = acquireLifecycleLock(sessionFile);
  try {
    if (!existsSync(sessionFile)) {
      return statusValue(
        { state: "absent", compatible: false, reason: "descriptor_missing", services: [] },
        null,
        0,
      );
    }
    const descriptor = readLocalSessionDescriptor(sessionFile);
    const borrowers = borrowerRecords(descriptor);
    const live = [];
    for (const record of borrowers) {
      if (liveBorrower(record.value, dependencies)) live.push(record);
      else rmSync(record.file, { force: false });
    }
    if (live.length > 0) {
      throw new Error(`local service session has ${live.length} live borrower(s)`);
    }
    const leaseFile = path.join(descriptor.state_root, "down-lease.json");
    writePrivateJSON(leaseFile, descriptor.service_lease);
    const terminateEnvironment = {
      ...descriptor.environment,
      ...suiteAttachmentEnvironment({ suiteID: descriptor.session_id, callMode: "owned", lifecycleMode: "owned" }),
      ...runContextEnvironment({ resultsDir: descriptor.service_lease.result_root, runID: descriptor.service_lease.run_id }),
      ...runtimeHandleEnvironment({ root: descriptor.runtime_root, leaseID: descriptor.runtime_lease_id, runID: descriptor.service_lease.run_id }),
    };
    const reservation = descriptor.resident_allocation;
    const admission = dependencies.admission ?? transactAdmission;
    const active = await (dependencies.acquireAdmission ?? acquireHostAdmission)({ root: reservation.admission_root, mode: "drain", parent: reservation.allocation.parent ?? inheritedHostLease(), claims: { cpu: 1, io: 1, memory_mb: 64, process: 1 }, capacities: reservation.allocation.capacities, residents: [reservation.allocation], signal, timeoutMs: lifecyclePolicy.limits.drain });
    Object.assign(terminateEnvironment, runContextEnvironment({ admissionLease: active.token }));
    let primary;
    try {
    runTestservices(binary, ["terminate-suite", "--lease", leaseFile], {
      root,
      environment: terminateEnvironment,
      dependencies,
    });
    rmSync(leaseFile, { force: true });
    const runRoot = path.join(descriptor.service_lease.result_root, descriptor.service_lease.run_id);
    const runtime = borrowRuntime({ repoRoot: root, runRoot, environment: childEnvironment(process.env, { pass: runtimeEnvironment, set: terminateEnvironment }) });
    runtime.record({ kind: "managed_suite", target: runtime.recoveryPath("test-services", "persistent-suite.json"), state: "released" });
    admission({root:reservation.admission_root,operation:"release_resident",token:reservation.allocation.token,reference:reservation.allocation.reference});
    runtime.record({kind:"resident_allocation",target:reservation.allocation.reference,state:"released"});
    recoverRuntime({ repoRoot: root, runRoot, root: runtime.root, runID: runtime.runID, leaseID: runtime.leaseID });
    rmSync(sessionFile, { force: false });
    rmSync(descriptor.state_root, { recursive: true, force: false });
    return statusValue(
      { state: "absent", compatible: false, reason: "descriptor_missing", services: [] },
      null,
      0,
    );
    } catch (error) { primary = error; throw error; }
    finally {
      try { await active.release(); }
      catch (error) { if (primary) (primary.cleanupFailures ??= []).push(error); else throw error; }
    }
  } finally { unlock(); }
}

export function resolveServiceSessionMode({ target, environment = process.env }) {
  assertNoCallerServiceState(environment);
  const mode = String(environment.CARTULARY_TEST_SERVICES_MODE ?? "owned").trim() || "owned";
  if (!new Set(["owned", "attach"]).has(mode)) {
    throw new Error("CARTULARY_TEST_SERVICES_MODE must be owned or attach");
  }
  const explicitFile = String(environment.CARTULARY_TEST_SERVICES_SESSION_FILE ?? "").trim();
  if (mode === "owned" && explicitFile) {
    throw new Error("CARTULARY_TEST_SERVICES_SESSION_FILE is accepted only in attach mode");
  }
  if (mode === "attach" && !attachedSelectionAllowed(target, environment)) {
    throw new Error(`${target} is owned-only and rejects local service attachment`);
  }
  return {
    mode,
    sessionFile: mode === "attach" ? resolveLocalSessionFile(environment) : null,
  };
}
