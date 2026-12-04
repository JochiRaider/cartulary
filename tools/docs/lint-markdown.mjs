#!/usr/bin/env node
// make lint-markdown: Biome's Markdown rules with safe fixes, then the
// specification traceability checker in fix mode: it regenerates Appendix F
// and fails on any remaining traceability finding.

import { spawnSync } from "node:child_process";
import { main as specTrace } from "./spec-trace.mjs";

const biome = spawnSync(
  process.execPath,
  ["node_modules/@biomejs/biome/bin/biome", "lint", "--config-path=biome.markdown.json", "--write", "--error-on-warnings", "."],
  { stdio: "inherit" },
);
if (biome.error) {
  process.stderr.write(`lint-markdown: biome did not start: ${biome.error.message}\n`);
  process.exitCode = 1;
} else if (biome.status !== 0) {
  process.exitCode = biome.status ?? 1;
} else {
  process.exitCode = specTrace(["--mode", "fix"]);
}
