import {
  type DiagramBlock,
  readFlowchart,
  type Slide,
} from "@cartulary/slide-kit";
import { reportBuilderTestId } from "@cartulary/ui-contracts";
import { useEffect, useId, useLayoutEffect, useMemo, useRef } from "react";
import { Button } from "../../shared/controls/controls";

import { useBuilder } from "../builderContext";
import type { DeckEdit } from "../model/DeckController";
import { dropGonePlacements, setDiagramMermaid } from "../model/deckEdits";
import {
  diagramDrawKey,
  type SlideViewReport,
  smallTextLimit,
} from "../view/slideViewController";
import { moveBlockToNewSlide, movingGivesRoom } from "./blockEdits";
import { diagramFaultAnnouncement, diagramFaultMessage } from "./diagramFaults";

const smallTextMessage = "This diagram's text will print small.";
const splitLabel = "Move to new slide";

/**
 * A diagram block's Mermaid text (design §13.2): the reason it is not drawn,
 * the first line that keeps a flowchart from being edited as a drawing, and
 * the small-text caution with its split. The drawing is the slide's on the
 * canvas beside the drawer, which follows the text as it changes.
 */
export function DiagramEditor({
  slide,
  block,
  report,
  edit,
}: {
  readonly slide: Slide;
  readonly block: DiagramBlock;
  readonly report: SlideViewReport | null;
  readonly edit: (edit: DeckEdit) => boolean;
}) {
  const { announce } = useBuilder();
  const textId = useId();
  const errorId = useId();
  const blockId = block.block_id;
  const fault = report?.diagrams.get(blockId)?.fault ?? null;
  const smallText = report?.smallText.get(blockId);
  const small = smallText !== undefined && smallText < smallTextLimit;
  const mermaid = block.diagram.mermaid;
  const drawn = report?.diagrams.get(blockId);
  // The drawing is of the text as it is now.
  const drawnNow =
    drawn?.fault === null &&
    drawn.places != null &&
    drawn.drawnKey === diagramDrawKey(block.diagram)
      ? drawn
      : null;
  // A flowchart the drawing editor cannot read in full, or reads otherwise
  // than Mermaid drew it as the frame found (REQ-RC-141), is edited as text
  // only; the line named is the first it cannot read. No announcement.
  const reading = useMemo(() => readFlowchart(mermaid), [mermaid]);
  const unread = reading.ok
    ? (drawnNow?.misreadLine ?? null)
    : reading.reason !== "not_flowchart"
      ? reading.line
      : null;
  const canSplit = movingGivesRoom(slide, blockId);

  // REQ-RC-141: once the analyst leaves the text, a box the text no longer
  // holds loses its hand placement, in the typing's undo step. The boxes come
  // from the reader, or from the drawing when it is of this text; while
  // neither knows them, as for text that does not parse, every placement
  // stays. The text is left by moving focus away, or by the drawer closing
  // or turning to another block, which removes the field without a blur.
  const typed = useRef(false);
  const leaveText = () => {
    typed.current = false;
    const boxes = reading.ok
      ? new Set(reading.chart.boxes.map((box) => box.id))
      : reading.reason === "not_flowchart"
        ? new Set<string>()
        : drawnNow?.places != null
          ? new Set(drawnNow.places.boxes.map((box) => box.id))
          : null;
    if (
      boxes !== null &&
      block.diagram.positions.some(({ box }) => !boxes.has(box))
    )
      edit((document) => dropGonePlacements(document, blockId, boxes));
  };
  const leaveOnRemoval = useRef(leaveText);
  leaveOnRemoval.current = leaveText;
  // A layout cleanup, so the deck still takes the edit while it closes.
  useLayoutEffect(
    () => () => {
      if (typed.current) leaveOnRemoval.current();
    },
    [],
  );

  // §14.2: once per new error, not per keystroke; once per small-text episode.
  const announcedFault = useRef<string | null>(null);
  const faultAnnouncement = fault ? diagramFaultAnnouncement(fault) : null;
  useEffect(() => {
    if (
      faultAnnouncement !== null &&
      announcedFault.current !== faultAnnouncement
    )
      announce(faultAnnouncement, "polite");
    announcedFault.current = faultAnnouncement;
  }, [announce, faultAnnouncement]);
  const smallAnnouncement = small
    ? canSplit
      ? `${smallTextMessage} ${splitLabel} is available.`
      : smallTextMessage
    : null;
  const announcedSmall = useRef(false);
  useEffect(() => {
    if (smallAnnouncement === null) {
      announcedSmall.current = false;
    } else if (!announcedSmall.current) {
      announcedSmall.current = true;
      announce(smallAnnouncement, "polite");
    }
  }, [announce, smallAnnouncement]);

  const split = () => {
    const placed: { position: string | null } = { position: null };
    const moved = edit(
      moveBlockToNewSlide(blockId, ({ slide: number, slides }) => {
        placed.position = `Slide ${number} of ${slides}`;
      }),
    );
    if (moved && placed.position !== null) announce(placed.position, "polite");
  };

  return (
    <div
      className="rb-block-section"
      data-testid={reportBuilderTestId("diagram-editor")}
    >
      <div className="rb-block-field">
        <label htmlFor={textId}>Mermaid text</label>
        <textarea
          aria-describedby={fault ? errorId : undefined}
          aria-invalid={fault ? true : undefined}
          className="rb-textarea rb-block-mermaid"
          data-testid={reportBuilderTestId("diagram-text")}
          id={textId}
          onBlur={leaveText}
          onChange={(event) => {
            const value = event.target.value;
            if (edit((document) => setDiagramMermaid(document, blockId, value)))
              typed.current = true;
          }}
          spellCheck={false}
          value={block.diagram.mermaid}
        />
      </div>
      {fault ? (
        <p
          className="rb-error"
          data-testid={reportBuilderTestId("diagram-error")}
          id={errorId}
        >
          {diagramFaultMessage(fault)}
        </p>
      ) : null}
      {fault === null && unread !== null ? (
        <p
          className="rb-muted"
          data-testid={reportBuilderTestId("diagram-text-only")}
        >
          Edited as text only: the drawing editor cannot read line {unread}.
        </p>
      ) : null}
      {small ? (
        <div
          className="rb-caution rb-block-caution"
          data-testid={reportBuilderTestId("diagram-small-text")}
        >
          <p>{smallTextMessage}</p>
          {canSplit ? (
            <Button
              tone="secondary"
              data-testid={reportBuilderTestId("diagram-split")}
              onClick={split}
            >
              {splitLabel}
            </Button>
          ) : null}
        </div>
      ) : null}
    </div>
  );
}
