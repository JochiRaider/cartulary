import { createHash } from "node:crypto";

import { describe, expect, it } from "vitest";

import {
  deckIconGlyphs,
  deckIconGroups,
  deckIconNames,
  deckIconOf,
  deckIconPack,
  deckIconText,
} from "./deck-icons.ts";
import {
  allowedDiagramType,
  checkDiagramKeywords,
  checkDiagramModel,
  checkDiagramPreamble,
  type DiagramType,
  diagramHeaders,
  diagramHeaderType,
  diagramHeaderWord,
  diagramTypes,
  refusedStatementLine,
} from "./diagram-checks.ts";
import {
  deckMermaidProfile,
  releaseMermaidProfile,
} from "./mermaid-profile.ts";
import { planSankey } from "./sankey-layout.ts";

const refused = (construct: string) => ({
  reason: "diagram_construct_refused",
  construct,
});

const many = <T>(count: number, item: (index: number) => T) =>
  Array.from({ length: count }, (_, index) => item(index));

describe("slide kit diagram checks", () => {
  it("allow the types REQ-RC-110 builds and no other Mermaid type", () => {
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
    expect(allowedDiagramType("xychart")).toBe("xychart");
    expect(allowedDiagramType("pie")).toBe("pie");
    expect(allowedDiagramType("quadrantChart")).toBe("quadrant");
    expect(allowedDiagramType("sankey")).toBe("sankey");
    expect(allowedDiagramType("ishikawa")).toBe("fishbone");
    expect(diagramTypes).toEqual([
      "flowchart",
      "sequence",
      "gantt",
      "timeline",
      "state",
      "xychart",
      "pie",
      "quadrant",
      "sankey",
      "fishbone",
    ]);
    for (const other of [
      "flowchart-elk",
      "classDiagram",
      "class",
      "er",
      "mindmap",
      "journey",
      "gitGraph",
      "c4",
      "quadrant",
      "requirement",
      "fishbone",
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
        "quadrant",
        "quadrantChart\n  A: [0.3, 0.6]\n  classDef hot color: url(#x)",
        "url",
      ],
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
      // A Sankey's rows and a fishbone's lines are names and causes, with no
      // statement among them, and a quadrant chart styles points only.
      ["sankey", "sankey\n\nclick,href,5\nstyle,classDef url(,2"],
      [
        "fishbone",
        "ishikawa\n  click here\n    classDef url(#x)\n    call home",
      ],
      [
        "quadrant",
        "quadrantChart\n  title click href call\n  url( in: [0.5, 0.5]",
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
    // A box may name an icon of the deck icon list (REQ-RC-119), written
    // exactly as `deck:` and the name, and no other icon.
    for (const name of deckIconNames)
      expect(
        checkDiagramModel("flowchart", flow([{}, { icon: `deck:${name}` }])),
        name,
      ).toBeNull();
    for (const icon of [
      "fa:fa-user",
      "deck:fingerprint",
      "deck:Server",
      "deck:server ",
      "deck: server",
      "deck:",
      "server",
      "lucide:server",
      "deck:deck:server",
      "https://example.invalid/i.svg",
      7,
      ["deck:server"],
      { name: "deck:server" },
    ])
      expect(
        checkDiagramModel("flowchart", flow([{ icon }])),
        JSON.stringify(icon),
      ).toEqual(refused("icon"));
    // An icon's `h` and `w` are lengths above zero or left out: Mermaid
    // writes any other into the drawing, which no browser then draws.
    const sized = (sides: object) =>
      checkDiagramModel("flowchart", flow([{ icon: "deck:server", ...sides }]));
    for (const sides of [
      { assetHeight: 96 },
      { assetWidth: 0.5 },
      { assetHeight: 64, assetWidth: 64 },
    ])
      expect(sized(sides), JSON.stringify(sides)).toBeNull();
    for (const sides of [
      { assetHeight: Number.NaN },
      { assetWidth: Number.NaN },
      { assetHeight: -20 },
      { assetWidth: 0 },
      { assetHeight: Number.POSITIVE_INFINITY },
      { assetHeight: 64, assetWidth: Number.NEGATIVE_INFINITY },
      { assetHeight: "64" },
    ])
      expect(sized(sides), JSON.stringify(sides)).toEqual({
        reason: "diagram_layout_failed",
        construct: null,
      });
    // A size on a box without an icon draws nothing and is left alone.
    expect(
      checkDiagramModel("flowchart", flow([{ assetHeight: Number.NaN }])),
    ).toBeNull();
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

  it("read a text's type from its first word past blank and comment lines, and name the line of the statement a text check refuses", () => {
    expect(Object.keys(diagramHeaders)).toEqual([...diagramTypes]);
    expect(diagramHeaderWord("flowchart LR\n  A --> B")).toEqual({
      word: "flowchart",
      from: 0,
    });
    expect(diagramHeaderWord("\n  %% note\n\n  stateDiagram-v2\n")).toEqual({
      word: "stateDiagram-v2",
      from: 14,
    });
    expect(diagramHeaderWord("")).toBeNull();
    expect(diagramHeaderWord("  \n%% only a comment")).toBeNull();
    // The first line that is neither holds no word: front matter, a number.
    expect(diagramHeaderWord("---\ntitle: x\n---\nflowchart LR")).toBeNull();
    expect(diagramHeaderWord("42\nflowchart LR")).toBeNull();
    expect(diagramHeaderType("graph TD\n  A")).toBe("flowchart");
    expect(diagramHeaderType("%% c\nxychart-beta\n")).toBe("xychart");
    expect(diagramHeaderType("ishikawa\n")).toBe("fishbone");
    // A word that begins no allowed type, another letter case included.
    expect(diagramHeaderType("classDiagram\n")).toBeNull();
    expect(diagramHeaderType("Flowchart LR\n")).toBeNull();
    expect(diagramHeaderType("flow\n")).toBeNull();
    expect(diagramHeaderType("")).toBeNull();

    const line = (text: string, construct: string, reason?: string) =>
      refusedStatementLine(text, {
        reason: reason ?? "diagram_construct_refused",
        construct,
      } as Parameters<typeof refusedStatementLine>[1]);
    // A statement: its own line, comments and blank lines counted.
    const click = "flowchart LR\n  A --> B\n\n  %% then\n  click A go\n";
    expect(checkDiagramKeywords(click, "flowchart")).toEqual(refused("click"));
    expect(line(click, "click")).toBe(5);
    // The first refused statement is the fault's and the line's.
    expect(line(`${click}  click B go\n`, "click")).toBe(5);
    // Statements one line holds share its number.
    expect(line("flowchart LR\n  A --> B; click A go\n", "click")).toBe(2);
    expect(
      line("sequenceDiagram\n  A->>B: hi\n  link A: Docs @ x\n", "link"),
    ).toBe(3);
    expect(line("gantt\n  title Plan\n  excludes weekends\n", "excludes")).toBe(
      3,
    );
    // The preamble: a directive's line, and front matter's first line.
    expect(line("flowchart LR\n%%{init: {}}%%\n  A --> B", "directive")).toBe(
      2,
    );
    expect(line("\n---\ntitle: x\n---\nflowchart LR", "front_matter")).toBe(2);
    // A directive is found before any statement, as the checks run.
    const both = "flowchart LR\n  click A go\n%%{init: {}}%%";
    expect(checkDiagramPreamble(both)).toEqual(refused("directive"));
    expect(line(both, "directive")).toBe(3);
    expect(line(both, "click")).toBeNull();
    // No line for a fault the text check does not find: a model check's
    // construct, a size limit, another reason, a type it cannot read.
    expect(line(click, "icon")).toBeNull();
    expect(line(click, "flowchart_boxes")).toBeNull();
    expect(line(click, "click", "diagram_unparsable")).toBeNull();
    expect(line("classDiagram\n  click A go\n", "click")).toBeNull();
    expect(line("flowchart LR\n  A --> B\n", "click")).toBeNull();
  });

  it("refuse drawings over each Table 9-A size limit", () => {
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

    // Every bar and line statement counts what it plots.
    const xychart = (...plots: number[]) => ({
      getXYChartData: () => ({
        yAxis: { min: 1, max: 1 },
        plots: plots.map((values) => ({
          type: "line",
          data: many(values, () => ["x", 1]),
        })),
      }),
    });
    expect(checkDiagramModel("xychart", xychart(400))).toBeNull();
    expect(
      checkDiagramModel("xychart", xychart(100, 100, 100, 100)),
    ).toBeNull();
    expect(checkDiagramModel("xychart", xychart())).toBeNull();
    expect(checkDiagramModel("xychart", xychart(401))).toEqual(
      refused("xychart_values"),
    );
    expect(checkDiagramModel("xychart", xychart(200, 200, 1))).toEqual(
      refused("xychart_values"),
    );

    // A chart Mermaid cannot place fails layout before it is drawn: a
    // category without a value, and a bar before the start of its axis.
    const placed = (
      axis: readonly [number, number],
      ...plots: readonly (readonly [string, ...(number | undefined)[]])[]
    ) =>
      checkDiagramModel("xychart", {
        getXYChartData: () => ({
          yAxis: { min: axis[0], max: axis[1] },
          plots: plots.map(([type, ...values]) => ({
            type,
            data: values.map((value, at) => [`c${at}`, value]),
          })),
        }),
      });
    const unplaced = { reason: "diagram_layout_failed", construct: null };
    expect(placed([0, 10], ["bar", 0, 5, 10], ["line", 3, 4, 5])).toBeNull();
    expect(placed([0, 10], ["bar", 5, undefined, undefined])).toEqual(unplaced);
    expect(placed([0, 10], ["line", 5, 6, undefined])).toEqual(unplaced);
    expect(placed([0, 10], ["line", 5, Number.NaN])).toEqual(unplaced);
    // A range sets where the axis starts. A bar starts there; a line and a
    // bar past the far end are drawn where Mermaid puts them.
    expect(placed([100, 500], ["bar", 300, 99.5])).toEqual(unplaced);
    expect(placed([100, 500], ["bar", 100, 900])).toBeNull();
    expect(placed([100, 500], ["line", 42, 300])).toBeNull();
    expect(placed([10, 0], ["bar", 5, 10, -3])).toBeNull();
    expect(placed([10, 0], ["bar", 5, 12])).toEqual(unplaced);
    expect(placed([5, 5], ["bar", 1, 5, 9])).toBeNull();
    // The bound is named first: a chart past it is not looked at further.
    expect(
      checkDiagramModel("xychart", {
        getXYChartData: () => ({
          yAxis: { min: 0, max: 1 },
          plots: [{ type: "bar", data: many(401, () => ["x", undefined]) }],
        }),
      }),
    ).toEqual(refused("xychart_values"));

    const pie = (slices: number) => ({
      getSections: () => new Map(many(slices, (index) => [`s${index}`, 1])),
    });
    expect(checkDiagramModel("pie", pie(160))).toBeNull();
    expect(checkDiagramModel("pie", pie(161))).toEqual(refused("pie_slices"));

    // Neither chart has a statement that links or styles, so a label that
    // begins with such a word is a label.
    expect(
      checkDiagramKeywords(
        'pie\n  title click href style\n  "click here" : 4\n  "style" : 6',
        "pie",
      ),
    ).toBeNull();
    expect(
      checkDiagramKeywords(
        'xychart\n  title "click href"\n  x-axis [click, style]\n  bar [1, 2]',
        "xychart",
      ),
    ).toBeNull();

    const quadrant = (points: number) => ({
      getQuadrantData: () => ({ points: many(points, () => ({})) }),
    });
    expect(checkDiagramModel("quadrant", quadrant(160))).toBeNull();
    expect(checkDiagramModel("quadrant", quadrant(0))).toBeNull();
    expect(checkDiagramModel("quadrant", quadrant(161))).toEqual(
      refused("quadrant_points"),
    );

    // Two rows between the same pair of nodes are two links.
    const sankey = (links: number) => ({
      getLinks: () => many(links, () => ({ source: "a", target: "b" })),
    });
    expect(checkDiagramModel("sankey", sankey(160))).toBeNull();
    expect(checkDiagramModel("sankey", sankey(161))).toEqual(
      refused("sankey_links"),
    );

    // Every line after the first is a cause, however deep it is indented.
    interface Cause {
      children: Cause[];
    }
    const causes = (count: number): Cause[] =>
      many(count, () => ({ children: [] }));
    const fishbone = (root: Cause | undefined) => ({ getRoot: () => root });
    const nested = (depth: number): Cause => ({
      children: depth > 1 ? [nested(depth - 1)] : [],
    });
    expect(checkDiagramModel("fishbone", fishbone(undefined))).toBeNull();
    expect(
      checkDiagramModel("fishbone", fishbone({ children: causes(160) })),
    ).toBeNull();
    expect(
      checkDiagramModel("fishbone", fishbone({ children: causes(161) })),
    ).toEqual(refused("fishbone_causes"));
    // Eight causes of nineteen each, and one line more under the last.
    const branches = many(8, () => ({ children: causes(19) }));
    expect(
      checkDiagramModel("fishbone", fishbone({ children: branches })),
    ).toBeNull();
    branches[7]?.children[18]?.children.push({ children: [] });
    expect(
      checkDiagramModel("fishbone", fishbone({ children: branches })),
    ).toEqual(refused("fishbone_causes"));
    // A hundred and sixty lines each under the one before, and one more.
    expect(
      checkDiagramModel("fishbone", fishbone({ children: [nested(160)] })),
    ).toBeNull();
    expect(
      checkDiagramModel("fishbone", fishbone({ children: [nested(161)] })),
    ).toEqual(refused("fishbone_causes"));
  });

  // The columns and the refusals are d3-sankey's under the alignment the
  // profile names; the drawing test holds them against what Mermaid draws.
  it("hold the deck icon list of Table 9-C as forty names in seven groups, each with a glyph of plain strokes", () => {
    // Report Composition Table 9-C, in its order.
    expect(deckIconGroups).toEqual([
      {
        group: "Hosts and devices",
        names: [
          "server",
          "workstation",
          "laptop",
          "phone",
          "printer",
          "camera",
          "container",
          "controller",
          "storage",
          "usb",
        ],
      },
      {
        group: "Networks",
        names: [
          "internet",
          "cloud",
          "firewall",
          "router",
          "switch",
          "wifi",
          "vpn",
        ],
      },
      {
        group: "People and accounts",
        names: ["user", "group", "admin", "service-account", "attacker"],
      },
      {
        group: "Data and services",
        names: [
          "mail",
          "database",
          "file",
          "folder",
          "backup",
          "web",
          "api",
          "chat",
        ],
      },
      {
        group: "Security",
        names: ["key", "lock", "certificate", "shield", "alert"],
      },
      {
        group: "Code and tools",
        names: ["script", "terminal", "malware", "command-and-control"],
      },
      { group: "Places", names: ["building"] },
    ]);
    expect(deckIconNames).toHaveLength(40);
    expect(new Set(deckIconNames).size).toBe(40);
    expect(Object.keys(deckIconGlyphs).sort()).toEqual(
      [...deckIconNames].sort(),
    );
    for (const name of deckIconNames) {
      expect(deckIconOf(deckIconText(name)), name).toBe(name);
      expect(deckIconText(name)).toBe(`deck:${name}`);
      // A name diagram text holds without quoting trouble.
      expect(name).toMatch(/^[a-z0-9]+(?:-[a-z0-9]+)*$/);
    }
    // A glyph is shapes the deck's SVG list admits (Table 9-B), each with
    // its own geometry and nothing else: no text, image, reference, style
    // or address.
    const geometry: Record<string, readonly string[]> = {
      circle: ["cx", "cy", "r"],
      ellipse: ["cx", "cy", "rx", "ry"],
      line: ["x1", "x2", "y1", "y2"],
      path: ["d"],
      polygon: ["points"],
      polyline: ["points"],
      rect: ["height", "rx", "ry", "width", "x", "y"],
    };
    for (const [name, shapes] of Object.entries(deckIconGlyphs)) {
      expect(shapes.length, name).toBeGreaterThan(0);
      for (const [tag, attributes] of shapes) {
        expect(Object.keys(geometry), `${name} ${tag}`).toContain(tag);
        for (const [attribute, value] of Object.entries(attributes)) {
          expect(geometry[tag], `${name} ${tag} ${attribute}`).toContain(
            attribute,
          );
          expect(value, `${name} ${tag} ${attribute}`).toMatch(
            tag === "path" ? /^[A-Za-z0-9 .,-]+$/ : /^[0-9 .,-]+$/,
          );
        }
      }
    }
    // The glyphs are deck content: a change to one changes what decks
    // print. The table is held to the bytes that were reviewed, 171
    // shapes in all.
    expect(Object.values(deckIconGlyphs).flat()).toHaveLength(171);
    expect(
      createHash("sha256").update(JSON.stringify(deckIconGlyphs)).digest("hex"),
    ).toBe("2df0052fafa4f853197980498b560cd9a30b6c61b072011fc7a7596d2a33b623");
    // The pack Mermaid draws from: inline data under the list's prefix, on
    // a 24 by 24 grid, as strokes of the box's line color and no fill.
    const pack = deckIconPack() as {
      name: string;
      icons: {
        prefix: string;
        width: number;
        height: number;
        icons: Record<string, { body: string }>;
      };
    };
    expect(pack.name).toBe("deck");
    expect(Object.keys(pack)).toEqual(["name", "icons"]);
    expect([pack.icons.prefix, pack.icons.width, pack.icons.height]).toEqual([
      "deck",
      24,
      24,
    ]);
    expect(Object.keys(pack.icons.icons)).toEqual([...deckIconNames]);
    expect(pack.icons.icons.user?.body).toBe(
      '<g fill="none" stroke="currentColor" stroke-linecap="round" stroke-linejoin="round" stroke-width="2">' +
        '<path d="M19 21v-2a4 4 0 0 0-4-4H9a4 4 0 0 0-4 4v2"/>' +
        '<circle cx="12" cy="7" r="4"/></g>',
    );
    for (const { body } of Object.values(pack.icons.icons))
      expect(body).toMatch(
        /^<g fill="none" stroke="currentColor" stroke-linecap="round" stroke-linejoin="round" stroke-width="2">(?:<(?:circle|ellipse|line|path|polygon|polyline|rect)(?: [a-z0-9]+="[A-Za-z0-9 .,-]+")+\/>)+<\/g>$/,
      );
  });

  it("plan a Sankey in the columns Mermaid lays out and refuse values and circles it cannot", () => {
    const graph = (
      ...rows: readonly (readonly [string, string, unknown])[]
    ) => {
      const names = [
        ...new Set(rows.flatMap(([source, target]) => [source, target])),
      ];
      return {
        nodes: names.map((id) => ({ id })),
        links: rows.map(([source, target, value]) => ({
          source,
          target,
          value,
        })),
      };
    };
    const plan = (...rows: readonly (readonly [string, string, unknown])[]) =>
      planSankey(graph(...rows));
    expect(plan(["A", "B", 5])).toEqual({
      nodes: ["A", "B"],
      columns: 2,
      tallest: 1,
    });
    // Nodes are named in the order the text first names them.
    expect(plan(["C", "B", 2], ["A", "B", 1], ["B", "D", 3])?.nodes).toEqual([
      "C",
      "B",
      "A",
      "D",
    ]);
    // A node stands as deep as the longest run of links that reaches it.
    expect(plan(["A", "B", 1], ["B", "C", 1], ["A", "C", 1])).toMatchObject({
      columns: 3,
      tallest: 1,
    });
    // One no link leaves stands in the last column, beside the deepest:
    // that column holds three, where no depth holds more than two.
    expect(
      plan(["A", "B", 1], ["B", "C", 1], ["A", "X", 1], ["B", "Y", 1]),
    ).toMatchObject({ columns: 3, tallest: 3 });
    // One a link leaves stays at its depth: three sources, two hubs, a sink.
    expect(
      plan(
        ["S1", "H1", 1],
        ["S2", "H1", 1],
        ["S3", "H2", 1],
        ["H1", "T", 2],
        ["H2", "T", 1],
      ),
    ).toMatchObject({ columns: 3, tallest: 3 });
    expect(
      planSankey(graph(...many(16, (at) => [`S${at}`, "T", 1] as const))),
    ).toMatchObject({ columns: 2, tallest: 16 });
    expect(
      planSankey(
        graph(...many(160, (at) => [`N${at}`, `N${at + 1}`, 1] as const)),
      ),
    ).toMatchObject({ columns: 161, tallest: 1 });

    // A value of zero draws nothing and is laid out with the others.
    expect(plan(["A", "B", 0], ["A", "C", 4])).not.toBeNull();
    expect(plan(["A", "B", 1e290], ["A", "C", 1e-290])).not.toBeNull();
    for (const value of [
      -5,
      Number.NaN,
      Number.POSITIVE_INFINITY,
      Number.NEGATIVE_INFINITY,
      1e291,
      1e-291,
      -0.001,
      "5",
      null,
      undefined,
    ])
      expect(plan(["A", "B", 5], ["A", "C", value]), String(value)).toBeNull();
    // Nothing to scale by: no link, or every value zero.
    expect(planSankey({ nodes: [], links: [] })).toBeNull();
    expect(plan(["A", "B", 0], ["A", "C", 0])).toBeNull();
    // A name Mermaid's settings hold no color for; names that only look
    // like it are colored as any other.
    expect(plan(["__proto__", "B", 5])).toBeNull();
    expect(plan(["A", "__proto__", 5])).toBeNull();
    expect(
      plan(["__x", "constructor", 5], ["prototype", "toString", 1])?.nodes,
    ).toEqual(["__x", "constructor", "prototype", "toString"]);
    // Links that run in a circle have no columns.
    expect(plan(["A", "A", 1])).toBeNull();
    expect(plan(["A", "B", 1], ["B", "A", 1])).toBeNull();
    expect(plan(["A", "B", 1], ["B", "C", 1], ["C", "B", 1])).toBeNull();
    expect(
      plan(["S", "A", 1], ["A", "B", 1], ["B", "C", 1], ["C", "A", 1]),
    ).toBeNull();
  });

  it("size a Sankey for its fullest column and color its nodes in the order the text names them", () => {
    // Mermaid's own size while a Sankey has room in it.
    expect(deckMermaidProfile().sankey).toMatchObject({
      width: 600,
      height: 400,
      nodePadding: 12,
      showValues: true,
      nodeAlignment: "justify",
      linkColor: "source",
      nodeColors: {},
    });
    const roomy = deckMermaidProfile({
      sankey: { nodes: ["a", "b"], columns: 5, tallest: 10 },
    }).sankey;
    expect([roomy?.width, roomy?.height]).toEqual([600, 400]);
    // Forty pixels for each node of the fullest column, of which the gap
    // to the next takes twenty-seven, and 120 px for each column.
    const nodes = ["a", "b", "c", "d", "e", "f", "g", "h"];
    const full = deckMermaidProfile({
      sankey: { nodes, columns: 6, tallest: 16 },
    }).sankey;
    expect([full?.width, full?.height]).toEqual([720, 640]);
    for (const tallest of [11, 16, 40, 161]) {
      const height =
        deckMermaidProfile({ sankey: { nodes, columns: 2, tallest } }).sankey
          ?.height ?? 0;
      expect(height - (tallest - 1) * 27, String(tallest)).toBeGreaterThan(
        tallest * 12,
      );
    }
    // The six series colors in order, and the first again for a seventh.
    expect(full?.nodeColors).toEqual({
      a: "#1d4f91",
      b: "#b3261e",
      c: "#a45b9f",
      d: "#0f825e",
      e: "#8f0272",
      f: "#5e69e8",
      g: "#1d4f91",
      h: "#b3261e",
    });
  });
});
