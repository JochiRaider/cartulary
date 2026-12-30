// Dragging the edge between two columns of a table (Design §13.2), which
// moves width from one to the other. While it lasts the editor only draws the
// new widths. Letting go sets them, as one change, and Escape leaves the
// table as it was (Design §8.5).

import { tableColumns } from "@cartulary/slide-kit";
import { Plugin, PluginKey, type Transaction } from "prosemirror-state";
import { Decoration, DecorationSet, type EditorView } from "prosemirror-view";

import { withEdgeAt } from "./tableWidths";

interface Widths {
  /** The place of the table. */
  readonly pos: number;
  readonly widths: readonly number[];
}

const key = new PluginKey<Widths | null>("slideTextColumnEdges");

/** The change to the widths that a drag draws; null while there is none. */
export const draggedWidths = (
  state: Parameters<typeof key.getState>[0],
): Widths | null => key.getState(state) ?? null;

export const setWidths = (tr: Transaction, { pos, widths }: Widths) =>
  tr.setNodeAttribute(pos, "widths", widths);

/** How near the pointer takes an edge, in pixels of the screen. */
const reach = 4;

interface Edge {
  readonly pos: number;
  /** The widths the table has. */
  readonly widths: readonly number[];
  /** The column in front of the edge. */
  readonly column: number;
  /** The two columns' room, and the edge, from the left of the window. */
  readonly left: number;
  readonly right: number;
  readonly at: number;
}

function edgeAt(view: EditorView, event: PointerEvent): Edge | null {
  const target = event.target as Element | null;
  const table = target?.closest?.("table");
  const cells = [...(table?.querySelector("tr")?.children ?? [])].map((cell) =>
    cell.getBoundingClientRect(),
  );
  const column = cells.findIndex(
    ({ right }, index) =>
      index < cells.length - 1 && Math.abs(right - event.clientX) <= reach,
  );
  const [cell, next] = [cells[column], cells[column + 1]];
  if (!table || !cell || !next) return null;
  const pos = view.posAtDOM(table, 0) - 1;
  return {
    pos,
    widths: view.state.doc.nodeAt(pos)?.attrs.widths as readonly number[],
    column,
    left: cell.left,
    right: next.right,
    at: cell.right,
  };
}

/** `onSet` carries out the change a drag ends with. */
export function columnEdges(onSet: (tr: Transaction) => void) {
  // The edge held, and how far from it the pointer took it.
  let held: { readonly edge: Edge; readonly off: number } | null = null;
  const draw = (view: EditorView, widths: Widths | null) =>
    view.dispatch(view.state.tr.setMeta(key, { widths }));
  const release = (view: EditorView) => {
    held = null;
    if (draggedWidths(view.state)) draw(view, null);
  };
  const showEdge = (view: EditorView, shown: boolean) =>
    view.dom.closest(".slide")?.classList.toggle("edge", shown);

  return new Plugin<Widths | null>({
    key,
    state: {
      init: () => null,
      apply(tr, dragged) {
        const set = tr.getMeta(key) as { widths: Widths | null } | undefined;
        // A change of the text from elsewhere ends the drag.
        return set ? set.widths : tr.docChanged ? null : dragged;
      },
    },
    props: {
      decorations(state) {
        const dragged = key.getState(state);
        const table = dragged && state.doc.nodeAt(dragged.pos);
        return table
          ? DecorationSet.create(state.doc, [
              // The library takes a style off again with all of its property,
              // so the table's own columns are not set anew here.
              Decoration.node(dragged.pos, dragged.pos + table.nodeSize, {
                class: "dragged",
                style: `--dragged-columns: ${tableColumns(dragged.widths)}`,
              }),
            ])
          : null;
      },
      handleKeyDown(view, event) {
        if (event.key !== "Escape" || held === null) return false;
        event.stopPropagation();
        release(view);
        return true;
      },
      handleDOMEvents: {
        pointerdown(view, event) {
          const edge =
            event.button === 0 && event.isPrimary ? edgeAt(view, event) : null;
          if (!edge) return false;
          held = { edge, off: event.clientX - edge.at };
          view.dom.setPointerCapture(event.pointerId);
          draw(view, edge);
          return true;
        },
        // The press that took an edge selects no text.
        mousedown(_, event) {
          if (held !== null) event.preventDefault();
          return held !== null;
        },
        pointermove(view, event) {
          if (held === null) {
            showEdge(view, event.buttons === 0 && edgeAt(view, event) !== null);
            return false;
          }
          const { edge, off } = held;
          if (!draggedWidths(view.state)) return true;
          const share =
            (event.clientX - off - edge.left) / (edge.right - edge.left);
          draw(view, {
            pos: edge.pos,
            widths: withEdgeAt(
              edge.widths,
              edge.column,
              Math.min(0.99, Math.max(0.01, share)),
            ),
          });
          return true;
        },
        pointerup(view, event) {
          if (held === null) return false;
          const dragged = draggedWidths(view.state);
          const moved = event.clientX - held.off !== held.edge.at;
          held = null;
          if (dragged && moved)
            onSet(
              setWidths(view.state.tr, dragged).setMeta(key, { widths: null }),
            );
          else release(view);
          view.focus();
          return true;
        },
        lostpointercapture(view) {
          release(view);
          return false;
        },
        pointerleave(view) {
          if (held === null) showEdge(view, false);
          return false;
        },
      },
    },
  });
}
