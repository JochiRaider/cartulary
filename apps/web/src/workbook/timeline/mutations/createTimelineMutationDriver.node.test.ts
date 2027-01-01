import { timelineViewSchemaId } from "@cartulary/view-contracts";
import { afterEach, expect, it, vi } from "vitest";
import { deferred } from "../../../testing/fetchMockTestSupport";
import { timelineRow } from "../../../testing/workbookFixtureData";
import type { RecordPatchOutcome } from "../../adapters/workbookRecordPatchTransport";
import type { WorkbookPendingMutationPort } from "../../ports/WorkbookPendingMutationPort";
import { createWorkbookMutationRuntime } from "../../runtime/createWorkbookMutationRuntime";
import {
  buildStableMutationSignature,
  pendingCellWriteKey,
} from "../../runtime/pending/workbookPendingQueue";
import type { WorkbookMutationRuntime } from "../../runtime/WorkbookMutationRuntime";
import { createTimelineEditorDraftRegistry } from "../editing/useTimelineEditorDraftRegistry";
import { inputFocusKey } from "../models/timelineFieldRegistry";
import { planTimelineConflictPlace } from "../models/timelineMutationDriverPlans";
import {
  buildCollectionPatchIntent,
  buildScalarPatchIntent,
} from "../models/timelineMutationIntents";
import { timelinePendingSavesRefsFor } from "../models/timelinePendingSaves";
import { rowFromApi } from "../models/timelineRowModel";
import type { TimelineMutationDriverPorts } from "./createTimelineMutationDriver";
import { timelineMutationOwnerFor } from "./WorkbookTimelineMutationOwner";

const recordId = "20000000-0000-4000-8000-000000000002";
const runtimes: WorkbookMutationRuntime[] = [];
afterEach(() => {
  for (const runtime of runtimes.splice(0))
    runtime.invalidate({ kind: "runtime_disposed" });
});

type Execution = Awaited<ReturnType<WorkbookPendingMutationPort["execute"]>>;

function apiRow(rowVersion: number, synopsis = "Saved synopsis") {
  return {
    ...timelineRow({
      recordId,
      rowVersion,
      captureState: "rough",
      rawActivityText: "Saved raw",
      activitySynopsisText: synopsis,
    }),
    view_schema_id: timelineViewSchemaId,
  };
}

function fixture() {
  let sequence = 0;
  const ids = { create: (prefix: string) => `${prefix}-${++sequence}` };
  const first = deferred<Execution>();
  const second = deferred<Execution>();
  const execute = vi
    .fn<WorkbookPendingMutationPort["execute"]>()
    .mockReturnValueOnce(first.promise)
    .mockReturnValueOnce(second.promise);
  const runtime = createWorkbookMutationRuntime(
    { incidentId: "incident", clientInstanceId: "client" },
    ids,
    { execute },
  );
  runtimes.push(runtime);
  const owner = timelineMutationOwnerFor(runtime);
  const saved = rowFromApi(apiRow(1));
  const rowsRef = { current: [saved] };
  const pending = timelinePendingSavesRefsFor(runtime, runtime.pendingQueue());
  const drafts = createTimelineEditorDraftRegistry(
    runtime.localDraftsForSurface(timelineViewSchemaId),
    owner.capture,
  );
  const registerMutationConflict = vi
    .fn<TimelineMutationDriverPorts["registerMutationConflict"]>()
    .mockReturnValue(true);
  const ports: TimelineMutationDriverPorts = {
    mutationRuntime: runtime,
    pendingSavesRefs: pending,
    rowsRef,
    sheetRef: { kind: "view_schema", id: timelineViewSchemaId },
    mutationCommands: {
      createLogicalActionId: () => ids.create("ordinary"),
      createConflictRecoveryId: () => ids.create("recovery"),
    },
    applyAcceptedRowMutation: (_key, value) => {
      const row = rowFromApi(value.row);
      rowsRef.current = [row];
      return row;
    },
    settleEditorRevisions: drafts.settleRevisions,
    batchAuthoring: drafts.batch,
    captureEditorDrafts: drafts.captureRow,
    acceptEditorPredecessor: drafts.acceptPredecessor,
    clearViewportContinuity: vi.fn(),
    conflictQueueRef: { current: {} },
    registerMutationConflict,
    latestCommittedTimelineRow: (id) =>
      rowsRef.current.find((row) => row.recordId === id) ?? null,
    loadRows: async () => {},
    postMutationQueryRefreshRequired: false,
    publishPendingQueueState: vi.fn(),
    recordWorkbookTiming: vi.fn(),
    setRefreshError: vi.fn(),
    setMutationError: vi.fn(),
    rowStoreCommands: {
      replaceRows: (rows) => {
        rowsRef.current = rows;
      },
      updateRows: (update) => {
        rowsRef.current = update(rowsRef.current);
      },
    },
  };
  owner.configureReader(async () => apiRow(1));
  owner.attach(() => ports);
  const current = () => {
    const row = rowsRef.current.find((row) => row.recordId === recordId);
    if (!row) throw new Error("Missing the saved row");
    return row;
  };
  const admit = (
    surface: "grid" | "inspector",
    payloadIntent: Parameters<
      typeof owner.enqueuePendingReplayUnit
    >[0]["payloadIntent"],
    rowSnapshot: ReturnType<typeof current>,
    clientTxnId: string,
  ) =>
    owner.enqueuePendingReplayUnit({
      id: `pending-${clientTxnId}`,
      kind: "patch",
      source: "autosave",
      incidentId: "incident",
      clientInstanceId: "client",
      viewSchemaId: timelineViewSchemaId,
      rowKey: saved.key,
      recordId,
      clientTxnId,
      payloadIntent,
      coalesceKey: `record:${recordId}`,
      enqueueOrder: pending.pendingReplayOrderRef.current++,
      operationClass: "hot_path",
      status: "queued",
      mutationSignature: JSON.stringify([
        buildStableMutationSignature(payloadIntent),
        clientTxnId,
      ]),
      surface,
      rowSnapshot,
      continueOnFreshDraft: false,
      detectAutoResolution: true,
      viewportContinuityToken: undefined,
    });
  /** A grid edit of one scalar field, as its cell editor commits it. */
  const editInGrid = (
    field: "activitySynopsisText" | "rawActivityText",
    value: string,
    waiting?: Parameters<typeof buildScalarPatchIntent>[2],
  ) => {
    drafts.setDraft(
      { rowKey: saved.key, field, surface: "grid" },
      value,
      current(),
      true,
    );
    const authored = drafts.materializeRow(current(), { surface: "grid" });
    rowsRef.current = [authored];
    const clientTxnId = ids.create("ordinary");
    const payloadIntent = buildScalarPatchIntent(
      authored,
      clientTxnId,
      waiting,
    );
    if (!payloadIntent) throw new Error("Expected a scalar change");
    return admit("grid", payloadIntent, authored, clientTxnId);
  };
  /** A tag added in the Inspector, as its collection input commits it. */
  const tagInInspector = (tag: string) => {
    drafts.setDraft(
      { rowKey: saved.key, field: "tags", surface: "inspector" },
      tag,
    );
    const clientTxnId = ids.create("ordinary");
    const payloadIntent = buildCollectionPatchIntent(
      "timeline.tags",
      tag,
      clientTxnId,
    );
    if (!payloadIntent) throw new Error("Expected a tag action");
    const committed = current();
    return admit(
      "inspector",
      payloadIntent,
      { ...committed, values: { ...committed.committedValues } },
      clientTxnId,
    );
  };
  /** The saved row a colleague's write leaves, as it reaches the grid. */
  const observe = (row: ReturnType<typeof apiRow>) => {
    runtime.explicitPatches.acceptRow(row);
    rowsRef.current = [rowFromApi(row)];
  };
  return {
    editInGrid,
    execute,
    first,
    observe,
    pending,
    registerMutationConflict,
    runtime,
    saved,
    second,
    tagInInspector,
  };
}

const fieldKeys = {
  rawActivityText: "timeline.raw_activity_text",
  tags: "timeline.tags",
} as const;

it("a joined write registers a conflict where its own field was edited", async () => {
  // One unit carries a field edited in the grid and a tag added in the
  // Inspector. Each conflicts at its own place, whichever joined last.
  for (const [field, surface] of [
    ["rawActivityText", "grid"],
    ["tags", "inspector"],
  ] as const) {
    const f = fixture();
    // The first write is in flight, so the second waits in the queue, and
    // the Inspector's tag joins the waiting one.
    f.editInGrid("activitySynopsisText", "Synopsis from the grid");
    await vi.waitFor(() => expect(f.execute).toHaveBeenCalledOnce());
    f.editInGrid("rawActivityText", "Raw from the grid");
    f.tagInInspector("triage");
    expect(
      f.pending.pendingQueueRef.current.model.snapshot().units,
    ).toHaveLength(2);
    f.first.resolve({
      kind: "accepted",
      value: {
        row: apiRow(2, "Synopsis from the grid"),
        viewSchemaId: timelineViewSchemaId,
        changeSetId: "40000000-0000-4000-8000-000000000004",
      },
    });
    await vi.waitFor(() => expect(f.execute).toHaveBeenCalledTimes(2));
    expect(f.execute.mock.calls[1]?.[0].unit).toMatchObject({
      payloadIntent: {
        changes: expect.arrayContaining([
          expect.objectContaining({ field_key: fieldKeys.rawActivityText }),
          expect.objectContaining({ field_key: fieldKeys.tags }),
        ]),
      },
    });
    const conflict = {
      conflict_token: "conflict-1",
      record_id: recordId,
      field_key: fieldKeys[field],
      conflict_resolution_class: "atomic_replace" as const,
      base_row_version: 2,
      current_row_version: 3,
      client_value: "Local",
      server_value: "From another analyst",
    };
    f.second.resolve({
      kind: "rejected",
      failure: {
        kind: "same_field_conflict",
        message: "Another analyst changed this field.",
        conflict,
      },
    });
    await vi.waitFor(() =>
      expect(f.registerMutationConflict).toHaveBeenCalledOnce(),
    );
    const [registered, rowKey, focusField, place, , , revisions] =
      f.registerMutationConflict.mock.calls[0] ?? [];
    expect(registered).toEqual(conflict);
    expect(rowKey).toBe(f.saved.key);
    expect(focusField).toBe(field);
    expect(place).toBe(surface);
    // Resolving a scalar conflict settles that field's draft and no other.
    expect([...(revisions?.keys() ?? [])]).toEqual(
      field === "tags" ? [] : [inputFocusKey(f.saved.key, field, surface)],
    );
  }
});

it("the saved text typed back is sent while an Inspector write changes the cell", async () => {
  const saved = "Saved synopsis";
  for (const [inspectorWrites, sent] of [
    // Another field's write leaves this cell at its saved value.
    [fieldKeys.rawActivityText, false],
    ["timeline.activity_synopsis_text", true],
  ] as const) {
    const f = fixture();
    vi.spyOn(f.runtime.explicitPatches, "cellWrites").mockReturnValue(
      new Map([
        [
          pendingCellWriteKey(timelineViewSchemaId, recordId, inspectorWrites),
          { kind: "pending", submitted: { value: "From the Inspector" } },
        ],
      ]),
    );
    f.editInGrid("activitySynopsisText", saved, {
      activitySynopsisText: "From the Inspector",
    });
    await vi.waitFor(() =>
      expect(
        f.pending.pendingQueueRef.current.model.snapshot().queuedCount,
      ).toBe(0),
    );
    expect(f.execute).toHaveBeenCalledTimes(sent ? 1 : 0);
  }
});

it("an edit waits for the Inspector's write of its record until the server answers it", async () => {
  const changeSetId = "40000000-0000-4000-8000-000000000004";
  const authority = {
    actorId: "00000000-0000-4000-8000-000000000010",
    sessionIdentity: "session",
    incidentId: "incident",
    role: "editor",
    closed: false,
  } as const;
  const field = "timeline.activity_synopsis_text";
  const other = "20000000-0000-4000-8000-000000000003";
  /** The Inspector submits the synopsis, and the server holds its answer. */
  const inspect = (subject = recordId) => {
    const f = fixture();
    const answers = [
      deferred<RecordPatchOutcome>(),
      deferred<RecordPatchOutcome>(),
    ] as const;
    const send = vi
      .fn<() => Promise<RecordPatchOutcome>>()
      .mockReturnValueOnce(answers[0].promise)
      .mockReturnValueOnce(answers[1].promise);
    const source = { ...apiRow(1), record_id: subject };
    f.runtime.setAuthority(authority);
    f.runtime.registerSurface(timelineViewSchemaId, async () => {});
    f.runtime.explicitPatches.configure(
      { send },
      async () => f.runtime.explicitPatches.latestRow(subject) ?? source,
    );
    const submit = () =>
      f.runtime.explicitPatches.submit({
        viewSchemaId: timelineViewSchemaId,
        baseline: f.runtime.explicitPatches.latestRow(subject) ?? source,
        changes: [{ field_key: field, value: "From the Inspector" }],
        purpose: "timeline-inspector-scalar",
        sheetRef: { kind: "view_schema", id: timelineViewSchemaId },
        surfaceLabel: "Timeline",
      });
    return { ...f, answers, send, submit };
  };
  const acknowledged = (rowVersion: number): RecordPatchOutcome => ({
    kind: "acknowledged",
    receipt: {
      changeSetId,
      row: apiRow(rowVersion, "From the Inspector"),
      viewSchemaId: timelineViewSchemaId,
    },
  });
  const settle = () => new Promise((resolve) => setTimeout(resolve, 20));
  const sentBase = (f: ReturnType<typeof fixture>, call = 0) =>
    f.execute.mock.calls[call]?.[0].unit.identity;

  // Answered: the edit follows on the version the answer carried.
  for (const edited of ["activitySynopsisText", "rawActivityText"] as const) {
    const f = inspect();
    void f.submit();
    await vi.waitFor(() => expect(f.send).toHaveBeenCalledOnce());
    f.editInGrid(edited, "From the grid");
    await settle();
    expect(f.execute).not.toHaveBeenCalled();
    f.answers[0].resolve(acknowledged(2));
    await vi.waitFor(() => expect(f.execute).toHaveBeenCalledOnce());
    expect(sentBase(f)).toMatchObject({ base_row_version: 2 });
  }

  // A colleague's later change reached the grid before the answer did: an
  // edit made on it still builds on it, not on the analyst's earlier value.
  const overtaken = inspect();
  void overtaken.submit();
  await vi.waitFor(() => expect(overtaken.send).toHaveBeenCalledOnce());
  overtaken.observe(apiRow(3, "From a colleague"));
  overtaken.editInGrid("activitySynopsisText", "From the grid");
  await settle();
  expect(overtaken.execute).not.toHaveBeenCalled();
  overtaken.answers[0].resolve(acknowledged(2));
  await vi.waitFor(() => expect(overtaken.execute).toHaveBeenCalledOnce());
  expect(sentBase(overtaken)).toMatchObject({ base_row_version: 3 });

  // Refused: nothing was written, and the edit follows all the same.
  const refused = inspect();
  void refused.submit();
  await vi.waitFor(() => expect(refused.send).toHaveBeenCalledOnce());
  refused.editInGrid("activitySynopsisText", "From the grid");
  await settle();
  expect(refused.execute).not.toHaveBeenCalled();
  refused.answers[0].resolve({
    kind: "rejected",
    failure: { kind: "validation", message: "Refused." },
  });
  await vi.waitFor(() => expect(refused.execute).toHaveBeenCalledOnce());
  expect(sentBase(refused)).toMatchObject({ base_row_version: 1 });

  // Unknown: the write may have been applied, so the edit waits for the
  // recovery that says so.
  const unknown = inspect();
  const attempt = unknown.submit();
  await vi.waitFor(() => expect(unknown.send).toHaveBeenCalledOnce());
  unknown.editInGrid("activitySynopsisText", "From the grid");
  unknown.answers[0].resolve({ kind: "uncertain" });
  const retained = await attempt;
  await settle();
  expect(retained?.phase).toBe("uncertain");
  expect(unknown.execute).not.toHaveBeenCalled();
  void unknown.runtime.explicitPatches.replay(retained?.id ?? "");
  await vi.waitFor(() => expect(unknown.send).toHaveBeenCalledTimes(2));
  expect(unknown.execute).not.toHaveBeenCalled();
  unknown.answers[1].resolve(acknowledged(2));
  await vi.waitFor(() => expect(unknown.execute).toHaveBeenCalledOnce());
  expect(sentBase(unknown)).toMatchObject({ base_row_version: 2 });

  // Another record's write holds nothing.
  const apart = inspect(other);
  void apart.submit();
  await vi.waitFor(() => expect(apart.send).toHaveBeenCalledOnce());
  apart.editInGrid("activitySynopsisText", "From the grid");
  await vi.waitFor(() => expect(apart.execute).toHaveBeenCalledOnce());

  // The Inspector waits for the edits of the record before its own, also for
  // one made while it waits, so neither side can wait for the other.
  const behind = inspect();
  behind.editInGrid("rawActivityText", "First from the grid");
  await vi.waitFor(() => expect(behind.execute).toHaveBeenCalledOnce());
  void behind.submit();
  behind.editInGrid("rawActivityText", "Second from the grid");
  const saved = (rowVersion: number): Execution => ({
    kind: "accepted",
    value: {
      row: apiRow(rowVersion),
      viewSchemaId: timelineViewSchemaId,
      changeSetId,
    },
  });
  behind.first.resolve(saved(2));
  await vi.waitFor(() => expect(behind.execute).toHaveBeenCalledTimes(2));
  expect(behind.send).not.toHaveBeenCalled();
  behind.second.resolve(saved(3));
  await vi.waitFor(() => expect(behind.send).toHaveBeenCalledOnce());
});

it("a conflict is placed at the draft its field captured", () => {
  const row = "row-1";
  const captured = new Map([
    [inputFocusKey(row, "rawActivityText", "grid"), 4],
    [inputFocusKey(row, "tags", "inspector"), 2],
    [inputFocusKey(row, "hostRefs", "grid"), 7],
  ]);
  expect(
    planTimelineConflictPlace(row, fieldKeys.rawActivityText, captured),
  ).toEqual({
    focusField: "rawActivityText",
    surface: "grid",
    draftRevisions: new Map([
      [inputFocusKey(row, "rawActivityText", "grid"), 4],
    ]),
  });
  expect(planTimelineConflictPlace(row, fieldKeys.tags, captured)).toEqual({
    focusField: "tags",
    surface: "inspector",
    draftRevisions: new Map(),
  });
  expect(
    planTimelineConflictPlace(row, "timeline.host_refs", captured),
  ).toEqual({
    focusField: "hostRefs",
    surface: "grid",
    draftRevisions: new Map(),
  });
  // A field the unit wrote without a draft is shown in its grid cell.
  expect(
    planTimelineConflictPlace(row, "timeline.analyst_text", captured),
  ).toEqual({
    focusField: "analystText",
    surface: "grid",
    draftRevisions: new Map(),
  });
  // Another row's drafts say nothing about this one.
  expect(
    planTimelineConflictPlace("row-2", fieldKeys.tags, captured)?.surface,
  ).toBe("grid");
  // Timeline does not edit this field, so it has no place.
  expect(
    planTimelineConflictPlace(row, "timeline.edited_at", captured),
  ).toBeNull();
});
