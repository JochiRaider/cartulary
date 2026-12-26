// One row of the deck list: the deck's title and last change, with Open for
// everyone and Rename, Copy and Retire for editors (Design §13.2). Rename
// edits the title in the row; Enter or Save commits, Escape or Cancel leaves.

import { reportBuilderDeckTestId } from "@cartulary/ui-contracts";
import { type KeyboardEvent, useEffect, useId, useRef } from "react";
import type { DeckListItem } from "../../services/reportCompositionClient";
import { Button } from "../../shared/controls/controls";
import { ListTimestamp } from "../../shared/listTimestamp";
import { focusKey, focusTarget } from "../focusTargets";
import { shownTitle } from "./deckListRequests";

/** The title being typed in a row, and where its save stands. */
export type RenameDraft = {
  readonly id: string;
  readonly draft: string;
  readonly busy: boolean;
  readonly problem: string | null;
};

export interface DeckRowProps {
  readonly deck: DeckListItem;
  readonly writable: boolean;
  readonly rename: RenameDraft | null;
  readonly copying: boolean;
  readonly onOpen: () => void;
  readonly onRename: () => void;
  readonly onRenameDraft: (draft: string) => void;
  readonly onRenameCommit: () => void;
  readonly onRenameCancel: () => void;
  readonly onCopy: () => void;
  readonly onRetire: () => void;
}

export function DeckRow(props: DeckRowProps) {
  const { deck, rename } = props;
  const id = deck.composition_id;
  const shown = shownTitle(deck.title);
  return (
    <li className="rb-deck-row" data-testid={reportBuilderDeckTestId(id)}>
      {rename === null || deck.retired_at !== null ? (
        <>
          <div className="rb-deck-row__text">
            <span
              className={
                shown === deck.title
                  ? "rb-deck-row__title"
                  : "rb-deck-row__title rb-muted"
              }
            >
              {shown}
            </span>
            <span className="rb-deck-row__changed rb-muted">
              {deck.retired_at !== null && <strong>Retired · </strong>}Changed{" "}
              <ListTimestamp
                data-generated-metadata="report-builder-deck-changed"
                value={deck.updated_at}
              />
            </span>
          </div>
          <div className="rb-toolbar rb-deck-row__actions">
            <Button
              tone="secondary"
              aria-label={`Open ${shown}`}
              data-testid={reportBuilderDeckTestId(id, "open")}
              {...focusTarget(focusKey.deck(id, "open"))}
              onClick={props.onOpen}
            >
              Open
            </Button>
            {props.writable && deck.retired_at === null ? (
              <>
                <Button
                  tone="quiet"
                  aria-label={`Rename ${shown}`}
                  data-testid={reportBuilderDeckTestId(id, "rename")}
                  {...focusTarget(focusKey.deck(id, "rename"))}
                  onClick={props.onRename}
                >
                  Rename
                </Button>
                <Button
                  tone="quiet"
                  aria-busy={props.copying || undefined}
                  aria-disabled={props.copying || undefined}
                  aria-label={`Copy ${shown}`}
                  data-testid={reportBuilderDeckTestId(id, "copy")}
                  {...focusTarget(focusKey.deck(id, "copy"))}
                  onClick={() => {
                    if (!props.copying) props.onCopy();
                  }}
                >
                  Copy
                </Button>
                <Button
                  tone="quiet"
                  aria-label={`Retire ${shown}`}
                  data-testid={reportBuilderDeckTestId(id, "retire")}
                  {...focusTarget(focusKey.deck(id, "retire"))}
                  onClick={props.onRetire}
                >
                  Retire
                </Button>
              </>
            ) : null}
          </div>
        </>
      ) : (
        <RenameEditor
          deckId={id}
          onCancel={props.onRenameCancel}
          onCommit={props.onRenameCommit}
          onDraft={props.onRenameDraft}
          rename={rename}
        />
      )}
    </li>
  );
}

function RenameEditor(props: {
  readonly deckId: string;
  readonly rename: RenameDraft;
  readonly onDraft: (draft: string) => void;
  readonly onCommit: () => void;
  readonly onCancel: () => void;
}) {
  const { deckId, rename } = props;
  const problemId = useId();
  const input = useRef<HTMLInputElement>(null);
  useEffect(() => {
    input.current?.focus();
    input.current?.select();
  }, []);
  const keyDown = (event: KeyboardEvent<HTMLFormElement>) => {
    if (event.key !== "Escape" || event.nativeEvent.isComposing) return;
    event.preventDefault();
    event.stopPropagation();
    if (!rename.busy) props.onCancel();
  };
  return (
    <form
      aria-busy={rename.busy || undefined}
      className="rb-deck-row__rename"
      noValidate
      onKeyDown={keyDown}
      onSubmit={(event) => {
        event.preventDefault();
        if (!rename.busy) props.onCommit();
      }}
    >
      <input
        aria-describedby={rename.problem === null ? undefined : problemId}
        aria-invalid={rename.problem === null ? undefined : true}
        aria-label="Deck title"
        className="rb-input"
        data-testid={reportBuilderDeckTestId(deckId, "rename-input")}
        onChange={(event) => props.onDraft(event.currentTarget.value)}
        readOnly={rename.busy}
        ref={input}
        type="text"
        value={rename.draft}
      />
      <Button
        tone="primary"
        aria-disabled={rename.busy || undefined}
        data-testid={reportBuilderDeckTestId(deckId, "rename-submit")}
        type="submit"
      >
        Save
      </Button>
      <Button
        tone="secondary"
        aria-disabled={rename.busy || undefined}
        data-testid={reportBuilderDeckTestId(deckId, "rename-cancel")}
        onClick={() => {
          if (!rename.busy) props.onCancel();
        }}
      >
        Cancel
      </Button>
      {rename.problem === null ? null : (
        <p
          className="rb-error rb-deck-row__problem"
          id={problemId}
          role="alert"
        >
          {rename.problem}
        </p>
      )}
    </form>
  );
}
