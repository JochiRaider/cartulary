// The drawer's controls for the selected block's content (design §13.2;
// Report Composition §§7, 9 and 10): what `Update` would change where a
// record the block copied from has changed, then the text size, the Mermaid
// editor, or the image's words, crop and covers. Its place, height and
// Delete are on the canvas. The drawer opens only for writers (design §13.2 viewers); its frame,
// heading, close button and Escape belong to the open deck.

import type { Slide } from "@cartulary/slide-kit";
import { reportBuilderTestId } from "@cartulary/ui-contracts";
import { useCallback, useId, useState } from "react";
import { FieldLabel } from "../../shared/controls/controls";
import type { RecordChange } from "../deck/recordChecks";
import type { DeckEdit } from "../model/DeckController";
import {
  type EditRefusal,
  setTextSize,
  type TextSize,
} from "../model/deckEdits";
import type { SlideViewReport } from "../view/slideViewController";
import { blockDrawerCssText } from "./blockDrawerStyles";
import { blockOnSlide } from "./blockEdits";
import { ChangedComparison } from "./ChangedComparison";
import type { RecordChoice } from "./ChangedMenu";
import { DiagramEditor } from "./DiagramEditor";
import { ImageControls } from "./ImageControls";

export interface BlockDrawerProps {
  readonly slide: Slide;
  readonly blockId: string;
  readonly change: (edit: DeckEdit) => EditRefusal | null;
  /** The live view's latest report for the slide, or null before one. */
  readonly report: SlideViewReport | null;
  /** Opens the screenshot picker to choose another image for the block. */
  readonly onReplaceImage: (blockId: string) => void;
  /** The block's changed records; `Update` and `Keep mine` act on one. */
  readonly changes?: readonly RecordChange[];
  readonly onRecordChoice?: (recordId: string, choice: RecordChoice) => void;
}

const textSizes: readonly { readonly size: TextSize; readonly name: string }[] =
  [
    { size: "small", name: "Small" },
    { size: "normal", name: "Normal" },
    { size: "large", name: "Large" },
  ];

export function BlockDrawer(props: BlockDrawerProps) {
  const {
    slide,
    blockId,
    change,
    report,
    onReplaceImage,
    changes,
    onRecordChoice,
  } = props;
  const id = useId();
  const block = blockOnSlide(slide, blockId);
  // A refusal's message, or a field's, until the next change goes through,
  // for the block it was given for.
  const [status, setStatus] = useState({ blockId, message: "" });
  const notice = useCallback(
    (message: string) => setStatus({ blockId, message }),
    [blockId],
  );
  const edit = useCallback(
    (deckEdit: DeckEdit) => {
      const refusal = change(deckEdit);
      notice(refusal?.message ?? "");
      return refusal === null;
    },
    [change, notice],
  );

  return (
    <div
      className="rb-block-drawer"
      data-testid={reportBuilderTestId("block-controls")}
    >
      <style>{blockDrawerCssText}</style>
      {block === null ? (
        <p className="rb-muted">This block is no longer on this slide.</p>
      ) : (
        <>
          {changes !== undefined && onRecordChoice !== undefined ? (
            <ChangedComparison changes={changes} onChoose={onRecordChoice} />
          ) : null}
          {block.kind === "diagram" ? (
            <DiagramEditor
              block={block}
              edit={edit}
              key={blockId}
              report={report}
              slide={slide}
            />
          ) : null}
          {block.kind === "image" ? (
            <ImageControls
              block={block}
              edit={edit}
              key={blockId}
              notice={notice}
              onReplaceImage={onReplaceImage}
              report={report}
              slide={slide}
            />
          ) : null}
          {block.kind === "text" ? (
            <div className="rb-block-field">
              <FieldLabel htmlFor={`${id}-size`}>Text size</FieldLabel>
              <select
                className="rb-select"
                id={`${id}-size`}
                onChange={(event) => {
                  const size = event.target.value as TextSize;
                  edit((document) => setTextSize(document, blockId, size));
                }}
                value={block.text.size}
              >
                {textSizes.map(({ size, name }) => (
                  <option key={size} value={size}>
                    {name}
                  </option>
                ))}
              </select>
            </div>
          ) : null}
        </>
      )}
      <p className="rb-block-status" role="status">
        {status.blockId === blockId ? status.message : ""}
      </p>
    </div>
  );
}
