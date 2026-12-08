import { afterEach, describe, expect, it, vi } from "vitest";
import type { IncidentCollaborationEvent } from "../../collaboration/IncidentCollaborationSession";
import type { AuthorizationRecoveryPort } from "../../shared/workbookShellContracts";
import { deferred } from "../../testing/fetchMockTestSupport";
import {
  successEnvelope,
  timelineRow,
} from "../../testing/workbookFixtureData";
import { createWorkbookPendingMutationAdapter } from "../adapters/createWorkbookPendingMutationAdapter";
import { createWorkbookMutationRuntime } from "../runtime/createWorkbookMutationRuntime";
import { browserWorkbookRuntimeDependencies } from "../runtime/workbookRuntimePorts";
import {
  normalizeTimelineFullRow,
  rowFromApi,
} from "../timeline/models/timelineRowModel";
import { timelineMutationOwnerFor } from "../timeline/mutations/WorkbookTimelineMutationOwner";
import { createWorkbookCollaborationCoordinator } from "./WorkbookCollaborationCoordinator";
import {
  requireWorkbookSurfaceAcceptance,
  type WorkbookActiveSurfacePort,
  WorkbookSurfaceRefreshError,
} from "./workbookSurfacePort";

function manualTiming() {
  let nowMs = 0;
  let nextId = 0;
  const tasks = new Map<
    number,
    { readonly dueAtMs: number; readonly run: () => void }
  >();
  return {
    clock: { nowMs: () => nowMs },
    scheduler: {
      schedule(delayMs: number, run: () => void) {
        const id = ++nextId;
        tasks.set(id, { dueAtMs: nowMs + Math.max(0, delayMs), run });
        return { cancel: () => tasks.delete(id) };
      },
    },
    async advanceBy(durationMs: number) {
      const targetMs = nowMs + durationMs;
      while (true) {
        const next = Array.from(tasks.entries())
          .filter(([, task]) => task.dueAtMs <= targetMs)
          .sort(
            ([leftId, left], [rightId, right]) =>
              left.dueAtMs - right.dueAtMs || leftId - rightId,
          )[0];
        if (next === undefined) break;
        const [id, task] = next;
        tasks.delete(id);
        nowMs = task.dueAtMs;
        task.run();
        await Promise.resolve();
        await Promise.resolve();
      }
      nowMs = targetMs;
      await Promise.resolve();
    },
    pendingTaskCount: () => tasks.size,
    jumpBy: (durationMs: number) => {
      nowMs += durationMs;
    },
    pendingCallbacks: () => Array.from(tasks.values(), (task) => task.run),
  };
}

const transactionIds = {
  create: (prefix: string) => `${prefix}-txn`,
};

const serverEnvelope = {
  emitted_at: "2026-07-13T12:00:00Z",
  event_id: "event-1",
  incident_id: "incident-1",
} as const;

/** One real macrotask turn; the manual scheduler's clock does not advance. */
const settle = () => new Promise<void>((resolve) => setTimeout(resolve, 0));

function projectionFixture(
  initialSheetRef:
    | { readonly kind: "view_schema"; readonly id: string }
    | { readonly kind: "saved_view"; readonly id: string } = {
    kind: "view_schema",
    id: "cartulary.view.timeline.v2",
  },
  options: {
    readonly recover?: AuthorizationRecoveryPort["recover"];
  } = {},
) {
  const timing = manualTiming();
  let listener: ((event: IncidentCollaborationEvent) => void) | null = null;
  const cleanupOrder: string[] = [];
  const published: unknown[] = [];
  const recover =
    options.recover ??
    vi.fn<AuthorizationRecoveryPort["recover"]>(async () => ({
      kind: "authorized",
      role: "admin",
      userId: "user-1",
    }));
  const mutationRuntime = createWorkbookMutationRuntime(
    {
      clientInstanceId: "client-1",
      incidentId: "incident-1",
    },
    transactionIds,
    createWorkbookPendingMutationAdapter({
      apiBase: undefined,
      incidentId: "incident-1",
    }),
    {
      ...browserWorkbookRuntimeDependencies,
      authorization: { recover },
      clock: { now: timing.clock.nowMs },
      scheduler: {
        enqueueMicrotask: (task) => queueMicrotask(task),
        scheduleDelay: (delayMs, task) => {
          const scheduled = timing.scheduler.schedule(delayMs, task);
          return () => {
            scheduled.cancel();
          };
        },
      },
    },
  );
  const invalidateMutation = mutationRuntime.invalidate.bind(mutationRuntime);
  const mutationInvalidation = vi.spyOn(mutationRuntime, "invalidate");
  mutationInvalidation.mockImplementation((reason) => {
    cleanupOrder.push("mutation");
    invalidateMutation(reason);
  });
  const continuityInvalidation = vi.fn(() => {
    cleanupOrder.push("continuity");
  });
  const evidenceInvalidation = vi.fn(() => {
    cleanupOrder.push("evidence");
  });
  const extensionInvalidation = vi.fn(() => {
    cleanupOrder.push("extension");
  });
  const inspectorInvalidation = vi.fn(() => {
    cleanupOrder.push("inspector");
  });
  // The shell forwards the incident authority's loss events to the application.
  const onIncidentAccessLost = vi.fn();
  const onSessionLost = vi.fn();
  mutationRuntime.incidentAuthority.subscribeLoss((loss) => {
    if (loss === "incident_access") onIncidentAccessLost();
    else onSessionLost();
  });
  const queryInvalidation = vi.fn(() => {
    cleanupOrder.push("query");
  });
  const projection = createWorkbookCollaborationCoordinator({
    clock: timing.clock,
    continuityInvalidation,
    evidenceInvalidation,
    extensionInvalidation,
    incidentId: "incident-1",
    initialSheetRef,
    inspectorInvalidation,
    mutationRuntime,
    queryInvalidation,
    scheduler: timing.scheduler,
  });
  const session = {
    completeReset: vi.fn(() => true),
    connectionId: "self-connection",
    publishPresence: vi.fn((presence: unknown) => {
      published.push(presence);
    }),
    reconnect: vi.fn(),
    status: "connected" as const,
    subscribe: vi.fn((next: (event: IncidentCollaborationEvent) => void) => {
      listener = next;
      return () => {
        listener = null;
      };
    }),
  };
  projection.attachSession(session);
  return {
    emit: (event: IncidentCollaborationEvent) => listener?.(event),
    cleanupOrder,
    continuityInvalidation,
    evidenceInvalidation,
    extensionInvalidation,
    inspectorInvalidation,
    mutationRuntime,
    mutationInvalidation,
    onIncidentAccessLost,
    onSessionLost,
    projection,
    published,
    queryInvalidation,
    recover,
    session,
    timing,
  };
}

function presence(
  connectionId: string,
  sheetRef:
    | { readonly kind: "view_schema"; readonly id: string }
    | { readonly kind: "saved_view"; readonly id: string },
) {
  return {
    connection_id: connectionId,
    user_id: `user-${connectionId}`,
    display_name: `Analyst ${connectionId}`,
    sheet_ref: sheetRef,
    record_id: "record-1",
    mode: "editing",
    field_key: "timeline.activity_synopsis_text",
    observed_at: "2026-07-28T12:00:00Z",
    expires_at: "2026-07-28T12:01:00Z",
  } as const;
}

afterEach(() => {
  vi.restoreAllMocks();
  vi.unstubAllGlobals();
});

describe("WorkbookCollaborationCoordinator", () => {
  it("replays retained Timeline writes FIFO on Hosts only after authorization and query acceptance", async () => {
    const fixture = projectionFixture({
      kind: "view_schema",
      id: "cartulary.view.hosts.v1",
    });
    const owner = timelineMutationOwnerFor(fixture.mutationRuntime);
    const versions = new Map<string, number>();
    const source = (id: string) =>
      timelineRow({
        recordId: id,
        rowVersion: versions.get(id) ?? 4,
        captureState: "enriched",
      });
    const reader = vi.fn(async (id: string) => source(id));
    reader.mockRejectedValueOnce(new Error("Source read unavailable"));
    owner.configureReader(reader);
    const fetch = vi.fn<typeof globalThis.fetch>(
      async (_url, init): Promise<Response> => {
        const body = JSON.parse(String(init?.body));
        const recordId = String(_url).split("/").at(-1) ?? "";
        versions.set(recordId, body.base_row_version + 1);
        return successEnvelope({
          change_set_id: `40000000-0000-4000-8000-00000000000${fetch.mock.calls.length}`,
          view_schema_id: "cartulary.view.timeline.v2",
          row: source(recordId),
        });
      },
    );
    vi.stubGlobal("fetch", fetch);
    fixture.emit({ kind: "authorization_lost" });
    const ids = [
      "20000000-0000-4000-8000-000000000001",
      "20000000-0000-4000-8000-000000000002",
    ];
    for (const [index, id] of ids.entries())
      owner.enqueuePendingReplayUnit({
        id: `pending-${index}`,
        kind: "patch",
        source: "autosave",
        incidentId: "incident-1",
        clientInstanceId: "client-1",
        viewSchemaId: "cartulary.view.timeline.v2",
        rowKey: id,
        recordId: id,
        clientTxnId: `stable-txn-${index}`,
        coalesceKey: id,
        enqueueOrder: index + 1,
        payloadIntent: {
          base_row_version: 1,
          changes: [
            {
              field_key: "timeline.activity_synopsis_text",
              value: `Local ${index}`,
            },
          ],
        },
        focusField: "activitySynopsisText",
        focusKey: `${id}:activitySynopsisText`,
        surface: "grid",
        rowSnapshot: rowFromApi(
          normalizeTimelineFullRow(source(id), "fixture"),
        ),
        continueOnFreshDraft: false,
        detectAutoResolution: false,
        promoteToCommittedRowInspect: false,
        viewportContinuityToken: 0,
      });
    const query = deferred<void>();
    const refresh = vi.fn(() => query.promise);
    fixture.projection.registerActiveSurface({
      identity: {
        sheetRef: { kind: "view_schema", id: "cartulary.view.hosts.v1" },
        viewSchemaId: "cartulary.view.hosts.v1",
      },
      applyRecordChanged: () => ({ kind: "applied" }),
      invalidate: () => {},
      refresh,
    });
    await vi.waitFor(() => expect(refresh).toHaveBeenCalledOnce());
    expect(fetch).not.toHaveBeenCalled();
    expect(
      fixture.mutationRuntime.pendingQueue().model.snapshot().units,
    ).toHaveLength(2);
    query.resolve();
    await vi.waitFor(() => expect(reader).toHaveBeenCalledOnce());
    // A failed source read is not an authorization denial: replay retries it on
    // its own schedule and observes nothing.
    await settle();
    expect(fixture.recover).toHaveBeenCalledOnce();
    expect(reader).toHaveBeenCalledOnce();
    expect(fetch).not.toHaveBeenCalled();
    expect(
      fixture.mutationRuntime.pendingQueue().model.snapshot().halted,
    ).toBeNull();
    expect(
      fixture.mutationRuntime.pendingQueue().model.snapshot().units,
    ).toHaveLength(2);
    await fixture.timing.advanceBy(1000);
    await vi.waitFor(() => {
      expect(
        fixture.mutationRuntime.pendingQueue().model.snapshot().halted,
      ).toBeNull();
      expect(fetch).toHaveBeenCalledTimes(2);
    });
    await vi.waitFor(() =>
      expect(
        fixture.mutationRuntime.pendingQueue().model.snapshot().units,
      ).toHaveLength(0),
    );
    expect(
      fetch.mock.calls.map(([url]) => String(url).split("/").at(-1)),
    ).toEqual(ids);
    expect(
      fetch.mock.calls.map(([, init]) => JSON.parse(String(init?.body))),
    ).toMatchObject([
      { base_row_version: 4, client_txn_id: "stable-txn-0" },
      { base_row_version: 4, client_txn_id: "stable-txn-1" },
    ]);
    expect(reader).toHaveBeenCalledTimes(3);
    expect(fixture.recover).toHaveBeenCalledOnce();
    expect(fixture.onIncidentAccessLost).not.toHaveBeenCalled();
    fixture.projection.dispose();
    fixture.mutationRuntime.invalidate({ kind: "runtime_disposed" });
  });
  it("keeps record unavailability and operation denial local during surface confirmation", () => {
    for (const kind of ["authorization_lost", "stale_target"] as const) {
      let thrown: unknown = null;
      try {
        requireWorkbookSurfaceAcceptance({
          kind: "rejected",
          failure: { kind, message: "Operation unavailable" },
        });
      } catch (error) {
        thrown = error;
      }
      // A rejection must surface as local recovery, never pass silently.
      expect(thrown).toBeInstanceOf(WorkbookSurfaceRefreshError);
      expect((thrown as WorkbookSurfaceRefreshError).recovery.kind).toBe(
        "unavailable",
      );
    }
  });
  it("accounts for Assessment versions before echo suppression in either HTTP order", () => {
    for (const view of ["cartulary.view.assessments.v1"])
      for (const order of ["http_first", "socket_first"]) {
        const fixture = projectionFixture();
        const owner = fixture.mutationRuntime.assessmentAuthoring;
        owner.setAuthority({
          actorId: "actor",
          incidentId: fixture.mutationRuntime.scope.incidentId,
          sessionIdentity: "session",
          role: "editor",
          closed: false,
        });
        const observed = vi.spyOn(owner, "acceptVersion");
        const resolved = vi.fn(() => true);
        fixture.projection.registerClientTxnResolver(resolved);
        if (order === "http_first") owner.acceptVersion("assessment", 5);
        fixture.emit({
          kind: "message",
          message: {
            ...serverEnvelope,
            type: "record_changed",
            stream_seq: 1,
            payload: {
              actor_user_id: "user-other",
              record_id: "assessment",
              row_version: 4,
              client_txn_id: "original",
              change_set_id: "accepted",
              changed_field_keys: [],
              affected_views: [
                {
                  view_schema_id: view,
                  change_kind: "invalidate",
                },
              ],
            },
          },
        });
        expect(owner.latestVersion("assessment")).toBe(
          order === "http_first" ? 5 : 4,
        );
        expect(observed.mock.invocationCallOrder.at(-1)).toBeLessThan(
          resolved.mock.invocationCallOrder[0] ?? 0,
        );
        if (order === "socket_first") owner.acceptVersion("assessment", 5);
        expect(owner.latestVersion("assessment")).toBe(5);
        expect(owner.getSnapshot().entries).toEqual([]);
        fixture.projection.dispose();
      }
  });
  it("accounts for detached Evidence and Task Party versions before transaction suppression in either HTTP order", () => {
    for (const view of [
      "cartulary.view.evidence.v1",
      "cartulary.view.task_requests.v1",
    ])
      for (const order of ["http_first", "socket_first"]) {
        const fixture = projectionFixture();
        const owner = fixture.mutationRuntime.explicitPatches;
        owner.setAuthority({
          actorId: "actor",
          incidentId: fixture.mutationRuntime.scope.incidentId,
          sessionIdentity: "session",
          role: "editor",
          closed: false,
        });
        const observed = vi.spyOn(owner, "acceptVersion");
        const resolved = vi.fn(() => true);
        fixture.projection.registerClientTxnResolver(resolved);
        if (order === "http_first") owner.acceptVersion("indicator", 5);
        fixture.emit({
          kind: "message",
          message: {
            ...serverEnvelope,
            type: "record_changed",
            stream_seq: 1,
            payload: {
              actor_user_id: "user-other",
              record_id: "indicator",
              row_version: 4,
              client_txn_id: "original",
              change_set_id: "accepted",
              changed_field_keys: [],
              affected_views: [
                {
                  view_schema_id: view,
                  change_kind: "invalidate",
                },
              ],
            },
          },
        });
        expect(owner.latestVersion("indicator")).toBe(
          order === "http_first" ? 5 : 4,
        );
        expect(observed.mock.invocationCallOrder.at(-1)).toBeLessThan(
          resolved.mock.invocationCallOrder[0] ?? 0,
        );
        if (order === "socket_first") owner.acceptVersion("indicator", 5);
        expect(owner.latestVersion("indicator")).toBe(5);
        expect(owner.getSnapshot().entries).toEqual([]);
        fixture.projection.dispose();
      }
  });
  it("accounts for Indicator socket versions before transaction suppression in either HTTP order", () => {
    for (const order of ["http_first", "socket_first"]) {
      const fixture = projectionFixture();
      const owner = fixture.mutationRuntime.indicatorLifecycle;
      const observed = vi.spyOn(owner, "acceptVersion");
      const resolved = vi.fn(() => true);
      fixture.projection.registerClientTxnResolver(resolved);
      if (order === "http_first") owner.acceptVersion("indicator", 5);
      fixture.emit({
        kind: "message",
        message: {
          ...serverEnvelope,
          type: "record_changed",
          stream_seq: 1,
          payload: {
            actor_user_id: "user-other",
            record_id: "indicator",
            row_version: 4,
            client_txn_id: "original",
            change_set_id: "accepted",
            changed_field_keys: [],
            affected_views: [
              {
                view_schema_id: "cartulary.view.indicators.v1",
                change_kind: "invalidate",
              },
            ],
          },
        },
      });
      expect(owner.latestVersion("indicator")).toBe(
        order === "http_first" ? 5 : 4,
      );
      expect(observed.mock.invocationCallOrder.at(-1)).toBeLessThan(
        resolved.mock.invocationCallOrder[0] ?? 0,
      );
      if (order === "socket_first") owner.acceptVersion("indicator", 5);
      expect(owner.latestVersion("indicator")).toBe(5);
      expect(owner.getSnapshot().entries).toEqual([]);
      fixture.projection.dispose();
    }
  });
  it("accounts for observation affected record versions before transaction suppression in either HTTP order", () => {
    for (const order of ["http_first", "socket_first"]) {
      const fixture = projectionFixture();
      const owner = fixture.mutationRuntime.indicatorObservations;
      owner.setAuthority({
        actorId: "actor",
        incidentId: fixture.mutationRuntime.scope.incidentId,
        sessionIdentity: "session",
        role: "editor",
        closed: false,
      });
      const observed = vi.spyOn(owner, "acceptVersion");
      const resolved = vi.fn(() => true);
      fixture.projection.registerClientTxnResolver(resolved);
      if (order === "http_first") owner.acceptVersion("indicator", 5);
      fixture.emit({
        kind: "message",
        message: {
          ...serverEnvelope,
          type: "record_changed",
          stream_seq: 1,
          payload: {
            actor_user_id: "user-other",
            record_id: "indicator",
            row_version: 4,
            client_txn_id: "original",
            change_set_id: "accepted",
            changed_field_keys: [],
            affected_views: [
              {
                view_schema_id: "cartulary.view.indicators.v1",
                change_kind: "invalidate",
              },
            ],
          },
        },
      });
      expect(owner.latestVersion("indicator")).toBe(
        order === "http_first" ? 5 : 4,
      );
      expect(observed.mock.invocationCallOrder.at(-1)).toBeLessThan(
        resolved.mock.invocationCallOrder[0] ?? 0,
      );
      if (order === "socket_first") owner.acceptVersion("indicator", 5);
      expect(owner.latestVersion("indicator")).toBe(5);
      expect(owner.getSnapshot().entries).toEqual([]);
      fixture.projection.dispose();
    }
  });
  it("waits for an active accepted surface before resuming retained edits", async () => {
    const fixture = projectionFixture();
    fixture.emit({ kind: "authorization_lost" });
    await settle();
    expect(fixture.mutationRuntime.getSnapshot().authPaused).toBe(true);
    expect(fixture.session.reconnect).not.toHaveBeenCalled();
    let accept: (() => void) | undefined;
    const refresh = vi.fn(
      () =>
        new Promise<void>((resolve) => {
          accept = resolve;
        }),
    );
    fixture.projection.registerActiveSurface({
      identity: {
        sheetRef: { kind: "view_schema", id: "cartulary.view.timeline.v2" },
        viewSchemaId: "cartulary.view.timeline.v2",
      },
      applyRecordChanged: () => ({ kind: "applied" }),
      invalidate: vi.fn(),
      refresh,
    });
    expect(refresh).toHaveBeenCalledWith({ reason: "authorization_recovered" });
    expect(fixture.mutationRuntime.getSnapshot().authPaused).toBe(true);
    accept?.();
    await Promise.resolve();
    expect(fixture.mutationRuntime.getSnapshot().authPaused).toBe(false);
    expect(fixture.session.reconnect).toHaveBeenCalledOnce();
    fixture.projection.dispose();

    // An extension workspace mounts no workbook surface. Moving there while
    // recovery waits for a Base read lets the authorized observation settle
    // it, and recovery found on that sheet settles at once.
    const extensionSheet = {
      kind: "extension_workspace",
      extension_profile_id: "network-flow",
      workspace_key: "network_analysis",
    } as const;
    const moved = projectionFixture();
    moved.emit({ kind: "authorization_lost" });
    await settle();
    expect(moved.mutationRuntime.getSnapshot().authPaused).toBe(true);
    moved.projection.setActiveSheet(extensionSheet);
    await settle();
    expect(moved.mutationRuntime.getSnapshot().authPaused).toBe(false);
    expect(moved.session.reconnect).toHaveBeenCalledOnce();
    expect(moved.projection.getReadAuthorization()).toBe(true);
    moved.projection.dispose();
    const extension = projectionFixture();
    extension.projection.setActiveSheet(extensionSheet);
    extension.emit({ kind: "authorization_lost" });
    await settle();
    expect(extension.mutationRuntime.getSnapshot().authPaused).toBe(false);
    expect(extension.session.reconnect).toHaveBeenCalledOnce();
    extension.projection.dispose();
  });
  it("classifies failed surface confirmation without replaying or retrying contract defects", async () => {
    for (const recovery of [
      { kind: "cancelled" },
      { kind: "unavailable", failure: "contract" },
      { kind: "unavailable", failure: "transient" },
      { kind: "session_lost" },
      { kind: "access_lost" },
    ] as const) {
      const fixture = projectionFixture();
      const refresh = vi.fn(async () => {
        throw new WorkbookSurfaceRefreshError(recovery);
      });
      fixture.projection.registerActiveSurface({
        identity: {
          sheetRef: { kind: "view_schema", id: "cartulary.view.timeline.v2" },
          viewSchemaId: "cartulary.view.timeline.v2",
        },
        applyRecordChanged: () => ({ kind: "applied" }),
        invalidate: vi.fn(),
        refresh,
      });
      fixture.emit({ kind: "authorization_lost" });
      await settle();
      expect(refresh).toHaveBeenCalledOnce();
      await fixture.timing.advanceBy(1000);
      await settle();
      // A refusal or transient failure observes authorization again after the
      // bounded delay; only an authoritative observation establishes loss.
      expect(refresh).toHaveBeenCalledTimes(
        recovery.kind === "cancelled" ||
          recovery.kind === "access_lost" ||
          (recovery.kind === "unavailable" && recovery.failure === "transient")
          ? 2
          : 1,
      );
      expect(fixture.recover).toHaveBeenCalledTimes(
        recovery.kind === "access_lost" ||
          (recovery.kind === "unavailable" && recovery.failure === "transient")
          ? 2
          : 1,
      );
      expect(fixture.mutationRuntime.getSnapshot().authPaused).toBe(true);
      expect(fixture.session.reconnect).not.toHaveBeenCalled();
      expect(fixture.onSessionLost).toHaveBeenCalledTimes(
        recovery.kind === "session_lost" ? 1 : 0,
      );
      expect(fixture.onIncidentAccessLost).not.toHaveBeenCalled();
      fixture.projection.dispose();
    }
  });

  it("prompts authentication immediately for revocation while preserving pending work", async () => {
    const recover = vi.fn();
    const fixture = projectionFixture(
      { kind: "view_schema", id: "cartulary.view.timeline.v2" },
      { recover },
    );
    fixture.emit({
      kind: "authorization_revoked",
      scope: "session",
      incidentId: "incident-1",
      reasonCode: "session_revoked",
    });
    expect(fixture.onSessionLost).toHaveBeenCalledOnce();
    expect(fixture.onIncidentAccessLost).not.toHaveBeenCalled();
    expect(fixture.mutationRuntime.getSnapshot().authPaused).toBe(true);
    expect(
      fixture.mutationRuntime.enqueuePatch({
        baseRowVersion: 1,
        changes: [
          {
            field_key: "timeline.activity_synopsis_text",
            value: "Pending through revocation",
          },
        ],
        fieldKey: "timeline.activity_synopsis_text",
        localValue: "Pending through revocation",
        recordId: "record-1",
        rowLabel: "Timeline row",
        surfaceLabel: "Timeline",
        viewSchemaId: "cartulary.view.timeline.v2",
      }),
    ).toMatchObject({ kind: "admitted" });
    const pendingUnits = fixture.mutationRuntime
      .pendingQueue()
      .model.snapshot().units;
    expect(pendingUnits).toHaveLength(1);
    await fixture.timing.advanceBy(30_000);
    expect(recover).not.toHaveBeenCalled();
    expect(fixture.mutationRuntime.getSnapshot().authPaused).toBe(true);
    expect(
      fixture.mutationRuntime.pendingQueue().model.snapshot().units,
    ).toEqual(pendingUnits);
    fixture.projection.dispose();
  });
  it("conceals a revoked incident immediately once and rejects obsolete recovery without ending the account session", async () => {
    let resolveRecovery!: (result: {
      kind: "authorized";
      role: "admin";
      userId: string;
    }) => void;
    const recover = vi.fn(
      () =>
        new Promise<{ kind: "authorized"; role: "admin"; userId: string }>(
          (resolve) => {
            resolveRecovery = resolve;
          },
        ),
    );
    const fixture = projectionFixture(
      { kind: "view_schema", id: "cartulary.view.timeline.v2" },
      { recover },
    );
    const revoked = {
      kind: "authorization_revoked",
      scope: "incident",
      incidentId: "incident-1",
      reasonCode: "incident_access_revoked",
    } as const;
    fixture.emit({ ...revoked, incidentId: "foreign" });
    expect(fixture.mutationInvalidation).not.toHaveBeenCalled();
    fixture.emit({ kind: "authorization_lost" });
    await fixture.timing.advanceBy(1000);
    expect(
      fixture.mutationRuntime.enqueuePatch({
        baseRowVersion: 1,
        changes: [
          {
            field_key: "timeline.activity_synopsis_text",
            value: "Retained private draft",
          },
        ],
        fieldKey: "timeline.activity_synopsis_text",
        localValue: "Retained private draft",
        recordId: "record-1",
        rowLabel: "Timeline row",
        surfaceLabel: "Timeline",
        viewSchemaId: "cartulary.view.timeline.v2",
      }),
    ).toMatchObject({
      kind: "admitted",
      unitId: expect.any(String),
      completion: expect.any(Promise),
    });
    const retainedUnits = fixture.mutationRuntime
      .pendingQueue()
      .model.snapshot().units;
    expect(retainedUnits).toHaveLength(1);
    fixture.emit(revoked);
    expect(fixture.onIncidentAccessLost).toHaveBeenCalledOnce();
    for (const owner of [
      fixture.mutationInvalidation,
      fixture.queryInvalidation,
      fixture.extensionInvalidation,
      fixture.evidenceInvalidation,
      fixture.inspectorInvalidation,
    ]) {
      expect(owner).toHaveBeenLastCalledWith({ kind: "incident_access_lost" });
    }
    const invalidations = fixture.mutationInvalidation.mock.calls.length;
    fixture.emit(revoked);
    fixture.emit({ kind: "authorization_lost" });
    fixture.emit({
      kind: "authorization_revoked",
      scope: "session",
      incidentId: "incident-1",
      reasonCode: "session_expired",
    });
    resolveRecovery({ kind: "authorized", role: "admin", userId: "user-1" });
    await fixture.timing.advanceBy(30000);
    expect(fixture.onIncidentAccessLost).toHaveBeenCalledOnce();
    expect(fixture.onSessionLost).not.toHaveBeenCalled();
    // The revocation made the read in flight obsolete.
    expect(
      fixture.mutationRuntime.incidentAuthority.getSnapshot(),
    ).toMatchObject({ phase: "lost", loss: "incident_access" });
    expect(fixture.mutationInvalidation).toHaveBeenCalledTimes(invalidations);
    expect(fixture.mutationRuntime.getSnapshot().authPaused).toBe(true);
    expect(
      fixture.mutationRuntime.pendingQueue().model.snapshot().units,
    ).toEqual(retainedUnits);
    expect(fixture.session.reconnect).not.toHaveBeenCalled();
    expect(recover).toHaveBeenCalledOnce();
    fixture.projection.dispose();
    expect(fixture.mutationInvalidation).not.toHaveBeenCalledWith({
      kind: "runtime_disposed",
    });
  });

  it("retries every failed authorization observation on a bounded schedule without assuming loss", async () => {
    for (const outcome of [
      { kind: "cancelled" },
      { kind: "unavailable", failure: "contract" },
      { kind: "unavailable", failure: "transient" },
    ] as const) {
      const recover = vi.fn(async () => outcome);
      const fixture = projectionFixture(
        { kind: "view_schema", id: "cartulary.view.timeline.v2" },
        { recover },
      );
      fixture.emit({ kind: "authorization_lost" });
      await fixture.timing.advanceBy(1_000);
      await settle();
      await fixture.timing.advanceBy(1_000);
      await settle();
      expect(recover).toHaveBeenCalledTimes(2);
      expect(
        fixture.mutationRuntime.incidentAuthority.getSnapshot().phase,
      ).toBe("retrying");
      expect(fixture.mutationRuntime.getSnapshot().authPaused).toBe(true);
      expect(fixture.session.reconnect).not.toHaveBeenCalled();
      expect(fixture.onIncidentAccessLost).not.toHaveBeenCalled();
      expect(fixture.onSessionLost).not.toHaveBeenCalled();
      fixture.projection.dispose();
    }
  });

  it("observes authorization after a connection attempt that never opened without suspending work", async () => {
    type Recovered = Awaited<ReturnType<AuthorizationRecoveryPort["recover"]>>;
    const unopened = { kind: "closed_before_open" } as const;

    // One read per attempt, joined by attempts while it is in flight; nothing
    // is suspended while it runs, and an authorized result changes nothing.
    const read = deferred<Recovered>();
    const authorizedRecover = vi.fn(() => read.promise);
    const authorized = projectionFixture(undefined, {
      recover: authorizedRecover,
    });
    authorized.emit(unopened);
    authorized.emit(unopened);
    expect(authorizedRecover).toHaveBeenCalledOnce();
    expect(
      authorized.mutationRuntime.incidentAuthority.getSnapshot().phase,
    ).not.toBe("checking");
    expect(authorized.mutationRuntime.getSnapshot().authPaused).toBe(false);
    expect(authorized.projection.getReadAuthorization()).toBe(true);
    read.resolve({ kind: "authorized", role: "admin", userId: "user-1" });
    await settle();
    expect(authorized.queryInvalidation).not.toHaveBeenCalled();
    expect(authorized.mutationRuntime.getSnapshot().authPaused).toBe(false);
    authorized.emit(unopened);
    await settle();
    expect(authorizedRecover).toHaveBeenCalledTimes(2);
    authorized.projection.dispose();

    // A failed read keeps the observation and schedules no retry of its own.
    const failedRecover = vi.fn(
      async (): Promise<Recovered> => ({
        kind: "unavailable",
        failure: "transient",
      }),
    );
    const failed = projectionFixture(undefined, { recover: failedRecover });
    failed.emit(unopened);
    await settle();
    expect(failedRecover).toHaveBeenCalledOnce();
    expect(failed.timing.pendingTaskCount()).toBe(0);
    expect(failed.mutationRuntime.getSnapshot().authPaused).toBe(false);
    expect(failed.queryInvalidation).not.toHaveBeenCalled();
    expect(failed.onIncidentAccessLost).not.toHaveBeenCalled();
    expect(failed.onSessionLost).not.toHaveBeenCalled();
    failed.projection.dispose();

    // Lost access exits the incident, and a lost session recovers the account
    // session, each once.
    for (const [loss, expected] of [
      ["access_lost", "incident_access_lost"],
      ["session_lost", "session_unavailable"],
    ] as const) {
      const fixture = projectionFixture(undefined, {
        recover: async () => ({ kind: loss }),
      });
      fixture.emit(unopened);
      await settle();
      expect(fixture.queryInvalidation).toHaveBeenLastCalledWith({
        kind: expected,
      });
      expect(fixture.onIncidentAccessLost).toHaveBeenCalledTimes(
        loss === "access_lost" ? 1 : 0,
      );
      expect(fixture.onSessionLost).toHaveBeenCalledTimes(
        loss === "session_lost" ? 1 : 0,
      );
      fixture.emit(unopened);
      await settle();
      expect(fixture.onIncidentAccessLost).toHaveBeenCalledTimes(
        loss === "access_lost" ? 1 : 0,
      );
      expect(fixture.onSessionLost).toHaveBeenCalledTimes(
        loss === "session_lost" ? 1 : 0,
      );
      fixture.projection.dispose();
    }

    // While authorization is uncertain the bounded schedule's read serves.
    const uncertainRecover = vi.fn(
      async (): Promise<Recovered> => ({ kind: "cancelled" }),
    );
    const uncertain = projectionFixture(undefined, {
      recover: uncertainRecover,
    });
    uncertain.emit({ kind: "authorization_lost" });
    await settle();
    const reads = uncertainRecover.mock.calls.length;
    uncertain.emit(unopened);
    await settle();
    expect(uncertainRecover).toHaveBeenCalledTimes(reads);
    uncertain.projection.dispose();
  });

  it("replaces removes and invalidates presence without stale callbacks restoring it", () => {
    const fixture = projectionFixture();
    const p = {
      ...presence("remote", {
        kind: "view_schema",
        id: "cartulary.view.timeline.v2",
      }),
      observed_at: "1970-01-01T00:00:00Z",
      expires_at: "1970-01-01T00:00:10Z",
    };
    const send = (type: string, payload: unknown) =>
      fixture.emit({
        kind: "message",
        message: { ...serverEnvelope, type, payload },
      } as IncidentCollaborationEvent);
    send("presence_snapshot", { presences: [p] });
    const oldExpiry = fixture.timing.pendingCallbacks()[0];
    expect(oldExpiry).toBeTypeOf("function");
    send("presence_delta", {
      delta_kind: "upsert",
      presence: { ...p, sheet_ref: { kind: "saved_view", id: "saved" } },
    });
    expect(fixture.projection.getSnapshot().presence.header.users).toEqual([]);
    fixture.projection.setActiveSheet({ kind: "saved_view", id: "saved" });
    expect(fixture.projection.getSnapshot().presence.header.users).toHaveLength(
      1,
    );
    send("presence_delta", {
      delta_kind: "remove",
      presence: { connection_id: "remote" },
    });
    oldExpiry?.();
    expect(fixture.projection.getSnapshot().presence.header.users).toEqual([]);
    send("presence_snapshot", {
      presences: [{ ...p, sheet_ref: { kind: "saved_view", id: "saved" } }],
    });
    // Any owner's report conceals collaboration state.
    fixture.mutationRuntime.ownerAuthority.reportUncertain(
      fixture.mutationRuntime.ownerAuthority.revision(),
    );
    send("presence_snapshot", { presences: [p] });
    oldExpiry?.();
    expect(fixture.projection.getSnapshot().presence.header.users).toEqual([]);
    fixture.projection.dispose();
  });

  it("excludes the accepted connection before React session attachment catches up", () => {
    const fixture = projectionFixture();
    fixture.emit({
      kind: "established",
      messageType: "hello_ack",
      payload: { connection_id: "accepted-connection" },
    });
    fixture.emit({
      kind: "message",
      message: {
        ...serverEnvelope,
        type: "presence_snapshot",
        payload: {
          presences: [
            presence("accepted-connection", {
              kind: "view_schema",
              id: "cartulary.view.timeline.v2",
            }),
            presence("other-tab", {
              kind: "view_schema",
              id: "cartulary.view.timeline.v2",
            }),
          ],
        },
      },
    } as IncidentCollaborationEvent);
    expect(
      fixture.projection
        .getSnapshot()
        .presence.header.users.map((user) => user.connection_id),
    ).toEqual(["other-tab"]);
    fixture.projection.dispose();
  });
  it("renews one expiry task without rendering keepalive or refreshing queries", async () => {
    const fixture = projectionFixture();
    const mutationBefore = fixture.mutationRuntime.getSnapshot();
    expect(fixture.mutationRuntime.takeSaveAnnouncement()).toBeNull();
    const p = {
      ...presence("remote", {
        kind: "view_schema",
        id: "cartulary.view.timeline.v2",
      }),
      observed_at: "1970-01-01T00:00:00Z",
      expires_at: "1970-01-01T00:00:10Z",
    };
    const send = (payload: unknown) =>
      fixture.emit({
        kind: "message",
        message: { ...serverEnvelope, type: "presence_delta", payload },
      } as IncidentCollaborationEvent);
    send({ delta_kind: "upsert", presence: p });
    const before = fixture.projection.getSnapshot();
    const notify = vi.fn();
    fixture.projection.subscribe(notify);
    const oldExpiry = fixture.timing.pendingCallbacks()[0];
    await fixture.timing.advanceBy(5_000);
    send({
      delta_kind: "upsert",
      presence: { ...p, expires_at: "1970-01-01T00:00:20Z" },
    });
    expect(fixture.projection.getSnapshot()).toBe(before);
    expect(notify).not.toHaveBeenCalled();
    expect(fixture.timing.pendingTaskCount()).toBe(1);
    oldExpiry?.();
    await fixture.timing.advanceBy(14_999);
    expect(fixture.projection.getSnapshot().presence.header.users).toHaveLength(
      1,
    );
    await fixture.timing.advanceBy(1);
    expect(fixture.projection.getSnapshot().presence.header.users).toEqual([]);
    expect(fixture.timing.pendingTaskCount()).toBe(0);
    expect(fixture.queryInvalidation).not.toHaveBeenCalled();
    expect(fixture.mutationInvalidation).not.toHaveBeenCalled();
    expect(fixture.continuityInvalidation).not.toHaveBeenCalled();
    expect(fixture.mutationRuntime.getSnapshot()).toBe(mutationBefore);
    expect(fixture.mutationRuntime.takeSaveAnnouncement()).toBeNull();
    fixture.projection.dispose();
  });

  it("expires after a throttled clock jump and rejects old removal and disposal callbacks", () => {
    const fixture = projectionFixture();
    const p = {
      ...presence("remote", {
        kind: "view_schema",
        id: "cartulary.view.timeline.v2",
      }),
      observed_at: "1970-01-01T00:00:00Z",
      expires_at: "1970-01-01T00:00:10Z",
    };
    const event = {
      kind: "message",
      message: {
        ...serverEnvelope,
        type: "presence_snapshot",
        payload: { presences: [p] },
      },
    } as IncidentCollaborationEvent;
    fixture.emit(event);
    const callbacks = fixture.timing.pendingCallbacks();
    expect(callbacks.length).toBeGreaterThan(0);
    fixture.timing.jumpBy(10_000);
    fixture.projection.refreshPresenceTime();
    expect(fixture.projection.getSnapshot().presence.header.users).toEqual([]);
    for (const callback of callbacks) callback();
    expect(fixture.projection.getSnapshot().presence.header.users).toEqual([]);
    const oldListener = fixture.session.subscribe.mock.calls[0]?.[0];
    expect(oldListener).toBeTypeOf("function");
    fixture.projection.dispose();
    for (const callback of callbacks) callback();
    oldListener?.(event);
    expect(fixture.projection.getSnapshot().presence.header.users).toEqual([]);
    expect(fixture.timing.pendingTaskCount()).toBe(0);
  });

  it("ends repeated access checks when the analyst moves to another view", () => {
    const fixture = projectionFixture();
    const viewChanged = vi.spyOn(
      fixture.mutationRuntime.incidentAuthority,
      "activeViewChanged",
    );
    fixture.projection.setActiveSheet({
      kind: "view_schema",
      id: "cartulary.view.timeline.v2",
    });
    expect(viewChanged).not.toHaveBeenCalled();
    fixture.projection.setActiveSheet({ kind: "saved_view", id: "saved" });
    expect(viewChanged).toHaveBeenCalledOnce();
    fixture.projection.dispose();
  });

  it("invalidates editing cleanup across cell and sheet changes", async () => {
    const fixture = projectionFixture();
    const mark = vi.spyOn(performance, "mark");
    const oldEdit = fixture.projection.beginEditingPresence("row-a", "summary");
    expect(mark).toHaveBeenLastCalledWith(
      "cartulary.workbook.presence_change_accepted",
      {
        detail: {
          sheetRef: { kind: "view_schema", id: "cartulary.view.timeline.v2" },
          recordId: "row-a",
          fieldKey: "summary",
          mode: "editing",
        },
      },
    );
    fixture.projection.publishFocusedCell("row-a", "summary");
    expect(mark).toHaveBeenCalledTimes(1);
    await fixture.timing.advanceBy(150);
    expect(fixture.session.publishPresence).toHaveBeenLastCalledWith(
      expect.objectContaining({
        mode: "editing",
        record_id: "row-a",
        field_key: "summary",
      }),
    );
    fixture.projection.publishFocusedCell("row-b", "details");
    oldEdit();
    await fixture.timing.advanceBy(150);
    expect(fixture.session.publishPresence).toHaveBeenLastCalledWith(
      expect.objectContaining({ mode: "viewing", record_id: "row-b" }),
    );
    const release = fixture.projection.beginEditingPresence("row-b", "details");
    fixture.projection.setActiveSheet({ kind: "saved_view", id: "saved" });
    expect(mark).toHaveBeenLastCalledWith(
      "cartulary.workbook.presence_change_accepted",
      {
        detail: {
          sheetRef: { kind: "saved_view", id: "saved" },
          recordId: null,
          fieldKey: null,
          mode: "viewing",
        },
      },
    );
    release();
    await fixture.timing.advanceBy(150);
    expect(fixture.session.publishPresence).toHaveBeenLastCalledWith({
      mode: "viewing",
      sheet_ref: { kind: "saved_view", id: "saved" },
    });
    fixture.projection.dispose();
    mark.mockRestore();
  });
  it("keeps base and saved-view presence exact, keyed, sorted, and self-free", () => {
    const fixture = projectionFixture();
    fixture.emit({
      kind: "message",
      message: {
        ...serverEnvelope,
        type: "presence_snapshot",
        payload: {
          presences: [
            presence("self-connection", {
              kind: "view_schema",
              id: "cartulary.view.timeline.v2",
            }),
            presence("z-connection", {
              kind: "view_schema",
              id: "cartulary.view.timeline.v2",
            }),
            presence("a-connection", {
              kind: "view_schema",
              id: "cartulary.view.timeline.v2",
            }),
            presence("saved-connection", {
              kind: "saved_view",
              id: "saved-view-1",
            }),
          ],
        },
      },
    } as IncidentCollaborationEvent);

    expect(
      fixture.projection
        .getSnapshot()
        .presence.header.users.map((entry) => entry.connection_id),
    ).toEqual(["a-connection", "z-connection"]);

    fixture.projection.setActiveSheet({
      kind: "saved_view",
      id: "saved-view-1",
    });
    expect(
      fixture.projection
        .getSnapshot()
        .presence.header.users.map((entry) => entry.connection_id),
    ).toEqual(["saved-connection"]);
    fixture.projection.dispose();
  });

  it.each([
    "cartulary.view.timeline.v2",
    "cartulary.view.hosts.v1",
    "cartulary.view.assessments.v1",
    "cartulary.view.notes.v1",
  ])("routes record changes through the active %s renderer port", (viewId) => {
    const fixture = projectionFixture({ kind: "view_schema", id: viewId });
    const applyRecordChanged = vi.fn(() => ({ kind: "applied" as const }));
    const port: WorkbookActiveSurfacePort = {
      identity: {
        sheetRef: { kind: "view_schema", id: viewId },
        viewSchemaId: viewId,
      },
      applyRecordChanged,
      invalidate: vi.fn(),
      refresh: vi.fn(async () => undefined),
    };
    fixture.projection.registerActiveSurface(port);
    fixture.emit({
      kind: "message",
      message: {
        ...serverEnvelope,
        type: "record_changed",
        stream_seq: 1,
        payload: {
          record_id: "record-1",
          row_version: 2,
          change_set_id: "change-1",
          client_txn_id: "remote-1",
          actor_user_id: "user-other",
          changed_field_keys: ["field.one"],
          affected_views: [
            {
              view_schema_id: viewId,
              change_kind: "patch",
              patch_cells: {
                record_id: "record-1",
                row_version: 2,
                cells: { "field.one": { value: "remote" } },
              },
            },
          ],
        },
      },
    } as IncidentCollaborationEvent);

    expect(applyRecordChanged).toHaveBeenCalledOnce();
    fixture.projection.dispose();
  });

  it("refreshes invalidations and resets before releasing replay", async () => {
    const fixture = projectionFixture();
    const refresh = vi.fn(async () => undefined);
    fixture.projection.registerActiveSurface({
      identity: {
        sheetRef: {
          kind: "view_schema",
          id: "cartulary.view.timeline.v2",
        },
        viewSchemaId: "cartulary.view.timeline.v2",
      },
      applyRecordChanged: () => ({ kind: "refresh_required" }),
      invalidate: vi.fn(),
      refresh,
    });
    fixture.emit({
      kind: "message",
      message: {
        ...serverEnvelope,
        type: "record_changed",
        stream_seq: 2,
        payload: {
          record_id: "record-1",
          row_version: 2,
          change_set_id: "change-2",
          client_txn_id: "remote-2",
          actor_user_id: "user-other",
          changed_field_keys: [],
          affected_views: [
            {
              view_schema_id: "cartulary.view.timeline.v2",
              change_kind: "invalidate",
            },
          ],
        },
      },
    } as IncidentCollaborationEvent);
    fixture.emit({
      kind: "reset_required",
      generation: 3,
      reason: "sequence_gap",
    });
    await Promise.resolve();
    await Promise.resolve();
    expect(refresh).toHaveBeenCalledTimes(2);
    expect(fixture.session.completeReset).toHaveBeenCalledWith(3);
    fixture.projection.dispose();
  });

  it("routes typed invalidation and pauses replay on authorization loss and closure", () => {
    const fixture = projectionFixture();
    const invalidate = vi.fn(() => {
      fixture.cleanupOrder.push("active-query");
    });
    const applyRecordChanged = vi.fn(() => ({ kind: "applied" as const }));
    fixture.projection.registerActiveSurface({
      identity: {
        sheetRef: {
          kind: "view_schema",
          id: "cartulary.view.timeline.v2",
        },
        viewSchemaId: "cartulary.view.timeline.v2",
      },
      applyRecordChanged,
      invalidate,
      refresh: vi.fn(async () => undefined),
    });

    fixture.emit({ kind: "authorization_lost" });
    expect(invalidate).toHaveBeenNthCalledWith(1, {
      kind: "session_unavailable",
    });
    // Suspension resets nothing that holds attachment (D-2); the runtime's
    // suspension conceals the inspector, continuity, Evidence and extension
    // workspaces, whose availability stays (D-12).
    expect(fixture.cleanupOrder).toEqual(["mutation", "query", "active-query"]);
    expect(fixture.mutationRuntime.getSnapshot().authPaused).toBe(true);
    fixture.emit({
      kind: "message",
      message: {
        ...serverEnvelope,
        payload: {
          actor_user_id: "user-other",
          affected_views: [
            {
              change_kind: "invalidate",
              view_schema_id: "cartulary.view.timeline.v2",
            },
          ],
          change_set_id: "change-after-loss",
          changed_field_keys: [],
          client_txn_id: "remote-after-loss",
          record_id: "record-1",
          row_version: 2,
        },
        stream_seq: 2,
        type: "record_changed",
      },
    });
    expect(applyRecordChanged).not.toHaveBeenCalled();
    fixture.cleanupOrder.length = 0;
    fixture.emit({ kind: "incident_closed" });
    // Closure withdraws write admission only (REQ-03-100): reads stay
    // authorized and readable authoring stays in place.
    expect(invalidate).toHaveBeenCalledOnce();
    expect(fixture.cleanupOrder).toEqual(["mutation"]);
    fixture.projection.dispose();
    fixture.projection.dispose();

    const confirmed = projectionFixture();
    const surfaceInvalidation = vi.fn();
    confirmed.projection.registerActiveSurface({
      identity: {
        sheetRef: { kind: "view_schema", id: "cartulary.view.timeline.v2" },
        viewSchemaId: "cartulary.view.timeline.v2",
      },
      applyRecordChanged: vi.fn(() => ({ kind: "applied" as const })),
      invalidate: surfaceInvalidation,
      refresh: vi.fn(async () => undefined),
    });
    confirmed.emit({ kind: "incident_closed" });
    expect(confirmed.mutationInvalidation).toHaveBeenCalledExactlyOnceWith({
      kind: "incident_closed",
    });
    for (const owner of [
      surfaceInvalidation,
      confirmed.queryInvalidation,
      confirmed.extensionInvalidation,
      confirmed.inspectorInvalidation,
      confirmed.continuityInvalidation,
      confirmed.evidenceInvalidation,
    ])
      expect(owner).not.toHaveBeenCalled();
    expect(confirmed.projection.getReadAuthorization()).toBe(true);
    expect(confirmed.mutationRuntime.getSnapshot().authPaused).toBe(false);
    confirmed.projection.dispose();
  });

  it("recovers authorization through the injected port and keeps role downgrades read-only", async () => {
    const fixture = projectionFixture(
      { kind: "view_schema", id: "cartulary.view.timeline.v2" },
      {
        recover: vi.fn<AuthorizationRecoveryPort["recover"]>(async () => ({
          kind: "authorized",
          role: "viewer",
          userId: "user-viewer",
        })),
      },
    );
    const refresh = vi
      .fn(async () => undefined)
      .mockRejectedValueOnce(
        new WorkbookSurfaceRefreshError({ kind: "cancelled" }),
      );
    fixture.projection.registerActiveSurface({
      identity: {
        sheetRef: {
          kind: "view_schema",
          id: "cartulary.view.timeline.v2",
        },
        viewSchemaId: "cartulary.view.timeline.v2",
      },
      applyRecordChanged: () => ({ kind: "applied" }),
      invalidate: vi.fn(),
      refresh,
    });

    const observed: boolean[] = [];
    fixture.projection.subscribe(() =>
      observed.push(fixture.projection.getReadAuthorization()),
    );
    expect(fixture.projection.getReadAuthorization()).toBe(true);
    fixture.emit({ kind: "authorization_lost" });
    expect(fixture.projection.getReadAuthorization()).toBe(false);
    await settle();

    // A confirmed viewer role can precede attachment of the read owner.
    // Retry the read without invalidating that newly attached role again.
    expect(fixture.projection.getReadAuthorization()).toBe(false);
    expect(fixture.session.reconnect).not.toHaveBeenCalled();
    await fixture.timing.advanceBy(1_000);
    await settle();
    expect(fixture.recover).toHaveBeenCalledOnce();
    expect(refresh).toHaveBeenCalledTimes(2);
    expect(
      fixture.mutationRuntime.incidentAuthority.getSnapshot(),
    ).toMatchObject({
      phase: "accepted",
      observation: { role: "viewer", userId: "user-viewer" },
    });
    // Neither suspension (D-2) nor write-role loss resets the inspector:
    // readable authoring stays in place with its commands unavailable.
    expect(fixture.inspectorInvalidation).not.toHaveBeenCalled();
    expect(refresh).toHaveBeenCalledWith({
      reason: "authorization_recovered",
    });
    expect(fixture.mutationRuntime.getSnapshot().authPaused).toBe(true);
    expect(fixture.session.reconnect).toHaveBeenCalledOnce();
    expect(fixture.projection.getReadAuthorization()).toBe(true);
    expect(observed).toContain(false);
    expect(observed.at(-1)).toBe(true);
    fixture.projection.dispose();
    expect(fixture.projection.getReadAuthorization()).toBe(false);
  });

  it("keeps the authorization epoch across stream re-establishment and advances it for a role change found by an authoritative read", async () => {
    const fixture = projectionFixture(
      { kind: "view_schema", id: "cartulary.view.timeline.v2" },
      {
        recover: vi
          .fn<AuthorizationRecoveryPort["recover"]>()
          .mockResolvedValueOnce({
            kind: "authorized",
            role: "editor",
            userId: "user-1",
          })
          .mockResolvedValue({
            kind: "authorized",
            role: "viewer",
            userId: "user-1",
          }),
      },
    );
    const refresh = vi.fn(async () => undefined);
    fixture.projection.registerActiveSurface({
      identity: {
        sheetRef: {
          kind: "view_schema",
          id: "cartulary.view.timeline.v2",
        },
        viewSchemaId: "cartulary.view.timeline.v2",
      },
      applyRecordChanged: () => ({ kind: "applied" }),
      invalidate: vi.fn(),
      refresh,
    });
    fixture.mutationRuntime.setSessionIdentity("session-1");
    fixture.mutationRuntime.setIncidentClosed(false);
    await fixture.mutationRuntime.incidentAuthority.refresh();
    const established = fixture.mutationRuntime.authorizationEpoch;

    // hello_ack and resume_ack carry no authority; re-establishing the stream
    // keeps the authority lifetime even though writes may resume.
    fixture.emit({
      kind: "established",
      messageType: "hello_ack",
      payload: { connection_id: "first-connection" },
    });
    fixture.emit({
      kind: "established",
      messageType: "resume_ack",
      payload: { status: "replayed" },
    });
    expect(fixture.mutationRuntime.authorizationEpoch).toBe(established);
    expect(fixture.mutationRuntime.getSnapshot().authPaused).toBe(false);

    // The role was reduced while the socket was away. The server admits the
    // reconnect, so the change surfaces when an operation denial requests an
    // authoritative read.
    fixture.mutationRuntime.ownerAuthority.reportUncertain(
      fixture.mutationRuntime.ownerAuthority.revision(),
    );
    const requested = fixture.mutationRuntime.authorizationEpoch;
    expect(requested).toBeGreaterThan(established);
    expect(fixture.mutationRuntime.getSnapshot().authPaused).toBe(true);
    await vi.waitFor(() =>
      expect(fixture.session.reconnect).toHaveBeenCalledOnce(),
    );
    expect(fixture.mutationInvalidation).toHaveBeenCalledWith({
      kind: "incident_role_changed",
      role: "viewer",
    });
    expect(fixture.inspectorInvalidation).not.toHaveBeenCalled();
    // The runtime composes the observed role itself.
    expect(fixture.mutationRuntime.recordReadScope?.actorId).toBe("user-1");
    const downgraded = fixture.mutationRuntime.authorizationEpoch;
    expect(downgraded).toBeGreaterThan(requested);

    // The read-only role keeps writes paused; its own reconnect adds nothing.
    fixture.emit({
      kind: "established",
      messageType: "hello_ack",
      payload: { connection_id: "second-connection" },
    });
    expect(fixture.mutationRuntime.authorizationEpoch).toBe(downgraded);
    expect(fixture.mutationRuntime.getSnapshot().authPaused).toBe(true);
    expect(fixture.projection.getReadAuthorization()).toBe(true);
    fixture.projection.dispose();
  });

  it("disposes shell projections without disposing the borrowed mutation runtime", () => {
    const fixture = projectionFixture();
    fixture.projection.dispose();
    expect(fixture.mutationInvalidation).not.toHaveBeenCalledWith({
      kind: "runtime_disposed",
    });
  });

  it("confirms access loss without replay and applies no late observation after disposal", async () => {
    let resolveRecovery:
      | ((result: { readonly kind: "access_lost" }) => void)
      | undefined;
    const recovery = new Promise<{ readonly kind: "access_lost" }>(
      (resolve) => {
        resolveRecovery = resolve;
      },
    );
    const recover = vi.fn(() => recovery);
    const fixture = projectionFixture(
      { kind: "view_schema", id: "cartulary.view.timeline.v2" },
      {
        recover,
      },
    );

    fixture.emit({ kind: "authorization_lost" });
    await fixture.timing.advanceBy(1_000);
    // The observation must be in flight, so its late result follows disposal.
    expect(recover).toHaveBeenCalledTimes(1);
    fixture.projection.dispose();
    fixture.projection.dispose();
    const invalidations = fixture.queryInvalidation.mock.calls.length;
    resolveRecovery?.({ kind: "access_lost" });
    await settle();

    // The retained runtime records the loss; the disposed coordinator applies
    // nothing for it.
    expect(fixture.mutationRuntime.incidentAuthority.getSnapshot().loss).toBe(
      "incident_access",
    );
    expect(fixture.queryInvalidation).toHaveBeenCalledTimes(invalidations);
    expect(fixture.session.reconnect).not.toHaveBeenCalled();
  });

  it("clears protected owners again when recovery confirms incident access loss", async () => {
    const fixture = projectionFixture(
      { kind: "view_schema", id: "cartulary.view.timeline.v2" },
      {
        recover: async () => ({ kind: "access_lost" }),
      },
    );

    fixture.emit({ kind: "authorization_lost" });
    await settle();

    expect(fixture.queryInvalidation).toHaveBeenLastCalledWith({
      kind: "incident_access_lost",
    });
    expect(fixture.extensionInvalidation).toHaveBeenLastCalledWith({
      kind: "incident_access_lost",
    });
    expect(fixture.evidenceInvalidation).toHaveBeenLastCalledWith({
      kind: "incident_access_lost",
    });
    expect(fixture.onIncidentAccessLost).toHaveBeenCalledOnce();
    expect(fixture.session.reconnect).not.toHaveBeenCalled();
    fixture.projection.dispose();
  });

  it("rejects duplicate transactions and reconciles an inactive surface on registration", async () => {
    const fixture = projectionFixture();
    const observed = vi.spyOn(
      fixture.mutationRuntime,
      "observeTimelineVersion",
    );
    const resolved = vi.fn(
      (clientTxnId: string | null | undefined) =>
        clientTxnId === "resolved-txn",
    );
    fixture.projection.registerClientTxnResolver(resolved);
    const event: IncidentCollaborationEvent = {
      kind: "message",
      message: {
        ...serverEnvelope,
        payload: {
          actor_user_id: "user-other",
          affected_views: [
            {
              change_kind: "invalidate",
              view_schema_id: "cartulary.view.timeline.v2",
            },
          ],
          change_set_id: "change-1",
          changed_field_keys: [],
          client_txn_id: "resolved-txn",
          record_id: "record-1",
          row_version: 2,
        },
        stream_seq: 1,
        type: "record_changed",
      },
    };
    fixture.emit(event);
    expect(resolved).toHaveBeenCalledWith("resolved-txn");
    expect(observed).toHaveBeenCalledWith("record-1", 2);
    expect(observed.mock.invocationCallOrder[0]).toBeLessThan(
      resolved.mock.invocationCallOrder[0] ?? 0,
    );
    expect(fixture.mutationRuntime.history.latestVersion("record-1")).toBe(2);

    fixture.projection.registerClientTxnResolver(() => false);
    if (event.kind !== "message" || event.message.type !== "record_changed") {
      throw new Error("invalid record-changed fixture");
    }
    fixture.emit({
      ...event,
      message: {
        ...event.message,
        payload: { ...event.message.payload, client_txn_id: "remote-txn" },
      },
    });
    const refresh = vi.fn(async () => undefined);
    fixture.projection.registerActiveSurface({
      applyRecordChanged: vi.fn(() => ({ kind: "applied" as const })),
      identity: {
        sheetRef: {
          id: "cartulary.view.timeline.v2",
          kind: "view_schema",
        },
        viewSchemaId: "cartulary.view.timeline.v2",
      },
      invalidate: vi.fn(),
      refresh,
    });
    await Promise.resolve();
    expect(refresh).toHaveBeenCalledWith({
      reason: "inactive_surface_reconciliation",
    });
    fixture.projection.dispose();
  });

  it("retries reset refresh and settles only after synchronization succeeds", async () => {
    const fixture = projectionFixture();
    const refresh = vi
      .fn<() => Promise<void>>()
      .mockRejectedValueOnce(new Error("offline"))
      .mockResolvedValueOnce(undefined);
    fixture.projection.registerActiveSurface({
      applyRecordChanged: () => ({ kind: "applied" }),
      identity: {
        sheetRef: {
          id: "cartulary.view.timeline.v2",
          kind: "view_schema",
        },
        viewSchemaId: "cartulary.view.timeline.v2",
      },
      invalidate: vi.fn(),
      refresh,
    });
    fixture.emit({
      generation: 8,
      kind: "reset_required",
      reason: "sequence_gap",
    });
    await settle();
    expect(fixture.session.completeReset).not.toHaveBeenCalled();
    expect(fixture.timing.pendingTaskCount()).toBe(1);
    await fixture.timing.advanceBy(1_000);
    expect(refresh).toHaveBeenCalledTimes(2);
    expect(fixture.session.completeReset).toHaveBeenCalledWith(8);
    fixture.projection.dispose();

    const timeline = "cartulary.view.timeline.v2";
    const hosts = "cartulary.view.hosts.v1";
    const surface = (
      id: string,
      refresh: () => Promise<void>,
    ): WorkbookActiveSurfacePort => ({
      identity: { sheetRef: { kind: "view_schema", id }, viewSchemaId: id },
      applyRecordChanged: () => ({ kind: "applied" }),
      invalidate: vi.fn(),
      refresh,
    });

    // No renderer, or an obsolete sheet's renderer, cannot acknowledge a read.
    for (const mismatched of [false, true]) {
      const missing = projectionFixture();
      const obsoleteRefresh = vi.fn(async () => undefined);
      if (mismatched)
        missing.projection.registerActiveSurface(
          surface(hosts, obsoleteRefresh),
        );
      missing.emit({
        generation: 9,
        kind: "reset_required",
        reason: "resume_reset",
      });
      await missing.timing.advanceBy(2_000);
      expect(missing.session.completeReset).not.toHaveBeenCalled();
      expect(obsoleteRefresh).not.toHaveBeenCalled();
      expect(missing.timing.pendingTaskCount()).toBe(0);
      const accepted = deferred<void>();
      const currentRefresh = vi.fn(() => accepted.promise);
      missing.projection.registerActiveSurface(
        surface(timeline, currentRefresh),
      );
      expect(currentRefresh).toHaveBeenCalledExactlyOnceWith({
        reason: "resume_reset",
      });
      expect(missing.session.completeReset).not.toHaveBeenCalled();
      accepted.resolve();
      await Promise.resolve();
      expect(missing.session.completeReset).toHaveBeenCalledExactlyOnceWith(9);
      missing.projection.dispose();
    }

    // Replacement and detach/reattach invalidate even a successful old read.
    for (const detach of [false, true]) {
      const replaced = projectionFixture();
      const oldRead = deferred<void>();
      const oldPort = surface(timeline, () => oldRead.promise);
      const unregister = replaced.projection.registerActiveSurface(oldPort);
      replaced.emit({
        generation: 10,
        kind: "reset_required",
        reason: "sequence_gap",
      });
      if (detach) {
        unregister();
        oldRead.resolve();
        await Promise.resolve();
        expect(replaced.session.completeReset).not.toHaveBeenCalled();
      }
      const currentRead = deferred<void>();
      const currentRefresh = vi.fn(() => currentRead.promise);
      replaced.projection.registerActiveSurface(
        surface(timeline, currentRefresh),
      );
      unregister(); // An obsolete disposer must not unregister the replacement.
      oldRead.resolve();
      await Promise.resolve();
      expect(replaced.session.completeReset).not.toHaveBeenCalled();
      expect(currentRefresh).toHaveBeenCalledExactlyOnceWith({
        reason: "sequence_gap",
      });
      currentRead.resolve();
      await Promise.resolve();
      expect(replaced.session.completeReset).toHaveBeenCalledExactlyOnceWith(
        10,
      );
      replaced.projection.dispose();
    }

    const switched = projectionFixture();
    const timelineRead = deferred<void>();
    switched.projection.registerActiveSurface(
      surface(timeline, () => timelineRead.promise),
    );
    switched.emit({
      generation: 11,
      kind: "reset_required",
      reason: "resume_reset",
    });
    switched.projection.setActiveSheet({ kind: "view_schema", id: hosts });
    timelineRead.resolve();
    await Promise.resolve();
    expect(switched.session.completeReset).not.toHaveBeenCalled();
    const hostsRead = deferred<void>();
    const hostsRefresh = vi.fn(() => hostsRead.promise);
    switched.projection.registerActiveSurface(surface(hosts, hostsRefresh));
    expect(hostsRefresh).toHaveBeenCalledExactlyOnceWith({
      reason: "resume_reset",
    });
    hostsRead.resolve();
    await Promise.resolve();
    expect(switched.session.completeReset).toHaveBeenCalledExactlyOnceWith(11);
    // The prior sheet still owes its own refresh when revisited.
    switched.projection.setActiveSheet({ kind: "view_schema", id: timeline });
    const revisit = vi.fn(async () => undefined);
    switched.projection.registerActiveSurface(surface(timeline, revisit));
    await Promise.resolve();
    expect(revisit).toHaveBeenCalledExactlyOnceWith({
      reason: "inactive_surface_reconciliation",
    });
    switched.projection.dispose();

    for (const stop of [
      "new_reset",
      "session",
      "authorization",
      "closed",
      "dispose",
    ] as const) {
      const cancelled = projectionFixture();
      const staleRead = deferred<void>();
      const freshRead = deferred<void>();
      const refresh = vi
        .fn<() => Promise<void>>()
        .mockReturnValueOnce(staleRead.promise)
        .mockReturnValueOnce(freshRead.promise);
      cancelled.projection.registerActiveSurface(surface(timeline, refresh));
      cancelled.emit({
        generation: 12,
        kind: "reset_required",
        reason: "sequence_gap",
      });
      if (stop === "new_reset")
        cancelled.emit({
          generation: 13,
          kind: "reset_required",
          reason: "resume_reset",
        });
      else if (stop === "session")
        cancelled.projection.attachSession({
          ...cancelled.session,
          subscribe: () => () => undefined,
        });
      else if (stop === "authorization")
        cancelled.emit({ kind: "authorization_lost" });
      else if (stop === "closed") cancelled.emit({ kind: "incident_closed" });
      else cancelled.projection.dispose();
      staleRead.resolve();
      await settle();
      expect(cancelled.session.completeReset).not.toHaveBeenCalled();
      if (stop === "new_reset") {
        freshRead.resolve();
        await Promise.resolve();
        expect(cancelled.session.completeReset).toHaveBeenCalledExactlyOnceWith(
          13,
        );
      }
      cancelled.projection.dispose();
      expect(cancelled.timing.pendingTaskCount()).toBe(0);
    }
  });

  it("cancels late authorization recovery when the incident closes", async () => {
    let resolveRecovery:
      | ((result: {
          readonly kind: "authorized";
          readonly role: "admin";
          readonly userId: string;
        }) => void)
      | undefined;
    const recovery = new Promise<{
      readonly kind: "authorized";
      readonly role: "admin";
      readonly userId: string;
    }>((resolve) => {
      resolveRecovery = resolve;
    });
    const fixture = projectionFixture(undefined, { recover: () => recovery });
    fixture.emit({ kind: "authorization_lost" });
    await fixture.timing.advanceBy(1_000);
    fixture.emit({ kind: "incident_closed" });
    resolveRecovery?.({ kind: "authorized", role: "admin", userId: "user-1" });
    await settle();
    expect(fixture.mutationRuntime.getSnapshot().authPaused).toBe(true);
    expect(fixture.session.reconnect).not.toHaveBeenCalled();
    expect(fixture.timing.pendingTaskCount()).toBe(0);
    fixture.projection.dispose();
  });
});
