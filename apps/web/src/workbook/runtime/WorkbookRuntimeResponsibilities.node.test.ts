import { describe, expect, it, vi } from "vitest";
import type { WorkbookPendingMutationPort } from "../ports/WorkbookPendingMutationPort";
import { createWorkbookMutationRuntime } from "./createWorkbookMutationRuntime";
import { WorkbookClientTransactionLedger } from "./WorkbookClientTransactionLedger";
import { createWorkbookConflictStore } from "./WorkbookConflictStore";
import { createWorkbookMutationDriverRegistry } from "./WorkbookMutationDriverRegistry";
import { WorkbookRetryScheduler } from "./WorkbookRetryScheduler";
import { WorkbookRuntimeLifecycle } from "./WorkbookRuntimeLifecycle";
import { WorkbookSurfaceRegistry } from "./WorkbookSurfaceRegistry";
import { WorkbookWriteCoordinator } from "./WorkbookWriteCoordinator";
import { workbookConflictEntry } from "./workbookConflictModel";
import {
  projectWorkbookMutationStatus,
  projectWorkbookStatusForSurface,
} from "./workbookMutationStatusProjector";
import { createWorkbookPendingQueueRuntime } from "./workbookPendingReplayRuntime";
import type { WorkbookSchedulerPort } from "./workbookRuntimePorts";

function controlledScheduler() {
  const microtasks: Array<() => void> = [];
  const delays: Array<{
    readonly cancel: ReturnType<typeof vi.fn>;
    readonly delayMilliseconds: number;
    readonly run: () => void;
  }> = [];
  const scheduler: WorkbookSchedulerPort = {
    enqueueMicrotask: (task) => microtasks.push(task),
    scheduleDelay: (delayMilliseconds, task) => {
      let active = true;
      const cancel = vi.fn(() => {
        active = false;
      });
      delays.push({
        cancel,
        delayMilliseconds,
        run: () => {
          if (active) task();
        },
      });
      return cancel;
    },
  };
  return { delays, microtasks, scheduler };
}

const scope = { clientInstanceId: "client-1", incidentId: "incident-1" };

describe("Workbook runtime responsibilities", () => {
  it("projects save state from explicit queue, conflict, and surface facts", () => {
    const pending = createWorkbookPendingQueueRuntime(scope);
    const saved = projectWorkbookMutationStatus({
      conflicts: [],
      explicitInFlightCount: 0,
      queue: pending.model.snapshot(),
    });
    expect(saved.primaryLabel).toBe("Saved");

    const sheetRef = { kind: "saved_view" as const, id: "saved-1" };
    const conflict = workbookConflictEntry({
      sheetRef,
      viewSchemaId: "surface-1",
      rowLabel: "A row",
      surfaceLabel: "Notes",
      conflict: {
        record_id: "record-1",
        field_key: "field-1",
        base_row_version: 2,
        current_row_version: 3,
        conflict_token: "private-token",
        conflict_resolution_class: "text_compare_merge",
        client_value: "Local",
        server_value: "Saved",
      },
    });
    const queue = pending.model.snapshot();
    const syncing = projectWorkbookMutationStatus({
      conflicts: [],
      explicitInFlightCount: 2,
      queue,
      refreshes: [{ sheetRef, count: 1 }],
    });
    expect(syncing.primaryLabel).toBe("Syncing");
    expect(syncing.queuedCount + syncing.inFlightCount).toBe(0);
    expect(
      projectWorkbookStatusForSurface(syncing, sheetRef).secondary?.message,
    ).toBe("Pending work is waiting for workbook refresh.");
    // Recovery holds an item for a refresh that failed, none for one that runs.
    expect(
      projectWorkbookStatusForSurface(syncing, sheetRef).action,
    ).toBeNull();
    const session = projectWorkbookMutationStatus({
      conflicts: [],
      explicitInFlightCount: 1,
      queue: { ...queue, authPaused: true },
    });
    expect(
      projectWorkbookStatusForSurface(session, sheetRef).secondary?.message,
    ).toBe("Authentication is required before pending work can continue.");
    // An incident access check outranks every other row, and the authority
    // hold alone is not an authentication pause; only a failed check offers
    // the notice.
    const checking = projectWorkbookMutationStatus({
      conflicts: [conflict],
      explicitInFlightCount: 1,
      queue: { ...queue, authPaused: true },
      incidentAccess: "checking",
      authorityHeldOnly: true,
    });
    expect(
      projectWorkbookStatusForSurface(checking, sheetRef).secondary,
    ).toMatchObject({
      kind: "incident_authorization_uncertain",
      message: "Confirming incident access. Unsaved work is kept.",
      action: null,
    });
    expect(
      projectWorkbookStatusForSurface(checking, sheetRef).action,
    ).toBeNull();
    expect(
      checking.secondaryCandidates.map((candidate) => candidate.kind),
    ).not.toContain("authentication_required");
    const conflictAtSignIn = projectWorkbookMutationStatus({
      conflicts: [conflict],
      explicitInFlightCount: 1,
      queue: { ...queue, authPaused: true },
    });
    expect(
      projectWorkbookStatusForSurface(conflictAtSignIn, sheetRef).action,
    ).toEqual({ kind: "session_recovery" });
    const failed = projectWorkbookMutationStatus({
      conflicts: [],
      explicitInFlightCount: 0,
      queue: pending.model.snapshot(),
      incidentAccess: "failed",
    });
    expect(
      projectWorkbookStatusForSurface(failed, sheetRef).secondary,
    ).toMatchObject({
      kind: "incident_authorization_uncertain",
      message:
        "Incident access could not be confirmed. Checking continues; unsaved work is kept.",
      action: { kind: "incident_access" },
    });

    expect(
      projectWorkbookStatusForSurface(syncing, sheetRef).secondary?.kind,
    ).toBe("refresh_paused");
    const conflicting = projectWorkbookMutationStatus({
      conflicts: [conflict],
      explicitInFlightCount: 2,
      queue: {
        ...queue,
        sameFieldConflicts: [
          {
            ...conflict.conflict,
            key: conflict.key,
            base_row_version: 1,
            sheetRef,
          },
        ],
      },
    });
    expect(conflicting.primaryLabel).toBe("Conflict");
    expect(conflicting.unresolvedConflictCount).toBe(1);
    const active = projectWorkbookStatusForSurface(conflicting, sheetRef);
    expect(active.affectedConflictCount).toBe(1);
    expect(active.secondary?.message).toBe(
      "1 same-field conflict needs review.",
    );
    expect(active.action).toEqual({
      kind: "same_field_resolver",
      conflictKey: conflict.key,
    });
    const elsewhere = projectWorkbookStatusForSurface(conflicting, {
      kind: "saved_view",
      id: "saved-2",
    });
    expect(elsewhere.primaryLabel).toBe("Conflict");
    expect(elsewhere.affectedConflictCount).toBe(0);
    expect(elsewhere.secondary?.kind).toBe("queued_or_in_flight");
    expect(elsewhere.action).toEqual({ kind: "recovery_list" });
    const quiet = projectWorkbookMutationStatus({
      conflicts: [],
      explicitInFlightCount: 0,
      queue: { ...queue, authPaused: true },
      refreshes: [{ sheetRef, count: 1 }],
    });
    expect(quiet.primaryLabel).toBe("Saved");
    expect(quiet.secondaryCandidates).toEqual([]);
  });

  it("coalesces lifecycle scheduling and permanently closes on disposal", async () => {
    const controlled = controlledScheduler();
    const lifecycle = new WorkbookRuntimeLifecycle(controlled.scheduler);
    const managedDrain = vi.fn(async () => undefined);
    const listener = vi.fn();
    lifecycle.subscribe(listener);

    lifecycle.requestDrain(managedDrain);
    lifecycle.requestDrain(managedDrain);
    expect(controlled.microtasks).toHaveLength(1);
    controlled.microtasks.shift()?.();
    await Promise.resolve();
    expect(managedDrain).toHaveBeenCalledOnce();
    lifecycle.emit();
    expect(listener).toHaveBeenCalledOnce();

    expect(lifecycle.dispose()).toBe(true);
    expect(lifecycle.dispose()).toBe(false);
    lifecycle.emit();
    lifecycle.requestDrain(managedDrain);
    expect(listener).toHaveBeenCalledOnce();
    expect(controlled.microtasks).toHaveLength(0);
  });

  it("runs at most one retry and supports deterministic cancellation", () => {
    const controlled = controlledScheduler();
    const retries = new WorkbookRetryScheduler(controlled.scheduler);
    const task = vi.fn();
    expect(retries.schedule(750, task)).toBe(true);
    expect(retries.schedule(750, task)).toBe(false);
    expect(controlled.delays).toHaveLength(1);
    expect(controlled.delays[0]?.delayMilliseconds).toBe(750);
    controlled.delays[0]?.run();
    expect(task).toHaveBeenCalledOnce();
    expect(retries.pending).toBe(false);

    expect(retries.schedule(750, task)).toBe(true);
    retries.cancel();
    controlled.delays[1]?.run();
    expect(controlled.delays[1]?.cancel).toHaveBeenCalledOnce();
    expect(task).toHaveBeenCalledOnce();
  });

  it("pauses owner work without a driver and rejects duplicate registration", async () => {
    const pending = createWorkbookPendingQueueRuntime(scope);
    const admission = pending.model.admit({
      id: "timeline-unit-1",
      kind: "patch",
      source: "autosave",
      incidentId: scope.incidentId,
      clientInstanceId: scope.clientInstanceId,
      viewSchemaId: "cartulary.view.timeline.v2",
      rowKey: "row-1",
      recordId: "record-1",
      payloadIntent: {
        base_row_version: 1,
        changes: [
          { field_key: "timeline.activity_synopsis_text", value: "Local" },
        ],
      },
      clientTxnId: "txn-1",
      coalesceKey: "record-1",
      enqueueOrder: 1,
    });
    expect(admission.accepted).toBe(true);
    if (!admission.accepted) return;

    const drivers = createWorkbookMutationDriverRegistry();
    drivers.claim(admission.unit.id, {
      kind: "timeline_row",
      viewSchemaId: admission.unit.viewSchemaId,
    });
    await expect(drivers.drain(admission.unit)).resolves.toEqual({
      status: "driver_absent",
      kind: "timeline_row",
    });
    expect(pending.model.snapshot().queuedCount).toBe(1);

    const firstDrain = vi.fn(async () => undefined);
    const first = drivers.register({ kind: "timeline_row", drain: firstDrain });
    expect(first.accepted).toBe(true);
    const duplicateDrain = vi.fn(async () => undefined);
    expect(
      drivers.register({ kind: "timeline_row", drain: duplicateDrain }),
    ).toEqual({
      accepted: false,
      status: "duplicate",
      kind: "timeline_row",
    });
    await expect(drivers.drain(admission.unit)).resolves.toEqual({
      status: "dispatched",
    });
    expect(firstDrain).toHaveBeenCalledOnce();
    expect(duplicateDrain).not.toHaveBeenCalled();

    if (first.accepted) first.unregister();
    await expect(drivers.drain(admission.unit)).resolves.toEqual({
      status: "driver_absent",
      kind: "timeline_row",
    });
  });

  it("retains refresh debt and ignores cleanup from a replaced registration", async () => {
    const onDebtChanged = vi.fn();
    const surfaces = new WorkbookSurfaceRegistry(onDebtChanged);
    await surfaces.refresh("surface-1");
    const firstRefresh = vi.fn(async () => undefined);
    const unregisterFirst = surfaces.register("surface-1", firstRefresh);
    await vi.waitFor(() => expect(firstRefresh).toHaveBeenCalledOnce());

    const replacementRefresh = vi.fn(async () => undefined);
    surfaces.register("surface-1", replacementRefresh);
    unregisterFirst();
    await surfaces.refresh("surface-1");
    expect(replacementRefresh).toHaveBeenCalledOnce();
    expect(surfaces.requiresRefresh("surface-1")).toBe(false);
    expect(onDebtChanged).toHaveBeenLastCalledWith("surface-1");
  });

  it("preserves compatible conflict drafts and tracks transaction settlement", () => {
    const conflicts = createWorkbookConflictStore();
    const registration = {
      conflict: {
        conflict_token: "cft4.active.token",
        record_id: "record-1",
        field_key: "timeline.activity_synopsis_text",
        conflict_resolution_class: "text_compare_merge" as const,
        base_row_version: 1,
        current_row_version: 2,
        base_value: "Base",
        client_value: "Local",
        server_value: "Remote",
      },
      rowLabel: "Row 1",
      surfaceLabel: "Timeline",
      viewSchemaId: "cartulary.view.timeline.v2",
    };
    const first = conflicts.register(registration);
    expect(conflicts.updateDraft(first.key, "Merged")).toBe(true);
    conflicts.register({
      ...registration,
      conflict: { ...registration.conflict, current_row_version: 3 },
    });
    expect(conflicts.get(first.key)?.mergedDraft).toBe("Merged");
    expect(conflicts.entries()).toHaveLength(1);

    const pending = createWorkbookPendingQueueRuntime(scope);
    const ledger = new WorkbookClientTransactionLedger();
    ledger.remember("txn-1");
    expect(ledger.settle("txn-1", pending)).toBe(true);
    expect(ledger.settle("txn-1", pending)).toBe(false);
    expect(ledger.settle(null, pending)).toBe(false);
  });

  it("uses injected time and cancels a pending transport retry on disposal", async () => {
    const controlled = controlledScheduler();
    const execute = vi.fn(async () => {
      throw new Error("offline");
    });
    const runtime = createWorkbookMutationRuntime(
      scope,
      { create: () => "txn-1" },
      { execute } satisfies WorkbookPendingMutationPort,
      {
        clock: { now: () => 4_242 },
        scheduler: controlled.scheduler,
      },
    );
    expect(
      runtime.enqueuePatch({
        baseRowVersion: 1,
        changes: [{ field_key: "field-1", value: "Local" }],
        fieldKey: "field-1",
        localValue: "Local",
        recordId: "record-1",
        rowLabel: "Row 1",
        surfaceLabel: "Surface 1",
        viewSchemaId: "surface-1",
      }),
    ).toMatchObject({ kind: "admitted" });
    expect(runtime.pendingQueue().model.snapshot().units[0]?.enqueueOrder).toBe(
      4_242,
    );
    expect(controlled.microtasks).toHaveLength(1);
    controlled.microtasks.shift()?.();
    await vi.waitFor(() => expect(controlled.delays).toHaveLength(1));
    expect(execute).toHaveBeenCalledOnce();

    runtime.invalidate({ kind: "runtime_disposed" });
    expect(controlled.delays[0]?.cancel).toHaveBeenCalledOnce();
    controlled.delays[0]?.run();
    expect(controlled.microtasks).toHaveLength(0);
  });
  it("does not drain a microtask queued before terminal disposal", async () => {
    const controlled = controlledScheduler();
    const lifecycle = new WorkbookRuntimeLifecycle(controlled.scheduler);
    const drain = vi.fn(async () => undefined);
    lifecycle.requestDrain(drain);
    // The drain must actually be queued for disposal to have something to fence.
    expect(controlled.microtasks).toHaveLength(1);
    lifecycle.dispose();
    controlled.microtasks.shift()?.();
    await Promise.resolve();
    expect(drain).not.toHaveBeenCalled();
  });

  it("retains a readiness change during registration and settles concurrent waiters once", async () => {
    const controlled = controlledScheduler();
    const coordinator = new WorkbookWriteCoordinator(controlled.scheduler);
    let ready = false;
    let reads = 0;
    const read = () => {
      reads += 1;
      if (reads === 1) {
        ready = true;
        coordinator.notifyChanged();
      }
      return ready && reads > 1
        ? ({ kind: "completed", value: true } as const)
        : ({ kind: "waiting" } as const);
    };
    const first = coordinator.wait(new AbortController().signal, false, read);
    const second = coordinator.wait(new AbortController().signal, false, () =>
      ready
        ? ({ kind: "completed", value: true } as const)
        : ({ kind: "waiting" } as const),
    );
    controlled.microtasks.shift()?.();
    await expect(first).resolves.toBe(true);
    await expect(second).resolves.toBe(true);
    coordinator.notifyChanged();
    expect(controlled.delays).toHaveLength(0);
  });

  it("wakes on reservation release without another owner event and ignores repeated release", async () => {
    const controlled = controlledScheduler();
    const coordinator = new WorkbookWriteCoordinator(controlled.scheduler);
    const wakeBatches = vi.fn();
    const release = coordinator.reserveEntity(
      { recordIds: ["record"], entityType: "host" },
      wakeBatches,
    );
    const waiting = coordinator.wait(new AbortController().signal, false, () =>
      coordinator.entityWrites.size === 0
        ? ({ kind: "completed", value: true } as const)
        : ({ kind: "waiting" } as const),
    );
    release();
    release();
    controlled.microtasks.shift()?.();
    await expect(waiting).resolves.toBe(true);
    expect(wakeBatches).toHaveBeenCalledOnce();
    expect(controlled.delays).toHaveLength(0);
  });

  it("cancels pre-aborted and waiting coordination without late acceptance", async () => {
    const controlled = controlledScheduler();
    const coordinator = new WorkbookWriteCoordinator(controlled.scheduler);
    const accept = vi.fn();
    const preAborted = new AbortController();
    preAborted.abort();
    await expect(
      coordinator.wait(preAborted.signal, false, () => ({
        kind: "completed",
        value: true,
        accept,
      })),
    ).resolves.toBe(false);
    const aborting = new AbortController();
    const waiting = coordinator.wait(aborting.signal, false, () => ({
      kind: "waiting",
    }));
    aborting.abort();
    await expect(waiting).resolves.toBe(false);
    const retired = coordinator.wait(
      new AbortController().signal,
      false,
      () => ({
        kind: "waiting",
      }),
    );
    coordinator.dispose();
    await expect(retired).resolves.toBe(false);
    coordinator.notifyChanged();
    controlled.microtasks.shift()?.();
    expect(accept).not.toHaveBeenCalled();
    expect(controlled.delays).toHaveLength(0);
  });

  it("publishes complete authority without deriving reads from a feature owner", () => {
    const runtime = createWorkbookMutationRuntime(
      scope,
      { create: () => "txn" },
      {
        execute: vi.fn(),
      },
    );
    const authority = {
      incidentId: scope.incidentId,
      actorId: "actor",
      sessionIdentity: "session",
      role: "editor" as const,
      closed: false,
    };
    const observed: unknown[] = [];
    runtime.subscribe(() =>
      observed.push([
        runtime.recordReadScope,
        runtime.explicitPatches.getSnapshot().authority,
        runtime.indicatorCreate.getSnapshot().authority,
        runtime.noteCreate.getSnapshot().authority,
      ]),
    );
    runtime.setAuthority(authority);
    expect(observed).toHaveLength(1);
    expect(observed[0]).toEqual([
      expect.objectContaining({ actorId: "actor", sessionIdentity: "session" }),
      authority,
      authority,
      authority,
    ]);
    const readScope = runtime.recordReadScope;
    expect(runtime.indicatorRecords.getSnapshot().authority).toEqual(authority);
    runtime.indicatorObservations.suspend();
    expect(runtime.indicatorRecords.getSnapshot().authority).toBeNull();
    expect(runtime.recordReadScope).toEqual(readScope);
    runtime.indicatorObservations.setAuthority(authority);
    expect(runtime.indicatorRecords.getSnapshot().authority).toEqual(authority);
    runtime.retainSurfaceRefreshDebt("another-source");
    runtime.explicitPatches.suspend();
    expect(runtime.recordReadScope).toEqual(readScope);
    expect(runtime.surfaceRefreshDebts()).toContain("another-source");
    expect(runtime.getRefreshRecoverySnapshot()).toContain("another-source");
    runtime.applyAuthorizationRecoveryState("paused", false);
    expect(runtime.recordReadScope).toEqual(readScope);
    runtime.setAuthority(authority);
    expect(runtime.noteCreate.getSnapshot().authority).toEqual(authority);
    runtime.setAuthority({ ...authority, role: "viewer" });
    expect(runtime.recordReadScope).toEqual(readScope);
    expect(runtime.noteCreate.canSubmit()).toBe(false);
    runtime.invalidate({ kind: "session_unavailable" });
    expect(runtime.recordReadScope).toBeNull();
    expect(runtime.surfaceRefreshDebts()).toEqual([]);
    runtime.setAuthority(authority);
    expect(runtime.recordReadScope?.epoch).toBeGreaterThan(
      readScope?.epoch ?? -1,
    );
    runtime.invalidate({ kind: "runtime_disposed" });
  });

  it("retires source owners and transport once across repeated terminal transitions", () => {
    const retire = vi.fn();
    const runtime = createWorkbookMutationRuntime(
      scope,
      { create: () => "txn" },
      {
        execute: vi.fn(),
        retire,
      },
    );
    const timeline = {
      setAuthority: vi.fn(),
      suspend: vi.fn(),
      closeIncident: vi.fn(),
      retire: vi.fn(),
    };
    runtime.retainTimelineMutationOwner(() => timeline);
    const history = vi.spyOn(runtime.history, "retire");
    const notes = vi.spyOn(runtime.noteCreate, "retire");
    const patches = vi.spyOn(runtime.explicitPatches, "retire");
    runtime.invalidate({ kind: "incident_changed", nextIncidentId: "next" });
    runtime.invalidate({ kind: "runtime_disposed" });
    runtime.invalidate({ kind: "session_unavailable" });
    runtime.observeIncidentReopened();
    runtime.applyAuthorizationRecoveryState("resumed");
    expect(retire).toHaveBeenCalledOnce();
    expect(history).toHaveBeenCalledOnce();
    expect(timeline.retire).toHaveBeenCalledOnce();
    expect(notes).toHaveBeenCalledOnce();
    expect(patches).toHaveBeenCalledOnce();
    expect(runtime.retired).toBe(true);
    expect(runtime.recordReadScope).toBeNull();
  });

  it("settles a waiting history coordinator when its runtime retires", async () => {
    const controlled = controlledScheduler();
    const runtime = createWorkbookMutationRuntime(
      scope,
      { create: () => "txn" },
      {
        execute: vi.fn(),
      },
      { clock: { now: () => 1 }, scheduler: controlled.scheduler },
    );
    runtime.enqueuePatch({
      baseRowVersion: 1,
      changes: [{ field_key: "field", value: "local" }],
      fieldKey: "field",
      localValue: "local",
      recordId: "record",
      rowLabel: "row",
      surfaceLabel: "surface",
      viewSchemaId: "surface",
    });
    const waiting = runtime.coordinateHistory(
      "record",
      new AbortController().signal,
    );
    expect(controlled.delays).toHaveLength(0);
    runtime.invalidate({ kind: "runtime_disposed" });
    await expect(waiting).resolves.toBeNull();
    controlled.microtasks.splice(0).forEach((task) => {
      task();
    });
    expect(controlled.delays).toHaveLength(0);
  });

  it("distinguishes completed history null from same-record queue waiting", async () => {
    const controlled = controlledScheduler();
    const runtime = createWorkbookMutationRuntime(
      scope,
      { create: () => "txn" },
      { execute: vi.fn() },
      { clock: { now: () => 1 }, scheduler: controlled.scheduler },
    );
    await expect(
      runtime.coordinateHistory("record", new AbortController().signal),
    ).resolves.toBeNull();
    runtime.enqueuePatch({
      baseRowVersion: 1,
      changes: [{ field_key: "field", value: "local" }],
      fieldKey: "field",
      localValue: "local",
      recordId: "record",
      rowLabel: "row",
      surfaceLabel: "surface",
      viewSchemaId: "surface",
    });
    let completed = false;
    const waiting = runtime
      .coordinateHistory("record", new AbortController().signal)
      .then((value) => {
        completed = true;
        return value;
      });
    await new Promise((resolve) => setTimeout(resolve, 0));
    expect(completed).toBe(false);
    const unit = runtime.pendingQueue().model.snapshot().units[0];
    expect(unit).toBeDefined();
    runtime.pendingQueue().model.settleUnchanged(unit?.id ?? "");
    controlled.microtasks.splice(0).forEach((task) => {
      task();
    });
    await expect(waiting).resolves.toBeNull();
    expect(controlled.delays).toHaveLength(0);
  });

  it("settles source coordination when its own direct predecessor releases", async () => {
    const controlled = controlledScheduler();
    const runtime = createWorkbookMutationRuntime(
      scope,
      { create: () => "txn" },
      { execute: vi.fn() },
      { clock: { now: () => 1 }, scheduler: controlled.scheduler },
    );
    const release = runtime.beginDecisionWrite(["record"]);
    expect(release).not.toBeNull();
    const waiting = runtime.coordinateSourceWrites(
      "record",
      new AbortController().signal,
      "cartulary.view.notes.v1",
    );
    release?.();
    controlled.microtasks.splice(0).forEach((task) => {
      task();
    });
    await expect(waiting).resolves.toEqual({
      kind: "settled",
      minimumRowVersion: 0,
    });
    expect(controlled.delays).toHaveLength(0);
  });
});
