import { execFileSync } from "node:child_process";
import { readFileSync, writeFileSync } from "node:fs";
import path from "node:path";
import validateHarnessCacheProbes from "../contract/generated/schema-validators/validateCartularyHarnessCacheProbes.cjs";
import { assertSchema } from "../contract/schema-validation.mjs";


// The everyday probes (TH-HARNESS-REQ-879). The everyday metric is what a
// check, or a ci, costs after one localized change, measured the same way
// each time: a warm-up run of the command, then one run per probe registered
// for it. A probe with a file gets one comment line appended for its run and
// its exact bytes back afterwards, whatever happens to the run.
//
// Nothing here keeps state between invocations. A probe file must be
// unmodified in Git before it is edited, so Git always holds its original;
// and the edit is one recognisable line at the end of the file, so a probe
// that was killed outright is found and undone by the next invocation.
//
// The line names the run it was made for. An edit of the same bytes every
// time would find the records its first run left and measure a replay; a
// line of its own makes each probe a change again.

export const probeRegistryPath = "tools/harness_cache_probes.json";
export const probeMarker = "// cartulary cache-probe: this comment changes no behaviour; make cache-probe removes it.";
export const warmUp = "warm";
/** The public commands a probe can be measured for; the first is the default. */
export const probeCommands = Object.freeze(["check", "ci"]);

/** The line a probe appends for the run `run`; without one, the marker alone. */
export const probeLine = (run = "") => (run ? `${probeMarker} ${run.replace(/[^A-Za-z0-9._-]/gu, "-")}` : probeMarker);
const edit = (run) => `\n${probeLine(run)}\n`;
// A probe's edit at the end of a file, whichever run made it.
const trailingEdit = new RegExp(`\\n${probeMarker.replace(/[.*+?^${}()|[\]\\]/gu, "\\$&")}(?: [A-Za-z0-9._-]+)?\\n$`, "u");

/** `text` without a probe's line at its end, if it ends with one. */
export function withoutProbeLine(text) {
  return text.replace(trailingEdit, "");
}

/** A usage error: the caller's selection or the tree's state, not a defect. */
export class ProbeUsageError extends Error {}

/** Git's view of files: `status(root, file)` is empty when the file is unmodified and tracked. */
export const gitView = Object.freeze({
  status(root, file) {
    return execFileSync("git", ["status", "--porcelain=v1", "--", file], { cwd: root, encoding: "utf8" }).trim();
  },
  tracked(root, file) {
    return execFileSync("git", ["ls-files", "--", file], { cwd: root, encoding: "utf8" }).trim() === file;
  },
});

/**
 * The registered probes, in order. Each probe file is a tracked Go,
 * TypeScript or JavaScript file of the checkout, whose line comment the probe
 * marker is, that ends with a newline; no two probes share an ID.
 */
export function loadProbes(root, { git = gitView } = {}) {
  const registry = JSON.parse(readFileSync(path.join(root, probeRegistryPath), "utf8"));
  assertSchema(validateHarnessCacheProbes, registry);
  const ids = new Set();
  for (const probe of registry.probes) {
    if (probe.probe_id === warmUp || probe.probe_id === "all" || ids.has(probe.probe_id)) throw new Error(`${probeRegistryPath}: probe ${probe.probe_id} is reserved or repeated`);
    ids.add(probe.probe_id);
    if (probe.path === undefined) continue;
    if (path.normalize(probe.path) !== probe.path || probe.path.startsWith("../") || path.isAbsolute(probe.path)) throw new Error(`${probeRegistryPath}: ${probe.path} is not a path inside the checkout`);
    if (!git.tracked(root, probe.path)) throw new Error(`${probeRegistryPath}: ${probe.path} is not a tracked file`);
  }
  return registry;
}

/**
 * The probes a selector names for one command: every probe registered for it
 * for "all", else the one with that ID, which must be registered for it.
 */
export function selectProbes(registry, selector, command) {
  const registered = registry.probes.filter((entry) => entry.commands.includes(command));
  if (selector === "all") return registered;
  const probe = registered.find((entry) => entry.probe_id === selector);
  if (!probe) throw new ProbeUsageError(`for ${command}, PROBE must be all or one of ${registered.map((entry) => entry.probe_id).join(", ")}`);
  return [probe];
}

/**
 * Undo a probe that never restored its file: the file ends with the marker
 * line, and without it the file is what Git holds. Returns the paths it
 * restored. A probe file that is modified in any other way is left alone;
 * `applyProbe` refuses it.
 */
export function recoverProbes(root, registry, { git = gitView } = {}) {
  const restored = [];
  for (const probe of registry.probes) {
    if (probe.path === undefined) continue;
    const file = path.join(root, probe.path);
    const bytes = readFileSync(file);
    const found = trailingEdit.exec(bytes.toString("latin1"));
    if (!found) continue;
    writeFileSync(file, bytes.subarray(0, bytes.length - found[0].length));
    if (git.status(root, probe.path) !== "") {
      // The marker was not the only difference: put the file back as found.
      writeFileSync(file, bytes);
      throw new ProbeUsageError(`${probe.path} holds a probe's marker and other changes; restore it before probing`);
    }
    restored.push(probe.path);
  }
  return restored;
}

/**
 * Append the probe's line for `run` to a probe file and return the function
 * that puts the file's exact bytes back. The file must be unmodified in Git
 * and end with a newline, so the edited file is formatted and its original
 * is never only in this process's memory.
 */
export function applyProbe(root, probe, { git = gitView, run = "" } = {}) {
  const file = path.join(root, probe.path);
  const original = probeFile(root, probe, git);
  writeFileSync(file, Buffer.concat([original, Buffer.from(edit(run), "latin1")]));
  let restored = false;
  return () => {
    if (restored) return;
    writeFileSync(file, original);
    restored = true;
    if (git.status(root, probe.path) !== "") throw new Error(`${probe.path} was not restored to what Git holds`);
  };
}

// probeFile is a probe file's bytes, which must be what Git holds and end
// with a newline.
function probeFile(root, probe, git) {
  if (git.status(root, probe.path) !== "") throw new ProbeUsageError(`${probe.path} is modified; a probe edits only a file Git holds unchanged`);
  const original = readFileSync(path.join(root, probe.path));
  if (original.length === 0 || original[original.length - 1] !== 0x0a) throw new ProbeUsageError(`${probe.path} does not end with a newline`);
  return original;
}

/**
 * Run the warm-up and then each probe, one run of the command at a time.
 * `runCheck(stage)` runs the command once and resolves to `{ status, ... }`;
 * a probe's file is edited only while its own run goes and is restored when
 * that run ends, fails or throws. A failed or interrupted run stops the
 * sequence.
 */
/**
 * The consistency of an unchanged tree (TH-HARNESS-REQ-879): the `unchanged`
 * probe ran the command twice on one tree, so every unit both runs executed
 * did the same work in the same time, within the band. `compare(run,
 * reference)` resolves to an execution comparison and `violations(report)`
 * to its units that break consistency. Returns null when the sequence held no
 * `unchanged` probe, and otherwise how many units were compared and the
 * report when some broke it.
 */
export async function unchangedConsistency({ outcomes, compare, violations }) {
  const reference = outcomes.find((outcome) => outcome.probe_id === warmUp), run = outcomes.find((outcome) => outcome.probe_id === "unchanged");
  if (!reference || !run) return null;
  const report = await compare(run.runRoot, reference.runRoot);
  const broken = violations(report);
  return { compared: report.units_compared, broken: broken.length, report: broken.length ? { ...report, changed: broken, changed_omitted: 0 } : null };
}

export async function runProbes({ root, probes, runCheck, report = () => {}, git = gitView, run = "" }) {
  // Every selected file is checked before the first run: a modified probe
  // file refuses the command, not the probe that reaches it an hour later.
  for (const probe of probes) if (probe.path !== undefined) probeFile(root, probe, git);
  const outcomes = [];
  for (const probe of [{ probe_id: warmUp }, ...probes]) {
    const restore = probe.path === undefined ? () => {} : applyProbe(root, probe, { git, run: run && `${run}.${probe.probe_id}` });
    let outcome;
    try {
      outcome = await runCheck(probe.probe_id);
    } finally {
      restore();
    }
    outcomes.push({ probe_id: probe.probe_id, ...outcome });
    report({ probe, outcome });
    if (outcome.status !== 0) return { status: outcome.status, failed: probe.probe_id, outcomes };
  }
  return { status: 0, failed: null, outcomes };
}
