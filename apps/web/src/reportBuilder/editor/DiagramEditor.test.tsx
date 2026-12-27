import type { DiagramBlock, Slide } from "@cartulary/slide-kit";
import { reportBuilderTestId } from "@cartulary/ui-contracts";
import { cleanup, screen, within } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { afterEach, describe, expect, it, vi } from "vitest";

import { deck, slide, text } from "../model/deckModelTestSupport";
import {
  diagramDrawKey,
  type SlideViewReport,
} from "../view/slideViewController";
import {
  diagramBlock,
  renderDrawer,
  unparsableAt,
  viewReport,
} from "./blockDrawerTestSupport";
import {
  diagramLineMarks,
  diagramTextField,
  pasteDiagramText,
  typeDiagramText,
} from "./diagramText/diagramTextTestSupport";

type ViewProps = {
  readonly slide: Slide;
  readonly step: number;
  readonly onReport?: (report: SlideViewReport) => void;
};
const views = vi.hoisted(() => ({ props: [] as ViewProps[] }));
vi.mock("../view/SlideView", () => ({
  SlideView: (props: ViewProps) => {
    views.props.push(props);
    return null;
  },
}));

afterEach(() => {
  cleanup();
  views.props = [];
});

const byTestId = (selector: Parameters<typeof reportBuilderTestId>[0]) =>
  screen.getByTestId(reportBuilderTestId(selector));
const queryByTestId = (selector: Parameters<typeof reportBuilderTestId>[0]) =>
  screen.queryByTestId(reportBuilderTestId(selector));
const mermaidOf = (document: ReturnType<typeof deck>, blockId = "b_d") => {
  for (const current of document.slides)
    for (const row of current.rows)
      for (const column of row.columns)
        for (const block of column.blocks)
          if (block.block_id === blockId) return block.diagram?.mermaid;
  return undefined;
};

const twoBlocks = () =>
  deck(
    {
      ...slide("s_a", [text("b_t", "Context"), diagramBlock("b_d")]),
      title: "Lateral movement",
    },
    slide("s_b", [text("b_u")]),
  );

describe("diagram editor", () => {
  it("saves every input through setDiagramMermaid as one undo step and draws nothing of its own beside the text", async () => {
    const user = userEvent.setup();
    const drawer = renderDrawer({
      document: deck(slide("s_a", [diagramBlock("b_d", "flowchart LR\n")])),
      slideId: "s_a",
      blockId: "b_d",
    });
    const field = await diagramTextField();
    expect(
      within(byTestId("diagram-editor")).getByLabelText("Mermaid text"),
    ).toBe(field);
    await typeDiagramText(user, field, "  A --> B");
    expect(drawer.change).toHaveBeenCalledTimes(9);
    // The typed field of setDiagramMermaid, which joins one undo step.
    expect(new Set(drawer.fields())).toEqual(new Set(["block:b_d:mermaid"]));
    expect(mermaidOf(drawer.deck())).toBe("flowchart LR\n  A --> B");
    // The slide on the canvas is the drawing; the drawer draws no copy.
    expect(views.props).toEqual([]);
  });

  it("shows the error's line by the text, keeps saving, and announces each new error once", async () => {
    const user = userEvent.setup();
    const drawer = renderDrawer({
      document: deck(slide("s_a", [diagramBlock("b_d")])),
      slideId: "s_a",
      blockId: "b_d",
    });
    const field = await diagramTextField();
    drawer.setReport(viewReport({ diagrams: { b_d: unparsableAt(3) } }));
    expect(byTestId("diagram-error").textContent).toBe(
      "Diagram not drawn. Line 3 does not parse.",
    );
    expect(field.getAttribute("aria-describedby")).toBe(
      byTestId("diagram-error").id,
    );
    expect(drawer.announce).toHaveBeenCalledTimes(1);
    expect(drawer.announce).toHaveBeenLastCalledWith(
      "Diagram not drawn, line 3",
      "polite",
    );
    await typeDiagramText(user, field, " C");
    drawer.setReport(viewReport({ diagrams: { b_d: unparsableAt(3) } }));
    expect(mermaidOf(drawer.deck())).toMatch(/ C$/);
    expect(drawer.announce).toHaveBeenCalledTimes(1);
    drawer.setReport(viewReport({ diagrams: { b_d: unparsableAt(4) } }));
    expect(drawer.announce).toHaveBeenCalledTimes(2);
    expect(drawer.announce).toHaveBeenLastCalledWith(
      "Diagram not drawn, line 4",
      "polite",
    );
    drawer.setReport(viewReport({ diagrams: { b_d: {} } }));
    expect(queryByTestId("diagram-error")).toBeNull();
    drawer.setReport(viewReport({ diagrams: { b_d: unparsableAt(4) } }));
    expect(drawer.announce).toHaveBeenCalledTimes(3);
    const layout = viewReport({
      diagrams: {
        b_d: {
          fault: {
            reason: "diagram_layout_failed",
            line: null,
            construct: null,
          },
        },
      },
    });
    drawer.setReport(layout);
    drawer.setReport(layout);
    const message = "Diagram not drawn. The diagram could not be laid out.";
    expect(byTestId("diagram-error").textContent).toBe(message);
    expect(drawer.announce).toHaveBeenCalledTimes(4);
    expect(drawer.announce).toHaveBeenLastCalledWith(message, "polite");
  });

  it("marks in the text the line its message names, as not drawn for a parse error and a refused statement and as drawn for the first line the drawing editor cannot read, with the message the field's description", async () => {
    const drawer = renderDrawer({
      document: deck(
        slide("s_a", [
          diagramBlock(
            "b_d",
            "flowchart LR\n  a --> b\n  b@{ shape: rect }\n  click a go\n",
          ),
        ]),
      ),
      slideId: "s_a",
      blockId: "b_d",
    });
    const field = await diagramTextField();
    const describedBy = () => field.getAttribute("aria-describedby");

    // Drawn, but the drawing editor cannot read line 3: marked as drawn.
    drawer.setReport(viewReport({ diagrams: { b_d: {} } }));
    await vi.waitFor(() => expect(diagramLineMarks()).toEqual(["unread:3"]));
    expect(byTestId("diagram-text-only").textContent).toBe(
      "Edited as text only: the drawing editor cannot read line 3.",
    );
    expect(describedBy()).toBe(byTestId("diagram-text-only").id);
    expect(field.hasAttribute("aria-invalid")).toBe(false);

    // A parse error: its line alone is marked, as not drawn.
    drawer.setReport(viewReport({ diagrams: { b_d: unparsableAt(2) } }));
    await vi.waitFor(() => expect(diagramLineMarks()).toEqual(["invalid:2"]));
    expect(queryByTestId("diagram-text-only")).toBeNull();
    expect(describedBy()).toBe(byTestId("diagram-error").id);
    expect(field.getAttribute("aria-invalid")).toBe("true");

    // A refused statement whose line the text check found: the message
    // names the line and the field marks it.
    const refused = (line: number | null) =>
      viewReport({
        diagrams: {
          b_d: {
            fault: {
              reason: "diagram_construct_refused",
              construct: "click",
              line,
            },
          },
        },
      });
    drawer.setReport(refused(4));
    await vi.waitFor(() => expect(diagramLineMarks()).toEqual(["invalid:4"]));
    expect(byTestId("diagram-error").textContent).toBe(
      "Diagram not drawn. It uses a click statement on line 4.",
    );
    expect(describedBy()).toBe(byTestId("diagram-error").id);

    // A fault that names no line marks none.
    drawer.setReport(refused(null));
    await vi.waitFor(() => expect(diagramLineMarks()).toEqual([]));
    expect(byTestId("diagram-error").textContent).toBe(
      "Diagram not drawn. It uses a click statement.",
    );
    expect(field.getAttribute("aria-invalid")).toBe("true");
    drawer.setReport(viewReport({ diagrams: { b_d: unparsableAt(null) } }));
    await vi.waitFor(() => expect(describedBy()).not.toBeNull());
    expect(diagramLineMarks()).toEqual([]);
  });

  it("names every other reason a diagram is not drawn in plain words without announcing it", () => {
    const drawer = renderDrawer({
      document: deck(slide("s_a", [diagramBlock("b_d")])),
      slideId: "s_a",
      blockId: "b_d",
    });
    const cases = [
      [
        { reason: "diagram_construct_refused", construct: "directive" },
        "Diagram not drawn. It uses a configuration directive (%%{ }%%).",
      ],
      [
        { reason: "diagram_construct_refused", construct: "flowchart_boxes" },
        "Diagram not drawn. A flowchart holds at most 80 boxes.",
      ],
      [
        { reason: "diagram_construct_refused", construct: "xychart_values" },
        "Diagram not drawn. A bar and line chart plots at most 400 values.",
      ],
      [
        { reason: "diagram_construct_refused", construct: "pie_slices" },
        "Diagram not drawn. A pie chart holds at most 160 slices.",
      ],
      [
        { reason: "diagram_construct_refused", construct: "quadrant_points" },
        "Diagram not drawn. A quadrant chart holds at most 160 points.",
      ],
      [
        { reason: "diagram_construct_refused", construct: "sankey_links" },
        "Diagram not drawn. A Sankey diagram holds at most 160 links.",
      ],
      [
        { reason: "diagram_construct_refused", construct: "fishbone_causes" },
        "Diagram not drawn. A fishbone diagram holds at most 160 causes.",
      ],
      [
        { reason: "diagram_type_unsupported", construct: null },
        "Diagram not drawn. Only flowcharts, sequences, Gantt charts, timelines, state diagrams, bar and line charts, pie charts, quadrant charts, Sankey diagrams and fishbone diagrams are drawn.",
      ],
      [
        { reason: "diagram_conversion_refused", construct: null },
        "Diagram not drawn. The drawing holds content a slide cannot show.",
      ],
    ] as const;
    for (const [fault, message] of cases) {
      drawer.setReport(
        viewReport({ diagrams: { b_d: { fault: { ...fault, line: null } } } }),
      );
      expect(byTestId("diagram-error").textContent).toBe(message);
    }
    expect(drawer.announce).not.toHaveBeenCalled();
  });

  it("names the first line that keeps a drawn flowchart from drawing editing, without announcing it, and nothing for text it reads or another diagram type", () => {
    const shown = (mermaid: string) => {
      cleanup();
      const drawer = renderDrawer({
        document: deck(slide("s_a", [diagramBlock("b_d", mermaid)])),
        slideId: "s_a",
        blockId: "b_d",
      });
      drawer.setReport(viewReport({ diagrams: { b_d: {} } }));
      expect(drawer.announce).not.toHaveBeenCalled();
      return queryByTestId("diagram-text-only")?.textContent ?? null;
    };
    expect(shown("flowchart LR\n  a --> b\n  b@{ shape: rect }\n")).toBe(
      "Edited as text only: the drawing editor cannot read line 3.",
    );
    expect(shown("flowchart LR\n  a --> b\n")).toBeNull();
    expect(shown("sequenceDiagram\n  A->>B: hi\n")).toBeNull();
    // Text it reads, but otherwise than Mermaid drew it as the frame found:
    // the line the frame names is shown.
    const misread = "flowchart LR\n  a --> b\n  c\n";
    cleanup();
    const drew = renderDrawer({
      document: deck(slide("s_a", [diagramBlock("b_d", misread)])),
      slideId: "s_a",
      blockId: "b_d",
    });
    const rect = { x: 0, y: 0, width: 10, height: 10 };
    const drawing = (misreadLine: number | null) =>
      viewReport({
        diagrams: {
          b_d: {
            drawnKey: diagramDrawKey(diagramBlock("b_d", misread).diagram),
            places: {
              view: { x: 0, y: 0, width: 100, height: 40 },
              boxes: ["a", "b", "c"].map((id) => ({ id, rect })),
              groups: [],
              arrows: [
                {
                  index: 0,
                  id: null,
                  from: "a",
                  to: "b",
                  start: { x: 0, y: 0 },
                  middle: { x: 0, y: 0 },
                  end: { x: 0, y: 0 },
                },
              ],
            },
            misreadLine,
          },
        },
      });
    drew.setReport(drawing(3));
    expect(queryByTestId("diagram-text-only")?.textContent).toBe(
      "Edited as text only: the drawing editor cannot read line 3.",
    );
    drew.setReport(drawing(null));
    expect(queryByTestId("diagram-text-only")).toBeNull();
    expect(drew.announce).not.toHaveBeenCalled();
    // A diagram that is not drawn names its own reason instead.
    cleanup();
    const drawer = renderDrawer({
      document: deck(
        slide("s_a", [
          diagramBlock("b_d", "flowchart LR\n  a --> b\n  b@{ shape: rect }\n"),
        ]),
      ),
      slideId: "s_a",
      blockId: "b_d",
    });
    drawer.setReport(viewReport({ diagrams: { b_d: unparsableAt(3) } }));
    expect(queryByTestId("diagram-text-only")).toBeNull();
  });

  it("drops the hand placements of boxes the text no longer holds once the text is left, in the typing's undo step, and keeps them while the boxes are unknown", async () => {
    const user = userEvent.setup();
    const placed = (mermaid: string): DiagramBlock => ({
      ...diagramBlock("b_d", mermaid),
      diagram: {
        mermaid,
        positions: [
          { box: "A", x: 10, y: 20 },
          { box: "C", x: 90, y: 20 },
        ],
        reveals: [],
        dimmed_boxes: [],
        marks: [],
      },
    });
    const boxesOf = (document: ReturnType<typeof deck>) =>
      document.slides[0]?.rows[0]?.columns[0]?.blocks[0]?.diagram?.positions.map(
        (position) => position.box,
      );
    const leave = async (from: string, to: string) => {
      cleanup();
      const drawer = renderDrawer({
        document: deck(slide("s_a", [placed(from)])),
        slideId: "s_a",
        blockId: "b_d",
        closesOnEscape: true,
      });
      const field = await diagramTextField();
      await pasteDiagramText(user, field, to);
      // Typing keeps every placement.
      expect(boxesOf(drawer.deck())).toEqual(["A", "C"]);
      return { drawer, field };
    };

    // C left the text: its placement goes on leaving, as part of the typing.
    const read = await leave(
      "flowchart LR\n  A --> C\n",
      "flowchart LR\n  A --> B",
    );
    await user.tab();
    expect(boxesOf(read.drawer.deck())).toEqual(["A"]);
    expect(read.drawer.fields().at(-1)).toBe("block:b_d:mermaid");
    // It joins the typing's step however long the analyst paused.
    expect(read.drawer.follows().at(-1)).toBe(true);
    const changes = read.drawer.change.mock.calls.length;
    read.field.focus();
    await user.tab();
    expect(read.drawer.change.mock.calls.length).toBe(changes);

    // Escape closes the drawer without a blur: the text is left all the same,
    // once, in the typing's step.
    const escaped = await leave(
      "flowchart LR\n  A --> C\n",
      "flowchart LR\n  A --> B",
    );
    const typing = escaped.drawer.change.mock.calls.length;
    await user.keyboard("{Escape}");
    expect(queryByTestId("diagram-text")).toBeNull();
    expect(boxesOf(escaped.drawer.deck())).toEqual(["A"]);
    expect(escaped.drawer.change.mock.calls.length).toBe(typing + 1);
    expect(escaped.drawer.fields().at(-1)).toBe("block:b_d:mermaid");
    expect(escaped.drawer.follows().at(-1)).toBe(true);

    // Not a flowchart: no box keeps a placement.
    const other = await leave("flowchart LR\n  A --> C\n", "sequenceDiagram");
    await user.tab();
    expect(boxesOf(other.drawer.deck())).toEqual([]);

    // Text the reader cannot read: the placements stay until a drawing of
    // that very text names its boxes.
    const unread = "flowchart LR\n  A --> B\n  B@{ shape: rect }";
    const kept = await leave("flowchart LR\n  A --> C\n", unread);
    await user.tab();
    expect(boxesOf(kept.drawer.deck())).toEqual(["A", "C"]);
    const diagram = placed(
      "flowchart LR\n  A --> B\n  B@{ shape: rect }",
    ).diagram;
    kept.drawer.setReport(
      viewReport({
        diagrams: {
          b_d: {
            drawnKey: diagramDrawKey(diagram),
            places: {
              view: { x: 0, y: 0, width: 100, height: 40 },
              boxes: ["A", "B"].map((id) => ({
                id,
                rect: { x: 0, y: 0, width: 10, height: 10 },
              })),
              groups: [],
              arrows: [],
            },
          },
        },
      }),
    );
    kept.field.focus();
    await user.tab();
    expect(boxesOf(kept.drawer.deck())).toEqual(["A"]);
  });

  it("shows the small-text caution with its split, announces it once until it clears, and leaves editing open", async () => {
    const user = userEvent.setup();
    const drawer = renderDrawer({
      document: twoBlocks(),
      slideId: "s_a",
      blockId: "b_d",
    });
    drawer.setReport(viewReport({ smallText: { b_d: 10.5 } }));
    expect(queryByTestId("diagram-small-text")).toBeNull();
    drawer.setReport(viewReport({ smallText: { b_d: 6.2 } }));
    const caution = byTestId("diagram-small-text");
    expect(caution.classList.contains("rb-caution")).toBe(true);
    expect(
      within(caution).getByText("This diagram's text will print small."),
    ).toBeTruthy();
    expect(byTestId("diagram-split").textContent).toBe("Move to new slide");
    expect(drawer.announce).toHaveBeenCalledTimes(1);
    expect(drawer.announce).toHaveBeenLastCalledWith(
      "This diagram's text will print small. Move to new slide is available.",
      "polite",
    );
    drawer.setReport(viewReport({ smallText: { b_d: 6 } }));
    await typeDiagramText(user, await diagramTextField(), "x");
    expect(mermaidOf(drawer.deck())).toMatch(/x$/);
    expect(drawer.announce).toHaveBeenCalledTimes(1);
    drawer.setReport(viewReport({}));
    expect(queryByTestId("diagram-small-text")).toBeNull();
    drawer.setReport(viewReport({ smallText: { b_d: 6 } }));
    expect(drawer.announce).toHaveBeenCalledTimes(2);
  });

  it("splits the diagram onto a new slide right after the current one in one change", async () => {
    const user = userEvent.setup();
    const drawer = renderDrawer({
      document: twoBlocks(),
      slideId: "s_a",
      blockId: "b_d",
      report: viewReport({ smallText: { b_d: 6 } }),
    });
    await user.click(byTestId("diagram-split"));
    expect(drawer.change).toHaveBeenCalledTimes(1);
    const slides = drawer.deck().slides;
    expect(slides.map((current) => current.slide_id)).toEqual([
      "s_a",
      "s_t1",
      "s_b",
    ]);
    expect(
      slides[0]?.rows[0]?.columns[0]?.blocks.map((block) => block.block_id),
    ).toEqual(["b_t"]);
    expect(slides[1]).toEqual({
      slide_id: "s_t1",
      title: "Lateral movement",
      notes: "",
      rows: [
        {
          height: null,
          columns: [{ width: 12, blocks: [diagramBlock("b_d")] }],
        },
      ],
    });
    expect(drawer.announce).toHaveBeenLastCalledWith("Slide 2 of 3", "polite");
  });

  it("keeps the caution but offers no split when the diagram is already alone on its slide", () => {
    const drawer = renderDrawer({
      document: deck(slide("s_a", [diagramBlock("b_d")])),
      slideId: "s_a",
      blockId: "b_d",
      report: viewReport({ smallText: { b_d: 6 } }),
    });
    expect(byTestId("diagram-small-text")).toBeTruthy();
    expect(queryByTestId("diagram-split")).toBeNull();
    expect(drawer.announce).toHaveBeenCalledWith(
      "This diagram's text will print small.",
      "polite",
    );
  });
});
