#!/usr/bin/env node
// Specification traceability checker. Reads the Cartulary document set from
// docs/, reports or enforces the traceability rules of Core 00 §5.2, and
// regenerates Appendix F §F.4 to §F.6 between their markers. `make
// lint-markdown` runs it in fix mode. Documentation tooling only: no test,
// generator, runtime metadata, conformance or release evidence runs it or
// reads its output.

import { readdirSync, readFileSync, writeFileSync } from "node:fs";
import path from "node:path";
import { fileURLToPath } from "node:url";
import { modes, runSpecTrace } from "./spec-trace/run.mjs";

const appendixFPath = "docs/spec/F_source_traceability_matrix.md";

export function loadDocumentSet(root) {
  const documents = [];
  const specDirectory = path.join(root, "docs/spec");
  for (const name of readdirSync(specDirectory).sort()) {
    const core = /^0([0-5])_.*\.md$/.exec(name);
    if (core) {
      const relative = `docs/spec/${name}`;
      documents.push({ path: relative, label: `Core 0${core[1]}`, kind: "core", text: readFileSync(path.join(root, relative), "utf8") });
    }
  }
  for (const name of readdirSync(path.join(root, "docs")).sort()) {
    if (name.endsWith("-nlspec.md")) {
      const relative = `docs/${name}`;
      documents.push({ path: relative, label: name, kind: "subsystem", text: readFileSync(path.join(root, relative), "utf8") });
    }
  }
  documents.push({
    path: appendixFPath,
    label: "Appendix F",
    kind: "appendix_f",
    text: readFileSync(path.join(root, appendixFPath), "utf8"),
  });
  return documents;
}

function parseArguments(argv) {
  const options = { mode: "report", details: false, root: process.cwd() };
  for (let index = 0; index < argv.length; index += 1) {
    const argument = argv[index];
    if (argument === "--details") {
      options.details = true;
    } else if (argument === "--mode") {
      options.mode = argv[++index];
    } else if (argument.startsWith("--mode=")) {
      options.mode = argument.slice("--mode=".length);
    } else {
      throw new Error(`unknown argument ${argument}; usage: spec-trace.mjs [--mode ${modes.join("|")}] [--details]`);
    }
  }
  return options;
}

export function main(argv = process.argv.slice(2)) {
  let options;
  try {
    options = parseArguments(argv);
  } catch (error) {
    process.stderr.write(`spec-trace: ${error.message}\n`);
    return 2;
  }
  const documents = loadDocumentSet(options.root);
  const result = runSpecTrace(documents, options);
  const current = documents.find((document) => document.kind === "appendix_f").text;
  if (result.appendixF !== undefined && result.appendixF !== current) {
    writeFileSync(path.join(options.root, appendixFPath), result.appendixF);
  }
  for (const line of result.stdout) {
    process.stdout.write(`${line}\n`);
  }
  for (const line of result.stderr) {
    process.stderr.write(`${line}\n`);
  }
  return result.exitCode;
}

if (process.argv[1] && path.resolve(process.argv[1]) === fileURLToPath(import.meta.url)) {
  process.exitCode = main();
}
