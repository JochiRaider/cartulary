import {
  deckIconNames,
  diagramHeaders,
  diagramTypes,
} from "@cartulary/slide-kit";
import { describe, expect, it } from "vitest";

import { diagramTextSuggestions } from "./diagramTextWords";

// The caret stands at the last `|`; the result names the replaced part and
// each entry as `label` or, where they differ, `label=>insert`.
function at(marked: string, asked = false) {
  const caret = marked.lastIndexOf("|");
  const text = marked.slice(0, caret) + marked.slice(caret + 1);
  const found = diagramTextSuggestions(text, caret, asked);
  return found === null
    ? null
    : {
        replaces: text.slice(found.from, found.to),
        entries: found.entries.map(({ label, insert }) =>
          label === insert ? label : `${label}=>${insert}`,
        ),
      };
}

describe("diagram text suggestions", () => {
  it("offer the word that begins a diagram of each allowed type for the text's first word, and nothing unasked for an empty word", () => {
    const every = diagramTypes.map((type) => diagramHeaders[type][0]);
    expect(every).toEqual([
      "flowchart",
      "sequenceDiagram",
      "gantt",
      "timeline",
      "stateDiagram-v2",
      "xychart",
      "pie",
      "quadrantChart",
      "sankey",
      "ishikawa",
    ]);
    expect(at("|")).toBeNull();
    expect(at("|", true)).toEqual({ replaces: "", entries: every });
    expect(at("fl|")).toEqual({ replaces: "fl", entries: ["flowchart"] });
    expect(at("s|")).toEqual({
      replaces: "s",
      entries: ["sequenceDiagram", "stateDiagram-v2", "sankey"],
    });
    // Letter case does not matter, and the entry keeps its own.
    expect(at("SEQ|")).toEqual({
      replaces: "SEQ",
      entries: ["sequenceDiagram"],
    });
    // Blank lines and comments may come first.
    expect(at("\n%% draft\n  ga|")).toEqual({
      replaces: "ga",
      entries: ["gantt"],
    });
    // An entry replaces the whole word the caret stands in.
    expect(at("flow|chrt LR\n  A --> B")).toEqual({
      replaces: "flowchrt",
      entries: ["flowchart"],
    });
    // A word spelled in full has nothing left to offer; nor has a word
    // that begins no entry.
    expect(at("flowchart|")).toBeNull();
    expect(at("class|")).toBeNull();
    expect(at("pie|")).toBeNull();
    expect(at("pi|")).toEqual({ replaces: "pi", entries: ["pie"] });
    // Only the first word begins the diagram.
    expect(at("flowchart L|")).toBeNull();
    // The first line holds no name, whatever the other lines hold.
    expect(at("flowchart L|\n  Left --> Right")).toBeNull();
    expect(at("sequenceDiagram A|\n  participant Alice")).toBeNull();
    expect(at("flowchart LR\n  fl|")).toBeNull();
    expect(at("flowchart LR\n|", true)).toBeNull();
    // Front matter and the like are not a first word.
    expect(at("---\nfl|")).toBeNull();
  });

  it("offer the boxes of a flowchart, the participants of a sequence and the states of a state diagram that other lines hold, outside labels and messages", () => {
    const flow = "flowchart LR\n  Alpha[First] --> Beta\n  Alpine --> Beta\n";
    expect(at(`${flow}  Al|`)).toEqual({
      replaces: "Al",
      entries: ["Alpha", "Alpine"],
    });
    expect(at(`${flow}  Beta --> alp|`)).toEqual({
      replaces: "alp",
      entries: ["Alpha", "Alpine"],
    });
    expect(at(`${flow}  |`)).toBeNull();
    expect(at(`${flow}  |`, true)).toEqual({
      replaces: "",
      entries: ["Alpha", "Beta", "Alpine"],
    });
    expect(at(`${flow}  Be|ta2 --> Alpha`)).toEqual({
      replaces: "Beta2",
      entries: ["Beta"],
    });
    // A name spelled in full, and the name only the caret's line holds.
    expect(at(`${flow}  Beta|`)).toBeNull();
    expect(at("flowchart LR\n  Gamma --> Ga|")).toBeNull();
    // Words the diagram shows are not names: a label, a quoted text, an
    // arrow's text, a form.
    expect(at(`${flow}  New[Al|`)).toBeNull();
    expect(at(`${flow}  New("Al|`)).toBeNull();
    expect(at(`${flow}  Beta -->|Al|`)).toBeNull();
    expect(at(`${flow}  Beta@{ label: Al|`)).toBeNull();
    expect(at(`${flow}  %% Al|`)).toBeNull();
    // A flowchart the slide kit's reader cannot read offers no names.
    expect(at("flowchart LR\n  Alpha --> Beta\n  Beta@{{\n  Al|")).toBeNull();

    const sequence =
      "sequenceDiagram\n  participant Alice\n  actor Bob as B2\n  Carol->>Dave: Alarm\n  Dave-->>Carol: ok\n  participant Help Desk\n";
    expect(at(`${sequence}  Al|`)).toEqual({
      replaces: "Al",
      entries: ["Alice"],
    });
    expect(at(`${sequence}  Carol->>d|`)).toEqual({
      replaces: "d",
      entries: ["Dave"],
    });
    expect(at(`${sequence}  |`, true)).toEqual({
      replaces: "",
      entries: ["Alice", "Bob", "Carol", "Dave"],
    });
    // The message after the colon is words, not names.
    expect(at(`${sequence}  Alice->>Bob: Al|`)).toBeNull();

    const state =
      'stateDiagram-v2\n  [*] --> Idle\n  Idle --> Moving: go\n  state "Long stay" as Parked\n  state Fork <<fork>>\n  Crash: Stopped hard\n';
    expect(at(`${state}  |`, true)).toEqual({
      replaces: "",
      entries: ["Idle", "Moving", "Parked", "Fork", "Crash"],
    });
    expect(at(`${state}  Moving --> p|`)).toEqual({
      replaces: "p",
      entries: ["Parked"],
    });
    expect(at(`${state}  Idle: Mo|`)).toBeNull();
    expect(at(`${state}  state "Mo|`)).toBeNull();

    // The other types hold no names the list offers, and a text that begins
    // no allowed type offers nothing.
    expect(at("gantt\n  title Plan\n  ti|")).toBeNull();
    expect(at("pie\n  |", true)).toBeNull();
    expect(at("classDiagram\n  Animal <|-- Duck\n  An|")).toBeNull();
  });

  it("offer the deck icon list after icon: in a flowchart box's form and write the whole value, in quotes after one space", () => {
    const start = "flowchart LR\n  ws[WS-207]@{ icon:";
    const all = deckIconNames.map((name) => `${name}=> "deck:${name}"`);
    expect(all).toHaveLength(40);
    // Unasked, an empty word offers nothing; asked, the whole list.
    expect(at(`${start} |}`)).toBeNull();
    expect(at(`${start}|}`)).toBeNull();
    expect(at(`${start} |}`, true)).toEqual({ replaces: " ", entries: all });
    expect(at(`${start}|}`, true)).toEqual({ replaces: "", entries: all });
    // By name, and by the written form with its prefix.
    expect(at(`${start} sh|`)).toEqual({
      replaces: " sh",
      entries: ['shield=> "deck:shield"'],
    });
    expect(at(`${start} "deck:se|" }`)).toEqual({
      replaces: ' "deck:se"',
      entries: [
        'server=> "deck:server"',
        'service-account=> "deck:service-account"',
      ],
    });
    expect(at(`${start} deck:|`)).toEqual({
      replaces: " deck:",
      entries: all,
    });
    // A bare name does not draw, so it is still offered when typed in full;
    // the written form in full has nothing left to offer.
    expect(at(`${start} key|`)).toEqual({
      replaces: " key",
      entries: ['key=> "deck:key"'],
    });
    expect(at(`${start} "deck:key|`)).toBeNull();
    expect(at(`${start} "fa:fa-|`)).toBeNull();
    // Another member of the form, and a form outside a flowchart.
    expect(at(`${start} "deck:key", label: "se|`)).toBeNull();
    expect(
      at("sequenceDiagram\n  participant A\n  participant B@{ icon: se|"),
    ).toBeNull();
  });
});
