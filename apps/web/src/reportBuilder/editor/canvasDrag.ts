// Pointer drags on the canvas (design §13.2): a column boundary, a row
// boundary, a block to another place, or an image's crop handle. A drag in
// progress shows its change, a boundary's by drawing the slide as the drag
// would leave it, a block's by a line where it would land and a crop's by an
// outline of the area it would keep, and applies it on release. Escape
// cancels only the drag in progress and restores the layout (design §8.5
// row 11). Every drag is read against the slide as drawn when it started.

import { type Area, deckSchemaID, type Slide } from "@cartulary/slide-kit";
import {
  type PointerEvent,
  type RefObject,
  useCallback,
  useEffect,
  useRef,
  useState,
} from "react";

import type { DeckEdit } from "../model/DeckController";
import {
  type BlockPlace,
  moveColumnBoundary,
  randomIdSource,
  setImageCrop,
  setRowHeight,
} from "../model/deckEdits";
import {
  blockDropPlace,
  blockPlace,
  type CropHandle,
  columnBoundaryDelta,
  cropAfterDrag,
  cropRect,
  dropLine,
  type Point,
  type Rect,
  rowBoundaryShares,
  type SlideGeometry,
  samePlace,
  shownArea,
} from "./canvasGeometry";
import { type ImageGrid, wholeImage } from "./imageGrid";

// A pointer that moves less than this many screen pixels clicks, not drags.
const dragThreshold = 4;

type Drag =
  | {
      readonly kind: "block";
      readonly pointerId: number;
      readonly blockId: string;
      readonly from: BlockPlace;
      readonly start: Point;
      readonly geometry: SlideGeometry;
      active: boolean;
      place: BlockPlace | null;
    }
  | {
      readonly kind: "column";
      readonly pointerId: number;
      readonly row: number;
      readonly boundary: number;
      readonly start: Point;
      readonly geometry: SlideGeometry;
      delta: number;
    }
  | {
      readonly kind: "row";
      readonly pointerId: number;
      readonly boundary: number;
      readonly start: Point;
      readonly geometry: SlideGeometry;
      shares: readonly [number, number] | null;
    }
  | {
      readonly kind: "crop";
      readonly pointerId: number;
      readonly target: CropTarget;
      readonly handle: CropHandle;
      /** The part of the image the picture shows. */
      readonly shown: Area;
      /** The crop the drag starts from, as a drag sets it. */
      readonly from: Area | null;
      readonly start: Point;
      readonly geometry: SlideGeometry;
      crop: Area | null;
    };

/** An image block's picture on the slide, for dragging its crop handles. */
export interface CropTarget {
  readonly blockId: string;
  /** The block's crop as drawn. */
  readonly crop: Area | null;
  /** The image's stored pixel grid. */
  readonly grid: ImageGrid;
  /** Where the kit drew the picture, in slide pixels. */
  readonly picture: Rect;
}

/** The slide after an edit, for showing a drag in progress. */
function previewSlide(slide: Slide, edit: DeckEdit): Slide | null {
  const result = edit(
    { schema_id: deckSchemaID, slides: [slide] },
    randomIdSource,
  );
  return result.ok ? (result.document.slides[0] ?? null) : null;
}

const columnEdit =
  (slideId: string, row: number, boundary: number, delta: number): DeckEdit =>
  (document) =>
    moveColumnBoundary(document, slideId, row, boundary, delta);

/** Sets the height shares of a row and the row below it in one change. */
const rowSharesEdit =
  (slideId: string, row: number, shares: readonly [number, number]): DeckEdit =>
  (document) => {
    const upper = setRowHeight(document, slideId, row, shares[0]);
    return upper.ok
      ? setRowHeight(upper.document, slideId, row + 1, shares[1])
      : upper;
  };

const sameCrop = (left: Area | null, right: Area | null) =>
  left === right ||
  (left !== null &&
    right !== null &&
    left.x === right.x &&
    left.y === right.y &&
    left.w === right.w &&
    left.h === right.h);

const sharesChange = (
  slide: Slide,
  row: number,
  shares: readonly [number, number] | null,
): shares is readonly [number, number] =>
  shares !== null &&
  (slide.rows[row]?.height !== shares[0] ||
    slide.rows[row + 1]?.height !== shares[1]);

interface CanvasDragOptions {
  /** Drags start only while the slide is editable. */
  readonly enabled: boolean;
  readonly geometry: SlideGeometry | null;
  /** Screen pixels per slide pixel. */
  readonly scale: number;
  /** The element the slide fills, for pointer positions on the slide. */
  readonly frame: RefObject<HTMLElement | null>;
  /** A block dropped on another place; `before` is the slide it left. */
  readonly onMoveBlock: (
    blockId: string,
    before: Slide,
    from: BlockPlace,
    to: BlockPlace,
  ) => void;
  /** A finished boundary or crop drag's change. */
  readonly onResize: (edit: DeckEdit) => void;
}

interface CanvasDrag {
  /** The slide as the boundary drag in progress would leave it. */
  readonly preview: Slide | null;
  /** The block being dragged and the line where it would land. */
  readonly drop: {
    readonly blockId: string;
    readonly line: Rect | null;
  } | null;
  /** The key of the boundary being dragged. */
  readonly activeBoundary: string | null;
  /** The image block whose crop is dragged and the outline of its new crop. */
  readonly crop: { readonly blockId: string; readonly rect: Rect } | null;
  readonly startBlock: (event: PointerEvent<HTMLElement>, id: string) => void;
  readonly startColumnBoundary: (
    event: PointerEvent<HTMLElement>,
    key: string,
    row: number,
    boundary: number,
  ) => void;
  readonly startRowBoundary: (
    event: PointerEvent<HTMLElement>,
    key: string,
    boundary: number,
  ) => void;
  readonly startCrop: (
    event: PointerEvent<HTMLElement>,
    target: CropTarget,
    handle: CropHandle,
  ) => void;
  readonly move: (event: PointerEvent<HTMLElement>) => void;
  readonly end: (event: PointerEvent<HTMLElement>) => void;
  readonly cancel: () => void;
  /**
   * Whether a click activates: false once for the pointer click that ends a
   * block drag. Keyboard activation always does.
   */
  readonly clicks: (event: { readonly detail: number }) => boolean;
}

export function useCanvasDrag({
  enabled,
  geometry,
  scale,
  frame,
  onMoveBlock,
  onResize,
}: CanvasDragOptions): CanvasDrag {
  const dragRef = useRef<Drag | null>(null);
  const swallowClick = useRef(false);
  const [preview, setPreview] = useState<Slide | null>(null);
  const [dragging, setDragging] = useState(false);
  const [drop, setDrop] = useState<CanvasDrag["drop"]>(null);
  const [activeBoundary, setActiveBoundary] = useState<string | null>(null);
  const [crop, setCrop] = useState<CanvasDrag["crop"]>(null);
  const by = scale > 0 ? scale : 1;

  const cancel = useCallback(() => {
    if (dragRef.current?.kind === "block" && dragRef.current.active)
      swallowClick.current = true;
    dragRef.current = null;
    setDragging(false);
    setDrop(null);
    setPreview(null);
    setActiveBoundary(null);
    setCrop(null);
  }, []);

  useEffect(() => {
    if (!dragging) return;
    const onKey = (event: KeyboardEvent) => {
      if (event.key !== "Escape" || event.isComposing) return;
      event.preventDefault();
      event.stopPropagation();
      cancel();
    };
    document.addEventListener("keydown", onKey, true);
    return () => document.removeEventListener("keydown", onKey, true);
  }, [dragging, cancel]);

  useEffect(() => {
    if (!enabled) cancel();
  }, [enabled, cancel]);

  const slidePoint = (event: PointerEvent): Point => {
    const box = frame.current?.getBoundingClientRect();
    return {
      x: (event.clientX - (box?.left ?? 0)) / by,
      y: (event.clientY - (box?.top ?? 0)) / by,
    };
  };

  const begin = (
    event: PointerEvent<HTMLElement>,
    make: (start: Point, at: SlideGeometry) => Drag | null,
  ) => {
    if (!enabled || event.button !== 0 || geometry === null) return null;
    const drag = make(slidePoint(event), geometry);
    if (drag === null) return null;
    dragRef.current = drag;
    event.currentTarget.setPointerCapture?.(event.pointerId);
    return drag;
  };

  const startBoundary = (
    event: PointerEvent<HTMLElement>,
    key: string,
    make: (start: Point, at: SlideGeometry) => Drag,
  ) => {
    if (begin(event, make) === null) return;
    event.preventDefault();
    setActiveBoundary(key);
    setDragging(true);
  };

  return {
    preview,
    drop,
    activeBoundary,
    crop,
    startBlock(event, blockId) {
      swallowClick.current = false;
      begin(event, (start, at) => {
        const from = blockPlace(at.slide, blockId);
        return from === null
          ? null
          : {
              kind: "block",
              pointerId: event.pointerId,
              blockId,
              from,
              start,
              geometry: at,
              active: false,
              place: null,
            };
      });
    },
    startColumnBoundary(event, key, row, boundary) {
      startBoundary(event, key, (start, at) => ({
        kind: "column",
        pointerId: event.pointerId,
        row,
        boundary,
        start,
        geometry: at,
        delta: 0,
      }));
    },
    startRowBoundary(event, key, boundary) {
      startBoundary(event, key, (start, at) => ({
        kind: "row",
        pointerId: event.pointerId,
        boundary,
        start,
        geometry: at,
        shares: null,
      }));
    },
    startCrop(event, target, handle) {
      const shown = shownArea(target.crop, target.grid);
      if (shown === null) return;
      const from = cropAfterDrag(target.crop, target.grid, handle, 0, 0);
      const drag = begin(event, (start, at) => ({
        kind: "crop",
        pointerId: event.pointerId,
        target,
        handle,
        shown,
        from,
        start,
        geometry: at,
        crop: from,
      }));
      if (drag === null) return;
      event.preventDefault();
      setCrop({ blockId: target.blockId, rect: target.picture });
      setDragging(true);
    },
    move(event) {
      const drag = dragRef.current;
      if (drag === null || drag.pointerId !== event.pointerId) return;
      const point = slidePoint(event);
      const before = drag.geometry.slide;
      if (drag.kind === "block") {
        const moved =
          Math.hypot(point.x - drag.start.x, point.y - drag.start.y) * by;
        if (!drag.active && moved < dragThreshold) return;
        if (!drag.active) {
          drag.active = true;
          setDragging(true);
        }
        drag.place = blockDropPlace(drag.geometry, drag.blockId, point);
        setDrop({
          blockId: drag.blockId,
          line:
            drag.place && !samePlace(drag.place, drag.from)
              ? dropLine(drag.geometry, drag.blockId, drag.place)
              : null,
        });
      } else if (drag.kind === "crop") {
        const { target, shown } = drag;
        // Slide pixels to the image's grid pixels, through the picture.
        const next = cropAfterDrag(
          target.crop,
          target.grid,
          drag.handle,
          ((point.x - drag.start.x) * shown.w) / target.picture.width,
          ((point.y - drag.start.y) * shown.h) / target.picture.height,
        );
        if (sameCrop(next, drag.crop)) return;
        drag.crop = next;
        setCrop({
          blockId: target.blockId,
          rect: cropRect(
            target.picture,
            shown,
            next ?? wholeImage(target.grid),
          ),
        });
      } else if (drag.kind === "column") {
        const delta = columnBoundaryDelta(
          drag.geometry,
          drag.row,
          drag.boundary,
          point.x - drag.start.x,
        );
        if (delta === drag.delta) return;
        drag.delta = delta;
        setPreview(
          delta === 0
            ? null
            : previewSlide(
                before,
                columnEdit(before.slide_id, drag.row, drag.boundary, delta),
              ),
        );
      } else {
        const dy = point.y - drag.start.y;
        const shares =
          Math.abs(dy) * by < dragThreshold
            ? null
            : rowBoundaryShares(drag.geometry, drag.boundary, dy);
        if (
          shares?.[0] === drag.shares?.[0] &&
          shares?.[1] === drag.shares?.[1]
        )
          return;
        drag.shares = shares;
        setPreview(
          sharesChange(before, drag.boundary, shares)
            ? previewSlide(
                before,
                rowSharesEdit(before.slide_id, drag.boundary, shares),
              )
            : null,
        );
      }
    },
    end(event) {
      const drag = dragRef.current;
      if (drag === null || drag.pointerId !== event.pointerId) return;
      cancel();
      const before = drag.geometry.slide;
      if (drag.kind === "block") {
        if (drag.active && drag.place !== null)
          if (!samePlace(drag.place, drag.from))
            onMoveBlock(drag.blockId, before, drag.from, drag.place);
      } else if (drag.kind === "crop") {
        const { blockId } = drag.target;
        const next = drag.crop;
        if (!sameCrop(next, drag.from))
          onResize((document) => setImageCrop(document, blockId, next));
      } else if (drag.kind === "column") {
        if (drag.delta !== 0)
          onResize(
            columnEdit(before.slide_id, drag.row, drag.boundary, drag.delta),
          );
      } else if (sharesChange(before, drag.boundary, drag.shares)) {
        onResize(rowSharesEdit(before.slide_id, drag.boundary, drag.shares));
      }
    },
    cancel,
    clicks(event) {
      if (!swallowClick.current) return true;
      swallowClick.current = false;
      return event.detail === 0;
    },
  };
}
