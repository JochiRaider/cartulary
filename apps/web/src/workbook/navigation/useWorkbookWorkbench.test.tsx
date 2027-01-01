import type { GridHandle } from "@cartulary/grid-adapter";
import { requireViewContract } from "@cartulary/view-contracts";
import { act, cleanup, renderHook, waitFor } from "@testing-library/react";
import { afterEach, describe, expect, it, vi } from "vitest";
import { observeAsyncOperation } from "../../services/asyncObservation";
import { deferred } from "../../testing/fetchMockTestSupport";
import { fullWorkbookViewRow } from "../../testing/workbookFixtureData";
import { savedViewTestResource } from "../../testing/workbookSavedViewTestSupport";
import {
  buildSavedViewLayoutJson,
  emptyWorkbookQueryState,
  type WorkbookQueryState,
  workbookLayoutStateFromSavedViewLayoutJson,
} from "../models/workbookQuery";
import {
  notesViewSchemaId,
  timelineViewSchemaId,
} from "../models/workbookSurfaceRegistry";
import type { WorkbookSavedViewPort } from "../ports/WorkbookSavedViewPort";
import {
  useWorkbookBrowsingRegistry,
  WorkbookQueryBrowsingProvider,
} from "../query/WorkbookQueryBrowsingContext";
import type { WorkbookRecordLocatorPort } from "../query/WorkbookRecordLocatorPort";
import type {
  WorkbookViewQueryAccepted,
  WorkbookViewQueryPort,
} from "../query/WorkbookViewQueryPort";
import {
  type SavedViewObservationResult,
  SavedViewResourceObserver,
} from "../savedviews/SavedViewResourceObserver";
import { useWorkbookWorkbench } from "./useWorkbookWorkbench";
import type { WorkbookNavigationHost } from "./WorkbookNavigationHost";
import { WorkbookNavigationPresentation } from "./WorkbookNavigationPresentation";
import {
  type WorkbookReturnOrigin,
  WorkbookSessionNavigation,
} from "./WorkbookSessionNavigation";

afterEach(cleanup);
const contract = requireViewContract(notesViewSchemaId);
const recordId = "00000000-0000-4000-8000-000000000001";
function page(
  queryState = emptyWorkbookQueryState(),
): WorkbookViewQueryAccepted {
  return {
    incidentId: "incident",
    viewSchemaId: notesViewSchemaId,
    rows: [
      fullWorkbookViewRow(contract, recordId, 1, {
        "note.title": "Saved note",
      }),
    ],
    canonicalQuery: { sort: queryState.sort, filters: queryState.filters },
    paging: { limit: 100, hasMore: false, nextCursor: null },
    producingRequest: { queryState, limit: 100, cursorToken: "ordinary-start" },
  };
}
function fixture() {
  const session = new WorkbookSessionNavigation("incident");
  const query = vi.fn<WorkbookViewQueryPort["query"]>(async () => ({
    kind: "accepted",
    value: page(),
  }));
  const locate = vi.fn<WorkbookRecordLocatorPort["locate"]>(async () => ({
    kind: "accepted",
    value: { outcome: "located", page: page() },
  }));
  const applyIdentity = vi.fn();
  const currentQuery: WorkbookQueryState = {
    ...emptyWorkbookQueryState(),
    filters: [
      {
        fieldKey: "note.created_by_user_id",
        op: "eq",
        arg: { value: recordId },
      },
    ],
  };
  // The hook consumes only these owner ports; no source operation is available.
  const host: WorkbookNavigationHost = {
    snapshot: {
      gridEntryFocusRequest: { kind: "idle" },
      surface: timelineViewSchemaId,
      startupSheetRef: { kind: "view_schema", id: timelineViewSchemaId },
      activeContract: requireViewContract(timelineViewSchemaId),
      selectedSavedView: null,
    },
    commands: {
      currentQueryStateForSurface: () => currentQuery,
      currentLayoutStateForSurface: () => ({}),
      cancelGridEntryFocus: vi.fn(),
      selectWorkbookSurface: vi.fn(),
      selectExtensionWorkspace: vi.fn(),
      applyQueryStateForSurface: vi.fn(),
      applyLayoutStateForSurface: vi.fn(),
      applyWorkbookIdentity: applyIdentity,
    },
    savedViews: {
      observe: vi.fn(() => ({
        result: Promise.resolve<SavedViewObservationResult>({
          kind: "rejected",
          failure: { kind: "transport", message: "Read failed" },
        }),
        release: vi.fn(),
      })),
      acceptResource: vi.fn(),
    },
  };
  applyIdentity.mockImplementation((identity) => {
    Object.assign(host.snapshot, {
      startupSheetRef: identity.sheetRef,
      surface: identity.viewSchemaId,
      activeContract: requireViewContract(identity.viewSchemaId),
    });
  });
  const admitsPage = vi.fn(() => true);
  const options = {
    session,
    incidentId: "incident",
    actorId: "actor",
    readable: true,
    host,
    query: { query },
    locator: { locate },
    extensionAvailable: () => false,
    authorityFailure: vi.fn(),
    admitsPage,
  };
  let registry!: ReturnType<typeof useWorkbookBrowsingRegistry>;
  let renders = 0;
  const hook = renderHook(
    (props) => {
      renders += 1;
      registry = useWorkbookBrowsingRegistry();
      return useWorkbookWorkbench(props);
    },
    {
      initialProps: options,
      wrapper: WorkbookQueryBrowsingProvider,
    },
  );
  const detachPresentation = vi.fn();
  registry.bindPresentation(
    timelineViewSchemaId,
    Symbol(),
    true,
    detachPresentation,
  );
  const target = {
    sheetRef: { kind: "view_schema" as const, id: notesViewSchemaId },
    recordId,
  };
  return {
    session,
    query,
    locate,
    applyIdentity,
    admitsPage,
    options,
    hook,
    target,
    detachPresentation,
    registry,
    renders: () => renders,
  };
}

describe("workbench navigation admission", () => {
  it("restores captured Return configuration against a freshly authorized changed saved view", async () => {
    const f = fixture();
    const capturedQuery: WorkbookQueryState = {
      ...emptyWorkbookQueryState(),
      sort: [{ fieldKey: "note.title", direction: "desc" }],
    };
    const capturedLayout = buildSavedViewLayoutJson(contract, {
      hiddenFieldKeys: ["note.body"],
    });
    const resource = savedViewTestResource({
      incident_id: "incident",
      view_schema_id: notesViewSchemaId,
      saved_view_version: 2,
      query_json: { sort: [], filters: [] },
      layout_json: buildSavedViewLayoutJson(contract),
    });
    const origin: WorkbookReturnOrigin = {
      incidentId: "incident",
      sheetRef: { kind: "saved_view", id: resource.saved_view_id },
      viewSchemaId: notesViewSchemaId,
      query: capturedQuery,
      layout: capturedLayout,
      savedViewVersion: 1,
      invoker: "view",
    };
    await act(async () => {
      await f.session.navigate(
        {
          target: {
            sheetRef: { kind: "view_schema", id: timelineViewSchemaId },
          },
          entry: "open",
          inspect: false,
        },
        origin,
        async () => "changed",
      );
    });
    vi.mocked(f.options.host.savedViews.observe).mockReturnValue({
      result: Promise.resolve({ kind: "accepted", value: resource }),
      release: vi.fn(),
    });
    f.query.mockResolvedValue({ kind: "accepted", value: page(capturedQuery) });
    act(() => f.hook.result.current.returnToOrigin());
    await waitFor(() => expect(f.applyIdentity).toHaveBeenCalledOnce());
    expect(f.options.host.savedViews.observe).toHaveBeenCalledWith(
      resource.saved_view_id,
      expect.any(AbortSignal),
    );
    expect(f.options.host.savedViews.acceptResource).toHaveBeenCalledWith(
      resource,
    );
    expect(
      f.options.host.commands.applyQueryStateForSurface,
    ).toHaveBeenCalledWith(notesViewSchemaId, capturedQuery);
    expect(
      f.options.host.commands.applyLayoutStateForSurface,
    ).toHaveBeenCalledWith(
      notesViewSchemaId,
      workbookLayoutStateFromSavedViewLayoutJson(contract, capturedLayout),
    );
    await waitFor(() =>
      expect(f.hook.result.current.message ?? "").toContain(
        "saved view changed",
      ),
    );
    expect(f.session.getSnapshot().trail).toEqual([]);
  });
  it("retains Return on failed or cancelled reads and uses an explicit base fallback", async () => {
    for (const outcome of ["failure", "cancel", "unavailable"] as const) {
      const f = fixture();
      const resource = savedViewTestResource({
        incident_id: "incident",
        view_schema_id: notesViewSchemaId,
        layout_json: buildSavedViewLayoutJson(contract),
      });
      const origin: WorkbookReturnOrigin = {
        incidentId: "incident",
        sheetRef: { kind: "saved_view", id: resource.saved_view_id },
        viewSchemaId: notesViewSchemaId,
        query: emptyWorkbookQueryState(),
        layout: buildSavedViewLayoutJson(contract),
        invoker: "view",
      };
      await act(async () => {
        await f.session.navigate(
          {
            target: {
              sheetRef: { kind: "view_schema", id: timelineViewSchemaId },
            },
            entry: "open",
            inspect: false,
          },
          origin,
          async () => "changed",
        );
      });
      const pending = deferred<SavedViewObservationResult>();
      vi.mocked(f.options.host.savedViews.observe).mockImplementation(() => ({
        result: pending.promise,
        release: vi.fn(),
      }));
      if (outcome === "failure")
        f.query.mockResolvedValueOnce({
          kind: "rejected",
          failure: {
            kind: "invalid_contract",
            message: "Cannot verify restored page",
          },
        });
      act(() => f.hook.result.current.returnToOrigin());
      await waitFor(() =>
        expect(f.options.host.savedViews.observe).toHaveBeenCalledOnce(),
      );
      expect(f.session.getSnapshot().trail).toEqual([origin]);
      expect(f.applyIdentity).not.toHaveBeenCalled();
      if (outcome === "cancel")
        act(() => f.hook.result.current.cancelNavigation());
      await act(async () =>
        pending.resolve(
          outcome === "unavailable"
            ? {
                kind: "rejected",
                failure: { kind: "unavailable_target", message: "Unavailable" },
              }
            : { kind: "accepted", value: resource },
        ),
      );
      expect(f.session.getSnapshot().trail).toEqual([origin]);
      expect(f.applyIdentity).not.toHaveBeenCalled();
      expect(f.detachPresentation).not.toHaveBeenCalled();
      if (outcome === "unavailable") {
        expect(f.hook.result.current.openBase).not.toBeNull();
        act(() => f.hook.result.current.openBase?.());
        await waitFor(() =>
          expect(f.applyIdentity).toHaveBeenCalledWith(
            {
              sheetRef: { kind: "view_schema", id: notesViewSchemaId },
              viewSchemaId: notesViewSchemaId,
            },
            { focusFirstGridTarget: false },
          ),
        );
        expect(f.query).toHaveBeenCalledWith(
          expect.objectContaining({ queryState: emptyWorkbookQueryState() }),
        );
        expect(f.session.getSnapshot().trail).toEqual([]);
      } else
        expect(f.session.getSnapshot().outcome).toBe(
          outcome === "cancel" ? "cancelled" : "failed",
        );
      f.hook.unmount();
    }
  });
  it("retains origin while location is pending and rejects late cancelled attachment", async () => {
    for (const invalidation of [
      "interaction",
      "account",
      "authority",
      "unmount",
    ]) {
      const f = fixture();
      const pending =
        deferred<Awaited<ReturnType<WorkbookRecordLocatorPort["locate"]>>>();
      f.locate.mockReturnValueOnce(pending.promise);
      act(() => f.hook.result.current.open(f.target));
      await waitFor(() => expect(f.locate).toHaveBeenCalledTimes(1));
      expect(f.applyIdentity).not.toHaveBeenCalled();
      expect(f.detachPresentation).not.toHaveBeenCalled();
      expect(f.session.getSnapshot().trail).toEqual([]);
      act(() => {
        if (invalidation === "interaction")
          f.hook.result.current.cancelNavigation();
        else if (invalidation === "unmount") f.hook.unmount();
        else
          f.hook.rerender({
            ...f.options,
            ...(invalidation === "account"
              ? { actorId: "other" }
              : { readable: false }),
          });
      });
      await act(async () =>
        pending.resolve({
          kind: "accepted",
          value: { outcome: "located", page: page() },
        }),
      );
      expect(f.applyIdentity).not.toHaveBeenCalled();
      expect(f.session.getSnapshot().trail).toEqual([]);
      expect(f.locate.mock.calls[0]?.[0].signal.aborted).toBe(true);
      expect(f.detachPresentation).not.toHaveBeenCalled();
      if (invalidation !== "unmount") f.hook.unmount();
    }
  });
  it("keeps ordinary surface entry with its existing read and recovery owner", async () => {
    const f = fixture();
    act(() => f.hook.result.current.open({ sheetRef: f.target.sheetRef }));
    await waitFor(() =>
      expect(
        f.options.host.commands.selectWorkbookSurface,
      ).toHaveBeenCalledWith(notesViewSchemaId, { focusFirstGridTarget: true }),
    );
    expect(f.query).not.toHaveBeenCalled();
    expect(f.locate).not.toHaveBeenCalled();
    expect(f.applyIdentity).not.toHaveBeenCalled();
    await waitFor(() => expect(f.session.getSnapshot().trail).toHaveLength(1));
  });
  it("opens a surface pivot under its seeded query through one staged read and one Return origin", async () => {
    const f = fixture();
    const pivot: WorkbookQueryState = {
      ...emptyWorkbookQueryState(),
      filters: [
        {
          fieldKey: "note.created_by_user_id",
          op: "eq",
          arg: { value: recordId },
        },
      ],
    };
    f.query.mockImplementation(async () => ({
      kind: "accepted",
      value: page(pivot),
    }));
    act(() => f.hook.result.current.pivot(notesViewSchemaId, pivot));
    await waitFor(() => expect(f.applyIdentity).toHaveBeenCalledTimes(1));
    // A pivot is not ordinary surface entry: it stages an authorized read of
    // the target under the seeded query and never selects or anchors a record.
    expect(
      f.options.host.commands.selectWorkbookSurface,
    ).not.toHaveBeenCalled();
    expect(f.locate).not.toHaveBeenCalled();
    expect(f.query).toHaveBeenCalledTimes(1);
    expect(f.query.mock.calls[0]?.[0]).toMatchObject({
      queryState: pivot,
      limit: 100,
    });
    expect(
      f.options.host.commands.applyQueryStateForSurface,
    ).toHaveBeenCalledWith(notesViewSchemaId, pivot);
    expect(f.applyIdentity).toHaveBeenCalledWith(
      {
        sheetRef: { kind: "view_schema", id: notesViewSchemaId },
        viewSchemaId: notesViewSchemaId,
      },
      { focusFirstGridTarget: true },
    );
    await waitFor(() => expect(f.session.getSnapshot().trail).toHaveLength(1));
    expect(f.session.getSnapshot().trail[0]?.sheetRef).toEqual({
      kind: "view_schema",
      id: timelineViewSchemaId,
    });
  });
  it("pushes one Return origin for a hand-off that opened and none for one that did not", () => {
    const f = fixture();
    const refused = vi.fn(() => false);
    act(() => f.hook.result.current.handOff(refused));
    expect(refused).toHaveBeenCalledTimes(1);
    expect(f.session.getSnapshot().trail).toEqual([]);
    const opened = vi.fn(() => true);
    act(() => f.hook.result.current.handOff(opened));
    act(() => f.hook.result.current.handOff(opened));
    // The surface, query and selection stay in place: no read, no identity
    // change, and a repeated hand-off from the same origin adds no entry.
    expect(opened).toHaveBeenCalledTimes(2);
    expect(f.query).not.toHaveBeenCalled();
    expect(f.locate).not.toHaveBeenCalled();
    expect(f.applyIdentity).not.toHaveBeenCalled();
    expect(f.session.getSnapshot().trail).toHaveLength(1);
    expect(f.session.getSnapshot().trail[0]?.sheetRef).toEqual({
      kind: "view_schema",
      id: timelineViewSchemaId,
    });
  });
  it("hands a seed to a workspace that opens with one Return origin, and drops it with no origin when the workspace does not open", async () => {
    const workspace = {
      kind: "extension_workspace" as const,
      extension_profile_id: "network_flow_activity",
      workspace_key: "network_analysis",
    };
    const seed = {
      entry_target: "network_flow.endpoint_ip",
      value: "192.0.2.77",
    };
    const selected = { recordId, label: "Indicator 192.0.2.77" };
    const f = fixture();
    const { selectExtensionWorkspace } = f.options.host.commands;
    const port = f.hook.result.current.workspaceSeeds(workspace);
    // The fixture renders no extension workspace: the activation fails.
    act(() =>
      f.hook.result.current.handOffToWorkspace(
        workspace,
        seed,
        selected,
        "Network Analysis",
      ),
    );
    await waitFor(() => expect(f.session.getSnapshot().outcome).toBe("failed"));
    expect(port.pending()).toBeNull();
    expect(f.session.getSnapshot().trail).toEqual([]);
    expect(selectExtensionWorkspace).not.toHaveBeenCalled();

    // The fixture's host shows the workspace as soon as it is selected.
    vi.mocked(selectExtensionWorkspace).mockImplementation((sheetRef) => {
      Object.assign(f.options.host.snapshot, { startupSheetRef: sheetRef });
    });
    f.hook.rerender({ ...f.options, extensionAvailable: () => true });
    act(() =>
      f.hook.result.current.handOffToWorkspace(
        workspace,
        seed,
        selected,
        "Network Analysis",
      ),
    );
    await waitFor(() => expect(f.session.getSnapshot().trail).toHaveLength(1));
    expect(selectExtensionWorkspace).toHaveBeenCalledWith(workspace);
    expect(f.session.getSnapshot().trail[0]).toMatchObject({
      sheetRef: { kind: "view_schema", id: timelineViewSchemaId },
      recordId,
    });
    // The seed waits in memory for the workspace, and in nothing the
    // navigation session records.
    expect(JSON.stringify(f.session.getSnapshot())).not.toContain(seed.value);
    expect(port.take()).toEqual(seed);
    expect(port.take()).toBeNull();
    await waitFor(() =>
      expect(f.session.getSnapshot().outcome).toBe("succeeded"),
    );
    // Opening the workspace already shown changes no host state and sets no
    // message, so the session's admission is the only event its presentation
    // can wait for.
    const attemptId = f.session.getSnapshot().attemptId + 1;
    act(() => f.hook.result.current.open({ sheetRef: workspace }, false));
    await waitFor(() =>
      expect(f.session.getSnapshot()).toMatchObject({
        attemptId,
        outcome: "succeeded",
      }),
    );
    expect(f.session.getSnapshot().trail).toHaveLength(1);
  });
  it("anchors a Record-originated origin on the selected record and names only the filter that record seeds", async () => {
    // The fixture grid holds no active cell, as when Record was opened from a
    // row menu: the selected record is then the only anchor there is.
    const f = fixture();
    act(() => f.hook.result.current.handOff(() => true));
    expect(f.session.getSnapshot().trail[0]?.recordId).toBeUndefined();
    const anchored = fixture();
    expect(anchored.hook.result.current.arrival).toBeNull();
    act(() =>
      anchored.hook.result.current.handOff(
        () => true,
        { recordId, label: "Row A" },
        "Original import sources",
      ),
    );
    // One announcement names the destination and the record it opened for.
    expect(anchored.hook.result.current.arrival).toBe(
      "Original import sources opened for Row A.",
    );
    expect(anchored.session.getSnapshot().trail).toHaveLength(1);
    expect(anchored.session.getSnapshot().trail[0]).toMatchObject({
      recordId,
      invoker: "view",
    });

    const pivoted = fixture();
    const seeded: WorkbookQueryState = {
      ...emptyWorkbookQueryState(),
      filters: [
        {
          fieldKey: "note.created_by_user_id",
          op: "eq",
          arg: { value: recordId },
        },
      ],
    };
    pivoted.query.mockImplementation(async () => ({
      kind: "accepted",
      value: page(seeded),
    }));
    act(() =>
      pivoted.hook.result.current.pivot(notesViewSchemaId, seeded, {
        recordId,
        label: "Selected record",
      }),
    );
    await waitFor(() =>
      expect(pivoted.session.getSnapshot().trail).toHaveLength(1),
    );
    expect(pivoted.session.getSnapshot().trail[0]?.recordId).toBe(recordId);
    expect(pivoted.session.subjectLabel(recordId)).toBe("Selected record");

    // A pivot seeded with another record keeps the anchor and names nothing.
    const other = "00000000-0000-4000-8000-000000000099";
    const field = fixture();
    const fieldSeeded: WorkbookQueryState = {
      ...emptyWorkbookQueryState(),
      filters: [
        {
          fieldKey: "note.created_by_user_id",
          op: "eq",
          arg: { value: other },
        },
      ],
    };
    field.query.mockImplementation(async () => ({
      kind: "accepted",
      value: page(fieldSeeded),
    }));
    act(() =>
      field.hook.result.current.pivot(notesViewSchemaId, fieldSeeded, {
        recordId,
        label: "Selected record",
      }),
    );
    await waitFor(() =>
      expect(field.session.getSnapshot().trail).toHaveLength(1),
    );
    expect(field.session.getSnapshot().trail[0]?.recordId).toBe(recordId);
    expect(field.session.subjectLabel(recordId)).toBeNull();
    expect(field.session.subjectLabel(other)).toBeNull();

    // Opening a related record from Record anchors its origin the same way.
    const opened = fixture();
    act(() => opened.hook.result.current.open(opened.target, false, other));
    await waitFor(() =>
      expect(opened.session.getSnapshot().trail).toHaveLength(1),
    );
    expect(opened.session.getSnapshot().trail[0]).toMatchObject({
      recordId: other,
      invoker: "view",
    });
  });
  it("retains the origin when a surface pivot read is rejected", async () => {
    const f = fixture();
    f.query.mockResolvedValueOnce({
      kind: "rejected",
      failure: { kind: "invalid_contract", message: "Read failed" },
    });
    act(() =>
      f.hook.result.current.pivot(notesViewSchemaId, emptyWorkbookQueryState()),
    );
    await waitFor(() =>
      expect(f.hook.result.current.message).toMatch(
        /The view was not changed/u,
      ),
    );
    expect(f.applyIdentity).not.toHaveBeenCalled();
    expect(f.session.getSnapshot().trail).toHaveLength(0);
  });
  it("keeps an outside-query origin until an explicit base locator succeeds", async () => {
    const f = fixture();
    f.locate.mockResolvedValueOnce({
      kind: "accepted",
      value: { outcome: "outside_query" },
    });
    act(() => f.hook.result.current.open(f.target));
    await waitFor(() => expect(f.hook.result.current.openBase).not.toBeNull());
    expect(f.applyIdentity).not.toHaveBeenCalled();
    expect(f.session.getSnapshot().trail).toEqual([]);
    expect(f.detachPresentation).not.toHaveBeenCalled();
    act(() => f.hook.result.current.openBase?.());
    await waitFor(() => expect(f.applyIdentity).toHaveBeenCalledTimes(1));
    expect(f.detachPresentation).toHaveBeenCalledOnce();
    expect(f.locate.mock.calls[1]?.[0].recordId).toBe(recordId);
    expect(f.locate.mock.calls[1]?.[0].queryState).toEqual(
      emptyWorkbookQueryState(),
    );
    expect(f.query).not.toHaveBeenCalled();
    await waitFor(() => expect(f.session.getSnapshot().trail).toHaveLength(1));
  });
  it("preserves the origin when the locator is unsupported without querying pages", async () => {
    const f = fixture();
    f.locate.mockResolvedValueOnce({
      kind: "rejected",
      failure: { kind: "retryable", message: "Location is unsupported." },
    });
    act(() => f.hook.result.current.open(f.target, true));
    await waitFor(() => expect(f.hook.result.current.retry).not.toBeNull());
    expect(f.locate).toHaveBeenCalledOnce();
    expect(f.query).not.toHaveBeenCalled();
    expect(f.applyIdentity).not.toHaveBeenCalled();
    expect(f.detachPresentation).not.toHaveBeenCalled();
    expect(f.session.getSnapshot().trail).toEqual([]);
  });
  it("opens record pins with defaults and preserves pins after operational failure", async () => {
    const f = fixture();
    const pin = {
      incidentId: "incident",
      ...f.target,
      label: "Authorized label",
    };
    const rendered = f.renders();
    act(() => f.session.pin(pin));
    // The workbench reads nothing from the session: a pin renders only the
    // components that show it.
    expect(f.renders()).toBe(rendered);
    f.locate.mockResolvedValueOnce({
      kind: "rejected",
      failure: { kind: "invalid_contract", message: "Cannot verify response" },
    });
    act(() => f.hook.result.current.openPin(pin));
    await waitFor(() => expect(f.hook.result.current.retry).not.toBeNull());
    expect(f.locate.mock.calls[0]?.[0].queryState).toEqual(
      emptyWorkbookQueryState(),
    );
    expect(f.session.getSnapshot().pins[0]?.label).toBe("Authorized label");
    expect(f.applyIdentity).not.toHaveBeenCalled();
    expect(f.detachPresentation).not.toHaveBeenCalled();
    act(() => f.hook.result.current.retry?.());
    await waitFor(() => expect(f.applyIdentity).toHaveBeenCalledTimes(1));
    // This bounded host fixture explicitly acknowledges the completed destination.
    act(() =>
      f.session.completePresentation(f.session.getSnapshot().attemptId),
    );
    f.detachPresentation.mockClear();
    f.locate.mockResolvedValueOnce({
      kind: "accepted",
      value: { outcome: "unavailable" },
    });
    act(() => f.hook.result.current.openPin(pin));
    await waitFor(() =>
      expect(f.hook.result.current.message).toBe("This record is unavailable."),
    );
    expect(f.detachPresentation).not.toHaveBeenCalled();
    expect(f.session.getSnapshot().pins[0]?.label).toBe("Unavailable item");
  });
  it("refuses observations older than owner evidence and conceals uncertain authority", async () => {
    const f = fixture();
    f.admitsPage.mockReturnValue(false);
    act(() => f.hook.result.current.open(f.target));
    await waitFor(() =>
      expect(f.hook.result.current.message).toContain(
        "changed during navigation",
      ),
    );
    expect(f.applyIdentity).not.toHaveBeenCalled();
    act(() =>
      f.session.pin({
        incidentId: "incident",
        ...f.target,
        label: "Saved label",
      }),
    );
    f.hook.rerender({ ...f.options, readable: false });
    expect(f.session.getSnapshot().pins).toEqual([]);
    f.hook.rerender(f.options);
    expect(f.session.getSnapshot().pins[0]?.label).toBe("Saved label");
  });
});

it("workbench navigation reconciles a superseded inspector request until committed attachment and fences cancellation", async () => {
  for (const cancelled of [false, true]) {
    const f = fixture();
    const binding = f.registry.prepare(f.query, notesViewSchemaId, true);
    f.registry.commit(binding);
    const grid = {
      requestFocus: vi.fn(async () => "focused"),
      presentation: {
        getSnapshot: () => ({
          surface: { kind: "view_schema", viewSchemaId: notesViewSchemaId },
          rowIdentities: [{ kind: "core_record", recordId }],
          fieldKeys: ["note.title"],
          revision: 1,
        }),
        subscribe: () => () => {},
      },
    } as unknown as GridHandle;
    f.registry.bindGrid(
      notesViewSchemaId,
      { current: grid },
      (_id, committed) => committed(),
    );
    f.registry.bindPresentation(notesViewSchemaId, Symbol(), true, () => {});
    const wrongSubjectFocus = vi.fn(() => true);
    act(() =>
      f.hook.result.current.registerInspectorFocus(
        notesViewSchemaId,
        "unrelated-record",
        wrongSubjectFocus,
      ),
    );
    const supersededOpen = vi.fn();
    act(() =>
      f.hook.result.current.registerInspector(
        notesViewSchemaId,
        supersededOpen,
      ),
    );
    act(() => f.hook.result.current.open(f.target, true));
    await waitFor(() => expect(f.applyIdentity).toHaveBeenCalledOnce());
    // The staged page still needs explicit acceptance by its read owner.
    await act(async () => {
      const browser = binding.currentBrowser();
      if (!browser) throw new Error("Missing destination browser");
      const read = await browser.query({
        contract,
        queryState: emptyWorkbookQueryState(),
        signal: new AbortController().signal,
      });
      if (read.kind !== "accepted")
        throw new Error("Missing accepted destination");
      browser.accept(read.value);
    });
    await waitFor(() => expect(supersededOpen).toHaveBeenCalledOnce());
    expect(grid.requestFocus).toHaveBeenCalledOnce();
    expect(wrongSubjectFocus).not.toHaveBeenCalled();

    // A committed lifecycle replacement can discard the first open request.
    // Its registration is a new readiness event, not evidence of attachment.
    if (cancelled) act(() => f.hook.result.current.cancelNavigation());
    const replacementOpen = vi.fn();
    act(() =>
      f.hook.result.current.registerInspector(
        notesViewSchemaId,
        replacementOpen,
      ),
    );
    await act(async () => {});
    expect(replacementOpen).toHaveBeenCalledTimes(cancelled ? 0 : 1);
    const focus = vi.fn(() => true);
    act(() =>
      f.hook.result.current.registerInspectorFocus(
        notesViewSchemaId,
        recordId,
        focus,
      ),
    );
    await act(async () => {});
    expect(focus).toHaveBeenCalledTimes(cancelled ? 0 : 1);
    act(() => f.hook.rerender(f.options));
    await act(async () => {});
    expect(replacementOpen).toHaveBeenCalledTimes(cancelled ? 0 : 1);
    expect(focus).toHaveBeenCalledTimes(cancelled ? 0 : 1);
    expect(wrongSubjectFocus).not.toHaveBeenCalled();
    f.hook.unmount();
  }
});

it("navigation selects the accepted record through its owner before inspection, and ignores cancelled focus", async () => {
  for (const [fieldKeys, requested, expectedField] of [
    [["note.title", "note.body"], "note.body", "note.body"],
    [["note.title"], "note.body", "note.title"],
    [[], "note.body", undefined],
  ] as const) {
    const { result, unmount } = renderHook(
      () => useWorkbookBrowsingRegistry(),
      {
        wrapper: WorkbookQueryBrowsingProvider,
      },
    );
    const registry = result.current;
    const presentation = new WorkbookNavigationPresentation(registry);
    const disconnect = presentation.connect();
    const read = vi.fn<WorkbookViewQueryPort["query"]>();
    const binding = registry.prepare(read, notesViewSchemaId, true);
    registry.commit(binding);
    const browser = binding.currentBrowser();
    if (!browser) throw new Error("Missing browser");
    let commitSelection = () => {};
    const select = vi.fn((_id: string, committed: () => void) => {
      commitSelection = committed;
    });
    const inspect = vi.fn();
    const focus = deferred<"focused">();
    const grid = {
      revealRecord: vi.fn(() => true),
      requestFocus: vi.fn(() => focus.promise),
      presentation: {
        getSnapshot: () => ({
          surface: { kind: "view_schema", viewSchemaId: notesViewSchemaId },
          rowIdentities: [{ kind: "core_record", recordId }],
          fieldKeys,
          revision: 1,
        }),
        subscribe: () => () => {},
      },
    } as unknown as GridHandle;
    registry.bindGrid(notesViewSchemaId, { current: grid }, select);
    const token = Symbol();
    registry.bindPresentation(notesViewSchemaId, token, false, () => {});
    const signal = new AbortController().signal;
    presentation.registerInspectorFocus(notesViewSchemaId, recordId, () => {
      inspect();
      return true;
    });
    presentation.start({
      view: notesViewSchemaId,
      recordId,
      fieldKey: requested,
      mode: "record",
      inspect: true,
      acceptance: registry.stageNavigation(page(), read, signal),
      signal,
      admitted: () => true,
      committed: () => true,
      entryReady: () => true,
      settled: vi.fn(),
    });
    await act(async () => {});
    expect(select).not.toHaveBeenCalled();
    const staged = await browser.query({
      contract,
      queryState: emptyWorkbookQueryState(),
      signal: new AbortController().signal,
    });
    if (staged.kind !== "accepted") throw new Error("Expected staged read");
    browser.accept(staged.value);
    await act(async () => {});
    // Read acceptance cannot focus an inert presentation or prematurely select.
    expect(select).not.toHaveBeenCalled();
    act(() =>
      registry.updatePresentation(notesViewSchemaId, token, true, () => {}),
    );
    await act(async () => {});
    expect(select).toHaveBeenCalledWith(recordId, expect.any(Function));
    expect(grid.requestFocus).not.toHaveBeenCalled();
    await act(async () => commitSelection());
    expect(grid.requestFocus).toHaveBeenCalledWith(
      expectedField
        ? {
            kind: "cell",
            anchor: {
              surface: { kind: "view_schema", viewSchemaId: notesViewSchemaId },
              rowIdentity: { kind: "core_record", recordId },
              fieldKey: expectedField,
            },
          }
        : { kind: "root" },
      expect.anything(),
    );
    expect(inspect).not.toHaveBeenCalled();
    await act(async () => focus.resolve("focused"));
    expect(inspect).toHaveBeenCalledOnce();
    disconnect();
    unmount();
  }
});

it("cancels destination attachment before delayed mounting, selection commit and inspector activation", async () => {
  for (const phase of [
    "mount",
    "selection",
    "focus",
    "inspector",
    "unmount",
  ] as const) {
    const { result, unmount } = renderHook(
      () => useWorkbookBrowsingRegistry(),
      { wrapper: WorkbookQueryBrowsingProvider },
    );
    const registry = result.current;
    const presentation = new WorkbookNavigationPresentation(registry);
    const disconnect = presentation.connect();
    const read = vi.fn<WorkbookViewQueryPort["query"]>();
    const binding = registry.prepare(read, notesViewSchemaId, true);
    registry.commit(binding);
    const browser = binding.currentBrowser();
    if (!browser) throw new Error("Missing browser");
    const focus = deferred<"focused">();
    let selectionCommitted = () => {};
    const select = vi.fn((_id: string, committed: () => void) => {
      selectionCommitted = committed;
    });
    const inspect = vi.fn(() => false);
    const grid = {
      requestFocus: vi.fn(() => focus.promise),
      presentation: {
        getSnapshot: () => ({
          surface: { kind: "view_schema", viewSchemaId: notesViewSchemaId },
          rowIdentities: [{ kind: "core_record", recordId }],
          fieldKeys: ["note.title"],
          revision: 1,
        }),
        subscribe: () => () => {},
      },
    } as unknown as GridHandle;
    const handle = { current: phase === "mount" ? null : grid };
    registry.bindGrid(notesViewSchemaId, handle, select);
    const token = Symbol();
    registry.bindPresentation(notesViewSchemaId, token, true, () => {});
    const intent = new AbortController();
    presentation.registerInspector(notesViewSchemaId, inspect);
    presentation.start({
      view: notesViewSchemaId,
      recordId,
      mode: "record",
      inspect: true,
      acceptance: registry.stageNavigation(page(), read, intent.signal),
      signal: intent.signal,
      admitted: () => true,
      committed: () => true,
      entryReady: () => true,
      settled: vi.fn(),
    });
    const staged = await browser.query({
      contract,
      queryState: emptyWorkbookQueryState(),
      signal: intent.signal,
    });
    if (staged.kind !== "accepted") throw new Error("Expected staged read");
    browser.accept(staged.value);
    await act(async () => {});
    if (phase === "focus" || phase === "unmount" || phase === "inspector")
      await act(async () => selectionCommitted());
    if (phase === "inspector") await act(async () => focus.resolve("focused"));
    if (phase === "unmount") unmount();
    else intent.abort();
    handle.current = grid;
    registry.refreshGridBinding(notesViewSchemaId);
    await act(async () => {
      selectionCommitted();
      focus.resolve("focused");
    });
    expect(inspect).toHaveBeenCalledTimes(phase === "inspector" ? 1 : 0);
    expect(select).toHaveBeenCalledTimes(phase === "mount" ? 0 : 1);
    expect(grid.requestFocus).toHaveBeenCalledTimes(
      phase === "focus" || phase === "unmount" || phase === "inspector" ? 1 : 0,
    );
    disconnect();
    if (phase !== "unmount") unmount();
  }
});

it("successor saved-view navigation survives predecessor cleanup", async () => {
  for (const sameResource of [false, true]) {
    const f = fixture();
    const first =
      deferred<Awaited<ReturnType<WorkbookSavedViewPort["getResource"]>>>();
    const second =
      deferred<Awaited<ReturnType<WorkbookSavedViewPort["getResource"]>>>();
    const signals: AbortSignal[] = [];
    const getResource = vi.fn<WorkbookSavedViewPort["getResource"]>(
      ({ signal }) => {
        signals.push(signal);
        return signals.length === 1 ? first.promise : second.promise;
      },
    );
    const port: WorkbookSavedViewPort = {
      getResource,
      listPage: vi.fn(),
      create: vi.fn(),
      patch: vi.fn(),
      delete: vi.fn(),
    };
    const resources = new SavedViewResourceObserver({
      port: () => port,
      observe: observeAsyncOperation,
      visible: () => true,
      changed: () => {},
      failed: () => {},
    });
    Object.assign(f.options.host.savedViews, {
      observe: resources.observe,
      acceptResource: (
        resource: Parameters<
          WorkbookNavigationHost["savedViews"]["acceptResource"]
        >[0],
      ) => {
        resources.retain("selected", resource.saved_view_id);
        resources.accept(resource);
      },
    });
    const id = sameResource ? "first" : "second";
    act(() =>
      f.hook.result.current.open({
        sheetRef: { kind: "saved_view", id: "first" },
      }),
    );
    await waitFor(() => expect(getResource).toHaveBeenCalledTimes(1));
    act(() =>
      f.hook.result.current.open({
        sheetRef: { kind: "saved_view", id },
        recordId,
      }),
    );
    await waitFor(() => expect(getResource).toHaveBeenCalledTimes(2));
    await act(async () =>
      first.resolve({
        kind: "rejected",
        failure: { kind: "transport", message: "Old failure" },
      }),
    );
    expect(signals[1]?.aborted).toBe(false);
    expect(resources.get(id)).toBeDefined();
    await act(async () =>
      second.resolve({
        kind: "accepted",
        value: savedViewTestResource({
          saved_view_id: id,
          incident_id: "incident",
          view_schema_id: notesViewSchemaId,
          layout_json: buildSavedViewLayoutJson(contract),
        }),
      }),
    );
    await waitFor(() => expect(f.applyIdentity).toHaveBeenCalledOnce());
    expect(resources.get(id)?.resource?.saved_view_id).toBe(id);
    expect(port.create).not.toHaveBeenCalled();
    f.hook.unmount();
    resources.clear();
  }
});

it("equivalent semantic navigation coalesces independent of object member order", async () => {
  const f = fixture();
  const read =
    deferred<Awaited<ReturnType<WorkbookRecordLocatorPort["locate"]>>>();
  f.locate.mockReturnValue(read.promise);
  act(() => f.hook.result.current.open(f.target));
  await waitFor(() => expect(f.locate).toHaveBeenCalledOnce());
  const signal = f.locate.mock.calls[0]?.[0].signal;
  await act(async () =>
    f.hook.result.current.open({
      recordId,
      sheetRef: { id: notesViewSchemaId, kind: "view_schema" },
    }),
  );
  expect(f.locate).toHaveBeenCalledOnce();
  expect(signal?.aborted).toBe(false);
  f.hook.unmount();
});

it("operational saved-view Return failure offers retry without unavailable fallback", async () => {
  const f = fixture();
  const origin: WorkbookReturnOrigin = {
    incidentId: "incident",
    sheetRef: { kind: "saved_view", id: "saved" },
    viewSchemaId: notesViewSchemaId,
    query: emptyWorkbookQueryState(),
    layout: buildSavedViewLayoutJson(contract),
    invoker: "view",
  };
  await act(async () => {
    await f.session.navigate(
      {
        target: { sheetRef: { kind: "view_schema", id: timelineViewSchemaId } },
        entry: "open",
        inspect: false,
      },
      origin,
      async () => "changed",
    );
  });
  act(() => f.hook.result.current.returnToOrigin());
  await waitFor(() => expect(f.hook.result.current.retry).not.toBeNull());
  expect(f.session.getSnapshot().outcome).toBe("failed");
  expect(f.hook.result.current.openBase).toBeNull();
  expect(f.session.getSnapshot().trail).toEqual([origin]);
});
