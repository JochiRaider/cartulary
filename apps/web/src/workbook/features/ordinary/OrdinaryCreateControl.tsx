import {
  getReferencePickerTarget,
  type ViewContract,
} from "@cartulary/view-contracts";
import { type ComponentProps, useContext, useSyncExternalStore } from "react";
import { TextArea } from "../../../shared/controls/controls";
import { GenericMutationControl } from "../../components/GenericMutationControl";
import { WorkbookAuthoringReferenceControl } from "../../components/WorkbookAuthoringReferenceControl";
import { WorkbookReferenceContext } from "../../components/WorkbookReferenceControl";
import type { WorkbookOrdinaryCreateOwner } from "./WorkbookOrdinaryCreateOwner";

/** Borrowed authoring controls. Selected identity is retained by the owner, never a query page. */
export function OrdinaryCreateControl({
  owner,
  contract,
  ...props
}: ComponentProps<typeof GenericMutationControl> & {
  owner: WorkbookOrdinaryCreateOwner;
  contract: ViewContract;
}) {
  const snapshot = useSyncExternalStore(owner.subscribe, owner.getSnapshot);
  const actor = useContext(WorkbookReferenceContext)?.actorPresentation;
  if (!owner.supports(contract.viewSchemaId))
    return <GenericMutationControl {...props} />;
  const schema = snapshot.schemas[contract.viewSchemaId];
  if (!schema) return null;
  const target = getReferencePickerTarget(
    contract.viewSchemaId,
    props.field.fieldKey,
  );
  const retained = schema.draft.references[props.field.fieldKey];
  const selected =
    retained ??
    (props.value
      ? props.value.split("\n").map((recordId) => {
          return target?.identityKind === "incident_member"
            ? {
                recordId,
                displayText:
                  actor?.userId === recordId
                    ? `${actor.displayName} (${recordId})`
                    : recordId,
                viewSchemaId: null,
              }
            : {
                recordId,
                displayText: recordId,
                viewSchemaId: target?.viewSchemaIds[0] ?? null,
              };
        })
      : []);
  if (!owner.canAuthor())
    return (
      <TextArea
        aria-label={props.ariaLabel ?? `${props.field.label} retained draft`}
        // The retained draft stands in a grid cell or in an inspector row
        // and takes the box of either.
        box="content"
        data-testid={props.testId}
        readOnly
        rows={1}
        ref={props.focusTargetRef}
        value={
          target
            ? selected
                .map((item) => item.displayText || item.recordId)
                .join("\n")
            : props.value
        }
        style={{
          width: "100%",
          boxSizing: "border-box",
          color: "inherit",
          background: "transparent",
        }}
      />
    );
  const reader = owner.getReader();
  if (target && reader)
    return (
      <div
        style={{
          display: "grid",
          gridTemplateColumns: "minmax(0, 1fr) auto",
          ...(props.surface === "grid"
            ? ({ position: "absolute", inset: 0 } as const)
            : {}),
          alignItems: "center",
          gap: "var(--ct-spacing-xs)",
          minWidth: 0,
        }}
      >
        <div
          style={{ position: "relative", minWidth: 0, alignSelf: "stretch" }}
        >
          <GenericMutationControl {...props} disabled={false} />
        </div>
        <WorkbookAuthoringReferenceControl
          targetKey={`ordinary:${contract.viewSchemaId}:${schema.draft.id}:${props.field.fieldKey}`}
          maximum={props.field.writeKind === "action_payload" ? 64 : 1}
          compact={props.surface === "grid"}
          label={props.field.label}
          testId={`${props.testId}-options`}
          target={target}
          multiple={props.field.writeKind === "action_payload"}
          selected={selected}
          reader={reader}
          revision={schema.referenceRevision}
          disabled={false}
          onApply={(items) =>
            owner.selectReferences(
              contract.viewSchemaId,
              props.field.fieldKey,
              items,
            )
          }
        />
      </div>
    );
  return <GenericMutationControl {...props} disabled={false} />;
}
