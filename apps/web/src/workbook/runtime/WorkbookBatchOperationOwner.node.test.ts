import { describe, expect, it, vi } from "vitest";
import {
  type PendingCellWriteFact,
  pendingCellWriteKey,
} from "./pending/workbookPendingQueue";
import { WorkbookBatchOperationOwner } from "./WorkbookBatchOperationOwner";
import type {
  WorkbookBatchPlan,
  WorkbookBatchReceipt,
  WorkbookBatchTransport,
  WorkbookBatchTransportOutcome,
} from "./workbookBatchOperation";
import { workbookBatchRecoveryItems } from "./workbookBatchRecoveryItems";
import {
  createWorkbookCellWriteProjection,
  workbookCellWriteShown,
} from "./workbookCellWriteProjection";

function required<T>(value: T | null | undefined): T {
  if (value === undefined || value === null)
    throw new Error("Expected fixture value");
  return value;
}
const authority = {
  actorId: "actor",
  incidentId: "incident",
  sessionIdentity: "session",
  role: "editor" as const,
  closed: false,
};
function batchPlan(recordId = "row", clear = false): WorkbookBatchPlan {
  return {
    operation: "applyWorkbookBulkMutation",
    recordIds: [recordId],
    request: {
      ...(clear
        ? {
            kind: "clear_cells_v1" as const,
            field_keys: ["timeline.activity_synopsis_text"] as [
              "timeline.activity_synopsis_text",
            ],
          }
        : {
            kind: "fill_down_v1" as const,
            field_key: "timeline.activity_synopsis_text",
            value: "Captured",
          }),
      view_schema_id: "cartulary.view.timeline.v2",
      targets: [{ record_id: recordId, base_row_version: 2 }],
    },
  };
}
const receipt: WorkbookBatchReceipt = {
  viewSchemaId: "cartulary.view.timeline.v2",
  changeSetId: "change",
  rows: [{ record_id: "row", row_version: 3, cells: {} }],
  conflicts: [],
};
const accepted = { kind: "acknowledged" as const, receipt };
async function settle() {
  for (let i = 0; i < 12; i++) await Promise.resolve();
}
function setup() {
  let id = 0;
  const transport: WorkbookBatchTransport = {
    capture: vi.fn((plan, authority, id) => ({
      id,
      plan,
      authority,
      apiBase: undefined,
      path: "/captured",
      body: JSON.stringify({ ...plan.request, client_txn_id: id }),
    })),
    send: vi.fn(async () => accepted),
  };
  const coordination = {
    pending: vi.fn<
      () => readonly {
        id: string;
        recordId: string | null;
        viewSchemaId: string;
      }[]
    >(() => []),
    sealPending: vi.fn(),
    available: () => true,
    reserve: () => () => {},
    conflicts: vi.fn(() => false),
    accepted: vi.fn(),
    refresh: vi.fn(async () => {}),
  };
  const owner = new WorkbookBatchOperationOwner(
    "incident",
    { create: () => `batch-${++id}` },
    coordination,
  );
  owner.configure(transport);
  owner.setAuthority(authority);
  return { owner, transport, coordination };
}
describe("Workbook batch operation ownership", () => {
  it("projects one logical batch through uncertainty conflicts refresh and completion", async () => {
    for (const clear of [false, true]) {
      const plan = (recordId = "row") => batchPlan(recordId, clear);
      const { owner, transport } = setup();
      vi.mocked(transport.send).mockResolvedValueOnce({ kind: "uncertain" });
      const id = required(owner.admit(plan(), { delivery: {} }));
      await settle();
      expect(
        workbookBatchRecoveryItems(owner.getSnapshot(), new Map()),
      ).toMatchObject([{ id, attention: "attention" }]);
      await owner.retry(id);
      await settle();
      expect(
        workbookBatchRecoveryItems(owner.getSnapshot(), new Map([[id, 1]])),
      ).toMatchObject([{ id, attention: "attention" }]);
      expect(
        workbookBatchRecoveryItems(owner.getSnapshot(), new Map()),
      ).toMatchObject([{ id, attention: "completed" }]);
      owner.suspend();
      expect(
        workbookBatchRecoveryItems(owner.getSnapshot(), new Map()),
      ).toEqual([]);
    }
  });

  it("marks every target cell from admission until the server answers", async () => {
    const view = "cartulary.view.timeline.v2";
    const synopsis = "timeline.activity_synopsis_text";
    const analyst = "timeline.analyst_text";
    const cell = (recordId: string, fieldKey: string) =>
      pendingCellWriteKey(view, recordId, fieldKey);
    const clear = (): WorkbookBatchPlan => ({
      operation: "applyWorkbookBulkMutation",
      recordIds: ["row", "edited"],
      request: {
        kind: "clear_cells_v1",
        field_keys: [synopsis, analyst],
        view_schema_id: view,
        targets: [
          { record_id: "row", base_row_version: 2 },
          { record_id: "edited", base_row_version: 2 },
        ],
      },
    });
    const { owner, transport } = setup();
    // One queued editor write shares a cell with the batch.
    const queued: PendingCellWriteFact = {
      viewSchemaId: view,
      recordId: "edited",
      fieldKey: synopsis,
      unitId: "unit",
      state: "pending",
      message: null,
      submitted: { value: "Typed" },
    };
    const writes = createWorkbookCellWriteProjection({
      facts: () => new Map([[cell("edited", synopsis), queued]]),
      conflicts: () => [],
      operations: () => [owner],
      subscribe: () => () => {},
    });
    const read = (recordId: string, fieldKey: string) =>
      writes.surface(view)(recordId, fieldKey);
    // Another surface reads the same projection and none of these cells.
    const elsewhere = writes.surface("another view");
    const changed = vi.fn();
    writes.subscribe(changed);
    let answer: (outcome: WorkbookBatchTransportOutcome) => void = () => {};
    const held = () =>
      new Promise<WorkbookBatchTransportOutcome>((resolve) => {
        answer = resolve;
      });
    vi.mocked(transport.send).mockImplementationOnce(held);
    const pending = (from = owner) => [...from.cellWrites().keys()];
    expect(owner.cellWrites().size).toBe(0);
    expect(read("row", synopsis)).toBeNull();

    // Admission marks every field of every record target at once.
    const id = required(owner.admit(clear(), { delivery: {} }));
    const admitted = owner.cellWrites();
    expect([...admitted.keys()].sort()).toEqual(
      [
        cell("row", synopsis),
        cell("row", analyst),
        cell("edited", synopsis),
        cell("edited", analyst),
      ].sort(),
    );
    expect(changed).toHaveBeenCalled();
    // The client holds what a clear stores, so its cells show that under
    // the pending marker; the queued editor write is newer and keeps showing
    // the value it submitted.
    const cleared = { kind: "pending", submitted: { value: null } };
    expect(read("row", synopsis)).toEqual(cleared);
    expect(read("edited", analyst)).toEqual(cleared);
    expect(workbookCellWriteShown(read("row", synopsis))).toEqual({
      value: null,
    });
    expect(read("edited", synopsis)).toEqual({
      kind: "pending",
      submitted: { value: "Typed" },
    });
    expect(read("other", synopsis)).toBeNull();
    const marked = writes.surface(view);
    await settle();
    // Dispatch changes no cell, so the map and the surface's reader keep
    // identity, and the other surface's reader never changed.
    expect(owner.getSnapshot().entries[0]?.phase).toBe("submitting");
    expect(owner.cellWrites()).toBe(admitted);
    expect(writes.surface(view)).toBe(marked);
    expect(writes.surface("another view")).toBe(elsewhere);
    expect(elsewhere("row", synopsis)).toBeNull();

    // A lost response may have been applied: the cells stay marked.
    answer({ kind: "uncertain" });
    await settle();
    expect(owner.getSnapshot().entries[0]?.phase).toBe("uncertain");
    expect(owner.cellWrites()).toBe(admitted);
    // Session loss conceals the batch, and its return shows it again.
    owner.suspend();
    expect(owner.cellWrites().size).toBe(0);
    owner.setAuthority(authority);
    expect(pending()).toHaveLength(4);
    // Acknowledgement ends every marker of the batch.
    owner.retry(id);
    await settle();
    expect(owner.getSnapshot().entries[0]?.phase).toBe("acknowledged");
    expect(owner.cellWrites().size).toBe(0);
    expect(read("row", synopsis)).toBeNull();
    expect(read("edited", analyst)).toBeNull();
    expect(read("edited", synopsis)?.kind).toBe("pending");

    // A rejected batch wrote nothing and leaves no mark; Recovery lists it.
    vi.mocked(transport.send).mockResolvedValueOnce({
      kind: "rejected",
      failure: { kind: "validation", message: "Refused" },
    });
    owner.admit(clear(), { delivery: {} });
    expect(pending()).toHaveLength(4);
    await settle();
    expect(owner.getSnapshot().entries.at(-1)?.phase).toBe("rejected");
    expect(pending()).toEqual([]);

    // A paste marks its columns on record targets only, a fill its one
    // field, and a tag assignment the Timeline tag collection.
    const each = setup();
    vi.mocked(each.transport.send).mockImplementation(held);
    each.owner.admit(
      {
        operation: "pasteWorkbookClipboard",
        recordIds: ["pasted"],
        request: {
          clipboard_text: "a\tb\nc\td",
          columns: [synopsis, analyst],
          start_field_key: synopsis,
          targets: [
            { kind: "record", record_id: "pasted", base_row_version: 1 },
            { kind: "create" },
          ],
          view_schema_id: view,
        },
      },
      { delivery: {} },
    );
    each.owner.admit(batchPlan("filled"), { delivery: {} });
    each.owner.admit(
      {
        operation: "applyWorkbookBulkMutation",
        recordIds: ["tagged"],
        request: {
          kind: "multi_row_tag_assignment_v1",
          tag_name: "Reviewed",
          view_schema_id: view,
          targets: [{ record_id: "tagged", base_row_version: 1 }],
        },
      },
      { delivery: {} },
    );
    expect([...each.owner.cellWrites().keys()].sort()).toEqual(
      [
        cell("pasted", synopsis),
        cell("pasted", analyst),
        cell("filled", synopsis),
        cell("tagged", "timeline.tags"),
      ].sort(),
    );
    // What these store is the server's to decide: each cell keeps its saved
    // value under the marker.
    expect([...each.owner.cellWrites().values()]).toEqual(
      Array.from({ length: 4 }, () => ({ kind: "pending", submitted: null })),
    );
  });

  it("captures once, distinguishes delivery from repetition, and preserves original targets", async () => {
    for (const clear of [false, true]) {
      const plan = (recordId = "row") => batchPlan(recordId, clear);
      const { owner, transport, coordination } = setup();
      vi.mocked(transport.send).mockResolvedValue({
        kind: "acknowledged",
        receipt: {
          ...receipt,
          rows: [{ record_id: "row", row_version: 5, cells: {} }],
        },
      });
      const original = plan();
      const earlierEdit = {
        id: "earlier-edit",
        recordId: "row",
        viewSchemaId: "cartulary.view.timeline.v2",
      };
      coordination.pending.mockReturnValue([earlierEdit]);
      let ready!: () => void;
      const admission = {
        delivery: {},
        ready: new Promise<void>((resolve) => {
          ready = resolve;
        }),
      };
      const id = owner.admit(original, admission);
      expect(owner.admit(original, admission)).toBe(id);
      expect(owner.allowsPending(earlierEdit)).toBe(true);
      owner.acceptPrerequisiteRow(earlierEdit.id, "row", 4);
      coordination.pending.mockReturnValue([]);
      const laterEdit = {
        id: "later-edit",
        recordId: "row",
        viewSchemaId: "cartulary.view.timeline.v2",
      };
      expect(owner.allowsPending(laterEdit)).toBe(false);
      expect(owner.allowsPending({ ...laterEdit, recordId: "unrelated" })).toBe(
        true,
      );
      owner.acceptPrerequisiteRow(laterEdit.id, "row", 50);
      Object.assign(original, { recordIds: ["new-selection"] });
      Object.assign(required(original.request.targets[0]), {
        base_row_version: 20,
      });
      ready();
      await settle();
      expect(transport.send).toHaveBeenCalledTimes(1);
      const attempt = required(
        required(owner.getSnapshot().entries[0]).attempt,
      );
      expect(attempt.plan.recordIds).toEqual(["row"]);
      expect(JSON.parse(attempt.body).targets[0].base_row_version).toBe(4);
      expect(Object.isFrozen(attempt.plan.request.targets)).toBe(true);
      expect(owner.allowsPending(laterEdit)).toBe(true);
      owner.admit(plan(), { delivery: {} });
      await settle();
      expect(transport.send).toHaveBeenCalledTimes(2);
    }
  });
  it("retains overlapping actions and explicitly replays the identical uncertain attempt", async () => {
    for (const clear of [false, true]) {
      const plan = (recordId = "row") => batchPlan(recordId, clear);
      const { owner, transport } = setup();
      vi.mocked(transport.send).mockResolvedValueOnce({ kind: "uncertain" });
      const first = required(owner.admit(plan(), { delivery: {} }));
      owner.admit(plan(), { delivery: {} });
      owner.admit(plan("unrelated"), { delivery: {} });
      await settle();
      expect(transport.send).toHaveBeenCalledTimes(2);
      expect(
        owner.getSnapshot().entries.find((entry) => entry.id === first)?.phase,
      ).toBe("uncertain");
      const captured = required(vi.mocked(transport.send).mock.calls[0])[0];
      owner.retry(first);
      owner.retry(first);
      await settle();
      expect(required(vi.mocked(transport.send).mock.calls[2])[0]).toBe(
        captured,
      );
      expect(transport.send).toHaveBeenCalledTimes(4);
      expect(transport.capture).toHaveBeenCalledTimes(3);
    }
  });
  it("retains complete acceptance across failed reads and recovers with reads only", async () => {
    for (const clear of [false, true]) {
      const plan = (recordId = "row") => batchPlan(recordId, clear);
      const { owner, transport, coordination } = setup();
      coordination.refresh.mockRejectedValueOnce(new Error("read failed"));
      const id = required(owner.admit(plan(), { delivery: {} }));
      await settle();
      expect(owner.getSnapshot().entries[0]).toMatchObject({
        receipt,
        phase: "acknowledged",
        reconciliation: "required",
      });
      owner.suspend();
      expect(owner.getSnapshot().entries).toEqual([]);
      owner.retry(id);
      expect(transport.send).toHaveBeenCalledTimes(1);
      owner.setAuthority({ ...authority, sessionIdentity: "reauthenticated" });
      owner.retry(id);
      await settle();
      expect(coordination.refresh).toHaveBeenCalledTimes(2);
      expect(transport.send).toHaveBeenCalledTimes(1);
      expect(required(owner.getSnapshot().entries[0]).reconciliation).toBe(
        "complete",
      );
    }
  });
  it("fences late receipts after replacement and never treats replay denial as proof of no commit", async () => {
    for (const clear of [false, true]) {
      const plan = (recordId = "row") => batchPlan(recordId, clear);
      const { owner, transport } = setup();
      vi.mocked(transport.send)
        .mockResolvedValueOnce({ kind: "uncertain" })
        .mockResolvedValueOnce({
          kind: "rejected",
          failure: {
            kind: "authorization_lost",
            message: "Access unavailable",
          },
        });
      const id = required(owner.admit(plan(), { delivery: {} }));
      await settle();
      owner.retry(id);
      await settle();
      owner.discard(id);
      expect(required(owner.getSnapshot().entries[0]).phase).toBe("uncertain");
      let finish!: (outcome: WorkbookBatchTransportOutcome) => void;
      vi.mocked(transport.send).mockImplementationOnce(
        () =>
          new Promise((resolve) => {
            finish = resolve;
          }),
      );
      owner.retry(id);
      owner.setAuthority({ ...authority, actorId: "replacement" });
      finish(accepted);
      await settle();
      expect(owner.getSnapshot().entries).toEqual([]);
    }
  });
  it("retains conflicts-only acceptance and blocks only overlapping batches until resolution", async () => {
    for (const clear of [false, true]) {
      const plan = (recordId = "row") => batchPlan(recordId, clear);
      const { owner, transport, coordination } = setup();
      coordination.conflicts.mockImplementation(
        (id?: string) => id === "batch-1",
      );
      vi.mocked(transport.send).mockResolvedValueOnce({
        kind: "acknowledged",
        receipt: { ...receipt, rows: [], changeSetId: null, conflicts: [] },
      });
      owner.admit(plan(), { delivery: {} });
      owner.admit(plan(), { delivery: {} });
      await settle();
      expect(
        required(owner.getSnapshot().entries[0]).receipt?.changeSetId,
      ).toBeNull();
      expect(transport.send).toHaveBeenCalledTimes(1);
      coordination.conflicts.mockReturnValue(false);
      owner.wake();
      await settle();
      expect(transport.send).toHaveBeenCalledTimes(2);
    }
  });
  it("suspends queued work through role loss and closure without changing its targets", async () => {
    for (const clear of [false, true]) {
      const plan = (recordId = "row") => batchPlan(recordId, clear);
      const { owner, transport } = setup();
      let ready!: () => void;
      owner.admit(plan(), {
        delivery: {},
        ready: new Promise<void>((resolve) => {
          ready = resolve;
        }),
      });
      owner.setAuthority({ ...authority, role: "viewer" });
      ready();
      await settle();
      expect(transport.send).not.toHaveBeenCalled();
      owner.setAuthority({ ...authority, closed: true });
      await settle();
      expect(transport.send).not.toHaveBeenCalled();
      owner.suspend();
      owner.retry("batch-1");
      await settle();
      expect(transport.send).not.toHaveBeenCalled();
      owner.setAuthority({ ...authority, sessionIdentity: "new-session" });
      await settle();
      expect(transport.send).toHaveBeenCalledOnce();
      expect(
        vi.mocked(transport.send).mock.calls[0]?.[0].plan.request.targets,
      ).toEqual([{ record_id: "row", base_row_version: 2 }]);
    }
  });
  it("lets conflict correction pass later waiting batches and advances only undispatched versions", async () => {
    for (const clear of [false, true]) {
      const plan = (recordId = "row") => batchPlan(recordId, clear);
      const { owner, transport, coordination } = setup();
      coordination.conflicts.mockReturnValue(true);
      const first = required(owner.admit(plan(), { delivery: {} }));
      const second = required(owner.admit(plan(), { delivery: {} }));
      await settle();
      expect(transport.send).toHaveBeenCalledOnce();
      expect(owner.blocksRecord("row", first)).toBe(false);
      owner.acceptBatchRow(first, "row", 4);
      owner.acceptBatchRow(first, "row", 3);
      expect(
        owner.getSnapshot().entries.find((entry) => entry.id === first)?.attempt
          ?.plan.request.targets[0],
      ).toMatchObject({ base_row_version: 2 });
      expect(
        owner.getSnapshot().entries.find((entry) => entry.id === second)?.plan
          .request.targets[0],
      ).toMatchObject({ base_row_version: 4 });
      coordination.conflicts.mockReturnValue(false);
      owner.wake();
      await settle();
      expect(transport.send).toHaveBeenCalledTimes(2);
    }
  });
  it("keeps late accepted work hidden during session uncertainty and reconciles after recovery", async () => {
    for (const clear of [false, true]) {
      const plan = (recordId = "row") => batchPlan(recordId, clear);
      const { owner, transport, coordination } = setup();
      let finish!: (value: WorkbookBatchTransportOutcome) => void;
      vi.mocked(transport.send).mockImplementationOnce(
        () =>
          new Promise((resolve) => {
            finish = resolve;
          }),
      );
      const id = required(owner.admit(plan(), { delivery: {} }));
      await settle();
      owner.suspend();
      finish(accepted);
      await settle();
      expect(owner.getSnapshot().entries).toEqual([]);
      expect(coordination.refresh).not.toHaveBeenCalled();
      owner.setAuthority({ ...authority, sessionIdentity: "recovered" });
      expect(owner.getSnapshot().entries[0]?.receipt).toEqual(receipt);
      owner.retry(id);
      await settle();
      expect(transport.send).toHaveBeenCalledOnce();
      expect(coordination.refresh).toHaveBeenCalledOnce();
    }
  });
  it("releases older completed payloads after remount reads while retaining conflicts", async () => {
    for (const clear of [false, true]) {
      const plan = (recordId = "row") => batchPlan(recordId, clear);
      const { owner, coordination } = setup();
      coordination.refresh.mockRejectedValue(new Error("detached"));
      const first = required(owner.admit(plan("a"), { delivery: {} }));
      const second = required(owner.admit(plan("b"), { delivery: {} }));
      const third = required(owner.admit(plan("c"), { delivery: {} }));
      await settle();
      coordination.conflicts.mockImplementation((id?: string) => id === first);
      owner.surfaceRefreshed(receipt.viewSchemaId);
      expect(owner.getSnapshot().entries.map((entry) => entry.id)).toEqual([
        first,
        third,
      ]);
      expect(
        owner.getSnapshot().entries.some((entry) => entry.id === second),
      ).toBe(false);
      coordination.conflicts.mockReturnValue(false);
      owner.wake();
      await settle();
      expect(owner.getSnapshot().entries.map((entry) => entry.id)).toEqual([
        third,
      ]);
    }
  });
});
