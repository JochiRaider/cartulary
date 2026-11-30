import assert from "node:assert/strict";
import test from "node:test";

import { validateSchemaSync } from "../../contract/schema-registry.mjs";
import { pruneConfirmation, pruneTestResults, renderRetention } from "../test-results-prune.mjs";
import validateHarnessRetentionPolicy from "../../contract/generated/schema-validators/validateCartularyHarnessRetentionPolicy.cjs";
import validateHarnessRetentionReport from "../../contract/generated/schema-validators/validateCartularyHarnessRetentionReport.cjs";

const policy = { schema_id: validateHarnessRetentionPolicy.schemaID, maximum_age_days: 14, maximum_total_bytes: 30 * 1024 ** 3, minimum_recent_per_target: 5 };
const root = (id, fields = {}) => ({ id, kind: "run", target: "check", age_days: 20, bytes: 64 * 1024 ** 2, decision: "remove", reason: "age", ...fields });

function report(roots, fields = {}) {
  const removed = roots.filter((entry) => entry.decision === "remove");
  return {
    schema_id: validateHarnessRetentionReport.schemaID, results_root: ".cartulary/test-results", applied: false, policy, roots,
    total_bytes: roots.reduce((total, entry) => total + entry.bytes, 0), remove_bytes: removed.reduce((total, entry) => total + entry.bytes, 0),
    remove_roots: removed.length, unknown_pins: 0, over_budget_by: 0, ...fields,
  };
}

test("test results are removed only when confirmed on the command line and not a dry run", () => {
  const calls = [];
  const retention = (options) => { calls.push(options); return report([]); };
  pruneTestResults({}, { retention });
  pruneTestResults({ confirm: pruneConfirmation }, { retention });
  pruneTestResults({ confirm: pruneConfirmation, dryRun: true }, { retention });
  pruneTestResults({ dryRun: true, evidenceRoots: "evidence/release.json" }, { retention });
  assert.deepEqual(calls, [
    { apply: false, evidenceRoots: "" },
    { apply: true, evidenceRoots: "" },
    { apply: false, evidenceRoots: "" },
    { apply: false, evidenceRoots: "evidence/release.json" },
  ]);
  assert.throws(() => pruneTestResults({ confirm: "clean" }, { retention: () => assert.fail("a wrong confirmation reached the planner") }), /must be test-results-prune/u);
});

test("a retention report renders removals, the retained roots worth naming and what it leaves out", () => {
  const preview = report([
    root("check-old", { age_days: 30 }),
    root("check-budget", { age_days: 9, reason: "budget" }),
    root("check-new", { age_days: 1, decision: "keep", reason: "recent" }),
    root("kept-for-release", { age_days: 40, decision: "keep", reason: "pinned" }),
    root("live", { decision: "keep", reason: "incomplete" }),
    root("notes", { kind: "unrecognized", target: "", bytes: 12, decision: "keep", reason: "unrecognized" }),
  ], { unknown_pins: 1 });
  validateSchemaSync(preview.schema_id, preview);
  assert.deepEqual(renderRetention(preview).split("\n"), [
    "[RETENTION] mode=preview root=.cartulary/test-results roots=6 total=320.0MiB budget=30.0GiB max_age_days=14 keep_recent=5",
    "[RETENTION] remove=2 (128.0MiB) keep=4 recent=1 within_policy=0 pinned=1 incomplete=1 unrecognized=1 unknown_pins=1",
    "DRY-RUN remove .cartulary/test-results/check-old age target=check age_days=30 size=64.0MiB",
    "DRY-RUN remove .cartulary/test-results/check-budget budget target=check age_days=9 size=64.0MiB",
    "DRY-RUN keep .cartulary/test-results/kept-for-release pinned",
    "DRY-RUN keep .cartulary/test-results/live incomplete",
    "DRY-RUN keep .cartulary/test-results/notes unrecognized",
    "preview only; to remove, rerun with CARTULARY_DESTRUCTIVE_CONFIRM=test-results-prune",
  ]);
  const applied = renderRetention({ ...preview, applied: true, over_budget_by: 2 * 1024 ** 3 }).split("\n");
  assert.match(applied[0], /^\[RETENTION\] mode=applied /u);
  assert.match(applied[1], / still_over_budget_by=2\.0GiB$/u);
  assert.equal(applied[2], "REMOVED .cartulary/test-results/check-old age target=check age_days=30 size=64.0MiB");
  assert.equal(applied[4], "KEPT .cartulary/test-results/kept-for-release pinned");
  assert.equal(applied.length, 7, "an applied report asks for no confirmation");

  const many = report(Array.from({ length: 2500 }, (_, index) => root(`20261101T000000Z-p${String(index).padStart(6, "0")}`, { age_days: 15 + (index % 40) })));
  validateSchemaSync(many.schema_id, many);
  const text = renderRetention(many);
  const lines = text.split("\n");
  assert.ok(lines.length <= 200 && Buffer.byteLength(text) + 1 <= 20000, `${lines.length} lines, ${Buffer.byteLength(text)} bytes`);
  const listed = lines.filter((line) => line.startsWith("DRY-RUN remove ")).length;
  assert.equal(lines.at(-2), `${2500 - listed} more roots not listed`);
  assert.match(lines[2], / age_days=54 /u, "the oldest removal is listed first");

  for (const invalid of [{ ...preview, extra: true }, report([root("x", { reason: "whim" })]), report([root("x", { decision: "archive" })])]) {
    assert.throws(() => validateSchemaSync(invalid.schema_id, invalid));
  }
});
