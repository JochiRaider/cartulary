// The diagram text field's editor (design §13.2): a CodeMirror view with
// each line's number, a mark at the line a fault names, the words of
// diagramTextTokens set apart, and the suggestions of diagramTextWords.
// Tab is not bound, so it moves focus on, and Escape is bound only while
// the suggestion list is open, so it otherwise reaches the drawer (§8.5).
// Undo inside the field is the field's own, as a text box's is.

import { diagramHeaderType } from "@cartulary/slide-kit";
import { reportBuilderTestId } from "@cartulary/ui-contracts";
import {
  autocompletion,
  type CompletionContext,
  type CompletionResult,
} from "@codemirror/autocomplete";
import { history, historyKeymap, standardKeymap } from "@codemirror/commands";
import {
  Annotation,
  Compartment,
  EditorState,
  type Extension,
  type RangeSet,
  RangeSetBuilder,
  type RangeValue,
  StateEffect,
  StateField,
  Transaction,
} from "@codemirror/state";
import {
  type BlockInfo,
  Decoration,
  type DecorationSet,
  EditorView,
  GutterMarker,
  gutter,
  keymap,
  lineNumberMarkers,
  lineNumbers,
  tooltips,
  ViewPlugin,
  type ViewUpdate,
} from "@codemirror/view";

import { diagramLineTokens } from "./diagramTextTokens";
import { diagramTextSuggestions } from "./diagramTextWords";

/** The lines the field marks, counted from 1; null marks none. */
export interface DiagramTextMarks {
  /** The line a fault names: the diagram is not drawn. */
  readonly invalid: number | null;
  /** The first line the drawing editor cannot read: the diagram is drawn. */
  readonly unread: number | null;
}

/** The field's accessible name, description and validity. */
export interface DiagramTextAttributes {
  readonly labelledBy: string;
  readonly describedBy: string | null;
  readonly invalid: boolean;
}

export interface DiagramTextView {
  /** Shows text that changed outside the field, keeping the caret's place. */
  setText(text: string): void;
  setMarks(marks: DiagramTextMarks): void;
  setAttributes(attributes: DiagramTextAttributes): void;
  destroy(): void;
}

type MarkKind = keyof DiagramTextMarks;

const setMarks = StateEffect.define<DiagramTextMarks>();
const marks = StateField.define<DiagramTextMarks>({
  create: () => ({ invalid: null, unread: null }),
  update(value, transaction) {
    for (const effect of transaction.effects)
      if (effect.is(setMarks)) return effect.value;
    return value;
  },
});

// The marked lines the text still holds, in line order.
function markedLines(state: EditorState): { kind: MarkKind; line: number }[] {
  const { invalid, unread } = state.field(marks);
  const found: { kind: MarkKind; line: number }[] = [];
  if (invalid !== null) found.push({ kind: "invalid", line: invalid });
  if (unread !== null && unread !== invalid)
    found.push({ kind: "unread", line: unread });
  return found
    .filter(({ line }) => line >= 1 && line <= state.doc.lines)
    .sort((left, right) => left.line - right.line);
}

const lineClasses: Readonly<Record<MarkKind, Decoration>> = {
  invalid: Decoration.line({
    class: "rb-diagram-line rb-diagram-line--invalid",
  }),
  unread: Decoration.line({ class: "rb-diagram-line rb-diagram-line--unread" }),
};

// The cue other than color: a marker beside the line's number.
// A press on a line's number or on the marker beside it puts the caret at
// that line's start, where a message that names the line sends the analyst.
const pressLine = {
  mousedown(view: EditorView, line: BlockInfo, event: Event): boolean {
    if (!(event instanceof MouseEvent) || event.button !== 0) return false;
    view.dispatch({ selection: { anchor: line.from }, scrollIntoView: true });
    view.focus();
    return true;
  },
};

class LineMark extends GutterMarker {
  constructor(
    readonly kind: MarkKind,
    readonly line: number,
  ) {
    super();
  }
  override eq(other: LineMark) {
    return other.kind === this.kind && other.line === this.line;
  }
  override toDOM() {
    const mark = document.createElement("span");
    mark.className = `rb-diagram-mark rb-diagram-mark--${this.kind}`;
    mark.dataset.testid = reportBuilderTestId("diagram-line-mark");
    mark.dataset.line = String(this.line);
    mark.dataset.kind = this.kind;
    return mark;
  }
}

// The marked line's number takes the mark's color.
class NumberMark extends GutterMarker {
  override elementClass: string;
  constructor(kind: MarkKind) {
    super();
    this.elementClass = `rb-diagram-number--${kind}`;
  }
  override eq(other: NumberMark) {
    return other.elementClass === this.elementClass;
  }
}
const numberMarks: Readonly<Record<MarkKind, NumberMark>> = {
  invalid: new NumberMark("invalid"),
  unread: new NumberMark("unread"),
};

function ranges<Value extends RangeValue>(
  state: EditorState,
  value: (kind: MarkKind, line: number) => Value,
): RangeSet<Value> {
  const builder = new RangeSetBuilder<Value>();
  for (const { kind, line } of markedLines(state)) {
    const from = state.doc.line(line).from;
    builder.add(from, from, value(kind, line));
  }
  return builder.finish();
}

const lineMarks: Extension = [
  marks,
  EditorView.decorations.compute([marks, "doc"], (state) =>
    ranges(state, (kind) => lineClasses[kind]),
  ),
  lineNumberMarkers.compute([marks, "doc"], (state) =>
    ranges(state, (kind) => numberMarks[kind]),
  ),
  gutter({
    class: "rb-diagram-marks",
    markers: (view) =>
      ranges(view.state, (kind, line) => new LineMark(kind, line)),
    domEventHandlers: pressLine,
  }),
];

const tokenClasses = {
  keyword: Decoration.mark({ class: "rb-diagram-keyword" }),
  comment: Decoration.mark({ class: "rb-diagram-comment" }),
} as const;

// The line that holds the text's first word, and the type that word begins.
function header(state: EditorState): { line: number; text: string } | null {
  for (let number = 1; number <= state.doc.lines; number += 1) {
    const text = state.doc.line(number).text;
    if (text.trim() !== "" && !/^\s*%%/.test(text))
      return { line: number, text };
  }
  return null;
}

function tokens(view: EditorView): DecorationSet {
  const builder = new RangeSetBuilder<Decoration>();
  const first = header(view.state);
  const type = first === null ? null : diagramHeaderType(first.text);
  for (const { from, to } of view.visibleRanges) {
    for (let position = from; position <= to; ) {
      const line = view.state.doc.lineAt(position);
      for (const token of diagramLineTokens(
        line.text,
        type,
        line.number === first?.line,
      ))
        builder.add(
          line.from + token.from,
          line.from + token.to,
          tokenClasses[token.kind],
        );
      position = line.to + 1;
    }
  }
  return builder.finish();
}

const tokenMarks = ViewPlugin.fromClass(
  class {
    decorations: DecorationSet;
    constructor(view: EditorView) {
      this.decorations = tokens(view);
    }
    update(update: ViewUpdate) {
      if (update.docChanged || update.viewportChanged)
        this.decorations = tokens(update.view);
    }
  },
  { decorations: (plugin) => plugin.decorations },
);

function suggest(context: CompletionContext): CompletionResult | null {
  const found = diagramTextSuggestions(
    context.state.doc.toString(),
    context.pos,
    context.explicit,
  );
  return found === null
    ? null
    : {
        from: found.from,
        to: found.to,
        // The entries are already those the word begins, in the text's order.
        filter: false,
        options: found.entries.map(({ label, insert }) => ({
          label,
          apply: insert,
        })),
      };
}

// The suggestion list keeps clear of the window's edges.
const listEdge = 8;
const listSpace = tooltips({
  tooltipSpace: (view) => {
    const window = view.dom.ownerDocument.defaultView;
    return {
      top: listEdge,
      left: listEdge,
      bottom: (window?.innerHeight ?? 0) - listEdge,
      right: (window?.innerWidth ?? 0) - listEdge,
    };
  },
});

// A change the field did not make: the deck's text, shown.
const fromDeck = Annotation.define<true>();

// The least change that turns one text into the other, so the caret and the
// field's own undo steps keep their places around it.
function difference(from: string, to: string) {
  let start = 0;
  const limit = Math.min(from.length, to.length);
  while (start < limit && from[start] === to[start]) start += 1;
  let end = 0;
  while (
    end < limit - start &&
    from[from.length - 1 - end] === to[to.length - 1 - end]
  )
    end += 1;
  return {
    from: start,
    to: from.length - end,
    insert: to.slice(start, to.length - end),
  };
}

const contentAttributes = ({
  labelledBy,
  describedBy,
  invalid,
}: DiagramTextAttributes) =>
  EditorView.contentAttributes.of({
    "aria-labelledby": labelledBy,
    ...(describedBy === null ? {} : { "aria-describedby": describedBy }),
    ...(invalid ? { "aria-invalid": "true" } : {}),
    "data-testid": reportBuilderTestId("diagram-text"),
  });

export function createDiagramTextView(options: {
  readonly parent: HTMLElement;
  readonly text: string;
  readonly attributes: DiagramTextAttributes;
  /** The analyst changed the text; false refuses the change. */
  readonly onChange: (text: string) => boolean;
  /** Focus left the text. */
  readonly onLeave: () => void;
}): DiagramTextView {
  const attributes = new Compartment();
  // The text the deck last gave or took, as the deck spells it.
  let deckText = options.text;
  // The library takes focus from a view it destroys. That is the field
  // going away, which its owner already knows, and not the analyst leaving.
  let destroyed = false;
  const view = new EditorView({
    parent: options.parent,
    doc: options.text,
    extensions: [
      lineMarks,
      lineNumbers({ domEventHandlers: pressLine }),
      history(),
      autocompletion({
        override: [suggest],
        // No entry is chosen when the list opens, so Enter ends the line
        // until an arrow key chooses one.
        selectOnOpen: false,
        // Once the list shows, the arrow keys are the list's.
        interactionDelay: 0,
        icons: false,
      }),
      listSpace,
      keymap.of([...historyKeymap, ...standardKeymap]),
      EditorView.lineWrapping,
      EditorState.phrases.of({ Completions: "Suggestions" }),
      tokenMarks,
      attributes.of(contentAttributes(options.attributes)),
      EditorView.domEventHandlers({
        blur: () => {
          if (!destroyed) options.onLeave();
        },
      }),
      EditorView.updateListener.of((update) => {
        if (
          !update.docChanged ||
          update.transactions.some((each) => each.annotation(fromDeck))
        )
          return;
        const text = update.state.doc.toString();
        if (options.onChange(text)) {
          deckText = text;
          return;
        }
        // The deck refused the change: the field shows the deck's text.
        update.view.dispatch({
          changes: update.changes.invert(update.startState.doc),
          annotations: [fromDeck.of(true), Transaction.addToHistory.of(false)],
        });
      }),
    ],
  });
  // A short text does not fill the frame, and the library takes a press
  // only on the text. A press in the frame's blank part puts the caret at
  // the text's end, as it does in any text box.
  view.dom.addEventListener("mousedown", (event) => {
    if (event.target !== view.dom || event.button !== 0) return;
    event.preventDefault();
    view.dispatch({
      selection: { anchor: view.state.doc.length },
      scrollIntoView: true,
    });
    view.focus();
  });
  return {
    setText(text) {
      if (text === deckText) return;
      deckText = text;
      const shown = view.state.doc.toString();
      if (shown === text) return;
      view.dispatch({
        changes: difference(shown, text),
        annotations: [fromDeck.of(true), Transaction.addToHistory.of(false)],
      });
    },
    setMarks(value) {
      view.dispatch({ effects: setMarks.of(value) });
    },
    setAttributes(value) {
      view.dispatch({
        effects: attributes.reconfigure(contentAttributes(value)),
      });
    },
    destroy() {
      destroyed = true;
      view.destroy();
    },
  };
}
