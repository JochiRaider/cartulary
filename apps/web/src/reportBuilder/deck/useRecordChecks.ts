// The open deck's change check (Report Composition REQ-RC-106): once the
// deck first shows, every record its entries name is read, one request per
// kind for each 100 records, and the digest of each named field's text now is
// kept. The changed blocks follow the deck as it is edited: `Keep mine`,
// `Update` and their Undo show or clear an offer at once, with no new read.

import type { DeckDocument } from "@cartulary/slide-kit";
import { useEffect, useMemo, useRef, useState } from "react";

import {
  type IncidentRecordCatalog,
  offeredRecordKinds,
} from "../../services/incidentRecordCatalog";
import { sha256Hex } from "../model/sha256";
import {
  type CurrentRecord,
  checkedEntries,
  type DeckChanges,
  deckChanges,
  noDeckChanges,
  recordReads,
  sourceFields,
} from "./recordChecks";

interface Check {
  readonly temporary: boolean;
  readonly checked: ReadonlySet<string>;
  readonly current: ReadonlyMap<string, CurrentRecord>;
}

/** Reads the records the deck copied from, as it first shows. */
async function check(
  records: IncidentRecordCatalog,
  incidentId: string,
  document: DeckDocument,
  signal: AbortSignal,
): Promise<Check> {
  const reads = recordReads(document, offeredRecordKinds());
  const fields = sourceFields(document);
  const pages = await Promise.all(
    reads.map((read) =>
      records.read(incidentId, read.kind, read.recordIds, signal),
    ),
  );
  const current = new Map<string, CurrentRecord>();
  for (const [index, read] of reads.entries()) {
    const page = pages[index];
    // A read that failed or was refused says nothing about its records.
    if (page?.kind !== "page") continue;
    const found = new Map(page.items.map((item) => [item.recordId, item]));
    for (const recordId of read.recordIds) {
      const record = found.get(recordId);
      if (record === undefined) {
        current.set(recordId, { state: "gone", kind: read.kind });
        continue;
      }
      const digests = new Map<string, string>();
      for (const field of fields.get(recordId) ?? [])
        digests.set(field, await sha256Hex(record.fields[field] ?? ""));
      current.set(recordId, { state: "present", record, digests });
    }
  }
  return {
    temporary: pages.some((p) => p.kind === "temporary"),
    checked: checkedEntries(document),
    current,
  };
}

/**
 * The deck's changed blocks, once its opening check has read the incident,
 * the records as read, for the analyst's choice, and whether the check has
 * read them.
 */
export function useRecordChecks(
  records: IncidentRecordCatalog,
  incidentId: string,
  document: DeckDocument | null,
): {
  readonly changes: DeckChanges;
  readonly current: ReadonlyMap<string, CurrentRecord>;
  readonly checked: boolean;
  readonly retryRecords: (() => void) | undefined;
} {
  const [attempt, retry] = useState(0);
  const opened = useRef<DeckDocument | null>(null);
  if (opened.current === null && document !== null) opened.current = document;
  const shown = document !== null;
  const [result, setResult] = useState<Check | null>(null);
  // biome-ignore lint/correctness/useExhaustiveDependencies: Retry repeats the same opening check.
  useEffect(() => {
    const first = opened.current;
    if (!shown || first === null) return;
    const controller = new AbortController();
    check(records, incidentId, first, controller.signal).then(
      (done) => {
        if (!controller.signal.aborted) setResult(done);
      },
      () => undefined,
    );
    return () => controller.abort();
  }, [records, incidentId, shown, attempt]);
  const changes = useMemo(
    () =>
      result === null || document === null
        ? noDeckChanges
        : deckChanges(document, result.current, result.checked),
    [document, result],
  );
  return {
    changes,
    current: result?.current ?? noRecords,
    checked: result !== null,
    retryRecords: result?.temporary ? () => retry((x) => x + 1) : undefined,
  };
}

const noRecords: ReadonlyMap<string, CurrentRecord> = new Map();
