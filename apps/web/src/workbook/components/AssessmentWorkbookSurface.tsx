import {
  type GridColumn,
  type GridDataRow,
  type GridGroupingDescriptor,
  type GridHandle,
  GridViewport,
  SemanticDataGrid,
} from "@cartulary/grid-adapter";
import {
  gridGroupRowTestId,
  gridShellTestId,
  gridSortHeaderTestId,
} from "@cartulary/ui-contracts";
import {
  requireViewContract,
  resolveHeaderSortFieldKey,
} from "@cartulary/view-contracts";
import { useEffect, useMemo, useRef, useState } from "react";
import type { SheetRef } from "../../shared/sheetRef";
import type { WorkbookIncidentRole } from "../../shared/workbookShellContracts";
import { createAssessmentCandidateReader } from "../adapters/createAssessmentCandidateReader";
import { useWorkbookCollaborationCoordinator } from "../collaboration/useWorkbookCollaborationCoordinator";
import type { WorkbookCollaborationCoordinator } from "../collaboration/WorkbookCollaborationCoordinator";
import { presenceForRow } from "../collaboration/workbookPresencePresentation";
import {
  useWorkbookGridContinuity,
  WorkbookContinuityCell,
} from "../continuity/useWorkbookGridContinuity";
import type {
  WorkbookContinuityPort,
  WorkbookContinuityToken,
} from "../continuity/workbookContinuityPort";
import { useAssessmentWorkbookInspectorComposition } from "../features/assessments/useAssessmentWorkbookInspectorComposition";
import { useWorkbookSemanticGridFocus } from "../hooks/useWorkbookSemanticGridFocus";
import { useRetainedInspectorRow } from "../inspector/useRetainedInspectorRow";
import { useWorkbookColumnSizingBinding } from "../layout/useWorkbookColumnSizingBinding";
import type { WorkbookSurfaceLayoutOwner } from "../layout/useWorkbookLayoutFacade";
import { workbookSurfaceGridShellStyle } from "../layout/WorkbookSurfaceLayout";
import {
  applyWorkbookLayoutToColumns,
  workbookFrozenDataColumnPrefix,
} from "../layout/workbookColumnLayout";
import { assessmentColumnWidth } from "../models/assessmentWorkbookModel";
import {
  genericCellLabel,
  genericCellLabelForCell,
  workbookCreationAvailable,
} from "../models/genericWorkbookModel";
import { workbookGridRows } from "../models/workbookContractRows";
import type { WorkbookGridEntryFocusOwner } from "../models/workbookGridEntryFocus";
import {
  type WorkbookQueryLoadState,
  workbookGridDataState,
} from "../models/workbookGridState";
import type { WorkbookQueryState } from "../models/workbookQuery";
import { workbookGroupValue } from "../models/workbookQuery";
import { assessmentsViewSchemaId } from "../models/workbookSurfaceRegistry";
import { useGroupComparison } from "../query/useGroupComparison";
import { useWorkbookQueryRestart } from "../query/WorkbookQueryBrowsingContext";
import type { WorkbookQueryRow } from "../query/WorkbookQueryRow";
import { WorkbookQuerySurfaceLayout } from "../query/WorkbookQuerySurfaceLayout";

import type { WorkbookMutationRuntime } from "../runtime/WorkbookMutationRuntime";
import {
  WorkbookCellPresenceMarker,
  WorkbookPresenceCellLayout,
  WorkbookRowGutterContent,
  workbookPresenceRowGutter,
} from "./WorkbookPresenceMarkers";
import {
  type WorkbookConflictActivation,
  WorkbookObservedStatusStrip,
} from "./WorkbookStatusStrip";
import {
  WorkbookViewBar,
  type WorkbookViewBarWorkingSetBinding,
} from "./WorkbookViewBar";

const assessmentsContract = requireViewContract(assessmentsViewSchemaId);

export type AssessmentWorkbookSurfaceProps = {
  readonly sheetRef: SheetRef;
  assessmentRows: WorkbookQueryRow[];
  continuityResetKey: string;
  currentIncidentRole: WorkbookIncidentRole | null;
  currentUserId: string | null;
  inspectorResetKey: string;
  gridEntryFocus: WorkbookGridEntryFocusOwner;
  viewBarWorkingSet: WorkbookViewBarWorkingSetBinding;
  apiBase: string | undefined;
  incidentId: string;
  layout: WorkbookSurfaceLayoutOwner;
  loadState: WorkbookQueryLoadState;
  mutationRuntime: WorkbookMutationRuntime;
  onActivateConflict?: WorkbookConflictActivation | undefined;
  collaborationProjection: WorkbookCollaborationCoordinator;
  onClearFilters: () => void;
  onRefreshAssessmentRows: (options?: {
    readonly requireAcceptance?: boolean;
  }) => Promise<void>;
  onSortChange: (sort: WorkbookQueryState["sort"]) => void;
  queryState: WorkbookQueryState;
};

export function AssessmentWorkbookSurface({
  sheetRef,
  assessmentRows,
  continuityResetKey,
  currentIncidentRole,
  currentUserId,
  inspectorResetKey,
  gridEntryFocus,
  viewBarWorkingSet,
  apiBase,
  incidentId,
  layout,
  loadState,
  mutationRuntime,
  onActivateConflict,
  collaborationProjection,
  onClearFilters,
  onRefreshAssessmentRows,
  onSortChange,
  queryState,
}: AssessmentWorkbookSurfaceProps) {
  const {
    commands: { onColumnReorder, onColumnSizingIntent },
    snapshot: {
      chromeMode,
      density,
      incidentClosed,
      interactionMode,
      showStatusPresence,
      state: layoutState,
    },
  } = layout;
  const [selectedAssessmentRecordId, setSelectedAssessmentRecordId] = useState<
    string | null
  >(null);
  const inspectorContinuityTokenRef = useRef<WorkbookContinuityToken | null>(
    null,
  );
  const continuityPortRef = useRef<WorkbookContinuityPort | null>(null);
  const collaboration = useWorkbookCollaborationCoordinator(
    collaborationProjection,
  );
  const roleCanCreate =
    currentIncidentRole === "editor" ||
    currentIncidentRole === "reviewer" ||
    currentIncidentRole === "admin";
  const canCreate =
    interactionMode.kind === "editable" &&
    roleCanCreate &&
    mutationRuntime.assessmentAuthoring.canSubmit() &&
    workbookCreationAvailable(assessmentsContract);
  const { row: observedSelection, concealed: selectionConcealed } =
    useRetainedInspectorRow({
      recordId: selectedAssessmentRecordId,
      rows: [
        assessmentRows.find(
          (row) => row.record_id === selectedAssessmentRecordId,
        ),
        selectedAssessmentRecordId
          ? mutationRuntime.assessmentAuthoring.latestRow(
              selectedAssessmentRecordId,
            )
          : null,
      ],
      sourceRow: (row) => row,
      scope:
        mutationRuntime.recordReadScope?.actorId === currentUserId
          ? mutationRuntime.recordReadScope
          : null,
      readable: !!currentIncidentRole && loadState.kind !== "permission_denied",
      suspended: mutationRuntime.isAuthoritySuspended(),
    });
  const selectedAssessment =
    observedSelection &&
    !mutationRuntime.assessmentAuthoring.wasRemoved(
      observedSelection.record_id,
      observedSelection.row_version,
    )
      ? (mutationRuntime.assessmentAuthoring.latestVersion(
          observedSelection.record_id,
        ) ?? 0) <= observedSelection.row_version
        ? observedSelection
        : null
      : null;
  const defaultColumns = useMemo<readonly GridColumn<WorkbookQueryRow>[]>(
    () =>
      assessmentsContract.fields.map((field) => ({
        fieldKey: field.fieldKey,
        headerTestId: gridSortHeaderTestId(
          assessmentsViewSchemaId,
          field.fieldKey,
        ),
        label: field.label,
        width: assessmentColumnWidth(field.fieldKey),
        renderCell: () => null,
        sortableFieldKey: resolveHeaderSortFieldKey(
          assessmentsContract,
          field.fieldKey,
        ),
      })),
    [],
  );
  const anchorColumns = useMemo(
    () =>
      applyWorkbookLayoutToColumns(
        assessmentsContract,
        defaultColumns,
        layoutState,
      ),
    [defaultColumns, layoutState],
  );
  const gridRows = useMemo<readonly GridDataRow<WorkbookQueryRow>[]>(
    () =>
      workbookGridRows({
        renderGutter: (recordId, ordinal) => (
          <WorkbookRowGutterContent
            recordId={recordId}
            ordinal={ordinal}
            presences={presenceForRow(collaboration.presence, recordId)}
          />
        ),
        getRecordId: (row) => row.record_id,
        getRowVersion: (row) => row.row_version,
        rows: assessmentRows,
        surface: assessmentsViewSchemaId,
      }),
    [assessmentRows, collaboration.presence],
  );
  const compareValues = useGroupComparison(
    assessmentsContract,
    queryState.groupBy,
  );
  const grouping =
    useMemo<GridGroupingDescriptor<WorkbookQueryRow> | null>(() => {
      const fieldKey = queryState.groupBy;
      if (fieldKey === null) {
        return null;
      }
      return {
        fieldKey,
        compareValues,
        formatLabel: (value) => genericCellLabel(value),
        getTestId: (groupFieldKey, _value, label) =>
          label === null
            ? undefined
            : gridGroupRowTestId(assessmentsViewSchemaId, groupFieldKey, label),
        getValue: (row) => workbookGroupValue(row, fieldKey),
        label: assessmentsContract.fieldMap[fieldKey]?.label ?? fieldKey,
      };
    }, [compareValues, queryState.groupBy]);
  const gridHandleRef = useRef<GridHandle | null>(null);
  useWorkbookColumnSizingBinding({
    columns: defaultColumns,
    commands: layout.commands,
    gridHandleRef,
  });
  const assessmentFocus = useWorkbookGridContinuity({
    columns: anchorColumns,
    continuityResetKey,
    gridHandleRef,
    viewSchemaId: assessmentsViewSchemaId,
  });
  continuityPortRef.current = assessmentFocus.port;
  const candidateReader = useMemo(
    () =>
      createAssessmentCandidateReader({
        apiBase,
        incidentId,
        authority: mutationRuntime.ownerAuthority,
      }),
    [apiBase, incidentId, mutationRuntime],
  );
  const restoreInspectorFocus = () => {
    const token = inspectorContinuityTokenRef.current;
    inspectorContinuityTokenRef.current = null;
    return token === null
      ? false
      : (continuityPortRef.current?.restore(token) ?? false);
  };
  const assessmentInspector = useAssessmentWorkbookInspectorComposition({
    sheetRef,
    canCreate,
    contract: assessmentsContract,
    currentIncidentRole,
    candidateReader,
    concealed: selectionConcealed,
    incidentClosed,
    inspectorResetKey,
    interactionMode,
    mutationRuntime,
    onCaptureFocus: () => {
      inspectorContinuityTokenRef.current = assessmentFocus.port.capture();
    },
    onClearSelectedAssessment: () => {
      setSelectedAssessmentRecordId(null);
    },
    onClearSurfaceSelection: () => {
      continuityPortRef.current?.clear();
      setSelectedAssessmentRecordId(null);
    },
    onRefreshAssessmentRows,
    onRestoreFocus: restoreInspectorFocus,
    onSelectAssessment: selectAssessment,
    roleCanCreate,
    selectedAssessment,
  });
  const restartQuery = useWorkbookQueryRestart(assessmentsViewSchemaId);
  const dataState = workbookGridDataState({
    emptyAction: canCreate
      ? {
          label: "Add assessment",
          onInvoke: openStandaloneDraft,
        }
      : undefined,
    emptyMessage: "No assessments have been recorded.",
    loadState,
    onClearFilters,
    onRetry: () => void restartQuery(),
    queryState,
    rowCount: gridRows.length,
    surfaceLabel: assessmentsContract.title,
  });
  const columns: readonly GridColumn<WorkbookQueryRow>[] = anchorColumns.map(
    (field) => ({
      ...field,
      getClipboardValue: (row) =>
        genericCellLabelForCell(
          assessmentsViewSchemaId,
          field.fieldKey,
          row.cells[field.fieldKey],
        ),
      renderCell: ({ row }) => (
        <WorkbookContinuityCell
          continuity={assessmentFocus.port}
          fieldKey={field.fieldKey}
          recordId={row.record_id}
          viewSchemaId={assessmentsViewSchemaId}
        >
          <WorkbookPresenceCellLayout
            marker={
              <WorkbookCellPresenceMarker
                fieldKey={field.fieldKey}
                fieldLabel={field.label}
                presences={collaborationProjection.editingPresenceForCell(
                  row.record_id,
                  field.fieldKey,
                )}
                recordId={row.record_id}
              />
            }
          >
            {genericCellLabelForCell(
              assessmentsViewSchemaId,
              field.fieldKey,
              row.cells[field.fieldKey],
            )}
          </WorkbookPresenceCellLayout>
        </WorkbookContinuityCell>
      ),
    }),
  );
  const registerGridHandle = useWorkbookSemanticGridFocus({
    onNavigateRecord: setSelectedAssessmentRecordId,
    dataRows: gridRows,
    dataState,
    focusOwner: gridEntryFocus,
    gridHandleRef,
    visibleColumns: columns,
    viewSchemaId: assessmentsViewSchemaId,
  });

  function openStandaloneDraft() {
    inspectorContinuityTokenRef.current = assessmentFocus.port.capture();
    assessmentInspector.openStandalone();
  }

  function selectAssessment(recordId: string) {
    setSelectedAssessmentRecordId(recordId);
  }

  useEffect(() => {
    const detach = mutationRuntime.registerSurface(
      assessmentsViewSchemaId,
      () => onRefreshAssessmentRows({ requireAcceptance: true }),
    );
    mutationRuntime.assessmentAuthoring.surfaceAttached();
    return detach;
  }, [mutationRuntime, onRefreshAssessmentRows]);

  return (
    <WorkbookQuerySurfaceLayout
      chromeMode={chromeMode}
      inspector={assessmentInspector.node}
      restoreInspectorFocus={restoreInspectorFocus}
      onRequestInspectorClose={assessmentInspector.close}
      primaryGrid={
        <GridViewport
          blockSizing="fill"
          style={gridShellStyle}
          testId={gridShellTestId(assessmentsViewSchemaId)}
        >
          <SemanticDataGrid
            frozenDataColumnPrefix={workbookFrozenDataColumnPrefix(layoutState)}
            rowGutter={workbookPresenceRowGutter}
            rowsConcealed={mutationRuntime.isAuthoritySuspended()}
            ref={registerGridHandle}
            activeRowIdentity={
              selectedAssessmentRecordId === null
                ? null
                : {
                    kind: "core_record",
                    recordId: selectedAssessmentRecordId,
                  }
            }
            columns={columns}
            dataState={dataState}
            density={density}
            grouping={grouping}
            interactionMode={interactionMode}
            onActiveCellChange={(anchor) => {
              const recordId =
                anchor?.rowIdentity.kind === "core_record"
                  ? anchor.rowIdentity.recordId
                  : null;
              if (recordId !== null) {
                selectAssessment(recordId);
              }
              if (recordId === null || anchor === null) {
                assessmentFocus.port.clear();
              } else {
                assessmentFocus.port.select({
                  fieldKey: anchor.fieldKey,
                  recordId,
                  viewSchemaId: assessmentsViewSchemaId,
                });
              }
              collaborationProjection.publishFocusedCell(
                recordId,
                anchor?.fieldKey ?? null,
              );
            }}
            onColumnReorder={onColumnReorder}
            onColumnSizingIntent={onColumnSizingIntent}
            onSelectRow={(rowIdentity) => {
              if (rowIdentity.kind === "core_record") {
                selectAssessment(rowIdentity.recordId);
              }
            }}
            onSortChange={onSortChange}
            dataRows={gridRows}
            sort={queryState.sort}
            surface={{
              kind: "view_schema",
              viewSchemaId: assessmentsViewSchemaId,
            }}
          />
        </GridViewport>
      }
      statusStrip={
        <WorkbookObservedStatusStrip
          presence={collaboration.presence.header}
          source={mutationRuntime.statusSource}
          sheetRef={sheetRef}
          chromeMode={chromeMode}
          onActivateConflict={onActivateConflict}
          showPresence={showStatusPresence}
          workbookFocusAnchor={assessmentFocus.snapshot.anchor}
        />
      }
      viewBar={
        <WorkbookViewBar
          addRowDisabled={!canCreate}
          chromeMode={chromeMode}
          workingSet={viewBarWorkingSet}
          onAddRow={() => {
            openStandaloneDraft();
          }}
          onInspectorOpen={() => {
            inspectorContinuityTokenRef.current =
              assessmentFocus.port.capture();
            assessmentInspector.open();
          }}
          surface={assessmentsViewSchemaId}
        />
      }
      viewSchemaId={assessmentsViewSchemaId}
    />
  );
}

const gridShellStyle = {
  ...workbookSurfaceGridShellStyle,
};
