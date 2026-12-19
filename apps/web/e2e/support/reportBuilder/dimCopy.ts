import assert from "node:assert/strict";
import { readFlowchart } from "@cartulary/slide-kit";
import {
  reportBuilderBlockTestId,
  reportBuilderDrawingPartTestId,
  reportBuilderSlideTestId,
  reportBuilderTestId,
} from "@cartulary/ui-contracts";
import { expect, type Page } from "@playwright/test";
import { expectSaveState, slideOnCanvas } from "./builder";
import { readDeck, slideBlocks } from "./decks";

export async function copyAndDim(
  page: Page,
  incidentId: string,
  id: string,
  { selected, steps }: { selected: string; steps: number },
) {
  const original = (await readDeck(page, incidentId, id)).document.slides[0];
  assert(original);
  const map = slideBlocks(original).find((b) => b.block_id === "b_map");
  assert(map?.diagram);
  const chart = readFlowchart(map.diagram.mermaid);
  assert(chart.ok);
  const others = chart.chart.boxes
    .map((b) => b.id)
    .filter((key) => key !== selected);
  const canvas = slideOnCanvas(page);
  await expect(canvas).toHaveAttribute("data-slide-state", "drawn");
  await page
    .getByTestId(reportBuilderBlockTestId(map.block_id, "select"))
    .click();
  await page.getByTestId(reportBuilderTestId("drawing-edit")).click();
  await page
    .getByTestId(reportBuilderDrawingPartTestId(map.block_id, "box", selected))
    .click();
  await page
    .getByTestId(reportBuilderSlideTestId(original.slide_id, "select"))
    .click({ button: "right" });
  await page
    .getByRole("menuitem", { name: "Copy slide and dim the rest" })
    .click();
  await expectSaveState(page, "saved", 30_000);
  const slides = (await readDeck(page, incidentId, id)).document.slides;
  expect(slides).toHaveLength(2);
  expect(slides[0]).toEqual(original);
  const copy = slides[1];
  assert(copy);
  expect(copy.slide_id).not.toBe(original.slide_id);
  const blocks = slideBlocks(copy);
  expect(blocks).toHaveLength(slideBlocks(original).length);
  expect(blocks.map((b) => b.dimmed)).toEqual(
    slideBlocks(original).map((b) => b.block_id !== map.block_id),
  );
  const dimmed = blocks.find((b) => b.diagram)?.diagram;
  assert(dimmed);
  expect(dimmed.mermaid).toBe(map.diagram.mermaid);
  expect([...dimmed.dimmed_boxes].sort()).toEqual(others.sort());
  await expect(canvas).toHaveAttribute("data-slide-state", "drawn");
  await expect(canvas.locator(".block.dimmed")).toHaveCount(blocks.length - 1);
  // Inspect the last reveal. The passive SVG intentionally has no Mermaid
  // ids or classes. Compare the actual labels and painted paths.
  for (let i = 1; i < steps; i++)
    await page.getByTestId(reportBuilderTestId("step-next")).click();
  await expect(canvas).toHaveAttribute("data-slide-state", "drawn");
  const observed = await canvas.locator("svg.drawing").evaluate((svg) => {
    function opacity(element: Element | null): number {
      return element && element !== svg
        ? Number(element.getAttribute("opacity") ?? "1") *
            opacity(element.parentElement)
        : 1;
    }
    return {
      texts: [...svg.querySelectorAll("text")].map(
        (node) =>
          [node.textContent?.replace(/\s/g, ""), opacity(node)] as const,
      ),
      lines: [...svg.querySelectorAll('path[fill="none"]')].map(opacity),
    };
  });
  const text = observed.texts.map(([label]) => label).join("");
  for (const box of chart.chart.boxes)
    expect(text).toContain(box.label.replace(/\s/g, ""));
  const kept = chart.chart.boxes.find((box) => box.id === selected);
  assert(kept);
  expect(
    observed.texts
      .filter(([, alpha]) => alpha === 1)
      .map(([label]) => label)
      .join(""),
  ).toBe(
    (
      chart.chart.groups
        .filter((group) => group.boxes.includes(selected))
        .map((group) => group.title)
        .join("") + kept.label
    ).replace(/\s/g, ""),
  );
  expect(
    observed.texts.every(([, alpha]) => alpha === 1 || alpha === 0.4),
  ).toBe(true);
  expect(observed.lines).toEqual(chart.chart.arrows.map(() => 0.4));
}
