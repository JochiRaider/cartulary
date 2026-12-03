import { cartularyDesignPresentation } from "@cartulary/ui-contracts";
import type {
  InspectorConfig,
  InspectorDisabledCondition,
} from "@cartulary/view-contracts";
import { type CSSProperties, type ReactNode, useId, useMemo } from "react";
import type { WorkbookIncidentRole } from "../../shared/workbookShellContracts";
import { workbookFormMessageStyle } from "../components/workbookFormStyles";
import type { InspectorContextualCapability } from "./inspectorCapabilityResolver";
import {
  WorkbookInspectorActionGroup,
  WorkbookInspectorContextualAction,
  WorkbookInspectorDisabledReasonMessage,
  WorkbookInspectorRecordContextEntryAction,
} from "./presentation/WorkbookInspectorActions";
import {
  bindWorkbookInspectorAction,
  type WorkbookInspectorActionBinding,
  type WorkbookInspectorDisabledReason,
  type WorkbookInspectorWorkflowGroupKey,
  workbookInspectorDisabledReason,
  workbookInspectorDisabledReasonKey,
  workbookInspectorDisabledReasonText,
  workbookInspectorWorkflowGroup,
  workbookInspectorWorkflowGroups,
} from "./presentation/workbookInspectorPresentationModel";
import {
  recordContextEntryIdentity,
  type WorkbookRecordContextEntry,
} from "./WorkbookRecordContextEntries";

/** What the Workflow section adds to its declared commands (REQ-03-319). */
export type WorkbookInspectorWorkflowContent = {
  /** The owner's editor for the surface's Workflow state patch, when admitted. */
  readonly changeState: ReactNode | null;
  readonly entries: readonly WorkbookRecordContextEntry[];
  readonly onOpenEntry: (
    entry: WorkbookRecordContextEntry,
    trigger: HTMLElement | null,
  ) => void;
};

export function WorkbookInspectorContextualActions({
  config,
  currentIncidentRole,
  disabledTokens,
  additionalDisabledReasons,
  capabilities,
  featureContent = {},
  onAction,
  workflow,
}: {
  readonly config: InspectorConfig;
  readonly currentIncidentRole: WorkbookIncidentRole | null;
  readonly disabledTokens: ReadonlySet<InspectorDisabledCondition>;
  readonly additionalDisabledReasons?:
    | ReadonlyMap<string, WorkbookInspectorDisabledReason>
    | undefined;
  readonly capabilities: readonly InspectorContextualCapability[];
  readonly featureContent?: Readonly<Record<string, ReactNode>> | undefined;
  readonly onAction: (capability: InspectorContextualCapability) => void;
  /** Present only for the Workflow section, which renders in groups. */
  readonly workflow?: WorkbookInspectorWorkflowContent | undefined;
}) {
  const groupId = useId();
  const bindings = useMemo(() => {
    const unique = new Map(
      capabilities.map((capability) => [capability.semanticKey, capability]),
    );
    const order = new Map(
      config.featureGroups.map((feature, index) => [
        feature.featureGroupKey,
        index,
      ]),
    );
    return [...unique.values()]
      .sort(
        (a, b) =>
          (order.get(a.featureGroup.featureGroupKey) ?? 0) -
          (order.get(b.featureGroup.featureGroupKey) ?? 0),
      )
      .map((capability) => bindWorkbookInspectorAction(config, capability));
  }, [capabilities, config]);
  const reasons = new Map<
    string,
    { id: string; reason: WorkbookInspectorDisabledReason }
  >();
  const descriptions = new Map<string, string>();
  for (const binding of bindings) {
    const reason =
      workbookInspectorDisabledReason({
        currentIncidentRole,
        featureGroup: binding.featureGroup,
        stateTokens: disabledTokens,
      }) ??
      additionalDisabledReasons?.get(binding.featureGroup.featureGroupKey);
    if (!reason) continue;
    const key = workbookInspectorDisabledReasonKey(reason);
    let shared = reasons.get(key);
    if (!shared) {
      shared = { id: `${groupId}-${reasons.size}`, reason };
      reasons.set(key, shared);
    }
    descriptions.set(binding.semanticKey, shared.id);
  }
  for (const featureKey of Object.keys(featureContent)) {
    if (
      !bindings.some(
        (binding) => binding.featureGroup.featureGroupKey === featureKey,
      )
    )
      throw new Error(
        `Inspector content has no admitted command: ${config.viewSchemaId}/${featureKey}`,
      );
  }
  const entries = workflow?.entries ?? [];
  const changeState = workflow?.changeState ?? null;
  if (bindings.length === 0 && entries.length === 0 && changeState === null)
    return null;
  const outcomes = [...new Set(bindings.map((binding) => binding.outcome))];
  const row = (binding: WorkbookInspectorActionBinding) => (
    <li
      key={binding.semanticKey}
      data-inspector-feature={binding.featureGroup.featureGroupKey}
    >
      <WorkbookInspectorContextualAction
        binding={binding}
        outcomeDescriptionId={
          outcomes.length === 1
            ? `${groupId}-outcome-${binding.outcome}`
            : undefined
        }
        descriptionId={descriptions.get(binding.semanticKey)}
        currentIncidentRole={currentIncidentRole}
        disabledTokens={disabledTokens}
        additionalDisabledReason={additionalDisabledReasons?.get(
          binding.featureGroup.featureGroupKey,
        )}
        onInvoke={() => onAction(binding.capability)}
      />
      {featureContent[binding.featureGroup.featureGroupKey] !== undefined ? (
        <div
          data-inspector-feature-content={binding.featureGroup.featureGroupKey}
          style={{
            paddingBlock: "var(--ct-spacing-sm)",
            minInlineSize: 0,
          }}
        >
          {featureContent[binding.featureGroup.featureGroupKey]}
        </div>
      ) : null}
    </li>
  );
  // Declared order holds inside each group. A heading renders only when two
  // or more groups hold a row, and an empty group reserves no space.
  const groups = workflow
    ? workbookInspectorWorkflowGroups.flatMap(({ key, label }) => {
        const rows = bindings
          .filter(
            (binding) =>
              workbookInspectorWorkflowGroup(binding.capability) === key,
          )
          .map(row);
        const content = groupContent(key, rows, workflow);
        return content === null ? [] : [{ key, label, content }];
      })
    : null;
  return (
    <WorkbookInspectorActionGroup label="Contextual actions">
      {(outcomes.length === 1 ? outcomes : []).map((outcome) => (
        <p
          key={outcome}
          id={`${groupId}-outcome-${outcome}`}
          style={{
            margin: 0,
            color: "var(--ct-colors-ink-muted)",
            font: "inherit",
          }}
        >
          {cartularyDesignPresentation.inspector.actionOutcomes[outcome]}
        </p>
      ))}
      {groups === null ? (
        <ol style={listStyle}>{bindings.map(row)}</ol>
      ) : (
        groups.map(({ key, label, content }) => {
          // A lone group is the section's own content: it takes no heading
          // and no name. Several groups are each named by their heading, as
          // plain groups and never as page landmarks.
          if (groups.length === 1)
            return (
              <div
                key={key}
                data-inspector-workflow-group={key}
                style={groupStyle}
              >
                {content}
              </div>
            );
          const headingId = `${groupId}-group-${key}`;
          return (
            <fieldset
              key={key}
              data-inspector-workflow-group={key}
              aria-labelledby={headingId}
              style={{ ...groupStyle, border: 0, margin: 0, padding: 0 }}
            >
              <h4 id={headingId} style={workbookFormMessageStyle}>
                {label}
              </h4>
              {content}
            </fieldset>
          );
        })
      )}
      {[...reasons.values()].map(({ id, reason }) => (
        <WorkbookInspectorDisabledReasonMessage key={id} id={id}>
          {workbookInspectorDisabledReasonText(reason)}
        </WorkbookInspectorDisabledReasonMessage>
      ))}
    </WorkbookInspectorActionGroup>
  );
}

function groupContent(
  key: WorkbookInspectorWorkflowGroupKey,
  rows: readonly ReactNode[],
  workflow: WorkbookInspectorWorkflowContent,
): ReactNode | null {
  const entries = key === "open_in" ? workflow.entries : [];
  const changeState = key === "change_state" ? workflow.changeState : null;
  if (rows.length === 0 && entries.length === 0 && changeState === null)
    return null;
  return (
    <>
      {changeState}
      {rows.length === 0 && entries.length === 0 ? null : (
        <ol style={listStyle}>
          {rows}
          {entries.map((entry) => {
            const identity = recordContextEntryIdentity(entry.entry);
            return (
              <li key={identity}>
                <WorkbookInspectorRecordContextEntryAction
                  identity={identity}
                  label={entry.entry.label}
                  destinationLabel={entry.destinationLabel}
                  onInvoke={(trigger) => workflow.onOpenEntry(entry, trigger)}
                />
              </li>
            );
          })}
        </ol>
      )}
    </>
  );
}
const listStyle = {
  listStyle: "none",
  display: "grid",
  gap: "var(--ct-spacing-xs)",
  margin: 0,
  padding: 0,
} satisfies CSSProperties;
const groupStyle = {
  display: "grid",
  gap: "var(--ct-spacing-xs)",
  minInlineSize: 0,
} satisfies CSSProperties;
