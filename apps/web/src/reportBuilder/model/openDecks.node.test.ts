import type { DeckDocument } from "@cartulary/slide-kit";
import { describe, expect, it, vi } from "vitest";
import type { RetainedIncidentAuthority } from "../../shared/workbookShellContracts";
import { clearBuilderRecovery, holdsUnsavedDecks } from "../recoveryStorage";
import { setSlideTitle } from "./deckEdits";
import {
  accountId,
  compositionId,
  deck,
  incidentId,
  manualClock,
  memoryStorage,
  slide,
} from "./deckModelTestSupport";
import { FakeDeckServer } from "./deckServerTestSupport";
import { OpenDecks } from "./openDecks";
import { readRecovery, recoveryKey } from "./recovery";
import { saveDelay } from "./savePolicy";

type Authority = ReturnType<RetainedIncidentAuthority["getSnapshot"]>;

const editor: Authority = { phase: "current", role: "editor" };
const key = recoveryKey(accountId, incidentId, compositionId);
const titled = (slideId: string, title: string) => (document: DeckDocument) =>
  setSlideTitle(document, slideId, title);
const titles = (document: DeckDocument | undefined) =>
  document?.slides.map((each) => each.title);

/** One incident's open decks, with its authority in the test's hands. */
async function opened() {
  const server = new FakeDeckServer(deck(slide("s_a"), slide("s_b")));
  const storage = memoryStorage();
  const time = manualClock();
  const listeners = new Set<() => void>();
  let snapshot = editor;
  const decks = new OpenDecks({
    accountId,
    authority: {
      getSnapshot: () => snapshot,
      begin: () => (snapshot.phase === "current" ? () => "reported" : null),
      subscribe: (listener) => {
        listeners.add(listener);
        return () => listeners.delete(listener);
      },
    },
    client: { read: server.read, save: server.save },
    clock: time.clock,
    incidentId,
    storage: storage.storage,
  });
  const controller = decks.enter(compositionId);
  await time.advance(0);
  return {
    controller,
    decks,
    listeners,
    server,
    time,
    kept: () => readRecovery(storage.storage, key),
    refuseStorage: (refuse: boolean) => {
      storage.state.refuseWrites = refuse;
    },
    signOut: () => clearBuilderRecovery(storage.storage),
    /** Whether closing the tab now would lose work. */
    unsaved: () => holdsUnsavedDecks(storage.storage),
    authorize: (next: Authority) => {
      snapshot = next;
      for (const listener of [...listeners]) listener();
    },
  };
}

describe("leaving a deck", () => {
  it("saves the last change at once, then lets the deck go", async () => {
    const { controller, decks, kept, listeners, server, time } = await opened();
    controller.change(titled("s_a", "last"));
    decks.leave(compositionId);
    // No typing pause: the save is on its way before the view is gone.
    expect(server.saves).toHaveLength(1);
    await time.advance(0);
    expect(titles(server.document)).toEqual(["last", ""]);
    expect(kept()).toBeNull();
    expect(listeners.size).toBe(0);
    // The next view reads the saved deck anew.
    const again = decks.enter(compositionId);
    expect(again).not.toBe(controller);
    await time.advance(0);
    expect(titles(again.getSnapshot().deck?.document)).toEqual(["last", ""]);
    expect(again.getSnapshot().saveState).toEqual({ label: "Saved" });
  });

  it("sends nothing for a deck with nothing unsaved", async () => {
    const { decks, listeners, server, time } = await opened();
    decks.leave(compositionId);
    await time.advance(saveDelay * 2);
    expect(server.saves).toHaveLength(0);
    expect(server.read).toHaveBeenCalledTimes(1);
    expect(listeners.size).toBe(0);
  });

  it("sends a change made while a save was on its way as soon as that save is answered", async () => {
    const { controller, decks, server, time } = await opened();
    const answer = server.holdNextSave();
    controller.change(titled("s_a", "first"));
    await time.advance(saveDelay);
    controller.change(titled("s_a", "second"));
    decks.leave(compositionId);
    await time.advance(0);
    expect(server.saves).toHaveLength(1);
    answer();
    await time.advance(0);
    expect(server.saves).toHaveLength(2);
    expect(titles(server.document)).toEqual(["second", ""]);
  });

  it("repeats a lost save without a view, and gives a view that returns the deck still being saved", async () => {
    const { controller, decks, kept, server, time } = await opened();
    server.faults.push("lose_before_commit", "lose_before_commit");
    controller.change(titled("s_a", "offline"));
    decks.leave(compositionId);
    await time.advance(0);
    expect(server.saves).toHaveLength(1);
    expect(decks.enter(compositionId)).toBe(controller);
    expect(titles(controller.getSnapshot().deck?.document)).toEqual([
      "offline",
      "",
    ]);
    decks.leave(compositionId);
    await time.advance(60_000);
    expect(server.saves.length).toBeGreaterThan(2);
    expect(new Set(server.saves.map((each) => each.client_txn_id)).size).toBe(
      1,
    );
    expect(titles(server.document)).toEqual(["offline", ""]);
    expect(kept()).toBeNull();
  });

  it("merges with another analyst's save, and keeps a slide both changed in the tab for the analyst's pick", async () => {
    const { controller, decks, kept, server, time } = await opened();
    controller.change(titled("s_a", "mine"));
    server.saveElsewhere((document) =>
      deck(...document.slides.map((each) => ({ ...each, title: "theirs" }))),
    );
    controller.change((document, ids) => {
      const changed = titled("s_b", "mine too")(document);
      if (!changed.ok) return changed;
      return {
        ...changed,
        document: {
          ...changed.document,
          slides: [
            ...changed.document.slides,
            { ...slide(ids("s")), title: "new" },
          ],
        },
      };
    });
    decks.leave(compositionId);
    await time.advance(0);
    // The slide only this browser added is saved; the others wait.
    expect(titles(server.document)).toEqual(["theirs", "theirs", "new"]);
    expect(kept()?.conflicts.map((each) => each.mine?.title)).toEqual([
      "mine",
      "mine too",
    ]);
    const again = decks.enter(compositionId);
    expect(again.getSnapshot().saveState).toEqual({
      label: "Conflict",
      unresolved: 2,
    });
  });

  it("holds the work while access is in doubt and saves it once writing is confirmed", async () => {
    const { authorize, controller, decks, kept, server, time } = await opened();
    controller.change(titled("s_a", "held"));
    authorize({ phase: "suspended", role: null });
    decks.leave(compositionId);
    await time.advance(saveDelay * 2);
    expect(server.saves).toHaveLength(0);
    authorize(editor);
    await time.advance(0);
    expect(titles(server.document)).toEqual(["held", ""]);
    expect(kept()).toBeNull();
  });

  it("keeps the work in the tab when the confirmed role may not write", async () => {
    const { authorize, controller, decks, kept, listeners, server, time } =
      await opened();
    controller.change(titled("s_a", "kept"));
    authorize({ phase: "suspended", role: null });
    decks.leave(compositionId);
    authorize({ phase: "current", role: "viewer" });
    await time.advance(saveDelay * 2);
    expect(server.saves).toHaveLength(0);
    expect(titles(kept()?.local.document)).toEqual(["kept", ""]);
    expect(listeners.size).toBe(0);
  });

  it("counts as unsaved from the change until the save is stored, also without a view", async () => {
    const { controller, decks, server, time, unsaved } = await opened();
    expect(unsaved()).toBe(false);
    server.faults.push("lose_before_commit");
    controller.change(titled("s_a", "counted"));
    expect(unsaved()).toBe(true);
    decks.leave(compositionId);
    await time.advance(0);
    expect(server.saves).toHaveLength(1);
    expect(unsaved()).toBe(true);
    await time.advance(60_000);
    expect(titles(server.document)).toEqual(["counted", ""]);
    expect(unsaved()).toBe(false);
  });

  it("keeps a deck whose work the tab's storage refused until the analyst returns to it", async () => {
    const { controller, decks, kept, refuseStorage, server, time, unsaved } =
      await opened();
    refuseStorage(true);
    controller.change(titled("s_a", "mine"));
    server.saveElsewhere((document) =>
      deck(...document.slides.map((each) => ({ ...each, title: "theirs" }))),
    );
    decks.leave(compositionId);
    await time.advance(0);
    expect(kept()).toBeNull();
    expect(unsaved()).toBe(true);
    const again = decks.enter(compositionId);
    expect(again).toBe(controller);
    expect(
      again.getSnapshot().conflicts.map((each) => each.mine?.title),
    ).toEqual(["mine"]);
    again.keepMine("s_a");
    decks.leave(compositionId);
    await time.advance(0);
    expect(titles(server.document)).toEqual(["mine", "theirs"]);
    expect(unsaved()).toBe(false);
  });

  it("drops the work with the tab's records when the account signs out", async () => {
    const { controller, decks, kept, listeners, server, signOut, time } =
      await opened();
    server.faults.push("lose_before_commit");
    controller.change(titled("s_a", "dropped"));
    decks.leave(compositionId);
    await time.advance(0);
    signOut();
    await time.advance(60_000);
    expect(server.saves).toHaveLength(1);
    expect(kept()).toBeNull();
    expect(listeners.size).toBe(0);
  });

  it("lets a save already sent reach the server when the incident's authority retires, and sends nothing more", async () => {
    const { authorize, controller, decks, kept, listeners, server, time } =
      await opened();
    server.holdNextSave();
    controller.change(titled("s_a", "sent"));
    decks.leave(compositionId);
    const signal = vi.mocked(server.save).mock.calls[0]?.[3];
    authorize({ phase: "retired", role: null });
    expect(signal?.aborted).toBe(false);
    await time.advance(0);
    expect(server.saves).toHaveLength(1);
    expect(listeners.size).toBe(0);
    // Not answered here: a later view repeats it under the same transaction.
    expect(kept()?.inFlight?.client_txn_id).toBe(
      server.saves[0]?.client_txn_id,
    );
  });
});
