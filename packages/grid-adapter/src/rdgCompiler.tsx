import { cartularyChoiceAttributes } from "@cartulary/ui-contracts";
import {
  type FocusEvent,
  type KeyboardEvent,
  type ReactNode,
  useCallback,
  useLayoutEffect,
  useMemo,
  useRef,
  useState,
} from "react";
import type { Column } from "react-data-grid";
import { ColumnResizeHandle } from "./ColumnResizeHandle";
import {
  type ClipboardRepresentations,
  clipboardRepresentations,
} from "./clipboardCodec";
import type { GridCommandCellHold } from "./commandCellHold";
import type {
  GridActionsColumn,
  GridCellAnchor,
  GridColumn,
  GridColumnSizingIntent,
  GridCoreRecordBulkSelection,
  GridDataRow,
  GridDraftRow,
  GridEditCommitRefusal,
  GridEditCommitResult,
  GridEditorActivation,
  GridEditorAdapter,
  GridEditorFocusTarget,
  GridRowGutter,
  GridSurfaceIdentity,
} from "./core";
import { gridNewRowGutterName, gridRowGutterLabel } from "./core";
import {
  enterEditorLineBreak,
  gridEditorDepartureChord,
  nativeEditorOwnsKey,
} from "./domInteraction";
import { bindGridEditorReveal } from "./editorReveal";
import { commitEditorDraft } from "./editorSessionPolicy";
import {
  type GridAdapterSemanticState,
  type GridResolvedSemanticState,
  type GridSemanticMarker,
  gridCellStateClassNames,
  gridPendingRowMarkers,
  mergeGridSemanticState,
  resolveGridSemanticState,
} from "./semanticState";

export const gridActionsColumnKey = "__cartulary_actions__";
export const gridRowGutterColumnKey = "__cartulary_row_gutter__";
export const gridSelectionColumnKey = "__cartulary_selection__";

export type GridCompiledBulkSelection<Row> = {
  readonly getRecordSelectionPresentation: GridCoreRecordBulkSelection<Row>["getRecordSelectionPresentation"];
  readonly allSelected: boolean;
  readonly partiallySelected: boolean;
  readonly selectedRecordIds: ReadonlySet<string>;
  readonly selectableRecordCount: number;
  readonly onSelectAll: () => void;
  readonly onToggleRecord: (row: GridDataRow<Row>, shiftKey: boolean) => void;
  readonly isRecordSelectable: (row: GridDataRow<Row>) => boolean;
};

type CompileGridColumnsInput<Row> = {
  readonly frozenDataColumnPrefix?: readonly string[] | undefined;
  readonly onColumnSizingIntent?:
    | ((intent: GridColumnSizingIntent) => void)
    | undefined;
  readonly onColumnSizingStart?: (() => void) | undefined;
  readonly actionsColumn: GridActionsColumn<Row> | undefined;
  readonly bulkSelection: GridCompiledBulkSelection<Row> | undefined;
  readonly clearEditorSeed: () => void;
  readonly commandCellHold: GridCommandCellHold;
  readonly retainEditorDraft: (
    target: Parameters<GridEditorAdapter<Row>["commit"]>[0]["target"],
    value: unknown,
    selectionRange: GridEditorActivation["selectionRange"],
  ) => void;
  readonly columns: readonly GridColumn<Row>[];
  readonly cellStateFor: (
    row: GridDataRow<Row>,
    column: GridColumn<Row>,
  ) => GridAdapterSemanticState;
  readonly editable: boolean;
  readonly isCellRangeSelected: (
    row: GridDataRow<Row>,
    column: GridColumn<Row>,
  ) => boolean;
  readonly isCellRangePreview?:
    | ((row: GridDataRow<Row>, column: GridColumn<Row>) => boolean)
    | undefined;
  readonly readEditorSeed: (
    target: Parameters<GridEditorAdapter<Row>["commit"]>[0]["target"],
    retainAcrossVersions?: boolean,
  ) => {
    readonly activation: GridEditorActivation;
    readonly retained: boolean;
    readonly focusOnAttach: boolean;
    readonly hasValue: boolean;
    readonly value: unknown;
  } | null;
  readonly onEditorKeyboardAction: (
    target: Parameters<GridEditorAdapter<Row>["commit"]>[0]["target"],
    action:
      | { readonly kind: "exit"; readonly backwards: boolean }
      | { readonly kind: "move"; readonly rowDelta: -1 | 1 },
  ) => void;
  readonly registerSemanticCell: (
    anchor: GridCellAnchor,
    cell: HTMLElement | null,
    token: object,
  ) => void;
  readonly draftFocusTargetRef: (
    fieldKey: string,
  ) => (element: GridEditorFocusTarget | null) => void;
  readonly registerEditorSession: (
    session: {
      readonly detach: () => void;
      readonly cancel: (shouldFocusCell?: boolean) => void;
      readonly focus: () => void;
      readonly requestCommit: () => boolean;
      readonly target: Parameters<
        GridEditorAdapter<Row>["commit"]
      >[0]["target"];
    } | null,
  ) => void;
  readonly rowGutter: GridRowGutter | undefined;
  readonly surface: GridSurfaceIdentity;
  readonly onPasteCellContent:
    | ((
        row: GridDataRow<Row>,
        fieldKey: string,
        clipboardText: ClipboardRepresentations,
        delivery?: object,
      ) => boolean)
    | undefined;
};

function gridMutationTarget<Row>(
  row: GridDataRow<Row>,
  fieldKey: string,
  surface: GridSurfaceIdentity,
) {
  if (
    surface.kind !== "view_schema" ||
    row.rowIdentity.kind !== "core_record" ||
    row.mutationIdentity === undefined
  ) {
    return null;
  }
  return {
    fieldKey,
    mutationIdentity: row.mutationIdentity,
    rowIdentity: row.rowIdentity,
    surface,
  };
}

export function compileGridColumns<Row>({
  frozenDataColumnPrefix = [],
  onColumnSizingIntent,
  onColumnSizingStart,
  actionsColumn,
  bulkSelection,
  clearEditorSeed,
  cellStateFor,
  commandCellHold,
  columns,
  readEditorSeed,
  retainEditorDraft,
  editable,
  draftFocusTargetRef,
  isCellRangeSelected,
  isCellRangePreview,
  onEditorKeyboardAction,
  onPasteCellContent,
  registerEditorSession,
  registerSemanticCell,
  rowGutter,
  surface,
}: CompileGridColumnsInput<Row>): readonly Column<
  GridDataRow<Row>,
  GridDraftRow<Row>
>[] {
  const compiled: Array<Column<GridDataRow<Row>, GridDraftRow<Row>>> = [];

  if (bulkSelection !== undefined) {
    compiled.push({
      cellClass: "cartulary-grid-selection-cell",
      frozen: true,
      headerCellClass:
        "cartulary-grid-header-cell cartulary-grid-selection-header-cell",
      key: gridSelectionColumnKey,
      minWidth: 42,
      name: "Select records",
      renderHeaderCell: () => (
        <span
          className="cartulary-grid-header-content cartulary-grid-selection-content"
          data-grid-field-key={gridSelectionColumnKey}
          ref={(node) =>
            markSemanticHeaderCell(node, {
              accessibleLabel: "Select records",
              fieldKey: gridSelectionColumnKey,
              testId: undefined,
            })
          }
        >
          <input
            {...cartularyChoiceAttributes("checkbox")}
            aria-label="Select all loaded records"
            checked={bulkSelection.allSelected}
            disabled={bulkSelection.selectableRecordCount === 0}
            ref={(node) => {
              if (node !== null) {
                node.indeterminate = bulkSelection.partiallySelected;
              }
            }}
            readOnly
            type="checkbox"
            onClick={(event) => {
              event.stopPropagation();
              bulkSelection.onSelectAll();
            }}
          />
        </span>
      ),
      renderCell: ({ row }) => {
        if (
          row.rowIdentity.kind !== "core_record" ||
          !bulkSelection.isRecordSelectable(row)
        )
          return null;
        const presentation = bulkSelection.getRecordSelectionPresentation(row);
        return (
          <span
            className="cartulary-grid-selection-content"
            data-grid-field-key={gridSelectionColumnKey}
          >
            <input
              {...cartularyChoiceAttributes("checkbox")}
              aria-label={presentation.label}
              aria-description={presentation.description}
              checked={bulkSelection.selectedRecordIds.has(
                row.rowIdentity.recordId,
              )}
              data-grid-field-key={gridSelectionColumnKey}
              readOnly
              type="checkbox"
              onClick={(event) => {
                event.stopPropagation();
                bulkSelection.onToggleRecord(row, event.shiftKey);
              }}
            />
          </span>
        );
      },
      renderSummaryCell: () => null,
      resizable: false,
      sortable: false,
      // A creation-row cell carries its column's class, so the column's
      // boundary, padding and frozen paint order hold in that row too.
      summaryCellClass: "cartulary-grid-selection-cell",
      width: 42,
    });
  }

  if (rowGutter !== undefined) {
    compiled.push({
      cellClass: "cartulary-grid-gutter-cell",
      frozen: true,
      headerCellClass:
        "cartulary-grid-header-cell cartulary-grid-gutter-header-cell",
      key: gridRowGutterColumnKey,
      minWidth: rowGutter.minWidth,
      name: (
        <span
          className="cartulary-grid-header-content cartulary-grid-gutter-content"
          data-grid-field-key={gridRowGutterColumnKey}
          ref={(node) =>
            markSemanticHeaderCell(node, {
              accessibleLabel: rowGutter.accessibleLabel,
              fieldKey: gridRowGutterColumnKey,
              testId: rowGutter.headerTestId,
            })
          }
        >
          {gridRowGutterLabel(rowGutter.label)}
        </span>
      ),
      renderCell: ({ row }) => (
        <span
          className="cartulary-grid-gutter-content"
          data-grid-field-key={gridRowGutterColumnKey}
          ref={(node) => markSemanticGutterCell(node, row.gutterTestId)}
        >
          {row.gutterContent ?? row.gutterLabel ?? ""}
        </span>
      ),
      renderSummaryCell: ({ row }) => (
        <span
          {...draftMarker(row, gridNewRowGutterName)}
          className="cartulary-grid-gutter-content"
          data-grid-field-key={gridRowGutterColumnKey}
        >
          <GridStateMarkers
            markers={gridPendingRowMarkers(
              row.pending,
              gridNewRowGutterName.toLowerCase(),
            )}
          />
          {row.gutterContent}
        </span>
      ),
      resizable: false,
      summaryCellClass: "cartulary-grid-gutter-cell",
      width: rowGutter.width,
    });
  }

  for (const column of columns) {
    const frozen = frozenDataColumnPrefix.includes(column.fieldKey);
    const boundary =
      frozen && frozenDataColumnPrefix.at(-1) === column.fieldKey;
    const frozenClasses = [
      frozen ? "cartulary-grid-frozen-data" : "",
      boundary ? "cartulary-grid-frozen-boundary" : "",
    ]
      .filter(Boolean)
      .join(" ");
    const renderCell = (row: GridDataRow<Row>) => {
      const semanticState = resolveGridSemanticState(
        cellStateFor(row, column),
        column.label,
      );
      const anchor = {
        fieldKey: column.fieldKey,
        rowIdentity: row.rowIdentity,
        surface,
      };
      return (
        <SemanticGridCellContent
          anchor={anchor}
          fieldKey={column.fieldKey}
          rangeSelected={isCellRangeSelected(row, column)}
          registerSemanticCell={registerSemanticCell}
          semanticState={semanticState}
          committed={
            column.isCellContentCommitted?.(row.data) !== false &&
            // A waiting or rejected value is not the saved content.
            !semanticState.stateIds.includes("pending") &&
            !semanticState.stateIds.includes("invalid")
          }
          onPaste={(clipboardText, delivery) =>
            onPasteCellContent?.(
              row,
              column.fieldKey,
              clipboardText,
              delivery,
            ) === true
          }
        >
          {column.renderCell({
            anchor,
            row: row.data,
          })}
        </SemanticGridCellContent>
      );
    };
    compiled.push({
      frozen,
      cellClass: (row) =>
        [
          frozenClasses,
          dataCellClass(
            column.align,
            resolveGridSemanticState(cellStateFor(row, column), column.label),
          ),
          isCellRangeSelected(row, column)
            ? "cartulary-grid-cell-is-range-selected"
            : undefined,
          isCellRangePreview?.(row, column)
            ? "cartulary-grid-cell-is-range-preview"
            : undefined,
        ]
          .filter((value) => value !== undefined)
          .join(" "),
      editable:
        editable &&
        column.contractWritable === true &&
        column.editor !== undefined &&
        column.valueKind !== "collection",
      key: column.fieldKey,
      headerCellClass: `cartulary-grid-header-cell ${frozenClasses}`,
      minWidth: column.minWidth,
      maxWidth: column.maxWidth,
      name: column.label,
      renderHeaderCell: ({ sortDirection }) => (
        <span
          className="cartulary-grid-header-content"
          data-grid-field-key={column.fieldKey}
          ref={(node) =>
            markSemanticHeaderCell(node, {
              accessibleLabel: column.label,
              fieldKey: column.fieldKey,
              testId: column.headerTestId,
              title: column.sortDisabledReason ?? undefined,
            })
          }
        >
          {column.label}
          {sortDirection === "ASC" ? " Asc" : null}
          {sortDirection === "DESC" ? " Desc" : null}
          {onColumnSizingIntent ? (
            <ColumnResizeHandle
              fieldKey={column.fieldKey}
              label={column.label}
              minWidth={column.minWidth}
              maxWidth={column.maxWidth}
              onIntent={onColumnSizingIntent}
              onStart={() => onColumnSizingStart?.()}
            />
          ) : null}
        </span>
      ),
      renderCell: ({ row }) => renderCell(row),
      renderEditCell:
        editable &&
        column.contractWritable === true &&
        column.editor !== undefined &&
        column.valueKind !== "collection"
          ? ({ onClose, row }) => {
              const target = gridMutationTarget(row, column.fieldKey, surface);
              const editorSeed =
                target === null ? null : readEditorSeed(target);
              // Vendor positions can temporarily refer to another field after
              // reordering. Only the semantic editor owner can admit a target.
              return target === null ||
                readEditorSeed(target, true) === null ? (
                renderCell(row)
              ) : (
                <SemanticGridEditor
                  key={`${target.rowIdentity.recordId}:${target.fieldKey}`}
                  adapter={column.editor as GridEditorAdapter<Row>}
                  baseState={cellStateFor(row, column)}
                  rangeSelected={isCellRangeSelected(row, column)}
                  editorSeed={editorSeed}
                  retainEditorDraft={retainEditorDraft}
                  fieldLabel={column.label}
                  isCurrent={() => readEditorSeed(target, true) !== null}
                  onDetach={() => onClose(false, false)}
                  registerEditorSession={registerEditorSession}
                  registerSemanticCell={registerSemanticCell}
                  row={row.data}
                  target={target}
                  onClose={(accepted, shouldFocusCell, submittedDraft) => {
                    const current = readEditorSeed(target, true);
                    if (
                      current === null ||
                      (accepted &&
                        current.hasValue &&
                        gridEditorDraftKey(current.value) !==
                          gridEditorDraftKey(submittedDraft))
                    )
                      return false;
                    if (!accepted) column.editor?.discardDraft?.(row.data);
                    // Clear the semantic session before RDG schedules the
                    // editor unmount. A pointer transition in that interval
                    // must not negotiate with an editor that has already
                    // accepted cancellation or commit.
                    registerEditorSession(null);
                    clearEditorSeed();
                    onClose(accepted, shouldFocusCell);
                    return true;
                  }}
                  onKeyboardAction={onEditorKeyboardAction}
                />
              );
            }
          : undefined,
      editorOptions: {
        closeOnExternalRowChange: false,
        commitOnOutsideClick: false,
      },
      renderSummaryCell: ({ row }) => (
        // biome-ignore lint/a11y/noStaticElementInteractions: RDG owns this private bottom-draft cell; the wrapper only prevents duplicate vendor navigation after a nested control handles the key.
        <span
          {...draftMarker(row)}
          className="cartulary-grid-cell-content"
          data-grid-field-key={column.fieldKey}
          onKeyDown={stopVendorNavigationForInteractiveContent}
          role="presentation"
        >
          {surface.kind === "view_schema"
            ? (column.renderDraftCell?.({
                fieldKey: column.fieldKey,
                focusTargetRef: draftFocusTargetRef(column.fieldKey),
                row: row.data,
                surface,
              }) ?? null)
            : null}
        </span>
      ),
      resizable: false,
      summaryCellClass: [
        frozenClasses,
        "cartulary-grid-data-cell cartulary-grid-draft-cell",
      ]
        .filter(Boolean)
        .join(" "),
      sortable:
        column.sortableFieldKey !== null &&
        column.sortableFieldKey !== undefined &&
        !column.sortDisabled,
      width: column.width,
    });
  }

  if (actionsColumn !== undefined) {
    compiled.push({
      cellClass: "cartulary-grid-actions-cell",
      headerCellClass:
        "cartulary-grid-header-cell cartulary-grid-actions-header-cell",
      key: gridActionsColumnKey,
      minWidth: actionsColumn.minWidth,
      name: (
        <span
          className="cartulary-grid-header-content cartulary-grid-actions-content"
          data-grid-field-key={gridActionsColumnKey}
          ref={(node) =>
            markSemanticHeaderCell(node, {
              accessibleLabel: actionsColumn.label,
              fieldKey: gridActionsColumnKey,
              testId: actionsColumn.headerTestId,
            })
          }
        >
          {actionsColumn.label}
        </span>
      ),
      renderCell: ({ column, row, rowIdx }) => (
        // biome-ignore lint/a11y/noStaticElementInteractions: RDG owns the gridcell; this wrapper only holds the cell for its focused command and prevents duplicate vendor navigation after a nested action handles the key.
        <span
          className="cartulary-grid-cell-content"
          data-grid-field-key={gridActionsColumnKey}
          onBlur={(event) => {
            if (!event.currentTarget.contains(event.relatedTarget))
              commandCellHold.release();
          }}
          onFocus={() => {
            commandCellHold.hold({ idx: column.idx, rowIdx }, row.rowIdentity);
          }}
          onKeyDown={(event) => {
            if (event.key === "Tab") commandCellHold.release();
            stopVendorNavigationForInteractiveContent(event);
          }}
          ref={(node) => markCommandCell(node)}
          role="presentation"
        >
          {actionsColumn.renderCell(row)}
        </span>
      ),
      renderSummaryCell: ({ row }) => (
        // biome-ignore lint/a11y/noStaticElementInteractions: RDG owns this private bottom-draft cell; the wrapper only prevents duplicate vendor navigation after a nested action handles the key.
        <span
          {...draftMarker(row)}
          className="cartulary-grid-cell-content"
          data-grid-field-key={gridActionsColumnKey}
          onKeyDown={stopVendorNavigationForInteractiveContent}
          role="presentation"
        >
          {actionsColumn.renderDraftCell?.(row)}
        </span>
      ),
      resizable: false,
      summaryCellClass: "cartulary-grid-actions-cell",
      width: actionsColumn.width,
    });
  }

  return compiled;
}

function SemanticGridEditor<Row>({
  retainEditorDraft,
  adapter,
  baseState,
  rangeSelected,
  editorSeed,
  fieldLabel,
  isCurrent,
  registerEditorSession,
  registerSemanticCell,
  row,
  target,
  onClose,
  onDetach,
  onKeyboardAction,
}: {
  readonly retainEditorDraft: CompileGridColumnsInput<Row>["retainEditorDraft"];
  readonly adapter: GridEditorAdapter<Row>;
  readonly baseState: GridAdapterSemanticState;
  readonly rangeSelected: boolean;
  readonly editorSeed: {
    readonly activation: GridEditorActivation;
    readonly retained: boolean;
    readonly focusOnAttach: boolean;
    readonly hasValue: boolean;
    readonly value: unknown;
  } | null;
  readonly fieldLabel: string;
  readonly isCurrent: () => boolean;
  readonly onDetach: () => void;
  readonly registerEditorSession: (
    session: {
      readonly detach: () => void;
      readonly cancel: (shouldFocusCell?: boolean) => void;
      readonly focus: () => void;
      readonly requestCommit: () => boolean;
      readonly target: Parameters<
        GridEditorAdapter<Row>["commit"]
      >[0]["target"];
    } | null,
  ) => void;
  readonly registerSemanticCell: (
    anchor: GridCellAnchor,
    cell: HTMLElement | null,
    token: object,
  ) => void;
  readonly row: Row;
  readonly target: Parameters<GridEditorAdapter<Row>["commit"]>[0]["target"];
  readonly onClose: (
    accepted: boolean,
    shouldFocusCell: boolean,
    submittedDraft?: unknown,
  ) => boolean;
  readonly onKeyboardAction: (
    target: Parameters<GridEditorAdapter<Row>["commit"]>[0]["target"],
    action:
      | { readonly kind: "exit"; readonly backwards: boolean }
      | { readonly kind: "move"; readonly rowDelta: -1 | 1 },
  ) => void;
}) {
  const [activation] = useState<GridEditorActivation>(
    () =>
      editorSeed?.activation ?? {
        initialSelection: "all" as const,
        source: "enter" as const,
      },
  );
  const [draftValue, setDraftValue] = useState(() =>
    editorSeed?.hasValue === true
      ? editorSeed.value
      : adapter.initialDraftValue(row),
  );
  // An editor opened on a cell whose write was rejected starts with that
  // rejection, the way a refused commit shows its reason (Design §8.2).
  const [outcome, setOutcome] = useState<GridEditCommitRefusal | null>(() =>
    baseState.invalid === undefined || baseState.invalid === false
      ? null
      : { kind: "validation_error", message: baseState.invalid.message },
  );
  const cancelledRef = useRef(false);
  const closedRef = useRef(false);
  const attachedRef = useRef(false);
  useLayoutEffect(() => {
    attachedRef.current = true;
    return () => {
      attachedRef.current = false;
    };
  }, []);
  const cancel = useCallback(
    (shouldFocusCell = true) => {
      cancelledRef.current = true;
      onClose(false, shouldFocusCell);
    },
    [onClose],
  );
  const latestDraftRef = useRef(draftValue);
  const updateDraftValue = useCallback(
    (value: unknown, options?: { readonly advanceRevision?: boolean }) => {
      latestDraftRef.current = value;
      adapter.retainDraft?.(row, value, target, options);
      const element = focusTargetRef.current;
      retainEditorDraft(
        target,
        value,
        element instanceof HTMLInputElement ||
          element instanceof HTMLTextAreaElement
          ? {
              start: element.selectionStart ?? 0,
              end: element.selectionEnd ?? 0,
            }
          : undefined,
      );
      setDraftValue(value);
    },
    [adapter, row, retainEditorDraft, target],
  );
  const focusTargetRef = useRef<GridEditorFocusTarget | null>(null);
  const revealRef = useRef<ReturnType<typeof bindGridEditorReveal> | null>(
    null,
  );
  const currentRef = useRef(isCurrent);
  currentRef.current = isCurrent;
  const registerFocusTarget = useCallback(
    (element: GridEditorFocusTarget | null) => {
      focusTargetRef.current = element;
    },
    [],
  );
  const focusEditor = useCallback(() => {
    const element = focusTargetRef.current;
    if (element === null) return;
    element.focus({ preventScroll: true });
    revealRef.current?.refresh();
  }, []);
  useLayoutEffect(() => {
    const primary = focusTargetRef.current;
    const editor = primary?.closest<HTMLElement>('[data-grid-editing="true"]');
    const root = editor?.closest<HTMLElement>(
      '[role="grid"], [role="treegrid"]',
    );
    if (!editor || !root) return;
    const reveal = bindGridEditorReveal(
      root,
      editor,
      () =>
        attachedRef.current && !cancelledRef.current && currentRef.current(),
    );
    revealRef.current = reveal;
    return () => {
      reveal.dispose();
      revealRef.current = null;
    };
  }, []);
  useLayoutEffect(() => {
    if (outcome !== null) revealRef.current?.refresh();
  }, [outcome]);
  const initialAttachment = useRef({ adapter, row, target, seed: editorSeed });
  useLayoutEffect(() => {
    const { adapter, row, target, seed } = initialAttachment.current;
    // A seed is an edit, such as the key that opened the editor. An editor
    // mounted again carries its text and caret; its owner kept its edits.
    if (seed?.hasValue && !seed.retained)
      adapter.retainDraft?.(row, seed.value, target);
  }, []);
  useLayoutEffect(() => {
    const element = focusTargetRef.current;
    if (element === null) return;
    const external = document.activeElement;
    const preserveFocus =
      initialAttachment.current.seed?.focusOnAttach === false ||
      (initialAttachment.current.seed?.retained &&
        external instanceof HTMLElement &&
        external.closest('[data-grid-editor-external-action="true"]'));
    if (!preserveFocus) element.focus({ preventScroll: true });
    if (
      (element instanceof HTMLInputElement &&
        element.selectionStart !== null) ||
      element instanceof HTMLTextAreaElement
    ) {
      if (activation.selectionRange !== undefined) {
        element.setSelectionRange(
          activation.selectionRange.start,
          activation.selectionRange.end,
        );
      } else if (activation.initialSelection === "all") {
        element.select();
      } else if (
        activation.initialSelection === "end" ||
        activation.initialSelection === "seed"
      ) {
        const end = element.value.length;
        element.setSelectionRange(end, end);
      }
    }
  }, [activation.initialSelection, activation.selectionRange]);
  const semanticState = useMemo(
    () =>
      resolveGridSemanticState(
        mergeGridSemanticState(baseState, {
          conflicted: outcome?.kind === "conflict",
          invalid: outcome?.kind === "validation_error" ? outcome : false,
          stale: outcome?.kind === "stale_target",
        }),
        fieldLabel,
      ),
    [baseState, fieldLabel, outcome],
  );
  // The owner answers at once. An admitted write closes the editor here; what
  // the server later says about it belongs to the cell, not to this editor.
  const commitDraft = useCallback(
    (
      draftValueOverride?: unknown,
      shouldFocusCell = true,
    ): GridEditCommitResult => {
      // This editor's write was already taken: a later request, such as the
      // blur that follows a key or pointer departure, has nothing to add.
      if (closedRef.current) return { kind: "admitted" };
      if (cancelledRef.current || !attachedRef.current || !isCurrent())
        return {
          kind: "stale_target",
          message: "This editor is no longer open. Your draft is kept.",
        };
      const requestedDraft =
        draftValueOverride === undefined
          ? latestDraftRef.current
          : draftValueOverride;
      let next: GridEditCommitResult;
      try {
        next = commitEditorDraft(adapter, {
          draftValue: requestedDraft,
          row,
          target,
        });
      } catch (error) {
        next = {
          kind: "rejected_mutation",
          message:
            error instanceof Error ? error.message : "The change was rejected.",
        };
      }
      if (next.kind !== "admitted") {
        setOutcome(next);
        return next;
      }
      setOutcome(null);
      closedRef.current = onClose(true, shouldFocusCell, requestedDraft);
      return next;
    },
    [adapter, isCurrent, onClose, row, target],
  );
  useLayoutEffect(() => {
    registerEditorSession({
      detach: () => {
        attachedRef.current = false;
        onDetach();
      },
      cancel,
      focus: focusEditor,
      requestCommit: () =>
        commitDraft(undefined, false).kind === "admitted" && closedRef.current,
      target,
    });
    return () => registerEditorSession(null);
  }, [
    cancel,
    commitDraft,
    focusEditor,
    onDetach,
    registerEditorSession,
    target,
  ]);
  const commit = (draftValueOverride?: unknown) => {
    commitDraft(draftValueOverride);
  };
  return (
    <SemanticGridCellContent
      anchor={target}
      editing
      rangeSelected={rangeSelected}
      fieldKey={target.fieldKey}
      registerSemanticCell={registerSemanticCell}
      semanticState={semanticState}
      onSelectCapture={(event) => {
        const element = event.target;
        if (
          element instanceof Element &&
          element.closest("[data-grid-editor-interaction]")
        )
          return;
        if (
          element instanceof HTMLInputElement ||
          element instanceof HTMLTextAreaElement
        )
          retainEditorDraft(target, latestDraftRef.current, {
            start: element.selectionStart ?? 0,
            end: element.selectionEnd ?? 0,
          });
      }}
      onKeyDownCapture={(event) => {
        if (event.nativeEvent.isComposing) return;
        if (
          event.target instanceof Element &&
          event.target.closest("[data-grid-editor-interaction]")
        )
          return;
        if (event.defaultPrevented) {
          if (event.key === "Enter" || event.key === "Tab")
            event.stopPropagation();
          return;
        }
        if (event.altKey && event.key === "ArrowDown") {
          const action = event.currentTarget.querySelector<HTMLButtonElement>(
            "[data-grid-editor-toolbar] button",
          );
          if (action) {
            event.preventDefault();
            event.stopPropagation();
            action.focus({ preventScroll: true });
            return;
          }
        }
        if (enterEditorLineBreak(event)) {
          event.stopPropagation();
          return;
        }
        if (nativeEditorOwnsKey(event)) return;
        if (
          event.key !== "Escape" &&
          event.target instanceof Element &&
          event.target.closest("[data-grid-editor-toolbar]")
        )
          return;
        if (event.key === "Escape") {
          event.preventDefault();
          event.stopPropagation();
          cancel();
          return;
        }
        if (
          (event.key === "Enter" || event.key === "Tab") &&
          gridEditorDepartureChord(event) === null
        ) {
          // A rejected chord must not reach a child commit or RDG navigation.
          event.stopPropagation();
          return;
        }
        if (event.key === "Tab") {
          event.preventDefault();
          event.stopPropagation();
          onKeyboardAction(target, { backwards: event.shiftKey, kind: "exit" });
          return;
        }
        if (event.key === "Enter") {
          event.preventDefault();
          event.stopPropagation();
          onKeyboardAction(target, {
            kind: "move",
            rowDelta: event.shiftKey ? -1 : 1,
          });
        }
      }}
      onBlurCapture={(event) => {
        if (cancelledRef.current || !isCurrent()) return;
        if (event.currentTarget.contains(event.relatedTarget as Node | null)) {
          return;
        }
        if (
          event.relatedTarget instanceof Element &&
          event.relatedTarget.closest(
            '[data-grid-editor-external-action="true"]',
          ) !== null
        )
          return;
        if (commitDraft(undefined, false).kind === "admitted") return;
        // A refused commit keeps the editor and its focus. The focus change
        // under way completes first, so the editor takes focus back after it.
        queueMicrotask(() => {
          if (
            attachedRef.current &&
            !cancelledRef.current &&
            !closedRef.current
          )
            focusEditor();
        });
      }}
    >
      {adapter.renderEditor({
        activation,
        cancel: () => cancel(),
        commit,
        draftValue,
        focusTargetRef: registerFocusTarget,
        outcome,
        row,
        setDraftValue: updateDraftValue,
        target,
      })}
      {outcome === null ? null : (
        <span aria-live="assertive" role="alert">
          {outcome.message}
        </span>
      )}
    </SemanticGridCellContent>
  );
}

function gridEditorDraftKey(value: unknown): string {
  if (value === undefined) return "undefined";
  if (typeof value === "string") return `string:${value}`;
  if (typeof value === "number") return `number:${String(value)}`;
  if (typeof value === "boolean") return `boolean:${String(value)}`;
  try {
    return `json:${JSON.stringify(value)}`;
  } catch {
    return `opaque:${String(value)}`;
  }
}

function SemanticGridCellContent({
  anchor,
  children,
  editing = false,
  fieldKey,
  onBlurCapture,
  onKeyDownCapture,
  onSelectCapture,
  onPaste,
  rangeSelected = false,
  registerSemanticCell,
  semanticState,
  committed = false,
}: {
  readonly anchor: GridCellAnchor;
  readonly children: ReactNode;
  readonly editing?: boolean | undefined;
  readonly fieldKey: string;
  readonly onBlurCapture?:
    | ((event: FocusEvent<HTMLSpanElement>) => void)
    | undefined;
  readonly onKeyDownCapture?:
    | ((event: KeyboardEvent<HTMLSpanElement>) => void)
    | undefined;
  readonly onSelectCapture?:
    | ((event: import("react").SyntheticEvent<HTMLSpanElement>) => void)
    | undefined;
  readonly onPaste?:
    | ((clipboardText: ClipboardRepresentations, delivery: object) => boolean)
    | undefined;
  readonly rangeSelected?: boolean | undefined;
  readonly registerSemanticCell: (
    anchor: GridCellAnchor,
    cell: HTMLElement | null,
    token: object,
  ) => void;
  readonly semanticState: GridResolvedSemanticState;
  readonly committed?: boolean | undefined;
}) {
  const registrationToken = useRef({}).current;
  return (
    // biome-ignore lint/a11y/noStaticElementInteractions: RDG owns the gridcell; this wrapper provides semantic state and prevents duplicate vendor handling after a nested control handles the event.
    <span
      className="cartulary-grid-cell-content"
      data-grid-editing={editing ? "true" : undefined}
      data-grid-sizing-committed={committed && !editing ? "true" : undefined}
      data-grid-field-key={fieldKey}
      data-grid-primary-state={semanticState.primary}
      ref={(node) => {
        const cell = markSemanticDataCell(node, semanticState, rangeSelected);
        registerSemanticCell(anchor, cell, registrationToken);
      }}
      onKeyDown={(event) =>
        stopVendorNavigationForInteractiveContent(event, true)
      }
      onBlurCapture={onBlurCapture}
      onKeyDownCapture={onKeyDownCapture}
      onSelectCapture={onSelectCapture}
      onCopy={(event) => {
        if (isInteractiveEditorTarget(event.target)) {
          event.stopPropagation();
        }
      }}
      onPaste={(event) => {
        if (isInteractiveEditorTarget(event.target)) {
          event.stopPropagation();
          return;
        }
        if (onPaste === undefined) {
          return;
        }
        if (
          onPaste(
            clipboardRepresentations(event.clipboardData),
            event.nativeEvent,
          )
        ) {
          event.preventDefault();
          event.stopPropagation();
        }
      }}
      role="presentation"
    >
      <GridStateMarkers markers={semanticState.markers} />
      {children}
    </span>
  );
}

function GridStateMarkers({
  markers,
}: {
  readonly markers: readonly GridSemanticMarker[];
}) {
  return markers.map((marker) => (
    <span
      aria-label={marker.accessibleLabel}
      className={`cartulary-grid-state-marker cartulary-grid-state-marker-${marker.kind}`}
      data-grid-state-marker={marker.kind}
      key={marker.kind}
      role="img"
      title={marker.accessibleLabel}
    >
      {marker.glyph}
    </span>
  ));
}

function isInteractiveEditorTarget(target: EventTarget): boolean {
  return (
    target instanceof HTMLInputElement ||
    target instanceof HTMLTextAreaElement ||
    target instanceof HTMLSelectElement
  );
}

function markSemanticDataCell(
  node: HTMLElement | null,
  state: GridResolvedSemanticState,
  rangeSelected: boolean,
) {
  const cell = node?.closest<HTMLElement>('[role="gridcell"]');
  if (cell === undefined || cell === null) return null;
  const requiredClasses = new Set(
    gridCellStateClassNames(state)
      .split(" ")
      .filter((className) => className !== "cartulary-grid-cell"),
  );
  // Unchanged semantic state must not invalidate style/layout for every cell
  // on each row update. Preserve vendor and range classes owned elsewhere.
  for (const className of [...cell.classList]) {
    if (
      (className.startsWith("cartulary-grid-cell-state-") ||
        (className.startsWith("cartulary-grid-cell-is-") &&
          !className.startsWith("cartulary-grid-cell-is-range-"))) &&
      !requiredClasses.has(className)
    ) {
      cell.classList.remove(className);
    }
  }
  for (const className of requiredClasses) {
    if (!cell.classList.contains(className)) cell.classList.add(className);
  }
  setSemanticAttribute(cell, "data-grid-primary-state", state.primary);
  setOptionalAriaBoolean(cell, "aria-busy", state.stateIds.includes("pending"));
  setOptionalAriaBoolean(
    cell,
    "aria-invalid",
    state.stateIds.includes("invalid"),
  );
  setSemanticAttribute(
    cell,
    "aria-readonly",
    String(state.stateIds.includes("read-only")),
  );
  setOptionalAriaBoolean(cell, "aria-selected", rangeSelected);
  setSemanticAttribute(cell, "aria-description", state.description ?? null);
  return cell;
}

function setOptionalAriaBoolean(
  element: HTMLElement,
  attribute: "aria-busy" | "aria-invalid" | "aria-selected",
  value: boolean,
) {
  setSemanticAttribute(element, attribute, value ? "true" : null);
}

function setSemanticAttribute(
  element: HTMLElement,
  attribute: string,
  value: string | null,
) {
  if (element.getAttribute(attribute) === value) return;
  if (value === null) element.removeAttribute(attribute);
  else element.setAttribute(attribute, value);
}

function markSemanticHeaderCell(
  node: HTMLElement | null,
  options: {
    readonly accessibleLabel: string | undefined;
    readonly fieldKey: string;
    readonly testId: string | undefined;
    readonly title?: string | undefined;
  },
) {
  const header = node?.closest<HTMLElement>('[role="columnheader"]');
  if (header === undefined || header === null) return;
  header.dataset.gridFieldKey = options.fieldKey;
  if (options.testId !== undefined) header.dataset.testid = options.testId;
  if (options.accessibleLabel === undefined)
    header.removeAttribute("aria-label");
  else header.setAttribute("aria-label", options.accessibleLabel);
  if (options.title !== undefined) header.title = options.title;
}

/**
 * Marks the library's bottom row as the new row from one of its cells, and
 * names that cell when it is the row's gutter.
 */
function draftMarker<Row>(row: GridDraftRow<Row>, cellName?: string) {
  return {
    ref: (node: HTMLSpanElement | null) => {
      const semanticRow = node?.closest<HTMLElement>('[role="row"]');
      if (semanticRow === undefined || semanticRow === null) return;
      const semanticCell = node?.closest<HTMLElement>('[role="gridcell"]');
      // Draft focus is native editor focus; it is never accepted range membership.
      semanticCell?.setAttribute("aria-selected", "false");
      if (cellName !== undefined)
        semanticCell?.setAttribute("aria-label", cellName);
      semanticRow.dataset.cartularyGridDraftRow = "true";
      semanticRow.dataset.gridPrimaryState = "draft";
      if (row.testId === undefined) {
        semanticRow.removeAttribute("data-testid");
      } else {
        semanticRow.dataset.testid = row.testId;
      }
    },
  };
}

/** A held command's cell is the vendor's selected cell and no selection. */
function markCommandCell(node: HTMLElement | null) {
  node?.closest('[role="gridcell"]')?.setAttribute("aria-selected", "false");
}

function stopVendorNavigationForInteractiveContent(
  event: KeyboardEvent<HTMLSpanElement>,
  allowSemanticRangeAndExit = false,
) {
  if (isInteractiveEditorTarget(event.target)) {
    event.stopPropagation();
    return;
  }
  if (
    event.target !== event.currentTarget &&
    ((event.key.startsWith("Arrow") &&
      !(allowSemanticRangeAndExit && event.shiftKey)) ||
      event.key === "Enter" ||
      (!allowSemanticRangeAndExit && event.key === "Tab"))
  ) {
    event.stopPropagation();
  }
}

function alignmentClass(align: GridColumn<unknown>["align"]) {
  return align === undefined ? undefined : `cartulary-grid-cell-${align}`;
}

function dataCellClass(
  align: GridColumn<unknown>["align"],
  state: GridResolvedSemanticState,
) {
  return [
    "cartulary-grid-data-cell",
    alignmentClass(align),
    gridCellStateClassNames(state),
  ]
    .filter((value) => value !== undefined)
    .join(" ");
}

function markSemanticGutterCell(
  node: HTMLSpanElement | null,
  testId: string | undefined,
) {
  const semanticCell = node?.closest<HTMLElement>('[role="gridcell"]');
  if (semanticCell === undefined || semanticCell === null) return;
  semanticCell.dataset.gridFieldKey = gridRowGutterColumnKey;
  if (testId === undefined) {
    semanticCell.removeAttribute("data-testid");
  } else {
    semanticCell.dataset.testid = testId;
  }
}
