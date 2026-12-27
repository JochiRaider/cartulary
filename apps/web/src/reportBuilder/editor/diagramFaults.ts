// Why a diagram is not drawn, in plain words (Report Composition REQ-RC-111,
// Table 9-A and Table 11-B; design §13.2 and §14.2).

import {
  type DiagramConstruct,
  type DiagramType,
  diagramTypes,
} from "@cartulary/slide-kit";

import type { DiagramViewFault } from "../view/slideViewController";

const constructs: Readonly<Record<DiagramConstruct, string>> = {
  directive: "It uses a configuration directive (%%{ }%%).",
  front_matter: "It uses front matter (a --- block).",
  click: "It uses a click statement.",
  href: "It uses a statement that opens an address.",
  call: "It uses a statement that calls a function.",
  link: "It uses a link statement.",
  links: "It uses a links statement.",
  img: "A box uses an image (img).",
  icon: "A box uses an icon outside the deck icon list, or a participant uses an icon.",
  url: "A style uses url().",
  excludes: "A Gantt chart uses excludes.",
  flowchart_boxes: "A flowchart holds at most 80 boxes.",
  flowchart_arrows: "A flowchart holds at most 160 arrows.",
  sequence_participants: "A sequence holds at most 24 participants.",
  sequence_messages: "A sequence holds at most 160 messages.",
  gantt_tasks: "A Gantt chart holds at most 160 tasks.",
  timeline_events: "A timeline holds at most 160 events.",
  state_states: "A state diagram holds at most 160 states.",
  xychart_values: "A bar and line chart plots at most 400 values.",
  pie_slices: "A pie chart holds at most 160 slices.",
  quadrant_points: "A quadrant chart holds at most 160 points.",
  sankey_links: "A Sankey diagram holds at most 160 links.",
  fishbone_causes: "A fishbone diagram holds at most 160 causes.",
};

// What an analyst calls each type a slide draws (REQ-RC-110).
const typeNames: Readonly<Record<DiagramType, string>> = {
  flowchart: "flowcharts",
  sequence: "sequences",
  gantt: "Gantt charts",
  timeline: "timelines",
  state: "state diagrams",
  xychart: "bar and line charts",
  pie: "pie charts",
  quadrant: "quadrant charts",
  sankey: "Sankey diagrams",
  fishbone: "fishbone diagrams",
};
const drawnTypes = diagramTypes.map((type) => typeNames[type]);

function reason(fault: DiagramViewFault): string {
  switch (fault.reason) {
    case "diagram_unparsable":
      return fault.line === null
        ? "The text does not parse."
        : `Line ${fault.line} does not parse.`;
    case "diagram_layout_failed":
      return "The diagram could not be laid out.";
    case "diagram_type_unsupported":
      return `Only ${drawnTypes.slice(0, -1).join(", ")} and ${drawnTypes.at(-1)} are drawn.`;
    case "diagram_construct_refused": {
      if (fault.construct === null)
        return "It uses something a slide does not draw.";
      const sentence = constructs[fault.construct];
      // The line of the statement, when the text check found it there.
      return fault.line === null
        ? sentence
        : `${sentence.slice(0, -1)} on line ${fault.line}.`;
    }
    case "diagram_conversion_refused":
      return "The drawing holds content a slide cannot show.";
  }
}

/** The message shown next to the diagram text. */
export function diagramFaultMessage(fault: DiagramViewFault): string {
  return `Diagram not drawn. ${reason(fault)}`;
}

/**
 * The polite announcement for a parse or layout fault (§14.2), or null for
 * the other reasons, which §14.2 does not announce.
 */
export function diagramFaultAnnouncement(
  fault: DiagramViewFault,
): string | null {
  if (fault.reason === "diagram_layout_failed")
    return diagramFaultMessage(fault);
  if (fault.reason !== "diagram_unparsable") return null;
  return fault.line === null
    ? "Diagram not drawn"
    : `Diagram not drawn, line ${fault.line}`;
}
