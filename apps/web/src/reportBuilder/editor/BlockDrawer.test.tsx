import { reportBuilderTestId } from "@cartulary/ui-contracts";
import { cleanup, screen, within } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { afterEach, describe, expect, it, vi } from "vitest";

import type { RecordChange } from "../deck/recordChecks";
import { deck, slide, text } from "../model/deckModelTestSupport";
import {
  diagramBlock,
  imageBlock,
  renderDrawer,
} from "./blockDrawerTestSupport";

vi.mock("../view/SlideView", () => ({ SlideView: () => null }));

afterEach(cleanup);

const controls = () =>
  screen.getByTestId(reportBuilderTestId("block-controls"));
const status = () => within(controls()).getByRole("status");
const blockOf = (document: ReturnType<typeof deck>, index = 0) =>
  document.slides[0]?.rows[0]?.columns[0]?.blocks[index];

describe("block drawer", () => {
  it("gives an editor a text block's text size, leaving its kind to the drawer heading and its place, height and Delete to the canvas", async () => {
    const user = userEvent.setup();
    const drawer = renderDrawer({
      document: deck(slide("s_a", [text("b_t", "Notes")])),
      slideId: "s_a",
      blockId: "b_t",
    });
    expect(within(controls()).queryByText("Text block")).toBeNull();
    await user.selectOptions(screen.getByLabelText("Text size"), "large");
    expect(blockOf(drawer.deck())?.text?.size).toBe("large");
    expect(screen.queryByRole("combobox", { name: "Height" })).toBeNull();
    expect(screen.queryByRole("button", { name: "Delete block" })).toBeNull();
    // The Markdown is edited in place on the canvas, not here.
    expect(within(controls()).queryByRole("textbox")).toBeNull();
  });

  it("gives an editor each kind's own controls, and says when the block has left the slide", async () => {
    renderDrawer({
      document: deck(slide("s_a", [diagramBlock("b_d")])),
      slideId: "s_a",
      blockId: "b_d",
    });
    expect(within(controls()).queryByText("Diagram block")).toBeNull();
    expect(
      screen.getByTestId(reportBuilderTestId("diagram-editor")),
    ).toBeTruthy();
    expect(await screen.findByLabelText("Mermaid text")).toBeTruthy();
    expect(screen.queryByLabelText("Text size")).toBeNull();
    cleanup();
    renderDrawer({
      document: deck(slide("s_a", [imageBlock("b_i")])),
      slideId: "s_a",
      blockId: "b_i",
    });
    expect(within(controls()).queryByText("Image block")).toBeNull();
    for (const name of ["Alt text", "Caption", "Badge"])
      expect(screen.getByLabelText(name)).toBeTruthy();
    expect(screen.getByTestId(reportBuilderTestId("crop-x"))).toBeTruthy();
    expect(screen.getByRole("button", { name: "Replace image" })).toBeTruthy();
    expect(screen.queryByRole("combobox", { name: "Height" })).toBeNull();
    cleanup();
    renderDrawer({
      document: deck(slide("s_a", [text("b_u")])),
      slideId: "s_a",
      blockId: "b_t",
    });
    expect(
      within(controls()).getByText("This block is no longer on this slide."),
    ).toBeTruthy();
  });

  it("shows a refused edit's message in a polite status line until a change goes through", async () => {
    const user = userEvent.setup();
    renderDrawer({
      document: deck(slide("s_a", [text("b_t")])),
      slideId: "s_a",
      blockId: "b_t",
      refusal: {
        kind: "conflicted",
        message: "Pick a version of this slide first.",
      },
    });
    await user.selectOptions(screen.getByLabelText("Text size"), "small");
    expect(status().textContent).toBe("Pick a version of this slide first.");
    cleanup();
    const drawer = renderDrawer({
      document: deck(slide("s_a", [imageBlock("b_i")])),
      slideId: "s_a",
      blockId: "b_i",
    });
    await user.type(screen.getByLabelText("Badge"), "12345678901234567");
    expect(status().textContent).toBe(
      "A badge label holds at most 16 characters.",
    );
    expect(blockOf(drawer.deck())?.image?.badge?.label).toBe(
      "1234567890123456",
    );
    await user.type(screen.getByLabelText("Caption"), "Login");
    expect(status().textContent).toBe("");
  });

  it("shows above the block's controls what Update would change for each changed record that offers it: the whole text now with removed words struck through and named Removed, the whole text after with added words underlined and named Added, and Update and Keep mine", async () => {
    const user = userEvent.setup();
    const host = "60000000-0000-4000-8000-0000000000f1";
    const event = "60000000-0000-4000-8000-0000000000f2";
    const note = "60000000-0000-4000-8000-0000000000f3";
    const changes: readonly RecordChange[] = [
      {
        recordId: host,
        kind: "host",
        name: "WS-215",
        updates: [
          {
            place: "text",
            now: "Host WS-207 was isolated\nat noon",
            next: "Host WS-215 was isolated\nat noon by the SOC",
          },
        ],
      },
      // Two labels of one drawing, and a record that offers no Update.
      {
        recordId: event,
        kind: "event",
        name: "Password spraying",
        updates: [
          {
            place: "label",
            now: "Password sprayed",
            next: "Password spraying",
          },
          { place: "label", now: "", next: "Password spraying" },
        ],
      },
      { recordId: note, kind: "note", name: null, updates: [] },
    ];
    const onRecordChoice = vi.fn();
    renderDrawer({
      document: deck(slide("s_a", [text("b_t", "Host WS-207")])),
      slideId: "s_a",
      blockId: "b_t",
      changes,
      onRecordChoice,
    });
    const comparison = screen.getByTestId(
      reportBuilderTestId("changed-comparison"),
    );
    // Above the block's own controls, under the state's name.
    expect(
      comparison.compareDocumentPosition(screen.getByLabelText("Text size")) &
        Node.DOCUMENT_POSITION_FOLLOWING,
    ).toBeTruthy();
    expect(
      within(comparison)
        .getAllByRole("heading")
        .map((heading) => [heading.tagName, heading.textContent]),
    ).toEqual([
      ["H3", "Changed in the incident"],
      ["H4", "Host “WS-215”"],
      ["H4", "Event “Password spraying”"],
    ]);
    const records = within(comparison).getAllByRole("region");
    expect(
      records.map((record) => record.getAttribute("aria-labelledby")),
    ).toEqual(
      within(comparison)
        .getAllByRole("heading", { level: 4 })
        .map((heading) => heading.id),
    );
    const [hostRecord, eventRecord] = records as [HTMLElement, HTMLElement];
    const texts = (record: HTMLElement) =>
      Array.from(record.querySelectorAll(".rb-comparison-text")).map((side) => [
        side.firstElementChild?.textContent,
        side.lastElementChild?.textContent,
      ]);
    // Each side is the whole text, as stored.
    expect(texts(hostRecord)).toEqual([
      ["On the slide now", "Host WS-207 was isolated\nat noon"],
      ["After Update", "Host WS-215 was isolated\nat noon by the SOC"],
    ]);
    const runs = (record: HTMLElement, name: string) =>
      within(record)
        .queryAllByRole("group", { name })
        .map((run) => [run.textContent, run.className]);
    expect(runs(hostRecord, "Removed")).toEqual([
      ["WS-207", "rb-mark rb-mark--struck"],
    ]);
    expect(runs(hostRecord, "Added")).toEqual([
      ["WS-215", "rb-mark rb-mark--underlined"],
      ["by the SOC", "rb-mark rb-mark--underlined"],
    ]);
    // Nothing else of either text is marked.
    expect(hostRecord.querySelectorAll(".rb-mark")).toHaveLength(3);
    // A label says it is one, and a label that holds nothing says so.
    expect(texts(eventRecord)).toEqual([
      ["Label now", "Password sprayed"],
      ["After Update", "Password spraying"],
      ["Label now", "No text"],
      ["After Update", "Password spraying"],
    ]);
    expect(runs(eventRecord, "Removed")).toEqual([
      ["sprayed", "rb-mark rb-mark--struck"],
    ]);
    expect(runs(eventRecord, "Added").map(([run]) => run)).toEqual([
      "spraying",
      "Password spraying",
    ]);
    // Each record's two actions, described by the record they act on.
    for (const [record, recordId] of [
      [hostRecord, host],
      [eventRecord, event],
    ] as const) {
      const buttons = within(record).getAllByRole("button");
      expect(buttons.map((button) => button.textContent)).toEqual([
        "Update",
        "Keep mine",
      ]);
      for (const button of buttons)
        expect(button.getAttribute("aria-describedby")).toBe(
          record.getAttribute("aria-labelledby"),
        );
      await user.click(buttons[0] as HTMLElement);
      expect(onRecordChoice).toHaveBeenLastCalledWith(recordId, "update");
      await user.click(buttons[1] as HTMLElement);
      expect(onRecordChoice).toHaveBeenLastCalledWith(recordId, "keep");
    }
    expect(onRecordChoice).toHaveBeenCalledTimes(4);
    cleanup();

    // Without a record that offers Update there is nothing to compare.
    renderDrawer({
      document: deck(slide("s_a", [text("b_t", "Host WS-207")])),
      slideId: "s_a",
      blockId: "b_t",
      changes: changes.slice(2),
      onRecordChoice,
    });
    expect(
      screen.queryByTestId(reportBuilderTestId("changed-comparison")),
    ).toBeNull();
    expect(screen.getByLabelText("Text size")).toBeTruthy();
  });
});
