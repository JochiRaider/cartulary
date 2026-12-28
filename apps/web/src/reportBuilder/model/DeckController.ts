// One open deck's state for the builder: edits, undo and redo, the save
// scheduler of REQ-RC-141 (tracker §4.6), conflict merging, recovery across
// reloads, and announced changes. React reads it with useSyncExternalStore.
//
// Saving: about two seconds after the last change one PATCH goes out, naming
// the draft_version it started from and a fresh client_txn_id; one request
// is in flight at a time. A save whose answer was lost goes again with the
// same client_txn_id and body. On `composition_draft_version_conflict` the
// deck is read and merged by slide against the base this browser last saw,
// then saving continues from the merged draft. A slide or the title both sides
// changed keeps the server's side in the deck until the analyst picks. A deck
// whose view closed keeps saving until nothing is left to send (openDecks.ts).

import type { DeckDocument } from "@cartulary/slide-kit";
import {
  browserObservationClock,
  type ObservationClock,
  observeAsyncOperation,
} from "../../services/asyncObservation";
import { createClientTransactionId } from "../../services/clientTransactionId";
import type {
  DeckReadResult,
  DeckResource,
  DeckSaveRequest,
  DeckSaveResult,
  ReportCompositionClient,
} from "../../services/reportCompositionClient";
import type { RecoveryStorage } from "../recoveryStorage";
import {
  admitDocument,
  checkDeckTitle,
  type EditRefusal,
  type EditResult,
  type IdSource,
  randomIdSource,
} from "./deckEdits";
import {
  type Draft,
  keepMine,
  keepTheirs,
  mergeDrafts,
  type SlideConflict,
  sameDraft,
  sameJSON,
} from "./deckMerge";
import {
  emptyHistory,
  type History,
  recordChange,
  redo,
  sealHistory,
  undo,
} from "./history";
import {
  readRecovery,
  recoveryKey,
  removeRecovery,
  writeRecovery,
} from "./recovery";
import { type DeckResourceChange, deckChangeAction } from "./remoteChange";
import {
  type DeckAnswer,
  deckAnswer,
  type Observed,
  retryDelay,
  type SaveProblem,
  type SaveState,
  saveDelay,
  saveState,
} from "./savePolicy";

export type DeckControllerOptions = {
  readonly client: Pick<ReportCompositionClient, "read" | "save">;
  readonly accountId: string;
  readonly incidentId: string;
  readonly compositionId: string;
  /** Whether the incident role may edit (editor and above). */
  readonly writable: boolean;
  /** The tab's sessionStorage, or `null` where the browser refuses it. */
  readonly storage: RecoveryStorage | null;
  readonly clock?: ObservationClock;
  readonly ids?: IdSource;
  readonly transactionId?: () => string;
  /**
   * A request was refused for authentication or authorization. The deck is
   * suspended; the host confirms access, then calls `resume` (Core 03
   * REQ-03-100).
   */
  readonly onAccessUncertain?: () => void;
};

export type DeckView = {
  readonly compositionId: string;
  readonly title: string;
  readonly document: DeckDocument;
  /** The server's draft_version this browser last saw. */
  readonly draftVersion: number;
  readonly retired: boolean;
};

export type DeckSnapshot = {
  /** `concealed` hides the deck while access is unconfirmed or lost. */
  readonly status: "loading" | "ready" | "failed" | "missing" | "concealed";
  readonly deck: DeckView | null;
  readonly conflicts: readonly SlideConflict[];
  /**
   * This browser's title while it and the saved deck renamed the deck
   * differently; the deck holds the saved one until the analyst picks.
   */
  readonly titleConflict: string | null;
  readonly saveState: SaveState;
  /** Why saving stopped, while work is unsaved. */
  readonly temporary: "read" | "save" | null;
  readonly problem: SaveProblem | null;
  /** Unsaved work could not be written to the tab's storage. */
  readonly keptOnlyInPage: boolean;
  readonly writable: boolean;
  readonly canUndo: boolean;
  readonly canRedo: boolean;
  /** Grows when the deck's exports change, so the export list reads again. */
  readonly exportsRevision: number;
};

export type DeckEdit = (document: DeckDocument, ids: IdSource) => EditResult;

const readOnly: EditRefusal = {
  kind: "read_only",
  message: "This deck cannot be edited now.",
};
const pickFirst: EditRefusal = {
  kind: "conflicted",
  message: "Pick a version of this slide first.",
};
const pickTitleFirst: EditRefusal = {
  kind: "conflicted",
  message: "Pick a title for this deck first.",
};
const resolved: EditRefusal = {
  kind: "missing",
  message: "This conflict is already resolved.",
};
const retiredProblem: SaveProblem = {
  kind: "retired",
  message: "This deck was retired. Your unsaved changes are kept in this tab.",
};
const readOnlyProblem: SaveProblem = {
  kind: "read_only",
  message:
    "You can no longer edit this deck. Your unsaved changes are kept in this tab.",
};

/** The server document, holding this browser's slide objects where equal. */
function sharing(server: DeckDocument, local: DeckDocument): DeckDocument {
  const mine = new Map(local.slides.map((slide) => [slide.slide_id, slide]));
  return {
    ...server,
    slides: server.slides.map((slide) => {
      const same = mine.get(slide.slide_id);
      return same !== undefined && sameJSON(same, slide) ? same : slide;
    }),
  };
}

export class DeckController {
  private readonly options: DeckControllerOptions;
  private readonly clock: ObservationClock;
  private readonly key: string;
  private readonly listeners = new Set<() => void>();
  private snapshot: DeckSnapshot;

  private status: DeckSnapshot["status"] = "loading";
  private writable: boolean;
  private retired = false;
  private baseVersion = 0;
  private base: Draft | null = null;
  private local: Draft | null = null;
  private conflicts: readonly SlideConflict[] = [];
  private titleConflict: string | null = null;
  private history: History = emptyHistory;
  /** The captured save: sent, or to be sent again exactly. */
  private inFlight: DeckSaveRequest | null = null;
  private busy = false;
  private needsRead = false;
  private remoteChanged = false;
  private temporary: DeckSnapshot["temporary"] = null;
  private problem: SaveProblem | null = null;
  private attempt = 0;
  private lastChangeAt = 0;
  private keptOnlyInPage = false;
  private exportsRevision = 0;
  private suspended = false;
  private disposed = false;
  private epoch = 0;
  private cancelTimer = () => {};
  private cancelRequest = () => {};
  /** Set while no view shows the deck; told once nothing is left to send. */
  private left: (() => void) | null = null;

  constructor(options: DeckControllerOptions) {
    this.options = options;
    this.clock = options.clock ?? browserObservationClock;
    this.writable = options.writable;
    this.key = recoveryKey(
      options.accountId,
      options.incidentId,
      options.compositionId,
    );
    this.snapshot = this.build();
  }

  getSnapshot = (): DeckSnapshot => this.snapshot;
  subscribe = (listener: () => void) => {
    this.listeners.add(listener);
    return () => {
      this.listeners.delete(listener);
    };
  };

  /** Opens the deck: unsaved work of this account first, else the server's. */
  open() {
    if (this.disposed || this.base !== null) return;
    const record = readRecovery(this.options.storage, this.key);
    if (record === null) {
      this.status = "loading";
      this.emit();
      this.read();
      return;
    }
    this.base = record.base;
    this.baseVersion = record.baseVersion;
    this.local = record.local;
    this.conflicts = record.conflicts;
    this.titleConflict = record.titleConflict;
    this.inFlight = record.inFlight;
    this.status = "ready";
    this.emit();
    if (this.sendable()) this.dispatch();
    else this.read();
  }

  /** Applies one edit to the document. */
  change(edit: DeckEdit): EditRefusal | null {
    const local = this.editable();
    if (local === null) return readOnly;
    const result = edit(local.document, this.ids);
    if (!result.ok) return result.refusal;
    if (this.touchesConflict(local.document, result.document)) return pickFirst;
    this.commit(
      { ...local, document: result.document },
      result.field,
      result.follows === true,
    );
    return null;
  }

  /** Renames the deck; the title belongs to the resource (REQ-RC-022a). */
  rename(title: string): EditRefusal | null {
    const local = this.editable();
    if (local === null) return readOnly;
    if (this.titleConflict !== null) return pickTitleFirst;
    const refusal = checkDeckTitle(title);
    if (refusal) return refusal;
    this.commit({ ...local, title }, "deck:title");
    return null;
  }

  /**
   * Keeps one side of a title both sides renamed: this browser's, as a
   * rename, or the saved deck's, which the deck already holds.
   */
  keepTitle(side: "mine" | "theirs"): EditRefusal | null {
    const local = this.editable();
    if (local === null) return readOnly;
    const mine = this.titleConflict;
    if (mine === null) return resolved;
    this.titleConflict = null;
    if (side === "mine" && mine !== local.title) {
      this.commit({ ...local, title: mine }, null);
      return null;
    }
    this.persist();
    this.settle();
    this.emit();
    return null;
  }

  undo(): EditRefusal | null {
    return this.travel(undo);
  }
  redo(): EditRefusal | null {
    return this.travel(redo);
  }

  /** Keeps this browser's side of a conflicted slide. */
  keepMine(slideId: string): EditRefusal | null {
    const local = this.editable();
    if (local === null) return readOnly;
    const result = keepMine(local.document, this.conflicts, slideId, this.ids);
    if (!result.ok) return result.refusal;
    this.conflicts = result.conflicts;
    this.commit({ ...local, document: result.document }, null);
    return null;
  }

  /** Keeps the deck's side of a conflicted slide; this browser's side goes. */
  keepTheirs(slideId: string): EditRefusal | null {
    if (this.editable() === null) return readOnly;
    this.conflicts = keepTheirs(this.conflicts, slideId);
    this.persist();
    this.settle();
    this.emit();
    return null;
  }

  /** An announced change of a deck of the incident (REQ-RC-140). */
  receiveChange(change: DeckResourceChange) {
    if (this.disposed) return;
    const action = deckChangeAction(
      change,
      this.options.compositionId,
      this.unsaved() || this.busy,
    );
    switch (action.kind) {
      case "ignore":
        return;
      case "reload_exports":
        this.exportsRevision += 1;
        this.emit();
        return;
      case "conceal":
        this.suspend();
        return;
      case "retired":
        // Saving ends; the local draft keeps any unsaved work.
        this.retired = true;
        this.remoteChanged = true;
        if (!this.busy) {
          this.inFlight = null;
          this.cancelTimer();
        }
        this.persist();
        this.settle();
        this.emit();
        return;
      case "reload":
      case "merge_on_save":
        this.remoteChanged = true;
        this.settle();
        return;
    }
  }

  /** Hides the deck and stops requests; unsaved work is kept. */
  suspend() {
    if (this.disposed || this.suspended) return;
    this.suspended = true;
    this.halt();
    this.emit();
  }

  /** Shows the deck again under the confirmed role and resumes saving. */
  resume(writable: boolean) {
    if (this.disposed || !this.suspended) return;
    this.suspended = false;
    this.writable = writable;
    this.remoteChanged = true;
    this.emit();
    if (this.base === null) this.read();
    else this.dispatch();
  }

  /**
   * Takes a new role while the deck is shown; a role given back to write
   * sends any waiting work.
   */
  setWritable(writable: boolean) {
    if (this.disposed || this.suspended || this.writable === writable) return;
    this.writable = writable;
    this.emit();
    if (writable && this.sendable()) this.dispatch();
  }

  /** Sends a waiting retry now, or opens again after a failed first read. */
  retryNow() {
    if (this.disposed || this.suspended || this.busy) return;
    this.attempt = 0;
    if (this.base === null) this.read();
    else this.dispatch();
  }

  /**
   * The deck's view closed. The last change goes now, without the pause that
   * follows typing, and saving goes on without a view until nothing is left
   * that can be sent; then `settled` is called, once. Work that needs the
   * analyst, such as a slide both sides changed, stays in the tab's storage;
   * where the storage refused it, the deck does not settle and keeps it here.
   */
  leave(settled: () => void) {
    if (this.disposed) return;
    this.left = settled;
    if (this.sendable()) this.dispatch();
    this.depart();
  }

  /** A view shows the deck again before its leaving settled. */
  rejoin() {
    this.left = null;
  }

  dispose() {
    // A save already sent is left to reach the server. Its answer is not
    // heard; the tab's record repeats it under the same transaction.
    if (this.inFlight !== null) this.cancelRequest = () => {};
    this.disposed = true;
    this.halt();
    this.listeners.clear();
  }

  // Edits

  private readonly ids: IdSource = (prefix) => {
    const id = (this.options.ids ?? randomIdSource)(prefix);
    const reserved = this.conflicts.some(
      (conflict) =>
        conflict.slideId === id ||
        conflict.mine?.rows.some((row) =>
          row.columns.some((column) =>
            column.blocks.some((block) => block.block_id === id),
          ),
        ),
    );
    // An invalid ID makes the caller draw again.
    return reserved ? "" : id;
  };

  private editable(): Draft | null {
    return this.status === "ready" &&
      this.writable &&
      !this.retired &&
      !this.suspended
      ? this.local
      : null;
  }

  /** Whether an edit changes a slide that awaits the analyst's pick. */
  private touchesConflict(before: DeckDocument, after: DeckDocument) {
    const slides = (document: DeckDocument) =>
      new Map(document.slides.map((slide) => [slide.slide_id, slide]));
    const old = slides(before);
    const next = slides(after);
    return this.conflicts.some(
      (conflict) => old.get(conflict.slideId) !== next.get(conflict.slideId),
    );
  }

  private commit(next: Draft, field: string | null, follows = false) {
    const local = this.local as Draft;
    if (sameDraft(local, next)) return;
    const now = this.clock.now();
    this.history = recordChange(this.history, local, next, field, now, follows);
    this.local = next;
    this.lastChangeAt = now;
    this.problem = null;
    this.persist();
    this.schedule();
    this.emit();
  }

  private travel(step: typeof undo): EditRefusal | null {
    const local = this.editable();
    if (local === null) return readOnly;
    const result = step(this.history, local, this.ids);
    if (result === null) return null;
    this.history = result.history;
    if (!result.ok) {
      this.emit();
      return result.refusal;
    }
    this.local = result.draft;
    this.lastChangeAt = this.clock.now();
    this.problem = null;
    this.persist();
    this.schedule();
    this.emit();
    return null;
  }

  // Saving

  private unsaved() {
    return (
      this.inFlight !== null ||
      (this.base !== null &&
        this.local !== null &&
        !sameDraft(this.local, this.base))
    );
  }

  private stopped() {
    return this.retired || this.problem !== null || !this.writable;
  }

  /** Whether work waits that can be sent without the analyst. */
  private sendable() {
    return this.unsaved() && !this.stopped();
  }

  /**
   * Reports a deck without a view as settled once nothing can be sent and
   * nothing is kept only here.
   */
  private depart() {
    const settled = this.left;
    if (settled === null || this.sendable() || this.keptOnlyInPage) return;
    this.left = null;
    settled();
  }

  /** Starts the save timer for the last change; nobody types without a view. */
  private schedule() {
    if (this.busy || this.suspended || this.stopped()) return;
    this.cancelTimer();
    const wait =
      this.left === null
        ? Math.max(0, this.lastChangeAt + saveDelay - this.clock.now())
        : 0;
    this.cancelTimer = this.clock.schedule(() => this.dispatch(), wait);
  }

  /** With nothing to send, reads the deck when someone else changed it. */
  private settle() {
    if (this.busy || this.suspended || this.sendable()) return;
    if (this.remoteChanged || this.needsRead) this.read();
    else this.persist();
  }

  private dispatch() {
    this.cancelTimer();
    if (this.busy || this.suspended || this.disposed) return;
    if (this.needsRead) {
      this.read();
      return;
    }
    if (this.stopped()) {
      this.emit();
      return;
    }
    if (this.inFlight !== null) {
      this.send(this.inFlight);
      return;
    }
    const base = this.base;
    const local = this.local;
    if (base === null || local === null || !this.unsaved()) {
      this.settle();
      this.emit();
      return;
    }
    const refusal = admitDocument(local.document);
    if (refusal !== null) {
      this.problem = {
        kind: refusal.kind === "limit" ? "limit" : "invalid",
        message: refusal.message,
      };
      this.emit();
      return;
    }
    this.inFlight = {
      client_txn_id: (
        this.options.transactionId ??
        (() => createClientTransactionId("report-builder-save"))
      )(),
      base_draft_version: this.baseVersion,
      ...(local.title === base.title ? {} : { title: local.title }),
      ...(sameJSON(local.document, base.document)
        ? {}
        : { document: local.document }),
    };
    this.persist();
    this.send(this.inFlight);
  }

  private send(request: DeckSaveRequest) {
    const { client, incidentId, compositionId } = this.options;
    this.request(
      (signal) => client.save(incidentId, compositionId, request, signal),
      (answer) => this.saved(answer),
    );
  }

  private read() {
    const { client, incidentId, compositionId } = this.options;
    // Changes announced while this read is out ask for another read.
    this.remoteChanged = false;
    this.request(
      (signal) => client.read(incidentId, compositionId, signal),
      (answer) => this.wasRead(answer),
    );
  }

  /** One request at a time, observed with a deadline; late answers are ignored. */
  private request(
    run: (signal: AbortSignal) => Promise<DeckSaveResult | DeckReadResult>,
    handle: (answer: DeckAnswer) => void,
  ) {
    this.cancelTimer();
    this.busy = true;
    const epoch = ++this.epoch;
    const observation = observeAsyncOperation(run, this.clock);
    this.cancelRequest = observation.cancel;
    this.emit();
    void observation.result.then((observed) => {
      if (epoch !== this.epoch) return;
      this.busy = false;
      this.cancelRequest = () => {};
      handle(deckAnswer(observed as Observed<DeckSaveResult | DeckReadResult>));
      this.emit();
    });
  }

  private saved(answer: DeckAnswer) {
    this.temporary = answer.kind === "temporary" ? "save" : null;
    switch (answer.kind) {
      case "resource":
        this.inFlight = null;
        this.attempt = 0;
        this.adopt(answer.resource);
        this.persist();
        if (this.unsaved()) this.schedule();
        else this.settle();
        return;
      case "version_conflict":
        this.inFlight = null;
        this.attempt = 0;
        this.needsRead = true;
        this.persist();
        this.read();
        return;
      case "retired":
        this.inFlight = null;
        this.retired = true;
        this.persist();
        return;
      case "refused":
        // A refused save stored nothing: a later edit starts a new one.
        this.inFlight = null;
        this.problem = answer.problem;
        this.persist();
        return;
      case "temporary":
      case "lost":
        this.retry(() => this.dispatch());
        return;
      case "access":
        this.lostAccess();
        return;
      case "cancelled":
        return;
    }
  }

  private wasRead(answer: DeckAnswer) {
    this.temporary = answer.kind === "temporary" ? "read" : null;
    switch (answer.kind) {
      case "resource":
        this.absorb(answer.resource);
        return;
      case "refused":
        if (this.base === null)
          this.status =
            answer.problem.kind === "missing" ? "missing" : "failed";
        else this.problem = answer.problem;
        return;
      case "temporary":
      case "lost":
        this.retry(() => this.read());
        return;
      case "access":
        this.lostAccess();
        return;
      default:
        return;
    }
  }

  /** Takes in the server's deck, merging when it moved past the base. */
  private absorb(resource: DeckResource) {
    this.attempt = 0;
    if (resource.retired_at !== null) this.retired = true;
    const server: Draft = {
      title: resource.title,
      document: resource.document,
    };
    if (this.base === null || this.local === null) {
      this.base = server;
      this.local = server;
      this.baseVersion = resource.draft_version;
      this.status = "ready";
    } else if (resource.draft_version > this.baseVersion) {
      const merge = mergeDrafts(
        this.base,
        this.local,
        server,
        this.conflicts,
        this.ids,
      );
      // A title both sides renamed waits like a conflicted slide, until the
      // deck holds it.
      const mine = merge.titleClash ? this.local.title : this.titleConflict;
      this.titleConflict = mine === merge.draft.title ? null : mine;
      this.local = {
        ...merge.draft,
        document: sharing(merge.draft.document, this.local.document),
      };
      this.base = {
        ...server,
        document: sharing(resource.document, this.local.document),
      };
      this.baseVersion = resource.draft_version;
      this.conflicts = merge.conflicts;
      this.history = sealHistory(this.history);
    }
    const merging = this.needsRead;
    this.needsRead = false;
    this.persist();
    if (!this.sendable()) this.settle();
    // After a version conflict the merged draft goes at once.
    else if (merging) this.dispatch();
    else this.schedule();
  }

  /** The server stored a save: its draft is the new base. */
  private adopt(resource: DeckResource) {
    const local = this.local as Draft;
    this.base = {
      title: resource.title,
      document: sharing(resource.document, local.document),
    };
    this.baseVersion = resource.draft_version;
    if (resource.retired_at !== null) this.retired = true;
  }

  /** Tries a lost request again after a growing pause. */
  private retry(again: () => void) {
    this.attempt += 1;
    this.cancelTimer = this.clock.schedule(() => {
      if (!this.busy && !this.suspended && !this.disposed) again();
    }, retryDelay(this.attempt));
  }

  private lostAccess() {
    this.suspend();
    this.options.onAccessUncertain?.();
  }

  /** Stops timers and ignores any answer still on its way. */
  private halt() {
    this.epoch += 1;
    this.busy = false;
    this.cancelTimer();
    this.cancelRequest();
    this.cancelRequest = () => {};
  }

  /** Writes the work this page has not saved; removes the key once saved. */
  private persist() {
    if (this.base === null || this.local === null) return;
    if (
      !this.unsaved() &&
      this.conflicts.length === 0 &&
      this.titleConflict === null
    ) {
      removeRecovery(this.options.storage, this.key);
      this.keptOnlyInPage = false;
      return;
    }
    this.keptOnlyInPage = !writeRecovery(this.options.storage, this.key, {
      baseVersion: this.baseVersion,
      base: this.base,
      local: this.local,
      conflicts: this.conflicts,
      titleConflict: this.titleConflict,
      inFlight: this.inFlight,
    });
  }

  private build(): DeckSnapshot {
    const unsaved = this.unsaved();
    const stopped = !this.suspended && this.stopped();
    const problem = !unsaved
      ? null
      : this.retired
        ? retiredProblem
        : !this.writable
          ? readOnlyProblem
          : this.problem;
    const visible = this.status === "ready" && !this.suspended;
    const local = this.local;
    return {
      status: this.suspended ? "concealed" : this.status,
      deck:
        visible && local !== null
          ? {
              compositionId: this.options.compositionId,
              title: local.title,
              document: local.document,
              draftVersion: this.baseVersion,
              retired: this.retired,
            }
          : null,
      conflicts: visible ? this.conflicts : [],
      titleConflict: visible ? this.titleConflict : null,
      saveState: saveState({
        unresolved:
          this.conflicts.length + (this.titleConflict === null ? 0 : 1),
        unsaved: unsaved || this.needsRead,
        stopped: stopped && problem !== null,
      }),
      temporary: this.suspended ? null : this.temporary,
      problem: visible ? problem : null,
      keptOnlyInPage: this.keptOnlyInPage,
      writable: this.writable && !this.retired,
      canUndo:
        visible &&
        this.writable &&
        !this.retired &&
        this.history.past.length > 0,
      canRedo:
        visible &&
        this.writable &&
        !this.retired &&
        this.history.future.length > 0,
      exportsRevision: this.exportsRevision,
    };
  }

  private emit() {
    if (this.disposed) return;
    this.snapshot = this.build();
    for (const listener of this.listeners) listener();
    this.depart();
  }
}
