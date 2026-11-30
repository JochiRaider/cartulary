import { createHash } from "node:crypto";
import { parseStrictJSON } from "../contract/strict-json.mjs";
import { closeSync, constants, createReadStream, fstatSync, openSync, readSync } from "node:fs";
import { createInterface } from "node:readline";
import path from "node:path";

import { assertMachineEvidencePath } from "../contract/artifact-reader.mjs";
import { maximumPhasesPerUnit } from "../contract/generated/instrumentation-definitions.mjs";
import { openDirectory } from "../contract/secure-directory.mjs";
import validateHarnessUnitEvent from "../contract/generated/schema-validators/validateCartularyHarnessUnitEvent.cjs";
import validateHarnessUnitEventPrefix from "../contract/generated/schema-validators/validateCartularyHarnessUnitEventPrefix.cjs";
import { assertSchema } from "../contract/schema-validation.mjs";

const defaultCanonicalEventLineLimit = 1024 * 1024;
const terminalEventNames = new Set(["completed", "failed", "skipped", "cancelled"]);
const terminalStatuses = new Map([
  ["completed", "passed"],
  ["failed", "failed"],
  ["skipped", "skipped"],
  ["cancelled", "cancelled"],
]);

const maximumAttributedUnits = 8;

// A wait_ended's attribution against its segment (TH-HARNESS-REQ-371):
// resources sorted by name, units by overlap descending then ID, no value
// over the segment, and a blocked segment's resources covering all of it.
function checkWaitAttribution(event, duration, registrations) {
  const resources = event.blocked_resources;
  const units = event.blocking_units;
  const omitted = event.blocking_units_omitted;
  const blocked = event.wait_reason === "resources" || event.wait_reason === "exclusive_barrier";
  const invalid = blocked !== (resources.length > 0) || blocked !== (units.length > 0) ||
    (!blocked && omitted !== 0) || units.length > maximumAttributedUnits ||
    (omitted > 0 && units.length < maximumAttributedUnits) ||
    resources.some((r, i) => r.blocked_ms > duration || (i > 0 && r.resource <= resources[i - 1].resource)) ||
    (blocked && resources.reduce((sum, r) => sum + r.blocked_ms, 0) < duration) ||
    units.some((u, i) => u.overlap_ms > duration || u.unit_id === event.unit_id ||
      (registrations !== null && !registrations.has(u.unit_id)) ||
      (i > 0 && (u.overlap_ms > units[i - 1].overlap_ms ||
        (u.overlap_ms === units[i - 1].overlap_ms && u.unit_id <= units[i - 1].unit_id))));
  if (invalid) throw new Error("invalid wait authority");
}

function abortError() {
  const error = new Error("canonical event iteration was cancelled");
  error.name = "AbortError";
  return error;
}

export async function* readCanonicalUnitEvents(file, options = {}) {
  const maxLineBytes = options.maxLineBytes ?? defaultCanonicalEventLineLimit;
  if (!Number.isSafeInteger(maxLineBytes) || maxLineBytes < 1024) {
    throw new Error("canonical event maxLineBytes must be a safe integer of at least 1024");
  }
  const prefix = options.prefix;
  if (prefix !== undefined) assertSchema(validateHarnessUnitEventPrefix, prefix);
  assertMachineEvidencePath(file);
  let descriptor;
  let parent;
  try {
    parent = openDirectory(path.dirname(file));
    descriptor = openSync(`/proc/self/fd/${parent}/${path.basename(file)}`, constants.O_RDONLY | constants.O_NOFOLLOW | constants.O_NONBLOCK);
  } catch (error) {
    if (error.code === "ENOENT") throw new Error(`${file} is required canonical event evidence`);
    throw error;
  } finally {
    if (parent !== undefined) closeSync(parent);
  }
  let input;
  let stat;
  try {
    stat = fstatSync(descriptor, { bigint: true });
    if (!stat.isFile() || stat.nlink !== 1n) throw new Error(`${file} must be an unaliased non-symlink regular canonical event file`);
    if (stat.size === 0n) throw new Error(`${file} is empty`);
    if (stat.size > BigInt(Number.MAX_SAFE_INTEGER)) throw new Error("canonical event file exceeds addressable size");
    if (prefix !== undefined) {
      if (prefix.file !== file || stat.dev.toString() !== prefix.device || stat.ino.toString() !== prefix.inode ||
          stat.size < BigInt(prefix.byte_length) || stat.uid !== BigInt(process.getuid()) ||
          stat.nlink !== 1n || (stat.mode & 0o777n) !== 0o600n) {
        throw new Error("canonical event prefix inode authority does not match");
      }
      const boundary = Buffer.alloc(1);
      if (readSync(descriptor, boundary, 0, 1, prefix.byte_length - 1) !== 1 || boundary[0] !== 10) {
        throw new Error("canonical event prefix must end at a complete record boundary");
      }
    }
    input = createReadStream(file, { fd: descriptor, autoClose: false, encoding: "utf8", start: 0, end: prefix === undefined ? Number(stat.size) - 1 : prefix.byte_length - 1 });
  } catch (error) {
    closeSync(descriptor);
    throw error;
  }
  const lines = createInterface({ input, crlfDelay: Number.POSITIVE_INFINITY });
  const signal = options.signal;
  let previousSeq = 0;
  let previousMonotonicMs = 0;
  let lineNumber = 0;
  let eventCount = 0;
  const onAbort = () => input.destroy(abortError());
  if (signal?.aborted) onAbort();
  signal?.addEventListener("abort", onAbort, { once: true });
  try {
    for await (const line of lines) {
      lineNumber += 1;
      if (signal?.aborted) throw abortError();
      if (line === "") continue;
      const lineBytes = Buffer.byteLength(line, "utf8");
      if (lineBytes > maxLineBytes) {
        throw new Error(`${file} line ${lineNumber} exceeds ${maxLineBytes} bytes`);
      }
      let event;
      try {
        event = parseStrictJSON(line, "canonical event");
      } catch (error) {
        throw new Error(`${file} line ${lineNumber} is invalid JSON: ${error.message}`);
      }
      assertSchema(validateHarnessUnitEvent, event);
      if (
        terminalEventNames.has(event.event) &&
        event.status !== terminalStatuses.get(event.event)
      ) {
        throw new Error(`${file} terminal event ${event.event} has inconsistent status ${event.status}`);
      }
      if (event.seq !== previousSeq + 1) {
        throw new Error(`${file} sequence ${event.seq} is not contiguous at line ${lineNumber}`);
      }
      if (event.monotonic_ms < previousMonotonicMs) {
        throw new Error(`${file} monotonic time regresses at line ${lineNumber}`);
      }
      previousSeq = event.seq;
      previousMonotonicMs = event.monotonic_ms;
      eventCount += 1;
      yield event;
    }
    if (eventCount === 0) throw new Error(`${file} is empty`);
    if (prefix !== undefined && previousSeq !== prefix.last_seq) {
      throw new Error("canonical event prefix final sequence does not match");
    }
    if (prefix === undefined) {
      const after = fstatSync(descriptor, { bigint: true });
      if (after.size !== stat.size || after.mtimeNs !== stat.mtimeNs || after.ctimeNs !== stat.ctimeNs || after.nlink !== 1n) {
        throw new Error("canonical event evidence changed during read");
      }
    }
  } finally {
    signal?.removeEventListener("abort", onAbort);
    lines.close();
    await new Promise((resolve, reject) => input.close((error) => error ? reject(error) : resolve()));
  }
}

export async function reduceCanonicalUnitIntervals(file, options = {}) {
  const digest = createHash("sha256");
  const selected = options.unitIDs === undefined ? null : new Set(options.unitIDs);
  const starts = new Map();
  const terminals = new Map();
  const eligible = new Map();
  const openWaits = new Map();
  const closedWaits = new Map();
  const admitted = new Set();
  const cacheOutcomes = new Map();
  const registrations = new Map();
  const phases = new Map();
  const phaseIDs = new Set();
  const phaseCounts = new Map();
  let runStarted = null;
  let runCompleted = null;
  let eventCount = 0;
  let finalMonotonicMs = 0;
  const waits = new Map();
  const admissions = new Map();
  // Host admissions a worker completed after graph admission; the unit's
  // physical claims start there (TH-HARNESS-REQ-353 pressure, G71).
  const grants = new Map();
  const fixtureAcquired = new Map();
  const cache = { hit: 0, miss: 0, bypass: 0 };
  let cleanupStarted = null;
  let cleanupCompleted = null;
  for await (const event of readCanonicalUnitEvents(file, options)) {
    digest.update(JSON.stringify(event)).update("\n");
    eventCount += 1;
    finalMonotonicMs = event.monotonic_ms;
    if (event.event === "cleanup_started") {
      if (cleanupStarted !== null) throw new Error("duplicate run cleanup start");
      cleanupStarted = event.monotonic_ms;
    }
    if (event.event === "cleanup_completed") {
      if (cleanupStarted === null || cleanupCompleted !== null || event.monotonic_ms < cleanupStarted) throw new Error("invalid run cleanup completion");
      cleanupCompleted = event.monotonic_ms;
    }
    if (event.event === "run_started") {
      if (runStarted !== null) throw new Error(`${file} has duplicate run_started events`);
      runStarted = event;
    }
    if (event.event === "run_completed") {
      if (runCompleted !== null) throw new Error(`${file} has duplicate run_completed events`);
      runCompleted = event;
    }
    if (selected !== null && !selected.has(event.unit_id)) continue;
    if (event.unit_id === "harness:run") continue;
    if (event.event === "queued") {
      if (registrations.has(event.unit_id)) throw new Error("duplicate unit registration");
      registrations.set(event.unit_id, { unit_id: event.unit_id, kind: event.unit_kind,
        row_ids: event.row_ids, needs: event.needs, resource_claims: event.resource_claims,
        service_dependencies: event.service_dependencies });
    }
    if (event.event === "phase_started") {
      const count = (phaseCounts.get(event.unit_id) ?? 0) + 1;
      if (count > maximumPhasesPerUnit || phaseIDs.has(event.interval_id) || !registrations.has(event.unit_id) || terminals.has(event.unit_id)) throw new Error("invalid phase start");
      phaseCounts.set(event.unit_id, count);
      phaseIDs.add(event.interval_id);
      phases.set(event.interval_id, { unit_id: event.unit_id, phase: event.phase, start_ms: event.monotonic_ms, end_ms: null, outcome: null });
    }
    if (event.event === "phase_finished") {
      const phase = phases.get(event.interval_id);
      if (!phase || phase.end_ms !== null || phase.unit_id !== event.unit_id || phase.phase !== event.phase || terminals.has(event.unit_id)) throw new Error("unmatched phase finish");
      phase.end_ms = event.monotonic_ms;
      phase.outcome = event.phase_outcome;
      if (phase.phase === "host_admission" && phase.outcome === "completed" && admissions.has(event.unit_id)) {
        grants.set(event.unit_id, { time: event.monotonic_ms, seq: event.seq });
      }
    }
    if (event.event === "eligible") {
      if (eligible.has(event.unit_id)) {
        throw new Error(`${file} has duplicate eligible event for ${event.unit_id}`);
      }
      eligible.set(event.unit_id, event.monotonic_ms);
    }
    if (event.event === "wait_started") {
      const prior = waits.get(event.unit_id);
      if (!eligible.has(event.unit_id) || openWaits.has(event.unit_id) || admitted.has(event.unit_id) || terminals.has(event.unit_id) ||
        event.monotonic_ms !== (closedWaits.get(event.unit_id) ?? eligible.get(event.unit_id))) {
        throw new Error(`${file} has invalid wait start for ${event.unit_id}`);
      }
      const wait = { start: event.monotonic_ms, end: null, wait_reason: event.wait_reason };
      // Only a change of reason opens a successor segment (TH-HARNESS-REQ-371).
      if (prior && prior.last.wait_reason === wait.wait_reason) throw new Error("unchanged wait segment");
      const summary = prior ?? { start: event.monotonic_ms, end: null, count: 0,
        by_reason: { resources: 0, exclusive_barrier: 0, rank: 0, scheduler_stop: 0 },
        resource_intervals: [], resource_holders: new Set() };
      summary.count += 1;
      summary.last = wait;
      waits.set(event.unit_id, summary);
      openWaits.set(event.unit_id, wait);
    }
    if (event.event === "wait_ended") {
      const opened = openWaits.get(event.unit_id);
      if (!opened) throw new Error(`${file} has unmatched wait end for ${event.unit_id}`);
      if (opened.wait_reason !== event.wait_reason) {
        throw new Error(`${file} has mismatched wait end for ${event.unit_id}`);
      }
      opened.end = event.monotonic_ms;
      checkWaitAttribution(event, opened.end - opened.start, selected === null ? registrations : null);
      opened.blocked_resources = event.blocked_resources;
      opened.blocking_units = event.blocking_units;
      opened.blocking_units_omitted = event.blocking_units_omitted;
      const summary = waits.get(event.unit_id);
      summary.end = opened.end;
      options.onWaitSegment?.({ unit_id: event.unit_id, ...opened });
      summary.by_reason[opened.wait_reason] += opened.end - opened.start;
      if (opened.wait_reason === "resources") {
        for (const holder of opened.blocking_units) summary.resource_holders.add(holder.unit_id);
        if (opened.end > opened.start) {
          const prior = summary.resource_intervals.at(-1);
          if (prior?.end === opened.start) prior.end = opened.end;
          else summary.resource_intervals.push({ start: opened.start, end: opened.end });
        }
      }
      openWaits.delete(event.unit_id);
      closedWaits.set(event.unit_id, event.monotonic_ms);
    }
    if (event.event === "admitted") {
      if (!eligible.has(event.unit_id) || openWaits.has(event.unit_id)) {
        throw new Error(`${file} admits ${event.unit_id} without a closed wait`);
      }
      if (closedWaits.get(event.unit_id) !== event.monotonic_ms) {
        throw new Error(`${file} admits ${event.unit_id} after its wait boundary`);
      }
      if (admitted.has(event.unit_id)) throw new Error("duplicate unit admission");
      admitted.add(event.unit_id);
      admissions.set(event.unit_id, { time: event.monotonic_ms, seq: event.seq });
    }
    if (["cache_hit", "cache_miss", "cache_bypass"].includes(event.event)) {
      if (cacheOutcomes.has(event.unit_id) || starts.has(event.unit_id) || terminals.has(event.unit_id)) {
        throw new Error(`${file} has duplicate or late cache outcome for ${event.unit_id}`);
      }
      const outcome = event.event.slice("cache_".length);
      cacheOutcomes.set(event.unit_id, outcome);
      cache[outcome] += 1;
    }
    if (event.event === "fixture_acquired") fixtureAcquired.set(event.unit_id, event.monotonic_ms);
    if (event.event === "started") {
      if (cacheOutcomes.get(event.unit_id) === "hit") {
        throw new Error(`${file} starts cached unit ${event.unit_id}`);
      }
      if (!admitted.has(event.unit_id)) {
        throw new Error(`${file} starts ${event.unit_id} before admission`);
      }
      if (starts.has(event.unit_id)) throw new Error(`${file} has duplicate start event for ${event.unit_id}`);
      starts.set(event.unit_id, event.monotonic_ms);
    }
    if (terminalEventNames.has(event.event)) {
      if (!eligible.has(event.unit_id) || openWaits.has(event.unit_id)) {
        throw new Error(`${file} terminates ${event.unit_id} without a closed wait`);
      }
      if (
        !new Set(["skipped", "cancelled"]).has(event.event) &&
        !starts.has(event.unit_id) &&
        cacheOutcomes.get(event.unit_id) !== "hit"
      ) {
        throw new Error(`${file} terminal event for ${event.unit_id} occurs before start`);
      }
      if (
        !starts.has(event.unit_id) &&
        closedWaits.get(event.unit_id) !== event.monotonic_ms
      ) {
        throw new Error(`${file} terminates ${event.unit_id} after its wait boundary`);
      }
      if (terminals.has(event.unit_id)) {
        throw new Error(`${file} has duplicate terminal event for ${event.unit_id}`);
      }
      terminals.set(event.unit_id, {
        ...Object.fromEntries([
          "unit_id", "event", "status", "seq", "monotonic_ms", "failure_class", "failure_reason",
        ].filter((key) => Object.hasOwn(event, key)).map((key) => [key, event[key]])),
        cache_status: cacheOutcomes.get(event.unit_id) ?? null,
      });
    }
  }
  if (openWaits.size > 0) {
    throw new Error(`${file} has unmatched wait start for ${[...openWaits.keys()].sort().join(", ")}`);
  }
  const intervals = new Map();
  for (const [id, terminal] of terminals) {
    const start = starts.get(id) ?? terminal.monotonic_ms;
    intervals.set(id, { start, end: terminal.monotonic_ms, queue_ms: start - waits.get(id).start });
  }
  return {
    eventDigest: `sha256:${digest.digest("hex")}`,
    intervals, waits, admissions, grants, fixtureAcquired, cache, cleanupStarted, cleanupCompleted,
    eventCount,
    finalMonotonicMs,
    runStarted,
    runCompleted,
    starts,
    terminals,
    registrations,
    phases,
  };
}

// Absence is justified only by canonical dispatch and terminal facts. A missing
// file, nonzero process exit or generic failed unit is not proof of non-launch.
export function notLaunchedUnitIDs({ phases, terminals, starts }) {
  const dispatched = new Set([...phases.values()].filter(phase => phase.phase === "runner").map(phase => phase.unit_id));
  const prelaunchFailures = new Set([...phases.values()].filter(phase => ["host_admission", "fixture_acquire"].includes(phase.phase) && ["failed", "cancelled"].includes(phase.outcome)).map(phase => phase.unit_id));
  return new Set([...terminals].filter(([id, event]) => !dispatched.has(id) && event.status !== "passed" &&
    (prelaunchFailures.has(id) || !starts.has(id) && ["skipped", "cancelled"].includes(event.status))).map(([id]) => id));
}
