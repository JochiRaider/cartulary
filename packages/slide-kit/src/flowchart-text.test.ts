import { describe, expect, it } from "vitest";

import { sampleFlowcharts } from "../test-support/flowchart-samples.ts";
import { purifiedLabel } from "./flowchart-label.ts";
import {
  type Flowchart,
  type FlowchartReading,
  printFlowchart,
  readFlowchart,
} from "./flowchart-text.ts";

function read(text: string): Flowchart {
  const reading = readFlowchart(text);
  if (!reading.ok)
    throw new Error(`unread at line ${reading.line}: ${reading.reason}`);
  return reading.chart;
}

// The incident map from Design §13.2's drawing-editor sample.
const incidentMap = `flowchart TB
  subgraph out[Outside]
    ATT([Attacker]):::attacker
    C2[(Command server)]:::attacker
  end
  subgraph users[User network]
    WS207[WS-207<br>a.lee]:::failed
    WS114[WS-114<br>j.doe]:::hit
  end
  SOC{{SOC and IT}}:::response
  ATT -->|1| WS207
  WS114 ==>|3| C2
  DC -.->|7| BK
  classDef hit fill:#fde2e1,stroke:#b42318,stroke-width:2px,color:#1f2933
  classDef failed fill:#ffffff,stroke:#6b7280,stroke-width:2px,stroke-dasharray:4 3,color:#1f2933
  style out fill:#f5f5f5,stroke:#d4d4d4
  linkStyle 0,2 stroke:#b42318,stroke-width:3px
`;

describe("slide kit flowchart text", () => {
  it("reads 1,000 generated flowcharts and prints each back byte for byte", () => {
    const texts = sampleFlowcharts(1000, 1);
    // The generator writes every trivia the printer must keep.
    expect(
      texts.filter((text) => text.includes("\r\n")).length,
    ).toBeGreaterThan(100);
    expect(texts.filter((text) => !text.endsWith("\n")).length).toBeGreaterThan(
      100,
    );
    expect(texts.filter((text) => text.includes("\t")).length).toBeGreaterThan(
      100,
    );
    expect(texts.filter((text) => text.includes("%%")).length).toBeGreaterThan(
      100,
    );
    for (const text of texts) {
      const reading = readFlowchart(text);
      expect(reading.ok ? printFlowchart(reading.chart) : reading).toBe(text);
    }
  });

  it("keeps every byte in one piece of one line, so edits print from the same lines", () => {
    const text =
      "%% map\r\n\r\nflowchart LR;A-->B;\r\n\t  B --> C  \r\n  %% end\r\n";
    const chart = read(text);
    expect(chart.lines.map((line) => line.end)).toEqual([
      "\r\n",
      "\r\n",
      "\r\n",
      "\r\n",
      "\r\n",
      "",
    ]);
    expect(chart.lines[2]?.pieces.map((piece) => piece.text)).toEqual([
      "flowchart",
      " LR",
      ";",
      "A",
      "-->",
      "B",
      ";",
    ]);
    expect(chart.lines[0]?.pieces).toEqual([
      { text: "%% map", token: "ignored" },
    ]);
    expect(printFlowchart(chart)).toBe(text);
  });

  it("reads the incident map's groups, shapes, labels, arrows and lines", () => {
    const chart = read(incidentMap);
    expect(chart.direction).toBe("TB");
    expect(
      chart.boxes.map((box) => [
        box.id,
        box.label,
        box.shape,
        box.group,
        box.classes,
        box.textLine,
      ]),
    ).toEqual([
      ["ATT", "Attacker", "stadium", "out", ["attacker"], 3],
      ["C2", "Command server", "cylinder", "out", ["attacker"], 4],
      ["WS207", "WS-207\na.lee", "square", "users", ["failed"], 7],
      ["WS114", "WS-114\nj.doe", "square", "users", ["hit"], 8],
      ["SOC", "SOC and IT", "hexagon", null, ["response"], 10],
      ["DC", "DC", "square", null, [], 13],
      ["BK", "BK", "square", null, [], 13],
    ]);
    expect(chart.boxes.find((box) => box.id === "DC")?.labelWritten).toBe(
      false,
    );
    expect(
      chart.arrows.map((arrow) => [
        arrow.index,
        arrow.from,
        arrow.to,
        arrow.label,
        arrow.line,
        arrow.head,
      ]),
    ).toEqual([
      [0, "ATT", "WS207", "1", "solid", "arrow"],
      [1, "WS114", "C2", "3", "thick", "arrow"],
      [2, "DC", "BK", "7", "dotted", "arrow"],
    ]);
    expect(chart.groups).toEqual([
      {
        id: "out",
        title: "Outside",
        parent: null,
        direction: null,
        boxes: ["ATT", "C2"],
        textLine: 2,
        endLine: 5,
      },
      {
        id: "users",
        title: "User network",
        parent: null,
        direction: null,
        boxes: ["WS207", "WS114"],
        textLine: 6,
        endLine: 9,
      },
    ]);
    expect(printFlowchart(chart)).toBe(incidentMap);
  });

  it("reads every bracket shape, edge type and length of classic syntax", () => {
    const shapes = read(
      [
        "flowchart LR",
        "a[s] --- b(r) --- c([st]) --- d[[sub]] --- e[(cyl)] --- f((c)) --- g(((dc)))",
        "h{d} --- i{{hx}} --- j[/lr/] --- k[\\ll\\] --- l[/tz\\] --- m[\\it/] --- n>odd]",
      ].join("\n"),
    );
    expect(shapes.boxes.map((box) => box.shape)).toEqual([
      "square",
      "round",
      "stadium",
      "subroutine",
      "cylinder",
      "circle",
      "doublecircle",
      "diamond",
      "hexagon",
      "lean_right",
      "lean_left",
      "trapezoid",
      "inv_trapezoid",
      "odd",
    ]);
    const links = read(
      [
        "flowchart LR",
        "A --> B --- C -.-> D -.- E ==> F === G ~~~ H --o I --x J",
        "K <--> L o--o M x--x N ---> O -...-> P ====> Q <==> R",
        "S -- t --> T == u ==> U -. v .-> V -- w --- W",
      ].join("\n"),
    );
    expect(
      links.arrows.map((arrow) => [
        arrow.line,
        arrow.head,
        arrow.bothEnds,
        arrow.length,
        arrow.label,
      ]),
    ).toEqual([
      ["solid", "arrow", false, 1, ""],
      ["solid", "none", false, 1, ""],
      ["dotted", "arrow", false, 1, ""],
      ["dotted", "none", false, 1, ""],
      ["thick", "arrow", false, 1, ""],
      ["thick", "none", false, 1, ""],
      ["invisible", "none", false, 1, ""],
      ["solid", "circle", false, 1, ""],
      ["solid", "cross", false, 1, ""],
      ["solid", "arrow", true, 1, ""],
      ["solid", "circle", true, 1, ""],
      ["solid", "cross", true, 1, ""],
      ["solid", "arrow", false, 2, ""],
      ["dotted", "arrow", false, 3, ""],
      ["thick", "arrow", false, 3, ""],
      ["thick", "arrow", true, 1, ""],
      ["solid", "arrow", false, 1, "t"],
      ["thick", "arrow", false, 1, "u"],
      ["dotted", "arrow", false, 1, "v"],
      ["solid", "none", false, 1, "w"],
    ]);
  });

  it("follows Mermaid's membership, edge order and arrow IDs for chains, & and nodes named in several groups", () => {
    const chart = read(
      [
        "flowchart TB",
        "  A & B e1@--> C & D --> E",
        "  subgraph a",
        "    X",
        "  end",
        "  subgraph b",
        "    X --> Y",
        "  end",
        "  subgraph a",
        "    Y & Z",
        "  end",
        "  subgraph outer [Outer zone]",
        "    subgraph inner",
        "      direction LR",
        "      P",
        "    end",
        "    P --> Q",
        "  end",
        "  A --> B",
        "  A --> B",
      ].join("\n"),
    );
    // Each link draws an arrow from every node before it to every node
    // after it; the ID goes to the last start's arrow to the first end.
    expect(
      chart.arrows.map((arrow) => [arrow.from, arrow.to, arrow.id]),
    ).toEqual([
      ["A", "C", null],
      ["A", "D", null],
      ["B", "C", "e1"],
      ["B", "D", null],
      ["C", "E", null],
      ["D", "E", null],
      ["X", "Y", null],
      ["P", "Q", null],
      ["A", "B", null],
      ["A", "B", null],
    ]);
    // The first group to end claims a node; a reopened group adds to the
    // first one's nodes.
    expect(
      chart.groups.map((group) => [
        group.id,
        group.title,
        group.parent,
        group.direction,
        group.boxes,
      ]),
    ).toEqual([
      ["a", "a", null, null, ["X", "Z"]],
      ["b", "b", null, null, ["Y"]],
      ["inner", "inner", "outer", "LR", ["P"]],
      ["outer", "Outer zone", null, null, ["Q"]],
    ]);
    expect(chart.boxes.map((box) => [box.id, box.group])).toEqual([
      ["A", null],
      ["B", null],
      ["C", null],
      ["D", null],
      ["E", null],
      ["X", "a"],
      ["Y", "b"],
      ["Z", "a"],
      ["P", "inner"],
      ["Q", "outer"],
    ]);
  });

  it("decodes # codes, <br> line breaks and markdown strings as Mermaid draws them", () => {
    const labels = (text: string) => {
      const chart = read(text);
      return {
        boxes: chart.boxes.map((box) => box.label),
        arrows: chart.arrows.map((arrow) => arrow.label),
        groups: chart.groups.map((group) => group.title),
      };
    };
    // Mermaid decodes `#` codes to HTML references and shows the ones it
    // does not decode again as written.
    expect(
      labels("flowchart TB\n  A[a#quot;b] --> B[a#34;b] --> C[love #9829; it]")
        .boxes,
    ).toEqual(["a&quot;b", 'a"b', "love &#9829; it"]);
    expect(
      labels('flowchart TB\n  A["#35;1 host"] -->|#35;7| B').boxes[0],
    ).toBe("#1 host");
    expect(
      labels('flowchart TB\n  A["#35;1 host"] -->|#35;7| B').arrows,
    ).toEqual(["#7"]);
    expect(
      labels('flowchart TB\n  A[R&notes<br>x] --> B["x&nbsp;<br>y"]').boxes,
    ).toEqual(["R¬es\nx", "x&nbsp;\ny"]);
    expect(purifiedLabel("&#0;&#xD800;&#1114112;&#X80;&#x1f600;<br>")).toBe(
      "���€😀<br>",
    );
    expect(
      purifiedLabel("&notin;&notit;&NotEqualTilde;&bogus;&copy;<br>"),
    ).toBe("∉¬it;≂̸&amp;bogus;©<br>");
    expect(purifiedLabel("&lt;&amp;&gt;&nbsp;&#160;<br>")).toBe(
      "&lt;&amp;&gt;&nbsp;&nbsp;<br>",
    );
    expect(purifiedLabel("&copy;")).toBe("&copy;");
    // Box labels are cleaned twice, arrow labels once.
    expect(
      labels("flowchart TB\n  A[a<br>C:#92;new] -->|a<br>C:#92;new| B"),
    ).toEqual({
      boxes: ["a\nC:\new", "B"],
      arrows: ["a\nC:\\new"],
      groups: [],
    });
    expect(
      labels(
        "flowchart TB\n  A[WS-207<br>a.lee] --> B[one<br/>two] --> C[a > b]",
      ).boxes,
    ).toEqual(["WS-207\na.lee", "one\ntwo", "a b"]);
    // Mermaid cleans a label holding a tag as HTML, where `>` is text.
    expect(labels("flowchart TB\n  A[a > b<br>c]").boxes).toEqual(["a > b\nc"]);
    expect(
      labels(
        'flowchart TB\n  A["`**bold** and *it*`"] -->|"`plain words`"| B("`a<br>b`")',
      ),
    ).toEqual({
      boxes: ["bold and it", "a\nb"],
      arrows: ["plain words"],
      groups: [],
    });
    expect(
      labels(
        'flowchart TB\n  subgraph g["a#quot;b"]\n    A\n  end\n  subgraph h["`**Bold** zone`"]\n    B\n  end',
      ).groups,
    ).toEqual(["a&quot;b", "Bold zone"]);
  });

  it("reads a box's icon form: the icon, the label the form gives, the label Mermaid clears, and where in an & list Mermaid applies it", () => {
    const server = 'icon: "deck:server"';
    const boxes = (body: string) => {
      const text = `flowchart LR\n  ${body}\n`;
      const chart = read(text);
      // Every byte prints back.
      expect(printFlowchart(chart)).toBe(text);
      return chart.boxes.map((box) => [box.id, box.label, box.icon]);
    };
    // A box that shows its ID shows no label once it has an icon, in
    // brackets or not; any other label stays.
    expect(boxes(`a@{ ${server} }`)).toEqual([["a", "", "server"]]);
    expect(boxes(`a["a"]@{ ${server} }`)).toEqual([["a", "", "server"]]);
    expect(boxes(`a["Web server"]@{ ${server} }`)).toEqual([
      ["a", "Web server", "server"],
    ]);
    expect(boxes(`a:::red@{ ${server} }\n  classDef red fill:#ffd9d4`)).toEqual(
      [["a", "", "server"]],
    );
    // A form's own label is a markdown string, and may be the box's ID.
    expect(
      boxes('a@{ icon: "deck:mail", label: "Mail relay", h: 64 }'),
    ).toEqual([["a", "Mail relay", "mail"]]);
    expect(
      boxes('a@{ icon: "deck:cloud", label: "**Bold** cloud<br/>two lines" }'),
    ).toEqual([["a", "Bold cloud\ntwo lines", "cloud"]]);
    expect(boxes('a@{ icon: "deck:workstation", label: "a" }')).toEqual([
      ["a", "a", "workstation"],
    ]);
    // Members in any order, with Mermaid's spacing.
    expect(
      boxes('a@{  icon: "deck:command-and-control" ,  w: 40,h: 40  }'),
    ).toEqual([["a", "", "command-and-control"]]);
    expect(
      boxes(`a@{ pos: "t", form: "square", ${server},label: "x" }`),
    ).toEqual([["a", "x", "server"]]);
    // The box's last form gives its icon.
    expect(boxes(`a@{ ${server} }\n  a@{ icon: "deck:user" }`)).toEqual([
      ["a", "", "user"],
    ]);
    // Mermaid applies a form once it has read the next node of an & list:
    // a label in brackets right after the form loses to the form's, and
    // one any later wins.
    expect(boxes(`a@{ ${server}, label: "x" } & a[Y]`)).toEqual([
      ["a", "x", "server"],
    ]);
    expect(boxes(`a@{ ${server}, label: "x" } & b & a[Y]`)).toEqual([
      ["a", "Y", "server"],
      ["b", "b", null],
    ]);
    expect(boxes(`a@{ ${server}, label: "x" }\n  a[Y]`)).toEqual([
      ["a", "Y", "server"],
    ]);
    expect(boxes(`a@{ ${server} }\n  a["a"]`)).toEqual([["a", "a", "server"]]);
    // Forms in chains, before every way a link is written, and before `;`.
    expect(
      boxes(
        `a@{ ${server} } --> b@{ icon: "deck:user", form: "circle" } --> c`,
      ),
    ).toEqual([
      ["a", "", "server"],
      ["b", "", "user"],
      ["c", "c", null],
    ]);
    for (const link of [
      "-->",
      " -- text --> ",
      " -->|text| ",
      "e1@--> ",
      " & c ==> ",
    ])
      expect(boxes(`a@{ ${server} }${link}b`)[0], link).toEqual([
        "a",
        "",
        "server",
      ]);
    expect(boxes(`a@{ ${server} }; b --> c`)).toEqual([
      ["a", "", "server"],
      ["b", "b", null],
      ["c", "c", null],
    ]);
    // The form is the mention's own piece, with its members as written.
    const chart = read(
      'flowchart LR\n  a[Web]:::hit@{ icon: "deck:server", form: "circle", h: 64 } --> b\n',
    );
    const mention = chart.statements.flatMap((st) =>
      st.kind === "chain" ? st.nodes.flat() : [],
    )[0];
    expect(mention).toMatchObject({
      id: "a",
      span: { line: 2, from: 2, to: 61 },
      className: "hit",
      form: {
        span: { line: 2, from: 14, to: 61 },
        icon: "server",
        label: null,
        members: [
          ["icon", '"deck:server"'],
          ["form", '"circle"'],
          ["h", "64"],
        ],
      },
    });
  });

  it("refuses each construct it does not read at its line", () => {
    const cases: readonly [
      string,
      number,
      Extract<FlowchartReading, { ok: false }>["reason"],
    ][] = [
      ["sequenceDiagram\n  A->>B: hi", 1, "not_flowchart"],
      ["flowchart-elk TB\n  A", 1, "not_flowchart"],
      ["%%{init: {}}%%\nflowchart TB\n  A", 1, "unread_statement"],
      ["---\ntitle: x\n---\nflowchart TB\n  A", 1, "unread_statement"],
      ["flowchart TB\n  A --> B\n  click A callback", 3, "unread_statement"],
      ["flowchart TB\n  A --> B\n  call foo()", 3, "unread_statement"],
      ['flowchart TB\n  A --> B\n  href A "x"', 3, "unread_statement"],
      ["flowchart TB\n  A@{ shape: rect }", 2, "unread_statement"],
      // A form is followed only when it names an icon of the deck icon
      // list and holds members the reader knows, each once, on one line.
      ['flowchart TB\n  A@{ icon: "deck:fingerprint" }', 2, "unread_statement"],
      ['flowchart TB\n  A@{ icon: "fa:fa-user" }', 2, "unread_statement"],
      ['flowchart TB\n  A@{ label: "x" }', 2, "unread_statement"],
      ["flowchart TB\n  A@{ icon: deck:server }", 2, "unread_statement"],
      [
        'flowchart TB\n  A@{ icon: "deck:server", icon: "deck:user" }',
        2,
        "unread_statement",
      ],
      [
        'flowchart TB\n  A@{ icon: "deck:server", shape: "rect" }',
        2,
        "unread_statement",
      ],
      [
        'flowchart TB\n  A@{ icon: "deck:server", h: 0 }',
        2,
        "unread_statement",
      ],
      [
        'flowchart TB\n  A@{ icon: "deck:server", h: "64" }',
        2,
        "unread_statement",
      ],
      [
        'flowchart TB\n  A@{ icon: "deck:server", w: 12345 }',
        2,
        "unread_statement",
      ],
      [
        'flowchart TB\n  A@{ icon: "deck:server", label:"x" }',
        2,
        "unread_statement",
      ],
      [
        'flowchart TB\n  A@{ icon: "deck:server", label: "say \\"x\\"" }',
        2,
        "unread_statement",
      ],
      [
        'flowchart TB\n  A@{\n    icon: "deck:server"\n  }',
        2,
        "unread_statement",
      ],
      // Where Mermaid's grammar takes no form, or nothing after one.
      [
        'flowchart TB\n  A@{ icon: "deck:server" }[Label]',
        2,
        "unread_statement",
      ],
      [
        'flowchart TB\n  A@{ icon: "deck:server" } e1@--> B',
        2,
        "unread_statement",
      ],
      ['flowchart TB\n  A@{ icon: "deck:server" } ;', 2, "unread_statement"],
      ['flowchart TB\n  A@{ icon: "deck:server" }& B', 2, "unread_statement"],
      [
        'flowchart TB\n  A@{ icon: "deck:server" } %% note',
        2,
        "unread_statement",
      ],
      // A form's label is a markdown string; one Mermaid would show changed,
      // an empty one, and a markdown label a form would clear are not read.
      [
        'flowchart TB\n  A@{ icon: "deck:server", label: "<b>x</b>" }',
        2,
        "unread_label",
      ],
      [
        'flowchart TB\n  A@{ icon: "deck:server", label: "" }',
        2,
        "unread_label",
      ],
      ['flowchart TB\n  A["`A`"]@{ icon: "deck:server" }', 2, "unread_label"],
      // Mermaid gives a form after a group's ID to the group.
      [
        'flowchart TB\n  subgraph g\n    A\n  end\n  g@{ icon: "deck:server" }',
        5,
        "unread_id",
      ],
      ["flowchart TB\n  A e1@--> B\n  e1@{ animate: true }", 3, "unread_id"],
      ["flowchart TB\n  A(-ellipse-)", 2, "unread_statement"],
      ["flowchart TB\n  A --> B %% trailing", 2, "unread_statement"],
      ["flowchart TB\n  A:::c1:::c2", 2, "unread_statement"],
      ["flowchart TB\n  A\r B", 2, "unread_statement"],
      ['flowchart TB\n  A -->|"y\n  z"| B', 2, "unread_statement"],
      ["flowchart TB\n  subgraph g1\n    A\n", 4, "unread_statement"],
      [
        "flowchart TB\n  A --> B\n  linkStyle 5 stroke:red",
        3,
        "unread_statement",
      ],
      [
        "flowchart TB\n  A --> B\n  linkStyle 00 stroke:red",
        3,
        "unread_statement",
      ],
      ["flowchart TB\n  style A fill:#f00;stroke:#000", 2, "unread_statement"],
      ["flowchart TB\n  A[<b>bold</b>]", 2, "unread_label"],
      ['flowchart TB\n  A["<img src=x>"]', 2, "unread_label"],
      ['flowchart TB\n  A["x" y]', 2, "unread_label"],
      ['flowchart TB\n  A["```code```"]', 2, "unread_label"],
      ["flowchart TB\n  A e1@--> B\n  C e1@--> D", 3, "unread_id"],
      ["flowchart TB\n  A --> B\n  class L_A_B_0 hit", 3, "unread_id"],
      ["flowchart TB\n  A e1@--> B\n  e1", 3, "unread_id"],
      ["flowchart TB\n  é --> B", 2, "unread_id"],
    ];
    for (const [text, line, reason] of cases)
      expect([text, readFlowchart(text)]).toEqual([
        text,
        { ok: false, line, reason },
      ]);
  });
});
