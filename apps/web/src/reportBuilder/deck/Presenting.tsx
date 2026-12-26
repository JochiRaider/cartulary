// Presenting (Design §13.2): the deck full screen from the selected slide,
// one slide at a time with its steps in order, drawn by the slide kit.
// Speaker notes are not shown. The Fullscreen API takes the container when
// the browser allows it; otherwise the container covers the window.
//
// The presentation is all that is on screen, and a presenter cannot see
// which element has focus. So it owns the keyboard for as long as it is
// mounted: its keys are heard on the document, wherever focus is, and Tab
// leaves focus on the slide.

import type { Slide } from "@cartulary/slide-kit";
import { reportBuilderTestId } from "@cartulary/ui-contracts";
import { useEffect, useLayoutEffect, useRef, useState } from "react";
import { createPortal } from "react-dom";

import { reportBuilderRootClassName } from "../builderStyles";
import { SlideView } from "../view/SlideView";
import type { SlideViewContext } from "../view/slideViewContext";
import {
  nextPlace,
  type PresentPlace,
  previousPlace,
  slidePosition,
} from "./deckNavigation";
import { presentingClassName } from "./openDeckStyles";

export interface PresentingProps {
  readonly slides: readonly Slide[];
  /** The slide presenting starts from, at its first step. */
  readonly start: number;
  readonly context: SlideViewContext;
  readonly announce: (message: string) => void;
  /** Leaves presenting; the caller returns focus to Present. */
  readonly onLeave: () => void;
}

const advanceKeys = new Set(["ArrowRight", " ", "Spacebar", "PageDown"]);
const backKeys = new Set(["ArrowLeft", "PageUp"]);

/** The place shown: another analyst's change may remove slides meanwhile. */
function shownPlace(slides: readonly Slide[], place: PresentPlace) {
  const last = Math.max(0, slides.length - 1);
  return place.slide > last ? { slide: last, step: 1 } : place;
}

export function Presenting({
  slides,
  start,
  context,
  announce,
  onLeave,
}: PresentingProps) {
  const [place, setPlace] = useState<PresentPlace>({ slide: start, step: 1 });
  const containerRef = useRef<HTMLElement>(null);
  const leaveRef = useRef(onLeave);
  leaveRef.current = onLeave;
  const shown = shownPlace(slides, place);
  const slide = slides[shown.slide];
  const slidesRef = useRef(slides);
  slidesRef.current = slides;

  const announced = useRef(shown.slide);
  useEffect(() => {
    if (announced.current === shown.slide) return;
    announced.current = shown.slide;
    announce(slidePosition(shown.slide, slides.length));
  }, [announce, shown.slide, slides.length]);

  useLayoutEffect(() => {
    const container = containerRef.current;
    if (container === null) return;
    container.focus();
    let entered = false;
    const changed = () => {
      if (document.fullscreenElement === container) entered = true;
      // The browser left full screen (its own Escape): presenting ends too.
      else if (entered) leaveRef.current();
    };
    const onKey = (event: KeyboardEvent) => {
      // Keys pressed while presenting stay here: no shortcut of the deck
      // behind it applies.
      event.stopPropagation();
      if (event.key === "Escape") {
        event.preventDefault();
        leaveRef.current();
        return;
      }
      if (event.key === "Tab") {
        event.preventDefault();
        container.focus();
        return;
      }
      const move = advanceKeys.has(event.key)
        ? nextPlace
        : backKeys.has(event.key)
          ? previousPlace
          : null;
      if (move === null) return;
      event.preventDefault();
      setPlace((current) =>
        move(slidesRef.current, shownPlace(slidesRef.current, current)),
      );
    };
    document.addEventListener("fullscreenchange", changed);
    document.addEventListener("keydown", onKey, true);
    try {
      const request = container.requestFullscreen?.();
      // A refusal keeps the window-covering container.
      void request?.catch(() => {});
    } catch {
      // Refused synchronously: the container still covers the window.
    }
    return () => {
      document.removeEventListener("fullscreenchange", changed);
      document.removeEventListener("keydown", onKey, true);
      if (document.fullscreenElement === container)
        void document.exitFullscreen?.().catch(() => {});
    };
  }, []);

  return createPortal(
    <section
      ref={containerRef}
      aria-label="Presenting"
      className={`${reportBuilderRootClassName} ${presentingClassName}`}
      data-testid={reportBuilderTestId("presenting")}
      tabIndex={-1}
    >
      {slide === undefined ? null : (
        <SlideView
          context={context}
          slide={slide}
          step={shown.step - 1}
          mode="present"
        />
      )}
    </section>,
    document.body,
  );
}
