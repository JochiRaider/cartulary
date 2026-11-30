#!/usr/bin/env node
import path from "node:path";
import { buildCacheImpact, renderCacheImpact } from "./cache-impact.mjs";
const root = path.resolve(import.meta.dirname, "../../..");
function parseArgs(argv) {
  const options = { target: "check", input: "", range: "", window: "", json: false };
  for (let index = 0; index < argv.length; index += 1) {
    const arg = argv[index];
    if (arg === "--json") options.json = true;
    else if (arg === "--target") options.target = argv[++index] ?? "";
    else if (arg === "--input") options.input = argv[++index] ?? "";
    else if (arg === "--range") options.range = argv[++index] ?? "";
    else if (arg === "--window") options.window = argv[++index] ?? "";
    else throw new Error("invalid cache-impact argument");
  }
  if (!options.target) throw new Error("TARGET must name a command");
  return options;
}
try {
  const options = parseArgs(process.argv.slice(2));
  const report = buildCacheImpact(root, options.target, options);
  process.stdout.write(`${options.json ? JSON.stringify(report, null, 2) : renderCacheImpact(report)}\n`);
} catch (error) {
  process.stderr.write(`${error.message}\n`);
  process.exitCode = 2;
}
