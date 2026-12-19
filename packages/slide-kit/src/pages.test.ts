import { readFile } from "node:fs/promises";

import { describe, expect, it } from "vitest";

import { readDeckDocument, type Slide } from "./document.ts";
import { deckPages, slideStepCount } from "./pages.ts";

async function deck(name: string) {
  const checked = readDeckDocument(
    await readFile(
      new URL(
        //cartulary:reads contracts/report-composition/fixtures
        `../../../contracts/report-composition/fixtures/${name}.v2.json`,
        import.meta.url,
      ),
      "utf8",
    ),
  );
  if (!checked.ok)
    throw new Error(
      `${name}: ${checked.details.code} ${checked.details.field}`,
    );
  return checked.deck;
}

const mark = (step: number) => ({
  kind: "box" as const,
  step,
  color: "red" as const,
  x: 0,
  y: 0,
  w: 10,
  h: 10,
  text: "",
});

describe("slide kit reveal steps", () => {
  it("count a slide's highest block, mark or reveal step plus one and give one page per step or per slide", async () => {
    const expected = {
      "before-after": { steps: [1, 2], slides: 2 },
      "full-map": { steps: [4], slides: 1 },
      "key-step": { steps: [2], slides: 1 },
      overlap: { steps: [2], slides: 1 },
      sequence: { steps: [2], slides: 1 },
      "text-only": { steps: [1], slides: 1 },
    };
    for (const [name, want] of Object.entries(expected)) {
      const document = await deck(name);
      expect(document.slides.map(slideStepCount)).toEqual(want.steps);
      const slides = deckPages(document, "slides");
      expect(slides).toHaveLength(want.slides);
      // A slide's page in slides mode shows its last step.
      expect(slides.map((page) => page.step)).toEqual(
        want.steps.map((count) => count - 1),
      );
      const steps = deckPages(document, "steps");
      expect(steps).toEqual(
        want.steps.flatMap((count, slideIndex) =>
          Array.from({ length: count }, (_, step) => ({ slideIndex, step })),
        ),
      );
    }
    // Each kind of step counts, gaps included: the highest is what matters.
    const slide = (blocks: unknown[]) =>
      ({
        slide_id: "s",
        title: "",
        notes: "",
        rows: [{ height: null, columns: [{ width: 12, blocks }] }],
      }) as unknown as Slide;
    const diagram = (body: object, step = 0) => ({
      block_id: "b_d",
      kind: "diagram",
      step,
      dimmed: false,
      height: null,
      sources: [],
      text: null,
      image: null,
      diagram: {
        mermaid: "",
        positions: [],
        reveals: [],
        dimmed_boxes: [],
        marks: [],
        ...body,
      },
    });
    const image = (marks: unknown[]) => ({
      block_id: "b_i",
      kind: "image",
      step: 0,
      dimmed: false,
      height: null,
      sources: [],
      text: null,
      diagram: null,
      image: { marks },
    });
    expect(slideStepCount(slide([diagram({})]))).toBe(1);
    expect(slideStepCount(slide([diagram({}, 3)]))).toBe(4);
    expect(slideStepCount(slide([diagram({ marks: [mark(5)] })]))).toBe(6);
    expect(
      slideStepCount(
        slide([diagram({ reveals: [{ step: 7, boxes: [], arrows: [] }] })]),
      ),
    ).toBe(8);
    expect(slideStepCount(slide([image([mark(2), mark(9)])]))).toBe(10);
  });
});
