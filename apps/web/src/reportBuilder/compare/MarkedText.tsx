// One text of a comparison (Design §13.2): the whole text as stored, with
// each run the other text lacks struck through or underlined in the text's
// own ink and named for assistive technology. A mark is a builder control,
// not slide content.

import type { TextRun } from "./textDifference";

export interface MarkedTextProps {
  readonly runs: readonly TextRun[];
  /** How a marked run is drawn. */
  readonly mark: "struck" | "underlined";
  /** The accessible name of each marked run. */
  readonly markName: string;
  /** Shown in place of a text that holds nothing. */
  readonly empty: string;
  /** Code text: Mermaid, drawn in the mono face with every character apart. */
  readonly mono?: boolean;
}

export function MarkedText({
  runs,
  mark,
  markName,
  empty,
  mono = false,
}: MarkedTextProps) {
  if (runs.length === 0)
    return <p className="rb-marked-text rb-muted">{empty}</p>;
  let offset = 0;
  return (
    <p className={`rb-marked-text${mono ? " rb-marked-text--mono" : ""}`}>
      {runs.map((run) => {
        const key = offset;
        offset += run.text.length;
        return run.marked ? (
          // A group is the one role that gives a run of text a name.
          // biome-ignore lint/a11y/useSemanticElements: fieldset is a form element, and del and ins take no name
          <span
            aria-label={markName}
            className={`rb-mark rb-mark--${mark}`}
            key={key}
            role="group"
          >
            {run.text}
          </span>
        ) : (
          <span key={key}>{run.text}</span>
        );
      })}
    </p>
  );
}
