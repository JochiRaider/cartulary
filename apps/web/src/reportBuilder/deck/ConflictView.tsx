// Both versions of a slide that changed here and in the saved deck, side by
// side at the same scale, with one action to keep each, and under them the
// list of what differs: the title, the speaker notes and each differing
// block, with the words or lines one version alone holds underlined (Design
// §13.2). Both titles of a deck renamed here and in the saved deck show the
// same way (REQ-RC-141: nothing is dropped without the analyst seeing it).

import { type Slide, slideStepCount } from "@cartulary/slide-kit";
import {
  reportBuilderSlideTestId,
  reportBuilderTestId,
} from "@cartulary/ui-contracts";
import { type ReactNode, useId, useMemo } from "react";
import { Button } from "../../shared/controls/controls";

import { blockPlaceName } from "../blockNames";
import { MarkedText } from "../compare/MarkedText";
import {
  type ComparedTexts,
  type SlideDifference,
  slideDifferences,
} from "../compare/slideDifferences";
import { textDifference } from "../compare/textDifference";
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

/** Both texts of one difference, each with what the other lacks underlined. */
function TextPair({
  texts,
  empty,
}: {
  readonly texts: ComparedTexts;
  readonly empty: string;
}) {
  const difference = useMemo(
    () => textDifference(texts.mine, texts.theirs, texts.unit),
    [texts.mine, texts.theirs, texts.unit],
  );
  const mono = texts.unit === "lines";
  return (
    <div className="rb-conflict-sides">
      <div className="rb-conflict-text">
        <p className="rb-muted">Your version</p>
        <MarkedText
          empty={empty}
          mark="underlined"
          markName="Only in your version"
          mono={mono}
          runs={difference.before}
        />
      </div>
      <div className="rb-conflict-text">
        <p className="rb-muted">Saved version</p>
        <MarkedText
          empty={empty}
          mark="underlined"
          markName="Only in the saved version"
          mono={mono}
          runs={difference.after}
        />
      </div>
    </div>
  );
}

const emptyTexts = {
  title: "No title",
  notes: "No notes",
  text: "No text",
  diagram: "No Mermaid text",
  image: "",
} as const;

function Difference({ difference }: { readonly difference: SlideDifference }) {
  if (difference.part !== "block")
    return (
      <>
        <h4>{difference.part === "title" ? "Title" : "Speaker notes"}</h4>
        <TextPair
          empty={emptyTexts[difference.part]}
          texts={difference.texts}
        />
      </>
    );
  const name = blockPlaceName(difference.kind, difference.place);
  // A block that differs in another way, or that one version alone holds, is
  // named without marks.
  if (difference.texts === null)
    return (
      <p>
        {difference.holds === "mine"
          ? `${name}, only in your version`
          : difference.holds === "theirs"
            ? `${name}, only in the saved version`
            : name}
      </p>
    );
  return (
    <>
      <h4>{name}</h4>
      <TextPair empty={emptyTexts[difference.kind]} texts={difference.texts} />
    </>
  );
}

/** What differs between the two versions, under their drawings. */
function Differences({
  mine,
  theirs,
}: {
  readonly mine: Slide;
  readonly theirs: Slide;
}) {
  const headingId = useId();
  const differences = useMemo(
    () => slideDifferences(mine, theirs),
    [mine, theirs],
  );
  return (
    <section
      aria-labelledby={headingId}
      className="rb-conflict-differences"
      data-testid={reportBuilderTestId("conflict-differences")}
    >
      <h3 id={headingId}>What differs</h3>
      {differences.length === 0 ? (
        <p className="rb-muted">
          The two versions hold the same title, notes and blocks. Their layout
          differs.
        </p>
      ) : (
        <ul>
          {differences.map((difference) => (
            <li
              key={
                difference.part === "block"
                  ? `block:${difference.blockId}`
                  : difference.part
              }
            >
              <Difference difference={difference} />
            </li>
          ))}
        </ul>
      )}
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
        <Button tone="secondary" onClick={onClick}>
          {label}
        </Button>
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
                <Button
                  tone="secondary"
                  data-testid={reportBuilderSlideTestId(slideId, "keep-mine")}
                  onClick={onKeepMine}
                >
                  Keep mine
                </Button>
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
                <Button
                  tone="secondary"
                  data-testid={reportBuilderSlideTestId(slideId, "keep-theirs")}
                  onClick={onKeepTheirs}
                >
                  Keep theirs
                </Button>
              </div>
            ) : null
          }
          context={context}
          heading="Saved version"
          slide={theirs}
        />
      </div>
      {/* A version in which the slide was deleted has no list. */}
      {mine !== null && theirs !== null ? (
        <Differences mine={mine} theirs={theirs} />
      ) : null}
    </section>
  );
}
