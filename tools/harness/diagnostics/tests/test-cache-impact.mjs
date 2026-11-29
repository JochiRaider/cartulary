import assert from "node:assert/strict";
import test from "node:test";
import path from "node:path";
import { validateSchemaSync } from "../../contract/index.mjs";
import { loadExecutionTopology } from "../../generated-artifacts/execution-topology.mjs";
import { buildCacheImpact, renderCacheImpact } from "../cache-impact.mjs";

const root = path.resolve(import.meta.dirname, "../../../..");
const digest = `sha256:${"a".repeat(64)}`;

function changeSet(label, fields = {}) {
  return { label, paths: 1, outside_paths: 0, roots: ["internal"], class: "some", invalidated_units: 1, invalidated_work_ms: 4000,
    units: [{ unit_id: "go:0123456789abcdef:0123456789ab", rows: 3, first_row: "module.example.unit.one", estimated_work_ms: 4000,
      paths: [{ path: "internal/example/one.go", origin: { kind: "selected_package", path: "internal/example", file: "" } }] }],
    origins: [{ kind: "selected_package", path: "internal/example", file: "", units: 1, estimated_work_ms: 4000 },
      { kind: "reads_directive", path: "contracts/example.json", file: "internal/example/one_test.go", units: 1, estimated_work_ms: 4000 }],
    origins_omitted: 0, ...fields };
}

function report(changeSets) {
  return {
    schema_id: "cartulary.harness_cache_impact.v2", target: "check", graph_digest: digest, units: 12, eligible_units: 9, eligible_work_ms: 90000,
    change_sets: changeSets,
    summary: { change_sets: changeSets.length, none: 0, some: changeSets.length, all: 0, median_invalidated_work_ms: 4000, p90_invalidated_work_ms: 4000 },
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
    ["--selection", selection, "--target", "check"],
  ]);
  for (const call of calls) {
    assert.equal(call.environment.TARGET, undefined, "inherited public inputs do not reach the planner");
    assert.equal(call.environment.ROWS, undefined);
  }
  const unreachable = () => assert.fail("cache impact planned a rejected request");
  assert.throws(() => buildCacheImpact(root, "no-such-command", {}, { impact: unreachable, surface }), /unknown public target/u);
  assert.throws(() => buildCacheImpact(root, "check", { input: "a", range: "b" }, { impact: unreachable, surface }), /alternatives/u);
  assert.throws(() => buildCacheImpact(root, "help", {}, { impact: unreachable, surface }), /runs no work graph/u);
});

test("cache impact reports validate and render inside the command's output budget", () => {
  const single = report([changeSet("worktree", { invalidated_units: 3 })]);
  validateSchemaSync(single.schema_id, single);
  assert.deepEqual(renderCacheImpact(single).split("\n"), [
    "target=check units=12 eligible=9 eligible_work_s=90 change_sets=1",
    "worktree class=some units=3/9 work_s=4.0 paths=1 outside=0 roots=internal",
    "  4.0s go:0123456789abcdef:0123456789ab module.example.unit.one (+2 rows) internal/example/one.go",
    "  2 more units",
    "  origin units=1 work_s=4.0 kind=selected_package path=internal/example",
    "  origin units=1 work_s=4.0 kind=reads_directive path=contracts/example.json file=internal/example/one_test.go",
  ]);
  const quiet = report([changeSet("worktree", { class: "none", invalidated_units: 0, invalidated_work_ms: 0, units: [], origins: [], roots: [], paths: 0 })]);
  validateSchemaSync(quiet.schema_id, quiet);
  assert.match(renderCacheImpact(quiet), /class=none units=0\/9 work_s=0\.0 paths=0 outside=0 roots=-$/u);

  const many = report(Array.from({ length: 500 }, (_, index) => changeSet(`c${String(index).padStart(8, "0")}`, { roots: ["apps", "internal", "tools"] })));
  validateSchemaSync(many.schema_id, many);
  const text = renderCacheImpact(many);
  const lines = text.split("\n");
  assert.equal(lines[1], "summary none=0 some=500 all=0 median_work_s=4.0 p90_work_s=4.0");
  assert.ok(lines.length <= 120 && Buffer.byteLength(text) + 1 <= 8000, `${lines.length} lines, ${Buffer.byteLength(text)} bytes`);
  assert.match(lines.at(-1), /^\d+ more change-sets; JSON=1 lists every one$/u);
  assert.equal(lines.length - 3 + Number(lines.at(-1).split(" ")[0]), 500, "every change-set is listed or counted");

  for (const invalid of [{ ...single, change_sets: [] }, { ...single, extra: true },
    report([changeSet("worktree", { class: "most" })]), report([changeSet("worktree", { units: Array.from({ length: 9 }, () => single.change_sets[0].units[0]) })])]) {
    assert.throws(() => validateSchemaSync(invalid.schema_id, invalid));
  }
});
