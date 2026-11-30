import path from "node:path";

import { reduceCanonicalUnitIntervals } from "../evidence-accounting/index.mjs";
import { readRunPlan } from "./retained-plan.mjs";
import validateHarnessCacheExplanation from "../contract/generated/schema-validators/validateCartularyHarnessCacheExplanation.cjs";

// Why a run's units missed the cache (G75). The run's retained plan is
// compared with an earlier run's, unit by unit: both plans hold every eligible
// unit's dependency closure, so the comparison needs nothing beyond the two run
// roots. It is advisory: it never gates, never writes and reads no cache record.
export const cacheExplanationSchemaID = validateHarnessCacheExplanation.schemaID;
export const maximumExplainedUnits = 20;
export const maximumExplainedPaths = 20;
export const maximumExplainedOrigins = 20;
export const maximumUnitPaths = 8;
const causeNames = ["inputs", "closure_metadata", "toolchain", "unit", "other", "same_key", "new_unit", "reference_ineligible"];
const compareASCII = (left, right) => (left < right ? -1 : left > right ? 1 : 0);

function planIndex(plan) {
  return {
    plan,
    facts: new Map(plan.cache.map((fact) => [fact.unit_id, fact])),
    units: new Map(plan.graph.units.map((unit) => [unit.unit_id, unit])),
    closures: new Map(),
  };
}

// A unit's closure as path -> { identity, origin }, built once per
// dependency digest. The plan states why each member is in the closure as
// runs over the closure's members, in their order.
function closureOf(index, fact) {
  let closure = index.closures.get(fact.dependency_digest);
  if (!closure) {
    const recorded = index.plan.cache_origins[fact.dependency_digest];
    const origins = [];
    for (const [position, count] of recorded.runs) for (let member = 0; member < count; member += 1) origins.push(recorded.origins[position]);
    closure = new Map(index.plan.cache_inputs[fact.dependency_digest].map((position, member) => {
      const entry = index.plan.source_inputs[position];
      return [entry.path, { identity: `${entry.kind}:${entry.mode}:${entry.byte_digest}`, origin: origins[member] }];
    }));
    index.closures.set(fact.dependency_digest, closure);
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

// The causes of one miss. A closure that differs explains the miss by its
// paths. With the same closure, the key differs through another component:
// the toolchain pins, the unit's own definition, or something neither plan
// states apart.
function explainMiss(unitID, current, reference) {
  const fact = current.facts.get(unitID);
  const earlier = reference.facts.get(unitID);
  if (!earlier) return { causes: ["new_unit"], paths: [] };
  if (!earlier.eligible || !fact?.eligible) return { causes: ["reference_ineligible"], paths: [] };
  if (earlier.input_digest === fact.input_digest) return { causes: ["same_key"], paths: [] };
  const causes = [];
  let paths = [];
  if (earlier.dependency_digest !== fact.dependency_digest) {
    paths = changedPaths(closureOf(current, fact), closureOf(reference, earlier));
    causes.push(paths.length ? "inputs" : "closure_metadata");
  }
  if (current.plan.manifest.toolchain_digest !== reference.plan.manifest.toolchain_digest) causes.push("toolchain");
  if (current.units.get(unitID)?.semantic_digest !== reference.units.get(unitID)?.semantic_digest && causes.length === 0) causes.push("unit");
  if (causes.length === 0) causes.push("other");
  return { causes, paths };
}

/**
 * Explain the cache misses of the run at runDir against the plan of the
 * earlier run at referenceDir. The readers are explicit ports so synthetic
 * runs can be explained without a checkout producing them.
 */
export async function cacheExplanation({ runDir, referenceDir, readPlan = readRunPlan, readEvents = reduceCanonicalUnitIntervals }) {
  const current = planIndex(readPlan(runDir));
  const reference = planIndex(readPlan(referenceDir));
  const events = await readEvents(path.join(runDir, "unit-events.ndjson"));
  const causes = Object.fromEntries(causeNames.map((name) => [name, 0]));
  const pathUnits = new Map();
  const originUnits = new Map();
  const units = [];
  for (const [unitID, terminal] of events.terminals) {
    if (terminal.cache_status !== "miss") continue;
    const explanation = explainMiss(unitID, current, reference);
    for (const cause of explanation.causes) causes[cause] += 1;
    const through = new Set();
    for (const entry of explanation.paths) {
      const key = `${entry.change}\0${entry.path}`;
      pathUnits.set(key, (pathUnits.get(key) ?? 0) + 1);
      through.add(`${entry.origin.kind}\0${entry.origin.path}\0${entry.origin.file}`);
    }
    for (const key of through) originUnits.set(key, (originUnits.get(key) ?? 0) + 1);
    const planned = current.units.get(unitID);
    const rows = (planned?.row_bindings ?? []).map((binding) => binding.row_id).sort(compareASCII);
    units.push({
      unit_id: unitID, rows: rows.length, first_row: rows[0] ?? "", estimated_work_ms: planned?.estimated_work_ms ?? 0,
      causes: explanation.causes, paths: explanation.paths.slice(0, maximumUnitPaths),
      paths_omitted: Math.max(0, explanation.paths.length - maximumUnitPaths),
    });
  }
  units.sort((left, right) => right.estimated_work_ms - left.estimated_work_ms || compareASCII(left.unit_id, right.unit_id));
  const paths = [...pathUnits].map(([key, count]) => {
    const [change, file] = key.split("\0");
    return { path: file, change, units: count };
  }).sort((left, right) => right.units - left.units || compareASCII(left.path, right.path) || compareASCII(left.change, right.change));
  // Why the missed units hold what changed: each origin with the units that
  // hold a changed path through it.
  const origins = [...originUnits].map(([key, count]) => {
    const [kind, originPath, file] = key.split("\0");
    return { kind, path: originPath, file, units: count };
  }).sort((left, right) => right.units - left.units || compareASCII(left.kind, right.kind) || compareASCII(left.path, right.path) || compareASCII(left.file, right.file));
  return {
    schema_id: cacheExplanationSchemaID,
    run_id: current.plan.manifest.run_id, reference_run_id: reference.plan.manifest.run_id, target: current.plan.manifest.target,
    cache: { hit: events.cache.hit, miss: events.cache.miss, bypass: events.cache.bypass },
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
    `[CACHE] run_id=${report.run_id} reference=${report.reference_run_id} target=${report.target} hit=${report.cache.hit} miss=${report.cache.miss} bypass=${report.cache.bypass}`,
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
    if (!add(`[CACHE-PATH] units=${entry.units} change=${entry.change} path=${entry.path}`)) break;
    shownPaths += 1;
  }
  let shownOrigins = 0;
  for (const origin of report.origins) {
    if (!add(`[CACHE-ORIGIN] units=${origin.units} kind=${origin.kind}${origin.path ? ` path=${origin.path}` : ""}${origin.file ? ` file=${origin.file}` : ""}`)) break;
    shownOrigins += 1;
  }
  let shownUnits = 0;
  for (const unit of report.units) {
    const paths = unit.paths.slice(0, maximumTextUnitPaths).map((entry) => entry.path);
    const omitted = unit.paths_omitted + unit.paths.length - paths.length;
    if (!add(`[CACHE-UNIT] unit=${unit.unit_id} rows=${unit.rows}${unit.first_row ? ` first_row=${unit.first_row}` : ""} work_ms=${unit.estimated_work_ms} causes=${unit.causes.join(",")}` +
      `${paths.length ? ` paths=${paths.join(",")}` : ""}${omitted ? ` paths_omitted=${omitted}` : ""}`)) break;
    shownUnits += 1;
  }
  const units = report.units_omitted + report.units.length - shownUnits;
  const paths = report.paths_omitted + report.paths.length - shownPaths;
  const origins = report.origins_omitted + report.origins.length - shownOrigins;
  if (units || paths || origins) lines.push(`[CACHE-OMITTED] units=${units} paths=${paths} origins=${origins}`);
  return `${lines.join("\n")}\n`;
}
