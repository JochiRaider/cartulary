import "../../test-support/standalone-environment.mjs";
import assert from "node:assert/strict";
import { chmodSync, existsSync, rmSync } from "node:fs";
import path from "node:path";
import test from "node:test";
import { createRunnerContext } from "../../contract/runner-context.mjs";
import { runFallowStatic } from "../fallow-static.mjs";
import { createReachabilityFixture } from "./fallow-fixtures.mjs";
import validateFallowStaticSummary from "../../contract/generated/schema-validators/validateCartularyFallowStaticSummary.cjs";
import validateToolRunSummary from "../../contract/generated/schema-validators/validateCartularyToolRunSummary.cjs";
import { assertSchema } from "../../contract/schema-validation.mjs";

const names = ["dead-code", "dupes", "health", "package-surface-dead-code", "production-web-dead-code"];
function report(name) {
  if (name === "dupes") return { kind: name, clone_groups: [], clone_families: [], stats: {} };
  if (name === "health") return { kind: name, findings: [], summary: {} };
  return { kind: "dead-code", unused_files: [], unused_exports: [], unused_types: [] };
}

function setup(t, extraEnv = {}) {
  const fixture = createReachabilityFixture(t);
  fixture.write("node_modules/fallow/bin/fallow", "fixture executor owns child execution\n");
  fixture.write("packages/example/src/index.ts", "export const dead = 1;\n");
  const owner = fixture.readJSON("tools/fallow/reachability_owner.json");
  owner.blocking_package_surfaces.packages[0].entrypoint = "packages/example/src/index.ts";
  fixture.write("tools/fallow/reachability_owner.json", owner);
  const context = createRunnerContext({ repoRoot: fixture.root });
  const env = { CARTULARY_MACHINE_CACHE_DIR: context.machineCacheDir, CARTULARY_HARNESS_SCRATCH_ROOT: context.scratchRoot, CARTULARY_TEST_RUN_ID: "tr-fallow-fixture", CARTULARY_OUTPUT_MODE: "summary", ...extraEnv };
  const targetRoot = ".cartulary/test-results/tr-fallow-fixture/frontend-fallow-static";
  const started = [];
  async function run(overrides = {}) {
    const code = await runFallowStatic({ root: fixture.root, env, execute: async (reportRoot, name, args, outputFile) => {
      started.push(name);
      const scenario = overrides[name] ?? {};
      if (scenario.gate) await scenario.gate;
      if (scenario.reject) throw new Error("fixture launch failed");
      const stdoutFile = path.join(reportRoot, `${name}.stdout.log`);
      const stderrFile = path.join(reportRoot, `${name}.stderr.log`);
      // Fallow children run under the private process umask.
      const write = (file, contents) => { fixture.write(path.relative(fixture.root, file), contents); chmodSync(file, 0o600); };
      write(stdoutFile, "");
      write(stderrFile, scenario.stderr ?? "");
      if (!scenario.missing) write(outputFile, scenario.data ?? report(name));
      if (name === "dead-code" && !scenario.missingSARIF) write(path.join(reportRoot, "dead-code.sarif"), scenario.sarif ?? { version: "2.1.0", runs: [] });
      const exitCode = scenario.exitCode ?? 0;
      return { name, command: scenario.command ?? ["fallow", ...args], outputFile, stdoutFile, stderrFile, status: exitCode === 0 ? "pass" : "fail", exitCode };
    } });
    const summary = fixture.readJSON(`${targetRoot}/tool-run-summary.json`);
    assertSchema(validateToolRunSummary, summary);
    assert.equal(code, summary.exit_code);
    return { code, summary };
  }
  return { fixture, run, started, targetRoot };
}

function expectFailure(result, failureClass, reason, code) {
  assert.equal(result.code, code);
  assert.equal(result.summary.status, "fail");
  assert.equal(result.summary.failure_class, failureClass);
  assert.equal(result.summary.failure_reason, reason);
}

for (const [name, data] of [
  ["dead-code", { ...report("dead-code"), unused_files: [{ path: "apps/web/src/dead.ts" }] }],
  ["package-surface-dead-code", { ...report("dead-code"), unused_exports: [{ path: "packages/example/src/index.ts", export_name: "dead" }] }],
  ["production-web-dead-code", { ...report("dead-code"), unused_exports: [{ path: "apps/web/src/surface.ts", export_name: "seamValue" }, { path: "apps/web/e2e/support/client.ts", export_name: "outsideRoot" }] }],
]) {
  test(`Fallow publication classifies blocking ${name} as a tool diagnostic`, async (t) => {
    const { run, fixture, targetRoot } = setup(t);
    const result = await run({ [name]: { data, exitCode: 1 } });
    expectFailure(result, "harness", "tool_diagnostic_failure", 1);
    assert.equal(result.summary.failures.length, 1);
    assert.ok(result.summary.summary_artifacts.some((entry) => entry.role === "fallow_static_summary"));
    assertSchema(validateFallowStaticSummary, fixture.readJSON(`${targetRoot}/fallow-static-summary.json`));
  });
}

for (const [name, extraEnv, retained] of [["discards", {}, false], ["keeps on a raw request", { CARTULARY_HARNESS_RAW_OUTPUT: "1" }, true]]) {
  test(`Fallow publication ${name} raw reports on success`, async (t) => {
    const { run, fixture, targetRoot } = setup(t, extraEnv);
    const result = await run();
    assert.equal(result.code, 0, JSON.stringify(result.summary.failures));
    const summary = fixture.readJSON(`${targetRoot}/fallow-static-summary.json`);
    assertSchema(validateFallowStaticSummary, summary);
    assert.equal(summary.raw_reports, retained ? "retained" : "discarded");
    assert.equal(summary.reports.every((report) => (report.artifact === null) === !retained), true);
    for (const file of ["dead-code.json", "dead-code.sarif", "dead-code.md", "dupes.json", "health.json", "package-surface-dead-code.json", "production-web-dead-code.json"]) {
      assert.equal(existsSync(path.join(fixture.root, targetRoot, "fallow", file)), retained, file);
    }
    for (const role of ["resolved_fallow_config", "package_surface_config", "production_web_config"]) assert.ok(summary.artifacts.some((entry) => entry.role === role), role);
    assert.deepEqual(summary.reports.map((report) => report.name), ["dead-code", "dupes", "health"]);
    assert.equal(result.summary.summary_artifacts.some((entry) => entry.role === "dupes_json"), retained);
  });
}

test("Fallow publication reports the production-web policy and its findings in the summary", async (t) => {
  const { run, fixture, targetRoot } = setup(t);
  const result = await run({ "production-web-dead-code": { data: {
    ...report("dead-code"),
    unused_files: [{ path: "apps/web/src/fixtureSupport.ts" }],
    unused_types: [{ path: "apps/web/src/surface.ts", export_name: "SeamType" }],
  }, exitCode: 0 } });
  expectFailure(result, "harness", "tool_diagnostic_failure", 1);
  assert.equal(result.summary.failures.length, 2);
  const policy = fixture.readJSON(`${targetRoot}/fallow-static-summary.json`).extensions["cartulary.fallow_reachability"].production_web_surface;
  assert.equal(policy.root, "apps/web/src");
  assert.equal(policy.finding_count, 2);
  assert.deepEqual(policy.findings.map((finding) => finding.path), ["apps/web/src/fixtureSupport.ts", "apps/web/src/surface.ts"]);
  assert.ok(existsSync(path.join(fixture.root, targetRoot, "fallow/production-web-dead-code.json")), "a failing run keeps the raw report");
});

test("Fallow publication rejects a malformed production-web report as an artifact failure", async (t) => {
  const { run } = setup(t);
  expectFailure(await run({ "production-web-dead-code": { data: report("health") } }), "artifact", "artifact_error", 11);
});

test("Fallow publication retains advisory reports without failing", async (t) => {
  const { run } = setup(t);
  const result = await run({ "dead-code": { data: { ...report("dead-code"), unused_files: [{ path: "tools/advisory.ts" }] }, exitCode: 1 } });
  assert.equal(result.code, 0);
  assert.equal(result.summary.status, "pass");
  assert.equal(result.summary.failure_class, null);
  assert.ok(result.summary.warnings.some((warning) => warning.kind === "fallow_findings"));
});

test("Fallow publication rejects bounded E2E findings despite analyzer success", async (t) => {
  const { run, fixture, targetRoot } = setup(t);
  const result = await run({ "dead-code": { data: {
    ...report("dead-code"),
    unused_files: [{ path: "apps/web/e2e/support/orphan.ts" }],
    unused_exports: [{ path: "apps/web/e2e/support/client.ts", export_name: "unusedValue" }],
    unused_types: [{ path: "apps/web/e2e/support/client.ts", export_name: "UnusedType" }],
  }, exitCode: 0 } });
  expectFailure(result, "harness", "tool_diagnostic_failure", 1);
  const summary = fixture.readJSON(`${targetRoot}/fallow-static-summary.json`);
  assert.equal(summary.extensions["cartulary.fallow_reachability"].web_surface.finding_count, 3);
  assert.equal(result.summary.failures.length, 3);
});

for (const [label, scenario] of [
  ["malformed JSON", { data: "{broken" }],
  ["missing report", { missing: true }],
  ["wrong report kind", { data: report("health") }],
  ["missing package rule", { data: { kind: "dead-code" } }],
  ["unsafe package path", { data: { ...report("dead-code"), unused_exports: [{ path: "../escape.ts", export_name: "dead" }] } }],
  ["missing package symbol", { data: { ...report("dead-code"), unused_types: [{ path: "packages/example/src/index.ts" }] } }],
]) {
  test(`Fallow publication rejects ${label} as an artifact failure`, async (t) => {
    const { run } = setup(t);
    expectFailure(await run({ "package-surface-dead-code": scenario }), "artifact", "artifact_error", 11);
  });
}

test("Fallow publication uses process status, never diagnostic substrings", async (t) => {
  const { run } = setup(t);
  const result = await run({ health: { exitCode: 127, stderr: "config is merely a diagnostic word" }, dupes: { exitCode: 2, stderr: "invalid input" } });
  expectFailure(result, "config", "configuration_error", 2);
  assert.deepEqual(result.summary.failures.map((failure) => [failure.label, failure.failure_class]).sort(), [["dupes", "config"], ["health", "harness"]]);
});

test("Fallow publication drains siblings and retains artifacts and secondary failures", async (t) => {
  const { run, started, fixture, targetRoot } = setup(t);
  const gate = Promise.withResolvers();
  let complete = false;
  const pending = run({ "dead-code": { data: "invalid" }, health: { reject: true }, dupes: { gate: gate.promise } }).then((result) => { complete = true; return result; });
  await Promise.resolve();
  assert.deepEqual(started, names);
  await Promise.resolve();
  assert.equal(complete, false);
  gate.resolve();
  const result = await pending;
  expectFailure(result, "harness", "tool_diagnostic_failure", 1);
  assert.deepEqual(result.summary.failures.map((failure) => [failure.label, failure.failure_class]).sort(), [["dead-code", "artifact"], ["health", "harness"]]);
  for (const role of ["resolved_fallow_config", "package_surface_config", "dupes_json", "package_surface_dead_code", "dead_code_json", "dead_code_sarif"]) {
    assert.ok(result.summary.summary_artifacts.some((entry) => entry.role === role), role);
  }
  assert.ok(existsSync(path.join(fixture.root, targetRoot, "fallow/dupes.json")));
});

for (const file of [".fallowrc.json", "tools/fallow/reachability_owner.json", "node_modules/fallow/bin/fallow", "apps/web/src/testing/testSetup.ts"]) {
  test(`Fallow publication rejects missing prerequisite ${file} before launch`, async (t) => {
    const { fixture, run, started } = setup(t);
    rmSync(path.join(fixture.root, file));
    expectFailure(await run(), "config", "configuration_error", 2);
    assert.deepEqual(started, []);
  });
}

for (const [name, scenario] of [
  ["missing SARIF", { missingSARIF: true }],
  ["malformed SARIF", { sarif: "invalid" }],
  ["invalid SARIF shape", { sarif: { version: "2.1.0" } }],
  ["invalid normalized command", { command: ["fallow", null] }],
]) {
  test(`Fallow publication rejects ${name}`, async (t) => {
    const { run } = setup(t);
    expectFailure(await run({ "dead-code": scenario }), "artifact", "artifact_error", 11);
  });
}

test("Fallow publication preserves blocking findings when a sibling report fails", async (t) => {
  const { run } = setup(t);
  const result = await run({ "dead-code": { data: { ...report("dead-code"), unused_files: [{ path: "apps/web/dead.ts" }] } }, health: { data: "invalid" } });
  expectFailure(result, "harness", "tool_diagnostic_failure", 1);
  assert.deepEqual(result.summary.failures.map((failure) => failure.failure_class).sort(), ["artifact", "harness"]);
});
