import type { DeckDocument } from "@cartulary/slide-kit";
import { describe, expect, it } from "vitest";
import {
  addSlide,
  deleteSlide,
  setSlideTitle,
  setTextMarkdown,
} from "./deckEdits";
import type { Draft } from "./deckMerge";
import {
  accepted,
  counterIds,
  deck,
  slide,
  text,
} from "./deckModelTestSupport";
import {
  emptyHistory,
  type History,
  historyDepth,
  recordChange,
  redo,
  sealHistory,
  typingPause,
  undo,
} from "./history";

const start: Draft = {
  title: "Deck",
  document: deck(slide("s_a", [text("b_a")]), slide("s_b", [text("b_b")])),
};
const typed = (draft: Draft, blockId: string, markdown: string): Draft => ({
  ...draft,
  document: accepted(setTextMarkdown(draft.document, blockId, markdown)),
});
const markdownOf = (document: DeckDocument, slideIndex: number) =>
  document.slides[slideIndex]?.rows[0]?.columns[0]?.blocks[0]?.text?.markdown;

/** Records each change as typing in `field` at the given times. */
function typing(
  field: string | null,
  times: readonly number[],
  blockId = "b_a",
): { history: History; draft: Draft } {
  let history = emptyHistory;
  let draft = start;
  times.forEach((at, index) => {
    const next = typed(draft, blockId, "x".repeat(index + 1));
    history = recordChange(history, draft, next, field, at);
    draft = next;
  });
  return { history, draft };
}

describe("undo and redo", () => {
  it("undoes a change and redoes it", () => {
    const { history, draft } = typing(null, [0]);
    const undone = undo(history, draft, counterIds());
    expect(undone?.ok && markdownOf(undone.draft.document, 0)).toBe("");
    if (!undone?.ok) return;
    const redone = redo(undone.history, undone.draft, counterIds());
    expect(redone?.ok && markdownOf(redone.draft.document, 0)).toBe("x");
    expect(
      redo(redone?.history ?? emptyHistory, draft, counterIds()),
    ).toBeNull();
  });

  it("covers the last 100 changes and forgets older ones", () => {
    const times = Array.from({ length: historyDepth + 5 }, (_, index) => index);
    let { history, draft } = typing(null, times);
    expect(history.past).toHaveLength(historyDepth);
    for (let step = 0; step < historyDepth; step += 1) {
      const result = undo(history, draft, counterIds());
      if (!result?.ok) throw new Error("undo refused");
      ({ history, draft } = result);
    }
    expect(markdownOf(draft.document, 0)).toBe("xxxxx");
    expect(undo(history, draft, counterIds())).toBeNull();
  });

  it("joins consecutive typing in one field into one step", () => {
    const { history, draft } = typing("block:b_a:markdown", [0, 500, 1_000]);
    expect(history.past).toHaveLength(1);
    const undone = undo(history, draft, counterIds());
    expect(undone?.ok && markdownOf(undone.draft.document, 0)).toBe("");
  });

  it("starts a new step after a pause longer than the typing pause", () => {
    const { history } = typing("block:b_a:markdown", [0, typingPause + 1]);
    expect(history.past).toHaveLength(2);
  });

  it("joins a change that follows the typing in its field to that step after any pause, and only while that step is the last", () => {
    const field = "block:b_a:markdown";
    const { history, draft } = typing(field, [0]);
    const next = typed(draft, "b_a", "left");
    const joined = recordChange(history, draft, next, field, 60_000, true);
    expect(joined.past).toHaveLength(1);
    const undone = undo(joined, next, counterIds());
    expect(undone?.ok && markdownOf(undone.draft.document, 0)).toBe("");
    expect(
      recordChange(history, draft, next, "block:b_b:markdown", 60_000, true)
        .past,
    ).toHaveLength(2);
    expect(
      recordChange(sealHistory(history), draft, next, field, 60_000, true).past,
    ).toHaveLength(2);
  });

  it("starts a new step when typing moves to another field", () => {
    let { history, draft } = typing("block:b_a:markdown", [0]);
    const next = typed(draft, "b_b", "y");
    history = recordChange(history, draft, next, "block:b_b:markdown", 10);
    draft = next;
    expect(history.past).toHaveLength(2);
  });

  it("starts a new step after the history is sealed", () => {
    const { history, draft } = typing("block:b_a:markdown", [0]);
    const next = typed(draft, "b_a", "xy");
    expect(
      recordChange(sealHistory(history), draft, next, "block:b_a:markdown", 10)
        .past,
    ).toHaveLength(2);
  });

  it("drops what could be redone when a new change is made", () => {
    const { history, draft } = typing(null, [0, 1]);
    const undone = undo(history, draft, counterIds());
    if (!undone?.ok) throw new Error("undo refused");
    const next = typed(undone.draft, "b_b", "new");
    expect(
      recordChange(undone.history, undone.draft, next, null, 2).future,
    ).toEqual([]);
  });

  it("undoes a rename of the deck", () => {
    const renamed = { ...start, title: "Renamed" };
    const history = recordChange(emptyHistory, start, renamed, "deck:title", 0);
    const undone = undo(history, renamed, counterIds());
    expect(undone?.ok && undone.draft.title).toBe("Deck");
  });

  it("undoes only this browser's step and keeps a slide someone else changed since", () => {
    const { history, draft } = typing(null, [0]);
    // A merge brought another analyst's change to s_b.
    const merged = typed(draft, "b_b", "theirs");
    const undone = undo(history, merged, counterIds());
    expect(undone?.ok).toBe(true);
    if (!undone?.ok) return;
    expect(markdownOf(undone.draft.document, 0)).toBe("");
    expect(markdownOf(undone.draft.document, 1)).toBe("theirs");
  });

  it("undoes an added slide and a deleted slide by slide", () => {
    const ids = counterIds();
    const added: Draft = {
      ...start,
      document: accepted(addSlide(start.document, 1, ids)),
    };
    const order = (draft: Draft | undefined) =>
      draft?.document.slides.map((each) => each.slide_id);
    const undoneAdd = undo(
      recordChange(emptyHistory, start, added, null, 0),
      added,
      ids,
    );
    expect(undoneAdd?.ok && order(undoneAdd.draft)).toEqual(["s_a", "s_b"]);
    const deleted: Draft = {
      ...start,
      document: accepted(deleteSlide(start.document, "s_a")),
    };
    const undoneDelete = undo(
      recordChange(emptyHistory, start, deleted, null, 0),
      deleted,
      ids,
    );
    expect(undoneDelete?.ok && order(undoneDelete.draft)).toEqual([
      "s_a",
      "s_b",
    ]);
  });

  it("refuses to undo a step on a slide someone else changed since, and drops that step", () => {
    let { history, draft } = typing(null, [0, 1]);
    const renamed = {
      ...draft,
      document: accepted(setSlideTitle(draft.document, "s_a", "theirs")),
    };
    const refused = undo(history, renamed, counterIds());
    expect(refused).toMatchObject({
      ok: false,
      refusal: { kind: "conflicted" },
    });
    history = refused?.history ?? emptyHistory;
    expect(history.past).toHaveLength(1);
    draft = renamed;
    expect(undo(history, draft, counterIds())?.ok).toBe(false);
  });
});
