// The slide canvas (design §13.2; tracker BW-6.6, BW-6.10): the slide drawn
// by the slide kit through the live view, scaled to fill the space it has at
// its own proportions, with the title and text blocks edited in place over
// it, rows, columns and blocks laid out by dragging on it or from the ribbon's
// menus, the selected image's crop dragged by handles on its picture, and the
// slide's speaker notes below it. Its tools and refusals show in the open
// deck's ribbon. Viewers see the slide and notes read-only. Why a diagram is
// not drawn shows on its block for every role, over the slide and never in
// it (REQ-RC-111, REQ-RC-141).

import {
  type Block,
  type DiagramBlock,
  deckBlocks,
  editFlowchart,
  type Flowchart,
  type ImageBlock,
  type Slide,
  slideHeight,
  slideStepCount,
  slideWidth,
} from "@cartulary/slide-kit";
import {
  reportBuilderBlockTestId,
  reportBuilderColumnTestId,
  reportBuilderTestId,
} from "@cartulary/ui-contracts";
import {
  type KeyboardEvent,
  type DragEvent as ReactDragEvent,
  useEffect,
  useId,
  useLayoutEffect,
  useMemo,
  useRef,
  useState,
} from "react";
import { createPortal } from "react-dom";
import {
  Button,
  FieldGroup,
  FieldLabel,
  PicturePart,
  TextArea,
  TextField,
} from "../../shared/controls/controls";
import { blockPlaceName } from "../blockNames";
import { useBuilder } from "../builderContext";
import type { RecordChange } from "../deck/recordChecks";
import { recordDragType } from "../drawer/recordInsertion";
import { focusKey, focusTarget } from "../focusTargets";
import type { DeckEdit } from "../model/DeckController";
import {
  addBlock,
  addColumn,
  addRow,
  arrangeAutomatically,
  type BlockPlace,
  deleteBlock,
  deleteColumn,
  deleteRow,
  diagramContent,
  type EditRefusal,
  moveBlock,
  moveColumn,
  moveColumnBoundary,
  moveRow,
  placeBox,
  setBlockDimmed,
  setBlockHeight,
  setBlockStep,
  setBoxesDimmed,
  setDiagram,
  setDiagramSteps,
  setRowHeight,
  setSlideNotes,
  setSlideTitle,
  setTypedText,
  textContent,
} from "../model/deckEdits";
import { sameJSON } from "../model/deckMerge";
import { readTyped, writeTyped } from "../model/slideText";
import {
  createSlideViewController,
  diagramDrawKey,
  type SlideViewController,
  type SlideViewReport,
} from "../view/slideViewController";
import { ChangedMenu, changedName, type RecordChoice } from "./ChangedMenu";
import { type CropTarget, useCanvasDrag } from "./canvasDrag";
import {
  blockAtPoint,
  blockPlace,
  canvasOverlay,
  columnKey,
  cropHandles,
  insertDropPlace,
  measureSlide,
  type Rect,
  type SlideGeometry,
  shownArea,
  titleArea,
} from "./canvasGeometry";
import {
  addPlace,
  type BlockMove,
  blockMovedMessage,
  blockMoveTarget,
  type ColumnPlace,
  columnResize,
  defaultColumn,
  validColumn,
} from "./canvasPlaces";
import { canvasCssText } from "./canvasStyles";
import {
  CanvasTools,
  type ColumnAction,
  type InsertKind,
  type RowAction,
} from "./canvasToolbar";
import { type DrawingLabelling, DrawingOverlay } from "./DrawingOverlay";
import { diagramFaultMessage } from "./diagramFaults";
import {
  type DrawingAction,
  drawingChange,
  partLabel,
  readableFlowchart,
} from "./drawingEdits";
import {
  type DrawingPart,
  drawingFit,
  drawingPartKey,
  slidePointInDrawing,
} from "./drawingGeometry";
import {
  type PickedPart,
  pick,
  pickedBoxes,
  pickedKey,
  pickedTargets,
  revealSteps,
  selectionNow,
  targetSteps,
} from "./drawingSelection";
import { boxName, DrawingTools } from "./drawingTools";
import { useImageGrid } from "./imageGrid";
import { stepBadges } from "./stepBadges";
import {
  commonStep,
  DimToggle,
  StepMenu,
  StepNavigation,
  viewOfStep,
} from "./stepTools";
import { markTypingAcknowledgement } from "./typingAcknowledgement";
import { useImageAdoption } from "./useImageAdoption";
import { useImageParts } from "./useImageParts";

export interface SlideEditorProps {
  readonly slide: Slide;
  /** The reveal step shown, counted from 1. */
  readonly step: number;
  readonly onStep: (step: number) => void;
  /** False for viewers and while the slide awaits a conflict pick. */
  readonly writable: boolean;
  readonly selectedBlockId: string | null;
  readonly onSelectBlock: (blockId: string | null) => void;
  /** Applies an edit to the deck; a refusal carries a message to show. */
  readonly change: (edit: DeckEdit) => EditRefusal | null;
  /** The live view's latest report for this slide. */
  readonly onReport: (report: SlideViewReport) => void;
  /** Opens the screenshot picker to add an image block at a place. */
  readonly onInsertImage: (place: BlockPlace) => void;
  /** Opens the drawer on the selected block's controls. */
  readonly onEditBlock: () => void;
  /** The ribbon's place for the canvas's tools; none shows no tools. */
  readonly toolSlot: HTMLElement | null;
  /** Kept current with where an added block goes now. */
  readonly insertionRef?: { current: CanvasInsertion | null };
  /**
   * The flowchart edited as a drawing and its selected boxes, or null; the
   * Incident panel's insertions follow it.
   */
  readonly onDrawing?: (drawing: DrawingState | null) => void;
  /** Content from the Incident panel was dropped on the slide. */
  readonly onDropRecord?: (
    at: { readonly x: number; readonly y: number },
    insertion: CanvasInsertion,
  ) => void;
  /**
   * The slide's blocks whose copied text changed in the incident since the
   * deck opened, by `block_id` (Report Composition REQ-RC-106).
   */
  readonly changes?: ReadonlyMap<string, readonly RecordChange[]>;
  /** The analyst chose `Update` or `Keep mine` for a block's record. */
  readonly onRecordChoice?: (
    blockId: string,
    recordId: string,
    choice: RecordChoice,
  ) => void;
}

const noChanges: ReadonlyMap<string, readonly RecordChange[]> = new Map();

/** Where content is inserted on the slide, and the block it lands on. */
export interface CanvasInsertion {
  readonly slideId: string;
  readonly place: BlockPlace;
  /** The block a drop fell on; null for the canvas's insertion place. */
  readonly blockId: string | null;
  /** The flowchart edited as a drawing, which can take a box or an arrow. */
  readonly drawing: DrawingInsertion | null;
}

/** The flowchart edited as a drawing, for what can be inserted into it. */
export interface DrawingState {
  readonly blockId: string;
  /** The selected boxes, in the order chosen. */
  readonly boxes: readonly string[];
  /**
   * The flowchart's boxes the selection does not cover, which Copy slide and
   * dim the rest dims; null while nothing is selected.
   */
  readonly unselected: readonly string[] | null;
  /**
   * The focused box, which an arrow inserted with fewer than two boxes
   * selected runs from (Design §13.2); null when no box is focused.
   */
  readonly focusedBox: string | null;
}

/** What an insertion can add to the flowchart being drawn (Design §13.2). */
export interface DrawingInsertion {
  readonly blockId: string;
  /** The flowchart's text as the editor reads it now. */
  readonly chart: Flowchart;
  /** The selected boxes, in the order chosen; an arrow runs first to second. */
  readonly boxes: readonly string[];
  /** The group a box added now joins. */
  readonly group: string | null;
  /** A drop's point on the drawing, in drawing units; null otherwise. */
  readonly at: { readonly x: number; readonly y: number } | null;
  /**
   * The box a drop fell on, which an arrow inserted there runs from when
   * fewer than two boxes are selected; null otherwise.
   */
  readonly dropBox: string | null;
  /** Makes one drawing change; false when nothing changed. */
  readonly apply: (action: DrawingAction) => boolean;
}

/** The diagram a new diagram block starts with, for the analyst to change. */
export const newDiagramText = "flowchart LR\n  A --> B\n";

// Boundary handles are at least this many screen pixels across.
const handleSize = 10;

type Editing =
  | { readonly slideId: string; readonly kind: "title" }
  | { readonly slideId: string; readonly kind: "block"; readonly id: string };

type Focus =
  | { readonly kind: "canvas" }
  | { readonly kind: "column"; readonly key: string }
  | { readonly kind: "block"; readonly id: string }
  | { readonly kind: "drawing" };

export function SlideEditor({
  slide,
  step,
  onStep,
  writable,
  selectedBlockId,
  onSelectBlock,
  change,
  onReport,
  onInsertImage,
  onEditBlock,
  toolSlot,
  insertionRef,
  onDrawing,
  onDropRecord,
  changes = noChanges,
  onRecordChoice,
}: SlideEditorProps) {
  const { slideView, announce } = useBuilder();
  const canvasRef = useRef<HTMLElement>(null);
  const regionRef = useRef<HTMLDivElement>(null);
  const frameRef = useRef<HTMLDivElement>(null);
  const hostRef = useRef<HTMLDivElement>(null);
  const notesRegionRef = useRef<HTMLElement>(null);
  const titleButtonRef = useRef<HTMLButtonElement>(null);
  const titleInputRef = useRef<HTMLInputElement>(null);
  const textEditorRef = useRef<HTMLTextAreaElement>(null);
  const blockButtons = useRef(new Map<string, HTMLButtonElement>());
  const columnButtons = useRef(new Map<string, HTMLButtonElement>());
  const reportRef = useRef(onReport);
  reportRef.current = onReport;
  const shownRef = useRef<Slide | null>(null);
  const pendingAddRef = useRef<{
    readonly slideId: string;
    readonly place: BlockPlace;
    readonly edit: boolean;
  } | null>(null);
  const pendingFocusRef = useRef<Focus | null>(null);
  const notesId = useId();
  const faultId = useId();

  const [view, setView] = useState<SlideViewController | null>(null);
  const [geometry, setGeometry] = useState<SlideGeometry | null>(null);
  const [report, setReport] = useState<SlideViewReport | null>(null);
  // The flowchart edited as a drawing (Design §13.2), while it stays selected.
  const [drawingTarget, setDrawingTarget] = useState<{
    readonly slideId: string;
    readonly blockId: string;
  } | null>(null);
  // The drawing's focused part, which the ribbon's tools act on; a part to
  // focus once it is drawn; and a label being typed in place.
  const [drawingPart, setDrawingPart] = useState<DrawingPart | null>(null);
  const [drawingFocus, setDrawingFocus] = useState<DrawingPart | null>(null);
  const [labelling, setLabelling] = useState<DrawingLabelling | null>(null);
  const [drawingSelection, setDrawingSelection] = useState<
    readonly PickedPart[]
  >([]);
  const [scale, setScale] = useState(0);
  const [editing, setEditing] = useState<Editing | null>(null);
  // What was typed in a text block's box. The box shows it for as long as
  // it means the block's content, and the content's own text otherwise.
  const [typed, setTyped] = useState<{
    readonly id: string;
    readonly text: string;
  } | null>(null);
  const [chosen, setChosen] = useState<
    (ColumnPlace & { readonly slideId: string }) | null
  >(null);
  const [refusal, setRefusal] = useState<{
    readonly slideId: string;
    readonly message: string;
  } | null>(null);

  const slideId = slide.slide_id;

  /** Applies one edit; a refusal leaves the slide and shows its message. */
  const run = (edit: DeckEdit): boolean => {
    const refused = change(edit);
    setRefusal(refused === null ? null : { slideId, message: refused.message });
    return refused === null;
  };
  // A refusal is shown on the slide it was made on.
  const refusalMessage =
    refusal !== null && refusal.slideId === slideId ? refusal.message : null;

  /** Moves a block and announces its new place once (design §14.2). */
  const moveBlockTo = (
    blockId: string,
    before: Slide,
    from: BlockPlace,
    to: BlockPlace,
  ) => {
    if (run((document) => moveBlock(document, blockId, to)))
      announce(blockMovedMessage(before, from, to), "polite");
  };

  const drag = useCanvasDrag({
    enabled: writable,
    geometry,
    scale,
    frame: frameRef,
    onMoveBlock: moveBlockTo,
    onResize: run,
  });

  const steps = slideStepCount(slide);
  const shownStep = Math.min(Math.max(step, 1), steps);
  const drawn = drag.preview ?? slide;

  useLayoutEffect(() => {
    const host = hostRef.current;
    if (!host) return;
    const root = host.shadowRoot ?? host.attachShadow({ mode: "open" });
    const created = createSlideViewController(slideView, root, (report) => {
      const shown = shownRef.current;
      const measured = shown ? measureSlide(root, shown) : null;
      setGeometry(measured);
      setReport(report);
      reportRef.current(report);
    });
    setView(created);
    return () => created.dispose();
  }, [slideView]);

  useLayoutEffect(() => {
    if (!view) return;
    shownRef.current = drawn;
    // The kit counts steps from 0.
    view.show(drawn, shownStep - 1);
  }, [view, drawn, shownStep]);

  useLayoutEffect(() => {
    const region = regionRef.current;
    if (!region) return;
    const fitRegion = () => {
      const width = region.clientWidth / slideWidth;
      const height = region.clientHeight / slideHeight;
      setScale(region.clientHeight > 0 ? Math.min(width, height) : width);
    };
    fitRegion();
    const observer = new ResizeObserver(fitRegion);
    observer.observe(region);
    return () => observer.disconnect();
  }, []);

  const editingNow =
    writable && editing !== null && editing.slideId === slideId
      ? editing
      : null;
  const editingKey =
    editingNow === null
      ? null
      : editingNow.kind === "title"
        ? "title"
        : `block:${editingNow.id}`;
  useEffect(() => {
    if (editingKey === "title") titleInputRef.current?.focus();
    else if (editingKey !== null) textEditorRef.current?.focus();
  }, [editingKey]);

  // A block just added is selected; a text block opens for typing.
  useLayoutEffect(() => {
    const pending = pendingAddRef.current;
    if (pending === null || pending.slideId !== slide.slide_id) return;
    const { row, column, index } = pending.place;
    const block = slide.rows[row]?.columns[column]?.blocks[index];
    if (block === undefined) return;
    pendingAddRef.current = null;
    onSelectBlock(block.block_id);
    if (pending.edit)
      setEditing({
        slideId: slide.slide_id,
        kind: "block",
        id: block.block_id,
      });
  }, [slide, onSelectBlock]);

  // Focus moves on after a delete removes the focused control.
  useEffect(() => {
    const pending = pendingFocusRef.current;
    if (pending === null) return;
    pendingFocusRef.current = null;
    const target =
      pending.kind === "column"
        ? columnButtons.current.get(pending.key)
        : pending.kind === "block"
          ? blockButtons.current.get(pending.id)
          : pending.kind === "drawing"
            ? canvasRef.current?.querySelector<HTMLElement>(".rb-drawing-part")
            : null;
    (target ?? canvasRef.current)?.focus();
  });

  // The controls act on the selected block's column, else on the column the
  // analyst picked on the canvas, else on the first empty column.
  const selectedPlace =
    selectedBlockId === null ? null : blockPlace(slide, selectedBlockId);
  const selected =
    selectedBlockId !== null && selectedPlace !== null
      ? { id: selectedBlockId, place: selectedPlace }
      : null;
  const chosenNow =
    chosen !== null && chosen.slideId === slideId && validColumn(slide, chosen)
      ? { row: chosen.row, column: chosen.column }
      : null;
  const current: ColumnPlace =
    selectedPlace ?? chosenNow ?? defaultColumn(slide);

  // A writer's selected image, as drawn, takes crop handles on its picture
  // once its stored grid is known; the drawer's crop fields are their
  // keyboard path.
  const drawnImage =
    writable && geometry !== null && selectedBlockId !== null
      ? (deckBlocks(geometry.slide).find(
          (block): block is ImageBlock =>
            block.kind === "image" && block.block_id === selectedBlockId,
        ) ?? null)
      : null;
  const { grid, retry: retryGrid } = useImageGrid(drawnImage?.image ?? null);
  const picture =
    drawnImage === null
      ? undefined
      : geometry?.pictures.get(drawnImage.block_id);
  const cropTarget: CropTarget | null =
    drawnImage !== null && grid !== null && picture !== undefined
      ? {
          blockId: drawnImage.block_id,
          crop: drawnImage.image.crop,
          grid,
          picture,
        }
      : null;
  const cropDrag =
    cropTarget !== null && drag.crop?.blockId === cropTarget.blockId
      ? drag.crop
      : null;
  // Its marks and covers: the deck's now, placed on the picture as drawn.
  const liveImage =
    cropTarget === null
      ? null
      : (deckBlocks(slide).find(
          (block): block is ImageBlock =>
            block.kind === "image" && block.block_id === cropTarget.blockId,
        ) ?? null);
  const shownPart =
    cropTarget === null ? null : shownArea(cropTarget.crop, cropTarget.grid);
  // A writer's selected image block: its ribbon tools stay listed while its
  // picture loads or is withheld, unavailable (Design §13.2).
  const selectedImage =
    writable && selectedBlockId !== null
      ? (deckBlocks(slide).find(
          (block): block is ImageBlock =>
            block.kind === "image" && block.block_id === selectedBlockId,
        ) ?? null)
      : null;
  const imageParts = useImageParts({
    selected: selectedImage?.image ?? null,
    target:
      cropTarget !== null && liveImage !== null && shownPart !== null
        ? {
            blockId: cropTarget.blockId,
            body: liveImage.image,
            at: {
              grid: cropTarget.grid,
              shown: shownPart,
              picture: cropTarget.picture,
            },
          }
        : null,
    slide,
    scale,
    frame: frameRef,
    shownStep,
    run,
    announce,
    onShowStep: onStep,
    onLeave: (id) => {
      pendingFocusRef.current = { kind: "block", id };
    },
  });
  // Drawing editing is offered for a diagram whose drawing on the slide is of
  // its current content and has places, which the kit gives for flowcharts.
  const selectedDiagram =
    selectedBlockId === null
      ? null
      : (deckBlocks(slide).find(
          (block): block is DiagramBlock =>
            block.kind === "diagram" && block.block_id === selectedBlockId,
        ) ?? null);
  // The selected diagram's text read as a flowchart; null when the editor
  // cannot read all of it, which keeps the diagram to the drawer's text.
  const selectedMermaid = selectedDiagram?.diagram.mermaid ?? null;
  const chart = useMemo(
    () =>
      selectedMermaid === null ? null : readableFlowchart(selectedMermaid),
    [selectedMermaid],
  );
  // The drawing on the slide of the diagram's current content, with the
  // frame's finding of whether the editor reads its text exactly as Mermaid
  // did; drawing editing is offered only then (REQ-RC-141).
  const drawnNow = (block: DiagramBlock) => {
    const state = report?.diagrams.get(block.block_id);
    return state?.fault === null &&
      state.places != null &&
      state.drawnKey === diagramDrawKey(block.diagram)
      ? state
      : null;
  };
  const drawingAvailable = (block: DiagramBlock) =>
    chart !== null && drawnNow(block)?.misreadLine === null;
  // Pending layout is normal during consecutive edits. A settled fault
  // ends the session even when the slide retains its last good picture.
  const drawingFault =
    selectedDiagram !== null &&
    report?.diagrams.get(selectedDiagram.block_id)?.fault != null;
  const drawingNow =
    writable &&
    selectedDiagram !== null &&
    chart !== null &&
    !drawingFault &&
    drawingTarget?.slideId === slideId &&
    drawingTarget.blockId === selectedDiagram.block_id
      ? selectedDiagram
      : null;
  // Selecting another block or slide leaves drawing editing, and so does
  // text the editor cannot read in full or reads otherwise than Mermaid.
  const drawingTargetGone =
    drawingTarget !== null &&
    (drawingFault ||
      drawingTarget.slideId !== slideId ||
      drawingTarget.blockId !== selectedBlockId ||
      chart === null ||
      (selectedDiagram !== null &&
        (drawnNow(selectedDiagram)?.misreadLine ?? null) !== null));
  useEffect(() => {
    if (!drawingTargetGone) return;
    setDrawingTarget(null);
    setDrawingPart(null);
    setDrawingFocus(null);
    setLabelling(null);
    setDrawingSelection([]);
  }, [drawingTargetGone]);
  const startDrawing = (blockId: string) => {
    setDrawingTarget({ slideId, blockId });
    setDrawingPart(null);
    setDrawingFocus(null);
    setLabelling(null);
    setDrawingSelection([]);
    pendingFocusRef.current = { kind: "drawing" };
  };
  const leaveDrawing = () => {
    if (drawingNow !== null)
      pendingFocusRef.current = { kind: "block", id: drawingNow.block_id };
    setDrawingTarget(null);
    setDrawingPart(null);
    setDrawingFocus(null);
    setLabelling(null);
    setDrawingSelection([]);
  };
  const drawingEdit = (edit: DeckEdit, message: string) => {
    if (run(edit)) announce(message, "polite");
  };
  /** A replaced screenshot's file now, while its block is withheld for it. */
  const newFile = (id: string) => {
    const image = report?.images.get(id);
    return image?.state === "withheld" && image.reason === "file_changed"
      ? image.fileSha256
      : null;
  };
  // The selected block's changed records, in the ribbon (Design §13.2).
  const ribbonBlock = drawingNow?.block_id ?? selected?.id ?? null;
  const ribbonChanges =
    ribbonBlock === null ? undefined : changes.get(ribbonBlock);
  const changedTools =
    writable &&
    onRecordChoice &&
    ribbonBlock !== null &&
    ribbonChanges !== undefined ? (
      <FieldGroup aria-label={changedName} className="rb-ribbon-group">
        <ChangedMenu
          changes={ribbonChanges}
          onChoose={(recordId, choice) =>
            onRecordChoice(ribbonBlock, recordId, choice)
          }
          onCompare={onEditBlock}
          testId={reportBuilderTestId("changed-menu")}
        />
      </FieldGroup>
    ) : null;
  const adopt = useImageAdoption(run);
  const takeNewFile = async (id: string) => {
    const file = newFile(id);
    const block = deckBlocks(slide).find((item) => item.block_id === id);
    if (file !== null && block?.kind === "image" && (await adopt(block, file)))
      pendingFocusRef.current = { kind: "block", id };
  };
  /**
   * One drawing action as one change: new text, its placements, sources and
   * focus. False when nothing changed.
   */
  const drawingAction = (action: DrawingAction): boolean => {
    if (drawingNow === null) return false;
    const { block_id: id, diagram, sources } = drawingNow;
    const change = drawingChange(
      { mermaid: diagram.mermaid, positions: diagram.positions, sources },
      action,
    );
    if (!change.ok) {
      setRefusal({ slideId, message: change.message });
      announce(change.message, "polite");
      return false;
    }
    if (
      !run((document) =>
        setDiagram(
          document,
          id,
          change.mermaid,
          change.positions,
          change.sources,
        ),
      )
    )
      return false;
    announce(change.message, "polite");
    const after = readableFlowchart(change.mermaid);
    setDrawingPart(change.focus);
    if (change.label && change.focus !== null && after !== null) {
      setDrawingFocus(null);
      setLabelling({
        part: change.focus,
        text: partLabel(after, change.focus) ?? "",
      });
    } else setDrawingFocus(change.focus);
    return true;
  };
  const startLabel = (part: DrawingPart) => {
    if (chart === null) return;
    setDrawingPart(part);
    setLabelling({ part, text: partLabel(chart, part) ?? "" });
  };
  // Enter, Escape or leaving the field keeps the text typed (§8.5 row 12).
  const endLabel = () => {
    if (labelling === null) return;
    const { part, text } = labelling;
    setLabelling(null);
    setDrawingFocus(part);
    if (chart !== null && text !== (partLabel(chart, part) ?? ""))
      drawingAction({ kind: "label", part, text });
  };
  // The selection keeps only parts the text still holds.
  const picked = chart === null ? [] : selectionNow(chart, drawingSelection);
  const selectedBoxes = pickedBoxes(picked);
  const selectedParts = new Set(picked.map(pickedKey));
  const selectPart = (part: DrawingPart, add: boolean) => {
    if (chart !== null)
      setDrawingSelection((current) => pick(chart, current, part, add));
  };
  // Step and Dim act on the selection, or on the focused part without one.
  const acting =
    picked.length > 0 || chart === null || drawingPart === null
      ? picked
      : pick(chart, [], drawingPart, false);
  const targets =
    chart === null ? { boxes: [], arrows: [] } : pickedTargets(chart, acting);
  const drawingStep =
    chart === null || drawingNow === null
      ? null
      : commonStep(targetSteps(chart, drawingNow.diagram, targets));
  const dimmedNow = new Set(drawingNow?.diagram.dimmed_boxes ?? []);
  const targetsDimmed =
    targets.boxes.length > 0 &&
    targets.boxes.every((box) => dimmedNow.has(box));
  /** Shows the targets from `step` on, naming arrows that have no ID. */
  const stepDrawing = (step: number) => {
    if (drawingNow === null || chart === null) return;
    const id = drawingNow.block_id;
    const unnamed = targets.arrows.filter(
      (index) => chart.arrows[index]?.id === null,
    );
    let mermaid = drawingNow.diagram.mermaid;
    let named = chart;
    if (unnamed.length > 0) {
      mermaid = editFlowchart(chart, { kind: "name_arrows", arrows: unnamed });
      const reread = readableFlowchart(mermaid);
      if (reread === null) return;
      named = reread;
    }
    const arrows = targets.arrows.flatMap(
      (index) => named.arrows[index]?.id ?? [],
    );
    const shown = step === 0 ? "always shown" : `shown from step ${step}`;
    if (
      run((document) =>
        setDiagramSteps(
          document,
          id,
          mermaid,
          { boxes: targets.boxes, arrows },
          step,
        ),
      )
    ) {
      announce(`Selection ${shown}`, "polite");
      if (step > 0) onStep(viewOfStep(step));
    }
  };
  const dimDrawing = () => {
    if (drawingNow === null || targets.boxes.length === 0) return;
    const id = drawingNow.block_id;
    const dimmed = !targetsDimmed;
    drawingEdit(
      (document) => setBoxesDimmed(document, id, targets.boxes, dimmed),
      dimmed ? "Boxes dimmed" : "Boxes no longer dimmed",
    );
  };
  // The group a box added now joins: the focused group, or the box's own.
  const drawingGroup =
    drawingPart?.kind === "group"
      ? drawingPart.id
      : drawingPart?.kind === "box"
        ? (chart?.boxes.find((box) => box.id === drawingPart.id)?.group ?? null)
        : null;
  const focusPart = (part: DrawingPart) => {
    setDrawingPart(part);
    if (
      drawingFocus !== null &&
      drawingPartKey(drawingFocus) === drawingPartKey(part)
    )
      setDrawingFocus(null);
  };

  const choose = (place: ColumnPlace) => setChosen({ slideId, ...place });
  // After a row or column change with no block selected, the controls follow.
  const follow = (place: ColumnPlace) => {
    if (selected === null) choose(place);
  };

  const insertPlace = addPlace(slide, selectedPlace, current);
  const drawnBlockId = drawingNow?.block_id ?? null;
  const focusedBox =
    drawingNow !== null &&
    drawingPart?.kind === "box" &&
    chart?.boxes.some((box) => box.id === drawingPart.id) === true
      ? drawingPart.id
      : null;
  const selectionKey = selectedBoxes.join("\n");
  const covered = new Set(
    chart === null ? [] : pickedTargets(chart, picked).boxes,
  );
  const unselectedKey =
    picked.length === 0 || chart === null
      ? null
      : chart.boxes
          .flatMap((box) => (covered.has(box.id) ? [] : [box.id]))
          .join("\n");
  useEffect(() => {
    if (onDrawing === undefined) return;
    onDrawing(
      drawnBlockId === null
        ? null
        : {
            blockId: drawnBlockId,
            boxes: selectionKey === "" ? [] : selectionKey.split("\n"),
            unselected:
              unselectedKey === null
                ? null
                : unselectedKey === ""
                  ? []
                  : unselectedKey.split("\n"),
            focusedBox,
          },
    );
  }, [onDrawing, drawnBlockId, selectionKey, unselectedKey, focusedBox]);
  useEffect(() => () => onDrawing?.(null), [onDrawing]);
  const drawingInsertion = (
    at: DrawingInsertion["at"],
    dropBox: string | null = null,
  ): DrawingInsertion | null =>
    drawingNow === null || chart === null
      ? null
      : {
          blockId: drawingNow.block_id,
          chart,
          boxes: selectedBoxes,
          group: drawingGroup,
          at,
          dropBox,
          apply: drawingAction,
        };
  useLayoutEffect(() => {
    if (!insertionRef) return;
    insertionRef.current = {
      slideId,
      place: insertPlace,
      blockId: null,
      drawing: drawingInsertion(null),
    };
    return () => {
      insertionRef.current = null;
    };
  });

  // A drop from the Incident panel offers its insertions at the drop point.
  const acceptsRecord = (event: ReactDragEvent) =>
    writable &&
    onDropRecord !== undefined &&
    event.dataTransfer.types.includes(recordDragType);
  const onRecordDragOver = (event: ReactDragEvent) => {
    if (!acceptsRecord(event)) return;
    event.preventDefault();
    event.dataTransfer.dropEffect = "copy";
  };
  const onRecordDrop = (event: ReactDragEvent) => {
    if (!acceptsRecord(event)) return;
    event.preventDefault();
    const box = frameRef.current?.getBoundingClientRect();
    const by = scale > 0 ? scale : 1;
    const point = {
      x: (event.clientX - (box?.left ?? 0)) / by,
      y: (event.clientY - (box?.top ?? 0)) / by,
    };
    const shown = geometry !== null && geometry.slide === slide;
    const blockId = shown ? blockAtPoint(geometry, point) : null;
    // A drop on the drawing being edited places a new box there; one on a
    // box can run an arrow from it.
    const onDrawing =
      fit !== null && drawingNow !== null && blockId === drawingNow.block_id;
    const inDrawing = onDrawing ? slidePointInDrawing(fit, point) : null;
    const dropBox =
      inDrawing === null || chart === null
        ? null
        : (drawingPlaces?.boxes.find(
            ({ id, rect }) =>
              chart.boxes.some((box) => box.id === id) &&
              inDrawing.x >= rect.x &&
              inDrawing.x <= rect.x + rect.width &&
              inDrawing.y >= rect.y &&
              inDrawing.y <= rect.y + rect.height,
          )?.id ?? null);
    onDropRecord?.(
      { x: event.clientX, y: event.clientY },
      {
        slideId,
        place: (shown ? insertDropPlace(geometry, point) : null) ?? insertPlace,
        blockId,
        drawing: drawingInsertion(inDrawing, dropBox),
      },
    );
  };

  const addContent = (kind: InsertKind) => {
    const place = insertPlace;
    if (kind === "image") {
      onInsertImage(place);
      return;
    }
    const content =
      kind === "text" ? textContent() : diagramContent(newDiagramText);
    pendingAddRef.current = { slideId, place, edit: kind === "text" };
    if (
      !run((document, ids) => addBlock(document, slideId, place, content, ids))
    )
      pendingAddRef.current = null;
  };

  const rowAction = (action: RowAction) => {
    const { row } = current;
    switch (action) {
      case "add":
        if (run((document) => addRow(document, slideId, row + 1)))
          follow({ row: row + 1, column: 0 });
        return;
      case "delete":
        if (!run((document) => deleteRow(document, slideId, row))) return;
        if (selected?.place.row === row) onSelectBlock(null);
        choose({
          row: Math.max(0, Math.min(row, slide.rows.length - 2)),
          column: 0,
        });
        pendingFocusRef.current = { kind: "canvas" };
        return;
      case "move-earlier":
      case "move-later": {
        const to = action === "move-earlier" ? row - 1 : row + 1;
        if (run((document) => moveRow(document, slideId, row, to)))
          follow({ row: to, column: current.column });
        return;
      }
    }
  };

  const columnAction = (action: ColumnAction) => {
    const { row, column } = current;
    switch (action) {
      case "add":
        if (run((document) => addColumn(document, slideId, row, column + 1)))
          follow({ row, column: column + 1 });
        return;
      case "delete": {
        if (!run((document) => deleteColumn(document, slideId, row, column)))
          return;
        if (selected?.place.row === row && selected.place.column === column)
          onSelectBlock(null);
        const count = slide.rows[row]?.columns.length ?? 1;
        choose({ row, column: Math.max(0, Math.min(column, count - 2)) });
        pendingFocusRef.current = { kind: "canvas" };
        return;
      }
      case "move-earlier":
      case "move-later": {
        const to = action === "move-earlier" ? column - 1 : column + 1;
        if (run((document) => moveColumn(document, slideId, row, column, to)))
          follow({ row, column: to });
        return;
      }
      case "grow":
      case "shrink": {
        const resize = columnResize(slide, current, action === "grow" ? 1 : -1);
        if (resize !== null)
          run((document) =>
            moveColumnBoundary(
              document,
              slideId,
              row,
              resize.boundary,
              resize.delta,
            ),
          );
        return;
      }
    }
  };

  const blockAction = (action: BlockMove | "delete") => {
    if (selected === null) return;
    const { id, place } = selected;
    if (action === "delete") {
      if (!run((document) => deleteBlock(document, id))) return;
      onSelectBlock(null);
      choose({ row: place.row, column: place.column });
      pendingFocusRef.current = {
        kind: "column",
        key: columnKey(place.row, place.column),
      };
      return;
    }
    const to = blockMoveTarget(slide, place, action);
    if (to !== null) moveBlockTo(id, slide, place, to);
  };

  /**
   * Selects a block; a text block opens for typing in place, and a diagram or
   * image chosen again opens its controls in the drawer.
   */
  const activateBlock = (block: Block, place: BlockPlace) => {
    const again = block.block_id === selectedBlockId;
    onSelectBlock(block.block_id);
    choose({ row: place.row, column: place.column });
    if (!writable) return;
    if (block.kind === "text")
      setEditing({ slideId, kind: "block", id: block.block_id });
    else if (again && block.kind === "diagram" && drawingAvailable(block))
      startDrawing(block.block_id);
    else if (again) onEditBlock();
  };

  /** Leaves an in-place editor, keeping its text (design §8.5 row 12). */
  const leaveEditor = (event: KeyboardEvent, target: HTMLElement | null) => {
    if (event.key !== "Escape" || event.nativeEvent.isComposing) return;
    event.preventDefault();
    event.stopPropagation();
    target?.focus();
    setEditing(null);
  };

  const box = (rect: Rect) => ({
    left: rect.x * scale,
    top: rect.y * scale,
    width: rect.width * scale,
    height: rect.height * scale,
  });

  // Where the kit drew each block, for every role; writers get the controls.
  const layout =
    geometry === null
      ? null
      : canvasOverlay(geometry, handleSize / (scale || 1));
  const overlay = writable ? layout : null;
  // Why each diagram on the slide is not drawn, on its block.
  const faults =
    layout === null
      ? []
      : layout.blocks.flatMap(({ block, rect }) => {
          const fault =
            block.kind === "diagram"
              ? (report?.diagrams.get(block.block_id)?.fault ?? null)
              : null;
          return fault === null
            ? []
            : [
                {
                  id: block.block_id,
                  rect,
                  message: diagramFaultMessage(fault),
                },
              ];
        });
  const faultOf = (id: string) => faults.find((fault) => fault.id === id);
  const title = geometry === null ? null : titleArea(geometry);
  const drawingPlaces =
    drawingNow === null
      ? null
      : (report?.diagrams.get(drawingNow.block_id)?.places ?? null);
  const drawingRect =
    drawingNow === null
      ? undefined
      : overlay?.blocks.find(
          (item) => item.block.block_id === drawingNow.block_id,
        )?.rect;
  const fit =
    drawingPlaces === null || drawingRect === undefined
      ? null
      : drawingFit(drawingRect, drawingPlaces.view);
  // A part's name: its label as the drawing shows it, or its ID, and the
  // step it appears on when it has one.
  const drawingSteps =
    drawingNow === null
      ? new Map<string, number>()
      : revealSteps(drawingNow.diagram);
  const fromStep = (name: string | null) => {
    const step = name === null ? undefined : drawingSteps.get(name);
    return step === undefined ? "" : `, from step ${step}`;
  };
  const partName = (part: DrawingPart) => {
    if (part.kind === "box")
      return `Box ${chart === null ? part.id : boxName(chart, part.id)}${fromStep(part.id)}`;
    if (part.kind === "group") {
      const title = chart === null ? "" : (partLabel(chart, part) ?? "");
      return `Group ${title.trim() === "" ? part.id : title}`;
    }
    const arrow =
      chart?.arrows.find((item) => item.index === part.index) ??
      drawingPlaces?.arrows.find((item) => item.index === part.index);
    if (arrow === undefined) return "Arrow";
    const end = (id: string) => (chart === null ? id : boxName(chart, id));
    const label =
      chart === null
        ? ""
        : (partLabel(chart, part) ?? "").replaceAll("\n", " ");
    const named = chart?.arrows[part.index]?.id ?? null;
    return `Arrow from ${end(arrow.from)} to ${end(arrow.to)}${
      label.trim() === "" ? "" : `, ${label}`
    }${fromStep(named)}`;
  };
  // A step number sits this many screen pixels inside a block's corner.
  const badges =
    overlay === null
      ? []
      : stepBadges(
          overlay.blocks,
          (id) => report?.diagrams.get(id)?.places ?? null,
          12 / (scale || 1),
        );
  const editedPlace =
    editingNow?.kind === "block" ? blockPlace(slide, editingNow.id) : null;
  const editedBlock =
    editedPlace === null
      ? undefined
      : slide.rows[editedPlace.row]?.columns[editedPlace.column]?.blocks[
          editedPlace.index
        ];
  const editedText =
    editedBlock?.kind !== "text"
      ? ""
      : typed !== null &&
          typed.id === editedBlock.block_id &&
          sameJSON(readTyped(typed.text), editedBlock.text.content)
        ? typed.text
        : writeTyped(editedBlock.text.content);

  return (
    <section
      aria-label="Slide canvas"
      className="rb-canvas"
      data-testid={reportBuilderTestId("canvas")}
      ref={canvasRef}
      tabIndex={-1}
    >
      <style>{canvasCssText}</style>
      {/* biome-ignore lint/a11y/noStaticElementInteractions: each Incident panel result's Insert menu is the drop's keyboard path. */}
      <div
        className="rb-canvas-stage"
        ref={regionRef}
        onDragOver={onRecordDragOver}
        onDrop={onRecordDrop}
      >
        <div
          className="rb-canvas-frame"
          ref={frameRef}
          style={{ width: slideWidth * scale, height: slideHeight * scale }}
        >
          <div
            className="rb-canvas-host"
            data-testid={reportBuilderTestId("canvas-slide")}
            ref={hostRef}
            style={{
              width: slideWidth,
              height: slideHeight,
              transform: `scale(${scale})`,
            }}
          />
          {overlay !== null && title !== null ? (
            <div className="rb-canvas-overlay">
              <PicturePart
                kind="region"
                aria-label={
                  slide.title === ""
                    ? "Slide title"
                    : `Slide title: ${slide.title}`
                }
                className="rb-canvas-title"
                onClick={() => setEditing({ slideId, kind: "title" })}
                ref={titleButtonRef}
                style={box(title)}
              >
                {slide.title === "" ? (
                  <span
                    aria-hidden="true"
                    className="rb-canvas-title-placeholder"
                  >
                    Slide title
                  </span>
                ) : null}
              </PicturePart>
              {editingNow?.kind === "title" ? (
                <TextField
                  aria-label="Slide title"
                  box="content"
                  className="rb-canvas-title-input"
                  data-testid={reportBuilderTestId("slide-title-input")}
                  onBlur={() => setEditing(null)}
                  onChange={(event) => {
                    const value = event.target.value;
                    run((document) => setSlideTitle(document, slideId, value));
                  }}
                  onKeyDown={(event) =>
                    leaveEditor(event, titleButtonRef.current)
                  }
                  ref={titleInputRef}
                  style={box(title)}
                  value={slide.title}
                />
              ) : null}
              {overlay.columns.map((item) => (
                <PicturePart
                  kind="region"
                  aria-label={`Column ${item.column + 1} of row ${item.row + 1}`}
                  aria-pressed={
                    selected === null &&
                    chosenNow?.row === item.row &&
                    chosenNow.column === item.column
                  }
                  className="rb-canvas-column"
                  data-testid={reportBuilderColumnTestId(
                    slideId,
                    item.row + 1,
                    item.column + 1,
                  )}
                  key={item.key}
                  onClick={() => {
                    onSelectBlock(null);
                    choose({ row: item.row, column: item.column });
                  }}
                  ref={(element) => {
                    if (element) columnButtons.current.set(item.key, element);
                    else columnButtons.current.delete(item.key);
                  }}
                  style={box(item.rect)}
                />
              ))}
              {overlay.blocks.map(({ block, rect, place }) => {
                const id = block.block_id;
                const imageState = report?.images.get(id);
                const isSelected = selected?.id === id;
                return (
                  <div
                    className="rb-canvas-block"
                    data-dragging={drag.drop?.blockId === id ? "" : undefined}
                    data-selected={isSelected ? "" : undefined}
                    data-testid={reportBuilderBlockTestId(id)}
                    key={id}
                    style={box(rect)}
                  >
                    <PicturePart
                      kind="region"
                      aria-describedby={
                        faultOf(id) === undefined
                          ? undefined
                          : `${faultId}-${id}`
                      }
                      aria-label={`${blockPlaceName(block.kind, place)}${
                        block.step > 0 ? `, from step ${block.step}` : ""
                      }${block.dimmed ? ", dimmed" : ""}`}
                      aria-pressed={isSelected}
                      className="rb-canvas-block-select"
                      data-testid={reportBuilderBlockTestId(id, "select")}
                      {...focusTarget(focusKey.block(id))}
                      onClick={(event) => {
                        if (drag.clicks(event)) activateBlock(block, place);
                      }}
                      onPointerCancel={drag.cancel}
                      onPointerDown={(event) => drag.startBlock(event, id)}
                      onPointerMove={drag.move}
                      onPointerUp={drag.end}
                      ref={(element) => {
                        if (element) blockButtons.current.set(id, element);
                        else blockButtons.current.delete(id);
                      }}
                    />
                    {onRecordChoice && changes.has(id) ? (
                      <span className="rb-changed-corner">
                        <ChangedMenu
                          changes={changes.get(id) ?? []}
                          marker
                          onChoose={(recordId, choice) =>
                            onRecordChoice(id, recordId, choice)
                          }
                          onCompare={() => {
                            onSelectBlock(id);
                            onEditBlock();
                          }}
                          testId={reportBuilderBlockTestId(id, "changed")}
                        />
                      </span>
                    ) : null}
                    {block.kind === "image" &&
                    imageState?.state === "withheld" &&
                    imageState.reason === "temporary" ? (
                      <Button
                        tone="secondary"
                        className="rb-use-new-file"
                        onClick={() =>
                          slideView.images.forget(
                            new Set([block.image.evidence_record_id]),
                          )
                        }
                      >
                        Retry image
                      </Button>
                    ) : null}
                    {drawnImage?.block_id === id &&
                    retryGrid &&
                    imageState?.state !== "withheld" ? (
                      <Button
                        tone="secondary"
                        className="rb-use-new-file"
                        onClick={retryGrid}
                      >
                        Grid temporarily unavailable. Retry crop controls
                      </Button>
                    ) : null}
                    {newFile(id) !== null ? (
                      <Button
                        tone="secondary"
                        className="rb-use-new-file"
                        data-testid={reportBuilderBlockTestId(
                          id,
                          "use-new-file",
                        )}
                        onClick={() => takeNewFile(id)}
                      >
                        Use the new file
                      </Button>
                    ) : null}
                    {editedBlock?.block_id === id &&
                    editedBlock.kind === "text" ? (
                      <TextArea
                        aria-label="Text"
                        box="content"
                        className="rb-canvas-text-editor"
                        data-testid={reportBuilderTestId("canvas-text-editor")}
                        onBlur={() => {
                          setEditing(null);
                          setTyped(null);
                        }}
                        onChange={(event) => {
                          markTypingAcknowledgement(
                            event.nativeEvent,
                            event.currentTarget,
                            editedText,
                          );
                          const value = event.target.value;
                          setTyped({ id, text: value });
                          // Typing that means the same content, such as a
                          // line break at the end, changes nothing stored.
                          if (
                            !sameJSON(
                              readTyped(value),
                              editedBlock.text.content,
                            )
                          )
                            run((document) =>
                              setTypedText(document, id, value),
                            );
                        }}
                        onKeyDown={(event) =>
                          leaveEditor(
                            event,
                            blockButtons.current.get(id) ?? null,
                          )
                        }
                        ref={textEditorRef}
                        value={editedText}
                      />
                    ) : null}
                  </div>
                );
              })}
              {overlay.columnBoundaries.map((item) => (
                <div
                  aria-hidden="true"
                  className="rb-canvas-boundary rb-canvas-boundary--column"
                  data-active={
                    drag.activeBoundary === item.key ? "" : undefined
                  }
                  key={item.key}
                  onPointerCancel={drag.cancel}
                  onPointerDown={(event) =>
                    drag.startColumnBoundary(
                      event,
                      item.key,
                      item.row,
                      item.boundary,
                    )
                  }
                  onPointerMove={drag.move}
                  onPointerUp={drag.end}
                  style={box(item.rect)}
                />
              ))}
              {overlay.rowBoundaries.map((item) => (
                <div
                  aria-hidden="true"
                  className="rb-canvas-boundary rb-canvas-boundary--row"
                  data-active={
                    drag.activeBoundary === item.key ? "" : undefined
                  }
                  key={item.key}
                  onPointerCancel={drag.cancel}
                  onPointerDown={(event) =>
                    drag.startRowBoundary(event, item.key, item.boundary)
                  }
                  onPointerMove={drag.move}
                  onPointerUp={drag.end}
                  style={box(item.rect)}
                />
              ))}
              {cropTarget !== null ? (
                <div
                  aria-hidden="true"
                  className="rb-canvas-crop"
                  data-active={cropDrag === null ? undefined : ""}
                  data-testid={reportBuilderBlockTestId(
                    cropTarget.blockId,
                    "crop",
                  )}
                  style={box(cropDrag?.rect ?? cropTarget.picture)}
                >
                  {cropHandles.map((handle) => (
                    <div
                      className="rb-canvas-crop-handle"
                      data-crop-handle={handle}
                      key={handle}
                      onPointerCancel={drag.cancel}
                      onPointerDown={(event) =>
                        drag.startCrop(event, cropTarget, handle)
                      }
                      onPointerMove={drag.move}
                      onPointerUp={drag.end}
                    />
                  ))}
                </div>
              ) : null}
              {imageParts.overlay}
              {drawingNow !== null && drawingPlaces !== null && fit !== null ? (
                <DrawingOverlay
                  blockId={drawingNow.block_id}
                  fit={fit}
                  frame={frameRef}
                  focusRequest={drawingFocus}
                  labelling={labelling}
                  onSelectPart={selectPart}
                  selected={selectedParts}
                  name={partName}
                  onConnect={(from, to) =>
                    drawingAction({
                      kind: "connect",
                      from,
                      to,
                      label: "",
                      copied: [],
                    })
                  }
                  onEndLabel={endLabel}
                  onFocusPart={focusPart}
                  onLabelText={(text) =>
                    setLabelling((current) =>
                      current === null ? null : { ...current, text },
                    )
                  }
                  onLeave={leaveDrawing}
                  onStartLabel={startLabel}
                  onMoveBox={(position) => {
                    const id = drawingNow.block_id;
                    drawingEdit(
                      (document) =>
                        placeBox(
                          document,
                          id,
                          position.box,
                          position.x,
                          position.y,
                        ),
                      "Box moved",
                    );
                  }}
                  places={drawingPlaces}
                  positions={drawingNow.diagram.positions}
                  scale={scale}
                />
              ) : null}
              {badges.map((badge) => (
                <span
                  aria-hidden="true"
                  className="rb-step-badge"
                  data-testid={badge.testId}
                  key={badge.key}
                  style={{ left: badge.at.x * scale, top: badge.at.y * scale }}
                >
                  {badge.step}
                </span>
              ))}
              {drag.drop?.line ? (
                <div
                  aria-hidden="true"
                  className="rb-canvas-drop"
                  style={{
                    left: drag.drop.line.x * scale,
                    top: drag.drop.line.y * scale - 1,
                    width: drag.drop.line.width * scale,
                  }}
                />
              ) : null}
            </div>
          ) : null}
          {faults.length > 0 ? (
            <div className="rb-canvas-faults">
              {faults.map((fault) => (
                <div
                  className="rb-canvas-fault"
                  key={fault.id}
                  style={box(fault.rect)}
                >
                  <p
                    className="rb-canvas-fault-text"
                    id={`${faultId}-${fault.id}`}
                  >
                    {fault.message}
                  </p>
                </div>
              ))}
            </div>
          ) : null}
        </div>
      </div>
      {toolSlot === null
        ? null
        : createPortal(
            <>
              {drawingNow !== null && chart !== null ? (
                <DrawingTools
                  chart={chart}
                  onAction={drawingAction}
                  onLabel={startLabel}
                  part={drawingPart}
                  selectedBoxes={selectedBoxes}
                  onArrange={() => {
                    const id = drawingNow.block_id;
                    drawingEdit(
                      (document) => arrangeAutomatically(document, id),
                      "Boxes arranged automatically",
                    );
                  }}
                  onDone={leaveDrawing}
                  placed={drawingNow.diagram.positions.length > 0}
                >
                  <FieldGroup
                    aria-label="Steps and dimming"
                    className="rb-ribbon-group"
                  >
                    <StepMenu
                      current={drawingStep}
                      enabled={targets.boxes.length + targets.arrows.length > 0}
                      onChoose={stepDrawing}
                      slide={slide}
                      subject="the selected boxes and arrows"
                      testId={reportBuilderTestId("drawing-step")}
                    />
                    <DimToggle
                      enabled={targets.boxes.length > 0}
                      onToggle={dimDrawing}
                      pressed={targetsDimmed}
                      testId={reportBuilderTestId("drawing-dim")}
                    />
                  </FieldGroup>
                  {changedTools}
                  <StepNavigation
                    onStep={onStep}
                    shownStep={shownStep}
                    steps={steps}
                  />
                </DrawingTools>
              ) : (
                <CanvasTools
                  block={selected}
                  column={current}
                  onBlock={blockAction}
                  onBlockHeight={(height) => {
                    const id = selected?.id;
                    if (id !== undefined)
                      run((document) => setBlockHeight(document, id, height));
                  }}
                  onColumn={columnAction}
                  drawing={
                    selectedDiagram === null
                      ? null
                      : {
                          available: drawingAvailable(selectedDiagram),
                          onEdit: () => startDrawing(selectedDiagram.block_id),
                        }
                  }
                  onEditBlock={onEditBlock}
                  onInsert={addContent}
                  onRow={rowAction}
                  onRowHeight={(height) =>
                    run((document) =>
                      setRowHeight(document, slideId, current.row, height),
                    )
                  }
                  onStep={onStep}
                  onBlockStep={(step) => {
                    const id = selected?.id;
                    if (
                      id !== undefined &&
                      run((document) => setBlockStep(document, id, step))
                    ) {
                      announce(
                        step === 0
                          ? "Block always shown"
                          : `Block shown from step ${step}`,
                        "polite",
                      );
                      if (step > 0) onStep(viewOfStep(step));
                    }
                  }}
                  onBlockDim={(dimmed) => {
                    const id = selected?.id;
                    if (
                      id !== undefined &&
                      run((document) => setBlockDimmed(document, id, dimmed))
                    )
                      announce(
                        dimmed ? "Block dimmed" : "Block no longer dimmed",
                        "polite",
                      );
                  }}
                  shownStep={shownStep}
                  slide={slide}
                  steps={steps}
                  writable={writable}
                >
                  {changedTools}
                  {imageParts.tools}
                </CanvasTools>
              )}
              <p
                className={`rb-ribbon-message${refusalMessage === null ? "" : " rb-error"}`}
                role="status"
              >
                {refusalMessage}
              </p>
            </>,
            toolSlot,
          )}
      <section
        aria-label="Speaker notes"
        className="rb-canvas-notes"
        ref={notesRegionRef}
        tabIndex={-1}
      >
        <FieldLabel className="rb-visually-hidden" htmlFor={notesId}>
          Speaker notes
        </FieldLabel>
        <TextArea
          className="rb-canvas-notes-text"
          data-testid={reportBuilderTestId("notes")}
          id={notesId}
          placeholder={writable ? "Add speaker notes" : "No speaker notes"}
          rows={2}
          onChange={(event) => {
            const value = event.target.value;
            run((document) => setSlideNotes(document, slideId, value));
          }}
          onKeyDown={(event) => {
            if (writable) leaveEditor(event, notesRegionRef.current);
          }}
          readOnly={!writable}
          value={slide.notes}
        />
      </section>
    </section>
  );
}
