// The selected image's highlights, arrows, labels and covers (Design
// §13.2): the part the ribbon acts on, the tool a drag draws with, a label's
// words typed in place, and every change as one deck edit with one
// announcement. The canvas controls are ImagePartsOverlay; the ribbon's are
// ImageTools, listed as unavailable while the selected image is not drawn.

import type { Area, ImageBody, Mark, Slide } from "@cartulary/slide-kit";
import { type ReactNode, type RefObject, useRef, useState } from "react";

import type { DeckEdit } from "../model/DeckController";
import { type ImageLabelling, ImagePartsOverlay } from "./ImagePartsOverlay";
import {
  addPart,
  changeMark,
  colorNames,
  type ImagePart,
  type ImagePicture,
  type ImageTool,
  middleArea,
  newLabelText,
  newPart,
  partName,
  removePart,
  shiftPart,
  toolNames,
} from "./imageParts";
import { ImageTools } from "./imageTools";
import { viewOfStep } from "./stepTools";

/** A writer's selected image, as the deck holds it and as it is drawn. */
export interface ImagePartsTarget {
  readonly blockId: string;
  readonly body: ImageBody;
  readonly at: ImagePicture;
}

interface PartsState {
  readonly blockId: string;
  readonly part: ImagePart | null;
  readonly tool: ImageTool | null;
  readonly focus: ImagePart | null;
  readonly labelling: ImageLabelling | null;
}

const toolOf = (part: Mark | Area): ImageTool =>
  "kind" in part ? part.kind : "cover";

/** The part at `index` of its list, or null when the list is shorter. */
function existing(body: ImageBody, part: ImagePart | null): ImagePart | null {
  if (part === null) return null;
  const length = part.kind === "cover" ? body.covers.length : body.marks.length;
  return part.index < length ? part : null;
}

// The handlers of tools listed while they cannot act.
const nothing = () => {};

export function useImageParts({
  selected,
  target,
  slide,
  scale,
  frame,
  shownStep,
  run,
  announce,
  onShowStep,
  onLeave,
}: {
  /**
   * A writer's selected image block, as the deck holds it: its tools stay
   * listed, unavailable, until it is a target.
   */
  readonly selected: ImageBody | null;
  /** The selected image once drawn with its grid known; null before. */
  readonly target: ImagePartsTarget | null;
  readonly slide: Slide;
  readonly scale: number;
  readonly frame: RefObject<HTMLElement | null>;
  /** The view shown, counted from 1 as the step control counts it. */
  readonly shownStep: number;
  /** Applies one edit; false when it was refused. */
  readonly run: (edit: DeckEdit) => boolean;
  readonly announce: (message: string, politeness: "polite") => void;
  /** Shows a view, after a mark is set to appear on it. */
  readonly onShowStep: (view: number) => void;
  /** Escape on a part, or its last part deleted: back to the block. */
  readonly onLeave: (blockId: string) => void;
}): { readonly overlay: ReactNode; readonly tools: ReactNode } {
  const [stored, setStored] = useState<PartsState | null>(null);
  // Enter leaves a label's field and removes it, which may blur it too.
  const labellingRef = useRef<ImageLabelling | null>(null);
  // Design §13.2: an action that cannot apply now stays listed.
  if (target === null)
    return {
      overlay: null,
      tools:
        selected === null ? null : (
          <ImageTools
            available={false}
            body={selected}
            onAdd={nothing}
            onColor={nothing}
            onDelete={nothing}
            onStep={nothing}
            onTool={nothing}
            part={null}
            slide={slide}
            tool={null}
          />
        ),
    };
  const { blockId, body, at } = target;
  const state: PartsState =
    stored !== null && stored.blockId === blockId
      ? stored
      : { blockId, part: null, tool: null, focus: null, labelling: null };
  const part = existing(body, state.part);
  const update = (change: Partial<Omit<PartsState, "blockId">>) =>
    setStored({ ...state, ...change });

  const add = (part: Mark | Area) => {
    const tool = toolOf(part);
    if (!run(addPart(blockId, part))) {
      update({ tool: null });
      return;
    }
    const added: ImagePart =
      tool === "cover"
        ? { kind: "cover", index: body.covers.length }
        : { kind: "mark", index: body.marks.length };
    announce(`${toolNames[tool]} added`, "polite");
    const labelling =
      tool === "label" ? { index: added.index, text: newLabelText } : null;
    labellingRef.current = labelling;
    update({ part: added, focus: added, tool: null, labelling });
  };

  const remove = (removed: ImagePart) => {
    const name = partName(body, removed);
    if (!run(removePart(blockId, removed))) return;
    announce(`${name} removed`, "polite");
    const left =
      (removed.kind === "cover" ? body.covers.length : body.marks.length) - 1;
    const next: ImagePart | null =
      left === 0
        ? null
        : { kind: removed.kind, index: Math.min(removed.index, left - 1) };
    update({ part: next, focus: next, labelling: null });
    if (next === null) onLeave(blockId);
  };

  const markChange = (
    change: Parameters<typeof changeMark>[2],
    message: (name: string) => string,
  ) => {
    if (part?.kind !== "mark") return false;
    const name = partName(body, part);
    if (!run(changeMark(blockId, part.index, change))) return false;
    announce(message(name), "polite");
    return true;
  };

  const endLabel = () => {
    const labelling = labellingRef.current;
    if (labelling === null) return;
    labellingRef.current = null;
    const labelPart: ImagePart = { kind: "mark", index: labelling.index };
    update({ labelling: null, part: labelPart, focus: labelPart });
    const mark = body.marks[labelling.index];
    if (mark === undefined || labelling.text === mark.text) return;
    if (run(changeMark(blockId, labelling.index, { text: labelling.text })))
      announce(`${partName(body, labelPart)} words changed`, "polite");
  };

  const overlay = (
    <ImagePartsOverlay
      at={at}
      blockId={blockId}
      body={body}
      focusRequest={state.focus}
      frame={frame}
      labelling={state.labelling}
      onShift={(changed, how, delta) => {
        if (run(shiftPart(blockId, changed, how, delta, at.grid)))
          announce(`${partName(body, changed)} ${how}`, "polite");
        update({ part: changed, focus: changed });
      }}
      onDraw={add}
      onEndLabel={endLabel}
      onLabelText={(text) => {
        const labelling = labellingRef.current;
        if (labelling === null) return;
        labellingRef.current = { ...labelling, text };
        update({ labelling: labellingRef.current });
      }}
      onLeave={() => {
        update({ part: null, focus: null });
        onLeave(blockId);
      }}
      onRemove={remove}
      onSelect={(selected) => {
        if (part?.kind !== selected.kind || part.index !== selected.index)
          update({ part: selected, focus: null });
      }}
      onStartLabel={(index) => {
        const mark = body.marks[index];
        if (mark === undefined) return;
        labellingRef.current = { index, text: mark.text };
        update({ labelling: labellingRef.current });
      }}
      drawnStep={shownStep - 1}
      scale={scale}
      selected={part}
      tool={state.tool}
    />
  );
  const tools = (
    <ImageTools
      body={body}
      onAdd={(tool) => add(newPart(tool, middleArea(at.shown)))}
      onColor={(color) =>
        markChange(
          { color },
          (name) => `${name} now ${colorNames[color].toLowerCase()}`,
        )
      }
      onDelete={() => {
        if (part !== null) remove(part);
      }}
      onStep={(step) => {
        if (
          markChange({ step }, (name) =>
            step === 0
              ? `${name} always shown`
              : `${name} shown from step ${step}`,
          ) &&
          step > 0
        )
          onShowStep(viewOfStep(step));
      }}
      onTool={(tool) => update({ tool })}
      part={part}
      slide={slide}
      tool={state.tool}
    />
  );
  return { overlay, tools };
}
