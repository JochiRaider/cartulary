import {
  enterEditorLineBreak,
  gridEditorDepartureChord,
} from "@cartulary/grid-adapter";
import {
  cartularyDesignPresentation,
  genericEditSubmitTestId,
} from "@cartulary/ui-contracts";
import type {
  ViewContract,
  ViewFieldContract,
} from "@cartulary/view-contracts";
import {
  type CSSProperties,
  type FocusEvent,
  type KeyboardEvent,
  type ReactNode,
  type RefObject,
  useId,
  useLayoutEffect,
  useRef,
} from "react";
import { Button, FieldGroup, IconButton } from "../../shared/controls/controls";
import { Icon } from "../../shared/controls/icons";
import { workbookTypography } from "../components/workbookFormStyles";
import type { WorkbookQueryRow } from "../query/WorkbookQueryRow";
import {
  revealWorkbookInspectorField,
  revealWorkbookInspectorTarget,
} from "./presentation/workbookInspectorFieldReveal";
import {
  type WorkbookInspectorDisabledReason,
  workbookInspectorDisabledReasonKey,
  workbookInspectorDisabledReasonText,
} from "./presentation/workbookInspectorPresentationModel";
import {
  inspectorFieldLayout,
  WorkbookInspectorSavedDetails,
} from "./WorkbookInspectorSavedDetails";

type WorkbookInspectorEditorSlots = {
  readonly content: ReactNode;
  readonly feedback: ReactNode;
  readonly retainedDraft: ReactNode;
};

export type WorkbookInspectorFieldFocusRequest = {
  readonly revision: number;
  readonly viewSchemaId: string;
  readonly recordId: string;
  readonly fieldKey: string;
  readonly trigger: HTMLElement;
};

/** Explicit edit controls, commands and feedback, independent of any draft owner. */
type WorkbookInspectorEditPresentation = {
  readonly contract: ViewContract;
  readonly row: WorkbookQueryRow;
  readonly editableFields: readonly ViewFieldContract[];
  readonly activeField: string;
  readonly activeAction: string;
  readonly attachmentId: string;
  /** The attached editor holds a draft: an unsaved change to its field. */
  readonly unsaved: boolean;
  readonly controlRef: RefObject<HTMLElement | null>;
  readonly focusRequest?: WorkbookInspectorFieldFocusRequest | null | undefined;
  readonly onEdit: (fieldKey: string) => void;
  readonly onDetach: () => void;
  readonly onSubmit: () => void;
  readonly canSubmit: boolean;
  readonly editor: WorkbookInspectorEditorSlots;
  readonly retainedWork: readonly {
    readonly identity: { readonly fieldKey: string; readonly action: string };
    readonly command: {
      readonly kind: "resume" | "review";
      readonly invoke: (trigger?: HTMLElement) => void;
    } | null;
    readonly discard: () => void;
  }[];
  readonly collectionDestinations?:
    | Readonly<Record<string, (() => void) | undefined>>
    | undefined;
  readonly disabledReason?: WorkbookInspectorDisabledReason | null | undefined;
};

/** Saved values always come from the accepted row, never from editor text. */
export function WorkbookInspectorDetails({
  contract,
  row,
  editableFields,
  activeField,
  activeAction,
  attachmentId,
  unsaved,
  controlRef,
  focusRequest,
  onEdit,
  onDetach,
  onSubmit,
  canSubmit,
  editor,
  disabledReason,
  retainedWork,
  collectionDestinations,
}: WorkbookInspectorEditPresentation) {
  const reasonId = useId();
  const reasonText = disabledReason
    ? workbookInspectorDisabledReasonText(disabledReason)
    : null;
  const editButtons = useRef(new Map<string, HTMLButtonElement>());
  const fieldElements = useRef(new Map<string, HTMLElement>());
  const attachment = useRef<HTMLFieldSetElement>(null);
  const previousField = useRef("");
  const consumedFocusRequest = useRef<number | null>(null);
  const focusIdentity = JSON.stringify([
    contract.viewSchemaId,
    row.record_id,
    activeField,
    activeAction,
    attachmentId,
  ]);
  const latestFocusIdentity = useRef(focusIdentity);
  latestFocusIdentity.current = focusIdentity;
  const revealOwner = useRef<{
    identity: string;
    body: HTMLElement;
    target: HTMLElement;
    top: number;
    left: number;
  } | null>(null);
  const closingField = useRef<{
    viewSchemaId: string;
    recordId: string;
    fieldKey: string;
    action: string;
    trigger: Element | null;
  } | null>(null);
  const buttonKey = (fieldKey: string, action: string) =>
    JSON.stringify([fieldKey, action]);
  const registerEditButton = (
    fieldKey: string,
    action: string,
    element: HTMLButtonElement | null,
  ) => {
    const key = buttonKey(fieldKey, action);
    if (element) editButtons.current.set(key, element);
    else editButtons.current.delete(key);
  };
  const reveal = (
    field: HTMLElement,
    target: HTMLElement,
    retainOwnership: boolean,
  ) => {
    const body = field.closest<HTMLElement>("[data-inspector-scroll-body]");
    if (!body?.contains(target)) return;
    // An entry button must not move under the pointer between focus and click.
    // Reveal saved-value context once its editor actually owns focus.
    if (retainOwnership && target === controlRef.current)
      revealWorkbookInspectorField(body, field, target);
    else revealWorkbookInspectorTarget(body, target);
    revealOwner.current = retainOwnership
      ? {
          identity: focusIdentity,
          body,
          target,
          top: body.scrollTop,
          left: body.scrollLeft,
        }
      : null;
  };
  const focusEditor = () => {
    const primary = controlRef.current;
    const target =
      primary?.isConnected && primary.matches(":not(:disabled)")
        ? primary
        : attachment.current?.querySelector<HTMLElement>(
            "[data-inspector-review-control]:not(:disabled), [data-inspector-resume-control]:not(:disabled)",
          );
    if (target && attachment.current?.contains(target))
      target.focus({ preventScroll: true });
  };
  useLayoutEffect(() => {
    const closing = closingField.current;
    closingField.current = null;
    if (
      closing &&
      !activeField &&
      !disabledReason &&
      closing.viewSchemaId === contract.viewSchemaId &&
      closing.recordId === row.record_id &&
      (document.activeElement === document.body ||
        document.activeElement === closing.trigger)
    ) {
      const button =
        editButtons.current.get(buttonKey(closing.fieldKey, closing.action)) ??
        [...editButtons.current.entries()].find(([key]) =>
          key.startsWith(`[${JSON.stringify(closing.fieldKey)},`),
        )?.[1];
      if (button?.isConnected && button.matches(":not(:disabled)"))
        button.focus({ preventScroll: true });
    }
    const fieldChanged = !!activeField && activeField !== previousField.current;
    const requested =
      focusRequest && focusRequest.revision !== consumedFocusRequest.current;
    const validRequest =
      requested &&
      focusRequest.viewSchemaId === contract.viewSchemaId &&
      focusRequest.recordId === row.record_id &&
      focusRequest.fieldKey === activeField &&
      document.activeElement === focusRequest.trigger;
    if (requested) consumedFocusRequest.current = focusRequest.revision;
    if (!disabledReason && (fieldChanged || validRequest)) focusEditor();
    previousField.current = activeField;
  });
  useLayoutEffect(() => {
    if (!activeField || disabledReason) return;
    const field = fieldElements.current.get(activeField);
    const body = field?.closest<HTMLElement>("[data-inspector-scroll-body]");
    if (!field || !body) return;
    let frame: number | null = null;
    const refresh = () => {
      if (frame !== null) return;
      frame = requestAnimationFrame(() => {
        frame = null;
        const owner = revealOwner.current;
        if (
          !owner ||
          owner.identity !== focusIdentity ||
          latestFocusIdentity.current !== focusIdentity ||
          owner.body !== body ||
          document.activeElement !== owner.target ||
          !attachment.current?.contains(owner.target)
        )
          return;
        if (owner.target === controlRef.current)
          revealWorkbookInspectorField(body, field, owner.target);
        else revealWorkbookInspectorTarget(body, owner.target);
        owner.top = body.scrollTop;
        owner.left = body.scrollLeft;
      });
    };
    const onScroll = () => {
      const owner = revealOwner.current;
      if (
        owner?.identity === focusIdentity &&
        (Math.abs(body.scrollTop - owner.top) > 1 ||
          Math.abs(body.scrollLeft - owner.left) > 1)
      )
        revealOwner.current = null;
    };
    const resize =
      typeof ResizeObserver === "undefined"
        ? null
        : new ResizeObserver(refresh);
    resize?.observe(body);
    resize?.observe(field);
    if (attachment.current) resize?.observe(attachment.current);
    if (controlRef.current) resize?.observe(controlRef.current);
    for (
      let ancestor = body.parentElement;
      ancestor;
      ancestor = ancestor.parentElement
    ) {
      const style = getComputedStyle(ancestor);
      if (
        [style.overflowX, style.overflowY].some((value) =>
          ["auto", "scroll", "hidden", "clip"].includes(value),
        )
      )
        resize?.observe(ancestor);
    }
    const view = body.ownerDocument.defaultView;
    body.addEventListener("scroll", onScroll);
    view?.addEventListener("resize", refresh);
    view?.visualViewport?.addEventListener("resize", refresh);
    body.ownerDocument.fonts?.addEventListener("loadingdone", refresh);
    return () => {
      if (frame !== null) cancelAnimationFrame(frame);
      resize?.disconnect();
      body.removeEventListener("scroll", onScroll);
      view?.removeEventListener("resize", refresh);
      view?.visualViewport?.removeEventListener("resize", refresh);
      body.ownerDocument.fonts?.removeEventListener("loadingdone", refresh);
      if (revealOwner.current?.identity === focusIdentity)
        revealOwner.current = null;
    };
  }, [activeField, disabledReason, focusIdentity, controlRef]);
  const detach = () => {
    closingField.current = {
      viewSchemaId: contract.viewSchemaId,
      recordId: row.record_id,
      fieldKey: activeField,
      action: activeAction,
      trigger: document.activeElement,
    };
    onDetach();
  };
  // An editor that cannot edit and holds no unsaved change has nothing to
  // show that the saved value does not, so its row reads as saved.
  const attachedField = disabledReason && !unsaved ? "" : activeField;
  const active = contract.fieldMap[activeField];
  // A compact row holds the control the grid uses for the field, so it takes
  // the grid editor's keys; a narrative row keeps Enter for its text.
  const compact =
    !!active &&
    inspectorFieldLayout(contract.viewSchemaId, active) === "property";
  const isGridEditorEnter = (event: KeyboardEvent<HTMLElement>) =>
    compact &&
    gridEditorDepartureChord(event) === "Enter" &&
    event.target === controlRef.current &&
    !(event.target instanceof HTMLSelectElement) &&
    !(event.target instanceof HTMLButtonElement);
  const fields = new Map(
    contract.fields.map((field) => {
      const cell = row.cells[field.fieldKey];
      const editable = editableFields.some(
        (candidate) => candidate.fieldKey === field.fieldKey,
      );
      const retained = retainedWork.filter(
        (work) => work.identity.fieldKey === field.fieldKey,
      );
      return [
        field.fieldKey,
        {
          controls: (
            <>
              {editable &&
              field.fieldKey !== attachedField &&
              retained.length ? (
                retained.map((work) => (
                  <Button
                    key={work.identity.action}
                    aria-label={`${work.command?.kind === "review" ? "Review" : "Resume"} ${retained.length > 1 ? `${work.identity.action} ` : ""}draft for ${field.label}`}
                    tone="quiet"
                    data-inspector-edit-field={field.fieldKey}
                    ref={(element) =>
                      registerEditButton(
                        field.fieldKey,
                        work.identity.action,
                        element,
                      )
                    }
                    aria-describedby={disabledReason ? reasonId : undefined}
                    disabled={!cell || !!disabledReason || !work.command}
                    onClick={(event) =>
                      work.command?.invoke(event.currentTarget)
                    }
                  >
                    {work.command?.kind === "review" ? "Review" : "Resume"}{" "}
                    {retained.length > 1 ? `${work.identity.action} ` : ""}draft
                  </Button>
                ))
              ) : editable && field.fieldKey !== attachedField ? (
                field.readKind === "collection" ? (
                  <Button
                    tone="quiet"
                    aria-label={`Manage ${field.label}`}
                    data-inspector-edit-field={field.fieldKey}
                    ref={(element) =>
                      registerEditButton(field.fieldKey, "value", element)
                    }
                    disabled={!cell || !!disabledReason}
                    aria-describedby={disabledReason ? reasonId : undefined}
                    title={reasonText ?? undefined}
                    onClick={() => onEdit(field.fieldKey)}
                  >
                    Manage
                  </Button>
                ) : (
                  <IconButton
                    label={`Edit ${field.label}`}
                    data-inspector-edit-field={field.fieldKey}
                    ref={(element) =>
                      registerEditButton(field.fieldKey, "value", element)
                    }
                    disabled={!cell || !!disabledReason}
                    aria-describedby={disabledReason ? reasonId : undefined}
                    onClick={() => onEdit(field.fieldKey)}
                  >
                    <Icon id="edit_field" />
                  </IconButton>
                )
              ) : collectionDestinations?.[field.fieldKey] ? (
                <Button
                  tone="quiet"
                  aria-label={`Manage ${field.label}`}
                  data-grid-editor-external-action="true"
                  onClick={collectionDestinations[field.fieldKey]}
                >
                  Manage
                </Button>
              ) : null}
            </>
          ),
          attachment: (
            <>
              {field.fieldKey !== attachedField && retained.length ? (
                <dd style={fullRowStyle}>
                  {retained.map((work) => (
                    <span key={work.identity.action}>
                      <Button
                        tone="quiet"
                        aria-label={`Discard ${retained.length > 1 ? `${work.identity.action} ` : ""}draft for ${field.label}`}
                        onClick={work.discard}
                      >
                        Discard{" "}
                        {retained.length > 1 ? `${work.identity.action} ` : ""}
                        draft
                      </Button>
                    </span>
                  ))}
                </dd>
              ) : null}
            </>
          ),
          editor:
            field.fieldKey === attachedField
              ? (accepted: ReactNode) => (
                  <FieldGroup
                    aria-label={
                      unsaved
                        ? `Unsaved change: ${field.label}`
                        : `${field.label} editor`
                    }
                    ref={attachment}
                    data-inspector-editor-field={field.fieldKey}
                    data-inspector-editor-unsaved={unsaved ? "true" : undefined}
                    aria-describedby={disabledReason ? reasonId : undefined}
                    onKeyDown={(event) => {
                      if (
                        event.defaultPrevented ||
                        event.nativeEvent.isComposing
                      )
                        return;
                      if (event.key === "Escape") {
                        event.preventDefault();
                        event.stopPropagation();
                        detach();
                      } else if (compact && enterEditorLineBreak(event)) {
                        event.stopPropagation();
                      } else if (isGridEditorEnter(event) && event.shiftKey) {
                        // In the grid it moves up; a row here has nowhere to go.
                        event.preventDefault();
                        event.stopPropagation();
                      } else if (
                        (event.key === "Enter" &&
                          (event.ctrlKey || event.metaKey)) ||
                        isGridEditorEnter(event)
                      ) {
                        event.preventDefault();
                        event.stopPropagation();
                        // The keys submit when Update is offered.
                        if (!event.repeat && unsaved && canSubmit) onSubmit();
                      }
                    }}
                  >
                    <div style={editorStyle}>
                      <div
                        style={compact ? compactLineStyle : narrativeLineStyle}
                      >
                        <div style={controlStyle}>{editor.content}</div>
                        <div
                          style={compact ? compactActionsStyle : actionsStyle}
                        >
                          <Button
                            tone="quiet"
                            aria-label={`Close editor for ${field.label}`}
                            title={compact ? "Close editor" : undefined}
                            style={compact ? iconCommandStyle : undefined}
                            onClick={detach}
                          >
                            {compact ? (
                              <Icon id="close_editor" />
                            ) : (
                              "Close editor"
                            )}
                          </Button>
                        </div>
                      </div>
                      {unsaved ? (
                        <div data-inspector-unsaved-change style={unsavedStyle}>
                          <div style={unsavedHeadStyle}>
                            <div style={unsavedTitleStyle}>
                              Unsaved change: {field.label}
                            </div>
                            <Button
                              tone="primary"
                              data-testid={genericEditSubmitTestId(
                                contract.viewSchemaId,
                              )}
                              disabled={!canSubmit}
                              onClick={onSubmit}
                            >
                              Update
                            </Button>
                          </div>
                          <div style={labelStyle}>Saved value</div>
                          <div
                            data-inspector-accepted-value
                            style={acceptedStyle}
                          >
                            {accepted}
                          </div>
                          <p style={retentionStyle}>
                            Update saves this field. Closing keeps unfinished
                            work in this session.
                          </p>
                        </div>
                      ) : null}
                      {editor.feedback}
                      {editor.retainedDraft}
                    </div>
                  </FieldGroup>
                )
              : undefined,
        },
      ] as const;
    }),
  );
  return (
    <>
      {disabledReason ? (
        <p
          id={reasonId}
          data-inspector-read-only-reason={workbookInspectorDisabledReasonKey(
            disabledReason,
          )}
          style={retentionStyle}
        >
          {reasonText}
        </p>
      ) : null}
      <WorkbookInspectorSavedDetails
        contract={contract}
        row={row}
        fields={fields}
        describedBy={disabledReason ? reasonId : undefined}
        onFieldElement={(fieldKey, element) => {
          if (element) fieldElements.current.set(fieldKey, element);
          else fieldElements.current.delete(fieldKey);
        }}
        onFocusCapture={(event: FocusEvent<HTMLElement>) => {
          const target = event.target;
          if (!(target instanceof HTMLElement)) return;
          const field = [...fieldElements.current.values()].find((element) =>
            element.contains(target),
          );
          if (!field) return;
          const editorFocused =
            !!activeField &&
            field === fieldElements.current.get(activeField) &&
            !!attachment.current?.contains(target) &&
            !disabledReason;
          reveal(field, target, editorFocused);
        }}
      />
    </>
  );
}

const labelStyle = {
  ...workbookTypography("metadata"),
  color: "var(--ct-colors-ink-muted)",
  minInlineSize: 0,
  overflowWrap: "anywhere",
} satisfies CSSProperties;
const fullRowStyle = {
  margin: 0,
  gridColumn: "1 / -1",
  minInlineSize: 0,
} satisfies CSSProperties;
// The editor's boundary is an outline, which takes no room: attaching the
// editor leaves its row, and the rows below, where they were. The group has
// the layer's frame, which is none, so a part inside it draws the outline.
const editorStyle = {
  display: "grid",
  gap: "var(--ct-spacing-xs)",
  outline: "var(--ct-border-hairline)",
  outlineOffset: "2px",
  borderRadius: "var(--ct-component-text-input-rounded)",
  minInlineSize: 0,
} satisfies CSSProperties;
const compactLineStyle = {
  display: "flex",
  flexWrap: "wrap",
  alignItems: "start",
  gap: "var(--ct-spacing-xs)",
  minInlineSize: 0,
} satisfies CSSProperties;
const narrativeLineStyle = {
  display: "grid",
  gap: "var(--ct-spacing-xs)",
  minInlineSize: 0,
} satisfies CSSProperties;
const controlStyle = {
  flex: "1 1 8rem",
  minInlineSize: 0,
} satisfies CSSProperties;
const actionsStyle = {
  display: "flex",
  flexWrap: "wrap",
  gap: "var(--ct-spacing-xs)",
  alignItems: "center",
} satisfies CSSProperties;
// Close editor sits on the control's line and never makes that line taller.
const compactActionsStyle = {
  ...actionsStyle,
  flexWrap: "nowrap",
  blockSize: cartularyDesignPresentation.inspector.fieldActionMinSizePx,
} satisfies CSSProperties;
const iconCommandStyle = {
  minInlineSize: cartularyDesignPresentation.inspector.fieldActionMinSizePx,
  minBlockSize: cartularyDesignPresentation.inspector.fieldActionMinSizePx,
  padding: 0,
} satisfies CSSProperties;
const unsavedStyle = {
  display: "grid",
  gap: "var(--ct-spacing-xs)",
  minInlineSize: 0,
} satisfies CSSProperties;
// The unsaved change's title and its command, Update, on one line.
const unsavedHeadStyle = {
  display: "flex",
  flexWrap: "wrap",
  alignItems: "center",
  gap: "var(--ct-spacing-xs)",
  minInlineSize: 0,
} satisfies CSSProperties;
const unsavedTitleStyle = {
  ...workbookTypography("metadata"),
  color: "var(--ct-colors-ink)",
  fontWeight: "var(--ct-typography-section-heading-fontWeight)",
  flex: "1 1 8rem",
  minInlineSize: 0,
  overflowWrap: "anywhere",
} satisfies CSSProperties;
const acceptedStyle = {
  ...workbookTypography("ui"),
  minInlineSize: 0,
} satisfies CSSProperties;
const retentionStyle = {
  ...workbookTypography("metadata"),
  color: "var(--ct-colors-ink-muted)",
  margin: 0,
} satisfies CSSProperties;
