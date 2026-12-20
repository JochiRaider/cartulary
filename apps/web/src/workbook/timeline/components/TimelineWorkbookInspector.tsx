import {
  timelineInspectorMessageTestId,
  timelineInspectorTestId,
} from "@cartulary/ui-contracts";
import type {
  InspectorConfig,
  InspectorDisabledCondition,
  InspectorFeatureGroup,
  InspectorPanelId,
} from "@cartulary/view-contracts";
import { type ReactNode, type RefCallback, useContext } from "react";
import type { WorkbookIncidentRole } from "../../../shared/workbookShellContracts";
import { AnchoredEvidenceContext } from "../../features/evidence/AnchoredEvidenceContext";
import { AnchoredEvidenceInspectorWork } from "../../features/evidence/AnchoredEvidenceInspectorWork";
import { TimelineFileContext } from "../../features/evidence/EvidenceAttachmentContext";
import { useEvidenceInspectorAttention } from "../../features/evidence/useEvidenceInspectorAttention";
import {
  type InspectorContextualCapability,
  inspectorContextualCapabilities,
  relatedCreationFlow,
} from "../../inspector/inspectorCapabilityResolver";
import { WorkbookInspectorFeedbackView } from "../../inspector/presentation/WorkbookInspectorFeedback";
import {
  inspectorCommands,
  inspectorPanel,
  savedInspectorRegion,
  type WorkbookInspectorRegion,
} from "../../inspector/presentation/WorkbookInspectorPanelContent";
import { WorkbookInspectorShell } from "../../inspector/presentation/WorkbookInspectorShell";
import type { WorkbookInspectorDisabledReason } from "../../inspector/presentation/workbookInspectorPresentationModel";
import { WorkbookInspectorDeclaredPanelList } from "../../inspector/WorkbookInspectorDeclaredPanelList";
import type { WorkbookInspectorFeedback } from "../../inspector/workbookInspectorErrorModel";
import { useWorkbookInspectorOrdinaryAttention } from "../../inspector/workbookInspectorOrdinaryAttention";
import { buildWorkbookInspectorSubject } from "../../inspector/workbookInspectorSubject";
import type { TimelineInspectorElementRegistry } from "../focus/timelineInspectorElementRegistry";
import {
  type CollectionFieldKey,
  timelineCollectionBindings,
} from "../models/timelineFieldRegistry";
import type { WorkbookRow } from "../models/timelineRowModel";
import type { InspectorMention } from "../models/workbookMentionChips";
import type { TimelineInspectorDetailsOwner } from "./TimelineInspectorDetails";
import type { TimelineMentionActions } from "./TimelineMentionActionControls";
import { TimelineMentionsPanel } from "./TimelineMentionsPanel";
import { bodyStyle } from "./TimelineWorkbookStyles";

const managedCollectionFields = [
  ...timelineCollectionBindings.map((binding) => binding.fieldKey),
  "timeline.attached_evidence_ids",
] as const;

export function TimelineWorkbookInspector({
  additionalDisabledReasons,
  collectionReadOnlyReason,
  concealed,
  currentHistoryDeleted,
  currentIncidentRole,
  incidentClosed,
  entityIndex,
  mentionActions,
  getRelationshipLabel,
  inspectorConfig,
  inspectorMessage,
  inspectorMentions,
  elementRegistry,
  onSelectMention,
  onClose,
  onFeatureAction,
  renderEvidenceAttachSection,
  renderInspectorFieldEditors,
  detailsOwner,
  renderFeatureSupplement,
  renderRelationshipEditor,
  renderFeatureWorkflow,
  renderRowHistorySection,
  rowHistoryRecordId,
  rowHistoryRowVersion,
  selectedMention,
  selectedRow,
}: {
  readonly additionalDisabledReasons?:
    | ReadonlyMap<string, WorkbookInspectorDisabledReason>
    | undefined;
  readonly collectionReadOnlyReason: string | null;
  /** The selected row is held through an authority suspension. */
  readonly concealed: boolean;
  readonly currentHistoryDeleted: boolean;
  readonly currentIncidentRole: WorkbookIncidentRole | null;
  readonly incidentClosed: boolean;
  readonly mentionActions: TimelineMentionActions;
  readonly entityIndex: Record<string, { label: string }>;
  readonly getRelationshipLabel: (
    fieldKey: InspectorMention["fieldKey"],
  ) => string;
  readonly inspectorConfig: InspectorConfig;
  readonly inspectorMessage: WorkbookInspectorFeedback | null;
  readonly inspectorMentions: readonly InspectorMention[];
  readonly elementRegistry: TimelineInspectorElementRegistry;
  readonly onSelectMention: (rowRecordId: string, itemRef: string) => void;
  readonly onClose: () => void;
  readonly onFeatureAction: (capability: InspectorContextualCapability) => void;
  readonly renderEvidenceAttachSection: (
    row: WorkbookRow,
    elementRef?: RefCallback<HTMLElement>,
  ) => ReactNode;
  readonly renderInspectorFieldEditors: (
    row: WorkbookRow,
    collectionDestinations: Readonly<Record<string, (() => void) | undefined>>,
  ) => ReactNode;
  readonly detailsOwner: Pick<
    TimelineInspectorDetailsOwner,
    "drafts" | "patches"
  >;
  readonly renderFeatureSupplement: (
    feature: InspectorFeatureGroup,
  ) => ReactNode;
  readonly renderRelationshipEditor: (
    row: WorkbookRow,
    fieldKey: CollectionFieldKey,
  ) => ReactNode;
  readonly renderFeatureWorkflow: (featureGroupKey: string) => ReactNode;
  readonly renderRowHistorySection: (
    elementRef?: RefCallback<HTMLElement>,
  ) => WorkbookInspectorRegion;
  readonly rowHistoryRecordId: string | null;
  readonly rowHistoryRowVersion: number | null;
  readonly selectedMention: InspectorMention | null;
  readonly selectedRow: WorkbookRow | null;
}) {
  const inspectorAttention = useWorkbookInspectorOrdinaryAttention(
    detailsOwner.drafts,
    detailsOwner.patches,
    inspectorConfig.viewSchemaId,
    currentIncidentRole ? (selectedRow?.rawRow ?? null) : null,
  );
  const evidenceAttention = useEvidenceInspectorAttention(
    useContext(TimelineFileContext),
    inspectorConfig.viewSchemaId,
    currentIncidentRole ? (selectedRow?.recordId ?? null) : null,
  );
  const relatedEvidenceOwner = useContext(AnchoredEvidenceContext)?.owner;
  const relatedEvidenceAttention = useEvidenceInspectorAttention(
    relatedEvidenceOwner
      ? {
          subscribe: relatedEvidenceOwner.subscribe,
          getSnapshot: relatedEvidenceOwner.getAttentionSnapshot,
        }
      : null,
    inspectorConfig.viewSchemaId,
    currentIncidentRole ? (selectedRow?.recordId ?? null) : null,
  );
  if (currentIncidentRole === null) return null;
  const disabledTokens = new Set<InspectorDisabledCondition>();
  if (!selectedRow?.recordId && !currentHistoryDeleted) {
    disabledTokens.add("no_row_selected");
  }
  if (currentHistoryDeleted) {
    disabledTokens.add("record_deleted");
  } else if (selectedRow?.recordId) {
    disabledTokens.add("record_not_deleted");
  }
  disabledTokens.add("rollback_target_unavailable");
  if (incidentClosed) disabledTokens.add("incident_closed");

  const subject = selectedRow?.recordId
    ? buildWorkbookInspectorSubject({
        config: inspectorConfig,
        kind: "live",
        label:
          selectedRow.values.activitySynopsisText.trim() ||
          "Selected timeline row",
        recordId: selectedRow.recordId,
        rowVersion: selectedRow.rowVersion,
        surfaceLabel: "Timeline",
      })
    : currentHistoryDeleted
      ? buildWorkbookInspectorSubject({
          config: inspectorConfig,
          kind: "deleted",
          label: "Deleted timeline row",
          recordId: rowHistoryRecordId,
          rowVersion: rowHistoryRowVersion,
          stateLabel: "Deleted",
          surfaceLabel: "Timeline",
        })
      : null;

  const visibleFeedback =
    inspectorMessage?.sourceRecordId &&
    inspectorMessage.sourceRecordId !== subject?.recordId
      ? null
      : inspectorMessage;
  const localFeedback = (panelId: InspectorPanelId) =>
    visibleFeedback?.destination &&
    visibleFeedback.destination.kind !== "feature" &&
    "panel" in visibleFeedback.destination &&
    visibleFeedback.destination.panel === panelId &&
    visibleFeedback.destination.kind !== "relationship_item" ? (
      <WorkbookInspectorFeedbackView
        feedback={visibleFeedback}
        neutralStyle={bodyStyle}
        testId={timelineInspectorMessageTestId()}
      />
    ) : null;
  const withSupplement = (
    panelId: InspectorPanelId,
    region: WorkbookInspectorRegion | null,
  ) => ({
    ...(region
      ? inspectorPanel(region)
      : inspectorCommands(
          "No workflow commands are available for this record.",
        )),
    attention: panelId === "workflow" ? relatedEvidenceAttention : [],
    featureContent: Object.fromEntries(
      inspectorContextualCapabilities({
        config: inspectorConfig,
        panelId,
      }).flatMap((capability) => {
        if (subject?.kind !== "live") return [];
        const feature = capability.featureGroup;
        const supplement = renderFeatureSupplement(feature);
        const workflow = renderFeatureWorkflow(feature.featureGroupKey);
        const notice =
          visibleFeedback?.destination?.kind === "feature" &&
          visibleFeedback.destination.featureGroupKey ===
            feature.featureGroupKey
            ? visibleFeedback
            : null;
        const evidenceState = relatedEvidenceOwner?.getSnapshot();
        const hasEvidenceWork =
          evidenceState?.draft?.origin.subject.recordId === subject.recordId ||
          evidenceState?.entries.some(
            (entry) =>
              entry.attempt.review.draft.origin.subject.recordId ===
              subject.recordId,
          );
        const evidenceWork =
          relatedCreationFlow(feature) === "anchored_evidence" &&
          relatedEvidenceOwner &&
          hasEvidenceWork ? (
            <AnchoredEvidenceInspectorWork
              key={subject.recordId}
              owner={relatedEvidenceOwner}
              recordId={subject.recordId}
            />
          ) : null;
        if (
          supplement == null &&
          workflow == null &&
          notice === null &&
          evidenceWork === null
        )
          return [];
        return [
          [
            feature.featureGroupKey,
            <>
              {supplement}
              {workflow}
              {evidenceWork}
              <WorkbookInspectorFeedbackView feedback={notice} />
            </>,
          ],
        ];
      }),
    ),
    feedback: localFeedback(panelId),
  });
  const liveRow = subject?.kind === "live" ? selectedRow : null;
  const relationships =
    liveRow === null ? null : (
      <TimelineMentionsPanel
        readOnlyReason={collectionReadOnlyReason}
        feedback={
          visibleFeedback?.destination?.kind === "relationship_item"
            ? visibleFeedback
            : null
        }
        sourceRecordId={liveRow.recordId}
        entityIndex={entityIndex}
        actions={mentionActions}
        getRelationshipLabel={getRelationshipLabel}
        inspectorMentions={inspectorMentions}
        relationshipEditors={{
          "timeline.host_refs": renderRelationshipEditor(
            liveRow,
            "timeline.host_refs",
          ),
          "timeline.identity_refs": renderRelationshipEditor(
            liveRow,
            "timeline.identity_refs",
          ),
          "timeline.tags": renderRelationshipEditor(liveRow, "timeline.tags"),
        }}
        registerMention={elementRegistry.registerMention}
        registerCollectionItem={elementRegistry.registerCollectionItem}
        onFocusMention={(recordId, itemRef) =>
          subject?.kind === "live" &&
          elementRegistry.focusMention(subject, recordId, itemRef, "nearest")
        }
        onSelectMention={onSelectMention}
        selectedMention={selectedMention}
      />
    );

  return (
    <WorkbookInspectorDeclaredPanelList
      config={inspectorConfig}
      currentIncidentRole={currentIncidentRole}
      disabledTokens={disabledTokens}
      additionalDisabledReasons={additionalDisabledReasons}
      panelRef={(panelId, element) => {
        if (panelId !== "evidence" && panelId !== "history") {
          elementRegistry.registerPanel(panelId, element);
        }
      }}
      subject={subject}
      rowValue={(fieldKey) => liveRow?.rawRow?.cells[fieldKey]?.value}
      modelsByPanel={{
        details:
          liveRow === null
            ? undefined
            : {
                ...withSupplement(
                  "details",
                  savedInspectorRegion("saved-fields", {
                    kind: "populated",
                    content: renderInspectorFieldEditors(
                      liveRow,
                      Object.fromEntries(
                        managedCollectionFields.map((fieldKey) => [
                          fieldKey,
                          () => {
                            if (subject)
                              elementRegistry.focusManagedCollection(
                                subject,
                                fieldKey,
                              );
                          },
                        ]),
                      ),
                    ),
                  }),
                ),
                attention: inspectorAttention.filter(
                  (entry) => entry.panel !== "relationships",
                ),
              },
        evidence:
          liveRow === null
            ? undefined
            : {
                ...withSupplement(
                  "evidence",
                  savedInspectorRegion("evidence-metadata", {
                    kind: "populated",
                    content: renderEvidenceAttachSection(liveRow, (element) =>
                      elementRegistry.registerPanel("evidence", element),
                    ),
                  }),
                ),
                attention: evidenceAttention,
              },
        history:
          subject === null
            ? undefined
            : withSupplement(
                "history",
                renderRowHistorySection((element) =>
                  elementRegistry.registerPanel("history", element),
                ),
              ),
        relationships:
          liveRow === null
            ? undefined
            : {
                ...withSupplement(
                  "relationships",
                  savedInspectorRegion("mentions", {
                    kind: "populated",
                    content: relationships,
                  }),
                ),
                attention: inspectorAttention.filter(
                  (entry) => entry.panel === "relationships",
                ),
              },
        workflow:
          liveRow === null
            ? undefined
            : {
                ...withSupplement("workflow", null),
              },
      }}
      onContextualAction={onFeatureAction}
    >
      {(sections) => (
        <WorkbookInspectorShell
          accessibleLabel="Timeline inspector"
          config={inspectorConfig}
          elementRef={elementRegistry.registerRoot}
          explicitNavigationRef={elementRegistry.registerDestinationNavigator}
          onDeliberateNavigation={elementRegistry.cancelPendingFocus}
          testId={timelineInspectorTestId()}
          onClose={onClose}
          {...(subject
            ? {
                mode: "saved",
                subject,
                sections,
                concealed,
                feedback: (
                  <WorkbookInspectorFeedbackView
                    feedback={
                      visibleFeedback?.destination &&
                      visibleFeedback.destination.kind !== "inspector"
                        ? null
                        : visibleFeedback
                    }
                    neutralStyle={bodyStyle}
                    testId={timelineInspectorMessageTestId()}
                  />
                ),
              }
            : {
                mode: "empty",
                heading: "Timeline inspector",
                inspectionHint:
                  "To inspect without editing, right-click a saved data cell or press Shift+F10 with the cell focused. Choose Inspect.",
              })}
        />
      )}
    </WorkbookInspectorDeclaredPanelList>
  );
}
