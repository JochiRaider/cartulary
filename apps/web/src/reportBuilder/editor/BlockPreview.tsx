import { deckLimits, type ImageBlock } from "@cartulary/slide-kit";
import { useMemo } from "react";

import { useBuilder } from "../builderContext";
import { SlideView } from "../view/SlideView";
import type { SlideViewReport } from "../view/slideViewController";
import { oneBlockSlide } from "./blockEdits";

/**
 * The selected image block alone on a slide at full width, drawn by the live
 * view at its last step so its crop, covers and marks show.
 */
export function BlockPreview({
  slideId,
  block,
  label,
  testId,
  hidden = false,
  onReport,
}: {
  readonly slideId: string;
  readonly block: ImageBlock;
  readonly label: string;
  readonly testId?: string;
  readonly hidden?: boolean;
  readonly onReport: (report: SlideViewReport) => void;
}) {
  const { slideView } = useBuilder();
  const slide = useMemo(() => oneBlockSlide(slideId, block), [slideId, block]);
  return (
    <div
      aria-label={label}
      className="rb-block-preview"
      data-testid={testId}
      hidden={hidden}
      role="img"
    >
      <SlideView
        context={slideView}
        onReport={onReport}
        slide={slide}
        step={deckLimits.step}
      />
    </div>
  );
}
