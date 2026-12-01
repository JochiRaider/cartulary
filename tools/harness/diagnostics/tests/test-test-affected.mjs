import assert from "node:assert/strict";
import test from "node:test";
import path from "node:path";
import { assertSchema } from "../../contract/schema-validation.mjs";
import { loadExecutionTopology } from "../../generated-artifacts/execution-topology.mjs";
import { affectedAggregates, buildAffectedSet, renderAffectedSet } from "../test-affected.mjs";
import validateHarnessAffectedSet from "../../contract/generated/schema-validators/validateCartularyHarnessAffectedSet.cjs";

const root = path.resolve(import.meta.dirname, "../../../..");
const digest = `sha256:${"b".repeat(64)}`;

function unit(fields = {}) {
  return { unit_id: "operation:harness.assurance_seaweedfs_release_evidence", owner_id: "harness.release", operation: "harness.assurance_seaweedfs_release_evidence",
    always: null, rows: ["harness.release.behavior.seaweedfs_evidence_contract"], paths: ["tools/release-evidence/tests/test-seaweedfs-artifacts.mjs"],
    estimated_work_ms: 3200, ...fields };
}

function report(affected, fields = {}) {
  return { schema_id: validateHarnessAffectedSet.schemaID, target: "ci", graph_digest: digest, change_set: { label: "paths", paths: 1, outside_paths: 0 },
    units: 519, affected_units: affected.length, always_units: affected.filter((entry) => entry.always).length, rows: 2, operations: 2,
    estimated_work_ms: affected.reduce((sum, entry) => sum + entry.estimated_work_ms, 0), affected, ...fields };
}

test("the affected set plans the aggregate with only its change argument", () => {
  const surface = loadExecutionTopology({ root }).taskSurface;
  const calls = [];
  const affected = (args, options) => {
    calls.push({ args, environment: options.environment });
    return report([unit()]);
  };
  const saved = process.env.OWNER;
  process.env.OWNER = "harness.release";
  try {
    assert.equal(buildAffectedSet(root, "ci", { changes: "step.txt" }, { affected, surface }).target, "ci");
    buildAffectedSet(root, "check", {}, { affected, surface });
  } finally {
    if (saved === undefined) delete process.env.OWNER;
    else process.env.OWNER = saved;
  }
  assert.deepEqual(calls.map((call) => call.args), [
    ["--selection", surface.make_recipes.ci.selection, "--target", "ci", "--changes-file", "step.txt"],
    ["--selection", surface.make_recipes.check.selection, "--target", "check"],
  ]);
  for (const call of calls) assert.equal(call.environment.OWNER, undefined, "inherited public inputs do not reach the planner");
  assert.deepEqual(affectedAggregates, ["check", "ci"]);
  const unreachable = () => assert.fail("the affected set planned a rejected request");
  for (const target of ["release-check", "test-slice", "help"]) {
    assert.throws(() => buildAffectedSet(root, target, {}, { affected: unreachable, surface }), /TARGET must be one of check, ci/u);
  }
});

test("affected-set reports validate and render inside the command's output budget", () => {
  const single = report([unit(), unit({ unit_id: "operation:harness.public_wrapper_smoke", operation: "harness.public_wrapper_smoke", always: "shell_command",
    rows: [], paths: [], estimated_work_ms: 16000 })]);
  assertSchema(validateHarnessAffectedSet, single);
  assert.deepEqual(renderAffectedSet(single, { changes: "step.txt" }).split("\n"), [
    "target=ci change=paths paths=1 outside=0 units=2/519 always=1 rows=2 operations=2 work_s=19",
    "  3.2s operation:harness.assurance_seaweedfs_release_evidence harness.release.behavior.seaweedfs_evidence_contract paths=tools/release-evidence/tests/test-seaweedfs-artifacts.mjs",
    "  16s operation:harness.public_wrapper_smoke always=shell_command",
    "run: make test-slice AFFECTED=ci CHANGES=step.txt",
  ]);
  const none = report([], { affected_units: 0, always_units: 0, rows: 0, operations: 0 });
  assertSchema(validateHarnessAffectedSet, none);
  assert.deepEqual(renderAffectedSet(none).split("\n"), ["target=ci change=paths paths=1 outside=0 units=0/519 always=0 rows=0 operations=0 work_s=0.0"]);

  const many = report(Array.from({ length: 400 }, (_, index) => unit({ unit_id: `go:${String(index).padStart(16, "0")}:0123456789ab`, operation: null,
    rows: [`module.example.unit.row_${index}`, `module.example.unit.other_${index}`] })));
  assertSchema(validateHarnessAffectedSet, many);
  const text = renderAffectedSet(many);
  const lines = text.split("\n");
  assert.ok(lines.length <= 120 && Buffer.byteLength(text) + 1 <= 8000, `${lines.length} lines, ${Buffer.byteLength(text)} bytes`);
  assert.match(lines.at(-2), /^ {2}\d+ more units; JSON=1 lists every one$/u);
  assert.equal(lines.at(-1), "run: make test-slice AFFECTED=ci");
  assert.equal(lines.length - 3 + Number(lines.at(-2).trim().split(" ")[0]), 400, "every unit is listed or counted");

  for (const invalid of [{ ...single, extra: true }, { ...single, change_set: { label: "range", paths: 1, outside_paths: 0 } },
    report([unit({ always: "sometimes" })]), report([unit({ paths: Array.from({ length: 9 }, (_, index) => `p${index}`) })])]) {
    assert.throws(() => assertSchema(validateHarnessAffectedSet, invalid));
  }
});
