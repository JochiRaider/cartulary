import { describe, expect, it } from "vitest";

import {
  allowedDiagramType,
  checkDiagramKeywords,
  checkDiagramModel,
  checkDiagramPreamble,
  type DiagramType,
} from "./diagram-checks.ts";
import {
  deckMermaidProfile,
  releaseMermaidProfile,
} from "./mermaid-profile.ts";

const refused = (construct: string) => ({
  reason: "diagram_construct_refused",
  construct,
});

const many = <T>(count: number, item: (index: number) => T) =>
  Array.from({ length: count }, (_, index) => item(index));

describe("slide kit diagram checks", () => {
  it("allow flowchart, sequence, gantt, timeline and state and no other Mermaid type", () => {
    expect(deckMermaidProfile().layout).toBe("elk");
    expect(deckMermaidProfile({ placed: true }).layout).toBe(
      "cartulary-placed",
    );
    expect(releaseMermaidProfile().layout).toBe("elk");
    expect(allowedDiagramType("flowchart-v2")).toBe("flowchart");
    expect(allowedDiagramType("flowchart")).toBe("flowchart");
    expect(allowedDiagramType("sequence")).toBe("sequence");
    expect(allowedDiagramType("gantt")).toBe("gantt");
    expect(allowedDiagramType("timeline")).toBe("timeline");
    expect(allowedDiagramType("stateDiagram")).toBe("state");
    for (const other of [
      "flowchart-elk",
      "classDiagram",
      "class",
      "er",
      "pie",
      "mindmap",
      "journey",
      "gitGraph",
      "c4",
      "quadrantChart",
      "requirement",
      "sankey",
      "xychart",
      "block",
      "packet",
      "architecture",
      "kanban",
      "radar",
      "treemap",
      "__proto__",
      "constructor",
      "",
    ])
      expect(allowedDiagramType(other)).toBeNull();
  });

  it("refuse each Table 9-A construct by name before Mermaid draws", () => {
    expect(
      checkDiagramPreamble(
        '%%{init: {"securityLevel": "loose"}}%%\nflowchart LR\n  A --> B',
      ),
    ).toEqual(refused("directive"));
    expect(
      checkDiagramPreamble("flowchart LR\n  A --> B %%{init: {}}%%"),
    ).toEqual(refused("directive"));
    expect(
      checkDiagramPreamble(
        "\n---\nconfig:\n  htmlLabels: true\n---\nflowchart LR\n  A --> B",
      ),
    ).toEqual(refused("front_matter"));
    expect(checkDiagramPreamble("flowchart LR\n  A --> B")).toBeNull();

    const cases: [DiagramType, string, string][] = [
      [
        "flowchart",
        'flowchart LR\n  A --> B\n  click A "https://example.invalid"',
        "click",
      ],
      [
        "flowchart",
        'flowchart LR\n  A --> B\n  click A href "https://example.invalid"',
        "href",
      ],
      ["flowchart", "flowchart LR\n  A --> B\n  click A call alert()", "call"],
      [
        "flowchart",
        'flowchart LR\n  A --> B; href A "https://example.invalid"',
        "href",
      ],
      ["flowchart", "flowchart LR\n  A --> B\n  call A()", "call"],
      [
        "flowchart",
        "flowchart LR\n  A --> B\n  classDef c fill:url(#x)",
        "url",
      ],
      [
        "flowchart",
        "flowchart LR\n  A --> B\n  style A fill:url(https://example.invalid/a.png)",
        "url",
      ],
      [
        "flowchart",
        "flowchart LR\n  A --> B\n  linkStyle 0 stroke:url(#x)",
        "url",
      ],
      [
        "sequence",
        "sequenceDiagram\n  Alice->>Bob: Hi\n  link Alice: Home @ https://example.invalid",
        "link",
      ],
      [
        "sequence",
        'sequenceDiagram\n  Alice->>Bob: Hi\n  LINKS Alice: {"Home": "https://example.invalid"}',
        "links",
      ],
      [
        "gantt",
        "gantt\n  dateFormat YYYY-MM-DD\n  Task :t1, 2026-11-03, 1d\n  Click t1 href https://example.invalid",
        "href",
      ],
      [
        "gantt",
        "gantt\n  dateFormat YYYY-MM-DD\n  Task :t1, 2026-11-03, 1d\n  click t1 call run()",
        "call",
      ],
      [
        "state",
        'stateDiagram-v2\n  A --> B\n  CLICK A href "https://example.invalid"',
        "href",
      ],
      ["state", "stateDiagram-v2\n  A --> B\n  classDef c fill:url(#x)", "url"],
      ["state", "stateDiagram-v2\n  A --> B; style A fill:url(#x)", "url"],
      [
        "gantt",
        "gantt\n  dateFormat YYYY-MM-DD\n  excludes weekends\n  Task :t1, 2026-11-03, 99999d",
        "excludes",
      ],
      [
        "gantt",
        "gantt\n  dateFormat YYYY-MM-DD\n  Task :t1, 2026-11-03, 1d\n  EXCLUDES 2026-11-04",
        "excludes",
      ],
    ];
    for (const [type, text, construct] of cases)
      expect(checkDiagramKeywords(text, type), text).toEqual(
        refused(construct),
      );

    // Words that only contain a keyword, comments and other lexers' case
    // rules are not constructs.
    for (const [type, text] of [
      ["flowchart", "flowchart LR\n  clicker --> hrefs\n  %% click A href x"],
      ["flowchart", "flowchart LR\n  Click --> B"],
      ["sequence", "sequenceDiagram\n  linker->>Bob: click here"],
      ["timeline", "timeline\n  3 Nov : click href call link"],
      ["flowchart", "flowchart LR\n  A[url( in a label] --> B"],
      [
        "gantt",
        "gantt\n  dateFormat YYYY-MM-DD\n  includes 2026-11-07\n  excluded hosts :t1, 2026-11-03, 1d",
      ],
    ] as [DiagramType, string][])
      expect(checkDiagramKeywords(text, type), text).toBeNull();

    // img and icon members, and sequence icons and links from any statement,
    // are read from the parsed model before drawing.
    const flow = (vertices: object[], edges = 0) => ({
      getVertices: () =>
        new Map(vertices.map((vertex, index) => [`v${index}`, vertex])),
      getEdges: () => many(edges, () => ({})),
    });
    expect(
      checkDiagramModel(
        "flowchart",
        flow([{}, { img: "https://example.invalid/x.png" }]),
      ),
    ).toEqual(refused("img"));
    expect(
      checkDiagramModel("flowchart", flow([{ icon: "fa:fa-user" }])),
    ).toEqual(refused("icon"));
    const sequence = (actors: object[], messages = 0) => ({
      getActors: () =>
        new Map(actors.map((actor, index) => [`a${index}`, actor])),
      getMessages: () =>
        many(messages, () => ({ from: "a0", to: "a1", type: 0 })),
    });
    expect(
      checkDiagramModel(
        "sequence",
        sequence([{ properties: { icon: "https://example.invalid/i.svg" } }]),
      ),
    ).toEqual(refused("icon"));
    expect(
      checkDiagramModel(
        "sequence",
        sequence([{ links: { Home: "https://example.invalid" } }]),
      ),
    ).toEqual(refused("links"));
    expect(
      checkDiagramModel(
        "sequence",
        sequence([{ links: {}, properties: { class: "x" } }]),
      ),
    ).toBeNull();
  });

  it("refuse drawings over the box, arrow, participant, message, task, event and state limits", () => {
    const flow = (vertices: number, edges: number) => ({
      getVertices: () => new Map(many(vertices, (index) => [`v${index}`, {}])),
      getEdges: () => many(edges, () => ({})),
    });
    expect(checkDiagramModel("flowchart", flow(80, 160))).toBeNull();
    expect(checkDiagramModel("flowchart", flow(81, 0))).toEqual(
      refused("flowchart_boxes"),
    );
    expect(checkDiagramModel("flowchart", flow(2, 161))).toEqual(
      refused("flowchart_arrows"),
    );

    const sequence = (actors: number, messages: number, notes = 0) => ({
      getActors: () => new Map(many(actors, (index) => [`a${index}`, {}])),
      getMessages: () => [
        ...many(messages, () => ({ from: "a0", to: "a1", type: 0 })),
        // Notes and block markers are not messages.
        ...many(notes, () => ({ from: "a0", to: "a1", type: 2 })),
        ...many(notes, () => ({ type: 10 })),
      ],
    });
    expect(checkDiagramModel("sequence", sequence(24, 160, 50))).toBeNull();
    expect(checkDiagramModel("sequence", sequence(25, 0))).toEqual(
      refused("sequence_participants"),
    );
    expect(checkDiagramModel("sequence", sequence(2, 161))).toEqual(
      refused("sequence_messages"),
    );

    const gantt = (tasks: number) => ({
      getTasks: () => many(tasks, () => ({})),
    });
    expect(checkDiagramModel("gantt", gantt(160))).toBeNull();
    expect(checkDiagramModel("gantt", gantt(161))).toEqual(
      refused("gantt_tasks"),
    );

    // A period and each of its events count.
    const timeline = (periods: number, events: number) => ({
      getTasks: () =>
        many(periods, () => ({ events: many(events, () => "e") })),
    });
    expect(checkDiagramModel("timeline", timeline(40, 3))).toBeNull();
    expect(checkDiagramModel("timeline", timeline(32, 4))).toBeNull();
    expect(checkDiagramModel("timeline", timeline(41, 3))).toEqual(
      refused("timeline_events"),
    );

    const state = (states: number, notes: number) => ({
      getData: () => ({
        nodes: [
          ...many(states, () => ({ shape: "rect" })),
          ...many(notes, () => ({ shape: "note" })),
          ...many(notes, () => ({ shape: "noteGroup" })),
        ],
      }),
    });
    expect(checkDiagramModel("state", state(160, 20))).toBeNull();
    expect(checkDiagramModel("state", state(161, 0))).toEqual(
      refused("state_states"),
    );
  });
});
