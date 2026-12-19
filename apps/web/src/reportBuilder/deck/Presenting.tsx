// Presenting (Design §13.2): the deck full screen from the selected slide,
// one slide at a time with its steps in order, drawn by the slide kit.
// Speaker notes are not shown. The Fullscreen API takes the container when
// the browser allows it; otherwise the container covers the window.

import type { Slide } from "@cartulary/slide-kit";
import { reportBuilderTestId } from "@cartulary/ui-contracts";
import {
  type KeyboardEvent,
  useCallback,
  useEffect,
  useLayoutEffect,
  useRef,
  useState,
} from "react";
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
  const last = Math.max(0, slides.length - 1);
  // Another analyst's change may remove slides while presenting.
  const shown = place.slide > last ? { slide: last, step: 1 } : place;
  const slide = slides[shown.slide];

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
    document.addEventListener("fullscreenchange", changed);
    try {
      const request = container.requestFullscreen?.();
      // A refusal keeps the window-covering container.
      void request?.catch(() => {});
    } catch {
      // Refused synchronously: the container still covers the window.
    }
    return () => {
      document.removeEventListener("fullscreenchange", changed);
      if (document.fullscreenElement === container)
        void document.exitFullscreen?.().catch(() => {});
    };
  }, []);

  const onKeyDown = useCallback(
    (event: KeyboardEvent<HTMLElement>) => {
      // Keys pressed while presenting stay here: no shortcut of the deck
      // behind it applies.
      event.stopPropagation();
      if (event.key === "Escape") {
        event.preventDefault();
        leaveRef.current();
        return;
      }
      const move = advanceKeys.has(event.key)
        ? nextPlace
        : backKeys.has(event.key)
          ? previousPlace
          : null;
      if (move === null) return;
      event.preventDefault();
      setPlace(move(slides, shown));
    },
    [slides, shown],
  );

  return createPortal(
    <section
      ref={containerRef}
      aria-label="Presenting"
      className={`${reportBuilderRootClassName} ${presentingClassName}`}
      data-testid={reportBuilderTestId("presenting")}
      tabIndex={-1}
      onKeyDown={onKeyDown}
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
