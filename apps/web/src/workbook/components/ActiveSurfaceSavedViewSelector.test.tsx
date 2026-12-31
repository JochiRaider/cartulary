import {
  savedViewActionMenuTriggerTestId,
  savedViewStatusTestId,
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
import userEvent from "@testing-library/user-event";
import { useLayoutEffect, useSyncExternalStore } from "react";
import { afterEach, describe, expect, it, vi } from "vitest";
import { deferred } from "../../testing/fetchMockTestSupport";
import {
  createSavedViewTestController,
  savedViewTestAuthority,
  savedViewTestResource,
} from "../../testing/workbookSavedViewTestSupport";
import { buildSavedViewLayoutJson } from "../models/workbookQuery";
import { workbookSavedViewsResource } from "../models/workbookSavedViewControl";
import type { SavedViewResource } from "../models/workbookSavedViews";
import type { WorkbookNavigationActions } from "../navigation/WorkbookWorkbenchContext";
import type {
  SavedViewResult,
  WorkbookSavedViewPort,
} from "../ports/WorkbookSavedViewPort";
import type { WorkbookSavedViewController } from "../savedviews/WorkbookSavedViewController";
import { ActiveSurfaceSavedViewSelector } from "./ActiveSurfaceSavedViewSelector";

const surface = "cartulary.view.timeline.v2";
const saved = savedViewTestResource();
function Harness({
  controller,
  schema = surface,
  selectedId = saved.saved_view_id,
  onSelect = vi.fn(),
  onBase = vi.fn(),
  navigation = { open: vi.fn(), pivot: vi.fn(), handOff: vi.fn() },
}: {
  controller: WorkbookSavedViewController;
  schema?: string;
  selectedId?: string | null;
  onSelect?: (r: SavedViewResource) => void;
  onBase?: (id: string) => void;
  navigation?: WorkbookNavigationActions;
}) {
  const snapshot = useSyncExternalStore(
    controller.subscribe,
    controller.getSnapshot,
  );
  const selected = selectedId
    ? snapshot.observations.get(selectedId)?.resource
    : null;
  const sheetRef =
    selectedId === null
      ? { kind: "view_schema" as const, id: schema }
      : { kind: "saved_view" as const, id: selectedId };
  useLayoutEffect(() => {
    controller.setBinding({
      incidentId: "incident-1",
      subject: {
        viewSchemaId: schema,
        savedViewId: selectedId,
        savedViewVersion: selected?.saved_view_version ?? null,
      },
      sheetRef,
      queryJson: { sort: [], filters: [] },
      layoutJson: buildSavedViewLayoutJson(requireViewContract(schema)),
      selectionGeneration: schema === surface ? 0 : 1,
      workingGeneration: 0,
      applyConfiguration: vi.fn(),
      select: onSelect,
      deleted: () => onBase(schema),
      unavailable: () => onBase(schema),
      authorizationRecovery: { recover: vi.fn() },
    });
  });
  useLayoutEffect(() => () => controller.setBinding(null), [controller]);
  return (
    <ActiveSurfaceSavedViewSelector
      controller={controller}
      activeViewSchemaId={schema}
      chromeMode="base"
      currentIncidentRole={snapshot.authority?.role ?? null}
      currentUserId={snapshot.authority?.actorId ?? null}
      isModified
      savedViewsResource={workbookSavedViewsResource(
        selectedId ? snapshot.observations.get(selectedId) : undefined,
        sheetRef,
      )}
      selectedSheetRef={sheetRef}
      navigation={navigation}
    />
  );
}
async function setup(
  overrides: Partial<WorkbookSavedViewPort> = {},
  resources = [saved],
) {
  let list = resources;
  const port: WorkbookSavedViewPort = {
    getResource: vi.fn<WorkbookSavedViewPort["getResource"]>(
      async ({ savedViewId }) => {
        const resource = list.find((r) => r.saved_view_id === savedViewId);
        return resource
          ? { kind: "accepted", value: resource }
          : {
              kind: "rejected",
              failure: { kind: "unavailable_target", message: "Unavailable" },
            };
      },
    ),
    listPage: vi.fn<WorkbookSavedViewPort["listPage"]>(async () => ({
      kind: "accepted",
      value: { nextCursor: null, savedViews: list },
    })),
    create: vi.fn<WorkbookSavedViewPort["create"]>(async ({ definition }) => {
      const resource = savedViewTestResource({
        saved_view_id: "created-view",
        display_name: definition.displayName,
        scope: definition.scope,
        query_json: definition.queryJson,
        layout_json: definition.layoutJson,
      });
      list = [...list, resource];
      return { kind: "accepted", value: resource };
    }),
    patch: vi.fn<WorkbookSavedViewPort["patch"]>(),
    delete: vi.fn<WorkbookSavedViewPort["delete"]>(),
    ...overrides,
  };
  const controller = createSavedViewTestController(port);
  const onSelect = vi.fn();
  const navigation = {
    open: vi.fn<WorkbookNavigationActions["open"]>(),
    pivot: vi.fn<WorkbookNavigationActions["pivot"]>(),
    handOff: vi.fn<WorkbookNavigationActions["handOff"]>(),
  };
  const view = render(
    <Harness
      controller={controller}
      onSelect={onSelect}
      navigation={navigation}
    />,
  );
  await waitFor(() =>
    expect(
      controller.getSnapshot().observations.get(saved.saved_view_id)?.status,
    ).toBe("ready"),
  );
  return { ...view, controller, port, onSelect, navigation };
}
function open(schema = surface) {
  fireEvent.click(screen.getByTestId(savedViewActionMenuTriggerTestId(schema)));
}
function button(name: string) {
  return screen.getByRole("button", { name });
}

describe("ActiveSurfaceSavedViewSelector", () => {
  afterEach(cleanup);
  it("uses a labelled dialog and restores keyboard focus on Escape", async () => {
    const h = await setup();
    open();
    expect(screen.getByRole("dialog", { name: "Saved view" })).toBeTruthy();
    expect(document.activeElement).toBe(
      screen.getByLabelText("Saved view name"),
    );
    fireEvent.keyDown(screen.getByLabelText("Saved view name"), {
      key: "Escape",
    });
    expect(screen.queryByRole("dialog")).toBeNull();
    expect(document.activeElement).toBe(
      screen.getByTestId(savedViewActionMenuTriggerTestId(surface)),
    );
    h.controller.dispose();
  });
  it("retains late confirmation without reopening the panel or navigating after a surface switch", async () => {
    const pending = deferred<SavedViewResult<SavedViewResource>>();
    const h = await setup({ create: vi.fn(() => pending.promise) });
    open();
    fireEvent.click(button("Save current configuration as new view"));
    fireEvent.click(button("Save current configuration as new view"));
    await waitFor(() => expect(h.port.create).toHaveBeenCalledOnce());
    fireEvent.keyDown(screen.getByLabelText("Saved view name"), {
      key: "Escape",
    });
    h.rerender(
      <Harness
        controller={h.controller}
        schema="cartulary.view.hosts.v1"
        selectedId={null}
        onSelect={h.onSelect}
      />,
    );
    await act(async () =>
      pending.resolve({
        kind: "accepted",
        value: savedViewTestResource({ saved_view_id: "created-view" }),
      }),
    );
    expect(h.controller.getSnapshot().operation.kind).toBe("confirmed");
    expect(h.onSelect).not.toHaveBeenCalled();
    expect(screen.queryByRole("dialog")).toBeNull();
    open("cartulary.view.hosts.v1");
    expect(button("Open saved view")).toBeTruthy();
    h.controller.dispose();
  });
  it("keeps write confirmation local when resource refresh fails", async () => {
    const h = await setup();
    open();
    vi.mocked(h.port.getResource).mockResolvedValue({
      kind: "rejected",
      failure: { kind: "transport", message: "List offline" },
    });
    fireEvent.click(button("Save current configuration as new view"));
    await waitFor(() =>
      expect(screen.getByText(/Your change is saved/)).toBeTruthy(),
    );
    expect(h.controller.getSnapshot().operation.kind).toBe("confirmed");
    expect(button("Refresh saved view for review")).toBeTruthy();
    h.controller.dispose();
  });
  it("requires explicit duplicate-risk confirmation before a new uncertain create attempt", async () => {
    const h = await setup({
      create: vi
        .fn<WorkbookSavedViewPort["create"]>()
        .mockResolvedValueOnce({
          kind: "uncertain",
          failure: { kind: "transport", message: "Response lost" },
        })
        .mockResolvedValueOnce({
          kind: "accepted",
          value: savedViewTestResource({ saved_view_id: "new-attempt" }),
        }),
    });
    open();
    fireEvent.click(button("Save current configuration as new view"));
    await waitFor(() =>
      expect(h.controller.getSnapshot().operation.kind).toBe("uncertain"),
    );
    expect(h.controller.getSnapshot().operation.kind).toBe("uncertain");
    expect(
      screen.queryByRole("button", {
        name: "Apply your changes to the current saved view",
      }),
    ).toBeNull();
    expect((button("Create it again") as HTMLButtonElement).disabled).toBe(
      true,
    );
    expect(h.port.create).toHaveBeenCalledOnce();
    fireEvent.keyDown(screen.getByLabelText("Saved view name"), {
      key: "Escape",
    });
    open();
    expect(
      screen.getByText(/even if its name or configuration matches/),
    ).toBeTruthy();
    fireEvent.click(
      screen.getByRole("checkbox", { name: /may make a duplicate/ }),
    );
    fireEvent.click(button("Create it again"));
    await waitFor(() => expect(h.port.create).toHaveBeenCalledTimes(2));
    expect(h.onSelect).not.toHaveBeenCalled();
    h.controller.dispose();
  });
  it("shows submitted and observed conflict configuration and waits for explicit review", async () => {
    const h = await setup({
      patch: vi
        .fn<WorkbookSavedViewPort["patch"]>()
        .mockResolvedValueOnce({
          kind: "rejected",
          failure: {
            kind: "conflict",
            publicCode: "saved_view_version_conflict",
            message: "Changed",
            conflict: {
              savedViewId: saved.saved_view_id,
              baseVersion: 1,
              currentVersion: 2,
            },
          },
        })
        .mockResolvedValueOnce({
          kind: "accepted",
          value: savedViewTestResource({
            display_name: "My draft",
            saved_view_version: 3,
            updated_at: "2026-08-01T00:02:00Z",
          }),
        }),
    });
    open();
    vi.mocked(h.port.getResource).mockResolvedValue({
      kind: "accepted",
      value: savedViewTestResource({
        display_name: "Their edit",
        saved_view_version: 2,
        updated_at: "2026-08-01T00:01:00Z",
      }),
    });
    fireEvent.change(screen.getByLabelText("Saved view name"), {
      target: { value: "My draft" },
    });
    fireEvent.click(button("Update selected view"));
    await waitFor(() =>
      expect(
        screen
          .getByRole("region", { name: "Saved-view operation" })
          .querySelector('[data-saved-view-version="2"]'),
      ).not.toBeNull(),
    );
    const conflict = screen.getByRole("region", {
      name: "Saved-view operation",
    });
    expect(conflict.dataset.conflictBaseVersion).toBe("1");
    expect(conflict.dataset.conflictCurrentVersion).toBe("2");
    expect(screen.getByLabelText("Saved view name")).toHaveProperty(
      "value",
      "My draft",
    );
    expect(h.port.patch).toHaveBeenCalledOnce();
    fireEvent.click(button("Apply your changes to the current saved view"));
    await waitFor(() => expect(h.port.patch).toHaveBeenCalledTimes(2));
    expect(vi.mocked(h.port.patch).mock.calls[1]?.[0]).toMatchObject({
      base: { saved_view_version: 2 },
      changes: { displayName: "My draft" },
    });
    h.controller.dispose();
  });
  it("associates name validation and permits editing an invalid generated copy name", async () => {
    const h = await setup({}, [
      savedViewTestResource({ display_name: "A".repeat(256) }),
    ]);
    open();
    fireEvent.click(button("Duplicate selected view"));
    expect(
      screen
        .getByLabelText("Name to save for this saved view")
        .getAttribute("aria-invalid"),
    ).toBe("true");
    expect(
      screen.getByLabelText("Name to save for this saved view"),
    ).toHaveProperty("value", `${"A".repeat(256)} Copy`);
    fireEvent.change(
      screen.getByLabelText("Name to save for this saved view"),
      { target: { value: "Short copy" } },
    );
    fireEvent.keyDown(
      screen.getByLabelText("Name to save for this saved view"),
      { key: "Escape" },
    );
    open();
    expect(
      screen.getByLabelText("Name to save for this saved view"),
    ).toHaveProperty("value", "Short copy");
    fireEvent.click(button("Save the configuration you sent as a new view"));
    await waitFor(() => expect(h.port.create).toHaveBeenCalledOnce());
    expect(
      vi.mocked(h.port.create).mock.calls[0]?.[0].definition.displayName,
    ).toBe("Short copy");
    h.controller.dispose();
  });
  it("preserves system immutability and rechecks permission changes", async () => {
    const h = await setup({}, [
      savedViewTestResource({ scope: "system", owner_user_id: null }),
    ]);
    open();
    expect((button("Update selected view") as HTMLButtonElement).disabled).toBe(
      true,
    );
    expect((button("Delete selected view") as HTMLButtonElement).disabled).toBe(
      true,
    );
    expect(
      (button("Duplicate selected view") as HTMLButtonElement).disabled,
    ).toBe(false);
    act(() =>
      h.controller.setAuthority({ ...savedViewTestAuthority, role: "viewer" }),
    );
    expect((button("Update selected view") as HTMLButtonElement).disabled).toBe(
      true,
    );
    h.controller.dispose();
  });
  it("falls back only after an unavailable addressed resource and current access classification", async () => {
    const h = await setup();
    const onBase = vi.fn();
    h.rerender(
      <Harness
        controller={h.controller}
        selectedId="deleted-view"
        onBase={onBase}
      />,
    );
    await waitFor(() => expect(onBase).toHaveBeenCalledWith(surface));
    expect(screen.getByTestId(savedViewStatusTestId(surface))).toHaveProperty(
      "textContent",
      expect.stringContaining("no longer available"),
    );
    expect(h.port.listPage).not.toHaveBeenCalled();
    h.controller.dispose();
  });
  it("browses without applying configuration and restores trigger focus on Escape", async () => {
    const replacement = savedViewTestResource({
      saved_view_id: "replacement-view",
      display_name: "Replacement view",
    });
    const listPage = vi
      .fn<WorkbookSavedViewPort["listPage"]>()
      .mockResolvedValueOnce({
        kind: "accepted",
        value: { savedViews: [saved, replacement], nextCursor: null },
      })
      .mockResolvedValueOnce({
        kind: "accepted",
        value: { savedViews: [replacement, saved], nextCursor: null },
      })
      .mockResolvedValueOnce({
        kind: "accepted",
        value: { savedViews: [saved], nextCursor: null },
      })
      .mockResolvedValueOnce({
        kind: "accepted",
        value: { savedViews: [saved], nextCursor: null },
      })
      .mockResolvedValueOnce({
        kind: "accepted",
        value: { savedViews: [], nextCursor: null },
      });
    const h = await setup({ listPage }, [saved, replacement]);
    expect(h.port.listPage).not.toHaveBeenCalled();
    const trigger = button("Saved view");
    fireEvent.click(trigger);
    await waitFor(() =>
      expect(
        screen.getByRole("option", { name: /Timeline view/ }),
      ).toBeTruthy(),
    );
    const base = screen.getByRole("option", { name: "Base surface" });
    fireEvent.keyDown(base, { key: "End" });
    expect(document.activeElement).toBe(
      screen.getByRole("option", { name: /Replacement view/ }),
    );
    await act(async () => h.controller.discovery.refresh());
    expect(document.activeElement).toBe(
      screen.getByRole("option", { name: /Replacement view/ }),
    );
    await act(async () => h.controller.discovery.refresh());
    expect(document.activeElement).toBe(
      screen.getByRole("option", { name: /Timeline view/ }),
    );
    expect(h.onSelect).not.toHaveBeenCalled();
    fireEvent.keyDown(document.activeElement as HTMLElement, { key: "Escape" });
    expect(screen.queryByRole("dialog", { name: "Saved views" })).toBeNull();
    expect(document.activeElement).toBe(trigger);
    expect(trigger.textContent).toContain(saved.display_name);
    fireEvent.click(trigger);
    await waitFor(() =>
      expect(
        screen.getByRole("option", { name: /Timeline view/ }),
      ).toBeTruthy(),
    );
    fireEvent.keyDown(screen.getByRole("option", { name: "Base surface" }), {
      key: "End",
    });
    expect(document.activeElement).toBe(
      screen.getByRole("option", { name: /Timeline view/ }),
    );
    trigger.focus();
    await act(async () => h.controller.discovery.refresh());
    expect(document.activeElement).toBe(trigger);
    expect(screen.getByRole("option", { name: "Base surface" })).toBeTruthy();
    expect(h.port.listPage).toHaveBeenCalledTimes(5);
    h.controller.dispose();
  });
  it("dispatches base and saved selections only through the required navigation capability", async () => {
    const h = await setup();
    const activate = vi.spyOn(h.controller, "activateResource");
    fireEvent.click(button("Saved view"));
    fireEvent.click(
      await screen.findByRole("option", { name: /Timeline view/ }),
    );
    expect(h.navigation.open).toHaveBeenLastCalledWith({
      sheetRef: { kind: "saved_view", id: saved.saved_view_id },
    });
    fireEvent.click(button("Saved view"));
    fireEvent.click(
      await screen.findByRole("option", { name: "Base surface" }),
    );
    expect(h.navigation.open).toHaveBeenLastCalledWith({
      sheetRef: { kind: "view_schema", id: surface },
    });
    expect(activate).not.toHaveBeenCalled();
    expect(h.onSelect).not.toHaveBeenCalled();
    h.controller.dispose();
  });
  it("leaves focus where a press on a blank place puts it when the page command settles unavailable", async () => {
    const lastPage =
      deferred<Awaited<ReturnType<WorkbookSavedViewPort["listPage"]>>>();
    const h = await setup({
      listPage: vi
        .fn<WorkbookSavedViewPort["listPage"]>()
        .mockResolvedValueOnce({
          kind: "accepted",
          value: { savedViews: [saved], nextCursor: "next" },
        })
        .mockReturnValueOnce(lastPage.promise),
    });
    fireEvent.click(button("Saved view"));
    await waitFor(() =>
      expect(button("Next")).not.toHaveProperty("disabled", true),
    );
    const next = button("Next");
    act(() => next.focus());
    fireEvent.click(next);
    expect(next.getAttribute("aria-busy")).toBe("true");
    act(() => next.blur());
    await act(async () =>
      lastPage.resolve({
        kind: "accepted",
        value: { savedViews: [saved], nextCursor: null },
      }),
    );
    await waitFor(() => expect(next).toHaveProperty("disabled", true));
    expect(screen.getByRole("dialog", { name: "Saved views" })).toBeTruthy();
    expect(document.activeElement).toBe(document.body);
    h.controller.dispose();
  });
  it("retains accepted choices through continuation failure with a local exact retry", async () => {
    const user = userEvent.setup();
    const nextRead =
      deferred<Awaited<ReturnType<WorkbookSavedViewPort["listPage"]>>>();
    const retryFailure =
      deferred<Awaited<ReturnType<WorkbookSavedViewPort["listPage"]>>>();
    const retrySuccess =
      deferred<Awaited<ReturnType<WorkbookSavedViewPort["listPage"]>>>();
    const externalRetry =
      deferred<Awaited<ReturnType<WorkbookSavedViewPort["listPage"]>>>();
    const h = await setup({
      listPage: vi
        .fn<WorkbookSavedViewPort["listPage"]>()
        .mockResolvedValueOnce({
          kind: "accepted",
          value: { savedViews: [saved], nextCursor: "next" },
        })
        .mockReturnValueOnce(nextRead.promise)
        .mockReturnValueOnce(retryFailure.promise)
        .mockReturnValueOnce(retrySuccess.promise)
        .mockResolvedValueOnce({
          kind: "accepted",
          value: { savedViews: [], nextCursor: null },
        })
        .mockResolvedValueOnce({
          kind: "rejected",
          failure: { kind: "transport", message: "Page offline" },
        })
        .mockReturnValueOnce(externalRetry.promise),
    });
    fireEvent.click(button("Saved view"));
    await waitFor(() =>
      expect(button("Next")).not.toHaveProperty("disabled", true),
    );
    const base = screen.getByRole("option", { name: "Base surface" });
    expect(document.activeElement).toBe(base);
    await user.tab();
    expect(document.activeElement).toBe(button("First"));
    await user.tab();
    const next = button("Next");
    expect(document.activeElement).toBe(next);
    await user.keyboard("{Enter}");
    await waitFor(() => expect(h.port.listPage).toHaveBeenCalledTimes(2));
    expect(next.isConnected).toBe(true);
    expect(document.activeElement).toBe(next);
    expect(next.getAttribute("aria-busy")).toBe("true");
    await user.keyboard("{Enter}");
    expect(h.port.listPage).toHaveBeenCalledTimes(2);
    await act(async () =>
      nextRead.resolve({
        kind: "rejected",
        failure: { kind: "transport", message: "Continuation offline" },
      }),
    );
    await waitFor(() => expect(button("Retry page")).toBeTruthy());
    expect(document.activeElement).toBe(next);
    expect(screen.getAllByText(/Continuation offline/)).toHaveLength(1);
    expect(screen.getByRole("option", { name: /Timeline view/ })).toBeTruthy();
    expect(button("Saved view").textContent).toContain(saved.display_name);
    expect(screen.getByText("Modified")).toBeTruthy();
    expect(base.isConnected).toBe(true);
    await user.tab();
    expect(document.activeElement).toBe(button("Refresh"));
    await user.tab();
    const retry = button("Retry page");
    expect(document.activeElement).toBe(retry);
    await user.keyboard("{Enter}");
    await waitFor(() => expect(h.port.listPage).toHaveBeenCalledTimes(3));
    expect(retry.isConnected).toBe(true);
    expect(document.activeElement).toBe(retry);
    expect(retry.getAttribute("aria-busy")).toBe("true");
    await user.keyboard("{Enter}");
    expect(h.port.listPage).toHaveBeenCalledTimes(3);
    await act(async () =>
      retryFailure.resolve({
        kind: "rejected",
        failure: { kind: "transport", message: "Still offline" },
      }),
    );
    expect(document.activeElement).toBe(retry);
    await user.keyboard("{Enter}");
    await waitFor(() => expect(h.port.listPage).toHaveBeenCalledTimes(4));
    expect(document.activeElement).toBe(retry);
    await act(async () =>
      retrySuccess.resolve({
        kind: "accepted",
        value: {
          savedViews: [
            {
              ...saved,
              saved_view_id: "next-view",
              display_name: "Next view",
            },
          ],
          nextCursor: null,
        },
      }),
    );
    await waitFor(() =>
      expect(screen.getByRole("option", { name: /Next view/ })).toBeTruthy(),
    );
    expect(document.activeElement).toBe(
      screen.getByRole("option", { name: /Next view/ }),
    );
    expect(h.port.listPage).toHaveBeenLastCalledWith(
      expect.objectContaining({
        cursorToken: "next",
        limit: 50,
        viewSchemaId: surface,
      }),
    );
    expect(h.onSelect).not.toHaveBeenCalled();
    await act(async () => h.controller.discovery.refresh());
    expect(document.activeElement).toBe(base);
    expect(screen.getByText(/No saved views for this surface/)).toBeTruthy();
    expect((button("Next") as HTMLButtonElement).disabled).toBe(true);
    expect(button("Saved view").textContent).toContain(saved.display_name);
    expect(screen.getByText("Modified")).toBeTruthy();
    await user.tab();
    expect(document.activeElement).toBe(button("First"));
    await user.keyboard("{Enter}");
    await waitFor(() => expect(button("Retry page")).toBeTruthy());
    await user.tab();
    expect(document.activeElement).toBe(button("Refresh"));
    await user.tab();
    expect(document.activeElement).toBe(button("Retry page"));
    await user.keyboard("{Enter}");
    await waitFor(() => expect(h.port.listPage).toHaveBeenCalledTimes(7));
    const trigger = button("Saved view");
    trigger.focus();
    await act(async () =>
      externalRetry.resolve({
        kind: "accepted",
        value: { savedViews: [], nextCursor: null },
      }),
    );
    expect(document.activeElement).toBe(trigger);
    expect(screen.queryByRole("button", { name: "Retry page" })).toBeNull();
    h.controller.dispose();
  });
});
