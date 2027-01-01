import type { GridEditCommitRefusal } from "@cartulary/grid-adapter";
import type { SheetRef } from "../../shared/sheetRef";
import type { WorkbookProtocolPatchRecordRequest } from "../adapters/workbookProtocolTypes";
import type {
  WorkbookGridDraftCapture,
  WorkbookGridDraftIdentity,
  WorkbookGridDraftStore,
} from "../models/WorkbookGridDraftStore";
import {
  workbookSavedFieldEqual,
  workbookSavedValueIs,
} from "../models/workbookSavedValues";
import type { SecureTransactionIdPort } from "../mutations/secureTransactionId";
import {
  authorityDenialReport,
  type WorkbookAuthorityReporter,
} from "../mutations/workbookMutationAuthority";
import type { WorkbookWriteSettlement } from "../mutations/workbookWriteSettlement";
import type { WorkbookPendingMutationPort } from "../ports/WorkbookPendingMutationPort";
import type { WorkbookCommittedRecordPort } from "../query/WorkbookCommittedRecordPort";
import type { WorkbookQueryRow } from "../query/WorkbookQueryRow";
import {
  type PendingReplayScope,
  type PendingReplayUnitState,
  pendingCellWriteKey,
  rejectedCellWrite,
  resubmitsRejectedValue,
  unexplainedRejectionMessage,
} from "./pending/workbookPendingQueue";
import type { WorkbookClientTransactionLedger } from "./WorkbookClientTransactionLedger";
import type { WorkbookConflictStore } from "./WorkbookConflictStore";
import type {
  WorkbookManagedPatchMutationDriver,
  WorkbookMutationDriverRegistry,
  WorkbookMutationOwnerEnvelope,
} from "./WorkbookMutationDriverRegistry";
import type { WorkbookRetryScheduler } from "./WorkbookRetryScheduler";
import type { WorkbookSurfaceRegistry } from "./WorkbookSurfaceRegistry";
import type { WorkbookOperationCellWrites } from "./workbookCellWriteProjection";
import type {
  WorkbookConflictEntry,
  workbookConflictEntry,
} from "./workbookConflictModel";
import { workbookPendingMutationFailureResult } from "./workbookPendingMutationSettlement";
import type { WorkbookPendingQueueRuntime } from "./workbookPendingReplayRuntime";
import type { WorkbookClockPort } from "./workbookRuntimePorts";

type WorkbookManagedPatchRequestContext = {
  readonly fieldKey: string;
  readonly focusKey: string | null;
  readonly rowLabel: string;
  readonly surfaceLabel: string;
  readonly viewSchemaId: string;
  readonly sheetRef?: SheetRef | undefined;
};

type RecordPatchChange = WorkbookProtocolPatchRecordRequest["changes"][number];

export type WorkbookPatchAdmission =
  | {
      readonly kind: "admitted";
      readonly unitId: string;
      /** Settles when the server answers; no surface waits on it. */
      readonly completion: Promise<WorkbookWriteSettlement>;
    }
  /** The edit returned its cell to the saved value: there is no write. */
  | { readonly kind: "unchanged" }
  | GridEditCommitRefusal;

type PatchContributor = {
  readonly fieldKey: string;
  readonly draft: WorkbookGridDraftCapture | null;
  baseline: WorkbookQueryRow | null;
  readonly dependencies: readonly string[];
  readonly settle: (outcome: WorkbookWriteSettlement) => void;
};

export type WorkbookQueuedPatchRequest = {
  readonly baseline?: WorkbookQueryRow;
  readonly dependencies?: readonly string[];
  readonly baseRowVersion: number;
  readonly changes: readonly RecordPatchChange[];
  readonly fieldKey: string;
  readonly focusKey?: string | null | undefined;
  readonly recordId: string;
  readonly rowLabel: string;
  readonly surfaceLabel: string;
  readonly viewSchemaId: string;
  readonly sheetRef?: SheetRef | undefined;
};

type WorkbookManagedPatchDriverOptions = {
  readonly clock: WorkbookClockPort;
  readonly conflicts: WorkbookConflictStore;
  readonly drafts: WorkbookGridDraftStore;
  readonly records: Pick<
    WorkbookCommittedRecordPort,
    "latestRow" | "latestVersion"
  >;
  readonly drivers: WorkbookMutationDriverRegistry;
  readonly emit: () => void;
  readonly executeMutation: WorkbookPendingMutationPort["execute"];
  readonly ledger: WorkbookClientTransactionLedger;
  /** Writes outside the queue, such as a paste or an Inspector submission. */
  readonly operations: () => readonly Pick<
    WorkbookOperationCellWrites,
    "cellWrites"
  >[];
  readonly pendingRuntime: WorkbookPendingQueueRuntime;
  readonly requestDrain: () => void;
  /** Reports a replay denial under the revision its dispatch began in. */
  readonly authority: WorkbookAuthorityReporter;
  readonly retryScheduler: WorkbookRetryScheduler;
  readonly scope: PendingReplayScope;
  readonly surfaces: WorkbookSurfaceRegistry;
  readonly transactionIds: SecureTransactionIdPort;
};

/** Owns managed-patch admission, dispatch and settlement. */
class WorkbookManagedPatchDriverState
  implements WorkbookManagedPatchMutationDriver
{
  readonly kind = "managed_patch";
  readonly #requestContextByUnitId = new Map<
    string,
    WorkbookManagedPatchRequestContext
  >();
  readonly #contributors = new Map<string, PatchContributor[]>();
  readonly #predecessorVersions = new Map<string, number>();
  readonly #conflictContributors = new Map<
    string,
    readonly PatchContributor[]
  >();
  #disposed = false;
  readonly #options: WorkbookManagedPatchDriverOptions;

  constructor(options: WorkbookManagedPatchDriverOptions) {
    this.#options = options;
  }

  dispose(): void {
    this.#disposed = true;
    for (const contributors of this.#contributors.values())
      for (const contributor of contributors)
        contributor.settle({
          kind: "rejected_mutation",
          message: "This workbook session has ended.",
        });
    this.#contributors.clear();
    this.#conflictContributors.clear();
    this.#predecessorVersions.clear();
    this.#requestContextByUnitId.clear();
  }

  enqueue(request: WorkbookQueuedPatchRequest): WorkbookPatchAdmission {
    if (this.#disposed)
      return {
        kind: "rejected_mutation",
        message: "This workbook session has ended.",
      };
    // A value its cell's rejection refused is not sent again: the analyst
    // corrects it, or discards it from the cell or from Recovery.
    const rejected = rejectedCellWrite(
      this.#options.pendingRuntime.model.cellWriteFacts(),
      request,
    );
    if (
      rejected !== null &&
      request.changes.some(
        (change) =>
          change.field_key === request.fieldKey &&
          resubmitsRejectedValue(rejected, change),
      )
    )
      return {
        kind: "validation_error",
        message: rejected.message ?? unexplainedRejectionMessage,
      };
    const identity = {
      viewSchemaId: request.viewSchemaId,
      recordId: request.recordId,
      fieldKey: request.fieldKey,
    };
    if (this.#returnsToSaved(request)) {
      // This answers a rejected or refused value too, so that one goes.
      this.#options.drafts.discard(identity);
      this.discardUnsaved(identity);
      return { kind: "unchanged" };
    }
    const transactionId = this.#createTransactionId(request.viewSchemaId);
    const withdrawalId =
      rejected === null ? "" : this.#createTransactionId(request.viewSchemaId);
    if (transactionId === null || withdrawalId === null) {
      return {
        kind: "rejected_mutation",
        message:
          "A secure request could not be created. This edit is not saved yet.",
      };
    }
    const admission = this.#options.pendingRuntime.model.admit({
      id: `${transactionId}:patch`,
      kind: "patch",
      source: "autosave",
      incidentId: this.#options.scope.incidentId,
      clientInstanceId: this.#options.scope.clientInstanceId,
      viewSchemaId: request.viewSchemaId,
      rowKey: request.recordId,
      recordId: request.recordId,
      payloadIntent: {
        view_schema_id: request.viewSchemaId,
        base_row_version: request.baseRowVersion,
        client_txn_id: transactionId,
        changes: request.changes,
      },
      clientTxnId: transactionId,
      coalesceKey: `${request.viewSchemaId}:${request.recordId}`,
      enqueueOrder: this.#options.clock.now(),
      operationClass: "hot_path",
      presentationHint: {
        ...(request.sheetRef === undefined
          ? {}
          : { sheetRef: request.sheetRef }),
      },
    });
    if (!admission.accepted && admission.status !== "duplicate") {
      this.#options.emit();
      return {
        kind: "rejected_mutation",
        message:
          admission.overflowMessage ??
          "This edit could not be queued. It is not saved yet.",
      };
    }
    const retained = this.#options.drafts.read(identity);
    const completion = new Promise<WorkbookWriteSettlement>((settle) => {
      const contributors = this.#contributors.get(admission.unit.id) ?? [];
      contributors.push({
        fieldKey: request.fieldKey,
        draft: this.#options.drafts.capture(identity),
        baseline: structuredClone(
          retained?.baseline ?? request.baseline ?? null,
        ),
        dependencies: request.dependencies ?? [],
        settle,
      });
      this.#contributors.set(admission.unit.id, contributors);
    });
    this.#options.drivers.claim(admission.unit.id, {
      kind: "managed_patch",
      viewSchemaId: request.viewSchemaId,
    });
    this.#requestContextByUnitId.set(admission.unit.id, {
      fieldKey: request.fieldKey,
      focusKey: request.focusKey ?? null,
      rowLabel: request.rowLabel,
      surfaceLabel: request.surfaceLabel,
      sheetRef: request.sheetRef,
      viewSchemaId: request.viewSchemaId,
    });
    // The correction is admitted, so the rejected value it replaces leaves
    // the halted unit and replay resumes.
    if (rejected !== null && withdrawalId !== null)
      this.#withdrawRejected(request, withdrawalId);
    this.#options.emit();
    this.#options.requestDrain();
    return { kind: "admitted", unitId: admission.unit.id, completion };
  }

  /**
   * Whether every change leaves its cell at the saved value. A write on its
   * way would replace that value, so the return to it is then a change.
   */
  #returnsToSaved(request: WorkbookQueuedPatchRequest): boolean {
    const facts = this.#options.pendingRuntime.model.cellWriteFacts();
    const saved = this.#savedRow(request.recordId, request.baseline);
    return (
      saved !== null &&
      request.changes.every((change) => {
        const cell = {
          viewSchemaId: request.viewSchemaId,
          recordId: request.recordId,
          fieldKey: change.field_key,
        };
        const queued = facts.get(
          pendingCellWriteKey(cell.viewSchemaId, cell.recordId, cell.fieldKey),
        );
        return (
          queued?.state !== "pending" &&
          !this.#operationWrites(cell) &&
          !this.#conflicted(cell) &&
          "value" in change &&
          workbookSavedValueIs(saved, change.field_key, change.value)
        );
      })
    );
  }

  /**
   * Whether an unsent write asks for what is saved already, as after an
   * earlier write of the same text. The server refuses a patch that changes
   * nothing, so the driver settles it here.
   */
  #savedAlready(unit: PendingReplayUnitState): boolean {
    if (unit.identity.kind !== "patch" || unit.recordId === null) return false;
    const { recordId, viewSchemaId } = unit;
    const saved = this.#savedRow(recordId);
    return (
      saved !== null &&
      unit.identity.changes.length > 0 &&
      unit.identity.changes.every(
        (change) =>
          "value" in change &&
          workbookSavedValueIs(saved, change.field_key, change.value) &&
          !this.#operationWrites({
            viewSchemaId,
            recordId,
            fieldKey: change.field_key,
          }),
      )
    );
  }

  /** The record's saved row, unless a newer version is known without it. */
  #savedRow(
    recordId: string,
    baseline?: WorkbookQueryRow,
  ): WorkbookQueryRow | null {
    const latest = this.#options.records.latestRow(recordId);
    const row =
      latest === null || latest.row_version < (baseline?.row_version ?? 0)
        ? (baseline ?? null)
        : latest;
    const known = Math.max(
      this.#options.records.latestVersion(recordId) ?? 0,
      this.#predecessorVersions.get(recordId) ?? 0,
    );
    return row !== null && row.row_version >= known ? row : null;
  }

  #operationWrites(cell: WorkbookGridDraftIdentity): boolean {
    const key = pendingCellWriteKey(
      cell.viewSchemaId,
      cell.recordId,
      cell.fieldKey,
    );
    return this.#options
      .operations()
      .some((operation) => operation.cellWrites().has(key));
  }

  #conflicted(cell: WorkbookGridDraftIdentity): boolean {
    return this.#options.conflicts
      .entries()
      .some(
        ({ conflict, origin }) =>
          origin.viewSchemaId === cell.viewSchemaId &&
          conflict.record_id === cell.recordId &&
          conflict.field_key === cell.fieldKey,
      );
  }

  /** The analyst discarded a rejected or refused value at its cell. */
  discardUnsaved(cell: WorkbookGridDraftIdentity): boolean {
    if (this.#disposed) return false;
    const refused =
      this.#options.pendingRuntime.model.discardRefusedWrite(cell);
    const withdrawalId = this.#createTransactionId(cell.viewSchemaId);
    const withdrawn =
      withdrawalId !== null && this.#withdrawRejected(cell, withdrawalId);
    if (!refused && !withdrawn) return false;
    this.#options.emit();
    this.#options.requestDrain();
    return true;
  }

  #withdrawRejected(
    cell: WorkbookGridDraftIdentity,
    withdrawalId: string,
  ): boolean {
    const result = this.#options.pendingRuntime.model.withdrawRejectedChange(
      cell,
      withdrawalId,
    );
    if (!result.withdrawn) return false;
    const contributors = this.#contributors.get(result.unit.id) ?? [];
    if (result.remaining === null) {
      this.#requestContextByUnitId.delete(result.unit.id);
      this.#options.drivers.release(result.unit.id);
      this.#contributors.delete(result.unit.id);
    } else
      this.#contributors.set(
        result.unit.id,
        contributors.filter((item) => item.fieldKey !== cell.fieldKey),
      );
    return true;
  }

  discard(
    unit: PendingReplayUnitState,
  ): WorkbookManagedPatchRequestContext | undefined {
    const meta = this.#requestContextByUnitId.get(unit.id);
    this.#requestContextByUnitId.delete(unit.id);
    this.#options.drivers.release(unit.id);
    this.#settleContributors(unit.id, {
      kind: "rejected_mutation",
      message:
        "The queued edit was discarded. What you typed is kept as a draft.",
    });
    this.#contributors.delete(unit.id);
    return meta;
  }

  /** The conflict was resolved, so the drafts behind it are answered. */
  acknowledgeConflict(conflict: WorkbookConflictEntry): void {
    const contributors = this.#conflictContributors.get(conflict.key) ?? [];
    for (const contributor of contributors)
      this.#options.drafts.acknowledge(contributor.draft);
    this.#conflictContributors.delete(conflict.key);
  }

  async drain(
    expectedUnit: PendingReplayUnitState,
    envelope: Extract<
      WorkbookMutationOwnerEnvelope,
      { readonly kind: "managed_patch" }
    >,
  ): Promise<void> {
    if (this.#options.conflicts.size > 0) return;
    const next = this.#options.pendingRuntime.model.peekNextQueued();
    if (
      next === null ||
      next.unit.id !== expectedUnit.id ||
      next.unit.viewSchemaId !== envelope.viewSchemaId
    ) {
      return;
    }
    const meta = this.#requestContextByUnitId.get(next.unit.id);
    if (meta === undefined) return;
    if (
      this.#savedAlready(next.unit) &&
      this.#options.pendingRuntime.model.settleUnchanged(next.unit.id)
    ) {
      this.#settleAccepted(next.unit.id);
      this.#options.emit();
      this.#options.requestDrain();
      return;
    }
    const dispatch = this.#options.pendingRuntime.model.markDispatched(
      next.unit.id,
      (unit) => this.#prepareBase(unit),
    );
    if (dispatch === null) return;
    this.#options.emit();
    const denied = authorityDenialReport(this.#options.authority);
    const result = await this.#execute(dispatch.unit, dispatch.identity);
    if (this.#disposed || result === null) return;
    if (result.kind === "rejected") {
      this.#settleRejected(result, meta, denied);
      return;
    }
    const settlement = this.#options.pendingRuntime.model.settleDispatched({
      ok: true,
      row: result.value.row,
    });
    if (settlement.outcome === "success") {
      const fields =
        result.value.row.record_id === settlement.unit.recordId &&
        settlement.unit.identity.kind === "patch"
          ? settlement.unit.identity.changes.map((change) => change.field_key)
          : [];
      this.#options.drafts.acceptPredecessor(
        meta.viewSchemaId,
        result.value.row,
        fields,
      );
      this.#predecessorVersions.set(
        result.value.row.record_id,
        result.value.row.row_version,
      );
      for (const [id, contributors] of this.#contributors) {
        if (id === settlement.unit.id) continue;
        for (const contributor of contributors) {
          if (
            contributor.baseline?.record_id !== result.value.row.record_id ||
            contributor.baseline.row_version > result.value.row.row_version
          )
            continue;
          const cells = { ...contributor.baseline.cells };
          for (const field of fields)
            if (result.value.row.cells[field])
              cells[field] = structuredClone(result.value.row.cells[field]);
          contributor.baseline = { ...contributor.baseline, cells };
        }
      }
      this.#settleAccepted(settlement.unit.id);
      void this.#options.surfaces.refresh(meta.viewSchemaId);
    }
    this.#options.emit();
    this.#options.requestDrain();
  }

  /** What the unit asked for is saved: its drafts are answered. */
  #settleAccepted(unitId: string): void {
    this.#requestContextByUnitId.delete(unitId);
    this.#options.drivers.release(unitId);
    for (const contributor of this.#contributors.get(unitId) ?? [])
      this.#options.drafts.acknowledge(contributor.draft);
    this.#settleContributors(unitId, { kind: "accepted" });
    this.#contributors.delete(unitId);
  }

  #createTransactionId(viewSchemaId: string): string | null {
    try {
      const transactionId = this.#options.transactionIds.create(
        `workbook-autosave-${viewSchemaId}`,
      );
      this.#options.ledger.remember(transactionId);
      return transactionId;
    } catch {
      return null;
    }
  }

  #prepareBase(unit: PendingReplayUnitState): number | null {
    if (unit.identity.kind !== "patch") return null;
    const originalBase = unit.identity.base_row_version;
    if (originalBase === null) return null;
    const contributors = this.#contributors.get(unit.id) ?? [];
    const current = this.#options.records.latestRow(
      unit.recordId ?? unit.rowKey,
    );
    const floor =
      this.#options.records.latestVersion(unit.recordId ?? unit.rowKey) ??
      this.#predecessorVersions.get(unit.recordId ?? unit.rowKey) ??
      originalBase;
    const latest = [
      ...new Map(contributors.map((item) => [item.fieldKey, item])).values(),
    ];
    const stale =
      (current && current.row_version < floor) ||
      latest.some((item) =>
        item.baseline && current
          ? [item.fieldKey, ...item.dependencies].some(
              (field) =>
                !workbookSavedFieldEqual(
                  item.baseline ?? current,
                  current,
                  field,
                ),
            )
          : floor !== originalBase &&
            this.#predecessorVersions.get(unit.recordId ?? unit.rowKey) !==
              floor,
      );
    if (stale) {
      const message =
        "Review the changed saved value before saving this draft. To edit the draft, discard the queued edit.";
      this.#options.pendingRuntime.model.haltBeforeDispatch(unit.id, message);
      this.#settleContributors(unit.id, { kind: "stale_target", message });
      this.#options.emit();
      return null;
    }
    return Math.max(floor, originalBase);
  }

  #settleContributors(unitId: string, outcome: WorkbookWriteSettlement) {
    const contributors = this.#contributors.get(unitId) ?? [];
    const latest = new Map(contributors.map((item) => [item.fieldKey, item]));
    for (const contributor of contributors) {
      if (outcome.kind !== "accepted")
        this.#options.drafts.setValidation(contributor.draft, outcome.message);
      contributor.settle(
        outcome.kind === "accepted" &&
          latest.get(contributor.fieldKey) !== contributor
          ? {
              kind: "superseded",
              message: "A newer edit replaced this one before it was sent.",
            }
          : outcome,
      );
    }
  }

  async #execute(
    unit: PendingReplayUnitState,
    identity: PendingReplayUnitState["identity"],
  ): Promise<Awaited<
    ReturnType<WorkbookPendingMutationPort["execute"]>
  > | null> {
    try {
      return await this.#options.executeMutation({
        committedRowVersion:
          identity.kind === "patch" ? identity.base_row_version : null,
        unit,
      });
    } catch {
      this.#options.pendingRuntime.model.settleDispatched({
        ok: false,
        status: 0,
        error: {
          code: "transport_failure",
          message: "Transport failure",
          retryable: true,
        },
      });
      this.#options.emit();
      this.#options.retryScheduler.schedule(750, this.#options.requestDrain);
      return null;
    }
  }

  #settleRejected(
    result: Extract<
      Awaited<ReturnType<WorkbookPendingMutationPort["execute"]>>,
      { readonly kind: "rejected" }
    >,
    meta: WorkbookManagedPatchRequestContext,
    denied: () => void,
  ): void {
    const publicFailure = workbookPendingMutationFailureResult(result.failure);
    const settlement = this.#options.pendingRuntime.model.settleDispatched({
      ok: false,
      status: publicFailure.status,
      error: publicFailure.error,
    });
    if (settlement.outcome === "same_field_conflict") {
      this.#settleContributors(settlement.unit.id, {
        kind: "conflict",
        message: "Review this edit in the conflict queue.",
      });
      if (result.failure.kind === "same_field_conflict") {
        this.#registerSettledConflict(
          result.failure.conflict,
          settlement.unit,
          meta,
        );
      }
      this.#requestContextByUnitId.delete(settlement.unit.id);
      this.#options.drivers.release(settlement.unit.id);
      this.#contributors.delete(settlement.unit.id);
    } else if (settlement.outcome === "retryable_failure") {
      this.#options.retryScheduler.schedule(750, this.#options.requestDrain);
    } else if (
      settlement.outcome === "halted" ||
      settlement.outcome === "auth_paused"
    ) {
      this.#settleContributors(settlement.unit.id, {
        kind: "rejected_mutation",
        message: result.failure.message,
      });
    }
    this.#options.emit();
    if (settlement.outcome === "auth_paused") denied();
    if (
      settlement.outcome !== "auth_paused" &&
      settlement.outcome !== "halted" &&
      settlement.outcome !== "same_field_conflict" &&
      settlement.outcome !== "retryable_failure"
    ) {
      this.#options.requestDrain();
    }
  }

  #registerSettledConflict(
    conflict: Parameters<typeof workbookConflictEntry>[0]["conflict"],
    conflictUnit: PendingReplayUnitState,
    meta: WorkbookManagedPatchRequestContext,
  ): void {
    const entry = this.#options.conflicts.register({
      conflict,
      focusKey: meta.focusKey,
      rowLabel: meta.rowLabel,
      surfaceLabel: meta.surfaceLabel,
      sheetRef: meta.sheetRef,
      viewSchemaId: meta.viewSchemaId,
    });
    this.#conflictContributors.set(
      entry.key,
      this.#contributors.get(conflictUnit.id) ?? [],
    );
    this.#options.conflicts.setRefresh(entry.key, async () => {
      let clientTxnId: string;
      try {
        clientTxnId = this.#options.transactionIds.create(
          "workbook-conflict-refresh",
        );
      } catch {
        return {
          kind: "rejected",
          failure: {
            kind: "validation",
            message: "A secure request could not be created. Nothing was sent.",
          },
        };
      }
      this.#options.ledger.remember(clientTxnId);
      if (conflictUnit.identity.kind !== "patch") {
        return {
          kind: "rejected",
          failure: {
            kind: "validation",
            message: "The change behind this conflict is no longer available.",
          },
        };
      }
      return this.#options.executeMutation({
        committedRowVersion: conflict.base_row_version,
        unit: {
          ...conflictUnit,
          id: `${clientTxnId}:patch`,
          clientTxnId,
          status: "in_flight",
          identity: {
            ...conflictUnit.identity,
            client_txn_id: clientTxnId,
          },
        },
      });
    });
  }
}

export function createWorkbookManagedPatchDriver(
  options: WorkbookManagedPatchDriverOptions,
) {
  const state = new WorkbookManagedPatchDriverState(options);
  return {
    kind: state.kind,
    dispose: () => state.dispose(),
    enqueue: (request: WorkbookQueuedPatchRequest) => state.enqueue(request),
    discard: (unit: PendingReplayUnitState) => state.discard(unit),
    discardUnsaved: (cell: WorkbookGridDraftIdentity) =>
      state.discardUnsaved(cell),
    acknowledgeConflict: (conflict: WorkbookConflictEntry) =>
      state.acknowledgeConflict(conflict),
    drain: (
      unit: PendingReplayUnitState,
      envelope: Extract<
        WorkbookMutationOwnerEnvelope,
        { readonly kind: "managed_patch" }
      >,
    ) => state.drain(unit, envelope),
  } satisfies WorkbookManagedPatchMutationDriver & {
    readonly dispose: typeof state.dispose;
    readonly enqueue: typeof state.enqueue;
    readonly discard: typeof state.discard;
    readonly discardUnsaved: typeof state.discardUnsaved;
    readonly acknowledgeConflict: typeof state.acknowledgeConflict;
  };
}

export type WorkbookManagedPatchDriver = ReturnType<
  typeof createWorkbookManagedPatchDriver
>;
