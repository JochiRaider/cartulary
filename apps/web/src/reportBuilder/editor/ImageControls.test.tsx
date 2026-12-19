import type { Area, ImageBody } from "@cartulary/slide-kit";
import { reportBuilderTestId } from "@cartulary/ui-contracts";
import { act, cleanup, screen, waitFor, within } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { afterEach, describe, expect, it, vi } from "vitest";

import { deck, slide, text } from "../model/deckModelTestSupport";
import {
  imageBlock,
  previewClient,
  recordId,
  renderDrawer,
  viewReport,
} from "./blockDrawerTestSupport";

vi.mock("../view/SlideView", () => ({ SlideView: () => null }));

afterEach(cleanup);

type Crop = "crop-x" | "crop-y" | "crop-width" | "crop-height";
const field = (selector: Crop) =>
  screen.getByTestId(reportBuilderTestId(selector)) as HTMLInputElement;
const cropValues = () =>
  (["crop-x", "crop-y", "crop-width", "crop-height"] as const).map(
    (selector) => field(selector).value,
  );
const status = () =>
  within(screen.getByTestId(reportBuilderTestId("block-controls"))).getByRole(
    "status",
  );
const imageOf = (document: ReturnType<typeof deck>): ImageBody | undefined =>
  document.slides[0]?.rows[0]?.columns[0]?.blocks[0]?.image ?? undefined;

const drawImage = (
  image: Partial<ImageBody> = {},
  options: Partial<Parameters<typeof renderDrawer>[0]> = {},
) =>
  renderDrawer({
    document: deck(
      slide("s_a", [
        imageBlock("b_i", {
          file_sha256:
            "238c45b04b12147bfad07bd253b00e156bcecdfe98b9911ef583e52e2112ea29",
          ...image,
        }),
        text("b_t"),
      ]),
    ),
    slideId: "s_a",
    blockId: "b_i",
    previews: previewClient({ width: 800, height: 600 }),
    ...options,
  });

async function retype(input: HTMLElement, value: string) {
  const user = userEvent.setup();
  await user.clear(input);
  await user.type(input, value);
}

describe("image block controls", () => {
  it("names the evidence record and opens the screenshot picker to replace it", async () => {
    const user = userEvent.setup();
    const drawer = drawImage();
    expect(screen.getByText(recordId)).toBeTruthy();
    await user.click(screen.getByRole("button", { name: "Replace image" }));
    expect(drawer.onReplaceImage).toHaveBeenCalledWith("b_i");
  });

  it("saves alt text, caption and badge as they are typed", async () => {
    const user = userEvent.setup();
    const drawer = drawImage();
    await user.type(screen.getByLabelText("Alt text"), "Login page");
    await user.type(screen.getByLabelText("Caption"), "First sign-in");
    expect(imageOf(drawer.deck())).toMatchObject({
      alt: "Login page",
      caption: "First sign-in",
      badge: null,
    });
    expect(drawer.fields()).toContain("block:b_i:alt");
    expect(drawer.fields()).toContain("block:b_i:caption");
    await user.selectOptions(screen.getByLabelText("Badge color"), "Blue");
    await user.type(screen.getByLabelText("Badge"), "1");
    expect(imageOf(drawer.deck())?.badge).toEqual({
      label: "1",
      color: "blue",
    });
    await user.selectOptions(screen.getByLabelText("Badge color"), "Navy");
    expect(imageOf(drawer.deck())?.badge).toEqual({
      label: "1",
      color: "navy",
    });
    await user.clear(screen.getByLabelText("Badge"));
    expect(imageOf(drawer.deck())?.badge).toBeNull();
  });

  it("starts the crop from the whole stored image and keeps it on the image", async () => {
    const drawer = drawImage();
    await waitFor(() => expect(cropValues()).toEqual(["0", "0", "800", "600"]));
    await retype(field("crop-x"), "100");
    expect(imageOf(drawer.deck())?.crop).toEqual({
      x: 100,
      y: 0,
      w: 700,
      h: 600,
    });
    expect(cropValues()).toEqual(["100", "0", "700", "600"]);
    await retype(field("crop-height"), "9999");
    expect(imageOf(drawer.deck())?.crop).toEqual({
      x: 100,
      y: 0,
      w: 700,
      h: 600,
    });
    expect(field("crop-height").value).toBe("600");
    await retype(field("crop-height"), "250");
    expect(imageOf(drawer.deck())?.crop).toEqual({
      x: 100,
      y: 0,
      w: 700,
      h: 250,
    });
  });

  it("recovers the grid when the selected image is restored without reselection", async () => {
    const previews = previewClient({ width: 800, height: 600 });
    vi.mocked(previews.read).mockResolvedValueOnce({ kind: "temporary" });
    const drawer = drawImage({}, { previews });
    const retry = await screen.findByRole("button", {
      name: /Retry crop controls/,
    });
    expect(field("crop-width").max).toBe("");
    await userEvent.setup().click(retry);
    const images = drawer.services.slideView.images;
    await waitFor(() => expect(field("crop-width").value).toBe("800"));
    vi.mocked(previews.issue).mockImplementationOnce(
      previewClient({ width: 600, height: 400 }, "b".repeat(64)).issue,
    );
    await act(async () => {
      await images.currentFile(recordId);
    });
    expect(field("crop-width").max).toBe("");
    expect(field("crop-width").value).toBe("");
    await act(async () => {
      await images.currentFile(recordId);
    });
    await waitFor(() => expect(field("crop-width").max).toBe("800"));
    expect(field("crop-width").value).toBe("800");
    await act(async () =>
      images.withhold(recordId, "handle_not_found_or_revoked"),
    );
    expect(field("crop-width").max).toBe("");
    await act(async () => {
      await images.currentFile(recordId);
    });
    await waitFor(() => expect(field("crop-width").max).toBe("800"));
    await retype(field("crop-width"), "300");
    expect(imageOf(drawer.deck())?.crop?.w).toBe(300);
  });

  it("resets the crop to the whole image", async () => {
    const user = userEvent.setup();
    const drawer = drawImage({ crop: { x: 10, y: 20, w: 30, h: 40 } });
    expect(cropValues()).toEqual(["10", "20", "30", "40"]);
    await user.click(screen.getByTestId(reportBuilderTestId("crop-reset")));
    expect(imageOf(drawer.deck())?.crop).toBeNull();
    await waitFor(() => expect(cropValues()).toEqual(["0", "0", "800", "600"]));
  });

  it("takes whole numbers from 0 for the crop when the image's grid is unknown", async () => {
    const drawer = drawImage({}, { previews: previewClient(null) });
    expect(cropValues()).toEqual(["", "", "", ""]);
    await retype(field("crop-x"), "10");
    await retype(field("crop-y"), "20");
    await retype(field("crop-width"), "30");
    expect(imageOf(drawer.deck())?.crop).toBeNull();
    await retype(field("crop-height"), "40");
    expect(imageOf(drawer.deck())?.crop).toEqual({
      x: 10,
      y: 20,
      w: 30,
      h: 40,
    });
    await retype(field("crop-x"), "-3");
    expect(status().textContent).toBe("Pixel values are whole numbers from 0.");
    expect(imageOf(drawer.deck())?.crop).toEqual({
      x: 10,
      y: 20,
      w: 30,
      h: 40,
    });
    await retype(field("crop-width"), "0");
    expect(status().textContent).toBe(
      "A crop has whole-pixel edges and a positive size.",
    );
    const user = userEvent.setup();
    await user.click(screen.getByTestId(reportBuilderTestId("crop-reset")));
    expect(imageOf(drawer.deck())?.crop).toBeNull();
    expect(cropValues()).toEqual(["", "", "", ""]);
  });

  it("adds, edits and removes covers", async () => {
    const user = userEvent.setup();
    const drawer = drawImage({ crop: { x: 40, y: 30, w: 400, h: 300 } });
    await user.click(screen.getByRole("button", { name: "Add cover" }));
    expect(imageOf(drawer.deck())?.covers).toEqual([
      { x: 40, y: 30, w: 100, h: 100 },
    ]);
    await user.click(screen.getByRole("button", { name: "Add cover" }));
    const second = screen.getByRole("group", { name: "Cover 2" });
    await retype(within(second).getByLabelText("X"), "5");
    await retype(within(second).getByLabelText("Width"), "20");
    expect(imageOf(drawer.deck())?.covers).toEqual([
      { x: 40, y: 30, w: 100, h: 100 },
      { x: 5, y: 30, w: 20, h: 100 },
    ]);
    await user.click(screen.getByRole("button", { name: "Remove cover 1" }));
    expect(imageOf(drawer.deck())?.covers).toEqual([
      { x: 5, y: 30, w: 20, h: 100 },
    ]);
    expect(
      within(screen.getByRole("group", { name: "Cover 1" })).getByLabelText(
        "X",
      ),
    ).toHaveProperty("value", "5");
    expect(screen.queryByRole("group", { name: "Cover 2" })).toBeNull();
  });

  it("holds at most 50 covers", async () => {
    const user = userEvent.setup();
    const covers: Area[] = Array.from({ length: 50 }, (_, index) => ({
      x: index,
      y: 0,
      w: 1,
      h: 1,
    }));
    const drawer = drawImage({ covers });
    expect(screen.getAllByRole("group", { name: /^Cover \d+$/ })).toHaveLength(
      50,
    );
    await user.click(screen.getByRole("button", { name: "Add cover" }));
    expect(status().textContent).toBe("An image holds at most 50 covers.");
    expect(imageOf(drawer.deck())?.covers).toHaveLength(50);
  });

  it("shows Evidence's reason in place of a withheld picture", () => {
    drawImage(
      {},
      {
        report: viewReport({
          images: {
            b_i: { state: "withheld", reason: "evidence_quarantined" },
          },
        }),
      },
    );
    expect(
      screen.getByText("Image withheld. The evidence is quarantined."),
    ).toBeTruthy();
    expect(screen.queryByRole("img")).toBeNull();
  });

  it("offers Use the new file for a picture withheld because its file was replaced, which keeps the crop and covers and names the new file", async () => {
    const user = userEvent.setup();
    const replaced = "c".repeat(64);
    const crop = { x: 10, y: 20, w: 300, h: 200 };
    const covers = [{ x: 30, y: 40, w: 50, h: 60 }];
    const drawer = drawImage(
      { crop, covers },
      {
        previews: previewClient({ width: 500, height: 400 }, replaced),
        report: viewReport({
          images: {
            b_i: {
              state: "withheld",
              reason: "file_changed",
              fileSha256: replaced,
            },
          },
        }),
      },
    );
    expect(
      screen.getByText(
        "Image withheld. The evidence file was replaced after this image's crop, covers and marks were set.",
      ),
    ).toBeTruthy();
    const before = imageOf(drawer.deck());
    vi.mocked(drawer.services.previews.issue).mockImplementationOnce(
      previewClient({ width: 500, height: 400 }, "d".repeat(64)).issue,
    );
    await user.click(
      screen.getByTestId(reportBuilderTestId("image-use-new-file")),
    );
    expect(imageOf(drawer.deck())).toEqual(before);
    await user.click(
      screen.getByTestId(reportBuilderTestId("image-use-new-file")),
    );
    expect(imageOf(drawer.deck())).toEqual({
      ...before,
      file_sha256: replaced,
      crop,
      covers,
    });
    expect(drawer.announce).toHaveBeenCalledWith(
      "Showing the new file under the same crop and covers",
      "polite",
    );
    cleanup();

    drawImage(
      {},
      {
        report: viewReport({
          images: { b_i: { state: "withheld", reason: "blob_missing" } },
        }),
      },
    );
    expect(
      screen.queryByTestId(reportBuilderTestId("image-use-new-file")),
    ).toBeNull();
  });
});
