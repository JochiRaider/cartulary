import {
  genericCreateFieldTestId,
  genericCreateSubmitTestId,
} from "@cartulary/ui-contracts";
import { getReferencePickerTarget } from "@cartulary/view-contracts";
import { useLayoutEffect, useRef, useSyncExternalStore } from "react";
import {
  Button,
  FieldGroup,
  FieldLabelText,
} from "../../../shared/controls/controls";
import { GenericMutationControl } from "../../components/GenericMutationControl";
import {
  workbookFormActionsStyle,
  workbookFormFieldStackStyle,
  workbookFormFieldsStyle,
  workbookFormHeadingStyle,
  workbookFormInputStyle,
  workbookFormMessageStyle,
} from "../../components/workbookFormStyles";
import { workbookInspectorCreateCommitLabel } from "../../inspector/presentation/workbookInspectorPresentationModel";
import {
  evidenceAnchorInput,
  metadataEvidenceStates,
} from "./anchoredEvidenceModel";
import { RelatedEvidenceReferenceControl } from "./RelatedEvidenceReferenceControl";
import type { WorkbookAnchoredEvidenceOwner } from "./WorkbookAnchoredEvidenceOwner";

export function AnchoredEvidenceForm({
  owner,
  attachment,
  onSubmit,
  onReview,
}: {
  readonly owner: WorkbookAnchoredEvidenceOwner;
  readonly attachment: symbol;
  readonly onSubmit: () => void;
  readonly onReview: () => void;
}) {
  const state = useSyncExternalStore(owner.subscribe, owner.getSnapshot),
    form = useRef<HTMLElement>(null);
  const visible = state.attachment === attachment ? state.draft?.id : undefined;
  useLayoutEffect(() => {
    if (visible === undefined) return;
    const element = form.current,
      origin = document.activeElement;
    if (owner.opensWithFocus(attachment))
      element
        ?.querySelector<HTMLElement>("input, select, textarea")
        ?.focus({ preventScroll: true });
    return () => {
      if (
        element?.contains(document.activeElement) &&
        origin instanceof HTMLElement &&
        origin.isConnected &&
        origin.getClientRects().length &&
        !origin.matches(":disabled")
      )
        origin.focus({ preventScroll: true });
    };
  }, [visible, owner, attachment]);
  const draft = state.draft,
    reader = owner.getReader();
  if (!draft || state.attachment !== attachment || !reader) return null;
  const anchor = draft.anchor,
    anchorError = state.errors[evidenceAnchorInput],
    commit = workbookInspectorCreateCommitLabel(draft.origin.feature.label);
  return (
    <section
      ref={form}
      aria-label={draft.origin.feature.label}
      style={workbookFormFieldsStyle}
    >
      {anchor ? (
        <FieldGroup
          aria-labelledby="anchored-evidence-anchor-heading"
          aria-describedby={
            anchorError ? "anchored-evidence-anchor-error" : undefined
          }
          style={workbookFormFieldsStyle}
        >
          <h4
            id="anchored-evidence-anchor-heading"
            style={workbookFormHeadingStyle}
          >
            Anchor
          </h4>
          <div
            style={{
              display: "flex",
              flexWrap: "wrap",
              alignItems: "baseline",
              gap: "var(--ct-spacing-sm)",
            }}
          >
            <span style={{ overflowWrap: "anywhere" }}>{anchor.label}</span>
            <span>{anchor.surfaceLabel}</span>
            <Button
              type="button"
              tone="secondary"
              disabled={owner.busy || !owner.canSubmit()}
              onClick={() => owner.clearAnchor()}
            >
              Clear
            </Button>
          </div>
        </FieldGroup>
      ) : null}
      {anchorError ? (
        <p id="anchored-evidence-anchor-error" role="alert">
          {anchorError}
        </p>
      ) : null}
      <p style={workbookFormMessageStyle}>
        Closing keeps unfinished work in this session. Only the explicit create
        action saves it.
      </p>
      <FieldGroup
        aria-labelledby="anchored-evidence-metadata-heading"
        disabled={owner.busy || !owner.canSubmit()}
        style={workbookFormFieldsStyle}
      >
        <h4
          id="anchored-evidence-metadata-heading"
          style={workbookFormHeadingStyle}
        >
          Evidence metadata
        </h4>
        {draft.target.fields
          .filter((field) => field.createWritable)
          .map((field) => {
            const id = `anchored-evidence-${field.fieldKey}`,
              error = state.errors[field.fieldKey],
              value = draft.values[field.fieldKey] ?? "",
              target = getReferencePickerTarget(
                draft.target.viewSchemaId,
                field.fieldKey,
              );
            return (
              <div key={field.fieldKey}>
                {target ? (
                  <RelatedEvidenceReferenceControl
                    disabled={owner.busy || !owner.canSubmit()}
                    targetKey={`anchored-evidence:${draft.id}`}
                    field={field}
                    target={target}
                    value={value}
                    labels={draft.labels}
                    reader={reader}
                    revision={state.candidateRevision}
                    errorId={error ? `${id}-error` : undefined}
                    onChange={(next, labels) =>
                      owner.update(field.fieldKey, next, labels)
                    }
                  />
                ) : (
                  <label htmlFor={id} style={workbookFormFieldStackStyle}>
                    <FieldLabelText>{field.label}</FieldLabelText>
                    {field.fieldKey === "evidence.lifecycle_state" ? (
                      <select
                        id={id}
                        value={value}
                        aria-invalid={!!error}
                        aria-describedby={error ? `${id}-error` : undefined}
                        data-testid={genericCreateFieldTestId(field.fieldKey)}
                        onChange={(event) =>
                          owner.update(
                            field.fieldKey,
                            event.currentTarget.value,
                          )
                        }
                        style={workbookFormInputStyle}
                      >
                        <option value="">Use server default (Requested)</option>
                        {metadataEvidenceStates.map((state) => (
                          <option key={state} value={state}>
                            {state === "pending_receipt"
                              ? "Pending receipt"
                              : state[0]?.toUpperCase() + state.slice(1)}
                          </option>
                        ))}
                      </select>
                    ) : (
                      <GenericMutationControl
                        id={id}
                        field={field}
                        collectionMode="add"
                        value={value}
                        testId={genericCreateFieldTestId(field.fieldKey)}
                        invalid={!!error}
                        describedBy={error ? `${id}-error` : undefined}
                        onChange={(next) => owner.update(field.fieldKey, next)}
                      />
                    )}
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
      </FieldGroup>
      <p>
        Title is optional when other metadata is entered. Party references do
        not replace Collector or Source text. Metadata creation does not make a
        file available.
      </p>
      {state.errors.payload ? <p role="alert">{state.errors.payload}</p> : null}
      {state.message ? <p role="status">{state.message}</p> : null}
      {state.needsReview ? (
        <p role="status">
          Context changed. Review the anchor and retained metadata before
          creating.
        </p>
      ) : null}
      <div style={workbookFormActionsStyle}>
        {state.needsReview ? (
          <Button
            type="button"
            tone="secondary"
            disabled={owner.busy || !owner.canSubmit()}
            onClick={onReview}
          >
            Review Evidence draft
          </Button>
        ) : null}
        <Button
          type="button"
          tone="primary"
          data-testid={genericCreateSubmitTestId(draft.target.viewSchemaId)}
          disabled={owner.busy || !owner.canSubmit() || state.needsReview}
          onClick={onSubmit}
        >
          {anchor ? `${commit} and link` : commit}
        </Button>
        <Button
          type="button"
          tone="secondary"
          onClick={() => owner.detach(attachment)}
        >
          Keep draft and close
        </Button>
        <Button
          type="button"
          tone="secondary"
          disabled={owner.busy}
          onClick={() => owner.discard()}
        >
          Discard Evidence draft
        </Button>
      </div>
    </section>
  );
}
