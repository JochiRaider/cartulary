import assert from "node:assert/strict";
import test from "node:test";

import { validateSchemaSync } from "../../contract/schema-registry.mjs";
import { cacheExplanation, formatCacheExplanation, maximumExplainedPaths, maximumExplainedUnits, maximumUnitPaths } from "../cache-explanation.mjs";

// G75, G127: a run's cache misses are explained item by item, by comparing
// its retained plan with an earlier run's. Synthetic plans, events and unit
// results enter through the reader ports, so no retained root is needed.
const digest = (seed) => `sha256:${String(seed).padStart(64, "0")}`;

const selectedPackage = { kind: "selected_package", path: "pkg", file: "" };
const declaredRead = { kind: "reads_directive", path: "pkg/declared", file: "pkg/a_test.go" };

// A plan from units of the form { id, items: [{ id, rows, key, closure,
// files: { path: content }, declared }], eligible, rows, semantic, work }.
// Items that name the same closure share it; a unit's closure is its first
// item's.
function plan(runID, units, { toolchain = digest(1) } = {}) {
  const items = units.flatMap((unit) => unit.items ?? []);
  const paths = [...new Set(items.flatMap((item) => Object.keys(item.files ?? {})))].sort();
  const content = new Map(items.flatMap((item) => Object.entries(item.files ?? {})));
  // Each closure holds its files as the selected package's, except the files
  // an item names in declared, which a reads directive brings.
  const cacheInputs = {};
  const cacheOrigins = {};
  for (const item of items) {
    const files = Object.keys(item.files ?? {}).sort();
    cacheInputs[item.closure] = files.map((file) => paths.indexOf(file));
    cacheOrigins[item.closure] = {
      origins: [selectedPackage, declaredRead],
      runs: files.map((file) => [(item.declared ?? []).includes(file) ? 1 : 0, 1]),
    };
  }
  const rowsOf = (unit) => unit.rows ?? (unit.items ?? []).flatMap((item) => item.rows);
  return {
    manifest: { run_id: runID, target: "check", toolchain_digest: toolchain },
    graph: { units: units.map((unit) => ({
      unit_id: unit.id, estimated_work_ms: unit.work ?? 1000, semantic_digest: unit.semantic ?? digest(7),
      row_bindings: rowsOf(unit).map((rowID) => ({ row_id: rowID, runner: "go" })),
      current_run_evidence_outputs: [`unit-results/${unit.id.replace(":", "-")}.json`],
    })) },
    source_inputs: paths.map((file) => ({ path: file, kind: "file", mode: "0644", byte_digest: content.get(file) })),
    cache: units.map((unit) => (unit.eligible === false
      ? { unit_id: unit.id, eligible: false, reason: "mode_off", input_digest: null, dependency_digest: null, items: [] }
      : { unit_id: unit.id, eligible: true, reason: null, input_digest: digest(900), dependency_digest: unit.items[0].closure,
        items: unit.items.map((item) => ({ item_id: item.id, row_ids: [...item.rows].sort(), input_digest: item.key,
          dependency_strategy: "go_packages", dependency_digest: item.closure })) })),
    cache_inputs: cacheInputs,
    cache_origins: cacheOrigins,
  };
}

// explain runs the explanation over two plans; outcomes give each unit's
// cache status, and ran the items each missed unit ran.
function explain(current, reference, outcomes, ran) {
  const plans = { current, reference };
  const cache = { hit: 0, miss: 0, bypass: 0 };
  for (const outcome of Object.values(outcomes)) cache[outcome] += 1;
  return cacheExplanation({
    runDir: "current", referenceDir: "reference", readPlan: (root) => plans[root],
    readEvents: (file) => {
      assert.equal(file, "current/unit-events.ndjson");
      return { cache, terminals: new Map(Object.entries(outcomes).map(([unitID, status]) => [unitID, { unit_id: unitID, cache_status: status }])) };
    },
    readUnitResult: (root, relative) => {
      assert.equal(root, "current");
      const unit = current.graph.units.find((candidate) => candidate.current_run_evidence_outputs[0] === relative);
      return { items_run: ran[unit.unit_id] ?? [] };
    },
  });
}

const item = (id, key, closure, files, extra = {}) => ({ id, rows: [id], key: digest(key), closure: digest(closure), files, ...extra });

test("a cache miss is explained item by item against an earlier plan", async () => {
  const b = { "pkg/b.go": digest(12) };
  const reference = plan("earlier", [
    { id: "go:inputs", items: [item("module.a.unit.inputs", 20, 30, { "pkg/a.go": digest(10), "pkg/gone.go": digest(11) })] },
    { id: "go:hit", items: [item("module.a.unit.hit", 21, 31, b)] },
    // Two rows packed in one unit then, in two units now.
    { id: "go:old", items: [item("module.a.unit.kept", 22, 31, b), item("module.a.unit.same", 23, 31, b)] },
    { id: "go:off", eligible: false, rows: ["module.a.unit.off"] },
    { id: "go:metadata", items: [item("module.a.unit.metadata", 24, 32, { "pkg/c.go": digest(13) })] },
    { id: "go:identity", items: [item("module.a.unit.identity", 25, 33, { "pkg/d.go": digest(14) })], semantic: digest(8) },
    { id: "go:other", items: [item("module.a.unit.other", 26, 34, { "pkg/e.go": digest(15) })] },
  ]);
  const current = plan("later", [
    { id: "go:inputs", work: 9000, items: [
      item("module.a.unit.inputs", 40, 50, { "pkg/a.go": digest(99), "pkg/new.go": digest(16) }, { declared: ["pkg/new.go"] }),
      item("module.a.unit.untouched", 41, 31, b)] },
    { id: "go:hit", items: [item("module.a.unit.hit", 21, 31, b)] },
    { id: "go:kept", items: [item("module.a.unit.kept", 22, 31, b)] },
    { id: "go:same", items: [item("module.a.unit.same", 23, 31, b)] },
    { id: "go:off", items: [item("module.a.unit.off", 43, 31, b)] },
    { id: "go:metadata", items: [item("module.a.unit.metadata", 44, 52, { "pkg/c.go": digest(13) })] },
    { id: "go:identity", items: [item("module.a.unit.identity", 45, 33, { "pkg/d.go": digest(14) })], semantic: digest(9) },
    { id: "go:other", items: [item("module.a.unit.other", 46, 34, { "pkg/e.go": digest(15) })] },
    { id: "go:new", items: [item("module.a.unit.new", 47, 31, b)] },
  ]);
  const outcomes = { "go:inputs": "miss", "go:hit": "hit", "go:kept": "hit", "go:same": "miss", "go:off": "miss", "go:metadata": "miss",
    "go:identity": "miss", "go:other": "miss", "go:new": "miss", "operation:build": "bypass" };
  // go:inputs ran one of its two items and replayed the other.
  const ran = { "go:inputs": ["module.a.unit.inputs"], "go:same": ["module.a.unit.same"], "go:off": ["module.a.unit.off"],
    "go:metadata": ["module.a.unit.metadata"], "go:identity": ["module.a.unit.identity"], "go:other": ["module.a.unit.other"], "go:new": ["module.a.unit.new"] };
  const report = await explain(current, reference, outcomes, ran);
  validateSchemaSync(report.schema_id, report);
  assert.deepEqual({ run: report.run_id, reference: report.reference_run_id, target: report.target, cache: report.cache, items: report.items },
    { run: "later", reference: "earlier", target: "check", cache: { hit: 2, miss: 7, bypass: 1 }, items: { ran: 7, replayed: 1 } });
  // A repacked row whose key is unchanged ran because its record was
  // missing, not because it is new.
  assert.deepEqual(report.causes, { inputs: 1, closure_metadata: 1, toolchain: 0, identity: 1, other: 1, same_key: 1, new_item: 1, reference_ineligible: 1 });
  assert.deepEqual(report.paths, [
    { path: "pkg/a.go", change: "changed", items: 1 }, { path: "pkg/gone.go", change: "removed", items: 1 }, { path: "pkg/new.go", change: "added", items: 1 },
  ]);
  assert.deepEqual(report.units[0], {
    unit_id: "go:inputs", rows: 2, first_row: "module.a.unit.inputs", estimated_work_ms: 9000, items: 2, items_run: 1, causes: ["inputs"],
    paths: [{ path: "pkg/a.go", change: "changed", origin: selectedPackage }, { path: "pkg/gone.go", change: "removed", origin: selectedPackage },
      { path: "pkg/new.go", change: "added", origin: declaredRead }], paths_omitted: 0,
  });
  // Each changed path carries why its closure holds it, the earlier
  // closure's reason for a path that is gone, and the report counts the
  // items behind each origin.
  assert.deepEqual(report.origins, [{ ...declaredRead, items: 1 }, { ...selectedPackage, items: 1 }]);
  assert.equal(report.origins_omitted, 0);
  assert.deepEqual(Object.fromEntries(report.units.map((unit) => [unit.unit_id, unit.causes.join(",")])), {
    "go:inputs": "inputs", "go:metadata": "closure_metadata", "go:new": "new_item", "go:off": "reference_ineligible",
    "go:other": "other", "go:same": "same_key", "go:identity": "identity",
  });
  const text = formatCacheExplanation(report);
  assert.match(text, /\[CACHE-ORIGIN\] items=1 kind=reads_directive path=pkg\/declared file=pkg\/a_test\.go\n/u);
  assert.deepEqual(text.split("\n").filter((line) => !line.startsWith("[CACHE-ORIGIN]")).slice(0, 6), [
    "[CACHE] run_id=later reference=earlier target=check hit=2 miss=7 bypass=1 items_ran=7 items_replayed=1",
    "[CACHE-CAUSES] inputs=1 closure_metadata=1 toolchain=0 identity=1 other=1 same_key=1 new_item=1 reference_ineligible=1",
    "[CACHE-PATH] items=1 change=changed path=pkg/a.go",
    "[CACHE-PATH] items=1 change=removed path=pkg/gone.go",
    "[CACHE-PATH] items=1 change=added path=pkg/new.go",
    "[CACHE-UNIT] unit=go:inputs rows=2 first_row=module.a.unit.inputs work_ms=9000 items_run=1/2 causes=inputs paths=pkg/a.go,pkg/gone.go,pkg/new.go",
  ]);

  // A changed toolchain is named beside changed inputs, and alone when the closure is the same.
  const repinned = await explain(plan("later", [
    { id: "go:inputs", items: [item("module.a.unit.inputs", 40, 50, { "pkg/a.go": digest(99) })] },
    { id: "go:other", items: [item("module.a.unit.other", 46, 34, { "pkg/e.go": digest(15) })] },
  ], { toolchain: digest(2) }), reference, { "go:inputs": "miss", "go:other": "miss" },
  { "go:inputs": ["module.a.unit.inputs"], "go:other": ["module.a.unit.other"] });
  assert.deepEqual(Object.fromEntries(repinned.units.map((unit) => [unit.unit_id, unit.causes])), { "go:inputs": ["inputs", "toolchain"], "go:other": ["toolchain"] });
});

test("a cache explanation is bounded and counts what it leaves out", async () => {
  const many = maximumExplainedUnits + 5;
  const wide = Object.fromEntries(Array.from({ length: maximumExplainedPaths + maximumUnitPaths }, (_, index) => [`pkg/f${String(index).padStart(3, "0")}.go`, digest(100 + index)]));
  const units = (seed) => Array.from({ length: many }, (_, index) => ({
    id: `go:${String(index).padStart(3, "0")}`, work: index,
    items: [item(`module.a.unit.r${String(index).padStart(3, "0")}`, seed + index, seed + 500, Object.fromEntries(Object.keys(wide).map((file) => [file, digest(seed)])))],
  }));
  const current = plan("later", units(2000));
  const ran = Object.fromEntries(current.cache.map((fact) => [fact.unit_id, fact.items.map((entry) => entry.item_id)]));
  const report = await explain(current, plan("earlier", units(1000)), Object.fromEntries(units(0).map((unit) => [unit.id, "miss"])), ran);
  validateSchemaSync(report.schema_id, report);
  assert.equal(report.units.length, maximumExplainedUnits);
  assert.equal(report.units_omitted, 5);
  assert.equal(report.units[0].unit_id, `go:${String(many - 1).padStart(3, "0")}`, "the heaviest unit is listed first");
  assert.equal(report.units[0].paths.length, maximumUnitPaths);
  assert.equal(report.units[0].paths_omitted, maximumExplainedPaths);
  assert.equal(report.paths.length, maximumExplainedPaths);
  assert.equal(report.paths_omitted, maximumUnitPaths);
  assert.equal(report.paths[0].items, many);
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
