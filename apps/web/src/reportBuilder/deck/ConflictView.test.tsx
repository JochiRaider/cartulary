import type { Slide } from "@cartulary/slide-kit";
import {
  reportBuilderSlideTestId,
  reportBuilderTestId,
} from "@cartulary/ui-contracts";
import { cleanup, render, screen, within } from "@testing-library/react";
import { afterEach, describe, expect, it, vi } from "vitest";

import { diagram, image, slide, text } from "../model/deckModelTestSupport";
import type { SlideViewContext } from "../view/slideViewContext";
import { ConflictView } from "./ConflictView";

vi.mock("../view/SlideView", () => ({
  SlideView: (props: { slide: Slide }) => (
    <div data-view-slide={props.slide.slide_id} />
  ),
}));

afterEach(cleanup);

const record = "50000000-0000-4000-8000-0000000000a1";

function renderConflict(mine: Slide | null, theirs: Slide | null) {
  render(
    <ConflictView
      context={{} as SlideViewContext}
      mine={mine}
      slideId="s_a"
      theirs={theirs}
      writable
      onKeepMine={() => {}}
      onKeepTheirs={() => {}}
    />,
  );
  return screen.getByTestId(reportBuilderTestId("conflict-view"));
}
const list = () =>
  screen.queryByTestId(reportBuilderTestId("conflict-differences"));
const runs = (name: string) =>
  within(list() as HTMLElement)
    .queryAllByRole("group", { name })
    .map((run) => run.textContent);

describe("conflict view", () => {
  it("lists under the two versions the title, the speaker notes and each differing block in slide order, with both texts and the words or Mermaid lines one version alone holds underlined and named for it", () => {
    const saved: Slide = {
      ...slide(
        "s_a",
        [
          text("b_same", "The same in both"),
          text("b_text", "Host WS-207 was isolated"),
        ],
        [diagram("b_map", "flowchart LR\n  A --> B\n  B --> C\n")],
      ),
      title: "What we saw",
      notes: "",
    };
    const mine: Slide = {
      ...slide(
        "s_a",
        [
          text("b_same", "The same in both"),
          text("b_text", "Host WS-215 was isolated at noon"),
        ],
        [diagram("b_map", "flowchart LR\n  A --> B\n  B --> D\n  D --> E\n")],
      ),
      title: "What we first saw",
      notes: "Say who called it in.",
    };
    const view = renderConflict(mine, saved);
    // The two versions still show side by side, one action each, and the
    // list follows them.
    const sides = within(view).getAllByRole("region", {
      name: /^(Your|Saved) version$/u,
    });
    expect(sides).toHaveLength(2);
    for (const side of sides) {
      expect(side.querySelector("[data-view-slide]")).not.toBeNull();
      expect(within(side).getAllByRole("button")).toHaveLength(1);
      expect(
        side.compareDocumentPosition(list() as HTMLElement) &
          Node.DOCUMENT_POSITION_FOLLOWING,
      ).toBeTruthy();
    }
    const differences = list() as HTMLElement;
    expect(within(view).getByRole("region", { name: "What differs" })).toBe(
      differences,
    );
    const items = within(differences).getAllByRole("listitem");
    expect(
      items.map((item) => within(item).getByRole("heading").textContent),
    ).toEqual([
      "Title",
      "Speaker notes",
      "Text block 2 in column 1 of row 1",
      "Diagram block 1 in column 2 of row 1",
    ]);
    // Each item shows both whole texts, each under its version's name; a
    // text that holds nothing says so.
    const sidesOf = (item: HTMLElement) =>
      Array.from(item.querySelectorAll(".rb-conflict-text")).map((side) => [
        side.firstElementChild?.textContent,
        side.lastElementChild?.textContent,
      ]);
    expect(items.map(sidesOf)).toEqual([
      [
        ["Your version", "What we first saw"],
        ["Saved version", "What we saw"],
      ],
      [
        ["Your version", "Say who called it in."],
        ["Saved version", "No notes"],
      ],
      [
        ["Your version", "Host WS-215 was isolated at noon"],
        ["Saved version", "Host WS-207 was isolated"],
      ],
      [
        ["Your version", "flowchart LR\n  A --> B\n  B --> D\n  D --> E\n"],
        ["Saved version", "flowchart LR\n  A --> B\n  B --> C\n"],
      ],
    ]);
    // Words of the title, the notes and the text block; lines of the diagram.
    expect(runs("Only in your version")).toEqual([
      "first",
      "Say who called it in.",
      "WS-215",
      "at noon",
      "  B --> D\n  D --> E",
    ]);
    expect(runs("Only in the saved version")).toEqual(["WS-207", "  B --> C"]);
    // Every mark is an underline, and Mermaid text is drawn as code.
    const marks = Array.from(differences.querySelectorAll(".rb-mark"));
    expect(marks).toHaveLength(7);
    for (const mark of marks)
      expect(mark.className).toBe("rb-mark rb-mark--underlined");
    expect(
      Array.from(differences.querySelectorAll(".rb-marked-text--mono")).map(
        (code) => code.textContent,
      ),
    ).toEqual([
      "flowchart LR\n  A --> B\n  B --> D\n  D --> E\n",
      "flowchart LR\n  A --> B\n  B --> C\n",
    ]);
  });

  it("names without marks a block that differs in another way or that one version alone holds, says when only the layout differs, and lists nothing when a version deleted the slide", () => {
    const saved = slide(
      "s_a",
      [text("b_text", "Same words"), image("b_shot", record)],
      [text("b_theirs", "Only saved")],
    );
    const mine = slide(
      "s_a",
      [
        text("b_mine", "Only mine"),
        {
          ...text("b_text", "Same words"),
          step: 2,
        },
        { ...image("b_shot", record), dimmed: true },
      ],
      [],
    );
    renderConflict(mine, saved);
    const differences = list() as HTMLElement;
    expect(
      within(differences)
        .getAllByRole("listitem")
        .map((item) => item.textContent),
    ).toEqual([
      "Text block 1 in column 1 of row 1, only in your version",
      "Text block 2 in column 1 of row 1",
      "Image block 3 in column 1 of row 1",
      "Text block 1 in column 2 of row 1, only in the saved version",
    ]);
    expect(differences.querySelector(".rb-mark")).toBeNull();
    expect(within(differences).queryAllByRole("group")).toEqual([]);
    cleanup();

    // The same content in another layout: the drawings show it.
    const one = slide("s_a", [text("b_1", "One"), text("b_2", "Two")]);
    renderConflict(
      {
        ...one,
        rows: [
          {
            height: null,
            columns: [
              { width: 6, blocks: [text("b_1", "One")] },
              { width: 6, blocks: [text("b_2", "Two")] },
            ],
          },
        ],
      },
      one,
    );
    expect(within(list() as HTMLElement).queryAllByRole("listitem")).toEqual(
      [],
    );
    expect(list()?.textContent).toBe(
      "What differsThe two versions hold the same title, notes and blocks. Their layout differs.",
    );
    cleanup();

    // A deleted side: its message, the other's drawing, both actions, no list.
    for (const [yours, theirs, message] of [
      [null, one, "You deleted this slide."],
      [one, null, "The saved deck deleted this slide."],
    ] as const) {
      const view = renderConflict(yours, theirs);
      expect(view.textContent).toContain(message);
      expect(view.querySelectorAll("[data-view-slide]")).toHaveLength(1);
      expect(
        screen.getByTestId(reportBuilderSlideTestId("s_a", "keep-mine")),
      ).toBeTruthy();
      expect(
        screen.getByTestId(reportBuilderSlideTestId("s_a", "keep-theirs")),
      ).toBeTruthy();
      expect(list()).toBeNull();
      expect(view.querySelector(".rb-mark")).toBeNull();
      cleanup();
    }
  });
});
