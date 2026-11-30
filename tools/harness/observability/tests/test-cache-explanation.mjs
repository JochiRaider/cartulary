import assert from "node:assert/strict";
import test from "node:test";

import { validateSchemaSync } from "../../contract/schema-registry.mjs";
import { cacheExplanation, formatCacheExplanation, maximumExplainedPaths, maximumExplainedUnits, maximumUnitPaths } from "../cache-explanation.mjs";

// G75: a run's cache misses are explained by comparing its retained plan with
// an earlier run's. Synthetic plans and events enter through the reader ports,
// so no retained root is needed.
const digest = (seed) => `sha256:${String(seed).padStart(64, "0")}`;

const selectedPackage = { kind: "selected_package", path: "pkg", file: "" };
const declaredRead = { kind: "reads_directive", path: "pkg/declared", file: "pkg/a_test.go" };

// A plan from units of the form { id, files: { path: content }, key, closure,
// eligible, semantic, rows, work }. Units that name the same closure share it.
function plan(runID, units, { toolchain = digest(1) } = {}) {
  const paths = [...new Set(units.flatMap((unit) => Object.keys(unit.files ?? {})))].sort();
  const content = new Map(units.flatMap((unit) => Object.entries(unit.files ?? {})));
  // Each closure holds its files as its unit's selected package, except the
  // files the unit names in declared, which a reads directive brings.
  const cacheInputs = {};
  const cacheOrigins = {};
  for (const unit of units) {
    if (unit.eligible === false) continue;
    const files = Object.keys(unit.files ?? {}).sort();
    cacheInputs[unit.closure] = files.map((file) => paths.indexOf(file));
    cacheOrigins[unit.closure] = {
      origins: [selectedPackage, declaredRead],
      runs: files.map((file) => [(unit.declared ?? []).includes(file) ? 1 : 0, 1]),
    };
  }
  return {
    manifest: { run_id: runID, target: "check", toolchain_digest: toolchain },
    graph: { units: units.map((unit) => ({
      unit_id: unit.id, estimated_work_ms: unit.work ?? 1000, semantic_digest: unit.semantic ?? digest(7),
      row_bindings: (unit.rows ?? []).map((rowID) => ({ row_id: rowID, runner: "go" })),
    })) },
    source_inputs: paths.map((file) => ({ path: file, kind: "file", mode: "0644", byte_digest: content.get(file) })),
    cache: units.map((unit) => (unit.eligible === false
      ? { unit_id: unit.id, eligible: false, reason: "mode_off", input_digest: null, dependency_digest: null }
      : { unit_id: unit.id, eligible: true, reason: null, input_digest: unit.key, dependency_digest: unit.closure })),
    cache_inputs: cacheInputs,
    cache_origins: cacheOrigins,
  };
}

function explain(current, reference, outcomes) {
  const plans = { current, reference };
  const cache = { hit: 0, miss: 0, bypass: 0 };
  for (const outcome of Object.values(outcomes)) cache[outcome] += 1;
  return cacheExplanation({
    runDir: "current", referenceDir: "reference", readPlan: (root) => plans[root],
    readEvents: (file) => {
      assert.equal(file, "current/unit-events.ndjson");
      return { cache, terminals: new Map(Object.entries(outcomes).map(([unitID, status]) => [unitID, { unit_id: unitID, cache_status: status }])) };
    },
  });
}

test("a cache miss is explained by what changed between two retained plans", async () => {
  const shared = { "pkg/a.go": digest(10), "pkg/gone.go": digest(11) };
  const reference = plan("earlier", [
    { id: "go:inputs", files: shared, key: digest(20), closure: digest(30) },
    { id: "go:hit", files: { "pkg/b.go": digest(12) }, key: digest(21), closure: digest(31) },
    { id: "go:same", files: { "pkg/b.go": digest(12) }, key: digest(22), closure: digest(31) },
    { id: "go:off", eligible: false },
    { id: "go:metadata", files: { "pkg/c.go": digest(13) }, key: digest(24), closure: digest(32) },
    { id: "go:unit", files: { "pkg/d.go": digest(14) }, key: digest(25), closure: digest(33), semantic: digest(8) },
    { id: "go:other", files: { "pkg/e.go": digest(15) }, key: digest(26), closure: digest(34) },
  ]);
  const current = plan("later", [
    { id: "go:inputs", files: { "pkg/a.go": digest(99), "pkg/new.go": digest(16) }, declared: ["pkg/new.go"], key: digest(40), closure: digest(50), rows: ["module.b.unit.two", "module.a.unit.one"], work: 9000 },
    { id: "go:hit", files: { "pkg/b.go": digest(12) }, key: digest(21), closure: digest(31) },
    { id: "go:same", files: { "pkg/b.go": digest(12) }, key: digest(22), closure: digest(31) },
    { id: "go:off", files: { "pkg/b.go": digest(12) }, key: digest(43), closure: digest(31) },
    { id: "go:metadata", files: { "pkg/c.go": digest(13) }, key: digest(44), closure: digest(52) },
    { id: "go:unit", files: { "pkg/d.go": digest(14) }, key: digest(45), closure: digest(33), semantic: digest(9) },
    { id: "go:other", files: { "pkg/e.go": digest(15) }, key: digest(46), closure: digest(34) },
    { id: "go:new", files: { "pkg/b.go": digest(12) }, key: digest(47), closure: digest(31) },
  ]);
  const outcomes = { "go:inputs": "miss", "go:hit": "hit", "go:same": "miss", "go:off": "miss", "go:metadata": "miss", "go:unit": "miss", "go:other": "miss", "go:new": "miss", "operation:build": "bypass" };
  const report = await explain(current, reference, outcomes);
  validateSchemaSync(report.schema_id, report);
  assert.deepEqual({ run: report.run_id, reference: report.reference_run_id, target: report.target, cache: report.cache },
    { run: "later", reference: "earlier", target: "check", cache: { hit: 1, miss: 7, bypass: 1 } });
  assert.deepEqual(report.causes, { inputs: 1, closure_metadata: 1, toolchain: 0, unit: 1, other: 1, same_key: 1, new_unit: 1, reference_ineligible: 1 });
  assert.deepEqual(report.paths, [
    { path: "pkg/a.go", change: "changed", units: 1 }, { path: "pkg/gone.go", change: "removed", units: 1 }, { path: "pkg/new.go", change: "added", units: 1 },
  ]);
  assert.deepEqual(report.units[0], {
    unit_id: "go:inputs", rows: 2, first_row: "module.a.unit.one", estimated_work_ms: 9000, causes: ["inputs"],
    paths: [{ path: "pkg/a.go", change: "changed", origin: selectedPackage }, { path: "pkg/gone.go", change: "removed", origin: selectedPackage },
      { path: "pkg/new.go", change: "added", origin: declaredRead }], paths_omitted: 0,
  });
  // Each changed path carries why its closure holds it, the earlier
  // closure's reason for a path that is gone, and the report counts the
  // missed units behind each origin.
  assert.deepEqual(report.origins, [{ ...declaredRead, units: 1 }, { ...selectedPackage, units: 1 }]);
  assert.equal(report.origins_omitted, 0);
  assert.match(formatCacheExplanation(report), /\[CACHE-ORIGIN\] units=1 kind=reads_directive path=pkg\/declared file=pkg\/a_test\.go\n/u);
  assert.deepEqual(Object.fromEntries(report.units.map((unit) => [unit.unit_id, unit.causes.join(",")])), {
    "go:inputs": "inputs", "go:metadata": "closure_metadata", "go:new": "new_unit", "go:off": "reference_ineligible",
    "go:other": "other", "go:same": "same_key", "go:unit": "unit",
  });
  assert.deepEqual(formatCacheExplanation(report).split("\n").filter((line) => !line.startsWith("[CACHE-ORIGIN]")).slice(0, 6), [
    "[CACHE] run_id=later reference=earlier target=check hit=1 miss=7 bypass=1",
    "[CACHE-CAUSES] inputs=1 closure_metadata=1 toolchain=0 unit=1 other=1 same_key=1 new_unit=1 reference_ineligible=1",
    "[CACHE-PATH] units=1 change=changed path=pkg/a.go",
    "[CACHE-PATH] units=1 change=removed path=pkg/gone.go",
    "[CACHE-PATH] units=1 change=added path=pkg/new.go",
    "[CACHE-UNIT] unit=go:inputs rows=2 first_row=module.a.unit.one work_ms=9000 causes=inputs paths=pkg/a.go,pkg/gone.go,pkg/new.go",
  ]);

  // A changed toolchain is named beside changed inputs, and alone when the closure is the same.
  const repinned = await explain(plan("later", current.graph.units.length ? [
    { id: "go:inputs", files: { "pkg/a.go": digest(99) }, key: digest(40), closure: digest(50) },
    { id: "go:other", files: { "pkg/e.go": digest(15) }, key: digest(46), closure: digest(34) },
  ] : [], { toolchain: digest(2) }), reference, { "go:inputs": "miss", "go:other": "miss" });
  assert.deepEqual(Object.fromEntries(repinned.units.map((unit) => [unit.unit_id, unit.causes])), { "go:inputs": ["inputs", "toolchain"], "go:other": ["toolchain"] });
});

test("a cache explanation is bounded and counts what it leaves out", async () => {
  const many = maximumExplainedUnits + 5;
  const wide = Object.fromEntries(Array.from({ length: maximumExplainedPaths + maximumUnitPaths }, (_, index) => [`pkg/f${String(index).padStart(3, "0")}.go`, digest(100 + index)]));
  const units = (seed) => Array.from({ length: many }, (_, index) => ({
    id: `go:${String(index).padStart(3, "0")}`, work: index, key: digest(seed + index), closure: digest(seed + 500),
    files: Object.fromEntries(Object.keys(wide).map((file) => [file, digest(seed)])),
  }));
  const report = await explain(plan("later", units(2000)), plan("earlier", units(1000)), Object.fromEntries(units(0).map((unit) => [unit.id, "miss"])));
  validateSchemaSync(report.schema_id, report);
  assert.equal(report.units.length, maximumExplainedUnits);
  assert.equal(report.units_omitted, 5);
  assert.equal(report.units[0].unit_id, `go:${String(many - 1).padStart(3, "0")}`, "the heaviest unit is listed first");
  assert.equal(report.units[0].paths.length, maximumUnitPaths);
  assert.equal(report.units[0].paths_omitted, maximumExplainedPaths);
  assert.equal(report.paths.length, maximumExplainedPaths);
  assert.equal(report.paths_omitted, maximumUnitPaths);
  assert.equal(report.paths[0].units, many);
  assert.match(formatCacheExplanation(report), new RegExp(`\\[CACHE-OMITTED\\] units=5 paths=${maximumUnitPaths} origins=0\\n$`, "u"));
  assert.match(formatCacheExplanation(report), / paths=pkg\/f000\.go,pkg\/f001\.go,pkg\/f002\.go paths_omitted=25\n/u, "the text names three paths of a unit and counts the rest");

  // Long identifiers still fit the command's output budget, and everything left out is counted.
  const long = { ...report,
    paths: report.paths.map((entry) => ({ ...entry, path: `${"deep/".repeat(40)}${entry.path}` })),
    units: report.units.map((unit) => ({ ...unit, unit_id: `${unit.unit_id}:${"x".repeat(200)}`, first_row: `module.example.integration.${"y".repeat(120)}` })) };
  const text = formatCacheExplanation(long);
  const shown = (prefix) => text.split("\n").filter((line) => line.startsWith(prefix)).length;
  assert.ok(Buffer.byteLength(text) <= 8000 && text.split("\n").length <= 120, `${Buffer.byteLength(text)} bytes`);
  const [, omittedUnits, omittedPaths] = /\[CACHE-OMITTED\] units=(\d+) paths=(\d+) origins=\d+\n$/u.exec(text);
  assert.equal(shown("[CACHE-UNIT]") + Number(omittedUnits), many);
  assert.equal(shown("[CACHE-PATH]") + Number(omittedPaths), maximumExplainedPaths + maximumUnitPaths);
  for (const invalid of [{ ...report, extra: true }, { ...report, causes: { ...report.causes, inputs: -1 } },
    { ...report, units: [{ ...report.units[0], causes: ["unknown"] }] }]) {
    assert.throws(() => validateSchemaSync(invalid.schema_id, invalid));
  }
});
