// The open deck's header band (Design §13.2): Back to decks, the deck title
// edited in place, the save state at all times, Undo, Redo, Present and
// Export PDF. Viewers get Present and the deck's past exports. Undo, Redo and
// Present stay in the Tab order when they cannot act, announced as
// unavailable, and do nothing then.

import { reportBuilderTestId } from "@cartulary/ui-contracts";
import {
  type KeyboardEvent,
  type RefObject,
  useLayoutEffect,
  useRef,
  useState,
} from "react";

import type { EditRefusal } from "../model/deckEdits";
import type { SaveState } from "../model/savePolicy";

export interface DeckHeaderProps {
  readonly title: string;
  readonly saveState: SaveState;
  /** The deck's title awaits a pick, as one of the save state's unresolved. */
  readonly titleWaiting: boolean;
  /** Edit controls: false for viewers and decks that cannot be edited now. */
  readonly writable: boolean;
  readonly canUndo: boolean;
  readonly canRedo: boolean;
  readonly canPresent: boolean;
  readonly presentRef: RefObject<HTMLButtonElement | null>;
  readonly onBack: () => void;
  readonly onRename: (title: string) => EditRefusal | null;
  readonly onUndo: () => void;
  readonly onRedo: () => void;
  readonly onPresent: () => void;
  readonly onExports: () => void;
}

/** What awaits a pick: the title, and the slides. */
function waiting(unresolved: number, title: boolean) {
  const slides = unresolved - (title ? 1 : 0);
  const named =
    slides > 0 ? `${slides} ${slides === 1 ? "slide" : "slides"}` : "";
  if (!title) return `${named} waiting`;
  return named === "" ? "Title waiting" : `Title and ${named} waiting`;
}

function DeckTitle({
  title,
  writable,
  onRename,
}: Pick<DeckHeaderProps, "title" | "writable" | "onRename">) {
  const [draft, setDraft] = useState<string | null>(null);
  const buttonRef = useRef<HTMLButtonElement>(null);
  const inputRef = useRef<HTMLInputElement>(null);
  const returnFocus = useRef(false);
  const shown = title === "" ? "Untitled deck" : title;

  useLayoutEffect(() => {
    if (draft !== null) return;
    if (returnFocus.current) buttonRef.current?.focus();
    returnFocus.current = false;
  }, [draft]);
  const editing = draft !== null && writable;
  useLayoutEffect(() => {
    if (editing) inputRef.current?.focus();
  }, [editing]);

  /** Keeps the text; the editor stays open only when the title is refused. */
  const leave = (focusTitle: boolean) => {
    if (draft === null) return;
    const refusal = draft === title ? null : onRename(draft);
    if (refusal !== null) return;
    returnFocus.current = focusTitle;
    setDraft(null);
  };
  const onKeyDown = (event: KeyboardEvent<HTMLInputElement>) => {
    if (event.key !== "Enter" && event.key !== "Escape") return;
    event.preventDefault();
    // Design §8.5 row 12: leave the editor, keeping its text.
    event.stopPropagation();
    leave(true);
  };

  if (!writable)
    return (
      <h2 className="rb-deck-title" data-testid={reportBuilderTestId("title")}>
        {shown}
      </h2>
    );
  return (
    <h2 className="rb-deck-title">
      {editing ? (
        <input
          ref={inputRef}
          aria-label="Deck title"
          className="rb-input"
          data-testid={reportBuilderTestId("title-input")}
          value={draft}
          onBlur={() => leave(false)}
          onChange={(event) => setDraft(event.currentTarget.value)}
          onKeyDown={onKeyDown}
        />
      ) : (
        <button
          ref={buttonRef}
          className="rb-button rb-button--quiet"
          data-testid={reportBuilderTestId("title")}
          type="button"
          onClick={() => setDraft(title)}
        >
          {shown}
        </button>
      )}
    </h2>
  );
}

export function DeckHeader(props: DeckHeaderProps) {
  const { saveState, writable } = props;
  const conflict = saveState.label === "Conflict";
  return (
    <header
      className="rb-deck-header"
      data-testid={reportBuilderTestId("header")}
    >
      <button
        className="rb-button rb-button--quiet"
        data-testid={reportBuilderTestId("back")}
        type="button"
        onClick={props.onBack}
      >
        Back to decks
      </button>
      <DeckTitle
        title={props.title}
        writable={writable}
        onRename={props.onRename}
      />
      <span className={`rb-save-state${conflict ? " rb-conflict" : ""}`}>
        <span
          data-save-state={saveState.label.toLowerCase()}
          data-testid={reportBuilderTestId("save-state")}
        >
          {saveState.label}
        </span>
        {saveState.label === "Conflict" && saveState.unresolved > 0 ? (
          <span className="rb-muted">
            {waiting(saveState.unresolved, props.titleWaiting)}
          </span>
        ) : null}
      </span>
      <div className="rb-toolbar">
        {writable ? (
          <>
            <button
              aria-disabled={props.canUndo ? undefined : true}
              className="rb-button"
              data-testid={reportBuilderTestId("undo")}
              type="button"
              onClick={props.canUndo ? props.onUndo : undefined}
            >
              Undo
            </button>
            <button
              aria-disabled={props.canRedo ? undefined : true}
              className="rb-button"
              data-testid={reportBuilderTestId("redo")}
              type="button"
              onClick={props.canRedo ? props.onRedo : undefined}
            >
              Redo
            </button>
          </>
        ) : null}
        <button
          ref={props.presentRef}
          aria-disabled={props.canPresent ? undefined : true}
          className="rb-button"
          data-testid={reportBuilderTestId("present")}
          type="button"
          onClick={props.canPresent ? props.onPresent : undefined}
        >
          Present
        </button>
        {writable ? (
          <button
            className="rb-button rb-button--primary"
            data-testid={reportBuilderTestId("export")}
            type="button"
            onClick={props.onExports}
          >
            Export PDF
          </button>
        ) : (
          <button
            className="rb-button"
            data-testid={reportBuilderTestId("past-exports")}
            type="button"
            onClick={props.onExports}
          >
            Past exports
          </button>
        )}
      </div>
    </header>
  );
}
