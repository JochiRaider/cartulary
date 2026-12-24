import type { WorkbookWriteSettlement } from "../../mutations/workbookWriteSettlement";
import type { WorkbookPendingQueueRuntime } from "../../runtime/workbookPendingReplayRuntime";
import type {
  TimelineMutableRef,
  TimelineReplayContext,
} from "./timelineControllerPorts";
import type { FocusFieldKey } from "./timelineFieldRegistry";

export type TimelineFreshDraftDeparture = {
  /** The field that keeps focus in the next creation row. */
  readonly field: FocusFieldKey;
  /**
   * The departure's own continuity request. The create is usually admitted
   * while the row is typed, under a request the departing key interrupts.
   */
  readonly viewportContinuityToken: number;
};

export type TimelinePendingSavesRefs = {
  readonly scalarCommits: Map<
    string,
    {
      readonly revisions: string;
      /** Absent while the write waits in the queue. */
      outcome?: WorkbookWriteSettlement;
    }
  >;
  readonly collectionCommits: Map<
    string,
    {
      readonly revision: number;
      readonly value: string;
      outcome?: WorkbookWriteSettlement;
    }
  >;
  /**
   * Creation rows whose latest authoring was a departure to the next new
   * row. That row exists only once the create is accepted, so the accepted
   * create reads this; any newer authoring on the row removes its entry.
   */
  readonly freshDraftDepartures: Map<string, TimelineFreshDraftDeparture>;
  readonly pendingQueueRef: TimelineMutableRef<WorkbookPendingQueueRuntime>;
  readonly pendingReplayOrderRef: TimelineMutableRef<number>;
  readonly replayContextByUnitId: Map<string, TimelineReplayContext>;
  readonly pendingSignaturesRef: TimelineMutableRef<Map<string, string>>;
  readonly saveQueueRef: TimelineMutableRef<Promise<void>>;
};

const refsByMutationRuntime = new WeakMap<object, TimelinePendingSavesRefs>();

/** Keeps Timeline-owned queue context for the lifetime of the shell runtime. */
export function timelinePendingSavesRefsFor(
  mutationRuntime: object,
  pendingQueue: WorkbookPendingQueueRuntime,
): TimelinePendingSavesRefs {
  const existing = refsByMutationRuntime.get(mutationRuntime);
  if (existing !== undefined) {
    existing.pendingQueueRef.current = pendingQueue;
    return existing;
  }
  const refs: TimelinePendingSavesRefs = {
    scalarCommits: new Map(),
    collectionCommits: new Map(),
    freshDraftDepartures: new Map(),
    pendingQueueRef: { current: pendingQueue },
    pendingReplayOrderRef: { current: 1 },
    replayContextByUnitId: new Map(),
    pendingSignaturesRef: { current: new Map() },
    saveQueueRef: { current: Promise.resolve() },
  };
  refsByMutationRuntime.set(mutationRuntime, refs);
  return refs;
}
