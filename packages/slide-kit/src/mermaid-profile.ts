import type { MermaidConfig } from "mermaid";

import { ink, paper, slideText } from "./colors.ts";
import { deckFontFamily } from "./fonts.ts";

// Reporting's release profile: generated reports' standalone SVG and their
// Slidev diagrams. Its values are pinned with Reporting's renderer output and
// do not follow the deck profile. Each call returns a fresh object, so
// Mermaid's initialization cannot change a later stage.
export function releaseMermaidProfile(): MermaidConfig {
  return {
    startOnLoad: false,
    layout: "elk",
    securityLevel: "strict",
    htmlLabels: false,
    deterministicIds: true,
    deterministicIDSeed: "cartulary",
    fontFamily: "sans-serif",
    theme: "default",
    look: "classic",
    flowchart: { htmlLabels: false, curve: "linear", useMaxWidth: false },
    sequence: {
      useMaxWidth: false,
      actorFontFamily: "sans-serif",
      messageFontFamily: "sans-serif",
      noteFontFamily: "sans-serif",
    },
  };
}

// A box label breaks only where the analyst typed <br>. Mermaid otherwise
// wraps a label wider than a fixed width (120 px from Mermaid 12) and splits
// a single word wider than that by characters, so an address or a host name
// such as 192.168.10.24 would print across two lines. A long label widens its
// box instead, and the slide fits the drawing to its block. Mermaid gives an
// arrow label no setting: it wraps at a fixed 200 px, about 17 characters at
// the deck's 23 px, which every IPv4 address fits.
const labelsBreakOnlyWhereTyped = Number.POSITIVE_INFINITY;

// The deck layout plug-in's name (§9.3); a host registers it before drawing.
export const placedLayoutName = "cartulary-placed";

// What a drawing shows before the analyst colors anything: a light grey
// fill, a grey line and slide text. Hue then means something the analyst or
// the diagram said: a palette class, a note, a Gantt task's status.
const neutralFill = "#f4f4f5";
const neutralLine = ink.grey;
const groupFill = "#f7f7f8";
const groupLine = "#c9c9d1";

// Mermaid colors a timeline's sections from a twelve-step scale of hues it
// derives from its own primary color. A timeline has no statement that
// colors a section, so every step is neutral: the fill, the line under each
// node, and the label.
const timelineSteps = 12;
const everyStep = (name: string, color: string) =>
  Object.fromEntries(
    Array.from({ length: timelineSteps }, (_, step) => [
      `${name}${step}`,
      color,
    ]),
  );

// What tells one chart series or pie slice from the next, in order: the
// deck's blue and red inks, then four hues chosen so that any two of the six
// stay apart for a reader with or without a color vision deficiency. Each is
// at least 4.5:1 on the slide, so a line or a bar passes Design's 3:1 for a
// mark, and a pie's white percentage passes 4.5:1 on every slice. A seventh
// series takes the first color again.
const chartSeries = [
  ink.blue,
  ink.red,
  "#a45b9f",
  "#0f825e",
  "#8f0272",
  "#5e69e8",
] as const;

// Mermaid colors a pie from twelve variables and starts again after them.
// The last slice touches the first, so the second six leave the first color
// out: no pie of up to twelve slices ends on the color it began with.
const pieSliceColors = Object.fromEntries(
  [...chartSeries, ...chartSeries.slice(1), chartSeries[1]].map(
    (color, slice) => [`pie${slice + 1}`, color],
  ),
);

// Three paints no theme variable reaches. A Gantt grid line names its own
// stroke. Mermaid styles a sequence message's arrow and cross heads with the
// message color, but leaves its filled and half heads to the text color and
// draws its stick heads black.
const paintNoVariableReaches = [
  `.grid .tick line { stroke: ${neutralLine}; }`,
  `[id$="-filled-head"] path, [id$="-solidTopArrowHead"] path, [id$="-solidBottomArrowHead"] path { fill: ${neutralLine}; }`,
  `[id$="-stickTopArrowHead"] path, [id$="-stickBottomArrowHead"] path { stroke: ${neutralLine}; }`,
];

// The deck's drawing colors. Mermaid's default theme derives its variables
// from a lavender primary color, and fixes several of them before it reads a
// host's values, so a variable left to Mermaid can draw Mermaid's color.
// Each line here changes what one of the allowed types draws; a
// variable that is absent draws nothing in them or already has the deck's
// value. The slide kit's drawing test holds that no other color is drawn.
const deckThemeColors = {
  // The base colors Mermaid derives boxes, participants and titles from.
  mainBkg: neutralFill,
  border1: neutralLine,
  textColor: slideText,
  lineColor: neutralLine,
  // Flowchart.
  clusterBkg: groupFill,
  clusterBorder: groupLine,
  edgeLabelBackground: paper,
  // State.
  stateBkg: neutralFill,
  transitionColor: neutralLine,
  transitionLabelColor: slideText,
  labelBackgroundColor: paper,
  compositeTitleBackground: neutralFill,
  altBackground: groupFill,
  // Sequence.
  actorTextColor: slideText,
  actorLineColor: "#a1a1aa",
  signalColor: neutralLine,
  labelBoxBorderColor: "#71717a",
  activationBkgColor: neutralFill,
  activationBorderColor: neutralLine,
  // Notes, in sequence and state drawings.
  noteBkgColor: "#fff7d6",
  noteBorderColor: "#a16207",
  // Gantt: a task's fill says its status.
  sectionBkgColor: neutralFill,
  gridColor: neutralLine,
  vertLineColor: ink.navy,
  taskBkgColor: "#fde3c8",
  taskBorderColor: "#9a3412",
  taskTextColor: "#431407",
  taskTextDarkColor: slideText,
  activeTaskBkgColor: "#93c5fd",
  activeTaskBorderColor: "#1d4f91",
  doneTaskBkgColor: "#e4e4e7",
  doneTaskBorderColor: "#71717a",
  critBkgColor: "#fb9a84",
  critBorderColor: "#7c2d12",
  // Timeline.
  ...everyStep("cScale", neutralFill),
  ...everyStep("cScaleInv", neutralLine),
  ...everyStep("cScaleLabel", slideText),
  // Bar and line chart: a color for each series, slide text, grey axes.
  xyChart: {
    plotColorPalette: chartSeries.join(","),
    titleColor: slideText,
    legendTextColor: slideText,
    xAxisLabelColor: slideText,
    xAxisTitleColor: slideText,
    xAxisTickColor: neutralLine,
    xAxisLineColor: neutralLine,
    yAxisLabelColor: slideText,
    yAxisTitleColor: slideText,
    yAxisTickColor: neutralLine,
    yAxisLineColor: neutralLine,
  },
  // Pie chart: slices at full strength with the slide showing between
  // them, a white percentage on each, and no ring around the circle.
  ...pieSliceColors,
  pieOpacity: "1",
  pieStrokeColor: paper,
  pieOuterStrokeWidth: "0px",
  pieOuterStrokeColor: paper,
  pieSectionTextColor: paper,
  pieTitleTextColor: slideText,
  pieLegendTextColor: slideText,
};

// Report Composition REQ-RC-112: one profile for the builder and the
// renderer. Strict security, no HTML labels, deterministic IDs with a fixed
// seed and handDrawnSeed, the deck font and no drawing filters. The visual
// values are the design samples' (tracker §4.4). maxTextSize admits the
// whole 64 KiB of diagram text, which Mermaid would otherwise replace with an
// error drawing. A flowchart with hand-placed boxes uses the placed layout.
export function deckMermaidProfile(
  options: { placed: boolean } = { placed: false },
): MermaidConfig {
  return {
    startOnLoad: false,
    securityLevel: "strict",
    htmlLabels: false,
    deterministicIds: true,
    deterministicIDSeed: "cartulary",
    handDrawnSeed: 1,
    maxTextSize: 64 * 1024,
    suppressErrorRendering: true,
    // Timeline events and sequence rect regions carry CSS filters; the deck
    // conversion refuses every filter, so the profile switches them off.
    themeCSS: [
      ".eventWrapper { filter: none !important; }",
      ".rect { filter: none !important; }",
      ".tick text { font-size: 15px !important; }",
      ...paintNoVariableReaches,
    ].join(" "),
    fontFamily: deckFontFamily,
    theme: "default",
    look: "classic",
    layout: options.placed ? placedLayoutName : "elk",
    themeVariables: {
      fontFamily: deckFontFamily,
      fontSize: "23px",
      pieTitleTextSize: "20px",
      ...deckThemeColors,
    },
    flowchart: {
      htmlLabels: false,
      curve: "basis",
      useMaxWidth: false,
      nodeSpacing: 40,
      rankSpacing: 54,
      wrappingWidth: labelsBreakOnlyWhereTyped,
    },
    sequence: {
      useMaxWidth: false,
      actorFontFamily: deckFontFamily,
      messageFontFamily: deckFontFamily,
      noteFontFamily: deckFontFamily,
      messageFontSize: 19,
      actorFontSize: 19,
      noteFontSize: 18,
      actorMargin: 34,
      width: 138,
      height: 46,
      messageMargin: 26,
      mirrorActors: false,
    },
    gantt: {
      useMaxWidth: false,
      useWidth: 1180,
      barHeight: 34,
      barGap: 9,
      topPadding: 44,
      fontSize: 18,
      sectionFontSize: 18,
      leftPadding: 130,
      numberSectionStyles: 2,
    },
    timeline: { useMaxWidth: false },
    state: { useMaxWidth: false, wrappingWidth: labelsBreakOnlyWhereTyped },
    // A chart's own size is Mermaid's: 700 by 500 for bars and lines, 450
    // high for a pie. Tick labels match a Gantt chart's. Mermaid sizes a bar
    // and line chart to its container whatever `useMaxWidth` says, and a
    // slide places a drawing by its view box, so the setting is left out.
    xyChart: {
      legendFontSize: 15,
      xAxis: { labelFontSize: 15, titleFontSize: 17 },
      yAxis: { labelFontSize: 15, titleFontSize: 17 },
    },
    pie: { useMaxWidth: false },
  };
}
