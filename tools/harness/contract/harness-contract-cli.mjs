#!/usr/bin/env node

import { readFileSync } from "node:fs";
import path from "node:path";
import { pathToFileURL } from "node:url";
import { secureMkdir, secureWriteFile } from "./artifact-writer.mjs";

import { HarnessConfigError, compactJSONString, generateTestRouteToken, preflightPublicTarget, redactString, redactValue, resolveArtifactIdentityForTarget } from "./harness-contract.mjs";
import { validateSchema } from "./schema-registry.mjs";

function usage(programName) {
  process.stderr.write(
    `usage: ${programName} preflight <target> | retained-artifact-env [--existing-run-root] <target> | validate-schema <schema-id> <json-file> | redact | generate-test-route-token\n`,
  );
}

async function main(argv, programName) {
  const [command, ...args] = argv;
  if (command === "secure-files" || command === "secure-directories") {
    if (args.length === 0) return 2;
    for (const file of args) {
      if (command === "secure-files") secureWriteFile(file, "");
      else secureMkdir(file);
    }
    return 0;
  }
  if (command === "preflight") {
    const [target, ...extra] = args;
    if (!target || extra.length > 0) {
      usage(programName);
      return 2;
    }
    // Input admission only: the Go planner owns selection and rejects an
    // invalid owner, row or selector before any run root or child exists.
    preflightPublicTarget(target);
    return 0;
  }
  if (command === "retained-artifact-env") {
    // A step inside a run passes --existing-run-root: its run root may exist.
    const existing = args[0] === "--existing-run-root";
    const [target, ...extra] = existing ? args.slice(1) : args;
    if (!target || extra.length > 0) {
      usage(programName);
      return 2;
    }
    const identity = resolveArtifactIdentityForTarget(target, process.env, { allowExistingRunRoot: existing });
    process.stdout.write(`${identity.result_root}\n${identity.run_id}\n`);
    return 0;
  }
  if (command === "validate-schema") {
    const [schemaID, file, ...extra] = args;
    if (!schemaID || !file || extra.length > 0) {
      usage(programName);
      return 2;
    }
    const value = JSON.parse(readFileSync(file, "utf8"));
    await validateSchema(schemaID, value);
    return 0;
  }
  if (command === "redact") {
    process.stdin.setEncoding("utf8");
    let input = "";
    for await (const chunk of process.stdin) {
      input += chunk;
    }
    try {
      process.stdout.write(compactJSONString(redactValue(JSON.parse(input))));
    } catch {
      process.stdout.write(redactString(input));
    }
    return 0;
  }
  if (command === "generate-test-route-token") {
    process.stdout.write(`${generateTestRouteToken()}\n`);
    return 0;
  }
  usage(programName);
  return 2;
}

export async function runHarnessContractCLI(
  argv = process.argv.slice(2),
  { programName = path.basename(process.argv[1] ?? "harness-contract-cli.mjs") } = {},
) {
  try {
    process.exitCode = await main(argv, programName);
  } catch (error) {
    const message = error instanceof Error ? error.message : String(error);
    if (error instanceof HarnessConfigError) {
      process.stderr.write(
        `[FAIL] failure_class=${error.failure_class} failure_reason=${error.failure_reason} exit_code=${error.exit_code} ${message}\n`,
      );
      process.exitCode = error.exit_code;
    } else {
      process.stderr.write(`${message}\n`);
      process.exitCode = 1;
    }
  }
}

if (process.argv[1] && import.meta.url === pathToFileURL(process.argv[1]).href) {
  await runHarnessContractCLI();
}
