// Drawing editing on the canvas (Design §13.2): one focusable control over
// each drawn box, group and arrow of the flowchart being edited. Dragging a
// box shows an outline that follows the pointer and places the box by hand
// where it is let go (REQ-RC-115); dragging from a box's connector to another
// box adds an arrow between them; an arrow key moves the focused box one
// step, with Shift a larger one. A click selects a box, group or arrow;
// Shift with a click, or Space, adds it to the selection or takes it out
// (drawingSelection.ts). Enter, F2 or a double-click edits the
// focused part's label in place; Enter, Escape or leaving the field keeps the
// text typed. Escape cancels a drag in progress (§8.5 row 11), else leaves
// drawing editing (row 13). Controls are keyed by the drawing's own names, so
// focus stays on a part while its drawing is redrawn.

import type { FlowchartPlaces, Position } from "@cartulary/slide-kit";
import {
  reportBuilderDrawingPartTestId,
  reportBuilderTestId,
} from "@cartulary/ui-contracts";
import {
  type KeyboardEvent,
  type PointerEvent,
  type RefObject,
  useEffect,
  useRef,
  useState,
} from "react";

import type { Point, Rect } from "./canvasGeometry";
import {
  type DrawingControl,
  type DrawingFit,
  type DrawingPart,
  drawingControls,
  drawingPartKey,
  labelRect,
  movedBox,
  steppedBox,
} from "./drawingGeometry";

// A pointer that moves less than this many screen pixels clicks, not drags.
const dragThreshold = 4;

/** A part's label being edited in place, and the text typed so far. */
export interface DrawingLabelling {
  readonly part: DrawingPart;
  readonly text: string;
}

export interface DrawingOverlayProps {
  readonly blockId: string;
  readonly places: FlowchartPlaces;
  /** The block's hand placements, which may be newer than `places`. */
  readonly positions: readonly Position[];
  readonly fit: DrawingFit;
  /** Screen pixels per slide unit. */
  readonly scale: number;
  /** The scaled slide, for reading pointers in slide units. */
  readonly frame: RefObject<HTMLDivElement | null>;
  /** The control's accessible name. */
  readonly name: (part: DrawingPart) => string;
  /** The selected parts, by `drawingPartKey`. */
  readonly selected: ReadonlySet<string>;
  /** A part was chosen: alone, or added to or taken out of the selection. */
  readonly onSelectPart: (part: DrawingPart, add: boolean) => void;
  /** Focus moved to a part; the ribbon's tools act on it. */
  readonly onFocusPart: (part: DrawingPart) => void;
  /**
   * A part to focus as soon as it is drawn: one just added or changed, whose
   * control may appear only once its drawing comes back.
   */
  readonly focusRequest: DrawingPart | null;
  readonly labelling: DrawingLabelling | null;
  /** Asks to edit a part's label in place; the canvas decides if it can. */
  readonly onStartLabel: (part: DrawingPart) => void;
  readonly onLabelText: (text: string) => void;
  /** Keeps the text typed and leaves the label field. */
  readonly onEndLabel: () => void;
  readonly onMoveBox: (position: Position) => void;
  readonly onConnect: (from: string, to: string) => void;
  readonly onLeave: () => void;
}

type Drag =
  | {
      readonly kind: "move";
      readonly pointerId: number;
      readonly box: string;
      readonly rect: Rect;
      readonly start: Point;
      delta: Point;
      active: boolean;
    }
  | {
      readonly kind: "connect";
      readonly pointerId: number;
      readonly box: string;
      readonly from: Point;
      at: Point;
    };

const partTestId = (blockId: string, part: DrawingPart) =>
  reportBuilderDrawingPartTestId(
    blockId,
    part.kind,
    part.kind === "arrow" ? String(part.index) : part.id,
  );

const centre = (rect: Rect): Point => ({
  x: rect.x + rect.width / 2,
  y: rect.y + rect.height / 2,
});

const contains = (rect: Rect, point: Point) =>
  point.x >= rect.x &&
  point.x <= rect.x + rect.width &&
  point.y >= rect.y &&
  point.y <= rect.y + rect.height;

/** The box drawn under a slide point, other than `except`. */
function boxAt(
  controls: readonly DrawingControl[],
  point: Point,
  except: string,
): string | null {
  for (const { part, rect } of controls)
    if (part.kind === "box" && part.id !== except && contains(rect, point))
      return part.id;
  return null;
}

export function DrawingOverlay({
  blockId,
  places,
  positions,
  fit,
  scale,
  frame,
  name,
  selected,
  onSelectPart,
  onFocusPart,
  focusRequest,
  labelling,
  onStartLabel,
  onLabelText,
  onEndLabel,
  onMoveBox,
  onConnect,
  onLeave,
}: DrawingOverlayProps) {
  const dragRef = useRef<Drag | null>(null);
  const controlRefs = useRef(new Map<string, HTMLButtonElement>());
  const labelRef = useRef<HTMLInputElement>(null);
  const [outline, setOutline] = useState<Rect | null>(null);
  const [link, setLink] = useState<{
    readonly from: Point;
    readonly to: Point;
  } | null>(null);
  // A box let go keeps its outline until its drawing comes back redrawn.
  const [placed, setPlaced] = useState<{
    readonly places: FlowchartPlaces;
    readonly rect: Rect;
  } | null>(null);
  const by = scale > 0 ? scale : 1;
  const controls = drawingControls(places, fit, scale);

  const cancel = () => {
    dragRef.current = null;
    setOutline(null);
    setLink(null);
  };
  const dragging = outline !== null || link !== null;

  useEffect(() => {
    if (!dragging) return;
    const onKey = (event: globalThis.KeyboardEvent) => {
      if (event.key !== "Escape" || event.isComposing) return;
      event.preventDefault();
      event.stopPropagation();
      dragRef.current = null;
      setOutline(null);
      setLink(null);
    };
    document.addEventListener("keydown", onKey, true);
    return () => document.removeEventListener("keydown", onKey, true);
  }, [dragging]);

  // The label field takes focus when it shows, which for a part just added
  // is once its drawing comes back, and gives focus back to its part when it
  // closes.
  const labelKey = labelling === null ? null : drawingPartKey(labelling.part);
  const labelShown =
    labelKey !== null &&
    controls.some((control) => drawingPartKey(control.part) === labelKey);
  const lastLabelKey = useRef<string | null>(null);
  useEffect(() => {
    if (labelShown) labelRef.current?.focus();
    else if (labelKey === null && lastLabelKey.current !== null)
      controlRefs.current.get(lastLabelKey.current)?.focus();
    lastLabelKey.current = labelKey;
  }, [labelKey, labelShown]);

  const requested = focusRequest === null ? null : drawingPartKey(focusRequest);
  useEffect(() => {
    if (requested === null || labelKey !== null) return;
    const control = controlRefs.current.get(requested);
    if (control !== undefined && document.activeElement !== control)
      control.focus();
  });

  const slidePoint = (event: PointerEvent): Point => {
    const box = frame.current?.getBoundingClientRect();
    return {
      x: (event.clientX - (box?.left ?? 0)) / by,
      y: (event.clientY - (box?.top ?? 0)) / by,
    };
  };

  const begin = (event: PointerEvent<HTMLElement>, drag: Drag) => {
    dragRef.current = drag;
    event.currentTarget.setPointerCapture?.(event.pointerId);
  };

  const startMove = (
    event: PointerEvent<HTMLElement>,
    box: string,
    rect: Rect,
  ) => {
    if (event.button !== 0) return;
    if (event.shiftKey) {
      onSelectPart({ kind: "box", id: box }, true);
      return;
    }
    onSelectPart({ kind: "box", id: box }, false);
    begin(event, {
      kind: "move",
      pointerId: event.pointerId,
      box,
      rect,
      start: slidePoint(event),
      delta: { x: 0, y: 0 },
      active: false,
    });
  };

  const startConnect = (
    event: PointerEvent<HTMLElement>,
    box: string,
    rect: Rect,
  ) => {
    if (event.button !== 0) return;
    event.stopPropagation();
    const from = centre(rect);
    begin(event, {
      kind: "connect",
      pointerId: event.pointerId,
      box,
      from,
      at: from,
    });
  };

  const move = (event: PointerEvent<HTMLElement>) => {
    const drag = dragRef.current;
    if (drag === null || drag.pointerId !== event.pointerId) return;
    const at = slidePoint(event);
    if (drag.kind === "connect") {
      drag.at = at;
      setLink({ from: drag.from, to: at });
      return;
    }
    drag.delta = { x: at.x - drag.start.x, y: at.y - drag.start.y };
    if (
      !drag.active &&
      Math.hypot(drag.delta.x, drag.delta.y) * by < dragThreshold
    )
      return;
    drag.active = true;
    setOutline({
      ...drag.rect,
      x: drag.rect.x + drag.delta.x,
      y: drag.rect.y + drag.delta.y,
    });
  };

  const end = (event: PointerEvent<HTMLElement>) => {
    const drag = dragRef.current;
    if (drag === null || drag.pointerId !== event.pointerId) return;
    cancel();
    if (drag.kind === "connect") {
      const to = boxAt(controls, slidePoint(event), drag.box);
      if (to !== null) onConnect(drag.box, to);
      return;
    }
    if (!drag.active) return;
    const position = movedBox(places, fit, drag.box, drag.delta);
    if (position === null) return;
    setPlaced({
      places,
      rect: {
        ...drag.rect,
        x: drag.rect.x + drag.delta.x,
        y: drag.rect.y + drag.delta.y,
      },
    });
    onMoveBox(position);
  };

  const onKeyDown = (event: KeyboardEvent, part: DrawingPart) => {
    if (event.nativeEvent.isComposing) return;
    if (event.key === "Escape") {
      event.preventDefault();
      event.stopPropagation();
      onLeave();
      return;
    }
    if (event.key === "Enter" || event.key === "F2") {
      event.preventDefault();
      onStartLabel(part);
      return;
    }
    if (event.key === " ") {
      event.preventDefault();
      onSelectPart(part, true);
      return;
    }
    if (part.kind !== "box") return;
    const position = steppedBox(
      places,
      positions,
      part.id,
      event.key,
      event.shiftKey,
    );
    if (position === null) return;
    event.preventDefault();
    onMoveBox(position);
  };

  const onLabelKey = (event: KeyboardEvent) => {
    if (event.nativeEvent.isComposing) return;
    if (event.key !== "Enter" && event.key !== "Escape") return;
    event.preventDefault();
    event.stopPropagation();
    onEndLabel();
  };

  const box = (rect: Rect) => ({
    left: rect.x * scale,
    top: rect.y * scale,
    width: rect.width * scale,
    height: rect.height * scale,
  });
  const settling =
    placed !== null && placed.places === places ? placed.rect : null;
  const shownOutline = outline ?? settling;
  const labelled =
    labelling === null
      ? undefined
      : controls.find(
          (control) =>
            drawingPartKey(control.part) === drawingPartKey(labelling.part),
        );

  return (
    <fieldset
      aria-label="Drawing"
      className="rb-drawing"
      data-testid={reportBuilderTestId("drawing")}
    >
      {controls.map(({ part, rect }) => {
        const key = drawingPartKey(part);
        const chosen = selected.has(key);
        return (
          // biome-ignore lint/correctness/noRestrictedElements: a part of the slide's picture, painted by the slide's stylesheet, and not a command
          <button
            aria-label={name(part)}
            aria-pressed={chosen}
            className={`rb-drawing-part rb-drawing-part--${part.kind}${
              chosen ? " rb-drawing-part--selected" : ""
            }`}
            data-testid={partTestId(blockId, part)}
            key={key}
            // A box is chosen as a drag starts; a group or an arrow on click.
            onClick={
              part.kind === "box"
                ? undefined
                : (event) => {
                    // Space and Enter have their own meaning on a part.
                    if (event.detail !== 0) onSelectPart(part, event.shiftKey);
                  }
            }
            onDoubleClick={() => onStartLabel(part)}
            onFocus={() => onFocusPart(part)}
            onKeyDown={(event) => onKeyDown(event, part)}
            onPointerCancel={part.kind === "box" ? cancel : undefined}
            onPointerDown={
              part.kind === "box"
                ? (event) => startMove(event, part.id, rect)
                : undefined
            }
            onPointerMove={part.kind === "box" ? move : undefined}
            onPointerUp={part.kind === "box" ? end : undefined}
            ref={(element) => {
              if (element) controlRefs.current.set(key, element);
              else controlRefs.current.delete(key);
            }}
            style={box(rect)}
            type="button"
          />
        );
      })}
      {controls.map(({ part, rect }) =>
        part.kind === "box" ? (
          <div
            aria-hidden="true"
            className="rb-drawing-connector"
            key={`connector:${part.id}`}
            onPointerCancel={cancel}
            onPointerDown={(event) => startConnect(event, part.id, rect)}
            onPointerMove={move}
            onPointerUp={end}
            style={{
              left: (rect.x + rect.width) * scale,
              top: (rect.y + rect.height / 2) * scale,
            }}
          />
        ) : null,
      )}
      {shownOutline === null ? null : (
        <div
          aria-hidden="true"
          className="rb-drawing-outline"
          data-testid={reportBuilderTestId("drawing-outline")}
          style={box(shownOutline)}
        />
      )}
      {link === null ? null : (
        <svg aria-hidden="true" className="rb-drawing-link">
          <line
            x1={link.from.x * scale}
            x2={link.to.x * scale}
            y1={link.from.y * scale}
            y2={link.to.y * scale}
          />
        </svg>
      )}
      {labelling === null || labelled === undefined ? null : (
        <input
          aria-label={`Label of ${name(labelling.part)}`}
          className="rb-input rb-drawing-label-input"
          data-testid={reportBuilderTestId("drawing-label-input")}
          onBlur={onEndLabel}
          onChange={(event) => onLabelText(event.target.value)}
          onKeyDown={onLabelKey}
          ref={labelRef}
          style={box(labelRect(labelled, scale))}
          value={labelling.text}
        />
      )}
    </fieldset>
  );
}
