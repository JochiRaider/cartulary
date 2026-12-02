#!/usr/bin/env node
import "../test-support/standalone-environment.mjs";

import assert from "node:assert/strict";
import { readFileSync } from "node:fs";
import path from "node:path";

import {
  buildMakeNodeToolChildEnv,
  buildMakeNodeToolInvocation,
  makeNodeToolNames,
} from "../command-surface/make-node-tools.mjs";

const root = path.resolve(import.meta.dirname, "../../..");
const operations = JSON.parse(readFileSync(path.join(root, "tools/harness_work_graph_owner.json"))).operations;
const expected = [...new Set(Object.values(operations).filter((op) => ["node_tool", "owner_command"].includes(op.execution.type)).map((op) => op.execution.tool_id))].sort();
assert.deepEqual(makeNodeToolNames(), expected);
assert.deepEqual(buildMakeNodeToolInvocation("harness-observability-check", { RESULTS_DIR: "/tmp/run", CHECK: "timing" }).args,
  ["--results-dir", "/tmp/run", "--check", "timing"]);
for (const name of ["harness-performance-check", "harness-public-target-duration-baselines", "go-test-duration-baselines"]) {
  assert.throws(() => buildMakeNodeToolInvocation(name, {}), /unknown make node tool/u);
}
assert.deepEqual(
  buildMakeNodeToolInvocation("test-evidence-audit", { OWNER: "module.auth", EVIDENCE_ROOTS_FILE: "/tmp/roots.json" }).args,
  ["--owner", "module.auth", "--evidence-roots-file", "/tmp/roots.json"],
);
const child = buildMakeNodeToolChildEnv("test-evidence-audit", {
  EVIDENCE_ROOTS_FILE: "/tmp/window.json",
  PATH: "/bin",
});
assert.equal(child.PATH, "/bin");
assert.equal(Object.hasOwn(child, "EVIDENCE_ROOTS_FILE"), false);
const source = readFileSync(path.join(root, "tools/harness/command-surface/make-node-tools.mjs"), "utf8");
for (const retired of [
  "GO_TEST_DURATION_BASELINE",
  "BROWSER_E2E_DURATION_BASELINE",
  "SERVICE_BACKED_MAKE_TARGET_DURATION_BASELINE",
  "HARNESS_SMOKE_DURATION_BASELINE",
]) {
  assert.equal(source.includes(retired), false, `${retired} must not remain a live input`);
}

assert.deepEqual(buildMakeNodeToolInvocation("target-plan", {
  HOME: process.env.HOME,
  TARGET: "check", DETAIL: "logs", JSON: "", TASK_SURFACE_MANIFEST: "/unavailable/internal-override.json",
  CARTULARY_MAKE_INPUT_SOURCES: "TARGET=cli DETAIL=env JSON=unset",
}).args, ["--target", "check", "--view", "summary"], "dispatch honors canonical selector sources and ignores inherited internal overrides");
assert.deepEqual(buildMakeNodeToolInvocation("cache-impact", {
  HOME: process.env.HOME,
  RANGE: "HEAD~3..HEAD", JSON: "1", CARTULARY_MAKE_INPUT_SOURCES: "RANGE=cli JSON=cli",
}).args, ["--target", "check", "--range", "HEAD~3..HEAD", "--json"], "cache impact defaults its target and forwards the change-set selector");
assert.deepEqual(buildMakeNodeToolInvocation("test-affected", {
  HOME: process.env.HOME,
  CHANGES: "step-paths.txt", CARTULARY_MAKE_INPUT_SOURCES: "CHANGES=cli",
}).args, ["--target", "ci", "--changes", "step-paths.txt"], "the affected set defaults to ci and forwards the change's paths file");
assert.deepEqual(buildMakeNodeToolInvocation("test-results-prune", {
  HOME: process.env.HOME,
  CARTULARY_CLEANUP_DRY_RUN: "1", CARTULARY_DESTRUCTIVE_CONFIRM: "test-results-prune", EVIDENCE_ROOTS_FILE: "evidence/release.json",
  CARTULARY_MAKE_INPUT_SOURCES: "CARTULARY_CLEANUP_DRY_RUN=cli CARTULARY_DESTRUCTIVE_CONFIRM=cli EVIDENCE_ROOTS_FILE=cli",
}).args, ["--dry-run", "--confirm", "test-results-prune", "--evidence-roots", "evidence/release.json"], "retention forwards its preview, confirmation and evidence roots");
assert.deepEqual(buildMakeNodeToolInvocation("task-guide", {
  HOME: process.env.HOME,
  OWNER: "module.networkflow", JSON: "", CARTULARY_MAKE_INPUT_SOURCES: "OWNER=cli JSON=unset",
}).args, ["--mode", "task-guide", "--owner", "module.networkflow", "--detail", "summary"], "false boolean defaults are not forwarded as explicit flags");

// A tool that plans keeps the machine state, which is the task surface's
// global inputs: its planner gives the Go command the Go caches among them.
// It keeps no native Go alias and no other tool's input. A tool that does not
// plan loses the machine state with every other public name.
const globalInputs = JSON.parse(readFileSync(path.join(root, "tools/task_surface_manifest.json"))).global_inputs;
const machineState = Object.fromEntries(globalInputs.map((input) => [input.name, `/machine/${input.name}`]));
for (const name of ["GO_CACHE_DIR", "GO_MOD_CACHE_DIR", "GO_TMP_DIR"]) assert.ok(Object.hasOwn(machineState, name), name);
const launcher = { ...machineState, PATH: "/bin", TARGET: "check", GOMODCACHE: "/caller/mod", CARTULARY_MAKE_INPUT_SOURCES: "TARGET=cli" };
for (const name of ["cache-impact", "target-plan", "task-guide", "test-affected"]) {
  assert.deepEqual(buildMakeNodeToolChildEnv(name, launcher), { ...machineState, PATH: "/bin" }, `${name} plans under the machine state`);
}
assert.deepEqual(buildMakeNodeToolChildEnv("explain-run", launcher), { PATH: "/bin" }, "a tool that does not plan keeps no machine state");
