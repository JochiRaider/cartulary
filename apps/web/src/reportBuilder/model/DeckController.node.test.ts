import type { DeckDocument, Slide } from "@cartulary/slide-kit";
import { describe, expect, it, vi } from "vitest";
import type {
  DeckReadResult,
  DeckResource,
  DeckSaveRequest,
  DeckSaveResult,
} from "../../services/reportCompositionClient";
import { operationRejection } from "../../testing/fetchMockTestSupport";
import { DeckController } from "./DeckController";
import {
  addSlide,
  deleteSlide,
  type EditResult,
  setSlideTitle,
  setTextMarkdown,
} from "./deckEdits";
import {
  accountId,
  compositionId,
  counterIds,
  deck,
  expectServerAccepts,
  incidentId,
  manualClock,
  memoryStorage,
  resource,
  slide,
  text,
} from "./deckModelTestSupport";
import { readRecovery, recoveryKey } from "./recovery";
import { saveDelay } from "./savePolicy";

type Fault =
  | "lose_after_commit"
  | "lose_before_commit"
  | "error_500"
  | "deny"
  | "hang";

/** The deck routes with Table 6-A2 save semantics and injectable faults. */
class FakeServer {
  version = 1;
  title = "Deck";
  document: DeckDocument;
  retiredAt: string | null = null;
  readonly faults: Fault[] = [];
  readonly saves: DeckSaveRequest[] = [];
  private readonly committed = new Map<string, DeckResource>();
  constructor(document: DeckDocument) {
    this.document = document;
  }
  resource(): DeckResource {
    return resource(this.document, this.version, {
      title: this.title,
      retired_at: this.retiredAt,
    });
  }
  /** Another analyst's save. */
  saveElsewhere(change: (document: DeckDocument) => DeckDocument) {
    this.document = change(this.document);
    this.version += 1;
  }
  read = vi.fn(
    async (): Promise<DeckReadResult> => ({
      ok: true,
      status: 200,
      payload: this.resource(),
    }),
  );
  save = vi.fn(
    async (
      _incident: string,
      _composition: string,
      request: DeckSaveRequest,
    ): Promise<DeckSaveResult> => {
      this.saves.push(structuredClone(request));
      const fault = this.faults.shift();
      if (fault === "hang") return new Promise<DeckSaveResult>(() => {});
      if (fault === "lose_before_commit") throw new TypeError("network");
      if (fault === "error_500")
        return operationRejection({ code: "internal_error", status: 500 });
      if (fault === "deny")
        return operationRejection({
          code: "authorization_denied",
          status: 403,
        });
      const result = this.commit(request);
      if (fault === "lose_after_commit") throw new TypeError("network");
      return result;
    },
  );
  private commit(request: DeckSaveRequest): DeckSaveResult {
    const replay = this.committed.get(request.client_txn_id);
    if (replay) return { ok: true, status: 200, payload: replay };
    if (this.retiredAt !== null)
      return operationRejection(
        { code: "conflict", status: 409 },
        { code: "composition_resource_retired" },
      );
    if (request.base_draft_version !== this.version)
      return operationRejection(
        { code: "conflict", status: 409 },
        {
          code: "composition_draft_version_conflict",
          current_draft_version: this.version,
        },
      );
    if (request.title !== undefined) this.title = request.title;
    if (request.document !== undefined) {
      expectServerAccepts(request.document);
      this.document = request.document;
    }
    this.version += 1;
    const stored = this.resource();
    this.committed.set(request.client_txn_id, stored);
    return { ok: true, status: 200, payload: stored };
  }
}

const start = () =>
  deck(slide("s_a", [text("b_a", "a")]), slide("s_b", [text("b_b", "b")]));
const slideMarkdown = (each: Slide | null | undefined) =>
  each?.rows[0]?.columns[0]?.blocks[0]?.text?.markdown;
const markdown = (document: DeckDocument | undefined, slideIndex: number) =>
  slideMarkdown(document?.slides[slideIndex]);
/** The server's document after another analyst's edit. */
const elsewhere =
  (edit: (document: DeckDocument) => EditResult) =>
  (document: DeckDocument) => {
    const result = edit(document);
    if (!result.ok) throw new Error(result.refusal.message);
    return result.document;
  };
const typeInto = (blockId: string, value: string) => (document: DeckDocument) =>
  setTextMarkdown(document, blockId, value);
const key = recoveryKey(accountId, incidentId, compositionId);

function setup(
  options: {
    server?: FakeServer;
    storage?: ReturnType<typeof memoryStorage>;
    writable?: boolean;
    account?: string;
  } = {},
) {
  const server = options.server ?? new FakeServer(start());
  const storage = options.storage ?? memoryStorage();
  const time = manualClock();
  let txn = 0;
  const onAccessUncertain = vi.fn();
  const controller = new DeckController({
    client: { read: server.read, save: server.save },
    accountId: options.account ?? accountId,
    incidentId,
    compositionId,
    writable: options.writable ?? true,
    storage: storage.storage,
    clock: time.clock,
    ids: counterIds(),
    transactionId: () => `txn-${++txn}`,
    onAccessUncertain,
  });
  return { server, storage, time, controller, onAccessUncertain };
}

async function opened(options: Parameters<typeof setup>[0] = {}) {
  const context = setup(options);
  context.controller.open();
  await context.time.advance(0);
  return context;
}

describe("opening and saving", () => {
  it("opens the server's deck as Saved when no unsaved work is kept", async () => {
    const { controller } = await opened();
    expect(controller.getSnapshot()).toMatchObject({
      status: "ready",
      deck: { title: "Deck", draftVersion: 1, retired: false },
      saveState: { label: "Saved" },
      conflicts: [],
    });
  });

  it("saves by itself two seconds after the last change, naming its base and a fresh transaction", async () => {
    const { controller, server, time } = await opened();
    controller.change(typeInto("b_a", "one"));
    await time.advance(saveDelay - 500);
    controller.change(typeInto("b_a", "one two"));
    expect(controller.getSnapshot().saveState).toEqual({ label: "Syncing" });
    await time.advance(saveDelay - 1);
    expect(server.saves).toHaveLength(0);
    await time.advance(1);
    expect(server.saves).toEqual([
      {
        client_txn_id: "txn-1",
        base_draft_version: 1,
        document: expect.objectContaining({ schema_id: start().schema_id }),
      },
    ]);
    expect(markdown(server.document, 0)).toBe("one two");
    expect(controller.getSnapshot()).toMatchObject({
      deck: { draftVersion: 2 },
      saveState: { label: "Saved" },
    });
  });

  it("sends only the title when the deck is renamed", async () => {
    const { controller, server, time } = await opened();
    expect(controller.rename("New name")).toBeNull();
    await time.advance(saveDelay);
    expect(server.saves).toEqual([
      { client_txn_id: "txn-1", base_draft_version: 1, title: "New name" },
    ]);
  });

  it("keeps one save in flight and sends later changes after its answer", async () => {
    const { controller, server, time } = await opened();
    let answer: (result: DeckSaveResult) => void = () => {};
    server.save.mockImplementationOnce(async (_i, _c, request) => {
      server.saves.push(request);
      return new Promise<DeckSaveResult>((resolve) => {
        answer = resolve;
      });
    });
    controller.change(typeInto("b_a", "first"));
    await time.advance(saveDelay);
    controller.change(typeInto("b_b", "second"));
    await time.advance(saveDelay * 3);
    expect(server.saves).toHaveLength(1);
    server.version = 2;
    answer({
      ok: true,
      status: 200,
      payload: resource(server.saves[0]?.document as DeckDocument, 2),
    });
    await time.advance(0);
    expect(server.saves).toHaveLength(2);
    expect(server.saves[1]).toMatchObject({
      client_txn_id: "txn-2",
      base_draft_version: 2,
    });
  });

  it("repeats a save whose answer was lost with the same transaction and body", async () => {
    const { controller, server, time } = await opened();
    server.save.mockResolvedValueOnce(
      operationRejection({ code: "service_unavailable", status: 503 }),
    );
    server.faults.push("lose_after_commit");
    controller.change(typeInto("b_a", "once"));
    await time.advance(saveDelay);
    expect(controller.getSnapshot().saveState).toEqual({ label: "Syncing" });
    expect(controller.getSnapshot()).toMatchObject({ temporary: "save" });
    controller.retryNow();
    await time.advance(2_000);
    expect(server.save.mock.calls[0]?.[2]).toEqual(server.saves[0]);
    expect(controller.getSnapshot().temporary).toBeNull();
    expect(server.saves).toHaveLength(2);
    expect(server.saves[1]).toEqual(server.saves[0]);
    expect(server.version).toBe(2);
    expect(controller.getSnapshot()).toMatchObject({
      deck: { draftVersion: 2 },
      saveState: { label: "Saved" },
    });
  });

  it("repeats a save answered with a server error or not answered in time", async () => {
    const { controller, server, time } = await opened();
    server.faults.push("error_500", "hang");
    controller.change(typeInto("b_a", "x"));
    await time.advance(saveDelay);
    await time.advance(1_000);
    expect(server.saves).toHaveLength(2);
    await time.advance(30_000);
    await time.advance(2_000);
    expect(server.saves).toHaveLength(3);
    expect(new Set(server.saves.map((each) => each.client_txn_id))).toEqual(
      new Set(["txn-1"]),
    );
    expect(controller.getSnapshot().saveState).toEqual({ label: "Saved" });
  });
});

describe("conflicts", () => {
  it("merges a slide another analyst saved with this browser's change to another slide", async () => {
    const { controller, server, time } = await opened();
    controller.change(typeInto("b_a", "mine"));
    server.saveElsewhere(
      elsewhere((document) => setTextMarkdown(document, "b_b", "theirs")),
    );
    await time.advance(saveDelay);
    expect(server.saves.map((each) => each.base_draft_version)).toEqual([1, 2]);
    expect(server.saves[1]?.client_txn_id).toBe("txn-2");
    expect([
      markdown(server.document, 0),
      markdown(server.document, 1),
    ]).toEqual(["mine", "theirs"]);
    expect(controller.getSnapshot()).toMatchObject({
      deck: { draftVersion: 3 },
      saveState: { label: "Saved" },
      conflicts: [],
    });
  });

  it("shows both versions of a slide both changed until the analyst picks", async () => {
    const { controller, server, time } = await opened();
    controller.change(typeInto("b_a", "mine"));
    server.saveElsewhere(
      elsewhere((document) => setTextMarkdown(document, "b_a", "theirs")),
    );
    await time.advance(saveDelay);
    const snapshot = controller.getSnapshot();
    expect(snapshot.saveState).toEqual({ label: "Conflict", unresolved: 1 });
    expect(markdown(snapshot.deck?.document, 0)).toBe("theirs");
    expect(slideMarkdown(snapshot.conflicts[0]?.mine)).toBe("mine");
    expect(controller.change(typeInto("b_a", "edit"))).toMatchObject({
      kind: "conflicted",
    });
    expect(controller.keepMine("s_a")).toBeNull();
    await time.advance(saveDelay);
    expect(markdown(server.document, 0)).toBe("mine");
    expect(controller.getSnapshot()).toMatchObject({
      saveState: { label: "Saved" },
      conflicts: [],
    });
  });

  it("holds the saved title when both renamed the deck, keeps this browser's for the analyst's pick across a reload, and refuses a rename until then", async () => {
    const storage = memoryStorage();
    const { controller, server, time } = await opened({ storage });
    expect(controller.rename("Mine")).toBeNull();
    server.title = "Theirs";
    server.version += 1;
    await time.advance(saveDelay);
    expect(server.title).toBe("Theirs");
    expect(controller.getSnapshot()).toMatchObject({
      deck: { title: "Theirs" },
      titleConflict: "Mine",
      saveState: { label: "Conflict", unresolved: 1 },
    });
    expect(controller.rename("Other")).toMatchObject({ kind: "conflicted" });
    controller.dispose();

    const again = await opened({ server, storage });
    expect(again.controller.getSnapshot()).toMatchObject({
      deck: { title: "Theirs" },
      titleConflict: "Mine",
    });
    expect(again.controller.keepTitle("mine")).toBeNull();
    expect(again.controller.keepTitle("theirs")).toMatchObject({
      kind: "missing",
    });
    await again.time.advance(saveDelay);
    expect(server.title).toBe("Mine");
    expect(again.controller.getSnapshot()).toMatchObject({
      deck: { title: "Mine" },
      titleConflict: null,
      saveState: { label: "Saved" },
    });
    expect(readRecovery(storage.storage, key)).toBeNull();
  });

  it("drops this browser's side when the analyst keeps the deck's", async () => {
    const { controller, server, time } = await opened();
    controller.change(typeInto("b_a", "mine"));
    server.saveElsewhere(
      elsewhere((document) => setTextMarkdown(document, "b_a", "theirs")),
    );
    await time.advance(saveDelay);
    expect(controller.keepTheirs("s_a")).toBeNull();
    expect(controller.getSnapshot()).toMatchObject({
      saveState: { label: "Saved" },
      conflicts: [],
    });
    expect(markdown(server.document, 0)).toBe("theirs");
  });
});

describe("recovery across a reload", () => {
  it("keeps unsaved work in session storage and restores it as Syncing", async () => {
    const first = await opened();
    first.controller.change(typeInto("b_a", "unsaved"));
    expect(readRecovery(first.storage.storage, key)).toMatchObject({
      baseVersion: 1,
      inFlight: null,
    });
    first.controller.dispose();
    const second = setup({ server: first.server, storage: first.storage });
    second.controller.open();
    expect(second.controller.getSnapshot()).toMatchObject({
      status: "ready",
      saveState: { label: "Syncing" },
    });
    expect(markdown(second.controller.getSnapshot().deck?.document, 0)).toBe(
      "unsaved",
    );
    await second.time.advance(0);
    expect(markdown(first.server.document, 0)).toBe("unsaved");
    expect(second.controller.getSnapshot().saveState).toEqual({
      label: "Saved",
    });
    expect(first.storage.entries.has(key)).toBe(false);
  });

  it("repeats an unanswered save exactly after a reload", async () => {
    const first = await opened();
    first.server.faults.push("hang");
    first.controller.change(typeInto("b_a", "sent"));
    await first.time.advance(saveDelay);
    first.controller.dispose();
    const second = setup({ server: first.server, storage: first.storage });
    second.controller.open();
    await second.time.advance(0);
    expect(first.server.saves).toHaveLength(2);
    expect(first.server.saves[1]).toEqual(first.server.saves[0]);
    expect(second.controller.getSnapshot().saveState).toEqual({
      label: "Saved",
    });
  });

  it("restores no work kept for another account", async () => {
    const first = await opened();
    first.controller.change(typeInto("b_a", "unsaved"));
    first.controller.dispose();
    const other = setup({
      server: first.server,
      storage: first.storage,
      account: "40000000-0000-4000-8000-000000000009",
    });
    other.controller.open();
    await other.time.advance(0);
    expect(markdown(other.controller.getSnapshot().deck?.document, 0)).toBe(
      "a",
    );
  });

  it("keeps working in the page when storage refuses the work", async () => {
    const storage = memoryStorage();
    storage.state.refuseWrites = true;
    const { controller, server, time } = await opened({ storage });
    controller.change(typeInto("b_a", "kept here"));
    expect(controller.getSnapshot().keptOnlyInPage).toBe(true);
    await time.advance(saveDelay);
    expect(markdown(server.document, 0)).toBe("kept here");
    expect(controller.getSnapshot()).toMatchObject({
      keptOnlyInPage: false,
      saveState: { label: "Saved" },
    });
  });
});

describe("announced changes", () => {
  const saved = {
    changeKind: "invalidate",
    reasonCode: "saved",
    resourceId: compositionId,
  } as const;

  it("reloads the deck when nothing local waits", async () => {
    const { controller, server, time } = await opened();
    server.saveElsewhere(
      elsewhere((document) => setSlideTitle(document, "s_b", "theirs")),
    );
    controller.receiveChange(saved);
    await time.advance(0);
    expect(controller.getSnapshot()).toMatchObject({
      deck: { draftVersion: 2 },
      saveState: { label: "Saved" },
    });
    expect(controller.getSnapshot().deck?.document.slides[1]?.title).toBe(
      "theirs",
    );
  });

  it("merges on the next save when local work waits", async () => {
    const { controller, server, time } = await opened();
    controller.change(typeInto("b_a", "mine"));
    server.saveElsewhere(
      elsewhere((document) => setSlideTitle(document, "s_b", "theirs")),
    );
    controller.receiveChange(saved);
    await time.advance(0);
    expect(server.read).toHaveBeenCalledTimes(1);
    await time.advance(saveDelay);
    expect(server.document.slides[1]?.title).toBe("theirs");
    expect(markdown(server.document, 0)).toBe("mine");
  });

  it("counts export changes for the export list", async () => {
    const { controller } = await opened();
    controller.receiveChange({ ...saved, reasonCode: "exports_changed" });
    expect(controller.getSnapshot().exportsRevision).toBe(1);
  });

  it("ends editing when the deck is retired and keeps unsaved work", async () => {
    const { controller, server, time } = await opened();
    controller.change(typeInto("b_a", "late"));
    server.retiredAt = "2026-12-17T01:00:00Z";
    controller.receiveChange({
      changeKind: "remove",
      reasonCode: "soft_deleted",
      resourceId: compositionId,
    });
    await time.advance(saveDelay);
    expect(server.saves).toHaveLength(0);
    expect(controller.getSnapshot()).toMatchObject({
      deck: { retired: true },
      writable: false,
      saveState: { label: "Conflict", unresolved: 0 },
      problem: { kind: "retired" },
    });
    expect(markdown(controller.getSnapshot().deck?.document, 0)).toBe("late");
    expect(controller.change(typeInto("b_a", "more"))).toMatchObject({
      kind: "read_only",
    });
  });

  it("hides the deck on lost access, keeps the work and resumes it", async () => {
    const { controller, server, time, storage } = await opened();
    controller.change(typeInto("b_a", "kept"));
    controller.receiveChange({
      changeKind: "remove",
      reasonCode: "authorization_lost",
      resourceId: compositionId,
    });
    expect(controller.getSnapshot()).toMatchObject({
      status: "concealed",
      deck: null,
      conflicts: [],
    });
    await time.advance(saveDelay * 2);
    expect(server.saves).toHaveLength(0);
    expect(readRecovery(storage.storage, key)?.local.document).toBeDefined();
    controller.resume(true);
    await time.advance(0);
    expect(markdown(server.document, 0)).toBe("kept");
    expect(controller.getSnapshot().status).toBe("ready");
  });
});

describe("access and roles", () => {
  it("suspends on a refused save and repeats the same request after access is confirmed", async () => {
    const { controller, server, time, onAccessUncertain } = await opened();
    server.faults.push("deny");
    controller.change(typeInto("b_a", "x"));
    await time.advance(saveDelay);
    expect(onAccessUncertain).toHaveBeenCalledTimes(1);
    expect(controller.getSnapshot().status).toBe("concealed");
    controller.resume(true);
    await time.advance(0);
    expect(server.saves).toHaveLength(2);
    expect(server.saves[1]).toEqual(server.saves[0]);
    expect(controller.getSnapshot().saveState).toEqual({ label: "Saved" });
  });

  it("takes a new role while shown and sends waiting work when writing is given back", async () => {
    const { controller, server, time } = await opened();
    controller.setWritable(false);
    expect(controller.getSnapshot().writable).toBe(false);
    expect(controller.change(typeInto("b_a", "x"))).toMatchObject({
      kind: "read_only",
    });
    controller.setWritable(true);
    expect(controller.change(typeInto("b_a", "late"))).toBeNull();
    controller.setWritable(false);
    await time.advance(saveDelay * 2);
    expect(server.saves).toHaveLength(0);
    controller.setWritable(true);
    await time.advance(0);
    expect(server.saves).toHaveLength(1);
    expect(markdown(controller.getSnapshot().deck?.document, 0)).toBe("late");
  });

  it("refuses edits and sends nothing for a viewer", async () => {
    const { controller, server, time } = await opened({ writable: false });
    expect(controller.change(typeInto("b_a", "x"))).toMatchObject({
      kind: "read_only",
    });
    expect(controller.undo()).toMatchObject({ kind: "read_only" });
    await time.advance(saveDelay);
    expect(server.saves).toHaveLength(0);
    expect(controller.getSnapshot()).toMatchObject({
      writable: false,
      canUndo: false,
    });
  });
});

describe("undo and redo through the controller", () => {
  it("undoes and redoes a change and saves each result", async () => {
    const { controller, server, time } = await opened();
    controller.change((document, ids) => addSlide(document, 2, ids));
    expect(controller.getSnapshot().canUndo).toBe(true);
    expect(controller.undo()).toBeNull();
    expect(controller.getSnapshot()).toMatchObject({
      canUndo: false,
      canRedo: true,
    });
    await time.advance(saveDelay);
    expect(server.saves).toHaveLength(0);
    expect(controller.redo()).toBeNull();
    await time.advance(saveDelay);
    expect(server.document.slides).toHaveLength(3);
  });

  it("joins a change that follows the typing in its field to that typing's undo step after any pause", async () => {
    const { controller, time } = await opened();
    controller.change(typeInto("b_a", "ab"));
    await time.advance(saveDelay * 3);
    controller.change((document) => {
      const result = setTextMarkdown(document, "b_a", "abc");
      return result.ok ? { ...result, follows: true } : result;
    });
    expect(controller.undo()).toBeNull();
    expect(markdown(controller.getSnapshot().deck?.document, 0)).toBe("a");
    expect(controller.getSnapshot().canUndo).toBe(false);
  });

  it("keeps another analyst's merged change when undoing this browser's", async () => {
    const { controller, server, time } = await opened();
    controller.change((document) => deleteSlide(document, "s_a"));
    server.saveElsewhere(
      elsewhere((document) => setSlideTitle(document, "s_b", "theirs")),
    );
    await time.advance(saveDelay);
    expect(server.document.slides.map((each) => each.title)).toEqual([
      "theirs",
    ]);
    expect(controller.undo()).toBeNull();
    await time.advance(saveDelay);
    expect(server.document.slides.map((each) => each.slide_id)).toEqual([
      "s_a",
      "s_b",
    ]);
    expect(server.document.slides[1]?.title).toBe("theirs");
  });
});
