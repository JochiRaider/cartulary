import path from "node:path";

import { readRetainedArtifactBytes } from "../contract/artifact-reader.mjs";
import { assertSchema } from "../contract/schema-validation.mjs";
import { parseStrictJSON } from "../contract/strict-json.mjs";
import { readCanonicalUnitEvents } from "../evidence-accounting/index.mjs";
import validateHarnessExecutionComparison from "../contract/generated/schema-validators/validateCartularyHarnessExecutionComparison.cjs";
import validateHarnessRunEnvironment from "../contract/generated/schema-validators/validateCartularyHarnessRunEnvironment.cjs";
import validateHarnessRunManifest from "../contract/generated/schema-validators/validateCartularyHarnessRunManifest.cjs";
import validateHarnessUnitExecution from "../contract/generated/schema-validators/validateCartularyHarnessUnitExecution.cjs";

// How two runs executed, unit by unit (TH-HARNESS-REQ-883, G160). The same
// component should execute the same way on every run: this names the units
// that did not, by what differed. A unit differs by its cache outcome, by
// what a producer in it did (reused, built or installed), or by time: its
// duration left the band while both runs executed it. Each changed unit
// carries the phases and stages that moved, and the report ends with the
// facts of the two runs' environments that differ. It is advisory: it reads
// retained evidence and writes nothing.
export const executionComparisonSchemaID = validateHarnessExecutionComparison.schemaID;
// On one tree a unit's time stays within the larger of one second and 15% of
// the longer run (D126).
export const consistencyBand = Object.freeze({ absolute_ms: 1000, relative_percent: 15 });
export const maximumChangedUnits = 40;
// A phase or stage is listed when it moved by at least this much.
const minimumListedDeltaMS = 500;
const maximumListedPhases = 16;
const maximumListedStages = 32;
const maximumEnvironmentFacts = 64;
const compareASCII = (left, right) => (left < right ? -1 : left > right ? 1 : 0);
const recordBytes = 4 * 1024 * 1024;

/** Whether two durations of one unit are outside the consistency band. */
export function outsideBand(left, right) {
  return Math.abs(left - right) > Math.max(consistencyBand.absolute_ms, (consistencyBand.relative_percent / 100) * Math.max(left, right));
}

const unitFile = (unitID) => `${unitID.replace(/[^A-Za-z0-9_.-]+/gu, "-")}.json`;

function readOptional(runDir, relative, validator) {
  let bytes;
  try {
    bytes = readRetainedArtifactBytes(runDir, relative, recordBytes);
  } catch (error) {
    if (error.code === "ENOENT") return null;
    throw error;
  }
  const value = parseStrictJSON(bytes.toString("utf8"));
  assertSchema(validator, value);
  return value;
}

/**
 * What a retained run executed: per unit its cache outcome, duration, phase
 * totals and execution record; and the run's environment record, null for a
 * run that has none.
 */
export async function readRunExecution(runDir) {
  const manifest = readOptional(runDir, "run-manifest.json", validateHarnessRunManifest);
  if (manifest === null) throw new Error(`${runDir} has no run manifest`);
  const units = new Map();
  const open = new Map();
  let wall = 0;
  for await (const event of readCanonicalUnitEvents(path.join(runDir, "unit-events.ndjson"))) {
    wall = event.monotonic_ms;
    if (event.unit_id === "harness:run") continue;
    if (event.event === "queued") {
      units.set(event.unit_id, { first_row: [...event.row_ids].sort(compareASCII)[0] ?? null, cache: "none", started: null, duration_ms: null, phases: new Map(), work: [], stages: [] });
      continue;
    }
    const unit = units.get(event.unit_id);
    if (!unit) continue;
    if (event.event === "cache_hit" || event.event === "cache_miss" || event.event === "cache_bypass") unit.cache = event.event.slice("cache_".length);
    else if (event.event === "started") unit.started = event.monotonic_ms;
    else if (event.event === "phase_started") open.set(event.interval_id, event.monotonic_ms);
    else if (event.event === "phase_finished" && open.has(event.interval_id)) {
      unit.phases.set(event.phase, (unit.phases.get(event.phase) ?? 0) + event.monotonic_ms - open.get(event.interval_id));
      open.delete(event.interval_id);
    } else if (["completed", "failed", "cancelled"].includes(event.event) && unit.started !== null) unit.duration_ms = event.monotonic_ms - unit.started;
  }
  for (const [unitID, unit] of units) {
    if (unit.started === null) continue;
    const record = readOptional(runDir, `unit-execution/${unitFile(unitID)}`, validateHarnessUnitExecution);
    if (record) Object.assign(unit, { work: record.work, stages: record.stages });
  }
  return { run_id: manifest.run_id, target: manifest.target, wall_ms: wall, units, environment: readOptional(runDir, "environment.json", validateHarnessRunEnvironment) };
}

// A record as dotted facts: { "docker.volumes": 58, ... }.
function facts(value, prefix = "", into = new Map()) {
  if (value !== null && typeof value === "object") {
    for (const key of Object.keys(value).sort(compareASCII)) facts(value[key], prefix ? `${prefix}.${key}` : key, into);
  } else if (prefix !== "schema_id") into.set(prefix, value);
  return into;
}

function environmentDifferences(run, reference) {
  if (run === null || reference === null) return null;
  const left = facts(run), right = facts(reference);
  // An absent engine is one null fact; against a present one, each of the
  // present engine's facts differs from null.
  return [...new Set([...left.keys(), ...right.keys()])].sort(compareASCII)
    .filter((fact) => left.get(fact) !== right.get(fact))
    .map((fact) => ({ fact, run: left.get(fact) ?? null, reference: right.get(fact) ?? null }))
    .slice(0, maximumEnvironmentFacts);
}

function workDifferences(run, reference) {
  const index = (entries) => new Map(entries.map((entry) => [entry.producer, { mode: entry.mode, reason: entry.reason }]));
  const left = index(run), right = index(reference);
  return [...new Set([...left.keys(), ...right.keys()])].sort(compareASCII)
    .filter((producer) => left.get(producer)?.mode !== right.get(producer)?.mode)
    .map((producer) => ({ producer, run: left.get(producer) ?? null, reference: right.get(producer) ?? null }));
}

function stageDifferences(run, reference) {
  const total = (entries) => {
    const totals = new Map();
    for (const entry of entries) totals.set(entry.name, (totals.get(entry.name) ?? 0) + entry.duration_ms);
    return totals;
  };
  const left = total(run), right = total(reference);
  return [...new Set([...left.keys(), ...right.keys()])]
    .map((name) => ({ name, run_ms: left.get(name) ?? null, reference_ms: right.get(name) ?? null }))
    .filter((stage) => Math.abs((stage.run_ms ?? 0) - (stage.reference_ms ?? 0)) >= minimumListedDeltaMS)
    .sort((a, b) => Math.abs((b.run_ms ?? 0) - (b.reference_ms ?? 0)) - Math.abs((a.run_ms ?? 0) - (a.reference_ms ?? 0)) || compareASCII(a.name, b.name))
    .slice(0, maximumListedStages);
}

function phaseDifferences(run, reference) {
  return [...new Set([...run.keys(), ...reference.keys()])]
    .map((phase) => ({ phase, run_ms: run.get(phase) ?? 0, reference_ms: reference.get(phase) ?? 0 }))
    .filter((phase) => Math.abs(phase.run_ms - phase.reference_ms) >= minimumListedDeltaMS)
    .sort((a, b) => Math.abs(b.run_ms - b.reference_ms) - Math.abs(a.run_ms - a.reference_ms) || compareASCII(a.phase, b.phase))
    .slice(0, maximumListedPhases);
}

/**
 * Compare how the run at runDir executed with the run at referenceDir. The
 * reader is a port, so synthetic runs can be compared without a run root.
 */
export async function executionComparison({ runDir, referenceDir, readRun = readRunExecution }) {
  const [run, reference] = [await readRun(runDir), await readRun(referenceDir)];
  const changed = [];
  let compared = 0, onlyInRun = 0;
  for (const unitID of [...run.units.keys()].sort(compareASCII)) {
    const left = run.units.get(unitID), right = reference.units.get(unitID);
    if (!right) {
      onlyInRun += 1;
      continue;
    }
    compared += 1;
    const work = workDifferences(left.work, right.work);
    const reasons = [];
    if (left.cache !== right.cache) reasons.push("cache");
    if (work.length > 0) reasons.push("work");
    if (left.duration_ms !== null && right.duration_ms !== null && outsideBand(left.duration_ms, right.duration_ms)) reasons.push("time");
    if (reasons.length === 0) continue;
    changed.push({ unit_id: unitID, first_row: left.first_row, reasons, cache: { run: left.cache, reference: right.cache },
      duration_ms: { run: left.duration_ms, reference: right.duration_ms }, work,
      phases: phaseDifferences(left.phases, right.phases), stages: stageDifferences(left.stages, right.stages) });
  }
  const delta = (unit) => Math.abs((unit.duration_ms.run ?? 0) - (unit.duration_ms.reference ?? 0));
  changed.sort((a, b) => delta(b) - delta(a) || compareASCII(a.unit_id, b.unit_id));
  const describe = (value) => ({ run_id: value.run_id, target: value.target, wall_ms: value.wall_ms });
  return {
    schema_id: executionComparisonSchemaID,
    run: describe(run), reference: describe(reference), band: { ...consistencyBand },
    units_compared: compared,
    changed: changed.slice(0, maximumChangedUnits), changed_omitted: Math.max(0, changed.length - maximumChangedUnits),
    only_in_run: onlyInRun, only_in_reference: [...reference.units.keys()].filter((unitID) => !run.units.has(unitID)).length,
    environment: environmentDifferences(run.environment, reference.environment),
  };
}

/**
 * The units that break consistency between two runs of one tree: executed by
 * both with one cache outcome, yet a producer in them did something else, or
 * their time left the band. A unit whose cache outcome differs is the cache's
 * to explain, not a violation.
 */
export function consistencyViolations(report) {
  return report.changed.filter((unit) => unit.cache.run === unit.cache.reference && unit.cache.run !== "hit" && unit.reasons.some((reason) => reason !== "cache"));
}

const seconds = (ms) => (ms === null ? "-" : `${(ms / 1000).toFixed(1)}s`);
// The text form stays inside the command's output budget.
const maximumTextBytes = 7400;

/** The comparison as bounded text; it counts what it leaves out. */
export function formatExecutionComparison(report) {
  const lines = [
    `[EXECUTION] run_id=${report.run.run_id} reference=${report.reference.run_id} target=${report.run.target} wall=${seconds(report.run.wall_ms)} reference_wall=${seconds(report.reference.wall_ms)} ` +
      `units_compared=${report.units_compared} changed=${report.changed.length + report.changed_omitted} only_in_run=${report.only_in_run} only_in_reference=${report.only_in_reference} ` +
      `band=${report.band.absolute_ms}ms_or_${report.band.relative_percent}%`,
  ];
  let bytes = Buffer.byteLength(lines[0]) + 1;
  const add = (line) => {
    const size = Buffer.byteLength(line) + 1;
    if (bytes + size > maximumTextBytes) return false;
    lines.push(line);
    bytes += size;
    return true;
  };
  let shown = 0;
  for (const unit of report.changed) {
    const work = unit.work.map((entry) => `${entry.producer}:${entry.run ? `${entry.run.mode}(${entry.run.reason})` : "-"}<-${entry.reference ? `${entry.reference.mode}(${entry.reference.reason})` : "-"}`);
    const phases = unit.phases.map((phase) => `${phase.phase}:${seconds(phase.run_ms)}<-${seconds(phase.reference_ms)}`);
    const stages = unit.stages.map((stage) => `${stage.name.replaceAll(" ", "_")}:${seconds(stage.run_ms)}<-${seconds(stage.reference_ms)}`);
    if (!add(`[EXECUTION-UNIT] unit=${unit.unit_id}${unit.first_row ? ` first_row=${unit.first_row}` : ""} reasons=${unit.reasons.join(",")} cache=${unit.cache.run}<-${unit.cache.reference} ` +
      `duration=${seconds(unit.duration_ms.run)}<-${seconds(unit.duration_ms.reference)}${work.length ? ` work=${work.join(",")}` : ""}${phases.length ? ` phases=${phases.join(",")}` : ""}${stages.length ? ` stages=${stages.join(",")}` : ""}`)) break;
    shown += 1;
  }
  const omitted = report.changed_omitted + report.changed.length - shown;
  if (omitted) lines.push(`[EXECUTION-OMITTED] units=${omitted}`);
  if (report.environment === null) lines.push("[EXECUTION-ENVIRONMENT] not recorded by both runs");
  else for (const fact of report.environment) if (!add(`[EXECUTION-ENVIRONMENT] ${fact.fact}=${fact.run}<-${fact.reference}`)) break;
  return `${lines.join("\n")}\n`;
}
