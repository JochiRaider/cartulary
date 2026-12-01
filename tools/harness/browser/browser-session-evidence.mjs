#!/usr/bin/env node

import { readReplacedLocalFile } from "../runtime/secure-local-files.mjs";
import { readBootClock } from "../runtime/boot-clock.mjs";
import { createHash } from "node:crypto";
import {
  closeSync,
  existsSync,
  fsyncSync,
  lstatSync,
  mkdirSync,
  openSync,
  readFileSync,
  readdirSync,
  renameSync,
  statSync,
  writeFileSync,
  writeSync,
} from "node:fs";
import path from "node:path";
import process from "node:process";
import { fileURLToPath } from "node:url";

import { readBrowserTrustBundle } from "./browser-trust.mjs";
import { browserBindingEnvironment } from "./browser-binding.mjs";

import { resolveBrowserFrontendArtifact } from "../generated-artifacts/execution-topology.mjs";
import { resolveFrontendArtifact } from "../readiness/frontend-artifact.mjs";

import { validateSchemaSync } from "../contract/schema-registry.mjs";
import validateBrowserStartupDiagnostics from "../contract/generated/schema-validators/validateCartularyBrowserStartupDiagnostics.cjs";
import validateBrowserStartupEvent from "../contract/generated/schema-validators/validateCartularyBrowserStartupEvent.cjs";
import validatePerformanceFixtureSnapshot from "../contract/generated/schema-validators/validateCartularyPerformanceFixtureSnapshot.cjs";
import validateTestServicesBrowserAdmission from "../contract/generated/schema-validators/validateCartularyTestServicesBrowserAdmission.cjs";
import validateTestServicesLease from "../contract/generated/schema-validators/validateCartularyTestServicesLease.cjs";
import validateTestServicesPostgresProvisioning from "../contract/generated/schema-validators/validateCartularyTestServicesPostgresProvisioning.cjs";
import validateTestServicesScope from "../contract/generated/schema-validators/validateCartularyTestServicesScope.cjs";
import validateWebE2eBackendGeneration from "../contract/generated/schema-validators/validateCartularyWebE2eBackendGeneration.cjs";
import validateWebE2eStack from "../contract/generated/schema-validators/validateCartularyWebE2eStack.cjs";
import validateWebE2eStackLease from "../contract/generated/schema-validators/validateCartularyWebE2eStackLease.cjs";
import { assertSchema } from "../contract/schema-validation.mjs";

const scriptDir = path.dirname(fileURLToPath(import.meta.url));
const repoRoot = path.resolve(scriptDir, "../../..");
const digestPattern = /^sha256:[0-9a-f]{64}$/u;
const identityPattern = /^[a-zA-Z0-9_.-]+$/u;

function usage() {
  return "usage: browser-session-evidence.mjs event <state> <message> [failure-class failure-reason] | terminal <ready|failed> <message> [failure-class failure-reason] | write-service-admission | lease | stack | backend-generation <reset-id> <generation> | attach <stack-v8.json> | attach-json <stack-v8.json>";
}

function requiredEnv(name) {
  const value = (process.env[name] ?? "").trim();
  if (!value) throw new Error(`${name} is required`);
  return value;
}

function identityEnv(name) {
  const value = requiredEnv(name);
  if (!identityPattern.test(value)) throw new Error(`${name} has an unsafe identity`);
  return value;
}

function runRoot() {
  const results = requiredEnv("CARTULARY_TEST_RESULTS_DIR");
  const runID = identityEnv("CARTULARY_TEST_RUN_ID");
  return path.resolve(repoRoot, results, runID);
}

function sessionRoot() {
  const configured = path.resolve(requiredEnv("CARTULARY_WEB_E2E_SESSION_ARTIFACT_DIR"));
  const root = runRoot();
  if (configured !== root && !configured.startsWith(`${root}${path.sep}`)) {
    throw new Error("browser session artifact directory must be beneath the current run root");
  }
  return configured;
}

function requireRegularNoSymlink(file, label) {
  const info = lstatSync(file);
  if (!info.isFile() || info.isSymbolicLink()) {
    throw new Error(`${label} must be a non-symlink regular file`);
  }
}

function requireOwnerOnlyRegular(file, label) {
  requireRegularNoSymlink(file, label);
  if ((lstatSync(file).mode & 0o777) !== 0o600) {
    throw new Error(`${label} must be mode 0600`);
  }
}

function relativeToRun(file) {
  const root = runRoot();
  const resolved = path.resolve(file);
  const relative = path.relative(root, resolved).replaceAll("\\", "/");
  if (!relative || relative.startsWith("../") || path.isAbsolute(relative)) {
    throw new Error(`artifact path escapes current run root: ${file}`);
  }
  return relative;
}

function sha256Bytes(bytes) {
  return `sha256:${createHash("sha256").update(bytes).digest("hex")}`;
}

function sha256File(file) {
  requireRegularNoSymlink(file, file);
  return sha256Bytes(readFileSync(file));
}

function normalizeDigest(value, label) {
  const normalized = String(value ?? "").trim().toLowerCase();
  if (digestPattern.test(normalized)) return normalized;
  if (/^[0-9a-f]{64}$/u.test(normalized)) return `sha256:${normalized}`;
  throw new Error(`${label} must be a SHA-256 digest`);
}

function atomicWrite(file, contents) {
  mkdirSync(path.dirname(file), { recursive: true, mode: 0o700 });
  const temporary = `${file}.tmp-${process.pid}-${Date.now()}`;
  const fd = openSync(temporary, "wx", 0o600);
  try {
    writeFileSync(fd, contents);
    fsyncSync(fd);
  } finally {
    closeSync(fd);
  }
  renameSync(temporary, file);
  const parentFD = openSync(path.dirname(file), "r");
  try {
    fsyncSync(parentFD);
  } finally {
    closeSync(parentFD);
  }
}

function artifactRefs() {
  return [];
}

function eventPath() {
  return path.join(sessionRoot(), "startup-events.jsonl");
}

function diagnosticPath() {
  return path.join(sessionRoot(), "startup-diagnostics.json");
}

function readEvents(file) {
  if (!existsSync(file)) return [];
  requireRegularNoSymlink(file, "startup event stream");
  return readFileSync(file, "utf8")
    .trim()
    .split(/\r?\n/u)
    .filter(Boolean)
    .map((line, index) => {
      const event = JSON.parse(line);
      validateSchemaSync(event.schema_id, event);
      if (event.sequence !== index + 1) {
        throw new Error("browser startup event sequence is not contiguous");
      }
      return event;
    });
}

function validateStateTransition(events, state) {
  const previous = events.at(-1)?.state;
  const allowed = new Map([
    [undefined, new Set(["initializing", "failed"])],
    ["initializing", new Set(["service_attached", "failed"])],
    ["service_attached", new Set(["fixture_ready", "failed"])],
    ["fixture_ready", new Set(["backend_ready", "failed"])],
    ["backend_ready", new Set(["frontend_ready", "failed"])],
    ["frontend_ready", new Set(["ready", "failed"])],
  ]);
  if (!allowed.get(previous)?.has(state)) {
    throw new Error(
      `invalid browser startup state transition ${previous ?? "<start>"} -> ${state}`,
    );
  }
}

function appendEvent(state, message, failureClass = "", failureReason = "") {
  if (existsSync(diagnosticPath())) {
    throw new Error("browser startup diagnostic is terminal and immutable");
  }
  const file = eventPath();
  mkdirSync(path.dirname(file), { recursive: true, mode: 0o700 });
  const events = readEvents(file);
  validateStateTransition(events, state);
  const payload = {
    schema_id: validateBrowserStartupEvent.schemaID,
    suite_id: identityEnv("CARTULARY_TEST_SUITE_ID"),
    browser_session_id: identityEnv("CARTULARY_BROWSER_SESSION_GROUP"),
    runtime_profile_id: identityEnv("CARTULARY_BROWSER_RUNTIME_PROFILE_ID"),
    sequence: events.length + 1,
    emitted_at: new Date().toISOString(),
    ...readBootClock(),
    state,
    ...(failureClass ? { failure_class: failureClass } : {}),
    ...(failureReason ? { failure_reason: failureReason } : {}),
    message: String(message).slice(0, 2048),
    artifact_refs: artifactRefs(),
  };
  validateSchemaSync(payload.schema_id, payload);
  const fd = openSync(file, "a", 0o600);
  try {
    writeSync(fd, `${JSON.stringify(payload)}\n`);
    fsyncSync(fd);
  } finally {
    closeSync(fd);
  }
  return payload;
}

function terminal(status, message, failureClass = "", failureReason = "") {
  const output = diagnosticPath();
  if (existsSync(output)) {
    const existing = JSON.parse(readFileSync(output, "utf8"));
    validateSchemaSync(existing.schema_id, existing);
    if (existing.status !== status) {
      throw new Error("browser startup diagnostic is terminal and immutable");
    }
    return existing;
  }
  appendEvent(
    status === "ready" ? "ready" : "failed",
    message,
    failureClass,
    failureReason,
  );
  const events = eventPath();
  const parsedEvents = readEvents(events);
  const expectedStates = [
    "initializing",
    "service_attached",
    "fixture_ready",
    "backend_ready",
    "frontend_ready",
    "ready",
  ];
  if (
    status === "ready" &&
    parsedEvents.map((event) => event.state).join("\0") !==
      expectedStates.join("\0")
  ) {
    throw new Error("browser ready diagnostic requires the complete startup state graph");
  }
  const payload = {
    schema_id: validateBrowserStartupDiagnostics.schemaID,
    suite_id: identityEnv("CARTULARY_TEST_SUITE_ID"),
    browser_session_id: identityEnv("CARTULARY_BROWSER_SESSION_GROUP"),
    runtime_profile_id: identityEnv("CARTULARY_BROWSER_RUNTIME_PROFILE_ID"),
    generated_at: new Date().toISOString(),
    status,
    startup_phase: status === "ready" ? "ready" : "failed",
    ...(failureClass ? { failure_class: failureClass } : {}),
    ...(failureReason ? { failure_reason: failureReason } : {}),
    message: String(message).slice(0, 2048),
    events_ref: relativeToRun(events),
    events_sha256: sha256File(events),
    frontend_mode: "preview",
    frontend_command_kind: "vite-preview",
    ...(process.env.CARTULARY_WEB_E2E_API_ORIGIN
      ? { api_origin: process.env.CARTULARY_WEB_E2E_API_ORIGIN }
      : {}),
    ...(process.env.CARTULARY_WEB_E2E_PUBLIC_ORIGIN
      ? { public_origin: process.env.CARTULARY_WEB_E2E_PUBLIC_ORIGIN }
      : {}),
    artifact_refs: artifactRefs(),
  };
  validateSchemaSync(payload.schema_id, payload);
  atomicWrite(output, `${JSON.stringify(payload, null, 2)}\n`);
  return payload;
}

function writeServiceAdmission() {
  const suiteRoot = path.join(
    runRoot(),
    "_shared",
    "test-services",
    identityEnv("CARTULARY_TEST_SUITE_ID"),
  );
  const source = path.join(suiteRoot, "service-scope.json");
  requireRegularNoSymlink(source, "test-services service scope");
  const scopeBytes = readFileSync(source);
  const scope = JSON.parse(scopeBytes);
  validateSchemaSync(scope.schema_id, scope);
  if (
    scope.schema_id !== validateTestServicesScope.schemaID ||
    scope.suite_id !== identityEnv("CARTULARY_TEST_SUITE_ID") ||
    scope.run_id !== identityEnv("CARTULARY_TEST_RUN_ID")
  ) {
    throw new Error("test-services scope does not identify the active suite");
  }
  const privateRoot = path.resolve(requiredEnv("CARTULARY_HARNESS_SUITE_RUNTIME_ROOT"));
  const serviceLease = process.env.CARTULARY_TEST_SERVICES_BINDING_LEASE || path.join(privateRoot,"test-services",identityEnv("CARTULARY_TEST_SUITE_ID"),"service-lease.json");
  const relative=path.relative(privateRoot,serviceLease);
  if (!path.isAbsolute(serviceLease) || relative.startsWith("..") || !relative) throw new Error("service binding escapes native owner");
  const activeLease = JSON.parse(readReplacedLocalFile(serviceLease, {maximum:1048576}));
  if (
    activeLease.schema_id !== validateTestServicesLease.schemaID ||
    activeLease.suite_id !== scope.suite_id ||
    activeLease.run_id !== scope.run_id ||
    activeLease.cleanup_state !== "not_started"
  ) {
    throw new Error("private test-services lease does not identify an active suite");
  }
  assertSchema(validateTestServicesPostgresProvisioning,activeLease.postgres_provisioning);
  if (activeLease.postgres_provisioning.postgres_isolation!=="exclusive") throw new Error("browser requires an exclusive PostgreSQL generation");
  const requiredServices = ["object_store", "postgres"];
  const containerProof = requiredServices.map((service) => {
    const resource = activeLease.resources.find(
      (candidate) => candidate.kind === "container" && candidate.service === service,
    );
    if (!resource?.container_id) {
      throw new Error(`private test-services lease lacks ${service} container proof`);
    }
    return {
      service,
      container_id_sha256: sha256Bytes(Buffer.from(resource.container_id)),
    };
  });
  const runManifestFile = path.join(runRoot(), "run-manifest.json");
  requireRegularNoSymlink(runManifestFile, "current run manifest");
  const runManifest = JSON.parse(readFileSync(runManifestFile, "utf8"));
  const payload = {
    schema_id: validateTestServicesBrowserAdmission.schemaID,
    suite_id: scope.suite_id,
    browser_session_id: identityEnv("CARTULARY_BROWSER_SESSION_GROUP"),
    readiness_generation: normalizeDigest(
      scope.readiness_generation,
      "service readiness generation",
    ),
    required_services: requiredServices,
    postgres_provisioning: activeLease.postgres_provisioning,
    container_proof: containerProof,
    source_digest: normalizeDigest(runManifest.source_digest, "run source digest"),
    scope_digest: sha256Bytes(scopeBytes),
  };
  validateSchemaSync(payload.schema_id, payload);
  const destination = path.join(sessionRoot(), "service-admission.json");
  atomicWrite(destination, `${JSON.stringify(payload, null, 2)}\n`);
  return destination;
}

function processProof(pidValue, processGroupID) {
  const pid = Number.parseInt(String(pidValue), 10);
  if (!Number.isInteger(pid) || pid < 1) throw new Error(`invalid process id ${pidValue}`);
  const statText = readFileSync(`/proc/${pid}/stat`, "utf8");
  const close = statText.lastIndexOf(")");
  if (close < 0) throw new Error(`invalid /proc/${pid}/stat`);
  const fields = statText.slice(close + 2).trim().split(/\s+/u);
  const startTimeTicks = Number.parseInt(fields[19] ?? "", 10);
  const status = readFileSync(`/proc/${pid}/status`, "utf8");
  const uidLine = status.split(/\r?\n/u).find((line) => line.startsWith("Uid:"));
  const effectiveUID = Number.parseInt(uidLine?.trim().split(/\s+/u)[2] ?? "", 10);
  const executable = `/proc/${pid}/exe`;
  const executableStat = statSync(executable);
  return {
    status: "pass",
    pid,
    process_group_id: Number.parseInt(String(processGroupID), 10),
    boot_id: readFileSync("/proc/sys/kernel/random/boot_id", "utf8").trim(),
    start_time_ticks: startTimeTicks,
    effective_uid: effectiveUID,
    executable_device: executableStat.dev,
    executable_inode: executableStat.ino,
    executable_sha256: sha256Bytes(readFileSync(executable)),
  };
}

function writeLease() {
  const suiteRuntimeLeaseID = identityEnv("CARTULARY_HARNESS_SUITE_RUNTIME_LEASE_ID");
  const payload = {
    schema_id: validateWebE2eStackLease.schemaID,
    suite_id: identityEnv("CARTULARY_TEST_SUITE_ID"),
    browser_session_id: identityEnv("CARTULARY_BROWSER_SESSION_GROUP"),
    runtime_profile_id: identityEnv("CARTULARY_BROWSER_RUNTIME_PROFILE_ID"),
    lease_identity: sha256Bytes(
      Buffer.from(
        `${suiteRuntimeLeaseID}\0${process.env.CARTULARY_TEST_SUITE_ID}\0${process.env.CARTULARY_BROWSER_SESSION_GROUP}`,
      ),
    ),
    resource_classes: ["backend_process", "frontend_process", "runtime_directory"],
    created_at: new Date().toISOString(),
  };
  validateSchemaSync(payload.schema_id, payload);
  const output = path.join(sessionRoot(), "browser-stack-lease.json");
  atomicWrite(output, `${JSON.stringify(payload, null, 2)}\n`);
  return output;
}

export function validateFrontendAttachment(root, artifact, frontend, environment = process.env) {
  if (frontend.build_artifact_ref !== `${artifact.producer_report_key}/frontend-artifact.json`) {
    throw new Error("browser attachment frontend artifact does not match selected stage");
  }
  const sealed = resolveFrontendArtifact(root, artifact.producer_report_key, environment);
  if (sealed.receiptDigest !== frontend.build_receipt_sha256 ||
      sealed.receipt.content_digest !== frontend.build_artifact_sha256) {
    throw new Error("browser v8 attachment frontend build digest mismatch");
  }
}

function endpointOrigin(endpoint, secure) {
  const raw = String(endpoint ?? "").trim();
  const candidate = raw.includes("://")
    ? raw
    : `${secure === "true" ? "https" : "http"}://${raw}`;
  const parsed = new URL(candidate);
  if (
    !["http:", "https:"].includes(parsed.protocol) ||
    !["127.0.0.1", "localhost"].includes(parsed.hostname) ||
    parsed.username ||
    parsed.password ||
    parsed.search ||
    parsed.hash ||
    parsed.pathname !== "/"
  ) {
    throw new Error("object-store endpoint must be a credential-free loopback origin");
  }
  return parsed.origin;
}

function canonicalDigest(value) {
  return sha256Bytes(Buffer.from(JSON.stringify(value)));
}

function performanceFixtureEvidence(fixture) {
  const profileID = String(process.env.CARTULARY_FIXTURE_PROFILE_ID ?? "").trim();
  if (!profileID) return null;
  const snapshotKey = requiredEnv("CARTULARY_FIXTURE_SNAPSHOT_KEY");
  const builderUnitID = requiredEnv("CARTULARY_FIXTURE_SNAPSHOT_BUILDER_UNIT_ID");
  const cloneOrdinal = Number.parseInt(requiredEnv("CARTULARY_FIXTURE_CLONE_ORDINAL"), 10);
  if (
    fixture.fixture_profile_id !== profileID ||
    fixture.snapshot_key !== snapshotKey ||
    fixture.builder_unit_id !== builderUnitID ||
    fixture.clone_ordinal !== cloneOrdinal
  ) {
    throw new Error("browser fixture metadata diverges from admitted snapshot lease");
  }
  const buildArtifact = path.join(
    runRoot(),
    "performance-fixtures",
    snapshotKey,
    "snapshot-build.json",
  );
  requireRegularNoSymlink(buildArtifact, "performance fixture build artifact");
  const build = JSON.parse(readFileSync(buildArtifact, "utf8"));
  validateSchemaSync(build.schema_id, build);
  if (
    build.schema_id !== validatePerformanceFixtureSnapshot.schemaID ||
    build.object_snapshot?.manifest_sha256 !== fixture.object_snapshot?.manifest_sha256 ||
    build.object_snapshot?.object_count !== fixture.object_snapshot?.object_count ||
    build.object_snapshot?.total_bytes !== fixture.object_snapshot?.total_bytes ||
    build.state !== "sealed" ||
    build.fixture_profile_id !== profileID ||
    build.snapshot_key !== snapshotKey ||
    build.builder_unit_id !== builderUnitID
  ) {
    throw new Error("browser stack requires its exact sealed snapshot build artifact");
  }
  const runtimeBundle = requiredEnv("CARTULARY_PERFORMANCE_FIXTURE_RUNTIME_BUNDLE");
  requireRegularNoSymlink(runtimeBundle, "private performance fixture runtime bundle");
  const bundle = JSON.parse(readFileSync(runtimeBundle, "utf8"));
  validateSchemaSync(bundle.schema_id, bundle);
  if (bundle.fixture_profile_id !== profileID || bundle.snapshot_key !== snapshotKey) {
    throw new Error("private runtime bundle diverges from admitted snapshot lease");
  }
  return {
    fixture_profile_id: profileID,
    snapshot_key: snapshotKey,
    builder_unit_id: builderUnitID,
    build_artifact_ref: relativeToRun(buildArtifact),
    build_artifact_sha256: sha256File(buildArtifact),
    clone_ordinal: cloneOrdinal,
    runtime_bundle_copied: true,
  };
}

function writeStack() {
  const diagnostic = diagnosticPath();
  const lease = path.join(sessionRoot(), "browser-stack-lease.json");
  const serviceAdmission = path.join(sessionRoot(), "service-admission.json");
  const metadataFile = requiredEnv("CARTULARY_WEB_E2E_TEST_SERVICES_METADATA_FILE");
  for (const [file, label] of [
    [diagnostic, "startup diagnostic"],
    [lease, "browser stack lease"],
    [serviceAdmission, "service admission proof"],
    [metadataFile, "browser fixture metadata"],
  ]) {
    requireRegularNoSymlink(file, label);
  }
  const terminalDiagnostic = JSON.parse(readFileSync(diagnostic, "utf8"));
  if (
    terminalDiagnostic.schema_id !== validateBrowserStartupDiagnostics.schemaID ||
    terminalDiagnostic.status !== "ready"
  ) {
    throw new Error("v8 stack publication requires a terminal ready diagnostic");
  }
  const fixture = JSON.parse(readFileSync(metadataFile, "utf8"));
  const artifact = resolveBrowserFrontendArtifact(repoRoot, requiredEnv("CARTULARY_BROWSER_STAGE"));
  const sealedFrontend = resolveFrontendArtifact(repoRoot, artifact.producer_report_key);
  const runtimeProfileFingerprint = normalizeDigest(
    requiredEnv("CARTULARY_WEB_E2E_RUNTIME_PROFILE_FINGERPRINT"),
    "runtime profile fingerprint",
  );
  const trustSHA = `sha256:${readBrowserTrustBundle(requiredEnv("CARTULARY_WEB_E2E_TLS_ROOT_CERTIFICATE")).sha256}`;
  const configurationFingerprint = canonicalDigest({
    tls_trust_sha256: trustSHA,
    runtime_profile_fingerprint: runtimeProfileFingerprint,
    api_origin: requiredEnv("CARTULARY_WEB_E2E_API_ORIGIN"),
    public_origin: requiredEnv("CARTULARY_WEB_E2E_PUBLIC_ORIGIN"),
    database_name: fixture.database_name,
    bucket: fixture.bucket,
  });
  const performanceFixture = performanceFixtureEvidence(fixture);
  const payload = {
    schema_id: validateWebE2eStack.schemaID,
    tls_trust_sha256: trustSHA,
    suite_id: identityEnv("CARTULARY_TEST_SUITE_ID"),
    browser_session_id: identityEnv("CARTULARY_BROWSER_SESSION_GROUP"),
    service_mode: requiredEnv("CARTULARY_TEST_SERVICES_CALL_MODE"),
    runtime_profile_id: identityEnv("CARTULARY_BROWSER_RUNTIME_PROFILE_ID"),
    configuration_fingerprint: configurationFingerprint,
    service_admission_ref: relativeToRun(serviceAdmission),
    service_admission_sha256: sha256File(serviceAdmission),
    postgres_identity: {
      database_name: String(fixture.database_name),
      template_database: requiredEnv("CARTULARY_PGTEST_TEMPLATE_DB"),
      schema_hash: normalizeDigest(
        requiredEnv("CARTULARY_PGTEST_SCHEMA_HASH"),
        "PostgreSQL schema hash",
      ),
      fixture_capability: "postgres_dedicated",
    },
    object_store_identity: {
      endpoint_origin: endpointOrigin(
        requiredEnv("CARTULARY_S3_OBJECT_PRIMARY_ENDPOINT"),
        requiredEnv("CARTULARY_S3_OBJECT_PRIMARY_SECURE"),
      ),
      bucket: String(fixture.bucket),
      fixture_generation: sha256File(metadataFile),
    },
    backend: {
      ...processProof(
        requiredEnv("CARTULARY_WEB_E2E_BACKEND_IDENTITY_SERVER_PID"),
        requiredEnv("CARTULARY_WEB_E2E_SERVER_PGID"),
      ),
      origin: requiredEnv("CARTULARY_WEB_E2E_API_ORIGIN"),
      port: Number.parseInt(requiredEnv("CARTULARY_WEB_E2E_BACKEND_PORT"), 10),
      ready_at: requiredEnv("CARTULARY_WEB_E2E_BACKEND_READY_AT"),
    },
    frontend: {
      ...processProof(
        requiredEnv("CARTULARY_WEB_E2E_VITE_PGID"),
        requiredEnv("CARTULARY_WEB_E2E_VITE_PGID"),
      ),
      origin: requiredEnv("CARTULARY_WEB_E2E_PUBLIC_ORIGIN"),
      port: Number.parseInt(requiredEnv("CARTULARY_WEB_E2E_FRONTEND_PORT"), 10),
      frontend_mode: "preview",
      frontend_command_kind: "vite-preview",
      build_artifact_ref: sealedFrontend.receiptRef,
      build_receipt_sha256: sealedFrontend.receiptDigest,
      build_artifact_sha256: sealedFrontend.receipt.content_digest,
      ready_at: requiredEnv("CARTULARY_WEB_E2E_FRONTEND_READY_AT"),
    },
    fixture_identity: {
      fixture_capability: "browser_stack",
      fixture_id: sha256File(metadataFile),
      scenario_id: identityEnv("CARTULARY_BROWSER_SESSION_GROUP"),
    },
    ...(performanceFixture ? { performance_fixture: performanceFixture } : {}),
    startup_diagnostics_ref: relativeToRun(diagnostic),
    startup_diagnostics_sha256: sha256File(diagnostic),
    lease_ref: relativeToRun(lease),
    lease_sha256: sha256File(lease),
    ready_at: new Date().toISOString(),
  };
  validateSchemaSync(payload.schema_id, payload);
  const output = path.join(sessionRoot(), "stack-v8.json");
  if (existsSync(output)) throw new Error("v8 browser stack evidence is immutable");
  atomicWrite(output, `${JSON.stringify(payload, null, 2)}\n`);
  return output;
}

function writeBackendGeneration(resetID, generationText) {
  if (!identityPattern.test(resetID)) throw new Error("backend generation reset ID is unsafe");
  const generation = Number.parseInt(generationText, 10);
  if (!Number.isSafeInteger(generation) || generation < 2) {
    throw new Error("backend generation must be an integer greater than one");
  }
  const stackPath = path.resolve(requiredEnv("CARTULARY_WEB_E2E_STACK_JSON_FILE"));
  requireOwnerOnlyRegular(stackPath, "base browser stack");
  const stack = JSON.parse(readFileSync(stackPath, "utf8"));
  validateSchemaSync(stack.schema_id, stack);
  if (stack.performance_fixture) {
    throw new Error("immutable performance fixture stacks cannot publish reset generations");
  }
  const payload = {
    schema_id: validateWebE2eBackendGeneration.schemaID,
    reset_id: resetID,
    generation,
    suite_id: identityEnv("CARTULARY_TEST_SUITE_ID"),
    browser_session_id: identityEnv("CARTULARY_BROWSER_SESSION_GROUP"),
    runtime_profile_id: identityEnv("CARTULARY_BROWSER_RUNTIME_PROFILE_ID"),
    configuration_fingerprint: stack.configuration_fingerprint,
    base_stack_ref: relativeToRun(stackPath),
    base_stack_sha256: sha256File(stackPath),
    backend: {
      ...processProof(
        requiredEnv("CARTULARY_WEB_E2E_BACKEND_IDENTITY_SERVER_PID"),
        requiredEnv("CARTULARY_WEB_E2E_SERVER_PGID"),
      ),
      origin: requiredEnv("CARTULARY_WEB_E2E_API_ORIGIN"),
      port: Number.parseInt(requiredEnv("CARTULARY_WEB_E2E_BACKEND_PORT"), 10),
      ready_at: requiredEnv("CARTULARY_WEB_E2E_BACKEND_READY_AT"),
    },
    created_at: new Date().toISOString(),
  };
  if (
    payload.suite_id !== stack.suite_id ||
    payload.browser_session_id !== stack.browser_session_id ||
    payload.runtime_profile_id !== stack.runtime_profile_id
  ) {
    throw new Error("backend generation identity does not match its base stack");
  }
  validateSchemaSync(payload.schema_id, payload);
  const directory = path.join(sessionRoot(), "backend-generations");
  mkdirSync(directory, { recursive: true, mode: 0o700 });
  const output = path.join(directory, `${resetID}.json`);
  if (existsSync(output)) throw new Error("backend generation evidence is immutable");
  atomicWrite(output, `${JSON.stringify(payload, null, 2)}\n`);

  const headPath = path.resolve(requiredEnv("CARTULARY_WEB_E2E_BACKEND_GENERATION_HEAD"));
  const runtimeRoot = path.resolve(requiredEnv("CARTULARY_WEB_E2E_RUNTIME_ROOT"));
  if (!headPath.startsWith(`${runtimeRoot}${path.sep}`)) {
    throw new Error("backend generation head must be beneath the private runtime root");
  }
  atomicWrite(headPath, `${JSON.stringify({
    artifact_ref: relativeToRun(output),
    artifact_sha256: sha256File(output),
    generation,
  }, null, 2)}\n`);
  return output;
}

function activeBackend(stack, stackPath) {
  const configuredHead = (process.env.CARTULARY_WEB_E2E_BACKEND_GENERATION_HEAD ?? "").trim();
  if (!configuredHead || !existsSync(configuredHead)) return { backend: stack.backend, reference: "" };
  const headPath = path.resolve(configuredHead);
  const runtimeRoot = path.resolve(requiredEnv("CARTULARY_WEB_E2E_RUNTIME_ROOT"));
  if (!headPath.startsWith(`${runtimeRoot}${path.sep}`)) {
    throw new Error("backend generation head escapes the private runtime root");
  }
  requireOwnerOnlyRegular(headPath, "backend generation head");
  const head = JSON.parse(readFileSync(headPath, "utf8"));
  const artifact = resolveRunArtifact(String(head.artifact_ref ?? ""));
  requireOwnerOnlyRegular(artifact, "backend generation evidence");
  if (sha256File(artifact) !== head.artifact_sha256) {
    throw new Error("backend generation head digest mismatch");
  }
  const generation = JSON.parse(readFileSync(artifact, "utf8"));
  validateSchemaSync(generation.schema_id, generation);
  if (
    generation.schema_id !== validateWebE2eBackendGeneration.schemaID ||
    generation.base_stack_ref !== relativeToRun(stackPath) ||
    generation.base_stack_sha256 !== sha256File(stackPath) ||
    generation.suite_id !== stack.suite_id ||
    generation.browser_session_id !== stack.browser_session_id ||
    generation.runtime_profile_id !== stack.runtime_profile_id ||
    generation.configuration_fingerprint !== stack.configuration_fingerprint ||
    generation.generation !== head.generation
  ) {
    throw new Error("backend generation does not match its base stack");
  }
  return { backend: generation.backend, reference: head.artifact_ref };
}

function verifyProcessProof(proof, label) {
  const current = processProof(proof.pid, proof.process_group_id);
  for (const key of [
    "pid",
    "process_group_id",
    "boot_id",
    "start_time_ticks",
    "effective_uid",
    "executable_device",
    "executable_inode",
    "executable_sha256",
  ]) {
    if (current[key] !== proof[key]) {
      throw new Error(`browser v8 attachment ${label} process proof mismatch`);
    }
  }
}

// The stack's process attestation: what the fixture broker proved, bound to
// the exact stack and the backend generation the stack is serving. It is
// computed from files alone, so a confined group can recompute it.
function processAttestation(stackPath, backendReference) {
  return canonicalDigest({ stack_sha256: sha256File(stackPath), backend_generation_ref: backendReference });
}

// Proves the stack's live backend and frontend processes and returns the
// attestation a group attaching through a lease checks. The fixture broker
// runs this outside every unit, immediately before it hands a lease over: a
// group confined to its key cannot inspect processes outside its domain
// (TH-HARNESS-REQ-876, G116).
export function proveStackProcesses(stackPath) {
  const resolvedStack = path.resolve(stackPath);
  if (resolvedStack !== path.join(sessionRoot(), "stack-v8.json")) {
    throw new Error("browser stack path does not identify the current session");
  }
  requireRegularNoSymlink(resolvedStack, "v8 browser stack");
  const stack = JSON.parse(readFileSync(resolvedStack, "utf8"));
  assertSchema(validateWebE2eStack, stack);
  const currentBackend = activeBackend(stack, resolvedStack);
  verifyProcessProof(currentBackend.backend, "backend");
  verifyProcessProof(stack.frontend, "frontend");
  return processAttestation(resolvedStack, currentBackend.reference);
}

function resolveRunArtifact(reference) {
  const resolved = path.resolve(runRoot(), reference);
  const root = runRoot();
  if (!resolved.startsWith(`${root}${path.sep}`)) {
    throw new Error(`run artifact reference escapes run root: ${reference}`);
  }
  return resolved;
}

function shellQuote(value) {
  return `'${String(value).replaceAll("'", "'\"'\"'")}'`;
}

// A group attaching through a fixture lease checks the broker's process
// attestation; a local attachment outside a lease (a local session, UI
// review) proves the processes itself.
export function attachmentAssignments(stackPath, { processes = "prove" } = {}) {
  if (!["prove", "attested"].includes(processes)) throw new Error("unknown process proof mode");
  const resolvedStack = path.resolve(stackPath);
  const expectedRoot = sessionRoot();
  const runtimeRoot = path.resolve(requiredEnv("CARTULARY_WEB_E2E_RUNTIME_ROOT"));
  const playwrightStateDir = path.resolve(requiredEnv("CARTULARY_PLAYWRIGHT_STATE_DIR"));
  if (!playwrightStateDir.startsWith(`${runtimeRoot}${path.sep}`)) {
    throw new Error("Playwright state must be beneath the private browser runtime root");
  }
  if (
    resolvedStack !== path.join(expectedRoot, "stack-v8.json") ||
    !resolvedStack.startsWith(`${runRoot()}${path.sep}`)
  ) {
    throw new Error("browser stack path does not identify the current session");
  }
  requireRegularNoSymlink(resolvedStack, "v8 browser stack");
  const stack = JSON.parse(readFileSync(resolvedStack, "utf8"));
  assertSchema(validateWebE2eStack, stack);
  const trustFile = path.join(runtimeRoot, "tls", "trust.pem");
  if (`sha256:${readBrowserTrustBundle(trustFile).sha256}` !== stack.tls_trust_sha256) throw new Error("browser fixture trust identity mismatch");
  const currentBackend = activeBackend(stack, resolvedStack);
  const expected = {
    suite_id: identityEnv("CARTULARY_TEST_SUITE_ID"),
    browser_session_id: identityEnv("CARTULARY_BROWSER_SESSION_GROUP"),
    runtime_profile_id: identityEnv("CARTULARY_BROWSER_RUNTIME_PROFILE_ID"),
  };
  for (const [key, value] of Object.entries(expected)) {
    if (stack[key] !== value) {
      throw new Error(`browser v8 attachment ${key} mismatch`);
    }
  }
  for (const [referenceKey, digestKey] of [
    ["service_admission_ref", "service_admission_sha256"],
    ["startup_diagnostics_ref", "startup_diagnostics_sha256"],
    ["lease_ref", "lease_sha256"],
  ]) {
    const artifact = resolveRunArtifact(stack[referenceKey]);
    if (sha256File(artifact) !== stack[digestKey]) {
      throw new Error(`browser v8 attachment ${referenceKey} digest mismatch`);
    }
  }
  const retainedLease = JSON.parse(
    readFileSync(resolveRunArtifact(stack.lease_ref), "utf8"),
  );
  validateSchemaSync(retainedLease.schema_id, retainedLease);
  if (
    retainedLease.schema_id !== validateWebE2eStackLease.schemaID ||
    retainedLease.suite_id !== expected.suite_id ||
    retainedLease.browser_session_id !== expected.browser_session_id ||
    retainedLease.runtime_profile_id !== expected.runtime_profile_id
  ) {
    throw new Error("browser v8 attachment retained lease identity mismatch");
  }
  if (stack.performance_fixture) {
    const active = stack.performance_fixture;
    if (
      active.fixture_profile_id !== requiredEnv("CARTULARY_FIXTURE_PROFILE_ID") ||
      active.snapshot_key !== requiredEnv("CARTULARY_FIXTURE_SNAPSHOT_KEY") ||
      active.builder_unit_id !== requiredEnv("CARTULARY_FIXTURE_SNAPSHOT_BUILDER_UNIT_ID") ||
      active.clone_ordinal !== Number.parseInt(requiredEnv("CARTULARY_FIXTURE_CLONE_ORDINAL"), 10)
    ) {
      throw new Error("browser v8 attachment performance fixture identity mismatch");
    }
    const buildArtifact = resolveRunArtifact(active.build_artifact_ref);
    if (sha256File(buildArtifact) !== active.build_artifact_sha256) {
      throw new Error("browser v8 attachment performance fixture build digest mismatch");
    }
    const build = JSON.parse(readFileSync(buildArtifact, "utf8"));
    validateSchemaSync(build.schema_id, build);
    if (
      build.state !== "sealed" ||
      build.fixture_profile_id !== active.fixture_profile_id ||
      build.snapshot_key !== active.snapshot_key ||
      build.builder_unit_id !== active.builder_unit_id
    ) {
      throw new Error("browser v8 attachment does not reference its exact sealed build");
    }
    const runtimeBundle = requiredEnv("CARTULARY_PERFORMANCE_FIXTURE_RUNTIME_BUNDLE");
    requireRegularNoSymlink(runtimeBundle, "private performance fixture runtime bundle");
    const bundle = JSON.parse(readFileSync(runtimeBundle, "utf8"));
    validateSchemaSync(bundle.schema_id, bundle);
    if (
      bundle.fixture_profile_id !== active.fixture_profile_id ||
      bundle.snapshot_key !== active.snapshot_key
    ) {
      throw new Error("browser v8 attachment runtime bundle identity mismatch");
    }
  }
  const serviceAdmission = JSON.parse(
    readFileSync(resolveRunArtifact(stack.service_admission_ref), "utf8"),
  );
  validateSchemaSync(serviceAdmission.schema_id, serviceAdmission);
  if (
    serviceAdmission.schema_id !== validateTestServicesBrowserAdmission.schemaID ||
    serviceAdmission.suite_id !== stack.suite_id ||
    serviceAdmission.browser_session_id !== stack.browser_session_id ||
    serviceAdmission.required_services.join("\0") !== "object_store\0postgres"
  ) {
    throw new Error("browser v8 attachment service-admission identity mismatch");
  }
  const provisioning=serviceAdmission.postgres_provisioning;
  if (provisioning.postgres_isolation!=="exclusive" || provisioning.postgres_isolation!==requiredEnv("CARTULARY_PGTEST_ISOLATION") || provisioning.allocation_ref!==requiredEnv("CARTULARY_PGTEST_ALLOCATION_REF") || provisioning.generation!==requiredEnv("CARTULARY_PGTEST_GENERATION") || provisioning.policy_digest!==requiredEnv("CARTULARY_PGTEST_PROVISIONING_DIGEST") || provisioning.template_digest!==requiredEnv("CARTULARY_PGTEST_TEMPLATE_DIGEST")) throw new Error("browser cluster binding mismatch");
  const diagnostic = JSON.parse(
    readFileSync(resolveRunArtifact(stack.startup_diagnostics_ref), "utf8"),
  );
  validateSchemaSync(diagnostic.schema_id, diagnostic);
  if (
    diagnostic.status !== "ready" ||
    diagnostic.suite_id !== stack.suite_id ||
    diagnostic.browser_session_id !== stack.browser_session_id ||
    diagnostic.runtime_profile_id !== stack.runtime_profile_id
  ) {
    throw new Error("browser v8 attachment diagnostic identity mismatch");
  }
  if (
    stack.postgres_identity.schema_hash !==
      normalizeDigest(
        requiredEnv("CARTULARY_PGTEST_SCHEMA_HASH"),
        "active PostgreSQL schema hash",
      ) ||
    stack.postgres_identity.template_database !==
      requiredEnv("CARTULARY_PGTEST_TEMPLATE_DB") ||
    stack.object_store_identity.bucket !==
      requiredEnv("CARTULARY_S3_OBJECT_PRIMARY_BUCKET") ||
    stack.object_store_identity.endpoint_origin !==
      endpointOrigin(
        requiredEnv("CARTULARY_S3_OBJECT_PRIMARY_ENDPOINT"),
        requiredEnv("CARTULARY_S3_OBJECT_PRIMARY_SECURE"),
      )
  ) {
    throw new Error("browser v8 attachment active service identity mismatch");
  }
  const artifact = resolveBrowserFrontendArtifact(repoRoot, requiredEnv("CARTULARY_BROWSER_STAGE"));
  validateFrontendAttachment(repoRoot, artifact, stack.frontend);
  if (processes === "attested") {
    if (requiredEnv("CARTULARY_WEB_E2E_PROCESS_ATTESTATION") !== processAttestation(resolvedStack, currentBackend.reference)) {
      throw new Error("browser v8 attachment process attestation mismatch");
    }
  } else {
    verifyProcessProof(currentBackend.backend, "backend");
    verifyProcessProof(stack.frontend, "frontend");
  }
  mkdirSync(playwrightStateDir, { recursive: true, mode: 0o700 });
  const stateDirInfo = lstatSync(playwrightStateDir);
  if (!stateDirInfo.isDirectory() || stateDirInfo.isSymbolicLink()) {
    throw new Error(
      "browser v8 attachment Playwright state path must be a non-symlink directory",
    );
  }
  return {
    CARTULARY_WEB_E2E_ATTACHMENT_VALIDATED: "1",
    CARTULARY_WEB_E2E_TLS_ROOT_CERTIFICATE: trustFile,
    CARTULARY_WEB_E2E_TLS_TRUST_SHA256: stack.tls_trust_sha256,
    NODE_EXTRA_CA_CERTS: trustFile,
    CARTULARY_PLAYWRIGHT_EXTERNAL_SERVER: "1",
    CARTULARY_PLAYWRIGHT_STATE_DIR: playwrightStateDir,
    CARTULARY_WEB_E2E_STACK_JSON_FILE: resolvedStack,
    CARTULARY_WEB_E2E_API_ORIGIN: currentBackend.backend.origin,
    CARTULARY_WEB_E2E_PUBLIC_ORIGIN: stack.frontend.origin,
    CARTULARY_WEB_E2E_RUNTIME_PROFILE_ID: stack.runtime_profile_id,
    CARTULARY_WEB_E2E_RUNTIME_PROFILE_FINGERPRINT:
      process.env.CARTULARY_WEB_E2E_RUNTIME_PROFILE_FINGERPRINT ?? "",
    CARTULARY_WEB_E2E_STARTUP_DIAGNOSTICS: resolveRunArtifact(
      stack.startup_diagnostics_ref,
    ),
    CARTULARY_WEB_E2E_STARTUP_DIAGNOSTICS_REF: stack.startup_diagnostics_ref,
    CARTULARY_WEB_E2E_STARTUP_DIAGNOSTICS_SHA256:
      stack.startup_diagnostics_sha256,
    CARTULARY_WEB_E2E_STACK_SHA256: sha256File(resolvedStack),
    ...(stack.performance_fixture
      ? {
          ...browserBindingEnvironment({
            fixtureProfile: stack.performance_fixture.fixture_profile_id,
            snapshotKey: stack.performance_fixture.snapshot_key,
            snapshotBuilderUnit: stack.performance_fixture.builder_unit_id,
            cloneOrdinal: String(stack.performance_fixture.clone_ordinal),
          }),
          CARTULARY_PERFORMANCE_FIXTURE_RUNTIME_BUNDLE:
            requiredEnv("CARTULARY_PERFORMANCE_FIXTURE_RUNTIME_BUNDLE"),
        }
      : {}),
  };
}

function attach(stackPath) {
  const assignments = attachmentAssignments(stackPath);
  process.stdout.write(
    Object.entries(assignments)
      .map(([key, value]) => `${key}=${shellQuote(value)}; export ${key}`)
      .join("\n") + "\n",
  );
}

function main(argv) {
  const [command, ...args] = argv;
  if (command === "frontend-artifact" && args.length === 0) {
    const artifact = resolveBrowserFrontendArtifact(repoRoot, requiredEnv("CARTULARY_BROWSER_STAGE"));
    process.stdout.write(resolveFrontendArtifact(repoRoot, artifact.producer_report_key).directory + "\n");
    return;
  }
  if (command === "event" && (args.length === 2 || args.length === 4)) {
    appendEvent(args[0], args[1], args[2], args[3]);
    return;
  }
  if (command === "terminal" && (args.length === 2 || args.length === 4)) {
    if (!["ready", "failed"].includes(args[0])) throw new Error(usage());
    terminal(args[0], args[1], args[2], args[3]);
    return;
  }
  if (command === "write-service-admission" && args.length === 0) {
    writeServiceAdmission();
    return;
  }
  if (command === "lease" && args.length === 0) {
    writeLease();
    return;
  }
  if (command === "stack" && args.length === 0) {
    process.stdout.write(`${writeStack()}\n`);
    return;
  }
  if (command === "backend-generation" && args.length === 2) {
    process.stdout.write(`${writeBackendGeneration(args[0], args[1])}\n`);
    return;
  }
  if (command === "attach" && args.length === 1) {
    attach(args[0]);
    return;
  }
  if (command === "attach-json" && args.length === 1) {
    process.stdout.write(
      `${JSON.stringify(attachmentAssignments(args[0]))}\n`,
    );
    return;
  }
  throw new Error(usage());
}

const invokedPath = process.argv[1] ? path.resolve(process.argv[1]) : "";
if (invokedPath === fileURLToPath(import.meta.url)) {
  try {
    main(process.argv.slice(2));
  } catch (error) {
    process.stderr.write(`${error instanceof Error ? error.message : String(error)}\n`);
    process.exitCode = error instanceof Error && error.message === usage() ? 2 : 1;
  }
}
