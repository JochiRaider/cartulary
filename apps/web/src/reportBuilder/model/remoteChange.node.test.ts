import { describe, expect, it } from "vitest";
import { compositionId } from "./deckModelTestSupport";
import { type DeckResourceChange, deckChangeAction } from "./remoteChange";

const change = (
  changeKind: DeckResourceChange["changeKind"],
  reasonCode: string,
  resourceId = compositionId,
): DeckResourceChange => ({ changeKind, reasonCode, resourceId });

describe("announced deck changes", () => {
  it("reloads the deck on created, saved and renamed when nothing local waits", () => {
    for (const reason of ["created", "saved", "renamed"])
      expect(
        deckChangeAction(change("invalidate", reason), compositionId, false),
      ).toEqual({ kind: "reload" });
  });

  it("leaves the merge to the next save when local work waits", () => {
    for (const reason of ["saved", "renamed"])
      expect(
        deckChangeAction(change("invalidate", reason), compositionId, true),
      ).toEqual({ kind: "merge_on_save" });
  });

  it("reloads the export list on exports_changed", () => {
    expect(
      deckChangeAction(
        change("invalidate", "exports_changed"),
        compositionId,
        true,
      ),
    ).toEqual({ kind: "reload_exports" });
  });

  it("marks the deck retired on a soft_deleted removal", () => {
    expect(
      deckChangeAction(change("remove", "soft_deleted"), compositionId, true),
    ).toEqual({ kind: "retired" });
  });

  it("conceals the deck on an authorization_lost removal", () => {
    expect(
      deckChangeAction(
        change("remove", "authorization_lost"),
        compositionId,
        true,
      ),
    ).toEqual({ kind: "conceal" });
  });

  it("treats a later additive reason as an invalidation", () => {
    expect(
      deckChangeAction(
        change("invalidate", "future_reason"),
        compositionId,
        false,
      ),
    ).toEqual({ kind: "reload" });
  });

  it("ignores changes of other decks", () => {
    expect(
      deckChangeAction(
        change("remove", "authorization_lost", "another-deck"),
        compositionId,
        true,
      ),
    ).toEqual({ kind: "ignore" });
  });
});
