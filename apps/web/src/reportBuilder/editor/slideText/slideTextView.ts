// The editor of a text block on the slide (Design §13.2, Report Composition
// REQ-RC-109): a ProseMirror view in a shadow root of its own, drawn with the
// slide kit's stylesheet at the block's place, so the text being edited
// looks as the slide draws it. It holds no document of the deck's: each
// change of the stored content is offered to its caller, and one the caller
// refuses never happened.

import {
  deckLimits,
  drawnText,
  scalarCount,
  slideStyle,
  type TextBody,
  type TextContent,
} from "@cartulary/slide-kit";
import {
  closeHistory,
  history,
  redoNoScroll,
  undoNoScroll,
} from "prosemirror-history";
import { keymap } from "prosemirror-keymap";
import type { Node as EditorNode } from "prosemirror-model";
import {
  type Command,
  EditorState,
  Plugin,
  PluginKey,
  Selection,
  TextSelection,
  type Transaction,
} from "prosemirror-state";
import { tableEditing } from "prosemirror-tables";
import { ReplaceStep } from "prosemirror-transform";
import { EditorView } from "prosemirror-view";

import { recordDragType } from "../../drawer/recordInsertion";
import { sameJSON } from "../../model/deckMerge";
import { plainContent } from "../../model/slideText";
import type { TextCommand, TextFormState } from "../textForms";
import { markTypingAcknowledgement } from "../typingAcknowledgement";
import {
  copyText,
  dropText,
  outsideText,
  pasteText,
} from "./slideTextClipboard";
import { columnEdges, draggedWidths, setWidths } from "./slideTextColumnEdges";
import { commandTransaction, textFormState } from "./slideTextCommands";
import {
  editorDocument,
  isLabel,
  nodes,
  shownContent,
  storedContent,
} from "./slideTextDocument";
import {
  paperEdge,
  slideTextDrawing,
  slideTextEditorStyle,
} from "./slideTextDrawing";
import { toNextRow, toRowEdge } from "./slideTextRows";
import {
  holdsCells,
  slideTextSelections,
  textEnd,
  WholeText,
} from "./slideTextSelection";
import { leaveCells, toCell } from "./slideTextTables";
import {
  besideCell,
  caretAt,
  clearForText,
  crossLabelEdge,
  deleteBeside,
  deleteSelected,
  endLine,
  paragraphBeside,
  typeText,
} from "./slideTextTyping";
import { asIs, slideTextUpkeep } from "./slideTextUpkeep";

/** How the slide kit draws the block, which the editor's drawing follows. */
export interface SlideTextFrame {
  /** The block's box, in pixels of the slide from its corner. */
  readonly x: number;
  readonly y: number;
  readonly width: number;
  readonly height: number;
  readonly size: TextBody["size"];
  readonly dimmed: boolean;
  /** Whether the kit tightened the block's column to fit it on the slide,
   * and the small text size it then drew; null for the size's own. */
  readonly compact: boolean;
  readonly smallTextSize: string | null;
}

export interface SlideTextOptions {
  readonly content: TextContent;
  readonly frame: SlideTextFrame;
  /** Where the block was pressed, in pixels of the slide from its corner,
   * for the caret; null puts it at the end of the text. */
  readonly at: { readonly x: number; readonly y: number } | null;
  /** Offers changed content; false refuses it. `form` is set for the use of
   * a text tool, which is one change for Undo. */
  readonly onChange: (content: TextContent, form: boolean) => boolean;
  /** What the editor shows, as it opens and after each change: null for the
   * block's content, and otherwise that content with a line, a badge or a
   * segment without characters that the caret stands in. */
  readonly onShown: (content: TextContent | null) => void;
  readonly onForms: (forms: TextFormState) => void;
  /** Escape: the text is kept and the edit ends. */
  readonly onLeave: () => void;
  /** Shift+Tab or Alt+F10: focus goes to the text tools, and the edit goes
   * on. */
  readonly onTools: () => void;
}

export interface SlideTextView {
  /** Takes content that changed outside the editor, keeping the caret. */
  setContent(content: TextContent): void;
  setFrame(frame: SlideTextFrame): void;
  /** Carries out a text tool, a menu's choice or a list's start. */
  run(command: TextCommand): void;
  focus(): void;
  destroy(): void;
}

// A browser composes text only inside a text node. Where the caret stands
// beside a badge, a swatch or a character that is not drawn, one character
// without a width holds the place while a composition lasts. So it does at
// the first place in a badge or a swatch, which a browser takes for the end
// of the text in front of it. It is never in the content the editor gives
// out.
const placeholder = "\u2060";
const placeholderKey = new PluginKey<number | null>("slideTextPlaceholder");
const placeholderPlugin = new Plugin<number | null>({
  key: placeholderKey,
  state: {
    init: () => null,
    apply(transaction, at) {
      const set = transaction.getMeta(placeholderKey) as
        | { readonly at: number | null }
        | undefined;
      if (set) return set.at;
      if (at === null) return null;
      const now = transaction.mapping.mapResult(at, 1);
      return now.deletedAfter ? null : now.pos;
    },
  },
});

const endsUndrawn = (text: string | undefined) =>
  /\p{Variation_Selector}$/u.test(text ?? "");

/** Types `text` in place of the selection, with the form of what it replaces;
 * over cells or tables, in the first cell or where they stood. */
const typeOver = (tr: Transaction, text: string) =>
  (holdsCells(tr.selection) ? clearForText(tr) : tr).insertText(text);

/** Puts the placeholder where a composition needs it. Over a selection it
 * takes the selection's place, as a typed character does. */
function holdPlace(state: EditorState): Transaction | null {
  const { $from, empty } = state.selection;
  const { nodeBefore, nodeAfter } = $from;
  const inText = nodeBefore
    ? nodeBefore.isText
    : nodeAfter?.isText && !isLabel($from.parent);
  if (empty && inText && !endsUndrawn(nodeBefore?.text)) return null;
  const tr = typeOver(state.tr, placeholder);
  if (empty) tr.setMeta(asIs, true);
  // In the place of a whole badge's text the caret comes to stand outside.
  let at = tr.selection.from - 1;
  while (at > 0 && tr.doc.textBetween(at, at + 1) !== placeholder) at -= 1;
  return caretAt(tr, at + 1).setMeta(placeholderKey, { at });
}

/** The selection's two places as the browser shows them; null without any. */
function shownSelection(view: EditorView) {
  const root = view.root as { getSelection?: Document["getSelection"] };
  const { anchorNode, anchorOffset, focusNode, focusOffset } =
    root.getSelection?.() ?? {};
  return view.dom.contains(anchorNode ?? null) &&
    view.dom.contains(focusNode ?? null)
    ? {
        anchor: view.posAtDOM(anchorNode as Node, anchorOffset ?? 0, 1),
        head: view.posAtDOM(focusNode as Node, focusOffset ?? 0, 1),
      }
    : null;
}

/** Whether nothing that is drawn lies between two places, only edges of
 * badges and swatches and hidden selectors. A browser shows the caret at any
 * one of them for all. */
const sameToBrowser = (doc: EditorNode, one: number, other: number) =>
  drawnText(
    doc.textBetween(Math.min(one, other), Math.max(one, other), "\n", "\n"),
  ) === "";

function leavePlace(state: EditorState): Transaction | null {
  const at = placeholderKey.getState(state) ?? null;
  return at === null
    ? null
    : state.tr.delete(at, at + 1).setMeta(placeholderKey, { at: null });
}

/** The least change that turns the editor's document into `content`, so the
 * caret stays by the characters it was by. */
function contentTransaction(
  state: EditorState,
  content: TextContent,
): Transaction {
  const { doc, tr } = state;
  const next = editorDocument(content);
  // Keys differ between any two readings and take no room, so the places
  // that differ are found on documents without them.
  const now = editorDocument(shownContent(doc), false).content;
  const then = editorDocument(content, false).content;
  const start = now.findDiffStart(then);
  const end = now.findDiffEnd(then);
  if (start !== null && end) {
    // In repeated text the two ends can pass each other.
    const overlap = Math.max(0, start - Math.min(end.a, end.b));
    const step = new ReplaceStep(
      start,
      end.a + overlap,
      next.slice(start, end.b + overlap),
    );
    const changed = step.apply(doc).doc;
    if (changed && sameJSON(shownContent(changed), content)) tr.step(step);
    else tr.replaceWith(0, doc.content.size, next.content);
  }
  return tr.setMeta(asIs, true).setMeta("addToHistory", false);
}

const typed =
  (change: (tr: Transaction) => Transaction | null): Command =>
  (state, dispatch) => {
    const transaction = change(state.tr);
    if (transaction) dispatch?.(transaction.scrollIntoView());
    return transaction !== null;
  };

/** Undo and Redo are the text's own while it is edited, also when it has
 * nothing left to undo: the deck's would act behind the caret. */
const textOnly =
  (command: Command): Command =>
  (state, dispatch) => {
    command(state, dispatch);
    return true;
  };

/** Past the first or last line of a text that starts or ends with another
 * block than a paragraph, the arrows open an empty paragraph there. */
const pastEdge =
  (direction: 1 | -1): Command =>
  (state, dispatch, view) => {
    const { $from, empty } = state.selection;
    const { doc } = state;
    if (!empty || $from.depth === 0) return false;
    const edge = (count: number) => (direction < 0 ? 0 : count - 1);
    if ($from.index(0) !== edge(doc.childCount)) return false;
    const block = $from.node(1);
    // The library goes from a table to the paragraph beside it.
    if (
      (block.type === nodes.list || block.type === nodes.table) &&
      $from.index(1) !== edge(block.childCount)
    )
      return false;
    return (
      view?.endOfTextblock(direction < 0 ? "up" : "down", state) === true &&
      typed((tr) => paragraphBeside(tr, direction))(state, dispatch)
    );
  };

/** Leaves a code block, where Enter is a line of the code. */
const leaveCode: Command = (state, dispatch) => {
  const { $from } = state.selection;
  if ($from.parent.type !== nodes.code_block) return false;
  const { tr } = state;
  tr.insert($from.after(), nodes.paragraph.create());
  dispatch?.(caretAt(tr, $from.after() + 1).scrollIntoView());
  return true;
};

const either =
  (first: Command, second: Command): Command =>
  (state, dispatch, view) =>
    first(state, dispatch, view) || second(state, dispatch, view);

const goToEnd = (direction: 1 | -1) =>
  typed((tr) => caretAt(tr, textEnd(tr.doc, direction)));
const selectToEnd = (direction: 1 | -1) =>
  typed((tr) =>
    tr.setSelection(
      TextSelection.create(
        tr.doc,
        tr.selection.anchor,
        textEnd(tr.doc, direction),
      ),
    ),
  );

/** The arrows over selected cells; `Shift` extends the selection. */
const cellKeys = keymap(
  Object.fromEntries(
    (
      [
        ["ArrowLeft", "horiz", -1],
        ["ArrowRight", "horiz", 1],
        ["ArrowUp", "vert", -1],
        ["ArrowDown", "vert", 1],
      ] as const
    ).flatMap(([key, axis, direction]) =>
      [false, true].map((extend) => [
        extend ? `Shift-${key}` : key,
        typed((tr) => leaveCells(tr, axis, direction, extend)),
      ]),
    ),
  ),
);

const editingKeys = keymap({
  Enter: typed((tr) => endLine(tr, "block")),
  "Shift-Enter": typed((tr) => endLine(tr, "line")),
  "Mod-Enter": leaveCode,
  Backspace: typed((tr) => deleteBeside(tr, -1)),
  "Shift-Backspace": typed((tr) => deleteBeside(tr, -1)),
  Delete: typed((tr) => deleteBeside(tr, 1)),
  ArrowLeft: typed((tr) => crossLabelEdge(tr, -1)),
  ArrowRight: typed((tr) => crossLabelEdge(tr, 1)),
  ArrowUp: either(pastEdge(-1), toNextRow(-1)),
  ArrowDown: either(pastEdge(1), toNextRow(1)),
  "Shift-ArrowUp": toNextRow(-1, true),
  "Shift-ArrowDown": toNextRow(1, true),
  Home: toRowEdge(-1),
  End: toRowEdge(1),
  "Shift-Home": toRowEdge(-1, true),
  "Shift-End": toRowEdge(1, true),
  "Cmd-ArrowLeft": toRowEdge(-1),
  "Cmd-ArrowRight": toRowEdge(1),
  "Shift-Cmd-ArrowLeft": toRowEdge(-1, true),
  "Shift-Cmd-ArrowRight": toRowEdge(1, true),
  "Mod-a": typed((tr) => tr.setSelection(new WholeText(tr.doc))),
  "Mod-Home": goToEnd(-1),
  "Mod-End": goToEnd(1),
  "Shift-Mod-Home": selectToEnd(-1),
  "Shift-Mod-End": selectToEnd(1),
  "Cmd-ArrowUp": goToEnd(-1),
  "Cmd-ArrowDown": goToEnd(1),
  "Shift-Cmd-ArrowUp": selectToEnd(-1),
  "Shift-Cmd-ArrowDown": selectToEnd(1),
  "Mod-z": textOnly(undoNoScroll),
  "Shift-Mod-z": textOnly(redoNoScroll),
  "Mod-y": textOnly(redoNoScroll),
});

/** Opens the editor in `host`, an empty element at the slide's corner. */
export function createSlideTextView(
  host: HTMLElement,
  options: SlideTextOptions,
): SlideTextView {
  const document = host.ownerDocument;
  const root = host.shadowRoot ?? host.attachShadow({ mode: "open" });
  const made = (tag: "div" | "style", className = "") => {
    const element = document.createElement(tag);
    element.className = className;
    return element;
  };
  const style = made("style");
  style.textContent = slideStyle + slideTextEditorStyle;
  // The kit's rules find the block by the page and the column it is in.
  const page = made("div", "slide");
  const column = made("div", "column");
  const block = made("div", "block text");
  column.append(block);
  page.append(column);
  root.replaceChildren(style, page);

  const setFrame = (frame: SlideTextFrame) => {
    // The host is the slide's corner and has its scale, so the browser rounds
    // the block's place as it does on the slide.
    page.style.left = `${frame.x}px`;
    page.style.top = `${frame.y}px`;
    page.style.width = `${frame.width + 2 * paperEdge}px`;
    page.style.height = `${frame.height + 2 * paperEdge}px`;
    block.style.minHeight = `${frame.height}px`;
    column.classList.toggle("compact", frame.compact);
    if (frame.smallTextSize === null)
      column.style.removeProperty("--small-text-size");
    else column.style.setProperty("--small-text-size", frame.smallTextSize);
    for (const size of ["small", "large"] as const)
      block.classList.toggle(size, frame.size === size);
    block.classList.toggle("dimmed", frame.dimmed);
  };
  setFrame(options.frame);

  let stored = options.content;
  let forms = "";
  let placeTimer: ReturnType<typeof setTimeout> | undefined;

  const showForms = (state: EditorState) => {
    const next = textFormState(state);
    const { selected, available, language, color, start, table } = next;
    const key = JSON.stringify([
      [...selected],
      [...available],
      language && [language.value ?? null, language.value === undefined],
      color && [color.value ?? null],
      start,
      table,
    ]);
    if (key === forms) return;
    forms = key;
    options.onForms(next);
  };
  const shownNow = (state: EditorState) => {
    const tr = leavePlace(state) ?? state.tr;
    const dragged = draggedWidths(state);
    return shownContent((dragged ? setWidths(tr, dragged) : tr).doc);
  };

  const showContent = (shown: TextContent) =>
    options.onShown(sameJSON(shown, stored) ? null : shown);

  const apply = (transaction: Transaction, form = false) => {
    const next = view.state.apply(transaction);
    if (
      next.doc !== view.state.doc ||
      draggedWidths(next) !== draggedWidths(view.state)
    ) {
      const shown = shownNow(next);
      const content = storedContent(shown);
      if (next.doc !== view.state.doc && !sameJSON(content, stored)) {
        // Refused, the editor keeps the text it had.
        if (!options.onChange(content, form)) {
          view.updateState(view.state);
          return;
        }
        stored = content;
      }
      showContent(shown);
    }
    view.updateState(next);
    showForms(next);
  };
  /** Carries out a change as its own step for Undo: typing before and after
   * it is not part of it. */
  const once = (transaction: Transaction) => {
    apply(closeHistory(transaction).scrollIntoView(), true);
    apply(closeHistory(view.state.tr.setStoredMarks(view.state.storedMarks)));
  };
  const run = (command: TextCommand) => {
    const transaction = commandTransaction(view.state, command);
    if (transaction) once(transaction);
  };

  const clipboard = (event: ClipboardEvent, cut: boolean) => {
    const { state } = view;
    if (!event.clipboardData) return false;
    event.preventDefault();
    if (state.selection.empty) return true;
    event.clipboardData.clearData();
    copyText(state, event.clipboardData);
    if (cut) apply(deleteSelected(state.tr).scrollIntoView());
    return true;
  };
  const insert = (state: EditorState, text: string) => {
    // A text longer than any block holds is offered in one piece, for the
    // deck to refuse with its reason, before any work is spent on it.
    if (scalarCount(text) > deckLimits.textCharacters)
      options.onChange(plainContent(text), false);
    else apply(typeText(state.tr, text).scrollIntoView());
  };

  // The library hears a button let go over the editor only. One let go
  // elsewhere is passed on, so no selection goes on without a button.
  const passRelease = (event: MouseEvent) => {
    if (event.composedPath().includes(root)) return;
    const { clientX, clientY, button } = event;
    root.dispatchEvent(new MouseEvent("mouseup", { clientX, clientY, button }));
  };
  document.addEventListener("mouseup", passRelease, true);

  const events = new Plugin({
    props: {
      attributes: {
        role: "textbox",
        "aria-multiline": "true",
        "aria-label": "Text",
        "aria-description":
          "Shift and Tab, or Alt and F10, go to the text tools. In a table Tab goes to the next cell, and Shift and Tab to the one before. Escape ends the edit.",
      },
      handleKeyDown(_, event) {
        const plain = !(event.ctrlKey || event.metaKey || event.altKey);
        if (event.key === "Escape" && plain) {
          event.stopPropagation();
          options.onLeave();
          return true;
        }
        if (event.key === "Tab" && plain) {
          const cell = toCell(view.state.tr, event.shiftKey ? -1 : 1);
          if (cell?.docChanged) once(cell);
          else if (cell) apply(cell.scrollIntoView());
          else if (event.shiftKey) options.onTools();
          return cell !== null || event.shiftKey;
        }
        if (event.key === "F10" && event.altKey && !event.shiftKey) {
          options.onTools();
          return true;
        }
        const key = event.key.toLowerCase();
        const command = event.metaKey !== event.ctrlKey && !event.altKey;
        if (command && !event.shiftKey && (key === "b" || key === "i")) {
          run({ kind: "form", form: key === "b" ? "bold" : "italic" });
          return true;
        }
        return false;
      },
      handleDOMEvents: {
        input(_, event) {
          const { selection, doc } = view.state;
          markTypingAcknowledgement(
            event,
            selection.empty && selection.eq(Selection.atEnd(doc)),
          );
          return false;
        },
        beforeinput(_, event) {
          const { inputType, data, isComposing } = event;
          if (inputType === "historyUndo" || inputType === "historyRedo") {
            event.preventDefault();
            (inputType === "historyUndo" ? undoNoScroll : redoNoScroll)(
              view.state,
              apply,
            );
            return true;
          }
          // The text has the forms its tools give, and no other.
          if (inputType.startsWith("format")) {
            event.preventDefault();
            return true;
          }
          if (isComposing || view.composing) return false;
          const { selection, tr } = view.state;
          if (inputType.startsWith("delete")) {
            // A browser takes cells apart.
            const direction = inputType.endsWith("Forward") ? 1 : -1;
            if (!holdsCells(selection) && !besideCell(tr, direction))
              return false;
            event.preventDefault();
            apply((deleteBeside(tr, direction) ?? tr).scrollIntoView());
            return true;
          }
          if (inputType !== "insertText" || !data) return false;
          const { $from, empty } = selection;
          if (
            empty &&
            !isLabel($from.nodeBefore) &&
            !isLabel($from.nodeAfter) &&
            !(isLabel($from.parent) && $from.parentOffset === 0) &&
            !endsUndrawn($from.nodeBefore?.text)
          )
            return false;
          event.preventDefault();
          apply(typeOver(tr, data).scrollIntoView());
          return true;
        },
        compositionstart() {
          clearTimeout(placeTimer);
          // The library reads a caret that a key moved a moment after the
          // key, and the browser composes where it shows the caret.
          const { doc, tr, selection } = view.state;
          const shown = shownSelection(view);
          if (
            shown &&
            selection instanceof TextSelection &&
            !(
              sameToBrowser(doc, shown.anchor, selection.anchor) &&
              sameToBrowser(doc, shown.head, selection.head)
            )
          )
            apply(
              tr.setSelection(
                TextSelection.create(doc, shown.anchor, shown.head),
              ),
            );
          const held = holdPlace(view.state);
          if (held) apply(held);
          return false;
        },
        compositionend() {
          // The library reads the composed text a moment after the event.
          clearTimeout(placeTimer);
          placeTimer = setTimeout(() => {
            const transaction = view.composing ? null : leavePlace(view.state);
            if (transaction) apply(transaction);
          }, 30);
          return false;
        },
        // The browser would drag the text of the last cell alone.
        dragstart(_, event) {
          if (holdsCells(view.state.selection)) event.preventDefault();
          return event.defaultPrevented;
        },
        copy: (_, event) => clipboard(event, false),
        cut: (_, event) => clipboard(event, true),
        paste(_, event) {
          if (!event.clipboardData) return false;
          event.preventDefault();
          const text = outsideText(event.clipboardData);
          if (scalarCount(text) > deckLimits.textCharacters)
            insert(view.state, text);
          else {
            const transaction = pasteText(view.state, event.clipboardData);
            if (transaction) apply(transaction.scrollIntoView());
          }
          return true;
        },
        drop(_, event) {
          // Text dragged within the block is the library's to move.
          if (view.dragging || !event.dataTransfer) return false;
          // An Incident panel record dropped here is the canvas's.
          if (event.dataTransfer.types.includes(recordDragType)) return true;
          event.preventDefault();
          event.stopPropagation();
          const place = view.posAtCoords({
            left: event.clientX,
            top: event.clientY,
          });
          const text = outsideText(event.dataTransfer);
          if (!place || text === "") return true;
          const { state } = view;
          const near = Selection.near(state.doc.resolve(place.pos));
          insert(state.apply(state.tr.setSelection(near)), text);
          view.focus();
          return true;
        },
      },
      // Typed over cells or tables, which the library does in the last one.
      handleTextInput(_view, _from, _to, text) {
        const { selection, tr } = view.state;
        if (!holdsCells(selection)) return false;
        apply(typeOver(tr, text).scrollIntoView());
        return true;
      },
      handleDrop(_, event, _slice, moved) {
        const place = view.posAtCoords({
          left: event.clientX,
          top: event.clientY,
        });
        const transaction =
          place && dropText(view.state, place.pos, moved !== false);
        if (!transaction) return false;
        apply(transaction.scrollIntoView());
        view.focus();
        return true;
      },
    },
  });

  const start = EditorState.create({
    doc: editorDocument(options.content),
    plugins: [
      columnEdges(once),
      events,
      cellKeys,
      editingKeys,
      history(),
      placeholderPlugin,
      slideTextDrawing,
      slideTextUpkeep,
      tableEditing(),
      slideTextSelections,
    ],
  });
  const view = new EditorView(
    { mount: block },
    {
      state: start.apply(start.tr.setSelection(Selection.atEnd(start.doc))),
      dispatchTransaction: (transaction) => apply(transaction),
    },
  );
  const corner = block.getBoundingClientRect();
  const scale = corner.width / options.frame.width || 1;
  const pressed =
    options.at &&
    view.posAtCoords({
      left: corner.left + options.at.x * scale,
      top: corner.top + options.at.y * scale,
    });
  if (pressed)
    apply(
      view.state.tr.setSelection(
        TextSelection.near(view.state.doc.resolve(pressed.pos)),
      ),
    );
  showContent(shownNow(view.state));
  showForms(view.state);

  return {
    setContent(content) {
      if (sameJSON(content, stored)) return;
      stored = content;
      apply(contentTransaction(view.state, content));
    },
    setFrame,
    run,
    focus: () => view.focus(),
    destroy() {
      clearTimeout(placeTimer);
      document.removeEventListener("mouseup", passRelease, true);
      view.destroy();
      root.replaceChildren();
    },
  };
}
