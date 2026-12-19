// The deck list's two dialogs (Design §12.8: dialogs are for destructive
// confirmation and multi-step owner flows): Create, with its three starting
// points (§13.2), and the destructive confirmation of Retire. Both are modal;
// Escape is their safe cancel (§8.5 row 1), and the list returns focus to the
// control that opened them.

import { reportBuilderTestId } from "@cartulary/ui-contracts";
import {
  type FormEvent,
  type KeyboardEvent,
  useEffect,
  useId,
  useRef,
  useState,
} from "react";

import type { DeckResource } from "../../services/reportCompositionClient";
import { useBuilder } from "../builderContext";
import { checkDeckTitle, randomIdSource } from "../model/deckEdits";
import {
  type StarterName,
  starterLabels,
  starterNames,
} from "../model/starters";
import {
  ask,
  deckOutage,
  type LostRequests,
  type StartingPoint,
  sendOnce,
  startingDocument,
  startingPoints,
  transactionId,
} from "./deckListRequests";

const focusable =
  "button, input:not([disabled]), select:not([disabled]), textarea:not([disabled]), [href], [tabindex]:not([tabindex='-1'])";

/**
 * A modal dialog's keys: Escape is its safe cancel, except while a request is
 * out and there is none (§8.5 row 1), and Tab stays inside it.
 */
function useModalKeys(busy: boolean, onCancel: () => void) {
  const dialog = useRef<HTMLDivElement>(null);
  const onKeyDown = (event: KeyboardEvent<HTMLDivElement>) => {
    // An input method owns its keys first (§8.5).
    if (event.nativeEvent.isComposing) return;
    if (event.key === "Escape") {
      event.preventDefault();
      event.stopPropagation();
      if (!busy) onCancel();
      return;
    }
    if (event.key !== "Tab" || dialog.current === null) return;
    const controls = [
      ...dialog.current.querySelectorAll<HTMLElement>(focusable),
    ];
    const first = controls[0];
    const last = controls.at(-1);
    if (first === undefined || last === undefined) return;
    if (event.shiftKey && document.activeElement === first) {
      event.preventDefault();
      last.focus();
    } else if (!event.shiftKey && document.activeElement === last) {
      event.preventDefault();
      first.focus();
    }
  };
  return { ref: dialog, onKeyDown };
}

const startLabels: Readonly<Record<StartingPoint, string>> = {
  empty: "Empty deck",
  starter_deck: "Starter deck",
  starter_slide: "Single starter slide",
};
const startTestIds = {
  empty: reportBuilderTestId("deck-create-empty"),
  starter_deck: reportBuilderTestId("deck-create-starter-deck"),
  starter_slide: reportBuilderTestId("deck-create-starter-slide"),
} as const;

export interface CreateDeckDialogProps {
  readonly onCancel: () => void;
  readonly onCreated: (deck: DeckResource) => void;
  readonly onDenied: () => void;
}

/** Create: a title and a starting point, then the new deck opens. */
export function CreateDeckDialog({
  onCancel,
  onCreated,
  onDenied,
}: CreateDeckDialogProps) {
  const { client, incidentId } = useBuilder();
  const id = useId();
  const [title, setTitle] = useState("New deck");
  const [start, setStart] = useState<StartingPoint>("empty");
  const [starter, setStarter] = useState<StarterName>(starterNames[0]);
  const [busy, setBusy] = useState(false);
  const [problem, setProblem] = useState<string | null>(null);
  const titleInput = useRef<HTMLInputElement>(null);
  const lost = useRef<LostRequests>(new Map());
  const run = useRef<AbortController | null>(null);
  useEffect(() => {
    titleInput.current?.focus();
    titleInput.current?.select();
    return () => run.current?.abort();
  }, []);

  const submit = async (event: FormEvent) => {
    event.preventDefault();
    if (busy) return;
    const refusal = checkDeckTitle(title);
    if (refusal !== null) {
      setProblem(refusal.message);
      titleInput.current?.focus();
      return;
    }
    setBusy(true);
    setProblem(null);
    const controller = new AbortController();
    run.current = controller;
    const answer = await sendOnce(
      lost.current,
      "create",
      JSON.stringify([title, start, start === "empty" ? null : starter]),
      () => ({
        client_txn_id: transactionId("create"),
        title,
        document: startingDocument(start, starter, randomIdSource),
      }),
      (request) =>
        ask(
          (signal) => client.create(incidentId, request, signal),
          controller.signal,
        ),
    );
    if (answer.kind === "stopped") return;
    setBusy(false);
    if (answer.kind === "ok") onCreated(answer.value);
    else if (answer.kind === "denied") onDenied();
    else
      setProblem(
        answer.kind === "temporary"
          ? deckOutage(answer)
          : answer.kind === "unknown"
            ? "The server did not answer. Try again."
            : "The deck could not be created.",
      );
  };

  const keys = useModalKeys(busy, onCancel);
  const problemId = `${id}-problem`;
  return (
    <div className="rb-deck-dialog-backdrop">
      <div
        aria-busy={busy || undefined}
        aria-labelledby={`${id}-heading`}
        aria-modal="true"
        className="rb-deck-dialog"
        data-testid={reportBuilderTestId("deck-create-dialog")}
        role="dialog"
        tabIndex={-1}
        {...keys}
      >
        <form className="rb-deck-dialog__form" noValidate onSubmit={submit}>
          <h2 className="rb-deck-dialog__heading" id={`${id}-heading`}>
            Create deck
          </h2>
          <div className="rb-deck-dialog__field">
            <label htmlFor={`${id}-title`}>Title</label>
            <input
              aria-describedby={problem === null ? undefined : problemId}
              aria-invalid={problem === null ? undefined : true}
              className="rb-input"
              data-testid={reportBuilderTestId("deck-create-title")}
              id={`${id}-title`}
              onChange={(event) => setTitle(event.currentTarget.value)}
              readOnly={busy}
              ref={titleInput}
              type="text"
              value={title}
            />
          </div>
          <fieldset className="rb-deck-dialog__choices">
            <legend>Start with</legend>
            {startingPoints.map((point) => (
              <label key={point}>
                <input
                  checked={start === point}
                  data-testid={startTestIds[point]}
                  disabled={busy}
                  name={`${id}-start`}
                  onChange={() => setStart(point)}
                  type="radio"
                  value={point}
                />
                {startLabels[point]}
              </label>
            ))}
          </fieldset>
          <div className="rb-deck-dialog__field">
            <label htmlFor={`${id}-starter`}>Starter</label>
            <select
              className="rb-select"
              data-testid={reportBuilderTestId("deck-create-starter")}
              disabled={busy || start === "empty"}
              id={`${id}-starter`}
              onChange={(event) =>
                setStarter(event.currentTarget.value as StarterName)
              }
              value={starter}
            >
              {starterNames.map((name) => (
                <option key={name} value={name}>
                  {starterLabels[name]}
                </option>
              ))}
            </select>
          </div>
          {problem === null ? null : (
            <p className="rb-error" id={problemId} role="alert">
              {problem}
            </p>
          )}
          {busy ? (
            <p className="rb-muted" role="status">
              Creating…
            </p>
          ) : null}
          <div className="rb-toolbar rb-deck-dialog__actions">
            <button
              aria-disabled={busy || undefined}
              className="rb-button"
              data-testid={reportBuilderTestId("deck-create-cancel")}
              onClick={() => {
                if (!busy) onCancel();
              }}
              type="button"
            >
              Cancel
            </button>
            <button
              aria-disabled={busy || undefined}
              className="rb-button rb-button--primary"
              data-testid={reportBuilderTestId("deck-create-submit")}
              type="submit"
            >
              Create
            </button>
          </div>
        </form>
      </div>
    </div>
  );
}

export interface RetireDeckDialogProps {
  /** The deck's title as the list shows it. */
  readonly title: string;
  readonly busy: boolean;
  /** The deck changed since the list was read; confirming again retires it as it is now. */
  readonly changed: boolean;
  readonly problem: string | null;
  readonly onConfirm: () => void;
  readonly onCancel: () => void;
}

/** The destructive confirmation of Retire (Design §12.8); Cancel takes focus first. */
export function RetireDeckDialog(props: RetireDeckDialogProps) {
  const id = useId();
  const cancel = useRef<HTMLButtonElement>(null);
  useEffect(() => {
    cancel.current?.focus();
  }, []);
  const keys = useModalKeys(props.busy, props.onCancel);
  return (
    <div className="rb-deck-dialog-backdrop">
      <div
        aria-busy={props.busy || undefined}
        aria-describedby={`${id}-description`}
        aria-labelledby={`${id}-heading`}
        aria-modal="true"
        className="rb-deck-dialog"
        data-testid={reportBuilderTestId("deck-retire-dialog")}
        role="alertdialog"
        tabIndex={-1}
        {...keys}
      >
        <h2 className="rb-deck-dialog__heading" id={`${id}-heading`}>
          Retire deck
        </h2>
        <p id={`${id}-description`}>
          Retire <strong className="rb-deck-dialog__name">{props.title}</strong>
          ? It will be read-only. You can still present it and access past
          exports.
        </p>
        {props.changed ? (
          <p className="rb-conflict" role="alert">
            This deck changed since the list was read. Retire it as it is now?
          </p>
        ) : null}
        {props.problem === null ? null : (
          <p className="rb-error" role="alert">
            {props.problem}
          </p>
        )}
        {props.busy ? (
          <p className="rb-muted" role="status">
            Retiring…
          </p>
        ) : null}
        <div className="rb-toolbar rb-deck-dialog__actions">
          <button
            aria-disabled={props.busy || undefined}
            className="rb-button"
            data-testid={reportBuilderTestId("deck-retire-cancel")}
            onClick={() => {
              if (!props.busy) props.onCancel();
            }}
            ref={cancel}
            type="button"
          >
            Cancel
          </button>
          <button
            aria-disabled={props.busy || undefined}
            className="rb-button rb-button--danger"
            data-testid={reportBuilderTestId("deck-retire-confirm")}
            onClick={() => {
              if (!props.busy) props.onConfirm();
            }}
            type="button"
          >
            Retire
          </button>
        </div>
      </div>
    </div>
  );
}
