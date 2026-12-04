import type { WorkbookPortResult } from "./WorkbookPortResult";

/** One listed link of the record-reference read (Core 01 REQ-01-712). */
export type WorkbookRecordReference = Readonly<{
  itemRef: string;
  direction: "incoming" | "outgoing";
  /** The citing field, on the counterpart for an incoming link. */
  fieldKey: string | null;
  recordId: string;
  displayText: string;
  /** Absent when the counterpart has no canonical base surface. */
  viewSchemaId: string | null;
}>;

export type WorkbookRecordReferencePage = Readonly<{
  items: readonly WorkbookRecordReference[];
  nextCursor: string | null;
}>;

/** Reads one page of both directions; it never follows a cursor itself. */
export interface WorkbookRecordReferencePort {
  readonly policy: Readonly<{
    /** Items requested per page (Core 03 REQ-03-325). */
    pageSize: number;
    /** Items retained for one subject. */
    retainedLimit: number;
    /** Selection stability before an expanded region reads a new subject. */
    settledSelectionMs: number;
  }>;
  page(
    recordId: string,
    cursor: string | null,
    signal: AbortSignal,
  ): Promise<WorkbookPortResult<WorkbookRecordReferencePage>>;
}

/**
 * Marks the listing of one record stale: a `record_changed` for it, or an
 * accepted create whose receipt names it as source or anchor. Nothing is
 * read when a mark arrives.
 */
export interface WorkbookRecordReferenceChanges {
  watch(recordId: string, listener: () => void): () => void;
}
