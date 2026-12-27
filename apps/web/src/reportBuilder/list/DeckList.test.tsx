import type { DeckDocument } from "@cartulary/slide-kit";
import {
  reportBuilderDeckTestId,
  reportBuilderTestId,
} from "@cartulary/ui-contracts";
import {
  act,
  cleanup,
  render,
  screen,
  waitFor,
  within,
} from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { afterEach, describe, expect, it, vi } from "vitest";

import type {
  DeckListItem,
  DeckResource,
  ReportCompositionClient,
} from "../../services/reportCompositionClient";
import {
  BuilderContext,
  type BuilderDeckChange,
  type BuilderServices,
} from "../builderContext";
import { emptyDeck } from "../model/deckEdits";
import { deck as deckOf, slide, text } from "../model/deckModelTestSupport";
import { createSlideImageStore } from "../view/slideImageStore";
import { DeckList, deckChangePause, refreshStatusDelay } from "./DeckList";

afterEach(cleanup);

const incidentId = "10000000-0000-4000-8000-000000000001";

function item(
  id: string,
  title: string,
  overrides: Partial<DeckListItem> = {},
): DeckListItem {
  return {
    composition_id: id,
    incident_id: incidentId,
    title,
    draft_version: 3,
    document_sha256: "0".repeat(64),
    created_at: "2026-12-01T09:00:00Z",
    updated_at: "2026-12-16T14:05:00Z",
    updated_by_user_id: "user-1",
    retired_at: null,
    ...overrides,
  };
}
const resource = (
  deck: DeckListItem,
  document: DeckDocument = emptyDeck(),
): DeckResource => ({ ...deck, document });

const ok = <T,>(payload: T) => ({ ok: true, status: 200, payload }) as const;
const page = (items: DeckListItem[], nextCursor: string | null = null) =>
  ok({ items, nextCursor });
function refusal(status: number, code: string, reason?: string) {
  return {
    ok: false,
    status,
    payload: {
      error: {
        code,
        status,
        message: "Refused.",
        retryable: false,
        ...(reason === undefined ? {} : { details: { code: reason } }),
      },
    },
  } as const;
}
const versionConflict = () =>
  refusal(409, "conflict", "composition_draft_version_conflict");
const never = () => new Promise<never>(() => {});

function fakeClient() {
  return {
    list: vi.fn(),
    create: vi.fn(),
    read: vi.fn(),
    save: vi.fn(),
    retire: vi.fn(),
    listExports: vi.fn(),
    startExport: vi.fn(),
    readExport: vi.fn(),
    deleteExport: vi.fn(),
    exportContentHref: vi.fn(),
    exportContent: vi.fn(),
    readExportJob: vi.fn(),
    cancelExportJob: vi.fn(),
  } satisfies ReportCompositionClient;
}
type FakeClient = ReturnType<typeof fakeClient>;

function setup(
  client: FakeClient,
  writable = true,
  host: { readonly dropsReports?: boolean } = {},
) {
  const listeners = new Set<(change: BuilderDeckChange) => void>();
  const previews = { issue: vi.fn(), read: vi.fn() };
  const services: BuilderServices = {
    incidentId,
    accountId: "user-1",
    writable,
    accessSuspended: false,
    client: {
      ...client,
      // Simulate the transport reporting its own request to the shell.
      list: async (...args) => {
        const answer = await client.list(...args);
        if (
          answer?.status === 401 ||
          answer?.payload?.error?.code === "incident_not_found"
        )
          services.onAuthorizationDenied();
        return answer;
      },
      retire: async (...args) => {
        const answer = await client.retire(...args);
        if (answer?.status === 403) services.onAuthorizationDenied();
        return answer;
      },
    },
    previews,
    evidence: { page: vi.fn(), read: vi.fn() },
    records: { search: vi.fn(), read: vi.fn() },
    slideView: {
      incidentId,
      frame: {
        draw: never,
        refused: () => false,
        onRefusal: () => () => {},
        close: () => {},
      },
      previews,
      images: createSlideImageStore({ previews, incidentId }),
      fonts: Promise.resolve(),
    },
    announce: vi.fn(),
    onDeckChange: (listener) => {
      listeners.add(listener);
      return () => {
        listeners.delete(listener);
      };
    },
    // The shell suspends the incident's authority on a report, unless it
    // drops the report as obsolete.
    onAuthorizationDenied: vi.fn(() => {
      if (!host.dropsReports) show(true);
    }),
  };
  const onOpen = vi.fn();
  const user = userEvent.setup();
  const tree = (accessSuspended: boolean) => (
    <div className="report-builder">
      <BuilderContext.Provider value={{ ...services, accessSuspended }}>
        <DeckList onOpen={onOpen} />
      </BuilderContext.Provider>
    </div>
  );
  const view = render(tree(false));
  function show(accessSuspended: boolean) {
    view.rerender(tree(accessSuspended));
  }
  const announce = (resourceId: string, reasonCode = "saved") =>
    act(() => {
      for (const listener of listeners)
        listener({ changeKind: "invalidate", reasonCode, resourceId });
    });
  /** The shell has confirmed access and shows the workspace again. */
  const confirmAccess = () => act(() => show(false));
  return { services, onOpen, user, announce, confirmAccess };
}

const byId = (testId: string) => screen.getByTestId(testId);
const queryById = (testId: string) => screen.queryByTestId(testId);
const deckControl = (
  id: string,
  action?: Parameters<typeof reportBuilderDeckTestId>[1],
) => byId(reportBuilderDeckTestId(id, action));
const rowTitles = () =>
  within(byId(reportBuilderTestId("deck-list")))
    .getAllByRole("listitem")
    .map((row) => row.querySelector(".rb-deck-row__title")?.textContent);
const focused = (testId: string) =>
  waitFor(() =>
    expect((document.activeElement as HTMLElement | null)?.dataset.testid).toBe(
      testId,
    ),
  );
const lastCall = (mock: ReturnType<typeof vi.fn>) => mock.mock.calls.at(-1);

const alpha = item("deck-a", "Alpha", { updated_at: "2026-12-16T14:05:00Z" });
const bravo = item("deck-b", "Bravo", { draft_version: 7 });
const charlie = item("deck-c", "Charlie");

describe("deck list rows and paging", () => {
  it("lists retired decks after active decks across pages with only Open", async () => {
    const client = fakeClient();
    client.list
      .mockResolvedValueOnce(
        page(
          [
            bravo,
            alpha,
            item("deck-old", "Old", { retired_at: "2026-12-10T10:00:00Z" }),
          ],
          "older",
        ),
      )
      .mockResolvedValueOnce(
        page([
          item("deck-older", "Older", { retired_at: "2026-11-01T10:00:00Z" }),
        ]),
      );
    const { user } = setup(client);
    await waitFor(() => expect(rowTitles()).toEqual(["Bravo", "Alpha", "Old"]));
    expect(client.list).toHaveBeenCalledWith(
      incidentId,
      null,
      expect.any(AbortSignal),
    );
    const changed = deckControl("deck-a").querySelector("time");
    expect(changed?.dateTime).toBe("2026-12-16T14:05:00Z");
    expect(changed?.parentElement?.textContent).toMatch(/^Changed /);
    expect(deckControl("deck-old").textContent).toContain("Retired");
    expect(within(deckControl("deck-old")).getAllByRole("button")).toEqual([
      deckControl("deck-old", "open"),
    ]);
    const more = byId(reportBuilderTestId("deck-list-more"));
    await user.click(more);
    await waitFor(() =>
      expect(rowTitles()).toEqual(["Bravo", "Alpha", "Old", "Older"]),
    );
    // The last page arrived. No row takes focus: the command keeps it,
    // unavailable, until focus departs.
    expect(document.activeElement).toBe(more);
    expect(more.getAttribute("aria-disabled")).toBe("true");
    await user.tab({ shift: true });
    expect(queryById(reportBuilderTestId("deck-list-more"))).toBeNull();
  });

  it("offers Show more while there is a next page, appends that page and keeps focus on its command", async () => {
    const client = fakeClient();
    client.list
      .mockResolvedValueOnce(page([alpha, bravo], "cursor-2"))
      .mockResolvedValueOnce(page([bravo, charlie], "cursor-3"))
      .mockResolvedValueOnce(page([item("deck-d", "Delta")]));
    const { user } = setup(client);
    await user.click(
      await screen.findByTestId(reportBuilderTestId("deck-list-more")),
    );
    await waitFor(() =>
      expect(rowTitles()).toEqual(["Alpha", "Bravo", "Charlie"]),
    );
    expect(lastCall(client.list)?.[1]).toBe("cursor-2");
    await focused(reportBuilderTestId("deck-list-more"));
    expect(
      byId(reportBuilderTestId("deck-list-more")).hasAttribute("aria-disabled"),
    ).toBe(false);
    await user.keyboard("{Enter}");
    await waitFor(() =>
      expect(rowTitles()).toEqual(["Alpha", "Bravo", "Charlie", "Delta"]),
    );
    expect(lastCall(client.list)?.[1]).toBe("cursor-3");
    await focused(reportBuilderTestId("deck-list-more"));
    expect(
      byId(reportBuilderTestId("deck-list-more")).getAttribute("aria-disabled"),
    ).toBe("true");
    await user.tab({ shift: true });
    expect(queryById(reportBuilderTestId("deck-list-more"))).toBeNull();
  });
});

describe("deck list controls by role", () => {
  it("gives editors Create and, on each row, Open, Rename, Copy and Retire", async () => {
    const client = fakeClient();
    client.list.mockResolvedValueOnce(page([alpha]));
    const { onOpen, user } = setup(client);
    const open = await screen.findByTestId(
      reportBuilderDeckTestId("deck-a", "open"),
    );
    expect(byId(reportBuilderTestId("deck-create")).textContent).toBe(
      "Create deck",
    );
    for (const action of ["rename", "copy", "retire"] as const)
      expect(deckControl("deck-a", action).tagName).toBe("BUTTON");
    expect(open.getAttribute("aria-label")).toBe("Open Alpha");
    await user.click(open);
    expect(onOpen).toHaveBeenCalledWith("deck-a");
  });

  it("gives viewers Open only", async () => {
    const client = fakeClient();
    client.list.mockResolvedValueOnce(page([alpha]));
    setup(client, false);
    await screen.findByTestId(reportBuilderDeckTestId("deck-a", "open"));
    expect(queryById(reportBuilderTestId("deck-create"))).toBeNull();
    for (const action of ["rename", "copy", "retire"] as const)
      expect(queryById(reportBuilderDeckTestId("deck-a", action))).toBeNull();
  });
});

describe("deck list create", () => {
  const created = item("deck-new", "New deck");

  it("creates an empty deck from the dialog, announces it and opens it", async () => {
    const client = fakeClient();
    client.list.mockResolvedValueOnce(page([alpha]));
    client.create.mockResolvedValueOnce(ok(resource(created)));
    const { onOpen, services, user } = setup(client);
    await user.click(
      await screen.findByTestId(reportBuilderTestId("deck-create")),
    );
    const dialog = byId(reportBuilderTestId("deck-create-dialog"));
    expect(dialog.getAttribute("role")).toBe("dialog");
    await focused(reportBuilderTestId("deck-create-title"));
    expect(
      (byId(reportBuilderTestId("deck-create-empty")) as HTMLInputElement)
        .checked,
    ).toBe(true);
    await user.click(byId(reportBuilderTestId("deck-create-submit")));
    await waitFor(() => expect(onOpen).toHaveBeenCalledWith("deck-new"));
    const [incident, body] = lastCall(client.create) ?? [];
    expect(incident).toBe(incidentId);
    expect(body).toEqual({
      client_txn_id: expect.stringMatching(/\S/),
      title: "New deck",
      document: { schema_id: emptyDeck().schema_id, slides: [] },
    });
    expect(services.announce).not.toHaveBeenCalled();
  });

  it("creates a deck from a starter deck with the starter's slides as ordinary content", async () => {
    const client = fakeClient();
    client.list.mockResolvedValueOnce(page([alpha]));
    client.create.mockResolvedValueOnce(ok(resource(created)));
    const { onOpen, user } = setup(client);
    await user.click(
      await screen.findByTestId(reportBuilderTestId("deck-create")),
    );
    const title = byId(reportBuilderTestId("deck-create-title"));
    await user.clear(title);
    await user.type(title, "Briefing");
    await user.click(byId(reportBuilderTestId("deck-create-starter-deck")));
    await user.selectOptions(
      byId(reportBuilderTestId("deck-create-starter")),
      "before_after",
    );
    await user.click(byId(reportBuilderTestId("deck-create-submit")));
    await waitFor(() => expect(onOpen).toHaveBeenCalledWith("deck-new"));
    const body = lastCall(client.create)?.[1];
    expect(body.title).toBe("Briefing");
    expect(
      body.document.slides.map((each: { title: string }) => each.title),
    ).toEqual(["What we saw", "What was really happening"]);
    expect(JSON.stringify(body.document)).not.toMatch(/starter/i);
  });

  it("creates a one-slide deck from a single starter slide", async () => {
    const client = fakeClient();
    client.list.mockResolvedValueOnce(page([alpha]));
    client.create.mockResolvedValueOnce(ok(resource(created)));
    const { onOpen, user } = setup(client);
    await user.click(
      await screen.findByTestId(reportBuilderTestId("deck-create")),
    );
    await user.click(byId(reportBuilderTestId("deck-create-starter-slide")));
    await user.selectOptions(
      byId(reportBuilderTestId("deck-create-starter")),
      "before_after",
    );
    await user.click(byId(reportBuilderTestId("deck-create-submit")));
    await waitFor(() => expect(onOpen).toHaveBeenCalledWith("deck-new"));
    const slides = lastCall(client.create)?.[1].document.slides;
    expect(slides).toHaveLength(1);
    expect(slides[0].title).toBe("What we saw, and what was really happening");
  });

  it("closes on Escape with nothing sent and returns focus to Create", async () => {
    const client = fakeClient();
    client.list.mockResolvedValueOnce(page([alpha]));
    const { user } = setup(client);
    await user.click(
      await screen.findByTestId(reportBuilderTestId("deck-create")),
    );
    await focused(reportBuilderTestId("deck-create-title"));
    await user.keyboard("{Escape}");
    expect(queryById(reportBuilderTestId("deck-create-dialog"))).toBeNull();
    await focused(reportBuilderTestId("deck-create"));
    expect(client.create).not.toHaveBeenCalled();

    // Cancel does what Escape does.
    await user.click(byId(reportBuilderTestId("deck-create")));
    await focused(reportBuilderTestId("deck-create-title"));
    await user.click(byId(reportBuilderTestId("deck-create-cancel")));
    expect(queryById(reportBuilderTestId("deck-create-dialog"))).toBeNull();
    await focused(reportBuilderTestId("deck-create"));
    expect(client.create).not.toHaveBeenCalled();
  });

  it("sends the same request again after a lost answer, so a retry cannot make a second deck", async () => {
    const client = fakeClient();
    client.list.mockResolvedValueOnce(page([alpha]));
    client.create
      .mockRejectedValueOnce(new Error("lost"))
      .mockResolvedValueOnce(refusal(503, "service_unavailable"))
      .mockResolvedValueOnce(ok(resource(created)));
    const { onOpen, user } = setup(client);
    await user.click(
      await screen.findByTestId(reportBuilderTestId("deck-create")),
    );
    await user.click(byId(reportBuilderTestId("deck-create-starter-deck")));
    await user.click(byId(reportBuilderTestId("deck-create-submit")));
    await screen.findByText("The server did not answer. Try again.");
    await user.click(byId(reportBuilderTestId("deck-create-submit")));
    await screen.findByText(/temporarily unavailable.*still unknown/i);
    await user.click(byId(reportBuilderTestId("deck-create-submit")));
    await waitFor(() => expect(onOpen).toHaveBeenCalledWith("deck-new"));
    const [first, second] = client.create.mock.calls.map((call) => call[1]);
    expect(second).toEqual(first);
    expect(client.create.mock.calls[2]?.[1]).toEqual(first);
  });
});

describe("deck list rename", () => {
  it("renames a deck in its row with a save that names only the title; Escape cancels", async () => {
    const client = fakeClient();
    client.list.mockResolvedValueOnce(page([alpha, bravo]));
    client.save.mockResolvedValueOnce(
      ok(resource({ ...bravo, title: "Bravo two", draft_version: 8 })),
    );
    const { services, user } = setup(client);
    await user.click(
      await screen.findByTestId(reportBuilderDeckTestId("deck-b", "rename")),
    );
    const input = deckControl("deck-b", "rename-input") as HTMLInputElement;
    await focused(reportBuilderDeckTestId("deck-b", "rename-input"));
    expect(input.value).toBe("Bravo");
    await user.clear(input);
    await user.type(input, "Bravo two{Enter}");
    await waitFor(() => expect(rowTitles()).toEqual(["Alpha", "Bravo two"]));
    expect(lastCall(client.save)?.slice(0, 3)).toEqual([
      incidentId,
      "deck-b",
      {
        client_txn_id: expect.stringMatching(/\S/),
        base_draft_version: 7,
        title: "Bravo two",
      },
    ]);
    expect(services.announce).not.toHaveBeenCalled();
    await focused(reportBuilderDeckTestId("deck-b", "rename"));

    await user.click(deckControl("deck-a", "rename"));
    await user.type(deckControl("deck-a", "rename-input"), " changed");
    await user.keyboard("{Escape}");
    expect(
      queryById(reportBuilderDeckTestId("deck-a", "rename-input")),
    ).toBeNull();
    expect(rowTitles()).toEqual(["Alpha", "Bravo two"]);
    await focused(reportBuilderDeckTestId("deck-a", "rename"));
    expect(client.save).toHaveBeenCalledTimes(1);

    // Cancel does what Escape does.
    await user.click(deckControl("deck-a", "rename"));
    await user.type(deckControl("deck-a", "rename-input"), " changed");
    await user.click(deckControl("deck-a", "rename-cancel"));
    expect(
      queryById(reportBuilderDeckTestId("deck-a", "rename-input")),
    ).toBeNull();
    expect(rowTitles()).toEqual(["Alpha", "Bravo two"]);
    await focused(reportBuilderDeckTestId("deck-a", "rename"));
    expect(client.save).toHaveBeenCalledTimes(1);
  });

  it("reads the deck after a version conflict and renames its current version once", async () => {
    const client = fakeClient();
    client.list.mockResolvedValueOnce(page([alpha]));
    client.save
      .mockResolvedValueOnce(versionConflict())
      .mockResolvedValueOnce(
        ok(resource({ ...alpha, title: "Renamed", draft_version: 6 })),
      );
    client.read.mockResolvedValueOnce(
      ok(resource({ ...alpha, draft_version: 5 })),
    );
    const { services, user } = setup(client);
    await user.click(
      await screen.findByTestId(reportBuilderDeckTestId("deck-a", "rename")),
    );
    const input = deckControl("deck-a", "rename-input");
    await user.clear(input);
    await user.type(input, "Renamed");
    await user.click(deckControl("deck-a", "rename-submit"));
    await waitFor(() => expect(rowTitles()).toEqual(["Renamed"]));
    expect(client.save.mock.calls.map((call) => call[2])).toEqual([
      expect.objectContaining({ base_draft_version: 3, title: "Renamed" }),
      expect.objectContaining({ base_draft_version: 5, title: "Renamed" }),
    ]);
    expect(client.read).toHaveBeenCalledWith(
      incidentId,
      "deck-a",
      expect.any(AbortSignal),
    );
    expect(services.announce).not.toHaveBeenCalled();
  });

  it("keeps the title being typed when the deck keeps changing", async () => {
    const client = fakeClient();
    client.list.mockResolvedValueOnce(page([alpha]));
    client.save.mockResolvedValue(versionConflict());
    client.read.mockResolvedValue(ok(resource({ ...alpha, draft_version: 5 })));
    const { user } = setup(client);
    await user.click(
      await screen.findByTestId(reportBuilderDeckTestId("deck-a", "rename")),
    );
    await user.type(deckControl("deck-a", "rename-input"), "!{Enter}");
    await screen.findByText("This deck is changing. Try again.");
    expect(client.save).toHaveBeenCalledTimes(2);
    expect(
      (deckControl("deck-a", "rename-input") as HTMLInputElement).value,
    ).toBe("Alpha!");
  });
});

describe("deck list copy", () => {
  it("copies a deck from its document as an ordinary deck titled Copy of its title", async () => {
    const document = deckOf(slide("slide-1", [text("block-1", "Findings")]));
    const long = item("deck-long", "x".repeat(200));
    const client = fakeClient();
    client.list.mockResolvedValueOnce(page([alpha, long]));
    client.read
      .mockResolvedValueOnce(ok(resource(alpha, document)))
      .mockResolvedValueOnce(ok(resource(long)));
    client.create
      .mockResolvedValueOnce(
        ok(resource(item("deck-copy", "Copy of Alpha"), document)),
      )
      .mockResolvedValueOnce(ok(resource(item("deck-copy-2", "Copy of x"))));
    const { user } = setup(client);
    await user.click(
      await screen.findByTestId(reportBuilderDeckTestId("deck-a", "copy")),
    );
    await waitFor(() =>
      expect(rowTitles()).toEqual(["Copy of Alpha", "Alpha", "x".repeat(200)]),
    );
    expect(lastCall(client.create)?.slice(0, 2)).toEqual([
      incidentId,
      {
        client_txn_id: expect.stringMatching(/\S/),
        title: "Copy of Alpha",
        document,
      },
    ]);
    await waitFor(() =>
      expect(window.document.activeElement).toBe(
        screen.getByTestId(reportBuilderDeckTestId("deck-copy", "open")),
      ),
    );

    await user.click(deckControl("deck-long", "copy"));
    await waitFor(() => expect(client.create).toHaveBeenCalledTimes(2));
    const title: string = lastCall(client.create)?.[1].title;
    expect([...title]).toHaveLength(200);
    expect(title.startsWith("Copy of xxx")).toBe(true);
  });
});

describe("deck list retire", () => {
  it("retires through confirmation with Cancel first and returns focus to the read-only row", async () => {
    const client = fakeClient();
    client.list.mockResolvedValueOnce(page([alpha, bravo, charlie]));
    client.retire.mockImplementation((_incident, id: string) =>
      Promise.resolve(
        ok(
          resource({
            ...([alpha, bravo, charlie].find((d) => d.composition_id === id) ??
              alpha),
            retired_at: "2026-12-17T10:00:00Z",
          }),
        ),
      ),
    );
    const { services, user } = setup(client);
    await user.click(
      await screen.findByTestId(reportBuilderDeckTestId("deck-b", "retire")),
    );
    const dialog = byId(reportBuilderTestId("deck-retire-dialog"));
    expect(dialog.getAttribute("role")).toBe("alertdialog");
    expect(dialog.getAttribute("aria-modal")).toBe("true");
    expect(dialog.textContent).toContain("Bravo");
    await focused(reportBuilderTestId("deck-retire-cancel"));
    await user.keyboard("{Escape}");
    expect(queryById(reportBuilderTestId("deck-retire-dialog"))).toBeNull();
    await focused(reportBuilderDeckTestId("deck-b", "retire"));

    await user.click(deckControl("deck-b", "retire"));
    await user.click(byId(reportBuilderTestId("deck-retire-confirm")));
    await waitFor(() =>
      expect(rowTitles()).toEqual(["Alpha", "Charlie", "Bravo"]),
    );
    expect(lastCall(client.retire)?.slice(0, 3)).toEqual([
      incidentId,
      "deck-b",
      { client_txn_id: expect.stringMatching(/\S/), base_draft_version: 7 },
    ]);
    expect(services.announce).not.toHaveBeenCalled();
    await focused(reportBuilderDeckTestId("deck-b", "open"));

    await user.click(deckControl("deck-c", "retire"));
    await user.click(byId(reportBuilderTestId("deck-retire-confirm")));
    await focused(reportBuilderDeckTestId("deck-c", "open"));

    await user.click(deckControl("deck-a", "retire"));
    await user.click(byId(reportBuilderTestId("deck-retire-confirm")));
    await focused(reportBuilderDeckTestId("deck-a", "open"));
    expect(rowTitles()).toHaveLength(3);
    expect(screen.queryByRole("button", { name: /^Retire / })).toBeNull();
  });

  it("shows that the deck changed after a version conflict and retires its current version on a second confirmation", async () => {
    const client = fakeClient();
    client.list.mockResolvedValueOnce(page([alpha]));
    client.retire
      .mockResolvedValueOnce(versionConflict())
      .mockResolvedValueOnce(
        ok(resource({ ...alpha, retired_at: "2026-12-17T10:00:00Z" })),
      );
    client.read.mockResolvedValueOnce(
      ok(resource({ ...alpha, title: "Alpha final", draft_version: 4 })),
    );
    const { user } = setup(client);
    await user.click(
      await screen.findByTestId(reportBuilderDeckTestId("deck-a", "retire")),
    );
    await user.click(byId(reportBuilderTestId("deck-retire-confirm")));
    const dialog = byId(reportBuilderTestId("deck-retire-dialog"));
    await within(dialog).findByText(
      "This deck changed since the list was read. Retire it as it is now?",
    );
    expect(dialog.textContent).toContain("Alpha final");
    await user.click(byId(reportBuilderTestId("deck-retire-confirm")));
    await waitFor(() =>
      expect(queryById(reportBuilderTestId("deck-retire-dialog"))).toBeNull(),
    );
    expect(client.retire.mock.calls.map((call) => call[2])).toEqual([
      expect.objectContaining({ base_draft_version: 3 }),
      expect.objectContaining({ base_draft_version: 4 }),
    ]);
  });
});

describe("deck list refused changes", () => {
  it("reports a refused retire to the shell, closes the dialog, says so assertively and reads the list again once access is confirmed", async () => {
    const client = fakeClient();
    client.list
      .mockResolvedValueOnce(page([alpha, bravo]))
      .mockResolvedValueOnce(page([alpha, bravo]));
    client.retire.mockResolvedValueOnce(refusal(403, "authorization_denied"));
    const { services, user, confirmAccess } = setup(client);
    await user.click(
      await screen.findByTestId(reportBuilderDeckTestId("deck-a", "retire")),
    );
    await user.click(byId(reportBuilderTestId("deck-retire-confirm")));
    const message = await screen.findByText(
      "You do not have access to change these decks.",
    );
    expect(message.getAttribute("role")).toBe("alert");
    expect(services.onAuthorizationDenied).toHaveBeenCalledTimes(1);
    expect(queryById(reportBuilderTestId("deck-retire-dialog"))).toBeNull();
    // Nothing is read while the shell confirms access.
    expect(client.list).toHaveBeenCalledTimes(1);
    confirmAccess();
    await waitFor(() => expect(client.list).toHaveBeenCalledTimes(2));
    expect(rowTitles()).toEqual(["Alpha", "Bravo"]);
    await focused(reportBuilderDeckTestId("deck-a", "retire"));
  });
});

describe("deck list states", () => {
  it("shows an operational empty state whose primary action is Create for editors", async () => {
    const client = fakeClient();
    client.list.mockResolvedValueOnce(page([]));
    const { user } = setup(client);
    const empty = await screen.findByTestId(
      reportBuilderTestId("deck-list-empty"),
    );
    const create = within(empty).getByTestId(
      reportBuilderTestId("deck-create"),
    );
    expect(create.getAttribute("data-ct-tone")).toBe("primary");
    expect(
      screen.getAllByTestId(reportBuilderTestId("deck-create")),
    ).toHaveLength(1);
    await user.click(create);
    expect(queryById(reportBuilderTestId("deck-create-dialog"))).not.toBeNull();
  });

  it("shows a compact status region with no create action for viewers", async () => {
    const client = fakeClient();
    client.list.mockResolvedValueOnce(page([]));
    setup(client, false);
    const empty = await screen.findByTestId(
      reportBuilderTestId("deck-list-empty"),
    );
    expect(empty.getAttribute("role")).toBe("status");
    expect(empty.textContent).toBe("No decks.");
    expect(within(empty).queryAllByRole("button")).toHaveLength(0);
    expect(queryById(reportBuilderTestId("deck-create"))).toBeNull();
  });

  it("shows a loading status line and no rows until the first page arrives", async () => {
    const client = fakeClient();
    let arrive = (_: unknown) => {};
    client.list.mockReturnValueOnce(
      new Promise((resolve) => {
        arrive = resolve;
      }),
    );
    setup(client);
    const list = byId(reportBuilderTestId("deck-list"));
    expect(within(list).getByText("Loading decks…").getAttribute("role")).toBe(
      "status",
    );
    expect(within(list).queryAllByRole("listitem")).toHaveLength(0);
    arrive(page([alpha]));
    await waitFor(() => expect(rowTitles()).toEqual(["Alpha"]));
    expect(within(list).queryByText("Loading decks…")).toBeNull();
  });

  it("shows an error with Retry when the list is unavailable, and Retry reads it again", async () => {
    const client = fakeClient();
    client.list
      .mockResolvedValueOnce(refusal(503, "service_unavailable"))
      .mockResolvedValueOnce(page([alpha]));
    const { user } = setup(client);
    const error = await screen.findByRole("alert");
    expect(error.textContent).toContain("temporarily unavailable");
    await user.click(within(error).getByRole("button", { name: "Retry" }));
    await waitFor(() => expect(rowTitles()).toEqual(["Alpha"]));
    expect(client.list).toHaveBeenCalledTimes(2);
  });

  it("reports a refused read to the shell, shows a restrained message with no action, and reads again once access is confirmed", async () => {
    // The list declares no 403: lost incident access is 404 incident_not_found.
    for (const refused of [
      refusal(401, "session_required"),
      refusal(404, "incident_not_found"),
    ]) {
      const client = fakeClient();
      client.list
        .mockResolvedValueOnce(refused)
        .mockResolvedValueOnce(page([alpha]));
      const { services, confirmAccess } = setup(client);
      const message = await screen.findByText(
        "You do not have access to these decks.",
      );
      expect(message.getAttribute("role")).toBe("alert");
      expect(services.onAuthorizationDenied).toHaveBeenCalledTimes(1);
      expect(
        within(byId(reportBuilderTestId("deck-list"))).queryAllByRole("button"),
      ).toHaveLength(0);
      expect(client.list).toHaveBeenCalledTimes(1);
      confirmAccess();
      await waitFor(() => expect(rowTitles()).toEqual(["Alpha"]));
      cleanup();
    }
  });

  it("reads again at once when the shell drops a refused read's report as obsolete", async () => {
    const client = fakeClient();
    client.list
      .mockResolvedValueOnce(refusal(401, "session_required"))
      .mockResolvedValueOnce(page([alpha]));
    const { services } = setup(client, true, { dropsReports: true });
    await waitFor(() => expect(rowTitles()).toEqual(["Alpha"]));
    expect(services.onAuthorizationDenied).toHaveBeenCalledTimes(1);
    expect(client.list).toHaveBeenCalledTimes(2);
  });

  it("reads the list once announced changes pause, keeping the rows and showing Refreshing only when a read takes a moment", async () => {
    const client = fakeClient();
    let arrive = (_: unknown) => {};
    client.list
      .mockResolvedValueOnce(page([alpha, bravo]))
      .mockReturnValueOnce(
        new Promise((resolve) => {
          arrive = resolve;
        }),
      )
      .mockResolvedValueOnce(page([charlie]));
    const { announce } = setup(client);
    await waitFor(() => expect(rowTitles()).toEqual(["Alpha", "Bravo"]));
    vi.useFakeTimers({ toFake: ["setTimeout", "clearTimeout"] });
    try {
      announce("deck-b", "saved");
      announce("deck-a", "saved");
      announce("deck-b", "renamed");
      await act(() => vi.advanceTimersByTimeAsync(deckChangePause - 1));
      expect(client.list).toHaveBeenCalledTimes(1);
      await act(() => vi.advanceTimersByTimeAsync(1));
      expect(client.list).toHaveBeenCalledTimes(2);
      expect(rowTitles()).toEqual(["Alpha", "Bravo"]);
      expect(screen.queryByText("Refreshing decks…")).toBeNull();
      await act(() => vi.advanceTimersByTimeAsync(refreshStatusDelay));
      expect(screen.getByText("Refreshing decks…")).toBeTruthy();
      await act(async () =>
        arrive(page([{ ...bravo, title: "Bravo two" }, alpha])),
      );
      expect(rowTitles()).toEqual(["Bravo two", "Alpha"]);
      expect(screen.queryByText("Refreshing decks…")).toBeNull();
      announce("*", "reset_required");
      await act(() => vi.advanceTimersByTimeAsync(deckChangePause));
      expect(rowTitles()).toEqual(["Charlie"]);
      expect(client.list).toHaveBeenCalledTimes(3);
    } finally {
      vi.useRealTimers();
    }
  });
});
