import type { GridEditCommitResult } from "@cartulary/grid-adapter";
import { useCallback, useMemo } from "react";
import { timelineViewSchemaId } from "../../models/workbookSurfaceRegistry";
import type { WorkbookWriteSettlement } from "../../mutations/workbookWriteSettlement";
import {
  cellWriteAwaitsAnalyst,
  type PendingCellWriteFact,
  type PendingReplayUnitInput,
  rejectedCellWrite,
  resubmitsRejectedValue,
  unexplainedRejectionMessage,
} from "../../runtime/pending/workbookPendingQueue";
import {
  type WorkbookCellWriteSource,
  workbookCellWriteShown,
} from "../../runtime/workbookCellWriteProjection";
import { stringifyGridValue } from "../../utils/workbookValueFormat";
import { createTimelineScalarGridCommitAdapter } from "../adapters/createTimelineScalarGridCommitAdapter";
import type { TimelineEditorDraftRegistry } from "../editing/useTimelineEditorDraftRegistry";
import type { LocalConflictState } from "../models/timelineConflictState";
import type {
  TimelineCollectionSaveOptions,
  TimelineMutableRef,
  TimelineRowStoreCommands,
  TimelineScalarSaveOptions,
} from "../models/timelineControllerPorts";
import {
  type CollectionDraftKey,
  type CollectionFieldKey,
  type FocusFieldKey,
  hasCollectionDraft,
  inputFocusKey,
  type RowValues,
  type TimelineScalarEditorSurface,
  timelineScalarBindingForValueKey,
  timelineScalarBindings,
} from "../models/timelineFieldRegistry";
import type { TimelinePendingReplayAdmission } from "../models/timelineMutationDriverPlans";
import {
  planTimelineCollectionMutation,
  planTimelineScalarMutation,
} from "../models/timelineMutationQueueAdmission";
import type { TimelinePendingSavesRefs } from "../models/timelinePendingSaves";
import {
  type TimelineCollectionTarget,
  timelineCollectionTargetRowKey,
  type WorkbookRow,
} from "../models/timelineRowModel";

type ViewportContinuityRequest =
  | { readonly kind: "input"; readonly focusKey: string }
  | { readonly kind: "row-inspect"; readonly recordId: string }
  | { readonly kind: "scroll-only" };

function resolveScalarSaveSnapshot({
  currentValue,
  editorDraftRegistry,
  latestCommittedTimelineRow,
  focusField,
  rowKey,
  rows,
  surface,
  untouched,
}: {
  readonly latestCommittedTimelineRow: (recordId: string) => WorkbookRow | null;
  readonly currentValue: string | undefined;
  readonly editorDraftRegistry: TimelineEditorDraftRegistry;
  readonly focusField: keyof RowValues;
  readonly rowKey: string;
  readonly rows: readonly WorkbookRow[];
  readonly surface: TimelineScalarEditorSurface;
  readonly untouched: boolean;
}) {
  const row =
    rows.find(
      (candidate) =>
        candidate.key === editorDraftRegistry.resolveRowKey(rowKey),
    ) ?? latestCommittedTimelineRow(editorDraftRegistry.resolveRowKey(rowKey));
  if (!row) return null;
  const focusKey = inputFocusKey(row.key, focusField, surface);
  const retained = editorDraftRegistry.draftValueForFocusKey(focusKey);
  // Also capture callers that submit a DOM value without an input notification.
  if (
    !untouched &&
    currentValue !== undefined &&
    currentValue !== retained &&
    (retained !== undefined || currentValue !== row.committedValues[focusField])
  ) {
    editorDraftRegistry.setDraft(
      { rowKey: row.key, field: focusField, surface },
      currentValue,
      row,
    );
  }
  return {
    focusKey,
    row: editorDraftRegistry.authoringRow(
      editorDraftRegistry.materializeRow(row, {
        field: focusField,
        surface,
        value:
          currentValue ?? editorDraftRegistry.draftValueForFocusKey(focusKey),
      }),
      surface,
    ),
  };
}

type RejectedTimelineScalar = {
  readonly message: string;
  /** True while the row still holds the value the rejection refused. */
  readonly resubmitted: boolean;
};

/** The row's scalar fields whose last write replay is halted on. */
function rejectedTimelineScalars(
  row: WorkbookRow,
  facts: ReadonlyMap<string, PendingCellWriteFact>,
): ReadonlyMap<keyof RowValues, RejectedTimelineScalar> {
  const rejected = new Map<keyof RowValues, RejectedTimelineScalar>();
  if (row.recordId === null) return rejected;
  for (const binding of timelineScalarBindings) {
    const fact = rejectedCellWrite(facts, {
      viewSchemaId: timelineViewSchemaId,
      recordId: row.recordId,
      fieldKey: binding.fieldKey,
    });
    if (fact !== null)
      rejected.set(binding.key, {
        message: fact.message ?? unexplainedRejectionMessage,
        resubmitted: resubmitsRejectedValue(fact, {
          value: row.values[binding.key],
        }),
      });
  }
  return rejected;
}

/** The row as a write may author it: without values a rejection refused. */
function withoutRejectedValues(
  row: WorkbookRow,
  rejected: ReadonlyMap<keyof RowValues, RejectedTimelineScalar>,
): WorkbookRow {
  const values = { ...row.values };
  let changed = false;
  for (const [key, rejection] of rejected) {
    if (!rejection.resubmitted) continue;
    values[key] = row.committedValues[key];
    changed = true;
  }
  return changed ? { ...row, values } : row;
}

/**
 * The answer for authoring that was already submitted unchanged: it waits in
 * the queue or was saved, so there is nothing to add, or it was rejected, and
 * the same value is refused for the same reason until it is corrected.
 */
function resubmittedTimelineAuthoring(
  outcome: WorkbookWriteSettlement | undefined,
): GridEditCommitResult {
  return outcome === undefined ||
    outcome.kind === "accepted" ||
    outcome.kind === "superseded"
    ? { kind: "admitted" }
    : outcome;
}

export function useTimelineMutationCommands({
  captureActionBlocksRecord,
  cellWrites,
  beginViewportContinuity,
  clearViewportContinuity,
  clientInstanceId,
  conflictQueueRef,
  editorDraftRegistry,
  enqueuePendingReplayUnit,
  discardUnsavedCellWrite,
  incidentId,
  latestCommittedTimelineRow,
  nextClientTxnId,
  pendingSavesRefs,
  rowsRef,
  rowStoreCommands,
}: {
  readonly captureActionBlocksRecord: (recordId: string) => boolean;
  /** The unsaved write on each cell, which an edit is compared with. */
  readonly cellWrites: Pick<WorkbookCellWriteSource, "surface">;
  readonly beginViewportContinuity: (
    request: ViewportContinuityRequest,
  ) => number;
  readonly clearViewportContinuity: (token: number) => void;
  readonly clientInstanceId: string;
  readonly conflictQueueRef: TimelineMutableRef<
    Record<string, LocalConflictState>
  >;
  readonly editorDraftRegistry: TimelineEditorDraftRegistry;
  /** True when the queue took the unit. */
  readonly enqueuePendingReplayUnit: (
    unit: TimelinePendingReplayAdmission,
    onSettled?: ((outcome: WorkbookWriteSettlement) => void) | undefined,
  ) => boolean;

  /** Drops a cell's value the server rejected or the full queue refused. */
  readonly discardUnsavedCellWrite: (
    recordId: string,
    fieldKey: string,
  ) => boolean;
  readonly incidentId: string;
  readonly latestCommittedTimelineRow: (recordId: string) => WorkbookRow | null;
  readonly nextClientTxnId: () => string;
  readonly pendingSavesRefs: TimelinePendingSavesRefs;
  readonly rowsRef: TimelineMutableRef<WorkbookRow[]>;
  readonly rowStoreCommands: TimelineRowStoreCommands;
}) {
  const { replaceRows } = rowStoreCommands;
  const enqueueAutosaveReplayForPendingMutation = useCallback(
    ({
      clientTxnId,
      continueOnFreshDraft,
      detectAutoResolution,
      mutationSignature,
      payloadIntent,
      rowKey,
      rowSnapshot,
      surface,
      viewportContinuityToken,
      onSettled,
    }: {
      readonly clientTxnId: string;
      readonly continueOnFreshDraft: boolean;
      readonly detectAutoResolution: boolean;
      readonly mutationSignature: string;
      readonly payloadIntent: PendingReplayUnitInput["payloadIntent"];
      readonly rowKey: string;
      readonly rowSnapshot: WorkbookRow;
      readonly surface: TimelineScalarEditorSurface;
      readonly viewportContinuityToken: number | undefined;
      readonly onSettled?:
        | ((outcome: WorkbookWriteSettlement) => void)
        | undefined;
    }): GridEditCommitResult => {
      if (
        rowSnapshot.recordId &&
        captureActionBlocksRecord(rowSnapshot.recordId)
      ) {
        if (viewportContinuityToken !== undefined)
          clearViewportContinuity(viewportContinuityToken);
        return {
          kind: "conflict",
          message:
            "An earlier Timeline action needs to finish or be recovered. Your draft is kept.",
        };
      }
      pendingSavesRefs.pendingSignaturesRef.current.set(
        rowKey,
        mutationSignature,
      );
      const nextRows = rowsRef.current.map((row) =>
        row.key === rowKey
          ? {
              ...row,
              pendingSignature: mutationSignature,
            }
          : row,
      );
      rowsRef.current = nextRows;
      replaceRows(nextRows);

      const admitted = enqueuePendingReplayUnit(
        {
          id: `pending-${clientTxnId}`,
          kind: rowSnapshot.recordId === null ? "create" : "patch",
          source: "autosave",
          incidentId,
          clientInstanceId,
          viewSchemaId: timelineViewSchemaId,
          rowKey,
          recordId: rowSnapshot.recordId,
          surface,
          payloadIntent,
          clientTxnId,
          mutationSignature,
          coalesceKey:
            rowSnapshot.recordId === null
              ? `draft:${rowKey}`
              : `record:${rowSnapshot.recordId}`,
          enqueueOrder: pendingSavesRefs.pendingReplayOrderRef.current,
          operationClass: "hot_path",
          status: "queued",
          rowSnapshot,
          continueOnFreshDraft,
          detectAutoResolution,
          viewportContinuityToken,
        },
        onSettled,
      );
      pendingSavesRefs.pendingReplayOrderRef.current += 1;
      return admitted
        ? { kind: "admitted" }
        : {
            kind: "rejected_mutation",
            message: "This edit could not be queued. It is not saved yet.",
          };
    },
    [
      captureActionBlocksRecord,
      clearViewportContinuity,
      clientInstanceId,
      enqueuePendingReplayUnit,
      incidentId,
      pendingSavesRefs,
      replaceRows,
      rowsRef,
    ],
  );

  // Enter from the creation row departs to the next one, which exists only
  // once this row's create is accepted. The departure waits as a continuity
  // request of its own, because the create it follows was usually admitted
  // while the row was typed, under a request the departing key interrupted.
  const departToNextCreationRow = useCallback(
    (
      rowKey: string,
      field: FocusFieldKey,
      surface: TimelineScalarEditorSurface,
    ) => {
      pendingSavesRefs.freshDraftDepartures.set(rowKey, {
        field,
        viewportContinuityToken: beginViewportContinuity({
          kind: "input",
          focusKey: inputFocusKey(rowKey, field, surface),
        }),
      });
    },
    [beginViewportContinuity, pendingSavesRefs],
  );
  const createQueuedForRow = useCallback(
    (rowKey: string) =>
      pendingSavesRefs.pendingQueueRef.current.model
        .snapshot()
        .units.some((unit) => unit.rowKey === rowKey && unit.kind === "create"),
    [pendingSavesRefs],
  );

  // The analyst answered a write the server rejected or the full queue
  // refused, by a correction or by discarding it: its value leaves the queue.
  const discardUnsavedWrite = useCallback(
    (rowKey: string, fieldKey: string) => {
      const resolvedKey = editorDraftRegistry.resolveRowKey(rowKey);
      const recordId =
        rowsRef.current.find((row) => row.key === resolvedKey)?.recordId ??
        latestCommittedTimelineRow(resolvedKey)?.recordId ??
        null;
      if (
        recordId !== null &&
        cellWriteAwaitsAnalyst(
          pendingSavesRefs.pendingQueueRef.current.model.cellWriteFacts(),
          { viewSchemaId: timelineViewSchemaId, recordId, fieldKey },
        )
      )
        discardUnsavedCellWrite(recordId, fieldKey);
    },
    [
      editorDraftRegistry,
      latestCommittedTimelineRow,
      pendingSavesRefs,
      rowsRef,
      discardUnsavedCellWrite,
    ],
  );

  /**
   * The value that a write on its way stores in the edited cell. The cell
   * shows it, so an edit that returns to the saved value is a change, and one
   * that returns to this value is none. A rejected or refused value is on its
   * way nowhere.
   */
  const waitingTimelineScalar = useCallback(
    (
      row: WorkbookRow,
      focusField: keyof RowValues,
      surface: TimelineScalarEditorSurface,
    ): Partial<RowValues> => {
      if (surface !== "grid" || row.recordId === null) return {};
      const cell = {
        viewSchemaId: timelineViewSchemaId,
        recordId: row.recordId,
        fieldKey: timelineScalarBindingForValueKey(focusField).fieldKey,
      };
      const shown = cellWriteAwaitsAnalyst(
        pendingSavesRefs.pendingQueueRef.current.model.cellWriteFacts(),
        cell,
      )
        ? null
        : workbookCellWriteShown(
            cellWrites.surface(timelineViewSchemaId)(
              cell.recordId,
              cell.fieldKey,
            ),
          );
      return shown === null
        ? {}
        : { [focusField]: stringifyGridValue(shown.value) };
    },
    [cellWrites, pendingSavesRefs],
  );

  // Answers at once: the queue took the write, or the reason it did not. The
  // server's later answer reaches the cell through the runtime's projection.
  const queueScalarSave = useCallback(
    (
      rowKey: string,
      focusField: keyof RowValues,
      options: TimelineScalarSaveOptions,
      currentValue?: string,
    ): GridEditCommitResult => {
      const untouched = options.untouched === true;
      const resolved = resolveScalarSaveSnapshot({
        currentValue,
        editorDraftRegistry,
        latestCommittedTimelineRow,
        focusField,
        rowKey,
        rows: rowsRef.current,
        surface: options.surface,
        untouched,
      });
      if (resolved === null)
        return {
          kind: "stale_target",
          message: "The timeline row is no longer available.",
        };
      const { focusKey } = resolved;
      const binding = timelineScalarBindingForValueKey(focusField);
      // A rejected value is never sent again. At its own cell the same value
      // is refused until it is corrected or discarded; a write to another
      // field of the row leaves it out.
      const rejected = rejectedTimelineScalars(
        resolved.row,
        pendingSavesRefs.pendingQueueRef.current.model.cellWriteFacts(),
      );
      const focusRejection = rejected.get(focusField);
      if (focusRejection?.resubmitted)
        return {
          kind: "validation_error",
          message: focusRejection.message,
        };
      const authored = withoutRejectedValues(resolved.row, rejected);
      const snapshot = untouched
        ? {
            ...authored,
            values: {
              ...authored.values,
              [focusField]: authored.committedValues[focusField],
            },
          }
        : authored;
      const effectiveRowKey = snapshot.key;
      // A creation row's write is usually admitted while it is typed, so the
      // row's latest authoring, not the call that admitted the write, says
      // where its accepted create leaves focus.
      pendingSavesRefs.freshDraftDepartures.delete(effectiveRowKey);
      const departsToNextCreationRow =
        snapshot.recordId === null && options.departsToNextCreationRow === true;
      const capturedRevisions = editorDraftRegistry.captureRow(
        effectiveRowKey,
        options.surface,
        snapshot.recordId === null
          ? undefined
          : new Set([
              binding.fieldKey,
              ...timelineScalarBindings
                .filter(
                  (binding) =>
                    snapshot.values[binding.key] !==
                    snapshot.committedValues[binding.key],
                )
                .map((binding) => binding.fieldKey),
            ]),
      );
      const revisions = JSON.stringify([...capturedRevisions]);
      const settlementKey = JSON.stringify([effectiveRowKey, options.surface]);
      const prior = pendingSavesRefs.scalarCommits.get(settlementKey);
      if (prior?.revisions === revisions) {
        if (departsToNextCreationRow && prior.outcome === undefined)
          departToNextCreationRow(effectiveRowKey, focusField, options.surface);
        return resubmittedTimelineAuthoring(prior.outcome);
      }
      const clientTxnId = nextClientTxnId();
      const admission = planTimelineScalarMutation({
        allowZeroFieldCreate:
          options.allowZeroFieldCreate === true ||
          (snapshot.recordId === null && createQueuedForRow(effectiveRowKey)),
        clientTxnId,
        hasConflict:
          snapshot.recordId !== null &&
          conflictQueueRef.current[
            `${snapshot.recordId}:${binding.fieldKey}`
          ] !== undefined,
        row: snapshot,
        waiting: untouched
          ? {}
          : waitingTimelineScalar(snapshot, focusField, options.surface),
      });
      if (admission.kind !== "admit") {
        if (
          admission.kind === "accepted_no_change" &&
          capturedRevisions.get(focusKey) ===
            editorDraftRegistry.revisionForFocusKey(focusKey)
        ) {
          editorDraftRegistry.deleteDraftForFocusKey(focusKey);
        }
        // Restoring the saved value discards the rejected or refused one.
        if (admission.kind === "accepted_no_change" && !untouched)
          discardUnsavedWrite(effectiveRowKey, binding.fieldKey);
        return admission.kind === "rejected"
          ? admission.outcome
          : { kind: "admitted" };
      }
      const commit: NonNullable<
        ReturnType<typeof pendingSavesRefs.scalarCommits.get>
      > = { revisions };
      pendingSavesRefs.scalarCommits.set(settlementKey, commit);
      const viewportContinuityToken = beginViewportContinuity(
        departsToNextCreationRow ||
          (snapshot.recordId === null &&
            editorDraftRegistry.inputElementForFocusKey(focusKey) ===
              document.activeElement)
          ? {
              kind: "input",
              focusKey: inputFocusKey(
                effectiveRowKey,
                focusField,
                options.surface,
              ),
            }
          : {
              kind: "scroll-only",
            },
      );
      const result = enqueueAutosaveReplayForPendingMutation({
        clientTxnId,
        continueOnFreshDraft: options.continueOnFreshDraft,
        detectAutoResolution: false,
        // Operation identity survives equal-text gestures; retries still use
        // the captured request and transaction owned by the existing driver.
        mutationSignature: JSON.stringify([
          admission.mutationSignature,
          clientTxnId,
        ]),
        payloadIntent: admission.payloadIntent,
        rowKey: effectiveRowKey,
        surface: options.surface,
        rowSnapshot: snapshot,
        viewportContinuityToken,
        onSettled: (outcome) => {
          commit.outcome = outcome;
        },
      });
      // No operation was admitted: a later explicit gesture can retry this
      // authoring revision after the admission restriction is resolved.
      if (
        result.kind !== "admitted" &&
        pendingSavesRefs.scalarCommits.get(settlementKey) === commit
      )
        pendingSavesRefs.scalarCommits.delete(settlementKey);
      if (result.kind === "admitted" && departsToNextCreationRow)
        pendingSavesRefs.freshDraftDepartures.set(effectiveRowKey, {
          field: focusField,
          viewportContinuityToken,
        });
      // The correction is admitted, so the rejected value it replaces leaves
      // the halted write and replay resumes.
      if (result.kind === "admitted")
        discardUnsavedWrite(effectiveRowKey, binding.fieldKey);
      return result;
    },
    [
      discardUnsavedWrite,
      beginViewportContinuity,
      conflictQueueRef,
      createQueuedForRow,
      departToNextCreationRow,
      editorDraftRegistry,
      enqueueAutosaveReplayForPendingMutation,
      latestCommittedTimelineRow,
      nextClientTxnId,
      pendingSavesRefs,
      rowsRef,
      waitingTimelineScalar,
    ],
  );

  const commitScalarGridEdit = useMemo(
    () => createTimelineScalarGridCommitAdapter(queueScalarSave),
    [queueScalarSave],
  );

  // Cancelling a cell's editor discards its draft, and with it a value that
  // was rejected or refused for that cell.
  const discardScalarGridEdit = useCallback(
    (rowKey: string, focusField: keyof RowValues) => {
      editorDraftRegistry.deleteDraft({
        field: focusField,
        rowKey,
        surface: "grid",
      });
      discardUnsavedWrite(
        rowKey,
        timelineScalarBindingForValueKey(focusField).fieldKey,
      );
    },
    [discardUnsavedWrite, editorDraftRegistry],
  );

  const queueCollectionSave = useCallback(
    (
      target: TimelineCollectionTarget,
      fieldKey: CollectionFieldKey,
      focusField: CollectionDraftKey,
      draftValueOverride?: string,
      options: TimelineCollectionSaveOptions = {},
    ): GridEditCommitResult => {
      const { surface } = target;
      const rowKey = timelineCollectionTargetRowKey(target);
      const callerDeparts = options.callerDeparts === true;
      const focusKey = inputFocusKey(
        editorDraftRegistry.resolveRowKey(rowKey),
        focusField,
        surface,
      );
      const rowSnapshot = rowsRef.current.find(
        (candidate) =>
          candidate.key === editorDraftRegistry.resolveRowKey(rowKey),
      );
      if (!rowSnapshot)
        return {
          kind: "stale_target",
          message: "The timeline row is no longer available.",
        };
      // As for a scalar: the row's latest authoring says where its accepted
      // create leaves focus.
      pendingSavesRefs.freshDraftDepartures.delete(rowSnapshot.key);
      const departsToNextCreationRow =
        rowSnapshot.recordId === null &&
        options.departsToNextCreationRow === true;
      // This call adds no write; the row's create may already be queued.
      const departWithoutWrite = () => {
        if (departsToNextCreationRow && createQueuedForRow(rowSnapshot.key))
          departToNextCreationRow(rowSnapshot.key, focusField, surface);
      };
      const draftValue =
        draftValueOverride ??
        editorDraftRegistry.draftValueForFocusKey(focusKey) ??
        (surface === "grid" ? rowSnapshot.collectionDrafts[focusField] : "");
      const prior = pendingSavesRefs.collectionCommits.get(focusKey);
      const currentRevision = editorDraftRegistry.revisionForFocusKey(focusKey);
      if (
        prior &&
        prior.value === draftValue &&
        (prior.revision === currentRevision || currentRevision === 0)
      ) {
        if (prior.outcome === undefined) departWithoutWrite();
        return resubmittedTimelineAuthoring(prior.outcome);
      }
      if (!hasCollectionDraft(fieldKey, draftValue)) {
        departWithoutWrite();
        return { kind: "admitted" };
      }
      // Capture legacy/recordless callers at the same runtime-owned boundary.
      editorDraftRegistry.setDraft(
        { rowKey: rowSnapshot.key, field: focusField, surface },
        draftValue,
      );
      const commit: NonNullable<
        ReturnType<typeof pendingSavesRefs.collectionCommits.get>
      > = {
        revision: editorDraftRegistry.revisionForFocusKey(focusKey),
        value: draftValue,
      };
      pendingSavesRefs.collectionCommits.set(focusKey, commit);
      const snapshot =
        rowSnapshot.recordId === null
          ? rowSnapshot
          : (latestCommittedTimelineRow(rowSnapshot.recordId) ?? rowSnapshot);
      const collectionSnapshot =
        draftValueOverride === undefined
          ? snapshot
          : {
              ...snapshot,
              collectionDrafts: {
                ...snapshot.collectionDrafts,
                [focusField]: draftValue,
              },
            };
      const materialized = editorDraftRegistry.materializeRow(
        collectionSnapshot,
        { surface },
      );
      const effectiveSnapshot =
        snapshot.recordId === null
          ? materialized
          : { ...materialized, values: { ...snapshot.committedValues } };
      const clientTxnId = nextClientTxnId();
      const admission = planTimelineCollectionMutation({
        clientTxnId,
        draftValue,
        effectiveRow: effectiveSnapshot,
        fieldKey,
      });
      if (admission.kind !== "admit") {
        if (admission.kind === "rejected") {
          pendingSavesRefs.collectionCommits.delete(focusKey);
          return admission.outcome;
        }
        commit.outcome = { kind: "accepted" };
        departWithoutWrite();
        return { kind: "admitted" };
      }
      if (snapshot.recordId === null)
        editorDraftRegistry.beginCapture(snapshot.key);
      // A caller that departs owns its destination. Starting a second
      // restoration here would race that destination after acceptance. The
      // one destination that waits for acceptance is the next creation row.
      const viewportContinuityToken = departsToNextCreationRow
        ? beginViewportContinuity({ kind: "input", focusKey })
        : !callerDeparts
          ? beginViewportContinuity(
              snapshot.recordId === null
                ? { kind: "scroll-only" }
                : { kind: "row-inspect", recordId: snapshot.recordId },
            )
          : undefined;
      const result = enqueueAutosaveReplayForPendingMutation({
        clientTxnId,
        continueOnFreshDraft: !callerDeparts && snapshot.recordId === null,
        detectAutoResolution: true,
        mutationSignature: JSON.stringify([
          admission.mutationSignature,
          focusKey,
          commit.revision,
        ]),
        payloadIntent: admission.payloadIntent,
        rowKey: effectiveSnapshot.key,
        onSettled: (outcome) => {
          commit.outcome = outcome;
        },
        surface,
        rowSnapshot: effectiveSnapshot,
        viewportContinuityToken,
      });
      if (
        result.kind !== "admitted" &&
        pendingSavesRefs.collectionCommits.get(focusKey) === commit
      )
        pendingSavesRefs.collectionCommits.delete(focusKey);
      // A new action on the cell replaces the one its rejection refused.
      if (result.kind === "admitted")
        discardUnsavedWrite(effectiveSnapshot.key, fieldKey);
      if (
        result.kind === "admitted" &&
        departsToNextCreationRow &&
        viewportContinuityToken !== undefined
      )
        pendingSavesRefs.freshDraftDepartures.set(effectiveSnapshot.key, {
          field: focusField,
          viewportContinuityToken,
        });
      return result;
    },
    [
      discardUnsavedWrite,
      beginViewportContinuity,
      createQueuedForRow,
      departToNextCreationRow,
      editorDraftRegistry,
      enqueueAutosaveReplayForPendingMutation,
      latestCommittedTimelineRow,
      nextClientTxnId,
      pendingSavesRefs,
      rowsRef,
    ],
  );

  return {
    commands: {
      commitScalarGridEdit,
      discardScalarGridEdit,
      discardUnsavedWrite,
      queueCollectionSave,
      queueScalarSave,
    },
  };
}
