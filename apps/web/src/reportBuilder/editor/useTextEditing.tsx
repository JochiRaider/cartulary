// One text block's edit in place (Design §13.2): the editor over the block,
// what the slide draws under it, and the ribbon's text tools. The slide kit
// goes on drawing the slide, with the block's place filled by what the editor
// shows, so everything around the block stays where the kit puts it; only the
// block's own drawing is hidden under the editor's.

import type { Slide, TextBlock, TextContent } from "@cartulary/slide-kit";
import {
  type FocusEvent,
  type ReactNode,
  useEffect,
  useMemo,
  useRef,
  useState,
} from "react";

import type { DeckEdit } from "../model/DeckController";
import { setTextContent } from "../model/deckEdits";
import { sameJSON } from "../model/deckMerge";
import type { Point, SlideGeometry } from "./canvasGeometry";
import type SlideTextEditor from "./slideText/SlideTextEditor";
import type { SlideTextHandle } from "./slideText/SlideTextEditor";
import type { TextFormState } from "./textForms";
import { TextTools } from "./textTools";

// The editor library is a module of its own. As with the diagram text field,
// its load starts with the builder's and beside it: the builder shows without
// waiting for the library, and a connection lost afterwards cannot keep text
// from being edited.
const slideTextEditor = import("./slideText/SlideTextEditor");

/** The text block in edit. The object stands for this one edit. */
export interface TextEdit {
  readonly id: string;
  /** Where the block was pressed, in pixels of the slide from its corner;
   * null when a key or a command opened it. */
  readonly at: Point | null;
}

/** The slide with one text block's content replaced. */
function withContent(slide: Slide, id: string, content: TextContent): Slide {
  return {
    ...slide,
    rows: slide.rows.map((row) => ({
      ...row,
      columns: row.columns.map((column) => ({
        ...column,
        blocks: column.blocks.map((block) =>
          block.block_id === id && block.kind === "text"
            ? { ...block, text: { ...block.text, content } }
            : block,
        ),
      })),
    })),
  };
}

export function useTextEditing({
  slide,
  edit,
  block,
  run,
  onEnd,
}: {
  readonly slide: Slide;
  readonly edit: TextEdit | null;
  /** The block of `edit` as the deck holds it; null when there is none. */
  readonly block: TextBlock | null;
  readonly run: (edit: DeckEdit) => boolean;
  /** The edit is over; `focusBlock` sends focus to the block. */
  readonly onEnd: (focusBlock: boolean) => void;
}) {
  const editor = useRef<SlideTextHandle>(null);
  const text = useRef<HTMLDivElement>(null);
  const tools = useRef<HTMLDivElement>(null);
  const [Editor, setEditor] = useState<typeof SlideTextEditor | null>(null);
  const [failure, setFailure] = useState<{ readonly error: unknown } | null>(
    null,
  );
  // What the open editor shows. The content is null while it is the block's
  // own, and another one while the caret keeps an empty line or badge that
  // the block does not hold.
  const [open, setOpen] = useState<{
    readonly edit: TextEdit;
    readonly content: TextContent | null;
  } | null>(null);
  const [forms, setForms] = useState<{
    readonly edit: TextEdit;
    readonly state: TextFormState;
  } | null>(null);

  useEffect(() => {
    let mounted = true;
    slideTextEditor.then(
      (module) => {
        if (mounted) setEditor(() => module.default);
      },
      (error: unknown) => {
        if (mounted) setFailure({ error });
      },
    );
    return () => {
      mounted = false;
    };
  }, []);

  const now = block === null ? null : edit;
  if (now !== null && failure !== null) throw failure.error;
  const shown = open !== null && open.edit === now ? open : null;
  const shownContent = shown?.content ?? null;
  const editedId = now?.id ?? null;
  // One slide for as long as it shows the same: the canvas draws a new one.
  const drawn = useMemo(
    () =>
      editedId !== null && shownContent !== null
        ? withContent(slide, editedId, shownContent)
        : slide,
    [slide, editedId, shownContent],
  );

  /** Ends the edit once focus is in neither the text nor its tools. */
  const onBlur = (event: FocusEvent<HTMLElement>) => {
    // Without a next element, focus either left the page's controls or is
    // still here: a window that loses focus gives it back to the same one.
    const next = event.relatedTarget ?? document.activeElement;
    const within = [text, tools].some((part) => part.current?.contains(next));
    if (!within) onEnd(false);
  };

  return {
    /** The block in edit. */
    active: editedId,
    /** The slide to draw. */
    drawn,
    /** The block whose own drawing the editor's covers. */
    covered: shown === null ? null : editedId,
    /** The editor, over the slide at its scale. */
    editor: (geometry: SlideGeometry, scale: number): ReactNode => {
      const frame = now === null ? undefined : geometry.texts.get(now.id);
      if (now === null || block === null || !frame || Editor === null)
        return null;
      return (
        // biome-ignore lint/a11y/noStaticElementInteractions: it only hears that focus left the text inside.
        <div className="rb-canvas-text-layer" onBlur={onBlur} ref={text}>
          <Editor
            at={now.at}
            content={block.text.content}
            frame={{
              ...frame.rect,
              size: block.text.size,
              dimmed: block.dimmed,
              compact: frame.compact,
              smallTextSize: frame.smallTextSize,
            }}
            onChange={(content, form) =>
              run((document) => setTextContent(document, now.id, content, form))
            }
            onForms={(state) => setForms({ edit: now, state })}
            onLeave={() => onEnd(true)}
            onShown={(content) =>
              setOpen((before) =>
                before?.edit === now && sameJSON(before.content, content)
                  ? before
                  : { edit: now, content },
              )
            }
            onTools={() =>
              tools.current
                ?.querySelector<HTMLElement>("button:not(:disabled)")
                ?.focus()
            }
            ref={editor}
            scale={scale}
          />
        </div>
      );
    },
    /** The ribbon's text tools; null while no text is in edit. */
    tools: (children: ReactNode): ReactNode =>
      now === null ? null : (
        <TextTools
          forms={forms !== null && forms.edit === now ? forms.state : null}
          onBlur={onBlur}
          onCommand={(command) => {
            editor.current?.run(command);
            editor.current?.focus();
          }}
          onDone={() => onEnd(true)}
          onReturn={() => editor.current?.focus()}
          ref={tools}
        >
          {children}
        </TextTools>
      ),
  };
}
