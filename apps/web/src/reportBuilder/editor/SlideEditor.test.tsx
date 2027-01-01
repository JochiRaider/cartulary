import {
  type Area,
  type Block,
  type DeckDocument,
  type DiagramBody,
  type DiagramResult,
  deckIconGlyphs,
  deckIconNames,
  deckLimits,
  deckSchemaID,
  type FlowchartPlaces,
  type ImageBody,
  type Slide,
} from "@cartulary/slide-kit";
import {
  cartularyReportBuilderTypingContract,
  type ReportBuilderSelector,
  reportBuilderBlockTestId,
  reportBuilderColumnTestId,
  reportBuilderDrawingPartTestId,
  reportBuilderImagePartTestId,
  reportBuilderRecordTestId,
  reportBuilderRowTestId,
  reportBuilderTestId,
  type StableTestId,
} from "@cartulary/ui-contracts";
import {
  act,
  cleanup,
  createEvent,
  fireEvent,
  render,
  screen,
  waitFor,
  within,
} from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { useCallback, useMemo, useState } from "react";
import {
  afterAll,
  afterEach,
  beforeEach,
  describe,
  expect,
  it,
  vi,
} from "vitest";

import type { EvidencePreviewClient } from "../../services/evidencePreviewClient";
import type { ReportCompositionClient } from "../../services/reportCompositionClient";
import { BuilderContext, type BuilderServices } from "../builderContext";
import type { RecordChange } from "../deck/recordChecks";
import { recordDragType } from "../drawer/recordInsertion";
import type { DeckEdit } from "../model/DeckController";
import type { BlockPlace } from "../model/deckEdits";
import { counterIds } from "../model/deckModelTestSupport";
import { plainContent } from "../model/slideText";
import { createSlideImageStore } from "../view/slideImageStore";
import type { SlideImage } from "../view/slideImages";
import type { SlideViewContext } from "../view/slideViewContext";
import type { SlideViewReport } from "../view/slideViewController";
import { imageBlock, pngFile, previewClient } from "./blockDrawerTestSupport";
import { readableFlowchart } from "./drawingEdits";
import {
  type CanvasInsertion,
  type DrawingState,
  newDiagramText,
  SlideEditor,
} from "./SlideEditor";

// jsdom cannot decode or paint an image, so the live view is handed the
// picture after crop and covers; the stored grid is still read through the
// preview client, as the crop handles read it.
const slideImages = vi.hoisted(() => ({
  load: vi.fn<(...args: unknown[]) => Promise<SlideImage>>(),
}));
vi.mock("../view/slideImages", async (importOriginal) => ({
  ...(await importOriginal<typeof import("../view/slideImages")>()),
  loadSlideImage: slideImages.load,
}));

const incidentId = "10000000-0000-4000-8000-000000000001";

const text = (blockId: string, words: string, step = 0): Block => ({
  block_id: blockId,
  kind: "text",
  height: null,
  step,
  dimmed: false,
  sources: [],
  text: { content: plainContent(words), size: "normal" },
  diagram: null,
  image: null,
});
const diagram = (blockId: string): Block => ({
  block_id: blockId,
  kind: "diagram",
  height: 1,
  step: 0,
  dimmed: false,
  sources: [],
  text: null,
  diagram: {
    mermaid: "flowchart LR\n  a --> b",
    positions: [],
    reveals: [],
    dimmed_boxes: [],
    marks: [],
  },
  image: null,
});

// Row 1: column 1 holds two text blocks, column 2 a diagram; row 2: a strip.
const findings = (): Slide => ({
  slide_id: "s_1",
  title: "Findings",
  notes: "Say this",
  rows: [
    {
      height: null,
      columns: [
        { width: 6, blocks: [text("b_1", "First"), text("b_2", "Second")] },
        { width: 6, blocks: [diagram("b_3")] },
      ],
    },
    { height: null, columns: [{ width: 12, blocks: [text("b_4", "Strip")] }] },
  ],
});

// jsdom lays nothing out. The slide is given the kit's geometry at 1280 by
// 720: padding 26/40, a 40 px title, rows splitting the body with 12 px
// gaps, twelve grid tracks with 28 px gaps, blocks 100 px tall.
const track = (1200 - 11 * 28) / 12;
function slideLayout(element: HTMLElement) {
  if (!(element.getRootNode() instanceof ShadowRoot)) return null;
  // An image block's frame sits at the block's top left and its picture at
  // the frame's, both offsets in their positioned parents.
  if (element instanceof HTMLImageElement) return { x: 0, y: 0, ...picture };
  if (element.classList.contains("frame"))
    return { x: 0, y: 0, width: 1200, height: 100 };
  const page = element.closest(".slide");
  const titled = [...(page?.children ?? [])].some((child) =>
    child.classList.contains("title"),
  );
  const top = titled ? 78 : 26;
  const body = { x: 40, y: top, width: 1200, height: 700 - top };
  const list = element.classList;
  if (list.contains("slide")) return { x: 0, y: 0, width: 1280, height: 720 };
  if (list.contains("title")) return { x: 40, y: 26, width: 1200, height: 40 };
  if (list.contains("body")) return body;
  const row = element.closest(".row");
  const parent = row?.parentElement;
  if (!row || !parent) return null;
  const rows = [...parent.children];
  const height = (body.height - (rows.length - 1) * 12) / rows.length;
  const rowRect = {
    x: 40,
    y: top + rows.indexOf(row) * (height + 12),
    width: 1200,
    height,
  };
  if (list.contains("row")) return rowRect;
  const column = element.closest<HTMLElement>(".column");
  if (!column) return null;
  const [start = 1, span = 12] = column.style.gridColumn
    .split(/\s*\/\s*span\s*/)
    .map(Number);
  const columnRect = {
    ...rowRect,
    x: 40 + (start - 1) * (track + 28),
    width: span * track + (span - 1) * 28,
  };
  if (list.contains("column")) return columnRect;
  const block = element.closest(".block");
  if (!block) return null;
  const index = [...column.children].indexOf(block);
  return {
    ...columnRect,
    y: columnRect.y + index * 112,
    height: 100,
  };
}

const offsets = {
  offsetLeft: "x",
  offsetTop: "y",
  offsetWidth: "width",
  offsetHeight: "height",
} as const;
const region = { width: 1280, height: 720, ribbon: 38 };
// The size the kit draws an image's picture at, in slide pixels.
const picture = { width: 200, height: 100 };

class TestPointerEvent extends MouseEvent {
  readonly pointerId: number;
  constructor(type: string, init: PointerEventInit = {}) {
    super(type, init);
    this.pointerId = init.pointerId ?? 0;
  }
}
const hadPointerEvent = "PointerEvent" in window;
if (!hadPointerEvent)
  Object.defineProperty(window, "PointerEvent", {
    configurable: true,
    value: TestPointerEvent,
  });
afterAll(() => {
  if (!hadPointerEvent) Reflect.deleteProperty(window, "PointerEvent");
});

// jsdom has no object URLs and does not decode images; the kit uses both. It
// lays out no text and has no editing commands; the text editor asks for both.
const noRects = Object.assign([], { item: () => null });
const shims = [
  [URL, "createObjectURL", () => "blob:slide-image"],
  [URL, "revokeObjectURL", () => {}],
  [HTMLImageElement.prototype, "decode", async () => {}],
  [window, "scrollBy", () => {}],
  [Document.prototype, "execCommand", () => false],
  [Document.prototype, "elementFromPoint", () => null],
  [ShadowRoot.prototype, "elementFromPoint", () => null],
  [Range.prototype, "getClientRects", () => noRects],
  [Range.prototype, "getBoundingClientRect", () => new DOMRect()],
] as const;
const shimmed = shims.map(
  ([target, name]) =>
    [target, name, Object.getOwnPropertyDescriptor(target, name)] as const,
);
for (const [target, name, value] of shims)
  Object.defineProperty(target, name, { configurable: true, value });
afterAll(() => {
  for (const [target, name, descriptor] of shimmed)
    if (descriptor) Object.defineProperty(target, name, descriptor);
    else Reflect.deleteProperty(target, name);
});

beforeEach(() => {
  region.width = 1280;
  region.height = 720;
  region.ribbon = 38;
  picture.width = 200;
  picture.height = 100;
  slideImages.load.mockReset();
  slideImages.load.mockResolvedValue({ kind: "shown", png: pngFile(1, 1) });
  for (const [name, member] of Object.entries(offsets))
    vi.spyOn(
      HTMLElement.prototype,
      name as keyof typeof offsets,
      "get",
    ).mockImplementation(function (this: HTMLElement) {
      if (member === "height" && this.classList.contains("rb-ribbon-room"))
        return region.ribbon;
      return slideLayout(this)?.[member] ?? 0;
    });
  vi.spyOn(HTMLElement.prototype, "clientWidth", "get").mockImplementation(
    function (this: HTMLElement) {
      return this.classList.contains("rb-canvas-stage") ? region.width : 0;
    },
  );
  vi.spyOn(HTMLElement.prototype, "clientHeight", "get").mockImplementation(
    function (this: HTMLElement) {
      return this.classList.contains("rb-canvas-stage") ? region.height : 0;
    },
  );
});
afterEach(() => {
  cleanup();
  vi.restoreAllMocks();
});

const slideView: Omit<SlideViewContext, "images"> = {
  incidentId,
  frame: {
    draw: () => new Promise(() => {}),
    refused: () => false,
    onRefusal: () => () => {},
    close: () => {},
  },
  previews: { issue: vi.fn(), read: vi.fn() },
  fonts: Promise.resolve(),
};

function renderEditor(
  slide: Slide,
  options: {
    readonly writable?: boolean;
    readonly step?: number;
    readonly selected?: string | null;
    readonly previews?: EvidencePreviewClient;
    /** Answers the diagram frame's draws; unanswered otherwise. */
    readonly drawing?: (body: DiagramBody) => DiagramResult;
    /** Receives the drawing and its selected boxes. */
    readonly onDrawing?: (drawing: DrawingState | null) => void;
    /** Kept current with where an insertion goes. */
    readonly insertionRef?: { current: CanvasInsertion | null };
    /** Receives a record dropped on the canvas. */
    readonly onDropRecord?: (
      at: { readonly x: number; readonly y: number },
      place: CanvasInsertion,
    ) => void;
    /** Blocks whose copied text changed, and the choice's receiver. */
    readonly changes?: ReadonlyMap<string, readonly RecordChange[]>;
    readonly onRecordChoice?: (
      blockId: string,
      recordId: string,
      choice: "update" | "keep",
    ) => void;
  } = {},
) {
  const state: {
    document: DeckDocument;
    changes: number;
    selections: (string | null)[];
    steps: number[];
    images: BlockPlace[];
    reports: SlideViewReport[];
    edits: number;
  } = {
    document: { schema_id: deckSchemaID, slides: [slide] },
    changes: 0,
    selections: [],
    steps: [],
    images: [],
    reports: [],
    edits: 0,
  };
  const announce = vi.fn();
  const services: BuilderServices = {
    incidentId,
    accountId: "40000000-0000-4000-8000-000000000001",
    writable: options.writable ?? true,
    client: {} as ReportCompositionClient,
    previews: options.previews ?? slideView.previews,
    evidence: { page: vi.fn(), read: vi.fn() },
    records: { search: vi.fn(), read: vi.fn() },
    accessSuspended: false,
    // A store for this render only: none of its images outlive the test.
    slideView: {
      ...slideView,
      frame: answerDraws(options.drawing),
      images: createSlideImageStore({
        previews: options.previews ?? slideView.previews,
        incidentId,
      }),
    },
    announce,
    onDeckChange: () => () => {},
    onAuthorizationDenied: () => {},
  };
  function Harness() {
    const [document, setDocument] = useState(state.document);
    const [selected, setSelected] = useState(options.selected ?? null);
    const [step, setStep] = useState(options.step ?? 1);
    const [slot, setSlot] = useState<HTMLDivElement | null>(null);
    const ids = useMemo(counterIds, []);
    const change = useCallback(
      (edit: DeckEdit) => {
        state.changes += 1;
        const result = edit(state.document, ids);
        if (!result.ok) return result.refusal;
        state.document = result.document;
        setDocument(result.document);
        return null;
      },
      [ids],
    );
    const onSelectBlock = useCallback((blockId: string | null) => {
      state.selections.push(blockId);
      setSelected(blockId);
    }, []);
    return (
      <BuilderContext.Provider value={services}>
        <div className="rb-ribbon-room">
          <div data-testid="ribbon-slot" ref={setSlot} />
        </div>
        <SlideEditor
          change={change}
          onEditBlock={() => {
            state.edits += 1;
          }}
          onInsertImage={(place) => state.images.push(place)}
          onReport={(report) => state.reports.push(report)}
          onSelectBlock={onSelectBlock}
          {...(options.onDrawing ? { onDrawing: options.onDrawing } : {})}
          {...(options.insertionRef
            ? { insertionRef: options.insertionRef }
            : {})}
          {...(options.onDropRecord
            ? { onDropRecord: options.onDropRecord }
            : {})}
          {...(options.changes ? { changes: options.changes } : {})}
          {...(options.onRecordChoice
            ? { onRecordChoice: options.onRecordChoice }
            : {})}
          onStep={(next) => {
            state.steps.push(next);
            setStep(next);
          }}
          selectedBlockId={selected}
          slide={document.slides[0] as Slide}
          step={step}
          toolSlot={slot}
          writable={options.writable ?? true}
        />
      </BuilderContext.Provider>
    );
  }
  const view = render(<Harness />);
  return {
    ...view,
    images: services.slideView.images,
    /** Renders the editor again with nothing changed. */
    redraw: () => view.rerender(<Harness />),
    state,
    announce,
    slide: () => state.document.slides[0] as Slide,
    root: () =>
      screen.getByTestId(reportBuilderTestId("canvas-slide"))
        .shadowRoot as ShadowRoot,
  };
}

function answerDraws(
  drawing: ((body: DiagramBody) => DiagramResult) | undefined,
): SlideViewContext["frame"] {
  if (drawing === undefined) return slideView.frame;
  return {
    ...slideView.frame,
    draw: async (_blockId, body) => ({ result: drawing(body), line: null }),
  };
}

/** Lets the deck fonts settle and the view draw. */
const drawn = () => act(async () => {});

const select = (blockId: string) =>
  screen.getByTestId(reportBuilderBlockTestId(blockId, "select"));
const status = () =>
  within(screen.getByTestId("ribbon-slot")).getByRole("status");

/**
 * The ribbon's commands, each with the icon it draws before its label (Design
 * §3.10). Every command has an icon and keeps its label, and commands with
 * different labels draw different glyphs.
 */
function ribbonIcons(): Record<string, string | null> {
  const commands = within(screen.getByTestId("ribbon-slot"))
    .getAllByRole("button")
    .map((button) => {
      // Its first node: the icon comes before the label's text.
      const icon =
        button.firstChild instanceof Element ? button.firstChild : null;
      return {
        label: button.textContent ?? "",
        icon: icon?.getAttribute("data-icon") ?? null,
        glyph: icon?.innerHTML ?? "",
      };
    });
  for (const command of commands) {
    expect(command.label).not.toBe("");
    expect(command.icon, command.label).not.toBeNull();
  }
  const labels = new Set(commands.map((command) => command.label));
  const glyphs = new Set(commands.map((command) => command.glyph));
  expect(glyphs.size, [...labels].join(", ")).toBe(labels.size);
  return Object.fromEntries(
    commands.map((command) => [command.label, command.icon]),
  );
}

/** A text editor's own element, once its library has opened it. */
async function textEditor(): Promise<HTMLElement> {
  const host = await screen.findByTestId(
    reportBuilderTestId("canvas-text-editor"),
  );
  const editor = host.shadowRoot?.querySelector<HTMLElement>("[role=textbox]");
  if (!editor) throw new Error("the text editor did not open");
  return editor;
}
/** Opens a text block's editor by key, which puts the caret at the end:
 * jsdom has no place for a press. */
async function openText(user: User, blockId: string): Promise<HTMLElement> {
  select(blockId).focus();
  await user.keyboard("{Enter}");
  return textEditor();
}
const noTextEditor = () =>
  expect(
    screen.queryByTestId(reportBuilderTestId("canvas-text-editor")),
  ).toBeNull();
/** Whether focus, and with it typing, is in the text. */
const inText = (editor: HTMLElement) =>
  document.activeElement ===
    screen.queryByTestId(reportBuilderTestId("canvas-text-editor")) &&
  (editor.getRootNode() as ShadowRoot).activeElement === editor;
/** Puts text at the caret as a paste does: jsdom types nothing. */
function putText(editor: HTMLElement, words: string) {
  const event = new Event("paste", { bubbles: true, cancelable: true });
  Object.defineProperty(event, "clipboardData", {
    value: { getData: (type: string) => (type === "text/plain" ? words : "") },
  });
  fireEvent(editor, event);
}
const textTool = (name: ReportBuilderSelector) =>
  screen.getByTestId(reportBuilderTestId(name));
const contentOf = (slide: Slide, column = 0, index = 0) =>
  slide.rows[0]?.columns[column]?.blocks[index]?.text?.content;

type Menu = "block-menu" | "column-menu" | "row-menu";
type User = ReturnType<typeof userEvent.setup>;

/** Opens one of the ribbon's arrange menus and returns it. */
async function openMenu(user: User, menu: Menu): Promise<HTMLElement> {
  await user.click(screen.getByTestId(reportBuilderTestId(menu)));
  return screen.getByRole("menu");
}

/** Chooses an item from one of the ribbon's arrange menus. */
async function fromMenu(user: User, menu: Menu, item: StableTestId) {
  await openMenu(user, menu);
  await user.click(screen.getByTestId(item));
}

describe("slide canvas", () => {
  it("draws the slide with the live view scaled to fit and passes every report on", async () => {
    region.width = 640;
    region.height = 600;
    const { state, root } = renderEditor(findings());
    await drawn();
    const host = screen.getByTestId(reportBuilderTestId("canvas-slide"));
    expect(host.style.width).toBe("1280px");
    expect(host.style.transform).toBe("scale(0.5)");
    expect(host.parentElement?.style.width).toBe("640px");
    expect(host.parentElement?.style.height).toBe("360px");
    expect(root().querySelector(".title")?.textContent).toBe("Findings");
    expect(root().querySelectorAll(".block")).toHaveLength(4);
    expect(state.reports.at(-1)).toMatchObject({ fonts: "ready" });
    expect(state.reports.at(-1)?.diagrams.has("b_3")).toBe(true);
    // Overlays sit on the drawn blocks, in screen pixels.
    const overlay = screen.getByTestId(reportBuilderBlockTestId("b_2"));
    expect(overlay.style.top).toBe(`${((78 + 112) * 0.5).toString()}px`);
    expect(overlay.style.height).toBe("50px");
  });

  it("edits the title in place with one change per input and keeps the text on Escape", async () => {
    const user = userEvent.setup();
    const { state, slide, root } = renderEditor(findings());
    await drawn();
    await user.click(
      screen.getByRole("button", { name: "Slide title: Findings" }),
    );
    const input = screen.getByTestId(reportBuilderTestId("slide-title-input"));
    expect(document.activeElement).toBe(input);
    expect((input as HTMLInputElement).value).toBe("Findings");
    await user.type(input, "!?");
    expect(state.changes).toBe(2);
    expect(slide().title).toBe("Findings!?");
    expect(root().querySelector(".title")?.textContent).toBe("Findings!?");
    await user.keyboard("{Escape}");
    expect(
      screen.queryByTestId(reportBuilderTestId("slide-title-input")),
    ).toBeNull();
    expect(slide().title).toBe("Findings!?");
    expect(document.activeElement).toBe(
      screen.getByRole("button", { name: "Slide title: Findings!?" }),
    );
  });

  it("allows an empty title and offers its place over the top of the slide", async () => {
    const user = userEvent.setup();
    const { slide, root } = renderEditor({ ...findings(), title: "T" });
    await drawn();
    await user.click(screen.getByRole("button", { name: "Slide title: T" }));
    await user.keyboard("{Backspace}");
    expect(slide().title).toBe("");
    expect(root().querySelector(".title")).toBeNull();
    await user.keyboard("{Escape}");
    const button = screen.getByRole("button", { name: "Slide title" });
    expect(button.style.top).toBe("0px");
    expect(button.style.height).toBe("26px");
  });

  it("selects a text block and edits its text in place, keeping the text on Escape", async () => {
    const user = userEvent.setup();
    const { state, slide, root } = renderEditor(findings());
    await drawn();
    const editor = await openText(user, "b_1");
    expect(state.selections).toEqual(["b_1"]);
    expect(inText(editor)).toBe(true);
    expect(editor.getAttribute("aria-label")).toBe("Text");
    expect(editor.textContent).toBe("First");
    // The slide still draws the block, for its place, and hides it under the
    // editor; opening it changed nothing.
    const block = () => root().querySelector<HTMLElement>(".block");
    expect(block()?.style.visibility).toBe("hidden");
    expect(state.changes).toBe(0);
    // Marks are characters.
    putText(editor, " **one**");
    expect(state.changes).toBe(1);
    expect(contentOf(slide())).toEqual(plainContent("First **one**"));
    expect(editor.textContent).toBe("First **one**");
    expect(block()?.textContent).toBe("First **one**");
    // An empty line where the caret is belongs to the editor: the slide keeps
    // its room, and nothing stored changes until a word follows it.
    fireEvent.keyDown(editor, { key: "Enter" });
    expect(editor.querySelectorAll("p")).toHaveLength(2);
    expect(block()?.querySelectorAll("p")).toHaveLength(2);
    expect(state.changes).toBe(1);
    putText(editor, "- x");
    expect(contentOf(slide())).toEqual(plainContent("First **one**\n\n- x"));
    fireEvent.keyDown(editor, { key: "Escape" });
    noTextEditor();
    expect(document.activeElement).toBe(select("b_1"));
    expect(block()?.style.visibility).toBe("");
    expect(state.selections).toEqual(["b_1"]);
    expect(contentOf(slide())).toEqual(plainContent("First **one**\n\n- x"));
  });

  it("shows the text tools while text is edited, each acting on the text and giving it focus back", async () => {
    const user = userEvent.setup();
    const { state, slide } = renderEditor(findings());
    await drawn();
    const editor = await openText(user, "b_1");
    expect(ribbonIcons()).toEqual({
      Bold: "bold",
      Italic: "italic",
      Code: "inline_code",
      "Bulleted list": "bulleted_list",
      "Numbered list": "numbered_list",
      "Code block": "code_block",
      Strip: "strip",
      Table: "table",
      Badge: "badge",
      Swatch: "swatch",
      Step: "step",
      Dim: "dim",
      Done: "done",
    });
    const pressed = () =>
      within(screen.getByTestId("ribbon-slot"))
        .getAllByRole("button", { pressed: true })
        .map((button) => button.textContent);
    // Selected characters take a form and give it back.
    fireEvent.keyDown(editor, { key: "a", ctrlKey: true });
    for (const [name, kind] of [
      ["text-bold", "bold"],
      ["text-italic", "italic"],
      ["text-code", "code"],
    ] as const) {
      await user.click(textTool(name));
      expect(contentOf(slide())).toEqual([
        { kind: "paragraph", lines: [[{ kind, text: "First" }]] },
      ]);
      expect(pressed()).toEqual([textTool(name).textContent]);
      expect(inText(editor)).toBe(true);
    }
    await user.click(textTool("text-code"));
    expect(contentOf(slide())).toEqual(plainContent("First"));
    expect(state.changes).toBe(4);
    // Bold has a key. Undo takes one use of a tool back at a time, and stays
    // the text's when it has nothing left: the deck's would act behind it.
    const press = (key: string) =>
      fireEvent.keyDown(editor, { key, ctrlKey: true });
    press("b");
    expect(pressed()).toEqual([textTool("text-bold").textContent]);
    press("z");
    expect(contentOf(slide())).toEqual(plainContent("First"));
    press("z");
    expect(contentOf(slide())).toEqual([
      { kind: "paragraph", lines: [[{ kind: "code", text: "First" }]] },
    ]);
    for (const _ of ["italic", "bold", "plain", "nothing left", "still"])
      expect(press("z")).toBe(false);
    expect(contentOf(slide())).toEqual(plainContent("First"));
    // What was typed right before a tool is a step of its own.
    putText(editor, "Second");
    await user.click(textTool("text-bullets"));
    press("z");
    expect(contentOf(slide())).toEqual(plainContent("Second"));
    press("z");
    expect(contentOf(slide())).toEqual(plainContent("First"));
    for (const [name, kind] of [
      ["text-badge", "badge"],
      ["text-swatch", "swatch"],
    ] as const) {
      await user.click(textTool(name));
      expect(contentOf(slide())).toEqual([
        {
          kind: "paragraph",
          lines: [[{ kind, text: "First", color: "grey" }]],
        },
      ]);
    }
    // Step and Dim act on the block, and its text stays in edit.
    const blocksOf = (of: Slide) =>
      of.rows.flatMap((row) => row.columns.flatMap(({ blocks }) => blocks));
    for (const dimmed of [true, false]) {
      await user.click(screen.getByTestId(reportBuilderTestId("dim")));
      expect(blocksOf(slide())[0]?.dimmed).toBe(dimmed);
      expect(inText(editor)).toBe(true);
    }
    await user.click(screen.getByTestId(reportBuilderTestId("step-menu")));
    await user.click(screen.getByRole("menuitemradio", { name: "Step 1" }));
    expect(blocksOf(slide())[0]?.step).toBe(1);
    act(() => editor.focus());
    expect(inText(editor)).toBe(true);
    // The badge became a swatch: a label has one form.
    expect(pressed()).toEqual([textTool("text-swatch").textContent]);
    expect(textTool("text-badge").getAttribute("aria-pressed")).toBe("false");
    // The menu for the color is there while the caret is in a label.
    await user.click(textTool("text-color"));
    const colors = screen.getAllByRole("menuitemradio");
    expect(
      colors.map((item) => [
        item.textContent,
        item.getAttribute("aria-checked"),
      ]),
    ).toEqual([
      ["Red", "false"],
      ["Blue", "false"],
      ["Navy", "false"],
      ["Grey", "true"],
      ["Dashed", "false"],
    ]);
    await user.click(colors[2] as HTMLElement);
    expect(contentOf(slide())).toEqual([
      {
        kind: "paragraph",
        lines: [[{ kind: "swatch", text: "First", color: "navy" }]],
      },
    ]);
    expect(inText(editor)).toBe(true);
    await user.click(textTool("text-swatch"));
    expect(screen.queryByTestId(reportBuilderTestId("text-color"))).toBeNull();
    // Whole lines: a strip, a code block with its language, and lists.
    await user.click(textTool("text-strip"));
    expect(contentOf(slide())).toEqual([
      { kind: "strip", segments: [{ text: "First", color: "grey" }] },
    ]);
    await user.click(textTool("text-code-block"));
    await user.click(textTool("text-language"));
    const languages = screen.getAllByRole("menuitemradio");
    expect(languages.map((item) => item.textContent)).toEqual([
      "No language",
      "PowerShell",
      "Shell",
      "KQL",
      "SPL",
      "Log",
      "JSON",
      "SQL",
    ]);
    await user.click(languages[3] as HTMLElement);
    expect(contentOf(slide())).toEqual([
      { kind: "code", language: "kql", text: "First" },
    ]);
    expect(inText(editor)).toBe(true);
    await user.click(textTool("text-code-block"));
    await user.click(textTool("text-bullets"));
    expect(contentOf(slide())).toMatchObject([
      { kind: "list", ordered: false },
    ]);
    expect(pressed()).toEqual(["Bulleted list"]);
    // Done ends the edit on the block, and the canvas's own tools are back.
    await user.click(textTool("text-done"));
    noTextEditor();
    expect(document.activeElement).toBe(select("b_1"));
    expect(ribbonIcons()).toMatchObject({
      Text: "text",
      "Edit block": "edit_block",
    });
  });

  it("keeps the ribbon's room as it was while text is edited, until the window changes its size", async () => {
    const user = userEvent.setup();
    renderEditor(findings());
    await drawn();
    const room = screen
      .getByTestId("ribbon-slot")
      .closest<HTMLElement>(".rb-ribbon-room") as HTMLElement;
    expect(room.style.blockSize).toBe("");
    let editor = await openText(user, "b_1");
    expect(room.style.blockSize).toBe("38px");
    // The room it had before the edit, not what the text's tools need.
    region.ribbon = 70;
    putText(editor, "x");
    expect(room.style.blockSize).toBe("38px");
    fireEvent(window, new Event("resize"));
    expect(room.style.blockSize).toBe("");
    fireEvent.keyDown(editor, { key: "Escape" });
    region.ribbon = 38;
    editor = await openText(user, "b_1");
    fireEvent.keyDown(editor, { key: "Escape" });
    expect(room.style.blockSize).toBe("");
  });

  it("sets a numbered list's start with Enter in its field and leaves it as it was otherwise", async () => {
    const user = userEvent.setup();
    const { slide } = renderEditor(findings());
    await drawn();
    const editor = await openText(user, "b_1");
    expect(screen.queryByTestId(reportBuilderTestId("text-start"))).toBeNull();
    await user.click(textTool("text-numbers"));
    const markers = () => {
      const [list] = contentOf(slide()) ?? [];
      return list?.kind === "list" && list.items.map((item) => item.marker);
    };
    expect(markers()).toEqual(["1."]);
    const field = screen.getByRole("textbox", { name: "Start at" });
    expect(field).toBe(textTool("text-start"));
    expect((field as HTMLInputElement).value).toBe("1");
    // The field takes focus and the edit goes on; it holds digits only.
    await user.click(field);
    await user.clear(field);
    await user.type(field, "1x2");
    expect((field as HTMLInputElement).value).toBe("12");
    expect(markers()).toEqual(["1."]);
    await user.keyboard("{Enter}");
    expect(markers()).toEqual(["12."]);
    expect(inText(editor)).toBe(true);
    await user.click(field);
    await user.type(field, "3");
    await user.keyboard("{Escape}");
    expect(markers()).toEqual(["12."]);
    expect((field as HTMLInputElement).value).toBe("12");
    expect(inText(editor)).toBe(true);
    await user.click(field);
    await user.clear(field);
    await user.keyboard("{Enter}");
    expect(markers()).toEqual(["12."]);
    expect(inText(editor)).toBe(true);
  });

  it("makes a table of the text and offers its rows, columns, headings and column width while the caret is in it", async () => {
    const user = userEvent.setup();
    const { slide } = renderEditor(findings());
    await drawn();
    const editor = await openText(user, "b_1");
    const parts = () =>
      screen.queryByTestId(reportBuilderTestId("text-table-parts"));
    expect(parts()).toBeNull();
    const cell = (text: string) => ({
      lines: text === "" ? [] : [[{ kind: "plain", text }]],
    });
    const held = () => {
      const [table] = contentOf(slide()) ?? [];
      return table?.kind === "table" ? table : null;
    };
    await user.click(textTool("text-table"));
    expect(contentOf(slide())).toEqual([
      {
        kind: "table",
        header: false,
        widths: [50, 50],
        rows: [
          [cell("First"), cell("")],
          [cell(""), cell("")],
        ],
      },
    ]);
    expect(textTool("text-table").getAttribute("aria-pressed")).toBe("true");
    expect(inText(editor)).toBe(true);
    // The forms of lines are not for a cell.
    for (const name of [
      "text-bullets",
      "text-numbers",
      "text-code-block",
      "text-strip",
    ] as const)
      expect(textTool(name)).toHaveProperty("disabled", true);
    const choose = async (name: string, role = "menuitem") => {
      await user.click(textTool("text-table-parts"));
      await user.click(screen.getByRole(role, { name }));
      expect(inText(editor)).toBe(true);
    };
    await user.click(textTool("text-table-parts"));
    expect(
      [...screen.getByRole("menu").children].map((item) => item.textContent),
    ).toEqual([
      "Row above",
      "Row below",
      "Column left",
      "Column right",
      "Remove rows",
      "Remove columns",
      "Header row",
    ]);
    const heading = () =>
      screen
        .getByRole("menuitemcheckbox", { name: "Header row" })
        .getAttribute("aria-checked");
    expect(heading()).toBe("false");
    await user.keyboard("{Escape}");
    await choose("Header row", "menuitemcheckbox");
    expect(held()?.header).toBe(true);
    await user.click(textTool("text-table-parts"));
    expect(heading()).toBe("true");
    await user.keyboard("{Escape}");
    await choose("Row above");
    expect(held()?.rows).toHaveLength(3);
    await choose("Column right");
    expect(held()?.widths).toEqual([50, 50, 50]);
    // The width is of the caret's column, set by Enter.
    const field = screen.getByRole("textbox", { name: "Column width" });
    expect(field).toBe(textTool("text-column-width"));
    expect(field).toHaveProperty("value", "33");
    await user.click(field);
    await user.clear(field);
    await user.type(field, "4%0");
    expect(field).toHaveProperty("value", "40");
    expect(held()?.widths).toEqual([50, 50, 50]);
    await user.keyboard("{Enter}");
    expect(inText(editor)).toBe(true);
    const [first = 0, ...others] = held()?.widths ?? [];
    expect(first / (first + (others[0] ?? 0) + (others[1] ?? 0))).toBeCloseTo(
      0.4,
      2,
    );
    expect(others[0]).toBe(others[1]);
    expect(field).toHaveProperty("value", "40");
    await choose("Remove columns");
    await choose("Remove rows");
    // Tab goes on to the next cell and adds a row behind the last one.
    const rows = held()?.rows.length ?? 0;
    for (let presses = 0; presses < 2 * rows; presses += 1)
      if (held()?.rows.length === rows)
        fireEvent.keyDown(editor, { key: "Tab" });
    expect(held()?.rows).toHaveLength(rows + 1);
    // From the first cell Shift+Tab goes to the text tools, and Alt+F10 does
    // from any place; Escape goes back to the text.
    fireEvent.keyDown(editor, { key: "F10", altKey: true });
    expect(document.activeElement).toBe(textTool("text-bold"));
    await user.keyboard("{Escape}");
    expect(inText(editor)).toBe(true);
    for (let presses = 0; presses < 2 * rows; presses += 1) {
      expect(inText(editor)).toBe(true);
      fireEvent.keyDown(editor, { key: "Tab", shiftKey: true });
    }
    fireEvent.keyDown(editor, { key: "Tab", shiftKey: true });
    expect(document.activeElement).toBe(textTool("text-bold"));
    await user.keyboard("{Escape}");
    await user.click(textTool("text-table"));
    expect(held()).toBeNull();
    expect(parts()).toBeNull();
  });

  it("refuses a pasted table past a deck's rows whole and says why", async () => {
    const user = userEvent.setup();
    const { slide } = renderEditor(findings());
    await drawn();
    const editor = await openText(user, "b_1");
    const copy = (rows: number) => {
      const row = "<tr><td>a</td><td>b</td></tr>";
      const held: Record<string, string> = {
        "text/html": `<table>${row.repeat(rows)}</table>`,
        "text/plain": "a\tb",
      };
      return {
        clipboardData: { getData: (type: string) => held[type] ?? "" },
      };
    };
    const reason = "A table holds at most 40 rows.";
    fireEvent.paste(editor, copy(deckLimits.tableRows + 1));
    expect(screen.getByText(reason)).toBeDefined();
    expect(contentOf(slide())).toEqual(plainContent("First"));
    fireEvent.paste(editor, copy(deckLimits.tableRows));
    expect(screen.queryByText(reason)).toBeNull();
    expect(contentOf(slide())).toMatchObject([
      {},
      { kind: "table", widths: [50, 50] },
    ]);
  });

  it("ends a text edit when focus leaves the text and its tools, and only then", async () => {
    const user = userEvent.setup();
    const { state } = renderEditor(findings());
    await drawn();
    const editor = await openText(user, "b_1");
    // Shift+Tab goes to the tools, where Escape goes back to the text.
    fireEvent.keyDown(editor, { key: "Tab", shiftKey: true });
    expect(document.activeElement).toBe(textTool("text-bold"));
    await user.tab();
    expect(document.activeElement).toBe(textTool("text-italic"));
    await user.keyboard("{Escape}");
    expect(inText(editor)).toBe(true);
    // A window that loses focus keeps the edit: focus comes back to the text.
    fireEvent.blur(editor, { relatedTarget: null });
    expect(await textEditor()).toBe(editor);
    // Another text block opens its own.
    await user.click(select("b_2"));
    const second = await textEditor();
    expect(second).not.toBe(editor);
    expect(second.textContent).toBe("Second");
    expect(inText(second)).toBe(true);
    expect(state.selections).toEqual(["b_1", "b_2"]);
    await user.click(screen.getByTestId(reportBuilderTestId("notes")));
    noTextEditor();
    expect(document.activeElement).toBe(
      screen.getByTestId(reportBuilderTestId("notes")),
    );
    expect(state.changes).toBe(0);
  });

  it("keeps the text it had when the deck refuses a change, and says why", async () => {
    const user = userEvent.setup();
    const { slide } = renderEditor(findings());
    await drawn();
    const editor = await openText(user, "b_1");
    const most = "A text block holds at most 5,000 characters.";
    for (const words of [
      "x".repeat(deckLimits.textCharacters - 4),
      "x".repeat(deckLimits.textCharacters + 1),
    ]) {
      putText(editor, words);
      expect(screen.getByText(most)).toBeDefined();
      expect(editor.textContent).toBe("First");
      expect(contentOf(slide())).toEqual(plainContent("First"));
      putText(editor, "");
    }
    putText(editor, "!");
    expect(screen.queryByText(most)).toBeNull();
    expect(contentOf(slide())).toEqual(plainContent("First!"));
  });

  it("marks an x typed at the end of the in-place text editor as AC-693's accepted input, and no other input", async () => {
    const user = userEvent.setup();
    renderEditor(findings());
    await drawn();
    const editor = await openText(user, "b_1");
    const mark = cartularyReportBuilderTypingContract.start_mark;
    const marks = () => performance.getEntriesByName(mark, "mark").length;
    const input = (data: string, init: InputEventInit = {}) =>
      fireEvent(
        editor,
        new InputEvent("input", {
          bubbles: true,
          data,
          inputType: "insertText",
          ...init,
        }),
      );
    performance.clearMarks(mark);
    input("x");
    expect(marks()).toBe(1);
    input("y");
    input("x", { inputType: "insertFromPaste" });
    input("x", { isComposing: true });
    expect(marks()).toBe(1);
    // An x typed anywhere but at a caret at the end is not the predicate's
    // input.
    fireEvent.keyDown(editor, { key: "a", ctrlKey: true });
    input("x");
    expect(marks()).toBe(1);
    performance.clearMarks(mark);
  });

  it("edits speaker notes below the canvas and returns focus to the notes region on Escape", async () => {
    const user = userEvent.setup();
    const { state, slide } = renderEditor(findings());
    await drawn();
    const notes = screen.getByTestId(reportBuilderTestId("notes"));
    expect((notes as HTMLInputElement).value).toBe("Say this");
    await user.type(notes, "!!");
    expect(state.changes).toBe(2);
    expect(slide().notes).toBe("Say this!!");
    await user.keyboard("{Escape}");
    expect(document.activeElement).toBe(
      screen.getByRole("region", { name: "Speaker notes" }),
    );
    expect(slide().notes).toBe("Say this!!");
  });

  it("shows viewers the slide, title and notes read-only", async () => {
    const user = userEvent.setup();
    const { state, root } = renderEditor(findings(), { writable: false });
    await drawn();
    expect(root().querySelector(".title")?.textContent).toBe("Findings");
    expect(screen.queryByRole("button", { name: /Slide title/ })).toBeNull();
    expect(
      screen.queryByTestId(reportBuilderBlockTestId("b_1", "select")),
    ).toBeNull();
    expect(
      screen.queryByTestId(reportBuilderTestId("block-add-text")),
    ).toBeNull();
    expect(screen.queryByTestId(reportBuilderTestId("row-menu"))).toBeNull();
    const notes = screen.getByTestId(reportBuilderTestId("notes"));
    expect(notes.hasAttribute("readonly")).toBe(true);
    await user.type(notes, "x");
    expect((notes as HTMLInputElement).value).toBe("Say this");
    expect(state.changes).toBe(0);
  });

  it("names why a diagram is not drawn on its block, over the slide and never in it, to viewers and writers", async () => {
    const refused = (): DiagramResult => ({
      ok: false,
      fault: { reason: "diagram_construct_refused", construct: "click" },
    });
    const message = "Diagram not drawn. It uses a click statement.";
    for (const writable of [false, true]) {
      cleanup();
      const { root } = renderEditor(findings(), { writable, drawing: refused });
      await drawn();
      const notice = await screen.findByText(message);
      expect(root().textContent).not.toContain(message);
      // Over b_3, at 654, 78, 586 by 100 on the slide.
      expect([
        notice.parentElement?.style.left,
        notice.parentElement?.style.top,
      ]).toEqual(["654px", "78px"]);
      if (writable)
        expect(select("b_3").getAttribute("aria-describedby")).toBe(notice.id);
    }
    // A diagram that is drawn has no notice.
    cleanup();
    renderEditor(findings(), { drawing: flowchartDrawing(flowchartPlaces()) });
    await drawn();
    expect(screen.queryByText(/Diagram not drawn/)).toBeNull();
  });

  it("selects a block by click or by focus and Enter, outlines it, and Escape with no editor clears nothing", async () => {
    const user = userEvent.setup();
    const { state } = renderEditor(findings());
    await drawn();
    await user.click(select("b_3"));
    expect(state.selections).toEqual(["b_3"]);
    expect(
      screen
        .getByTestId(reportBuilderBlockTestId("b_3"))
        .hasAttribute("data-selected"),
    ).toBe(true);
    expect(select("b_3").getAttribute("aria-pressed")).toBe("true");
    // A diagram is edited in the drawer, not in place: choosing it again
    // opens its controls there.
    noTextEditor();
    expect(state.edits).toBe(0);
    await user.click(select("b_3"));
    expect(state.edits).toBe(1);
    expect(state.selections).toEqual(["b_3", "b_3"]);
    state.selections.length = 1;
    await user.keyboard("{Escape}");
    expect(state.selections).toEqual(["b_3"]);
    select("b_4").focus();
    await user.keyboard("{Enter}");
    expect(state.selections).toEqual(["b_3", "b_4"]);
    expect(select("b_3").getAttribute("aria-pressed")).toBe("false");
  });

  it("adds, moves, sizes and deletes rows with the row controls", async () => {
    const user = userEvent.setup();
    const { slide } = renderEditor(findings());
    await drawn();
    const row = (
      number: number,
      action: "add" | "delete" | "move-earlier" | "move-later" | "size",
    ) => reportBuilderRowTestId("s_1", number, action);
    /** The row menu names the row it acts on; Escape closes it. */
    const rowMenuName = async () => {
      const name = (await openMenu(user, "row-menu")).getAttribute(
        "aria-label",
      );
      await user.keyboard("{Escape}");
      return name;
    };
    // With nothing selected the controls act on the column picked.
    await user.click(
      screen.getByTestId(reportBuilderColumnTestId("s_1", 2, 1)),
    );
    expect(await rowMenuName()).toBe("Row 2 of 2");
    expect(document.activeElement).toBe(
      screen.getByTestId(reportBuilderTestId("row-menu")),
    );
    await user.selectOptions(screen.getByTestId(row(2, "size")), "3");
    expect(slide().rows[1]?.height).toBe(3);
    await fromMenu(user, "row-menu", row(2, "move-earlier"));
    expect(slide().rows.map((each) => each.height)).toEqual([3, null]);
    expect(await rowMenuName()).toBe("Row 1 of 2");
    await fromMenu(user, "row-menu", row(1, "add"));
    expect(slide().rows).toHaveLength(3);
    expect(slide().rows[1]).toEqual({
      height: null,
      columns: [{ width: 12, blocks: [] }],
    });
    expect(await rowMenuName()).toBe("Row 2 of 3");
    await fromMenu(user, "row-menu", row(2, "move-later"));
    expect(slide().rows[2]?.columns[0]?.blocks).toEqual([]);
    await fromMenu(user, "row-menu", row(3, "delete"));
    expect(slide().rows).toHaveLength(2);
    expect(slide().rows[0]?.height).toBe(3);
    expect(document.activeElement).toBe(
      screen.getByTestId(reportBuilderTestId("canvas")),
    );
    await user.click(
      screen.getByTestId(reportBuilderColumnTestId("s_1", 1, 1)),
    );
    await user.selectOptions(screen.getByTestId(row(1, "size")), "auto");
    expect(slide().rows[0]?.height).toBeNull();
  });

  it("adds, moves, resizes and deletes columns with the column controls", async () => {
    const user = userEvent.setup();
    const { slide } = renderEditor(findings());
    await drawn();
    const column = (
      number: number,
      action:
        | "add"
        | "delete"
        | "move-earlier"
        | "move-later"
        | "grow"
        | "shrink",
    ) => reportBuilderColumnTestId("s_1", 1, number, action);
    const widths = () => slide().rows[0]?.columns.map((each) => each.width);
    await user.click(select("b_1"));
    await user.keyboard("{Escape}");
    await fromMenu(user, "column-menu", column(1, "grow"));
    expect(widths()).toEqual([7, 5]);
    await fromMenu(user, "column-menu", column(1, "shrink"));
    await fromMenu(user, "column-menu", column(1, "shrink"));
    expect(widths()).toEqual([5, 7]);
    await fromMenu(user, "column-menu", column(1, "move-later"));
    expect(slide().rows[0]?.columns[1]?.blocks.map((b) => b.block_id)).toEqual([
      "b_1",
      "b_2",
    ]);
    // The selected block's column moved with it.
    await fromMenu(user, "column-menu", column(2, "grow"));
    expect(widths()).toEqual([6, 6]);
    const menu = await openMenu(user, "column-menu");
    expect(menu.getAttribute("aria-label")).toBe("Column 2 of 2, 6/12 wide");
    expect(
      screen.getByTestId(column(2, "move-later")).getAttribute("aria-disabled"),
    ).toBe("true");
    // An unavailable item does nothing and leaves the menu open.
    await user.click(screen.getByTestId(column(2, "move-later")));
    expect(screen.getByRole("menu")).toBe(menu);
    await user.click(screen.getByTestId(column(2, "move-earlier")));
    expect(widths()).toEqual([6, 6]);
    expect(slide().rows[0]?.columns[0]?.blocks[0]?.block_id).toBe("b_1");
    await fromMenu(user, "column-menu", column(1, "add"));
    expect(widths()).toEqual([4, 4, 4]);
    expect(slide().rows[0]?.columns[1]?.blocks).toEqual([]);
    await user.click(
      screen.getByTestId(reportBuilderColumnTestId("s_1", 1, 2)),
    );
    await fromMenu(user, "column-menu", column(2, "delete"));
    expect(widths()).toEqual([6, 6]);
  });

  it("moves, sizes and deletes the selected block with its controls and announces each move once", async () => {
    const user = userEvent.setup();
    const { slide, announce, state } = renderEditor(findings(), {
      selected: "b_2",
    });
    await drawn();
    const control = (
      action:
        | "move-earlier"
        | "move-later"
        | "move-previous-column"
        | "move-next-column"
        | "move-previous-row"
        | "move-next-row"
        | "delete",
    ) => reportBuilderBlockTestId("b_2", action);
    const move = (action: Parameters<typeof control>[0]) =>
      fromMenu(user, "block-menu", control(action));
    const place = () => {
      for (const [row, { columns }] of slide().rows.entries())
        for (const [column, { blocks }] of columns.entries()) {
          const index = blocks.findIndex((block) => block.block_id === "b_2");
          if (index >= 0) return [row, column, index];
        }
      return null;
    };
    await move("move-earlier");
    expect(place()).toEqual([0, 0, 0]);
    expect(announce).toHaveBeenLastCalledWith(
      "Block moved to column 1 of row 1, position 1 of 2",
      "polite",
    );
    // Focus is back on the Block menu, ready for the next move.
    expect(document.activeElement).toBe(
      screen.getByTestId(reportBuilderTestId("block-menu")),
    );
    await openMenu(user, "block-menu");
    expect(
      screen.getByTestId(control("move-earlier")).getAttribute("aria-disabled"),
    ).toBe("true");
    await user.click(screen.getByTestId(control("move-earlier")));
    expect(announce).toHaveBeenCalledTimes(1);
    await user.keyboard("{Escape}");
    await move("move-later");
    expect(place()).toEqual([0, 0, 1]);
    await move("move-next-column");
    expect(place()).toEqual([0, 1, 1]);
    expect(announce).toHaveBeenLastCalledWith(
      "Block moved to column 2 of row 1, position 2 of 2",
      "polite",
    );
    await move("move-next-row");
    expect(place()).toEqual([1, 0, 1]);
    await move("move-previous-row");
    expect(place()).toEqual([0, 0, 1]);
    await move("move-next-column");
    await move("move-previous-column");
    expect(place()).toEqual([0, 0, 1]);
    expect(announce).toHaveBeenCalledTimes(7);
    await user.selectOptions(
      screen.getByTestId(reportBuilderBlockTestId("b_2", "height")),
      "2",
    );
    expect(slide().rows[0]?.columns[0]?.blocks[1]?.height).toBe(2);
    await move("delete");
    expect(place()).toBeNull();
    expect(state.selections.at(-1)).toBeNull();
    expect(document.activeElement).toBe(
      screen.getByTestId(reportBuilderColumnTestId("s_1", 1, 1)),
    );
    expect(announce).toHaveBeenCalledTimes(7);
  });

  it("drags a column boundary showing the change and applies it on release", async () => {
    const { slide, state, root, container } = renderEditor(findings());
    await drawn();
    const handle = container.querySelector(
      ".rb-canvas-boundary--column",
    ) as HTMLElement;
    const x = 40 + 6 * track + 5 * 28 + 14;
    fireEvent.pointerDown(handle, {
      button: 0,
      pointerId: 1,
      clientX: x,
      clientY: 200,
    });
    fireEvent.pointerMove(handle, {
      pointerId: 1,
      clientX: x + 2 * (track + 28),
      clientY: 200,
    });
    const firstColumn = () =>
      root().querySelector<HTMLElement>(".row > .column")?.style.gridColumn;
    expect(firstColumn()).toBe("1 / span 8");
    expect(state.changes).toBe(0);
    fireEvent.pointerUp(handle, {
      pointerId: 1,
      clientX: x + 2 * (track + 28),
      clientY: 200,
    });
    expect(state.changes).toBe(1);
    expect(slide().rows[0]?.columns.map((each) => each.width)).toEqual([8, 4]);
    expect(firstColumn()).toBe("1 / span 8");
  });

  it("drags a row boundary and sets both rows' height shares in one change", async () => {
    const { slide, state, container } = renderEditor(findings());
    await drawn();
    const handle = container.querySelector(
      ".rb-canvas-boundary--row",
    ) as HTMLElement;
    // Each row is 305 px tall; the boundary moves down by 100.
    fireEvent.pointerDown(handle, {
      button: 0,
      pointerId: 1,
      clientX: 600,
      clientY: 389,
    });
    fireEvent.pointerMove(handle, { pointerId: 1, clientX: 600, clientY: 489 });
    fireEvent.pointerUp(handle, { pointerId: 1, clientX: 600, clientY: 489 });
    expect(state.changes).toBe(1);
    expect(slide().rows.map((each) => each.height)).toEqual([2, 1]);
  });

  it("drags a block to another column, marks where it lands and announces the move", async () => {
    const { slide, announce, container, state } = renderEditor(findings());
    await drawn();
    const button = select("b_1");
    fireEvent.pointerDown(button, {
      button: 0,
      pointerId: 1,
      clientX: 200,
      clientY: 120,
    });
    fireEvent.pointerMove(button, { pointerId: 1, clientX: 900, clientY: 300 });
    expect(container.querySelector(".rb-canvas-drop")).not.toBeNull();
    expect(
      screen
        .getByTestId(reportBuilderBlockTestId("b_1"))
        .hasAttribute("data-dragging"),
    ).toBe(true);
    expect(state.changes).toBe(0);
    fireEvent.pointerUp(button, { pointerId: 1, clientX: 900, clientY: 300 });
    fireEvent.click(button, { detail: 1 });
    expect(
      slide().rows[0]?.columns[1]?.blocks.map((block) => block.block_id),
    ).toEqual(["b_3", "b_1"]);
    expect(announce).toHaveBeenCalledExactlyOnceWith(
      "Block moved to column 2 of row 1, position 2 of 2",
      "polite",
    );
    // The click that ends a drag does not select or open the editor.
    expect(state.selections).toEqual([]);
    expect(container.querySelector(".rb-canvas-drop")).toBeNull();
  });

  it("cancels only a drag in progress on Escape and restores the layout", async () => {
    const user = userEvent.setup();
    const { state, root, container } = renderEditor(findings(), {
      selected: "b_3",
    });
    await drawn();
    const handle = container.querySelector(
      ".rb-canvas-boundary--column",
    ) as HTMLElement;
    const x = 40 + 6 * track + 5 * 28 + 14;
    const firstColumn = () =>
      root().querySelector<HTMLElement>(".row > .column")?.style.gridColumn;
    fireEvent.pointerDown(handle, {
      button: 0,
      pointerId: 1,
      clientX: x,
      clientY: 200,
    });
    fireEvent.pointerMove(handle, {
      pointerId: 1,
      clientX: x - (track + 28),
      clientY: 200,
    });
    expect(firstColumn()).toBe("1 / span 5");
    const outside = vi.fn();
    document.addEventListener("keydown", outside);
    await user.keyboard("{Escape}");
    document.removeEventListener("keydown", outside);
    expect(outside).not.toHaveBeenCalled();
    expect(firstColumn()).toBe("1 / span 6");
    fireEvent.pointerUp(handle, {
      pointerId: 1,
      clientX: x - (track + 28),
      clientY: 200,
    });
    expect(state.changes).toBe(0);
    expect(state.selections).toEqual([]);

    const button = select("b_1");
    fireEvent.pointerDown(button, {
      button: 0,
      pointerId: 2,
      clientX: 200,
      clientY: 120,
    });
    fireEvent.pointerMove(button, { pointerId: 2, clientX: 900, clientY: 300 });
    await user.keyboard("{Escape}");
    expect(container.querySelector(".rb-canvas-drop")).toBeNull();
    fireEvent.pointerUp(button, { pointerId: 2, clientX: 900, clientY: 300 });
    fireEvent.click(button, { detail: 1 });
    expect(state.changes).toBe(0);
    expect(state.selections).toEqual([]);
  });

  it("adds text and diagram blocks after the selected block and asks for an image's place", async () => {
    const user = userEvent.setup();
    const { slide, state } = renderEditor(findings(), { selected: "b_3" });
    await drawn();
    // Every command of the ribbon draws its icon before its label.
    expect(ribbonIcons()).toEqual({
      Text: "text",
      Diagram: "diagram",
      Image: "image",
      Block: "slide_block",
      Column: "slide_column",
      Row: "slide_row",
      "Edit block": "edit_block",
      "Edit drawing": "edit_drawing",
      Step: "step",
      Dim: "dim",
    });
    await user.click(
      screen.getByTestId(reportBuilderTestId("block-add-diagram")),
    );
    const added = slide().rows[0]?.columns[1]?.blocks[1];
    expect(added).toMatchObject({
      kind: "diagram",
      diagram: { mermaid: newDiagramText },
    });
    expect(state.selections.at(-1)).toBe(added?.block_id);
    await user.click(screen.getByTestId(reportBuilderTestId("block-add-text")));
    const typed = slide().rows[0]?.columns[1]?.blocks[2];
    expect(typed).toMatchObject({ kind: "text", text: { content: [] } });
    expect(state.selections.at(-1)).toBe(typed?.block_id);
    const editor = await textEditor();
    expect(inText(editor)).toBe(true);
    putText(editor, "New");
    expect(slide().rows[0]?.columns[1]?.blocks[2]).toMatchObject({
      text: {
        content: [
          { kind: "paragraph", lines: [[{ kind: "plain", text: "New" }]] },
        ],
      },
    });
    fireEvent.keyDown(editor, { key: "Escape" });
    await user.click(
      screen.getByTestId(reportBuilderTestId("block-add-image")),
    );
    expect(state.images).toEqual([{ row: 0, column: 1, index: 3 }]);
  });

  it("adds into the first empty column when nothing is selected", async () => {
    const user = userEvent.setup();
    const slide: Slide = {
      ...findings(),
      rows: [
        {
          height: 1,
          columns: [
            { width: 6, blocks: [diagram("b_3")] },
            { width: 6, blocks: [] },
          ],
        },
      ],
    };
    const { state } = renderEditor(slide);
    await drawn();
    await user.click(
      screen.getByTestId(reportBuilderTestId("block-add-image")),
    );
    expect(state.images).toEqual([{ row: 0, column: 1, index: 0 }]);
  });

  it("steps through reveal steps and still reaches blocks hidden at the step shown", async () => {
    const user = userEvent.setup();
    const slide: Slide = {
      ...findings(),
      rows: [
        {
          height: null,
          columns: [
            {
              width: 12,
              blocks: [text("b_1", "Now"), text("b_2", "Later", 2)],
            },
          ],
        },
      ],
    };
    const { state, root } = renderEditor(slide);
    await drawn();
    expect(
      screen.getByTestId(reportBuilderTestId("step-status")).textContent,
    ).toBe("Start");
    expect(ribbonIcons()).toMatchObject({
      "Previous step": "step_previous",
      "Next step": "step_next",
    });
    expect(
      screen
        .getByTestId(reportBuilderTestId("step-previous"))
        .getAttribute("aria-disabled"),
    ).toBe("true");
    const later = () => root().querySelectorAll(".block")[1];
    expect(later()?.classList.contains("hidden")).toBe(true);
    await user.click(select("b_2"));
    expect(state.selections).toEqual(["b_2"]);
    const editor = await textEditor();
    expect(editor.textContent).toBe("Later");
    fireEvent.keyDown(editor, { key: "Escape" });
    await user.click(screen.getByTestId(reportBuilderTestId("step-next")));
    await user.click(screen.getByTestId(reportBuilderTestId("step-next")));
    expect(state.steps).toEqual([2, 3]);
    expect(
      screen.getByTestId(reportBuilderTestId("step-status")).textContent,
    ).toBe("Step 2 of 2");
    expect(later()?.classList.contains("hidden")).toBe(false);
    expect(
      screen
        .getByTestId(reportBuilderTestId("step-next"))
        .getAttribute("aria-disabled"),
    ).toBe("true");
    await user.click(screen.getByTestId(reportBuilderTestId("step-previous")));
    expect(state.steps).toEqual([2, 3, 2]);
  });

  it("shows no step controls for a slide without reveal steps", async () => {
    renderEditor(findings());
    await drawn();
    expect(screen.queryByTestId(reportBuilderTestId("step-status"))).toBeNull();
  });

  it("leaves the slide as it was on a refused edit and shows the refusal's message", async () => {
    const user = userEvent.setup();
    const full: Slide = {
      ...findings(),
      rows: [
        { height: null, columns: [{ width: 12, blocks: [text("b_1", "a")] }] },
        { height: null, columns: [{ width: 12, blocks: [] }] },
        { height: null, columns: [{ width: 12, blocks: [] }] },
      ],
    };
    const { slide, state } = renderEditor(full);
    await drawn();
    const before = slide();
    await fromMenu(user, "row-menu", reportBuilderRowTestId("s_1", 2, "add"));
    expect(state.changes).toBe(1);
    expect(slide()).toBe(before);
    expect(status().textContent).toContain("A slide holds at most 3 rows.");
    await fromMenu(
      user,
      "row-menu",
      reportBuilderRowTestId("s_1", 2, "delete"),
    );
    expect(slide().rows).toHaveLength(2);
    expect(status().textContent).toBe("");
  });

  it("shows crop handles on a writer's selected image once it is drawn and its grid is known", async () => {
    const previews = previewClient({ width: 800, height: 400 });
    vi.mocked(previews.issue).mockResolvedValueOnce({ kind: "temporary" });
    const mounted = renderEditor(imageSlide(), { selected: "b_5", previews });
    const retry = await screen.findByRole("button", {
      name: /Retry crop controls/,
    });
    expect(
      screen.queryByTestId(reportBuilderBlockTestId("b_5", "crop")),
    ).toBeNull();
    fireEvent.click(retry);
    const image = imageOf(mounted.slide());
    if (!image) throw new Error("missing image");
    const record = image.evidence_record_id;
    const key = reportBuilderBlockTestId("b_5", "crop");
    await screen.findByTestId(key);
    vi.mocked(previews.issue).mockImplementationOnce(
      previewClient({ width: 500, height: 400 }, "b".repeat(64)).issue,
    );
    await act(async () => {
      await mounted.images.currentFile(record);
    });
    expect(screen.queryByTestId(key)).toBeNull();
    await act(async () => {
      await mounted.images.currentFile(record);
    });
    const crop = await screen.findByTestId(
      reportBuilderBlockTestId("b_5", "crop"),
    );
    expect(crop.getAttribute("aria-hidden")).toBe("true");
    // On the picture, which the kit drew at the block's top left.
    expect([
      crop.style.left,
      crop.style.top,
      crop.style.width,
      crop.style.height,
    ]).toEqual(["40px", "78px", "200px", "100px"]);
    expect(
      [...crop.querySelectorAll("[data-crop-handle]")].map((handle) =>
        handle.getAttribute("data-crop-handle"),
      ),
    ).toEqual([
      "top-left",
      "top",
      "top-right",
      "right",
      "bottom-right",
      "bottom",
      "bottom-left",
      "left",
    ]);
    expect(crop.hasAttribute("data-active")).toBe(false);
  });

  it("shows no crop handles to viewers, on an image not selected, or on a withheld image", async () => {
    const previews = previewClient({ width: 800, height: 400 });
    const cropOverlay = () =>
      screen.queryByTestId(reportBuilderBlockTestId("b_5", "crop"));
    const viewer = renderEditor(imageSlide(), {
      writable: false,
      selected: "b_5",
      previews,
    });
    await waitFor(() =>
      expect(viewer.root().querySelector(".frame > img")).not.toBeNull(),
    );
    expect(cropOverlay()).toBeNull();
    // A viewer's canvas does not read the image's grid.
    expect(previews.issue).not.toHaveBeenCalled();
    cleanup();

    const unselected = renderEditor(imageSlide(), { previews });
    await waitFor(() =>
      expect(unselected.root().querySelector(".frame > img")).not.toBeNull(),
    );
    expect(cropOverlay()).toBeNull();
    cleanup();

    slideImages.load.mockResolvedValue({
      kind: "withheld",
      reason: "evidence_quarantined",
    });
    const withheld = renderEditor(imageSlide(), {
      selected: "b_5",
      previews,
    });
    await waitFor(() =>
      expect(withheld.root().querySelector(".withheld")).not.toBeNull(),
    );
    await waitFor(() => expect(previews.read).toHaveBeenCalled());
    await drawn();
    expect(cropOverlay()).toBeNull();
    // The ribbon still lists the image's tools, unavailable: choosing one
    // does nothing (Design §13.2).
    for (const name of [
      "image-highlight",
      "image-arrow",
      "image-label",
      "image-cover",
    ] as const) {
      const each = screen.getByTestId(reportBuilderTestId(name));
      expect(each.getAttribute("aria-disabled")).toBe("true");
      fireEvent.click(each);
      fireEvent.click(each, { detail: 0 });
      expect(each.getAttribute("aria-pressed")).toBe("false");
    }
    expect(withheld.state.changes).toBe(0);
  });

  it("marks a block whose copied text changed at its corner and offers its records' Update and Keep mine there and, while it is selected, in the ribbon, to writers only", async () => {
    const user = userEvent.setup();
    const host = "60000000-0000-4000-8000-0000000000f1";
    const event = "60000000-0000-4000-8000-0000000000f2";
    const note = "60000000-0000-4000-8000-0000000000f3";
    const changes = new Map<string, readonly RecordChange[]>([
      [
        "b_1",
        [
          {
            recordId: host,
            kind: "host",
            name: "WS-115",
            updates: [{ place: "text", now: "WS-107", next: "WS-115" }],
          },
          // Its new text has no place in the block: Keep mine alone.
          {
            recordId: event,
            kind: "event",
            name: "Login from 10.0.0.9",
            updates: [],
          },
          { recordId: note, kind: "note", name: null, updates: [] },
        ],
      ],
    ]);
    const onRecordChoice = vi.fn();
    const editor = renderEditor(findings(), { changes, onRecordChoice });
    await drawn();
    const marker = screen.getByTestId(
      reportBuilderBlockTestId("b_1", "changed"),
    );
    expect(marker.getAttribute("aria-label")).toBe("Changed in the incident");
    expect(marker.textContent).toBe("!");
    expect(
      screen.queryByTestId(reportBuilderBlockTestId("b_2", "changed")),
    ).toBeNull();
    const ribbonMenu = () =>
      screen.queryByTestId(reportBuilderTestId("changed-menu"));
    expect(ribbonMenu()).toBeNull();

    await user.click(marker);
    const items = screen.getAllByRole("menuitem");
    // A record offers Update, so Compare is first, where the menu opens,
    // and says where it leads (Design §12.6).
    expect(items.map((item) => item.textContent)).toEqual([
      "Compare",
      "Update to “WS-115”",
      "Keep mine, not “WS-115”",
      "Keep mine, not “Login from 10.0.0.9”",
      "Keep mine; the note is no longer in the incident",
    ]);
    const compare = items[0] as HTMLElement;
    expect(compare.getAttribute("data-testid")).toBe(
      reportBuilderTestId("changed-compare"),
    );
    expect(
      document.getElementById(compare.getAttribute("aria-describedby") ?? "")
        ?.textContent,
    ).toBe("Opens this block's controls in the drawer");
    expect(items[1]?.getAttribute("aria-describedby")).toBeNull();
    expect(items[1]?.getAttribute("data-testid")).toBe(
      reportBuilderRecordTestId(host, "update"),
    );
    await user.click(items[1] as HTMLElement);
    expect(onRecordChoice).toHaveBeenLastCalledWith("b_1", host, "update");
    // Compare at the marker selects the block and opens its controls, and
    // chooses nothing.
    expect(editor.state.edits).toBe(0);
    await user.click(marker);
    await user.click(
      screen.getByTestId(reportBuilderTestId("changed-compare")),
    );
    expect(editor.state.selections.at(-1)).toBe("b_1");
    expect(editor.state.edits).toBe(1);
    expect(onRecordChoice).toHaveBeenCalledTimes(1);

    await user.click(select("b_1"));
    const button = ribbonMenu() as HTMLElement;
    expect(button.textContent).toBe("Changed in the incident");
    expect(ribbonIcons()).toMatchObject({
      "Changed in the incident": "changed_source",
    });
    button.focus();
    await user.keyboard("{Enter}");
    await user.click(
      screen.getByTestId(reportBuilderRecordTestId(note, "keep")),
    );
    expect(onRecordChoice).toHaveBeenLastCalledWith("b_1", note, "keep");
    // In the ribbon the menu opens on Compare, which opens the controls.
    button.focus();
    await user.keyboard("{Enter}");
    expect(document.activeElement?.textContent).toBe("Compare");
    await user.keyboard("{Enter}");
    expect(editor.state.edits).toBe(2);
    expect(onRecordChoice).toHaveBeenCalledTimes(2);
    await user.click(select("b_2"));
    expect(ribbonMenu()).toBeNull();
    cleanup();

    // No record offers Update: there is nothing to compare.
    renderEditor(findings(), {
      changes: new Map([
        ["b_1", [{ recordId: note, kind: "note", name: null, updates: [] }]],
      ]),
      onRecordChoice,
    });
    await drawn();
    await user.click(
      screen.getByTestId(reportBuilderBlockTestId("b_1", "changed")),
    );
    expect(
      screen.getAllByRole("menuitem").map((item) => item.textContent),
    ).toEqual(["Keep mine; the note is no longer in the incident"]);
    cleanup();

    renderEditor(findings(), {
      writable: false,
      selected: "b_1",
      changes,
      onRecordChoice,
    });
    await drawn();
    expect(
      screen.queryByTestId(reportBuilderBlockTestId("b_1", "changed")),
    ).toBeNull();
    expect(ribbonMenu()).toBeNull();
  });

  it("offers Use the new file on an image withheld because its file was replaced, which keeps the crop and covers and names the new file", async () => {
    const replaced = "b".repeat(64);
    slideImages.load.mockResolvedValue({
      kind: "withheld",
      reason: "file_changed",
      fileSha256: replaced,
    });
    const crop = { x: 10, y: 20, w: 100, h: 50 };
    const client = previewClient({ width: 500, height: 400 }, replaced);
    const editor = renderEditor(imageSlide(crop), { previews: client });
    const take = await screen.findByTestId(
      reportBuilderBlockTestId("b_5", "use-new-file"),
    );
    expect(take.textContent).toBe("Use the new file");
    const before = imageOf(editor.slide());
    vi.mocked(client.issue).mockResolvedValueOnce({
      kind: "refused",
      reason: "evidence_quarantined",
    });
    await act(async () => {
      fireEvent.click(take);
    });
    expect(imageOf(editor.slide())).toEqual(before);
    expect(
      screen.queryByTestId(reportBuilderBlockTestId("b_5", "use-new-file")),
    ).toBeNull();
    cleanup();
    const pending = renderEditor(imageSlide(crop), { previews: client });
    const adopt = await screen.findByTestId(
      reportBuilderBlockTestId("b_5", "use-new-file"),
    );
    let finish!: () => void;
    if (!before) throw new Error("missing image");
    const decision = await client.issue(
      before.evidence_record_id,
      new AbortController().signal,
    );
    vi.mocked(client.issue).mockImplementationOnce(
      () =>
        new Promise((resolve) => {
          finish = () => resolve(decision);
        }),
    );
    await act(async () => {
      fireEvent.click(adopt);
      pending.images.withhold(
        before.evidence_record_id,
        "evidence_quarantined",
      );
      finish();
    });
    expect(imageOf(pending.slide())).toEqual(before);
    cleanup();
    const confirmed = renderEditor(imageSlide(crop), { previews: client });
    const retry = await screen.findByTestId(
      reportBuilderBlockTestId("b_5", "use-new-file"),
    );
    await act(async () => {
      fireEvent.click(retry);
    });
    expect(imageOf(confirmed.slide())).toEqual({
      ...before,
      file_sha256: replaced,
      crop,
    });
    expect(confirmed.announce).toHaveBeenCalledWith(
      "Showing the new file under the same crop and covers",
      "polite",
    );
    cleanup();

    const viewer = renderEditor(imageSlide(crop), { writable: false });
    await waitFor(() =>
      expect(viewer.root().querySelector(".withheld")).not.toBeNull(),
    );
    await drawn();
    expect(
      screen.queryByTestId(reportBuilderBlockTestId("b_5", "use-new-file")),
    ).toBeNull();
  });

  it("drags a crop handle through both scales, outlines the new crop and applies it in one change on release", async () => {
    // The canvas draws the slide at half size.
    region.width = 640;
    region.height = 360;
    const previews = previewClient({ width: 800, height: 400 });
    const { slide, state } = renderEditor(imageSlide(), {
      selected: "b_5",
      previews,
    });
    const cropId = reportBuilderBlockTestId("b_5", "crop");
    const crop = await screen.findByTestId(cropId);
    expect(crop.style.width).toBe("100px");
    // The 800 px image is drawn 200 slide pixels wide, 100 on the screen:
    // 25 screen pixels left are 200 pixels of the image.
    const right = handleOf(crop, "right");
    fireEvent.pointerDown(right, {
      button: 0,
      pointerId: 1,
      clientX: 120,
      clientY: 64,
    });
    fireEvent.pointerMove(right, { pointerId: 1, clientX: 95, clientY: 70 });
    expect(crop.hasAttribute("data-active")).toBe(true);
    expect([crop.style.left, crop.style.width, crop.style.height]).toEqual([
      "20px",
      "75px",
      "50px",
    ]);
    expect(state.changes).toBe(0);
    fireEvent.pointerUp(right, { pointerId: 1, clientX: 95, clientY: 70 });
    expect(state.changes).toBe(1);
    expect(imageOf(slide())?.crop).toEqual({ x: 0, y: 0, w: 600, h: 400 });

    // The layout draws the new crop at the same size. Outward past the
    // image's edges the crop keeps the whole image, which is no crop.
    const again = await screen.findByTestId(cropId);
    await waitFor(() => expect(again.hasAttribute("data-active")).toBe(false));
    const corner = handleOf(again, "bottom-right");
    fireEvent.pointerDown(corner, {
      button: 0,
      pointerId: 2,
      clientX: 120,
      clientY: 89,
    });
    fireEvent.pointerMove(corner, { pointerId: 2, clientX: 220, clientY: 189 });
    // Beyond the picture drawn now: the whole image at the picture's scale.
    expect(Number.parseFloat(again.style.width)).toBeCloseTo(400 / 3);
    expect(again.style.height).toBe("50px");
    fireEvent.pointerUp(corner, { pointerId: 2, clientX: 220, clientY: 189 });
    expect(state.changes).toBe(2);
    expect(imageOf(slide())?.crop).toBeNull();
  });

  it("cancels only a crop drag in progress on Escape and applies nothing", async () => {
    const user = userEvent.setup();
    const previews = previewClient({ width: 800, height: 400 });
    const crop: Area = { x: 100, y: 40, w: 400, h: 200 };
    const { slide, state } = renderEditor(imageSlide(crop), {
      selected: "b_5",
      previews,
    });
    const overlay = await screen.findByTestId(
      reportBuilderBlockTestId("b_5", "crop"),
    );
    const top = handleOf(overlay, "top");
    fireEvent.pointerDown(top, {
      button: 0,
      pointerId: 1,
      clientX: 140,
      clientY: 78,
    });
    fireEvent.pointerMove(top, { pointerId: 1, clientX: 140, clientY: 98 });
    expect(overlay.hasAttribute("data-active")).toBe(true);
    expect(overlay.style.top).toBe("98px");
    const outside = vi.fn();
    document.addEventListener("keydown", outside);
    await user.keyboard("{Escape}");
    document.removeEventListener("keydown", outside);
    expect(outside).not.toHaveBeenCalled();
    expect(overlay.hasAttribute("data-active")).toBe(false);
    expect(overlay.style.top).toBe("78px");
    fireEvent.pointerUp(top, { pointerId: 1, clientX: 140, clientY: 98 });
    expect(state.changes).toBe(0);
    expect(imageOf(slide())?.crop).toEqual(crop);
    expect(state.selections).toEqual([]);
  });
});

// b_3's flowchart drawn in a 200 by 50 view box. b_3 is 586 by 100 on the
// slide at 654, 78: the drawing fits at scale 2, 400 wide, centred at 747.
const flowchartPlaces = (): FlowchartPlaces => ({
  view: { x: 0, y: 0, width: 200, height: 50 },
  boxes: [
    { id: "a", rect: { x: 10, y: 10, width: 40, height: 20 } },
    { id: "b", rect: { x: 150, y: 10, width: 40, height: 20 } },
  ],
  groups: [],
  arrows: [
    {
      index: 0,
      id: null,
      from: "a",
      to: "b",
      start: { x: 50, y: 20 },
      middle: { x: 100, y: 20 },
      end: { x: 150, y: 20 },
    },
  ],
});
const flowchartDrawing =
  (places: FlowchartPlaces | null, misreadLine: number | null = null) =>
  (_body?: DiagramBody): DiagramResult => ({
    ok: true,
    type: places === null ? "sequence" : "flowchart",
    svgs: [
      '<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 200 50"></svg>',
    ],
    revealSteps: [],
    places,
    misreadLine: places === null ? null : misreadLine,
  });
const part = (kind: "box" | "group" | "arrow", name: string) =>
  screen.getByTestId(reportBuilderDrawingPartTestId("b_3", kind, name));
const positionsOf = (slide: Slide) =>
  slide.rows[0]?.columns[1]?.blocks[0]?.diagram?.positions;

describe("slide canvas drawing editing", () => {
  it("starts on a selected flowchart chosen again, moves boxes by arrow key and drag as one placement each, arranges automatically and leaves on Escape", async () => {
    const user = userEvent.setup();
    const { slide, state, announce } = renderEditor(findings(), {
      selected: "b_3",
      drawing: flowchartDrawing(flowchartPlaces()),
    });
    await drawn();
    const edit = screen.getByTestId(reportBuilderTestId("drawing-edit"));
    await waitFor(() => expect(edit.hasAttribute("aria-disabled")).toBe(false));
    await user.click(select("b_3"));
    expect(state.edits).toBe(0);
    const box = part("box", "a");
    expect(document.activeElement).toBe(box);
    expect(box.getAttribute("aria-label")).toBe("Box a");
    expect([box.style.left, box.style.top, box.style.width]).toEqual([
      "767px",
      "98px",
      "80px",
    ]);
    expect(part("arrow", "0").getAttribute("aria-label")).toBe(
      "Arrow from a to b",
    );
    // The ribbon shows the drawing tools in place of the canvas tools.
    expect(screen.queryByTestId(reportBuilderTestId("block-menu"))).toBeNull();

    // One step right from the centre at 30, 20; a second step adds up before
    // the drawing comes back.
    await user.keyboard("{ArrowRight}");
    await user.keyboard("{Shift>}{ArrowDown}{/Shift}");
    expect(positionsOf(slide())).toEqual([{ box: "a", x: 40, y: 70 }]);
    expect(announce).toHaveBeenCalledWith("Box moved", "polite");

    // 30 screen pixels at scale 1 are 15 drawing units; the outline follows.
    const other = part("box", "b");
    fireEvent.pointerDown(other, {
      button: 0,
      pointerId: 1,
      clientX: 900,
      clientY: 110,
    });
    fireEvent.pointerMove(other, { pointerId: 1, clientX: 930, clientY: 110 });
    const outline = screen.getByTestId(reportBuilderTestId("drawing-outline"));
    expect([outline.style.left, outline.style.top]).toEqual(["1077px", "98px"]);
    const changes = state.changes;
    fireEvent.pointerUp(other, { pointerId: 1, clientX: 930, clientY: 110 });
    expect(state.changes).toBe(changes + 1);
    expect(positionsOf(slide())).toEqual([
      { box: "a", x: 40, y: 70 },
      { box: "b", x: 185, y: 20 },
    ]);

    await user.click(
      screen.getByTestId(reportBuilderTestId("drawing-arrange")),
    );
    expect(positionsOf(slide())).toEqual([]);
    expect(announce).toHaveBeenCalledWith(
      "Boxes arranged automatically",
      "polite",
    );

    part("box", "a").focus();
    await user.keyboard("{Escape}");
    expect(screen.queryByTestId(reportBuilderTestId("drawing"))).toBeNull();
    expect(document.activeElement).toBe(select("b_3"));
    expect(state.selections).toEqual(["b_3"]);
  });

  it("cancels only a box drag in progress on Escape, and Edit drawing starts drawing editing too", async () => {
    const user = userEvent.setup();
    const { slide, state } = renderEditor(findings(), {
      selected: "b_3",
      drawing: flowchartDrawing(flowchartPlaces()),
    });
    await drawn();
    const edit = screen.getByTestId(reportBuilderTestId("drawing-edit"));
    await waitFor(() => expect(edit.hasAttribute("aria-disabled")).toBe(false));
    await user.click(edit);
    const box = part("box", "a");
    expect(document.activeElement).toBe(box);
    fireEvent.pointerDown(box, {
      button: 0,
      pointerId: 1,
      clientX: 800,
      clientY: 110,
    });
    fireEvent.pointerMove(box, { pointerId: 1, clientX: 840, clientY: 130 });
    expect(
      screen.getByTestId(reportBuilderTestId("drawing-outline")),
    ).toBeTruthy();
    await user.keyboard("{Escape}");
    expect(
      screen.queryByTestId(reportBuilderTestId("drawing-outline")),
    ).toBeNull();
    expect(screen.getByTestId(reportBuilderTestId("drawing"))).toBeTruthy();
    fireEvent.pointerUp(box, { pointerId: 1, clientX: 840, clientY: 130 });
    expect(state.changes).toBe(0);
    expect(positionsOf(slide())).toEqual([]);
    await user.click(screen.getByTestId(reportBuilderTestId("drawing-done")));
    expect(screen.queryByTestId(reportBuilderTestId("drawing"))).toBeNull();
    expect(document.activeElement).toBe(select("b_3"));
  });

  it("leaves drawing editing when the current layout fails", async () => {
    const user = userEvent.setup();
    const { state } = renderEditor(findings(), {
      selected: "b_3",
      drawing: (body) =>
        body.positions.length === 0
          ? flowchartDrawing(flowchartPlaces())()
          : {
              ok: false,
              fault: { reason: "diagram_layout_failed", construct: null },
            },
    });
    await drawn();
    await user.click(select("b_3"));
    expect(part("box", "a")).toBe(document.activeElement);
    await user.keyboard("{ArrowRight}");
    await waitFor(() =>
      expect(state.reports.at(-1)?.diagrams.get("b_3")?.fault?.reason).toBe(
        "diagram_layout_failed",
      ),
    );
    await waitFor(() =>
      expect(screen.queryByTestId(reportBuilderTestId("drawing"))).toBeNull(),
    );
    expect(
      screen
        .getByTestId(reportBuilderTestId("drawing-edit"))
        .getAttribute("aria-disabled"),
    ).toBe("true");
  });

  it("offers no drawing editing for a flowchart Mermaid drew otherwise than the editor reads it: chosen again it opens the block controls", async () => {
    const user = userEvent.setup();
    const { state } = renderEditor(findings(), {
      selected: "b_3",
      // The frame found Mermaid read line 2 otherwise than the editor.
      drawing: flowchartDrawing(flowchartPlaces(), 2),
    });
    await drawn();
    await waitFor(() =>
      expect(state.reports.at(-1)?.diagrams.get("b_3")?.places).toBeTruthy(),
    );
    const edit = screen.getByTestId(reportBuilderTestId("drawing-edit"));
    expect(edit.getAttribute("aria-disabled")).toBe("true");
    await user.click(edit);
    await user.click(select("b_3"));
    expect(state.edits).toBe(1);
    expect(screen.queryByTestId(reportBuilderTestId("drawing"))).toBeNull();
  });

  it("keeps a diagram without drawn places to the drawer: chosen again it opens the block controls, and Edit drawing is unavailable", async () => {
    const user = userEvent.setup();
    const { state } = renderEditor(findings(), {
      selected: "b_3",
      drawing: flowchartDrawing(null),
    });
    await drawn();
    const edit = screen.getByTestId(reportBuilderTestId("drawing-edit"));
    expect(edit.getAttribute("aria-disabled")).toBe("true");
    await user.click(edit);
    await user.click(select("b_3"));
    expect(state.edits).toBe(1);
    expect(screen.queryByTestId(reportBuilderTestId("drawing"))).toBeNull();
  });
});

// One image block filling a row of its own, under the title.
function imageSlide(crop: Area | null = null): Slide {
  return {
    ...findings(),
    rows: [
      {
        height: null,
        columns: [{ width: 12, blocks: [imageBlock("b_5", { crop })] }],
      },
    ],
  };
}

const imageOf = (slide: Slide): ImageBody | null =>
  slide.rows[0]?.columns[0]?.blocks[0]?.image ?? null;

const handleOf = (overlay: HTMLElement, handle: string) =>
  overlay.querySelector(`[data-crop-handle="${handle}"]`) as HTMLElement;

// Every box of the text in one row of 40 by 20 boxes, 60 apart, in a view box
// 200 by 50 as b_3's: box i is drawn at 767 + 120i, 98 on the screen.
const rowDrawing = (body: DiagramBody): DiagramResult => {
  const chart = readableFlowchart(body.mermaid);
  const ids = chart?.boxes.map((box) => box.id) ?? [];
  const centre = (id: string) => 30 + 60 * ids.indexOf(id);
  return flowchartDrawing({
    view: { x: 0, y: 0, width: 200, height: 50 },
    boxes: ids.map((id, index) => ({
      id,
      rect: { x: 10 + 60 * index, y: 10, width: 40, height: 20 },
    })),
    groups: [],
    arrows: (chart?.arrows ?? []).map((arrow) => ({
      index: arrow.index,
      id: arrow.id,
      from: arrow.from,
      to: arrow.to,
      start: { x: centre(arrow.from), y: 20 },
      middle: { x: (centre(arrow.from) + centre(arrow.to)) / 2, y: 20 },
      end: { x: centre(arrow.to), y: 20 },
    })),
  })();
};
const mermaidOf = (slide: Slide) =>
  slide.rows[0]?.columns[1]?.blocks[0]?.diagram?.mermaid;
const chartNow = (slide: Slide) => {
  const chart = readableFlowchart(mermaidOf(slide) ?? "");
  if (chart === null) throw new Error("unreadable");
  return chart;
};
const tool = (name: Parameters<typeof reportBuilderTestId>[0]) =>
  screen.getByTestId(reportBuilderTestId(name));
async function startDrawingOn(user: User) {
  await drawn();
  const edit = tool("drawing-edit");
  await waitFor(() => expect(edit.hasAttribute("aria-disabled")).toBe(false));
  await user.click(edit);
}

describe("slide canvas drawing tools", () => {
  it("connects two boxes by a drag from a connector or from Connect, one change each, and focuses the new arrow", async () => {
    const user = userEvent.setup();
    const { slide, state, announce } = renderEditor(findings(), {
      selected: "b_3",
      drawing: rowDrawing,
    });
    await startDrawingOn(user);
    const connector = (index: number) =>
      screen
        .getByTestId(reportBuilderTestId("drawing"))
        .querySelectorAll<HTMLElement>(".rb-drawing-connector")[
        index
      ] as HTMLElement;
    // From a's connector at its right edge to b, 120 px along.
    fireEvent.pointerDown(connector(0), {
      button: 0,
      pointerId: 1,
      clientX: 847,
      clientY: 118,
    });
    fireEvent.pointerMove(connector(0), {
      pointerId: 1,
      clientX: 900,
      clientY: 118,
    });
    expect(
      screen
        .getByTestId(reportBuilderTestId("drawing"))
        .querySelector(".rb-drawing-link"),
    ).not.toBeNull();
    const changes = state.changes;
    fireEvent.pointerUp(connector(0), {
      pointerId: 1,
      clientX: 907,
      clientY: 118,
    });
    expect(state.changes).toBe(changes + 1);
    expect(
      chartNow(slide()).arrows.map((arrow) => [arrow.from, arrow.to]),
    ).toEqual([
      ["a", "b"],
      ["a", "b"],
    ]);
    expect(announce).toHaveBeenCalledWith("Arrow added", "polite");
    await drawn();
    await waitFor(() =>
      expect(document.activeElement).toBe(part("arrow", "1")),
    );

    // A drop on no other box adds nothing.
    fireEvent.pointerDown(connector(1), {
      button: 0,
      pointerId: 2,
      clientX: 967,
      clientY: 118,
    });
    fireEvent.pointerUp(connector(1), {
      pointerId: 2,
      clientX: 600,
      clientY: 300,
    });
    expect(state.changes).toBe(changes + 1);

    // From the keyboard: Connect lists the other boxes of the focused one.
    part("box", "b").focus();
    await user.click(tool("drawing-connect"));
    const menu = screen.getByRole("menu", { name: "Connect b" });
    const items = within(menu).getAllByRole("menuitem");
    expect(items.map((item) => item.textContent)).toEqual(["To a"]);
    await user.click(items[0] as HTMLElement);
    expect(
      chartNow(slide()).arrows.map((arrow) => [arrow.from, arrow.to]),
    ).toEqual([
      ["a", "b"],
      ["a", "b"],
      ["b", "a"],
    ]);
    expect(state.changes).toBe(changes + 2);
  });

  it("edits the focused part's label in place on Enter, F2 or a double-click, keeping the text typed on Enter, Escape or leaving the field", async () => {
    const user = userEvent.setup();
    const { slide, state, announce } = renderEditor(findings(), {
      selected: "b_3",
      drawing: rowDrawing,
    });
    await startDrawingOn(user);
    const labelField = () => tool("drawing-label-input") as HTMLInputElement;
    await user.keyboard("{Enter}");
    expect(document.activeElement).toBe(labelField());
    expect(labelField().value).toBe("a");
    expect(labelField().getAttribute("aria-label")).toBe("Label of Box a");
    await user.clear(labelField());
    await user.type(labelField(), "Mailbox  server{Enter}");
    expect(chartNow(slide()).boxes[0]?.label).toBe("Mailbox server");
    expect(announce).toHaveBeenCalledWith("Label changed", "polite");
    expect(
      screen.queryByTestId(reportBuilderTestId("drawing-label-input")),
    ).toBeNull();
    expect(document.activeElement).toBe(part("box", "a"));
    await drawn();
    expect(part("box", "a").getAttribute("aria-label")).toBe(
      "Box Mailbox server",
    );

    // F2 on an arrow; Escape keeps the text typed.
    part("arrow", "0").focus();
    await user.keyboard("{F2}");
    await user.type(labelField(), "1{Escape}");
    expect(chartNow(slide()).arrows[0]?.label).toBe("1");
    expect(screen.queryByTestId(reportBuilderTestId("drawing"))).not.toBeNull();

    // A double-click; leaving the field keeps the text, and the same text
    // changes nothing.
    const changes = state.changes;
    await user.dblClick(part("box", "b"));
    expect(labelField().value).toBe("b");
    fireEvent.blur(labelField());
    expect(state.changes).toBe(changes);
    await user.dblClick(part("box", "b"));
    await user.type(labelField(), "\u0007");
    fireEvent.blur(labelField());
    expect(chartNow(slide()).boxes[1]?.label).toBe("b");
    expect(announce).toHaveBeenCalledWith(
      "That label holds characters a drawing cannot show, so nothing changed.",
      "polite",
    );
  });

  it("adds a box that opens its label for typing, sets shape, color and line from the ribbon, and deletes a box with its placement, one change each", async () => {
    const user = userEvent.setup();
    const { slide, state, announce } = renderEditor(findings(), {
      selected: "b_3",
      drawing: rowDrawing,
    });
    await startDrawingOn(user);
    // The drawing tools draw their icons too, and Delete keeps its label.
    expect(ribbonIcons()).toEqual({
      "Add box": "add_box",
      "Add group": "add_group",
      Connect: "connect",
      Label: "label",
      Shape: "shape",
      Color: "color",
      Line: "line_style",
      Delete: "delete",
      Step: "step",
      Dim: "dim",
      "Arrange automatically": "arrange_automatically",
      Done: "done",
    });
    // Tools that need a part stay listed and say they are unavailable.
    expect(tool("drawing-shape").getAttribute("aria-disabled")).toBe(null);
    await user.click(tool("drawing-add-box"));
    const added = chartNow(slide()).boxes[2];
    expect(added?.label).toBe("New box");
    expect(announce).toHaveBeenCalledWith("Box added", "polite");
    await drawn();
    const field = await screen.findByTestId(
      reportBuilderTestId("drawing-label-input"),
    );
    expect(document.activeElement).toBe(field);
    await user.clear(field);
    await user.type(field, "Fileserver{Enter}");
    expect(chartNow(slide()).boxes[2]?.label).toBe("Fileserver");

    part("box", "a").focus();
    await user.click(tool("drawing-shape"));
    await user.click(screen.getByRole("menuitem", { name: "Cylinder" }));
    expect(chartNow(slide()).boxes[0]?.shape).toBe("cylinder");
    // Shape also lists each icon of the deck icon list by its glyph and its
    // name, after the shapes, and No icon last, which a box without an icon
    // cannot use.
    await user.click(tool("drawing-shape"));
    const shapeItems = screen.getAllByRole("menuitem");
    expect(shapeItems.map((item) => item.textContent)).toEqual([
      "Rounded rectangle",
      "Rectangle",
      "Pill",
      "Rectangle with side bars",
      "Cylinder",
      "Circle",
      "Double circle",
      "Diamond",
      "Hexagon",
      "Parallelogram",
      "Parallelogram leaning left",
      "Trapezoid",
      "Upside-down trapezoid",
      "Flag",
      ...deckIconNames.map((name) =>
        name === "usb"
          ? "USB icon"
          : name === "wifi"
            ? "Wi-Fi icon"
            : name === "vpn"
              ? "VPN icon"
              : name === "api"
                ? "API icon"
                : `${name.charAt(0).toUpperCase()}${name.slice(1).replaceAll("-", " ")} icon`,
      ),
      "No icon",
    ]);
    // Each icon's glyph is the slide kit's, drawn as decoration.
    expect(
      shapeItems.map((item) => {
        const glyph = item.querySelector("svg.rb-deck-icon");
        return glyph === null
          ? null
          : [
              glyph.getAttribute("aria-hidden"),
              glyph.getAttribute("viewBox"),
              glyph.getAttribute("stroke"),
              glyph.getAttribute("fill"),
              glyph.getAttribute("stroke-width"),
              glyph.children.length,
            ];
      }),
    ).toEqual([
      ...Array.from({ length: 14 }, () => null),
      ...deckIconNames.map((name) => [
        "true",
        "0 0 24 24",
        "currentColor",
        "none",
        "2",
        deckIconGlyphs[name].length,
      ]),
      null,
    ]);
    expect(
      screen.getByRole("menuitem", { name: "User icon" }).innerHTML,
    ).toContain('<circle cx="12" cy="7" r="4"></circle>');
    const noIcon = () =>
      screen.getByRole<HTMLButtonElement>("menuitem", { name: "No icon" });
    expect(noIcon().disabled).toBe(true);
    await user.click(screen.getByRole("menuitem", { name: "Server icon" }));
    // The box showed its ID, and shows it still under its icon.
    expect(chartNow(slide()).boxes[0]).toMatchObject({
      label: "a",
      icon: "server",
    });
    expect(announce).toHaveBeenLastCalledWith("Icon changed", "polite");
    await drawn();
    part("box", "a").focus();
    await user.click(tool("drawing-shape"));
    expect(noIcon().disabled).toBe(false);
    await user.click(noIcon());
    expect(chartNow(slide()).boxes[0]).toMatchObject({
      label: "a",
      shape: "cylinder",
      icon: null,
    });
    expect(announce).toHaveBeenLastCalledWith("Icon removed", "polite");
    await drawn();
    part("box", "a").focus();
    await user.click(tool("drawing-color"));
    await user.click(screen.getByRole("menuitem", { name: "Red" }));
    expect(chartNow(slide()).boxes[0]?.color).toBe("red");
    expect(tool("drawing-line").getAttribute("aria-disabled")).toBe("true");

    part("arrow", "0").focus();
    await user.click(tool("drawing-line"));
    await user.click(screen.getByRole("menuitem", { name: "Dotted line" }));
    expect(chartNow(slide()).arrows[0]?.line).toBe("dotted");
    // An arrowhead at the start turns the arrow around, keeping its line.
    const { from, to } = chartNow(slide()).arrows[0] ?? {};
    await user.click(tool("drawing-line"));
    await user.click(
      screen.getByRole("menuitem", { name: "Arrowhead at the start" }),
    );
    expect(chartNow(slide()).arrows[0]).toMatchObject({
      from: to,
      to: from,
      line: "dotted",
      head: "arrow",
      bothEnds: false,
    });
    expect(tool("drawing-shape").getAttribute("aria-disabled")).toBe("true");

    // A placed box goes with its placement.
    part("box", "b").focus();
    await user.keyboard("{ArrowDown}");
    expect(positionsOf(slide())).toEqual([{ box: "b", x: 90, y: 30 }]);
    const changes = state.changes;
    await user.click(tool("drawing-delete"));
    expect(state.changes).toBe(changes + 1);
    expect(chartNow(slide()).boxes.map((box) => box.id)).not.toContain("b");
    expect(positionsOf(slide())).toEqual([]);
    expect(announce).toHaveBeenCalledWith("Box deleted", "polite");
    await drawn();
    await waitFor(() => expect(document.activeElement).toBe(part("box", "a")));
  });

  it("selects boxes and arrows in the order chosen by a click, Shift-click or Space, an arrow with its two ends, reports the boxes left out, and offers the first two boxes with the drawing to insertions", async () => {
    const user = userEvent.setup();
    const drawings: (DrawingState | null)[] = [];
    const insertionRef: { current: CanvasInsertion | null } = { current: null };
    const drops: CanvasInsertion[] = [];
    const { container } = renderEditor(findings(), {
      selected: "b_3",
      drawing: rowDrawing,
      onDrawing: (drawing) => drawings.push(drawing),
      insertionRef,
      onDropRecord: (_at, place) => drops.push(place),
    });
    await startDrawingOn(user);
    expect(drawings.at(-1)).toEqual({
      blockId: "b_3",
      boxes: [],
      unselected: null,
      focusedBox: "a",
    });
    fireEvent.pointerDown(part("box", "b"), {
      button: 0,
      pointerId: 1,
      clientX: 907,
      clientY: 118,
    });
    fireEvent.pointerUp(part("box", "b"), {
      pointerId: 1,
      clientX: 907,
      clientY: 118,
    });
    expect(drawings.at(-1)).toEqual({
      blockId: "b_3",
      boxes: ["b"],
      unselected: ["a"],
      focusedBox: "a",
    });
    fireEvent.pointerDown(part("box", "a"), {
      button: 0,
      pointerId: 2,
      shiftKey: true,
      clientX: 787,
      clientY: 118,
    });
    expect(part("box", "b").getAttribute("aria-pressed")).toBe("true");
    expect(part("box", "a").getAttribute("aria-pressed")).toBe("true");
    expect(drawings.at(-1)).toEqual({
      blockId: "b_3",
      boxes: ["b", "a"],
      unselected: [],
      focusedBox: "a",
    });
    expect(insertionRef.current?.drawing?.boxes).toEqual(["b", "a"]);
    expect(insertionRef.current?.drawing?.at).toBeNull();

    // Space takes the focused part out, or adds it.
    part("box", "b").focus();
    await user.keyboard(" ");
    expect(drawings.at(-1)).toEqual({
      blockId: "b_3",
      boxes: ["a"],
      unselected: ["b"],
      focusedBox: "b",
    });
    await user.keyboard(" ");
    expect(drawings.at(-1)?.boxes).toEqual(["a", "b"]);

    // A click on an arrow selects it alone with its two ends; Connect then
    // offers an arrow from the first selected box to the second.
    await user.click(part("arrow", "0"));
    expect(part("arrow", "0").getAttribute("aria-pressed")).toBe("true");
    expect(drawings.at(-1)?.boxes).toEqual(["a", "b"]);
    await user.click(tool("drawing-connect"));
    expect(
      screen
        .getAllByRole("menuitem")
        .map((item) => [item.textContent, item.getAttribute("aria-disabled")]),
    ).toEqual([
      ["From a to b", null],
      ["To a", "true"],
      ["To b", "true"],
    ]);
    await user.keyboard("{Escape}");
    // A record dropped on a box names that box, for an arrow from it; one
    // dropped beside the boxes names none.
    const stage = container.querySelector(".rb-canvas-stage") as HTMLElement;
    const dropAt = (clientX: number) => {
      const event = createEvent.drop(stage, {
        dataTransfer: { types: [recordDragType], dropEffect: "none" },
      });
      // jsdom has no DragEvent to carry the point.
      Object.defineProperties(event, {
        clientX: { value: clientX },
        clientY: { value: 118 },
      });
      fireEvent(stage, event);
    };
    dropAt(907);
    expect(drops.at(-1)?.drawing?.dropBox).toBe("b");
    dropAt(867);
    expect(drops.at(-1)?.drawing?.dropBox).toBeNull();
    expect(drops.at(-1)?.drawing?.at).not.toBeNull();
    // Space on the arrow takes it out and keeps its ends.
    part("arrow", "0").focus();
    await user.keyboard(" ");
    expect(part("arrow", "0").getAttribute("aria-pressed")).toBe("false");
    expect(drawings.at(-1)?.boxes).toEqual(["a", "b"]);

    await user.click(tool("drawing-done"));
    expect(drawings.at(-1)).toBeNull();
    expect(insertionRef.current?.drawing).toBeNull();
  });

  it("sets the selected block's step and dimming from the ribbon and, in drawing editing, the step of the selected boxes and arrows, naming an arrow without an ID, with a step number beside each while editing", async () => {
    const user = userEvent.setup();
    const { slide, state, announce } = renderEditor(findings(), {
      selected: "b_1",
      drawing: rowDrawing,
    });
    await drawn();
    const choices = () =>
      screen
        .getAllByRole("menuitemradio")
        .map((item) => [item.textContent, item.getAttribute("aria-checked")]);
    await user.click(tool("step-menu"));
    expect(choices()).toEqual([
      ["Always shown", "true"],
      ["Step 1", "false"],
    ]);
    await user.click(screen.getByRole("menuitemradio", { name: "Step 1" }));
    const first = () => slide().rows[0]?.columns[0]?.blocks[0];
    expect(first()?.step).toBe(1);
    expect(announce).toHaveBeenLastCalledWith(
      "Block shown from step 1",
      "polite",
    );
    // The slide shows the view the block now appears on, Step 1 of 1.
    expect(state.steps.at(-1)).toBe(2);
    const badge = screen.getByTestId(reportBuilderBlockTestId("b_1", "step"));
    expect(badge.textContent).toBe("1");
    expect(badge.getAttribute("aria-hidden")).toBe("true");
    expect(select("b_1").getAttribute("aria-label")).toBe(
      "Text block 1 in column 1 of row 1, from step 1",
    );
    // One step past the slide's last is offered next.
    await user.click(tool("step-menu"));
    expect(choices()).toEqual([
      ["Always shown", "false"],
      ["Step 1", "true"],
      ["Step 2", "false"],
    ]);
    await user.click(
      screen.getByRole("menuitemradio", { name: "Always shown" }),
    );
    expect(first()?.step).toBe(0);
    expect(
      screen.queryByTestId(reportBuilderBlockTestId("b_1", "step")),
    ).toBeNull();

    await user.click(tool("dim"));
    expect(first()?.dimmed).toBe(true);
    expect(tool("dim").getAttribute("aria-pressed")).toBe("true");
    expect(announce).toHaveBeenLastCalledWith("Block dimmed", "polite");
    await user.click(tool("dim"));
    expect(first()?.dimmed).toBe(false);

    // In drawing editing the tools act on the selection: an arrow with its
    // ends. The arrow had no ID, so it is given one in the same change.
    await user.click(select("b_3"));
    await startDrawingOn(user);
    await user.click(part("arrow", "0"));
    await user.click(tool("drawing-step"));
    await user.click(screen.getByRole("menuitemradio", { name: "Step 1" }));
    const flow = () => slide().rows[0]?.columns[1]?.blocks[0]?.diagram;
    expect(flow()?.mermaid).toBe("flowchart LR\n  a e1@--> b");
    expect(flow()?.reveals).toEqual([
      { step: 1, boxes: ["a", "b"], arrows: ["e1"] },
    ]);
    expect(announce).toHaveBeenLastCalledWith(
      "Selection shown from step 1",
      "polite",
    );
    expect(state.steps.at(-1)).toBe(2);
    // The arrow's number shows once its drawing comes back with its ID.
    await waitFor(() =>
      expect(
        [
          ["box", "a"],
          ["box", "b"],
          ["arrow", "0"],
        ].map(
          ([kind, name]) =>
            screen.queryByTestId(
              reportBuilderDrawingPartTestId(
                "b_3",
                kind as "box" | "arrow",
                name as string,
                "step",
              ),
            )?.textContent,
        ),
      ).toEqual(["1", "1", "1"]),
    );
    expect(part("box", "a").getAttribute("aria-label")).toBe(
      "Box a, from step 1",
    );
    await user.click(tool("drawing-step"));
    expect(choices()[1]).toEqual(["Step 1", "true"]);
    await user.keyboard("{Escape}");

    // Dim acts on the selected boxes alone.
    fireEvent.pointerDown(part("box", "b"), {
      button: 0,
      pointerId: 3,
      clientX: 907,
      clientY: 118,
    });
    fireEvent.pointerUp(part("box", "b"), {
      pointerId: 3,
      clientX: 907,
      clientY: 118,
    });
    await user.click(tool("drawing-dim"));
    expect(flow()?.dimmed_boxes).toEqual(["b"]);
    expect(tool("drawing-dim").getAttribute("aria-pressed")).toBe("true");
    expect(announce).toHaveBeenLastCalledWith("Boxes dimmed", "polite");
  });
});

describe("slide canvas image marks", () => {
  const part = (kind: "mark" | "cover", index: number) =>
    screen.getByTestId(reportBuilderImagePartTestId("b_5", kind, index));
  const draft = () => document.querySelector<HTMLElement>(".rb-image-draft");
  /** An edit takes the marks and the tools away until the slide is redrawn. */
  const redrawn = () =>
    waitFor(() =>
      expect(tool("image-arrow").hasAttribute("aria-disabled")).toBe(false),
    );
  // The kit draws the 800 by 400 image 200 by 100 slide pixels at 40, 78:
  // four pixels of the image to a slide pixel.
  const picturedImage = async () => {
    const previews = previewClient({ width: 800, height: 400 });
    const editor = renderEditor(imageSlide(), { selected: "b_5", previews });
    await screen.findByTestId(reportBuilderBlockTestId("b_5", "crop"));
    return { ...editor, previews };
  };

  it("adds a highlight, a label and a cover from the keyboard in the middle of the picture, moves, resizes, colors, steps, retypes and deletes them by key, and gives viewers no marks to change", async () => {
    const user = userEvent.setup();
    const { slide, state, announce, previews } = await picturedImage();
    // The image tools draw their icons beside the canvas tools'.
    expect(ribbonIcons()).toEqual({
      Text: "text",
      Diagram: "diagram",
      Image: "image",
      Block: "slide_block",
      Column: "slide_column",
      Row: "slide_row",
      "Edit block": "edit_block",
      Step: "step",
      Dim: "dim",
      Highlight: "highlight",
      Arrow: "arrow_mark",
      Label: "label",
      Cover: "cover",
      Color: "color",
      Delete: "delete",
    });
    tool("image-highlight").focus();
    await user.keyboard("{Enter}");
    // The middle quarter of the image.
    expect(imageOf(slide())?.marks).toEqual([
      {
        kind: "box",
        step: 0,
        color: "red",
        x: 300,
        y: 150,
        w: 200,
        h: 100,
        text: "",
      },
    ]);
    expect(announce).toHaveBeenLastCalledWith("Highlight added", "polite");
    await waitFor(() => expect(document.activeElement).toBe(part("mark", 0)));
    const highlight = part("mark", 0);
    expect(highlight.getAttribute("aria-label")).toBe(
      "Highlight 1, at 300, 150",
    );
    expect([
      highlight.style.left,
      highlight.style.top,
      highlight.style.width,
      highlight.style.height,
    ]).toEqual(["115px", "115.5px", "50px", "25px"]);

    // A step is a hundredth of the image's longer side, ten with Shift; Alt
    // resizes.
    await user.keyboard("{ArrowRight}");
    expect(announce).toHaveBeenLastCalledWith("Highlight 1 moved", "polite");
    await user.keyboard("{Shift>}{ArrowDown}{/Shift}");
    await user.keyboard("{Alt>}{ArrowLeft}{/Alt}");
    expect(announce).toHaveBeenLastCalledWith("Highlight 1 resized", "polite");
    expect(imageOf(slide())?.marks[0]).toMatchObject({
      x: 308,
      y: 230,
      w: 192,
      h: 100,
    });

    await user.click(tool("image-color"));
    await user.click(screen.getByRole("menuitemradio", { name: "Blue" }));
    expect(imageOf(slide())?.marks[0]?.color).toBe("blue");
    expect(announce).toHaveBeenLastCalledWith("Highlight 1 now blue", "polite");
    await user.click(tool("image-step"));
    await user.click(screen.getByRole("menuitemradio", { name: "Step 1" }));
    expect(imageOf(slide())?.marks[0]?.step).toBe(1);
    expect(announce).toHaveBeenLastCalledWith(
      "Highlight 1 shown from step 1",
      "polite",
    );
    // The slide shows the step the mark appears on; before it, the mark is
    // marked as coming later.
    expect(state.steps.at(-1)).toBe(2);
    expect(part("mark", 0).hasAttribute("data-later")).toBe(false);
    await user.click(tool("step-previous"));
    expect(part("mark", 0).hasAttribute("data-later")).toBe(true);

    // A new label opens for its words, which Enter keeps.
    tool("image-label").focus();
    await user.keyboard("{Enter}");
    expect(imageOf(slide())?.marks[1]).toEqual({
      kind: "label",
      step: 0,
      color: "red",
      x: 300,
      y: 150,
      w: 200,
      h: 0,
      text: "Label",
    });
    const input = screen.getByTestId(reportBuilderTestId("image-label-input"));
    await waitFor(() => expect(document.activeElement).toBe(input));
    await user.clear(input);
    await user.type(input, "Admin panel{Enter}");
    expect(imageOf(slide())?.marks[1]?.text).toBe("Admin panel");
    expect(announce).toHaveBeenLastCalledWith(
      "Label 1 words changed",
      "polite",
    );
    await waitFor(() => expect(document.activeElement).toBe(part("mark", 1)));
    await user.keyboard("{Escape}");
    expect(document.activeElement).toBe(select("b_5"));

    tool("image-cover").focus();
    await user.keyboard("{Enter}");
    expect(imageOf(slide())?.covers).toEqual([
      { x: 300, y: 150, w: 200, h: 100 },
    ]);
    await waitFor(() => expect(document.activeElement).toBe(part("cover", 0)));
    await user.keyboard("{Delete}");
    expect(imageOf(slide())?.covers).toEqual([]);
    expect(announce).toHaveBeenLastCalledWith("Cover 1 removed", "polite");
    await waitFor(() => expect(document.activeElement).toBe(select("b_5")));
    // Deleting a mark moves focus to the next.
    await redrawn();
    part("mark", 0).focus();
    await user.keyboard("{Delete}");
    expect(announce).toHaveBeenLastCalledWith("Highlight 1 removed", "polite");
    expect(imageOf(slide())?.marks.map((mark) => mark.text)).toEqual([
      "Admin panel",
    ]);
    await waitFor(() =>
      expect(document.activeElement?.getAttribute("aria-label")).toBe(
        "Label 1 “Admin panel”, at 300, 150",
      ),
    );
    cleanup();

    renderEditor(imageSlide(), { writable: false, selected: "b_5", previews });
    await drawn();
    expect(screen.queryByTestId(reportBuilderTestId("image-parts"))).toBeNull();
    expect(
      screen.queryByTestId(reportBuilderTestId("image-highlight")),
    ).toBeNull();
  });

  it("leaves focus where the analyst moves it after a new part takes focus, so the next tool adds its part when the slide draws again in between", async () => {
    const user = userEvent.setup();
    const { slide, redraw } = await picturedImage();
    tool("image-highlight").focus();
    await user.keyboard("{Enter}");
    await waitFor(() => expect(document.activeElement).toBe(part("mark", 0)));
    tool("image-label").focus();
    // The slide draws again, as it does once the new mark is drawn.
    redraw();
    await drawn();
    expect(document.activeElement).toBe(tool("image-label"));
    await user.keyboard("{Enter}");
    expect(imageOf(slide())?.marks.map((mark) => mark.kind)).toEqual([
      "box",
      "label",
    ]);
  });

  it("draws a cover and an arrow by dragging across the picture with a tool on, adds a highlight where the picture is clicked, moves and resizes a part by its control and handle, and cancels a drag or a tool on Escape", async () => {
    const user = userEvent.setup();
    const { slide, state, announce } = await picturedImage();
    await user.click(tool("image-cover"));
    expect(tool("image-cover").getAttribute("aria-pressed")).toBe("true");
    const surface = tool("image-draw");
    fireEvent.pointerDown(surface, {
      button: 0,
      pointerId: 1,
      clientX: 90,
      clientY: 103,
    });
    fireEvent.pointerMove(surface, {
      pointerId: 1,
      clientX: 140,
      clientY: 128,
    });
    // A cover being drawn already hides what it covers.
    expect(draft()?.hasAttribute("data-cover")).toBe(true);
    expect([
      draft()?.style.left,
      draft()?.style.top,
      draft()?.style.width,
      draft()?.style.height,
    ]).toEqual(["90px", "103px", "50px", "25px"]);
    expect(state.changes).toBe(0);
    fireEvent.pointerUp(surface, { pointerId: 1, clientX: 140, clientY: 128 });
    expect(imageOf(slide())?.covers).toEqual([
      { x: 200, y: 100, w: 200, h: 100 },
    ]);
    expect(announce).toHaveBeenLastCalledWith("Cover added", "polite");
    // One drawing turns the tool off.
    expect(tool("image-cover").getAttribute("aria-pressed")).toBe("false");
    expect(screen.queryByTestId(reportBuilderTestId("image-draw"))).toBeNull();

    // An arrow points the way it is drawn.
    await redrawn();
    await user.click(tool("image-arrow"));
    fireEvent.pointerDown(tool("image-draw"), {
      button: 0,
      pointerId: 2,
      clientX: 190,
      clientY: 153,
    });
    fireEvent.pointerMove(tool("image-draw"), {
      pointerId: 2,
      clientX: 150,
      clientY: 113,
    });
    fireEvent.pointerUp(tool("image-draw"), {
      pointerId: 2,
      clientX: 150,
      clientY: 113,
    });
    expect(imageOf(slide())?.marks).toEqual([
      {
        kind: "arrow",
        step: 0,
        color: "red",
        x: 600,
        y: 300,
        w: -160,
        h: -160,
        text: "",
      },
    ]);

    // A click with a tool on adds a part of the keyboard's size there.
    await user.click(tool("image-highlight"));
    fireEvent.pointerDown(tool("image-draw"), {
      button: 0,
      pointerId: 3,
      clientX: 60,
      clientY: 88,
    });
    fireEvent.pointerUp(tool("image-draw"), {
      pointerId: 3,
      clientX: 60,
      clientY: 88,
    });
    expect(imageOf(slide())?.marks[1]).toMatchObject({
      kind: "box",
      x: 80,
      y: 40,
      w: 200,
      h: 100,
    });

    const arrow = part("mark", 0);
    fireEvent.pointerDown(arrow, {
      button: 0,
      pointerId: 4,
      clientX: 170,
      clientY: 133,
    });
    fireEvent.pointerMove(arrow, { pointerId: 4, clientX: 180, clientY: 133 });
    fireEvent.pointerUp(arrow, { pointerId: 4, clientX: 180, clientY: 133 });
    expect(imageOf(slide())?.marks[0]).toMatchObject({
      x: 640,
      y: 300,
      w: -160,
      h: -160,
    });
    expect(announce).toHaveBeenLastCalledWith("Arrow 1 moved", "polite");
    // The selected arrow's handle is at its end.
    const handle = screen.getByTestId(
      reportBuilderImagePartTestId("b_5", "mark", 0, "resize"),
    );
    fireEvent.pointerDown(handle, {
      button: 0,
      pointerId: 5,
      clientX: 160,
      clientY: 113,
    });
    fireEvent.pointerMove(handle, { pointerId: 5, clientX: 165, clientY: 118 });
    fireEvent.pointerUp(handle, { pointerId: 5, clientX: 165, clientY: 118 });
    expect(imageOf(slide())?.marks[0]).toMatchObject({
      x: 640,
      y: 300,
      w: -140,
      h: -140,
    });
    expect(announce).toHaveBeenLastCalledWith("Arrow 1 resized", "polite");

    const changes = state.changes;
    const cover = part("cover", 0);
    fireEvent.pointerDown(cover, {
      button: 0,
      pointerId: 6,
      clientX: 100,
      clientY: 110,
    });
    fireEvent.pointerMove(cover, { pointerId: 6, clientX: 130, clientY: 110 });
    expect(draft()).not.toBeNull();
    await user.keyboard("{Escape}");
    expect(draft()).toBeNull();
    fireEvent.pointerUp(cover, { pointerId: 6, clientX: 130, clientY: 110 });
    expect(state.changes).toBe(changes);
    expect(imageOf(slide())?.covers).toEqual([
      { x: 200, y: 100, w: 200, h: 100 },
    ]);

    await user.click(tool("image-label"));
    expect(tool("image-label").getAttribute("aria-pressed")).toBe("true");
    await user.keyboard("{Escape}");
    expect(tool("image-label").getAttribute("aria-pressed")).toBe("false");
  });
});
