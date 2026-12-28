import { afterEach, describe, expect, it, vi } from "vitest";
import {
  browserSessionStorage,
  clearBuilderRecovery,
  holdsUnsavedDecks,
  registerOpenDecks,
} from "../recoveryStorage";
import {
  accountId,
  compositionId,
  deck,
  incidentId,
  memoryStorage,
  slide,
  text,
} from "./deckModelTestSupport";
import {
  type RecoveryRecord,
  readRecovery,
  recoveryKey,
  removeRecovery,
  writeRecovery,
} from "./recovery";

const key = recoveryKey(accountId, incidentId, compositionId);
const record: RecoveryRecord = {
  baseVersion: 4,
  base: { title: "Deck", document: deck(slide("s_a", [text("b_a")])) },
  local: {
    title: "Renamed",
    document: deck(slide("s_a", [text("b_a", "typed")])),
  },
  conflicts: [
    { slideId: "s_b", mine: slide("s_b"), position: 1 },
    { slideId: "s_c", mine: null, position: 0 },
  ],
  titleConflict: "Mine",
  inFlight: {
    client_txn_id: "report-builder-save-1",
    base_draft_version: 4,
    title: "Renamed",
    document: deck(slide("s_a", [text("b_a", "typ")])),
  },
};

afterEach(() => vi.unstubAllGlobals());

describe("recovery in the tab's session storage", () => {
  it("keys a record by account, incident and deck", () => {
    expect(key).toBe(
      `cartulary.report-builder.v1:${accountId}:${incidentId}:${compositionId}`,
    );
  });

  it("reads back what it wrote, including an unanswered save", () => {
    const { storage } = memoryStorage();
    expect(writeRecovery(storage, key, record)).toBe(true);
    expect(readRecovery(storage, key)).toEqual(record);
  });

  it("restores nothing for another account", () => {
    const { storage } = memoryStorage();
    writeRecovery(storage, key, record);
    expect(
      readRecovery(
        storage,
        recoveryKey(
          "40000000-0000-4000-8000-000000000009",
          incidentId,
          compositionId,
        ),
      ),
    ).toBeNull();
  });

  it("removes and ignores a record that does not hold up", () => {
    const valid = JSON.parse(
      (() => {
        const { storage, entries } = memoryStorage();
        writeRecovery(storage, key, record);
        return entries.get(key) as string;
      })(),
    );
    const broken = [
      "{",
      JSON.stringify({ ...valid, base_version: 0 }),
      JSON.stringify({
        ...valid,
        local: { ...valid.local, document: { schema_id: "x", slides: [] } },
      }),
      // Work kept before the deck document gained a member: a block
      // without `dimmed` (Report Composition 2.3.0).
      JSON.stringify(valid).replace('"dimmed":false,', ""),
      JSON.stringify({ ...valid, base: { ...valid.base, title: "a\nb" } }),
      JSON.stringify({ ...valid, title_conflict: "a\nb" }),
      JSON.stringify({ ...valid, title_conflict: undefined }),
      JSON.stringify({
        ...valid,
        in_flight: { ...valid.in_flight, client_txn_id: "" },
      }),
      JSON.stringify({
        ...valid,
        in_flight: { client_txn_id: "x", base_draft_version: 4 },
      }),
      JSON.stringify({
        ...valid,
        conflicts: [{ slide_id: "bad id", mine: null, position: 0 }],
      }),
      JSON.stringify({
        ...valid,
        conflicts: [
          { slide_id: "s_b", mine: { slide_id: "s_b" }, position: 0 },
        ],
      }),
    ];
    for (const text of broken) {
      const { storage, entries } = memoryStorage();
      entries.set(key, text);
      expect(readRecovery(storage, key)).toBeNull();
      expect(entries.has(key)).toBe(false);
    }
  });

  it("reports when storage refuses a record, so work is kept only in the page", () => {
    const { storage, state } = memoryStorage();
    state.refuseWrites = true;
    expect(writeRecovery(storage, key, record)).toBe(false);
    expect(writeRecovery(null, key, record)).toBe(false);
    expect(readRecovery(null, key)).toBeNull();
  });

  it("removes one deck's record once it is saved", () => {
    const { storage, entries } = memoryStorage();
    const other = recoveryKey(accountId, incidentId, "other");
    writeRecovery(storage, key, record);
    writeRecovery(storage, other, record);
    removeRecovery(storage, key);
    expect([...entries.keys()]).toEqual([other]);
  });

  it("removes every builder record and nothing else on sign-out", () => {
    const { storage, entries } = memoryStorage();
    entries.set("cartulary.other", "kept");
    writeRecovery(storage, key, record);
    writeRecovery(storage, recoveryKey("another-account", "i", "d"), record);
    clearBuilderRecovery(storage);
    expect([...entries.keys()]).toEqual(["cartulary.other"]);
  });

  it("counts work as unsaved while a record keeps it, or while an open deck holds what storage refused", () => {
    const { storage, entries } = memoryStorage();
    entries.set("cartulary.other", "kept");
    expect(holdsUnsavedDecks(storage)).toBe(false);
    expect(holdsUnsavedDecks(null)).toBe(false);
    writeRecovery(storage, key, record);
    expect(holdsUnsavedDecks(storage)).toBe(true);
    removeRecovery(storage, key);
    expect(holdsUnsavedDecks(storage)).toBe(false);
    let refused = true;
    const remove = registerOpenDecks({
      drop: () => {},
      onlyInPage: () => refused,
    });
    expect(holdsUnsavedDecks(null)).toBe(true);
    refused = false;
    expect(holdsUnsavedDecks(null)).toBe(false);
    refused = true;
    remove();
    expect(holdsUnsavedDecks(null)).toBe(false);
  });

  it("uses the window's session storage, or none when the browser refuses it", () => {
    expect(browserSessionStorage()).toBeNull();
    const { storage } = memoryStorage();
    vi.stubGlobal("window", { sessionStorage: storage });
    expect(browserSessionStorage()).toBe(storage);
    vi.stubGlobal("window", {
      get sessionStorage() {
        throw new DOMException("Denied", "SecurityError");
      },
    });
    expect(browserSessionStorage()).toBeNull();
  });
});
