// The open deck's header band (Design §13.2): Back to decks, the deck title
// edited in place, the save state at all times, Undo, Redo, Present and
// Export PDF. Viewers get Present and the deck's past exports. Undo, Redo and
// Present stay in the Tab order when they cannot act, announced as
// unavailable, and do nothing then. Undo and Redo are icon buttons, named and
// tipped by their labels (Design §3.10).

import { reportBuilderTestId } from "@cartulary/ui-contracts";
import {
  type KeyboardEvent,
  type RefObject,
  useLayoutEffect,
  useRef,
  useState,
} from "react";
import { Button, IconButton } from "../../shared/controls/controls";
import { Icon } from "../../shared/controls/icons";
import { countNoun } from "../../shared/countNoun";
import { focusKey, focusTarget } from "../focusTargets";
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
  const named = slides > 0 ? countNoun(slides, "slide", "slides") : "";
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
        <Button
          tone="quiet"
          ref={buttonRef}
          data-testid={reportBuilderTestId("title")}
          {...focusTarget(focusKey.title)}
          onClick={() => setDraft(title)}
        >
          {shown}
        </Button>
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
      <Button
        tone="quiet"
        data-testid={reportBuilderTestId("back")}
        onClick={props.onBack}
      >
        Back to decks
      </Button>
      <DeckTitle
        title={props.title}
        writable={writable}
        onRename={props.onRename}
      />
      <span className={`rb-save-state${conflict ? " rb-conflict" : ""}`}>
        {/* One phrase: the label names what it is about, because the status
            strip's label beside it is the workbook's. */}
        <span>
          Deck{" "}
          <span
            data-save-state={saveState.label.toLowerCase()}
            data-testid={reportBuilderTestId("save-state")}
          >
            {saveState.label}
          </span>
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
            <IconButton
              label="Undo"
              aria-disabled={props.canUndo ? undefined : true}
              data-testid={reportBuilderTestId("undo")}
              onClick={props.canUndo ? props.onUndo : undefined}
            >
              <Icon id="undo" />
            </IconButton>
            <IconButton
              label="Redo"
              aria-disabled={props.canRedo ? undefined : true}
              data-testid={reportBuilderTestId("redo")}
              onClick={props.canRedo ? props.onRedo : undefined}
            >
              <Icon id="redo" />
            </IconButton>
          </>
        ) : null}
        <Button
          tone="secondary"
          ref={props.presentRef}
          aria-disabled={props.canPresent ? undefined : true}
          data-testid={reportBuilderTestId("present")}
          onClick={props.canPresent ? props.onPresent : undefined}
        >
          Present
        </Button>
        {writable ? (
          <Button
            tone="primary"
            data-testid={reportBuilderTestId("export")}
            onClick={props.onExports}
          >
            Export PDF
          </Button>
        ) : (
          <Button
            tone="secondary"
            data-testid={reportBuilderTestId("past-exports")}
            onClick={props.onExports}
          >
            Past exports
          </Button>
        )}
      </div>
    </header>
  );
}
