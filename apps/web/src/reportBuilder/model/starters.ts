// The seven starters of Design §13.2 (tracker BR-6.3, BR-6.4), drawn from the
// shapes of the shared test decks. A starter is ordinary content: its slides
// get fresh IDs every time, and nothing in a document records a starter.
// Image blocks need an evidence record (Table 7-F3), so a starter leaves an
// empty column where the analyst places screenshots from the picker.

import type {
  Block,
  Column,
  DeckDocument,
  Row,
  Slide,
} from "@cartulary/slide-kit";
import { deckSchemaID } from "@cartulary/slide-kit";
import { blankSlide, type IdSource, withFreshIDs } from "./deckEdits";
import { readTyped } from "./slideText";

export const starterNames = [
  "full_map",
  "key_step",
  "before_after",
  "overlap",
  "sequence",
  "text",
  "blank",
] as const;
export type StarterName = (typeof starterNames)[number];
export const starterLabels: Readonly<Record<StarterName, string>> = {
  full_map: "Full map",
  key_step: "Key step with evidence",
  before_after: "Before and after",
  overlap: "Overlap",
  sequence: "Sequence",
  text: "Text",
  blank: "Blank",
};

// Templates use placeholder IDs; every use replaces them.
const common = (height: number | null) => ({
  block_id: "b",
  height,
  step: 0,
  dimmed: false,
  sources: [],
});
// A starter's text is written as it would be typed in a text block's box.
const text = (typed: string, size: "small" | "normal" = "normal"): Block => ({
  ...common(null),
  kind: "text",
  text: { content: readTyped(typed), size },
  diagram: null,
  image: null,
});
const diagram = (mermaid: string): Block => ({
  ...common(1),
  kind: "diagram",
  text: null,
  diagram: { mermaid, positions: [], reveals: [], dimmed_boxes: [], marks: [] },
  image: null,
});
const column = (width: number, ...blocks: Block[]): Column => ({
  width,
  blocks,
});
const row = (height: number | null, ...columns: Column[]): Row => ({
  height,
  columns,
});
const slide = (title: string, ...rows: Row[]): Slide => ({
  slide_id: "s",
  title,
  notes: "",
  rows,
});

const mapDiagram = `flowchart TB
  subgraph outside[Outside]
    ATT([Attacker])
  end
  subgraph inside[Inside]
    H1[First host]
    H2[Second host]
    SRV[(Server)]
  end
  ATT e1@-->|1| H1
  H1 e2@-->|2| H2
  H2 e3@==>|3| SRV
`;
const keyStepDiagram = `flowchart TB
  H1["First host"]
  KEY{{"The key step"}}
  SRV["What it reached"]
  H1 a1@--> KEY
  KEY a2@==>|"1"| SRV
`;
const seenSequence = `sequenceDiagram
  participant A as Attacker
  participant H as First host
  participant R as Responders
  A->>H: First access
  H-->>R: Alert
  R-xH: Access removed
`;
const happeningSequence = `sequenceDiagram
  participant A as Attacker
  participant H as First host
  participant S as Server
  A->>H: First access
  par
    H->>S: Second way in
  and
    H-->>A: Data leaves
  end
`;
const overlapChart = `gantt
  dateFormat YYYY-MM-DD HH:mm
  axisFormat %d %b
  section Attacker
    First access :crit, a1, 2026-01-01 09:00, 2026-01-02 12:00
    Data copied out :crit, a2, 2026-01-02 12:00, 2026-01-03 08:00
  section Response
    Investigation :active, r1, 2026-01-01 18:00, 2026-01-03 12:00
`;
const sequenceDiagram = `sequenceDiagram
  autonumber
  actor A as Attacker
  participant H as First host
  participant S as Server
  A->>H: First access
  H->>S: Next step
  S-->>A: What left
`;

const fullMap = () =>
  slide(
    "How it happened, from first access to recovery",
    row(
      1,
      column(
        8,
        diagram(mapDiagram),
        text(
          ":swatch[Compromised]{.red} :swatch[Attempt failed]{.dashed} :swatch[Response]{.blue}",
          "small",
        ),
      ),
      column(
        4,
        text(
          "- :badge[1]{.red} First access\n- :badge[2]{.red} Next step\n- :badge[3]{.red} What it reached",
          "small",
        ),
      ),
    ),
  );
const keyStep = () =>
  slide(
    "The step that mattered most",
    row(1, column(6, diagram(keyStepDiagram)), column(6)),
    row(
      null,
      column(
        12,
        text(
          ":seg[Day 1]{.grey} :seg[Day 2: the key step]{.red} :seg[Day 3]{.grey}",
        ),
      ),
    ),
  );
const beforeAfter = () =>
  slide(
    "What we saw, and what was really happening",
    row(
      1,
      column(6, text(":badge[What we saw]{.blue}"), diagram(seenSequence)),
      column(
        6,
        text(":badge[What was really happening]{.red}"),
        diagram(happeningSequence),
      ),
    ),
  );
const beforeAfterDeck = () => [
  slide(
    "What we saw",
    row(
      1,
      column(7, diagram(seenSequence)),
      column(5, text(":badge[What we saw]{.blue}")),
    ),
  ),
  slide(
    "What was really happening",
    row(
      1,
      column(7, diagram(happeningSequence)),
      column(5, text(":badge[What was really happening]{.red}")),
    ),
  ),
];
const overlap = () =>
  slide("What overlapped in time", row(1, column(12, diagram(overlapChart))));
const sequence = () =>
  slide(
    "What happened, in order",
    row(
      1,
      column(9, diagram(sequenceDiagram)),
      column(3, text("- First point\n- Second point", "small")),
    ),
  );
const textOnly = () =>
  slide(
    "What we changed",
    row(
      null,
      column(6, text("Done\n- One change\n- Another change")),
      column(6, text("Still open\n1. One question\n2. Another question")),
    ),
  );

const templates: Readonly<
  Record<StarterName, { slide: () => Slide; deck: () => Slide[] }>
> = {
  full_map: { slide: fullMap, deck: () => [fullMap()] },
  key_step: { slide: keyStep, deck: () => [keyStep()] },
  before_after: { slide: beforeAfter, deck: beforeAfterDeck },
  overlap: { slide: overlap, deck: () => [overlap()] },
  sequence: { slide: sequence, deck: () => [sequence()] },
  text: { slide: textOnly, deck: () => [textOnly()] },
  blank: { slide: blankSlide, deck: () => [blankSlide()] },
};

/** One starter slide with fresh IDs, for `addSlide` or a new deck. */
export function starterSlide(name: StarterName, ids: IdSource): Slide {
  return withFreshIDs(templates[name].slide(), new Set(), ids);
}

/** A whole starter deck with fresh IDs, for a create request. */
export function starterDeck(name: StarterName, ids: IdSource): DeckDocument {
  const taken = new Set<string>();
  return {
    schema_id: deckSchemaID,
    slides: templates[name]
      .deck()
      .map((each) => withFreshIDs(each, taken, ids)),
  };
}
