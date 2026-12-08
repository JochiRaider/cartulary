import type {
  InspectorDisabledCondition,
  InspectorFeatureGroup,
  InspectorPanelId,
  ViewContract,
} from "@cartulary/view-contracts";
import { type CSSProperties, type ReactNode, useContext } from "react";
import type { WorkbookIncidentRole } from "../../../shared/workbookShellContracts";
import { InspectorCreateRelatedWorkflow } from "../../inspector/InspectorCreateRelatedWorkflow";
import type { InspectorContextualCapability } from "../../inspector/inspectorCapabilityResolver";
import type { InspectorRelatedRecordWorkflowState } from "../../inspector/inspectorRelatedRecordModel";
import {
  WorkbookInspectorFeedbackView,
  WorkbookInspectorPublicError,
} from "../../inspector/presentation/WorkbookInspectorFeedback";
import {
  inspectorPanel,
  ownedInspectorRegion,
  savedInspectorRegion,
  type WorkbookInspectorRegion,
} from "../../inspector/presentation/WorkbookInspectorPanelContent";
import { WorkbookInspectorShell } from "../../inspector/presentation/WorkbookInspectorShell";
import type {
  WorkbookInspectorAttention,
  WorkbookInspectorDisabledReason,
} from "../../inspector/presentation/workbookInspectorPresentationModel";
import { WorkbookInspectorDeclaredPanelList } from "../../inspector/WorkbookInspectorDeclaredPanelList";
import { WorkbookInspectorRecordHistory } from "../../inspector/WorkbookInspectorRecordHistory";
import type {
  WorkbookInspectorErrorPresentation,
  WorkbookInspectorFeedback,
} from "../../inspector/workbookInspectorErrorModel";
import type { WorkbookRecordHistoryOwnerEffects } from "../../inspector/workbookRecordHistoryOwnerEffects";
import type { WorkbookRecordSubject } from "../../ports/WorkbookRecordSubject";
import { EvidenceAttachmentContext } from "../evidence/EvidenceAttachmentContext";
import { useEvidenceInspectorAttention } from "../evidence/useEvidenceInspectorAttention";
import { IndicatorInspectorWorkflow } from "../indicators/IndicatorInspectorWorkflow";
import { IndicatorLifecycleWorkflow } from "../indicators/IndicatorLifecycleWorkflow";
import {
  type IndicatorInspectorHandler,
  resolveIndicatorInspectorHandler,
} from "../indicators/indicatorInspectorHandlers";
import type { ObservationSourcePort } from "../indicators/observationOperation";

export function GenericWorkbookInspector({
  concealed,
  config,
  currentIncidentRole,
  detailsContent,
  attention = [],
  disabledTokens,
  evidenceContent,
  history,
  indicator,
  mutationError,
  onClose,
  related,
  relatedFeedback,
  relationshipsContent,
  subject,
  rowValue,
  surfaceTitle,
  workflowContent,
  changeStateContent,
  decisionSupersession,
  creationAttachment,
}: {
  /** The subject is held through an authority suspension. */
  readonly concealed: boolean;
  readonly config: ViewContract["inspectorConfig"];
  readonly currentIncidentRole: WorkbookIncidentRole | null;
  readonly detailsContent: ReactNode;
  readonly attention?: readonly WorkbookInspectorAttention[];
  readonly disabledTokens: ReadonlySet<InspectorDisabledCondition>;
  readonly evidenceContent: readonly [
    WorkbookInspectorRegion,
    ...WorkbookInspectorRegion[],
  ];
  readonly history: {
    readonly actions: ReadonlySet<"delete" | "restore" | "rollback">;
    readonly canMutate: boolean;
    readonly effects: WorkbookRecordHistoryOwnerEffects;
  };
  readonly indicator: {
    readonly handler: IndicatorInspectorHandler | null;
    readonly onMutationCommitted: () => Promise<void> | void;
    readonly recordId: string;
    readonly rowVersion: number;
    readonly select: (handler: IndicatorInspectorHandler | null) => void;
    /** The selected record's committed text, for observations taken from it. */
    readonly source: ObservationSourcePort;
  } | null;
  readonly mutationError: WorkbookInspectorErrorPresentation | null;
  readonly onClose: () => void;
  readonly related: {
    readonly begin: (featureGroup: InspectorFeatureGroup) => boolean;
    readonly state: InspectorRelatedRecordWorkflowState | null;
  };
  readonly relatedFeedback: WorkbookInspectorFeedback | null;
  readonly relationshipsContent: readonly [
    WorkbookInspectorRegion,
    ...WorkbookInspectorRegion[],
  ];
  readonly subject: WorkbookRecordSubject | null;
  /** The committed value of one field of the selected row. */
  readonly rowValue: (fieldKey: string) => unknown;
  readonly surfaceTitle: string;
  readonly workflowContent: ReactNode;
  /** The surface's Workflow state editor, shown in the Change state group. */
  readonly changeStateContent?: ReactNode;
  readonly creationAttachment?: string | undefined;
  readonly decisionSupersession?:
    | {
        readonly start: () => void;
        readonly content: ReactNode;
        readonly disabledReason: WorkbookInspectorDisabledReason | null;
      }
    | undefined;
}) {
  const evidenceAttention = useEvidenceInspectorAttention(
    useContext(EvidenceAttachmentContext),
    config.viewSchemaId,
    currentIncidentRole && subject?.kind === "live" ? subject.recordId : null,
  );
  if (currentIncidentRole === null) return null;
  function dispatchContextualAction(
    capability: InspectorContextualCapability,
  ): void {
    switch (capability.kind) {
      case "decision_supersede":
        decisionSupersession?.start();
        return;
      case "indicator":
        indicator?.select(
          resolveIndicatorInspectorHandler(
            config.viewSchemaId,
            capability.featureGroup,
          ),
        );
        return;
      case "note_create":
      case "create_related":
        indicator?.select(null);
        related.begin(capability.featureGroup);
    }
  }

  const indicatorHandlerAdmitted =
    indicator?.handler !== null &&
    subject?.viewSchemaId === config.viewSchemaId &&
    config.featureGroups.some((feature) => {
      const canonical = resolveIndicatorInspectorHandler(
        config.viewSchemaId,
        feature,
      );
      return (
        canonical !== null &&
        canonical.action === indicator?.handler?.action &&
        canonical.panelId === indicator?.handler?.panelId
      );
    });
  const panelContent = (
    panelId: InspectorPanelId,
    ...regions: [WorkbookInspectorRegion, ...WorkbookInspectorRegion[]]
  ) => ({
    ...inspectorPanel(...regions),
    attention:
      panelId === "details"
        ? attention
        : panelId === "evidence"
          ? evidenceAttention
          : [],
    featureContent: Object.fromEntries(
      config.featureGroups.flatMap((feature) => {
        if (feature.panelId !== panelId || subject?.kind !== "live") return [];
        const relatedActive =
          related.state?.featureGroup.featureGroupKey ===
            feature.featureGroupKey &&
          related.state.subject.recordId === subject.recordId &&
          related.state.subject.viewSchemaId === subject.viewSchemaId;
        const relatedNotice =
          relatedFeedback?.destination?.kind === "feature" &&
          relatedFeedback.destination.featureGroupKey ===
            feature.featureGroupKey &&
          (!relatedFeedback.sourceRecordId ||
            relatedFeedback.sourceRecordId === subject.recordId)
            ? relatedFeedback
            : null;
        const decision =
          feature.featureGroupKey === "decision.supersede"
            ? decisionSupersession?.content
            : null;
        const indicatorActive =
          indicatorHandlerAdmitted &&
          indicator?.handler?.panelId === panelId &&
          feature.routeBinding.actionKey === indicator.handler.action;
        if (!relatedActive && !relatedNotice && !decision && !indicatorActive)
          return [];
        return [
          [
            feature.featureGroupKey,
            <>
              {decision}
              {indicatorActive && indicator?.handler ? (
                indicator.handler.action === "indicator.lifecycle.read" ||
                indicator.handler.action === "indicator.lifecycle.manage" ? (
                  <IndicatorLifecycleWorkflow
                    action={indicator.handler.action}
                    subject={subject}
                  />
                ) : (
                  <IndicatorInspectorWorkflow
                    action={indicator.handler.action}
                    indicatorRecordId={indicator.recordId}
                    sourceRecordId={indicator.recordId}
                    source={indicator.source}
                    onMutationCommitted={indicator.onMutationCommitted}
                  />
                )
              ) : null}
              {relatedActive && related.state ? (
                <InspectorCreateRelatedWorkflow state={related.state} />
              ) : null}
              <WorkbookInspectorFeedbackView
                feedback={relatedNotice}
                neutralStyle={feedbackStyle}
              />
            </>,
          ],
        ];
      }),
    ),
    feedback:
      panelId === "workflow" &&
      relatedFeedback?.destination?.kind !== "feature" ? (
        <WorkbookInspectorFeedbackView
          feedback={relatedFeedback}
          neutralStyle={feedbackStyle}
        />
      ) : null,
  });

  return (
    <WorkbookInspectorDeclaredPanelList
      creationAttachment={
        creationAttachment
          ? { id: creationAttachment, viewSchemaId: config.viewSchemaId }
          : undefined
      }
      config={config}
      currentIncidentRole={currentIncidentRole}
      disabledTokens={disabledTokens}
      additionalDisabledReasons={
        decisionSupersession?.disabledReason
          ? new Map([
              ["decision.supersede", decisionSupersession.disabledReason],
            ])
          : undefined
      }
      subject={subject}
      rowValue={rowValue}
      modelsByPanel={{
        details:
          subject === null
            ? undefined
            : panelContent(
                "details",
                savedInspectorRegion("saved-fields", {
                  kind: "populated",
                  content: (
                    <>
                      {detailsContent}
                      {mutationError ? (
                        <WorkbookInspectorPublicError error={mutationError} />
                      ) : null}
                    </>
                  ),
                }),
              ),
        evidence:
          subject === null
            ? undefined
            : panelContent("evidence", ...evidenceContent),
        history:
          subject === null
            ? undefined
            : panelContent(
                "history",
                ownedInspectorRegion("record-history", (present) => (
                  <WorkbookInspectorRecordHistory
                    present={present}
                    actions={history.actions}
                    canMutate={history.canMutate}
                    ownerEffects={history.effects}
                    subject={subject}
                  />
                )),
              ),
        relationships:
          subject === null
            ? undefined
            : panelContent("relationships", ...relationshipsContent),
        workflow:
          subject || creationAttachment
            ? {
                ...panelContent(
                  "workflow",
                  savedInspectorRegion("creation-and-source-workflows", {
                    kind: "populated",
                    content: workflowContent,
                  }),
                ),
                ...(changeStateContent
                  ? { changeState: changeStateContent }
                  : {}),
              }
            : undefined,
      }}
      onContextualAction={dispatchContextualAction}
    >
      {(sections) => (
        <WorkbookInspectorShell
          accessibleLabel={`${surfaceTitle} inspector`}
          config={config}
          {...(subject
            ? { mode: "saved", subject, sections, concealed }
            : creationAttachment
              ? {
                  mode: "creation",
                  context: {
                    id: creationAttachment,
                    viewSchemaId: config.viewSchemaId,
                    heading: `Create ${surfaceTitle}`,
                  },
                  sections,
                }
              : { mode: "empty", heading: `${surfaceTitle} inspector` })}
          onClose={onClose}
        ></WorkbookInspectorShell>
      )}
    </WorkbookInspectorDeclaredPanelList>
  );
}

const feedbackStyle = {
  color: "var(--ct-colors-ink-muted)",
  margin: 0,
} satisfies CSSProperties;
