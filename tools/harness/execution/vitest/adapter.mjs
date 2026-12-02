import { readFileSync } from "node:fs";
import { createRequire } from "node:module";
import path from "node:path";
import { pathToFileURL } from "node:url";

// The one module through which the harness reaches Vitest (G128). Every other
// harness module takes what it needs from here, so a Vitest release is
// adopted by changing this directory and passing its conformance suite (the
// Vitest diagnostics contract), never by chasing private code across the
// harness. The adapter names the major versions it supports and refuses any
// other before a test runs.
export const supportedMajors = [5];

// unsupported is the configuration error of a Vitest the adapter does not
// support, or that lacks an interface the harness uses.
function unsupported(message) {
  return Object.assign(new Error(message), { failure_class: "config", failure_reason: "configuration_error" });
}

// loadVitest resolves the Vitest every workspace pins, as the web
// application's manifest resolves it, and returns what the harness uses: the
// Node API's createVitest and the worker module a fork loads. Only
// documented exports are read.
export async function loadVitest(root) {
  const require = createRequire(path.join(root, "apps/web/package.json"));
  let version;
  try {
    version = JSON.parse(readFileSync(require.resolve("vitest/package.json"), "utf8")).version;
  } catch {
    throw unsupported("Vitest is not installed for the web application: run make bootstrap PART=frontend");
  }
  const major = Number(String(version).split(".")[0]);
  if (!supportedMajors.includes(major)) {
    throw unsupported(`Vitest ${version} is not a version the harness supports (majors ${supportedMajors.join(", ")}); adopt it in tools/harness/execution/vitest`);
  }
  const node = await import(pathToFileURL(require.resolve("vitest/node")).href);
  const workerURL = pathToFileURL(require.resolve("vitest/worker")).href;
  const worker = await import(workerURL);
  for (const [name, value] of [["vitest/node createVitest", node.createVitest], ["vitest/worker init", worker.init],
    ["vitest/worker runBaseTests", worker.runBaseTests], ["vitest/worker setupEnvironment", worker.setupEnvironment]]) {
    if (typeof value !== "function") throw unsupported(`Vitest ${version} lacks ${name}, which the harness uses`);
  }
  // Vitest matches a test name pattern against a test's full name: its
  // suites' names and its own, joined by a space before version 5 and by
  // " > " since.
  return { version, createVitest: node.createVitest, workerURL, nameSeparator: major >= 5 ? " > " : " " };
}

const escapeRegExp = (value) => value.replace(/[.*+?^${}()|[\]\\]/gu, "\\$&");

// selectionPattern is the test name pattern that selects exactly the tests a
// file's rows name (G129). A catalog title is the harness's name of a test:
// its suites' names and its own joined by a space, unique within its file
// (two tests with one title fail as duplicate observations). Each space of a
// title may be a space inside a name or the installed Vitest's separator
// between names, so the pattern matches exactly the tests whose names,
// joined by a space, are the title: whatever separator a version uses.
export function selectionPattern(vitest, titles) {
  const separator = `(?: |${escapeRegExp(vitest.nameSeparator)})`;
  return new RegExp(`^(?:${titles.map((title) => title.split(" ").map(escapeRegExp).join(separator)).join("|")})$`, "u");
}
