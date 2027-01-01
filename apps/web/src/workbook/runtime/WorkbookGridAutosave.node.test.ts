import { describe, expect, it, vi } from "vitest";
import { timelineRow } from "../../testing/workbookFixtureData";
import { classifyWorkbookOperationFailure } from "../adapters/workbookOperationErrorPolicy";
import { timelineViewSchemaId } from "../models/workbookSurfaceRegistry";
import type { WorkbookOperationFailure } from "../mutations/workbookOperationOutcome";
import type { WorkbookPendingMutationPort } from "../ports/WorkbookPendingMutationPort";
import type { WorkbookQueryRow } from "../query/WorkbookQueryRow";
import { createWorkbookMutationRuntime } from "./createWorkbookMutationRuntime";
import { pendingCellWriteKey } from "./pending/workbookPendingQueue";
import { workbookCellWriteShown } from "./workbookCellWriteProjection";

const incidentId = "10000000-0000-4000-8000-000000000001";
const recordId = "20000000-0000-4000-8000-000000000001";
const fieldKey = "timeline.activity_synopsis_text";

type WorkbookRuntime = ReturnType<typeof createWorkbookMutationRuntime>;

/** What the cell shows in place of its saved value. */
function shownEdit(runtime: WorkbookRuntime) {
  return workbookCellWriteShown(
    runtime.cellWrites.surface(timelineViewSchemaId)(recordId, fieldKey),
  )?.value;
}

function fixture() {
  let sequence = 0;
  const replies: Array<
    (value: Awaited<ReturnType<WorkbookPendingMutationPort["execute"]>>) => void
  > = [];
  const execute = vi.fn<WorkbookPendingMutationPort["execute"]>(
    () => new Promise((resolve) => replies.push(resolve)),
  );
  const runtime = createWorkbookMutationRuntime(
    { incidentId, clientInstanceId: "grid-autosave-client" },
    { create: () => `grid-autosave-${++sequence}` },
    { execute },
  );
  runtime.setAuthority({
    actorId: "actor",
    sessionIdentity: "session",
    incidentId,
    role: "editor",
    closed: false,
  });
  let saved: WorkbookQueryRow = timelineRow({
    captureState: "rough",
    recordId,
    rowVersion: 1,
  });
  const initial = structuredClone(saved);
  runtime.explicitPatches.acceptRow(saved);
  const identity = (field = fieldKey) => ({
    viewSchemaId: timelineViewSchemaId,
    recordId,
    fieldKey: field,
  });
  const author = (value: string, field = fieldKey) =>
    runtime.gridDrafts.update(identity(field), saved, value);
  const edit = (
    value: string,
    field = fieldKey,
    dependencies: readonly string[] = [],
  ) => {
    author(value, field);
    return runtime.enqueuePatch({
      baseline: initial,
      dependencies,
      baseRowVersion: 1,
      changes: [{ field_key: field, value }],
      fieldKey: field,
      recordId,
      rowLabel: "Event",
      surfaceLabel: "Timeline",
      viewSchemaId: timelineViewSchemaId,
    });
  };
  const accept = (index: number, version: number) => {
    const unit = execute.mock.calls[index]?.[0].unit;
    const cells = { ...saved.cells };
    if (unit?.identity.kind === "patch")
      for (const change of unit.identity.changes)
        cells[change.field_key] = { value: change.value };
    const row = { ...saved, row_version: version, cells };
    saved = row;
    replies[index]?.({
      kind: "accepted",
      value: {
        changeSetId: `30000000-0000-4000-8000-${String(version).padStart(12, "0")}`,
        viewSchemaId: timelineViewSchemaId,
        row: { ...row, view_schema_id: timelineViewSchemaId },
      },
    });
  };
  const observe = (version: number, fields: Record<string, unknown>) => {
    saved = {
      ...saved,
      row_version: version,
      cells: {
        ...saved.cells,
        ...Object.fromEntries(
          Object.entries(fields).map(([field, value]) => [field, { value }]),
        ),
      },
    };
    runtime.explicitPatches.observeQuery(saved);
  };
  /** A colleague's change arrives as an event. */
  const change = (version: number, value: string) =>
    runtime.explicitPatches.observeRecordChanged({
      record_id: recordId,
      row_version: version,
      client_txn_id: `remote-${version}`,
      change_set_id: `change-${version}`,
      actor_user_id: "other",
      changed_field_keys: [fieldKey],
      affected_views: [
        {
          view_schema_id: timelineViewSchemaId,
          change_kind: "patch",
          patch_cells: {
            record_id: recordId,
            row_version: version,
            cells: { [fieldKey]: { value } },
          },
        },
      ],
    });
  const pause = () => runtime.pendingQueue().model.pauseForAuthRecovery();
  const resume = () => {
    runtime.pendingQueue().model.resumeAfterAuthRecovery();
    runtime.requestDrain();
  };
  const reject = (
    index: number,
    kind: "retryable" | "validation" | "authorization_lost",
  ) => refuse(index, { kind, message: "Test rejection" });
  const refuse = (index: number, failure: WorkbookOperationFailure) =>
    replies[index]?.({ kind: "rejected", failure });
  return {
    runtime,
    execute,
    edit,
    accept,
    author,
    identity,
    observe,
    change,
    pause,
    resume,
    reject,
    refuse,
    initial,
  };
}

describe("Committed grid autosave", () => {
  it("does not report queue admission as authoritative editor acceptance", () => {
    const f = fixture();
    f.runtime.invalidate({ kind: "session_unavailable" });
    expect(f.edit("A").kind).not.toBe("accepted");
    expect(f.execute).not.toHaveBeenCalled();
    f.runtime.invalidate({ kind: "runtime_disposed" });
  });

  it("keeps a newer same-field edit when its predecessor is acknowledged", async () => {
    const f = fixture();
    f.edit("A");
    await vi.waitFor(() => expect(f.execute).toHaveBeenCalledTimes(1));
    f.edit("B");
    f.accept(0, 2);
    await vi.waitFor(() => expect(f.execute).toHaveBeenCalledTimes(2));
    expect(shownEdit(f.runtime)).toBe("B");
    f.accept(1, 3);
    await vi.waitFor(() =>
      expect(f.runtime.pendingQueue().model.snapshot().units).toHaveLength(0),
    );
    f.runtime.invalidate({ kind: "runtime_disposed" });
  });

  it("does not regress a newer authoring baseline when an older predecessor receipt arrives", async () => {
    const f = fixture();
    f.edit("A");
    await vi.waitFor(() => expect(f.execute).toHaveBeenCalledTimes(1));
    f.observe(3, { [fieldKey]: "Remote after A" });
    const reviewed = f.runtime.explicitPatches.latestRow(recordId);
    if (!reviewed) throw new Error("Expected current saved row");
    f.runtime.gridDrafts.review(f.identity(), reviewed);
    const b = f.edit("B authored against three");
    f.accept(0, 2);
    await vi.waitFor(() => expect(f.execute).toHaveBeenCalledTimes(2));
    expect(f.execute.mock.calls[1]?.[0].committedRowVersion).toBe(3);
    f.accept(1, 4);
    if (b.kind !== "admitted") throw new Error("Expected admission");
    expect((await b.completion).kind).toBe("accepted");
    f.runtime.invalidate({ kind: "runtime_disposed" });
  });

  it("prepares an undispatched dependent edit from the accepted predecessor version", async () => {
    const f = fixture();
    f.edit("A");
    await vi.waitFor(() => expect(f.execute).toHaveBeenCalledTimes(1));
    f.edit("B", "timeline.analyst_text");
    f.accept(0, 2);
    await vi.waitFor(() => expect(f.execute).toHaveBeenCalledTimes(2));
    expect(f.execute.mock.calls[1]?.[0].committedRowVersion).toBe(2);
    f.accept(1, 3);
    f.runtime.invalidate({ kind: "runtime_disposed" });
  });

  it("settles coalesced contributors without claiming superseded text was saved", async () => {
    const f = fixture();
    f.pause();
    const a = f.edit("A"),
      b = f.edit("B"),
      other = f.edit("Analyst", "timeline.analyst_text");
    if (
      a.kind !== "admitted" ||
      b.kind !== "admitted" ||
      other.kind !== "admitted"
    )
      throw new Error("Expected admissions");
    expect(new Set([a.unitId, b.unitId, other.unitId]).size).toBe(1);
    const settled = vi.fn();
    void b.completion.then(settled);
    f.resume();
    await vi.waitFor(() => expect(f.execute).toHaveBeenCalledTimes(1));
    expect(settled).not.toHaveBeenCalled();
    expect(f.execute.mock.calls[0]?.[0].unit.identity).toMatchObject({
      changes: [
        { field_key: fieldKey, value: "B" },
        { field_key: "timeline.analyst_text", value: "Analyst" },
      ],
    });
    f.accept(0, 2);
    expect(await a.completion).toMatchObject({ kind: "superseded" });
    expect(await b.completion).toEqual({ kind: "accepted" });
    expect(await other.completion).toEqual({ kind: "accepted" });
    expect(f.runtime.gridDrafts.read(f.identity())).toBeNull();
    f.runtime.invalidate({ kind: "runtime_disposed" });
  });

  it("preserves newer unsubmitted equal-valued authoring through acknowledgement", async () => {
    const f = fixture();
    const a = f.edit("A");
    await vi.waitFor(() => expect(f.execute).toHaveBeenCalledTimes(1));
    f.author("B");
    f.author("A");
    f.accept(0, 2);
    if (a.kind !== "admitted") throw new Error("Expected admission");
    await a.completion;
    expect(f.runtime.gridDrafts.read(f.identity())?.value).toBe("A");
    expect(
      f.runtime.gridDrafts.staleFields(
        f.identity(),
        f.runtime.explicitPatches.latestRow(recordId) ?? f.initial,
      ),
    ).toEqual([]);
    f.runtime.invalidate({ kind: "runtime_disposed" });
  });

  it("prepares unrelated collaboration changes but halts changed dependencies for review", async () => {
    const f = fixture();
    f.pause();
    f.edit("A");
    f.observe(2, { "timeline.analyst_text": "Remote" });
    f.resume();
    await vi.waitFor(() => expect(f.execute).toHaveBeenCalledTimes(1));
    expect(f.execute.mock.calls[0]?.[0].committedRowVersion).toBe(2);
    f.accept(0, 3);
    await vi.waitFor(() =>
      expect(f.runtime.pendingQueue().model.snapshot().units).toHaveLength(0),
    );
    f.pause();
    const b = f.edit("B", fieldKey, ["timeline.analyst_text"]);
    f.observe(4, { "timeline.analyst_text": "Changed dependency" });
    f.resume();
    if (b.kind !== "admitted") throw new Error("Expected admission");
    expect(await b.completion).toMatchObject({ kind: "stale_target" });
    expect(f.execute).toHaveBeenCalledTimes(1);
    expect(f.runtime.gridDrafts.read(f.identity())?.value).toBe("B");
    expect((await f.runtime.discardBlockedEdit()).ok).toBe(true);
    f.runtime.invalidate({ kind: "runtime_disposed" });
  });

  it("replays the captured attempt after collaboration advances the record", async () => {
    const f = fixture();
    f.edit("A");
    await vi.waitFor(() => expect(f.execute).toHaveBeenCalledTimes(1));
    const captured = structuredClone(f.execute.mock.calls[0]?.[0]);
    f.observe(9, { [fieldKey]: "Remote" });
    f.reject(0, "retryable");
    await vi.waitFor(() =>
      expect(f.runtime.pendingQueue().model.snapshot().inFlightCount).toBe(0),
    );
    f.runtime.requestDrain();
    await vi.waitFor(() => expect(f.execute).toHaveBeenCalledTimes(2));
    expect(f.execute.mock.calls[1]?.[0]).toEqual(captured);
    f.accept(1, 2);
    await vi.waitFor(() =>
      expect(f.runtime.pendingQueue().model.snapshot().units).toHaveLength(0),
    );
    expect(f.runtime.explicitPatches.latestRow(recordId)?.row_version).toBe(9);
    f.runtime.invalidate({ kind: "runtime_disposed" });
  });

  it("keeps a unit refused with 503 service_unavailable queued and replays its captured request", async () => {
    const f = fixture();
    const ticket = f.edit("A");
    if (ticket.kind !== "admitted") throw new Error("Expected admission");
    let settled = false;
    void ticket.completion.then(() => {
      settled = true;
    });
    await vi.waitFor(() => expect(f.execute).toHaveBeenCalledTimes(1));
    const captured = structuredClone(f.execute.mock.calls[0]?.[0]);
    f.refuse(
      0,
      classifyWorkbookOperationFailure(
        {
          code: "service_unavailable",
          status: 503,
          retryable: true,
          request_id: "request-unavailable",
          message: "service unavailable",
          details: { reason_code: "admission_paused" },
        },
        "patchRecord",
      ),
    );
    await vi.waitFor(() =>
      expect(f.runtime.pendingQueue().model.snapshot().inFlightCount).toBe(0),
    );
    // Refused before admission: not applied, not failed, still queued.
    const queue = f.runtime.pendingQueue().model.snapshot();
    expect(queue.halted).toBeNull();
    expect(queue.units.map((unit) => unit.status)).toEqual(["queued"]);
    expect(f.runtime.getSnapshot().primaryLabel).toBe("Syncing");
    expect(f.runtime.gridDrafts.read(f.identity())?.value).toBe("A");
    expect(settled).toBe(false);
    // The scheduled replay resends the captured request and transaction ID.
    await vi.waitFor(() => expect(f.execute).toHaveBeenCalledTimes(2), {
      timeout: 3_000,
    });
    expect(f.execute.mock.calls[1]?.[0]).toEqual(captured);
    f.accept(1, 2);
    expect(await ticket.completion).toEqual({ kind: "accepted" });
    expect(f.runtime.pendingQueue().model.snapshot().units).toHaveLength(0);
    f.runtime.invalidate({ kind: "runtime_disposed" });
  });

  it("retains contiguous collaboration rows and refuses sparse gaps without altering captured replay", async () => {
    const f = fixture();
    f.change(2, "Remote two");
    expect(
      f.runtime.explicitPatches.latestRow(recordId)?.cells[fieldKey]?.value,
    ).toBe("Remote two");
    f.change(4, "Missing predecessor");
    expect(f.runtime.explicitPatches.latestVersion(recordId)).toBe(4);
    expect(f.runtime.explicitPatches.latestRow(recordId)?.row_version).toBe(2);
    f.pause();
    const ticket = f.edit("Retained local");
    f.resume();
    if (ticket.kind !== "admitted") throw new Error("Expected local admission");
    expect((await ticket.completion).kind).toBe("stale_target");
    expect(f.execute).not.toHaveBeenCalled();
    expect(f.runtime.gridDrafts.read(f.identity())?.value).toBe(
      "Retained local",
    );
    f.runtime.invalidate({ kind: "runtime_disposed" });
  });

  it("keeps acceptance and newer text when refresh fails and recovers by reads after remount", async () => {
    const f = fixture();
    const refresh = vi.fn(async () => {
      throw new Error("Read unavailable");
    });
    const detach = f.runtime.registerSurface(timelineViewSchemaId, refresh);
    const a = f.edit("A");
    await vi.waitFor(() => expect(f.execute).toHaveBeenCalledTimes(1));
    f.author("Unsubmitted B");
    f.accept(0, 2);
    if (a.kind !== "admitted") throw new Error("Expected admission");
    expect(await a.completion).toEqual({ kind: "accepted" });
    await vi.waitFor(() => expect(refresh).toHaveBeenCalledTimes(1));
    expect(f.runtime.explicitPatches.latestRow(recordId)).toMatchObject({
      row_version: 2,
      cells: { [fieldKey]: { value: "A" } },
    });
    f.runtime.explicitPatches.observeQuery(f.initial);
    expect(f.runtime.explicitPatches.latestRow(recordId)?.row_version).toBe(2);
    expect(f.runtime.getRefreshRecoverySnapshot()).toContain(
      timelineViewSchemaId,
    );
    await f.runtime.refreshSurface(timelineViewSchemaId);
    expect(refresh).toHaveBeenCalledTimes(2);
    expect(f.execute).toHaveBeenCalledTimes(1);
    detach();
    const recover = vi.fn(async () => {});
    f.runtime.registerSurface(timelineViewSchemaId, recover);
    await vi.waitFor(() => expect(recover).toHaveBeenCalledTimes(1));
    expect(f.runtime.gridDrafts.read(f.identity())?.value).toBe(
      "Unsubmitted B",
    );
    expect(f.execute).toHaveBeenCalledTimes(1);
    f.runtime.invalidate({ kind: "runtime_disposed" });
  });

  it("preserves newer refused text when a full queue predecessor completes", async () => {
    const f = fixture();
    f.edit("A");
    await vi.waitFor(() => expect(f.execute).toHaveBeenCalledTimes(1));
    for (let index = 0; index < 63; index++) {
      f.runtime.pendingQueue().model.sealPending();
      expect(f.edit(`Queued ${index}`).kind).toBe("admitted");
    }
    f.runtime.pendingQueue().model.sealPending();
    expect(f.edit("Refused").kind).toBe("rejected_mutation");
    f.accept(0, 2);
    await vi.waitFor(() => expect(f.execute).toHaveBeenCalledTimes(2));
    expect(shownEdit(f.runtime)).toBe("Refused");
    expect(f.runtime.gridDrafts.read(f.identity())?.value).toBe("Refused");
    // Discarding the edit at its cell ends the refusal: the queue's newest
    // write on the cell shows again.
    f.runtime.discardGridEdit(f.identity());
    expect(shownEdit(f.runtime)).toBe("Queued 62");
    expect(f.runtime.gridDrafts.read(f.identity())).toBeNull();
    f.runtime.invalidate({ kind: "runtime_disposed" });
  });

  it("requests current authorization after denial without retiring readable raw work", async () => {
    const f = fixture();
    const report = vi.spyOn(f.runtime.ownerAuthority, "reportUncertain");
    const dispatched = f.runtime.ownerAuthority.revision();
    f.edit("Denied but retained");
    await vi.waitFor(() => expect(f.execute).toHaveBeenCalledTimes(1));
    f.reject(0, "authorization_lost");
    // The denial reports under the revision its dispatch began in.
    await vi.waitFor(() =>
      expect(report).toHaveBeenCalledExactlyOnceWith(dispatched),
    );
    expect(f.runtime.retired).toBe(false);
    expect(f.runtime.getSnapshot().authPaused).toBe(true);
    // Uncertain authorization conceals the raw draft and keeps it; restored
    // authority exposes it again (REQ-03-100).
    expect(f.runtime.isAuthoritySuspended()).toBe(true);
    expect(f.runtime.gridDrafts.read(f.identity())).toBeNull();
    f.runtime.setAuthority({
      actorId: "actor",
      sessionIdentity: "session",
      incidentId: f.runtime.scope.incidentId,
      role: "editor",
      closed: false,
    });
    expect(f.runtime.gridDrafts.read(f.identity())?.value).toBe(
      "Denied but retained",
    );
    f.runtime.invalidate({ kind: "runtime_disposed" });
  });

  it("discards only the rejected operation while retaining newer raw and queued work", async () => {
    const f = fixture();
    f.edit("A");
    await vi.waitFor(() => expect(f.execute).toHaveBeenCalledTimes(1));
    const b = f.edit("B");
    f.reject(0, "validation");
    await vi.waitFor(() =>
      expect(f.runtime.pendingQueue().model.snapshot().halted).not.toBeNull(),
    );
    expect((await f.runtime.discardBlockedEdit()).ok).toBe(true);
    await vi.waitFor(() => expect(f.execute).toHaveBeenCalledTimes(2));
    expect(shownEdit(f.runtime)).toBe("B");
    expect(f.runtime.gridDrafts.read(f.identity())?.value).toBe("B");
    f.accept(1, 2);
    if (b.kind !== "admitted") throw new Error("Expected admission");
    expect(await b.completion).toEqual({ kind: "accepted" });
    f.runtime.invalidate({ kind: "runtime_disposed" });
  });

  it("corrects or discards a rejected value from its cell and never resends it", async () => {
    const f = fixture();
    const queue = () => f.runtime.pendingQueue().model.snapshot();
    const cell = () =>
      f.runtime.cellWrites.surface(timelineViewSchemaId)(recordId, fieldKey);
    const shown = () => shownEdit(f.runtime);
    f.edit("Too long");
    await vi.waitFor(() => expect(f.execute).toHaveBeenCalledTimes(1));
    f.reject(0, "validation");
    await vi.waitFor(() => expect(cell()?.kind).toBe("rejected"));
    expect(shown()).toBe("Too long");
    // The rejection is announced once, by field and row, without identifiers.
    const announced = f.runtime.takeSaveAnnouncement();
    expect(announced).toMatchObject({
      priority: "assertive",
      message: "Activity Synopsis, Timeline row: edit not saved.",
    });
    expect(announced?.message).not.toContain(recordId);
    expect(f.runtime.takeSaveAnnouncement()).toBeNull();

    // The value the rejection refused is refused at the cell: nothing is
    // admitted or sent, and the rejected write keeps its place.
    expect(f.edit("Too long")).toEqual({
      kind: "validation_error",
      message: "Test rejection",
    });
    expect(queue().units).toHaveLength(1);
    expect(queue().halted).not.toBeNull();
    expect(f.execute).toHaveBeenCalledTimes(1);

    // A correction is admitted, and the rejected value leaves the queue.
    const corrected = f.edit("Short");
    if (corrected.kind !== "admitted") throw new Error("Expected admission");
    expect(queue().halted).toBeNull();
    expect(queue().units).toHaveLength(1);
    expect(cell()?.kind).toBe("pending");
    await vi.waitFor(() => expect(f.execute).toHaveBeenCalledTimes(2));
    expect(f.execute.mock.calls[1]?.[0].unit.identity).toMatchObject({
      changes: [{ field_key: fieldKey, value: "Short" }],
    });
    f.accept(1, 2);
    expect(await corrected.completion).toEqual({ kind: "accepted" });
    expect(cell()).toBeNull();

    // Cancelling the editor of a rejected cell discards the value there:
    // the cell shows the saved value again and later work resumes.
    f.edit("Refused again");
    await vi.waitFor(() => expect(f.execute).toHaveBeenCalledTimes(3));
    const later = f.edit("Later", "timeline.source_text");
    f.reject(2, "validation");
    await vi.waitFor(() => expect(cell()?.kind).toBe("rejected"));
    f.runtime.discardGridEdit(f.identity());
    expect(cell()).toBeNull();
    expect(shown()).toBeUndefined();
    expect(queue().halted).toBeNull();
    await vi.waitFor(() => expect(f.execute).toHaveBeenCalledTimes(4));
    expect(JSON.stringify(f.execute.mock.calls[3]?.[0].unit)).not.toContain(
      "Refused again",
    );
    f.accept(3, 3);
    if (later.kind !== "admitted") throw new Error("Expected admission");
    expect(await later.completion).toEqual({ kind: "accepted" });

    // A cell with nothing rejected has nothing to discard.
    f.runtime.discardGridEdit(f.identity());
    expect(queue().units).toEqual([]);
    f.runtime.invalidate({ kind: "runtime_disposed" });
  });

  it("takes an edit back to the saved value as no change unless a write waits for the cell", async () => {
    const f = fixture();
    const queue = () => f.runtime.pendingQueue().model.snapshot();
    const draft = () => f.runtime.gridDrafts.read(f.identity());
    const saved = String(f.initial.cells[fieldKey]?.value);

    // Nothing waits: no write, and the draft is answered.
    expect(f.edit(saved)).toEqual({ kind: "unchanged" });
    expect(draft()).toBeNull();
    expect(queue().units).toEqual([]);

    // The saved value is the latest one known, not the one the edit began on.
    f.edit("Newly saved");
    await vi.waitFor(() => expect(f.execute).toHaveBeenCalledTimes(1));

    // A write on its way would replace the saved value, so its return is sent.
    f.pause();
    expect(f.edit(saved).kind).toBe("admitted");
    expect(draft()?.value).toBe(saved);
    f.accept(0, 2);
    await vi.waitFor(() =>
      expect(f.runtime.explicitPatches.latestVersion(recordId)).toBe(2),
    );
    f.resume();
    await vi.waitFor(() => expect(f.execute).toHaveBeenCalledTimes(2));
    f.accept(1, 3);
    await vi.waitFor(() => expect(queue().units).toEqual([]));
    f.edit("Newly saved");
    await vi.waitFor(() => expect(f.execute).toHaveBeenCalledTimes(3));
    f.accept(2, 4);
    await vi.waitFor(() => expect(queue().units).toEqual([]));
    expect(f.edit("Newly saved")).toEqual({ kind: "unchanged" });
    expect(f.execute).toHaveBeenCalledTimes(3);

    // Back to the saved value, a rejected one is discarded and replay resumes.
    f.edit("Refused");
    await vi.waitFor(() => expect(f.execute).toHaveBeenCalledTimes(4));
    f.reject(3, "validation");
    await vi.waitFor(() => expect(queue().halted).not.toBeNull());
    expect(f.edit("Newly saved")).toEqual({ kind: "unchanged" });
    expect(queue().halted).toBeNull();
    expect(queue().units).toEqual([]);
    expect(draft()).toBeNull();
    expect(shownEdit(f.runtime)).toBeUndefined();

    // In conflict the saved value is one of the answers, not no answer.
    f.edit("Mine");
    await vi.waitFor(() => expect(f.execute).toHaveBeenCalledTimes(5));
    f.refuse(4, {
      kind: "same_field_conflict",
      message: "Test conflict",
      conflict: {
        record_id: recordId,
        field_key: fieldKey,
        conflict_token: "token",
        conflict_resolution_class: "text_compare_merge",
        base_row_version: 4,
        current_row_version: 5,
        client_value: "Mine",
        server_value: "Newly saved",
      },
    });
    await vi.waitFor(() =>
      expect(f.runtime.getSnapshot().conflicts).toHaveLength(1),
    );
    expect(f.edit("Newly saved").kind).toBe("admitted");
    f.runtime.invalidate({ kind: "runtime_disposed" });
  });

  it("settles an unsent edit whose text is saved already without a request", async () => {
    const f = fixture();
    const queue = () => f.runtime.pendingQueue().model.snapshot();
    f.edit("A");
    await vi.waitFor(() => expect(f.execute).toHaveBeenCalledTimes(1));
    // B and back to A wait behind the first write, which then saves A.
    f.edit("B");
    const again = f.edit("A");
    if (again.kind !== "admitted") throw new Error("Expected admission");
    f.accept(0, 2);
    expect((await again.completion).kind).toBe("accepted");
    expect(f.execute).toHaveBeenCalledTimes(1);
    expect(queue().units).toEqual([]);
    expect(f.runtime.gridDrafts.read(f.identity())).toBeNull();
    expect(f.runtime.getSnapshot().primaryLabel).toBe("Saved");

    // A paste on its way would replace the saved text, so its return is sent.
    const paste = vi
      .spyOn(f.runtime.batches, "cellWrites")
      .mockReturnValue(
        new Map([
          [
            pendingCellWriteKey(timelineViewSchemaId, recordId, fieldKey),
            { kind: "pending", submitted: null },
          ],
        ]),
      );
    expect(f.edit("A").kind).toBe("admitted");
    await vi.waitFor(() => expect(f.execute).toHaveBeenCalledTimes(2));
    f.accept(1, 3);
    await vi.waitFor(() => expect(queue().units).toEqual([]));
    paste.mockRestore();

    // A newer version is known, but not its row: the saved text is unknown.
    f.change(5, "A");
    expect(f.edit("A").kind).toBe("admitted");
    f.runtime.invalidate({ kind: "runtime_disposed" });
  });
});
