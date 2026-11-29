import { readFileSync } from "node:fs";
import path from "node:path";

import { workspaceLayout } from "../../workspace_layout.generated.mjs";

const idPattern = /^[a-z][a-z0-9_-]*$/u;
const makeVariablePattern = /^[A-Z][A-Z0-9_]*$/u;

const runtimeBinaryRecordKeys = Object.freeze([
  "id",
  "producer_operation",
  "output_make_variable",
  "consumer_env",
  "default_output_path",
]);

function requireObject(value, label) {
  if (!value || typeof value !== "object" || Array.isArray(value)) {
    throw new Error(`${label} must be an object`);
  }
  return value;
}

function requireString(value, label) {
  if (typeof value !== "string" || value.trim() === "") {
    throw new Error(`${label} must be a non-empty string`);
  }
  return value.trim();
}

function rawField(entry, snakeName, camelName) {
  if (Object.hasOwn(entry, snakeName)) {
    return entry[snakeName];
  }
  return entry[camelName];
}

function normalizeRepoRelativePath(value, label) {
  const normalized = requireString(value, label);
  if (
    normalized.includes("\0") ||
    normalized.includes("\\") ||
    path.isAbsolute(normalized)
  ) {
    throw new Error(`${label} must be a repo-relative path token`);
  }
  const segments = normalized.split("/");
  if (
    segments.some((segment) => segment === "" || segment === "." || segment === "..")
  ) {
    throw new Error(`${label} must not contain empty, . or .. path segments`);
  }
  return normalized;
}

function normalizeRuntimeBinaryEntry(raw, label, { operationIDs = null } = {}) {
  const entry = requireObject(raw, label);
  for (const key of Object.keys(entry)) {
    if (
      !runtimeBinaryRecordKeys.includes(key) &&
      !["producerOperation", "outputMakeVariable", "consumerEnv", "defaultOutputPath"].includes(key)
    ) {
      throw new Error(`${label} has unknown key ${key}`);
    }
  }
  const id = requireString(rawField(entry, "id", "id"), `${label}.id`);
  if (!idPattern.test(id)) {
    throw new Error(`${label}.id must be a lowercase identifier`);
  }
  const producerOperation = requireString(
    rawField(entry, "producer_operation", "producerOperation"),
    `${label}.producer_operation`,
  );
  if (operationIDs && !operationIDs.has(producerOperation)) {
    throw new Error(
      `${label}.producer_operation ${producerOperation} is missing from canonical operations`,
    );
  }
  const outputMakeVariable = requireString(
    rawField(entry, "output_make_variable", "outputMakeVariable"),
    `${label}.output_make_variable`,
  );
  if (!makeVariablePattern.test(outputMakeVariable)) {
    throw new Error(`${label}.output_make_variable must be a Make variable name`);
  }
  const consumerEnv = requireString(
    rawField(entry, "consumer_env", "consumerEnv"),
    `${label}.consumer_env`,
  );
  if (!makeVariablePattern.test(consumerEnv)) {
    throw new Error(`${label}.consumer_env must be an environment variable name`);
  }
  const defaultOutputPath = normalizeRepoRelativePath(
    rawField(entry, "default_output_path", "defaultOutputPath"),
    `${label}.default_output_path`,
  );
  return {
    id,
    producerOperation,
    outputMakeVariable,
    consumerEnv,
    defaultOutputPath,
    producer_operation: producerOperation,
    output_make_variable: outputMakeVariable,
    consumer_env: consumerEnv,
    default_output_path: defaultOutputPath,
  };
}

export function normalizeRuntimeBinaryEntries(entries = [], options = {}) {
  const records = [];
  const seen = new Set();
  const label = options.label ?? "runtime_binaries";
  for (const [index, raw] of entries.entries()) {
    const record = normalizeRuntimeBinaryEntry(raw, `${label}[${index + 1}]`, options);
    if (seen.has(record.id)) {
      throw new Error(`duplicate runtime binary ${record.id}`);
    }
    seen.add(record.id);
    records.push(record);
  }
  return records;
}

// runtimeBinaryEnvironment is the Node form of the planner's runtime binary
// bindings (internal/testutil/harnessplan prepare): every topology binary under
// its Make variable and its consumer name, and the test services and harness
// runtime executables, each from an explicit override or its declared default.
// It is the only Node writer of the consumer names (TH-HARNESS Section 5.5).
export function runtimeBinaryEnvironment(root, environment = process.env) {
  //cartulary:reads tools/execution_topology_manifest.json
  const topology = JSON.parse(readFileSync(path.join(root, "tools/execution_topology_manifest.json"), "utf8"));
  const result = {};
  for (const binary of topology.runtime_binaries) {
    const output = path.resolve(root, environment[binary.output_make_variable] || binary.default_output_path);
    result[binary.output_make_variable] = output;
    result[binary.consumer_env] = output;
  }
  result.CARTULARY_TEST_SERVICES_BIN = path.resolve(root, environment.CARTULARY_TEST_SERVICES_BIN || environment.TEST_SERVICES_BIN || path.join(workspaceLayout.toolbin, "cartulary-test-services"));
  result.CARTULARY_HARNESS_RUNTIME_BIN = path.resolve(root, environment.CARTULARY_HARNESS_RUNTIME_BIN || environment.HARNESS_RUNTIME_BIN || path.join(workspaceLayout.toolbin, "cartulary-harness"));
  return result;
}

