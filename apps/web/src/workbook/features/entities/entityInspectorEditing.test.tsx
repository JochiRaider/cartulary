import {
  assessmentCreateControlTestId,
  genericEditRecordSelectTestId,
  genericEditSubmitTestId,
  genericEditValueTestId,
} from "@cartulary/ui-contracts";
import { requireViewContract } from "@cartulary/view-contracts";
import {
  act,
  cleanup,
  fireEvent,
  render,
  screen,
  waitFor,
} from "@testing-library/react";
import { useMemo, useState } from "react";
import { afterEach, expect, it, vi } from "vitest";
import { taskAuthority } from "../../../testing/taskWorkbookTestSupport";
import { acceptedQueryMetadata } from "../../../testing/workbookFixtureData";
import { workbookEntityCandidatePolicy } from "../../adapters/createWorkbookEntityCandidateReader";
import type { RecordPatchTransport } from "../../adapters/workbookRecordPatchTransport";
import { WorkbookHistoryContext } from "../../history/WorkbookHistoryContext";
import { entityRowFromApi } from "../../models/entityWorkbookModel";
import type { WorkbookEntityCandidatePort } from "../../ports/WorkbookEntityCandidatePort";
import type { WorkbookRecordLocatorPort } from "../../query/WorkbookRecordLocatorPort";
import { createWorkbookMutationRuntime } from "../../runtime/createWorkbookMutationRuntime";
import { useEntityWorkbookInspectorComposition } from "./useEntityWorkbookInspectorComposition";

const schema = "cartulary.view.hosts.v1";
const contract = requireViewContract(schema);
const firstId = "00000000-0000-4000-8000-000000000601";
const secondId = "00000000-0000-4000-8000-000000000602";
function row(id: string, version = 1) {
  return entityRowFromApi(
    {
      record_id: id,
      row_version: version,
      cells: {
        ...Object.fromEntries(
          contract.fields.map((field) => [field.fieldKey, { value: null }]),
        ),
        "host.display_name": { value: id === firstId ? "Host A" : "Host B" },
        "host.location": { value: "Saved location" },
        "host.host_state": { value: "canonical" },
        ...Object.fromEntries(
          ["subject", "responsible", "observer"].map((kind) => [
            `host.${kind}_party_ids`,
            {
              value: {
                kind: "collection_value_v1",
                ordered: false,
                items: [
                  {
                    item_ref: "party_ref:00000000-0000-4000-8000-000000000701",
                    item_kind: "party_ref",
                    party_id: "00000000-0000-4000-8000-000000000701",
                    display_text: "Assigned party",
                  },
                ],
              },
            },
          ]),
        ),
      },
    },
    "host",
  );
}
// Ports are stable for a surface's lifetime, as the surface memoizes them.
const mergeCandidateReader: WorkbookEntityCandidatePort = {
  policy: workbookEntityCandidatePolicy,
  page: async () => ({ kind: "aborted" }),
};
const mergeTargetLocator: WorkbookRecordLocatorPort = {
  locate: async () => ({ kind: "aborted" }),
};
function fixture() {
  let sequence = 0;
  const runtime = createWorkbookMutationRuntime(
    {
      incidentId: taskAuthority.incidentId,
      clientInstanceId: "inspector-test",
    },
    { create: () => `inspector-${++sequence}` },
    { execute: vi.fn() },
  );
  runtime.setAuthority(taskAuthority);
  const patch = vi.fn<RecordPatchTransport["send"]>(async (input) => ({
    kind: "acknowledged",
    receipt: {
      changeSetId: "change",
      viewSchemaId: schema,
      row: { ...row(input.recordId, 2).rawRow, view_schema_id: schema },
    },
  }));
  runtime.explicitPatches.configure(
    { send: patch },
    async (_view, id) =>
      runtime.explicitPatches.latestRow(id) ?? row(id, 1).rawRow,
  );
  const query = {
    query: vi.fn(async () => ({
      kind: "accepted" as const,
      value: {
        incidentId: taskAuthority.incidentId,
        rows: [],
        viewSchemaId: "cartulary.view.timeline.v2",
        ...acceptedQueryMetadata("cartulary.view.timeline.v2"),
      },
    })),
  };
  const select = vi.fn();
  const refresh = vi.fn(async () => {});
  runtime.registerSurface(schema, refresh);
  function Surface({
    version = 1,
    selected = firstId,
  }: {
    version?: number;
    selected?: string;
  }) {
    const [error, setError] =
      useState<
        Parameters<
          typeof useEntityWorkbookInspectorComposition
        >[0]["mutationError"]
      >(null);
    const [feedback, setFeedback] =
      useState<
        Parameters<
          typeof useEntityWorkbookInspectorComposition
        >[0]["entityActionFeedback"]
      >(null);
    const rows = useMemo(
      () => [row(firstId, version), row(secondId)],
      [version],
    );
    const inspector = useEntityWorkbookInspectorComposition({
      sheetRef: { kind: "view_schema", id: schema },
      assessmentCandidateReader: {
        subjects: async () => ({ kind: "aborted" }),
        support: async () => ({ kind: "aborted" }),
      },
      canMerge: false,
      concealed: false,
      contract,
      currentIncidentRole: "editor",
      entityActionFeedback: feedback,
      entityIndex: {},
      entityType: "host",
      incidentClosed: false,
      inspectorResetKey: "hosts",
      interactionMode: { kind: "editable" },
      mergeCandidateReader,
      mergeTargetLocator,
      mutationError: error,
      mutationRuntime: runtime,
      onClearSurfaceSelection: vi.fn(),
      onRefreshEntities: refresh,
      onRestoreFocus: vi.fn(),
      rows,
      selectedEntity: rows.find((item) => item.recordId === selected) ?? null,
      setEntityActionFeedback: setFeedback,
      setMutationError: setError,
      setSelectedRecordId: select,
      viewQuery: query,
    });
    return (
      <WorkbookHistoryContext value={runtime}>
        <button type="button" onClick={inspector.open}>
          Inspect selected
        </button>
        {inspector.node}
      </WorkbookHistoryContext>
    );
  }
  return { Surface, patch, runtime, select, refresh };
}
afterEach(cleanup);
function attachField(field: string) {
  const action = document.querySelector<HTMLButtonElement>(
    `[data-inspector-edit-field="${field}"]`,
  );
  if (!action) throw new Error(`Missing Edit action for ${field}`);
  fireEvent.click(action);
}
it("opens with saved values and submits only explicitly while Escape retains unfinished text", async () => {
  const f = fixture();
  render(<f.Surface />);
  fireEvent.click(screen.getByRole("button", { name: "Inspect selected" }));
  expect(screen.queryByTestId(genericEditValueTestId(schema))).toBeNull();
  attachField("host.location");
  const input = screen.getByTestId(genericEditValueTestId(schema));
  fireEvent.change(input, { target: { value: "Unfinished" } });
  fireEvent.blur(input);
  fireEvent.keyDown(input, { key: "Tab" });
  expect(f.patch).not.toHaveBeenCalled();
  fireEvent.keyDown(input, { key: "Escape" });
  expect(screen.queryByTestId(genericEditValueTestId(schema))).toBeNull();
  expect(
    screen.getByRole("button", { name: "Resume draft for Location" }),
  ).not.toBeNull();
  fireEvent.click(
    screen.getByRole("button", { name: "Resume draft for Location" }),
  );
  const resumed = screen.getByTestId(genericEditValueTestId(schema));
  expect((resumed as HTMLInputElement).value).toBe("Unfinished");
  const update = screen.getByTestId(genericEditSubmitTestId(schema));
  const close = screen.getByRole("button", {
    name: "Close editor for Location",
  });
  expect(update.parentElement).toBe(close.parentElement);
  fireEvent.click(close);
  expect(f.patch).not.toHaveBeenCalled();
  expect(
    screen.getByRole("button", { name: "Discard draft for Location" }),
  ).not.toBeNull();
  fireEvent.click(
    screen.getByRole("button", { name: "Resume draft for Location" }),
  );
  fireEvent.keyDown(screen.getByTestId(genericEditValueTestId(schema)), {
    key: "Enter",
    ctrlKey: true,
  });
  await waitFor(() => expect(f.patch).toHaveBeenCalledOnce());
});
function chooseField() {
  fireEvent.click(screen.getByRole("button", { name: "Inspect selected" }));
  const legacy = screen.queryByTestId(genericEditRecordSelectTestId(schema));
  if (legacy) fireEvent.change(legacy, { target: { value: firstId } });
  attachField("host.location");
}
it("binds ordinary Entity editing exclusively to the inspected record", async () => {
  const f = fixture();
  render(<f.Surface />);
  chooseField();
  const legacy = screen.queryByTestId(genericEditRecordSelectTestId(schema));
  if (legacy) fireEvent.change(legacy, { target: { value: secondId } });
  fireEvent.change(screen.getByTestId(genericEditValueTestId(schema)), {
    target: { value: "Authored" },
  });
  fireEvent.click(screen.getByTestId(genericEditSubmitTestId(schema)));
  await waitFor(() =>
    expect(f.patch).toHaveBeenCalledWith(
      expect.objectContaining({ recordId: firstId }),
      expect.any(AbortSignal),
    ),
  );
});
it("preserves unfinished Entity text through same-record query replacement", async () => {
  const f = fixture();
  const view = render(<f.Surface />);
  chooseField();
  fireEvent.change(screen.getByTestId(genericEditValueTestId(schema)), {
    target: { value: "Unfinished location" },
  });
  view.rerender(<f.Surface version={2} />);
  expect(
    (screen.getByTestId(genericEditValueTestId(schema)) as HTMLInputElement)
      .value,
  ).toBe("Unfinished location");
});
it("retains Entity field authoring for explicit return to its original field", async () => {
  const f = fixture();
  render(<f.Surface />);
  chooseField();
  fireEvent.change(screen.getByTestId(genericEditValueTestId(schema)), {
    target: { value: "Unfinished location" },
  });
  attachField("host.display_name");
  attachField("host.location");
  expect(
    (screen.getByTestId(genericEditValueTestId(schema)) as HTMLInputElement)
      .value,
  ).toBe("Unfinished location");
});
it("does not restore old Entity selection after a detached completion", async () => {
  const f = fixture();
  let complete: () => void = () => {};
  f.refresh.mockImplementationOnce(
    () =>
      new Promise<void>((resolve) => {
        complete = resolve;
      }),
  );
  const view = render(<f.Surface />);
  chooseField();
  fireEvent.change(screen.getByTestId(genericEditValueTestId(schema)), {
    target: { value: "Authored" },
  });
  fireEvent.click(screen.getByTestId(genericEditSubmitTestId(schema)));
  await waitFor(() => expect(f.refresh).toHaveBeenCalled());
  view.rerender(<f.Surface selected={secondId} />);
  await act(async () => complete());
  await waitFor(() => expect(f.select).not.toHaveBeenCalled());
});
it("invalidates Entity field errors when the canonical subject changes", async () => {
  const f = fixture();
  f.patch.mockResolvedValueOnce({
    kind: "rejected",
    failure: { kind: "stale_target", message: "Original Host needs review" },
  });
  const view = render(<f.Surface />);
  chooseField();
  fireEvent.change(screen.getByTestId(genericEditValueTestId(schema)), {
    target: { value: "Authored" },
  });
  fireEvent.click(screen.getByTestId(genericEditSubmitTestId(schema)));
  await screen.findByText("Original Host needs review");
  view.rerender(<f.Surface selected={secondId} />);
  expect(screen.queryByText("Original Host needs review")).toBeNull();
});

it("retains independent assignment add and remove drafts and dispatches the selected entity field", async () => {
  const { Surface, patch, runtime } = fixture();
  render(<Surface />);
  fireEvent.click(screen.getByText("Inspect selected"));
  attachField("host.subject_party_ids");
  const party = "00000000-0000-4000-8000-000000000702";
  fireEvent.change(screen.getByTestId(genericEditValueTestId(schema)), {
    target: { value: party },
  });
  fireEvent.click(screen.getByRole("button", { name: "Remove parties" }));
  expect(patch).not.toHaveBeenCalled();
  const remove = screen.getByTestId(
    genericEditValueTestId(schema),
  ) as HTMLSelectElement;
  const option = Array.from(remove.options).find(
    (item) => item.value === "party_ref:00000000-0000-4000-8000-000000000701",
  );
  expect(option).toBeDefined();
  if (!option) throw new Error("missing assignment option");
  option.selected = true;
  fireEvent.change(remove);
  fireEvent.click(screen.getByRole("button", { name: "Add parties" }));
  expect(
    (screen.getByTestId(genericEditValueTestId(schema)) as HTMLInputElement)
      .value,
  ).toBe(party);
  expect(
    (screen.getByTestId(genericEditSubmitTestId(schema)) as HTMLButtonElement)
      .disabled,
  ).toBe(true);
  expect(
    (
      screen.getByRole("button", {
        name: "Remove parties",
      }) as HTMLButtonElement
    ).disabled,
  ).toBe(false);
  fireEvent.click(screen.getByRole("button", { name: "Remove parties" }));
  expect(
    (screen.getByTestId(genericEditSubmitTestId(schema)) as HTMLButtonElement)
      .disabled,
  ).toBe(true);
  fireEvent.click(screen.getByRole("button", { name: "Resume draft" }));
  fireEvent.click(screen.getByTestId(genericEditSubmitTestId(schema)));
  await waitFor(() => expect(patch).toHaveBeenCalledTimes(1));
  const captured = patch.mock.calls[0]?.[0];
  expect(captured?.recordId).toBe(firstId);
  expect(JSON.parse(captured?.body ?? "null")).toMatchObject({
    view_schema_id: schema,
    base_row_version: 1,
    changes: [
      {
        field_key: "host.subject_party_ids",
        action_payload: {
          kind: "collection_actions_v1",
          actions: [
            {
              op: "remove_party_ref",
              item_ref: "party_ref:00000000-0000-4000-8000-000000000701",
            },
          ],
        },
      },
    ],
  });
  expect(
    runtime.inspectorDrafts
      .readRecord(schema, firstId)
      .find((draft) => draft.identity.action === "add_party_ref")?.value,
  ).toBe(party);
});
it("starts an assessment draft seeded only with the selected host and keeps the host selected", () => {
  const f = fixture();
  const view = render(<f.Surface />);
  fireEvent.click(screen.getByRole("button", { name: "Inspect selected" }));
  const command = () => {
    const button = document.querySelector<HTMLButtonElement>(
      '[data-inspector-feature="create_related.assessment"] button',
    );
    if (!button) throw new Error("Missing New assessment command");
    return button;
  };
  // The command is declared for Hosts and seeds from its binding.
  const feature = contract.inspectorConfig.featureGroups.find(
    (group) => group.featureGroupKey === "create_related.assessment",
  );
  expect(
    feature?.seedBindings.map((seed) => seed.targetFieldKey).sort(),
  ).toEqual(["assessment.subject_ref", "assessment.subject_type"]);
  expect(f.runtime.assessmentAuthoring.getSnapshot().draft).toBeNull();
  fireEvent.click(command());
  const draft = f.runtime.assessmentAuthoring.getSnapshot().draft;
  expect(draft?.origin).toBeNull();
  expect(draft?.values).toMatchObject({
    subjectRecordId: firstId,
    subjectType: "host",
    subjectDisplayText: "Host A",
    rationale: "",
    assessedAt: "",
    supportRecordIds: [],
  });
  // Nothing about the host row is copied beyond its identity and type.
  expect(JSON.stringify(draft?.values)).not.toContain("Saved location");
  expect(
    screen.getByTestId(assessmentCreateControlTestId("submit")),
  ).toBeTruthy();
  expect(f.select).not.toHaveBeenCalled();

  // Another host cannot replace the retained draft: it is offered for review.
  view.rerender(<f.Surface selected={secondId} />);
  fireEvent.click(command());
  expect(
    f.runtime.assessmentAuthoring.getSnapshot().draft?.values.subjectRecordId,
  ).toBe(firstId);
  expect(
    screen.getByRole("button", { name: "Resume assessment draft" }),
  ).toBeTruthy();
  fireEvent.click(
    screen.getByRole("button", { name: "Discard assessment draft" }),
  );
  expect(f.runtime.assessmentAuthoring.getSnapshot().draft).toBeNull();
  fireEvent.click(command());
  expect(
    f.runtime.assessmentAuthoring.getSnapshot().draft?.values,
  ).toMatchObject({ subjectRecordId: secondId, subjectType: "host" });
  expect(f.select).not.toHaveBeenCalled();
});
