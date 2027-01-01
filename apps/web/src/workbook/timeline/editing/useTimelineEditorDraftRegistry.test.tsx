import { requireViewContract } from "@cartulary/view-contracts";
import { act, renderHook } from "@testing-library/react";
import { describe, expect, it, vi } from "vitest";
import { fullWorkbookViewRow } from "../../../testing/workbookFixtureData";
import { WorkbookLocalDraftStore } from "../../models/WorkbookLocalDraftStore";
import { timelineViewSchemaId } from "../../models/workbookSurfaceRegistry";
import { createWorkbookMutationRuntime } from "../../runtime/createWorkbookMutationRuntime";
import { pendingReplayCapacity } from "../../runtime/pending/workbookPendingQueue";
import { useTimelineMutationCommands } from "../hooks/useTimelineMutationCommands";
import { TimelineCaptureLifecycle } from "../models/TimelineCaptureLifecycle";
import { timelinePendingSavesRefsFor } from "../models/timelinePendingSaves";
import {
  normalizeTimelineFullRow,
  rowFromApi,
} from "../models/timelineRowModel";
import {
  createTimelineEditorDraftRegistry,
  useTimelineEditorDraftRegistry,
} from "./useTimelineEditorDraftRegistry";

const timelineContract = requireViewContract(timelineViewSchemaId);
const recordId = "11111111-1111-4111-8111-111111111111";

function committedRow() {
  return rowFromApi(
    normalizeTimelineFullRow(
      fullWorkbookViewRow(timelineContract, recordId, 3, {
        "timeline.activity_synopsis_text": "authoritative value",
      }),
      "editor draft registry fixture",
    ),
  );
}

describe("Timeline editor draft registry", () => {
  it("exposes retained grid collection work for unavailable targets without empty cancellations or Inspector drafts", () => {
    const registry = createTimelineEditorDraftRegistry();
    const identity = {
      rowKey: recordId,
      field: "hostRefs" as const,
      surface: "grid" as const,
    };
    registry.setDraft(identity, "  retained Ω  ");
    registry.setDraft({ ...identity, field: "tags" }, "");
    registry.setDraft({ ...identity, surface: "inspector" }, "Inspector work");
    const drafts = registry.retainedGridDrafts();
    expect(drafts).toHaveLength(1);
    expect(drafts[0]).toMatchObject({
      rowKey: recordId,
      fieldKey: "timeline.host_refs",
      value: "  retained Ω  ",
    });
    drafts[0]?.discard();
    expect(registry.retainedGridDrafts()).toEqual([]);
    expect(registry.draftValue({ ...identity, surface: "inspector" })).toBe(
      "Inspector work",
    );
  });

  it("admits one collection write per surface revision and refuses a rejected draft until it changes", () => {
    const row = committedRow();
    const registry = createTimelineEditorDraftRegistry();
    const runtime = createWorkbookMutationRuntime(
      { incidentId: "incident", clientInstanceId: "test" },
      { create: () => "id" },
      { execute: vi.fn() },
    );
    const enqueue = vi
      .fn<
        Parameters<
          typeof useTimelineMutationCommands
        >[0]["enqueuePendingReplayUnit"]
      >()
      .mockReturnValue(true);
    const rowsRef = { current: [row] };
    let txn = 0;
    const hook = renderHook(() =>
      useTimelineMutationCommands({
        captureActionBlocksRecord: () => false,
        cellWrites: runtime.cellWrites,
        beginViewportContinuity: () => 1,
        clearViewportContinuity: vi.fn(),
        clientInstanceId: "test",
        conflictQueueRef: { current: {} },
        editorDraftRegistry: registry,
        enqueuePendingReplayUnit: enqueue,
        discardUnsavedCellWrite: () => false,
        incidentId: "incident",
        latestCommittedTimelineRow: (id) => (id === row.recordId ? row : null),
        nextClientTxnId: () => String(++txn),
        pendingSavesRefs: timelinePendingSavesRefsFor(
          runtime,
          runtime.pendingQueue(),
        ),
        rowsRef,
        rowStoreCommands: {
          replaceRows: (rows) => {
            rowsRef.current = rows;
          },
          updateRows: (update) => {
            rowsRef.current = update(rowsRef.current);
          },
        },
      }),
    );
    const grid = {
      rowKey: row.key,
      field: "hostRefs" as const,
      surface: "grid" as const,
    };
    const inspector = { ...grid, surface: "inspector" as const };
    const save = (value: string, surface: "grid" | "inspector" = "grid") =>
      hook.result.current.commands.queueCollectionSave(
        surface === "grid"
          ? { surface, rowKey: row.key }
          : { surface, recordId },
        "timeline.host_refs",
        "hostRefs",
        value,
      );
    registry.setDraft(grid, "raw Ω");
    const captured = registry.captureRow(
      row.key,
      "grid",
      new Set(["timeline.host_refs"]),
    );
    // The answer is local admission. A repeated caller for the same authoring
    // revision is already in the queue and adds nothing to it.
    expect(save("raw Ω")).toEqual({ kind: "admitted" });
    expect(save("raw Ω")).toEqual({ kind: "admitted" });
    expect(enqueue).toHaveBeenCalledTimes(1);
    registry.setDraft(inspector, "raw Ω");
    expect(save("raw Ω", "inspector")).toEqual({ kind: "admitted" });
    expect(enqueue).toHaveBeenCalledTimes(2);
    expect(enqueue.mock.calls[0]?.[0].mutationSignature).not.toBe(
      enqueue.mock.calls[1]?.[0].mutationSignature,
    );
    registry.setDraft(grid, "newer text");
    registry.settleRevisions(row.key, captured ?? new Map());
    enqueue.mock.calls[0]?.[1]?.({ kind: "accepted" });
    expect(registry.draftValue(grid)).toBe("newer text");
    expect(registry.draftValue(inspector)).toBe("raw Ω");
    registry.setDraft(grid, "raw Ω");
    expect(save("raw Ω")).toEqual({ kind: "admitted" });
    expect(enqueue).toHaveBeenCalledTimes(3);
    expect(enqueue.mock.calls[0]?.[0].mutationSignature).not.toBe(
      enqueue.mock.calls[2]?.[0].mutationSignature,
    );
    // A rejected write refuses the same unchanged draft, with its reason.
    enqueue.mock.calls[2]?.[1]?.({
      kind: "validation_error",
      message: "Rejected",
    });
    expect(save("raw Ω")).toEqual({
      kind: "validation_error",
      message: "Rejected",
    });
    expect(enqueue).toHaveBeenCalledTimes(3);
    expect(registry.draftValue(grid)).toBe("raw Ω");
    const stale = {
      rowKey: "draft-retired",
      field: "activitySynopsisText" as const,
      surface: "grid" as const,
    };
    registry.setDraft(stale, "Unknown retained work");
    expect(
      hook.result.current.commands.queueScalarSave(
        stale.rowKey,
        stale.field,
        {
          surface: "grid",
          continueOnFreshDraft: false,
        },
        "Unknown retained work",
      ),
    ).toEqual(expect.objectContaining({ kind: "stale_target" }));
    expect(enqueue).toHaveBeenCalledTimes(3);
    expect(registry.draftValue(stale)).toBe("Unknown retained work");
    // A queue refusal is answered at once and leaves the revision free to retry.
    registry.setDraft(grid, "refused tokens");
    enqueue.mockReturnValueOnce(false);
    expect(save("refused tokens")).toEqual({
      kind: "rejected_mutation",
      message: "This edit could not be queued. It is not saved yet.",
    });
    expect(enqueue).toHaveBeenCalledTimes(4);
    expect(registry.draftValue(grid)).toBe("refused tokens");
    expect(save("refused tokens")).toEqual({ kind: "admitted" });
    expect(enqueue).toHaveBeenCalledTimes(5);
    expect(enqueue.mock.calls[4]?.[0].clientTxnId).not.toBe(
      enqueue.mock.calls[3]?.[0].clientTxnId,
    );
    hook.unmount();
  });

  it("never resends a rejected value and withdraws it on correction or cancel", () => {
    const row = committedRow();
    const registry = createTimelineEditorDraftRegistry();
    const runtime = createWorkbookMutationRuntime(
      { incidentId: "incident", clientInstanceId: "test" },
      { create: () => "id" },
      { execute: vi.fn() },
    );
    const enqueue = vi
      .fn<
        Parameters<
          typeof useTimelineMutationCommands
        >[0]["enqueuePendingReplayUnit"]
      >()
      .mockReturnValue(true);
    const withdraw = vi.fn<(recordId: string, fieldKey: string) => boolean>(
      () => true,
    );
    const rowsRef = { current: [row] };
    let txn = 0;
    const hook = renderHook(() =>
      useTimelineMutationCommands({
        captureActionBlocksRecord: () => false,
        cellWrites: runtime.cellWrites,
        beginViewportContinuity: () => 1,
        clearViewportContinuity: vi.fn(),
        clientInstanceId: "test",
        conflictQueueRef: { current: {} },
        editorDraftRegistry: registry,
        enqueuePendingReplayUnit: enqueue,
        discardUnsavedCellWrite: withdraw,
        incidentId: "incident",
        latestCommittedTimelineRow: (id) => (id === row.recordId ? row : null),
        nextClientTxnId: () => String(++txn),
        pendingSavesRefs: timelinePendingSavesRefsFor(
          runtime,
          runtime.pendingQueue(),
        ),
        rowsRef,
        rowStoreCommands: {
          replaceRows: (rows) => {
            rowsRef.current = rows;
          },
          updateRows: (update) => {
            rowsRef.current = update(rowsRef.current);
          },
        },
      }),
    );
    const synopsisField = "timeline.activity_synopsis_text";
    const synopsis = {
      rowKey: row.key,
      field: "activitySynopsisText" as const,
      surface: "grid" as const,
    };
    const save = (
      value: string,
      field: "activitySynopsisText" | "analystText" = "activitySynopsisText",
    ) =>
      hook.result.current.commands.queueScalarSave(
        row.key,
        field,
        {
          continueOnFreshDraft: false,
          surface: "grid",
        },
        value,
      );
    // Replay is halted on a synopsis the server refused; the cell keeps it.
    const model = runtime.pendingQueue().model;
    model.admit({
      id: "refused",
      kind: "patch",
      source: "autosave",
      incidentId: "incident",
      clientInstanceId: "test",
      viewSchemaId: timelineViewSchemaId,
      rowKey: row.key,
      recordId,
      payloadIntent: {
        base_row_version: 3,
        changes: [{ field_key: synopsisField, value: "too long" }],
      },
      clientTxnId: "refused",
      coalesceKey: `record:${recordId}`,
      enqueueOrder: 1,
    });
    model.dispatchNext();
    model.settleDispatched({
      ok: false,
      status: 400,
      error: {
        code: "validation",
        publicCode: "invalid_mutation_payload",
        message: "Enter a shorter value.",
        details: { record_id: recordId, field_key: synopsisField },
      },
    });
    registry.setDraft(synopsis, "too long");

    // The refused value is refused again at its cell, and nothing is queued.
    expect(save("too long")).toEqual({
      kind: "validation_error",
      message: "Enter a shorter value.",
    });
    expect(enqueue).not.toHaveBeenCalled();
    expect(withdraw).not.toHaveBeenCalled();

    // Restoring the saved value discards the refused one without a write.
    expect(save("authoritative value")).toEqual({ kind: "admitted" });
    expect(enqueue).not.toHaveBeenCalled();
    expect(withdraw).toHaveBeenLastCalledWith(recordId, synopsisField);
    expect(registry.draftValue(synopsis)).toBeUndefined();

    // A write to another field of the row leaves the refused value out, and
    // leaves it on its cell.
    registry.setDraft(synopsis, "too long");
    registry.setDraft({ ...synopsis, field: "analystText" }, "Analyst");
    expect(save("Analyst", "analystText")).toEqual({ kind: "admitted" });
    expect(enqueue.mock.calls[0]?.[0].payloadIntent.changes).toEqual([
      { field_key: "timeline.analyst_text", value: "Analyst" },
    ]);
    expect(withdraw).toHaveBeenCalledTimes(1);
    expect(registry.draftValue(synopsis)).toBe("too long");

    // A correction is queued, and the refused value it replaces is withdrawn.
    expect(save("short")).toEqual({ kind: "admitted" });
    expect(enqueue).toHaveBeenCalledTimes(2);
    expect(
      JSON.stringify(enqueue.mock.calls[1]?.[0].payloadIntent),
    ).not.toContain("too long");
    expect(withdraw).toHaveBeenCalledTimes(2);

    // Cancelling the cell's editor discards the draft and the refused value.
    registry.setDraft(synopsis, "too long");
    hook.result.current.commands.discardScalarGridEdit(
      row.key,
      "activitySynopsisText",
    );
    expect(registry.draftValue(synopsis)).toBeUndefined();
    expect(withdraw).toHaveBeenCalledTimes(3);
    expect(withdraw).toHaveBeenLastCalledWith(recordId, synopsisField);

    // A collection action follows the same rule: a new action on the cell,
    // or Escape in its input, withdraws the action its rejection refused.
    model.discardHaltedUnit("refused");
    model.admit({
      id: "refused-hosts",
      kind: "patch",
      source: "autosave",
      incidentId: "incident",
      clientInstanceId: "test",
      viewSchemaId: timelineViewSchemaId,
      rowKey: row.key,
      recordId,
      payloadIntent: {
        base_row_version: 3,
        changes: [
          {
            field_key: "timeline.host_refs",
            action_payload: { kind: "collection_actions_v1", actions: [] },
          },
        ],
      },
      clientTxnId: "refused-hosts",
      coalesceKey: `record:${recordId}`,
      enqueueOrder: 2,
    });
    model.dispatchNext();
    model.settleDispatched({
      ok: false,
      status: 422,
      error: { code: "terminal", message: "refused" },
    });
    hook.result.current.commands.discardUnsavedWrite(
      row.key,
      "timeline.activity_tags",
    );
    expect(withdraw).toHaveBeenCalledTimes(3);
    expect(
      hook.result.current.commands.queueCollectionSave(
        { surface: "grid", rowKey: row.key },
        "timeline.host_refs",
        "hostRefs",
        "host-b",
      ),
    ).toEqual({ kind: "admitted" });
    expect(withdraw).toHaveBeenLastCalledWith(recordId, "timeline.host_refs");
    hook.result.current.commands.discardUnsavedWrite(
      row.key,
      "timeline.host_refs",
    );
    expect(withdraw).toHaveBeenCalledTimes(5);

    // The same gestures end a write that the full queue refused.
    model.discardHaltedUnit("refused-hosts");
    const wait = (rowKey: string, target: string, value: string) =>
      model.admit({
        id: `waiting-${rowKey}`,
        kind: "patch",
        source: "autosave",
        incidentId: "incident",
        clientInstanceId: "test",
        viewSchemaId: timelineViewSchemaId,
        rowKey,
        recordId: target,
        payloadIntent: {
          base_row_version: 3,
          changes: [{ field_key: synopsisField, value }],
        },
        clientTxnId: `waiting-${rowKey}`,
        coalesceKey: `record:${target}`,
        enqueueOrder: 3,
      });
    for (let index = 0; index < pendingReplayCapacity; index += 1)
      expect(wait(`other-${index}`, `other-${index}`, "waiting").status).toBe(
        "accepted",
      );
    expect(wait(row.key, recordId, "one too many").status).toBe("refused");
    registry.setDraft(synopsis, "one too many");
    hook.result.current.commands.discardScalarGridEdit(
      row.key,
      "activitySynopsisText",
    );
    expect(withdraw).toHaveBeenCalledTimes(6);
    expect(save("authoritative value")).toEqual({ kind: "admitted" });
    expect(withdraw).toHaveBeenCalledTimes(7);
    expect(withdraw).toHaveBeenLastCalledWith(recordId, synopsisField);
    hook.unmount();
  });

  it("writes nothing for an untouched editor and sends the saved text typed back over a write on its way", () => {
    const row = committedRow();
    const registry = createTimelineEditorDraftRegistry();
    const runtime = createWorkbookMutationRuntime(
      { incidentId: "incident", clientInstanceId: "test" },
      { create: () => "id" },
      { execute: vi.fn() },
    );
    const enqueue = vi
      .fn<
        Parameters<
          typeof useTimelineMutationCommands
        >[0]["enqueuePendingReplayUnit"]
      >()
      .mockReturnValue(true);
    const synopsisField = "timeline.activity_synopsis_text";
    // A write from outside the queue, such as an Inspector's, is on its way.
    let submitted: string | null = "on its way";
    const rowsRef = { current: [row] };
    let txn = 0;
    const hook = renderHook(() =>
      useTimelineMutationCommands({
        captureActionBlocksRecord: () => false,
        cellWrites: {
          surface: () => (_recordId, fieldKey) =>
            submitted === null || fieldKey !== synopsisField
              ? null
              : { kind: "pending", submitted: { value: submitted } },
        },
        beginViewportContinuity: () => 1,
        clearViewportContinuity: vi.fn(),
        clientInstanceId: "test",
        conflictQueueRef: { current: {} },
        editorDraftRegistry: registry,
        enqueuePendingReplayUnit: enqueue,
        discardUnsavedCellWrite: () => true,
        incidentId: "incident",
        latestCommittedTimelineRow: (id) => (id === row.recordId ? row : null),
        nextClientTxnId: () => String(++txn),
        pendingSavesRefs: timelinePendingSavesRefsFor(
          runtime,
          runtime.pendingQueue(),
        ),
        rowsRef,
        rowStoreCommands: { replaceRows: vi.fn(), updateRows: vi.fn() },
      }),
    );
    const synopsis = {
      rowKey: row.key,
      field: "activitySynopsisText" as const,
      surface: "grid" as const,
    };
    const leave = (value: string) =>
      hook.result.current.commands.commitScalarGridEdit(
        row.key,
        "activitySynopsisText",
        value,
        registry.draftValue(synopsis) === undefined,
      );
    const sent = () =>
      enqueue.mock.calls.map((call) => call[0].payloadIntent.changes);

    // Nothing typed: nothing to write, whatever the cell showed when the
    // editor opened and whatever became of it since.
    expect(leave("on its way")).toEqual({ kind: "admitted" });
    submitted = null;
    expect(leave("on its way")).toEqual({ kind: "admitted" });
    submitted = "on its way";
    expect(sent()).toEqual([]);
    expect(registry.draftValue(synopsis)).toBeUndefined();

    // The saved text typed back is an edit: the write on its way would
    // otherwise replace it.
    registry.setDraft(synopsis, "authoritative value");
    expect(leave("authoritative value")).toEqual({ kind: "admitted" });
    const typedBack = [
      { field_key: synopsisField, value: "authoritative value" },
    ];
    expect(sent()).toEqual([typedBack]);

    // The same text typed again is authoring of its own, and the open editor
    // keeps it (Core 03 REQ-03-111).
    registry.setDraft(synopsis, "on its way");
    expect(leave("on its way")).toEqual({ kind: "admitted" });
    expect(sent()).toEqual([
      typedBack,
      [{ field_key: synopsisField, value: "on its way" }],
    ]);
    expect(registry.draftValue(synopsis)).toBe("on its way");

    // A value from elsewhere, as a paste over the selected cell, needs no
    // draft to be an edit.
    registry.deleteDraft(synopsis);
    expect(
      hook.result.current.commands.commitScalarGridEdit(
        row.key,
        "activitySynopsisText",
        "pasted",
      ),
    ).toEqual({ kind: "admitted" });
    expect(sent().at(-1)).toEqual([
      { field_key: synopsisField, value: "pasted" },
    ]);
    hook.unmount();
  });

  it("joins scalar paste and departure by authoring revision while fencing identical newer edits", () => {
    const row = committedRow();
    const registry = createTimelineEditorDraftRegistry();
    const runtime = createWorkbookMutationRuntime(
      { incidentId: "incident", clientInstanceId: "test" },
      { create: () => "id" },
      { execute: vi.fn() },
    );
    const enqueue = vi
      .fn<
        Parameters<
          typeof useTimelineMutationCommands
        >[0]["enqueuePendingReplayUnit"]
      >()
      .mockReturnValue(true);
    const rowsRef = { current: [row] };
    let txn = 0;
    const hook = renderHook(() =>
      useTimelineMutationCommands({
        captureActionBlocksRecord: () => false,
        cellWrites: runtime.cellWrites,
        beginViewportContinuity: () => 1,
        clearViewportContinuity: vi.fn(),
        clientInstanceId: "test",
        conflictQueueRef: { current: {} },
        editorDraftRegistry: registry,
        enqueuePendingReplayUnit: enqueue,
        discardUnsavedCellWrite: () => false,
        incidentId: "incident",
        latestCommittedTimelineRow: (id) => (id === row.recordId ? row : null),
        nextClientTxnId: () => String(++txn),
        pendingSavesRefs: timelinePendingSavesRefsFor(
          runtime,
          runtime.pendingQueue(),
        ),
        rowsRef,
        rowStoreCommands: {
          replaceRows: (rows) => {
            rowsRef.current = rows;
          },
          updateRows: (update) => {
            rowsRef.current = update(rowsRef.current);
          },
        },
      }),
    );
    const grid = {
      rowKey: row.key,
      field: "activitySynopsisText" as const,
      surface: "grid" as const,
    };
    const inspector = { ...grid, surface: "inspector" as const };
    const save = (value: string, surface: "grid" | "inspector" = "grid") =>
      hook.result.current.commands.queueScalarSave(
        row.key,
        "activitySynopsisText",
        { continueOnFreshDraft: false, surface },
        value,
      );
    registry.setDraft(grid, "raw Ω");
    const captured = registry.captureRow(
      row.key,
      "grid",
      new Set(["timeline.activity_synopsis_text"]),
    );
    expect(save("raw Ω")).toEqual({ kind: "admitted" });
    // An unsubmitted collection draft is not part of this scalar operation.
    registry.setDraft(
      { ...grid, field: "hostRefs" },
      "separate collection input",
    );
    // Paste and departure of one authoring revision are one queued write.
    expect(save("raw Ω")).toEqual({ kind: "admitted" });
    expect(enqueue).toHaveBeenCalledTimes(1);
    registry.setDraft(inspector, "raw Ω");
    expect(save("raw Ω", "inspector")).toEqual({ kind: "admitted" });
    expect(enqueue).toHaveBeenCalledTimes(2);
    expect(enqueue.mock.calls[0]?.[0].mutationSignature).not.toBe(
      enqueue.mock.calls[1]?.[0].mutationSignature,
    );
    registry.setDraft(grid, "raw Ω", row, true);
    registry.settleRevisions(row.key, captured ?? new Map());
    enqueue.mock.calls[0]?.[1]?.({ kind: "accepted" });
    expect(registry.draftValue(grid)).toBe("raw Ω");
    expect(registry.draftValue(inspector)).toBe("raw Ω");
    // Identical newer text is new authoring.
    expect(save("raw Ω")).toEqual({ kind: "admitted" });
    expect(enqueue).toHaveBeenCalledTimes(3);
    expect(enqueue.mock.calls[0]?.[0].mutationSignature).not.toBe(
      enqueue.mock.calls[2]?.[0].mutationSignature,
    );
    // A rejected write refuses the same unchanged draft, with its reason.
    enqueue.mock.calls[2]?.[1]?.({
      kind: "validation_error",
      message: "Rejected",
    });
    expect(save("raw Ω")).toEqual({
      kind: "validation_error",
      message: "Rejected",
    });
    expect(enqueue).toHaveBeenCalledTimes(3);
    expect(registry.draftValue(grid)).toBe("raw Ω");
    registry.setDraft(
      grid,
      row.committedValues.activitySynopsisText,
      row,
      true,
    );
    expect(save(row.committedValues.activitySynopsisText)).toEqual({
      kind: "admitted",
    });
    expect(enqueue).toHaveBeenCalledTimes(3);
    expect(registry.draftValue(grid)).toBeUndefined();
    expect(registry.draftValue({ ...grid, field: "hostRefs" })).toBe(
      "separate collection input",
    );
    // A queue refusal is answered at once and leaves the revision free to retry.
    registry.setDraft(grid, "refused scalar", row, true);
    enqueue.mockReturnValueOnce(false);
    expect(save("refused scalar")).toEqual({
      kind: "rejected_mutation",
      message: "This edit could not be queued. It is not saved yet.",
    });
    expect(enqueue).toHaveBeenCalledTimes(4);
    expect(registry.draftValue(grid)).toBe("refused scalar");
    expect(save("refused scalar")).toEqual({ kind: "admitted" });
    expect(enqueue).toHaveBeenCalledTimes(5);
    expect(enqueue.mock.calls[4]?.[0].clientTxnId).not.toBe(
      enqueue.mock.calls[3]?.[0].clientTxnId,
    );
    hook.unmount();
  });

  it("retains authoring baselines across remount and requires review only for relevant changes", () => {
    const store = new WorkbookLocalDraftStore();
    const original = createTimelineEditorDraftRegistry(store);
    const row = committedRow();
    const identity = {
      rowKey: recordId,
      field: "activitySynopsisText" as const,
      surface: "grid" as const,
    };
    original.setDraft(identity, "Local", row);
    const registry = createTimelineEditorDraftRegistry(store);
    const remote = {
      ...row,
      rowVersion: 4,
      committedValues: {
        ...row.committedValues,
        activitySynopsisText: "Remote",
      },
      values: { ...row.values, activitySynopsisText: "Remote" },
    };
    expect(registry.needsReview(identity, remote)).toBe(true);
    expect(
      registry.authoringRow(registry.materializeRow(remote), "grid")
        .committedValues.activitySynopsisText,
    ).toBe("authoritative value");
    const capture = registry.captureRow(recordId, "grid");
    registry.review(identity, remote);
    expect(registry.needsReview(identity, remote)).toBe(false);
    expect(registry.captureRow(recordId, "grid")).not.toEqual(capture);
    registry.acceptPredecessor(
      row,
      ["timeline.activity_synopsis_text"],
      row.committedValues,
    );
    expect(registry.needsReview(identity, remote)).toBe(false);
    expect(registry.needsReview(identity, row)).toBe(true);
    const ownAccepted = {
      ...remote,
      rowVersion: 5,
      committedValues: {
        ...remote.committedValues,
        activitySynopsisText: "Accepted predecessor",
      },
    };
    registry.acceptPredecessor(
      ownAccepted,
      ["timeline.activity_synopsis_text"],
      remote.committedValues,
    );
    expect(registry.needsReview(identity, ownAccepted)).toBe(false);
    expect(registry.draftValue(identity)).toBe("Local");
  });

  it("materializes inspector submissions without unrelated grid authoring", () => {
    const registry = createTimelineEditorDraftRegistry();
    const row = committedRow();
    registry.setDraft(
      { rowKey: recordId, field: "activitySynopsisText", surface: "grid" },
      "Grid only",
      row,
    );
    registry.setDraft(
      { rowKey: recordId, field: "analystText", surface: "inspector" },
      "Inspector only",
      row,
    );
    const grid = registry.materializeRow(row);
    const inspector = registry.materializeRow(grid, {
      field: "analystText",
      value: "Inspector only",
      surface: "inspector",
    });
    expect(inspector.values.activitySynopsisText).toBe(
      row.committedValues.activitySynopsisText,
    );
    expect(inspector.values.analystText).toBe("Inspector only");
    expect(grid.values.analystText).toBe(row.committedValues.analystText);
  });
  it("materializes invalid scalar text across authoritative row replacement", () => {
    const registry = createTimelineEditorDraftRegistry();
    registry.setDraft(
      {
        field: "activitySynopsisText",
        rowKey: recordId,
        surface: "grid",
      },
      "invalid local text",
    );

    const refreshed = committedRow();
    expect(registry.materializeRow(refreshed).values.activitySynopsisText).toBe(
      "invalid local text",
    );
    expect(refreshed.values.activitySynopsisText).toBe("authoritative value");
    registry.beginCapture("draft-1");
    registry.setDraft(
      { field: "activitySynopsisText", rowKey: "draft-1", surface: "grid" },
      "typing after submission",
    );
    registry.capture.promote("draft-1", refreshed);
    expect(registry.resolveRowKey("draft-1")).toBe(recordId);
    const input = document.createElement("textarea");
    document.body.append(input);
    registry.registerInput(
      { field: "activitySynopsisText", rowKey: recordId, surface: "grid" },
      input,
    );
    expect(
      registry.inputElementForFocusKey("draft-1:activitySynopsisText:grid"),
    ).toBe(input);
    input.remove();
    expect(
      registry.inputElementForFocusKey("draft-1:activitySynopsisText:grid"),
    ).toBeNull();
    registry.retainRows(new Set([recordId]));
    expect(registry.materializeRow(refreshed).values.activitySynopsisText).toBe(
      "typing after submission",
    );
    registry.settleRevisions("draft-1", new Map());
    expect(registry.materializeRow(refreshed).values.activitySynopsisText).toBe(
      "typing after submission",
    );
    registry.clearAll();
    expect(registry.resolveRowKey("draft-1")).toBe("draft-1");
  });

  it("prefers an explicit commit value over a stale registered draft", () => {
    const registry = createTimelineEditorDraftRegistry();
    const row = committedRow();
    registry.setDraft(
      {
        field: "activitySynopsisText",
        rowKey: recordId,
        surface: "grid",
      },
      "stale registered value",
    );

    const committed = registry.materializeRow(row, {
      field: "activitySynopsisText",
      value: "value accepted by the input event",
    });

    expect(committed.values.activitySynopsisText).toBe(
      "value accepted by the input event",
    );
  });

  it("keeps grid and inspector drafts distinct and clears only submitted values", () => {
    const registry = createTimelineEditorDraftRegistry();
    const submitted = committedRow().values;
    registry.setDraft(
      {
        field: "activitySynopsisText",
        rowKey: recordId,
        surface: "grid",
      },
      submitted.activitySynopsisText,
    );
    registry.setDraft(
      {
        field: "activitySynopsisText",
        rowKey: recordId,
        surface: "inspector",
      },
      "newer inspector edit",
    );

    registry.settleRevisions(
      recordId,
      registry.captureRow(recordId, "grid") ?? new Map(),
    );

    expect(
      registry.draftValue({
        field: "activitySynopsisText",
        rowKey: recordId,
        surface: "grid",
      }),
    ).toBeUndefined();
    expect(
      registry.draftValue({
        field: "activitySynopsisText",
        rowKey: recordId,
        surface: "inspector",
      }),
    ).toBe("newer inspector edit");
  });

  it("owns semantic editor registration, unregistration, and row removal", () => {
    const registry = createTimelineEditorDraftRegistry();
    const input = document.createElement("input");
    document.body.append(input);
    registry.registerInput(
      {
        field: "activitySynopsisText",
        rowKey: recordId,
        surface: "grid",
      },
      input,
    );
    registry.setDraft(
      {
        field: "activitySynopsisText",
        rowKey: recordId,
        surface: "grid",
      },
      "invalid local text",
    );
    const focusKey = `${recordId}:activitySynopsisText:grid`;

    expect(registry.inputElementForFocusKey(focusKey)).toBe(input);

    registry.registerInput(
      {
        field: "activitySynopsisText",
        rowKey: recordId,
        surface: "grid",
      },
      null,
    );
    expect(registry.inputElementForFocusKey(focusKey)).toBeNull();
    expect(registry.draftValueForFocusKey(focusKey)).toBe("invalid local text");

    registry.retainRows(new Set());

    expect(registry.inputElementForFocusKey(focusKey)).toBeNull();
    expect(registry.draftValueForFocusKey(focusKey)).toBe("invalid local text");
  });

  it("retires only captured revisions in the originating editor context", () => {
    const registry = createTimelineEditorDraftRegistry();
    const identity = {
      rowKey: recordId,
      field: "activitySynopsisText" as const,
      surface: "grid" as const,
    };
    registry.setDraft(identity, "A");
    registry.setDraft({ ...identity, surface: "inspector" }, "A");
    const captured = registry.captureRow(recordId, "grid");
    registry.setDraft(identity, "B");
    registry.setDraft(identity, "A");
    registry.settleRevisions(recordId, captured ?? new Map());
    expect(
      registry.clearCapturedScalarField(recordId, identity.field, captured),
    ).toBe(false);
    expect(registry.draftValue(identity)).toBe("A");
    expect(registry.draftValue({ ...identity, surface: "inspector" })).toBe(
      "A",
    );
    registry.settleRevisions(
      recordId,
      registry.captureRow(recordId, "grid") ?? new Map(),
    );
    expect(registry.draftValue(identity)).toBeUndefined();
    expect(registry.draftValue({ ...identity, surface: "inspector" })).toBe(
      "A",
    );
  });

  it("rejects stale, hidden, disabled, and disconnected editor elements", () => {
    const registry = createTimelineEditorDraftRegistry();
    const identity = {
      field: "activitySynopsisText" as const,
      rowKey: recordId,
      surface: "grid" as const,
    };
    const focusKey = `${recordId}:activitySynopsisText:grid`;
    const input = document.createElement("input");
    document.body.append(input);
    registry.registerInput(identity, input);
    expect(registry.inputElementForFocusKey(focusKey)).toBe(input);
    const replacement = document.createElement("input");
    document.body.append(replacement);
    registry.registerInput(identity, replacement);
    expect(registry.inputElementForFocusKey(focusKey)).toBe(replacement);
    registry.registerInput(identity, null);
    expect(registry.inputElementForFocusKey(focusKey)).toBeNull();
    replacement.remove();

    registry.registerInput(identity, input);
    input.hidden = true;
    expect(registry.inputElementForFocusKey(focusKey)).toBeNull();

    input.hidden = false;
    input.disabled = true;
    registry.registerInput(identity, input);
    expect(registry.inputElementForFocusKey(focusKey)).toBeNull();

    input.disabled = false;
    registry.registerInput(identity, input);
    expect(registry.inputElementForFocusKey(focusKey)).toBe(input);
    input.remove();
    expect(registry.inputElementForFocusKey(focusKey)).toBeNull();
  });

  it("retains collection text across refresh and clears only the submitted version", () => {
    const registry = createTimelineEditorDraftRegistry();
    const identity = {
      field: "tags" as const,
      rowKey: recordId,
      surface: "grid" as const,
    };
    registry.setDraft(identity, "  pending Ω  ");
    const submitted = registry.materializeRow(committedRow());
    expect(submitted.collectionDrafts.tags).toBe("  pending Ω  ");
    registry.settleRevisions(recordId, new Map());
    expect(registry.draftValue(identity)).toBe("  pending Ω  ");
    registry.settleRevisions(recordId, new Map());
    expect(registry.draftValue(identity)).toBe("  pending Ω  ");
    registry.setDraft(identity, "newer text");
    registry.settleRevisions(recordId, new Map());
    expect(registry.materializeRow(committedRow()).collectionDrafts.tags).toBe(
      "newer text",
    );
    const inspector = { ...identity, surface: "inspector" as const };
    registry.setDraft(inspector, "independent Inspector text");
    const revisions = registry.captureRow(
      recordId,
      "grid",
      new Set(["timeline.tags"]),
    );
    expect(
      registry.materializeRow(committedRow(), { surface: "inspector" })
        .collectionDrafts.tags,
    ).toBe("independent Inspector text");
    registry.settleRevisions(recordId, revisions ?? new Map());
    expect(registry.draftValue(identity)).toBeUndefined();
    expect(registry.draftValue(inspector)).toBe("independent Inspector text");
    registry.setDraft(identity, "new token");
    const captured = registry.captureRow(
      recordId,
      "grid",
      new Set(["timeline.tags"]),
    );
    registry.setDraft(identity, "new token", undefined, true);
    registry.settleRevisions(recordId, captured ?? new Map());
    expect(registry.draftValue(identity)).toBe("new token");
    expect(
      registry.captureRow(recordId, "grid", new Set(["timeline.analyst_text"]))
        .size,
    ).toBe(0);
  });

  it("preserves equal-valued collection revisions through recordless promotion", () => {
    const registry = createTimelineEditorDraftRegistry();
    const grid = {
      field: "tags" as const,
      rowKey: "draft-1",
      surface: "grid" as const,
    };
    const inspector = { ...grid, surface: "inspector" as const };
    const token = "recordless Ω";
    registry.setDraft(grid, token);
    registry.setDraft(inspector, "Inspector only");
    const captured = registry.captureRow(
      grid.rowKey,
      "grid",
      new Set(["timeline.tags"]),
    );
    registry.beginCapture(grid.rowKey);
    registry.setDraft(grid, token, undefined, true);
    const newerRevision = registry.revisionForFocusKey("draft-1:tags:grid");
    registry.capture.promote(grid.rowKey, committedRow());
    expect(registry.revisionForFocusKey(`${recordId}:tags:grid`)).toBe(
      newerRevision,
    );
    registry.settleRevisions(grid.rowKey, captured ?? new Map());
    expect(registry.draftValue({ ...grid, rowKey: recordId })).toBe(token);
    expect(registry.draftValue({ ...inspector, rowKey: recordId })).toBe(
      "Inspector only",
    );
  });

  it("invalidates drafts when the runtime lifetime changes", () => {
    const { result, rerender } = renderHook(
      ({ store }) =>
        useTimelineEditorDraftRegistry(
          store,
          new TimelineCaptureLifecycle(store),
        ),
      { initialProps: { store: new WorkbookLocalDraftStore() } },
    );
    act(() => {
      result.current.setDraft(
        {
          field: "activitySynopsisText",
          rowKey: recordId,
          surface: "grid",
        },
        "invalid local text",
      );
    });
    const originalRegistry = result.current;

    rerender({ store: new WorkbookLocalDraftStore() });

    expect(result.current).not.toBe(originalRegistry);
    expect(
      result.current.draftValue({
        field: "activitySynopsisText",
        rowKey: recordId,
        surface: "grid",
      }),
    ).toBeUndefined();
  });
  it("retains refused local values across surface detachment without retaining input references", () => {
    const store = new WorkbookLocalDraftStore();
    const identity = {
      field: "activitySynopsisText",
      rowKey: recordId,
      surface: "grid",
    } as const;
    const first = createTimelineEditorDraftRegistry(store);
    first.setDraft(identity, "Refused local draft");
    const input = document.createElement("textarea");
    document.body.append(input);
    first.registerInput(identity, input);
    first.registerInput(identity, null);
    input.remove();
    const remounted = createTimelineEditorDraftRegistry(store);
    expect(remounted.draftValue(identity)).toBe("Refused local draft");
    expect(
      remounted.inputElementForFocusKey(
        `${recordId}:activitySynopsisText:grid`,
      ),
    ).toBeNull();
    remounted.deleteDraft(identity);
    expect(first.draftValue(identity)).toBeUndefined();
    first.setDraft(identity, "Another draft");
    store.clear();
    expect(remounted.draftValue(identity)).toBeUndefined();
  });
});
