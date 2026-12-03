import { useCallback, useRef } from "react";
import type { WorkbookInspectorDraftStore } from "../../inspector/WorkbookInspectorDraftStore";
import type { WorkbookQueryRow } from "../../query/WorkbookQueryRow";
import type { WorkbookExplicitPatchOwner } from "../../runtime/WorkbookExplicitPatchOwner";
import {
  type ObservationSource,
  observationSourceFields,
  sameObservationSource,
} from "./observationModel";
import type { ObservationSourcePort } from "./observationOperation";

/**
 * The committed text of one ordinary workbook record as an observation source
 * (Core 03 REQ-03-320). A source is ready only while the record holds no
 * unfinished ordinary edit and no newer accepted version is known, so a span
 * always addresses the text the server holds.
 */
export function useRecordObservationSource(options: {
  readonly viewSchemaId: string;
  readonly incidentId: string | null;
  readonly row: WorkbookQueryRow | null;
  readonly available: boolean;
  readonly drafts: WorkbookInspectorDraftStore;
  readonly patches: WorkbookExplicitPatchOwner;
  readonly mutationPending: boolean;
}): ObservationSourcePort {
  const { drafts, patches } = options;
  const subscribe = useCallback(
    (listener: () => void) => {
      const draft = drafts.subscribe(listener);
      const patch = patches.subscribe(listener);
      return () => {
        draft();
        patch();
      };
    },
    [drafts, patches],
  );
  const current = useRef(options);
  current.current = options;
  const recordId = options.row?.record_id;
  const live = () => {
    const { available, row, incidentId } = current.current;
    return available && incidentId && row && row.record_id === recordId
      ? { row, incidentId }
      : null;
  };
  const source = (fieldKey: string): ObservationSource | null => {
    const subject = live();
    const text = subject?.row.cells[fieldKey]?.value;
    if (
      !subject ||
      typeof text !== "string" ||
      !observationSourceFields(current.current.viewSchemaId, subject.row).some(
        (field) => field.fieldKey === fieldKey,
      )
    )
      return null;
    return {
      incidentId: subject.incidentId,
      viewSchemaId: current.current.viewSchemaId,
      recordId: subject.row.record_id,
      rowVersion: subject.row.row_version,
      fieldKey,
      text,
    };
  };
  const ready = () => {
    const subject = live();
    if (!subject) return false;
    const id = subject.row.record_id;
    return (
      !current.current.mutationPending &&
      !current.current.drafts.hasRecords([id]) &&
      !current.current.patches.blocksRecord(id) &&
      (current.current.patches.latestVersion(id) ?? 0) <=
        subject.row.row_version
    );
  };
  return {
    subscribe,
    fields:
      options.available && options.row
        ? observationSourceFields(options.viewSchemaId, options.row)
        : [],
    source,
    ready,
    async prepare(expected, signal) {
      return (
        !signal.aborted &&
        ready() &&
        sameObservationSource(source(expected.fieldKey), expected)
      );
    },
  };
}
