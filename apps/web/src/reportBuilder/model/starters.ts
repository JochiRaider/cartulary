// The seven starters of Design §13.2 (tracker BR-6.3, BR-6.4), drawn from the
// shapes of the shared test decks. A starter is ordinary content: its slides
// get fresh IDs every time, and nothing in a document records a starter.
// Image blocks need an evidence record (Table 7-F3), so a starter leaves an
// empty column where the analyst places screenshots from the picker.

import type {
  Block,
  Color,
  Column,
  DeckDocument,
  InlineItem,
  Row,
  Slide,
  TextNode,
} from "@cartulary/slide-kit";
import { deckSchemaID } from "@cartulary/slide-kit";
import { blankSlide, type IdSource, withFreshIDs } from "./deckEdits";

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
const text = (
  content: readonly TextNode[],
  size: "small" | "normal" = "normal",
): Block => ({
  ...common(null),
  kind: "text",
  text: { content: [...content], size },
  diagram: null,
  image: null,
});
const plain = (words: string): InlineItem => ({ kind: "plain", text: words });
const label = (
  kind: "badge" | "swatch",
  words: string,
  color: Color,
): InlineItem => ({ kind, text: words, color });
const line = (...items: InlineItem[]): TextNode => ({
  kind: "paragraph",
  lines: [items],
});
const list = (ordered: boolean, ...items: InlineItem[][]): TextNode => ({
  kind: "list",
  ordered,
  items: items.map((content, index) => ({
    marker: ordered ? `${index + 1}.` : "",
    content,
  })),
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
          [
            line(
              label("swatch", "Compromised", "red"),
              plain(" "),
              label("swatch", "Attempt failed", "dashed"),
              plain(" "),
              label("swatch", "Response", "blue"),
            ),
          ],
          "small",
        ),
      ),
      column(
        4,
        text(
          [
            list(
              false,
              [label("badge", "1", "red"), plain("First access")],
              [label("badge", "2", "red"), plain("Next step")],
              [label("badge", "3", "red"), plain("What it reached")],
            ),
          ],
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
        text([
          {
            kind: "strip",
            segments: [
              { text: "Day 1", color: "grey" },
              { text: "Day 2: the key step", color: "red" },
              { text: "Day 3", color: "grey" },
            ],
          },
        ]),
      ),
    ),
  );
const whatWeSaw = () => text([line(label("badge", "What we saw", "blue"))]);
const whatHappened = () =>
  text([line(label("badge", "What was really happening", "red"))]);
const beforeAfter = () =>
  slide(
    "What we saw, and what was really happening",
    row(
      1,
      column(6, whatWeSaw(), diagram(seenSequence)),
      column(6, whatHappened(), diagram(happeningSequence)),
    ),
  );
const beforeAfterDeck = () => [
  slide(
    "What we saw",
    row(1, column(7, diagram(seenSequence)), column(5, whatWeSaw())),
  ),
  slide(
    "What was really happening",
    row(1, column(7, diagram(happeningSequence)), column(5, whatHappened())),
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
      column(
        3,
        text(
          [list(false, [plain("First point")], [plain("Second point")])],
          "small",
        ),
      ),
    ),
  );
const textOnly = () =>
  slide(
    "What we changed",
    row(
      null,
      column(
        6,
        text([
          line(plain("Done")),
          list(false, [plain("One change")], [plain("Another change")]),
        ]),
      ),
      column(
        6,
        text([
          line(plain("Still open")),
          list(true, [plain("One question")], [plain("Another question")]),
        ]),
      ),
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
