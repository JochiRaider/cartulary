import type { GridInteractionMode } from "@cartulary/grid-adapter";
import { assessmentCreateControlTestId } from "@cartulary/ui-contracts";
import type {
  InspectorDisabledCondition,
  ViewContract,
} from "@cartulary/view-contracts";
import { useMemo, useState } from "react";
import type { SheetRef } from "../../../shared/sheetRef";
import type { WorkbookIncidentRole } from "../../../shared/workbookShellContracts";
import { workbookFormMessageStyle as bodyStyle } from "../../components/workbookFormStyles";
import { useWorkbookHistorySurfaceRefresh } from "../../history/WorkbookHistoryContext";
import { inspectorRecordHistoryActions } from "../../inspector/inspectorCapabilityResolver";
import { useInspectorCreateRelatedWorkflow } from "../../inspector/useInspectorCreateRelatedWorkflow";
import { useWorkbookInspectorCoordinator } from "../../inspector/useWorkbookInspectorCoordinator";
import { WorkbookInspectorSavedDetails } from "../../inspector/WorkbookInspectorSavedDetails";
import type { WorkbookInspectorFeedback } from "../../inspector/workbookInspectorErrorModel";
import { buildWorkbookInspectorSubject } from "../../inspector/workbookInspectorSubject";
import {
  genericCellLabel,
  genericInspectorRowLabel,
} from "../../models/genericWorkbookModel";
import { workbookInspectorStateIsOpen } from "../../models/workbookInspectorModel";
import type { WorkbookRecordSubject } from "../../ports/WorkbookRecordSubject";
import type { WorkbookQueryRow } from "../../query/WorkbookQueryRow";
import type { WorkbookMutationRuntime } from "../../runtime/WorkbookMutationRuntime";
import { AssessmentAuthoringContent } from "./AssessmentAuthoringContent";
import { AssessmentWorkbookInspector } from "./AssessmentWorkbookInspector";
import type { AssessmentCandidateReadPort } from "./assessmentCandidatePort";
import { useAssessmentCreationController } from "./useAssessmentCreationController";

export function useAssessmentWorkbookInspectorComposition({
  sheetRef,
  canCreate,
  contract,
  currentIncidentRole,
  candidateReader,
  concealed,
  incidentClosed,
  inspectorResetKey,
  interactionMode,
  mutationRuntime,
  onCaptureFocus,
  onClearSelectedAssessment,
  onClearSurfaceSelection,
  onRefreshAssessmentRows,
  onRestoreFocus,
  onSelectAssessment,

  roleCanCreate,
  selectedAssessment,
}: {
  readonly sheetRef: SheetRef;
  readonly canCreate: boolean;
  readonly contract: ViewContract;
  readonly currentIncidentRole: WorkbookIncidentRole | null;
  readonly candidateReader: AssessmentCandidateReadPort;
  /** The selected Assessment is held through an authority suspension. */
  readonly concealed: boolean;
  readonly incidentClosed: boolean;
  readonly inspectorResetKey: string;
  readonly interactionMode: GridInteractionMode;
  readonly mutationRuntime: WorkbookMutationRuntime;
  readonly onCaptureFocus: () => void;
  readonly onClearSelectedAssessment: () => void;
  readonly onClearSurfaceSelection: () => void;
  readonly onRefreshAssessmentRows: (options?: {
    readonly requireAcceptance?: boolean;
  }) => Promise<void>;
  readonly onRestoreFocus: () => void;
  readonly onSelectAssessment: (recordId: string) => void;

  readonly roleCanCreate: boolean;
  readonly selectedAssessment: WorkbookQueryRow | null;
}) {
  const inspectorConfig = contract.inspectorConfig;
  useWorkbookHistorySurfaceRefresh(inspectorConfig.viewSchemaId, () =>
    onRefreshAssessmentRows({ requireAcceptance: true }),
  );
  const [deletedHistorySubject, setDeletedHistorySubject] =
    useState<WorkbookRecordSubject | null>(null);
  const [relatedFeedback, setRelatedFeedback] =
    useState<WorkbookInspectorFeedback | null>(null);
  const creation = useAssessmentCreationController({
    owner: mutationRuntime.assessmentAuthoring,
    sheetRef,
    lifecycleResetKey: `${inspectorResetKey}:${selectedAssessment?.record_id ?? "none"}:${selectedAssessment?.row_version ?? 0}`,
  });
  const { draft, draftMode, feedback } = creation.snapshot;
  const subject: WorkbookRecordSubject | null =
    selectedAssessment === null
      ? deletedHistorySubject
      : buildWorkbookInspectorSubject({
          config: inspectorConfig,
          kind: "live",
          label: genericInspectorRowLabel(contract, selectedAssessment),
          recordId: selectedAssessment.record_id,
          rowVersion: selectedAssessment.row_version,
          stateLabel: `Follow-on subject: ${draft.subjectRecordId || "not selected"}`,
          surfaceLabel: contract.title,
        });

  const related = useInspectorCreateRelatedWorkflow({
    selectedSubject:
      selectedAssessment === null || subject?.kind !== "live"
        ? null
        : { cells: selectedAssessment.cells, subject },
  });
  const inspector = useWorkbookInspectorCoordinator({
    actionPorts: {
      resetOwnerState: ({ cause, scope }) => {
        creation.commands.reset();
        setRelatedFeedback(null);
        if (cause === "close" || scope === "surface") {
          setDeletedHistorySubject(null);
        }
        if (scope === "surface") onClearSurfaceSelection();
      },
      restoreFocus: onRestoreFocus,
    },
    config: inspectorConfig,
    lifecycleKey: inspectorResetKey,
    subject,
  });
  const isOpen = workbookInspectorStateIsOpen(inspector.snapshot);
  const recordHistoryActions = useMemo(
    () => inspectorRecordHistoryActions(inspectorConfig),
    [inspectorConfig],
  );
  const disabledTokens = useMemo(() => {
    const tokens = new Set<InspectorDisabledCondition>();
    if (selectedAssessment === null) tokens.add("no_row_selected");
    else tokens.add("record_not_deleted");
    tokens.add("rollback_target_unavailable");
    if (!roleCanCreate) tokens.add("authorization_lost");
    else if (incidentClosed) tokens.add("incident_closed");
    return tokens;
  }, [incidentClosed, roleCanCreate, selectedAssessment]);
  const close = () => {
    creation.commands.cancel();
    inspector.commands.close();
  };
  const node = isOpen ? (
    <AssessmentWorkbookInspector
      concealed={concealed}
      config={inspectorConfig}
      currentIncidentRole={currentIncidentRole}
      disabledTokens={disabledTokens}
      draftMode={draftMode}
      feedback={feedback}
      feedbackTestId={assessmentCreateControlTestId("message")}
      followOn={{
        canCreate,
        open: () => creation.commands.openFollowOn(selectedAssessment),
        opened: () => {
          if (!isOpen) onCaptureFocus();
          inspector.commands.open();
        },
        reject: creation.commands.rejectStart,
      }}
      history={{
        actions: recordHistoryActions,
        canMutate:
          interactionMode.kind === "editable" &&
          currentIncidentRole !== null &&
          currentIncidentRole !== "viewer",
        effects: {
          deleteAccepted: (accepted) => {
            related.commands.cancel();
            creation.commands.reset();
            onClearSelectedAssessment();
            setDeletedHistorySubject(
              buildWorkbookInspectorSubject({
                config: inspectorConfig,
                kind: "deleted",
                label: "Deleted assessment",
                recordId: accepted.recordId,
                rowVersion: accepted.rowVersion,
                stateLabel: "Deleted",
                surfaceLabel: contract.title,
              }),
            );
          },
          restoreAccepted: (accepted) => {
            setDeletedHistorySubject(null);
            onSelectAssessment(accepted.recordId);
          },
          rollbackAccepted: () => {},
          refresh: () => onRefreshAssessmentRows({ requireAcceptance: true }),
        },
      }}
      detailsContent={
        selectedAssessment ? (
          <WorkbookInspectorSavedDetails
            contract={contract}
            row={selectedAssessment}
          />
        ) : null
      }
      relationshipsContent={
        selectedAssessment === null ? null : (
          <p style={bodyStyle}>
            Supporting records:{" "}
            {genericCellLabel(
              selectedAssessment.cells["assessment.support_refs"]?.value,
            )}
          </p>
        )
      }
      related={{
        begin: related.commands.begin,
        state: related.snapshot.workflow,
      }}
      relatedFeedback={relatedFeedback}
      rowValue={(fieldKey) => selectedAssessment?.cells[fieldKey]?.value}
      subject={subject}
      onClose={close}
      workflowContent={
        <AssessmentAuthoringContent
          creation={creation}
          canCreate={canCreate}
          contract={contract}
          candidateReader={candidateReader}
          start="Start another assessment"
        />
      }
    />
  ) : undefined;

  return {
    close,
    node,
    open: inspector.commands.open,
    openStandalone: () => {
      creation.commands.openStandalone();
      inspector.commands.open();
    },
  };
}
