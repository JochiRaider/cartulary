import { cartularyDesignPresentation } from "@cartulary/ui-contracts";
import { getReferenceFieldContract } from "@cartulary/view-contracts";
import type { ComponentProps } from "react";
import { Button } from "../../shared/controls/controls";
import { GenericMutationControl } from "../components/GenericMutationControl";
import { WorkbookReferenceControl } from "../components/WorkbookReferenceControl";
import { savedCellReference } from "../models/genericWorkbookModel";
import type { WorkbookInspectorEditDraft } from "./useWorkbookInspectorEditDraft";
import { inspectorFieldLayout } from "./WorkbookInspectorSavedDetails";

/**
 * Retains selected identities independently from the current option page. A
 * compact property row holds the control the grid uses for the field.
 */
export function WorkbookInspectorEditControl({
  edit,
  ...props
}: Omit<
  ComponentProps<typeof GenericMutationControl>,
  "value" | "onChange" | "disabled" | "surface" | "dirty"
> & { edit: WorkbookInspectorEditDraft }) {
  const reference = getReferenceFieldContract(
    edit.identity.viewSchemaId,
    props.field.fieldKey,
  );
  return (
    <>
      <div
        style={{
          display: "flex",
          alignItems: "start",
          gap: "var(--ct-spacing-xs)",
          minInlineSize: 0,
        }}
      >
        <div style={{ flex: "1 1 0", minInlineSize: 0 }}>
          {reference && props.collectionMode !== "remove" ? (
            <WorkbookReferenceControl
              field={reference}
              label={props.field.label}
              value={edit.value ?? ""}
              disabled={!edit.canEdit}
              sourceRecordId={edit.identity.recordId}
              retained={[
                ...(edit.draft?.references ?? []),
                ...savedCellReference(
                  edit.baseline?.cells[props.field.fieldKey],
                ),
              ]}
              testId={props.testId}
              invalid={props.invalid}
              describedBy={props.describedBy}
              focusTargetRef={(element) => {
                edit.controlRef.current = element;
              }}
              onChange={edit.update}
              onAccept={(items) =>
                edit.selectReferences(
                  items.map((item) => ({
                    recordId: item.identity.id,
                    displayText: item.displayText,
                    viewSchemaId: item.viewSchemaId,
                  })),
                )
              }
            />
          ) : (
            <GenericMutationControl
              {...props}
              surface={
                inspectorFieldLayout(
                  edit.identity.viewSchemaId,
                  props.field,
                ) === "property"
                  ? "property"
                  : "form"
              }
              dirty={edit.draft !== null}
              disabled={!edit.canEdit}
              readOnly={!edit.canEdit && !edit.needsResume}
              value={edit.value ?? ""}
              focusTargetRef={(element) => {
                edit.controlRef.current = element;
              }}
              onChange={edit.update}
            />
          )}
        </div>
        {props.field.clearable && props.field.writeKind === "direct_value" ? (
          <Button
            tone="quiet"
            disabled={!edit.canEdit}
            style={{
              minInlineSize:
                cartularyDesignPresentation.inspector.fieldActionMinSizePx,
              minBlockSize:
                cartularyDesignPresentation.inspector.fieldActionMinSizePx,
              padding: "var(--ct-spacing-xs)",
            }}
            aria-label={`Clear ${props.field.label}`}
            onClick={() => edit.update(null)}
          >
            Clear
          </Button>
        ) : null}
      </div>
      {edit.draft?.value === null ? (
        <span role="status">Sets the value to Not set when updated.</span>
      ) : null}
    </>
  );
}
