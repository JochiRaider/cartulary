import { reportBuilderTestId } from "@cartulary/ui-contracts";
import { cleanup, screen, within } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { afterEach, describe, expect, it, vi } from "vitest";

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
});
