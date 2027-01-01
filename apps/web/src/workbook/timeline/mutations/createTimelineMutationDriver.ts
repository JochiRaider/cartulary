import type { SheetRef } from "../../../shared/sheetRef";
import { timelineViewSchemaId } from "../../models/workbookSurfaceRegistry";
import { authorityDenialReport } from "../../mutations/workbookMutationAuthority";
import type { TimelineMutationIdentityPort } from "../../mutations/workbookMutationCommandPorts";
import type {
  WorkbookOperationFailure,
  WorkbookOperationOutcome,
} from "../../mutations/workbookOperationOutcome";
import type { WorkbookWriteSettlement } from "../../mutations/workbookWriteSettlement";
import type { WorkbookPendingMutationAccepted } from "../../ports/WorkbookPendingMutationPort";
import {
  type PendingReplaySettlement,
  type PendingReplayUnitInput,
  type PendingReplayUnitState,
  pendingCellWriteKey,
} from "../../runtime/pending/workbookPendingQueue";
import type { WorkbookMutationOwnerEnvelope } from "../../runtime/WorkbookMutationDriverRegistry";
import type { WorkbookMutationRuntime } from "../../runtime/WorkbookMutationRuntime";
import type {
  WorkbookBatchAttempt,
  WorkbookBatchReceipt,
} from "../../runtime/workbookBatchOperation";
import { workbookPendingMutationFailureResult } from "../../runtime/workbookPendingMutationSettlement";
import {
  refreshBlocksWorkbookPendingUnit,
  type WorkbookPendingQueueRuntime,
} from "../../runtime/workbookPendingReplayRuntime";
import { stringifyGridValue } from "../../utils/workbookValueFormat";
import type {
  TimelineReplayContext,
  TimelineRowStoreCommands,
} from "../models/timelineControllerPorts";
import {
  type FocusFieldKey,
  inputFocusKey,
  type RowValues,
  type TimelineScalarEditorSurface,
  timelineCollectionBindings,
  timelineScalarBindingForField,
  timelineScalarBindings,
  timelineScalarEditorSurfaces,
} from "../models/timelineFieldRegistry";
import {
  planTimelineAcceptedProjection,
  planTimelineConflictPlace,
  planTimelineDiscard,
  planTimelineRejectedSettlement,
  planTimelineReplayAdmission,
  type TimelinePendingReplayAdmission,
  type TimelineReplayAdmissionPlan,
} from "../models/timelineMutationDriverPlans";
import {
  buildCreatePayload,
  buildFollowOnCapturePatch,
} from "../models/timelineMutationIntents";
import type {
  TimelineFreshDraftDeparture,
  TimelinePendingSavesRefs,
} from "../models/timelinePendingSaves";
import {
  normalizeTimelineFullRow,
  rowFromApi,
  type WorkbookRow,
} from "../models/timelineRowModel";

type TimelineMutableRef<T> = {
  current: T;
};

type TimelineConflictSettlement = Extract<
  PendingReplaySettlement,
  { readonly outcome: "same_field_conflict" }
>;

function settlementForFailure(
  failure: WorkbookOperationFailure,
): WorkbookWriteSettlement {
  const message = failure.message;
  if (failure.kind === "validation") {
    return { kind: "validation_error", message };
  }
  if (failure.kind === "stale_target") {
    return { kind: "stale_target", message };
  }
  if (failure.kind === "same_field_conflict") {
    return { kind: "conflict", message };
  }
  return { kind: "rejected_mutation", message };
}

function currentTimelineReplayRow(
  unit: PendingReplayUnitState | null,
  rows: readonly WorkbookRow[],
  latestCommittedTimelineRow: (recordId: string) => WorkbookRow | null,
): WorkbookRow | undefined {
  if (unit === null) return undefined;
  if (unit.recordId === null) {
    return rows.find((row) => row.key === unit.rowKey);
  }
  return (
    latestCommittedTimelineRow(unit.recordId) ??
    rows.find((row) => row.recordId === unit.recordId)
  );
}

export type TimelineMutationDriverPorts = {
  readonly batchAuthoring: (work: () => void) => void;
  readonly acceptEditorPredecessor: (
    row: WorkbookRow,
    fields: readonly string[],
    previousValues?: RowValues,
  ) => void;
  readonly applyAcceptedRowMutation: (
    rowKey: string,
    accepted: WorkbookPendingMutationAccepted,
    options?: {
      continueOnFreshDraft?: boolean;
      freshDraftDeparture?: TimelineFreshDraftDeparture;
      detectAutoResolution?: boolean;
      previousRow?: WorkbookRow;
      operationId?: string;
      viewportContinuityToken?: number;
    },
  ) => WorkbookRow;
  readonly settleEditorRevisions: (
    rowKey: string,
    revisions: ReadonlyMap<string, number>,
  ) => void;
  readonly captureEditorDrafts: (
    rowKey: string,
    surface: TimelineScalarEditorSurface,
    fields?: ReadonlySet<string>,
  ) => ReadonlyMap<string, number>;
  readonly clearViewportContinuity: (token: number) => void;
  readonly conflictQueueRef: TimelineMutableRef<Record<string, unknown>>;
  readonly registerMutationConflict: (
    conflict: Extract<
      WorkbookOperationFailure,
      { readonly kind: "same_field_conflict" }
    >["conflict"],
    rowKey: string,
    focusField: FocusFieldKey,
    surface: TimelineScalarEditorSurface,
    refresh: () => Promise<WorkbookOperationOutcome<unknown>>,
    originSheetRef: SheetRef,
    draftRevisions?: ReadonlyMap<string, number>,
  ) => boolean;
  readonly latestCommittedTimelineRow: (recordId: string) => WorkbookRow | null;
  readonly loadRows: (options: {
    readonly showLoading: boolean;
  }) => Promise<void>;
  readonly mutationCommands: TimelineMutationIdentityPort;
  readonly mutationRuntime: WorkbookMutationRuntime;
  readonly sheetRef: SheetRef;
  readonly pendingSavesRefs: TimelinePendingSavesRefs;
  readonly postMutationQueryRefreshRequired: boolean;
  readonly publishPendingQueueState: () => void;
  readonly recordWorkbookTiming: (
    name: string,
    details?: Record<string, unknown>,
  ) => void;
  readonly rowsRef: TimelineMutableRef<WorkbookRow[]>;
  readonly setRefreshError: (message: string | null) => void;
  readonly setMutationError: (message: string | null) => void;
  readonly rowStoreCommands: TimelineRowStoreCommands;
  readonly readCurrentRow?: (
    unit: PendingReplayUnitState,
  ) => WorkbookRow | null | Promise<WorkbookRow | null>;
  readonly beginDispatch?: () => () => void;
};

/** Owns queue admission, immutable dispatch and settlement independently of presentation. */
export function createTimelineMutationDriver(
  ports: TimelineMutationDriverPorts,
) {
  const {
    applyAcceptedRowMutation,
    settleEditorRevisions,
    clearViewportContinuity: clearMountedViewportContinuity,
    conflictQueueRef,
    registerMutationConflict,
    latestCommittedTimelineRow,
    mutationCommands,
    mutationRuntime,
    pendingSavesRefs,
    publishPendingQueueState,
    recordWorkbookTiming,
    rowsRef,
    setRefreshError,
    setMutationError,
    rowStoreCommands,
  } = ports;
  const clearViewportContinuity = (token: number | undefined) => {
    if (token !== undefined) clearMountedViewportContinuity(token);
  };
  const { replaceRows } = rowStoreCommands;
  const contextByUnitId = pendingSavesRefs.replayContextByUnitId;
  const completionCallbacksRef = {
    current: new Map<
      string,
      Array<{
        run: (outcome: WorkbookWriteSettlement) => void;
        values: Partial<RowValues>;
        superseded: boolean;
      }>
    >(),
  };
  const settleCompletionCallbacks = (
    unitId: string,
    outcome: WorkbookWriteSettlement,
  ) => {
    const callbacks = completionCallbacksRef.current.get(unitId) ?? [];
    completionCallbacksRef.current.delete(unitId);
    for (const callback of callbacks)
      callback.run(
        outcome.kind === "accepted" && callback.superseded
          ? {
              kind: "superseded",
              message: "A newer edit replaced this one before it was sent.",
            }
          : outcome,
      );
  };
  const clearPendingSignatureForUnit = (unit: {
    readonly rowKey: string;
    readonly mutationSignature?: string;
  }) => {
    if (unit.mutationSignature === undefined) {
      return;
    }
    if (
      pendingSavesRefs.pendingSignaturesRef.current.get(unit.rowKey) ===
      unit.mutationSignature
    ) {
      pendingSavesRefs.pendingSignaturesRef.current.delete(unit.rowKey);
    }
    const nextRows = rowsRef.current.map((row) =>
      row.key === unit.rowKey && row.pendingSignature === unit.mutationSignature
        ? { ...row, pendingSignature: null }
        : row,
    );
    rowsRef.current = nextRows;
    replaceRows(nextRows);
  };

  const schedulePendingReplayRetry = () => {
    mutationRuntime.scheduleRetry(1000);
  };

  const requestPendingReplay = (reason: string) => {
    const pending = pendingSavesRefs.pendingQueueRef.current;
    const snapshot = pending.model.snapshot();
    const candidate = pending.model.peekNextQueued();
    const readyForImmediateDrain =
      !snapshot.authPaused &&
      snapshot.halted === null &&
      snapshot.sameFieldConflicts.length === 0 &&
      candidate !== null &&
      !refreshBlocksWorkbookPendingUnit(pending, candidate.unit) &&
      Object.keys(conflictQueueRef.current).length === 0 &&
      snapshot.inFlightCount === 0 &&
      snapshot.queuedCount > 0;
    if (readyForImmediateDrain) {
      recordWorkbookTiming("pending_replay_drain_immediate", { reason });
    }
    mutationRuntime.requestDrain();
  };

  /** Returns whether the queue took the unit; admission is decided here. */
  const enqueuePendingReplayUnit = (
    unit: TimelinePendingReplayAdmission,
    onSettled?: ((outcome: WorkbookWriteSettlement) => void) | undefined,
  ): boolean => {
    const pending = pendingSavesRefs.pendingQueueRef.current;
    const {
      surface,
      rowSnapshot,
      continueOnFreshDraft,
      detectAutoResolution,
      viewportContinuityToken,
      ...input
    } = unit;
    const predecessor =
      input.kind === "create"
        ? pending.model
            .snapshot()
            .units.find(
              (candidate) =>
                candidate.kind === "create" &&
                candidate.rowKey === input.rowKey,
            )
        : undefined;
    const meta: TimelineReplayContext = {
      ...(predecessor ? { capturePredecessor: predecessor.id } : {}),
      draftRevisions: ports.captureEditorDrafts(
        input.rowKey,
        surface,
        input.kind === "create"
          ? undefined
          : new Set(
              (
                (input.payloadIntent.changes ?? []) as readonly {
                  field_key: string;
                }[]
              ).map((change) => change.field_key),
            ),
      ),
      sheetRef: ports.sheetRef,
      rowSnapshot,
      continueOnFreshDraft,
      detectAutoResolution,
      viewportContinuityToken,
    };
    const pendingInput: PendingReplayUnitInput = {
      ...input,
      presentationHint: { ...input.presentationHint, sheetRef: ports.sheetRef },
    };
    const admission = pending.model.admit(pendingInput);
    if (admission.status === "duplicate") {
      if (onSettled !== undefined) {
        const callbacks =
          completionCallbacksRef.current.get(admission.unit.id) ?? [];
        callbacks.push({ run: onSettled, values: {}, superseded: false });
        completionCallbacksRef.current.set(admission.unit.id, callbacks);
      }
      clearViewportContinuity(unit.viewportContinuityToken);
      publishPendingQueueState();
      return true;
    }
    if (admission.status === "refused") {
      clearPendingSignatureForUnit(unit);
      clearViewportContinuity(unit.viewportContinuityToken);
      publishPendingQueueState();
      return false;
    }

    const previous = contextByUnitId.get(admission.unit.id);
    const callbacks =
      completionCallbacksRef.current.get(admission.unit.id) ?? [];
    if (admission.status === "coalesced" && previous) {
      const values = { ...meta.rowSnapshot.values };
      const baselines = { ...meta.rowSnapshot.committedValues };
      for (const binding of timelineScalarBindings) {
        const changed = timelineScalarEditorSurfaces.some((surface) =>
          meta.draftRevisions.has(
            inputFocusKey(input.rowKey, binding.key, surface),
          ),
        );
        if (!changed) {
          values[binding.key] = previous.rowSnapshot.values[binding.key];
          baselines[binding.key] =
            previous.rowSnapshot.committedValues[binding.key];
        } else {
          for (const callback of callbacks)
            if (
              callback.values[binding.key] !== undefined &&
              callback.values[binding.key] !== rowSnapshot.values[binding.key]
            )
              callback.superseded = true;
        }
      }
      meta.rowSnapshot = {
        ...meta.rowSnapshot,
        values,
        committedValues: baselines,
      };
      const incoming = meta.draftRevisions;
      const overwritten = new Set(
        [...incoming.keys()].map((key) => key.split(":")[1]),
      );
      meta.draftRevisions = new Map([
        ...[...previous.draftRevisions].filter(
          ([key]) => !overwritten.has(key.split(":")[1]),
        ),
        ...incoming,
      ]);
      if (previous.capturePredecessor)
        meta.capturePredecessor = previous.capturePredecessor;
      else delete meta.capturePredecessor;
    }
    if (onSettled !== undefined) {
      const values: Partial<RowValues> = {};
      for (const binding of timelineScalarBindings)
        if (
          rowSnapshot.values[binding.key] !==
          rowSnapshot.committedValues[binding.key]
        )
          values[binding.key] = rowSnapshot.values[binding.key];
      callbacks.push({ run: onSettled, values, superseded: false });
      completionCallbacksRef.current.set(admission.unit.id, callbacks);
    }

    contextByUnitId.set(admission.unit.id, meta);
    mutationRuntime.claimMutationUnit(admission.unit.id, {
      kind: "timeline_row",
      viewSchemaId: admission.unit.viewSchemaId,
    });
    pendingSavesRefs.pendingSignaturesRef.current.set(
      admission.unit.rowKey,
      admission.unit.mutationSignature,
    );
    recordWorkbookTiming("pending_unit_admitted", {
      clientTxnId: admission.unit.clientTxnId,
      kind: admission.unit.kind,
      rowKey: admission.unit.rowKey,
    });
    publishPendingQueueState();
    requestPendingReplay(
      admission.status === "coalesced" ? "coalesced_unit" : "admitted_unit",
    );
    return true;
  };

  const retryBlockedEdit = (unitId: string): boolean => {
    const pending = pendingSavesRefs.pendingQueueRef.current;
    let replacementClientTxnId: string;
    try {
      replacementClientTxnId = mutationCommands.createConflictRecoveryId();
    } catch (error) {
      setMutationError(
        error instanceof Error
          ? error.message
          : "A secure request could not be created. Nothing was sent.",
      );
      publishPendingQueueState();
      return false;
    }
    const recovery = pending.model.retryHaltedWithNewClientTxnId(
      unitId,
      replacementClientTxnId,
    );
    if (!recovery.recovered) {
      publishPendingQueueState();
      return false;
    }
    setMutationError(null);
    publishPendingQueueState();
    requestPendingReplay("client_transaction_conflict_retried");
    return true;
  };

  const discardBlockedEdit = (unitId: string): boolean => {
    const pending = pendingSavesRefs.pendingQueueRef.current;
    const recovery = pending.model.discardHaltedUnit(unitId);
    const meta = recovery.recovered
      ? contextByUnitId.get(recovery.unit.id)
      : undefined;
    const plan = planTimelineDiscard({
      hasMetadata: meta !== undefined,
      recovered: recovery.recovered,
    });
    if (plan.kind === "refused" || !recovery.recovered) {
      publishPendingQueueState();
      return false;
    }
    if (meta) settleEditorRevisions(recovery.unit.rowKey, meta.draftRevisions);
    contextByUnitId.delete(recovery.unit.id);
    mutationRuntime.releaseMutationUnit(recovery.unit.id);
    clearPendingSignatureForUnit(recovery.unit);
    if (plan.clearViewportContinuity && meta !== undefined) {
      clearViewportContinuity(meta.viewportContinuityToken);
    }
    settleCompletionCallbacks(recovery.unit.id, {
      kind: "rejected_mutation",
      message: "The blocked edit was discarded.",
    });
    setMutationError(null);
    publishPendingQueueState();
    requestPendingReplay("blocked_edit_discarded");
    return true;
  };

  /**
   * Drops a cell's value that the full queue refused or the server rejected:
   * its analyst corrected or discarded it at the cell. A rejected value leaves
   * the halted unit, whose other fields, if any, go on under a new request
   * identity.
   */
  const discardUnsavedCellWrite = (
    recordId: string,
    fieldKey: string,
  ): boolean => {
    const pending = pendingSavesRefs.pendingQueueRef.current;
    const cell = { viewSchemaId: timelineViewSchemaId, recordId, fieldKey };
    const refused = pending.model.discardRefusedWrite(cell);
    if (refused) publishPendingQueueState();
    let replacementClientTxnId: string;
    try {
      replacementClientTxnId = mutationCommands.createConflictRecoveryId();
    } catch {
      return refused;
    }
    const withdrawal = pending.model.withdrawRejectedChange(
      cell,
      replacementClientTxnId,
    );
    if (!withdrawal.withdrawn) return refused;
    const { remaining, unit } = withdrawal;
    const meta = contextByUnitId.get(unit.id);
    if (remaining === null) {
      contextByUnitId.delete(unit.id);
      mutationRuntime.releaseMutationUnit(unit.id);
      clearPendingSignatureForUnit(unit);
      if (meta) clearViewportContinuity(meta.viewportContinuityToken);
    } else {
      const signatures = pendingSavesRefs.pendingSignaturesRef.current;
      if (signatures.get(unit.rowKey) === unit.mutationSignature)
        signatures.set(unit.rowKey, remaining.mutationSignature);
      const nextRows = rowsRef.current.map((row) =>
        row.key === unit.rowKey &&
        row.pendingSignature === unit.mutationSignature
          ? { ...row, pendingSignature: remaining.mutationSignature }
          : row,
      );
      rowsRef.current = nextRows;
      replaceRows(nextRows);
      const binding = timelineScalarBindings.find(
        (candidate) => candidate.fieldKey === fieldKey,
      );
      // The unit no longer authors the withdrawn field.
      if (meta && binding)
        contextByUnitId.set(unit.id, {
          ...meta,
          rowSnapshot: {
            ...meta.rowSnapshot,
            values: {
              ...meta.rowSnapshot.values,
              [binding.key]: meta.rowSnapshot.committedValues[binding.key],
            },
          },
        });
    }
    if (!withdrawal.halted) setMutationError(null);
    publishPendingQueueState();
    requestPendingReplay("rejected_cell_write_withdrawn");
    return true;
  };

  const rejectMissingMetadata = (
    pending: WorkbookPendingQueueRuntime,
    unit: PendingReplayUnitState,
  ) => {
    const dispatch = pending.model.markDispatched(unit.id);
    if (dispatch !== null) {
      pending.model.settleDispatched({
        ok: false,
        status: 0,
        error: {
          code: "pending_runtime_metadata_missing",
          message: "Queued edit metadata is missing.",
        },
      });
    }
    publishPendingQueueState();
    settleCompletionCallbacks(unit.id, {
      kind: "rejected_mutation",
      message: "Queued edit metadata is missing.",
    });
  };

  const handleNonDispatchAdmission = (
    plan: Exclude<TimelineReplayAdmissionPlan, { readonly kind: "dispatch" }>,
    pending: WorkbookPendingQueueRuntime,
    unit: PendingReplayUnitState | null,
  ) => {
    if (plan.kind === "idle" || plan.kind === "pause") {
      publishPendingQueueState();
      return;
    }
    if (plan.kind === "reject_missing_metadata") {
      if (unit !== null) rejectMissingMetadata(pending, unit);
      return;
    }
    publishPendingQueueState();
    schedulePendingReplayRetry();
  };

  const refreshTimelineConflict = async (
    unit: PendingReplayUnitState,
    committedRowVersion: number,
  ): Promise<WorkbookOperationOutcome<WorkbookPendingMutationAccepted>> => {
    let clientTxnId: string;
    try {
      clientTxnId = mutationCommands.createConflictRecoveryId();
    } catch (error) {
      return {
        kind: "rejected",
        failure: {
          kind: "validation",
          message:
            error instanceof Error
              ? error.message
              : "A secure request could not be created. Nothing was sent.",
        },
      };
    }
    if (unit.identity.kind !== "patch") {
      return {
        kind: "rejected",
        failure: {
          kind: "validation",
          message: "The change behind this conflict is no longer available.",
        },
      };
    }
    const refreshedUnit: PendingReplayUnitState = {
      ...unit,
      id: `${clientTxnId}:patch`,
      clientTxnId,
      status: "in_flight",
      identity: { ...unit.identity, client_txn_id: clientTxnId },
    };
    try {
      const refreshed = await mutationRuntime.dispatchPendingMutation({
        committedRowVersion,
        unit: refreshedUnit,
      });
      if (refreshed.kind === "rejected") {
        mutationRuntime.resolveSocketClientTxn(clientTxnId);
      }
      return refreshed;
    } catch {
      mutationRuntime.resolveSocketClientTxn(clientTxnId);
      return {
        kind: "rejected",
        failure: {
          kind: "retryable",
          message: "The conflict could not be refreshed.",
        },
      };
    }
  };

  const registerTimelineConflict = (
    settlement: TimelineConflictSettlement,
    conflict: Extract<
      WorkbookOperationFailure,
      { readonly kind: "same_field_conflict" }
    >["conflict"],
    meta: TimelineReplayContext,
    failureMessage: string,
  ) => {
    clearViewportContinuity(meta.viewportContinuityToken);
    settleCompletionCallbacks(settlement.unit.id, {
      kind: "conflict",
      message: failureMessage,
    });
    const place = planTimelineConflictPlace(
      settlement.unit.rowKey,
      conflict.field_key,
      meta.draftRevisions,
    );
    const registered =
      place !== null &&
      registerMutationConflict(
        conflict,
        settlement.unit.rowKey,
        place.focusField,
        place.surface,
        () =>
          refreshTimelineConflict(settlement.unit, conflict.base_row_version),
        meta.sheetRef,
        place.draftRevisions,
      );
    if (!registered) {
      setMutationError(failureMessage);
      publishPendingQueueState();
      return;
    }
    contextByUnitId.delete(settlement.unit.id);
    mutationRuntime.releaseMutationUnit(settlement.unit.id);
    clearPendingSignatureForUnit(settlement.unit);
    publishPendingQueueState();
  };

  const handleRejectedMutation = (
    pending: WorkbookPendingQueueRuntime,
    unit: PendingReplayUnitState,
    meta: TimelineReplayContext,
    failure: WorkbookOperationFailure,
    denied: () => void,
  ) => {
    mutationRuntime.resolveSocketClientTxn(unit.clientTxnId);
    const publicFailure = workbookPendingMutationFailureResult(failure);
    const settlement = pending.model.settleDispatched({
      ok: false,
      status: publicFailure.status,
      error: publicFailure.error,
    });
    const plan = planTimelineRejectedSettlement(settlement, failure);
    if (plan.kind === "request_authorization") {
      // The unit stays queued through reauthentication: nothing has settled.
      publishPendingQueueState();
      denied();
      return;
    }
    if (
      plan.kind === "register_conflict" &&
      settlement.outcome === "same_field_conflict"
    ) {
      registerTimelineConflict(
        settlement,
        plan.conflict,
        meta,
        failure.message,
      );
      return;
    }
    if (plan.kind === "retry") {
      publishPendingQueueState();
      schedulePendingReplayRetry();
      return;
    }
    if (plan.kind !== "halt")
      setMutationError(
        plan.kind === "invalid_settlement" ? plan.message : failure.message,
      );
    // A retryable transaction-identity halt has not settled the logical edit:
    // resolving its Promise now would lose the eventual Retry outcome. Other
    // terminal halts must settle immediately so editing/navigation can recover.
    if (plan.kind !== "halt" || failure.kind !== "client_txn_conflict")
      settleCompletionCallbacks(unit.id, settlementForFailure(failure));
    publishPendingQueueState();
  };

  const handleAcceptedMutation = async (
    pending: WorkbookPendingQueueRuntime,
    unit: PendingReplayUnitState,
    meta: TimelineReplayContext,
    currentRowVersion: number | null | undefined,
    accepted: WorkbookPendingMutationAccepted,
  ) => {
    recordWorkbookTiming("pending_result_apply_start", {
      clientTxnId: unit.clientTxnId,
      kind: unit.kind,
      rowKey: unit.rowKey,
    });
    const plan = planTimelineAcceptedProjection({
      currentRowVersion,
      postMutationQueryRefreshRequired: ports.postMutationQueryRefreshRequired,
      responseRowVersion: accepted.row.row_version,
    });
    const appliedRow = {
      record_id: accepted.row.record_id,
      row_version: accepted.row.row_version,
    };
    ports.acceptEditorPredecessor(
      rowFromApi(accepted.row),
      unit.identity.kind === "patch"
        ? unit.identity.changes.map((change) => change.field_key)
        : timelineScalarBindings.map((binding) => binding.fieldKey),
      meta.rowSnapshot.committedValues,
    );
    if (unit.identity.kind === "patch") {
      const committed = rowFromApi(accepted.row);
      const fields = new Set(
        unit.identity.changes.map((change) => change.field_key),
      );
      for (const [id, context] of contextByUnitId) {
        if (
          id === unit.id ||
          context.rowSnapshot.recordId !== accepted.row.record_id
        )
          continue;
        const values = { ...context.rowSnapshot.committedValues };
        for (const binding of timelineScalarBindings)
          if (
            fields.has(binding.fieldKey) &&
            values[binding.key] ===
              meta.rowSnapshot.committedValues[binding.key]
          )
            values[binding.key] = committed.committedValues[binding.key];
        contextByUnitId.set(id, {
          ...context,
          rowSnapshot: { ...context.rowSnapshot, committedValues: values },
        });
      }
    }
    const freshDraftDeparture = pendingSavesRefs.freshDraftDepartures.get(
      unit.rowKey,
    );
    pendingSavesRefs.freshDraftDepartures.delete(unit.rowKey);

    try {
      ports.batchAuthoring(() => {
        settleEditorRevisions(unit.rowKey, meta.draftRevisions);
        applyAcceptedRowMutation(unit.rowKey, accepted, {
          continueOnFreshDraft:
            meta.continueOnFreshDraft && meta.rowSnapshot.recordId === null,
          ...(freshDraftDeparture === undefined ||
          meta.rowSnapshot.recordId !== null
            ? {}
            : { freshDraftDeparture }),
          detectAutoResolution: meta.detectAutoResolution,
          previousRow: meta.rowSnapshot,
          operationId: unit.clientTxnId,
          ...(meta.viewportContinuityToken === undefined
            ? {}
            : { viewportContinuityToken: meta.viewportContinuityToken }),
        });
      });
    } catch (error) {
      recordWorkbookTiming("pending_result_apply_error", {
        clientTxnId: unit.clientTxnId,
        kind: unit.kind,
        message: error instanceof Error ? error.message : String(error),
        rowKey: unit.rowKey,
      });
      mutationRuntime.retainSurfaceRefreshDebt("cartulary.view.timeline.v2");
      setRefreshError("The edit is saved. The Timeline still needs a refresh.");
    }
    recordWorkbookTiming("pending_result_apply_end", {
      clientTxnId: unit.clientTxnId,
      kind: unit.kind,
      recordId: appliedRow.record_id,
      rowKey: unit.rowKey,
      rowVersion: appliedRow.row_version,
      staleResponseProtected: plan.preserveKnownCommittedRow,
    });
    const followOnCreatePatches: Record<
      string,
      Record<string, unknown> | null
    > = {};
    if (unit.kind === "create") {
      const committed = rowFromApi(accepted.row);
      for (const queued of pending.model.snapshot().units) {
        if (
          queued.id === unit.id ||
          queued.rowKey !== unit.rowKey ||
          queued.kind !== "create"
        )
          continue;
        const context = contextByUnitId.get(queued.id);
        if (context === undefined) continue;
        const payload = buildFollowOnCapturePatch(
          committed,
          meta.rowSnapshot,
          context.rowSnapshot,
          queued.clientTxnId,
          meta.draftRevisions,
          context.draftRevisions,
        );
        followOnCreatePatches[queued.id] = payload;
        contextByUnitId.set(queued.id, {
          ...context,
          rowSnapshot: {
            ...committed,
            values: {
              ...committed.values,
              ...Object.fromEntries(
                timelineScalarBindings
                  .filter((binding) =>
                    timelineScalarEditorSurfaces.some((surface) =>
                      context.draftRevisions.has(
                        inputFocusKey(unit.rowKey, binding.key, surface),
                      ),
                    ),
                  )
                  .map((binding) => [
                    binding.key,
                    context.rowSnapshot.values[binding.key],
                  ]),
              ),
            },
          },
          draftRevisions: new Map(
            [...context.draftRevisions].map(([key, revision]) => [
              committed.key + key.slice(unit.rowKey.length),
              revision,
            ]),
          ),
          continueOnFreshDraft: false,
        });
      }
    }
    const settlement = pending.model.settleDispatched({
      ok: true,
      row: appliedRow,
      change_set_id: accepted.changeSetId,
      followOnCreatePatches,
    });
    if (settlement.outcome === "success") {
      if (unit.kind === "create")
        pendingSavesRefs.pendingSignaturesRef.current.delete(unit.rowKey);
      for (const completed of [
        settlement.unit,
        ...(settlement.acknowledgedFollowOnUnits ?? []),
      ]) {
        const completedContext = contextByUnitId.get(completed.id);
        if (completed.id !== unit.id && completedContext)
          settleEditorRevisions(
            accepted.row.record_id,
            completedContext.draftRevisions,
          );
        contextByUnitId.delete(completed.id);
        mutationRuntime.releaseMutationUnit(completed.id);
        clearPendingSignatureForUnit(completed);
        settleCompletionCallbacks(completed.id, { kind: "accepted" });
      }
    }
    publishPendingQueueState();
    requestPendingReplay("unit_completed");
    if (plan.refreshAfterApply) {
      mutationRuntime.retainSurfaceRefreshDebt("cartulary.view.timeline.v2");
      void mutationRuntime.refreshSurface("cartulary.view.timeline.v2");
    }
  };

  const dispatchTimelineUnit = async (
    pending: WorkbookPendingQueueRuntime,
    unit: PendingReplayUnitState,
    meta: TimelineReplayContext,
    committedRowVersion: number | null,
    currentRowVersion: number | null | undefined,
    currentRow: WorkbookRow | null,
  ) => {
    if (unit.kind === "create" && !pending.model.wasDispatched(unit.id)) {
      if (meta.capturePredecessor) {
        const message =
          "The row was not created. Discard this queued edit to get your draft back.";
        pending.model.haltBeforeDispatch(unit.id, message);
        settleCompletionCallbacks(unit.id, { kind: "stale_target", message });
        publishPendingQueueState();
        return;
      }
      const payload = { ...unit.payloadIntent };
      for (const binding of [
        ...timelineScalarBindings,
        ...timelineCollectionBindings,
      ])
        delete payload[binding.fieldKey];
      Object.assign(
        payload,
        buildCreatePayload(meta.rowSnapshot, unit.clientTxnId, {
          allowZeroFieldCreate: true,
        }),
      );
      pending.model.prepareUnsentCreate(unit.id, payload);
    }
    const dispatch = pending.model.markDispatched(unit.id, (candidate) => {
      const changes =
        candidate.identity.kind === "patch" ? candidate.identity.changes : [];
      const fields = new Set(changes.map((change) => change.field_key));
      const stale =
        currentRow &&
        timelineScalarBindings.some(
          (binding) =>
            fields.has(binding.fieldKey) &&
            meta.rowSnapshot.committedValues[binding.key] !==
              currentRow.committedValues[binding.key],
        );
      if (stale) {
        const message =
          "Review the changed saved value before saving this draft. To edit the draft, discard the queued edit.";
        pending.model.haltBeforeDispatch(unit.id, message);
        settleCompletionCallbacks(unit.id, { kind: "stale_target", message });
        return null;
      }
      return committedRowVersion;
    });
    if (dispatch === null) {
      publishPendingQueueState();
      return;
    }
    publishPendingQueueState();
    const epoch = mutationRuntime.authorizationEpoch;
    const denied = authorityDenialReport(mutationRuntime.ownerAuthority);
    const finishPresentation = ports.beginDispatch?.();
    try {
      let result: WorkbookOperationOutcome<WorkbookPendingMutationAccepted>;
      try {
        recordWorkbookTiming("pending_fetch_start", {
          clientTxnId: dispatch.unit.clientTxnId,
          kind: dispatch.unit.kind,
          rowKey: dispatch.unit.rowKey,
        });
        result = await mutationRuntime.dispatchPendingMutation({
          committedRowVersion:
            dispatch.identity.kind === "patch"
              ? dispatch.identity.base_row_version
              : null,
          unit: dispatch.unit,
        });
      } catch {
        mutationRuntime.resolveSocketClientTxn(dispatch.unit.clientTxnId);
        pending.model.settleDispatched({
          ok: false,
          status: 0,
          error: {
            code: "transport_failure",
            message: "Transport failure",
            retryable: true,
          },
        });
        publishPendingQueueState();
        // Uncertain delivery is still pending. Only an authoritative acknowledgement
        // may close the editor or perform its queued navigation.
        schedulePendingReplayRetry();
        return;
      }
      if (mutationRuntime.retired) return;
      if (
        result.kind === "rejected" &&
        epoch !== mutationRuntime.authorizationEpoch
      ) {
        const paused = pending.model.snapshot().authPaused;
        const failure = workbookPendingMutationFailureResult(result.failure);
        pending.model.settleDispatched({
          ok: false,
          status: failure.status,
          error: failure.error,
        });
        if (!paused) pending.model.resumeAfterAuthRecovery();
        publishPendingQueueState();
        mutationRuntime.requestDrain();
        return;
      }
      if (result.kind === "rejected") {
        handleRejectedMutation(
          pending,
          dispatch.unit,
          meta,
          result.failure,
          denied,
        );
        return;
      }
      await handleAcceptedMutation(
        pending,
        dispatch.unit,
        meta,
        currentRowVersion,
        result.value,
      );
    } finally {
      finishPresentation?.();
    }
  };

  /** Whether an Inspector write on the cell stores another value than this. */
  const explicitWriteStoresOther = (
    recordId: string | null,
    change: { readonly field_key: string; readonly value?: unknown },
  ): boolean => {
    if (recordId === null) return false;
    const submitted = mutationRuntime.explicitPatches
      .cellWrites()
      .get(
        pendingCellWriteKey(timelineViewSchemaId, recordId, change.field_key),
      )?.submitted;
    return (
      submitted !== undefined &&
      submitted !== null &&
      stringifyGridValue(submitted.value) !== change.value
    );
  };

  const replayPendingQueue = async (
    expectedUnit: PendingReplayUnitState,
    envelope: Extract<
      WorkbookMutationOwnerEnvelope,
      { readonly kind: "timeline_row" }
    >,
  ) => {
    const pending = pendingSavesRefs.pendingQueueRef.current;
    if (pending.model.snapshot().authPaused || mutationRuntime.retired) return;
    let unit = pending.model.peekNextQueued()?.unit ?? null;
    let meta = unit === null ? undefined : contextByUnitId.get(unit.id);
    const epoch = mutationRuntime.authorizationEpoch;
    const captured = unit !== null && pending.model.wasDispatched(unit.id);
    let currentRow: ReturnType<typeof currentTimelineReplayRow> | null;
    try {
      const current =
        !captured && unit && ports.readCurrentRow
          ? ports.readCurrentRow(unit)
          : currentTimelineReplayRow(
              unit,
              rowsRef.current,
              latestCommittedTimelineRow,
            );
      // Owner-local draft and current-row observations are already available.
      // Yield only when the owner actually needs an authoritative read.
      currentRow = current && "then" in current ? await current : current;
    } catch {
      if (
        epoch !== mutationRuntime.authorizationEpoch ||
        mutationRuntime.retired
      )
        return;
      setRefreshError(
        "Current Timeline records could not be checked. Queued edits are kept.",
      );
      // A failed read is not an authorization denial; the reader reports
      // denials itself (REQ-03-100). Replay checks again on its schedule.
      schedulePendingReplayRetry();
      return;
    }
    if (epoch !== mutationRuntime.authorizationEpoch || mutationRuntime.retired)
      return;
    if (pending.model.peekNextQueued()?.unit.id !== unit?.id) return;
    unit = pending.model.peekNextQueued()?.unit ?? null;
    meta = unit === null ? undefined : contextByUnitId.get(unit.id);
    const snapshot = pending.model.snapshot();
    const plan = planTimelineReplayAdmission({
      candidate: unit,
      currentRowVersion:
        captured && unit?.identity.kind === "patch"
          ? unit.identity.base_row_version
          : currentRow?.rowVersion,
      envelopeViewSchemaId: envelope.viewSchemaId,
      expectedUnitId: expectedUnit.id,
      hasLocalConflict: Object.keys(conflictQueueRef.current).length > 0,
      hasMetadata: meta !== undefined,
      refreshBlocked:
        unit !== null && refreshBlocksWorkbookPendingUnit(pending, unit),
      snapshot,
    });
    if (plan.kind !== "dispatch") {
      handleNonDispatchAdmission(plan, pending, unit);
      return;
    }
    if (unit === null || meta === undefined) return;
    // An own accepted predecessor may make a later, distinct scalar gesture
    // unchanged. Only unsent scalar work with a verified current baseline can
    // settle here; uncertain captured requests must always replay unchanged.
    // A cell an Inspector write is changing holds more than its saved value.
    if (
      !captured &&
      currentRow &&
      unit.identity.kind === "patch" &&
      unit.identity.changes.length > 0 &&
      unit.identity.changes.every((change) => {
        const binding = timelineScalarBindingForField(change.field_key);
        return (
          binding !== null &&
          "value" in change &&
          change.value === currentRow.committedValues[binding.key] &&
          meta.rowSnapshot.committedValues[binding.key] ===
            currentRow.committedValues[binding.key] &&
          !explicitWriteStoresOther(currentRow.recordId, change)
        );
      }) &&
      pending.model.settleUnchanged(unit.id)
    ) {
      settleEditorRevisions(unit.rowKey, meta.draftRevisions);
      clearViewportContinuity(meta.viewportContinuityToken);
      contextByUnitId.delete(unit.id);
      mutationRuntime.releaseMutationUnit(unit.id);
      clearPendingSignatureForUnit(unit);
      settleCompletionCallbacks(unit.id, { kind: "accepted" });
      publishPendingQueueState();
      requestPendingReplay("unit_completed");
      return;
    }
    await dispatchTimelineUnit(
      pending,
      unit,
      meta,
      plan.committedRowVersion,
      currentRow?.rowVersion,
      currentRow ?? null,
    );
  };

  return {
    acceptBatchPredecessor: (
      receipt: WorkbookBatchReceipt,
      attempt: WorkbookBatchAttempt,
    ) => {
      const { plan } = attempt;
      if (
        receipt.viewSchemaId !== "cartulary.view.timeline.v2" ||
        plan.operation !== "applyWorkbookBulkMutation" ||
        plan.request.kind !== "clear_cells_v1"
      )
        return;
      const pending = pendingSavesRefs.pendingQueueRef.current;
      for (const accepted of receipt.rows) {
        const committed = rowFromApi(
          normalizeTimelineFullRow(accepted, "clear predecessor"),
        );
        const fields = (plan.request.field_keys ?? []).filter(
          (field) =>
            !receipt.conflicts.some(
              (conflict) =>
                conflict.record_id === accepted.record_id &&
                conflict.field_key === field,
            ),
        );
        ports.acceptEditorPredecessor(committed, fields);
        for (const unit of pending.model.snapshot().units) {
          if (
            unit.recordId !== accepted.record_id ||
            pending.model.wasDispatched(unit.id)
          )
            continue;
          const context = contextByUnitId.get(unit.id);
          if (!context) continue;
          const values = { ...context.rowSnapshot.committedValues };
          for (const binding of timelineScalarBindings)
            if (fields.includes(binding.fieldKey))
              values[binding.key] = committed.committedValues[binding.key];
          contextByUnitId.set(unit.id, {
            ...context,
            rowSnapshot: { ...context.rowSnapshot, committedValues: values },
          });
        }
      }
    },
    drain: replayPendingQueue,
    // Source settlement survives presentation detachment; mounted callers
    // independently fence obsolete focus/navigation. Retirement ends both.
    retire: () => completionCallbacksRef.current.clear(),
    discardBlockedEdit,
    enqueuePendingReplayUnit,
    retryBlockedEdit,
    discardUnsavedCellWrite,
  };
}
