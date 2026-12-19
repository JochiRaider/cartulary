import {
  deckBlocks,
  type Slide,
  slideHeight,
  slideWidth,
} from "@cartulary/slide-kit";
import { useLayoutEffect, useRef, useState } from "react";

import { slideImageKey } from "./slideImageStore";
import type { SlideViewContext } from "./slideViewContext";
import {
  createSlideViewController,
  type SlideViewController,
  type SlideViewMode,
  type SlideViewReport,
  thumbnailPause,
} from "./slideViewController";

const ignoreReport = () => {};

/**
 * One slide at one step, drawn by the slide kit at the slide's own
 * proportions and scaled to fit the region this component fills (design
 * §13.2). The kit lays the slide out at 1280 by 720 pixels; only the drawn
 * result is scaled.
 *
 * A thumbnail (`mode="thumbnail"`) draws nothing until its region first comes
 * into view, then keeps its drawing when it leaves. It shows its first slide
 * at once and image changes at once. Other changes wait for thumbnailPause.
 * A thumbnail never reports.
 */
export function SlideView({
  context,
  slide,
  step,
  mode = "canvas",
  onReport,
}: {
  readonly context: SlideViewContext;
  readonly slide: Slide;
  readonly step: number;
  readonly mode?: SlideViewMode;
  readonly onReport?: (report: SlideViewReport) => void;
}) {
  const regionRef = useRef<HTMLDivElement>(null);
  const hostRef = useRef<HTMLDivElement>(null);
  const reportRef = useRef(onReport);
  reportRef.current = onReport;
  const [controller, setController] = useState<SlideViewController | null>(
    null,
  );
  const [scale, setScale] = useState(0);
  // Whether the region has come into view; without IntersectionObserver it
  // counts as in view.
  const [seen, setSeen] = useState(
    () => typeof IntersectionObserver === "undefined",
  );
  const visible = mode !== "thumbnail" || seen;
  // The controller that has shown a slide.
  const shownImages = useRef("");
  const shownRef = useRef<SlideViewController | null>(null);

  useLayoutEffect(() => {
    const region = regionRef.current;
    if (visible || !region) return;
    const observer = new IntersectionObserver((entries) => {
      if (entries.some((entry) => entry.isIntersecting)) setSeen(true);
    });
    observer.observe(region);
    return () => observer.disconnect();
  }, [visible]);

  useLayoutEffect(() => {
    const host = hostRef.current;
    if (!host || !visible) return;
    const root = host.shadowRoot ?? host.attachShadow({ mode: "open" });
    const created = createSlideViewController(
      context,
      root,
      mode !== "thumbnail"
        ? (report) => reportRef.current?.(report)
        : ignoreReport,
      { mode },
    );
    setController(created);
    return () => created.dispose();
  }, [context, mode, visible]);

  useLayoutEffect(() => {
    if (!controller) return;
    // Covers and crops are privacy-sensitive even within the typing delay.
    const images = JSON.stringify(
      deckBlocks(slide).flatMap((block) =>
        block.kind === "image"
          ? [[block.block_id, slideImageKey(block.image)]]
          : [],
      ),
    );
    if (
      mode !== "thumbnail" ||
      shownRef.current !== controller ||
      images !== shownImages.current
    ) {
      shownImages.current = images;
      shownRef.current = controller;
      controller.show(slide, step);
      return;
    }
    const timer = setTimeout(
      () => controller.show(slide, step),
      thumbnailPause,
    );
    return () => clearTimeout(timer);
  }, [controller, mode, slide, step]);

  useLayoutEffect(() => {
    const region = regionRef.current;
    if (!region) return;
    const fitRegion = () =>
      setScale(
        Math.min(
          region.clientWidth / slideWidth,
          region.clientHeight / slideHeight,
        ),
      );
    fitRegion();
    const observer = new ResizeObserver(fitRegion);
    observer.observe(region);
    return () => observer.disconnect();
  }, []);

  return (
    <div
      ref={regionRef}
      style={{
        display: "flex",
        alignItems: "center",
        justifyContent: "center",
        width: "100%",
        height: "100%",
        minWidth: 0,
        minHeight: 0,
        overflow: "hidden",
      }}
    >
      <div
        style={{
          position: "relative",
          flex: "none",
          width: slideWidth * scale,
          height: slideHeight * scale,
        }}
      >
        <div
          ref={hostRef}
          style={{
            position: "absolute",
            left: 0,
            top: 0,
            width: slideWidth,
            height: slideHeight,
            transform: `scale(${scale})`,
            transformOrigin: "0 0",
          }}
        />
      </div>
    </div>
  );
}
