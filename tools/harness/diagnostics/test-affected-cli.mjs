#!/usr/bin/env node
import path from "node:path";
import { buildAffectedSet, renderAffectedSet } from "./test-affected.mjs";
const root = path.resolve(import.meta.dirname, "../../..");
function parseArgs(argv) {
  const options = { target: "ci", changes: "", json: false };
  for (let index = 0; index < argv.length; index += 1) {
    const arg = argv[index];
    if (arg === "--json") options.json = true;
    else if (arg === "--target") options.target = argv[++index] ?? "";
    else if (arg === "--changes") options.changes = argv[++index] ?? "";
    else throw new Error("invalid test-affected argument");
  }
  return options;
}
try {
  const options = parseArgs(process.argv.slice(2));
  const report = buildAffectedSet(root, options.target, options);
  process.stdout.write(`${options.json ? JSON.stringify(report, null, 2) : renderAffectedSet(report, options)}\n`);
} catch (error) {
  process.stderr.write(`${error.message}\n`);
  process.exitCode = 2;
}
