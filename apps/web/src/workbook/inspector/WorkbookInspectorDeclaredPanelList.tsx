import type {
  InspectorConfig,
  InspectorDisabledCondition,
  InspectorPanelId,
} from "@cartulary/view-contracts";
import { type ReactNode, useContext } from "react";
import type { WorkbookIncidentRole } from "../../shared/workbookShellContracts";
import { workbookInspectorSectionFocusDestination } from "../layout/workbookInspectorNavigation";
import { emptyWorkbookQueryState } from "../models/workbookQuery";
import { useWorkbookWorkbench } from "../navigation/WorkbookWorkbenchContext";
import type { WorkbookRecordSubject } from "../ports/WorkbookRecordSubject";
import { admitCanonicalInspectorFeature } from "./canonicalInspectorAdmission";
import {
  type InspectorContextualCapability,
  inspectorContextualCapabilities,
  inspectorHomeFeatures,
} from "./inspectorCapabilityResolver";
import { WorkbookInspectorHomeCommand } from "./presentation/WorkbookInspectorActions";
import {
  WorkbookInspectorPanelContent,
  type WorkbookInspectorPanelModel,
} from "./presentation/WorkbookInspectorPanelContent";
import type { WorkbookInspectorSection } from "./presentation/WorkbookInspectorShell";
import type { WorkbookInspectorDisabledReason } from "./presentation/workbookInspectorPresentationModel";
import { WorkbookInspectorContextualActions } from "./WorkbookInspectorContextualActions";
import {
  inspectorRecordReferenceFeature,
  WorkbookInspectorReferencedByRegion,
} from "./WorkbookInspectorReferencedByRegion";
import {
  useWorkbookRecordContextEntries,
  type WorkbookRecordContextRow,
} from "./WorkbookRecordContextEntries";
import { WorkbookRecordReferenceContext } from "./WorkbookRecordReferenceContext";

export function WorkbookInspectorDeclaredPanelList({
  config,
  modelsByPanel,
  currentIncidentRole,
  disabledTokens,
  additionalDisabledReasons,
  panelRef,
  onContextualAction,
  rowValue,
  subject,
  creationAttachment,
  children,
}: {
  readonly config: InspectorConfig;
  readonly modelsByPanel: Partial<
    Record<InspectorPanelId, WorkbookInspectorPanelModel | undefined>
  >;
  readonly currentIncidentRole: WorkbookIncidentRole | null;
  readonly disabledTokens: ReadonlySet<InspectorDisabledCondition>;
  readonly additionalDisabledReasons?:
    | ReadonlyMap<string, WorkbookInspectorDisabledReason>
    | undefined;
  readonly panelRef?:
    | ((panelId: InspectorPanelId, element: HTMLElement | null) => void)
    | undefined;
  readonly onContextualAction: (
    capability: InspectorContextualCapability,
  ) => void;
  /**
   * The committed value of one field of the selected saved row's current
   * view row. Field-seeded pivots and record-context entries read only this.
   */
  readonly rowValue?: ((fieldKey: string) => unknown) | undefined;
  readonly subject: WorkbookRecordSubject | null;
  readonly creationAttachment?:
    | { readonly id: string; readonly viewSchemaId: string }
    | undefined;
  readonly children: (
    sections: readonly WorkbookInspectorSection[],
  ) => ReactNode;
}) {
  const workbench = useWorkbookWorkbench();
  const recordContextRow: WorkbookRecordContextRow | null =
    subject?.kind === "live"
      ? {
          recordId: subject.recordId,
          label: subject.label,
          value: (fieldKey) => rowValue?.(fieldKey),
        }
      : null;
  const recordContextEntries = useWorkbookRecordContextEntries(
    config.viewSchemaId,
    recordContextRow,
  );
  const recordReferences = useContext(WorkbookRecordReferenceContext);
  // Referenced by reads only when expanded; its Inspect command expands it
  // before revealing its panel (Core 03 REQ-03-325).
  const referencedBy = inspectorRecordReferenceFeature(config);
  // The Workflow state patch is one declared binding; its editor is the
  // owner's. A surface without the binding shows no Change state group.
  const stateChangeAdmitted = config.featureGroups.some(
    (feature) =>
      feature.panelId === "workflow" &&
      feature.routeBinding.kind === "record_patch" &&
      admitCanonicalInspectorFeature(config, feature.featureGroupKey) !== null,
  );
  // A pivot is navigation owned by the workbench, the same on every surface.
  // Its seed is the selected record or one field of the selected row.
  const pivotSeed = (
    capability: Extract<
      InspectorContextualCapability,
      { kind: "surface_pivot" }
    >,
  ): string | null => {
    if (subject?.kind !== "live") return null;
    if (capability.source.kind === "selected_record_id")
      return subject.recordId;
    const fieldKey = capability.source.sourceFieldKey;
    const value = fieldKey === undefined ? undefined : rowValue?.(fieldKey);
    return typeof value === "string" && value !== "" ? value : null;
  };
  const dispatch = (capability: InspectorContextualCapability) => {
    if (capability.kind !== "surface_pivot") {
      onContextualAction(capability);
      return;
    }
    const value = pivotSeed(capability);
    if (value === null || !workbench) return;
    workbench.pivot(
      capability.targetViewSchemaId,
      {
        ...emptyWorkbookQueryState(),
        filters: [
          { fieldKey: capability.targetFieldKey, op: "eq", arg: { value } },
        ],
      },
      // The selected record anchors the Return origin. It names the filter
      // only when the pivot seeds that record: a field-seeded pivot names
      // another record, whose label this inspector does not hold.
      subject?.kind === "live"
        ? { recordId: subject.recordId, label: subject.label }
        : undefined,
    );
  };
  const sections = config.panels.flatMap(
    (panel): WorkbookInspectorSection[] => {
      const model = modelsByPanel[panel.panelId];
      if (subject?.kind === "deleted" && panel.panelId !== "history") {
        return [];
      }
      if (
        subject === null &&
        (panel.panelId === "history" || model === undefined)
      ) {
        return [];
      }
      if (!model)
        throw new Error(
          `Missing inspector panel contribution: ${config.viewSchemaId}/${panel.panelId}`,
        );
      if (
        subject === null &&
        (!creationAttachment?.id ||
          creationAttachment.viewSchemaId !== config.viewSchemaId)
      )
        throw new Error(
          `Missing inspector creation attachment: ${config.viewSchemaId}/${panel.panelId}`,
        );
      if (model.access === "concealed" || currentIncidentRole === null)
        return [];
      const capabilities =
        subject?.kind === "live"
          ? inspectorContextualCapabilities({
              config,
              panelId: panel.panelId,
            })
          : [];
      // A group whose owner presents it inside this panel still contributes
      // one Commands descriptor, which goes to the panel (REQ-03-319).
      const homeFeatures =
        subject?.kind === "live"
          ? inspectorHomeFeatures({ config, panelId: panel.panelId })
          : [];
      // A pivot with no seed value, or with no workbench to navigate, is
      // unavailable under REQ-03-319 step 4.
      const disabledReasons = new Map(additionalDisabledReasons);
      for (const capability of capabilities)
        if (
          capability.kind === "surface_pivot" &&
          (pivotSeed(capability) === null || !workbench)
        )
          disabledReasons.set(capability.featureGroup.featureGroupKey, {
            kind: "condition",
            condition: "pivot_target_unavailable",
          });
      // Workflow renders in the four groups of REQ-03-319. A record-context
      // entry renders only for a selected saved row, and rendering it reads
      // nothing from its profile.
      const workflow =
        subject?.kind === "live" && panel.panelId === "workflow"
          ? {
              changeState:
                stateChangeAdmitted && model.changeState !== undefined
                  ? model.changeState
                  : null,
              entries: recordContextEntries,
              onOpenEntry: (
                entry: (typeof recordContextEntries)[number],
                trigger: HTMLElement | null,
              ) => {
                if (recordContextRow) entry.activate(recordContextRow, trigger);
              },
            }
          : undefined;
      const hasCommands =
        subject?.kind === "live" &&
        (capabilities.length > 0 ||
          (workflow !== undefined &&
            (workflow.entries.length > 0 || workflow.changeState !== null)));
      return [
        {
          panel,
          ...(model.attention ? { attention: model.attention } : {}),
          focusDestination: workbookInspectorSectionFocusDestination,
          elementRef: (element) => panelRef?.(panel.panelId, element),
          content: (
            <>
              {homeFeatures.map(({ featureGroup, semanticKey }) => (
                <WorkbookInspectorHomeCommand
                  key={semanticKey}
                  featureGroup={featureGroup}
                  semanticKey={semanticKey}
                  panelLabel={panel.label}
                  currentIncidentRole={currentIncidentRole}
                  disabledTokens={disabledTokens}
                  beforeReveal={
                    featureGroup.featureGroupKey ===
                      referencedBy?.featureGroupKey && recordReferences
                      ? () => recordReferences.expansion.set(true)
                      : undefined
                  }
                />
              ))}
              {hasCommands ? (
                <WorkbookInspectorContextualActions
                  capabilities={capabilities}
                  featureContent={model.featureContent}
                  config={config}
                  currentIncidentRole={currentIncidentRole}
                  disabledTokens={disabledTokens}
                  additionalDisabledReasons={disabledReasons}
                  onAction={dispatch}
                  workflow={workflow}
                />
              ) : null}
              <WorkbookInspectorPanelContent
                model={model}
                hasCommands={hasCommands}
              />
              {subject?.kind === "live" &&
              referencedBy?.panelId === panel.panelId ? (
                <WorkbookInspectorReferencedByRegion
                  config={config}
                  feature={referencedBy}
                  subjectId={subject.recordId}
                  currentIncidentRole={currentIncidentRole}
                  disabledTokens={disabledTokens}
                />
              ) : null}
            </>
          ),
        },
      ];
    },
  );
  return children(sections);
}
