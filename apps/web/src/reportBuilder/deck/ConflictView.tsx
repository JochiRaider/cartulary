// Both versions of a slide that changed here and in the saved deck, side by
// side at the same scale, with one action to keep each (Design §13.2), and
// both titles of a deck renamed here and in the saved deck, the same way
// (REQ-RC-141: nothing is dropped without the analyst seeing it).

import { type Slide, slideStepCount } from "@cartulary/slide-kit";
import {
  reportBuilderSlideTestId,
  reportBuilderTestId,
} from "@cartulary/ui-contracts";
import type { ReactNode } from "react";

import { SlideView } from "../view/SlideView";
import type { SlideViewContext } from "../view/slideViewContext";

export interface ConflictViewProps {
  readonly slideId: string;
  /** This browser's side; `null` when this browser deleted the slide. */
  readonly mine: Slide | null;
  /** The saved deck's side; `null` when the saved deck deleted the slide. */
  readonly theirs: Slide | null;
  readonly context: SlideViewContext;
  /** False when the deck cannot be edited now: both sides show, no picks. */
  readonly writable: boolean;
  readonly onKeepMine: () => void;
  readonly onKeepTheirs: () => void;
}

function Side({
  heading,
  slide,
  absent,
  context,
  action,
}: {
  readonly heading: string;
  readonly slide: Slide | null;
  readonly absent: string;
  readonly context: SlideViewContext;
  readonly action: ReactNode;
}) {
  return (
    <section aria-label={heading} className="rb-conflict-side">
      <h3>{heading}</h3>
      <div className="rb-conflict-slide">
        {slide === null ? (
          <p className="rb-muted">{absent}</p>
        ) : (
          <SlideView
            context={context}
            slide={slide}
            step={slideStepCount(slide) - 1}
          />
        )}
      </div>
      {action}
    </section>
  );
}

export interface TitleConflictViewProps {
  /** This browser's title. */
  readonly mine: string;
  /** The saved deck's title, which the deck holds until the analyst picks. */
  readonly theirs: string;
  /** False when the deck cannot be edited now: both titles show, no picks. */
  readonly writable: boolean;
  readonly onKeepMine: () => void;
  readonly onKeepTheirs: () => void;
}

function TitleSide({
  heading,
  title,
  action,
}: {
  readonly heading: string;
  readonly title: string;
  readonly action: ReactNode;
}) {
  return (
    <section aria-label={heading} className="rb-conflict-side">
      <h3>{heading}</h3>
      <p className="rb-title-conflict-text">
        {title === "" ? "Untitled deck" : title}
      </p>
      {action}
    </section>
  );
}

export function TitleConflictView({
  mine,
  theirs,
  writable,
  onKeepMine,
  onKeepTheirs,
}: TitleConflictViewProps) {
  const keep = (label: string, onClick: () => void) =>
    writable ? (
      <div className="rb-toolbar">
        <button className="rb-button" type="button" onClick={onClick}>
          {label}
        </button>
      </div>
    ) : null;
  return (
    <section
      aria-label="Pick a title for this deck"
      className="rb-title-conflict"
    >
      <p className="rb-conflict">
        This deck was renamed here and in the saved deck.
      </p>
      <div className="rb-conflict-sides">
        <TitleSide
          action={keep("Keep my title", onKeepMine)}
          heading="Your title"
          title={mine}
        />
        <TitleSide
          action={keep("Keep the saved title", onKeepTheirs)}
          heading="Saved title"
          title={theirs}
        />
      </div>
    </section>
  );
}

export function ConflictView({
  slideId,
  mine,
  theirs,
  context,
  writable,
  onKeepMine,
  onKeepTheirs,
}: ConflictViewProps) {
  return (
    <section
      aria-label="Pick a version of this slide"
      className="rb-conflict-view"
      data-testid={reportBuilderTestId("conflict-view")}
    >
      <p className="rb-conflict">
        This slide changed here and in the saved deck.
      </p>
      <div className="rb-conflict-sides">
        <Side
          absent="You deleted this slide."
          action={
            writable ? (
              <div className="rb-toolbar">
                <button
                  className="rb-button"
                  data-testid={reportBuilderSlideTestId(slideId, "keep-mine")}
                  type="button"
                  onClick={onKeepMine}
                >
                  Keep mine
                </button>
              </div>
            ) : null
          }
          context={context}
          heading="Your version"
          slide={mine}
        />
        <Side
          absent="The saved deck deleted this slide."
          action={
            writable ? (
              <div className="rb-toolbar">
                <button
                  className="rb-button"
                  data-testid={reportBuilderSlideTestId(slideId, "keep-theirs")}
                  type="button"
                  onClick={onKeepTheirs}
                >
                  Keep theirs
                </button>
              </div>
            ) : null
          }
          context={context}
          heading="Saved version"
          slide={theirs}
        />
      </div>
    </section>
  );
}
