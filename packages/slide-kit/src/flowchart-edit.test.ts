import { describe, expect, it } from "vitest";
import {
  editKinds,
  editProblems,
  hostileLabels,
  sampleEdit,
  sampleFlowcharts,
} from "../test-support/flowchart-samples.ts";
import {
  editFlowchart,
  type FlowchartEdit,
  newArrowId,
  newBoxId,
  newGroupId,
} from "./flowchart-edit.ts";
import { writableLabel } from "./flowchart-label.ts";
import { arrowColors, boxColorStyles, boxColors } from "./flowchart-palette.ts";
import { type Flowchart, readFlowchart } from "./flowchart-text.ts";

function read(text: string): Flowchart {
  const reading = readFlowchart(text);
  if (!reading.ok)
    throw new Error(
      `unread at line ${reading.line}: ${reading.reason}\n${text}`,
    );
  return reading.chart;
}

const lineText = (chart: Flowchart, line: number) =>
  (chart.lines[line - 1]?.pieces ?? []).map((piece) => piece.text).join("");

// Each arrow's linkStyle styles: the last statement naming it wins.
function arrowStyles(chart: Flowchart): string[] {
  const styles = chart.arrows.map(() => "");
  for (const st of chart.statements)
    if (st.kind === "linkStyle" && st.indexes && st.list)
      for (const index of st.indexes)
        styles[index] = lineText(chart, st.list.line)
          .slice(st.list.to, st.span.to)
          .trim();
  return styles;
}

// Whether a line holds a statement the edit concerns: one naming its box,
// arrow ends or group, or a class, linkStyle or group line it maintains.
function concerns(
  chart: Flowchart,
  edit: FlowchartEdit,
): (line: string) => boolean {
  const names = new Set<string>();
  let classes = false;
  let links = false;
  let groupLines = false;
  const arrow = (index: number) => {
    const found = chart.arrows[index];
    if (found)
      for (const name of [found.from, found.to, found.id ?? ""])
        names.add(name);
  };
  switch (edit.kind) {
    case "add_box":
      names.add(edit.id);
      classes = true;
      groupLines = true;
      break;
    case "set_box_label":
    case "set_box_shape":
    case "set_box_color":
      names.add(edit.box);
      classes = true;
      break;
    case "delete_box":
    case "move_box":
      names.add(edit.box);
      classes = true;
      links = true;
      groupLines = true;
      break;
    case "add_arrow":
      for (const name of [edit.id, edit.from, edit.to]) names.add(name);
      break;
    case "set_arrow_label":
    case "set_arrow_style":
    case "set_arrow_color":
    case "delete_arrow":
      arrow(edit.arrow);
      classes = true;
      links = true;
      break;
    case "name_arrows":
      for (const index of edit.arrows) arrow(index);
      classes = true;
      links = true;
      break;
    case "add_group":
      for (const name of [edit.id, ...edit.boxes]) names.add(name);
      classes = true;
      links = true;
      groupLines = true;
      break;
    case "set_group_title":
    case "ungroup":
      names.add(edit.group);
      classes = true;
      links = true;
      groupLines = true;
      break;
  }
  return (line) =>
    line.split(/[^A-Za-z0-9_.-]+/).some((word) => names.has(word)) ||
    (classes && /^\s*(class|classDef)\b/.test(line)) ||
    (links && /^\s*linkStyle\b/.test(line)) ||
    (groupLines && /^\s*(subgraph|end|direction)\b/.test(line));
}

const lines = (text: string) => text.split(/\r?\n/);

// What is wrong with an edit's text: lines it should not have touched, a
// changed line end or final newline, or a model change other than its own.
function editFaults(
  text: string,
  chart: Flowchart,
  edit: FlowchartEdit,
): string[] {
  const edited = editFlowchart(chart, edit);
  const reading = readFlowchart(edited);
  if (!reading.ok) return [`unread at ${reading.line}: ${reading.reason}`];
  const concerned = concerns(chart, edit);
  const before = lines(text);
  const after = lines(edited);
  const faults: string[] = [];
  // Every line the edit does not concern stays, in its order.
  let at = 0;
  for (const line of before.filter((candidate) => !concerned(candidate))) {
    while (at < after.length && after[at] !== line) at += 1;
    if (at === after.length) faults.push(`lost ${JSON.stringify(line)}`);
    else at += 1;
  }
  // A new line concerns the edit or rewrites lines that do.
  const words = (line: string) =>
    line.split(/[^A-Za-z0-9_.-]+/).filter(Boolean);
  const rewritten = new Set(before.filter(concerned).flatMap(words));
  const unused = [...before];
  for (const line of after) {
    const index = unused.indexOf(line);
    if (index >= 0) unused.splice(index, 1);
    else if (
      !concerned(line) &&
      !words(line).every((word) => rewritten.has(word))
    )
      faults.push(`wrote ${JSON.stringify(line)}`);
  }
  const crlf = text.includes("\r\n");
  if ((edited.match(/\r?\n/g) ?? []).some((end) => (end === "\r\n") !== crlf))
    faults.push("line ends changed");
  // A text keeps its final newline, or its lack, unless the edit removed
  // its last line.
  if (
    lines(edited).at(-1) === lines(text).at(-1) &&
    text.endsWith("\n") !== edited.endsWith("\n")
  )
    faults.push("final newline changed");
  faults.push(
    ...editProblems(
      chart,
      edit,
      reading.chart,
      new Set(Object.keys(reading.chart.paletteClasses)),
      {
        before: arrowStyles(chart),
        after: arrowStyles(reading.chart),
      },
    ),
  );
  return faults;
}

// WCAG 2 relative luminance and contrast ratio.
function luminance(hex: string): number {
  const channel = (index: number) => {
    const value =
      Number.parseInt(hex.slice(1 + index * 2, 3 + index * 2), 16) / 255;
    return value <= 0.03928 ? value / 12.92 : ((value + 0.055) / 1.055) ** 2.4;
  };
  return 0.2126 * channel(0) + 0.7152 * channel(1) + 0.0722 * channel(2);
}
const contrast = (a: string, b: string) => {
  const [light, dark] = [luminance(a), luminance(b)].sort((x, y) => y - x);
  return ((light as number) + 0.05) / ((dark as number) + 0.05);
};

describe("slide kit flowchart edits", () => {
  it("change only the lines naming what they edit and make exactly their change, for every edit kind on 300 generated charts", () => {
    const texts = sampleFlowcharts(300, 2);
    const failures: string[] = [];
    const made = new Map<string, number>();
    texts.forEach((text, index) => {
      const chart = read(text);
      for (const kind of editKinds) {
        const edit = sampleEdit(chart, kind, index);
        if (!edit) continue;
        made.set(kind, (made.get(kind) ?? 0) + 1);
        const faults = editFaults(text, chart, edit);
        if (faults.length > 0)
          failures.push(
            `${JSON.stringify(edit)}\n${faults.join("\n")}\n${text}`,
          );
      }
    });
    expect(failures.slice(0, 3)).toEqual([]);
    for (const kind of editKinds)
      expect([kind, (made.get(kind) ?? 0) > 50]).toEqual([kind, true]);
  });

  it("write hostile labels, titles and arrow labels so Mermaid shows exactly the text given", () => {
    const chart = read(
      "flowchart LR\n  A e1@--> B\n  subgraph g1\n    C\n  end\n",
    );
    for (const label of hostileLabels) {
      const box = read(
        editFlowchart(chart, { kind: "set_box_label", box: "A", label }),
      );
      expect(box.boxes[0]?.label).toBe(label);
      const added = read(
        editFlowchart(chart, {
          kind: "add_box",
          id: "n1",
          label,
          shape: "odd",
          group: "g1",
        }),
      );
      expect(added.boxes.find((found) => found.id === "n1")).toMatchObject({
        label,
        group: "g1",
      });
      const arrow = read(
        editFlowchart(chart, { kind: "set_arrow_label", arrow: 0, label }),
      );
      expect(arrow.arrows[0]).toMatchObject({ id: "e1", label });
      const group = read(
        editFlowchart(chart, {
          kind: "set_group_title",
          group: "g1",
          title: label,
        }),
      );
      expect(group.groups[0]).toMatchObject({
        id: "g1",
        title: label,
        boxes: ["C"],
      });
    }
    // Text Mermaid cannot show as given is refused, not changed.
    for (const label of [
      "  padded",
      "two  spaces",
      "tab\there",
      "a\\nb\nc",
      "ﬂ°x",
    ]) {
      expect(writableLabel(label)).toBe(false);
      expect(() =>
        editFlowchart(chart, { kind: "set_box_label", box: "A", label }),
      ).toThrow(/flowchart_label_unwritable/);
    }
  });

  it("keep linkStyle indexes on their arrows and drop the indexes and lines of deleted arrows", () => {
    const text = [
      "flowchart TB",
      "  A --> B",
      "  B --> C & D",
      "  %% styles",
      "  linkStyle 0,2 stroke:#b42318",
      "  linkStyle 1 stroke:#1d4f91",
      "",
    ].join("\n");
    const chart = read(text);
    expect(editFlowchart(chart, { kind: "delete_arrow", arrow: 1 })).toBe(
      [
        "flowchart TB",
        "  A --> B",
        "  C & D",
        "  B --> D",
        "  %% styles",
        "  linkStyle 0,1 stroke:#b42318",
        "",
      ].join("\n"),
    );
    // B stays named where Mermaid creates it, keeping the boxes' order.
    expect(editFlowchart(chart, { kind: "delete_box", box: "A" })).toBe(
      [
        "flowchart TB",
        "  B",
        "  B --> C & D",
        "  %% styles",
        "  linkStyle 1 stroke:#b42318",
        "  linkStyle 0 stroke:#1d4f91",
        "",
      ].join("\n"),
    );
  });

  it("color boxes and arrows with palette classes defined once after the last statement and leave an analyst's classes alone", () => {
    const text = [
      "flowchart TB",
      "  A[Mail]:::hit --> B",
      "  classDef hit fill:#fde2e1,stroke:#b42318",
      "  classDef red fill:#000",
    ].join("\r\n");
    const red = editFlowchart(read(text), {
      kind: "set_box_color",
      box: "A",
      color: "red",
    });
    // A mention takes one class: the color goes on a class statement.
    expect(red).toBe(
      [
        "flowchart TB",
        "  A[Mail]:::hit --> B",
        "  classDef hit fill:#fde2e1,stroke:#b42318",
        "  classDef red fill:#000",
        `  classDef deck_red ${boxColorStyles("red").join(",")}`,
        "  class A deck_red",
      ].join("\r\n"),
    );
    const both = editFlowchart(read(red), {
      kind: "set_box_color",
      box: "B",
      color: "red",
    });
    expect(
      lines(both).filter((line) => line.includes("classDef deck_red")),
    ).toHaveLength(1);
    expect(read(both).boxes.map((box) => box.color)).toEqual(["red", "red"]);
    const arrow = editFlowchart(read(both), {
      kind: "set_arrow_color",
      arrow: 0,
      color: "navy",
    });
    expect(lines(arrow)[1]).toBe("  A[Mail]:::hit e1@--> B:::deck_red");
    expect(lines(arrow).slice(-2)).toEqual([
      "  classDef navy_line stroke:#0b2545,fill:none",
      "  class e1 navy_line",
    ]);
    expect(read(arrow).arrows[0]).toMatchObject({ id: "e1", color: "navy" });
    const none = editFlowchart(read(arrow), {
      kind: "set_box_color",
      box: "A",
      color: null,
    });
    expect(lines(none)[1]).toBe("  A[Mail]:::hit e1@--> B:::deck_red");
    expect(read(none).boxes[0]).toMatchObject({
      color: null,
      classes: ["hit"],
    });
  });

  it("refuse unknown boxes, arrows and groups, used or unreadable IDs and unwritable arrows with a clear error", () => {
    const chart = read(
      "flowchart TB\n  A e1@--> B\n  subgraph g1\n    C\n  end\n  classDef hit fill:#f00\n",
    );
    const refused: readonly [FlowchartEdit, RegExp][] = [
      [
        { kind: "set_box_label", box: "Z", label: "x" },
        /flowchart_edit_unknown_box: "Z"/,
      ],
      [{ kind: "delete_box", box: "g1" }, /flowchart_edit_unknown_box/],
      [
        { kind: "set_arrow_color", arrow: 1, color: "red" },
        /flowchart_edit_unknown_arrow: 1/,
      ],
      [{ kind: "ungroup", group: "A" }, /flowchart_edit_unknown_group: "A"/],
      [
        { kind: "move_box", box: "A", group: "g9" },
        /flowchart_edit_unknown_group/,
      ],
      [
        { kind: "add_box", id: "B", label: "x", shape: "square" },
        /flowchart_edit_unusable_id: "B"/,
      ],
      [
        { kind: "add_box", id: "hit", label: "x", shape: "square" },
        /flowchart_edit_unusable_id/,
      ],
      [
        { kind: "add_box", id: "L_A_B_0", label: "x", shape: "square" },
        /flowchart_edit_unusable_id/,
      ],
      [
        { kind: "add_box", id: "end", label: "x", shape: "square" },
        /flowchart_edit_unusable_id/,
      ],
      [
        { kind: "add_box", id: "a b", label: "x", shape: "square" },
        /flowchart_edit_unusable_id/,
      ],
      [
        {
          kind: "add_arrow",
          id: "e1",
          from: "A",
          to: "B",
          label: "",
          line: "solid",
          head: "arrow",
        },
        /flowchart_edit_unusable_id: "e1"/,
      ],
      [
        {
          kind: "add_arrow",
          id: "e2",
          from: "A",
          to: "Q",
          label: "",
          line: "solid",
          head: "arrow",
        },
        /flowchart_edit_unknown_box: "Q"/,
      ],
      [
        {
          kind: "add_arrow",
          id: "e2",
          from: "A",
          to: "B",
          label: "",
          line: "invisible",
          head: "arrow",
        },
        /flowchart_edit_unwritable_arrow/,
      ],
      [
        { kind: "add_group", id: "g1", title: "x", boxes: [] },
        /flowchart_edit_unusable_id: "g1"/,
      ],
    ];
    for (const [edit, error] of refused)
      expect(() => editFlowchart(chart, edit)).toThrow(error);
  });

  it("give new box, arrow and group IDs no box, arrow, group, class or generated arrow ID uses", () => {
    const chart = read(
      "flowchart TB\n  n1 e1@--> n2\n  e2 --> g1\n  subgraph g2\n    n3\n  end\n  classDef n4 fill:#f00\n  class n1 g3\n",
    );
    expect([newBoxId(chart), newArrowId(chart), newGroupId(chart)]).toEqual([
      "n5",
      "e3",
      "g4",
    ]);
    const added = read(
      editFlowchart(chart, {
        kind: "add_arrow",
        id: newArrowId(chart),
        from: "n1",
        to: "g2",
        label: "",
        line: "solid",
        head: "arrow",
      }),
    );
    // The new arrow is the last, found by its ID.
    expect(added.arrows.at(-1)).toMatchObject({
      index: 2,
      id: "e3",
      from: "n1",
      to: "g2",
    });
  });

  it("draw palette box text at a contrast ratio of at least 4.5:1 on its fill", () => {
    for (const color of boxColors) {
      const styles = Object.fromEntries(
        boxColorStyles(color).map(
          (style) => style.split(":") as [string, string],
        ),
      );
      expect([
        color,
        contrast(styles.color as string, styles.fill as string) >= 4.5,
      ]).toEqual([color, true]);
    }
    expect(arrowColors).toEqual(
      boxColors.filter((color) => color !== "dashed"),
    );
  });
});
