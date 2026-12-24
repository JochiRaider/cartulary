// The highlights, arrows, labels and covers of the selected image as
// controls on the canvas (Design §13.2). The slide kit draws them; each has
// a focusable control over it that moves by drag or an arrow key, resizes by
// its corner handle or Alt with an arrow key, and is removed with Delete. A
// label's words are typed in place with Enter, F2 or a double-click. With a
// ribbon tool on, a drag across the picture draws that part, and a click
// adds one there. Escape cancels a drag in progress (Design §8.5 row 11).

import type { Area, ImageBody, Mark } from "@cartulary/slide-kit";
import {
  reportBuilderImagePartTestId,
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
  arrowEnds,
  changesPart,
  drawnPart,
  gridDelta,
  gridPoint,
  type ImagePart,
  type ImagePicture,
  type ImageTool,
  keyDirection,
  keyStep,
  middleArea,
  movedPart,
  newPart,
  partKey,
  partLabel,
  partRect,
  resizedPart,
  samePart,
} from "./imageParts";

// A pointer that moves less than this many screen pixels clicks, not drags.
const dragThreshold = 4;
// The smallest control, in slide pixels, so a thin arrow can be grabbed.
const smallestControl = 14;

/** A label's words being typed in place. */
export interface ImageLabelling {
  readonly index: number;
  readonly text: string;
}

type Drag =
  | {
      readonly kind: "draw";
      readonly pointerId: number;
      readonly tool: ImageTool;
      readonly start: Point;
      at: Point;
      active: boolean;
    }
  | {
      readonly kind: "move" | "resize";
      readonly pointerId: number;
      readonly part: ImagePart;
      readonly start: Point;
      at: Point;
      active: boolean;
    };

interface ImagePartsOverlayProps {
  readonly blockId: string;
  /** The image as the deck holds it now. */
  readonly body: ImageBody;
  readonly at: ImagePicture;
  /** Screen pixels per slide pixel. */
  readonly scale: number;
  /** The element the slide fills, for pointer positions on the slide. */
  readonly frame: RefObject<HTMLElement | null>;
  /** The reveal step drawn, 0 first: later marks are not drawn. */
  readonly drawnStep: number;
  readonly selected: ImagePart | null;
  /** The ribbon tool a drag across the picture draws with, if any. */
  readonly tool: ImageTool | null;
  /** A part to focus once it is drawn. */
  readonly focusRequest: ImagePart | null;
  readonly labelling: ImageLabelling | null;
  readonly onSelect: (part: ImagePart) => void;
  /** Moves or resizes a part by `delta` pixels of the image. */
  readonly onShift: (
    part: ImagePart,
    how: "moved" | "resized",
    delta: Point,
  ) => void;
  readonly onDraw: (part: Mark | Area) => void;
  readonly onRemove: (part: ImagePart) => void;
  readonly onStartLabel: (index: number) => void;
  readonly onLabelText: (text: string) => void;
  readonly onEndLabel: () => void;
  /** Escape on a part: back to the block. */
  readonly onLeave: () => void;
}

/** A rectangle grown about its middle to at least the smallest control. */
function reachable(rect: Rect): Rect {
  const width = Math.max(rect.width, smallestControl);
  const height = Math.max(rect.height, smallestControl);
  return {
    x: rect.x - (width - rect.width) / 2,
    y: rect.y - (height - rect.height) / 2,
    width,
    height,
  };
}

/** The rectangle between two slide points. */
const between = (from: Point, to: Point): Rect => ({
  x: Math.min(from.x, to.x),
  y: Math.min(from.y, to.y),
  width: Math.abs(to.x - from.x),
  height: Math.abs(to.y - from.y),
});

export function ImagePartsOverlay({
  blockId,
  body,
  at,
  scale,
  frame,
  drawnStep,
  selected,
  tool,
  focusRequest,
  labelling,
  onSelect,
  onShift,
  onDraw,
  onRemove,
  onStartLabel,
  onLabelText,
  onEndLabel,
  onLeave,
}: ImagePartsOverlayProps) {
  const by = scale > 0 ? scale : 1;
  const dragRef = useRef<Drag | null>(null);
  const [draft, setDraft] = useState<Drag | null>(null);
  const controls = useRef(new Map<string, HTMLButtonElement>());
  const labelInput = useRef<HTMLInputElement>(null);

  const box = (rect: Rect) => ({
    left: rect.x * scale,
    top: rect.y * scale,
    width: rect.width * scale,
    height: rect.height * scale,
  });

  // A focus request is honoured once, as soon as its control is drawn; later
  // renders leave focus wherever the analyst has moved it since.
  const honoured = useRef<ImagePart | null>(null);
  useEffect(() => {
    if (
      focusRequest === null ||
      focusRequest === honoured.current ||
      labelling !== null
    )
      return;
    const control = controls.current.get(partKey(focusRequest));
    if (control === undefined) return;
    honoured.current = focusRequest;
    if (document.activeElement !== control) control.focus();
  });

  const isLabelling = labelling !== null;
  useEffect(() => {
    if (!isLabelling) return;
    labelInput.current?.focus();
    labelInput.current?.select();
  }, [isLabelling]);

  const cancel = () => {
    dragRef.current = null;
    setDraft(null);
  };
  const dragging = draft !== null;
  useEffect(() => {
    if (!dragging) return;
    const onKey = (event: globalThis.KeyboardEvent) => {
      if (event.key !== "Escape" || event.isComposing) return;
      event.preventDefault();
      event.stopPropagation();
      dragRef.current = null;
      setDraft(null);
    };
    document.addEventListener("keydown", onKey, true);
    return () => document.removeEventListener("keydown", onKey, true);
  }, [dragging]);

  const slidePoint = (event: PointerEvent): Point => {
    const rect = frame.current?.getBoundingClientRect();
    return {
      x: (event.clientX - (rect?.left ?? 0)) / by,
      y: (event.clientY - (rect?.top ?? 0)) / by,
    };
  };

  const begin = (event: PointerEvent<HTMLElement>, drag: Drag) => {
    if (event.button !== 0) return;
    event.preventDefault();
    event.stopPropagation();
    dragRef.current = drag;
    event.currentTarget.setPointerCapture?.(event.pointerId);
  };

  const move = (event: PointerEvent<HTMLElement>) => {
    const drag = dragRef.current;
    if (drag === null || drag.pointerId !== event.pointerId) return;
    drag.at = slidePoint(event);
    const moved =
      Math.hypot(drag.at.x - drag.start.x, drag.at.y - drag.start.y) * by;
    if (!drag.active && moved < dragThreshold) return;
    drag.active = true;
    setDraft({ ...drag });
  };

  const end = (event: PointerEvent<HTMLElement>) => {
    const drag = dragRef.current;
    if (drag === null || drag.pointerId !== event.pointerId) return;
    cancel();
    if (drag.kind === "draw") {
      const from = gridPoint(at, drag.start);
      const drawn = drag.active
        ? drawnPart(drag.tool, from, gridPoint(at, drag.at))
        : null;
      if (drawn !== null) {
        onDraw(drawn);
        return;
      }
      // A click adds a part of the keyboard's size with its corner there.
      const size = middleArea(at.shown);
      onDraw(newPart(drag.tool, { ...size, x: from.x, y: from.y }));
      return;
    }
    if (!drag.active) return;
    const delta = gridDelta(at, {
      x: drag.at.x - drag.start.x,
      y: drag.at.y - drag.start.y,
    });
    const how = drag.kind === "move" ? "moved" : "resized";
    if (shifts(drag.part, how, delta)) onShift(drag.part, how, delta);
  };

  // Whether a shift changes the part as drawn; the edit itself applies to
  // the image as it is then.
  const shifts = (part: ImagePart, how: "moved" | "resized", delta: Point) => {
    const next =
      how === "moved"
        ? movedPart(body, part, delta, at.grid)
        : resizedPart(body, part, delta, at.grid);
    return next !== null && changesPart(body, part, next);
  };

  const onKeyDown = (event: KeyboardEvent, part: ImagePart) => {
    if (event.nativeEvent.isComposing) return;
    if (event.key === "Escape") {
      event.preventDefault();
      event.stopPropagation();
      onLeave();
      return;
    }
    if (event.key === "Delete" || event.key === "Backspace") {
      event.preventDefault();
      onRemove(part);
      return;
    }
    const mark = part.kind === "mark" ? body.marks[part.index] : undefined;
    if (
      (event.key === "Enter" || event.key === "F2") &&
      mark?.kind === "label"
    ) {
      event.preventDefault();
      onStartLabel(part.index);
      return;
    }
    const direction = keyDirection(event.key);
    if (direction === null) return;
    event.preventDefault();
    const step = keyStep(at.grid, event.shiftKey);
    const delta = { x: direction.x * step, y: direction.y * step };
    const how = event.altKey ? "resized" : "moved";
    if (shifts(part, how, delta)) onShift(part, how, delta);
  };

  const parts: ImagePart[] = [
    ...body.covers.map((_, index) => ({ kind: "cover" as const, index })),
    ...body.marks.map((_, index) => ({ kind: "mark" as const, index })),
  ];

  const draftRect = (drag: Drag): Rect | null => {
    if (drag.kind === "draw") return between(drag.start, drag.at);
    const rect = partRect(at, body, drag.part);
    if (rect === null) return null;
    const dx = drag.at.x - drag.start.x;
    const dy = drag.at.y - drag.start.y;
    return drag.kind === "move"
      ? { ...rect, x: rect.x + dx, y: rect.y + dy }
      : {
          ...rect,
          width: Math.max(1, rect.width + dx),
          height: Math.max(1, rect.height + dy),
        };
  };
  const draftShape = draft === null ? null : draftRect(draft);
  const draftCover =
    draft !== null &&
    (draft.kind === "draw"
      ? draft.tool === "cover"
      : draft.part.kind === "cover");
  const labelMark =
    labelling === null ? undefined : body.marks[labelling.index];
  const labelRect =
    labelling === null
      ? null
      : partRect(at, body, { kind: "mark", index: labelling.index });

  return (
    <div
      className="rb-image-parts"
      data-testid={reportBuilderTestId("image-parts")}
    >
      {tool === null ? null : (
        <div
          aria-hidden="true"
          className="rb-image-draw"
          data-testid={reportBuilderTestId("image-draw")}
          data-tool={tool}
          onPointerCancel={cancel}
          onPointerDown={(event) => {
            const start = slidePoint(event);
            begin(event, {
              kind: "draw",
              pointerId: event.pointerId,
              tool,
              start,
              at: start,
              active: false,
            });
          }}
          onPointerMove={move}
          onPointerUp={end}
          style={box(at.picture)}
        />
      )}
      {parts.map((part) => {
        const rect = partRect(at, body, part);
        if (rect === null) return null;
        const hit = reachable(rect);
        const mark = part.kind === "mark" ? body.marks[part.index] : undefined;
        const isSelected = samePart(selected, part);
        const corner =
          mark?.kind === "arrow"
            ? arrowEnds(at, mark).end
            : { x: rect.x + rect.width, y: rect.y + rect.height };
        return (
          // biome-ignore lint/correctness/noRestrictedElements: a part of the slide's picture, painted by the slide's stylesheet, and not a command
          <button
            aria-label={partLabel(body, part)}
            aria-pressed={isSelected}
            className="rb-image-part"
            data-kind={mark?.kind ?? "cover"}
            data-later={
              mark !== undefined && mark.step > drawnStep ? "" : undefined
            }
            data-testid={reportBuilderImagePartTestId(
              blockId,
              part.kind,
              part.index,
            )}
            key={partKey(part)}
            onDoubleClick={() => {
              if (mark?.kind === "label") onStartLabel(part.index);
            }}
            onFocus={() => onSelect(part)}
            onKeyDown={(event) => onKeyDown(event, part)}
            onPointerCancel={cancel}
            onPointerDown={(event) => {
              onSelect(part);
              const start = slidePoint(event);
              begin(event, {
                kind: "move",
                pointerId: event.pointerId,
                part,
                start,
                at: start,
                active: false,
              });
              event.currentTarget.focus();
            }}
            onPointerMove={move}
            onPointerUp={end}
            ref={(element) => {
              if (element) controls.current.set(partKey(part), element);
              else controls.current.delete(partKey(part));
            }}
            style={box(hit)}
            type="button"
          >
            {isSelected ? (
              <span
                aria-hidden="true"
                className="rb-image-part-handle"
                data-testid={reportBuilderImagePartTestId(
                  blockId,
                  part.kind,
                  part.index,
                  "resize",
                )}
                onPointerCancel={cancel}
                onPointerDown={(event) => {
                  const start = slidePoint(event);
                  begin(event, {
                    kind: "resize",
                    pointerId: event.pointerId,
                    part,
                    start,
                    at: start,
                    active: false,
                  });
                }}
                onPointerMove={move}
                onPointerUp={end}
                style={{
                  left: (corner.x - hit.x) * scale,
                  top: (corner.y - hit.y) * scale,
                }}
              />
            ) : null}
          </button>
        );
      })}
      {draftShape === null ? null : (
        <div
          aria-hidden="true"
          className="rb-image-draft"
          data-cover={draftCover ? "" : undefined}
          style={box(draftShape)}
        />
      )}
      {labelling !== null && labelMark !== undefined && labelRect !== null ? (
        <input
          aria-label="Label words"
          className="rb-input rb-image-label-input"
          data-testid={reportBuilderTestId("image-label-input")}
          onBlur={onEndLabel}
          onChange={(event) => onLabelText(event.target.value)}
          onKeyDown={(event) => {
            if (event.nativeEvent.isComposing) return;
            if (event.key !== "Enter" && event.key !== "Escape") return;
            event.preventDefault();
            event.stopPropagation();
            onEndLabel();
          }}
          ref={labelInput}
          style={box(labelRect)}
          value={labelling.text}
        />
      ) : null}
    </div>
  );
}
