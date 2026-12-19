import type { MermaidConfig } from "mermaid";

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
    themeCSS:
      ".eventWrapper { filter: none !important; } .rect { filter: none !important; } .tick text { font-size: 15px !important; }",
    fontFamily: deckFontFamily,
    theme: "default",
    look: "classic",
    layout: options.placed ? placedLayoutName : "elk",
    themeVariables: {
      fontFamily: deckFontFamily,
      fontSize: "23px",
      clusterBkg: "#f7f7f8",
      clusterBorder: "#c9c9d1",
      edgeLabelBackground: "#ffffff",
      lineColor: "#52525b",
      critBkgColor: "#fb9a84",
      critBorderColor: "#7c2d12",
      taskBkgColor: "#fde3c8",
      taskBorderColor: "#9a3412",
      taskTextColor: "#431407",
      activeTaskBkgColor: "#93c5fd",
      activeTaskBorderColor: "#1d4f91",
      doneTaskBkgColor: "#e4e4e7",
      doneTaskBorderColor: "#71717a",
      noteBkgColor: "#fff7d6",
      noteBorderColor: "#a16207",
      actorBkg: "#f4f4f5",
      actorBorder: "#52525b",
      actorLineColor: "#a1a1aa",
      labelBoxBkgColor: "#f4f4f5",
      labelBoxBorderColor: "#71717a",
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
  };
}
