import { Button, FieldGroup } from "../../shared/controls/controls";
import { Icon } from "../../shared/controls/icons";
import { countNoun } from "../../shared/countNoun";
import { temporaryUnavailabilityText } from "../../shared/publicError";
// An open deck (Design §13.2, tracker BW-6.5 and BW-6.10): one DeckController,
// and four regions around it, laid out so the slide has the room: a header
// band with the deck's commands and one ribbon row of slide and canvas tools,
// a rail of slide thumbnails in presentation order, the canvas with the
// slide's notes, and an adjacent drawer that opens on demand. The canvas,
// rail and save state stay usable while the drawer is open or an export
// runs. Presenting covers the screen.

import { type Block, deckBlocks, type Slide } from "@cartulary/slide-kit";
import { reportBuilderTestId } from "@cartulary/ui-contracts";
import {
  type KeyboardEvent,
  type ReactNode,
  useCallback,
  useEffect,
  useId,
  useLayoutEffect,
  useMemo,
  useRef,
  useState,
  useSyncExternalStore,
} from "react";
import {
  type IncidentRecord,
  recordReadLimit,
} from "../../services/incidentRecordCatalog";
import { type BuilderServices, everyDeck, useBuilder } from "../builderContext";
import { ExportPanel } from "../drawer/ExportPanel";
import {
  draftEventMap,
  eventMapLimits,
  mapLimitMessage,
} from "../drawer/eventMap";
import { IncidentPanel, type RecordDrag } from "../drawer/IncidentPanel";
import {
  eventSources,
  type PanelKind,
  recordCopy,
  recordLabel,
  recordSources,
} from "../drawer/recordInsertion";
import { ScreenshotPicker } from "../drawer/ScreenshotPicker";
import { BlockDrawer } from "../editor/BlockDrawer";
import type { RecordChoice } from "../editor/ChangedMenu";
import { nextArrowNumber } from "../editor/drawingEdits";
import { boxName } from "../editor/drawingTools";
import {
  type CanvasInsertion,
  type DrawingInsertion,
  type DrawingState,
  SlideEditor,
} from "../editor/SlideEditor";
import { findFocusTarget, focusKey, focusTarget } from "../focusTargets";
import {
  MenuButton,
  type MenuItem,
  type MenuOrigin,
  useContextMenu,
} from "../MenuButton";
import {
  DeckController,
  type DeckEdit,
  type DeckSnapshot,
} from "../model/DeckController";
import {
  addBlock,
  addSlide,
  type BlockPlace,
  blockById,
  copySlide,
  copySlideDimmingRest,
  deleteSlide,
  type EditRefusal,
  findBlock,
  imageContent,
  moveSlide,
  setImageEvidence,
  textContent,
} from "../model/deckEdits";
import {
  type StarterName,
  starterLabels,
  starterNames,
  starterSlide,
} from "../model/starters";
import { browserSessionStorage } from "../recoveryStorage";
import {
  type SlideViewReport,
  withheldImageMessages,
} from "../view/slideViewController";
import { ConflictView, TitleConflictView } from "./ConflictView";
import { DeckHeader } from "./DeckHeader";
import { type SlideEntry, slideEntries, slidePosition } from "./deckNavigation";
import { OpenDeckStyles } from "./openDeckStyles";
import { Presenting } from "./Presenting";
import { keepMine, type RecordChange, updateFromRecord } from "./recordChecks";
import { SlideList, type SlideListActions, slideMenuItems } from "./SlideList";
import { useRecordChecks } from "./useRecordChecks";

export interface OpenDeckProps {
  readonly compositionId: string;
  /** Returns to the deck list. */
  readonly onClose: () => void;
}

/** What the drawer holds; one thing at a time. */
type DrawerContent =
  /** The selected block's controls. */
  | { readonly kind: "block" }
  /** The screenshot picker, choosing another screenshot for an image. */
  | { readonly kind: "picker"; readonly blockId: string }
  /** The Incident panel, opened on a kind. */
  | { readonly kind: "incident"; readonly initialKind: PanelKind }
  | { readonly kind: "export" };

/** The selected slide, and its step and block. */
type Selection = {
  readonly slideId: string | null;
  /** The reveal step shown, counted from 1. */
  readonly step: number;
  readonly blockId: string | null;
};

const opening: DeckSnapshot = {
  status: "loading",
  deck: null,
  conflicts: [],
  titleConflict: null,
  saveState: { label: "Saved" },
  problem: null,
  temporary: null,
  keptOnlyInPage: false,
  writable: false,
  canUndo: false,
  canRedo: false,
  exportsRevision: 0,
};
const unavailable: EditRefusal = {
  kind: "read_only",
  message: "This deck cannot be edited now.",
};
const noSubscription = () => () => {};
const openingSnapshot = () => opening;

// "New slide" is the blank starter.
const slideStarters = starterNames.filter((name) => name !== "blank");

const noChanges: readonly RecordChange[] = [];

const blockKinds: Readonly<Record<Block["kind"], string>> = {
  text: "Text block",
  diagram: "Diagram block",
  image: "Image block",
};

function findSlideBlock(slide: Slide, blockId: string | null): Block | null {
  if (blockId === null) return null;
  for (const row of slide.rows)
    for (const column of row.columns)
      for (const block of column.blocks)
        if (block.block_id === blockId) return block;
  return null;
}

const nonTextInputs = new Set([
  "button",
  "checkbox",
  "color",
  "file",
  "image",
  "radio",
  "range",
  "reset",
  "submit",
]);
function isTextField(target: EventTarget | null) {
  if (!(target instanceof HTMLElement)) return false;
  if (target.isContentEditable) return true;
  if (target instanceof HTMLTextAreaElement) return true;
  return target instanceof HTMLInputElement && !nonTextInputs.has(target.type);
}

/** One controller per open deck, opened on mount and disposed on unmount. */
function useDeckController(
  services: BuilderServices,
  compositionId: string,
  latest: { readonly current: BuilderServices },
  reportUncertain: () => void,
) {
  const { client, accountId, incidentId } = services;
  const [controller, setController] = useState<DeckController | null>(null);
  useEffect(() => {
    const created = new DeckController({
      client,
      accountId,
      incidentId,
      compositionId,
      writable: latest.current.writable,
      storage: browserSessionStorage(),
      onAccessUncertain: reportUncertain,
    });
    setController(created);
    created.open();
    return () => created.dispose();
  }, [client, accountId, incidentId, compositionId, latest, reportUncertain]);
  const snapshot = useSyncExternalStore(
    controller?.subscribe ?? noSubscription,
    controller?.getSnapshot ?? openingSnapshot,
  );
  return { controller, snapshot };
}

function Drawer({
  heading,
  focusRequest,
  drawerRef,
  onClose,
  children,
}: {
  readonly heading: string;
  /** Grows when the drawer should take focus. */
  readonly focusRequest: number;
  readonly drawerRef: { current: HTMLElement | null };
  readonly onClose: () => void;
  readonly children: ReactNode;
}) {
  const headingId = useId();
  const headingRef = useRef<HTMLHeadingElement>(null);
  useLayoutEffect(() => {
    if (focusRequest > 0) headingRef.current?.focus();
  }, [focusRequest]);
  const onKeyDown = (event: KeyboardEvent<HTMLElement>) => {
    // Design §8.5 row 13; a layer inside the drawer handles its own first.
    if (
      event.key !== "Escape" ||
      event.defaultPrevented ||
      event.nativeEvent.isComposing
    )
      return;
    event.preventDefault();
    event.stopPropagation();
    onClose();
  };
  return (
    <aside
      ref={(element) => {
        drawerRef.current = element;
      }}
      aria-labelledby={headingId}
      className="rb-drawer"
      data-testid={reportBuilderTestId("drawer")}
      onKeyDown={onKeyDown}
    >
      <header>
        <h2 ref={headingRef} id={headingId} tabIndex={-1}>
          {heading}
        </h2>
        <Button
          tone="quiet"
          data-testid={reportBuilderTestId("drawer-close")}
          onClick={onClose}
        >
          Close
        </Button>
      </header>
      {children}
    </aside>
  );
}

function DeckState({
  children,
  onBack,
  action,
}: {
  readonly children: ReactNode;
  readonly onBack: () => void;
  readonly action?: ReactNode;
}) {
  return (
    <div className="rb-deck-state">
      {children}
      <div className="rb-toolbar">
        {action}
        <Button
          tone="secondary"
          data-testid={reportBuilderTestId("back")}
          onClick={onBack}
        >
          Back to decks
        </Button>
      </div>
    </div>
  );
}

export function OpenDeck({ compositionId, onClose }: OpenDeckProps) {
  const services = useBuilder();
  const latest = useRef(services);
  latest.current = services;
  // Each report of doubtful access asks the access effect below to look
  // again, also when the host ignores a report its authority already passed.
  const [accessReports, setAccessReports] = useState(0);
  const reportUncertain = useCallback(() => {
    setAccessReports((count) => count + 1);
  }, []);
  const { controller, snapshot } = useDeckController(
    services,
    compositionId,
    latest,
    reportUncertain,
  );
  const { announce, slideView } = services;
  const rootRef = useRef<HTMLElement>(null);
  const drawerRef = useRef<HTMLElement | null>(null);
  const canvasRef = useRef<HTMLElement>(null);
  const presentRef = useRef<HTMLButtonElement>(null);
  // Where the canvas puts its tools in the ribbon.
  const [toolSlot, setToolSlot] = useState<HTMLDivElement | null>(null);
  const pendingFocus = useRef<(() => HTMLElement | null | undefined) | null>(
    null,
  );

  const deck = snapshot.deck;
  const writable = snapshot.writable;
  const entries = useMemo(
    () =>
      deck === null ? [] : slideEntries(deck.document, snapshot.conflicts),
    [deck, snapshot.conflicts],
  );

  // Selection follows the selected block to the slide that holds it after
  // any change; a slide that left the deck hands over to its neighbour.
  const [selection, setSelection] = useState<Selection>({
    slideId: null,
    step: 1,
    blockId: null,
  });
  const located =
    deck === null || selection.blockId === null
      ? null
      : findBlock(deck.document, selection.blockId);
  const holder =
    located === null
      ? null
      : (deck?.document.slides[located.slide]?.slide_id ?? null);
  /** The selected block is on no slide any more. */
  const blockGone =
    deck !== null && selection.blockId !== null && located === null;
  const wanted: Selection =
    holder !== null && holder !== selection.slideId
      ? { slideId: holder, step: 1, blockId: selection.blockId }
      : blockGone
        ? { ...selection, blockId: null }
        : selection;
  const lastIndex = useRef(0);
  let selectedIndex = entries.findIndex(
    (entry) => entry.slideId === wanted.slideId,
  );
  if (selectedIndex < 0 && entries.length > 0)
    selectedIndex = Math.min(lastIndex.current, entries.length - 1);
  const selected: SlideEntry | undefined = entries[selectedIndex];
  const sameSlide = selected?.slideId === wanted.slideId;
  const shownSlide = selected?.kind === "slide" ? selected.slide : null;
  // The events the shown slide's content came from: their screenshots are
  // listed first in the Incident panel.
  const slideEvents = useMemo(
    () =>
      shownSlide === null
        ? []
        : eventSources(
            deckBlocks(shownSlide).flatMap((block) => block.sources),
          ),
    [shownSlide],
  );
  const step = sameSlide ? wanted.step : 1;
  const selectedBlock =
    shownSlide !== null && sameSlide && selected?.conflict === null
      ? findSlideBlock(shownSlide, wanted.blockId)
      : null;
  const blockId = selectedBlock?.block_id ?? null;
  useEffect(() => {
    if (selectedIndex >= 0) lastIndex.current = selectedIndex;
    if (selected === undefined) return;
    const next = sameSlide
      ? wanted
      : { slideId: selected.slideId, step: 1, blockId: null };
    if (
      next.slideId !== selection.slideId ||
      next.step !== selection.step ||
      next.blockId !== selection.blockId
    )
      setSelection(next);
  }, [selected, sameSlide, selectedIndex, selection, wanted]);

  const [report, setReport] = useState<{
    readonly slideId: string;
    readonly report: SlideViewReport;
  } | null>(null);
  const [refusal, setRefusal] = useState<string | null>(null);
  const [drawer, setDrawer] = useState<DrawerContent | null>(null);
  const [drawerFocus, setDrawerFocus] = useState(0);
  const opener = useRef<HTMLElement | null>(null);
  const [presenting, setPresenting] = useState<number | null>(null);

  const focusTargetOf = useCallback(
    (key: string) => findFocusTarget(rootRef.current, key),
    [],
  );
  const focusSelectedBlock = useCallback(
    (id: string | null) =>
      (id === null ? null : focusTargetOf(focusKey.block(id))) ??
      canvasRef.current,
    [focusTargetOf],
  );

  // Focus moves after the render that shows its target.
  useLayoutEffect(() => {
    const target = pendingFocus.current;
    if (target === null) return;
    pendingFocus.current = null;
    target()?.focus();
  });

  // Access (Core 03 REQ-03-100): the deck stops saving while the host
  // confirms the incident's authority, and then takes the confirmed role.
  // `resume` acts only on a suspended deck and `setWritable` only on a shown
  // one, so each pass applies whichever the deck needs.
  // biome-ignore lint/correctness/useExhaustiveDependencies: each report of doubtful access asks for another pass.
  useEffect(() => {
    if (controller === null) return;
    if (services.accessSuspended) {
      controller.suspend();
      return;
    }
    controller.resume(services.writable);
    controller.setWritable(services.writable);
  }, [controller, services.accessSuspended, services.writable, accessReports]);

  // Announced changes; `*` asks every open deck to read again.
  useEffect(() => {
    if (controller === null) return;
    return services.onDeckChange((change) => {
      const before = controller.getSnapshot().status;
      controller.receiveChange(
        change.resourceId === everyDeck
          ? { ...change, resourceId: compositionId }
          : change,
      );
      // Access was lost: the host confirms it before the deck shows again.
      if (
        before !== "concealed" &&
        controller.getSnapshot().status === "concealed"
      ) {
        latest.current.onAuthorizationDenied();
        reportUncertain();
      }
    });
  }, [controller, services.onDeckChange, compositionId, reportUncertain]);

  // Save state announcements (Design §14.2 save-state rows). Syncing and
  // Saved have their own polite region: sharing the actions' region, a save
  // that starts right after a move would replace the move's announcement.
  const saveState = snapshot.saveState;
  const [saveAnnouncement, setSaveAnnouncement] = useState("");
  const saveKey =
    saveState.label === "Conflict"
      ? `Conflict:${saveState.unresolved}`
      : saveState.label;
  const lastSave = useRef<string | null>(null);
  useEffect(() => {
    if (snapshot.status !== "ready") return;
    const before = lastSave.current;
    lastSave.current = saveKey;
    if (before === null || before === saveKey) return;
    if (saveState.label === "Syncing") setSaveAnnouncement("Syncing changes");
    else if (saveState.label === "Saved") setSaveAnnouncement("Saved");
    else
      announce(
        saveState.unresolved > 0
          ? `Conflict. ${saveState.unresolved} unresolved`
          : "Conflict",
        "assertive",
      );
  }, [announce, saveKey, saveState, snapshot.status]);

  // Everything an action reads, current at the time it runs.
  const state = useRef({ controller, entries, selected, deck, writable });
  state.current = { controller, entries, selected, deck, writable };
  // What Copy slide and dim the rest keeps: the selected block and, in
  // drawing editing, the boxes outside the selection (set below).
  const dimKeep = useRef<{
    readonly slideId: string;
    readonly blockId: string;
    readonly dimmedBoxes: readonly string[] | null;
  } | null>(null);

  const showRefusal = useCallback((result: EditRefusal | null) => {
    setRefusal(result?.message ?? null);
    return result;
  }, []);
  /** The shell's own edits: their refusals show in the line near the canvas. */
  const change = useCallback(
    (edit: DeckEdit) => {
      const current = state.current.controller;
      return showRefusal(current === null ? unavailable : current.change(edit));
    },
    [showRefusal],
  );
  /**
   * The canvas's and drawer's edits: each region shows its own refusals, so
   * only a change that goes through touches the shell's line, clearing it.
   */
  const regionChange = useCallback((edit: DeckEdit) => {
    const current = state.current.controller;
    const result = current === null ? unavailable : current.change(edit);
    if (result === null) setRefusal(null);
    return result;
  }, []);
  // The opening change check (Report Composition REQ-RC-106).
  const {
    changes: recordChanges,
    current: currentRecords,
    checked: recordsChecked,
    retryRecords,
  } = useRecordChecks(
    services.records,
    services.incidentId,
    deck?.document ?? null,
  );
  // Design §14.2: the slides with changed records, once per opening; a check
  // read again after access returns is the same opening.
  const changedSlides = recordChanges.slides.size;
  const announcedChanges = useRef(false);
  useEffect(() => {
    if (!recordsChecked || announcedChanges.current) return;
    announcedChanges.current = true;
    if (changedSlides > 0)
      announce(
        `Changed in the incident: ${countNoun(changedSlides, "slide", "slides")}`,
        "polite",
      );
  }, [announce, changedSlides, recordsChecked]);
  const onRecordChoice = useCallback(
    async (blockId: string, recordId: string, choice: RecordChoice) => {
      const now = currentRecords.get(recordId);
      const block =
        state.current.deck === null
          ? null
          : blockById(state.current.deck.document, blockId);
      if (now === undefined || block === null) return;
      // A choice made in the drawer's comparison removes the button that
      // made it, and the drawer stays open: its heading takes focus.
      const inDrawer =
        drawerRef.current?.contains(document.activeElement) ?? false;
      let edit: DeckEdit | null = null;
      if (choice === "keep") edit = keepMine(blockId, recordId, now);
      else if (now.state === "present") {
        const { markdown, copied } = recordCopy(now.record);
        const fresh =
          markdown === null ? [] : await recordSources(recordId, copied, null);
        edit = updateFromRecord(block, now, fresh);
      }
      if (edit === null || change(edit) !== null) return;
      // Design §14.2: one word per choice, no record text.
      announce(choice === "keep" ? "Kept" : "Updated", "polite");
      if (inDrawer) {
        setDrawerFocus((count) => count + 1);
        return;
      }
      // The marker that offered the choice may be gone: the block keeps focus.
      pendingFocus.current = () =>
        document.activeElement === null ||
        document.activeElement === document.body
          ? focusSelectedBlock(blockId)
          : null;
    },
    [announce, change, currentRecords, focusSelectedBlock],
  );
  const select = useCallback((slideId: string) => {
    setSelection((current) =>
      current.slideId === slideId
        ? current
        : { slideId, step: 1, blockId: null },
    );
  }, []);

  /**
   * Inserts a slide right after the selected one and selects it: the new
   * slide's ID and position, or the refusal, which the shell's line shows.
   */
  const insertSlide = useCallback(
    (
      edit: (at: number) => DeckEdit,
    ):
      | { readonly slideId: string; readonly index: number }
      | { readonly refusal: EditRefusal | null } => {
      const { selected: current, deck: open } = state.current;
      const count = open?.document.slides.length ?? 0;
      const at =
        current === undefined
          ? count
          : current.kind === "slide"
            ? current.index + 1
            : Math.min(current.conflict.position, count);
      const refusal = change(edit(at));
      if (refusal !== null) return { refusal };
      const added =
        state.current.controller?.getSnapshot().deck?.document.slides[at];
      if (added === undefined) return { refusal: null };
      select(added.slide_id);
      return { slideId: added.slide_id, index: at };
    },
    [change, select],
  );

  const actions = useMemo<SlideListActions>(() => {
    // A copy goes right after its slide, and is selected and focused.
    const selectCopy = (slideId: string) => {
      const slides =
        state.current.controller?.getSnapshot().deck?.document.slides ?? [];
      const index = slides.findIndex((slide) => slide.slide_id === slideId);
      const copied = slides[index + 1];
      if (index < 0 || copied === undefined) return;
      select(copied.slide_id);
      pendingFocus.current = () =>
        focusTargetOf(focusKey.slide(copied.slide_id));
    };
    const insert = (edit: (at: number) => DeckEdit) => {
      const added = insertSlide(edit);
      if ("slideId" in added)
        pendingFocus.current = () =>
          focusTargetOf(focusKey.slide(added.slideId));
    };
    return {
      select,
      add: () => insert((at) => (document, ids) => addSlide(document, at, ids)),
      addStarter: (name: StarterName) =>
        insert(
          (at) => (document, ids) =>
            addSlide(document, at, ids, starterSlide(name, ids)),
        ),
      copy: (slideId) => {
        if (
          change((document, ids) => copySlide(document, slideId, ids)) === null
        )
          selectCopy(slideId);
      },
      copyDimmed: (slideId) => {
        const keep = dimKeep.current;
        const kept =
          keep?.slideId === slideId
            ? { blockId: keep.blockId, dimmedBoxes: keep.dimmedBoxes }
            : null;
        if (
          change((document, ids) =>
            copySlideDimmingRest(document, slideId, ids, kept),
          ) === null
        )
          selectCopy(slideId);
      },
      remove: (slideId) => {
        const list = state.current.entries;
        const at = list.findIndex((entry) => entry.slideId === slideId);
        // Focus goes to the next slide, or the previous one after the last.
        const neighbour = list[at + 1] ?? list[at - 1];
        if (change((document) => deleteSlide(document, slideId)) !== null)
          return;
        if (neighbour === undefined) {
          pendingFocus.current = () => focusTargetOf(focusKey.slideAdd);
          return;
        }
        select(neighbour.slideId);
        pendingFocus.current = () =>
          focusTargetOf(focusKey.slide(neighbour.slideId));
      },
      move: (slideId, to) => {
        if (change((document) => moveSlide(document, slideId, to)) !== null)
          return;
        const total =
          state.current.controller?.getSnapshot().deck?.document.slides
            .length ?? 0;
        announce(slidePosition(to, total), "polite");
        select(slideId);
        // The moved thumbnail keeps or takes focus, in its new place.
        pendingFocus.current = () => focusTargetOf(focusKey.slide(slideId));
      },
    };
  }, [announce, change, focusTargetOf, insertSlide, select]);

  // The drawer remembers what opened it; switching its content keeps that.
  const openDrawer = useCallback((content: DrawerContent) => {
    const active = document.activeElement;
    if (!drawerRef.current?.contains(active))
      opener.current = active instanceof HTMLElement ? active : null;
    setDrawer(content);
    setDrawerFocus((count) => count + 1);
  }, []);
  const closeDrawer = useCallback(() => {
    setDrawer(null);
    const back = opener.current;
    const block = blockId;
    pendingFocus.current = () =>
      back?.isConnected && !drawerRef.current?.contains(back)
        ? back
        : focusSelectedBlock(block);
  }, [blockId, focusSelectedBlock]);

  // The block drawer shows the selected block; without one it closes.
  const blockDrawerShown =
    drawer?.kind === "block" && selectedBlock !== null && writable;
  const exportShown = drawer?.kind === "export" && deck !== null;
  const targetImage =
    drawer?.kind === "picker" &&
    writable &&
    selectedBlock?.kind === "image" &&
    selectedBlock.block_id === drawer.blockId
      ? selectedBlock
      : null;
  const pickerShown = targetImage !== null;
  const replacement = useRef<AbortController | null>(null);
  useLayoutEffect(() => {
    if (!targetImage || !drawer || services.accessSuspended) return;
    return () => replacement.current?.abort();
  }, [drawer, targetImage, services.accessSuspended]);
  const incidentShown = drawer?.kind === "incident" && writable;
  const drawerShown =
    blockDrawerShown || exportShown || pickerShown || incidentShown;
  const selectedSlideId = selected?.slideId ?? null;
  useEffect(() => {
    if (drawer === null || drawerShown) return;
    setDrawer(null);
    // A deleted block leaves no place on the canvas: its slide's entry in
    // the list is the nearest stable one.
    if (drawer.kind === "block" && blockGone && selectedSlideId !== null)
      focusTargetOf(focusKey.slide(selectedSlideId))?.focus();
    else if (
      document.activeElement === null ||
      document.activeElement === document.body
    )
      canvasRef.current?.focus();
  }, [blockGone, drawer, drawerShown, focusTargetOf, selectedSlideId]);

  const onSelectBlock = useCallback((id: string | null) => {
    const slideId = state.current.selected?.slideId ?? null;
    setSelection((current) => ({
      slideId,
      step: current.slideId === slideId ? current.step : 1,
      blockId: id,
    }));
  }, []);
  const onStep = useCallback((next: number) => {
    const slideId = state.current.selected?.slideId ?? null;
    setSelection((current) => ({
      slideId,
      step: next,
      blockId: current.slideId === slideId ? current.blockId : null,
    }));
  }, []);
  const onReport = useCallback((next: SlideViewReport) => {
    const slideId = state.current.selected?.slideId;
    if (slideId !== undefined) setReport({ slideId, report: next });
  }, []);
  const onEditBlock = useCallback(
    () => openDrawer({ kind: "block" }),
    [openDrawer],
  );
  // The canvas keeps this at the place an added block goes.
  const insertion = useRef<CanvasInsertion | null>(null);
  // What a drag from the Incident panel carries, while it lasts.
  const recordDrag = useRef<RecordDrag | null>(null);
  const onDragRecord = useCallback((drag: RecordDrag | null) => {
    recordDrag.current = drag;
  }, []);

  /** Selects the block an insertion added at `place` of `slideId`. */
  const selectAdded = useCallback((slideId: string, place: BlockPlace) => {
    const slide = state.current.controller
      ?.getSnapshot()
      .deck?.document.slides.find((each) => each.slide_id === slideId);
    const added =
      slide?.rows[place.row]?.columns[place.column]?.blocks[place.index];
    setSelection({ slideId, step: 1, blockId: added?.block_id ?? null });
  }, []);

  // An image block is set on the file the record has now: the preview
  // handle names its SHA-256 (REQ-RC-120). A file Evidence will not name is
  // not inserted.
  const insertImage = useCallback(
    async (recordId: string, at: CanvasInsertion | null) => {
      if (at === null) return;
      const { slideView, announce } = latest.current;
      const file = await slideView.images.currentFile(recordId);
      if (file.kind === "withheld") {
        announce(
          `Image not inserted. ${withheldImageMessages[file.reason]}`,
          "assertive",
        );
        return;
      }
      if (
        change((document, ids) =>
          addBlock(
            document,
            at.slideId,
            at.place,
            imageContent(recordId, file.sha256),
            ids,
          ),
        ) === null
      )
        selectAdded(at.slideId, at.place);
    },
    [change, selectAdded],
  );
  /** A record's text in a new text block, with where it came from. */
  const insertText = useCallback(
    async (record: IncidentRecord, at: CanvasInsertion | null) => {
      const { markdown, copied } = recordCopy(record);
      if (at === null || markdown === null) return;
      const sources = await recordSources(record.recordId, copied, null);
      if (
        change((document, ids) =>
          addBlock(
            document,
            at.slideId,
            at.place,
            textContent(markdown),
            ids,
            sources,
          ),
        ) === null
      )
        selectAdded(at.slideId, at.place);
    },
    [change, selectAdded],
  );

  /**
   * A map of selected events on a new slide after the selected one, drawn
   * from the events and the hosts and accounts they name as the incident
   * holds them now (Report Composition REQ-RC-143). Focus stays in the
   * panel; the slide is selected and announced.
   */
  const draftMap = useCallback(
    async (eventIds: readonly string[]): Promise<boolean> => {
      const { records, incidentId, announce } = latest.current;
      const refuse = (message: string) => {
        announce(`Map not drafted. ${message}`, "assertive");
        return false;
      };
      const ids = [...new Set(eventIds)];
      if (!state.current.writable || ids.length === 0) return false;
      if (ids.length > eventMapLimits.events)
        return refuse(`A map holds at most ${eventMapLimits.events} events.`);
      const signal = new AbortController().signal;
      const read = await records.read(incidentId, "event", ids, signal);
      if (read.kind === "refused") return false;
      if (read.kind === "temporary")
        return refuse(temporaryUnavailabilityText());
      if (read.kind === "failed")
        return refuse("The selected events could not be read.");
      const events = read.items;
      if (events.length === 0)
        return refuse("The selected events are no longer in the incident.");
      const limit = mapLimitMessage(events);
      if (limit !== null) return refuse(limit);
      // The hosts and accounts, one request per kind for each 100.
      const endRecords = new Map<string, IncidentRecord>();
      for (const kind of ["host", "account"] as const) {
        const wanted = [
          ...new Set(
            events.flatMap((event) =>
              event.ends
                .filter((end) => end.kind === kind)
                .map((end) => end.recordId),
            ),
          ),
        ];
        for (let at = 0; at < wanted.length; at += recordReadLimit) {
          const page = await records.read(
            incidentId,
            kind,
            wanted.slice(at, at + recordReadLimit),
            signal,
          );
          if (page.kind === "refused") return false;
          if (page.kind === "temporary")
            return refuse(temporaryUnavailabilityText());
          if (page.kind === "failed")
            return refuse(
              "The hosts and accounts these events name could not be read.",
            );
          for (const record of page.items)
            endRecords.set(record.recordId, record);
        }
      }
      const drafted = await draftEventMap(events, endRecords);
      if (!drafted.ok) return refuse(drafted.message);
      const added = insertSlide(
        (at) => (document, ids) => addSlide(document, at, ids, drafted.slide),
      );
      if (!("slideId" in added))
        return refuse(added.refusal?.message ?? "The deck is not open.");
      const gone = ids.length - events.length;
      // Design §14.2: the counts, and no deck or record text.
      const { counts } = drafted;
      announce(
        `Map drafted: ${countNoun(counts.events, "event", "events")}, ${countNoun(counts.boxes, "box", "boxes")}, ${countNoun(counts.lines, "line", "lines")}.${
          gone === 0
            ? ""
            : ` ${gone} of the selected events ${gone === 1 ? "is" : "are"} no longer in the incident and ${gone === 1 ? "is" : "are"} left out.`
        }`,
        "polite",
      );
      return true;
    },
    [insertSlide],
  );

  // The flowchart edited as a drawing on the canvas, and its selected boxes.
  const [drawing, setDrawing] = useState<DrawingState | null>(null);
  dimKeep.current =
    selected?.slideId === undefined || blockId === null
      ? null
      : {
          slideId: selected.slideId,
          blockId,
          dimmedBoxes: drawing?.blockId === blockId ? drawing.unselected : null,
        };
  const onDrawing = useCallback(
    (next: DrawingState | null) =>
      setDrawing((current) =>
        current?.blockId === next?.blockId &&
        current?.boxes.join("\n") === next?.boxes.join("\n") &&
        current?.unselected?.join("\n") === next?.unselected?.join("\n") &&
        current?.focusedBox === next?.focusedBox
          ? current
          : next,
      ),
    [],
  );

  /**
   * A record's words as a box in the flowchart being drawn, or as an arrow
   * between two of its boxes: `ends`, or its first selected box and its
   * second. The box or arrow is the target of the record's sources.
   */
  const insertInDrawing = useCallback(
    async (
      record: IncidentRecord,
      target: DrawingInsertion | null,
      as: "box" | "numbered_arrow" | "labelled_arrow",
      ends?: readonly [string, string],
    ) => {
      const label = recordLabel(record);
      if (target === null || label === null) return;
      const copied = await recordSources(record.recordId, [label], null);
      if (as === "box") {
        target.apply({
          kind: "add_box",
          label: label.text,
          group: target.group,
          at: target.at,
          copied,
        });
        return;
      }
      const [from, to] = ends ?? target.boxes;
      if (from === undefined || to === undefined) return;
      target.apply({
        kind: "connect",
        from,
        to,
        label:
          as === "numbered_arrow"
            ? String(nextArrowNumber(target.chart))
            : label.text,
        copied,
      });
    },
    [],
  );

  // An arrow from one box asks for its other end: a menu of the other boxes,
  // where the insertion's menu was (Design §13.2).
  const [arrowEnds, setArrowEnds] = useState<{
    readonly origin: MenuOrigin;
    readonly label: string;
    readonly items: readonly MenuItem[];
  } | null>(null);
  const arrowMenu = useContextMenu(
    arrowEnds?.label ?? "",
    arrowEnds?.items ?? [],
    reportBuilderTestId("insert-menu"),
  );
  const openArrowMenu = arrowMenu.open;
  // biome-ignore lint/correctness/useExhaustiveDependencies: opens once per arrow asked for.
  useEffect(() => {
    if (arrowEnds === null) return;
    openArrowMenu(arrowEnds.origin.at, arrowEnds.origin.returnFocus);
  }, [arrowEnds]);
  const askArrowEnd = useCallback(
    (
      record: IncidentRecord,
      target: DrawingInsertion,
      as: "numbered_arrow" | "labelled_arrow",
      from: string,
      origin: MenuOrigin,
    ) =>
      setArrowEnds({
        origin,
        label: `Arrow from ${boxName(target.chart, from)}`,
        items: target.chart.boxes
          .filter((box) => box.id !== from)
          .map((box) => ({
            key: box.id,
            label: `To ${boxName(target.chart, box.id)}`,
            onSelect: () =>
              void insertInDrawing(record, target, as, [from, box.id]),
          })),
      }),
    [insertInDrawing],
  );

  /**
   * The insertions for a record at `at`, the canvas's insertion place when
   * none is given: listed even when they cannot apply now (Design §13.2).
   * A drop on the drawing lists the box first, and a drop on a box an
   * event's arrows from it.
   */
  const insertionsFor = useCallback(
    (
      record: IncidentRecord,
      at: () => CanvasInsertion | null,
      onDrawingFirst = false,
    ): MenuItem[] => {
      const writable = state.current.writable;
      const text = writable && recordCopy(record).markdown !== null;
      const labelled = writable && recordLabel(record) !== null;
      const drawn = labelled && drawing !== null;
      const textItem: MenuItem = {
        key: "text",
        label: "Add as text",
        enabled: text,
        onSelect: () => void insertText(record, at()),
      };
      const boxItem: MenuItem = {
        key: "box",
        label: "Add as box in the drawing",
        enabled: drawn,
        onSelect: () =>
          void insertInDrawing(record, at()?.drawing ?? null, "box"),
      };
      const items = onDrawingFirst ? [boxItem, textItem] : [textItem, boxItem];
      if (record.kind !== "event") return items;
      // With two boxes selected the arrow runs from the first to the second;
      // otherwise from the box dropped on, or the focused box, to one the
      // analyst picks from the others.
      const target = at()?.drawing ?? null;
      const between = drawn && drawing.boxes.length >= 2;
      const from =
        drawn && !between ? (target?.dropBox ?? drawing.focusedBox) : null;
      const fromBox =
        from !== null &&
        target?.chart.boxes.some((box) => box.id !== from) === true
          ? from
          : null;
      const arrow = (
        key: string,
        label: string,
        as: "numbered_arrow" | "labelled_arrow",
      ): MenuItem => ({
        key,
        label,
        enabled: between || fromBox !== null,
        onSelect: (origin) => {
          const now = at()?.drawing ?? null;
          if (between) void insertInDrawing(record, now, as);
          else if (now !== null && fromBox !== null)
            askArrowEnd(record, now, as, fromBox, origin);
        },
      });
      const arrows = [
        arrow(
          "numbered-arrow",
          "Add as numbered arrow in the drawing",
          "numbered_arrow",
        ),
        arrow(
          "labelled-arrow",
          "Add as arrow with its text in the drawing",
          "labelled_arrow",
        ),
      ];
      // The insertion for the spot dropped on comes first.
      return onDrawingFirst && !between && target?.dropBox != null
        ? [...arrows, ...items]
        : [...items, ...arrows];
    },
    [askArrowEnd, drawing, insertInDrawing, insertText],
  );
  const recordInsertions = useCallback(
    (record: IncidentRecord) => insertionsFor(record, () => insertion.current),
    [insertionsFor],
  );
  const onInsertScreenshot = useCallback(
    (recordId: string) => insertImage(recordId, insertion.current),
    [insertImage],
  );

  // A drop on the canvas offers the same insertions at the drop point.
  const [drop, setDrop] = useState<{
    readonly at: { readonly x: number; readonly y: number };
    readonly items: readonly MenuItem[];
  } | null>(null);
  const dropMenu = useContextMenu(
    "Insert",
    drop?.items ?? [],
    reportBuilderTestId("insert-menu"),
  );
  const onDropRecord = useCallback(
    (
      at: { readonly x: number; readonly y: number },
      place: CanvasInsertion,
    ) => {
      const dragged = recordDrag.current;
      recordDrag.current = null;
      if (dragged === null) return;
      const items =
        dragged.kind === "screenshot"
          ? [
              {
                key: "image",
                label: "Add as image",
                enabled: state.current.writable,
                onSelect: () => insertImage(dragged.recordId, place),
              },
            ]
          : insertionsFor(
              dragged.record,
              () => place,
              place.drawing?.at != null,
            );
      setDrop({ at, items });
    },
    [insertImage, insertionsFor],
  );
  const openDropMenu = dropMenu.open;
  // biome-ignore lint/correctness/useExhaustiveDependencies: opens once per drop.
  useEffect(() => {
    if (drop === null) return;
    openDropMenu(drop.at, canvasRef.current);
  }, [drop]);

  const onInsertImage = useCallback(
    () => openDrawer({ kind: "incident", initialKind: "screenshot" }),
    [openDrawer],
  );
  const onReplaceImage = useCallback(
    (id: string) => openDrawer({ kind: "picker", blockId: id }),
    [openDrawer],
  );
  const onPick = useCallback(
    async (recordId: string) => {
      if (!targetImage || latest.current.accessSuspended) return;
      replacement.current?.abort();
      const attempt = new AbortController();
      replacement.current = attempt;
      const target = targetImage.block_id;
      const { slideView, announce } = latest.current;
      const file = await slideView.images.currentFile(recordId, attempt.signal);
      if (attempt.signal.aborted) return;
      replacement.current = null;
      if (file.kind === "withheld") {
        announce(
          `Image not changed. ${withheldImageMessages[file.reason]}`,
          "assertive",
        );
        return;
      }
      if (
        change((document) =>
          setImageEvidence(document, targetImage, recordId, file.sha256),
        ) !== null
      )
        return;
      onSelectBlock(target);
      // The changed image's controls take the drawer.
      setDrawer({ kind: "block" });
      setDrawerFocus((count) => count + 1);
    },
    [change, targetImage, onSelectBlock],
  );

  const undo = useCallback(
    () => showRefusal(state.current.controller?.undo() ?? null),
    [showRefusal],
  );
  const redo = useCallback(
    () => showRefusal(state.current.controller?.redo() ?? null),
    [showRefusal],
  );
  const rename = useCallback(
    (title: string) => {
      const current = state.current.controller;
      return showRefusal(
        current === null ? unavailable : current.rename(title),
      );
    },
    [showRefusal],
  );
  const onKeyDown = (event: KeyboardEvent<HTMLElement>) => {
    if (event.defaultPrevented || !writable || presenting !== null) return;
    if (!(event.ctrlKey || event.metaKey) || event.altKey) return;
    if (isTextField(event.target)) return;
    const key = event.key.toLowerCase();
    if (key === "z") {
      event.preventDefault();
      if (event.shiftKey) redo();
      else undo();
    } else if (key === "y" && !event.shiftKey) {
      event.preventDefault();
      redo();
    }
  };

  /** Keeps one title of a deck renamed on both sides; focus goes to it. */
  const keepTitle = (pick: "mine" | "theirs") => {
    if (showRefusal(controller?.keepTitle(pick) ?? null) !== null) return;
    pendingFocus.current = () => focusTargetOf(focusKey.title);
  };

  const keep = (pick: "mine" | "theirs", slideId: string) => {
    const result =
      pick === "mine"
        ? controller?.keepMine(slideId)
        : controller?.keepTheirs(slideId);
    if (showRefusal(result ?? null) !== null) return;
    pendingFocus.current = () =>
      focusTargetOf(focusKey.slide(slideId)) ??
      rootRef.current?.querySelector<HTMLElement>(
        '.rb-slide-list [aria-current="true"]',
      ) ??
      canvasRef.current;
  };

  const present = () => {
    const current = state.current.selected;
    const count = deck?.document.slides.length ?? 0;
    if (count === 0) return;
    setPresenting(
      current === undefined
        ? 0
        : current.kind === "slide"
          ? current.index
          : Math.min(current.conflict.position, count - 1),
    );
  };
  const leavePresenting = useCallback(() => {
    setPresenting(null);
    pendingFocus.current = () => presentRef.current;
  }, []);
  const slideCount = deck?.document.slides.length ?? 0;
  const presentingShown =
    presenting !== null && snapshot.status === "ready" && slideCount > 0;
  useEffect(() => {
    if (presenting !== null && !presentingShown) setPresenting(null);
  }, [presenting, presentingShown]);
  const announcePolite = useCallback(
    (message: string) => announce(message, "polite"),
    [announce],
  );

  let content: ReactNode;
  if (controller === null || snapshot.status === "loading")
    content = (
      <p
        className="rb-deck-state"
        data-testid={reportBuilderTestId("status")}
        role="status"
      >
        {snapshot.temporary === "read" ? (
          <>
            {temporaryUnavailabilityText()}{" "}
            <Button tone="secondary" onClick={() => controller?.retryNow()}>
              Retry
            </Button>
          </>
        ) : (
          "Loading the deck"
        )}
      </p>
    );
  else if (snapshot.status === "failed")
    content = (
      <DeckState
        action={
          <Button tone="primary" onClick={() => controller.retryNow()}>
            Retry
          </Button>
        }
        onBack={onClose}
      >
        <p className="rb-error" data-testid={reportBuilderTestId("status")}>
          The deck could not be opened.
        </p>
      </DeckState>
    );
  else if (snapshot.status === "missing")
    content = (
      <DeckState onBack={onClose}>
        <p className="rb-muted" data-testid={reportBuilderTestId("status")}>
          This deck is no longer available.
        </p>
      </DeckState>
    );
  else if (snapshot.status === "concealed" || deck === null)
    content = (
      <DeckState onBack={onClose}>
        <p className="rb-muted" data-testid={reportBuilderTestId("status")}>
          Confirming access.
        </p>
      </DeckState>
    );
  else {
    const conflict = selected?.conflict ?? null;
    let canvas: ReactNode = null;
    if (selected !== undefined && conflict !== null)
      canvas = (
        <ConflictView
          context={slideView}
          mine={selected.kind === "slide" ? conflict.mine : selected.mine}
          slideId={selected.slideId}
          theirs={selected.kind === "slide" ? selected.slide : null}
          writable={writable}
          onKeepMine={() => keep("mine", selected.slideId)}
          onKeepTheirs={() => keep("theirs", selected.slideId)}
        />
      );
    else if (shownSlide !== null)
      canvas = (
        <SlideEditor
          change={regionChange}
          selectedBlockId={blockId}
          slide={shownSlide}
          step={step}
          insertionRef={insertion}
          onDrawing={onDrawing}
          toolSlot={toolSlot}
          writable={writable}
          onDropRecord={onDropRecord}
          onEditBlock={onEditBlock}
          onInsertImage={onInsertImage}
          onReport={onReport}
          onSelectBlock={onSelectBlock}
          onStep={onStep}
          changes={recordChanges.blocks}
          onRecordChoice={onRecordChoice}
        />
      );
    else if (entries.length === 0)
      canvas = <p className="rb-muted">This deck has no slides.</p>;
    let drawerContent: ReactNode = null;
    let drawerHeading = "";
    if (blockDrawerShown && shownSlide !== null && selectedBlock !== null) {
      drawerHeading = blockKinds[selectedBlock.kind];
      drawerContent = (
        <BlockDrawer
          blockId={selectedBlock.block_id}
          change={regionChange}
          changes={
            recordChanges.blocks.get(selectedBlock.block_id) ?? noChanges
          }
          onRecordChoice={(recordId, choice) =>
            void onRecordChoice(selectedBlock.block_id, recordId, choice)
          }
          report={
            report !== null && report.slideId === shownSlide.slide_id
              ? report.report
              : null
          }
          slide={shownSlide}
          onReplaceImage={onReplaceImage}
        />
      );
    } else if (pickerShown) {
      drawerHeading = "Screenshots";
      drawerContent = <ScreenshotPicker onPick={onPick} />;
    } else if (incidentShown && drawer?.kind === "incident") {
      drawerHeading = "Incident";
      drawerContent = (
        <IncidentPanel
          initialKind={drawer.initialKind}
          recordInsertions={recordInsertions}
          slideEvents={slideEvents}
          slideId={selectedSlideId}
          writable={writable}
          onDraftMap={draftMap}
          onDragRecord={onDragRecord}
          onInsertScreenshot={onInsertScreenshot}
        />
      );
    } else if (exportShown) {
      drawerHeading = writable ? "Export PDF" : "Past exports";
      drawerContent = (
        <ExportPanel
          deck={deck}
          exportsRevision={snapshot.exportsRevision}
          saveState={saveState}
          writable={writable}
        />
      );
    }
    content = (
      <>
        <div
          aria-atomic="true"
          aria-live="polite"
          className="rb-visually-hidden"
          data-testid={reportBuilderTestId("save-announcement")}
        >
          {saveAnnouncement}
        </div>
        <div className="rb-deck" inert={presentingShown || undefined}>
          <DeckHeader
            canPresent={slideCount > 0}
            canRedo={snapshot.canRedo}
            canUndo={snapshot.canUndo}
            presentRef={presentRef}
            saveState={saveState}
            title={deck.title}
            titleWaiting={snapshot.titleConflict !== null}
            writable={writable}
            onBack={onClose}
            onExports={() => openDrawer({ kind: "export" })}
            onPresent={present}
            onRedo={redo}
            onRename={rename}
            onUndo={undo}
          />
          <div className="rb-deck-notices">
            {snapshot.temporary && (
              <p role="status" className="rb-error">
                {temporaryUnavailabilityText()}{" "}
                <Button tone="secondary" onClick={() => controller.retryNow()}>
                  {snapshot.temporary === "save" ? "Retry save" : "Retry read"}
                </Button>
              </p>
            )}
            {retryRecords && (
              <p role="status" className="rb-error">
                {temporaryUnavailabilityText()}{" "}
                <Button tone="secondary" onClick={retryRecords}>
                  Retry record checks
                </Button>
              </p>
            )}
            {snapshot.problem !== null ? (
              <p
                className="rb-caution"
                data-testid={reportBuilderTestId("save-problem")}
              >
                {snapshot.problem.message}
              </p>
            ) : deck.retired ? (
              <p className="rb-caution">This deck was retired.</p>
            ) : null}
            {snapshot.keptOnlyInPage ? (
              <p className="rb-caution">
                Unsaved work is kept only in this page.
              </p>
            ) : null}
            {snapshot.titleConflict !== null ? (
              <TitleConflictView
                mine={snapshot.titleConflict}
                theirs={deck.title}
                writable={writable}
                onKeepMine={() => keepTitle("mine")}
                onKeepTheirs={() => keepTitle("theirs")}
              />
            ) : null}
          </div>
          <FieldGroup
            aria-label="Slide tools"
            className="rb-ribbon"
            data-testid={reportBuilderTestId("ribbon")}
          >
            {writable ? (
              <FieldGroup aria-label="Slides" className="rb-ribbon-group">
                <Button
                  tone="quiet"
                  data-testid={reportBuilderTestId("slide-add")}
                  {...focusTarget(focusKey.slideAdd)}
                  onClick={actions.add}
                >
                  <Icon id="add_slide" />
                  New slide
                </Button>
                <MenuButton
                  items={slideStarters.map((name) => ({
                    key: name,
                    label: starterLabels[name],
                    onSelect: () => actions.addStarter(name),
                  }))}
                  icon="starter_slide"
                  label="Starter slide"
                  menuLabel="Starter slides"
                  testId={reportBuilderTestId("slide-add-starter")}
                />
                <MenuButton
                  enabled={selected?.kind === "slide"}
                  icon="slide"
                  items={
                    selected?.kind === "slide"
                      ? slideMenuItems(
                          actions,
                          selected.slideId,
                          selected.index,
                          slideCount,
                        )
                      : []
                  }
                  label="Slide"
                  menuLabel="Selected slide"
                  testId={reportBuilderTestId("slide-menu")}
                />
              </FieldGroup>
            ) : null}
            {writable ? (
              <FieldGroup aria-label="Incident" className="rb-ribbon-group">
                <Button
                  tone="quiet"
                  data-testid={reportBuilderTestId("incident-open")}
                  onClick={() =>
                    openDrawer({ kind: "incident", initialKind: "event" })
                  }
                >
                  <Icon id="incident_records" />
                  Incident
                </Button>
              </FieldGroup>
            ) : null}
            <div className="rb-ribbon-tools" ref={setToolSlot} />
            <p
              className={`rb-ribbon-message${refusal === null ? "" : " rb-caution"}`}
              data-testid={reportBuilderTestId("refusal")}
              role="status"
            >
              {refusal ?? ""}
            </p>
          </FieldGroup>
          <div className="rb-deck-body">
            <SlideList
              actions={actions}
              changed={recordChanges.slides}
              entries={entries}
              selectedId={selected?.slideId ?? null}
              total={slideCount}
              writable={writable}
            />
            <section
              ref={canvasRef}
              aria-label="Slide"
              className="rb-deck-canvas"
              tabIndex={-1}
            >
              {canvas}
            </section>
            {drawerContent !== null ? (
              <Drawer
                drawerRef={drawerRef}
                focusRequest={drawerFocus}
                heading={drawerHeading}
                onClose={closeDrawer}
              >
                {drawerContent}
              </Drawer>
            ) : null}
          </div>
        </div>
        {dropMenu.menu}
        {arrowMenu.menu}
        {presentingShown && presenting !== null ? (
          <Presenting
            announce={announcePolite}
            context={slideView}
            slides={deck.document.slides}
            start={Math.min(presenting, slideCount - 1)}
            onLeave={leavePresenting}
          />
        ) : null}
      </>
    );
  }

  return (
    <section
      ref={rootRef}
      aria-label="Deck"
      className="rb-open-deck"
      data-testid={reportBuilderTestId("deck")}
      onKeyDown={onKeyDown}
    >
      <OpenDeckStyles />
      {content}
    </section>
  );
}
