import {
  listViewContracts,
  requireViewContract,
} from "@cartulary/view-contracts";
import {
  act,
  cleanup,
  fireEvent,
  render,
  renderHook,
  screen,
  waitFor,
  within,
} from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { afterEach, expect, it, vi } from "vitest";
import { PartyLinkControls } from "./PartyLinkControls";
import {
  type PartyLinkReadPort,
  partyChanges,
  partyPairs,
  partyState,
  partyViewId,
  supportedPartyPairs,
} from "./partyLinkModel";
import { usePartyCandidates } from "./usePartyCandidates";

afterEach(cleanup);
const reader: PartyLinkReadPort = {
  page: async () => ({ rows: [], hasMore: false, nextCursor: null }),
  source: vi.fn(),
};
// Core 04 AC-623: the party-pair keys are emitted for their own pairs on
// Evidence and Task Requests, and Parties emits none.
it("Parties emits no party-pair key, and each surface emits exactly the keys of its own pairs", () => {
  const pairKeys = new Set<string>(partyPairs.map((pair) => pair.binding));
  for (const contract of listViewContracts()) {
    const emitted = contract.inspectorConfig.featureGroups
      .map((group) => group.featureGroupKey)
      .filter((key) => pairKeys.has(key))
      .sort();
    const own = partyPairs
      .filter((pair) => pair.viewSchemaId === contract.viewSchemaId)
      .map((pair) => pair.binding as string)
      .sort();
    expect(emitted, contract.viewSchemaId).toEqual(own);
  }
  expect(supportedPartyPairs(requireViewContract(partyViewId))).toEqual([]);
});

it("Party controls preserve all pair states and submit only the selected independent clear", async () => {
  for (const pair of partyPairs) {
    expect(
      supportedPartyPairs(requireViewContract(pair.viewSchemaId)),
    ).toContainEqual(pair);
    for (const text of ["", "Original source wording"])
      for (const reference of ["", "party-id"]) {
        const row = {
          record_id: "source",
          row_version: 1,
          cells: {
            [pair.textFieldKey]: { value: text || null },
            [pair.refFieldKey]: { value: reference || null },
          },
        };
        const patch = vi.fn();
        const create = vi.fn();
        const { unmount } = render(
          <PartyLinkControls
            pair={pair}
            row={row}
            reader={reader}
            scopeKey="source"
            disabled={false}
            onCreate={create}
            onPatch={patch}
          />,
        );
        expect(screen.getByText(partyState(row, pair))).toBeTruthy();
        await waitFor(() =>
          expect(screen.getByText("No eligible Parties found.")).toBeTruthy(),
        );
        fireEvent.click(
          screen.getByRole("button", { name: "Clear party link" }),
        );
        expect(patch.mock.calls).toEqual(reference ? [["clear_link"]] : []);
        expect(create).not.toHaveBeenCalled();
        expect(partyChanges(pair, "clear_link")).toEqual([
          { field_key: pair.refFieldKey, value: null },
        ]);
        expect(partyChanges(pair, "clear_text")).toEqual([
          { field_key: pair.textFieldKey, value: null },
        ]);
        expect(partyChanges(pair, "clear_both")).toEqual([
          { field_key: pair.textFieldKey, value: null },
          { field_key: pair.refFieldKey, value: null },
        ]);
        expect(row.cells[pair.textFieldKey]?.value).toBe(text || null);
        unmount();
      }
  }
});
// Core 04 AC-623: `Clear both` requires explicit confirmation; the other
// modes stay one-step.
it("Party Clear both asks for confirmation, Cancel restores its trigger, and Confirm sends one clear of both fields", async () => {
  const user = userEvent.setup();
  for (const pair of partyPairs) {
    const patch = vi.fn();
    const row = {
      record_id: "source",
      row_version: 1,
      cells: {
        [pair.textFieldKey]: { value: "Original source wording" },
        [pair.refFieldKey]: { value: "party-id" },
      },
    };
    const controls = (disabled: boolean) => (
      <PartyLinkControls
        pair={pair}
        row={row}
        reader={reader}
        scopeKey="source"
        disabled={disabled}
        onCreate={vi.fn()}
        onPatch={patch}
      />
    );
    const view = render(controls(false));
    await waitFor(() =>
      expect(screen.getByText("No eligible Parties found.")).toBeTruthy(),
    );
    const trigger = screen.getByRole("button", { name: "Clear both" });
    const confirmation = () =>
      screen.getByRole("alertdialog", { name: "Clear both confirmation" });

    trigger.focus();
    await user.keyboard("{Enter}");
    expect(patch).not.toHaveBeenCalled();
    expect(confirmation().querySelector("p")?.textContent).toBe(
      `Clear both ${pair.label} Party source wording and link?`,
    );
    const cancel = within(confirmation()).getByRole("button", {
      name: "Cancel",
    });
    expect(document.activeElement).toBe(cancel);
    await user.click(cancel);
    expect(screen.queryByRole("alertdialog")).toBeNull();
    expect(document.activeElement).toBe(trigger);

    await user.keyboard("{Enter}");
    await user.keyboard("{Escape}");
    expect(screen.queryByRole("alertdialog")).toBeNull();
    expect(document.activeElement).toBe(trigger);
    expect(patch).not.toHaveBeenCalled();

    await user.click(trigger);
    view.rerender(controls(true));
    expect(
      within(confirmation()).getByRole("button", {
        name: "Confirm clear both",
      }),
    ).toHaveProperty("disabled", true);
    expect(
      within(confirmation()).getByRole("button", { name: "Cancel" }),
    ).toHaveProperty("disabled", false);
    view.rerender(controls(false));
    const confirm = within(confirmation()).getByRole("button", {
      name: "Confirm clear both",
    });
    fireEvent.click(confirm);
    fireEvent.click(confirm);
    expect(patch.mock.calls).toEqual([["clear_both"]]);
    expect(partyChanges(pair, "clear_both")).toEqual([
      { field_key: pair.textFieldKey, value: null },
      { field_key: pair.refFieldKey, value: null },
    ]);
    expect(screen.queryByRole("alertdialog")).toBeNull();
    expect(document.activeElement).toBe(trigger);

    patch.mockClear();
    fireEvent.click(screen.getByRole("button", { name: "Clear party link" }));
    fireEvent.click(screen.getByRole("button", { name: "Clear party text" }));
    expect(patch.mock.calls).toEqual([["clear_link"], ["clear_text"]]);
    expect(screen.queryByRole("alertdialog")).toBeNull();
    view.unmount();
  }
});
it("Party creation requires deliberate kind and opt-in editable email with optional details", async () => {
  const pair = partyPairs[0],
    create = vi.fn();
  render(
    <PartyLinkControls
      pair={pair}
      row={{
        record_id: "source",
        row_version: 1,
        cells: { [pair.textFieldKey]: { value: "Ops <ops@example.test>" } },
      }}
      reader={reader}
      scopeKey="source"
      disabled={false}
      onCreate={create}
      onPatch={vi.fn()}
    />,
  );
  fireEvent.click(
    screen.getByRole("button", { name: "Create party from text" }),
  );
  expect(
    (
      screen.getByRole("button", {
        name: "Save Party and link",
      }) as HTMLButtonElement
    ).disabled,
  ).toBe(true);
  expect(
    (
      screen.getByRole("textbox", {
        name: "Display Name value",
      }) as HTMLInputElement
    ).value,
  ).toBe("Ops <ops@example.test>");
  fireEvent.change(screen.getByRole("combobox", { name: "Kind value" }), {
    target: { value: "team" },
  });
  fireEvent.click(screen.getByRole("button", { name: "Save Party and link" }));
  expect(create.mock.calls[0]?.[0]).toMatchObject({
    "party.party_kind": "team",
    "party.primary_email": "",
  });
  fireEvent.click(screen.getByRole("checkbox", { name: /Include email/ }));
  fireEvent.change(screen.getByRole("textbox", { name: "Email value" }), {
    target: { value: "reviewed@example.test" },
  });
  fireEvent.click(screen.getByRole("button", { name: "Save Party and link" }));
  expect(create.mock.calls[1]?.[0]["party.primary_email"]).toBe(
    "reviewed@example.test",
  );
  expect(screen.getByText("Optional Party details")).toBeTruthy();
});
it("Party candidate paging retains earlier rows after failure and retries the same missing page", async () => {
  const page = vi
    .fn<PartyLinkReadPort["page"]>()
    .mockResolvedValueOnce({
      rows: [{ record_id: "first", row_version: 1, cells: {} }],
      nextCursor: "next",
      hasMore: true,
    })
    .mockRejectedValueOnce(new Error("network"))
    .mockResolvedValueOnce({
      rows: [{ record_id: "second", row_version: 1, cells: {} }],
      nextCursor: null,
      hasMore: false,
    });
  const port = { ...reader, page };
  const { result } = renderHook(() => usePartyCandidates(port, "origin"));
  await waitFor(() => expect(result.current.phase).toBe("ready"));
  await act(() => result.current.loadMore());
  expect(result.current.phase).toBe("failed");
  expect(result.current.rows.map((row) => row.record_id)).toEqual(["first"]);
  await act(() => result.current.retry());
  expect(page.mock.calls.map((call) => call[0])).toEqual([
    null,
    "next",
    "next",
  ]);
  expect(result.current.rows.map((row) => row.record_id)).toEqual([
    "first",
    "second",
  ]);
});

it("Party review Escape restores its trigger and cyclic paging remains stale until reload", async () => {
  const pair = partyPairs[0];
  const mounted = render(
    <PartyLinkControls
      pair={pair}
      row={{
        record_id: "source",
        row_version: 1,
        cells: { [pair.textFieldKey]: { value: "Source" } },
      }}
      reader={reader}
      scopeKey="source"
      disabled={false}
      onCreate={vi.fn()}
      onPatch={vi.fn()}
    />,
  );
  const trigger = screen.getByRole("button", {
    name: "Create party from text",
  });
  fireEvent.click(trigger);
  expect(document.activeElement).toBe(
    screen.getByRole("textbox", { name: "Display Name value" }),
  );
  fireEvent.keyDown(
    screen.getByRole("textbox", { name: "Display Name value" }),
    { key: "Escape" },
  );
  expect(
    screen.queryByRole("form", { name: "Review Party creation" }),
  ).toBeNull();
  expect(document.activeElement).toBe(trigger);
  mounted.unmount();
  const page = vi
    .fn<PartyLinkReadPort["page"]>()
    .mockResolvedValueOnce({
      rows: [{ record_id: "first", row_version: 1, cells: {} }],
      nextCursor: "repeat",
      hasMore: true,
    })
    .mockResolvedValueOnce({ rows: [], nextCursor: "repeat", hasMore: true })
    .mockResolvedValueOnce({ rows: [], nextCursor: null, hasMore: false });
  const port = { ...reader, page };
  const { result } = renderHook(() => usePartyCandidates(port, "origin"));
  await waitFor(() => expect(result.current.phase).toBe("ready"));
  await act(() => result.current.loadMore());
  expect(result.current.phase).toBe("failed");
  expect(result.current.rows).toHaveLength(1);
  await act(() => result.current.reload());
  expect(result.current.phase).toBe("ready");
  expect(result.current.rows).toEqual([]);
});

it("Party socket invalidation retains loaded candidates as stale until an authorized reload", async () => {
  const page = vi
    .fn<PartyLinkReadPort["page"]>()
    .mockResolvedValueOnce({
      rows: [{ record_id: "first", row_version: 1, cells: {} }],
      nextCursor: null,
      hasMore: false,
    })
    .mockRejectedValueOnce(new Error("read failed"))
    .mockResolvedValueOnce({ rows: [], nextCursor: null, hasMore: false });
  const port = { ...reader, page };
  const { result, rerender } = renderHook(
    ({ revision }) => usePartyCandidates(port, "origin", revision),
    { initialProps: { revision: 0 } },
  );
  await waitFor(() => expect(result.current.phase).toBe("ready"));
  rerender({ revision: 1 });
  await waitFor(() => expect(result.current.phase).toBe("failed"));
  expect(result.current.rows.map((row) => row.record_id)).toEqual(["first"]);
  await act(() => result.current.reload());
  expect(result.current.rows).toEqual([]);
  expect(result.current.phase).toBe("ready");

  const currentPage = {
    rows: [{ record_id: "first", row_version: 2, cells: {} }],
    nextCursor: null,
    hasMore: false,
  };
  const currentReader = {
    ...reader,
    page: vi.fn().mockResolvedValue(currentPage),
  };
  const controls = (revision: number) => (
    <PartyLinkControls
      pair={partyPairs[0]}
      row={{ record_id: "origin", row_version: 1, cells: {} }}
      reader={currentReader}
      scopeKey="origin"
      candidateRevision={revision}
      disabled={false}
      onCreate={vi.fn()}
      onPatch={vi.fn()}
    />
  );
  const panel = render(controls(0));
  await waitFor(() =>
    expect(
      screen.getByRole("group", { name: "Existing party" }),
    ).toHaveProperty("disabled", false),
  );
  fireEvent.click(screen.getByRole("radio", { name: "first (first)" }));
  expect(
    screen.getByRole("button", { name: "Link existing party" }),
  ).toHaveProperty("disabled", false);
  panel.rerender(controls(1));
  await waitFor(() => expect(currentReader.page).toHaveBeenCalledTimes(2));
  await waitFor(() =>
    expect(
      screen.getByRole("group", { name: "Existing party" }),
    ).toHaveProperty("disabled", false),
  );
  expect(screen.queryByRole("radio", { checked: true })).toBeNull();
  expect(
    screen.getByRole("button", { name: "Link existing party" }),
  ).toHaveProperty("disabled", true);
});

it("equal-label Party target selection waits for explicit Link and preserves source wording", async () => {
  const pair = partyPairs[0];
  const patch = vi.fn(),
    create = vi.fn();
  const page = vi.fn(async () => ({
    rows: ["a", "b"].map((record_id) => ({
      record_id,
      row_version: 1,
      cells: { "party.display_name": { value: "Response coordination team" } },
    })),
    hasMore: false,
    nextCursor: null,
  }));
  const row = {
    record_id: "source",
    row_version: 4,
    cells: { [pair.textFieldKey]: { value: "Original source wording" } },
  };
  render(
    <PartyLinkControls
      pair={pair}
      row={row}
      reader={{ ...reader, page }}
      scopeKey="source"
      disabled={false}
      onCreate={create}
      onPatch={patch}
    />,
  );
  await screen.findByRole("radio", { name: "Response coordination team (a)" });
  const user = userEvent.setup();
  const a = screen.getByRole("radio", {
    name: "Response coordination team (a)",
  });
  a.focus();
  await user.keyboard(" ");
  await user.keyboard("{ArrowDown}");
  expect(
    screen.getByRole("radio", { name: "Response coordination team (b)" }),
  ).toHaveProperty("checked", true);
  const clear = screen.getByRole("button", { name: "Clear selected party" });
  clear.focus();
  await user.keyboard(" ");
  expect(document.activeElement).toBe(a);
  expect(patch).not.toHaveBeenCalled();
  await user.click(
    screen.getByRole("radio", { name: "Response coordination team (b)" }),
  );
  expect(screen.getAllByText("b")).toHaveLength(2);
  expect(patch).not.toHaveBeenCalled();
  expect(create).not.toHaveBeenCalled();
  expect(page).toHaveBeenCalledTimes(1);
  fireEvent.click(screen.getByRole("button", { name: "Link existing party" }));
  expect(patch).toHaveBeenCalledWith("link", "b");
  expect(row.cells[pair.textFieldKey]?.value).toBe("Original source wording");
});
