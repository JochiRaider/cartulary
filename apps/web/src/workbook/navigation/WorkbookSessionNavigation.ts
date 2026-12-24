import { cartularyDesignPresentation } from "@cartulary/ui-contracts";
import { sheetRefKey } from "../../shared/sheetRef";
import {
  type WorkbookNavigationIntent,
  type WorkbookReturnOrigin,
  type WorkbookSessionPin,
  workbookNavigationIntentsEqual,
  workbookReturnOriginsEqual,
} from "./WorkbookNavigationIntent";

export type {
  WorkbookReturnOrigin,
  WorkbookSessionPin,
} from "./WorkbookNavigationIntent";

const limits = cartularyDesignPresentation.workbookWorkbench;
export function workbookPinIdentity(pin: WorkbookSessionPin) {
  return JSON.stringify([
    pin.incidentId,
    sheetRefKey(pin.sheetRef),
    pin.recordId ?? null,
  ]);
}
/**
 * `shown` when `next` holds the same items in the same order, so a list that
 * did not change keeps its identity.
 */
function unchangedList<T>(shown: readonly T[], next: readonly T[]) {
  return shown.length === next.length &&
    shown.every((item, index) => item === next[index])
    ? shown
    : next;
}
type WorkbookNavigationOutcome =
  | "idle"
  | "pending"
  | "admitted"
  | "succeeded"
  | "failed"
  | "cancelled";
type Snapshot = {
  readonly attemptId: number;
  readonly outcome: WorkbookNavigationOutcome;
  readonly pins: readonly WorkbookSessionPin[];
  readonly trail: readonly WorkbookReturnOrigin[];
  readonly message: string | null;
  readonly readable: boolean;
  readonly pending: boolean;
};

/** Session navigation metadata only. Reads and writes stay with their owners. */
export class WorkbookSessionNavigation {
  private pins: readonly WorkbookSessionPin[] = [];
  private trail: readonly WorkbookReturnOrigin[] = [];
  // Display labels of pivot subjects, so a related-record filter can name its
  // subject. Memory-local, bounded, and never an access grant.
  private subjects = new Map<string, string>();
  private listeners = new Set<() => void>();
  // Admission settles the trail; its presentation may still be mounting/focusing.
  private intent: AbortController | null = null;
  private pending: {
    intent: WorkbookNavigationIntent;
    promise: Promise<boolean>;
  } | null = null;
  private attemptId = 0;
  private outcome: WorkbookNavigationOutcome = "idle";
  private readable = false;
  // What subscribers last saw. Only publish() replaces it.
  private snapshot: Snapshot = {
    attemptId: 0,
    outcome: "idle",
    pins: [],
    trail: [],
    message: null,
    readable: false,
    pending: false,
  };
  constructor(readonly incidentId: string) {}
  getSnapshot = () => this.snapshot;
  subscribe = (listener: () => void) => {
    this.listeners.add(listener);
    return () => {
      this.listeners.delete(listener);
    };
  };
  /**
   * Shows subscribers the session as it now is, with `message`. A snapshot
   * equal to the one they hold is not published: a call that changes nothing
   * is silent, and every snapshot a subscriber receives is a change.
   */
  private publish(message: string | null = this.snapshot.message) {
    const shown = this.snapshot;
    const next: Snapshot = {
      attemptId: this.attemptId,
      outcome: this.outcome,
      pins: unchangedList(shown.pins, this.readable ? this.pins : []),
      trail: unchangedList(shown.trail, this.readable ? this.trail : []),
      message: this.readable ? message : null,
      readable: this.readable,
      pending: this.outcome === "pending" || this.outcome === "admitted",
    };
    if (
      (Object.keys(next) as (keyof Snapshot)[]).every(
        (field) => next[field] === shown[field],
      )
    )
      return;
    this.snapshot = next;
    for (const listener of this.listeners) listener();
  }
  setReadable(readable: boolean) {
    if (this.readable === readable) return;
    if (!readable) this.cancel();
    this.readable = readable;
    this.publish(null);
  }
  pin(pin: WorkbookSessionPin) {
    if (
      !this.readable ||
      pin.incidentId !== this.incidentId ||
      (pin.recordId && pin.sheetRef.kind !== "view_schema")
    )
      return;
    if (
      this.pins.some(
        (item) => workbookPinIdentity(item) === workbookPinIdentity(pin),
      )
    ) {
      this.publish("Already in working set");
      return;
    }
    if (this.pins.length >= limits.pin_limit) {
      this.publish("Working set is full; remove a pin first.");
      return;
    }
    this.pins = [...this.pins, structuredClone(pin)];
    this.publish("Added to working set");
  }
  remove(pin: WorkbookSessionPin) {
    this.pins = this.pins.filter(
      (item) => workbookPinIdentity(item) !== workbookPinIdentity(pin),
    );
    this.publish(null);
  }
  concealPin(pin: WorkbookSessionPin) {
    this.pins = this.pins.map((item) =>
      workbookPinIdentity(item) === workbookPinIdentity(pin)
        ? { ...item, label: "Unavailable item", unavailable: true }
        : item,
    );
    this.publish("This item is unavailable.");
  }
  completePresentation(
    attemptId: number,
    outcome: "succeeded" | "failed" | "cancelled" = "succeeded",
  ) {
    if (
      this.attemptId !== attemptId ||
      this.outcome !== "admitted" ||
      !this.readable
    )
      return;
    this.outcome = outcome;
    this.pending = null;
    this.publish();
  }
  cancel() {
    if (this.outcome === "pending" || this.outcome === "admitted")
      this.outcome = "cancelled";
    this.intent?.abort();
    this.intent = null;
    this.pending = null;
    this.publish(null);
  }
  clear() {
    this.cancel();
    this.pins = [];
    this.trail = [];
    this.subjects.clear();
    this.publish(null);
  }
  /** Remembers the label a pivot's subject was shown with when it began. */
  nameSubject(recordId: string, label: string) {
    if (!this.readable || !label.trim()) return;
    this.subjects.delete(recordId);
    this.subjects.set(recordId, label);
    for (const oldest of this.subjects.keys()) {
      if (this.subjects.size <= limits.return_limit) break;
      this.subjects.delete(oldest);
    }
  }
  subjectLabel = (recordId: string): string | null =>
    this.readable ? (this.subjects.get(recordId) ?? null) : null;
  /**
   * Records where a hand-off began when its destination leaves the surface in
   * place (Core 03 REQ-03-321). Repeating the hand-off from the same origin
   * adds no second entry.
   */
  pushOrigin(origin: WorkbookReturnOrigin) {
    if (!this.readable || origin.incidentId !== this.incidentId) return;
    const last = this.trail.at(-1);
    if (last && workbookReturnOriginsEqual(last, origin)) return;
    this.trail = [...this.trail, structuredClone(origin)].slice(
      -limits.return_limit,
    );
    this.publish(null);
  }
  /** prepare/commit is one owner-admitted navigation, never an optimistic pivot. */
  navigate(
    intent: WorkbookNavigationIntent,
    origin: WorkbookReturnOrigin,
    commit: (signal: AbortSignal) => Promise<"changed" | "same" | "failed">,
    returning = false,
  ): Promise<boolean> {
    if (!this.readable || origin.incidentId !== this.incidentId)
      return Promise.resolve(false);
    if (
      this.pending &&
      workbookNavigationIntentsEqual(this.pending.intent, intent)
    )
      return this.pending.promise;
    this.cancel();
    const captured = structuredClone(origin);
    const controller = new AbortController();
    this.intent = controller;
    const request = {
      intent: structuredClone(intent),
      promise: Promise.resolve(false),
    };
    this.pending = request;
    this.attemptId += 1;
    this.outcome = "pending";
    request.promise = Promise.resolve()
      .then(() => commit(controller.signal))
      .then((result) => {
        if (
          this.pending !== request ||
          controller.signal.aborted ||
          !this.readable
        )
          return false;
        if (result === "failed") {
          this.outcome = "failed";
          return false;
        }
        this.outcome = "admitted";
        if (returning) this.trail = this.trail.slice(0, -1);
        else if (result === "changed")
          this.trail = [...this.trail, captured].slice(-limits.return_limit);
        return true;
      })
      .catch(() => {
        if (this.pending === request) this.outcome = "failed";
        return false;
      })
      .finally(() => {
        if (this.pending === request) {
          if (this.outcome !== "admitted") this.pending = null;
          this.publish(null);
        }
      });
    this.publish(null);
    return request.promise;
  }
}
