#!/usr/bin/env node
import { pruneTestResults, renderRetention } from "./test-results-prune.mjs";
function parseArgs(argv) {
  const options = { dryRun: false, confirm: "", evidenceRoots: "" };
  for (let index = 0; index < argv.length; index += 1) {
    const arg = argv[index];
    if (arg === "--dry-run") options.dryRun = true;
    else if (arg === "--confirm") options.confirm = argv[++index] ?? "";
    else if (arg === "--evidence-roots") options.evidenceRoots = argv[++index] ?? "";
    else throw new Error("invalid test-results-prune argument");
  }
  return options;
}
try {
  process.stdout.write(`${renderRetention(pruneTestResults(parseArgs(process.argv.slice(2))))}\n`);
} catch (error) {
  process.stderr.write(`${error.message}\n`);
  process.exitCode = error.exit_code ?? 2;
}
