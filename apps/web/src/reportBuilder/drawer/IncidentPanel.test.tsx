import {
  reportBuilderEvidenceTestId,
  reportBuilderRecordTestId,
  reportBuilderTestId,
} from "@cartulary/ui-contracts";
import {
  act,
  cleanup,
  fireEvent,
  screen,
  waitFor,
  within,
} from "@testing-library/react";
import { afterEach, describe, expect, it, vi } from "vitest";

import type {
  EvidenceCatalogItem,
  EvidenceCatalogPage,
} from "../../services/evidenceImageCatalog";
import type {
  IncidentRecord,
  IncidentRecordPage,
} from "../../services/incidentRecordCatalog";
import { incidentId } from "../model/deckModelTestSupport";
import { builderServices, renderInBuilder } from "./drawerTestSupport";
import { IncidentPanel, resultsMessage } from "./IncidentPanel";
import { recordDragType } from "./recordInsertion";

const id = (n: number) =>
  `30000000-0000-4000-8000-${String(n).padStart(12, "0")}`;

const event = (n: number, synopsis: string | null): IncidentRecord => ({
  kind: "event",
  recordId: id(n),
  title:
    synopsis === null
      ? null
      : { field: "timeline.activity_synopsis_text", text: synopsis },
  detail: null,
  time: { field: "timeline.activity_utc_text", text: `2026-11-0${n} 08:00` },
  body: null,
  fields: {},
  attachedEvidence: [],
  sortTs: null,
  ends: [],
});

const host = (n: number, name: string, fqdn: string): IncidentRecord => ({
  kind: "host",
  recordId: id(n),
  title: { field: "host.display_name", text: name },
  detail: fqdn,
  time: null,
  body: null,
  fields: { "host.display_name": name },
  attachedEvidence: [],
  sortTs: null,
  ends: [],
});

const page = (
  items: readonly IncidentRecord[],
  nextCursor: string | null = null,
): IncidentRecordPage => ({ kind: "page", items, nextCursor });

const shot = (n: number): EvidenceCatalogItem => ({
  recordId: id(n),
  title: `Screenshot ${n}`,
  previewKind: "image_inline",
  rowVersion: 1,
  ineligible: null,
});
const shots = (
  items: readonly EvidenceCatalogItem[],
  nextCursor: string | null = null,
): EvidenceCatalogPage => ({ kind: "page", items, nextCursor });

const props = {
  slideId: "s_a",
  recordInsertions: () => [
    { key: "text", label: "Add as text", onSelect: vi.fn() },
  ],
  onInsertScreenshot: vi.fn(),
  onDragRecord: vi.fn(),
  slideEvents: [] as readonly string[],
  writable: true,
  onDraftMap: vi.fn(async () => true),
};

afterEach(() => {
  cleanup();
  vi.clearAllMocks();
});

describe("Report builder Incident panel", () => {
  it("offers every record kind one at a time, searches the chosen kind once typing settles, and announces the number of results", async () => {
    const search = vi.fn(
      async (_incident: string, kind: string, words: string) =>
        kind === "host" && words === "ws 114"
          ? page([host(2, "WS-114", "ws-114.corp.example")])
          : page([event(1, "Password sprayed")]),
    );
    const services = builderServices({ records: { search, read: vi.fn() } });
    renderInBuilder(<IncidentPanel {...props} />, services);
    const kind = screen.getByTestId(
      reportBuilderTestId("incident-kind"),
    ) as HTMLSelectElement;
    expect([...kind.options].map((option) => option.textContent)).toEqual([
      "Events",
      "Hosts",
      "Accounts",
      "Findings",
      "Notes",
      "Screenshots",
    ]);
    const row = await screen.findByTestId(reportBuilderRecordTestId(id(1)));
    expect(row.textContent).toBe("Password sprayed2026-11-01 08:00");
    expect(search).toHaveBeenLastCalledWith(
      incidentId,
      "event",
      "",
      null,
      expect.any(AbortSignal),
    );
    expect(services.announce).toHaveBeenLastCalledWith(
      "1 event found",
      "polite",
    );

    fireEvent.change(kind, { target: { value: "host" } });
    fireEvent.change(
      screen.getByTestId(reportBuilderTestId("incident-search")),
      {
        target: { value: "ws 114" },
      },
    );
    const found = await screen.findByTestId(reportBuilderRecordTestId(id(2)));
    expect(found.textContent).toBe("WS-114ws-114.corp.example");
    // One search for the kind, one once typing settled; none per key.
    expect(search.mock.calls.map((call) => [call[1], call[2]])).toEqual([
      ["event", ""],
      ["host", ""],
      ["host", "ws 114"],
    ]);
    expect(services.announce).toHaveBeenLastCalledWith(
      "1 host found",
      "polite",
    );
    expect(resultsMessage("note", 0, false)).toBe("No notes found");
    expect(resultsMessage("finding", 50, true)).toBe(
      "50 or more findings found",
    );
  });

  it("names each result by its main text, offers its insertions in an Insert menu, and carries the record in a drag", async () => {
    const insert = vi.fn();
    const services = builderServices({
      records: {
        search: vi.fn(async () => page([event(3, null)])),
        read: vi.fn(),
      },
    });
    renderInBuilder(
      <IncidentPanel
        {...props}
        recordInsertions={(record) => [
          {
            key: "text",
            label: "Add as text",
            onSelect: () => insert(record.recordId),
          },
          {
            key: "box",
            label: "Add as box in the drawing",
            enabled: false,
            onSelect: vi.fn(),
          },
        ]}
      />,
      services,
    );
    const row = await screen.findByTestId(reportBuilderRecordTestId(id(3)));
    expect(row.textContent).toContain("Event without a synopsis");
    const button = screen.getByTestId(
      reportBuilderRecordTestId(id(3), "insert"),
    );
    expect(button.getAttribute("aria-label")).toBe(
      "Insert Event without a synopsis",
    );
    fireEvent.click(button);
    const menu = screen.getByTestId(reportBuilderTestId("insert-menu"));
    const [text, box] = within(menu).getAllByRole("menuitem");
    expect(box?.getAttribute("aria-disabled")).toBe("true");
    fireEvent.click(text as HTMLElement);
    expect(insert).toHaveBeenCalledWith(id(3));

    const data = new Map<string, string>();
    const dataTransfer = {
      effectAllowed: "none",
      setData: (type: string, value: string) => data.set(type, value),
    };
    fireEvent.dragStart(row, { dataTransfer });
    expect(data.get(recordDragType)).toBe(id(3));
    expect(dataTransfer.effectAllowed).toBe("copy");
    expect(props.onDragRecord).toHaveBeenLastCalledWith({
      kind: "record",
      record: event(3, null),
    });
    fireEvent.dragEnd(row);
    expect(props.onDragRecord).toHaveBeenLastCalledWith(null);
  });

  it("shows more results on request, offers a retry after a failure and reports a refusal", async () => {
    const search = vi
      .fn()
      .mockResolvedValueOnce(page([event(1, "First")], "next"))
      .mockResolvedValueOnce(page([event(1, "First"), event(2, "Second")]));
    const services = builderServices({ records: { search, read: vi.fn() } });
    renderInBuilder(<IncidentPanel {...props} />, services);
    fireEvent.click(
      await screen.findByTestId(reportBuilderTestId("incident-more")),
    );
    await screen.findByTestId(reportBuilderRecordTestId(id(2)));
    expect(search).toHaveBeenLastCalledWith(
      incidentId,
      "event",
      "",
      "next",
      expect.any(AbortSignal),
    );
    // A record already listed is not listed twice.
    expect(
      screen.getAllByTestId(reportBuilderRecordTestId(id(1))),
    ).toHaveLength(1);
    expect(
      screen.queryByTestId(reportBuilderTestId("incident-more")),
    ).toBeNull();
    cleanup();

    const failing = vi
      .fn()
      .mockResolvedValueOnce({ kind: "failed" })
      .mockResolvedValueOnce(page([]));
    renderInBuilder(
      <IncidentPanel {...props} />,
      builderServices({ records: { search: failing, read: vi.fn() } }),
    );
    fireEvent.click(await screen.findByRole("button", { name: "Retry" }));
    await screen.findByText("This incident has no events.");
    cleanup();

    const refused = builderServices({
      records: {
        search: vi.fn(async () => ({ kind: "refused" }) as const),
        read: vi.fn(),
      },
    });
    renderInBuilder(<IncidentPanel {...props} />, refused);
    await screen.findByText("You no longer have access to this incident.");
    expect(refused.onAuthorizationDenied).not.toHaveBeenCalled();
  });

  it("lists the screenshots attached to the slide's events first, under a heading, then the others that match the search", async () => {
    const attachedEvent = {
      ...event(1, "Password sprayed"),
      attachedEvidence: [id(12), id(11)],
      sortTs: null,
      ends: [],
    };
    const read = vi.fn(async () => page([attachedEvent]));
    const evidenceRead = vi.fn(async () => shots([shot(11), shot(12)]));
    const evidencePage = vi.fn(async () =>
      shots([shot(11), shot(12), shot(13)]),
    );
    const services = builderServices({
      records: { search: vi.fn(), read },
      evidence: { page: evidencePage, read: evidenceRead },
    });
    renderInBuilder(
      <IncidentPanel
        {...props}
        initialKind="screenshot"
        slideEvents={[id(1)]}
      />,
      services,
    );
    const attached = await screen.findByTestId(
      reportBuilderTestId("incident-attached"),
    );
    expect(within(attached).getByRole("heading").textContent).toBe(
      "Attached to this slide's events",
    );
    await waitFor(() =>
      expect(
        within(attached)
          .getAllByRole("button")
          .map((button) => button.getAttribute("data-testid")),
      ).toEqual([
        reportBuilderEvidenceTestId(id(12)),
        reportBuilderEvidenceTestId(id(11)),
      ]),
    );
    expect(read).toHaveBeenCalledWith(
      incidentId,
      "event",
      [id(1)],
      expect.any(AbortSignal),
    );
    expect(evidenceRead).toHaveBeenCalledWith(
      incidentId,
      [id(12), id(11)],
      expect.any(AbortSignal),
    );
    // The others are listed once, after them.
    await waitFor(() =>
      expect(
        screen.getAllByRole("button", { name: /^Insert Screenshot/ }),
      ).toHaveLength(3),
    );
    fireEvent.click(screen.getByTestId(reportBuilderEvidenceTestId(id(13))));
    expect(props.onInsertScreenshot).toHaveBeenCalledWith(id(13));

    fireEvent.change(
      screen.getByTestId(reportBuilderTestId("incident-search")),
      {
        target: { value: "login" },
      },
    );
    fireEvent.keyDown(
      screen.getByTestId(reportBuilderTestId("incident-search")),
      {
        key: "Enter",
      },
    );
    await waitFor(() =>
      expect(evidencePage).toHaveBeenLastCalledWith(
        incidentId,
        null,
        expect.any(AbortSignal),
        "login",
      ),
    );

    cleanup();
    const ids = Array.from({ length: 201 }, (_, n) => id(n + 1));
    const events = vi
      .fn()
      .mockResolvedValueOnce(
        page([{ ...event(1, null), attachedEvidence: ids.slice(0, 100) }]),
      )
      .mockResolvedValueOnce(
        page([{ ...event(101, null), attachedEvidence: ids.slice(99, 200) }]),
      )
      .mockResolvedValueOnce(
        page([{ ...event(201, null), attachedEvidence: [id(201)] }]),
      );
    const linked = vi
      .fn()
      .mockResolvedValueOnce(shots([shot(1)]))
      .mockResolvedValueOnce({ kind: "temporary" })
      .mockResolvedValueOnce(shots([shot(101)]))
      .mockResolvedValueOnce(shots([shot(201)]));
    const list = vi.fn(async () => shots([shot(201)]));
    renderInBuilder(
      <IncidentPanel {...props} initialKind="screenshot" slideEvents={ids} />,
      builderServices({
        records: { read: events, search: vi.fn() },
        evidence: { read: linked, page: list },
      }),
    );
    await screen.findByText(/temporarily unavailable/i);
    fireEvent.click(
      await screen.findByRole("button", { name: "Retry attached screenshots" }),
    );
    const group = await screen.findByTestId(
      reportBuilderTestId("incident-attached"),
    );
    expect(
      within(group)
        .getAllByRole("button")
        .map((item) => item.getAttribute("data-testid")),
    ).toEqual([1, 101, 201].map((n) => reportBuilderEvidenceTestId(id(n))));
    expect(events.mock.calls.map((call) => call[2].length)).toEqual([
      100, 100, 1,
    ]);
    expect(linked.mock.calls.map((call) => call[1])).toEqual([
      ids.slice(0, 100),
      ids.slice(100, 200),
      ids.slice(100, 200),
      ids.slice(200),
    ]);
    expect(list).toHaveBeenCalledOnce();
    expect(
      screen.getAllByTestId(reportBuilderEvidenceTestId(id(201))),
    ).toHaveLength(1);
  });

  it("keeps attachment recovery independent of ordinary loading and changes selection with the slide", async () => {
    const events = vi
      .fn()
      .mockResolvedValueOnce(
        page([{ ...event(1, null), attachedEvidence: [id(2)] }]),
      )
      .mockResolvedValueOnce(
        page([{ ...event(1, null), attachedEvidence: [id(3)] }]),
      )
      .mockResolvedValueOnce(
        page([{ ...event(1, null), attachedEvidence: [id(4)] }]),
      );
    let finish!: (result: EvidenceCatalogPage) => void;
    let fail!: () => void;
    const list = vi.fn(
      () =>
        new Promise<EvidenceCatalogPage>((resolve) => {
          fail = () => resolve({ kind: "failed" });
        }),
    );
    const linked = vi
      .fn()
      .mockResolvedValueOnce({ kind: "failed" })
      .mockResolvedValueOnce(shots([shot(2)]))
      .mockImplementationOnce(
        () =>
          new Promise((resolve) => {
            finish = resolve;
          }),
      )
      .mockResolvedValueOnce(shots([shot(4)]));
    const panel = (slideId: string) => (
      <IncidentPanel
        {...props}
        initialKind="screenshot"
        slideId={slideId}
        slideEvents={[id(1)]}
      />
    );
    const view = renderInBuilder(
      panel("s_a"),
      builderServices({
        records: { read: events, search: vi.fn() },
        evidence: { read: linked, page: list },
      }),
    );
    await screen.findByText("Retry attached screenshots");
    await act(async () => fail());
    fireEvent.click(screen.getByText("Retry attached screenshots"));
    expect(await screen.findByText("Screenshot 2")).toBeTruthy();
    expect(screen.getByText("Evidence could not be loaded.")).toBeTruthy();
    view.rerender(panel("s_b"));
    expect(screen.queryByText("Screenshot 2")).toBeNull();
    await waitFor(() => expect(linked).toHaveBeenCalledTimes(3));
    view.rerender(panel("s_c"));
    expect(await screen.findByText("Screenshot 4")).toBeTruthy();
    expect(linked.mock.calls[2]?.[2].aborted).toBe(true);
    await act(async () => finish(shots([shot(3)])));
    expect(screen.queryByText("Screenshot 3")).toBeNull();
    expect(list).toHaveBeenCalledOnce();
  });

  it("selects events for a map across searches with a checkbox each or Select all shown, up to 50 with a further one unavailable, and drafts a map of them", async () => {
    const many = Array.from({ length: 60 }, (_, n) => event(100 + n, `E${n}`));
    const search = vi.fn(
      async (_incident: string, kind: string, words: string) =>
        kind === "host"
          ? page([host(2, "WS-114", "ws-114.corp.example")])
          : words === "many"
            ? page(many)
            : page([event(1, "Password sprayed"), event(3, "Logon")]),
    );
    const services = builderServices({ records: { search, read: vi.fn() } });
    let finish: (drafted: boolean) => void = () => {};
    const onDraftMap = vi.fn(
      () =>
        new Promise<boolean>((resolve) => {
          finish = resolve;
        }),
    );
    const view = renderInBuilder(
      <IncidentPanel {...props} onDraftMap={onDraftMap} />,
      services,
    );
    const check = (n: number) =>
      screen.getByTestId(
        reportBuilderRecordTestId(id(n), "select"),
      ) as HTMLInputElement;
    const draft = () =>
      screen.getByTestId(reportBuilderTestId("incident-draft-map"));
    await screen.findByTestId(reportBuilderRecordTestId(id(1)));
    expect(check(1).getAttribute("aria-label")).toBe(
      "Select Password sprayed for a map",
    );
    // Nothing selected: Draft map is listed and unavailable.
    expect(draft().textContent).toBe("Draft map");
    expect(draft().getAttribute("aria-disabled")).toBe("true");
    fireEvent.click(draft());
    expect(onDraftMap).not.toHaveBeenCalled();

    fireEvent.click(check(1));
    expect(check(1).checked).toBe(true);
    expect(draft().textContent).toBe("Draft map (1)");
    expect(draft().getAttribute("aria-disabled")).toBe(null);

    // Other kinds have no checkboxes; the selection outlives the switch.
    const kind = screen.getByTestId(
      reportBuilderTestId("incident-kind"),
    ) as HTMLSelectElement;
    fireEvent.change(kind, { target: { value: "host" } });
    await screen.findByTestId(reportBuilderRecordTestId(id(2)));
    expect(
      screen.queryByTestId(reportBuilderRecordTestId(id(2), "select")),
    ).toBeNull();
    expect(
      screen.queryByTestId(reportBuilderTestId("incident-draft-map")),
    ).toBeNull();
    fireEvent.change(kind, { target: { value: "event" } });
    await screen.findByTestId(reportBuilderRecordTestId(id(1)));
    expect(check(1).checked).toBe(true);

    // Select all shown in another search fills the map to its limit.
    fireEvent.change(
      screen.getByTestId(reportBuilderTestId("incident-search")),
      { target: { value: "many" } },
    );
    await screen.findByTestId(reportBuilderRecordTestId(id(100)));
    fireEvent.click(
      screen.getByTestId(reportBuilderTestId("incident-select-shown")),
    );
    expect(services.announce).toHaveBeenLastCalledWith(
      "50 events selected. A map holds at most 50 events.",
      "polite",
    );
    expect(draft().textContent).toBe("Draft map (50)");
    expect(check(148).checked).toBe(true);
    expect(check(149).checked).toBe(false);
    expect(check(149).getAttribute("aria-disabled")).toBe("true");
    expect(check(148).getAttribute("aria-disabled")).toBe(null);
    fireEvent.click(check(149));
    expect(check(149).checked).toBe(false);
    expect(services.announce).toHaveBeenLastCalledWith(
      "Event not selected. A map holds at most 50 events.",
      "polite",
    );
    // Clearing one makes room again.
    fireEvent.click(check(148));
    expect(check(149).getAttribute("aria-disabled")).toBe(null);
    fireEvent.click(check(149));
    expect(check(149).checked).toBe(true);

    fireEvent.click(draft());
    expect(onDraftMap).toHaveBeenCalledTimes(1);
    const [chosen] = onDraftMap.mock.calls[0] as unknown as [string[]];
    expect(chosen).toHaveLength(50);
    expect(chosen[0]).toBe(id(1));
    expect(chosen).toContain(id(149));
    expect(chosen).not.toContain(id(148));
    // While it drafts, Draft map waits.
    expect(draft().textContent).toBe("Drafting…");
    fireEvent.click(draft());
    expect(onDraftMap).toHaveBeenCalledTimes(1);
    finish(true);
    await waitFor(() => expect(draft().textContent).toBe("Draft map"));
    expect(check(100).checked).toBe(false);

    // A deck that cannot change drafts nothing.
    view.rerender(
      <IncidentPanel {...props} writable={false} onDraftMap={onDraftMap} />,
    );
    fireEvent.click(check(100));
    expect(draft().getAttribute("aria-disabled")).toBe("true");
    fireEvent.click(draft());
    expect(onDraftMap).toHaveBeenCalledTimes(1);
  });
});
