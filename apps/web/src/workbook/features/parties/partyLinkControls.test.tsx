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
  offeredPartyModes,
  type PartyLinkReadPort,
  partyChanges,
  partyModes,
  partyPairs,
  partyState,
  partyViewId,
  supportedPartyPairs,
} from "./partyLinkModel";
import { usePartyCandidates } from "./usePartyCandidates";
import { usePartyControlFocusHandoff } from "./usePartyControlFocus";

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

const modeNames = {
  create_from_text: "Create party from text",
  link_existing: "Link existing party",
  clear_link: "Clear party link",
  clear_text: "Clear party text",
  clear_both: "Clear both",
} as const;
const renderedModeNames = () =>
  partyModes
    .map((mode) => modeNames[mode])
    .filter((name) => screen.queryByRole("button", { name }) !== null);

// Core 03: a mode is offered only when the pair's current values make it
// meaningful; Design: a meaningless mode is absent, not disabled.
it("Party controls render only the meaningful modes of each pair state and submit only the selected independent clear", async () => {
  expect(offeredPartyModes({ text: "", reference: "" })).toEqual([
    "link_existing",
  ]);
  expect(offeredPartyModes({ text: "wording", reference: "" })).toEqual([
    "create_from_text",
    "link_existing",
    "clear_text",
    "clear_both",
  ]);
  expect(offeredPartyModes({ text: "", reference: "party-id" })).toEqual([
    "link_existing",
    "clear_link",
    "clear_both",
  ]);
  expect(offeredPartyModes({ text: "wording", reference: "party-id" })).toEqual(
    partyModes,
  );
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
        const offered = offeredPartyModes({ text, reference });
        expect(renderedModeNames()).toEqual(
          offered.map((mode) => modeNames[mode]),
        );
        for (const mode of offered)
          expect(
            screen.getByRole("button", { name: modeNames[mode] }),
          ).toHaveProperty("disabled", mode === "link_existing");
        if (reference)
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
function RemountHarness({
  text,
  reference,
  version,
  disabled = false,
  context = "source:Collector",
  parties = reader,
  onCreate = vi.fn(),
  onPatch,
}: {
  text: string;
  reference: string;
  version: number;
  disabled?: boolean;
  context?: string;
  parties?: PartyLinkReadPort;
  onCreate?: (draft: Readonly<Record<string, string>>) => void;
  onPatch: (action: string, target?: string) => void;
}) {
  const pair = partyPairs[0];
  const handoff = usePartyControlFocusHandoff(context);
  // Like PartyLinkPanel, each row revision remounts the controls below a
  // control that survives it.
  return (
    <>
      <input aria-label="Party link field" />
      <PartyLinkControls
        key={version}
        pair={pair}
        row={{
          record_id: "source",
          row_version: version,
          cells: {
            [pair.textFieldKey]: { value: text || null },
            [pair.refFieldKey]: { value: reference || null },
          },
        }}
        reader={parties}
        scopeKey={`source:${version}`}
        disabled={disabled}
        onCreate={onCreate}
        onPatch={onPatch}
        focusHandoff={handoff}
      />
    </>
  );
}
it("Party mode removed by its own clear hands focus to the nearest surviving mode, and newer interaction keeps focus", async () => {
  const patch = vi.fn();
  const user = userEvent.setup();
  const filter = () =>
    screen.getByRole("textbox", { name: "Filter loaded Parties" });
  const view = render(
    <RemountHarness
      text="Wording"
      reference="party-id"
      version={1}
      onPatch={patch}
    />,
  );
  await screen.findByText("No eligible Parties found.");

  // A pending patch only disables the offered mode. The accepted revision
  // remounts the controls without it while they are still unavailable; focus
  // waits for them and then reaches the next mode.
  await user.click(screen.getByRole("button", { name: "Clear party link" }));
  expect(patch).toHaveBeenLastCalledWith("clear_link");
  view.rerender(
    <RemountHarness
      text="Wording"
      reference="party-id"
      version={1}
      disabled
      onPatch={patch}
    />,
  );
  expect(
    screen
      .getByRole("button", { name: "Clear party link" })
      .getAttribute("aria-disabled"),
  ).toBe("true");
  view.rerender(
    <RemountHarness
      text="Wording"
      reference=""
      version={2}
      disabled
      onPatch={patch}
    />,
  );
  expect(screen.queryByRole("button", { name: "Clear party link" })).toBeNull();
  expect(document.activeElement).toBe(document.body);
  view.rerender(
    <RemountHarness text="Wording" reference="" version={2} onPatch={patch} />,
  );
  expect(document.activeElement).toBe(
    screen.getByRole("button", { name: "Clear party text" }),
  );

  // Confirm returns focus to Clear both before it clears; with every value
  // cleared and no staged Party, focus then reaches the filter.
  await user.click(screen.getByRole("button", { name: "Clear both" }));
  expect(patch).toHaveBeenLastCalledWith("clear_link");
  await user.click(screen.getByRole("button", { name: "Confirm clear both" }));
  expect(patch).toHaveBeenLastCalledWith("clear_both");
  expect(document.activeElement).toBe(
    screen.getByRole("button", { name: "Clear both" }),
  );
  view.rerender(
    <RemountHarness text="" reference="" version={3} onPatch={patch} />,
  );
  expect(renderedModeNames()).toEqual(["Link existing party"]);
  expect(document.activeElement).toBe(filter());

  // A newer interaction retires the intention; removal then moves nothing.
  view.rerender(
    <RemountHarness
      text="Wording"
      reference="party-id"
      version={4}
      onPatch={patch}
    />,
  );
  await user.click(screen.getByRole("button", { name: "Clear party text" }));
  expect(patch).toHaveBeenLastCalledWith("clear_text");
  const outside = screen.getByRole("textbox", { name: "Party link field" });
  await user.click(outside);
  view.rerender(
    <RemountHarness text="" reference="party-id" version={5} onPatch={patch} />,
  );
  expect(document.activeElement).toBe(outside);

  // Another record, pair or authority context discards the intention.
  await user.click(screen.getByRole("button", { name: "Clear party link" }));
  expect(patch).toHaveBeenLastCalledWith("clear_link");
  view.rerender(
    <RemountHarness
      text=""
      reference=""
      version={6}
      context="other:Collector"
      onPatch={patch}
    />,
  );
  expect(document.activeElement).toBe(document.body);

  // A background change alone never moves focus.
  view.rerender(
    <RemountHarness text="" reference="party-id" version={7} onPatch={patch} />,
  );
  screen.getByRole("button", { name: "Clear party link" }).focus();
  view.rerender(
    <RemountHarness text="" reference="" version={8} onPatch={patch} />,
  );
  expect(document.activeElement).toBe(document.body);
});
const twoParties: PartyLinkReadPort = {
  ...reader,
  page: async () => ({
    rows: [
      ["party-1", "Requester Party"],
      ["party-2", "Response team"],
    ].map(([record_id, name]) => ({
      record_id: record_id as string,
      row_version: 1,
      cells: { "party.display_name": { value: name } },
    })),
    hasMore: false,
    nextCursor: null,
  }),
};
const loadedParties = () => screen.findByText("2 Parties loaded.");
const partyRadio = (name: string) =>
  screen.getByRole("radio", { name }) as HTMLInputElement;
// Design: passive row updates keep focus on its control and never move it
// away from newer work; the keyed remount is presentation, not a transition.
it("Party controls keep focus on the equivalent control across each row-revision remount and never take it from elsewhere", async () => {
  const patch = vi.fn();
  const user = userEvent.setup();
  const filter = () =>
    screen.getByRole("textbox", { name: "Filter loaded Parties" });
  const revision = (version: number, disabled = false) => (
    <RemountHarness
      text="Wording"
      reference="party-1"
      version={version}
      disabled={disabled}
      parties={twoParties}
      onPatch={patch}
    />
  );
  const view = render(revision(1));
  await loadedParties();

  // The filter keeps focus across a background revision.
  const firstFilter = filter();
  await user.click(firstFilter);
  await user.keyboard("Resp");
  view.rerender(revision(2));
  expect(filter()).not.toBe(firstFilter);
  expect(document.activeElement).toBe(filter());
  await loadedParties();

  // A staged candidate waits for the reloaded list; the remount resets only
  // the staged selection.
  await user.click(partyRadio("Response team (party-2)"));
  view.rerender(revision(3));
  expect(document.activeElement).toBe(document.body);
  await waitFor(() =>
    expect(document.activeElement).toBe(partyRadio("Response team (party-2)")),
  );
  expect(partyRadio("Response team (party-2)").checked).toBe(false);

  // The staged target's own control returns to the first enabled candidate.
  await user.click(partyRadio("Response team (party-2)"));
  screen.getByRole("button", { name: "Clear selected party" }).focus();
  view.rerender(revision(4));
  await waitFor(() =>
    expect(document.activeElement).toBe(
      partyRadio("Requester Party (party-1)"),
    ),
  );

  // A mode waits while the remounted controls are transiently unavailable.
  screen.getByRole("button", { name: "Clear party text" }).focus();
  view.rerender(revision(5, true));
  expect(document.activeElement).toBe(document.body);
  view.rerender(revision(5));
  expect(document.activeElement).toBe(
    screen.getByRole("button", { name: "Clear party text" }),
  );
  await loadedParties();

  // Reload Parties waits for the candidate read it is disabled during.
  screen.getByRole("button", { name: "Reload Parties" }).focus();
  view.rerender(revision(6));
  await waitFor(() =>
    expect(document.activeElement).toBe(
      screen.getByRole("button", { name: "Reload Parties" }),
    ),
  );

  // A dropped review or confirmation returns focus to the mode that opened it.
  await user.click(
    screen.getByRole("button", { name: "Create party from text" }),
  );
  expect(document.activeElement).toBe(
    screen.getByRole("textbox", { name: "Display Name value" }),
  );
  view.rerender(revision(7));
  expect(
    screen.queryByRole("form", { name: "Review Party creation" }),
  ).toBeNull();
  expect(document.activeElement).toBe(
    screen.getByRole("button", { name: "Create party from text" }),
  );
  await user.click(screen.getByRole("button", { name: "Clear both" }));
  expect(document.activeElement).toBe(
    screen.getByRole("button", { name: "Cancel" }),
  );
  view.rerender(revision(8));
  expect(screen.queryByRole("alertdialog")).toBeNull();
  expect(document.activeElement).toBe(
    screen.getByRole("button", { name: "Clear both" }),
  );
  await loadedParties();

  // Focus elsewhere at the revision stays there.
  const outside = screen.getByRole("textbox", { name: "Party link field" });
  await user.click(filter());
  await user.click(outside);
  view.rerender(revision(9));
  expect(document.activeElement).toBe(outside);
  await loadedParties();

  // Newer interaction while a claim waits retires it.
  await user.click(partyRadio("Requester Party (party-1)"));
  view.rerender(revision(10));
  await user.click(outside);
  await loadedParties();
  expect(document.activeElement).toBe(outside);
  expect(patch).not.toHaveBeenCalled();
});
it("Party Link existing and Save Party and link return focus after their accepted revision", async () => {
  const patch = vi.fn(),
    create = vi.fn();
  const user = userEvent.setup();
  const revision = (version: number, reference: string, disabled = false) => (
    <RemountHarness
      text="Wording"
      reference={reference}
      version={version}
      disabled={disabled}
      parties={twoParties}
      onCreate={create}
      onPatch={patch}
    />
  );
  const view = render(revision(1, ""));
  await loadedParties();

  // Link existing stays offered but has no staged target after the link, so
  // focus waits for the reloaded candidates and reaches the first of them.
  // The pending patch leaves the pressed control unavailable and holding
  // focus. The accepted revision remounts the controls, so only the
  // submission then carries focus.
  const holdsFocus = (control: HTMLButtonElement) => {
    expect(document.activeElement).toBe(control);
    expect(control.disabled).toBe(false);
    expect(control.getAttribute("aria-disabled")).toBe("true");
  };
  await user.click(partyRadio("Response team (party-2)"));
  const link = screen.getByRole("button", {
    name: "Link existing party",
  }) as HTMLButtonElement;
  await user.click(link);
  expect(patch).toHaveBeenLastCalledWith("link", "party-2");
  view.rerender(revision(1, "", true));
  holdsFocus(link);
  view.rerender(revision(2, "party-2", true));
  expect(document.activeElement).toBe(document.body);
  view.rerender(revision(2, "party-2"));
  await waitFor(() =>
    expect(document.activeElement).toBe(
      partyRadio("Requester Party (party-1)"),
    ),
  );
  expect(
    screen.getByRole("button", { name: "Link existing party" }),
  ).toHaveProperty("disabled", true);

  // The accepted creation and link drop the review; focus returns to the
  // mode that opened it, which the preserved wording still offers.
  await user.click(
    screen.getByRole("button", { name: "Create party from text" }),
  );
  fireEvent.change(screen.getByRole("combobox", { name: "Kind value" }), {
    target: { value: "team" },
  });
  const save = screen.getByRole("button", {
    name: "Save Party and link",
  }) as HTMLButtonElement;
  await user.click(save);
  expect(create).toHaveBeenCalledTimes(1);
  view.rerender(revision(2, "party-2", true));
  holdsFocus(save);
  view.rerender(revision(3, "party-3", true));
  expect(document.activeElement).toBe(document.body);
  view.rerender(revision(3, "party-3"));
  expect(document.activeElement).toBe(
    screen.getByRole("button", { name: "Create party from text" }),
  );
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
      screen
        .getByRole("group", { name: "Existing party" })
        .getAttribute("aria-disabled"),
    ).toBeNull(),
  );
  fireEvent.click(screen.getByRole("radio", { name: "first (first)" }));
  expect(
    screen.getByRole("button", { name: "Link existing party" }),
  ).toHaveProperty("disabled", false);
  panel.rerender(controls(1));
  await waitFor(() => expect(currentReader.page).toHaveBeenCalledTimes(2));
  await waitFor(() =>
    expect(
      screen
        .getByRole("group", { name: "Existing party" })
        .getAttribute("aria-disabled"),
    ).toBeNull(),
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
