import { requireViewContract } from "@cartulary/view-contracts";
import {
  act,
  cleanup,
  fireEvent,
  screen,
  waitFor,
} from "@testing-library/react";
import { afterEach, describe, expect, it, vi } from "vitest";
import {
  deferred,
  errorResponse,
  jsonResponse,
} from "../../testing/fetchMockTestSupport";
import { taskAuthority, taskRow } from "../../testing/taskWorkbookTestSupport";
import { ownerAuthorityPortFake } from "../../testing/workbookAuthorizationTestSupport";
import {
  acceptedQueryMetadata,
  fullWorkbookViewRow,
  workbookQueryMeta,
} from "../../testing/workbookFixtureData";
import {
  renderWithWorkbookQueryBrowsing as render,
  renderHookWithWorkbookQueryBrowsing as renderHook,
} from "../../testing/workbookQueryTestSupport";
import { createWorkbookViewQueryAdapter } from "../adapters/createWorkbookViewQueryAdapter";
import { WorkbookSurfaceRefreshError } from "../collaboration/workbookSurfacePort";
import { taskViewId } from "../features/coordination/taskLifecycleModel";
import { emptyWorkbookQueryState } from "../models/workbookQuery";
import {
  findingsViewSchemaId,
  notesViewSchemaId,
} from "../models/workbookSurfaceRegistry";
import type { WorkbookAuthorityReporter } from "../mutations/workbookMutationAuthority";
import { WorkbookExplicitPatchOwner } from "../runtime/WorkbookExplicitPatchOwner";
import { useGenericSurfaceQuery } from "./useGenericSurfaceQuery";
import type { WorkbookQueryRow } from "./WorkbookQueryRow";

const findingsContract = requireViewContract(findingsViewSchemaId);
const notesContract = requireViewContract(notesViewSchemaId);

it("retains an accepted empty generic result and its query after a failed replacement", async () => {
  const fetch = vi
    .fn()
    .mockResolvedValueOnce(queryResponse(notesViewSchemaId, []))
    .mockResolvedValueOnce(errorResponse("internal_error", 500));
  vi.stubGlobal("fetch", fetch);
  const hook = renderHook(
    ({ queryState }) =>
      useGenericSurfaceQuery({
        active: true,
        contract: notesContract,
        authority: undefined,
        queryState,
        viewQuery,
        viewSchemaId: notesViewSchemaId,
      }),
    { initialProps: { queryState: emptyWorkbookQueryState() } },
  );
  await act(() => hook.result.current.refresh());
  expect(hook.result.current.browsing.accepted?.rows).toEqual([]);
  hook.rerender({
    queryState: {
      ...emptyWorkbookQueryState(),
      groupBy: notesContract.groupingFields[0] ?? null,
      sort: [{ fieldKey: "note.title", direction: "desc" }],
    },
  });
  await act(() => hook.result.current.refresh());
  expect(hook.result.current.loadState.kind).toBe("stale_error");
  expect(hook.result.current.acceptedQueryState).toEqual(
    emptyWorkbookQueryState(),
  );
  expect(
    hook.result.current.browser?.hasUnapplied({
      ...emptyWorkbookQueryState(),
      sort: [{ fieldKey: "note.title", direction: "desc" }],
    }),
  ).toBe(true);
  hook.unmount();
  vi.unstubAllGlobals();
});
const incidentId = "00000000-0000-4000-8000-000000000001";
const noteCurrentId = "00000000-0000-4000-8000-000000000101";
const noteObsoleteId = "00000000-0000-4000-8000-000000000102";
const findingCurrentId = "00000000-0000-4000-8000-000000000103";
const viewQuery = createWorkbookViewQueryAdapter({
  apiBase: undefined,
  incidentId,
});

function noteRow(recordId: string, rowVersion: number, body: string) {
  return fullWorkbookViewRow(notesContract, recordId, rowVersion, {
    "note.body": body,
    "note.title": `${recordId} title`,
  });
}

function findingRow(recordId: string, rowVersion: number) {
  return fullWorkbookViewRow(findingsContract, recordId, rowVersion, {
    "finding.title": `${recordId} title`,
  });
}

function withoutLocalViewSchema(row: unknown): unknown {
  const { view_schema_id: _viewSchemaId, ...wireRow } = row as Record<
    string,
    unknown
  >;
  return wireRow;
}

function queryResponse(viewSchemaId: string, rows: readonly unknown[]) {
  return jsonResponse({
    data: {
      incident_id: incidentId,
      view_schema_id: viewSchemaId,
      rows: rows.map(withoutLocalViewSchema),
    },
    meta: workbookQueryMeta(viewSchemaId),
  });
}

function GenericQueryHarness({
  active = true,
  authority,
  viewSchemaId = notesViewSchemaId,
}: {
  readonly active?: boolean;
  readonly authority?: WorkbookAuthorityReporter | undefined;
  readonly viewSchemaId?: string;
}) {
  const query = useGenericSurfaceQuery({
    active,
    contract: requireViewContract(viewSchemaId),
    authority,
    queryState: emptyWorkbookQueryState(),
    viewQuery,
    viewSchemaId,
  });
  return (
    <>
      <button onClick={() => void query.refresh()} type="button">
        refresh
      </button>
      <button
        onClick={() =>
          query.applyRecordChanged({
            record_id: noteCurrentId,
            row_version: 2,
            change_set_id: "change-1",
            client_txn_id: "txn-1",
            actor_user_id: "user-2",
            changed_field_keys: ["note.body"],
            affected_views: [
              {
                view_schema_id: notesViewSchemaId,
                change_kind: "patch",
                patch_cells: {
                  record_id: noteCurrentId,
                  row_version: 2,
                  cells: {
                    "note.body": { value: "Patched note" },
                  },
                },
              },
            ],
          })
        }
        type="button"
      >
        patch
      </button>
      <output aria-label="generic-load-state">{query.loadState.kind}</output>
      <output aria-label="generic-rows">
        {query.rows
          .map(
            (row) =>
              `${row.record_id}:${String(row.cells["note.body"]?.value ?? "")}`,
          )
          .join(",")}
      </output>
      <output aria-label="generic-row-schema">
        {query.rows
          .map(
            (row) =>
              (
                row as WorkbookQueryRow & {
                  readonly view_schema_id?: string;
                }
              ).view_schema_id ?? "",
          )
          .join(",")}
      </output>
    </>
  );
}

describe("useGenericSurfaceQuery", () => {
  it("requires an accepted current query before authorization recovery can resume", async () => {
    const authority = ownerAuthorityPortFake({ read: async () => null });
    const query = vi.fn().mockResolvedValue({
      kind: "rejected",
      failure: { kind: "invalid_contract", message: "Malformed query" },
    });
    const view = renderHook(() =>
      useGenericSurfaceQuery({
        active: true,
        contract: notesContract,
        viewSchemaId: notesViewSchemaId,
        queryState: emptyWorkbookQueryState(),
        authority,
        viewQuery: { query },
      }),
    );
    await act(async () => {
      await expect(
        view.result.current.refresh({ requireAcceptance: true }),
      ).rejects.toMatchObject({
        recovery: { kind: "unavailable", failure: "contract" },
      });
    });
    expect(authority.reports).toEqual([]);
    query.mockResolvedValue({ kind: "aborted" });
    await act(async () => {
      await expect(
        view.result.current.refresh({ requireAcceptance: true }),
      ).rejects.toMatchObject({ recovery: { kind: "cancelled" } });
    });
    // A recovery read replaced before it settles is accepted by the read that
    // replaced it, and fails with that read's failure.
    const replacedUntilAborted = ({ signal }: { signal: AbortSignal }) =>
      new Promise((resolve) => {
        signal.addEventListener("abort", () => resolve({ kind: "aborted" }), {
          once: true,
        });
      });
    const current = noteRow(noteCurrentId, 1, "Current note");
    query.mockImplementationOnce(replacedUntilAborted).mockResolvedValueOnce({
      kind: "accepted",
      value: {
        ...acceptedQueryMetadata(notesViewSchemaId),
        rows: [current],
        incidentId,
        viewSchemaId: notesViewSchemaId,
      },
    });
    await act(async () => {
      const recovery = view.result.current.refresh({ requireAcceptance: true });
      await view.result.current.refresh();
      await expect(recovery).resolves.toBeUndefined();
    });
    expect(view.result.current.rows.map((row) => row.record_id)).toEqual([
      current.record_id,
    ]);
    query.mockImplementationOnce(replacedUntilAborted).mockResolvedValueOnce({
      kind: "rejected",
      failure: { kind: "invalid_contract", message: "Malformed query" },
    });
    await act(async () => {
      const recovery = view.result.current.refresh({ requireAcceptance: true });
      await view.result.current.refresh();
      await expect(recovery).rejects.toMatchObject({
        recovery: { kind: "unavailable", failure: "contract" },
      });
    });
    view.unmount();
  });

  afterEach(() => {
    cleanup();
    vi.restoreAllMocks();
    vi.unstubAllGlobals();
  });

  it("normalizes Notes rows and applies a newer sparse live patch", async () => {
    const { view_schema_id: _ignored, ...rawNote } = noteRow(
      noteCurrentId,
      1,
      "Current note",
    );
    vi.stubGlobal(
      "fetch",
      vi.fn(() => Promise.resolve(queryResponse(notesViewSchemaId, [rawNote]))),
    );
    render(<GenericQueryHarness />);

    fireEvent.click(screen.getByRole("button", { name: "refresh" }));
    await waitFor(() =>
      expect(screen.getByLabelText("generic-load-state").textContent).toBe(
        "ready",
      ),
    );
    expect(screen.getByLabelText("generic-row-schema").textContent).toBe(
      notesViewSchemaId,
    );
    fireEvent.click(screen.getByRole("button", { name: "patch" }));
    await waitFor(() =>
      expect(screen.getByLabelText("generic-rows").textContent).toBe(
        `${noteCurrentId}:Patched note`,
      ),
    );
  });

  it("rejects obsolete schema work and retains current rows after a mismatched envelope", async () => {
    const staleNotes = deferred<Response>();
    let staleSignal: AbortSignal | null | undefined;
    let callCount = 0;
    vi.stubGlobal(
      "fetch",
      vi.fn((input: RequestInfo | URL, init?: RequestInit) => {
        callCount += 1;
        if (callCount === 1) {
          staleSignal = init?.signal;
          return staleNotes.promise;
        }
        if (callCount === 3) {
          return Promise.resolve(queryResponse(notesViewSchemaId, []));
        }
        const viewSchemaId = String(input).includes(findingsViewSchemaId)
          ? findingsViewSchemaId
          : notesViewSchemaId;
        return Promise.resolve(
          queryResponse(viewSchemaId, [findingRow(findingCurrentId, 2)]),
        );
      }),
    );
    const rendered = render(<GenericQueryHarness />);

    fireEvent.click(screen.getByRole("button", { name: "refresh" }));
    await waitFor(() => expect(callCount).toBe(1));
    rendered.rerender(
      <GenericQueryHarness viewSchemaId={findingsViewSchemaId} />,
    );
    fireEvent.click(screen.getByRole("button", { name: "refresh" }));
    await waitFor(() =>
      expect(screen.getByLabelText("generic-rows").textContent).toContain(
        findingCurrentId,
      ),
    );
    expect(staleSignal?.aborted).toBe(true);
    staleNotes.resolve(
      queryResponse(notesViewSchemaId, [
        noteRow(noteObsoleteId, 1, "Obsolete note"),
      ]),
    );
    await Promise.resolve();
    await Promise.resolve();
    expect(screen.getByLabelText("generic-rows").textContent).toContain(
      findingCurrentId,
    );

    fireEvent.click(screen.getByRole("button", { name: "refresh" }));
    await waitFor(() =>
      expect(screen.getByLabelText("generic-load-state").textContent).toBe(
        "stale_error",
      ),
    );
    expect(screen.getByLabelText("generic-rows").textContent).toContain(
      findingCurrentId,
    );
  });

  it("clears access-protected rows, stays idle while inactive, and aborts on teardown", async () => {
    const authority = ownerAuthorityPortFake({ read: async () => null });
    const pending = deferred<Response>();
    const denial = deferred<void>();
    let responseKind: "ready" | "denied" | "pending" = "ready";
    let pendingSignal: AbortSignal | null | undefined;
    const fetchMock = vi.fn((_input: RequestInfo | URL, init?: RequestInit) => {
      if (responseKind === "denied") {
        return denial.promise.then(() =>
          errorResponse("incident_not_found", 404),
        );
      }
      if (responseKind === "pending") {
        pendingSignal = init?.signal;
        return pending.promise;
      }
      return Promise.resolve(
        queryResponse(notesViewSchemaId, [
          noteRow(noteCurrentId, 1, "Current note"),
        ]),
      );
    });
    vi.stubGlobal("fetch", fetchMock);
    const rendered = render(<GenericQueryHarness authority={authority} />);

    fireEvent.click(screen.getByRole("button", { name: "refresh" }));
    await waitFor(() =>
      expect(screen.getByLabelText("generic-load-state").textContent).toBe(
        "ready",
      ),
    );
    responseKind = "denied";
    const readyCalls = fetchMock.mock.calls.length;
    fireEvent.click(screen.getByRole("button", { name: "refresh" }));
    await waitFor(() =>
      expect(fetchMock).toHaveBeenCalledTimes(readyCalls + 1),
    );
    // An observation that settles while the read is in flight does not move
    // the denial's origin: it reports under the revision the read began in.
    authority.advance();
    denial.resolve();
    await waitFor(() =>
      expect(screen.getByLabelText("generic-load-state").textContent).toBe(
        "permission_denied",
      ),
    );
    expect(authority.reports).toEqual([0]);
    expect(screen.getByLabelText("generic-rows").textContent).toBe("");
    const settledCalls = fetchMock.mock.calls.length;

    rendered.rerender(
      <GenericQueryHarness active={false} authority={authority} />,
    );
    fireEvent.click(screen.getByRole("button", { name: "refresh" }));
    expect(fetchMock).toHaveBeenCalledTimes(settledCalls);

    responseKind = "pending";
    rendered.rerender(<GenericQueryHarness authority={authority} />);
    fireEvent.click(screen.getByRole("button", { name: "refresh" }));
    await waitFor(() =>
      expect(fetchMock).toHaveBeenCalledTimes(settledCalls + 1),
    );
    rendered.unmount();
    expect(pendingSignal?.aborted).toBe(true);
  });
});

it("fences Task committed rows across receipts queries and filtered departures", async () => {
  const owner = new WorkbookExplicitPatchOwner(
    taskAuthority.incidentId,
    { create: () => "query-test-id" },
    ownerAuthorityPortFake({ read: async () => null }),
    {
      coordinate: async () => ({
        kind: "settled" as const,
        minimumRowVersion: 0,
      }),
      registerConflict: () => {},
      accepted: () => {},
    },
  );
  owner.setAuthority(taskAuthority);
  const initial = taskRow();
  const sibling = {
    ...taskRow(),
    record_id: "00000000-0000-4000-8000-000000000411",
  };
  let responseRows: readonly WorkbookQueryRow[] = [initial, sibling];
  const query = vi.fn(async () => ({
    kind: "accepted" as const,
    value: {
      ...acceptedQueryMetadata(taskViewId),
      rows: responseRows,
      incidentId,
      viewSchemaId: taskViewId,
    },
  }));
  const { result } = renderHook(() =>
    useGenericSurfaceQuery({
      explicitPatchOwner: owner,
      active: true,
      contract: requireViewContract(taskViewId),
      authority: undefined,
      queryState: emptyWorkbookQueryState(),
      viewQuery: { query },
      viewSchemaId: taskViewId,
    }),
  );
  await act(async () => result.current.refresh());
  const untouched = result.current.rows[1];
  act(() => {
    owner.acceptRow(taskRow(9, "done"));
  });
  expect(result.current.rows[0]?.row_version).toBe(9);
  expect(result.current.rows[1]).toBe(untouched);
  await act(async () => {
    const refused = result.current.refresh({ requireAcceptance: true });
    await expect(refused).rejects.toBeInstanceOf(WorkbookSurfaceRefreshError);
    await expect(refused).rejects.toHaveProperty("recovery", {
      kind: "unavailable",
      failure: "transient",
    });
  });
  expect(result.current.rows[0]?.row_version).toBe(9);
  responseRows = [sibling];
  await act(async () => result.current.refresh({ requireAcceptance: true }));
  expect(result.current.rows).toEqual([sibling]);
  expect(owner.latestRow(initial.record_id)?.cells["task.status"]?.value).toBe(
    "done",
  );
  act(() => {
    owner.acceptRow(taskRow(8, "blocked"));
  });
  expect(result.current.rows).toEqual([sibling]);
  expect(owner.latestVersion(initial.record_id)).toBe(9);
  act(() => owner.suspend());
  expect(result.current.rows).toEqual([]);
});
