import { listLocalDirectory, readAppendedLocalFile } from "../runtime/secure-local-files.mjs";
import path from "node:path";
import { parseStrictJSON } from "../contract/strict-json.mjs";
import validateTestServicesJournalEvent from "../contract/generated/schema-validators/validateCartularyTestServicesJournalEvent.cjs";

// v3 places each journal under its target: journals/<target>/<producer>.ndjson (G79).
const journalEventSchemaID = validateTestServicesJournalEvent.schemaID;
const targetName = /^[A-Za-z0-9][A-Za-z0-9_.-]{0,254}$/u;

function producerFromFilename(filename) {
  if (!filename.endsWith(".ndjson")) return "";
  return filename.slice(0, -".ndjson".length);
}

function readProducerJournal(file, producerId) {
  // Producers keep appending while other units read the run's journals; a
  // read covers the records present when it opened and drops a trailing
  // incomplete one (G74).
  const raw = readAppendedLocalFile(file, { maximum: 64 * 1024 * 1024 }).toString("utf8");
  const complete = raw.endsWith("\n");
  const lines = raw.split(/\n/u);
  if (!complete) lines.pop();
  const events = [];
  for (const line of lines) {
    if (!line.trim()) continue;
    let event;
    try {
      event = parseStrictJSON(line);
    } catch (error) {
      throw new Error(`malformed completed service journal record in ${file}: ${error}`);
    }
    const expectedSequence = events.length + 1;
    if (
      event.schema_id !== journalEventSchemaID ||
      event.producer_id !== producerId ||
      event.seq !== expectedSequence ||
      !event.type ||
      !event.timestamp ||
      !Number.isInteger(event.pid) ||
      event.pid < 1
    ) {
      throw new Error(
        `service journal identity/sequence mismatch in ${file}: expected ${producerId}/${expectedSequence}`,
      );
    }
    events.push(event);
  }
  return events;
}

function readTargetJournals(suiteRoot, targetRoot, records) {
  for (const journalEntry of listLocalDirectory(targetRoot, { optional: true })
    .filter((entry) => entry.isFile() || entry.isSymbolicLink())
    .sort((left, right) => left.name.localeCompare(right.name))) {
    const producerId = producerFromFilename(journalEntry.name);
    if (!producerId) continue;
    const journalPath = path.join(targetRoot, journalEntry.name);
    for (const event of readProducerJournal(journalPath, producerId)) {
      records.push({ event, suiteRoot, journalPath });
    }
  }
}

/**
 * The service journal records of a run, oldest first. With a target, only
 * that target's journals are read, so a target summary does not depend on a
 * journal another target writes; a target that used no service reads nothing.
 * Without one, every target's journals are read, and a journal outside a
 * target directory is rejected.
 */
export function loadServiceJournalEvents({ resultsRoot, runId, target = "" }) {
  if (target && !targetName.test(target)) throw new Error("service journal target is not a target name");
  const servicesRoot = path.join(resultsRoot, runId, "_shared", "test-services");
  const records = [];
  for (const suiteEntry of listLocalDirectory(servicesRoot, { optional: true })
    .filter((entry) => entry.isDirectory())
    .sort((left, right) => left.name.localeCompare(right.name))) {
    const suiteRoot = path.join(servicesRoot, suiteEntry.name);
    const journalsRoot = path.join(suiteRoot, "journals");
    if (target) {
      readTargetJournals(suiteRoot, path.join(journalsRoot, target), records);
      continue;
    }
    for (const targetEntry of listLocalDirectory(journalsRoot, { optional: true })
      .sort((left, right) => left.name.localeCompare(right.name))) {
      if (!targetEntry.isDirectory()) throw new Error(`service journal ${path.join(journalsRoot, targetEntry.name)} is outside a target directory`);
      readTargetJournals(suiteRoot, path.join(journalsRoot, targetEntry.name), records);
    }
  }
  records.sort(
    (left, right) =>
      left.event.timestamp.localeCompare(right.event.timestamp) ||
      left.event.producer_id.localeCompare(right.event.producer_id) ||
      left.event.seq - right.event.seq,
  );
  return records;
}
