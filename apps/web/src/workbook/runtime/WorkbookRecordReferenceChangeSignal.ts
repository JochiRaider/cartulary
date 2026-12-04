import type { WorkbookRecordReferenceChanges } from "../ports/WorkbookRecordReferencePort";

/**
 * Stale marks for the Referenced by region (Core 03 REQ-03-325). Only a
 * listing on screen watches its subject, so the signal holds no record ids
 * beyond the live watches and never causes a read.
 */
export class WorkbookRecordReferenceChangeSignal
  implements WorkbookRecordReferenceChanges
{
  private readonly watchers = new Map<string, Set<() => void>>();

  watch(recordId: string, listener: () => void): () => void {
    const listeners = this.watchers.get(recordId) ?? new Set<() => void>();
    listeners.add(listener);
    this.watchers.set(recordId, listeners);
    return () => {
      listeners.delete(listener);
      if (listeners.size === 0 && this.watchers.get(recordId) === listeners)
        this.watchers.delete(recordId);
    };
  }

  /** A `record_changed` for the record. */
  mark(recordId: string): void {
    for (const listener of [...(this.watchers.get(recordId) ?? [])]) listener();
  }

  /** An accepted create whose receipt names a source or anchor record. */
  markReceipt(receipt: { readonly data: object }): void {
    const data = receipt.data;
    for (const counterpart of [
      "source_record_id" in data ? data.source_record_id : null,
      "anchor_record_id" in data ? data.anchor_record_id : null,
    ])
      if (typeof counterpart === "string") this.mark(counterpart);
  }
}
