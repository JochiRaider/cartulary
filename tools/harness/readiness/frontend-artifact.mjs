import { createHash, randomUUID } from "node:crypto";
import { childEnvironment } from "../runtime/child-environment.mjs";
import { execFileSync } from "../workspace/child-process.mjs";
import {
  chmodSync, cpSync, existsSync, lstatSync, mkdirSync, mkdtempSync,
  readFileSync, readdirSync, renameSync, rmSync, writeFileSync,
} from "node:fs";
import path from "node:path";
import { fileURLToPath } from "node:url";
import { publicExitCodeForFailure } from "../contract/failure-taxonomy.mjs";
import { validateSchemaSync } from "../contract/schema-registry.mjs";
import { parseStrictJSON } from "../contract/strict-json.mjs";
import { CommandFailure, reportCommandFailure } from "../runtime/command-failure.mjs";
import { loadExecutionTopology } from "../generated-artifacts/execution-topology.mjs";
import { runPrivateCapturedProcess } from "../runtime/private-child-process.mjs";
import { borrowRuntime, createRuntime, runtimeEnvironment, runtimeHandleEnvironment } from "../runtime/session-client.mjs";
import { launchEnvironment } from "../runtime/launch-context.mjs";
import { buildSourceSnapshot } from "../test-catalog/index.mjs";
import { producerInvocation, readProducerRegistry } from "../execution/producers.mjs";
import validateFrontendBuildArtifact from "../contract/generated/schema-validators/validateCartularyFrontendBuildArtifact.cjs";

const root = path.resolve(path.dirname(fileURLToPath(import.meta.url)), "../../..");
const digest = (bytes) => `sha256:${createHash("sha256").update(bytes).digest("hex")}`;

export function frontendRunRoot(repoRoot = root, environment = process.env) {
  const runID = environment.CARTULARY_TEST_RUN_ID;
  if (!/^[A-Za-z0-9_.-]+$/u.test(runID ?? "")) throw new Error("frontend artifact requires run identity");
  return path.resolve(repoRoot, environment.CARTULARY_TEST_RESULTS_DIR || ".cartulary/test-results", runID);
}

function artifactProfile(repoRoot, target) {
  const entries = Object.entries(loadExecutionTopology({ root: repoRoot }).browserBatch.frontend_artifacts);
  const match = entries.find(([, value]) => value.producer_report_key === target);
  if (!match) throw new Error("unknown frontend artifact producer");
  return { id: match[0], ...match[1] };
}

function producerIdentity(repoRoot, target) {
  const id = artifactProfile(repoRoot, target).producer_operation;
  if (!id) throw new Error("frontend producer has no canonical operation");
  return `operation:${id}`;
}

export function frontendContentDigest(directory, { seal = false } = {}) {
  const hash = createHash("sha256");
  const walk = (current) => {
    const info = lstatSync(current);
    if (info.uid !== process.getuid() || info.isSymbolicLink() || !info.isDirectory()) throw new Error("frontend artifact directory must not be a symlink");
    if (seal) chmodSync(current, 0o700);
    else if ((info.mode & 0o777) !== 0o700) throw new Error("frontend artifact directory must be owner-only");
    for (const name of readdirSync(current).sort()) {
      const file = path.join(current, name);
      const relative = path.relative(directory, file).replaceAll(path.sep, "/");
      const entry = lstatSync(file);
      if (entry.uid !== process.getuid() || entry.isSymbolicLink()) throw new Error("frontend artifact contains an unowned entry or symlink");
      if (entry.isDirectory()) {
        hash.update(`${JSON.stringify(["directory", relative])}\n`);
        walk(file);
      } else if (entry.isFile()) {
        if (entry.nlink !== 1) throw new Error("frontend artifact must not share a file inode");
        if (seal) chmodSync(file, 0o600);
        else if ((entry.mode & 0o777) !== 0o600) throw new Error("frontend artifact file must be owner-only");
        hash.update(`${JSON.stringify(["file", relative, digest(readFileSync(file))])}\n`);
      } else throw new Error("frontend artifact contains an unsupported entry");
    }
  };
  walk(directory);
  return `sha256:${hash.digest("hex")}`;
}

function provenance(repoRoot, runRoot) {
  const manifest = path.join(runRoot, "run-manifest.json");
  if (existsSync(manifest)) {
    const value = JSON.parse(readFileSync(manifest, "utf8"));
    return { source_digest: value.source_digest, toolchain_digest: value.toolchain_digest };
  }
  return {
    source_digest: buildSourceSnapshot(repoRoot).digest,
    toolchain_digest: digest(readFileSync(path.join(repoRoot, "tools/toolchain_pins.json"))),
  };
}

export function resolveFrontendArtifact(repoRoot, target, environment = process.env) {
  try { return resolveArtifact(repoRoot, target, environment); }
  catch (error) {
    throw new CommandFailure(error.message, { failure_class: "artifact", failure_reason: "artifact_error" }, { cause: error });
  }
}

function resolveArtifact(repoRoot, target, environment) {
  const runRoot = frontendRunRoot(repoRoot, environment);
  const runtime = borrowRuntime({ repoRoot, runRoot, environment });
  const profile = artifactProfile(repoRoot, target);
  const receiptRef = `${target}/frontend-artifact.json`;
  const receiptPath = path.join(runRoot, receiptRef);
  const receiptParent = lstatSync(path.dirname(receiptPath));
  if (!receiptParent.isDirectory() || receiptParent.isSymbolicLink() || receiptParent.uid !== process.getuid() || (receiptParent.mode & 0o777) !== 0o700) throw new Error("frontend receipt directory must be owner-only and not a symlink");
  const info = lstatSync(receiptPath);
  if (!info.isFile() || info.isSymbolicLink() || info.uid !== process.getuid() || info.nlink !== 1 || (info.mode & 0o777) !== 0o600 || info.size > 4096) throw new Error("frontend artifact receipt must be regular and owner-only");
  const receiptBytes = readFileSync(receiptPath);
  const receipt = parseStrictJSON(receiptBytes.toString("utf8"));
  validateSchemaSync(receipt.schema_id, receipt);
  const expected = {
    schema_id: validateFrontendBuildArtifact.schemaID,
    run_id: runtime.runID,
    artifact_id: profile.id,
    producer_unit_id: producerIdentity(repoRoot, target),
    ...provenance(repoRoot, runRoot),
  };
  for (const [key, value] of Object.entries(expected)) {
    if (receipt[key] !== value) throw new Error(`frontend artifact ${key} mismatch`);
  }
  const directory = runtime.privatePath(`frontend-${profile.id}`);
  for (const entry of profile.entries) {
    const file = lstatSync(path.join(directory, entry));
    if (!file.isFile() || file.isSymbolicLink()) throw new Error("frontend artifact required entry is missing or invalid");
  }
  if (frontendContentDigest(directory) !== receipt.content_digest) throw new Error("frontend build digest mismatch");
  return { directory, receipt, receiptRef, receiptDigest: digest(receiptBytes) };
}

// The completed private directory is the source for conventional packaging
// outputs. Browser readers never resolve this mutable publication path.
export function publishFrontendOutput(directory, destination) {
  if (lstatSync(destination, { throwIfNoEntry: false })?.isSymbolicLink()) throw new Error("frontend publication must not replace a symlink");
  const parent = path.dirname(destination);
  const staging = mkdtempSync(path.join(parent, ".frontend-publish-"));
  const previous = `${staging}-previous`;
  let published = false;
  try {
    cpSync(directory, staging, { recursive: true });
    if (existsSync(destination)) renameSync(destination, previous);
    try { renameSync(staging, destination); published = true; }
    catch (error) {
      if (existsSync(previous) && !existsSync(destination)) renameSync(previous, destination);
      throw error;
    }
  } finally {
    rmSync(staging, { recursive: true, force: true });
    if (published) rmSync(previous, { recursive: true, force: true });
  }
}

const claims = new WeakMap();

export function claimFrontendProducer(runtime, profile) {
  try { mkdirSync(runtime.privatePath(`frontend-producer-${profile.id}`), { mode: 0o700 }); }
  catch (error) {
    if (error.code !== "EEXIST") throw error;
    throw new CommandFailure("frontend producer already admitted for this run/profile", { failure_class: "harness", failure_reason: "scheduler_accounting_error" });
  }
  const claim = Object.freeze({});
  claims.set(claim, { root: runtime.root, profile: profile.id, sealed: false });
  return claim;
}

export function sealFrontendArtifact({ repoRoot, runRoot, runtime, profile, staging, claim }) {
  if (path.dirname(path.resolve(staging)) !== path.dirname(runtime.privatePath("frontend-staging"))) throw new Error("frontend staging must belong to its private detail root");
  for (const entry of profile.entries) {
    const info = lstatSync(path.join(staging, entry));
    if (!info.isFile() || info.isSymbolicLink()) throw new Error("frontend artifact required entry is invalid");
  }
  const receipt = {
    schema_id: validateFrontendBuildArtifact.schemaID,
    run_id: runtime.runID,
    artifact_id: profile.id,
    producer_unit_id: producerIdentity(repoRoot, profile.producer_report_key),
    ...provenance(repoRoot, runRoot),
    content_digest: frontendContentDigest(staging, { seal: true }),
  };
  validateSchemaSync(receipt.schema_id, receipt);
  // Direct sealing is used by fixture builders; the compiler path supplies its
  // claim acquired before any build work. Both paths share exclusive admission.
  const admitted = claim ?? claimFrontendProducer(runtime, profile);
  const state = claims.get(admitted);
  if (!state || state.root !== runtime.root || state.profile !== profile.id || state.sealed) {
    throw new CommandFailure("invalid or consumed frontend producer claim", { failure_class: "harness", failure_reason: "scheduler_accounting_error" });
  }
  state.sealed = true;
  const directory = runtime.privatePath(`frontend-${profile.id}`);
  const receiptDir = path.join(runRoot, profile.producer_report_key);
  mkdirSync(receiptDir, { recursive: true, mode: 0o700 });
  const parent = lstatSync(receiptDir);
  if (!parent.isDirectory() || parent.isSymbolicLink() || parent.uid !== process.getuid() || (parent.mode & 0o777) !== 0o700) throw new Error("unsafe frontend receipt directory");
  if (lstatSync(directory, { throwIfNoEntry: false }) || lstatSync(path.join(receiptDir, "frontend-artifact.json"), { throwIfNoEntry: false })) throw new Error("frontend publication destination already exists");
  renameSync(staging, directory);
  const temporary = path.join(receiptDir, `.frontend-artifact-${randomUUID()}.json`);
  try {
    writeFileSync(temporary, `${JSON.stringify(receipt, null, 2)}\n`, { flag: "wx", mode: 0o600 });
    renameSync(temporary, path.join(receiptDir, "frontend-artifact.json"));
  } finally { rmSync(temporary, { force: true }); }
  return directory;
}

// webProducer names the registered web bundle producer of a frontend target.
function webProducer(repoRoot, target) {
  const producers = readProducerRegistry(repoRoot).producers.filter((entry) => entry.kind === "web_bundle" && entry.target === target);
  if (producers.length !== 1) throw new Error(`frontend target ${target} has no single web bundle producer`);
  return producers[0].id;
}

// The artifact store renders a bundle once per key (P5-3c). The run's
// producer obtains the sealed root through the store, building only when no
// root has the key, and copies it into the run's private staging, where it is
// sealed and receipted like any build.
async function build(target) {
  const profile = artifactProfile(root, target);
  const producer = webProducer(root, target);
  const runRoot = frontendRunRoot();
  mkdirSync(runRoot, { recursive: true, mode: 0o700 });
  const owned = !process.env.CARTULARY_HARNESS_SUITE_RUNTIME_ROOT;
  const runtime = owned
    ? createRuntime({ repoRoot: root, runRoot, runID: process.env.CARTULARY_TEST_RUN_ID })
    : borrowRuntime({ repoRoot: root, runRoot });
  let staging, buildFailure;
  try {
    const claim = claimFrontendProducer(runtime, profile);
    const expectedProvenance = provenance(root, runRoot);
    const validateBuildInputs = () => {
      if (buildSourceSnapshot(root).digest !== expectedProvenance.source_digest ||
        digest(readFileSync(path.join(root, "tools/toolchain_pins.json"))) !== expectedProvenance.toolchain_digest) {
        throw new Error("frontend build inputs changed after the run source snapshot");
      }
    };
    staging = mkdtempSync(runtime.privatePath(`frontend-staging-${profile.id}-`));
    const rootsFile = `${staging}.roots.json`;
    validateBuildInputs();
    const caches = Object.fromEntries([["GOCACHE", "GO_CACHE_DIR"], ["GOMODCACHE", "GO_MOD_CACHE_DIR"], ["GOTMPDIR", "GO_TMP_DIR"]].map(([name, variable]) => {
      const directory = process.env[variable];
      if (!directory || !path.isAbsolute(directory)) throw new Error(`${variable} is required`);
      mkdirSync(directory, { recursive: true });
      return [name, directory];
    }));
    const launcher = producerInvocation(root, process.env, ["--roots", rootsFile, producer]);
    const produced = await runPrivateCapturedProcess(launcher.command, launcher.args, {
      producer: "private_capture", dependencies: [], cwd: root, repoRoot: root, runRoot,
      env: childEnvironment(process.env, { pass: [...runtimeEnvironment, ...launchEnvironment, "NODE_BIN", "NODE_RUNTIME_DIR", "PNPM", "GO", "GO_CACHE_DIR", "GO_MOD_CACHE_DIR", "GO_TMP_DIR"],
        set: { ...runtimeHandleEnvironment(runtime), ...caches, NODE_BIN: process.env.NODE_BIN || process.execPath } }),
    });
    let productionError;
    try {
      process.stdout.write(produced.stdout); process.stderr.write(produced.stderr);
      if (produced.signal) throw new CommandFailure("frontend compiler interrupted", { failure_class: "interrupted", failure_reason: "cancelled_or_interrupted" });
      if (produced.status !== 0) throw new CommandFailure(`frontend build failed with status ${produced.status}`, { failure_class: "harness", failure_reason: "tool_diagnostic_failure" });
    } catch (error) { productionError = error; throw error; }
    finally {
      try { produced.cleanup(); } catch (error) {
        if (!productionError) throw error;
        (productionError.cleanupFailures ??= []).push(error);
      }
    }
    const sealedRoot = JSON.parse(readFileSync(rootsFile, "utf8"))[producer];
    rmSync(rootsFile, { force: true });
    if (typeof sealedRoot !== "string" || !path.isAbsolute(sealedRoot)) throw new Error("the web bundle producer reported no root");
    cpSync(sealedRoot, staging, { recursive: true });
    validateBuildInputs();
    const directory = sealFrontendArtifact({ repoRoot: root, runRoot, runtime, profile, staging, claim });
    const lockRoot = path.join(root, ".cache/cartulary");
    mkdirSync(lockRoot, { recursive: true, mode: 0o700 });
    // Only the brief conventional-output publication is serialized. Builds and
    // every browser consumer continue independently on their private artifacts.
    execFileSync("flock", ["-x", path.join(lockRoot, "frontend-publication.lock"),
      process.execPath, fileURLToPath(import.meta.url), "publish", target, directory], { stdio: "inherit" });
  } catch (error) { buildFailure = error; throw error; }
  finally {
    try {
      // Failed borrowed staging remains with its native owner; native close
      // rejects deletion if any recorded compiler still owns a resource.
      if (!buildFailure && staging) rmSync(staging, { recursive: true, force: true });
      runtime.close();
    } catch (error) {
      if (!buildFailure) throw error;
      (buildFailure.cleanupFailures ??= []).push(error);
    }
  }
}

if (process.argv[1] && path.resolve(process.argv[1]) === fileURLToPath(import.meta.url)) {
  const [operation, target, ...args] = process.argv.slice(2);
  try {
    if (operation === "build" && args.length === 0) await build(target);
    else if (operation === "publish") publishFrontendOutput(args[0], path.join(root, artifactProfile(root, target).path));
    else if (operation === "resolve") process.stdout.write(`${resolveFrontendArtifact(root, target).directory}\n`);
    else throw new Error("usage: frontend-artifact.mjs build <target> | resolve <target>");
  } catch (error) {
    const failure = reportCommandFailure(root, error, { failure_class: "artifact", failure_reason: "artifact_error" });
    process.stderr.write(`frontend artifact: ${error.message}\n`);
    process.exitCode = publicExitCodeForFailure(failure);
  }
}
