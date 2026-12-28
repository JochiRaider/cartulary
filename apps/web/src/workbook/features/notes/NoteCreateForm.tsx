import {
  genericCreateFieldTestId,
  genericCreateSubmitTestId,
} from "@cartulary/ui-contracts";
import { useId, useLayoutEffect, useRef, useSyncExternalStore } from "react";
import {
  Button,
  FieldGroup,
  FieldLabelText,
  fieldFillStyle,
  TextArea,
  TextField,
} from "../../../shared/controls/controls";
import {
  workbookFormActionsStyle,
  workbookFormFieldStackStyle,
  workbookFormFieldsStyle,
  workbookFormHeadingStyle,
  workbookFormMessageStyle,
} from "../../components/workbookFormStyles";
import { workbookInspectorCreateCommitLabel } from "../../inspector/presentation/workbookInspectorPresentationModel";
import { NoteSourceControl } from "./NoteSourceControl";
import { noteCreateView } from "./noteCreateModel";
import type { WorkbookNoteCreateOwner } from "./WorkbookNoteCreateOwner";

export function NoteCreateForm({
  owner,
  attachment,
  onSubmit,
}: {
  readonly owner: WorkbookNoteCreateOwner;
  readonly attachment: symbol;
  readonly onSubmit: () => void;
}) {
  const state = useSyncExternalStore(owner.subscribe, owner.getSnapshot);
  const id = useId();
  const title = useRef<HTMLInputElement>(null);
  const root = useRef<HTMLElement>(null);
  const focused = useRef(false);
  const trigger = useRef(document.activeElement);
  useLayoutEffect(() => {
    if (owner.opensWithFocus(attachment))
      title.current?.focus({ preventScroll: true });
    const container = root.current;
    return () => {
      const element = trigger.current;
      if (
        (container?.contains(document.activeElement) ||
          (focused.current && document.activeElement === document.body)) &&
        element instanceof HTMLElement &&
        element.isConnected &&
        owner.getSnapshot().authority
      )
        element.focus({ preventScroll: true });
    };
  }, [owner, attachment]);
  const returnFocus = () => {
    const element = trigger.current;
    if (
      element instanceof HTMLElement &&
      element.isConnected &&
      owner.getSnapshot().authority
    )
      element.focus({ preventScroll: true });
  };
  if (!state.draft || state.attachment !== attachment) return null;
  const reader = owner.getReader();
  // A linked note is opened by its declared command; a note created on the
  // Notes surface has none. Either way the form names its opening and its
  // primary action names the commit.
  const command = state.draft.origin.feature;
  const opening = command ? command.label : "New note";
  const commit = command
    ? workbookInspectorCreateCommitLabel(command.label)
    : "Create note";
  return (
    <section
      ref={root}
      onFocusCapture={() => {
        focused.current = true;
      }}
      onBlurCapture={(event) => {
        if (
          event.relatedTarget &&
          !event.currentTarget.contains(event.relatedTarget)
        )
          focused.current = false;
      }}
      aria-label={opening}
      style={workbookFormFieldsStyle}
    >
      <p style={workbookFormMessageStyle}>
        Closing keeps unfinished work in this session. Only the explicit create
        action saves it.
      </p>
      <FieldGroup
        aria-labelledby={`${id}-heading`}
        disabled={owner.busy || !owner.canSubmit()}
        style={workbookFormFieldsStyle}
      >
        <h4 id={`${id}-heading`} style={workbookFormHeadingStyle}>
          {opening}
        </h4>
        {(
          [
            ["note.title", "Title"],
            ["note.body", "Body"],
            ["note.tags", "Tags (one per line)"],
          ] as const
        ).map(([field, label]) => (
          <label
            key={field}
            htmlFor={`${id}-input-${field}`}
            style={workbookFormFieldStackStyle}
          >
            <FieldLabelText>{label}</FieldLabelText>
            {field === "note.title" ? (
              <TextField
                ref={title}
                id={`${id}-input-${field}`}
                aria-label={label}
                data-testid={genericCreateFieldTestId(field)}
                value={state.draft?.values[field] ?? ""}
                aria-invalid={!!state.errors[field]}
                aria-describedby={
                  state.errors[field] ? `${id}-${field}` : undefined
                }
                onChange={(event) =>
                  owner.update(field, event.currentTarget.value)
                }
                style={fieldFillStyle}
              />
            ) : (
              <TextArea
                id={`${id}-input-${field}`}
                aria-label={label}
                data-testid={genericCreateFieldTestId(field)}
                rows={field === "note.body" ? 5 : 2}
                value={state.draft?.values[field] ?? ""}
                aria-invalid={!!state.errors[field]}
                aria-describedby={
                  state.errors[field] ? `${id}-${field}` : undefined
                }
                onChange={(event) =>
                  owner.update(field, event.currentTarget.value)
                }
                style={fieldFillStyle}
              />
            )}
            {state.errors[field] ? (
              <span id={`${id}-${field}`} role="alert">
                {state.errors[field]}
              </span>
            ) : null}
          </label>
        ))}
        {reader ? (
          <NoteSourceControl
            targetKey={`note:${state.draft.id}`}
            source={state.draft.source}
            reader={reader}
            revision={state.candidateRevision}
            disabled={owner.busy || !owner.canSubmit()}
            onChange={(source) => owner.changeSource(source)}
          />
        ) : null}
      </FieldGroup>
      {state.message ? <p role="status">{state.message}</p> : null}
      {state.needsReview ? (
        <Button
          tone="secondary"
          type="button"
          disabled={owner.busy || !owner.canSubmit()}
          onClick={() => void owner.review()}
        >
          Review source and access
        </Button>
      ) : null}
      <div style={workbookFormActionsStyle}>
        <Button
          tone="primary"
          type="button"
          data-testid={genericCreateSubmitTestId(noteCreateView)}
          disabled={owner.busy || !owner.canSubmit() || state.needsReview}
          onClick={onSubmit}
        >
          {commit}
        </Button>
        <Button
          tone="secondary"
          type="button"
          onClick={() => {
            owner.detach(attachment);
            returnFocus();
          }}
        >
          Close draft
        </Button>
        <Button
          tone="secondary"
          type="button"
          disabled={owner.busy}
          onClick={() => {
            owner.discard();
            returnFocus();
          }}
        >
          Discard draft
        </Button>
      </div>
    </section>
  );
}
