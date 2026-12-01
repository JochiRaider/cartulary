import path from "node:path";

import { reduceCanonicalUnitIntervals } from "../evidence-accounting/index.mjs";
import { readRetainedArtifactBytes } from "../contract/artifact-reader.mjs";
import { parseStrictJSON } from "../contract/strict-json.mjs";
import { assertSchema } from "../contract/schema-validation.mjs";
import { readRunPlan } from "./retained-plan.mjs";
import validateHarnessCacheExplanation from "../contract/generated/schema-validators/validateCartularyHarnessCacheExplanation.cjs";
import validateHarnessUnitResult from "../contract/generated/schema-validators/validateCartularyHarnessUnitResult.cjs";

// Why a run's cached work ran again (G75, G127). The cache keeps a record per
// item, so the explanation speaks of items: for each missed unit, the unit
// result names the items it ran, and each is compared with the same item of
// an earlier run's retained plan, matched by its ID and rows whatever unit
// packed it. Units only group the report. It is advisory: it never gates,
// never writes and reads no cache record.
export const cacheExplanationSchemaID = validateHarnessCacheExplanation.schemaID;
export const maximumExplainedUnits = 20;
export const maximumExplainedPaths = 20;
export const maximumExplainedOrigins = 20;
export const maximumUnitPaths = 8;
const causeNames = ["inputs", "closure_metadata", "toolchain", "identity", "other", "same_key", "new_item", "reference_ineligible"];
const compareASCII = (left, right) => (left < right ? -1 : left > right ? 1 : 0);
const unitResultBytes = 4 * 1024 * 1024;

const itemKey = (item) => `${item.item_id}\0${[...item.row_ids].sort(compareASCII).join(",")}`;

function planIndex(plan) {
  const index = { plan, facts: new Map(), units: new Map(), items: new Map(), ineligibleRows: new Set(), closures: new Map() };
  for (const unit of plan.graph.units) index.units.set(unit.unit_id, unit);
  for (const fact of plan.cache) {
    index.facts.set(fact.unit_id, fact);
    if (!fact.eligible) {
      for (const binding of index.units.get(fact.unit_id)?.row_bindings ?? []) index.ineligibleRows.add(binding.row_id);
      continue;
    }
    for (const item of fact.items) index.items.set(itemKey(item), { item, unitID: fact.unit_id });
  }
  return index;
}

// A closure as path -> { identity, origin }, built once per dependency
// digest. The plan states why each member is in the closure as runs over the
// closure's members, in their order.
function closureOf(index, digest) {
  let closure = index.closures.get(digest);
  if (!closure) {
    const recorded = index.plan.cache_origins[digest];
    const origins = [];
    for (const [position, count] of recorded.runs) for (let member = 0; member < count; member += 1) origins.push(recorded.origins[position]);
    closure = new Map(index.plan.cache_inputs[digest].map((position, member) => {
      const entry = index.plan.source_inputs[position];
      return [entry.path, { identity: `${entry.kind}:${entry.mode}:${entry.byte_digest}`, origin: origins[member] }];
    }));
    index.closures.set(digest, closure);
  }
  return closure;
}

// The paths that differ, each with why its closure holds it: the current
// closure's origin, or the earlier one's for a path that is gone.
function changedPaths(current, reference) {
  const paths = [];
  for (const [file, { identity, origin }] of current) {
    if (!reference.has(file)) paths.push({ path: file, change: "added", origin });
    else if (reference.get(file).identity !== identity) paths.push({ path: file, change: "changed", origin });
  }
  for (const [file, { origin }] of reference) if (!current.has(file)) paths.push({ path: file, change: "removed", origin });
  return paths.sort((left, right) => compareASCII(left.path, right.path));
}

// The causes of one item that ran. A closure that differs explains it by its
// paths. With the same closure, its key differs through another component:
// the toolchain pins, its identity (its unit's definition), or something
// neither plan states apart.
function explainItem(item, unitID, current, reference) {
  const earlier = reference.items.get(itemKey(item));
  if (!earlier) {
    return { causes: [item.row_ids.some((row) => reference.ineligibleRows.has(row)) ? "reference_ineligible" : "new_item"], paths: [] };
  }
  if (earlier.item.input_digest === item.input_digest) return { causes: ["same_key"], paths: [] };
  const causes = [];
  let paths = [];
  if (earlier.item.dependency_digest !== item.dependency_digest) {
    paths = changedPaths(closureOf(current, item.dependency_digest), closureOf(reference, earlier.item.dependency_digest));
    causes.push(paths.length ? "inputs" : "closure_metadata");
  }
  if (current.plan.manifest.toolchain_digest !== reference.plan.manifest.toolchain_digest) causes.push("toolchain");
  if (causes.length === 0 && current.units.get(unitID)?.semantic_digest !== reference.units.get(earlier.unitID)?.semantic_digest) causes.push("identity");
  if (causes.length === 0) causes.push("other");
  return { causes, paths };
}

// readRunUnitResult reads a unit's result from a run root: the items it ran.
export function readRunUnitResult(runDir, relative) {
  const value = parseStrictJSON(readRetainedArtifactBytes(runDir, relative, unitResultBytes).toString("utf8"));
  assertSchema(validateHarnessUnitResult, value);
  return value;
}

/**
 * Explain the cache misses of the run at runDir against the plan of the
 * earlier run at referenceDir. The readers are explicit ports so synthetic
 * runs can be explained without a checkout producing them.
 */
export async function cacheExplanation({ runDir, referenceDir, readPlan = readRunPlan, readEvents = reduceCanonicalUnitIntervals, readUnitResult = readRunUnitResult }) {
  const current = planIndex(readPlan(runDir));
  const reference = planIndex(readPlan(referenceDir));
  const events = await readEvents(path.join(runDir, "unit-events.ndjson"));
  const causes = Object.fromEntries(causeNames.map((name) => [name, 0]));
  const items = { ran: 0, replayed: 0 };
  const pathItems = new Map();
  const originItems = new Map();
  const units = [];
  for (const [unitID, terminal] of events.terminals) {
    if (terminal.cache_status !== "miss") continue;
    const planned = current.units.get(unitID);
    const fact = current.facts.get(unitID);
    if (!planned || !fact?.eligible) continue;
    const resultPath = planned.current_run_evidence_outputs?.find((name) => name.startsWith("unit-results/"));
    const ran = new Set(resultPath ? readUnitResult(runDir, resultPath).items_run : []);
    const unitCauses = new Set();
    const unitPaths = new Map();
    let itemsRun = 0;
    for (const item of fact.items) {
      if (!ran.has(item.item_id)) {
        items.replayed += 1;
        continue;
      }
      items.ran += 1;
      itemsRun += 1;
      const explanation = explainItem(item, unitID, current, reference);
      for (const cause of explanation.causes) {
        causes[cause] += 1;
        unitCauses.add(cause);
      }
      const through = new Set();
      for (const entry of explanation.paths) {
        const key = `${entry.change}\0${entry.path}`;
        pathItems.set(key, (pathItems.get(key) ?? 0) + 1);
        through.add(`${entry.origin.kind}\0${entry.origin.path}\0${entry.origin.file}`);
        if (!unitPaths.has(entry.path)) unitPaths.set(entry.path, entry);
      }
      for (const key of through) originItems.set(key, (originItems.get(key) ?? 0) + 1);
    }
    const rows = (planned.row_bindings ?? []).map((binding) => binding.row_id).sort(compareASCII);
    const paths = [...unitPaths.values()].sort((left, right) => compareASCII(left.path, right.path));
    units.push({
      unit_id: unitID, rows: rows.length, first_row: rows[0] ?? "", estimated_work_ms: planned.estimated_work_ms ?? 0,
      items: fact.items.length, items_run: itemsRun,
      causes: causeNames.filter((name) => unitCauses.has(name)), paths: paths.slice(0, maximumUnitPaths),
      paths_omitted: Math.max(0, paths.length - maximumUnitPaths),
    });
  }
  // A unit that ran no item was missed for a reason no item states: say so.
  for (const unit of units) if (unit.causes.length === 0) unit.causes.push("other");
  units.sort((left, right) => right.estimated_work_ms - left.estimated_work_ms || compareASCII(left.unit_id, right.unit_id));
  const paths = [...pathItems].map(([key, count]) => {
    const [change, file] = key.split("\0");
    return { path: file, change, items: count };
  }).sort((left, right) => right.items - left.items || compareASCII(left.path, right.path) || compareASCII(left.change, right.change));
  // Why the items that ran hold what changed: each origin with the items that
  // hold a changed path through it.
  const origins = [...originItems].map(([key, count]) => {
    const [kind, originPath, file] = key.split("\0");
    return { kind, path: originPath, file, items: count };
  }).sort((left, right) => right.items - left.items || compareASCII(left.kind, right.kind) || compareASCII(left.path, right.path) || compareASCII(left.file, right.file));
  return {
    schema_id: cacheExplanationSchemaID,
    run_id: current.plan.manifest.run_id, reference_run_id: reference.plan.manifest.run_id, target: current.plan.manifest.target,
    cache: { hit: events.cache.hit, miss: events.cache.miss, bypass: events.cache.bypass },
    items,
    causes,
    paths: paths.slice(0, maximumExplainedPaths), paths_omitted: Math.max(0, paths.length - maximumExplainedPaths),
    origins: origins.slice(0, maximumExplainedOrigins), origins_omitted: Math.max(0, origins.length - maximumExplainedOrigins),
    units: units.slice(0, maximumExplainedUnits), units_omitted: Math.max(0, units.length - maximumExplainedUnits),
  };
}

// The text form stays inside the command's output budget.
const maximumTextBytes = 7400;
const maximumTextUnitPaths = 3;

/** The explanation as bounded text; it counts every unit and path it leaves out. */
export function formatCacheExplanation(report) {
  const lines = [
    `[CACHE] run_id=${report.run_id} reference=${report.reference_run_id} target=${report.target} hit=${report.cache.hit} miss=${report.cache.miss} bypass=${report.cache.bypass} items_ran=${report.items.ran} items_replayed=${report.items.replayed}`,
    `[CACHE-CAUSES] ${causeNames.map((name) => `${name}=${report.causes[name]}`).join(" ")}`,
  ];
  let bytes = Buffer.byteLength(lines.join("\n")) + 1;
  const add = (line) => {
    const size = Buffer.byteLength(line) + 1;
    if (bytes + size > maximumTextBytes) return false;
    lines.push(line);
    bytes += size;
    return true;
  };
  let shownPaths = 0;
  for (const entry of report.paths) {
    if (!add(`[CACHE-PATH] items=${entry.items} change=${entry.change} path=${entry.path}`)) break;
    shownPaths += 1;
  }
  let shownOrigins = 0;
  for (const origin of report.origins) {
    if (!add(`[CACHE-ORIGIN] items=${origin.items} kind=${origin.kind}${origin.path ? ` path=${origin.path}` : ""}${origin.file ? ` file=${origin.file}` : ""}`)) break;
    shownOrigins += 1;
  }
  let shownUnits = 0;
  for (const unit of report.units) {
    const paths = unit.paths.slice(0, maximumTextUnitPaths).map((entry) => entry.path);
    const omitted = unit.paths_omitted + unit.paths.length - paths.length;
    if (!add(`[CACHE-UNIT] unit=${unit.unit_id} rows=${unit.rows}${unit.first_row ? ` first_row=${unit.first_row}` : ""} work_ms=${unit.estimated_work_ms} items_run=${unit.items_run}/${unit.items} causes=${unit.causes.join(",")}` +
      `${paths.length ? ` paths=${paths.join(",")}` : ""}${omitted ? ` paths_omitted=${omitted}` : ""}`)) break;
    shownUnits += 1;
  }
  const units = report.units_omitted + report.units.length - shownUnits;
  const paths = report.paths_omitted + report.paths.length - shownPaths;
  const origins = report.origins_omitted + report.origins.length - shownOrigins;
  if (units || paths || origins) lines.push(`[CACHE-OMITTED] units=${units} paths=${paths} origins=${origins}`);
  return `${lines.join("\n")}\n`;
}
