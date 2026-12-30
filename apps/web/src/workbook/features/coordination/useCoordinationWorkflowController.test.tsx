import { requireViewContract } from "@cartulary/view-contracts";
import {
  act,
  fireEvent,
  render,
  renderHook,
  screen,
} from "@testing-library/react";
import { expect, it, vi } from "vitest";
import { deferred } from "../../../testing/fetchMockTestSupport";
import {
  taskRow as committedTaskRow,
  taskAuthority,
  taskReceipt,
} from "../../../testing/taskWorkbookTestSupport";
import type { RecordPatchTransport } from "../../adapters/workbookRecordPatchTransport";
import { useGenericSurfaceMutationController } from "../../hooks/useGenericSurfaceMutationController";
import type { WorkbookQueryRow } from "../../query/WorkbookQueryRow";
import { createWorkbookMutationRuntime } from "../../runtime/createWorkbookMutationRuntime";
import { CoordinationWorkflowBindings } from "./CoordinationWorkflowBindings";
import {
  TaskLifecycleDraftStore,
  taskLifecycleChanges,
  taskPatchErrors,
  taskStatuses,
  taskViewId,
} from "./taskLifecycleModel";
import { useCoordinationWorkflowController } from "./useCoordinationWorkflowController";

const taskRow: WorkbookQueryRow = {
  record_id: "task-1",
  row_version: 7,
  cells: {
    "task.status": { value: "open" },
    "task.owner_user_id": { value: "member-1" },
  },
};
function mutationPorts() {
  return {
    submitPatchMutation: vi.fn(async () => ({
      changeSetId: "receipt",
      row: taskRow,
      viewSchemaId: taskViewId,
    })),
  };
}
function setup(row = taskRow) {
  const mutation = mutationPorts(),
    drafts = new TaskLifecycleDraftStore();
  return {
    mutation,
    drafts,
    ...renderHook(
      (props) =>
        useCoordinationWorkflowController({ mutation, drafts, ...props }),
      { initialProps: { row, disabled: false } },
    ),
  };
}
it("counts Task admission once and settles save status before detached refresh recovery", async () => {
  for (const failedRefresh of [false, true]) {
    const response =
      deferred<Awaited<ReturnType<RecordPatchTransport["send"]>>>();
    const read = deferred<void>();
    const runtime = createWorkbookMutationRuntime(
      { incidentId: taskAuthority.incidentId, clientInstanceId: "task-status" },
      { create: () => "task-status-attempt" },
      { execute: vi.fn() },
    );
    const send = vi.fn<RecordPatchTransport["send"]>(() => response.promise);
    const refresh = vi.fn(() => read.promise);
    const row = committedTaskRow();
    runtime.explicitPatches.configure({ send }, async () => row);
    runtime.setAuthority(taskAuthority);
    runtime.registerSurface(taskViewId, refresh);
    const hook = renderHook(() => {
      const mutation = useGenericSurfaceMutationController({
        mutationRuntime: runtime,
        sheetRef: { kind: "view_schema", id: taskViewId },
        surfaceLabel: "Task Requests",
        selectedRecordId: row.record_id,
      });
      return useCoordinationWorkflowController({
        mutation,
        drafts: runtime.taskDrafts,
        row,
        disabled: mutation.mutationPending,
      });
    });
    act(() => {
      hook.result.current.update("task.status", "blocked");
      hook.result.current.update("task.blocked_reason", "Waiting");
    });
    let submitted!: Promise<void>;
    act(() => {
      submitted = hook.result.current.submit();
      void hook.result.current.submit();
    });
    await vi.waitFor(() => expect(send).toHaveBeenCalledOnce());
    expect.soft(runtime.getSnapshot().explicitInFlightCount).toBe(1);
    hook.unmount();
    response.resolve({ kind: "acknowledged", receipt: taskReceipt() });
    await vi.waitFor(() => expect(refresh).toHaveBeenCalledOnce());
    expect.soft(runtime.getSnapshot().primaryLabel).toBe("Saved");
    expect(runtime.explicitPatches.getSnapshot().entries[0]?.receipt).toEqual(
      taskReceipt(),
    );
    if (failedRefresh) read.reject(new Error("read unavailable"));
    else read.resolve();
    await submitted;
    expect(runtime.getSnapshot().primaryLabel).toBe("Saved");
    expect(
      runtime.explicitPatches.getSnapshot().entries[0]?.reconciliation,
    ).toBe(failedRefresh ? "required" : "complete");
    runtime.registerSurface(taskViewId, async () => {});
    const entry = runtime.explicitPatches.getSnapshot().entries[0];
    if (!entry) throw new Error("Missing Task receipt");
    await runtime.explicitPatches.refresh(entry.id);
    expect(send).toHaveBeenCalledOnce();
    runtime.invalidate({ kind: "runtime_disposed" });
  }
});
it("initializes Task lifecycle from its saved state", async () => {
  const { result, mutation } = setup();
  expect(result.current.value("task.status")).toBe("open");
  expect(result.current.value("task.owner_user_id")).toBe("member-1");
  // The server refuses a patch that changes nothing, so none is sent.
  expect(result.current.unchanged).toBe(true);
  await act(async () => result.current.submit());
  act(() => result.current.update("task.owner_user_id", "member-2"));
  expect(result.current.unchanged).toBe(false);
  act(() => result.current.update("task.owner_user_id", " member-1 "));
  expect(result.current.unchanged).toBe(true);
  await act(async () => result.current.submit());
  expect(mutation.submitPatchMutation).not.toHaveBeenCalled();
  // A drafted reason is not sent for a status that takes none.
  act(() => result.current.update("task.blocked_reason", "Waiting"));
  expect(result.current.unchanged).toBe(true);
  act(() => result.current.update("task.status", "blocked"));
  expect(result.current.unchanged).toBe(false);
});
it("preserves Task lifecycle coordination independently of Decision supersession", async () => {
  const { result, mutation } = setup();
  act(() => {
    result.current.update("task.status", "done");
    result.current.update("task.blocked_reason", "obsolete");
  });
  await act(async () => result.current.submit());
  expect(mutation.submitPatchMutation).toHaveBeenCalledWith(
    expect.objectContaining({
      baseline: taskRow,
      changes: [{ field_key: "task.status", value: "done" }],
    }),
  );
});
it("makes late coordination outcomes inert after lifecycle invalidation", async () => {
  const { result, rerender, drafts, mutation } = setup();
  act(() => result.current.update("task.status", "blocked"));
  const second = { ...taskRow, record_id: "task-2" };
  rerender({ row: second, disabled: false });
  expect(result.current.value("task.status")).toBe("open");
  expect(drafts.read(taskRow).values["task.status"]).toBe("blocked");
  rerender({ row: taskRow, disabled: true });
  await act(async () => result.current.submit());
  expect(result.current.value("task.status")).toBe("blocked");
  expect(mutation.submitPatchMutation).not.toHaveBeenCalled();
});
it("validates all Task status pairs and resulting lifecycle guards", () => {
  for (const from of taskStatuses)
    for (const to of taskStatuses) {
      const row = {
        ...taskRow,
        cells: {
          ...taskRow.cells,
          "task.status": { value: from },
          "task.blocked_reason": {
            value: from === "blocked" ? "Waiting" : null,
          },
          "task.completed_at": {
            value: from === "done" ? "2026-09-11T12:00:00Z" : null,
          },
        },
      };
      const changes = taskLifecycleChanges(
        {
          baseline: row,
          values: {
            "task.status": to,
            ...(to === "blocked" ? { "task.blocked_reason": "Waiting" } : {}),
          },
        },
        row,
      );
      expect(taskPatchErrors(row, changes).length, `${from} to ${to}`).toBe(
        (from === "done" && to === "canceled") ||
          (from === "canceled" && to === "done")
          ? 1
          : 0,
      );
    }
  const row = { ...taskRow, cells: { "task.status": { value: "canceled" } } };
  expect(
    taskPatchErrors(row, [{ field_key: "task.status", value: "blocked" }]).map(
      (error) => error.field,
    ),
  ).toEqual(["task.blocked_reason", "task.owner_user_id"]);
  expect(
    taskPatchErrors(row, [
      { field_key: "task.status", value: "blocked" },
      { field_key: "task.blocked_reason", value: "Waiting" },
      { field_key: "task.owner_user_id", value: "member-1" },
    ]),
  ).toEqual([]);
  expect(
    taskPatchErrors(taskRow, [
      { field_key: "task.status", value: "done" },
      { field_key: "task.completed_at", value: "bad time" },
    ])[0]?.field,
  ).toBe("task.completed_at");
});
it("preserves drafts until changed guard siblings are explicitly reviewed", async () => {
  const { result, mutation, rerender } = setup();
  act(() => result.current.update("task.status", "blocked"));
  act(() => result.current.update("task.blocked_reason", "Waiting"));
  const newer = {
    ...taskRow,
    row_version: 8,
    cells: { ...taskRow.cells, "task.owner_user_id": { value: "member-2" } },
  };
  rerender({ row: newer, disabled: false });
  await act(async () => result.current.submit());
  expect(mutation.submitPatchMutation).not.toHaveBeenCalled();
  expect(result.current.staleFields).toEqual(["task.owner_user_id"]);
  act(() => result.current.review("task.owner_user_id", false));
  await act(async () => result.current.submit());
  expect(mutation.submitPatchMutation).toHaveBeenCalledWith(
    expect.objectContaining({
      baseline: newer,
      changes: [
        { field_key: "task.status", value: "blocked" },
        { field_key: "task.blocked_reason", value: "Waiting" },
      ],
    }),
  );
});
it("admits one selected Task editor with role gates and no confirmation", async () => {
  const mutation = mutationPorts();
  const props = {
    contract: requireViewContract(taskViewId),
    disabled: false,
    currentIncidentRole: "editor" as const,
    disabledTokens: new Set<never>(),
    mutation,
    drafts: new TaskLifecycleDraftStore(),
    row: taskRow,
  };
  const { rerender } = render(<CoordinationWorkflowBindings {...props} />);
  expect(
    screen.queryByRole("combobox", { name: "Task lifecycle row" }),
  ).toBeNull();
  expect(
    screen.getAllByRole("button", { name: "Apply task status" }),
  ).toHaveLength(1);
  const applyDisabled = () =>
    screen
      .getByRole("button", { name: "Apply task status" })
      .matches(":disabled");
  const unchangedText = "Nothing to apply: the draft matches the saved Task.";
  expect(applyDisabled()).toBe(true);
  expect(
    screen
      .getByRole("button", { name: "Apply task status" })
      .getAttribute("aria-describedby"),
  ).toBe(screen.getByText(unchangedText).id);
  fireEvent.change(screen.getByLabelText("Task lifecycle status"), {
    target: { value: "done" },
  });
  expect(applyDisabled()).toBe(false);
  expect(screen.queryByText(unchangedText)).toBeNull();
  await act(async () =>
    fireEvent.click(screen.getByRole("button", { name: "Apply task status" })),
  );
  expect(mutation.submitPatchMutation).toHaveBeenCalledTimes(1);
  expect(screen.queryByRole("dialog")).toBeNull();
  // Each gate is the only change from an enabled editor with the same draft.
  const requireEnabledControl = () => {
    rerender(<CoordinationWorkflowBindings {...props} />);
    fireEvent.change(screen.getByLabelText("Task lifecycle status"), {
      target: { value: "in_progress" },
    });
    expect(applyDisabled()).toBe(false);
  };
  requireEnabledControl();
  rerender(
    <CoordinationWorkflowBindings {...props} currentIncidentRole="viewer" />,
  );
  expect(applyDisabled()).toBe(true);
  requireEnabledControl();
  rerender(
    <CoordinationWorkflowBindings
      {...props}
      disabledTokens={new Set(["incident_closed"])}
    />,
  );
  expect(applyDisabled()).toBe(true);
});

it("binds Task server feedback to the captured draft and originating workflow", async () => {
  const { result, mutation } = setup();
  act(() => result.current.update("task.status", "in_progress"));
  mutation.submitPatchMutation.mockImplementationOnce(
    async (...args: unknown[]) => {
      const request = args[0] as {
        onFailure: (failure: {
          kind: "validation";
          message: string;
          fields: { field: string; message: string }[];
        }) => void;
      };
      request.onFailure({
        kind: "validation",
        message: "Rejected",
        fields: [{ field: "task.status", message: "Status rejected" }],
      });
      return null as never;
    },
  );
  await act(async () => result.current.submit());
  expect(result.current.errors).toContainEqual({
    field: "task.status",
    message: "Status rejected",
  });
  expect(result.current.actionFailure).toBeNull();
  act(() => result.current.update("task.status", "in_progress"));
  expect(result.current.errors).toEqual([]);
  mutation.submitPatchMutation.mockImplementationOnce(
    async (...args: unknown[]) => {
      const request = args[0] as {
        onFailure: (failure: { kind: "validation"; message: string }) => void;
      };
      request.onFailure({ kind: "validation", message: "Operation rejected" });
      return null as never;
    },
  );
  await act(async () => result.current.submit());
  expect(result.current.actionFailure?.message).toBe("Operation rejected");
});
