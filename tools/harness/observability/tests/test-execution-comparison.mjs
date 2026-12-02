import assert from "node:assert/strict";
import test from "node:test";

import { assertSchema } from "../../contract/schema-validation.mjs";
import validateHarnessExecutionComparison from "../../contract/generated/schema-validators/validateCartularyHarnessExecutionComparison.cjs";
import { consistencyViolations, executionComparison, formatExecutionComparison, maximumChangedUnits, outsideBand } from "../execution-comparison.mjs";

// G160: two runs are compared unit by unit. Synthetic runs enter through the
// reader port, so no run root is needed.
const unit = ({ cache = "bypass", duration = 1000, phases = {}, work = [], stages = [], row = null } = {}) =>
  ({ first_row: row, cache, started: cache === "hit" ? null : 0, duration_ms: cache === "hit" ? null : duration, phases: new Map(Object.entries(phases)), work, stages });
const environment = (overrides = {}) => ({ kernel_release: "6.6", distribution: { id: "ubuntu", version_id: "26.04" }, uptime_seconds: 100,
  go_temporary: { base: "memory", memory_available_bytes: 1 }, stores: { package_archives: 1, package_archive_bytes: 2, retained_runs: 3 },
  docker: { server_version: "29.9.3", storage_driver: "overlayfs", images: 3, application_images: 1, seed_images: 1, volumes: 2, build_cache_entries: 3 }, ...overrides });
const run = (runID, units, record = environment()) => ({ run_id: runID, target: "release-check", wall_ms: 1000, units: new Map(Object.entries(units)), environment: record });
const compare = (current, reference) => executionComparison({ runDir: "current", referenceDir: "reference", readRun: async (directory) => (directory === "current" ? current : reference) });

test("the band is the larger of one second and 15 percent", () => {
  assert.equal(outsideBand(200, 1100), false);
  assert.equal(outsideBand(200, 1300), true);
  assert.equal(outsideBand(100_000, 114_000), false);
  assert.equal(outsideBand(100_000, 120_000), true);
});

test("a unit differs by its cache outcome, by what a producer did, or by time", async () => {
  const reused = [{ producer: "report-renderer", mode: "reused", reason: "key_recorded" }];
  const built = [{ producer: "report-renderer", mode: "built", reason: "host_library_changed" }];
  const report = await compare(
    run("second", {
      "operation:same": unit({ duration: 2000 }),
      "operation:slower": unit({ duration: 107_000, phases: { runner: 106_000, evidence_write: 100 },
        stages: [{ name: "build image", offset_ms: 0, duration_ms: 31_000 }, { name: "archive", offset_ms: 0, duration_ms: 900 }] }),
      "operation:renderer": unit({ duration: 6000, work: built }),
      "go:replayed": unit({ cache: "hit", row: "module.row" }),
      "operation:new": unit(),
    }, environment({ uptime_seconds: 400, docker: { ...environment().docker, application_images: 2 } })),
    run("first", {
      "operation:same": unit({ duration: 2300 }),
      "operation:slower": unit({ duration: 74_000, phases: { runner: 73_000, evidence_write: 150 },
        stages: [{ name: "build image", offset_ms: 0, duration_ms: 5000 }, { name: "archive", offset_ms: 0, duration_ms: 800 }] }),
      "operation:renderer": unit({ duration: 2500, work: reused }),
      "go:replayed": unit({ cache: "miss", duration: 9000, row: "module.row" }),
      "operation:gone": unit(),
    }));
  assertSchema(validateHarnessExecutionComparison, report);
  assert.deepEqual([report.units_compared, report.only_in_run, report.only_in_reference], [4, 1, 1]);
  assert.deepEqual(report.changed.map((entry) => [entry.unit_id, entry.reasons]), [
    ["operation:slower", ["time"]],
    ["go:replayed", ["cache"]],
    ["operation:renderer", ["work", "time"]],
  ]);
  const slower = report.changed[0];
  assert.deepEqual(slower.phases, [{ phase: "runner", run_ms: 106_000, reference_ms: 73_000 }], "a phase that barely moved is not listed");
  assert.deepEqual(slower.stages, [{ name: "build image", run_ms: 31_000, reference_ms: 5000 }]);
  assert.deepEqual(report.changed[2].work, [{ producer: "report-renderer", run: { mode: "built", reason: "host_library_changed" }, reference: { mode: "reused", reason: "key_recorded" } }]);
  assert.deepEqual(report.environment, [
    { fact: "docker.application_images", run: 2, reference: 1 },
    { fact: "uptime_seconds", run: 400, reference: 100 },
  ]);
  // The cache explains a changed outcome; consistency is about what both ran.
  assert.deepEqual(consistencyViolations(report).map((entry) => entry.unit_id), ["operation:slower", "operation:renderer"]);
  const text = formatExecutionComparison(report);
  assert.match(text, /^\[EXECUTION\] run_id=second reference=first target=release-check .* units_compared=4 changed=3 only_in_run=1 only_in_reference=1 band=1000ms_or_15%\n/u);
  assert.match(text, /\[EXECUTION-UNIT\] unit=operation:slower reasons=time cache=bypass<-bypass duration=107\.0s<-74\.0s phases=runner:106\.0s<-73\.0s stages=build_image:31\.0s<-5\.0s\n/u);
  assert.match(text, /work=report-renderer:built\(host_library_changed\)<-reused\(key_recorded\)/u);
  assert.match(text, /\[EXECUTION-ENVIRONMENT\] docker\.application_images=2<-1\n/u);
});

test("two runs that executed the same way have nothing changed", async () => {
  const units = { "operation:a": unit({ duration: 16_000 }), "go:b": unit({ cache: "hit" }) };
  const report = await compare(run("second", units), run("first", { ...units, "operation:a": unit({ duration: 17_500 }) }));
  assertSchema(validateHarnessExecutionComparison, report);
  assert.deepEqual([report.changed, report.environment, consistencyViolations(report)], [[], [], []]);
});

test("a run without an environment record, and more changes than the report holds", async () => {
  const many = Object.fromEntries(Array.from({ length: maximumChangedUnits + 5 }, (_, index) => [`operation:u${String(index).padStart(2, "0")}`, unit({ duration: 1000 })]));
  const slower = Object.fromEntries(Object.keys(many).map((unitID, index) => [unitID, unit({ duration: 5000 + index })]));
  const report = await compare(run("second", slower, null), run("first", many));
  assertSchema(validateHarnessExecutionComparison, report);
  assert.deepEqual([report.changed.length, report.changed_omitted, report.environment], [maximumChangedUnits, 5, null]);
  assert.equal(report.changed[0].unit_id, `operation:u${maximumChangedUnits + 4}`, "the largest change comes first");
  const text = formatExecutionComparison(report);
  assert.match(text, /\[EXECUTION-OMITTED\] units=\d+\n/u);
  assert.match(text, /\[EXECUTION-ENVIRONMENT\] not recorded by both runs\n$/u);
  assert.ok(Buffer.byteLength(text) < 8192);
});
