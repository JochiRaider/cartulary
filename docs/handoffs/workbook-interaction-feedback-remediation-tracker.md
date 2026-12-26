# Workbook interaction feedback remediation tracker

Status, 2026-12-22: WS-A and WS-B are complete, and the baseline of §2.6 is
taken. Decisions D-1 to D-13 (§4) are approved on the maintainer's
"Accept all". Specification units IF-1 to IF-14 are adopted on the maintainer's
"Adopt all fourteen" and applied to Core 03, Core 04, Design 0.11.0 and the
Testing Harness NLSpec; the exact text is in the
[specification drafts](workbook-interaction-feedback-spec-drafts-tracker.md)
and the record is in Appendix J. WS-D (grid geometry, boundaries and patterns)
and WS-E (creation draft row) are implemented and their goldens are refreshed
(§7.4, §7.5, §12); the IF-6 sentence that waited for a measurement is applied
(step D-6). Step I-6 is done ahead of its workstream on the maintainer's "Add
the missing capture rule (step I-6) first" (§12.3). WS-F (cell state and
departure) is implemented on the maintainer's "Start WS-F" and its goldens are
refreshed (§7.6, §2.10, §12.4). Steps F-6 (marking the cells of batch
operations and inspector submissions) and F-7 (a capture of a pending and a
rejected cell) are done on the maintainer's "Do F-6 and F-7" (§2.11, §7.6,
§12.5), so WS-F is complete. The three rows that failed in this checkout
because of the row-repair work (two visual captures and one accessibility
row, §2.11) pass again on the maintainer's "Fix the scroll": a focus return to
a grid cell no longer moves the grid (§2.12). The functional row that commit
`bdba8f636` broke, a click lost in a list that scrolls inside the inspector,
is repaired on the maintainer's "Yes, repair the picker click" (§2.13).
The capture that failed for some values of the Decisions inspector's
`Updated` timestamp has its normalization rule on the maintainer's "Add the
rules" (step I-7, §12.6); the `Owner` value of the same inspector cannot have
one under the Design contract and stays open. Of WS-G (inspector editing),
steps G-1 to G-3 are done on the maintainer's "Start WS-G": a field's editor
takes its value's place in the row, Enter submits in a compact row, and
`Unsaved change` appears only with a draft (§2.14, §7.7, §12.7). Step G-4, the
icon Copy and Edit actions, was done on 2026-12-24 as a prerequisite of WS-K
(§7.7, §12.13). The visual
suite passes, 56 rows, after two goldens were refreshed (§12.7). The
Timeline grid editor that dropped the line breaks of eight text fields is
fixed on the maintainer's "Fix the grid editor": all ten Timeline text fields
edit in one control that holds them (§2.15). On the maintainer's restated
principles, three things that fix had settled tactically were redone, and the
two defects it found have structural fixes P-1 and P-2 (§2.16), built on the
maintainer's "Build both" (§2.17): an edit in a text area changes only the
span the analyst edited, the auto-resolution disclosure region sits under
the grid, and the grid keeps its focused cell in view when it loses space.
One Identities merge row failed once in the functional suite; it was the
Start merge step of §2.11 again. On the maintainer's "Yes, trace and fix the
start merge click that sometimes does nothing" the cause is found and
repaired: content that commits inside a press moved the pressed command
before focus reached it, and the inspector's scroll owner now keeps a
pressed element in place while the press lasts (§2.18). The functional
suite passes, 464 rows. On the maintainer's "Trace the re-render" the
render that carried that content into the press is traced: the navigation
session publishes on every press and nearly every key, which re-renders
the whole shell (§2.19). On the maintainer's "Fix the publish" the session
publishes only a change, so an input with nothing to cancel renders nothing
(§2.20). One functional row failed once on a key it pressed without waiting
for a rejection; the test now waits. On the maintainer's "Narrow the read"
the shell reads nothing from the session: the read only fed a leftover flag
that repeated the outcome, so both are removed, and the presentation hears
the session itself (§2.21). All four browser suites pass on those files.
On the maintainer's "Start WS-C" the control layer exists: sixteen tokens,
one stylesheet keyed by family and tone, four components and a browser row
that drives real hover and press (§7.3, steps C-1 to C-3). On the
maintainer's "Follow Design" the workbook's controls are on the layer with
Design's rest paint (§7.3, step C-4, workbook part): 190 of its 195 native
buttons, the Inspector action button's 236 uses and the imports panel. The
functional, accessibility and stateful suites pass apart from two test
races, repaired; the visual suite differs on 167 captures by intent, every
difference was reviewed, and the goldens are refreshed once when the
workstream ends. On the maintainer's "Convert app shell" the application
shell and reporting are on the layer too (§7.3, step C-4, application shell
part): 173 buttons, with seven panels' forced disabled paint deleted. The
unit rows and the functional, accessibility and stateful suites pass; the
visual suite now differs on 227 captures by intent. On the maintainer's
"Convert the rest" Network Analysis and the Report builder are on the layer
(§7.3, step C-4, last part): 105 wrapper uses and 67 of 73 native buttons,
with both areas' button rules deleted. The layer draws a pending marker on a
loading button and has one chosen selector for every family. The unit rows
and the accessibility and stateful suites pass; one functional row failed on
a conversion error (a tab's parts ran together), repaired; the visual suite
differs on 228 captures by intent. Disabled controls take the subtle ink,
not the tertiary ink of Design §12.2, which fails the contrast target; that
departure waits for the maintainer's decision. On the maintainer's "Yes,
continue ws-c" WS-C is complete (§7.3, last record): the native chips and
the mention entry are on the layer, one icon map names every icon by its
meaning, the theme owns the colour scheme and the native accent, and three
guards hold the boundary, each proven by a seeded failure. The goldens are
refreshed, 228 of 271 (§12.8). Inspecting them found two paint defects,
repaired: menu entries drew a box of their own, and a chosen control that
was disabled looked enabled. A strict comparison of fresh captures with the
goldens found 28 goldens that pass while showing something the product no
longer draws, which update mode cannot replace, and a gap of WS-F: after a
failed refresh the retained rows carry no cue of their own (§12.8). The
maintainer answered "Leave it" for those rows. On the maintainer's "Start
WS-H" the bars are done (§7.8, §2.22): the default label is `Base surface`,
the view bar has one owner of its order with a leading group, one flexible
gap and a trailing group, the view group takes its band's size, six
commands gained their icons, lifecycle and presence are metadata, `More
views` and `Surfaces` are quiet, and the browsing strip has one position.
The functional and stateful suites pass; one accessibility row failed on a
race in its test, repaired. The goldens are refreshed, 158 of 271 (§12.9).
Reading them found `Columns` over the Group picker under text spacing at
1280 px, repaired: the leading group now gives way in a set order, which
makes the view group narrower than Design's exact size in that one state.
Under the exact sizes a view's name had room for about eleven, eight and
five characters by band, and `Base surface` was cut at 768 px. On the
maintainer's "Widen to 15rem" the group has one size, 15rem, in every band
(Design 0.11.1, Appendix J; §2.22): one token replaces the three band
tokens, with no alias, the name shows about eleven characters at every
width and `Base surface` shows whole. The 34 goldens of the narrow and
compact bands are refreshed (§12.10), and the functional, accessibility and
stateful suites passed on those files. On the maintainer's "Run and fix it"
a modified view under text spacing at 1280 px was run and `Columns` lay
1.7 px over `Clear contents`; the selector's group is now a row of tracks
that state what gives way, and nothing overlaps. On "Give the name room in
that state" the view's name keeps room for four characters: the scope label
gives way to it first and the `Modified` mark next (§2.22). One golden is
refreshed (§12.11). The functional, accessibility and stateful suites were
not repeated after these two changes.
On the maintainer's "Start WS-I" steps I-1 to I-5 are done (§7.9, §2.23):
the browsing strip, the saved-view recovery button, the Work panel and
Commands have new wording, agreed on the maintainer's "Accept the
strings"; Commands pages only past one page; the filter forms show a hint
before a value is entered; every list shows one UTC timestamp to the
second, History with its numeric offset; Timeline editors are named by
field and synopsis; the directory title opens its incident; and the
1024 px dock takes the token's width. The functional and accessibility
suites pass, one stateful row failed on two assertions that named an old
sentence and is repaired, and the goldens are refreshed (§12.12). Open from
WS-I: the `Owner` identifier of step I-7, and about 120 lines of interface
text that use "confirmed" against the wording rule of Design §12.8.
On the maintainer's "Start WS-J" the review interface is at v5 (§7.10,
§2.24): `hover` rests the pointer on a target, `hold_writes` withholds write
responses from the page, and each capture records `pointer` and
`writes_held`. The nine review rows pass, fourteen seeded failures each fail
their check, and a seeded review hovered a button and captured a Timeline
cell pending, with focus on the next cell, while its write was withheld.
TH-HARNESS-REQ-417 promised a withheld count and an expiry report that no
adopted field carried; on the maintainer's "Narrow the sentence" it now
names only the two fields that exist (§2.24, Appendix J).
On the maintainer's "Start WS-K" the effort is validated and handed off
(§7.11, §8.1, §9.1). Step G-4 was done first. The final rendered review
(§2.25) finds six of the eight findings resolved, the bars resolved as
adopted and the inspector partly resolved; sixteen findings on Network
Analysis, the Report builder and administration are recorded for a later plan
in the [other surfaces findings](other-surfaces-review-findings-tracker.md).
The acceptance rows are assessed with none blocked. `make test-slice
SUITE=beyond-check` passed with 794 rows, and `make check` passed with 2,086 rows.
Step B-4 (typed projections) is complete. On the maintainer's "Yes, fix the
menu" two of the other surfaces findings are fixed: `More views` not drawn on
Network Analysis and the Report builder's wrapped footer, which had one cause
(§7 of that tracker, §12.14 here). On the maintainer's "Commit the tree on to
main" the whole effort is one commit on `main` (§9.1).

## 1. Scope and origin

A rendered review of the workbook on 2026-12-21 found that the interface gives
little feedback to pointer input, that two core interactions wait on the server
or on an explicit form step, and that the grid has alignment defects. The
review used a seeded session as the editor account at 1440×900, with spot
checks at 1024×720 and 768×640. It ranked eight findings: the cursor waits for
the server after a commit; controls do not react to the pointer; Add row shows
no result; inspector editing is a form per field; the grid looks uneven; the
bars have flat hierarchy and shifting positions; wording reads as system
state; and several smaller items.

This plan covers those findings from specification through handoff. It
regroups them by cause into eleven gaps (§3), because several findings share
one cause and two findings each hold more than one.

Baseline: commit `39189b2f4`, read on 2026-12-21. Three evidence classes are
used below:

- **Rendered:** observed in the review session.
- **Source:** read in the code at the baseline, not rendered.
- **Inferred:** follows from CSS arithmetic or cascade rules, not measured.

Limits carried over from the review: the review tool has no hover action, so
pointer states were judged from source; latency was on loopback and not
measured; Network Analysis, Report builder and administration were not walked.

Terms used in this plan:

- **Departure:** leaving an active cell editor for another cell or for focus
  outside the grid.
- **Admission:** the client's write queue taking a write for dispatch. It
  involves no server round trip.
- **Acceptance:** the server's accepted outcome for that write.

## 2. Baseline

This section describes the tree and the adopted text as they stood at
`39189b2f4`, before units IF-1 to IF-14 were adopted. The quotations in §2.2
are the earlier wording.

### 2.1 Corrections to the review

| Review statement | What the source shows |
| --- | --- |
| About 2,100 style objects against one stylesheet | 2,100 `style={` props (workbook 1,079, app 813, Network Analysis 138), of which 393 are literals. There are two CSS files and `<style>` strings in 29 source files. |
| No gridlines in the grid body | The review was right. The rendered baseline (§2.6) finds no painted boundary in the body on Timeline or Hosts, and the body paints `{colors.surface-1}`. This row first said that faint borders were present on the grid library's grey; that was read from the stylesheets and was wrong. |
| Clipped text has no ellipsis | True for Timeline scalar cells. Generic and entity cells set one. |
| A three-line textarea for a one-line value | Only for Timeline's ten text fields, through one branch for the `timeline_visible_text_v1` string contract in forms. Other surfaces use a one-line input. |
| Eleven view-bar controls at equal weight | Thirteen on Timeline and twelve on Hosts at 1280 and wider. Add row is accent-filled. |
| Sort moves 80 px between Timeline and Hosts | Timeline alone has `Clear` in the right rail, and the saved-view group absorbs spare width, so every control after it moves (inferred from the layout rules). |
| "Unsaved view" is the loudest text | It is the saved-view selector's label when no saved view is selected, set in the 18 px surface-title role that Design §6.2 assigns to that label. The defect is the wording (G-8). |
| Checkboxes render light | The shell sets no `color-scheme`. The grid is already dark through the vendor stylesheet. The Soft wrap checkbox, outside the grid, is affected. |
| "Open confirmed saved view" is a standing control | It appears only after a confirmed save. |
| The cell editor's accessible name holds the record UUID | Timeline editors only. |
| No pending state on a committed cell | A pending marker, class and `aria-busy` exist while the editor is open. No surface marks a cell after its editor closes or detaches (G-2). |

### 2.2 What the adopted text requires

The review treated several behaviours as implementation choices. Six of them
are adopted requirements, so their fixes start in the specification.

- **Departure waits for acceptance.** Core 03 REQ-03-300 says "The destination
  MAY open only after acceptance", and REQ-03-218 says the keys "commit once
  and perform the same movement only after acceptance". REQ-03-099 adds:
  "Local queue admission is not authoritative acceptance. Ordinary
  editor-to-cell navigation under REQ-03-300 and REQ-03-218 MUST wait for
  authoritative acceptance." The gate is restated in REQ-03-295, §13.4, §13.5
  and §14.9 of Core 03, in Core 04 AC-485, and in Design §8.6 (the mode
  table, two key rows and two sentences) and §12.5.
- **Inspector fields submit explicitly.** Core 03 §2.3A: "Only `Update` or
  `Ctrl/Cmd+Enter` submits its attached ordinary editor. Blur, Tab, field
  switching, closing, and navigation MUST NOT submit it. Enter retains native
  control behavior". Design §12.7 has the editor "labelled `Unsaved change`"
  and groups `Update` with `Close editor`.
- **Field actions keep text labels.** Design §12.4 requires "enough width for
  the complete label" on inspector field actions.
- **Commands always pages.** Design §8.3A requires "explicit Previous/Next
  result paging".
- **The view bar has an exact order.** Design §8.3 lists the selector and its
  actions, Sort, Filter, Group, Columns, Find, Clear contents, Return, Add
  row and Inspect, and gives `Base surface` as the selector's default label.
- **The narrow dock is 560 px wide.** Design §7.4 sets the 1024 to 1279 band's
  overlay to `min(560px, viewport width)`, while the token
  `layout.inspectorMaxWidth` is `min(560px, 45vw)`.

The adopted text is silent or incomplete in four places:

- Design §12.2 gives every button state a `{motion.duration-fast}` motion
  value but has no hover or pressed row. §12.3 resolves `disabled + hover` and
  `loading + active`, so both states are assumed and never defined. Only
  `button-quiet` has a hover token. `colors.accent-hover` and
  `colors.accent-active` exist and the workbook never uses them.
- Design §12.1 has no family for surface tabs.
- Design §3.9 fixes row height, padding, font size and line height per
  density and requires editors to fill the cell. It does not say where text
  sits on the block axis, in either state.
- Design §8.2 requires markers for pending, read-only and stale states. No
  clause assigns a meaning to the diagonal hatch, which the grid uses for five
  states.

### 2.3 How the code is built today

**Three write paths for one field edit (source).**

- Timeline grid: the autosave replay queue
  (`enqueueAutosaveReplayForPendingMutation`, `WorkbookTimelineMutationOwner`).
- Generic and entity grids: `WorkbookMutationRuntime.enqueuePatch`, then
  `WorkbookManagedPatchDriver`.
- Inspector: `WorkbookExplicitPatchOwner.submit`, with its own draft store.

**The departure gate (source).** The grid adapter awaits the editor's commit
before it moves: `depart` in
[semanticCellNavigation.ts](../../packages/grid-adapter/src/semanticCellNavigation.ts)
for keys and Find, `begin` in `gridInteractionController.ts` for the pointer,
and the blur path in `rdgCompiler.tsx`. Each surface's commit adapter returns
the write's completion, not its admission. `GenericWorkbookSurface.tsx`
returns `admission.completion`; Timeline resolves on the driver's settled
success. On the generic and entity path a retryable or transport failure does
not settle the promise: the driver retries every 750 ms and the editor keeps
waiting. Timeline does the same with a 1,000 ms retry (§2.5).

**Cell state (source).** While an editor is open its cell carries
`cartulary-grid-cell-state-pending`, `aria-busy` and a `Pending <label>`
marker. After the editor closes, no surface passes a pending state for a
cell. Generic and entity surfaces show the queued local value unmarked.
Timeline marks the whole row with a hatch that probably paints only on frozen,
gutter and selection cells (inferred).

**The creation draft row (source).** The adapter passes the draft as the
vendor grid's bottom summary row. When the loaded rows do not fill the grid,
the vendor pins that row to the grid's bottom edge. The draft inputs have no
border, background or placeholder. The draft-cell focus rule matches only when
the grid cell itself has focus, and Add row focuses the inner input, whose
ring falls outside a clipped cell (inferred).

**Cell geometry (source and inferred).** Data cells are top-aligned blocks
with the density padding. Row numbers, checkboxes and headers are centred by
the vendor. The offset this produces matches the review's measurements:

| Density | Row height | Text centre | Offset above row centre |
| --- | ---: | ---: | ---: |
| compact | 24 px | 9.2 px | 2.8 px |
| default | 32 px | 11.1 px | 4.9 px |
| comfortable | 40 px | 14.45 px | 5.6 px |

A one-line `<input>` centres its text, so entering edit moves the text by
about 4.4 px in default density. The editor takes the global focus outline, 2
px wide at a 2 px offset, outside a control that already fills the cell, and
the editing cell is set to `overflow: visible` above its neighbours, so the
ring covers the next row.

**Styling (source).**

- Interactive state is carried by inline style objects. One rule sets two CSS
  variables on hover for every shell button
  ([workbookFormStyles.ts](../../apps/web/src/workbook/components/workbookFormStyles.ts)),
  and only `workbookQuietCommandStyle` and one inspector style read them.
  Primary, secondary and form buttons, surface tabs and menu items set fixed
  inline values and cannot change.
- No CSS `:active` rule exists in the application. The motion tokens have no
  consumer; the one transition in the application hard-codes `120ms`.
- Button styling has parallel definitions: three of `primaryButtonStyle`, five
  of `secondaryButtonStyle`, four of `actionButtonStyle`, three of
  `baseButtonStyle`, two of `surfaceTabStyle`.
- Three control systems exist: the workbook's inline objects with
  `WorkbookInspectorActionButton` (128 uses in 35 files), Network Analysis's
  `.network-flow-button` classes and Report builder's `.rb-button` classes.
  The last two have real hover rules.
- Icons are imported from `lucide-react` at each use. Design §3.10 requires
  stable semantic icon IDs in application code. Filters and Inspect render the
  same glyph.

**Tokens (source).** `docs/design.md` front matter is the human source. The
generator reads `contracts/design/tokens.v1.json` and
`contracts/design/presentation.v2.json` and may not read `docs/`, so a token
change edits both by hand and then runs `make generate`.

**Verification (source).**

- Workbook pixel rows sit with `module.workbook` (15), `web.design` (11) and
  other feature owners: 49 visual rows and 270 goldens in all.
- The visual harness parks the pointer before each capture
  (TH-HARNESS-REQ-255), so no golden can show a hover or pressed state.
- The review tool's action list (interface v4) has no hover action and no way
  to hold a response.
- One boundary rule, `frontend-runtime-raw-design-color-literals`, rejects the
  exact colour values of registry tokens in source. Nothing restricts state
  styling in inline objects.

### 2.4 Tests that pin the departure gate

These titles assert the behaviour that G-1 replaces. WS-F rewrites them.

- `packages/grid-adapter/src/semanticCellNavigation.node.test.ts`: "waits for
  the existing editor gate and passes the abort signal to virtualized focus";
  "retains the original editor on rejection and never reveals the
  destination"; "rejects membership authority and source-text changes after
  delayed acceptance".
- `packages/grid-adapter/src/gridInteraction.test.ts`: "keeps pending editor
  selection tentative and retains the rejected draft attachment"; "applies
  only a current accepted destination and never discards superseded writes";
  "resumes scrolling after acceptance and cancels a released destination on
  newer authoring".
- `packages/grid-adapter/src/index.test.tsx`: "gates completed ranges through
  the production editor and preserves rejection and supersession"; "retains
  semantic editor drafts for validation outcomes and closes only after
  acceptance"; "keeps a rejected inter-cell transition on its semantic draft
  and opens the destination only after acceptance".
- `apps/web/src/workbook/runtime/WorkbookGridAutosave.node.test.ts`: "does not
  report queue admission as authoritative editor acceptance".
- Browser specs with a held write: `timeline-grid-entry.spec.ts` "Timeline
  pointer transitions preserve one edit and wait for acceptance";
  `timeline-range-selection.spec.ts` (two titles on range departures and
  retained range editing); `workbook-grid-autosave.spec.ts` "Committed grid A
  acknowledgement preserves B authoring and sequences real same-record
  writes"; `timeline-find.spec.ts` and `entity-find.spec.ts` (one title each
  on Find navigation).

### 2.5 Facts settled after the decisions

A source trace on 2026-12-21 answered the three open facts of step A-3 and
found four more that shape WS-F. All are **Source**, read at the baseline and
not rendered. The two that carry the most weight, the authorization settlement
and the grid library's background, were re-read directly.

**Write settlement.** Both write paths leave the editor waiting on a transport
or retryable failure: Timeline retries every 1,000 ms and the generic and
entity path every 750 ms. The two paths settle differently in three cases:

| Case | Timeline | Hosts, Identities and generic surfaces |
| --- | --- | --- |
| 401 or 403 on the write | Settles `accepted` although nothing is saved. The editor closes, focus moves, and the write waits in a queue paused for authorization (`createTimelineMutationDriver.ts`, `request_authorization`). | Settles `rejected_mutation`; the editor stays. |
| `client_txn_conflict` | Never settles until Retry or Discard. | Settles `rejected_mutation`. |
| Rejection after the authorization epoch changed | Never settles. | Not traced. |

**Admission.** The generic and entity path already returns admission:
`enqueuePatch` yields `{kind: "admitted", unitId, completion}`, and both
surfaces then return `completion`. Timeline does not expose admission at all:
`enqueuePendingReplayUnit` returns nothing, and only refusal has a hook.
Timeline's dedupe cache (`scalarCommits`) stores a commit's outcome and replays
it to an identical revision, so it must not record an admission as `accepted`.

**Retained drafts.** A rejected draft survives on both paths, in two stores:
`WorkbookGridDraftStore`, keyed by view schema, record, field and `grid`, and
Timeline's `WorkbookLocalDraftStore`. Both are removed on server success, not
on editor close. A draft is listed as parked ("Unsaved cells (N)", Discard
only) when editing is unavailable, its row is outside the result or its field
is unavailable. A rejected draft whose row and field are still visible is
listed nowhere and reappears only when that cell's editor is reopened.

**Recovery.** `Recovery (N)` already counts every rejection that follows
admission: each same-field conflict, the one halted queue unit, a queue
overflow and a retried unit awaiting settlement. It does not count refusals
before the queue, and neither draft store feeds it. A halted unit stops replay
for every surface that shares the queue and, unless it is a
`client_txn_conflict`, offers Discard only. How a corrected value retires the
halted unit it replaces was not traced.

**Callers of the commit gate.** Timeline scalar columns, the generic surface
and the entity surface are the only suppliers of an editable commit. Network
Analysis grids are read-only, and Report builder, imports and reporting use no
grid. Two more callers await a commit's completion and change with it: the
pointer-gesture path in `gridInteractionController.ts`, and single-value paste
on the generic and entity surfaces. Timeline collection cells have no editor
and settle through their own path, which was not traced.

**Grid colours.** Corrected by the rendered baseline (§2.6). Body cells are
transparent over the grid root, which the adapter paints
`{colors.surface-1}`, as the comment in the adapter stylesheet says. No cell
boundary is painted: the adapter sets a hairline border colour, and no border
width reaches the rendered cells. Why the library's 1 px borders do not apply
is not traced; step D-3 starts there. On `{colors.surface-1}`,
`{colors.hairline}` has a contrast of 1.42:1 and `{colors.hairline-strong}`
1.87:1. The source trace had read the body background as the grid library's
default grey with borders at 1.23:1 against it; neither is rendered. Row hover
is not observable until the review interface has `hover` (WS-J).

### 2.6 Rendered baseline

Step A-2, taken on 2026-12-21 at `39189b2f4` with the adopted specification
text in the tree. Documentation is outside the source identity, so both runs
report a clean source state.

**Visual suite.** `make browser-e2e SUITE=visual`, run
`ifb-visual-baseline-20261221a`: passed, 55 rows in 20 units, 218 s. No visual
row is broken before golden work starts.

**Seeded review.** Editor account, default review profile, Timeline and Hosts
at 1440×900, 1024×720 and 768×640. Session locator
`.cartulary/test-results/20261222T000002Z-p1787038/ui-review/session.json`,
closed with cleanup complete: 8 captures, no console error, no failed request.
The images and observations expired with the session. The measurements below
were read from them first.

View-bar controls, inline start in CSS px. "Icon" means the control shows no
label at that width.

| Control | 1440 Timeline | 1440 Hosts | 1024 Timeline | 1024 Hosts | 768 Timeline | 768 Hosts |
| --- | ---: | ---: | ---: | ---: | ---: | ---: |
| Return | 8 | 8 | not in bar | not in bar | not in bar | not in bar |
| Saved-view selector | 144 | 144 | 8 | 8 | 8 | 8 |
| Selector width | 410 | 491 | 365 | 295 | 363 | 404 |
| Saved view actions | 560 | 640 | 379 | 309 | 373 | 414 |
| Sort | 604 | 684 | 416 | 347 | in Query | in Query |
| Filters | 652 | 732 | 464 | 395 | in Query | in Query |
| Group | 779 | 859 | 591 | 522 | in Query | in Query |
| Query | none | none | none | none | 410 | 452 |
| Columns | 895 | 975 | in View options | in View options | in View options | in View options |
| View options | none | none | 707 | 638 | 484 | 526 |
| Find | 979 | 1059 | 825 | 756 | 602, icon | 644, icon |
| Clear contents | 1053 | none | 900, icon | none | 644, icon | none |
| Inspect value | 1134 | 1134 | not in bar | not in bar | not in bar | not in bar |
| Inspect | 1246 | 1246 | 941, icon | 830 | 685, icon | 685, icon |
| Add row | 1339 | 1339 | 982, icon | 923 | 726, icon | 726, icon |

What the table shows, against Design §8.3 as adopted (step A-4):

- **Order.** Timeline renders Find before Clear contents at every width. The
  adopted order has Clear contents first. Hosts matches the adopted order.
- **The flexible space is the selector, not one gap.** The selector is 295 to
  491 px wide, where the band tokens give 240, 192 and 160 px. This is what
  moves the shared controls.
- **Shift between surfaces.** From Saved view actions to Find, the shared
  controls sit 80 px further right on Hosts than on Timeline at 1440, 70 px
  further left at 1024 and 41 px further right at 768. Inspect value, Inspect
  and Add row hold their positions at 1440 and 768.
- **Labels differ at one width.** At 1024, Inspect and Add row are icons on
  Timeline and labelled on Hosts.
- **Return and Inspect value leave the bar below 1280.** Where they go was not
  opened.

Grid, at 1440×900. Timeline renders compact rows and Hosts default rows in
one session, which is the adopted default of Design §3.9.

| Fact | Timeline, 24 px rows | Hosts, 32 px rows |
| --- | --- | --- |
| Body cell background | `#111318`, which is `{colors.surface-1}`; the cell itself is transparent | The same |
| Header background | `#161A20`, which is `{colors.surface-2}` | The same |
| Column and row boundaries in the body | None painted: one colour across a column edge and a row edge | None painted |
| Header to body | A colour step with no line | The same |
| Centre of cap-height text against the row centre | 3.5 px above | 4.5 px above |
| Selected row | Body stays `#111318`, with an accent marker at the row's inline start | Not checked |
| Read-only cells | Not checked | A diagonal hatch, `#1C1F24` on `#111318`, on every read-only cell |
| Native checkboxes | Rendered for a light scheme | None on this surface |

What this changes:

- The body background already meets IF-6's sentence in Design §6.1. WS-D
  proves it with a row and changes nothing there.
- Boundaries are absent, not faint. WS-D adds them.
- A selected row does not use `{colors.surface-3}`, which IF-6 now requires.

Limits: pointer hover cannot be observed with the v4 review interface. The
edit-state measurements of the first review were not repeated. Identities,
Evidence, Notes, the inspector and the incident directory were not captured.
Axe ran on one capture (no violation, one incomplete result) and is advisory.

### 2.7 Findings of the grid work

WS-D, 2026-12-21. Each item was traced in the build output or measured in the
built application.

**Why no boundary was painted.** The grid library declares its colours with
`light-dark()`. The production stylesheet build lowers each call to a pair of
custom properties and defines neither, because the library's `color-scheme`
is itself a variable. Every library colour variable then holds two colours,
so the cell borders and the row background that use them are invalid: the
borders compute to `0px none` and rows are transparent. The built stylesheet
has 20 uses of the pair and no definition. The development server does no
lowering, so it paints the library's own greys where the build paints
nothing. This is also why §2.5 read a library grey from the stylesheets and
§2.6 found none rendered.

**Offsets before the change.** Row
`package.grid_adapter.accessibility.cell_geometry_and_boundaries`, run
`ifb-grid-geometry-red-20261221a`, failed as intended against the unchanged
product. Values are CSS px.

| Density | Data text, above and below | Row number, above and below | Data against row-number centre | Text moved on edit, input and select | Text moved on edit, textarea |
| --- | --- | --- | ---: | ---: | ---: |
| compact | 1 and 8 | 3.8 and 5.2 | 2.8 | 4 | 0 |
| default | 3 and 13 | 7.9 and 8.1 | 4.9 | 5 | 0 |
| comfortable | 5 and 18 | 10.6 and 12.4 | 5.6 | 7 | 0 |

A select's text also moved 4 px along the row in every density. The editor's
focus indicator lay 4 px outside the cell on each side, and so did the focused
cell's after Escape: the shell's focus rule outranks the adapter's.

**Why a centred control still moved the text by 1 px.** With the read cell
centred, an input that fills the cell still drew its text 1 px lower in every
density. A layout probe (a static page with the cell styles, the pinned
Chromium and the vendored Inter) gave the cause. Chromium centres the text of
a single-line control that is taller than its content and rounds that to a
whole pixel, which ordinary layout does not. A native select also sets its
own line height and adds a 4 px text inset. A control that is exactly as tall
as its line and its insets leaves nothing to centre: over 14 insets in three
densities, input, textarea and read text landed on the same pixel, and so did
a select without the native appearance.

**Six browser rows already fail on the committed sources.** The WS-D owner
slices failed ten rows. All ten were rerun at `39189b2f4` with the WS-D
product files put back to their committed copies (runs
`ifb-head-timeline-20261221a`, `ifb-head-workbook-20261221a`,
`ifb-head-entities-20261221a`). Four passed there and were WS-D's to repair
(§7.4). Six failed there with the same assertion at the same line, so they
predate this work and are not repaired here:

| Row | Assertion that fails |
| --- | --- |
| `module.timeline.browser.range_presentation` | The reopened inspector is `ready` where the spec expects `no_row_selected` (`timeline-range-selection.spec.ts:790`). |
| `module.timeline.browser.row_action_menu` | The row menu is gone after an external patch to its row (`timeline-grid-entry.spec.ts:330`). |
| `module.timeline.browser.collection_chips_disclose_exact_members_without_9dfb945466` | No read-only tags input in the inspector of a closed incident (`mentions.resolve.spec.ts:591`). |
| `module.workbook.browser.desktop_built_in_surface_selector_keyboard_journ_3475c2c6d2` | The compact Surfaces trigger does not take focus at 1024 px (`incident-administration.spec.ts:1011`). |
| `module.entities.browser.the_browser_inspector_dismisses_a_mention_and_re_6150fd43cd` | Mention items read "No active host mentions." where the spec expects "No items" (`mentions.lifecycle.spec.ts:200`). |
| `module.entities.browser_stateful.verify_manual_mention_resolution_dismissal_auto_dfa355e592` | The same text (`mention-lifecycle.spec.ts:313`). |

The three Timeline rows last passed on 2026-12-19 and 2026-12-20 01:27 UTC,
before the inspector commits of 2026-12-20 (`af29d7ecb`, `67fc3cea5`); no
retained run holds them between then and WS-D. Which commit broke each row
was not traced.

**The creation row's frozen cells sat under scrolled cells.** The grid
library classes a creation-row cell with `summaryCellClass`, and the compiler
set only `cellClass`. The creation row's selection, gutter and actions cells
therefore carried no column class, and its frozen data cells no frozen class.
The paint-order rule that lifts frozen creation cells names those classes, so
it matched nothing and every creation cell shared one level. With the grid
scrolled sideways, later cells painted over the frozen ones: the Timeline's
create and attach buttons were hidden, and WS-D's column boundaries then
showed a line inside the frozen area. The committed sources have the same
rules, so this predates WS-D. The geometry row failed on it against the
committed compiler (run `ifb-grid-draft-red-20261221a`: both frozen creation
cells covered, hairline column boundaries) and passes with the fix of §7.4.

**The Timeline gutter is 1 px short for its create controls.**
`timelineRowGutterWidth` is 58 px: two 1.4 rem buttons, a 0.2 rem gap and the
5 px content inset on each side. The column boundary takes 1 px inside the
cell, so the trailing inset overflows by 1 px, and the grid library's
ellipsis drew its first dot beside the attach button (76 captures of a first
refresh that was discarded). No control is cut. The creation row's gutter
cell now clips. The cause is read from the styles and confirmed by the dot
going away.

**The creation row's dashed upper boundary is drawn on one cell.** The
compiler writes `data-cartulary-grid-draft-row` on the first cell's content
as well as on the row, and a grid row has no box of its own
(`display: contents`). The dashed border of the creation-row rule therefore
paints on that content only: the dashes show above the gutter controls and
nowhere else (seen in the Timeline captures that were zoomed). Left for WS-E
step E-3.

**A creation-row ring in three captures, two rings in two of them.** After a
saved-view selection or a surface switch, DOM focus rests in the creation
row's first input. That was invisible before; the WS-D rule for a focused
cell input now draws its ring (`timeline-mutation-empty-timeline-query` and
the compact and narrow workbook-shell captures). In the two shell captures
the cell that was active in row 1 also keeps its active-cell ring. The cause
is read from the rules and not traced. Left for WS-E (IF-7).

**Goldens that passed while stale.** The review of §12 found two kinds:

- Five view-bar goldens of 2026-10-26 hold a hovered toolbar button. The
  captures began parking the pointer on 2026-11-14 (`826c031db`), and the
  comparison's per-pixel colour threshold kept passing the old fill.
- `evidence-grid-timeline-evidence-badge` and
  `evidence-timeline-evidence-count` allow 8,000 differing pixels. Their
  goldens of 2026-10-26 lacked the inspected-row marker added on 2026-12-20
  (`67fc3cea5`).

**Seen and left alone.** The Commit button in the creation row's actions cell
on Evidence is cut at the row's lower edge, in the committed golden and now.
The correction strip's Commit, Cancel and Clear buttons are unstyled native
buttons, and native checkboxes are light; both belong to WS-C. The fill
handle reaches 3 px past the active cell, as the grid library places it.

### 2.8 Findings of the creation-row work

WS-E, 2026-12-22. Each item was measured in the built application by the
geometry row, or read from the grid library and confirmed by that row.

**The grid library already computes both positions.** It gives its bottom
summary row a top offset while the scrollport is taller than the committed
rows, and a bottom offset otherwise. The top offset is what held the creation
row at the lower edge of a grid with room: 226 px below the last Timeline row
and 594 px below the last Hosts row in the fixture of run
`ifb-wse-red-20261221a`. Without that offset the row stays where the grid's row
order puts it, directly after the last committed row, and the bottom offset
still holds it at the lower edge once rows fill the scrollport. The library
keys the row by its index among the summary rows, so it is one element in both
positions and as committed rows arrive.

**A resting creation row covered an open editor's toolbar.** With the row
directly under the last committed row, the Commit and Cancel toolbar of an
editor in that row had nowhere to open: the adapter bounded every editor's
work area by the creation row, wherever the row was, and the row painted above
everything but the header. The first geometry title failed on Hosts, Notes and
Findings (run `ifb-wse-geometry-20261221b`). The bound and the paint order now
apply only to a row held at the lower edge (§7.5).

**The active cell's indicator lost its lower pixel.** A resting creation row
overlaps the last row's lower boundary by 1 px and painted above that row's
active cell, so the indicator's lower edge read `{colors.hairline-strong}`
instead of `{colors.accent}` (runs `ifb-wse-geometry-red-20261221d` and
`ifb-wse-geometry-red-20261221e`). A resting row now paints under the active
cell.

**The Commit control was taller than its row.** On generic and entity
surfaces the creation row's Commit button reached 8.8 px past its cell on
Hosts (run `ifb-wse-geometry-red-20261221e`). It carried a private button
style where every other grid action uses the shared one. This is the cut
button §2.7 saw on Evidence. A first version of the check missed it because
the actions column was not mounted; the check now scrolls through every
column.

**An empty Timeline collection cell indented its field label by 80 px.** The
token input sat after an empty summary and beside its Add button, so the
label began 80.1 px into the cell where other cells begin at 5 px (run
`ifb-wse-geometry-red-20261221j`). The review of the first refresh found it in
`entity-mention-chip-states` and `record-relationships-mention-chips`. The
geometry row could not have: Timeline hides its collection columns by
default, and the inset check passed over the columns it had (probe run
`ifb-wse-geometry-probe-20261221i`). The row now repeats the check with the
collection columns shown.

**The stale indicator of §2.7 has a plain cause.** The adapter draws the
active cell's indicator from its own active-cell state, which a focus move
into the creation row does not change. That state is right: leaving the row
returns to that cell. Only the drawing was wrong, so the rule is in the
stylesheet: while a control of the creation row has focus, the committed
active cell shows no indicator.

**Typing in Timeline's creation row leaves the row.** Typed text starts
capture (Core 03), which binds the draft to a created row and moves the
editor there. The threshold check therefore follows Timeline's empty control
and proves text, caret and selection on Hosts.

**One functional row failed once.** In run `ifb-wse-functional-20261222b`,
`module.workbook.browser.inspector_pivot_related_records_091288e57a` clicked
the inspector's Show related assessments command 82 ms after opening the
inspector; the assessments grid did not open and the trace holds no request
after the click. The row passed in the three earlier functional runs of this
effort, alone (`ifb-wse-pivot-row-20261222-1`) and with the 13 other rows of
its file (`ifb-wse-handoff-spec-20261222a`). The cause is not found: what the
workbench does between that click and the surface query was not traced.

**A wrapping timestamp fails the contextual-creation captures at some times of day.**
The Evidence inspector shows the record's `Edited` value as the server wrote
it, with microseconds, in a value column 208 px wide. The digits are not of
one width, so a value with wide digits wraps onto a second line. A temporary
probe in the visual test (run `ifb-wse-visual-probe-20261222a`, twelve
repetitions, spec restored afterwards) found that value 20.3 px tall in ten
repetitions and 40.6 px in two, for `06:29:00.346493` and `06:30:02.054999`;
no other element above the form changed size. The second line moves the
authoring form by 0.8 px, and one control edge and one line of text in the
`Owner` block then land 1 px higher than in the golden. This failed
`contextual-decision-authoring` in ordinary pass
`ifb-wse-visual-pass-20261222-3` and in one of eight repetitions of the row
alone (`ifb-wse-visual-stress-20261222a`), and `contextual-task-request-authoring`
in one probe repetition. WS-E and WS-D change no inspector file, and the
column and its type are as committed. Among the runs kept from before
2026-12-22 the row failed three times, each on six captures at once in a
session that was changing them; I found no earlier failure of this kind. Why
it did not show before is not proven. The likely reason is the clock: the
values that wrapped are rich in `0`, `6` and `9`, and today's date and early
UTC hours add such digits where an afternoon hour adds a narrow `1`. The
captures of this test carried no normalization rule for the value, where
`evidence-affordance-states` has one (`evidence-inspector-edited-at`). Step
I-6 added it on 2026-12-22 (§12.3).

The capture helper records every generated value a page mounts and checks only
the declared ones; a mounted value with no rule is left as it is. In ordinary
pass `ifb-wse-visual-pass-20261222-4`, 102 of 270 captures mounted at least
one: the account actor in 86, the session actor in 51, the `Edited` value in
the 6 that step I-6 covers, and four identifier-like values in 6, 6, 6 and 4
(`incident-summary-key`, `lifecycle-current-key`, `selected-reference-id`,
`membership-audit-incident-id`). Whether any of the others can change a
capture's layout is not assessed. None has failed a run kept on disk. A value
with no marker at all, which this count cannot see, failed a capture on
2026-12-22 (§2.13); step I-7 gave it a marker and a rule (§12.6).

**The browsing strip renders in two positions.** The strip under each grid
holds `Refresh` and the loaded-records status in a 32 px band. In the
committed goldens its text is centred in the band in 9 captures and 2 px
above centre in 76, at the same viewport sizes. One capture has changed
position between runs: `contextual-decision-recovery`, taken directly after
a viewport resize, was centred in the seven earlier runs that kept its image
and 2 px high in ordinary pass `ifb-wse-visual-pass-20261222-2`, which failed
on it with 996 pixels over the threshold. No grid pixel differed. The cause is
not traced. The strip is a `fieldset` laid out as a flex container with a
minimum block size (`WorkbookQueryBrowsingControls.tsx`); my reading, which
is inferred and not tested, is that the browser stretches its content box
after some layouts and not after others. WS-E changes no file of the strip. It
does change what is laid out above it, so I cannot say it left the odds of
either position unchanged. Step H-4 gives the strip one position.

### 2.9 Facts settled for the cell-state and departure work

Step F-1, traced from source on 2026-12-22 before any edit. Nothing here is
rendered. Paths are under `apps/web/src/workbook` unless they start with
`packages/`.

**One queue, two drivers.** Every grid write goes through one queue model
(`runtime/pending/workbookPendingQueue.ts`): 64 units, single-flight FIFO. Its
`admit` is synchronous and returns accepted, coalesced, duplicate or refused.
`WorkbookManagedPatchDriver` drives Hosts, Identities and the generic
surfaces; `createTimelineMutationDriver` drives Timeline. A unit carries its
view schema, record and changed field keys.

**Admission is synchronous on all three commit paths.** Every refusal before
the queue is decided in the same call stack as the commit:

| Path | Refusals before the queue | What the commit waits for today |
| --- | --- | --- |
| Hosts, Identities, generic (`commitGridEdit` in both surface components) | Field not editable; record gone; no write authority; a changed saved value that needs review; local value validation; a record blocked by another operation; queue refusal | `admission.completion`, the server's outcome |
| Timeline scalar (`queueScalarSave` in `timeline/hooks/useTimelineMutationCommands.ts`) | Row gone; an existing conflict on the field; a blocking capture action; queue refusal. No local value validation exists. | The driver's settlement callback. `enqueuePendingReplayUnit` returns nothing. |
| Timeline collection cells (`queueCollectionSave`) | As the scalar path | Enter and Tab wait for the settlement callback; blur does not wait. |

Four more callers wait for a server outcome and change with the commit:
single-value paste on all three paths, Timeline's creation-row Enter and Tab
(`useTimelineKeyboardController.ts`), and Find navigation from a Timeline
collection cell (`useTimelineFindSource.ts`).

**Outcomes that never reach the waiting editor today.**

| Outcome | Hosts, Identities, generic | Timeline |
| --- | --- | --- |
| Transport or retryable failure | Never settles; retried every 750 ms | Never settles; retried every 1,000 ms |
| 401 or 403 | Settles `rejected_mutation`; the unit stays queued and replays later | Settles `accepted`; the unit stays queued |
| `client_txn_conflict` | Settles `rejected_mutation`; halted | Never settles until Retry or Discard |
| Server validation | Settles `rejected_mutation`, not `validation_error` | Settles `validation_error` |

**Cell state and shown value for a closed cell with a queued write.**

- No surface passes pending, invalid or conflicted through `getCellState`.
  Timeline passes conflicted only; the entity surface passes Find matches
  only; the generic surface passes nothing.
- Hosts, Identities and generic cells show the submitted value, from the
  driver's overlay (`visibleEdit`), unmarked.
- Timeline cells show the last saved value. The only cue is the row flag
  `pendingSignature`, which is set before admission and survives a halt.
- The queue's public facts carry no record or field. The model's full
  snapshot does (`units`, `halted` with an anchor, `sameFieldConflicts`), and
  it has a `subscribe`. No per-cell projection exists.

**A rejected write cannot be corrected from its cell.** One halted unit blocks
replay for every surface. `admit` never reads the halt:

- a corrected value for the same cell is appended behind the halted unit and
  stays pending until the analyst discards the blocked edit in Recovery;
- Escape on the reopened draft deletes the draft and leaves the halted unit
  and the value it shows;
- Retry exists only for `client_txn_conflict`.

The adopted Design §10.8 row for `terminal_replay_failure` gives "Correct
from the cell" as a recovery action, so WS-F adds that queue operation.

**Retained drafts have two owners.** `WorkbookGridDraftStore` (Hosts,
Identities, generic) is keyed by view schema, record and field and holds a
validation message. Timeline's draft registry over `WorkbookLocalDraftStore`
is keyed by row key, field and surface, also serves recordless capture,
inspector and collection drafts, and holds no message. Both keep a rejected
draft and return it when the cell's editor reopens. Each lists a draft as
parked only when its cell is unavailable.

**Announcements.** The shell's live regions speak only when the save-state
label changes, so a second rejection while the label is already `Conflict` is
silent, and the text names no cell. Timeline's halts for validation and stale
targets raise no alert once the editor is gone. Recovery already lists the
halted unit and each same-field conflict.

**Decisions taken from these facts** (mine; none changes an adopted line):

- **Draft owner.** Each write path keeps its draft owner. Moving Timeline
  onto the shared store would touch capture identity, inspector and
  collection drafts and the revision maps, for no change the analyst can see.
  Cell state is one projection contract over both.
- **The adapter's commit is synchronous.** It answers `admitted` or a
  refusal. A signature that cannot wait removes the pending-destination
  machinery instead of shortening it.
- **Cell state is projected from the queue model,** once, for both drivers.
- **Correct and discard act on the rejected write.** A commit to a cell whose
  write was rejected replaces that field's change in the halted unit, gives
  the unit a new transaction identity and resumes replay. Discard from the
  cell removes that field's change the same way. Both also drop older queued
  changes to that cell. `client_txn_conflict` keeps Retry and Discard in
  Recovery and is shown as pending.

### 2.10 Findings of the cell-state and departure work

WS-F, 2026-12-22. Each item was seen in a browser row or traced in source.

**A recovery notice moved every row under the pointer.**
`WorkbookActiveSurfaceFrame` showed its "Recovery attention" notice at the
block start of the active surface for any blocked edit, conflict or overflow.
When a rejection arrived, the notice took about 40 px and every row moved
down by that much. A drag in progress then ended one row away from the cell
under the pointer when it began: the range row selected rows 2 to 1 where the
gesture covered rows 2 to 3. The rejection itself moved no focus; a variant
that held the pointer still proved that. Seven probe runs
(`ifb-wsf-range-probe-20261222a` to `g`) located it. Rows are
`display: contents`, so their own rectangles are zero and the probe measured
cells. Fixed: the notice sits at the block end of the work area (next item),
and a refused write has none (§7.6).

**The notice's first new place moved the footer.** Placed after the surface's
content, the notice rendered below the footer, which Design §7.1 names a
persistent band. The footer and its surface tabs moved up by about 41 px when
a conflict arrived, and the footer's own capture grew from 32 px to 33 px
because the strip sat on a fraction of a pixel (visual run
`ifb-wsf-visual-20261222a`). Fixed: the surface layout offers a host at the
block end of its work area, above the footer, and the frame portals the notice
into it (`WorkbookWorkAreaAttentionHost` and `WorkbookWorkAreaAttention` in
`layout/WorkbookAuxiliaryDock.tsx`). The footer's navigation control already
reaches the footer this way. The frame keeps its one declared row; when no
surface layout is mounted the notice renders in place at the frame's block
end.

**A conflicted cell now shows the saved value.** Before WS-F the editor that
stayed open under a conflict showed the local draft in the cell. The cell now
shows the saved value with its conflict marker, which is what Design §10.4
requires ("preserves saved value visibility"). The local draft is in the
resolver and returns to the editor when the cell is activated.

**A visual test expected the editor that stays open.** The conflict fixture
of `collaboration.visual.spec.ts` checked that the conflicted cell's editor
was not inert and held the local value. The test stopped there, so its
captures were not compared in the first two visual passes, and the first
refresh run published nothing (`ifb-wsf-visual-update-20261222a`). It now
reads the conflicted cell.

**No surface reports a pending row any more.** Timeline was the only caller
of the adapter's row-state port (`getRowState`), and it reported a row pending
while any write of that row was queued. That call is removed with the row
pattern, as G-2 planned. The port, the generic class
`cartulary-grid-row-is-pending` and the stale-row marker now have no caller in
the product; only the creation row passes its own pending flag.

**A creation-row Enter overrode newer typing.** Enter on the creation row
records a departure that is honoured when the create is accepted. It was
honoured even when the analyst had since started typing in the promoted row,
so that input lost focus to a new creation row. Fixed: the row mutation
coordinator honours the departure only while its viewport-continuity request
is still current (`viewportContinuityCurrent`), which a later pointer, key or
input ends.

**Tests read the editor as the server's answer.** Many browser specs and two
shared helpers took "editor still open" to mean a write was in flight and
"editor closed" to mean the server had accepted it. Under admission-gated
departure both are false. They now read the cell's state through
`apps/web/e2e/support/workbook/cellWriteState.ts` (`committedGridCell`,
`expectCellWriteMarker`, `expectCellWriteSettled`). Changed:
`editTimelineSummary` and `driveRealTimelineSummaryConflict` of
`support/collaboration/replay.ts`, and the specs `workbook-grid-autosave`,
`workbook-save-status`, `timeline-find`, `entity-find`,
`timeline-public-route`, `timeline-grid-entry`, `timeline-range-selection`,
`timeline-scalar-clipboard`, `timeline-autosave-feedback`,
`timeline-collection-input`, `collaboration` and `collaboration.a11y`. The
conflict helper's `expectEditedCellMounted` option is deleted, since no
editor stays mounted under a conflict.

**A test helper that branched on what was on screen.** My first rewrite of
the collection-input steps chose between the retained input and the Add
control by counting elements, which the frontend boundary lint rejects
(`web-e2e-presence-conditional-boundary`). Each step knows which it meets: Tab
keeps the input, and Enter from the only committed row opens the creation
row's input and releases the departed one. Two helpers now state that.

**Tab's destination differs by keyboard model.** The first draft of the
held-response row expected Tab to reach another cell on all three surfaces.
On Hosts and Identities Tab leaves the grid, as before WS-F; the row now
states each surface's destination.

**Rows that fail on the committed sources** are unchanged from §2.7:
`desktop_built_in_surface_selector_keyboard_journ_3475c2c6d2`, Timeline
`range_presentation`, `row_action_menu` and
`collection_chips_disclose_exact_members_without_9dfb945466`, and two
`module.entities` mention rows.

**A second inspector command had no effect once.** In run
`ifb-wsf-functional-20261222a`,
`module.evidence.browser.anchored_evidence_clear_creates_unanchored_evide_8aee68c428`
clicked the inspector's New evidence command 95 ms after opening the
inspector, and the authoring region did not open. The row passed eight of
eight repetitions alone (`ifb-wsf-evidence-stress-20261222a`) and in 54
retained runs before. This is the shape of the pivot row of §2.8: a command
in the inspector's Workflow section, clicked within 100 ms of opening the
inspector, that does nothing. Two rows in two consecutive functional runs is
more than chance suggests, and neither is traced. My reading, not proven, is
that the click lands while the sections above are still settling. No
inspector file changed in WS-D, WS-E or WS-F.

### 2.11 Findings of steps F-6 and F-7

2026-12-22. Each item was seen in a unit or browser row or traced in source.

**Batch and inspector writes now mark their cells, over the saved value.**
The batch owner (paste of several cells, fill, Clear contents, tag
assignment) and the explicit-patch owner (inspector submissions on Hosts,
Identities and the generic surfaces) each report the cells of their unsettled
work, and the cell-write projection marks those cells `pending`. A Timeline
inspector edit already went through the queue and was marked by WS-F. The
marked cell keeps showing the saved value. Two reasons: the server applies
such an operation as a whole and the client does not predict its result (a
paste is parsed there, a tag joins a collection), and an editor opened on the
cell starts from the saved value. A queued editor write on the same cell
still shows the value it submitted, because the queue's fact is read first.
This differs from Design §8.2, which says a pending cell "shows the submitted
value with its pending marker"; the sentence was written for an editor
commit. The choice is listed in §7.6.

**A rejected batch or a refused inspector submission leaves no cell mark.**
Its cells clear when the owner reports the rejection. Recovery lists the
batch and the inspector keeps its retained draft with the refusal, which is
where the analyst acts on either. A lost response (`uncertain`) keeps the
cells marked until Recovery settles it. Session loss conceals the marks with
the rest of the owner's state.

**A write on one surface re-rendered every cell of the surface on screen.**
The projection built one snapshot for all surfaces, so any admission or
settlement anywhere gave every surface a new reader, and the grid re-rendered
each rendered cell. With F-6 feeding it, an inspector submission on Notes
re-rendered nine Timeline cells in
`web.workbook.regression.timeline_autosave_subscription_isolation` (run
`ifb-f6-unit-web-workbook-20261222a`). The same was true since WS-F for a
queued edit that settles after the analyst has moved to another surface; no
row covered it. Fixed: the projection is read one surface at a time
(`cellWrites.surface(viewSchemaId)`), and a surface's reader keeps its
identity until one of that surface's cells changes state. The batch owner's
unit title asserts it for a second surface.

**Two captures changed because of the row-repair work, not F-6.** The
ordinary visual run `ifb-f67-visual-20261222a` failed `linked-note-recovery`
and `anchored-evidence-uncertain` with about 36,000 changed pixels each, all
in the grid: row 13's Activity Synopsis cell is the active cell and the grid
has scrolled right to it. Both captures open the inspector through the row
menu (`openTimelineInspector` presses Shift+F10 on that cell). The row-repair
session's change, moved into this checkout at 19:56Z, returns focus to the
cell that opened the row menu when the inspector closes with no active cell.
Both flows narrow the window from 1280 px to 768 px and press the inspector's
Close there, so that cell is out of view when focus returns to it (an earlier
version of this paragraph said the recovery panel replaces the inspector; it
does not). Proof: with the F-6 feed switched off both rows still failed
(`ifb-f67-attrib-20261222a`); with that return path switched off both rows
passed against the committed goldens (`ifb-f67-attrib-20261222b`). Fixed in
§2.12; the two goldens match again and were not refreshed.

**The same return path fails one accessibility row.**
`module.workbook.accessibility.inspector_timeline_ordinary_edit_reveal_f4bd40fdfb`
compares the scroll positions outside the inspector before an inspector edit
and after the inspector is closed, reopened from the row menu and a draft is
resumed. At 1024×720 the grid's horizontal offset was 963 px before and
1086 px after (run `ifb-f6-accessibility-20261222c`). With the return path
switched off the row passed (`ifb-f6-a11y-attrib-20261222a`). The cause
first written here was wrong and is corrected in §2.12: the inspector lies
over the grid at that width and does not narrow it. The test is unchanged
and passes since the fix of §2.12.

**A WS-F test read the server before its answer.**
`module.workbook.browser.grid_autosave_timestamp_retention` committed a
cleared timestamp and read the record's history count as soon as the editor
closed. Since WS-F the editor closes at queue admission, so under host load
the read found 2 revisions where it expects 3 (run
`ifb-f6-functional-20261222a`). The test now waits for the cell to settle.
The other history reads of the e2e specs were checked: each follows a wait on
the server's answer.

**The row-repair work left one unit row failing.**
`web.workbook.regression.timeline_row_action_overlay_opens_from_pointer_a_d6ad456872`
fired a scroll event at `window` and expected the row menu to close. The
repaired scroll handler closes the menu only for a target that contains the
grid, and `window` is not a node. A browser dispatches a viewport scroll at
the document, so the test now fires it there and passes. This is outside
steps F-6 and F-7; the row-repair session did not run unit rows in this
checkout.

**A third inspector command had no effect once.** In run
`ifb-f6-functional-20261222a`,
`module.entities.browser.entity_merge_exact_recovery` clicked Start merge
right after opening the inspector and the merge form did not open. The row
passed alone (`ifb-f6-merge-20261222a`). It is the shape of the pivot row
(§2.8) and the Evidence row (§2.10). A separate session traced it on
2026-12-22: a pressed inspector command moves about 40 px when the Timeline
preview above it settles before the release, so the click reaches no command.
Its fix is on `main` as `bdba8f636` since 2026-12-22.

**A new capture's binding passes the schema check only after its golden
exists.** `make source-check CHECK=schema` rejects a normalization binding
whose golden path is missing from the golden manifest ("invalid normalization
binding", run `20261222T203149Z-p403981`), and the update target writes that
manifest. A new capture is therefore registered, refreshed, and only then
schema-checked; the check passed after the refresh
(`20261222T212608Z-p817027`).

**The rows that failed on the committed sources pass.** The six rows of
§2.7, five functional and one stateful, pass in runs
`ifb-f6-functional-20261222a` and `ifb-f6-stateful-20261222c`, with the
row-repair work in the tree.

**A "rich" Timeline capture must not edit a seeded row.** Its profile
requires every rendered core investigation cell to show its seeded value, so
the capture of step F-7 edits two rows it creates for the purpose.

### 2.12 Inspector close and the grid's scroll position

2026-12-22, on the maintainer's "Fix the scroll". Each item was recorded by a
probe in a browser row or shown by a row that fails without the change.

**The cause, corrected.** A probe in the failing accessibility row recorded
every scroll and focus change around the inspector's Close (run
`ifb-scroll-probe-20261222a`; the probe is removed). It saw one scroll: the
grid adapter's focus request moving the grid from 963 px to 1086 px. The
inspector lies over the grid at 1024 px and does not narrow it. The cell that
opened the row menu spanned 846 px to 1146 px and the grid ends at 1023 px,
so the grid's edge already cut the cell when the menu opened. The row-repair
return asks the adapter to focus that cell, and every focus request revealed
its target in full.

**The two captures close the inspector in a narrower window.** Their flows
open the inspector at 1280 px, narrow the window to 768 px and press Close
there. The invoking cell is then wholly out of view, and the grid moved
335 px to reveal it.

**The older return to the active cell had the same defect.** The continuity
port's restore is what returns focus to the active cell when an inspector
closes on Timeline, Hosts, Identities, the generic surfaces and Assessments.
It called `scrollToAnchor` and then a revealing focus request. With only
that path put back, the new browser row fails at its active-cell case: the
grid is at 450 px before the inspector opens and at 670 px after it closes
(run `ifb-scroll-mutation2-browser-20261222a`). No row covered this before.

**The rule comes from Core 03.** Core 03 words each comparable return as
focus returning with the scroll position preserved: REQ-03-047 after a
conflict resolution, REQ-03-283 after a same-row mutation and REQ-03-271
after a Party action. Design §8.4's keyboard matrix says where focus goes
when an inspector closes and §8.5 gives the fallback ladder; neither says
anything about scrolling. The fix applies the Core 03 wording: a focus return
to a grid cell does not move the grid. Design §12.5's reveal obligations
(editor activation, rejection focus recovery, correction controls) are
untouched, and so are Find and keyboard navigation: those requests reveal
their target as before.

**What was built.**

- The grid adapter's `requestFocus` takes `preserveViewport`. With it the
  request selects the cell in the grid library and focuses it with scrolling
  prevented. It reveals nothing. The library keeps its selected cell mounted
  outside the viewport, so a cell that virtualization had removed is focused
  without a scroll either. The library scrolls a cell it already has selected
  when asked to select it again; the adapter puts the scrollport back in the
  same call.
- The row menu's focus return passes the option. That covers a dismissal
  with Escape and the inspector close that the row-repair work routes
  through it.
- The continuity port's restore passes the option and no longer calls
  `scrollToAnchor`.
- Adapter unit title `returns focus to a cell outside the viewport without
  moving the scrollport`, row
  `package.grid_adapter.regression.focus_return_preserves_viewport`.
- Browser test `Closing the Inspector returns focus to its cell without
  moving the grid`, row
  `module.timeline.browser.inspector_close_keeps_viewport`, with three
  cases at 1440×900: a row menu opened on a cell that the grid's edge cuts
  off; the invoking cell scrolled out of view while the inspector is open;
  and the Inspect control on an active cell that the grid's edge cuts off.
- The row menu's unit assertions name the option.

**Choice taken: a cell out of view takes focus where it is.** The
alternative was to keep the grid still only while some part of the cell is
in view and to reveal a cell that is wholly out of view. That alternative
moves the grid when the analyst has scrolled away with the inspector open,
and it would have changed the two captures. The cost of the choice: after
such a close the focused cell is not visible until a navigation key is
pressed. The browser test presses ArrowLeft after that close and finds the
active cell inside the grid.

**Not changed.** The conflict resolver focuses its cell with a revealing
request and then writes back the scroll position it captured. It could pass
the new option instead; it works and was left alone. The Timeline viewport
continuity controller keeps its revealing requests, because it places the
viewport itself first.

**The row-repair session's open question stands.** With a cell on row A
active and the inspector opened from row B's menu or from the view bar,
closing returns focus to A's cell. Design §8.4 says "invoking row/control"
and Core 03's shortcut list says "the prior cell". This fix does not decide
it; both returns now leave the grid where it is.

**One functional row fails because of commit `bdba8f636`, not this change.**
`module.workbook.browser.contextual_task_plain_candidate_clicks_retain_ed_b7902be5cd`
(`reference-multiple.spec.ts`) selects two candidates in the Linked Records
picker of a contextual Task request and then clicks the source's checked box
to clear it. The click has no effect: the picker still reads "3 selected" and
the box stays checked. The row failed in the suite
(`ifb-scroll-functional-20261222c`) and alone
(`ifb-scroll-refmulti-20261222a`). It passed earlier the same day in
`ifb-f6-functional-20261222a`, before that commit reached `main`. With this
section's change switched off it still fails
(`ifb-scroll-refmulti-attrib1-20261222a`). With
`workbookInspectorReadingPosition.ts` put back to the parent of `bdba8f636`
it passes (`ifb-scroll-refmulti-attrib2-20261222a`). That commit restores the
inspector's reading position in the turn of any change inside the inspector
body. The mechanism and the repair are in §2.13.

| Check | Run | Result |
| --- | --- | --- |
| `make format`; `make lint CHECK=types`, `frontend`, `frontend-boundary`, `scripts` | `20261222T223315Z-p1043702`, `20261222T223318Z-p1044034`, `20261222T223345Z-p1044454`, `20261222T223347Z-p1044665`, `20261222T223356Z-p1045053` | Pass. |
| `make generate`; `make source-check CHECK=catalog`, `generated`, `schema` | `20261222T222745Z-p1008622`, `20261222T223358Z-p1045258`, `20261222T223401Z-p1045561`, `20261222T223416Z-p1048458` | Pass. The first `generate` failed because the two new catalog rows were not in row-identifier order. |
| New adapter unit row and the range-preserving row beside it | `ifb-scroll-unit-adapter-20261222b` | Pass, 2 rows. The first form of the new test timed out: it awaited the request inside the scope that has to flush the render which mounts the cell. |
| Seven `web.workbook` unit rows on the row menu, the composition lifecycle, the continuity port and deferred continuity | `ifb-scroll-unit-workbook-20261222a` | Pass. |
| New browser row and `module.timeline.browser.row_action_menu` | `ifb-scroll-timeline-20261222a` | Pass, 2 rows. |
| The accessibility row and the two visual rows of §2.11 | `ifb-scroll-workbook-20261222a` | Pass. The two captures match their committed goldens. |
| Mutation: the option ignored by the adapter | `ifb-scroll-mutation1-unit-20261222a`, `ifb-scroll-mutation1-browser-20261222a` | Both new rows fail, as intended: the unit title sees the library scroll once, and the browser test finds the grid at 670 px where it was at 450 px, at the row-menu case. |
| Mutation: the option dropped from the continuity restore only | `ifb-scroll-mutation2-browser-20261222a` | The new browser row fails at the active-cell case only, as intended. |
| `make test-slice OWNER=package.grid_adapter` | `ifb-scroll-unit-adapter-20261222c` | Pass, 48 rows. |
| `make test-slice OWNER=web.workbook` | `ifb-scroll-unit-web-workbook-20261222c` | Pass, 351 rows. |
| `make browser-e2e SUITE=accessibility` | `ifb-scroll-accessibility-20261222c` | Pass, 60 rows. The row of §2.11 passes. |
| `make browser-e2e SUITE=visual` | `ifb-scroll-visual-20261222c` | Pass, 56 rows, against the committed goldens. |
| `make browser-e2e SUITE=stateful` | `ifb-scroll-stateful-20261222c` | Pass, 59 rows. |
| `make browser-e2e SUITE=functional` | `ifb-scroll-functional-20261222c` | 459 rows passed and 1 failed: `module.workbook.browser.contextual_task_plain_candidate_clicks_retain_ed_b7902be5cd`, caused by commit `bdba8f636` and not by this change (above). |
| That row alone; with this change off; with the reading-position file at the parent of `bdba8f636` | `ifb-scroll-refmulti-20261222a`, `ifb-scroll-refmulti-attrib1-20261222a`, `ifb-scroll-refmulti-attrib2-20261222a` | Fail, fail, pass. |

The four suites ran because the change is in the adapter's shared focus
request, which every surface uses when an inspector closes, and the defect
of §2.11 was found by suite rows that no targeted selection had predicted.
No `make check` or `make ci` was run: the change is confined to the web
client's focus return and its tests. Not checked: a seeded review session,
forced colours and right-to-left rendering.

### 2.13 A click lost in a list that scrolls inside the inspector

2026-12-22, on the maintainer's "Yes, repair the picker click". The row of
§2.12 that commit `bdba8f636` broke passes again, and that commit's own rows
still pass.

**The cause.** A probe in the failing row recorded pointer, focus, scroll and
content-change events around the lost click (run `ifb-picker-probe-20261222a`;
the probe is removed). The candidate list of the Linked Records picker is a
scrollport of its own inside the inspector body. Playwright scrolled that list
44 px to bring the source's checkbox into view, and the inspector body stayed
at 3192 px. The press reached the source's checkbox. In the same turn the
press changed attributes in the list (React writes `name` and `type` on each
input it updates), and the reading-position owner answered that change. The
checkbox that held focus, the second candidate's, showed 44 px lower than the
owner had recorded, so the owner scrolled the body to 3236 px to put it back.
The release met the second candidate's checkbox, the browser sent the click to
the list, and no box changed.

The owner recorded a held control's place as where it shows below the body
top. A scroll inside a nested scrollport changes that with no content change,
and the owner took it for content arriving above. Before `bdba8f636` the owner
restored only on a resize of the body's children, so the mistake was rare.
That commit made the owner answer every content change in the body, which an
ordinary press causes. An analyst reaches the defect the same way as the row:
scroll the candidate list with the wheel, then press a checkbox.

**What changed.**

- **The owner's measure** (`workbookInspectorReadingPosition.ts`). A held
  place is the one content gives the element: where it shows, plus the scroll
  position of every scrollport between it and the body. A nested scroll
  leaves that unchanged, and content arriving above still changes it by its
  height. Placing an element at the body top still uses where it shows.
- **Unit test.** The registered title "holds the reading position while
  content above settles" gains the case: focus inside a section that then
  scrolls its own content 30 px, a content change, and the body stays;
  content committed above then moves the body by its height.
- **READMEs** of `layout` and `inspector/presentation` state the rule.
- `reference-multiple.spec.ts`, the catalog and the goldens are unchanged.

**Choice taken.** The measure changed, and the owner listens to no further
events. The alternative was to watch the scroll events of nested scrollports
and record the held place again. A scroll event arrives with the next frame,
after the press, which is the timing problem `bdba8f636` had to handle for
the body. The picker's reveal helper (`revealLocalFocus`) also scrolls nested
scrollports; the owner no longer restores against those scrolls either.

**Not changed.** Content that arrives inside a nested scrollport above a held
control still moves the body by its height. Whether the nested scrollport
should take that movement is not decided, and no row covers it.

| Check | Run | Result |
| --- | --- | --- |
| Probe in the failing row | `ifb-picker-probe-20261222a` | Fails by design and carries the recorded events. |
| Unit row `web.workbook.regression.inspector_reading_position` with the new case, before the change | `ifb-picker-unit-red-20261222a` | Fails as intended: "expected 320 to be 350", the body moved by the nested scroll. |
| The same row with the change | `ifb-picker-unit-green-20261222a` | Pass. |
| `make format`; `make lint CHECK=types`, `frontend` | no run identifier kept | Pass. |
| The picker row, the four reading-position browser rows of `bdba8f636` and `module.workbook.browser.inspect_opens_active_cell_row` | `ifb-picker-browser-20261222a` | Pass, 6 rows. |
| `make test-slice OWNER=web.workbook` | `ifb-picker-unit-web-workbook-20261222c` | Pass, 351 rows. |
| `make browser-e2e SUITE=functional` | `ifb-picker-functional-20261222c` | Pass, 460 rows. The row of §2.12 passes. |
| `make browser-e2e SUITE=accessibility` | `ifb-picker-accessibility-20261222c` | Pass, 60 rows. |
| `make browser-e2e SUITE=visual` | `ifb-picker-visual-20261222c` | 55 rows passed and 1 failed: `module.workbook.visual.decision_supersession_review_recovery`, in one capture of three, from an unruled timestamp and not from this change (below). |
| `make browser-e2e SUITE=stateful` | `ifb-picker-stateful-20261222c` | Pass, 59 rows. |

The four suites ran because the owner positions every inspector body on every
surface, and the defect was found by a suite row that no targeted selection
had predicted. No `make check` or `make ci` was run: the change is confined
to the web client's inspector scroll owner and its test.

**One capture was unstable for another reason (step I-7, repaired for
`Updated` in §12.6).**
`decision-supersession-review` at 1280 px failed in the suite with 2,973
differing pixels: three text lines in the inspector sit one pixel lower. The
narrow capture and the accepted capture of the same row passed.

- **Not this change, and not `bdba8f636`.** Alone, the row failed 2 of 3 runs
  with the change (`ifb-picker-vis-fix-20261222a` to `c`) and 1 of 3 with the
  owner file as committed (`ifb-picker-vis-head-20261222a` to `c`). It then
  passed 8 of 8 with the owner file from before `bdba8f636`
  (`ifb-picker-vis-parent-20261222a` to `h`) and 6 of 6 with the change
  (`ifb-picker-vis-probe-20261222a` to `f`). Every failure fell between 00:03
  and 00:09 UTC and every later run passed, whichever owner file was in place.
- **What differs.** The failing runs record the inspector body at 1712 px
  with 2977 px of content, the passing runs at 1696 px with 2961 px: 15.8 px
  more content above the anchor, which leaves the anchor at another fraction
  of a pixel.
- **The cause, measured** (`ifb-picker-vis-measure-20261222a`, a probe that is
  removed). The Details `Updated` value of the Decisions inspector carries no
  `data-generated-metadata` marker. Its column is 207.81 px wide and its text
  measured 162 px to 211 px for eight timestamps. A value wider than the
  column wraps, and its row grows from 28 px to 43.8 px, which is the 15.8 px.
  A minute from 00 to 09 puts a wide `0` where a later minute has a narrower
  digit.
- **A second value can do the same, rarely.** The Details `Owner` value, the
  actor's identifier, has no marker either. In its 160.81 px column it takes
  two lines for most identifiers and three for a few, 20.3 px more: 3 of
  4,000 random identifiers at 1280 px and none at 768 px
  (`ifb-i7-owner-measure-20261222a`).
- **Unruled and harmless here.** `selected-reference-id` is mounted once with
  no rule in this capture. It lies below the captured area and its height did
  not change over six identifiers.

This is the class of step I-6 (§2.8, §12.3). The inspector marks system
timestamps by field in `WorkbookInspectorSavedDetails.tsx`, and the Decisions
field is not in that table.

### 2.14 Findings of the inspector editing work

2026-12-22, on the maintainer's "Start WS-G". Steps G-1 to G-3 are built
(§7.7). Step G-4 was built later, on 2026-12-24 (§7.7).

**A correction to this tracker and to unit IF-8's notes.** G-5's rationale
and the notes of IF-8 said the grid edits all ten Timeline text fields in a
one-row control that keeps line breaks. That holds for two of them.
`timelineFieldRegistry.ts` marks only RAW Activity and Activity Synopsis
`multiline`; the Timeline grid edits the other eight in a single-line `input`,
and a single-line input cannot hold a line break. All ten fields are
`timeline_visible_text_v1`, which Core 01 calls source-preserving. From
source, not run: editing one of those eight cells in the grid, when its saved
value holds a line break, would write the value without it. The inspector does
not copy that choice. The chooser now gives source-preserving text a multiline
control on every surface, one row tall in a compact row, and the browser row
proves a line break survives an edit there. That work left the Timeline
grid's own editor as it was. It is fixed in §2.15, where a run confirmed the
loss.

**How I read the adopted text.** These readings are mine.

- "Rows below move only by the control's growth" governs attachment. Once a
  draft exists, the `Unsaved change` title, the accepted value, the
  explanation and `Discard draft` take their own room below the control. The
  same paragraph requires them, and they cannot be shown in no room.
- "Once the draft differs from the accepted value" is implemented as "the
  draft store holds a draft". The first change makes the draft and it stays
  until it is submitted or discarded, which is the lifetime the sentence
  gives the title. The store now makes no draft for a first value equal to the
  accepted one, which before happened on Clear of a value that was already
  Not set.
- Close editor is an icon in a compact row and text in a narrative row.
  Registry row `close_editor` is `label_optional`, and both forms carry its
  name, `Close editor for <field label>`. With a text label the commands do
  not fit beside the control at the Inspector's 420 px minimum.
- An editor that cannot edit and holds no draft is not attached. In a closed
  incident, or for a viewer, a field whose editor was open would otherwise
  show a disabled control in place of a saved value that can be read and
  copied. Functional row `module.timeline.browser.scalar_clipboard_composition`
  found this.

**What still moves a row, or sits oddly, and is left as it was.**

1. **The saved-change receipt.** After an accepted write, the explicit-patch
   owner's receipt stays in the attached editor until it is dismissed:
   "<record> — <field>: Saved, version N. Change saved." and
   `Dismiss change notice`. It is 141 px tall in the Analyst row at the
   Inspector's minimum width. Design §7 forbids dismissing a receipt
   implicitly, so nothing was changed. G-5's "saved state" criterion holds
   once the receipt is dismissed or the editor is closed, and not while the
   receipt shows.
2. **The compact control is narrow.** At the Inspector's minimum width
   (420 px, 394 px of content) the control is about 110 px wide, because
   Clear, Update and the close icon share its line. A value longer than about
   twelve characters wraps and the control grows by a line, which the adopted
   text allows. By the same arithmetic the control is about 150 px in a
   1440 px window and about 200 px in a 1920 px one; those two are computed,
   not measured. Showing Update with the unsaved change, below the control,
   would give the control about 77 px more. It needs a change to the adopted
   sentence "Primary `Update` and `Close editor` follow the control in the
   same row group", so it is not built.
3. **The editor stays attached after an accepted Enter,** as it does after
   Update. The adopted text does not say it closes.
4. **`Unfinished work` appears above Details as soon as a draft exists,**
   with a `View: Unsaved draft: <field>` line under the section navigation.
   Both are the existing attention presentation and were seen in the rendered
   states. Whether the focused control keeps its place when they appear was
   not measured.
5. **A textarea reports its value with LF line endings.** Editing a value
   that holds CRLF rewrites its line endings on the first keystroke. This is
   true of every multiline editor in the grid and the inspector, before and
   after this work. Measured in §2.15.

**Two repairs the wider run asked for.** The functional suite failed two rows
on the first build (run `ifb-g-functional-20261222a`). One was the read-only
case above. The other, `module.workbook.browser.inspector_subject_retention`,
expands a long saved value while its editor is attached and expects it still
expanded after the editor closes. A saved value is now drawn anew when its
editor attaches, shows it or detaches, so `WorkbookInspectorSavedDetails`
keeps which value each field was expanded for.

### 2.15 The Timeline grid editor and line breaks

2026-12-22, on the maintainer's "Fix the grid editor".

**Confirmed by a run.** New browser row
`module.timeline.browser.source_line_breaks` seeds one Timeline row with
`first <field>\nsecond` in each of the ten text fields, opens each cell in
the grid, types one character and presses Tab. On the unchanged editor it
failed at the first field, Date Entered: the saved value was
`first timeline.date_entered_textsecond!` (run `glb-red-20261222a`). The line
break was gone.

**The cause.** `timelineFieldRegistry.ts` carried a `multiline` flag on two of
the ten bindings, and `TimelineScalarEditor.tsx` rendered a single-line
`input` for the other eight. A browser removes every line break from the
value a single-line input is given, so the first keystroke made a draft
without them. All ten fields are bound to `timeline_visible_text_v1`, which
stores line endings exactly (Core 01 REQ-01-614), and Design §12.5 chooses an
editor by the field's contract. The flag answered per field what the contract
answers once for all ten.

**The fix.** The flag is gone. `TimelineScalarEditor` renders one control for
every Timeline text field, the one-row textarea that RAW Activity and
Activity Synopsis already used, in committed cells and in the new row. The
adapter's stylesheet already gives an input and a one-row textarea one box
(WS-D), and the visual suite passed with no golden changed (run
`glb-visual-20261222a`, 56 rows).

**What changes for the analyst.** These follow from the adopted key contract
(Core 03 REQ-03-218 and the keyboard matrix row for a multiline editor). No
rule is new.

- While one of the eight cells is being edited, Shift+Enter adds a line
  break. Before, it committed and moved up a row. Shift+Enter still moves up
  from a cell that is not being edited.
- Every text cell of the new row is always an editor, so Shift+Enter no
  longer moves up from the new row in any text column. Shift+Tab and the
  pointer do.
- Text of several lines pasted into one of the eight editors keeps its line
  breaks. Before, the browser joined the lines with spaces.
- A value wider than its column wraps inside the one-row editor and scrolls
  by line, as RAW Activity and Activity Synopsis did. An input scrolled
  sideways.

**Tests that stated the old editor.** Four expectations named the single-line
input and moved with it: the editor's unit test; the keyboard row's
Shift+Enter from the new row's Data Source cell, which now expects a line
break and adds Shift+Enter from a cell that is not being edited; the
clipboard characterization row, which expected two pasted lines to become one
in Data Source; and the geometry row's editor kind for Device/Object.

**Two weak expectations in tests of this effort, found by the wider run.**

- The inspector row of §7.7 compared every field row's height after a save.
  Timeline's `Edited` value is written by the server and took a second line,
  15.8 px, in run `glb-functional-20261222a`. Rows of read-only fields are
  now exempt from the height check, and their change is carried to the rows
  after them.
- The save-status row expected the rejection announcement of WS-F to name the
  row by its text before a remote change. The runtime names the row by its
  newest known text, and whether the change event or the refusal arrives
  first is a race (run `glb-stateful-20261222a`). I first made the
  expectation accept either name; §2.16 replaces that with a fixed order.

**A functional row that fails in some runs, not caused by this fix.**
`module.entities.browser.the_browser_workbook_shows_auto_resolution_only_758d41a16f`
failed in both full functional runs (`glb-functional-20261222a` and `b`) and
passed alone, in six repetitions (`glb-stress-entities-20261222a`) and in the
ten earlier functional runs of this effort.

- What happens. The test adds a host mention from the Inspector and expects
  the row's Activity Synopsis cell, which takes focus afterwards, to stay
  fully visible. The `Auto-resolution disclosures` region then appears above
  the grid. A probe measured it at 42.6 px: the grid's viewport went from
  574 px to 531.4 px and every row moved down by that much (run
  `glb-entities-probe-20261222a`; the probe is removed). A row near the
  grid's lower edge ends below it, and nothing scrolls it back.
- Why only some runs. The test's Timeline rows have no activity date, so they
  sort by record identifier, which is random. The row was 16th of 34 in the
  probe run and passed; it was 24th and 34th in the two failures.
- Not the editor. With the filler rows given dates, so that the test's row is
  last, the row failed the same way with the new editor and with the
  single-line input put back (runs `glb-entities-bottom-a-20261222a` and
  `glb-entities-bottom-b-20261222a`).
- Not explained. It also failed with the continuity restore's
  `preserveViewport` switched off (`glb-entities-bottom-c-20261222a`), so
  that flag of §2.12 alone does not account for it. I did not establish
  whether the forced case fails on the committed sources. All three
  temporary edits are removed and the files' hashes checked.
- Open. What the grid should do when a region above or below it takes its
  height while a cell is active is proposal P-2 of §2.16. The test's row
  order is fixed there.

**Still open.**

1. **Windows line endings are rewritten on edit.** Measured: a value saved as
   `first …\r\nsecond`, edited by one character in the grid, was written
   back as `first …\nsecond!` (run `glb-crlf-probe-20261222a`; the probe is
   removed). A textarea reports its value with line feeds only. Core 01
   REQ-01-614 stores the exact sequence, so the edit changes more of the
   value than the analyst touched. This holds for every textarea editor, in
   the grid and the Inspector, and held for RAW Activity and Activity
   Synopsis before this work. Proposal P-1 of §2.16. Not built.
2. **A stray line break is hard to see.** The one-row editor shows one line,
   so a Shift+Enter pressed by habit in a short field such as IP Address
   scrolls the first line out of view, and the saved cell shows a line break
   as a space. Not addressed.
3. **The key for a line break.** Spreadsheets use Alt+Enter and keep
   Shift+Enter for moving up. Moving the line break to Alt+Enter would give
   Shift+Enter back to the eight cells and the new row. It changes adopted
   REQ-03-218, Design's keyboard matrix and the sentence of unit IF-8, so it
   is the maintainer's decision.
4. `TimelineScalarEditor` kept a branch for a surface other than the grid
   (three rows, form style) that no production code renders since the
   Inspector moved to the generic control. Removed in §2.16.

Checks:

| Command | Run | Result |
| --- | --- | --- |
| New row `module.timeline.browser.source_line_breaks` on the unchanged editor | `glb-red-20261222a` | Failed as intended: the saved value had lost its line break. |
| The new row and `module.timeline.browser.spreadsheet_keyboard` on the fix | `glb-green-20261222a`, `glb-fix-timeline-20261222a` | Pass. |
| The editor's unit rows; the 32 Timeline unit rows; `make test-slice OWNER=web.workbook` | `glb-unit-20261222a`, `glb-unit-timeline-20261222a`, `glb-unit-web-workbook-20261222a` | Pass: 2, 32 and 352 rows. |
| `make browser-e2e SUITE=visual` | `glb-visual-20261222a` | Pass, 56 rows. No golden changed. |
| `make browser-e2e SUITE=functional` | `glb-functional-20261222a` | 459 passed, 3 failed: the clipboard characterization row and the inspector row (both repaired above) and the entities row. |
| `make browser-e2e SUITE=functional`, final files | `glb-functional-20261222b` | 461 passed, 1 failed: the entities row. |
| `make browser-e2e SUITE=accessibility` | `glb-accessibility-20261222a` | 59 passed, 1 failed: the geometry row's editor kind, repaired; the row then passed alone (`glb-fix-grid-20261222a`). |
| `make browser-e2e SUITE=stateful` | `glb-stateful-20261222a` | 58 passed, 1 failed: the save-status row, repaired; it passed alone before and after (`glb-iso-stateful-20261222a`, `glb-fix-workbook-20261222a`). |
| `make format`; `make lint CHECK=types`, `frontend`, `frontend-boundary`; `make generate`; `make source-check CHECK=catalog`, `generated`, `schema` | no run identifier kept | Pass, on the final files. |

The accessibility and stateful suites were not repeated as a whole after
their one row each was repaired. No `make check` or `make ci` was run.

### 2.16 The plan's principles applied to §2.15

2026-12-22. While §2.15 was being verified the maintainer sent the plan's
five principles again, beginning "Prefer clean structural fixes over tactical
patches." Three things §2.15 had settled tactically were redone. The two
defects it found have structural proposals. Both were built afterwards on
the maintainer's "Build both"; §2.17 records what was built and where it
differs from the text below.

**Redone.**

1. **The scalar editor is the grid's editor.** `TimelineScalarEditor` and
   `useTimelineScalarRenderers` took a `surface` argument and kept a second
   presentation for a surface nothing renders. Both are grid-only: no
   argument, one presentation, and the draft key still says `grid`.
2. **The save-status row states one order.** The remote change and the
   refusal reach the client on two channels. The test now releases the
   refusal after the grid row shows the remote row version, so the
   announcement is exactly `Activity Synopsis, Saved remote value: edit not
   saved.` It passed eight of eight repetitions
   (`glb-status-stress-20261222a`).
3. **The entities row has a fixed row order.** Its filler rows and its two
   rows under test carry activity dates, as other specs already do, so the
   rows under test are always the first two. The test is about
   auto-resolution. It no longer meets the defect of P-2 by chance; P-2
   brings its own check at the grid's lower edge.

**P-1. An edit changes only what the analyst edited.**

- Gap. A textarea reports its text with line feeds only. A draft taken from
  it rewrites every Windows line ending of the stored value on the first
  keystroke (§2.15, measured).
- Remediation. One pure function pair in the workbook's model layer for
  source-preserving text. The control always holds the normalized text. Each
  input maps back to stored text by keeping the unchanged start and end of
  the previous stored draft, carriage returns included, and taking only the
  changed span from the control. `TimelineScalarEditor` and the generic
  multiline control use the pair for `timeline_visible_text_v1` and for no
  other contract: `multiline_body_v1` and `reason_note_v1` normalize line
  endings by their own rule.
- Area. Implementation and tests. Core 01 REQ-01-614 already requires the
  exact sequence. Design §12.5 could carry one proposed sentence: an editor
  of source-preserving text changes only the span the analyst edits.
- Rationale. The editor then cannot alter text the analyst did not touch,
  whatever the browser's control does. Keeping the control's own text
  normalized means React never writes the control again, so the caret and
  the browser's undo history are untouched.
- Long-term benefit. One place states how stored text and control text
  relate. A later exact-text field uses it and has no rule of its own.
- Compatibility. None for stored data. A line break the analyst types is a
  line feed, as today.
- Risk of leaving it. An analyst who fixes one character in an imported
  Windows excerpt changes every line ending of it, and History shows a
  change they did not make.
- Validation. Unit: mapping a stored value to control text and back returns
  it exactly; an edit inside one line keeps every other carriage return.
  Browser: the line-break row of §2.15 with `\r\n` seeded, in the grid and
  in the Inspector, saves `\r\n` in every untouched place; undo after a
  paste still works in the clipboard characterization row.

**P-2. A region that takes the grid's height moves no row, and the grid keeps
its focused cell in view.**

- Gap. The `Auto-resolution disclosures` region arrives above the grid and
  takes 42.6 px from it. Every row moves down, and a focused row near the
  lower edge ends out of view (§2.15, measured and reproduced with the row
  forced last).
- Remediation, two parts.
  1. The disclosure region renders in the work area's notice host at the
     block end, the host WS-F gave the work-area notice (§2.10), so its
     arrival moves no row. Design §9.4 requires "a compact same-sheet
     layout region" and names no edge.
  2. The grid adapter already reveals an open editor when the grid's size
     changes (`bindGridEditorReveal` in `editorReveal.ts`). The same owner
     covers the focused cell: when the grid's viewport shrinks and the
     focused cell was fully in view, the grid scrolls by the least amount
     that keeps it in view. It does nothing for a cell that was not in
     view, and nothing on a focus return, which stays as decided in §2.12.
- Area. Implementation, tests, and one proposed Design sentence in §8.5:
  a change of the grid's size does not hide the focused cell.
- Rationale. Part 1 removes the movement of every row. Part 2 is needed with
  it, because a region at either edge still takes height. One rule for "the
  grid got smaller" serves every present and future region and the
  Inspector's opening.
- Long-term benefit. A new notice or band needs no scroll code of its own,
  and no test depends on where a row happens to sit.
- Compatibility. Opening the Inspector narrows the grid. With part 2, a
  focused cell that the Inspector would cover scrolls into view by the least
  amount. Today it stays covered. This is the one behaviour that needs the
  maintainer's agreement, since §2.12 decided that focus returns do not
  move the grid.
- Risk of leaving it. Keyboard focus sits on a row the analyst cannot see
  after an ordinary action, and any test that touches a row near the lower
  edge can fail by row order.
- Validation. Browser: the entities scenario with its row forced last keeps
  the focused cell in view and the rows above it in place; opening the
  Inspector over a focused cell keeps that cell in view; closing it still
  moves nothing (the rows of §2.12 unchanged).

**Not traced.** The Timeline's draft registry, keyboard controller and write
coordination still carry `inspector` branches for scalar fields. The
Inspector's collection inputs use that surface, so the type stays. Which
scalar branches are dead needs a trace before anything is removed.

Checks on the final files:

| Command | Run | Result |
| --- | --- | --- |
| `make test-stress`, save-status row, 8 repetitions | `glb-status-stress-20261222a` | Pass, 8 of 8 |
| `make test-stress`, entities row, 4 repetitions | `glb-final-entities-20261222a` | Pass, 4 of 4 |
| `make test-slice OWNER=module.timeline`, two editor rows | `glb-final-unit-20261222a` | 2 passed |
| `make test-slice OWNER=web.workbook` | `glb-final-unit-workbook-20261222a` | 352 passed |
| `make browser-e2e SUITE=functional` | `glb-final-functional-20261222a` | 462 passed |
| `make browser-e2e SUITE=accessibility` | `glb-final-accessibility-20261222a` | 60 passed |
| `make browser-e2e SUITE=stateful` | `glb-final-stateful-20261222a` | 59 passed |
| `make browser-e2e SUITE=visual` | `glb-final-visual-20261222a` | 56 passed, no golden changed |
| `make format`, `make lint CHECK=types`, `CHECK=frontend`, `CHECK=frontend-boundary` | | Pass |

### 2.17 P-1 and P-2 built

2026-12-22 and 2026-12-23, on the maintainer's "Build both". Nothing is
committed.

**P-1. An edit changes only what the analyst edited.**

- `workbookLineEndings.ts` in the workbook's model layer holds the one
  relation between a stored value and the text of the text area that edits
  it. `textAreaText` gives the text the control holds, with line feeds only.
  `storedTextAfterEdit` takes the stored draft and the control's text, keeps
  the unchanged start and end of the stored draft exactly, and takes only
  the changed span from the control.
- Users: the generic text area of `GenericMutationControl`, the Timeline
  grid's scalar editor and the conflict resolver's merged value. The
  Timeline draft registry uses it when it captures an editor's draft.
- Only the editor reads its control's text. The Timeline keyboard controller
  now receives the draft as an argument and no longer reads the control.
- **Difference from the proposal.** The proposal applied the pair to
  `timeline_visible_text_v1` only. It is applied to every text area that
  edits a stored value. `multiline_body_v1` and `reason_note_v1` replace
  carriage returns in their own normalization
  (`normalizeWorkbookAuthoringText`), so the result for them is unchanged,
  and no control needs to know its field's contract.
- **A lone carriage return at the edge of an edit.** A line feed typed
  directly after a stored lone carriage return would pair with it and read
  as one line break. The carriage return is then part of the change. The
  first unit run found this for the value `\r\r` (`p1-unit-20261222a`).
- **Limit.** Text pasted into a control arrives with line feeds, as before:
  the browser converts it before any script sees it.

**P-2, part 1. The disclosure region sits under the grid.**

- `WorkbookSurfaceLayout` has a notice band at the block end of the work
  area. It holds a surface's `workAreaNotices` and, below them, the shell's
  work-area notice of WS-F. `workAreaFeedback`, above the grid, keeps
  contextual actions only; on Timeline that is the bulk tag control.
- Timeline passes its `Auto-resolution disclosures` region as
  `workAreaNotices`. Its rule line is now on its upper edge.
- Design §9.4 names no edge for the region, and §8.3 already asks that
  feedback preserve grid-row geometry. No Design text was changed. A
  sentence that states the lower edge is not drafted into Design.

**P-2, part 2. The grid keeps its focused cell in view when it loses space.**

- `focusedCellRetention.ts` in the grid adapter observes the grid's scroll
  element. When it loses height and the focused cell was in view between its
  upper and lower edges, the grid scrolls by the least amount that shows the
  cell; the same for width. Each axis is judged alone, so a height loss
  never moves the grid sideways.
- It does nothing when the grid grows, when the cell was already out of
  view, when focus is outside the grid, and when an editor is open, which
  has its own reveal.
- **The new row's hairline.** The new row held at the lower edge lies 1 px
  over the last committed row, so at the grid's end the last row ends 1 px
  under the visible area. "In view" allows 1.5 px. Without it the rule did
  not act on the last row, which is where an analyst adds entries.
- **Sizes in fractions.** The first build compared two readings of
  `clientHeight`, which is a whole number, and a region 29.19 px high made
  it miss by 0.19 px. The observer's own fractional sizes are used.
- **Opening the Inspector.** §2.16 said a focused cell the Inspector would
  cover scrolls into view. That holds only while focus is still in the
  grid. `Inspect` on Timeline moves focus to the Inspector's heading, so
  there the grid does not move. Not measured for a row's Inspect button
  that sits in a grid cell. Closing the Inspector enlarges the grid and
  moves nothing, as §2.12 decided.

**Tests.**

| Check | Where | Proof that it can fail |
| --- | --- | --- |
| Every edit of every value of up to five characters over `a`, `\r`, `\n` reads back as the text the analyst sees; untouched line endings are kept | `workbookLineEndings.node.test.ts`, row `web.workbook.regression.text_area_line_endings` | First run failed on `\r\r` (`p1-unit-20261222a`) |
| A grid edit of each of the ten Timeline text fields, seeded with `\r\n`, `\r` and `\n`, saves every untouched line ending | `timeline-grid-entry.spec.ts`, row `module.timeline.browser.source_line_breaks` | Failed before the mapping: the saved value held `second\nthird` for `second\rthird` (`p1-red-timeline-20261222a`) |
| An Inspector edit of Data Source seeded with `\r\n` writes `Accepted\r\nsource!` | `workbook-inspector-edit.spec.ts`, row `module.workbook.browser.inspector_editor_in_place` | Failed before: wrote `Accepted\nsource!` (`p1-red-workbook-20261222a`) |
| The resolver's merged value and the keyboard controller's commit keep `\r\n` | `WorkbookShell.collaboration.test.tsx`, `TimelineScalarEditor.test.tsx`, `useTimelineKeyboardController.test.tsx` | |
| A disclosure's arrival moves no row; a second one leaves the focused last row in view | `autoresolve.spec.ts`, new row `module.entities.browser.auto_resolution_disclosure_placement` | Failed before part 1: the first row moved 42.59 px (`p2-red-entities-20261222a`). Failed with part 1 alone: the focused row ended 30 px under the visible area (`p2-part1-entities-20261222b`) |
| A plain focused cell stays in view when the window loses 60 px of height or width; growth and a cell left cut by the edge move nothing | `timeline-grid-entry.spec.ts`, new row `module.timeline.browser.shrinking_grid_keeps_focused_cell` | Failed with the retention switched off: the cell was hidden by 60 px (`p2-mut-shrink-20261222a`) |
| Least scroll per axis, fractional sizes, the hairline, growth, no focus, open editor | `focusedCellRetention.test.ts`, new row `package.grid_adapter.regression.focused_cell_retention` | |

`timeline-auto-resolution-feedback.spec.ts` asserted that the region ends
above the grid. It now asserts that the region begins at or under the grid's
lower edge and that the tag control still ends above the grid.

**Checks on the final files.**

| Command | Run | Result |
| --- | --- | --- |
| `make test-stress`, disclosure placement row, 4 repetitions | `p2-green-entities-20261222e` | Pass, 4 of 4 |
| `make test-slice`, shrinking-grid row | `p2-shrink-20261222a` | Pass |
| `make source-check CHECK=catalog`, `CHECK=generated`, `CHECK=schema` | | Pass |
| `make test-slice OWNER=module.timeline`, 32 unit rows | `p12-unit-timeline-20261222a` | 32 passed |
| `make test-slice OWNER=package.grid_adapter` | `p12-unit-adapter-20261222a` | 49 passed |
| `make test-slice OWNER=web.workbook` | `p12-unit-workbook-20261222a` | 353 passed |
| `make browser-e2e SUITE=functional` | `p12-functional-20261222a` | 460 passed, 4 failed (below) |
| `make browser-e2e SUITE=accessibility` | `p12-accessibility-20261222a` | 60 passed |
| `make browser-e2e SUITE=stateful` | `p12-stateful-20261222a` | 59 passed |
| `make browser-e2e SUITE=visual` | `p12-visual-20261222a` | 56 passed, no golden changed |
| `make test-slice`, three presentation rows after their update | `p12-presentation-20261223a` | 3 passed |
| `make test-stress`, the merge row, 4 repetitions | `p12-merge-20261223a` | Pass, 4 of 4 |
| `make format`, `make lint CHECK=types`, `CHECK=frontend`, `CHECK=frontend-boundary` | | Pass |

The suites were run because the generic text area, the surface layout and
the grid adapter are mounted by every surface. The functional suite was not
repeated after its four failures were settled: three by a test edit and one
by the evidence below. No `make check` or `make ci` was run.

**The four functional failures.**

- Three rows, `module.timeline.browser.auto_resolution_presentation_default`,
  `_compact` and `_comfortable`, held the old placement in an assertion.
  Updated as above; they pass.
- `module.entities.browser.the_browser_inspector_merges_duplicate_entities_d0cb95b021`
  began its click on Start merge 31 ms after the click that opened the
  Identities inspector returned, and the merge form did not appear. This is the step that failed in another merge
  row in §2.11, before `bdba8f636`. The run's trace shows:
  - the Timeline query that the inspector's Relationships preview waits for
    began as the inspector opened and took 64 ms, so it ended within a
    millisecond of the press;
  - between the snapshot before the press and the one after it, the preview
    changed from `Loading…` to its three-line result;
  - the inspector body's scroll position was 850 before and after, and the
    button ended 40 px under the point that was pressed;
  - the grid's scroll position was 1278 before the inspector opened and
    after the click, and no request followed the click.
- **Relation to this change.** None found. The grid did not move, the
  notice band is empty on Identities, and the flow holds no text area. The
  row passed alone four times.
- **Not determined.** Whether the release missed the button, which is what
  `bdba8f636` addressed, or the merge form opened and closed again. The
  button shows the focus ring in the last frame. The reading-position
  change of §2.13 does not bear on it: it added the scroll of areas between
  a control and the body, and there is none here. A test that holds the
  Timeline query and presses Start merge would decide it. Decided and
  repaired in §2.18: the release missed the button.

**Not covered.**

- No capture shows the disclosure region, so its place has no golden.
- The retention was run left to right only. Its width rule reads the
  direction, and no right-to-left row exists.
- Design does not state either rule of P-2. Draft sentences: in §9.4, "The
  disclosure region sits at the block end of the work area and its arrival
  moves no grid row"; in §8, "When the grid loses space, a focused cell that
  was in view stays in view by the least scroll." Neither is in Design.

### 2.18 The lost Start merge click

2026-12-23, on the maintainer's "Yes, trace and fix the start merge click
that sometimes does nothing". Nothing is committed.

**Cause.** The release missed the button; the merge form did not open and
close. A pending content change can commit inside a press, between its
pointer-down and the focus move that follows.

- The Timeline response that the Relationships preview waits for is handled
  in one turn, which leaves React an update to render. A press that arrives
  while that turn runs is handled before the scheduled render.
- A listener of the pointer-down sets state, so React renders at once and
  the waiting preview commits in the same pass. Measured: every press
  re-renders the grid's new-row inputs, so this trigger is always present.
  §2.19 traces it to the navigation session.
- The preview's result is three lines where `Loading…` was one. The button
  moves 40.6 px while the press is still being delivered.
- The reading-position owner learned of a pressed control from the focus
  that the press causes (`bdba8f636`). At the commit its reading position
  was still the element a scroll had left at the top, which is above the
  preview, so it restored nothing. Focus then recorded the button at its
  new place.
- The mouse-down still goes to the button, because the browser chose its
  target before the commit. The release lands on the `Merge` heading and
  the click goes to the section.
- Playwright checks the target only at the first event of a click, so it
  reports the click as done.

This matches the failed run of §2.17: scroll position 850 before and after,
the button 40 px under the pressed point, no later frame, and the section
indicator on Relationships.

**How it was found.** A temporary log of the owner's decisions and of the
page's pointer, focus and scroll events, merged by time, in the merge row.

| Probe | Run | Result |
| --- | --- | --- |
| Press, then let the preview through | `smc-probe-20261223b` | The form opened: the earlier fix covers this order. The probe held nothing, because it named the Timeline view `v1`; the view is `cartulary.view.timeline.v2` |
| Queue the press in the turn that reads the response | `smc-probe-20261223c` | Reproduced in both the Hosts and the Identities inspector: the button at 404.3 at pointer-down and 444.9 at mouse-down, release on the `Merge` heading, no form |
| The same, with the change below | `smc-probe-20261223d` | The body moved from 834 to 875 inside the press, the button was at 403.9 at mouse-down, the click reached it and the form opened |

The probe and the log are removed; `support/entities/merge.ts` matches its
earlier digest.

**Change.** `workbookInspectorReadingPosition.ts` records a press.

- The owner listens for `pointerdown` in the window's capture phase, which
  is where a press is first heard. Document-capture listeners and React
  handlers run later, and it is their work that can commit content.
- While the press lasts, the pressed element keeps its place ahead of the
  reading position. The press ends at its release, at a focus move within
  the body (the focused control takes over from the same place), at a
  reader scroll or at a placement.
- When a press ends without a focus move, the body stays where the press
  left it and the reading position is recorded again from there.
- A press is more recent than a body movement whose scroll event is still
  to come, as focus already was.
- A press inside an attached field editor is left to the editor, as focus
  is.

The same rule covers content that a blur commits: a field that saves or
closes as focus leaves it changes the layout inside the mouse-down, before
focus reaches the pressed control. That case was not run.

**Tests.**

| Check | Where | Proof |
| --- | --- | --- |
| Content committed inside a press, with the reading position above it, leaves the pressed control in place; focus then takes over from there | `WorkbookInspectorPresentation.test.tsx`, row `web.workbook.regression.inspector_reading_position` | Failed with the listener switched off: 10 where 40 was expected (`smc-red-unit-20261223a`) |
| A press supersedes a body movement not yet reported | same test | Failed without it: 30 where 70 was expected (`smc-mut-supersede-20261223a`) |
| After a press that moved no focus, the body stays where the press left it | same test | Failed without it: 10 where 70 was expected (`smc-mut-rebase-20261223a`) |
| Start merge pressed as the preview commits inside the press opens the merge form | `workbook-inspector-reading-position.spec.ts`, row `module.workbook.browser.entity_inspector_reading_position_preview` | Failed with the listener switched off: the helper confirmed the commit inside the press and no form appeared (`smc-red-browser-20261223a`). Since §2.20 the check opens the Columns menu first, and was proven again (`pub-mut-press-20261223a`) |

The browser check uses a new helper, `releasePressCommittingResponse`. It
queues the press in the turn that reads the response and returns whether the
settled text arrived between pointer-down and mouse-down; the test expects
true before it judges the click.

**Checks on the final files.**

| Command | Run | Result |
| --- | --- | --- |
| `make test-slice`, the unit row and the browser row | `smc-green-unit-20261223a`, `smc-green-browser-20261223a` | Pass |
| `make test-stress`, the browser row, 8 repetitions | `smc-stress-preview-20261223a` | Pass, 8 of 8 |
| `make test-stress`, the merge row, 4 repetitions | `smc-stress-merge-20261223a` | Pass, 4 of 4 |
| `make test-slice OWNER=web.workbook` | `smc-unit-workbook-20261223a` | 353 passed |
| `make browser-e2e SUITE=functional` | `smc-functional-20261223a` | 464 passed |
| `make browser-e2e SUITE=accessibility` | `smc-accessibility-20261223a` | 60 passed |
| `make browser-e2e SUITE=stateful` | `smc-stateful-20261223a` | 59 passed |
| `make browser-e2e SUITE=visual` | `smc-visual-20261223a` | 56 passed, no golden changed |
| `make format`, `make lint CHECK=types`, `CHECK=frontend`, `CHECK=frontend-boundary` | | Pass |

The suites were run because every inspector mounts this owner and it now
acts on every pointer press in an inspector body. No `make check` or
`make ci` was run.

**Not covered.**

- A press inside an attached field editor can still lose its click to
  content that commits above it. The editor owns its own position there.
- Content that commits before the press, in the instant between the
  reader's aim and the pointer-down, still moves the control: the press
  then lands on whatever took its place. Holding the element under a
  resting pointer would cover it and is a larger change to Design §12.7.
- While the account menu or a Timeline row menu is open, its own
  window-capture listener can run before the owner's. No other listener
  in the client is registered there.
- The blur-commit case above and a touch press were not run.
- Design §12.7 names focus and a reader scroll as the two events that
  decide the reading position. Draft sentence for it: "While a press on an
  element in the body lasts, that element keeps its place, and the body
  stays where the press leaves it." It is not in Design.

### 2.19 The render on every press and key

2026-12-23, on the maintainer's "Trace the re-render". A trace only: no
product file is changed, and the probes are removed.

**Finding.** Almost every pointer press and key press inside the workbook
shell re-renders the whole shell, on every surface, whether or not anything
is pending. §2.18 said a press re-renders the grid's new-row inputs; those
inputs are one visible part of it.

**Chain.**

1. `WorkbookShell.tsx` handles `onPointerDownCapture` and `onKeyDownCapture`
   on the shell section and calls `workbench.cancelNavigation()`. A pointer
   press is exempt only inside `[data-workbook-navigation]`. A key is
   exempt only when it is a bare modifier, an activation key inside that
   area, or a movement key inside the navigation feedback.
2. `cancelNavigation` in `useWorkbookWorkbench.ts` calls
   `session.cancel()`.
3. `WorkbookSessionNavigation.cancel()` always calls `publish(null)`, and
   `publish` always builds a new snapshot object and calls every listener.
   Nothing compares the new snapshot with the old one.
4. `useWorkbookWorkbench` reads that snapshot with `useSyncExternalStore`
   in `WorkbookShell`, so the shell renders again. Its
   `WorkbookWorkbenchContext` value is a new object in each render, so
   every reader of the context renders too.
5. The render runs inside the event, before the press reaches its target.
   React renders updates that wait at default priority in the same pass,
   which is how the Timeline preview of §2.18 came to commit inside a
   press.

The other calls in `cancelNavigation` return early or set a state to the
value it already has when nothing is pending.

**Measured.** A temporary probe in the merge row listened at five stages of
each event and counted DOM writes per stage.

| Input | Unchanged client (`press-probe-20261223e`) | Idle publish switched off (`press-probe-20261223f`) |
| --- | --- | --- |
| Press on an inspector heading, Hosts | 3.6 to 4.7 ms in the pointer-down, 77 attribute writes | 0.1 ms, none |
| Press on the top bar, Hosts | 3.2 to 3.3 ms, 77 | 0.1 to 0.2 ms, none |
| Key `a`, focus in the inspector | 3.7 ms in the key-down, 77 | 0.3 ms, none |
| Key ArrowDown, focus in the inspector | 7.7 ms, 77 | 0.4 ms, none |
| Key Shift | 0.1 ms, none | 0.1 ms, none |
| Press on the top bar, Timeline | 3.1 to 3.5 ms, 71 | 0.2 ms, none |
| Press on a Timeline grid header | 2.9 ms, 71 | 0.2 ms, none |

- The time falls between the document's capture listeners and the end of
  React's capture stage, which is where the shell's handler runs.
- The writes set attributes to the values they already hold. All six
  inputs of the page are among them, the inspector's included. Most of the
  grid's part comes from the inline ref callbacks in `rdgCompiler.tsx`,
  which mark every header and cell again whenever the grid renders.
- Switching the publish off when the session is idle removes all of it, so
  it is the only trigger in these cases. That edit was a probe and is
  reverted; the file matches its earlier digest.
- The grids were small: the Timeline one had four rows, counting its
  header. The cost on a full grid was not measured. No key was typed in a
  cell editor; the handler is the same for every target inside the shell.
- The first key after a pointer press took 3.6 ms more than the second.
  That part is not attributed.

The handler dates from `d4e7e6763` (2026-10-09). Core 03 requires a newer
interaction to cancel an obsolete navigation; it does not require anything
when no navigation is pending.

**Recommended change, built in §2.20.** The session publishes only a change:
`publish` compares the next snapshot with the current one and does nothing
when they are equal, so `cancel()` on an idle session is silent and every
other caller gains the same rule. The shell's handlers stay as they are.
A check belongs in `WorkbookSessionNavigation.node.test.ts`, and one
browser check that a press and a key write nothing to the DOM when nothing
is pending. The press rule of §2.18 stays: any listener that sets state on
a press can still carry waiting work into it.

**Seen on the way, not traced further.**

- A real navigation change still re-renders the whole shell, because the
  shell is where the snapshot is read. That is rare.
- Each render of these small grids rewrites about 60 attributes with
  unchanged values.

### 2.20 The session publishes only a change

2026-12-23, on the maintainer's "Fix the publish". Nothing is committed.

**Change.** `WorkbookSessionNavigation.ts`.

- The session keeps its state in fields: attempt, outcome, readable, pins
  and trail. The snapshot is what subscribers last saw, and `publish` is
  the only place that replaces it. Before, methods wrote the snapshot
  directly and then published, so nothing could tell a change from a
  repeat.
- `publish` derives the next snapshot from the state and compares every
  field with the shown one. An equal snapshot is not published. The
  comparison runs over the snapshot's own fields, so a field added later is
  compared too.
- A list with the same items keeps its identity, so `remove` of an absent
  pin, `clear` of an empty session and a cancel while unreadable are
  silent.
- Every method keeps its meaning. `cancel` with a navigation pending or a
  message showing still publishes, because those change.

The shell's press and key handlers are unchanged. They still cancel on
every input, as Core 03 requires of a newer interaction; the cancel is now
silent when there is nothing to cancel.

**Effect on the check of §2.18.** The browser check that forces the preview
to commit inside a press relied on this render: with nothing rendering
inside an idle press, the preview no longer commits there, and the check's
own guard reported it. The check now opens the Columns menu first. The
press closes it, and the render that closes it commits the waiting preview.
So the lost click of §2.18 can no longer happen on an idle shell; it needs
a press that changes some state, and the press rule covers those.

**Tests.**

| Check | Where | Proof |
| --- | --- | --- |
| An idle `cancel`, `remove` of an absent pin and `clear` of an empty session publish nothing and keep the snapshot | `WorkbookSessionNavigation.node.test.ts`, row `web.workbook.regression.session_navigation` | Fails on the old session (`pub-red-unit-20261223b`) |
| A repeated duplicate pin publishes nothing; a cancel that ends an accepted navigation publishes once and a second cancel does not | same row | Fails on the old session (same run) |
| A press on the top bar and a key on a command write nothing to the document inside the event | `workbook-inspector-reading-position.spec.ts`, row `module.workbook.browser.entity_inspector_reading_position_preview` | Failed before: 80 writes inside the press (`pub-red-browser-20261223a`) |
| Start merge pressed as the preview commits inside a press that closes the Columns menu opens the merge form | same row | Fails with the press listener of §2.18 switched off (`pub-mut-press-20261223a`) |

`documentWritesInside` is a new helper beside the other press helpers. It
counts the writes between the first and the last listener of one event, so
work that arrives outside the event does not disturb it.

**Checks on the final files.**

| Command | Run | Result |
| --- | --- | --- |
| `make test-slice`, the unit row and the browser row | `pub-green-unit-20261223b`, `pub-green-browser-20261223b` | Pass |
| `make test-stress`, the browser row, 8 repetitions | `pub-stress-preview-20261223a` | Pass, 8 of 8 |
| `make test-slice OWNER=web.workbook` | `pub-unit-workbook-20261223a` | 353 passed |
| `make browser-e2e SUITE=functional` | `pub-functional-20261223a` | 463 passed, 1 failed (below) |
| `make browser-e2e SUITE=accessibility` | `pub-accessibility-20261223a` | 60 passed |
| `make browser-e2e SUITE=stateful` | `pub-stateful-20261223a` | 59 passed |
| `make browser-e2e SUITE=visual` | `pub-visual-20261223a` | 56 passed, no golden changed |
| `make format`, `make lint CHECK=types`, `CHECK=frontend`, `CHECK=frontend-boundary` | | Pass |

The suites were run because the render on every press and key also
refreshed whatever the shell's components read while rendering. With it
gone, a part of the workbook that leaned on it would show stale state, and
only the suites can find that. No `make check` or `make ci` was run.

**The functional failure.**
`module.timeline.browser.scalar_clipboard_departure` failed once
(`pub-functional-20261223a`). After a paste whose write the server rejects,
the test pressed Tab and expected the editor to stay; the editor had left.

- The test pressed Tab without waiting for the rejection. Its outcome
  depended on the rejection reaching the client before the key.
- Both orders are designed. A rejection that arrives first refuses Tab and
  keeps the draft. A Tab that arrives first leaves on admission, and the
  rejection then marks the cell.
- A forced-order probe on the changed client queued Tab in the turn that
  read the rejection (`clip-probe-new-20261223b`). The rejection was shown
  before the key was handled and the editor stayed. So the client does not
  need the old render to know of a rejection.
- The order in the failed run was not observed. From the above it was Tab
  first: keys are now handled a few milliseconds sooner, which narrows the
  margin the test leaned on.
- It is rare. The unchanged test passed alone and 8 of 8 under CPU load
  (`clip-stress-before-20261223a`), so no failing run stands behind the
  repair.
- Repair, in `timeline-scalar-clipboard.spec.ts`: the test waits for
  `Conflict` before it presses Tab. 6 of 6 under CPU load
  (`clip-stress-after-20261223a`).

The functional suite was not repeated after this repair in this step; it
passed in full in the next one (§2.21). Other tests that press a key right
after a response they do not wait for could meet the same rare order; none
failed in either pass.

**Not covered.**

- The cost of an input on a full grid was not measured, before or after.
- No key was typed in a cell editor under measurement.
- When this was written the shell still read the whole snapshot to derive
  one value, so a pin, a Return entry or a navigation message re-rendered
  the whole shell. §2.21 removes that read.
- Each render of the grid still rewrites its marks with unchanged values
  (§2.19).

### 2.21 The shell reads nothing from the navigation session

2026-12-23, on the maintainer's "Narrow the read", the answer to whether
the shell should read only the navigation outcome. Nothing is committed.

**Finding: the read had no purpose left.** The question assumed the shell
needs the outcome. It does not.

- Until 2026-10-09 the workbench hook computed a navigation's completion
  itself, during render, and told the session. It had to read the session
  for that.
- Commit `d4e7e6763` gave completion to the presentation owner, which
  reports it to the session. What stayed in the hook was a flag,
  `navigationReady`: the outcome is `succeeded` and the host still shows
  the destination.
- The flag had one reader, the attribute
  `data-navigation-presentation-ready` on the navigation status, and that
  attribute had one reader, the browser helper `selectSavedView`.
- The flag said nothing the outcome does not say. The presentation owner
  reports `succeeded` only while the host shows the destination, so the
  flag is true whenever `succeeded` first shows. The helper checks the
  selected view itself in its next step.
- After that moment the flag was unreliable. It was computed during a shell
  render from state that announces no change, so it was only as fresh as
  the last render. From source, not run: since §2.20 a press no longer
  renders the shell, so the flag stayed true after the press had cleared
  the state behind it.

So the read is removed, not narrowed, and the flag with it.

**Finding: the presentation was resumed by that render.** A destination
waits for the session to admit its navigation. Nothing told it so: the
hook resumes it after every render, and the shell rendered on every
session publish. With the read gone, a navigation that changes no host
state and sets no message stays at `admitted`. Opening the extension
workspace already shown is one, and the unit check uses it. Which other
navigations depended on the render was not determined. The presentation
now hears the session directly.

**Change.**

- `useWorkbookWorkbench.ts`: the hook no longer subscribes to the session
  and no longer returns `navigationReady`. It subscribes the presentation's
  `resume` to the session. The resume after each render stays: host state
  reaches the destination's checks as props.
- `WorkbookNavigationPresentation.ts`: `isCurrent` and the `completed`
  field behind it are removed. Nothing else read them.
- `WorkbookWorkbenchContext.tsx`: `navigationReady` leaves the workbench
  type.
- `WorkbookWorkPanel.tsx`: the navigation status no longer renders
  `data-navigation-presentation-ready`. It keeps the attempt and the
  outcome, which it reads from its own subscription.
- `e2e/support/workbook/savedViews.ts`: `selectSavedView` waits for the
  next attempt to reach `succeeded`. Its check of the selected view is
  unchanged.
- `navigation/README.md` states who subscribes to the session and why the
  presentation does.

The session's subscribers are now the components that show it: the Work
panel and the navigation status. A pin, a Return entry, a navigation
message and every step of a navigation render those and nothing else. The
shell still renders when host state changes, as it must.

**Tests.**

| Check | Where | Proof |
| --- | --- | --- |
| A pin does not render the workbench hook | `useWorkbookWorkbench.test.tsx`, row `web.workbook.regression.workbench_navigation_admission` | Failed before: 3 renders where 2 were expected (`nav-red-unit-20261223a`) |
| Opening the workspace already shown reaches `succeeded` on the session's admission alone | same row | Fails with the presentation's subscription switched off: the attempt stays at `admitted` (`nav-mut-unit-20261223b`) |

A first form of the second check proved nothing and was replaced. It
waited on a hand-off, and a hand-off sets its arrival message after
admission; that render resumed the presentation by accident, so the check
passed with the subscription switched off (`nav-mut-unit-20261223a`).

**Checks on the final files.**

| Command | Run | Result |
| --- | --- | --- |
| `make test-slice`, the five navigation unit rows | `nav-green-unit-20261223a`, `nav-green-unit-20261223b` | Pass |
| `make test-slice OWNER=web.workbook` | `nav-unit-workbook-20261223a` | 353 passed |
| `make browser-e2e SUITE=stateful` | `nav-stateful-20261223a` | 59 passed |
| `make browser-e2e SUITE=functional` | `nav-functional-20261223a` | 464 passed |
| `make browser-e2e SUITE=accessibility` | `nav-accessibility-20261223a` | 60 passed |
| `make browser-e2e SUITE=visual` | `nav-visual-20261223a` | 56 passed, no golden changed |
| `make format`, `make lint CHECK=types`, `CHECK=frontend`, `CHECK=frontend-boundary` | | Pass |

The suites were run for two reasons. The shell used to render on every
session publish, one of them right after each workbook opens, and a part
that leaned on that render would only show in the suites; the presentation
was one such part. And `selectSavedView`, which specs of every suite use,
waits on less than before. No `make check` or `make ci` was run.

The functional pass includes the Timeline paste test repaired in §2.20,
which had not been run in a whole suite since its repair.

**Not covered.**

- The hook still resumes the presentation after every render of the shell,
  to deliver host state. Resuming only when the host state it checks has
  changed would be narrower. Not built.
- The shell still renders on every change of the browsing registry, which
  the hook reads whole. Not assessed.
- The cost of a navigation on a full grid was not measured, before or
  after.

### 2.22 Findings of the bars work

WS-H, 2026-12-23, on the maintainer's "Start WS-H". Each number was measured
in the built application by the new browser row
`module.workbook.browser.bars_order_position_and_tone` or by a temporary
probe in it, since removed. Nothing is committed.

**What the bars did before.** Run `wsh-red-20261223a`, the new row against
the code as it stood, failed all four of its titles.

- Order. Timeline rendered its commands as view actions, Filters, Find,
  Clear contents, Inspect, Add row. Six commands had no icon: Return, the
  view selector, Sort, Group, Columns and Inspect value.
- Positions. At 1440 px `Filters` began at 653 px on Timeline and 733 px on
  Hosts, and `Find` at 980 px and 1060 px. The view group grew with its
  content: 495 px and 575 px at 1440 px, 335 px and 415 px at 1280 px,
  401 px at 1024 px and 395 px at 768 px, against 240, 240, 192 and 160 px
  in Design §7.1. A named view moved the view-actions control by 6.4 px.
- Incident bar. Lifecycle and presence were set in 14 px regular, the type
  of the buttons beside them, against `{typography.metadata}`.
- Browsing strip. Its controls sat 1.5 px above the centre of their band on
  every surface, and centred on Timeline after the window went from 1280 px
  to 1024 px and back. That is the second position of §2.8.

**The view bar had no owner of its order.** Each surface placed its own
controls: Timeline composed Find and Clear contents in its own region, and
the entity surfaces passed a ready-made Find element. `WorkbookViewBar` now
takes bindings (`find`, `onClearContents`) and is the one place that
decides order and allocation: a leading group, one flexible gap, a trailing
group. A surface cannot place a control any more.

**The first build overlapped at 1280 px.** With six icons added, the leading
group ended at 830 px and the trailing group began at 800 px on Timeline
(run `wsh-probe-20261223e`). Two causes, both mine:

- The Group picker was 144 px, not the 112 px I had set. The shared select
  style carries a 9rem minimum, which overrode the 7rem size.
- The rails kept gaps of 0.45rem from before the icons.

The picker now rests at 7rem and the rails use the spacing tokens
(`{spacing.xs}` between controls, `{spacing.sm}` between the rails). On
Timeline the flexible gap is 181 px at 1440 px and 21 px at 1280 px.

**The base band is full at 1280 px.** With 21 px to spare, a state label
that widens a leading control would push the leading group into the
trailing one. The Group picker is the one control that yields: it narrows
to no less than 3.5rem before the groups can meet. The row widens Filters by
60 px and finds the groups apart and the picker narrower; with the yield
switched off the same check fails (run `wsh-mut-valve-20261223g`).

**A flex basis is not a size.** My first yielding picker used a flex basis
of 7rem. In an inline-flex label a basis lets the label take the options'
own width where that is smaller, so on Decisions, whose Group options are
all short, the picker was about 70 px and `Columns` began at 654 px instead
of 696 px. The fresh captures showed it; the position check compared only
Timeline and Hosts and did not. The check now includes Decisions at 1440 px
and 1280 px (it fails with the basis form, run `wsh-mut-picker-20261223m`).

**The first refreshed goldens held an overlap under text spacing.** Reading
them, `workbook-query-empty-text-spacing` (1280 px with WCAG 1.4.12 text
spacing) showed `Columns` lying over the Group picker's arrow.

- Text spacing widens the bar's labels by about 97 px on Timeline. At
  1280 px the bar has 21 px to spare and the picker gives 56 px, which
  leaves about 20 px unmet.
- The Group control could be squeezed below its own content, so the
  shortfall showed as its picker sliding under the next control. The row
  measured `Group rows` ending at 673 px and `Columns` beginning at 638 px
  (run `wsh-spacing-red-20261223o`).
- Before this workstream the view name absorbed the pressure by truncating.
  The exact group size of §7.1 took that away.
- The accessibility row that checks the bar under text spacing runs at
  1440, 1024 and 768 px, so it never met the base band's least width.

**The leading group now gives way in a stated order, and nothing shrinks
below its content.**

- The Group control is three grid tracks: icon, label, and a picker track of
  `minmax(3.5rem, 7rem)`. Its preferred size has the picker at 7rem on
  every surface and its least size has it at 3.5rem. A set width could not
  say both: a width is also the least size, and with it the picker stopped
  yielding (run `wsh-spacing-green-20261223p`, which failed).
- The query controls give way first, down to that least size. The view
  group gives way next. Until 2026-12-23 it stopped at 10rem, the compact
  band's size; since the group has one size it stops at its own content
  (see "One size in every band" below).
- The row applies text spacing at 1440 px and 1280 px and finds every
  control of the bar ending before the next begins (run
  `wsh-spacing-green-20261223q`).

**This departs from §7.1 in one state.** With text spacing at widths near
1280 px the view group is narrower than the exact 15rem. Design's rules
cannot all hold there: the exact group, a label on every command of the base
band, and no control over another. I kept the last. A sentence for Design is
drafted here and is not in Design: "When the bar's content cannot fit with
the surface/view group at its size, the Group picker narrows first and the
group next; no control lies over another."

**How much of a view's name shows.** Design §7.1 makes the view group
exactly 15rem, 12rem and 10rem by band, and §6.2 sets the name in
`{typography.surface-title}`, about 9.5 px a character. Measured on Timeline
with a private view selected:

| Width | Group | Room for the name | About | Flexible gap |
| --- | --- | --- | --- | --- |
| 1440 px | 240 px | 112 px | 11 characters | 181 px |
| 1280 px | 240 px | 112 px | 11 characters | 21 px |
| 1024 px | 192 px | 84 px | 8 characters | 189 px |
| 768 px | 160 px | 56 px | 5 characters | 256 px |

- The `Modified` mark takes about 60 px more in the base band, which leaves
  about 52 px: the modified-view capture reads `bro…`.
- At 768 px the default label does not fit its own group: `Base surface`
  needs 114 px and has 99 px, so it reads `Base surf…`. The row asserts the
  label whole at 1440, 1280 and 1024 px only.
- Before this workstream the group grew to hold the name, which is what
  moved the controls after it.
- The narrow and compact bands have 189 px and 256 px of unused room beside
  a name cut to eight and five characters. The base band has none at
  1280 px.

**One size in every band, 2026-12-23.** The maintainer answered "Widen to
15rem" to the question whether Design's narrow and compact sizes should go
from 12rem and 10rem to the base band's 15rem.

- **Design.** Version 0.11.1 replaces
  `layout.viewBarSavedViewBaseMinInlineSize`,
  `layout.viewBarSavedViewNarrowMinInlineSize` and
  `layout.viewBarSavedViewCompactMinInlineSize` with the one token
  `layout.viewBarSavedViewInlineSize` of 15rem, and §7.1 names it for base,
  narrow and compact desktop. The record is Appendix J, "View-bar group
  size". I chose one token over three equal values: three names for one
  number would keep a choice by band in the code that no longer exists.
- **Contract and code.** `contracts/design/tokens.v1.json` carries the one
  variable and the generated token module follows through `make generate`.
  The three old names have no alias. `WorkbookViewBar` sizes the group from
  the one variable; its branch by band is gone.
- **The floor of the yield.** Retiring the compact token removed the size
  the group yielded to. With no floor of its own the group did not yield at
  all when the view had a long name: the name's full width counted as the
  group's least content (run `w15-bars-20261223t`, text spacing at 1280 px:
  `Columns` ends at 774.4 and `Clear contents` begins at 752.6). The
  selector's frame already kept a 6.5rem floor for the name. That floor is
  now also the frame's own size, from which it grows, so the least size of
  the group's content is the same whatever the view is named, and the bar
  states no second number (run `w15-bars-20261223u`, passing). The track
  layout below replaced this device the same day.
- **The row.** It asserts the one size at 1440, 1280, 1024 and 768 px, the
  default label whole at all four, and every control apart from the next at
  1024 and 768 px too, with a long name and under text spacing. Against the
  code before (run `w15-size-red-20261223s`) it failed on 192 px and 160 px
  for the expected 240 px and on the default label, which needed 114 px and
  had 99.
- **Result, read from the refreshed captures.** At 1024 px a name shows
  eleven characters (`Workbook vi…`) and at 768 px twelve (`Workbook
  vie…`), where it showed six and three. I had estimated thirteen. From
  the earlier measurements about 141 px and 176 px of the bar stay unused
  on Timeline at those widths.
- **A race in the row's own incident-bar title, found by the red run.**
  Commands is disabled until the surface is readable, and the title compared
  its paint with Work's before that, once. It now waits for Commands to be
  enabled.
- **Not covered at that point.** A modified view under text spacing at
  1280 px, which the next block runs and repairs.

**What gives way inside the group, 2026-12-23.** Two maintainer answers:
"Run and fix it", then "Give the name room in that state".

- **The overlap, run.** The row gained a modified view at normal and text
  spacing, with the `Modified` mark among the parts that must stay apart.
  At 1280 px under text spacing `Columns` ended at 754.3 and `Clear
  contents` began at 752.6, 1.7 px over (run `mod-red-20261223x`). I had
  estimated about 20 px.
- **Cause.** The mark was fixed content of the group, so the group's least
  size included it and the group could give way no further.
- **The group is one row of grid tracks.** The selector's track is the
  only flexible one. The mark and a status message have tracks of their own
  that hold their width while the group has it and are cut after the
  selector has given all it can. The actions control is never cut. The
  group's least size follows from the tracks, so the device of the previous
  block (the frame's own size as its floor) is gone (run
  `mod-green-20261223y`, passing; unit slice 353, saved-view slice 27 and
  the visual suite 56 passed with no golden changed, runs
  `mod-*-20261223aa`).
- **What that state then showed.** A probe capture (run
  `mod-probe-20261223z`) read `private ▾ Modif… ···`: the name had 0 px.
  The selector's 6.5rem floor was used up by the icon, the scope label and
  the chevron once text spacing widened them. The name was at that same
  floor before the track layout.
- **The name keeps room for four characters.** The trigger's label, which is
  the name and the scope label, has that room as its least size and grows
  from nothing; inside it the name takes what the scope label leaves, and
  once the name is down to its room the scope label gives way. The
  selector's track takes its least size from its content, so the 6.5rem
  number is gone and `4ch` in `SavedViewBrowser.tsx` is the one number.
- **The order, from first to give way to last.** The Group picker (the
  bar's rule), the name down to four characters, the scope label, the
  `Modified` mark or a status message. Never the actions control.
- **Why four.** It is 48 px in the surface title's font. A modified private
  view's name has about 52 px at rest at normal spacing, so four characters is
  the largest whole number that changes nothing there. A larger room cuts
  the scope label at rest.
- **The scope label may give way.** Design requires it on the popover's
  candidates, not in the trigger, and no test reads it there. The control's
  description keeps the scope for assistive technology.
- **The row.** It asserts the name's room against four characters measured
  in the name's own font. Before the change it failed under text spacing
  with 28 px at 1440 px and 0 px at 1280 px for the 48 px needed (run
  `name-red-20261223ab`); after it passes (run `name-green-20261223ac`).
- **Measured after** (probe run `name-probe-20261223ad`, modified private
  view, text spacing):

  | Width | Group | Name | Scope label | `Modified` mark | Reads |
  | --- | --- | --- | --- | --- | --- |
  | 1440 px | 240 px | 48 px | 29 of 48 px | 66 of 66 px | `La… pr… ▾ Modified ···` |
  | 1280 px | 200.6 px | 48 px | 0 of 48 px | 59 of 66 px | `La… ▾ Modifi… ···` |

  At normal spacing both widths read `Lat… private ▾ Modified ···`, as
  before.
- **Not covered.** Under text spacing four characters' room shows two
  letters and the ellipsis. A status message beside the base surface under
  the same pressure was not run; it sits in a track like the mark's. Design
  does not state the order. A sentence is drafted here and is not in
  Design: "Inside the surface/view group the view's name keeps room for four
  characters. When the group is short of room the scope label gives way
  first and the Modified mark next; the actions control is never cut."

**Choices taken inside the adopted text.**

- `More views`, and `Surfaces` at narrow widths, are quiet controls, on
  §7.1's "Routine actions use quiet controls". They were bordered secondary
  buttons beside muted surface tabs.
- The `View:` prefix is gone; the `saved_view` icon marks the group in the
  base band and the control keeps its accessible name.
- Glyphs for the six new registry rows: `sort` two opposed arrows, `group`
  a list tree, `columns` three columns, `return` a corner arrow,
  `saved_view` a bookmark, `inspect_value` a scanned text frame. No two
  rows of the view bar share one.
- Clear contents comes before Find, as §8.3 orders them; it came after.
- The Return control carries its icon wherever it renders, which includes
  the bar of Network Analysis.
- The saved-view panel's title for no saved view is `Base surface`, the
  same words as the selector.

**The browsing strip has one box.** The strip stays a `fieldset`, because
the lint requires that element for a group, but it is now an unstyled
wrapper. Its controls are laid out in a plain block inside it, whose height
does not depend on how the browser stretches a `fieldset`. The row finds the
controls within 0.5 px of the band's centre on four surfaces at 1280 px, at
1024 px and back at 1280 px.

**An accessibility row failed once on a race in its test.** In the suite,
`a11y.grid-autosave correction actions remain visible at a virtualized
bottom edge` timed out waiting for its last row's cell (run
`wsh-accessibility-20261223h`). The test sorts by a column header and then
scans the grid for the last-created row, and the shared `sortByHeader`
helper returns at the click. The trace shows the sorted rows arriving
108 ms after the click, as the scan was looking: it found the row where the
default order had it, and the sort then moved the row out of the rendered
range. With the sorted rows held back 600 ms the test fails without a wait
(run `wsh-a11y-edge-red-20261223j`) and passes with one (run
`wsh-a11y-edge-green-20261223k`). The test now waits for the accepted sort,
as other specs do. It is not an effect of this workstream; the 25 other
callers of the helper were not examined.

**A correction to §12.8.** The one failed comparison recorded there as an
antialiasing difference was the browsing strip's second position. The
paragraph is rewritten.

### 2.23 Findings of the wording work

WS-I, 2026-12-24, on the maintainer's "Start WS-I". Nothing is committed.

**The strings of step I-1.** The plan says to agree replacements with the
maintainer and then apply them. The proposals went to the maintainer in a
progress note and were applied before an answer, to keep the workstream to
one golden refresh for the strip's sentence, which 82 captures show. Each is
one line of source with one unit assertion, and a change of wording touches
no other test. The maintainer answered "Accept the strings" on 2026-12-24,
so the strings of this table are agreed as they stand.

| Where | Before | Now |
| --- | --- | --- |
| Browsing strip, all rows shown | `66 records loaded; end of current results.` | `66 rows.` |
| Browsing strip, more to load | `40 records loaded; more available.` | `40 rows shown. More available.` |
| Browsing strip, rows beyond the checkpoint limit | `40 records loaded; refresh required.` | `40 rows shown. Refresh to see the rest.` |
| Browsing strip, nothing accepted | (no count) | `No rows shown.` |
| Browsing strip, a read in flight | `40 records loaded. Loading more records…` | `40 rows shown. Loading more rows…`, and `Loading rows…`, `Loading earlier rows…`, `Refreshing rows…`, `Retrying…` |
| Saved-view recovery | `Open confirmed saved view` | `Open saved view` |
| Work panel | `Use Notes, Task Requests, Decisions, or saved views for durable investigative intent.` | `To keep something beyond this session, use Notes, Task Requests, Decisions or a saved view.` |
| Commands, one page | `9 commands. Page 1 of 1.` | `9 commands.` |
| Filters, a new filter before input | the requirement as a red error | the same sentence as a neutral hint |

**101 assertions read the strip's sentence.** 80 browser assertions in 14
specs and 21 unit assertions matched the sentence, most of them as the wait
for a read to settle. A wording change would have rewritten all of them, so
the sentence was fixed in practice. `workbookBrowsingStatus` now derives the
facts and the sentence together, and the status element carries the facts
as attributes: `data-browsing-rows`, `data-browsing-continuation` (`more`,
`refresh`, `end`) and `data-browsing-pending`. Tests read the facts; one
unit title asserts every sentence once.

- A continuation is stated only while no read is in flight. An expectation
  of `{rows, continuation}` therefore waits for settlement, as the sentence
  assertions did. My first model stated the continuation during a read too,
  which would have let those assertions pass early.
- The browser helper reads all expected facts in one selector, so they come
  from one state of the strip.
- A status with no accepted rows has no rows attribute, so the element has
  a marker of its own, `data-browsing-status`. The stateful suite found the
  two assertions my rewrite had missed (`Retrying records…` in
  `workbook-query.recovery.spec.ts`); they now expect the pending fact.

**Filters needed one notion of "entered".** The first build marked a draft
as an error only after the analyst edited its operand in this opening of
the form. The unit row `grid_controls_component` failed on it: a stored
filter whose value is no longer valid, opened for editing, must be an error
at once, because the analyst entered that value earlier. The hook
`useFilterDraftFeedback` now takes a session: a key that changes when the
form opens, closes or turns to another filter, and whether the draft it
starts with holds a value entered before. A new filter starts as a hint, a
stored filter as an error, and choosing another field or operator starts
over. Apply stays disabled while the draft is invalid, so "submitted" does
not occur for these forms. The candidate query form uses the same hook.

**Commands.** Paging and the page position render only past one page. A
second unit test, in the declared-panel list, walked the pages by finding
`Next commands` and failed with one page; it now ends when the control is
absent.

**One list timestamp.** `apps/web/src/shared/listTimestamp.tsx` holds the
form, `2026-12-23 14:05:09 UTC`, with the complete value as the element's
`datetime` and tooltip. Five local formatters are removed
(`formatNullableDateTime`, `formatHistoryTimestamp`, `releaseTime`,
`lastChange`, `exportTime`).

- The directory showed the stored value, microseconds included.
- Reporting and the Report builder showed browser-local time (`Jan 1, 2025,
  12:00 AM`) and now show UTC, like every other time in the product.
- The two audit tables showed the stored value with nanoseconds. They were
  not in the plan's list; they are lists under the same rule. Their details
  gained an `Occurred` entry with the complete value.
- History showed fractional seconds. Design requires History to show
  "absolute UTC date/time with numeric offset", and my first build dropped
  the `+00:00`. I found that while writing this record, before reporting
  the step: the module has a second form, `utc_offset`, used by History
  alone (`2026-09-26 12:00:00 UTC +00:00`). The exact committed timestamp
  stays in the event's details.

**Editor names.** A Timeline cell editor was named `<label> <record
UUID>`, or `<label> draft row`. `timelineCellEditorName` names it `<label>,
<saved synopsis>` (whitespace collapsed, at most 80 characters), `<label>,
Timeline row` when the synopsis is blank, and `<label>, new row` for the
creation row. The grid accessibility row now also checks that no accessible
name inside the grid holds a UUID.

**Directory and dock.** The directory title is a ghost button that opens
its incident, at least 24 px high; `Open` stays. Reading the captures showed
the title's text 1 px right of the lines above and below it, because the
control's border was not counted in its inset; corrected. The dock in the
1024 to 1279 px band takes `{layout.inspectorMaxWidth}` from the token, and
the second number, `inspectorOverlayWidthCssPx` (560), is removed from the
layout metrics: 460.8 px at 1024 px, where it was 560.

**Step I-7, assessed and still open.** The Decisions inspector shows
`Owner` as the stored member identifier because the row carries no label
for it and the inspector has no member directory to read. A name there
needs the server to project a label for user-reference fields, which is a
contract change and not part of this workstream. The unmarked read-only
timestamps of twelve other views were not assessed.

**Left as they are.**

- About 120 other lines of interface text use "confirmed" or
  "unconfirmed": 59 in the application shell, 40 in the workbook, 21
  elsewhere. Most are recovery messages that tell the analyst whether a
  request reached the server (`The save is not confirmed.`, `Admission is
  unconfirmed.`). Design §12.8 names "confirmed" as a lifecycle term, so
  these stand against the rule as worded. They are outside the list of §7.9
  and need agreed wording of their own, or a narrower rule; neither is
  decided.
- Sentences of the same kind beside the ones changed: `Page 1: 100
  candidates; more available`, `Loaded 3 incidents; more available.`,
  `Saved; refresh required`, and the strip's `Read failed. Retry or
  refresh.` and `Query changes are unapplied.`
- Raw timestamps outside lists of records: the binding rows of the
  deployment users panel and `Current verification` in the reference-pack
  panel.

### 2.24 Findings of the review-tooling work

WS-J, 2026-12-24, on the maintainer's "Start WS-J". Nothing is committed.

**One sentence of the adopted text had no field (decided 2026-12-24).**
As adopted on 2026-12-21, TH-HARNESS-REQ-417 said "Observations report
whether writes are held, how many responses are withheld and whether the
pointer rests on a target", and that after the bound "the next observation
reports the expiry". The same unit, IF-14, fixed the observation context as
an exact list that gained `pointer` and `writes_held` only, and left the
observations component at v1. Nothing could carry a count or an expiry. The
gap was drafted here: IF-14 is this tracker's text.

Two ways to close it were put to the maintainer: narrow the sentence, or add
`responses_withheld` and `hold_expired` to the context. The maintainer
answered "Narrow the sentence".

- **Specification.** The paragraph now reads "…holds at most 64 responses
  for at most 120 seconds, after which it delivers them; a capture taken
  afterwards reports `writes_held` false", and "Observations report whether
  writes are held and whether the pointer rests on a target". The record is
  the "Narrow the sentence" paragraph of Appendix J §J.1 and the ledger row
  "Review hold reporting".
- **Left as adopted.** TH-HARNESS-AC-230 still says "the expired hold
  delivers and is reported". The narrowed sentence defines that report, so
  the row stays true; the answer did not name it and it is not edited.
- **Code.** The hold keeps no expiry flag. Only assertions read it. Its
  count stays: the 64-response bound reads it and the tests wait on it.
- **Why narrow.** The count cannot say that the write under review is in
  flight, because the application reads rows with `POST` queries and the
  hold withholds those too. The pending cell in the capture is the evidence,
  and `writes_held` says whether the hold was in force when the image was
  taken.

Checks after the change (2026-12-24): `make generate`; the lifecycle,
artifacts and contract rows passed (`wsj-green-20261224e`); the two seeded
failures on the changed lines, no bound and no timer, each failed its check
(`wsj-red-no-cap-context-false-20261224e`, `wsj-red-no-timer-20261224e`);
`make source-check` for generated and schema, `make lint CHECK=scripts` and
`make lint-markdown` passed. The other six review rows and the seeded
review were not repeated: the change removes one field that no product path
read.

**Readings taken from the adopted text.** Each is built and checked. Draft
sentences for REQ-417, not in the specification:

| Reading | Basis | Draft sentence |
| --- | --- | --- |
| `parked` is the viewport origin. A click, a resize and a navigation leave the pointer there. | TH-HARNESS-REQ-255 uses "parked" for the viewport origin, and the context has only `hovering` and `parked`. | "Every pointer action other than `hover`, a `resize` and a main-frame navigation leave the pointer at the viewport origin." |
| `hover` accepts a disabled control. | The row says "after Playwright actionability checks", and those do not require an enabled target for a hover. | "The target of `hover` may be disabled." |
| The 65th withheld response ends the hold. | "never … drops or reorders" and "at most 64 responses" hold together only this way. | "A response that would exceed the bound ends the hold; it is delivered after the responses already withheld." |
| The adapter's own navigation and `authenticate` deliver before they act. | "never … drops". The page that asked is still there to receive them. | "`navigate` and `authenticate` end a hold before they act." |

This changes one behaviour of v4: a capture taken after a click no longer
shows hover paint on the clicked control. Before, the pointer stayed on it.

**What a hold reaches.** Measured or read from the code:

- A change of route inside the application ends a hold and parks the
  pointer. Playwright raises its navigation event for a same-document
  navigation, and the adapter's document generation already counted those.
  A cell edit changes no route.
- The application's view queries are `POST` requests, so a hold withholds
  them. Rows must be on screen before the hold starts.
- A response to another origin and every `GET`, `HEAD` and `OPTIONS` response
  arrive at once. From the rule, not run: messages on an open stream or
  socket are not responses, so a hold does not delay them.

**How the hold works.** `write-hold.mjs` owns it. Chromium pauses each
response of the page at the response stage, in a session that belongs to
the hold, and the hold continues that same response on release. No request
is issued again and no response is rebuilt. A probe outside the harness
showed that Chromium delivers a paused response by itself when pausing is
switched off or the session detaches, so a response that arrives during
release cannot be lost.

**Found on the way.**

- The readiness guide said action requests use v3 with `zoom` of 100 or 125,
  and named a "v3 request" for the diagnostic snapshot. It now states the v5
  contract (step J-3).
- One seeded failure survived its first pass: without the line that ends a
  hold when the context is replaced, the check still passed, because the
  next page load ended the hold. The check now reads the hold before any
  page loads.
- The schema and generated-artifact checks failed once, on a render index
  made before the last source edit. `make generate` cured it.

### 2.25 Final rendered review

Steps K-1 and K-2, 2026-12-24, on the working tree at `bdba8f636` with every
workstream's changes uncommitted, after step G-4.

**Session.** Seeded review at interface v5, default review profile, editor
account for the workbook, 1440×900 with Timeline and Hosts repeated at
1024×720 and 768×640. Session locator
`.cartulary/test-results/20261224T083805Z-p2414112/ui-review/session.json`,
closed with cleanup complete. No failed request. The images and observations
expired with the session; the measurements below were read from them first.

**The eight findings against §2.6.**

| Finding | Result | Measured on the changed build | What remains |
| --- | --- | --- | --- |
| 1. The cursor waits for the server | Resolved | With write responses withheld: on Timeline, Tab moved focus from row 1's Analyst editor to its MITRE cell at once, the departed cell read `Pending Analyst Mira Chen held`, and no `PATCH` was recorded; on release, `PATCH` 200 and the marker went. On Hosts, Enter moved focus to row 2's Display Name with row 1 pending, and the same on release. | Latency was not measured; D-13 set no timed criterion. |
| 2. Controls do not react to the pointer | Resolved | 30 controls hovered on the directory, Timeline, the account menu, Network Analysis, the Report builder and administration. Primary `#FACC15` to `#FDE047`; secondary `rgb(22, 26, 32)` to `rgb(28, 34, 43)`; quiet buttons, tabs and menu items from no fill to `rgb(28, 34, 43)` with primary ink; destructive from no fill to `rgb(22, 26, 32)`. | The Report builder's slide thumbnail has no hover state. The pressed state was not captured: the review interface has no held press, and the component-state row covers it. |
| 3. Add row shows no result | Resolved | Hosts, three rows: the new row's top is the third row's bottom edge (209 px), its first input has the active ring, each writable column shows its label as placeholder, and the row-number cell shows `+`. Timeline, 66 rows: the new row is held at the grid's lower edge with the ring on Date Entered. | Nothing. |
| 4. Inspector editing is a form per field | Partly resolved | Copy and Edit are 28×28 px icons in a 60 px column. Edit puts the control where the value was and moves no row (0 px on three watched actions). `Unsaved change` is absent before typing. Enter saved with one `PATCH`. | The two open items of §2.14: a typed character brings `Unfinished work` in above Details (114 px) and the unsaved-change box into the row, 273 px in all for the rows below; after the save the change notice keeps them 173 px lower until it is dismissed. The compact control is 110 px wide and wrapped `Mira Chen reviewed`. |
| 5. The grid looks uneven | Resolved | Row numbers and cell text share one centre at both densities (ink centre 10.5 of 24 px on Timeline, 15.5 of 32 px on Hosts). The text is pixel-identical before and during edit on both surfaces. Column boundaries are `#3B4352` and row boundaries `#2B313C` on a `#111318` body. A clipped Timeline cell ends in an ellipsis. Every Hosts cell at rest is one colour. | The one pattern left marks the selected range, which includes the single cell a move lands on. |
| 6. The bars have flat hierarchy and shifting positions | Resolved for order, position, labels and icons | The table below. `Base surface` is in the selector's quiet ink. Work, Recovery and Commands share one paint, and lifecycle and presence are metadata type. | At 1024 px Timeline's trailing actions are icons and Hosts' keep labels, so Find, Inspect and Add row differ in position at that band; Design's narrow row allows it. At rest the incident bar's two statuses (12 px medium) and three buttons (13 px semibold) still read alike. |
| 7. Wording reads as system state | Resolved for the listed strings | The strip reads `66 rows.`; Commands reads `14 commands.` with no paging control; the Filters form opens with a hint in secondary ink and a disabled Apply; directory timestamps read `2026-12-24 08:38:24 UTC`; a Timeline cell editor is named `Analyst, Service account authenticated outside its scheduled collection window.` | The `confirmed` strings of §12.12; a generic grid's editor name and the administration wording, in the [other surfaces findings](other-surfaces-review-findings-tracker.md). |
| 8. Smaller confirmed items | Resolved | A row checkbox renders dark. More views group headings are in secondary ink. The directory title is a button; Enter on it opened the incident; `Open` is 71×28 px. At 1024 px the dock is 461 px wide and leaves three data columns. | The Soft wrap checkbox was not opened in this session. |

**View-bar controls on the changed build,** inline start in CSS px, as in
§2.6.

| Control | 1440 Timeline | 1440 Hosts | 1024 Timeline | 1024 Hosts | 768 Timeline | 768 Hosts |
| --- | ---: | ---: | ---: | ---: | ---: | ---: |
| Return | 8 | 8 | not in bar | not in bar | not in bar | not in bar |
| Saved-view selector | 120 | 120 | 8 | 8 | 8 | 8 |
| Selector width | 206 | 206 | 206 | 206 | 210 | 210 |
| Saved view actions | 332 | 332 | 220 | 220 | 220 | 220 |
| Sort | 364 | 364 | 252 | 252 | in Query | in Query |
| Filters | 432 | 432 | 320 | 320 | in Query | in Query |
| Group | 580 | 580 | 468 | 468 | in Query | in Query |
| Query | none | none | none | none | 252 | 252 |
| Columns | 696 | 696 | in View options | in View options | in View options | in View options |
| View options | none | none | 584 | 584 | 326 | 326 |
| Clear contents | 973 | none | 835, icon | none | 612, icon | none |
| Find | 1050 | 1050 | 873 | 763 | 650, icon | 650, icon |
| Inspect value | 1121 | 1121 | not in bar | not in bar | not in bar | not in bar |
| Inspect | 1250 | 1250 | 944, icon | 834 | 688, icon | 688, icon |
| Add row | 1340 | 1340 | 982, icon | 924 | 726, icon | 726, icon |

Every shared control of the leading group holds one position on both surfaces
at each width; in §2.6 they differed by 80, 70 and 41 px. The selector with its
actions control is 240 px at every width. In the incident bar Work, Recovery
and Commands sit at 950, 1010 and 1121 px on both surfaces at 1440 px.

**Other surfaces (K-2).** Network Analysis, the Report builder and deployment
administration were walked once, the last as the admin account. Their controls
take the layer's hover paint. Sixteen findings, and three workbook items seen
on the way, are in the
[other surfaces findings](other-surfaces-review-findings-tracker.md). One is a
defect an analyst will meet: on Network Analysis `More views` opens but is not
drawn, because that surface's own status strip clips it. It is in the code at
`bdba8f636` and is not from this effort. It was fixed afterwards, with the
Report builder's wrapped footer (§7 of that tracker).

**Limits.** No forced-colours or right-to-left rendering. One density per
surface as seeded. The pressed state and the Soft wrap checkbox were not
captured.

## 3. Gap register

Each gap states its class. A **confirmed defect** contradicts adopted text. An
**adopted decision** is behaviour the adopted text requires. A **contract
gap** is behaviour the adopted text leaves open. A **structural weakness** is
a code shape that produces defects. A **design opportunity** contradicts
nothing.

### G-1. Leaving a cell editor waits for the server

| Field | Content |
| --- | --- |
| Finding | Review finding 1. Adopted decision with a structural cost. Rendered: after Enter, focus stayed in the old editor until the write returned. |
| Remediation | Gate departure on local validation and queue admission, not on the server's outcome. On admission the editor closes, the destination opens at once and the departed cell shows its local value as pending (G-2). A refusal at admission (local validation, queue overflow, suspended authority, a record held by an explicit patch) keeps the editor and its exact draft, as today. A rejection that arrives later is shown on the cell and moves no focus (D-2). The rule is implemented once, in the grid adapter's departure policy; the three surface commit adapters return admission. |
| Area | Specification (Core 03, Core 04, Design), implementation and tests. |
| Rationale | An admitted grid write already outlives its editor: REQ-03-099 lets a sheet or saved-view switch detach presentation while the write completes, and forbids reopening the old editor when it does. Cell navigation is the one case that holds the editor, so the client keeps two lifetimes for one write. The wait charges every commit a round trip. On the generic and entity path a transport failure never settles the editor, so the analyst cannot leave the cell during an outage, although REQ-03-099 requires the queue to survive one. |
| Long-term benefit | One lifetime for an admitted write, whatever the analyst does next. Capture speed no longer depends on latency. The adapter loses the pending-destination machinery (abort controllers, tentative gestures, suspended scrolling). A new surface gets correct departure by supplying an admission function. |
| Compatibility and migration | Client only. No API, wire, schema or stored-state change. Analysts see focus move at once. The tests in §2.4 are rewritten to the new rule. Queue order, coalescing, the 64-unit capacity and the dependent-write rule of Core 03 §4 are unchanged. |
| Risk if unresolved | Entry stays slower than a spreadsheet on every commit and stalls on a slow or failed connection. The two lifetimes keep producing ordering defects of the kind the gate tests exist to pin. |
| Validation | Browser rows on Timeline and Hosts hold the write's response: Enter, Tab and a click on another cell each move focus before the response is released; the departed cell carries the pending marker and `aria-busy`; release clears them. A unit row gives the adapter a completion that never settles and the destination still receives focus. A held response followed by a rejection leaves focus where the analyst is and marks the cell (G-2). An aborted request on Hosts does not hold the editor. A refusal at admission opens no destination. `git grep -n "after acceptance\|acceptance gate\|awaits acceptance\|Pending acceptance" docs/spec docs/design.md` finds no line about cell departure. AC-043's timed predicates stay within budget. |

### G-2. A queued or rejected write is not marked on its cell

| Field | Content |
| --- | --- |
| Finding | Found while checking finding 1. Confirmed defect against Design §8.2 row 3, which requires a "Pending marker and accessible pending label" whenever a "Local edit or queued mutation exists". Source: no surface passes a pending cell state once the editor is closed. |
| Remediation | Derive each cell's `pending`, `invalid` and `conflicted` state from the owner of the queued work, keyed by `view_schema_id`, `record_id` and `field_key`, and pass it through the adapter's existing cell-state port on every surface. A rejected write keeps its exact draft with the existing detached-draft owner (`WorkbookGridDraftStore`, shown by `WorkbookParkedGridDrafts`), is announced once, and is reachable from the status strip and Recovery. Timeline's row-level pending hatch is retired. A row whose create is in flight carries one marker in its gutter. |
| Area | Implementation and tests; one Design clarification (unit IF-3). |
| Rationale | The state belongs to the write, not to a mounted editor. Today it is visible only while the editor that produced it happens to be open, which is why it disappears after a sheet switch, a paste or a fill. G-1 makes the departed cell the normal place for this state, so it has to be correct first. |
| Long-term benefit | One projection from the queue to the grid serves every surface and every way of producing a write (editor, paste, fill, inspector). Rejections stay findable without relying on a transient message, which Design §8.3A already requires. |
| Compatibility and migration | Client only. Timeline rows lose the row hatch and gain cell markers. Whether Timeline's `editorDraftRegistry` moves onto the shared draft owner is settled in WS-F step F-1. |
| Risk if unresolved | With G-1 in place, a rejected edit in a cell the analyst has left would be easy to miss. Without G-1 the present defect remains: queued values look saved. |
| Validation | A conformance row per surface: for a queued write with no editor mounted, the cell exposes the pending class, marker and `aria-busy`; acceptance clears them; a rejection sets the invalid or conflicted state with its message and exact draft. A browser row: a paste of several cells marks each target until accepted. `git grep -n "cartulary-grid-row-is-pending"` returns nothing. |

### G-3. Pointer states have no owner

| Field | Content |
| --- | --- |
| Finding | Review finding 2. Contract gap in Design §12.1 to §12.3 and a structural weakness in source. Source: no transition, no pressed state, hover on quiet commands only. |
| Remediation | **Specification:** add hover and pressed rows for every interactive family to §12.2, add a tab family to §12.1, name the transitioned properties, and add the missing component tokens (hover and pressed values for primary, secondary, quiet and danger buttons, tabs and menu items). **Implementation:** one control layer. Button, icon button, tab and menu item components set a tone attribute, and one stylesheet owns every state rule, written against token variables with `{motion.duration-fast}`, `{motion.easing-standard}` and the reduced-motion cap. A semantic icon map is the only importer of the icon package. Every interactive control in the workbook, the application shell, Network Analysis and Report builder moves onto it (D-6). **Guard:** a boundary rule rejects state styling on a native control outside the layer. |
| Area | Specification (Design and both typed projections), implementation, tests and verification tooling. |
| Rationale | A pointer state cannot be written in an inline style object. The current workaround, a variable that most style objects ignore, fails silently for each new control. The cause is that state has no single owner, and the three parallel control systems show the cost: the two that own a stylesheet have hover, and the workbook does not. |
| Long-term benefit | A new control gets rest, hover, pressed, focus, disabled and loading states by choosing a tone. A token change reaches every control. Design §12.2 becomes testable on real pointer input. |
| Compatibility and migration | No behaviour change. Rest-state pixels are intended to be unchanged, so the visual suite should pass without a golden change for this gap, which makes it a regression check on the conversion. Retired together with the conversion: `workbookCommandStateStyles` and its variables, `buttonStyleByTone`, every parallel style definition in §2.3, the `.network-flow-button` and `.rb-button` class families with `NetworkFlowButton`, `NetworkFlowIconButton` and `ToolButton`, and direct `lucide-react` imports. |
| Risk if unresolved | The interface keeps reading as unresponsive, and each new control repeats the choice between three systems. The Design motion contract stays unmet. |
| Validation | A component-state row under `web.design` drives real pointer hover and press on each family and tone: the computed background or foreground equals the §12.2 token value, disabled and loading do not change, the transition duration equals `duration-fast`, and under reduced motion it is at most `duration-reduced-max`. `git grep` finds no definition of the retired names and no `lucide-react` import outside the icon map. The boundary rule fails on a seeded inline state style. `git grep -n "ct-motion" -- apps/web/src packages` finds the control stylesheet. A rendered review with the hover action (G-11) shows every button, tab and menu item changing on hover and on press. |

### G-4. Add row has no visible result

| Field | Content |
| --- | --- |
| Finding | Review finding 3. Rendered: the only change is a caret in a borderless input in a hatched strip, about 750 px from the button; on Hosts the strip sits 600 px below the last of three rows. Confirmed defect against Design §8.2 row 4 (an active cell has a "Visible focus outline") and §3.9 (the insertion cell "MUST show the shared focus ring when focused"). Placement is a contract gap. |
| Remediation | The adapter places the draft row directly after the last loaded row while the rows do not fill the grid, and keeps it at the bottom edge once they do. A draft cell whose control has focus shows the active-cell ring inside the cell. Every writable draft cell shows its column label as a placeholder. The row's top boundary is drawn on its cells. The hatch is removed (G-7). |
| Area | Implementation and tests; Design §8.3 and §3.9 state the placement and focus rule (unit IF-7). Core 03 §14.9 already says the draft "remains after loaded committed rows". |
| Rationale | The row is positioned by a vendor default the adapter never chose. The primary action on the surface should land where the analyst is looking, and its result should be identifiable without the caret. |
| Long-term benefit | One placement rule, owned by the adapter, for every surface that creates rows. The draft row uses the same focus and input treatment as every other cell, so it needs no styling of its own. |
| Compatibility and migration | Client only. Draft identity, creation rules and keyboard participation are unchanged. Grid goldens that show a draft row change. |
| Risk if unresolved | Analysts miss that Add row worked, the most basic capture action. |
| Validation | A geometry row: with three rows in a grid that fits twenty, the draft row's top edge equals the last row's bottom edge within 1 CSS px; with more rows than fit, the draft row is at the viewport's bottom edge. The draft control keeps focus and caret while the row count crosses that threshold. After Add row the focus ring lies wholly inside the visible cell, and each writable draft cell exposes its label as placeholder. A rendered capture identifies the new row without the caret. |

### G-5. Inspector field editing is a form per field

| Field | Content |
| --- | --- |
| Finding | Review finding 4. Adopted decision (explicit submission, the `Unsaved change` label, text field actions) combined with implementation choices (a three-row textarea for Timeline text, an editor inserted as a full-width row). Rendered: the fields below jump about 185 px, and hostnames wrap to three lines beside the action column. |
| Remediation | Keep explicit submission and the retained-draft lifetime of Core 03 §2.3A. Change the gesture and the presentation (D-3 form A). The editor takes the value's place in its row. A compact property row uses the editor the grid uses for that field, where Enter submits and Shift+Enter inserts a line break; a narrative row keeps native Enter and submits with Ctrl/Cmd+Enter. `Unsaved change` appears only when the draft differs from the saved value. Copy and Edit become icon buttons with accessible names (D-4). The editor chooser loses its form branch for Timeline text. |
| Area | Specification (Core 03 §2.3A; Design §12.4, §12.5, §12.7 and §3.11), implementation and tests. |
| Rationale | What protects the analyst in §2.3A is that nothing is sent without a deliberate gesture and no draft is lost on navigation. Enter in a one-line field is a deliberate gesture. The ceremony comes from the layout and the control choice, not from that protection. When this gap was written the grid edited RAW Activity and Activity Synopsis in a one-row control that keeps line breaks, and the other eight Timeline text fields in a single-line input (§2.14, fixed in §2.15), so the form branch added another answer to the same question. |
| Long-term benefit | One editor chooser for a field wherever it is edited. The inspector's draft lifetime, with Resume and Discard, stays as it is, so the twelve refactor stages that built it are not reopened. |
| Compatibility and migration | Client only. Blur, Tab, field switching, closing and navigation still submit nothing. Escape still detaches and keeps the draft. Analysts gain Enter on compact rows. Tests that find field actions by visible text move to their accessible names. |
| Risk if unresolved | The inspector stays slower than the grid for the same field, which pushes detail work back into cells too narrow to read it. |
| Validation | A browser row on Timeline's Analyst field: Edit and Enter send exactly one write, and the boxes of the fields below do not move by more than 1 CSS px between read, edit and saved states. A value holding a line break in a compact field survives edit and submission byte for byte. On a narrative field Enter inserts a line break and Ctrl/Cmd+Enter submits. `Unsaved change` is absent until the draft differs. The existing rows for blur, Tab, Escape, Resume and Discard pass unchanged. The action column is no wider than two 28 px targets and their gap. |

### G-6. Read and edit use different cell boxes

| Field | Content |
| --- | --- |
| Finding | Review finding 5, first two items. Measured in the review and reproduced by arithmetic (§2.3). Contract gap: Design §3.9 does not state block-axis position. |
| Remediation | One content box for a cell in both states. Text is centred on the block axis in the read state and in the editor, for input, textarea and select controls. The editor's focus ring is drawn inside the cell, like the active-cell ring, so the editing cell no longer overflows its row. Design §3.9 states both rules. The freeze paragraph of Design §8.3 cites a "2px outline and 2px offset on both sides" and a "228px focused extent" for the correction editor, so that sentence changes with the ring. |
| Area | Specification (Design §3.9 and §8.3), implementation in `packages/grid-adapter`, tests. |
| Rationale | The read cell is a top-aligned block and the editor is a browser-centred control, so two boxes describe one cell and the text jumps between them. The gutter is centred by a third mechanism. |
| Long-term benefit | Entering edit moves nothing. A density change or a new editor type cannot bring the jump back, because one rule positions the text. |
| Compatibility and migration | Every grid golden changes by a few pixels. No behaviour change. |
| Risk if unresolved | The grid keeps looking unfinished, and each new editor type needs its own offset correction. |
| Validation | A geometry row per density: the text box of a data cell and of the row-number cell share a vertical centre within 0.5 px; the text box before and during edit differs by at most 0.5 px on each axis for input, textarea and select editors; the editor's focus ring lies inside the cell's border box. |

### G-7. Cell boundaries and state patterns are hard to read

| Field | Content |
| --- | --- |
| Finding | Review finding 5, last two items. Design opportunity for boundaries, with a confirmed defect for the draft row's accent hatch (Design §5.2 forbids the accent as a row background). Rendered: on Hosts every cell carries the read-only hatch, so the table looks disabled. |
| Remediation | Column boundaries use `{border.strong}` and row boundaries keep `{border.hairline}`, on a body background taken from a registry token. Timeline scalar cells clip with an ellipsis as other surfaces do. The diagonal hatch keeps one meaning, a completed range selection (D-7). Read-only cells are plain, with the marker shown on focus or hover as Design §8.2 row 6 asks. A stale row has no cue but its hatch today (WS-D finding), so that hatch goes with the gutter marker of G-2. The pending and draft hatches go with G-2 and G-4. |
| Area | Specification (Design §8.2 and §6.1, unit IF-6), implementation, tests. |
| Rationale | Five hatches in two colours and three angles cannot be told apart at row height, and no clause gives the pattern a meaning. The markers Design requires already carry each state. |
| Long-term benefit | A closed pattern vocabulary: a new state must use a marker, so the grid cannot drift back to texture. Columns are separable at a glance. |
| Compatibility and migration | Grid goldens change. `timeline-range-selection.spec.ts` keeps its range hatch assertion. `e2e/support/accessibility/contrast.ts` and `timeline-collection-input.spec.ts` parse the gradients and are updated. |
| Risk if unresolved | Read-only surfaces keep looking disabled, and columns run together where values are long. |
| Validation | `git grep -c "repeating-linear-gradient" packages/grid-adapter/src/styles.css` reports one once WS-E and WS-F are done; it reports four after WS-D (range selection, pending row, stale row, draft row). A contrast row finds a boundary at each body column edge at the ratio chosen in WS-D step D-3, against a body background that equals a registry token. A clipped Timeline cell ends in an ellipsis and its full value opens through Inspect value. A rendered capture of Hosts at rest shows no pattern. |

### G-8. The view bar and incident bar shift and misstate hierarchy

| Field | Content |
| --- | --- |
| Finding | Review finding 6. Two confirmed defects: the selector's default label is "Unsaved view" where Design §8.3 gives `Base surface`, and the rendered order (Return first, Inspect before Add row, Inspect value present) differs from §8.3's exact order. The rest is design opportunity. |
| Remediation | The default label becomes `Base surface`. The order is settled once (D-8): the recommendation amends Design to Return, selector and actions, Sort, Filter, Group, Columns, a flexible gap, then Clear contents, Find, Inspect value, Inspect and Add row. The saved-view group takes a fixed allocation from the existing band tokens, spare width goes to the gap, and surface-specific controls sit beside the gap, so shared controls keep their positions on every surface. Every view-bar command shows its registry icon and label at base width; Filters and Inspect stop sharing a glyph. In the incident bar, lifecycle state and presence are set as information in the metadata role, and Work, Recovery and Commands are quiet controls of one tone; Recovery's count is emphasised only above zero. |
| Area | Specification (Design §7.1, §8.3 and §3.11, unit IF-10), implementation, tests. |
| Rationale | "Unsaved view" suggests unsaved data, which Design §8.3 forbids for the dirty-view cue. A control that moves between surfaces cannot be found by position. Information and controls that look alike make the analyst test each by clicking. |
| Long-term benefit | The bar's order and allocation are stated once and tested, so a surface that adds a command cannot move the shared ones. |
| Compatibility and migration | Client only. Browser tests that assert "Unsaved view" change. Shell goldens change. |
| Risk if unresolved | An adopted order and its implementation stay in disagreement, and the next surface-specific command moves the bar again. |
| Validation | No "Unsaved view" string remains in source. The shell-control test of D-AC-035 asserts the whole order. A position row finds Sort, Filters, Group, Columns, Inspect and Add row at the same inline offset within 1 CSS px on Timeline and Hosts at 1440 and 1280. No two view-bar controls share a semantic icon ID. Recovery at zero has the computed style of Work and Commands. |

### G-9. Wording, values and accessible names expose system state

| Field | Content |
| --- | --- |
| Finding | Review finding 7. Design opportunity, with one adopted decision (Commands paging) and one confirmed defect (a `record_id` as the primary accessible name of Timeline cell editors, against Design §6.2). |
| Remediation | A wording pass on the strings in §7.9, with singular and plural forms. Commands shows paging controls and a page position only when results exceed one page (D-9). The Filters form reports a validation message only after the operand was edited or Apply was attempted; before that Apply is unavailable with a neutral hint. One timestamp formatter in `apps/web/src/shared` serves the directory, History, Reporting and Report builder lists, with the exact value kept where Design requires it and in the tooltip. Timeline editor names use the field and row label. Optionally, Design §12.8 gains a three-sentence wording rule (D-10). |
| Area | Implementation and tests; Design §8.3A for paging and optionally §12.8. |
| Rationale | Each string describes what the client holds ("66 records loaded; end of current results.") where the analyst needs what they can do or see. Four local timestamp formatters give four formats. |
| Long-term benefit | One formatter and, with D-10, one rule that later strings can be reviewed against. |
| Compatibility and migration | Many browser specs assert these strings and are updated. Tests that locate Timeline editors by a name holding the UUID move to the stable selectors in `packages/ui-contracts`. |
| Risk if unresolved | The interface keeps reading as a debugging surface, and screen-reader users hear a UUID for every Timeline cell they edit. |
| Validation | Each string in §7.9 has its agreed replacement and no old form remains in source. With nine commands, no paging control or page position renders; with twenty-one, both do. The Filters form opened on Timeline shows no error before input. Directory timestamps show no fractional seconds, and the tooltip keeps the exact value. No accessible name in the Timeline grid matches a UUID pattern. |

### G-10. Theme and small conformance items

| Field | Content |
| --- | --- |
| Finding | Review finding 8. Confirmed defects: More views group headings use the accent (Design §5.2); the incident directory's Open target was measured at 55×23 px, under the 24×24 minimum of Design §8.3A. Contract gaps: the theme declares no colour scheme, and the narrow dock width has two rules. |
| Remediation | The theme registry (Design §3.8) gains a colour scheme per theme, emitted with the theme's CSS variables; the two local declarations in Network Analysis and Report builder are removed, and the evidence preview frame keeps its own. Group headings use `{colors.ink-subtle}` in the metadata role. In the directory the incident title also opens the incident and Open meets the target size through the control layer. The narrow band's dock width uses `{layout.inspectorMaxWidth}` (D-11). |
| Area | Specification (Design §3.8 and §7.4, units IF-5 and IF-13), both typed projections, implementation, tests. |
| Rationale | Native controls follow the page's declared scheme, so an undeclared scheme renders them light for every user. A scheme is a property of a theme, and stating it there keeps a later theme from repeating the omission. |
| Long-term benefit | Native controls, scrollbars and form fields follow the theme everywhere, including surfaces not yet reviewed. One width rule for the dock. |
| Compatibility and migration | Checkboxes and scrollbars outside the grid change appearance, so some goldens change. At 1024 the dock narrows from 560 to 460 px if D-11 is approved. |
| Risk if unresolved | Light native controls on a dark interface, and accent that no longer means focus or the primary action. |
| Validation | The computed `color-scheme` of the shell root is `dark`, and a rendered capture shows the Soft wrap checkbox dark. `git grep -n "color-scheme" -- apps/web/src` finds only the evidence preview frame. No heading computes to the accent colour. The directory title opens the incident from keyboard and pointer, and Open measures at least 24×24 CSS px. One dock-width rule remains in Design and in source. |

### G-11. Review and test tooling cannot observe pointer states or held writes

| Field | Content |
| --- | --- |
| Finding | The review's stated limits. Structural weakness in verification: goldens park the pointer, and the review tool cannot hover or hold a response. |
| Remediation | A component-state row drives real pointer input and asserts computed styles (part of G-3; no harness change). The review interface gains a hover action and a pair of actions that hold and release same-origin writes, both recorded in the bundle's observation context, as interface v5 (D-12). |
| Area | Tests; the Testing Harness NLSpec (TH-HARNESS-REQ-417) and harness implementation for the review interface. |
| Rationale | G-1 and G-3 change behaviour that no current check or review can see. Without a way to observe them, their pass conditions rest on source reading, as the review's did. |
| Long-term benefit | Later reviews can state pointer and latency findings from observation. |
| Compatibility and migration | Review interface v5 replaces v4, as v4 replaced v3; no retained record uses the old version. Review rows stay explicit and outside every gate. |
| Risk if unresolved | Pointer-state and latency regressions return unseen. |
| Validation | A seeded review session hovers a named control and its capture shows the hover state. It holds a record write, presses Enter, captures focus on the next cell with the departed cell pending, then releases. The bundle records both. The harness rows for the review interface pass. |

## 4. Decisions

All thirteen were decided on 2026-12-21. The maintainer answered "Accept all" to
the recommended options, which are the first option in each row, in bold. The
other options are kept as the record of what was set aside. The answer approves
these decisions. It adopts no specification unit: each unit in §6 needs its own
approval.

| ID | Decision | Options | Reason for the recommendation |
| --- | --- | --- | --- |
| D-1 | Does cell departure wait for acceptance? | **Admission-gated departure** (G-1). Or keep the acceptance gate and only add a pending cue. | The acceptance gate is the cause of finding 1 and of the outage stall. A cue alone leaves both. |
| D-2 | Where does focus go when a write is rejected after the analyst has left the cell? | **Focus does not move;** the cell is marked, announced once and reachable from the status strip and Recovery. Or focus returns to the rejected editor when no key, pointer press or text input has followed the departure. | Design §10.8 already gives "No automatic move" for validation and "Move only after activation" for conflicts. A return that depends on whether the analyst typed within the latency window behaves differently from one edit to the next. |
| D-3 | How does the inspector submit a field? | **Form A:** explicit submission stays; the editor is in place; Enter submits compact rows. Form B: the inspector commits like the grid, on Enter, Tab and blur. Form C: presentation only, keeping `Update` and Ctrl/Cmd+Enter as the only submissions. | Form A removes the ceremony and keeps the retained-draft protection. Form B would send long values on blur and retire the retained-draft lifetime that §2.3A defines. Form C leaves the one-line case at two gestures. |
| D-4 | Are Copy and Edit icon buttons? | **Yes,** with accessible names, tooltips and registry rows. Or keep text labels. | The label column takes the width the values need. Neither action is destructive, so Design §3.10 allows an icon. |
| D-5 | Does Design state hover and pressed states and a tab family? | **Yes** (unit IF-4). Or implement without amending Design. | §12.2 calls itself exhaustive and §12.3 already assumes both states. An unstated state has no pass condition. |
| D-6 | How far does the control layer reach? | **Every interactive control** in the workbook, application shell, Network Analysis and Report builder. Or the workbook only. | Three systems is the weakness. Converting one leaves three. |
| D-7 | What may the diagonal hatch mean? | **A completed range selection only.** Or keep the five uses and adjust their contrast. | One pattern can carry one meaning at row height. |
| D-8 | Which side of the view-bar order disagreement moves? | **Amend Design §8.3** to the order in G-8. Or move the controls to the adopted order. | Return as the first control and the primary action as the last are the conventional ends of a toolbar, and the amended order keeps shared controls still. |
| D-9 | Does Commands show paging for one page? | **No.** Or keep it. | A "Page 1 of 1" with two disabled buttons is noise on the common case. |
| D-10 | Does Design gain a wording rule? | **Yes,** three sentences in §12.8. Or fix the strings only. | Without a rule the next strings have nothing to be reviewed against. |
| D-11 | What width is the dock in the 1024 to 1279 band? | **`{layout.inspectorMaxWidth}`,** 460 px at 1024. Or keep 560 px. | One rule in place of two. The grid behind an overlay is inert either way, so this is the least important decision here. |
| D-12 | Does the review interface gain hover and held writes? | **Yes,** as v5. Or rely on browser rows alone. | It closes the two limits the review recorded. |
| D-13 | Does commit-and-move get a timed criterion? | **No.** A functional row with a held response proves it. Or add a predicate beside AC-043's. | A held response is deterministic. A timed predicate adds a Core 05 obligation for a path that no longer touches the network. |

## 5. Target design

**One lifetime for a grid write.** Departure asks two questions, both answered
locally: is the value valid for a local commit, and did the queue admit the
write? If so the editor closes and the destination opens. The outcome reaches
the cell through the cell-state projection, by record and field identity,
whether or not any editor is mounted. Rejection keeps the exact draft with the
detached-draft owner. Core 03 §4 keeps queue order, coalescing and the
dependent-write rule, so a second edit to the same record waits for the first
one's accepted row version exactly as a pasted batch does today.

**One control layer.** A component chooses a family and a tone and sets them
as attributes. One stylesheet maps family, tone and state to token variables.
The attribute contract and stylesheet sit beside the token facade in
`packages/ui-contracts`, so `packages/grid-adapter` can carry the same
attributes without importing application code; the React components sit in
`apps/web/src/shared`. WS-C step C-1 confirms that placement against the
source-ownership and import-boundary manifests before any file is created.

**One box for a cell.** The adapter positions cell text once, for read and
edit, from the density tokens. Editors and the gutter use that position.

**One placement rule for the draft row,** owned by the adapter and stated in
Design.

**One editor chooser for a field.** The inspector attaches the control the
grid would use for the same field. The inspector's draft lifetime is
unchanged.

Rejected alternatives:

- Keep the acceptance gate and make it look faster with an animation or a
  spinner. The wait remains, and so does the outage stall.
- Return focus to a rejected cell unconditionally, as the review suggested.
  Design §12.5 forbids a background outcome from moving focus away from newer
  work.
- Convert every inline style to a stylesheet. Layout styles carry no state and
  are not the cause of any finding. Converting 2,100 props would churn every
  component for no analyst-visible gain.
- Add hover by extending the variable indirection to more style objects. It
  keeps state styling split between a rule and the objects that may or may not
  read it, which is how the present gaps arose.
- Make the inspector commit like the grid (D-3 form B).

## 6. Specification units

All fourteen units were adopted and applied on 2026-12-21. The
[specification drafts](workbook-interaction-feedback-spec-drafts-tracker.md)
hold the exact replacements and what the checks below found. This table is the
index. The adoption record is the Appendix J ledger row "Workbook interaction
feedback IF-1 to IF-14" with its §J.1 paragraphs. Design is at 0.11.0 with one
version sentence for the adoption.

Two parts of the units are not yet in the adopted text or its projections:

- The Design §8.3 freeze sentence of IF-6 reports a measurement and is applied
  with step D-6.
- The typed projections named in the last column change with step B-4.

| Unit | Location | Content | Depends on | Adoption also changes |
| --- | --- | --- | --- | --- |
| IF-1 | Core 03 REQ-03-300 third paragraph; REQ-03-218; REQ-03-099 ("Local queue admission…"); REQ-03-295; REQ-03-314; §13.4 (two paragraphs); §13.5 (two sentences); §14.9 | Admission-gated departure; refusal at admission keeps editor and draft; a later rejection keeps the draft on the cell and moves no focus | D-1, D-2 | Nothing outside Core 03; the sweep found twelve places, all listed in the draft |
| IF-2 | Core 04 AC-485; a new criterion after it | AC-485's sentence on the destination; a criterion for departure under a held write, for a late rejection and for refusal at admission, with `Claim: base` | IF-1 | `Verified by` trailers of REQ-03-300 and REQ-03-218; Appendix F regenerated by `make lint-markdown` |
| IF-3 | Design §8.2; §8.6 mode table, the Timeline `grid_edit` and native select key rows and two sentences; §10.8; §12.5; §14.2 (two rows replaced, one added) | Pending and rejected state on a departed cell; the keyboard state machine without a pending-acceptance state; presentation and one announcement for a late rejection | IF-1 | `contracts/design/presentation.v2.json` gains the `terminal_replay_failure` error family |
| IF-4 | Design front matter `components`; §12.1; §12.2; §12.3; §14.3; §18.5 | Hover and pressed tokens and rows, the tab family, the missing `button.quiet` row, transitioned properties, contrast pairs for text on hover and pressed fills, one acceptance criterion | D-5 | `contracts/design/tokens.v1.json`; Design 0.11.0 |
| IF-5 | Design §3.8 | A colour scheme per theme and the accent of native controls | none | The shell root style; no token |
| IF-6 | Design §3.9; §8.3 freeze paragraph; §8.2; §6.1 | Block-axis centring, identical read and edit boxes, the inside focus ring and its measured extent, column and row boundary tokens, clipping, the closed hatch vocabulary, no grid-library colour on a rendered cell | D-7 | none |
| IF-7 | Design §8.3 Create action row; §3.9 | Draft row placement, focus ring and placeholders | none | none |
| IF-8 | Core 03 §2.3A ("Ordinary Details MUST open…"); Core 04 AC-456 (one sentence); Design §12.7, §12.5 and the §8.4 inspector row | Enter on compact rows; the editor in place; `Unsaved change` only when the draft differs | D-3 | none beyond the listed text |
| IF-9 | Design §12.4; §3.11 | Icon field actions; registry rows for copy, edit, inspect value, columns, find, clear contents, add row, return and close editor | D-4 | none |
| IF-10 | Design §8.3 order sentence and table; §7.1 allocation paragraph; §8.4 Clear contents paragraph | The view-bar order, fixed saved-view allocation, the flexible gap, icon and label rule, incident-bar tones | D-8 | D-AC-035's pass condition |
| IF-11 | Design §8.3A | Commands paging above one page only | D-9 | none |
| IF-12 | Design §12.8 | Wording rule | D-10 | none |
| IF-13 | Design §7.4 narrow row; §3.6 literal registry | Dock width from the token; the 560 px overlay literal is retired | D-11 | none |
| IF-14 | Testing Harness NLSpec TH-HARNESS-REQ-417, the §8.5 schema table and the bundle observation context | Review interface v5: hover, and hold and release of write responses | D-12 | Action request v5 and bundle v5 |

Checks WS-B makes before proposing each unit, from earlier amendment work:

- Read every requirement and criterion that cites the text being replaced,
  and every table that restates it.
- Compare each drafted rule with the code and with the neighbouring adopted
  rules. Two are already known: Design §10.8 calls its mapping exhaustive, so
  a late server rejection needs a row or an explicit reuse; and Design §8.3
  holds a measurement that IF-6 changes.
- Other sessions edit Core 03, Design and Appendix J. Apply a unit by quoted
  text, never by line number, and compare against a snapshot taken just
  before applying.

## 7. Workstreams

| Workstream | Gaps | Scope | Depends on | Risks | Exit criteria |
| --- | --- | --- | --- | --- | --- |
| WS-A Baseline and decisions | All | Confirm §2 against the tree, take rendered and visual baselines, record D-1 to D-13. Documentation only. | none | The tree moves under the plan. Mitigation: re-read each cited file before its workstream. | Decisions recorded; baseline artifacts named in §11; the three open facts of §7.1 answered. |
| WS-B Specification | All with a unit | Draft IF-1 to IF-14 as proposed text; apply each on approval. | WS-A | Changing an adopted line without approval; a missed restatement. Mitigation: proposed blocks only, and the checks in §6. | Each approved unit applied with its Appendix J record; `make lint-markdown` passes with zero findings. |
| WS-C Control layer, pointer states and theme | G-3; G-10 scheme and accent; G-8 tones and icons | Tokens, stylesheet, components, icon map, conversion, boundary rule. | IF-4, IF-5 adopted | Reach: 445 button elements across the application. Rest-state drift. Mitigation: convert one owner at a time and require an unchanged visual suite after each. | §8 criteria 3 and 4; the visual suite passes with golden changes limited to native controls, group headings and Recovery. |
| WS-D Grid geometry, boundaries and patterns | G-6, G-7 | Adapter CSS and cell content box; boundaries; clipping; hatch removal. | IF-6 adopted | Every grid golden changes. Timed predicates sit on this path. Mitigation: one recorded refresh; rerun AC-043's measurement rows. | Geometry and contrast rows pass; goldens refreshed and recorded. |
| WS-E Draft row | G-4 | Placement, focus ring, placeholders. | WS-D; IF-7 adopted | The vendor owns summary-row position. Mitigation: the adapter is the vendor boundary; prove focus continuity across the threshold. | G-4's rows pass. |
| WS-F Cell state and departure | G-2, then G-1 | Cell-state projection; admission-gated departure; rewritten gate tests. | WS-D, WS-E; IF-1 to IF-3 adopted | The largest behaviour change. A late rejection could be missed; a hidden caller could still await completion. Mitigation: G-2 lands and is proved first; the never-settling unit row. | G-1 and G-2 validation; every title in §2.4 rewritten or deleted with a successor named in §11. |
| WS-G Inspector editing | G-5 | In-place editor, key rule, chooser, icon actions. | WS-C; IF-8, IF-9 adopted | Regressing draft retention. Mitigation: the existing retention rows are the guard and must pass unchanged. | G-5's rows pass. |
| WS-H Bars | G-8 | Label, order, allocation, icons, incident-bar tones; the browsing strip's position (§2.8). | WS-C; IF-10 adopted | Responsive bands share the bar. Mitigation: position rows at 1440, 1280, 1024 and 768. | G-8's rows pass; the responsive fixtures D-VFIX-010 and D-VFIX-011 refreshed and recorded. |
| WS-I Wording, values and names | G-9; G-10 directory and dock width | Strings, paging, filter validation, formatter, accessible names, directory target. | WS-C; IF-11 to IF-13 as approved | Many browser specs assert strings. Mitigation: move them to stable selectors and keep one unit assertion per string. | G-9's and G-10's remaining rows pass. |
| WS-J Review tooling | G-11 | Review interface v5. Harness work under the tooling instructions. | IF-14 adopted | Harness-wide modules re-key many units. Mitigation: confirm with harness rows only, never a full check. | A seeded review hovers and holds; harness rows pass. |
| WS-K Validation and handoff | All | Rendered review, acceptance assessment, one full check, records. | All others | An unrelated failure in the full run. Mitigation: find the cause before any rerun. | §8 complete. |

Sequence: WS-A, then WS-B. WS-C and WS-D can run together, since one changes
application controls and the other the grid adapter. WS-E and WS-F follow WS-D
in that order, because all three write the same adapter files. WS-G and WS-H
follow WS-C and can run together. WS-I follows them. WS-J is independent
after WS-B. WS-K is last. Each implementation workstream waits only for its
own units, so adoption and implementation can interleave.

Verification in every implementation workstream follows the repository
procedure: `make task-guide OWNER=<owner>` to find the rows, the smallest
slice that covers the change, `make generate` after a token, catalog or
projection edit, and `make source-check CHECK=schema` after a schema edit. A
new test title is added to the catalog before it is relied on, because rows
select tests by title. Golden changes follow the
[visual golden guide](../guides/cartulary_visual_golden_maintenance.md): one
refresh per workstream, each changed image inspected and recorded, and two
ordinary passes afterwards.

### 7.1 WS-A steps

- A-1. Record the maintainer's answers to D-1 to D-13 in §4. Done on
  2026-12-21.
- A-2. Run a seeded review at 1440×900, 1024×720 and 768×640 and keep its
  session locator in §11. Run `make browser-e2e SUITE=visual` and record its
  result, so a broken explicit-only row is known before any golden work. Done
  on 2026-12-21 (§2.6): the visual suite passes and the review is recorded.
- A-3. Answer three open facts: which background the body cells paint (the
  vendor default or a registry token); whether Timeline's write path also
  leaves the editor waiting on a transport failure; and where a rejected
  Timeline draft is kept once its editor is gone. Done on 2026-12-21 from
  source (§2.5). The rendered check of A-2 then showed the source reading of
  the body-cell background was wrong (§2.6).
- A-4. Re-check the view-bar order against Design §8.3 in the rendered
  session, at each band. Done on 2026-12-21 (§2.6): Timeline renders Find
  before Clear contents, and the selector takes the spare width.

### 7.2 WS-B steps

- B-1. Draft the units for the approved decisions in the specification
  drafts. Done on 2026-12-21.
- B-2. Run the §6 checks for each unit and note what they found. Done on
  2026-12-21; each unit lists its findings.
- B-3. On approval, apply each unit, write its Appendix J record, bump the
  Design version where the unit changes Design, and run `make lint-markdown`.
  Done on 2026-12-21 for all fourteen units, except the IF-6 freeze sentence
  (step D-6).
- B-4. Edit `contracts/design/tokens.v1.json` and
  `contracts/design/presentation.v2.json` to match adopted units, in the
  implementation workstream that first needs them.

### 7.3 WS-C steps

- C-1. Confirm placement of the attribute contract, stylesheet, components and
  icon map against `tools/frontend_source_ownership.json` and
  `tools/frontend_import_boundaries.json`; add the manifest entries.
- C-2. Add the tokens and the theme colour scheme; run `make generate`.
- C-3. Write the stylesheet and components, with the component-state row.
- C-4. Convert the workbook, then the application shell, then Network
  Analysis, then Report builder. After each, the visual suite passes
  unchanged apart from the intended items.
- C-5. Delete the retired definitions and add the boundary rule, with a seeded
  failure as its proof.
- C-6. Update the source guides under `apps/web/src`.

Rows: `package.ui`, `web.design`, `web.workbook`, `web.application`,
`web.networkflow`, `web.architecture` and the Report builder's owner.

WS-C is complete, 2026-12-23, uncommitted. Steps C-1 to C-3 came first, with
two parts moved to the end: the theme colour scheme (from C-2) and the icon
map (from C-3). Step C-4 covers every surface (three records below:
workbook, application shell with reporting, Network Analysis with the Report
builder). The last record below covers what C-4 left (the workbook's native
chips, the mention entry and its `summary` elements), the icon map, the
theme colour scheme, the guards of C-5 and the guides of C-6. The goldens
were refreshed after all of it, in two runs: the inspection of the first
run's images found two paint defects, and the second run followed their
repair (§12.8).

| Step | What was built |
| --- | --- |
| C-1 | Placement confirmed. The attribute contract and the stylesheet are `packages/ui-contracts/src/controlLayer.ts`: the package has no React dependency, and the grid adapter already imports it. The components are `apps/web/src/shared/controls/controls.tsx`, listed under `web.shared` in `tools/frontend_source_ownership.json`. No import-boundary rule needed a change. The icon package is a dependency of `apps/web` only, so the icon map belongs in `apps/web/src/shared` as planned. |
| C-2 | Sixteen token variables in `contracts/design/tokens.v1.json`, then `make generate`: hover and pressed values for primary, secondary, quiet and danger buttons, and the tab and menu-item families. They are every component value of the adopted Design table that the contract lacked; the comparison found no value that differs. |
| C-3 | `controlLayer.ts`: the attributes `data-ct-control` and `data-ct-tone`, the families `button`, `icon_button`, `tab` and `menu_item` with ten tones in all, and one stylesheet built from a table of rest, hover, pressed, disabled and loading paint per family and tone. Every value is a typed token reference. Layout defaults carry no specificity, so a component's own layout replaces them. `AppRoot.tsx` and the measurement page mount the stylesheet beside the theme. `controls.tsx`: `Button`, `IconButton`, `Tab` and `MenuItem`, each a native button that names its family and tone. |

What the stylesheet states, from Design §12.2 and §12.3:

- Hover applies only where the input can hover, and pressed follows hover in
  the sheet, so a pressed control under the pointer shows pressed.
- Hover and pressed are guarded off a control that is disabled, by attribute
  or by `aria-disabled`, or loading.
- A selected icon button and a selected menu item rest on the hover fill and
  take the next fill for both pointer states. A selected tab keeps its
  indicator, which occupies the tab's lower edge in every state.
- Every control keeps a one-pixel border in every state, transparent where
  Design says none, so a state that draws a border moves no content.
- A disabled quiet command stays transparent and takes its own disabled text
  colour (§12.4); other disabled buttons take the `button.disabled` row.
- Background, border colour and text colour move over `duration-fast` with
  the standard easing; under reduced motion, over the smaller of that and
  `duration-reduced-max`. The focus ring is not transitioned.

Tests:

| Check | Where | Proof |
| --- | --- | --- |
| Real hover and press on each of the ten family and tone pairs give the §12.2 paint, written out in the spec from token names; disabled, `aria-disabled` and loading twins do not change; a selected icon button and a selected tab behave as above; the transition and its reduced-motion cap | New `apps/web/e2e/control-states.spec.ts`, new row `web.design.browser.control_layer_pointer_states` | Fails with the guard removed: a disabled primary button takes the hover fill (`c3-mut-guard-20261223a`). Fails with the danger pressed text colour removed (`c3-mut-pressed-20261223a`) |
| Every family and tone has rest, hover, pressed and disabled rules; every pointer rule carries the guard; hover rules sit in the hover media block; no colour literal; every token named exists | New `packages/ui-contracts/src/control-layer.node.test.ts`, new row `package.ui.frontend_unit.control_layer_stylesheet` | Passing only; not mutated |
| Each component names its family and tone, defaults to `type="button"`, keeps the caller's layout, and does not let a caller's attributes replace the family or tone | New `apps/web/src/shared/controls/controls.test.tsx`, new row `web.application.regression.control_layer_components` | Passing only; not mutated |

Checks on the final files:

| Command | Run | Result |
| --- | --- | --- |
| `make generate`, twice; `make format`; `make lint CHECK=types`, `frontend`, `frontend-boundary` | no run identifier kept | Pass |
| `make source-check CHECK=catalog`, `generated`, `schema` | no run identifier kept | Pass |
| The new browser row | `c3-browser-20261223a` | Pass |
| `make test-slice OWNER=package.ui` | `c3-unit-tokens-20261223a` | 13 passed |
| `make test-slice OWNER=web.application` | `c3-unit-app-20261223b` | 99 passed |
| The ownership policy row of `web.architecture` | `c3-ownership-20261223a`, `c3-ownership-20261223b` | Failed, then passed (below) |

No browser suite was run: the stylesheet selects only elements that carry
`data-ct-control`, and no production element carries it. No `make check` or
`make ci` was run.

**An earlier omission, repaired.** The ownership row failed on six files
this effort created in WS-E, WS-F and §2.17 and never listed:
`WorkbookAddRowIcon.tsx`, `useWorkbookCellWriteState.ts`,
`workbookLineEndings.ts` with its test, `workbookWriteSettlement.ts` and
`workbookCellWriteProjection.ts`. They are now listed under `web.workbook`.
The two files of this step were listed from the start.

**Changes to the plan.**

- The theme colour scheme moves from C-2 to the end of the workstream. It
  changes native controls and scrollbars in many captures. Applied last,
  with the group headings and the Recovery tone, it gives one refresh for
  the workstream.
- The icon map moves from C-3 to C-4. The registry of Design §3.11 has no
  typed projection, and 23 glyphs are imported in 24 files, several for
  meanings the registry does not name (disclosure chevrons, password
  reveal, refresh, upload). Each use needs its site in view.
- Chips and `summary` controls are not in the layer yet. They join when
  C-4 reaches them.

**Rest paint will change in C-4.** §3 said rest-state pixels are intended to
be unchanged, so that an unchanged visual suite could check each conversion.
That does not hold. The parallel definitions differ from Design §12.2 and
from each other at rest:

| Definition | Rest today | Design §12.2 |
| --- | --- | --- |
| Primary in `workbookGridControlStyles.ts` (Add row) | Border in `accent-active` | No border |
| Primary in `WorkbookInspectorActions.tsx` | Hairline border | No border |
| Primary in `landingAdminStyles.ts` | No border | No border |
| Primary in `ReferencePackAdminPanel.tsx` | Hairline border | No border |
| Destructive in `WorkbookInspectorActions.tsx` | Border in `semantic-destructive` | No border |

The layer follows Design. Add row is in most workbook captures, so most
workbook goldens will change by a one-pixel ring, and destructive buttons
lose a visible border. The check on each conversion becomes: the functional
and accessibility suites pass, and every visual difference lies on a
converted control. Whether to follow Design here or amend it is the
maintainer's decision; it is asked with this step's report.

**Reach, measured.** Native `<button>` elements outside tests: workbook 193,
application 163, Report builder 73, reporting 10, imports 5, collaboration
2, Network Analysis 1, which draws its buttons through `NetworkFlowButton`
(12 files). About 447 in all.

**Step C-4, workbook part.** Done 2026-12-23, uncommitted, on the
maintainer's answer "Follow Design" to the rest-paint question above.

What the layer gained before any control moved:

- **Compact size.** `data-ct-size="compact"` gives any button tone the quiet
  command's box. The view bar's Add row, the Filters panel's Apply and the
  saved-view panel's primary command are compact primary buttons.
- **Chip family.** Tone `neutral`, from the chip component tokens, with the
  secondary button's pointer states (Design §12.2, action-bearing chips) and a
  selected state.
- **Type.** Buttons and chips take `typography.button`; tabs and menu items
  take `typography.ui` (Design §4, "Buttons and chips").
- **Wrapping.** A control never exceeds its container and breaks long words.
  Quiet and compact controls do not wrap; the Inspector sets wrapping for
  the buttons it holds, with one layout rule.
- **Selected menu item.** It is bold, as before: weight is its cue that does
  not depend on colour.
- **Two more components.** `DisclosureSummary` paints a `summary` as a
  command, and `ButtonLink` paints a link as a button.

What moved:

| Part | Sites | How |
| --- | --- | --- |
| `WorkbookInspectorActionButton` | 236 uses in 68 files, tests included | Deleted with `buttonStyleByTone`. Every use is the layer's `Button`; `ordinary` became `secondary` and `destructive` became `danger`. |
| Native buttons under `apps/web/src/workbook` | 190 of 195 | A parser-based rewrite driven by a table from each site's style to a component and tone, then hand edits for 41 sites. |
| Command-styled `summary` elements | 3 | `DisclosureSummary` |
| `apps/web/src/imports` | 5 buttons and 1 download link | `Button` and `ButtonLink`; the owner used the workbook's form button style, which is deleted. |

Deleted: `workbookQuietCommandStyle`; the hover, disabled and busy rules of
`workbookCommandStateStyles` with their `--ct-command-*` variables (the rest
is `workbookShellStateStyles`); `workbookFormButtonStyle`;
`workbookGridActionButtonStyle` (its layout is
`workbookGridActionLayoutStyle`); `controlButtonStyle`, `primaryButtonStyle`,
`secondaryButtonStyle`, `menuItemStyle`, `menuItemSelectedStyle` and
`queryListButtonStyle` of `workbookGridControlStyles.ts`; the surface tab,
menu trigger, menu item and unavailable styles of `workbookShellStyles.ts`;
`evidenceButtonStyle`; the Timeline and entity `actionButtonStyle` pairs; the
Inspector shell's own disabled, hover and current-section rules for buttons;
and the inline copies of loading and disabled paint in the saved-view
browser, the system view switcher, the top bar, the evidence actions and the
draft row. A style constant that remains on a control holds layout only.

How each kind was mapped:

- Transparent commands, whatever their constant was called: `quiet`.
- Accent fill on the quiet box: `primary`, compact.
- Surface fill with a hairline: `secondary`; in a grid row with the row's
  layout constant.
- Destructive text: `danger`.
- Items of a menu, a listbox or a saved-query list: `MenuItem`.
- Surface tabs, Inspector section buttons and the conflict navigator's
  entries, which mark the current place with `aria-current`: `Tab`.
- Icon-only controls with an accessible name: `IconButton`.
- Query chips and the Timeline's tag, remove and overflow chips: `Chip`.
- Buttons with no style at all (20, in the grid editor toolbar and the
  import assistant): `secondary`.

Not on the layer, 5 buttons of 3 kinds, each recorded here so C-5's boundary
rule can name them:

- The relationship chip (`WorkbookRelationshipChip.tsx`) and the mention
  list entry (`TimelineMentionsPanel.tsx`). Design gives mention chips four
  states with their own borders and text colours, and the same element is
  also drawn as a note that is not a control. They need chip tones for those
  states.
- The in-cell conflict marker (`useTimelineScalarRenderers.tsx`, two sites).
  It is drawn in the conflict colour, which no tone carries.

26 `summary` elements with no styling are unchanged: they have no state
styling to move.

**Geometry.** A converted control takes its box from its family and tone, so
the ad hoc paddings of the old definitions are gone (`0.45rem 0.5rem`,
`0.55rem 0.9rem`, `0.3rem 0.45rem` and nine more). A layout constant keeps a
size only where a rule or a container sets one:

| Kept | Where | Why |
| --- | --- | --- |
| 32-pixel minimum | Inspector Pin and Close | Design §8.3A, default dock controls |
| Status-strip height | Surface tabs, system view trigger | They fill the strip |
| No minimum height, cell type size | Grid row actions, evidence row actions | They sit inside a row |
| 1.4rem square | The two gutter controls of the new row | Same |
| 28-pixel minimum | Inspector sections, attention buttons, query chips | Design §12.4 |
| Start alignment | Panel commands stacked at full width | Their labels start together |

**Disabled text.** Design §12.2 gives every disabled control
`{colors.ink-tertiary}`. That ink measures 2.99:1 to 4.11:1 on the five
surfaces. Design §14.3 requires a disabled state that communicates
information to meet its text target, and the accessibility suite samples the
Filters panel's Apply command, which is disabled when the panel opens, at
4.5:1. Until this step that command looked enabled when disabled, so the
conflict did not show. The layer uses `{colors.ink-subtle}` (5.55:1 to
7.63:1), which the quiet button's own token and the Inspector already used.
The stylesheet's unit row holds every disabled and loading label to 4.5:1 on
its own fill, or on every surface when it has none; it fails with the tertiary
ink put back (3.67:1 on `surface-2`). Draft for Design, not made: the six
`disabled` rows of §12.2 name `{colors.ink-subtle}`. Whether to amend Design
or to exempt disabled controls from the contrast check instead is the
maintainer's decision.

**What an analyst sees.** Add row is one weight lighter and has no ring.
Primary and destructive commands have no border; a destructive command is
red text until it is pointed at. Icon-only controls have no box at rest.
Query chips are pills. Menu items are one spacing step taller, a disabled
item reads as disabled, and the chosen item has a hairline. Inspector
sections are tabs with an underline on the current one, and Pin and Close
are quiet commands. A button that had no styling (the grid editor toolbar,
the import assistant, "Inspect original source") is a secondary button. A
disabled command now looks disabled; before, a disabled primary or
secondary button in the view bar's panels kept its rest paint. The
committed-source download is a button and no longer underlined. Button
labels are 13 px at weight 600 everywhere, so several panels are a few
pixels shorter and the two transaction-recovery commands fit on one line.

**Review of the visual differences.** The goldens are not refreshed in this
step (one refresh ends the workstream), so the visual suite fails on pixel
comparisons only: 35 of 56 rows, 167 captures
(`c4-visual-20261223d`). Each capture was checked by
a script that takes the box of every layer control from the page at capture
time (a temporary probe in the capture helper, removed) and sorts each
changed pixel into: on a control; moved, when its neighbourhood is found
unchanged within 14 px in the other image; other. The "other" pixels were
read by eye as expected-beside-actual crops.

| Result | Captures |
| --- | --- |
| Changed on controls only | 67 |
| Also content a control's new box moved | 44 |
| Other differences, read by eye | 56 |

The read differences are the kinds listed under "What an analyst sees",
content moved further than 14 px by a shorter or taller panel, and thin
lines at a capture's edge that the script cannot match. Four were errors of
the conversion and are repaired:

- Inspector Pin and Close had lost the dock's 32-pixel height.
- The saved-view name had taken the quiet command's muted ink; it keeps the
  title's ink.
- The saved-view recovery commands had lost their start alignment.
- A read-only tag in the Inspector had lost its chip paint: its style
  constant was shared with the grid's tag control and was reduced to
  layout. It has its own constant. A sweep found no other constant that
  lost its paint and is still used by an element that is not a control.

**A stale golden the suite cannot see.** `timeline-mutation-pending-replay-status`
still shows the pending row's hatch in the two gutter cells. The stylesheet
has not drawn it since WS-F. The comparison kept passing because the hatch
is caution at 12% on the canvas, a colour difference below Playwright's
per-pixel threshold, and update mode rewrites only failing comparisons. The
capture fails now for other reasons, so the workstream's refresh replaces
it. Other goldens can hold faint differences of the same kind; none was
looked for.

**Checks added.**

- Stylesheet unit row: every disabled and loading label meets 4.5:1 (see
  "Disabled text").
- Inspector accessibility row: the hidden copy that the section capacity
  measures is as wide as the row of section tabs. The copy is a `span` per
  section with the tab's layout constant, so it stays equal only while the
  layer adds no width of its own. Run `c4-mut-measure-20261223a` fails with
  the copy's padding removed (40 px narrower).
- Component unit row: size, `Chip`, `ButtonLink` and `DisclosureSummary`.
- Pointer-state row: the chip family.

**Three tests repaired.** Each pressed a key without waiting for the
response the product was still handling. None is caused by the paint this
step moved; the pre-conversion code was not run under load, so whether the
conversion made the second and third more likely is not known.

| Row | The race | Evidence |
| --- | --- | --- |
| `module.workbook.browser.inspector_editor_in_place` | Enter for the second and third saves came before the earlier save's refresh. `WorkbookExplicitPatchOwner` holds the next write to a record until that refresh settles. | Unchanged, fails with the refresh held 400 ms (`c4-red-editor-20261223a`). Waiting for Update to be enabled: passes with the refresh still held, and 6 of 6 under CPU load. |
| `module.savedviews.browser.independent_discovery_continuity` | Enter on Retry page came before the failed read settled; the command takes no press while its read is in flight. | Unchanged, 3 of 8 fail under CPU load at the same line (`c4-discovery-20261223d`). Waiting for the command to stop being busy: 8 of 8 (`c4-discovery-20261223e`). |
| `module.timeline.browser.spreadsheet_creation` | In its ungated third pass, Tab came before typing was handed from the new row to the created row. | Unchanged, 3 of 8 fail under CPU load at the same line (`c4-creation-20261223d`). Waiting for focus to leave the new row: 8 of 8 (`c4-creation-20261223e`). |

The third row shows a product behaviour nobody decided: Tab pressed before
the create is acknowledged moves within the new row, and the created row
then opens its Data Source editor; Tab pressed after it leaves the created
row's editor and focuses the Data Source cell. Both let the analyst keep
typing. Left as it is.

**Verification.** On the final files, 2026-12-23:

| Check | Result |
| --- | --- |
| Format; type, frontend and import-boundary lints; catalog and generated source checks; ownership row | Pass |
| `package.ui` unit rows (13) and the component row | Pass |
| Workbook unit slice (353) and the unit rows of Timeline (24), workbook module (24) and saved views (1) | Pass |
| Unit rows of the eleven other owners with a changed file, run before the four repairs and not repeated | Pass |
| Pointer-state row | Pass |
| Stateful suite (`c4-stateful-20261223d`) | 59 passed |
| Accessibility suite (`c4-accessibility-20261223d`) | 60 passed |
| Functional suite (`c4-functional-20261223d`) | 463 passed, 2 failed: the second and third tests above. Not repeated as a whole after their repair. |
| Visual suite (`c4-visual-20261223d`) | 21 passed, 35 failed on pixel comparisons, as intended until the refresh |

The suites ran because every workbook surface mounts converted controls. No
`make check` or `make ci`.

**Not covered.** No seeded review session, so hover and pressed paint were
checked by the pointer-state row and not by eye. Forced colours and
right-to-left were not run. The functional suite's rows do not look at
paint, so a control whose tone is a wrong choice passes every check here;
the tone table above is the record to review.

**Step C-4, application shell part.** Done 2026-12-23, uncommitted, on the
maintainer's instruction "Convert app shell". It covers `apps/web/src/app`
and the ten buttons of `apps/web/src/reporting`.

What the layer gained:

- **Chosen list entry.** A menu item is painted as chosen for whichever
  attribute its role calls for: `aria-selected`, `aria-checked`,
  `aria-pressed`, or `aria-current` other than `false`. Before, only the
  first two counted. A unit check holds all four.
- **Tab box.** A tab whose component sets no padding takes
  `spacing.xs` by `spacing.sm`. The three workbook tabs set their own and do
  not change.

What moved:

| Part | Sites | How |
| --- | --- | --- |
| Native buttons under `apps/web/src/app` | 163 of 163 | The parser-based rewrite of the workbook part with a table for the shell (155 sites), and a second pass for the sign-in gateway, whose eight buttons were styled by class. |
| `apps/web/src/reporting` | 10 of 10 | `Button`, tone `secondary` |

By component: 164 `Button` (129 secondary, 26 primary, 5 danger, 2 quiet and
2 that choose primary or another tone by state), 5 `MenuItem` sites, 3
`IconButton` and 1 `Tab` site.

Deleted: `buttonStyle` and `secondaryButtonStyle` of `accountPanelStyles.ts`;
`primaryButtonStyle`, `secondaryButtonStyle`, `tableLinkButtonStyle`, the
account menu's trigger, entry and Controls-entry styles and the
administration entry pair of `landingAdminStyles.ts`; the local button
definitions of the deployment users, reference pack, membership management
and reporting panels and of the account settings dialog (its close button and
tab pair); and the paint of the sign-in gateway's three button classes, which
are now one layout class for its actions and one for the password toggle.
The layout that remains is in `accountMenuTriggerLayoutStyle`,
`accountSubmenuItemLayoutStyle`, `landingAdminMenuItemLayoutStyle`,
`userRowLayoutStyle` and the reporting panel's `actionLayoutStyle`.

Scoped rules removed. Seven panels forced a disabled button's paint with
`!important` (incident import, lifecycle, membership audit, membership
management, promoted fields, reference packs and the audit browser); the
layer's disabled state replaces all seven. Four of those panels also made
buttons inherit the panel's font, and the import panel set wrapping for its
buttons; those rules now name inputs only, so buttons take
`typography.button` and the layer's wrapping.

How each kind was mapped, where the workbook table did not already say:

- The account menu's trigger and the account settings Close: `secondary`.
- The account menu's entries and the Controls entries: `MenuItem`; the
  current one carries `aria-current`.
- Account settings tabs: `Tab`.
- Administration sections and the deployment user list: `MenuItem`; the
  chosen one carries `aria-pressed`, as before.
- The import job list: `MenuItem`; the inspected job carries `aria-current`.
- Filled red buttons and the membership panel's red-outlined ones: `danger`.
- The link-like table commands (Open in the incident directory, the detail
  toggle in the audit table): `quiet`.
- Save profile and Save appearance: `primary`; while there is nothing to
  save the button is disabled, and the layer's disabled paint replaces the
  inline muted copy.
- The unstyled Retry commands inside status text: `secondary`, compact.

Not on the layer: four `summary` elements that keep the browser's disclosure
marker (More details on the new-incident form, one in promoted fields and two
in reference packs). The layer's box removes the marker, so they wait for a
disclosure family with a marker of its own.

**A gap from the workbook part, repaired here.** The Inspector's folded
section menu marked its current section with a rule of the Inspector shell
(`button[aria-current="location"]`). The workbook part deleted that rule and
made the entries secondary buttons, which have no chosen state, so the
current section carried the attribute and no paint. The entries are
`MenuItem` now. No capture shows the folded menu open (between the two
visual runs every Inspector capture changed by the account trigger alone),
which is why the review of the workbook part did not show it. A browser
check now holds it.

**Three conversion errors the review found, repaired.**

| Error | Repair |
| --- | --- |
| A chosen entry with a description (an administration section, a Controls entry, a user) turned the description bold, because the chosen state sets the entry's weight. | The description and detail lines state their own weight. |
| The account settings tabs had no padding: the deleted style was their only box. | The layer's tab box above. |
| More details on the new-incident form lost its disclosure triangle as a `DisclosureSummary`. | It is a native `summary` again, with its style restored. |

**What an analyst sees in the shell.**

- **Account settings.** The tabs are Design's tabs: no box, and a yellow
  rule under the selected one.
- **Account menu.** Entries are regular weight and the current one is bold
  on a filled, outlined box. Each entry is taller (`typography.ui`, 14 px at
  1.45). At 1024 by 720 the menu with Controls open no longer fits its
  space and scrolls; before, it fitted.
- **Administration.** Sections and users have no box at rest. The chosen
  one is filled and outlined, and the yellow bar at its left edge is gone.
- **Destructive commands.** Red text with no fill or border at rest. The
  deployment users panel had filled red buttons and the memberships panel
  red-outlined ones.
- **Disabled commands.** Painted as disabled in every panel. Several panels
  showed them as enabled (Reopen incident, Previous page, Load more users).
- **Lists.** The inspected import job is a list entry, not a button.
- **Sign-in.** No change at rest: every sign-in capture passes against its
  golden.
- **Narrow width.** At 390 px the two commands of the promoted-fields
  review are 3 px wider together and take two rows.

**Review of the visual differences, shell part.** The goldens are still not
refreshed. Run `c4app-visual-20261223g` differs on 227 captures in 40 rows,
60 captures more than the workbook part, and every failure is a pixel
comparison. The control-position probe was put back for the run and removed
after it.

| Kind | Captures |
| --- | --- |
| Changed on controls only | 45 |
| Also content that a control's new box moved | 72 |
| Other differences | 110 |

- **Account trigger.** 92 of the 167 captures of the workbook part changed by
  the same 1,062 pixels on one control: the account menu's trigger in the top
  bar, now a secondary button. Ten kept the same counts.
- **Shell captures.** The other differences are in the account menu and
  settings, administrative audit, incident creation and import, lifecycle,
  memberships, membership audit, promoted fields and reference packs.
  Fourteen captures were read by eye as expected and actual pairs, at least
  one in each of those ten families, and each showed the kinds listed under "What an analyst sees" or content moved
  by more than the 14 px the sort allows. The largest counts are reference
  pack captures, where the taller administration list moves the whole
  scrolled page.
- **Not every capture was opened.** The remaining captures of each family
  were sorted by the probe only. The end-of-workstream refresh inspects each
  changed image.

**Checks added.**

- `control-layer.node.test.ts`, inside its registered first title: a menu
  item's chosen rule names all four attributes.
- `workbook-inspector.a11y.spec.ts`, inside the folded branch of
  `expectSectionTraversal` (title "a11y.viewer inspector describes disabled
  actions and preserves responsive access"): in the folded section menu,
  the current section's entry alone is bold and outlined. It fails with the
  entries as secondary buttons (`c4app-mut-folded-20261223g`, "current
  section paint") and passes with the repair
  (`c4app-green-folded-20261223g`).

**Verification, shell part.** 2026-12-23:

| Check | Result |
| --- | --- |
| `make format`; `make lint CHECK=types`, `frontend`, `frontend-boundary`; `make source-check CHECK=catalog`, `CHECK=generated` | Pass, on the final files |
| `make test-slice OWNER=package.ui`; `OWNER=web.application` (`…-20261223g`) | 13 and 99 passed |
| `make test-slice OWNER=web.workbook` (`c4app-unit-workbook-20261223f`) | 353 passed |
| `web.design.browser.control_layer_pointer_states` (`c4app-states-20261223g`) | Pass |
| `make browser-e2e SUITE=accessibility` (`c4app-accessibility-20261223g`) | 60 passed |
| `make browser-e2e SUITE=stateful` (`c4app-stateful-20261223f`) | 59 passed |
| `make browser-e2e SUITE=functional` (`c4app-functional-20261223f`) | 465 passed |
| `make browser-e2e SUITE=visual` (`c4app-visual-20261223g`) | 16 passed, 40 failed on pixel comparisons only |

The stateful and functional suites and the workbook unit slice ran before
the three repairs above, which change four inline weights, one layout default
of the stylesheet and one element back to its markup at HEAD; they were not
repeated. The suites ran because every application-shell surface mounts
converted controls. No `make check` or `make ci`. No new source file, so the
ownership row was not run.

**Not covered, shell part.** No seeded review session. No capture shows a
deployment user's detail, where the filled red buttons were, or the reporting
panel; their conversion is checked by types, unit rows and the functional
suite only. Hover and pressed paint are checked by the pointer-state row on
the layer, not on shell surfaces. The account menu's fit at 1024 by 720 is
reported above and not changed.

**Step C-4, Network Analysis and Report builder part.** Done 2026-12-23,
uncommitted, on the maintainer's instruction "Convert the rest". It covers
`apps/web/src/networkFlow`, the Network Analysis load fixture under
`apps/web/src/measurement`, and `apps/web/src/reportBuilder`.
`apps/web/src/collaboration` holds no native button, so it needed nothing.

What the layer gained:

- **One chosen selector.** A tab, a menu item, a chip and an icon button are
  each chosen by whichever attribute the role calls for: `aria-selected`,
  `aria-checked`, `aria-pressed`, or `aria-current` other than `false`.
  Before, each family named its own subset, so a mode switch that is a tab
  marked with `aria-pressed` had no chosen paint.
- **Pending marker.** A button or icon button with `aria-busy="true"` draws
  a small static diamond before its label, in the label's colour. Design
  §12.2 names "Pending marker and text" as the non-colour cue of
  `button.loading` and `icon_button.loading`, and until now only Network
  Analysis drew one. It is static, so it has no reduced-motion form.
- **Tab arrangement.** A tab arranges its parts as a button does: in a row,
  centred, `spacing.xs` apart. A tab that holds a count or an icon beside
  its label needs it (see the conversion error below).

What moved:

| Part | Sites | How |
| --- | --- | --- |
| `NetworkFlowButton` and `NetworkFlowIconButton` uses | 105 of 105 | A parser-based rewrite: 93 `Button` (75 secondary, 9 primary, 4 ghost, 3 danger, 2 that choose danger or another tone by state), 7 `Tab`, 3 `MenuItem`, 2 `IconButton`. |
| Native buttons under `apps/web/src/reportBuilder` | 67 of 73 | A second parser-based rewrite by class, and the menu button by hand: 62 `Button` (42 secondary, 12 quiet, 6 primary, 2 danger), 3 `MenuItem` sites, 2 `Tab`. |
| The export download link | 1 | `ButtonLink`, tone `secondary`; it was an anchor with the button class. |

Deleted:

- **Network Analysis.** Both wrapper components, their variant type, and
  every button rule of the chrome stylesheet: the base box, hover, the
  primary, danger, ghost and mode variants, the mode's selected paint, the
  icon button, the pending mark, the disabled pair and the saved-graph
  entry's paint and current rule (176 lines of `NetworkFlowControls.tsx`).
  What remains is layout: a button, icon button or tab inside the chrome is
  at least 32 px tall, like the inputs beside it, and does not wrap; an
  object-list control fills its cell and wraps; the saved-graph entry is a
  grid.
- **Report builder.** The `.rb-button` rules (base, hover, primary, danger,
  quiet, disabled), the menu item's paint, hover and disabled rules, and the
  screenshot picker entry's paint, focus ring and hover underline. What
  remains is layout: no button or tab wraps, a button that is not quiet is
  at least 32 px tall, and the menu item and picker entry keep their box.
- **Tests.** The two unit tests of the deleted wrappers, with their titles
  removed from the catalog row
  `web.networkflow.regression.network_flow_control_presentation_seam_suite_25e7be0a31`.

How each kind was mapped, where the earlier tables did not already say:

- A wrapper use with no variant, or `secondary`, `primary`, `danger`,
  `ghost`: the `Button` of that tone.
- The `mode` variant in the workspace (the table tabs, Rows, Rejected and
  Graph, Unsaved exploration and Saved graphs): `Tab`. The table tabs keep
  `role="tab"` and `aria-selected`; the mode switches carry `aria-pressed`,
  as before.
- The `mode` variant in the exploration lists (Select vertex, Select edge)
  and the saved-graph entry: `MenuItem`; the chosen one carries
  `aria-pressed` or `aria-current`, as before.
- `pending`: `aria-busy` on the control, and the control is disabled while
  it holds, as the wrapper did.
- The two icon buttons: `IconButton`. Their tooltip is now the full
  accessible name ("Refresh tables", "Close graph contributors") where it
  was a shorter title.
- Report builder ribbon, header, dialog, drawer and deck-list commands: the
  `Button` of the tone their class named.
- The builder's menu entries: `MenuItem`. A checked choice keeps its check
  mark and also takes the layer's chosen paint.
- The ribbon's mark tools (Highlight, Arrow, Label, Cover) and the Dim
  toggle: `Tab`. See "A state with no paint" below.
- The screenshot picker's entry: `MenuItem`.

Not on the layer, by rule: **a button that is a picture or a region of the
slide.** Seven remain native in the Report builder: the slide list's
thumbnail entry, the canvas title, column and block targets, an image part,
a drawing part, and the changed marker at a block's corner. Their selection
is drawn on the slide content itself (the thumbnail's outline, the part's
frame), and a control box around them would be a second cue for the same
state. `MenuButton` takes `markerClassName` for the one trigger of that
kind. The changed button in the ribbon is a quiet `Button` that keeps its
caution bar, which is a status mark and not state paint.

Also not converted, as planned for the step after C-4: the workbook's four
native buttons (relationship chip, mention entry, two conflict markers), its
`summary` elements, and the five unstyled `summary` elements of Network
Analysis.

**A state with no paint, repaired.** The Report builder's armed mark tool
and its Dim toggle set `aria-pressed`, and no rule painted it: a sighted
analyst could not see which tool was armed. Design has no chosen state for a
text button, and gives one to a tab, so the five controls are tabs: the one
that is on has the selected rule under it. The cost is that they read
lighter than the commands beside them (`typography.ui` at regular weight
against `typography.button`). The alternative needs a Design row for a
pressed text button; draft, not adopted: "`button.quiet` with
`aria-pressed=true` takes the paint of `icon_button.selected`."

**A conversion error the functional suite found, repaired.** A table tab
holds the table's name and its position. As a wrapper button it was a flex
row with a gap; the layer's tab had no arrangement of its own, so the two
ran together, on screen and in the accessible name ("limit-1" and "1" read
as "limit-11"), and a lookup by name matched two tabs
(`module.networkflow.browser.network_analysis_entry_above_the_table_limit_sta_79cfabc109`
in `rest-functional-20261223h`). The mode switches lost the space between
icon and label the same way. The tab arrangement above repairs both; the row
passes alone (`rest-fix-limit-20261223i`).

**What an analyst sees.**

- **Network Analysis tabs.** The table tabs and the mode switches are
  Design's tabs: no box, regular weight, and a yellow rule under the chosen
  one. They were bold, and the chosen one was boxed.
- **Network Analysis commands.** Delete and Retire are red text with no
  border. The Refresh icon has no box at rest.
- **Lists.** Select vertex and Select edge are list entries, start-aligned;
  the chosen one is filled and outlined. A saved graph's entry is the same,
  where it was centred text with a yellow bar at its left edge.
- **Loading.** Every loading button in the application shows the pending
  diamond: Save profile, Save appearance, Create and open, the import
  admission and action checks, and Sign in.
- **Report builder.** Commands look as before. The mark tools and Dim are
  lighter than the commands beside them, and the armed one is underlined.
- **Network Analysis graph tables.** A row of the vertex and edge tables is
  about 6 px taller, because its Select entry is a list entry.

**Review of the visual differences, this part.** The goldens are still not
refreshed. Run `rest-visual-20261223i` differs on 228 captures in 41 rows,
and every failure is a pixel comparison. The control-position probe was put
back for the run and removed after it.

| Kind | Captures |
| --- | --- |
| Changed on controls only | 29 |
| Also content that a control's new box moved | 81 |
| Other differences | 118 |

- **Against the shell part's run.** 24 captures changed by more than noise
  since `c4app-visual-20261223g`: the nine Network Analysis captures, nine
  of the ten Report builder captures, and six that show a loading button
  (two account settings, incident creation, two incident import, and
  `auth-submitting`, which passed before and now differs by its marker
  alone). The deck list did not change by a pixel. 28 other captures differ
  by at most 65 pixels and 5 levels, which no comparison counts.
- **Read by eye.** Seven of the nine Network Analysis captures (all but
  rejected diagnostics and seeded arrival), three Report builder captures
  (open deck, image marks, incident panel), the sign-in capture and three
  loading captures. Each showed the kinds listed under "What an analyst
  sees". In the Network Analysis captures the sort's other differences are
  the edges of the old tab boxes and table rows that the taller list entries
  moved by more than the 14 px the sort allows.
- **One layout repair from the review.** As tabs, the mark tools made their
  ribbon row 2 px taller, and the slide, which is scaled to the space left,
  was redrawn at another size. A ribbon tab now takes the height of the
  ribbon's quiet buttons. In the rerun of the two Report builder visual rows
  (`rest-visual-rb-20261223j`) the slide is where it was, and the captures
  differ from the shell part's in the ribbon rows only. The counts above are
  from before this repair.
- **Not every capture was opened.** The end-of-workstream refresh inspects
  each changed image.

**Checks added.**

- `control-layer.node.test.ts`, inside its registered first title: every
  family with a chosen state names all four attributes
  (`rest-mut-chosen-20261223h` fails with the tab chosen by `aria-selected`
  alone); a loading button and icon button carry the pending marker
  (`rest-mut-marker-20261223h` fails with the icon button left out); a tab
  and a button arrange their parts in a spaced row
  (`rest-mut-tabbox-20261223i` fails without the tab's).
- `network-flow.spec.ts`, `measurement/network-flow-grid.spec.ts` and
  `support/workbook/presentationGeometry.ts`: the tone assertions read
  `data-ct-tone`, and the control collections include layer controls.
- `DeckList.test.tsx`: the empty list's create command is the primary tone.

**Verification, this part.** 2026-12-23:

| Check | Result |
| --- | --- |
| `make format`; `make lint CHECK=types`, `frontend`, `frontend-boundary`; `make generate`; `make source-check CHECK=catalog`, `CHECK=generated` | Pass, on the final files |
| `make test-slice OWNER=package.ui` (`rest-unit-ui-20261223i`) | 13 passed |
| `OWNER=web.networkflow`; the two Vitest rows of `module.networkflow` (`…-20261223h`) | 68 and 2 passed |
| The 61 Vitest rows of `module.reportcomposition`, in two slices (`rest-unit-rb-a-20261223h`, `-b-`) | 30 and 31 passed |
| `OWNER=web.application`; `OWNER=web.workbook` (`…-20261223h`) | 99 and 353 passed |
| `web.design.browser.control_layer_pointer_states` (`rest-states-20261223h`) | Pass |
| The three explicit-only measurement rows of `measurement/network-flow-grid.spec.ts` (`rest-measure-20261223h`, `rest-measure2-20261223i`) | Pass |
| `make browser-e2e SUITE=stateful` (`rest-stateful-20261223h`) | 59 passed |
| `make browser-e2e SUITE=accessibility` (`rest-accessibility-20261223h`) | 60 passed |
| `make browser-e2e SUITE=functional` (`rest-functional-20261223h`) | 464 passed, 1 failed: the table-limit row above, which passes after the repair |
| `make browser-e2e SUITE=visual` (`rest-visual-20261223i`) | 15 passed, 41 failed on pixel comparisons only |
| The Report builder's deck and covered-table visual rows, after the ribbon repair (`rest-visual-rb-20261223j`) | Pixel comparisons only, as intended |

The unit slices other than the layer's, the pointer-state row, one
measurement row and the stateful, accessibility and functional suites ran
before the tab arrangement, which adds a layout default to one family; they
were not repeated. The visual suite and the two other measurement rows ran
after it. The ribbon repair is one layout rule of the Report builder's
stylesheet; after it only format, the type and frontend lints and the two
visual rows above ran. The suites ran because the
layer's loading and chosen rules changed for every surface. No `make check`
or `make ci`. No new source file, so the ownership row was not run.

**Not covered, this part.** No seeded review session, so the armed tool's
rule, the pending diamond beside an enabled label and hover on the converted
surfaces were not seen by eye. No capture shows an armed mark tool, the
screenshot picker's entries, an open builder menu with a checked choice, or
a Network Analysis button while it loads.

**Steps C-5 and C-6, and the parts moved to the end of the workstream.**
Done 2026-12-23, uncommitted, on the maintainer's instruction "Yes, continue
ws-c". They cover the native controls that step C-4 left, the icon map, the
theme colour scheme with the group headings and the Recovery tone, the guards
of step C-5, the source guides of step C-6 and the golden refresh, which
took two runs (§12.8).

Native controls that C-4 left:

| Control | Now | Why |
| --- | --- | --- |
| Relationship chip, pressed form (`WorkbookRelationshipChip.tsx`) | `Chip`, toned by the mention's state | Design §12.2 gives action-bearing chips the secondary button's hover and pressed paint, which an inline background hid. |
| Relationship chip, read form; alias chips of the entity surface and inspector; an Inspector tag | `InformationChip` | Four parallel chip paints become the layer's one. |
| Mention list entry (`TimelineMentionsPanel.tsx`) | `MenuItem`, chosen by `aria-pressed` | It is an entry of a list. |
| In-cell conflict mark (`useTimelineScalarRenderers.tsx`, two sites) | Native, named exception | It is drawn in the conflict colour, which no tone carries, and Design has no component-state row for it. |
| Seven slide parts of the Report builder | Native, named exceptions | The rule of the previous record: a part of the slide's picture is not a command. |
| `summary` elements | Native | A summary that keeps the browser's marker stays native. Three set typography and a pointer cursor inline and no paint. |

What the layer gained:

- **Mention chip tones.** The chip family has the tones `unresolved`,
  `resolved`, `auto_resolved` and `dismissed` beside `neutral`, with the rest
  paint of their Design §12.2 rows. Every tone takes the secondary button's
  hover and pressed paint and the one selected paint.
- **Information chip.** A chip that is read and not pressed is not a
  control. It names its tone in `data-ct-chip` and takes that tone's rest
  paint and box from the same table, and no state rule names it.

What an analyst sees change in a chip, all from following Design's rows:

- An unresolved mention keeps its dashed caution border and its `?`; its
  text is the chip text colour, where it was the caution colour.
- An auto-resolved mention keeps its `auto` marker; its text is the ink
  colour, where it was the information colour.
- A selected chip and a selected mention entry take the layer's selected
  fill and border, where each drew a two-pixel accent ring.
- A pressable chip now changes under the pointer and when pressed.

Icon map:

- `apps/web/src/shared/controls/icons.tsx` is the only importer of the icon
  package. A site writes `<Icon id="…" />` with a meaning. The nine meanings
  of Design §3.11 that the client draws carry their registry ID; twenty-one
  more are meanings the registry does not name (disclosure, close, refresh,
  import, reveal and conceal a password, and so on).
- 45 sites in 24 files were converted, and `WorkbookAddRowIcon.tsx` is
  deleted: its meaning is the map's `add_row`.
- **One glyph changed.** The View bar's Inspect command and the entity
  row's Inspect button draw `inspector_open` as a side-panel glyph. Inspect
  and Filters had shared the sliders glyph, which Design §3.11 forbids for
  two registry rows of one region. This item of G-8 was listed under WS-H;
  the map's own check (below) does not pass with it open, so it is done
  here.
- An icon is always hidden from assistive technology; its control or the
  text beside it carries the name.

Theme:

- **Colour scheme.** `cartularyThemeColorSchemes` in
  `packages/ui-contracts/src/designTokens.ts` declares `dark` for
  `dark_graphite`. `cartularyDesignThemeCssText` now ends with one rule that
  sets `color-scheme` and `accent-color: var(--ct-colors-accent)` on the
  document root and on a subtree that names the theme, so both mount points
  get it without a change. It is authored beside the generated token text
  and is not a token, as unit IF-5 says.
- **Local declarations removed.** `color-scheme: dark` in the Network
  Analysis chrome and the Report builder root, and three `accent-color`
  declarations (Network Analysis choice inputs, the Report builder's export
  progress, the incident import progress). The evidence preview frame keeps
  its own `light` scheme.
- **Group headings.** The More views group headings use the metadata role
  in `{colors.ink-subtle}`; they were accent yellow.
- **Recovery.** The incident bar's Recovery entry is a quiet button like
  Work and Commands. Its count is drawn in the ink colour at weight 700 only
  above zero.

Step C-5, the guards. Each was proved by a seeded failure, then the seed was
removed:

| Guard | Where | Seed | Result |
| --- | --- | --- | --- |
| A native `button` outside the layer | `biome.json`, `noRestrictedElements` over `apps/web/src` production files except `controls.tsx` | A native button with an inline state style | `make lint CHECK=frontend` fails: `lint/correctness/noRestrictedElements`, 1 error. Before the nine exceptions were named it reported exactly those nine (run `20261223T230140Z-p207636`). |
| An inline state style on a layer control | `ControlLayoutStyle`, the type of every layer component's `style` | `<Button style={{ background: … }}>` | `make lint CHECK=types` fails: TS2322, `Type 'string' is not assignable to type 'undefined'`. |
| The icon package outside the map | `tools/frontend_import_boundaries.json`, rule `frontend-icon-package-boundary` | An import of `lucide-react` in a workbook component | `make lint CHECK=frontend-boundary` fails with the rule's message. |

- `ControlLayoutStyle` has no `background`, `backgroundColor`, `color`,
  `border` (whole, per side or per property), `boxShadow`, `outline`,
  `outlineOffset`, `opacity` or `cursor`. Typing every layer component with
  it found no control that set one: 15 sites failed, all on a constant typed
  as the wide `CSSProperties`, and they are retyped. `workbookTypography`
  now returns the five typography properties it sets and not the wide type.
- The plan named one boundary rule in the import-boundary tool. The linter
  and the type checker already see the two hazards, so no checker code was
  added.
- **Retired definitions.** `git grep` finds no definition of
  `workbookCommandStateStyles`, `buttonStyleByTone`, `NetworkFlowButton`,
  `NetworkFlowIconButton`, `.network-flow-button` or `.rb-button`, and no
  `lucide-react` import outside the icon map. `ToolButton` stays: it paints
  nothing and holds the Design §13.2 behaviour of a ribbon command that
  cannot act now (focusable, announced unavailable).

Step C-6: `apps/web/src/shared/README.md` has a Control layer section
(choosing a component, selection, layout-only style, native buttons, icons,
the theme's scheme) and rows for the icon map and its test.

A defect of WS-F found by a row this effort had not run:
`web.architecture.boundary_support.public_error_code_branch_policy` failed
on `result.error.code === "validation"` in `workbookPendingQueue.ts`, which
step F-1 added. The value is a settlement code, a closed type, and
`validation` is one of its members, so the comparison was correct; the
policy reads any `code` compared with a literal as a public error code. The
comparison now lives with the type, as `refusesSubmittedValue` in
`workbookEditRecoveryPresentation.ts`. The row passes.

Found while verifying, all repaired:

| Finding | Repair |
| --- | --- |
| Seven workbook unit rows and one Network Analysis row could not find the button named `Recovery (1)`: with the count in an element of its own the test library computed the name `Recovery ( 1 )`. | The label is one inline box, `Recovery` and a word space followed by the count in a span. The name is `Recovery (N)` in the unit environment and in the browser. |
| As a separate part of the button, the count stood the button's inner gap from the word and not a word space, which made the entry about a pixel wider and moved the incident title in about a hundred captures. | The same repair. Against the run before it, the titles and the entries left of Recovery sit one pixel back. |
| The pointer-state row failed: its spec expected eleven family and tone pairs, and the chip tones make fifteen. | The count is removed. The list is built from the layer's own tone table and each entry needs an expected paint, so the number only restated the table. The layer's unit row holds the count. |
| Three native inputs set an ink accent inline: the density radios of Account settings and the checkboxes of the two candidate pickers. Design §3.8 gives native checked controls the theme's accent. | The three overrides are removed, so the theme is the only owner. Those controls are accent yellow when checked. |

The selected mention entry shows its text, the chip's included, at weight
700. That is the layer's selected menu item: its weight is the cue that
does not depend on colour.

Found by inspecting the refreshed images (§12.8), both repaired:

| Finding | Repair | Proof |
| --- | --- | --- |
| A menu item painted `{colors.surface-1}` itself at rest and when disabled. On a menu that sat on `{colors.surface-2}` every entry that was not chosen drew a darker rectangle with gaps between: the account menu in five captures, and by the same rule the Inspector's folded section menu, the candidate chooser's list and the Report builder's menu. Step C-4 introduced it. | An item draws no surface of its own at rest or when disabled; hover, pressed and chosen still fill. Those four menus paint `{colors.surface-1}`, which the workbook's other menus already did, so an item on a menu shows the background of Design's `menu_item.default` row. | The layer's unit row reads the rest rule of each menu-item tone and fails with the fill put back (`wsc-menu-red-20261223s`). The pointer-state row expects a transparent rest paint. |
| A control that was both chosen and disabled was painted as chosen. The chosen selector's `aria-current` arm weighs two attributes, and `:is()` gives every arm the weight of its heaviest, so each chosen rule outweighed the disabled rule that follows it. Network Analysis with no table showed `Rows` bright beside two disabled tabs. | The `aria-current` arm sits in `:where()`, so every arm weighs one attribute and the later disabled rule wins the fill and the ink. The control keeps the cue that marks it as chosen and does not depend on colour: a tab its indicator, a menu item its weight. Design §12.2 has no row for a control in both states, and a disabled current tab showed its indicator before the conversion. | The pointer-state row mounts a disabled tab chosen by each of the four attributes and expects the disabled ink with the indicator kept. It fails with the old selector (`wsc-chosen-red-20261223t`: the tab took the selected text colour). |

With no fill of its own, a destructive menu item that is loading shows its
red label on whatever is behind it. That label meets the text contrast
target on the canvas and the first two surfaces (5.33, 5.06 and 4.76 to 1)
and not on the two raised ones (4.36 and 3.88). Design pairs destructive
text with the first two surfaces only (`cp.destructive.surface`,
`cp.destructive.surface2`), and the layer's unit row now reads such a label
on those. The client renders no destructive menu item today.

Left as they are:

- Three eyebrows in accent yellow that are not group headings: the
  `Cartulary` brand line of the administration shell, `Account settings`
  and `Incident shell`. Design §6.1 allows the accent for brand emphasis;
  the other two were not assessed.
- The grid adapter's three native buttons (column resize handle, the
  operational-state plane, the grid's own control). The grid paints its own
  parts and the rule covers `apps/web/src`.

Open for the maintainer, not acted on:

- **Disabled ink.** The layer's disabled text is `{colors.ink-subtle}`. The
  Design token `button-quiet.disabledTextColor` names the same value; the
  §12.2 table cell says tertiary. Raised in the earlier parts and still
  undecided.
- **Conflict mark.** Design has no component-state row for the in-cell
  conflict mark, so it stays a named native exception. A row for it would
  let the layer carry it.
- **Chosen and disabled.** Design §12.2 has no row for a control in both
  states. The layer gives it the disabled fill and ink and keeps its
  selection cue. Draft sentence, not in Design: "A chosen control that is
  disabled takes the disabled background and text and keeps its selected
  indicator or weight."
- **A menu's surface.** Design gives `menu_item.default` the background
  `{colors.surface-1}` and has no row for the menu that holds the items. The
  layer leaves the item without a fill and the menu paints that surface.
  Draft sentence, not in Design: "A menu paints `{colors.surface-1}`; an
  item paints no background at rest."
- **Stale rows after a failed refresh.** Decided: the maintainer answered
  "Leave it" (§12.8). The retained rows have no cue of their own since WS-F,
  and the grid's stale notice is the cue.
- **Goldens that pass and differ from the product.** See §12.8: 28 of them,
  which update mode cannot replace.

| Check | Result |
| --- | --- |
| `make format`; `make lint CHECK=types`, `frontend`, `frontend-boundary`; `make generate`; `make source-check CHECK=catalog`, `CHECK=generated`, `CHECK=schema`; `make lint-markdown` | Pass, on the final files |
| The three seeded failures of step C-5 | Each fails as the table above says |
| Vitest rows of 23 owners, 750 rows (`wsc-unit-<owner>-<n>-20261223k`) | 741 passed, 9 failed: the eight Recovery-name rows and the policy row above |
| `package.ui`, `web.architecture`, `web.application`, `web.networkflow` and `web.workbook` again after the repairs (`wsc-unit-<owner>-<n>-20261223m`) | 538 passed |
| `make browser-e2e SUITE=stateful` (`wsc-stateful-20261223m`) | 59 passed |
| `make browser-e2e SUITE=accessibility` (`wsc-accessibility-20261223m`) | 60 passed |
| `make browser-e2e SUITE=functional` (`wsc-functional-20261223m`) | 464 passed, 1 failed: the pointer-state row's count, above |
| `make browser-e2e SUITE=visual` before the refresh (`wsc-visual-20261223m`) | 15 passed, 41 failed on pixel comparisons only |
| After the last three repairs: the eight Recovery unit rows, the Network Analysis row, the pointer-state row, the Timeline bulk-tag browser row and the decision-supersession accessibility row, the two that read the entry by name (`wsc-…-20261223n`) | Pass |
| After the two repairs found by the inspection: `make format`; `make lint CHECK=types`, `frontend`; `package.ui` unit rows (`wsc-ui-20261223y`); the pointer-state row (`wsc-states-20261223y`) | Pass, 13 rows and 1 row, on the final files |
| The three seeded failures of those repairs (`wsc-menu-red-20261223s`, `wsc-chosen-red-20261223t`, and `wsc-chosen-red-20261223u` for a rule since withdrawn) | Each fails as the table above says |
| `make browser-e2e SUITE=accessibility` after the menu repair (`wsc-accessibility-20261223w`) | 60 passed |
| The three refresh runs, the ordinary visual passes after each, the registry row and `make source-check CHECK=catalog`, `CHECK=generated`, `CHECK=schema` | §12.8 |

The suites ran because the theme's scheme, the icon component and the chip
tones reach every surface. The functional and stateful suites ran before
the last repairs (the Recovery label's box, the three accent overrides, the
spec's count, and the two paint repairs that the inspection led to) and
were not repeated; the rows that read the changed markup were, and the two
paint repairs change style rules only. The accessibility suite ran again
after the menu repair, because it holds the contrast checks and four menus
changed surface; it ran before the last change, which gave a disabled
chosen tab its indicator back. No `make check` or `make ci`.

**Not covered, this part.** No seeded review session, so hover and press on
a chip and on the Recovery entry were seen only by the pointer-state row.
Forced colours and right-to-left were not checked. The three unit owners
of the changed pickers and Account settings ran before the accent
overrides were removed; the change is three style properties and the type
lint ran after it.

### 7.4 WS-D steps

- D-1. Add the geometry rows first and watch them fail at the offsets in §2.3.
- D-2. Give the cell one content box; move the editor ring inside the cell.
- D-3. Trace why no cell border is painted today (§2.6), then add the
  boundaries IF-6 adopted, `{border.strong}` for columns and
  `{border.hairline}` for rows, and give a selected row
  `{colors.surface-3}`. The body background already resolves to
  `{colors.surface-1}`: keep it and prove it with a row. Compare the result in
  a rendered session; a different choice is a new unit, not a local change.
- D-4. Add clipping to Timeline scalar cells; remove the read-only hatch and
  show its marker on focus and hover.
- D-5. Refresh and record the grid goldens; rerun AC-043's measurement rows.
- D-6. Measure the correction control's focused extent. If its focus
  indicator is inside the box, apply the IF-6 freeze sentence to Design §8.3
  with an Appendix J entry; if it keeps an outside indicator, record that the
  sentence stays as it is.

Rows: `package.grid_adapter`, `module.workbook`, `module.timeline`,
`module.entities`, `web.design`.

What WS-D built (2026-12-21):

- **The adapter owns every library colour.** `.cartulary-grid` sets each of
  the library's colour variables from a registry token, so boundaries, the
  row surface, row hover and the selected-row fill resolve in the build and in
  development alike. The library's frozen-column shadow and fill-drag colour
  are switched off.
- **One content box.** The read content box centres its line with
  `align-content`, keeps the density padding as inline inset and least block
  inset, and clips with an ellipsis. The generic read anchor fills that box
  and centres the same way.
- **One editor box.** A text control that edits a whole cell (input, one-row
  textarea, single-value select) carries the class
  `gridCellEditorControlClassName()` and no box style of its own. The
  adapter's stylesheet anchors it to the cell's upper edge and sizes it from
  its own line (`1lh`) and the inset that centres one line in the row, so the
  browser has nothing to centre (§2.7). The row boundary width comes from the
  hairline token through `workbookGridDensityMetrics`.
- **Selects.** The cell select gives up the native arrow, whose inset and
  line height the cell cannot set, for the icon family's chevron
  (`gridCellEditorIndicatorClassName()`). The 4 px native inset needs no
  correction constant.
- **Focus indicators** of a focused cell, a header and a cell editor are
  drawn inside the cell. A cell in edit shows one indicator, its editor's.
- **Boundaries.** Columns and the header's lower edge take `{border.strong}`,
  rows `{border.hairline}`. A header cell draws its column boundary inside
  its own box, under the resize handle: with a border there, the last CSS
  pixel of the column was not part of the handle, and a press on the line at
  200% zoom did nothing (row
  `module.workbook.browser.column_sizing_gestures_saved` caught it).
- **Frozen, selection and gutter cells** inherit the row's surface, so hover
  and selection reach them, and keep their state layers.
- **Patterns.** The read-only hatch is removed; its marker shows on focus and
  hover. Four gradients remain (range selection, pending row, stale row,
  draft row) until WS-E and WS-F.
- **Creation-row cells carry their column's class.** `summaryCellClass` gives
  the creation row's selection, gutter, frozen data and actions cells the
  class their column's data cells have, so the column's boundary, padding and
  frozen paint order hold in that row too. Its frozen cells stay above cells
  scrolled under them, and the freeze boundary's double rule runs through it.
  The creation row's gutter cell clips where the library would elide (§2.7).

Consequences to know:

- **An editor is one boundary narrower and shorter than its column and row.**
  A 300 px column holds a 299 px editor, and a 24 px row a 23 px one. Two
  rows that pinned the old sizes now state the rule: the editor fills its
  cell inside the cell's boundaries.
- **Row hover is visible for the first time.** The row under the pointer
  takes `{colors.surface-2}` across its gutter, frozen and data cells; the
  library's hover colour did not resolve before. A cell in edit keeps
  `{colors.surface-1}` inside the hovered row. A row is filled with
  `{colors.surface-3}` only when its checkbox selects it; clicking or editing
  a cell does not select its row (rendered, session of 2026-12-21).
- **Group heading rows are unchanged.** They painted `{colors.surface-3}`
  before and paint it now (sampled in the grouped capture of the visual
  suite).
- **Editors use their cell's typeface and inline inset.** The shared editor
  box inherits both. In the creation row a select's label sits about 4 px
  further left beside the icon family's chevron, and the timestamp input is
  monospace like its column.
- **Content of the creation row's gutter and actions cells sits 8 px further
  left**, at the inset its column's data cells use: those cells lost the grid
  library's own padding. The Timeline's attach button, which the cell's edge
  used to cut, fits; the `+` of other surfaces lines up with the row numbers
  above it.
- **The reference picker sits 1 px further left**
  (`ordinary-reference-authoring`), because its cell's content box is one
  boundary narrower.

Step outcomes:

| Step | Outcome |
| --- | --- |
| D-1 | Done. Row `package.grid_adapter.accessibility.cell_geometry_and_boundaries` (two titles in `grid-geometry.a11y.spec.ts`) failed first against the unchanged product, run `ifb-grid-geometry-red-20261221a`. |
| D-2 | Done: one content box, one editor box, indicators inside the cell. |
| D-3 | Done. The cause is in §2.7. Boundaries and the selected-row fill follow IF-6; the body surface is proven by the geometry row and was compared in the rendered session below. |
| D-4 | Done. Clipping with an ellipsis applies to every cell content box, Timeline scalar cells included; the read-only hatch is gone. |
| D-5 | Done. Goldens refreshed and recorded in §12. The 17 Timeline measurement rows, which are explicit-only and run in no slice or suite, passed when named (verification table). |
| D-6 | Done. In the Evidence `Requested` correction, the cell is 220 px and its editor 219 px, with the focus indicator inside the box (rendered session below). The held sentence of Design §8.3 is applied with those numbers and recorded in Appendix J. The applied wording differs from the IF-6 draft, which did not have the measurement. |

Rendered check: seeded review session
`.cartulary/test-results/20261222T013542Z-p2007330/ui-review/session.json`,
editor, 1440×900, Timeline, Hosts and Evidence; closed with cleanup complete,
no console error and no axe violation. Its ten failed-request records are one
Evidence view query that a surface switch superseded and that succeeded on
repeat. It was taken before the creation-row change, which the refreshed
goldens show instead.

Verification, on the final sources unless a line says otherwise:

| Command | Run | Result |
| --- | --- | --- |
| `make format`; `make lint CHECK=types`, `CHECK=frontend`, `CHECK=frontend-boundary` | `20261222T022043Z-p2205870`, `20261222T022111Z-p2206392`, `20261222T022114Z-p2206596` | Pass. |
| `make source-check CHECK=generated`, `CHECK=catalog`, `CHECK=schema` | `20261222T024501Z-p2337472`, `20261222T024518Z-p2340382`, `20261222T024520Z-p2340620` | Pass. |
| `make test-slice OWNER=package.grid_adapter` | `ifb-grid-adapter-20261221f` | Pass, 47 rows. The geometry row failed first on each defect: `ifb-grid-geometry-red-20261221a`, `ifb-grid-draft-red-20261221a`. |
| `make test-slice OWNER=web.design`, `OWNER=web.workbook` | `ifb-wsd-web-design-20261221b`, `ifb-wsd-web-workbook-20261221b` | Pass, 21 and 351 rows. |
| `make test-slice OWNER=package.ui` | `ifb-package-ui-20261221c` | Pass. Taken before the creation-row change, which touches no file of `packages/ui-contracts`. |
| `make browser-e2e SUITE=functional` | `ifb-wsd-functional-20261221b` | 449 rows passed, 5 failed: the five functional rows of §2.7 that fail on the committed sources. |
| `make browser-e2e SUITE=stateful` | `ifb-wsd-stateful-20261221b` | 58 rows passed, 1 failed: the stateful row of §2.7. |
| `make browser-e2e SUITE=accessibility` | `ifb-wsd-accessibility-20261221a` | Pass, 60 rows. Taken before the creation-row change; of its rows only the geometry row reads that row, and it was rerun. |
| `make test-slice OWNER=module.timeline ROWS=` the six `browser_support` rows that use the creation row | `ifb-wsd-timeline-support-20261221a` | Pass, 6 rows. |
| `make test-slice OWNER=module.timeline ROWS=` the 17 measurement rows | `ifb-wsd-measurement-20261221a` | Pass, 17 rows, on an otherwise idle host. |
| `make browser-e2e-visual-update` | `ifb-visual-update-20261221b` | Pass (§12). |
| `make browser-e2e SUITE=visual`, twice | `ifb-visual-pass-20261221-1`, `ifb-visual-pass-20261221-2` | Pass, 55 rows each, against the refreshed goldens. |
| `make lint-markdown` | | Pass after this entry. |

The owner slices of `module.timeline`, `module.workbook` and
`module.entities` ran on an earlier state of the change (runs
`ifb-wsd-module-timeline-20261221a`, `ifb-wsd-module-workbook-20261221a`,
`ifb-wsd-module-entities-20261221a`); the suites above replace them. No
`make check` or `make ci` was run: the change is confined to the grid
adapter's presentation, and the suites cover every browser row that renders
it.

Limits:

- The review tool cannot hover. The row-hover surface is proven by the
  geometry row, which hovers a cell, and was seen once in the rendered
  session under a resting pointer.
- Reference and collection editors are composite controls. They were not
  moved to the shared editor class, and the geometry row does not measure
  them.
- Forced-colours and right-to-left rendering were not looked at.
- The measurement rows ran once. They prove the timed predicates still hold,
  not that timings are unchanged.

Acceptance rows of the interface refactor digest:

| Row | WS-D |
| --- | --- |
| A001 Authority | PASS. Every behaviour change maps to unit IF-6; the creation-row classes restore a paint order the stylesheet already stated. |
| A002 Scope | PASS. One boundary: the adapter owns the library's colours, the cell content box and the editor box. |
| A003 Repository state | PASS. `main` at `39189b2f4`, with this effort's uncommitted work and another session's tracker in the tree; the grid library is imported by `packages/grid-adapter` only. |
| A004 Tokens | PASS. The added stylesheet lines hold one literal, the zero width that switches the library's summary border off. |
| A005 Theme | PASS. No colour outside the registry; the library's defaults no longer reach a rendered surface. |
| A006 Density | PASS. The shared density metrics drive row height, insets, type and the editor box; the geometry row runs all three densities. |
| A007, A008, A010 to A013, A016, A017 | N/A. Creation, responsive chrome, inspector, continuity, transactions and query states are not changed by WS-D. |
| A009 Overflow | PASS. Grid scrolling is unchanged; a clipped value ends in an ellipsis and stays reachable through Inspect value. |
| A014 Editing | PASS. Editing behaviour is unchanged; the functional and stateful suites pass apart from the six rows of §2.7. |
| A015, A018 | PASS. Conflict and Evidence states keep their cues; their captures were reviewed (§12). |
| A019 Accessibility | PASS with the hover limit above. Focus indicators are inside the cell and unobscured; the accessibility suite passes. |
| A020 Components | PASS. Three densities, 200% zoom and text-spacing captures were reviewed. |
| A021 Virtualization | PASS. Unchanged; the Timeline virtualization support row passes. |
| A022 Visual fixtures | PASS. §12. |
| A023 Selectors | PASS. New checks use the shared selectors; no library class appears in a browser spec. |
| A024 Test authority | PASS. No test reads documentation. |
| A025 Generated artifacts | PASS. Generated files changed through `make generate` and the update target only; the generated check passes. |
| A026 Authority and compatibility | PASS. No route, schema, field or write changed. Nothing is kept for compatibility: the per-editor box styles and the read-only hatch are removed. |
| A027 Handoff | This section, §2.7, §11 and §12. |

### 7.5 WS-E steps

- E-1. Add G-4's geometry and focus rows.
- E-2. Implement placement in the adapter; prove focus and caret continuity
  as the row count crosses the threshold.
- E-3. Draw the ring inside the focused draft cell; add placeholders and the
  top boundary; remove the draft hatch. WS-D holds the library's own border
  above the draft row at zero width (`--rdg-summary-border-width`), so the
  row keeps its geometry until this step sets the boundary.

Inherited from WS-D (§2.7): the dashed upper boundary paints on the first
cell's content only; a focused creation input shows its ring while a stale
active-cell ring can remain in row 1; the Timeline gutter is 1 px short for
its two buttons and their insets; the Evidence creation row's Commit button
is cut at the row's lower edge.

Rows: `package.grid_adapter`, `module.workbook`, `module.timeline`.

What WS-E built (2026-12-22):

- **Placement is one stylesheet line.** The adapter drops the top offset the
  grid library gives its bottom summary row (§2.8). The creation row then
  follows the last loaded committed row while the rows leave room, and the
  library's bottom offset holds it at the scrollport's lower edge once they
  fill it. No measurement, observer or component state was added, and the row
  is one element in both positions.
- **Held or resting is one value.** `--cartulary-grid-new-row-held` on the
  row is 1 while the library holds the row at the lower edge and 0 while it
  rests after the last row, derived in the stylesheet from the library's
  offset variable. Only the paint order reads it. A held row covers the cells
  that scroll under it. A resting row is the next row: it lies under the
  active cell of the row above and under an open editor's toolbar.
- **The editor work area follows the same split.** `gridContentViewport`
  bounds an editor's work area by the creation row only while the row is held
  at the lower edge, and never for an editor inside the row.
- **The row is identified without the caret.** The adapter names the gutter
  cell `New row` in the production and test bindings
  (`gridNewRowGutterName`). The owner supplies the gutter content:
  `WorkbookAddRowIcon`, the one `add_row` icon, which the View bar's create
  control also uses and which Timeline shows on its create button. Each empty
  writable cell shows its field label in `{colors.ink-subtle}`: as the
  placeholder of a text, number or multi-line input, of a Timeline scalar
  editor and of a Timeline collection input, and as the empty option of a
  single select. The focused control draws its indicator inside the cell with
  WS-D's editor box, and while a control of the row has focus the committed
  active cell shows none.
- **Boundary and pattern.** Every cell of the row draws its upper boundary in
  `{border.strong}`, over the last row's lower boundary. The hatch and the
  dashed border are removed. The stylesheet keeps three repeating patterns:
  the range selection, and the pending and stale rows that WS-F replaces.
- **Controls fit the row.** The Commit control of generic and entity surfaces
  uses the shared grid action style, and the two private button styles it
  replaced are deleted. An empty Timeline collection cell of the creation row
  is its input alone, in the grid's editor box.

| Step | Outcome |
| --- | --- |
| E-1 | Done. Title `a11y.grid new row follows the last row and is identified without the caret` of `grid-geometry.a11y.spec.ts`, scenario `scenario_a11y_grid_new_row` of row `package.grid_adapter.accessibility.cell_geometry_and_boundaries`, failed first against the WS-D product on placement, gutter name and icon, every field label, the stale indicator, the pattern and the boundary (run `ifb-wse-red-20261221a`). |
| E-2 | Done. The row crosses the threshold in both directions as the grid's height changes, with twenty rows on Timeline and on Hosts. Hosts keeps the same control, its typed text, caret and a selection; Timeline keeps its empty control (§2.8). The adapter's unit title `grid-adapter keeps the create draft's control, focus and text as committed rows arrive` covers committed rows arriving while the control holds focus and text. |
| E-3 | Done: indicator inside the focused cell and no second indicator, field labels at one inset, the upper boundary at rest and at the lower edge, no pattern, and every control inside its cell in every column. |

Inherited items:

| Item of §2.7 | Outcome |
| --- | --- |
| The dashed upper boundary painted on the first cell only | Fixed. Every cell draws a solid boundary. |
| A stale active-cell indicator beside the creation row's focus ring | Fixed in the stylesheet (§2.8). The geometry row finds no committed cell with an indicator after Add row. |
| The Timeline gutter 1 px short for its two buttons | Fixed. The gutter content gives up its trailing inset and both buttons lie inside the cell; the captures at three densities and 200% zoom show them whole. |
| The Commit button cut at the row's lower edge | Fixed (§2.8). |

Choices the adopted text leaves open, taken as follows:

- The upper boundary uses `{border.strong}`, the weight of the header's lower
  boundary. IF-7 names no token.
- Placeholder text is `{colors.ink-subtle}` in every grid control, not only
  in the creation row.
- In the creation row the field label replaces the `RFC3339 timestamp` and
  `Add … token` hints. Those hints remain in committed rows.
- The gutter cell is named `New row`. Timeline's create button in that cell
  keeps its name `Create timeline row`.
- Held or resting is read from the library's private offset variable
  `--rdg-summary-row-top`. A library upgrade that renames it leaves the row
  placed correctly and makes a resting row paint as a held one. The geometry
  row would report that on the active cell's indicator and on the editor
  toolbar.

Verification, on the final sources unless a line says otherwise:

| Command | Run | Result |
| --- | --- | --- |
| `make format`; `make lint CHECK=types`, `CHECK=frontend`, `CHECK=frontend-boundary` | `20261222T054451Z-p2922452`, `20261222T054454Z-p2922719`, `20261222T054520Z-p2923164`, `20261222T054523Z-p2923456` | Pass. |
| `make generate`; `make source-check CHECK=generated`, `CHECK=catalog`, `CHECK=schema` | `20261222T054407Z-p2918990`, `20261222T054630Z-p2931218`, `20261222T054645Z-p2934110`, `20261222T054647Z-p2934259` | Pass. |
| `make test-slice OWNER=package.grid_adapter` | `ifb-wse-package-grid-adapter-20261222c` | Pass, 47 rows. The geometry row failed first on each defect it now guards (§2.8), and the unit title failed first on a deliberately wrong expectation (`ifb-wse-unit-red-20261222a`). |
| `make test-slice OWNER=web.workbook`, `OWNER=web.design`, `OWNER=package.ui` | `ifb-wse-web-workbook-20261222c`, `ifb-wse-web-design-20261221b`, `ifb-wse-package-ui-20261221b` | Pass, 351, 21 and 12 rows. The last two ran before the collection-cell change, which touches no file of theirs. |
| `make browser-e2e SUITE=functional` | `ifb-wse-functional-20261222b` | Run before the unit title was added, on the final product sources. 448 rows passed, 6 failed: the five functional rows of §2.7 that fail on the committed sources, with the same messages, and the inspector pivot row of §2.8, which passed when rerun. |
| `make test-slice OWNER=module.workbook ROWS=` the pivot row; then the 14 rows of its spec file | `ifb-wse-pivot-row-20261222-1`, `ifb-wse-handoff-spec-20261222a` | Pass, 1 and 14 rows. |
| `make browser-e2e SUITE=stateful` | `ifb-wse-stateful-20261222b` | 58 rows passed, 1 failed: the stateful row of §2.7. |
| `make browser-e2e SUITE=accessibility` | `ifb-wse-accessibility-20261222b` | Pass, 60 rows. |
| `make test-slice OWNER=module.timeline ROWS=` the six `browser_support` rows that use the creation row | `ifb-wse-timeline-support-20261222c` | Pass, 6 rows. |
| `make test-slice OWNER=module.timeline ROWS=` the 17 measurement rows | `ifb-wse-measurement-20261222a` | Pass, 17 rows, on an otherwise idle host. |
| `make browser-e2e-visual-update`, twice | `ifb-wse-visual-update-20261221a`, `ifb-wse-visual-update-20261222b` | Pass (§12.2). |
| `make browser-e2e SUITE=visual`, four times | `ifb-wse-visual-pass-20261222-1` to `ifb-wse-visual-pass-20261222-4` | Passes 1 and 4: 55 rows passed. Passes 2 and 3: 54 rows passed and `module.workbook.visual.contextual_task_decision_creation` failed on one capture each, for the two reasons of §2.8 that lie outside the change. |
| `make test-stress OWNER=module.workbook ROWS=` that row, `REPEAT=8 LOAD=none` | `ifb-wse-visual-stress-20261222a` | 7 repetitions passed, 1 failed on the wrapping timestamp (§2.8). |
| The same with a temporary probe in the spec, `REPEAT=12` | `ifb-wse-visual-probe-20261222a` | Every repetition stops at the probe by design; its measurements are in §2.8. The spec is restored byte for byte. |
| `make lint-markdown` | | Pass after this entry. |

No `make check` or `make ci` was run: the change is confined to the creation
row's presentation and the adapter's editor work area, and the suites cover
every browser row that renders them. The measurement rows were rerun because
three of them time blank-row creation and the others open editors through the
changed work-area computation, and no slice or suite runs them.

Open after WS-E (§2.8):

- Row `module.workbook.visual.contextual_task_decision_creation` failed at
  some times of day. The cause is measured and lies outside this change. Step
  I-6 closed it on 2026-12-22 (§12.3).
- The browsing strip's two positions failed one capture once. No file of the
  strip changed; step H-4 gives it one position.
- The inspector pivot row failed once in a functional run and its cause is
  not found.

Limits:

- No browser row adds a committed row while a creation-row control holds
  focus. The unit title proves the control, its focus and its text survive
  that; the browser row proves the change of position.
- No seeded review session was taken. The rendered check is the review of the
  120 changed captures (§12.2) and the pixels the geometry row samples.
- The review tool cannot hover, and no hover state changed.
- Forced-colours and right-to-left rendering were not looked at. The upper
  boundary is a real border, so forced colours keep it.
- Reference and multi-value editors in the creation row keep their own boxes
  when they hold items; the geometry row checks that their controls lie inside
  the cell, not where their text sits.
- The measurement rows ran once. They prove the timed predicates still hold,
  not that timings are unchanged.

Acceptance rows of the interface refactor digest:

| Row | WS-E |
| --- | --- |
| A001 Authority | PASS. Every behaviour change maps to unit IF-7 of Design §8.3 and the pattern rule of §8.2. The open choices are listed above. |
| A002 Scope | PASS. One boundary: the adapter places, names and paints the creation row; owners supply its controls and gutter content. |
| A003 Repository state | PASS. `main` at `39189b2f4`, with this effort's uncommitted work and another session's tracker in the tree; the grid library is imported by `packages/grid-adapter` only. |
| A004 Tokens | PASS. No design literal was added. The stylesheet's new numbers are paint-order levels, the 1 px boundary overlap and the unit lengths of the held-row formula. |
| A005 Theme | PASS. Boundary, field label and indicator colours are registry tokens, sampled by the geometry row. |
| A006 Density | PASS. The row uses the shared row height and editor box; the captures cover three densities. |
| A007 Creation | PASS. Creation capability, writable fields, minima and the Timeline capture rule are unchanged; only the row's position and appearance changed. |
| A008, A010, A012, A013, A015 to A018 | N/A. Responsive chrome, inspector features, transactions, recovery, conflict, query states, authorization and evidence are not changed by WS-E. |
| A009 Overflow | PASS. Grid scrolling is unchanged; the focused creation cell lies inside the scrollport after Add row. |
| A011 Continuity | PASS. Focus, text, caret and selection survive the change of position (step E-2). |
| A014 Editing | PASS. Editing behaviour is unchanged; an editor's toolbar opens over a resting creation row as over any next row. |
| A019 Accessibility | PASS. One focus indicator, inside the cell and unobscured; the gutter cell has a name; the accessibility suite passes. Field labels are placeholders in addition to each control's accessible name, not in place of it. |
| A020 Components | PASS. Density, 200% zoom, text-spacing and narrow captures were reviewed. |
| A021 Virtualization | PASS. Unchanged; the Timeline virtualization support row passes. |
| A022 Visual fixtures | PASS. §12.2. |
| A023 Selectors | PASS. The new checks use the shared selectors and roles; no library class appears in a browser spec. |
| A024 Test authority | PASS. No test reads documentation. |
| A025 Generated artifacts | PASS. Generated files changed through `make generate` and the update target only; the generated check passes. |
| A026 Authority and compatibility | PASS. No route, schema, field or write changed. Nothing is kept for compatibility: the hatch, the dashed border, the `gutterLabel` option and two private button styles are removed. |
| A027 Handoff | This section, §2.8, §11 and §12.2. |

### 7.6 WS-F steps

- F-1. Name the one owner of a retained grid draft for all three write paths.
  Trace two things §2.5 left open before any edit: how a corrected value
  retires the halted unit it replaces, and how Timeline collection cells
  settle a departure.
- F-2. Add the cell-state projection and its conformance row (G-2). Retire the
  row-level pending hatch and the stale-row hatch, each for a marker in the
  row's gutter. A stale row has no other visual cue today, only an accessible
  description, so WS-D left its hatch in place.
- F-3. Change the commit adapters to return admission, and the adapter's
  departure policy to stop awaiting completion. Remove the pending-destination
  machinery that no caller needs. Timeline gains an admission result, since it
  exposes none today (§2.5); its dedupe cache keeps settled outcomes only. The
  pointer-gesture waiter and single-value paste move with the adapters. The
  Timeline settlement that reports a 401 or 403 as `accepted` is removed.
- F-4. Present a late rejection on the cell, with its announcement and its
  Recovery entry.
- F-5. Rewrite the tests of §2.4 and add the held-response browser rows.
- F-6. Feed the cell-write projection from the batch owner and the
  explicit-patch owner, so that a paste of several cells, a fill, Clear
  contents, a tag assignment and an inspector submission mark their target
  cells from admission to acceptance. This is G-2's validation row "a paste of
  several cells marks each target until accepted". Added on 2026-12-22; done
  the same day.
- F-7. Add captures of a pending and of a rejected committed cell. No golden
  held either marker: the transaction-recovery captures scroll the blocked
  cell out of view. Added on 2026-12-22; done the same day.

Rows: `package.grid_adapter`, `web.workbook`, `module.workbook`,
`module.timeline`, `module.entities`.

What WS-F built (2026-12-22):

- **The adapter's commit answers at once.** `GridEditCommitResult`
  (`packages/grid-adapter/src/core.ts`) is `admitted` or a refusal. An
  admitted edit closes its editor and the Enter, Tab or pointer gesture
  proceeds in the same turn. A refusal keeps the editor, its exact draft and
  its focus, and opens no destination. The adapter waits for no server outcome,
  and the pending-destination machinery (abort controllers, tentative
  gestures, suspended scrolling) is deleted.
- **One projection gives every committed cell its write state.** The queue
  model reports a fact per cell (`cellWriteFacts`): pending from admission,
  rejected while a terminal failure halts replay on it.
  `runtime/workbookCellWriteProjection.ts` joins those facts with the
  unresolved same-field conflicts, and `hooks/useWorkbookCellWriteState.ts`
  reads it for one surface. Timeline, Hosts, Identities and the generic
  surfaces pass it through the adapter's `getCellState`. A pending or rejected
  cell shows the submitted value with its marker; a pending cell is
  `aria-busy`. The cell exposes its primary state as
  `data-grid-primary-state`.
- **Row patterns are gone.** A committed row with a queued write shows the
  marker on that cell only. A creation row whose submission is in flight
  carries one pending marker in its gutter. The stylesheet keeps one repeating
  pattern, the range selection.
- **All three commit paths return admission.** `commitGridEdit` of the entity
  and generic surfaces and Timeline's `queueScalarSave` and
  `queueCollectionSave` answer with the queue's admission or the reason it
  refused. A settlement (`mutations/workbookWriteSettlement.ts`) reaches the
  cell through the projection and the draft through its owner, never the
  adapter. Timeline no longer reports a 401 or 403 as an accepted edit: the
  unit stays queued through reauthentication and nothing settles.
- **A rejected value is never sent again.** Committing it unchanged at its
  cell is refused before admission. A corrected value is admitted and then
  withdraws the rejected change (`withdrawRejectedChange` of the queue model);
  Escape in the restored editor withdraws it with no new write; a write to
  another field of the row leaves the rejected value out of its payload.
  Replay resumes once the halted unit holds no rejected change, and what is
  left of that unit goes under a new transaction identity. A
  `client_txn_conflict` rejects no value, so its cell stays pending and its
  recovery stays in Recovery.
- **A late rejection is announced once and names its cell.** The runtime's
  assertive announcement is `<field label>, <row name>: edit not saved.`, with
  no identifier and no server text. It replaces the save-state announcement
  the same rejection would cause. Recovery lists the blocked edit as before;
  its message now reads "A queued edit was not saved. Correct it in its cell,
  or discard the blocked edit to continue with later queued edits."
- **The typed projection carries the family.** `terminal_replay_failure` is in
  `contracts/design/presentation.v2.json`, its schema and the generated
  bindings. This closes that part of step B-4.
- **Find departs on admission.** Find navigation from an open editor moves to
  its match when the queue takes the edit, on Timeline and on the entity
  surfaces.
- **The creation row's Enter is the one departure that waits.** The row below
  a creation row does not exist until the create is accepted, so that Enter
  opens the next creation row at acceptance, and only while the analyst has
  started nothing newer (§2.10). Tab from the creation row and every departure
  from a committed row move at admission.
- **The work-area notice moves neither the rows nor the footer.**
  `WorkbookActiveSurfaceFrame` shows its notice for a same-field conflict, a
  transaction-identity blocker and queue overflow, at the block end of the
  work area and above the footer. A write the server refused gets no notice:
  it is on its cell, in the status strip and in Recovery (§2.10).

| Step | Outcome |
| --- | --- |
| F-1 | Done (§2.9). Each write path keeps its draft owner; cell state is one projection over both. |
| F-2 | Done. Projection, hook and `getCellState` on every surface; row patterns replaced by gutter markers. The conformance rows are the adapter's unit titles for pending, invalid and conflicted cells and the browser rows of F-5. A multi-cell paste is covered by F-6. |
| F-3 | Done. Synchronous commit result; pending-destination machinery removed; Timeline has an admission result; the pointer-gesture waiter and single-value paste follow admission; the 401 and 403 settlement is removed. |
| F-4 | Done. Marker on the cell, one assertive announcement, save state `Conflict`, Recovery entry, draft restored on activation, no focus, selection, editor or scroll change. |
| F-5 | Done. The §2.4 tests are rewritten, with the specs and helpers of §2.10 that read an open or closed editor as the server's answer. New spec `apps/web/e2e/workbook-cell-departure.spec.ts`, three catalog rows and four titles, for Timeline, Hosts and Identities. |
| F-6 | Done (§2.11). The batch owner and the explicit-patch owner report the cells of their unsettled work and the projection marks them `pending` over the saved value. The projection is read one surface at a time. Two unit titles and two browser rows. |
| F-7 | Done (§12.5). Capture `timeline-grid-cell-write-states`: one edit the server refused and one edit queued behind it, on two rows the test creates, each marker asserted before capture. |

The held-response rows (AC-702), each on all three surfaces:

| Row of `module.workbook.browser` | What it holds |
| --- | --- |
| `cell_departure_admission` | With the record write unanswered, Enter, Tab and a click on another cell each reach their destination; the departed cell shows the submitted value, the pending marker and save state `Syncing`, and the server still holds the old value; release clears the marker. A second title leaves the first write unanswered, travels by arrow keys, edits two other cells and the unanswered cell again, and finds only the first write dispatched until release. |
| `cell_departure_rejection` | A validation rejection, a same-field conflict and a stale target, each released after Enter has left. The check compares focus owner and cell, the focused cell's block position, the selected cells, the count of open editors and the scroll offsets before and after; then the marker, one assertive announcement that names the field, save state `Conflict` and `Recovery (1)`. Activating the cell restores the exact draft. An unchanged commit is refused and sends nothing; Escape withdraws. A conflict survives Escape and is resolved in Recovery. |
| `cell_departure_reauthentication` | The session is revoked while the write is unanswered. The server answers 401, the analyst signs in again, the same write is sent again, and until the server answers its cell is pending and the save state is not `Saved`. |
| `browser_stateful.save_status_queue_overflow` (extended) | With 64 units queued from Timeline, Hosts and Identities each refuse their own next commit: the editor keeps its draft and focus and the queue stays at 64. |

Proof that the rejection row can fail: with the notice moved back above the
rows, run `ifb-wsf-departure-mutation-20261222a` failed on the focused cell's
block position, 161 px before the conflict and 202 px after. That run
predates the notice's move into the work-area host; the row's checks are
unchanged since.

Choices the adopted text leaves open, taken as follows:

- **No work-area notice for a refused write.** Design §10.8 gives
  `terminal_replay_failure` the locus "Affected cell marker, status secondary
  and Recovery", and gives a same-surface panel or notice to
  `client_txn_conflict`, `queue_overflow` and `same_field_conflict` only.
- **The notice sits at the block end of the work area.** Design §10.5
  requires a visible same-surface notice "in the workbook work area" and fixes
  no position in it. Above the rows it moved every row by its own height when
  it arrived. At the block end the browsing strip, and a creation row held at
  the lower edge, still move up by that height, about 41 px. Nothing in the
  product can show it without moving something, short of the footer's status
  text, which already carries the same sentence.
- **A creation-row Enter yields to newer work.** If the analyst clicks, types
  or presses a key after that Enter and before the create is accepted, the
  promoted row keeps the editor in use and no new creation row takes focus.
- **A departed collection input has two presentations.** After Enter or Tab
  from a tag or reference input, the input stays in its cell, unfocused, with
  the submitted text until the write settles. Only one collection input is
  open at a time, so when the destination opens one (Enter from the last
  committed row opens the creation row's), the departed cell shows its Add
  control, a `Draft` note and the pending marker instead. A pending token chip
  would be one presentation; it is not built.
- **Tab on Hosts and Identities leaves the grid.** Those grids are one tab
  stop and Timeline is spreadsheet entry; WS-F changed neither. Tab commits,
  the queue takes the write, and focus goes to the next control after the
  grid.
- **"Activating … its Recovery entry moves focus"** (Design §10.8) is read as:
  focus moves only on an explicit activation, to the cell's editor or to the
  Recovery detail. The Recovery entry does not move focus to the cell.

Limits:

- **Batch operations and inspector submissions mark their cells since step
  F-6**, over the saved value and not the submitted one (below).
- The validation rejection of the held-response row is an intercepted
  `invalid_mutation_payload` answer, because these editors cannot submit a
  value the server refuses on those fields. The Timeline grid-entry row still
  covers a rejection the server itself gives, for a control character.
- The sixty-fifth unit is refused on Hosts and Identities against a queue
  filled from Timeline. No row fills the queue from an entity surface.
- A departure record of a creation row can outlive a rejected create until
  newer work replaces it. It then has no effect, because it is honoured only
  at that create's acceptance.
- The announcement for several cells rejected in one settlement has a unit
  path and no title of its own.
- G-2's criterion `git grep -n "cartulary-grid-row-is-pending"` still finds
  the adapter's generic state class on a pending row, with one unit assertion.
  No style rule uses it: `git grep -n "cartulary-grid-row-is-pending" -- '*.css'`
  returns nothing. The row-state port behind it has no caller in the product
  (§2.10). It is left in place because it is the only route for the stale-row
  marker of Design §8.2, which no surface reports either.
- The notice's height is not a whole number of pixels, so the grid's lower
  edge sits on a fraction while a notice shows. Its button comes from the
  inspector's button set, which WS-C replaces.
- The notice repeats the footer's status text one line above it. Whether the
  footer should carry the `Review recovery` action instead is a Design
  question for WS-H.
- No seeded review session was taken. Pointer hover is unchanged and the
  review tool cannot hold a response until WS-J.
- Forced-colours and right-to-left rendering were not looked at.

Verification, all through Make from the repository root:

| Check | Run | Result |
| --- | --- | --- |
| `make format`; `make lint CHECK=types`, `CHECK=frontend`, `CHECK=frontend-boundary` | `20261222T161729Z-p4178823`, `20261222T161716Z-p4176111`, `20261222T161719Z-p4176804` | Pass on the final sources. |
| `make generate`; `make source-check CHECK=generated`, `CHECK=catalog`, `CHECK=schema` | `20261222T142943Z-p3602257`; `20261222T161801Z-p4183091`, `20261222T161820Z-p4187424`, `20261222T161823Z-p4187606` | Pass on the final sources. |
| Unit rows of `package.grid_adapter` (45), `package.ui` (12) and `module.collaboration` (8) | `ifb-wsf-unit-package-grid-adapter-20261222a`, `ifb-wsf-unit-package-ui-20261222a`, `ifb-wsf-unit-module-collaboration-20261222a` | Pass. |
| Unit rows of `web.workbook` (351), `module.workbook` (26), `module.timeline` (32) and `module.entities` (3), after the notice moved into its host | `ifb-wsf-notice-unit-20261222b`, `ifb-wsf-unit2-module-workbook-20261222a`, `ifb-wsf-unit2-module-timeline-20261222a`, `ifb-wsf-unit2-module-entities-20261222a` | Pass. A first run, `ifb-wsf-notice-unit-20261222a`, failed one row that pins the frame to one declared row; the frame keeps that row now. |
| The held-response rows | `ifb-wsf-departure-20261222b` (reauthentication), `ifb-wsf-departure-20261222c` (admission), `ifb-wsf-notice-rows-20261222a` (admission, rejection and overflow, after the notice moved) | Pass. |
| The rewritten rows of §2.10 | `ifb-wsf-autosave-20261222a` (9), `ifb-wsf-savestatus-20261222b` (3), `ifb-wsf-timeline-rows-20261222b` and `c`, `ifb-wsf-creation-rows-20261222b`, `ifb-wsf-range-rows-20261222a` (2), `ifb-wsf-find-20261222b` (4), `ifb-wsf-helper-timeline-20261222a` (10), `ifb-wsf-helper-ext-20261222a` (2), `ifb-wsf-helper-collab-20261222c`, `ifb-wsf-collection-20261222a` (5) | Pass. |
| `make test-slice OWNER=module.collaboration`, after the notice moved | `ifb-wsf-notice-collab-20261222a` | Pass, 47 rows. |
| The Find departure and Find geometry rows, after the notice moved | `ifb-wsf-notice-find-20261222b` | Pass, 2 rows. |
| `make browser-e2e SUITE=functional` | `ifb-wsf-functional-20261222a` | 451 rows passed, 6 failed: the five functional rows of §2.7 that fail on the committed sources, and the Evidence row of §2.10, which passed eight of eight alone (`ifb-wsf-evidence-stress-20261222a`). |
| `make browser-e2e SUITE=stateful` | `ifb-wsf-stateful-20261222a` | 58 rows passed, 1 failed: the mention row of §2.7. |
| `make browser-e2e SUITE=accessibility` | `ifb-wsf-accessibility-20261222a` | Pass, 60 rows. |
| `make browser-e2e SUITE=visual`, three ordinary passes after the refresh | `ifb-wsf-visual-20261222c`, `d`, `e` | `c` and `e` pass, 55 rows each. `d` failed one Report builder row on a keyboard step, not on pixels (§12.4). |
| `make test-slice OWNER=module.timeline ROWS=` the 17 measurement rows | `ifb-wsf-measurement-20261222a` | Pass, 17 rows, while another session's harness run shared the host. |
| `make lint-markdown` | | Pass, zero findings. |

The functional, stateful and accessibility suites ran before the notice moved
into its work-area host and before the visual spec changed. They were not run
again as wholes. The host adds one empty element to the shared layout, the
visual suite compares every surface's layout pixel for pixel and passes, and
the rows that show a notice were rerun (the collaboration owner slice, the
held-response rows and the Find rows). No `make check` or `make ci` was run:
the change is confined to the web client, and the suites above cover every
browser row that edits a cell.

Acceptance rows of the interface refactor digest:

| Row | WS-F |
| --- | --- |
| A001 Authority | PASS. Departure maps to Core 03 REQ-03-218 and REQ-03-300 and Core 04 AC-702; cell state to Design §8.2 and §10.8; the notice's place to Design §7.1 and §10.5; the conflicted cell to Design §10.4. |
| A002 Scope | PASS. Two boundaries: the adapter's commit answers admission, and one projection gives a cell its write state. |
| A003 Repository state | PASS. `main` at `39189b2f4`, with this effort's uncommitted work and another session's tracker in the tree. |
| A004, A005 | PASS. The notice uses spacing and border tokens; markers use the existing marker styles; no colour was added. |
| A006, A009, A016, A018, A020 | N/A. Density, overflow, query states, Evidence and shared components are not changed by WS-F. |
| A007 Creation | PASS. A creation row's Enter departs at acceptance and yields to newer work; the creation rows pass. |
| A008 Responsive | PASS. The notice was reviewed at 1440, 1280, 1024 and 768 px (§12.4). |
| A010 Inspector | N/A for the inspector's own behaviour. An inspector submission marks its grid cell until the server answers (step F-6). |
| A011 Continuity | PASS. A late rejection changes no focus, selection, editor or scroll position; the rejection row compares them before and after. |
| A012 Transactions | PASS. Queue order, coalescing and the 64-unit capacity are unchanged; the sixty-fifth unit is refused on all three surfaces. |
| A013 Acknowledgement and recovery | PASS. Editor commits are marked from admission to acceptance, and so are a paste of several cells, a fill, Clear contents, a tag assignment and an inspector submission (step F-6). A batch or inspector cell shows the saved value under its marker, which Design §8.2 does not say (choices of steps F-6 and F-7). |
| A014 Editing | PASS. The functional and stateful suites pass apart from the rows named above. |
| A015 Conflict | PASS. A conflicted cell shows the saved value and its marker, survives Escape and is resolved in Recovery; its captures were reviewed (§12.4). |
| A017 Refresh and authorization scope | PASS. A write paused for reauthentication stays pending; a 401 or 403 is no longer reported as an accepted edit. |
| A019 Accessibility | PASS. One assertive announcement per rejection, `aria-busy` on a pending cell, and the accessibility suite passes. |
| A021 Virtualization | PASS for what ran: the Timeline virtualization rows of the functional suite pass. A rejected cell outside the rendered window has no row of its own. |
| A022 Visual fixtures | PASS. §12.4 and §12.5. `timeline-grid-cell-write-states` holds a rejected and a pending marker on committed cells (step F-7). |
| A023 Selectors | PASS. The cell's state is read through `gridCellPrimaryStateAttribute` of the shared selectors. |
| A024 Test authority | PASS. No test reads documentation. |
| A025 Generated artifacts | PASS. Generated files changed through `make generate` and the update target only; the generated check passes. |
| A026 Authority and compatibility | PASS. No route, schema, field or wire format changed. Nothing is kept for compatibility: the pending-destination machinery, the row pattern and the conflict helper's mounted-editor option are deleted. |
| A027 Handoff | This section, §2.9, §2.10, §11 and §12.4. |

What steps F-6 and F-7 built (2026-12-22):

- **Two owners report their cells.** `WorkbookBatchOperationOwner` and
  `WorkbookExplicitPatchOwner` each expose `pendingCells()`: the cells of
  their unsettled work, as keys of `pendingCellWriteKey`, with one identity
  until membership changes. A batch counts while it is `waiting`,
  `preparing`, `submitting` or `uncertain`; an explicit patch while it is
  `coordinating`, `submitting` or `uncertain` and has no receipt. A batch's
  cells are its record targets times the fields it writes
  (`workbookBatchFieldKeys`: a paste's columns, the cleared or filled fields,
  or the Timeline tag collection), which the batch transport also uses.
- **The projection reads them, one surface at a time.**
  `createWorkbookCellWriteProjection` takes the owners as `operations` and
  subscribes to each. `surface(viewSchemaId)` returns that surface's reader.
  A conflict is read first, then the queue's fact, then an operation's cell,
  which is `pending` with no submitted value. The reader keeps its identity
  until a cell of that surface changes state (§2.11).
- **Nothing changed in the grid adapter or the surfaces' renderers.** A
  marked cell gets the pending marker, the accessible pending label and
  `aria-busy` through the existing cell-state port.
- **Checks.** Unit titles "marks every target cell from admission until the
  server answers" (batch owner) and "marks the patched cells from reservation
  until the server answers" (explicit-patch owner). Browser rows
  `module.timeline.browser.batch_cell_state` (a held paste of 2×2 cells, fill,
  Clear contents and tag assignment: every target is pending with `aria-busy`,
  its shown text is unchanged, cells outside the target are settled, the save
  state is `Syncing`, and release settles them) and
  `module.workbook.browser.inspector_submission_cell_state` (a held inspector
  submission on Hosts and on Evidence). Proof that both rows can fail: with
  the runtime passing no operations to the projection, runs
  `ifb-f6-mutation-timeline-20261222a` and
  `ifb-f6-mutation-inspector-20261222a` failed with the cell `active` where
  `pending` is expected.
- **Capture.** `module.timeline.visual.cell_write_states` (explicit-only, like
  the other grid-interaction rows) captures `timeline-grid-cell-write-states`
  at 1440×900: on two rows the test creates, an Analyst edit the server
  refused (an intercepted `invalid_mutation_payload`) shows the invalid
  marker, and an Analyst edit on the next row, queued behind it, shows the
  pending marker. The capture is registered in the normalization bindings and
  the Timeline capture profiles (kind `rich`).

Choices the adopted text leaves open, taken as follows:

- **A batch or inspector cell shows the saved value under its pending
  marker.** Design §8.2 says a pending cell "shows the submitted value with
  its pending marker". For an inspector submission and for Clear contents the
  client knows the value; for a paste, a fill and a tag assignment it knows
  the request and the server decides the stored result. One rule for all of
  them was taken. Showing the submitted value where the client knows it is
  possible and is not built; it needs the editor on such a cell to start from
  that value too. Either the sentence of §8.2 is narrowed to editor commits or
  the value is shown: the maintainer's call.
- **A rejected batch and a refused inspector submission clear their marks**
  and are handled in Recovery and in the inspector (§2.11). Design §8.2's
  `invalid` state is defined for "a write rejected after its editor closed",
  and these have no editor.

Limits of steps F-6 and F-7:

- No capture shows a batch's or an inspector submission's pending cells; the
  new capture shows queue writes. The marker is the same element.
- The tag-assignment check shows the Tags column first. With the column
  hidden a tag assignment has no rendered cell to mark.
- A batch that is `uncertain` keeps its cells marked for as long as Recovery
  holds it, which can be the rest of the session.
- No seeded review session was taken. Forced-colours and right-to-left
  rendering were not looked at.

Verification of steps F-6 and F-7, all through Make from the repository root:

| Check | Run | Result |
| --- | --- | --- |
| `make format`; `make lint CHECK=types`, `CHECK=frontend`, `CHECK=frontend-boundary` | `20261222T210047Z-p659356`, `20261222T210057Z-p660363`, `20261222T210220Z-p666434`, `20261222T210231Z-p667671` | Pass on the final sources. |
| `make generate`; `make source-check CHECK=schema`, `CHECK=generated`, `CHECK=catalog` | `20261222T202112Z-p344543`; `20261222T212608Z-p817027`, `20261222T212619Z-p817371`, `20261222T212636Z-p820303` | Pass after the refresh. The schema check failed before it, as §2.11 explains. |
| Unit rows of `web.workbook` (351), `module.workbook` (26) and `module.timeline` (32) | `ifb-f6-unit-web-workbook-20261222c`, `ifb-f6-unit-module-workbook-20261222c`, `ifb-f6-unit-module-timeline-20261222c` | Pass. A first run, `ifb-f6-unit-web-workbook-20261222a`, failed the isolation row and the row-menu row of §2.11. |
| The 110 functional rows whose specs assert a cell marker, the two new rows among them, after the projection became per-surface | `ifb-f6-marker-module-workbook-20261222c` (50), `ifb-f6-marker-module-timeline-20261222c` (52), `ifb-f6-marker-module-collaboration-20261222c` (8) | Pass. |
| The two new browser rows with the feed disconnected | `ifb-f6-mutation-timeline-20261222a`, `ifb-f6-mutation-inspector-20261222a` | Fail as intended: `active` where `pending` is expected. |
| `make browser-e2e SUITE=functional` | `ifb-f6-functional-20261222a` | 457 rows passed, 2 failed: the autosave timestamp row, whose test read the server too early (fixed; `ifb-f6-autosave-20261222a` passes), and the merge row of §2.11, which passed alone (`ifb-f6-merge-20261222a`). This run predates the per-surface projection and was not repeated as a whole; the marker rows above were. |
| `make browser-e2e SUITE=stateful` | `ifb-f6-stateful-20261222c` | Pass, 59 rows. |
| `make browser-e2e SUITE=accessibility` | `ifb-f6-accessibility-20261222c` | 59 rows passed, 1 failed: `inspector_timeline_ordinary_edit_reveal_f4bd40fdfb`, caused by the row-repair work (§2.11); it passes with that return path switched off (`ifb-f6-a11y-attrib-20261222a`). |
| `make browser-e2e SUITE=visual`, two ordinary passes after the refresh | `ifb-f67-visual-20261222b`, `c` | 54 rows passed and 2 failed in each: `linked-note-recovery` and `anchored-evidence-uncertain`, 36,208 and 36,922 changed pixels both times, caused by the row-repair work (§2.11, §12.5). The new row passes in both. |
| `make test-slice OWNER=module.timeline ROWS=` the 17 measurement rows | `ifb-f6-measurement-20261222a` | Pass, 17 rows, on a quiet host. One run: it shows the timed limits hold, not that timings are unchanged. |
| `make lint-markdown` | | Pass, zero findings. |

No `make check` or `make ci` was run: the change is confined to the web
client's write state and its tests, and the suites above cover every browser
row that asserts a cell marker.

Acceptance rows of the interface refactor digest that steps F-6 and F-7
change are A010, A013 and A022 in the table above. A025 holds: the batch
manifest, the render index and the golden manifest changed through
`make generate` and the update target only. A011 did not hold for one case
that was not this effort's: closing an inspector opened from a row's menu
moved the grid's horizontal scroll (§2.11). It holds since the fix of §2.12.

### 7.7 WS-G steps

- G-1. Remove the form branch from the editor chooser; add the line-break row.
- G-2. Render the editor in the value's place for compact and narrative rows.
- G-3. Apply the key rule and the dirty-only `Unsaved change` cue.
- G-4. Replace Copy and Edit with icon buttons from the control layer.

Rows: `web.workbook`, `module.workbook`, `module.timeline`, `module.entities`.

Steps G-1 to G-3 are done, 2026-12-22, uncommitted. Step G-4 waited for the
control layer of WS-C and was done on 2026-12-24, at the start of WS-K, which
depends on every other workstream. It is recorded after the checks below.

| Step | What was built |
| --- | --- |
| G-1 | `genericMutationControlModel.ts`: the kind of control depends only on the field. The branch that gave Timeline text a three-row textarea on a form is gone; source-preserving text (`timeline_visible_text_v1`) is multiline on every surface. A third surface, `property`, is the Inspector's compact row: the cell's one-line control in a form field's box. `rows` and the numeric input type follow the surface. |
| G-2 | `WorkbookInspectorSavedDetails.tsx` gives a field's value cell to its editor and drops the field's read actions while it is attached; `inspectorFieldLayout` is the one rule for a compact row or a narrative, used by the saved value, the editor and the edit control. `WorkbookInspectorDetails.tsx` builds the editor as one group in that cell: the control, then Update and Close editor, then the unsaved-change region, feedback and retained-draft commands. The group's boundary is an outline, which takes no room. A compact control's box is as tall as a field action at any line height, and its command line is held to that height. Textareas in an attached editor size to their content, with a three-line floor in a narrative row. |
| G-3 | Enter submits in a compact row when it is pressed in the field's control: not with Shift, Alt, Ctrl or Meta alone, not during composition, not in a native select, and not on a command. It uses the grid adapter's `gridEditorDepartureChord`. Shift+Enter inserts a line break in a multiline control. Ctrl/Cmd+Enter and Update submit everywhere; a narrative row keeps Enter. The group is named `<field> editor` until the draft store holds a draft, then `Unsaved change: <field>`, with the title, the accepted value, the explanation and `Discard draft`. A text box holding a draft has Design's dashed caution border. |

Checks:

| Command | Run | Result |
| --- | --- | --- |
| `make format`; `make lint CHECK=types`, `frontend`, `frontend-boundary`; `make generate` after the two catalog rows; `make source-check CHECK=schema`, `generated`, `catalog` | no run identifier kept | Pass, on the final sources. |
| `make test-slice OWNER=web.workbook`, the unit slice | `ifb-g-unit-web-workbook-20261222a`, `ifb-g-unit-web-workbook-20261222b` | Pass, 352 rows, on the first build and on the final sources. |
| Seven inspector unit rows on the final sources, with the new `web.workbook.regression.inspector_editor_in_place` | `ifb-g-unit-20261222c` | Pass. |
| New browser row `module.workbook.browser.inspector_editor_in_place`, with the two functional rows repaired in §2.14 | `ifb-g-browser-20261222e`, `ifb-g-browser-20261222f` | Pass. |
| The Enter rule switched off | `ifb-g-mut1-unit-20261222a`, `ifb-g-mut1-browser-20261222a` | Both new rows fail as intended. |
| The line-break row removed from the chooser | `ifb-g-mut2-unit-20261222a`, `ifb-g-mut2-browser-20261222a` | `web.workbook.regression.generic_mutation_controls` and the new browser row fail as intended; the write holds `Ana Li Jrsecond line`. |
| `make browser-e2e SUITE=functional` | `ifb-g-functional-20261222a`, then `ifb-g-functional-20261222b` | First build: 459 passed, 2 failed (§2.14). Final sources: pass, 461 rows. |
| `make browser-e2e SUITE=accessibility` | `ifb-g-accessibility-20261222a`, `ifb-g-accessibility-20261222b` | Pass, 60 rows, both. |
| `make browser-e2e SUITE=stateful` | `ifb-g-stateful-20261222a`, `ifb-g-stateful-20261222b` | Pass, 59 rows, both. |
| `make browser-e2e SUITE=visual` | §12.7 | Two goldens refreshed. |

The wider suites ran because the editor is shared by every surface's
Inspector. Both mutated files were restored from copies and their hashes
checked. No `make check` or `make ci` was run.

What the new browser row proves on Timeline's Analyst field, at the
Inspector's minimum width: one activation of Edit puts the control where the
value was, within 1 px of its inline start, and no field row moves or changes
height by more than 1 px; no `Unsaved change` text exists until a character
is typed; Enter sends exactly one write; the rows are where they were once the
receipt is dismissed, and again after Escape, which returns focus to Edit;
Shift+Enter inserts a line break that is written exactly and survives a later
edit; and in Activity Synopsis, Enter adds a line and Ctrl+Enter submits.

G-5's criteria still open: the two items of §2.14 that keep the saved row
from matching the read row while a receipt shows. The action column's width
is met since step G-4.

**Step G-4, 2026-12-24, uncommitted.** Done at the start of WS-K on the
maintainer's "Start WS-K".

| Part | What was built |
| --- | --- |
| Icons | `copy_value` and `edit_field` join the registered meanings of the icon map, with their registry contexts. |
| Field actions | In `WorkbookInspectorSavedDetails.tsx` and `WorkbookInspectorDetails.tsx`, Copy and Edit are `IconButton`s named `Copy <field>` and `Edit <field>`, with the name as tooltip (Design §12.4, §3.11). `Manage`, `Resume draft` and `Review draft` keep their labels, as "every other field action" does. |
| Baseline | An icon button had no text baseline, so beside a line of text it sat 3.1 px off that line. One rule of the control layer gives every icon button an empty label's line box, first in order and taking no inline room. Field rows keep their height and their text position. |
| Guides | `apps/web/src/shared/README.md` and `apps/web/src/workbook/inspector/README.md`. |

| Check | Run | Result |
| --- | --- | --- |
| `make format`; `make lint CHECK=types`, `frontend`, `frontend-boundary`; `make generate`; `make source-check CHECK=catalog`, `generated`, `schema` | no run identifier kept | Pass on the final files. |
| Unit slices: `package.ui`, `web.application`, `web.workbook` | `wsk-unit-ui-20261224c`, `wsk-unit-app-20261224a`, `wsk-unit-workbook-20261224a` | Pass: 13, 100 and 353 rows. |
| `module.workbook.browser.inspector_editor_in_place` with the new checks: both actions carry their icon, name and tooltip, measure at least 28×28 px, sit within 1 px of the value's line, and their column is no wider than two targets and their gap | `wsk-rows-20261224c` | Pass. |
| The same row without the baseline rule | `wsk-row-nostrut-20261224a` | Failed as intended: 3.1 px off the value's line. |
| `web.design.browser.control_layer_pointer_states` | `wsk-pointer-20261224c` | Pass. |
| Accessibility and stateful suites | `wsk-accessibility-20261224b`, `wsk-stateful-20261224b` | Pass: 60 and 59 rows. |
| Functional suite | `wsk-functional-20261224b` | 465 passed, 1 failed: `module.workbook.browser.inspector_subject_retention` asserted the text `Copy` on the button. It now asserts both icons and the target size, and passes (`wsk-rows-20261224c`). The suite was not repeated. |
| Visual suite, golden refresh and two ordinary passes | §12.13 | 17 goldens replaced; 56 rows passed in each pass. |

The three suites other than visual ran on a first form of the baseline rule
whose line had zero height. That form put row text 1 px lower than the
goldens, because Chromium rounds a zero-height line differently from a
label's. The final rule uses the label's own line height. Only that
declaration changed after those suites.

Not covered: the value reader's `Copy` keeps its label; Design allows an icon
there and does not require one. No capture shows a disabled Edit icon.

Tests that named the editor or its command moved to the new names: the group
is `<field> editor` before a draft exists, and Close editor is found by
`Close editor for <field>`.

### 7.8 WS-H steps

- H-1. Change the default label; update the tests that assert the old one.
- H-2. Apply the order and the fixed allocation; add the position rows.
- H-3. Give each view-bar command its registry icon; set the incident-bar
  tones.
- H-4. Give the browsing strip under the grid one content position (§2.8).
  Lay its controls out in a box whose block size does not depend on how the
  browser stretches a `fieldset`, then refresh the captures that hold the
  strip. At least 85 goldens show its `Refresh` label today.

Rows: `web.workbook`, `module.workbook`, `module.savedviews`, `web.design`.

**Status, 2026-12-23: H-1 to H-4 are done on the maintainer's "Start WS-H".
Nothing is committed.** The measurements and findings are in §2.22 and the
refresh in §12.9. On the maintainer's re-sent principles the bar has one
owner of its order, the old label and the growing view group are removed
with no fallback, and the strip has a box of its own instead of an offset.

| Step | What changed | Where |
| --- | --- | --- |
| H-1 | The default label is `Base surface` in the selector, its option, its status sentence and the saved-view panel's title. No `Unsaved view` string remains outside `docs/`. | `SavedViewBrowser.tsx`, `SavedViewActionPanel.tsx`, `workbookViewBarWorkingSet.ts`; four test files |
| H-2 | `WorkbookViewBar` owns the order: a leading group, one flexible gap, a trailing group. It takes Find and Clear contents as bindings; Timeline and the entity surfaces no longer place them. The view group takes its band's size and never grows with the name. The leading group gives way in a set order under pressure (§2.22). | `WorkbookViewBar.tsx`, `TimelineWorkbookViewBarRegion.tsx`, `EntityWorkbookSurface.tsx`, `ActiveSurfaceSavedViewSelector.tsx`, `WorkbookGroupControl.tsx`, `WorkbookGridControls.tsx` |
| H-3 | Six registry rows gained glyphs and sites: `sort`, `group`, `columns`, `return`, `saved_view`, `inspect_value`. Lifecycle and presence are `{typography.metadata}` information. `More views` and `Surfaces` are quiet. Recovery's tone was already that of Work and Commands since WS-C; the row now holds it. | `icons.tsx`, the five control files, `WorkbookWorkPanel.tsx`, `workbookShellStyles.ts`, `WorkbookShellTopBar.tsx`, `SystemViewSwitcher.tsx` |
| H-4 | The browsing strip's controls are laid out in a plain block inside an unstyled `fieldset`. | `WorkbookQueryBrowsingControls.tsx` |

The new browser row `module.workbook.browser.bars_order_position_and_tone`
(`apps/web/e2e/workbook-bars.spec.ts`, four titles) is the D-AC-035
shell-control test: the whole order with one icon and one label per command
on four surfaces; equal offsets on Timeline, Hosts and Decisions at 1440 px
and 1280 px, with a long view name and under text spacing; the three
incident-bar tones and the two information items; the strip's centre on four
surfaces across a resize.

**Verification, on the final files unless stated.**

| Check | Result |
| --- | --- |
| The bars row against the code before the change, run `wsh-red-20261223a` | Failed all four titles, as intended (§2.22) |
| The bars row, run `wsh-bars-20261223r` | Pass |
| Seeded failures: yield off (`wsh-mut-valve-20261223g`), picker by flex basis (`wsh-mut-picker-20261223m`), text spacing before the repair (`wsh-spacing-red-20261223o`) | Each fails the check it should |
| `make test-slice OWNER=web.workbook` | 353 passed |
| `web.application` (100), `module.timeline` (32), `module.workbook` (26) and `module.savedviews` (1) unit rows | Pass; run before the picker and text-spacing repairs |
| `make browser-e2e SUITE=functional`, run `wsh-functional-20261223h` | 466 passed; before the two repairs |
| `make browser-e2e SUITE=stateful`, run `wsh-stateful-20261223h` | 59 passed; before the two repairs |
| `make browser-e2e SUITE=accessibility`, run `wsh-accessibility-20261223h` | 59 passed, 1 failed on a test race (§2.22), repaired and passing alone |
| The two saved-view accessibility rows that check the bar under text spacing, run `wsh-a11y-views-20261223r` | Pass |
| `make browser-e2e SUITE=visual`, twice after the last refresh | 56 passed in each (§12.9) |
| Fixture-registry row; `make source-check` for `catalog`, `generated` and `schema` | Pass |
| `make format`; `make lint` for `types`, `frontend` and `frontend-boundary`; `make lint-markdown` | Pass |

The functional and stateful suites and the whole accessibility suite were
not repeated after the two repairs, which change style rules of the Group
control and the leading group only. No `make check` or `make ci` was run, and
no seeded review session.

**Open after WS-H.**

- The view group gives way under text spacing near 1280 px, which §7.1 does
  not allow for (§2.22). The sentence is drafted there, not in Design.
- The order in which the group's parts give way is not in Design (§2.22
  holds a draft sentence).
- Whether the footer should carry the `Review recovery` action instead of
  the notice that repeats its status text is a Design question, unchanged.
- Goldens that passed unchanged were not compared strictly, so some may
  still show `More views` in its old box within the comparison's tolerance
  (the six status-strip captures are the likely ones).
- `--ct-layout-viewBarSavedViewMaxInlineSize` is used by one control outside
  the bar and was left.

**One size in every band, 2026-12-23.** On the maintainer's "Widen to
15rem" the view group is 15rem in the narrow and compact bands too (§2.22;
Design 0.11.1; refresh in §12.10). This closes the open item on the name's
room. Changed: `docs/design.md`, `docs/spec/J_adoption_records.md`,
`contracts/design/tokens.v1.json` and its generated module,
`WorkbookViewBar.tsx`, `ActiveSurfaceSavedViewSelector.tsx`,
`workbook-bars.spec.ts`, and the components source guide.

| Check | Result |
| --- | --- |
| The bars row against the code before, run `w15-size-red-20261223s` | Failed as intended on the two band sizes and the default label |
| The bars row with the group's floor removed and the frame unchanged, run `w15-bars-20261223t` | Failed under text spacing at 1280 px |
| The bars row on the final files, run `w15-bars-20261223u` | Pass |
| `make test-slice OWNER=web.workbook`; `make test-slice OWNER=package.ui` | 353 and 13 passed |
| `make browser-e2e SUITE=functional`, `accessibility` and `stateful`, runs `w15-*-20261223v` | 466, 60 and 59 passed |
| `make browser-e2e SUITE=visual` before the refresh, run `w15-visual-20261223v` | 41 passed, 15 failed on 34 pixel comparisons, all in the narrow and compact bands |
| `make browser-e2e SUITE=visual`, twice after the refresh | 56 passed in each |
| Fixture-registry row; `make generate`; `make source-check` for `catalog`, `generated` and `schema` | Pass |
| `make format`; `make lint` for `types`, `frontend` and `frontend-boundary`; `make lint-markdown` | Pass |

The three suites that were not repeated after the two repairs of WS-H ran
here on the final files. No `make check` or `make ci` was run, and no seeded
review session.

**What gives way inside the group, 2026-12-23.** On the maintainer's "Run
and fix it" and "Give the name room in that state" (§2.22; refresh in
§12.11). Changed: `ActiveSurfaceSavedViewSelector.tsx`,
`SavedViewBrowser.tsx`, `workbook-bars.spec.ts` and the components source
guide.

| Check | Result |
| --- | --- |
| The bars row with a modified view added, run `mod-red-20261223x` | Failed: `Columns` 1.7 px over `Clear contents` under text spacing at 1280 px |
| The bars row with the track layout, run `mod-green-20261223y` | Pass |
| The bars row with the name-room check, run `name-red-20261223ab` | Failed: 28 px and 0 px for the 48 px needed |
| The bars row on the final files, runs `name-green-20261223ac` and `mod-bars-20261223ae` | Pass |
| `make test-slice OWNER=web.workbook`; `make test-slice OWNER=module.savedviews`, runs `mod-*-20261223ae` | 353 and 27 passed |
| `make browser-e2e SUITE=visual` before the refresh, run `mod-visual-20261223ae` | 55 passed, 1 failed on one comparison, the intended one |
| `make browser-e2e SUITE=visual`, twice after the refresh | 56 passed in each |
| Fixture-registry row; `make source-check` for `catalog`, `generated` and `schema` | Pass |
| `make format`; `make lint` for `types`, `frontend` and `frontend-boundary`; `make lint-markdown` | Pass |

The functional, accessibility and stateful suites were not repeated: the
change is the layout inside the selector, whose own rows are the saved-view
slice. No `make check` or `make ci` was run, and no seeded review session.

### 7.9 WS-I steps

- I-1. Agree replacements with the maintainer for these strings, then apply
  them: "N records loaded; end of current results." and its two variants;
  "Open confirmed saved view"; "Use Notes, Task Requests, Decisions, or saved
  views for durable investigative intent."; "N commands. Page 1 of 1."; the
  Filters messages shown before input.
- I-2. Apply the Commands paging and Filters validation changes.
- I-3. Add the shared timestamp formatter and remove the local ones.
- I-4. Change Timeline editor names; move affected tests to stable selectors.
- I-5. Make the directory title open the incident; apply the dock width if
  D-11 is approved.
- I-6. Give the contextual-creation captures the `evidence-inspector-edited-at`
  normalization rule that `evidence-affordance-states` has, so the inspector's
  `Edited` value has one width in every run (§2.8). Done on 2026-12-22, ahead
  of the workstream: six captures carry the rule and no golden changed
  (§12.3).
- I-7. Found on 2026-12-22 (§2.13). Done for `Updated` on the maintainer's
  "Add the rules": the inspector marks `decision.updated_at` as generated
  metadata, and the two review captures of
  `module.workbook.visual.decision_supersession_review_recovery` carry the
  rule `decision-inspector-updated-at` (§12.6). Open:
  - `Owner` has no rule. The field is writable, so Design's capture contract
    ("ISO- or UUID-shaped source text is not generated metadata") and the
    capture helper treat its value as source content. The measured risk is
    one desktop run in about 1,300 (§2.13). The remedies are a product change
    (show the member's label, finding 7 of the review) or a maintainer
    decision that member identifiers are account-attribution metadata.
  - The read-only system timestamps of twelve other views (`Updated`,
    `Edited`, `Created`, `Closed`) carry no marker, so no receipt lists them.
    Which captures mount them is not assessed.

Rows: `web.workbook`, `web.application`, `module.workbook`, `module.timeline`.

**Status, 2026-12-24: I-1 to I-5 are done on the maintainer's "Start WS-I".
Nothing is committed.** The findings are in §2.23 and the refresh in §12.12.
The strings of I-1 were applied before the agreement the plan called for;
the maintainer accepted them as they stand on 2026-12-24 ("Accept the
strings"), which closes I-1. Step I-7 stays open
(§2.23). On the maintainer's re-sent principles the strip's sentence has one
owner that tests do not read, the filter forms share one feedback rule with
one notion of a value already entered, the lists share one timestamp module
with the old formatters removed, and the dock width has one number.

| Step | What changed | Where |
| --- | --- | --- |
| I-1 | The strings of §2.23. The browsing strip's sentence comes from `workbookBrowsingStatus` with its facts as attributes; 80 browser and 21 unit assertions read the facts. | `WorkbookQueryBrowsingControls.tsx` and its test, `e2e/support/workbook/browsingStatus.ts`, 14 specs, `SavedViewRecovery.tsx`, `WorkbookWorkPanel.tsx`, `WorkbookCommands.tsx` |
| I-2 | Commands shows paging and its position only past one page. Both filter forms state what the draft needs as a hint until the value was entered, then as an error. | `WorkbookCommands.tsx`, `useFilterDraftFeedback.ts` (new), `WorkbookFiltersControl.tsx`, `WorkbookCandidateQueryControl.tsx`, `workbookGridControlStyles.ts` |
| I-3 | One list timestamp, UTC to the second, with the complete value as `datetime` and tooltip; History adds the numeric offset. Five local formatters removed. The audit tables' details gained `Occurred`. | `shared/listTimestamp.tsx` (new), `IncidentLanding.tsx`, `LandingAdminDisplay.tsx`, `WorkbookHistoryPresentation.tsx`, `ReportingPanel.tsx`, `DeckRow.tsx`, `deckListRequests.ts`, `ExportPanel.tsx`, `DeploymentAuditPanel.tsx`, `IncidentMembershipAuditPanel.tsx`, `tools/frontend_visual_normalization.json` |
| I-4 | A Timeline cell editor is named by its field and the row's saved synopsis, or `new row`; no name inside the grid holds a UUID. | `timelineRowModel.ts`, `useTimelineScalarRenderers.tsx`, `TimelineCollectionCell.tsx`, six specs |
| I-5 | The directory title opens its incident. The 1024 to 1279 px dock takes `{layout.inspectorMaxWidth}`; `inspectorOverlayWidthCssPx` is removed. | `IncidentLanding.tsx`, `landingAdminStyles.ts`, `designTokens.ts`, `WorkbookSurfaceLayout.tsx` |

New checks sit inside registered titles, except the unit title `states the
row count and what the analyst can do next`, which is added to the catalog
row `web.workbook.regression.query_browsing_controls`. Two new source files
are in the ownership manifest. The source guides of `query`, `commands`,
`components`, `inspector/presentation`, `timeline/models`, `app` and
`shared` are updated.

| Check | Result |
| --- | --- |
| Unit rows of eleven owners, runs `wsi-unit-*-20261223a` | 615 passed, 2 failed in `web.workbook`: a stored invalid filter opened for editing showed no error, and a second test paged Commands through an absent control (§2.23) |
| The rows of the four affected unit files after the repair, run `wsi-unit-fix-20261223b`; `make test-slice OWNER=web.workbook`, run `wsi-unit-20261223e` | 5 passed; 353 passed |
| The nine browser rows that carry the new checks, runs `wsi-t-*-green-20261223c` | 8 passed, 1 failed on a History assertion that still expected the old time |
| The same rows and four unit rows with six changes switched off, runs `wsi-t-*-red-20261223d` | Each failed at its assertion: the directory's time, the editor name (three rows), the dock's 460.8 px, the Filters hint, History's time, Commands paging, the strip's continuation during a read. The directory's title and target-size assertions follow the time assertion and were not reached |
| `make browser-e2e SUITE=functional` and `accessibility`, runs `wsi-*-20261223e` | 466 and 60 passed |
| `make browser-e2e SUITE=stateful`, run `wsi-stateful-20261223e` | 58 passed, 1 failed: `module.workbook.browser_stateful.query_recovery_focus`, two assertions on `Retrying records…`. Repaired; the row passed, run `wsi-recovery-20261223f` |
| `make browser-e2e SUITE=visual` before the refresh, run `wsi-visual-20261223e` | 27 passed, 29 failed on 103 pixel comparisons, all intended (§12.12) |
| `make browser-e2e SUITE=visual`, twice after each of two refreshes | 56 passed in each of the four |
| History's two unit files, its browser row and the harness row that rewrites its time, after the offset correction, runs `wsi-history-*-20261224h` and `wsi-harness-row-20261224h` | Pass |
| `make browser-e2e SUITE=stateful` on the final files, run `wsi-stateful-final-20261224i` | 59 passed |
| Fixture-registry row; `make generate`; `make source-check` for `catalog`, `generated` and `schema` | Pass |
| `make format`; `make lint` for `types`, `frontend` and `frontend-boundary`; `make lint-markdown` | Pass |

I ran the four suites because the strip's sentence, the editor names, the
list timestamp and the dock width appear on every surface. The functional
and accessibility suites ran before three later corrections (the status
marker with its two assertions, the title's inset, History's offset) and
were not repeated; the rows of each correction were. No `make check` or
`make ci` was run, and no seeded review session.

Not covered:

- Commands with nine entries and with twenty-one are unit checks; no
  browser row opens Commands with more than one page.
- The candidate query form's hint has no browser assertion of its own; the
  row that fills an invalid timestamp there passes.
- No capture shows the Filters hint, Commands, or a directory title under
  hover or focus.
- The History list's accessible name and text were checked on Timeline
  only.
- The name of a collection cell's editor on a saved row has no assertion of
  its own: with the name switched back to the identifier, the collection
  row `module.timeline.browser.collection_chips_disclose_exact_members`
  still passed, because it names the creation row only.

### 7.10 WS-J steps

- J-1. Add the actions to the versioned schema and the dispatch, with the
  observation-context fields.
- J-2. Update the review skill's action list.
- J-3. Move the action request example in the
  [design readiness guide](../guides/cartulary_browser_design_readiness_workflow.md)
  from v4 to v5 in the same change, so the guide matches the harness.

Rows: the harness rows that cover the review interface, run by row.

**Status, 2026-12-24: J-1 to J-3 are done on the maintainer's "Start WS-J".
Nothing is committed.** The findings are in §2.24. Its one question is
answered: REQ-417 is narrowed to the two fields that exist.

| Step | Result |
| --- | --- |
| J-1 | `cartulary.ui_review_action.v5` adds `hover` (`target`) and `hold_writes` (`held`); `cartulary.ui_review_bundle.v5` adds `pointer` and `writes_held` to the observation context. The v4 schemas are removed with no reader. Five referring schemas keep their versions and point at v5. `write-hold.mjs` owns the hold; `browser.mjs` dispatches both actions and parks the pointer; `browser-observation.mjs` records the two fields. Validators, schema IDs, the task surface and the render index come from `make generate`. |
| J-2 | The review skill and its live-review reference describe both actions, what ends a hold and what a capture records; the artifact reference names bundle v5. |
| J-3 | The readiness guide's example and its statement of the action contract are at v5. |

| Check | Result |
| --- | --- |
| `make test-slice OWNER=harness.browser`, nine review rows (`wsj-all-20261224d`): contract, lifecycle, artifacts, execution, presentation, workflow, the two seeded integration rows and the native review unit row | 9 passed |
| Fourteen seeded failures against the lifecycle and artifacts rows (`wsj-red-*-20261224b`, `wsj-red-*-20261224c`) | Each fails the check written for it; one needed a tighter check first (§2.24) |
| `make source-check CHECK=schema`, `CHECK=generated`, `CHECK=catalog`; `make lint CHECK=scripts` | Pass on the final files |
| Seeded review (`.cartulary/test-results/20261224T065623Z-p2116283`, closed, cleanup complete) | See below |
| `make lint-markdown` | Pass |

The seeded review, as the editor at 1440×900:

- **Hover.** `New incident` at rest: context `parked`, background
  `rgb(250, 204, 21)`. After `hover`: context `hovering`, background
  `rgb(253, 224, 71)`, in the computed style and in the image.
- **Hold.** With writes held, the first Timeline row's Analyst cell was
  edited and Enter pressed. The key's own observation names the second
  row's Analyst cell as focused. The capture's context says `writes_held`
  true; the first row's cell shows the new value with its pending marker,
  and the accessibility text reads "Pending Analyst". No `PATCH` is in the
  network records.
- **Release.** After `hold_writes` false the `PATCH` is recorded with status
  200, the marker is gone and the context says `writes_held` false.
- **Another actor.** A hold followed by `authenticate` gave a capture with
  `writes_held` false.

This meets the validation of G-11.

Not covered:

- The bounds ran at 2 responses and 1.5 seconds through the same code; the
  default bounds are asserted as values, and a hold was not left for 120
  seconds.
- A session stopped with a hold in force was not run. The hold's timer does
  not keep the process alive.
- No check sends a v4 request through the public command. The contract row
  proves the schema refuses it, and the native owner validates with that
  schema.
- No `make check` or `make ci`, by the workstream's own rule. `make
  test-slice SUITE=beyond-check` was not run: no cache closure, read
  boundary or unit launch changed. The generated schema registry is in the
  key of many units of other owners; none of those was run.

### 7.11 WS-K steps

- K-1. Repeat the WS-A review on the changed build, with the hover and hold
  actions, and compare against the baseline for each finding.
- K-2. Walk Network Analysis, Report builder and administration once, since
  the control layer changed them. New findings go to a new tracker.
- K-3. Assess `acceptance.tsv` of the UI/UX digest in this tracker: `PASS`
  with evidence or a justified `N/A` for every row.
- K-4. Run one `make check`. The reason for a broad run is that the control
  layer and the departure change reach most browser cohorts, which targeted
  rows cannot cover together.
- K-5. Complete §8 and §11.

Started on 2026-12-24 on the maintainer's "Start WS-K". WS-K depends on every
other workstream, and step G-4 of WS-G was the one step not done, so it was
done first (§7.7, §12.13).

**Steps K-1 and K-2.** Done; the record is §2.25 and the
[other surfaces findings](other-surfaces-review-findings-tracker.md).

**Step K-3: acceptance rows of the interface refactor digest, for the whole
effort.** The per-workstream tables of §7.4 to §7.9 hold the detail; this is
the assessment at the end. No row is `BLOCKED`.

| Row | Assessment |
| --- | --- |
| A001 Authority | PASS. Each behaviour change maps to an adopted unit of §6: departure and cell state to IF-1 to IF-3; the control layer and colour scheme to IF-4 and IF-5; the cell box, boundaries and pattern to IF-6; the new row to IF-7; inspector editing and icon actions to IF-8 and IF-9; the bars to IF-10 and the Appendix J entry "View-bar group size"; Commands paging, wording and the dock width to IF-11 to IF-13; the review interface to IF-14 and "Review hold reporting". The rules built without an adopted sentence are listed under criterion 3 of §8; none contradicts adopted text. |
| A002 Scope | PASS. Each gap of §3 records remediation, rationale, benefit, compatibility, risk and validation. The structural owners are the control layer (one attribute contract, stylesheet, component set and icon map in place of three systems), the cell-write projection, the view bar's one order, the row-count status, the list timestamp, the text-area mapping and the inspector's reading position. Retirements are explicit in G-1 to G-3 and in §7.10 (review interface v4). |
| A003 Repository state | PASS. `main` at `bdba8f636`; 742 changed paths, uncommitted, of which 258 are goldens and 446 are outside documentation; another session's tracker is in the tree and untouched. Source guides were read and updated, new files are in `tools/frontend_source_ownership.json`, and `make lint CHECK=frontend-boundary` passes. |
| A004 Tokens | PASS. Sixteen hover and pressed variables entered through `contracts/design/tokens.v1.json` and generation; three band tokens became one. Design's front matter and the contract each hold 211 variables and differ by the same five and five names as at `bdba8f636`. `make lint CHECK=frontend` passes. |
| A005 Theme | PASS. Only `dark_graphite`; it now declares its colour scheme (IF-5). No palette was added. |
| A006 Density | PASS. The cell box is one rule per density (§7.4); in the final review row numbers and text share one centre at compact and default. |
| A007 Creation | PASS. Only the new row's place and paint changed (IF-7). Creation capabilities, fields and policies are untouched, and the creation rows pass. |
| A008 Responsive | PASS. The bars row asserts order, size and separation at 1440, 1280, 1024 and 768 px and under text spacing; the dock width comes from the token; the final review repeated three bands. |
| A009 Overflow | PASS for what the effort changed: grid and inspector scroll inside the shell, a focused cell stays in view when the grid loses height (§2.17), and the status strip and account navigation are reachable at three bands. Network Analysis clips `More views` in the committed code; that is finding N-1 of the other surfaces tracker and outside this effort. |
| A010 Inspector | PASS. The editor attaches in place and keeps explicit submission (D-3); the rows for blur, Tab, Escape, Resume and Discard pass unchanged. |
| A011 Continuity | PASS. A focus return does not scroll the grid (§2.12); a late rejection moves no focus, selection or scroll (§7.6); a pressed inspector command keeps its place (§2.18); an edit keeps untouched line endings (§2.17). |
| A012 Transactions | PASS. No change to how a `client_txn_id` is made or to the queue's captured request; departure waits for queue admission only. |
| A013 Acknowledgement and recovery | PASS. A departed cell is marked from admission to acceptance; a late rejection marks the cell, is announced once and is reachable from the status strip and Recovery. Retry and Discard are unchanged. |
| A014 Editing | PASS. Single-click editing, Enter, Tab, Escape, paste and retained drafts hold through refusal and rejection; all ten Timeline text fields keep line breaks (§2.15). |
| A015 Conflict | PASS. The conflicted cell is the locus, with the saved value and the draft apart (§7.6, §12.4). |
| A016 Query data and interaction states | PASS. The row-count status is one function with a stable attribute per state (§2.23). Rows kept after a failed refresh are cued by the stale notice alone, by the maintainer's "Leave it". |
| A017 Refresh and authorization scope | PASS. A write paused for reauthentication stays pending, and a 401 or 403 is not reported as accepted (§7.6). Account scope is untouched. |
| A018 Evidence | N/A. No Evidence lifecycle, overlay or preview state changed. Its controls took the layer's paint, and its visual rows pass. |
| A019 Accessibility | PASS. Icon buttons carry their §3.11 names and tooltips; a pending cell has `aria-busy`; a rejection has one assertive announcement; the layer honours reduced motion; the accessibility suite passes. Forced colours and right-to-left rendering were not checked. |
| A020 Components | PASS. The component-state row drives hover, press, disabled and loading on every family and tone of the layer; the bars row covers long names and text spacing. |
| A021 Virtualization | PASS for what ran: the grid adapter's unit rows and the Timeline virtualization and measurement rows pass. The new row is the adapter's draft row, not a data row. |
| A022 Visual fixtures | PASS. Every refresh is in §12 with its review, run and two ordinary passes; capture settings are unchanged; the registry row passes. Goldens that pass while stale within tolerance are named in §7.3. |
| A023 Selectors | PASS. New checks select by the layer's control attributes, semantic icon IDs, field keys and the shared test IDs; 78 browser assertions moved from text to the row-count attributes. |
| A024 Test authority | PASS. Of the 446 changed paths outside documentation and goldens, none reads `docs/`, a README or a Markdown file. |
| A025 Generated artifacts | PASS. Fifteen generated paths changed, all through `make generate` or the golden update target; `make source-check CHECK=generated` passes. |
| A026 Authority and compatibility | PASS. No route, schema, field, storage or wire format of the product changed. The review interface moved to v5 and v4 was removed with no reader. Nothing is kept for compatibility. |
| A027 Handoff | PASS. §8, §9, §11 and §12 of this file. |

**Step K-4: the broad run.** The reason for it: the effort's 742 changed
paths reach 246 of the 408 `check` units and 784 further rows that only `ci`
runs, most of them browser rows, because the control layer and the departure
change sit under every surface; and three of the four browser suites last ran
before the final baseline rule of step G-4. The order is the repository's
end-of-effort recipe, without a `ci` run.

| Check | Run | Result |
| --- | --- | --- |
| `make test-affected` for `check` and for `ci`, compared by rows | no run | `check`: 246 of 408 units, 1,809 rows. `ci`: 358 of 547 units, 2,593 rows; 784 rows are in `ci` only. |
| `make test-slice SUITE=beyond-check` | `wsk-beyond-20261224a` | Pass: 794 rows, 1,172 s. It held 754 of the 784. |
| The 30 rows it did not hold | by owner, below | 19 are standing operations (`shell_command`, `closure_unknown`) that the change does not reach and only `ci` runs. 11 are reached through regenerated schema validators and `schema_generated.go`. |
| Those 11 rows, one `make test-slice OWNER=… ROWS=…` per owner: `harness.browser` (5), `harness.release` (3), `harness.command_surface`, `harness.evidence_accounting`, `harness.test_catalog` | `wsk-left-<owner>-20261224a` | Pass: 5, 3, 1, 1 and 1 rows. |
| `make check` | `wsk-check-20261224a` | Pass: 2,086 rows, 484 s. |

Not run: `make ci`, `make release-check`, and rows that only `release-check`
runs, which are outside both affected sets.

**Step K-5.** §8, §9 and §11 are completed below.

## 8. Completion criteria

1. Every decision in §4 has a recorded outcome.
2. Every approved unit in §6 is adopted with an Appendix J record, and
   `make lint-markdown` reports zero findings. Met on 2026-12-21, apart from
   the IF-6 freeze sentence of step D-6.
3. Each gap's validation row in §3 passes, or the gap is closed by a decision
   that withdrew it.
4. The retirement lists of G-1, G-2 and G-3 are proved by the stated
   `git grep` commands.
5. Golden refreshes are recorded per the visual golden guide.
6. The final rendered review shows each of the eight findings resolved or
   names what remains.
7. The digest's acceptance rows are assessed with no `BLOCKED` row.
8. One `make check` passes, with any failure traced to its cause.

### 8.1 Assessment, 2026-12-24

| Criterion | State | Evidence and what remains |
| --- | --- | --- |
| 1 | Met | D-1 to D-13 were decided by "Accept all" on 2026-12-21 and each is built: D-1, D-2 and D-13 in WS-F; D-3 and D-4 in WS-G; D-5 and D-6 in WS-C; D-7 in WS-D; D-8 in WS-H; D-9 to D-11 in WS-I; D-12 in WS-J. |
| 2 | Met | IF-1 to IF-14 under the Appendix J ledger row "Workbook interaction feedback IF-1 to IF-14"; the IF-6 freeze sentence applied in WS-D; two later amendments, "View-bar group size" (Design 0.11.1) and "Review hold reporting". Step B-4 is complete: `contracts/design/tokens.v1.json` holds the hover and pressed variables and the one view-group size, `contracts/design/presentation.v2.json` holds `terminal_replay_failure`, and the review schemas are at v5. |
| 3 | Met with five named remainders | The table of §8.2. |
| 4 | Met with two named remainders | G-1: the grep finds two Core 03 lines (create folding, and a failed refresh after acceptance), neither about cell departure. G-2: one hit, an assertion in `packages/grid-adapter/src/index.test.tsx` on the adapter's generic row-state class, which has no style rule and no product caller (§7.6). G-3: `lucide-react` is imported by the icon map only, `ct-motion` is in the control stylesheet, and the one retired name left is the Report builder's `ToolButton`, kept as that surface's component over the layer (§7.3). |
| 5 | Met | §12.1 to §12.13, each with its trigger, extent, review, refresh run and two ordinary passes. |
| 6 | Met | §2.25: six findings resolved, the bars resolved as adopted with two remainders, the inspector partly resolved. |
| 7 | Met | §7.11, step K-3: 26 rows `PASS`, one `N/A`. |
| 8 | Met | §7.11, step K-4. |

### 8.2 Gap validation rows

| Gap | State | What remains |
| --- | --- | --- |
| G-1 Departure waits for the server | Pass | Nothing. The rows of §7.6 and the held writes of §2.25. |
| G-2 A queued or rejected write is not marked | Pass | The grep hit of criterion 4. |
| G-3 Pointer states have no owner | Pass | The pressed state was checked by the component-state row, not by eye. |
| G-4 Add row has no visible result | Pass | Nothing. |
| G-5 Inspector editing is a form per field | Pass except one clause | The fields below move once a draft exists and while a change notice shows (§2.14, items 1 and 4). Design forbids dismissing the notice implicitly, so closing this needs a Design decision. |
| G-6 Read and edit use different cell boxes | Pass | Nothing. |
| G-7 Boundaries and patterns | Pass | Nothing. One pattern remains, for the selected range. |
| G-8 Bars | Pass | The two remainders of §2.25, both as Design has them. |
| G-9 Wording, values and names | Pass for the agreed strings | About 120 other lines use `confirmed` against Design §12.8 (§12.12); the Decisions inspector shows a member identifier for `Owner` until the server sends a label (step I-7); Commands above one page is asserted by a unit row only. |
| G-10 Theme and small items | Pass | The Soft wrap checkbox was not opened in the final review; a row checkbox renders dark. |
| G-11 Review tooling | Pass | TH-HARNESS-AC-230 keeps the words "is reported"; the narrowed sentence defines that report. |

### 8.3 Open at handoff

Decisions that were asked or reported and not given:

- The disabled ink: the layer uses the subtle ink, Design §12.2's table cell
  says tertiary (§7.3).
- Whether the Report builder's ribbon toggles are tabs (§7.3).
- Which cell takes focus when an inspector opened from another row's menu
  closes (§2.12).

Rules that are built and have only a draft sentence in this file, not in
Design or the harness specification. None contradicts adopted text:

- A focus return does not scroll the grid (§2.12; no sentence drafted).
- The disclosure region moves no row, and a focused cell stays in view when
  the grid loses space (§2.17).
- A pressed inspector command keeps its place (§2.18).
- The view bar's yield order under text spacing, and the order in which the
  surface/view group's parts give way (§2.22).
- The paint of a chosen control and of a menu (§7.3).
- Five readings of TH-HARNESS-REQ-417 (§2.24).

Known and left: goldens that pass while stale within the comparison's
tolerance (§7.3 named 28 at the end of WS-C); the adapter's unused row-state port (§7.6); rows kept after
a failed refresh have no per-row cue, by the maintainer's "Leave it".

**Decided, 2026-12-26.** The maintainer answered every open decision of this
effort; the answers, with what each needs, are in §9.33 of the
[other surfaces findings](other-surfaces-review-findings-tracker.md) as A1
to A11 and A15. None is drafted or built. §10 of that tracker plans them
as its second iteration.

- The disabled ink: Design is amended to the subtle ink (A1).
- The ribbon toggles are toggle buttons, not tabs. This was settled earlier
  by unit OS-5 of that tracker.
- An inspector opened from another row's menu or from the view bar returns
  focus to its invoker when it closes (A2).
- The rules that have only a draft sentence here are drafted as units for
  approval one by one (A4).
- `Owner` in the Decisions inspector shows the member's name (A3).
- A cell shows the submitted value under its pending marker wherever the
  client knows it (A5).
- The line break moves to Alt+Enter (A6).
- `Update` sits below the inspector's compact control (A7).
- The status strip carries `Review recovery`, and the notice goes (A8).
- A nested scrollport takes the movement of content that arrives in it
  (A9).
- Tab before and after a create's acknowledgement stays as it is (A10).
- The workbook's wording takes the vocabulary of the other areas (A11).
- Goldens that pass while stale get a reviewed replace step, after a
  harness specification unit (A15).

The adapter's unused row-state port was removed by gap G-2 of that tracker.

## 9. Handoff

The finished tracker carries the decisions, the adopted units and where each
lives, the execution log, the acceptance assessment, the verification
commands with their results and run roots, the limits that remain, and a
rollback note per workstream. Each workstream is a separate change that can
be reverted alone; WS-F is the one whose revert also needs units IF-1 to IF-3
reversed. The source guides under `apps/web/src` describe the control layer
and the cell-state projection, so the next change starts from them and not
from this file.

### 9.1 State at handoff, 2026-12-24

Every workstream is done and **nothing is committed**: the work is one
uncommitted tree on `main` at `bdba8f636`, 742 changed paths. Until it is
split into commits no workstream can be reverted alone; the notes below give
the order such a split and any revert must respect. Another session's
untracked file, `docs/handoffs/assessments-module-refactor-tracker.md`, is in
the tree and belongs to no commit of this effort.

**Committed, 2026-12-24.** On the maintainer's "Commit the tree on to main" the
tree, with the two later fixes of the other surfaces findings, went to `main`
as one commit on top of `bdba8f636`, without that file. It was not split by
workstream: the workstreams change the same files, and no state between them
was ever tested. So no workstream can be reverted alone by `git revert`; the
notes below give the order a revert by hand must respect.

| Workstream | Where the record is | Revert note |
| --- | --- | --- |
| WS-A Baseline and decisions | §2.6, §4 | Documentation only. |
| WS-B Specification | §6; Appendix J ledger rows "Workbook interaction feedback IF-1 to IF-14", "View-bar group size", "Review hold reporting" | Reverting a unit means reversing its adopted text and its Appendix J record together. IF-1 to IF-3 go with WS-F. |
| WS-C Control layer | §7.3, §12.8; `packages/ui-contracts/src/controlLayer.ts`, `apps/web/src/shared/controls/` | WS-G's icon actions, WS-H and WS-I use its components, so they are reverted first. |
| WS-D Grid geometry | §7.4 | WS-E and WS-F draw on its cell box and markers, so they are reverted first. |
| WS-E New row | §7.5 | After WS-F, before WS-D. |
| WS-F Cell state and departure | §7.6, §12.4, §12.5 | Needs IF-1 to IF-3 and Core 04 AC-702 reversed with it. |
| WS-G Inspector editing | §7.7, §2.14 to §2.18, §12.7, §12.13 | Step G-4 (icon Copy and Edit) is a separate change from G-1 to G-3. |
| WS-H Bars | §7.8, §2.22, §12.9 to §12.11 | The one view-group size is Design 0.11.1; reverting it restores three band tokens. |
| WS-I Wording, values and names | §7.9, §2.23, §12.12 | 78 browser assertions read the row-count attributes; they go with the strip's status function. |
| WS-J Review tooling | §7.10, §2.24 | Review interface v5 with v4 removed; a revert restores the v4 schemas and their validators through `make generate`. |
| WS-K Validation | §2.25, §7.11, §8 | Documentation, and the new [other surfaces findings](other-surfaces-review-findings-tracker.md). |

Next action for whoever takes this on: decide the three open questions of
§8.3 and whether the drafted sentences enter Design. The other surfaces findings are a separate
plan. Two of them, `More views` not drawn on Network Analysis and the Report
builder's wrapped footer, are already fixed (§7 of that tracker), and the
commit carries that fix too.

## 10. Out of scope

- Converting layout styles that carry no interaction state.
- A light or high-contrast theme. IF-5 only makes a theme declare its scheme.
- Variable-height grid rows, which Design §3.9 excludes.
- Server, API, schema or stored-state changes. None is needed.
- New findings from Network Analysis, Report builder or administration, which
  WS-K records for a later plan.
- A timed criterion for commit-and-move, unless D-13 is answered otherwise.

## 11. Execution log

| Date | Entry |
| --- | --- |
| 2026-12-21 | Plan drafted from the rendered review and a source read at `39189b2f4`. No file other than this tracker was changed. |
| 2026-12-21 | Maintainer answered "Accept all": D-1 to D-13 approved as recommended (step A-1). |
| 2026-12-21 | Step A-3 answered from a source trace (§2.5). It found that Timeline reports a 401 or 403 as an accepted edit, that a rejected draft on a visible cell is listed nowhere, and that grid body cells paint the grid library's default grey. |
| 2026-12-21 | Steps B-1 and B-2: units IF-1 to IF-14 drafted as proposed text in the [specification drafts](workbook-interaction-feedback-spec-drafts-tracker.md), with the findings of the §6 checks. The sweep added five restatements of the departure gate to IF-1 and IF-3, AC-456 and a keyboard-matrix row to IF-8, and the Clear contents paragraph to IF-10. No adopted line changed. |
| 2026-12-21 | Maintainer answered "Adopt all fourteen" (step B-3). Units IF-1 to IF-14 applied by quoted text to Core 03, Core 04, Design (now 0.11.0) and the Testing Harness NLSpec, with one Appendix J record and ledger row. Rechecking the drafts first removed dated marks that Core and Design do not use, replaced one word Design §2.1 excludes, and added three harness sentences that restate the versions. The IF-6 freeze sentence is left for step D-6. New identifiers: AC-702, D-AC-087, TH-HARNESS-AC-230. No product file, projection or golden changed. |
| 2026-12-21 | Steps A-2 and A-4 (§2.6). Visual suite run `ifb-visual-baseline-20261221a` passed, 55 rows. Seeded review session `.cartulary/test-results/20261222T000002Z-p1787038/ui-review/session.json`, closed with cleanup complete. The rendered check corrected two statements of this tracker: body cells paint `{colors.surface-1}` and not the grid library's grey, and no cell boundary is painted at all. It also found Find before Clear contents on Timeline and a selected row without `{colors.surface-3}`. WS-A is complete. |
| 2026-12-21 | Maintainer answered "Start grid work". WS-D implemented (§7.4): the adapter owns the library's colours, one content box and one editor box, indicators inside the cell, painted boundaries, row hover and selected-row surfaces, ellipsis, no read-only hatch. Findings in §2.7: the build lowered the library's colours to undefined variables; six browser rows already fail on the committed sources; the creation row's frozen cells sat under scrolled cells (fixed); seven goldens had passed while stale. 146 goldens refreshed and recorded in §12; two ordinary visual passes, the functional, stateful and accessibility suites and the 17 measurement rows ran (§7.4). Step D-6 measured a 219 px editor in a 220 px cell and applied the held sentence of Design §8.3 with an Appendix J paragraph. Nothing is committed. |
| 2026-12-22 | Maintainer answered "Start the new row work ws-e". WS-E implemented (§7.5): the creation row follows the last committed row and holds to the lower edge once rows fill the grid, with the same control, focus and text throughout; its gutter is named `New row` and shows the `add_row` icon; empty cells show their field labels; one focus indicator; a solid upper boundary and no pattern. Findings in §2.8: a resting row covered an editor's toolbar and cut the active cell's indicator (both fixed); the Commit control was taller than its row (fixed); empty collection cells indented their labels (fixed). 120 goldens refreshed and recorded in §12.2. Two of four ordinary visual passes failed one row on one capture each, for two causes outside the change: a timestamp that wraps in the Evidence inspector at some times of day (measured; step I-6 added) and the browsing strip's two positions (not traced; step H-4 added). One functional row failed once without a found cause. Nothing is committed. |
| 2026-12-22 | Maintainer answered "Add the missing capture rule (step I-6) first". Six contextual-creation captures now carry the `evidence-inspector-edited-at` rule (§12.3). With a wrapping value forced into the inspector the row failed without the rule and passed with it, then passed eight repetitions on the final sources. No golden changed. Nothing is committed. |
| 2026-12-22 | Maintainer answered "Start WS-F". WS-F implemented (§7.6): a cell editor leaves on queue admission and the adapter waits for no server outcome; one projection gives every committed cell its pending, rejected or conflicted state; a late rejection marks the cell, is announced once and moves nothing; a rejected value is never sent again; row patterns are gone. Findings in §2.10: the recovery notice moved every row and, in its first new place, the footer (it now sits at the block end of the work area); a creation-row Enter overrode newer typing (fixed); specs and helpers read an open or closed editor as the server's answer (rewritten); one Evidence row failed once under suite load, the second inspector command to do nothing within 100 ms of opening. New held-response rows for AC-702 on Timeline, Hosts and Identities. Ten goldens refreshed and recorded in §12.4; two of three ordinary visual passes are clean and the third failed a Report builder keyboard step. The functional, stateful and accessibility suites and the 17 measurement rows ran (§7.6). Steps F-6 and F-7 are added and open. Nothing is committed. |
| 2026-12-22 | Maintainer answered "Do F-6 and F-7". Step F-6: the batch owner and the explicit-patch owner report the cells of their unsettled work, and the projection marks them pending over the saved value (§7.6). The projection is now read one surface at a time, after an isolation row showed that a write on one surface re-rendered every cell of another (§2.11). Step F-7: capture `timeline-grid-cell-write-states` (§12.5). Also fixed: a WS-F test that read the server before its answer. Found and left for the maintainer: the row-repair work moved into this checkout returns focus through the row menu's cell and scrolls the grid sideways, which changes two captures and fails one accessibility row; one unit test of that work fired a scroll at `window` and now fires it at the document. Nothing is committed. |
| 2026-12-22 | Maintainer answered "Fix the scroll". A probe corrected the cause: the inspector does not narrow the grid; every focus return to a cell asked the grid adapter to reveal it, which scrolls a cell that the grid's edge cuts off or that is out of view (§2.12). The adapter's focus request has a `preserveViewport` mode, used by the row menu's return and by the continuity port's restore, so the older return to the active cell on every surface is fixed with it. New adapter unit row and new browser row, each shown to fail without the change. The accessibility row and the two captures of §2.11 pass, the captures against their committed goldens. The accessibility, visual and stateful suites pass. The functional suite has one failing row, a reference picker click that commit `bdba8f636` breaks (§2.12). Nothing of this effort is committed; the inspector-click fix of the other session is on `main` as `bdba8f636`. |
| 2026-12-22 | Maintainer answered "Yes, repair the picker click". A probe traced the lost click of §2.12: the picker's candidate list scrolls inside the inspector body, and the reading-position owner took that scroll for content arriving above and moved the body 44 px between press and release. The owner now records a held place independently of nested scrollports (§2.13). The unit row fails without the change. The functional, accessibility and stateful suites pass. The visual suite has one capture that fails for some values of a timestamp with no normalization rule (§2.13, step I-7). Nothing is committed. |
| 2026-12-22 | Maintainer answered "Add the rules". Step I-7: the Decisions inspector's `Updated` value is marked as generated metadata and the two review captures of the supersession row carry its rule (§12.6); a forced wrapping value fails the row without the rule and passes with it. `Owner` gets no rule: it is a writable field, which Design's capture contract treats as source content; it takes a third line for 3 of 4,000 random identifiers. The visual suite passes, 56 rows (`ifb-i7-visual-20261222a`). Nothing is committed. |
| 2026-12-22 | Maintainer answered "Start WS-G". Steps G-1 to G-3 implemented (§7.7): the editor chooser gives one kind of control per field, with source-preserving text multiline on every surface; a field's editor takes its value's place in the row, with its commands on the control's line in a compact row; Enter submits in a compact row and `Unsaved change` appears only with a draft. Findings in §2.14: the grid edits eight of the ten Timeline text fields in a single-line input, so this tracker's statement that it keeps their line breaks was wrong; an accepted write's receipt stays in the editor until dismissed; the compact control is about 110 px wide at the Inspector's minimum width. The first build failed two functional rows, both repaired. Two goldens refreshed (§12.7). Step G-4 waits for WS-C. Nothing is committed. |
| 2026-12-22 | Maintainer answered "Fix the grid editor". A run confirmed the loss: a Timeline value with a line break, edited by one character in the grid, was saved without it in the eight fields that used a single-line input. The per-field `multiline` flag is removed and all ten Timeline text fields edit in the one-row control that holds line breaks (§2.15). Shift+Enter now adds a line break while any of the ten is edited, as the adopted key contract says, so it no longer moves up from those eight or from the new row. Four expectations that named the old input moved; two weak expectations of this effort's own tests were repaired. No golden changed. One entities row fails in some functional runs because a disclosure region takes 42.6 px from the grid and pushes a focused row near the lower edge out of view; it fails the same way with the old input put back. Open: Windows line endings are rewritten on edit (measured). Nothing is committed. |
| 2026-12-22 | Maintainer sent the plan's five principles again while §2.15 was being verified. Redone on them (§2.16): the Timeline scalar editor and its renderer are grid-only; the save-status row orders its two stimuli and states one announcement; the entities row has a fixed row order. Proposed and not built: P-1, an edit changes only the span the analyst edited, which keeps Windows line endings; P-2, a region that takes the grid's height moves no row and the grid keeps its focused cell in view. Nothing is committed. |
| 2026-12-23 | Maintainer answered "Build both". P-1 and P-2 of §2.16 are built (§2.17): one mapping between stored text and text-area text keeps every line ending outside the edited span, in the generic text area, the Timeline grid editor and the conflict resolver; the auto-resolution disclosure region moved to a notice band under the grid; the grid adapter keeps a focused cell in view when the grid loses space, per axis. Each has a check that failed first. Accessibility 60, stateful 59 and visual 56 rows pass with no golden changed; functional 460 of 464, where three rows held the old placement (updated, pass) and one Identities merge row lost its Start merge step as in §2.11 (passes alone, open). Nothing committed. |
| 2026-12-23 | Maintainer answered "Yes, trace and fix the start merge click that sometimes does nothing". A forced-order probe reproduced it in the Hosts and Identities inspectors: the Timeline preview committed between the pointer-down and the mouse-down of the press, the button moved 40.6 px, and the release landed on the `Merge` heading (§2.18). The reading-position owner now hears a press in the window's capture phase and keeps the pressed element in place until the press ends. The unit row and a new browser check in the entity inspector row fail without the change. The functional suite passes, 464 rows; accessibility 60, stateful 59, visual 56 with no golden changed. Nothing is committed. |
| 2026-12-23 | Maintainer answered "Trace the re-render". Almost every pointer press and key press inside the shell calls `cancelNavigation`, and the navigation session publishes a new snapshot each time, which re-renders the whole shell on every surface (§2.19): 2.9 to 4.7 ms and 71 to 77 unchanged attribute writes per input on small grids; 0.1 to 0.4 ms and none with the idle publish switched off (`press-probe-20261223e`, `press-probe-20261223f`). Trace only: the probes are removed and no product file is changed. Recommended and not built: the session publishes only a change. |
| 2026-12-23 | Maintainer answered "Fix the publish". The navigation session keeps its state in fields and publishes a snapshot only when it differs from the one subscribers hold (§2.20). A press on the top bar and a key on a command now write nothing inside the event; before, a press wrote 80 attributes. The forced-press check of §2.18 opens the Columns menu, because an idle press no longer renders. Unit slice 353, accessibility 60, stateful 59, visual 56 pass; functional 463 passed and 1 failed, a Timeline paste test that pressed Tab without waiting for a rejection. That test now waits and passes 6 of 6 under CPU load; the suite was not repeated. Nothing is committed. |
| 2026-12-23 | Maintainer answered "Narrow the read". The shell's read of the navigation session fed only `navigationReady`, a flag left from before the presentation owner completed navigations; it repeated the outcome for one test attribute. The read, the flag, the attribute and `isCurrent` are removed, and `selectSavedView` waits on the outcome (§2.21). The presentation had been resumed by the shell rendering on each publish, so it now subscribes to the session; a unit check proves it by mutation. A pin no longer renders the workbench hook. Unit slice 353, stateful 59, functional 464, accessibility 60, visual 56 pass. Nothing is committed. |
| 2026-12-23 | Maintainer answered "Start WS-C". Steps C-1 to C-3 (§7.3): sixteen hover, pressed, tab and menu-item tokens in the token contract; `controlLayer.ts` in `packages/ui-contracts` with the attribute contract and one stylesheet; `Button`, `IconButton`, `Tab` and `MenuItem` in `apps/web/src/shared/controls`; the stylesheet mounted by both application roots. New browser row `web.design.browser.control_layer_pointer_states` passes and fails under two mutations. The theme colour scheme and the icon map are moved to later steps. Six files of earlier workstreams were missing from the ownership manifest and are now listed. No production control is converted. Nothing is committed. |
| 2026-12-23 | Maintainer answered "Follow Design". Step C-4, workbook part (§7.3): the workbook's buttons, tabs, menu items, chips and command summaries are layer components with Design's rest paint, and the old button definitions are deleted. The layer gained a compact size, a chip family, `ButtonLink` and `DisclosureSummary`. Disabled text uses the subtle ink because Design's tertiary ink measures at most 4.11:1; the stylesheet's unit row now holds blocked labels to 4.5:1. Every one of the 167 differing captures was sorted by a control-position probe and the remainder read by eye; four conversion errors were found and repaired. Three racing tests were repaired. One golden was found stale since WS-F and invisible to the comparison's per-pixel threshold. Goldens are not refreshed. |
| 2026-12-23 | Maintainer answered "Convert app shell". Step C-4, application shell part (§7.3): the 163 native buttons of `apps/web/src/app` and the ten of reporting are layer components, their definitions and seven scoped disabled rules are deleted, and the sign-in gateway's button classes hold layout only. The layer paints a menu item as chosen for any of four selection attributes and gives a bare tab a box. A gap left by the workbook part was repaired: the Inspector's folded section menu marks its current section again, held by a browser check. The review found three conversion errors, repaired. Unit rows and the functional (465), accessibility (60) and stateful (59) suites pass; the visual suite differs on 227 captures by intent and no golden is refreshed. |
| 2026-12-23 | Maintainer answered "Convert the rest". Step C-4, last part (§7.3): the 105 uses of the two Network Analysis button wrappers and 67 of the Report builder's 73 native buttons are layer components; both wrappers, their rules and the `.rb-button` rules are deleted. Seven buttons that are pictures or regions of the slide stay off the layer by rule. The layer gained one chosen selector for every family, a pending marker on loading buttons (Design §12.2) and a tab arrangement. The Report builder's armed mark tool and Dim toggle, which had no pressed paint, are tabs. One functional row failed because a table tab's name and count ran together; the tab arrangement repairs it. Unit rows, three measurement rows, accessibility and stateful pass; functional 464 of 465 with that row passing after the repair; visual differs on 228 captures, pixel comparisons only; goldens not refreshed. |
| 2026-12-23 | Maintainer answered "Yes, continue ws-c". WS-C closed (§7.3, last record; §12.8): the native chips and the mention entry are layer components with Design's chip tones; one icon map names 30 meanings for 45 sites and an import-boundary rule keeps the icon package to it; the theme's variables carry the colour scheme and the native accent; a lint rule rejects a native button outside the layer and a type rejects paint in a control's `style`; the source guide has a Control layer section. Goldens refreshed in three runs, 228 of 271, with six ordinary visual passes of 56 rows. Inspecting the first run's images found two defects of step C-4, repaired with a failing check each: a menu item painted its own surface, and a chosen control that was disabled was painted as chosen. A strict comparison of fresh captures with the goldens found 28 goldens that pass while showing what the product no longer draws, and that after a failed refresh the retained rows have had no cue of their own since WS-F; neither is changed. One capture failed once, in the probe run, on the browsing strip's second position (§2.8; first recorded here as antialiasing, corrected in §12.8); it passed eight repetitions alone. |
| 2026-12-23 | Maintainer answered "Leave it": rows retained after a failed refresh get no per-row stale marker; the grid's stale notice is the cue (§12.8). No file other than this tracker changed. |
| 2026-12-23 | Maintainer answered "Start WS-H". Steps H-1 to H-4 (§7.8, §2.22): `Base surface` replaces `Unsaved view`; `WorkbookViewBar` owns the order and takes Find and Clear contents as bindings; the view group takes its band's size; six registry icons; lifecycle and presence in the metadata type; `More views` and `Surfaces` quiet; the browsing strip in a box of its own. New browser row `module.workbook.browser.bars_order_position_and_tone`, red before (`wsh-red-20261223a`) and green after. Two defects of mine found on rendered captures and repaired before the refresh: the groups overlapped at 1280 px, and the Group picker took its options' width on Decisions. Functional 466 and stateful 59 passed; accessibility 59 of 60, the one failure a race in a test that sorted and did not wait, repaired. Goldens refreshed, 158 of 271 (§12.9). §12.8's "antialiasing" failure corrected: it was the strip's second position. |
| 2026-12-23 | Maintainer re-sent the plan's principles during WS-H. Applied as recorded in §7.8: one owner of the bar's order, the old label and the growing group removed outright, a box for the strip instead of an offset. They also decided the repair of a defect the refreshed goldens showed, `Columns` over the Group picker under text spacing at 1280 px (§2.22): no part may shrink below its content, and the leading group gives way in a stated order, instead of a spacing adjustment for that one capture. One golden refreshed again; two ordinary visual passes after each refresh. |
| 2026-12-23 | Maintainer answered "Widen to 15rem". Design 0.11.1 and Appendix J "View-bar group size": one token `layout.viewBarSavedViewInlineSize` of 15rem replaces the three band tokens, with no alias, and §7.1 names it for every band. The token contract, the generated module, `WorkbookViewBar` and the bars row follow. The group's yield floor is now its own content: the selector frame's 6.5rem floor is its own size (§2.22). Functional 466, accessibility 60, stateful 59, workbook unit 353 and token rows 13 passed. 34 goldens of the narrow and compact bands refreshed (§12.10); two ordinary visual passes after. |
| 2026-12-23 | Maintainer answered "Run and fix it". A modified view under text spacing joined the bars row: at 1280 px `Columns` lay 1.7 px over `Clear contents` (`mod-red-20261223x`). The `Modified` mark was fixed content of the group. The selector's group is now one row of grid tracks: the selector's track flexible, the mark and a status message cut after it, the actions control never (§2.22). Unit 353, saved-view slice 27 and visual 56 passed with no golden changed. A probe showed the name with 0 px in that state. |
| 2026-12-23 | Maintainer answered "Give the name room in that state". The trigger's label keeps room for four characters of the name; the scope label gives way to it first, the `Modified` mark next. The 6.5rem selector floor is gone and the group's least size follows from its content (§2.22). Red `name-red-20261223ab`, green `name-green-20261223ac`. Unit 353 and saved-view slice 27 passed; one golden refreshed, `workbook-view-bar-text-spacing` (§12.11), with two ordinary visual passes after. |
| 2026-12-24 | Maintainer answered "Start WS-I". Steps I-1 to I-5 (§7.9, §2.23): the strip's sentence has one owner and tests read its facts; `Open saved view`; the Work panel sentence; Commands pages only past one page; one filter feedback hook with a hint before a value is entered; one list timestamp module, History with the numeric offset Design requires; Timeline editor names without identifiers; the directory title opens its incident; the narrow dock takes `{layout.inspectorMaxWidth}`. The strings were applied before they were agreed. Unit 353, functional 466, accessibility 60; stateful 58 and 1 failed on an old sentence, repaired. Six seeded failures each failed their check (`wsi-t-*-red-20261223d`). Goldens refreshed twice, 103 of 271 (§12.12), with two ordinary visual passes after each. Step I-7 stays open. |
| 2026-12-24 | Maintainer answered "Accept the strings": the wording of step I-1 (table in §2.23) is agreed as it stands, which closes I-1. No file other than this tracker changed. |
| 2026-12-24 | Maintainer answered "Start WS-J". Steps J-1 to J-3 (§7.10, §2.24): review action and bundle v5 with `hover`, `hold_writes`, `pointer` and `writes_held`; v4 removed with no reader; the hold pauses the page's own responses in Chromium and continues them unchanged; a click, a resize and a navigation park the pointer at the viewport origin. Nine review rows passed (`wsj-all-20261224d`); fourteen seeded failures each failed their check; schema, generated, catalog and script checks passed. A seeded review hovered `New incident` and captured a Timeline cell pending with focus on the next cell while its `PATCH` was withheld. Skill references and the readiness guide are at v5. Open: REQ-417's withheld count and expiry report have no adopted field. |
| 2026-12-24 | Maintainer answered "Narrow the sentence". TH-HARNESS-REQ-417 no longer promises a withheld count or an expiry report: after a bound a later capture reports `writes_held` false, and observations report whether writes are held and whether the pointer rests on a target (Appendix J §J.1 paragraph and ledger row "Review hold reporting"; note on IF-14 in the drafts tracker). TH-HARNESS-AC-230 is unchanged. The hold's expiry flag is removed. Three rows passed (`wsj-green-20261224e`), two seeded failures failed their checks, and the generated, schema, script and Markdown checks passed (§2.24). |
| 2026-12-24 | Maintainer answered "Start WS-K". Step G-4 first (§7.7, §12.13): Copy and Edit in an inspector field are icon buttons, and an icon button takes a label's baseline; 17 goldens refreshed. K-1 and K-2 (§2.25): seeded review of the final build; six of the eight findings resolved, the bars resolved as adopted, the inspector partly; sixteen findings on Network Analysis, the Report builder and administration recorded in the [other surfaces findings](other-surfaces-review-findings-tracker.md), among them `More views` not drawn on Network Analysis, which is in the committed code. K-3 (§7.11): 26 acceptance rows `PASS`, one `N/A`. K-4 (§7.11): `make test-slice SUITE=beyond-check` passed, 794 rows (`wsk-beyond-20261224a`); the 11 reached `ci`-only rows passed by owner; `make check` passed, 2,086 rows (`wsk-check-20261224a`). K-5: §8.1 to §8.3 and §9.1. Nothing is committed. |
| 2026-12-24 | Maintainer answered "Yes, fix the menu". Findings N-1 and R-1 of the [other surfaces findings](other-surfaces-review-findings-tracker.md) had one cause: an extension workspace received the status strip's contents without its container and built its own. The strip has one container on every surface (`WorkbookStatusStripRegion`), the shell hands a workspace the complete strip (`WorkbookExtensionStatusStrip`), a work-area-only frame renders none, and Network Analysis's filter editor floats clear of the strip. Red `menu-nf-red-20261224a` and `menu-rb-red-20261224a`; green `menu-nf-green-20261224c` and `menu-rb-green-20261224c`; mutation `menu-nf-mutant2-20261224g`. Stateful 59, accessibility 60, functional 466; one workbook unit test repaired; 19 goldens refreshed (§12.14), visual 56 passed twice. Uncommitted. |
| 2026-12-24 | Maintainer answered "Fix the text". Network Analysis's status line joined a notice to the table count with no separator (`0 active tablesdelete-me was deleted.`). Its parts are now joined by one function with one mark between them (§8 of the [other surfaces findings](other-surfaces-review-findings-tracker.md)). Red `text-red-20261224a`; 32 browser and accessibility rows, two visual rows and 70 unit rows passed; no golden changed. Uncommitted. |
| 2026-12-24 | Maintainer said "Commit the tree on to main". `make source-check` for `generated`, `catalog` and `schema` passed on the tree first. The whole tree went to `main` as one commit on top of `bdba8f636`: 750 paths, the 257 refreshed goldens and the one new golden among them. Another session's untracked `docs/handoffs/assessments-module-refactor-tracker.md` was left out. Not pushed. |
| 2026-12-24 | Maintainer said "Push main". `main` was pushed to `origin` at commit `41199e16f`. This row was added on 2026-12-25, when a reading of both trackers for open questions found the push unrecorded here. |
| 2026-12-26 | Maintainer answered "Go through them". The open decisions of this effort were put one at a time and answered (§8.3; §9.33 of the [other surfaces findings](other-surfaces-review-findings-tracker.md)). No product file changed, and nothing of the answers is drafted or built. |
| 2026-12-26 | Maintainer answered "Adopt the twelve" in the other-surfaces tracker (§10.11 there). Of this effort's decisions, the units for A1 (disabled ink, Design §12.2), A2 (focus after the inspector closes, Core 03 REQ-03-220), A4 (the rules built ahead of the specifications: Design §7.1, §8.4, §9.4, §12.2, §12.3, §12.5 and §12.7, and TH-HARNESS-REQ-417), A5 (what a pending cell shows, Design §8.2) and A7 (`Update` below the control, Design §12.7) are adopted; Design is 0.15.0. The in-cell conflict mark's row is held. The units for A6 (Alt+Enter), A8 (`Review recovery` in the strip) and A15 (named goldens) are drafted and held. No product file changed. |

## 12. Visual refresh record

Paths are relative to `apps/web/e2e/visual-goldens/`.

### 12.1 WS-D, 2026-12-21

- **Trigger.** An adopted UI contract changed on purpose: unit IF-6 of Design
  0.11.0 (centred cell text, one editor box, focus indicators inside the
  cell, painted boundaries, row hover and selected-row surfaces, ellipsis, no
  read-only hatch). Seven of the goldens were also stale against behaviour
  that was already validated (§2.7).
- **Extent.** 146 goldens from 38 authored rows, 22 registry fixtures among
  them, and `tools/frontend_visual_golden_manifest.json`.
- **Capture settings.** Viewport, zoom, masks, scroll normalization and
  capture scope are unchanged. No visual spec and no registry entry changed.
- **Refresh run.** `make browser-e2e-visual-update`, run
  `ifb-visual-update-20261221b`, passed. A first refresh
  (`ifb-visual-update-20261221a`) was discarded and the goldens put back to
  the committed ones before this run, so every replaced golden failed against
  its committed image.
- **Review.** The ordinary run `ifb-visual-wsd-20261221a` failed 38 of 55
  rows against the committed goldens, each on pixel differences, with 146
  changed captures. They fall into 85 groups by where they differ. Three
  delegated readers went through 79 before-and-after images and I read eight,
  against a list of the intended changes. Each flag was then settled by
  sampling pixels (table below). The refreshed goldens were compared with
  those reviewed captures image by image: 36 are identical, 106 differ only
  inside the creation row (the change of §2.7 that followed the review), and
  four more differ there and in one to 31 pixels elsewhere that vary from run
  to run. The creation-row differences were viewed in five kinds of capture.

| Flag | Finding |
| --- | --- |
| A column line inside the creation row's frozen area in sideways-scrolled grids | A defect that the boundaries exposed. Fixed before the final refresh (§2.7). |
| A yellow marker on row 13 of the two Evidence captures, after only | The inspected-row marker. The goldens were stale (§2.7). |
| A ring on the creation row's first cell in three captures | Focus was there before and is now drawn (§2.7). |
| A toolbar button loses its fill in five view-bar captures | The goldens held a hover from before pointer parking (§2.7). |
| Row numbers look whiter | Antialiasing after a half-pixel move. The sampled colours are equal. |
| The hatch is gone from the row with a presence marker in `workbook-inspector-narrow-technical-details` | A viewer session: the read-only hatch, removed on purpose. |
| Creation-row select labels, the timestamp typeface and the reference picker moved | Consequences of the shared editor box (§7.4). |
| The conflict resolver's upper outline where it meets a grid line | Drawn in both images. |
| A separator in the right panel of `decision-supersession-accepted` | Not there: two pixels differ in that panel. |
| A dot after a timestamp in row 10, before only | The clipped end of that cell's text, which now ends in an ellipsis. |

| Authored row | Registry fixture | Linux golden |
| --- | --- | --- |
| `module.collaboration.visual.capture_presence_markers_same_field_conflict_res_f0a62c52a1` | `visual.fixture.presence_overflow`, `visual.fixture.same_field_conflict` | `collaboration-conflict-resolver-linux.png`, `collaboration-presence-markers-linux.png` |
| `module.collaboration.visual.the_visual_harness_asserts_deterministic_timelin_22b64f5dec` | None registered | `collaboration-grid-presence-markers-linux.png` |
| `module.collaboration.visual.the_visual_harness_asserts_same_field_conflict_m_c472bd3f9c` | None registered | `collaboration-grid-conflict-resolver-linux.png`, `collaboration-grid-conflict-resolver-narrow-linux.png` |
| `module.collaboration.visual.the_visual_harness_asserts_syncing_same_field_co_df11cd99bc` | None registered | `collaboration-grid-blocked-conflict-linux.png` |
| `module.entities.visual.capture_unresolved_token_resolved_chip_auto_reso_d3b74bd9d7` | `visual.fixture.mention_chip_state_matrix` | `entity-mention-chip-states-linux.png` |
| `module.entities.visual.the_visual_harness_captures_unresolved_mention_a_4b882068c7` | None registered | `record-relationships-mention-chips-linux.png` |
| `module.evidence.visual.capture_evidence_count_affordance_available_requ_cfada809e4` | `visual.fixture.evidence_affordance` | `evidence-affordance-states-linux.png`, `evidence-timeline-evidence-count-linux.png` |
| `module.evidence.visual.the_visual_harness_captures_blocked_evidence_acc_779473e830` | None registered | `evidence-grid-blocked-preview-linux.png`, `evidence-grid-timeline-evidence-badge-linux.png` |
| `module.evidence.visual.the_visual_harness_captures_evidence_surface_acc_8c22a3c9bc` | None registered | `record-relationships-evidence-access-linux.png` |
| `module.evidence.visual.the_visual_harness_captures_requested_evidence_a_1eb50235af` | None registered | `evidence-grid-available-evidence-linux.png`, `evidence-grid-requested-evidence-linux.png` |
| `module.networkflow.visual.capture_deterministic_claimed_network_analysis_a_47b1c2cce6` | `visual.fixture.claimed_network_analysis_narrow_workspace`, `visual.fixture.claimed_network_analysis_workspace_states` | `network-flow-analysis-accepted-inspector-linux.png`, `network-flow-analysis-filtered-empty-grid-linux.png`, `network-flow-analysis-graph-contributors-linux.png`, `network-flow-analysis-narrow-query-controls-linux.png`, `network-flow-analysis-rejected-diagnostics-linux.png` |
| `module.networkflow.visual.capture_the_seeded_network_analysis_arrival_from_89d51000e6` | None registered | `network-flow-analysis-seeded-arrival-linux.png` |
| `module.savedviews.visual.capture_saved_view_selector_active_chips_grouped_3da7859cdc` | `visual.fixture.empty_successful_query`, `visual.fixture.saved_view_query_controls_and_grouped_result` | `workbook-query-empty-closed-read-only-linux.png`, `workbook-query-empty-compact-linux.png`, `workbook-query-empty-density-comfortable-linux.png`, `workbook-query-empty-density-compact-linux.png`, `workbook-query-empty-narrow-linux.png`, `workbook-query-empty-successful-query-linux.png`, `workbook-query-empty-text-spacing-linux.png`, `workbook-query-empty-zoom-200-linux.png`, `workbook-query-filtered-empty-linux.png`, `workbook-query-saved-view-query-controls-linux.png`, `workbook-view-bar-filter-editing-overflow-linux.png`, `workbook-view-bar-long-columns-linux.png`, `workbook-view-bar-maximum-pressure-base-linux.png`, `workbook-view-bar-maximum-pressure-compact-linux.png`, `workbook-view-bar-maximum-pressure-narrow-linux.png`, `workbook-view-bar-ordered-maximum-sort-linux.png`, `workbook-view-bar-saved-view-actions-linux.png`, `workbook-view-bar-saved-view-clean-linux.png`, `workbook-view-bar-saved-view-modified-linux.png`, `workbook-view-bar-text-spacing-linux.png`, `workbook-view-bar-zoom-200-linux.png` |
| `module.timeline.visual.the_visual_harness_captures_a_deterministic_grou_ac01b2d810` | None registered | `timeline-grid-grouped-grid-linux.png` |
| `module.timeline.visual.the_visual_harness_captures_a_deterministic_time_a19d57e206` | None registered | `timeline-grid-timeline-default-linux.png` |
| `module.timeline.visual.the_visual_harness_drives_the_real_timeline_work_0977c1d4cf` | `visual.fixture.edit_cell` | `timeline-grid-active-edit-cell-linux.png` |
| `module.workbook.visual.capture_anchored_evidence_metadata_party_selecti_8613833fa4` | None registered | `anchored-evidence-authoring-linux.png`, `anchored-evidence-uncertain-linux.png` |
| `module.workbook.visual.capture_default_timeline_workbook_shell_with_vie_c06bbcbee0` | `visual.fixture.compact_desktop_workbook_shell`, `visual.fixture.default_timeline_workbook_shell`, `visual.fixture.narrow_desktop_workbook_shell` | `incident-directory-compact-desktop-workbook-shell-linux.png`, `incident-directory-default-timeline-workbook-shell-linux.png`, `incident-directory-narrow-desktop-workbook-shell-linux.png` |
| `module.workbook.visual.capture_inspector_details_relationships_evidence_a56cae74ea` | `visual.fixture.base_inspector`, `visual.fixture.inspector_narrow_technical_details` | `workbook-inspector-attached-edit-linux.png`, `workbook-inspector-details-linux.png`, `workbook-inspector-history-linux.png`, `workbook-inspector-narrow-technical-details-linux.png`, `workbook-inspector-public-error-linux.png`, `workbook-inspector-relationships-linux.png`, `workbook-inspector-retained-draft-linux.png`, `workbook-inspector-rollback-preview-linux.png` |
| `module.workbook.visual.capture_referenced_by_collapsed_and_expanded_and_ec00c7e563` | None registered | `workbook-inspector-referenced-by-collapsed-linux.png`, `workbook-inspector-referenced-by-expanded-linux.png` |
| `module.workbook.visual.capture_save_state_pending_replay_transaction_re_70f3e80a67` | `visual.fixture.edit_cell` | `timeline-mutation-active-edit-cell-linux.png`, `timeline-mutation-empty-timeline-query-linux.png`, `timeline-mutation-pending-replay-status-linux.png`, `timeline-mutation-transaction-recovery-panel-linux.png`, `timeline-mutation-transaction-recovery-panel-narrow-linux.png` |
| `module.workbook.visual.capture_task_requests_or_decisions_parties_link_558c8596cc` | `visual.fixture.task_requests_or_decisions` | `record-relationships-task-requests-linux.png` |
| `module.workbook.visual.contextual_task_decision_creation` | None registered | `contextual-decision-authoring-linux.png`, `contextual-decision-recovery-linux.png`, `contextual-task-request-authoring-linux.png`, `contextual-task-request-recovery-linux.png` |
| `module.workbook.visual.coordination_create_authoring_recovery` | `visual.fixture.contextual_coordination_creation` | `coordination-handoff-authoring-linux.png`, `coordination-lesson-authoring-linux.png`, `coordination-recovery-linux.png`, `coordination-status-review-authoring-linux.png` |
| `module.workbook.visual.decision_supersession_review_recovery` | None registered | `decision-supersession-accepted-linux.png`, `decision-supersession-review-linux.png` |
| `module.workbook.visual.indicator_lifecycle_authoring` | `visual.fixture.indicator_lifecycle_authoring` | `indicator-lifecycle-authoring-linux.png` |
| `module.workbook.visual.indicator_observations_authoring` | `visual.fixture.indicator_observations_authoring` | `indicator-observation-authoring-linux.png` |
| `module.workbook.visual.note_create_authoring_recovery` | None registered | `linked-note-authoring-linux.png`, `linked-note-recovery-linux.png` |
| `module.workbook.visual.ordinary_create_authoring_recovery` | None registered | `ordinary-closed-retained-narrow-linux.png`, `ordinary-recovery-1280-linux.png`, `ordinary-recovery-390-linux.png`, `ordinary-reference-authoring-linux.png` |
| `module.workbook.visual.preferences` | None registered | `workbook-preferences-comfortable-linux.png`, `workbook-preferences-compact-linux.png`, `workbook-preferences-confirmed-stale-linux.png`, `workbook-preferences-uncertain-linux.png`, `workbook-preferences-unset-linux.png` |
| `module.workbook.visual.timeline_capture_actions` | None registered | `timeline-supersession-accepted-linux.png`, `timeline-supersession-authoring-linux.png`, `timeline-supersession-review-linux.png` |
| `package.grid_adapter.visual.capture_test_only_grid_adapter_support_specimens_9c222633ba` | `visual.fixture.drag_fill_handle`, `visual.fixture.edit_cell`, `visual.fixture.tree_group_row` | `timeline-grid-adapter-editor-linux.png`, `timeline-grid-adapter-fill-handle-linux.png`, `timeline-grid-adapter-grouped-frozen-linux.png` |
| `web.design.visual.account_menu_root_and_nested_viewport_states_cef60727cc` | None registered | `account-menu-controls-compact-linux.png`, `account-menu-controls-narrow-linux.png`, `account-menu-controls-short-linux.png`, `account-menu-long-label-text-spacing-linux.png`, `account-menu-long-label-zoom-linux.png`, `account-menu-workbook-root-linux.png` |
| `web.design.visual.capture_test_only_exposed_dark_graphite_token_an_7cc73db04c` | `visual.fixture.delayed_initial_loading`, `visual.fixture.error_presentation_loci` | `design-delayed-initial-loading-linux.png`, `design-grid-background-refresh-linux.png`, `design-grid-closed-read-only-rows-linux.png`, `design-grid-stale-refresh-linux.png`, `design-grid-unavailable-initial-load-linux.png`, `design-immediate-initial-loading-linux.png` |
| `web.design.visual.lifecycle` | None registered | `lifecycle-closed-linux.png`, `lifecycle-comfortable-linux.png`, `lifecycle-compact-linux.png`, `lifecycle-confirmed-refresh-failure-linux.png`, `lifecycle-pending-linux.png`, `lifecycle-reason-linux.png`, `lifecycle-review-linux.png`, `lifecycle-review-spacing-linux.png`, `lifecycle-review-zoom-linux.png`, `lifecycle-uncertain-linux.png` |
| `web.design.visual.membership_audit_browsing` | None registered | `membership-audit-comfortable-linux.png`, `membership-audit-compact-linux.png`, `membership-audit-cursor-recovery-linux.png`, `membership-audit-empty-linux.png`, `membership-audit-inspected-linux.png`, `membership-audit-inspected-spacing-linux.png`, `membership-audit-inspected-zoom-linux.png`, `membership-audit-loading-linux.png`, `membership-audit-stale-linux.png` |
| `web.design.visual.membership_management_visual` | None registered | `membership-management-comfortable-linux.png`, `membership-management-compact-linux.png`, `membership-management-confirmed-refresh-failure-linux.png`, `membership-management-loading-linux.png`, `membership-management-pending-linux.png`, `membership-management-removal-spacing-linux.png`, `membership-management-removal-zoom-linux.png`, `membership-management-role-linux.png`, `membership-management-uncertain-linux.png` |
| `web.design.visual.metadata_editing` | None registered | `metadata-closed-linux.png`, `metadata-comfortable-linux.png`, `metadata-compact-linux.png`, `metadata-confirmed-refresh-failure-linux.png`, `metadata-conflict-linux.png`, `metadata-dirty-linux.png`, `metadata-loading-linux.png`, `metadata-review-spacing-linux.png`, `metadata-review-zoom-linux.png`, `metadata-saving-linux.png`, `metadata-uncertain-linux.png` |

### 12.2 WS-E, 2026-12-22

- **Trigger.** An adopted UI contract changed on purpose: unit IF-7 of Design
  0.11.0 (the creation draft row follows the last committed row, is identified
  by its gutter icon and field labels, and carries no pattern).
- **Extent.** 120 goldens from 36 authored rows, 20 registry fixtures among
  them, and `tools/frontend_visual_golden_manifest.json`.
- **Capture settings.** Viewport, zoom, masks, scroll normalization and
  capture scope are unchanged. No visual spec and no registry entry changed.
- **Refresh runs.** `make browser-e2e-visual-update`, run
  `ifb-wse-visual-update-20261221a`, passed and replaced the 120 goldens. The
  review below then found the indented collection labels of §2.8. After that
  fix a second run, `ifb-wse-visual-update-20261222b`, passed and replaced two
  of the 120 again.
- **Review.** The ordinary run `ifb-wse-visual-20261221a` failed 36 of 55 rows
  against the WS-D goldens, each on pixel differences, with 120 changed
  captures. Each capture's difference was split into horizontal bands, and
  every band wider than a few pixels is one of four things: the creation row
  at its new place after the last row, or under the header of an empty grid
  with the empty-state panel lower by the row's height; the empty area the row left at the
  grid's lower edge; a row still held at the lower edge, which lost its hatch
  and gained its icon and field labels; or the part of such a band that a
  panel leaves uncovered. Eleven captures also differ in one to nine pixels
  elsewhere by at most 7 of 255 per channel, which varies from run to run. I
  read all 120 before-and-after pairs on nine contact sheets. The findings are
  in the table below. The refreshed goldens were then compared with the
  reviewed captures: 105 are identical; seven differ in the lower edge of an
  active cell's indicator and one in the Commit control, both fixed after the
  review (§2.8); seven differ in 1 to 16 pixels of run-to-run variation. The
  second refresh changed `entity-mention-chip-states` and
  `record-relationships-mention-chips` in the creation row's three collection
  cells only, where the labels now start at the cell's inset, and eight pixels
  of the first by at most 3 of 255.
- **Ordinary passes.** `make browser-e2e SUITE=visual` ran four times against the refreshed
  goldens. Runs `ifb-wse-visual-pass-20261222-1` and
  `ifb-wse-visual-pass-20261222-4` passed, 55 rows each. Runs
  `ifb-wse-visual-pass-20261222-2` and `ifb-wse-visual-pass-20261222-3` passed
  54 rows and failed `module.workbook.visual.contextual_task_decision_creation`
  on one capture each: `contextual-decision-recovery` on the browsing strip
  and `contextual-decision-authoring` on the wrapping timestamp (§2.8).
  Neither difference is in a pixel this trigger changes, and no golden was
  changed for them.

| Seen in the review | Finding |
| --- | --- |
| The creation row's three collection labels start 80 px into their cells | A defect. Fixed before the second refresh (§2.8). |
| The ring on row 1 is gone in the compact and narrow workbook-shell captures | The stale indicator of §2.7, removed on purpose. |
| The reference picker of `ordinary-reference-authoring` opens below the creation row | The row moved up; the picker opens under its cell as before. |
| A conflict notice and an editor's toolbar lie over the creation row | The row rests after the last row and is painted as the next row (§7.5). |
| The lower edge of an active cell's indicator was cut in four contextual, two supersession and one indicator capture | A defect of the first implementation. Fixed before the refresh (§2.8). |
| The Commit control of `evidence-affordance-states` is a compact control inside its row | The shared grid action style (§7.5). |
| Timeline's create and attach buttons in the gutter | Both whole at three densities and at 200% zoom. |

| Authored row | Registry fixture | Linux golden |
| --- | --- | --- |
| `module.collaboration.visual.capture_presence_markers_same_field_conflict_res_f0a62c52a1` | `visual.fixture.presence_overflow`, `visual.fixture.same_field_conflict` | `collaboration-conflict-resolver-linux.png`, `collaboration-presence-markers-linux.png` |
| `module.collaboration.visual.the_visual_harness_asserts_deterministic_timelin_22b64f5dec` | None registered | `collaboration-grid-presence-markers-linux.png` |
| `module.collaboration.visual.the_visual_harness_asserts_same_field_conflict_m_c472bd3f9c` | None registered | `collaboration-grid-conflict-resolver-linux.png`, `collaboration-grid-conflict-resolver-narrow-linux.png` |
| `module.collaboration.visual.the_visual_harness_asserts_syncing_same_field_co_df11cd99bc` | None registered | `collaboration-grid-blocked-conflict-linux.png` |
| `module.entities.visual.capture_unresolved_token_resolved_chip_auto_reso_d3b74bd9d7` | `visual.fixture.mention_chip_state_matrix` | `entity-mention-chip-states-linux.png` |
| `module.entities.visual.the_visual_harness_captures_unresolved_mention_a_4b882068c7` | None registered | `record-relationships-mention-chips-linux.png` |
| `module.evidence.visual.capture_evidence_count_affordance_available_requ_cfada809e4` | `visual.fixture.evidence_affordance` | `evidence-affordance-states-linux.png` |
| `module.evidence.visual.the_visual_harness_captures_blocked_evidence_acc_779473e830` | None registered | `evidence-grid-blocked-preview-linux.png` |
| `module.evidence.visual.the_visual_harness_captures_evidence_surface_acc_8c22a3c9bc` | None registered | `record-relationships-evidence-access-linux.png` |
| `module.evidence.visual.the_visual_harness_captures_requested_evidence_a_1eb50235af` | None registered | `evidence-grid-available-evidence-linux.png`, `evidence-grid-requested-evidence-linux.png` |
| `module.savedviews.visual.capture_saved_view_selector_active_chips_grouped_3da7859cdc` | `visual.fixture.empty_successful_query`, `visual.fixture.saved_view_query_controls_and_grouped_result` | `workbook-query-empty-compact-linux.png`, `workbook-query-empty-density-comfortable-linux.png`, `workbook-query-empty-density-compact-linux.png`, `workbook-query-empty-narrow-linux.png`, `workbook-query-empty-successful-query-linux.png`, `workbook-query-empty-text-spacing-linux.png`, `workbook-query-empty-zoom-200-linux.png`, `workbook-query-filtered-empty-linux.png`, `workbook-query-saved-view-query-controls-linux.png`, `workbook-view-bar-filter-editing-overflow-linux.png`, `workbook-view-bar-long-columns-linux.png`, `workbook-view-bar-maximum-pressure-base-linux.png`, `workbook-view-bar-maximum-pressure-compact-linux.png`, `workbook-view-bar-maximum-pressure-narrow-linux.png`, `workbook-view-bar-ordered-maximum-sort-linux.png`, `workbook-view-bar-saved-view-actions-linux.png`, `workbook-view-bar-saved-view-clean-linux.png`, `workbook-view-bar-saved-view-modified-linux.png`, `workbook-view-bar-text-spacing-linux.png`, `workbook-view-bar-zoom-200-linux.png` |
| `module.timeline.visual.the_visual_harness_captures_a_deterministic_grou_ac01b2d810` | None registered | `timeline-grid-grouped-grid-linux.png` |
| `module.timeline.visual.the_visual_harness_captures_a_deterministic_time_a19d57e206` | None registered | `timeline-grid-timeline-default-linux.png` |
| `module.timeline.visual.the_visual_harness_drives_the_real_timeline_work_0977c1d4cf` | `visual.fixture.edit_cell` | `timeline-grid-active-edit-cell-linux.png` |
| `module.workbook.visual.capture_anchored_evidence_metadata_party_selecti_8613833fa4` | None registered | `anchored-evidence-authoring-linux.png`, `anchored-evidence-uncertain-linux.png` |
| `module.workbook.visual.capture_default_timeline_workbook_shell_with_vie_c06bbcbee0` | `visual.fixture.compact_desktop_workbook_shell`, `visual.fixture.default_timeline_workbook_shell`, `visual.fixture.narrow_desktop_workbook_shell` | `incident-directory-compact-desktop-workbook-shell-linux.png`, `incident-directory-default-timeline-workbook-shell-linux.png`, `incident-directory-narrow-desktop-workbook-shell-linux.png` |
| `module.workbook.visual.capture_inspector_details_relationships_evidence_a56cae74ea` | `visual.fixture.base_inspector` | `workbook-inspector-attached-edit-linux.png`, `workbook-inspector-details-linux.png`, `workbook-inspector-history-linux.png`, `workbook-inspector-public-error-linux.png`, `workbook-inspector-relationships-linux.png`, `workbook-inspector-retained-draft-linux.png`, `workbook-inspector-rollback-preview-linux.png` |
| `module.workbook.visual.capture_referenced_by_collapsed_and_expanded_and_ec00c7e563` | None registered | `workbook-inspector-referenced-by-collapsed-linux.png`, `workbook-inspector-referenced-by-expanded-linux.png` |
| `module.workbook.visual.capture_save_state_pending_replay_transaction_re_70f3e80a67` | `visual.fixture.edit_cell` | `timeline-mutation-active-edit-cell-linux.png`, `timeline-mutation-empty-timeline-query-linux.png`, `timeline-mutation-pending-replay-status-linux.png`, `timeline-mutation-transaction-recovery-panel-linux.png`, `timeline-mutation-transaction-recovery-panel-narrow-linux.png` |
| `module.workbook.visual.capture_task_requests_or_decisions_parties_link_558c8596cc` | `visual.fixture.task_requests_or_decisions` | `record-relationships-task-requests-linux.png` |
| `module.workbook.visual.contextual_task_decision_creation` | None registered | `contextual-decision-authoring-linux.png`, `contextual-decision-recovery-linux.png`, `contextual-task-request-authoring-linux.png`, `contextual-task-request-recovery-linux.png` |
| `module.workbook.visual.coordination_create_authoring_recovery` | `visual.fixture.contextual_coordination_creation` | `coordination-handoff-authoring-linux.png`, `coordination-lesson-authoring-linux.png`, `coordination-recovery-linux.png`, `coordination-status-review-authoring-linux.png` |
| `module.workbook.visual.decision_supersession_review_recovery` | None registered | `decision-supersession-accepted-linux.png`, `decision-supersession-review-linux.png` |
| `module.workbook.visual.indicator_lifecycle_authoring` | `visual.fixture.indicator_lifecycle_authoring` | `indicator-lifecycle-authoring-linux.png` |
| `module.workbook.visual.indicator_observations_authoring` | `visual.fixture.indicator_observations_authoring` | `indicator-observation-authoring-linux.png` |
| `module.workbook.visual.note_create_authoring_recovery` | None registered | `linked-note-authoring-linux.png`, `linked-note-recovery-linux.png` |
| `module.workbook.visual.ordinary_create_authoring_recovery` | None registered | `ordinary-recovery-1280-linux.png`, `ordinary-recovery-390-linux.png`, `ordinary-reference-authoring-linux.png` |
| `module.workbook.visual.preferences` | None registered | `workbook-preferences-comfortable-linux.png`, `workbook-preferences-compact-linux.png`, `workbook-preferences-confirmed-stale-linux.png`, `workbook-preferences-uncertain-linux.png`, `workbook-preferences-unset-linux.png` |
| `module.workbook.visual.timeline_capture_actions` | None registered | `timeline-supersession-accepted-linux.png`, `timeline-supersession-authoring-linux.png`, `timeline-supersession-review-linux.png` |
| `package.grid_adapter.visual.capture_test_only_grid_adapter_support_specimens_9c222633ba` | `visual.fixture.drag_fill_handle`, `visual.fixture.edit_cell`, `visual.fixture.frozen_column`, `visual.fixture.resize_handle`, `visual.fixture.tree_group_row` | `timeline-grid-adapter-editor-linux.png`, `timeline-grid-adapter-fill-handle-linux.png`, `timeline-grid-adapter-grouped-frozen-linux.png` |
| `web.design.visual.account_menu_root_and_nested_viewport_states_cef60727cc` | None registered | `account-menu-controls-compact-linux.png`, `account-menu-controls-narrow-linux.png`, `account-menu-controls-short-linux.png`, `account-menu-long-label-text-spacing-linux.png`, `account-menu-long-label-zoom-linux.png`, `account-menu-workbook-root-linux.png` |
| `web.design.visual.capture_test_only_exposed_dark_graphite_token_an_7cc73db04c` | `visual.fixture.error_presentation_loci` | `design-grid-background-refresh-linux.png`, `design-grid-stale-refresh-linux.png` |
| `web.design.visual.lifecycle` | None registered | `lifecycle-reason-linux.png`, `lifecycle-review-linux.png`, `lifecycle-review-spacing-linux.png` |
| `web.design.visual.membership_audit_browsing` | None registered | `membership-audit-comfortable-linux.png`, `membership-audit-compact-linux.png`, `membership-audit-cursor-recovery-linux.png`, `membership-audit-empty-linux.png`, `membership-audit-inspected-linux.png`, `membership-audit-inspected-spacing-linux.png`, `membership-audit-loading-linux.png`, `membership-audit-stale-linux.png` |
| `web.design.visual.membership_management_visual` | None registered | `membership-management-comfortable-linux.png`, `membership-management-compact-linux.png`, `membership-management-confirmed-refresh-failure-linux.png`, `membership-management-loading-linux.png`, `membership-management-pending-linux.png`, `membership-management-removal-spacing-linux.png`, `membership-management-role-linux.png`, `membership-management-uncertain-linux.png` |
| `web.design.visual.metadata_editing` | None registered | `metadata-comfortable-linux.png`, `metadata-compact-linux.png`, `metadata-confirmed-refresh-failure-linux.png`, `metadata-conflict-linux.png`, `metadata-dirty-linux.png`, `metadata-loading-linux.png`, `metadata-review-spacing-linux.png`, `metadata-saving-linux.png`, `metadata-uncertain-linux.png` |

### 12.3 Capture rule for the inspector's `Edited` value, 2026-12-22

This is a normalization change with no golden change (step I-6, finding in
§2.8).

- Trigger: the Evidence inspector's `Edited` value is generated by the server
  and was not normalized in the contextual-creation captures. Values that wrap
  onto a second line moved the form below by 0.8 px.
- Change: `tools/frontend_visual_normalization.json` gives six captures the
  rule `evidence-inspector-edited-at` (replacement `2025-01-01T00:00:00Z`,
  expected count 1), copied from `evidence-affordance-states`:
  `contextual-task_request-authoring`,
  `contextual-task_request-authoring-narrow`,
  `contextual-task_request-references-narrow`,
  `contextual-decision-authoring`, `contextual-decision-authoring-narrow` and
  `contextual-decision-references-narrow`. The four recovery captures of the
  same test do not mount the value and are unchanged.
- Affected owner row: `module.workbook.visual.contextual_task_decision_creation`.
  No registry fixture names these captures.
- Changed goldens: none. The value lies above the captured area; the rule
  fixes its height at one line, which is the layout the goldens already hold.
- Viewport, browser zoom, scroll anchors and screenshot scope: unchanged.
  Masks: the one rule above, in six captures.

Validation:

| Command | Run | Result |
| --- | --- | --- |
| `make test-slice OWNER=module.workbook ROWS=` the row, without the rule, with a temporary line in the spec that sets the value to `2026-12-22T06:29:00.346493Z` before the first capture | `ifb-i6-red-20261222a` | Failed as expected: 368 pixels on `contextual-task_request-authoring` and 618 on `contextual-decision-authoring`, the two differences seen in the earlier runs. |
| The same, with the rule | `ifb-i6-green-forced-20261222a` | Pass. Each of the six receipts records one value mounted and one replaced. |
| `make source-check CHECK=schema`, `CHECK=catalog`, `CHECK=generated`, spec restored | `20261222T111346Z-p3176413`, `20261222T111357Z-p3176710`, `20261222T111400Z-p3176871` | Pass. No generated artifact changed. |
| `make test-stress OWNER=module.workbook ROWS=` the row, `REPEAT=8 LOAD=none` | `ifb-i6-stress-20261222a` | Pass, 8 of 8. |

The spec is restored byte for byte. No ordinary visual pass was rerun: the
rule reaches six captures of one row, and that row's runs load the whole
declaration file. The browsing strip's two positions (§2.8, step H-4) can
still fail `contextual-decision-recovery`.

### 12.4 WS-F, 2026-12-22

- **Trigger.** Adopted UI contracts changed on purpose: Core 03 REQ-03-300
  and units IF-1 and IF-3 of Design 0.11.0 (no editor is held open under a
  conflict or a blocked edit; a conflicted cell shows the saved value with its
  marker; a creation row in flight carries one pending marker in its gutter;
  rows carry no pattern). The recovery notice also moved to the block end of
  the work area (Design §7.1 and §10.5; §2.10).
- **Extent.** 10 goldens from 5 authored rows, one registry fixture among
  them (`visual.fixture.same_field_conflict`), and
  `tools/frontend_visual_golden_manifest.json`.
- **Capture settings.** Viewport, zoom, masks, scroll normalization and
  capture scope are unchanged. No registry entry changed. One visual spec
  changed: the conflict fixture of `collaboration.visual.spec.ts` reads the
  conflicted cell where it waited for an editor that no longer stays open
  (§2.10).
- **Refresh runs.** `make browser-e2e-visual-update`, run
  `ifb-wsf-visual-update-20261222a`, failed on that fixture's assertion and
  replaced nothing. After the spec change, run
  `ifb-wsf-visual-update-20261222b` passed and replaced the 10 goldens.
- **Review.** The ordinary run `ifb-wsf-visual-20261222a` failed 6 of 55 rows
  against the WS-E goldens with ten changed captures. One was the footer's
  own capture, `timeline-grid-conflict-strip`, 33 px tall where its golden is
  32: the notice sat below the footer (§2.10). After the notice moved into its
  host, run `ifb-wsf-visual-20261222b` failed 5 rows with nine changed
  captures and the footer capture matched again. I read all nine
  before-and-after pairs, and the tenth, `collaboration-conflict-resolver`,
  after the refresh, because the stopped fixture had not produced it. The
  refreshed goldens were compared with the reviewed captures: five are
  identical and four differ in 4 to 23 pixels that vary from run to run (the
  corners of the resolver's panels, and the creation row's two buttons).
- **Ordinary passes.** `make browser-e2e SUITE=visual` ran three times against
  the refreshed goldens. Runs `ifb-wsf-visual-20261222c` and `e` passed, 55
  rows each. Run `d` failed
  `module.reportcomposition.visual.capture_report_builder_deck_list_open_deck_and_d_64c3e50c5b`
  before any capture: three Shift+ArrowRight presses left a cover part at 300
  px where the step expects 420. No Report builder file changed, and no
  Report builder file imports the layout, the frame or the dock. The row
  passed six of six alone (`ifb-wsf-report-stress-20261222a`). Its cause is
  not traced.

| What changed in the captures | Finding |
| --- | --- |
| The notice left its place above the view bar; the view bar, grid and recovery panel sit about 40 px higher | Intended. The notice is now one line above the footer, and wraps to two lines at 768 px. |
| The conflicted cell shows the saved value where it showed the local draft | Design §10.4. The local draft is in the resolver's `Your unsaved value`. |
| The panel under the conflicted row ("Saved value changed." with a Keep draft button) is gone, and the next cell carries the active ring | That panel was the editor held open under the conflict. Enter now leaves on admission. |
| Row 13 lost its hatch in the three transaction-recovery captures, and no marker replaces it | Row patterns are retired. The blocked cell is in Activity Synopsis and the capture scrolls to the left edge, so its pending marker is outside the captured columns (step F-7). |
| A marker in the creation row's gutter in the two `ordinary-recovery` captures | The pending marker of a creation whose submission is unconfirmed (Design §8.2). |

| Authored row | Registry fixture | Linux golden |
| --- | --- | --- |
| `module.collaboration.visual.capture_presence_markers_same_field_conflict_res_f0a62c52a1` | `visual.fixture.same_field_conflict` | `collaboration-conflict-resolver-linux.png` |
| `module.collaboration.visual.the_visual_harness_asserts_same_field_conflict_m_c472bd3f9c` | None registered | `collaboration-grid-conflict-resolver-linux.png`, `collaboration-grid-conflict-resolver-narrow-linux.png`, `collaboration-grid-conflict-resolver-compact-linux.png` |
| `module.collaboration.visual.the_visual_harness_asserts_syncing_same_field_co_df11cd99bc` | None registered | `collaboration-grid-blocked-conflict-linux.png` |
| `module.workbook.visual.capture_save_state_pending_replay_transaction_re_70f3e80a67` | None among these | `timeline-mutation-transaction-recovery-panel-linux.png`, `timeline-mutation-transaction-recovery-panel-narrow-linux.png`, `timeline-mutation-transaction-recovery-panel-compact-linux.png` |
| `module.workbook.visual.ordinary_create_authoring_recovery` | None registered | `ordinary-recovery-1280-linux.png`, `ordinary-recovery-390-linux.png` |

### 12.5 Steps F-6 and F-7, 2026-12-22

- **Trigger.** A new capture for an adopted state that no golden held:
  Design §8.2's pending and invalid markers on committed cells whose editors
  have closed (step F-7).
- **Extent.** One new golden, `timeline-grid-cell-write-states-linux.png`,
  and `tools/frontend_visual_golden_manifest.json`. No existing golden
  changed: every golden's SHA-256 was listed before and after the update, and
  the lists differ by the one new file.
- **Capture settings.** 1440×900, the grid capture scope of the other
  grid-interaction captures, scrolled to the top-left. Rules `account-actor`
  and `incident-key`. Timeline capture profile `rich`. No fixture-registry
  entry: the capture intent, the catalog row
  `module.timeline.visual.cell_write_states`, its scenario and the golden
  reconcile through the normalization binding.
- **Refresh run.** `make browser-e2e-visual-update`, run
  `ifb-f67-visual-update-20261222a`, passed and wrote the one golden. It ran
  with the row-repair work's row-menu return path switched off in
  `useTimelineWorkbookPresentation.tsx`, because the update target rewrites
  every differing golden and two captures differ for that work's reason
  (§2.11). The new capture opens no row menu and no inspector. The file was
  restored from a copy and its hash checked before the ordinary passes.
- **Review.** I read the new golden at full size and enlarged. Row 1's
  Analyst cell shows `Refused analyst` with the dashed outline in the conflict
  colour and the rejected marker; row 2's shows `Queued analyst` with the
  dashed lower edge in the caution colour and the pending marker; row 3's
  Analyst cell is the active cell, where Enter left focus. No editor is open.
  The seeded rows below show their seeded values, which the capture's `rich`
  profile also asserts.
- **Ordinary passes.** `make browser-e2e SUITE=visual` ran twice on the
  restored sources, runs `ifb-f67-visual-20261222b` and `c`: 54 rows passed
  and 2 failed in each. The new row passed both times.
- **Not refreshed.** `linked-note-recovery-linux.png` and
  `anchored-evidence-uncertain-linux.png` differ by 36,208 and 36,922 pixels
  in both passes: the cell that opened the row menu is the active cell and
  the grid has scrolled sideways to it. The maintainer answered "Fix the
  scroll" on 2026-12-22. Since the fix of §2.12 both captures match their
  committed goldens (run `ifb-scroll-workbook-20261222a`), so neither was
  refreshed.

| Authored row | Registry fixture | Linux golden |
| --- | --- | --- |
| `module.timeline.visual.cell_write_states` | None registered | `timeline-grid-cell-write-states-linux.png` |

### 12.6 Capture rule for the Decisions inspector's `Updated` value, 2026-12-22

This is a normalization change with no golden change (step I-7, finding in
§2.13).

- Trigger: the Decisions inspector's `Updated` value is produced by the server
  and was neither marked nor normalized. A value wider than its 207.81 px
  column wraps and adds 15.8 px above the review form, which moves the anchor
  by a fraction of a pixel and three text lines by one pixel.
- Change: `WorkbookInspectorSavedDetails.tsx` marks the read-only field
  `decision.updated_at` as `decision-inspector-updated-at`, and the capture
  helper (`metadataNormalization.ts`) admits that marker on that field.
  `tools/frontend_visual_normalization.json` gives
  `decision-supersession-review` and `decision-supersession-review-narrow` the
  rule (replacement `2025-01-01T00:00:00Z`, expected count 1).
  `decision-supersession-accepted` does not mount the value and is unchanged.
- Not ruled: the `Owner` value of the same section (step I-7), and
  `selected-reference-id`, mounted once in both captures below the captured
  area with a height that did not change over six identifiers.
- Affected owner row: `module.workbook.visual.decision_supersession_review_recovery`.
  No registry fixture names these captures.
- Changed goldens: none. The value lies above the captured area; the rule
  fixes its height at one line, which is the layout the goldens already hold.
- Viewport, browser zoom, scroll anchors and screenshot scope: unchanged.
  Masks: the one rule above, in two captures.

Validation:

| Command | Run | Result |
| --- | --- | --- |
| `make test-slice OWNER=module.workbook ROWS=` the row, with the marker and without the rule, with a temporary line in the spec that sets the value to `2026-12-23T00:08:08.888888Z` before the first capture | `ifb-i7-red-20261222a` | Failed as expected: 2,972 pixels on `decision-supersession-review`, with the inspector body at 1712 px, the failure of §2.13. |
| The same, with the rule | `ifb-i7-green-forced-20261222a` | Pass, body at 1696 px. Both receipts record one value mounted and one replaced. |
| `make format`; `make lint CHECK=types`, `frontend`; `make source-check CHECK=schema`, `catalog`, `generated`, spec restored | no run identifier kept | Pass. No generated artifact changed. |
| `make test-slice OWNER=harness.browser ROWS=harness.browser.boundary_support.timeline_investigation_capture`, the helper's source-overlap test | `ifb-i7-harness-20261222a` | Pass. |
| `make test-stress OWNER=module.workbook ROWS=` the row, `REPEAT=8 LOAD=none` | `ifb-i7-stress-20261222a` | Pass, 8 of 8. |
| `make browser-e2e SUITE=visual` | `ifb-i7-visual-20261222a` | Pass, 56 rows. Of 271 receipts, only the two review captures mount the new marker, each with one value replaced. |

The spec is restored byte for byte. One ordinary visual pass ran because the
capture helper prepares every capture; it also covers the reading-position
change of §2.13, whose own visual pass had this capture failing.

### 12.7 WS-G steps G-1 to G-3, 2026-12-22

- **Trigger.** An intended appearance change: the attached field editor of
  Design §12.7 as adopted in unit IF-8 (step G-2).
- **Extent.** Two goldens, `workbook-inspector-attached-edit-linux.png` and
  `workbook-inspector-retained-draft-linux.png`, and
  `tools/frontend_visual_golden_manifest.json`. Every golden's SHA-256 was
  listed before and after the update, and the lists differ by those two
  files.
- **Capture settings.** Unchanged: viewport, browser zoom, scroll anchors,
  screenshot scope and normalization rules.
- **Baseline.** `make browser-e2e SUITE=visual` on the final sources, run
  `ifb-g-visual-20261222b`: 55 rows passed and 1 failed, with these two
  captures the only differences (17,123 and 6,154 pixels in the first
  build's run `ifb-g-visual-20261222a`, whose images are identical).
- **Refresh run.** `make browser-e2e-visual-update`, run
  `ifb-g-visual-update-20261222a`, passed. Both new goldens are identical,
  pixel for pixel, to the reviewed images of the two earlier runs.
- **Review.** I read both captures beside their old goldens. In
  `workbook-inspector-attached-edit` the Activity Synopsis label stays, and
  the control stands where the value was, with the dashed caution border of
  an unsaved change and the focus ring. Clear is beside it; Update and Close
  editor follow on the next line; then the `Unsaved change: Activity
  Synopsis` title, `Saved value` with the accepted text, the explanation and
  `Discard draft`, inside a hairline outline. The old box with a legend above
  the control is gone. `workbook-inspector-retained-draft` has the same
  content as before, one pixel higher: the body's scroll position follows
  from the editing layout, which is shorter than it was.
- **Ordinary passes.** `make browser-e2e SUITE=visual` ran twice after the refresh, runs `ifb-g-visual-pass-20261222a` and `ifb-g-visual-pass-20261222b`: pass, 56 rows, both.
- **Not captured.** No golden shows a compact row with its editor attached.
  I read that row in five states from a temporary probe in the new browser
  row (run `ifb-g-probe-20261222d`; the probe is removed and the spec's hash
  checked).

| Authored row | Registry fixture | Linux golden |
| --- | --- | --- |
| `module.workbook.visual.capture_inspector_details_relationships_evidence_a56cae74ea` | As registered | `workbook-inspector-attached-edit-linux.png`, `workbook-inspector-retained-draft-linux.png` |

### 12.8 WS-C, 2026-12-23

- **Trigger.** Adopted UI contracts changed on purpose: the component
  states of units IF-2 and IF-3 with Design's rest paint (the maintainer's
  "Follow Design"), the theme's colour scheme and native accent of unit IF-5
  (Design §3.8), the icon registry of §3.11 and the Recovery tone of §7. One
  golden was also stale against WS-F: `timeline-mutation-pending-replay-status`
  held a row hatch the product had stopped drawing.
- **Extent.** 228 of the 271 goldens, from 41 of the 50 authored rows that
  own one, 25 of the 34 registry fixtures among them, and
  `tools/frontend_visual_golden_manifest.json`, which changed in those
  entries' SHA-256 values only. Every golden's SHA-256 was listed before the
  workstream and after each refresh. The 43 goldens not replaced are the
  eleven authentication captures, seven design fixtures, five Evidence
  captures, eight Timeline grid captures, seven empty-query captures, two
  record-relationship captures and three others
  (`administrative-audit-inspected-spacing`,
  `collaboration-grid-presence-markers`,
  `network-flow-analysis-filtered-empty-grid`).
- **Capture settings.** Unchanged: viewport, browser zoom, masks, scroll
  normalization and capture scope. WS-C changed no visual spec, no registry
  entry and no normalization rule; the visual specs and normalization entries
  that are modified in the tree come from WS-F and WS-G.
- **Refresh runs.** Three, each `make browser-e2e-visual-update`, each
  passed. Run `wsc-visual-update-20261223n` replaced 228 goldens once all of
  WS-C was built. Inspecting them found the two defects of §7.3. After their
  repair run `wsc-visual-update-20261223w` replaced one golden,
  `network-flow-analysis-mapping-dialog`. Run `wsc-visual-update-20261223y`
  replaced the same one again, after a disabled chosen tab was given its
  indicator back. An update replaces only a comparison that fails, so
  nothing else moved in the second and third runs.
- **Review before the first refresh.** Each part of step C-4 was reviewed
  against the part before it (§7.3). For the last part I read the 187
  captures that differed from the previous step, as 116 distinct regions on
  six contact sheets, and the effect of the Recovery label's repair.
- **Review of the refreshed goldens.** Every replaced golden was compared
  with its file from before the workstream: 228 captures, 861 distinct
  changed regions, on 53 before-and-after contact sheets. Four delegated
  readers read all 53 against a list of the ten intended kinds of change and
  returned 172 flag lines, most marked unsure. I settled each by reading the
  capture at full size, sampling pixels or reading the source (first table
  below).
- **Review of the second and third refresh.** One capture. I read its mode
  tabs in four states: before the workstream (three disabled tabs in boxes,
  `Rows` with its indicator), after the first refresh (`Rows` bright, the
  defect), after the second (no indicator) and now (three dim labels, `Rows`
  with its indicator).
- **Ordinary passes.** `make browser-e2e SUITE=visual` passed twice after
  each refresh, 56 rows every time: `wsc-visual-pass1-20261223p` and
  `wsc-visual-pass2-20261223p`, `wsc-visual-pass1-20261223w` and
  `wsc-visual-pass2-20261223w`, `wsc-visual-pass1-20261223y` and
  `wsc-visual-pass2-20261223y`. After the last refresh the fixture-registry
  row passed (`wsc-registry-20261223y`), and so did `make source-check
  CHECK=catalog`, `CHECK=generated` and `CHECK=schema`.

| Flag | Finding |
| --- | --- |
| Account menu entries are darker rectangles on the panel, in five captures | A defect of step C-4, repaired (§7.3). A fresh capture shows one even panel with only the selected and the focused entry filled. |
| `Rows` bright with its indicator beside two disabled tabs in `network-flow-analysis-mapping-dialog` | A defect of step C-4, repaired (§7.3). |
| A button bright before and dim after, about forty flags: `Save role`, `Previous page`, `Reopen incident`, the `Discard … draft` commands, evidence `Preview` and `Download`, the `Add row` button, `Load more users` and others | Each is `disabled` or `aria-disabled` in the page: a closed incident, a viewer, evidence that cannot be read, a first page. The old definitions painted several of them as enabled. The layer paints the disabled look only on `:disabled` and `aria-disabled`. Checked for `Add row` (closed incidents and one viewer session, from the captures and their tests) and, in the source, for `Preview` and `Download` (`aria-disabled` when the file cannot be read), the `Discard … draft` commands (`disabled` while their owner is busy) and the candidate pager (`aria-disabled` when a page is unavailable or pending). |
| Button labels smaller and bolder, or larger; buttons narrower or wider; neighbours 10 to 27 px away from where they were; two recovery commands on one line where they stacked; buttons that no longer grow in comfortable density | The layer's button typography replaced the fonts that buttons inherited from their panels. Design's density object sets the grid's metrics only, so a button is the same size in every density. |
| `More views`, and `Surfaces` at narrow widths, bright and bold beside the muted surface tabs | A secondary button beside tabs, with Design's secondary paint. Its tone is a matter for WS-H. |
| Tab and mode labels at regular weight and larger | The tab typography. |
| The account menu is taller, its first entry is cut at 640 and 480 px of height, one description takes two lines and top-level entries are not bold | Menu-item typography and padding, reported with the application shell part. |
| The administration section list is taller; saved-graph entries and `Select edge` are as wide as their list and left-aligned | They are menu items. |
| Inspector titles wrap a word earlier, `Pin` stands 12 px further left, one panel heading takes two lines | The header's icon buttons take the 28 px minimum size. |
| `metadata-review-narrow`: two buttons stack and the content scrolls 41 px | Bolder labels at 390 px of width. |
| Chip text is grey where it was amber or blue; one chip "still amber" | Design's chip rows (§7.3). The chip named has no amber pixel in either image. |
| The selected mention entry is bold | The layer's selected menu item. |
| Native date, select, file and checkbox controls are dark; checked boxes, radios and progress are yellow | The theme's colour scheme and accent. |
| The hatch is gone from `timeline-mutation-pending-replay-status` | The stale golden named under Trigger. |
| Text runs into the labels under it in `membership-audit-inspected-spacing`; one select has a white square outline in `timeline-supersession-authoring` | In both images; not from this workstream. |
| A `+1` pill with blue text in `collaboration-presence-markers` | A presence marker, in both images. |

**Goldens that pass and differ from the product.** The comparison accepts a
pixel whose colour is close to the golden's, and an update replaces only a
comparison that fails, so a faint intended change leaves its golden as it
was. To find such goldens a temporary probe in the capture helper kept a
fresh image of every capture (run `wsc-strict-probe-20261223x`; the probe is
removed and the helper equals the committed file). Against their goldens,
160 fresh captures are identical, 72 differ by one to three levels in some
pixels, ten differ in one to five pixels, and 28 differ as the table says.
The probe ran before the third refresh, which changed one capture.

| Goldens | The golden shows, and the product does not | From |
| --- | --- | --- |
| The eight `account-menu-*` captures | Each entry as a darker rectangle on a lighter panel | The menu repair of §7.3 |
| Sixteen grid captures: `collaboration-grid-presence-markers`, `design-grid-background-refresh`, `timeline-grid-active-edit-cell`, `timeline-grid-adapter-editor`, `timeline-grid-adapter-fill-handle`, `timeline-grid-adapter-grouped-frozen`, `timeline-grid-cell-write-states`, `timeline-grid-grouped-grid`, `timeline-mutation-active-edit-cell`, `timeline-mutation-empty-timeline-query`, `workbook-query-empty-compact`, `workbook-query-empty-density-comfortable`, `workbook-query-empty-density-compact`, `workbook-query-empty-narrow`, `workbook-query-empty-successful-query`, `workbook-query-filtered-empty` | A faint box around the new row's two icon buttons | Step C-4: an icon button has no fill and no border at rest |
| `auth-loading` | The disabled `Sign in` label in the tertiary ink; the product draws the subtle ink | Step C-4, application shell part. That record said the sign-in captures had no pixel change, which this corrects: the comparison accepted the difference. |
| `evidence-timeline-evidence-count`, `evidence-grid-timeline-evidence-badge` | The new row at the grid's lower edge; the product places it after the last row | WS-E. These two captures allow 8,000 differing pixels, and the move is 4,647 and 5,439. |
| `design-grid-stale-refresh` | A hatch on the gutter of every retained row | WS-F; next paragraph |

The repository's guide keeps a golden that satisfies the comparison and
forbids deleting an active one, so none of the 28 was forced. Each will be
replaced when a later change makes its comparison fail.

**A gap of WS-F that this shows.** Step F-2 retired the stale-row hatch for
a marker in the row's gutter, and §2.10 recorded that no surface reports a
stale row. One path did: when a refresh fails, the grid's `stale_error`
state marks every retained row stale, and the row class that drew the hatch
read that. The gutter marker reads only the state a surface reports for a
row, so after a failed refresh a retained row has no cue of its own, while
its accessible description still says it is stale. The grid's stale notice
with `Previously loaded rows may be stale.` and `Retry` is unchanged, which
is what Design's `stale_error` row asks for. Not changed here. Asked whether
to restore a per-row marker, the maintainer answered "Leave it" on
2026-12-23, so the notice is the cue for this state and the item is closed.

**One failed comparison.** In the probe run the row
`module.workbook.visual.contextual_task_decision_creation` failed on
`contextual-decision-recovery`: 1,816 pixels in the grid's status line,
`Refresh` and `1 records loaded; end of current results.`. This is the
browsing strip's second position (§2.8), not a change of this workstream. The
vertical centre of the same glyphs is 1.9 px higher in the failing image than
in the golden (`Refresh` at 670.2 against 672.2; the status text at 670.5
against 672.4), with equal glyph weight. An earlier version of this paragraph
read the difference as another antialiasing mode and gave no cause; that was
wrong. The probe's own image of that capture equals the failing one, so the
page was steady. The row passed in the six ordinary visual runs of this
workstream after the first refresh and in eight repetitions alone
(`make test-stress … REPEAT=8 LOAD=none`, run `wsc-stress-20261223y`). Step
H-4 gives the strip one position.

| Authored row | Registry fixture | Linux golden |
| --- | --- | --- |
| `module.auth.visual.capture_the_anonymous_auth_gateway_across_initia_755030aa99` | None registered | `auth-submitting-linux.png` |
| `module.collaboration.visual.capture_presence_markers_same_field_conflict_res_f0a62c52a1` | `visual.fixture.presence_overflow`, `visual.fixture.same_field_conflict`, `visual.fixture.save_state_strip` | `collaboration-conflict-resolver-linux.png`, `collaboration-conflict-strip-linux.png`, `collaboration-presence-markers-linux.png`, `collaboration-recovered-saved-strip-linux.png` |
| `module.collaboration.visual.the_visual_harness_asserts_same_field_conflict_m_c472bd3f9c` | None registered | `collaboration-grid-conflict-resolver-compact-linux.png`, `collaboration-grid-conflict-resolver-linux.png`, `collaboration-grid-conflict-resolver-narrow-linux.png` |
| `module.collaboration.visual.the_visual_harness_asserts_syncing_same_field_co_df11cd99bc` | `visual.fixture.save_state_strip` | `collaboration-grid-blocked-conflict-linux.png`, `collaboration-grid-recovered-saved-strip-linux.png`, `collaboration-grid-saved-strip-linux.png`, `collaboration-grid-syncing-strip-linux.png` |
| `module.entities.visual.capture_unresolved_token_resolved_chip_auto_reso_d3b74bd9d7` | `visual.fixture.mention_chip_state_matrix` | `entity-mention-chip-states-linux.png` |
| `module.entities.visual.the_visual_harness_captures_unresolved_mention_a_4b882068c7` | None registered | `record-relationships-mention-chips-linux.png` |
| `module.evidence.visual.capture_evidence_count_affordance_available_requ_cfada809e4` | `visual.fixture.evidence_affordance` | `evidence-affordance-states-linux.png` |
| `module.networkflow.visual.capture_deterministic_claimed_network_analysis_a_47b1c2cce6` | `visual.fixture.claimed_network_analysis_compact_workspace`, `visual.fixture.claimed_network_analysis_narrow_workspace`, `visual.fixture.claimed_network_analysis_workspace_states` | `network-flow-analysis-accepted-inspector-linux.png`, `network-flow-analysis-compact-saved-graphs-linux.png`, `network-flow-analysis-delete-dialog-linux.png`, `network-flow-analysis-graph-contributors-linux.png`, `network-flow-analysis-mapping-dialog-linux.png`, `network-flow-analysis-narrow-query-controls-linux.png`, `network-flow-analysis-rejected-diagnostics-linux.png`, `network-flow-analysis-saved-graph-result-linux.png` |
| `module.networkflow.visual.capture_the_seeded_network_analysis_arrival_from_89d51000e6` | None registered | `network-flow-analysis-seeded-arrival-linux.png` |
| `module.reportcomposition.visual.builder_covered_table` | `visual.fixture.report_builder_covered_table` | `report-builder-covered-table-linux.png` |
| `module.reportcomposition.visual.builder_dimmed_copy` | `visual.fixture.report_builder_dimmed_copy` | `report-builder-dimmed-copy-linux.png` |
| `module.reportcomposition.visual.builder_drafted_map` | `visual.fixture.report_builder_drafted_map` | `report-builder-drafted-map-linux.png` |
| `module.reportcomposition.visual.builder_replaced_file` | `visual.fixture.report_builder_replaced_file` | `report-builder-replaced-file-linux.png` |
| `module.reportcomposition.visual.capture_report_builder_deck_list_open_deck_and_d_64c3e50c5b` | `visual.fixture.report_builder_workspace_states` | `report-builder-deck-list-linux.png`, `report-builder-diagram-drawer-linux.png`, `report-builder-drawing-linux.png`, `report-builder-image-marks-linux.png`, `report-builder-incident-panel-linux.png`, `report-builder-open-deck-linux.png` |
| `module.savedviews.visual.capture_saved_view_selector_active_chips_grouped_3da7859cdc` | `visual.fixture.empty_successful_query`, `visual.fixture.saved_view_query_controls_and_grouped_result` | `workbook-query-empty-text-spacing-linux.png`, `workbook-query-empty-zoom-200-linux.png`, `workbook-query-saved-view-query-controls-linux.png`, `workbook-view-bar-filter-editing-overflow-linux.png`, `workbook-view-bar-long-columns-linux.png`, `workbook-view-bar-maximum-pressure-base-linux.png`, `workbook-view-bar-maximum-pressure-compact-linux.png`, `workbook-view-bar-maximum-pressure-narrow-linux.png`, `workbook-view-bar-ordered-maximum-sort-linux.png`, `workbook-view-bar-saved-view-actions-linux.png`, `workbook-view-bar-saved-view-clean-linux.png`, `workbook-view-bar-saved-view-modified-linux.png`, `workbook-view-bar-text-spacing-linux.png`, `workbook-view-bar-zoom-200-linux.png` |
| `module.timeline.visual.the_visual_harness_captures_a_deterministic_time_a19d57e206` | None registered | `timeline-grid-timeline-default-linux.png` |
| `module.timeline.visual.the_visual_harness_drives_the_real_timeline_work_0977c1d4cf` | None registered | `timeline-grid-conflict-strip-linux.png`, `timeline-grid-saved-strip-linux.png`, `timeline-grid-syncing-strip-linux.png` |
| `module.workbook.visual.capture_anchored_evidence_metadata_party_selecti_8613833fa4` | None registered | `anchored-evidence-authoring-linux.png`, `anchored-evidence-authoring-narrow-linux.png`, `anchored-evidence-party-narrow-linux.png`, `anchored-evidence-uncertain-linux.png`, `anchored-evidence-uncertain-narrow-linux.png` |
| `module.workbook.visual.capture_default_timeline_workbook_shell_with_vie_c06bbcbee0` | `visual.fixture.compact_desktop_workbook_shell`, `visual.fixture.default_timeline_workbook_shell`, `visual.fixture.narrow_desktop_workbook_shell` | `incident-directory-compact-desktop-workbook-shell-linux.png`, `incident-directory-default-timeline-workbook-shell-linux.png`, `incident-directory-narrow-desktop-workbook-shell-linux.png` |
| `module.workbook.visual.capture_inspector_details_relationships_evidence_a56cae74ea` | `visual.fixture.base_inspector`, `visual.fixture.destructive_actions`, `visual.fixture.inspector_compact_actions`, `visual.fixture.inspector_narrow_technical_details` | `workbook-inspector-attached-edit-linux.png`, `workbook-inspector-compact-actions-linux.png`, `workbook-inspector-destructive-confirmation-linux.png`, `workbook-inspector-details-linux.png`, `workbook-inspector-history-linux.png`, `workbook-inspector-narrow-technical-details-linux.png`, `workbook-inspector-public-error-linux.png`, `workbook-inspector-relationships-linux.png`, `workbook-inspector-retained-draft-linux.png`, `workbook-inspector-rollback-preview-linux.png` |
| `module.workbook.visual.capture_referenced_by_collapsed_and_expanded_and_ec00c7e563` | None registered | `workbook-inspector-coordination-subgroup-narrow-linux.png`, `workbook-inspector-referenced-by-collapsed-linux.png`, `workbook-inspector-referenced-by-expanded-linux.png` |
| `module.workbook.visual.capture_save_state_pending_replay_transaction_re_70f3e80a67` | None registered | `timeline-mutation-pending-replay-status-linux.png`, `timeline-mutation-transaction-recovery-panel-compact-linux.png`, `timeline-mutation-transaction-recovery-panel-linux.png`, `timeline-mutation-transaction-recovery-panel-narrow-linux.png` |
| `module.workbook.visual.contextual_task_decision_creation` | None registered | `contextual-decision-authoring-linux.png`, `contextual-decision-authoring-narrow-linux.png`, `contextual-decision-recovery-linux.png`, `contextual-decision-recovery-narrow-linux.png`, `contextual-decision-references-narrow-linux.png`, `contextual-task-request-authoring-linux.png`, `contextual-task-request-authoring-narrow-linux.png`, `contextual-task-request-recovery-linux.png`, `contextual-task-request-recovery-narrow-linux.png`, `contextual-task-request-references-narrow-linux.png` |
| `module.workbook.visual.coordination_create_authoring_recovery` | `visual.fixture.contextual_coordination_creation` | `coordination-handoff-authoring-linux.png`, `coordination-lesson-authoring-linux.png`, `coordination-recovery-linux.png`, `coordination-recovery-narrow-linux.png`, `coordination-source-narrow-linux.png`, `coordination-status-review-authoring-linux.png` |
| `module.workbook.visual.decision_supersession_review_recovery` | None registered | `decision-supersession-accepted-linux.png`, `decision-supersession-review-linux.png`, `decision-supersession-review-narrow-linux.png` |
| `module.workbook.visual.indicator_lifecycle_authoring` | `visual.fixture.indicator_lifecycle_authoring` | `indicator-lifecycle-authoring-linux.png`, `indicator-lifecycle-authoring-narrow-linux.png` |
| `module.workbook.visual.indicator_observations_authoring` | `visual.fixture.indicator_observations_authoring` | `indicator-observation-authoring-linux.png`, `indicator-observation-authoring-narrow-linux.png` |
| `module.workbook.visual.note_create_authoring_recovery` | None registered | `linked-note-authoring-linux.png`, `linked-note-authoring-narrow-linux.png`, `linked-note-recovery-linux.png`, `linked-note-recovery-narrow-linux.png`, `linked-note-source-narrow-linux.png` |
| `module.workbook.visual.ordinary_create_authoring_recovery` | None registered | `ordinary-closed-retained-narrow-linux.png`, `ordinary-recovery-1280-linux.png`, `ordinary-recovery-390-linux.png`, `ordinary-reference-authoring-linux.png` |
| `module.workbook.visual.preferences` | None registered | `workbook-preferences-comfortable-linux.png`, `workbook-preferences-compact-linux.png`, `workbook-preferences-confirmed-stale-linux.png`, `workbook-preferences-uncertain-linux.png`, `workbook-preferences-uncertain-narrow-linux.png`, `workbook-preferences-unset-linux.png` |
| `module.workbook.visual.timeline_capture_actions` | None registered | `timeline-supersession-accepted-linux.png`, `timeline-supersession-authoring-linux.png`, `timeline-supersession-review-linux.png`, `timeline-supersession-review-narrow-linux.png` |
| `web.design.visual.account_menu_root_and_nested_viewport_states_cef60727cc` | None registered | `account-menu-controls-compact-linux.png`, `account-menu-controls-narrow-linux.png`, `account-menu-controls-short-linux.png`, `account-menu-deployment-root-linux.png`, `account-menu-directory-root-linux.png`, `account-menu-long-label-text-spacing-linux.png`, `account-menu-long-label-zoom-linux.png`, `account-menu-workbook-root-linux.png` |
| `web.design.visual.account_settings_editing_states_5af731dc29` | None registered | `account-settings-appearance-conflict-linux.png`, `account-settings-appearance-dirty-linux.png`, `account-settings-appearance-pending-linux.png`, `account-settings-appearance-recovery-linux.png`, `account-settings-appearance-short-linux.png`, `account-settings-appearance-text-spacing-linux.png`, `account-settings-appearance-zoom-linux.png`, `account-settings-profile-conflict-linux.png`, `account-settings-profile-dirty-linux.png`, `account-settings-profile-long-name-linux.png`, `account-settings-profile-pending-linux.png`, `account-settings-profile-recovery-linux.png` |
| `web.design.visual.administrative_audit_browsing` | None registered | `administrative-audit-empty-linux.png`, `administrative-audit-inspected-linux.png`, `administrative-audit-inspected-narrow-linux.png`, `administrative-audit-inspected-zoom-linux.png`, `administrative-audit-loading-linux.png`, `administrative-audit-page-two-linux.png`, `administrative-audit-stale-linux.png`, `administrative-audit-unavailable-linux.png` |
| `web.design.visual.incident_creation_form_errors_pending_recovery_a_0d7c2a3cde` | None registered | `incident-create-confirmed-handoff-failure-linux.png`, `incident-create-expanded-details-linux.png`, `incident-create-initial-linux.png`, `incident-create-pending-linux.png`, `incident-create-recovery-short-linux.png`, `incident-create-recovery-text-spacing-linux.png`, `incident-create-recovery-zoom-linux.png`, `incident-create-required-errors-linux.png` |
| `web.design.visual.incident_import_workflow` | None registered | `incident-import-access-retry-linux.png`, `incident-import-action-checking-linux.png`, `incident-import-action-unconfirmed-linux.png`, `incident-import-admission-pending-linux.png`, `incident-import-cancel-requested-linux.png`, `incident-import-canceled-linux.png`, `incident-import-empty-linux.png`, `incident-import-failed-linux.png`, `incident-import-handoff-unavailable-linux.png`, `incident-import-observation-unavailable-linux.png`, `incident-import-queued-indeterminate-linux.png`, `incident-import-recovery-short-linux.png`, `incident-import-recovery-text-spacing-linux.png`, `incident-import-recovery-zoom-linux.png`, `incident-import-required-linux.png`, `incident-import-running-determinate-linux.png`, `incident-import-succeeded-linux.png` |
| `web.design.visual.lifecycle` | None registered | `lifecycle-closed-linux.png`, `lifecycle-comfortable-linux.png`, `lifecycle-compact-linux.png`, `lifecycle-confirmed-refresh-failure-linux.png`, `lifecycle-pending-linux.png`, `lifecycle-reason-linux.png`, `lifecycle-review-linux.png`, `lifecycle-review-narrow-linux.png`, `lifecycle-review-spacing-linux.png`, `lifecycle-review-zoom-linux.png`, `lifecycle-uncertain-linux.png` |
| `web.design.visual.membership_audit_browsing` | None registered | `membership-audit-comfortable-linux.png`, `membership-audit-compact-linux.png`, `membership-audit-cursor-recovery-linux.png`, `membership-audit-empty-linux.png`, `membership-audit-inspected-linux.png`, `membership-audit-inspected-narrow-linux.png`, `membership-audit-inspected-spacing-linux.png`, `membership-audit-inspected-zoom-linux.png`, `membership-audit-loading-linux.png`, `membership-audit-stale-linux.png` |
| `web.design.visual.membership_management_visual` | None registered | `membership-management-comfortable-linux.png`, `membership-management-compact-linux.png`, `membership-management-confirmed-refresh-failure-linux.png`, `membership-management-loading-linux.png`, `membership-management-pending-linux.png`, `membership-management-removal-narrow-linux.png`, `membership-management-removal-spacing-linux.png`, `membership-management-removal-zoom-linux.png`, `membership-management-role-linux.png`, `membership-management-uncertain-linux.png` |
| `web.design.visual.metadata_editing` | None registered | `metadata-closed-linux.png`, `metadata-comfortable-linux.png`, `metadata-compact-linux.png`, `metadata-confirmed-refresh-failure-linux.png`, `metadata-conflict-linux.png`, `metadata-dirty-linux.png`, `metadata-loading-linux.png`, `metadata-review-narrow-linux.png`, `metadata-review-spacing-linux.png`, `metadata-review-zoom-linux.png`, `metadata-saving-linux.png`, `metadata-uncertain-linux.png` |
| `web.design.visual.reference_pack_administration` | None registered | `reference-pack-cancel-requested-linux.png`, `reference-pack-canceled-linux.png`, `reference-pack-catalog-linux.png`, `reference-pack-failed-linux.png`, `reference-pack-observation-recovery-linux.png`, `reference-pack-queued-linux.png`, `reference-pack-recovery-short-linux.png`, `reference-pack-recovery-spacing-linux.png`, `reference-pack-recovery-zoom-linux.png`, `reference-pack-running-linux.png`, `reference-pack-selection-linux.png`, `reference-pack-submitted-linux.png`, `reference-pack-succeeded-linux.png` |

### 12.9 WS-H, 2026-12-23

- **Trigger.** Adopted UI contracts changed on purpose: the default label,
  order, fixed allocation and command icons of unit IF-10 (Design §7.1, §8.3
  and §3.11), the incident bar's information type, and the browsing strip's
  one position (step H-4, §2.8).
- **Extent.** 158 of the 271 goldens, from 34 of the 50 authored rows that
  own one, 23 of the 34 registry fixtures among them, and
  `tools/frontend_visual_golden_manifest.json`. The responsive fixtures
  D-VFIX-010 (`visual.fixture.narrow_desktop_workbook_shell`) and D-VFIX-011
  (`visual.fixture.compact_desktop_workbook_shell`) are among them. The 113
  goldens not replaced are the captures with no workbook bar (sign-in,
  account, administration, incident creation and import, reference packs),
  the design fixtures, and clips of the grid, the empty-query state and the
  status strip.
- **Capture settings.** Unchanged: viewport, browser zoom, masks, scroll
  normalization and capture scope. WS-H changed no visual spec, no registry
  entry and no normalization rule.
- **Refresh runs.** Two, each `make browser-e2e-visual-update`, each passed.
  Run `wsh-visual-update-20261223n` replaced 158 goldens. Reading them found
  the text-spacing overlap of §2.22 in one. After its repair run
  `wsh-visual-update-20261223r` replaced that one golden,
  `workbook-query-empty-text-spacing`, and nothing else.
- **Review before the refresh.** A first visual run
  (`wsh-visual-20261223d`) showed the overlap at 1280 px of §2.22; a second
  (`wsh-visual-20261223h`) showed the Group picker narrower on Decisions.
  Both were repaired before any golden was replaced.
- **Review of the refreshed goldens.** Every replaced golden was compared
  with its file from before the workstream: 158 captures, 180 distinct
  changed regions, on ten before-and-after contact sheets. I read all ten,
  and the bars of nine captures at full size, across the four widths, zoom
  and text spacing.
- **What the differences are.** `Base surface` for `Unsaved view`; the
  view group at its band size with the name cut inside it; an icon on Return,
  the view selector, Sort, Group, Columns and Inspect value; Clear before
  Find; the controls after the view group at one offset; menus opening under
  their moved triggers; lifecycle and presence in the metadata type, which
  moves the incident title beside them by a few pixels; `More views` and
  `Surfaces` without a box; the strip's text 1.5 px lower where it had sat
  high; the Return icon in the Network Analysis bar. The eight account-menu
  captures also lost the entry boxes that §12.8 listed as stale.
- **Second refresh.** One capture. Under text spacing at 1280 px the bar now
  reads Return, `Base sur…`, Sort, Filters, Group with the picker at its
  least size, Columns, then the trailing group, each apart from the next.
- **Ordinary passes.** Two after each refresh, all passed with 56 rows:
  `wsh-visual-pass1-20261223n`, `wsh-visual-pass2-20261223n`,
  `wsh-visual-pass1-20261223r`, `wsh-visual-pass2-20261223r`. The
  fixture-registry row and `make source-check` for `catalog`, `generated`
  and `schema` passed after the second.

| Authored row | Registry fixture | Linux golden |
| --- | --- | --- |
| `module.collaboration.visual.capture_presence_markers_same_field_conflict_res_f0a62c52a1` | `visual.fixture.presence_overflow`, `visual.fixture.same_field_conflict` | `collaboration-conflict-resolver-linux.png`, `collaboration-presence-markers-linux.png` |
| `module.collaboration.visual.the_visual_harness_asserts_same_field_conflict_m_c472bd3f9c` | None registered | `collaboration-grid-conflict-resolver-compact-linux.png`, `collaboration-grid-conflict-resolver-linux.png`, `collaboration-grid-conflict-resolver-narrow-linux.png` |
| `module.collaboration.visual.the_visual_harness_asserts_syncing_same_field_co_df11cd99bc` | None registered | `collaboration-grid-blocked-conflict-linux.png` |
| `module.entities.visual.capture_unresolved_token_resolved_chip_auto_reso_d3b74bd9d7` | `visual.fixture.mention_chip_state_matrix` | `entity-mention-chip-states-linux.png` |
| `module.entities.visual.the_visual_harness_captures_unresolved_mention_a_4b882068c7` | None registered | `record-relationships-mention-chips-linux.png` |
| `module.evidence.visual.capture_evidence_count_affordance_available_requ_cfada809e4` | `visual.fixture.evidence_affordance` | `evidence-affordance-states-linux.png` |
| `module.networkflow.visual.capture_deterministic_claimed_network_analysis_a_47b1c2cce6` | `visual.fixture.claimed_network_analysis_compact_workspace`, `visual.fixture.claimed_network_analysis_narrow_workspace`, `visual.fixture.claimed_network_analysis_workspace_states` | `network-flow-analysis-accepted-inspector-linux.png`, `network-flow-analysis-compact-saved-graphs-linux.png`, `network-flow-analysis-delete-dialog-linux.png`, `network-flow-analysis-graph-contributors-linux.png`, `network-flow-analysis-mapping-dialog-linux.png`, `network-flow-analysis-narrow-query-controls-linux.png`, `network-flow-analysis-rejected-diagnostics-linux.png`, `network-flow-analysis-saved-graph-result-linux.png` |
| `module.networkflow.visual.capture_the_seeded_network_analysis_arrival_from_89d51000e6` | None registered | `network-flow-analysis-seeded-arrival-linux.png` |
| `module.reportcomposition.visual.builder_covered_table` | `visual.fixture.report_builder_covered_table` | `report-builder-covered-table-linux.png` |
| `module.reportcomposition.visual.builder_dimmed_copy` | `visual.fixture.report_builder_dimmed_copy` | `report-builder-dimmed-copy-linux.png` |
| `module.reportcomposition.visual.builder_drafted_map` | `visual.fixture.report_builder_drafted_map` | `report-builder-drafted-map-linux.png` |
| `module.reportcomposition.visual.builder_replaced_file` | `visual.fixture.report_builder_replaced_file` | `report-builder-replaced-file-linux.png` |
| `module.reportcomposition.visual.capture_report_builder_deck_list_open_deck_and_d_64c3e50c5b` | `visual.fixture.report_builder_workspace_states` | `report-builder-deck-list-linux.png`, `report-builder-diagram-drawer-linux.png`, `report-builder-drawing-linux.png`, `report-builder-image-marks-linux.png`, `report-builder-incident-panel-linux.png`, `report-builder-open-deck-linux.png` |
| `module.savedviews.visual.capture_saved_view_selector_active_chips_grouped_3da7859cdc` | `visual.fixture.empty_successful_query`, `visual.fixture.saved_view_query_controls_and_grouped_result` | `workbook-query-empty-text-spacing-linux.png`, `workbook-query-empty-zoom-200-linux.png`, `workbook-query-saved-view-query-controls-linux.png`, `workbook-view-bar-filter-editing-overflow-linux.png`, `workbook-view-bar-long-columns-linux.png`, `workbook-view-bar-maximum-pressure-base-linux.png`, `workbook-view-bar-maximum-pressure-compact-linux.png`, `workbook-view-bar-maximum-pressure-narrow-linux.png`, `workbook-view-bar-ordered-maximum-sort-linux.png`, `workbook-view-bar-saved-view-actions-linux.png`, `workbook-view-bar-saved-view-clean-linux.png`, `workbook-view-bar-saved-view-modified-linux.png`, `workbook-view-bar-text-spacing-linux.png`, `workbook-view-bar-zoom-200-linux.png` |
| `module.timeline.visual.the_visual_harness_captures_a_deterministic_time_a19d57e206` | None registered | `timeline-grid-timeline-default-linux.png` |
| `module.workbook.visual.capture_anchored_evidence_metadata_party_selecti_8613833fa4` | None registered | `anchored-evidence-authoring-linux.png`, `anchored-evidence-authoring-narrow-linux.png`, `anchored-evidence-party-narrow-linux.png`, `anchored-evidence-uncertain-linux.png`, `anchored-evidence-uncertain-narrow-linux.png` |
| `module.workbook.visual.capture_default_timeline_workbook_shell_with_vie_c06bbcbee0` | `visual.fixture.compact_desktop_workbook_shell`, `visual.fixture.default_timeline_workbook_shell`, `visual.fixture.narrow_desktop_workbook_shell` | `incident-directory-compact-desktop-workbook-shell-linux.png`, `incident-directory-default-timeline-workbook-shell-linux.png`, `incident-directory-narrow-desktop-workbook-shell-linux.png` |
| `module.workbook.visual.capture_inspector_details_relationships_evidence_a56cae74ea` | `visual.fixture.base_inspector`, `visual.fixture.inspector_compact_actions`, `visual.fixture.inspector_narrow_technical_details` | `workbook-inspector-attached-edit-linux.png`, `workbook-inspector-compact-actions-linux.png`, `workbook-inspector-details-linux.png`, `workbook-inspector-history-linux.png`, `workbook-inspector-narrow-technical-details-linux.png`, `workbook-inspector-public-error-linux.png`, `workbook-inspector-relationships-linux.png`, `workbook-inspector-retained-draft-linux.png`, `workbook-inspector-rollback-preview-linux.png` |
| `module.workbook.visual.capture_referenced_by_collapsed_and_expanded_and_ec00c7e563` | None registered | `workbook-inspector-coordination-subgroup-narrow-linux.png`, `workbook-inspector-referenced-by-collapsed-linux.png`, `workbook-inspector-referenced-by-expanded-linux.png` |
| `module.workbook.visual.capture_save_state_pending_replay_transaction_re_70f3e80a67` | None registered | `timeline-mutation-pending-replay-status-linux.png`, `timeline-mutation-transaction-recovery-panel-compact-linux.png`, `timeline-mutation-transaction-recovery-panel-linux.png`, `timeline-mutation-transaction-recovery-panel-narrow-linux.png` |
| `module.workbook.visual.contextual_task_decision_creation` | None registered | `contextual-decision-authoring-linux.png`, `contextual-decision-authoring-narrow-linux.png`, `contextual-decision-recovery-linux.png`, `contextual-decision-recovery-narrow-linux.png`, `contextual-decision-references-narrow-linux.png`, `contextual-task-request-authoring-linux.png`, `contextual-task-request-authoring-narrow-linux.png`, `contextual-task-request-recovery-linux.png`, `contextual-task-request-recovery-narrow-linux.png`, `contextual-task-request-references-narrow-linux.png` |
| `module.workbook.visual.coordination_create_authoring_recovery` | `visual.fixture.contextual_coordination_creation` | `coordination-handoff-authoring-linux.png`, `coordination-lesson-authoring-linux.png`, `coordination-recovery-linux.png`, `coordination-recovery-narrow-linux.png`, `coordination-source-narrow-linux.png`, `coordination-status-review-authoring-linux.png` |
| `module.workbook.visual.decision_supersession_review_recovery` | None registered | `decision-supersession-accepted-linux.png`, `decision-supersession-review-linux.png`, `decision-supersession-review-narrow-linux.png` |
| `module.workbook.visual.indicator_lifecycle_authoring` | `visual.fixture.indicator_lifecycle_authoring` | `indicator-lifecycle-authoring-linux.png`, `indicator-lifecycle-authoring-narrow-linux.png` |
| `module.workbook.visual.indicator_observations_authoring` | `visual.fixture.indicator_observations_authoring` | `indicator-observation-authoring-linux.png`, `indicator-observation-authoring-narrow-linux.png` |
| `module.workbook.visual.note_create_authoring_recovery` | None registered | `linked-note-authoring-linux.png`, `linked-note-authoring-narrow-linux.png`, `linked-note-recovery-linux.png`, `linked-note-recovery-narrow-linux.png`, `linked-note-source-narrow-linux.png` |
| `module.workbook.visual.ordinary_create_authoring_recovery` | None registered | `ordinary-closed-retained-narrow-linux.png`, `ordinary-recovery-1280-linux.png`, `ordinary-recovery-390-linux.png`, `ordinary-reference-authoring-linux.png` |
| `module.workbook.visual.preferences` | None registered | `workbook-preferences-comfortable-linux.png`, `workbook-preferences-compact-linux.png`, `workbook-preferences-confirmed-stale-linux.png`, `workbook-preferences-uncertain-linux.png`, `workbook-preferences-uncertain-narrow-linux.png`, `workbook-preferences-unset-linux.png` |
| `module.workbook.visual.timeline_capture_actions` | None registered | `timeline-supersession-accepted-linux.png`, `timeline-supersession-authoring-linux.png`, `timeline-supersession-review-linux.png`, `timeline-supersession-review-narrow-linux.png` |
| `web.design.visual.account_menu_root_and_nested_viewport_states_cef60727cc` | None registered | `account-menu-controls-compact-linux.png`, `account-menu-controls-narrow-linux.png`, `account-menu-controls-short-linux.png`, `account-menu-long-label-text-spacing-linux.png`, `account-menu-long-label-zoom-linux.png`, `account-menu-workbook-root-linux.png` |
| `web.design.visual.lifecycle` | None registered | `lifecycle-closed-linux.png`, `lifecycle-comfortable-linux.png`, `lifecycle-compact-linux.png`, `lifecycle-confirmed-refresh-failure-linux.png`, `lifecycle-pending-linux.png`, `lifecycle-reason-linux.png`, `lifecycle-review-linux.png`, `lifecycle-review-narrow-linux.png`, `lifecycle-review-spacing-linux.png`, `lifecycle-review-zoom-linux.png`, `lifecycle-uncertain-linux.png` |
| `web.design.visual.membership_audit_browsing` | None registered | `membership-audit-comfortable-linux.png`, `membership-audit-compact-linux.png`, `membership-audit-cursor-recovery-linux.png`, `membership-audit-empty-linux.png`, `membership-audit-inspected-linux.png`, `membership-audit-inspected-narrow-linux.png`, `membership-audit-inspected-spacing-linux.png`, `membership-audit-inspected-zoom-linux.png`, `membership-audit-loading-linux.png`, `membership-audit-stale-linux.png` |
| `web.design.visual.membership_management_visual` | None registered | `membership-management-comfortable-linux.png`, `membership-management-compact-linux.png`, `membership-management-confirmed-refresh-failure-linux.png`, `membership-management-loading-linux.png`, `membership-management-pending-linux.png`, `membership-management-removal-narrow-linux.png`, `membership-management-removal-spacing-linux.png`, `membership-management-removal-zoom-linux.png`, `membership-management-role-linux.png`, `membership-management-uncertain-linux.png` |
| `web.design.visual.metadata_editing` | None registered | `metadata-closed-linux.png`, `metadata-comfortable-linux.png`, `metadata-compact-linux.png`, `metadata-confirmed-refresh-failure-linux.png`, `metadata-conflict-linux.png`, `metadata-dirty-linux.png`, `metadata-loading-linux.png`, `metadata-review-narrow-linux.png`, `metadata-review-spacing-linux.png`, `metadata-review-zoom-linux.png`, `metadata-saving-linux.png`, `metadata-uncertain-linux.png` |

### 12.10 One view-group size, 2026-12-23

- **Trigger.** An adopted UI contract changed on purpose: Design 0.11.1
  gives the View bar's surface/view group one size, 15rem, in the narrow
  and compact bands too (maintainer answer "Widen to 15rem"; §2.22).
- **Extent.** 34 of the 271 goldens, from 15 of the 50 authored rows that
  own one, 7 of the 34 registry fixtures among them, and
  `tools/frontend_visual_golden_manifest.json`. The responsive fixtures
  D-VFIX-010 (`visual.fixture.narrow_desktop_workbook_shell`) and D-VFIX-011
  (`visual.fixture.compact_desktop_workbook_shell`) are among them. Every
  replaced golden is a capture 1024 px or 768 px wide; no capture of the
  base band failed its comparison.
- **Capture settings.** Unchanged: viewport, browser zoom, masks, scroll
  normalization and capture scope. No visual spec, registry entry or
  normalization rule changed.
- **Review before the refresh.** The ordinary visual run
  `w15-visual-20261223v` failed 34 comparisons in 15 rows. Each actual image
  was compared with its golden: 18 distinct changed regions on three
  contact sheets, all read, and the bars of seven captures and one
  lifecycle capture at full size.
- **What the differences are.** The view group is 240 px wide where it was
  192 px or 160 px; the name shows more characters (`Workbook vi…` for
  `Workbo…`, `Workbook vie…` for `Wor…`, `Base surface` whole for `Base
  surf…`); the controls after the group sit 48 px or 80 px further right
  and their open menus with them, which uncovers or covers what lies under
  a menu; the trailing group stays at the bar's end. In the four lifecycle
  captures only the group's actions control moves, under the panel.
- **Refresh run.** `make browser-e2e-visual-update`, run
  `w15-visual-update-20261223w`, passed and replaced exactly the 34 failing
  comparisons. 32 of the 34 new goldens are identical to the images
  reviewed; two differ in one or two pixels by at most 14 of 255 in a
  channel.
- **Ordinary passes.** Two, both passed with 56 rows:
  `w15-visual-pass1-20261223w` and `w15-visual-pass2-20261223w`. The
  fixture-registry row and `make source-check` for `catalog`, `generated`
  and `schema` passed after them.

| Authored row | Registry fixture | Linux golden |
| --- | --- | --- |
| `module.collaboration.visual.the_visual_harness_asserts_same_field_conflict_m_c472bd3f9c` | None registered | `collaboration-grid-conflict-resolver-compact-linux.png`, `collaboration-grid-conflict-resolver-narrow-linux.png` |
| `module.savedviews.visual.capture_saved_view_selector_active_chips_grouped_3da7859cdc` | None registered | `workbook-view-bar-maximum-pressure-compact-linux.png`, `workbook-view-bar-maximum-pressure-narrow-linux.png` |
| `module.workbook.visual.capture_anchored_evidence_metadata_party_selecti_8613833fa4` | None registered | `anchored-evidence-authoring-narrow-linux.png`, `anchored-evidence-party-narrow-linux.png`, `anchored-evidence-uncertain-narrow-linux.png` |
| `module.workbook.visual.capture_default_timeline_workbook_shell_with_vie_c06bbcbee0` | `visual.fixture.compact_desktop_workbook_shell`, `visual.fixture.narrow_desktop_workbook_shell` | `incident-directory-compact-desktop-workbook-shell-linux.png`, `incident-directory-narrow-desktop-workbook-shell-linux.png` |
| `module.workbook.visual.capture_inspector_details_relationships_evidence_a56cae74ea` | `visual.fixture.inspector_compact_actions`, `visual.fixture.inspector_narrow_technical_details` | `workbook-inspector-compact-actions-linux.png`, `workbook-inspector-narrow-technical-details-linux.png` |
| `module.workbook.visual.capture_save_state_pending_replay_transaction_re_70f3e80a67` | None registered | `timeline-mutation-transaction-recovery-panel-compact-linux.png`, `timeline-mutation-transaction-recovery-panel-narrow-linux.png` |
| `module.workbook.visual.contextual_task_decision_creation` | None registered | `contextual-decision-authoring-narrow-linux.png`, `contextual-decision-recovery-narrow-linux.png`, `contextual-decision-references-narrow-linux.png`, `contextual-task-request-authoring-narrow-linux.png`, `contextual-task-request-recovery-narrow-linux.png`, `contextual-task-request-references-narrow-linux.png` |
| `module.workbook.visual.coordination_create_authoring_recovery` | `visual.fixture.contextual_coordination_creation` | `coordination-source-narrow-linux.png` |
| `module.workbook.visual.decision_supersession_review_recovery` | None registered | `decision-supersession-review-narrow-linux.png` |
| `module.workbook.visual.indicator_lifecycle_authoring` | `visual.fixture.indicator_lifecycle_authoring` | `indicator-lifecycle-authoring-narrow-linux.png` |
| `module.workbook.visual.indicator_observations_authoring` | `visual.fixture.indicator_observations_authoring` | `indicator-observation-authoring-narrow-linux.png` |
| `module.workbook.visual.note_create_authoring_recovery` | None registered | `linked-note-authoring-narrow-linux.png`, `linked-note-recovery-narrow-linux.png`, `linked-note-source-narrow-linux.png` |
| `module.workbook.visual.timeline_capture_actions` | None registered | `timeline-supersession-review-narrow-linux.png` |
| `web.design.visual.account_menu_root_and_nested_viewport_states_cef60727cc` | None registered | `account-menu-controls-compact-linux.png`, `account-menu-controls-narrow-linux.png`, `account-menu-long-label-text-spacing-linux.png` |
| `web.design.visual.lifecycle` | None registered | `lifecycle-closed-linux.png`, `lifecycle-confirmed-refresh-failure-linux.png`, `lifecycle-pending-linux.png`, `lifecycle-uncertain-linux.png` |

### 12.11 The name keeps its room, 2026-12-23

- **Trigger.** An intended change to how the surface/view group divides its
  room under text spacing (maintainer answer "Give the name room in that
  state"; §2.22). Design states no rule for it.
- **Extent.** One golden of 271,
  `workbook-view-bar-text-spacing-linux.png`, of the authored row
  `module.savedviews.visual.capture_saved_view_selector_active_chips_grouped_3da7859cdc`,
  which has no registry fixture, and
  `tools/frontend_visual_golden_manifest.json`.
- **Capture settings.** Unchanged: viewport, browser zoom, masks, scroll
  normalization and capture scope.
- **Review before the refresh.** The ordinary visual run
  `mod-visual-20261223ae` failed that one comparison. The capture is a
  modified private view under text spacing at 1440 px. The group read `b…
  private ▾ Modified ···` and reads `br… pr… ▾ Modified ···`: the name has
  its four characters' room and the scope label is cut. Nothing else in the
  image differs.
- **Refresh run.** `make browser-e2e-visual-update`, run
  `name-visual-update-20261223af`, passed and replaced that golden only; the
  new golden is identical to the image reviewed.
- **Ordinary passes.** Two, both passed with 56 rows:
  `name-visual-pass1-20261223af` and `name-visual-pass2-20261223af`. The
  fixture-registry row and `make source-check` for `catalog`, `generated`
  and `schema` passed after them.

### 12.12 WS-I, 2026-12-24

- **Trigger.** Intended changes of interface text and two layouts
  (maintainer answer "Start WS-I"; §2.23, §7.9): the browsing strip's
  sentence, `Open saved view`, the list timestamp, the `Occurred` entry of
  the audit details, the directory title as a control, and the dock width
  of the 1024 to 1279 px band (Design §7.4).
- **Extent.** 103 goldens of 271 in the first refresh, and
  `tools/frontend_visual_golden_manifest.json`. They belong to 29 authored
  rows: three of `module.collaboration.visual`, two of
  `module.entities.visual`, one each of `module.evidence.visual`,
  `module.reportcomposition.visual`, `module.savedviews.visual` and
  `module.timeline.visual`, fourteen of `module.workbook.visual` and six of
  `web.design.visual`. No registry fixture changed.
- **Capture settings.** Viewport, browser zoom, masks, scroll normalization
  and capture scope are unchanged. Two normalization replacements changed
  with the text they stand for: `directory-updated-at` from
  `2025-01-01T00:00:00Z` to `2025-01-01 00:00:00 UTC`, and
  `report-builder-deck-changed` from `Jan 1, 2025, 12:00 AM` to
  `2025-01-01 00:00:00 UTC`. The seven `history-time` rules hold the
  replacement they held before the workstream.
- **Review before the first refresh.** The ordinary run
  `wsi-visual-20261223e` failed 103 comparisons. Every distinct changed
  region was read on contact sheets of old and new crops:
  - 81 captures differ only in the strip's sentence (`N records loaded; end
    of current results.` to `N rows.`).
  - The directory capture shows the list timestamp, narrower columns and
    the title as a control. Its title's text sat 1 px right of the lines
    above and below; corrected before the refresh, and the refreshed golden
    measures all three lines at the same edge.
  - The deck list shows `2025-01-01 00:00:00 UTC`.
  - Three captures at 1024 px show the dock at 460.8 px where it was 560 px:
    the conflict resolver, the transaction recovery panel and the
    inspector's technical details.
  - The audit captures show the list timestamp in the table and `Occurred`
    with the complete value first in the details, which moves the entries
    after it.
  - The saved-view actions capture shows `Open saved view`.
  - The History captures showed the time without `+00:00`, which Design
    does not allow (§2.23). They were refreshed in that state and again
    after the correction.
- **Refresh runs.** `make browser-e2e-visual-update`, run
  `wsi-visual-update-20261223g`, replaced those 103 goldens and no other;
  the set replaced equals the set reviewed. After History's offset was
  restored, run `wsi-visual-update-20261224h` replaced 3 goldens:
  `workbook-inspector-history-linux.png`,
  `workbook-inspector-public-error-linux.png`,
  `workbook-inspector-rollback-preview-linux.png`.
  In them the event's time reads `2025-01-01 00:00:00 UTC +00:00` again and
  the strip's sentence is the new one.
- **Ordinary passes.** Two after each refresh, all four passed with 56
  rows: `wsi-visual-pass1-20261223g`, `wsi-visual-pass2-20261223g`,
  `wsi-visual-pass1-20261224h` and `wsi-visual-pass2-20261224h`. The
  fixture-registry row and `make source-check` for `catalog`, `generated`
  and `schema` passed after each.
- **Not compared strictly.** Goldens that passed unchanged were not compared
  with fresh captures, so a faint difference within the comparison's
  tolerance would not show here.

### 12.13 Icon field actions, 2026-12-24

- **Trigger.** An intended change: Copy and Edit in an inspector field are
  icon buttons (step G-4; Design §12.4 as adopted with unit IF-9).
- **Extent.** 17 goldens of 271, all of inspectors, in seven authored rows
  of `module.workbook` and `module.evidence`, and
  `tools/frontend_visual_golden_manifest.json`: `contextual-decision-authoring`,
  `contextual-task-request-authoring`, `decision-supersession-review`,
  `evidence-affordance-states`, `linked-note-authoring`,
  `timeline-supersession-authoring`, `timeline-supersession-review`,
  `workbook-inspector-attached-edit`,
  `workbook-inspector-destructive-confirmation`, `workbook-inspector-details`,
  `workbook-inspector-history`, `workbook-inspector-public-error`,
  `workbook-inspector-referenced-by-collapsed`,
  `workbook-inspector-referenced-by-expanded`,
  `workbook-inspector-relationships`, `workbook-inspector-retained-draft` and
  `workbook-inspector-rollback-preview`.
- **Capture settings.** Unchanged: viewport, browser zoom, masks, scroll
  normalization and capture scope.
- **Review before the refresh.** The ordinary visual run
  `wsk-visual-20261224c` failed those 17 comparisons and no other. Where
  field rows show, an icon stands where `Copy` or `Edit` stood and the row's
  label and value are where they were. In four captures that show content
  below field rows (`decision-supersession-review`,
  `evidence-affordance-states` and the two `referenced-by` captures) that
  content sits 1 px higher or lower and nothing else differs. The
  confirmation element is 102 px tall where it was 103. Six pairs were read
  by eye; the others were checked by the rows that differ.
- **An earlier run.** `wsk-visual-20261224b`, on the zero-height form of the
  baseline rule, failed 23 comparisons with row text 1 px lower. No golden
  was written from it.
- **Refresh run.** `make browser-e2e-visual-update`, run
  `wsk-visual-update-20261224d`, passed and replaced exactly those 17
  goldens, checked against a copy taken before it.
- **Ordinary passes.** Two, both passed with 56 rows:
  `wsk-visual-pass1-20261224d` and `wsk-visual-pass2-20261224d`. The
  fixture-registry row and `make source-check` for `catalog`, `generated`
  and `schema` passed after them.
- **Not determined.** Why content below the field rows moved by 1 px. The
  rows above it keep their whole-pixel positions, so the cause is a change
  of less than a pixel in their height; it was stable over three runs.

### 12.14 One status strip on extension workspaces, 2026-12-24

- **Trigger.** An intended change: the fix of findings N-1 and R-1 of the
  [other surfaces findings](other-surfaces-review-findings-tracker.md) (§7
  there). Network Analysis and the Report builder take the workbook's status
  strip complete, in its one container.
- **Extent.** 19 goldens of 271, in seven authored rows of
  `module.networkflow` and `module.reportcomposition`, and
  `tools/frontend_visual_golden_manifest.json`: the nine
  `network-flow-analysis-*` captures that show the footer
  (`accepted-inspector`, `compact-saved-graphs`, `delete-dialog`,
  `graph-contributors`, `mapping-dialog`, `narrow-query-controls`,
  `rejected-diagnostics`, `saved-graph-result` and `seeded-arrival`) and all
  ten `report-builder-*` captures. `network-flow-analysis-filtered-empty-grid`
  did not change.
- **Capture settings.** Unchanged: viewport, browser zoom, masks, scroll
  normalization and capture scope.
- **Review before the refresh.** The ordinary visual run
  `menu-visual-20261224e` failed those 19 comparisons and no other. In the
  Network Analysis captures the difference lies in the footer band alone: the
  strip has the workbook's type and padding, and the workspace's status sits
  beside the save status in the quieter ink. In the Report builder captures
  the footer is one line with the strip's boundary, the slide is larger and
  the notes field lower, because the work area has the 20 px the second
  footer line took. Before-and-after pairs
  were read for the footer at 1440, 1024 and 768 px on Network Analysis and
  for the open deck and the deck list of the Report builder; the other
  captures were sorted by where they differ.
- **A second review.** `narrow-query-controls` showed the strip over the
  lower edge of the open filter editor. The editor now floats clear of the
  strip; the capture was read again from `menu-nf-visual-20261224g` before the
  refresh.
- **Refresh.** `make browser-e2e-visual-update`, run
  `menu-visual-update-20261224h`. It replaced exactly those 19 goldens. Four
  of them differ from the capture that was read by 1 to 23 pixels at a channel
  difference of at most 3, which is rendering noise between two runs.
- **After the refresh.** Two ordinary visual passes,
  `menu-visual-pass1-20261224h` and `menu-visual-pass2-20261224h`, 56 passed
  in each. The registry row and `make source-check` for `catalog`, `generated`
  and `schema` passed after them.
- **Not covered.** No capture shows the open `More views` menu on either
  workspace.
