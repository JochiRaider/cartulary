import type {
  ReferencePickerTarget,
  ViewFieldContract,
} from "@cartulary/view-contracts";
import { useContext, useEffect, useRef, useState } from "react";
import { useSelectedReferenceRemovalFocus } from "../../components/useSelectedReferenceRemovalFocus";
import { WorkbookAuthoringReferencePicker } from "../../components/WorkbookAuthoringReferencePicker";
import { WorkbookCandidateAuthorityContext } from "../../hooks/useWorkbookCandidateDiscovery";
import { WorkbookInspectorActionButton as Button } from "../../inspector/presentation/WorkbookInspectorActions";
import type { WorkbookAuthoringReadPort } from "../../ports/WorkbookAuthoringReadPort";

/** One direct reference of anchored Evidence: a Party or an incident member. */
export function RelatedEvidenceReferenceControl({
  disabled,
  targetKey,
  field,
  target,
  value,
  labels,
  reader,
  revision,
  errorId,
  onChange,
}: {
  readonly disabled: boolean;
  readonly targetKey: string;
  readonly field: ViewFieldContract;
  readonly target: ReferencePickerTarget;
  readonly value: string;
  readonly labels: Readonly<Record<string, string>>;
  readonly reader: WorkbookAuthoringReadPort;
  readonly revision: number;
  readonly errorId?: string | undefined;
  readonly onChange: (
    value: string,
    labels: Readonly<Record<string, string>>,
  ) => void;
}) {
  const [openTarget, setOpenTarget] = useState<string | null>(null);
  const open = openTarget === targetKey;
  if (openTarget !== null && openTarget !== targetKey) setOpenTarget(null);
  const setOpen = (value: boolean) => setOpenTarget(value ? targetKey : null);
  useEffect(() => {
    if (disabled) setOpenTarget(null);
  }, [disabled]);
  const trigger = useRef<HTMLButtonElement>(null);
  const group = useRef<HTMLFieldSetElement>(null);
  const authority = useContext(WorkbookCandidateAuthorityContext);
  const removalFocus = useSelectedReferenceRemovalFocus({
    ids: value ? [value] : [],
    scopeKey: `${targetKey}:${field.fieldKey}:${authority.identity}`,
    disabled: disabled || !authority.canRead,
    fallback: () => trigger.current,
    groupRef: group,
  });
  const close = () => {
    setOpen(false);
    trigger.current?.focus({ preventScroll: true });
  };
  return (
    <fieldset
      ref={group}
      aria-label={`${field.label} selected reference`}
      data-reference-focus-fallback
      tabIndex={-1}
      style={{
        display: "grid",
        gap: "var(--ct-spacing-xs)",
        minWidth: 0,
        border: 0,
        margin: 0,
        padding: 0,
      }}
    >
      <span>
        {field.label}:{" "}
        {value
          ? (labels[value] ??
            `Selected ${identityNoun(target)} (availability needs review)`)
          : "None selected"}
      </span>
      {value ? (
        <Button
          ref={removalFocus.buttonRef(value)}
          type="button"
          tone="secondary"
          disabled={disabled || !authority.canRead}
          onClick={(event) =>
            removalFocus.remove(value, event.currentTarget, () =>
              onChange("", {}),
            )
          }
        >
          Remove {field.label}
        </Button>
      ) : null}
      <Button
        ref={trigger}
        aria-describedby={errorId}
        type="button"
        tone="secondary"
        disabled={disabled || !authority.canRead}
        onClick={() => setOpen(true)}
      >
        Choose {field.label}
      </Button>
      {open && !disabled ? (
        <ReferencePicker
          key={targetKey}
          targetKey={targetKey}
          target={target}
          label={field.label}
          fieldKey={field.fieldKey}
          value={value}
          labels={labels}
          reader={reader}
          revision={revision}
          onCancel={close}
          onApply={(id, names) => {
            onChange(id, names);
            close();
          }}
        />
      ) : null}
    </fieldset>
  );
}
function ReferencePicker({
  targetKey,
  target,
  label,
  fieldKey,
  value,
  labels,
  reader,
  revision,
  onApply,
  onCancel,
}: {
  readonly targetKey: string;
  readonly target: ReferencePickerTarget;
  readonly label: string;
  readonly fieldKey: string;
  readonly value: string;
  readonly labels: Readonly<Record<string, string>>;
  readonly reader: WorkbookAuthoringReadPort;
  readonly revision: number;
  readonly onApply: (
    id: string,
    labels: Readonly<Record<string, string>>,
  ) => void;
  readonly onCancel: () => void;
}) {
  return (
    <WorkbookAuthoringReferencePicker
      regionLabel={`Choose ${label}`}
      targetKey={`${targetKey}:${fieldKey}`}
      label={label}
      testId={`related-evidence-reference-${fieldKey}`}
      target={target}
      multiple={false}
      maximum={1}
      selected={
        value
          ? [
              {
                recordId: value,
                displayText: labels[value] ?? value,
                viewSchemaId:
                  target.identityKind === "incident_member"
                    ? null
                    : (target.viewSchemaIds[0] ?? null),
              },
            ]
          : []
      }
      reader={reader}
      revision={revision}
      disabled={false}
      onCancel={onCancel}
      applyLabel={`Apply ${identityNoun(target)}`}
      cancelLabel={`Cancel ${identityNoun(target)} selection`}
      onApply={(items) =>
        onApply(
          items[0]?.recordId ?? "",
          Object.fromEntries(
            items.map((item) => [item.recordId, item.displayText]),
          ),
        )
      }
    />
  );
}
function identityNoun(target: ReferencePickerTarget): string {
  return target.identityKind === "incident_member"
    ? "member"
    : target.identityKind === "party"
      ? "Party"
      : "record";
}
