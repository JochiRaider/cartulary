#!/usr/bin/env node

import { existsSync, readFileSync } from "node:fs";
import path from "node:path";
import process from "node:process";
import { fileURLToPath } from "node:url";

import { publicExitCodeForFailure } from "../contract/failure-taxonomy.mjs";
import { validateSchemaSync } from "../contract/schema-registry.mjs";
import { CommandFailure, reportCommandFailure } from "../runtime/command-failure.mjs";
import { runPrivateCapturedProcess } from "../runtime/private-child-process.mjs";
import {
  loadPerformanceFixtureSnapshotRegistry,
  snapshotKey,
} from "./index.mjs";
import validatePerformanceFixtureBuildDiagnostics from "../contract/generated/schema-validators/validateCartularyPerformanceFixtureBuildDiagnostics.cjs";
import { assertSchema } from "../contract/schema-validation.mjs";

const scriptDir = path.dirname(fileURLToPath(import.meta.url));
const repoRoot = path.resolve(scriptDir, "../../..");

function parseArgs(argv) {
  const values = new Map();
  for (let index = 0; index < argv.length; index += 2) {
    const flag = argv[index];
    const value = argv[index + 1];
    if (!new Set(["--fixture-profile", "--snapshot-key"]).has(flag) || !value) {
      throw new Error("usage: snapshot-builder-cli.mjs --fixture-profile <id> --snapshot-key <key>");
    }
    if (values.has(flag)) throw new Error(`duplicate ${flag}`);
    values.set(flag, value);
  }
  if (values.size !== 2) {
    throw new Error("usage: snapshot-builder-cli.mjs --fixture-profile <id> --snapshot-key <key>");
  }
  return {
    fixtureProfileID: values.get("--fixture-profile"),
    snapshotKey: values.get("--snapshot-key"),
  };
}

function requiredEnv(name) {
  const value = String(process.env[name] ?? "").trim();
  if (!value) throw new Error(`${name} is required`);
  return value;
}

function runRoot() {
  const root = requiredEnv("CARTULARY_TEST_RESULTS_DIR");
  const runID = requiredEnv("CARTULARY_TEST_RUN_ID");
  if (!/^[A-Za-z0-9_.-]+$/u.test(runID)) throw new Error("unsafe test run identity");
  return path.resolve(repoRoot, root, runID);
}

function validateExisting(file, expected) {
  const artifact = JSON.parse(readFileSync(file, "utf8"));
  validateSchemaSync(artifact.schema_id, artifact);
  for (const [key, value] of Object.entries(expected)) {
    if (artifact[key] !== value) throw new Error(`existing snapshot build ${key} mismatch`);
  }
  if (artifact.state !== "sealed") throw new Error("existing snapshot build is not sealed");
}

function validateDiagnostics(file, expected) {
  const artifact = JSON.parse(readFileSync(file, "utf8"));
  assertSchema(validatePerformanceFixtureBuildDiagnostics, artifact);
  for (const [key, value] of Object.entries(expected)) {
    if (artifact[key] !== value) throw new Error(`existing fixture build diagnostics ${key} mismatch`);
  }
  if (artifact.state !== "sealed") throw new Error("existing fixture build diagnostics are not sealed");
  if (artifact.construction_count !== 1) {
    throw new Error("existing fixture build diagnostics must prove one construction");
  }
}

export async function runSnapshotBuilder(argv) {
  const args = parseArgs(argv);
  const registry = loadPerformanceFixtureSnapshotRegistry(repoRoot);
  const profile = registry.profiles.get(args.fixtureProfileID);
  if (profile?.status !== "active") throw new Error("fixture profile is not active");
  // The builder embeds the migrations and refuses a digest that is not theirs.
  const migrationDigest = requiredEnv("CARTULARY_FIXTURE_MIGRATION_DIGEST");
  const expectedKey = snapshotKey(profile, migrationDigest);
  if (args.snapshotKey !== expectedKey) throw new Error("snapshot key does not match canonical profile input");
  const builderUnitID = requiredEnv("CARTULARY_FIXTURE_SNAPSHOT_BUILDER_UNIT_ID");
  const expected = {
    fixture_profile_id: profile.fixture_profile_id,
    snapshot_key: expectedKey,
    migration_digest: migrationDigest,
    source_contract_digest: profile.source_contract_digest,
    builder_unit_id: builderUnitID,
  };
  const artifact = path.join(runRoot(), "performance-fixtures", expectedKey, "snapshot-build.json");
  const diagnostics = path.join(runRoot(), "performance-fixtures", expectedKey, "build-diagnostics.json");
  if (existsSync(artifact)) {
    validateExisting(artifact, expected);
    validateDiagnostics(diagnostics, {
      fixture_profile_id: profile.fixture_profile_id,
      snapshot_key: expectedKey,
      builder_unit_id: builderUnitID,
    });
    return artifact;
  }
  const executable = requiredEnv("CARTULARY_TEST_SERVICES_BIN");
  const result = await runPrivateCapturedProcess(executable, [
    "build-performance-fixture",
    "--fixture-profile", profile.fixture_profile_id,
    "--snapshot-key", expectedKey,
    "--source-contract-digest", profile.source_contract_digest,
    "--builder-unit-id", builderUnitID,
    "--artifact-file", artifact,
  ], {
    producer: "snapshot_builder", dependencies: JSON.parse(process.env.CARTULARY_HARNESS_RESOURCE_DEPENDENCIES),
    cwd: repoRoot,
    env: process.env,
    repoRoot,
    runRoot: runRoot(),
  });
  let primaryError;
  try {
    if (result.status !== 0) {
      throw new Error((result.stderr || result.stdout || `snapshot builder exited ${result.status}`).trim());
    }
  } catch (error) {
    primaryError = error;
    throw error;
  } finally {
    try { result.cleanup(); }
    catch (error) {
      if (!primaryError) throw error;
      process.stderr.write("snapshot capture cleanup failed (cleanup_error)\n");
    }
  }
  validateExisting(artifact, expected);
  validateDiagnostics(diagnostics, {
    fixture_profile_id: profile.fixture_profile_id,
    snapshot_key: expectedKey,
    builder_unit_id: builderUnitID,
  });
  return artifact;
}

if (process.argv[1] && path.resolve(process.argv[1]) === fileURLToPath(import.meta.url)) {
  try {
    process.stdout.write(`${await runSnapshotBuilder(process.argv.slice(2))}\n`);
  } catch (error) {
    process.stderr.write(`${error.message}\n`);
    if (error instanceof CommandFailure) {
      const failure = reportCommandFailure(repoRoot, error, error);
      process.stderr.write(`failure_class=${failure.failure_class} failure_reason=${failure.failure_reason}\n`);
      process.exitCode = publicExitCodeForFailure(failure);
    } else process.exitCode = 1;
  }
}
