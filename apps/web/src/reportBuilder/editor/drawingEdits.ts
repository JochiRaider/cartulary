// Drawing editing's changes (Design §13.2): each ribbon tool, label edit,
// connection and Incident panel insertion on a flowchart becomes one new
// Mermaid text, written by the slide kit's flowchart writer, which changes
// only the lines the action names. The hand placements of boxes the change
// removes are taken away with it. A change the writer refuses changes
// nothing and says why.

import {
  type ArrowColor,
  type BoxColor,
  type DeckIconName,
  editFlowchart,
  type Flowchart,
  type FlowchartEdit,
  type FlowHead,
  type FlowLineStyle,
  type FlowShape,
  newArrowId,
  newBoxId,
  newGroupId,
  type Position,
  readFlowchart,
  type Source,
  writableLabel,
} from "@cartulary/slide-kit";

import type { DrawingPart } from "./drawingGeometry";

export type DrawingAction =
  | {
      readonly kind: "add_box";
      readonly label: string;
      /** The group the new box joins, or null for the top level. */
      readonly group: string | null;
      /** The box's centre in drawing units, placed by hand; null leaves it
       * where Mermaid puts it. */
      readonly at: { readonly x: number; readonly y: number } | null;
      /** Where the label was copied from, its targets set to the new box. */
      readonly copied: readonly Source[];
    }
  | { readonly kind: "add_group"; readonly box: string }
  | {
      readonly kind: "connect";
      readonly from: string;
      readonly to: string;
      readonly label: string;
      /** Where the label was copied from, its targets set to the new arrow. */
      readonly copied: readonly Source[];
    }
  | {
      readonly kind: "label";
      readonly part: DrawingPart;
      readonly text: string;
    }
  | { readonly kind: "shape"; readonly box: string; readonly shape: FlowShape }
  | {
      readonly kind: "icon";
      readonly box: string;
      /** An icon of the deck icon list, or null to take the box's away. */
      readonly icon: DeckIconName | null;
    }
  | {
      readonly kind: "box_color";
      readonly box: string;
      readonly color: BoxColor | null;
    }
  | {
      readonly kind: "arrow_color";
      readonly arrow: number;
      readonly color: ArrowColor | null;
    }
  | {
      readonly kind: "line";
      readonly arrow: number;
      readonly line: FlowLineStyle;
      readonly head: FlowHead;
      readonly bothEnds: boolean;
      /** Turns the arrow around, for an arrowhead at its start. */
      readonly reverse?: boolean;
    }
  | { readonly kind: "delete"; readonly part: DrawingPart };

export type DrawingChange =
  | {
      readonly ok: true;
      readonly mermaid: string;
      readonly positions: readonly Position[];
      /** The block's sources: those naming a removed part dropped, and those
       * of a part made from a record added. */
      readonly sources: readonly Source[];
      /** What changed, for the polite announcement; no deck text. */
      readonly message: string;
      /** The part to focus once the drawing is redrawn. */
      readonly focus: DrawingPart | null;
      /** The focused part's label opens for typing: a part just added. */
      readonly label: boolean;
    }
  | { readonly ok: false; readonly message: string };

/** The flowchart the drawing editor reads from a block's text, or null. */
export function readableFlowchart(mermaid: string): Flowchart | null {
  const reading = readFlowchart(mermaid);
  return reading.ok ? reading.chart : null;
}

/**
 * A label as the analyst typed it, made writable: spaces and tabs at line
 * ends dropped and runs of them made one space. Null when it still holds a
 * character no label can.
 */
export function cleanLabel(text: string): string | null {
  const cleaned = text
    .split(/\r\n|\n|\r/)
    .map((line) => line.replace(/[ \t]+/g, " ").trim())
    .join("\n");
  return writableLabel(cleaned) ? cleaned : null;
}

/** The text of a part's label as the drawing shows it. */
export function partLabel(chart: Flowchart, part: DrawingPart): string | null {
  switch (part.kind) {
    case "box":
      return chart.boxes.find((box) => box.id === part.id)?.label ?? null;
    case "group":
      return chart.groups.find((group) => group.id === part.id)?.title ?? null;
    case "arrow":
      return (
        chart.arrows.find((arrow) => arrow.index === part.index)?.label ?? null
      );
  }
}

/** The number after the flowchart's arrows labelled with a whole number. */
export function nextArrowNumber(chart: Flowchart): number {
  let highest = 0;
  for (const arrow of chart.arrows)
    if (/^[1-9][0-9]{0,5}$/.test(arrow.label))
      highest = Math.max(highest, Number(arrow.label));
  return highest + 1;
}

const unwritable =
  "That label holds characters a drawing cannot show, so nothing changed.";

function labelEdit(part: DrawingPart, label: string): FlowchartEdit {
  switch (part.kind) {
    case "box":
      return { kind: "set_box_label", box: part.id, label };
    case "group":
      return { kind: "set_group_title", group: part.id, title: label };
    case "arrow":
      return { kind: "set_arrow_label", arrow: part.index, label };
  }
}

const nothingAdded = { target: null, copied: [], place: null } as const;

// After a deletion focus goes to the drawing's first box, if any is left.
const firstBox = (after: Flowchart): DrawingPart | null => {
  const box = after.boxes[0];
  return box === undefined ? null : { kind: "box", id: box.id };
};

interface Planned {
  readonly edit: FlowchartEdit;
  /** The part added, which copied sources name as their target. */
  readonly target: string | null;
  readonly copied: readonly Source[];
  /** A hand placement for the box added. */
  readonly place: Position | null;
  readonly message: string;
  readonly focus: (after: Flowchart) => DrawingPart | null;
  readonly label: boolean;
}

function plan(chart: Flowchart, action: DrawingAction): Planned | string {
  const same = (part: DrawingPart) => () => part;
  switch (action.kind) {
    case "add_box": {
      const label = cleanLabel(action.label);
      if (label === null) return unwritable;
      const id = newBoxId(chart);
      return {
        edit: {
          kind: "add_box",
          id,
          label,
          shape: "round",
          group: action.group,
        },
        target: id,
        copied: action.copied,
        place:
          action.at === null
            ? null
            : { box: id, x: action.at.x, y: action.at.y },
        message: "Box added",
        focus: same({ kind: "box", id }),
        // A box made from a record keeps the record's words; a new one opens
        // its label for typing.
        label: action.copied.length === 0,
      };
    }
    case "add_group": {
      const id = newGroupId(chart);
      return {
        edit: { kind: "add_group", id, title: "Group", boxes: [action.box] },
        ...nothingAdded,
        message: "Group added",
        focus: same({ kind: "group", id }),
        label: true,
      };
    }
    case "connect": {
      const label = cleanLabel(action.label);
      if (label === null) return unwritable;
      const id = newArrowId(chart);
      return {
        edit: {
          kind: "add_arrow",
          id,
          from: action.from,
          to: action.to,
          label,
          line: "solid",
          head: "arrow",
        },
        target: id,
        copied: action.copied,
        place: null,
        message: "Arrow added",
        focus: (after) => {
          const added = after.arrows.find((arrow) => arrow.id === id);
          return added === undefined
            ? null
            : { kind: "arrow", index: added.index };
        },
        label: false,
      };
    }
    case "label": {
      const label = cleanLabel(action.text);
      if (label === null) return unwritable;
      return {
        edit: labelEdit(action.part, label),
        ...nothingAdded,
        message: "Label changed",
        focus: same(action.part),
        label: false,
      };
    }
    case "shape":
      return {
        edit: { kind: "set_box_shape", box: action.box, shape: action.shape },
        ...nothingAdded,
        message: "Shape changed",
        focus: same({ kind: "box", id: action.box }),
        label: false,
      };
    case "icon":
      return {
        edit: { kind: "set_box_icon", box: action.box, icon: action.icon },
        ...nothingAdded,
        message: action.icon === null ? "Icon removed" : "Icon changed",
        focus: same({ kind: "box", id: action.box }),
        label: false,
      };
    case "box_color":
      return {
        edit: { kind: "set_box_color", box: action.box, color: action.color },
        ...nothingAdded,
        message: "Color changed",
        focus: same({ kind: "box", id: action.box }),
        label: false,
      };
    case "arrow_color":
      return {
        edit: {
          kind: "set_arrow_color",
          arrow: action.arrow,
          color: action.color,
        },
        ...nothingAdded,
        message: "Color changed",
        focus: same({ kind: "arrow", index: action.arrow }),
        label: false,
      };
    case "line":
      return {
        edit: {
          kind: "set_arrow_style",
          arrow: action.arrow,
          line: action.line,
          head: action.head,
          bothEnds: action.bothEnds,
          reverse: action.reverse ?? false,
        },
        ...nothingAdded,
        message: "Line changed",
        focus: same({ kind: "arrow", index: action.arrow }),
        label: false,
      };
    case "delete":
      switch (action.part.kind) {
        case "box":
          return {
            edit: { kind: "delete_box", box: action.part.id },
            ...nothingAdded,
            message: "Box deleted",
            focus: firstBox,
            label: false,
          };
        case "arrow":
          return {
            edit: { kind: "delete_arrow", arrow: action.part.index },
            ...nothingAdded,
            message: "Arrow deleted",
            focus: firstBox,
            label: false,
          };
        case "group":
          // Deleting a group keeps its boxes: they rejoin the group around
          // it, or the top level.
          return {
            edit: { kind: "ungroup", group: action.part.id },
            ...nothingAdded,
            message: "Group removed; its boxes stay",
            focus: firstBox,
            label: false,
          };
      }
  }
}

/**
 * The block's new text and hand placements after one drawing action, or why
 * nothing changed.
 */
export function drawingChange(
  body: {
    readonly mermaid: string;
    readonly positions: readonly Position[];
    readonly sources: readonly Source[];
  },
  action: DrawingAction,
): DrawingChange {
  const chart = readableFlowchart(body.mermaid);
  if (chart === null)
    return {
      ok: false,
      message: "This diagram can only be edited as text now.",
    };
  const planned = plan(chart, action);
  if (typeof planned === "string") return { ok: false, message: planned };
  let next: string;
  try {
    next = editFlowchart(chart, planned.edit);
  } catch {
    return {
      ok: false,
      message:
        "That part of the drawing changed meanwhile, so nothing changed.",
    };
  }
  const after = readableFlowchart(next);
  if (after === null)
    return {
      ok: false,
      message: "That change cannot be drawn, so nothing changed.",
    };
  const boxes = new Set(after.boxes.map((box) => box.id));
  const parts = new Set([
    ...boxes,
    ...after.arrows.flatMap((arrow) => (arrow.id === null ? [] : [arrow.id])),
  ]);
  const positions = body.positions.filter((position) =>
    boxes.has(position.box),
  );
  if (planned.place !== null) positions.push(planned.place);
  return {
    ok: true,
    mermaid: next,
    positions,
    sources: [
      ...body.sources.filter(
        ({ target }) => target === null || parts.has(target),
      ),
      ...planned.copied.map((source) => ({
        ...source,
        target: planned.target,
      })),
    ],
    message: planned.message,
    focus: planned.focus(after),
    label: planned.label,
  };
}
