import {
  genericCreateFieldTestId,
  genericCreateSubmitTestId,
} from "@cartulary/ui-contracts";
import { useId, useLayoutEffect, useRef, useSyncExternalStore } from "react";
import {
  Button,
  FieldGroup,
  FieldLabelText,
  TextField,
} from "../../../shared/controls/controls";
import { GenericMutationControl } from "../../components/GenericMutationControl";
import {
  workbookFormActionsStyle,
  workbookFormFieldStackStyle,
  workbookFormFieldsStyle,
  workbookFormHeadingStyle,
  workbookFormMessageStyle,
} from "../../components/workbookFormStyles";
import { workbookInspectorCreateCommitLabel } from "../../inspector/presentation/workbookInspectorPresentationModel";
import { ContextualReferenceControl } from "./ContextualReferenceControl";
import {
  contextualCreateSourceLabel,
  contextualReferenceTarget,
} from "./contextualCreateModel";
import type { WorkbookContextualTaskDecisionCreateOwner } from "./WorkbookContextualTaskDecisionCreateOwner";

export function ContextualCreateForm({
  owner,
  attachment,
  onSubmit,
  disabled = false,
}: {
  readonly owner: WorkbookContextualTaskDecisionCreateOwner;
  readonly attachment: symbol;
  readonly onSubmit: () => void;
  readonly disabled?: boolean;
}) {
  const snapshot = useSyncExternalStore(owner.subscribe, owner.getSnapshot);
  const headingId = useId();
  const form = useRef<HTMLElement>(null);
  const visibleDraftId =
    snapshot.attachment === attachment ? snapshot.draft?.id : undefined;
  useLayoutEffect(() => {
    if (visibleDraftId === undefined) return;
    const element = form.current;
    const origin = document.activeElement;
    if (owner.opensWithFocus(attachment))
      element?.querySelector<HTMLElement>("input, select, textarea")?.focus();
    return () => {
      // Restore only while this presentation still owns focus. Detached or late
      // completion cannot pull focus out of the analyst's new context.
      if (
        element?.contains(document.activeElement) &&
        origin instanceof HTMLElement &&
        origin.isConnected &&
        origin.getClientRects().length &&
        !origin.matches(":disabled")
      )
        origin.focus({ preventScroll: true });
    };
  }, [visibleDraftId, owner, attachment]);
  const draft = snapshot.draft,
    reader = owner.getReader();
  if (!draft || snapshot.attachment !== attachment || !reader) return null;
  return (
    <section
      ref={form}
      aria-label={draft.feature.label}
      style={workbookFormFieldsStyle}
    >
      <p style={{ overflowWrap: "anywhere" }}>
        Create in {draft.target.title}. Source:{" "}
        {contextualCreateSourceLabel(snapshot.sourceLabel)} (
        {draft.presentation.surfaceLabel}).
      </p>
      <p style={workbookFormMessageStyle}>
        Closing keeps unfinished work in this session. Only the explicit create
        action saves it.
      </p>
      <FieldGroup
        aria-labelledby={headingId}
        disabled={disabled || !owner.canSubmit()}
        style={workbookFormFieldsStyle}
      >
        <h4 id={headingId} style={workbookFormHeadingStyle}>
          Related {draft.target.title}
        </h4>
        {draft.target.fields
          .filter((field) => field.createWritable)
          .map((field) => {
            const id = `contextual-create-${field.fieldKey}`,
              error = snapshot.errors[field.fieldKey];
            return (
              <div key={field.fieldKey} style={{ minWidth: 0 }}>
                {contextualReferenceTarget(draft.target, field) ? (
                  <ContextualReferenceControl
                    disabled={disabled || !owner.canSubmit()}
                    draft={draft}
                    field={field}
                    reader={reader}
                    revision={snapshot.candidateRevision}
                    onChange={(value, labels) =>
                      owner.update(field.fieldKey, value, labels)
                    }
                  />
                ) : (
                  <label htmlFor={id} style={workbookFormFieldStackStyle}>
                    <FieldLabelText>{field.label}</FieldLabelText>
                    <GenericMutationControl
                      id={id}
                      field={
                        field.fieldKey === "decision.status"
                          ? {
                              ...field,
                              enumValues:
                                field.enumValues?.filter(
                                  (value) => value !== "superseded",
                                ) ?? null,
                            }
                          : field
                      }
                      collectionMode="add"
                      value={draft.values[field.fieldKey] ?? ""}
                      testId={genericCreateFieldTestId(field.fieldKey)}
                      invalid={!!error}
                      describedBy={error ? `${id}-error` : undefined}
                      onChange={(value) => owner.update(field.fieldKey, value)}
                    />
                  </label>
                )}
                {error ? (
                  <p id={`${id}-error`} role="alert">
                    {error}
                  </p>
                ) : null}
              </div>
            );
          })}
        {draft.target.createInputs.map((input) => (
          <label key={input.inputKey}>
            <FieldLabelText>{input.inputKey}</FieldLabelText>
            <TextField
              value={draft.values[input.inputKey] ?? ""}
              required={input.required}
              onChange={(event) =>
                owner.update(input.inputKey, event.currentTarget.value)
              }
            />
          </label>
        ))}
      </FieldGroup>
      {draft.target.viewSchemaId.includes("decisions") ? (
        <p>An unset decision time uses the creation commit time.</p>
      ) : null}
      {snapshot.needsReview ? (
        <p role="status">
          Context changed. Your values are retained. Review them before
          creating.
        </p>
      ) : null}
      {snapshot.message ? <p role="status">{snapshot.message}</p> : null}
      <div style={workbookFormActionsStyle}>
        {snapshot.needsReview ? (
          <Button
            tone="secondary"
            type="button"
            disabled={disabled || !owner.canSubmit()}
            onClick={() => void owner.review()}
          >
            Review retained context
          </Button>
        ) : null}
        <Button
          tone="primary"
          type="button"
          data-testid={genericCreateSubmitTestId(draft.target.viewSchemaId)}
          disabled={disabled || snapshot.needsReview || !owner.canSubmit()}
          onClick={onSubmit}
        >
          {workbookInspectorCreateCommitLabel(draft.feature.label)}
        </Button>
        <Button
          tone="secondary"
          type="button"
          onClick={() => owner.detach(attachment)}
        >
          Keep draft and close
        </Button>
        <Button
          tone="secondary"
          type="button"
          disabled={disabled}
          onClick={() => owner.discard()}
        >
          Discard draft
        </Button>
      </div>
    </section>
  );
}
