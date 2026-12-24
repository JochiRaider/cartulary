import { cartularyDesignPresentation } from "@cartulary/ui-contracts";
import type {
  InspectorDisabledCondition,
  InspectorFeatureGroup,
} from "@cartulary/view-contracts";
import {
  type CSSProperties,
  type ReactNode,
  useCallback,
  useContext,
  useId,
  useRef,
} from "react";
import { Button } from "../../../shared/controls/controls";
import type { WorkbookIncidentRole } from "../../../shared/workbookShellContracts";
import { useWorkbookCommand } from "../../commands/WorkbookCommands";
import type {
  WorkbookCommandDescriptor,
  WorkbookCommandFamily,
} from "../../commands/workbookCommandIndex";
import { workbookTypography } from "../../components/workbookFormStyles";
import type { WorkbookRecordSubject } from "../../ports/WorkbookRecordSubject";
import {
  WorkbookInspectorCommandSubject,
  WorkbookInspectorFeatureCommandFocus,
  WorkbookInspectorSectionReveal,
} from "./WorkbookInspectorCommandSubject";
import type { WorkbookInspectorActionBinding } from "./workbookInspectorPresentationModel";
import {
  type WorkbookInspectorDisabledReason,
  workbookInspectorCommandFamily,
  workbookInspectorDisabledReason,
  workbookInspectorDisabledReasonText,
} from "./workbookInspectorPresentationModel";

export const inspectorCommandRowStyle = {
  inlineSize: "100%",
  justifyContent: "flex-start",
  textAlign: "start",
} satisfies CSSProperties;

export function WorkbookInspectorActionOutcome({
  id,
  outcome,
}: {
  readonly id: string;
  readonly outcome: WorkbookInspectorActionBinding["outcome"];
}) {
  return (
    <p id={id} style={outcomeStyle}>
      {cartularyDesignPresentation.inspector.actionOutcomes[outcome]}
    </p>
  );
}

export function WorkbookInspectorActionGroup({
  children,
  label = "Actions",
}: {
  readonly children: ReactNode;
  readonly label?: string | undefined;
}) {
  return (
    <fieldset aria-label={label} style={actionGroupStyle}>
      {children}
    </fieldset>
  );
}

export function WorkbookInspectorContextualAction({
  binding,
  currentIncidentRole,
  disabledTokens,
  additionalDisabledReason,
  descriptionId,
  outcomeDescriptionId,
  onInvoke,
  content,
}: {
  readonly binding: WorkbookInspectorActionBinding;
  readonly currentIncidentRole: WorkbookIncidentRole | null;
  readonly disabledTokens: ReadonlySet<InspectorDisabledCondition>;
  readonly additionalDisabledReason?:
    | WorkbookInspectorDisabledReason
    | undefined;
  readonly descriptionId?: string | undefined;
  readonly outcomeDescriptionId?: string | undefined;
  readonly onInvoke: () => void;
  /** Active authoring and feedback bound to this command. */
  readonly content?: ReactNode | undefined;
}) {
  const subject = useContext(WorkbookInspectorCommandSubject);
  const reveal = useContext(WorkbookInspectorSectionReveal);
  const command = useRef<HTMLButtonElement>(null);
  const { featureGroupKey, panelId } = binding.featureGroup;
  const returnFocus = useCallback(() => {
    const button = command.current;
    if (button === null || button.disabled) {
      reveal?.(panelId);
      return;
    }
    button.focus({ preventScroll: true });
    button.scrollIntoView?.({ block: "nearest", inline: "nearest" });
  }, [reveal, panelId]);
  const reasonId = useId();
  const outcomeId = useId();
  const reason =
    workbookInspectorDisabledReason({
      currentIncidentRole,
      featureGroup: binding.featureGroup,
      stateTokens: disabledTokens,
    }) ??
    additionalDisabledReason ??
    null;
  useWorkbookCommand(
    inspectorRecordCommand(subject, {
      id: `record.${binding.semanticKey}`,
      family: workbookInspectorCommandFamily(binding.featureGroup),
      label: binding.featureGroup.label,
      terms: [binding.featureGroup.panelId],
      unavailable: reason ? workbookInspectorDisabledReasonText(reason) : null,
      invoke: () => {
        onInvoke();
        return true;
      },
    }),
  );
  return (
    <>
      <div style={contextualActionStyle}>
        <Button
          {...workbookInspectorActionSemanticProps(
            binding,
            [
              outcomeDescriptionId ?? outcomeId,
              ...(reason === null ? [] : [descriptionId ?? reasonId]),
            ].join(" "),
          )}
          ref={command}
          disabled={reason !== null}
          tone="quiet"
          style={inspectorCommandRowStyle}
          onClick={onInvoke}
        >
          {binding.featureGroup.label}
        </Button>
        {outcomeDescriptionId ? null : (
          <WorkbookInspectorActionOutcome
            id={outcomeId}
            outcome={binding.outcome}
          />
        )}
        {reason === null || descriptionId ? null : (
          <WorkbookInspectorDisabledReasonMessage id={reasonId}>
            {workbookInspectorDisabledReasonText(reason)}
          </WorkbookInspectorDisabledReasonMessage>
        )}
      </div>
      {content === undefined ? null : (
        <div
          data-inspector-feature-content={featureGroupKey}
          style={featureContentStyle}
        >
          <WorkbookInspectorFeatureCommandFocus value={returnFocus}>
            {content}
          </WorkbookInspectorFeatureCommandFocus>
        </div>
      )}
    </>
  );
}

/**
 * One eligible record-context entry (Core 03 REQ-03-321). Rendering it reads
 * nothing: the destination owner issues every request after activation.
 */
export function WorkbookInspectorRecordContextEntryAction({
  identity,
  label,
  destinationLabel,
  outcome,
  onInvoke,
}: {
  readonly identity: string;
  readonly label: string;
  readonly destinationLabel: string;
  /** The outcome description, which names the destination. */
  readonly outcome: string;
  readonly onInvoke: (trigger: HTMLElement | null) => void;
}) {
  const subject = useContext(WorkbookInspectorCommandSubject);
  const outcomeId = useId();
  useWorkbookCommand(
    inspectorRecordCommand(subject, {
      id: `record.context.${identity}`,
      family: "Follow up",
      label,
      terms: ["workflow", destinationLabel],
      unavailable: null,
      invoke: () => {
        onInvoke(null);
        return true;
      },
    }),
  );
  return (
    <div style={contextualActionStyle}>
      <Button
        aria-describedby={outcomeId}
        data-record-context-entry={identity}
        tone="quiet"
        style={inspectorCommandRowStyle}
        onClick={(event) => onInvoke(event.currentTarget)}
      >
        {label}
      </Button>
      <p id={outcomeId} style={outcomeStyle}>
        {outcome}
      </p>
    </div>
  );
}

/**
 * The Commands descriptor of an admitted feature group that has no command
 * row (Core 03 REQ-03-319). Its owner presents it inside its home section, so
 * invoking the command goes there and never runs the feature.
 */
export function WorkbookInspectorHomeCommand({
  featureGroup,
  semanticKey,
  panelLabel,
  currentIncidentRole,
  disabledTokens,
  beforeReveal,
}: {
  readonly featureGroup: InspectorFeatureGroup;
  readonly semanticKey: string;
  readonly panelLabel: string;
  readonly currentIncidentRole: WorkbookIncidentRole | null;
  readonly disabledTokens: ReadonlySet<InspectorDisabledCondition>;
  /** Prepares the panel the command opens, such as expanding a region. */
  readonly beforeReveal?: (() => void) | undefined;
}) {
  const subject = useContext(WorkbookInspectorCommandSubject);
  const reveal = useContext(WorkbookInspectorSectionReveal);
  const reason = workbookInspectorDisabledReason({
    currentIncidentRole,
    featureGroup,
    stateTokens: disabledTokens,
  });
  useWorkbookCommand(
    reveal === null
      ? null
      : inspectorRecordCommand(subject, {
          id: `record.${semanticKey}`,
          family: workbookInspectorCommandFamily(featureGroup),
          label: featureGroup.label,
          terms: [featureGroup.panelId, panelLabel],
          unavailable: reason
            ? workbookInspectorDisabledReasonText(reason)
            : null,
          invoke: () => {
            beforeReveal?.();
            return reveal(featureGroup.panelId);
          },
        }),
  );
  return null;
}

/**
 * One record-targeted command of the attached inspector. The captured target
 * must still be the inspected record when the command is used.
 */
function inspectorRecordCommand(
  subject: WorkbookRecordSubject | null,
  command: {
    readonly id: string;
    readonly family: WorkbookCommandFamily;
    readonly label: string;
    readonly terms: readonly string[];
    readonly unavailable: string | null;
    readonly invoke: () => boolean;
  },
): WorkbookCommandDescriptor | null {
  if (subject === null) return null;
  const current = (
    target: Parameters<WorkbookCommandDescriptor["invoke"]>[0],
  ) =>
    target.kind === "record" &&
    target.recordId === subject.recordId &&
    target.viewSchemaId === subject.viewSchemaId;
  return {
    id: command.id,
    family: command.family,
    label: command.label,
    terms: command.terms,
    targetKind: "record",
    availability: (target) =>
      current(target) ? command.unavailable : "The selected record changed.",
    invoke: (target) =>
      current(target) && command.unavailable === null && command.invoke(),
  };
}

function workbookInspectorActionSemanticProps(
  binding: WorkbookInspectorActionBinding,
  descriptionId?: string,
) {
  return {
    "aria-describedby": descriptionId,
    "data-feature-group-key": binding.featureGroup.featureGroupKey,
    "data-route-kind": binding.featureGroup.routeBinding.kind,
    "data-route-owner": binding.featureGroup.routeBinding.owner,
    "data-testid": binding.testId,
  } as const;
}

export function WorkbookInspectorDisabledReasonMessage({
  children,
  id,
}: {
  readonly children: ReactNode;
  readonly id: string;
}) {
  return (
    <p id={id} style={disabledReasonStyle}>
      {children}
    </p>
  );
}

const actionGroupStyle = {
  display: "grid",
  gap: "var(--ct-spacing-sm)",
  minInlineSize: 0,
  margin: 0,
  padding: 0,
  border: 0,
} satisfies CSSProperties;
const contextualActionStyle = {
  display: "grid",
  gap: "var(--ct-spacing-xs)",
  justifyItems: "stretch",
} satisfies CSSProperties;
const featureContentStyle = {
  paddingBlock: "var(--ct-spacing-sm)",
  minInlineSize: 0,
} satisfies CSSProperties;
const outcomeStyle = {
  ...workbookTypography("metadata"),
  color: "var(--ct-colors-ink-muted)",
  margin: 0,
  paddingInlineStart: "var(--ct-spacing-sm)",
} satisfies CSSProperties;
const disabledReasonStyle = {
  ...workbookTypography("metadata"),
  flexBasis: "100%",
  margin: 0,
  paddingInlineStart: "var(--ct-spacing-sm)",
  color: "var(--ct-colors-ink-muted)",
} satisfies CSSProperties;
