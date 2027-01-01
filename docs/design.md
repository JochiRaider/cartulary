---
version: 0.32.0
name: Cartulary
document_class: design-direction-contract
status: adopted/closed-design-contract
design_contract_schema_id: cartulary.design_direction.v1
token_registry_schema_id: cartulary.design_tokens.v1
presentation_contract_schema_id: cartulary.design_presentation.v2
default_theme_id: dark_graphite
description: "A dense graphite workbook-native incident workspace with {colors.accent} as the scarce warm accent for focus, primary action, and active-shell emphasis. The interface keeps the grid as the primary work surface, uses adjacent inspectors for enrichment and review, and presents conflicts, evidence, presence, and progressive structure as local semantic state rather than detached workflow chrome."

colors:
  accent: "#FACC15"
  accent-hover: "#FDE047"
  accent-active: "#EAB308"
  on-accent: "#111827"
  canvas: "#0B0C0F"
  surface-1: "#111318"
  surface-2: "#161A20"
  surface-3: "#1C222B"
  surface-4: "#252B35"
  hairline: "#2B313C"
  hairline-strong: "#3B4352"
  hairline-focus: "{colors.accent}"
  ink: "#F8FAFC"
  ink-muted: "#CBD5E1"
  ink-subtle: "#94A3B8"
  ink-tertiary: "#64748B"
  inverse-canvas: "#F8FAFC"
  inverse-ink: "#0F172A"
  semantic-info: "#60A5FA"
  semantic-success: "#34D399"
  semantic-caution: "#FB923C"
  semantic-conflict: "#F87171"
  semantic-destructive: "#F43F5E"
  semantic-presence-self: "#A78BFA"
  semantic-presence-other: "#22D3EE"
  overlay-scrim: "rgba(0, 0, 0, 0.56)"

typography:
  ui:
    fontFamily: "Inter, ui-sans-serif, system-ui, -apple-system, BlinkMacSystemFont, Segoe UI, sans-serif"
    fontSize: 14px
    fontWeight: 400
    lineHeight: 1.45
    letterSpacing: 0
  grid:
    fontFamily: "Inter, ui-sans-serif, system-ui, sans-serif"
    fontSize: 14px
    fontWeight: 400
    lineHeight: 1.35
    letterSpacing: 0
  surface-title:
    fontFamily: "Inter, ui-sans-serif, system-ui, sans-serif"
    fontSize: 18px
    fontWeight: 600
    lineHeight: 1.25
    letterSpacing: 0
  section-heading:
    fontFamily: "Inter, ui-sans-serif, system-ui, sans-serif"
    fontSize: 16px
    fontWeight: 600
    lineHeight: 1.30
    letterSpacing: 0
  grid-cell:
    fontFamily: "Inter, ui-sans-serif, system-ui, sans-serif"
    fontSize: 14px
    fontWeight: 400
    lineHeight: 1.35
    letterSpacing: 0
  metadata:
    fontFamily: "Inter, ui-sans-serif, system-ui, sans-serif"
    fontSize: 12px
    fontWeight: 500
    lineHeight: 1.30
    letterSpacing: 0
  button:
    fontFamily: "Inter, ui-sans-serif, system-ui, sans-serif"
    fontSize: 13px
    fontWeight: 600
    lineHeight: 1.20
    letterSpacing: 0
  mono:
    fontFamily: "JetBrains Mono, ui-monospace, SFMono-Regular, Menlo, Consolas, monospace"
    fontSize: 12px
    fontWeight: 400
    lineHeight: 1.40
    letterSpacing: 0
  alternate-ui:
    fontFamily: "Geist, Inter, ui-sans-serif, system-ui, sans-serif"
    fontSize: 14px
    fontWeight: 400
    lineHeight: 1.45
    letterSpacing: 0
  alternate-mono:
    fontFamily: "Geist Mono, JetBrains Mono, ui-monospace, SFMono-Regular, Menlo, Consolas, monospace"
    fontSize: 12px
    fontWeight: 400
    lineHeight: 1.40
    letterSpacing: 0
  report-narrative:
    fontFamily: "Source Serif 4, Georgia, Times New Roman, serif"
    fontSize: 16px
    fontWeight: 400
    lineHeight: 1.55
    letterSpacing: 0
  accessible-reading:
    fontFamily: "Atkinson Hyperlegible, Inter, ui-sans-serif, system-ui, sans-serif"
    fontSize: 14px
    fontWeight: 400
    lineHeight: 1.50
    letterSpacing: 0
  compact-metadata:
    fontFamily: "IBM Plex Sans Condensed, Inter, ui-sans-serif, system-ui, sans-serif"
    fontSize: 12px
    fontWeight: 600
    lineHeight: 1.30
    letterSpacing: 0

spacing:
  xxs: 2px
  xs: 4px
  sm: 8px
  md: 12px
  lg: 16px
  xl: 24px
  xxl: 32px
  shell-gap: 8px
  panel-padding: 12px
  inspector-padding: 16px

density:
  compact:
    rowHeight: 24px
    cellPadding: "2px 5px"
    fontSize: 12px
    lineHeight: 1.20
  default:
    rowHeight: 32px
    cellPadding: "3px 7px"
    fontSize: 13px
    lineHeight: 1.25
  comfortable:
    rowHeight: 40px
    cellPadding: "5px 9px"
    fontSize: 14px
    lineHeight: 1.35
  default-mode: default

rounded:
  xs: 3px
  sm: 5px
  md: 7px
  lg: 10px
  xl: 14px
  pill: 9999px

border:
  hairline: "1px solid {colors.hairline}"
  strong: "1px solid {colors.hairline-strong}"
  focus: "2px solid {colors.hairline-focus}"

elevation:
  none: "none"
  panel: "0 1px 2px rgba(0, 0, 0, 0.32)"
  drawer: "-12px 0 32px rgba(0, 0, 0, 0.36)"
  popover: "0 16px 40px rgba(0, 0, 0, 0.44)"

motion:
  duration-fast: 120ms
  duration-normal: 180ms
  duration-reduced-max: 80ms
  easing-standard: "cubic-bezier(0.2, 0, 0, 1)"

layout:
  baseViewport: "1280x720 CSS px"
  zoomDefault: "100%"
  baseMinWidth: 1280px
  baseMinHeight: 720px
  narrowMinWidth: 1024px
  compactMinWidth: 768px
  compactMinHeight: 640px
  topBarHeight: 40px
  viewBarHeight: 40px
  querySummaryHeight: 32px
  queryFooterHeight: 32px
  viewBarSavedViewInlineSize: 15rem
  querySummaryChipMaxInlineSize: 24rem
  statusStripHeight: 32px
  inspectorDefaultWidth: 420px
  inspectorMinWidth: 360px
  inspectorMaxWidth: "min(560px, 45vw)"

components:
  button-primary:
    backgroundColor: "{colors.accent}"
    textColor: "{colors.on-accent}"
    hoverBackgroundColor: "{colors.accent-hover}"
    pressedBackgroundColor: "{colors.accent-active}"
    typography: "{typography.button}"
    rounded: "{rounded.md}"
    padding: "7px 12px"
  button-secondary:
    backgroundColor: "{colors.surface-2}"
    textColor: "{colors.ink}"
    hoverBackgroundColor: "{colors.surface-3}"
    pressedBackgroundColor: "{colors.surface-4}"
    border: "{border.hairline}"
    typography: "{typography.button}"
    rounded: "{rounded.md}"
    padding: "7px 12px"
  button-quiet:
    backgroundColor: "transparent"
    textColor: "{colors.ink-muted}"
    hoverBackgroundColor: "{colors.surface-3}"
    hoverTextColor: "{colors.ink}"
    pressedBackgroundColor: "{colors.surface-4}"
    disabledTextColor: "{colors.ink-subtle}"
    typography: "{typography.button}"
    rounded: "{rounded.xs}"
    padding: "2px 8px"
    minBlockSize: 28px
  button-danger:
    backgroundColor: "transparent"
    textColor: "{colors.semantic-destructive}"
    hoverBackgroundColor: "{colors.surface-2}"
    pressedBackgroundColor: "{colors.semantic-destructive}"
    pressedTextColor: "{colors.on-accent}"
    typography: "{typography.button}"
    rounded: "{rounded.md}"
    padding: "7px 12px"
  text-input:
    backgroundColor: "{colors.surface-1}"
    textColor: "{colors.ink}"
    border: "{border.hairline}"
    rounded: "{rounded.sm}"
    padding: "6px 8px"
  chip:
    backgroundColor: "{colors.surface-2}"
    textColor: "{colors.ink-muted}"
    border: "{border.hairline}"
    rounded: "{rounded.pill}"
    padding: "2px 7px"
  tab:
    textColor: "{colors.ink-muted}"
    selectedTextColor: "{colors.ink}"
    selectedIndicator: "2px solid {colors.accent}"
    hoverBackgroundColor: "{colors.surface-3}"
    pressedBackgroundColor: "{colors.surface-4}"
  menu-item:
    hoverBackgroundColor: "{colors.surface-3}"
    pressedBackgroundColor: "{colors.surface-4}"
  grid-cell:
    backgroundColor: "transparent"
    textColor: "{colors.ink}"
    typography: "{typography.grid-cell}"
    padding: "{density.default.cellPadding}"
  inspector:
    backgroundColor: "{colors.surface-1}"
    textColor: "{colors.ink}"
    border: "{border.hairline}"
    rounded: "{rounded.lg}"
    padding: "{spacing.inspector-padding}"
  icon-inline:
    size: 16px
  icon-toolbar:
    size: 20px
  focus-ring:
    border: "{border.focus}"
    offset: 2px
---

# Cartulary Design Direction

## 1. Status, authority, and scope

Design contract. This document is a design-direction contract for the Cartulary browser application.

Design contract. This document governs only observable UI design behavior in these families: visual language, token interpretation, theme scope, shell composition, responsive presentation, component visual states, local semantic UI states, accessibility presentation, visual fixture expectations, and coding-agent design guardrails.

Design contract. This document MUST NOT define Base Profile or extension-profile implementation conformance. It MUST NOT create routes, public schemas, authorization rules, evidence access semantics, lifecycle transitions, benchmark claims, storage boundaries, extension-profile behavior, record types, field registries, or public wire shapes.

Design contract. Core 00 through Core 04 govern current-profile implementation behavior. Core 05 governs claim-bearing timed or fixture-sensitive publication only. If this document and an owner section differ on product behavior, the owner section governs and this document MUST be repaired.

Design contract. This document is NLSpec-grade only inside its design-direction scope. It fully specifies the design behavior it owns, but it is not the Base Profile implementation-conformance corpus.

Design contract. `domain.md` governs repository vocabulary interpretation. This document uses domain terms for UI design only and MUST NOT redefine `party`, `artifact`, `view schema`, `saved view`, `system view`, `entity mention`, `object blob`, `workbook surface`, or any other domain concept.

External dependency. Core 00 §1.1 records adoption of the 0.6.0 workbench
revision. Version 0.7.0 adds §12.7A, adopted on 2026-12-02 with the inspector
connection amendments that the Core 00 adoption ledger records; it changes no
token, fixture, or machine projection. Version 0.7.1 adds the command and
commit naming contract to §12.7, adopted on 2026-12-03 under the same ledger.
Version 0.7.2 adds the Referenced by region, the merge candidate list, and the
evidence anchor to §12.7A, adopted on 2026-12-03 with closure Units D, E and F
under the same ledger; it changes no token, fixture, or machine projection.
Version 0.7.3 adds the Network Analysis entry to §12.7A, adopted on 2026-12-03
with closure Unit K under the same ledger; it changes no token, fixture, or
machine projection.
Version 0.7.4 adds the create related sub-group to §12.7A, adopted on
2026-12-03 under the same ledger; it changes no token, fixture, or machine
projection.
Version 0.7.5 adds the `incident_authorization_uncertain` family to §10.8
and two incident access rows to §14.2, adopted on 2026-12-07 under the same
ledger. It changes no token or fixture. The typed error-presentation projection,
`contracts/design/presentation.v2.json`, gains the family in downstream
implementation.
Version 0.7.6 adds the incident-access row first in the §10.1 secondary-message
table, renumbers the other rows and limits the authentication row to the
account-session pause, adopted on 2026-12-07 under the same ledger. It changes
no token or fixture. The typed projection's `status_secondary_priority` gains
`incident_authorization_uncertain` first in downstream implementation.
Version 0.8.0 adds the Report builder extension workspace direction as §13.2,
a presentation-builder paragraph to §4.1, report builder rows to §8.5 and
§14.2, and report builder rows to §16.2 and §16.3, adopted by the maintainer's
adoption of report builder unit SU-11, recorded in Appendix J. It changes no
token, fixture, or machine projection.
Version 0.8.1 rewords the §13.2 open-deck paragraph for a slide-centric
layout, with the ribbon row in the header band, a slide list of thumbnails and
a canvas that takes the remaining space, and lets menu controls carry the
keyboard path of §13.2's drag actions, adopted by the maintainer's adoption of
report builder unit SU-21, recorded in Appendix J. It changes no token,
fixture, or machine projection.
Version 0.9.0 adds drawing editing of flowcharts on the §13.2 canvas and the
Incident panel, whose Screenshots view is the screenshot picker, with their
keyboard paths, three §8.5 rows and three §14.2 rows, adopted by the
maintainer's adoption of report builder unit SU-12, recorded in Appendix J.
It changes no token, fixture, or machine projection.
Version 0.10.0 adds the Report builder's Phase 8 tools to §13.2: steps,
dimming, drafted maps from the Incident panel, changed-record markers with
`Update` and `Keep mine`, highlights, arrows, labels and covers drawn on
images, a withheld state for a replaced image file, and selection of
several boxes in drawing editing. It also adds a §8.5 row wording and three
§14.2 rows, adopted by the maintainer's adoption of report builder unit
SU-23, recorded in Appendix J. It changes no token, fixture, or machine
projection.
Version 0.10.1 shows the Report builder's change offers with `Update` only
where it changes a block, adopted by the maintainer's adoption of report
builder unit SU-24, recorded in Appendix J. It changes no token, fixture, or
machine projection.
Version 0.10.3 adopts the FU-3 layout failure message.
Version 0.10.2 carries Report builder wording from the Phase 9 review,
adopted by the maintainer's adoption of report builder unit SU-25, recorded
in Appendix J. It changes no token, fixture, or machine projection.
Typed design projections and rendered/behavioral/accessibility evidence
were pending downstream implementation at adoption; document adoption establishes
no pass. Subsequent engineering implementation and routed evidence are recorded in
`docs/handoffs/ui-ux/workbook-workbench-implementation.md`, without establishing
release qualification.
Token names retained for existing consumers do not authorize old geometry after
the complete revised implementation is activated.

Version 0.10.4 clarifies retired deck access in §13.2 under Appendix J FX-S2.
Version 0.10.5 states the inspector body's reading position in §12.7 and the
row the Inspect control opens in §8.3, under the Appendix J inspector reading
position record.
Version 0.10.6 extends the reading position in §12.7 to the focused control
and a reader's scroll, points to it from §8.3A, and states in §8.3A that a
scroll the client makes is not newer user intent, under the Appendix J
inspector reading position record.
Version 0.11.0 adopts workbook interaction feedback units IF-3 to IF-13 under
the Appendix J record of that name: hover and pressed states, a tab family and
their component tokens; cell state that follows the write; a color scheme per
theme; cell geometry, boundaries and patterns; the creation draft row; in-place
inspector editing; icon field actions; the View-bar order; Commands paging; a
wording rule; and the narrow dock width. It adds component tokens and one error
family and retires one literal. `contracts/design/tokens.v1.json` and
`contracts/design/presentation.v2.json` follow in downstream implementation.
Version 0.11.1 gives the View bar's surface/view group one size in every band
in §7.1 and replaces its three band tokens with
`layout.viewBarSavedViewInlineSize`, under the Appendix J view-bar group size
record.
Version 0.12.0 adopts other-surfaces units OS-2 to OS-5 and OS-7 under the
Appendix J record of that name: paging commands only when a result has another
page (§12.8); no interaction state on a grid that never edits (§12.8); the
least content of the Network Analysis rows view (§13.1); a `selected` button
variant, with toggle buttons kept out of the tab family (§12.1, §12.2); and the
block's stale marker (§8.2). It changes no token or fixture.
`contracts/design/presentation.v2.json` follows in downstream implementation.
Version 0.13.0 adopts the second drafts of other-surfaces units OS-1 and OS-6
under the Appendix J record of that name: the Report builder's header names the
deck in its save state (§13.2); an attached ordinary editor's own work has no
attention entry, and a notice at its field states only the outcome and its
commands (§12.7). It changes no token, fixture or member of
`contracts/design/presentation.v2.json`.
Version 0.14.0 adopts other-surfaces unit OS-9 under the Appendix J record
"Other surfaces OS-8 and OS-9": a form that sends a chosen file keeps its
command available while no file is chosen and answers an empty submission at
the chooser (§12.5). It changes no token, fixture or member of
`contracts/design/presentation.v2.json`.
Version 0.15.0 adopts eleven units of the other-surfaces second iteration
under the Appendix J record "Other surfaces iteration 2, twelve units": OS-11,
OS-13 to OS-17, OS-19, OS-21 and OS-25. Disabled text names the subtle ink
(§12.2). A focus return leaves the grid's scroll position, a focused cell stays
in view when the grid loses size (§8.4), and the disclosure region moves no
grid row (§9.4). An editor of exact-sequence text changes only the edited span
(§12.5). A pressed element in the inspector body keeps its place (§12.7). The
View bar's parts give way in a stated order when its content does not fit
(§7.1). A chosen control that is disabled keeps its cue, and a menu paints its
own surface (§12.2, §12.3); the `chip.conflict` row of OS-17 is not adopted. A
pending cell shows the submitted value where the client holds it (§8.2).
`Update` shows below the control with the unsaved change (§12.7). Fourteen
acceptance criteria are added (§18.3 to §18.5). It changes no token or fixture,
and no member of `contracts/design/presentation.v2.json` changes with it.
Version 0.16.0 adopts other-surfaces units OS-29 and OS-30 under the Appendix J
record "Other surfaces OS-29 and OS-30". The View bar's `Clear contents` is
unavailable while the grid declares `read_only`, and that state's owner label
is its reason (§8.4). A single-line text field, a multiline text field and a
native select that stand as controls of their own are instances of the Text
input/editor family; a grid-mode cell editor and an editor on the slide canvas
are not (§12.1). Two acceptance criteria are added (§18.4, §18.5). It changes
no token or fixture, and no member of `contracts/design/presentation.v2.json`
changes with it.
Version 0.17.0 adopts other-surfaces unit OS-31 under the Appendix J record
"Other surfaces OS-31". A control that enters `disabled` while it holds
keyboard focus stays focusable, shows the focus ring, exposes
`aria-disabled=true` and blocks activation until focus departs; the
`not_focusable` and `none` of its row hold from then (§12.2). One acceptance
criterion is added (§18.4). It changes no row of the component-state matrix,
no token and no fixture, and no member of
`contracts/design/presentation.v2.json` changes with it.
Version 0.18.0 adopts other-surfaces unit OS-32 under the Appendix J record
"Other surfaces OS-32". A list that appends keeps keyboard focus on the
command that reads its next page, through the read and after the last page
until focus departs, and rows that arrive never take focus (§12.8). One
acceptance criterion is added (§18.5). It changes no adopted sentence, no
token and no fixture, and no member of
`contracts/design/presentation.v2.json` changes with it.
Version 0.19.0 adopts report builder authoring units AL-3, AL-4 and AL-10 under
the Appendix J record "Report builder authoring libraries AL-2, AL-3, AL-4,
AL-8 and AL-10". In drawing editing the shape tool gives a box one icon of the
owner's deck icon list. The drawer's Mermaid text field shows line numbers,
marks a named line in place and offers optional suggestions that leave focus in
the text. The changed-record menu offers `Compare`, and a conflict lists what
differs between its two versions, both with marked words (§13.2). It adds no
acceptance criterion, token or fixture, and no member of
`contracts/design/presentation.v2.json` changes with it.
Version 0.19.1 adds the names of the owner's deck icon list to the suggestions
of the drawer's Mermaid text field (§13.2), under the Appendix J record "Report
builder authoring libraries AL-4a". It changes no other sentence, token or
fixture.
Version 0.20.0 adopts Network Flow graph drawing unit GD-2 under the Appendix J
record "Network Flow graph drawing GD-1 and GD-2". The Graph view of Network
Analysis shows an accepted result as a drawing or as its lists, chosen by two
tabs. Eleven paragraphs and one table give the drawing's marks, their sizes by
the number of lines, its labels, selection, faint lines, keys, motion, states
and colors (§13.1). Five contrast pairs are added (§14.3) and five acceptance
criteria (§18.3). It adds no token, component variant or fixture, and no member
of `contracts/design/presentation.v2.json` changes with it.
Version 0.21.0 adopts other-surfaces units OS-34 and OS-35 under the Appendix
J record "Other surfaces OS-34 and OS-35". An open menu stays inside the
window, and scrolls inside its surface when its items need more block size
than its room (§12.6). The command of a native disclosure is an instance of
the Button family, `quiet` or `secondary`, and the browser's disclosure marker
is its cue of open and closed (§12.1). Two acceptance criteria are added
(§18.5). It changes no adopted sentence, no token and no fixture, and no
member of `contracts/design/presentation.v2.json` changes with it.
Version 0.22.0 adopts form A of other-surfaces unit OS-33 under the Appendix J
record "Other surfaces OS-33". The label of a text field or a select and the
legend of a group of fields use the compact metadata role in the muted ink,
and a label that stands beside its control in a row of commands uses the
button role (§12.5). The required use of the compact metadata role names them
(§6.2). It adds no token, component variant, fixture or acceptance criterion,
and no member of `contracts/design/presentation.v2.json` changes with it.
Version 0.23.0 adopts Network Flow graph drawing unit GD-4 under the Appendix
J record "Network Flow graph drawing GD-4". In the drawing of the Graph view a
label offered in descending flow count is drawn only where it also covers no
part of a vertex whose flow count is at least its own vertex's (§13.1), and
`D-AC-113` names the rule (§18.3). It adds no token, component variant,
fixture or acceptance criterion, and no member of
`contracts/design/presentation.v2.json` changes with it.
Version 0.24.0 adopts other-surfaces unit OS-36, with form A of its part for
the Authentication pages, under the Appendix J record "Other surfaces OS-36". A
button that keeps the padding of a primary, secondary or danger button is at
least 32 pixels high (§12.4), and a single-line text field and a native select
that shows one value are 32 pixels high (§12.5). On the Authentication pages a
single-line text field and a primary or secondary button are 44 pixels high
(§4.5). The design literal registry names both sizes (§3.6), and one acceptance
criterion is added (§18.5). It adds no token, component variant or fixture, and
no member of `contracts/design/presentation.v2.json` changes with it.
Version 0.25.0 adopts Network Flow graph drawing unit GD-5 under the Appendix
J record "Network Flow graph drawing GD-5". In the Graph view of Network
Analysis the query controls are collapsed at every size to one row with their
command, the Graph view and the saved result viewer fill the work area without
scrolling it, and the viewer lays its list of saved graphs, its result and its
contributor drawer side by side (§13.1). One acceptance criterion is added
(§18.3). It adds no token, component variant or fixture, and no member of
`contracts/design/presentation.v2.json` changes with it.
Version 0.25.1 measures the contrast of a slide text color against the fill
the text is drawn on (§13.2), under the Appendix J record "Report builder
authoring libraries AL-6". It changes no other sentence, token or fixture.
Version 0.26.0 has slide text edited on the slide as it is drawn, with text
tools in the ribbon (§13.2), under the Appendix J record "Report builder
authoring libraries AL-7". It adds one contract paragraph and no token,
component variant, fixture or acceptance criterion.
Version 0.27.0 adopts other-surfaces units OS-17, its held row, OS-20, OS-22
and OS-24 under the Appendix J record "Other surfaces, six units". The chip
gains the variant `conflict` for the in-cell conflict mark (§12.1 and §12.2).
`Alt+Enter` inserts the line break of a multiline editor, and `Shift+Enter`
commits and moves up in a multiline grid editor (§8.6 and §12.5). The status
strip carries the command `Review recovery`, and no work-area notice repeats
its message (§5.3, §7.5, §10.1, §10.5 and §10.8). A submitted user shows the
name it was chosen by (§8.2). Three acceptance criteria are added (§18.4 and
§18.5). It adds no token and no fixture, and no member of
`contracts/design/presentation.v2.json` changes with it.
Version 0.28.0 adopts Network Flow graph drawing units GD-6, GD-7 and GD-8
under the Appendix J record "Network Flow graph drawing GD-6, GD-7 and
GD-8". Where the hit areas of a graph drawing's marks overlap, the vertex
whose circle holds the pointer answers a press. A label that the region's
edge would cut on the right lies to the left of its vertex where it fits
there. The saved result viewer holds a selection to the policies of unsaved
exploration (§13.1). Three acceptance criteria are added (§18.3). It adds
no token, component variant or fixture, and no member of
`contracts/design/presentation.v2.json` changes with it.
Version 0.29.0 adds the table to the text tools of slide text and states the
menu, the width field and the keys of a table (§13.2), under the Appendix J
record "Report builder authoring libraries AL-9". It adds two contract
paragraphs and no token, component variant, fixture or acceptance criterion.
Version 0.30.0 adopts Network Flow graph drawing units GD-10, GD-11 and
GD-12 under the Appendix J record "Network Flow graph drawing GD-9, GD-10,
GD-11 and GD-12". A request refused for a limit has an error family of its
own, which offers no retry (§10.8), and Network Analysis words a failure
from its typed code (§13.1). Four opened lists of Network Analysis are
popovers, and the active table's tab lies whole inside the strip of tables
(§13.1). Three acceptance criteria are added (§18.3). It adds no token,
component variant or fixture. `contracts/design/presentation.v2.json` gains
the new family with the build.
Version 0.31.0 adds the entry and the dialog for an outbound message to
§12.7A, under the Appendix J record "Outbound Messaging OM-1 and OM-3". It
adds one contract paragraph and no token, component variant, fixture or
acceptance criterion.
Version 0.32.0 adopts other-surfaces units OS-38, OS-39 and OS-40 under the
Appendix J record "Other surfaces OS-38, OS-39 and OS-40". A button or icon
button that waits for its own request is in `loading`, also while it exposes
`aria-disabled=true` (§12.2 and §12.3). The name of a group in a menu or in an
overlay of the view bar takes the compact metadata role and not the section
heading's (§6.2 and §12.6). The focus indicator of every control in a grid cell
lies inside the cell (§3.9). One contrast pair (§14.3) and three acceptance
criteria (§§18.4 and 18.5) are added. It adds no token, component variant or
fixture, and no member of `contracts/design/presentation.v2.json` changes with
it.

## 2. Normative language and statement classes

Design contract. The key words **MUST**, **MUST NOT**, and **MAY** are normative inside this design-direction contract. **MUST** and **MUST NOT** define design-direction requirements. **MAY** defines optional design behavior only when omission behavior is specified in the same paragraph, table row, or immediately following sentence. `default` defines the required behavior when no explicit caller, user, deployment, or owner-controlled override applies.

Design contract. This revision uses no advisory normative terms. A later revision is valid only if it defines the effect of any newly introduced advisory normative term in this section.

Design contract. Accepted normative sections MUST NOT contain unresolved placeholder text. Future work MUST be classified as a non-goal, future profile candidate, or external owner dependency with explicit omission behavior.

| Statement class | Meaning | Normative-language rule |
| --- | --- | --- |
| `Design contract.` | Binding design-direction requirement owned by this document. | Uses **MUST**, **MUST NOT**, **MAY**, and `default` only as defined in §2. |
| `Core restatement.` | Non-authoritative summary of Core-owned behavior. | MUST use the syntax `Owner: <artifact> §<section>[, <REQ-* where applicable>]` and MUST NOT issue independent design-owned product behavior. |
| `Rationale.` | Explanation only. | MUST NOT contain normative keywords. |
| `Non-goal.` | Explicit omission boundary. | MUST state observable omission behavior. |
| `External dependency.` | Decision owned outside this document. | MUST name the owner or mark the revision blocked. |

Design contract. A paragraph without one of the statement-class prefixes above is non-normative only when it appears in a heading, code fence, table caption, acceptance criterion, or source note. Normative prose in all other locations MUST use one statement-class prefix.

### 2.1 Normative wording lint

Design contract. Accepted normative prose MUST fail design-document validation when it contains any pattern in the table below outside `Rationale.`, `Non-goal.`, `External dependency.`, a quoted source excerpt, a non-normative example, a grammar definition, or an acceptance criterion.

| Invalid wording pattern in normative prose | Required repair |
| --- | --- |
| `can`, `could`, `should`, `as needed`, `as appropriate`, `when available`, `when space permits`, `equivalent`, `allowed` | Replace with **MUST**, **MUST NOT**, **MAY** plus omission behavior, a deterministic algorithm, or non-normative rationale. |
| Lowercase `may` used as permission | Replace with uppercase **MAY** plus omission behavior. |
| `when available` | Replace with the exact data-presence precondition. |
| `when space permits` | Replace with a deterministic capacity or overflow rule. |
| `equivalent` | Replace with a named equivalence table or remove. |

Design contract. A `Core restatement.` whose owner cannot be located MUST be reclassified as `Rationale.` or `External dependency.` with `owner_lookup_required`; it MUST NOT remain a `Core restatement.`.

## 3. Token registry, token resolution, and theme contract

### 3.1 Front matter partition

Design contract. The YAML front matter is a single serialized object with two validation regions: document metadata and token registry. The regions MUST be disjoint.

| Front-matter region | Keys in this revision | Unknown-key behavior | Validation role |
| --- | --- | --- | --- |
| Document metadata | `version`, `name`, `document_class`, `status`, `design_contract_schema_id`, `token_registry_schema_id`, `default_theme_id`, `description` | Unknown metadata keys are invalid unless a later `cartulary.design_direction.*` revision defines them. | Parsed before token validation; metadata keys are not token IDs. |
| Token registry | `colors`, `typography`, `spacing`, `density`, `rounded`, `border`, `elevation`, `motion`, `layout`, `components` | Unknown token namespaces are invalid. | The only source for token IDs and token references. |

Design contract. `description` MAY contain embedded token references. Omission behavior: if a later revision omits `description`, no description token-resolution check applies.

Design contract. Token references in document metadata MUST be resolved for validation only and MUST NOT create token IDs. Token references inside token values MUST be resolved as token values.

Design contract. Duplicate YAML keys at any object level are invalid before token-reference resolution. Key order is not semantically significant. Canonical validation output MUST sort registry paths lexically by namespace and then token path.

### 3.1.1 Executable token projection boundary

Design contract. The YAML token registry in this document is the human-owned
design authority. `contracts/design/tokens.v1.json` is its versioned,
documentation-free machine projection for executable consumers. The machine
projection MUST identify this document as its owner and MUST NOT supersede or
independently extend the token behavior defined here.

Design contract. The machine projection is an already-resolved CSS-variable
registry. Its keys MUST use the CSS variable interface in §3.7, and its values
MUST contain the final scalar text emitted for the declared default theme. It
MUST NOT contain unresolved design-token references or require an executable
consumer to parse YAML front matter, resolve documentation references, or infer
token behavior from prose.

Design contract. Generators, tests, conformance tooling, and release evidence
MUST consume `contracts/design/tokens.v1.json` and MUST NOT read, stat, hash, or
otherwise depend on this file or another path under `docs/`. Human review MUST
establish that the machine projection faithfully implements this design owner.

Design contract. `contracts/design/presentation.v2.json` is the corresponding documentation-free projection for the observable presentation values in §§7.3–7.4, 10.1, 10.6, 10.7, 10.8, 12.3–12.4, 12.7, and 12.8. Its schema ID is `cartulary.design_presentation.v2`. It MUST project the exact loading delay and sentence, transient-confirmation timing, status-secondary priority, closed error-family rows, closed grid data-state rows, interaction-mode rows, and their composition rule without adding a presentation family or alternate value. The inspector projection includes its state vocabulary, title/preview limits, reference geometry, field-action minimum, inner-width stacking threshold, exact schema/field layout overrides, and action/announcement presentation. Override references MUST be checked against authored view-schema inputs; duplicates and unknown layouts fail validation. Executable consumers MUST use the generated package facade and MUST NOT parse this document.

### 3.2 Token registry schema contract

Design contract. The token registry schema ID is `cartulary.design_tokens.v1`. A conforming token registry MUST satisfy every row in the table below.

| Schema concern | Required contract |
| --- | --- |
| Serialization | YAML front matter parsed as a UTF-8 mapping. Duplicate keys are invalid. |
| Scalar types | Validation distinguishes string, integer, number, and object values. Browser CSS parsing is not the schema validator. |
| Required namespaces | `colors`, `typography`, `spacing`, `density`, `rounded`, `border`, `elevation`, `motion`, `layout`, and `components`. |
| Optional namespaces | None in this revision. |
| Unknown top-level token namespace | Invalid. |
| Unknown nested key | Invalid unless the owning namespace defines an open extension point. This revision defines no open extension point. |
| Token path canonical form | `namespace.path.segment`, preserving exact case, hyphenation, and punctuation from the registry. |
| Token-reference validation order | Parse front matter, validate schema, validate token path uniqueness, resolve references, validate resolved scalar grammar, then validate body token usage. |
| Failure result | Design-document validation fails; rendered design-conformance evidence MUST NOT be accepted. |

Design contract. Validation failure classes are closed to the table below.

| Failure class | Trigger |
| --- | --- |
| `invalid_frontmatter_schema` | Front matter is not a UTF-8 mapping or required metadata is malformed. |
| `duplicate_frontmatter_key` | Any mapping level contains a duplicate key after exact key comparison. |
| `unknown_token_namespace` | A top-level token namespace is outside §3.1. |
| `unknown_token_key` | A token reference names a missing path. |
| `invalid_token_value` | A value fails its namespace or scalar grammar. |
| `token_reference_cycle` | Token resolution revisits the same token reference in one stack. |
| `invalid_body_token_usage` | Body text refers to a token-owned design value without token ID or design-literal registration. |

Design contract. A conforming token registry MUST contain only the top-level namespaces in the table below.

| Namespace | Required value shape | Notes |
| --- | --- | --- |
| `colors` | Hex color, `rgba()` string, or token reference resolving to a color. | Utility tokens such as `inverse-canvas` and `inverse-ink` are not alternate themes. |
| `typography` | Object with `fontFamily`, `fontSize`, `fontWeight`, `lineHeight`, and `letterSpacing`. | `lineHeight` MAY be unitless; omission behavior is invalid because every typography token MUST declare it. `letterSpacing` MAY be `0` or a CSS pixel length; omission behavior is invalid. |
| `spacing` | CSS pixel length. | Negative spacing is invalid. |
| `density` | Object with `rowHeight`, `cellPadding`, `fontSize`, and `lineHeight`, plus `default-mode`. | Valid modes are `compact`, `default`, and `comfortable`. `lineHeight` MAY be unitless; omission behavior is invalid because every density mode MUST declare it. |
| `rounded` | CSS pixel length. | Negative radius is invalid. `9999px` is an ordinary valid pixel length used for pill geometry. |
| `border` | Border shorthand with token references. | Border color MUST resolve to a `colors` token. |
| `elevation` | `none` or box-shadow string. | Elevation MUST NOT encode semantic state. |
| `motion` | Duration or cubic-bezier string. | Durations MUST be non-negative. |
| `layout` | Declared viewport descriptor, percent string, CSS pixel length, or closed CSS-expression subset. | Breakpoint values are design-owned presentation bounds. |
| `components` | Object composed from primitive tokens and declared component literal values. | Component tokens MUST NOT redefine primitive token semantics. |

### 3.3 Token scalar grammar

Design contract. Every CSS-like scalar token MUST validate under exactly one scalar grammar in the table below.

| `value_family_id` | Accepted lexical form | Numeric bounds | Whitespace | Quoting | Canonical serialization |
| --- | --- | --- | --- | --- | --- |
| `hex_color_v1` | `#` followed by exactly six uppercase hexadecimal digits. | Channels are `00` through `FF`. | No internal whitespace. | YAML string quoting optional. | Uppercase `#RRGGBB`. |
| `rgba_color_v1` | `rgba(<r>, <g>, <b>, <a>)`. | `r`, `g`, `b` integers `0..255`; `a` number `0..1` inclusive. | Exactly one space after each comma. | YAML string quoting required. | `rgba(r, g, b, a)` with no leading zero normalization except `0` and `1`. |
| `css_px_length_v1` | Non-negative integer or decimal followed by `px`. | `0..9999`; negative values invalid. | No whitespace between number and `px`. | YAML string quoting optional unless the YAML parser would change type. | Decimal form preserved except unnecessary trailing `.0` removed. |
| `css_padding_2d_v1` | Two `css_px_length_v1` values separated by one ASCII space. | Each side follows `css_px_length_v1`. | Exactly one separator space. | YAML string quoting required. | `<vertical> <horizontal>`. |
| `css_percent_v1` | Non-negative integer followed by `%`. | `0..100`. | No whitespace. | YAML string quoting required. | `<integer>%`. |
| `css_duration_ms_v1` | Non-negative integer followed by `ms`. | `0..60000`. | No whitespace. | YAML string quoting optional. | `<integer>ms`. |
| `cubic_bezier_v1` | `cubic-bezier(<x1>, <y1>, <x2>, <y2>)`. | `x1` and `x2` in `0..1`; `y1` and `y2` in `-2..2`. | Exactly one space after each comma. | YAML string quoting required. | Preserve decimal values without trailing zeros. |
| `border_shorthand_v1` | `<width> <style> <color-token-ref>`. | Width follows `css_px_length_v1`; style closed to `solid`, `dashed`, `dotted`. | Exactly one space between members. | YAML string quoting required. | `<width> <style> {colors.*}`. |
| `box_shadow_v1` | `none` or `<x> <y> <blur> rgba(...)`. | `x` and `y` allow `-9999px..9999px`; `blur` non-negative `0..9999px`. | Exactly one space between components. | YAML string quoting required for shadow strings. | `none` or exact normalized members. |
| `viewport_descriptor_v1` | `<width>x<height> CSS px`. | Width and height positive integers `1..99999`. | One ASCII space before `CSS` and before `px`. | YAML string quoting required. | `<width>x<height> CSS px`. |
| `css_min_px_vw_v1` | `min(<px-length>, <vw>)`. | `px` follows `css_px_length_v1`; `vw` integer `1..100`. | Exactly one space after comma. | YAML string quoting required. | `min(<px>, <vw>)`. |

Design contract. This revision accepts no `em`, `rem`, `vh`, `calc()`, named colors, lowercase hex, three-digit hex, four-digit hex, eight-digit hex, gradient, CSS variable, CSS identifier escape, or browser-specific CSS function in token values.

### 3.4 Token ID grammar

Design contract. Token references MUST use this grammar:

```text
token_ref = "{" namespace "." token_key "}"
namespace = one of the closed top-level token namespaces in §3.1
token_key = declared key path inside that namespace, preserving exact registry spelling and using "." between nested segments
```

Design contract. The canonical token reference for a top-level primitive token is `{namespace.token-key}`. The canonical token reference for a nested token is `{namespace.parent-key.child-key}`.

### 3.5 Token resolution algorithm

Design contract. Token resolution MUST be deterministic and MUST use this algorithm:

```pseudocode
resolve_token(value, stack):
  if value is an exact token_ref:
    target = lookup(value.namespace, value.token_key)
    if target does not exist: return unknown_token_key
    if value is already in stack: return token_reference_cycle
    return resolve_token(target, stack + value)

  if value is a string containing one or more embedded token_ref substrings:
    output = value
    for each token_ref in lexical order of appearance in value:
      replacement = resolve_token(token_ref, stack)
      if replacement is an error: return replacement
      output = output with that exact substring replaced by replacement
    return output

  return value
```

Design contract. Token validation MUST fail before design-conformance evidence is accepted when any invalid state in the table below occurs.

| Invalid state | Required result |
| --- | --- |
| Unknown top-level namespace | Token validation fails with `unknown_token_namespace`. |
| Unknown token key | Token validation fails with `unknown_token_key`. |
| Token-reference cycle | Token validation fails with `token_reference_cycle`. |
| Unsupported unit for namespace value shape | Token validation fails with `invalid_token_value`. |
| Duplicate token after exact registry-path normalization | Token validation fails with `duplicate_frontmatter_key`. |
| Component token references undeclared primitive token | Token validation fails with `unknown_token_key`. |
| `density.default-mode` does not equal one declared density mode | Token validation fails with `invalid_token_value`. |
| Body token-use rule violation | Design-document validation fails with `invalid_body_token_usage`. |

### 3.6 Body token-use and design literal registry

Design contract. Body text MUST reference token IDs when it refers to a token-owned design value.

Design contract. Body text MAY contain scalar literals when the literal defines a grammar, declares a non-token design constant, gives a non-normative example, or states a validation criterion. Omission behavior: no token reference is required for those exempt scalar uses.

Design contract. A scalar literal that controls design output and appears in normative prose or a normative table MUST either be a token reference or appear in the design literal registry below.

| Literal ID | Literal value | Owning section | Purpose | Tokenization decision |
| --- | --- | --- | --- | --- |
| `literal.integer.zero` | `0` | Multiple tables | Count, index, and ratio boundary. | Not a visual token. |
| `literal.integer.one` | `1` | Multiple algorithms | Priority, count, and deterministic step boundary. | Not a visual token. |
| `literal.viewport.base.visual-fixture` | `1280x720 CSS px` | §15 | Fixture baseline viewport. | Tokenized as `{layout.baseViewport}` for design use; literal remains valid in fixture rows for exact artifact identity. |
| `literal.icon.inline.size` | `16px` | §3.10 | Dense inline icon size. | Tokenized as `{components.icon-inline.size}`. |
| `literal.icon.toolbar.size` | `20px` | §3.10 | Toolbar icon size. | Tokenized as `{components.icon-toolbar.size}`. |
| `literal.workbench.grid.minimum` | `720px` | §7.3 | Minimum remaining grid width in adjacent mode. | Non-token geometry constraint, applied after inspector maximum. |
| `literal.workbench.safe.minimum` | `320px` | §7.4 | Degraded usable-dock lower boundary. | Non-token support boundary. |
| `literal.workbench.tooltip.delay` | `400ms` | §8.3A | Pointer tooltip dwell. | Non-token interaction delay. |
| `literal.workbench.dense.target` | `24px` | §8.3A | Ordinary dense control target floor. | Accessibility design constant. |
| `literal.workbench.dock.control` | `32px` | §§8.3A, 12.4, 12.5 | Default control height: a dock control, a padded button, and a single-line text field or select. | Product control rhythm independent of row density. |
| `literal.authentication.control` | `44px` | §4.5 | Control height of the Authentication pages. | Product choice for the pages that precede a session. |

### 3.7 CSS variable interface

Design contract. If an implementation exposes design tokens as CSS custom properties, it MUST use this mapping:

```text
--ct-<namespace>-<token-key>
```

Design contract. For nested component tokens, the CSS custom property mapping MUST be:

```text
--ct-component-<component-key>-<property-key>
```

Design contract. If an implementation does not expose public CSS variables, design conformance MUST be verified through rendered visual and accessibility fixture evidence rather than variable-name inspection.

### 3.8 Theme registry

Design contract. The current theme registry is closed to the rows in this table.

| Theme ID | Required | Exposure | Omission behavior |
| --- | ---: | --- | --- |
| `dark_graphite` | Yes | Default and only required theme. | Not applicable. |
| `light` | No | MUST NOT be exposed as a supported theme in this revision. | Omission is conformant. |
| `high_contrast` | No | MUST NOT be claimed as supported unless a later design revision defines complete tokens, contrast targets, and fixtures. | Omission is conformant, but `dark_graphite` still MUST satisfy §14 accessibility criteria. |

Design contract. Each theme declares one CSS color scheme, and the shell root
MUST set it so that native controls, scrollbars and form widgets render for
that theme. `dark_graphite` declares `dark`. Native checked, selected and
progress indicators take their accent from `{colors.accent}` under §6.1. A
subtree that presents foreign content with its own scheme, such as the evidence
preview frame, MAY declare that scheme. Omission behavior: a subtree that
declares none inherits the root's.

Design contract. A theme switcher MUST NOT be exposed unless every selectable theme has a complete token registry, accessibility matrix, and visual fixture coverage.

Design contract. Browser or operating-system forced-color modes MAY alter rendering outside this document's dedicated theme registry. Omission behavior: this revision does not claim a dedicated forced-color conformance profile; omission of a dedicated forced-color theme is conformant when required keyboard, non-color state, and contrast criteria remain satisfied for `dark_graphite`.

### 3.9 Density registry

Design contract. Density selection is closed to `compact`, `default`, and `comfortable`. The default density is `{density.default-mode}`.

Core restatement. Core 01 §3.3.2.3 owns the persisted account density preference. `density_mode` is nullable; `null` means no persisted override, with Timeline rendering as `compact` and every other workbook surface rendering as `default`. Non-null persisted values are exactly `compact`, `default`, and `comfortable`.

Design contract. Workbook surfaces MUST use density modes from the shared density registry. The default workbook density remains `{density.default-mode}`, except the default Timeline grid uses `compact` density from the same shared tokens to preserve first-viewport incident-response scanning. User-selected density is valid only when it maps to one of the declared shared density modes; surfaces MUST NOT invent private row-height, padding, or per-surface density persistence systems.

Design contract. Each density mode MUST define its row rhythm through `rowHeight`, `cellPadding`, `fontSize`, and `lineHeight`. `cellPadding` is the effective logical inset of rendered grid content. Adapter-private outer cells MAY reserve or receive structural padding for virtualization, row-span positioning, or vendor layout mechanics, but that structural padding MUST NOT consume, replace, or redefine the visible density inset. Workbook grid containers, owned cell-content wrappers, row-gutter content, read-only cell anchors, and grid-mode cell editors MUST inherit those density metrics from the active density mode. Density changes MUST scale text and controls together rather than only changing row height.

Design contract. Grid-mode cell editors MUST fill the whole grid cell. The grid cell owns the outer cell box and border; text input, textarea, select, collection input, and read-only focus-anchor controls inside the cell MUST use the active density metrics, fill the available inline and block size, and MUST NOT add fixed inner minimum heights or grid-mode padding that creates dead space between the control and the cell boundary. Inspector-mode editors and non-grid detail editors MAY keep form-style padding and multiline height independent from grid density.

Design contract. Single-line cell content MUST be centred on the block axis of
its row in every density mode: the space above the text's line box equals the
space below it within 1 CSS px. Data cells, row-gutter content, read-only
anchors and grid-mode editors share that position. Entering or leaving edit
mode MUST NOT move the cell's text: its first glyph keeps its inline and block
position within 0.5 CSS px. `cellPadding` gives the inline inset and the
minimum block inset. It MUST NOT be applied as a top offset that leaves the
text above centre.

Design contract. The active-cell and grid-editor focus indicators are drawn
inside the cell's border box and MUST NOT cover a neighbouring cell or row.
The focus indicator of every other control in a cell MUST lie whole inside the
cell's border box in each density mode. A chip and a button in a cell draw it
inside their own border box.
Single-line cell text that overflows its cell MUST end in an ellipsis on every
surface and cell kind. The complete value stays available through Inspect
value.

Design contract. A recordless insertion cell, including the Timeline cell
defined by Core 03 REQ-03-147, MUST show the shared focus ring whenever it or
its native editor holds focus. The Timeline cell also announces its table-paste
and Enter-to-edit actions. Its native editor keeps the same density
and geometry. The insertion cell does not add a sequential tab stop, a fake
record selection, or a separate row-height mode.

Design contract. Workbook grids use fixed-height rows and the same virtualized interaction posture at every result size. Variable-height rows are valid only in inspector sections, preview areas, or non-grid detail regions. Omission of variable-height grid rows is conformant.

### 3.10 Iconography profile

Design contract. A conforming implementation MUST use exactly one icon family in the workbook shell.

Design contract. This revision uses a bounded substitution profile instead of naming a package. The selected family MUST satisfy every constraint below.

| Constraint | Requirement |
| --- | --- |
| Style | Outline-only, single-stroke icon family. |
| Stroke weight | One default stroke weight across the shell, except optical corrections inside the selected family. |
| Size grid | `{components.icon-inline.size}` for dense inline affordances and `{components.icon-toolbar.size}` for toolbar controls; no other shell icon size unless a component table declares it. |
| Filled icons | Forbidden unless a later revision enumerates a specific semantic exception. |
| Family mixing | Forbidden inside one rendered shell. |
| Semantic IDs | Icons MUST be addressed by stable semantic icon IDs in application code or design fixtures, not by visible labels. |
| Missing icon | Render the text label or a fallback glyph with the same accessible name. Silent omission is invalid. |
| Icon-only control | MUST have an accessible name and visible focus indicator. |

Design contract. Icons MAY support labels. Omission behavior: when a semantic registry row declares `label_required`, the label MUST render; when a row declares `label_optional`, omission of the label is conformant only if the icon has the declared accessible name; when a row declares `icon_only_allowed`, omission of visible label is conformant only with visible focus and accessible name.

Design contract. Icons MUST NOT replace labels for destructive actions, conflict resolution, evidence preview, evidence download, rollback, merge initiation, party link/unlink, inspector close, or system-view switching.

### 3.11 Semantic icon registry

Design contract. Every icon rendered for a registered meaning MUST use one semantic icon ID from this registry. Package-specific icon names MUST NOT appear in design fixtures or application-level assertions.

| `semantic_icon_id` | Required contexts | Required pairing | Accessible name | Fallback | Omission behavior | Fixture coverage |
| --- | --- | --- | --- | --- | --- | --- |
| `surface_switcher` | Top bar | `label_required` | `Surfaces` | Text `Surfaces` | Icon omission conformant when label remains. | `D-VFIX-001`, `D-VFIX-010` |
| `system_views` | Top bar | `label_required` | `More views` | Text `More views` | Icon omission conformant when label remains. | `D-VFIX-001`, `D-VFIX-010` |
| `saved_view` | View bar | `label_optional` | `Saved view` | Text `View` | Icon omission conformant. | `D-VFIX-001` |
| `sort` | View bar | `label_optional` | `Sort` | Text `Sort` | Icon omission conformant. | `D-VFIX-001` |
| `group` | View bar | `label_optional` | `Group` | Text `Group` | Icon omission conformant. | `D-VFIX-001` |
| `filter` | View bar | `label_optional` | `Filter` | Text `Filter` | Icon omission conformant. | `D-VFIX-001` |
| `filter_overflow` | View bar | `label_required` | `Filters, <N> hidden` | Text `Filters` | Icon omission conformant when label and hidden count remain. | `D-VFIX-010`, `D-VFIX-011` |
| `inspector_open` | View bar or row action | `label_optional` | `Open inspector` | Text `Inspect` | Icon omission conformant. | `D-VFIX-001` |
| `inspector_close` | Inspector | `label_required` | `Close inspector` | Text `Close inspector` | Icon omission conformant when label remains. | `D-VFIX-002` |
| `evidence_preview` | Evidence row, inspector | `label_required` | `Preview evidence` | Text `Preview evidence` | Icon omission conformant when label remains. | `D-VFIX-006` |
| `evidence_download` | Evidence row, inspector | `label_required` | `Download evidence` | Text `Download evidence` | Icon omission conformant when label remains. | `D-VFIX-006` |
| `evidence_attach` | Row or inspector | `label_required` | `Attach evidence` | Text `Attach evidence` | Icon omission conformant when label remains. | `D-VFIX-006` |
| `evidence_blocked` | Evidence row, inspector | `label_optional` | `Evidence access blocked` | Text `Blocked` | Icon omission conformant when text remains. | `D-VFIX-006` |
| `conflict` | Cell, status strip | `label_optional` | `Conflict` | Text `Conflict` | Icon omission conformant when conflict marker remains. | `D-VFIX-003`, `D-VFIX-007` |
| `resolve_conflict` | Conflict resolver | `label_required` | `Resolve conflict` | Text `Resolve conflict` | Icon omission conformant when label remains. | `D-VFIX-003` |
| `rollback` | Inspector History | `label_required` | `Rollback` | Text `Rollback` | Icon omission conformant when label remains. | `D-VFIX-008` |
| `merge` | Inspector Relationships | `label_required` | `Merge` | Text `Merge` | Icon omission conformant when label remains. | `D-VFIX-008` |
| `delete` | Row action, inspector | `label_required` | `Delete` | Text `Delete` | Icon omission conformant when label remains. | `D-VFIX-008` |
| `party_link` | Party relationship control | `label_required` | `Link party` | Text `Link party` | Icon omission conformant when label remains. | `D-VFIX-004` |
| `party_unlink` | Party relationship control | `label_required` | `Unlink party` | Text `Unlink party` | Icon omission conformant when label remains. | `D-VFIX-004` |
| `history` | Inspector History | `label_optional` | `History` | Text `History` | Icon omission conformant. | `D-VFIX-008` |
| `presence_editing` | Presence | `label_optional` | `<display name> editing` | Text `editing` | Icon omission conformant when presence label remains. | `D-VFIX-005` |
| `presence_focused` | Presence | `label_optional` | `<display name> focused` | Text `focused` | Icon omission conformant when presence label remains. | `D-VFIX-005` |
| `presence_viewing` | Presence | `label_optional` | `<display name> viewing` | Text `viewing` | Icon omission conformant when presence label remains. | `D-VFIX-005` |
| `presence_idle` | Presence | `label_optional` | `<display name> idle` | Text `idle` | Icon omission conformant when presence label remains. | `D-VFIX-005` |
| `unresolved` | Chip | `label_optional` | `Unresolved mention` | Text `?` | Icon omission conformant when unresolved marker remains. | `D-VFIX-004` |
| `auto_resolved` | Chip | `label_optional` | `Auto-resolved mention` | Text `auto` | Icon omission conformant when auto marker remains. | `D-VFIX-004` |
| `dismissed` | Chip | `label_optional` | `Dismissed mention` | Text `dismissed` | Icon omission conformant when dismissed marker remains. | `D-VFIX-004` |
| `pending` | Status or cell | `label_optional` | `Pending` | Text `Pending` | Icon omission conformant when pending label remains. | `D-VFIX-007` |
| `success` | Status or toast | `label_optional` | `Success` | Text `Success` | Icon omission conformant when success text remains. | `D-VFIX-007` |
| `warning` | Status or inline message | `label_optional` | `Warning` | Text `Warning` | Icon omission conformant when warning text remains. | `D-VFIX-007` |
| `error` | Status or inline message | `label_optional` | `Error` | Text `Error` | Icon omission conformant when error text remains. | `D-VFIX-007` |
| `copy_value` | Inspector field, value reader | `icon_only_allowed` | `Copy <field label>` | Text `Copy` | Label omission conformant with accessible name and tooltip. | `D-VFIX-002` |
| `edit_field` | Inspector field | `icon_only_allowed` | `Edit <field label>` | Text `Edit` | Label omission conformant with accessible name and tooltip. | `D-VFIX-002` |
| `close_editor` | Inspector field editor | `label_optional` | `Close editor for <field label>` | Text `Close editor` | Icon omission conformant. | `D-VFIX-002` |
| `return` | View bar | `label_optional` | `Return` | Text `Return` | Icon omission conformant. | `D-VFIX-001` |
| `columns` | View bar | `label_optional` | `Columns` | Text `Columns` | Icon omission conformant. | `D-VFIX-001` |
| `find` | View bar | `label_optional` | `Find in loaded rows` | Text `Find` | Icon omission conformant. | `D-VFIX-001` |
| `clear_contents` | View bar | `label_optional` | `Clear contents` | Text `Clear` | Icon omission conformant. | `D-VFIX-001` |
| `inspect_value` | View bar | `label_optional` | `Inspect value` | Text `Inspect value` | Icon omission conformant. | `D-VFIX-001` |
| `add_row` | View bar, draft-row gutter | `label_optional` | The surface's create label in the View bar; `New row` in the gutter | Text of the create label | Icon omission conformant. | `D-VFIX-001` |

Design contract. Two registry rows rendered in one region MUST NOT resolve to
the same glyph.

## 4. Product and interaction contract

### 4.1 Product thesis

Design contract. Cartulary is a workbook-native incident workspace. The design MUST feel like a serious low-friction workbook on the hot path while behaving like a disciplined case system underneath.

Design contract. The primary interaction object is the visible workbook row, cell, chip, count, preview affordance, filter state, grouping state, and status state. The storage model, route handlers, projection tables, and grid vendor coordinates MUST NOT be exposed as user-facing design concepts.

Core restatement. Cartulary preserves the spreadsheet mental model at the view layer while keeping source data relational and auditable underneath. Owner: `03_workbook_interaction_collaboration_and_workflows.md` REQ-03-002, REQ-03-263 and REQ-03-264; `02_domain_model_schema_and_history.md` REQ-02-001; `domain.md` §3.

Design contract. The UI MUST preserve spreadsheet speed where it matters: direct typing, paste, compact scanning, keyboard navigation, visible rows, flexible filtering, and fast reshaping of the current working set.

Design contract. The UI MUST reject spreadsheet failure modes that damage incident work: row-position identity, silent overwrites, hidden relationship semantics, evidence paths as authority, unmanaged binary storage, and unversioned history.

Non-goal. Cartulary is not a dashboard, ticket queue, CRM, SIEM, EDR, evidence vault, long-form report editor, or command-center visualization. Omission behavior: the shell MUST NOT adopt those products' information architecture as the default workbook model.

Design contract. Cartulary has one presentation builder, the Report builder extension workspace of §13.2, where analysts build slide decks from incident material. It MUST NOT become the default workbook model or a long-form report editor.

### 4.2 Product goals and design consequences

Design contract. All rows in the table below are binding design consequences.

| Goal | Design consequence |
| --- | --- |
| Preserve low-friction capture | Default creation and correction happen in the grid or directly adjacent inspector, not in detached forms. |
| Support progressive structure | Rough text, unresolved mentions, canonical chips, auto-resolved chips, and dismissed mentions have distinct visual states. |
| Keep context during live work | Evidence preview, conflict resolution, history, and relationship actions keep the grid visible in the base viewport. |
| Make collaboration legible | Save state, presence, pending work, and same-field conflicts appear as local semantic states. |
| Keep coordination workbook-native | Task Requests, Decisions, Communications Log, Handoff, Status Review, and Lesson surfaces use workbook grammar rather than separate modules. |
| Protect authority boundaries | UI labels, component names, SQL names, route helper names, and vendor grid coordinates never become behavior authorities. |

### 4.3 Target users and workflows

Design contract. Cartulary MUST serve front-line analysts, incident leads, reviewers, report writers, threat hunters, detection engineers, stakeholder coordinators, and deployment administrators without turning ordinary capture into ceremony.

| User | Primary needs | Design posture |
| --- | --- | --- |
| Front-line analyst | Capture observations quickly, paste data, attach screenshots/files, keep working with incomplete facts. | Grid-first, compact, same-surface feedback, minimal modal interruption. |
| Incident lead or commander | See scope, queues, blockers, ownership, unresolved items, and status-review material. | Persistent shell context, system-view switcher, saved views, readable counts, compact status. |
| Reviewer or report writer | Inspect lineage, attribution, evidence, history, rollback eligibility, and stable references. | Inspector-first review surfaces, row-local history, clear destructive-action boundaries. |
| Threat hunter or detection engineer | Pivot through indicators, queries, scoped hosts, identities, and linked evidence. | Linkable chips, preserved raw values, same-shell pivots, dense sortable and filterable views. |
| Stakeholder coordinator | Track communications, decisions, handoffs, report timing, and follow-up. | Workbook-native coordination surfaces with owner, state, and linkage clarity. |
| Deployment administrator | Manage deployment-local users and recovery concerns outside incident data. | Not a design center for the workbook shell; deployment administration MUST NOT blur into incident surfaces. |

Design contract. Primary workflows MUST use the design treatments in the table below.

| Workflow | Required design treatment |
| --- | --- |
| Open incident and orient | Show incident identity, active surface, built-in tabs, `More views`, saved-view selector, presence, grid, inspector affordance, and save state in one shell. |
| Create rough Timeline row | Permit entry with incomplete time, uncertain prose, unresolved host or account strings, or an attachment-only signal. Do not require canonical selection before capture. |
| Paste or bulk-enter rows | Preserve the user's place, show interpretation and validation locally, and use staged feedback while slower work continues. |
| Resolve host, identity, or indicator references | Use inspector or same-surface enrichment; distinguish unresolved text, resolved chip, auto-resolved chip, and dismissed mention. |
| Attach or request evidence | Show requested, pending receipt, received, pending upload slot, available, failed upload, quarantined, blocked preview, and inconsistent states without implying fake attachment. |
| Preview or download evidence | Keep the workbook shell present; blocked preview remains inline and does not silently fall back to download. |
| Filter, sort, group, and save views | Treat the current view as a workbook working set; saved views remain configurations over one `view_schema_id`. |
| Resolve same-field conflict | Mark only the affected cell, keep the saved value visible, retain the local draft separately, and open a resolver from that cell. |
| Review history or rollback | Use row-local history and scoped destructive-action presentation in the inspector; when history is already open, it follows the active saved row and shows in-drawer loading or error state for that row. Routine editing MUST NOT feel like approval workflow. |
| Coordinate tasks, decisions, handoffs, status reviews, and lessons | Keep these as workbook-native surfaces, not separate task-management or workflow modules. |

### 4.4 Account settings composition

Core restatement. Core 01 §3.3.2.3 and Core 04 §2 own the current-account profile/preference route contract and authorization boundary. This design section supplies only UI composition guidance and does not create Base Profile or extension-profile conformance evidence by itself.

Design contract. The Account settings surface MUST be organized into exactly these first-level areas for the current profile:

| Area | Required content | Forbidden content |
| --- | --- | --- |
| Profile | Read-only email display and display-name editing. | Self-service email or login-identifier change, locale, time zone, notification settings, theme selection, global default incident, or global `home_sheet_ref`. |
| Appearance | One density control with `Use surface default`, `Compact`, `Default`, and `Comfortable` choices. `Use surface default` maps to the Core-owned `density_mode=null` state. | Custom density values, custom row heights, per-surface density persistence, or theme switching. |
| Security | Links or affordances that enter the existing password-change and TOTP setup or replacement flows. | New security routes, email recovery, SMS recovery, backup codes, self-service factor disablement, or provider-mediated recovery. |

Design contract. The Profile area MUST present email as inspection-only deployment-managed login identity. It MUST NOT style email as an editable form field, suggest that ordinary users can change it from this surface, or hide the fact that display name is the only self-service profile field.

Design contract. The Appearance area MUST expose density as one segmented radiogroup containing the four UI choices in the table above in table order. It MUST NOT present a theme selector in the current profile. The only supported theme remains `dark_graphite`.

### 4.5 Deployment administration composition

Core restatement. Core 01 §3.3.2.1B owns the Deployment administration browser context, canonical path, panel availability, and prohibited aggregate-administration concepts. Core 01 §12.3.6 and §17.5 own imported-incident initial access. Core 01 §17.4 owns Reference Pack list-query search and filters. Core 03 §2.4 owns the imported-incident launch boundary. Core 04 §2 owns deployment-administrator authorization and capability-loss behavior. This section supplies UI composition guidance only and does not create Base Profile or extension-profile conformance evidence by itself.

Design contract. The Deployment administration entry MUST be a menu item labeled `Deployment administration` inside the upper-right account/application menu at every supported viewport band. The menu item MUST NOT appear in built-in workbook tabs, `More views`, saved-view selectors, workbook sheet navigation, incident metadata panels, or incident membership surfaces. When `/deployment-administration` is active, the entry MUST carry the selected-navigation state and an accessible current-state cue.

Design contract. The upper-right account/application menu MUST remain reachable from the incident directory and workbook shell. Its trigger MUST have a visible focus indicator, an accessible name that identifies account and application navigation, and keyboard operation for open, close, item movement, and item activation. When viewport pressure requires overflow, workbook query controls, chips, and optional navigation groups collapse before this menu; safe account/application navigation remains available even below the supported minimum viewport.

Design contract. The Deployment administration page MUST use a deployment-local administration layout, not the workbook grid shell. The default selected panel MUST be `Users`. A tablist MUST expose the panels in the table order below with visible focus state, active selected state, and accessible labels matching the panel names.

| Panel | Availability | Required UI content | Required states and boundaries |
| --- | --- | --- | --- |
| Users | Base. | User list, create/update affordances, password reset, TOTP reset, session revocation, and safe user details. | Loading state preserves shell navigation; error state exposes retry without leaking incident data; incident membership controls are absent. |
| Administrative audit | Base. | Deployment-scoped administrative audit events with Core-owned filters. | Empty and error states distinguish no matching events from unavailable audit data; no incident membership-audit shortcut is implied by `deployment_admin`. |
| Reference packs | `reference_pack` claimed. | Pack lifecycle controls for import, activate, disable, reverify, refresh, and a search input labeled `Search reference packs`. | Search uses server-authoritative results; stale responses are discarded; unclaimed profile hides the panel. |
| Incident import | `incident_portability` claimed. | Whole-incident bundle import job list, upload/progress affordances, terminal result state, and a successful-result action labeled `Open imported incident`. | The action opens the imported incident without an explicit `sheet_ref`; no initial-admin selector, adoption route, or portable-membership editor appears. |
| Enterprise authentication bindings | `enterprise_authentication` claimed. | Selected-user binding operations only. | No provider-definition editor, provider-wide mutation form, recovery console, or incident access editor appears. |

Design contract. Reference Pack search controls inside Deployment administration MUST present server search as exhaustive over the authorized collection. While a newer search or filter request is pending, the panel MUST keep prior visible results, show `Searching`, bind pagination controls to the pending query only after the response is accepted, and discard stale responses by a monotonically increasing client request sequence. Error presentation MUST distinguish invalid query shape from ordinary load failure without revealing unauthorized pack metadata.

Design contract. A successful incident-import terminal state MUST offer exactly one primary incident-entry action labeled `Open imported incident` for the imported incident. The action MUST leave Deployment administration and launch the incident through the ordinary workbook startup chain with no explicit `sheet_ref`. It MUST NOT write or expose `home_sheet_ref`, `default_sheet_ref`, saved-view ownership, source-role mapping, or historical-actor membership decisions.

Design contract. Incident-import refresh MUST retain the last validated status
and mounted action controls. Cancel and Open expose their checking/busy state and
preserve keyboard focus while Core 03 REQ-03-290 revalidates the action. Failed
access confirmation exposes `Retry access`; failed preflight and handoff have
distinct local feedback. Repeated recovery remains keyboard reachable. A control
that disappears after a meaningful transition transfers focus to the corresponding
recovery control or job details only when its originating focus would otherwise be
lost; background reads and hidden panels MUST NOT move focus. Live announcements
report meaningful transitions and repeated explicit failures, not every poll.

Non-goal. Deployment administration is not a general deployment console. It MUST NOT contain `General settings`, all-incident catalog/search/count/metadata controls, generic cross-incident policy-default editors, provider-definition editors, provider-wide recovery controls, or incident membership controls whose only authorization basis is `deployment_admin`.

Design contract. Account and Users recovery MUST use native forms, field-associated
errors and explicit operation status. Confirmed mutation feedback MUST remain
separate from failed refresh feedback. Dirty Users departure offers Stay, Discard
and leave, and Save and leave, with focus restored on cancellation. Credential
dialog dismissal clears its inputs. Modal dialogs MUST contain keyboard focus,
support Escape, restore focus to their trigger and keep recovery controls reachable
at narrow/short viewports, zoom and text spacing. Provider discovery failure exposes
local retry without blocking local sign-in.

Design contract. Authentication, Account security and Users MUST provide one live
announcement source for each operation or validation event. Field errors remain
associated with their inputs; diagnostic metadata and background copies MUST NOT
announce the same event again. Modal operation feedback belongs to the active
dialog while it is open.

Design contract. On the Authentication pages a single-line text field and a
primary or secondary button are 44 pixels high, and §12.5's 32 pixels does not
apply to them.

Design contract. Authenticator enrollment MUST show the usable setup key with
manual-entry instructions, code entry and completion feedback. Bootstrap-token
bookkeeping and enrollment identifiers MUST NOT be rendered as user instructions.
This presentation rule does not change the Core-owned enrollment protocol.

Design contract. Account settings, Users action dialogs and the unsaved-user
departure prompt MUST use native modal containment with one backdrop and one
dismissal path. Close and Escape dismiss ordinary account dialogs; Escape means
Stay in the departure prompt. Backdrop clicks MUST NOT dismiss. Focus returns to
the connected trigger or an appropriate available application control. Dismissal
does not imply server cancellation or erase retained non-secret editing work.

### 4.6 Authenticated-root composition

Core restatement. Core 01 §3.3.2.1A owns authenticated-root selection and incident visibility. This subsection owns only presentation of the owner result.

Design contract. Authenticated-root presentation MUST use the exhaustive table below. All rows and counts derive from authorized list responses. Root entry MUST NOT require separate count discovery. Loading and failed discovery are not count cases and MUST use their typed loading or error presentation.

| Visible incident count | Required presentation | Active destination | Omission behavior |
| ---: | --- | --- | --- |
| `0` | Successful incident directory with heading `Incidents`, an explicit empty-state message, and the owner-authorized create action when creation is allowed. | `/` | No error, missing-incident placeholder, or empty workbook is rendered. |
| `1` | Incident directory with one stable-identity entry and an explicit Open action. | `/` until explicit selection. | No incident is auto-selected. |
| `2` or more | Incident directory with one stable-identity entry per visible incident. | `/` until explicit selection. | No incident is auto-selected. |

Design contract. Search controls MUST remain editable while a directory request is pending. Previous accepted rows retained during refresh, replacement, or ordinary failure MUST be identified as previous results. Load more MUST be unavailable while a replacement query is pending. Initial, replacement, and pagination failures MUST offer local recovery without presenting a successful empty result. Directory activity MUST NOT replace a creation draft or move focus away from its current control. Returning to the directory restores the current session's query and loads a fresh first page; no query or creation recovery is promised across reload or session replacement.

Design contract. Transition from permission or incident-access loss to `/` MUST clear protected incident materialization before the root presentation is rendered. Focus MUST move to the authenticated-root `Incidents` heading after navigation completes.

## 5. Visual design principles

### 5.1 Dense graphite forensic workspace

Design contract. The default visual direction is a dark, dense, graphite workspace with warm operational emphasis. It MUST feel calm, precise, inspectable, and durable. It MUST NOT feel cyberpunk, theatrical, militarized, playful SaaS, or generic enterprise gray.

Design contract. The UI MUST use subtle surface elevation, crisp hairlines, stable row rhythm, and restrained contrast. Evidence, history, and collaboration state MUST remain inspectable without turning the workspace into a wall of alerts.

### 5.2 Accent scarcity

Design contract. `{colors.accent}` is the Cartulary accent. It MUST be used sparingly for focus rings, selected shell controls, primary affirmative action, active grid handles, and brand emphasis.

Design contract. `{colors.accent}` MUST NOT be used as the default warning color, row background, large panel fill, heatmap color, decorative gradient, or arbitrary chart color.

Design contract. Caution and warning semantics MUST use `{colors.semantic-caution}` or a semantic state token listed in §14.3 and MUST include text, shape, marker, or accessible name. Primary accent-filled buttons MUST use `{colors.on-accent}` for text or icons.

### 5.3 Local semantic feedback

Design contract. State MUST appear at the locus where it changes user action.

| State family | Required primary locus |
| --- | --- |
| Same-field conflict | Affected cell. |
| Evidence state | Row, evidence chip, Evidence surface, or inspector Evidence section. |
| Presence | Header, row gutter, or cell according to §10.2. |
| Save state | Status strip. |
| Auto-resolution disclosure | Affected chip, batch result, or inspector relationship section. |
| Queue overflow | Status strip, whose message and `Review recovery` are the same-surface non-modal message. |

### 5.4 Structure without ceremony

Design contract. The UI MUST make structure visible without demanding structure before capture. Users enter rough values first. Later normalization, resolution, review, and rollback become available through adjacent controls and stateful chips.

### 5.5 Accessibility as visual language

Design contract. Color MUST NOT be the only carrier of state. Every state-bearing color MUST be paired with at least one non-color cue: shape, marker text, accessible name, icon with accessible name, tooltip, live-region announcement, or a cue declared in §14.

Design contract. Focus MUST be visible in dense layouts and MUST NOT be represented only by color shift.

## 6. Color, typography, motion, and base component values

### 6.1 Color usage

Design contract. The token registry defines the color values. The body of this document governs usage only.

| Token role | Required use | Forbidden use |
| --- | --- | --- |
| `{colors.accent}` | Focus, selected shell control, primary affirmative action, active grid affordance, brand emphasis. | Warning palette, row heatmap, decorative fill, alert background. |
| `{colors.canvas}` | Application background and deepest grid surround. | State marker by itself. |
| `{colors.surface-1}` through `{colors.surface-4}` | Shell chrome, view bar, cells, menus, raised panels, selected neutral surfaces. | Semantic success, warning, conflict, or destructive state without an additional semantic marker. |
| `{colors.hairline}` and `{colors.hairline-strong}` | Grid lines, panel separators, control borders, pinned boundaries, inspector edge. | Replacement for visible focus. |
| `{colors.semantic-info}` | Informational state, source metadata, neutral system messages. | Relationship identity by itself. |
| `{colors.semantic-success}` | Completed state, successful attach, completed task, saved confirmation when a success marker is needed. | Persistent celebratory decoration. |
| `{colors.semantic-caution}` | Warning, stale, pending verification, unsupported preview. | Accent or brand emphasis. |
| `{colors.semantic-conflict}` | Same-field conflict, unresolved conflict count, conflict resolver entry point. | Generic warning or destructive state. |
| `{colors.semantic-destructive}` | Delete, rollback, destructive confirmation, dangerous irreversible action. | Primary affirmative action. |
| `{colors.semantic-presence-self}` | Current user's presence marker. | Other users or semantic status. |
| `{colors.semantic-presence-other}` | Other users' presence marker. | Current user or semantic status. |

Design contract. A color from a third-party component's default theme MUST NOT
reach a rendered surface. Grid body cells paint
`{components.grid-cell.backgroundColor}` over `{colors.surface-1}`. Row hover
uses `{colors.surface-2}`. A selected row uses `{colors.surface-3}` with the
§8.2 selection marker. Column boundaries and the header's lower boundary use
`{border.strong}`; row boundaries use `{border.hairline}`. The frozen-column
boundary of §8.3 stays distinguishable from an ordinary column boundary by
width.

### 6.2 Typography

Design contract. Typography MUST use the registry roles below.

| Text role | Required token | Required use |
| --- | --- | --- |
| Shell and body UI | `{typography.ui}` | Default interface text. |
| Workbook grid | `{typography.grid}` | Workbook grid container text unless a specialized role applies. |
| Active surface title | `{typography.surface-title}` | Current surface and selected saved-view label. |
| Inspector section heading | `{typography.section-heading}` | Inspector sections, dialog headings. |
| Grid cells | `{typography.grid-cell}` | Workbook cell content and row-readable values. |
| Metadata and counters | `{typography.metadata}` | Badges, timestamps, row versions, counts, compact source labels. |
| Buttons and chips | `{typography.button}` | Button labels, chip labels, compact interactive controls. |
| Technical identifiers | `{typography.mono}` | Stable IDs, hashes, field keys, route-like diagnostic text when shown. |
| Alternate UI profile | `{typography.alternate-ui}` | Future optional alternate UI profile only; no runtime selector is exposed in this revision. |
| Alternate mono profile | `{typography.alternate-mono}` | Future optional alternate mono profile only; no runtime selector is exposed in this revision. |
| Narrative report prose | `{typography.report-narrative}` | Future report preview or export prose, not workbook hot-path text. |
| Accessibility reading profile | `{typography.accessible-reading}` | Explicit readable-content profile activated only by a reading-profile selector. |
| Compact metadata | `{typography.compact-metadata}` | Constrained metadata labels, dense status summaries, the label of a field, the legend of a group of fields and the name of a group in a menu. |

Design contract. `record_id`, `field_key`, route names, storage names, and hash text MUST NOT be the primary label for ordinary users. If shown, they MUST use `{typography.mono}` and appear as secondary technical metadata.

### 6.3 Motion

Design contract. Motion MUST use `{motion.duration-fast}` or `{motion.duration-normal}` for ordinary UI transitions. State feedback MUST remain legible when motion is disabled.

Design contract. Reduced-motion mode MUST cap non-essential animation at `{motion.duration-reduced-max}` and MUST remove looping spinners in favor of static pending markers plus text.

Design contract. Motion MUST NOT be required to perceive conflict, pending, saved, error, or evidence state.

## 7. Shell, surface composition, and responsive behavior

### 7.1 Shell regions

Design contract. The workbook MUST use the following persistent bands. Dimensions
are CSS-pixel design tokens, not performance claims.

| Region | Height | Required contents |
| --- | --- | --- |
| Incident bar (top bar) | `{layout.topBarHeight}` | Incident identity and lifecycle/access state; Work, Recovery, Commands; presence/account. |
| View bar | `{layout.viewBarHeight}` | Current surface/view and §8.3 commands. |
| Workbook footer | `{layout.statusStripHeight}` | Surface navigation on the left; separately labeled save/status landmark on the right. |
| Conditional query context | `{layout.querySummaryHeight}` | Accepted non-default query and/or explicitly Not applied replacement, below the View bar. |

Design contract. Screen-space priority MUST be source/grid and current edit;
save/access/conflict state; active query/surface; deliberate record detail;
chosen working list; optional explanation, in that order. Lower-priority content
collapses to its labeled path before higher-priority content clips.

Design contract. Navigation progress and recovery MUST use a dedicated control in
existing footer chrome, separate from save status. Its footprint MUST remain
stable across idle, pending and terminal outcomes within each width band. Full
feedback and Cancel, Retry and Open base actions MUST remain available through
an explicitly opened, bounded, keyboard-accessible details surface; meaningful
state changes MUST receive polite announcements. Passive navigation feedback MUST NOT
be inserted as an additional active-surface grid child, displace an interaction
target during a pointer gesture, obscure the grid, or introduce document scrolling.

Design contract. Footer navigation MUST yield space before primary save status.
The primary save label MUST NOT truncate, move into a menu or be replaced by
presence. Lifecycle/read-only state remains separate from save state.
The footer replaces the standalone status strip's placement; references to
status strip elsewhere mean its dedicated status landmark within this footer.

Design contract. Initial entry MUST leave the auxiliary dock closed. Record,
Work and Recovery MUST share one work-area attachment, never independent
sidebars. The primary grid and attached destination MUST fill the remaining
work area regardless of row count or loading/error state, with independent
internal scrolling. No document-level vertical scrolling, synthetic filler
rows, row-count sizing or fixed `100vh - Npx` workaround is permitted.
Administration and incident summaries remain deliberate secondary surfaces.

Core restatement. Owner: Core 03 §2.4 and §2.5. Startup precedence, dock
detachment, retained authoring and operation lifetime remain Core-owned.

Design contract. A region MAY collapse only when §7.5 assigns its controls
to another labeled reachable path. Omission behavior: an empty collapsed
region reserves no container. Height-only changes MUST NOT change width tiers.

Design contract. Incident identity receives remaining inline space after bounded
controls; title yields before incident key. A pointer/keyboard disclosure exposes
both complete labels and supplies the single native level-one heading on every
workbook surface and claimed extension. Other controls remain outside that
heading. Loading, failed identity read and permitted accepted refresh remain
truthfully distinguished. Account controls stay upper-right.

Design contract. The View bar's surface/view group MUST take exactly
`{layout.viewBarSavedViewInlineSize}` in base, narrow and compact desktop
whenever the bar's content fits at that size. Its
label truncates inside that allocation and keeps the complete name in its accessible
name and tooltip. Spare inline size goes to the one flexible gap of §8.3, so a
control that two surfaces share has the same inline offset on both. When the
content cannot fit, as under enlarged text spacing near a band's least width,
the bar's parts give way in this order and no control lies over another: the
Group picker down to its least size, then the surface/view group. Inside the
group the view's name gives way first, down to room for four characters, then
the scope label, then the `Modified` mark or a status message. The group's
actions control is never cut. Modified is
subordinate configuration metadata. Routine actions use quiet controls; Add row
remains the affirmative accent. In the incident bar, lifecycle state and
presence are information in `{typography.metadata}` without control chrome;
Work, Recovery and Commands are quiet controls of one tone, and Recovery's
count takes emphasis only above zero.

Design contract. The query-context row MUST appear for accepted non-default
sort/filter/group or an unapplied replacement, even when compact chips move into
a menu. It MUST otherwise be absent. Accepted scope and Not applied requests
remain separately labeled; compact mode retains a concise scope summary.
Use one row, not independently wrapping chip rows. Supported text spacing MAY
increase its minimum height; otherwise the token height applies. Appearance or
removal MUST preserve semantic selection, scroll and owner authoring. Passive
status updates MUST NOT expand command bands.

### 7.2 Shell-exposure surface registry

Core restatement. The base profile has fourteen required workbook surfaces and three standardized optional workbook surfaces. The canonical identity for each surface is the `sheet_ref` object `{ "kind": "view_schema", "id": <view_schema_id> }`. Owner: `01_architecture_storage_and_view_contracts.md` §7.4, REQ-01-307 and Table 7.4-A; `03_workbook_interaction_collaboration_and_workflows.md` §2, REQ-03-004 through REQ-03-011.

Design contract. The shell-exposure registry for this design revision is exhaustive for current-profile standardized workbook surfaces.

| Surface label | Canonical `view_schema_id` | Surface status | Primary exposure at base viewport | Switcher group | Group order | Row order | Saved-view exposure | Omission behavior |
| --- | --- | --- | --- | --- | ---: | ---: | --- | --- |
| Timeline | `cartulary.view.timeline.v2` | Required built-in sheet | Footer built-in tab | Built-in surfaces | 1 | 1 | Active surface view selector | Not optional. |
| Hosts | `cartulary.view.hosts.v1` | Required built-in sheet | Footer built-in tab | Built-in surfaces | 1 | 2 | Active surface view selector | Not optional. |
| Identities | `cartulary.view.identities.v1` | Required built-in sheet | Footer built-in tab | Built-in surfaces | 1 | 3 | Active surface view selector | Not optional. |
| Evidence | `cartulary.view.evidence.v1` | Required built-in sheet | Footer built-in tab | Built-in surfaces | 1 | 4 | Active surface view selector | Not optional. |
| Notes | `cartulary.view.notes.v1` | Required built-in sheet | Footer built-in tab | Built-in surfaces | 1 | 5 | Active surface view selector | Not optional. |
| Indicators | `cartulary.view.indicators.v1` | Required system view | `More views` | Investigation | 2 | 1 | Active surface view selector | Not optional. |
| Compromise Assessments | `cartulary.view.assessments.v1` | Required system view | `More views` | Investigation | 2 | 2 | Active surface view selector | Not optional. |
| Task Requests | `cartulary.view.task_requests.v1` | Required system view | `More views` | Coordination | 3 | 1 | Active surface view selector | Not optional. |
| Decisions | `cartulary.view.decisions.v1` | Required system view | `More views` | Coordination | 3 | 2 | Active surface view selector | Not optional. |
| Parties | `cartulary.view.parties.v1` | Required system view | `More views` | Coordination | 3 | 3 | Active surface view selector | Not optional. |
| Communications Logs | `cartulary.view.comm_log.v1` | Required system view | `More views` | Coordination | 3 | 4 | Active surface view selector | Not optional. |
| Handoffs | `cartulary.view.handoff.v1` | Required system view | `More views` | Coordination | 3 | 5 | Active surface view selector | Not optional. |
| Status Reviews | `cartulary.view.status_review.v1` | Required system view | `More views` | Coordination | 3 | 6 | Active surface view selector | Not optional. |
| Lessons | `cartulary.view.lesson.v1` | Required system view | `More views` | Coordination | 3 | 7 | Active surface view selector | Not optional. |
| Findings | `cartulary.view.findings.v1` | Standardized optional workbook surface | `More views` only if implemented and exposed | Additional analysis | 4 | 1 | Active surface view selector | If not implemented, it MUST NOT appear. |
| Investigative Queries | `cartulary.view.investigative_queries.v1` | Standardized optional workbook surface | `More views` only if implemented and exposed | Additional analysis | 4 | 2 | Active surface view selector | If not implemented, it MUST NOT appear. |
| Forensic Keywords | `cartulary.view.forensic_keywords.v1` | Standardized optional workbook surface | `More views` only if implemented and exposed | Additional analysis | 4 | 3 | Active surface view selector | If not implemented, it MUST NOT appear. |

Design contract. Required system views MUST NOT be command-palette-only. All required system views MUST be reachable by keyboard and pointer from the shell.

Design contract. For required system views, keyboard and pointer reachability means selection completes to the requested active workbook surface and renders that surface's grid. A visible menu option alone does not satisfy reachability.

Design contract. If a standardized optional surface is not implemented, it MUST NOT appear in the switcher. If a required surface is unavailable because of implementation defect or load failure, the UI MUST show an error state for that surface instead of silently removing it from the shell.

Design contract. Saved views MUST appear under the active surface's view selector. A saved view MUST NOT replace canonical system-view identity or create a new primary tab by default.

Design contract. Constrained UI labels MAY use `Assessments` as a display shorthand for `Compromise Assessments`. Omission behavior: the shorthand is conformant only when the accessible name or surrounding context exposes the full label.

Design contract. More views MUST be one searchable control with the groups
above in order, followed by Extensions containing only discovered, supported,
claimed and authorized workspace roots. Base identities, saved-view objects and
extension references MUST remain distinct; navigation creates no source store.
The active view selector MUST distinguish Base surface, Private views, Shared
views and applicable System presets.

### 7.3 Auxiliary dock and Record contract

Design contract. Record, Work and Recovery MUST share the width and resizing
contract below; Record additionally uses the declared section order.

| Property | Required behavior |
| --- | --- |
| Default width | `{layout.inspectorDefaultWidth}`. |
| Minimum width | `{layout.inspectorMinWidth}`. |
| Maximum width | `{layout.inspectorMaxWidth}`. |
| Resize | In `base` mode, the user resizes within min/max bounds through the separator contract below. Narrower modes do not expose resizing. |
| Section order | Follow the active `inspector_config_v1.panels[]` order. When all current-profile panels are declared, the order is Details, Relationships, Evidence, History, Workflow. |
| Workflow section | Contains only explicit feature-group actions declared by the active `view_schema_id`. It must not become a dashboard, ticket queue, release-control module, or detached workflow editor. |
| Grid visibility | At base viewport, grid remains visible whenever inspector is open. |
| Close affordance | Visible Close control named for the destination; Record retains accessible name `Close inspector`. |

Design contract. The `base` inspector edge MUST expose an accessible separator
with value text reporting the current inspector width. Pointer dragging and
keyboard resizing MUST clamp to `{layout.inspectorMinWidth}` and
`{layout.inspectorMaxWidth}`. `ArrowLeft` increases and `ArrowRight` decreases
the right-side inspector width by 16 CSS px per activation; `Home` selects the
minimum and `End` selects the maximum. Inspector width is client-local,
non-persistent state and MUST NOT be written to saved views, preferences, or
browser storage. Hard refresh resets the width. The effective maximum is the smaller of that token maximum and the workbook
viewport width minus 720 CSS pixels; clamp before violating that boundary.
Closing the dock releases its width without changing column widths or source.
The existing inspector-named tokens now size the shared dock.

Design contract. Inspector height is the work-area height defined in §7.1, not the rendered grid-body height. Long inspector content MUST scroll inside the inspector panel without changing the inspector slot boundaries, grid height, or status-strip position.

Design contract. A compact header containing record identity and `Close inspector`
MUST remain visible above one scrolling content body. The visible title is limited
to two lines; its accessible name retains the complete label. An expandable
record-context block at the beginning of the body exposes the complete visible
label without enlarging the header. Technical metadata belongs in the body. The
resize separator remains attached to the outer slot. Focus reveal and section
navigation MUST target the body scrollport and preserve §12.5 containment. At
1280×720 with default typography/spacing and a 420px inspector, the persistent
region, including any compact attention entry, MUST occupy at most 128 CSS px.
Enlarged text may grow this region; fixed-height clipping is invalid.

Design contract. If the inspector opens as an overlay in a narrower viewport band, the grid behind the overlay MUST be inert to pointer and keyboard until the overlay closes.

Design contract. Inspector action groups MUST render from declared `feature_group_key` values and stable owner metadata. Visible labels, icons, route helper names, component names, CSS selectors, storage names, and grid-vendor coordinates MUST NOT determine available inspector behavior.

### 7.4 Responsive shell chrome selection

Design contract. Shell chrome mode selection MUST be driven only by inline-size
capacity. Block-size pressure MAY affect work-area sizing, internal scrolling,
and diagnostics, but it MUST NOT demote top-bar controls, switch built-in tabs to
`Surfaces`, hide the View-bar query-control entry path, or move the account/application
menu.

```pseudocode
select_shell_chrome_mode(width_css_px):
  if width_css_px >= layout.baseMinWidth:
    return base
  if width_css_px >= layout.narrowMinWidth:
    return narrow_desktop
  if width_css_px >= layout.compactMinWidth:
    return compact_desktop
  if width_css_px >= 320:
    return below_supported_minimum
  return safe_fallback
```

Design contract. Block-size support state MUST be selected independently:

```pseudocode
select_block_size_state(height_css_px):
  if height_css_px >= layout.baseMinHeight:
    return base_height
  if height_css_px >= layout.compactMinHeight:
    return compact_height
  return short_height
```

The block-size state MAY be used for support messaging, visual diagnostics, and
future work-area adaptation. It MUST NOT participate in shell chrome mode
selection.

Design contract. Each shell chrome mode MUST render according to this table.

| Shell chrome mode | Width in CSS pixels | Navigation and commands | Dock | Support |
| --- | --- | --- | --- | --- |
| `base` | ≥1280 | Five built-ins plus More views in footer; full View bar. | Adjacent, resized within §7.3 bounds. | Desktop. |
| `narrow_desktop` | 1024–1279 | Footer Surfaces; current surface/view visible; full query labels where they fit. | Right work-area overlay, width `{layout.inspectorMaxWidth}`. | Desktop. |
| `compact_desktop` | 768–1023 | Footer Surfaces; Query combines Sort/Filter/Group; View contains Columns and lower-frequency commands; Add row and Inspect retained. | Full work-area-width overlay. | Compact desktop. |
| `below_supported_minimum` | 320–767 | Safe session/navigation/status and labeled command paths; horizontally scrollable grid. | Full work-area overlay; desktop minimum does not apply. | Degraded grid; usable open dock. |
| `safe_fallback` | <320 | Existing safe navigation, session and recovery paths. | No additional full-workbook claim. | Safe fallback only. |

Design contract. Width means the workbook viewport's effective CSS inline size;
equality belongs to the higher tier. Pixel/device width and height MUST NOT
select a different tier. Dock dimensions use that same available width.

Design contract. Responsive overlay modes MUST preserve the same shell-owned work-area block bounds as adjacent inspector mode. Overlay placement MAY change with the shell chrome mode, but it MUST NOT move save-state out of the status strip, make inspector height depend on grid rows, or push the shell into document-level vertical scrolling.

Design contract. From 320px effective viewport width to the desktop minimum, an
already-open inspector MUST remain usable as a work-area-bounded overlay, with
the background grid inert and the eligible selected-record opener reachable.
The base 360px resize minimum MUST NOT constrain this overlay. This inspector
support does not establish a mobile workbook profile; below 320px the existing
degraded safe-navigation rules remain. No document scrolling is introduced.

Design contract. Scoped workbook recovery uses one compact `Recovery` entry in
the incident bar and the Recovery destination in the shared dock. Its content is
bounded by the active work area and scrolls internally using shared spacing and
surface tokens. Feature components MUST NOT calculate viewport offsets or
reserve their own top-bar height. The status strip remains outside that panel.

The entry shows the number of unfinished logical recovery obligations, excluding
completed notices and duplicate draft, receipt, conflict or refresh projections
of the same obligation. The list groups Needs attention, In progress and Retained
drafts in that order; completed notices use a collapsed Completed section.
Required FIFO/overflow priority precedes owner admission order, with stable work
identity breaking ties. Updates MUST preserve identity-based selection.
Ordinary grid/inspector authoring and workspace-local graph job/result recovery
are not a general recovery catalog. Existing shell Network Analysis import,
table-change and Indicator-link recovery retain extension identities.

Design contract. Recovery uses the same width, overlay and resize contract as
Record and Work in §§7.3–7.4, with internal scrolling.

Explicit activation enters the chosen owner detail surface. All recovery returns
to the list. Opening recovery detaches the inspector and other independent
secondary panels; explicitly opening them detaches recovery. Closing, switching
or sheet navigation MUST NOT implicitly discard authoring, cancel an admitted
operation, acknowledge a conflict or dismiss a receipt. Owners retain execution
and authorization. Nested owner-required pickers and confirmations remain within
the active panel's presentation lifetime.

Escape closes the innermost applicable layer. Closing restores the invoker or the
semantic fallback in §8.5. Completion during interaction preserves focus on a
safe panel heading or recovery list instead of selecting another operation.
Background outcomes MUST NOT reopen panels or move focus away from newer work.
Recovery provides an accessible return to the grid. Adjacent mode does not make
the grid inert; overlay mode does, as do owner-required nested modals. Protected summaries,
counts and details follow Core 03 REQ-03-299/100 and Core 04 authorization.

Design contract. Timeline batch detail presents saved work, unresolved conflicts
and refresh obligations independently, using human action and field labels.
Requested scope is explicitly labeled; no changed-cell count or complete
change-set scope is inferred from receipt rows. Completed outcomes stay in the
existing Completed group outside the attention count. No-op and conflicts-only
outcomes offer no navigation to a nonexistent change set.

For an acknowledged material batch, affected-record choices appear in the same
Recovery detail with local search and pages of at most 20 compact historical
receipt labels. Each choice exposes Review this change. Searching or paging these
choices MUST NOT read History. Explicit activation attaches the shared row-centric
History presentation with an independent review subject under Core 03 §10.2;
the Inspector keeps its canonical subject. Current History, not receipt values,
determines current state and legal actions. Whole-change-set confirmation states
that other records beyond the displayed row and receipt list can be affected.

Review keeps its requested change set and selected record through newer batch
completion and receipt pruning. After pruning, the active record remains
reviewable without retaining the old receipt or its choice inventory. Closing
the review restores its eligible invoker or the existing semantic fallback;
late reads never move focus away from newer interaction. Lookup feedback clearly
distinguishes checking, paused continuation, read failure, restart, cancellation
and terminal absence. Use concise polite progress/result announcements and
ordinary keyboard-operable controls, with textual state cues independent of
color. Completion never opens review or interrupts grid authoring.

Design contract. Below the supported minimum inline size, keyboard session logout and safe navigation MUST remain available. Omission of mobile/touch-specific gestures is conformant.

Design contract. When a grid editor remains available below the supported minimum,
the focused-control reveal contract in §12.5 MUST still apply. This bounded
correction-access guarantee does not change the minimum inline size for full
desktop design support. Horizontal grid scrolling remains permitted.

### 7.5 Responsive overflow algorithm

Design contract. Width pressure MUST first collapse presence detail, then
shorten optional incident metadata, replace built-in tabs with Surfaces,
consolidate query controls and move lower-frequency commands to labeled menus.
Preserve incident identity, active surface/view, Add row, Inspect, primary save
state and keyboard-reachable Recovery. Functional command rows MUST NOT wrap
unpredictably. Height-only changes preserve assignment.

| Control family | Base | Narrow desktop | Compact desktop | Below desktop |
| --- | --- | --- | --- | --- |
| Incident identity; account | Incident bar; account upper-right | Same | Same | Safe navigation/session controls. |
| Work, Recovery, Commands | Incident bar | Incident bar | Labeled incident-bar menu when needed | Labeled safe navigation path. |
| Built-in surfaces | Footer tabs in §7.2 order | Footer Surfaces | Footer Surfaces | Footer Surfaces. |
| Other surfaces | Footer More views | In Surfaces with same groups | Same | Authorized safe navigation. |
| Current surface/view | View-bar selector | Same | Same | Remains identifiable. |
| Sort, Filter, Group | View bar in §8.3 order | Same | Query menu in that order | Labeled View/Query path. |
| Columns, Find, Clear, Return | View bar | Labeled View overflow when needed | View menu; preserve adopted eligibility | Safe supported paths. |
| Add row, Inspect | View bar | Labeled icons if needed | Retained labeled controls | Supported capture/inspection path. |
| Query context | Conditional row | Conditional row | Conditional summary plus Query detail | Accepted/unapplied scope remains clear. |
| Save state | Footer status landmark | Same | Same | Visible while work is retained. |
| Presence and secondary status | Incident-bar presence; footer secondary status | Reduced presence; secondary truncation | Omit presence detail; accessible secondary summary, shown while `Review recovery` shows | Omit before primary save state; the message stays while `Review recovery` shows. |

Design contract. Active chip placement MUST use this deterministic algorithm:

```pseudocode
place_active_chips(band, chips):
  ordered = [group chips by applied order] + [sort chips by applied order] + [filter chips by normalized query order]
  if band == base:
    inline_capacity = 3
  else if band == narrow_desktop:
    inline_capacity = 2
  else if band == compact_desktop:
    inline_capacity = 0
  else:
    inline_capacity = 0
  inline_count = min(length(ordered), inline_capacity)
  inline_chips = first inline_count chips # in the conditional query strip
  overflow_chips = remaining chips
  if overflow_chips is empty: overflow_control = absent
  else: overflow_control = "Filters" with accessible name "Filters, " + length(overflow_chips) + " hidden"
  return inline_chips, overflow_control
```

Design contract. Each inline active-query chip MUST preserve a visible,
non-truncating semantic identity token before any flexible detail text: `G` for
the active group, `S<priority>` for an applied sort, and
`F<normalized-position>` for an applied filter. Sort detail includes field and
direction; filter detail includes field, operator, and value. Flexible detail
MAY truncate, but the complete semantic description MUST remain available by
keyboard, pointer, and accessible name through a focus/hover disclosure and the
chip's operable editor path. A browser `title` alone is insufficient. The
capacity values above are query-strip presentation slots, not query limits; all remaining
entries remain available through the ordered `Filters` overflow path.

Design contract. Secondary status-message truncation MUST preserve the full accessible text. Visible truncation uses the first 40 Unicode scalar values followed by `…` in `narrow_desktop`; visible truncation uses the first 24 Unicode scalar values followed by `…` in `compact_desktop` only when a visible secondary summary is rendered. If no secondary message exists, no empty announcement is emitted.

## 8. Grid, view-bar query controls, and workbook interaction

### 8.1 Grid identity and addressing

Core restatement. Workbook behavior is keyed by stable identifiers such as `view_schema_id`, `record_id`, `row_version`, `field_key`, and `client_txn_id`, not by visible tab labels, row numbers, column labels, projection table names, storage table names, or React component names. Owner: `01_architecture_storage_and_view_contracts.md` §3.3.1 and §7.4; `03_workbook_interaction_collaboration_and_workflows.md` §3.

Design contract. The UI MAY display human labels as text. Omission behavior: human labels MUST NOT replace stable identifiers for interaction state, mutation affordances, focus anchoring, visual fixture selectors, or accessibility relationships when those identifiers exist.

Design contract. Presentation-only rows such as group headers, empty states, loading rows, and measurement rows MUST NOT emit mutation events and MUST NOT be presented as authoritative records.

Design contract. An ordinary row-gutter header MUST contain visible meaningful
content. Omitted, null, boolean, empty-string and whitespace-only labels default
to `Row`; explicit labels such as `Source row` retain their meaning. Its accessible
name MUST agree with its rendered content; an ARIA-only label does not satisfy
the visible-content requirement. Grouped rendering retains the grouping label,
or its existing field-key fallback, in place of the ordinary gutter header.
This presentation does not alter structural column accounting, width, freezing,
selection, draft controls, presence identity or saved-layout membership.

### 8.2 Cell and row state precedence

Design contract. Cell and row visual state selection MUST use the precedence table below. Priority `1` is highest.

| Priority | State ID | Applies when | Co-display rule | Required non-color cue |
| ---: | --- | --- | --- | --- |
| 1 | `conflicted` | Same-field conflict exists for the cell. | Co-displays active focus. Overrides invalid and pending visual treatment. | Marker with accessible name `Conflict on <field label>`. |
| 2 | `invalid` | Current cell value fails field or route validation. | Co-displays active focus. Overrides dirty and pending. | Error marker and field-local message. |
| 3 | `dirty_or_pending` | Local edit or queued mutation exists and no higher-priority conflict or invalid state applies. | Co-displays active focus. | Pending marker and accessible pending label. |
| 4 | `active_cell` | Cell has keyboard focus or edit focus. | Co-displays with higher-priority state. | Visible focus outline. |
| 5 | `selected_row` | Row is selected and no cell-local primary marker replaces it. | Row-level only; does not override cell-local markers. | Row selection marker and accessible selected state. |
| 6 | `read_only_or_derived` | Cell is read-only, hidden-derived, or non-writable. | Applies only when no higher-priority error, conflict, pending, or active edit state applies. | Accessible read-only state or visible read-only marker on focus. |
| 7 | `saved` | No higher-priority state applies. | Default steady state. | Status strip `Saved`; no persistent success decoration required. |

Design contract. `invalidate_or_refresh_required` is row-block state, not a cell-state priority. When it applies, the block MUST show a stale marker and MUST trigger refresh through owner behavior rather than inventing a design-local read path. The marker is the grid's compact data state of §12.8: `refreshing` while the refresh runs and `stale_error` when it fails. Rows carry no stale marker of their own.

Design contract. Cell state follows the write and not a mounted editor.
`dirty_or_pending` applies from local admission until authoritative acceptance,
with or without an attached editor. The cell shows the submitted value with
its pending marker wherever the client holds that value: after an editor
commit, an inspector submission and Clear contents. A submitted user shows the
name the analyst chose it by, or the submitted identifier where the client was
given no name. After a paste, a fill or a
tag assignment the stored value is the server's to decide, and the cell keeps
the saved value under its pending marker until acceptance. A write rejected
after its editor closed puts the cell in
`conflicted` for a same-field conflict and in `invalid` otherwise. An `invalid`
cell keeps showing the rejected value, marked as not saved; its accessible
description gives the rejection message, and activation restores the draft in
the editor with that message. A rejected draft whose cell is not rendered
appears in its surface's retained-draft list. A row-level pattern MUST NOT
stand in for a cell marker. A row whose creation is in flight carries one
pending marker in its gutter.

Design contract. Grid patterns are closed to one: a diagonal hatch marks a
completed range selection. Pending, stale, read-only, derived and
creation-draft cells and rows MUST NOT use a diagonal or other repeating
pattern. They use the cues of the table above, the stale marker of this section
and the draft-row cues of §8.3.

### 8.3 View-bar query and saved-view controls

Design contract. Saved-view and query controls apply to the active surface only
and MUST render in this exact View-bar order: Return, current surface/view
selector and actions, Sort, Filter, Group, Columns, one flexible gap, Timeline
Clear contents when applicable, Workbook Find on its adopted surfaces, Inspect
value, Inspect, and Add row when allowed. The controls before the gap are the
leading group and those after it the trailing group. A control that only some
surfaces have sits next to the gap, so the controls every surface shares keep
their positions. In base width every command shows its §3.11 icon and its
label. Compact/overflow locations follow §7.5. Ordered accepted chips occupy
the separate conditional row; the Filter editor retains complete detail access.
The current surface title belongs with the View-bar selector. The visible
Filter caption uses accessible name Filters; references to the Filters editor
elsewhere name this same control.

| Control | Default state | Active state | Invalid state | Clear behavior | Ordering |
| --- | --- | --- | --- | --- | ---: |
| Saved-view selector and actions | `Base surface` when no saved view is active. | Saved view display name and permitted actions. | Fall back to base surface and show inline message. | Clears saved-view selection only, not active query unless the user selects reset. | 2 |
| Sort control | No user sort override. | Sort chips shown. | Invalid sort field blocked before persistence. | Clears all user sort overrides. | 3 |
| Group control | `Group: None`. | One group chip. | Unsupported group disabled with explanation. | Sets grouping inactive. | 5 |
| Filters control | No filters. | Filter chips shown or Filters overflow. | Invalid draft remains unapplied. | Clears all filters or one selected chip. | 4 |
| Columns control | Declared default visible columns and order. | Current visible columns and semantic order. | Unknown field blocked before persistence. | Resets the declared layout. | 6 |
| Active chips (separate query strip) | Absent when query context is default and no replacement is pending. | Ordered as declared below and limited by §7.5. | Invalid chip remains marked and excluded from query submission. | Removes the selected chip. | Below main row |
| Workbook Find (Timeline, Hosts, Identities) | Closed; accessible name `Find in loaded rows`. | Local search active; panel may be collapsed. | Loaded-scope unavailable reason. | Explicit Close retires the search. | 8 |
| Timeline Clear contents | Explicit selected-cell action. | Existing owner-admitted selection. | Existing authoring validation and recovery. | Clears selected contents under Core 03; distinct from query reset. | 7 |
| Inspect value | Closed state. | Opens Details on the active cell's complete saved value under §8.3A. | Disabled with an explanation when no active cell exists. | Closes with the inspector. | 9 |
| Inspector opener (Inspect) | Closed state. | Opens on the active cell's row, which becomes the selected row; with no active cell, on the selected row. | Disabled with an explanation when no inspectable context exists. | Closes the inspector. | 10 |
| Return | No trail: unavailable with reason. | Current origin restorable. | Local recovery preserves context. | Return and inspect is a one-level alternative. | 1 |
| Create action | Visible only when owner behavior permits creation. | Draft-row creation active. | Owner validation remains local to the draft. | Cancels only the active uncommitted draft. | 11 |

Design contract. Activating the create action MUST move focus to the first
writable cell of the creation draft row and reveal that row. The draft row
follows the last loaded committed row directly while committed rows do not fill
the grid viewport, and stays at the viewport's lower edge once they do.
Crossing that threshold MUST NOT change focus, draft text, caret or selection.
The row is identifiable without the caret: its gutter shows the `add_row` icon
with accessible name `New row`, each empty writable cell shows its field label
as placeholder text in `{colors.ink-subtle}`, and the focused cell shows the
active-cell focus indicator of §8.2. A draft row adds no filler rows and no
second row-height mode.

Design contract. Active chips MUST render in this order: group chip, sort chips in applied order, then filter chips in normalized query order.

Design contract. Query-strip chip targets MUST be at least
`{components.button-quiet.minBlockSize}` high. Details can grow up to
`{layout.querySummaryChipMaxInlineSize}` while preserving the semantic token and
full accessible disclosure. Strip appearance/removal and band changes MUST retain
semantic selection, scroll anchors and owner drafts. Removing a focused chip
returns focus to its owning query trigger; relocation into compact disclosure
returns focused chip access to Filters. Accepted chips continue to describe the
retained rows while requested replacements remain unapplied.

Design contract. Activating a group or sort chip opens its owning View-bar
editor at that applied entry. Activating a filter chip opens its filter editor
with the exact current field, operator, and argument. Activation MUST NOT remove
an entry; `Delete` performs the chip's clear or remove operation.

Design contract. The View bar MUST expose a keyboard-accessible `Columns` control that lists semantic field labels, reports visibility, supports show or hide, move earlier or later, and reset, and remains usable when every data column is hidden. Pointer header drag MAY provide the same reorder operation as a convenience but MUST NOT be the only reorder mechanism. Adapter-private structural columns are excluded from this control and from saved layout.

Design contract. Columns MUST provide a per-field `Freeze through this column`
action and `Unfreeze columns`, including when the boundary is hidden or all data
columns are hidden. Report the configured boundary by field label, its hidden
state, the visible data-column count, and temporary suspension. The existing
view-bar sequence and density remain unchanged. A visible non-color boundary
rule marks the last effective frozen data column. Status announcements occur once
per effective transition, not per scroll frame or resize observation.

Design contract. The minimum usable scrollable work area is `240` local CSS
pixels. Measured production correction geometry is a 220px cell whose 219px
editor draws its focus indicator inside its own box; the budget exceeds the
cell's 220px focused extent.
Let V be the clipped grid width, S its private frozen structural width, and P the
complete requested visible data-prefix width. Enable that entire prefix exactly
when floor(V) - ceil(S + P) >= 240, including all-visible-column freezing.
Unknown geometry suspends data freezing; zero visible prefix cells render none.
Widths and measurements MUST NOT depend on whether freezing is currently enabled.
Never choose a shorter prefix or change authored widths/configuration. Re-evaluate
on sizing, density, grouping, clipping, panel and viewport changes; resume without
focus theft. Below-minimum and oversized correction-access rules still apply.

Design contract. Focus reveal, Find, hit testing, dragging, edge scrolling, sizing
measurement and editor correction use the same Adapter-owned region geometry.
Scrollable cells MUST remain beyond the frozen region. A frozen editor MUST NOT
treat itself or adjacent frozen data columns as an obstruction; its correction
controls may use the nonstructural grid work area, anchored to the original cell.
No geometry change may remount a still-present editor just to rebuild layout.

Design contract. Columns uses a labelled non-modal panel with native visibility
checkboxes, move buttons and a per-column `Width` action. Its sizing panel exposes
current/default width, an integer input, `Apply width`, `Fit visible content`,
`Restore default` and `Cancel`. Numeric input MUST report invalid values locally
without changing layout. Widths use REQ-01-143's inclusive `40..4096` CSS-pixel
range. Pointer boundaries resize; Ctrl/Cmd+Left/Right on a focused header resizes
by `10` CSS pixels. Resize gestures MUST NOT sort, reorder or activate an editor.

Fit's description MUST identify header and saved content currently on screen,
excluding drafts and unloaded rows. Hidden or horizontally off-screen columns
disable Fit with a reason while Set width and Restore default remain available.
Fit measures current density, typography, padding and indicators, including the
existing compact collection summary. Finite gesture fractions round to the
nearest integer; fitted extents round up, then both clamp to the adopted range.
At the maximum, feedback MUST explain that content may remain clipped. Unready
fonts require another explicit activation after readiness; readiness never fits.

The panel MUST remain usable with long labels, narrow supported viewports, zoom
and text spacing. Escape from sizing cancels unapplied input/pending measurement
and returns focus to that column's Width action; closing Columns returns to its
trigger. Outside dismissal preserves destination focus. Cancel does not undo an
already completed action. Completed sizing uses one concise polite announcement;
drag movement does not announce every intermediate pixel. Core 03 REQ-03-295
owns focus borrowing, sparse defaults and the distinct reset operations.

Design contract. Sort controls MUST expose the complete ordered sort list and priority. Ordinary header activation replaces the list. Ctrl/Cmd header activation adds, cycles, or removes the field. The View bar Sort control MUST expose keyboard-operable `Add sort`, direction, `Move earlier`, `Move later`, and `Remove` actions for every sort entry without requiring discovery of the modifier gesture.

Design contract. Bulk record selection MUST appear only on a surface with an adopted bulk command. Its checkbox column MUST be visually distinct from inspector-row context and active-cell focus, identify select-all as current-page selection, omit controls for group and draft rows, and announce the selected committed-record count after changes.

Design contract. Timeline tag authoring uses a compact contextual region above
the grid, outside the query-control rail. It MUST preserve the short select,
enter tag, assign workflow without a confirmation dialog or floating overlay.
The region appears for selection, retained tag authoring or local feedback and
MUST NOT reserve a permanent toolbar row. Raw text and the mounted input's native
focus/caret survive passive row, readiness and selection updates. With zero
selected records, retained authoring remains visible, assignment is unavailable,
and explicit draft dismissal remains available. Local feedback MUST distinguish
rejected admission, waiting/applying operations and acknowledged outcomes without
clearing newer authoring or moving focus. Query controls, Find, Clear, Inspector
and Add row remain reachable at supported effective viewport sizes. Flexible
input and feedback shrink or wrap within
the existing work-area feedback region, preserving grid-row geometry and grid
scroll ownership. Core 03 REQ-03-297 retains exact raw tag authoring across sheet detachment within
the same account/incident/client-instance runtime. Returning with retained text
MUST explain that records must be selected, and MUST NOT automatically focus or
submit the input. `Clear tag draft` clears authoring alone and returns focus to
the mounted input. These lifetimes add no reload or cross-tab persistence.

Core restatement. Saved views are incident-bound workbook configurations over exactly one `view_schema_id`; a `system` saved view is not the same object as a contract-backed system view. Owner: `03_workbook_interaction_collaboration_and_workflows.md` §2.3, REQ-03-012 through REQ-03-026.

Design contract. Saved-view dirty state MUST be selected by this deterministic algorithm:

```pseudocode
is_saved_view_dirty(active_saved_view, current_query, current_layout):
  if active_saved_view is null:
    return false
  return normalize(current_query) != active_saved_view.query_json
      or normalize(current_layout) != active_saved_view.layout_json
```

Design contract. Dirty saved-view indication MUST NOT imply unsaved incident data. It indicates that the view configuration differs from the selected saved-view configuration.

#### Saved-view discovery presentation

Core 03 REQ-03-022A owns saved-view discovery retention and independent resource observation. The compact view-bar selector MUST open a non-modal paged popover with candidates in server order and inline Private, Shared or System scope labels. The active label, Modified state and immediate `Base surface` action MUST remain available during unrelated discovery loading/failure. The invalid state in the control table above means authoritative resource unavailability after access classification, never absence from a partial page.

Arrow keys and Home/End MUST move candidate focus without activation; Enter, Space or click MUST explicitly activate. Tab MUST reach ordinary Previous, Next, First, Refresh and Retry controls. Escape MUST dismiss and return focus to the trigger; outside dismissal MUST preserve the user's destination focus. Opening or paging MUST NOT open the inspector or apply query/layout. Pending activation MUST leave the current grid usable and report progress locally. Page counts MUST identify the current page, never a matching total. Loading, initial empty, continuation failure, stale retained results and resource unavailability MUST have accessible distinct descriptions and one announcement per transition. Existing density, geometry, zoom and focus tokens apply.

#### Bounded query browsing presentation

Core 03 §14.9 owns workbook continuation and retention. The grid slot presents a
compact footer below its scrollport, separately from the shell save strip, with
`{layout.queryFooterHeight}` baseline minimum height. It reports the number of
committed query records loaded and exposes Refresh. Earlier rows and Load more
render when the corresponding continuation exists, or while that control is
pending or focused following explicit activation. An exhausted control remains
focusable but unavailable until focus departs. Browsing never auto-loads on scroll.

The footer uses quiet commands, keeps ordinary loading geometry stable and wraps
within its owned region for supported text spacing. It shares the grid's inert
state behind an overlay. Earlier and later availability describe a live window,
never a total or global row ordinal. Accessible grid descriptions identify that
window. Terminal continuation never implies evicted earlier records are loaded.
Read failure exposes concise local Retry and, for unapplied replacement, Revert;
acknowledged writes remain saved. Browsing never submits or discards a retained
editor draft.

Pending replacement controls identify their edits as unapplied; accepted chips
and grouping continue to describe retained rows. Replacement failure offers
local Retry and Revert. Continuation failure retains authorized rows and offers
Retry for that read. Progress and recovery use the existing data-state plane's
announcement priority with one announcement per transition. Controls retain focus
through explicit loading, and the work area's grid and inspector retain their
existing scrolling ownership.

#### Workbook Find presentation

Core 03 §13.5 owns matching and lifecycle. Each active Timeline, Hosts or Identities
surface exposes one Find entry that opens
a labelled non-modal panel containing `Find in loaded rows`, `Match case`,
`Previous`, `Next`, `Close Find`, and a matching-cell status. The entry uses a
visible `Find` label in base/narrow modes and the existing compact icon-button
treatment at compact widths, with its full accessible name in every mode. It
MUST preserve the existing View-bar height, saved-view allocation, required query
controls and chip capacities; no second toolbar row is introduced.

The panel uses existing surface, spacing, focus and typography tokens, fits within
the available shell width and scrolls internally when needed. It MUST explain
that only committed values and displayed collection items in loaded rows are
searched, and that other incident rows are not searched. Empty input prompts for
text; zero results says `No matches in loaded rows`; an unpositioned search shows
the matching-cell count; a positioned search shows its ordinal and count.
Computing, editor-acceptance waiting, unavailable and authorized stale-data states
MUST be distinguishable. Navigation controls are unavailable during recomputation
or when there are no matches.

Opening borrows authoring focus under Core 03 §13.5. Successful match navigation
collapses the panel before focusing the cell so it cannot obscure that target;
reopening retains term, case option and surviving current match. Explicit Close
or Escape within Find clears the search and follows §8.5's semantic fallback
ladder, preferring the last admitted match or original borrowed editor. Outside
dismissal preserves destination focus. New overlays, menus, reference popups,
inspectors and recovery interactions supersede pending Find destinations without
discarding source-owned authoring or settlement.

On Hosts and Identities, ordinary Inspector scalar and alias drafts keep their
explicit submission controls and original subject while Find borrows focus or
moves to a match. Grid scalar rejection keeps the original editor and local
feedback; Find does not introduce another save or recovery presentation.

Cell-level matching/current-match indications MUST use a non-color marker and
accessible description. They are orthogonal to §8.2's state precedence and MUST
preserve conflict, invalid, pending, selection and focus cues. Search terms and
cell contents MUST NOT be repeated in announcements. Find-specific Escape and
Enter handling applies only within Find; ordinary grid/editor/nested keys remain
with their current owners.

### 8.3A Action families, Commands and source reading

Core restatement. Owner: Core 03 §2.5.2–2.5.7. Command matching, target capture,
pins, Return, presets, reading and retained-authoring effects are Core-owned.

Design contract. Every permitted action MUST have a labeled keyboard-reachable
home; context menus, shortcuts and Commands are accelerators. Menus MUST use at
most one submenu level; large collections use searchable lists.

| Family | Labeled primary home |
| --- | --- |
| Capture | Grid and Add row. |
| Inspect | Inspect and record actions. |
| Relate | Relationships and existing quick-link controls. |
| Follow up | Workflow and selected-record actions. |
| Review | Owner-declared History/review surfaces. |
| View | View bar and view selector. |

Design contract. Commands MUST use a labeled native search input, ordinary
result buttons, captured-target context and Close. Previous/Next result paging
and its position label render only when results exceed one page. Empty results
state No matching commands. Result focus MUST NOT
activate an action. Unavailable required actions on readable content retain
a safe reason and explicit Why unavailable? path.

Design contract. Work MUST show Session working set and Session only, an ordered
pin list with Open/Remove, its empty state, and labeled Task Requests, Decisions,
Handoffs and Status Reviews links. Record header supplies Pin record; the view
selector supplies Pin view or Pin base surface. No queue preview is rendered
in this revision. Work and Recovery labels/counts MUST remain distinct.

Design contract. Inspect value MUST expose the complete saved value in Details,
with selectable text, Copy, local Soft wrap and authorized Edit. A value reader
does not expand grid-row height. Saved/source, source-time conversion state and
record/edit attribution MUST use distinct labels. Missing source time has no
fabricated occurrence date. Actions belong beside their objects: Resolve beside
a mention, Preview beside evidence, and relationship actions beside links.
Existing Details explicit-authoring and independent-failure composition remain.

Design contract. Tooltips MUST be non-interactive, show after 400 ms pointer
dwell and immediately on keyboard focus, remain while hovered/focused and
dismiss with Escape. Essential actions MUST NOT exist only in tooltips.
Long interactive explanations use an explicit popover; only one explanatory
popover is open at once. Ordinary dense targets MUST be at least 24×24 CSS
pixels subject to adopted WCAG exceptions; default dock controls are 32 pixels
high. Glyph size alone MUST NOT define the hit area. Drag operations retain
non-drag equivalents.

Design contract. An overlay MUST contain focus and make the obscured grid inert;
an adjacent dock MUST NOT trap focus. Focus MUST remain visible below sticky
chrome. Inspector bodies also keep the reading position of §12.7. Announce
explicit location failure, query completion, scope change and save recovery
politely, without announcing every key or remote row update. Persistent
failed/uncertain work MUST NOT depend on a disappearing toast.

Design contract. Newer user intent, to which a pending focus continuation yields
(Core 03), is user input: focus movement, keys, pointer presses, text input,
wheel and touch. A scroll the client makes, such as keeping the reading
position, clamping or revealing a control, is not newer intent.

### 8.4 Keyboard interaction matrix

Design contract. Keyboard behavior MUST use the matrix below. `Tab` order MUST enter each major region once before entering roving-focus children inside that region.

Design contract. The matrix's invoking-control focus return applies to menu
dismissal without selection. Successful explicit base-surface selection follows
Core 03 §2: first visible authorized creation control, then first eligible
committed cell in navigation mode, then grid container. Delayed mounting does
not complete a focus request; obsolete requests cannot restore focus.

Design contract. A focus return to a grid cell leaves the grid's scroll
position as it is, whether or not that cell is in view. A request that
reveals its target is not a focus return: editor activation, rejection
recovery, correction controls, Find and keyboard navigation reveal their
target. When the grid loses block or inline size, a focused cell that was
in view stays in view by the least scroll.

| Region or component | Entry key/path | Navigation keys | Activation | Commit | Cancel | Escape behavior | Focus return | Fallback focus |
| --- | --- | --- | --- | --- | --- | --- | --- | --- |
| Footer built-in tabs | `Tab` to tablist | Arrow keys between tabs | `Enter` or `Space` selects | Selection commits immediately | `Esc` no-op | No-op unless menu open | Active tab | Incident identity |
| `Surfaces` control | `Tab` to button | Arrow keys in menu | `Enter` or `Space` selects | Selection commits immediately | `Esc` closes menu | Close menu | Invoking control | Active surface selector |
| `More views` switcher | `Tab` to button | Arrow keys by group and item | `Enter` or `Space` selects | Selection commits immediately | `Esc` closes menu | Close menu | Invoking control | Active surface selector |
| Saved-view selector | `Tab` to selector | Arrow keys in menu | `Enter` or `Space` selects | Selection commits immediately | `Esc` closes menu | Close menu | Invoking control | Active surface selector |
| Filter chips | `Tab` to chip group | Arrow keys between chips | `Enter` opens editor; `Delete` removes focused chip | Apply control commits | `Esc` closes editor | Close chip editor | Focused chip or chip group | Filter control |
| Grid navigation mode | `Tab` to grid or one primary click on a committed cell | §8.6 key-command table | One primary click or printable key enters edit when writable; Timeline also uses `F2`; non-Timeline surfaces also use `Enter` | Not applicable | Timeline multi-cell range: collapse to active cell | §8.5 | Active cell | Grid container |
| Grid edit mode | From active writable cell | §8.6 key-command table | Editor-specific | `Enter`, blur by explicit commit, or declared commit shortcut | `Esc` discards uncommitted editor value | Exit edit mode | Edited cell | Grid container |
| Relationship chip | `Tab` or arrow within cell | Arrow keys within chip list | `Enter` opens inspect/action menu | Action commits through owner route | `Esc` closes menu | Close menu | Invoking chip | Owning cell |
| Inspector tab/section | `Tab` to inspector | Native control navigation; headings focusable for semantic navigation | `Enter` or `Space` opens control | Ordinary Details: Update, Ctrl/Cmd+Enter, or Enter in a compact row; specialized controls follow their owner | `Esc` detaches an attached ordinary editor and retains its draft | A subsequent `Esc` closes the inspector in every supported band | Field Edit action after detachment; invoking row/control after closing | Active grid container |
| Evidence preview | Evidence action control | Preview-internal controls | `Enter` or `Space` on controls | Download or action-specific | `Esc` closes preview | Close preview | Invoking evidence affordance | Inspector Evidence section |
| Menu or popover | Invoking button | Arrow keys, Home/End | `Enter` or `Space` selects item | Selection commits unless item opens nested UI | `Esc` closes | Close menu/popover | Invoking control | Region container |
| Toast with focusable action | `Tab` to toast action | `Tab` within actions | `Enter` or `Space` activates | Action-specific | `Esc` dismisses only when safe dismiss is declared | Dismiss toast | Prior focus target | Status strip |
| Dialog | Triggering action | `Tab` trapped within dialog | `Enter` or `Space` activates focused action | Primary or destructive confirmation as declared | `Esc` safe-cancel only when declared | See §8.5 | Invoking control | Dialog safe control or shell top bar |
| Same-field conflict resolver | Conflicted cell | `Tab` through compare and actions | `Enter` or `Space` activates focused resolution action | Explicit resolution action only | `Esc` closes resolver without committing | Close resolver | Conflicted cell | Active grid container |

Timeline exposes a compact, keyboard-reachable `Clear contents` view-bar action
at the start of the trailing group, before Find. Its visible caption is `Clear`
at the base
width and its eraser icon alone below that width; the full accessible name
`Clear contents` and a descriptive tooltip remain available at every width.
At narrow Timeline widths, Inspector and Add row use their existing icon-button
treatment with complete accessible names and tooltips, preserving Find's label,
the saved-view allocation and conditional query-context row.
It invokes the same selected-cell planner as
Delete, independently of record-checkbox actions. Focus borrowing preserves the
range and MUST NOT blur-submit authoring. The action is unavailable while the
grid declares the `read_only` interaction state of §12.8, and its reason is
that state's owner label. An unavailable action exposes a safe
local reason and the existing authoring/recovery path; no confirmation form is
required for an eligible clear. Editors, native text selections, embedded controls,
menus and composition keep Delete ownership. Backspace retains empty-editor entry.
Clear feedback distinguishes pending, rejected, uncertain, partial/conflicts-only,
no-op, saved and saved-but-refresh-required results; null is never displayed as
saved before acknowledgement. Comparison controls label null as `Cleared (null)`
and an empty string as `Empty text`, independently of non-color conflict cues.

### 8.5 Escape priority ladder

Design contract. Native picker/IME ownership runs first. Within an active
component, an owned child popup receives its declared dismissal before its parent
closes. Otherwise Esc MUST resolve exactly one active layer in the table;
a borrowed or detached editor is not an active editor. No event may cascade.

| Priority | Active condition | Required result |
| ---: | --- | --- |
| 1 | Modal dialog open | Close only through safe cancel if safe cancel exists. If no safe cancel exists, `Esc` does nothing and accessible help explains the required action. |
| 2 | Same-field conflict resolver open | Close resolver without committing and return focus to conflicted cell if still present. |
| 3 | Evidence preview open | Close preview and return focus to invoking evidence affordance if still present. |
| 4 | Menu, popover, Commands or explanatory tooltip open | Dismiss only the innermost layer; Commands restores its eligible borrowed origin under Core 03 §2.5.2, other layers their invoker. |
| 5 | Tentative Timeline range gesture | Cancel only that gesture and restore the previous still-valid selection; do not discard an editor draft. |
| 6 | Grid cell editor open | Discard uncommitted editor value and return to grid navigation mode, retaining a still-valid completed range. |
| 7 | Timeline grid navigation owns focus and a completed multi-cell range exists | Collapse the range to the active cell and consume this action. |
| 8 | Ordinary Details editor owns focus | Detach that editor without submitting or discarding; return focus to its field Edit action. |
| 9 | Dock owns focus or its declared close action is admitted | Close the attached destination and return to eligible invoker or semantic fallback. |
| 10 | Report builder presenting | Leave presenting and return focus to Present. |
| 11 | Report builder move, resize, crop, connect, mark, cover, or insert gesture in progress, by pointer or keyboard | Cancel only that gesture and restore the previous geometry; nothing is inserted. |
| 12 | Report builder in-place text, title, notes, or label editor owns focus | Leave the editor, keeping its text, and return focus to the edited block, title, notes region, box, group, or arrow. |
| 13 | Report builder drawing editing owns focus | Leave drawing editing and return focus to the diagram block. |
| 14 | Report builder drawer owns focus | Close the drawer and return focus to the control that opened it, or to the selected block when that control no longer exists. |
| 15 | No dismissible layer | No-op. |

Design contract. Focus restoration MUST use this fallback ladder when the invoking element no longer exists:

1. invoking cell if the row and field still exist;
2. invoking row if the field no longer exists;
3. active grid container if the row no longer exists but the surface exists;
4. active surface selector if the surface still exists;
5. top bar incident identity if no active surface is restorable.

### 8.6 Grid keyboard state machine

Core restatement. Leaving a grid editor is gated on local admission, not on the
server's acceptance, and a rejection that arrives later moves no focus. Owner:
`03_workbook_interaction_collaboration_and_workflows.md` REQ-03-300 and
REQ-03-218.

Design contract. Grid keyboard behavior MUST use the modes below.

| Mode | Entered by | Exited by | Focus target | Mutation permitted |
| --- | --- | --- | --- | --- |
| `grid_navigation` | `Tab` into grid, committed edit, canceled edit, restored focus | Enter edit, leave grid, overlay opens | Active cell | No direct text mutation. |
| `grid_edit` | One primary click, printable key on writable cell, explicit edit command; non-Timeline `Enter` | Commit, cancel, declared blur commit | Declared primary editor control | Yes. |
| `grid_range_selection` | `Shift+Arrow*`; Timeline primary drag or Shift-click under Core 03 §13.4 | Gesture/modifier release ends extension, preserving the completed range; replacement, non-retaining edit entry or semantic invalidation clears/replaces it | Endpoint initially; active member during traversal; original editor when its commit is refused | No direct mutation. |
| `grid_disabled_or_read_only` | Active cell is non-writable | Move focus, leave grid, overlay opens | Active cell or containing row | No mutation. |

Design contract. The key-command table is exhaustive for grid-owned key chords in this revision.

| Key chord | Mode | Preconditions | Required result | Commit/cancel behavior | Prevent browser default |
| --- | --- | --- | --- | --- | --- |
| `ArrowUp` | `grid_navigation` | Previous visible row exists. | Move active cell to same field in previous visible row. | None. | Yes. |
| `ArrowDown` | `grid_navigation` | Next visible row exists. | Move active cell to same field in next visible row. | None. | Yes. |
| `ArrowLeft` | `grid_navigation` | Previous visible cell exists in row. | Move active cell to previous visible cell. | None. | Yes. |
| `ArrowRight` | `grid_navigation` | Next visible cell exists in row. | Move active cell to next visible cell. | None. | Yes. |
| `Shift+Arrow*` | `grid_navigation` | Target visible cell exists. | Enter or extend `grid_range_selection` to target cell. | None. | Yes. |
| `PageUp` | `grid_navigation` | At least one visible body row exists. | Move up by `max(visible_body_row_count - 1, 1)`. | None. | Yes. |
| `PageDown` | `grid_navigation` | At least one visible body row exists. | Move down by `max(visible_body_row_count - 1, 1)`. | None. | Yes. |
| `Home` | `grid_navigation` | Current row has visible navigation cell. | Move to first visible navigation cell in current row. | None. | Yes. |
| `End` | `grid_navigation` | Current row has visible navigation cell. | Move to last visible navigation cell in current row. | None. | Yes. |
| `Ctrl/Cmd+Home` | `grid_navigation` | Query result has visible rows. | Move to first visible row and first visible navigation cell. | None. | Yes. |
| `Ctrl/Cmd+End` | `grid_navigation` | Query result has visible rows. | Move to last visible row and last visible navigation cell. | None. | Yes. |
| `Enter` / `Shift+Enter` | Timeline `grid_navigation` | Valid completed multi-cell range. | Move forward/reverse in column-major order, wrapping inside the range; keep endpoints unchanged. | None. | Yes. |
| `Tab` / `Shift+Tab` | Timeline `grid_navigation` | Valid completed multi-cell range. | Move forward/reverse in row-major order, wrapping inside the range; keep endpoints unchanged. | None. | Yes. |
| `Enter` / `Shift+Enter` | Timeline `grid_navigation` | No valid multi-cell range; visible target row or authorized trailing draft exists. | Move vertically in the same field, down / up respectively. | None. | Yes. |
| `Tab` / `Shift+Tab` | Timeline `grid_navigation` | No valid multi-cell range; visible data fields exist. | Move horizontally and wrap across rows; leave for the adjacent shell region only at the outer Tab boundary. | None. | Yes when consumed. |
| `Enter` / `Shift+Enter` / `Tab` / `Shift+Tab` | Timeline `grid_edit` | Editor owns departure; value valid for a local commit and its write admitted; captured destination remains current. | Commit once and perform the corresponding Timeline navigation on admission; refusal keeps exact draft, original eligible editor and valid range. | Commit. | Yes. |
| `Alt+Enter` | Multiline `grid_edit` | Textarea owns input. | Insert newline without traversal. | None. | Yes. |
| `Enter` | Native select `grid_edit` | Select owns input. | Preserve native option interaction; Tab/Shift+Tab or explicit Commit departs under the admission rule. | None. | No. |
| `F2` | Timeline `grid_navigation` | Active direct-value cell writable; no modifiers. | Enter existing editor, preserve current/retained value, place supported caret at end; retain valid multi-cell range. | None. | Yes when consumed. |
| `Enter` | non-Timeline `grid_navigation` | Active cell writable. | Enter non-Timeline `grid_edit`; seed editor with existing cell value. | None. | Yes. |
| `Enter` / `Shift+Enter` | non-Timeline `grid_edit` | Editor value valid for local commit. | Commit editor value and return to non-Timeline `grid_navigation` in the same field, on the next / previous visible row where there is one. | Commit. | Yes. |
| `Shift+Enter` | non-Timeline `grid_navigation` | Active cell writable. | Enter non-Timeline `grid_edit`; seed editor with existing cell value and place caret at end. | None. | Yes. |
| `Tab` | non-Timeline `grid_navigation` | No editor open. | Leave grid to next major shell region. | None. | No after focus transfer. |
| `Shift+Tab` | non-Timeline `grid_navigation` | No editor open. | Leave grid to previous major shell region. | None. | No after focus transfer. |
| `Tab` | non-Timeline `grid_edit` | Editor value valid for local commit. | Commit editor value and move to next major shell region. | Commit. | Yes. |
| `Shift+Tab` | non-Timeline `grid_edit` | Editor value valid for local commit. | Commit editor value and move to previous major shell region. | Commit. | Yes. |
| `Escape` | `grid_edit` | Editor open; no higher-priority owner. | Discard uncommitted editor value and return to `grid_navigation`, retaining valid range. | Cancel. | Yes. |
| `Escape` | Timeline `grid_navigation` | Valid completed multi-cell range; no higher-priority owner. | Collapse to active cell; consume only this action. | None. | Yes. |
| `Escape` | `grid_navigation` | No range-collapse action or higher-priority dismissible layer. | Existing Inspector/shell hierarchy, otherwise no-op. | None. | No at grid level. |
| Printable character | `grid_navigation` | Active cell writable; no higher-priority assigned application shortcut. | Enter `grid_edit`; seed editor with printed character; Timeline retains a valid multi-cell range. | None. | Yes. |
| Printable character | `grid_navigation` | Active cell read-only; no higher-priority assigned application shortcut. | Do not mutate; expose read-only state. | None. | Yes. |
| `Backspace` | `grid_navigation` | Active cell writable and emptying is permitted by owner behavior. | Enter `grid_edit`; seed editor with empty value. | None. | Yes. |
| `Delete` | Timeline `grid_navigation` | Unmodified; completed committed selection; Core 03 §13.3 eligibility. | Invoke explicit Clear contents for the current cell or rectangle; retain valid range and active cell. | One retained clear batch; local explanation on rejection. | Yes. |
| `Delete` | non-Timeline `grid_navigation` | Active cell writable and emptying is permitted by owner behavior. | Enter `grid_edit`; seed editor with empty value. | None. | Yes. |
| `Ctrl/Cmd+C` | `grid_navigation` or `grid_range_selection` | Selection exists. | Copy selected visible cell values using workbook copy presentation. | None. | Yes. |
| `Ctrl/Cmd+F` | Timeline, Hosts or Identities `grid_navigation`; Timeline `grid_range_selection` | Grid navigation owns the event. | Open or refocus Find under Core 03 §13.5. | Borrow focus without submitting or discarding authoring. | Yes, only in the owned context. |
| `Ctrl/Cmd+V` | `grid_navigation` | Clipboard has text. | Dispatch base-profile paste handling for active surface. | Paste plan governs. | Yes. |
| `Ctrl/Cmd+D` | `grid_range_selection` | Selection is a writable one-column vertical range with at least two committed rows. | Dispatch `fill_down_v1` using the top cell as source and every remaining row as an explicit stable-ID target. | One semantic fill batch. | Yes. |

Design contract. Pointer activation uses the same semantic edit state machine as keyboard activation. The first stationary unmodified primary click on an eligible committed scalar cell MUST create one editor on release without an artificial delay, focus its declared primary control, and place a collapsed caret immediately after the existing text without selecting it. A second click inside that editor MAY reposition the caret. Read-only cells remain selectable, embedded action controls do not activate the parent scalar editor, and double-click does not define another edit mode.

Design contract. Timeline contiguous selection follows Core 03 §13.4. Stationary
tolerance is 4 CSS pixels on each axis; crossing either bound permanently
classifies a drag. Pointer position and geometry MUST use the same CSS coordinate
space, including supported zoom. Edge scrolling uses a 32 CSS-pixel band and
linear speed from zero at its inner boundary to 720 CSS pixels/second at or
beyond its outer edge. Frame elapsed time is clamped to 32 milliseconds. Each
frame performs at most one scroll write and one endpoint resolution in the
existing clipped grid scrollport. A refused editor departure cancels the
gesture and its scrolling.
These values are projected through `contracts/design/presentation.v2.json`.

Design contract. Completed range feedback MUST retain non-color selection cues
and MUST remain distinct from active-cell focus, inspector-row context and bulk
checkboxes. Tentative range feedback uses a dashed outline and MUST NOT expose
accepted `aria-selected` state. An editor whose departure is refused keeps
visible focus. During a tentative gesture Escape cancels only
that gesture and consumes the key without applying the editor Escape action;
otherwise §8.5 applies, including grid-owned collapse of a completed multi-cell
range. Active-cell traversal MUST preserve completed range geometry. Shift+Arrow
after traversal keeps the original anchor and sets its endpoint one step from
the current active cell, even when this shrinks the rectangle. Find match,
Inspector context and bulk checkbox selection remain independent. No range key
fetches rows, expands groups or enters the creation draft. Native text selection,
select/popup controls and IME composition retain local ownership; composition
events MUST NOT activate grid commands.

Design contract. The fill handle uses `{colors.accent}`, exposes `Drag to fill this value`, and appears only on an eligible selected committed scalar cell in `grid_navigation`. It is absent for edit, read-only, grouped, draft, presentation-only, and collection states. Pointer drag and keyboard fill share one semantic intent path. Vendor double-click fill-to-end behavior is disabled.

Design contract. Browser defaults not explicitly prevented in the table MUST remain available only when they do not move focus, mutate data, or trigger browser navigation away from the workbook shell.

Non-goal. Right-to-left grid direction is not enabled by this design revision. The grid keyboard state machine uses left-to-right visible-field order until a localization or bidirectionality owner adopts direction metadata, mirrored interaction rules, and corresponding accessibility and browser evidence. Adapter capability alone does not authorize `direction="rtl"`.

## 9. Progressive structure, chips, and semantic states

### 9.1 Chip state input schema

Design contract. `chip_state_input_v1` MUST use the schema below before §9.2 runs.

| Field | Type | Required | Null permitted | Default on omission | Invalid behavior |
| --- | --- | ---: | ---: | --- | --- |
| `dismissed` | boolean | yes | no | none | Validation fails. |
| `resolved_record_id` | stable ID string | yes | yes | none | Validation fails. |
| `resolution_method` | `manual`, `auto`, `import`, `system`, or `null` | yes | yes | none | Validation fails. |
| `entity_type` | `host`, `identity`, `indicator`, `party`, or `record` | yes | no | none | Validation fails. |
| `raw_text` | string | yes | no | none | Validation fails. |
| `display_name` | string | required when `resolved_record_id` is not null | no | none | Validation fails. |
| `alias_text` | string | required when `resolution_method='auto'` | no | none | Validation fails. |

Design contract. String comparison inside chip rendering MUST use Unicode NFC normalization for display sorting only. The normalized string MUST NOT replace preserved source text.

### 9.2 Chip state selection

Design contract. Entity-mention and relationship chips MUST use this selection algorithm:

```pseudocode
select_chip_state(input):
  validate input as chip_state_input_v1
  if input.dismissed == true:
    return dismissed
  if input.resolved_record_id is null:
    return unresolved
  if input.resolution_method == "auto":
    return auto_resolved
  return resolved
```

Design contract. Chip states MUST use the closed visual vocabulary below.

| State | Border | Required marker | Accessible name pattern | Notes |
| --- | --- | --- | --- | --- |
| `unresolved` | Dashed or dotted. | Leading `?` or visible `Unresolved`. | `Unresolved <entity type> mention: <raw text>`. | Must differ from ordinary text and resolved chips. |
| `resolved` | Solid. | No unresolved marker. | `Resolved <entity type>: <display name>`. | Shows canonical target while retaining inspection path to raw mention. |
| `auto_resolved` | Solid plus auto marker. | Visible `auto`. | `Auto-resolved <entity type>: <display name>; matched <alias text>`. | Remains inspectably marked while the underlying state is auto-resolved. |
| `dismissed` | Low-emphasis chip or token. | Visible `dismissed`. | `Dismissed mention: <raw text>`. | Display only where inspectable; excluded from active relationship values. |

Design contract. Color alone MUST NOT distinguish chip states.

Design contract. Manual resolution is represented by resolution metadata on the `resolved` state; it MUST NOT create a fifth chip state.

### 9.3 Relationship and collection cells

Design contract. Relationship cells that mix unresolved mention tokens and canonical chips MUST preserve those as different object types. They MUST NOT be coerced into comma-delimited strings for display, editing, conflict resolution, or copy/paste presentation.

Design contract. Collection cells MAY display compact summaries under the capacity rules in §7.5. Omission behavior: hidden collection members in compact display are conformant only when an inspectable expansion path is present and the accessible name reports the hidden count.

Design contract. Compact Timeline relationship and tag collections use one inline item in every supported density and layout band. The inline item is the first served item, so unordered collections show their first item in label order (Core 01 REQ-01-067). Additional items use a keyboard- and pointer-operable `+N` disclosure into the owning row's Relationships inspector, targeting the specific collection. The inspector exposes the complete collection without applying the grid's one-item capacity. Required state markers and the overflow control do not truncate; flexible labels may truncate within the shared row box. Recordless draft input remains local, fully inspectable text and does not require saving to inspect. This collection capacity does not change the active-query chip capacities in §7.5.

Committed Timeline collection cells keep their compact summary and explicit Add
control while token authoring is inactive. Add opens raw entry directly; retained
local text remains distinct from the committed chips and resumes only by explicit
activation after presentation detachment. Grid and Inspector token drafts are
independent. Core 03 REQ-03-219 owns their activation, native text editing,
cancellation and settlement; ordinary cell selection does not imply scalar edit.

### 9.4 Auto-resolution disclosure

Design contract. If a value is auto-resolved, the user MUST be able to tell it was auto-resolved, inspect the match reason when `alias_text` is present in `chip_state_input_v1`, and correct it through the same surface or inspector.

Design contract. Auto-resolution disclosure remains in a compact same-sheet layout region until successful correction/reversion or authoritative evidence establishes that the same source-bound mention no longer requires it (Core 03 §12.5). Review does not dismiss disclosure; seeing a row does not authorize fading. The chip state MUST remain marked as `auto_resolved` until the underlying resolution state changes.

Design contract. That region sits at the block end of the work area. Its
arrival, growth and removal move no grid row; the grid gives up block
size at its end under §8.4.

## 10. Collaboration, save state, presence, and conflict design

### 10.1 Save-state input schema and labels

Core restatement. The compact workbook save-state presentation uses exactly `Syncing`, `Saved`, or `Conflict`; ambient collaboration state does not change the mapping. Owner: `03_workbook_interaction_collaboration_and_workflows.md` §4.2, REQ-03-089.

Design contract. `save_state_input_v1` MUST use the schema below before the save-state algorithm runs.

| Field | Type | Required | Null permitted | Default on omission | Invalid behavior |
| --- | --- | ---: | ---: | --- | --- |
| `same_field_conflict_count` | non-negative integer | yes | no | none | Validation fails. |
| `queue_overflow_refused` | boolean | yes | no | none | Validation fails. |
| `non_retryable_replay_failure` | boolean | yes | no | none | Validation fails. |
| `client_txn_conflict_blocked` | boolean | yes | no | none | Validation fails. |
| `in_flight_workbook_mutation_count` | non-negative integer | yes | no | none | Validation fails. |
| `pending_queue_size` | non-negative integer | yes | no | none | Validation fails. |
| `replay_paused_for_recovery` | boolean | yes | no | none | Validation fails. |
| `reauthentication_required_for_replay` | boolean | yes | no | none | Validation fails. |
| `secondary_message_text` | string | no | no | no secondary message | Validation fails only if non-string. |

Design contract. The status strip MUST show exactly one primary save-state label selected by the algorithm below.

```pseudocode
select_primary_save_label(state):
  validate state as save_state_input_v1
  if state.client_txn_conflict_blocked == true:
    return Conflict
  if state.queue_overflow_refused == true:
    return Conflict
  if state.same_field_conflict_count > 0:
    return Conflict
  if state.non_retryable_replay_failure == true:
    return Conflict
  if state.in_flight_workbook_mutation_count > 0:
    return Syncing
  if state.pending_queue_size > 0:
    return Syncing
  if state.replay_paused_for_recovery == true:
    return Syncing
  if state.reauthentication_required_for_replay == true:
    return Syncing
  return Saved
```

Design contract. `Conflict` has precedence over `Syncing`. Presence MUST NOT change the primary save label. A secondary message MAY describe lower-priority state. Omission behavior: absence of the secondary message MUST NOT change the primary label. For same-field conflicts, any ordinary visible secondary message MUST summarize the affected count in user-facing language and MUST NOT use `record_id`, `field_key`, `conflict_token`, route names, or raw error text as its primary copy.

Design contract. While the selected secondary row's activation target lies in Recovery, the primary status consists of its label and the quiet command `Review recovery` after it, in every band that shows the label, and the label itself is text. The command is the one entry point to that target, and activating it moves focus there: the transaction-recovery panel of §10.5 when `client_txn_conflict_blocked=true`, the first resolver by stable conflict-queue order for a same-field conflict, the refused work for overflow, the blocked edit for another terminal failure, and the waiting refresh for a refresh that blocks replay. The command does not change the primary label.

| Label | Visual treatment | Required accessible representation |
| --- | --- | --- |
| `Syncing` | Subtle spinner or pending marker plus label. | Text label and state description. |
| `Saved` | Text label only by default; no celebratory animation. | Text label. |
| `Conflict` | Conflict semantic marker, followed by `Review recovery`. | Text label, affected count when `same_field_conflict_count` is greater than zero, and action path. |

Design contract. The footer status landmark MUST allocate one primary save label
and zero or one secondary message for the active `sheet_ref`. The presence
summary with deterministic `+N` overflow belongs in the incident bar under
§7.5; it MUST NOT displace footer navigation or save state. Queue size MUST NOT
occupy another visible status slot. The accessible primary description MAY include queue size; omission of queue size is conformant when the secondary message already communicates queued or blocked work.

Design contract. Secondary-message selection MUST use the first applicable row in this table. A workbook-global blocker is eligible on every active surface. A surface-local candidate is eligible only when its exact `sheet_ref` equals the active `sheet_ref`.

| Priority | Candidate | Required message target | Status activation target |
| ---: | --- | --- | --- |
| `1` | Incident authorization is uncertain. | Access-check summary: access is being confirmed and unsaved work is kept; after a failed check, checking continues. | Incident access notice after a failed check; none while checking. |
| `2` | FIFO blocker has `client_txn_conflict`. | Exact same-surface recovery summary. | Transaction-recovery panel. |
| `3` | Pending queue refused its 65th unit. | Overflow summary; existing 64 units remain retained. | The refused work in Recovery. |
| `4` | One or more same-field conflicts exist on the active surface. | User-facing affected-count summary. | First resolver by stable conflict-queue order. |
| `5` | Another terminal replay failure blocks FIFO progress. | Safe terminal-failure summary. | The blocked edit in Recovery. |
| `6` | Replay is paused for authentication. | Reauthentication-required summary. | Session recovery entry. |
| `7` | Active-surface refresh blocks replay. | Refresh-wait summary. | The waiting refresh in Recovery. |
| `8` | Active-surface or workbook mutation is queued or in flight. | Sync progress summary. | No activation target. |
| none | No candidate applies. | No secondary message. | No activation target. |

Design contract. The incident-access candidate is workbook-global. It applies
from the start of an uncertainty episode until an observation settles it,
whether or not work is pending. The authentication row applies only while
replay waits for account-session recovery; uncertain incident authorization
alone does not select it. The footer status stays silent; §14.2 owns the
announcements.

Design contract. Base and narrow modes expose primary and secondary footer
status and incident-bar presence. Compact mode preserves primary status and an
accessible secondary summary, with reduced incident-bar presence. While
`Review recovery` shows there, the footer also shows the secondary message and
holds no presence summary, and the message shortens before footer navigation
gives up any of its labels. Below desktop and safe fallback preserve primary
status whenever work is retained; secondary visual detail and presence are
omitted before primary status. While `Review recovery` shows, the secondary
message stays in these modes too, on a line of its own where the label and the
command leave it no room.

### 10.2 Presence input schema

Design contract. `presence_input_v1` MUST use the schema below before presence rendering.

| Field | Type | Required | Null permitted | Default on omission | Invalid behavior |
| --- | --- | ---: | ---: | --- | --- |
| `connection_id` | stable ID string | yes | no | none | Validation fails. |
| `user_id` | stable ID string | yes | no | none | Validation fails. |
| `display_name` | string | yes | no | none | Validation fails. |
| `mode` | `editing`, `viewing`, or `idle` | yes | no | none | Validation fails. |
| `observed_at` | UTC instant | yes | no | none | Validation fails. |
| `expires_at` | UTC instant | yes | no | none | Validation fails. |
| `sheet_ref` | owner public shape | yes | no | none | Validation fails. |
| `record_id` | stable ID string | no | yes | null | Validation fails only if non-string and non-null. |
| `field_key` | stable field key string | no | yes | null | Validation fails only if non-string and non-null. |

Design contract. Presence timestamp comparisons MUST use UTC instants. A presence with `expires_at <= now` is expired and MUST NOT render. `display_name` comparison uses Unicode NFC, then code-point ascending. Equal sort keys fall through to `connection_id` ascending. Unknown modes are invalid and MUST NOT be silently rendered as another mode.

### 10.3 Presence rendering

Design contract. Presence MUST render at header, row, and cell levels according to this capacity table.

| Scope | Capacity | Overflow label | Required source key |
| --- | ---: | --- | --- |
| Header | 5 unique users | `+N` where `N` is hidden unique users. | Exact `sheet_ref` match. |
| Row | 3 unique users | `+N` where `N` is hidden unique users. | Exact `record_id` match. |
| Cell | 2 unique users | `+N` where `N` is hidden unique users. | Exact `record_id` and `field_key` match with `mode='editing'`. |

Core restatement. `focused` is not a public presence mode. Row focus is derived
from a materialized `record_id`; same-cell editing additionally requires the
matching writable `field_key` and `mode='editing'`. Owner: Core 01 §3.3.10 and
Core 03 §4.3. For presentation priority and labels, `viewing` with a row anchor
is `focused`; `idle` remains `idle`. Unknown wire modes are rejected.

Design contract. Presence ordering MUST use this algorithm independently after
exact sheet and row/cell scope matching and current-connection exclusion:

```pseudocode
order_presence(presences, now):
  candidates = [p for p in presences where p.expires_at > now]
  dedupe_key = tuple(p.user_id, p.mode, p.record_id, p.field_key)
  keep the candidate with latest observed_at for each dedupe_key
       breaking ties by display_name Unicode NFC code-point ascending
       then exact connection_id code-point ascending
  sort by mode_priority(editing=1, focused=2, viewing=3, idle=4)
       then observed_at descending
       then display_name Unicode NFC code-point ascending
       then connection_id ascending
  return sorted candidates
```

Design contract. Normalization is for name comparison only and MUST NOT
overwrite source names or stable identifiers. Compact display takes the first
representative per exact `user_id` within that scope, then applies capacity.
Header user collapse MUST NOT remove a connection from row/cell candidates.
Renewal of expiry alone MUST NOT change observation ordering or imply new
activity. Current-connection exclusion does not exclude other connections of
the same account; presence is ambient, not an account/session directory.

Design contract. If the same user has multiple visible presence states in one scope, the highest-priority mode wins for compact avatar display. Detailed expansion MAY list all non-expired connections. Omission behavior: omission of detailed expansion is conformant when compact display and overflow count remain correct.

### 10.4 Same-field conflict design

Core restatement. A same-field conflict remains unresolved until an analyst explicitly chooses a resolution, and same-field edits MUST NOT silently overwrite each other. Owner: `03_workbook_interaction_collaboration_and_workflows.md` §3.2 through §3.3.

Design contract. Same-field conflict UI MUST satisfy the table below.

| UI element | Required behavior |
| --- | --- |
| Conflicted cell | Shows conflict marker, preserves saved value visibility, and exposes resolver entry point. |
| Local draft | Preserved as client-local unsaved work until explicit resolution or clear action. |
| Resolver | Shows saved value, local draft, base value when present in owner payload, suggested merge when present, and explicit actions. |
| Save label | Remains `Conflict` while unresolved local conflict exists. |
| Focus restoration | Closing returns to the invoker, then the originating cell or active-surface fallback when available. Removal of the selected conflict during interaction keeps focus in the recovery list; background settlement does not move focus. |
| Non-conflicting work | Other rows and cells remain editable only when the active Core 03 writeability and concurrency contract permits editing for those rows and cells. |

Design contract. Same-field conflict resolution controls MUST NOT use primary accent fill. Destructive discard actions MUST use destructive styling and label text.

### 10.5 Client transaction recovery

Core restatement. A confirmed `client_txn_conflict` is an idempotency-key collision, not a same-field data conflict. It uses the local pending-queue recovery path and MUST NOT open the same-field resolver unless a re-keyed retry later receives a structured `same_field_conflict`. Owner: `03_workbook_interaction_collaboration_and_workflows.md` §4.4, REQ-03-301 through REQ-03-302.

The expanded action panel opens only through explicit recovery activation. While
it is detached, the status strip's statement and its `Review recovery` command
are the visible same-surface notice, including when another recovery item is
selected, and no work-area notice repeats them. Arrival never replaces that item
or steals focus.

Design contract. The recovery panel is a same-surface non-modal notice in the workbook work area. It does not move focus when it appears. Its heading is `Queued edits`; it provides a safe user-facing explanation without raw transaction IDs, routes, tokens, payloads, stack paths, or server implementation terms. For `client_txn_conflict`, controls appear in this tab order:

1. `Retry with a new request ID`, using secondary-action styling.
2. `Discard blocked edit`, using destructive text and border styling.

Design contract. Both controls remain ordinary keyboard-operable buttons and disable immediately after activation until the transition changes the panel state. The panel uses a polite live announcement for the safe failure message. A terminal replay failure that is not `client_txn_conflict` MAY show only `Discard blocked edit`; it MUST NOT show re-key retry. Successful retry or discard removes the recovery panel and returns the save-state presentation to its state-machine-derived label without a celebratory transition.

### 10.6 Initial-loading timing

Design contract. An initial-load generation is identified by the active surface identity plus a stable loader-supplied generation key. The immediate blocking state displays `Loading <surface label>…`. After exactly `2,000ms` of monotonic elapsed time in the same generation, it displays `Still loading this surface` and announces that sentence once with polite priority.

Design contract. A generation-key change resets the elapsed time. Transition to `ready`, `refreshing`, `empty`, `filtered_empty`, `stale_error`, `unavailable`, or `permission_denied` cancels the timer. The delayed sentence MUST NOT create a retry action or imply failure. A retry exists only after the typed load operation fails.

### 10.7 Transient confirmation timing

Design contract. An actionless transient confirmation receives exactly `5,000ms` of cumulative visible, unpaused time. Monotonic elapsed time advances only while the document is visible, the pointer is outside the message, and keyboard focus is outside the message. Pointer hover, focus within, and `document.hidden=true` pause the clock. Removing every pause condition resumes the remaining duration without reset.

Design contract. A message with a still-valid action MUST remain until its state changes or the user dismisses it. Error, progress, authentication, conflict, unavailable, and unresolved critical messages MUST NOT use automatic dismissal. Actionless confirmations use polite announcement priority.

### 10.8 Error-presentation mapping

Design contract. Error presentation MUST be selected from a typed error code or operation family and the presence of previously authorized materialization. Human message text MUST NOT select the family. The mapping below is exhaustive for the current design contract.

| Error family | Presentation locus | Data retention | Actions | Focus effect | Live behavior |
| --- | --- | --- | --- | --- | --- |
| `local_validation` | Affected editor or cell. | Retain committed value and exact local draft. | Correct value; cancel draft. | No automatic move. | Assertive. |
| `same_field_conflict` | Cell marker and same-surface resolver. | Retain saved and unsaved values. | Owner-declared resolution actions. | Move only after activation; use §10.4 recovery focus restoration. | Assertive. |
| `client_txn_conflict` | Same-surface non-modal recovery panel. | Retain blocker and later FIFO units. | `Retry with a new request ID`; `Discard blocked edit`. | No automatic move. | One polite announcement. |
| `terminal_replay_failure` | Affected cell marker, status secondary and Recovery. | Retain committed value, exact submitted draft and later FIFO units. | Correct from the cell; `Discard blocked edit`. | No automatic move; activating the cell or its Recovery entry moves focus. | Assertive, once per rejection. |
| `queue_overflow` | Status secondary with `Review recovery`, and the refused work in Recovery. | Retain 64 units and refuse the 65th. | Enter recovery. | No automatic move. | Assertive. |
| `stale_refresh` | Non-blocking grid and status. | Retain previously authorized materialization. | `Retry`. | Preserve selection and focus. | Assertive. |
| `initial_load_failure` | Blocking grid state. | Retain no fabricated rows. | `Retry` after failure. | Do not focus the action automatically. | Assertive. |
| `scope_limit_refusal` | The controls that set the refused request's scope, and the region its result would fill. | Retain the refused request's draft and any previously accepted result. | Open the controls that narrow the request, where it has any; no `Retry`. | No automatic move. | Assertive. |
| `authentication_required` | Same-surface session recovery notice. | Retain local unsent work and previously authorized materialization. | Reauthenticate. | No automatic move. | Assertive. |
| `permission_or_incident_access_loss` | Authenticated root. | Clear protected materialization before navigation. | Return to authenticated root. | Focus `Incidents` heading. | Assertive. |
| `incident_authorization_uncertain` | Workbook status area while the incident's access is checked; same-surface notice after a failed check. | Conceal protected rows, previews, inspectors and authoring; retain previously authorized materialization, local unsent work, retained drafts and their presentation attachment for restoration. | None while checking; `Retry` after a failed check. | Concealment follows §12.7; restoration moves no focus. | Polite when checking begins; assertive once when a check fails. |
| `extension_unavailable` | Ordinary Base startup fallback. | Clear extension state; preserve Base state. | Run Base fallback. | Focus selected Base surface heading. | Assertive. |
| `evidence_preview_blocked` | Inspector-local state. | Retain authorized metadata without preview bytes. | Download only when separately authorized. | Preserve focus. | Polite. |
| `unknown_future_error` | Blocking, stale, or operation-local locus selected from typed operation family and authorized-materialization state. | Retain only data still verified as authorized; clear protected data when authorization is unknown. | No destructive action. | No automatic move. | Assertive. |

Design contract. A rejection that arrives after its editor closed uses the row
of its family with the cell as locus: `same_field_conflict` for a conflict, and
`terminal_replay_failure` for validation, stale-target and other terminal
rejection. `local_validation` remains the family of a commit refused before
admission, whose editor is still attached. None of the three moves focus when
it arrives.

Core restatement. A validated `503 service_unavailable` qualifies the affected
operation's presentation as temporarily unavailable with a retry path.
A refused retry leaves an earlier unconfirmed write unresolved. Owner is
Core 03 REQ-03-086a and REQ-03-301, with Core 01 §3.3.6 and REQ-01-702.

Core restatement. Uncertain incident authorization suspends the incident's protected work until one authoritative observation settles it, and restoration exposes retained work in place without moving focus. Owner: `03_workbook_interaction_collaboration_and_workflows.md` §4.4, REQ-03-100.

Design contract. Restoration from `incident_authorization_uncertain` under the same role MUST announce nothing beyond the existing save-state presentation. A changed role uses the existing read-only presentation.

Design contract. Unknown errors MUST NOT expose stack traces, SQL, routes, storage identifiers, raw transaction identifiers, tokens, or payloads. They MUST NOT invent retry, discard, reset, or delete actions.

## 11. Evidence design

### 11.1 Evidence dimensions

Core restatement. Evidence record lifecycle and object blob upload state are separate owner machines. `object_blobs.upload_state` is not the user-facing evidence lifecycle, and an evidence record is valid with no blob. Owner: `02_domain_model_schema_and_history.md` §13; `03_workbook_interaction_collaboration_and_workflows.md` §8.

Design contract. Evidence rendering MUST keep three independent dimensions separate.

| Dimension | Closed UI values | Source owner |
| --- | --- | --- |
| Evidence lifecycle | `requested`, `pending_receipt`, `received`, `available`, `quarantined`, `released`, `inconsistent` | Core 02 §13. |
| Upload-slot overlay | `none`, `pending_upload_slot`, `failed_upload_slot`, `quarantined_upload_slot` | Core 03 §8 and Core 02 §13. |
| Preview capability | `previewable`, `download_only`, `unsupported_preview`, `access_blocked`, `not_applicable` | Core 01 and Core 04 evidence-access owners. |

Design contract. Evidence count MUST count evidence records, not pending blob slots. A `pending_upload_slot` alone MUST NOT increment evidence count.

### 11.2 Evidence UI validity algorithm

Design contract. Evidence UI validity MUST be classified by this deterministic algorithm for every lifecycle × upload overlay × preview capability combination.

```pseudocode
classify_evidence_ui(lifecycle, upload_overlay, preview_capability):
  if lifecycle not in evidence_lifecycle_values: return invalid_owner_state
  if upload_overlay not in upload_overlay_values: return invalid_owner_state
  if preview_capability not in preview_capability_values: return invalid_owner_state

  if lifecycle == inconsistent: return owner_repair_state
  if upload_overlay == quarantined_upload_slot: return owner_repair_state
  if lifecycle == quarantined: return valid_nonpreviewable
  if preview_capability == access_blocked: return valid_nonpreviewable

  if lifecycle in [requested, pending_receipt]:
    if preview_capability != not_applicable: return invalid_owner_state
    if upload_overlay in [pending_upload_slot, failed_upload_slot]: return valid_nonpreviewable
    return valid_nonpreviewable

  if lifecycle == received:
    if preview_capability == previewable: return valid_renderable
    if preview_capability in [download_only, unsupported_preview, not_applicable]: return valid_nonpreviewable
    return invalid_owner_state

  if lifecycle in [available, released]:
    if preview_capability == not_applicable: return invalid_owner_state
    if preview_capability == previewable: return valid_renderable
    return valid_nonpreviewable
```

Design contract. The classification values MUST render according to this table.

| Classification | Required rendering | Permitted actions |
| --- | --- | --- |
| `valid_renderable` | Render lifecycle label, evidence count, preview affordance, and download affordance when owner behavior permits download. | Preview and download controls follow owner access result. |
| `valid_nonpreviewable` | Render lifecycle or upload state and suppress preview. If download is blocked, show the blocked reason inline. | Download only when owner access result permits it. |
| `owner_repair_state` | Render inconsistent, quarantined, or repair-needed state without inventing a design-local repair route. | No preview; download suppressed unless owner behavior explicitly permits. |
| `invalid_owner_state` | Render owner-supplied error or unavailable state and mark fixture evidence failed when this appears in a valid fixture. | No preview; no design-local repair action. |
| `not_representable_by_design` | Must not appear in design fixtures. | No actions. |

Design contract. The lifecycle compatibility table below constrains the algorithm.

| Lifecycle | Valid preview capability | Valid upload overlays | Invalid combinations |
| --- | --- | --- | --- |
| `requested` | `not_applicable` only | `none`, `pending_upload_slot`, `failed_upload_slot` | Any previewable or downloadable preview state. |
| `pending_receipt` | `not_applicable` only | `none`, `pending_upload_slot`, `failed_upload_slot` | Any previewable or downloadable preview state. |
| `received` | `previewable`, `download_only`, `unsupported_preview`, `not_applicable`, `access_blocked` | All overlay values except `quarantined_upload_slot` unless owner state identifies repair. | Quarantined overlay without owner repair state. |
| `available` | `previewable`, `download_only`, `unsupported_preview`, `access_blocked` | All overlay values except `quarantined_upload_slot` unless owner state identifies repair. | `not_applicable`. |
| `released` | `previewable`, `download_only`, `unsupported_preview`, `access_blocked` | `none` only unless owner state identifies repair. | `not_applicable`; pending or failed upload overlay. |
| `quarantined` | `access_blocked` or `not_applicable` | `none`, `quarantined_upload_slot` | `previewable`, `download_only`, `unsupported_preview`. |
| `inconsistent` | Any preview capability value | Any upload overlay value | None; classification is always `owner_repair_state`. |

### 11.3 Evidence preview and download

Design contract. Preview and download affordances MUST be visually distinct. Preview MUST NOT silently fall back to download.

Design contract. Blocked preview states MUST show the blocker inline at the Evidence row, evidence chip, or inspector Evidence section. The workbook shell MUST remain visible.

Design contract. A preview action MUST NOT expose raw object-store URL text to the user. If a same-origin handle path is shown for diagnostics, it MUST be secondary metadata and MUST NOT become the visible evidence identity.

### 11.4 Evidence density

Design contract. Evidence badges in dense grid cells MUST show count plus highest-priority state marker. Priority order is `inconsistent`, `quarantined`, `access_blocked`, `failed_upload_slot`, `pending_upload_slot`, `available`, `released`, `received`, `pending_receipt`, `requested`.

Design contract. If a row has more evidence records than visible badge capacity, the badge MUST show the visible count and an inspectable overflow path with accessible name `Evidence, <total count> records`.

Design clarification. Timeline file feedback remains local to the work area.
One compact summary distinguishes owner-issued needs-attention, in-progress and
completed counts. Completion requires an accepted or authoritatively present
attachment and complete display refresh; absent attention or inactivity alone
is not success. Uncertainty and retained stopped work remain unfinished.
Admission rejection is immediately visible. An explicitly opened inline detail
region uses the existing quarter-work-area ceiling and internal scrolling.
Unfinished work precedes separately collapsed completed history; additional
completed files change the count, not resting viewport consumption. Details
preserve filename, original source, stage and every permitted recovery action.
Completed detail omits discard. There is no notice-dismissal or suppression store;
collapsing never stops work, acknowledges uncertainty, drops a File or receipt,
or dispatches a request. Core 03 §8.1 retains operation ownership.

## 12. Component contracts

### 12.1 Component variant matrix

Design contract. The component variant matrix below is exhaustive for required component families in this revision.

| Component family | Required variants |
| --- | --- |
| Button | `primary`, `secondary`, `quiet`, `danger`, `ghost`, `selected`, `disabled`, `loading`. |
| Icon button | `default`, `selected`, `danger`, `disabled`, `loading`. |
| Tab | `default`, `selected`, `disabled`. |
| Text input/editor | `default`, `focused`, `invalid`, `read_only`, `dirty`, `disabled`. |
| Chip | `neutral`, `unresolved`, `resolved`, `auto_resolved`, `dismissed`, `conflict`, `selected`, `disabled`. |
| Menu item | `default`, `focused`, `selected`, `disabled`, `destructive`. |
| Inspector section | `default`, `empty`, `loading`, `error`, `dirty`. |
| Toast | `info`, `success`, `warning`, `error`, `undoable`. |
| Dialog | `standard`, `destructive`, `blocking`, `safe_cancel`. |
| Banner/inline message | `info`, `warning`, `error`, `success`. |

Design contract. Hover and pressed are pointer states of a variant, not
variants. §12.2 gives them.

Design contract. A single-line text field, a multiline text field and a
native select are instances of the Text input/editor family when they stand
as a control of their own in a form, a bar, a panel or the inspector. Each
takes that family's variants and, from the `text_input` rows of §12.2,
their visual properties, accessible state, focusability and precedence. A
select's activation chooses an option. Two editors are not instances and
take their box from the content they edit: a grid-mode cell editor under
§3.9, and an editor on the slide canvas under §13.2. A checkbox, a radio
button and a file chooser are not instances of this family.

Design contract. The command that opens and closes a native disclosure is an
instance of the Button family. It is `quiet`. In a bar that holds `secondary`
commands it is `secondary`. From its variant's rows of §12.2 it takes its
visual properties, pointer states, focus indicator, focusability and
precedence, and its activation opens or closes its region. It shows the
browser's disclosure marker before its label, and that marker is its only cue
of open and closed. Its region takes no paint from it.

### 12.2 Component-state property matrix

Design contract. Every required component state MUST map to visual properties, accessible state, activation, focusability, motion, and precedence through this matrix.

Design contract. The focusability value `conditional_action_focus` means the component instance MUST be `tabbable` when it renders a visible user-triggered action and MUST be `programmatic_only` when it renders information only. The focus-indicator value `conditional_action_focus_indicator` means `{components.focus-ring.border}` for the same visible user-triggered action condition and `none` otherwise.

Design contract. An activation value of `Optional action` means the component instance MAY render no action. Omission behavior: if no action is rendered, the component MUST present information only, MUST NOT enter the tab order except through `conditional_action_focus`, and MUST NOT expose a no-op action.

Design contract. The focusability value `not_focusable` and the
focus-indicator value `none` of a `disabled` row hold while the control
does not hold keyboard focus. A control that enters `disabled` while it
holds keyboard focus MUST remain focusable, MUST show
`{components.focus-ring.border}`, MUST expose `aria-disabled=true` and
MUST block activation until focus departs; from then its row applies in
full. A control in `loading` is outside this rule: its row keeps it
`tabbable` for as long as it loads.

Design contract. A button or icon button that waits for its own request is
in `loading`, also while it exposes `aria-disabled=true` for the activation
its row blocks. One that is unavailable for another reason is in `disabled`.
While both hold, the `loading` row applies until the request ends.

| Component state | Background | Foreground | Border | Focus indicator | Non-color cue | ARIA or accessible state | Activation rule | Focusability | Motion | Precedence |
| --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | ---: |
| `button.primary` | `{components.button-primary.backgroundColor}` | `{components.button-primary.textColor}` | `none` | `{components.focus-ring.border}` | Label text | Accessible name from label | Activates primary action | `tabbable` | `{motion.duration-fast}` | 50 |
| `button.secondary` | `{components.button-secondary.backgroundColor}` | `{components.button-secondary.textColor}` | `{components.button-secondary.border}` | `{components.focus-ring.border}` | Label text | Accessible name from label | Activates secondary action | `tabbable` | `{motion.duration-fast}` | 50 |
| `button.danger` | `{components.button-danger.backgroundColor}` | `{components.button-danger.textColor}` | `none` | `{components.focus-ring.border}` | Destructive label | Accessible name includes destructive verb | Activates destructive confirmation or action | `tabbable` | `{motion.duration-fast}` | 40 |
| `button.ghost` | `transparent` | `{colors.ink-muted}` | `none` | `{components.focus-ring.border}` | Label text | Accessible name from label | Activates low-emphasis action | `tabbable` | `{motion.duration-fast}` | 50 |
| `button.selected` | `{colors.surface-3}` | `{colors.ink}` | `{border.hairline}` | `{components.focus-ring.border}` | Selected marker | `aria-pressed=true` | Switches the declared tool or property | `tabbable` | `{motion.duration-fast}` | 40 |
| `button.disabled` | `{colors.surface-2}` | `{colors.ink-subtle}` | `{border.hairline}` | `none` | Disabled text or state | `aria-disabled=true` | Blocked | `not_focusable` | `none` | 10 |
| `button.loading` | `{colors.surface-2}` | `{colors.ink-muted}` | `{border.hairline}` | `{components.focus-ring.border}` | Pending marker and text | `aria-busy=true` | Blocked until loading clears | `tabbable` | `{motion.duration-fast}` | 20 |
| `icon_button.default` | `transparent` | `{colors.ink-muted}` | `none` | `{components.focus-ring.border}` | Semantic icon ID | Accessible name from §3.11 | Activates declared action | `tabbable` | `{motion.duration-fast}` | 50 |
| `icon_button.selected` | `{colors.surface-3}` | `{colors.ink}` | `{border.hairline}` | `{components.focus-ring.border}` | Selected marker | `aria-pressed=true` for toggle instances; otherwise none | Activates declared action | `tabbable` | `{motion.duration-fast}` | 40 |
| `icon_button.danger` | `transparent` | `{colors.semantic-destructive}` | `none` | `{components.focus-ring.border}` | Destructive icon and name | Accessible name includes destructive verb | Opens confirmation or destructive action | `tabbable` | `{motion.duration-fast}` | 30 |
| `icon_button.disabled` | `transparent` | `{colors.ink-subtle}` | `none` | `none` | Disabled state | `aria-disabled=true` | Blocked | `not_focusable` | `none` | 10 |
| `text_input.default` | `{components.text-input.backgroundColor}` | `{components.text-input.textColor}` | `{components.text-input.border}` | `none` | Label or placeholder | Accessible name from label | Edits text | `tabbable` | `none` | 50 |
| `text_input.focused` | `{components.text-input.backgroundColor}` | `{components.text-input.textColor}` | `{border.focus}` | `{components.focus-ring.border}` | Caret and focus ring | Focused input | Edits text | `tabbable` | `none` | 30 |
| `text_input.invalid` | `{components.text-input.backgroundColor}` | `{colors.ink}` | `2px solid {colors.semantic-conflict}` | `{components.focus-ring.border}` | Error marker and message | `aria-invalid=true` | Edits text until valid | `tabbable` | `none` | 20 |
| `text_input.read_only` | `{colors.surface-2}` | `{colors.ink-muted}` | `{border.hairline}` | `{components.focus-ring.border}` | Read-only marker | `readonly` or `aria-readonly=true` | No mutation | `tabbable` | `none` | 40 |
| `chip.unresolved` | `{components.chip.backgroundColor}` | `{components.chip.textColor}` | `1px dashed {colors.semantic-caution}` | `{components.focus-ring.border}` | `?` or `Unresolved` | Name pattern from §9.2 | Opens resolution path | `conditional_action_focus` | `none` | 20 |
| `chip.resolved` | `{components.chip.backgroundColor}` | `{colors.ink}` | `{components.chip.border}` | `{components.focus-ring.border}` | Canonical label | Name pattern from §9.2 | Opens inspection path | `conditional_action_focus` | `none` | 50 |
| `chip.auto_resolved` | `{components.chip.backgroundColor}` | `{colors.ink}` | `{components.chip.border}` | `{components.focus-ring.border}` | `auto` marker | Name pattern from §9.2 | Opens correction path | `conditional_action_focus` | `none` | 30 |
| `chip.dismissed` | `transparent` | `{colors.ink-muted}` | `{border.hairline}` | `{components.focus-ring.border}` | `dismissed` marker | Name pattern from §9.2 | Opens inspection path only | `conditional_action_focus` | `none` | 40 |
| `chip.conflict` | `{colors.surface-2}` | `{colors.semantic-conflict}` | `1px solid {colors.semantic-conflict}` | `{components.focus-ring.border}` | Text `Conflict` | Name from the label and its field | Opens the same-field resolver | `conditional_action_focus` | `none` | 15 |
| `menu_item.focused` | `{colors.surface-3}` | `{colors.ink}` | `none` | `{components.focus-ring.border}` | Highlight plus text | `none` | Activates item | `tabbable` inside menu | `none` | 30 |
| `menu_item.selected` | `{colors.surface-3}` | `{colors.ink}` | `{border.hairline}` | `{components.focus-ring.border}` | Check or selected text | `aria-selected=true` | Selects item | `tabbable` inside menu | `none` | 30 |
| `toast.warning` | `{colors.surface-2}` | `{colors.ink}` | `1px solid {colors.semantic-caution}` | `conditional_action_focus_indicator` | Warning label | Live-region rule in §14.2 | Optional action | `conditional_action_focus` | `{motion.duration-fast}` | 30 |
| `toast.error` | `{colors.surface-2}` | `{colors.ink}` | `1px solid {colors.semantic-conflict}` | `conditional_action_focus_indicator` | Error label | Live-region rule in §14.2 | Optional action | `conditional_action_focus` | `{motion.duration-fast}` | 20 |
| `dialog.destructive` | `{colors.surface-1}` | `{colors.ink}` | `1px solid {colors.semantic-destructive}` | trapped focus | Destructive title and action label | `role=dialog`; destructive action named | Explicit confirmation | focus trapped | `{motion.duration-fast}` | 10 |
| `icon_button.loading` | `transparent` | `{colors.ink-muted}` | `none` | `{components.focus-ring.border}` | Pending marker and accessible name | `aria-busy=true` | Blocked until loading clears | `tabbable` | `{motion.duration-fast}` | 20 |
| `text_input.dirty` | `{components.text-input.backgroundColor}` | `{components.text-input.textColor}` | `1px dashed {colors.semantic-caution}` | `{components.focus-ring.border}` | Dirty marker | Described by pending or unsaved text | Edits text | `tabbable` | `none` | 35 |
| `text_input.disabled` | `{colors.surface-2}` | `{colors.ink-subtle}` | `{border.hairline}` | `none` | Disabled state text | `aria-disabled=true` | No mutation | `not_focusable` | `none` | 10 |
| `chip.neutral` | `{components.chip.backgroundColor}` | `{components.chip.textColor}` | `{components.chip.border}` | `{components.focus-ring.border}` | Text label | Accessible name from label | Opens inspection path for action-bearing chip; otherwise information-only | `conditional_action_focus` | `none` | 60 |
| `chip.selected` | `{colors.surface-3}` | `{colors.ink}` | `{border.strong}` | `{components.focus-ring.border}` | Selected marker | `aria-selected=true` or selected text | Selects or opens declared action | `tabbable` | `none` | 30 |
| `chip.disabled` | `{colors.surface-2}` | `{colors.ink-subtle}` | `{border.hairline}` | `none` | Disabled text | `aria-disabled=true` | Blocked | `not_focusable` | `none` | 10 |
| `menu_item.default` | `{colors.surface-1}` | `{colors.ink}` | `none` | `none` | Item text | Accessible name from item text | Activates item | `tabbable` inside menu | `none` | 50 |
| `menu_item.disabled` | `{colors.surface-1}` | `{colors.ink-subtle}` | `none` | `none` | Disabled item text | `aria-disabled=true` | Blocked | `not_focusable` | `none` | 10 |
| `menu_item.destructive` | `{colors.surface-1}` | `{colors.semantic-destructive}` | `none` | `{components.focus-ring.border}` | Destructive verb text | Accessible name includes destructive verb | Opens confirmation or destructive action | `tabbable` inside menu | `none` | 20 |
| `inspector_section.default` | `transparent` | `{colors.ink}` | `none` | `{components.focus-ring.border}` | Section heading | Heading and region label | Expands, collapses, or focuses section controls | `conditional_action_focus` | `none` | 50 |
| `inspector_section.empty` | `transparent` | `{colors.ink-muted}` | `none` | `none` | Empty text | Empty message text | Optional action | `conditional_action_focus` | `none` | 60 |
| `inspector_section.loading` | `transparent` | `{colors.ink-muted}` | `none` | `none` | Loading text | `aria-busy=true` | Blocked | `programmatic_only` | `{motion.duration-fast}` | 20 |
| `inspector_section.error` | `transparent` | `{colors.semantic-conflict}` | `none` | `{components.focus-ring.border}` | Error text | Error message text | Optional action | `conditional_action_focus` | `none` | 10 |
| `inspector_section.dirty` | `transparent` | `{colors.ink}` | `1px dashed {colors.semantic-caution}` | `{components.focus-ring.border}` | Dirty marker | Described by unsaved state text | Section controls remain usable | `conditional_action_focus` | `none` | 30 |
| `toast.info` | `{colors.surface-2}` | `{colors.ink}` | `1px solid {colors.semantic-info}` | `conditional_action_focus_indicator` | Info label | Live-region rule in §14.2 | Optional action | `conditional_action_focus` | `{motion.duration-fast}` | 50 |
| `toast.success` | `{colors.surface-2}` | `{colors.ink}` | `1px solid {colors.semantic-success}` | `conditional_action_focus_indicator` | Success label | Live-region rule in §14.2 | Optional action | `conditional_action_focus` | `{motion.duration-fast}` | 50 |
| `toast.undoable` | `{colors.surface-2}` | `{colors.ink}` | `{border.hairline}` | `conditional_action_focus_indicator` | Undo action text | Accessible undo action | Activates undo action while present | `tabbable` | `{motion.duration-fast}` | 30 |
| `dialog.standard` | `{colors.surface-1}` | `{colors.ink}` | `{border.strong}` | trapped focus | Dialog title | `role=dialog`; title labels dialog | Explicit action or safe cancel | focus trapped | `{motion.duration-fast}` | 50 |
| `dialog.blocking` | `{colors.surface-1}` | `{colors.ink}` | `1px solid {colors.semantic-caution}` | trapped focus | Blocking explanation | `role=dialog`; blocking reason described | Blocked until required action is satisfied | focus trapped | `{motion.duration-fast}` | 5 |
| `dialog.safe_cancel` | `{colors.surface-1}` | `{colors.ink}` | `{border.strong}` | trapped focus | Safe cancel button | Safe cancel accessible name | Cancels without committing | focus trapped | `none` | 30 |
| `banner_inline.info` | `{colors.surface-2}` | `{colors.ink}` | `1px solid {colors.semantic-info}` | `conditional_action_focus_indicator` | Info marker and text | Info text or region label | Optional action | `conditional_action_focus` | `none` | 50 |
| `banner_inline.warning` | `{colors.surface-2}` | `{colors.ink}` | `1px solid {colors.semantic-caution}` | `conditional_action_focus_indicator` | Warning marker and text | Warning text or region label | Optional action | `conditional_action_focus` | `none` | 20 |
| `banner_inline.error` | `{colors.surface-2}` | `{colors.ink}` | `1px solid {colors.semantic-conflict}` | `conditional_action_focus_indicator` | Error marker and text | Error text or region label | Optional action | `conditional_action_focus` | `none` | 10 |
| `banner_inline.success` | `{colors.surface-2}` | `{colors.ink}` | `1px solid {colors.semantic-success}` | `conditional_action_focus_indicator` | Success marker and text | Success text or region label | Optional action | `conditional_action_focus` | `none` | 50 |
| `button.quiet` | `{components.button-quiet.backgroundColor}` | `{components.button-quiet.textColor}` | `none` | `{components.focus-ring.border}` | Label text | Accessible name from label | Activates routine command | `tabbable` | `{motion.duration-fast}` | 50 |
| `tab.default` | `transparent` | `{components.tab.textColor}` | `none` | `{components.focus-ring.border}` | Label text | `aria-selected=false` in a tablist; otherwise none | Selects the surface or section | `tabbable` through the group's roving focus | `{motion.duration-fast}` | 50 |
| `tab.selected` | `transparent` | `{components.tab.selectedTextColor}` | Block-end `{components.tab.selectedIndicator}` | `{components.focus-ring.border}` | Selected indicator rule | `aria-selected=true` in a tablist; `aria-current` for a location button | No change on activation | `tabbable` through the group's roving focus | `{motion.duration-fast}` | 40 |
| `tab.disabled` | `transparent` | `{colors.ink-subtle}` | `none` | `none` | Disabled state and reason | `aria-disabled=true` | Blocked | `not_focusable` | `none` | 10 |

Design contract. Component states not listed in the matrix are invalid in required fixtures unless a later design revision adds a row.

Design contract. A menu's surface paints `{colors.surface-1}`. That is
the background the `menu_item.default`, `menu_item.disabled` and
`menu_item.destructive` rows name: the item itself paints no fill at
rest.

Design contract. Hover and pressed are pointer states of the rows above. Every
enabled button, icon button, tab, menu item and action-bearing chip MUST change
its background or foreground on hover and on press, from the table below. Every
other property is inherited from the base row. A selected control whose resting
background is `{colors.surface-3}` uses `{colors.surface-4}` for both states.
Pressed applies while a pointer button or an activating key is held.

| Base rows | Hover background | Hover foreground | Pressed background | Pressed foreground |
| --- | --- | --- | --- | --- |
| `button.primary` | `{components.button-primary.hoverBackgroundColor}` | Inherited | `{components.button-primary.pressedBackgroundColor}` | Inherited |
| `button.secondary`; action-bearing `chip.*` | `{components.button-secondary.hoverBackgroundColor}` | `{colors.ink}` | `{components.button-secondary.pressedBackgroundColor}` | `{colors.ink}` |
| `button.quiet`; `button.ghost`; `icon_button.default` | `{components.button-quiet.hoverBackgroundColor}` | `{components.button-quiet.hoverTextColor}` | `{components.button-quiet.pressedBackgroundColor}` | `{components.button-quiet.hoverTextColor}` |
| `button.danger`; `icon_button.danger`; `menu_item.destructive` | `{components.button-danger.hoverBackgroundColor}` | Inherited | `{components.button-danger.pressedBackgroundColor}` | `{components.button-danger.pressedTextColor}` |
| `tab.default`; `tab.selected` | `{components.tab.hoverBackgroundColor}` | `{components.tab.selectedTextColor}` | `{components.tab.pressedBackgroundColor}` | `{components.tab.selectedTextColor}` |
| `menu_item.default` | `{components.menu-item.hoverBackgroundColor}` | Inherited | `{components.menu-item.pressedBackgroundColor}` | Inherited |

Design contract. Pointer states MUST be declared once, in the shared control
layer, as rules keyed by family, tone and state. A component MUST NOT set a
resting background, foreground or border on an interactive control in a way
that a state rule cannot override. Hover styling applies only where the primary
input supports hover. Disabled and loading controls show neither state.

Design contract. A control that arms a tool, or that switches a property of the
selection on and off, is a toggle button: `button.selected` or
`icon_button.selected` with `aria-pressed`. It MUST NOT use the tab family,
which selects a surface or a section.

Design contract. The transitioned properties are background color, border color
and text color, with `{motion.duration-fast}` and `{motion.easing-standard}`.
Focus indicators appear without a transition. Reduced-motion mode follows §6.3.

### 12.3 Compound-state precedence

Design contract. Compound component states MUST resolve through this precedence table.

| Combination | Required winner | Required co-display |
| --- | --- | --- |
| `disabled + hover` | `disabled` | No hover visual. |
| `loading + active` | `loading` | Active visual suppressed. |
| `focus_visible + conflicted` | `conflicted` primary | Focus ring co-displays. |
| `invalid + pending` | `invalid` primary | Pending marker MAY appear as secondary marker. Omission behavior: pending marker omission is conformant when invalid state and accessible message remain. |
| `destructive + disabled` | `disabled` primary | Destructive text MAY remain only if contrast passes. Omission behavior: destructive text omission is conformant when disabled state and accessible name remain. |
| `hover + focus_visible` | Both | Focus ring co-displays with the hover fill. |
| `pressed + hover` | `pressed` | Hover fill replaced. |
| `loading + hover` | `loading` | No hover visual. |
| `loading + disabled` | `loading` | Pending marker. `aria-disabled=true` stays exposed with `aria-busy=true`, and activation stays blocked. |
| `selected + hover` | `selected` primary | Hover fill from §12.2; the selected cue remains. |
| `selected + disabled` | `disabled` primary | Disabled background and text; the selected indicator or weight remains. |

Design contract. `active` in this table is the pressed state of §12.2.

### 12.4 Buttons

Design contract. Inspector field actions MUST remain discoverable at rest and
use a quiet token-backed treatment, with targets at least 28×28 CSS px. Copy
and Edit are icon buttons with their §3.11 accessible names and a tooltip under
§8.3A, and reserve no label column. Every other field action keeps enough width
for its complete label. Default dock controls use §8.3A’s 32-pixel height;
28 pixels remains only the dense field-action minimum. Focus, disabled, pending
and hover remain distinct.
Density comes from alignment and spacing, not smaller text.

Design contract. Primary buttons MUST use `{components.button-primary}`. Secondary buttons MUST use `{components.button-secondary}`. Destructive buttons MUST use `{components.button-danger}` or a destructive dialog action row in §12.2.

Design contract. A button that keeps the padding of
`{components.button-primary}`, `{components.button-secondary}` or
`{components.button-danger}` is at least 32 pixels high, the default control
height of §8.3A, wherever it stands. It grows with the lines of its label.

Design contract. Destructive action controls MUST include destructive verb text. Icon-only destructive actions are invalid.

Design contract. Loading buttons MUST preserve their accessible name and add pending state. Disabled buttons MUST NOT submit actions.

Design contract. Inspector action labels are concise authored feature metadata;
feature identities and declared order remain unchanged. Within one action group,
each identical typed disabled reason and parameter tuple MUST appear once, with
every affected control referencing it through `aria-describedby`. Different
reason identities MUST remain distinct even when wording matches. Existing
reason precedence and required disabled-action discoverability remain intact.
Shared inspector controls use the existing button, field-stack, message and
spacing token contracts; feature-specific workflow behavior stays with its owner.

Design contract. Quiet commands use `{components.button-quiet}`, transparent at
rest with distinct hover, focus, unavailable and pending states. Targets are at
least `{components.button-quiet.minBlockSize}` high; explicit destructive labels
remain required. Quiet styling does not change admission, request or draft lifetime.

Design contract. Saved-view actions keep Name and Scope directly available,
followed by compact save and management commands. Update is primary for a mutable
selected view; otherwise Save as new is primary. Reset, Duplicate and Delete are
subordinate. Startup is a labeled, initially collapsed disclosure. Pending/failed
startup operations remain summarized outside it. Confirmation, recovery and owner
state MUST NOT be scoped to disclosure lifetime. Rename continues through the
existing name/update action. Closing, switching or collapsing never acknowledges,
discards or resubmits an operation.

### 12.5 Inputs and editors

Design contract. Grid editors MUST preserve visible cell context and row identity while editing. Editor chrome MUST NOT cover the entire grid unless the viewport band already uses overlay mode for inspector or preview.

Design contract. Invalid editor state MUST show field-local message and accessible invalid state. It MUST NOT rely on red border alone.

Design contract. Inspector validation MUST retain the canonical schema, record,
field/action and captured authoring revision defined by Core 03 ordinary authoring
lifetime. Only a matching mounted revision may expose its field failure through
`aria-invalid` and `aria-describedby`. Editing that revision clears obsolete
validation; submission revalidates. Unassociated failures appear beside their
originating section action. Late results MUST NOT invalidate newer or unrelated
authoring, change raw values, move the caret, or announce a failure twice.

Design contract. Editor activation, rejection focus recovery, and keyboard focus
within correction controls MUST reveal the actual mounted focused control. A
control whose border box fits the usable grid viewport MUST be fully contained
there with a visible focus indicator. The usable viewport excludes clipping
ancestors, browser viewport edges, and grid-owned sticky or frozen obstructions.
Rejection feedback and active-editor or viewport resizing MUST recheck that
containment without changing the draft, caret, row geometry, or persisted column
width. CSS zoom MUST be accounted for in geometry and scroll coordinates.

Design contract. An oversized control MUST receive maximum useful exposure with
native text/caret scrolling preserved. Correction controls MUST wrap within
available space and remain individually reachable; simultaneous containment of
the whole toolbar is not required. Correction placement MUST remain anchored to
the original cell within the grid work area. Cancellation MUST remain reachable.
Reveal work MUST stop when the editor is detached, superseded, or no longer owns
focus; background outcomes MUST NOT move focus away from newer work.

Design contract. Existing-row editor choice is driven by declared grid-editable field capability and semantic scalar or reference contract, never by display labels. The inspector's compact property rows attach the control this chooser selects for the same field. Enum, boolean, numeric, RFC 3339 timestamp, reference, single-line text, and multiline text editors share one commit, cancel, validation, conflict, and focus-restoration posture. Multiline editors use `Enter` to commit and `Alt+Enter` for a newline, including within a retained Timeline range. Native selects own Enter and ordinary option interaction; Tab/Shift+Tab or explicit Commit departs under the admission rule of Core 03 REQ-03-300. The existing `Alt+ArrowDown` correction-action shortcut remains available from the primary editor, including a closed select. Native picker dismissal and reference-popup keys precede parent editor commands. IME composition is never a grid command. A dirty editor MUST retain its local value across rejection, stale refresh, and read-only transition until the user cancels or an accepted result replaces it. A draft rejected after its editor closed is retained against its cell under the same rule.

Design contract. An editor of a field whose contract stores the exact
code-point sequence (Core 01 REQ-01-614) submits the saved sequence with
only the span the analyst edited replaced. Text the analyst did not
touch, including its line endings, is submitted as saved, whatever form
the browser's control gives it while it is edited.

Design contract. A form whose command sends a file the analyst chooses keeps
that command available while no file is chosen. Activating it then sends
nothing, marks the chooser invalid, shows a message at the chooser that names
the file to choose, and moves focus to the chooser. The message is the
chooser's accessible description, so the focus move presents it, and no live
region repeats it. Choosing a file clears the message. Only a reason other than
the missing file, such as a submission in flight or a missing permission, makes
the command unavailable. The chooser is drawn as a secondary button of §12.2
and shows the chosen file's name beside it, or that no file is chosen. A
command that opens the chooser and acts on the choice has no empty submission
and is outside this rule.

Design contract. The label of a text field or a select, and the legend of a
group of fields, use `{typography.compact-metadata}` in `{colors.ink-muted}`.
A label that stands beside its control in a row of commands uses
`{typography.button}`, as those commands do.

Design contract. A single-line text field and a native select that shows one
value are 32 pixels high, the default control height of §8.3A, in every state
of §12.2. A multiline text field and a native select that lists its options
take their block size from their rows.

### 12.6 Menus and popovers

Design contract. Menus and popovers MUST be anchored to invoking controls, close through §8.5, and restore focus through §8.5.

Design contract. The surface of an open menu MUST lie inside the window and
inside every ancestor that clips it. When its items need more block size than
the room on the side of its control where it opens, the surface takes that
room and the items scroll inside it; the page and the regions the menu lies
over do not scroll. An edge of the surface that cuts items shows a band inside
the surface, and the surface and its items keep the paint §12.2 gives them.
The item that takes keyboard focus is brought inside the surface by scrolling
the menu alone.

Design contract. Menu items that open nested UI MUST state that result in accessible name or description.

Design contract. The name of a group of items in a menu, or of a group of
entries in an overlay of the view bar, is the accessible name of that group
and uses `{typography.compact-metadata}` in `{colors.ink-muted}`, in the case
in which the name is written.

### 12.7 Inspector sections

Design contract. The bounded record header and Close control MUST remain visible
above one inspector scroll body. One labelled navigation region renders ordinary
quiet location buttons with `aria-current="location"`, an underline and subtle
surface treatment on the current destination. All admitted
complete labels, targets, gaps, padding and focus treatment render directly in
one row when measured capacity permits; equality fits. Otherwise a labelled
`Sections: {current section}` chooser exposes the same sequence. Unknown measurements use the
chooser. The five standard labels MUST fit at 420px with default typography and
spacing. Labels MUST NOT be abbreviated, text shrunk, or navigation scrolled or
wrapped to force fit. Reevaluate after size, font, text-spacing or label changes;
preserve a usable open chooser until selection or dismissal before changing mode.

Navigation and content MUST consume the same admitted ordered descriptors.
Readable unrequested and failed sections remain destinations; concealed,
undeclared and subject-inapplicable sections do not. No destinations means no
navigation. Missing required contributions remain coverage errors. Admission
MUST NOT be inferred by inspecting children.

Design contract. An explicit admitted opener destination takes precedence.
Reopening the same subject retains its active section; a new subject without an
explicit destination starts at the first admitted section. If a destination is
removed, the first remaining section becomes current. Passive scrolling selects
the last heading at or above the usable body top, or the first visible heading;
at the end of an overflowing body it selects the final section. Without overflow,
passive indication selects the first section while explicit activation still
focuses its destination. Passive observation MUST
NOT move focus or initiate a read.

Design contract. Opening, reopening and choosing a section place that section,
or the explicit target within it, at the usable body top, as far as the body's
scroll range allows. When the placed section is Details and the body holds
nothing above it except collapsed record context, the body is shown from its top
instead. The body's reading position is its placed target, or its top when it is
shown from its top. Later layout change elsewhere in the body, including content
above the target that loads, expands or collapses, MUST NOT move the reading
position. A placement ends when, after it is made, the reader scrolls the body,
focus moves within the body, an owner reveals other body content, newer
deliberate navigation places another target, the subject is retargeted, or the
placed target is concealed or leaves the body. A scroll that only clamps the
body to a changed size is not the reader's. A request that only brings an
owner's target into view is not a placement. Layout change while a placement
holds MUST NOT change the current section; once it ends, passive selection
applies. Keeping the reading position MUST NOT move focus, initiate a read or
open a disclosure.

Design contract. Focus moving to a control within the body makes that control
the reading position; a reader scroll makes the element then at the usable body
top the reading position. The more recent of the two decides, and either lasts
until the other occurs or a new placement replaces it. A focused reading
position MUST stay fully visible below sticky chrome. While an attached field
editor holds focus, the editor's own reveal keeps its control, caret and context
in view and the body has no reading position.

Design contract. While a press on an element in the body lasts, that
element keeps its place, and the body stays where the press leaves it.
Content that arrives, expands or collapses during the press does not
move the element, whether it arrives in the body or in a scrollport
nested in it.

Design contract. Both navigation modes contain ordinary buttons, not tabs.
Enter/Space chooses a destination, closes the disclosure, scrolls only the body,
and focuses its heading or existing owner entry control. An unrequested History
destination focuses `Open history` without invoking it. Escape dismisses the
topmost disclosure before editor or inspector handling and returns focus to its
trigger. Pointer dismissal preserves the user's destination focus. Choosing a
section MUST NOT unmount contributions, detach ordinary authoring, submit, or
discard work. Retargeting clears old-subject presentation; concealment removes
contents, counts, labels and focus destinations together. When concealment
removes the focused destination, focus returns to the first surviving navigation control, then Close, then the
existing shell access-loss path. Removal outside focus MUST NOT move focus. A
focused direct control replaced by a chooser transfers focus to Sections; the
reverse transfer uses the current direct control without moving the reading position.
Activation revalidates subject and authority. Newer deliberate navigation,
subject replacement and authority replacement invalidate pending focus work;
late mounting MUST NOT steal focus.

Design contract. Inspector sections MUST render in active `inspector_config_v1.panels[]` order. When all current-profile panels are declared, that order is Details, Relationships, Evidence, History, Workflow.

Design contract. Empty sections MUST show a concise empty state and, when the current user has an available create or link action under owner behavior, an action entry point. If no action is available, the empty state MUST say why no action is available.

Design contract. Feature owners MUST supply explicit panel presentation models.
Data state is `initial_loading`, `ready` (explicitly empty or populated),
`refreshing` (retained content), `stale_failure` (retained content), or
`unavailable` (no content). Access is independently `readable` with current action
permissions or `concealed`; concealment suppresses protected content and feedback.
Read-only access never implies empty data. Models carry semantic panel identity,
typed notices and admitted commands. Shared presentation MUST NOT inspect React
children to infer capability or own request, draft or mutation lifetimes. A
missing required implementation is a coverage failure, not an empty result.
These closed state values are projected through authored design contracts and
generated facades; executable consumers MUST NOT read this document.

Design contract. A commands-only panel explicitly supplies admitted commands and
an owner-authored explanation when none are admitted. It MUST NOT fabricate an
empty data region. Other readable panels consist of a shallow ordered sequence of
owner-supplied regions with stable semantic identities. A region uses the same
data/access vocabulary; independent reads and recovery targets remain separate.
Panel concealment suppresses every region, notice, control, count and focus
destination. Independently concealed regions expose none of their protected
material. Required contributions must not be inferred from React children.
Creation-only contributions use their admitted creation context, not an invented
saved-record subject. Panel membership and order remain configuration-owned.

| Region state | Presentation and admission |
| --- | --- |
| `initial_loading` | An initial read is in flight; show local progress without old-subject data or an empty claim. |
| `ready` | Show explicit empty or populated accepted content. Empty copy describes the actual loaded scope, including incomplete pages. |
| `refreshing` | Retain authorized accepted content and eligible editor attachment; indicate refresh without disabling unrelated actions. |
| `stale_failure` | Retain authorized content, qualify it as the last loaded observation, and offer only owner-provided read recovery. A previously empty observation does not prove current absence. |
| `unavailable` | No accepted content. Cause `not_requested` is neutral and may offer Open/Load; `load_failed` reports the failed read; `owner_blocked` uses safe owner-provided availability guidance. No cause fabricates empty data or a recovery route. |

Design contract. Ordinary Details shows readable saved fields in declared order,
including read-only fields, before editing. Zero, false, empty text, explicit
null, missing information and concealed information remain distinguishable.
Long values wrap or expose an explicit full-value disclosure; tooltips are not
their sole access path. Existing safe text and rich-content rendering applies.
Field-specific Edit controls attach one ordinary editor beside the saved value,
labelled `Unsaved change`. Core 03 §2.3A owns its explicit submission and retained
authoring lifetime. Collection summaries delegate management to existing owners;
they do not convert action payloads to scalar patches.

Design contract. Short scalar saved values MUST use aligned label/value/action
rows without per-field dividers; narrative values use full-width rows. Section
and attached-editor boundaries remain visible. Quiet field actions stay visible
at rest and retain complete contextual accessible names. Classification uses existing semantic
field contracts, never display labels. Unknown presentation uses a readable
stacked row. Layout MUST NOT omit or reorder declared readable fields. The following exact
`cartulary.view.timeline.v2` overrides select presentation, never membership or
editability: `timeline.date_entered_text`, `timeline.analyst_text`,
`timeline.mitre_stage_text`, `timeline.device_object_text`, `timeline.ip_address_text`,
`timeline.activity_utc_text`, `timeline.activity_local_text`, and
`timeline.data_source_text` use compact property rows; `timeline.raw_activity_text`
and `timeline.activity_synopsis_text` use full-width narratives. Compact rows
stack below 320 CSS px inner content width. Empty narratives reserve no blank
reading area. Both compact and narrative values exceeding six rendered lines expose `Show full value` and `Show less`;
the six-line limit is projected through the authored presentation contract.
Exactly six lines need no expansion. Expansion preserves editor identity.
Whitespace-only values show a qualified cue with exact source available for
inspection/editing. Null is Not set; valid empty text is Empty text; zero and
false remain 0 and False. Unobserved values are Not loaded only under the owning
read state. Required missing response fields fail owner validation. Source text,
whitespace and line endings remain inert and exact. Editing controls, errors and
required recovery content MUST NOT be truncated.
Collection navigation exposes only an admitted existing management destination.

Design contract. An attached ordinary editor replaces the value in its own row.
The label stays in place, the control takes the value's position and inline
size, and rows below move only by the control's growth beyond the row's reading
height. A compact property row attaches the control the grid uses for the same
field under §12.5, where Enter submits. A narrative row attaches a multiline
control, where Enter is native. The editor attaches without an `Unsaved change`
title. The title, the dirty cue, the accepted value and primary `Update`
appear below the control once the draft differs from the accepted value, and
stay until it is submitted or discarded. `Close editor` follows the control
in the same row group.
`Discard draft` is a quiet local command shown only while a draft exists.
Visible `Resume draft`, `Review draft` and `Manage` labels
use adjacent field context; accessible names include the field and, when multiple
actions share it, the action identity. One concise explanation covers explicit
submission and session-local retention. Close states that unfinished work
is retained. Value-level Clear and `Discard draft` remain distinct. Detached
unfinished work MUST have an original-field cue and owner-admitted Resume/Discard
actions derived from the canonical authoring owner. Only Update, Ctrl/Cmd+Enter
and Enter in a compact row submit, as Core 03 §2.3A defines; Close, Escape,
blur, Tab and navigation do not
submit or discard. A global Saved indicator MUST NOT imply a local draft was sent.
Safe Resume MUST revalidate the original identity and unchanged dependencies
through its owner and attach in one activation. Changed dependencies require
explicit review. Details-wide read-only reasons precede affected fields and
retain `aria-describedby`; reason deduplication uses identity and parameters,
never equal wording. Shared presentation receives explicit control, action and feedback contributions;
it MUST NOT own another draft store or operation lifetime.

Design contract. Relationship groups colocate their heading, active values,
add/manage entry, attached authoring or selected-item details, outcome/recovery,
and observed dismissed items in that order. Group and item identity comes from
the source record, field and stable item reference. Raw mentions, resolved
targets and canonical links retain distinct meaning. Failed target lookup does
not make a resolved mention unresolved. Session-observed dismissals retain the
qualified label `Dismissed in this session` and the History path. Raw capture
uses `Add host mention` or `Add identity mention`; canonical linking and link
removal use their declared operation's language and never imply entity deletion.

Design contract. Relationship item summaries MUST show raw mention, semantic
resolution state and the authorized target when known. One selected correction
region immediately follows its originating item within its source collection,
including session-observed dismissed items. Target filters, read status, paging
and retry belong inside one labelled searchable chooser. Its scrollable options
region is bounded to 12rem through the inspector presentation projection, so
enlarged text scales the region. Paging and read
recovery remain outside its listbox options. Manual option acceptance selects a stable
identity; only explicit Resolve or Correct target submits. Create and Dismiss are
subordinate. Core 01 REQ-01-676 and Core 03 §9 own search and observation behavior. Collapsing controls MUST preserve visible
pending, uncertain and retained-work cues and their owner-required recovery entry.

Design contract. Evidence sections MUST distinguish accepted authorized
information, independently admitted preview/download actions, and attachment work.
A count MUST NOT be expanded into an invented item catalog. `Attach file`, a
named file drop/paste region and its keyboard alternative use the same owner
admission. Upload, Evidence creation, source linking and display refresh outcomes
remain separately described under their source owners.

Design clarification. Timeline Inspector retains source-specific file recovery
and its attention-navigation destination, sharing action binding with local
attachment details. The resting grid does not repeat full recovery controls.
Background changes never open either disclosure or supersede external focus.
If an owned focused action disappears, focus returns to that work's surviving
local summary, then the attachment disclosure trigger where present, then the
existing work-area or Inspector fallback. Security concealment retains its
existing authority-owned focus path. Work identity, not row labels or filenames,
keys local detail across replacement, filtering and presentation detachment.

Design contract. History MUST show visible attribution, a concise semantic
description, operation and absolute UTC date/time with numeric offset. An
authorized name is used when supplied; otherwise the attributed identifier is
shown as an identifier. Before/After retains typed historical values through
rendering, never reconstructed from current rows or display strings. Unavailable
historical data is not Not set. A single-unit summary carries its semantic unit
identity; omit that unit's redundant inner heading by identity, never text equality.
Multiple units keep their headings. Narratives, collections and unknown field
kinds stack. Known scalar pairs sit beside each other only when both fit within
two rendered lines at the available width; stack until measured. Reevaluate on
resize, font and supported text-spacing changes. Diagnostic field keys and references remain in
subordinate technical disclosure unless needed for attribution or safe
confirmation. Event disclosure exposes complete Core-owned semantic
units, exact committed timestamp and technical references. Reversal controls
belong with the event; row deletion/restoration belongs after the reading region
in `Record actions`. Whole-change-set review MUST state that other records can be
affected. Display text MUST NOT determine action identity or eligibility.

Design contract. Workflow actions MUST appear once in declared order with their
authored label as full-width left-aligned quiet rows and explicit outcome: open
authoring, review, or navigate. Share one concise explanation when outcomes agree;
otherwise explain the outcome beside each row. One
primary affirmative action belongs to each active local decision. A saved subject
remains the record header while an attached append/create/transition title stays
local. No-subject creation identifies its creation mode and admitted source
context. Specialized workflows retain their own submission and recovery owners;
there is no panel-global Save. Each active form immediately follows its
originating command in the same group, keyed by stable feature identity.
Outcome descriptions are compact and local; no generic Cancel may imply that
a dispatched operation or accepted write was undone.

Design contract. A command that opens an authoring or review form names the
opening, and the form's one primary affirmative action names the commit. The
two MUST have different accessible names, compared without letter case. A
command that creates a related record is labelled `New {record kind}`, and its
form commits with `Create {record kind}`; both come from the one authored
label. An owner MAY extend the commit text when the action does more than
create, as in `Create evidence and link`. A feature key has one authored label
on every surface that carries it.

Design contract. Unfinished work is record-scoped attention, not a combined
operation/read/draft status. Existing owners contribute stable work identity,
subject and authority context, category, safe label, original section/region or
field/action destination, admitted commands and attempt/outcome identity. The
shell may order, render, count and navigate but MUST NOT read draft stores,
compare dependencies, classify write success or construct retries. Deduplicate
only by owner work identity; order by admitted section, owner local order, then
stable identity. Older operations and newer drafts remain distinct. Concealment
withdraws labels, counts, destinations and callbacks together. No unresolved
work means no attention entry. While a field's ordinary editor is attached,
that editor presents the field's draft, its write in flight and the write's
outcome, and the owner contributes no attention entry for them. The entry
appears when the editor detaches with that work unfinished. Detailed attention
stays in the body; the compact header entry only navigates. For one admitted
item it reads `View: {owner label}` and goes directly to its original controls
without resuming, submitting or retrying. For multiple items
`Unfinished work (N)` opens the ordered summary. Header text may truncate; its
accessible name and body text remain complete. Reopening never duplicates
operations or notices.

Design contract. Notices render at their captured field, item, region, panel or
inspector destination. A notice at its field states the outcome and offers its
commands. It does not repeat the record or the field, which the row names, and
its commands keep the field in their accessible names. The notice of an
accepted change that needs no further action takes one line with its dismiss
command. Where one line does not hold it, it wraps and is not cut. Acknowledged
writes followed by failed display refresh say that saving succeeded and offer
read recovery only. Unresolved critical feedback remains visible until its
owner resolves, supersedes or retires it. Inspector notice announcements follow
§14.2; the grid's error-state announcement mapping does not override these
inspector-specific rows.

### 12.7A Inspector connections

Core restatement. Owner: Core 01 §7.4.1A, REQ-01-615a, REQ-01-674, REQ-01-709,
REQ-01-711, REQ-01-712, REQ-01-713; Core 03 §2.3A, REQ-03-319, REQ-03-320, REQ-03-321,
REQ-03-322, REQ-03-325, REQ-03-326, REQ-03-328; Outbound Messaging NLSpec §11.
Those owners define which commands and
regions exist, what each one does, and when a record-context entry is
eligible. This section governs only their presentation.

Design contract. The Record destination keeps the five declared sections and
the shared dock geometry. Workflow is a commands-only section and MUST NOT
render a read region, a count, or fetched data. Its rows keep their authored
labels and appear in four groups in this order: change state, create related,
show related, open in. A group heading renders only when two or more groups
hold a row; one group renders without a heading, and an empty group reserves
no space. Rows keep declared order inside their group, and each row states its
outcome as open authoring, review, or navigate. The section MUST NOT become a
dashboard, ticket queue, release-control module, or detached workflow editor.

Design contract. When the create related group holds more than six rows, the
rows whose create target is one of the four coordination targets of Core 01
REQ-01-674 render as one sub-group at their declared position, under the
sub-heading `Coordination`. Every other row stays at the group level, before
and after the sub-group, in declared order. No row moves, and no other
sub-heading is added. The sub-group ends with the same separation that begins
it and is exposed to assistive technology as a named group nested in the
create related group, so that a row that follows it is not presented as a
coordination row.

Design contract. The sub-group is presentation inside one group. It is not a
fifth Workflow group and it changes no command, label, or outcome. The
shared-explanation rule of §12.7 and the shared disabled-reason rule of §12.4
apply to the create related group as a whole. When the coordination rows are
not contiguous in declared order, no sub-group renders.

Rationale. In the current profile only Timeline holds more than six create
rows: note, task request, decision, and evidence; then the four coordination
rows; then finding when the Findings surface is implemented. Every other
surface holds five or fewer and is unchanged. Declared order gives three
runs, and only the middle one has a name in its owner. A first candidate with
two sub-headings, Investigation and Coordination, moved the assessment and
finding rows ahead of the coordination rows, against declared order. Naming
the other two runs would add vocabulary the documents do not have; `Follow
up` is already a Commands family and `Work` is already a destination.

Design contract. Each related-record reference, in any Record section, exposes
one quiet `Open` control whose accessible name carries the item label and the
target surface, plus a one-level `Open and inspect` alternative that adds the
Record destination. The reference supplies its own target surface, so no
surface chooser appears. Neither control fetches the target before activation.
A reference that carries no target surface shows no control and is marked
unavailable in text.

Design contract. The Referenced by region sits at the end of the Relationships
section as one disclosure row: an ordinary button with an expanded state,
collapsed by default, labelled `Referenced by`, with no count and no badge.
Expanded, it shows two headings, `Referenced by` and `Linked from this
record`. Each item is one row with the record label, its surface name, the
citing field's label when there is one, and an `Open` action. Loading, empty,
failure, and stale states are text. The empty state reads `No listed
references` and is followed by the scope sentence, which names the Show
related commands that reach what the list omits. Failure offers `Retry` and
stale offers `Refresh`; neither runs by itself. `Show more` follows the next
page. Results never take focus, and focus stays on the disclosure row.

Design contract. A party text and reference pair renders as one region with
its five named actions. An action that the current values make meaningless is
absent, and `Clear both` asks for confirmation before it submits.

Design contract. A pivot opens the target base surface with its seeded filter
in the existing query-context row, worded `Related to {subject label}`. The
row keeps the accepted-scope and Not applied distinction, and the scope
summary states that the list shows related records, not a complete inventory
of one relationship. The existing Return control restores the origin; no
second back control is added.

Design contract. The merge counterpart list is searchable and paged with the
same Previous, Next, and Restart controls as mention candidates. A candidate
that cannot be chosen stays listed with its reason as text.

Design contract. An evidence draft opened from a record shows its anchor as
one labelled row above the fields, with the record label, its surface name,
and `Clear`. Under the §12.7 naming contract the command is `New evidence`,
and the commit is `Create evidence and link` with an anchor or `Create
evidence` without one.

Design contract. A record-context entry renders as a row in the open in group
and names its destination. When its profile is unclaimed, unsupported by the
packaged client, or not open to the caller, the row is absent: no disabled
row, count, badge, or label is shown. Rendering the row shows no progress,
because no request is made before activation.

Design contract. On an IPv4 or IPv6 Indicator the open in group carries the
row `Open in Network Analysis` with the outcome description `Flows with this
address as either endpoint`. On arrival the workspace shows one visible,
removable endpoint filter and states the table scope its result covers.

External dependency. Network Flow Activity NF-REQ-054g owns the rest of that
arrival state, including the seeded result and its grouping by table.

Design contract. On a saved Communications Log row the open in group carries
the row `Send to an outside channel`. It opens a dialog with the steps Write
and Review. Review shows the destination, its audience, the TLP marking and
the exact text in one inert block that keeps its line breaks, followed by one
sentence that the service can read the message and that it cannot be recalled.
The send button names the destination. It is the only primary action of the
step and does not take initial focus. The unknown state uses the warning
treatment, never the success or error treatment.

Design contract. From an adjacent dock, the destination owner takes focus
after admission. From a narrow-viewport overlay, the overlay closes before
navigation and focus moves to the destination's first eligible target; a
failed admission keeps the overlay and its focus. One polite announcement
names the destination and the applied filter after a successful pivot or
hand-off. No new global shortcut is added; Commands lists these actions in the
Follow up family.

Rationale. Validation covers Workflow group order and heading suppression,
absence of hand-off rows for an unclaimed profile, item `Open` controls at 320
CSS px and enlarged text, close-before-navigate in the overlay band, the
query-context wording, and Return restoring the originating record. For the
Referenced by region it covers keyboard access, the absence of counts, and
focus staying on the disclosure row. For the create related sub-group it
covers declared order, 320 CSS px and enlarged text, and the row after the
sub-group being announced outside it. No measured usability claim is implied.

### 12.8 Empty states, messages, and dialogs

Design contract. Empty grids MUST distinguish successful empty query, no permission, unavailable surface, and loading state.

| Empty state | Required message posture | Action rule |
| --- | --- | --- |
| Successful empty query | Neutral. | Show create action only when owner behavior permits creation. |
| Filtered empty result | Neutral with filter context. | Show clear filters action. |
| No permission | Restrained error. | No create action. |
| Surface unavailable | Error with retry or repair path if owner behavior exposes one. | No design-local repair route. |
| Loading | Pending state. | No fake rows. |

Design contract. Background refresh and stale-refresh failure MUST preserve prior authorized rows and communicate `Refreshing` or stale status in a status region. D-VFIX-014 captures background refresh, stale failure, and unavailable initial load through one production Workbook scenario. Permission or incident-access loss MUST clear protected rows rather than presenting them as stale. Closed incidents MUST retain read and copy affordances, display the exact lifecycle text `Closed, read-only`, and omit or disable every mutation entry point.

Design contract. Grid state announcements use polite live regions for loading, refreshing, selection count, and saved-state changes. Validation, conflicts, authorization loss, and rejected bulk operations use assertive announcements when immediate action is required. Announcements MUST not duplicate ordinary focused-control names.

Design contract. The Grid Adapter presentation projection for the closed Core
03 data-state vocabulary is exhaustive:

| Data state | Placement | Blocking | Posture and live behavior | Row and draft posture | Message and action rule | Focus effect |
| --- | --- | --- | --- | --- | --- | --- |
| `ready` | None. | No. | Neutral; no data-state announcement. | Show current authorized rows and owner draft. | No data-state message or action. | Preserve focus. |
| `initial_loading` | Blocking grid body below valid headers. | Yes. | Progress; polite. | Present no committed rows and hide the owner draft until replacement. | `Loading <surface label>…`, then the §10.6 delayed sentence; no action. | No automatic move. |
| `refreshing` | Compact grid-body state. | No. | Progress; polite. | Retain previously authorized rows and owner draft. | `Refreshing <surface label>…`; no action. | Preserve selection, scroll, and focus. |
| `empty` | Compact grid-body state. | No. | Neutral; polite. | Present no committed rows and keep the owner draft. | Owner message; owner-optional create action. | No automatic move; an activated create action uses the existing owner path. |
| `filtered_empty` | Compact grid-body state. | No. | Neutral; polite. | Present no matching rows and keep the applied query and owner draft. | `No rows match the current filters.`; `Clear filters`. | Return to the grid after the activated action replaces the state. |
| `stale_error` | Compact grid-body state. | No. | Caution; assertive. | Retain previously authorized rows and owner draft. | Owner message plus `Previously loaded rows may be stale.`; owner-optional Retry. | Preserve selection, scroll, and focus until activation. |
| `unavailable` | Blocking grid body below valid headers. | Yes. | Error; assertive. | Present no committed rows and hide the owner draft until replacement. | Owner message; owner-optional Retry. | Do not focus Retry automatically. |
| `permission_denied` | Blocking transient before authenticated-root recovery. | Yes. | Restrained error; assertive. | Present no rows or draft; the application owner clears protected materialization. | Safe owner message or design fallback; no local action. | Authenticated-root recovery owns final focus. |

Design contract. `editable` has no persistent interaction-state message.
`read_only` is a neutral, non-blocking, polite owner-labeled state that
preserves focus and co-displays through the same physical grid state plane. It
reports that editing is withheld on a surface that otherwise edits: a closed
incident, or a role without write access. A grid on a surface that never edits
declares neither state. It draws no interaction state on the plane, and its
accessible description says that rows are read-only and names what stays
available. The data state remains primary. `permission_denied` suppresses the
read-only co-display, and each compound state uses one highest-priority atomic
live message rather than competing data and interaction announcements.

Design contract. Toasts MUST NOT carry critical unresolved state as the only visible location. Critical unresolved state MUST also appear in the relevant row, cell, inspector section, or status strip.

Design contract. Interface text describes the analyst's task, not the system's
state. Visible and accessible text MUST name the object and the action in the
workbook's own nouns, such as row, cell, view, record and edit, and MUST NOT
expose a storage, transport or lifecycle term, such as materialized, durable,
confirmed or queue unit, or a raw identifier, except where Core or this
document fixes the exact string. A status or count states what the analyst sees
or is able to do next, and names a scope limit such as loaded rows only where
it changes the result of the action it labels. A validation message appears
only after the analyst has entered or submitted a value in that control, and a
timestamp in a list shows seconds at most, with the complete value where the
record is inspected.

Design contract. Dialogs are reserved for destructive confirmation, blocking authentication/session messages, unsupported viewport messages, and multi-step owner flows. Routine row edits MUST NOT open dialogs.

Design contract. A list read in pages renders its Previous and Next commands
and its page position only when the result has a previous or a next page. A
result that fits one page shows no paging command, no page position and no
sentence about pages. A drawn paging command with no page in its direction
stays in place and is unavailable. When an activated paging command is no
longer drawn, focus moves to the list. A list's other commands, such as
Refresh, do not depend on paging. Commands follows this rule under §8.3A. The
saved-view popover of §8.3 keeps its own controls, whose First also refreshes
discovery. Lists that append with Load more are not read in pages.

Design contract. A list that appends has a command, labelled by its owner, that
reads its next page. The command is drawn while a later page exists. While its
page is read it is `loading` under §12.2: the rows already loaded stay, the
command keeps keyboard focus, and rows that arrive never take focus. When the
last page has arrived the command is no longer drawn, unless it holds keyboard
focus; then it stays, `disabled` under §12.2, until focus departs. A read that
fails keeps the loaded rows, states the failure beside the command and offers
Retry for that read. The browsing footer of §8.3 follows this rule for each of
its two commands, and the incident directory of §4.6 follows it.

## 13. Per-surface design contracts

Design contract. The table below defines surface design posture only. It MUST NOT define Core-owned field membership, write rules, route behavior, or lifecycle behavior.

| Surface | Required design posture | Primary state markers | Inspector emphasis | Empty-state posture |
| --- | --- | --- | --- | --- |
| Timeline | Fast rough capture, chronological scanning, progressive mention resolution. | Reviewed, conflicted, unresolved mentions, evidence count. | Details, Relationships, Evidence, History, Workflow when declared. | Permit rough creation when owner behavior permits creation. |
| Hosts | Scope and asset posture, links to events, evidence, assessments. | Criticality, containment, unresolved refs, linked evidence. | Relationships and History. | Explain no hosts discovered or captured. |
| Identities | Account or persona scoping, reset/MFA state, links to events. | Privilege, MFA/reset, unresolved refs, linked evidence. | Relationships and History. | Explain no identities captured. |
| Evidence | Evidence envelope state, upload and preview status, collector/source references. | Lifecycle, upload overlay, preview capability, custody flags. | Evidence and History. | Offer request or attach path only when owner behavior permits. |
| Notes | Source-preserving analyst material. | Linked records, tags, unresolved mentions. | Details and Relationships. | Offer note creation when owner behavior permits. |
| Indicators | Canonical indicator rows and source-bound observation pivots. | Lifecycle, first/last observed, source count. | Relationships and History. | Explain no canonical indicators captured. |
| Compromise Assessments | Review-oriented host or identity assessment posture. | Status, confidence, subject, history. | Details and History. | Explain no assessments captured. |
| Task Requests | Queue-oriented operational work surface. | Status, priority, blocked, owner, due. | Details and Relationships. | Offer task creation when owner behavior permits. |
| Decisions | Rationale-bearing decisions and review state. | Status, owner, superseded, decided time. | Details and History. | Offer decision creation when owner behavior permits. |
| Parties | Coordination identities, requester/collector/source/audience references. | Party kind, linked references. | Relationships. | Offer party creation when owner behavior permits. |
| Communications Log | Durable communication memory. | Audience, channel, linked decisions/actions. | Relationships. | Offer log creation when owner behavior permits. |
| Handoff | Shift or phase continuity. | Acknowledgement, open tasks, open decisions, open risks. | Details and Relationships. | Offer handoff creation when owner behavior permits. |
| Status Review | Coordination checkpoint surface. | Blocked tasks, pending evidence, open decisions, next report. | Details and Relationships. | Offer status-review creation when owner behavior permits. |
| Lesson | Learning and follow-through. | Closure state, owner, follow-up tasks. | Details and Relationships. | Offer lesson creation when owner behavior permits. |
| Findings | Optional structured findings and hypotheses surface. | State, confidence, owner. | Details and Relationships. | If not implemented, absent from switcher; if implemented and empty, explain no findings captured. |
| Investigative Queries | Optional query library surface. | Platform, purpose, creator. | Details. | If not implemented, absent from switcher; if implemented and empty, explain no queries captured. |
| Forensic Keywords | Optional keyword surface. | Pattern, reason, linked records. | Details. | If not implemented, absent from switcher; if implemented and empty, explain no keywords captured. |

Design contract. Optional surfaces in this table MUST NOT appear unless implemented and exposed. Omission of an optional surface is conformant and MUST NOT affect required surfaces.

### 13.1 Network Analysis extension workspace direction

Design contract. This subsection applies only when an owner document exposes a claimed Network Flow Activity extension workspace named Network Analysis. It controls visual direction for that workspace and does not itself create, require, or claim the extension workspace.

Design contract. Network Analysis MUST use the shared workbook shell, density rhythm, grid treatment, adjacent drawer pattern, typography, iconography, and color tokens defined by this document. The first screen MUST be the usable analytical workspace, not a landing page, marketing page, hero treatment, product-tour surface, or explanatory onboarding screen.

Design contract. Network Analysis MUST be dense and operation-oriented. Table navigation, import entry, table/query controls, graph canvas, contributor drawer, stale-state affordances, and link actions MUST use restrained workbook-native bands, toolbars, grid surfaces, drawers, and inline state regions. They MUST NOT use decorative card stacks, split hero layouts, decorative gradients, decorative glow, isolated promotional panels, or one-off palettes.

Design contract. When owner behavior supplies `sheet_ref.kind='extension_workspace'`, design state, active-surface indication, focus anchoring, visual fixture selectors, and accessibility relationships MUST preserve that extension workspace identity. They MUST NOT substitute `view_schema_id`, saved-view identity, visible tab text, route label, table display name, graph label, graph coordinate, row order, local component ID, CSS class, or route helper name as the behavioral identity.

Design contract. Inner table tabs MUST use compact workbook tab styling and shared density rhythm. Their visible labels MAY be derived from owner-supplied table display names. Omission behavior: label treatment changes do not change owner-supplied table identity, cursor identity, graph identity, binding identity, or fixture selectors.

Design contract. The Network Analysis empty state MUST be an operational empty state inside the workspace shell. When owner behavior permits import, the import entry is the primary action. Omission behavior: when owner behavior does not expose import, the empty state remains a compact workbook status region without an alternate landing, product-promo, or marketing layout.

Design contract. Table, query, graph, contributor, and indicator-link flows MUST keep surrounding controls stable during mode changes and refreshes. Graph/table transitions MUST avoid layout jumps; contributor drawers MUST be adjacent analytical drawers, not modal promotional panels; graph and contributor rows MUST remain scannable by table/source grouping using shared grid or list density.

Design contract. Network Analysis MUST word a failed request from its typed
code and reason, in the workbook's nouns, and MUST NOT show the code, the
reason token, a limit key or the server's own text. A code whose declared
retry action is `reduce_scope_or_limits` selects the `scope_limit_refusal`
family of §10.8. Its text names what exceeds the limit, the limit's value
where the answer carries one, and, where the analyst has one, a way under
it, such as a filter, a time window or fewer tables for a graph, or
deleting a table where the number of active tables is the limit. No command
beside it repeats the same request. Text beside a failure MUST NOT claim
that an earlier query or result still applies unless one does.

Design contract. The active table's tab MUST lie whole inside the strip of
tables whenever a table becomes active, by a command or by an import, and
whenever the strip or its tabs change size, if the strip is at least as
wide as that tab. Only the strip scrolls for it, and focus does not move.
An analyst's own scroll of the strip stands until the next of these
changes.

Design contract. At every supported size the rows view MUST show its header row
and at least three data rows at `{density.default-mode}` when the table has
them. When the controls above the grid leave less block size than that, the
query controls collapse to one row that names the applied query and offers one
command to open them. Opened, they overlay the grid and take none of its block
size; applying or closing them returns focus to that command.

Design contract. Stale, invalidated, unauthorized, superseded, and partially unavailable Network Analysis states MUST use local workbook semantic-state styling from existing tokens such as `{colors.semantic-caution}`, `{colors.semantic-conflict}`, `{colors.ink-muted}`, and `{components.focus-ring.border}`. Network Analysis MUST NOT introduce a Network Flow-only color scale, hidden instruction text, or label-only state that lacks a non-color cue.

Design contract. Unsaved graph exploration MUST present selected-object identity and visible temporal context together. Changing the selected bucket clears the prior object interaction and resets bounded object pages. Moving between object pages in the same bucket preserves a valid selection, identifies it as off-page when absent, and exposes `Reveal selected object`. Closing the contributor drawer, including through Escape, clears the object interaction. These local UI policies refine the existing Network Flow navigation surface; they do not change server graph or contributor semantics.

Design contract. The saved result viewer MUST hold a selection in a saved
result to the policies of the paragraph above. It presents the selected
object's identity and its temporal context together. Changing the selected
bucket clears the object interaction, with its contributor drawer, and
resets the bounded object pages. Moving between object pages in the same
bucket preserves the selection, identifies it as off-page when absent, and
exposes `Reveal selected object`. Closing the drawer, including through
Escape, clears the object interaction.

Design contract. Graph count labels MUST distinguish query-wide totals and vertex flow counts from server-issued bucket totals and temporal-edge counts. A temporal vertex's contributor context MUST identify the full query range; a temporal edge's context MUST identify its exact bucket. An empty bucket MUST have an explicit local empty state distinct from a missing, loading, failed, or stale graph.

Design contract. Graph drawer focus return MUST resolve the selected semantic control in the current presentation. If it is absent, focus returns to visible object-page navigation, then temporal navigation, then the graph region, then the existing workspace fallback. Explicit Reveal navigates to and focuses the selected semantic control. Newer interaction, result replacement, subview departure, and authority loss invalidate obsolete focus intentions. Bucket/page changes and selection clearing use concise polite announcements; inactive exploration emits no active announcement.

External dependency. Network Flow Activity NF-REQ-054h owns which objects
a graph drawing holds, what a line stands for, selection from a mark, the
cases in which no drawing is shown, and the rule that positions are never
stored. The paragraphs below give the drawing's appearance and
interaction.

Design contract. The Graph view MUST show one presentation of an accepted
result at a time, chosen by a tablist of two tabs of the §12.1 Tab family,
`Drawing` and `Lists`, in that order. `Lists` holds the Vertices and Edges
lists. Both tabs stay enabled while a result is shown. The two
presentations fill the same region beside the contributor drawer, so that
choosing a tab moves no surrounding control, and the saved result viewer
has the same two tabs.

Design contract. In the Graph view the query controls MUST be collapsed at
every size to one row that names the applied query, with its graph scope
and aggregation, and offers one command to open them. Opened, they overlay
the work area and take none of its block size; applying or closing them
returns focus to their command. The Graph view MUST fill the work area, and
the work area MUST NOT scroll: the presentations' region takes the block
size that the rows above it leave, and neither it nor the open contributor
drawer extends below the work area. A presentation or a drawer whose
content needs more block size than it has scrolls inside itself.

Design contract. The saved result viewer MUST arrange a saved result as the
Graph view arranges an accepted one. The list of saved graphs, the result
and the open contributor drawer lie side by side in that order, and the
result's two presentations fill one region. The viewer MUST fill the work
area, and the work area MUST NOT scroll: the region takes the block size
that the result's rows above it leave, and neither the list, the region nor
the open drawer extends below the work area. A list, a presentation or a
drawer whose content needs more block size than it has scrolls inside
itself.

Design contract. The applied filters, the applied diagnostic filters, the
advanced field filters and the column choices of Network Analysis are
popovers of §12.6, each opened by one control. Opened, a popover overlays
the view, takes none of its block size and moves neither a control nor a
drawn mark. It opens on the side of its control with more room when its
content does not fit below, and scrolls inside itself where that side is
too small. Escape closes the innermost open popover alone, before the query
controls it lies in, and returns focus to the control that opened it.

Design contract. The drawing's surface is `{colors.surface-1}`. A vertex is
a filled circle in `{colors.ink-muted}`. Its diameter is a least diameter
plus a span times the square root of its flow count over the greatest flow
count in the result, so that its area follows the count. In a temporal
result that count is the query-wide count, and a vertex keeps its size
from bucket to bucket. A line is drawn in `{colors.ink-subtle}`. Its width
is a least width plus a span times the square root of its row count over
the greatest row count among the lines of every bucket of the result. The
table gives the least values, the spans and a line's opacity by the number
of lines in the drawing. A result takes the second row when its drawing,
or the drawing of any one of its buckets, holds more than 1,000 lines, and
then takes it in every bucket. Zooming changes no row and no figure. A
line of `client → server` or `source → destination` edges ends in an
arrowhead at its second endpoint. A line of unknown direction has no
arrowhead at either end. Lines between the same two vertices follow
separate curved paths, so that none covers another, and a line whose two
endpoints are one vertex is a loop at that vertex.

| Lines in the drawing | Vertex diameter, least and span | Line width, least and span | Line opacity |
| --- | --- | --- | --- |
| At most 1,000 | 6 CSS px and 22 CSS px | 1 CSS px and 5 CSS px | 1 |
| More than 1,000 | 3 CSS px and 19 CSS px | 1 CSS px and 2 CSS px | 0.25 |

Design contract. A vertex's label is its endpoint address in
`{typography.metadata}` and `{colors.ink}` on a backdrop of
`{colors.surface-1}`. Labels are drawn for the selected vertex, for the
two endpoints of the selected line, for the vertex under the pointer, and
then for other vertices in descending flow count, each only where it
covers no label already drawn and no part of a vertex whose flow count is
at least its own vertex's. A label lies to the right of its vertex. Where
the region ends before the label does on the right and holds the whole
label on the left, the label lies to the left. A label covers no part of
its own vertex or of the selected vertex's ring. Every vertex's address is
in `Lists`.

Design contract. A press on a vertex or on a line that stands for one edge
selects it as its Select control in `Lists` does, and the selection shows
in both presentations. The selected vertex is drawn in `{colors.ink}` with
a ring of `{colors.ink}` 2 CSS px wide at a 2 CSS px gap. The selected
line is drawn in `{colors.ink}`, 2 CSS px wider. The marks joined to the
selection keep their color and size: for a vertex, its lines and the
vertices at their other ends; for a line, its two endpoints. Every other
mark is drawn in `{colors.ink-tertiary}` at the least diameter or width,
beneath the others. The mark under the pointer is drawn in `{colors.ink}`, and for a
line the labels of its two endpoints are drawn. A mark's hit area extends 4
CSS px beyond its drawn edge. Where hit areas overlap, a vertex answers
before a line. Of several vertices the one whose circle holds the pointer
answers, and the uppermost of them where several circles hold it; where no
circle holds it, the vertex whose drawn edge is nearest to the pointer
answers. The mark that answers is the mark under the pointer and the mark a
press acts on. A mark is not a control: the Select control in `Lists`
provides the same function and meets the target size of §8.3A.

Design contract. A line painted at the table's opacity of 0.25 is a faint
line, and its arrowhead has the same opacity. Faint lines that cross add
up, so that the drawing shows where lines gather. Every other mark is
opaque. Under the table's second row a line is painted at full opacity
while it is selected, while it is under the pointer, and while it is
joined to the selection; every other line stays faint. A faint line is not a state marker and
has no pair in §14.3: one faint line is not required to be told from the
surface. What it stands for MUST stay reachable at full strength: pointing
at the line or selecting either of its endpoints paints it at full
opacity, and `Lists` holds its edges.

Design contract. A press on a line that stands for several edges opens the
adjacent drawer on a list of those edges. The drawer's heading names the
line's two endpoints and its direction, and each row gives an edge's
semantic label and flow count with a Select control. While that list is
open no object is selected and the line is drawn as selected. Selecting a
row shows that edge's contributors in the same drawer.

Design contract. The drawing's region is one tab stop with the accessible
name `Graph drawing`. Its description states the number of vertices and of
edges drawn, the selected object by its semantic label when one is
selected, and that `Lists` holds the same objects. Inside the region the
arrow keys move the view by one eighth of the region's size in that
direction, `+` and `-` zoom about the region's center by a factor of 1.5,
and `0` fits every mark in the region; the region handles no other key.
Dragging the surface moves the view, and the wheel zooms about the
pointer. A `Fit` button precedes the region in focus order. When the
selected mark lies outside the shown part of the drawing, the drawer
states that the selected object is outside the view and exposes `Center
selected object`. Vertices are not moved by dragging, and the view does
not rotate. While `Drawing` is shown, the drawing's region is the selected
semantic control of this subsection's drawer focus return.

Design contract. While positions are computed, the `Drawing` panel shows a
static pending marker with the text `Arranging N vertices`, where `N` is
their number. Outside reduced-motion mode the drawing MAY show positions
as they are computed. Omission behavior: the drawing appears when
arranging ends. A view change started by a key or a command completes
within `{motion.duration-normal}`. In reduced-motion mode the drawing MUST
appear once, with its final positions, and a view change MUST complete
within `{motion.duration-reduced-max}`.

Design contract. The drawing takes the Graph view's loading, stale, failed
and empty states and shows none of its own for them; an empty object set
shows the Graph view's empty state and no canvas. In each case in which
the owner shows no drawing, the `Drawing` panel shows one
`banner_inline.info` message in the drawing's place, `Lists` is the
presentation shown first, and the `Drawing` tab stays enabled. The
messages are `This browser cannot draw the graph. Lists shows the same
result.`; `The drawing stopped. Lists shows the same result.` with the
command `Draw again`; and `This result has N vertices and M edges. A
drawing holds at most 5,000 vertices and 10,000 edges. Lists shows the
whole result.`

Design contract. Every color the drawing paints is one of
`{colors.surface-1}`, `{colors.ink}`, `{colors.ink-muted}`,
`{colors.ink-subtle}` and `{colors.ink-tertiary}`, with
`{components.focus-ring.border}` for the region's focus. Each is painted
at full opacity, but for a faint line. The drawing MUST NOT color a mark
by protocol, port, table, direction or count.

Non-goal. This subsection does not define Network Flow route behavior, WebSocket payloads, table lifecycle, authorization, graph algorithms, fixture conformance, adoption status, storage behavior, or public wire shapes. Product conformance remains owned by Core owner documents and any adopted Network Flow owner document, not by design-direction evidence.

### 13.2 Report builder extension workspace direction

Design contract. This subsection applies only when an owner document exposes a claimed Snapshot and Reporting extension workspace named Report builder. It controls visual and interaction direction for that workspace and does not itself create, require, or claim the extension workspace.

External dependency. Report Composition NLSpec 2.0.0 (`docs/report-composition-nlspec.md`) §§5 to 12 owns decks, the deck document, the slide kit, diagram drawing, image blocks, exports, saving, conflict merging, and the builder's conformance rules. Core 03 REQ-03-011A owns the `report_builder` workspace identity once the Snapshot and Reporting profile declares that workspace, and REQ-03-287a its place in the workbook. Core 04 §2 owns roles. Core 01 REQ-01-328a and §16 own Evidence metadata and preview handles.

Design contract. Report builder MUST use the shared workbook shell, density rhythm, adjacent drawer pattern, typography, iconography, and color tokens defined by this document for every region outside the slide itself. Its entry appears under Extensions in More views (§7.2). The first screen MUST be the deck list or an open deck, not a landing page, marketing page, hero treatment, product-tour surface, or explanatory onboarding screen.

Design contract. The deck list MUST be a dense list with one row per deck showing its title and last change, in server order across all pages. Active decks come first. Editors and above see Create and, on active decks, Open, Rename, Copy, and Retire. Viewers see Open. A retired row MUST say Retired and offer only Open. A retired deck MUST be read-only for everyone, with Present and Past exports. All readers can open or download past exports. Editors and above can delete them even after retirement. Retirement ends editing and new exports. Retire uses the destructive-confirmation dialog of §12.8. Create MUST offer three starting points in one flow: an empty deck, a starter deck, and a single starter slide, with the starters full map, key step with evidence, before and after, overlap, sequence, text, and blank. A starter inserts ordinary content; the builder MUST NOT label, badge, or otherwise mark content that came from a starter.

Design contract. An open deck MUST use four regions: a header band; a slide list in presentation order; the slide canvas, with the slide's speaker notes below it; and an adjacent drawer for block controls, the diagram editor, the screenshot picker, and exports. The header band holds the deck title, the save state, Present, Undo, Redo and Export PDF (in read-only mode Past exports replaces the last three), and for editors of active decks one ribbon row of slide and canvas tools: adding a slide or a starter slide, the selected slide's actions, adding blocks, and the menus and height choices that are the canvas's keyboard path. The slide list MUST show each slide as a numbered thumbnail drawn by the owner's slide kit and MUST offer add, copy, delete, and reorder, in its own context menu or the ribbon. The canvas MUST take every part of the open deck that the other regions do not use, and the speaker notes MUST stay compact until they are edited, so the slide is shown as large as the window allows. Undo and redo are local to the browser and MUST cover at least the last 100 changes.

Design contract. The canvas MUST show the slide drawn by the owner's slide kit at the slide's own proportions, scaled to fit the region, so the builder shows what the export prints. The slide's light theme and its colors `red`, `blue`, `navy`, `grey`, and `dashed` are deck content, not design tokens; tokens apply only around the slide. Rows, columns, widths, heights, and block order MUST be editable on the canvas, and a block MUST be movable to another column or row. Text blocks, slide titles, and speaker notes MUST be edited in place, with no edit dialog.

Design contract. Every text color of the slide theme MUST have a contrast ratio of at least 4.5:1 against the fill the text is drawn on, which is the slide background where the slide kit draws no fill under the text, and every mark color at least 3:1 against the slide background. The slide kit chooses the colors; this rule binds the choice. Content the analyst dims (Report Composition REQ-RC-107) is exempt from these ratios; content left undimmed keeps them.

Design contract. A text block in in-place edit MUST stay drawn as the owner's slide kit draws its content: starting the edit moves no character that the block draws by more than 1 CSS px, and neither does leaving it while the content holds all that the editor shows. The editor shows a paragraph, a line of a paragraph or of a table cell, a badge, a swatch, or a strip segment without characters, which the content does not hold, only while the caret stands in it. While a text block is in edit, the ribbon shows the text tools: Bold, Italic, Code, Bulleted list, Numbered list, Code block, Strip, Table, Badge, and Swatch. Each is the owner's command for the form it names (Report Composition REQ-RC-109): it gives that form to the selected text, or to the whole of each line the selection touches for a list, a code block, a strip, and a table, and takes the form away from a selection that has it. With nothing selected, Bold, Italic, and Code set the form of the text typed next. A text tool is `selected` under §12.1 while the selection has its form. With the caret in a code block the ribbon also shows the Language menu, which lists the owner's code languages (Report Composition REQ-RC-100a) and offers `No language`; with the caret in a badge, a swatch, or a strip segment, the Color menu sets its color. With the caret in a numbered list the ribbon also shows `Start at`, an instance of the Text input/editor family of §12.1 that holds the number the list starts from; Enter in it sets that number (Report Composition REQ-RC-109) and returns focus to the text, and focus in it keeps the edit as focus on a text tool does. Moving focus to a text tool or to one of these menus, by pointer or by keyboard, does not end the edit or change its selection. Using a text tool, or choosing from one of these menus, acts on that selection and returns focus to the text. Each use is one change for Undo.

Design contract. With the caret or selected cells in a table, the ribbon also shows the `Rows and columns` menu and the `Column width` field. The menu lists `Row above`, `Row below`, `Column left`, `Column right`, `Remove rows`, `Remove columns`, and `Header row`, each the owner's command for what it names (Report Composition REQ-RC-109). `Header row` is `selected` under §12.1 while the first row holds headings. `Column width` is an instance of the Text input/editor family of §12.1 that holds, in whole percent, the part of the table's width that the caret's column takes; Enter in it sets that part and returns focus to the text. Dragging the edge between two columns moves width from one to the other, and `Column width` is its keyboard path. The menu and the field keep the edit and its selection as the text tools do, and each use is one change for Undo. In a table, the Table tool takes the form from the whole table, and Bulleted list, Numbered list, Code block, and Strip are unavailable.

Design contract. In a table, Tab moves the caret to the next cell, row by row, and Shift+Tab moves it to the cell before. Tab in the last cell adds a row below and moves the caret to that row's first cell. Shift+Tab in the first cell moves focus to the text tools. Alt+F10 in a text block in in-place edit, in a table or outside one, moves focus to the text tools and keeps the edit and its selection. Enter in a cell ends the line and starts another in the same cell. An arrow key at the edge of a cell's text moves the caret to the next cell in its direction, or out of the table where there is none. Shift with an arrow key at that edge, and dragging from one cell to another, select whole cells: Bold, Italic, and Code act on the text of every selected cell, and Delete and Backspace empty the selected cells and keep them. Selected cells carry an outline, which is a builder control and is not drawn in thumbnails, in presenting, or in an export. Escape follows §8.5.

Design contract. A diagram block's Mermaid text MUST be editable in the drawer, and the drawing on the slide MUST update within 500 ms after typing pauses. When the text does not parse, the last good drawing stays on the slide and the error shows its line next to the text; saving continues. When text parses but layout fails, the drawer MUST say `Diagram not drawn. The diagram could not be laid out.` and leave drawing editing. When the owner's small-text condition holds, the drawer MUST show a local message styled with `{colors.semantic-caution}` that offers to split the slide; the message MUST NOT block saving, presenting, or export. Apart from that message, the reasons a diagram or image is not drawn or shown, and the changed-record markers and marked differences described below, the builder MUST NOT warn about, refuse, or mark deck content.

Design contract. The drawer's Mermaid text field is a multiline instance of the Text input/editor family of §12.1. It MUST show each line's number beside the line; the numbers are not part of the field's text or of its accessible value. When a fault names a line, the field MUST mark that line where it stands, in `{colors.semantic-conflict}`, the color of the family's `invalid` variant, with a marker beside the line's number as the cue other than color. The first line the drawing editor cannot read is marked the same way in `{colors.ink-muted}`, since that diagram is still drawn. The messages below the field name the line and stay the field's accessible description. Tab and Shift+Tab move focus out of the field and insert nothing.

Design contract. The field MAY offer suggestions for the word at the caret: the keywords that begin a diagram of each type the owner allows (Report Composition REQ-RC-110), and the names of the boxes, participants and states the text already holds, and after `icon:` the names of the owner's deck icon list (Report Composition REQ-RC-119). Omission behavior: without suggestions the field is the text field above and no key changes meaning. The suggestion list is the field's owned child popup under §8.5, and its entries are Menu items of §12.1, except that keyboard focus stays in the text and Space types a space. The list opens on Ctrl+Space, and by itself while a word that begins an entry is typed; typing narrows it, and it closes when no entry matches. No entry takes the `focused` variant when the list opens. Down Arrow and Up Arrow move that variant through the entries, and Enter then inserts the entry that has it; until an entry has it, Enter ends the line. Escape closes the list and nothing else.

Design contract. A flowchart MUST also be editable as a drawing on the canvas. Choosing a selected flowchart block again, or Edit drawing, starts drawing editing for that block: each box, group, and arrow becomes a focusable control placed over the drawn diagram, and the ribbon shows the drawing tools: add box, add group, connect, label, shape, color, line, step, dim, delete, and Arrange automatically. Clicking a box, group, or arrow selects it; Shift with a click, or Space on the focused part, adds it to the selection or takes it out, and selecting an arrow also selects its two ends. Connect and the Incident panel's arrow insertion use the first two selected boxes, in the order selected. Dragging a box moves it; dragging from a box's connector to another box adds an arrow between them. While a drag runs, an outline follows the pointer, and the drawing is redrawn when the drag ends. Double-click, Enter, or F2 edits the label of the focused box, group, or arrow in place. The line tool sets an arrow's line and which of its ends have arrowheads: the end, the start, both, or neither. The shape tool sets a box's shape or gives the box one icon of the owner's deck icon list (Report Composition REQ-RC-119); it lists each icon by its glyph and its name and offers `No icon`. The glyphs are deck content drawn by the owner's slide kit, not icons of §3.11. Arrange automatically removes every hand placement of the block. Each action is one change for Undo, and the Mermaid text in the drawer follows it. A flowchart the editor cannot read in full, and every other diagram type, is edited as text only and drawing editing is unavailable; for a flowchart the drawer names the first line the editor cannot read.

Design contract. The ribbon's Step menu sets the step from which the selected block, the selected image mark, or, in drawing editing, the selected boxes and arrows appear: `Always shown`, or a step from 1 to one past the slide's last step, at most 20. The ribbon's step control shows the slide at any of its steps as presenting shows it. While a slide is edited, a small step number beside each block, box, arrow, and mark that has a step identifies it; the number is a builder control, not slide content, and is not drawn in the slide list's thumbnails, in presenting, or in an export.

Design contract. Copy slide and dim the rest, in the ribbon's slide actions and the slide list's context menu, inserts a copy of the selected slide after it in which every block except the selected one is dimmed and, when the selected block is a flowchart in drawing editing, every box of it outside the selection is dimmed too. The original slide is unchanged. The ribbon's Dim action turns dimming on or off for the selected block or, in drawing editing, for the selected boxes. Dimmed content is drawn faded by the owner's slide kit and stays editable.

Design contract. The drawer MUST offer an Incident panel that finds the incident's events, hosts, accounts, findings, notes, and screenshots by search, one kind at a time. Each result is a compact row with the record's main text and, for an event, its time. A result can be dragged onto the canvas, or chosen and inserted from the keyboard through a menu of the insertions the current selection allows: text in the selected column, a box in the flowchart being drawn, an arrow from the focused box, or, for a screenshot, an image. A drop on the canvas offers the same menu at the drop point, with the insertion for that spot first. An event inserted on a flowchart box can become an arrow from that box to another box, labelled with the next number after the flowchart's numbered arrows or with the event's text; with two boxes selected, the arrow runs from the first to the second. Inserted content is ordinary deck content; the builder MUST NOT label, badge, or otherwise mark content that came from the incident. Findings appear only when the incident offers the findings surface. In the Events view each result also has a checkbox, the view offers `Select all shown`, and `Draft map` inserts after the selected slide a new slide holding a map of the selected events, drawn under the owner's drafting rules (Report Composition REQ-RC-143), with the events' key beside it, and selects that slide. At most 50 events can be selected; a further checkbox stays listed and is announced as unavailable. The drafted slide is ordinary deck content.

Design contract. The panel's Screenshots view is the screenshot picker. It MUST list the incident's evidence whose `preview_kind` is `image_inline`, each with its title and a small preview that is requested only when the item scrolls into view. When the slide holds content that came from events, the screenshots attached to those events MUST be listed first, under a heading that says so. An item whose `preview_eligibility` is not eligible shows Evidence's reason in place of the preview and MUST NOT be insertable. Evidence with any other preview kind is hidden by default. The picker MAY offer a control that shows the hidden evidence; shown items are not insertable. Omission behavior: without that control, the hidden evidence stays out of the picker.

Design contract. An image block MUST load its file through an Evidence preview handle and show it with the crop and covers applied to the pixels; covered pixels are opaque black, and marks are drawn over the result. The crop MUST be adjustable on the canvas and from the block controls. With an image block selected, the ribbon offers Highlight, Arrow, Label, and Cover: dragging across the image draws a highlight box, an arrow, a label, or a cover, and choosing one from the keyboard adds it, focused, in the middle of the image. Each mark and cover is then a focusable control that moves and resizes by drag or by keyboard and is removed with Delete; a label's words are edited in place, and the Color menu sets a mark's color. A new cover is drawn as removed pixels at once, never as a box over the original. An image block whose file Evidence does not preview MUST be drawn as a withheld placeholder of the block's size that shows Evidence's reason; the builder MUST NOT show that file by another path. An image block whose file was replaced after its crop, covers, and marks were set MUST be drawn as a withheld placeholder that says so and offers `Use the new file`, which shows the new file under the same crop, covers, and marks for the analyst to check.

Design contract. When a deck opens, a block holding text copied from a record that has changed since the text was copied, updated, or kept carries a small marker at its corner, and its slide carries one beside its thumbnail in the slide list; both use the stale styling of the semantic-state paragraph below, with a non-color cue and the accessible name `Changed in the incident`. Selecting the block shows `Changed in the incident` in the ribbon, a menu that names each changed record with its current text and offers `Keep mine`, and `Update` where the record's text now has a place in the block; activating the marker opens the same menu. When a record of the block offers `Update`, the menu also offers `Compare`, which opens the block's controls in the drawer and says so in its accessible description. There, for each such record, the builder shows the whole text now in the block or label and the whole text `Update` would put there, with each removed word struck through and each added word underlined, and it offers `Update` and `Keep mine`. A mark is drawn in the text's own ink, and each run of marked words has the accessible name `Removed` or `Added`. Nothing on the slide changes until the analyst chooses. The markers are builder controls, not slide content, and are not drawn in thumbnails, in presenting, or in an export.

Design contract. The header band MUST show the deck's save state at all times as the word `Deck` followed by one of the §10.1 labels, in one accessible text: `Syncing` while a save waits or is in flight, including unsaved changes kept across a lost connection or a reload; `Conflict` while a slide changed on both sides awaits the analyst's choice; `Saved` otherwise. The status strip's primary save label reports workbook work alone under §10.1 and does not change with the deck's state. In a conflict, the canvas MUST show both versions of each such slide side by side at the same scale, with one action to keep each. Under the two versions the canvas MUST list what differs between them: the slide's title, its speaker notes, and each differing block in slide order. For the title, the notes and a text block it shows both texts and underlines in each the words the other lacks; for a diagram block it shows both Mermaid texts and underlines in each the lines the other lacks. Each underlined run has an accessible name that says which version holds it. A block that differs in another way, or that only one version holds, is named without marks, and a version in which the slide was deleted has no list. The comparison, the list and their marks are builder controls, not slide content, and are not drawn in thumbnails, in presenting, or in an export.

Design contract. Export PDF MUST open a compact nonmodal panel in the drawer that offers one page per slide, the default, or one page per step, then shows progress in slides drawn with Cancel. On success the panel shows `Open` and `Download`; on failure it names the slide number, the slide title, and the owner's reason. The panel MUST list the deck's past exports, newest first, each with its time, its page choice, `Open`, and `Download`. The canvas, slide list, and save state stay usable while an export runs.

Design contract. Present MUST show the deck full screen from the selected slide, one slide at a time with its steps in order, drawn by the slide kit. Right Arrow, Space, and Page Down advance one step; Left Arrow and Page Up go back one step; Escape leaves presenting and returns focus to Present. Speaker notes are not shown while presenting.

Design contract. Every drag action MUST have a keyboard path through focusable controls that makes the same change: reordering slides, moving a block to another column or row, changing column widths and row heights, adjusting the crop, moving a box in a drawing, connecting two boxes, inserting a record from the Incident panel, selecting several boxes in a drawing, and drawing, moving, and resizing a mark or cover on an image. With a mark or cover focused, an arrow key moves it one step, Shift with an arrow key moves it further, and Alt with an arrow key resizes it. In drawing editing, Tab and Shift+Tab move between boxes, groups, and arrows; an arrow key moves the focused box one step and Shift with an arrow key moves it further; and Connect lists the other boxes. Menu controls count as focusable controls: a menu opens from its button with Enter, Space, or Down Arrow, moves with the arrow keys, and closes with Escape, returning focus to its button. An action that cannot apply at the moment stays listed and is announced as unavailable.

Design contract. A viewer opens decks, presents, and opens or downloads past exports. Create, Rename, Copy, Retire, slide and block controls, the drawer editors, Undo, Redo, and Export PDF are absent for a viewer, and the canvas and notes are read-only.

Design contract. With no decks, the deck list MUST be an operational empty state inside the workspace shell. When owner behavior permits creation, Create is the primary action; for a viewer the empty state is a compact status region with no create action. Loading, unavailable, and permission states follow §12.8.

Design contract. When owner behavior supplies `sheet_ref.kind='extension_workspace'` for `report_builder`, design state, active-surface indication, focus anchoring, visual fixture selectors, and accessibility relationships MUST preserve that extension workspace identity. Decks, slides, and blocks are identified by `composition_id`, `slide_id`, and `block_id`; design state MUST NOT substitute a deck title, slide number, list position, block position, visible label, local component ID, CSS class, or route helper name as their identity.

Design contract. Withheld, replaced-file, changed-record, stale, invalidated, unauthorized, conflicted, and failed-export states MUST use local workbook semantic-state styling from existing tokens such as `{colors.semantic-caution}`, `{colors.semantic-conflict}`, `{colors.ink-muted}`, and `{components.focus-ring.border}`. The builder MUST NOT introduce a builder-only color scale outside the slide, hidden instruction text, or label-only state that lacks a non-color cue.

Design contract. Escape follows the Report builder rows of §8.5. Closing the drawer or leaving presenting returns focus to the control that opened it. Deleting a slide moves focus to the next slide in the list, or to the previous slide when the deleted slide was last. Save-state announcements use the existing save-state rows of §14.2; other announcements follow its Report builder rows, and authorization loss uses an assertive announcement under §12.8.

Non-goal. This subsection does not define deck routes, the deck document, slide-kit drawing, diagram parsing or conversion, image handling, export behavior, WebSocket payloads, authorization, storage, the slide theme's colors, or public wire shapes, and adds no token or §15.2 fixture row. Product conformance remains owned by the Report Composition NLSpec and Core owner documents. Omission behavior: without a claimed Snapshot and Reporting profile and its `report_builder` workspace, no Report builder entry appears.

## 14. Accessibility contract

### 14.1 Accessibility conformance matrix

Design contract. `dark_graphite` MUST satisfy WCAG 2.2 AA for all required state-bearing text, controls, focus indicators, and non-text state markers. This design contract owns the local token-pair matrix in §14.3; it does not redefine the external standard.

| Requirement family | Required behavior |
| --- | --- |
| Keyboard access | Every action reachable by pointer is reachable by keyboard unless the action is pointer-only by owner behavior and has a keyboard alternative. |
| Focus visibility | Focus indicator uses `{border.focus}` or a token-pair row in §14.3. |
| Focused editor containment | §12.5 applies at supported and below-minimum widths, including CSS zoom; each fitting focused editor or correction control is fully revealed. |
| State communication | Conflict, pending, invalid, read-only, selected, disabled, evidence blocked, auto-resolved, dismissed, and unresolved states have non-color cues. |
| Accessible names | Icon-only controls use §3.11 accessible names. Rows include human-readable surface context and are not named only by `record_id`. |
| Heading hierarchy | The incident identity is the single level-one heading under §7.1. Workspace, Inspector and peer section headings are subordinate level-two headings; their nested sections follow the semantic hierarchy. Disclosure content does not become part of its invoking heading. |
| Reduced motion | §6.3 governs reduced-motion behavior. |
| Live regions | §14.2 governs announcements. |

Design contract. Inspector checks MUST cover 200% text enlargement, 320px
vertical-content reflow, and simultaneous line-height 1.5, paragraph spacing 2,
letter spacing 0.12 and word spacing 0.16 font-size multiples. Ordinary text
requires 4.5:1 contrast and relevant non-text state 3:1. The 28px field-action
minimum is a product choice, distinct from WCAG target-size exceptions. These
inspector checks alone do not establish whole-page conformance.

### 14.2 Live-region event matrix

The Find events below apply to Timeline, Hosts and Identities under Core 03
§13.5. Authority retirement clears protected Find state without announcing the
retired search term or cell contents.

Design contract. Live-region behavior MUST use this matrix.

| Event | Live-region behavior | Required announcement content |
| --- | --- | --- |
| Save state changes to `Syncing` | Polite. | `Syncing changes`. |
| Save state changes to `Saved` | Polite only after prior non-saved state. | `Saved`. |
| Save state changes to `Conflict` | Assertive. | `Conflict. <count> unresolved` when count is present. |
| Write rejected after its editor closed | Assertive, once per rejection; replaces the save-state announcement that the same rejection would cause. | Field label, row label and that the edit was not saved; no raw identifier or server detail. |
| Same-field conflict opens | Assertive. | Field label and conflict state. |
| Client transaction recovery opens | Polite. | Queued edit blocked and recovery actions available; no raw identifier or server detail. |
| Incident access check begins | Polite, once per uncertainty episode. | Access is being confirmed; protected content is hidden and unsaved work is kept. |
| Incident access check fails | Assertive, once per failed check. | Access could not be confirmed; checking continues automatically and `Retry` is available. |
| Evidence preview blocked | Polite. | Evidence title or row context plus blocker. |
| Evidence upload failed | Assertive. | Evidence or upload context plus failure state. |
| Inspector initial load or refresh starts | Polite, once per admitted read transition. | Region and progress; intentionally unrequested resources do not announce loading. |
| Inspector background read becomes stale | Polite, once per admitted outcome. | Region, retained-observation qualification and available read recovery. |
| Inspector validation or explicit recovery fails | Assertive when immediate action is required, once per attempt/outcome. | Safe local failure and owner-permitted correction or recovery. |
| Inspector ordinary write succeeds | Existing save-status or recovery announcement owns the outcome; local copy does not repeat it. | Saved state; distinguish outstanding display refresh. |
| Timeline file admission rejection or actionable recovery outcome | One local assertive source, keyed by owner event/outcome identity. | Admission reason or filename and stage-specific recovery explanation. |
| Timeline file progress | One local polite source; Inspector copies remain silent. | Filename and current operation stage. |
| Timeline file completed history or disclosure changes | No extra saved acknowledgement; existing save-status owns success. Remounting retained detail does not replay outcomes. | Counts and source details remain inspectable without announcement duplication. |
| Inspector attention navigation or layout change | No additional outcome announcement. | Original owner retains attempt/outcome deduplication. |
| Inspector outcome rerenders or remounts | No additional outcome announcement. | A newly attempted recovery is a distinct outcome even if message text is unchanged. |
| Presence update only | No live announcement. | None. |
| Auto-resolution batch complete | Polite. | Count auto-resolved and count unresolved. |
| Toast warning or error | Follows toast severity. | Message text plus action name if present. |
| Menu open/close | No live announcement beyond focus and ARIA state. | None. |
| Column Apply width, Fit, Restore default or Reset columns completes | Polite, once per completed operation. | Field and result; header-only or capped fit when applicable. |
| Header drag movement | No live announcement for each movement. | Current header geometry and explicit Columns controls remain available. |
| Cell range completes | Polite, once per completed gesture or keyboard extension. | Selected row and column counts; no record identifiers or cell contents. |
| Timeline multi-cell range active | Accessible description while selected; do not repeat dimensions on every internal move. | Enter/Tab traverse the range; Escape returns to ordinary navigation. |
| Timeline range collapses through Escape | Polite, once. | Selection collapsed to the active cell; no record identifiers or cell contents. |
| Cell range gesture is canceled by a refused edit | Polite, once per transition. | Selection canceled. |
| Cell range pointer movement | No live announcement for each movement. | Tentative outline remains available visually. |
| Find results settle | Polite, once for the latest settled input/snapshot. | Matching-cell count in loaded rows; no searched text. |
| Find navigation completes or wraps | Polite, once per admitted movement. | Current ordinal/count and `Wrapped to beginning` or `Wrapped to end` when applicable. |
| Find cannot leave a refused edit or loses its target | Polite, once per transition. | The edit needs attention, or matching cell no longer available. |
| Report builder slide or block move completes | Polite, once per completed move. | The new position, such as `Slide 3 of 8` or the block's row and column; no deck text. |
| Report builder drawing change completes | Polite, once per completed move, connection, insertion, or deletion. | What changed, such as `Box moved`, `Arrow added`, or `Box deleted`; no deck text. |
| Report builder Incident panel results settle | Polite, once for the latest settled search. | The number of results and their kind; no searched text. |
| Report builder map drafted | Polite, once per draft. | `Map drafted` with the number of events, boxes, and lines; no deck or record text. |
| Report builder changed records found when a deck opens | Polite, once per opening. | The number of slides with changed records; no record text. |
| Report builder update or keep completes | Polite, once per choice. | `Updated` or `Kept`; no record text. |
| Report builder drawing editing unavailable | No live announcement. | The drawer's text names the first line the editor cannot read. |
| Report builder diagram text stops parsing | Polite, once per new error, not per keystroke. | `Diagram not drawn` and the error's line number. |
| Report builder diagram layout fails | Polite, once per new fault. | `Diagram not drawn. The diagram could not be laid out.` |
| Report builder small-text warning appears | Polite, once until the condition clears. | The small-text warning and the name of the split action. |
| Report builder export starts | Polite. | `Export started`. |
| Report builder export progress | No live announcement for each slide drawn. | The progress control exposes slides drawn and the total. |
| Report builder export completes | Polite. | `Export ready`, with `Open` and `Download` available. |
| Report builder export fails | Polite. | Slide number, slide title and the owner's reason. |
| Report builder presenting moves to another slide | Polite, once per slide change; steps within a slide do not announce. | `Slide <n> of <total>`. |
| Report builder image withheld | No live announcement. | The placeholder's accessible text carries Evidence's reason. |

### 14.3 Contrast pair matrix

Design contract. Required foreground/background pairings are closed to this matrix for required fixtures. Unlisted foreground/background pairings are invalid in required fixtures.

| `contrast_pair_id` | Foreground token | Background or computed background | State context | Minimum ratio | Text size class | Alpha composition | Accepted contexts | Fixture coverage |
| --- | --- | --- | --- | ---: | --- | --- | --- | --- |
| `cp.body.canvas` | `{colors.ink}` | `{colors.canvas}` | Text | 4.5:1 | Normal | None | Shell body, grid surround | `D-VFIX-001` |
| `cp.body.surface1` | `{colors.ink}` | `{colors.surface-1}` | Text | 4.5:1 | Normal | None | Inspector, menus, panels | `D-VFIX-002` |
| `cp.muted.surface1` | `{colors.ink-muted}` | `{colors.surface-1}` | Text | 4.5:1 | Normal | None | Metadata, secondary labels, and inspectable dismissed mention labels and markers | `D-VFIX-001`, `D-VFIX-004` |
| `cp.muted.surface2` | `{colors.ink-muted}` | `{colors.surface-2}` | Text | 4.5:1 | Normal | None | Label of a loading button, read-only field text | None; computed from tokens under `D-AC-124` |
| `cp.subtle.surface2` | `{colors.ink-subtle}` | `{colors.surface-2}` | Text | 4.5:1 | Normal | None | Low-emphasis metadata | `D-VFIX-001` |
| `cp.accent.onaccent` | `{colors.on-accent}` | `{colors.accent}` | Text/control | 4.5:1 | Normal | None | Primary button text | `D-VFIX-009` |
| `cp.focus.surface` | `{colors.hairline-focus}` | `{colors.surface-1}` | Focus indicator | 3:1 | Non-text | None | Focus ring against panel | `D-VFIX-009` |
| `cp.conflict.surface` | `{colors.semantic-conflict}` | `{colors.surface-1}` | State marker | 3:1 | Non-text | None | Conflict marker, error border | `D-VFIX-003` |
| `cp.caution.surface` | `{colors.semantic-caution}` | `{colors.surface-1}` | State marker | 3:1 | Non-text | None | Pending, warning, unsupported preview | `D-VFIX-006` |
| `cp.success.surface` | `{colors.semantic-success}` | `{colors.surface-1}` | State marker | 3:1 | Non-text | None | Successful attach, completed task | `D-VFIX-007` |
| `cp.destructive.surface` | `{colors.semantic-destructive}` | `{colors.surface-1}` | Text/control | 4.5:1 | Normal | None | Destructive action labels | `D-VFIX-008` |
| `cp.overlay.text` | `{colors.ink}` | `{colors.overlay-scrim}` composited over `{colors.canvas}` | Overlay text | 4.5:1 | Normal | Source-over alpha composition | Overlay inspector/dialog text | `D-VFIX-002` |
| `cp.accent-hover.onaccent` | `{colors.on-accent}` | `{colors.accent-hover}` | Hover | 4.5:1 | Normal | None | Primary button text on hover | None; computed from tokens under `D-AC-087` |
| `cp.accent-active.onaccent` | `{colors.on-accent}` | `{colors.accent-active}` | Pressed | 4.5:1 | Normal | None | Primary button text when pressed | None; computed from tokens under `D-AC-087` |
| `cp.body.surface3` | `{colors.ink}` | `{colors.surface-3}` | Hover | 4.5:1 | Normal | None | Neutral control text on hover | None; computed from tokens under `D-AC-087` |
| `cp.body.surface4` | `{colors.ink}` | `{colors.surface-4}` | Pressed | 4.5:1 | Normal | None | Neutral control text when pressed | None; computed from tokens under `D-AC-087` |
| `cp.destructive.surface2` | `{colors.semantic-destructive}` | `{colors.surface-2}` | Hover | 4.5:1 | Normal | None | Destructive action label on hover | None; computed from tokens under `D-AC-087` |
| `cp.destructive.pressed` | `{colors.on-accent}` | `{colors.semantic-destructive}` | Pressed | 4.5:1 | Normal | None | Destructive action label when pressed | None; computed from tokens under `D-AC-087` |
| `cp.graph-vertex.surface1` | `{colors.ink-muted}` | `{colors.surface-1}` | Mark | 3:1 | Non-text | None | Graph drawing vertex | None; computed from tokens under `D-AC-109` |
| `cp.graph-line.surface1` | `{colors.ink-subtle}` | `{colors.surface-1}` | Mark | 3:1 | Non-text | None | Graph drawing line and arrowhead at full opacity | None; computed from tokens under `D-AC-109` |
| `cp.graph-muted.surface1` | `{colors.ink-tertiary}` | `{colors.surface-1}` | Mark outside the selection | 3:1 | Non-text | None | Graph drawing vertex, and line at full opacity, not joined to the selection | None; computed from tokens under `D-AC-109` |
| `cp.graph-selected.surface1` | `{colors.ink}` | `{colors.surface-1}` | Selected or pointed-at mark | 3:1 | Non-text | None | Graph drawing selected vertex, its ring, the selected line and the mark under the pointer | None; computed from tokens under `D-AC-109` |
| `cp.graph-label.surface1` | `{colors.ink}` | `{colors.surface-1}` | Text | 4.5:1 | Normal | None | Graph drawing label on its backdrop | None; computed from tokens under `D-AC-109` |

Design contract. Alpha colors MUST be composited against the declared background before contrast calculation. Disabled states that communicate information MUST meet the declared text or non-text target for that state. Focus indicators MUST be evaluated against adjacent colors, not only against the main background.

## 15. Visual fixtures and implementation guidance

### 15.1 Visual fixture execution contract

Design contract. Visual fixture evidence is design evidence only. It MUST NOT be treated as Core 05 claim-bearing timed or fixture-sensitive publication evidence unless Core 05 publication requirements are separately satisfied.

Design contract. Every visual fixture MUST use this execution contract.

| Field | Required value or rule |
| --- | --- |
| Browser baseline | Chromium, headed mode, exact build supplied by the active visual harness artifact. If no exact build is recorded, fixture evidence is invalid. |
| Device scale factor | `1`. |
| Zoom | `{layout.zoomDefault}`. |
| Theme | `dark_graphite`. |
| Density | `{density.default-mode}` unless fixture row declares another density from §3.9. |
| Font fallback | Registry font stack; custom font files MUST NOT be distributed to users as evidence artifacts. |
| Seed data | Stable fixture dataset ID declared in the row. |
| Dynamic masks | Capture-specific declaration of a stable generated-metadata text target, fixed replacement and exact expected visible cardinality; reject missing, multiple, overlapping or source-intersecting targets. No attribute or source-text rewriting. |
| Scroll anchor | `top_left`, `row:<record_id>`, `cell:<record_id>:<field_key>`, `right_edge`, or `status_strip`. Missing anchor is fixture failure. |
| Crop rule | `full_viewport`, `selector:<stable selector>`, or `region:<x,y,width,height>`. |
| Diff tolerance | `0` pixel mismatch unless the fixture row declares a non-zero tolerance with rationale. |
| Artifact naming | `design/<fixture_id>/<viewport>/<theme>/<density>/<artifact_kind>.png` plus metadata JSON. |
| Failure output | Retain expected, actual, diff, metadata, mask summary, and validation summary. |

### 15.2 Visual fixture registry

Design contract. The representative Timeline dataset is
`timeline-investigation-rich-v1`, initially content revision `1`. It contains
twelve authored events in one synthetic service-account investigation, with
stable semantic row keys and meaningful values in every Core 01 §7.4.1
default-visible field. Their existing order and `cartulary.view.timeline.v2`
remain unchanged. Complete semantic coverage accounts for all 24 Timeline
fields: ten source text fields, four action-managed collections, and ten
derived/system-managed fields. Technical `record_id` and `row_version` are
separate. Coverage does not require hidden fields in a golden image.

Design contract. Core events use distinct fixed UTC timestamps, explicitly
authored local-time strings, fictional analysts and objects, documentation-range
addresses, reserved example domains, varied source/stage text and synopsis
lengths, and multiline inert RAW excerpts. Zero, one, and multiple associations
are distributed across the narrative. The visual and interactive consumers
share verified core source values and semantic relationships; deterministic
continuations produce 48 rows for the three primary visual shells and 66 rows
for interactive review. Other rich visual scenarios use the twelve-event core. Sparse,
missing, empty, error, and workflow edge specimens remain separate.

Design contract. Every capture containing a populated Timeline grid, including
its background behind menus, inspectors, authoring and recovery panels, MUST
seed the complete twelve-event investigation. The three primary shell captures
retain 48 rows. Focused scenarios may add separately keyed, fully populated
mutable specimens; they MUST NOT mutate the common core to manufacture their
workflow states. Query filters and grouping retain their scenario purpose and
may display a subset. Core and scenario rows are selected by semantic identity.
Existing empty/loading/unavailable grid states and the explicitly sparse
inspector reading specimen remain separate. Each capture MUST have an executable
rich, intentional-empty/state, or intentional-sparse declaration joined to its
exact capture identity; undeclared Timeline capture data is a preparation failure.
All ten default-visible fields remain populated in rich source records even
when viewport width leaves later columns outside the frame. This requirement
changes fixture content, not production column widths, defaults, or focus rules.

Design contract. Authored source content MUST survive capture preparation
unchanged, including Date Entered, activity dates, RAW Activity, Synopsis,
fictional Analyst names, collection labels, and synthetic evidence filenames.
ISO- or UUID-shaped source text is not generated metadata. Only explicitly
declared generated metadata surfaces may be normalized under the Testing
Harness contract. Normalization MUST NOT alter persisted values, targeting
identifiers, or subsequent behavior/accessibility observations.

Design contract. Retain the three shell captures and their distinct declared
query/control states. The current/capture/review layout studies at 1440×900,
1280×720, 1024×720, and 768×640 remain twelve supporting attachments, not
defaults or committed goldens. Rich Details, Relationships, and Evidence
observations use the `evidence-collected` record at 1440×900 and 768×640; they
augment the unchanged sparse inspector specimen. The workbench amendment retains these fixture identities and adds the named
state coverage in §15.2A. Existing goldens MUST NOT be replaced before their
intended state transitions are verified; document adoption is not a capture.

Design contract. The canonical shell selects `authentication-anomaly` by its
semantic mapping and focuses the selected committed row's first visible Date
Entered cell with non-scrolling focus at the top-left origin. Its focused cell
MUST be mounted, visible and actually focused, its selected record MUST match
the declaration, applicable window/shell/grid offsets MUST be zero, and the
inspector and editors MUST be closed with no unsaved mutation. Toolbar, grid,
gutter, inspector opener, and status landmarks MUST remain visible. Correct
geometry, focus and offsets MUST hold over three consecutive animation frames.
Synopsis-focus interaction coverage remains independent. Active-edit captures
retain the scroll position established by focusing the declared editor and MUST
verify that editor is fully in the viewport and actually focused. A top-left
reset that hides the editor does not demonstrate the active-edit state.
Sparse inspector History and public-error captures establish their section-start
anchors after metadata normalization. The rollback confirmation is centered in
the inspector scrollport with Cancel focused; its source specimen remains sparse.
These anchors MUST remain correct across the same three-frame observation and
capture boundary, rather than inheriting offsets from earlier interactions.

Design contract. The visual fixture registry is closed to the rows below for this revision.

| Fixture ID | Required state | Viewport | Zoom | Density | Theme | Scroll normalization | Dynamic masks | Crop rule | Pass condition |
| --- | --- | --- | --- | --- | --- | --- | --- | --- | --- |
| `D-VFIX-001` | Default Timeline workbook shell with the inspector closed, view-bar query controls after saved-view actions, compact view bar, compact Timeline grid, row gutter, header affordances, selected declared row, focused Date Entered cell, explicit inspector opener, status strip, Core 01 default Timeline fields, and no admin-card dominance above the active grid. | `1440x900 CSS px` | `{layout.zoomDefault}` | `compact` | `dark_graphite` | `top_left` | Declared account-attribution metadata, generated timestamps and technical IDs. | `full_viewport` | All required default shell regions are visible in the first viewport, the inspector is closed, admin/control content is absent unless explicitly opened, and token pairs pass §14.3. |
| `D-VFIX-002` | Inspector open adjacent at base viewport. | `{layout.baseViewport}` | `{layout.zoomDefault}` | `{density.default-mode}` | `dark_graphite` | `cell:rec_timeline_001:timeline.activity_synopsis_text` | Declared account-attribution metadata, generated timestamps and technical IDs. | `full_viewport` | Grid remains visible; inspector sections follow active config order including Workflow when declared. |
| `D-VFIX-003` | Same-field conflict cell and resolver. | `1280x720 CSS px` | `{layout.zoomDefault}` | `{density.default-mode}` | `dark_graphite` | `cell:rec_timeline_conflict:timeline.activity_synopsis_text` | Declared account-attribution metadata, generated timestamps and technical IDs. | `selector:[data-design-fixture='conflict']` | Conflict marker, local draft, saved value, and actions visible. |
| `D-VFIX-004` | Unresolved, resolved, auto-resolved, and dismissed chips. | `1280x720 CSS px` | `{layout.zoomDefault}` | `{density.default-mode}` | `dark_graphite` | `row:rec_timeline_mentions` | Declared account-attribution metadata and technical IDs. | `selector:[data-design-fixture='chips']` | Four chip states have distinct non-color cues. |
| `D-VFIX-005` | Presence at header, row, and cell with overflow. | `1280x720 CSS px` | `{layout.zoomDefault}` | `{density.default-mode}` | `dark_graphite` | `row:rec_timeline_presence` | Declared account-attribution metadata. | `full_viewport` | Presence ordering and `+N` labels follow §10.3. |
| `D-VFIX-006` | Evidence states: available, blocked preview, pending upload, failed upload, quarantined. | `1280x720 CSS px` | `{layout.zoomDefault}` | `{density.default-mode}` | `dark_graphite` | `row:rec_evidence_matrix` | Declared generated metadata only; preserve evidence filenames and source values. | `selector:[data-design-fixture='evidence']` | Evidence badges and actions follow §11. |
| `D-VFIX-007` | Save-state strip for `Syncing`, `Saved`, and `Conflict`. | `1280x720 CSS px` | `{layout.zoomDefault}` | `{density.default-mode}` | `dark_graphite` | `status_strip` | Declared generated timestamps. | `selector:[data-design-fixture='status-strip']` | One primary save label visible and accessible. |
| `D-VFIX-008` | Destructive actions in History, Relationships, and Workflow inspector states. | `1280x720 CSS px` | `{layout.zoomDefault}` | `{density.default-mode}` | `dark_graphite` | `cell:rec_timeline_history:timeline.activity_synopsis_text` | Declared account-attribution metadata and technical IDs. | `selector:[data-design-fixture='destructive-actions']` | Destructive actions have label text, destructive styling, and declared Workflow coverage when applicable. |
| `D-VFIX-009` | Component state matrix sample. | `1280x720 CSS px` | `{layout.zoomDefault}` | `{density.default-mode}` | `dark_graphite` | `top_left` | None. | `selector:[data-design-fixture='components']` | Required component states render and pass §14.3. |
| `D-VFIX-010` | Narrow desktop shell. | `1024x720 CSS px` | `{layout.zoomDefault}` | `{density.default-mode}` | `dark_graphite` | `top_left` | Declared account-attribution metadata, generated timestamps and technical IDs. | `full_viewport` | Built-in tabs collapse to `Surfaces`; required controls remain reachable. |
| `D-VFIX-011` | Compact desktop shell. | `768x640 CSS px` | `{layout.zoomDefault}` | `{density.default-mode}` | `dark_graphite` | `top_left` | Declared account-attribution metadata, generated timestamps and technical IDs. | `full_viewport` | Query detail moves to Query; the conditional scope row and footer save state remain visible. |
| `D-VFIX-012` | Successful, filtered, responsive, density, and read-only empty query states. | `1280x720 CSS px` plus declared responsive captures | `{layout.zoomDefault}` plus `200%` | `{density.compact-mode}`, `{density.default-mode}`, and `{density.comfortable-mode}` | `dark_graphite` | `top_left` | Declared technical IDs. | `selector:[data-design-fixture='empty-state']` | Production Workbook and shared Network Analysis grids distinguish filtered empty from successful empty, preserve the owned draft only when authorized, and keep their state regions within the grid work area. |
| `D-VFIX-013` | Immediate and delayed initial-loading states for one held production generation. | `1280x720 CSS px` | `{layout.zoomDefault}` | `{density.default-mode}` | `dark_graphite` | `top_left` | Declared technical IDs. | `selector:[data-design-fixture='delayed-loading']` | Immediate owner-label copy precedes the exact delayed sentence at `2,000ms`; neither phase offers Retry or presents records. |
| `D-VFIX-014` | Stale refresh with retained authorized rows and unavailable initial load without rows. | `1280x720 CSS px` | `{layout.zoomDefault}` | `{density.default-mode}` | `dark_graphite` | `top_left` | Declared technical IDs. | `selector:[data-design-fixture='error-presentation']` | One production Playwright scenario captures both §10.8 grid loci, their distinct row-retention postures, owner-authorized Retry, focus preservation, and live priority; permission loss is separately proven as a transient clear-before-navigation behavior. |

Design contract. The authored machine projection of this registry MUST use
schema version `cartulary.frontend_visual_fixture_registry.v6`. A current
implementation fixture MAY declare one optional `design_contract_id`. Each
`D-VFIX-001` through `D-VFIX-014` value MUST occur on exactly one current
fixture, and no other `design_contract_id` is valid. Implementation-support
fixtures that do not claim one of these design rows MUST omit the field.

### 15.2A Workbench fixture coverage

Design contract. The existing fixture owners MUST incorporate these state
variants through the canonical visual/accessibility harness before claiming the
workbench revision. This table extends required coverage, not fixture identity
or the machine registry schema. Each design ID remains bound to one fixture
scenario; that scenario can capture its named variants.

| Existing fixture | Additional states | Visual risk and required observation |
| --- | --- | --- |
| D-VFIX-001 | Closed dock and combined footer. | Grid-first default, visible navigation and distinct save/lifecycle state. |
| D-VFIX-002 | Record, Work and Recovery; full long-source reader; ordinary retained draft; Work empty, twenty pins, refused overflow and unavailable pin. | One attachment, exact source access, readable identity/actions and honest session scope. |
| D-VFIX-007 | Accepted write with failed refresh and retained ordinary authoring. | Accepted receipt cannot look unsaved; retained authoring remains distinct. |
| D-VFIX-010 and D-VFIX-011 | Each destination overlay with long labels and short/empty grids. | Correct width/height bounds, focus containment and persistent footer save state. |
| D-VFIX-014 | Independent sibling read failure, Not applied query, outside-query navigation and unavailable target. | Prior authorized content/labels remain correctly associated; local recovery is visible. |

Design contract. Synthetic specimens MUST include null/empty and uncertain
dates, long raw text and labels, equal display labels with distinct identities,
metadata-only evidence, conflicts and zero results. Only owner-approved unstable
metadata may be masked; source text and failure states MUST NOT be concealed.
A screenshot proves its fixture rendering, not discoverability, correctness of
saved data or a timed claim.

### 15.3 Coding-agent and developer guidance

Design contract. Coding agents and implementers MUST use stable selectors based on design fixture IDs, `view_schema_id`, `record_id`, `field_key`, and semantic icon IDs. They MUST NOT assert against incidental DOM hierarchy, visible row number, SQL table name, projection table name, or package-specific icon name.

The Dynamic masks column refers only to declared generated metadata or
explicit non-source visual regions. It never authorizes pattern matching or
replacement within authored source values. Executable capture-specific targets,
replacements and cardinalities live in the harness normalization policy.

Design contract. Generated screenshots, fixtures, or implementation examples MUST NOT include live incident content, raw evidence bytes, credentials, object-store keys, or live actor names. Fictional source-field Analyst values remain authored content; generated account-attribution metadata follows the declared normalization policy.

## 16. Boundaries, non-goals, future profiles, and external dependencies

### 16.1 Owner boundaries

Design contract. The boundary table below is binding for this document.

| Subject | Owner |
| --- | --- |
| Implementation conformance, profile scope, and authority order | Core 00 through Core 04. |
| Claim-bearing timed or fixture-sensitive publication | Core 05. |
| Domain vocabulary and forbidden substitutions | `domain.md`, with owner sections governing behavior. |
| Public routes, wire shapes, view schemas, field keys, projection contracts, job contracts, storage boundaries | Core 01. |
| Record model, history, mentions, indicators, evidence, parties, task requests, decisions, artifacts, closed vocabularies | Core 02. |
| Workbook interactions, collaboration, save state, presence, conflict resolution, evidence workflow, workflows | Core 03. |
| Authentication, authorization, trust boundaries, deployment, evidence security, export release boundaries | Core 04. |
| Repo-local package boundaries, grid adapter, generated contracts, developer workflow | Development, bootstrap, testing, and frontend guides as subordinate implementation-support artifacts. |
| Future screenshots, Figma files, or mockups | Illustrative examples only unless later adopted as governing design artifacts. |

### 16.2 Current non-goals

Non-goal. The items in this table are intentionally outside this revision. Omission behavior is binding.

| Item | Current behavior | Omission semantics |
| --- | --- | --- |
| Light theme | Not supported. | No theme switcher entry; omission is conformant. The light slide theme inside the Report builder canvas (§13.2) is deck content drawn by the slide kit, not an application theme. |
| Dedicated high-contrast theme | Not supported as a separate theme. | Omission is conformant; required `dark_graphite` accessibility criteria still apply. |
| Account profile fields beyond display name | Not supported. | No editable email/login identifier, locale, time-zone, notification, theme, global default incident, global `home_sheet_ref`, custom density, or row-height controls. |
| Mobile/touch-specific design | Not supported. | Below-minimum inline-size behavior follows §7.4 and does not claim design conformance. |
| Generated report artifact design | Not owned by this design contract. | The limited job-control companion in §16.5 does not define rendered artifact design. The Report builder workspace is §13.2; its exported PDF is drawn by the owner's slide kit, not by this contract. |
| Long-form report editor | Not supported. | The Report builder (§13.2) edits slide decks only; no written-document, page-flow, or word-processor editor appears. |
| External visual reference board | Non-authoritative. | Inspiration only; it cannot override token, state, or surface contracts. |
| All-surfaces-as-primary-tabs shell | Rejected for this revision. | Required system views remain in footer `More views`; built-in footer tabs remain primary at base viewport. |
| Command-palette-only system-view access | Rejected for this revision. | Required system views MUST be reachable from the shell. |
| General deployment settings and all-incident catalog | Rejected for this revision. | Deployment administration exposes only the panels in §4.5; no `General settings`, all-incident catalog/search/count/metadata, or cross-incident policy-default editor appears. |
| Deployment-admin-driven incident membership | Rejected for this revision. | Incident membership controls remain incident-role authorized and are not exposed solely because the user is a deployment administrator. |

### 16.3 Future-profile candidates

Non-goal. Future-profile candidates MUST NOT be claimed as current behavior from this document.

| Candidate | Required future closure before support |
| --- | --- |
| Light theme | Complete token registry, contrast matrix, visual fixtures, switching persistence, and fallback behavior. |
| Dedicated high-contrast theme | Complete token registry, forced-color behavior, assistive-technology fixture set, and contrast criteria. |
| Mobile/touch profile | Breakpoints, gestures, target sizes, keyboard alternatives, inspector behavior, and fixtures. |
| Full reporting UI | External release review, approval artifacts, artifact browsing and fixture rules beyond §16.5. |
| Report builder additions | Written documents, PowerPoint export, sharing outside the organization or deployment, several people typing in one slide at once, comments, custom themes, a speaker-notes window, and saved Network Flow graph insertion each need an adopted Report Composition revision, §13.2 direction, and fixtures first. |
| Expanded icon package authority | Exact package, license posture, semantic icon ID registry, and fixture coverage. |

### 16.4 Blocking design decisions

Design contract. There are no blocking design decisions in this accepted revision. If a future edit adds a blocking decision, the document status MUST change to draft-blocked and design-conformance claims MUST fail until the blocking decision is resolved or moved to non-goal/future scope with omission semantics.

## 17. Do and do-not rules

### 17.1 Do

Design contract. Implementations and design revisions MUST preserve these rules:

- Make the grid the protagonist of the workspace.
- Keep `{colors.accent}` scarce, intentional, and accessible.
- Encode state with text or shape in addition to color.
- Keep conflict, evidence, and resolution feedback local to the affected row, cell, chip, or inspector section.
- Use compact hairlines and neutral surfaces to preserve density.
- Keep system views reachable without leaving the workbook shell.
- Show the user's current save/conflict state in the status strip.
- Keep raw capture inspectable after resolution or normalization.

### 17.2 Do not

Design contract. Implementations and design revisions MUST NOT do any of the following:

- Use the accent as the warning system.
- Turn routine row creation into a modal, wizard, approval, challenge ritual, or full-page flow.
- Make all required surfaces primary tabs.
- Hide required system views behind command-palette-only discovery.
- Create dashboard modules for coordination surfaces.
- Use color-only chips, color-only conflict markers, or color-only evidence state.
- Use raw object-store URLs, SQL table names, projection names, route helper names, vendor grid coordinates, package-specific icon names, component names, or styling classes as user-facing design concepts.
- Add neon threat maps, cinematic gradients, heavy glow, or decorative risk heatmaps to the live workbook shell.

## 18. Acceptance criteria

Design contract. Editorial adoption and implementation qualification MUST be
assessed separately. This document is ready to guide implementation when its
editorial and owner-boundary criteria close the design decisions. A rendered
design-conformance claim additionally requires every applicable token/schema,
behavior, accessibility and visual-execution criterion below to pass.
Document adoption MUST NOT substitute for those downstream results.

### 18.1 Editorial validation criteria

| ID | Requirement target | Evidence artifact | Pass condition | Failure condition |
| --- | --- | --- | --- | --- |
| `D-AC-001` | §1 | Document review | The document states that it is a design-direction contract and does not define Base Profile or extension-profile implementation conformance. | Scope statement missing or contradicted. |
| `D-AC-002` | §1 and §16 | Document review | The document states that Core 05 is publication-only for claim-bearing timed or fixture-sensitive criteria. | Core 05 is treated as runtime design owner. |
| `D-AC-003` | All accepted sections | Lint | No accepted normative section contains unresolved placeholder text. | Placeholder or unresolved blocker appears without non-goal or external dependency classification. |
| `D-AC-004` | §2 | Lint | Every normative paragraph uses a valid statement class or appears in a table introduced by a valid statement class. | Unmarked normative prose exists. |
| `D-AC-005` | §2 | Lint | Every **MAY** clause states omission behavior in the same paragraph, table row, or immediately following sentence. | Optional behavior lacks omission behavior. |
| `D-AC-006` | All exhaustive tables | Table audit | Every table declared exhaustive contains no duplicate case key and no omitted case in its declared scope. | Duplicate or missing declared case. |
| `D-AC-007` | All `Core restatement.` paragraphs | Owner-traceability audit | Every `Core restatement.` contains an exact owner reference or is reclassified. | Owner missing, broad, or unverifiable. |
| `D-AC-008` | §2.1 | Wording lint | No accepted normative prose contains informal permissive language outside declared exceptions. | Invalid wording pattern remains. |

### 18.2 Token and schema validation criteria

| ID | Requirement target | Evidence artifact | Pass condition | Failure condition |
| --- | --- | --- | --- | --- |
| `D-AC-010` | §3.1 and §3.2 | Token-schema validation | Document metadata and token registry are disjoint validation regions. | Metadata is exposed as token namespace or token key. |
| `D-AC-011` | §3.2 | Token-schema validation | Unknown keys, duplicate keys, unsupported scalar forms, cycles, and invalid body token usage fail validation. | Invalid token state is accepted. |
| `D-AC-012` | §3.3 | Scalar grammar validation | Every CSS-like token value validates under exactly one scalar grammar. | Token value validates under zero or multiple grammars. |
| `D-AC-013` | §3.5 | Token-resolution validation | All token references resolve without cycles. | Unknown reference or cycle exists. |
| `D-AC-014` | §3.6 | Body token-use validation | Body text refers to token-owned design values by token ID or design-literal registry row. | Undeclared token-owned scalar controls design output. |
| `D-AC-015` | §3.8 | Theme validation | `dark_graphite` is the only required theme; `light` and `high_contrast` have omission semantics. | Theme exposure or omission behavior is ambiguous. |
| `D-AC-016` | §3.10 and §3.11 | Icon registry validation | Every semantic icon ID used by the shell appears in the semantic icon registry. | Icon usage lacks semantic ID or fallback. |

### 18.3 Surface, layout, and responsive criteria

| ID | Requirement target | Evidence artifact | Pass condition | Failure condition |
| --- | --- | --- | --- | --- |
| `D-AC-020` | §7.2 | Surface-registry audit | The shell-exposure registry contains all fourteen required base-profile surfaces exactly once. | Required surface missing or duplicated. |
| `D-AC-021` | §7.2 | Surface-registry audit | The shell-exposure registry contains the three standardized optional workbook surfaces exactly once with omission semantics. | Optional surface missing, duplicated, or lacks omission behavior. |
| `D-AC-022` | §7.2 | Keyboard and pointer fixture | Required system views are reachable by keyboard and pointer from the shell, and selection completes to the requested active surface grid. | Required system view requires command palette, hidden route, or a visible option that does not complete surface activation. |
| `D-AC-023` | §7.4 | Responsive algorithm validation | Every inline size selects exactly one shell chrome mode, and every block size selects exactly one independent block-size state. | Shell chrome mode selection depends on block size, or either algorithm has an overlap or gap. |
| `D-AC-024` | §7.5 | Responsive fixture | Responsive overflow selects the same rendered location, truncation, popover, and accessible label for each declared inline size, and vertical-only resizing preserves top-bar chrome assignment. | Same inline size permits divergent shell-control placement during vertical-only resize. |
| `D-AC-025` | §7.4 | Below-minimum fixture | Below-minimum inline-size behavior is explicitly non-conformant or degraded with safe navigation preserved. | Below-minimum inline size claims design conformance or loses safe navigation. |
| `D-AC-026` | §§7.1–7.5, 15.2A | Workbench fixture review | Footer bands, single dock, exact boundary tiers and each named state variant satisfy Core 04 AC-593. | Independent sidebars, clipped save state, hidden query scope or stale geometry. |
| `D-AC-027` | §§8.3A, 8.5 | Keyboard/accessibility review | Commands borrowing, one-layer Escape and overlay/adjacent focus satisfy Core 04 AC-573–576. | Draft submission/discard on opening, stale retargeting or cascading Escape. |
| `D-AC-090` | §13.1 | Responsive geometry test | At every supported size the Network Analysis rows view shows its header row and at least three data rows at `{density.default-mode}` when the table has them; with less block size the query controls collapse to one row that names the applied query. | Fewer than three data rows shown while the table has them, or query controls that take the grid's block size when opened. |
| `D-AC-109` | §13.1 and §14.3 | Token and contrast test | Every color the graph drawing paints is one of the tokens §13.1 names, at full opacity but for a faint line at 0.25; no default color of the drawing library is painted; and each `cp.graph-*` pair meets its ratio. | A painted color outside the named tokens, a third opacity, a mark colored by protocol, port, table, direction or count, or a pair below its ratio. |
| `D-AC-110` | §13.1 | Interaction test | With `Drawing` shown, the region is one tab stop; moving the view, zooming, fitting and centering the selected object each have the keyboard path §13.1 names; a selection made in `Lists` is drawn selected, and a mark selected by pointer is the pressed Select control in `Lists`. | A pointer action with no keyboard path, a second tab stop inside the region, or a selection shown in one presentation only. |
| `D-AC-111` | §13.1 | State test | A selected mark differs from the resting mark by a cue other than color; a mark not joined to the selection is drawn at the least diameter or width; a line of unknown direction has no arrowhead; a several-edge line opens its list of edges; each case with no drawing shows its message and leaves `Lists` working. | A state told by color alone, an arrowhead on a line of unknown direction, or a missing drawing with no message. |
| `D-AC-112` | §13.1 and §6.3 | Reduced-motion test | In reduced-motion mode the drawing appears once with its final positions and no view change outlasts `{motion.duration-reduced-max}`; in every mode the pending state is a static marker with text. | Marks that move while arranging in reduced-motion mode, or a spinner as the only pending cue. |
| `D-AC-113` | §13.1 | Large-drawing test | A result whose drawing holds 1,000 lines takes the first row of the §13.1 table, and one whose drawing holds 1,001 takes the second, in every bucket and at every zoom. Under the second row a line that is selected, under the pointer or joined to the selection is at full opacity and every other line is faint. A label covers no part of the selected vertex's ring. A label drawn in descending flow count covers no part of a vertex whose flow count is at least its own vertex's. | Sizes or an opacity that change between buckets or with zoom, a faint line that is selected, pointed at or joined to the selection, a label over the ring, or a label drawn in descending flow count over a vertex whose flow count is at least its own vertex's. |
| `D-AC-117` | §13.1 | Responsive geometry test | At every supported size the Graph view's query controls are one row with their command, and opening them changes no box below that row. With a result shown and the contributor drawer open, the work area does not scroll, and the presentations' region and the drawer end inside it, in the Graph view and in the saved result viewer. In the viewer the list of saved graphs, the result and the drawer lie side by side. | Query controls shown open in the Graph view without their command, a work area that scrolls, a region, a drawer or a list of saved graphs that extends below the work area, or a viewer's drawer laid below its result. |
| `D-AC-118` | §13.1 | Interaction test | In a drawing whose hit areas overlap, a press at any point of a vertex's circle that no other circle covers selects that vertex, whatever was drawn after it. A press within 4 CSS px of several vertices and on none selects the one whose edge is nearest, and a press within the hit areas of a vertex and of a line selects the vertex. The mark drawn as pointed at is the mark the press acts on. | A press on a vertex's circle that selects another vertex or a line, a press beside several vertices that selects one whose edge is farther, or a press that acts on a mark other than the one drawn as pointed at. |
| `D-AC-119` | §13.1 | Interaction test | A label whose vertex has room for it on the right lies there. A label that the region's edge would cut on the right and that the region holds on the left lies on the left, after a fit, a zoom, a move of the view and a change of the region's size. A label that neither side holds lies on the right. | A label cut by the region's edge that the other side holds whole, or a label on the left that the right holds. |
| `D-AC-120` | §13.1 | State test | In the saved result viewer, as in unsaved exploration: the drawer names the selected object with its temporal context; a change of bucket leaves no object selected, no contributor drawer open and both lists on their first page; a selection absent from the list page shown is identified as off-page, and `Reveal selected object` shows its page and focuses its Select control. | A selection or a contributor drawer that outlives a change of bucket, a selected temporal object with no temporal context, or an absent selection with no `Reveal selected object`. |
| `D-AC-121` | §10.8, §13.1 | State test | A first graph refused for its vertices names that limit with its value and a way under it, offers the query controls and no `Retry graph`, and claims no earlier query. A later one says that the earlier graph still applies, and shows it. Every code of the Network Flow error registry that a route answers has text of its own. | An error code, reason token or limit key in visible or accessible text, a command that repeats a request refused for a limit, or a claim of an earlier result where there is none. |
| `D-AC-122` | §12.6, §13.1 | Responsive geometry and interaction test | At every supported size, opening each of the four popovers changes no box outside it, and its last entry is reachable. Escape closes it alone and returns focus to its control. Where the query controls about it were opened by their command, a second Escape closes them. | A control, a row or a drawing that moves when a popover opens, content that no scrolling reaches, an Escape that closes more than one layer or none, or focus that does not return. |
| `D-AC-123` | §13.1 | Responsive geometry test | With more tables than the strip holds, the active table's tab lies whole inside the strip and is marked after an import, after a choice of table and after the window narrows, and nothing but the strip has scrolled. | An active table with no marked tab in view, a page or a view that scrolls with the strip, or a strip that takes back an analyst's own scroll. |
| `D-AC-099` | §7.1 | Text-spacing geometry test | With enlarged text spacing at each band's least width, no control of the View bar lies over another and the parts give way in the stated order. | An overlap, or the actions control cut. |

### 18.4 State and interaction criteria

| ID | Requirement target | Evidence artifact | Pass condition | Failure condition |
| --- | --- | --- | --- | --- |
| `D-AC-030` | §10.1 | Algorithm test | Save-state selection returns exactly one of `Syncing`, `Saved`, or `Conflict` for every valid input combination and rejects invalid schema inputs. | Ambiguous label or unhandled input. |
| `D-AC-031` | §8.2 | State precedence test | Cell-state precedence produces one deterministic visual primary state plus declared co-displays. | State priority conflict or color-only state. |
| `D-AC-032` | §9.1 and §9.2 | Algorithm test | Chip-state selection is deterministic and rejects omitted, null, and invalid inputs according to schema. | Unhandled chip input or silent coercion. |
| `D-AC-033` | §11.2 | Evidence matrix test | Evidence UI validity classifies every lifecycle × overlay × preview combination. | Any combination unclassified or silently coerced. |
| `D-AC-034` | §10.2 and §10.3 | Presence algorithm test | Presence ordering and overflow are deterministic for equal timestamps and duplicate users. | Ordering depends on array order or map iteration. |
| `D-AC-035` | §8.3 | Shell-control test | The whole View-bar order of §8.3 holds on every adopted surface; controls that two surfaces share keep their inline offsets within 1 CSS px at one width; chip order and saved-view dirty state are deterministic. | Control ordering or dirty state differs across implementations. |
| `D-AC-036` | §8.5 | Keyboard test | `Esc` behavior follows the priority ladder and closes one layer only. | `Esc` closes multiple layers or wrong layer. |
| `D-AC-037` | §8.5 | Focus test | Focus restoration follows the fallback ladder when the invoking element no longer exists. | Focus lost or restored to an undefined target. |
| `D-AC-038` | §8.6 | Grid keyboard test | Grid keyboard behavior is defined for every key chord in every declared mode. | Key chord delegates to unspecified adapter behavior. |
| `D-AC-089` | §12.8 | Grid state review | A grid on a surface that never edits draws no interaction state and says in its accessible description that rows are read-only; a grid whose editing is withheld shows `read_only`. | An interaction-state message on a grid that never edits, or a description that omits the statement. |
| `D-AC-094` | §12.7 | Inspector state test | While a field's ordinary editor is attached, its draft, its write in flight and the outcome show at the editor and the owner contributes no attention entry; the entry appears when the editor detaches with that work unfinished. | An attention entry for an attached editor's own work, or no entry after detachment with unfinished work. |
| `D-AC-095` | §8.2 | Grid data-state test | A row block that needs refresh shows the grid's compact data state, `refreshing` while the refresh runs and `stale_error` when it fails; no row carries a stale marker of its own. | A stale marker on a row, or a failed refresh with no marker. |
| `D-AC-096` | §8.4 and §9.4 | Focus-return and layout test | A focus return to a cell leaves the grid's scroll position unchanged, with the cell in view or not; the arrival of the disclosure region moves no grid row, and a focused cell that was in view stays in view. | A scroll on a focus return, or a grid row moved by the region. |
| `D-AC-097` | §12.5 | Editor round-trip test | Editing a span of exact-sequence text submits the saved sequence with only that span replaced. | A changed code point outside the edited span, including a line ending. |
| `D-AC-098` | §12.7 | Inspector press test | Content that arrives in the body or in a nested scrollport during a press does not move the pressed element. | A pressed element that moves before release. |
| `D-AC-101` | §8.2 | Pending-cell test | With the write withheld, a cell shows the submitted value under its pending marker after an editor commit, an inspector submission and Clear contents, and the saved value after a paste, a fill and a tag assignment. | A saved value shown where the client holds the submitted one. |
| `D-AC-102` | §8.6 and §12.5 | Keyboard test | In a multiline grid editor `Alt+Enter` inserts a newline without committing, and `Shift+Enter` commits and moves up. In an inspector compact property row `Alt+Enter` inserts a newline, and `Shift+Enter` neither submits nor inserts. | A newline on `Shift+Enter`, a commit on `Alt+Enter`, or a submission on `Shift+Enter` in an inspector row. |
| `D-AC-103` | §12.7 | Attached-editor layout test | `Update` shows below the control with the unsaved change once the draft differs, and not before; `Close editor` stays in the control's row group. | `Update` in the control's line, or shown with no draft. |
| `D-AC-104` | §10.1, §10.5 and §10.8 | Status strip test | While the selected secondary row's target lies in Recovery, the strip shows `Review recovery` after the primary label in every band that shows the label, with its message visible in every band; in the compact band every footer-navigation label stays whole; no work-area notice repeats the message; the command opens the exact target. | A second notice, a band with the label and no command, or a command that opens the list in place of the target. |
| `D-AC-105` | §8.4 | Read-only command test | On a Timeline whose grid declares `read_only`, Clear contents is unavailable and exposes that state's owner label as its reason; on an editable Timeline it is available. | A Clear contents command that is available where nothing is writable and answers only with a refusal. |
| `D-AC-107` | §12.2 | Focus-retention test | A button that enters `loading` or `disabled` while it holds keyboard focus is still the active element afterwards, and a disabled one is no tab stop once focus has left it. | The document body as the active element after a command disables itself. |
| `D-AC-124` | §12.2, §12.3 and §14.3 | Component interaction test | A button and an icon button that wait for their own request resolve the foreground of their `loading` row and show the pending marker while they expose `aria-disabled=true`; an unavailable one resolves its `disabled` row; the pair `cp.muted.surface2` meets its ratio. | A waiting command drawn as an unavailable one, or the reverse. |
| `D-AC-126` | §3.9 | Grid focus test | In each density mode the focus indicator of a chip and of the in-cell conflict mark lies inside the visible box of its cell on all four sides and crosses no glyph of the chip's label. | A focus indicator cut by its cell, or drawn over the label. |

### 18.5 Component and surface criteria

| ID | Requirement target | Evidence artifact | Pass condition | Failure condition |
| --- | --- | --- | --- | --- |
| `D-AC-040` | §12.1 | Component audit | Every component family in §12.1 has a closed variant set. | Component family or variant open-ended. |
| `D-AC-041` | §12.2 | Component fixture | Component-state matrix contains one row or inherited rule for every required component variant. | Required variant has no visual, accessibility, activation, focus, or precedence mapping. |
| `D-AC-042` | §12.3 | Component fixture | Compound-state precedence cases resolve deterministically. | Compound state renders inconsistently. |
| `D-AC-043` | §13 | Surface audit | Every required surface has one row in the per-surface design table. | Required surface missing or duplicated. |
| `D-AC-044` | §13 | Surface audit | Optional surfaces have omission behavior. | Optional surface omission ambiguous. |
| `D-AC-045` | §13 | Owner-boundary audit | The per-surface design table does not define Core-owned field membership, write rules, or route behavior. | Design table becomes product behavior owner. |
| `D-AC-046` | §12.8 | Empty-state fixture | Empty-state behavior is defined for create-permitted and create-forbidden cases. | Empty state lacks reason or action rule. |
| `D-AC-087` | §12.2 and §14.3 | Component interaction test | Every enabled button, icon button, tab, menu item and action-bearing chip resolves a hover and a pressed state from the declared tokens that differs from its resting state, with the declared transition; disabled and loading controls show neither; each pointer-state pair of §14.3 meets its ratio. | A control with no pointer state, a state set outside the control layer, a hover on a disabled control, or a pair below its ratio. |
| `D-AC-088` | §12.8 | Paged-list interaction test | A result that fits one page draws no paging command, no position and no sentence about pages; a result with another page draws Previous, Next and the position; a drawn command with no page in its direction stays in place and is unavailable; focus moves to the list when an activated command is no longer drawn. | A paging control on a one-page result, a paging command that leaves its place, or focus lost after paging. |
| `D-AC-091` | §12.1 and §12.2 | Component role review | A control that arms a tool or switches a property of the selection is a `selected` button or icon button with `aria-pressed`. | A toggle in the tab family, or a chosen toggle without `aria-pressed`. |
| `D-AC-092` | §12.5 | Form interaction test | With no file chosen the command is available; activating it sends nothing, marks the chooser invalid, shows the message as the chooser's accessible description and moves focus to the chooser; choosing a file clears the message. | A command unavailable only because no file is chosen, a submission without a file, or a live region that repeats the message. |
| `D-AC-093` | §13.2 | Header state test | The Report builder's header shows `Deck` followed by `Syncing`, `Conflict` or `Saved` in one accessible text, and the status strip's primary label does not change with the deck's state. | A save label without `Deck`, or a strip label that follows the deck. |
| `D-AC-100` | §12.2 and §12.3 | Component state review | A chosen control that is disabled takes the disabled background and text and keeps its selected cue; a menu paints its surface and an item no fill at rest; the in-cell conflict mark resolves `chip.conflict`. | A chosen and disabled control without its cue, a filled item at rest, or a conflict mark outside the control layer. |
| `D-AC-106` | §12.1 | Field paint review | A single-line text field, a multiline text field and a native select that stand as controls of their own take the `text_input` rows in each state they enter. | A field that keeps the browser's default border or a paint of its own. |
| `D-AC-108` | §12.8 | Appending-list interaction test | On a list that appends, the command that reads the next page keeps keyboard focus through its read and no added row takes focus; after the last page the command stays, unavailable, while it holds focus and is not drawn once focus has left; a failed read keeps the loaded rows and offers Retry. | Focus on the document body or on an added row after an append, or a failed read that removes loaded rows. |
| `D-AC-114` | §12.6 | Menu room test | In a window with less block size than a menu's items need, the open menu's box lies inside the window and inside every ancestor that clips it; each item that takes keyboard focus lies inside that box; an edge that cuts items shows its band; and the scroll positions of the page and of the regions under the menu are those from before it opened. | A menu's box that crosses an edge of the window or of a clipping ancestor, a focused item outside the box, or a page that scrolled. |
| `D-AC-115` | §12.1 and §12.2 | Disclosure command review | The command of every native disclosure resolves the resting, hover and pressed paint of its Button variant, shows the disclosure marker before its label, and has the same paint open and closed. | A disclosure command with the browser's default paint, without its marker, or with a paint of its own for the open state. |
| `D-AC-116` | §4.5, §12.4 and §12.5 | Control height test | On every page the accessibility suite names controls on, each shown button that keeps a padded component's padding is at least 32 CSS px high. Outside the Authentication pages each shown single-line text field and each shown select of one value is 32 CSS px high; on them each shown single-line text field and each shown primary or secondary button is 44 CSS px high. | A text field and a select of one row with different block sizes, a padded button under 32 CSS px, or a field or a primary or secondary button of an Authentication page that is not 44 CSS px high. |
| `D-AC-125` | §6.2 and §12.6 | Component type review | In the open `More views` menu, the open Sort menu and the Filters overlay, each group is found by its role and its visible name, and each name resolves the compact metadata role in the muted ink with no change of case. | A group's name in another type or ink, in forced upper case, or visible and not the name of its group. |

### 18.6 Accessibility criteria

| ID | Requirement target | Evidence artifact | Pass condition | Failure condition |
| --- | --- | --- | --- | --- |
| `D-AC-050` | §14.1 | Accessibility report | Every required UI state has a non-color cue and accessible representation. | Color-only state exists. |
| `D-AC-051` | §3.11 and §14.1 | Accessibility report | Icon-only controls have accessible names and visible focus. | Icon-only control lacks name or focus. |
| `D-AC-052` | §6.3 | Reduced-motion fixture | Reduced-motion behavior is defined and testable. | Motion required to perceive state. |
| `D-AC-053` | §14.2 | Live-region test | The live-region matrix maps each listed event to `polite`, `assertive`, or no live announcement. | Event announcement behavior undefined. |
| `D-AC-054` | §14.1 | Accessibility report | Row accessible names include human-readable surface context and are not raw `record_id` alone. | Row accessible name uses only ID or implementation coordinate. |
| `D-AC-055` | §14.3 | Contrast report | Contrast pair matrix covers every token pair used in required fixtures and forbids unlisted pairings. | Fixture uses unlisted pair or failing ratio. |
| `D-AC-056` | §7.4, §12.5, §14.1 | Independent viewport correction-access fixtures and geometry diagnostics | Fitting focused editors and correction actions are fully contained at supported and below-minimum widths, including CSS zoom; oversized controls preserve scrolling, individual action access, and cancellation. | Clipping, focus theft, draft or column-width changes, unreachable correction actions, or one failed viewport preventing later cases. |

### 18.7 Visual-fixture execution criteria

| ID | Requirement target | Evidence artifact | Pass condition | Failure condition |
| --- | --- | --- | --- | --- |
| `D-AC-060` | §15.1 and §15.2 | Visual fixture metadata | Every `D-VFIX-*` fixture declares viewport, zoom, density, theme, scroll normalization, dynamic masks, crop rule, diff predicate, and artifact naming. | Missing fixture execution field. |
| `D-AC-061` | §15.1 | Visual fixture metadata | Dynamic fixture data is seeded or masked. | Actor names, timestamps, IDs, cursor positions, or local browser defaults are unmasked. |
| `D-AC-062` | §15.1 | Evidence-class audit | Fixture evidence is classified as design evidence, not claim-bearing benchmark evidence. | Fixture evidence is represented as Core 05 claim evidence without Core 05 compliance. |
| `D-AC-063` | §15.2 | Visual fixture registry | Every fixture row has exact viewport dimensions, not band-only declarations. | Fixture viewport is open-ended. |
| `D-AC-064` | §7.1 and §15.2 | Visual fixture review | `D-VFIX-001` captures the fixed first viewport for the default Timeline workbook shell with the inspector closed, view-bar query controls in §8.3 order, compact view bar, compact grid, row gutter, header affordances, selected declared row, focused Date Entered cell, explicit inspector opener, status strip, Core 01 default Timeline fields, and no admin/control card stack above the grid. | The fixture opens the inspector by default, captures a dashboard/admin-card layout, uses non-Core default Timeline columns, or lacks a required default shell region. |

### 18.8 Boundary criteria

| ID | Requirement target | Evidence artifact | Pass condition | Failure condition |
| --- | --- | --- | --- | --- |
| `D-AC-070` | §16.2 | Boundary review | Each non-goal has observable omission behavior. | Non-goal lacks omission behavior. |
| `D-AC-071` | §16.3 | Boundary review | Future-profile candidates do not define current behavior. | Future profile is treated as current requirement. |
| `D-AC-072` | §17.2 | Boundary review | The document forbids behavior inference from labels, row order, SQL names, projection names, vendor grid coordinates, component names, and styling classes. | Implementation coordinate becomes design authority. |
| `D-AC-073` | §16.1 | Owner-boundary review | No added section creates route, schema, authorization, lifecycle, storage, or Core conformance behavior. | Design document defines Core-owned behavior. |
| `D-AC-074` | §3.9 and §4.4 | Account settings boundary review | Account settings exposes only Profile display-name editing, Appearance density override or clear, and Security links to existing auth flows; no theme switcher or forbidden profile field appears. | Account settings implies self-service email/login change, theme selection, generalized preferences, global home/default incident, custom density, custom row height, or new security routes. |
| `D-AC-075` | §4.5, §7.1, §7.5, and §16.2 | Deployment-administration design review | Deployment administration is reachable through the upper-right account/application menu, uses only the allowed panels and labels, shows required loading/error/search/import-completion states, and omits prohibited aggregate administration controls. | The design implies a workbook surface, post-login default, general settings console, all-incident catalog, provider-definition editor, or deployment-admin-only incident membership control. |
| `D-AC-076` | §4.6 | Authenticated-root cardinality test | Zero visible incidents renders a successful empty directory; one and multiple visible incidents remain in the directory until explicit selection. | A count case is missing, produces an error, or opens an incident without explicit selection. |
| `D-AC-077` | §7.5 and §10.1 | Status allocation and priority test | Exactly one primary label, at most one eligible secondary message, and one deterministic presence summary render with the declared responsive behavior and priority. | A queue-count slot is independently visible, an inactive-surface message wins, or priority differs. |
| `D-AC-078` | §10.6 | Monotonic fake-timer and live-region test | The delayed sentence is absent at `1,999ms`, appears and is announced once at `2,000ms`, resets on generation change, cancels on terminal state, and never creates retry. | Any timing boundary, cancellation, announcement, or action differs. |
| `D-AC-079` | §10.7 | Monotonic fake-timer test | Actionless confirmation dismisses after `5,000ms` of visible unpaused time; pointer, focus, and hidden-document pauses preserve the exact remainder; actionable and critical states persist. | Elapsed time resets on resume or any persistent state auto-dismisses. |
| `D-AC-080` | §10.8 | Exhaustive typed error-presentation test | Every current family maps to one locus, retention rule, action set, focus effect, and live behavior; unknown errors use typed context and never human message text. | A family is missing, duplicated, message-classified, or exposes an undeclared action or internal detail. |
| `D-AC-081` | §2.1 and §3.1.1 | Wording and projection audit | Normative design prose has no open-choice wording; the machine projection equals the accepted timing, priority, and error rows. | Open delegation remains or projection values differ from this owner. |
| `D-AC-082` | §7.3 and §12.7 | Inspector navigation and geometry | Admitted sections are reachable through persistent Sections; passive scrolling never focuses or fetches; concealment and retargeting remove stale destinations; one body scrolls. | Duplicate admission, hidden controls, accidental reads, focus theft or outer-page overflow. |
| `D-AC-083` | §12.5 and §12.7 | Saved-value and authoring transitions | All readable fields retain order and value distinctions; narrative expansion is accessible; Update and Close editor are distinct; detached drafts remain discoverable. | Lost content or authoring, implicit submission/discard, or misleading saved status. |
| `D-AC-084` | §11 and §12.7 | Relationship and Evidence state matrix | Summaries retain source identity, selected controls are local, and accepted information, access and attachment/recovery remain distinct. | Partial reads imply absence, collapsed work disappears, or counts imply access. |
| `D-AC-085` | §12.4 and §12.7 | History and Workflow action review | Attribution, UTC time and complete semantic units are readable; actions retain canonical identity/order and explicit local scope; saved subject and creation mode differ. | Text-derived eligibility, incomplete History, duplicate dispatch or ambiguous operation scope. |
| `D-AC-086` | §6.2, §12.1–12.7 and §15 | Shared role and visual review | Complete typography/component roles reach migrated forms; first-viewport Details, attached editing and retained-work captures use the production renderer. | Competing styles, unsupported token literals, inaccessible state or missing first-viewport evidence. |

### 16.5 Proposed Reporting job-control companion

This candidate accompanies Core 03 REQ-03-287b and coordinated Reporting adoption.
Use the existing nonmodal incident drawer, compact graphite tokens and ordinary
keyboard buttons. `Snapshots and reports` is a conditional incident-control item;
it appears only with current supported claimed snapshot and release route families.
The drawer offers `Create snapshot` followed by `Render internal report` after a
verified snapshot. Internal-draft scope is visible before admission. It offers no
external-release or approval action.

Show queued/running/cancellation-requested and terminal Job states as text,
completed/total steps (or an explicit unknown total), `Refresh job status`, and
`Cancel job`. Pending admission, unavailable authority, uncertain request, paused
observation, denied role and failure have distinct accessible feedback. Exact
request and cancellation recovery are explicit actions. Use one polite status
announcement per state transition and one alert for a new failure. Opening or
closing this drawer preserves grid edits and the existing drawer focus contract;
progress must not capture focus or use a modal overlay. Snapshot and release IDs
are copyable output identity, never navigation invented from an artifact role.

Validation covers current role/profile gating, drawer/session lifetime, exact
request replay, canceled and failed jobs, keyboard access, ordinary grid editing
while progress is visible, and the Core 04 timing predicate. The deck builder is
§13.2; release approval and rendered-artifact design remain separate work.

The same drawer offers a read-only `Transferred report files` section to current
editors, reviewers and admins. Loading is explicit. Show distinct loading, empty,
failure and successful states; list retained filenames, byte sizes and historical
snapshot or release identities with download links. State that source approval
status is historical. Clear loaded data when incident, session or role authority
changes. This surface neither recreates source jobs nor grants destination approval.

### 16.6 Inspector connection closure companion

Rationale. This section holds no candidate. Every presentation companion of
the inspector connection closure was adopted into §12.7A on 2026-12-03: the
companions for Units D, E, F and K with their units, and the create related
sub-group in version 0.7.4, after it was redrawn to keep declared order.
Units G, H, J and M needed no presentation text. The tracker,
`inspector-workflow-connections-refactor-tracker.md`, is archived in
`docs/archive/archive-3.tar`.

### 16.7 Incident-authority suspension companion

Rationale. This section holds no candidate. Units IA-3 and IA-4, the
presentation companions of Core 03 REQ-03-100's incident-authority uncertainty
paragraph, were adopted on 2026-12-07: IA-3 into §10.8 and §14.2 in version
0.7.5, and IA-4 into the §10.1 secondary-message table in version 0.7.6. The
plan, `docs/handoffs/workbook-authority-uncertainty-remediation-plan.md`,
records the downstream implementation.

### Orientation-aware Network Analysis

Rows use Endpoint A/B labels and a separate direction display derived from typed
backend metadata. Established Flow Search connections read client → server;
declared source/destination flows use source → destination. Unknown connections
use neutral endpoint labels without arrows. Mapping previews label resolved and
unresolved counts as sample counts. Cisco connection counters are conversation
totals. Inspectors, graph contributors, indicator actions and accessible names
must preserve the same endpoint and direction interpretation.
