import type { DeckDocument, Slide } from "@cartulary/slide-kit";
import {
  reportBuilderBlockTestId,
  reportBuilderSlideTestId,
  reportBuilderTestId,
} from "@cartulary/ui-contracts";
import {
  act,
  cleanup,
  fireEvent,
  render,
  screen,
  within,
} from "@testing-library/react";
import { afterEach, beforeEach, describe, expect, it, vi } from "vitest";

import type { EvidencePreviewClient } from "../../services/evidencePreviewClient";
import type { IncidentRecord } from "../../services/incidentRecordCatalog";
import type {
  DeckReadResult,
  DeckSaveResult,
  ReportCompositionClient,
} from "../../services/reportCompositionClient";
import type { MenuEntry, MenuOrigin } from "../../shared/controls/MenuButton";
import { operationRejection } from "../../testing/fetchMockTestSupport";
import {
  BuilderContext,
  type BuilderDeckChange,
  type BuilderServices,
} from "../builderContext";
import { builderServices } from "../drawer/drawerTestSupport";
import { type DrawingAction, readableFlowchart } from "../editor/drawingEdits";
import type {
  CanvasInsertion,
  DrawingInsertion,
  DrawingState,
} from "../editor/SlideEditor";
import { focusKey, focusTarget } from "../focusTargets";
import type { DeckEdit } from "../model/DeckController";
import { deleteBlock, setSlideTitle } from "../model/deckEdits";
import {
  accountId,
  compositionId,
  deck,
  diagram,
  image,
  incidentId,
  paragraph,
  resource,
  slide,
  styled,
  text,
  wordsOf,
} from "../model/deckModelTestSupport";
import { OpenDecks } from "../model/openDecks";
import { recoveryKey, writeRecovery } from "../model/recovery";
import { plainContent } from "../model/slideText";
import { OpenDeck } from "./OpenDeck";

// The other regions render nothing until their owners finish; these stand-ins
// keep the props the open deck hands them and offer their callbacks.
const regions = vi.hoisted(() => ({
  editor: null as null | Record<string, unknown>,
  blockDrawer: null as null | Record<string, unknown>,
  picker: null as null | Record<string, unknown>,
  incident: null as null | Record<string, unknown>,
  exportPanel: null as null | Record<string, unknown>,
  // Where the canvas stand-in says an added block goes.
  insertPlace: { row: 0, column: 0, index: 0 },
  // The flowchart the canvas stand-in says is edited as a drawing.
  drawing: null as unknown,
}));

vi.mock("../editor/SlideEditor", () => ({
  SlideEditor: (props: {
    slide: Slide;
    step: number;
    writable: boolean;
    onSelectBlock: (blockId: string | null) => void;
    onEditBlock: () => void;
    insertionRef?: { current: unknown };
  }) => {
    regions.editor = props;
    if (props.insertionRef)
      props.insertionRef.current = {
        slideId: props.slide.slide_id,
        place: regions.insertPlace,
        blockId: null,
        drawing: regions.drawing,
      };
    return (
      <div
        data-editor-slide={props.slide.slide_id}
        data-step={props.step}
        data-writable={String(props.writable)}
      >
        {/* As in the ribbon: opens the drawer on the selected block. */}
        <button type="button" onClick={props.onEditBlock}>
          Edit block
        </button>
        {props.slide.rows.flatMap((row) =>
          row.columns.flatMap((column) =>
            // As on the canvas: the block's wrapper holds its Select button.
            column.blocks.map((block) => (
              <div
                key={block.block_id}
                data-testid={reportBuilderBlockTestId(block.block_id)}
              >
                <button
                  data-testid={reportBuilderBlockTestId(
                    block.block_id,
                    "select",
                  )}
                  {...focusTarget(focusKey.block(block.block_id))}
                  type="button"
                  onClick={() => props.onSelectBlock(block.block_id)}
                >
                  {block.block_id}
                </button>
              </div>
            )),
          ),
        )}
      </div>
    );
  },
}));
vi.mock("../editor/BlockDrawer", () => ({
  BlockDrawer: (props: {
    blockId: string;
    onReplaceImage: (blockId: string) => void;
  }) => {
    regions.blockDrawer = props;
    return (
      <button type="button" onClick={() => props.onReplaceImage(props.blockId)}>
        Replace image
      </button>
    );
  },
}));
vi.mock("../drawer/ScreenshotPicker", () => ({
  ScreenshotPicker: (props: Record<string, unknown>) => {
    regions.picker = props;
    return <p>Picker</p>;
  },
}));
vi.mock("../drawer/IncidentPanel", () => ({
  IncidentPanel: (props: Record<string, unknown>) => {
    regions.incident = props;
    return <p>Incident panel</p>;
  },
}));
vi.mock("../drawer/ExportPanel", () => ({
  ExportPanel: (props: Record<string, unknown>) => {
    regions.exportPanel = props;
    return <p>Export panel</p>;
  },
}));
vi.mock("../view/SlideView", () => ({
  SlideView: (props: { slide: Slide; step: number }) => (
    <div data-step={props.step} data-view-slide={props.slide.slide_id} />
  ),
}));

const testId = reportBuilderTestId;
// What a menu hands an item chosen from it; these tests choose items directly.
const noOrigin: MenuOrigin = { at: { x: 0, y: 0 }, returnFocus: null };
const recordA = "50000000-0000-4000-8000-0000000000a1";
const recordB = "50000000-0000-4000-8000-0000000000b2";
// Each record's file, as Evidence's preview handle names it; records in
// `unnamedFiles` have a file Evidence names no SHA-256 for.
const fileOf = (recordId: string) =>
  recordId
    .slice(-2)
    .repeat(32)
    .replace(/[^0-9a-f]/g, "0");
const unnamedFiles = new Set<string>();
const previews: EvidencePreviewClient = {
  issue: async (recordId) => ({
    kind: "issued",
    handle: {
      recordId,
      incidentId,
      previewKind: "image_inline",
      sha256: unnamedFiles.has(recordId) ? null : fileOf(recordId),
      href: "/api/v1/evidence-handles/preview-token",
    },
  }),
  read: async () => ({ kind: "failed" }),
};

type Change = Parameters<Parameters<BuilderServices["onDeckChange"]>[0]>[0];

/** The deck routes as plain functions; `version` grows with each save. */
function fakeClient(document: DeckDocument) {
  const state = { document, version: 1, title: "Deck" };
  const read = vi.fn(
    async (): Promise<DeckReadResult> => ({
      ok: true,
      status: 200,
      payload: resource(state.document, state.version, { title: state.title }),
    }),
  );
  const save = vi.fn(
    async (
      _incident: string,
      _composition: string,
      request: { title?: string; document?: DeckDocument },
    ): Promise<DeckSaveResult> => {
      if (request.document) state.document = request.document;
      if (request.title !== undefined) state.title = request.title;
      state.version += 1;
      return {
        ok: true,
        status: 200,
        payload: resource(state.document, state.version, {
          title: state.title,
        }),
      };
    },
  );
  const stored = (): DeckSaveResult => ({
    ok: true,
    status: 200,
    payload: resource(state.document, state.version, { title: state.title }),
  });
  return {
    state,
    read,
    save,
    stored,
    client: { read, save } as unknown as ReportCompositionClient,
  };
}

function setup(
  options: {
    document?: DeckDocument;
    writable?: boolean;
    /** The Incident panel's record catalog. */
    records?: BuilderServices["records"];
    /** Programs the routes before the deck opens. */
    prepare?: (server: ReturnType<typeof fakeClient>) => void;
    /** The host ignores reports, as it does one its authority already passed. */
    ignoresReports?: boolean;
  } = {},
) {
  const server = fakeClient(
    options.document ??
      deck(
        slide("s_a", [text("b_a", "first")]),
        slide("s_b", [text("b_b", "second")]),
        slide("s_c", [text("b_c", "third")]),
      ),
  );
  options.prepare?.(server);
  const listeners = new Set<(change: BuilderDeckChange) => void>();
  const announce = vi.fn();
  const onClose = vi.fn();
  // The host as the shell behaves: a report of doubtful access suspends the
  // incident's authority until the test confirms it with renderAgain.
  let role = options.writable ?? true;
  const onAuthorizationDenied = vi.fn(() => {
    if (!options.ignoresReports) renderAgain(role, true);
  });
  const observedClient: ReportCompositionClient = {
    ...server.client,
    async read(...args) {
      const answer = await server.client.read(...args);
      if (answer.status === 401) onAuthorizationDenied();
      return answer;
    },
  };
  // The incident's retained authority, which open decks follow by themselves.
  let suspended = false;
  const followers = new Set<() => void>();
  const decks = new OpenDecks({
    accountId,
    authority: {
      getSnapshot: () => ({
        phase: suspended ? "suspended" : "current",
        role: role ? "editor" : "viewer",
      }),
      begin: () => null,
      subscribe: (listener) => {
        followers.add(listener);
        return () => followers.delete(listener);
      },
    },
    client: observedClient,
    incidentId,
    storage: window.sessionStorage,
  });
  const { slideView } = builderServices({ previews });
  const services = (
    writable = options.writable ?? true,
    accessSuspended = false,
  ): BuilderServices => ({
    incidentId,
    accountId,
    writable,
    accessSuspended,
    client: observedClient,
    previews,
    evidence: { page: vi.fn(), read: vi.fn() },
    records: options.records ?? { search: vi.fn(), read: vi.fn() },
    slideView,
    announce,
    onDeckChange: (listener) => {
      listeners.add(listener);
      return () => listeners.delete(listener);
    },
    onAuthorizationDenied,
  });
  const tree = (value: BuilderServices) => (
    <BuilderContext.Provider value={value}>
      <OpenDeck compositionId={compositionId} decks={decks} onClose={onClose} />
    </BuilderContext.Provider>
  );
  let view = render(tree(services()));
  const renderAgain = (writable?: boolean, accessSuspended = false) => {
    role = writable ?? role;
    suspended = accessSuspended;
    act(() => {
      for (const each of [...followers]) each();
    });
    view.rerender(tree(services(role, accessSuspended)));
  };
  return {
    server,
    unmount: () => view.unmount(),
    /** Shows the deck in a new view of the same incident. */
    show: () => {
      view = render(tree(services(role)));
    },
    announce,
    onAuthorizationDenied,
    onClose,
    /** Renders the workspace again; `accessSuspended` while access is confirmed. */
    renderAgain,
    emit: (change: Change) =>
      act(() => {
        for (const each of listeners) each(change);
      }),
  };
}

async function opened(options: Parameters<typeof setup>[0] = {}) {
  const context = setup(options);
  await screen.findByTestId(testId("header"));
  return context;
}

const editor = () =>
  regions.editor as unknown as {
    slide: Slide;
    step: number;
    writable: boolean;
    change: (edit: DeckEdit) => unknown;
    onSelectBlock: (blockId: string | null) => void;
    onStep: (step: number) => void;
    onInsertImage: (place: {
      row: number;
      column: number;
      index: number;
    }) => void;
    onDropRecord: (
      at: { x: number; y: number },
      insertion: CanvasInsertion,
    ) => void;
    onDrawing: (drawing: DrawingState | null) => void;
  };
const incident = () =>
  regions.incident as unknown as {
    initialKind: string;
    slideEvents: readonly string[];
    recordInsertions: (record: IncidentRecord) => readonly MenuEntry[];
    onInsertScreenshot: (recordId: string) => void;
    onDragRecord: (drag: unknown) => void;
    writable: boolean;
    onDraftMap: (eventIds: readonly string[]) => Promise<boolean>;
  };
const listedTitles = () =>
  within(screen.getByTestId(testId("slide-list")))
    .getAllByRole("button", { name: /^\d/ })
    .map((button) => button.textContent);
/** A control's accessible name: an icon button's is its label. */
const nameOf = (button: HTMLElement) =>
  button.getAttribute("aria-label") ?? button.textContent;
/** The icon a control draws before its label, or alone: its first node. */
const iconOf = (button: HTMLElement) =>
  button.firstChild instanceof Element
    ? button.firstChild.getAttribute("data-icon")
    : null;
const slideIds = () =>
  [...screen.getByTestId(testId("slide-list")).children].map((item) =>
    item.getAttribute("data-testid"),
  );
const select = (slideId: string) =>
  fireEvent.click(
    screen.getByTestId(reportBuilderSlideTestId(slideId, "select")),
  );
/** Opens the ribbon's Slide menu on the selected slide. */
const openSlideMenu = () => {
  fireEvent.click(screen.getByTestId(testId("slide-menu")));
  return screen.getByTestId(testId("slide-menu")).nextElementSibling;
};
/** Chooses one of the selected slide's actions from the Slide menu. */
const slideAction = (
  slideId: string,
  action: "copy" | "copy-dim" | "delete" | "move-earlier" | "move-later",
) => {
  openSlideMenu();
  fireEvent.click(
    screen.getByTestId(reportBuilderSlideTestId(slideId, action)),
  );
};
const setTitle = (slideId: string, title: string) =>
  act(() => {
    editor().change((document) => setSlideTitle(document, slideId, title));
  });

beforeEach(() => {
  window.sessionStorage.clear();
  regions.editor = null;
  regions.blockDrawer = null;
  regions.picker = null;
  regions.incident = null;
  regions.exportPanel = null;
  regions.insertPlace = { row: 0, column: 0, index: 0 };
  regions.drawing = null;
});
afterEach(() => {
  cleanup();
  vi.useRealTimers();
  vi.restoreAllMocks();
  window.sessionStorage.clear();
});

describe("open deck states", () => {
  it("shows loading until the deck is read, then the header, the slide list and the first slide on the canvas", async () => {
    const context = setup();
    expect(screen.getByTestId(testId("status")).textContent).toBe(
      "Loading the deck",
    );
    await screen.findByTestId(testId("header"));
    expect(context.server.read).toHaveBeenCalledWith(
      incidentId,
      compositionId,
      expect.any(AbortSignal),
    );
    expect(screen.getByTestId(testId("title")).textContent).toBe("Deck");
    expect(listedTitles()).toEqual([
      "1Untitled slide",
      "2Untitled slide",
      "3Untitled slide",
    ]);
    expect(editor().slide.slide_id).toBe("s_a");
    expect(editor().step).toBe(1);
    expect(
      screen
        .getByTestId(reportBuilderSlideTestId("s_a", "select"))
        .getAttribute("aria-current"),
    ).toBe("true");
  });

  it("offers Retry when the deck cannot be opened and reads it again", async () => {
    const context = setup({
      prepare: (server) =>
        server.read.mockResolvedValueOnce(
          operationRejection({
            code: "invalid_pagination_request",
            status: 400,
          }),
        ),
    });
    await screen.findByRole("button", { name: "Retry" });
    expect(screen.getByTestId(testId("status")).textContent).toBe(
      "The deck could not be opened.",
    );
    fireEvent.click(screen.getByRole("button", { name: "Retry" }));
    await screen.findByTestId(testId("header"));
    expect(context.server.read).toHaveBeenCalledTimes(2);
  });

  it("says a deck that is gone is no longer available and goes back to decks", async () => {
    const context = setup({
      prepare: (server) =>
        server.read.mockResolvedValueOnce(
          operationRejection({ code: "not_found", status: 404 }),
        ),
    });
    await screen.findByText("This deck is no longer available.");
    fireEvent.click(screen.getByTestId(testId("back")));
    expect(context.onClose).toHaveBeenCalledOnce();
  });

  it("shows nothing of the deck while access is confirmed, and resumes when the host confirms it", async () => {
    const context = setup({
      prepare: (server) =>
        server.read.mockResolvedValueOnce(
          operationRejection({ code: "session_required", status: 401 }),
        ),
    });
    await screen.findByText("Checking access.");
    expect(context.onAuthorizationDenied).toHaveBeenCalledOnce();
    expect(screen.queryByTestId(testId("header"))).toBeNull();
    expect(screen.queryByTestId(testId("slide-list"))).toBeNull();
    // While the host still confirms access, nothing is read.
    context.renderAgain(true, true);
    expect(context.server.read).toHaveBeenCalledOnce();
    context.renderAgain(true);
    await screen.findByTestId(testId("header"));
    expect(context.server.read).toHaveBeenCalledTimes(2);
  });

  it("reads again at once when the host ignores a report its authority already passed", async () => {
    const context = setup({
      ignoresReports: true,
      prepare: (server) =>
        server.read.mockResolvedValueOnce(
          operationRejection({ code: "session_required", status: 401 }),
        ),
    });
    await screen.findByTestId(testId("header"));
    expect(context.onAuthorizationDenied).toHaveBeenCalledOnce();
    expect(context.server.read).toHaveBeenCalledTimes(2);
  });

  it("conceals the deck when an announced change says access was lost and asks the host to confirm it", async () => {
    const context = await opened();
    context.emit({
      changeKind: "remove",
      reasonCode: "authorization_lost",
      resourceId: "*",
    });
    expect(screen.getByText("Checking access.")).toBeTruthy();
    expect(context.onAuthorizationDenied).toHaveBeenCalledOnce();
    context.renderAgain(true);
    await screen.findByTestId(testId("header"));
  });

  it("saves the last edit when the deck is closed right after it, and shows the deck still being saved when it opens again", async () => {
    const context = await opened();
    let answer = () => {};
    context.server.save.mockImplementationOnce(
      () =>
        new Promise((resolve) => {
          answer = () => resolve(context.server.stored());
        }),
    );
    await setTitle("s_a", "Last words");
    context.unmount();
    expect(context.server.save).toHaveBeenCalledOnce();
    expect(
      context.server.save.mock.calls[0]?.[2].document?.slides[0]?.title,
    ).toBe("Last words");
    context.show();
    expect(editor().slide.title).toBe("Last words");
    expect(
      screen.getByTestId(testId("save-state")).getAttribute("data-save-state"),
    ).toBe("syncing");
    // The deck was never read again: the view took back the open one.
    expect(context.server.read).toHaveBeenCalledOnce();
    context.unmount();
    await act(async () => answer());
    await vi.waitFor(() => expect(window.sessionStorage).toHaveLength(0));
  });

  it("takes a new role when the context's writable changes", async () => {
    const context = await opened();
    expect(screen.getByTestId(testId("undo"))).toBeTruthy();
    context.renderAgain(false);
    await screen.findByRole("button", { name: "Past exports" });
    expect(screen.queryByTestId(testId("undo"))).toBeNull();
    expect(editor().writable).toBe(false);
    context.renderAgain(true);
    await screen.findByTestId(testId("undo"));
    expect(editor().writable).toBe(true);
  });

  it("shows why saving stopped and turns read-only when the deck is retired with unsaved work", async () => {
    const context = await opened();
    context.server.save.mockImplementation(() => new Promise(() => {}));
    await setTitle("s_a", "Kept");
    context.emit({
      changeKind: "remove",
      reasonCode: "soft_deleted",
      resourceId: compositionId,
    });
    expect(screen.getByTestId(testId("save-problem")).textContent).toBe(
      "This deck was retired. Your unsaved changes are kept in this tab.",
    );
    expect(screen.queryByTestId(testId("undo"))).toBeNull();
    expect(screen.queryByTestId(testId("slide-add"))).toBeNull();
    expect(editor().writable).toBe(false);
  });

  it("says a retired deck without unsaved work was retired", async () => {
    const context = await opened();
    context.emit({
      changeKind: "remove",
      reasonCode: "soft_deleted",
      resourceId: compositionId,
    });
    await screen.findByText("This deck was retired.");
    expect(screen.queryByTestId(testId("save-problem"))).toBeNull();
    expect(screen.queryByTestId(testId("export"))).toBeNull();
  });

  it("cautions that unsaved work is kept only in this page when the tab's storage refuses it", async () => {
    await opened();
    vi.spyOn(Storage.prototype, "setItem").mockImplementation(() => {
      throw new DOMException("full", "QuotaExceededError");
    });
    await setTitle("s_a", "One");
    expect(
      screen.getByText("Unsaved work is kept only in this page."),
    ).toBeTruthy();
  });

  it("shows its own refusals near the canvas, and leaves the canvas's and drawer's refusals to them", async () => {
    await opened();
    const line = screen.getByTestId(testId("refusal"));
    // The canvas gets the refusal back to show; the shell shows nothing.
    let refused: unknown = null;
    act(() => {
      refused = editor().change((document) =>
        setSlideTitle(document, "s_a", "bad\u0001title"),
      );
    });
    expect(refused).toMatchObject({
      message: "A slide title cannot hold line breaks or control characters.",
    });
    expect(line.textContent).toBe("");
    // A refusal of the shell's own action shows, until a change goes through.
    fireEvent.click(screen.getByTestId(testId("title")));
    fireEvent.change(screen.getByTestId(testId("title-input")), {
      target: { value: "bad\u0001" },
    });
    fireEvent.keyDown(screen.getByTestId(testId("title-input")), {
      key: "Enter",
    });
    expect(line.textContent).toBe(
      "A deck title cannot hold line breaks or control characters.",
    );
    await setTitle("s_a", "Good");
    expect(line.textContent).toBe("");
  });
});

describe("open deck header", () => {
  it("gives editors Back, the title, the save state, Undo, Redo, Present and Export PDF", async () => {
    await opened();
    const header = screen.getByTestId(testId("header"));
    expect(within(header).getAllByRole("button").map(nameOf)).toEqual([
      "Back to decks",
      "Deck",
      "Undo",
      "Redo",
      "Present",
      "Export PDF",
    ]);
    // Undo and Redo are icon-only: the label is the name and the tooltip.
    for (const [name, label] of [
      ["undo", "Undo"],
      ["redo", "Redo"],
    ] as const) {
      const button = screen.getByTestId(testId(name));
      expect(button.textContent).toBe("");
      expect(iconOf(button)).toBe(name);
      expect(button.title).toBe(label);
    }
    // The ribbon's own commands each draw an icon before the label.
    expect(
      within(screen.getByTestId(testId("ribbon")))
        .getAllByRole("button")
        .map((button) => [button.textContent, iconOf(button)]),
    ).toEqual([
      ["New slide", "add_slide"],
      ["Starter slide", "starter_slide"],
      ["Slide", "slide"],
      ["Incident", "incident_records"],
    ]);
    expect(screen.getByTestId(testId("save-state")).textContent).toBe("Saved");
    // With nothing to undo or redo, both say unavailable, are no tab stop
    // and do nothing.
    for (const name of ["undo", "redo"] as const) {
      const button = screen.getByTestId(testId(name)) as HTMLButtonElement;
      expect(button.disabled).toBe(true);
      expect(button.getAttribute("aria-disabled")).toBe("true");
      fireEvent.click(button);
    }
    expect(screen.getByTestId(testId("refusal")).textContent).toBe("");
    expect(listedTitles()).toHaveLength(3);
    expect(
      screen.getByTestId(testId("present")).hasAttribute("aria-disabled"),
    ).toBe(false);
  });

  it("gives viewers Present and Past exports, and no edit controls", async () => {
    await opened({ writable: false });
    const header = screen.getByTestId(testId("header"));
    expect(
      within(header)
        .getAllByRole("button")
        .map((button) => button.textContent),
    ).toEqual(["Back to decks", "Present", "Past exports"]);
    expect(screen.getByTestId(testId("title")).tagName).toBe("H2");
    expect(screen.queryByTestId(testId("slide-add"))).toBeNull();
    expect(
      screen.queryByTestId(reportBuilderSlideTestId("s_a", "delete")),
    ).toBeNull();
    expect(editor().writable).toBe(false);
    fireEvent.click(screen.getByRole("button", { name: "Past exports" }));
    expect(regions.exportPanel).toMatchObject({ writable: false });
    expect(
      within(screen.getByTestId(testId("drawer"))).getByRole("heading")
        .textContent,
    ).toBe("Past exports");
  });

  it("renames in place: Enter commits, Escape leaves keeping the text, a refused title stays in the editor", async () => {
    const context = await opened();
    fireEvent.click(screen.getByTestId(testId("title")));
    const input = screen.getByTestId(testId("title-input")) as HTMLInputElement;
    expect(document.activeElement).toBe(input);
    fireEvent.change(input, { target: { value: "Findings" } });
    fireEvent.keyDown(input, { key: "Enter" });
    expect(screen.queryByTestId(testId("title-input"))).toBeNull();
    expect(screen.getByTestId(testId("title")).textContent).toBe("Findings");
    expect(document.activeElement).toBe(screen.getByTestId(testId("title")));

    fireEvent.click(screen.getByTestId(testId("title")));
    fireEvent.change(screen.getByTestId(testId("title-input")), {
      target: { value: "Findings, final" },
    });
    fireEvent.keyDown(screen.getByTestId(testId("title-input")), {
      key: "Escape",
    });
    expect(screen.getByTestId(testId("title")).textContent).toBe(
      "Findings, final",
    );
    expect(document.activeElement).toBe(screen.getByTestId(testId("title")));

    fireEvent.click(screen.getByTestId(testId("title")));
    fireEvent.change(screen.getByTestId(testId("title-input")), {
      target: { value: "bad\u0001" },
    });
    fireEvent.keyDown(screen.getByTestId(testId("title-input")), {
      key: "Enter",
    });
    expect(screen.getByTestId(testId("title-input"))).toBeTruthy();
    expect(screen.getByTestId(testId("refusal")).textContent).toBe(
      "A deck title cannot hold line breaks or control characters.",
    );
    expect(context.server.state.title).toBe("Deck");
  });

  it("shows the save state as Saved, Syncing and Conflict, with the slides waiting, and announces each change", async () => {
    vi.useFakeTimers({ toFake: ["setTimeout", "clearTimeout", "performance"] });
    const context = setup();
    await act(() => vi.advanceTimersByTimeAsync(0));
    const label = () => screen.getByTestId(testId("save-state")).textContent;
    // The header names what its label is about, in one phrase.
    const phrase = () =>
      screen.getByTestId(testId("save-state")).parentElement?.textContent;
    expect(label()).toBe("Saved");
    expect(phrase()).toBe("Deck Saved");
    await setTitle("s_a", "Mine");
    // Syncing and Saved are announced in the save state's own polite region,
    // never in the region the builder's actions share.
    const saveRegion = screen.getByTestId(testId("save-announcement"));
    expect(saveRegion.getAttribute("aria-live")).toBe("polite");
    expect(label()).toBe("Syncing");
    expect(saveRegion.textContent).toBe("Syncing changes");
    await act(() => vi.advanceTimersByTimeAsync(2_000));
    expect(context.server.save).toHaveBeenCalledOnce();
    expect(label()).toBe("Saved");
    expect(saveRegion.textContent).toBe("Saved");
    expect(context.announce).not.toHaveBeenCalledWith(
      "Syncing changes",
      expect.anything(),
    );
    expect(context.announce).not.toHaveBeenCalledWith(
      "Saved",
      expect.anything(),
    );

    // Another analyst retitled the same slide: the next save conflicts.
    await setTitle("s_a", "Mine again");
    context.server.save.mockResolvedValueOnce(
      operationRejection(
        { code: "conflict", status: 409 },
        { code: "composition_draft_version_conflict" },
      ),
    );
    context.server.state.document = deck(
      { ...slide("s_a", [text("b_a", "first")]), title: "Theirs" },
      slide("s_b", [text("b_b", "second")]),
      slide("s_c", [text("b_c", "third")]),
    );
    context.server.state.version = 3;
    await act(() => vi.advanceTimersByTimeAsync(2_000));
    expect(label()).toBe("Conflict");
    expect(screen.getByText("1 slide waiting")).toBeTruthy();
    expect(context.announce).toHaveBeenLastCalledWith(
      "Conflict. 1 unresolved",
      "assertive",
    );
  });

  it("undoes and redoes from the buttons and from Ctrl+Z, Ctrl+Shift+Z and Ctrl+Y outside text fields", async () => {
    await opened();
    const firstTitle = () => listedTitles()[0];
    const undo = screen.getByTestId(testId("undo")) as HTMLButtonElement;
    const redo = screen.getByTestId(testId("redo")) as HTMLButtonElement;
    await setTitle("s_a", "Changed");
    expect(firstTitle()).toBe("1Changed");
    expect(undo.hasAttribute("aria-disabled")).toBe(false);
    fireEvent.click(undo);
    expect(firstTitle()).toBe("1Untitled slide");
    expect(redo.hasAttribute("aria-disabled")).toBe(false);
    fireEvent.click(redo);
    expect(firstTitle()).toBe("1Changed");

    const back = screen.getByTestId(testId("back"));
    fireEvent.keyDown(back, { key: "z", ctrlKey: true });
    expect(firstTitle()).toBe("1Untitled slide");
    fireEvent.keyDown(back, { key: "Z", ctrlKey: true, shiftKey: true });
    expect(firstTitle()).toBe("1Changed");
    fireEvent.keyDown(back, { key: "z", ctrlKey: true });
    fireEvent.keyDown(back, { key: "y", ctrlKey: true });
    expect(firstTitle()).toBe("1Changed");

    // In a text field the keys belong to the field.
    fireEvent.click(screen.getByTestId(testId("title")));
    fireEvent.keyDown(screen.getByTestId(testId("title-input")), {
      key: "z",
      ctrlKey: true,
    });
    expect(firstTitle()).toBe("1Changed");
  });
});

describe("open deck slide list", () => {
  it("adds a blank slide after the selected one, selects it and focuses it", async () => {
    await opened();
    select("s_a");
    fireEvent.click(screen.getByTestId(testId("slide-add")));
    const ids = slideIds();
    expect(ids).toHaveLength(4);
    expect(ids[0]).toBe(reportBuilderSlideTestId("s_a"));
    expect(ids[2]).toBe(reportBuilderSlideTestId("s_b"));
    const added = screen.getByTestId(ids[1] as string);
    const button = within(added).getAllByRole("button")[0];
    expect(document.activeElement).toBe(button);
    expect(button?.getAttribute("aria-current")).toBe("true");
    expect(editor().slide.rows).toEqual([
      { height: null, columns: [{ width: 12, blocks: [] }] },
    ]);
  });

  it("adds a starter slide after the selected one", async () => {
    await opened();
    select("s_b");
    const toggle = screen.getByTestId(testId("slide-add-starter"));
    fireEvent.click(toggle);
    expect(toggle.getAttribute("aria-expanded")).toBe("true");
    fireEvent.click(screen.getByRole("menuitem", { name: "Text" }));
    expect(listedTitles()).toEqual([
      "1Untitled slide",
      "2Untitled slide",
      "3What we changed",
      "4Untitled slide",
    ]);
    expect(editor().slide.title).toBe("What we changed");
    expect(screen.queryByRole("menuitem", { name: "Text" })).toBeNull();
  });

  it("closes the starter list with Escape and returns focus to its button", async () => {
    await opened();
    const toggle = screen.getByTestId(testId("slide-add-starter"));
    fireEvent.click(toggle);
    expect(document.activeElement).toBe(
      screen.getByRole("menuitem", { name: "Full map" }),
    );
    fireEvent.keyDown(screen.getByRole("menuitem", { name: "Full map" }), {
      key: "Escape",
    });
    expect(screen.queryByRole("menuitem", { name: "Overlap" })).toBeNull();
    expect(document.activeElement).toBe(toggle);
  });

  it("copies the selected slide right after it", async () => {
    await opened();
    await setTitle("s_b", "Second");
    select("s_b");
    slideAction("s_b", "copy");
    expect(listedTitles()).toEqual([
      "1Untitled slide",
      "2Second",
      "3Second",
      "4Untitled slide",
    ]);
    const copy = slideIds()[2] as string;
    expect(copy).not.toBe(reportBuilderSlideTestId("s_b"));
    expect(document.activeElement).toBe(
      within(screen.getByTestId(copy)).getAllByRole("button")[0],
    );
  });

  it("deletes a slide and moves focus to the next slide, or to the previous one when it was last", async () => {
    await opened();
    select("s_b");
    slideAction("s_b", "delete");
    expect(slideIds()).toEqual([
      reportBuilderSlideTestId("s_a"),
      reportBuilderSlideTestId("s_c"),
    ]);
    expect(document.activeElement).toBe(
      screen.getByTestId(reportBuilderSlideTestId("s_c", "select")),
    );
    expect(editor().slide.slide_id).toBe("s_c");
    slideAction("s_c", "delete");
    expect(document.activeElement).toBe(
      screen.getByTestId(reportBuilderSlideTestId("s_a", "select")),
    );
    expect(editor().slide.slide_id).toBe("s_a");
  });

  it("reorders with Move earlier and Move later and announces the new place", async () => {
    const context = await opened();
    select("s_a");
    slideAction("s_a", "move-later");
    expect(slideIds()).toEqual(
      ["s_b", "s_a", "s_c"].map((id) => reportBuilderSlideTestId(id)),
    );
    expect(context.announce).toHaveBeenCalledWith("Slide 2 of 3", "polite");
    // The moved slide's thumbnail takes focus in its new place.
    const moved = screen.getByTestId(reportBuilderSlideTestId("s_a", "select"));
    expect(document.activeElement).toBe(moved);
    // Control and an arrow move the focused thumbnail's slide.
    fireEvent.keyDown(moved, { key: "ArrowUp", ctrlKey: true });
    expect(slideIds()).toEqual(
      ["s_a", "s_b", "s_c"].map((id) => reportBuilderSlideTestId(id)),
    );
    expect(context.announce).toHaveBeenCalledWith("Slide 1 of 3", "polite");
    expect(document.activeElement).toBe(moved);
    openSlideMenu();
    expect(
      screen
        .getByTestId(reportBuilderSlideTestId("s_a", "move-earlier"))
        .getAttribute("aria-disabled"),
    ).toBe("true");
    // The arrows alone move between slides.
    fireEvent.keyDown(moved, { key: "ArrowDown" });
    expect(document.activeElement).toBe(
      screen.getByTestId(reportBuilderSlideTestId("s_b", "select")),
    );
    expect(editor().slide.slide_id).toBe("s_b");
  });

  it("opens a thumbnail's context menu by right-click or Shift+F10 on its slide, adds a slide after it, and returns focus on Escape", async () => {
    await opened();
    const second = screen.getByTestId(
      reportBuilderSlideTestId("s_b", "select"),
    );
    fireEvent.contextMenu(second, { clientX: 40, clientY: 60 });
    const menu = screen.getByTestId(testId("slide-context-menu"));
    expect(menu.getAttribute("role")).toBe("menu");
    // Right-click selects the slide it was made on, as the menu acts on it.
    expect(editor().slide.slide_id).toBe("s_b");
    expect(
      within(menu)
        .getAllByRole("menuitem")
        .map((item) => item.textContent),
    ).toEqual([
      "New slide",
      "Duplicate slide",
      "Copy slide and dim the rest",
      "Move earlier",
      "Move later",
      "Delete slide",
    ]);
    fireEvent.click(within(menu).getByRole("menuitem", { name: "New slide" }));
    expect(slideIds()[2]).not.toBe(reportBuilderSlideTestId("s_c"));
    expect(slideIds()).toHaveLength(4);
    expect(screen.queryByTestId(testId("slide-context-menu"))).toBeNull();

    const third = screen.getByTestId(reportBuilderSlideTestId("s_c", "select"));
    third.focus();
    fireEvent.keyDown(third, { key: "F10", shiftKey: true });
    expect(editor().slide.slide_id).toBe("s_c");
    const items = within(
      screen.getByTestId(testId("slide-context-menu")),
    ).getAllByRole("menuitem");
    expect(document.activeElement).toBe(items[0]);
    expect(
      screen
        .getByTestId(reportBuilderSlideTestId("s_c", "move-later"))
        .getAttribute("aria-disabled"),
    ).toBe("true");
    fireEvent.keyDown(items[0] as HTMLElement, { key: "Escape" });
    expect(screen.queryByTestId(testId("slide-context-menu"))).toBeNull();
    expect(document.activeElement).toBe(third);
  });

  it("copies a slide after it with every block but the selected one dimmed, from the Slide menu or a thumbnail's menu, dimming in drawing editing the flowchart's boxes outside the selection", async () => {
    await opened({
      document: deck(
        slide(
          "s_a",
          [
            text("b_a", "one"),
            diagram("b_d", "flowchart LR\n  a --> b\n  b --> c"),
          ],
          [text("b_c", "two")],
        ),
      ),
    });
    const dimming = (shown: Slide) =>
      shown.rows.flatMap((row) =>
        row.columns.flatMap((column) =>
          column.blocks.map((block) => [
            block.kind,
            block.dimmed,
            block.diagram?.dimmed_boxes ?? null,
          ]),
        ),
      );
    act(() => editor().onSelectBlock("b_d"));
    slideAction("s_a", "copy-dim");
    // The copy follows its slide and is selected; the original is unchanged.
    expect(slideIds()).toHaveLength(2);
    const copy = editor().slide;
    expect(copy.slide_id).not.toBe("s_a");
    expect(dimming(copy)).toEqual([
      ["text", true, null],
      ["diagram", false, []],
      ["text", true, null],
    ]);
    act(() => select("s_a"));
    expect(dimming(editor().slide)).toEqual([
      ["text", false, null],
      ["diagram", false, []],
      ["text", false, null],
    ]);

    // In drawing editing, the boxes outside the selection are dimmed too.
    act(() => editor().onSelectBlock("b_d"));
    act(() =>
      editor().onDrawing({
        blockId: "b_d",
        boxes: ["a"],
        unselected: ["b", "c"],
        focusedBox: null,
      }),
    );
    fireEvent.contextMenu(
      screen.getByTestId(reportBuilderSlideTestId("s_a", "select")),
      { clientX: 40, clientY: 60 },
    );
    fireEvent.click(
      within(screen.getByTestId(testId("slide-context-menu"))).getByRole(
        "menuitem",
        { name: "Copy slide and dim the rest" },
      ),
    );
    expect(slideIds()).toHaveLength(3);
    expect(dimming(editor().slide)).toEqual([
      ["text", true, null],
      ["diagram", false, ["b", "c"]],
      ["text", true, null],
    ]);

    // With no block selected, every block of the copy is dimmed.
    act(() => select("s_a"));
    slideAction("s_a", "copy-dim");
    expect(dimming(editor().slide).map(([, dimmed]) => dimmed)).toEqual([
      true,
      true,
      true,
    ]);
  });

  it("reorders by pointer drag and announces the new place", async () => {
    const context = await opened();
    fireEvent.dragStart(screen.getByTestId(reportBuilderSlideTestId("s_a")));
    fireEvent.dragOver(screen.getByTestId(reportBuilderSlideTestId("s_c")));
    fireEvent.drop(screen.getByTestId(reportBuilderSlideTestId("s_c")));
    expect(slideIds()).toEqual(
      ["s_b", "s_c", "s_a"].map((id) => reportBuilderSlideTestId(id)),
    );
    expect(context.announce).toHaveBeenCalledWith("Slide 3 of 3", "polite");
  });
});

describe("open deck conflicts", () => {
  const start = () =>
    deck(slide("s_a", [text("b_a", "first")]), {
      ...slide("s_b", [text("b_b", "theirs")]),
      title: "Saved title",
    });
  /** Kept work of this tab with one slide awaiting a pick. */
  const keepConflict = (mine: Slide | null, slideId = "s_b", position = 1) => {
    const draft = { title: "Deck", document: start() };
    writeRecovery(
      window.sessionStorage,
      recoveryKey(accountId, incidentId, compositionId),
      {
        baseVersion: 1,
        base: draft,
        local: draft,
        conflicts: [{ slideId, mine, position }],
        titleConflict: null,
        inFlight: null,
      },
    );
  };

  it("offers both titles of a deck renamed here and in the saved deck, refuses a rename until one is picked, and keeps the one picked", async () => {
    const draft = { title: "Deck", document: start() };
    writeRecovery(
      window.sessionStorage,
      recoveryKey(accountId, incidentId, compositionId),
      {
        baseVersion: 1,
        base: draft,
        local: draft,
        conflicts: [],
        titleConflict: "My deck",
        inFlight: null,
      },
    );
    await opened({ document: start() });
    expect(screen.getByTestId(testId("save-state")).textContent).toBe(
      "Conflict",
    );
    expect(screen.getByText("Title waiting")).toBeTruthy();
    const offer = () =>
      screen.queryByRole("region", { name: "Pick a title for this deck" });
    const sides = within(offer() as HTMLElement);
    expect(
      sides.getByRole("region", { name: "Your title" }).textContent,
    ).toContain("My deck");
    expect(
      sides.getByRole("region", { name: "Saved title" }).textContent,
    ).toContain("Deck");
    expect(screen.getByTestId(testId("title")).textContent).toBe("Deck");

    // A rename waits for the pick, and says so.
    fireEvent.click(screen.getByTestId(testId("title")));
    const input = screen.getByTestId(testId("title-input"));
    fireEvent.change(input, { target: { value: "Third" } });
    fireEvent.keyDown(input, { key: "Enter" });
    expect(screen.getByTestId(testId("refusal")).textContent).toBe(
      "Pick a title for this deck first.",
    );
    fireEvent.change(input, { target: { value: "Deck" } });
    fireEvent.keyDown(input, { key: "Enter" });

    fireEvent.click(sides.getByRole("button", { name: "Keep my title" }));
    expect(offer()).toBeNull();
    expect(screen.getByTestId(testId("title")).textContent).toBe("My deck");
    expect(document.activeElement).toBe(screen.getByTestId(testId("title")));
    expect(screen.getByTestId(testId("save-state")).textContent).toBe(
      "Syncing",
    );
  });

  it("marks the waiting slide with text, shows both versions side by side and keeps mine", async () => {
    keepConflict({ ...slide("s_b", [text("b_b", "mine")]), title: "My title" });
    await opened({ document: start() });
    const row = screen.getByTestId(reportBuilderSlideTestId("s_b"));
    expect(row.className).toContain("rb-conflict");
    expect(within(row).getByText("Conflict")).toBeTruthy();
    expect(screen.getByTestId(testId("save-state")).textContent).toBe(
      "Conflict",
    );
    select("s_b");
    const view = screen.getByTestId(testId("conflict-view"));
    const mine = within(view).getByRole("region", { name: "Your version" });
    const theirs = within(view).getByRole("region", { name: "Saved version" });
    expect(
      mine.querySelector("[data-view-slide]")?.getAttribute("data-view-slide"),
    ).toBe("s_b");
    expect(
      theirs
        .querySelector("[data-view-slide]")
        ?.getAttribute("data-view-slide"),
    ).toBe("s_b");
    // Under the two versions, what differs: the title and the block's text,
    // each with the words one version alone holds marked and named.
    const differences = within(view).getByTestId(
      testId("conflict-differences"),
    );
    expect(
      within(differences)
        .getAllByRole("heading")
        .map((heading) => heading.textContent),
    ).toEqual(["What differs", "Title", "Text block 1 in column 1 of row 1"]);
    expect(
      within(differences)
        .getAllByRole("group", { name: "Only in your version" })
        .map((run) => run.textContent),
    ).toEqual(["My", "mine"]);
    expect(
      within(differences)
        .getAllByRole("group", { name: "Only in the saved version" })
        .map((run) => run.textContent),
    ).toEqual(["Saved", "theirs"]);
    fireEvent.click(
      within(mine).getByTestId(reportBuilderSlideTestId("s_b", "keep-mine")),
    );
    expect(screen.queryByTestId(testId("conflict-view"))).toBeNull();
    expect(editor().slide.title).toBe("My title");
    expect(screen.getByTestId(testId("save-state")).textContent).toBe(
      "Syncing",
    );
    expect(document.activeElement).toBe(
      screen.getByTestId(reportBuilderSlideTestId("s_b", "select")),
    );
  });

  it("shows a slide this browser deleted as deleted and keeps theirs", async () => {
    keepConflict(null);
    await opened({ document: start() });
    select("s_b");
    const view = screen.getByTestId(testId("conflict-view"));
    expect(
      within(view).getByRole("region", { name: "Your version" }).textContent,
    ).toContain("You deleted this slide.");
    // A version in which the slide was deleted has no list.
    expect(
      within(view).queryByTestId(testId("conflict-differences")),
    ).toBeNull();
    fireEvent.click(
      within(view).getByTestId(reportBuilderSlideTestId("s_b", "keep-theirs")),
    );
    expect(screen.queryByTestId(testId("conflict-view"))).toBeNull();
    expect(editor().slide.title).toBe("Saved title");
    expect(screen.getByTestId(testId("save-state")).textContent).toBe("Saved");
  });

  it("lists a slide the saved deck deleted at its place until the analyst picks", async () => {
    keepConflict({ ...slide("s_x"), title: "Only here" }, "s_x", 1);
    await opened({ document: start() });
    expect(slideIds()).toEqual(
      ["s_a", "s_x", "s_b"].map((id) => reportBuilderSlideTestId(id)),
    );
    select("s_x");
    const view = screen.getByTestId(testId("conflict-view"));
    expect(
      within(view).getByRole("region", { name: "Saved version" }).textContent,
    ).toContain("The saved deck deleted this slide.");
    expect(
      within(view).queryByTestId(testId("conflict-differences")),
    ).toBeNull();
    fireEvent.click(
      within(view).getByTestId(reportBuilderSlideTestId("s_x", "keep-mine")),
    );
    expect(listedTitles()).toEqual([
      "1Untitled slide",
      "2Only here",
      "3Saved title",
    ]);
  });
});

describe("open deck drawer", () => {
  it("holds the selected block's controls, the Incident panel or the export panel, one at a time", async () => {
    await opened();
    const controls = screen.getByRole("button", { name: "Edit block" });
    // With no block selected there is nothing to show.
    fireEvent.click(controls);
    expect(screen.queryByTestId(testId("drawer"))).toBeNull();
    fireEvent.click(
      screen.getByTestId(reportBuilderBlockTestId("b_a", "select")),
    );
    fireEvent.click(controls);
    const drawer = screen.getByTestId(testId("drawer"));
    const heading = within(drawer).getByRole("heading");
    expect(heading.textContent).toBe("Text block");
    expect(document.activeElement).toBe(heading);
    expect(regions.blockDrawer).toMatchObject({ blockId: "b_a" });

    act(() => editor().onInsertImage({ row: 0, column: 0, index: 1 }));
    expect(within(drawer).getByRole("heading").textContent).toBe("Incident");
    expect(incident().initialKind).toBe("screenshot");
    expect(
      within(drawer).queryByRole("button", { name: "Replace image" }),
    ).toBeNull();

    fireEvent.click(screen.getByTestId(testId("export")));
    expect(within(drawer).getByRole("heading").textContent).toBe("Export PDF");
    expect(regions.exportPanel).toMatchObject({
      deck: { compositionId, title: "Deck" },
      saveState: { label: "Saved" },
      exportsRevision: 0,
      writable: true,
    });
    // The canvas and slide list stay usable beside it.
    select("s_b");
    expect(editor().slide.slide_id).toBe("s_b");
    expect(screen.getByTestId(testId("drawer"))).toBeTruthy();
  });

  it("closes with Escape or its close button and returns focus to the control that opened it", async () => {
    await opened({ document: deck(slide("s_a", [image("b_a", recordA)])) });
    const exportButton = screen.getByTestId(testId("export"));
    exportButton.focus();
    fireEvent.click(exportButton);
    fireEvent.keyDown(document.activeElement as Element, { key: "Escape" });
    expect(screen.queryByTestId(testId("drawer"))).toBeNull();
    expect(document.activeElement).toBe(exportButton);

    fireEvent.click(
      screen.getByTestId(reportBuilderBlockTestId("b_a", "select")),
    );
    const controls = screen.getByRole("button", { name: "Edit block" });
    controls.focus();
    fireEvent.click(controls);
    // Switching the drawer's content keeps the control that opened it.
    fireEvent.click(screen.getByRole("button", { name: "Replace image" }));
    fireEvent.click(screen.getByTestId(testId("drawer-close")));
    expect(screen.queryByTestId(testId("drawer"))).toBeNull();
    expect(document.activeElement).toBe(controls);
  });

  it("returns focus to the selected block when the control that opened the drawer is gone", async () => {
    await opened();
    fireEvent.click(
      screen.getByTestId(reportBuilderBlockTestId("b_a", "select")),
    );
    const gone = document.createElement("button");
    document.body.append(gone);
    gone.focus();
    act(() => editor().onInsertImage({ row: 0, column: 0, index: 0 }));
    gone.remove();
    fireEvent.keyDown(document.activeElement as Element, { key: "Escape" });
    expect(screen.queryByTestId(testId("drawer"))).toBeNull();
    expect(document.activeElement).toBe(
      screen.getByTestId(reportBuilderBlockTestId("b_a", "select")),
    );
  });

  it("follows the selected block to the slide a change moved it to and keeps the drawer on it", async () => {
    await opened();
    fireEvent.click(
      screen.getByTestId(reportBuilderBlockTestId("b_a", "select")),
    );
    fireEvent.click(screen.getByRole("button", { name: "Edit block" }));
    // One edit that moves the block, keeping its ID, onto a new slide.
    const moveToNewSlide: DeckEdit = (document) => {
      const [first, ...rest] = document.slides;
      const block = first?.rows[0]?.columns[0]?.blocks[0];
      if (first === undefined || block === undefined) throw new Error("deck");
      return {
        ok: true,
        field: null,
        document: {
          ...document,
          slides: [slide(first.slide_id), slide("s_new", [block]), ...rest],
        },
      };
    };
    const drawerProps = regions.blockDrawer as {
      change: (edit: DeckEdit) => unknown;
    };
    act(() => {
      drawerProps.change(moveToNewSlide);
    });
    expect(editor().slide.slide_id).toBe("s_new");
    expect(
      screen
        .getByTestId(reportBuilderSlideTestId("s_new", "select"))
        .getAttribute("aria-current"),
    ).toBe("true");
    expect(regions.blockDrawer).toMatchObject({ blockId: "b_a" });
    expect(
      within(screen.getByTestId(testId("drawer"))).getByRole("heading")
        .textContent,
    ).toBe("Text block");
  });

  it("closes the drawer and focuses the slide's entry when the selected block is deleted", async () => {
    await opened();
    select("s_b");
    fireEvent.click(
      screen.getByTestId(reportBuilderBlockTestId("b_b", "select")),
    );
    fireEvent.click(screen.getByRole("button", { name: "Edit block" }));
    const drawerProps = regions.blockDrawer as {
      change: (edit: DeckEdit) => unknown;
    };
    act(() => {
      drawerProps.change((document) => deleteBlock(document, "b_b"));
    });
    expect(screen.queryByTestId(testId("drawer"))).toBeNull();
    expect(editor().slide.slide_id).toBe("s_b");
    expect(document.activeElement).toBe(
      screen.getByTestId(reportBuilderSlideTestId("s_b", "select")),
    );
  });

  it("inserts a screenshot from the Incident panel at the canvas's insertion place set on the file Evidence names, replaces an image block's record, and inserts nothing Evidence names no file for", async () => {
    const { announce } = await opened({
      document: deck(slide("s_a", [text("b_a")], [image("b_i", recordA)])),
    });
    regions.insertPlace = { row: 0, column: 0, index: 1 };
    act(() => editor().onInsertImage({ row: 0, column: 0, index: 1 }));
    // Evidence names no SHA-256 for this file, so nothing is inserted.
    unnamedFiles.add(recordA);
    await act(async () => incident().onInsertScreenshot(recordA));
    expect(editor().slide.rows[0]?.columns[0]?.blocks).toHaveLength(1);
    expect(announce).toHaveBeenLastCalledWith(
      "Image not inserted. Evidence does not give this file's SHA-256.",
      "assertive",
    );
    unnamedFiles.delete(recordA);
    await act(async () => incident().onInsertScreenshot(recordA));
    const blocks = editor().slide.rows[0]?.columns[0]?.blocks ?? [];
    expect(blocks.map((block) => block.kind)).toEqual(["text", "image"]);
    expect(blocks[1]?.image?.evidence_record_id).toBe(recordA);
    expect(blocks[1]?.image?.file_sha256).toBe(fileOf(recordA));
    expect(blocks[1]?.sources).toEqual([]);
    // The panel stays open for the next insertion; the new block is selected.
    const drawer = screen.getByTestId(testId("drawer"));
    expect(within(drawer).getByRole("heading").textContent).toBe("Incident");
    expect(regions.editor).toMatchObject({
      selectedBlockId: blocks[1]?.block_id,
    });

    fireEvent.click(
      screen.getByTestId(reportBuilderBlockTestId("b_i", "select")),
    );
    fireEvent.click(screen.getByRole("button", { name: "Edit block" }));
    fireEvent.click(
      screen.getByTestId(reportBuilderBlockTestId("b_i", "select")),
    );
    expect(regions.blockDrawer).toMatchObject({ blockId: "b_i" });
    fireEvent.click(
      within(drawer).getByRole("button", { name: "Replace image" }),
    );
    expect(within(drawer).getByRole("heading").textContent).toBe("Screenshots");
    const pick = () =>
      (regions.picker as { onPick: (record: string) => Promise<void> }).onPick;
    const issue = vi.spyOn(previews, "issue");
    const delay = () => {
      let finish!: () => void;
      issue.mockImplementationOnce(
        (recordId) =>
          new Promise((resolve) => {
            finish = () =>
              resolve({
                kind: "issued",
                handle: {
                  recordId,
                  incidentId,
                  previewKind: "image_inline",
                  sha256: fileOf(recordId),
                  href: "/unused",
                },
              });
          }),
      );
      const pending = pick()(recordA);
      return async () => {
        finish();
        await pending;
      };
    };
    const dismissed = delay();
    fireEvent.click(screen.getByTestId(testId("drawer-close")));
    await act(dismissed);
    expect(screen.queryByTestId(testId("drawer"))).toBeNull();
    fireEvent.click(screen.getByRole("button", { name: "Edit block" }));
    fireEvent.click(screen.getByRole("button", { name: "Replace image" }));
    const superseded = delay();
    await act(async () => pick()(recordB));
    await act(superseded);
    const replaced = editor().slide.rows[0]?.columns[1]?.blocks[0];
    expect(replaced?.image).toMatchObject({
      evidence_record_id: recordB,
      file_sha256: fileOf(recordB),
      crop: null,
      covers: [],
      alt: "alt",
    });
    expect(
      within(screen.getByTestId(testId("drawer"))).getByRole("heading")
        .textContent,
    ).toBe("Image block");
  });
});

const copied = [
  paragraph(
    styled("bold", "2026-11-02 08:14"),
    styled("plain", " Password sprayed"),
  ),
];

describe("open deck Incident panel", () => {
  const eventId = "60000000-0000-4000-8000-0000000000e1";
  const hostId = "60000000-0000-4000-8000-0000000000e2";
  const sprayed: IncidentRecord = {
    kind: "event",
    recordId: eventId,
    title: {
      field: "timeline.activity_synopsis_text",
      text: "Password sprayed",
    },
    detail: "WS-114",
    time: { field: "timeline.activity_utc_text", text: "2026-11-02 08:14" },
    body: null,
    fields: {
      "timeline.activity_synopsis_text": "Password sprayed",
      "timeline.activity_utc_text": "2026-11-02 08:14",
    },
    attachedEvidence: [],
    sortTs: null,
    ends: [],
  };
  const sha = async (value: string) =>
    Array.from(
      new Uint8Array(
        await crypto.subtle.digest("SHA-256", new TextEncoder().encode(value)),
      ),
      (byte) => byte.toString(16).padStart(2, "0"),
    ).join("");
  const added = () => editor().slide.rows[0]?.columns[0]?.blocks ?? [];

  it("opens on events from the ribbon for editors and names the events the slide's content came from", async () => {
    const source = (record_id: string, field: string) => ({
      record_id,
      field,
      text_sha256: "0".repeat(64),
      target: null,
    });
    await opened({
      document: deck(
        slide("s_a", [
          {
            ...text("b_a", "Sprayed"),
            sources: [
              source(hostId, "host.display_name"),
              source(eventId, "timeline.activity_synopsis_text"),
              source(eventId, "timeline.activity_utc_text"),
            ],
          },
        ]),
      ),
    });
    fireEvent.click(screen.getByTestId(testId("incident-open")));
    const drawer = screen.getByTestId(testId("drawer"));
    expect(within(drawer).getByRole("heading").textContent).toBe("Incident");
    expect(incident().initialKind).toBe("event");
    expect(incident().slideEvents).toEqual([eventId]);

    cleanup();
    await opened({ writable: false });
    expect(screen.queryByTestId(testId("incident-open"))).toBeNull();
  });

  it("inserts a record as a text block with a sources entry per copied field, and lists the drawing insertions as unavailable", async () => {
    await opened({ document: deck(slide("s_a", [text("b_a")])) });
    regions.insertPlace = { row: 0, column: 0, index: 1 };
    fireEvent.click(screen.getByTestId(testId("incident-open")));
    const items = incident().recordInsertions(sprayed);
    expect(
      items.map(({ key, label, enabled }) => [key, label, enabled]),
    ).toEqual([
      ["text", "Add as text", true],
      ["box", "Add as box in the drawing", false],
      ["numbered-arrow", "Add as numbered arrow in the drawing", false],
      ["labelled-arrow", "Add as arrow with its text in the drawing", false],
    ]);
    expect(
      incident()
        .recordInsertions({ ...sprayed, kind: "host" })
        .map(({ key }) => key),
    ).toEqual(["text", "box"]);
    // The block is added once the digest of each copied field is ready.
    act(() => items[0]?.onSelect(noOrigin));
    await vi.waitFor(() => expect(added()).toHaveLength(2));
    const blocks = added();
    expect(blocks.map((block) => block.text?.content)).toEqual([[], copied]);
    expect(blocks[1]?.sources).toEqual([
      {
        record_id: eventId,
        field: "timeline.activity_synopsis_text",
        text_sha256: await sha("Password sprayed"),
        target: null,
      },
      {
        record_id: eventId,
        field: "timeline.activity_utc_text",
        text_sha256: await sha("2026-11-02 08:14"),
        target: null,
      },
    ]);
    expect(regions.editor).toMatchObject({
      selectedBlockId: blocks[1]?.block_id,
    });
  });

  it("offers a drop's insertions at the drop point and inserts at the place dropped on", async () => {
    await opened({
      document: deck(slide("s_a", [text("b_a"), text("b_b")])),
    });
    fireEvent.click(screen.getByTestId(testId("incident-open")));
    act(() => incident().onDragRecord({ kind: "record", record: sprayed }));
    act(() =>
      editor().onDropRecord(
        { x: 120, y: 140 },
        {
          slideId: "s_a",
          place: { row: 0, column: 0, index: 1 },
          blockId: null,
          drawing: null,
        },
      ),
    );
    const menu = screen.getByTestId(testId("insert-menu"));
    expect(menu.style.left).toBe("120px");
    const choices = within(menu).getAllByRole("menuitem");
    expect(choices.map((item) => item.textContent)).toEqual([
      "Add as text",
      "Add as box in the drawing",
      "Add as numbered arrow in the drawing",
      "Add as arrow with its text in the drawing",
    ]);
    expect(document.activeElement).toBe(choices[0]);
    // An insertion that cannot apply now stays listed and says unavailable:
    // the arrows pass over it, and choosing it does nothing.
    expect(choices.map((item) => item.getAttribute("aria-disabled"))).toEqual([
      null,
      "true",
      "true",
      "true",
    ]);
    fireEvent.keyDown(choices[0] as HTMLElement, { key: "ArrowDown" });
    expect(document.activeElement).toBe(choices[0]);
    fireEvent.click(choices[1] as HTMLElement);
    expect(screen.getByTestId(testId("insert-menu"))).toBe(menu);
    expect(added()).toHaveLength(2);
    fireEvent.keyDown(choices[0] as HTMLElement, { key: "End" });
    expect(document.activeElement).toBe(choices[0]);
    fireEvent.click(choices[0] as HTMLElement);
    await vi.waitFor(() => expect(added()).toHaveLength(3));
    expect(added().map((block) => block.text?.content)).toEqual([
      [],
      copied,
      [],
    ]);

    act(() =>
      incident().onDragRecord({
        kind: "screenshot",
        recordId: recordA,
        title: "Login page",
      }),
    );
    act(() =>
      editor().onDropRecord(
        { x: 10, y: 10 },
        {
          slideId: "s_a",
          place: { row: 0, column: 0, index: 0 },
          blockId: null,
          drawing: null,
        },
      ),
    );
    const imageChoice = within(
      screen.getByTestId(testId("insert-menu")),
    ).getByRole("menuitem");
    expect(imageChoice.textContent).toBe("Add as image");
    fireEvent.click(imageChoice);
    await vi.waitFor(() =>
      expect(added()[0]?.image?.evidence_record_id).toBe(recordA),
    );

    // A drop that no panel drag started offers nothing.
    act(() =>
      editor().onDropRecord(
        { x: 10, y: 10 },
        {
          slideId: "s_a",
          place: { row: 0, column: 0, index: 0 },
          blockId: null,
          drawing: null,
        },
      ),
    );
    expect(screen.queryByTestId(testId("insert-menu"))).toBeNull();
  });

  it("drafts a map of the selected events as they are now on a new slide after the selected one, selects and announces it, and refuses with the reason and no change", async () => {
    const accountId = "60000000-0000-4000-8000-0000000000e3";
    const goneId = "60000000-0000-4000-8000-0000000000e4";
    const laterId = "60000000-0000-4000-8000-0000000000e5";
    const event = (
      recordId: string,
      synopsis: string,
      sortTs: string,
      ends: IncidentRecord["ends"],
    ): IncidentRecord => ({
      ...sprayed,
      recordId,
      title: { field: "timeline.activity_synopsis_text", text: synopsis },
      sortTs,
      ends,
    });
    const events = [
      event(laterId, "Logon to WS-114", "2026-11-02T08:20:00Z", [
        { kind: "account", recordId: accountId, displayText: "j.doe" },
        { kind: "host", recordId: hostId, displayText: "WS-114" },
      ]),
      event(eventId, "Password sprayed", "2026-11-02T08:14:00Z", [
        { kind: "host", recordId: hostId, displayText: "WS-114" },
      ]),
    ];
    const record = (
      kind: "host" | "account",
      recordId: string,
      text: string,
    ): IncidentRecord => ({
      ...sprayed,
      kind,
      recordId,
      title: {
        field: kind === "host" ? "host.display_name" : "identity.upn",
        text,
      },
      time: null,
    });
    let hostsFail = false;
    const read = vi.fn(
      async (_incident: string, kind: string, _ids: readonly string[]) =>
        kind === "event"
          ? { kind: "page" as const, items: events, nextCursor: null }
          : kind === "host" && hostsFail
            ? { kind: "failed" as const }
            : {
                kind: "page" as const,
                items:
                  kind === "host"
                    ? [record("host", hostId, "WS-114")]
                    : [record("account", accountId, "j.doe@corp.example")],
                nextCursor: null,
              },
    );
    const context = await opened({ records: { search: vi.fn(), read } });
    fireEvent.click(screen.getByTestId(testId("incident-open")));
    expect(incident().writable).toBe(true);

    let drafted: boolean | undefined;
    await act(async () => {
      drafted = await incident().onDraftMap([laterId, eventId, goneId]);
    });
    expect(drafted).toBe(true);
    expect(read.mock.calls.map(([, kind, ids]) => [kind, ids])).toEqual([
      ["event", [laterId, eventId, goneId]],
      ["host", [hostId]],
      ["account", [accountId]],
    ]);
    expect(listedTitles()).toEqual([
      "1Untitled slide",
      "2Event map",
      "3Untitled slide",
      "4Untitled slide",
    ]);
    const map = editor().slide;
    expect(map.title).toBe("Event map");
    const [chart, key] = map.rows[0]?.columns ?? [];
    expect(chart?.blocks[0]?.diagram?.mermaid).toBe(
      'flowchart LR\n  n1("WS-114")\n  n2("j.doe")\n  n3(("1"))\n  n3 e1@--- n1\n  n2 e2@---|"2"| n1\n',
    );
    const item = (marker: string, words: string) => ({
      marker,
      content: [styled("bold", "2026-11-02 08:14"), styled("plain", words)],
    });
    expect(key?.blocks[0]?.text?.content).toEqual([
      {
        kind: "list",
        ordered: true,
        items: [
          item("1.", " Password sprayed"),
          item("2.", " Logon to WS-114"),
        ],
      },
    ]);
    // Two events, two ends and one circle, two lines.
    expect(context.announce).toHaveBeenLastCalledWith(
      "Map drafted: 2 events, 3 boxes, 2 lines. 1 of the selected events is no longer in the incident and is left out.",
      "polite",
    );

    // A read that fails changes nothing and says why.
    hostsFail = true;
    await act(async () => {
      drafted = await incident().onDraftMap([eventId]);
    });
    expect(drafted).toBe(false);
    expect(listedTitles()).toHaveLength(4);
    expect(context.announce).toHaveBeenLastCalledWith(
      "Map not drafted. The hosts and accounts these events name could not be read.",
      "assertive",
    );

    // A deck that cannot change reads nothing.
    read.mockClear();
    context.renderAgain(false);
    await act(async () => {
      drafted = await incident().onDraftMap([eventId]);
    });
    expect(drafted).toBe(false);
    expect(read).not.toHaveBeenCalled();
  });
});

describe("open deck drawing insertions", () => {
  const eventId = "60000000-0000-4000-8000-0000000000e1";
  const sprayed: IncidentRecord = {
    kind: "event",
    recordId: eventId,
    title: {
      field: "timeline.activity_synopsis_text",
      text: "Password  sprayed",
    },
    detail: null,
    time: { field: "timeline.activity_utc_text", text: "2026-11-02 08:14" },
    body: null,
    fields: {
      "timeline.activity_synopsis_text": "Password  sprayed",
      "timeline.activity_utc_text": "2026-11-02 08:14",
    },
    attachedEvidence: [],
    sortTs: null,
    ends: [],
  };
  const digest = async (value: string) =>
    Array.from(
      new Uint8Array(
        await crypto.subtle.digest("SHA-256", new TextEncoder().encode(value)),
      ),
      (byte) => byte.toString(16).padStart(2, "0"),
    ).join("");

  it("offers a record as a box in the drawing, first on a drop on it and placed there, and an event as a numbered or labelled arrow from the first selected box to the second", async () => {
    const chart = readableFlowchart("flowchart LR\n  a -->|1| b\n");
    if (chart === null) throw new Error("unreadable");
    const apply = vi.fn((_action: DrawingAction) => true);
    const drawing: DrawingInsertion = {
      blockId: "b_d",
      chart,
      boxes: ["a"],
      group: "g1",
      at: null,
      dropBox: null,
      apply,
    };
    regions.drawing = drawing;
    await opened({ document: deck(slide("s_a", [text("b_a")])) });
    fireEvent.click(screen.getByTestId(testId("incident-open")));
    const enabled = () =>
      incident()
        .recordInsertions(sprayed)
        .map(({ key, enabled }) => [key, enabled]);
    act(() =>
      editor().onDrawing({
        blockId: "b_d",
        boxes: ["a"],
        unselected: null,
        focusedBox: null,
      }),
    );
    expect(enabled()).toEqual([
      ["text", true],
      ["box", true],
      ["numbered-arrow", false],
      ["labelled-arrow", false],
    ]);
    regions.drawing = { ...drawing, boxes: ["a", "b"] };
    act(() =>
      editor().onDrawing({
        blockId: "b_d",
        boxes: ["a", "b"],
        unselected: null,
        focusedBox: null,
      }),
    );
    expect(enabled()).toEqual([
      ["text", true],
      ["box", true],
      ["numbered-arrow", true],
      ["labelled-arrow", true],
    ]);

    // Each copies the synopsis on one line as read, its source targeted by
    // the drawing at the new part, which also cleans the label's spaces.
    const copied = [
      {
        record_id: eventId,
        field: "timeline.activity_synopsis_text",
        text_sha256: await digest("Password  sprayed"),
        target: null,
      },
    ];
    const choose = async (key: string) => {
      const item = incident()
        .recordInsertions(sprayed)
        .find((each) => each.key === key);
      const next = apply.mock.calls.length + 1;
      await act(async () => {
        item?.onSelect(noOrigin);
        await vi.waitFor(() => expect(apply).toHaveBeenCalledTimes(next));
      });
    };
    await choose("numbered-arrow");
    await choose("labelled-arrow");
    await choose("box");
    expect(apply.mock.calls.map(([action]) => action)).toEqual([
      { kind: "connect", from: "a", to: "b", label: "2", copied },
      {
        kind: "connect",
        from: "a",
        to: "b",
        label: "Password  sprayed",
        copied,
      },
      {
        kind: "add_box",
        label: "Password  sprayed",
        group: "g1",
        at: null,
        copied,
      },
    ]);

    // A drop on the drawing lists the box first and places it there.
    act(() => incident().onDragRecord({ kind: "record", record: sprayed }));
    act(() =>
      editor().onDropRecord(
        { x: 120, y: 140 },
        {
          slideId: "s_a",
          place: { row: 0, column: 0, index: 1 },
          blockId: "b_d",
          drawing: { ...drawing, at: { x: 40, y: -12 } },
        },
      ),
    );
    const choices = within(
      screen.getByTestId(testId("insert-menu")),
    ).getAllByRole("menuitem");
    expect(choices.map((item) => item.textContent)).toEqual([
      "Add as box in the drawing",
      "Add as text",
      "Add as numbered arrow in the drawing",
      "Add as arrow with its text in the drawing",
    ]);
    await act(async () => {
      fireEvent.click(choices[0] as HTMLElement);
      await vi.waitFor(() => expect(apply).toHaveBeenCalledTimes(4));
    });
    expect(apply).toHaveBeenLastCalledWith({
      kind: "add_box",
      label: "Password  sprayed",
      group: "g1",
      at: { x: 40, y: -12 },
      copied,
    });
  });

  it("offers an event as an arrow from the focused box, or from the box it is dropped on first, to a box picked from the others", async () => {
    const chart = readableFlowchart(
      'flowchart LR\n  a -->|1| b\n  c["Mail server"]\n',
    );
    if (chart === null) throw new Error("unreadable");
    const apply = vi.fn((_action: DrawingAction) => true);
    const drawing: DrawingInsertion = {
      blockId: "b_d",
      chart,
      boxes: [],
      group: null,
      at: null,
      dropBox: null,
      apply,
    };
    regions.drawing = drawing;
    await opened({ document: deck(slide("s_a", [text("b_a")])) });
    fireEvent.click(screen.getByTestId(testId("incident-open")));
    const focusing = (focusedBox: string | null) =>
      act(() =>
        editor().onDrawing({
          blockId: "b_d",
          boxes: [],
          unselected: null,
          focusedBox,
        }),
      );
    const arrows = () =>
      incident()
        .recordInsertions(sprayed)
        .filter(({ key }) => key.endsWith("arrow"))
        .map(({ enabled }) => enabled);
    focusing(null);
    expect(arrows()).toEqual([false, false]);
    focusing("a");
    expect(arrows()).toEqual([true, true]);

    // The arrow asks for its other end where the insertion's menu was, and
    // focus goes back where that menu came from.
    const from = screen.getByTestId(testId("incident-open"));
    const item = incident()
      .recordInsertions(sprayed)
      .find(({ key }) => key === "numbered-arrow");
    act(() => item?.onSelect({ at: { x: 30, y: 40 }, returnFocus: from }));
    const ends = screen.getByTestId(testId("insert-menu"));
    expect(ends.getAttribute("aria-label")).toBe("Arrow from a");
    expect(
      within(ends)
        .getAllByRole("menuitem")
        .map((each) => each.textContent),
    ).toEqual(["To b", "To Mail server"]);
    expect(document.activeElement?.textContent).toBe("To b");
    await act(async () => {
      fireEvent.click(within(ends).getByText("To Mail server"));
      await vi.waitFor(() => expect(apply).toHaveBeenCalledTimes(1));
    });
    expect(apply).toHaveBeenLastCalledWith(
      expect.objectContaining({
        kind: "connect",
        from: "a",
        to: "c",
        label: "2",
      }),
    );
    expect(screen.queryByTestId(testId("insert-menu"))).toBeNull();
    expect(document.activeElement).toBe(from);

    // A drop on box b lists its arrows first; they run from b.
    act(() => incident().onDragRecord({ kind: "record", record: sprayed }));
    act(() =>
      editor().onDropRecord(
        { x: 120, y: 140 },
        {
          slideId: "s_a",
          place: { row: 0, column: 0, index: 1 },
          blockId: "b_d",
          drawing: { ...drawing, at: { x: 160, y: 20 }, dropBox: "b" },
        },
      ),
    );
    const choices = within(
      screen.getByTestId(testId("insert-menu")),
    ).getAllByRole("menuitem");
    expect(choices.map((each) => each.textContent)).toEqual([
      "Add as numbered arrow in the drawing",
      "Add as arrow with its text in the drawing",
      "Add as box in the drawing",
      "Add as text",
    ]);
    act(() => fireEvent.click(choices[1] as HTMLElement));
    const others = screen.getByTestId(testId("insert-menu"));
    expect(others.getAttribute("aria-label")).toBe("Arrow from b");
    await act(async () => {
      fireEvent.click(within(others).getByText("To a"));
      await vi.waitFor(() => expect(apply).toHaveBeenCalledTimes(2));
    });
    expect(apply).toHaveBeenLastCalledWith(
      expect.objectContaining({
        kind: "connect",
        from: "b",
        to: "a",
        label: "Password  sprayed",
      }),
    );
  });
});

describe("open deck change checks", () => {
  const hostId = "60000000-0000-4000-8000-0000000000f1";
  const eventId = "60000000-0000-4000-8000-0000000000f2";
  const noteId = "60000000-0000-4000-8000-0000000000f3";
  const digest = async (value: string) =>
    Array.from(
      new Uint8Array(
        await crypto.subtle.digest("SHA-256", new TextEncoder().encode(value)),
      ),
      (byte) => byte.toString(16).padStart(2, "0"),
    ).join("");
  const record = (
    kind: IncidentRecord["kind"],
    recordId: string,
    field: string,
    value: string,
  ): IncidentRecord => ({
    kind,
    recordId,
    title: { field, text: value },
    detail: null,
    time: null,
    body: null,
    fields: { [field]: value },
    attachedEvidence: [],
    sortTs: null,
    ends: [],
  });

  it("reads each kind of copied record once as the deck opens, marks the slides of changed blocks, and applies Update and Keep mine as edits Undo reverses", async () => {
    const source = async (recordId: string, field: string, value: string) => ({
      record_id: recordId,
      field,
      text_sha256: await digest(value),
      target: null,
    });
    const read = vi.fn(
      async (_incident: string, kind: string, ids: readonly string[]) => ({
        kind: "page" as const,
        items: [
          record("host", hostId, "host.display_name", "WS-115"),
          record("event", eventId, "timeline.activity_synopsis_text", "Logon"),
        ].filter((item) => item.kind === kind && ids.includes(item.recordId)),
        nextCursor: null,
      }),
    );
    const { announce } = await opened({
      records: { search: vi.fn(), read },
      document: deck(
        slide("s_a", [
          {
            ...text("b_a", "WS-114"),
            sources: [await source(hostId, "host.display_name", "WS-114")],
          },
        ]),
        slide("s_b", [
          {
            ...text("b_b", "Logon"),
            sources: [
              await source(eventId, "timeline.activity_synopsis_text", "Logon"),
            ],
          },
        ]),
        slide("s_c", [
          {
            ...text("b_c", [paragraph(styled("bold", "Scope"))]),
            sources: [await source(noteId, "note.title", "Scope")],
          },
        ]),
      ),
    });
    const marker = (slideId: string) =>
      screen.queryByTestId(reportBuilderSlideTestId(slideId, "changed"));
    await vi.waitFor(() => expect(marker("s_a")).not.toBeNull());
    expect(marker("s_a")?.getAttribute("aria-label")).toBe(
      "Changed in the incident",
    );
    expect(marker("s_b")).toBeNull();
    expect(marker("s_c")).not.toBeNull();
    expect(read.mock.calls.map(([, kind, ids]) => [kind, ids]).sort()).toEqual([
      ["event", [eventId]],
      ["host", [hostId]],
      ["note", [noteId]],
    ]);
    // Once per opening: the number of slides, no record text.
    const changedAnnouncements = () =>
      announce.mock.calls.filter(([message]) =>
        String(message).startsWith("Changed in the incident"),
      );
    expect(changedAnnouncements()).toEqual([
      ["Changed in the incident: 2 slides", "polite"],
    ]);
    const changes = () =>
      Object.fromEntries(
        (
          regions.editor as unknown as {
            changes: ReadonlyMap<string, unknown>;
          }
        ).changes,
      );
    const hostChange = {
      recordId: hostId,
      kind: "host",
      name: "WS-115",
      updates: [{ place: "text", now: "WS-114", next: "WS-115" }],
    };
    expect(changes()).toEqual({
      b_a: [hostChange],
      b_c: [{ recordId: noteId, kind: "note", name: null, updates: [] }],
    });
    const choose = (blockId: string, recordId: string, choice: string) =>
      act(async () => {
        await (
          regions.editor as unknown as {
            onRecordChoice: (
              blockId: string,
              recordId: string,
              choice: string,
            ) => Promise<void>;
          }
        ).onRecordChoice(blockId, recordId, choice);
      });

    // Nothing changed until a choice; Update puts the host's name now.
    expect(wordsOf(editor().slide.rows[0]?.columns[0]?.blocks[0])).toBe(
      "WS-114",
    );
    await choose("b_a", hostId, "update");
    expect(editor().slide.rows[0]?.columns[0]?.blocks[0]).toMatchObject({
      text: { content: plainContent("WS-115") },
      sources: [await source(hostId, "host.display_name", "WS-115")],
    });
    expect(announce).toHaveBeenLastCalledWith("Updated", "polite");
    expect(marker("s_a")).toBeNull();
    fireEvent.click(screen.getByTestId(testId("undo")));
    expect(wordsOf(editor().slide.rows[0]?.columns[0]?.blocks[0])).toBe(
      "WS-114",
    );
    expect(marker("s_a")).not.toBeNull();

    // The block's controls hold its changed records for the comparison. A
    // choice made there removes the control that made it, and the drawer,
    // which stays open, takes focus at its heading.
    fireEvent.click(
      screen.getByTestId(reportBuilderBlockTestId("b_a", "select")),
    );
    fireEvent.click(screen.getByRole("button", { name: "Edit block" }));
    const blockDrawer = () =>
      regions.blockDrawer as unknown as {
        changes: readonly unknown[];
        onRecordChoice: (recordId: string, choice: string) => void;
      };
    expect(blockDrawer().changes).toEqual([hostChange]);
    const inDrawer = screen.getByRole("button", { name: "Replace image" });
    inDrawer.focus();
    await act(async () => {
      blockDrawer().onRecordChoice(hostId, "update");
      await Promise.resolve();
    });
    await vi.waitFor(() => expect(blockDrawer().changes).toEqual([]));
    expect(wordsOf(editor().slide.rows[0]?.columns[0]?.blocks[0])).toBe(
      "WS-115",
    );
    expect(announce).toHaveBeenLastCalledWith("Updated", "polite");
    const drawer = screen.getByTestId(testId("drawer"));
    expect(document.activeElement).toBe(within(drawer).getByRole("heading"));
    fireEvent.click(screen.getByTestId(testId("drawer-close")));
    fireEvent.click(screen.getByTestId(testId("undo")));
    expect(blockDrawer().changes).toEqual([]);
    expect(marker("s_a")).not.toBeNull();

    // Keep mine on a note no longer in the incident drops its entries.
    await choose("b_c", noteId, "keep");
    expect(announce).toHaveBeenLastCalledWith("Kept", "polite");
    expect(marker("s_c")).toBeNull();
    expect(changes()).toEqual({
      b_a: [hostChange],
    });
    select("s_c");
    expect(editor().slide.rows[0]?.columns[0]?.blocks[0]).toMatchObject({
      text: { content: [paragraph(styled("bold", "Scope"))] },
      sources: [],
    });
    expect(changedAnnouncements()).toHaveLength(1);
  });
});

describe("open deck presenting", () => {
  const steps = (slideId: string, count: number): Slide =>
    slide(slideId, [{ ...text(`${slideId}_b`), step: count - 1 }]);

  it("presents from the selected slide at step 1 and moves by step and by slide with every key", async () => {
    const context = await opened({
      document: deck(steps("s_a", 1), steps("s_b", 2), steps("s_c", 2)),
    });
    select("s_b");
    context.announce.mockClear();
    fireEvent.click(screen.getByTestId(testId("present")));
    const presenting = screen.getByTestId(testId("presenting"));
    expect(document.activeElement).toBe(presenting);
    const shown = () => {
      const view = presenting.querySelector("[data-view-slide]");
      return `${view?.getAttribute("data-view-slide")}@${view?.getAttribute("data-step")}`;
    };
    const press = (key: string) =>
      fireEvent.keyDown(document.activeElement ?? document.body, { key });
    expect(shown()).toBe("s_b@0");
    press("ArrowRight");
    expect(shown()).toBe("s_b@1");
    // The keys answer wherever focus is: a presenter cannot see which
    // element has it.
    presenting.blur();
    expect(document.activeElement).toBe(document.body);
    press(" ");
    expect(shown()).toBe("s_c@0");
    press("PageDown");
    expect(shown()).toBe("s_c@1");
    press("ArrowRight");
    expect(shown()).toBe("s_c@1");
    press("ArrowLeft");
    expect(shown()).toBe("s_c@0");
    press("PageUp");
    expect(shown()).toBe("s_b@1");
    press("ArrowLeft");
    press("ArrowLeft");
    expect(shown()).toBe("s_a@0");
    expect(context.announce.mock.calls).toEqual([
      ["Slide 3 of 3", "polite"],
      ["Slide 2 of 3", "polite"],
      ["Slide 1 of 3", "polite"],
    ]);
  });

  it("leaves presenting with Escape, returns focus to Present and ignores deck shortcuts meanwhile", async () => {
    await opened();
    await setTitle("s_a", "Changed");
    const present = screen.getByTestId(testId("present"));
    fireEvent.click(present);
    const presenting = screen.getByTestId(testId("presenting"));
    fireEvent.keyDown(presenting, { key: "z", ctrlKey: true });
    expect(listedTitles()[0]).toBe("1Changed");
    expect(presenting.textContent).not.toContain("Changed");
    // Tab moves focus nowhere: it stays on the slide, or returns to it.
    for (const shiftKey of [false, true]) {
      expect(fireEvent.keyDown(presenting, { key: "Tab", shiftKey })).toBe(
        false,
      );
      expect(document.activeElement).toBe(presenting);
    }
    present.focus();
    expect(fireEvent.keyDown(present, { key: "Tab" })).toBe(false);
    expect(document.activeElement).toBe(presenting);
    // Escape leaves from wherever focus is.
    present.focus();
    fireEvent.keyDown(present, { key: "Escape" });
    expect(screen.queryByTestId(testId("presenting"))).toBeNull();
    expect(document.activeElement).toBe(present);
  });
});

describe("open deck announced changes", () => {
  it("passes a change of this deck, and of every deck, to the controller, and ignores other decks", async () => {
    const context = await opened();
    context.server.state.document = deck(slide("s_a"), slide("s_n"));
    context.server.state.version = 2;
    context.emit({
      changeKind: "invalidate",
      reasonCode: "saved",
      resourceId: "70000000-0000-4000-8000-000000000999",
    });
    expect(context.server.read).toHaveBeenCalledOnce();
    context.emit({
      changeKind: "invalidate",
      reasonCode: "saved",
      resourceId: compositionId,
    });
    await screen.findByTestId(reportBuilderSlideTestId("s_n"));
    expect(context.server.read).toHaveBeenCalledTimes(2);
    context.emit({
      changeKind: "invalidate",
      reasonCode: "reset_required",
      resourceId: "*",
    });
    await vi.waitFor(() =>
      expect(context.server.read).toHaveBeenCalledTimes(3),
    );
    context.emit({
      changeKind: "invalidate",
      reasonCode: "exports_changed",
      resourceId: compositionId,
    });
    fireEvent.click(screen.getByTestId(testId("export")));
    expect(regions.exportPanel).toMatchObject({ exportsRevision: 1 });
  });
});
