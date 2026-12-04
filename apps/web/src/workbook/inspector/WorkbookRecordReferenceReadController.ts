import type { WorkbookOperationFailure } from "../mutations/workbookOperationOutcome";
import type {
  WorkbookRecordReference,
  WorkbookRecordReferenceChanges,
  WorkbookRecordReferencePort,
} from "../ports/WorkbookRecordReferencePort";

/** The listing of one subject; nothing of another subject is ever kept. */
export type WorkbookRecordReferenceListing = Readonly<{
  subjectId: string;
  /** `settling` waits for selection to stay on the subject. */
  phase: "settling" | "loading" | "ready" | "failed";
  items: readonly WorkbookRecordReference[];
  nextCursor: string | null;
  more: "idle" | "loading" | "failed";
  stale: boolean;
  failure: WorkbookOperationFailure | null;
}>;

function listing(
  subjectId: string,
  phase: WorkbookRecordReferenceListing["phase"],
): WorkbookRecordReferenceListing {
  return {
    subjectId,
    phase,
    items: [],
    nextCursor: null,
    more: "idle",
    stale: false,
    failure: null,
  };
}

/**
 * The read discipline of the Referenced by region (Core 03 REQ-03-325). A
 * target exists only while the region is expanded for a live record, so a
 * collapsed region never reads. Gaining a target reads at once; a retarget
 * aborts the earlier read and reads after the selection has settled; losing
 * the target aborts. A response is applied only by the read that is still
 * current for its subject. Nothing retries, pages or refreshes by itself.
 */
export class WorkbookRecordReferenceReadController {
  private snapshot: WorkbookRecordReferenceListing | null = null;
  private readonly listeners = new Set<() => void>();
  private target: string | null = null;
  private read: AbortController | null = null;
  private timer: ReturnType<typeof setTimeout> | null = null;
  private unwatch: (() => void) | null = null;

  constructor(
    private readonly port: WorkbookRecordReferencePort,
    private readonly changes: WorkbookRecordReferenceChanges,
  ) {}

  getSnapshot = (): WorkbookRecordReferenceListing | null => this.snapshot;

  subscribe = (listener: () => void): (() => void) => {
    this.listeners.add(listener);
    return () => this.listeners.delete(listener);
  };

  /** The record to list, or null while collapsed, closed or unavailable. */
  setTarget(subjectId: string | null): void {
    if (subjectId === this.target) return;
    const retarget = this.target !== null && subjectId !== null;
    this.target = subjectId;
    this.cancel();
    if (subjectId === null) {
      this.publish(null);
      return;
    }
    this.unwatch = this.changes.watch(subjectId, () =>
      this.markStale(subjectId),
    );
    if (!retarget) {
      this.load(subjectId, null);
      return;
    }
    this.publish(listing(subjectId, "settling"));
    this.timer = setTimeout(() => {
      this.timer = null;
      this.load(subjectId, null);
    }, this.port.policy.settledSelectionMs);
  }

  showMore(): void {
    const current = this.snapshot;
    if (
      current?.phase !== "ready" ||
      current.nextCursor === null ||
      current.more === "loading"
    )
      return;
    this.load(current.subjectId, current.nextCursor);
  }

  retry(): void {
    const current = this.snapshot;
    if (current?.phase === "failed") this.load(current.subjectId, null);
    else if (current?.more === "failed" && current.nextCursor !== null)
      this.load(current.subjectId, current.nextCursor);
  }

  refresh(): void {
    const current = this.snapshot;
    if (current?.phase === "ready" && current.stale)
      this.load(current.subjectId, null);
  }

  private load(subjectId: string, cursor: string | null): void {
    this.read?.abort();
    const read = new AbortController();
    this.read = read;
    const before = this.snapshot;
    if (cursor === null || before === null)
      this.publish(listing(subjectId, "loading"));
    else this.publish({ ...before, more: "loading", failure: null });
    void this.port.page(subjectId, cursor, read.signal).then((result) => {
      const current = this.snapshot;
      if (
        this.read !== read ||
        read.signal.aborted ||
        this.target !== subjectId ||
        current?.subjectId !== subjectId ||
        result.kind === "aborted"
      )
        return;
      this.read = null;
      if (result.kind === "rejected") {
        this.publish(
          cursor === null
            ? { ...current, phase: "failed", failure: result.failure }
            : { ...current, more: "failed", failure: result.failure },
        );
        return;
      }
      const limit = this.port.policy.retainedLimit;
      const seen = new Set<string>();
      const items: WorkbookRecordReference[] = [];
      for (const item of [
        ...(cursor === null ? [] : current.items),
        ...result.value.items,
      ]) {
        if (items.length >= limit) break;
        if (seen.has(item.itemRef)) continue;
        seen.add(item.itemRef);
        items.push(item);
      }
      this.publish({
        ...current,
        phase: "ready",
        items,
        nextCursor: items.length >= limit ? null : result.value.nextCursor,
        more: "idle",
        failure: null,
      });
    });
  }

  private markStale(subjectId: string): void {
    const current = this.snapshot;
    if (
      current?.subjectId !== subjectId ||
      current.stale ||
      (current.phase !== "loading" && current.phase !== "ready")
    )
      return;
    this.publish({ ...current, stale: true });
  }

  private cancel(): void {
    this.read?.abort();
    this.read = null;
    if (this.timer !== null) clearTimeout(this.timer);
    this.timer = null;
    this.unwatch?.();
    this.unwatch = null;
  }

  private publish(next: WorkbookRecordReferenceListing | null): void {
    this.snapshot = next;
    for (const listener of [...this.listeners]) listener();
  }
}
