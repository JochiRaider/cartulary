import assert from "node:assert/strict";
import test from "node:test";
import path from "node:path";
import { validateSchemaSync } from "../../contract/schema-registry.mjs";
import { loadExecutionTopology } from "../../generated-artifacts/execution-topology.mjs";
import { buildCacheImpact, renderCacheImpact } from "../cache-impact.mjs";
import validateHarnessCacheImpact from "../../contract/generated/schema-validators/validateCartularyHarnessCacheImpact.cjs";

const root = path.resolve(import.meta.dirname, "../../../..");
const digest = `sha256:${"a".repeat(64)}`;

const longest = { unit_id: "go:0123456789abcdef:0123456789ab", estimated_work_ms: 4000 };
const candidateKinds = ["go_rows", "vitest_files", "browser_cohorts", "operations"];

function changeSet(label, fields = {}) {
  return { label, paths: 1, outside_paths: 0, roots: ["internal"], class: "product", reach: "some", invalidated_units: 1, invalidated_work_ms: 4000, longest,
    units: [{ unit_id: "go:0123456789abcdef:0123456789ab", rows: 3, first_row: "module.example.unit.one", estimated_work_ms: 4000,
      paths: [{ path: "internal/example/one.go", origin: { kind: "selected_package", path: "internal/example", file: "" } }] }],
    origins: [{ kind: "selected_package", path: "internal/example", file: "", units: 1, estimated_work_ms: 4000, exclusive_units: 1, exclusive_work_ms: 4000 },
      { kind: "reads_directive", path: "contracts/example.json", file: "internal/example/one_test.go", units: 1, estimated_work_ms: 4000, exclusive_units: 0, exclusive_work_ms: 0 }],
    origins_omitted: 0,
    candidates: candidateKinds.map((kind) => ({ kind, invalidated_items: kind === "go_rows" ? 1 : 0, fresh_items: 0, invalidated_units: kind === "go_rows" ? 1 : 0,
      invalidated_work_ms: kind === "go_rows" ? 1500 : 0, current_work_ms: kind === "go_rows" ? 4000 : 0, current_narrow_units: kind === "go_rows" ? 1 : 0 })),
    ...fields };
}

function report(changeSets, window = null) {
  return {
    schema_id: validateHarnessCacheImpact.schemaID, target: "check", graph_digest: digest, units: 12, eligible_units: 9, eligible_work_ms: 90000,
    always_run_units: 3, always_run_work_ms: 61000, longest_always_run: { unit_id: "operation:harness.lint_go_vet", estimated_work_ms: 51000 },
    fresh_units: 1, fresh_work_ms: 9000, longest_fresh: { unit_id: "operation:harness.source_generated", estimated_work_ms: 9000 },
    candidates: candidateKinds.map((kind) => ({ kind, units: 1, items: 4, work_ms: 8000, fresh_items: 0 })),
    window, change_sets: changeSets,
    summary: { change_sets: changeSets.length, none: 0, harness: 0, product: changeSets.length, reach_none: 0, reach_some: changeSets.length, reach_all: 0,
      median_invalidated_work_ms: 4000, p90_invalidated_work_ms: 4000,
      product_distribution: { change_sets: changeSets.length, median_invalidated_work_ms: 4000, p90_invalidated_work_ms: 4000, median_longest_ms: 4000, p90_longest_ms: 4000 },
      candidates: candidateKinds.map((kind) => ({ kind, affected: kind === "go_rows" ? changeSets.length : 0, mean_rerun_permille: kind === "go_rows" ? 375 : 0,
        median_rerun_permille: kind === "go_rows" ? 375 : 0, reusing_all: kind === "go_rows" ? 0 : changeSets.length, product_reusing_all: kind === "go_rows" ? 0 : changeSets.length })),
      // What the product change-sets re-run, by origin (G125).
      drivers: [{ kind: "imported_package", path: "internal/testutil/pgtest", file: "", change_sets: changeSets.length, work_ms: 9000, exclusive_work_ms: 3000 }],
      drivers_omitted: 0 },
  };
}

test("cache impact plans the command with only its change-set arguments and launches nothing itself", () => {
  const surface = loadExecutionTopology({ root }).taskSurface;
  const calls = [];
  const impact = (args, options) => {
    calls.push({ args, environment: options.environment });
    return report([changeSet("paths")]);
  };
  const saved = { TARGET: process.env.TARGET, ROWS: process.env.ROWS };
  process.env.TARGET = "ci";
  process.env.ROWS = "module.example.unit.one";
  try {
    assert.equal(buildCacheImpact(root, "check", { input: "changed.txt" }, { impact, surface }).target, "check");
    buildCacheImpact(root, "check", { range: "HEAD~3..HEAD" }, { impact, surface });
    buildCacheImpact(root, "check", { window: "100" }, { impact, surface });
    buildCacheImpact(root, "check", {}, { impact, surface });
  } finally {
    for (const [name, value] of Object.entries(saved)) {
      if (value === undefined) delete process.env[name];
      else process.env[name] = value;
    }
  }
  const selection = surface.make_recipes.check.selection;
  assert.deepEqual(calls.map((call) => call.args), [
    ["--selection", selection, "--target", "check", "--paths-file", "changed.txt"],
    ["--selection", selection, "--target", "check", "--range", "HEAD~3..HEAD"],
    ["--selection", selection, "--target", "check", "--window", "100"],
    ["--selection", selection, "--target", "check"],
  ]);
  for (const call of calls) {
    assert.equal(call.environment.TARGET, undefined, "inherited public inputs do not reach the planner");
    assert.equal(call.environment.ROWS, undefined);
  }
  const unreachable = () => assert.fail("cache impact planned a rejected request");
  assert.throws(() => buildCacheImpact(root, "no-such-command", {}, { impact: unreachable, surface }), /unknown public target/u);
  assert.throws(() => buildCacheImpact(root, "check", { input: "a", range: "b" }, { impact: unreachable, surface }), /alternatives/u);
  assert.throws(() => buildCacheImpact(root, "check", { range: "b", window: "100" }, { impact: unreachable, surface }), /alternatives/u);
  assert.throws(() => buildCacheImpact(root, "help", {}, { impact: unreachable, surface }), /runs no work graph/u);
});

test("cache impact reports validate and render inside the command's output budget", () => {
  const single = report([changeSet("worktree", { invalidated_units: 3 })]);
  validateSchemaSync(single.schema_id, single);
  assert.deepEqual(renderCacheImpact(single).split("\n"), [
    "target=check units=12 eligible=9 eligible_work_s=90 always_run=3 always_run_work_s=61 longest_always=operation:harness.lint_go_vet:51s fresh=1 fresh_work_s=9.0 longest_fresh=operation:harness.source_generated:9.0s change_sets=1",
    ...candidateKinds.map((kind) => `candidates kind=${kind} units=1 items=4 fresh=0 work_s=8.0`),
    "worktree class=product reach=some units=3/9 work_s=4.0 longest_s=4.0 paths=1 outside=0 roots=internal",
    "  4.0s go:0123456789abcdef:0123456789ab module.example.unit.one (+2 rows) internal/example/one.go",
    "  2 more units",
    "  origin units=1 work_s=4.0 exclusive_units=1 exclusive_work_s=4.0 kind=selected_package path=internal/example",
    "  origin units=1 work_s=4.0 exclusive_units=0 exclusive_work_s=0.0 kind=reads_directive path=contracts/example.json file=internal/example/one_test.go",
    "  candidate kind=go_rows items=1 fresh=0 units=1 work_s=1.5 today_s=4.0",
    ...candidateKinds.slice(1).map((kind) => `  candidate kind=${kind} items=0 fresh=0 units=0 work_s=0.0 today_s=0.0`),
  ]);
  const quiet = report([changeSet("worktree", { class: "none", reach: "none", invalidated_units: 0, invalidated_work_ms: 0, units: [], origins: [], roots: [], paths: 0 })]);
  validateSchemaSync(quiet.schema_id, quiet);
  assert.match(renderCacheImpact(quiet).split("\n")[5], /class=none reach=none units=0\/9 work_s=0\.0 longest_s=4\.0 paths=0 outside=0 roots=-$/u);

  const many = report(Array.from({ length: 500 }, (_, index) => changeSet(`c${String(index).padStart(8, "0")}`, { roots: ["apps", "internal", "tools"] })),
    { product_change_sets: 500, commits: 500, limit_reached: false });
  validateSchemaSync(many.schema_id, many);
  const text = renderCacheImpact(many);
  const lines = text.split("\n");
  assert.deepEqual(lines.slice(5, 9), [
    "window product_change_sets=500 commits=500 limit_reached=false",
    "summary classes none=0 harness=0 product=500 reach none=0 some=500 all=0 median_work_s=4.0 p90_work_s=4.0",
    "product change_sets=500 median_work_s=4.0 p90_work_s=4.0 median_longest_s=4.0 p90_longest_s=4.0",
    "candidate kind=go_rows affected=500 mean_rerun=37.5% median_rerun=37.5% reusing_all=0 product_reusing_all=0",
  ]);
  assert.ok(lines.includes("driver change_sets=500 work_s=9.0 exclusive_work_s=3.0 kind=imported_package path=internal/testutil/pgtest"), "the summary names its drivers");
  assert.ok(lines.length <= 120 && Buffer.byteLength(text) + 1 <= 8000, `${lines.length} lines, ${Buffer.byteLength(text)} bytes`);
  assert.match(lines.at(-1), /^\d+ more change-sets; JSON=1 lists every one$/u);
  assert.equal(lines.length - 14 + Number(lines.at(-1).split(" ")[0]), 500, "every change-set is listed or counted");

  for (const invalid of [{ ...single, change_sets: [] }, { ...single, extra: true },
    report([changeSet("worktree", { class: "some" })]), report([changeSet("worktree", { reach: "most" })]),
    report([changeSet("worktree", { units: Array.from({ length: 9 }, () => single.change_sets[0].units[0]) })])]) {
    assert.throws(() => validateSchemaSync(invalid.schema_id, invalid));
  }
});
