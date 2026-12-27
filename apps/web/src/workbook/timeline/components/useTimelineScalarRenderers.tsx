import type { GridEditorFocusTarget } from "@cartulary/grid-adapter";
import {
  conflictMarkerTestId,
  rowCellTestId,
  timelineScalarEditorTestId,
} from "@cartulary/ui-contracts";
import { useCallback, useSyncExternalStore } from "react";
import { Button } from "../../../shared/controls/controls";
import type { PresenceScope } from "../../collaboration/workbookPresencePresentation";
import {
  WorkbookCellPresenceMarker,
  WorkbookPresenceCellLayout,
} from "../../components/WorkbookPresenceMarkers";
import { workbookTypography } from "../../components/workbookFormStyles";
import type { WorkbookCellWriteReader } from "../../hooks/useWorkbookCellWriteState";
import { workbookCellWriteShown } from "../../runtime/workbookCellWriteProjection";
import { stringifyGridValue } from "../../utils/workbookValueFormat";
import type { TimelineEditorDraftRegistry } from "../editing/useTimelineEditorDraftRegistry";
import {
  inputFocusKey,
  type RowValues,
  type TimelineScalarBinding,
  type TimelineScalarEditorSurface,
} from "../models/timelineFieldRegistry";
import {
  readTimelineCellValue,
  timelineCellEditorName,
  type WorkbookRow,
} from "../models/timelineRowModel";
import { TimelineScalarEditor } from "./TimelineScalarEditor";
import type {
  RegisterTimelineInput,
  TimelineScalarBlurCommit,
  TimelineScalarKeyCommit,
} from "./TimelineWorkbookRendererTypes";
import { timelineGridBodyStyle } from "./TimelineWorkbookStyles";

/** These renderers serve the grid; its drafts are keyed by that surface. */
const gridSurface: TimelineScalarEditorSurface = "grid";

export function useTimelineScalarRenderers({
  cellWriteState,
  conflictQueue,
  editingPresenceForCell,
  editorDraftRegistry,
  handleBlur,
  handleEditModePresence,
  handleKeyDown,
  handleSelectRow,
  readOnly,
  readCurrentRow,
  registerInput,
  setActiveConflictKey,
  timelineBindingLabel,
  updateTimelineSurfaceFocusAnchor,
}: {
  readonly cellWriteState: WorkbookCellWriteReader;
  readonly conflictQueue: Record<string, { readonly key: string }>;
  readonly editingPresenceForCell: (
    recordId: string | null,
    fieldKey: string,
  ) => PresenceScope;
  readonly editorDraftRegistry: TimelineEditorDraftRegistry;
  readonly handleBlur: TimelineScalarBlurCommit;
  readonly handleEditModePresence: (
    recordId: string | null,
    fieldKey: string,
    editing: boolean,
  ) => void;
  readonly handleKeyDown: TimelineScalarKeyCommit;
  readonly handleSelectRow: (recordId: string) => void;
  readonly readOnly: boolean;
  readonly readCurrentRow?: ((row: WorkbookRow) => WorkbookRow) | undefined;
  readonly registerInput: RegisterTimelineInput;
  readonly setActiveConflictKey: (key: string | null) => void;
  readonly timelineBindingLabel: (fieldKey: string) => string;
  readonly updateTimelineSurfaceFocusAnchor: (
    recordId: string | null,
    fieldKey: string,
  ) => void;
}) {
  const timelineScalarControlId = useCallback(
    (row: WorkbookRow, binding: TimelineScalarBinding) =>
      ["timeline-editor", gridSurface, row.key, binding.fieldKey]
        .map((value) => value.replace(/[^a-zA-Z0-9_-]+/g, "-"))
        .join("-"),
    [],
  );

  const renderTimelineScalarControl = useCallback(
    (
      row: WorkbookRow,
      binding: TimelineScalarBinding,
      controlId: string,
      closeGridEditor?:
        | ((commit: boolean, draftValue: string) => void)
        | undefined,
      focusTargetRef?:
        | ((element: GridEditorFocusTarget | null) => void)
        | undefined,
      onControlledDraftChange?:
        | ((
            value: string,
            options?: { readonly advanceRevision?: boolean },
          ) => void)
        | undefined,
    ) => {
      const label = timelineBindingLabel(binding.fieldKey);
      const dataTestId = timelineScalarEditorTestId({
        fieldKey: binding.fieldKey,
        recordId: row.recordId,
        surface: gridSurface,
      });
      const conflictKey =
        row.recordId === null ? null : `${row.recordId}:${binding.fieldKey}`;
      const localConflict =
        conflictKey === null ? undefined : conflictQueue[conflictKey];
      const content = (
        <>
          <TimelineScalarEditor
            key={inputFocusKey(row.key, binding.key, gridSurface)}
            accessibleLabel={timelineCellEditorName(label, row)}
            blockedByConflict={localConflict !== undefined}
            committedValue={
              (readCurrentRow?.(row) ?? row).committedValues[binding.key]
            }
            controlId={controlId}
            dataTestId={dataTestId}
            editorDraftRegistry={editorDraftRegistry}
            field={binding.key}
            focusTargetRef={focusTargetRef}
            onBlurCommit={handleBlur}
            onCloseGridEditor={closeGridEditor}
            onDraftChange={(rowKey, field, editorSurface, value, input) => {
              // Managed controls retain through the Adapter exactly once. Native
              // edits advance authoring even when a replacement has equal text.
              if (onControlledDraftChange) {
                onControlledDraftChange(value, {
                  advanceRevision: input !== undefined,
                });
              } else {
                editorDraftRegistry.setDraft(
                  { rowKey, field, surface: editorSurface },
                  value,
                  readCurrentRow?.(row) ?? row,
                  input !== undefined,
                );
              }
              if (input === undefined || input.composing || readOnly) return;
              const capturing = row.recordId === null && value.trim() !== "";
              if (capturing && editorDraftRegistry.beginCapture(row.key)) {
                performance.mark(
                  "cartulary.workbook.blank_row_commit_accepted",
                  {
                    detail: { field: binding.fieldKey, surface: gridSurface },
                  },
                );
              }
              if (
                capturing ||
                editorDraftRegistry.hasCapture(row.key) ||
                input.pasteCompleted
              ) {
                handleBlur(rowKey, field, editorSurface, value);
              }
            }}
            onEditModeChange={handleEditModePresence}
            onFocusAnchor={updateTimelineSurfaceFocusAnchor}
            onFocusRecord={handleSelectRow}
            onKeyCommit={handleKeyDown}
            presenceFieldKey={binding.fieldKey}
            prompt={row.recordId === null ? label : undefined}
            readOnly={readOnly}
            registerInput={registerInput}
            rowKey={row.key}
            rowRecordId={row.recordId}
          />
          {!readOnly && row.recordId !== null ? (
            <TimelineDraftReview
              registry={editorDraftRegistry}
              row={readCurrentRow?.(row) ?? row}
              field={binding.key}
              label={label}
            />
          ) : null}
          {localConflict ? (
            // biome-ignore lint/correctness/noRestrictedElements: a cell's conflict mark is drawn in the conflict colour, which no tone of the layer carries
            <button
              data-grid-editor-external-action="true"
              data-testid={conflictMarkerTestId(
                row.recordId ?? "draft",
                binding.fieldKey,
              )}
              style={conflictMarkerStyle}
              type="button"
              onClick={() => setActiveConflictKey(localConflict.key)}
            >
              Conflict
            </button>
          ) : null}
        </>
      );
      return row.recordId === null ? (
        content
      ) : (
        <WorkbookPresenceCellLayout
          editing
          marker={
            <WorkbookCellPresenceMarker
              fieldKey={binding.fieldKey}
              fieldLabel={label}
              recordId={row.recordId}
              presences={editingPresenceForCell(row.recordId, binding.fieldKey)}
            />
          }
        >
          {content}
        </WorkbookPresenceCellLayout>
      );
    },
    [
      conflictQueue,
      editingPresenceForCell,
      editorDraftRegistry,
      handleBlur,
      handleEditModePresence,
      handleKeyDown,
      handleSelectRow,
      readOnly,
      readCurrentRow,
      registerInput,
      setActiveConflictKey,
      timelineBindingLabel,
      updateTimelineSurfaceFocusAnchor,
    ],
  );

  const renderTimelineGridEditor = useCallback(
    (
      row: WorkbookRow,
      binding: TimelineScalarBinding,
      closeGridEditor?:
        | ((commit: boolean, draftValue: string) => void)
        | undefined,
      focusTargetRef?:
        | ((element: GridEditorFocusTarget | null) => void)
        | undefined,
      onControlledDraftChange?:
        | ((
            value: string,
            options?: { readonly advanceRevision?: boolean },
          ) => void)
        | undefined,
    ) =>
      renderTimelineScalarControl(
        row,
        binding,
        timelineScalarControlId(row, binding),
        closeGridEditor,
        focusTargetRef,
        onControlledDraftChange,
      ),
    [renderTimelineScalarControl, timelineScalarControlId],
  );

  const renderTimelineScalarCell = useCallback(
    (row: WorkbookRow, binding: TimelineScalarBinding) => {
      const conflictKey =
        row.recordId === null ? null : `${row.recordId}:${binding.fieldKey}`;
      const localConflict =
        conflictKey === null ? undefined : conflictQueue[conflictKey];
      // An admitted or rejected write shows what was submitted, where the
      // client holds it; the cell's marker says it is not saved (Design
      // §8.2).
      const shown =
        row.recordId === null
          ? null
          : workbookCellWriteShown(
              cellWriteState(row.recordId, binding.fieldKey),
            );
      const text = stringifyGridValue(
        shown
          ? shown.value
          : readTimelineCellValue(row.rawRow, binding.fieldKey),
      );
      return (
        <WorkbookPresenceCellLayout
          marker={
            <WorkbookCellPresenceMarker
              fieldKey={binding.fieldKey}
              fieldLabel={timelineBindingLabel(binding.fieldKey)}
              presences={editingPresenceForCell(row.recordId, binding.fieldKey)}
              recordId={row.recordId}
            />
          }
        >
          <span
            data-testid={
              row.recordId === null
                ? undefined
                : rowCellTestId(row.recordId, binding.fieldKey)
            }
            style={timelineGridBodyStyle}
          >
            {text === "" ? "—" : text}
          </span>
          {localConflict === undefined ? null : (
            // biome-ignore lint/correctness/noRestrictedElements: a cell's conflict mark is drawn in the conflict colour, which no tone of the layer carries
            <button
              data-grid-prevent-cell-edit="true"
              data-testid={conflictMarkerTestId(
                row.recordId ?? "draft",
                binding.fieldKey,
              )}
              style={conflictMarkerStyle}
              type="button"
              onClick={() => setActiveConflictKey(localConflict.key)}
            >
              Conflict
            </button>
          )}
        </WorkbookPresenceCellLayout>
      );
    },
    [
      cellWriteState,
      conflictQueue,
      editingPresenceForCell,
      setActiveConflictKey,
      timelineBindingLabel,
    ],
  );

  return {
    renderTimelineGridEditor,
    renderTimelineScalarCell,
  };
}

function TimelineDraftReview({
  registry,
  row,
  field,
  label,
}: {
  registry: TimelineEditorDraftRegistry;
  row: WorkbookRow;
  field: keyof RowValues;
  label: string;
}) {
  const identity = { rowKey: row.key, field, surface: gridSurface };
  const stale = useSyncExternalStore(
    useCallback(
      (listener: () => void) => registry.subscribeRow(row.key, listener),
      [registry, row.key],
    ),
    () => registry.needsReview(identity, row),
  );
  return stale ? (
    <span data-grid-editor-toolbar="true" role="status">
      Saved value changed.{" "}
      <Button tone="secondary" onClick={() => registry.review(identity, row)}>
        Keep draft {label}
      </Button>
    </span>
  ) : null;
}

// A status marker in the conflict colour, which no tone of the control layer
// carries; it is not on the layer.
const conflictMarkerStyle = {
  ...workbookTypography("button"),
  border: "1px solid",
  borderRadius: "var(--ct-component-button-secondary-rounded)",
  cursor: "pointer",
  position: "absolute" as const,
  insetBlockStart: "4px",
  insetInlineEnd: "6px",
  boxSizing: "border-box" as const,
  minHeight: 0,
  height: "18px",
  margin: 0,
  borderColor: "var(--ct-colors-semantic-conflict)",
  color: "var(--ct-colors-semantic-conflict)",
  background: "var(--ct-colors-surface-2)",
  padding: "0 0.35rem",
  fontSize: "0.68rem",
  lineHeight: 1,
};
