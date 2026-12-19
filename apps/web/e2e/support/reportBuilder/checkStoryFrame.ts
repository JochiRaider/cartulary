import assert from "node:assert/strict";
import { type DiagramBody, readFlowchart } from "@cartulary/slide-kit";
import { expect, type Locator } from "@playwright/test";
import { type DeckDocument, slideBlocks } from "./decks";

// A placed arrow also waits for both endpoints, including the initial beacon connection.
function visibleMap(diagram: DiagramBody, step: number) {
  const parsed = readFlowchart(diagram.mermaid);
  assert(parsed.ok);
  const { boxes, arrows, groups } = parsed.chart;
  const later = diagram.reveals.filter((entry) => entry.step > step);
  const hidden = new Set(later.flatMap((entry) => entry.boxes));
  const deferred = new Set(later.flatMap((entry) => entry.arrows));
  const visible = boxes.filter((box) => !hidden.has(box.id));
  const labels = [
    ...visible.map((box) => box.label),
    ...groups.map((group) => group.title),
    ...arrows
      .filter(
        (edge) =>
          !hidden.has(edge.from) &&
          !hidden.has(edge.to) &&
          !deferred.has(edge.id ?? ""),
      )
      .map((edge) => edge.label)
      .filter((label) => label.trim()),
  ];
  const placed = diagram.positions.filter(({ box }) => !hidden.has(box));
  return { labels, nodes: placed.map(({ box }) => box) };
}

// Measure the presentation at each reveal, including slides with more than one drawing.
export async function checkStoryFrame(
  frame: Locator,
  slide: DeckDocument["slides"][number],
  focus: string,
  step: number,
) {
  const blocks = slideBlocks(slide);
  const context = `${slide.slide_id} step ${step + 1}`;
  const observed = await frame.evaluate(
    (root, { positions, focus }) => {
      const visible = (el: Element) =>
        el.checkVisibility({ visibilityProperty: true });
      const parts: Element[] = [];
      const errors: string[] = [];
      const bounds = root.getBoundingClientRect();
      const contains = (a: DOMRect, b: DOMRect) =>
        a.left <= b.left &&
        b.right <= a.right &&
        a.top <= b.top &&
        b.bottom <= a.bottom;
      const blocks = [...root.querySelectorAll(".block")].map((block, i) => {
        const svg = block.querySelector("svg.drawing");
        // Passive SVG strips IDs. Placed nodes retain their center transforms.
        const nodes = new Map<string, Element>();
        for (const { box, x, y } of positions[i] ?? []) {
          const node = svg?.querySelector(
            `g[transform="translate(${x}, ${y})"]`,
          );
          if (node && visible(node)) nodes.set(box, node);
        }
        const text = [...block.querySelectorAll("svg.drawing text")].filter(
          (t) => t.textContent?.trim() && visible(t),
        );
        const boxes = [...nodes.values()];
        parts.push(
          ...text.filter((t) => !boxes.some((box) => box.contains(t))),
        );
        const mark = block.querySelector(".diagram .marks rect");
        if (mark && visible(mark)) {
          const station = nodes.get(focus);
          if (
            !station ||
            !contains(
              mark.getBoundingClientRect(),
              station.getBoundingClientRect(),
            )
          )
            errors.push("Highlight misses " + focus);
          // Check the outline in place of the node it intentionally surrounds.
          if (station) boxes[boxes.indexOf(station)] = mark;
        }
        parts.push(...boxes);
        return {
          visible: visible(block),
          nodes: [...nodes.keys()],
          labels: text.map((t) => t.textContent ?? ""),
          outlines: [...block.querySelectorAll(".marks rect")].filter(visible)
            .length,
          arrows: [...block.querySelectorAll(".marks polygon")].filter(visible)
            .length,
          callouts: [...block.querySelectorAll(".label")]
            .filter(visible)
            .map((t) => t.textContent),
        };
      });
      // Image annotations intentionally overlay the evidence. Diagram arrowheads
      // should clear the text, including the labels between timeline bars.
      parts.push(
        ...[
          ...root.querySelectorAll(
            ".title, .item, .seg, .swatch, .text p:not(:has(.swatch)), .text pre, .image img, .image .badge, .caption, .label, .diagram .marks polygon",
          ),
        ].filter(visible),
      );
      const measured = parts.map((part) => ({
        name:
          part.textContent?.trim() ||
          (part.matches("polygon") ? "arrowhead" : part.tagName),
        rect: part.getBoundingClientRect(),
      }));
      for (const [i, { name, rect }] of measured.entries()) {
        if (!contains(bounds, rect)) errors.push("Clipped: " + name);
        for (const other of measured.slice(i + 1)) {
          const b = other.rect;
          if (
            rect.left < b.right &&
            b.left < rect.right &&
            rect.top < b.bottom &&
            b.top < rect.bottom
          )
            errors.push(name + " overlaps " + other.name);
        }
      }
      return { blocks, errors };
    },
    { positions: blocks.map((b) => b.diagram?.positions), focus },
  );
  expect(observed.errors, context).toEqual([]);
  expect(observed.blocks, context).toHaveLength(blocks.length);
  const compact = (s: string) => s.replace(/\s/g, "");
  for (const [i, block] of blocks.entries()) {
    const actual = observed.blocks[i];
    assert(actual);
    const revealed = block.step <= step;
    const marks = (block.image?.marks ?? block.diagram?.marks ?? []).filter(
      (m) => revealed && m.step <= step,
    );
    expect(actual, `${context} ${block.block_id}`).toMatchObject({
      visible: revealed,
      outlines: marks.filter((m) => m.kind === "box").length,
      arrows: marks.filter((m) => m.kind === "arrow").length,
      callouts: marks.filter((m) => m.kind === "label").map((m) => m.text),
    });
    if (revealed && block.diagram?.positions.length) {
      const expected = visibleMap(block.diagram, step);
      expect(actual.nodes.sort(), context).toEqual(expected.nodes.sort());
      expect(actual.labels.map(compact).sort(), context).toEqual(
        expected.labels.map(compact).sort(),
      );
    }
  }
}
