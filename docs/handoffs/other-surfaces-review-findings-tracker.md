# Other surfaces review findings tracker

Status, 2026-12-25: **in progress; WS-1 to WS-7, WS-10 and WS-P are done and uncommitted. WS-2 (§9.18) built G-6 to G-9 and repaired two `make check` rows that earlier work had broken; the generated descriptor that the second repair left unused is removed (§9.19). WS-3 (§9.20) built G-10, G-11 and G-30: one paging control, shared timestamps with a lint rule, and one count function. WS-4 (§9.22) built G-12 to G-16 and G-29: a never-editing grid draws no state over its rows, the Network Analysis grids share one frame, the rows view keeps three rows at every supported size by collapsing its query controls, each view has one primary command, workbook cell editors are named by field and row, and Saved graphs sits inside the margins. WS-5 (§9.23) built G-17 to G-19, G-31 and G-34: field groups and labels come from the control layer, six tables share one presentation, band layouts are rules with no `!important`, a name's error waits for input in the save-graph dialog, and three forms share one file chooser whose command stays available with no file. WS-10 (§9.24) built G-32 and G-33: the Security tab asks only for what the account's authenticator state calls for, the Controls drawer and the Account settings dialog take their header and close control from one part, and three cards keep the card's padding in every density. WS-P (§9.25) built G-28: one function creates every membership together with the member's workbook-preference object, and migration 60 gives one to each membership that had none. WS-6 (§9.26) built G-20 to G-22 and G-27: an armed tool and `Dim` are toggle buttons of the button family, the builder's seven native buttons are picture parts that the control layer paints, a presentation hears its keys on the document, and 44 spec files of the three surfaces fail a row on a page error or an unexpected console error. WS-7 (§9.27, §9.28): the 304 strings the maintainer accepted on 2026-12-25 are applied, a lint rule fails interface text of the three areas that holds one of Design §12.8's four terms, and 81 goldens are refreshed; the 33 further strings found on the way are applied too (§9.29), with 26 more goldens refreshed.** These are the findings of step
K-2 of the
[workbook interaction feedback remediation](workbook-interaction-feedback-remediation-tracker.md):
one rendered walk of Network Analysis, the Report builder and deployment
administration after the control layer changed them. That effort puts new
findings out of its scope (§10), so they were recorded and not fixed. Since
then N-1 and R-1 are fixed, on the maintainer's "Yes, fix the menu" of
2026-12-24 (§7), and so is the status text found on the way (§8). §9 plans the
rest as the next refactoring iteration. Its ten decisions were accepted on
2026-12-24 (§9.4). Of the seven Design units they need, five are adopted in
Design 0.12.0 (OS-2 to OS-5 and OS-7). The first drafts of OS-1 and OS-6
were withheld: the recheck before adoption found that each contradicts
adopted text. Their second drafts were adopted the same day in Design 0.13.0
(§9.10). Every unit the iteration needs is now adopted. The baseline, WS-0,
was taken the same day (§9.11): the scans were rerun, 433 rows pass, a second walk
covered most of §6 and added findings N-8 to N-12, R-6, R-7 and A-5 to
A-13, and two figures of the plan are corrected. On the maintainer's "Add
them all" the new findings joined the plan (§9.12): fifteen of the sixteen,
since tracing R-7 in source withdrew it. Eight of the plan's gaps are
extended and eight gaps are new, G-27 to G-34, with two more decisions, D-11
and D-12. The maintainer accepted both ("Accept both") and then adopted
their units ("Adopt both"): OS-8 in Core 01 and Core 04, and OS-9 in Design
§12.5, which makes Design 0.14.0 (§9.10). WS-1 was started on the
maintainer's "Start WS-1" (§9.13): G-1, G-2 and G-4 are done, and G-3 for the
18 names on no element and for 17 unread IDs. Finding F-8 was wrong, since
the repository already checks unused exports with Fallow, so G-5 is replaced
by a proposal that waits for the maintainer. On the maintainer's "Remove all
25" the names that only tests used were deleted with their tests (§9.14):
44 declarations and 6 re-exports once the declarations they alone held up
were counted. The harness specification
requires its own revision before that enforcement is implemented, so the
guard was drafted as unit OS-10 (§9.10); it stays in
`make ci` and has no exception list. On the maintainer's "Adopt and build"
OS-10 is adopted and the guard is built (§9.15): the dead-code gate has a
fifth report that rejects code only tests reach. To pass it, three fixture
modules took the test-support name, and `useTransientMessageController` was
deleted with its test; G-8 restores it with its consumer, which the
maintainer confirmed ("Keep it deleted"). The 24 unread IDs on commands
and inputs are settled (§9.16): 9 deleted, 14 given a check, and
`saved-graph-reload` kept because production looked it up. On the
maintainer's "Build it" the selector check designed there is built (§9.17):
`make lint CHECK=frontend-boundary` now fails on a selector name or test-ID
function that production does not render or no test reads, and on a
production read of the test attribute. What it reported across the client
is settled: 26 names and 18 functions deleted, 6 names and 3 functions
given a check, and the five modules that found a focus target by test ID
use refs, shell landmarks or focus keys. It cannot see an ID that a test
writes as raw text; two IDs it reported for that reason are restored, and
graph entries are now matched through patterns of the contract. WS-1's
five gaps are done. On the maintainer's "Start WS-2" the four gaps of WS-2
are built (§9.18): the filter editor is placed from its summary inside the
workspace, the Report builder's header reads `Deck Saved`, the status strip
takes typed items and ends a confirmation after five seconds, and the
incident directory states its result in one live region. Its verification
found two `make check` rows that earlier work had broken, one of them in
the pushed commit `41199e16f`; both are repaired, and `make check` passes.
On the maintainer's "Remove it" the generated Network Flow descriptor, which
no production code read any more, is removed from the generator and the
browser package (§9.19).
On the maintainer's "Start WS-3" the three gaps of WS-3 are built (§9.20).
On "Add them" of 2026-12-25 the pagers that WS-3 found outside its three
areas joined the plan (§9.21): G-35 for seven workbook lists and G-36 for
Committed sources in Imports, both in WS-8, with one decision, D-13, which
the maintainer answered the same day ("Load more"): the list appends.
Reading the nine sites corrected findings F-22 and F-23.
On the maintainer's "Start WS-4" the six gaps of WS-4 are built (§9.22). One
finding outside it, F-26, is recorded and not planned.
On the maintainer's "Start WS-5" the five gaps of WS-5 are built (§9.23).
Four findings outside it, F-27 to F-30, are recorded and not planned.
On the maintainer's "Start ws10" the two gaps of WS-10 are built (§9.24).
Six findings outside it, F-31 to F-36, are recorded and not planned.
On the maintainer's "Start WS-P" the gap of WS-P is built (§9.25). Three
findings outside it, F-37 to F-39, are recorded and not planned.
On the maintainer's "Start ws 6" the four gaps of WS-6 are built (§9.26).
Five findings outside it, F-40 to F-44, are recorded and not planned.
On the maintainer's "Start WS-7" the wording was proposed (§9.27), and on
"Add the wider set" the proposal took in the strings of F-45; F-46 stays
recorded. On "Accept the strings" the 304 rows are applied (§9.28), and on
"Apply the 33" the further strings found on the way (§9.29). Seven findings
outside them, F-47 to F-53, are recorded. On "Fix the test" F-51 is fixed at
its cause, the confirmation clock (§9.30); the other six are not planned.
On the maintainer's "Start WS-8" the four gaps of WS-8 are built (§9.31).
Six findings outside it, F-54 to F-59, are recorded and not planned.
On the maintainer's "Start WS-9" the iteration is validated and handed off
(§9.32): the scans and both guards report nothing, the rows outside
`make check` and `make check` itself pass, and all 36 gaps are done. Two
findings of its strict golden comparison, F-60 and F-61, are recorded and
not planned. On the maintainer's "Commit the tree on to main" the iteration
is one commit on `main`, the commit that holds this sentence. It was
pushed to `origin` later that day, once the 17 operation rows that only
`make ci` starts had run and passed. On "Go through them" the maintainer
answered the 18 open decisions of both efforts (§9.33). On "Write the
plan" the next iteration is planned in §10: 30 gaps in fourteen
workstreams, with seven new decisions and eighteen specification units to
draft. The maintainer accepted the seven decisions as recommended. Fifteen
of the units were drafted as proposed text (§10.11). On "Adopt the twelve",
twelve are adopted and applied, one of them in part; three are drafted and
held, and three are not drafted. On "Commit it" the adopted text, its
Appendix J record and both trackers are one commit on `main`, the commit
that holds this sentence; it is not pushed. On "Start WS-20" the second
iteration's baseline is taken (§10.12): the scans and both guards report
nothing, two of the three intermittent failures are reproduced, the cause
of one differs from what its gap assumed, both traces are recorded and
eight findings are added (F-66 to F-73). On "Commit it" the baseline's
record is one commit on `main`, the commit that holds this sentence; it is
not pushed. On "Add the findings" the eight findings have gaps: six new
ones (G-67 to G-72) and two that join G-41 and G-52. On "Accept all four"
the decisions D-21 to D-24 are accepted as recommended, and the two units
they need, OS-29 and OS-30, are drafted as proposed text in §10.11. On
"Adopt both" the two are adopted and applied: Design is 0.16.0, under the
Appendix J record "Other surfaces OS-29 and OS-30". On "Commit it" that
adoption, the gaps of the eight findings and the four decisions are one
commit on `main`, the commit that holds this sentence; it is not pushed.
On "Start WS-22" the four run-failure gaps are built (§10.13): a picture
stays on the slide while its covers change, the grid closes a moved editor
before it reselects, the inspector row names the presentation its size
shows, and every browser row rejects runtime errors. The three rows pass 20
of 20 stress runs and the five browser suites pass. On "Commit it" WS-22
is one commit on `main`, the commit that holds this sentence; it is not
pushed. On "Start WS-23" the first part of G-41 is built (§10.14): a
command says `pending` for its own request and keeps focus while it runs,
at the 42 commands that declared a busy state. The trace showed that focus
is also lost when a request ends on a command that is then unavailable, so
the gap has a second part, which needed decision D-25 and unit OS-31. On
"Adopt OS-31" the unit is adopted and applied: Design is 0.17.0, under the
Appendix J record "Other surfaces OS-31", and the rest of G-41 is built on
it (§10.15): a command that becomes unavailable while it holds focus keeps
it until focus departs, and no call site writes `aria-disabled` on a
command of the layer. G-42 is rewritten from adopted text. On "Adopt
OS-32" its unit is adopted and applied: Design is 0.18.0, under the
Appendix J record "Other surfaces OS-32", and G-42 is built on it (§10.16):
one shared part appends at the seventeen lists, its command keeps keyboard
focus through each read, and no added row takes focus. Thirteen goldens
were refreshed once for the workstream. On "Commit WS-23" the workstream
is one commit on `main`, the commit that holds this sentence; it is not
pushed. It takes this workstream's passages of Design and Appendix J and
leaves another session's specification edits uncommitted in the checkout
(§10.16). On "Start WS-24" two of its three gaps are built (§10.17):
closing an inspector returns focus to what it was opened from, through one
owner on every surface, and a scrollport nested in the inspector body takes
the movement of content that arrives in it. G-43 was rewritten from its
trace, and the browser suites corrected two readings of it. No capture
differs and no golden was refreshed. G-44 waits for unit OS-20, which is
drafted and held. Two findings, F-79 and F-80, are recorded and not
planned. On "Commit ws-24" the two built gaps are one commit on `main`,
the commit that holds this sentence; it is not pushed, and it leaves the
other session's specification edits uncommitted in the checkout. On
"Start WS-25" three of its four gaps are built (§10.18): a cell shows what
an inspector submitted, and is empty after Clear contents, while its write
is pending; `Update` sits beside the unsaved change under the control and
exists only while a draft does; and a conflict of a joined write is shown
at its own field. G-46 and G-47 were rewritten first, one from its trace
and one against the adopted text. Two goldens were refreshed once and one
is new. G-48 waits for unit OS-22, which is drafted and held. Three
findings, F-81 to F-83, are recorded and not planned. On "Commit to
main" the three built gaps are one commit on `main`, the commit that holds
this sentence; it is not pushed, and it leaves the other session's
specification edits uncommitted in the checkout. On "Start Ws-27" its
six gaps are built (§10.19): a pending authenticator setup is reopened by
the page that began it and stated with its end time elsewhere; the shell's
dialogs share the drawer's header; the incident directory and Reference
packs say one true thing; a failed job says why; a member is changed in
the member's own card; and `Clear contents` and the Import panel say why
editing is withheld. G-52, G-69 and G-71 were rewritten before their
build, and six sentences were accepted first. 73 goldens were refreshed
once and one is new. Two findings, F-84 and F-85, are recorded and not
planned. On "Commit WS-27" the six gaps are one commit on `main`, the
commit that holds this sentence; it is not pushed, and it leaves the other
session's specification edits uncommitted in the checkout. On "Start
WS-28" its three gaps are built (§10.20): a table's removal is stated once,
by the table's name; the view switches of Network Analysis are tabs that
say which one is selected; and the rejected-rows grid shows its two narrow
headers whole. G-53 was rewritten before its build, and two strings were
accepted first. One golden was refreshed. Three findings, F-86 to F-88, are
recorded and not planned; F-88 is one stressed repetition of the delete row
that lost the notice under the pointer. On "Trace F-88 first" its cause is
established (§10.21): React does not deliver the pointer's arrival when the
element the pointer came from was removed, so the notice's clock is not
held. On "Fix the hold" it is fixed in the shared clock (§10.22), which now
takes its holds from the browser's own events. On "Yes, commit ws-28 and
the hold fix to main" WS-28 and the fix are one commit on `main`, the
commit that holds this sentence; it is not pushed, and it leaves the other
session's specification edits uncommitted in the checkout. On "Read the current
state, and update WS-29" the workstream is read again at `main@514e6a161`,
22 commits of other threads above this iteration's last, and rewritten
(§10.23): three parts that each commit alone, corrected counts in its five
gaps, three findings (F-89 to F-91), five open decisions (D-27 to D-31)
and three units to draft (OS-33 to OS-35). Only this tracker changed for
it. On "Accept all five" D-27 to D-31 are accepted as recommended. The 37
disclosures are sorted (§10.24), and units OS-33 to OS-35 are drafted in
§10.11; OS-33 has two forms and is not adopted. Two findings, F-92 and
F-93, are recorded and not planned. On "Yes, Adopt OS-34 and OS-35" those
two units are adopted and applied: Design is 0.21.0 with criteria
`D-AC-114` and `D-AC-115`. Design and Appendix J carry them uncommitted,
on top of another session's uncommitted Design 0.20.0, so they cannot be
committed apart from that session's edits without renumbering. On "Yes,
commit the tracker alone so part a can start in a work tree" this tracker
is one commit on `main`, alone; that commit's Design is 0.19.1 and holds
neither unit. On "Start part A" the session worktree of D-27 is made and
part A of WS-29 is built in it (§10.25): the supersession editor's
candidate list keeps its pages with the page that is accepted (G-67), and
the dead state of G-59 is removed, with F-83 and F-86. `main` moved under
the part twice, and it stands on `d2a394a3c`. Ten goldens of one row were
refreshed once. Two findings, F-94 and F-95, are recorded and not planned.
On "Yes, commit part A on its branch ws29-part-a and fast-forward main to
that commit, keeping the other session's pending render-index line in the
main checkout" the part is one commit on that branch, `63934c67e`, and
`main` was fast-forwarded to it. On "Yes, start part b" G-57 of part B is
built in the same worktree and is not committed (§10.26). The layer has a
menu part and the six menus use it; the 37 disclosures are the layer's
and the lint rule restricts `summary`; the open `More views` menu has a
golden. 84 goldens were refreshed once and one is new. The two conflict
marks keep their suppressions until the held part of unit OS-17 is
settled, so one criterion of G-57 is not met. Two findings, F-96 and F-97,
are recorded and not planned. On "Adopt form A" form A of unit OS-33 is
adopted and applied: Design is 0.22.0 in the main checkout's working tree,
with its Appendix J record, uncommitted there. On the same word G-56 is
built in the worktree and is not committed (§10.27). No production file
holds a native `fieldset` but the layer's own, and the lint rule restricts
the element. The 115 labels of text fields and selects outside the layer
take the layer's label type, the compact role of form A, and
`labelBlockStyle` is deleted. 184 goldens were refreshed once. Three
findings, F-98 to F-100, are recorded and not planned; F-98 is the
dead-code gate failing on `main` for an export of another thread. Part B
was moved without a commit onto `main`'s tip as it moved. Its checks ran
on `47703a6f0`, and it stands on `6fbf2418a`, a documentation commit of
another thread above that. On "Commit the working tree changes with a sensible message."
part B is one commit on the branch `ws29-part-a`, on `6fbf2418a`. On
"Land it" `main` is fast-forwarded to that commit, `357f795a2`, and the
main checkout's pending work is kept as it was. On "Commit the record"
the record of the landing is a commit of this tracker alone on the same
branch. No other gap of the plan is built.

## 1. How the walk was done

- Seeded review session, default review profile, at the working tree of
  2026-12-24 on `bdba8f636` with the remediation's uncommitted changes.
- Editor account for Network Analysis and the Report builder; admin account for
  deployment administration.
- 1440×900, with one capture each at 1024×720 and 768×640 for Network Analysis
  and the Report builder.
- Session locator
  `.cartulary/test-results/20261224T083805Z-p2414112/ui-review/session.json`,
  closed with cleanup complete. Images and observations expired with the
  session; the measurements below were read from them first.
- No failed request on any of the three surfaces. One console error, on the
  Report builder (R-4).

What the walk confirmed for the remediation: on all three surfaces the primary,
secondary, quiet and destructive buttons, the view toggles, the table tab and
the section and user entries change paint under the pointer. The one control
found without a hover state is R-3.

A second walk was made for the iteration's baseline (WS-0) on 2026-12-24, at
`main@41199e16f` with three uncommitted documents and no code change:

- Seeded review session at interface v5, default review profile; locator
  `.cartulary/test-results/20261224T175952Z-p3239433/ui-review/session.json`,
  closed with cleanup complete. 52 images and 36 captures with observations,
  most of them with an accessibility scan.
- Editor account for the incident's Controls panels, Account settings,
  Network Analysis and the Report builder; admin account for deployment
  administration, Memberships and Membership audit.
- 1440×900, with Network Analysis and Account settings also at 1024×720 and
  768×640. The Report builder was walked at 1440×900 only.
- Records made in the throwaway database: one saved graph, one starter deck,
  one PDF export and one `Refresh all` of the reference packs.
- No accessibility violation on any scanned capture. One failed request
  (A-5), and two console errors: the one that request logs, and R-4.

Its findings are the rows N-8 to N-12, R-6, R-7 and A-5 to A-13 below; its
measurements for the plan are in §9.11.

## 2. Network Analysis

| ID | Finding | Evidence | Kind |
| --- | --- | --- | --- |
| N-1 | **`More views` opens but is not drawn.** On the rows view and the graph view the menu is in the accessibility tree, expanded, with its entries laid out above the footer, and no pixel of it is painted. A pointer cannot reach an entry; the built-in tabs still leave the surface. | A capture with the menu expanded shows the surface where the menu's entries measure; a click on `Report builder` expired twice; the same menu is drawn on Timeline. | Defect. Present at `bdba8f636`: the surface's own status strip (`statusStripStyle` in `apps/web/src/networkFlow/NetworkAnalysisWorkspace.tsx`) sets `overflowX: "auto"`, which makes it a scroll container, and the menu is positioned above that strip, so the strip clips it. **Fixed, §7.** |
| N-2 | **Paging shows for one page.** `Previous`, `Page 1` and `Next` render with both buttons disabled for a one-row result. | Rows view at 1440 px. | Design opportunity. Design §8.3A's rule (paging above one page only) covers Commands, not this surface. |
| N-3 | **A status covers the grid.** `Network Flow rows are read-only. Range selection and copy are available.` is drawn in a bordered box over the grid's lower right corner, in heavier type than the rows. | Rows view at 1440 px. | Design opportunity. |
| N-4 | **Two primary buttons at once.** `Import NetFlow CSV` and `Apply query` both take the primary paint. | Rows and graph views. | Design opportunity. |
| N-5 | **No row is visible at 768×640.** The header, the table tabs, the diagnostics line and the query form take the whole height; the grid starts under the footer. | Capture at 768×640. | Defect at the compact band's least height. |
| N-6 | **The first column header is cut.** It reads `Sourc…` at 64 px. | Rows view. | Minor. |
| N-7 | **The graph view mixes boundaries and lines.** The two field sets (`Graph scope`, `Aggregation`) keep the browser's light border, lighter than any other boundary on the surface; in the vertex and edge tables the cell text sits at the top of the row and the row's `Select` button about 10 px lower. | Graph view at 1440 px. | Minor. |
| N-8 | **Paging shows where there is no other page, on three more lists.** The Rejected view draws `Previous`, `Page 1` and `Next` for an empty result. Saved graphs draws two navigations, each `Page 1 of 1` with both buttons disabled. Contributors draws disabled paging for one page. | WS-0 walk, 1440×900. | The family of N-2. |
| N-9 | **Saved graphs and the graph view read as system state.** `Immutable results remain stable while refresh jobs produce a newer generation.`; `Creation acknowledged. Materialization is separate from this acknowledgement.`; `Materialization succeeded.`; `Up to 64 UTF-8 bytes after normalization. Duplicate names are allowed. Enter a nonempty name.`; a result shown as `gpres_` and a long identifier. Counts do not agree in number: `1 tables · 2 vertices · 1 edges`, `includes 1 source tables`. The save dialog marks Display name invalid before anything is typed. | WS-0 walk, one graph saved. | Design opportunity, against the wording rule of Design §12.8. |
| N-10 | **Saved graphs has no inline margin.** The intro sentence, the `Saved graphs` heading and its paragraph start at the window's left edge. `Save current graph` touches the right edge and its focus ring is cut; it takes the primary paint beside `Import NetFlow CSV`. An edge entry wraps to four lines in a 190 px box. | WS-0 walk, 1440×900. | Defect in layout; the second primary button is the family of N-4. |
| N-11 | **At 1024×720 the grid's last 19 px lie under the status strip.** The grid starts at 530.8 px and is 176 px tall; the strip starts at 688 px. | WS-0 walk, measured. | Defect; the cause of N-5 at a height where rows still show. |
| N-12 | **At 1440×900 the open filter editor sits about 390 px below its summary.** Its controls are at 702 to 847 px; the summary that opens it is at 307 px. | WS-0 walk, one filter added. | Design opportunity; the placement that F-1 corrects. |

## 3. Report builder

| ID | Finding | Evidence | Kind |
| --- | --- | --- | --- |
| R-1 | **The footer wraps.** `Saved` drops to a second line at the left edge, with no inline padding, under the surface tabs. | Builder at 1440 and 768 px. The committed golden `report-builder-open-deck-linux.png` shows the same at `bdba8f636`. | Defect, present before the remediation. **Fixed, §7:** it had the cause of N-1. |
| R-2 | **Ribbon items differ in type.** `Dim` and `Row height` are 14 px regular; the other ribbon items are 13 px semibold. | Computed styles in the builder. | The remediation's open item on ribbon toggles as tabs. |
| R-3 | **A slide thumbnail has no hover state.** | Hover capture; background and ink unchanged. | Minor. |
| R-4 | **One console error.** `Failed to read the 'serviceWorker' property from 'Navigator'` in a sandboxed frame, on the deck list and in the builder. | Console record of two captures. | It does not: the review tool's own setting causes it (§9.26, F-41). |
| R-5 | **`Saved` shows twice,** beside the deck title and in the footer. | Builder at 1440 px. | Design opportunity. |
| R-6 | **A deck being presented stops answering its keys after Tab.** `Present`, then Tab, then Escape: the presentation stays, and stays after a second Escape. Three Tab presses in a row leave focus on the page itself. Focusing the slide again restores the keys, and Escape without a Tab first leaves as designed. Read from source: `Presenting.tsx` handles keys on its own section, which has `tabIndex={-1}` and holds nothing focusable, so Tab takes focus off it. | WS-0 walk: Tab then Escape failed in two trials; Escape alone left once, and Escape after focusing the slide left twice. Not determined: whether the review browser granted full screen, where the browser's own Escape would still end it. | Defect for a keyboard user wherever full screen is refused. |
| R-7 | **The incident panel lists events with raw timestamps,** as `2026-04-18T14:12:34Z`. Past exports on the same surface reads `2026-12-24 18:08:29 UTC`. | WS-0 walk, incident panel and export panel. | The family of A-2. **Withdrawn 2026-12-24:** the value is the event's `Activity (UTC)` field, `timeline.activity_utc_text`: the analyst's own text, shown as the Timeline holds it, and not a stored timestamp. |

## 4. Deployment administration

| ID | Finding | Evidence | Kind |
| --- | --- | --- | --- |
| A-1 | **The user detail reads as stored state.** Labels `Loaded user ID` (with the identifier), `Is active` with `true`, `Deployment admin` with `false`, `Base user version`, `User version`; statuses `Loaded target user`, `Deployment users loaded`, `Deployment administration ready.`; and in the audit section `Page 1: 10 events. No further events on this continuation.` | Deployment users with one user selected; Administrative audit. | Against Design §12.8, the wording rule the remediation adopted. |
| A-2 | **Reference packs show a raw timestamp,** with nanoseconds: `2026-12-24T08:38:19.201558734Z`. | Reference packs section. | The shared list timestamp of the remediation's step I-3 is not used here. |
| A-3 | **The incident directory announces twice.** `Loaded 2 incidents.` is in two status regions. | Directory as the admin account, and again as the editor in the WS-0 walk. | Both are live regions, determined in WS-0 from source: a visible `role="status"` with `aria-live="polite"` in `IncidentLanding.tsx` and a visually hidden one in `LandingAdminLayout.tsx`. |
| A-4 | **Three destructive commands read as links.** `Reset password`, `Reset TOTP` and `Revoke all sessions` are red text with no boundary, side by side. | Credential actions. | This is Design §12.2's rest paint for a destructive button; a design question, not a departure. |

Rows A-5 to A-13 are from the WS-0 walk. A-5 to A-11 are in the incident's
Controls panels, Account settings and the account menu, which the application
shell owns; A-12 and A-13 are in deployment administration.

| ID | Finding | Evidence | Kind |
| --- | --- | --- | --- |
| A-5 | **A home surface that was never set shows as a failed read.** Opening Controls sends `GET …/workbook-preferences/me`, which answers 404. The panel shows `My home surface: Unavailable` with `The stored value is unavailable. Refresh this resource.`, and the browser logs a console error. Read from source: the server answers 404 `incident_not_found` when the account has no stored row (`routes_startup.go`), and the client treats a 404 as a failed read and rechecks access. | WS-0 walk as the editor, in every capture taken after Controls opened; the only failed request of the walk. Core 01 says the `PUT` creates the object when it does not yet exist; I found no sentence for what the read answers before then, and did not read all of Core for one. Not checked for the other accounts. | Defect candidate: an unset preference and a failed read look the same. It also bears on G-22, whose gate would fail on this console error. |
| A-6 | **The Controls panels read as stored state.** The drawer is titled twice, `Controls` and an accent-yellow `Incident shell`. `Direct retrieval`; a `Version 1` pill; `Status: active`; `Current accepted state: Active · Version 1`; `Incident controls synced.`; `stored pointers for a future workbook open`; `View schema: Timeline (cartulary.view.timeline.v2)`; `Version 1. Only changed promoted fields are submitted.` A member card shows the account's identifier and `Version 1` under its name. | WS-0 walk: the seven panels an editor can open, and Memberships and Membership audit again as the admin. | The family of A-1. Whether the accent-yellow eyebrows meet Design §5.2 was not checked. |
| A-7 | **Paging shows for one page in Memberships and Membership audit.** `First page`, `Previous page` and `Next page` with `Page 1: 3 members. End of the current results.`, and the same three with `Page 1: 3 events. No further events on this continuation.` | WS-0 walk as the admin. | The family of N-2. |
| A-8 | **Original import sources shows a raw timestamp and a raw identifier:** `Applied 2026-12-24T13:00:18.810763-05:00 · Source e34c49a7-…`. A-2 stands unchanged: Reference packs reads `2026-12-24T18:00:06.73841289Z`. | WS-0 walk. | The family of A-2. |
| A-9 | **The Incident lifecycle card's text touches its border.** It has no inline padding. | WS-0 walk, Summary panel. | Minor. |
| A-10 | **Account settings, Security, shows a raw state and unneeded fields.** `Authenticator: not_enrolled.`; TOTP fields are shown to an account that is not enrolled; two text boxes are named `Current password` and two `Current TOTP code`. The dialog closes by a text `Close` button where the Controls drawer has an icon. | WS-0 walk as the editor. The dialog fits at 1024×720 and 768×640. | Design opportunity. |
| A-11 | **At 768×640 the account menu with Controls expanded is taller than the window.** It runs from 61 to 675 px, and `Account settings` lies at 637 to 675 px. Bringing it into view scrolls the menu 52 px up over the top bar. | WS-0 walk, measured. The remediation recorded the scroll at 1024×720 and left it, because the height comes from Design's menu typography. | Design opportunity. |
| A-12 | **Reference pack operations and Incident import read as system state.** `Committed. Catalog data may still need reloading.`; `Refresh succeeded. Returned references may omit changed versions; reload the catalog to review current state.`; `Only operations learned in this application session appear here. Leaving this panel pauses observation; it does not cancel server work.`; `Refresh all covers the server's imported catalog at admission.`; `This list and upload recovery stay in this tab until reload, sign-out or access loss.` | WS-0 walk as the admin; one `Refresh all` run to its end. | The family of A-1. |
| A-13 | **The two import forms differ.** Reference packs disables `Import` until a file is chosen; Incident import leaves `Start import` enabled and answers `Select an incident bundle file.` The file chooser is the browser's own control, a light grey button on the dark surface. | WS-0 walk as the admin. | Design opportunity. The plan leaves inputs on the control layer out (§9.7). |

## 5. Workbook items outside the eight findings

Seen while repeating the remediation's review (its §2.25).

| ID | Finding | Evidence | Kind |
| --- | --- | --- | --- |
| W-1 | **A generic grid's cell editor has the new-row input's name.** On Hosts both are `Display Name value`, with no row in the name. Timeline's editor is named by field and row synopsis. | Hosts, an open cell editor. | Accessibility. Step I-4 covered Timeline only. |
| W-2 | **`More views` shows ten of its eighteen lines at 900 px height.** The menu is 28rem tall at most and an entry is 38 px since the control layer; the rest scrolls, and no scrollbar or cue shows that it does. | Timeline at 1440×900. | Design opportunity. |
| W-3 | **In the inspector a typed character moves the rows.** `Unfinished work` appears above Details (114 px) and the unsaved-change box opens in the row (159 px more); after a save the change notice keeps the rows below 173 px lower until it is dismissed. | Timeline, Analyst field. | Recorded in the remediation's §2.14 as open; repeated here so the later plan has it. |

## 6. Not walked

The WS-0 walk of 2026-12-24 (§1, §9.11) covered what this section first
listed. What is still not walked:

- Anything that needs a file, because the review interface cannot choose
  one: a Network Analysis import, and so rejected rows with content and
  import recovery; a workbook import beyond its chooser; a reference pack
  bundle import, activation, disabling and reverification; an incident import
  beyond its answer to no file.
- `Create snapshot` in Snapshots and reports, and any report.
- Submitting a change in a Controls panel, Memberships or Account settings.
  The panels were opened and read.
- Inspecting one Membership audit event.
- The Report builder at 1024×720 and 768×640 in the second walk, its image
  picker, and a deck with a conflict or a lost connection.
- Whether Present entered full screen in the review browser (R-6).
- The viewer account and the account without an incident.

## 7. Fix of N-1 and R-1, 2026-12-24

Done on the maintainer's "Yes, fix the menu", and committed with the
remediation it follows.

**Cause.** The workbook gave an extension workspace the status strip's
contents (the browsing navigation with `More views`, and the save status)
without the strip's container, so each workspace built its own.

- Network Analysis put them in a strip of its own that scrolled its overflow.
  A container that scrolls on one axis clips on both, and the `More views` menu
  opens upward out of the strip, so the menu was clipped whole (N-1).
- The Report builder put them in no container. They became separate rows of
  its page grid: the navigation on one line and the save status on a second,
  20 px lower, at the left edge (R-1).

**Change.** The status strip has one container on every surface, and an
extension workspace cannot build one.

| Part | Where |
| --- | --- |
| `WorkbookStatusStripRegion`: the strip's slot and style, used by the surface layout and by extension workspaces | `apps/web/src/workbook/components/WorkbookShellSlots.tsx` |
| `WorkbookExtensionStatusStrip`: that container with the workbook's navigation and save status, then the workspace's own status, which shortens like the save detail does | `apps/web/src/workbook/components/WorkbookStatusStrip.tsx` |
| The shell passes a workspace `statusStrip`, a function from the workspace's status to the complete strip, in place of the loose contents | `WorkbookShell.tsx`, `WorkbookActiveSurfacePresentation.tsx` |
| Network Analysis places the complete strip as its last row with its table count, graph state and error; its own strip style is deleted. The status element's test ID is `status`, no longer `status-strip` | `apps/web/src/networkFlow/NetworkAnalysisWorkspace.tsx`, `packages/ui-contracts/src/networkFlowSelectors.ts` |
| The Report builder places the complete strip as its last row | `apps/web/src/reportBuilder/ReportBuilderWorkspace.tsx` |
| A work-area-only frame renders no status strip. It used to carry a hidden, empty one, so a workspace had two | `apps/web/src/workbook/layout/WorkbookSurfaceLayout.tsx` |
| Network Analysis's advanced filter editor floats clear of the strip | `apps/web/src/networkFlow/NetworkFlowControls.tsx` |

The last row is a consequence. That editor is fixed 16 px above the window's
lower edge and the strip is 32 px tall, so the editor used to lie over the
strip and half-cover `Surfaces` and `More views`. The shared strip stacks above
the work area, which would have cut the editor's lower edge instead; the editor
now sits 8 px above the strip.

**What an analyst sees.** On Network Analysis `More views` is drawn and every
entry can be chosen; the footer has the workbook's type and padding, and the
workspace's status sits beside the save status in the quieter ink. In the
Report builder the footer is one line with the strip's boundary, and the slide
is larger, because the work area has the 20 px the second line took.

**Checks.** The check is `expectStatusStripIntact` in
`apps/web/e2e/support/workbook/responsiveControls.ts`: the save status is on
the line of `More views`, a pointer reaches every entry of the menu once it is
scrolled into the menu, and the surface has one strip that holds both. One
Network Analysis row runs it on the rows view and the graph view, and the
Report builder's accessibility row runs it on an open deck.

| Check | Run | Result |
| --- | --- | --- |
| Both rows before the change | `menu-nf-red-20261224a`, `menu-rb-red-20261224a` | Fail as intended: 16 of 16 entries out of a pointer's reach on Network Analysis; the save status 20 px below the line in the Report builder |
| Both rows on the change | `menu-nf-green-20261224c`, `menu-rb-green-20261224c` | Pass |
| The original defect put back on Network Analysis alone | `menu-nf-mutant2-20261224g` | Fails on the menu check, 16 of 16 |
| The shared container set to scroll its overflow | `menu-nf-mutant-20261224d` | Fails earlier: from a workbook surface the click on the Network Analysis entry times out |
| Unit rows: selector package 13, Network Analysis 68 and 2, Report builder 61, workbook 353 | `menu-unit-*-20261224e`, `menu-unit-row-20261224f` | Pass, apart from one workbook row, which was repaired and passes alone (below) |
| Stateful, accessibility and functional suites | `menu-stateful-20261224e`, `menu-accessibility-20261224e`, `menu-functional-20261224e` | 59, 60 and 466 passed |
| Visual suite before the refresh | `menu-visual-20261224e` | 49 passed, 7 failed on 19 comparisons, all Network Analysis or Report builder |
| Visual suite, twice after the refresh | `menu-visual-pass1-20261224h`, `menu-visual-pass2-20261224h` | 56 passed in each |
| The 32 Network Analysis browser and accessibility rows, after the filter editor's rule | `menu-nf-browser-20261224i` | Pass, 32 rows |
| Format; type, frontend and import-boundary lints; catalog, generated and schema source checks; registry row | no run ID | Pass |

The suites ran because the strip's container is now one component on every
surface and both workspaces appear in many specs. They ran before the filter
editor's rule and the unit repair; the rows of each were rerun, and the visual
passes are on the final files. No `make check` or `make ci`.

- **The unit repair.** `web.workbook.regression.conflict_editor_accessibility`
  asserted that the recovery notice precedes the status strip inside a
  work-area-only frame. That frame has no strip now, so the test asserts that
  the notice is the last content of the work area and that the frame holds no
  strip.
- **The goldens.** Recorded in §12.14 of the remediation tracker: 19 replaced,
  the nine Network Analysis captures that show the footer and all ten of the
  Report builder.

**Left as found.**

- At 1024×720 the open filter editor now lies over the lower half of the
  read-only status box of N-3, where it used to lie over the strip.
- The status text joined the table count and a notice with no space between
  them, as before the change. Fixed afterwards, §8.
- W-2 stands: `More views` scrolls its own entries with no cue. The check
  scrolls an entry into the menu before it tests the pointer.
- No capture shows the open menu on Network Analysis or in the Report builder,
  so it has no golden; the two rows are its proof.

## 8. Status text parts, 2026-12-24

Done on the maintainer's "Fix the text", and committed with the remediation.

**Defect.** Network Analysis's status line is made of parts: the table count
or load state, a notice, the workspace's state, an import message and an
error. Only the state carried a separator, as its own first characters. A
notice therefore ran into the table count: after deleting the one table the
line read `0 active tablesdelete-me was deleted.` It is the same in the code at
`bdba8f636`.

**Change.** In `apps/web/src/networkFlow/NetworkAnalysisWorkspace.tsx` the
parts that are present are joined by one function, `statusParts`, with ` · `
between them, and no part holds a separator. The import message is a part of
its own; it used to be inside the state's element. The line now reads
`0 active tables · delete-me was deleted.` A line that was already correct is
unchanged, such as `1 active table · loaded with rejections`.

| Check | Run | Result |
| --- | --- | --- |
| The delete row, asserting the whole status text, before the change | `text-red-20261224a` | Fails as intended: received `0 active tablesdelete-me was deleted.` |
| The 32 Network Analysis browser and accessibility rows, the delete row among them | `text-browser-20261224b` | Pass |
| Its two visual rows | `text-visual-20261224b` | Pass against the goldens of §7; no capture differs |
| Its unit rows, 68 and 2 | `text-unit-20261224b`, `text-unit-module-20261224b` | Pass |
| Format, type and frontend lints | no run ID | Pass |

Not covered: no row shows an import message or an error beside the other
parts, so those two joins are proved by the function alone. No golden changed.

## 9. Iteration 1: legacy removal and production readiness

Session `2026-12-24/other-surfaces-iteration-1` on `main@41199e16f`. The
maintainer asked for a remediation plan for the findings above as the next
refactoring iteration, focused on removing legacy and dead code and on moving
the code toward a production-ready state. This step updates only this tracker.
No code changed, and no harness run or review session was started: the
evidence is source reading and five read-only scans (§9.1).

The plan applies five principles:

- prefer clean structural fixes over tactical patches;
- remove or simplify behavior that creates an unnecessary compatibility burden;
- carry a feature forward only when it materially improves the project's
  future state;
- avoid changes that make future expansion more complex, brittle or hard to
  maintain;
- favor designs that make the subsystem easier to understand, test, extend and
  maintain.

§9 is the controlling plan for the iteration and follows the
[planning framework](cartulary_modular_refactor_planning_framework.md). Each
workstream is its own slice. Record it in §9.9 before the next one starts.

**Target.** One seam: what Network Analysis, the Report builder and the
application shell take from shared presentation, and what each still builds by
hand. Most findings are one surface doing by hand what a shared part already
does elsewhere: four paging controls, four raw timestamps beside a shared
timestamp, a status strip per workspace (fixed in §7), and four read-only
declarations in one file.

### 9.1 Baseline and method

| Check | Result |
| --- | --- |
| Baseline | `main@41199e16f`, clean apart from another session's untracked `docs/handoffs/assessments-module-refactor-tracker.md`. Production source, tests excluded: `apps/web/src/networkFlow` 60 files and 22,761 lines; `reportBuilder` 85 and 24,503; `app` 89 and 28,236; `reporting` 2 and 1,147; `shared` 16 and 2,123; `extensions` 3 and 734. |
| Export scan | Every `export` declaration in those areas, `collaboration` and `measurement` (1,296), with its importers resolved by path over `apps/web`, `packages` and `tools`. A production file imports 1,110 of them. 107 are used only in their own file. 57 are used in their own file and imported only by tests. 6 are imported only by tests and used nowhere in production (F-2, F-4; two of the six are the icon registry's own test seams). 16 sit in modules that are imported whole (`import *` or a dynamic import) and were not classified. No name is without any reference. |
| Module scan | Two modules have no production importer and one test importer each: `networkFlow/useNetworkFlowExtensionEvents.ts` and `shared/useTransientMessageController.ts`. Three more have no importer and are build inputs: `reportBuilder/view/diagramFrameScript.ts` and `mermaidBuild.d.ts` (the diagram frame's bundle) and `measurement/main.tsx` (the measurement entry). `apps/web/vite.config.ts` refuses a production module graph that contains a measurement fixture. |
| Selector scan | Each name in three selector lists of `packages/ui-contracts/src`, matched as a quoted literal. `networkFlowSelectors.ts`, 81 names: one is on no element and 11 are on an element that no test reads. `applicationSelectors.ts`, 154 names: 19 are on no element, in source, tests or tools, and 4 are read by no test. `reportBuilderSelectors.ts`, 152 names: none of either. **Corrected by WS-0 (§9.11):** 18 names are on no element and 41 rendered names are read by no test. The first scan did not follow the helper functions that render two names, and it counted the selector package's own naming tests as readers. |
| Style scan | Class rules against the class names elements carry. Report builder: 140 classes with rules, none without an element. Network Analysis: 37, two without an element (F-7). The application shell was not scanned: its layout is 668 inline style objects and a few class rules. |
| Marker and suppression scan | No comment in the production source of the three surfaces marks legacy, deprecated, temporary or to-do code; the one match is interface text. 20 lint suppressions: 7 native-element exceptions, 8 effect-dependency lists that each state a reason, 3 accessibility rules, one array-index key and one regular expression. No `@ts-expect-error`, no `as any`, no `console` call. |
| Files read | In part: `NetworkAnalysisWorkspace.tsx`, `NetworkFlowControls.tsx`, `NetworkFlowQueryPagination.tsx`, `NetworkFlowSemanticGrid.tsx`, `NetworkFlowExplorationPanel.tsx`, `useNetworkFlowExtensionEvents.ts`, `shared/useTransientMessageController.ts`, `reportBuilder/deck/SlideList.tsx`, `reportBuilder/editor/canvasToolbar.tsx`, `app/DeploymentUsersPanel.tsx`, `app/IncidentMembershipAuditPanel.tsx`, `app/IncidentMembershipManagementPanel.tsx`, `packages/grid-adapter/src/GridOperationalStatePlane.tsx` and `core.ts`, `apps/web/e2e/support/runtime/observations.ts`. Every other file of the three surfaces was covered by the scans only. |
| Owner clauses reread | Design §8.3A (paging), §10.1 (one primary save label in the status strip), §10.7 (transient confirmation timing), §12.2 and §12.4 (button paint), §12.5 (inputs), §12.8 (wording), §13.1 (Network Analysis) and §13.2 (Report builder; its header band "MUST show the save state at all times"). |
| Specification change | Seven decisions of §9.4 each need Design text changed or added (D-1, D-3 to D-6, D-9, D-10); D-2 needs none. Units OS-2 to OS-5 and OS-7 are adopted in Design 0.12.0. The first drafts of OS-1 (D-1) and OS-6 (D-9) were withheld, because each contradicted adopted text; their second drafts are adopted in Design 0.13.0 (§9.10). |
| Limits | Nothing was run when the plan was written; WS-0 ran the slices and the visual suite (§9.11). The scans are text scans: a name built from parts at run time is not seen, and a name that another symbol shares can hide an unused one. The scan scripts were scratch files; G-5 makes the two that matter a lint check. |

### 9.2 Findings from the scans

The review's findings keep their IDs (N-2 to N-7, R-2 to R-5, A-1 to A-4,
W-1 to W-3). These are added.

| ID | Finding | Evidence | Risk | Classification |
| --- | --- | --- | --- | --- |
| F-1 | **The fix of §7 left the filter editor under the strip in the compact band.** | `NetworkFlowControls.tsx`: the base rule places the editor `calc(statusStripHeight + spacing-sm)` above the window's lower edge, and the rule for 768 px and below still sets `inset-block-end` to `spacing-sm`. The strip is 32 px and stacks above the work area. From source, not run; no capture shows the editor at 768 px. | At 768 px and below the strip covers the lower 24 px of the open editor. | Defect, introduced by §7 and committed in `41199e16f`. |
| F-2 | **Two hooks have no production caller.** | `useNetworkFlowExtensionEvents` (52 lines) keeps two unused parameters, `apiBase` and `incidentId`; the three owners (`useNetworkFlowTableOwner`, `useNetworkFlowSavedGraphOwner`, `useNetworkFlowIndicatorLinkOwner`) read the collaboration interpreter themselves. `useTransientMessageController` (91 lines) has no caller. Each has a test file, a catalog row, an ownership entry and a line in its README. | Tests and catalog rows prove code that the product does not run. | Dead code. |
| F-3 | **Design §10.7 has no consumer.** | `transientConfirmation.visibleUnpausedMs` is read only by the uncalled hook of F-2. Confirmations of a finished action stay until another message replaces them, for example `delete-me was deleted.` in Network Analysis's status. | An adopted rule (five seconds of visible, unpaused time) is implemented and proved by a unit test, and applies to nothing. | Owner-required behavior that is not in the product. Needs D-2. |
| F-4 | **Two helpers are called only by tests.** | `emptyAppRouteState` in `app/routeState.ts` and `extensionCapabilityActivationFailure` in `extensions/extensionAvailability.ts`. | Small. | Dead code. |
| F-5 | **18 selector names are on no element** (20 before the WS-0 correction, §9.11). | `import-recovery` in `networkFlowSelectors.ts`. In `applicationSelectors.ts`: `load-user`, `membership-audit-load-more`, `target-user-id-input`, five `credential-*` names and nine `session-*` names. No file in `apps/web/src`, `apps/web/e2e` or `tools` holds any of them; the selector unit tests pin the lists. `admin-status` and `admin-action-message` were counted here first; elements carry them through `incidentControlsStatusTestId()` and `incidentControlsActionMessageTestId()`. | The lists read as the surface's test contract and name controls that do not exist. | Dead vocabulary. |
| F-6 | **41 rendered test IDs are read by no test** (15 before the WS-0 correction, §9.11). | Network Analysis, 11: `delete-cancel`, `rename-cancel`, `indicator-link-cancel`, `rejected-query-apply`, `rejected-query-clear`, `saved-graph-reload`, `mapping-timestamp-mode`, `mapping-timezone`, `seeded-grid`, `stale-state`, `table-panel`. Application, 20: `admin-status`, `create-form`, `enterprise-provider-list`, `lifecycle-current`, `lifecycle-notice`, `lifecycle-panel`, `lifecycle-refresh`, `membership-audit-apply-filters`, `patch-base-version`, `patch-description`, `patch-mfa-required`, `patch-severity`, `summary-closed-at`, `summary-description`, `summary-severity`, `target-is-active`, `target-is-deployment-admin`, `user-is-active-filter`, `user-is-deployment-admin-filter`, `workbook-loading`. Report builder, 10: `assertive-region`, `deck-create-cancel`, `drawing-add-group`, `drawing-label`, `export-cancel`, `export-history-more`, `image-delete`, `picker-more`, `picker-show-hidden`, `rename-cancel`. A row may still drive such a control by its accessible name; the scan does not see that. | Either a path no browser row takes or a hook nothing needs. | Coverage gap or dead hook, decided per name. |
| F-7 | **Two rule groups style no element.** | `.network-flow-filter-chip` (one rule) and `.network-flow-link-dialog` (five rules) in `NetworkFlowControls.tsx`. | None beyond the reading cost. | Dead code. |
| F-8 | **An export hides unused code from the compiler.** | `noUnusedLocals` flags an unused local. It cannot flag an unused export, and no check does. 107 exports are used only in their own file. **Corrected by WS-1 (§9.13):** a check does. Fallow (`make frontend-fallow-static`) blocks unused files, exports and types under `apps/web`. It counts a test as a user, which is how F-2 and F-4 passed it, and it runs only in `make ci`. The 107 are exported types that an exported signature uses; Fallow leaves those alone on purpose. | Code that only tests use can return unseen; F-2 and F-4 are how it looks. | Guard with one gap. |
| F-9 | **Shared parts stand beside hand-built copies.** | Paging: four `nav` blocks with `Previous` and `Next` (`NetworkFlowQueryPagination.tsx`, `DeploymentAuditPanel.tsx`, `IncidentMembershipAuditPanel.tsx`, `IncidentMembershipManagementPanel.tsx`). Timestamps: the shared `ListTimestamp` has seven users, and four sites print the stored value (`ReferencePackAdminPanel.tsx:727`, `DeploymentUsersPanel.tsx:643` and `:644`, `IncidentAdminPanel.tsx:287`). Grids: `NetworkFlowSemanticGrid.tsx` writes the read-only declaration four times and the row gutter three times. Tables: four sets of table styles for six tables. | Each copy is where N-2, A-2, N-3, N-6 and N-7 come from. | Duplication. |
| F-10 | **Five `!important` rules exist to beat inline layout.** | `landingAdminStyles.ts:9` and `:10`, `ReferencePackAdminPanel.tsx:58`, `NetworkFlowControls.tsx:541` and `:565`. Each is a band rule for an element whose layout is an inline style object. | A layout that changes with the band is written twice, and the second copy needs force. | Legacy pattern. |
| F-11 | **Field sets and labels have no shared definition.** | 26 `fieldset` elements on the three surfaces (Network Analysis 7, Report builder 18, shell 1) and 71 `label` elements, styled per file or not at all. The control layer covers buttons, tabs, menu items, chips and icons. | N-7's light border and R-2's two type sizes. | Missing shared part. |
| F-12 | **No browser row of these surfaces fails on a page error, and none sees a console error.** | `rejectUnexpectedPageErrors` is used by 12 spec files, none of them for Network Analysis, the Report builder or administration (`incident-administration.spec.ts` has a listener of its own). Only the review tool records console messages, which is how R-4 was seen. | An error like R-4 can ship unnoticed. | Missing guard. |
| F-13 | **The strip shows the workbook's save state on a workspace that saves elsewhere.** | The shell passes the workbook mutation runtime's status to the extension strip. The Report builder's header shows the deck's own state, which Design §13.2 requires, so `Saved` appears twice from two stores (R-5). | One of two identical words can be false while the other is true. | Design question. Needs D-1. |
| F-14 | **The grid adapter's row-state port has no product caller.** | `getRowState` in `packages/grid-adapter/src/SemanticDataGrid.tsx`; two test files call it. The remediation kept it as the only route for a per-row stale marker under Design §8.2 ("the row or block MUST show a stale marker"), and the maintainer's "Leave it" of 2026-12-23 chose the grid's notice as the cue instead. | A port, its state classes and its tests with no use. | Dead code once D-10 is given. |
| F-15 | **Network Analysis has three more pagers than F-9 counted.** | `BoundedGraphNavigation` in `NetworkFlowExplorationPanel.tsx` and `BoundedPager` in `NetworkFlowSavedGraphPanel.tsx` are one control written twice; the first disables with `aria-disabled`, the second with `disabled`. The contributor pager in `NetworkFlowSavedGraphPanel.tsx` is a third. All draw for one page (N-8). | Seven copies of one control, with three ways to disable a button. | Duplication. |
| F-16 | **A member added after an incident's creation has no home-surface object.** | Creating an incident inserts the creator's object with no home surface (`InsertUserWorkbookPreferencesBootstrap`; Core 01's incident-create steps; Core 04 AC-171). Creating a membership inserts none. The read then finds no row and answers 404 `incident_not_found` (`routes_startup.go`), the code an outsider gets. Core 04 AC-153 says the `PUT` creates the object if absent and is silent on a read before that. The only server test of that 404 uses an outsider. | A-5: two answers for one state, and a member told the incident is not found. | Defect in the server. Needs D-11. |
| F-17 | **Two cards take the grid's cell padding.** | `IncidentLifecyclePanel.tsx:161` and `WorkbookPreferencesPanel.tsx:122` set `padding` to `--ct-density-<mode>-cellPadding`, which is `2px 5px` in compact, over the card's own `spacing-md`. | A-9. | Token misuse. |
| F-18 | **A count and its noun are joined by hand.** | `NetworkFlowExplorationPanel.tsx:232`, `:233` and `:261` to `:263` and `NetworkFlowSavedGraphPanel.tsx:403` print a number before a fixed plural. `IncidentMembershipManagementPanel.tsx:151`, `administrativeAuditModel.ts:189` and `incidentMembershipAuditModel.ts:149` each choose the number with their own conditional. No shared function exists. | `1 tables · 2 vertices · 1 edges` (N-9). | Missing shared part. |
| F-19 | **Six file inputs, each wired by its owner.** | `IncidentImportPanel.tsx:103`, `ReferencePackAdminPanel.tsx:335`, `NetworkAnalysisWorkspace.tsx:580`, `ImportAssistantFeature.tsx:87`, `EvidenceAttachmentEntry.tsx:89`, `TimelineDraftRowActions.tsx:97`. The two that were walked answer an empty submit differently and show the browser's own chooser (A-13). The other four were not read. | Two rules for one interaction, and a native control outside the layer's paint. | Duplication. Needs D-12. |
| F-20 | **A presentation takes its keys from its own element.** | `Presenting.tsx` handles Escape and the arrow keys in the section's `onKeyDown`. The section has `tabIndex={-1}` and holds nothing focusable, so one Tab press takes focus, and the keys, away from it (R-6). | A keyboard user cannot leave where full screen is refused. | Defect. |
| F-21 | **The Security tab is the same in every authenticator state.** | `AccountSecurityPanel.tsx` prints the state as `Authenticator: ${state}.`, always renders `TOTP replacement` with a `Current TOTP code` field, and asks for a code in the password form. Its three forms have a paragraph for a title and no accessible name. | A-10. Whether an account with no authenticator can enrol here is not read yet. | Needs the auth owner's rules first. |
| F-22 | **Seven workbook lists read in pages build their own paging.** Corrected 2026-12-25 (§9.21): first recorded as eight. | `WorkbookBatchRecordChoices.tsx` (`Previous records`), `WorkbookCandidateBrowsing.tsx` (`First`, `Previous`, `Next`, `Refresh` and `Retry candidates`), `WorkbookReferenceControl.tsx` (`First`, `Previous`, `Next`), `useEntityWorkbookInspectorComposition.tsx` (`Previous duplicates`), `TimelineSupersessionEditor.tsx` (`Previous replacements`), `TimelineEvidencePanel.tsx` (`Previous evidence`) and `TimelineMentionActionControls.tsx` (`Previous targets`). Six draw a paging command on a one-page result; linked Evidence alone draws its paging only when the result is longer than a page. §9.21 has the table. The eighth, `WorkbookSameFieldConflictResolver.tsx`, steps through conflicts one at a time and draws nothing for a single conflict: it is not a list read in pages (§9.7). | Design §12.8 covers every list read in pages. `shared/ListPaging.tsx` exists since WS-3 (§9.20). | Missing use of the shared part; outside the three areas. G-35. |
| F-23 | **Committed sources in Imports pages forward only.** Corrected 2026-12-25 (§9.21): first recorded as having no way back. | `imports/CommittedSourcesPanel.tsx` draws `Next sources` while the page has a next cursor and replaces the list with the next page. It keeps no earlier cursor, and draws no `Previous` and no position. `Back to sources` drops the cursor, so from a later page it returns to the first page, and so does returning from a source opened on a later page. No test presses `Next sources`. | An analyst on page three cannot reach page two, and loses the place by opening a source. Design §12.8 draws `Previous` where a result has a previous page, and leaves out lists that append with Load more. | D-13, answered 2026-12-25: the list appends. G-36. |
| F-24 | **Three sites carry their own code to keep focus on a pressed read command.** | `WorkbookCandidateBrowsing.tsx` keeps an intent in a ref and in state (about lines 40 to 175), `useReferenceReadControls` in `WorkbookReferenceControl.tsx` does the same (lines 371 to 512), and `TimelineMentionActionControls.tsx` has `focusIntent`, `settlingControl` and `invokeRead`. The first two disable a command natively unless it is the one pressed. Four sites disable natively with no such code: batch record choices, replacements, linked Evidence and the mention `Previous`. | From source, not run: at those four a press that reaches the first or the last page leaves focus on a disabled button. `ListPaging` never disables a command natively, so a pressed command keeps focus by construction. What the three sites' code also does for `Retry` is not read. | Duplicate mechanism; a focus hazard read from source. G-35. |
| F-25 | **Eight owners each keep their own list of earlier cursors.** | `WorkbookCandidateDiscovery.ts`, `WorkbookReferenceSelection.ts`, `useWorkbookEntityCandidates.ts`, `useTimelineCandidates.ts`, `administrativeAuditController.ts`, `incidentMembershipAuditController.ts`, `incidentMembershipManagementController.ts` and `useNetworkFlowPagedQuery.ts`. Saved-view discovery was not read. | Each is tied to its owner's admission and failure rules, and Core 03 REQ-03-022A and REQ-03-310 state bounds for two of them. Whether one model can serve them is not traced. | Duplication; not planned (§9.7). Planned on 2026-12-26 as G-58 (§10.3). |
| F-26 | **The rejected-rows grid clips its first two headers.** | The grid shows `Source ro…` and `Source col…` at 100% in the golden `network-flow-analysis-rejected-diagnostics`, before and after WS-4 (§9.22). They are ordinary columns, not the gutter of G-13. Their default widths, 88 and 96 px, are in the second grid schema of `contracts/network-flow/presentation.v3.json`. | A clipped header on the diagnostics view, as N-6 was on the rows view. The Network Flow NLSpec says the descriptor carries each column's default and least width; a search of it for "width" found no pixel value, and I did not read it further. What else a change of that contract touches is not traced. | Defect outside WS-4, in a contract; not planned. Planned on 2026-12-26 as G-55 (§10.3). |
| F-27 | **The workbook's field sets do not use the layer's field group.** | 49 native `fieldset` elements in 39 files of `apps/web/src/workbook`, counted by a search on 2026-12-25; the three areas of this plan have none left (§9.23). | Each keeps its own resets of the browser's frame, as the 26 of G-17 did. A lint rule that restricts the native element, as one does for `button`, cannot be switched on until they convert. I did not read the 39 files. | Outside the three areas; not planned. Planned on 2026-12-26 as G-56 (§10.3). |
| F-28 | **Field labels on the three surfaces follow more than one rule.** | 66 native `label` elements in the three areas. `labelBlockStyle` (0.82rem, weight 700) has 33 uses in seven administration files; the layer's `FieldLabel` (12 px, weight 600) has 4 uses, one of them the file chooser's. | On an administration form the chooser's label is about 1 px smaller and lighter than the labels of the fields beside it. G-17 asked for a label rule and for the labels of a command row, not for every label. | Outside G-17's criterion; not planned. Planned on 2026-12-26 as G-56 (§10.3). |
| F-29 | **The mapping dialog lists what it requires before any input.** | `NetworkFlowMappingPanel.tsx` draws `Mapping requires attention` whenever the mapping has issues, from the first render (about line 311). From source; not run. | Design §12.8 holds a validation message until the analyst has entered or submitted a value in that control. Whether a list of what a mapping still needs is such a message is the maintainer's judgement; G-31 left it (§9.23). | Closed on 2026-12-26 (§9.33, A13): the list is a status of the prepared draft, not a validation message. |
| F-30 | **The builder's visual row sometimes loses three keyboard moves of a new cover.** A second run and a probable cause were added on 2026-12-25 (§9.26). | Runs `ws5-visual-1-20261225a` and `ws6-visual-pass-b-20261225a`, `report-builder.visual.spec.ts`: after three `Shift+ArrowRight` the cover's name still read `at 300, 135` when the 10 s wait ended; the test expects `at 420, 135`. The step passed in every other run of the row on that day. The second run's trace: the cover was focused, the three keys were sent within 30 ms, and the page asked Evidence for the picture's preview handle twice in the 65 ms after the cover was added, the second time 13 ms after the first key. From source: `SlideEditor` gives the image's canvas controls a target only while the picture is drawn with its grid known, and `useImageParts` draws no overlay without one. | Probable cause, not reproduced on purpose: the picture is drawn again after a cover or mark changes, its controls are removed while it is, focus drops to the page, and keys pressed then are lost. I did not determine which of the two, the grid or the drawn picture, is withdrawn. A writer would lose focus for a moment after each such change, and the row fails in some runs: one of six visual runs in WS-6. WS-5 and WS-6 did not change the picture or its store; I have no run that shows the step failing before WS-5. | Not planned. Planned on 2026-12-26 as G-37 (§10.3). |
| F-31 | **A pending authenticator setup cannot be shown again or restarted, and the Security tab still offers `Begin`.** | `BeginTOTPEnrollment` in `internal/platform/authn/store.go` answers a begin that carries another client transaction ID with `client_txn_conflict` while an enrollment is pending, for up to ten minutes (`PendingTOTPEnrollmentTTL`). The setup key is only in the begin response, and the tab holds it only while the dialog is open. The state resource carries `pending_expires_at`, which the tab does not show. From source; not run. | An analyst who closes the dialog before entering the code, or who began on another device, presses `Begin TOTP enrollment` and gets a conflict with no word on when it ends. The same command stays available above the key while this tab holds a setup. What the `pending` state should offer is the maintainer's choice: say when the setup ends, or let a begin replace it, which changes Core 01 REQ-01-525. | Decided on 2026-12-26 (§9.33, A12): the session that began reopens its setup, and another session is told that one is pending and until when. No Core change. Not built. Planned on 2026-12-26 as G-50 (§10.3). |
| F-32 | **A command that becomes unavailable while its request runs drops keyboard focus in Chrome.** | Run `ws10-g32-probe-20261225a`: when `Complete TOTP enrollment` took `disabled` for its request, the browser fired `blur` with no related target and the active element became `body`. jsdom keeps focus on the button, so unit tests do not see it. A search finds 21 `disabled` expressions on a pending, busy or submitting state in `apps/web/src/app`; I ran the probe on this one command only. Design §12.2 lists `button.loading` as `tabbable` with `aria-busy=true`. | After Enter on such a command, the next Tab starts from the top of the document or the dialog. G-32 handles it inside the setup block alone: the block counts a blur from a control that has just become unavailable as focus still held (§9.24). That rule goes when a pending command keeps focus, which is one change to the control layer and its callers. | Not planned. Planned on 2026-12-26 as G-41 (§10.3). |
| F-33 | **Three other shell dialogs build their own header.** | `DeploymentUsersPanel.tsx` has two dialogs with their own header style, context line and `h3`, closed by icon buttons named `Close create user` and `Close credential action`. `IncidentCreationForm.tsx` has an `h3` and a text button whose accessible name is `Close new incident`. From source. | G-33 names the drawer and the Account settings dialog, so these were left. Each is a `PanelHeader` with a context line, a title and a `closeLabel`; the New incident dialog's close would change from text to the icon. | Not planned. Planned on 2026-12-26 as G-51 (§10.3). |
| F-34 | **A panel header's inset differs from its panel's body by 1.6 px.** | `PanelHeader` keeps the drawer's `0.7rem 0.85rem`, which is 13.6 px at the side. The drawer's body and the Account settings tabs and panel use `--ct-spacing-md`, 12 px. Before G-33 the dialog's header was at 12 px too. From source and the captures of §9.24. | A title sits 1.6 px to the right of the content under it, in both panels now. One line of `PanelHeader` changes both. It was left because it moves the header in every capture that shows the Controls drawer, and G-33 is to leave the drawer as it looks. | Not planned. Planned on 2026-12-26 as G-51 (§10.3). |
| F-35 | **An inspector accessibility row reads the section navigation before a viewport change has settled.** | Run `ws10-suite-accessibility-20261225a`: `module.workbook.accessibility.timeline_names_its_coordination_run_as_one_neste_33c65589f7` failed at `workbook-inspector.a11y.spec.ts` line 1333. After `setViewportSize(1280, 720)` the test asks `settledAlternative` which presentation shows; the folded `Sections:` chooser was still visible, the navigation then unfolded, and the press waited 15 s for a chooser that was gone. The row passed alone in `ws10-a11y-rerun-20261225a` and in the suite of §9.23. | The row fails some runs for a reason that is not the product's. `settledAlternative` waits until one presentation is visible, which is true at once after a resize, before the inspector has measured its new width. WS-10 changed nothing the row loads. I saw it fail once; I did not measure how often. | Not planned. Planned on 2026-12-26 as G-40 (§10.3). |
| F-36 | **The incident summary's rows spread to the height of the card beside it.** | On `lifecycle-review` the tops of the summary's field labels are 64.8 px apart in the golden before §9.24 and 67.6 px after it, when the lifecycle card grew by its padding. Measured on the two captures; I did not read the rule that does it. | The distance between two fields of one card depends on the content of another card, so the summary reads looser whenever the lifecycle card holds a review or a recovery. | Not planned. Planned on 2026-12-26 as G-51 (§10.3). |
| F-37 | **Some test fixtures write a membership by SQL with no preference object.** | `storetest.SeedIncidentMembershipSQL`, `networkflowsupport/authorization.go` and six tests (`importassembly`, Entities candidate discovery, three of Network Flow, `platform/jobs`) insert into `incident_memberships` directly. The composed fixture `storesupport.SeedMembership`, with 36 calls, writes both rows. From a search in §9.25. | Those tests run on a state the product can no longer produce. `SeedIncidentMembershipSQL` also leaves out the incident-wide object. | Not planned. Planned on 2026-12-26 as G-61 (§10.3). |
| F-38 | **A backup from before migration 60 restores members without an object.** | Recovery binds a backup to the table catalog (`recovery_state_catalog_sha256`); I found no check of the migration version in `internal/modules/recovery`. Migration 60 changes no table, and `make generate` left the Recovery contracts unchanged. Read from source, not run. | After such a restore REQ-01-150 does not hold: those members' reads answer 404 again. No backup exists today (maintainer, 2026-12-06). | Not planned. Planned on 2026-12-26 as G-62 (§10.3). |
| F-39 | **A current member's missing object is answered as `incident_not_found`.** | Both preference reads map a missing row to 404 `incident_not_found` after the membership check has passed (`routes_startup.go`). Since §9.25 a missing row is a broken invariant for a member's object, as it always was for the incident-wide one. | A server fault would be reported as a client error, and the client would recheck access. Core's `PUT` also still says it creates the object "if it does not yet exist", which no member can reach now; OS-8 recorded that choice. | Not planned. Planned on 2026-12-26 as G-60 (§10.3). |
| F-40 | **A workbook collaboration row throws an uncaught `RangeError`.** | The measuring run of §9.26 (`ws6-measure-functional-20261225a`), `collaboration.spec.ts`, the test of multi-client live updates and delete and restore invalidation: `RangeError: Invalid index : 4` from `Array.prototype.with`, reached from the grid's `selectCell`. Seen once, in one run; the row passed. Not traced. | An exception in the grid's selection goes unreported; what the analyst sees then was not determined. No row fails on it, because workbook rows do not reject page errors (F-42). | Not planned. Planned on 2026-12-26 as G-38 (§10.3). |
| F-41 | **The review tool reports a page error that its own setting causes.** | R-4. `tools/harness/browser/ui-review/browser.mjs` creates its context with `serviceWorkers: "block"`, which the harness specification requires. The browser driver implements the option with a script, run in every frame, that reads `navigator.serviceWorker`; in a frame sandboxed without `allow-same-origin` that read throws. With the same option a Report builder row fails on R-4's message (`ws6-mut-m3-r4-20261225a`); without it the message is absent from 641 rows. | Every review of a page that holds the diagram frame lists one error that is not the product's, so a clean console and a real error look alike at a glance. | Not planned. A change is to the review tool and starts from its specification. Planned on 2026-12-26 as G-65 (§10.3). |
| F-42 | **Browser rows outside the three surfaces do not reject runtime errors.** | 135 of the 179 spec files do not set `runtimeErrors`. Ten of them call `rejectUnexpectedPageErrors` in single tests; it sees page errors only and fails a row with `feature.settle=1` and no text. Two more, `evidence-integration.spec.ts` and `timeline-range-selection.spec.ts`, keep a listener of their own. In the measuring run these files logged nothing unexpected except F-40. | Two mechanisms serve one purpose, and a page error or console error in most workbook rows fails nothing. | Not planned. Making `reject` the default for every row waits for F-40. Planned on 2026-12-26 as G-39 (§10.3). |
| F-43 | **Network Analysis view switches are tabs that carry `aria-pressed`.** | `NetworkAnalysisWorkspace.tsx`: `Rows`, `Rejected` and `Graph`, and `Explore` and `Saved`, are `Tab` with `aria-pressed`. Design §12.2 gives `tab.selected` the attribute `aria-selected` in a tablist or `aria-current` for a location button, and keeps `aria-pressed` for toggle buttons. The layer paints a tab as selected for any of these attributes. | Assistive technology announces a view switch as a pressed button. The paint is right. | Not planned. Planned on 2026-12-26 as G-54 (§10.3). |
| F-44 | **Two workbook conflict marks are native buttons outside the control layer.** | `useTimelineScalarRenderers.tsx` keeps two `noRestrictedElements` suppressions, each for a cell's conflict mark. They are the last two in the client's production source. | Their pointer states are what their own styles give, and no row checks them. The layer's picture parts and their `marker` kind exist for this (§9.26). | Not planned. Planned on 2026-12-26 as G-57 (§10.3). |
| F-45 | **The three areas hold a wider system vocabulary than G-23 and G-24 cover.** | The parser scan of §9.27: 136 interface strings outside its proposal use `retained` (42), `observation` (29), `exact request` or `exact attempt` (23), `replay` (20), `captured` (19), `acknowledged` (14), `dispatch` (11), `declaration` (10), `receipt` (7) or `settle` (3); a string may hold several. 88 are in Network Analysis, 45 in the shell and 3 in reporting. Examples: `Replay exact action`, `Observation paused. Server work may continue; resume the known job.`, `The acknowledgement was not received. The request may have committed. Replay the exact request to recover its receipt.` | Design §12.8 names four terms and says "such as", so these stand against the rule in its sense, not its letter. After WS-7 a panel reads in two vocabularies where a rewritten sentence names a command that keeps its name. | Joined the proposal of §9.27 on the maintainer's "Add the wider set", 2026-12-25: 133 are worded and three stay as they are, for the reasons given there. Not applied. |
| F-46 | **The workbook's own interface text still says `confirmed`.** | The same scan over `workbook`, `services` and `imports`: 42 strings in the workbook say `confirmed` or `unconfirmed` and one says `durable`; `services` has two and `imports` one. Examples: `The write is confirmed.`, `Request not confirmed`, `Access could not be confirmed. Checking continues automatically, and Retry is available.` Together with `collaboration`, these directories also say `uncertain` in 22 strings and `unknown` in 18 for the one state. The word list of the wider set (§9.27) matches 303 strings of the workbook, 4 of `imports` and 4 of `services`, among them the workbook's own `Replay exact action`, `Retry exact request` and `Pause observation`. Some are the workbook's noun for an indicator's observation; they were not sorted. | G-24 covers the three areas only, so the rule its lint enforces cannot cover the client. The workbook remediation left the word as an open item. | Not planned. Planned on 2026-12-26 as G-63 (§10.3). |
| F-47 | **Reference packs shows the cancellation-requested sentence on an operation that is already cancelled.** | Captures `reference-pack-canceled`, `-failed` and `-succeeded` of §9.28: under `Canceled` the operation reads `Cancelled. Changes already made are not undone.` and, on the next line, `Cancellation requested. The operation may still finish, and nothing is undone yet.` From source, `cancelLabels.acknowledged` in `ReferencePackAdminPanel.tsx` is drawn whenever the cancel request was answered, whatever the operation's state. The pair predates WS-7 (`The server confirmed cancellation…` over `Cancellation acknowledged…`); the accepted wording makes the second line contradict the first. | The line belongs to an operation that has not ended. Drawing it only until the operation ends removes the contradiction without a new string. | Not planned. Planned on 2026-12-26 as G-52 (§10.3). |
| F-48 | **Reference packs joins three counts to their nouns by hand.** | The same captures: `1 pack keys selected · 1 pack keys shown` and `1 selected keys are not in the rows shown:` (`ReferencePackAdminPanel.tsx` 399, 400 and 418). The model beside it uses the count function of G-30 for `Refresh 1 selected pack key`. | G-30 gave the three areas one function for this, and these three sites were not among its findings. | Not planned. Planned on 2026-12-26 as G-59 (§10.3). |
| F-49 | **The incident directory shows two empty-list messages at once.** | The new image of `incident-create-recovery-zoom` (§9.28): with a search that matches nothing, `No visible incidents match this query.` stands over `No visible incidents yet.` From source, the first is the table's empty state in `IncidentLanding.tsx` and the second is the model's status in `incidentDirectoryModel.ts`, which tests only whether the list is empty. Not changed by WS-7. | The second message is false when a search is active. | Not planned. Planned on 2026-12-26 as G-52 (§10.3). |
| F-50 | **The review met system words that neither word list of §9.27 holds, and two spellings of one word.** | Captures of §9.28, located in source: `after text normalization` in the reason's hint and `after normalization` in four field hints of Promoted fields; `Select a canonical TLP value.`; `Source-state writes will become unavailable` and `New authorized source-state writes will become available. Rejected drafts will not resume automatically.` in the lifecycle review; `1 of 1 job units` with a raw job identifier in the mapping dialog. Reference packs and Incident import now show `Cancelled.` and `The import was cancelled.` beside `Canceled` and `Import canceled`. | The first group needs wording decisions the two accepted sets did not take. The spellings came with accepted rows that used the British form where the panels' state names use the American one. | Not planned. Planned on 2026-12-26 as G-63 (§10.3). |
| F-51 | **The delete-notice test of WS-2 fast-forwards its clock before the pointer's hold has taken effect.** | `ws7add-functional-20261225a` (§9.29): `Network Analysis soft delete removes active table tab` failed once. From its trace: the status read `0 active tables · delete-me was deleted.`, the pointer came to rest on the notice, and `clock.fastForward(6000)` followed 4 ms after the hover returned; the status then read `0 active tables · A Network Flow table was deleted.` and later `0 active tables`. From source, `useTransientMessageController` records the hold as state in `onMouseEnter` and clears the timer in an effect's cleanup, which React runs after the commit, so a fast-forward before that commit fires the timer. Not reproduced on purpose. The row passed alone on the same files (`ws7add-delete-row-20261225a`) and in every earlier suite since WS-2. | The test has no observable to wait on between the hover and the fast-forward. A person cannot move a pointer and lose five seconds in 4 ms, so the product's hold is not shown to be at fault. | Fixed in §9.30. The cause was the clock, which applied a hold one render late; the test is unchanged. |
| F-52 | **A deletion in Network Analysis is confirmed twice to the analyst who made it.** | The same trace: once the named notice ended, the status showed `A Network Flow table was deleted.` for its own five seconds. From source, the table controller sets the named notice and emits the removal, and `useNetworkFlowCollaborationController` answers every removal with the general message; the status draws the notice first and the message when the notice is gone (`NetworkAnalysisWorkspace.tsx`). Before WS-2 gave confirmations a clock, the second never surfaced. | The general message is meant for a change made elsewhere. For the analyst's own deletion it repeats, less exactly, what was just said. | Not planned. Planned on 2026-12-26 as G-53 (§10.3). |
| F-53 | **Three places the 33 rows did not cover.** | Found by the sweep and the closing scan of §9.29. `ReportingPanel.tsx:185` still names its command `Refresh job status`, where Incident import now says `Check status`. Incident import shows `Checking status…` and `Checking current job status…` two lines apart while one read runs (capture `incident-import-action-checking`; lines 292 and 357). `NetworkFlowTableLifecycle.tsx:206` states a table's version counter: `Current table: name, version 3.` | Each needs a row accepted under D-7. The second is two states of one read drawn as two lines, which wording alone does not settle. | Not planned. Planned on 2026-12-26 as G-63 (§10.3). |
| F-54 | **Sixteen sites that append build their own `Load more`, `Load older` or `Show more` command.** | Found while building G-36, by a text search of production source for the command names: `DeploymentUsersPanel.tsx`, `IncidentLanding.tsx`, `ReferencePackAdminPanel.tsx`, `ReportingPanel.tsx`, the Report builder's `ExportPanel.tsx`, `IncidentPanel.tsx`, `ScreenshotPicker.tsx` and `DeckList.tsx`, and in the workbook `DecisionSupersessionEditor.tsx`, `IndicatorLifecycleSupportPicker.tsx`, `ObservationPagingFeedback.tsx`, `NoteAssociationPanel.tsx`, `PartyLinkControls.tsx`, `WorkbookInspectorRecordHistory.tsx`, `WorkbookInspectorReferencedByRegion.tsx` and `WorkbookQueryBrowsingControls.tsx`. Five read at their sites set native `disabled` on the command: the first two, `ReportingPanel.tsx`, `PartyLinkControls.tsx` and `DecisionSupersessionEditor.tsx`. Committed sources, since G-36, uses `aria-disabled` and places focus itself. | No shared part appends; `ListPaging` is for lists read in pages. From source, not run: a command that disables itself natively on its own press is the focus loss of F-32. | Not planned. Planned on 2026-12-26 as G-42 (§10.3). |
| F-55 | **Three menus keep their own surface, and the control layer has no menu surface.** | `role="menu"` in production source: the Report builder's `MenuButton.tsx`, the surfaces menu in `WorkbookShellTopBar.tsx` and `WorkbookSortControl.tsx`, beside `More views` and the account menu. `shared/menuRoom.ts` (G-25) serves the last two only. A text search finds no block size limit and no scrolling in `MenuButton.tsx` or `WorkbookSortControl.tsx`. | Not rendered: whether any of the three can be taller than its room is not known. A menu added later has no part to use. | Not planned. Planned on 2026-12-26 as G-57 (§10.3). |
| F-56 | **A write in flight is stated twice where its notice is drawn.** | `WorkbookExplicitPatchRecovery.tsx`: while a write is submitting the notice draws the state line `Saving changes.` and, under it, the message `Saving inspector changes…`. An uncertain outcome draws `The outcome could not be confirmed. The original request is retained.` and `Outcome unconfirmed. Recover the original request.` From source; G-26 made only the accepted change one line. | Two sentences for one state, in two wordings. Each needs a row accepted under D-7. | Not planned. Planned on 2026-12-26 as G-63 (§10.3). |
| F-57 | **A saved change still states its version counter away from its field.** | The same file: where the notice is not at its field, the line reads `Saved, version N.` WS-7 took version counters out of the three areas' text (§9.27); the workbook was outside it (F-46). At its field the version is the attribute `data-row-version` since G-26. | A counter in interface text. Belongs with F-46. | Not planned. Planned on 2026-12-26 as G-63 (§10.3). |
| F-58 | **The candidate discovery's snapshot holds a field nothing reads.** | `WorkbookCandidateDiscovery.ts` declares `failedRead` on its snapshot and writes it in four places. No production module and no test reads it, at HEAD or now; the two `failedRead` readers in the workbook read the entity candidates hook's own field of that name. The dead-code gate does not see an unread property. | Dead state on a published snapshot. Small. | Not planned. Planned on 2026-12-26 as G-59 (§10.3). |
| F-59 | **The busy state of a command is written two ways in the workbook.** | A text search of `apps/web/src/workbook`: 9 lines write `aria-busy` as `… \|\| undefined`, absent while idle, as `ListPaging` and the lists of G-35 do. 21 other lines pass a value directly, which for a boolean leaves `aria-busy="false"` on an idle command. Counted by text; the 21 were not each read. | Tests must know which form a site uses, and assertions of G-35's tests changed with the form. No rule states one form. | Not planned. Planned on 2026-12-26 as G-41 (§10.3). |
| F-60 | **Three audit goldens pass while showing the changes table's cells in the earlier ink.** | The strict comparison of §9.32 (run `ws9-visual-probe-20261226a`): `administrative-audit-inspected-narrow`, `-spacing` and `-zoom` differ from the product in 10,741, 11,939 and 25,823 pixels, by up to 49 levels in a channel. The goldens draw the cell text in muted ink. The product draws the surface's ink since G-18 (§9.23). `-spacing` and `-zoom` equal the committed files; `-narrow` was replaced earlier in the iteration and is the only golden the iteration replaced that differs in a region. | A later return to muted ink would pass, and a reader of these goldens sees the earlier ink. Update mode replaces only a failing comparison, and the guide keeps a golden that satisfies it, so none was forced. | Not planned. Planned on 2026-12-26 as G-64 (§10.3). |
| F-61 | **Eight status strip goldens show `More views` as a filled, bordered button.** | The same comparison: `collaboration-conflict-strip`, `collaboration-recovered-saved-strip`, `collaboration-grid-recovered-saved-strip`, `collaboration-grid-saved-strip`, `collaboration-grid-syncing-strip`, `timeline-grid-conflict-strip`, `timeline-grid-saved-strip` and `timeline-grid-syncing-strip` differ in 2,881 or 2,972 pixels. The goldens draw the trigger with the secondary button's fill `#161A20` and a hairline border. The product draws it with no fill and no border, as a quiet command. The goldens and the trigger's `tone="quiet"` are both as committed in `41199e16f`, and this iteration changed neither that tone nor the quiet rules, so the difference predates it. The eight are not among the 28 goldens the earlier effort's comparison of 2026-12-23 listed. | As F-60. | Not planned. Planned on 2026-12-26 as G-64 (§10.3). |

### 9.3 Gap register

Each gap names its kind: **removal** deletes code and changes nothing an
analyst sees; **structure** moves code and changes nothing an analyst sees;
**visible** changes what is drawn, said or announced. "Passes when" is the
validation criterion. A gap that needs a decision of §9.4 says so and does not
start without it.

#### Dead code (WS-1)

**G-1. Code that production never runs (F-2, F-4). Removal. Done in WS-1
(§9.13). `useTransientMessageController`, which D-2 kept for G-8, is deleted
since OS-10 (§9.15): the guard has no exception, and G-8 restores the hook
from commit `41199e16f` in the change that gives it a consumer. Confirmed by
the maintainer on 2026-12-24 ("Keep it deleted").**

- Remediation: delete `useNetworkFlowExtensionEvents.ts` with its test, its
  catalog row, its ownership entry and its README lines. First confirm that
  the three owners' tests cover what its test covers (a reset on reconnect and
  no second delivery of one sequence), and move any case they lack. Delete
  `emptyAppRouteState` and `extensionCapabilityActivationFailure` with the
  assertions that call them. `useTransientMessageController` follows D-2: it
  moves into the strip under G-8, or it is deleted here.
- Area: implementation, tests, documentation.
- Rationale: a test of an uncalled hook proves nothing about the product, and
  the hook's unused parameters show that its callers left long ago.
- Long-term benefit: every test and catalog row of these areas exercises code
  that ships.
- Compatibility and migration: none. No public shape, selector or text
  changes.
- Risk if left: the next reader takes the hook for the way Network Analysis
  subscribes, and changes it to no effect.
- Passes when: the module and export scans report no production-unused module
  or name in the three areas; the owners' unit rows hold the moved cases;
  `make lint CHECK=types` and the owner slices pass.

**G-2. The grid adapter's row-state port (F-14). Removal. Needs D-10. Done
in WS-1 (§9.13).**

- Remediation: delete `getRowState`, the row-state merge behind it, the state
  classes that no rule styles, and their tests.
- Area: specification (Design §8.2, unit OS-7), implementation, tests.
- Rationale: the port's one planned use was declined. An unused port on a
  component every grid mounts is a second way to mark a row that nothing
  exercises in a browser.
- Long-term benefit: a row's state has one source, the cell-write projection
  and the selection the adapter already owns.
- Compatibility and migration: none in the product. Design §8.2 names the
  grid's notice as the stale marker of a block; the per-row route, which no
  surface ever used, goes.
- Risk if left: a surface starts using the port and gets a marker that no
  capture or browser row has ever proved.
- Passes when: `git grep getRowState` returns nothing; the adapter's unit
  slice and the grid geometry row pass; no golden changes.

**G-3. The selector lists name what is rendered and read (F-5, F-6).
Removal, and tests. Done in WS-1 for the 18 names on no element and for 17
unread IDs on elements that are not commands (§9.13), and for the 24 unread
IDs on commands and inputs (§9.16). The built selector check then
reported 32 names and 23 functions across the client, all settled (§9.17);
`saved-graph-reload` went once production stopped looking it up. Done.**

- Remediation: delete the 18 names that are on no element. For the 41 IDs no
  test reads, decide by name. Of the 15 known when the plan was written, six
  name commands: cancelling a delete, a rename and an indicator link;
  applying and clearing a rejected-row query; reloading a saved graph. The 26
  that WS-0 added are sorted the same way as the first step of WS-1. Each
  command gets a browser check unless a row already drives it by its
  accessible name. The rest lose the ID unless a row needs it.
- Area: implementation, tests.
- Rationale: the lists are the contract between the product and its browser
  rows. A name that selects nothing, or that nothing selects, is not part of
  it.
- Long-term benefit: an unused name is a signal again, and G-5's check keeps
  it one.
- Compatibility and migration: none for analysts. Test IDs are not a public
  contract.
- Risk if left: six commands or more stay unproved in a browser.
- Passes when: the selector scan reports no name without an element and none
  without a reader; each command among them has a check that fails when the
  command is disabled.

**G-4. Rules that style nothing (F-7). Removal. Done in WS-1 (§9.13).**

- Remediation: delete the `.network-flow-filter-chip` and
  `.network-flow-link-dialog` rules.
- Area: implementation.
- Rationale and benefit: the stylesheet states only what is drawn.
- Compatibility and migration: none.
- Risk if left: none beyond the reading cost.
- Passes when: the style scan reports no rule without an element; the Network
  Analysis visual rows pass with no golden changed.

**G-5. The compiler and the lint see unused code (F-8). Structure, and a
guard. The guard needs D-8. WS-1 found the remediation below wrong in two
places. The names that only tests used are deleted (§9.14). The export
guard is unit OS-10 of §9.10, adopted and built (§9.15). The selector check
is designed in §9.16 and built in §9.17. Done.**

- Remediation: remove `export` from the 107 names used only in their own
  file, with the TypeScript parser, so `noUnusedLocals` judges them. Delete
  what it then reports. Add two checks to `make lint CHECK=frontend`: an
  exported name of `apps/web/src` has a production importer or is listed as a
  test seam with a reason, and a selector name has an element and a reader.
- Area: implementation, tooling.
- Rationale: F-2 and F-4 were found by a scratch scan. Without a check the
  same drift returns.
- Long-term benefit: dead code is reported when it is made, not at the next
  review.
- Compatibility and migration: none. The 57 test seams are listed, not
  removed (§9.7).
- Risk if left: this iteration's removals are a one-time cleaning.
- Passes when: the check fails on a seeded unused export and a seeded unused
  selector name, and passes on the tree. `tools/AGENTS.md` is read first.

#### Status and messages (WS-2)

**G-6. The filter editor is placed in the work area, not against the window
(F-1). Visible in the compact band. Done in WS-2 (§9.18), where the editor
may also open over its summary when there is no room under it.**

- Remediation: render the editor at the block end of the work area's row, so
  the work area is its containing block. Delete the base rule's arithmetic on
  the strip's height and the 768 px override.
- Area: implementation, tests.
- Rationale: a rule that subtracts the strip's height from the window has to
  be repeated in every band, and one band was missed. An editor inside the
  work area cannot meet the strip in any band.
- Long-term benefit: the strip's height or a new band never touches Network
  Analysis.
- Compatibility and migration: above 768 px the editor stays 8 px above the
  strip. At 768 px and below it rises by 32 px. At 1024×720 the open editor
  still lies over the read-only box of N-3 until G-12 removes that box.
- Risk if left: the strip covers the editor's last row of fields in the
  compact band.
- Passes when: with the editor open at 1440×900, 1024×720 and 768×640 its box
  and the strip's do not intersect; the check fails at 768×640 before the
  change.
- Confirmed rendered in WS-0 (§9.11): at 768×640, with one filter, the
  filter group ends 11 px under the strip and the editor covers
  `Apply query`. At 1024×720 and 1440×900 it ends 21 px above the strip.
- Joined from the walk (N-12): placing the editor at the work area's block
  end keeps it far from its summary on a tall window, 390 px at 1440×900.
  The remediation is therefore narrower: the editor opens directly under its
  summary, positioned from its own `details`, and its block size is limited
  to the room down to the work area's end, scrolling inside when it is
  taller. The gap's first step chooses how the limit is computed in the
  pinned browser. Passes when, in addition: at each of the three sizes the
  editor starts within one spacing step of its summary.

**G-7. The deck's save state reads apart from the workbook's (R-5, F-13).
Visible. Needs D-1. Done in WS-2 (§9.18).**

Second version, 2026-12-24, on the maintainer's "Draft both": it rests on the
second draft of unit OS-1 (§9.10), adopted in Design 0.13.0 on the
maintainer's "Adopt both" of 2026-12-24. The first version,
one label in the strip for everything unsaved, is withdrawn with the first
draft, because Core 03 REQ-03-089 maps the strip's labels to workbook work
alone. Under this version F-13 is closed as designed: the strip is the
workbook's on every surface.

- Remediation: the Report builder's header names what its label is about,
  with the word `Deck` before the label. The strip is unchanged.
- Area: specification (Design §13.2, unit OS-1, second draft),
  implementation (`DeckHeader.tsx`), tests, documentation (the analyst guide
  and the source guide of `apps/web/src/reportBuilder/deck` restate the
  header's label).
- Rationale: R-5 is two bare `Saved` labels that read as one fact said
  twice, or as a contradiction when they differ. They are two facts from two
  owners. A name on the one the workspace adds says so, and each owner keeps
  its own state.
- Long-term benefit: the strip has one meaning on every surface and no
  workspace feeds it; a workspace that saves on its own names its state
  where it shows it.
- Compatibility and migration: the header's label gains one word. The
  element that carries the label and its `data-save-state` keep their text,
  so checks that read it stand. Announcements are unchanged. The Report
  builder goldens that show the header change.
- Risk if left: an analyst reads the footer's `Saved` as the deck's while
  the deck is syncing.
- Passes when: with a deck save held in flight the header reads
  `Deck Syncing` as one accessible text and the strip reads `Saved`; with a
  workbook write held in flight on the Report builder the strip reads
  `Syncing` and the header `Deck Saved`.
- Limit: the strip's label has no name, so it can still be taken for the
  deck's. Naming it too is the alternative recorded in §9.10.

**G-8. The strip takes typed status, and owns the confirmation clock (F-3).
Structure, then visible. Needs D-2. Since OS-10 it also restores
`shared/useTransientMessageController.ts` and its test from commit
`41199e16f`, with the catalog row, the two ownership entries and the two
guide lines that §9.15 removed. Done in WS-2 (§9.18).**

- Remediation: `statusStrip` takes status items, each a state, a confirmation
  or an error with its text, in place of markup. The strip joins them, shortens
  them, owns their live regions and, for a confirmation, runs Design §10.7's
  clock with `useTransientMessageController`. Network Analysis passes its
  parts as items; `statusParts` of §8 is deleted.
- Area: implementation, tests.
- Rationale: §8 fixed a missing separator inside markup the strip could not
  see. Typed items put joining, announcing and timing in the one place that
  can do them the same way for every workspace.
- Long-term benefit: a workspace cannot build a status line that differs from
  another's, and §10.7 has one implementation with a consumer.
- Compatibility and migration: a confirmation such as `delete-me was
  deleted.` leaves after five seconds of visible, unpaused time. States and
  errors stay. The workbook's own confirmations are not converted here
  (§9.7).
- Risk if left: confirmations of finished actions stay on screen with no
  time on them, and an adopted rule keeps a tested implementation that nothing
  uses.
- Passes when: a browser row deletes a table and sees the confirmation leave
  after the clock and stay while the pointer rests on it; the status text
  assertion of §8 passes unchanged.

**G-9. The incident directory announces once (A-3). Visible to assistive
technology. Done in WS-2 (§9.18); the check after `Load more incidents` is
a unit check.**

- Remediation: first count the live regions that hold `Loaded 2 incidents.`
  and record which are live. Then one owner renders the directory's status:
  the landing. `App.tsx` stops repeating a child surface's status in the
  shell's region.
- Area: implementation, tests.
- Rationale: `incidentDirectoryStatusText` is rendered by `App.tsx` and by
  `IncidentLanding.tsx`. A message has one owner.
- Long-term benefit: the shell's region carries shell messages only.
- Compatibility and migration: one announcement where there may be two.
- Risk if left: a screen reader user hears each directory message twice.
- Passes when: an accessibility row finds the message in exactly one live
  region after the directory loads and after `Load more incidents`.

#### Lists (WS-3)

**G-10. One paging control (N-2, F-9). Structure, then visible. Needs D-3.
Done in WS-3 (§9.20); no browser row pages by key.**

- Remediation: one cursor-paging component in `apps/web/src/shared`:
  `Previous`, the page position and `Next`, drawn only when there is a
  previous or a next page, with a slot for a surface's own commands (Network
  Analysis's `Refresh page`). The four sites of F-9 use it and lose their own
  `nav`. The page sentences of the two audit models go with it (A-1).
- Area: specification (Design §12.8, unit OS-2), implementation, tests.
- Rationale: four copies give four behaviors. Design already states the rule
  for Commands; the component makes it the rule for every paged list.
- Long-term benefit: a new paged list gets paging, its hiding rule, its
  disabled states and its announcement by using one part.
- Compatibility and migration: a one-page result shows no paging. Focus moves
  to the list when the control a press was on disappears. Goldens of the four
  surfaces change. Commands takes the component if its state fits without a
  second mode. The saved-view popover does not: its `First` also refreshes
  discovery, and OS-2 leaves it out of the rule.
- Risk if left: N-2 stays, and the next paged list is a fifth copy.
- Passes when: a one-page result draws no paging on each of the four
  surfaces; a two-page result pages forward and back by keyboard; focus is on
  a visible control after every press.
- Joined from the walk (N-8, A-7, F-15): the component also replaces
  Network Analysis's three other pagers, which page a held result by index:
  `BoundedGraphNavigation`, `BoundedPager` and the contributor pager. It
  takes a position text and whether a previous and a next page exist, so
  cursor paging and index paging are one part. Memberships and Membership
  audit are two of the four sites above; the walk confirmed them rendered.
  Passes when, in addition: the Rejected view with no result, Saved graphs
  with one page and Contributors with one page draw no paging, and no `nav`
  holding `Previous` and `Next` remains outside the shared part in the three
  areas.

**G-11. Every timestamp goes through the shared one (A-2, F-9). Visible.
Done in WS-3 (§9.20); the lint rule does not follow a value through a
variable.**

- Remediation: the four sites of F-9 render `ListTimestamp`. G-5's lint gains
  one rule if D-8 is given: a field whose name ends in `_at` is not rendered
  as text.
- Area: implementation, tests, tooling.
- Rationale: step I-3 of the remediation made the shared timestamp and missed
  these four.
- Long-term benefit: one format, one tooltip with the complete value.
- Compatibility and migration: reference packs, a user's provider binding and
  an incident's close time show `2026-12-24 08:38:19 UTC` in place of the
  stored value. Reference pack goldens change.
- Risk if left: nanoseconds in an administrator's list.
- Passes when: no golden or browser row shows a fractional second on these
  surfaces; the lint rule fails on a seeded `{pack.last_verified_at}`.
- Joined from the walk (A-8): a fifth site,
  `apps/web/src/imports/CommittedSourcesPanel.tsx:155`, prints
  `committed_at` with microseconds in Original import sources. It renders
  `ListTimestamp` too. Passes when, in addition: that row shows seconds at
  most. R-7 was withdrawn and adds nothing here.

**G-30. A count names its noun in one place (N-9, F-18). Structure, then
visible. Done in WS-3 (§9.20).**

- Remediation: one function in `apps/web/src/shared` returns a number with
  its noun in the right number, from a singular and a plural: `1 table`,
  `2 vertices`. The sites of F-18 use it, and so do the status parts of G-8
  and the page sentences that G-10 and G-23 rewrite.
- Area: implementation, tests.
- Rationale: seven sites join a number to a noun, four of them without
  agreement.
- Long-term benefit: a new count cannot disagree with its noun.
- Compatibility and migration: `1 tables` becomes `1 table`, and likewise
  for vertices, edges and source tables. Assertions on those texts change.
- Risk if left: N-9's counts stay wrong whenever a count is one.
- Passes when: a unit test covers zero, one and two; the graph view with one
  table reads `1 table`; none of the sites of F-18 holds a noun of its own.

#### Grids (WS-4)

**G-12. A grid that never edits says so once, and not over its rows (N-3).
Visible. Needs D-4. Done in WS-4 (§9.22); the closed Timeline's label rests
on two older adapter unit tests.**

- Remediation: the adapter tells a grid that cannot edit by nature from one
  whose editing is suspended. The first draws no state box; its hint is the
  grid's accessible description. The second keeps today's label (`Closed,
  read-only`). `NetworkFlowGridFrame` declares the kind once for its four
  grids.
- Area: specification (Design §12.8, unit OS-3), implementation, tests.
- Rationale: a state box reports an exception. On Network Analysis the
  exception is permanent, so the box only covers rows.
- Long-term benefit: the operational state plane means "something changed"
  on every surface.
- Compatibility and migration: the bordered `Network Flow rows are
  read-only…` box leaves the grid's corner. The Network Analysis goldens
  that show a grid change.
- Risk if left: the heaviest text on the rows view is a constant.
- Passes when: no element is drawn over the grid's rows at rest; the grid's
  accessible description holds the hint; a closed incident's Timeline still
  shows its label.

**G-13. The Network Analysis grid frame is declared once (N-6, F-9).
Structure, then visible. Done in WS-4 (§9.22).**

- Remediation: the row gutter and the interaction kind move into
  `NetworkFlowGridFrame`, out of the three and four places that repeat them.
  The gutter's header shows `Row` with the accessible name `Source row`.
- Area: implementation, tests.
- Rationale: 64 px cannot hold `Source row`, and widening the gutter costs
  every row 32 px of data.
- Long-term benefit: a fifth grid on this surface inherits its frame.
- Compatibility and migration: the header reads `Row` where it read
  `Sourc…`.
- Risk if left: a clipped first header on the surface's main view.
- Passes when: the gutter header's text is not clipped at 100% and under text
  spacing; `git grep 'label: "Source row"'` finds one place.

**G-14. Rows keep a floor in the compact band (N-5). Visible. Needs D-5.
Done in WS-4 (§9.22); the query controls collapse by size class, not by
measured room.**

- Remediation, as recommended in D-5: the rows area has a floor of its header
  and three rows. Below the height where the stack above it leaves less, the
  query form closes to one line that names the applied query and opens on
  request.
- Area: specification (Design §13.1, unit OS-4), implementation, tests.
- Rationale: at 768×640 the surface shows controls for a result it cannot
  show.
- Long-term benefit: the compact band has a stated least content, as the
  workbook's view bar has since the remediation.
- Compatibility and migration: at heights below the threshold the query form
  starts closed. Above it nothing changes.
- Risk if left: Network Analysis is unusable at the least supported size.
- Passes when: at 768×640 with one table at least three rows are visible and
  the query form opens and applies by keyboard. WS-0 measures first whether
  three rows fit there; OS-4 is adopted with the number that does.
- Measured in WS-0 (§9.11): closing the query form to one line is not
  enough. It leaves room for the header and 2.8 rows, about 8 px short of
  the three rows that OS-4 now requires. The rest comes from the rows area's
  own header, which takes 161 px there, or from the diagnostics line, which
  takes 57 px on two lines. This gap covers that too.
- Joined from the walk (N-11): the grid is sized by the rows area and never
  runs past it. Passes when, in addition: at 1024×720 and 1440×900 the
  grid's box and the status strip's do not intersect.

**G-15. One primary command on Network Analysis (N-4). Visible. Done in
WS-4 (§9.22); the header's import command is secondary in every state.**

- Remediation: `Import NetFlow CSV` in the header takes the secondary tone
  when a table exists. It stays primary in the empty state, which Design
  §13.1 names. `Apply query` is the view's primary.
- Area: implementation, tests.
- Rationale: two filled yellow buttons leave no reading order.
- Long-term benefit: the primary tone means "the next step" on this surface
  as on the others.
- Compatibility and migration: one button's paint. Its goldens change with
  G-12's.
- Risk if left: minor.
- Passes when: a browser check counts one primary button on the rows view and
  on the graph view with a table, and one in the empty state.
- Joined from the walk (N-10): on Saved graphs the view's primary is
  `Save current graph`. With `Import NetFlow CSV` secondary whenever a table
  exists, that view has one primary too. Passes when, in addition: the count
  is one on the Saved graphs view.

**G-16. A cell editor is named by its field and row on every grid (W-1).
Visible to assistive technology. Done in WS-4 (§9.22); asserted on four
surfaces.**

- Remediation: one naming function in the workbook's grid layer, from the
  field's label and the row's label, with `new row` for the insertion row.
  Timeline's `timelineRowModel` naming becomes its caller.
- Area: implementation, tests.
- Rationale: step I-4 did this for Timeline. On Hosts the editor of a saved
  row and the new-row input share the name `Display Name value`.
- Long-term benefit: a new surface gets correct names without writing them.
- Compatibility and migration: accessible names change on generic grids.
- Risk if left: a screen reader user cannot tell which row is being edited.
- Passes when: on Hosts the editor of a saved row and the new-row input have
  different names, and neither holds a record identifier.

**G-29. Saved graphs sits in the workspace's content frame (N-10).
Visible. Done in WS-4 (§9.22); no golden was added, since two show the
view.**

- Remediation: the Saved graphs view renders inside the frame that gives the
  rows and graph views their inline margin. Its result lists take the room
  the frame gives them: a vertex or an edge entry is one line and truncates,
  with its complete text available. The gap's first step reads which
  container supplies that margin, which this plan did not.
- Area: implementation, tests.
- Rationale: the view starts at the window's edge, its command's focus ring
  is cut by it, and an edge entry wraps to four lines in 190 px.
- Long-term benefit: a fourth Network Analysis view gets its margins by
  being placed in the frame.
- Compatibility and migration: the view moves inward by the frame's margin.
  No golden shows Saved graphs today, so one is added.
- Risk if left: the surface's newest view looks unfinished and clips a focus
  ring.
- Passes when: at 1440×900, 1024×720 and 768×640 every element of the view
  lies inside the frame's inline margin, the focus ring of
  `Save current graph` is drawn whole, and an edge entry is one line tall.

#### Fields and tables (WS-5)

**G-17. Field groups and labels come from the control layer (N-7, R-2,
F-11). Structure, then visible. Done in WS-5 (§9.23); of the ribbon, the
labels and commands have one type, and `Dim` and the mark tools wait for
G-20.**

- Remediation: the layer gains a field-group part (a `fieldset` with the
  token boundary and legend type) and one label rule. The 26 field sets of
  the three surfaces use it, and labels in a command row take the row's type.
- Area: implementation, tests.
- Rationale: the two findings are the same gap: a field set and a label have
  no definition, so each file's default shows.
- Long-term benefit: the layer covers the frame around a field as well as
  the commands beside it. Inputs can follow later (§9.7).
- Compatibility and migration: field sets lose the browser's light border
  for the token boundary; `Row height` takes the ribbon's type. Goldens of
  the graph view and the builder change.
- Risk if left: N-7 and R-2 stay, and each new form picks its own border.
- Passes when: no `fieldset` on the three surfaces has a computed border
  colour outside the tokens; every item of the ribbon has one font size and
  weight.
- Joined from the walk (A-10, F-21): the three forms of the Security tab
  become named field groups, so `Current password` and `Current TOTP code`
  are each unique within a named group. Passes when, in addition: every form
  on the Security tab has an accessible name.

**G-18. One table presentation (N-7, F-9). Structure, then visible. Done
in WS-5 (§9.23).**

- Remediation: one set of table rules in `apps/web/src/shared`, as class
  rules, for the six hand-built tables. Cell text and a row's command share
  one baseline.
- Area: implementation, tests.
- Rationale: four style sets for six tables, and one of them misaligns a
  button.
- Long-term benefit: band rules for a table need no force (G-19).
- Compatibility and migration: small paint differences where the four sets
  differ today; the slice records each.
- Risk if left: minor.
- Passes when: in the vertex and edge tables the cell text and `Select` have
  equal baselines; the table style constants of F-9 are gone.

**G-19. A layout that changes with the band is a rule (F-10). Structure.
Done in WS-5 (§9.23).**

- Remediation: the five elements whose band rule needs `!important` take
  their layout from the rule, and the inline copy is deleted.
- Area: implementation.
- Rationale: an inline style and a media rule for one property is two
  definitions, and the second only wins by force.
- Long-term benefit: the pattern to follow when a layout needs a band.
- Compatibility and migration: none.
- Risk if left: the pattern spreads.
- Passes when: `git grep '!important'` finds nothing in the three areas, and
  the visual suite passes with no golden changed by this gap.

**G-31. A field's error waits for input (N-9). Visible. Done in WS-5
(§9.23); no shared hook was built, and the sorted list is in §9.23.**

- Remediation: the save-graph dialog marks `Display name` invalid only after
  the analyst has typed in it or submitted, which Design §12.8 requires. The
  gap's first step sorts the 45 uses of `aria-invalid` in the three areas
  into those that wait and those that do not. If more than three do not,
  they share one hook in `apps/web/src/shared` that holds whether a control
  was entered or submitted; otherwise each is corrected where it is.
- Area: implementation, tests.
- Rationale: the dialog opens with its only field marked wrong.
- Long-term benefit: the adopted rule has a known list of the fields it
  binds on these surfaces.
- Compatibility and migration: a dialog opens without an error mark. Nothing
  else changes.
- Risk if left: a departure from Design §12.8 on a surface the remediation
  did not reach.
- Passes when: the dialog opens with no invalid mark and no error text; an
  empty submit marks the field and puts focus in it; the sorted list is in
  §9.9.

**G-34. Choosing a file and submitting it is one part (A-13, F-19).
Structure, then visible. D-12 is accepted and OS-9 is adopted. Done in WS-5
(§9.23); the native input stays the control and the layer paints its
button.**

- Remediation: one file-submission part in `apps/web/src/shared`. The
  chooser is drawn as the layer's secondary button with the chosen file's
  name beside it, over the native input, and the submit command has one rule
  for the case of no file, as D-12 decides. Three forms send a chosen file
  and take the part: Incident import, Reference packs and the Import
  assistant's `Upload and discover`. The other three inputs of F-19 open the
  chooser from a layer button and act on the choice (`Import NetFlow CSV`,
  the evidence `Attach file` and the draft row's attach command), so they
  have no empty submission and stay as they are. All six were read on
  2026-12-24 for OS-9.
- Area: specification (one Design paragraph in §12.5, unit OS-9),
  implementation, tests.
- Rationale: two forms on one page answer the same mistake in two ways, and
  the chooser is the only control on the page the layer does not paint.
- Long-term benefit: the next import form gets its chooser, its paint and
  its empty-case rule from one part.
- Compatibility and migration: one of the two forms changes how it answers
  an empty submit. The chooser's look changes on both; administration
  goldens change.
- Risk if left: A-13 stays, and the two rules drift further with the four
  other inputs.
- Passes when: both forms answer an empty submit the same way; the chooser
  shows the secondary button's pointer states in the control-states row; the
  reference pack row that imports real pack bytes passes unchanged in what
  it does.

#### Report builder (WS-6)

**G-20. Ribbon items are one family (R-2). Visible. Done in WS-6 (§9.26);
the layer's `button.selected` covers every button that carries a pressed
state.**

- Remediation, as recommended in D-6: an armed tool and `Dim` are toggle
  buttons of the button family, with a pressed state from tokens. The tab
  family is left to controls that show a panel.
- Area: specification (Design §12.2, unit OS-5), implementation, tests.
- Rationale: Design's tab selects a surface or a section, and an armed tool
  selects neither. The family split is also why ribbon items differ in type.
- Long-term benefit: the remediation's open question is closed, and the
  layer has the pressed state a toolbar needs.
- Compatibility and migration: the mark tools and `Dim` already expose
  `aria-pressed`, so nothing changes for assistive technology. Their paint
  changes from the tab's underline to the selected button's fill.
- Risk if left: an unanswered Design question on every ribbon.
- Passes when: every ribbon item has one font size and weight; no ribbon
  control uses the tab family; the control-states row covers
  `button.selected`.

**G-21. A native exception shows pointer states (R-3). Visible. Done in
WS-6 (§9.26); the seven are picture parts of the control layer, not
exceptions.**

- Remediation: the layer's table lists each of the seven native-element
  exceptions with its selector, its reason and the states that apply. The
  control-states row visits them. The slide thumbnail takes hover and pressed
  paint from tokens.
- Area: implementation, tests.
- Rationale: an exception to the element rule became an exception to the
  state rule, because the row that proves states reads only the table.
- Long-term benefit: an exception is declared data that a test walks.
- Compatibility and migration: the thumbnail changes under the pointer.
- Risk if left: minor.
- Passes when: the control-states row fails for a listed exception without a
  hover rule, and passes on the tree.

**G-22. A page error or console error fails a browser row (R-4, F-12).
Tests. Done in WS-6 (§9.26); R-4 is the review tool's own (F-41), and the
gate is on for 44 spec files.**

- Remediation: reproduce R-4 with a console listener and name the frame and
  dependency that read `navigator.serviceWorker`; no product source does.
  Remove the read by configuration, or list that one message as expected for
  that frame. Then every browser row of the three surfaces rejects page
  errors and unexpected console errors through
  `apps/web/e2e/support/runtime`, after one measuring run records what the
  suites log today.
- Area: tests, implementation.
- Rationale: the review tool found an error that the Report builder's own
  browser rows cannot see.
- Long-term benefit: a runtime error is a failing row.
- Compatibility and migration: none for analysts.
- Risk if left: errors reach a deployment unseen.
- Passes when: a seeded `console.error` and a seeded thrown error each fail a
  row of each surface; the suites pass with the expected list stated in one
  file.

**G-27. A presentation keeps its keys wherever focus is (R-6, F-20).
Visible to a keyboard user. Done in WS-6 (§9.26).**

- Remediation: `Presenting` listens for its keys on the document for as long
  as it is mounted, in the effect that already owns full screen. Tab and
  Shift+Tab are handled there and leave focus on the slide. The element's
  own key handler is deleted.
- Area: implementation, tests.
- Rationale: the presentation is all that is on screen, and a presenter
  cannot see which element has focus. Today one Tab press turns off Escape
  and the arrow keys.
- Long-term benefit: one owner of the keyboard while presenting. A control
  added to the presentation later is reached by a stated rule.
- Compatibility and migration: none. The keys do what they did before a Tab
  press.
- Risk if left: where the browser refuses full screen, a keyboard user who
  presses Tab cannot leave the presentation.
- Passes when: a browser check presses `Present`, Tab, ArrowRight and
  Escape, sees the next step and then the builder with focus on `Present`;
  it fails before the change. The builder's keyboard-paths row passes.

#### Wording (WS-7)

**G-23. Administration reads as the administrator's task (A-1). Visible.
Needs D-7. Done (§9.28, §9.29).**

- Remediation: the user detail states facts in words (`Active`, `Deployment
  administrator: no`), and the two version counters leave it for data
  attributes. Statuses that only report a finished load are removed:
  `Deployment users loaded`, `Loaded target user`, `Deployment
  administration ready.` The page sentences go with G-10. Strings are
  proposed and accepted before they are applied, as in step I-1, and tests
  read attributes before the text changes.
- Area: implementation, tests.
- Rationale: Design §12.8 as adopted with the remediation.
- Long-term benefit: the shell's live regions carry only what changed.
- Compatibility and migration: text and some accessible names change, and
  the administration goldens with them.
- Risk if left: the administrator's screens are the product's least
  finished.
- Passes when: no interface string on these panels contains `Loaded`, `true`
  or `false`, or a version counter; the accepted strings are in §9.9.
- Joined from the walk (A-6, A-8, A-10, A-12, N-9): the string set grows to
  the incident's Controls panels, the Security tab's authenticator state,
  reference pack operations, Incident import, Saved graphs and the graph
  view, and to the two raw identifiers the walk met where a name exists (a
  member card's account, an import source). The procedure is the same: the
  list is proposed in §9.9 and applied when accepted, under D-7. The count
  texts go with G-30 and the page sentences with G-10. Passes when, in
  addition: no interface string on those panels holds a version counter, a
  state value with an underscore, or an identifier beside a name.

**G-24. Interface text does not say "confirmed" (the remediation's open
item). Visible. Needs D-7. Done (§9.28), with a lint rule that keeps it.**

- Remediation: list the lines (about 90 in `app`, 7 in `networkFlow`, 2 in
  `reportBuilder`), group them by pattern, propose a replacement per pattern
  and apply on acceptance.
- Area: implementation, tests.
- Rationale: §12.8 names the word. The lines stand against an adopted rule.
- Long-term benefit: one vocabulary for an outcome that is known, pending or
  unknown.
- Compatibility and migration: text only. Stable error codes are unchanged.
- Risk if left: the rule is adopted and mostly unmet on the shell.
- Passes when: a scan of interface strings in the three areas finds neither
  `confirmed` nor `unconfirmed`.

#### Workbook items (WS-8)

**G-25. `More views` takes the room there is (W-2). Visible. Done in WS-8
(§9.31); the room is measured up to the edge that would cut the menu, so in
a short window the open menu lies over the view bar.**

- Remediation: the menu family's block size limit is the room between the
  top bars and the strip, not `28rem`, and a menu that still scrolls shows a
  cue at the cut edge.
- Area: implementation, tests.
- Rationale: at 900 px a fixed limit cuts the menu to ten of its eighteen
  lines and shows no sign of more.
- Long-term benefit: every menu of the layer gets the limit and the cue.
- Compatibility and migration: the menu is taller on tall windows.
- Risk if left: surfaces below the tenth line are found only by scrolling a
  menu that does not look scrollable.
- Passes when: at 1440×900 the menu is as tall as its content or the room
  between the bars and the strip, whichever is less; at 1024×640 the cue is
  drawn and the last entry is reachable by keyboard.
- Joined from the walk (A-11): the account menu is a menu of the same
  family. Its limit is the room between the top bar and the window's lower
  edge. Passes when, in addition: at 768×640 with Controls expanded the
  account menu lies inside the window below the top bar, the cue is drawn,
  and `Account settings` is reached by keyboard without the menu moving.

**G-26. An inspector editor's own work adds nothing above it, and a
saved-change notice is one line (W-3). Visible. Needs D-9. Done in WS-8
(§9.31); the one-line check does not run at the 420 px minimum.**

Second version, 2026-12-24, on the maintainer's "Draft both": it rests on the
second draft of unit OS-6 (§9.10), adopted in Design 0.13.0 on the
maintainer's "Adopt both" of 2026-12-24. The first version, a
notice region at the end of the inspector, is withdrawn with the first draft,
because Design §7.3 allows one scrolling body under a bounded header.

- Remediation, in two parts. While a field's editor is attached, the owner
  contributes no attention entry for that field's draft, its write in flight
  or the write's outcome; the editor shows them, and the entry appears when
  the editor detaches with the work unfinished. The notice of an accepted
  change at its field is one line: the outcome and the dismiss command,
  without the record and the field that the row already names.
- Area: specification (Design §12.7, unit OS-6, second draft),
  implementation (`workbookInspectorOrdinaryAttention.ts`, whose three
  callers already hold the attached field; `WorkbookExplicitPatchRecovery.tsx`),
  tests.
- Rationale: W-3's first movement has a cause, and it is not a missing
  compensation. The moment a draft exists, the editor's own draft is listed
  as unfinished work above it: `View: Unsaved draft: <field>` in the header
  and the summary at the start of the body. Its write in flight is listed
  the same way. Attention is for work the analyst is not looking at.
  Removing the entry removes the movement. Holding the editor's place by
  scrolling would leave the header's line, which no scroll offsets when the
  body does not overflow.
- Long-term benefit: one rule for what attention lists, and nothing appears
  above an editor because of what is typed in it.
- Compatibility and migration: an analyst who scrolls away from an attached
  editor that holds a draft sees no header entry until the editor detaches.
  Closing the inspector still says that unfinished work is retained. The
  notice's text shortens and its commands keep the field in their names. The
  inspector goldens that show a draft or a saved-change notice change.
- Risk if left: the first typed character in an inspector field moves that
  field by the 114 px W-3 measured, and a save keeps the rows below 173 px
  lower until the notice is dismissed.
- Passes when: typing in an attached editor, submitting it and its
  acceptance each leave the editor's control where it was and add no entry
  to the header or to the start of the body; closing the editor with the
  draft unsaved adds the entry; and the notice of an accepted change in a
  compact row is one line tall at the inspector's 420 px minimum.
- What remains of W-3: the unsaved-change block still opens below the
  control when a draft first differs (159 px in W-3) and moves the rows
  below the field. Core 04 AC-571 and Design §12.7 require its content, so
  it stays. And when an editor detaches with work unfinished, the entry
  appears at that moment. On a switch to another field's editor the new
  editor has no reading position under Design §12.7, so it moves by the
  entry's height. That is read from the adopted text and was not run.

**G-35. The workbook's paged lists use the shared paging part (F-22, F-24).
Structure, then visible. Added 2026-12-25 (§9.21). Done in WS-8 (§9.31);
batch records and replacements are checked in unit tests only.**

- Remediation: the seven lists of F-22 draw their paging with
  `shared/ListPaging.tsx`: batch record choices, candidate browsing, the
  reference control, duplicates, replacements, linked Evidence and mention
  targets. Each passes whether a previous and a next page exist, a position,
  and a way to put focus on its list. `First`, `Restart`, `Refresh` and
  `Retry` stay each list's own commands beside the paging. A page sentence
  that only restates the paging goes (`More duplicates are available.`,
  `; more available`), and a count that stays is written with `countNoun`.
  At the three sites of F-24, the code that keeps a pressed `Previous` or
  `Next` enabled is deleted. What that code does for `Retry` is read at the
  site first and kept only where the part cannot do it. A need that a site
  proves, such as a busy state, goes into the part and not into the site.
- Area: implementation, tests. Design §12.8 (unit OS-2) already covers every
  list read in pages. Core 03 REQ-03-310 and Design's rule for the merge
  counterpart list name `Previous`, `Next` and `Restart`, which stay.
- Rationale: WS-3 made the paging rule true in three areas and left it false
  in the workbook. Six of the seven draw a paging command on a one-page
  result. Four disable a command natively under focus, and three carry
  their own code against that; the shared part keeps focus by construction.
- Long-term benefit: one paging part in the client. A paged list added to
  the workbook gets the hiding rule, the unavailable state and the focus
  rule by using it, and no site owns focus code for paging.
- Compatibility and migration: a one-page result shows no paging command in
  the workbook. The commands are named `Previous` and `Next` inside a named
  navigation. 12 unit test files and 5 browser test files read these lists'
  command names; those that read `Previous` or `Next` by an old name move to
  the navigation's name. Captures that show one of these pagers
  change. The visual specs name none of the commands, so the captures are
  found by a visual run before the change, and each difference is reviewed
  before one refresh.
- Risk if left: two paging behaviors in one product, three copies of focus
  code that a fourth list would copy again, and the focus hazard of F-24.
- Passes when: each of the seven draws no paging command on a one-page
  result; a longer result pages forward and back by keyboard, with focus on
  a visible control after every press; and the only `Previous` and `Next`
  commands built outside the shared part are those that step through single
  items or that OS-2 leaves out: the saved-view popover, the time-bucket
  commands, the builder's step tools, Find and the conflict navigator.
- Not read yet: what `Retry` needs from the focus code of F-24; whether
  each list has an element that can take focus; which captures show a pager.

**G-36. Committed sources keeps the analyst's place (F-23). Visible. D-13
is answered: the list appends. Added 2026-12-25 (§9.21). Done in WS-8
(§9.31); the append is proved in its unit row, since no browser fixture has
a second page of sources.**

- Remediation, as D-13 settled it: the list appends. `Load more sources`
  adds the next page under the rows already shown, and the panel keeps the
  loaded rows while a source's detail is open, so `Back to sources` returns
  to the same list at the same place. `Next sources` and the cursor in the
  panel's selection go. The alternative that D-13 set aside was paging with
  `ListPaging`, with the earlier cursors and the page a source was opened
  from kept in the panel.
- Area: implementation, tests. No specification change: Design §12.8 states
  both forms, and Core 01 gives this read a forward keyset cursor.
- Rationale: the panel is a history an analyst scans for one file. Today a
  later page replaces the list, the earlier one cannot be reached except
  from the start, and opening a source loses the place. Appending needs no
  list of earlier cursors, which would be the ninth in the client (F-25).
- Long-term benefit: the panel holds one list and one continuation, and has
  no paging state to keep in step with the detail view.
- Compatibility and migration: `Next sources` becomes `Load more sources`.
  One browser test file reads `Back to sources`; none reads `Next sources`.
  A page holds 50 sources, so most incidents never show the command.
- Risk if left: an analyst with more than 50 committed sources loses the
  place on every opened source, and the only paged read of Imports has no
  test.
- Passes when: with a first page that has a continuation, `Load more
  sources` adds the second page under the first and keeps focus on a
  visible control; opening a source from the second page and pressing `Back
  to sources` shows both pages; a failed continuation keeps the loaded rows
  and offers a retry. The check fails before the change.
- Today a failed read of a later page replaces the list with its message
  and `Retry source read`. Not read yet: whether a record-scoped list
  (`recordId`) can exceed one page.

#### Shell panels (WS-10)

**G-32. The Security tab shows what the account's state calls for (A-10,
F-21). Visible. Done in WS-10 (§9.24); the auth owner's rules left no state
open, and the begin request and a reread of the state changed with the
tab.**

- Remediation: read the auth owner's rules first, for a local account with
  no authenticator: whether it enrols here, and whether a password change
  asks it for a code. Then the tab shows, for each authenticator state, only
  the fields the server reads in that state, and titles the authenticator
  section by what it does in that state. If the rules leave a state open,
  that is put to the maintainer before anything is built.
- Area: implementation, tests; specification only if the rules are silent.
- Rationale: an account with no authenticator is shown `TOTP replacement`
  and asked twice for a code it cannot have.
- Long-term benefit: the tab's fields follow one table of states, which a
  new state extends.
- Compatibility and migration: an account without an authenticator sees
  fewer fields. Enrolled accounts see what they see now.
- Risk if left: the first screen a new member opens to secure an account
  asks for something they do not have.
- Passes when: a unit test per authenticator state lists the fields shown,
  and each is one the server reads in that state; the state named
  `not_enrolled` shows no field that account cannot fill.

**G-33. A panel's frame is one part (A-9, A-10, F-17). Structure, then
visible. Done in WS-10 (§9.24); three cards, not two, and the dialog's close
is named `Close account settings`.**

- Remediation: the Controls drawer and the Account settings dialog take
  their title and their close control from one header part, the named icon
  button the drawer has. Design is read first for a rule on a dialog's close
  control; if it names the text button, the drawer changes instead. The two
  cards of F-17 keep the card's padding, and the cell padding token stays
  with cells.
- Area: implementation, tests.
- Rationale: two panels of one shell close in two ways, and two cards are
  padded as if they were grid cells.
- Long-term benefit: a third panel gets its header by using the part, and
  density changes type in a card without removing its padding.
- Compatibility and migration: one close control changes its look and keeps
  its name. Two cards gain padding in every density. Their goldens change.
- Risk if left: A-9 stays, and each new panel picks a close control.
- Passes when: both close controls are the same component with the same
  accessible name pattern; the lifecycle card's text is the card's padding
  from its border in compact, default and comfortable.

#### Member preference object (WS-P)

**G-28. Every current member has a home-surface object (A-5, F-16). Server,
Core and stored rows. Done in WS-P (§9.25); the maintainer authorized the
data migration with "Start WS-P" on 2026-12-25, and it is migration 60.**

- Remediation, as recommended in D-11: creating a membership creates that
  member's preference object with no home surface, in the same transaction,
  as creating an incident does for its creator. A one-time backfill gives
  one to every membership that has none. The read then finds an object for
  every member, and 404 `incident_not_found` is left to an account that is
  not a member. The client's panel does not change.
- Area: specification (Core 01: the membership-create steps and one
  sentence on the read; unit OS-8), implementation (the incidents and
  workbook modules of the server, one data migration), tests. It is backend
  work under `internal/AGENTS.md`.
- Rationale: the creator and a later member are in one state, no home
  surface set, and get two answers: an object holding null, or "incident
  not found". The client cannot tell an unset preference from a lost
  incident, so it shows a failure and rechecks access.
- Long-term benefit: unset has one representation, the client needs no
  special case, and the browser console stays clean for G-22's gate.
- Compatibility and migration: rows are inserted for existing memberships.
  No column, route, wire shape or error code changes. The migration needs
  the maintainer's authorization when the slice starts. Removing a
  membership leaves the object (Core 01 REQ-01-136, and no server statement
  deletes it), so a member who is added again already has one: the insert
  skips an existing object, and the object outlives a removed membership.
  Recommended for the inserted rows' two timestamps: the migration's commit
  time, since the object did not exist before it.
- Risk if left: every member but the creator sees `Unavailable` for a
  preference they never set, each time Controls opens, with a console error
  that G-22's gate would have to list as expected.
- Passes when: a server test adds a member and reads that member's object
  with `home_sheet_ref=null`; the same holds on a database migrated from one
  that had a member and no object; an outsider's read still answers 404; a
  browser row opens Controls as a member who is not the creator and sees no
  failed request and no `Unavailable`.

### 9.4 Decisions for the maintainer

Each has a recommendation. A decision that changes Design is written as a
proposed block first and enters Design only on approval of that item, with
its record in Appendix J.

| ID | Question | Recommendation | If declined |
| --- | --- | --- | --- |
| D-1 | Which save state does the strip show on a workspace that saves on its own (G-7)? | One label for everything unsaved: the worse of the workbook's state and the workspace's. The Report builder's header loses its copy, which changes the sentence of Design §13.2 that requires it there. | R-5 is closed as designed: two labels, two stores. G-7 is dropped. |
| D-2 | Does Design §10.7 get a consumer (G-8)? | Yes. The strip runs the clock for a workspace's confirmations. Design needs no change: §10.7 already binds them. Since OS-10 the hook is absent from the tree until G-8 restores it with its consumer (§9.15). | §10.7 is withdrawn from Design and `useTransientMessageController` is deleted under G-1. G-8 keeps its typed items without the clock. |
| D-3 | Does the paging rule of Design §8.3A cover every paged list (G-10)? | Yes: paging and a page position are drawn only when there is another page. | The shared control is still built; it always draws, and N-2 is closed as designed. |
| D-4 | Does a grid that never edits draw a read-only label over its rows (G-12)? | No. The hint is the grid's accessible description. Design §12.8 says which grids draw the label. | N-3 stays; G-13 still declares the frame once. |
| D-5 | What is the least content of Network Analysis in the compact band (G-14)? | A header and three rows; the query form closes to one line below the height that leaves less. One sentence in Design §13.1. | The alternative is a floor with a scrolling workspace: two nested scroll areas, and no Design change. |
| D-6 | Are ribbon tools tabs or toggle buttons (G-20)? | Toggle buttons with a pressed state; one row in Design §12.2. This answers the remediation's open question. | The tools stay tabs, and G-20 only gives `Dim` and `Row height` the ribbon's type. |
| D-7 | Wording: are proposed strings for administration accepted as a set, and does "confirmed" leave interface text (G-23, G-24)? | Yes to both, by the procedure of step I-1: the list is proposed in §9.9 and applied when accepted. | G-24 is dropped and Design §12.8 should stop naming the word. |
| D-8 | Do the export, selector and timestamp checks join `make lint CHECK=frontend` (G-5, G-11)? | Yes. It is tooling work under `tools/AGENTS.md`. Since WS-1: the export check is not a lint. It is a pass of the existing dead-code profile, which the harness specification keeps in `make ci` (unit OS-10). The selector and timestamp checks are unchanged. | The removals are a one-time cleaning and the scans are rerun by hand at the next iteration. |
| D-9 | May inspector notices sit in the notice host, outside the field rows (G-26)? | Yes; Design §12.7 defines the region. The accepted value of an unsaved change stays in its row (Core 04 AC-571). | W-3 stays as the remediation left it. |
| D-10 | Does the grid's notice satisfy Design §8.2's stale marker, so the per-row route can go (G-2)? | Yes. The "Leave it" of 2026-12-23 made the notice the cue; §8.2 names it as the block's marker in one sentence. | The port stays, unused, and G-2 is dropped. |
| D-11 | What does a member who never set a home surface get from the read (G-28)? | The object, holding no home surface, because creating a membership creates it. Core 01 gains the step and one sentence on the read (unit OS-8); the server gains the insert and one data migration. | The client presents a 404 on this read as unset once access is confirmed. The code stays wrong on the wire, and G-22 lists the console error as expected. |
| D-12 | What does a file submission do when no file is chosen (G-34)? | The command stays enabled; pressing it shows the message at the chooser and puts focus there. Design §12.8 already lets a message follow a submit, and a disabled command gives a keyboard user no reason unless one is written beside it. One sentence in Design §12.5 (unit OS-9). | The command is disabled until a file is chosen, with a reason under Design §12.4's rule. The part is built either way. |
| D-13 | How does Committed sources go past its first 50 sources (G-36)? | It appends: `Load more sources` adds the next page under the rows shown, and the list is kept while a source is open. No earlier cursor is kept, and Design §12.8 already leaves appending lists out of the paging rule. | It pages with the shared paging part: `Previous`, a page position and `Next`, with the earlier cursors and the page a source was opened from kept in the panel. This is a ninth list of earlier cursors (F-25). |

**Accepted.** On 2026-12-24 the maintainer answered "Accept all": D-1 to D-10
stand as recommended. The acceptance settles the direction. It does not adopt
Design text: each unit of §9.10 is adopted on its own approval. D-1 and D-9
are open again in practice: their units could not be adopted as drafted
(§9.10). On 2026-12-24 the maintainer answered "Draft both" to the paths
recommended at the hold, so each has a second draft there. For D-1 the
second draft keeps two labels and names the deck's, where the accepted
recommendation was one label; the "If declined" cell of its row no longer
applies. For D-9 it adds no region, where the accepted recommendation
defined one. Both second drafts were approved on 2026-12-24 ("Adopt both"),
which settles D-1 as two labels with the deck's named, and D-9 as no new
region.

D-11 and D-12 were added on 2026-12-24 with the walk's findings (§9.12).
The maintainer accepted both as recommended the same day ("Accept both").
Their units, OS-8 and OS-9, were adopted the same day on "Adopt both"
(§9.10). G-28's data migration was authorized on 2026-12-25 with "Start
WS-P" and is spent in migration 60 (§9.25); G-34 waits for nothing.

D-13 was added on 2026-12-25 with G-36 (§9.21). The maintainer accepted the
recommendation the same day ("Load more"). It changes no specification, so
G-36 waits for nothing but its place in the order.

A-4 is not asked again: §9.7.

### 9.5 Workstreams

| ID | Content | Depends on | Main risk | Exit criteria |
| --- | --- | --- | --- | --- |
| WS-0 Baseline | Rerun the scans of §9.1 at the starting commit. Walk the areas of §6 once in a seeded review at interface v5 and record what it finds in §2 to §5. Run the owner slices of the three surfaces and the visual suite. Write a failing or pinning check for each gap that has none. | Nothing. | The walk finds more than the iteration holds. New findings are recorded; they join the iteration only by a decision. | §9.9 holds the baseline; every gap has a check or a stated reason for none. |
| WS-S Specification | Units OS-1 to OS-7 of §9.10, for D-1, D-3 to D-6, D-9 and D-10. All are adopted on 2026-12-24: five in Design 0.12.0, and OS-1 and OS-6 as second drafts in 0.13.0. Two more units followed the acceptance of D-11 and D-12 and are adopted too: OS-8 in Core 01 and Core 04 for D-11, and OS-9 in Design §12.5 for D-12, with Design 0.14.0. | The decisions and the approvals, all given 2026-12-24. | A sentence that restates another. Sweep Design and the guides for restatements first. | Each approved block is adopted with its Appendix J record; `make lint-markdown` passes. |
| WS-1 Dead code | G-1 to G-5. | WS-0; D-2 for the hook, D-8 for the guard, D-10 for the port. | Deleting what something reaches at run time. The type lint, the owner slices and the four suites answer it. | The scans report nothing; the guard fails on its seeded cases. |
| WS-2 Status and messages | G-6 to G-9. | OS-1 for G-7. G-6, G-8 and G-9 need no unit; G-6 goes first. | Live regions change what is announced. The accessibility suite is in every run. | The four gaps pass; the strip's contract is typed and has no markup. |
| WS-3 Lists | G-10, G-11, G-30. | WS-S for D-3. | Focus when a paging control disappears. | The three gaps pass on every paged list of the three areas. |
| WS-4 Grids | G-12 to G-16, G-29. | WS-S for D-4 and D-5; G-2 before G-12, since both change the adapter. | The adapter serves every grid. All four suites run. | The six gaps pass; no workbook golden changes except by G-16's names. |
| WS-5 Fields and tables | G-17 to G-19, G-31, G-34. | WS-1 (dead rules gone first); D-12 and OS-9 for G-34. | Wide visual differences. Each is reviewed before one refresh. | The five gaps pass; no `!important` in the three areas. |
| WS-6 Report builder | G-20 to G-22, G-27. | WS-S for D-6; G-21 after G-20; WS-P before G-22's measuring run, or A-5's message is listed as expected. | The measuring run of G-22 finds errors on other surfaces. They are recorded, not fixed here. | The four gaps pass; the expected-message list is one file. |
| WS-7 Wording | G-23, G-24. | D-7; WS-3, which removes the page sentences. | Assertions on text. They move to attributes first. | The accepted strings are applied and recorded. |
| WS-8 Workbook items | G-25, G-26, G-35, G-36. | WS-S for D-9; WS-3 for G-35, which uses its paging part; D-13 for G-36, answered 2026-12-25. | Inspector goldens. For G-35, tests that read a command by its old name, and focus code whose second purpose is not read (F-24). | The four gaps pass. |
| WS-10 Shell panels | G-32, G-33. | G-17 for the named groups of the Security tab. | The auth owner's rules leave a state open. It is put to the maintainer, not guessed. | The two gaps pass. |
| WS-P Member preference object | G-28. | D-11; OS-8 adopted; the maintainer's authorization of the data migration. | A second path creates memberships (an incident import, for one). Every path is listed before the insert is placed. | The gap passes; `internal/AGENTS.md` and the migration checks of the server are followed. |
| WS-9 Validation and handoff | Affected rows by row, the rows `make check` does not hold, then one `make check`. Source guides of every changed directory. The handoff record of the framework's §9. | All. | A stale golden that passes within tolerance. Compare refreshed surfaces strictly. | `make check` passes; §9.9 is complete; the scans and the guard report nothing. |

Order: WS-0, WS-S, WS-1, WS-2, WS-3, WS-4, WS-5, WS-10, WS-P, WS-6, WS-7,
WS-8, WS-9. WS-10 and WS-P were added on 2026-12-24 and keep their names out
of the numbered order: WS-10 goes before WS-7, which words the Security tab,
and WS-P before WS-6, whose gate would see A-5's console error.
G-6 can start as soon as WS-0 has its failing check, since it repairs a
committed defect.

### 9.6 Execution rules

- One workstream at a time, and one commit for each when the maintainer asks,
  so each can be reverted alone. The remediation's single commit could not be.
- A failing check comes before each change, and a new check is proved by
  switching its change off.
- Removal and structure gaps change no golden. A golden that differs under
  one is a finding, not a refresh.
- Visible gaps refresh goldens once per workstream, after every difference
  is reviewed, with the goldens copied first.
- Smallest checks first: the owner slice, then the affected rows. A suite
  runs only for a stated reason. No source edit while a run is active.
- A decision-gated gap does not start without its decision. Design changes
  only on approval of the single item.
- Many-file edits use the TypeScript parser. Generated files change only
  through `make generate`.
- A defect found outside the slice is recorded in this tracker and put to the
  maintainer; it is not fixed in passing.
- The review skill is used for the walk of WS-0 and never as a gate.

### 9.7 Considered and not planned

| Item | Why not |
| --- | --- |
| A-4, destructive commands that read as links | The maintainer's "Follow Design" of 2026-12-23 chose this rest paint for destructive buttons. It is not asked again. |
| Inputs, selects and text areas on the control layer | No finding names their paint. The three surfaces hold 82 of them and the workbook 100; G-17 gives them a frame and a label first. A later iteration can take them. The file chooser is the exception since the walk: G-34. |
| Converting the shell's 668 inline style objects to rules | Only the five that change with the band cause a defect pattern (G-19). The remediation ruled the rest out of scope and nothing found here changes that. |
| Splitting the largest files | Eight production files of these surfaces exceed 1,400 lines (`SlideEditor.tsx` 1,655, `OpenDeck.tsx` 1,605, `NetworkAnalysisWorkspace.tsx` 1,602, `SavedGraphController.ts` 1,585, `deploymentUsersModel.ts` 1,555, `NetworkFlowImportController.ts` 1,458, `App.tsx` 1,448, `deckEdits.ts` 1,436). No finding traces to their size. |
| The 57 names exported only for tests | They are seams the tests use. Removing them means rewriting those tests through public behavior. G-5 lists them with reasons instead. **Since WS-1 (§9.13):** a name its own module uses and a test imports needs no list; the proposal of §9.13 lists only names that no production code uses at all. |
| The 8 suppressed effect-dependency checks | Each states its reason (a retry or a repeat that must rerun the effect). |
| The workbook's own confirmations under Design §10.7 | G-8 gives the rule its first consumer on three surfaces. The workbook's messages are a separate inventory. |
| The remediation's open items outside these surfaces | The disabled ink, the `Owner` label, and which cell takes focus when an inspector opened from another row's menu closes stay in its §8.3. |
| The Timeline draft registry's inspector branches for scalar fields | A dead-code candidate in the workbook, recorded in the remediation's §2.16. It needs a trace of its own and is not on these surfaces. |
| The same-field conflict navigator, Find, the builder's step tools and the time-bucket commands | Each has `Previous` and `Next`, and each steps through single items: conflicts, matches, steps, buckets. None is a list read in pages, so Design §12.8 does not cover them and G-35 leaves them. The conflict navigator already draws nothing for a single conflict; it disables its commands natively, which is the focus hazard of F-24 and was not run. |
| One model for the earlier cursors of a paged read (F-25) | Eight owners keep their own list. Each is tied to its owner's admission and failure rules, and Core states bounds for two. It needs a trace of all eight before a plan, and no finding of the walk comes from it. G-36 as recommended adds no ninth. |

### 9.8 Framework criteria

| Criterion | How the plan meets it |
| --- | --- |
| RF-AC-001 | One seam: shared presentation as these three surfaces use it (§9, Target). G-28 is outside it: a second seam in the server, added with the walk's findings on the maintainer's "Add them all". It is its own workstream, WS-P, and can leave the iteration without touching another gap. G-35 and G-36, added on "Add them" of 2026-12-25, stay on the seam and extend it to the workbook and Imports: the paging part of G-10 gets its remaining users. |
| RF-AC-002 | §9.1 lists the files read and says the rest were scanned only. WS-0 rereads before each slice. |
| RF-AC-003 | No wire shape, route or generated contract changes. Stored state changes in G-28 alone, which inserts rows. What else can drift is interface text, accessible names, test IDs, goldens, and sentences of Design and, for G-28, Core 01; each gap names which. |
| RF-AC-004 | Each gap is marked removal, structure or visible. |
| RF-AC-005 | WS-0 writes the missing checks. G-1 moves the hook's two cases to the owners' tests before deleting it. |
| RF-AC-006 | §9.5 gives each workstream its dependencies, risk and exit criteria; §9.6 gives the checkpoint order. |
| RF-AC-007 | Shared parts go to `apps/web/src/shared` and the control layer in `packages/ui-contracts`, which the three surfaces already import. `make lint CHECK=frontend-boundary` runs in every slice. |
| RF-AC-008 | §9.6. |
| RF-AC-009 | Nothing here refers to a delivery phase. |
| RF-AC-010 | §9.9 is the record; the scans and G-5's guard let a later session recheck the baseline without rereading the surfaces. |

### 9.9 Execution record

| Date | Step | Result |
| --- | --- | --- |
| 2026-12-24 | Plan written on the maintainer's request for the next refactoring iteration. | §9.1 to §9.8. No code changed; nothing run but the scans and `make lint-markdown`. F-1 is a defect in the committed fix of §7, found while reading for this plan; it is G-6 and is not fixed yet. Decisions D-1 to D-10 are open. |
| 2026-12-24 | Decisions accepted: "Accept all". | D-1 to D-10 stand as recommended (§9.4). |
| 2026-12-24 | WS-S drafts written. | Units OS-1 to OS-7 in §9.10, not adopted; Design unchanged. Reading Design for them corrected the plan in four places: D-2 needs no Design change (seven units, not eight); D-4's rule is in §12.8, not §8.2; the ribbon tools already expose `aria-pressed` (G-20); the inspector has no notice region today, and Core 04 AC-571 keeps an unsaved change's accepted value in its row (G-26). `make lint-markdown` passes. |
| 2026-12-24 | Adoption: "Adopt all seven". | OS-2, OS-3, OS-4, OS-5 and OS-7 applied; Design 0.12.0; Appendix J paragraph and ledger row. OS-1 and OS-6 held: the pre-adoption recheck found that OS-1 contradicts Core 03 REQ-03-089 and OS-6 contradicts Design §7.3 (§9.10). G-7 and G-26 wait on the maintainer's choice of a path. |
| 2026-12-24 | Second drafts: "Draft both". | OS-1 and OS-6 drafted again in §9.10, not adopted; Design unchanged. OS-1 names the deck's label in the header and leaves the strip to the workbook. OS-6 adds no region: the attached editor's own work has no attention entry, and an accepted change's notice at its field is one line. This differs from the path as recommended, which had the editor hold its place; reading the source showed that the entry itself is what appears above the editor. G-7 and G-26 are rewritten to match. Every passage each draft touches was read whole before it was written (listed in each unit). Nothing was run. |
| 2026-12-24 | Adoption of the second drafts: "Adopt both". | OS-1 and OS-6 applied to Design by quoted text, each found exactly once in a fresh read; Design 0.13.0. Appendix J has the paragraph and the ledger row "Other surfaces OS-1 and OS-6, second drafts". Two earlier ledger rows name it: the Report builder's first adoption, whose scope holds the save-state sentence of §13.2, and the row of the five units. WS-S is complete. No code changed, and the client meets neither unit yet: G-7 and G-26 carry the work. `make lint-markdown` passes. |
| 2026-12-24 | WS-0 baseline: "Start the baseline". | §9.11. Scans rerun; 433 rows pass in 15 runs; a second seeded walk covered most of §6 and added N-8 to N-12, R-6, R-7 and A-5 to A-13, which belong to no gap until the maintainer decides. Corrected: 18 selector names on no element (was 20) and 41 unread test IDs (was 15). Measured for G-14 and confirmed for G-6. A-3 determined. No check was added to the repository: §9.11 gives each gap its check of today, its baseline value and where its first failing check goes. No code changed. |
| 2026-12-24 | The walk's findings joined: "Add them all". | §9.12. Each finding was traced in source first, which withdrew R-7 and added F-15 to F-21. Fifteen joined: G-6, G-10, G-11, G-14, G-15, G-17, G-23 and G-25 are extended, and G-27 to G-34 are new, in the workstreams they fit and two new ones, WS-10 and WS-P. D-11 and D-12 are open. The plan now has 34 gaps. No code changed. |
| 2026-12-24 | D-11 and D-12: "Accept both". | Both accepted as recommended. Units OS-8 (Core 01 REQ-01-132 and REQ-01-150, Core 04 AC-178) and OS-9 (Design §12.5) drafted in §9.10 after every passage each touches was read; neither is adopted, and Core and Design are unchanged. Reading for them settled two points of the plan: removing a membership leaves the preference object, so G-28 creates one only when the member has none; and three of the six file inputs send a chosen file while three act on the choice, so G-34's part serves three forms. `make lint-markdown` passes with the spec-trace counts unchanged. |
| 2026-12-24 | Adoption of OS-8 and OS-9: "Adopt both". | OS-8 applied to Core 01 REQ-01-132 and REQ-01-150 and to Core 04 AC-178, and OS-9 to Design §12.5, by quoted text, each found exactly once in a fresh read; Design 0.14.0. Appendix J has the paragraph and the ledger row "Other surfaces OS-8 and OS-9". No earlier ledger row held a changed line. The ledger row of OS-1 and OS-6 now says which "Adopt both" paragraph of that day is its record. `make lint-markdown` passes with the spec-trace counts unchanged. |
| 2026-12-24 | WS-1, removals: "Start WS-1". | §9.13. G-1, G-2 and G-4 done; G-3 done for 18 names on no element and 17 unread IDs; 24 unread IDs on commands and inputs are open. F-8 was wrong: Fallow already blocks unused exports, with tests counted as users, and only in `make ci`. That gate was failing on the committed tree with three exported types the remediation left; they are unexported and it passes. G-5 is not built and is proposed anew. All checks pass: lints, source checks, 583 rows in six owner slices and the four browser suites (641 rows), with no golden changed. |
| 2026-12-24 | WS-1, test-only names: "Remove all 25". | §9.14. The 25 names and the 25 declarations only they held up are deleted from 15 production files: 44 declarations and 6 re-exports. 17 test files changed: 7 tests deleted, 7 retitled, the rest now import from the owner or call the function production calls. A redundant second sort limit was removed. The guard is not built: TH-HARNESS-REQ-070 requires its own revision before new blocking enforcement, so it is drafted as unit OS-10. Two parts of the proposal of §9.13 are withdrawn against adopted text: joining `make check`, and an exception list. All checks pass: lints, source checks, the dead-code gate, 530 unit rows, and two mutation runs. |
| 2026-12-24 | WS-1, the guard: "Adopt and build". | §9.15. OS-10 adopted in the harness specification with its Appendix J record. The owner schema gained `production_web_surface`, then the tool gained a fifth report in production mode and its policy, with seeded cases in the tool's tests. On the tree the pass reported 11 findings: three fixture modules without the test-support name, renamed, and `useTransientMessageController`, deleted with its test until G-8 restores it. All checks pass: format, four lints, generate, three source checks, the gate on the final files, the tool's assurance row and 166 unit rows; four seeded faults each fail two of the tool's tests. |
| 2026-12-24 | The hook: "Keep it deleted". | The maintainer confirmed §9.15's handling of `useTransientMessageController`: it stays deleted until G-8 restores it from commit `41199e16f` with its consumer. The alternative was to restore it now and leave the dead-code gate failing until G-8. No file other than this tracker changed. |
| 2026-12-24 | WS-1, the 24 IDs and the check's design: "yes, finish the 24 IDs of G-3 next and then design the selector check". | §9.16. 9 IDs deleted because a test already drove the control by name; 14 controls no test drove now have a check that reads them; `saved-graph-reload` stays because production looks it up and no test reads it. Three more IDs of the promoted-field form went with their map, and seven locators moved to labels. The selector check is designed as a typed pass in the frontend boundary lint and is not built. Its prototype reports 29 names and 16 functions across the client, 10 and 9 of them on these surfaces. |
| 2026-12-24 | WS-1, the selector check: "Build it". | §9.17. The pass is built into `make lint CHECK=frontend-boundary` with a policy block, a shape check and six seeded tests. It reported 7 production reads of the test attribute, 32 names and 23 test-ID functions: the reads are replaced by refs, shell landmarks and Report builder focus keys; 26 names and 18 functions are deleted; 6 names and 3 functions have a new check; 2 functions were reported in error, because tests matched them by raw pattern, and are restored with contract patterns that 46 test sites now use. Five defects of mine surfaced on the first harness pass and are repaired. Lints, the dead-code gate, the unit slices, the four browser suites and the Network Analysis rows pass; no golden changed. WS-1's five gaps are done. Nothing is committed. |
| 2026-12-24 | WS-2: "Start WS-2". | §9.18. G-6 to G-9 built: the filter editor is placed from its summary in a workspace body that ends at the strip; the Report builder's header reads `Deck Saved`; `statusStrip` takes typed items through `shared/WorkspaceStatusLine.tsx`, which runs the confirmation clock with the restored `useTransientMessageController`; the incident directory's result has one live region. Two `make check` rows broken by earlier work are repaired: a workbook save-state unit row, failing since the pushed `41199e16f`, and the protocol bundle row, failing since §9.14. 10 goldens refreshed after review. `make check` passes with 2,085 rows; four browser suites and 45 `ci`-only rows pass. Nothing committed. The generated `network-flow-descriptor.ts` has no production reader and is put to the maintainer. |
| 2026-12-24 | The descriptor: "Remove it". | §9.19. The generator no longer writes `network-flow-descriptor.ts` and deletes it as an obsolete output; the entry point, its contract, the import boundary policy, the product-generation list, the compile check and two tests no longer name it; the bundle check lists it as a removed module. Lints, three source checks, the dead-code gate and 772 affected `check` rows pass. Nothing committed. |
| 2026-12-24 | WS-3: "Start WS-3". | §9.20. G-10, G-11 and G-30 built: `shared/ListPaging.tsx` draws the paging of seven sites in the three areas and of Commands, only while a result has another page, and moves focus to the list when a focused paging command goes away; list timestamps go through `ListTimestamp`, inspected ones through the new `RecordTimestamp`, and `make lint CHECK=frontend-boundary` fails on a stored timestamp rendered as text; `shared/countNoun.ts` has 31 uses. Four defects of the work itself were found by the checks and repaired. 40 goldens refreshed after review; the visual suite passed twice. Lints, three source checks, the dead-code gate, the suites and the 76 remaining `ci` rows pass. F-22 and F-23 recorded, not fixed. Nothing committed. |
| 2026-12-25 | The pagers outside WS-3 joined: "Add them". | §9.21. Each of the nine sites was read in source first. F-22 is corrected to seven lists, since the conflict navigator is not a list read in pages; F-23 is corrected, since `Back to sources` returns to the first page; F-24 and F-25 are new. G-35 and G-36 are added to WS-8, and D-13 is put to the maintainer. No code changed; nothing was run but read-only searches and `make lint-markdown`. |
| 2026-12-25 | D-13: "Load more". | The maintainer accepted the recommendation: Committed sources appends with `Load more sources` and keeps the loaded rows while a source is open. G-36 is settled in that form and not started. Only this tracker changed. |
| 2026-12-25 | WS-4: "Start WS-4". | §9.22. G-12 to G-16 and G-29 built: an extension grid declares a read-only description and no interaction mode, so the adapter draws no state over its rows; `NetworkFlowGridFrame` declares the four grids and their `Row` gutter once; the workspace body is a subgrid whose query band collapses to one row with a `Query controls` command below 1024 px of width or 720 px of height, and the adapter's 176 px grid floor is removed; the header's import command is secondary; `workbookCellEditorName` names editors and new-row controls; Saved graphs has the workspace's margin and one-line entries. The visual review found and repaired two defects of the work (the seeded panel's rows, a cut lone edge entry); two older tests were updated to the new behaviour. 10 goldens refreshed after review; the visual suite passed twice. Lints, two source checks, the dead-code gate, three suites, 609 affected `check` rows and 47 `ci`-only rows pass. F-26 is recorded and not planned. Nothing committed. |
| 2026-12-25 | WS-5: "Start WS-5". | §9.23. G-17 to G-19, G-31 and G-34 built: the control layer has a field group, a field label and a file chooser; the 26 field sets of the three areas are `FieldGroup`s and the Security tab's three forms are named; `shared/dataTable.ts` presents the six hand-built tables and four sets of style constants are deleted; five band layouts moved into rules and no `!important` is left in the three areas; the save-graph dialog judges a name after typing or a submit, and a review notice no longer marks the table dialog's field; `shared/FileSubmission.tsx` serves Incident import, Reference packs and the Import assistant, whose commands stay available with no file. The visual review found and repaired two faults of the shared table rules (a line under every stacked cell, a bold row header). 44 goldens refreshed after review; the visual suite passed twice. Lints, three source checks, the dead-code gate, three suites, 727 affected `check` rows and 59 other `ci`-only rows pass. F-27 to F-30 are recorded and not planned. Nothing committed. |
| 2026-12-25 | WS-10: "Start ws10". | §9.24. G-32 and G-33 built. Core 01 REQ-01-524 and REQ-01-525 settle what each authenticator state asks for, so nothing was put to the maintainer: `credentialFormsFor` is the one table of states, the session begin sends proofs only for an active factor, and the tab rereads the state after its own enrollment. `shared/PanelHeader.tsx` is the header of the Controls drawer and the Account settings dialog, whose close is now the icon button named `Close account settings`; the lifecycle, preferences and member cards keep `--ct-spacing-md` in every density. Four seeded faults each fail a unit check. 666 affected `check` rows, 53 `ci`-only rows by owner, and the stateful and functional suites pass; the accessibility suite passes but for one inspector row that passed alone (F-35). 38 goldens in four rows were reviewed and refreshed once, and two visual passes hold 56 rows each. F-31 to F-36 are recorded and not planned. `make check` and `make ci` were not run. |
| 2026-12-25 | WS-P: "Start WS-P", which also authorizes the data migration. | §9.25. G-28 built. Three paths create a membership (incident creation, incident-bundle import, the membership route); all now call `createMemberTx`, which inserts the membership and has Workbook's port ensure the member's object. The duplicate bootstrap membership insert is deleted, the port is split into the incident-wide and the member's write, and `EnsureUserWorkbookPreferences` leaves an earlier object unchanged. Migration 60 (owner `workbook`) inserts an object for each membership without one; its Down changes nothing. Eight checks failed before the change and pass after; three seeded faults each fail one. The backend-boundary lint moved the function into `application.go`. 1,065 affected `check` rows, 150 `ci`-only rows by owner and the stateful, accessibility, functional and visual suites pass; no golden changed. F-37 to F-39 are recorded and not planned. `make check` and `make ci` were not run, and no live database was migrated. |
| 2026-12-25 | WS-6: "Start ws 6". | §9.26. G-20 to G-22 and G-27 built. The control layer gained `button.selected` and four kinds of picture part; the builder's seven native buttons use the shared `PicturePart`, and their lint suppressions are gone. `Presenting` hears its keys on the document. A measuring run over 641 browser rows found no console error from a script: only Chromium's record of failed requests, one test's content-policy refusals and one workbook page error (F-40). R-4 was reproduced and is the review tool's own (F-41). The runtime-error gate is a fixture option with one list of expected messages, set by 44 spec files. Nine seeded faults each fail their checks. Nine Report builder goldens refreshed after review; of three visual passes after it, two pass and one failed on F-30, whose probable cause is now recorded. Findings F-40 to F-44 recorded. |
| 2026-12-25 | WS-7: "Start WS-7". | §9.27. The strings are proposed and not applied, as D-7 has it. A parser scan of the three areas corrected G-24 to 50 strings, found 21 more that say `uncertain` for the same state, and found that the panels G-23 names hold the quoted terms in about 70 strings beyond the ones quoted. The proposal is a vocabulary of fourteen rules and 173 rows; after it no interface string of the three areas holds one of Design §12.8's four terms. F-45 (136 strings of the wider vocabulary) and F-46 (the workbook's own 43) are recorded. No product file changed. |
| 2026-12-25 | Open questions gathered: "Start a sub agent to gether all of the open and deferred questions for all of the work so far." | A delegated reader read this tracker and the workbook tracker whole, from snapshots taken before §9.27, and listed what no later passage closes: 17 decisions waiting on the maintainer (three of them the reader's inference), 14 deferred items, 27 findings not planned, 35 unverified or uncovered claims and 3 it could not settle. The list is a scratch file outside the repository and is not a record; each item's record is the section it cites. Checked against the repository afterwards: `main` is pushed at `41199e16f`, which the workbook tracker did not say and now does; this file's opening narrative stopped at WS-10 and now runs to WS-7; `contracts/design/` is unchanged in the tree, so no step has compared the typed projection with units OS-1 to OS-9; the drawer's `Incident shell` line is accent yellow, and §9.27 proposes its removal; G-15's secondary header command leaves the empty state's own import entry as the primary action Design §13.1 names. |
| 2026-12-25 | WS-7: "Add the wider set". | §9.27, "The wider set". The 136 strings of F-45 were read at their sites: 133 are worded in 131 rows with three strings and one label of the indicator link dialog, and three stay as they are. The vocabulary gained nine rows; eight resend commands become `Send again`. Three rows of the first set changed to name a renamed command. Two of the 136 are thrown inside the client and never shown. The same word list matches 311 strings outside the three areas, 303 of them in the workbook (F-46). Nothing is applied; `make lint-markdown` passed. |
| 2026-12-25 | WS-7: "Accept the strings". | §9.28. The 304 rows are applied: 251 strings by a parser script, the rest by hand, with ten facts readable as attributes. A rule in `make lint CHECK=frontend-boundary` fails interface text of the three areas and `shared` that holds one of Design §12.8's four terms. Tests on old wording failed in three rounds (6 and 6 unit rows, 14 browser rows) and were repaired. The visual review of 81 captures found one accepted row half applied, which was fixed, and findings F-47 to F-50. The refresh replaced exactly the 81; two visual passes after it passed. 33 strings outside the accepted sets are proposed and not applied. No `make check` or `make ci`. |
| 2026-12-25 | WS-7: "Apply the 33". | §9.29. The 33 further rows are applied: 30 strings by the parser script and four structural rows by hand, with three facts readable as attributes and seven capture rules removed. Three unit checks failed first. An accessibility step of §9.28 that passed by timing is repaired and passes five runs under load. The functional suite failed one row, the delete-notice test of WS-2 (F-51), which passed alone. The visual review of 26 captures found nothing unintended; the refresh replaced exactly the 26 and two passes after it passed. F-51 to F-53 are recorded. No `make check` or `make ci`. |
| 2026-12-25 | F-51: "Fix the test". | §9.30. A unit check and a forced-order browser probe both failed first and showed the cause: the confirmation clock applied a hold one render after the event. The clock is now one object that applies each hold where it is set, with no state for holds. The test is unchanged. The unit row, 213 affected rows, the 22 Network Analysis browser rows and ten repeated runs of the delete row under load pass. No `make check` or `make ci`. |
| 2026-12-26 | WS-8: "Start WS-8". | §9.31. The four gaps are built: Committed sources appends, `More views` and the account menu take the room they have and mark a cut edge, an attached inspector editor adds no attention entry and its saved notice is one line, and the workbook's seven paged lists use `ListPaging`. 23 seeded faults each fail a check. The suites found three things, all repaired: a focus regression of G-36, a test that read an old sentence, and `First candidates` drawn on a one-page result. 15 goldens are refreshed after review. The stateful and functional suites, 304 affected rows, 41 rows only `ci` runs, the accessibility suite and two visual passes pass. Six findings, F-54 to F-59. No `make check` or `make ci`. |
| 2026-12-26 | WS-9: "Start WS-9". | §9.32. No product file changed. The scans report no unread or unrendered selector name, no dead class rule and no legacy marker; both guards pass; `make format` and `make generate` leave the tree unchanged. Six lints, four source checks and `make migration-drift` pass. `beyond-check` passed 794 rows; the 11 reached rows outside it and outside `make check` passed by owner, and so did the assurance rows of the two static tools the iteration changed. A strict comparison of 271 fresh captures with their goldens found 11 goldens that pass while stale, 3 from this iteration (F-60) and 8 from before it (F-61); none was forced. `make check` passed: 408 units, 2,089 rows, 377 units from the exact cache. The handoff record of the framework's §9 is written. Not run: `make ci`, a seeded review session. Nothing is committed. |
| 2026-12-26 | "Commit the tree on to main". | The iteration is one commit on `main`, the commit that holds this row: 608 paths. The other session's untracked `docs/handoffs/assessments-module-refactor-tracker.md` is left out. The workstreams change the same files, so no workstream reverts alone. Only this tracker changed after the validation of §9.32, and `make lint-markdown` passes. Not pushed. |
| 2026-12-26 | "Go through them": the 18 open decisions of both efforts. | §9.33. Each was put with a recommendation, and all eighteen were answered as recommended; A10 and A13 close with no change. On the answers to A18 and A17 the 17 operation rows that only `make ci` starts ran by owner and passed, and `main` was then pushed to `origin` at `dbc05f8d8`. On A16 the typed Design projection and Design §18 were examined: no typed entry is missing, and eight rules of the units are named by no criterion. No product file changed. Nothing of the answers is drafted or built, and the next iteration is not planned. Only the two trackers changed, and `make lint-markdown` passes. |

### 9.10 Specification units (WS-S drafts)

Status, 2026-12-24: **OS-2, OS-3, OS-4, OS-5 and OS-7 are adopted and
applied in Design 0.12.0; OS-1 and OS-6 are adopted and applied as second
drafts in Design 0.13.0; OS-8 is adopted and applied in Core 01 and Core 04,
and OS-9 in Design 0.14.0.** To the first drafts the maintainer answered "Adopt
all seven".
The recheck made before applying found that OS-1 contradicts Core 03
REQ-03-089 and that OS-6 contradicts Design §7.3, so those two were not
applied and stay drafts. Both conflicts were there when the units were
drafted and the drafts missed them. The five are in Design 0.12.0, with the
Appendix J ledger row "Other surfaces OS-2 to OS-5 and OS-7" and the
2026-12-24 "Adopt all seven" paragraph of §J.1. For an adopted unit, the text
it quotes as the text to find is the text as it stood before adoption.

On the maintainer's "Draft both" of the same day, OS-1 and OS-6 were drafted
again by the paths recommended at the hold. Each second draft stands first
in its section, with what was read for it; the first draft follows it. A
The maintainer answered "Adopt both", and both are applied: Design 0.13.0,
with the Appendix J ledger row "Other surfaces OS-1 and OS-6, second drafts"
and the 2026-12-24 "Adopt both" paragraph of §J.1.

How to read a unit: a replacement gives the adopted text to find, quoted, and
the text that takes its place in a block quote. Apply by quoted text, never by
line number, and compare against a fresh read first. Design carries no dated
amendment marks, so the units have none.

Seven of the first ten decisions have a unit. D-2 needs none: Design §10.7
already binds every actionless confirmation, and only the implementation is
missing (G-8). D-7 and D-8 change no document.

OS-8 and OS-9 were drafted on 2026-12-24, on the maintainer's "Accept both"
for D-11 and D-12, and adopted the same day on "Adopt both". Each stands
after OS-7 with what was read for it.

Choices made inside the drafts. Each was open to change at adoption and was
adopted as the draft took it. The rows for OS-1 and OS-6 are those of the
second drafts:

| Unit | Point | Draft takes | Alternative |
| --- | --- | --- | --- |
| OS-1 | How the two labels are told apart | The header names its deck; the strip is unchanged | Also name the strip's label on an extension workspace. That changes §10.1 and makes the strip's text depend on the surface. |
| OS-1 | Form of the name | `Deck` before the unchanged label, as in `Deck Saved` | Sentence forms such as `Deck saved` and `Saving deck`, which use words other than Core's three labels |
| OS-1 | The deck's announcements | Unchanged: the save-state rows of §14.2 | Start them with `Deck` |
| OS-2 | Whether the saved-view popover follows the paging rule | No. Its `First` also refreshes discovery, so it keeps its own controls. | Bring it under the rule and give refresh a command of its own. |
| OS-4 | Least content of the rows view, and where opened query controls go | A header row and three rows; opened controls overlay the grid | A floor with a scrolling workspace |
| OS-5 | Name and paint of a labelled toggle | `button.selected`, with the paint of `icon_button.selected` | A selected state per button tone |
| OS-6 | How a typed character stops moving the editor | The attached editor's own work has no attention entry | Keep the entry and have the focused editor hold its place. That changes the reading-position rule adopted on 2026-12-20, and no scroll offsets the header's line when the body does not overflow. |
| OS-6 | Which work of the attached field is left out | All of it: the draft, the write in flight and the outcome | The draft and the write in flight only. A rejection then adds the entry above the editor at the moment its error shows. |
| OS-6 | Where detailed attention sits | Unchanged, at the start of the body | At the end of the body, so that its appearance moves no row. That changes where every kind of unfinished work is listed. |
| OS-8 | When a member's object is created | With the membership, in its transaction, when the user has none for the incident | On the member's first read, which makes a read write; or a read that answers an object that is not stored, which has no `created_at` to report. |
| OS-8 | An object left by an earlier membership | Kept unchanged, because REQ-01-136 removes only the membership | Removing a membership deletes the object too. That changes REQ-01-136 and AC-180, and a member who returns loses the home surface they set. |
| OS-8 | The `PUT`'s "if the preference object does not yet exist, the route MUST create it" | Kept, as REQ-01-151 keeps the same clause for the incident-wide object that incident creation always makes | Remove both clauses, with their part of AC-153 and the Appendix C comment. |
| OS-8 | Where the criterion's clause goes | AC-178, as AC-171 holds the creator's read; no trailer changes | AC-153, with AC-153 added to REQ-01-132's trailer; the pair count rises by one. |
| OS-9 | Which file inputs the rule binds | A form that sends a chosen file. A command that opens the chooser and acts on the choice is outside it. | Every file input. The three that act on the choice have no empty submission to rule on. |
| OS-9 | How the message reaches a screen reader | As the chooser's description, read on the focus move; no live region repeats it | A live region as well, which reads the message twice. |
| OS-9 | The chooser's paint | A secondary button with the file's name beside it | The browser's own file control, the one control on these pages the layer does not paint. |

#### OS-1. Design §13.2: the deck's save state is named (second draft)

**Adopted and applied on 2026-12-24**, on the maintainer's "Adopt both". It
was drafted the same day on "Draft both" and takes the second path of the
first draft's hold: two labels that read as two facts, and no Core change.
The first draft is kept below and is not adopted.

Decision D-1, by its second path (§9.4). Gap G-7. Depends on no other unit.
It changes a contract, so Design is 0.13.0.

In §13.2, replace "Design contract. The header band MUST show the save state
at all times with the §10.1 labels: `Syncing` while a save waits or is in
flight, including unsaved changes kept across a lost connection or a reload;
`Conflict` while a slide changed on both sides awaits the analyst's choice;
`Saved` otherwise." with:

> Design contract. The header band MUST show the deck's save state at all
> times as the word `Deck` followed by one of the §10.1 labels, in one
> accessible text: `Syncing` while a save waits or is in flight, including
> unsaved changes kept across a lost connection or a reload; `Conflict` while
> a slide changed on both sides awaits the analyst's choice; `Saved`
> otherwise. The status strip's primary save label reports workbook work
> alone under §10.1 and does not change with the deck's state.

The quoted sentence occurs once in Design, on one line. The rest of its
paragraph (both versions side by side in a conflict) is unchanged.

What was read for this draft, each passage whole:

- Core 03 REQ-03-089 to its `Verified by` line, and its criteria AC-043 and
  AC-376. It fixes "exactly these user-visible labels" for the workbook's
  compact save state and maps them to workbook mutations, the pending queue
  and same-field drafts. The draft keeps the three labels letter for letter,
  adds a word before them in the header only, and leaves the strip and its
  inputs alone.
- Design §10.1. `save_state_input_v1` holds workbook inputs only. The
  draft's last sentence restates that and adds nothing to it.
- Design §13.2. Four other sentences mention saving or the save state: the
  list of what the header band holds, "saving continues" for diagram text,
  "The canvas, slide list, and save state stay usable while an export runs",
  and "Save-state announcements use the existing save-state rows of §14.2".
  None changes.
- Design §14.2: the three save-state rows and the Report builder rows. None
  changes.
- Report Composition NLSpec §12, REQ-RC-141 and REQ-RC-142. The builder
  saves by itself, merges and keeps unsaved changes. The document names no
  save label and no header.
- Design §17 and `contracts/design/presentation.v2.json`. D-VFIX-007,
  D-VFIX-011, D-AC-026 and D-AC-030 bind the strip's label. Nothing binds the
  deck's, and the typed projection has no member for it.
- Core 04: no criterion names the deck's save label.
- Design §2.1's banned words: none in the new text.

Not checked: nothing was rendered. Whether `Deck Saved` fits beside a long
title at 768 px is for the implementation's capture.

Restatements to change with G-7, not at adoption: the
[analyst guide](../user_guides/report_builder_analyst_guide.md) ("check the
save state" in the header band; "The header shows **Saved**…") and the source
guide of `apps/web/src/reportBuilder/deck`.

**First draft, withdrawn.** Kept because the first path of its hold, amending
Core 03 REQ-03-089, would revive it. Its heading was "Design §10.1 and §13.2:
one save label on a workspace".

**Held, not adopted.** Core 03 REQ-03-089 maps the three labels to workbook
work alone: `Syncing` when "at least one workbook mutation is in flight or the
local pending queue is non-empty", and `Saved` when neither holds and no
same-field draft is unresolved. Under this unit the strip would read
`Syncing` for a deck save with no workbook mutation in flight, which that
mapping makes `Saved`. Core governs Design, so the unit cannot be adopted as
drafted. The paths:

- Amend Core 03 REQ-03-089 so a workspace owner's own saves count toward the
  label, with its criteria AC-043 and AC-376 and probably the Extensions
  NLSpec, which would have to name how a workspace reports its state. Then
  this unit stands. It is the one-label design D-1 accepted, at a cost the
  plan did not state.
- Keep two labels and make them read as two facts: the strip speaks for the
  workbook as Core defines, and the Report builder's header names its deck in
  its label. One Design sentence in §13.2 and no Core change. R-5's duplicate
  reading goes; the two stores stay separate.
- Close R-5 as designed and drop G-7.

Decision D-1. Gap G-7. Depends on no other unit.

In §10.1, after the paragraph that begins "Design contract. `Conflict` has
precedence over `Syncing`.", add:

> Design contract. An extension workspace whose owner saves outside the
> workbook mutation queue reports one of the three labels for its own work.
> While that workspace is the active `sheet_ref`, the status strip shows the
> first of `Conflict`, `Syncing` and `Saved` that the algorithm above or that
> owner returns, so the strip still shows exactly one primary label.
> Activating a `Conflict` that only the workspace returned moves focus to that
> owner's conflict; otherwise the next paragraph applies. A workspace with no
> saved work of its own reports nothing, and the algorithm alone selects the
> label.

In §13.2, replace "The header band holds the deck title, the save state,
Present, Undo, Redo and Export PDF" with:

> The header band holds the deck title, Present, Undo, Redo and Export PDF

In §13.2, replace "Design contract. The header band MUST show the save state
at all times with the §10.1 labels: `Syncing` while a save waits or is in
flight, including unsaved changes kept across a lost connection or a reload;
`Conflict` while a slide changed on both sides awaits the analyst's choice;
`Saved` otherwise." with:

> Design contract. The deck's save state MUST show at all times as the status
> strip's primary save label under §10.1: `Syncing` while a save waits or is
> in flight, including unsaved changes kept across a lost connection or a
> reload; `Conflict` while a slide changed on both sides awaits the analyst's
> choice; `Saved` otherwise. The header band shows no save label.

What the checks found:

- Corrected on 2026-12-24: the draft said here that Core 03 REQ-03-089 "says
  nothing about which store feeds" the labels. That was wrong. The check had
  read the requirement's first lines only; its mapping names workbook
  mutations, the pending queue and same-field drafts. The Report Composition
  NLSpec does not name the header.
- The rest of the §13.2 paragraph (both versions side by side in a conflict)
  is unchanged, and so are "The canvas, slide list, and save state stay
  usable while an export runs" and the §14.2 announcement rows.
- The header today also says what awaits a pick. Design does not require
  that text. G-7 moves it to the `Conflict` label's description, which §10.1
  already gives an affected count.
- Restatements to change with G-7, not at adoption: the
  [analyst guide](../user_guides/report_builder_analyst_guide.md) ("check the
  save state" in the header band; "The header shows **Saved**…") and the
  source guides of `apps/web/src/reportBuilder/deck` and `model`.

#### OS-2. Design §12.8: paging controls

Adopted and applied on 2026-12-24.

Decision D-3. Gap G-10. Depends on no other unit.

Add as the last paragraph of §12.8:

> Design contract. A list read in pages renders its Previous and Next
> commands and its page position only when the result has a previous or a
> next page. A result that fits one page shows no paging command, no page
> position and no sentence about pages. A drawn paging command with no page
> in its direction stays in place and is unavailable. When an activated
> paging command is no longer drawn, focus moves to the list. A list's other
> commands, such as Refresh, do not depend on paging. Commands follows this
> rule under §8.3A. The saved-view popover of §8.3 keeps its own controls,
> whose First also refreshes discovery. Lists that append with Load more are
> not read in pages.

What the checks found:

- No Design sentence requires a page position or a page sentence on the
  audit, membership or Network Analysis lists. `Page 1: 10 events. No further
  events on this continuation.` comes from the two audit models.
- §8.3A already states the rule for Commands and is unchanged.
- §8.3's "Tab MUST reach ordinary Previous, Next, First, Refresh and Retry
  controls" and "Page counts MUST identify the current page" stay as they
  are, because the popover is excluded.

#### OS-3. Design §12.8: a grid that never edits

Adopted and applied on 2026-12-24.

Decision D-4. Gap G-12. Depends on no other unit.

In §12.8, replace "`read_only` is a neutral, non-blocking, polite
owner-labeled state that preserves focus and co-displays through the same
physical grid state plane." with:

> `read_only` is a neutral, non-blocking, polite owner-labeled state that
> preserves focus and co-displays through the same physical grid state plane.
> It reports that editing is withheld on a surface that otherwise edits: a
> closed incident, or a role without write access. A grid on a surface that
> never edits declares neither state. It draws no interaction state on the
> plane, and its accessible description says that rows are read-only and
> names what stays available.

What the checks found:

- The first version of this plan placed the rule in §8.2. It is in §12.8,
  after the data-state table; §8.2's row `read_only_or_derived` is about a
  cell and is unchanged.
- Network Flow NF-REQ-054d makes the rows immutable and lists what the
  workspace must not expose. It requires no visible label.
- The sentences that follow ("The data state remains primary.
  `permission_denied` suppresses the read-only co-display…") are unchanged.

#### OS-4. Design §13.1: least content of the rows view

Adopted and applied on 2026-12-24, with its row count unmeasured: WS-0
measures it, and a count that cannot be met needs an amendment.

Decision D-5. Gap G-14. Depends on no other unit.

In §13.1, after the paragraph that begins "Design contract. Table, query,
graph, contributor, and indicator-link flows MUST keep surrounding controls
stable", add:

> Design contract. At every supported size the rows view MUST show its header
> row and at least three data rows at `{density.default-mode}` when the table
> has them. When the controls above the grid leave less block size than
> that, the query controls collapse to one row that names the applied query
> and offers one command to open them. Opened, they overlay the grid and take
> none of its block size; applying or closing them returns focus to that
> command.

What the checks found:

- The least supported size is 768×640 (`compactMinHeight: 640px`; capture
  profile D-VFIX-011). Design states no least content for an extension
  workspace today.
- N-5 was measured in the review at 768×640. How many rows fit there once
  the controls collapse has not been measured; WS-0 measures it before
  adoption, and the number three changes if it cannot be met.

#### OS-5. Design §12.2: toggle buttons

Adopted and applied on 2026-12-24, with one addition the draft lacked: the
Button row of §12.1, whose variant matrix is exhaustive, gains `selected`.

Decision D-6. Gap G-20. Depends on no other unit.

In the component-state table of §12.2, after the row `button.ghost`, add:

> | `button.selected` | `{colors.surface-3}` | `{colors.ink}` | `{border.hairline}` | `{components.focus-ring.border}` | Selected marker | `aria-pressed=true` | Switches the declared tool or property | `tabbable` | `{motion.duration-fast}` | 40 |

After the paragraph that begins "Design contract. Pointer states MUST be
declared once", add:

> Design contract. A control that arms a tool, or that switches a property of
> the selection on and off, is a toggle button: `button.selected` or
> `icon_button.selected` with `aria-pressed`. It MUST NOT use the tab family,
> which selects a surface or a section.

What the checks found:

- The ribbon's mark tools and `Dim` already expose `aria-pressed`. They are
  drawn with the tab family, which the control-layer conversion chose, and
  that is the open question this closes. The first version of G-20 said
  their announcement would change; it does not.
- `icon_button.selected` already names toggle instances. Labelled buttons
  had no selected row.
- The hover sentence "A selected control whose resting background is
  `{colors.surface-3}` uses `{colors.surface-4}` for both states" covers the
  new row without change.

#### OS-6. Design §12.7: an attached editor is the cue for its own work (second draft)

**Adopted and applied on 2026-12-24**, on the maintainer's "Adopt both". It
was drafted the same day on "Draft both" and takes the first path of the
first draft's hold: no new region. The first draft is kept below and is not
adopted.

One thing differs from that path as it was described. The path said "a
focused editor holds its place when content appears above it". Reading the
source for this draft showed what the content is: the editor's own entry in
`Unfinished work`. The draft removes that entry while the editor is attached,
so nothing appears above it. Holding the place is the alternative in the
table of choices above.

Decision D-9, by its first path (§9.4). Gap G-26. Depends on no other unit.
It adds a contract, so Design is 0.13.0.

In §12.7, after the sentence "No unresolved work means no attention entry.",
add:

> While a field's ordinary editor is attached, that editor presents the
> field's draft, its write in flight and the write's outcome, and the owner
> contributes no attention entry for them. The entry appears when the editor
> detaches with that work unfinished.

In §12.7, after the sentence "Notices render at their captured field, item,
region, panel or inspector destination.", add:

> A notice at its field states the outcome and offers its commands. It does
> not repeat the record or the field, which the row names, and its commands
> keep the field in their accessible names. The notice of an accepted change
> that needs no further action takes one line with its dismiss command. Where
> one line does not hold it, it wraps and is not cut.

Each quoted sentence occurs once in Design and spans a line break there, so
it is matched with white space folded.

What was read for this draft, each passage whole:

- Design §12.7: the attention paragraph, the notices paragraph, the
  saved-values and attached-editor paragraphs and the two reading-position
  paragraphs. "No unresolved work means no attention entry" runs one way: no
  sentence says that every unfinished item has an entry. "Existing owners
  contribute …" leaves what is contributed to the owner. The sentences on an
  unsaved change ("The title, the dirty cue and the accepted value appear
  once the draft differs …", "One concise explanation covers explicit
  submission and session-local retention") are untouched.
- Design §7.3: one scrolling body, and at most 128 CSS px for the persistent
  region "including any compact attention entry". The draft adds no region
  and leaves that region smaller while an editor is attached.
- Design §7.4: closing, switching or sheet navigation "MUST NOT implicitly
  … dismiss a receipt". The draft dismisses nothing; the notice keeps its
  command.
- Design §10.7: a message with a still-valid action stays until its state
  changes or the user dismisses it. The notice is not made transient.
- Design §12.5 on field feedback and reveal, and §14.2's inspector rows.
  Untouched.
- Core 03 §2.3A: the paragraphs on record-scoped attention, the attached
  ordinary editor, where an outcome is presented, and how long receipts
  last. Attention "MUST be a projection of existing owners", the shell "MUST
  NOT inspect draft stores", and "Recording a complete correlated receipt is
  independent of displaying it". None requires an entry for work in an
  attached editor, and the owner, not the shell, leaves it out.
- Core 04 AC-456 and AC-571. AC-571 proves the entry for one unfinished
  item "goes to that item's original controls without resuming, submitting
  or retrying", which a detached draft still shows. It requires the accepted
  value "beside the draft" and that "no editing control, error or required
  recovery content is truncated"; the draft cuts nothing.
- The code. `workbookInspectorOrdinaryAttention.ts` lists a draft as
  `Unsaved draft: <field>` and a write that is submitting or coordinating as
  `Saving change: <field>`, whether or not the field's editor is attached.
  An accepted, reconciled change contributes nothing. Its three callers hold
  the attached field. `WorkbookExplicitPatchRecovery.tsx` shows, for each
  entry, the record's label, the field, the outcome, a second message and a
  secondary button.
- Design §2.1's banned words: none in the new text.

Not checked: nothing was run or rendered. The sizes are W-3's. Whether a
switch to another field's editor moves it when the entry appears is read from
§12.7's reading-position paragraph. That the one-line notice fits at the
inspector's 420 px minimum is reckoned from its text, not measured.

What the draft leaves as it is: the unsaved-change block below the control,
whose content Core 04 AC-571 and §12.7 require; where detailed attention
sits; how long a notice lasts; and the reading-position rule.

**First draft, withdrawn.** Kept for the record. Its heading was "Design
§12.7: inspector notices move no row".

**Held, not adopted.** Two conflicts with adopted text, both missed in the
draft:

- Design §7.3 keeps one compact header "above one scrolling content body"
  and limits "the persistent region, including any compact attention entry"
  to 128 CSS px at 1280×720 with a 420px inspector. The notice region of this
  unit does not scroll, so it is a second persistent region, and three
  entries of the sizes W-3 measured (114 to 173 px each) exceed that limit
  several times over.
- The accepted value on one line suits a compact field. For a narrative
  field it cuts a long saved text to one line while the analyst edits it, and
  the unit did not consider that.

The paths:

- No new region. Notices stay at their fields, each on one line with its
  detail on request, and a focused editor holds its place when content
  appears above it, which extends the reading-position rule of §12.7 to an
  attached editor. Narrative fields keep their accepted value in full. This
  needs a new draft.
- Keep the region and amend §7.3 so the limit covers or excludes it.
- Leave W-3 as the remediation left it and drop G-26.

Decision D-9. Gap G-26. Depends on no other unit.

In §12.7, replace "The title, the dirty cue and the accepted value appear
once the draft differs from the accepted value, and stay until it is
submitted or discarded." with:

> The title, the dirty cue and the accepted value appear once the draft
> differs from the accepted value, and stay until it is submitted or
> discarded. The title and the dirty cue share the label's line. The accepted
> value takes one line directly below the control and is cut with an ellipsis
> when it is longer; its accessible text is complete. Rows below move by that
> one line and by nothing else.

Replace "Detailed attention stays in the body; the compact header entry only
navigates." with:

> Detailed attention stays in the body, in the notice region defined below;
> the compact header entry only navigates.

Replace "Notices render at their captured field, item, region, panel or
inspector destination." with:

> Notices render at their captured field, item, region, panel or inspector
> destination, except that a field's saved-change notice renders in the
> notice region defined below and names its field.

After that paragraph, add:

> Design contract. An inspector has one notice region at the block end of
> its body, outside the scrolling sections. It holds the detailed
> unfinished-work attention and the saved-change notices of fields. Each
> entry names its field or section and offers a command that moves focus
> there. The region shows at most three entries and then a count that opens
> the ordered summary; it never scrolls. It takes its block size from the
> scrolling area: its appearance, growth and removal MUST NOT change the
> scroll offset or move a section or field row, and when it would cover the
> focused control the body scrolls by the least amount that keeps that
> control in view.

What the checks found:

- The inspector has no notice region today. The first version of G-26
  assumed one.
- Core 04 AC-571 requires that "an unsaved change keeps the accepted value
  visible beside the draft". The draft keeps it in the row, so one line of
  movement remains when a draft first differs. Moving it to the region would
  change a Core criterion, which this plan does not do.
- The complete accepted value stays reachable: `Close editor` and `Discard
  draft` show the saved value whole.
- Core 03 §2.3A owns submission and retention and is untouched. D-AC-082
  ("one body scrolls") holds, because the region never scrolls.
- Notices of a section's own region or panel keep their place.

#### OS-7. Design §8.2: the block's stale marker

Adopted and applied on 2026-12-24.

Decision D-10. Gap G-2. Depends on no other unit.

In §8.2, replace "When it applies, the row or block MUST show a stale marker
and MUST trigger refresh through owner behavior rather than inventing a
design-local read path." with:

> When it applies, the block MUST show a stale marker and MUST trigger refresh
> through owner behavior rather than inventing a design-local read path. The
> marker is the grid's compact data state of §12.8: `refreshing` while the
> refresh runs and `stale_error` when it fails. Rows carry no stale marker of
> their own.

What the checks found:

- No Core document requires a per-row stale marker.
- §8.2's pattern sentence ("the stale marker of this section") still reads
  correctly.
- This records the maintainer's "Leave it" of 2026-12-23 in Design. With it,
  the adapter's row-state port has no purpose left.

#### OS-8. Core 01 §3.3.5.1 and §3.3.5.2, Core 04 AC-178: a member's preference object

Adopted and applied on 2026-12-24.

Decision D-11. Gap G-28. Depends on no other unit. Its three parts were
adopted together.

In Core 01 REQ-01-132, after the sentence "If no current membership exists
for the resolved `(incident_id, user_id)`, the server MUST create one, MUST
return `201 Created`, and MUST return the common success envelope with
`data` equal to the created membership resource." add:

> In the transaction that creates the membership, the server MUST create
> that user's per-user workbook-preference object with `home_sheet_ref=NULL`
> when none exists for that `(incident_id, user_id)`. An object that remains
> from an earlier membership MUST be left unchanged.

In Core 01 REQ-01-150, after the sentence "`workbook-preferences/me` MUST
expose, at minimum, `incident_id`, `user_id`, `home_sheet_ref`,
`created_at`, and `updated_at`." add:

> Every current incident membership MUST have this object for its
> `(incident_id, user_id)`; REQ-01-132, REQ-01-163 and REQ-01-609 create it
> with the membership. `GET
> /api/v1/incidents/{incident_id}/workbook-preferences/me` by a current
> incident member MUST return that object, with `home_sheet_ref=null` until
> the member sets one, and MUST NOT fail as not found.

In Core 04 AC-178, replace "creating a new membership returns `201
Created`;" with:

> creating a new membership returns `201 Created`, and when that user had no
> preference object for the incident, the new member's `GET
> /api/v1/incidents/{incident_id}/workbook-preferences/me` returns a
> resource with `home_sheet_ref=null`;

What the checks found:

- Each of the three quoted texts occurs exactly once in its document.
- Paths that create a membership, from the server's SQL: two statements.
  `CreateBootstrapIncidentMembership` serves incident creation (REQ-01-163,
  step 4 creates the creator's object) and incident import (REQ-01-609,
  item 5 creates the importer's). `CreateIncidentMembership` serves `POST
  …/memberships`, a member added again after removal included, and creates
  no object. The bootstrap manifest creates a user and no membership.
- Removal. REQ-01-136 and AC-180 remove "only that incident membership",
  and no server statement deletes a preference object except the cascade
  from its incident or user and recovery maintenance. A member added again
  therefore has an object already, which is why the new step creates one
  only when none exists.
- Replay. Under REQ-01-132a an equal request returns the committed resource
  "without recreating or loading a current membership", so it creates no
  membership and no object. The same-role `200 OK` of REQ-01-132 finds a
  membership that has its object.
- Why the read cannot answer without a stored object: REQ-01-150 requires
  `created_at` and `updated_at`, which an object made up for the response
  does not have. No Core rule lets a `GET` create one, and REQ-01-144B
  forbids the saved-view reads from repairing preferences.
- Existing memberships. The first new sentence of REQ-01-150 binds them,
  so the server change comes with a one-time insert for every membership
  that has no object. Core 02 says the profile does not standardize
  migration topology, so that insert is implementation. It changes stored
  rows and needs the maintainer's authorization when G-28 starts.
- REQ-01-150's "If the preference object does not yet exist, the route MUST
  create it" stays. REQ-01-151 has the same clause for the incident-wide
  object, which incident creation and import always make.
- Core 02 REQ-02-158 to REQ-02-160 require the schema to hold both objects
  and say nothing on when one is created. Core 03 REQ-03-030 reads the
  caller's `home_sheet_ref` "if present". Neither changes.
- The API contract already declares 200 and 404 for
  `getCurrentUserWorkbookPreferences`. 404 `incident_not_found` stays the
  answer to a caller who is not a member, so no route, wire shape or error
  code changes.
- Trailers. REQ-01-132 is verified by AC-175..AC-180, which holds AC-178,
  and AC-171 already proves the creator's read from the incident-create
  criterion. No trailer changes, so the spec-trace pair count stays.
- Appendix C's informative comment on the two `PUT` routes stays true.

Not checked: what restoring a backup taken before the one-time insert does;
the recovery and maintenance table lists that name the table. Nothing was
run. The Appendix J ledger rows were read at adoption: none holds
REQ-01-132, REQ-01-150 or AC-178 in its scope.

#### OS-9. Design §12.5: submitting a chosen file

Adopted and applied on 2026-12-24.

Decision D-12. Gap G-34. Depends on no other unit.

Add as the last paragraph of §12.5:

> Design contract. A form whose command sends a file the analyst chooses
> keeps that command available while no file is chosen. Activating it then
> sends nothing, marks the chooser invalid, shows a message at the chooser
> that names the file to choose, and moves focus to the chooser. The message
> is the chooser's accessible description, so the focus move presents it,
> and no live region repeats it. Choosing a file clears the message. Only a
> reason other than the missing file, such as a submission in flight or a
> missing permission, makes the command unavailable. The chooser is drawn as
> a secondary button of §12.2 and shows the chosen file's name beside it, or
> that no file is chosen. A command that opens the chooser and acts on the
> choice has no empty submission and is outside this rule.

What the checks found:

- The six file inputs of F-19 were read. Three forms send a chosen file,
  and each answers the empty case in its own way:

  | Form | With no file chosen, today |
  | --- | --- |
  | Incident import, `Start import` | The command is enabled. Pressing it shows "Select an incident bundle file." and marks the input invalid. From source, focus does not move and nothing is announced. |
  | Reference packs, `Import` | The command is marked unavailable until a file is chosen, and the input is `required`. No reason is written beside it. What a press shows was not run. |
  | Import assistant, `Upload and discover` | The command is disabled until a file is chosen. |

- The other three open the chooser from a layer button and act on the
  choice: `Import NetFlow CSV` on Network Analysis, the evidence `Attach
  file`, and the draft row's attach command. Their inputs are hidden and
  have no empty submission. The last sentence of the draft leaves them out.
- §12.8's "A validation message appears only after the analyst has entered
  or submitted a value in that control" holds: the message follows the
  submission.
- §12.5's "Invalid editor state MUST show field-local message and
  accessible invalid state" holds for the chooser.
- §12.4's "Disabled buttons MUST NOT submit actions" is untouched. Its rule
  on written disabled reasons binds inspector action groups, not these
  forms.
- §12.1's variant matrix gains nothing: the chooser uses the Button family's
  `secondary` variant.
- Design's Incident import paragraph says "background reads and hidden
  panels MUST NOT move focus". The draft's focus move answers the analyst's
  own activation, so that rule holds.
- §14.2 has no row for a form's validation message. The rule that
  Authentication, Account security and Users have one announcement source
  for a validation event binds those three panels; the draft follows the
  same principle and adds no row.
- No owner document rules on a submission with no file. Core 01, Core 03,
  Core 04, Design and the subsystem NLSpecs were searched. Core 04 names
  `Upload and discover` only as the moment a timing starts.
- Design §2.1's banned words: none in the new text.

Not checked: nothing was rendered. How the focus ring shows on a button
drawn over the browser's file control is for the implementation's capture.

#### OS-10. Harness NLSpec TH-HARNESS-REQ-070: a production pass of the dead-code profile

Adopted and applied on 2026-12-24, and built the same day (§9.15).

Decision D-8. Gap G-5. Depends on no other unit. The pass it describes can
be built only after `shared/useTransientMessageController.ts` has a
production consumer (G-8) or is deleted, because the policy has no
exception list.

Why a unit is needed: REQ-070 fixes the profile at four report invocations
and ends "A future expansion of changed-code scoping, runtime coverage,
blocking enforcement, or additional dynamic reachability owner families MUST
revise this NLSpec and the owner schema before implementation." A pass that
rejects code only tests reach is new blocking enforcement.

In TH-HARNESS-REQ-070, replace

> The four authored read-only report invocations (global `dead-code` JSON/SARIF, `dupes`, `health`, and bounded package-surface `dead-code` JSON) MUST start as independent concurrent children after the effective configuration is retained.

with

> The five authored read-only report invocations (global `dead-code` JSON/SARIF, `dupes`, `health`, bounded package-surface `dead-code` JSON, and bounded production-web `dead-code` JSON) MUST start as independent concurrent children after the effective configuration is retained.

In the same requirement, replace

> generated declarations are excluded from that package policy. These policies
> are projected by `blocking_web_surface` and `blocking_package_surfaces` in the
> existing reachability owner.

with

> generated declarations are excluded from that package policy. The bounded
> production-web policy MUST reject normalized `unused_files`,
> `unused_exports`, and `unused_types` findings under `apps/web/src` in a
> report that the analyzer produces in its production mode from the effective
> configuration, with a use inside the declaring file counted as a use and
> with the owner's test-support path patterns excluded from analysis. A file
> or declaration that only tests or test support reach is therefore a
> finding. Test support is named by durable path patterns; this policy has
> no per-file or per-declaration exception. These policies are projected by
> `blocking_web_surface`, `blocking_package_surfaces`, and
> `production_web_surface` in the existing reachability owner.

In the Fallow item of the raw-output retention list, replace

> `fallow-static-summary.json`, its report entries, counts and warnings, and both
> resolved configurations. It removes the raw dead-code JSON, SARIF and
> Markdown, `dupes.json`, `health.json` and the package-surface report.

with

> `fallow-static-summary.json`, its report entries, counts and warnings, and its
> resolved configurations. It removes the raw dead-code JSON, SARIF and
> Markdown, `dupes.json`, `health.json`, the package-surface report and the
> production-web report.

What stays as adopted:

- "These report policies MUST NOT add broad analyzer execution to local
  `check`" and "Local `check` MUST retain blocking configuration integrity
  without scheduling the report with bounded enforcement". The pass runs
  where the target runs today: `ci`, release, or `make
  frontend-fallow-static`. My earlier proposal that it join `make check`
  contradicted both sentences and is withdrawn.
- "Fallow reachability MUST represent durable owner patterns, not per-file
  suppression growth." It is why the draft has no exception list. My
  proposal of §9.13 had one ("a name that only tests use is listed there
  with its reason"); that part is withdrawn too.
- The schema IDs. The owner schema `cartulary.fallow_reachability_owner.v1`
  gains the required block `production_web_surface` in place; it has been
  revised in place before. The summary schema `cartulary.fallow_static_summary.v3`
  is unchanged: the pass reports under the summary's `extensions`, as the
  two existing policies do.
- The acceptance criteria. REQ-070's three (AC-022, AC-028, AC-029) name no
  analyzer case. The seeded cases go to the existing assurance row
  `web.architecture.support.fallow_static_and_protocol_analyzer_assurance_0794130901`,
  which REQ-676 requires to use the real analyzer.

What the checks found:

- A scratch run of the pass as drafted, on the tree after the removals of
  §9.14, reports one file and nothing else:
  `shared/useTransientMessageController.ts`, which D-2 keeps for G-8.
- The patterns can be the three that the import-boundary owner already uses
  to say what production web source is: `apps/web/src/testing/**`,
  `apps/web/src/**/*TestSupport.ts` and `apps/web/src/**/*TestSupport.tsx`.
  With only those, the pass also reports three Network Analysis fixture
  modules named `*TestFixtures.ts`. They are renamed to the `*TestSupport`
  convention when the pass is built, so one convention names test support.
- `apps/web/e2e` needs no pattern. In production mode the analyzer reaches
  none of it, and the result is the same with and without a pattern for it.
- A test-only declaration can still be written inside a test-support
  module. That is the intended home for one.
- The pass does not see a declaration that its own module uses and that
  only tests import. The 57 names of §9.7 are of that kind and stay.
- REQ-070 says every child invocation "MUST use that retained
  configuration", and the package-surface pass already uses a configuration
  derived from it and retained beside it. The production pass does the
  same. The draft does not reword that sentence.
- TH-HARNESS-REQ-676 on `apps/web/e2e`, the intro sentence on Fallow
  mechanics, the artifact table row, the failure-reason paragraph and the
  schema table were read. None needs a change.
- Core 00 to Core 05 and Design do not mention the analyzer.

Not checked: the pass was run from a scratch script, not from the tool. How
long a fifth concurrent child adds to the target was not measured; the
scratch run took a few seconds.

#### Adoption record

- 2026-12-24, "Adopt all seven": OS-2, OS-3, OS-4, OS-5 and OS-7 applied to
  Design by quoted text, each found exactly once in a fresh read. Design is
  0.12.0. Appendix J has the paragraph and the ledger row; no earlier ledger
  row held a changed line, so no later-records cell changed.
- The first drafts of OS-1 and OS-6 were not applied, for the reasons at
  their heads.
- The recheck that found the two conflicts read each cited requirement
  whole, the exhaustive matrix of §12.1 and the inspector limits of §7.3. It
  also searched Core 03, Core 04 and the Network Flow NLSpec for paging,
  stale-row and read-only requirements and found none that the five units
  contradict.
- Not done at adoption: no acceptance criterion was added to Design §17 for
  the five units, since the drafts held none; the typed projection
  `contracts/design/presentation.v2.json` is unchanged and follows in the
  implementation workstreams.
- 2026-12-24, "Adopt both": the second drafts of OS-1 and OS-6 applied to
  Design by quoted text. The §13.2 sentence is replaced on its one line. The
  two §12.7 paragraphs are rewrapped from the line of each added sentence,
  with no inline code split across lines. Design is 0.13.0.
- Appendix J has the paragraph and the ledger row. The row "Report builder
  units SU-1 to SU-11 and SU-13" adopted the save-state sentence of §13.2
  with Design 0.8.0, so its later-records cell names this record. The row of
  the five units names it too, because that row says OS-1 and OS-6 are not
  adopted. The two §12.7 paragraphs entered Design in September 2026, before
  any ledger row that covers them.
- Not done at adoption: no acceptance criterion was added to Design §17;
  the typed projection has no member for either unit; nothing was run or
  rendered, so the limits listed in each unit stand until G-7 and G-26 are
  built.
- 2026-12-24, "Adopt both" for OS-8 and OS-9: OS-8 applied to Core 01
  REQ-01-132 and REQ-01-150, two sentences each after the quoted sentence,
  and to Core 04 AC-178, one clause in place of the quoted one. OS-9 applied
  to Design as the last paragraph of §12.5. Each quoted text was found
  exactly once in a fresh read. Design is 0.14.0; the Core documents carry
  no version.
- Appendix J has the paragraph and the ledger row "Other surfaces OS-8 and
  OS-9". No earlier ledger row holds REQ-01-132, REQ-01-150 or AC-178 in its
  scope. The row "Workbook interaction feedback IF-1 to IF-14" names Design
  §12.1 to §12.5, and OS-9 changes none of its lines, so no later-records
  cell changed. Two paragraphs of §J.1 now answer to "Adopt both" on
  2026-12-24, so the ledger row of OS-1 and OS-6 says which is its record.
- The sweep before applying found no other document that restates a changed
  sentence, and no citation of REQ-01-132 or REQ-01-150 outside Core 01 and
  Appendix F. No trailer changed, so Appendix F is unchanged.
- Not done at adoption: no stored row was changed and no migration was
  written; the API contract, the typed projections and the server are
  unchanged; no acceptance criterion was added to Design §17; nothing was
  run or rendered. G-28 and G-34 carry the work.
- 2026-12-24, "Adopt and build" for OS-10: applied to TH-HARNESS-REQ-070,
  two passages, and to the Fallow item of the raw-output retention list, by
  quoted text, each found exactly once in a fresh read of the whole
  requirement. The harness specification carries no version.
- Appendix J has the paragraph and the ledger row "Other surfaces OS-10". No
  earlier ledger row names REQ-070 or the analyzer, so no later-records cell
  changed.
- Rechecked before applying: the summary schema accepts any report name and
  any member under `extensions`, so the unit's "summary schema is unchanged"
  holds. The owner schema was revised next, before any code, as REQ-070
  orders.
- Not done at adoption: no acceptance criterion was added, as the unit
  says.

### 9.11 Baseline of WS-0, 2026-12-24

Taken at `main@41199e16f` with three uncommitted documents (Design, Appendix
J and this tracker) and no code change. Nothing in the repository was edited
for the baseline but this tracker.

**Scans, rerun.** The export and import scripts are the plan's; the selector
and style scans were written again, because the first ones were not kept.

| Scan | Result | Against §9.1 |
| --- | --- | --- |
| Exports in the eight areas | 1,296 declarations: 1,110 imported by production, 107 used only in their own file, 57 test seams, 16 star-imported, 6 imported only by tests (`emptyAppRouteState`, `extensionCapabilityActivationFailure`, `useNetworkFlowExtensionEvents`, `iconIds`, `registeredIconContexts`, `useTransientMessageController`) | Same |
| Modules with no production importer | `networkFlow/useNetworkFlowExtensionEvents.ts`, `shared/useTransientMessageController.ts` | Same |
| Selector names on no element | 18: Network Analysis 1, application 17, Report builder 0 | Was 20 |
| Rendered test IDs no test reads | 41: Network Analysis 11, application 20, Report builder 10 | Was 15 |
| Class rules with no element | `.network-flow-filter-chip`, `.network-flow-link-dialog`; none in the Report builder. `rb-drawing-part--arrow` and `--box` are built at run time and are in use | Same |
| Markers and suppressions | No legacy, deprecated, temporary or to-do marker; 20 lint suppressions; no console call | Same |
| Counts for single gaps | `getRowState` on 15 production lines and 2 test lines (G-2); `label: "Source row"` in 4 places (G-13); `!important` on 5 lines (G-19); 26 `fieldset` elements (G-17); `confirmed` or `unconfirmed` on 131 production lines, 99 of them interface text by reading (G-24); inline style objects: Report builder 25, Network Analysis 136, application 668 | New |

The selector scan now reads each name as a quoted literal or through a
helper function of the selector module that returns it, and counts as a
reader any file under `apps/web`, `packages` or `tools` except the selector
package's own tests. The first scan differed on both points, which is the
whole difference in the two figures.

**Runs.** All with the tag `20261224a`, each by `make test-slice` for an
owner or a list of rows, and `make browser-e2e SUITE=visual`. Every row
passed.

| Run | Rows |
| --- | --- |
| `ws0-unit-nf` (owner `web.networkflow`) | 68 |
| `ws0-unit-app` (owner `web.application`) | 100 |
| `ws0-nf-module_networkflow-1` | 34 |
| `ws0-rb-module_reportcomposition-1` and `-2` | 45 and 36 |
| `ws0-app-app_server-1`, `-module_auth-1`, `-module_incidents-1`, `-module_reference_data-1`, `-module_reporting-1`, `-module_savedviews-1`, `-module_workbook-1`, `-web_design-1`, `-web_workbook-1` | 1, 23, 35, 7, 1, 1, 7, 17 and 2 |
| `ws0-visual` (visual suite, run root `.cartulary/test-results/ws0-visual-20261224a`) | 56 |
| Total | 433 |

The owner slices leave out visual rows, which the suite runs, and measurement
rows, which were not run.

**The walk** is described in §1 and its findings are in §2 to §4. It gave
the plan two measurements and one confirmation.

- G-14, Network Analysis at 768×640 with one table. The top bar ends at
  40 px, the heading at 71, the import row at 136, the table tabs at 180, the
  view toggles at 221 and the diagnostics line at 282. The query form takes
  282 to 488 px (205 px). The rows area begins at 488 px and the status strip
  at 608 px. The rows area's own header takes 161 px, so the grid begins at
  648 px, under the strip and below the window: no row shows, as N-5 said.
  A column header and a row are 32 px each. A query form of one line (about
  44 px) frees 161 px and leaves the grid about 121 px, which is the header
  and 2.8 rows.
- G-6, the filter editor with one filter. At 768×640 the filter group is at
  514 to 619 px and the strip begins at 608 px: 11 px of the group and 1 px
  of its three controls lie under the strip, and the editor covers
  `Apply query`. At 1024×720 the group ends at 667 px with the strip at 688;
  at 1440×900 it ends at 847 px with the strip at 868.
- A-3: both status regions of the directory are live.

**A check for each gap.** No check was added to the repository in WS-0. A
check that fails cannot stay in the tree between workstreams, a new title
runs only once the catalog lists it, and §9.6 already puts a failing check
before each change. This table gives each gap the check that covers its area
today, the value that check or a scan has now, and where its workstream
writes the failing check first. Where no check exists today the cell says
so, and the baseline value stands in for it. Values marked "first walk" were
not measured again.

| Gap | Check today | Baseline | First failing check |
| --- | --- | --- | --- |
| G-1 | None; the scans | 6 names imported only by tests, 2 modules with no production importer | G-5's check. Until it exists, the scan. |
| G-2 | `package.grid_adapter.accessibility.cell_geometry_and_boundaries` and the adapter's unit slice | `getRowState` on 15 production lines | None: a removal. The grep must return nothing and those rows stay green. |
| G-3 | None; the scan | 18 names on no element, 41 IDs unread | G-5's check for the lists; one browser check per command that has none. |
| G-4 | The two Network Analysis visual rows | 2 rule groups with no element | None: a removal with no golden change. |
| G-5 | It is the check | No such check | Its own seeded cases, under `tools/`. |
| G-6 | `module.networkflow.browser.network_flow_selector_covers_the_filter_selector_12b0cf1448` drives the editor; nothing compares its box with the strip's | 11 px under the strip at 768×640 | That row's file, at the three sizes. |
| G-7 | `module.reportcomposition.accessibility.report_builder_keyboard_paths_focus_return_annou_8bdd86d876` reads the header label; `module.reportcomposition.browser.builder_keeps_edits_across_a_lost_connection_and_5c9835e68e` asserts `Syncing` | The header reads `Saved` with no `Deck`; the strip reads `Saved` | Those two rows. |
| G-8 | `module.networkflow.browser.network_flow_selector_covers_soft_deleting_a_tab_537fbd618e` asserts the status text | No clock, from source; the walk did not time a confirmation | That row. |
| G-9 | `module.auth.accessibility.verify_session_mfa_incident_forbidden_loading_an_e8f5d5f3a9` | `Loaded 2 incidents.` in two live regions | That row's file. |
| G-10 | `module.networkflow.browser_stateful.pagination_expiry_bridge`, `module.auth.browser.administrative_audit_read_recovery`, `module.incidents.browser.membership_management_live_pages` | Paging drawn with no other page on six lists: Network Analysis rows, rejected rows, saved graphs and contributors; Memberships; Membership audit | Each list's own row. The last five lists are N-8 and A-7, which joined this gap on 2026-12-24. |
| G-11 | None | Fractional seconds in Reference packs and Original import sources | The lint rule, and a text assertion in a reference-pack row. |
| G-12 | None compares the label with the rows | The read-only label lies over the grid's lower right corner (first walk) | `module.networkflow.accessibility.verify_claimed_network_analysis_keyboard_focus_a_c81856fdc1`. |
| G-13 | The Network Analysis visual rows | `label: "Source row"` in 4 places; the header reads `Sourc…` (first walk) | The same accessibility row, and the grep. |
| G-14 | None | No row visible at 768×640 | The same accessibility row at 768×640. |
| G-15 | None | Two primary buttons on the rows and graph views (first walk); a third primary, `Save current graph`, on saved graphs | A count in the Network Analysis browser row. |
| G-16 | `package.grid_adapter.accessibility.verify_grid_cells_editors_group_rows_active_cell_3156bd379d` | Hosts: editor and new-row input share a name (first walk) | A Hosts case in the workbook's accessibility rows. |
| G-17 | `web.design.browser.control_layer_pointer_states` | 26 `fieldset` elements; `Dim` and `Row height` in another type (first walk) | That row. |
| G-18 | The Network Analysis visual rows | `Select` about 10 px below the cell text (first walk) | A baseline comparison in the Network Analysis accessibility row. |
| G-19 | None | `!important` on 5 lines | None: the grep, with the visual suite unchanged. |
| G-20 | `web.design.browser.control_layer_pointer_states` | As G-17 for the ribbon | That row, for `button.selected`. |
| G-21 | The same row | A slide thumbnail has no hover paint (first walk) | That row. |
| G-22 | None shared: `apps/web/e2e/support/runtime/observations.ts` and three specs each listen for page errors | Two console errors in the walk: R-4 on the deck list and the builder, and the one A-5 logs | The shared fixture's two seeded cases. |
| G-23 | None | The strings of A-1, and of A-6, A-10, A-12 and N-9 since they joined | The strings are agreed first (D-7); then text assertions in the owners' unit rows. |
| G-24 | None | 131 production lines | A scan beside G-5's check. |
| G-25 | `expectStatusStripIntact` reaches every entry of `More views` | Ten of eighteen lines at 900 px height (first walk) | A workbook browser row at 1440×900 and 1024×640. |
| G-26 | `module.workbook.browser.inspector_editor_in_place` | 114 px, 159 px and 173 px of movement (first walk) | That row. |

**Open after the baseline.**

- The new findings belonged to no gap when the baseline was written. They
  joined the plan on 2026-12-24: §9.12.
- G-3 covers 26 more IDs than the plan counted, not yet sorted by name.
- G-14 needs more room than the query form gives.
- The new gaps G-27 to G-34 are not in the table above. §9.12 gives each its
  baseline.

**Limits.** One account per area, as §1 lists. Nothing that needs a file was
walked (§6). Values marked "first walk" are from the walk of §1 at
`bdba8f636` with the remediation's changes uncommitted. The commit
`41199e16f` holds those changes and the fixes of §7 and §8, which came after
that walk. The row named for each gap was chosen by its title and
file; I did not read each row's assertions.

### 9.12 The walk's findings joined, 2026-12-24

The maintainer answered "Add them all" to whether the walk's sixteen findings
join the iteration. Each was traced in source before it was placed. Nothing
was run and no code changed.

**What the tracing changed.**

- R-7 is withdrawn. The time in the builder's incident panel is the event's
  `Activity (UTC)` text, which the analyst wrote. Fifteen findings join.
- A-5 has its cause (F-16): the server creates a home-surface object for an
  incident's creator and for no later member. The repair is in the server
  and Core, which the plan's target did not include. It is G-28 in a
  workstream of its own, behind D-11 and unit OS-8.
- N-8 is three more pagers than the plan counted (F-15), so G-10 replaces
  seven, not four.
- A-7 was already inside G-10: its two lists are two of F-9's four sites.
- A-10 is four things, and each went to the gap that owns it: the raw state
  to G-23, the unnamed forms to G-17, the fields shown in every state to
  G-32, and the close control to G-33.

**Where each finding went.**

| Finding | Gap | Baseline for a new gap |
| --- | --- | --- |
| N-8, A-7 | G-10, extended | |
| N-9, strings | G-23, extended | |
| N-9, counts | G-30, new | `1 tables · 2 vertices · 1 edges` on the graph view; no check today |
| N-9, the invalid mark | G-31, new | `Display name` is marked invalid when the dialog opens; 45 uses of `aria-invalid` in the three areas, not sorted; no check today |
| N-10, margins and entries | G-29, new | The view starts at the window's edge; an edge entry is four lines tall; no golden shows the view |
| N-10, the primary button | G-15, extended | |
| N-11 | G-14, extended | |
| N-12 | G-6, extended and its remediation narrowed | |
| R-6 | G-27, new | Tab then Escape leaves the presentation in place, in two trials; the keyboard-paths row covers Present without a Tab press |
| R-7 | Withdrawn | |
| A-5 | G-28, new, needs D-11 | 404 on the read for the editor account in every capture after Controls opened; the server test covers an outsider only |
| A-6, A-12 | G-23, extended | |
| A-8 | G-11, extended; its identifier to G-23 | |
| A-9 | G-33, new | The lifecycle card's padding is `2px 5px` in compact; a second card has the same rule |
| A-10 | G-17 and G-23, extended; G-32 and G-33, new | Three unnamed forms; `TOTP replacement` shown to an account that is not enrolled; a text `Close` beside the drawer's icon |
| A-11 | G-25, extended | |
| A-13 | G-34, new, needs D-12 | Two rules for an empty submit; six file inputs, four not read |

**Counts.** The plan has 34 gaps, G-1 to G-34, in 13 workstreams. Eight
gaps are extended and eight are new. Two decisions were added, D-11 and
D-12, and both were accepted the same day. Their units, OS-8 in Core 01 and
Core 04 and OS-9 in Design §12.5, were drafted and then adopted (§9.10).
D-11 also needs the maintainer's authorization of a data migration when its
slice starts.

**Not done in this step.**

- No unit was drafted in this step and nothing in Core or Design changed.
  OS-8 and OS-9 were drafted afterwards, on "Accept both" (§9.10).
- The four file inputs outside administration, the auth owner's rules for an
  account with no authenticator, Design's rule on a dialog's close control,
  and the container that gives Network Analysis its margin were not read.
  The gap that needs each reads it first and says so. The four file inputs
  have since been read, for OS-9.
- No string is proposed yet for the larger set of G-23.
- The new gaps have no failing check, as with the others (§9.11).

### 9.13 WS-1, first part: the removals, 2026-12-24

On the maintainer's "Start WS-1". The removals of G-1 to G-4 are done and
checked. The guard of G-5 is not built: reading for it showed that the
plan's finding was wrong, and the replacement reaches code outside the three
surfaces, so it is put to the maintainer first. Nothing is committed.

**A correction to the plan: F-8 and G-5.**

- F-8 said that no check flags an unused export. One does. The repository
  runs Fallow 2.93.0 through `make frontend-fallow-static`
  (`.fallowrc.json`, `tools/fallow/reachability_owner.json`,
  `tools/harness/static-analysis/fallow-static.mjs`). It fails on an unused
  file, export or type under `apps/web`, and on an unused export of the two
  package surfaces.
- It did not see F-2 and F-4 because it counts a test as a user. The
  uncalled hook and the two helpers each had a test.
- It runs only in the `ci` aggregate. `make check` does not run it, so a red
  result is not seen in ordinary work. On `main@41199e16f` it was failing
  on three exported types the remediation left behind
  (`WorkbookInspectorReadingState`, `PendingRejectedChangeWithdrawal`,
  `WorkbookSurfaceCellWrites`). Each is used only in its own file; they are
  unexported now and the target passes.
- The "107 exports used only in their own file" are all types and
  interfaces. An exported signature uses each one, and Fallow treats such a
  type as part of that signature's surface; its own `private_type_leaks`
  rule asks for the export. Unexporting them, as G-5 planned, would work
  against the repository's tool. That part of G-5 is withdrawn.
- A scratch pass of the same tool in production mode, with the test entries
  removed and a use inside the declaring file counted as a use, reports what
  only tests use: seven files and 25 exported names outside the test-support
  files of `apps/web/src`. The seven files are six test-support modules that
  sit beside the code they support (`networkFlow/*TestFixtures.ts`,
  `reportBuilder/**/*TestSupport.ts(x)`) and
  `shared/useTransientMessageController.ts`, which D-2 keeps for G-8. The 25
  names: `networkFlow` 1 (`NetworkFlowNumberInput`), `services` 4,
  `shared` 2 (the icon registry's test seams), `workbook` 18. Twenty-two of
  them are outside the three surfaces of this plan.

**What changed.**

| Gap | Change |
| --- | --- |
| G-1 | `networkFlow/useNetworkFlowExtensionEvents.ts` and its test are deleted, with their two catalog rows, two ownership entries and two README lines. Its two cases stay covered: `IncidentCollaborationSession.test.tsx` ("ignores duplicate stream sequences and refreshes on sequence gaps", "builds hello and resume session messages from socket resume state") and `networkFlowCollaborationInterpreter.node.test.ts` (the closed-incident removal). No case had to move. `emptyAppRouteState` and `extensionCapabilityActivationFailure` are deleted; the route test keeps its expected value as a constant of its own, and the availability test loses the one assertion that called the helper. |
| G-2 | `getRowState`, `GridRowStateInput` and the owner-state route to the gutter are deleted from the adapter, its compiler and the test-support grid. A data row now has a state of its own with two facts, both the adapter's: selected for bulk actions, and open in the inspector (`GridRowSelectionState` in `semanticState.ts`). It no longer passes through the cell resolver. `gridSemanticStateClassNames` took a scope and is now `gridCellStateClassNames`; the gutter helper marks only a new row whose creation is in flight (`gridPendingRowMarkers`). Both row renderers read the inspector attribute from the same state; one of them computed it a second time. |
| G-3 | 18 names on no element are deleted from `networkFlowSelectors.ts` and `applicationSelectors.ts` and from the unit tests that pinned them. 17 IDs that no test read are removed from elements that are not commands, with their names: Network Analysis `seeded-grid`, `stale-state`, `table-panel`; Report builder `assertive-region`; application `admin-status` and its helper `incidentControlsStatusTestId`, `create-form`, `enterprise-provider-list`, `lifecycle-current`, `lifecycle-notice`, `lifecycle-panel`, `patch-base-version`, `summary-closed-at`, `summary-description`, `summary-severity`, `target-is-active`, `target-is-deployment-admin`, `workbook-loading`. A sweep found no test or tool file that holds the rendered form of any of the 35. |
| G-4 | The `.network-flow-filter-chip` rule and the five `.network-flow-link-dialog` rules are deleted from `NetworkFlowControls.tsx`; `.network-flow-link-value` keeps its rule alone. |
| Gate | The three types above are unexported. |

**What a data row no longer carries (G-2).** Each of these was computed from
grid-wide or cell facts and no style rule or test outside the adapter read
it:

- the classes `cartulary-grid-row-state-*`, `-is-active`, `-is-read-only`,
  `-is-stale`, `-is-saved` and `-is-pending`; a row keeps
  `cartulary-grid-row`, `-is-bulk-selected` and `-is-inspector-active`;
- the attributes `data-grid-primary-state`, `data-grid-semantic-states`,
  `aria-busy` and `aria-invalid`;
- in its accessible description, "Read-only data row" in a grid that cannot
  edit and "Stale data row; refresh required" after a failed refresh. Its
  cells still say read-only, and the grid's notice says stale (Design §8.2,
  OS-7). "data row is open in the inspector" and "data row is selected for
  bulk actions" stay.

**Found on the way.**

- `network-analysis.a11y.spec.ts` set its text-spacing rule on
  `.network-flow-link-dialog`. No element carries that class, so the rule
  matched nothing and the test measured the dialog at normal spacing. It now
  selects the dialog by its rendered `data-testid`.
- A cell's `stale` state (`GridCellStateInput.stale`, the
  `.cartulary-grid-cell-is-stale` rule) may have no product source either.
  Not traced; it is outside G-2.
- `saved-graph-reload` is read by production code: the saved-graph dialog
  names it as its focus fallback. A test ID used as product wiring; left as
  found.

**G-3, what is open: 24 unread IDs on commands and inputs.** The plan gives
each a browser check unless a row already drives it by accessible name.
From a search of `apps/web/e2e` for each accessible name, not from a run:

| Surface | No browser test drives it | A browser test drives it by name; the ID can go once that is confirmed per site |
| --- | --- | --- |
| Network Analysis | `rejected-query-clear`, `mapping-timestamp-mode`, `mapping-timezone` | `rejected-query-apply`; `delete-cancel`, `rename-cancel` and `indicator-link-cancel` need their sites read (`Cancel` and `Close` are common names). `saved-graph-reload` stays while production reads it. |
| Report builder | `drawing-add-group`, `drawing-label`, `export-history-more`, `picker-more`, `picker-show-hidden` | `image-delete`; `deck-create-cancel`, `export-cancel` and `rename-cancel` need their sites read. |
| Application | `user-is-active-filter`, `user-is-deployment-admin-filter` | `lifecycle-refresh`, `membership-audit-apply-filters`, `patch-mfa-required`; `patch-description` and `patch-severity` come from one map with three live names and need their sites read. |

Ten controls have no browser test. Several need state that no fixture makes
today (an export in flight, a second page of exports or of evidence).

This split was wrong, because it left unit tests out. §9.16 has the split
by site and what was done.

**G-5 as proposed in this step. Superseded the same day by §9.14 and unit
OS-10.**

Two parts of this proposal contradict adopted text of the harness
specification, which I had not read when I wrote it, and are withdrawn:

- "The pass joins `make check`." TH-HARNESS-REQ-070 says "These report
  policies MUST NOT add broad analyzer execution to local `check`".
- "A name that only tests use is listed there with its reason." REQ-070 says
  "Fallow reachability MUST represent durable owner patterns, not per-file
  suppression growth."

What stands, and is carried by OS-10:

- Guard: a second Fallow pass in `fallow-static.mjs`, in production mode,
  with same-file use counted. It blocks an unused file, export or type under
  `apps/web/src`. Test-support files are named by pattern in
  `tools/fallow/reachability_owner.json`.
- What it needs on the tree: the 25 names deleted with the tests that only
  exercise them. Done in §9.14.
- Cost: the reachability owner's schema gains a block, with its generated
  validator, fixtures and the assurance row's tests (`tools/AGENTS.md`).
- The selector check ("a name has an element and a reader") has no existing
  tool to join. It is a separate, smaller decision and is not designed
  here.

**Checks.**

| Check | Result |
| --- | --- |
| `make frontend-fallow-static` on the tree as committed (`ws1-fallow-base-20261224a`) | Failed on the three unused types |
| The same after the change (`ws1v-fallow-20261224e`) | Pass |
| The rewritten adapter row test with one state class put back on a row (`ws1-grid-mutation-20261224a`) | Fails as intended |
| `make format`; `make lint` for `types`, `frontend` and `frontend-boundary` | Pass |
| `make generate`; `make source-check` for `generated` and `catalog` | Pass |
| Unit slices by owner: `package.ui` 13, `package.grid_adapter` 49 with the cell geometry row, `web.networkflow` 66, `web.application` 100, `web.workbook` 353; the two unit rows of `module.networkflow` | Pass |
| `make browser-e2e` for `accessibility` (60), `stateful` (59), `visual` (56) and `functional` (466), run IDs `ws1v-<suite>-20261224e` | Pass; no golden changed |
| `git grep getRowState` | Nothing |
| Selector scan | No name without an element; 24 rendered names no test reads (8, 7 and 9), the open part of G-3 |
| Style scan | Network Analysis: no rule without an element. It now reports two Report builder classes, `rb-drawing-part--box` and `--arrow`; both are built at run time from the part's kind and are in use, which is the scan's stated limit |

The suites ran because G-2 changes the markup of every grid's rows and G-3
removes IDs on all three surfaces; only a suite shows a reader the scans
missed. The lints, checks, slices and suites all ran after the last source
edit.

**Not covered.**

- No seeded review session, so the row changes of G-2 were not heard through
  a screen reader or seen in a browser by eye.
- The Report builder's unit rows were not run alone; its one change is a
  removed attribute, and the type lint and the browser suites cover it.
- `make check` and `make ci` were not run.

### 9.14 WS-1, second part: the names only tests used, 2026-12-24

On the maintainer's "Remove all 25". The names are deleted. The guard is
not built, for the reason below.

**Change of plan.**

- The guard waits for a specification unit. TH-HARNESS-REQ-070 ends "A
  future expansion of changed-code scoping, runtime coverage, blocking
  enforcement, or additional dynamic reachability owner families MUST revise
  this NLSpec and the owner schema before implementation." The production
  pass is new blocking enforcement, so it is drafted as unit OS-10 in §9.10
  and nothing of it is in `tools/`.
- It stays out of `make check` and has no exception list (§9.13, corrected).
- No exception list has a consequence: `shared/useTransientMessageController.ts`
  has no production consumer and D-2 keeps it for G-8. The pass can block
  only after G-8 gives it one, or after it is deleted.

**What was deleted.** The 25 names were 19 declarations and 6 re-exports.
Deleting them left 25 more declarations with no user at all, found by the
compiler and by a scratch run of the production pass, repeated until both
were quiet. In all, 44 declarations and 6 re-exports left 15 production
files, about 700 lines.

| File | Deleted |
| --- | --- |
| `networkFlow/NetworkFlowControls.tsx` | `NetworkFlowNumberInput` |
| `services/importTargetContractAdapter.ts` | `importTargetRegistryDigest`, `importTargetSemantics` |
| `services/networkFlowContractAdapter.ts` | `isNetworkFlowClaimed`, `isSupportedNetworkFlowContract`, `supportedNetworkFlowContractMajors`, the re-export of `networkFlowContractDescriptor` |
| `shared/controls/icons.tsx` | `registeredIconContexts`, `iconIds` |
| `workbook/WorkbookShell.tsx` | The re-export of two prop types |
| `workbook/collaboration/workbookCollaborationMessages.ts` | `buildWorkbookPresenceUpdateMessage`, `buildMentionActionPayload`, four types |
| `workbook/features/NetworkFlowOperations.ts` | The re-export of `NetworkFlowImportPort` |
| `workbook/layout/workbookResponsiveLayout.ts` | `workbookQueryChipCapacity` |
| `workbook/models/entityWorkbookModel.ts` | `entityGroupLabel`, `readEntityCellValue` |
| `workbook/models/genericWorkbookModel.ts` | `partyLinkPairsForContract`, `parseMutationError`, three helpers |
| `workbook/models/workbookQuery.ts` | `toggleSortField`, `cycleWorkbookSortField`, `filterChipLabel`, `stringifyFilterValue` |
| `workbook/models/workbookRequestDecoders.ts` | `decodeCreateRecordLinkedNoteRequest` |
| `workbook/models/workbookStartup.ts` | `resolveWorkbookStartupFallback`, two helpers, one type |
| `workbook/models/workbookSurfaceRegistry.ts` | `listBuiltInWorkbookSurfaceRegistryEntries`, `listSystemWorkbookSurfaceRegistryEntries`, the re-export of two ID lists |
| `workbook/models/workbookViewBarWorkingSet.ts` | `projectWorkbookViewBarWorkingSet`, two helpers, one constant, seven types |

They were of three kinds:

- **A second name for something a test could import from its owner.** The
  re-exports, the two import-target aliases, `partyLinkPairsForContract`
  and the two registry listers. The tests now import from the owner, or
  filter the lister production uses.
- **Test data kept in production source.** The table of icon contexts moved
  into its test.
- **Functions production never calls.** The rest. Where production has a
  function that does the work, the test now calls that one. Where it has
  none, the test went with the function.

**Tests.** 17 test files changed.

- Deleted, 7 tests: the mention action payload, the presence update
  message, the filter chip labels, the view-bar working set, and three on
  the startup fallback.
- Retitled, 7 tests, each after losing the assertions about a deleted
  function. `tools/test_families` carries the 7 removed and 7 changed
  titles in four family files. No row was removed and no row ID changed.
- Now calling what production calls: the sort limit (`replaceWorkbookSort`),
  the query-entry capacity (`queryEntryCapacity`), the party pairs
  (`supportedPartyPairs`) and the registry tests
  (`listWorkbookSurfaceRegistryEntries`).

**Found on the way.**

- The client held a 45-line startup fallback that nothing called. The
  server resolves startup, and the client only normalizes its answer. The
  catalog row `module.workbook.frontend_unit.verify_startup_surface_resolution_order_explicit_3db34a3795`
  took three of its eight tests from that function. Its five remaining tests
  cover the normalization and the URL query. The server's order has its own
  tests in `internal/modules/workbook/startup`; I did not compare them case
  by case with the three removed.
- `projectWorkbookViewBarWorkingSet`, 108 lines with ten types and helpers,
  has had no production caller since commit `2494ab3db`. The source guide
  still described it; that line and five others are corrected.
- `replaceWorkbookSort` limited the sort twice: the normalization stops at
  eight entries and a `slice(0, 8)` followed it. A mutation of the slice
  did not fail the rewritten test, which is how it was found. The slice is
  removed. The limit is still written in two functions of `workbookQuery.ts`,
  one that reads a stored sort and one that normalizes the current one;
  that is left.
- Two row IDs now describe what their rows no longer hold: the startup row
  above and `web.networkflow.regression.networkflowclient_requires_a_claimed_profile_and_65c861c0d2`,
  whose one test now checks route errors. Row IDs are identities in the
  work estimates, so they were not renamed.

**Checks.**

| Check | Result |
| --- | --- |
| Scratch production pass after the deletions | One finding: `shared/useTransientMessageController.ts`, kept by D-2 |
| `make frontend-fallow-static` (`ws1d-fallow-20261224a`) | Pass |
| `make format`; `make lint` for `types`, `frontend` and `frontend-boundary` | Pass |
| `make generate` after the catalog edits; `make source-check` for `generated` and `catalog` | Pass. The first `generate` failed: two rows' titles were no longer in sorted order after the renames |
| Unit slices by owner: `web.workbook` 353, `web.networkflow` 66, `web.application` 100 | Pass |
| The rows of the other changed tests: `module.workbook` 6, `platform.viewquery` 2, `module.collaboration`, `module.evidence` and `module.imports` 1 each | Pass |
| Capacity raised by one (`ws1d-mutation-20261224a`) | The capacity test fails as intended |
| Sort limit raised to nine in the normalization (`ws1d-mutation-20261224c`) | The sort test fails as intended |
| `make lint` for `types` and `frontend`, and `web.workbook` again, after the slice went (`ws1e-…-20261224a`) | Pass; 353 rows |

No browser suite ran. The deleted code had no production caller, which the
type lint and the production pass both show, and the one edit to code that
runs removes a limit that the line before it already applies.

**Not covered.**

- The registry tests and the party-pair test were not mutation-tested after
  their change of import.
- `make check` and `make ci` were not run.
- The guard: nothing of it exists outside §9.10.

### 9.15 WS-1, third part: the guard, 2026-12-24

On the maintainer's "Adopt and build". OS-10 is adopted (§9.10) and the
pass it describes is built. The order was REQ-070's: the specification,
then the owner schema, then the code.

**What was built.**

- Owner: `tools/fallow/reachability_owner.json` has the block
  `production_web_surface`, with the root `apps/web/src`, the three rules
  and three test-support patterns: `apps/web/src/**/*TestSupport.ts`,
  `apps/web/src/**/*TestSupport.tsx` and `apps/web/src/testing/**`.
- Schema: the block is required. A test-support pattern must be a directory
  subtree under `apps/web/src` or a file-name suffix anywhere under it. The
  schema refuses a path that names one file, the whole root, every source
  file and a path outside the root, which is how "no per-file exception" is
  kept by a check and not by review.
- Tool: `frontend-fallow-static` starts a fifth child,
  `production-web-dead-code`, with a configuration derived from the
  effective one: production mode, a use inside the declaring file counted,
  the owner's patterns left out. Its findings under the root fail the target
  as `tool_diagnostic_failure`. The summary reports the policy and its
  findings under `extensions`, beside the two existing policies. The report
  stays out of the report totals, like the package-surface report, so one
  piece of code is not counted twice.
- No new module: the builder is in `fallow-reachability.mjs`, the child in
  `fallow-static.mjs`, and the existing web-surface function reads the
  findings.
- Cost: the gate took 26.0 s with five children, against 24.8 s and 26.3 s
  with four.

**Tests of the tool.** In the assurance row, with the real analyzer where
the case needs it:

- The pass reports a value, a type and a file that only a test reaches. It
  spares a declaration its own file uses, a module with the test-support
  name, the test file and the setup files. The ordinary pass, on the same
  fixture, reports none of the three.
- The derived configuration, and the four refused patterns.
- The target fails on a production finding, reports it in the summary,
  ignores a finding outside the root, discards the raw report on success,
  and treats a malformed report as an artifact failure.
- Four faults, each run alone: without production mode, without the
  same-file rule, without the patterns, and with the tool ignoring the
  findings. Each fails two tests.

**What the pass found on the tree, and what was done.** 11 findings (run
`ws1g-fallow-red-20261224a`).

- Three Network Analysis fixture modules were test support by use and not
  by name: `explorationTestFixtures.ts`, `savedGraphTestFixtures.ts` and
  `tableLifecycleTestFixtures.ts`, with seven exports. They are renamed to
  `…TestSupport.ts`, in 17 files. The import-boundary rules already treat
  that name as outside production source.
- `shared/useTransientMessageController.ts` has no production user. D-2
  keeps §10.7's clock for G-8, and the guard has no exception. The hook is
  deleted with its test, its catalog row, two ownership entries and two
  guide lines. G-8 restores them from commit `41199e16f` in the change that
  gives the hook its consumer. This was my reading of "build": the unit said
  the pass could be built only after the hook "has a production consumer
  (G-8) or is deleted", and G-8 is a later workstream. D-2's outcome is
  unchanged. The maintainer confirmed it the same day ("Keep it deleted"),
  against restoring the two files and leaving the gate failing until G-8.
- `tools/harness_work_estimates.json` still names the removed row, as it
  names the two rows §9.13 removed. That file is refreshed by its own
  maintenance, not by hand.

**Checks.**

| Check | Result |
| --- | --- |
| `make frontend-fallow-static` before the tree changes (`ws1g-fallow-red-20261224a`) | Failed as intended on the 11 findings |
| The same on the final files (`ws1h-fallow-20261224a`) | Pass; no finding of any of the three policies; 24.8 s |
| The tool's three test files run directly, 42 tests | Pass |
| The four faults in the pass | Each fails two tests |
| The assurance row `web.architecture.support.fallow_static_and_protocol_analyzer_assurance_0794130901` (`ws1h-assurance-20261224a`) | Pass |
| `make format`; `make generate`; `make lint` for `types`, `frontend`, `frontend-boundary` and `scripts` | Pass |
| `make source-check` for `schema`, `generated` and `catalog` | Pass |
| Unit slices: `web.networkflow` 66 and `web.application` 99; the one `module.networkflow` unit row that imports a renamed module | Pass |
| `make lint-markdown` | Pass, with the spec-trace counts unchanged |

No browser suite and no `make test-slice SUITE=beyond-check` ran. The
renames change import paths in tests only, and the tool's change touches no
unit cache closure, read boundary or unit launch.

**Not covered.**

- `make ci`, which is the aggregate that runs the gate, was not run; the
  gate ran alone.
- The pass does not see a declaration that its own module uses and that
  only tests import (§9.7's 57 names), nor code inside a test-support
  module.
- G-5's selector check is not designed. (Designed since, in §9.16.)

### 9.16 WS-1, fourth part: the 24 IDs and the selector check's design, 2026-12-24

Asked: "yes, finish the 24 IDs of G-3 next and then design the selector
check". The IDs are settled in the tree. The check is designed below and is
not built. Nothing is committed.

**The split of §9.13 was wrong.** It came from a search of the browser tests
alone. Unit tests drive several of these controls by name, and no test
pressed a dialog's `Cancel` or `Close`; the tests left by Escape. Read site
by site, with the tests that mount each one:

| Result | Count | Names |
| --- | --- | --- |
| A test already drives the control by its name or label. The ID is deleted from the element, the contract and the pinned list. | 9 | Network Analysis `rejected-query-apply`; application `lifecycle-refresh`, `membership-audit-apply-filters`, `patch-description`, `patch-severity`; Report builder `export-cancel`, `export-history-more`, `picker-more`, `picker-show-hidden` |
| No test drove the control. A check is added that reads it by ID, as its neighbours are read, and the ID stays. | 14 | Network Analysis `delete-cancel`, `rename-cancel`, `indicator-link-cancel`, `mapping-timestamp-mode`, `mapping-timezone`, `rejected-query-clear`; application `patch-mfa-required`, `user-is-active-filter`, `user-is-deployment-admin-filter`; Report builder `deck-create-cancel`, `rename-cancel`, `drawing-add-group`, `drawing-label`, `image-delete` |
| Two tests already press the control by name, and production looks the ID up. The ID stays and no test reads it. | 1 | Network Analysis `saved-graph-reload` |

**Rule applied.** A control a test already drives by name needs no ID, so
the ID is dead. A control no test drives gets a check in the test that
already drives its neighbours, and that check reads it the way they are
read.

**Three IDs beyond the 24.** The promoted-field form of Incident controls
took its five IDs from one map, and tests found its fields by label in
fourteen places and by ID in seven. The map is deleted, so `patch-tlp`,
`patch-current-phase` and `patch-external-case` are gone as well. The seven
locators now use the field's label inside the form's region, through
`promotedIncidentFields` in `apps/web/e2e/pages/incidentDirectory.ts`.

The contract now holds 76 Network Analysis names, 123 application names and
148 Report builder names.

**The checks added.** Each is inside a test whose title the catalog already
lists, so no row changed.

| Control | Where | What it proves |
| --- | --- | --- |
| Table rename and delete `Cancel` | `NetworkAnalysisWorkspace.test.tsx` | The dialog closes and no `PATCH` or `DELETE` is sent. |
| Indicator link `Close` | same file | The dialog closes and the draft stays in Recovery. |
| Rejected rows `Clear` | same file | The filter fields go and the next query carries no filter. |
| Mapping timestamp mode and timezone | same file | The timezone field leaves for epoch seconds, returns with its value, and the preview request carries it. |
| User `MFA required` | `App.auth.test.tsx` | The patch carries `mfa_required: false`. |
| The two user filters | `App.auth.support.test.tsx` | The list is read once with both filters and shows that page; `all` restores the first. |
| Deck create `Cancel` | `DeckList.test.tsx` | The dialog closes, focus returns to `Create`, nothing is created. |
| Deck rename `Cancel` | same file | The input goes, the title is unchanged, focus returns to `Rename`. |
| Drawing `Label` and `Add group` | `report-builder.spec.ts` | The label field takes focus with the box's text; the group is saved in the diagram's source. |
| Image mark `Delete` | `report-builder.visual.spec.ts` | The mark is removed; the capture after it is unchanged. |

**Checks run.** Run IDs are `g3-<step>-20261224a`.

| Check | Result |
| --- | --- |
| `make format`; `make lint` for types, frontend and frontend-boundary | Pass |
| `make source-check CHECK=generated`; `make frontend-fallow-static` | Pass |
| `make test-slice OWNER=web.networkflow`; `OWNER=web.application` | 66 and 99 passed |
| Rows of `package.ui` (3), `module.auth` (7), `module.networkflow` (1), `module.reportcomposition` (1) | Pass |
| Browser rows: two of `module.auth`, one of `module.incidents`, the drawing row and the deck visual row of `module.reportcomposition` | Pass; no golden changed |
| Mutation: nine handlers switched off in eight files, the four unit files run directly | 10 tests failed: the nine that held a new check and one older test |
| After the mutation: `make format`, the Network Analysis unit slice, the frontend and type lints | Pass, 66 rows |

The mutation run is how `saved-graph-reload` moved rows: with its handler
off, an older test failed as well, because it presses `Reload` by name. The
step I had added for it was a duplicate, and I removed it.

**Not proven.** Five of the new checks had no mutation: the timestamp mode,
the deployment-admin filter, and the three browser steps. The moved label
locators ran in three browser rows; the other tests that open the promoted
fields were not run.

**Found and left.**

- Production code finds an element by its test ID in two modules:
  `useNetworkFlowModalFocus.ts` (the control a dialog focuses first and the
  one it falls back to on close) and `DeckList.tsx` (`focusLater`). This is
  why `saved-graph-reload` cannot go. (Repaired in §9.17, which found five
  such modules.) A test attribute should carry no
  product behaviour; the repair is a ref or a callback, and the hook already
  takes `restoreFallbackFocus`.
- Closing the indicator link dialog with `Close` keeps the draft in
  Recovery. The new check records that; I did not look for the Design
  sentence.

#### G-5, the selector check: design

Not built. It needs the maintainer's go-ahead, because it adds a blocking
rule to `make check`. (Built since, on "Build it"; §9.17 records where the
build differs.)

**Why a text scan is not enough.** The scan of §9.11 counted a name as read
when the same word stood anywhere in a test. A prototype that asks the
compiler where the contract's type is expected finds nine names on these
three surfaces that the scan passed: `feedback` and `jobs` of Incident
import, `membership-audit-empty` and `lifecycle-review` (tests use those
words as capture names), `status-strip` of the landing shell (on no
element), `move-later` and `toggle` of the column actions, `picker` and the
drawing part `group`. I checked each of the nine by hand.

**Owning text.** The harness specification fixes the values of
`make lint CHECK=`: "`standard`, `go`, `types`, `frontend`, `scripts`,
`shell`, `frontend-boundary`, `backend-boundary`, `protocol`". It states no
rule content for the frontend boundary check; I searched it for the
operation's ID, `frontend-boundary` and "import boundary", and did not read
every section. The sentence "These report policies MUST NOT add broad
analyzer execution to local `check`" is about the Fallow reports. The
boundary check's policy is the authored `tools/frontend_import_boundaries.json`,
which the tool validates itself. `tools/AGENTS.md` asks that owner inputs
change first.

**What it checks.** The contract is the `*Selectors.ts` modules of
`packages/ui-contracts/src`. A name is a member of a string-literal union
that types a parameter of a function those modules export: 31 unions and
427 names today. A test-ID function is a function those modules export
whose name ends in `TestId`.

1. Every name is rendered: a production source passes it where the
   contract's type is expected.
2. Every name is read: a test source does.
3. Every test-ID function is called from production and from a test.
4. No production source reads the test attribute (`dataset.testid`, or a
   `data-testid` selector).

**What counts as passing a name.**

- A string literal where the union is the expected type: an argument, a
  typed variable or property, an attribute of a component.
- A value passed straight to a contract function when its type is a
  narrower set of names, such as the variable of a loop over a typed list.
- A use of a contract function that supplies a name itself.
- A parameter of the whole union that is passed on counts nothing. The
  literal at its caller counts.

**Sides.** Test sources are `*.test.ts` and `*.test.tsx`, `apps/web/e2e`,
`packages/test-utils` and the three test-support patterns of the dead-code
owner. Production is the rest of `apps/web/src` and of the packages,
outside the contract package.

**No exception list.** A reported name is deleted with its attribute, or it
gets a reader.

**Where it runs.** `make lint CHECK=frontend-boundary`, which `check` and
`ci` already run. It is a module of its own beside the boundary check,
called by the same command, and the policy file gains one block that names
the contract modules, the function suffix and the sides. D-8 said "the
frontend lint"; that variant is Biome, which cannot follow a type across
files, so the home is the boundary variant. No `CHECK` value is added, so
the specification's table does not change.

**Cost, measured with the prototype on this tree.** 12.5 s and 2.5 GiB at
its peak, over 3,026 files. The boundary check is estimated at 11.7 s today
and the type check at 45 s. Following every call instead of calls to the
contract takes 19 s and finds the same names. Counting literals alone takes
6 s and reports 16 more names, each one passed through a typed variable.

**Seeded cases for the tool's tests.** A clean fixture passes. Each of
these fails: a name no production source passes; a name no test passes; a
name whose word stands in a test as plain text; a test-ID function only
production calls; a production read of the test attribute. Each of these
passes: a name written at the caller of a wrapper; a name in a loop over a
typed list; a name a contract function supplies. A policy block that names
no module is a usage error.

**What it does not see.** A name in a typed table whose entry is never
read. A test that reads an element and asserts nothing. A value cast to the
contract's type counts nothing, so it is reported.

**What it reports on the tree today, from the prototype.** 29 names: 22 no
test reads and 7 on no element. 16 test-ID functions that production calls
and no test calls; the prototype does not follow a call made inside the
contract package, so that figure may be high. Of these, 10 names and 9
functions are on this plan's three surfaces and the rest are in the
workbook. I checked 13 by hand, the 10 names and three of the functions,
and all held. A search, not the prototype, finds the two production
modules that read the test attribute. None is repaired.

**To build it.** Settle what it reports; replace the two focus lookups;
write the tool, its policy block and its seeded tests; run its assurance
row, the boundary lint and the affected slices.

**Considered and not proposed.**

- Its own `CHECK` value. The boundary check would stay a parser-only tool,
  at the price of a specification revision and three more owner inputs.
- One exported constant per name, so the dead-code gate sees an unused one.
  It rewrites about 4,500 sites and still cannot tell a test's use from
  production's.

### 9.17 WS-1, fifth part: the selector check built, 2026-12-24

Asked: "Build it". The check of §9.16 is built into
`make lint CHECK=frontend-boundary`, everything it reported on the tree is
settled, and no production source reads the test attribute. With it the
five gaps of WS-1 are done. Nothing is committed.

#### What was built

| Part | Where |
| --- | --- |
| The typed pass | `tools/harness/static-analysis/frontend-selector-contract.mjs`, called by `frontend-import-boundary-check.mjs` after its parser rules. |
| Policy | The block `selector_contract` of `tools/frontend_import_boundaries.json`: the compiler options file, the contract modules, the contract's own sources, the test sources, the function suffix and the attribute. |
| Shape check | `check-json-shapes.mjs` knows the block and its closed key list. |
| Seeded tests | `tests/test-frontend-selector-contract.mjs`, six tests over a fixture contract, run by the lint's assurance row. |
| Registries | The assurance command and both `backing_scripts` lists in `tools/harness_work_graph_owner.json` and `tools/task_surface_owner.json`; regenerated. |
| Resolver | `admitsFrontendSource` is exported from `frontend-module-resolution.mjs`, so the pass and the resolver admit the same sources. |

No `CHECK` value, schema ID or specification text changed. The lint target
took 16 s in each of three harness runs; it took 9 s in the run before the
pass existed.

#### Where the build differs from the design of §9.16

- **A narrower value counts only when it is narrower.** The prototype
  counted a loop variable over a list typed as the whole union as a use of
  every name. The pass counts a value passed to a contract function only
  when its type is a proper subset of the union.
- **Uses are followed through the contract's own declarations.** A test
  that uses an exported list, a wrapper or a pattern of the contract counts
  for every name and function that declaration reaches.
- **The contract package is on neither side.** Its tests pin every name, so
  on the first run they counted every name as read and hid the findings.
- **A contract helper that writes a selector for the attribute is a read.**
  `dataTestIdSelector` in production is the same lookup as
  `dataset.testid`. This found three more production modules.
- **Test-ID functions defined in the package index were out of reach.**
  Four were (`decisionSupersessionTestId` and the three indicator ones).
  They moved to `entityEvidenceSelectors.ts`, which brought five more of
  their names into the report.

#### What it reported, and what each became

The first run of the built pass reported 4 attribute reads, 27 names and 23
test-ID functions. The last two changes above raised that to 7 attribute
reads and 32 names. The prototype's figures in §9.16 (29 names, 16
functions) are superseded.

| Result | Names | Functions |
| --- | --- | --- |
| On no element: deleted from the contract | 12 | 7 |
| Rendered and unread, and the element is not a command or a test drives it by name: ID deleted | 14 | 11 |
| Command no test drove: kept, and a check now reads it | 6 | 3 |
| Reported in error: restored (see below) | 0 | 2 |

- **On no element.** `status-strip` of the landing shell; the whole
  `genericWorkbookTestId` with its three names; four `decision-…` names of
  the coordination workflow; `recovery` of the Timeline capture actions;
  `recovery-trigger` of the three indicator functions;
  `extensionProfileRowTestId`, `genericEditRecordSelectTestId`,
  `genericEditFieldSelectTestId`, `timelineRowReplacementInputTestId`,
  `workbookGroupMenuTriggerTestId` and `workbookGroupMenuTestId`. One
  workbook test probed for the edit-record select and did nothing when it
  was absent, which was always; the probe is deleted.
- **ID deleted.** Incident import `jobs` and `feedback`;
  `membership-audit-empty`; `lifecycle-review`; the screenshot `picker`;
  the conflict resolver's `apply-collection`; row history `refresh`,
  `continue-checking`, `restart-checking` and `cancel-checking`;
  `party-partial-completion` and `party-retry-created-link`; indicator
  create `result`; `saved-graph-reload`. Functions:
  `referencePackRefreshSelectedButtonTestId`, `networkAnalysisRowTestId`,
  `networkAnalysisDiagnosticTestId`, `networkAnalysisMappingColumnTestId`,
  `reportBuilderStarterTestId`, `timelineInspectorMessageTestId`,
  `rowHistoryOpenInspectorButtonTestId`,
  `rowHistoryOpenSelectedButtonTestId`, `draftRelationshipItemsTestId`,
  `timelineEvidenceAttachSectionTestId` and
  `workbookRowActionMenuButtonTestId`. Three props that only carried these
  IDs went with them: `openTestId` and `refreshControl.testId` of the
  record history panel, and `regionTestId` of the evidence attachment
  entry.
- **Kept with a new check,** each inside an existing registered test:

| Control | Check |
| --- | --- |
| An import of the session (`incidentImportJobTestId`) | Unit: choosing the first of two imports marks it current and shows its progress. |
| `Reload catalog` | Unit: pressing it reads the catalog again. |
| Network Analysis column `move-later` and `toggle` | Unit: the column moves back, and its checkbox hides and shows it. |
| A drawing `group` part | Browser: the new group is chosen by a click. |
| Conflict `Return to affected surface` and a paste conflict's entry | Unit: the origin handler gets the surface, and each entry selects its conflict. |
| Conflict `Copy server suggestion into editor` | Unit: the editor takes the suggestion. |
| Indicator create `field` | Browser support: the canonical value field holds what was typed. |

#### A wrong report, and the limit behind it

The pass reported the saved graph's vertex and edge entries as unread, and I
deleted both IDs. They are read: 19 places in five test files matched them
by a raw pattern, `/^network-flow-saved-graph-vertex-/u`. I found this by
searching every test for the rendered text of every deleted ID, taken from
the committed contract; only these two matched.

Both are restored, and tests no longer write such a pattern:

- **The contract makes a family's pattern from its function.**
  `testIdFamilyPattern` and `testIdFamilySelector` in `selectorCore.ts`
  take the function, so a pattern cannot drift from the IDs it matches.
  The pass follows that link.
- **Four families have a pattern:** the saved graph's edges and vertices,
  and the exploration graph's (`networkAnalysisEdgeTestIdPattern` and its
  three siblings). The two CSS family selectors that existed are made the
  same way.
- **46 places use them:** the 19 above and the 27 that matched the
  exploration graph's entries. One of those matched both families in one
  pattern and is now two assertions.

The limit stands: **the pass cannot see a test that writes an ID as raw
text.** What remains, from a search and not from the pass:

- One raw pattern, for a component the grid adapter's own test defines.
- 160 places that pass a raw string, 78 distinct. None equals an ID text
  of the contract or starts with one of its prefixes. That comparison is by
  text, so it does not cover an ID a contract function builds from parts.

Before deleting an ID the pass calls unread, search the tests for its
rendered text.

#### Production no longer reads the test attribute

Seven sites in five modules found a focus target by its test ID.

| Module | Now |
| --- | --- |
| `networkFlow/useNetworkFlowModalFocus.ts` | Takes refs: the name input, and the panel's `Reload` as the fallback. Two options no caller passed are removed (`dismissDisabled`, `restoreFallbackFocus`). |
| `workbook/components/workbookFocusFallback.ts` and the Timeline viewport controller | Share one candidate list, found through `shared/workbookFocusLandmarks.ts`. |
| `reportBuilder/list/DeckList.tsx` and `reportBuilder/deck/OpenDeck.tsx` | Focus targets carry a key in `data-rb-focus` (`reportBuilder/focusTargets.ts`). |

- **Shell landmarks.** The surfaces menu, `More views` and the incident
  identity carry an element ID of their own. They are the last steps of
  Design §8.5's fallback ladder, and any surface can reach them.
- **Report builder keys, not refs.** A change asks for its focus target
  before the render that shows it, so a ref does not exist yet.
- **Two behaviour changes in the saved graph dialog's close,** both on the
  path where its opener is gone. The last step focuses the control inside
  the incident identity, as the workbook's own fallback does; it focused
  the identity's container. And the hook no longer checks that focus stayed
  where it was while an asynchronous fallback ran, because that fallback is
  one of the two removed options. No test covers this path.

#### Failures on the first harness pass

All five were mine, and each is repaired.

| Found by | Defect |
| --- | --- |
| `make lint CHECK=types` | Three uses of two deleted functions were left in the contract package's tests. A direct compile of the web client does not cover that package's tests. |
| `make lint CHECK=scripts` | One optional-chain warning in the new pass. |
| `make frontend-fallow-static` | `DeckFocusPart` in the new `focusTargets.ts` was exported and unused. The guard of §9.15 caught it. |
| `web.workbook` slice | The parked-drafts test builds a stand-in for the incident identity by hand, and it carried the test ID. It now carries the landmark ID. |
| Report builder unit rows | The open deck test's stand-in for the canvas rendered a block's button without its focus key. |

#### Checks

Run IDs are `sel-<step>-20261224b` for the first pass, `…c` for the second
and `…d` for the third, which followed the exploration graph's patterns.

| Check | Result |
| --- | --- |
| First pass: the frontend and frontend-boundary lints, `make source-check` for schema, generated and catalog, the assurance row | Pass |
| First pass: the type and scripts lints, the dead-code gate, `web.workbook`, the Report builder unit rows | Failed on the five defects above |
| First pass: `web.application` 99, `web.networkflow` 66, and 7 rows of four `module.*` owners | Pass |
| Second pass: `make format`; type, scripts, frontend and frontend-boundary lints; generated and catalog source checks; the assurance row; `make frontend-fallow-static` | Pass |
| Second pass, unit slices: `package.ui` 13, `web.workbook` 353, `web.networkflow` 66, `web.application` 99, 3 Report builder rows | Pass |
| Second pass: 3 Network Analysis measurement rows | Pass |
| Second pass, `make browser-e2e`: stateful 59, accessibility 60, functional 466, visual 56 | Pass; no golden changed |
| Third pass: `make format`; type, frontend and frontend-boundary lints; generated source check; `make frontend-fallow-static`; `package.ui` 13 | Pass |
| Third pass: every row that runs a changed Network Analysis test file, 31 of `module.networkflow` and 17 of `web.networkflow` | Pass |
| The source ownership policy row of `web.architecture`, for the two new modules (`sel-ownership-20261224d`) | Pass |
| Six seeded faults in the pass, repeated on its final text | Each fails a seeded test. The first five tests let one through (a word counted for every union that holds it), so a sixth test was added. |
| Seven handlers switched off, one at a time, run directly | Each fails its new unit check |
| The baseline's selector and style scans | No name on no element and none unread on the three surfaces; the style scan lists only the two classes built at run time |

The suites ran because the change removes IDs from the markup of every
surface and replaces the focus fallback that all of them share. No
`make check` or `make ci` was run; the boundary lint that `make check`
runs was run alone.

#### Not covered

- **The two new browser steps had no mutation.** Their rows pass.
- **The dialog close path above** has no test.
- **No seeded review session.** Nothing was looked at by eye; the visual
  suite passes with no golden changed.
- **The pass's limits.** A raw ID in a test, as above. A raw ID that
  production writes: `NoteSourceControl.tsx` passes `note-source-record`
  to its picker, no contract function makes it and no test reads it. A
  test-ID function outside a `*Selectors.ts` module. A type of another
  module with the same words counts as the contract's.

#### Left as found

- The entity row action cell keeps its wrapping `span`, now without an
  attribute, so that the cell's layout does not change.
- `note-source-record`, as above.

### 9.18 WS-2: status and messages, 2026-12-24

Asked: "Start WS-2". The four gaps of WS-2 are built and pass: the filter
editor is placed from its summary inside the workspace (G-6), the Report
builder's header names its save label (G-7), the status strip takes typed
items and runs the confirmation clock (G-8), and the incident directory
states its result in one live region (G-9). The verification also found two
failures of earlier work in rows that no slice had run; both are repaired
here. Nothing is committed.

#### G-6: where the filter editor opens

Before the change, with the editor open (runs `ws2-g6-red-20261224a` and
`…b`, the accessibility row with the new check):

| Size | Editor from its summary | Editor under the strip |
| --- | --- | --- |
| 1440×900 | 452 px away | none |
| 1024×720 | 254 px away | none |
| 768×640 | 60 px away | 25 px |

What was built:

- **A body for the workspace.** Everything above the status strip is one
  element, a subgrid over the workspace's own rows. The rows measure as
  before, and the body ends where the strip starts. What floats over the
  workspace is positioned in the body.
- **The editor is placed from its summary.** It is anchored to the
  `Applied filters` summary with CSS anchor positioning. It opens under the
  summary at its own height. When that does not fit, it takes the side of
  the summary that has more room, is limited to that room, and scrolls
  inside.
- **Deleted:** the fixed-position rule that subtracted the strip's height
  from the window, and its 768 px override. No rule places the editor by the
  strip's height now.
- **The Columns menu** keeps its place: the shared class no longer positions
  a `details`, so the menu's own element does.

The placement was tried first in a scratch page in the pinned Chromium
(153.0.8010.12), which supports anchor positioning, `position-try-order`
and subgrid.

Where the build differs from the gap's wording:

- **The editor may open over its summary.** The gap said under it, limited
  to the room down to the work area's end. At 768×640 the query form leaves
  89 px under the summary, and at 200% zoom none, so "under only" shows a
  sliver of the editor or nothing. This holds until G-14 closes the query
  form to one line in that band.
- **A first design was replaced.** It stretched a frame from the summary to
  the end of a new wrapper row. At 200% zoom the query form overflowed that
  row onto the strip and the frame had no height (run
  `ws2-g6-green-20261224a`). The subgrid body keeps the workspace's track
  sizing unchanged.
- **The gap's compatibility note is out of date.** At 1024×720 the open
  editor no longer lies over the read-only box of N-3; it lies over the
  first row of the query form's fields, under its summary.

The check, in `expectNetworkAnalysisChromeGeometry`, runs with the editor
open at 1440×900, 1024×720, 768×640, 200% zoom and 768×640 with text
spacing. It asserts that the editor starts or ends within 8 px of its
summary, that none of it lies under the strip, and that it shows at least
96 px of itself, or all of itself when it is shorter. The helper scrolls
the open editor into view before it measures, because at 200% zoom the
summary is below the fold.

#### G-7: the deck's save label

- **Built:** the header reads `Deck Saved`, `Deck Syncing` or
  `Deck Conflict`. The word and the label share one element; the label's
  own element keeps its test ID, text and `data-save-state`.
- **Checks:** a unit check in the registered save-state title of
  `OpenDeck.test.tsx`. In the lost-connection browser row the header reads
  `Deck Syncing` while the strip reads `Saved`. In the stateful extension
  row, with a record write held in flight and a seeded deck open, the
  header reads `Deck Saved` and the strip `Syncing`. Both browser checks
  failed before the change (runs `ws2-g7-red-rb-20261224a` and
  `ws2-g7-red-ext-20261224a`).
- **Guides:** the analyst guide (§6) and the source guides of
  `reportBuilder/deck` and `reportBuilder/model`.

#### G-8: typed status and the confirmation clock

- **The contract.** `shared/WorkspaceStatusLine.tsx` defines
  `WorkspaceStatusItem` (a state, a confirmation with `onDismiss`, or an
  error, each with its text), `WorkspaceStatus` (the items and an optional
  test ID) and `WorkspaceStatusStrip`, the type of the `statusStrip`
  property of Network Analysis, the Report builder and the workbook's
  surface presentation. A workspace passes no markup.
- **The line.** States and confirmations share one polite live region,
  joined by ` · `. Each error is an alert after it, with the `Error:`
  prefix it had. The strip's own style shortens the line with an ellipsis;
  nothing else shortens it.
- **The clock.** A confirmation runs `useTransientMessageController`:
  5,000 ms of visible time, held while the pointer rests on it, then
  `onDismiss`, and the owner clears its text. The hook, its test, its
  catalog row, its ownership entries and its guide lines are restored from
  commit `41199e16f`.
- **Network Analysis** builds items: the table count or load state; a
  confirmation from the table operation's notice or the workspace's
  message; the workspace's state; the import message; an error.
  `statusParts`, the markup and `data-network-flow-state` are deleted. The
  table controller gained `dismissNotice`.
- **The Report builder** passes no status.

What an analyst sees change:

- **Confirmations leave.** `delete-me was deleted.`, `The table was
  renamed.`, `The table name is unchanged.`, `A Network Flow table was
  deleted.` and `Network Analysis data changed.` leave after five seconds.
  Before, each stayed until another replaced it. The last two report
  another analyst's change; the graph, the import preview and the indicator
  link each keep their own stale state, so the message is not the cue for
  stale data.
- **A failed refresh after a finished operation** reads as a state of its
  own, `Completed; current table metadata could not be refreshed.`, and
  stays while it is true. It was a suffix of the notice.

Checks: three unit titles for the line; the soft-delete browser row, on
Playwright's virtual clock, sees the confirmation stay for 6 s under the
pointer and leave 5.1 s after the pointer moves away, with the status text
assertion of §8 unchanged; the navigation row reads the state's text where
it read the deleted attribute.

#### G-9: one live region for the directory's result

- **Counted first:** two live regions held `Loaded 100 incidents; more
  available.`: the landing's visible status and a hidden one in the
  directory's shell (unit check; browser run `ws2-g9-red-20261224a`
  counted 2).
- **Built:** the landing owns the directory's status.
  `IncidentDirectoryShell` has no `statusText` and no region. The text
  that `App.tsx` computes is deployment administration's alone, and
  `App.tsx` no longer imports `incidentDirectoryStatusText`.
- **Checks:** the unit title that loads more incidents counts one region
  after the load and after `Load more incidents`; the directory's
  accessibility row counts one after the load. The browser has no flow
  with a second page of incidents, so "after `Load more incidents`" is a
  unit check only.

#### Two failures of earlier work

Both were in rows of `make check` that no slice of the work that caused
them had run.

| Row | Failing since | Cause | Repair |
| --- | --- | --- | --- |
| `module.workbook.frontend_unit.verify_save_state_presentation_derives_one_prima_cad2a59be9` | Commit `41199e16f`, which is pushed. | The status strip fix of §7 set the strip's least size as `minHeight`. The test reads `minBlockSize`. No workbook unit row ran after that fix. | `statusStripStyle` uses `minBlockSize`. |
| `package.protocol_ts.boundary_support.browser_bundle_excludes_protected_audit_and_revi_13733d4a6b` | WS-1 (§9.14), uncommitted. | The two test-only functions deleted from `networkFlowContractAdapter.ts` were the last production use of the generated `network-flow-descriptor.ts`. The bundle check expects each module of a fixed list in the production bundle. | The list no longer names the descriptor. Production takes a profile's contract major from the extension client-support registry. |

Left by the second repair: `network-flow-descriptor.ts` was still generated
and exported by the Network Flow entry point, and only a compile check and
two tests read it. It was put to the maintainer and is removed on the
answer "Remove it" (§9.19).

#### Checks

Run IDs are `ws2-<step>-20261224e` unless a row names another.

| Check | Result |
| --- | --- |
| G-6: the accessibility row with the new check, before the change | Failed as intended, with the values above |
| G-6: the same row on the final files (`ws2-g6-green-20261224c`) | Pass |
| G-7: the unit check and both browser rows, before the change | Failed as intended |
| G-9: the unit check and the directory's accessibility row, before the change | Failed as intended: two regions |
| Seeded faults, run directly: the pointer hold removed; the clock switched off | Each fails the status line's unit check |
| Seeded faults in a harness run (`ws2-mut-20261224a`): the editor's fallbacks removed; the clock switched off | The accessibility row fails, with the editor 83 px from its summary at 1440×900; the soft-delete row fails, with the confirmation still shown |
| `make format`, `make generate`; type, frontend and frontend-boundary lints; generated and catalog source checks | Pass |
| `make frontend-fallow-static` | Pass; the restored hook has a production user |
| `make test-slice AFFECTED=check` over the workstream's 29 changed paths | 542 passed, 1 failed: the bundle row above |
| `make lint CHECK=scripts` and the 8 rows of `package.protocol_ts`, after the repair (`ws2-reach-20261224a`) | Pass |
| `make browser-e2e`: accessibility 60, stateful 59, functional 466 | Pass |
| Visual suite before the refresh | 10 captures differed, all intended: nine Report builder captures in one 35×11 px box of the header, the word `Deck`; and `network-flow-analysis-narrow-query-controls`, the editor under its summary |
| Refresh (`ws2-visual-update-20261224a`), goldens copied first | Replaced exactly those 10 goldens and their 10 manifest digests |
| Visual suite, twice after the refresh (`ws2-visual-20261224f`, `…g`) | 56 passed in each |
| Generated and catalog source checks again, then `make check` (`ws2-check-20261224a`) | Pass; 2,085 rows passed |
| The 45 `ci`-only rows that the change reaches and no run above held, by owner (`ws2-cionly-<owner>-20261224a`): browser support rows, packaged-server process rows and `ci`-only unit rows of 12 owners | Pass |
| `make lint-markdown` | Pass |

The three browser suites ran because the workstream changes live regions
and the strip's contract on every surface, and the plan puts the
accessibility suite in every run of WS-2. `make check` ran because two of
its rows had been broken by earlier work without a slice noticing, so the
slices alone were not enough evidence. For the same reason the 45
`ci`-only rows were taken from `make test-affected TARGET=ci` over the
workstream's 46 changed paths. No `make ci` was run; the 18 operations
that `ci` always runs, which this change does not reach, were not run.

#### Not covered

- **Other confirmations leaving.** The browser check times the delete
  notice. The rename notices and the two messages about another analyst's
  change go through the same item and were not timed in a browser.
- **Pauses other than the pointer.** The hook's own tests cover focus and a
  hidden document. The status line has nothing that takes focus, so focus
  cannot rest in a confirmation.
- **An error beside a state on Network Analysis** is covered by the line's
  unit test; no browser row shows one.
- **Which side the editor takes** at each size was not measured on the
  final files. The check asserts that it touches its summary; the one
  capture shows it under the summary at 1024×720 with no filter.
- **No seeded review session.** Nothing was looked at by eye except the 10
  differing captures.

#### Left as found

- The strip's own `Saved` has no name, as G-7's limit says.
- With the editor open under its summary, it covers the query form's
  fields below it until it is closed.
- `network-flow-descriptor.ts`, as above; removed since (§9.19).

### 9.19 The unused Network Flow descriptor removed, 2026-12-24

Asked: "Remove it". `packages/protocol-ts/src/generated/network-flow-descriptor.ts`
held the profile's ID and contract major. Since §9.14 no production code
read it, and §9.18 found that only a compile check and two tests did. It
is removed at its source. Nothing is committed.

| Where | Change |
| --- | --- |
| `tools/protocol-ts/generate-protocol-types.mjs` | No longer writes the file, and names it among its obsolete outputs, so `make generate` deletes it in any tree that still has it. The generator still requires the Network Flow index to name its profile, which the descriptor's construction used to check. |
| `contracts/protocol-ts/frontend-entrypoints.v2.json` | The module leaves the allowlist of `@cartulary/protocol-ts/network-flow`. |
| `tools/frontend_import_boundaries.json` | The restricted-import entry for the module is gone. |
| `tools/reference-pack-modules/product-generation.json` | The file leaves the protocol outputs. |
| `protocol-ts-browser-artifact-reachability.mjs` | The module joins the removed generated modules, so a bundle that holds it fails the check. The comment that §9.18 added to the list of runtime modules is gone with its reason. |
| `packages/protocol-ts/src/entrypoints/network-flow.ts` | No import and no export of `networkFlowContractDescriptor`. |
| The entry point's compile check and two tests | They no longer read the descriptor. One test names the profile by its ID where it read the descriptor's. No test title changed. |

The form follows the two generated modules retired before it,
`protocol-validators.ts` and `view-schema-source-validator.ts`: an entry
in the generator's obsolete outputs and one in the bundle check's removed
modules.

Compatibility: `@cartulary/protocol-ts/network-flow` no longer exports
`networkFlowContractDescriptor`. The client takes a profile's contract
major from the generated extension client-support registry, as it did.
No specification names the module.

#### Checks

| Check | Result |
| --- | --- |
| `make format`, `make generate` | Pass; the generator deleted the file and changed no other generated file |
| Type, frontend, frontend-boundary and scripts lints | Pass |
| `make source-check` for generated, schema and catalog | Pass |
| `make frontend-fallow-static` (`desc-fallow-20261224a`) | Pass |
| `make test-slice AFFECTED=check` over the 10 changed paths (`desc-affected-20261224a`) | 772 passed, with the bundle row and the protocol package's rows among them |
| 86 `ci`-only rows by owner (`desc-cionly-<owner>-20261224a`): the 33 Network Analysis rows, and every unit and process row of 11 other owners that the change reaches | Pass |
| `make lint-markdown` | Pass |

Not run: the 569 `ci`-only browser rows of other owners. The planner
reaches them through the shared bundle, and none of them loads the Network
Flow chunk; the type lint proves that nothing imports the removed export.
No `make ci` was run.

### 9.20 WS-3: lists, 2026-12-24

Asked: "Start WS-3". The three gaps of WS-3 are built and pass: one paging
control draws the paging of every paged list in the three areas and of
Commands (G-10), every stored timestamp reaches text through a shared part
and a lint rule keeps it so (G-11), and one function joins a count to its
noun (G-30). Nothing is committed. Run IDs carry the UTC date, 2026-12-25.

#### G-10: one paging control

`apps/web/src/shared/ListPaging.tsx` is the control of Design §12.8. It
takes whether the result has another page, the position text, a `Next`
command, an optional `Previous` command, the list's own commands as
children, and a function that focuses the list.

- **Drawn only while paged.** `Previous`, the position and `Next` are drawn
  only while the result has a previous or a next page. The list's own
  commands are drawn either way. With no paging and no command of its own
  the control renders nothing.
- **A command with no page in its direction stays,** marked unavailable with
  `aria-disabled`, so it keeps focus. A press on it does nothing.
- **Focus.** When the paging goes away while one of its commands holds
  focus, focus moves to the list. Focus that the user moved elsewhere stays
  there. The rule does not depend on a blur event at removal: a blur that
  names no new target does not end the hold.
- **`indexPaging`** derives the same props from a page index and a page
  count, for lists whose page count is known.

The sites, each of which built its own `nav` before:

| Site | Before | Now |
| --- | --- | --- |
| Network Analysis result pager (`NetworkFlowQueryPagination`): rows, rejected rows, seeded results, the contributor drawer | `Previous` and `Next` always drawn; one status text, `Page N · progress` or `No page displayed` | Paging only past one page; the position `Page N` is its own element; the `page-status` element holds progress and notices only. `Refresh page` and the recovery command are the list's own and stay. |
| Graph view, vertices and edges (`BoundedGraphNavigation`, deleted) | `vertices 1/3` with `Previous` and `Next`, drawn past the render limit | `Vertices page 1 of 3` |
| Saved graphs, vertices and edges (`BoundedPager`, deleted) | `vertices  Page 1 of 1  Previous  Next`, always drawn | The list's name stays; paging beside it only past one page |
| Saved graph contributors | `Page N · up to 100 contributors`, `Restart contributors`, `Next contributors` | Forward only: `Page N` and `Next` only when there is another page; `Restart contributors` stays |
| Deployment audit | `Previous page`, `Next page`; `Page 1: N events. More events available.` | `Previous`, `Page N`, `Next`; `N events.` |
| Membership audit | The same, and a paragraph about pages under every result | As the deployment audit; the paragraph is gone, and its retention note shows only where `Previous` can no longer go back |
| Memberships | `First page`, `Previous page`, `Next page`; `Page 1: N members. End of the current results.` | `Previous`, `Page N`, `Next`; `N members.` |
| Commands | `Previous commands`, `Next commands`; `21 commands. Page 1 of 2.` | `Previous`, `Page 1 of 2`, `Next` in a `Command pages` navigation; `21 commands.` |

Decisions taken inside the work:

- **The commands are named `Previous` and `Next` everywhere.** The
  navigation's accessible name says what they page. Each site keeps the
  name it had; Commands gains `Command pages`.
- **A page sentence states the count only.** The position is the pager's,
  and "more available" is the drawn `Next`.
- **`First page` is a list's own command and shows only past page one.** In
  the three administration panels it runs the same read as `Refresh`, so on
  page one it was a second `Refresh`. `Reload first page` after a rejected
  cursor is unchanged.
- **"up to 100 contributors" is dropped.** It described the request, not
  the result.
- **Commands is converted.** Its state fits `indexPaging` with no second
  mode.
- **Network Analysis grids take a focus port,** a ref that the grid fills
  with a function focusing its root. Tables and lists elsewhere take
  `tabIndex={-1}` and a ref.
- **Two selector names are deleted,** `page-previous` and `page-next`. Tests
  reach the commands by role.

Not converted, and why:

- **The time-bucket commands** of the graph view and of Saved graphs
  (`Previous bucket`, `Next bucket`) step through the time buckets of one
  result. They are not a list read in pages.
- **The saved-view popover,** which OS-2 leaves out.

Where the build differs from the gap's wording:

- **"Pages forward and back by keyboard."** The browser rows page by click.
  No row presses a key on a paging command; the commands are native
  buttons.
- **Focus in a browser** is proved on the three Network Analysis result
  pagers (rows, diagnostics, contributors), where a patched response makes
  the paging go away under the pressed command. For the administration
  panels, the graph lists and Commands it rests on the shared part's unit
  test and on each site's ref.

#### G-11: timestamps

| Site | Before | Now |
| --- | --- | --- |
| Reference packs, `Current verification` | `2026-09-07T12:00:00Z` | `2026-09-07 12:00:00 UTC` |
| Deployment users, enterprise bindings, `Created` and `last authenticated` | The stored value | `ListTimestamp` |
| Incident summary, `Closed at` | The stored value | `ListTimestamp`; the capture marker moved from the cell to the element |
| Imports, committed sources, `Applied` | The stored value | `ListTimestamp` |
| Indicator lifecycle intervals (2) and observation details (2), in the workbook | The stored value as bare text | `RecordTimestamp`: the complete value, in a `time` element |

`RecordTimestamp` is new in `shared/listTimestamp.tsx`. It is the part for
a place where the record is inspected, which Design says shows the complete
value.

The lint rule is `frontend-runtime-stored-timestamp-text`, in
`make lint CHECK=frontend-boundary`. It fails when a JSX text child is a
property whose name ends in `_at`: bare, or as a branch of `?:`, an operand
of `??`, `||` or `+`, the right side of `&&`, or a span of a template
literal. A call, an element and an attribute are not entered, so
`<ListTimestamp value={…} />` and `format(…)` pass. The policy key is
`stored_timestamp_text_checks` in `tools/frontend_import_boundaries.json`,
and its shape is in `check-json-shapes.mjs`. No `CHECK` value is added, so
the harness specification is unchanged.

On the tree the rule reported one site the trace had missed, `resolved_at`
in `ObservationDetails.tsx`, which is fixed.

Limit: a value that reaches the text through a variable, a function result
or an array is not seen. `CommittedSourcesPanel.tsx` shows `committed_at`
that way in its detail rows, where the complete value is right.

#### G-30: counts

`countNoun(count, singular, plural)` in `apps/web/src/shared/countNoun.ts`
returns the number with its noun. It has 31 uses in 16 files: 30 in the
three areas and Imports, and one in Commands. The local helper of
`OpenDeck.tsx` is deleted. The forms that put a fixed plural after the
number were wrong for one: the graph view read `1 tables`, `1 edges` and
`1 rows`, and the export progress read `0 of 1 slides drawn`.

Left as they are: sentences whose number is a fixed limit above one, such
as "A map holds at most 50 events."

#### Found by the checks

- **The shape check did not know the new policy key.** The first affected
  run passed its 681 rows and failed the JSON shape unit. I had not run
  `make source-check CHECK=schema` after a structured-input change. The
  shape is added, and two seeded faults (a wrong type, an unknown key) fail
  it.
- **Saved graphs lost its list names.** The deleted pager also carried each
  list's name, so a one-page result drew two unnamed lists run together.
  The visual review caught it. The name now stays outside the paging, and
  the saved graph browser test asserts both names.
- **The `Closed at` capture marker.** The marker sat on the cell, and the
  capture normalization refuses a marked element that has a child element.
  The marker is now on the `time` element, as on the other list timestamps.
- **My new browser step read the wrong field** of the response it patches
  (`data.meta.paging`, not `data.paging`). Corrected.
- **A seeded fault survived the first focus test.** Taking focus from
  wherever it was passed, because the test's "focus elsewhere" case also
  ended the hold. Two cases were added, and that fault now fails.
- **The export test's first form could not show its progress.** A start
  that reports two slides followed by a poll that reports one is refused as
  a regressing job. The test's deck has one slide from the start.

#### Goldens

The visual suite differed in 40 captures of 7 rows. I looked at every one
before the refresh. The refresh replaced exactly those 40, with the goldens
copied first.

| Captures | What changed |
| --- | --- |
| 8 `reference-pack-*` | `Current verification` in the list form |
| 4 Network Analysis result captures | `Previous`, `Page 1` and `Next` are gone from a one-page result; `Refresh page` stays |
| `network-flow-analysis-graph-contributors` | `1 edge`; the drawer's paging is gone, and one more row shows |
| 2 saved graph captures | `1 edge`; the paging beside each list's name is gone |
| 5 `administrative-audit-*` | The count-only sentence; no paging on one page; `Previous`, `Page 2`, `Next`, `First page` on page two |
| 10 `membership-audit-*` | The same, and the paragraph about pages is gone |
| 10 `membership-management-*` | `1 member.`; the three paging buttons are gone on one page |

Content under a removed pager or paragraph sits higher by its height, and a
capture that scrolls to its subject shows more above it. No other
difference was found.

#### Verification

| Check | Result |
| --- | --- |
| The six gap checks before any source change (`ws3-red-…-20261225a`) | Failed as intended |
| Seeded faults, run directly: paging always drawn; no focus move; an unavailable command acts; focus taken from elsewhere; a blur always ends the hold; a wrong number in `countNoun`; the lint rule unwired; the lint's `&&` branch off; the export sentence's fix off | Each fails a test |
| The focus move switched off, in a browser (`ws3-pagination-mut-20261225f`) | The pagination row fails at its grid-focus check |
| `make format`, `make generate`; type, frontend, frontend-boundary and scripts lints | Pass |
| `make source-check` for schema, generated and catalog; `make frontend-fallow-static` | Pass |
| The boundary lint's assurance row (`ws3-arch-20261225j`) | Pass |
| `make test-slice AFFECTED=check` over the changed paths (`ws3-affected-20261225a`) | 681 rows passed; the run failed on the shape unit, since repaired. 29 rows over the shape module then passed (`ws3-shape-20261225a`). |
| Accessibility, functional and stateful suites (`ws3-<suite>-20261225a`) | 60 and 466 passed. Stateful: 58 passed and 1 failed on my new step, which passes after its repair (`ws3-pagination-20261225e`). |
| Visual suite before the refresh (`ws3-visual-20261225g`) | 40 captures differed, all reviewed; the `lifecycle` row also failed on the capture marker, since repaired |
| Visual suite, twice after the refresh (`ws3-visual-pass1-20261225i`, `…pass2…`) | 56 passed in each |
| After the last source edits, by owner: `web.networkflow` 66, `module.networkflow` 160, `web.application` 103, `module.incidents` 86, five `web.design` rows, `module.reportcomposition` 98 | Pass |
| 76 `ci` rows the change reaches that no earlier run of this workstream held, by owner (`ws3-cionly-<owner>-20261225k`) | Pass |
| `make lint-markdown` | Pass |

The planner reaches 1,333 `ci` rows from the changed paths. The runs above
passed 1,257 of them, and the last row of the table is the other 76.

I ran the suites because the change replaces the paging of every paged
list in the three areas and of Commands, and removes paging from one-page
results that many captures show.

Not run:

- **`make check` and `make ci`.**
- **The three suites after four later edits:** the saved graph list names,
  the `Closed at` marker, the repair of my browser step, and the export
  sentence. The owner slices of those edits ran after them.
- **A seeded review session.** I looked at the 40 differing captures only.

#### Found outside the slice

Recorded as F-22 and F-23 in §9.2 and not fixed:

- **Eight workbook pagers build their own `Previous` and `Next`.** They are
  outside the three areas. Whether each draws paging on a one-page result
  is not read.
- **Committed sources in Imports pages forward only.** `Next sources`
  replaces the list with the next page, with no way back and no position.
  Design §12.8 asks for `Previous` where a result has a previous page.

Since §9.21 both are in the plan, as G-35 and G-36. Reading the sites
corrected both statements above: seven of the eight are lists read in pages,
and `Back to sources` is a way back to the first page.

### 9.21 The pagers outside WS-3 joined, 2026-12-25

The maintainer answered "Add them" to whether the nine pagers that WS-3
found outside its three areas join the plan as a new gap. Each site was read
in source before it was placed. No code changed, and nothing was run but
read-only searches and `make lint-markdown`.

**What the reading changed.**

- Two gaps, not one. Committed sources needs a decision and the workbook
  lists do not, and a decision-gated gap does not start without its
  decision (§9.6). G-35 holds the workbook lists and G-36 Committed sources.
- F-22 is seven lists, not eight. `WorkbookSameFieldConflictResolver.tsx`
  steps through the conflicts of one paste, one at a time, with a tab for
  each, and draws its navigator only for more than one conflict. Core 03
  calls it a navigator. It is not a list read in pages and is left out
  (§9.7), with Find, the builder's step tools and the time-bucket commands.
- F-23 said there was no way back. There is one: on a later page `Back to
  sources` drops the cursor and shows the first page. What is missing is
  the page before, a position, and the place after a source is opened.
- Three of the seven carry their own code to keep focus on a pressed
  command, and four others disable a command natively under focus (F-24).
  This is the stronger reason for G-35 than the one-page rule.
- Eight owners keep their own list of earlier cursors (F-25). It is
  recorded and not planned (§9.7).

**The seven lists of G-35.**

| List | File | Commands | Drawn on one page | Unavailable command | Position today |
| --- | --- | --- | --- | --- | --- |
| Batch record choices | `workbook/components/WorkbookBatchRecordChoices.tsx` | `Previous records`, `Next records` | Yes | Disabled natively | None |
| Candidate browsing | `workbook/components/WorkbookCandidateBrowsing.tsx` | `First`, `Previous`, `Next`, `Refresh`, `Retry candidates` | Yes | Disabled natively unless it is the pressed one | `Page N: M candidates; more available.` |
| Reference control | `workbook/components/WorkbookReferenceControl.tsx` | `First`, `Previous`, `Next` | Yes | Disabled natively unless it is the pressed one | The same sentence |
| Duplicates | `workbook/features/entities/useEntityWorkbookInspectorComposition.tsx` | `Previous duplicates`, `Next duplicates`, `Retry duplicate read`, `Restart duplicate search` | Yes | `aria-disabled` | `N duplicates on this page. More duplicates are available.` |
| Replacements | `workbook/timeline/actions/TimelineSupersessionEditor.tsx` | `Previous replacements`, `Next replacements`, `Retry replacements` | Yes | Disabled natively | None |
| Linked Evidence | `workbook/timeline/components/TimelineEvidencePanel.tsx` | `Previous evidence`, `Next evidence` | No | Disabled natively | The range shown and the total, as `first–last of total` |
| Mention targets | `workbook/timeline/components/TimelineMentionActionControls.tsx` | `Previous targets`, `Next targets`, `Retry target read`, `Restart target discovery` | `Previous` yes; `Next` no | `Previous` disabled natively; `Next` `aria-disabled` | `N targets on this page. More targets are available.` |

Candidate browsing is mounted twice, in the authoring reference picker and
in Assessment discovery, and the reference control three times, in the grid
editor, the inspector editor and the coordination bindings. Duplicates and
mention targets read from one hook, `useWorkbookEntityCandidates`.

**Tests that read these commands.** 12 unit test files and 5 browser test
files (`authoring-candidates`, `evidence.metadata`,
`mentions.discovery-recovery`, `reference-multiple` and
`workbook-editing.a11y`). No test file reads `Previous records`, `Previous
duplicates`, `Next duplicates`, `Previous replacements`, `Previous evidence`,
`Previous targets` or `Next sources`. So going back is untested at five of
the seven lists, and Committed sources' paging has no test. The count is
from a text search, not a run.

**The shared part as it stands.** `ListPaging` takes whether the result is
paged, a position, the two commands and the list's own commands as
children. It has no busy state and no description for a command. Whether a
site needs either is decided at the site, and a need goes into the part.

**Counts.** The plan has 36 gaps, G-1 to G-36, in 13 workstreams, and 13
decisions. WS-8 holds four gaps. G-36 waited for D-13, which the maintainer
answered on 2026-12-25 ("Load more"); neither gap now waits for anything
but its place in the order.

**Not read.**

- What the focus code of F-24 does for `Retry` at each of the three sites.
- Whether each of the seven lists has an element that can take focus when
  its paging leaves.
- Which captures show one of the seven pagers.
- Saved-view discovery's list of earlier cursors.
- Whether a record-scoped list of committed sources can exceed one page.

### 9.22 WS-4: grids, 2026-12-25

Asked: "Start WS-4". The six gaps of WS-4 are built and pass: a grid that
never edits says so in its description and draws nothing over its rows
(G-12), the Network Analysis grids declare their frame once (G-13), the
rows view keeps its header and three rows at every supported size (G-14),
each view has one primary command (G-15), a workbook cell editor is named by
its field and row (G-16), and Saved graphs sits inside the workspace's
margins (G-29). Nothing is committed. Run IDs carry the date 2026-12-25.

#### G-12: a grid that never edits

- **Adapter.** An extension grid takes a required `readOnlyDescription` and
  no interaction mode. Its capabilities carry `interactionMode: null`, and
  the resolver refuses an extension grid without a description. The
  operational state plane draws no interaction state for a null mode. The
  description is the first part of the grid's `aria-description`.
- **A grid whose editing is suspended is unchanged.** A view-schema grid
  keeps its mode and its label, such as `Closed, read-only`.
- **Network Analysis.** `networkFlowGridDeclarations` holds the description
  of each of the four grids. The bordered box is gone from all four.

The criterion's third part, that a closed incident's Timeline still shows
its label, has no new check and no browser check. It rests on two older
adapter unit tests, which render a view-schema grid in the `read_only` mode
in production and in the test twin and find `Closed, read-only`, and on no
workbook golden having changed.

#### G-13: the frame is declared once

`NetworkFlowGridFrame` draws every Network Analysis grid from one
declaration per schema: the name, the read-only description, whether the
rows carry a source row number, and the viewport's test ID. The gutter is
one constant. `GridRowGutter` gains `accessibleLabel`, so the header shows
the adapter's `Row` and is named `Source row`.

- **The grep of the criterion** now reads `accessibleLabel: "Source row"`
  and finds one production place. `label: "Source row"` remains only in an
  adapter test that covers a labelled gutter.
- **Under text spacing** the header's label is checked in the accessibility
  row. A gutter narrowed to 44 px passes at rest and fails that assertion.
- **Limit.** The gutter's width and least width, 64 and 56 px, are the
  frame's constants. They equal the contract's values for that column and
  are not read from it.

#### G-14: the rows floor

- **One body.** The workspace body is a subgrid of the workspace's rows.
  The query band and the work area are its two rows, in one column.
- **The band.** `NetworkFlowQueryBand` draws a first row that names the
  applied query, and the fields below it. The accepted and the rejected
  controls both use it.
- **Collapsed** below 1024 px of width or 720 px of height, from the layout
  tokens: the fields are hidden and the first row gains the command
  `Query controls`. Opened, the fields lie over the grid and take none of
  its block size. An accepted `Apply query` closes them and returns focus to
  the command; a refused one leaves them open. Escape closes them and
  returns focus.
- **The grid has no least block size of its own.** The adapter's 176 px
  floor is removed, so a grid is sized by its area and cannot run under the
  status strip (N-11).
- **The rows and the rejected panel lost their header row,** which repeated
  the table's name and counts from the line above. The link commands moved
  into the grid's toolbar, and the note on the counters is the rows panel's
  first line. WS-0 measured that header at 161 px at 768×640.

Measured with one table by a temporary probe in the browser row, since
removed (`ws4-cisco-probe-20261225a` to `c`), as the top and the block size
of the rows area:

| Window | Form | Top | Block size |
| --- | --- | --- | --- |
| 1440×900 | Full | 426 | 401 |
| 1280×900 | Full | 444 | 383 |
| 1024×900 | Full | 473 | 354 |
| 1024×720 | Full | 473 | 174 |
| 1280×640 | Collapsed | 331 | 236 |
| 1024×640 | Collapsed | 361 | 206 |
| 768×720 | Collapsed | 405 | 242 |
| 768×640 | Collapsed | 405 | 162 |

Decisions taken inside the work:

- **The rule is by size class, not by measured room.** OS-4 speaks of the
  controls leaving "less block size than that". With the full form a 640 px
  window leaves about 124 px even at 1280 px of width, so every window
  below 720 px collapses. Below 1024 px of width the form collapses in a
  tall window too, where it might fit. Measuring the room in script and
  collapsing only when squeezed is the alternative; it was not built,
  because the form would then open and close as content above it wraps.
- **Collapsed, the scope sentence is hidden.** The first row then holds the
  applied-query state, `Applied filters` and the command.
- **The command is named `Query controls`,** as the workbook's is.

#### G-15: one primary command

The header's `Import NetFlow CSV` is secondary in every state. The gap said
it stays primary in the empty state. The empty state already draws its own
primary `Import NetFlow CSV`, so a primary header command made two there.
The counts are checked in the empty state, on the rows view, on the graph
view and on Saved graphs.

#### G-16: editor names

`workbookCellEditorName(fieldLabel, savedRowName)` in
`workbook/models/workbookGridState.ts` returns `<field>, <row>`, with
`new row` for the insertion row. Its callers:

- **Timeline:** `timelineCellEditorName`, which keeps its shortened synopsis
  and its `Timeline row` fallback.
- **Generic and entity surfaces:** the grid editor adapter takes a required
  `rowName` and names the scalar and the reference editor with it.
- **The new-row controls** of both surfaces.

A saved row's name is its preferred label field, or `<view title> row`
when it has none, so no name holds a record identifier. The grid geometry
row asserts the names on Timeline, Hosts, Notes and Findings, and the name
of every new-row control. Other generic views share the adapter and are not
asserted one by one. The function has no unit test of its own.

#### G-29: Saved graphs in the frame

- **Margin.** The view's panel takes the padding the other two views have,
  and its sentence on saved queries is a band note like theirs.
- **One line.** A vertex or an edge entry is one line with an ellipsis and
  its complete text as its title. The cause of the four-line entry was the
  object list's own wrapping rule, which is removed.
- **Edge columns** are at least 40rem, so an IPv4 edge label is whole and a
  lone edge takes the row.

The gap said no golden shows Saved graphs. Two do
(`network-flow-analysis-saved-graph-result` and
`…-compact-saved-graphs`), so none was added.

#### Found by the checks

- **The seeded results panel put its heading in the growing row.** Its
  two-row panel style has three children. The grid's old 176 px floor hid
  that; without it the heading took the room and left about 200 px empty
  above the grid. The visual review caught it. The panel now uses the
  three-row style of the rows panel.
- **A lone edge entry was cut beside an empty column.** The first column
  width, 26rem, kept a second empty column at 1440 px. The visual review
  caught it.
- **The band and the work area landed in two columns,** because two items
  placed by row alone do not share a column. Both now name column one. A
  probe of the layout showed it.
- **An older functional test asserted a primary header command** in the
  empty state. It now asserts the one primary command and the header's
  secondary tone.
- **An older unit test counted the table's name three times.** The third
  was the rows panel's header row. Its row belongs to `module.networkflow`,
  so the `web.networkflow` slice had not run it; the owner slice did. It
  expects two now.
- **Two helpers of mine measured nothing or too much.** The rows helper
  found no rows, because the grid library's rows have no box; it now
  measures each row by its first cell. The one-line helper counted boxes
  and now counts text lines.
- **The wrap fault survived three times:** the fixture's labels are short,
  one rerun reused a run ID and did not run, and the shared button is
  `nowrap` by itself. The helper now squeezes one entry to 6rem, and the
  fault restores the committed wrapping rule.
- **A new unit test found two commands,** because its file had no cleanup
  between tests. `afterEach(cleanup)` is added.
- **The formatter's rewrap of a moved sentence** tripped the semicolon
  lint. The sentence is one template literal now.

Checks for G-12, G-13, G-14 and G-29 were written with their change and
proved by seeded faults, not by a failing run first. G-15 and G-16 had a
failing run first.

#### Goldens

The visual suite differed in ten captures of two rows, all Network
Analysis, and in no workbook capture. I looked at every one before the
refresh. The refresh replaced exactly those ten, with the goldens copied
first. Eight are identical to the capture I reviewed; two differ from it in
at most 51 pixels by at most 4 of 765, which is rendering noise.

| Captures | What changed |
| --- | --- |
| The nine full-window captures | The header's import command is secondary |
| `accepted-inspector`, `narrow-query-controls`, `rejected-diagnostics`, `seeded-arrival`, `graph-contributors` | The read-only box is gone from the grid |
| `accepted-inspector`, `narrow-query-controls`, `rejected-diagnostics` | No panel header row; the grid is taller. On the rows view the link command is in the toolbar and the gutter reads `Row` |
| `narrow-query-controls`, `rejected-diagnostics`, `graph-contributors` | The band's first row holds the applied-query state and `Applied filters` |
| `filtered-empty-grid` | The grid alone: 402 px tall where it was 315; the gutter reads `Row` |
| `saved-graph-result`, `compact-saved-graphs`, `delete-dialog` | Saved graphs inside the margin; its sentence is a band; an edge entry is one line |
| `mapping-dialog` | Only the header command |

#### Verification

| Check | Result |
| --- | --- |
| G-15's check before its change (`ws4-cisco-red-20261225a`) | Failed as intended: two primary `Import NetFlow CSV` |
| G-16's check before its change (`ws4-g16-red-20261225a`) | Failed as intended: editors and new-row controls named `… value` |
| Six seeded faults in unit tests, run directly: a mode on a never-editing grid; no description; no gutter name; close without the focus return; an accepted Apply leaves the controls open; the collapse rule without its height condition | Each fails its tests |
| Five seeded faults in a browser: the 176 px floor back (`ws4-mut-floor-…`); the collapse rule off (`ws4-mut-rule-…`); no Saved graphs margin (`ws4-mut-saved-…`); the wrapping rule back (`ws4-mut-wrap-20261225d`); the gutter at 44 px (`ws4-mut-gutter-20261225a`) | Each fails its row |
| `make format`, `make generate`; type, frontend and frontend-boundary lints | Pass |
| `make source-check` for generated and catalog; `make frontend-fallow-static` | Pass |
| Owner slices `package.grid_adapter` and `web.workbook` (`ws4-…-20261225c`), `web.networkflow` (`…20261225d`) | Pass |
| Accessibility, stateful and functional suites (`ws4-<suite>-20261225a`) | 60, 59 and 465 passed; 1 functional row failed on the older assertion and passes after its repair (`ws4-nf-browser-20261225f`) |
| Visual suite before the refresh (`ws4-visual-20261225a`, `…b`) | 54 rows passed; the ten captures differed, all reviewed |
| Owner slice `module.networkflow` (`ws4-module-networkflow-20261225h`) | 159 passed, 1 failed: the older unit test's count, since repaired |
| After the last production edit: `make format`; type, frontend and frontend-boundary lints; `make frontend-fallow-static`; `make source-check` for generated and catalog | Pass |
| Visual suite, twice after the refresh (`ws4-visual-pass1-20261225a`, `…pass2…`) | 56 passed in each |
| After the unit test's repair: `make format`; type and frontend lints | Pass |
| `make test-slice AFFECTED=check` over the 45 changed paths (`ws4-affected-20261225a`) | 609 rows passed, the repaired row among them |
| 47 `ci`-only rows the change reaches that no earlier run of this workstream held, by owner (`ws4-cionly-<owner>-20261225a`) | Pass |
| `make lint-markdown` | Pass |

The planner reaches 1,250 `ci` rows from the changed paths: the 598 of
`check`, which the affected run passed on the final files, and 652 more. Of
those 652, earlier runs of this workstream passed 586, the last row of the
table is 47, and 19 are operations that every `ci` runs whatever changed,
which I did not run.

I ran the suites because the adapter serves every grid: its floor, its
state plane and its test twin changed, and G-16 renames editors on every
generic grid.

Not run or not covered:

- **`make check` and `make ci`.**
- **The accessibility, stateful and functional suites as wholes after four
  later edits:** the seeded panel's rows, the edge columns, the empty-state
  assertion and the gutter check. The Network Analysis owner slice, the
  affected `check` rows and the visual suite ran after them.
- **The graph and rejected views at the compact sizes.** Their query band
  collapses by the same rule; only the rows view has a stated least
  content and a check.
- **A seeded review session.** I looked at the ten differing captures only.

#### Corrections to the plan

- **G-29:** two goldens show Saved graphs; the gap said none.
- **G-14, WS-0's arithmetic:** it left out the paging footer and the
  dependence on width. The table above replaces it.
- **G-15:** the header command is secondary always, not only when a table
  exists.
- **N-10:** the two-line edge entry came from the list's wrapping rule, not
  from the view's place outside the frame.

#### Found outside the slice

Recorded as F-26 in §9.2 and not fixed:

- **The rejected-rows grid clips its first two headers,** `Source ro…` and
  `Source col…`. They are ordinary columns, 88 and 96 px wide by
  `contracts/network-flow/presentation.v3.json`, and the golden showed them
  clipped before this workstream too. A fix changes that contract, not the
  web client.

### 9.23 WS-5: fields and tables, 2026-12-25

Asked: "Start WS-5". The five gaps of WS-5 are built and pass: field groups
and labels come from the control layer and the Security tab's forms are
named (G-17), six hand-built tables share one presentation (G-18), a layout
that changes with the band is a rule (G-19), a field's error waits for input
(G-31), and choosing and submitting a file is one part (G-34). Nothing is
committed. Run IDs carry the date 2026-12-25.

#### G-19: band layouts are rules

Five declarations needed `!important` because an inline style held the same
property. Each layout now lives in the rule, and the inline copy is deleted.

- **Audit workspace.** The two columns of `.aa-workspace` and the menu's
  side border are in `landingAdminLayoutCss`, which `LandingAdminLayout`
  mounts. The band rule that stacks them carries no force.
- **Mapping rows.** `.network-flow-mapping-row` holds the row's whole
  layout, and `mappingRowStyle` is deleted. Its two band rules carry no
  force.
- **Reference pack cells.** The band rule that removed each cell's line is
  gone, because the line is now the row's (G-18).

`git grep '!important'` finds nothing in `app`, `networkFlow`,
`reportBuilder` and `reporting`. The three stacked audit captures and every
mapping capture match their goldens. The reference pack captures all changed
for G-34 and G-18, so they do not show this gap alone.

#### G-18: one table presentation

`apps/web/src/shared/dataTable.ts` holds a class for a table, a class for a
cell with a technical value, and the rules. The application mounts the rules
once. They have no specificity, so a surface's own rule replaces them
without force.

- **Six tables take it:** the incident directory, audit events, an audit
  event's changes, reference pack versions, and the graph's vertices and
  edges.
- **Deleted:** the four sets of table styles of F-9: ten constants of
  `landingAdminStyles.ts`, `cellStyle` and `captionStyle` of the reference
  pack panel, and `dataTableStyle`, `thStyle`, `tdStyle` and `tdMonoStyle`
  of the exploration panel.
- **What a table keeps is layout,** in one-property constants or a rule of
  its surface: a least width (directory, graph tables), fixed columns
  (audit, reference packs), an end-aligned command column, and the graph
  tables' header that stays in view.
- **The rules:** cells have the `sm` padding, start alignment and the
  baseline of their first line. A header cell has the compact-metadata type
  in muted ink. The line between records is the row's. A caption has
  weight 600.

Paint differences, each seen in the reviewed captures:

| Table | Before | Now |
| --- | --- | --- |
| Directory, audit events | Header 0.68rem, uppercase, tracked, subtle ink | 12 px, weight 600, muted ink, sentence case |
| Directory | Cell padding 0.75rem by 0.85rem, 0.84rem muted text, top-aligned | `sm` padding, the surface's text size and ink, baseline-aligned |
| Audit events and changes | Muted cell text, top-aligned | The surface's ink, baseline-aligned |
| Audit changes | No line between change rows | A line under each row |
| Reference pack versions | Header in the body's size and bold; caption weight 700 | Header 12 px, weight 600, muted; caption weight 600 |
| Vertices and edges | 13 px text, `xs` by `sm` padding, top-aligned; header 13 px | 14 px text, `sm` padding, baseline-aligned; header 12 px |

The header type has no uppercase and no tracking because Design's type
tokens have neither.

The criterion's baseline part is checked in the Network Analysis
accessibility row by `expectTableRowsShareBaseline`. With the old top
alignment put back, `Select` sits 9 px below the cell text in the fixture's
two vertex rows and one edge row, and the check fails. With the rule only removed, the check still
passes: the browser's middle alignment also lines up cells of one line, so
the check proves the old state fails and does not prove the rule against
that default.

#### G-17: field groups and labels

The control layer gains two parts that are not controls, marked by their own
attribute as the chip is: a field group (`plain` or `bounded`) and a field
label (`field` or `command`). `FieldGroup` and `FieldLabel` in
`controls.tsx` draw them.

- **Field groups.** The 26 `fieldset` elements of the three areas, in 14
  files, are `FieldGroup`s. The layer removes the browser's frame, margin
  and least width at no specificity. `bounded` draws the hairline boundary:
  `Graph scope`, `Aggregation` and the indicator link's targets take it. A
  `legend` has the compact-metadata type.
- **Deleted resets.** The Report builder's and Network Analysis's own
  resets of the browser's frame, in class rules and inline styles, go with
  them, and `.network-flow-field__label` is deleted.
- **Labels.** `NetworkFlowField` labels its field with `FieldLabel`. `Row
  height`, `Block height` and the incident panel's `Find` take
  `row="command"`, the commands' type.
- **Security tab.** The password form is named by its title, the two TOTP
  forms are named `Begin TOTP enrollment` and `Complete TOTP enrollment`,
  and their section is named by its title. `Current password` is unique
  within each named form.

Checks, in the accessibility rows of Network Analysis, the builder and
authentication:

- **Frames.** `expectFieldGroupBoundariesFromTokens` failed before the
  change on `Graph scope` and `Aggregation`, each with a 2 px groove in
  `rgb(107, 107, 107)` on four sides.
- **Ribbon labels.** With `row="command"` taken off the label, the builder
  row fails on `Block height`, `12px 600` against the commands'
  `13px 600`.
- **Forms.** Before the change the Security tab had three `form` elements
  and none with the form role.

Two things differ from what the gap says. `Dim` and the mark tools are
still tabs with weight 400, so "every item of the ribbon has one font size
and weight" holds for labels and commands only; G-20 makes them toggle
buttons. The filter editor's two groups in the rejected view, `Add error
code` and `Add field key`, lost a browser frame they had on three sides
by default.

#### G-31: a field's error waits for input

The first step sorted the uses of `aria-invalid` in the three areas. A
delegated reader read 40 sites in 19 files from source; nothing was run for
the sort.

- **Wait, 36 sites:** every site in `AccountSecurityPanel`,
  `AccountSettingsPanels`, `AuthGateway`, `DeploymentAuditPanel`,
  `DeploymentUsersPanel`, `IncidentCreationForm`, `IncidentImportPanel`,
  `IncidentLifecyclePanel`, `IncidentMembershipAuditPanel`,
  `IncidentMembershipManagementPanel`, `IncidentMetadataPanel`,
  `IndicatorLinkDialog`, `NetworkFlowQueryControls`, `DeckDialogs` and
  `DeckRow`.
- **Did not wait, corrected:** the save-graph dialog's `Display name`
  (`NetworkFlowSavedGraphPanel`), marked at open.
- **Did not wait, corrected:** the table dialog's field
  (`NetworkFlowTableLifecycle`), marked when another analyst's change or an
  access change asked for a review. A review notice no longer marks the
  field; an error about the typed value still does.
- **Does not wait, left:** `DiagramEditor` marks its text at open when the
  stored Mermaid text is faulty. The stored text was submitted.
- **Does not wait, left:** the mapping panel marks a column's role after
  the analyst chooses the policy that rejects unmapped columns in another
  control. The mark follows the analyst's own choice. Its list of
  requirements is F-29.

The gap says that more than three such sites share one hook. Four did not
wait, but for four different reasons, and the two that changed keep their
state in two different controllers. One hook would have had one real user,
so none was built.

The save-graph dialog:

- **State.** `nameEntered` sits on the controller's operation, because the
  dialog is not remounted between operations. Typing sets it; so does a
  submit of a name that cannot be saved.
- **Submit.** `Save graph` and `Rename graph` stay available for a wrong
  name. Pressing one sends nothing, marks the field, shows what the name
  needs and returns focus to the field. The form is `noValidate`: the
  field's native `required` would otherwise stop the submit before the
  dialog could answer.
- **Tab order.** The command is now the dialog's last stop, where `Close`
  was while the command was unavailable.

#### G-34: choosing and submitting a file

`apps/web/src/shared/FileSubmission.tsx` holds the part. `useFileSubmission`
keeps whether a submission was refused for want of a file; its `take`
returns the file or, with none, marks the chooser and moves focus to it.
`FileChooser` draws the label, the native file input, the chosen file's
name from the form's own state, and the message.

- **The message** is the chooser's description and no live region, as
  Design §12.5 says. Choosing a file clears it.
- **The layer** paints the input's own button as a secondary button at
  rest, hovered, pressed and disabled, under the guard every control's
  pointer states have, and gives the input the focus ring. The input's own
  text is not drawn; the name beside it is the form's.
- **Three forms take it:** Incident import, Reference packs and the Import
  assistant's `Upload and discover`. `Import` and `Upload and discover`
  were unavailable with no file and are available now.

Deleted with it:

- **Incident import:** the `fieldError` state, its `required` event and the
  assertive announcement of the message, and the `Selected:` words in the
  help text.
- **Reference packs:** the native `required`, the unavailable state for no
  file, and the `Selected file:` line.
- **Import assistant:** the `Workbook:` line before a session exists. It
  shows a session's file name as before.
- **Both administration hooks:** their own code that emptied the native
  input when the form dropped its file. The chooser does it.

The gap says the secondary button is drawn "over the native input". I kept
the native input as the one control and had the layer paint its button,
because a second element would need its own focus and name, and the
keyboard checks require the focused element itself to be visible and
ringed. The other three inputs of F-19 are unchanged.

The control-states row samples one pixel inside a fixture chooser's button
at rest, hovered and pressed, and inside a disabled one. The reference pack
row that imports real pack bytes passes with one assertion changed: it finds
the file's name beside the chooser where it found the `Selected file:` line.

#### Found by the checks

- **My baseline probe measured a button's centre.** A probe put into a
  button became a flex item. The probe and the text now share a holder for
  the measurement. The first failing run of that check predates the repair,
  so its 6.1 px is not a measure of the old state; the 9 px above is.
- **The browser's own validation blocked the dialog's answer** in the unit
  test, which led to `noValidate`.
- **An older layer test** requires every pointer-state selector to carry the
  layer's guard. The chooser's rules use that guard and the layer's
  disabled selector.
- **Three older assertions held the old behaviour:** `Rename graph`
  unavailable for a long name, and the `Selected file:` line in a unit test
  and in a browser test. Each is updated.
- **The stacked audit table drew a line under every cell, and the changes
  table's row header turned bold.** Both came from my first table rules and
  showed in the first visual pass. The line moved to the row, which let two
  band rules that worked around it go; the row header rule is deleted.
- **The reference pack hook's focus effect** listed the whole state as a
  dependency only for the emptying it no longer does. It now runs after
  every commit and says why.

#### Goldens

The first visual pass showed 46 captures differing. After the two table
corrections the second showed 44 in 10 rows, and I looked at each, before
beside after.

- **Incident import, 17:** the chooser field; in `required`, the message
  under the chooser and focus on it.
- **Reference packs, 13:** the chooser field, `Import` available, the
  table's header type.
- **Report builder, 8:** `Row height` or `Block height` in the commands'
  type, and `Find` in the incident panel; controls to the right move 2 px.
- **Administrative audit, 3:** header type, row lines in the changes table.
- **Network Analysis, 2:** token frames on `Graph scope` and `Aggregation`
  with the graph tables' new rows; the two frameless groups of the rejected
  view.
- **Directory behind the account menu, 1:** the table's header and cells.

`incident-import-cancel-requested` also differed between the first and the
second pass, in a 4 px band of its progress bar. Both passes after the
refresh match its golden.

`make browser-e2e-visual-update` replaced exactly those 44, by hash against
the copy taken before it. 43 are pixel-equal to the reviewed capture; the
directory capture differs from it in a 2 by 4 px region below the threshold
I measure with.

#### Verification

| Check | Result |
| --- | --- |
| Six browser rows before their change (`ws5-a11y-red-`, `ws5-red-design-`, `ws5-red-auth-`, `ws5-red-imports-`) | Failed as intended on the new assertions |
| Thirteen seeded faults in unit tests: five in the file part, three in the save dialog, one each in the table dialog, the field group, the reference pack form, and two in the layer's chooser rules | Each fails a test |
| Two seeded faults in a browser: top alignment, the ribbon label's row | Each fails its row |
| The baseline rule removed, in a browser | The row passes (see G-18) |
| `make format`, `make generate`; type, frontend and frontend-boundary lints; schema, generated and catalog source checks; `make frontend-fallow-static` | Pass |
| The seven changed browser rows, alone | Pass; the suites below ran them again on the final files |
| `make test-slice AFFECTED=check` over the 63 changed paths (`ws5-affected-1-`) | 727 rows passed |
| 43 `ci`-only rows of 11 owners that are not browser rows | Pass |
| Accessibility, stateful and functional suites | 60, 59 and 466 passed |
| 16 `ci`-only browser support rows of four owners that no suite holds | Pass |
| Visual suite, twice after the refresh (`ws5-visual-3-`, `ws5-visual-4-`) | 56 passed in each |
| `make lint-markdown` | Pass |

I ran the suites because the layer's stylesheet and the table rules load on
every surface. The changed paths reach 601 browser rows that `check` does
not hold: the three suites hold 585 of them, and the other 16 ran by owner.

#### Not covered

- **`make check` and `make ci`** were not run.
- **The three suites ran before the golden refresh.** No source changed
  after them.
- **The chooser in a real form** has no pointer-state sample; the row
  samples a fixture input. Its paint in the forms is in the goldens at rest
  and disabled only.
- **Other browsers.** The chooser's button is painted through a
  pseudo-element; the harness runs Chromium only.
- **The Import assistant after a choice** has no assertion that the message
  goes; the shared part's unit test covers it.
- **No seeded review session:** I looked at the differing captures only.

#### Corrections to the plan

- **G-31:** no shared hook, for the reason above.
- **G-34:** the native input is the control, not a button over it.
- **G-17:** the ribbon's criterion holds for labels and commands until
  G-20.
- **G-17:** the Security tab's forms are named forms, not field groups. A
  named form is a region of its own, and its fields needed no second frame.
- **G-18:** the audit's changes table is a sixth table inside the fifth; it
  gained row lines.

#### Found outside the slice

Recorded as F-27 to F-30 in §9.2 and not fixed:

- **F-27:** the workbook's 49 field sets do not use the layer's field
  group.
- **F-28:** field labels on the three surfaces follow more than one rule,
  so the chooser's label is smaller than its neighbours' on administration
  forms.
- **F-29:** the mapping dialog lists what it requires before any input.
- **F-30:** one of five runs of the builder's visual row lost three
  keyboard moves of a new cover. I did not trace the cause.

### 9.24 WS-10: shell panels, 2026-12-25

Asked: "Start ws10". The two gaps of WS-10 are built and pass: the Security
tab shows what the account's authenticator state calls for (G-32), and the
Controls drawer and the Account settings dialog take their header from one
part, with three cards padded as cards (G-33). Nothing is committed. Run IDs
carry the date 2026-12-25.

#### G-32: the Security tab follows the authenticator state

**The auth owner's rules settle both open questions, so nothing was put to
the maintainer.**

- **Enrolling here:** Core 01 REQ-01-525 asks a session for
  `current_password` and `second_factor` on a TOTP begin only "with one
  existing active TOTP credential". An account with none begins with no
  proof.
- **Password change:** REQ-01-524 asks for `second_factor` only "if the
  current account has one active TOTP credential".
- **The server agrees,** from source: `handleTOTPBegin` checks proofs only
  when the begin replaces an active factor, `validateActiveTOTP` returns
  nothing to check without one, and `buildCredentialStateResource` names the
  three states of REQ-01-523.

**What the plan did not expect.**

- **The request had to change.** The client sent `current_password` on every
  session begin, and the server rejects a present, empty one. A not-enrolled
  account therefore had to type a password the server does not read.
  `beginTotpEnrollment` now takes an optional `activeFactorProof` of password
  and code, and sends neither field without it.
- **The tab must read the state again.** The state was read once, when the
  tab opened. After its own begin or completion the tab kept the old state,
  so the fields would not have followed it. An enrollment that leaves the
  session open now rereads the state.

**What is built.**

- **One table.** `credentialFormsFor` in `accountSecurityModel.ts` maps each
  authenticator state to what the forms ask for: whether they prove the
  active factor, the section's title and the completion field's label. The
  model's `password` and `begin` commands and the panel both read it. A
  fourth state is one more entry.
- **`not_enrolled` and `pending`:** `Password change` has two fields. The
  section is titled `TOTP setup` and holds one command, `Begin TOTP
  enrollment`.
- **`active`:** the five fields of before. The section is titled `TOTP
  replacement`.
- **State not read:** no credential form at all, only `Refresh` and `Sign
  out`. Before, all three forms showed. After a failed reread the forms
  follow the last state read.
- **Setup key and code entry** exist only while this tab holds an
  enrollment. Before, the completion form always showed, with its command
  unavailable.
- **Focus.** When the setup block leaves after completion, focus it held
  moves to the section's title, the pattern the lifecycle panel uses for its
  heading.

**Found while proving it.** Chrome takes focus from a command that becomes
unavailable while its request runs: a probe in run `ws10-g32-probe` logged a
`blur` on `Complete TOTP enrollment` with no destination and the document
body as the active element. jsdom keeps focus there, so the unit test passed
while the browser step failed twice (`ws10-g32-b1`, `ws10-g32-b2`). The block
now counts a blur from a control that has just become unavailable as focus
still held. Design §12.2 keeps a loading button tabbable, so the rule is a
guard for F-32 and goes when that is fixed.

**Strings.** Two titles (`TOTP setup`, `TOTP replacement`) and two labels
(`TOTP code`, `Replacement TOTP code`), all in Design §4.4's words. The
sentence `Authenticator: not_enrolled.` and the tab's mix of "TOTP" and
"authenticator" stay with G-23.

#### G-33: one header part, and cards padded as cards

**Design was read first.** It has no rule that names a text button for a
dialog's close. Its one rule on a close control is the inspector's: "Visible
Close control named for the destination". So the dialog takes the drawer's
control, not the reverse.

- **The part:** `shared/PanelHeader.tsx` draws the line that says what the
  panel belongs to, the panel's title, and one icon button. Its `closeLabel`
  has the type `Close ${string}`, so a panel cannot name its close `Close`.
- **Two panels take it:** the Controls drawer, which looks as before, and
  the Account settings dialog. Each lost its own header styles: three
  constants in the drawer, three in the dialog.
- **The dialog's close** is now the icon button named `Close account
  settings`, with that name as its tooltip. It was a text button named
  `Close`.
- **The dialog's header** is the drawer's: the context line is subtle ink
  where it was accent yellow, the title is 1rem where it was 1.15rem, and
  the band is 58 px tall where it was 72 px, measured on the 1280 px capture.

**Three cards, not two.** Reading for F-17 found a third bordered card
padded with the cell token: each member's card in Membership management.

- **Lifecycle card, Workbook startup preferences card, member card:** each
  keeps `--ct-spacing-md` in every density. Before, each had `2px 5px`,
  `3px 7px` or `5px 9px`. Density still sets their type.
- **Deleted:** the three overrides and the `--mm-cell-padding` variable that
  only the member card read.
- **Rows keep the cell token:** audit event rows and metadata field rows are
  rows of a list, not bordered cards.

#### Checks added or changed

- **Unit, new:** "shows only the credential fields each authenticator state
  uses" lists the inputs and the request bodies per state, and "rereads the
  authenticator state after its own enrollment and keeps focus in its
  section" walks `not_enrolled`, `pending` and `active`. Both are registered
  in the account boundary row. `PanelHeader.test.tsx` has its own row,
  `web.application.regression.panel_header_titles_and_closes_a_panel`.
- **Unit, client:** the route boundary test asserts both begin bodies and
  that a proof of password alone does not compile.
- **Browser, G-32:** the sign-in row sets up an authenticator for an account
  without one against the real server, with no password and no earlier
  code, then finds `TOTP replacement` focused and five fields. The
  accessibility row asserts that an unreadable state shows no form.
- **Browser, G-33:** the account accessibility row asserts the dialog's
  close is icon-only, named and tipped. Three visual rows assert the card
  padding token on each card in each density.
- **Older tests updated:** eight unit tests typed into forms before the
  state was read or expected forms after a failed read; one fetch count
  rose from 8 to 9 for the reread. Ten browser sites in six files and four
  unit sites in two files read the dialog's close by its old name.

#### Visual review

The first visual pass, `ws10-visual-1`, failed four rows on 38 captures and
on no other assertion. I looked at each capture beside its golden.

- **Account settings, 12:** the shared header and icon close; the dialog is
  14 px shorter.
- **Lifecycle, 11; Workbook preferences, 6:** the card's text is 12 px from
  its border in compact, default and comfortable.
- **Membership management, 9:** a member's card now lines up with the form
  card above it.
- **Narrow captures:** with 12 px on each side, commands that shared a line
  at 390 px now wrap to two lines. No text is cut.

The refresh replaced exactly those 38, and each new golden equals the image
I reviewed, pixel for pixel. The Security tab has no capture, so I took four
temporary images from the sign-in row (`ws10-g32-shots`): not enrolled,
setup held, active, and active at 768 px. Each shows the fields listed
above.

#### Verification

| Check | Result |
| --- | --- |
| G-32 unit checks before the change (`ws10-red-1`, `ws10-red-2`) | Failed as intended |
| G-33 browser checks before the change (`ws10-g33-red-wd`, `ws10-g33-red-mw`) | Four rows failed as intended: no control named `Close account settings`; each card `2px 5px` where `12px` was expected |
| Four seeded faults: proofs sent in every state, the focus move off, text in the icon button, an empty `current_password` | Each fails its unit check |
| `make format`, `make generate`; type, frontend and frontend-boundary lints | Pass |
| `make source-check` for generated, catalog and schema; `make frontend-fallow-static` | Pass |
| Unit slices: `web.application` 105 rows, 8 `module.auth` rows | Pass |
| The sign-in browser row (`ws10-g32-b3`) | Pass |
| `make test-slice AFFECTED=check` over the 33 changed paths (`ws10-affected`) | 666 rows passed |
| 53 `ci`-only rows by owner, in 12 runs | Pass |
| Stateful and functional suites | 59 and 466 passed |
| Accessibility suite | 59 passed, 1 failed: a workbook inspector row, F-35. It passed alone (`ws10-a11y-rerun`) |
| Visual suite before the refresh | 38 captures differed in 4 rows; all reviewed |
| Visual suite, twice after the refresh | 56 passed in each |
| `make lint-markdown` | Pass |

The three suites ran because three shared page helpers read the dialog's
close by name, and every Controls panel takes the new header. The suites
hold 577 of the 601 browser rows the change reaches outside `check`; the
other 24 and the 29 non-browser rows ran by owner.

#### Not covered

- **`make check` and `make ci`** were not run.
- **Replacing an active authenticator** and **a password change** were not
  run in a browser after the change. The unit checks hold their request
  bodies; the browser step covers first-time setup only.
- **The focus move by keyboard.** The browser step completes setup with a
  pointer, so the title takes focus without a visible ring. I did not run
  the step with Enter.
- **The cards' padding** is asserted on one card of each kind.
- **No seeded review session:** I looked at the 38 captures and the four
  temporary images only.

#### Corrections to the plan

- **G-32:** no state was left open, so nothing was put to the maintainer.
  The gap's "enrolled accounts see what they see now" holds for fields; the
  completion form now shows only while a setup is held.
- **G-33:** "keeps its name" is wrong. The gap's own criterion asks for one
  name pattern, and Design names a close control for its destination, so
  the dialog's close is `Close account settings`.
- **G-33:** three cards, not two.
- **WS-10's dependency on G-17** held: the Security tab's forms were already
  named.

#### Found outside the slice

Recorded as F-31 to F-36 in §9.2 and not fixed:

- **F-31:** a setup that is pending cannot be shown again or restarted for
  up to ten minutes, and the tab still offers `Begin`.
- **F-32:** a command that becomes unavailable while its request runs drops
  keyboard focus in Chrome.
- **F-33:** three other shell dialogs build their own header.
- **F-34:** a panel header's inset is 13.6 px and its panel's body 12 px.
- **F-35:** the inspector accessibility row that failed once reads the
  section navigation before a viewport change has settled.
- **F-36:** the incident summary's rows spread to the height of the card
  beside it.

### 9.25 WS-P: a member's preference object, 2026-12-25

Asked: "Start WS-P", the answer to a question that named the workstream and
its one-time data migration; that answer is the migration's authorization.
G-28 is built and passes: creating a membership creates the member's
workbook-preference object in the same transaction, and migration 60 gives
one to every membership that had none. Nothing is committed. Run IDs carry
the date 2026-12-25.

#### Every path that creates a membership

Listed before the insert was placed, from every statement that inserts into
`incident_memberships` outside tests:

| Path | Before | After |
| --- | --- | --- |
| Incident creation (REQ-01-163) | Membership, then both preference objects | The shared function, then the incident-wide object |
| Incident-bundle import, final publication (REQ-01-609) | Membership, then both preference objects | The shared function, then the incident-wide object |
| `POST …/memberships` (REQ-01-132) | Membership alone | The shared function |
| Recovery restore | Copies the stored rows of both tables | Unchanged |

No other production statement inserts a membership.

#### What is built

- **One function creates a membership.** `createMemberTx` in
  `internal/modules/incidents/application.go` inserts the membership and
  then calls Workbook's port for the member's object. The three paths above
  call it, and it is the only caller of the repository's membership insert.
- **One membership insert.** The "bootstrap" insert was the ordinary insert
  with the member as the adder. `CreateBootstrapIncidentMembership`, its
  repository method and its parameter type are deleted; the creator's
  membership now goes through `CreateIncidentMembership`.
- **Workbook's port is split by what each row belongs to.**
  `bootstrapport.Writer` had one call that inserted both rows of a new
  incident. It now has `InsertIncidentDefaultTx`, for the incident-wide
  object, and `EnsureMemberTx`, for a member's object.
- **One statement writes a member's object.** `EnsureUserWorkbookPreferences`
  replaces `InsertUserWorkbookPreferencesBootstrap`. It inserts with no home
  surface and both timestamps at the membership's time, and does nothing
  when an object remains from an earlier membership (`ON CONFLICT … DO
  NOTHING`).
- **Migration 60,** `00060_workbook_member_preference_objects.sql`, owner
  `workbook`. Under a `SHARE` lock on `incident_memberships` it inserts an
  object with no home surface for each membership that has none, with the
  migration's transaction time as both timestamps. It changes no schema and
  no grant. Its Down is `SELECT 1`, the form migration 56 uses for a
  data-only step: an object with no home surface is as valid at version 59
  as at 60.
- **The read and the client are unchanged,** as the gap says. No column,
  route, wire shape, error code or grant changed.

#### Corrections to the plan

- **Where the shared function lives.** I first put it in
  `membership_application.go`. The backend-boundary lint failed: the policy
  names the Incidents files that may import Workbook's port, and that file
  is not one. The function moved to `application.go`, which is; the policy
  did not change.
- **The gap said "one data migration" and "the insert".** The build also
  removes the duplicate membership insert and splits the port, so that a
  membership has one creating function and a member's object one statement.
- **The existing workaround in a test.** The authorization test of this read
  set a home surface for a new member before reading, which hid the defect.
  That step is removed.

#### Checks

| Check | Before the change | After |
| --- | --- | --- |
| Store: a new member has an object with no home surface, timed at the membership; adding the member again leaves an earlier object unchanged | Failed: no row | Pass |
| Store: a failed object write leaves no membership, version or mutation artifact | Failed: no error returned | Pass |
| Store: incident creation rolls back when either preference write fails | One case | Two cases, pass |
| HTTP, the clause OS-8 added to AC-178: a newly added member's read answers 200 with `home_sheet_ref=null` | Failed: 404 `incident_not_found` | Pass |
| HTTP authorization of the read by role, with no home surface set first | Failed: 404 for the viewer | Pass; an account with no membership, a removed member and a deployment admin without membership still get 404 |
| Migration: a database at version 59 with a creator, an added member with no object and a former member's object | Failed: one membership without an object | Pass: the added member gets one, the other two objects are byte-equal, the rollback and a second pass change nothing |
| Migration round trip (version 60 listed) | Not listed | Pass |
| Browser: a member added through Controls opens Controls | Failed: the read answered 404 | Pass: 200 and `Unset` |

Runs: `wsp-red-incidents`, `wsp-red-migrations`, `wsp-green-incidents`,
`wsp-green-migrations`.

**Seeded faults,** in one build (`wsp-mut-incidents`, `wsp-mut-migrations`).
The three files were then restored and the generated files are byte-equal:

| Fault | Fails |
| --- | --- |
| The member's statement overwrites an object that exists | The store check, at "adding the member again changed the object" |
| The shared function ignores the port's error | Both rollback checks |
| The migration overwrites an object that exists | The migration check, at "the migration changed an object that existed" |

Switching the member's write off entirely is the state before the change,
which the "Before" column shows.

#### Verification

| Check | Result |
| --- | --- |
| `make format`, `make generate` | Pass |
| `make lint` for go, types, frontend and scripts | Pass |
| `make lint CHECK=backend-boundary` | Failed once on the function's first place; pass after the move |
| `make source-check` for generated, catalog, schema and migration-input | Pass |
| `make migration-drift` | Pass |
| `make test-slice AFFECTED=check` over the 23 changed paths (`wsp-affected`) | 1,065 rows passed |
| 150 rows that only `ci` runs and no suite holds, by owner in 24 runs (`wsp-cionly-*`) | Pass |
| Stateful, accessibility and functional suites | 59, 60 and 466 passed |
| Visual suite | 56 passed; no golden changed |
| The store and migration rows again on the restored files (`wsp-final-*`) | Pass |
| `make lint-markdown` | Pass |

I ran the affected rows, the rows only `ci` runs and the suites for one
reason: the change is on the path every incident-creating test takes, the
migration is applied by every database test, and every browser flow with an
added member now gets a different answer to this read.

#### Compatibility

- **Stored rows:** migration 60 inserts rows and changes none.
- **Backups:** a backup taken before migration 60 still restores at version
  60, because Recovery binds a backup to the table catalog and the migration
  changes no table. A restore of such a backup brings back members without
  an object (F-38). No backup exists today (maintainer, 2026-12-06).
- **Old servers:** a server built before this change adds members without
  the object. Schema readiness refuses a database that is ahead of the
  server, so it cannot serve a database at version 60.

#### Not covered

- **`make check` and `make ci`** were not run. The affected rows are 1,065
  of the 2,085 that `check` holds.
- **No live database was migrated.** The migration ran on harness databases
  only: one seeded with three accounts, and empty ones.
- **The migration's lock** was not exercised against a concurrent
  membership insert.
- **"Commit time"** in the gap is the migration's transaction time, the
  start of its transaction.
- **A restore of an older backup** was read from source, not run (F-38).
- **The browser check** is one row: a member added through Controls. No
  capture shows Controls as an added member, so no golden could change.
- **No seeded review session.**

#### Found outside the slice

Recorded as F-37 to F-39 in §9.2 and not fixed:

- **F-37:** some test fixtures write a membership by SQL with no object.
- **F-38:** a backup from before migration 60 restores members without an
  object.
- **F-39:** a current member's missing object is answered as
  `incident_not_found`.

### 9.26 WS-6: the Report builder, 2026-12-25

Asked: "Start ws 6". G-20, G-21, G-22 and G-27 are built and pass. Nine
Report builder goldens are refreshed after review. Nothing is committed. Run
IDs carry the date 2026-12-25.

#### What is built

- **Presentation keys (G-27).** `Presenting` hears its keys on the document,
  in the capture phase, in the effect that already owns full screen, for as
  long as it is mounted. Tab and Shift+Tab are handled there and leave focus
  on the slide. The element's own key handler is deleted. A step or slide
  key now also works when focus has left the slide.
- **Ribbon toggles (G-20).** The control layer has `button.selected`: a
  button of any of the five tones with `aria-pressed="true"` takes Design's
  selected paint (`surface-3`, ink, hairline), `surface-4` under the pointer
  and while pressed, and its tone's own disabled paint when unavailable.
  `ToolToggle` in `editor/ToolButton.tsx` is the ribbon's toggle. `Dim` and
  the four mark tools (`Highlight`, `Arrow`, `Label`, `Cover`) use it. The
  builder's sheets no longer hold a rule for tabs in the ribbon, and no
  ribbon control uses the tab family.
- **Picture parts (G-21).** The seven native buttons of the builder are a
  declared part of the control layer: `cartularyPicturePartKinds` names four
  kinds with a reason each. `thumbnail` and `marker` take a fill under the
  pointer; `region` and `image_part` take an outline. The shared
  `PicturePart` component draws them, and the layer paints them at rest,
  under the pointer and pressed. The builder's sheets keep their layout,
  selected and focus rules. The seven lint suppressions are gone.
- **The runtime-error gate (G-22).** A row that sets
  `test.use({ runtimeErrors: "reject" })` fails on a page error or an
  unexpected console error in any of its contexts.
  `support/runtime/runtimeErrors.ts` is the mechanism and
  `support/runtime/expectedConsoleErrors.ts` is the one list. 44 spec files
  of the three surfaces set the option.

#### Corrections to the plan

- **G-21: the exceptions stopped being exceptions.** The gap asked for a
  table of the seven native-element exceptions and a visit by the
  control-states row. Design §12.2 requires pointer states to be "declared
  once, in the shared control layer", so the seven became a declared part of
  that layer and the row walks the layer's own table of kinds. A picture
  part's pointer rules carry their disabled guard inside `:where()`, so they
  weigh less than any selected or focus rule of the builder; the selected
  drawing part's rule was raised by one class for the same reason.
- **G-22: R-4 is neither the product's nor a dependency's.** No product
  source reads `navigator.serviceWorker`, and the message does not appear in
  the measuring run. The review tool creates its browser context with
  service workers blocked, as the harness specification requires ("service
  workers disabled so navigation interception remains enforceable"). The
  browser driver implements that with a script it runs in every frame, which
  reads `navigator.serviceWorker`. In the diagram frame, which is sandboxed
  without `allow-same-origin`, that read throws. A Report builder row run
  with the same context option fails on exactly R-4's message
  (`ws6-mut-m3-r4`). There is no read to remove from the product and no
  message to list for its rows. The review tool still reports it (F-41).
- **G-22: where the gate listens.** The browser scope creates every context
  of a row, so the gate listens there, from the context's creation until the
  scope settles it. No spec calls a function per page.
- **G-22: how a row fails.** The older `rejectUnexpectedPageErrors` fails a
  row through the scope's cleanup, whose message is `feature.settle=1` and
  nothing else. The gate fails the row with a soft assertion in the fixture,
  after disposal, so the row's report shows the error's text, and neither
  the row's own failure nor a cleanup failure is replaced.
- **G-22: what the list holds.** Two kinds of entry. `everyRow` is what
  Chromium writes by itself for a request that failed or was answered with
  an error status. `declared` is expected only in a row that declares it,
  and must then appear; its one entry is a content-policy refusal, declared
  by the one test that asks the diagram frame for what its policy forbids.
  A page error is never expected.
- **G-22: which rows.** The gap says "every browser row of the three
  surfaces". That is 44 of the 179 spec files: 7 of Network Analysis, 8 of
  the Report builder and report releases, and 29 of the shell, account,
  incident and deployment administration, reference packs, incident import,
  the Import assistant and the design fixtures. A local page-error listener
  in `incident-administration.spec.ts` is deleted, since its file is gated.
- **G-20: one workbook control changes.** The layer's rule covers every
  button with `aria-pressed="true"`, as Design's `button.selected` row does.
  Outside the builder that is one control: the entity inspector's
  `Add parties` and `Remove parties`, whose chosen one now shows the
  selected paint beside its check mark.

#### The measuring run

A temporary probe in the fixtures recorded, per context, every console
message of level `error` and every uncaught page error, over the four
browser suites (641 rows; `ws6-measure-*`). The probe is removed and the
fixtures file was byte-equal to its earlier state before the gate was added.

| What the pages logged or threw | Records | Where |
| --- | --- | --- |
| Chromium's record of a failed request (`Failed to load resource: …`): statuses 400, 401, 403, 404, 409, 418, 500 and 503, and network failures | 701 | Every suite; 208 of them in the files now gated |
| Chromium's record of a refused WebSocket handshake | 2 | `auth.a11y.spec.ts`, a stale incident selection |
| Content-policy refusals | 8 | `report-builder.spec.ts`, the test that asks the diagram frame for what its policy forbids |
| An uncaught `RangeError: Invalid index : 4` | 1 | `collaboration.spec.ts`, a workbook row (F-40) |
| R-4's message | 0 | |

Product source writes nothing to the console: a search of the non-test
source of `apps/web/src` and `packages/*/src` for `console.error` and
`console.warn` finds no match.

#### Checks

| Check | Before the change | After |
| --- | --- | --- |
| Unit, presenting: keys fired on the document's active element after the slide loses focus; Tab and Shift+Tab are cancelled and leave focus on the slide | Failed (`ws6-red-rc`): "expected 's_b@1' to be 's_c@0'" | Pass |
| Browser, keyboard-paths row: every ribbon control is of the button family with one type | Failed (`ws6-red-rc`): `Dim` is a tab at 14 px regular | Pass |
| Browser, control-states row: `button.selected` in five tones at rest, under the pointer, pressed and unavailable | Failed (`ws6-red-design`): a selected primary button shows the primary paint | Pass |
| Browser, keyboard-paths row: `Present`, Tab, Shift+Tab, ArrowRight, focus removed, ArrowLeft, Escape | Proved by a seeded fault | Pass |
| Browser, keyboard-paths row: an armed `Cover` shows the pressed paint and gives it up | Proved by a seeded fault | Pass |
| Browser, control-states row: each picture-part kind at rest, its cue under the pointer and pressed, none when unavailable | Proved by a seeded fault | Pass |
| Browser, keyboard-paths row: a real thumbnail and a real canvas block show their cue under the pointer | Proved by a seeded fault | Pass |
| Unit, layer: the toggle's rules and each picture part's rules | Proved by a seeded fault | Pass |
| Unit, shared controls: `PicturePart` names its kind and a stray attribute cannot replace it | Proved by a seeded fault | Pass |
| Unit, gate: three tests (records until settlement; a declared entry; bounds) | Proved by a seeded fault | Pass |

**Seeded faults** (`ws6-mut-*`). Each was applied alone or with one other,
its rows were run, and the files were restored byte-equal:

| Fault | Fails |
| --- | --- |
| `console.error` in the client's entry module | One row of each surface (Network Analysis entry, Report builder keyboard paths, account menu), each with "console error: seeded console error" |
| An error thrown from a timer in the client's entry module | The same three rows, each with "page error: seeded page error" |
| The review tool's service-worker option on the row's context | The Report builder row, with R-4's message |
| The gate no longer records a console error | All three unit tests of the gate |
| The document listener of `Presenting` switched off | The keyboard-paths row at "Tab leaves focus on the slide", and both presenting unit tests |
| The hover rule of `image_part` removed | The control-states row at `picture.image_part hover`, and the layer's unit test |
| The hover rule of `thumbnail` removed | The keyboard-paths row at the thumbnail's hover |
| The rest rule of `button.selected` removed | The control-states row at `button.selected.primary`, and the keyboard-paths row at the armed `Cover` |
| `PicturePart` lets a passed attribute replace its kind | The shared controls unit test |

The armed-tool check first passed with its rule removed: it read the paint
while the pointer's fade-out was still running. It now waits for the
element's transitions to end, and then fails with the rule removed.

#### Verification

| Check | Result |
| --- | --- |
| `make format`, `make generate` | Pass |
| `make lint` for types, frontend and frontend-boundary | Pass |
| `make frontend-fallow-static` | Pass |
| `make source-check` for generated, catalog and schema | Pass |
| The gate's unit row, and the owner slices `package.ui`, `web.application`, `web.design` and `module.reportcomposition` (`ws6-unit-*`) | 1, 13, 105, 22 and 98 rows passed |
| Accessibility, stateful and functional suites with the gate on (`ws6-suite-*`) | 60, 59 and 466 passed |
| The nine measurement rows of the gated files (`ws6-meas-*`) | Pass |
| `make test-slice AFFECTED=check` over the 81 changed paths (`ws6-affected`) | 728 rows passed |
| 78 rows that only `ci` runs and no other run here held, by owner in 16 runs (`ws6-cionly-*`) | Pass |
| Visual suite before the refresh (`ws6-measure-visual`, `ws6-suite-visual`) | 9 captures differed in 5 rows, all of the Report builder; I reviewed each |
| Visual suite after the refresh, three times (`ws6-visual-pass-a` to `-c`) | 56 passed in the first and the third; the second failed one row on F-30, not on a picture |
| `make lint-markdown` | Pass |

I ran the suites for one reason: the fixtures file is loaded by every
browser row, the layer's stylesheet loads on every surface, and 44 spec
files now fail on a runtime error.

#### Visual review

The pass before the refresh differed in nine captures of five Report
builder rows. A second pass gave the same nine, eight of them pixel-equal to
the first.

- **In all nine,** `Dim` changes from 14 px regular to 13 px semibold, and
  the ribbon items after it move 6 px to the right.
- **In `report-builder-image-marks`,** `Highlight`, `Arrow`, `Label` and
  `Cover` change the same way, and the items after them move.
- **Nothing else differs above the comparison's tolerance.** No slide,
  thumbnail, canvas part or mark changed at rest.
- **Noise.** Two captures also differed in up to 20 pixels at the rounded
  corners of two header controls, by at most 21 of 255. These vary between
  runs of the same files, and are below the comparison's tolerance.

The refresh replaced exactly those nine goldens, compared byte by byte with
a copy taken before it. No capture shows an armed tool, `Dim` switched on or
a pointer over a thumbnail; the browser rows above check those.

**F-30 again.** The second pass after the refresh failed
`report-builder.visual.spec.ts` where WS-5 saw it fail: three
`Shift+ArrowRight` on a newly added cover left it at `300, 135`. Before
running the pass again I read the failed run's trace. The cover was focused,
the three keys were sent within 30 ms, and the page asked Evidence for the
picture's preview handle twice in the 65 ms after the cover was added, the
second time 13 ms after the first key. From source, the image's canvas
controls exist only while the picture is drawn with its grid known. The
probable cause is that the picture is drawn again after a cover or mark
changes, its controls are removed while it is, and keys pressed then are
lost. I did not reproduce it on purpose. F-30 holds the detail; it is not
fixed.

#### Not covered

- **`make check` and `make ci`** were not run.
- **The gate covers 44 of the 179 spec files.** The other 135 are as
  before (F-42).
- **Failed requests are not judged by the gate.** Chromium's record of them
  is expected in every row; a row answers for its requests with its own
  assertions.
- **The measuring run saw each row once.** An error that appears in some
  runs only may be missing from it.
- **The end of a row.** An error that reaches the test process after
  settlement has begun is not counted.
- **Real picture parts under the pointer:** the keyboard-paths row hovers a
  real thumbnail and a real canvas block. The changed-record mark, a drawing
  part and an image part are checked on the fixture only.
- **The workbook's `Add parties` and `Remove parties`** were not looked at
  in a browser.
- **The review tool was not run.** It still reports R-4 (F-41).
- **F-30** failed one of the six visual runs of this workstream.
- **Other browsers:** the harness runs Chromium only, and the two patterns
  of `everyRow` are Chromium's wording.
- **No seeded review session.**

#### Found outside the slice

Recorded as F-40 to F-44 in §9.2 and not fixed:

- **F-40:** an uncaught `RangeError` in a workbook collaboration row.
- **F-41:** the review tool reports a page error that its own setting causes.
- **F-42:** rows outside the three surfaces do not reject runtime errors,
  and ten spec files use an older helper that shows no error text.
- **F-43:** Network Analysis view switches are tabs that carry
  `aria-pressed`.
- **F-44:** two workbook conflict marks are native buttons with a lint
  suppression and no pointer-state check.

### 9.27 WS-7: the wording proposal, 2026-12-25

On the maintainer's "Start WS-7". Decision D-7 has the strings proposed and
accepted before they are applied, so this step ends at the proposal. No
product file, test or golden changed. Nothing was run but read-only scans
and `make lint-markdown`.

**How the strings were found.** A scratch script reads every production
module of `app`, `networkFlow`, `reportBuilder`, `reporting` and `shared`
with the TypeScript parser and lists string literals, template parts and JSX
text. Tests, test support and style rules are left out. 3,068 of the strings
are prose. A search of Core, Design, the domain document and the subsystem
specifications for twelve of the strings below found none of them, so no
specification fixes their text.

**What the scan corrected in the plan.**

- **G-24 is 50 strings, not 131 lines.** The other lines that hold
  `confirmed` are type tags, comparisons and comments.
- **One state has two words.** 21 more strings say `uncertain` for the state
  the others call `unconfirmed`, often side by side: Deployment users shows
  `Confirmed.` and `Outcome uncertain.` from one expression. One vocabulary
  needs both replaced, so the proposal holds them.
- **The findings quoted a sample.** A-1, A-6, A-10, A-12 and N-9 quote
  about 30 strings. Their panels hold the quoted terms in about 70 more,
  such as twelve strings that say `materialization` or `materialized`. The
  proposal takes every string of a quoted term in the panel that the finding
  names.
- **A wider family was outside at first.** 136 further strings of the three
  areas use `retained`, `captured`, `replay`, `exact request`, `observation`,
  `acknowledged`, `dispatch`, `receipt`, `declaration` or a like term in
  panels or sentences no finding quoted (F-45). On the maintainer's "Add the
  wider set" they joined the proposal; see "The wider set" below.

**The scope of the proposal.** 304 rows: 173 by rules 1 to 4, and 131 by
rule 5, which the maintainer's "Add the wider set" added.

1. every interface string of the three areas and `shared` that says
   `confirmed`, `unconfirmed` or `uncertain` (G-24);
2. on the panels G-23 names, every string that holds `Loaded`, a `true` or
   `false`, a version counter, a state value as stored, or an identifier
   beside a name;
3. the strings A-1, A-6, A-10, A-12 and N-9 quote, and each other string of
   the same panel that uses a quoted term;
4. where a string of 1 to 3 is rewritten, the whole sentence, so it does not
   keep a second system term;
5. every interface string of the three areas that uses a term of the wider
   family (F-45), and three more strings of the indicator link dialog that
   say `binding`, so that the dialog keeps one word.

After it, no interface string of the three areas holds any of the four terms
Design §12.8 names: `materialized`, `durable`, `confirmed`, `queue unit`.

**The vocabulary.**

| What the analyst needs to know | Today | Proposed |
| --- | --- | --- |
| The action went through | `confirmed`, `committed`, `acknowledged`, `succeeded` | The action's own word: `Saved.`, `Done.`, `Cancelled.`, `Renamed.` |
| It is still running | `awaiting acknowledgement`, `request sent`, `accepted for processing` | `Sent. Waiting for the server…`, `Started. Not finished yet.` |
| It is not known whether it went through | `unconfirmed`, `uncertain`, `could not be confirmed` | `outcome unknown`: `The outcome of the save is unknown.` |
| What the current state proves | `is an observation, not a receipt`, `cannot establish` | `does not show whether it went through` |
| Sending the same request again | `resends the exact captured request`, `will not be resent`, `Replay exact action`, `Retry exact request` | `sends the same request again`, `will not be sent again`; the command is `Send again` |
| Reading a job's progress | `observation`, `last observed`, `Retry observation` | `progress`, `last known`, `Check status` |
| Following a job as it runs | `observing`, `observation paused`, `Resume observation` | `updating`, `updates paused`, `Resume updates` |
| Reading the current state | `Observe current membership`, `still needs observation` | `Check current membership`, `still has to be checked` |
| A job being accepted | `admission`, `Retry admission` | `upload`, `started`, `Retry upload` |
| Building a saved graph's result | `materialization`, `materialized result`, `immutable result`, `generation` | `build`, `Graph built.`, `result`, `new result` |
| A saved graph's definition | `declaration` | `saved graph` |
| Data that may be old | `Retained information may be stale` | `What is shown may be out of date` |
| Work that survives a change | `retained`, `Your draft is retained` | `kept`: `Your draft is kept` |
| A request as it was sent | `captured reason`, `captured request`, `exact draft` | `reason as sent`, `this request`, `as you left it` |
| Sending | `dispatch`, `was not dispatched`, `submitted` | `send`, `was not sent`, `Nothing was sent.` |
| The server's answer | `acknowledgement`, `receipt`, `did not establish whether` | `the server's answer`, `result`, `did not show whether` |
| An earlier request still running | `has not settled`, `a settled transport` | `has not finished` |
| A request's identity | `transaction identifier`, `transaction ID` | Not in text; `this request` |
| An indicator link's record | `binding`, `binding receipt` | `link`, `link result` |
| A finished load or check | `Deployment users loaded`, `Incident controls synced.` | No status |
| A version counter | `Version 1`, `User version`, `· version 3` | Not in text; a data attribute |
| A stored value | `true`, `false`, `not_enrolled`, `active` | Words: `Active`, `Yes`, `not set up` |
| An identifier beside a name | `Ana Ruiz (0d3f…)`, `Source e34c49a7-…` | The name alone; the identifier where the record is inspected |

**Choices inside the proposal.** Each is the maintainer's to change.

- **`unknown` is the one word.** It replaces `unconfirmed` and `uncertain`.
  Network Analysis already says `The outcome is unknown.` for table
  operations, and the workbook's Recovery uses it. The alternative is
  `uncertain`, the specifications' name for the state.
- **Eight statuses that report a finished load or check are removed**, in
  nine places. A status element then holds text only while a read runs or
  after it fails. Tests that wait on these read an attribute instead.
- **A member card shows `Member since` and the date under the name**, where
  it shows the account identifier and `Version 1` today. The member resource
  has no email. Two members with one display name then differ by date only.
  The identifier also leaves three accessible names.
- **Commands are renamed.** `Retry observation` becomes `Check status`
  and `Retry admission` becomes `Retry upload`. With the wider set, eight
  resend commands under six names become `Send again`, the two `Observe
  current …` commands become `Check current …`, and `Resume observation`
  and `Pause observation` become `Resume updates` and `Pause updates`. The
  rewritten sentences name the commands as renamed.
- **A saved graph's result loses its identifier in text.** `Result gpres_4f2a…`
  becomes `Result`. Nothing else names a result in that line; the identifier
  stays in its data attribute.
- **The name limit is stated in characters.** The limit is 64 bytes. The
  proposed sentence says 64 characters, and that accented and non-Latin
  characters count as more than one.
- **`Promoted fields` keeps its name.** It is the panel's title and its
  command, and no finding quoted it.

**Tests.** A search of tests for the first 60 characters of each string
finds 26 of them, in 90 places of 13 unit files and 18 browser files. The
most read are `Retry observation` (20), `Incident controls synced` (10),
`View schema:`, `Current accepted state:` and `Retry admission` (7 each).
Three test IDs expose a version number as text, and nine test files read
them. `Incident controls synced` is read as the sign that the drawer is
ready; it is why the drawer gains `data-controls-state` before the text
goes. The wider set adds 20 strings read in 42 places of 4 unit files and
13 browser files, by the same search with the workbook's own tests left
out. The most read are `Retry exact request` (7), `Replay exact attempt`
and `Replay original action` (4 each). One browser test reads the link's
identifier in the dialog's text in two places.

**On acceptance, in this order.**

1. The facts tests wait on become attributes, and those tests read them:
   `data-controls-state`, `data-catalog-state`, `data-incident-version`,
   `data-user-version`, `data-base-user-version`,
   `data-membership-version`, `data-declaration-version`,
   `data-table-version` and `data-indicator-link-id`. No visible change, so
   no golden changes.
2. The strings are applied from this table with the TypeScript parser, and
   `stillUnconfirmedText` is renamed with its sentence.
3. Unit assertions on the old text are updated, one assertion per sentence.
4. A rule joins `make lint CHECK=frontend-boundary`: an interface string of
   the three areas and `shared` that holds one of Design §12.8's four terms
   fails. Its owning clause in the harness specification is read first. The
   workbook is outside the rule: it holds 43 such strings (F-46). The words
   of the wider set are not in the rule: `observation` and `binding` are
   also the product's own nouns, and a rule with exceptions is no rule.
5. Suites, one visual review and one golden refresh, as in the other
   workstreams.

**Not checked.**

- **Nothing was rendered.** Whether each sentence fits its place at narrow
  widths is not known.
- **Template parts.** Where a row shows an example sentence, the string is
  built from parts in source. How the parts join is settled at application.
- **The test count** is from a text search. A test that matches a string by
  pattern, or by a shorter part of it, is not counted.
- **Meaning.** Each rewritten sentence was read against its condition in
  source. The server's behaviour behind `cannot start a second import` and
  `sends the same request again` was taken from the present wording, not
  read in the server.
- **Other terms.** The three areas were searched for the terms of both
  word lists. A system term outside both lists is found by neither search.
- **The wider set's jobs.** A saved graph's job is called a build and an
  import's job an import in the proposed sentences. That each sentence is
  shown for that kind of job only was read at its site, not run.

**The strings.** A row shows the text as it is and as proposed. `Removed.`
means the element shows nothing in that state.

**Shared sentence, also shown by the workbook** (1).

| Before | Proposed |
| --- | --- |
| `Cartulary is temporarily unavailable. The earlier outcome is still unconfirmed; try recovery again shortly.` | `Cartulary is temporarily unavailable. The earlier outcome is still unknown; try recovery again shortly.` |

**Account settings and sign-in** (10).

| Before | Proposed |
| --- | --- |
| `Authenticator: not_enrolled. (also pending, active)` | `Authenticator: not set up. (also: setup started, not finished; on)` |
| `Account labels could not refresh. Retry refresh; your save is already confirmed.` | `Your change is saved. The account's labels could not be refreshed; choose Retry refresh.` |
| `Credential action confirmed. Refreshed account security.` | `Done. Account security is up to date.` |
| `Credential action confirmed. Account refresh failed. Retry refresh.` | `Done, but account security could not be refreshed. Choose Retry refresh.` |
| `Credential action remains uncertain. Current state is an observation, not confirmation of that request. Review a new action or sign in again.` | `The outcome of the credential change is still unknown. The state shown does not tell whether it went through. Start a new change or sign in again.` |
| `Credential action outcome is uncertain. Refresh current security state, then review a new action or sign in again. No request will be repeated automatically.` | `The outcome of the credential change is unknown. Refresh account security, then start a new change or sign in again. Nothing is sent again automatically.` |
| `Enrollment request confirmed; setup is unavailable or expired. Review a new enrollment.` | `Setup was started, but its code is unavailable or has expired. Begin setup again.` |
| `Authentication outcome is uncertain. Check the current session. An outstanding request must settle before another sign-in; reload if it does not finish.` | `The outcome of sign-in is unknown. Check the current session. Wait for the earlier request to finish before signing in again; reload if it does not.` |
| `Sign-in was confirmed, but the current session remains unavailable. Retry the session check or reload.` | `You are signed in, but the session could not be read. Retry the session check or reload.` |
| `The earlier authentication remains unconfirmed. Check the current session again or enter fresh credentials after the request settles; reload if it does not finish.` | `The outcome of the earlier sign-in is still unknown. Check the current session again, or sign in again once the earlier request finishes; reload if it does not.` |

**Deployment users** (26).

| Before | Proposed |
| --- | --- |
| `Deployment admin access is required for user creation, patching, and credential actions. Incident-admin membership alone does not unlock these controls.` | `Deployment admin access is required to create users, edit them and run credential actions. Incident-admin membership alone does not unlock these controls.` |
| `Loaded users` | `Users` |
| `No deployment users loaded.` | `No users to show.` |
| `Loaded user id` | `User ID` |
| `User version, with its number` | Removed from text; `data-user-version` on the detail. |
| `Base user version, with its number` | Removed from text; `data-base-user-version` on the form. |
| `Is active, with true or false` | `Status, with Active or Inactive` |
| `Deployment admin, with true or false` | `Deployment administrator, with Yes or No` |
| `No local binding loaded` | `No local identity.` |
| `Confirmed. Action target: Reset password (0d3f…).` | `Reset password: done.` |
| `Outcome uncertain. Action target: Reset password (0d3f…).` | `Reset password: outcome unknown.` |
| `Action rejected. Action target: Reset password (0d3f…).` | `Reset password: rejected.` |
| `Action pending. Create action: Create local user.` | `Create local user: in progress…` |
| `Patching local user` | `Saving user` |
| `Patched local user` | `User saved` |
| `Patch local user failed` | `Save user failed` |
| `Deployment user administration is ready.` | Removed. |
| `Deployment users loaded` | Removed. |
| `Loaded more deployment users` | Removed. |
| `Loaded target user` | Removed. |
| `Loading target user` | `Loading user…` |
| `Current users reviewed. The earlier create remains unconfirmed; explicitly review any new create.` | `User list refreshed. The outcome of the earlier create is still unknown; check the list before creating the user again.` |
| `Reset password: outcome uncertain for 0d3f…. Replay the exact action to check the original request.` | `Reset password: outcome unknown. Choose Send again to check it.` |
| `Refresh current state and explicitly review a new action. Matching state is not a receipt.` | `Refresh the user and review a new action. A matching state does not show that the earlier action went through.` |
| `Save or discard the current user draft before leaving. Discard does not cancel a pending or uncertain action.` | `Save or discard your changes to this user before leaving. Discarding does not cancel an action that is still running or whose outcome is unknown.` |
| `The save is not confirmed. Stay to review and recover the action.` | `The outcome of the save is unknown. Stay to check it.` |

**Incident directory and creation** (2).

| Before | Proposed |
| --- | --- |
| `Loaded 12 incidents; more available.` | `12 incidents; more available.` |
| `Creation could not be confirmed. Retry the same request to check its outcome.` | `The outcome of creating the incident is unknown. Retry sends the same request and checks it.` |

**Controls drawer and incident summary** (5).

| Before | Proposed |
| --- | --- |
| `Incident shell` | Removed: the drawer has one title. |
| `Direct retrieval` | Removed: the card is titled Incident summary. |
| `Incident controls synced.` | Removed. The status shows only a load in progress or a failure; `data-controls-state` carries `ready`. |
| `Version 1 (pill on the summary)` | Removed from text; `data-incident-version` on the card. |
| `Status: active (also closed)` | `Status: Active (also: Closed, read-only)` |

**Promoted fields** (8).

| Before | Proposed |
| --- | --- |
| `Version 1. Only changed promoted fields are submitted.` | `Only the fields you change are saved.` |
| `The save result is uncertain. Observing current values cannot establish whether this attempt succeeded.` | `The outcome of the save is unknown. The incident's current values do not show whether it went through.` |
| `This comparison is an observation, not a save receipt. A new attempt requires explicit review and a separate Save.` | `This compares your changes with the incident's current values. It does not show whether the earlier save went through. To save again, review the values and choose Save.` |
| `Unconfirmed submitted attempt` | `Save with unknown outcome` |
| `No local changes remain. The previous attempt is still unconfirmed.` | `No unsaved changes remain. The outcome of the earlier save is still unknown.` |
| `The save is confirmed. Retry only the follow-up read; the saved request will not be resent.` | `Saved. Only the refresh failed; retrying it does not save again.` |
| `Leaving discards local changes and forgets recovery for this incident. It cannot cancel a pending server operation or establish whether an uncertain save succeeded.` | `Leaving discards your changes and this incident's recovery record. It does not cancel a save that is still running, and it does not show whether a save with an unknown outcome went through.` |
| `The previous save remains unconfirmed. Current values were reviewed; save explicitly to make a new attempt.` | `The outcome of the earlier save is still unknown. You have reviewed the current values; choose Save to save again.` |

**Incident lifecycle** (10).

| Before | Proposed |
| --- | --- |
| `Close incident request sent. Waiting for acknowledgement…` | `Close incident sent. Waiting for the server…` |
| `Close incident confirmed.` | `Close incident: done.` |
| `Close incident result is uncertain. Current incident state cannot establish whether this action succeeded.` | `Close incident: outcome unknown. The incident's current state does not show whether it went through.` |
| `Current accepted state: Active · Version 3` | Current state: Active (`data-incident-version` holds the number) |
| `Reviewed active, version 3.` | `Reviewed while Active.` |
| `The action is confirmed, but current state could not be refreshed. Refresh current incident; do not resubmit the action.` | `The action is done, but the incident's current state could not be refreshed. Choose Refresh current incident; do not repeat the action.` |
| `The earlier action remains unconfirmed.` | `The outcome of the earlier action is still unknown.` |
| `Leaving discards the local reason and forgets recovery for this incident. It cannot cancel a server operation or establish whether an uncertain action succeeded.` | `Leaving discards your reason and this incident's recovery record. It does not cancel the action, and it does not show whether an action with an unknown outcome went through.` |
| `The incident version changed. Review current incident state before a new action.` | `The incident changed since you reviewed it. Review its current state before a new action.` |
| `The action result could not be confirmed. Keep its recovery record and check current access.` | `The outcome of the action is unknown. Keep its recovery record and check your current access.` |

**Memberships** (17).

| Before | Proposed |
| --- | --- |
| `Ana Ruiz, with 0d3f… and Version 2 under the name` | Ana Ruiz, with Member since 3 Dec under the name; `data-user-id` and `data-membership-version` on the card |
| `Member Ana Ruiz (0d3f…); Change role for Ana Ruiz (0d3f…); Remove incident access for Ana Ruiz (0d3f…)` | `Member Ana Ruiz; Change role for Ana Ruiz; Remove incident access for Ana Ruiz` |
| `Saved role: editor. Reviewed version: 2.` | `Saved role: editor.` |
| `The membership write is confirmed. Current access must be checked before showing its details; the write will not be resent.` | `The membership change is saved. Your access must be checked before its details are shown; the change will not be sent again.` |
| `The previous membership action remains unconfirmed. Check current access to recover.` | `The outcome of the earlier membership change is still unknown. Check your access to continue.` |
| `The write is confirmed. Refreshing current members and access.` | `The change is saved. Refreshing members and access…` |
| `The write is confirmed, but follow-up information could not refresh. Recover the read or access check; the write will not be resent.` | `The change is saved, but the member list or your access could not be refreshed. Retry the refresh; the change will not be sent again.` |
| `The membership action has an uncertain outcome. A timeout, matching current state, or missing row does not confirm whether this attempt succeeded.` | `The outcome of the membership change is unknown. A timeout, a matching member list or a missing member does not show whether it went through.` |
| `Reviewed member: 0d3f…; version: 2.` | `Reviewed member: Ana Ruiz.` |
| `Observed role: editor; version: 2. Review before a new change.` | `Current role: editor. Review before a new change.` |
| `Observe the current membership pages and use Next to locate the member. Absence is not a receipt; no write will be retried automatically.` | `Look through the member list, using Next, to find the member. A missing member does not show that the change failed; nothing is sent again automatically.` |
| `Leaving discards the draft and forgets local recovery for this incident. It cannot cancel a pending server operation or establish whether an uncertain operation succeeded.` | `Leaving discards your draft and this incident's recovery record. It does not cancel a change that is still running, and it does not show whether a change with an unknown outcome went through.` |
| `The previous action remains unconfirmed. Administrator access was lost; replay is unavailable.` | `The outcome of the earlier action is still unknown. You are no longer an administrator, so it cannot be sent again.` |
| `The previous action remains unconfirmed. Administrator access is unavailable.` | `The outcome of the earlier action is still unknown. Administrator access is unavailable.` |
| `The previous attempt remains unconfirmed. Review this new action and save explicitly.` | `The outcome of the earlier change is still unknown. Review this new change and save it yourself.` |
| `Local recovery was dismissed. The previous attempt remains unconfirmed.` | `Recovery record dismissed. The outcome of the earlier change is still unknown.` |
| `Membership confirmed: existing membership or exact request replay.` | `This person is already a member, or this change was already saved.` |

**Workbook startup preferences** (9).

| Before | Proposed |
| --- | --- |
| `View schema: Timeline (cartulary.view.timeline.v2)` | `View: Timeline (the identifier shows only for a view with no title)` |
| `These are stored pointers for a future workbook open. They need not match the active surface or the effective next startup selection.` | `These set where the workbook opens next time. They may differ from the surface that is open now.` |
| `Personal home surface update confirmed. (also clear confirmed.)` | `Personal home surface updated. (also: cleared.)` |
| `update is uncertain. Observe the current value before deciding whether to write again.` | `update: outcome unknown. Check the current value before changing it again.` |
| `update is uncertain. A current value cannot establish whether this attempt succeeded.` | `update: outcome unknown. The current value does not show whether it went through.` |
| `Observe the current value and explicitly resolve this uncertainty before another write.` | `Check the current value and resolve the earlier update before changing it again.` |
| `The update is confirmed, but its current value could not be refreshed. Retry the read; do not resubmit the acknowledged write.` | `Updated, but the current value could not be refreshed. Retry the read; do not make the change again.` |
| `The current stored value differs from the acknowledged update. Another change may have occurred.` | `The current value differs from your update. Someone may have changed it since.` |
| `Leaving forgets local pending or uncertain preference work for this incident. It cannot cancel a server request or establish whether an uncertain update succeeded.` | `Leaving discards this incident's preference changes that are still running or whose outcome is unknown. It does not cancel them, and it does not show whether they went through.` |

**Incident import** (23).

| Before | Proposed |
| --- | --- |
| `Import access could not be confirmed.` | `Import access could not be checked.` |
| `Import access is being checked. Upload is unavailable until the session is confirmed.` | `Checking import access. Upload is available when the check finishes.` |
| `Import access confirmed.` | Removed. |
| `Import access could not be confirmed. Retry access to continue.` | `Import access could not be checked. Choose Retry access to continue.` |
| `Uploading bundle and awaiting admission…` | `Uploading the bundle…` |
| `Upload admission` | `Upload status` |
| `Admission is unconfirmed. The server may have accepted this import.` | `The outcome of the upload is unknown. The import may have started.` |
| `Import admission is unconfirmed. Retry the same upload to recover.` | `The outcome of the upload is unknown. Retry the same upload to check it.` |
| `Retry sends the same file and request. Keep this tab open to retain recovery.` | `Retry sends the same file again and cannot start a second import. Recovery is lost if this tab closes.` |
| `Retry admission` | `Retry upload` |
| `This request conflicts with a previous admission. No new import was confirmed.` | `This upload conflicts with an earlier one. No new import was started.` |
| `Import admission was rejected. Review the selected bundle before submitting again.` | `The import was rejected. Review the selected bundle before uploading again.` |
| `Import accepted. Observe its job below.` | `Import started. Its progress is below.` |
| `Only imports started here are listed. This list and upload recovery stay in this tab until reload, sign-out or access loss. Server jobs may continue when you leave.` | `Only imports started in this tab are listed, until you reload or sign out. An import keeps running if you leave.` |
| `(last observed)` | `(last known)` |
| `Observation unavailable. The last validated status may be stale.` | `Progress could not be read. The status shown may be out of date.` |
| `Job observation failed. The last validated status is retained. Retry observation to recover.` | `Progress could not be read. The last known status is shown. Choose Check status to try again.` |
| `Retry observation` | `Check status` |
| `This job is no longer available. It may have expired or become inaccessible. This does not undo a committed import.` | `This import's status is no longer available. A finished import is not undone.` |
| `Cancellation is unconfirmed. Check the job status; retry cancellation only if it remains available.` | `The outcome of the cancellation is unknown. Check the import's status; cancel again only if the command is still available.` |
| `Cancellation is unconfirmed. Checking the job status.` | `The outcome of the cancellation is unknown. Checking the import's status.` |
| `The server confirmed cancellation.` | `The import was cancelled.` |
| `The action could not be confirmed. Review the current job status and retry.` | `The outcome of the action is unknown. Check the import's status and try again.` |

**Reference packs** (30).

| Before | Proposed |
| --- | --- |
| `Access could not be confirmed. Retained information may be stale.` | `Access could not be checked. What is shown may be out of date.` |
| `12 of 40 pack keys loaded` | `12 of 40 pack keys shown` |
| `selected keys are outside the loaded rows:` | `selected keys are not in the rows shown:` |
| `Refresh verifies imported packs. Refresh all covers the server's imported catalog at admission. Selection persists across filters and pages.` | `Refresh verifies imported packs. Refresh all covers every pack imported when it starts. Your selection is kept across filters and pages.` |
| `Only operations learned in this application session appear here. Leaving this panel pauses observation; it does not cancel server work.` | `Only operations started or seen since you opened Cartulary are listed. Leaving this panel stops progress updates; the operations keep running.` |
| `· Observation paused` | `· Updates paused` |
| `The last observed state is retained.` | `The last known state is shown.` |
| `Retry observation` | `Check status` |
| `Submitted; awaiting server acknowledgment.` | `Sent. Waiting for the server…` |
| `Exact request resubmitted; awaiting server acknowledgment.` | `Sent again. Waiting for the server…` |
| `Accepted for processing. Completion has not yet been confirmed.` | `Started. Not finished yet.` |
| `Committed. Catalog data may still need reloading.` | `Done. Reload the catalog to see the result.` |
| `Outcome uncertain. Recovery resends the exact captured request.` | `Outcome unknown. Recovery sends the same request again.` |
| `Cancellation submitted; awaiting acknowledgment.` | `Cancellation sent. Waiting for the server…` |
| `Cancellation outcome uncertain.` | `Cancellation outcome unknown.` |
| `Cancellation was not confirmed.` | `Cancellation was refused.` |
| `Cancellation acknowledged. This does not establish cancellation or rollback.` | `Cancellation requested. The operation may still finish, and nothing is undone yet.` |
| `The server confirmed cancellation. This does not imply rollback of earlier effects.` | `Cancelled. Changes already made are not undone.` |
| `Refresh succeeded. Returned references may omit changed versions; reload the catalog to review current state.` | `Refresh finished. Reload the catalog to see every changed version.` |
| `The operation succeeded, but its version reference could not be confirmed. Reload the catalog to review current state.` | `The operation finished, but the version it produced could not be identified. Reload the catalog to see the current state.` |
| `Activate submitted. Awaiting server acknowledgment.` | `Activate sent. Waiting for the server…` |
| `Activate committed.` | `Activate done.` |
| `Activate has an uncertain outcome. Exact request recovery is available.` | `Activate: outcome unknown. Recovery is available.` |
| `Activate observation unavailable. Retry observation is available.` | `Activate: status could not be read. Check status is available.` |
| `Activate returned an inconsistent observation. Retry observation is available.` | `Activate: the status read was inconsistent. Check status is available.` |
| `Activate cancellation acknowledged. Current state: running` | `Activate: cancellation requested. Current state: running` |
| `Activate cancellation outcome uncertain. Retry cancellation request is available.` | `Activate: cancellation outcome unknown. Retry cancellation is available.` |
| `Validation details loaded.` | Removed. |
| `Reference packs loaded` | Removed; `data-catalog-state` carries `ready`. |
| `The operation is currently unavailable. Its last observed state does not establish its current outcome.` | `This operation's status is unavailable. Its last known state may not be its current one.` |

**Original import sources** (1).

| Before | Proposed |
| --- | --- |
| `Applied 24 Dec 13:00 · Source e34c49a7-…` | `Applied 24 Dec 13:00 (the identifier stays in the source's detail, as Source ID)` |

**Network Analysis import, tables and indicator links** (3).

| Before | Proposed |
| --- | --- |
| `Mapping approval acknowledged. Selection has not yet been confirmed.` | `Mapping approved. Selection is not finished yet.` |
| `The original request remains uncertain.` | `The outcome of the original request is still unknown.` |
| `Outcome unconfirmed` | `Outcome unknown` |

**Saved graphs** (24).

| Before | Proposed |
| --- | --- |
| `Immutable results remain stable while refresh jobs produce a newer generation.` | `A result does not change. Refreshing a saved graph builds a new result.` |
| `Loading immutable graph result…` | `Loading graph result…` |
| `The immutable result could not be loaded.` | `The result could not be loaded.` |
| `Materialization failed; no successful result is available.` | `The graph could not be built; it has no result.` |
| `No materialized result yet.` | `No result yet.` |
| `The result will appear after the materialization job succeeds.` | `The result appears when the graph has been built.` |
| `Lateral movement · Creation acknowledged. Materialization is separate from this acknowledgement.` | `Lateral movement · Created. Its result is built separately.` |
| `Lateral movement · Rename acknowledged. (also: rename acknowledged.)` | `Lateral movement · Renamed. (also: renamed.)` |
| `Materialization cancellation requested; server work may continue.` | `Cancellation requested; the build may still finish.` |
| `Materialization was canceled.` | `The build was canceled.` |
| `Materialization succeeded.` | `Graph built.` |
| `Materialization running.` | `Building the graph…` |
| `Materialization queued.` | `Waiting to build.` |
| `Showing the selected immutable result. Job status is separate.` | `Showing the selected result. The build status is reported separately.` |
| `No materialized result yet. An accepted request is not a completed result.` | `No result yet. The graph has been requested but not built.` |
| `· version 3 (beside a saved graph's name)` | Removed from text; `data-declaration-version` on the row. |
| `Result gpres_4f2a… · 12 vertices · 9 edges` | Result · 12 vertices · 9 edges (`data-projection-result-id` already holds the identifier) |
| `The declaration leaves the active list. Leased immutable results remain protected.` | `The saved graph leaves the list. Results in use stay available.` |
| `Materialization runs on the server. The selected result remains available while a new result is produced.` | `The graph is built on the server. The selected result stays available while a new one is built.` |
| `Up to 64 UTF-8 bytes after normalization. Duplicate names are allowed.` | `Up to 64 characters; accented and non-Latin characters count as more than one. Two saved graphs may have the same name.` |
| `The outcome is uncertain. Exact replay uses the original request and transaction ID.` | `The outcome is unknown. Send again repeats the original request.` |
| `The selected immutable result could not be loaded. Retry the result or reload its declaration.` | `The selected result could not be loaded. Retry, or reload the saved graph.` |
| `Contributors do not match the selected immutable result.` | `Contributors do not match the selected result.` |
| `Contributors could not be loaded. Restart from the current immutable result.` | `Contributors could not be loaded. Start again from the current result.` |

**Report builder exports and reports** (4).

| Before | Proposed |
| --- | --- |
| `Export admission is unconfirmed. Recover the original request before starting another export.` | `The outcome of starting the export is unknown. Recover it before starting another export.` |
| `Cancellation could not be confirmed. Check progress and try again.` | `The outcome of the cancellation is unknown. Check progress and try again.` |
| `The request outcome is uncertain. Recover this exact request before starting another.` | `The outcome of the request is unknown. Recover it before starting another.` |
| `Cancellation is uncertain. Recover the same cancellation request.` | `The outcome of the cancellation is unknown. Recover it to check.` |

**The wider set, added 2026-12-25.** On the maintainer's "Add the wider
set". The 136 strings of F-45 were read at their sites and worded by the
vocabulary above, which gained nine rows for them. Nothing is applied.

- **119 strings are rows of their own.** 14 more are parts or twins of a row
  that shows one whole sentence.
- **Three strings stay as they are.** `Observation source` is a column of the
  flow data. `Current declaration does not match its authorized target.` and
  `The observed job identity or status progression is invalid.` are thrown
  inside the client, and the read failure's own sentence replaces them
  before anything is shown.
- **Three strings and one label join from outside the 136.** The indicator
  link dialog says `binding` in three more strings and labels the link's
  identifier `Binding`. They join so the dialog has one word.
- **Not touched:** `Enterprise bindings` and `Authentication binding` in
  Deployment users and the audit list. They name the object an administrator
  manages.
- **Three rows of the first set changed** to name a command as renamed: the
  Deployment users outcome line, one Workbook startup preferences sentence
  and one Saved graphs sentence.

Choices inside the wider set, each the maintainer's to change:

- **`Send again` is one name for eight commands.** Each stands in its own
  recovery item, beside the sentence that says what is sent. The alternative
  keeps the object in the name, such as `Send the add request again`.
- **`kept` replaces `retained`** in every sentence about a draft, a reason or
  a mapping.
- **`updates` names following a job as it runs.** `Check status` stays the
  name of one read.
- **Two more values leave text.** The table sentence loses its table version
  and the link result loses the link's identifier. Each becomes an
  attribute.
- **`accepted` is the word for a cancellation the server has.** The sentence
  says this does not show that the import stopped or that anything was
  undone.

Limits of the wider set:

- **The workbook keeps the old names.** Its own commands are still `Replay
  exact action`, `Retry exact request` and `Pause observation`, so after
  application the shell and Network Analysis say `Send again` where the
  workbook says `Replay`. A scan of `workbook`, `imports` and `services` for
  the same word list finds 311 strings (F-46).
- **Raw identifiers stay in two lines of the indicator link dialog.**
  `Indicator`, with the indicator's identifier, and the target of an
  existing indicator. Naming the indicator needs its value, which the dialog
  does not hold; I did not trace where it would come from.
- **The test count** is from a text search. `Draft retained` and `Captured
  target:` are also workbook strings, so their three hits may be the
  workbook's.

**Account settings, Deployment users and the audit lists** (5).

| Before | Proposed |
| --- | --- |
| `Display name changed elsewhere. Your edit is retained. Review the saved value before saving again.` | `Display name changed elsewhere. Your edit is kept. Review the saved value before saving again.` |
| `Previous navigation retains at most 20 pages. Use First page to restart. (two audit lists)` | `Previous goes back at most 20 pages. Use First page to start over.` |
| `Saving the captured changes. Newer edits will keep this dialog open.` | `Saving the changes as they were when you chose Save. Newer edits will keep this dialog open.` |
| `Replay exact action` | `Send again` |
| `Administrator response did not match the captured action. Review current state.` | `The server's answer did not match the action you sent. Review the current state.` |

**Controls drawer and incident creation** (2).

| Before | Proposed |
| --- | --- |
| `Inspect retained source files and original mappings.` | `Inspect the source files kept from imports and their original mappings.` |
| `Closing this form does not cancel creation. Keep this tab open to retain recovery.` | `Closing this form does not cancel creation. Keep this tab open so that recovery stays available.` |

**Incident lifecycle** (11).

| Before | Proposed |
| --- | --- |
| `Only current incident admins can close, reopen or replay. Other current members retain authorized reads.` | `Only current incident admins can close, reopen or send an action again. Other current members can still read.` |
| `Only current incident admins can close, reopen or replay. Your local reason and recovery are retained.` | `Only current incident admins can close, reopen or send an action again. Your reason and the recovery record are kept.` |
| `The original dispatch has not settled. A timeout cannot establish server cancellation; another lifecycle dispatch remains unavailable.` | `The original request has not finished. A timeout does not show that the server stopped it; another close or reopen stays unavailable until it finishes.` |
| `Closing does not save or discard local work. Reopen permits new authorized source-data writes; retained rejected drafts require a fresh user action.` | `Closing does not save or discard unsaved work. Reopening allows authorized edits again; a rejected draft that was kept is sent only when you act on it.` |
| `Current access could not be checked. Local work is retained.` | `Current access could not be checked. Your unsaved work is kept.` |
| `Captured reason:` | `Reason as sent:` |
| `Replay sends the original action and captured reason, even if the current incident has changed. It does not send your newer reason input.` | `Send again sends the original action with the reason as sent, even if the incident has changed since. It does not send a reason you typed later.` |
| `Replay original action` | `Send again` |
| `Review cancelled. Your reason is retained.` | `Review cancelled. Your reason is kept.` |
| `The action was not sent. Refresh and review your retained reason before acting.` | `The action was not sent. Refresh, and review your reason before acting.` |
| `Local reason discarded. The captured server action and its recovery remain unresolved.` | `Reason discarded. The action already sent, and its recovery record, are still unresolved.` |

**Memberships** (11).

| Before | Proposed |
| --- | --- |
| `Current membership access could not be checked. Your draft is retained; check access to continue.` | `Current membership access could not be checked. Your draft is kept; check access to continue.` |
| `Current access is unavailable. Membership editing is suspended; your draft is retained.` | `Current access is unavailable. Membership editing is suspended; your draft is kept.` |
| `A previously admitted membership request is still settling. New membership writes are unavailable until its transport settles.` | `An earlier membership change has not finished. New membership changes are unavailable until it does.` |
| `The saved membership changed. Your draft is retained and needs review against current membership.` | `The saved membership changed. Your draft is kept; review it against the current membership.` |
| `Observe current membership` | `Check current membership` |
| `Review observed membership` | `Review current membership` |
| `Previous navigation retains up to 20 pages. First page always starts a new live read.` | `Previous goes back up to 20 pages. First page always reads the list again.` |
| `Replay exact add request` | `Send again` |
| `Recovery writes require current administrator access and a settled transport.` | `Recovery needs current administrator access, and the earlier request must have finished.` |
| `The incident must retain an administrator. Another current administrator is required before this change.` | `The incident must keep an administrator. Another current administrator is needed before this change.` |
| `The membership changed after it was reviewed. Observe current membership and review a new action.` | `The membership changed after you reviewed it. Choose Check current membership and review a new change.` |

**Promoted fields** (6).

| Before | Proposed |
| --- | --- |
| `Current incident access could not be checked. Your local work is retained.` | `Current incident access could not be checked. Your unsaved work is kept.` |
| `The incident changed. Your exact draft is retained; review current values before saving again.` | `The incident changed. Your draft is kept as you left it; review the current values before saving again.` |
| `Your local changes are retained. Editing eligibility and current values must be reviewed before saving.` | `Your unsaved changes are kept. Check that you can still edit, and review the current values, before saving.` |
| `Observe current values` | `Check current values` |
| `Save was not sent. Check current access and review your retained changes before saving.` | `The save was not sent. Check your access and review your changes before saving.` |
| `Local edits were discarded. This cannot cancel the previous server operation; its result still needs observation.` | `Your edits were discarded. This does not cancel the earlier save; its outcome still has to be checked.` |

**Reference packs** (6).

| Before | Proposed |
| --- | --- |
| `Retry exact request` | `Send again` |
| `Retained by a snapshot, report, or imported incident. Removal is unavailable.` | `In use by a snapshot, report or imported incident. Removal is unavailable.` |
| `These verification details describe current administrative state. Snapshots and reports retain the provenance captured with their exact pack set.` | `These verification details describe the catalog as it is now. A snapshot or report keeps the details of the pack set it was made with.` |
| `The replacement registry is incompatible with retained records or required Base entries.` | `The replacement registry is incompatible with kept records or required Base entries.` |
| `Historical artifacts retain this version. It cannot be removed while those references exist.` | `A snapshot, report or imported incident still uses this version. It cannot be removed while one does.` |
| `The transaction identifier conflicts with an existing request. Review current state; this request cannot be replayed with different content.` | `This request conflicts with an earlier one. Review the current state; a request cannot be sent again with different content.` |

**Indicator links** (25).

| Before | Proposed |
| --- | --- |
| `Graph links retain at most N source references.` | `A graph link keeps at most N source references.` |
| `Link this canonical IP endpoint to an indicator in this incident. Linking creates or reuses a binding; flow rows and indicator observations stay unchanged.` | `Link this canonical IP endpoint to an indicator in this incident. An existing link is reused; flow rows and the indicator's observations stay unchanged.` |
| `Captured target:` | `Target of this request:` |
| `Waiting to dispatch this captured request…` | `Waiting to send this request…` |
| `Linking… Waiting for the binding receipt.` | `Linking… Waiting for the server.` |
| `Indicator binding receipt` | `Indicator link result` |
| `Indicator binding created.` | `Indicator link created.` |
| `Existing indicator binding reused.` | `Existing indicator link reused.` |
| `Recovered by replaying the exact original request.` | `Recovered by sending the original request again.` |
| `Binding, with the link's identifier` | Removed from text; `data-indicator-link-id` on the result. |
| `12 source references retained from 40 matching rows.` | `12 source references kept from 40 matching rows.` |
| `This receipt retains the binding's original creation metadata.` | `The details shown are from when the link was first created.` |
| `Closing this dialog only dismisses it. Server work may continue. Use indicator link recovery to review this captured request.` | `Closing this dialog does not cancel the request, which may still finish. Use indicator link recovery to review it.` |
| `Replay exact request` | `Send again` |
| `This removes the recovery copy from this workbook session. Indicators or bindings may already exist on the server. It does not undo linking.` | `This removes the recovery copy from this workbook session. The indicator or the link may already exist on the server. It does not undo linking.` |
| `The link may have committed. Replay this exact request to recover its receipt; a new transaction ID would be a different request.` | `The link may have been made. Choose Send again to get its result; starting over would make a second request.` |
| `The captured source is stale. Select the endpoint again.` | `The endpoint has changed since you selected it. Select it again.` |
| `The request was not dispatched before the observation window ended. Review access and retry this captured request.` | `The request was not sent in time. Review your access and try this request again.` |
| `The source, confirmation or authority changed before dispatch. Nothing was sent by this invocation.` | `The source, your confirmation or your access changed before sending. Nothing was sent.` |
| `The request was not dispatched. Review current access before retrying.` | `The request was not sent. Review your access before trying again.` |
| `This invocation was not dispatched. (after another sentence)` | `Nothing was sent this time.` |
| `The server response did not establish whether linking committed. Recover this exact request before starting another link.` | `The server's answer did not show whether the link was made. Recover this request before starting another link.` |
| `The link response could not be verified. The binding may exist. Recover this exact request before starting another link.` | `The server's answer could not be verified. The link may have been made. Recover this request before starting another link.` |
| `Draft retained` | `Draft kept` |
| `Review captured link request` | `Review link request` |

**Network Analysis import and mapping** (22).

| Before | Proposed |
| --- | --- |
| `Saved graphs use their saved queries. The unsaved exploration draft is retained.` | `Saved graphs use their saved queries. Your unsaved exploration draft is kept.` |
| `Closed, read-only. Your mapping draft is retained for copying.` | `Closed, read-only. Your mapping draft is kept for copying.` |
| `Access changed. Review and preview the retained mapping before a fresh action.` | `Access changed. Review and preview the kept mapping before acting again.` |
| `Uploading CSV; awaiting acknowledgement.` | `Uploading CSV. Waiting for the server…` |
| `Selection acknowledged. Apply has not yet been submitted.` | `Selection done. Apply has not been sent yet.` |
| `The import acknowledgement could not be correlated.` | `The server's answer could not be matched to this import.` |
| `Observation paused. Server work may continue; resume the known job.` | `Updates paused. The import may still be running; choose Resume updates.` |
| `Preview the retained submitted mapping under current access before recovering this request.` | `Preview the mapping as sent, with your current access, before recovering this request.` |
| `The acknowledged approval differs from the current preview. Review the retained request; selection and apply remain blocked.` | `The approval the server has differs from the current preview. Review the request as sent; selection and apply stay blocked.` |
| `Cancellation acknowledged. This does not establish rollback or a terminal outcome.` | `Cancellation accepted. This does not show that the import has stopped or that anything was undone.` |
| `Review retained import` | `Review import` |
| `Mapping retained` | `Mapping kept` |
| `The apply request may have reached the server. Its submitted intent is retained. Retry the exact request to determine its disposition.` | `The apply request may have reached the server. It is kept as sent. Choose Send again to find out what happened to it.` |
| `Running · observing. (also: current observation; observation paused)` | `Running · updating. (also: up to date; updates paused)` |
| `acknowledged; terminal job outcome shown above` | `accepted; the import's final state is shown above` |
| `acknowledged; awaiting terminal job outcome` | `accepted; waiting for the import to end` |
| `The retained draft is available for copying.` | `The kept draft can be copied.` |
| `Return to Network Analysis to resume observation or recover table handoff.` | `Return to Network Analysis to resume updates or to recover the table.` |
| `Retry exact request` | `Send again` |
| `Resume observation` | `Resume updates` |
| `Pause observation` | `Pause updates` |
| `Retained mapping draft (copy only)` | `Kept mapping draft (copy only)` |

**Network Analysis tables and requests** (16).

| Before | Proposed |
| --- | --- |
| `Type the captured table name exactly to confirm deletion.` | `Type the table's name exactly to confirm deletion.` |
| `Table mutation authority changed before dispatch.` | `Your access to change tables changed before sending.` |
| `Table changed before dispatch. Review the current table.` | `The table changed before sending. Review the current table.` |
| `Captured table:` | `Table:` |
| `Waiting for acknowledgement. Closing stops observation; the server may still complete the request.` | `Waiting for the server. Closing stops the wait; the request may still finish.` |
| `The outcome is unknown. Replay sends the same transaction and request; it does not create a new change.` | `The outcome is unknown. Send again repeats the same request; it does not make a second change.` |
| `The rename was acknowledged at table version 3. This receipt records that operation; current table metadata is loaded separately.` | `The rename is done. The table's current details are read separately.` |
| `Replay exact request` | `Send again` |
| `The acknowledgement was not received. The request may have committed. Replay the exact request to recover its receipt.` | `No answer came back. The change may have been saved. Choose Send again to get its result.` |
| `The acknowledgement does not match this request. Replay the exact request to recover its receipt.` | `The server's answer does not match this request. Choose Send again to get its result.` |
| `Review retained table change` | `Review table change` |
| `Table draft retained` | `Table draft kept` |
| `The server response did not establish whether the request committed. Replay the exact request.` | `The server's answer did not show whether the change was saved. Choose Send again.` |
| `The acknowledgement could not be verified. Replay the exact request to recover.` | `The server's answer could not be verified. Choose Send again to recover.` |
| `The rejection envelope is invalid. The original write may have committed; replay this exact attempt to recover.` | `The server's refusal could not be read. The change may have been saved; choose Send again to recover.` |
| `The server returned an invalid acknowledgement. The request may have committed. Replay the exact attempt to recover.` | `The server's answer could not be read. The change may have been saved. Choose Send again to recover.` |

**Saved graphs** (24).

| Before | Proposed |
| --- | --- |
| `Loading saved graph declarations…` | `Loading saved graphs…` |
| `Resume observation` | `Resume updates` |
| `Resume observation for` | `Resume updates for` |
| `Resume operation observation` | `Resume updates` |
| `Result access was withdrawn. Reload the declaration to review its current binding.` | `Access to this result was withdrawn. Reload the saved graph to see its current result.` |
| `The selected result is unavailable until its declaration is revalidated.` | `The selected result is unavailable until the saved graph is checked again.` |
| `The job succeeded. Reload the declaration to observe its selected result.` | `The graph was built. Reload the saved graph to see its result.` |
| `The captured query includes` | `This request's query includes` |
| `Submitting the captured request. Closing this dialog does not cancel server work.` | `Sending the request. Closing this dialog does not cancel it.` |
| `Replay exact attempt` | `Send again` |
| `Saved graphs could not be read. Reload to recover current declarations.` | `Saved graphs could not be read. Reload to see them.` |
| `A secure transaction identifier could not be generated. Nothing was submitted.` | `The request could not be prepared. Nothing was sent.` |
| `The captured graph or authority changed. Review its current state before submitting.` | `The saved graph or your access changed. Review its current state before sending.` |
| `The captured authority changed before dispatch. Review current access.` | `Your access changed before sending. Review your current access.` |
| `The captured target changed before dispatch. Review its current state.` | `The saved graph changed before sending. Review its current state.` |
| `The request was stopped before dispatch. Nothing was submitted. Review current access before trying again.` | `The request was stopped before sending. Nothing was sent. Review your access before trying again.` |
| `Observation stopped. Server work may continue; resume when ready.` | `Updates stopped. The build may still be running; resume when ready.` |
| `Observation stopped after navigation. Server work may continue.` | `Updates stopped when you left. The build may still be running.` |
| `The current declaration could not be read. Reload to recover.` | `The saved graph could not be read. Reload to try again.` |
| `The result binding changed. Reload the current declaration.` | `The saved graph has a different result now. Reload the saved graph.` |
| `Observation stopped. Server work may continue. Resume observation or reload the declaration.` | `Updates stopped. The build may still be running. Choose Resume updates or reload the saved graph.` |
| `Job status could not be observed. Server work may continue.` | `The build's status could not be read. It may still be running.` |
| `Job status could not be observed. This does not prove failure or cancellation. Resume observation or reload the declaration.` | `The build's status could not be read. This does not show that it failed or was canceled. Choose Resume updates or reload the saved graph.` |
| `The acknowledgement was not received. The request may have committed. Replay this exact attempt to recover its receipt.` | `No answer came back. The change may have been saved. Choose Send again to get its result.` |

**Reports** (3).

| Before | Proposed |
| --- | --- |
| `Job status is unavailable. Refresh to resume observation.` | `The job's status is unavailable. Refresh to resume updates.` |
| `Observation is paused. Refresh to check the job; server work may continue.` | `Updates are paused. Refresh to check the job; it may still be running.` |
| `No transferred report files are retained for this incident.` | `This incident has no transferred report files.` |

### 9.28 WS-7: the accepted strings applied, 2026-12-25

On the maintainer's "Accept the strings". The 304 rows of §9.27 are applied
in the order that section gives: facts that tests waited on became
attributes, the strings changed, assertions on old text moved, a lint rule
holds the result, and the goldens were refreshed once after review. Nothing
is committed.

#### What is built

- **Strings.** A script that uses the TypeScript parser replaced 251 whole
  strings in 50 files. Rows that change structure (a status removed, a fact
  stated in words, a value moved to an attribute) were applied by hand. 55
  product modules and the selector contract changed.
- **Selector contract.** `target-user-detail` and `summary-card` joined the
  application selectors. `incidentMembershipVersionTestId` and its `version`
  prefix left with the element they named.
- **One rename in code.** `stillUnconfirmedText` is `stillUnknownText`, with
  its sentence, in 15 files.
- **Capture rules.** Three `graph-result-id` rules left
  `tools/frontend_visual_normalization.json`: the identifier they hid is no
  longer text.
- **Tests.** 25 browser spec and support files and 23 unit test files moved
  to the new wording or to an attribute. No title changed.

Facts that left the text and where a test reads them now:

| Fact | Attribute | On |
| --- | --- | --- |
| A user's version | `data-user-version` | The user detail |
| The version an edit starts from | `data-base-user-version` | The user form |
| An incident's version | `data-incident-version` | The summary card, the lifecycle state and review lines, and the promoted fields' note |
| A membership's version | `data-membership-version` | The member card, the role editor, and the saved-role and recovery lines |
| Whether the Controls panels are loaded | `data-incident-controls-load-state` | The root of each Controls panel; it was there already |
| Whether the reference pack catalog is loaded | `data-catalog-state` | The list status |
| An indicator link's identifier | `data-indicator-link-id` | The link result |
| A saved graph's version | `data-declaration-version` | The operation's target line |
| A table's version | `data-table-version` | The line that reports a finished rename or deletion |
| A saved graph result's identifier | `data-projection-result-id` | The result; it was there already |

#### The wording rule (G-24's guard)

- **Where.** Policy key `interface_text_term_checks` in
  `tools/frontend_import_boundaries.json`, rule
  `frontend-runtime-interface-system-terms`. It runs in
  `make lint CHECK=frontend-boundary`, which `make check` runs.
- **Terms.** The four that Design §12.8 names: `materialized`, `durable`,
  `confirmed`, `queue unit`. A term matches inside a word and in any case,
  after white space is collapsed, so `Unconfirmed` fails too.
- **Interface text.** JSX text, or a string or template part that reads as
  text: it holds white space, begins with a capital letter, or ends a
  sentence. A lower-case token is a code's own word and is not text.
- **Areas.** `.ts` and `.tsx` under `app`, `networkFlow`, `reportBuilder`,
  `reporting` and `shared`; tests and test support are left out. There is no
  exception list and no exclusion by position. A probe showed the tree
  passes without one.
- **Harness specification.** Unchanged. No `CHECK` value is added and the
  specification does not name the policy's rules; I read its
  static-analysis row and its lint `CHECK` list. The stored-timestamp rule
  of WS-3 and the selector check of WS-1 stand on the same footing.
- **Shape check.** The policy file's shape check knows the new key.

Limits of the rule:

- It reads one string at a time. A sentence assembled from parts is not
  seen whole.
- It has no allowance for a string that Core or Design fixes. No such
  string holds a term today.
- The words of the wider set (`observation`, `replay`, `binding` and the
  others) are not in it. Only the four adopted terms are.
- The workbook is outside it. Run over the whole client, the rule finds 43
  strings: 40 in the workbook, 2 in `services` and 1 in `imports` (F-46).

#### Corrections to the plan

- **The role editor kept an identifier.** The first application left the
  account identifier in the role editor's heading and field label, against
  the accepted row. The visual review found it and it was removed before
  the refresh.
- **No new load attribute.** The row named a new attribute for "Controls
  are loaded". The panels already carried
  `data-incident-controls-load-state`, so tests wait on that.
- **`Member since` shows date and time.** The card uses the shared
  timestamp part and reads `Member since 2026-08-01 00:00:00 UTC`. The
  row's illustration read `Member since 3 Dec`.
- **One command renamed without a row.** `Retry cancellation request` is
  `Retry cancellation`, because an accepted announcement names the command
  that way.
- **Two sentences applied, then restored.** I first gave two Reference
  packs cancellation sentences the wider set's `accepted` wording. The
  first set's rows say `requested`, and D-7 has strings accepted before
  they are applied, so both rows stand exactly as accepted. F-47 is what
  that wording shows.
- **Old wording in tests took three sweeps.** A search for whole old
  strings missed fragments and patterns: 12 unit rows and 14 browser rows
  failed on them. A sweep by word groups of the strings that left
  production found the rest before the last runs. Two hits stay, both a
  fixture's own text.

#### Checks

- **Before the change.** Tests were moved to the attributes first, and the
  `web.application` slice then failed on 5 rows as intended.
- **The rule.** Two seeded tests: seven findings in a panel and a model
  (JSX text over two lines, a string, a template part, a `.ts` module), and
  none for a code's own word, a file outside the areas or a test. The first
  failed before the rule existed. Eight faults put into the rule each fail
  a seeded test: text test removed, area test removed, white space kept,
  case kept, `.ts` skipped, sentence end not text, capital not text, rule
  not run.
- **Closing scan.** A parser scan of the three areas, `shared`, the
  preferences panel and Committed sources finds no interface string with
  `confirmed`, `uncertain`, `materializ`, `durable` or `queue unit`.

#### Verification

| Check | Result |
| --- | --- |
| `web.application` slice with tests moved and the product unchanged (`ws7-red-app-20261225a`) | 5 rows failed as intended |
| The boundary lint's tests, run directly | 100 passed |
| `make format`, `make generate`; `make lint` for types, frontend, frontend-boundary and scripts; `make source-check` for generated, catalog and schema; `make frontend-fallow-static` | Pass on the final files |
| Unit slices `web.networkflow` and `package.ui` (`ws7-nf-20261225b`, `ws7-ui-20261225b`) | 66 and 13 rows passed |
| `web.application` slice (`ws7-app-20261225b`) | 99 passed, 6 failed on tests that waited on a removed status or an old sentence; repaired |
| `make test-slice AFFECTED=check` over the changed paths (`ws7-affected-20261225a`, `-b`) | 708 passed and 6 failed on old wording in tests; 714 passed after the repair |
| Accessibility, stateful and functional suites (`ws7-a11y-20261225a`, `ws7-stateful-20261225a`, `ws7-functional-20261225a`) | 59, 58 and 454 passed; 14 rows failed, each on a test that still expected old text or an identifier in text |
| Those 14 rows after the repair, by owner in six runs (`ws7-fix-*`) | Pass |
| 60 rows that only `ci` runs and no other run here held, by owner in 13 runs (`ws7-cio-*`) | Pass |
| 39 rows that drive the membership panel, after the role editor's change, in seven runs (`ws7-mem-*`) | Pass |
| Visual suite before the refresh, three times (`ws7-visual-20261225a` to `-c`) | 81 captures differed in 11 rows; I reviewed each |
| `make browser-e2e-visual-update` (`ws7-visual-update-20261225a`) | Replaced exactly those 81 |
| Visual suite after the refresh, twice (`ws7-visual-20261225d`, `-e`) | 56 passed in each |
| `make lint-markdown` | Pass |

I ran the suites for one reason: the change alters text and accessible
names on every panel of the shell and on Network Analysis, and browser rows
of many owners read them.

Rows only `ci` runs: `make test-affected TARGET=ci` reaches 1,367 rows for
the changed paths, 703 of them in the `check` set. Of the other 664, the
four suites hold 585 and 60 ran by owner. The remaining 19 are operations
that `ci` runs whatever changed; they were not run.

#### Visual review

- **What differed.** 81 captures in 11 rows. The first pass showed 72: the
  Incident import row stopped on an assertion that still expected old text
  and hid 9. The third pass, on the final files, shows all 81 and no error
  other than a picture.
- **How it was reviewed.** Each capture as a pair of crops of the changed
  region, golden over new, on contact sheets: all 72 of the first pass, then
  the 9 new ones and the 8 Memberships captures that the role editor's
  change altered. The other 64 of the third pass are the images reviewed in
  the first; nine of them differ from it by 2 to 27 pixels of one to three
  levels, which is rendering noise.
- **By panel.** Lifecycle 11, Reference packs 13, Promoted fields 12,
  Incident import 17, Memberships 9, Workbook startup preferences 6,
  incident creation 4, Network Analysis 4, Account settings 2, the account
  menu 2, the saved-view bar 1.
- **What the differences are.** Changed sentences and command names in
  every capture. The summary card loses its `Direct retrieval` line and its
  `Version` pill. The member card shows `Member since` where it showed the
  account identifier and `Version 1`. Two saved-graph captures lose the
  result identifier. Removed statuses (`Incident controls synced.`,
  `Reference packs loaded`, `Deployment users loaded`) move the content
  under them up by a line.
- **Layout effects.** The creation recovery sentences now wrap to a second
  line, and the zoomed capture scrolls further for it. `Check current
  values` is shorter than the name it replaces, so the two review commands
  fit one line at the narrow width.
- **The refresh.** Goldens were copied to the scratchpad first. The update
  replaced exactly the 81 files, and each new golden equals its reviewed
  image within two levels.

#### Where the gaps stand

- **G-24: done.** No interface string of the three areas or `shared` says
  `confirmed` or `unconfirmed`, and the rule keeps it so.
- **G-23: the accepted strings are applied; its criterion is not fully
  met.** Two version counters remain in text (a user row in the list, an
  incident row in the directory), and the lifecycle review shows the
  incident's identifier under its key and title. None was in an accepted
  row. They are among the additions below. Two raw identifiers stay in the
  indicator link dialog, as §9.27 said.

#### Proposed additions (applied in §9.29)

33 rows that neither accepted set holds. D-7 has strings accepted before
they are applied, so none was applied in this step; the maintainer accepted
them afterwards and §9.29 records their application. Why each was missed:

- **14 in two Controls panels** whose files lie outside the directories the
  scans read: `workbook/preferences` and Committed sources in `imports`.
  The accepted rows for those panels came from the walk, not from a scan.
- **4 say `is still settling`.** The scan matched `settle`.
- **9 say `may be stale`.** `stale` was never a scan word. The vocabulary's
  rule for it was applied only to strings that held another scanned word.
- **2 word forms** the scan did not match: `unobserved` and `Capture`.
- **4 found in the visual review and the closing scan:** two version
  counters written as `v` and a number, an identifier with no word beside
  it, and one command that has two names.

The wording follows the accepted vocabulary. `Write captured target again`
becomes `Set this value again`, not `Send again`, because it sends a new
request. Not checked: whether Core fixes the incident's identifier in the
lifecycle review; one search of Core 01, Core 03 and Design found no such
sentence.

**Workbook startup preferences**

| Where | Before | Proposed |
| --- | --- | --- |
| `WorkbookPreferencesPanel.tsx:68` | Keeping the observed value. No new write was sent. The earlier result remains unknown. | Keeping the current value. Nothing new was sent. The outcome of the earlier update is still unknown. |
| `WorkbookPreferencesPanel.tsx:72` | Home request sent. Waiting for acknowledgement… | Home update sent. Waiting for the server… |
| `WorkbookPreferencesPanel.tsx:172` | Displayed stored value is retained and may be stale. Refresh this resource. | The value shown may be out of date. Refresh to read it again. |
| `WorkbookPreferencesPanel.tsx:182` | The earlier transport has not settled. Timeout or abort does not establish server cancellation. | The earlier request has not finished. A timeout does not show that the server stopped it. |
| `WorkbookPreferencesPanel.tsx:286` | Captured target: View: Timeline | Value you sent: View: Timeline |
| `WorkbookPreferencesPanel.tsx:289` | Current observation: View: Hosts | Current value: View: Hosts |
| `WorkbookPreferencesPanel.tsx:295` | Refresh after the earlier transport settles. | Refresh once the earlier request has finished. |
| `WorkbookPreferencesPanel.tsx:298` | A matching GET is not a receipt for this attempt. Writing again sends a new request and may overwrite an intervening preference change. Keeping the observed value ends only local recovery; it cannot cancel or undo the earlier request. | A matching current value does not show that this update went through. Setting the value again sends a new request and may overwrite a change made since. Keeping the current value only ends recovery here; it does not cancel or undo the earlier request. |
| `WorkbookPreferencesPanel.tsx:327` | Write captured target again | Set this value again |
| `WorkbookPreferencesPanel.tsx:345` | Keep observed value | Keep current value |
| `WorkbookPreferenceController.ts:396` | Home recovery ended. Keeping the observed value; no write was sent. | Home recovery ended. Keeping the current value; nothing was sent. |
| `workbookPreferenceModel.ts:169` | The observation deadline expired. This does not establish server cancellation. | The request took too long. This does not show that the server stopped it. |
| `workbookPreferenceModel.ts:171` | Current access could not be checked. Local recovery is retained. | Current access could not be checked. The recovery record is kept. |

**Original import sources**

| Where | Before | Proposed |
| --- | --- | --- |
| `CommittedSourcesPanel.tsx:108` | Retained source files and the mappings used when they were applied. Current records may have been edited since import. | Source files kept from imports, and the mappings used when they were applied. Current records may have been edited since import. |

**A request that has not finished**

| Where | Before | Proposed |
| --- | --- | --- |
| `IncidentMetadataPanel.tsx:236` | A previous request is still settling. Saving becomes available when it finishes. | An earlier request has not finished. Saving becomes available when it does. |
| `accountSecurityModel.ts:361` | An earlier authentication request is still settling. Reload if it does not finish. | An earlier authentication request has not finished. Reload if it does not. |
| `authenticationModel.ts:209` | An earlier sign-in request is still settling. Check the current session or reload if it does not finish. | An earlier sign-in request has not finished. Check the current session, or reload if it does not. |
| `authenticationModel.ts:349` | An earlier authentication request is still settling. Check the current session or reload if it does not finish. | An earlier authentication request has not finished. Check the current session, or reload if it does not. |

**What is shown may be out of date**

| Where | Before | Proposed |
| --- | --- | --- |
| `DeploymentAuditPanel.tsx:288` | Displayed events may be stale; the latest read did not replace them. | The events shown may be out of date; the latest read did not replace them. |
| `IncidentLifecyclePanel.tsx:197` | Current incident state could not be refreshed. Displayed values may be stale. | Current incident state could not be refreshed. What is shown may be out of date. |
| `IncidentMembershipAuditPanel.tsx:325` | Previous results; displayed events may be stale. | Previous results; the events shown may be out of date. |
| `IncidentMembershipManagementPanel.tsx:145` | Membership refresh failed. Previously loaded members may be stale. | Membership refresh failed. The members shown may be out of date. |
| `IncidentMetadataPanel.tsx:134` | Metadata refresh failed. Displayed values may be stale. | Metadata refresh failed. What is shown may be out of date. |
| `administrativeAuditController.ts:353` | Audit refresh failed. Displayed events may be stale. Try the read again. | Audit refresh failed. The events shown may be out of date. Try the read again. |
| `administrativeAuditClient.ts:130` | Audit refresh failed. Displayed events may be stale. Try the read again. | Audit refresh failed. The events shown may be out of date. Try the read again. |
| `incidentMembershipAuditController.ts:424` | Membership audit refresh failed. Displayed events may be stale. Try the read again. | Membership audit refresh failed. The events shown may be out of date. Try the read again. |
| `referencePackAdminModel.ts:210` | Previously loaded reference packs may be stale | The reference packs shown may be out of date |

**Saved graphs**

| Where | Before | Proposed |
| --- | --- | --- |
| `NetworkFlowSavedGraphPanel.tsx:251` | Status unobserved | Status not read yet |
| `savedGraphOperation.ts:231` | Capture a current graph before submitting. | Select a current graph before submitting. |

**A version counter in text**

| Where | Before | Proposed |
| --- | --- | --- |
| `DeploymentUsersPanel.tsx:274` | v3 · active · deployment admin, under a user's name in the list | Active · Deployment administrator, or Inactive · Standard user; `data-user-version` on the row |
| `IncidentLanding.tsx:262` | v3, under an incident's title in the directory | Removed from text; `data-incident-version` on the row |

**An identifier beside a name**

| Where | Before | Proposed |
| --- | --- | --- |
| `IncidentLifecyclePanel.tsx:298` | The incident's identifier, under its key and title in the review | Removed from text; `data-incident-id` on the review |

**One command, one name**

| Where | Before | Proposed |
| --- | --- | --- |
| `IncidentImportPanel.tsx:396` | Refresh job status, and Refreshing job status… while it runs | Check status, and Checking status… |

#### Not covered

- **`make check` and `make ci`** were not run, nor the 19 operations that
  `ci` runs whatever changed.
- **The suites as wholes** ran once, before the test repairs and the role
  editor's change. After them, the 14 failed rows, the 39 membership rows
  and the visual suite ran.
- **Attributes.** The 5 rows of the red run prove the user and incident
  attributes. The tests that read `data-catalog-state`,
  `data-indicator-link-id`, `data-declaration-version`,
  `data-table-version` and `data-membership-version` were not proved by
  taking the attribute away.
- **No seeded review session.** I looked at the differing captures only.
  Whether each sentence fits at widths that no capture holds is not known.
- **Server behaviour** behind sentences such as "cannot start a second
  import" is taken from the earlier wording, as in §9.27.
- **The workbook keeps the old vocabulary** (F-46), so the shell says `Send
  again` where the workbook says `Replay`.

#### Found outside the slice

Recorded as F-47 to F-50 in §9.2 and not fixed:

- **F-47:** Reference packs shows the cancellation-requested sentence on an
  operation that is already cancelled.
- **F-48:** Reference packs joins three counts to their nouns by hand (`1
  pack keys selected`).
- **F-49:** the incident directory shows two empty-list messages at once.
- **F-50:** system words outside both word lists that the review met, and
  two spellings of "cancelled" side by side.

### 9.29 WS-7: the 33 further strings applied, 2026-12-25

On the maintainer's "Apply the 33". The rows proposed in §9.28 are applied
as proposed, with 26 goldens refreshed once after review. G-23's criterion
is now met. Nothing is committed.

#### What is built

- **Strings.** The parser script replaced 30 strings in 18 files. Four
  structural rows were applied by hand: the user row, the directory row, the
  review's identifier, and the import command's name, whose two names are
  now one `Check status`. 20 product modules changed.
- **Capture rules.** Seven `lifecycle-incident-id` rules left
  `tools/frontend_visual_normalization.json`: the identifier they hid is no
  longer text.
- **Tests.** Five unit test files and seven browser spec files moved to the
  new wording or to an attribute. No title changed.

Facts that left the text:

| Fact | Attribute | On |
| --- | --- | --- |
| A listed user's version | `data-user-version` | The user's row in the list |
| A listed incident's version | `data-incident-version` | The incident's row in the directory |
| The incident's identifier in a lifecycle review | `data-incident-id` | The review |

#### Corrections to §9.28

- **A test of §9.28 passed by timing.** An accessibility step asserted a
  visible status on Promoted fields after the panel opened. The accepted
  rows removed that panel's at-rest status (`Incident controls synced.`), so
  the step passed only when it caught `Loading promoted fields…`. It passed
  in §9.28's rerun and failed in this step's suite. The step now reads the
  panel's load state and asserts that the panel keeps one polite status
  region. Five repeated runs under load pass.
- **G-23.** Its three remaining places are applied here, so its criterion
  is met: a scan of the three areas for a version written as `v` or
  `Version` and a number, and for an identifier drawn alone on a line, finds
  two things only. The user detail keeps its labelled `User ID`, an accepted
  row of §9.27, and a reference pack's own release version stays in a
  checkbox's name.

#### Checks

- **Before the change.** Three unit checks were added inside registered
  tests: the user row's attribute and words, the directory row's attribute
  with no `v1` text, and the review's attribute with no identifier in text.
  All three failed on the unchanged product.
- **In a browser.** The lifecycle row asserts the review's
  `data-incident-id`. It was not proved by taking the attribute away.

#### Verification

| Check | Result |
| --- | --- |
| The three new unit checks on the unchanged product (`ws7add-red-20261225a`) | 93 rows passed, 3 failed as intended |
| `make format`; `make lint` for types, frontend and frontend-boundary; `make source-check` for schema, generated and catalog; `make frontend-fallow-static` | Pass on the final files |
| `make test-slice AFFECTED=check` over the changed paths (`ws7add-affected-20261225a`) | 279 rows passed |
| Stateful suite (`ws7add-stateful-20261225a`) | 59 passed |
| Accessibility suite (`ws7add-accessibility-20261225a`) | 59 passed, 1 failed: the Promoted fields step above |
| That row after the repair, five times under load (`ws7add-a11y-stress-20261225a`) | Pass |
| Functional suite (`ws7add-functional-20261225a`) | 465 passed, 1 failed: the Network Analysis delete-notice row (F-51) |
| That row alone, unchanged (`ws7add-delete-row-20261225a`) | Pass |
| 32 rows that only `ci` runs and no suite holds, by owner in ten runs (`ws7add-cio-*`) | Pass |
| Visual suite before the refresh (`ws7add-visual-20261225a`) | 26 captures differed in 8 rows, with no error other than a picture; I reviewed each |
| `make browser-e2e-visual-update` (`ws7add-visual-update-20261225a`) | Replaced exactly those 26 |
| Visual suite after the refresh, twice (`ws7add-visual-20261225b`, `-c`) | 56 passed in each |
| `make lint-markdown` | Pass |

I ran the suites for one reason: the directory row that every browser flow
opens an incident from lost an element, and commands on several panels
changed their names.

`make test-affected TARGET=ci` reaches 910 rows for the changed paths, 268
of them in the `check` set. Of the other 642, the four suites hold 593 and
32 ran by owner. The remaining 17 are operations that `ci` runs whatever
changed; they were not run.

#### Visual review

- **What differed.** 26 captures in 8 rows: lifecycle 7, Incident import 9,
  Workbook startup preferences 3, the account menu 2, membership audit 2,
  administrative audit 1, Memberships 1, Promoted fields 1.
- **How it was reviewed.** Each capture as a pair of crops of the changed
  region, golden over new, on seven contact sheets.
- **What the differences are.** The applied sentences and command names.
  The user row reads `Active · Deployment administrator`. The directory row
  loses `v1`. The lifecycle review loses the identifier line, and the lines
  under it move up by one. In the narrow preferences capture the two
  recovery commands now fit one line.
- **The refresh.** Goldens were copied to the scratchpad first. The update
  replaced exactly the 26 files, and each new golden equals its reviewed
  image within two levels.

#### Not covered

- **`make check` and `make ci`** were not run, nor the 17 operations that
  `ci` runs whatever changed.
- **The accessibility and functional suites** each ran once as a whole, with
  one failure each. After the repair only the two failed rows ran again.
- **F-51 is not reproduced.** Its cause is read from the failed run's trace
  and from source.
- **No seeded review session.** I looked at the differing captures only.

#### Found outside the slice

Recorded as F-51 to F-53 in §9.2 and not fixed:

- **F-51:** the delete-notice test of WS-2 fast-forwards its clock before
  the pointer's hold has taken effect, and failed once.
- **F-52:** a deletion in Network Analysis is confirmed twice to the analyst
  who made it.
- **F-53:** three places the rows did not cover: `Refresh job status` in
  Reporting, two status lines for one read in Incident import, and a table
  version in Network Analysis's review line.

### 9.30 F-51: a hold on a confirmation takes effect at the event, 2026-12-25

On the maintainer's "Fix the test". The race is confirmed and its cause is
the clock, not the test: a hold took effect one render after the pointer
arrived. The clock now applies a hold where it is set. The test is
unchanged. Nothing is committed.

#### Cause

- **From source.** `useTransientMessageController` kept each hold as React
  state. The handler set the state, and the timer was stopped by an effect's
  cleanup after the next render. React renders a pointer-enter update in a
  later task, so the time could run out in between.
- **Confirmed in a unit test.** A `mouseover` dispatched outside React's
  test scope, with 5,000 ms advanced in the same task, called `onDismiss`.
- **Confirmed in a browser.** A temporary probe replaced the test's hover
  and fast-forward by one page task: the pointer event, then the time jump.
  The status then read `0 active tables · A Network Flow table was deleted.`
  and later `0 active tables`, the two values of the failed suite run. The
  probe used the browser clock's in-page handle, which is internal to
  Playwright, so it is not kept.

The test of WS-2 was right to expect the hold. Design §10.7 says pointer
hover pauses the clock, and a pointer that arrives in a message's last
moment could lose the message under it.

#### What is built

- **One clock object per message.** It counts a message's visible time and
  knows what holds it: the pointer, focus, a hidden document, a hidden
  message, or an action the message still offers. A hold is applied where
  it is set, in the handler's own task.
- **No state for holds.** The hook no longer keeps three state values, so a
  hold no longer renders its host.
- **A message that has had its time is not counted again.** From source,
  the earlier code kept zero remaining time after it ended a message, and a
  later hold change would have asked for dismissal again. Not run.
- **Unchanged.** The hook's arguments and handlers, Design §10.7, and
  `network-flow.spec.ts`, which is byte for byte what it was before the
  probe.

#### Checks

Inside the registered pointer and focus test of the hook:

- **Hold at the event.** After 2,000 ms, a `mouseover` is dispatched and
  5,000 ms pass in the same task; the message is not dismissed.
- **Release at the event.** A `mouseout` is dispatched and the next second
  is counted whole, which the test's closing count of 1,999 ms and 1 ms
  proves.

#### Verification

| Check | Result |
| --- | --- |
| The unit check on the earlier clock (`f51-red-unit-20261225a`) | Failed as intended: `onDismiss` was called once |
| The forced-order browser probe on the earlier clock (`f51-probe-red-20261225a`) | Failed as intended, with the suite's two status values |
| The unit row on the new clock (`f51-green-unit-20261225a`) | Pass |
| The forced-order probe on the new clock (`f51-probe-green-20261225a`) | The hold step passed. The row then failed at its last step, because the probe's synthetic pointer never leaves the notice; that is the probe, not the product |
| `make format`; `make lint` for types, frontend and frontend-boundary; `make frontend-fallow-static` | Pass |
| `make test-slice AFFECTED=check` over the two changed paths (`f51-affected-20261225a`) | 213 rows passed |
| The 22 browser rows of `module.networkflow` in two runs (`f51-nf-browser-a-20261225a`, `-b`) | Pass |
| The delete-notice row, unchanged, ten times under load (`f51-delete-stress-20261225a`) | Pass |
| `make lint-markdown` | Pass |

I ran the Network Analysis browser rows because it is the one workspace
that shows timed confirmations, and those rows read its status line.

#### Not covered

- **That this order caused the suite's failure** is shown by the matching
  status values under a forced order, not by observing the order in the
  failed run.
- **Focus and a hidden document** are applied by the same call as the
  pointer. Their tests ran inside React's test scope, so only the pointer's
  hold is proved at the event.
- **The ten repeated runs** would not prove the fix alone: the row failed
  once in about thirteen suite runs before it.
- **`make check`, `make ci` and the suites** were not run.

F-52 stands. The same test's last step passes while the general message
shows in between, because it waits up to ten seconds for the bare count.

### 9.31 WS-8: the workbook items, 2026-12-26

On the maintainer's "Start WS-8". The four gaps are built, and every check
passes on the final files. 15 goldens are refreshed after review. Nothing is
committed.

#### What is built

**G-36, Committed sources.**

- **The list appends.** `Load more sources` adds the next page under the
  rows shown and puts focus on the first added row. `Next sources` and the
  cursor in the panel's selection are gone.
- **The place is kept.** The loaded rows stay while one source is open, and
  `Back to sources` returns to them with focus on the row that was opened.
- **A failed continuation keeps the loaded rows** and offers the command
  again.
- **Opening focus.** A panel opened on one source puts focus on `Source
  history` after paint. As a layout effect it ran before the Controls
  drawer placed its own opening focus, and lost. A browser row found this
  during G-35; the committed version had the same order.

**G-25, menus.**

- **One module, `shared/menuRoom.ts`.** It measures the room of a menu
  placed above its trigger, reads which edges cut its content, composes the
  cue with the menu's elevation, and keeps the focused entry in view by
  scrolling the menu alone.
- **`More views`** takes the room from its trigger up to the nearest edge
  that would cut it, in place of `28rem`.
- **The account menu** keeps its own placement, which already measured the
  window, and takes the cue and the focus rule.
- **The cue** is a band inside the cut edge, with `data-cut-start` and
  `data-cut-end` on the menu. A menu that shows all of its content draws
  none.

**G-26, inspector.**

- **Attention.** While a field's editor is attached, its draft, its write in
  flight and the write's outcome add no entry to the header or to the start
  of the body. Each is listed once the editor detaches with the work
  unfinished.
- **The notice at its field** is one line: the outcome and an icon command
  named `Dismiss change notice: <field>`. It does not repeat the record or
  the field.

**G-35, paged lists.**

- **Seven lists use `ListPaging`:** batch record choices, candidate
  browsing, the reference control, duplicates, replacements, linked Evidence
  and mention targets. The part now has 17 uses in 14 files.
- **The part gained two things.** A command can be busy: it keeps focus,
  carries `aria-busy` and ignores presses. And the part hands focus to the
  list when the command that held it is no longer drawn. This covers the
  list's own commands inside the navigation too.
- **No command is disabled natively,** by the part or by a list's own
  command, so a press never drops focus.
- **The focus code of F-24 is deleted** at its three sites, about 140 lines
  in the reference control alone. No list keeps focus bookkeeping.
- **`First` and `Retry` are drawn while they have work.** `First` appears
  beyond the first page, or where a read must restart; `Retry` after a
  failed read. Each stays through its own read and then leaves, and the
  list takes its focus.
- **Sentences.** A one-page result reads `13 candidates.`; ` on this page`
  is added only while paging commands are drawn. An empty reference result
  reads `No candidates match this query.`

What G-35 had not read (§9.3):

- **What the old focus code did for `Retry`:** it kept a settled `Retry`
  mounted so that focus had somewhere to stay. The part's handoff replaces
  it.
- **Each list has an element that takes focus:** the list of returned
  records, the first candidate that can be chosen or else its group, the
  reference control's candidates or else its selected group, the chooser
  for duplicates and mention targets, the replacement select, and the list
  of linked Evidence.
- **Which captures show a pager:** eight, found by the visual run.

#### Choices and deviations

- **The saved version left the notice's text** at its field and is the
  attribute `data-row-version`. Away from its field the line still reads
  `Saved, version N.` (F-57).
- **`More views` in a short window lies over the view bar.** The gap worded
  the room as between the bars and the strip. The module measures up to the
  window's top or an ancestor that clips, which is what cuts a menu.
- **Linked Evidence keeps its range** (`1–5 of 12`) as its position.
- **A settled `Retry` leaves.** Before, it stayed mounted after success.
- **A scope change while `Next` holds focus** now puts focus on the chooser.
  Before, focus fell to the document.
- **The candidate commands lost `aria-describedby`.**
- **`First candidates` on a one-page result** was found in the review of the
  visual differences and removed: the gap's criterion allows no command
  about pages there. `Refresh candidates` starts the same new chain.

#### Checks

- **G-36:** the unit row `module.imports.frontend.committed_sources` holds
  the append, the kept list, the row focus and a failed continuation. It
  failed before the change (`ws8-g36-red-20261225a`).
- **G-25:** `expectMenuTakesItsRoom` in the workbook shell's accessibility
  rows and the account menu's row. The two red runs failed as intended
  (`ws8-g25-red-shell-20261225a`, `ws8-g25-red-account-20261225a`).
- **G-26:** the unit row `web.workbook.regression.inspector_draft_lifetime`
  and the browser row `module.workbook.browser.inspector_editor_in_place`,
  which types, submits and waits for acceptance and reads the control's
  position and the attention entries at each step. Both failed before the
  change (`ws8-g26-red-unit-20261225a`, `ws8-g26-red-browser-20261225a`).
- **G-35:** written with the conversion, inside registered titles: a
  one-page result per list, focus after each press, a busy command, and the
  handoff. They are proved by the seeded faults below, not by a run before
  the change.
- **The scan of the criterion's last clause:** a text search finds
  `Previous` and `Next` commands outside the part only in the saved-view
  popover, the bucket commands, the builder's step tools, Find and the
  conflict navigator.

#### Verification

| Check | Result |
| --- | --- |
| Eight seeded faults for G-25, G-26 and G-36 in three rounds (`ws8-m1-…`, `ws8-m2-…`, `ws8-m3-…`): fixed menu height, no cue, no focus in view, no append, no focus on the added row, heading in place of the opened row, attached drafts listed, the dismiss command as text | Each fails its check; files restored |
| Fourteen seeded faults for G-35 in four rounds (`ws8-g35-mutA-…` to `-mutD-…`): busy state off, `paged` forced at six lists, a page number off by one, no handoff, native `disabled`, two focus targets off, mention targets paged by `hasMore` alone, the sources panel's layout effect | Each fails its check; 11 files restored and compared byte for byte |
| `First candidates` always drawn (`ws8-mut-first-20261226a`) | Fails its unit check; file restored |
| `make format`, `make generate`; `make lint` for types, frontend and frontend-boundary; `make source-check` for catalog and generated; `make frontend-fallow-static` | Pass on the final files |
| `web.workbook` unit rows after the conversion (`ws8-g35-unit4-workbook-20261226a`) | 353 passed |
| The 41 rows only `ci` runs that the change reaches, by owner (`ws8-cionly-…-20261226a`) | Pass |
| Stateful and functional suites (`ws8-suite-stateful-20261226a`, `ws8-suite-functional-20261226a`) | 59 and 466 passed |
| Accessibility suite (`ws8-suite-accessibility-20261226a`) | 59 passed, 1 failed: a test read `1 target on this page.` for a one-page result. Updated |
| Visual suite before the refresh (`ws8-suite-visual-20261226a`, then `-b` after the `First` change) | 15 captures differed in 8 rows; I reviewed each |
| After the `First` change: 17 unit rows, 22 and 5 browser rows (`ws8-first-unit-20261226a`, `ws8-first-e2e-workbook-20261226c`, `ws8-first-e2e-entities-20261226a`) | Pass |
| Golden refresh (`ws8-visual-update-20261226a`) | Replaced exactly the 15 reviewed captures |
| Visual suite, twice after the refresh (`ws8-suite-visual-20261226c`, `-d`) | 56 passed in each |
| `make test-slice AFFECTED=check` over the 59 changed paths (`ws8-affected-check-20261226b`) | 304 rows passed. The first run (`-a`) failed the source ownership row: `shared/menuRoom.ts` had no entry. Added |
| Accessibility suite on the final files (`ws8-suite-accessibility-20261226b`) | 60 passed |
| `make lint-markdown` | Pass |

I ran the suites because the paging part and the candidate lists are used
on every workbook surface, the menu module serves the account menu of every
page, and the inspector's attention changes what every inspector row shows.

The 15 captures: five of the account menu (the cue at its cut edges); six
candidate lists, one replacement list and one list of mention targets on
one page (no paging command, the shorter sentence); and two of the
inspector. One has no `Unsaved draft` entry above an attached editor. In
the other, taken after the editor closed with its draft, the rows sit 32 px
lower.

#### Not covered

- **`make check` and `make ci`** were not run.
- **The stateful and functional suites** ran before the `First` change.
  After it, the rows that drive candidate lists, the affected rows, the
  accessibility suite and the visual suite ran.
- **Batch record choices and replacements** have unit checks only; no
  browser row pages them.
- **Duplicates** have a one-page browser check and no check with a second
  page. They share the hook and the part with mention targets.
- **Paging by key in a browser** is proved on the authoring candidate list.
  The other lists page by key in unit tests and by click in a browser.
- **The append of Committed sources** is proved in its unit row. No browser
  fixture has more than 50 sources. Whether a record-scoped list can exceed
  one page is still not read.
- **The notice's one-line check** runs in the row's default window. It does
  not set the inspector to its 420 px minimum, and it covers `Change
  saved.` only, not the longer sentence of a view that still needs a
  refresh.
- **`More views` has no capture while open,** so its cue and limit rest on
  the two accessibility rows.
- **What remains of W-3** (§9.3, G-26) was not measured. One capture shows
  it: the entry appears when an editor closes with its draft, and the rows
  under it move down by its height, 32 px.
- **No seeded review session:** I looked at the 15 differing captures only.

#### Found outside the slice

Recorded as F-54 to F-59 in §9.2 and not fixed:

- **F-54:** sixteen sites that append build their own command, five of them
  disabled natively.
- **F-55:** three menus keep their own surface, and the control layer has
  none.
- **F-56:** a write in flight is stated twice where its notice is drawn.
- **F-57:** a saved change states its version counter away from its field.
- **F-58:** the candidate discovery's snapshot holds a field nothing reads.
- **F-59:** the busy state of a command is written two ways in the
  workbook.

### 9.32 WS-9: validation and handoff, 2026-12-26

On the maintainer's "Start WS-9". The row of §9.5 asks for the rows
`make check` does not hold, one `make check`, the source guides of every
changed directory and the handoff record of the framework's §9. No product
file changed in this workstream, and this tracker is the only file it
changed.

#### What the tree holds

The iteration is 608 changed paths against `41199e16f`: 579 modified, 6
deleted and 23 untracked. Nothing is staged.

| Area | Paths |
| --- | --- |
| Visual goldens | 137 |
| Workbook (`apps/web/src/workbook`) | 99 |
| Browser tests and their support (`apps/web/e2e`) | 76 |
| Application shell (`apps/web/src/app`) | 70 |
| Network Analysis | 53 |
| Report builder | 37 |
| Shared parts (`apps/web/src/shared`) | 23 |
| Server (`internal`), with two query files and one migration under `db` | 17 |
| Contract package (`packages/ui-contracts`) | 15 |
| Harness tools (`tools/harness`) | 14 |
| Policies and generated manifests under `tools` | 14 |
| Grid adapter | 13 |
| Test catalog (`tools/test_families`) | 10 |
| Services and extensions of the web client | 9 |
| Specifications and documents | 8 |
| Protocol package and its entry point contract | 6 |
| Imports | 4 |
| Reporting | 3 |

The eight documents are Core 01, Core 04, Appendix J, Design, the harness
specification, the Report builder's analyst guide and the two trackers.
Each workstream's section names the files it changed (§9.13 to §9.31).

#### Scans and guards

| Check | Result | At the baseline (§9.11) |
| --- | --- | --- |
| Selector scan | Network Analysis 73 names, application 120, Report builder 147. None is on no element and none is unread; one application name is read through a helper only | 18 names on no element, 41 unread IDs |
| Style scan | No class rule without an element. The Report builder's `rb-drawing-part--arrow` and `--box` are built at run time and in use | Two rule groups with no element |
| Marker scan | No legacy, deprecated or to-do marker; no `@ts-expect-error`, `as any` or `console` call | No marker and no console call |
| Lint suppressions | 15: eight `useExhaustiveDependencies` in the Report builder, five accessibility rules, one index key, one control-character expression | 20 |
| Inline style objects | Network Analysis 115, application 616, Report builder 25 | 136 and 668 for the first two |
| Single-gap counts | `getRowState` on no line, `label: "Source row"` in no place, `!important` on no line, one native `fieldset` (the field group itself) with 26 uses of it | 15 production lines, 4 places, 5 lines and 26 native `fieldset` elements |
| `make frontend-fallow-static` | Pass | Failed on three types before WS-1 |
| `make lint CHECK=frontend-boundary` | Pass | The selector rule did not exist |

89 lines of the three areas still hold the word `confirmed`. Those read
were code identifiers such as `operation.kind === "confirmed"`; the
interface-text rule of G-24 passes inside the boundary lint.

#### Static checks

| Command | Result |
| --- | --- |
| `make format`, `make generate` | Pass. The tree is unchanged by both: the status listing and the diff have the same digests before and after |
| `make lint CHECK=types`, `frontend`, `frontend-boundary`, `scripts`, `go`, `backend-boundary` | Pass |
| `make source-check CHECK=schema`, `generated`, `catalog`, `migration-input` | Pass |
| `make migration-drift` | Pass |

#### Rows

| Run | Result |
| --- | --- |
| `make test-affected TARGET=check` and `TARGET=ci` over the 608 paths | `check` reaches 252 of 408 units and 1,822 rows. `ci` reaches 355 of 547 units and 2,600 rows. 778 rows are reached by `ci` alone |
| `make test-slice SUITE=beyond-check` (`ws9-beyond-check-20261226a`) | 794 rows passed. They hold 748 of the 778 |
| One `make test-slice OWNER=… ROWS=…` for each of five harness owners (`ws9-left-harness-browser-20261226a`, `-command_surface-`, `-evidence_accounting-`, `-release-`, `-test_catalog-`) | The 11 reached rows that no other run holds passed: 5, 1, 1, 3 and 1 |
| `make test-slice OWNER=web.architecture ROWS=…` (`ws9-assurance-web-architecture-20261226a`) | The assurance rows of the dead-code tool and of the boundary lint passed, 2 rows |
| `make browser-e2e SUITE=visual` with the probe of the next part (`ws9-visual-probe-20261226a`) | 56 rows passed |
| `make check` (`ws9-check-20261226a`) | Pass: 408 units and 2,089 rows in 19.7 s. 377 units were answered from the exact cache and 31 ran |

The 11 rows are reached through the regenerated schema validator of the
reachability owner, the work graph owner and migration 60. A cache hit is a
recorded pass of that unit on exactly these inputs, from the runs of §9.13
to §9.31 and of this section; no unit missed.

Of the 778, 19 are rows of operations that every `ci` run starts whatever
changed. Two of them ran, the assurance rows above, because the iteration
changed both tools. The other 17 did not run: the lifecycles of the dev
services, the dev stack and the web end-to-end stack, generate drift, the
toolchain's readiness and pins, JSON shapes, owner boundaries, registry
parity, invalid-usage output, the task surface report, the browser artifact
assurance and preparation contract, current-epoch evidence, the migration
history checker, the license report and the bill of materials. For the
migration, `make migration-drift` and the `migration-input` source check
ran in their place.

I ran `beyond-check` and `make check` because the workstream's exit
criterion names them. `make ci` was not run.

#### Goldens compared strictly

The comparison accepts a pixel close to the golden's, and an update
replaces only a failing comparison, so a faint intended change leaves its
golden as it was. A temporary probe in the capture helper kept a fresh
image of each of the 271 captures in one visual run. The probe is removed
and the helper compares equal with the copy taken before it. Each image was
compared with its golden a channel at a time.

| Class | Captures | Of the 137 this iteration replaced |
| --- | --- | --- |
| Identical | 192 | 115 |
| Differ by one to three levels in some pixels | 33 | 19 |
| Differ by more in 1 to 14 pixels, a column one or two pixels wide | 15 | 2 |
| Differ by more in a region | 31 | 1 |

The 31:

- **Twenty are the earlier effort's.** Its comparison of 2026-12-23 listed
  them: sixteen grid captures with a faint box around the new row's two
  icon buttons, `auth-loading`, the two evidence captures and
  `design-grid-stale-refresh`. The eight account menu goldens of that list
  no longer differ.
- **Eight are older than this iteration and were not listed then (F-61).**
  The status strip captures draw `More views` as a filled, bordered button;
  the product draws a quiet command.
- **Three are this iteration's (F-60).** The three band captures of the
  inspected audit event draw the changes table's cells in muted ink; the
  product draws the surface's ink since G-18.

None was forced. The repository's guide keeps a golden that satisfies the
comparison and forbids deleting an active one.

#### Source guides

45 guides sit in directories the iteration changed. By text search:

- no guide has a dead relative link;
- every added file whose directory has a guide is listed in it, and no
  deleted file is still named;
- none of the 80 exported names the iteration removed appears in a guide or
  in a document outside `docs/handoffs`, `docs/archive` and Appendix J;
- no command name or sentence that §9.27 to §9.29 replaced remains in a
  guide or a document.

No guide needed an edit. Five changed directories have no guide of their
own: `apps/web/e2e/support/runtime`, `db/migrations`,
`internal/modules/database_migrations`, `tools/harness/static-analysis` and
`packages/protocol-ts/src/generated`.

#### Exit criteria of the workstream

| Criterion | Met |
| --- | --- |
| `make check` passes | Yes (`ws9-check-20261226a`) |
| §9.9 is complete | Yes, with this workstream's row |
| The scans and the guard report nothing | Yes |

#### Handoff record

| Field | Record |
| --- | --- |
| Date and time | 2026-12-26 08:50 EST, read from `date` |
| Branch and commit | `main` at `41199e16f`, equal to `origin/main`. The iteration is uncommitted in the working tree, and that is intentional: no commit was asked for. Nothing is staged. One more untracked file, `docs/handoffs/assessments-module-refactor-tracker.md`, belongs to another session and is not part of this work |
| Target module or seam | Shared presentation as Network Analysis, the Report builder and the application shell use it (§9, Target), extended to the workbook's paged lists and to Imports by G-35 and G-36. One server seam, G-28 |
| Current workflow | WS-9, which is the framework's WF-10 to WF-13. Complete with this record |
| Completed workflows | WS-0 (§9.11, §9.12), WS-S (§9.10), WS-1 (§9.13 to §9.17), WS-2 (§9.18, §9.19), WS-3 (§9.20, §9.21), WS-4 (§9.22), WS-5 (§9.23), WS-10 (§9.24), WS-P (§9.25), WS-6 (§9.26), WS-7 (§9.27 to §9.30), WS-8 (§9.31) and WS-9. All 36 gaps of §9.3 are marked done, each with the limit its heading states |
| Changed files | The table under "What the tree holds". Each workstream's section names its own |
| Commands run | The tables of this section. Those of earlier workstreams are in their sections |
| Passing validation | Every command in the tables of this section, and `make lint-markdown` after this record |
| Failing validation | None in this workstream |
| Decisions made | None in this workstream. The iteration's are D-1 to D-13 (§9.4), units OS-1 to OS-10 (§9.10, Appendix J) and the maintainer's answers in §9.9 |
| Open questions | The list under "Open questions and residual debt" |
| Blockers | None |
| Next recommended workflow | The maintainer's decision on committing the tree. After it, the open findings are the input of the next plan |
| Safe restart command | `git rev-parse --short HEAD`, which reads `41199e16f` while the tree is uncommitted; then `make lint CHECK=frontend-boundary`, `make frontend-fallow-static` and `make check`. On the unchanged tree `make check` answers from the exact cache |

- **Planning completeness.** The plan is complete and every gap is built.
  Nothing planned is left.
- **Per-slice readiness.** Each workstream met its exit criteria with the
  limits its section states.
- **Implementation authorization.** None is outstanding. The data migration
  was authorized with "Start WS-P" and is spent as migration 60. No commit,
  push, `make ci` or `make release-check` is authorized.
- **Generated files.** None needs regeneration: `make generate` leaves the
  tree unchanged, and the `generated` source check and
  `make migration-drift` pass.
- **Against the start of this workstream.** Only this tracker differs. The
  status listing and the diff had the same digests before and after
  `make format`, `make generate` and `make check`.

#### Open questions and residual debt

- **The commit.** §9.6 planned one commit for each workstream. None was
  asked for during the iteration, and the tree no longer separates by
  workstream: the control layer, the test catalog, the selector lists and
  many goldens were changed by more than one, and no snapshot of the tree
  between workstreams was kept. A commit for each would have to be rebuilt
  by hand.
- **`main` fails one row until then.** The pushed commit fails the workbook
  unit row of §9.18; its repair is in this tree.
- **35 findings are recorded and not planned:** F-25 to F-44, F-46 to F-50
  and F-52 to F-61 (§9.2). Two were seen as a failed row, F-30 twice and
  F-35 once. F-40 is an uncaught error seen in a measuring run.
- **Each workstream's "Not covered" stands** (§9.13 to §9.31).
- **`make ci` was not run in the iteration.** Of the rows it adds to
  `make check`, the 17 named under "Rows" did not run.
- **No seeded review session since WS-0.** What the iteration changed on
  screen was seen in captures only.
- **Migration 60 ran on harness databases only.**
- **The typed Design projection was not compared with units OS-1 to
  OS-9:** nothing under `contracts/design` changed.
- **Forced colours and right-to-left were not checked.**
- **Thirty-one goldens pass while they differ from the product in a
  region,** eleven of them recorded here for the first time (F-60, F-61).

#### Not covered

- **Scope by path.** The 608 paths were not read one by one in this
  workstream. Each workstream reviewed its own diff.
- **Guides** were checked by text search, not reread whole.
- **The visual run carried the probe.** No ordinary visual run followed it.
  The last two are those of §9.31, and no product file changed since.
- **The strict comparison** reads one image of each capture, from one run.

#### After the record

On the maintainer's "Commit the tree on to main" of the same day the tree
was committed to `main` as one commit, the commit that holds this section.
The record above describes the tree before it: the safe restart command
then reads that commit, not `41199e16f`, and the open question about the
commit is answered.

### 9.33 Decisions at closure, 2026-12-26

After the commit the maintainer asked for every open and deferred question
of both efforts. The list had 112 items in four groups: 18 decisions (A),
6 unconfirmed choices (B), 53 items of deferred work and findings (C) and 35
points not verified (D). On "Go through them" the 18 decisions were put one
at a time, each with a recommendation. A14 was put after A16, so that it
could take the earlier answers into account, and A17 last, because it
depended on A18. Groups B, C and D were not gone through.

A1 to A11 belong to the
[workbook effort](workbook-interaction-feedback-remediation-tracker.md);
its §8.3 points here.

#### The answers

| No. | Decision | Answer | What follows |
| --- | --- | --- | --- |
| A1 | The ink of disabled text: the control layer paints the subtle ink, Design §12.2's six disabled rows name the tertiary ink | Amend Design | A unit to draft: the six rows name `{colors.ink-subtle}`. No code changes. Design's token block already gives the quiet button that disabled ink. |
| A2 | Where focus goes when an inspector opened from another row's menu or from the view bar closes | The invoker | A unit to draft: Core 03's shortcut line ("return focus to the prior cell") names the invoking row or control, as Design §8.4 does. Then the workbook changes. |
| A3 | `Owner` in the Decisions inspector shows a member identifier | The member's name | The server projects a label for the field, which is a contract change. The capture risk of step I-7 goes with it. |
| A4 | Rules built ahead of the specifications | Draft units | Each rule becomes a proposed unit for approval one by one: a focus return does not scroll the grid; the disclosure region moves no row and a focused cell stays in view; an editor of source-preserving text changes only the edited span; a pressed inspector command keeps its place; the view bar's yield order; the paint of a chosen control that is disabled and of a menu; a component-state row for the in-cell conflict mark; the readings of TH-HARNESS-REQ-417. |
| A5 | What a pending cell shows after a write that had no editor | Show it where known | An inspector submission and Clear contents show the submitted value at once. A paste, a fill and a tag assignment keep the saved value, because the server decides the stored result. A unit for Design §8.2 says both; then the build. |
| A6 | The key for a line break in a cell | Alt+Enter | A unit to draft: REQ-03-218, Design's keyboard matrix and the sentence of unit IF-8. Shift+Enter then moves up in every cell and in the new row. Then the build. |
| A7 | The inspector's compact editor at its least width | `Update` below | A unit to draft for the sentence "Primary `Update` and `Close editor` follow the control in the same row group." Then the build. |
| A8 | Work that needs recovery is stated in a notice and again in the status strip | The strip carries it | A unit to draft: the status strip shows the status with `Review recovery`, and the notice goes. Then the build. |
| A9 | Content arriving in a nested scrollport above a pressed inspector command | One rule | The scrollport where content arrives takes the movement. Built with a check. |
| A10 | Tab pressed before a create is acknowledged differs from Tab after it | Accept as it is | Closed. |
| A11 | The workbook's wording against the vocabulary of WS-7 | Extend it | The strings are proposed for acceptance before they are applied, as D-7 required, and the interface-text rule then covers the workbook. F-46 is its record. |
| A12 | F-31: a pending authenticator setup | Reopen and say when | No Core change. REQ-01-525 returns the original enrollment and seed to a replay of the same key from the same auth scope, so the tab keeps its key and reopens the setup. From another session the tab says that a setup is pending and until when, and offers no begin. |
| A13 | F-29: the mapping dialog lists what it requires from its first render | A status | Closed. The list describes the draft that discovery prepared, so it is not a validation message under Design §12.8. Per-field errors keep waiting for input. |
| A14 | What the next iteration takes | Everything | All 35 findings that are recorded and not planned, and the build work of these answers, with the run failures and the lost keyboard focus first (F-30, F-32, F-35, F-40, F-42). The plan is not written. |
| A15 | 31 goldens pass while they differ from the product in a region | A reviewed replace | The owning clauses of the harness specification are read first, and a unit is drafted for a step that replaces named captures after review. On its approval the step is built and the 31 are replaced once. |
| A16 | Whether units OS-1 to OS-10 need a typed entry or an acceptance criterion | Examine it | Examined; the result is below. Nothing changed. |
| A17 | Pushing `main` | After the 17 rows pass | Pushed; see below. |
| A18 | The rows that had not run | The 17 rows | Run; all passed. `make ci` and `make release-check` were not run. |

The finding rows of §9.2 keep "Not planned" until the next plan is written;
F-29 and F-31 carry their answers.

#### The 17 rows

These are the operation rows that only `make ci` starts and that §9.32 left
out. They ran by owner on the committed tree, with no other run active.

| Run | Owner | Rows | Result |
| --- | --- | --- | --- |
| `ws9-always-harness-browser-20261226a` | `harness.browser` | 2 | Pass |
| `ws9-always-harness-command_surface-20261226a` | `harness.command_surface` | 11 | Pass |
| `ws9-always-harness-evidence_accounting-20261226a` | `harness.evidence_accounting` | 1 | Pass |
| `ws9-always-harness-generated_artifacts-20261226a` | `harness.generated_artifacts` | 1 | Pass |
| `ws9-always-harness-release-20261226a` | `harness.release` | 2 | Pass |

The five runs took about 94 seconds together, and the tree was unchanged
after them. With §9.32, every row of `make ci` has now run on this tree; the
aggregate itself has not.

#### The push

`main` was pushed to `origin` at `dbc05f8d8` after the 17 rows passed. The
remote had not moved, and local and remote are equal. Nothing runs on the
remote after a push.

#### The typed projection and the criteria (A16)

Read on the committed tree; nothing was run.

- **`contracts/design/presentation.v2.json`.** No unit contradicts an entry,
  and none needs a new one within what the file holds today.
  - OS-3: the `read_only` entry still describes a surface that withholds
    editing. A grid that never edits declares no mode, and the type has the
    two modes only.
  - OS-7: the block's stale marker is the compact placement of `refreshing`
    and `stale_error`, which the file already types.
  - OS-2: the file holds the Commands page size and no paging rule; the
    unit adds behaviour and no value.
  - The units did not touch §10.7, so `transient_confirmation` stands.
- **`contracts/design/tokens.v1.json`.** It follows Design's token block.
  The block has no entry for `button.selected` (OS-5), as it has none for
  `button.ghost` or `icon_button.selected`: the component-state table names
  colour tokens directly. No entry is missing by that convention.
- **Design's acceptance criteria are §18,** not §17 as the list of open
  questions said. There are 69. No unit added or changed one; the workbook
  effort added `D-AC-087` for its pointer states. These rules of the units
  are named by no criterion:
  - the paging rule (OS-2);
  - a grid that never edits (OS-3);
  - the least content of the rows view (OS-4; §13.1 has no criterion at
    all);
  - that a toggle does not use the tab family (OS-5; `D-AC-041` covers only
    its row in the matrix);
  - the file submission (OS-9);
  - the deck's named save state (OS-1), the attached editor as the cue for
    its own work (OS-6) and the block's stale marker (OS-7).

  Each has harness checks. §18 makes a rendered design-conformance claim
  depend on its criteria, so these rules are outside such a claim today. A
  unit that adds criteria for them is not drafted.
- **Core and the harness specification.** OS-8 changed criterion AC-178
  itself. Under `contracts/` the commit changed one file, the entry point
  list, for the descriptor's removal; whether the preference read's
  operation should lose a status was not examined. OS-10's typed side is
  the reachability owner schema, which the commit changed.

#### Where it stands

- **Pushed and clean.** `main` and `origin/main` are at `dbc05f8d8`. The
  only uncommitted changes are this record in both trackers.
- **Nothing of the answers is drafted or built.** Eight answers need
  specification text first (A1, A2, A4 to A8, A15), and the criteria of A16
  would be a ninth unit.
- **The next iteration is not planned.**
- **Groups B, C and D** of the list are unanswered. Group C's findings are
  in scope of A14; group D's points stay not verified.

## 10. Iteration 2: the open findings and the decisions at closure

Session `2026-12-26/other-surfaces-iteration-2` on `main@dbc05f8d8`. On
"Write the plan" the maintainer asked for the plan of the next iteration,
which by answer A14 of §9.33 takes every finding that §9 recorded and did not
plan, and the build work of the answers A1 to A16. This step updates only
this tracker. No code changed, and no harness run or review session was
started for it: the evidence is the records of §9.2 and §9.33, the open
items of both trackers, and the reads and counts of §10.1.

The plan applies the five principles of §9. It is the controlling plan for
the iteration and follows the
[planning framework](cartulary_modular_refactor_planning_framework.md). Each
workstream is its own slice and is recorded in §10.10 before the next one
starts.

**Target.** The seam of §9, widened from three surfaces to the whole web
client: what a surface takes from the shared parts (the control layer, the
shared presentation parts, the cell-write projection, the browser fixtures)
and what it still does by hand. Most gaps are again one site doing by hand
what a shared part does elsewhere, or a rule that the code follows and no
specification states. Two workstreams lie outside the seam and can leave the
iteration without touching another gap: WS-30 (server and data) and WS-32
(goldens and the review tool).

### 10.1 Baseline and method

| Check | Result |
| --- | --- |
| Baseline | `main@dbc05f8d8`, equal to `origin/main`. Uncommitted: the record of §9.33 and this plan in this tracker, the matching record in the workbook tracker, and another session's untracked `docs/handoffs/assessments-module-refactor-tracker.md`. |
| Inputs | The 35 findings F-25 to F-44, F-46 to F-50 and F-52 to F-61 of §9.2, of which F-29 is closed by A13. The answers A1 to A16 of §9.33. The deferred items and the points not verified of the list of open questions of 2026-12-26; that list is a scratch file, so §10.7 and §10.8 restate each item they use. |
| Guards at the baseline | From §9.32 and §9.33, on the tree this commit holds: the dead-code gate, the selector contract, the stored-timestamp rule and the interface-text rule report nothing; `make check` passed with 2,089 rows; every row of `make ci` has run and passed, the aggregate itself has not. |
| Counts made for the plan | Text searches of production source under `apps/web/src`, tests left out, none read site by site. Native `disabled` fed on one line from a pending, busy, submitting, working, loading or saving expression: 108 lines (workbook 71, Report builder 13, shell 12, Network Analysis 11, reporting 1); the lines hold form fields as well as commands. `aria-busy`: 63 lines, 20 of them in the form that is absent while idle; not sorted into commands and regions. Native `fieldset`: 49 in 39 workbook files; the one elsewhere is the layer's own `FieldGroup`. Native `label`: workbook 79, shell 46, Report builder 13, Network Analysis 7; `labelBlockStyle` has 33 uses and the layer's `FieldLabel` 4. `summary`: 38 in 32 files, with 3 uses of `DisclosureSummary`. `role="menu"`: `AccountApplicationMenu.tsx`, the Report builder's `MenuButton.tsx`, `SystemViewSwitcher.tsx`, `WorkbookShellTopBar.tsx` and `WorkbookSortControl.tsx`. Suppressions of the native-element lint rule: 2. |
| View schemas read | The 17 files of `contracts/view-schemas`. Nine fields carry `direct_reference_contract_id: "incident_member_user_ref_v1"` and two creator fields carry none; all eleven have `read_kind: "text"` (F-62). |
| Files read in part | `WorkbookActiveSurfaceFrame.tsx` (the recovery notice), `NetworkFlowMappingPanel.tsx`, `packages/grid-adapter/src/semanticDataState.ts`, `packages/ui-contracts/src/designPresentation.ts`, `contracts/design/presentation.v2.json` and `tokens.v1.json`. Every other site is known from its finding's record, and its gap says so. |
| Owner clauses reread | Design §8.2 (pending cell), §10.7, §12.5, §12.7 (the `Update` sentence), §12.8 (validation messages), §18 and the token block's `button-quiet`; Core 03 REQ-03-218 and REQ-03-220; Core 01 REQ-01-525; harness TH-HARNESS-REQ-056 and TH-HARNESS-REQ-255. |
| Not read | The Recovery NLSpec (G-62). The Network Flow NLSpec beyond the search of F-26 (G-55). The harness specification's clause on the review context (G-65) and on backend-boundary rules (G-61). Core's rules for member-reference reads (G-49). Design's rules for tablist keys (G-54) and for a form label's type (G-56). A gap that rests on one of these starts by reading it. |
| Limits | Nothing was run for the plan. The counts are text searches, so an expression split over lines is not seen. Eight gaps start with a trace (G-37, G-38, G-41, G-49, G-53, G-58, G-59, G-65); if a trace contradicts the remediation written here, the gap is rewritten in §10.3 before it is built. |

### 10.2 Findings added by the plan

The findings of §9.2 keep their IDs; each row there now names its gap. These
three come from the reads of §10.1.

| ID | Finding | Evidence | Risk | Classification |
| --- | --- | --- | --- | --- |
| F-62 | **A member reference is read as text in ten views.** | Nine fields with the member reference contract: `decision.owner_user_id`, `evidence.owner_user_id`, `finding.owner_user_id`, `handoff.outgoing_owner_user_id`, `handoff.incoming_owner_user_id`, `lesson.owner_user_id`, `status_review.review_owner_user_id`, `task.owner_user_id`, and the read-only `assessment.assessor`. Two creator fields with no reference contract: `investigative_query.created_by_user_id` and `note.created_by_user_id`. Each has `read_kind: "text"`. | Answer A3 named `Owner` in the Decisions inspector. The same identifier shows wherever one of the eleven fields is drawn. How the reference editor and the inspector's reference summary name a member was not read. | Owner-required behaviour missing; G-49. |
| F-63 | **Commands disable themselves natively while their request runs across the client, not only in the shell.** | 108 lines by the search of §10.1, against the 21 that F-32 counted in the shell with a wider pattern. The probe of F-32 ran on one command. | The focus loss of F-32 is to be expected at every such command, and at a form field that holds focus when its form submits. Only one site was run. | Defect pattern; G-41. |
| F-64 | **Eight rules of the adopted units are named by no criterion of Design §18.** | §9.33, "The typed projection and the criteria". | A rendered design-conformance claim under §18 does not cover them. | Specification gap; G-66. Closed on 2026-12-26: unit OS-25 gave each of the eight rules a criterion (§10.11). |
| F-65 | **Text is still painted in the tertiary ink in three places.** Network Analysis paints a disabled input and a disabled select in it on `surface-2`, 3.67:1, and an input's placeholder in it; the workbook's record history paints an empty-state line in it. | Found while drafting unit OS-11, 2026-12-26: `networkFlow/NetworkFlowControls.tsx` and `workbook/inspector/WorkbookRecordHistoryPresentation.tsx`. Ratios computed from Design's tokens; nothing rendered. | The disabled fields follow today's `text_input.disabled` row and differ from Design since OS-11 was adopted on 2026-12-26. All three are below the 4.5:1 of §14.3 for text. | Implementation gap; G-72. |
| F-66 | **The saved-view browser builds its commands' pending state by hand.** First recorded as "draws its own paging commands". Corrected on adding it to the plan: Design §12.8 says "The saved-view popover of §8.3 keeps its own controls, whose First also refreshes discovery", and §8.3 names its Previous, Next, First, Refresh and Retry controls. Its set of commands is adopted text and no duplicate. What remains is that its local `pagingButton` writes `disabled`, `aria-disabled`, `aria-busy` and an ellipsis itself. | `workbook/components/SavedViewBrowser.tsx`, lines 161 to 188 and 421 to 440. Read in the trace of G-58; not run. | As F-59: one more way of writing a command's pending state. | Duplicate; a site of G-41. |
| F-67 | **The Timeline candidate list changes its cursor history before the read.** | `useTimelineCandidates.ts`: `next` pushes the shown page's cursor and `previous` pops one before the read is sent. A failed read keeps the rows of the page shown and does not restore the list. So after a failed `Previous` the next `Previous` reads the page two before the one shown, and the page number names the page that failed to load. The list has no bound, and the hook has no test of its own. Its one user is the supersession editor. Read; not run. | A page skipped after a failed read, and a position that names a page not shown. | Possible defect, by reading; G-67. |
| F-68 | **An inspector save may leave a scalar draft on the inspector's surface.** | By reading, in the trace of G-59: an inspector collection save (hosts, identities, tags) can join a queued grid edit of the same record (`workbookPendingQueue.ts:1368-1381`); the driver then replaces the unit's surface (`createTimelineMutationDriver.ts:313, 399`); a conflict on the same field writes the scalar draft on the `inspector` surface (`useTimelineConflictProjectionAdapter.ts:93-104`), where no scalar editor exists. Not run. | A conflicting draft that no editor shows. | Possible defect, by reading; G-68. |
| F-69 | **A failed report or snapshot job gives no reason.** | Walk as the admin: `Render internal report` ended twice in "Report: failed. 1 of 1 steps completed." and nothing else. `reporting/ReportingPanel.tsx` prints the status and the step count; the job carries `error_summary` (a code, a message, and whether a retry can help), and nothing under `reporting/` reads it. By source only: `NetworkFlowMappingPanel.tsx:161` prints a failed job's code as `Job outcome:`. Corrected on adding it to the plan: the snapshot's identifier shown as text, `Cancel job` beside a finished job and the step count are what Design §16.5, a proposed companion, describes, and no adopted rule speaks against them. They are no part of the finding. | The analyst cannot tell a failure they can repair from one they cannot. | Defect; G-69. |
| F-70 | **Memberships: the role form stands apart from its member, and a save leaves a box behind.** | Walk as the admin. (a) `Change role` on the second member opens the form at the top of the list, above every member. (b) While it is open the panel shows two primary commands, `Add existing account` and `Save role`. (c) `Save role` is available with the saved role chosen and sends the request; the answer is "Membership role already matched; no change was needed." (d) After a save, a box titled "Change role for Review viewer" stays above the list holding only "Membership role saved.", and `Add existing account` sits about 78 px lower. (e) After the save, focus is not on that member's `Change role`: the next Tab goes to `Refresh`. By reading, the panel's fallback moves focus to its heading when the focused element is removed. (f) While the request runs the panel says "Saving the reviewed membership action… Closing this panel cannot cancel a server operation." Design has no contract for this panel. | A keyboard user loses their place after each change; only the form's title says which member it edits. | Defect (e); design opportunity for the rest. G-70. |
| F-71 | **A viewer is offered commands that can only refuse, and one panel does not say why.** | Walk as the viewer. The view bar offers `Clear contents`; with a cell selected it answers with the alert "Clear contents requires available, editable Timeline cells. Review the selection and try again.", while `Add row` beside it is disabled. In Controls, `Import workbook` shows its chooser and command disabled with no sentence, where each of the other five panels says which role its action needs. `Summary and preferences` leaves `Reason` open to a viewer whose three lifecycle commands are disabled. | Low: nothing is written. Design §8.4 keeps `Clear contents` "available at every width", which speaks of widths, and §8.6 gives `Delete` a "local explanation on rejection"; neither speaks of an incident that cannot be edited. | Inconsistency; G-71. |
| F-72 | **The incident directory states its emptiness and its count twice.** | Walk as the account with no incident: "No incidents are visible for this session yet." (`IncidentLanding.tsx:211`) stands above the status "No visible incidents yet." (`incidentDirectoryModel.ts:381`), beside a `0 loaded` badge. As the admin the badge reads `2 loaded` beside the status "2 incidents." Corrected on adding it to the plan: the accent-yellow `Cartulary` eyebrow is the product's name, and Design §5.2 gives the accent to "brand emphasis". It is no part of the finding. | Low. | Wording; G-52. |
| F-73 | **The supersession form's select keeps the browser's border.** | The committed golden `timeline-supersession-authoring` shows the select `No replacement` with a 1 px border of `rgb(133, 133, 133)`, the browser's default, where the view bar's select has `rgb(43, 49, 60)`. `TimelineSupersessionEditor.tsx` styles it inline and sets no border; the control layer has no part for a field. It is the second of the two defects the earlier effort saw in refreshed images. The first, a text overlap in `membership-audit-inspected-spacing`, is not in the committed golden. | Low: one control drawn off the system. | Paint defect; G-72. |
| F-74 | **The view bar does not draw three states that Design's control table gives its commands.** | Found while drafting unit OS-29, 2026-12-26, by reading. Design §8.3's table gives the create action "Visible only when owner behavior permits creation", `Inspect value` "Disabled with an explanation when no active cell exists" and `Inspect` "Disabled with an explanation when no inspectable context exists". `WorkbookViewBar.tsx` draws `Add row` disabled for a member who cannot create, and gives the other two no disabled state. Not run. | A difference between adopted text and the product; which side is right is not examined. | Possible specification or implementation gap. Not planned. |
| F-75 | **A size change returns before the shell has laid out for it.** | Found in WS-22 while repairing G-40. `page.setViewportSize` resolves before the page has handled the resize, so a read made at once is answered for the old size. With the shell made to learn its size 400 ms late, the old inspector row failed at its first box read at 320 px, a step that never failed in a recorded run (`ws22-g40-delay-old-20261226a`). Since WS-22 the 8 steps that may meet either responsive presentation and the 120 temporary presentations wait for the stated band, and the 5 size changes of the repaired test go through `viewportSettlesAt`. The other 526 calls of `setViewportSize`, in 97 files, do not. Most are followed by an assertion that retries; which of them read at once was not examined. Two helpers wait two animation frames instead of a stated state: `settleResizedLayout` in `workbook-inspector-edit.spec.ts`, and the reading-position check of the inspector accessibility spec after a change of height alone, which the band cannot state. | A row can pass or fail by timing for a reason that is not the product's, as F-35 did. | Test defect class. Not planned. Recommended: every size change goes through `viewportSettlesAt`, and the boundary lint refuses `setViewportSize` anywhere else. |
| F-76 | **The Host envelope rollback takes more than twice its budget.** | Found in WS-22 when the measurement rows ran with the gate. `module.revisions.measurement.host_paste_envelope_rollback` asserts that a whole-change-set rollback of a pasted Host envelope completes within 2,000 ms (AC-668). It took 4,432 ms in the slice (`ws22-measure-revisions-20261226a`), 4,638 ms alone on a quiet host (`ws22-measure-rollback-20261226b`) and 4,685 ms with this workstream's grid change reverted and the gate observing nothing (`ws22-measure-rollback-20261226c`), so WS-22 is not its cause. The gate reported nothing in any of the three. The row's last recorded run before today passed on 2026-12-14, and both efforts' commits lie between. Which target holds the row was not read. The other five rows of the slice pass. The cause is not established: neither which commit, nor whether the time is the server's or the client's. | A stated performance criterion is not met, and nothing that runs daily shows it. | Performance defect or stale budget. Not planned. |
| F-77 | **A pending command is painted as disabled, never as loading.** | Found in WS-23, from the layer's stylesheet and the pending captures of the sign-in, account and import rows. The stylesheet puts the disabled rule last, for `:disabled` and `aria-disabled="true"` alike, and a pending command carries `aria-disabled="true"`: 40 of the 41 sites wrote it or native `disabled` beside `aria-busy` before WS-23 (whether each was true while busy was not read), and the layer's `pending` writes it now. So a pending command shows the pending marker with the disabled row's `ink-subtle` and the not-allowed cursor; the `ink-muted` and the progress cursor of Design's `button.loading` and `icon_button.loading` rows never show. Design ranks `disabled` (10) before `loading` (20), so the stylesheet follows its precedence; whether a command that is only waiting for its own request counts as disabled for that ranking is not stated. Not examined: whether any capture shows the loading ink. Not planned. |
| F-78 | **Code that restores a dropped focus has no case left for a command of the layer.** | Found in WS-23, by reading. Since G-41 the layer never natively disables a command that holds focus, so a browser no longer drops focus from one. Five places still react to that drop: the saved-view browser sends focus to the first candidate when its paging command is natively disabled (`SavedViewBrowser.tsx`); the recovery panel treats a blur from a `:disabled` target as an action that disabled itself (`WorkbookRecoveryPanel.tsx`); the reference pack panel moves focus when its origin matches `:disabled` (`useReferencePackAdmin.ts`); the Columns panel chooses another target when a move button is disabled (`WorkbookColumnsControl.tsx`); and the overlay navigation retires a focused item that is natively disabled (`useRegisteredOverlayNavigation.ts`). Each also handles a control that leaves the document, which still happens, and the overlay hook also serves native checkboxes, so none is removable whole. Read, and not proved unreachable case by case. Not planned. |
| F-79 | **A focused command in a grid row leaves the page when an inspector opens beside the grid.** | Found in WS-24 by two probes on Hosts at 1280 px (`ws24-hosts-probe-20261226b`, `-c`). The inspector narrows the grid from 1278 px to 858 px, the grid stops drawing the column that holds the row's `Inspect` command, and the command that was just pressed is no longer in the page. In the adjacent layout the inspector takes no focus when it opens, so after a pointer press the document body held keyboard focus while the inspector stayed open; a key press was not probed. When the inspector closes, the grid widens, clamps its scroll offset (1706 to 1286) and draws the cell again a moment later. The grid keeps focus through a width change for a cell and not for a control inside one. G-43 returns to the row's cell at the close for this reason; it does nothing for the focus lost at the opening. Older than WS-24. | An analyst who opens an inspector from a row's command has no keyboard focus in the page until they move it. | Accessibility defect. Not planned. |
| F-80 | **Timeline closes its Inspector on `Esc` pressed anywhere; the layout closes an adjacent inspector only on `Esc` pressed inside it.** | Found in WS-24, by reading. `useTimelineInspectorEscape` listens on the document and closes the Inspector on `Esc` from any target but a text control, without reading whether another handler took the key; the grid stops only an `Esc` that it owned (an editor or a range). The layout's own handler, which serves every surface and Timeline too, closes an adjacent inspector only when the key is pressed inside it. So on Timeline `Esc` in a plain grid cell beside the Inspector closes it, and since G-43 focus then goes to what opened the Inspector, as Core 03 REQ-03-220 says: another row's cell, which becomes the active cell, or the view bar's control. Before G-43 it stayed on the active cell. On the other surfaces the same key in a cell does nothing to the inspector. Not run in a browser row with another row's cell focused. | On Timeline a key pressed in the grid moves the analyst's place to another row or to the view bar. Two handlers answer one key by different rules. | Behaviour to decide: whether Timeline keeps its own handler. Not planned. |
| F-81 | **A Timeline grid editor opened on a pending cell starts from the saved value.** | Found in WS-25, by reading; no row covers it. Since G-46 a cell whose inspector submission or Clear contents is in flight shows the submitted value under its pending marker. `useTimelineScalarRenderers.tsx` still gives the cell's editor the row's committed value (`committedValues[binding.key]`), and `TimelineScalarEditor` compares its draft against that value to decide whether there is a change. On Hosts, Identities and the generic surfaces the editor reads the value the cell shows. | For the time a write is in flight, opening the cell shows the old text where the cell showed the new one, and typing the submitted value back counts as a change. | Behaviour to decide: whether the editor starts from the shown value, or the cell refuses an editor while such a write is pending. Not planned. |
| F-82 | **On the entity and generic surfaces a queued write's value is read from two places.** | Found in WS-25, by reading. `EntityWorkbookSurface.tsx` and `GenericWorkbookSurface.tsx` read the managed patch driver's `visibleEdit` first and the cell-write projection's submitted value second. For a queued editor write both hold the value: the driver sets a visible edit at admission, and the projection copies the queue fact's `submitted`. Timeline reads the projection alone. Not examined: which cases only the visible edit holds. One is known, a refused admission keeps a visible edit and has no queue fact. Whether a cell can show the saved value between the acceptance of a queued write and the read that follows it is not measured. | Two sources for one fact can disagree, and a change to one misses the other. | Duplication to trace before any removal. Not planned. |
| F-83 | **The Timeline conflict adapter returns a handler that nothing reads.** | Found in WS-25 while tracing G-68, by text search. `useTimelineConflictProjectionAdapter.ts` builds `handleMutationConflict` (line 162) and returns it (line 191); no other file names it. It is the only production caller of `parseSameFieldConflict` in `workbookConflictModel.ts`, whose other callers are its unit tests. The dead-code gate does not see an unread member of a returned object. | A second parser of a conflict answer that no path reaches, kept in step by hand. | Removal, of the kind G-59 holds. Joined G-59 by D-31 and removed in part A of WS-29 (§10.25), not committed. |
| F-84 | **Two job messages that an analyst now reads describe the system, not the outcome.** | Found in WS-27 while building G-69, by reading the server's failure summaries. Since G-69 a failed job shows its summary's `message`. Most are plain (`Release render failed.`, `Reporting job timed out.`, `Import apply failed.`). Two are not: `Initiating actor is no longer authorized.` (`internal/modules/reporting/reporting_job_worker.go`) and `Job failed closed after exhausting durable handler attempts.` (`internal/platform/jobs/durable_persistence.go`). Not read: every other owner's summaries; the search covered the reporting, import and platform job packages. | An analyst is told about an actor and handler attempts where the account's access or a repeated failure is meant. | Wording on the server, with the strings of G-63. Server tests compare both messages. Not planned. |
| F-85 | **After a change to a member on a later page the member list returns to its first page.** | Found in WS-27 by the browser row `module.incidents.browser.membership_management_live_pages`, on the real server: the read that follows a confirmed write is `refresh()`, which reads the first page (`incidentMembershipManagementController.ts`). The row has asserted `100 members.` after a save on the second page since before this iteration. So for such a member the card G-70 edits in is not on the page shown afterwards, and focus goes to the list. Not examined: whether a page position stays valid after a membership write. | A keyboard user who changes a member on a later page starts again from the first page, which is what G-70 removes for members on the page shown. | Behaviour to decide: the follow-up read keeps the position shown, where the server allows it. Not planned. |
| F-86 | **Two tablists outside Network Analysis write their arrow keys by hand.** | Found in WS-28 while reading for G-54. `AccountSettingsDialog.tsx` and `WorkbookShellTopBar.tsx` each compute the next tab from the key in their own handler. The layer now has `tabListKeyTarget`, which the three tablists of Network Analysis use. The account dialog selects as the arrows move; the workbook's surface tabs move focus and select on Enter or Space, as Design's keyboard matrix says for them. Neither was changed. | Four copies of one rule became two. A change to the rule, such as passing over a disabled tab, would still be made in three places. | Structure: both take the function, and the workbook's tabs keep their manual selection. Joined G-59 by D-31 and built in part A of WS-29 (§10.25), not committed. |
| F-87 | **The Deployment administration panel list and the users list mark their chosen entry with `aria-pressed`.** | Found in WS-28 by the search for `aria-pressed`. `LandingAdminLayout.tsx` draws the panels as menu items in a `nav`, each with `aria-controls` and `aria-pressed`. Design's sentence for the page says "A tablist MUST expose the panels in the table order below with visible focus state, active selected state, and accessible labels matching the panel names." `DeploymentUsersPanel.tsx` marks the selected user's row the same way, where Design §12.2 gives `menu_item.selected` the attribute `aria-selected=true`. From reading; not run, and I did not look for a later unit that changed the sentence. | Assistive technology announces a chosen panel and a chosen user as pressed buttons. The paint is right, because the layer paints a menu item for any of the four attributes. | Defect against Design, or a Design sentence to change: which is not examined. Not planned. |
| F-88 | **A pointer that arrives on a timed confirmation does not hold it when the element it came from was removed.** | Found in WS-28 by a stress of the delete row (`ws28-stress-delete`, 12 repetitions under CPU load): repetition 4 lost the notice under a resting pointer, at a step WS-28 did not change. Traced on "Trace F-88 first" (§10.21). When the element under the pointer is removed, the browser sends the next pointer event no `mouseout`, only a `mouseover` whose related target is a surviving ancestor. React (19.2.5, read in source) ignores a `mouseover` whose related target it manages, so the notice's `onMouseEnter` never runs and its clock is not held. A forced-order probe showed it twice (`ws28-probe-hold-f`, `-g`): the notice left after its 5 s with the pointer on it, while the browser's own `mouseenter` did reach the status element. The failed repetition's trace fits: the move was sent at 60 ms while `Loading` showed, and the list returned at 63 ms, which removes the `Loading` section the pointer had rested on. That trace holds no pointer events, so the match is by order. | The row can fail a run under load: once in 12 stressed repetitions here. For an analyst the case needs the pointer's first event after such a removal to land on the message, which a hand-moved pointer seldom does. By the same rule a held message can miss the leave and stay; from source, not run. Both callers of `useTransientMessageController` are affected. | Fixed on "Fix the hold" (§10.22): the hook binds the message's element by one ref and takes the pointer's and the focus's holds from the browser's own events on it. |
| F-89 | **A field group that goes unavailable disables its contents natively, also while one of them holds focus.** | Found on 2026-12-27 by the scan of §10.23 and by reading. 16 of the workbook's 49 native `fieldset` elements carry `disabled`, and so does one `FieldGroup` of the Report builder (`ExportPanel.tsx`). Three take it from an expression that is true while the form's own request runs: `NoteCreateForm.tsx:91`, `AnchoredEvidenceForm.tsx:109` and `IndicatorLifecycleWorkflow.tsx:188`. A disabled `fieldset` disables every field, choice and command inside it at once. Since unit OS-31, Design §12.2 says that a control which enters `disabled` while it holds keyboard focus stays focusable until focus departs. G-41 built that for the layer's commands one by one, and a group reaches its contents without the layer. Not rendered: in `NoteCreateForm.tsx` the commands stand outside the group, so only a field or a choice inside it can hold focus when it goes unavailable, and whether any form submits from one is not read. | The lost focus of F-32, by a path G-41 did not close. | Defect against Design by reading, not reproduced. With D-30 it is the last step of G-72; otherwise not planned. |
| F-90 | **37 disclosures are native `summary` elements, and 34 of them show the browser's default.** | Found on 2026-12-27 by the scan of §10.23. 37 `summary` elements stand in 31 production files outside the layer: workbook 27, Network Analysis 5, shell 4, imports 1. 34 carry neither a style nor a class. Three paint themselves: `CommittedSourcesPanel.tsx:385`, `WorkbookHistoryPresentation.tsx:90` and `IncidentCreationForm.tsx:264`. The layer's `DisclosureSummary` has three uses in two files. G-57 said the earlier effort named four as off the layer; none of the 37 is on it. Not rendered, and the 37 tags were read, not their places. | A disclosure takes whatever type its place gives it and does not react to the pointer. Design has no component family for one, so nothing says how it should look, and converting all of them changes 34 at once. | Structure, visible. Inside G-57, whose third part now starts with a sort and needs D-29. |
| F-91 | **The Mermaid text field is an instance of the text field family that no layer part can be the element of.** | Read on 2026-12-27. Since `cd4625356` (the Report builder authoring thread's WS-7) the drawer's diagram text is a CodeMirror view under `reportBuilder/editor/diagramText/`, and Design §13.2, adopted in `afffefe8c`, calls it "a multiline instance of the Text input/editor family of §12.1". Its frame is painted in `blockDrawerStyles.ts`: `surface-1`, a `hairline-strong` border and the focus ring on the library's focused class. Not compared with the `text_input` rows token by token, and not rendered. That thread's WS-10, not started, replaces the slide canvas's text box with a ProseMirror editor; that one is an editor on the canvas, which §12.1 keeps out of the family. | The criterion of G-72, no native field outside the part, passes while this field keeps a frame of its own. | Structure. Inside G-72, which now gives the field's rules as attributes a host can carry. The file is the other thread's. |
| F-92 | **The Return control's options are a menu drawn as a disclosure.** | Read on 2026-12-27 while the disclosures were sorted (§10.24). In `WorkbookWorkPanel.tsx` a `details` holds one layer `MenuItem`, `Return and inspect`, placed absolutely under a summary whose label is the character "▾" (line 533). No element has the menu role. The component sets no handler for Escape or for a press outside; the item closes it by removing the `open` attribute. Not rendered and not driven, so what the shell's Escape ladder does with it is not known. | A keyboard or assistive-technology user meets a disclosure that looks like a menu and has none of a menu's keys. The menu part of G-57 does not reach it, because the search for the menu role does not find it. | Structure. Not planned. It would be a seventh surface of G-57's menu part. |
| F-93 | **The compact type role is applied in part.** | Read on 2026-12-27 while unit OS-33 was drafted. Design §6.2 gives `{typography.compact-metadata}` five members, and its family is IBM Plex Sans Condensed, which the font bundle ships. Six production files take its size, weight or line height and leave the family inherited: `controlLayer.ts` (a legend and a field label), `shared/dataTable.ts` (a header cell), the Report builder's `drawerStyles.tsx`, `FileSubmission.tsx`, `NetworkFlowMappingPanel.tsx` and `WorkbookPresenceMarkers.tsx`. Three workbook inspector files apply the role whole. Not rendered. | §6.2 says typography uses the registry's roles. A role taken in part is an unnamed role of its own, and the same kind of caption has two faces across the client. | Structure, visible. Not planned. Unit OS-33 settles it for labels and legends only. |
| F-94 | **The scalar key model's navigation half is reached by no key.** | Found on 2026-12-28 while the branches of G-59 were confirmed dead (§10.25), by reading. `onScalarEditorKeyDown` in `useTimelineKeyboardController.ts` returns for every arrow, `Home` and `End`, and handles Enter and Tab itself when `gridEditorDepartureChord` names them. `mapTimelineScalarEditorIntent` is asked only after that, and its navigation keys are those same arrows and chords. So for every key that reaches it, it answers `close_inspector` or `none`. Its `save` and `navigate` answers, the `restore_prior_grid_focus` intent (which nothing produces at all), `executeScalarSaveIntent` and the `navigate`, `save` and `restore_prior_grid_focus` cases of `executeScalarEditorIntent` are not reached, and neither is the controller's own `blank_row_commit_accepted` timing. The mark the performance contracts name is written in `useTimelineScalarRenderers.tsx`. The model's unit test still exercises the unreached answers. Not run: no probe counted the calls. | About 150 lines of key handling in two files that a reader keeps in step with the live path in the controller, and a unit test that passes on behaviour no analyst reaches. G-44 (Alt+Enter) names lines of this half as a place it changes. | Removal, of the kind G-59 holds. Not planned. If it goes, the model keeps Escape and the controller's handler loses its executor. |
| F-95 | **A flag of the Timeline's saves is false at every producer.** | Found on 2026-12-28 while G-59's "by inference only" site was read (§10.25). `promoteToCommittedRowInspect` is set from one expression, `surface === "inspector" && snapshot.recordId === null`, in `queueCollectionSave` of `useTimelineMutationCommands.ts` (line 706). Every other producer passes `false`. The inspector's collection inputs are rendered only for a live subject, and a live subject has a record, so the expression is false there too. It is read in `timelineAcceptedMutationEffects.ts` and carried there through the mutation driver, the mutation owner, the row mutation coordinator and the controller ports. By reading; the inference that no draft row reaches the inspector's collection inputs was not tested. | A second way to open the inspector after a save that no path takes, carried through six files, and passed as `false` by five test files. | Removal, if the inference is proved at the build. Not planned. |
| F-96 | **Focus in the status strip scrolls the workbook's work area by a pixel.** | Found on 2026-12-28 by a probe while G-57's new capture was placed (§10.26). The status strip is 32 px high with `box-sizing: border-box` and a top hairline, so its content box is 31 px. A child of it is 32 px high: the surface tabs take the strip's height as their least (`surfaceTabLayoutStyle`). The strip centres it, so it lies half a pixel outside the strip at both edges (868.5 to 900.5 in a strip of 868 to 900, at 1440 by 900). The work-area section that holds the strip, `timeline-mutation-substrate-ready`, clips its overflow and has a scroll height of 861 px in a box of 860 px (681 in 680 at 1024 by 720). `focus()` on the `More views` control, with its menu closed, sets the section's `scrollTop` to 1. It stays 1 after the menu closes and through a change of the window's size. Part B changes none of the strip's layout files. By probe on the Timeline (`ws29b-probe-1`, `-2`); the cause by reading. A Tab key press and the other surfaces were not probed. | The view bar and the grid move up 1 px when a control of the status strip takes focus, and stay there. A capture taken after such a focus differs by that pixel. | Structure: a strip whose children fit its content box. Not planned. |
| F-97 | **Seven overlays of the view bar are 16.4 px wider than the token that sizes them.** | Read on 2026-12-28 while the Sort menu moved to the layer's menu surface (§10.26). `menuStyle` in `workbookGridControlStyles.ts` states `inlineSize: min(var(--ct-layout-viewBarOverlayMaxInlineSize), 92vw)` with a padding of 0.45rem, a hairline border and no `box-sizing`, so its box is the token's 28rem and 16.4 px more. Seven files spread it whole: `SavedViewBrowser.tsx`, `WorkbookAuthoringReferenceControl.tsx`, `WorkbookColumnsControl.tsx`, `WorkbookFiltersControl.tsx`, `WorkbookIncidentIdentityDisclosure.tsx`, `WorkbookReferenceControl.tsx` and `WorkbookWorkPanel.tsx`. The Sort menu, on the layer's surface, has the token's size. By reading and by the Sort menu's golden; the seven were not measured. | Overlays of one bar in two widths, and a token named a maximum that seven of its users exceed. | Structure: one box model for the bar's overlays. Not planned. |
| F-98 | **The dead-code gate fails on `main` for an export this part does not touch.** | Found on 2026-12-28 when the gate ran for G-56 (§10.27). `make frontend-fallow-static` exits 2 with one blocking finding, `unused_exports: apps/web/src/reportBuilder/model/deckEdits.ts (textLimit)` (`20261228T144235Z-p171770`). The function is exported at line 900 of that file and called only at its line 920. The export came with `8a5920047`, "Store slide text as a tree of characters", a commit of the Report builder's thread. The gate fails the same way on `47703a6f0` (`20261228T154051Z-p603442`). Part B changes no line of the file. The gate is a `ci` row (TH-HARNESS-REQ-070), so `make check` does not show it. | `make ci` fails on `main` until the function loses its `export` or gains a reader. Any part that runs the gate meets this finding first. | Dead code: one keyword, in the Report builder thread's file. Not fixed here; not planned. |
| F-99 | **The name of a reference field in an authoring form is plain text beside compact labels.** | Seen on 2026-12-28 in the captures reviewed for G-56 (§10.27): `Review Owner` and `Blocked Tasks` in `coordination-status-review-authoring`, `Incoming Owner` in `ordinary-reference-authoring`. `WorkbookAuthoringReferenceControl.tsx` draws the name as a `span` inside a `FieldGroup` that an `aria-label` names. It is 14 px at weight 400 in the primary ink. The labels of the text fields and the selects of the same form take the compact role since G-56. Design §12.5 states the type of the label of a text field or a select and of the legend of a group of fields; this name is neither element, so no sentence covers it. By reading and by the two captures. | One form names its fields in two types, and the larger falls on the fields that hold references. | Structure: the name is the group's `legend`, which the layer types. Not planned. |
| F-100 | **The names of a menu's groups are drawn three ways.** | Read on 2026-12-28 while the Sort menu's capture was reviewed for G-56 (§10.27). Design §6.2 gives the section heading role to "Inspector sections, dialog headings, grouped menus". `More views` draws its group names as legends with an inline style: the metadata role in uppercase in the subtle ink (`systemViewSwitcherGroupLabelStyle`). The Sort menu's `Applied sorts` and `Add sort` are legends with no style. They drew the menu's 14 px text; since G-56 made their field sets `FieldGroup`, they take the layer's legend type, the compact role in the muted ink. The Filters overlay, a dialog, heads `Applied filters` and `More applied query` with `strong`. The browser check of G-56 compares no legend inside a menu. By reading and by the capture `workbook-view-bar-ordered-maximum-sort`. | Two menus of the workbook name their groups differently, and neither as Design's table states. G-56 changed how the Sort menu's two names look without a rule that names them. | Design and structure: one rule in the layer for a group's name in a menu, once the maintainer says which type it is. Not planned. |

F-66 to F-73 come from the baseline of §10.12: three from its traces, five
from its seeded walk and its look at two goldens. On the maintainer's "Add
the findings" each has a gap. Reading the adopted text for those gaps
corrected three of the rows, and each says how. F-74 to F-80 were found
while later steps were drafted or built; each row says where, and none has
a gap. F-81 to F-88 were found the same way in WS-25, WS-27 and WS-28.
F-89 to F-91 come from the reread of WS-29 (§10.23): F-90 and F-91 lie
inside G-57 and G-72, and F-89 joins G-72 by D-30, accepted on 2026-12-27.
F-92 and F-93 come from the sort of the disclosures (§10.24) and from the
drafting of unit OS-33 (§10.11); neither has a gap. F-94 and F-95 come from
part A of WS-29 (§10.25), where the branches of G-59 were confirmed dead;
neither has a gap. F-96 and F-97 come from G-57 of part B (§10.26), and
F-98 to F-100 from G-56 (§10.27); none has a gap.

### 10.3 Gap register

Kinds are those of §9.3: **removal**, **structure** and **visible**. A gap
that needs a unit of §10.11 or a decision of §10.4 says so and does not start
without it. "Trace first" means that the gap's first step reads or runs what
the plan did not, and that the remediation is rewritten here if the trace
contradicts it.

#### Run failures (WS-22)

**G-37. A picture stays on the slide while its covers or crop change
(F-30). Visible: the picture no longer blinks out, and keys are no longer
lost. Rewritten on 2026-12-26 from its trace.**

- Remediation: the slide view keeps, for each image block, the last picture
  it drew that could be copied, and a pending copy is made from that one. An
  `img` can be copied only once it has decoded, and every draw makes a new
  `img`, so today a cover or crop change that follows a draw within the
  decode time has nothing to copy and the slide shows no picture until the
  next read answers. The kept picture is dropped when a draw shows no
  picture for the block, so pixels never outlive a withheld record or pass
  to another file. The canvas controls are not changed: they lose their
  picture only because the slide does.
- Area: implementation (`reportBuilder/view/slideViewController.ts`), tests.
- Rationale: the controls of an image part are placed over the drawn
  picture, and they are right to leave when there is none. The defect is
  that the view withdraws a picture it has every right to keep showing. A
  control target taken from stored geometry, as first planned, would keep
  the controls over an empty frame and leave the blink.
- Long-term benefit: one rule for what a pending edit may copy, held where
  the picture is drawn; the editor needs no knowledge of the paint state.
- Compatibility and migration: none. No stored shape and no text changes.
- Risk if left: an analyst who moves a new cover by keyboard loses moves at
  random and sees the picture blink out, and the builder's visual row fails
  some runs, as it did twice on 2026-12-25.
- Passes when: the forced-order unit check fails before the change and
  passes after it; the forced-order browser probe shows the control kept;
  the builder's visual row passes 20 of 20 runs of `make test-stress` under
  CPU load; no golden changes.
- Baseline, 2026-12-26: reproduced. The visual row failed 3 of 20 stress
  runs under CPU load (repetitions 4, 7 and 16), each at
  `report-builder.visual.spec.ts:252` with the cover at 300, 135 after
  three `Shift+ArrowRight` presses. A new cover starts at 240, so one move
  was applied and two were lost; the first record of this baseline said all
  three, which was wrong.
- Trace, 2026-12-26: the drawn picture is withdrawn, not the grid. Run
  `ws22-forced-g37-20261226a` pressed the key in the page at the moment the
  covered picture's `img` was inserted, before it decoded. The move was
  applied (240 to 300), the next draw removed the `img` and drew nothing,
  the cover's control was removed with it, and both came back 61 ms later
  when the next read answered. Twenty stress repetitions with a recording
  probe all passed (`ws22-trace-g37-stress-20261226a`): the probe's own
  round trip between focus and the keys moved the keys out of the window.
- Built, 2026-12-26 (§10.13): the slide view keeps, for each image block,
  the last of its pictures that could be copied, and a pending cover copies
  that one. The unit check failed before the change and passes after it,
  and fails again with the second half of the rule removed. The same forced
  key on the fixed tree (`ws22-forced-g37-fixed-20261226a`) shows the
  undecoded `img` replaced by a copy and the cover's control kept. The row
  passed 20 of 20 stress runs under CPU load
  (`ws22-stress-g37-20261226a`); no golden changed.

**G-38. A moved editor is reopened without the library committing its old
position (F-40). Structure. Traced in WS-20.**

- Cause, from the baseline (§10.12): `RangeError: Invalid index : 4` was
  recorded in 18 of 20 stress runs of the collaboration row, once in each
  and always with one stack: `Array.with`, the grid library's row update,
  its editor commit, its `selectCell`, and a microtask of the adapter. The
  microtask is the one that the retained-cell effect of
  `packages/grid-adapter/src/SemanticDataGrid.tsx` queues to reopen an
  editor whose row changed index. The position it passes is valid. The
  library's `selectCell` first commits the editor it still holds, at that
  editor's old row index, with `rows.with(oldIndex, row)`. When the rows
  have shrunk below that index the call throws, and the reselection does
  not happen. The adapter's comment at the microtask assumes the library
  has dropped an out-of-bounds editor by then; it has not. This gap's first
  writing, that the adapter hands the library a position that is gone, was
  wrong.
- Remediation: start from an adapter unit check that fixes the order: an
  editor open on a row, rows removed so that the editor's old index is past
  the end, then the reselection. Then change the adapter so that it never
  asks the library to select while the library holds an editor at an index
  its rows no longer have. Either the adapter closes the library's editor
  before it hands the library the shrunken rows, or it reopens only after
  the library's render has dropped that editor; the unit reproduction
  decides which. No index is clamped and no exception is caught. The
  comment is corrected with the code.
- Area: implementation (grid adapter), tests.
- Rationale: the adapter already keeps the editor by identity. The fault
  is the order of two steps, so the fix is an order the adapter controls.
- Long-term benefit: an open editor survives rows that leave above it, on
  every grid, and G-39 can start.
- Compatibility and migration: none.
- Risk if left: an exception each time a row leaves above an open editor
  through another analyst's change. The row's own assertions pass in all 20
  runs, so what the analyst sees of the editor afterwards is asserted by
  nothing and was not determined in the baseline.
- Passes when: the adapter unit check fails before the change and passes
  after it; the collaboration row records no page error in 20 of 20 stress
  runs with the gate on. Today it records one in 18 of 20.
- Cause, made exact in WS-22: "the rows have shrunk below that index" was
  too wide. The library drops an editor by itself once its position lies
  beyond its selection bounds, and those bounds count the adapter's draft
  row. The one position it keeps and cannot commit is the index equal to
  the number of records: an editor on the last record, a row that leaves
  above it, and a draft row on show. The unit check reproduced it with two
  records as `RangeError: Invalid index : 2`, and the editor was gone with
  its draft, which answers what the analyst saw.
- Built, 2026-12-26 (§10.13): of the two orders the gap offered, the
  adapter closes the library's editor, uncommitted, in the layout effect
  that queues the reselection. React flushes that update before the
  microtask runs. The unit check failed before the change and passes after
  it: the editor is reopened on its record with its draft, its text
  selection and focus, and nothing is committed. The collaboration row
  passed 20 of 20 stress runs with the gate on
  (`ws22-stress-g38-20261226a`), and no file of that run names the
  exception.

**G-39. Every browser row rejects runtime errors (F-42). Structure, tests
only. Depends on G-37 and G-38.**

- Remediation: measure first: one pass of the three suites with the gate
  reporting and not failing lists what each row logs. Then `reject` becomes
  the fixtures' default. The `runtimeErrors` option leaves the 44 files that
  set it. `rejectUnexpectedPageErrors` and its ten callers are deleted, and
  so are the two listeners in `evidence-integration.spec.ts` and
  `timeline-range-selection.spec.ts`. A test that provokes an error
  declares the message it expects, as the 44 files do today.
- Area: tests (browser fixtures), documentation (the e2e guide).
- Rationale: two mechanisms serve one purpose, and 135 of the 179 spec
  files do not set the option. Ten of those check page errors in single
  tests, and two keep a listener of their own.
- Long-term benefit: an uncaught error or a console error fails the row
  that causes it, whichever surface the row drives.
- Compatibility and migration: none in the product. Rows may begin to fail
  on errors that exist today; each is a finding that is fixed or declared
  before the default changes.
- Risk if left: an error such as F-40 stays invisible in three quarters of
  the files.
- Passes when: no spec file sets the option; the three suites pass with the
  default; a page error seeded in a workbook row fails that row; every
  unexpected entry of the measuring pass is fixed or declared.
- Stays as it is: failed requests are not judged, an error after settlement
  has begun is not counted, and the rows run in Chromium only.
- Baseline, 2026-12-26: the measuring pass ran the accessibility, stateful
  and functional suites with a recording probe in the fixture: 685 rows of
  137 spec files, 29 of them gated. It recorded 642 failed-request records,
  8 content-policy refusals in rows that declare them, 2 refused WebSocket
  handshakes and one page error, the `RangeError` of G-38. The default
  would fail one row of these suites today. The visual suite's 23 spec
  files were not in the pass, and G-39 measures them before the default
  changes. A passing cohort that is not visual keeps no Playwright report,
  so a measurement has to write its own record.
- Built, 2026-12-26 (§10.13): the option is removed and not defaulted. The
  fixtures build the gate for every row, and no row can switch it off. The
  44 `test.use` statements are gone, and so are
  `rejectUnexpectedPageErrors` with its 12 calls in 10 spec files, the 7
  `beforeEach` hooks those calls left empty, and the listeners of the two
  specs. A page error seeded in a row of a file that never set the option
  fails that row (`ws22-g39-seed-20261226a`). The visual suite was not
  measured apart: all five suites of `make browser-e2e` ran with the gate
  on, 654 browser rows, and none reported an unexpected entry. The 31
  measurement rows the gate covers for the first time ran too; 30 pass, and
  the one that fails misses a timing budget for a reason older than this
  workstream (F-76). No guide names the option or the older check, so none
  changed.

**G-40. A test names the presentation a size must show (F-35). Tests
only.**

- Remediation: after a viewport change the test states which presentation
  of the inspector's section navigation that size shows by Design, and
  waits for it. `settledAlternative` accepts whichever presentation is
  visible, which is true at once after a resize and before the inspector
  has measured its new width; it stays for the places where both are legal.
  Its other callers are swept for a viewport change before the call.
- Area: tests.
- Rationale: the row adapted to what it saw and so could see the old state.
  Stating the expected presentation also checks the product, which the
  adaptive read did not.
- Long-term benefit: the row fails only when the inspector shows the wrong
  presentation for its width.
- Compatibility and migration: none.
- Risk if left: the accessibility suite fails some runs for a reason that
  is not the product's.
- Passes when: the row passes 20 of 20 stress runs under CPU load, and
  fails when the navigation is kept folded at 1280 px.
- Baseline, 2026-12-26: not reproduced. The row passed 20 of 20 stress
  runs under CPU load, so the first half of the criterion is met before
  any change and proves nothing. The proof is the second half, the failure
  with the navigation kept folded at 1280 px.
- Built, 2026-12-26 (§10.13): the row waits for the listed navigation at
  1280 px and at 125% zoom and no longer asks which presentation is on
  show. The sweep's answer is one rule in place of a caller-by-caller
  repair: a step that may meet either responsive presentation, and every
  temporary presentation, first waits until the shell states the band of
  the size the test set. With the navigation kept folded at 1280 px the
  row fails at the wait for the list (`ws22-g40-folded-20261226a`). With
  the shell made to learn its size 400 ms late the old row fails at its
  first box read (`ws22-g40-delay-old-20261226a`); with 150 ms the
  repaired row passes (`ws22-g40-delay-new-20261226e`). It passed 20 of 20
  stress runs (`ws22-stress-g40-20261226a`). What the rule does not reach
  is F-75.

#### Commands that wait (WS-23)

**G-41. A command has one pending state and one unavailable state, and
neither drops focus (F-32, F-59, F-63). Visible. Traced and rewritten
2026-12-26.**

- Trace, 2026-12-26 (run `ws23-trace-shell-20261226a`; a temporary probe in
  the account accessibility row, restored afterwards): `Save profile` holds
  focus and is pressed with Enter while its request is held. 6 ms after the
  press the command is natively disabled and carries `aria-busy="true"`.
  At 12 ms it receives a blur with no related target and the document's
  active element is `body`; that holds for as long as the request is held.
  When the request ends, `aria-busy` returns to `false` and the command
  stays natively disabled, because the saved form has nothing to save. Tab
  then goes to `Refresh profile`: Chrome continues from the command's
  place. The ring seen on the disabled command in the baseline's capture
  fits the 6 ms between the two events; that is an inference, not observed.
- What the trace changes: the loss has two moments. The remediation written
  before the trace kept the command focusable while its request runs and
  left native `disabled` to every other reason. On this command that moves
  the loss from the start of the request to its end.
- Scan, 2026-12-26 (TypeScript parser over the production `.tsx` files of
  the client and its three packages): 381 commands of the layer take
  `disabled`, `aria-disabled` or `aria-busy`. 289 take native `disabled`,
  143 of them from an expression that names a pending state by a wide
  vocabulary, which also catches a command that waits for data. 100 write
  `aria-disabled` by hand; 91 of those take no native `disabled`, so they
  stay tab stops while unavailable, and 60 of the 100 name a pending state.
  41 write `aria-busy`, 22 as a value that leaves `aria-busy="false"` on an
  idle command. The client therefore holds two hand-made forms of
  "unavailable", and the hand-written one is the form that keeps focus.
  Design §12.2 gives `not_focusable` to every `disabled` row and `tabbable`
  to every `loading` row.
- Remediation: the layer owns both states, and a call site says only which
  one holds.
  1. `pending` means "my own request is running". The layer sets
     `aria-busy="true"` and `aria-disabled="true"`, ignores activation and
     keeps the command a tab stop, as the `loading` rows say. It outranks
     `disabled` for focusability, so a site does not take the pending term
     out of its `disabled` expression. `Button` and `IconButton` take it:
     Design has a `loading` row for those two families and none for a menu
     item, a tab or a chip. This part needs no decision.
  2. `disabled` means unavailable for any other reason. The layer sets
     native `disabled`, except that a command which becomes unavailable
     while it holds focus stays focusable, with `aria-disabled="true"` and
     activation ignored, until focus departs. Decision D-25 accepted it and
     unit OS-31, adopted 2026-12-26, states it in Design §12.2; before that
     Design gave the rule to the browsing controls only (§8.3, "An
     exhausted control remains focusable but unavailable until focus
     departs").
  3. Call sites stop writing `aria-busy` and `aria-disabled` on a layer
     command. The layer's own property types forbid both, as they forbid
     an inline paint, so `make lint CHECK=types` rejects a site and no new
     lint pass is needed; the compiler also sees an attribute that arrives
     through a spread, which a syntax pass does not. The 91 commands that
     are tab stops while unavailable become `disabled` or `pending`. Their
     conversion follows part 2: without it they would lose focus where
     they do not today.
     With part 2 a site needs no reading to keep focus: any command that
     becomes unavailable while focused is held by the layer, and `pending`
     only adds the busy state. Without part 2 each of the 143 sites must be
     read to tell its own request from another reason.
  4. The rule in the authenticator setup block that counts a blur from a
     control that has just become unavailable as focus still held (§9.24)
     is deleted once its commands are converted.
  5. Fields. A focused field that its form disables has the same loss. 22
     field sites take a pending state, six of them through a disabled
     `fieldset`. The answer is the same rule, and it is built with the
     field parts of G-72, which do not exist yet. In the six fieldset forms
     the submitting command sits outside the fieldset, so parts 1 and 2
     reach it.
- Area: implementation, tests, documentation (the control layer's guide).
  Specification: one paragraph of Design §12.2 by unit OS-31, adopted. No
  harness tool changes.
- Rationale: Chrome drops focus from a button that disables itself and
  jsdom does not, so unit tests cannot see it. Two properties with one
  meaning each make the right behaviour the only way to say "pending" or
  "unavailable".
- Long-term benefit: Enter on any command keeps the analyst's place, a
  command that is unavailable is skipped by Tab as Design says, and tests
  read one form of each state.
- Compatibility and migration: an idle command no longer carries
  `aria-busy="false"`. Tests that assert `disabled` on a pending command
  assert `aria-disabled`. With part 3, a command that is unavailable and
  not focused leaves the tab order at 91 sites. No text changes. The
  loading paint is unchanged by design, so a golden that differs is a
  finding.
- Risk if left: after Enter on such a command the next Tab starts from the
  command's place with no element focused, and a key meant for the dialog
  or panel goes to the document.
- Passes when: a browser check on one command of the shell, the workbook,
  Network Analysis and the Report builder finds focus on the command while
  its request is held and after it ends, and fails before the change; the
  type lint fails on a seeded `aria-busy` and `aria-disabled`; the setup
  block's row passes without its blur rule.
- Baseline, 2026-12-26: seen in the seeded walk on three more commands.
  After `Save profile` in Account settings is pressed from the keyboard
  and disables itself, the document's active element is not the command;
  Tab then goes to `Refresh profile`. The same holds after
  `Create snapshot` and `Save promoted fields`. In the capture of the
  last, a focus ring is still painted on the disabled command although it
  is not the active element.
- Site added, 2026-12-26 (F-66): the saved-view browser's `pagingButton`
  is one of the hand-made pending states. Its set of commands is adopted
  text (Design §8.3 and §12.8) and stays.
- Built, 2026-12-26 (§10.14, §10.15): parts 1 to 4. Part 5, the fields,
  waits for G-72. Three things came out differently from the text above.
  A pressed command keeps focus where a site used to hand focus to a
  neighbour, because criterion `D-AC-107` says it "is still the active
  element afterwards". Five panels' Refresh commands say `pending` for
  their own read, because a focus return targets them and a natively
  disabled command cannot take it; so some of the 91 were read after all.
  The Report builder's unavailable menu items and ribbon commands were
  reachable by key on purpose, and are not now. The criterion's
  held-request check exists for the shell and the workbook and not for
  Network Analysis or the Report builder (§10.15, limits).

**G-42. One part appends to a list (F-54). Structure, visible. Depends on
G-41. Rewritten 2026-12-26 from adopted text. Decision D-26 accepted and
unit OS-32 adopted, 2026-12-26.**

- What the reading changed, 2026-12-26: the remediation written with the
  plan gave the part "the focus on the first added row", which is what
  G-36 built for Committed sources. Adopted text says otherwise for three
  of the seventeen lists. The browsing footer: "Controls retain focus
  through explicit loading" and "An exhausted control remains focusable
  but unavailable until focus departs" (Design §8.3, and Core 03 §14.9 in
  the same words). The incident directory: "Directory activity MUST NOT
  replace a creation draft or move focus away from its current control"
  (Design §4.6). The connections list: "Results never take focus" (Design
  §12.7A). Unit OS-31 now gives every command the footer's second
  sentence. No adopted sentence says where focus goes at the other
  fourteen lists, so one part with one behaviour needs a rule for them.
- Read at the seventeen sites, 2026-12-26 (the sixteen of F-54 and
  Committed sources): each builds its own command.
  The browsing footer follows §8.3 with focus tracking of its own.
  Committed sources moves focus to the first added row when its command
  leaves. The two indicator lists draw the command only while no read
  runs, so a pressed command leaves at the press. The Report builder's
  three drawer lists change the command's label to "Loading…" while it
  loads. Most disable the command while it loads, which the layer now
  holds when the command is focused (G-41).
- Remediation: a shared part beside `ListPaging` for lists that append,
  with the footer's rule, which unit OS-32 states for every such list:
  1. The command, with the owner's label, is drawn while a later page
     exists, or while it is pending or holds focus.
  2. While its page is read it says `pending` (G-41) and keeps focus. Rows
     that arrive never take focus.
  3. After the last page the command stays, unavailable, while it holds
     focus, and is not drawn once focus has left.
  4. A failed read keeps the loaded rows, shows the owner's failure text
     beside the command and offers `Retry` for that read.
  The seventeen sites use it, and Committed sources stops moving focus to
  the first added row.
- Area: implementation, tests. Specification: one paragraph of Design
  §12.8 and one criterion, by unit OS-32.
- Rationale: seventeen sites each build their own command, and adopted
  text already gives three of them one rule. A second rule for the other
  fourteen would give the part a parameter that chooses where focus goes.
- Long-term benefit: a list added later appends the same way, Enter
  pressed again reads the next page, and one selector function names the
  command.
- Compatibility and migration: after the last page of Committed sources,
  focus stays on `Load more sources`, unavailable, in place of the first
  added row. The two indicator lists keep their command through its read.
  The Report builder's three drawer lists keep the label `Show more`
  while loading and show the pending marker in place of "Loading…". No
  other label changes.
- Risk if left: seventeen ways to append, among them commands that leave
  at the press.
- Passes when: no production file outside the part renders a `Load more`,
  `Load older` or `Show more` command; the part's unit row covers the
  pending state, the last page with and without focus, and a failed read;
  a browser row appends on one list of each area by pointer and by key
  and finds the command focused after each read.
- Built, 2026-12-26 (§10.16). Four things came out differently from the
  text above. The label does change at four lists: after a failed read
  the command of Committed sources and of the Report builder's three
  drawer lists reads `Retry`, as the unit's "offers Retry for that read"
  says, where it kept its own name before. Two more lists moved focus to
  an added row and no longer do: the deck list and the screenshot picker.
  Two lists drew their command, disabled, with no later page, and no
  longer draw it: the users list and record history. Twelve lists pass
  the part no failure and keep the statement and the recovery they had.
  The browser criterion is met in part (§10.16, limits).

#### Workbook focus and keys (WS-24)

**G-43. Closing an inspector returns focus to what it was invoked from
(A2). Visible. Needs unit OS-12. Rewritten from its trace on 2026-12-26;
built in §10.17.**

- What the trace found: the return had three mechanisms and no owner. The
  layout recorded the focused element at the opening. Hosts, the entity
  surfaces and Assessments each captured a continuity token by hand at each
  opening site, and its restore wrote the opening's scroll position back,
  against Design §8.4. Timeline captured a token again at the close with
  the active cell, which is why row B's menu returned to row A. Timeline's
  document-level `Esc` handler also moved focus to the active cell with a
  request that reveals it. The inspector coordinator's focus port had no
  production caller.
- Corrections to the first form of this gap: an invoker that is gone falls
  back to its row and then to the grid (Design §8.5), not to the active
  cell. The same-field conflict resolver's return is not an inspector close
  and keeps its own rules for giving way to the analyst; it becomes a focus
  return that leaves the grid in place, and does not go through the owner.
- Remediation: one owner, `useWorkbookInspectorReturn`, records what an
  inspector is invoked from and returns there once, at the close. The
  layout calls it at the region's opening and closing on every surface.
  - The invoker is what holds keyboard focus at the invocation: a control
    outside the grid, or a grid cell.
  - An element that the grid draws is never held. The grid redraws its
    cells when its width changes, as it does when an inspector beside it
    opens or closes, and only the grid keeps focus through that (found by
    probe, §10.17). A grid control therefore stands for its cell, unless
    an owner declares it and can find it again when the return is made. A
    control in a column that is no field, such as a row's `Inspect`
    command, returns to the field the analyst was in, or to the row's
    first field.
  - An invoker that is gone by the close is declared: Timeline's row menu
    declares the cell it was opened on. A collection trigger declares its
    cell and itself; Timeline's element registry looks the trigger up by
    its key at the return, as it did before, so the trigger takes focus
    back while it is drawn and its cell does otherwise.
  - Every opening command is an invocation, also while the inspector is
    open: Timeline's opening commands and an entity row's `Inspect`
    command.
  - On the surfaces whose inspector follows the grid's active cell, an
    active cell that moved after the invocation is the row the inspector
    was last opened from, and the return goes there. This reading of "the
    row … it was opened from" is mine; adopted text does not say what
    holds once the analyst moves to another row.
  - Focus returns when the region took it along, or when the analyst
    dismissed the inspector with `Esc`, wherever the key was pressed: Core
    03 REQ-03-220 makes that key a close and a return. A close by a
    control that remains leaves focus on that control. The first build
    left focus alone for both, and a browser row failed on it (§10.17).
  - A control outside the grid returns while it is drawn and usable.
    Otherwise the return goes to the cell, the row's first presented
    field, the grid and the shell, through one grid function that the row
    menu shares (`returnWorkbookGridFocus`), and the grid's scroll stays
    as it is.
- Removed with it: the three surfaces' tokens and capture sites, Timeline's
  three return paths, the focus move in Timeline's `Esc` handler, the
  coordinator's focus port and `completeAction`, and the continuity port's
  token capture and restore.
- Area: implementation, tests. The specification part is unit OS-12,
  adopted.
- Rationale: the analyst lands on what they inspected, and Core, Design
  and the code state one rule.
- Long-term benefit: a new way to open an inspector gets the return with
  no code, or declares its invoker in one call.
- Compatibility and migration: see §10.17 for the changes an analyst can
  meet.
- Risk if left: Core and Design say "opened from" while the code returns
  to the prior cell.
- Passes when: a browser row finds focus on the view bar control that
  opened the inspector, on row B's cell with the grid's scroll unchanged
  by the close command and by `Esc`, and on the grid when the invoking row
  left while the inspector was open; it fails with the present return. A
  second row finds focus on the row of an entity's `Inspect` command, at
  both layouts and when the command is pressed while the inspector is
  open. Rows that exist already find focus on the view bar control after
  `Esc` pressed outside the Inspector, and on a collection trigger after
  its Inspector closes.

**G-44. Alt+Enter inserts a line break, and Shift+Enter moves up (A6).
Visible. Needs unit OS-20.**

- Remediation: in the grid editors that take line breaks, Alt+Enter inserts
  the line break and keeps the editor. Shift+Enter commits and moves up in
  every cell and in the new row, as Enter moves down. The key handling is
  in `TimelineScalarEditor.tsx`, `WorkbookGridEditorControl.tsx`,
  `useTimelineGridAnchorController.ts` and
  `useTimelineKeyboardController.ts`; the fields are recounted at the start.
- Area: specification (Core 03 REQ-03-218, Design's keyboard matrix, the
  sentence of unit IF-8), implementation, tests.
- Rationale: Shift+Enter pressed by habit in a short field stores a line
  break that the saved cell shows as a space. Spreadsheets use Alt+Enter,
  and Shift+Enter then means the same thing in every cell.
- Long-term benefit: one meaning for each departure key across the grid.
- Compatibility and migration: an analyst's habit changes: Shift+Enter no
  longer inserts a line break. Stored values do not change. The Inspector's
  editors are outside the gap.
- Risk if left: stray line breaks in short fields, hard to see once saved.
- Passes when: unit and browser rows show the line break on Alt+Enter with
  the editor kept, and the move up on Shift+Enter in a multiline field, a
  single-line field and the new row; any text that names the key says
  Alt+Enter.
- 2026-12-28 (§10.25): finding F-94 says no key reaches the `save` and
  `navigate` answers of `timelineKeyboardIntentModel.ts`; Enter and Tab are
  handled in the controller before the model is asked. The build reads
  that finding first, so that the key is changed where it is handled.

**G-45. A nested scrollport takes the movement of content that arrives in
it (A9). Visible only in that a press is no longer lost. Needs unit
OS-15. Built in §10.17, for every element the owner holds and not for a
pressed one alone.**

- Remediation: the owner of the inspector's reading position holds a
  pressed control's place against every scrollport between the control and
  the inspector body, not against the body alone. When content arrives
  above the control inside a nested scrollport, that scrollport's offset
  takes its height. The two commands that did nothing once and were never
  examined again, on the pivot row and the Evidence row, are run under the
  same forced-order check.
- Area: specification (the rule of A4 with no exception), implementation,
  tests.
- Rationale: "a pressed command keeps its place" has one exception today,
  and no row covers it.
- Long-term benefit: the rule holds for any nesting an inspector section
  adds later.
- Compatibility and migration: none.
- Risk if left: a press that lands on a control that has just moved does
  nothing, with no message.
- Passes when: a forced-order browser check commits content inside a nested
  scrollport between press and release and finds the command under the
  pointer and activated; it fails before the change.

#### Cell state and inspector editing (WS-25)

**G-46. A pending cell shows the submitted value wherever the client knows
it (A5). Visible. Needs unit OS-19. Rewritten 2026-12-27 from its trace;
built in §10.18.**

- Remediation: each write owner outside the queue reports, for every cell
  it writes, the value the client holds. `WorkbookExplicitPatchOwner.ts`
  reports the `value` of a scalar change of an inspector submission, and
  `WorkbookBatchOperationOwner.ts` an empty value for Clear contents. They
  report no value for an action payload, a paste, a fill and a tag
  assignment, whose stored result the server decides. The cell-write
  projection (`workbookCellWriteProjection.ts`) carries that value in its
  pending state, as it already does for an editor commit, and one reader,
  `workbookCellWriteShown`, gives every surface kind the value to draw
  under the pending marker. A record-reference cell keeps its saved label,
  because the client holds the record's identifier and not its label. A
  refusal returns the saved value and is handled where it is today.
- What the trace changed: the answer needs no state of its own. A surface's
  rows take the answered row in the notification that ends the marker
  (`useGenericSurfaceQuery.ts` for an inspector submission, the Timeline
  owner, the batch apply), so the saved value does not return between the
  answer and the next read. An "answered" state was built for that window
  and removed when the forced-order check passed without it. The planned
  sentence "an editor opened on it starts from it" holds on Hosts,
  Identities and the generic surfaces only: a Timeline editor opened on
  such a cell still starts from the saved value (§10.18, limits).
- Area: specification (Design §8.2), implementation, tests.
- Rationale: Design §8.2 says that a pending cell shows the submitted
  value. The code did so for editor commits only.
- Long-term benefit: one rule a reader can state: the cell shows what was
  submitted when the client knows it, and what is saved when it does not.
- Compatibility and migration: cells change at submission, not at
  acceptance. No wire or stored shape changes.
- Risk if left: an analyst reads the old value under a pending mark and
  types the change again.
- Passes when: browser rows that hold the response show the new value with
  the marker after an inspector `Update` on Hosts, Evidence and Timeline
  and after Clear contents; the saved value returns after a refusal; the
  cells of a paste and a fill keep their saved value while held; with the
  server's socket event delivered before the held answer and the next read
  held too, the cell never shows the saved value again. No golden is
  added: a pending cell of these writes is the grid's one pending state,
  which the capture `timeline-grid-cell-write-states` already holds.

**G-47. `Update` sits under the control, with the unsaved change (A7).
Visible. Needs unit OS-21. Rewritten 2026-12-27 against the adopted text;
built in §10.18.**

- Remediation: in `WorkbookInspectorDetails.tsx` the control's line holds
  the control, its Clear command where the field has one, and `Close
  editor`, in a compact row and in a narrative one. The component draws
  `Update` itself, once, in the head line of the
  unsaved change, beside its title, and only while a draft exists. The
  three inspectors stop passing an `Update` of their own, and the editor's
  `actions` slot goes. Enter and Ctrl/Cmd+Enter submit when `Update` is
  offered and do nothing without a draft.
- What the adopted text changed: the plan said that the line under the
  control belongs to the editor from the moment it attaches, so that no
  row moves when a draft first differs or when the editor closes with its
  draft. Design §12.7 as adopted with OS-21 says the opposite: the title,
  the accepted value and `Update` "appear below the control once the draft
  differs", and the rows below move then, once. The rows that move when an
  editor closes with its draft (32 px, what G-26 left) are not part of
  this gap and stay as recorded.
- Area: specification (Design §12.7), implementation, tests, goldens.
- Rationale: at the inspector's least width the control shares its line
  with two commands, and a value above about twelve characters wraps.
- Long-term benefit: the control's width no longer depends on how many
  commands the row holds, and one component owns the submit command of
  every inspector.
- Compatibility and migration: no `Update` is drawn before a draft
  differs. No text changes.
- Risk if left: values wrap inside the control at the least width.
- Passes when: a browser row finds no `Update` while the draft equals the
  saved value and sends no write on Enter then; once the draft differs,
  `Update` is below the control and the control, Clear and `Close editor`
  fill the control's line, at an inspector width of 420 px and at the 1440
  and 1920 px windows; a golden shows a compact row with its editor attached
  and its draft differing, which none does today.

**G-48. The status strip carries `Review recovery` (A8). Visible. Needs
unit OS-22.**

- Remediation: the strip's status for work that needs recovery carries the
  action. The `Recovery attention` section in
  `WorkbookActiveSurfaceFrame.tsx` is deleted, and its wrapper
  `WorkbookWorkAreaAttention` with it if the notice was its only content,
  which the gap reads first.
- Area: specification (Design §10.1), implementation, tests, goldens.
- Rationale: the notice repeats the strip's text one line above it.
- Long-term benefit: one place states what needs the analyst's attention.
  The notice's fractional height and the 41 px by which it moves the
  browsing strip go with it.
- Compatibility and migration: the notice and its selector name are
  removed. Tests that press its button press the strip's.
- Risk if left: two statements of one status, and a work area whose lower
  edge sits on a fraction of a pixel while the notice shows.
- Passes when: the status is drawn once; Tab reaches the action in the
  strip and it opens Recovery; the grid's lower edge is on a whole pixel
  and the browsing strip does not move when recovery work appears; the
  goldens that showed the notice are reviewed and refreshed.

#### Member names (WS-26)

**G-49. A member reference shows the member's name (A3, F-62). Visible.
Needs unit OS-24. Trace first.**

- Remediation: read Core's rules for these fields first, and how the
  reference editor (`stable-reference` in `WorkbookGridEditorControl.tsx`)
  and `GenericInspectorReferenceSummary.tsx` name a member today. Then the
  row read carries the member's display label beside the identifier,
  resolved by the server in the same read, also for a member who has left
  the incident. The field's read kind says that it is a member reference.
  The grid, the inspector and History show the label; identity, writes and
  filters keep the identifier. Whether a sort on the field orders by label
  is settled in the unit.
- Area: specification (Core), contracts (view schemas, the row read),
  server, client, tests, goldens.
- Rationale: the eleven fields of F-62 show an identifier where an analyst
  expects a person.
- Long-term benefit: a member reference is a declared kind of field, so a
  twelfth field gets the name without a line of its own.
- Compatibility and migration: the row read and the view schemas change,
  and the generated clients with them. No stored data changes and no
  migration is expected.
- Risk if left: analysts read identifiers as owners in ten views, and the
  `Owner` value makes one capture differ about once in 1,300 desktop runs.
- Passes when: a check over the view schemas fails when a field whose key
  ends in `_user_id` reads as text; browser rows show the name in the grid
  and the inspector for a writable field and a read-only one, and for a
  member who has left; the capture of the Decisions inspector needs no rule
  for `Owner`.
- 2026-12-27, from G-46 (§10.18): a pending inspector submission of a
  member reference shows the submitted identifier in its cell. The gap
  settles what that cell shows once a saved one shows a name.

#### Account and shell (WS-27)

**G-50. A pending authenticator setup can be reopened and says when it
ends (A12, F-31). Visible. Depends on G-41.**

- Remediation: the Security tab keeps the key of its begin request, in
  memory and for the page's life, for as long as its setup is pending;
  `accountSecurityModel.ts` makes a new key for every begin today. Pressing
  the command again then replays the request, and by REQ-01-525 the server
  returns the same enrollment and seed. When the state resource reports a
  pending setup and the tab holds no key, as on another device or after a
  reload, the tab says that a setup is pending and until when, from
  `pending_expires_at`, and offers no begin until then. The begin command
  is not drawn above the key while the tab holds a setup.
- Area: implementation, tests, goldens. Specification: none.
- Rationale: an analyst who closes the dialog before entering the code gets
  a conflict for up to ten minutes, with no word on when it ends.
- Long-term benefit: the tab shows each state the server can report and
  offers only what that state allows.
- Compatibility and migration: none on the wire. One new sentence, accepted
  with the strings of G-63.
- Risk if left: an analyst locked out of setup for ten minutes concludes
  that it is broken.
- Passes when: unit and browser rows show the same key after the dialog is
  closed and the command pressed again; the sentence with the time and no
  begin command for a pending state without a key; the command again after
  the time has passed. The Security tab gets a golden; it has none.
- Built, 2026-12-27 (§10.19). The controller, which lives as long as the
  page, holds the key; closing the dialog clears the shown setup and keeps
  the key. The tab's state names three cases, `none`, `held` and
  `elsewhere`, derived from the key, the state resource and the time.
  Added to the text above: a reopened setup sends the key alone, because
  the server reads no proofs for it, so the form asks for none; the key
  ends with a refused begin, a completed setup, the setup's own expiry, or
  a later read that reports no pending setup; and when the key and the code
  entry take the command's place, the section's title takes the focus the
  command held. The golden is the tab at rest,
  `account-settings-security`.

**G-51. Shell panels share one header and keep their own heights (F-33,
F-34, F-36). Visible.**

- Remediation: the two dialogs of `DeploymentUsersPanel.tsx` and the dialog
  of `IncidentCreationForm.tsx` use `PanelHeader`; the New incident
  dialog's close becomes the icon and keeps its accessible name.
  `PanelHeader`'s side inset becomes the body's, `--ct-spacing-md`. The
  incident summary's rows keep their own spacing whatever the height of
  the card beside it; F-36 measured the effect and did not read the rule,
  so the gap reads it first.
- Area: implementation, tests, goldens.
- Rationale: G-33 gave the drawer and one dialog a shared header and left
  three dialogs and a 1.6 px difference behind.
- Long-term benefit: one header part for every panel of the shell.
- Compatibility and migration: every capture that shows a panel header
  moves by 1.6 px in the header. No text changes.
- Risk if left: a title that sits off the content under it, and a card
  whose spacing depends on its neighbour.
- Passes when: a geometry check finds the title's left edge on the body
  content's left edge in the drawer and in a dialog; the summary's label
  spacing is equal with and without a review in the lifecycle card; the
  three dialogs draw `PanelHeader`.
- Built, 2026-12-27 (§10.19). The rule behind F-36: a card of the
  Controls grid is stretched to its row's height and, with no
  `align-content`, spread its own rows over the spare height. Every card
  of that panel now packs its rows at the start. `DeploymentUserActionDialog`
  draws the header and a padded body itself, so its two callers pass a
  context, a title and a close label and no style.

**G-52. A status says one true thing (F-47, F-49). Visible.**

- Remediation: the incident directory's model knows whether a search is
  active, so with a search that matches nothing the table's empty state is
  the only message. Reference packs draws the cancellation-requested
  sentence only until the operation ends.
- Area: implementation, tests, goldens.
- Rationale: each case shows two messages of which one is false.
- Long-term benefit: a model's status is derived from the state it
  describes and not from one test of it.
- Compatibility and migration: none. No new string.
- Risk if left: `No visible incidents yet.` under a search, and "may still
  finish" under `Canceled`.
- Passes when: unit rows for both models fail before and pass after; the
  captures `incident-create-recovery-zoom` and `reference-pack-canceled`
  show one message each.
- Extended, 2026-12-26 (F-72): with no incident and no search the
  directory also says it twice, in the table's empty state and in the
  status under it; and it states its count twice, in the `N loaded` badge
  and in the status. The status says nothing where the empty state is
  drawn, and the badge goes; the status keeps the count. The goldens of
  the directory move. Passes when, in addition: as the account with no
  incident one sentence is shown, and with incidents the count is shown
  once.
- Rewritten before the build, 2026-12-27: the status cannot say nothing.
  It is the directory's one live region, so an empty status would leave an
  empty result unannounced. The model words both empty results, without a
  search (`No incidents are visible for this session yet.`, which the
  empty state already said) and with one (`No visible incidents match this
  query.`, likewise); the empty state draws that sentence, and the status
  keeps it for assistive technology and is not drawn while the empty state
  shows it. The sentence `No visible incidents yet.` goes. Built in
  §10.19.

#### Network Analysis (WS-28)

**G-53. The analyst's own deletion is confirmed once (F-52). Visible.
Trace first.**

- Remediation: read how a removal event names its author. The general
  message of `useNetworkFlowCollaborationController` is for a change made
  elsewhere; a removal that this session requested is answered by the
  named notice alone.
- Area: implementation, tests.
- Rationale: the second message repeats, less exactly, what was just said.
- Long-term benefit: the collaboration message keeps one meaning, that
  someone else changed something.
- Compatibility and migration: none.
- Risk if left: ten seconds of confirmation for one deletion, the second
  half of it vague.
- Passes when: the delete row's status shows the named notice and then the
  count alone; a deletion by another client still shows the general
  message.
- Rewritten before the build, 2026-12-27, on the trace. A removal event
  carries a resource, a change kind and a reason code, and no author. The
  table controller already answers a removal made elsewhere with the same
  named notice when it lists the table, so the general sentence is a
  second statement in both cases, the analyst's own deletion and another
  client's. Only two paths have the general sentence alone: a list read
  that no longer holds a listed table, and a request answered "not found".
  The remediation becomes: a removal has one statement, the controller's
  notice, in every path that removes a listed table, and the hook's
  general sentence for a removal is deleted. A table the list never held
  is removed without a statement. One read that finds several listed
  tables gone says `2 tables were deleted.`, with the count; the
  maintainer accepted that sentence on 2026-12-27. The hook keeps
  `Network Analysis data changed.` for a change that is not a removal.
  Passes when: the delete row's status shows the named notice and then
  the count alone, with no second sentence; unit rows show the named
  notice for a removal by another client, by a list read and by a "not
  found" answer, and the count sentence for two.
- Built, 2026-12-27 (§10.20). The table controller states a removal in
  every path that takes a listed table away: the acknowledged delete, a
  removal event, a list read and a write the server refuses as not found.
  The hook's general sentence is deleted. The delete row reads
  `0 active tables` within 2 s of the notice's end.

**G-54. View switches are tabs that say `aria-selected` (F-43). Visible to
assistive technology.**

- Remediation: `Rows`, `Rejected` and `Graph`, and `Explore` and `Saved`,
  in `NetworkAnalysisWorkspace.tsx` become tablists with `aria-selected`
  and named panels, as the workbook's surface tabs are; Design's rules for
  a tablist's keys are read first. The layer's `Tab` no longer accepts
  `aria-pressed` and no longer paints it as selected, so the compiler keeps
  the tab family from serving as a toggle, which unit OS-5 forbids.
- Area: implementation, tests.
- Rationale: assistive technology announces a view switch as a pressed
  button.
- Long-term benefit: the tab family has one selected attribute per use,
  enforced by its type.
- Compatibility and migration: the announcement changes, and so do tests
  that read `aria-pressed`. No pixel changes.
- Risk if left: the layer keeps painting a misuse as correct.
- Passes when: an accessibility row asserts the roles and `aria-selected`;
  the layer's unit row shows no selected paint for a tab that carries
  `aria-pressed`; the type lint rejects a `Tab` with that attribute.
- Read before the build, 2026-12-27. Design's keyboard matrix binds one
  tablist, the footer's built-in tabs, to arrows that move and Enter or
  Space that selects. It binds no keys for these two tablists. The
  `Network Flow tables` tablist beside them selects as the arrows move,
  and the two new tablists do the same, so the surface has one behaviour;
  the three share one function for the target of a key. The view
  tablist's accessible name is `Network Analysis views`, accepted by the
  maintainer on 2026-12-27; the graph's tablist takes the name its hidden
  legend had, `Graph workspace mode`. A sixth `Tab` carried `aria-pressed`:
  the surface switch of the grid measurement page, a location button,
  which takes `aria-current`.
- Built, 2026-12-27 (§10.20). Two tablists, `Network Analysis views` and
  `Graph workspace mode`, each with a named panel and one tab stop. The
  layer's `Tab` takes neither `aria-pressed` nor `aria-checked`, by type and
  by paint, and its keys come from one function, `tabListKeyTarget`.

**G-55. The rejected-rows grid shows its headers whole (F-26). Visible.
Needs D-17.**

- Remediation: read the Network Flow NLSpec's clause on column widths and
  what else reads `contracts/network-flow/presentation.v3.json`. Then give
  the first two columns of its second grid schema default and least widths
  that hold their headers at the adopted type, as G-13 did for the rows
  view, and regenerate.
- Area: contracts (Network Flow presentation), tests, goldens.
- Rationale: `Source ro…` and `Source col…` at 100% zoom.
- Long-term benefit: the header check of G-13 covers both views.
- Compatibility and migration: a typed contract changes and its generated
  readers with it. No stored data changes.
- Risk if left: clipped headers on the view an analyst opens to find out
  why rows were rejected.
- Passes when: the header geometry check of G-13 runs on the rejected view
  and passes; the golden `network-flow-analysis-rejected-diagnostics` shows
  both headers whole.
- Built, 2026-12-27 (§10.20). `Source row` is 112 px by default and 96 px
  at least; `Source column` is 144 px and 120 px. The need measured before
  the change was 90 px and 115 px at 100%.

#### The control layer's remaining native parts (WS-29)

**G-56. Field groups and labels follow one rule across the client (F-27,
F-28). Visible. Reread 2026-12-27.**

- Remediation: the workbook's 49 native `fieldset` elements use the
  layer's `FieldGroup`. `labelBlockStyle` is deleted and form labels use
  `FieldLabel`; Design's type for a form label is read first, and the layer
  follows it if it differs. The 145 native `label` elements are sorted
  during the conversion into field labels and the wrappers of checkboxes
  and radios. The native-element lint rule then restricts `fieldset` as it
  restricts `button`.
- Area: implementation, tests, goldens, documentation.
- Rationale: G-17 converted the 26 field sets of three areas and left 49 in
  the workbook, and it left two label rules on one form.
- Long-term benefit: a rule can be enforced once no exception is left.
- Compatibility and migration: administration labels change from 0.82rem
  at weight 700 to the layer's label. Workbook field sets lose their own
  frame resets. No text changes.
- Risk if left: a chooser's label that is smaller than its neighbours', and
  a lint rule that cannot be switched on.
- Passes when: no production file holds a native `fieldset`; the lint rule
  is on and fails on a seeded one; `labelBlockStyle` is gone; the differing
  goldens are reviewed and refreshed once.
- Reread, 2026-12-27, at `main@514e6a161` (§10.23). The figures hold: 49
  native `fieldset` elements in 39 workbook files, 144 native `label`
  elements outside the layer (workbook 79, shell 46, Report builder 12,
  Network Analysis 7), and `labelBlockStyle` with 33 uses in seven files
  and two definitions. By the scan, 116 labels name a field and 28 wrap a
  checkbox or a radio; none was read by eye. The read adds three things.
  - Design names no type for a form label. Its table of type roles (§6)
    has no row for one, and the layer's label and legend take
    `compact-metadata` in `ink-muted`. They keep that, and unit OS-33
    states it before `labelBlockStyle` is deleted.
  - 16 of the 49 field sets carry the native `disabled`, three of them
    from an expression that is true while the form's own request runs
    (F-89). This gap converts them with the attribute passed through, as
    the 26 of G-17 were. What a group's unavailable state does to a
    control that holds focus is the last step of G-72, with D-30.
  - The rule that then restricts `fieldset` is Biome's
    `noRestrictedElements` in `biome.json`. The harness specification
    states no rule content for the frontend lints (§9.16), so the element
    joins by configuration.
  - **Unit drafted, 2026-12-27.** OS-33 (§10.11) has two forms. In form A a
    label and a legend take the compact role whole, so the layer's rule gains
    the role's family and letter spacing and the face changes on the labels
    and legends already on the layer as well. In form B they take the metadata
    role, and the weight changes instead. Neither form is what the layer draws
    now (F-93). The gap's first step, in the session worktree, captures the
    same form under each before the unit is adopted.
  - **Adopted, 2026-12-28.** Form A, on the maintainer's "Adopt form A",
    after both forms were rendered. The layer's rule takes the role whole.
  - **Built, 2026-12-28** (§10.27), in the session worktree, and
    committed with part B on `ws29-part-a`. The four criteria are met. 29 labels are `FieldLabel`; 86,
    which hold their field, wrap their text in the new `FieldLabelText`.
    Seven legends typed as a section heading are headings that name their
    group. Six groups that drew a boundary are bounded. 184 goldens were
    refreshed once.

**G-57. Menus, conflict marks and disclosures are layer parts (F-44, F-55,
F-90). Structure, visible. Reread and rewritten 2026-12-27: its third part
is traced first and needs D-29.**

- Remediation: the layer gets a menu surface that owns the paint, the room
  (`shared/menuRoom.ts`) and a block-size limit with scrolling; the five
  `role="menu"` sites of §10.1 use it. The two conflict marks in
  `useTimelineScalarRenderers.tsx` become the layer's picture part with its
  marker kind, and the last two suppressions of the native-element rule
  go. The 38 `summary` elements are sorted, and those that do not use
  `DisclosureSummary` convert; the earlier effort named four as off the
  layer.
- Area: implementation, tests, goldens.
- Rationale: three menus keep their own surface, and whether one can be
  taller than its room was never rendered.
- Long-term benefit: a menu, a mark or a disclosure added later has a part
  to use, and the native-element rule has no exception.
- Compatibility and migration: a menu whose surface differed changes paint.
  No text changes.
- Risk if left: a menu that runs off the window on a small one.
- Passes when: no production file outside the layer's part sets
  `role="menu"`; no suppression of the native-element rule remains; a
  browser check in a short window scrolls inside a menu; the open
  `More views` menu has a golden, which it lacks today.
- Reread and rewritten, 2026-12-27, at `main@514e6a161` (§10.23). The gap
  has three parts, and the third is far larger than it was written.
  - Menus. `role="menu"` stands on six elements in five files: the account
    menu has a submenu, which the count of five left out. The Report
    builder's `MenuButton.tsx` has seven users and paints its surface and
    items from classes of `openDeckStyles.tsx`; its items are already the
    layer's `MenuItem`. Only `SystemViewSwitcher.tsx` limits its block
    size, and `shared/menuRoom.ts` serves it and the account menu. Design
    gives a menu's surface its paint (§12.2) and its anchoring and close
    (§12.6), and has no sentence on a menu taller than its room. The
    remediation stands. Unit OS-34 states the room rule that `menuRoom.ts`
    follows since G-25, before the part takes it to the other three menus.
  - Conflict marks. Unchanged: two suppressions, at lines 187 and 308 of
    `useTimelineScalarRenderers.tsx`, and the layer's picture part has the
    `marker` kind.
  - Disclosures (F-90). 37 native `summary` elements stand outside the
    layer in 31 files: workbook 27, Network Analysis 5, shell 4, imports
    1. 34 carry neither a style nor a class and show the browser's
    default; three paint themselves. `DisclosureSummary` has three uses in
    two files. "The earlier effort named four as off the layer" was wrong:
    none of the 37 is on it. Converting them changes how 34 disclosures
    look, in the inspector, the recovery panels and the query controls of
    Network Analysis. So this part is traced first and needs D-29: each of
    the 37 is read against what Design says of its place (§12.7 for an
    inspector section, §9.4 for the auto-resolution disclosure, §8.3 for a
    compact disclosure of the view bar), and the sort is put to the
    maintainer with the paint each kind takes before a site converts.
    Design has no component family for a disclosure, so unit OS-35 states
    what the decision settles.
  - Passes when, as rewritten: no production file outside the layer's
    part sets `role="menu"`; no suppression of the native-element rule
    remains; a browser check in a short window scrolls inside each menu
    that can outgrow its room; the open `More views` menu has a golden;
    with D-29, no production file outside the layer holds a native
    `summary`, and the lint rule restricts it.
  - **Sorted and drafted, 2026-12-27.** D-29 is accepted. The sort is §10.24:
    35 of the 37 open their region in place and are quiet, and two stand in a
    bar that holds secondary commands and are secondary. Unit OS-35 (§10.11)
    states that, and that the part keeps the browser's marker; the three on
    the part today then lose their own handling of it. Unit OS-34 states the
    room rule of the menus. The Return control's options are a menu drawn as a
    disclosure (F-92), recorded and not planned.
  - **Adopted, 2026-12-27.** Units OS-34 and OS-35 are in Design (§12.6 and
    §12.1; criteria `D-AC-114` and `D-AC-115`). The menu part and the
    conversion of the disclosures wait for no unit.
  - **Built, 2026-12-28 (§10.26)**, in the session worktree, not committed,
    but for the two conflict marks. They keep their suppressions until the
    held `chip.conflict` part of unit OS-17 is settled, so "no suppression
    of the native-element rule remains" is not met. The Return control's
    options keep their own glyph (F-92). The `Surfaces` menu gets no
    scrolling check: in a supported window it cannot outgrow its room.

**G-58. One model for the earlier cursors of a paged read (F-25).
Structure. Needs D-18. Trace first.**

- Remediation: trace the eight owners of F-25 and saved-view discovery. The
  gap is built only if one model holds every owner's admission and failure
  rules and the bounds of Core 03 REQ-03-022A and REQ-03-310 without an
  option per owner. If it does not, the trace's result goes to §10.7 and
  the gap closes unbuilt.
- Area: implementation, tests.
- Rationale: eight lists of one thing. §9.7 left them because no trace
  existed; the answer A14 takes them.
- Long-term benefit: a ninth paged read does not write a ninth list.
- Compatibility and migration: none intended.
- Risk if left: a fix to one owner's cursor handling is not made in the
  other seven.
- Passes when: the trace is recorded; if built, each owner's unit rows pass
  unchanged and no owner keeps a cursor list of its own.
- Closed unbuilt, 2026-12-26: the trace of the baseline (§10.12) found
  that one model cannot hold the nine owners without an option per owner.
  By D-18 the gap is not built; its result is in §10.7, and its two side
  findings are F-66 and F-67.

**G-59. Dead state and hand-made duplicates (F-48, F-58). Removal. Traced
in WS-20. Reread 2026-12-27.**

- Remediation, as the traces of the baseline set it (§10.12):
  - Delete `failedRead` from the snapshot of
    `WorkbookCandidateDiscovery.ts`. It is declared at line 33, written at
    lines 66, 136, 220 and 254, and read nowhere.
  - Reference packs' three counts use the count function of G-30
    (`ReferencePackAdminPanel.tsx`, lines 399, 400 and 418), and the
    sentence at line 418 makes its verb agree. Two browser tests hold the
    wrong plural and change first: `reference-packs.visual.spec.ts:47`
    asserts "1 selected keys are not in the rows shown:", and
    `reference-pack.spec.ts:304` matches the plural.
  - The `inspector` member of `TimelineScalarEditorSurface` stays: the
    inspector's collection inputs (hosts, identities, tags) pass it. The
    scalar branches that test for it are dead and go:
    `timelineKeyboardIntentModel.ts:97`,
    `useTimelineKeyboardController.ts:327`,
    `useTimelineInteractionComposition.ts:144` and, by inference only,
    `useTimelineMutationCommands.ts:716`. So do the conjuncts that are
    always true at line 289 of the controller and lines 119, 139 and 148
    of the intent model, and the tests that exercise only these. Each
    branch is confirmed dead at the build.
  - With D-21 accepted on 2026-12-26, the owner's `stale` input of a cell
    goes: the member of `GridSemanticStateInput` in
    `packages/grid-adapter/src/core.ts` and the owner's half of the read in
    `semanticState.ts`. The adapter's own marking of a cell whose open
    editor was refused as `stale_target` stays, with its marker and its
    class. Two adapter comments that speak of a stale row are corrected.
- Area: implementation, tests.
- Rationale: the dead-code gate does not see an unread property or a
  branch behind a value that is never passed.
- Long-term benefit: the code that remains is code a path reaches.
- Compatibility and migration: Reference packs reads `1 pack key selected`,
  `1 pack key shown` and `1 selected key is not in the rows shown:`. A
  golden that shows one of these sentences changes with it. Nothing else
  is visible.
- Risk if left: branches that a reader maintains and no analyst reaches.
- Passes when: the type lint and the dead-code gate pass; the three counts
  read correctly at one and at two, in the two browser tests corrected
  first; the removed branches' tests are gone with them.
- Order, 2026-12-26: G-68 comes before the removal of the scalar branches,
  because its reproduction decides whether a path still writes there.
- 2026-12-27, G-68 built (§10.18): the path its reproduction found was a
  joined unit's context, which gave every field of the unit the surface of
  the last submission. The context no longer stores a surface. The
  branches are still confirmed dead at the build, one by one.
- Reread, 2026-12-27, at `main@514e6a161` (§10.23). Every site stands.
  Three line numbers moved: `useTimelineMutationCommands.ts:706`,
  `reference-packs.visual.spec.ts:45` and `reference-pack.spec.ts:302`.
  G-68 is built, so the order is met. Lines 137 to 139 of
  `timelineKeyboardIntentModel.ts` are also what G-44 changes once unit
  OS-20 is adopted; whichever is built second reads them again. With
  D-31, F-83 and F-86 join this gap.
- Built, 2026-12-28 (§10.25), in the session worktree, in part A's commit,
  with F-83 and F-86. One named site stays:
  `useTimelineMutationCommands.ts:706` stands in the collection save, which
  the inspector surface reaches, and is finding F-95. The type lint named
  one more unread thing, the `destination` parameter of the discovery
  service's `fail`, and it went with `failedRead`. Ten goldens show a
  Reference packs count, not one. The scalar key model holds more
  unreached code than the gap names; that is finding F-94 and is not
  removed.

#### Server and data (WS-30)

**G-60. A member's missing object is a server fault, and `PUT` only updates
(F-39). Needs D-15 and unit OS-26.**

- Remediation: both preference reads answer a missing object, after the
  membership check has passed, as an internal error and not as
  `incident_not_found`. Both `PUT` operations lose the path that creates
  the object, and Core 01 loses the two clauses "create it if it does not
  yet exist".
- Area: specification (Core 01), server, contracts if a status list
  changes, tests.
- Rationale: since §9.25 no member and no incident can lack its object, so
  a missing one is a broken invariant, and the create path is unreachable.
- Long-term benefit: the client does not recheck access for a server
  fault, and the server holds no path that nothing can reach.
- Compatibility and migration: a client that relied on `PUT` to create the
  object has none to rely on; the web client does not. No stored data
  changes.
- Risk if left: a fault reported as a client error.
- Passes when: server tests remove the row and find the internal error on
  both reads and both writes; the OpenAPI checks and
  `make lint CHECK=backend-boundary` pass.

**G-61. Test fixtures create a membership the way the product does (F-37).
Tests only. The guard needs D-20.**

- Remediation: `storetest.SeedIncidentMembershipSQL`,
  `networkflowsupport/authorization.go` and the six tests of F-37 create
  memberships through the composed fixture, which writes both rows. With
  D-20 the backend-boundary rule that keeps test SQL off the collaboration
  tables also covers the membership tables, after its owning clause in the
  harness specification is read.
- Area: tests, and tools with D-20.
- Rationale: those tests run on a state the product can no longer produce.
- Long-term benefit: a test cannot pass on data that breaks REQ-01-150.
- Compatibility and migration: none.
- Risk if left: a test that passes only because its member has no object.
- Passes when: no test file outside the fixture inserts into
  `incident_memberships`; with D-20 the lint fails on a seeded insert; the
  owner slices of the converted tests pass.

**G-62. A backup is bound to the migration version (F-38). Needs D-16, and
unit OS-27 if the Recovery NLSpec must say it. Trace first.**

- Remediation: read the Recovery NLSpec and how a restore decides that a
  backup fits. A backup then records the migration version, and a restore
  refuses a backup of another version with a stated reason.
- Area: specification (Recovery), server, tests.
- Rationale: Recovery binds a backup to the table catalog. A migration that
  changes data and no table, as migration 60 does, passes that check and
  restores a state that breaks an invariant.
- Long-term benefit: every later data-only migration is covered without a
  thought.
- Compatibility and migration: a backup taken before this change cannot be
  restored after it. By the maintainer's decision of 2026-12-06 that is
  accepted, and no backup exists today.
- Risk if left: a restore that brings back members whose reads fail.
- Passes when: a Recovery test restores a backup marked with another
  version and gets the refusal; a backup of the current version restores.

#### Wording (WS-31)

**G-63. One vocabulary for the whole client (A11, F-46, F-50, F-53, F-56,
F-57). Visible. The strings are accepted before they are applied, as D-7
required.**

- Remediation: a proposal first, in the form of §9.27. It covers the
  strings of `workbook`, `services`, `imports` and `collaboration` that
  the word lists match (303, 4 and 4 by the earlier scan; the workbook's
  own noun for an indicator's observation is sorted out first); the 42
  that say `confirmed`; `uncertain` and `unknown` for one state; the
  version counter in `Saved, version N.`; the two sentences for one state
  in the patch recovery notice, which become one line per state; the
  system words and the two spellings of "cancelled" of F-50; the three
  places of F-53; and three sentences the workbook effort left:
  `Saved; refresh required`, `Read failed. Retry or refresh.` and
  `Query changes are unapplied.` On acceptance the parser script applies
  them, and the interface-text rule covers every area of the client.
- Area: implementation, tests, goldens, documentation.
- Rationale: the shell says `Send again` where the workbook says `Replay`.
- Long-term benefit: one rule and one lint for interface text.
- Compatibility and migration: visible text and accessible names change;
  tests that read them change with the script.
- Risk if left: two vocabularies in one window.
- Passes when: the accepted table is applied; the rule runs over all of
  `apps/web/src` and finds nothing; the differing goldens are reviewed and
  refreshed once.

#### Goldens and the review tool (WS-32)

**G-64. Named goldens can be replaced after review (A15, F-60, F-61).
Needs unit OS-23.**

- Remediation: read TH-HARNESS-REQ-056, TH-HARNESS-REQ-255 and the contract
  of `browser-e2e-visual-update` first. The update then accepts the names
  of captures to replace although they pass, through the same reviewed
  candidate path; with no names it behaves as today. The names come from a
  strict comparison, which is a scratch probe today (§9.32); the unit says
  whether the harness provides that comparison as a report. The stale
  goldens are then replaced once: 31 on 2026-12-26, counted again at that
  time, since this iteration's gaps refresh some of them.
- Area: specification (harness), tools, tests, goldens.
- Rationale: a golden that differs from the product within the tolerance
  passes, and so would a return to the old paint.
- Long-term benefit: a stale golden can be corrected by a reviewed step and
  not only by waiting for a change that fails it.
- Compatibility and migration: the update command gains an input, so its
  contract changes; whether that is a new schema version is read from the
  harness rules.
- Risk if left: 31 captures that do not guard what they show.
- Passes when: harness rows show that a named passing capture is replaced
  and no other, and that nothing passing is replaced without names; a
  strict comparison after the replacement finds no capture that differs in
  a region.

**G-65. A review reports only the product's errors (F-41). Needs D-19 and
unit OS-28. Trace first.**

- Remediation: read why the review's browser context blocks service
  workers. The recommendation of D-19 is one context definition for
  ordinary rows and the review, so that the review stops setting an option
  the rows do not set and the driver's script no longer throws in the
  diagram frame.
- Area: specification (harness), tools, tests.
- Rationale: every review of a page with the diagram frame lists an error
  that the tool causes.
- Long-term benefit: a review's console is empty unless the product logged
  something.
- Compatibility and migration: none in the product.
- Risk if left: a real error and the tool's own look alike at a glance.
- Passes when: a seeded review of a Report builder page lists no page
  error; the tool's contract rows pass.

#### Specification (WS-21)

**G-66. The rules of the units have criteria (A16, F-64). Needs D-14 and
unit OS-25.**

- Remediation: Design §18 gains a criterion for each of the eight rules of
  §9.33 and for each rule this iteration adopts, in the form of the
  section's table.
- Area: specification.
- Rationale: §18 makes a rendered design-conformance claim depend on its
  criteria.
- Long-term benefit: a claim of conformance covers the rules the checks
  already prove.
- Compatibility and migration: none.
- Risk if left: adopted rules that no claim has to answer for.
- Passes when: the unit is adopted with its Appendix J record and
  `make lint-markdown` passes.
- Status, 2026-12-26: done for the eight rules of §9.33 and for the units
  adopted that day (fourteen rows). Three rows wait with what they name:
  `D-AC-100`, `D-AC-102` and `D-AC-104` (§10.11).

#### Added from the baseline (2026-12-26)

Six gaps from the findings F-66 to F-73, on the maintainer's "Add the
findings". G-68 belongs to WS-25, G-69 to G-71 to WS-27, and G-67 and
G-72 to WS-29. F-66 joins G-41 and F-72 joins G-52.

**G-67. A candidate list's history changes when a page is accepted (F-67).
Structure. Defect by reading. Reread 2026-12-27.**

- Remediation: start with unit rows for `useTimelineCandidates.ts`, which
  has none: a failed `Next`, a failed `Previous`, and `Previous` pressed
  again after each. Then keep the list of earlier cursors with the accepted
  page: a read carries the list it would leave, and the list is replaced
  when the page is accepted and untouched when the read fails or is
  superseded. The page number is derived from the accepted list. Whether
  the list needs a bound is read from the clause that owns supersession
  candidates before one is added.
- Area: implementation, tests.
- Rationale: G-58 closed without a shared model, so each owner keeps its
  list. This is the only owner that changes it before the read.
- Long-term benefit: the list and the rows shown cannot disagree.
- Compatibility and migration: none. No text changes.
- Risk if left: in the supersession editor a page is skipped after a
  failed `Previous`, and the position names a page that is not shown.
- Passes when: the unit rows fail before the change and pass after it.
- Reread, 2026-12-27, at `main@514e6a161` (§10.23). Unchanged.
  `useTimelineCandidates.ts` (115 lines, last changed in `dbc05f8d8`)
  pushes to its list at line 106 and pops from it at line 112, both before
  the read. It has no test file and one user,
  `TimelineSupersessionEditor.tsx`. The gap depends on nothing and is the
  first step of part A.
- Built, 2026-12-28 (§10.25), in the session worktree, in part A's commit.
  A read carries the cursors of the pages before it; the page keeps the
  read that is shown and the read that was asked. The three unit titles
  failed on the starting hook and pass on the changed one. The owning
  clause states no bound, so none is added.

**G-68. A joined write keeps each field's own place (F-68). Structure.
Built 2026-12-27.**

- Remediation as built: the reproduction showed the defect. A grid edit of
  a scalar field was queued, an inspector save of tags for the same record
  joined its unit, and the scalar field's conflict was registered at the
  Inspector's tag input. The unit's context no longer records a surface, a
  focus field and a focus key. `planTimelineConflictPlace`
  (`timelineMutationDriverPlans.ts`) derives a conflict's place from the
  draft the unit captured for the conflict's own field.
- Area: implementation, tests.
- Rationale: one surface for a unit is wrong as soon as two submissions
  join.
- Long-term benefit: G-59 can remove the dead scalar branches of the
  inspector surface without leaving a path that still writes there.
- Compatibility and migration: none.
- Risk if left: a conflicting draft that no editor shows.
- Passes when: the unit row
  `web.workbook.regression.timeline_joined_write_conflict_place` fails
  before the change and passes after it (§10.18). This gap comes before
  G-59's removal of the branches.

**G-69. A failed job says why (F-69). Visible.**

- Remediation: read first what a client may show of a failed job: Core 01's
  rule that `error_summary` is "compact and generic", Core 03 REQ-03-287b,
  the Reporting NLSpec's failure codes, and the Network Flow NLSpec for the
  mapping job. Design §16.5 is a proposed companion and is read as such.
  Then one function in `apps/web/src/services` words a failed common job
  from its `error_summary`, and says from `retryable` whether sending again
  can help, for a panel that has no sentences of its own. Whether the
  server's `message` may be shown as it is, or the client words each
  code, is settled by that read. The Report
  builder keeps its own sentences, which its NLSpec owns.
  `ReportingPanel.tsx` shows that reason with the failed state.
  `NetworkFlowMappingPanel.tsx` shows it in place of `Job outcome:` and a
  code. The step count, the two commands and the identifiers stay. The new
  sentences are accepted before they are applied, with the strings of
  G-63.
- Area: implementation, tests, strings.
- Rationale: the job carries its reason, and two panels drop it.
- Long-term benefit: a panel added for another job family words its
  failure with the same function.
- Compatibility and migration: a failed job shows one more sentence. No
  request changes.
- Risk if left: an analyst whose report fails is told only that it failed.
- Passes when: unit rows show the reason for a failed job of each family
  and none for a succeeded one. A browser row that fails a report job
  reads the reason; none exists today, so the gap first finds how the
  harness can fail a report job, or records that it cannot.
- Rewritten before the build, 2026-12-27, on the maintainer's answer "The
  job's message": the function words no code. It shows the summary's own
  `message`, which Core 01 keeps "compact and generic" and each owner
  writes for this purpose, through the filter the client already applies
  to every server message (`safePublicText`), and a sentence from
  `retryable`. A summary with no usable message reads `The job gave no
  reason.` The three sentences were accepted on 2026-12-27. A third site is
  added: the Import panel printed the bare code after its failure sentence
  and now prints the reason. The reason joins the job's one status
  statement in Reporting, so a failed job is announced once. Built in
  §10.19; the wording of two server messages is finding F-84.

**G-70. A member is edited where the member is (F-70). Visible. D-22
accepted.**

- Remediation, as D-22 accepted it: the role form and the removal review open in the
  member's own card, in place of its two commands. `Add existing account`
  keeps its form at the head of the list and becomes a secondary command,
  so an open form's commit is the panel's only primary. `Save role` is
  unavailable until the chosen role differs from the saved one, and says
  so. When an operation ends confirmed and the member list and access have
  refreshed, its card goes: the confirmation is a transient one under
  Design §10.7 in the panel's status, and focus returns to the member's
  `Change role`, or to the list when the member is gone. A confirmed
  change whose refresh failed keeps its card, which carries the retry. The
  pending, uncertain, conflicted and rejected states keep their card and
  their commands as they are, because they carry recovery.
- Area: implementation, tests, goldens.
- Rationale: Design has no contract for this panel. The form at the head
  of the list is tied to its member by a title alone.
- Long-term benefit: the panel follows the rules the other forms of the
  shell already follow: one primary, a timed confirmation, a focus return.
- Compatibility and migration: no request changes, except that a save with
  the saved role is no longer sent. The membership goldens move. The
  sentence of F-70 (f) is left to G-63.
- Risk if left: a keyboard user starts again from the panel's head after
  each change.
- Passes when: browser rows find the form in the member's card, `Save role`
  unavailable with the saved role, the confirmation shown and gone after
  five seconds, and focus on the member's `Change role`; each fails before
  the change. The panel's recovery rows pass unchanged. The goldens are
  reviewed and refreshed once.
- Built, 2026-12-27 (§10.19). Three things came out differently from the
  text above. Focus returns to the command that opened the form, which is
  `Remove incident access` when a removal review is cancelled; after a
  confirmed removal the list takes it, because the member is leaving. A
  form for a member that the page shown does not list keeps the head
  position, with its `Saved role` line; in the member's card that line is
  not drawn, since the card states the role. And the panel alone places
  focus when a form closes: the draft's departure dialog no longer names a
  fallback, which sent focus to the heading before the panel could return
  it. The sentence for `Save role` was accepted on 2026-12-27.

**G-71. A command that writes is unavailable where editing is withheld,
and says why (F-71). Visible. Unit OS-29 adopted.**

- Remediation: in Controls, `Import workbook` says which role its action
  needs, as the other five panels do, and `Summary and preferences`
  withholds `Reason` together with its three commands. With D-23, the view
  bar's `Clear contents` takes the availability of `Add row`: unavailable
  while the surface's editing is withheld, with the reason the surface
  already states. `Delete` in the grid keeps its local explanation, which
  Design §8.6 gives it. The sentence for Import is accepted before it is
  applied.
- Area: specification (unit OS-29, Design §8.4, adopted 2026-12-26),
  implementation, tests.
- Rationale: one bar offers a viewer two writing commands and disables
  only one of them.
- Long-term benefit: a command's availability follows one fact, whether
  the surface can be written.
- Compatibility and migration: a viewer no longer gets the alert from the
  button. Nothing changes for a member who can write.
- Risk if left: a command that can only refuse, and a disabled form with
  no reason.
- Passes when: a browser row as the viewer finds `Clear contents`
  unavailable with its reason, the Import panel's sentence, and `Reason`
  not editable; as the editor the same row finds all three as today.
- Rewritten before the build, 2026-12-27: `Reason` was already read-only
  for a member who is not an admin, which is Design's
  `text_input.read_only`; the walk read its paint, which is the field
  part's (G-72). This gap ties the field's description to the sentence the
  panel already states. `Clear contents` takes its reason from the grid's
  declared state, as unit OS-29 says, not from the surface. The Import
  sentence was accepted on 2026-12-27; it is drawn for a role that cannot
  import and not for a closed incident, which states its own. Built in
  §10.19.

**G-72. A text field and a select are layer parts (F-65, F-73, F-91).
Structure, visible. Unit OS-30 adopted. Reread and rewritten 2026-12-27;
needs D-28.**

- Remediation, as D-24 accepted it: the control layer gets a field part for the text
  input, the textarea and the select, painted from the `text_input` rows
  of Design §12.2: rest, focused, invalid, read-only, dirty and disabled.
  The production sites convert with the TypeScript parser. By a text
  search they are 56 selects, 26 textareas and 98 inputs, of which 35 are
  checkboxes, radios or file choosers and stay as they are; the workbook
  holds 40, 19 and 40 of them. Their local style objects go. The
  native-element lint rule then restricts `select` and `textarea` as it
  restricts `button`. That rule names elements and cannot tell a text
  `input` from a checkbox, a radio or a file chooser; how a text `input`
  is restricted is settled in the gap, from the rule's clause in the
  harness specification. Read on 2026-12-26: Design §12.1 named the family
  "Text input/editor" and no sentence placed a select or a multiline
  field in it; unit OS-30, adopted that day, says it. Two kinds of editor
  are not sites,
  because Design gives their box to what they edit: a grid-mode cell
  editor (§3.9) and an editor on the slide canvas (§13.2). How many of the
  counted fields are of those two kinds is settled at the conversion, and
  the lint rule takes no list of exceptions either way.
- Area: implementation (the control layer and every area), tests, goldens,
  lint configuration; specification with OS-30, adopted 2026-12-26.
- Rationale: buttons, tabs, menus, groups and labels are layer parts.
  Fields are the last family that every form paints by hand, which is how
  one select kept the browser's border and two disabled fields kept the
  old ink. F-65's third site, an empty-state line of the workbook's
  record history, is no field; it takes the subtle ink in this gap, since
  nothing else plans it.
- Long-term benefit: Design's field states have one implementation, and a
  change to a row of §12.2 reaches every field.
- Compatibility and migration: a field that differs from Design's rows
  today changes its paint, and the goldens that show a form move. No
  behaviour changes. It comes after G-56, which converts the same forms'
  groups and labels, so that each form's goldens are reviewed once.
- Risk if left: each new form picks its own field paint. F-65 and F-73 are
  two cases already found.
- Passes when: no production file outside the part holds a native
  `select`, `textarea` or text `input`; the lint rule fails on a seeded
  `select`; the layer's unit row covers the six states; the contrast check
  passes on a disabled field; the goldens are reviewed and refreshed once.
- Reread and rewritten, 2026-12-27, at `main@514e6a161` (§10.23). One
  count was wrong, and the family has a member the remediation did not
  know.
  - Count. By a scan that reads each opening tag: 56 `select` in 38 files,
    25 `textarea` in 23 and 98 `input` in 55. Of the inputs 18 are
    checkboxes, 5 radios and 4 file inputs, and one is Network Analysis's
    wrapper for a choice: 28, not 35. So 151 native fields stand outside
    the layer: workbook 86, shell 44, Report builder 18, Network Analysis
    3. The three of Network Analysis are a textarea and that area's own
    wrappers, `NetworkFlowTextInput` (8 uses) and `NetworkFlowSelect` (12
    uses). The wrappers go, and their uses take the part.
  - Paint today. 51 fields take a constant named `inputStyle`, which ten
    files define; 41 one of fourteen other named objects; 18 an inline
    object; 16 a Report builder class; 5 a class of Network Analysis or
    one by expression; 7 whatever their caller spreads onto them. Thirteen
    carry neither a style nor a class. Whether an ancestor's rule paints
    those thirteen is not read.
  - States the part holds, counted on the same tags: 46 fields set
    `aria-invalid`, 20 `readOnly`, 15 a placeholder, and 28 a `disabled`
    expression, 10 of them one that is true while a request runs. One
    select is a listbox, one input has a `datalist` and one is a combobox.
    `text_input.disabled` is a `disabled` row, so the paragraph of unit
    OS-31 holds for it: a field that becomes unavailable while it holds
    keyboard focus stays focusable. The part takes the layer's hold, as a
    command does since G-41.
  - The two editors that are not instances. `TimelineScalarEditor.tsx:287`
    is a grid-mode editor only. Five controls are a grid editor or an
    inspector field by a parameter: lines 156, 211, 300 and 348 of
    `GenericMutationControl.tsx`, and `TimelineCollectionCell.tsx:636`.
    On the slide canvas: lines 1185 and 1325 of `SlideEditor.tsx`,
    `DrawingOverlay.tsx:448` and `ImagePartsOverlay.tsx:452`; the speaker
    notes at `SlideEditor.tsx:1639` are read against §13.2 at the build.
    The lint rule takes no exception, so these stay native elements only
    inside the part. The part has two boxes: the field's, painted from the
    `text_input` rows, and the content's, which paints nothing and leaves
    the box to what is edited. A control of both kinds passes the box its
    parameter names.
  - A third kind (F-91). Since `cd4625356` the drawer's Mermaid text field
    is a CodeMirror view, and Design §13.2, adopted in `afffefe8c`, makes
    it "a multiline instance of the Text input/editor family of §12.1". It
    is no native element, so the part cannot be its element, and it paints
    its frame in `blockDrawerStyles.ts`. The layer therefore gives the
    field's rules as attributes a host can carry, as it gives a command's
    to a `summary`, and that host takes them. The file is the Report
    builder authoring thread's, and the step is agreed with that thread
    before it is built. That thread's WS-10, not started, replaces the
    canvas text box at `SlideEditor.tsx:1325` with a ProseMirror editor,
    which stays an editor on the canvas.
  - The lint rule, read on 2026-12-27. It is Biome's
    `noRestrictedElements` in `biome.json`, and the harness specification
    states no rule content for the frontend lints (§9.16). `select` and
    `textarea` join it by name. A text `input` cannot, and D-28 settles
    how. As recommended there, the layer also gets a part for a checkbox
    and a radio and takes the file input, and the rule restricts `input`
    whole; 23 choices, Network Analysis's choice wrapper with its 7 uses,
    and the three file inputs outside `FileSubmission.tsx` then convert
    with the fields.
  - Order. The part first; then the workbook, the shell, Network Analysis
    and the Report builder. The last two each begin with a new read of the
    tracker and the tree of the thread that works there. With D-30 the
    last step gives a group its unavailable state through the layer
    (F-89), and with D-31 the cases of F-78 are checked after it.
  - Passes when, as rewritten: no production file outside the layer holds
    a native `select`, a native `textarea` or, with D-28, a native
    `input`; Network Analysis's field wrappers and the Report builder's
    three field classes are gone; the lint rule fails on a seeded `select`
    and a seeded `input`; the layer's unit row covers the six states, the
    hold and both boxes; the contrast check passes on a disabled field;
    the Mermaid field takes its frame from the layer's rules; the goldens
    are reviewed and refreshed once.
  - **From G-56, 2026-12-28** (§10.27). 26 native labels that hold their
    field still carry an ink or a size of their own, which now reaches
    only the field or the message inside them: `stackedLabelStyle` on 15,
    the sign-in's `.cartulary-auth-field` on four, `panelLabelStyle` on
    two, and five more. They go when the fields take the layer's type.

### 10.4 Decisions for the maintainer

The answers A1 to A16 are given (§9.33) and are not asked again. These are
new. A decision that changes a specification is drafted as a unit first and
is adopted only on approval of that unit.

**Accepted, 2026-12-26.** The maintainer accepted D-14 to D-20 as
recommended ("Yes accept the seven new decisions as recommended"). No gap
waits on a decision now; the gaps that need a unit still wait for that
unit's approval.

**Accepted, 2026-12-26.** D-21 comes from the trace of G-59 in the baseline
(§10.12), and D-22 to D-24 from adding that baseline's findings to the
plan. The maintainer accepted all four as recommended ("Accept all four").
D-21 needs no unit: the adapter still marks a cell whose open editor was
refused as a stale target, so Design's sentence on grid patterns keeps a
stale cell to speak of. D-22 needs none now. D-23 and D-24 have the units
OS-29 and OS-30 of §10.11, adopted and applied the same day on the
maintainer's "Adopt both"; G-71 and G-72 wait for no unit.

**Accepted, 2026-12-26.** D-25 comes from the trace G-41 begins with
(§10.14). The maintainer accepted it as recommended by adopting its unit
("Adopt OS-31"); parts 2 and 3 of G-41 wait for no decision.

**Accepted, 2026-12-26.** D-26 comes from the reading G-42 begins with
(§10.3). The maintainer accepted it as recommended by adopting its unit
("Adopt OS-32"); G-42 waits for no decision.

**Accepted, 2026-12-27.** D-27 to D-31 come from the reread of WS-29 (§10.23).
The maintainer accepted all five as recommended ("Accept all five").

- D-27: the workstream is built in a session worktree. This tracker is
  committed first, on the maintainer's word, and the worktree is made from
  that commit. The tracker is committed alone on the maintainer's "Yes,
  commit the tracker alone so part a can start in a work tree"; the worktree
  is not made yet. A worktree made from that commit has Design 0.19.1,
  without units OS-34 and OS-35, which part A does not read.
- D-28 needs no unit while the layer's part for a checkbox and a radio paints
  nothing of its own. Design §12.1 keeps both out of the Text input/editor
  family and names no family for them; the part carries the layer's attribute,
  the hold of unit OS-31 and its group's state. A paint for a choice would
  need a unit. The file chooser has its paint: §12.5 draws it as a secondary
  button, and the layer's stylesheet does so already.
- D-29: the sort is §10.24, and unit OS-35 of §10.11 states the paint. The
  unit was adopted the same day, so the disclosures wait for no decision and
  no unit.
- D-30 needs no unit: unit OS-31 already says what a control does that becomes
  unavailable while it holds focus.
- D-31 needs no unit. F-83 and F-86 are in G-59, and the cases of F-78 follow
  G-72.

| ID | Question | Recommendation | If declined |
| --- | --- | --- | --- |
| D-14 | Do the rules of the units get criteria in Design §18 (G-66)? | Yes, one unit. | The rules stay outside a design-conformance claim, and G-66 is dropped. |
| D-15 | What is a missing preference object (G-60)? | A server fault on read and on write, and both `PUT` clauses "create it if it does not yet exist" leave Core 01. | Only the read's error changes. The unreachable create path stays in Core and in the server. |
| D-16 | Is a backup bound to the migration version (G-62)? | Yes: a restore refuses a backup of another version. This follows the decision of 2026-12-06 that older backups need not restore. | The effect is recorded only: a backup from before a data-only migration restores with that migration's invariant broken. |
| D-17 | Do the two column widths of the rejected-rows grid change in the Network Flow presentation contract (G-55)? | Yes. | The two headers stay clipped, and G-55 is dropped. |
| D-18 | Are the eight cursor lists traced for one model (G-58)? | Yes, in the baseline, and built only if one model serves all eight without an option per owner. | F-25 stays recorded and untraced. |
| D-19 | Does the review use the same browser context as ordinary rows (G-65)? | Yes, by a harness specification unit, once the clause that sets the option is read. | Reviews keep listing the tool's own error, and G-65 is dropped. |
| D-20 | Does the backend-boundary lint keep test SQL off the membership tables (G-61)? | Yes, after its owning clause is read. | The eight sites convert, and nothing keeps a ninth from appearing. |
| D-21 | Does a grid cell keep a `stale` input that no surface sets (G-59)? | No. The three providers of cell state in the product never set it; only the adapter sets it, for an open editor refused as `stale_target`, and that stays as the editor's own outcome. Design's cell-state table in §8.2 names no stale cell and says "Rows carry no stale marker of their own"; staleness is the block's data state. Two adapter comments that speak of a stale row are corrected. If Design's sentence on grid patterns, which names stale cells among those that take no pattern, should then lose the word, that is drafted as a unit. | The input stays, reachable from no surface, and G-59 leaves it. |
| D-22 | How is a member edited in Memberships (G-70)? | In the member's own card. `Save role` waits for a change. A finished change is confirmed for five seconds in the panel's status, and focus returns to the member. `Add existing account` becomes a secondary command, so an open form's commit is the panel's only primary. The states that carry recovery keep their card. Design has no contract for this panel; one can be drafted as a unit once the build shows it. | Only the focus return of F-70 (e) is built. |
| D-23 | Is the view bar's `Clear contents` unavailable while editing is withheld (G-71)? | Yes, as `Add row` is, by unit OS-29 in Design §8.4. The grid's `Delete` keeps its local explanation. | `Clear contents` keeps answering a viewer with an alert. The two Controls repairs of G-71 go ahead without it. |
| D-24 | Do text fields and selects become layer parts (G-72)? | Yes, painted from Design's `text_input` rows, with the lint rule restricting the native elements afterwards. About 145 sites, converted after G-56. | F-65 and F-73 are repaired at their three sites, and every other field keeps its local paint. |
| D-25 | Does a command that becomes unavailable while it holds focus keep it (G-41)? | Yes: it stays focusable and unavailable until focus departs, by unit OS-31 in Design §12.2. The 91 commands that are tab stops while unavailable then take Design's `not_focusable`. | G-41 is built for the pending state only. A command that is unavailable once its request ends, as `Save profile` on a saved form, drops focus then; the 91 commands keep their hand-written `aria-disabled`, and the lint rule covers `aria-busy` alone. |
| D-26 | Does every list that appends keep focus on its command, as the browsing footer does (G-42)? | Yes, by unit OS-32 in Design §12.8: the command keeps focus through its read, rows that arrive never take focus, and after the last page it stays unavailable until focus departs. Committed sources stops moving focus to the first added row. | The part keeps two behaviours and a parameter that chooses between them: the footer's rule at the three lists where adopted text gives it, and at the other fourteen the rule G-36 built, focus on the first added row when the command leaves. |
| D-27 | Where is WS-29 built? The main checkout holds another session's uncommitted work in 80 files, and that session runs harness rows from it. | In a session worktree at `main`'s tip, each part landed on `main` by fast-forward on the maintainer's word, as the Report builder and graph drawing threads work. This tracker's update is committed first, so that the worktree holds it. A fresh worktree needs its bootstrap and starts with a cold cache. | In the main checkout, as WS-22 to WS-28 were. Each run of this work then reads the other session's pending files, that session's runs read half-converted forms, and a failing row has two possible owners. |
| D-28 | How is a native text `input` kept out of production source (G-72)? The lint rule names elements and cannot tell a text field from a checkbox. | The layer also gets a part for a checkbox and a radio and takes the file input, and the rule restricts `input` whole: no form element is native outside the layer. 23 choices, Network Analysis's choice wrapper with its 7 uses and three file inputs convert with the fields. | A typed rule in the `frontend-boundary` pass reads the `type` attribute. Two tools then hold one rule, choices and file inputs stay native, and a group's unavailable state (D-30) cannot reach them. |
| D-29 | Do all 37 disclosures take the layer's part (G-57, F-90)? | Yes, and the rule then restricts `summary`. First each is read against what Design says of its place, and the sort is put to the maintainer with the paint each kind takes; unit OS-35 states it. No site converts before that. | Only the three that paint themselves convert. 34 keep the browser's default, and the rule cannot restrict the element. |
| D-30 | Does a group's unavailable state join G-72 (F-89)? | Yes, as its last step: the group tells the layer's parts inside it, and each keeps focus by the rule of unit OS-31. The step starts with a check that makes a field or a choice lose focus when its group goes unavailable, and closes unbuilt if none does. It needs D-28, since a native choice cannot be told. | F-89 stays recorded, and groups keep the native attribute. |
| D-31 | Do F-83 and F-86 join G-59, and F-78 the end of G-72? | Yes. F-83 is a handler nothing reads and F-86 a key rule written by hand beside the layer's function, both of the kind G-59 holds; the workbook's surface tabs keep selecting on Enter or Space. The cases of F-78 can be proved dead only once no field or choice is disabled natively while it holds focus, so each is checked after G-72 and removed, or kept with its reason. | The three stay recorded and not planned. |

### 10.5 Workstreams

| ID | Content | Depends on | Main risk | Exit criteria |
| --- | --- | --- | --- | --- |
| WS-20 Baseline | Rerun the scans and both guards at the starting commit. Reproduce F-30, F-35 and F-40 with `make test-stress`. Make the measuring pass of G-39. Walk in a seeded review the areas never walked: anything that needs a file to import, a report and its snapshot, a submitted change in Controls, Memberships and Account settings, the builder's image picker, a deck with a conflict or a lost connection, the viewer account and the account with no incident; and look again at the two defects the earlier effort saw in refreshed images. Run the traces of G-58 (with D-18) and G-59. Record for each gap today's check and where its first failing check goes. | Nothing. | The walk finds more than the iteration holds. New findings are recorded and join only by a decision. | §10.10 holds the baseline; every gap has a check or a stated reason for none. |
| WS-21 Specification | The units of §10.11, drafted as proposed text and adopted one by one, each with its Appendix J record. G-66. | The answers of §9.33; D-14 to D-16 and D-19 for their units. | A unit that contradicts adopted text, as the first drafts of OS-1 and OS-6 did. Every passage a unit touches is read whole first, and restatements are swept. | Each approved unit is adopted with its record; `make lint-markdown` passes. A gap whose unit is not approved does not start. |
| WS-22 Run failures | G-37 to G-40. | WS-20. | A fix that makes the row pass and leaves the product's defect. Each fix starts from a forced-order reproduction. | The three rows pass 20 of 20 stress runs; every browser row rejects runtime errors. |
| WS-23 Commands that wait | G-41, G-42. | WS-20. | A conversion of about a hundred sites that changes a command's meaning. The compiler lists the sites, and each family is checked in a browser. | No command drops focus when its request starts; one part appends. |
| WS-24 Workbook focus and keys | G-43 to G-45. | Units OS-12, OS-15, OS-20. | A focus return that makes an active cell in a capture. The visual suite runs before any refresh. | The three behaviours hold in browser rows that fail before the change. |
| WS-25 Cell state and inspector editing | G-46 to G-48, and G-68. | Units OS-19, OS-21, OS-22. | The projection showing a value the server then changes. Only writes whose result the client knows take part. | The held-response rows pass; the new goldens exist. |
| WS-26 Member names | G-49. | Unit OS-24. | A contract change that reaches every row read. The trace sizes it before the unit is drafted. | Eleven fields show names; the schema check holds. |
| WS-27 Account and shell | G-50 to G-52, and G-69 to G-71. | G-41 for G-50. Unit OS-29, which one part of G-71 needed, is adopted. | A redesign of Memberships that loses a recovery state. Its recovery rows run unchanged. | The rows of the six gaps pass. |
| WS-28 Network Analysis | G-53 to G-55. | D-17 for G-55. | The contract of G-55 has readers the plan did not trace. | The rows of the three gaps pass. |
| WS-29 The layer's remaining native parts | Reread and rewritten 2026-12-27 (§10.23). Three parts, each its own commit. Part A is built on 2026-12-28 in the session worktree (§10.25) and is one commit on `ws29-part-a`, `63934c67e`, to which `main` was fast-forwarded. Part B is built on 2026-12-28 (§10.26, §10.27), but for the two conflict marks of G-57, and is commit `357f795a2`, landed on `main` by fast-forward on 2026-12-28. A: G-67, then G-59; no paint changes. B: G-56 and G-57. C: G-72. G-58 is closed unbuilt. | D-27 to D-31 are accepted (§10.4). Before any part this tracker is committed and the session worktree is made. A: nothing else; G-68 is built. B: units OS-34 and OS-35 are adopted, so its menus and disclosures wait for no unit; form A of unit OS-33 is adopted on 2026-12-28 for the labels and legends, after both forms were rendered. C: part B; unit OS-30 is adopted. Before each part the other threads' trackers are read again. | `main` moves under it: 22 commits of other threads in a day, two of those threads working in the Report builder and Network Analysis. C converts 151 fields in four areas, and many goldens differ at once. One refresh each for G-56, G-57 and G-72, after every difference is reviewed. | A: the unit rows of G-67 fail before the change and pass after it; the type lint and the dead-code gate pass. B: no native `fieldset`, no menu outside the layer's part, no suppression of the native-element rule and, with D-29, no native `summary`. C: no native `select` or `textarea` outside the layer and, with D-28, no native `input`. |
| WS-30 Server and data | G-60 to G-62. | D-15, D-16, D-20; units OS-26 and OS-27. | A change to Recovery made without its specification read. G-62 starts with it. | The server tests of the three gaps pass. |
| WS-31 Wording | G-63. | The gaps that add or remove strings: G-48, G-50, G-52, G-53, and G-69 to G-71. | A string accepted in a table and wrong in its place. The proposal names each string's site and state. | The accepted strings are applied and the rule covers the client. |
| WS-32 Goldens and the review tool | G-64, G-65. | Units OS-23 and OS-28; D-19. G-64's replacement comes after every workstream that refreshes goldens. | A replace step that weakens the update's guarantee. With no names it behaves as today, and a harness row proves that. | No capture differs from the product in a region; a review lists no error of its own. |
| WS-33 Validation and handoff | The recipe of §9.32: scans and guards, `make test-slice SUITE=beyond-check`, the reached rows that only `make ci` holds, its operation rows by owner, one `make check`, the strict comparison, the source guides, the handoff record. | Everything above. | Reusing a cached pass for a changed input. The exact cache answers that. | Every gap is done or closed with a reason; the record is written. |

### 10.6 Execution rules

The rules of §9.6 apply. These are added or changed.

- Each workstream ends with the question whether to commit it. Both earlier
  efforts became one commit each because nothing was committed between
  workstreams, and so no workstream of either reverts alone.
- A gap marked "trace first" is rewritten in §10.3 before it is built if
  its trace contradicts its remediation.
- No schema migration is planned. A gap that turns out to need one stops
  for the maintainer's authorization.
- A row that fails some runs is fixed from a forced-order reproduction and
  proved with `make test-stress`, never by a rerun or a longer wait.
- A change to a harness tool or to a blocking check starts from its owning
  clause in the harness specification, quoted in the record.
- The strings of G-50 and G-63 are accepted before they are applied.

### 10.7 Considered and not planned

The answer A14 named the 35 findings and the build work of the answers.
These items of the open-questions list are outside it and are not on a
planned gap's path.

| Item | Why not |
| --- | --- |
| Tightening the visual comparison | The maintainer chose the reviewed replace on A15. It is not asked again. |
| Tab before a create is acknowledged (A10) | Closed as it is on 2026-12-26. |
| The mapping dialog's list of requirements (F-29) | Closed as a status on 2026-12-26 (A13). |
| Capture rules for the read-only timestamps of twelve views, and the 102 of 270 captures that mount a generated value with no rule | G-49 removes the one measured risk, `Owner`. The others have failed no run, and which captures mount them was never assessed. |
| The navigation hook that resumes the presentation after every render of the shell | No finding traces to it since the shell stopped reading the session snapshot. It needs a trace of its own. |
| A departed collection input's two presentations, and the pending token chip | Not built in the workbook effort and named by no finding since. |
| A destructive menu item that is loading misses the contrast target | No such item is rendered. G-41 changes how a pending item is marked and looks at it then. |
| An `uncertain` batch keeps its cells marked while Recovery holds it; a creation row's departure record can outlive a rejected create | The first is the state as it is. The second needs a trace and has no report behind it. |
| At 1024 px Timeline's trailing actions are icons and Hosts' keep labels; the incident bar's statuses and buttons read alike | Both are as Design has them. |
| The status strip's own `Saved` has no name | Unit OS-1 named the deck's label. No one has reported taking one for the other. |
| Inputs, selects and text areas on the control layer; the shell's 616 inline style objects; eight production files above 1,400 lines; the workbook's own confirmations under Design §10.7; the conflict navigator, Find, the builder's step tools and the time-bucket commands | Carried from §9.7 with the same reasons. G-41 covers the navigator's natively disabled commands. |
| `tools/harness_work_estimates.json` names two rows that WS-1 removed | The file is refreshed by its own maintenance. |
| Smaller items of the earlier records: the fill handle's 3 px, the grid adapter's three native buttons, one view bar token used outside the bar, the attributes each grid render rewrites, the value reader's `Copy` label, the sort limit written in two functions, two row IDs that describe what their rows no longer hold, the raw ID `note-source-record`, the open filter editor over the query form, `DiagramEditor` marking stored text invalid at open, the gutter's widths as constants | None causes a defect an analyst meets. Each stays in its record. |
| Forced colours and right-to-left | Never checked, and no finding names them. They need a plan of their own. |
| Latency and the cost of an input on a full grid | Never measured. A performance question, not on this seam. |
| The unconfirmed choices of both efforts (the builds that differ from an accepted gap, among them the paging commands, the collapse by size class, and messages about another analyst's change leaving after five seconds) | They stand as built unless the maintainer reverses one. |
| One model for the earlier cursors of a paged read (G-58, F-25) | Traced in WS-20 and closed unbuilt under D-18. Nine owners keep such a list: the eight of F-25 and saved-view discovery. They differ in ten ways, several of them fixed by clauses. Saved-view discovery follows Core 03 REQ-03-022A: at most 50 candidates, ten earlier page-start cursors, `First` and `Refresh` start a new chain, and closing keeps the page and its history. The entity candidates hook, in its mention use, follows REQ-03-310: at most 100, ten checkpoints, and `Restart` marks observations stale. The bound is 10 in four owners, 20 in three and absent in two. One model would need an option per owner. |

On a planned gap's path, and so taken: the notice's fractional height and
the 41 px move (G-48); what G-26 left of the inspector finding (G-47); the
two commands that did nothing once (G-45); the conflict resolver's return
(G-43); the three workbook sentences left as they were (G-63); the four
`summary` elements (G-57); the `inspector` branches of the Timeline draft
registry and a cell's `stale` state (G-59); the sentence of
TH-HARNESS-AC-230 and the count of readings of TH-HARNESS-REQ-417 (unit
OS-18).

### 10.8 The points not verified

| Point | What the plan does |
| --- | --- |
| `make ci` and `make release-check` never ran | Every row of `make ci` ran on the baseline (§9.33). WS-33 repeats that recipe. The aggregates run on the maintainer's word only. |
| No seeded review since the baseline of §9.11; areas never walked | WS-20 walks them. |
| Migration 60 ran on harness databases only | G-62 covers the restore of an older backup. The migration's lock against a concurrent insert stays unexercised. |
| Each effort is one commit | §10.6: a commit question ends each workstream. |
| Cases of the press rule never run | G-45 adds the nested case and the two commands. A press inside an attached field editor, a blur commit and a touch press stay not run. |
| No capture of a batch's or an inspector submission's pending cells; no golden of a compact row with its editor, of the open `More views` menu or of the Security tab | G-46, G-47, G-57 and G-50 add them. |
| Replacing an active authenticator and changing a password were not run in a browser | G-50's rows drive the Security tab; these two flows are added there. |
| Findings read from source and never run (F-33, F-38) | G-51 and G-62 run them. |
| The runtime-error gate's limits | G-39 keeps them and says so. |
| The other points of the list (checks without a mutation, widths that are computed, states with no golden beyond those above, causes never found) | They stay not verified. Each remains in the record that names it. |
| Why the review session's report job failed (WS-20) | Not established: the baseline found no server log in the session's files. The browser row that renders a report passed the same day. F-69 covers what the panel shows. |
| Areas the walk of WS-20 could not reach | The review tool has no action that chooses a file, so every import stops at its chooser. It drives one client and has no offline switch, so a deck conflict and a lost connection were not seen. The seeded incident holds no screenshot, so the image picker was seen empty only. |
| The visual suite under the runtime-error probe | Not measured in WS-20. G-39 measures it before the default changes. |
| The chains of F-67 and F-68 | Read, not run. G-67 and G-68 each start with a check that reproduces the chain; G-68 closes unbuilt if it does not reproduce. |
| What a client may show of a failed job | Not read: Core 01's job rules beyond the one sentence, the Reporting NLSpec's failure codes and the Network Flow NLSpec. G-69 reads them first. Whether the harness can fail a report job is not known. |
| The field counts of G-72 | Counted again on 2026-12-27 by a scan that reads each opening tag (§10.23), and Design §12.1 and §12.2 are read. Not read by eye: the 151 fields, the 144 labels and the 49 field sets, beyond the tags named in §10.23. Whether an ancestor's rule paints the thirteen fields that carry neither a style nor a class is not read. |
| The Memberships panel after a rejected or uncertain change | Not walked in WS-20: the walk saw a saved and an unchanged role only. G-70 leaves those states as they are and runs their rows unchanged. |

### 10.9 Framework criteria

| Criterion | How the plan meets it |
| --- | --- |
| RF-AC-001 | One seam: what a surface of the web client takes from shared parts (§10, Target). WS-30 and WS-32 are outside it, by the answer A14; each can leave the iteration without touching another gap. |
| RF-AC-002 | §10.1 lists what was read and what was not. Nine gaps are marked "trace first", G-68 among them, and every other site is cited from its finding's record. The six gaps added from the baseline rest on the reads its record row names. |
| RF-AC-003 | Contracts that change: the row read and the view schemas (G-49), the Network Flow presentation contract (G-55), the update command's contract (G-64), the control layer's list of parts (G-72, as G-56 and G-57), and possibly a status list of the preference routes (G-60). Core 01, Core 03, Design, the harness specification and, with D-16, the Recovery NLSpec change by units. Interface text, accessible names and state attributes, selector names and goldens change where a gap says so. No stored data changes and no migration is planned. |
| RF-AC-004 | Each gap is marked removal, structure, visible or tests only. |
| RF-AC-005 | WS-20 records today's check for each gap. The run failures start from forced-order reproductions; the conversions start from the compiler's site lists. |
| RF-AC-006 | §10.5 gives each workstream its dependencies, main risk and exit criteria; §10.6 gives the order of checks. |
| RF-AC-007 | Shared parts go to `apps/web/src/shared` and the control layer in `packages/ui-contracts`. The grid adapter keeps its package boundary in G-38. `make lint CHECK=frontend-boundary` and, for WS-30, `CHECK=backend-boundary` run in every slice. |
| RF-AC-008 | §9.6: generated files change only through `make generate`. G-49 and G-55 change authored contracts and regenerate. |
| RF-AC-009 | Nothing here refers to a delivery phase. |
| RF-AC-010 | §10.10 is the record. The scans, both guards and the recipe of §9.32 let a later session recheck the baseline without rereading the client. |

### 10.10 Execution record

| Date | Step | Result |
| --- | --- | --- |
| 2026-12-26 | "Write the plan". | §10 written: 30 gaps (G-37 to G-66) in fourteen workstreams, seven decisions (D-14 to D-20) and eighteen units to draft (§10.11). Three findings added (F-62 to F-64). Only this tracker changed for it; nothing was run, and `make lint-markdown` passes. |
| 2026-12-26 | "Yes accept the seven new decisions as recommended". | D-14 to D-20 recorded as accepted in §10.4. No gap waits on a decision; gaps that need a unit wait for that unit. |
| 2026-12-26 | WS-21, drafting. | Fifteen units drafted as proposed text in §10.11: OS-11 to OS-23, OS-25 and OS-26. OS-24, OS-27 and OS-28 are not drafted; each waits for the trace of its gap (G-49, G-62, G-65). Every replaced passage was read whole and occurs once in its file; every new name is unused. The reads corrected two statements made when the decisions were put: A1 ("no code changes"; see F-65) and A4 ("none contradicts adopted text"; OS-16 qualifies a `MUST`). They also widened two units: OS-20 touches a fourth passage, and OS-22 changes three adopted sentences on the notice and keeps a visible statement in the compact band. No specification changed, nothing was run except `make lint-markdown`, and nothing is adopted. |
| 2026-12-26 | "Adopt the twelve". | Units OS-11 to OS-19, OS-21, OS-25 and OS-26 applied by quoted text to Design (now 0.15.0), Core 01, Core 03, Core 04 and the harness specification, with the Appendix J record "Other surfaces iteration 2, twelve units" and its ledger row. The recheck before applying held the `chip.conflict` row of OS-17, which contradicts Design §12.1, and three criteria that name held pieces. It added one consequential edit, an informative comment of Appendix C that restated the clause OS-26 removes. Every replaced passage matched once, and each file equals its earlier text with only the stated replacements, compared with white space normalised. `make lint-markdown` passes. Nothing else was run. Five units are not met by the product until their gaps: OS-12 (G-43), OS-15 (G-45), OS-19 (G-46), OS-21 (G-47), OS-26 (G-60). OS-20, OS-22 and OS-23 stay drafted and held. Nothing is committed. |
| 2026-12-26 | "Commit it". | The adopted specification text, its Appendix J record and both trackers are one commit on `main`, the commit that holds this row: nine documentation files and no product file. The two untracked trackers of other sessions are left out. `make lint-markdown` passes on the committed text. Not pushed. |
| 2026-12-26 | "Start WS-20". | The baseline is in §10.12. The scans and both guards report nothing. F-30 is reproduced (3 of 20 runs fail). F-35 is not (20 of 20 pass). F-40 is reproduced (the error in 18 of 20 passing runs), and its cause is not the one G-38 assumed, so G-38 is rewritten. The measuring pass of G-39 finds one row that a default gate would fail. The traces close G-58 unbuilt and narrow G-59; D-21 is new and open. The traces, the seeded walk and a look at two goldens add eight findings (F-66 to F-73), none planned. No product file changed: the fixture file that carried the probe is restored byte for byte. `make lint-markdown` passes. |
| 2026-12-26 | "Commit it". | The baseline record is one commit on `main`, the commit that holds this row: this tracker alone, and no product or specification file. The two untracked trackers of other sessions are left out. `make lint-markdown` passes on the committed text. Not pushed; `main` is two commits ahead of `origin/main`. |
| 2026-12-26 | "Add the findings". | F-66 to F-73 have gaps: G-67 to G-72 are new, F-66 joins G-41 and F-72 joins G-52; F-65 joins G-72. Each site was read in source, and the adopted text for each gap was read before it was written. That corrected three findings: the saved-view popover's own commands are adopted text (Design §12.8), the `Cartulary` eyebrow is brand emphasis (§5.2), and the identifier, `Cancel job` and step count of the reporting panel break no adopted rule. D-22 to D-24 are new and open, with D-21. Units OS-29 and OS-30 are named and not drafted. Only this tracker changed; nothing was run, and `make lint-markdown` passes. Not committed. |
| 2026-12-26 | "Accept all four". | D-21 to D-24 accepted as recommended. D-21 needs no unit and G-59 now removes the owner's `stale` input of a cell; D-22 needs none now. Units OS-29 (Design §8.4) and OS-30 (Design §12.1) are drafted as proposed text, each with one criterion, after every passage they touch was read whole and Core 03, Core 04, Design and the appendices were searched for restatements. The read changed both: Design already foresees an unavailable `Clear contents`, and OS-30 excepts grid-mode cell editors and editors on the slide canvas. F-74 is recorded and not planned. No specification changed; only this tracker did, and `make lint-markdown` passes. Not committed. |
| 2026-12-26 | "Adopt both". | Units OS-29 and OS-30 adopted and applied by quoted text: one sentence in Design §8.4, one paragraph in §12.1, criteria `D-AC-105` (§18.4) and `D-AC-106` (§18.5), Design 0.16.0 with its version sentence, and the Appendix J record "Other surfaces OS-29 and OS-30" with its ledger row. The recheck before applying found one adopted sentence the draft had not cited: Design §12.8 requires a closed incident to omit or disable every mutation entry point. It agrees with OS-29, and nothing was held. No earlier ledger row gains a later-records entry. The applied words equal the approved drafts, undoing them gives back the Design of before, and `make lint-markdown` passes with its counts unchanged. Nothing was run or rendered; the product meets neither unit until G-71 and G-72 are built. Not committed. |
| 2026-12-26 | "Commit it". | The adoption of OS-29 and OS-30, the gaps G-67 to G-72 and the decisions D-21 to D-24 are one commit on `main`, the commit that holds this row: Design, Appendix J and this tracker, and no product file. The two untracked trackers of other sessions are left out. `make lint-markdown` passes on the committed text. Not pushed; `main` is three commits ahead of `origin/main`. |
| 2026-12-26 | "Start WS-22". | G-37 to G-40 built (§10.13). G-37 was rewritten from its trace before it was built: the slide view withdrew the picture, so the fix is in the view and not in the controls. G-38's cause is made exact. G-39 removes the option instead of defaulting it. G-40 gives every responsive either-presentation step and every temporary presentation one wait. The three rows pass 20 of 20 stress runs under CPU load, the five browser suites pass with the gate on every row (657 rows, no golden changed), and 30 of the 31 measurement rows the gate newly covers pass. Two findings are recorded and not planned: F-75 and F-76. Nothing is committed. |
| 2026-12-26 | "Commit it". | WS-22 is one commit on `main`, the commit that holds this row: the two product fixes with their unit checks, the browser-test support and 57 spec files, three catalog files with the regenerated render index, two source guides and this tracker. The two untracked trackers of other sessions are left out. `make lint-markdown` passes on the committed text. Not pushed; `main` is four commits ahead of `origin/main`. |
| 2026-12-26 | "Start WS-23". | G-41 traced and rewritten from its trace (§10.3, §10.14): focus is lost when the command disables itself and stays lost when the request ends, so the gap has a second part that needs decision D-25 and unit OS-31, both proposed and not answered. The first part is built: the layer's `pending` on `Button` and `IconButton`, a type rule against a hand-written `aria-busy`, 42 commands converted, one browser check on `Save profile`. Seven captures show the focus ring the pressed command now keeps and are not refreshed. F-77 recorded. G-42 is not started. Nothing is committed. |
| 2026-12-26 | "Adopt OS-31". | Unit OS-31 adopted and applied by quoted text: one paragraph in Design §12.2 before the matrix, criterion `D-AC-107` in §18.4, Design 0.17.0 with its version sentence, and the Appendix J record and ledger row "Other surfaces OS-31". The staged files were reviewed and the applied files equal them. D-25 is accepted by it. No matrix row, Core text or typed projection changes. |
| 2026-12-26 | "Adopt OS-31", the build. | Parts 2 to 4 of G-41 built on the unit (§10.15): the layer holds a command that becomes unavailable while focused and disables every other one natively; 99 hand-written `aria-disabled` attributes in 37 files say `disabled`, with 49 click guards removed; the `Refresh` commands of five panels say `pending` for their own read; focus returns that met an unavailable target repaired in four places; the overlay option `reachUnavailableItems` and the blur rule of the authenticator setup block removed. 24 unit test files and 21 browser spec files changed. The affected rows (664) and four browser suites pass; six visual rows fail on twelve captures, each read, and the goldens wait for the one refresh of the workstream. G-42 rewritten from adopted text: it waits for decision D-26 and unit OS-32, drafted and not adopted. F-78 recorded. Nothing is committed. |
| 2026-12-26 | "Adopt OS-32". | Unit OS-32 adopted and applied by quoted text: one paragraph in Design §12.8 after the paragraph on lists read in pages, criterion `D-AC-108` in §18.5, Design 0.18.0 with its version sentence, and the Appendix J record and ledger row "Other surfaces OS-32". The applied paragraph and criterion equal the draft. D-26 is accepted by it. No adopted sentence, Core text or typed projection changes. |
| 2026-12-26 | "Adopt OS-32", the build. | G-42 built on the unit (§10.16): the shared part `ListAppend` draws the command of the seventeen lists that append; the command keeps keyboard focus through its read, no added row takes focus, and after the last page it stays, unavailable, only while it holds focus. Three lists stop moving focus to an added row, two stop drawing an exhausted command, and at five a failed read makes the same command the retry. Record history holds the pressed command in place. Affected rows 666 pass; the five browser suites pass after one golden refresh of thirteen reviewed captures, with two ordinary visual passes. Nothing committed. Another session's uncommitted specification edits are in the checkout and are left alone. |
| 2026-12-26 | "Commit WS-23". | WS-23 is one commit on `main`, the commit that holds this row: 141 files, among them 67 product files, 28 unit test files, 23 browser-test files, thirteen goldens with the golden manifest, two catalog files and the ownership manifest with the regenerated render index, two source guides, Design, Appendix J and this tracker. Design and Appendix J are committed with this workstream's passages only (OS-31 and OS-32; Design 0.18.0). The other session's edits to those two files, to the Report Composition specification and to Core 04 stay uncommitted in the checkout, and the two untracked trackers of other sessions are left out. `make lint-markdown` passes on the working tree. Not pushed; `main` is five commits ahead of `origin/main`. |
| 2026-12-27 | "Start WS-24". | G-43 and G-45 built (§10.17); G-44 not started, it waits for unit OS-20. One owner, `useWorkbookInspectorReturn`, records what an inspector is invoked from and returns focus there at the close, on every workbook surface: a control outside the grid, a cell through the grid with its scroll left as it is, a declared collection trigger, then the grid's ladder. `Esc` returns from wherever it is pressed; a close by a control that remains leaves focus on it. The continuity tokens, Timeline's three return paths, the coordinator's focus port and `completeAction`, and the model's `action_completed` cause are removed. The reading-position owner holds an element's place in every scrollport between it and the inspector body. G-43 was rewritten from its trace; three rows of the first suite run corrected the `Esc` and trigger readings. Final state: affected rows 404 pass, and the support, accessibility, stateful, functional and visual suites pass (16, 60, 59, 466, 56); no golden changed. F-79 and F-80 recorded, not planned. Nothing committed. Another session's uncommitted specification edits are in the checkout and are left alone. |
| 2026-12-27 | "Commit ws-24". | The built part of WS-24 (G-43 and G-45) is one commit on `main`, the commit that holds this row: 47 files, among them 22 product files, ten unit test files, four browser-test files, two catalog files and the ownership manifest with the regenerated render index, six source guides and this tracker. No golden and no specification file is in it. The other session's edits to Design, Appendix J, the Report Composition specification and Core 04 stay uncommitted in the checkout, and the two untracked trackers of other sessions are left out. `make lint-markdown` passes on the working tree. Not pushed; `main` is six commits ahead of `origin/main`. |
| 2026-12-27 | "Start WS-25". | G-46, G-47 and G-68 built (§10.18); G-48 not started, it waits for unit OS-22. The cell-write projection carries the value a pending write submitted where the client holds it: owners outside the queue report `cellWrites()` with the scalar value of an inspector submission and the empty value of Clear contents, and none for a paste, a fill and a tag assignment. An answered state built for the time between the answer and the next read was removed when a forced-order browser check passed without it. `WorkbookInspectorDetails.tsx` draws `Update` once, beside the unsaved change's title, while a draft exists; the editor's `actions` slot and three `Update` buttons are gone, and the keys send nothing without a draft. `planTimelineConflictPlace` places a conflict at the draft its own field captured. Three tests of the old rules were restated after the suites. Two goldens refreshed once, one new capture `workbook-inspector-compact-edit`; the visual suite then passes twice. Findings F-81 to F-83 recorded, not planned. Nothing committed. |
| 2026-12-27 | "Commit to main". | The built part of WS-25 (G-46, G-47 and G-68) is one commit on `main`, the commit that holds this row: 44 files, among them 16 product files, eight unit test files, five browser-test files, three goldens with the golden manifest, five catalog and registry files with the regenerated render index, four source guides and this tracker. No specification file is in it. The other session's edits to Design, Appendix J, the Report Composition specification, Core 04 and the harness specification stay uncommitted in the checkout, and the two untracked trackers of other sessions are left out. `make lint-markdown` passes on the working tree. Not pushed; `main` is seven commits ahead of `origin/main`. |
| 2026-12-27 | "Start Ws-27". | G-50 to G-52 and G-69 to G-71 built (§10.19). G-52, G-69 and G-71 were rewritten in §10.3 before their build; the maintainer chose the job's own message for G-69 and accepted six sentences in the question dialog. `accountSecurityModel.ts` keeps its begin key while the setup is pending and derives `none`, `held` or `elsewhere`; the shell's three remaining dialogs draw `PanelHeader`; `incidentDirectoryStatusText` words both empty results and the `N loaded` badge is gone; `commonJobFailureText` words a failed job in three panels; the membership form opens in the member's card, `Save role` waits for a different role, and a settled confirmation is a transient status; `Clear contents` takes the grid's read-only reason and the Import panel names the roles that can import. Every new check failed before its change or fails with it switched off. Three tests of the old rules were restated after runs found them, two in the functional suite and one in the membership visual test, where a race with the timed confirmation was also removed. 73 goldens refreshed once after review, one new capture `account-settings-security`; the visual suite then passes twice. Findings F-84 and F-85 recorded, not planned. Nothing committed. |
| 2026-12-27 | "Commit WS-27". | WS-27 (G-50 to G-52 and G-69 to G-71) is one commit on `main`, the commit that holds this row: 139 files, among them 27 product files, ten unit test files, sixteen browser-test files, 74 goldens with the golden manifest, five catalog and registry files with the regenerated render index, five source guides and this tracker. No specification file is in it. The other session's edits to Design, Appendix J, the Report Composition specification, Core 04 and the harness specification stay uncommitted in the checkout, and the two untracked trackers of other sessions are left out. `make lint-markdown` passes on the working tree. Not pushed; `main` is eight commits ahead of `origin/main`. |
| 2026-12-27 | "Start WS-28". | G-53 to G-55 built (§10.20). G-53 was rewritten in §10.3 before its build, on the trace: a removal event names no author, and the named notice already answered every removal of a listed table. The maintainer answered two questions: several tables gone in one read say `2 tables were deleted.`, and the view tablist is named `Network Analysis views`. Each new check failed before its change or fails with it switched off. One golden refreshed once after review; the visual suite passes twice. Affected rows, the browser rows of the six touched spec files, lints, the dead-code gate and source checks pass. The delete row passed 11 of 12 stressed repetitions; the failure is at a step WS-28 did not change (F-88, cause not established). F-86 to F-88 recorded. Nothing committed. |
| 2026-12-27 | "Trace F-88 first". | §10.21. The cause is established and nothing is changed. When the element under the pointer is removed, the browser sends the next pointer event a `mouseover` from a surviving ancestor and no `mouseout`; React ignores that `mouseover`, so the notice's `onMouseEnter` does not run and its clock is not held. A forced-order probe in the delete row, not kept, showed it twice; five earlier probes did not force the order, three of them because a traced Playwright call waits for a busy page. The fix is recommended, not built. WS-28 is still uncommitted. |
| 2026-12-27 | "Fix the hold". | §10.22. `useTransientMessageController` returns one ref for the message's element and takes the pointer's and the focus's holds from the browser's own `mouseenter`, `mouseleave`, `focusin` and `focusout`. Its `enabled` parameter is gone: a message is counted while its element is attached. A unit check failed first; the forced-order probe, not kept, lost the notice before and held it after. The delete row passes 24 of 24 stressed repetitions. Four files join WS-28's 27. Nothing is committed. |
| 2026-12-27 | "Yes, commit ws-28 and the hold fix to main". | WS-28 (G-53 to G-55) and the fix of F-88 are one commit on `main`, the commit that holds this row: 31 files, among them nine product files, the Network Flow presentation contract with its two regenerated readers, five unit test files, six browser-test files, one golden with the golden manifest, two catalog files with the regenerated render index, two source guides and this tracker. No specification file is in it. The other session's edits to Design, Appendix J, the Report Composition specification, Core 04 and the harness specification, and the two untracked trackers, stay uncommitted in the checkout. Nothing was rerun for the commit but `make lint-markdown`. It is not pushed. |
| 2026-12-27 | "Read the current state, and update WS-29". | §10.23. WS-29 is read again at `main@514e6a161`, where 22 commits of other threads lie above this iteration's last and another session's uncommitted work is in the checkout. Two scans of source are kept. The fields are 151, not about 145; the disclosures off the layer are 37, not four; the menus are six elements in five files. The workstream becomes three parts that each commit alone. Its five gaps carry the read, G-57 and G-72 are rewritten, F-89 to F-91 are recorded, D-27 to D-31 are open and OS-33 to OS-35 are named and not drafted. Only this tracker changed; nothing was run but `make lint-markdown`. |
| 2026-12-27 | "Accept all five". | D-27 to D-31 are accepted as recommended (§10.4). The 37 disclosures are sorted in §10.24: 35 quiet, two secondary. Units OS-33 to OS-35 are drafted in §10.11 and not adopted; OS-33 has two forms, since the layer draws neither whole role today. Findings F-92 and F-93 are recorded and not planned. Only this tracker changed. Nothing was rendered or run but `make lint-markdown`. |
| 2026-12-27 | "Yes, Adopt OS-34 and OS-35". | Both units are adopted and applied as drafted, under the Appendix J record "Other surfaces OS-34 and OS-35": one paragraph in Design §12.6, one in §12.1, criteria `D-AC-114` and `D-AC-115` in §18.5, and Design 0.21.0. The recheck before adoption read five adopted passages the drafts had not cited (§3.10, §12.6 with §13.2, §13.2 on the suggestion list, §8.3A, §3.2), and the words stood; the record gives each reading. Design, Appendix J and this tracker changed, all uncommitted; the first two sit on another session's uncommitted Design 0.20.0. Nothing was rendered or run but `make lint-markdown`. |
| 2026-12-27 | "Yes, commit the tracker alone so part a can start in a work tree". | This tracker is one commit on `main`, the commit that holds this row, and the only file in it: the reread of WS-29 (§10.23), decisions D-27 to D-31, the sort of the disclosures (§10.24), the drafts of units OS-33 to OS-35, findings F-89 to F-93 and the adoption marks of OS-34 and OS-35. The adoption itself is not in the commit: Design 0.21.0 and its Appendix J record stay uncommitted in the checkout, on top of the other session's uncommitted Design 0.20.0, and at this commit Design is 0.19.1. The other session's edits and the untracked files of other sessions are left out. `make lint-markdown` passes on the working tree. Not pushed. The session worktree is not made by this step. |
| 2026-12-28 | "Start part A". | Part A of WS-29 built in the session worktree `.claude/worktrees/ws29-part-a` (§10.25); nothing committed. G-67: a read of the supersession candidates carries its earlier cursors, and three unit titles fail before and pass after. G-59: `failedRead`, the scalar key path's inspector branches and grid tests, and the owner's `stale` cell input are removed; Reference packs' three counts agree with one. With D-31, F-83's unread conflict handler and its parser are removed and F-86's two tablists take `tabListKeyTarget`. One named site stays (`useTimelineMutationCommands.ts:706`, finding F-95), and the scalar key model's unreached navigation half is recorded as F-94 and not removed. `main` moved to `b3cce9846` during the build; the uncommitted part was moved onto it without a commit and its exit checks ran again there. On that base: format, types, the frontend lints, the dead-code gate and both source checks pass; 579 of 579 affected rows pass; the corrected Reference packs browser row and the account settings accessibility row pass; ten goldens of the Reference packs visual row were refreshed once, after the suite's baseline showed no other difference, and two ordinary visual passes follow. On the old base 70 browser rows that press the Timeline's keys pass, and 15 of 16 unit rows that only `ci` starts; the sixteenth is F-1 of the cross-owner residual gaps tracker, a failure of `main`. `make check`, `make ci` and `make release-check` did not run. `make lint-markdown` passes. |
| 2026-12-28 | "Yes, commit part A on its branch ws29-part-a and fast-forward main to that commit, keeping the other session's pending render-index line in the main checkout". | Part A of WS-29 is one commit on the branch `ws29-part-a`, the commit that holds this row: 37 files, namely 19 product and test files, two browser tests, ten goldens with the golden manifest, the catalog file, the ownership list, the regenerated render index, one source guide and this tracker. No specification file is in it. Before the commit `main` had moved again, to `d2a394a3c` (another session's twelve Network Flow paths; the generated render index is the only file shared), so the uncommitted part was moved onto it as before and `make generate` ran. On that base the type lint, both frontend lints, the dead-code gate and both source checks pass, the affected rows run again (579 of 579 pass, `ws29a3-affected`), and so does the Reference packs visual row (2 of 2 rows pass, `ws29a3-visual-refpack`). The visual suite whole, the browser rows and the rows that only `ci` starts were not repeated there. The same word asks that `main` be fast-forwarded to this commit; in the main checkout the other session's pending hash of the Assessments catalog is carried onto this commit's render index and `input_digest` is recomputed by the generator's formula. `make lint-markdown` passes. Not pushed. |
| 2026-12-28 | "Yes, start part b". | G-57 of WS-29 part B built in the session worktree on `63934c67e`, not committed (§10.26). The layer has a menu part (`Menu`, `MenuPanel`, `MenuItems`) and no production file outside it sets `role="menu"`; the 37 disclosures of §10.24 are `DisclosureSummary` and the lint rule restricts `summary`; the open `More views` menu has a golden. Checks in short windows pass and fail with their changes switched off. 84 goldens refreshed once and one new, after two baselines; two ordinary passes of the visual suite pass. Not built: the two conflict marks, which wait for the held part of unit OS-17, and G-56, which waits for the form of unit OS-33. The Return control's options keep their own glyph (F-92). Recorded and not planned: F-96 and F-97. `make check`, `make ci` and `make release-check` did not run. |
| 2026-12-28 | "Adopt form A". | Form A of unit OS-33 adopted and applied as drafted, in the main checkout's working tree and uncommitted there: Design 0.22.0, with the Compact metadata row of §6.2 replaced and one paragraph added at the end of §12.5, and the Appendix J record and ledger row "Other surfaces OS-33". Form B is not adopted. The recheck before applying found nothing new and the words stood; two readings are in the record. The unit adds no criterion, and no ledger row gains a later-records entry. `make lint-markdown` passes in the main checkout and changed no file there. `main` is `5efa0f2a4`. G-56 can start. |
| 2026-12-28 | "Adopt form A", the build. | G-56 of WS-29 part B built in the session worktree on top of G-57, not committed (§10.27). No production file holds a native `fieldset` but the layer's own, and `noRestrictedElements` restricts the element; a seeded one fails the lint. 29 labels are `FieldLabel`, 86 wrap their text in the new `FieldLabelText`, and `labelBlockStyle` is deleted. Seven legends typed as a section heading are headings; six groups that drew a boundary are bounded, three of them after the review of the captures found the browser's frame gone. A browser check inside the page-wide control check compares each shown label and legend with the role; with the layer's rule off two rows fail. 184 goldens refreshed once on `47703a6f0`, after 51 were opened and the rest sorted by family. Two ordinary visual passes of 57 rows, the accessibility suite of 61 rows and the 740 affected rows pass. The dead-code gate fails on another thread's export (F-98). F-98 to F-100 recorded, not planned. `make lint-markdown` passes. |
| 2026-12-28 | "Commit the working tree changes with a sensible message." | Part B of WS-29 is one commit on the branch `ws29-part-a`, the commit that holds this row: 332 files, namely 115 files under `apps/web/src`, three of `packages/ui-contracts`, seven browser test files, 198 changed goldens and one new with the golden manifest and the capture's registration, `biome.json`, two catalog files, the ownership list, the regenerated render index and this tracker. No specification file is in it. `main` had moved once more, to `6fbf2418a`, another thread's commit of five documentation files; the part was moved onto it and nothing was run again, because no test reads those files. The checks of §10.27 ran on `47703a6f0`. `make lint-markdown` passes. `main` is not moved to the commit: the maintainer's word covered the commit and not a landing. Design 0.21.0 and 0.22.0 stay uncommitted in the main checkout. |
| 2026-12-28 | "Land it". | `main` is fast-forwarded to part B's commit, `357f795a2`. `main` was still at `6fbf2418a`, the commit's base, so nothing was moved and nothing was run again. A first attempt found another session's `make test-slice AFFECTED=check` active in the main checkout, waited five minutes and stopped with nothing written. The second waited under the harness's own workspace lock, tried every 15 seconds, and landed after ten minutes while it held the lock, so no run was active or could start during the fast-forward. The main checkout's pending render index differed from `main` in three input hashes, of the Hosts and Identities view schemas and the Assessments catalog, not in one line as the question had said; the commit changes none of those inputs, so all three are carried onto the commit's copy and the digest is recomputed by the generator's formula. Proofs: the tree of `main` is the committed tree; the 332 landed paths equal the commit; the status listing of the main checkout is identical before and after, 283 entries; the patch id of its pending changes outside the render index is the same; the pending difference of the render index is those three hashes and the digest. No Make ran in the main checkout, and the commit does not change the lockfile. Three sessions that were at work got a notice of the move, for information only. `make lint-markdown` passes. |
| 2026-12-28 | "Commit the record". | The record of the landing is one commit on the branch `ws29-part-a`, the commit that holds this row: this tracker alone, with the "Land it" row, the status paragraph, the WS-29 row and "Where it stands" of §10.27 brought in line with the landing. `main` was still at `357f795a2`. The fast-forward of `main` to this commit was asked for in the same word; this row cannot say that it happened. `make lint-markdown` passes. |

### 10.11 Specification units (WS-21)

Fifteen units were drafted below as proposed text on 2026-12-26. On the
maintainer's "Adopt the twelve" of that day, twelve are adopted and applied,
under the Appendix J record "Other surfaces iteration 2, twelve units"; one
of them, OS-17, is adopted in part. Three drafted units are held, each with
one open point: OS-20, OS-22 and OS-23. Three are not drafted, because each
waits for the trace its gap begins with. Two more, OS-29 and OS-30, were
drafted on the maintainer's "Accept all four" of 2026-12-26. On "Adopt
both" of that day they are adopted and applied, under the Appendix J record
"Other surfaces OS-29 and OS-30". One more, OS-31, was drafted on
2026-12-26 from the trace of G-41. On "Adopt OS-31" of 2026-12-26 it is adopted
and applied, under the Appendix J record "Other surfaces OS-31". One more,
OS-32, was drafted on 2026-12-26 from the reading G-42 begins with. On
"Adopt OS-32" of 2026-12-26 it is adopted and applied, under the Appendix J
record "Other surfaces OS-32". Three more, OS-33 to OS-35, are named by the
reread of WS-29 on 2026-12-27 (§10.23). On "Accept all five" of that day
they are drafted below. On "Yes, Adopt OS-34 and OS-35" of that day those
two are adopted and applied, under the Appendix J record "Other surfaces
OS-34 and OS-35". On "Adopt form A" of 2026-12-28 form A of OS-33 is adopted
and applied, under the Appendix J record "Other surfaces OS-33".

| Unit | Source | Target | State |
| --- | --- | --- | --- |
| OS-11 | A1 | Design §12.2 | Adopted 2026-12-26. |
| OS-12 | A2 | Core 03 REQ-03-220 | Adopted 2026-12-26. |
| OS-13 | A4 | Design §8.4 and §9.4 | Adopted 2026-12-26. |
| OS-14 | A4 | Design §12.5 | Adopted 2026-12-26. |
| OS-15 | A4, A9 | Design §12.7 | Adopted 2026-12-26. |
| OS-16 | A4 | Design §7.1 | Adopted 2026-12-26. It qualifies an adopted `MUST`. |
| OS-17 | A4 | Design §12.2 and §12.3 | Adopted in part 2026-12-26. The `chip.conflict` row is held: it contradicts §12.1. |
| OS-18 | A4 | Harness specification, TH-HARNESS-REQ-417 and TH-HARNESS-AC-230 | Adopted 2026-12-26. |
| OS-19 | A5 | Design §8.2 | Adopted 2026-12-26. |
| OS-20 | A6 | Core 03 REQ-03-218 and §2.3A; Design §8.6 and §12.5 | Drafted and held. Four passages, one more than planned. Open: what `Shift+Enter` does in the inspector's compact row. |
| OS-21 | A7 | Design §12.7 | Adopted 2026-12-26. |
| OS-22 | A8 | Design §10.1, §10.5 and §10.8 | Drafted and held. Wider than A8 was put: the notice is adopted Design text, and it is the only visible statement in the compact band. Open: whether the short message fits the compact strip. |
| OS-23 | A15 | Harness specification, TH-HARNESS-REQ-255 and the command input table | Drafted and held. Open: whether an added input gives the command contract a new version. |
| OS-24 | A3 | Core, the owner section of member-reference fields | Not drafted. Waits for the trace of G-49: how the server projects a label for a reference field, and Core's rules for `incident_member_user_ref_v1`. |
| OS-25 | D-14 | Design §18 | Adopted 2026-12-26 for fourteen rows. `D-AC-100`, `D-AC-102` and `D-AC-104` are held with the `chip.conflict` row, OS-20 and OS-22. |
| OS-26 | D-15 | Core 01 REQ-01-150 and REQ-01-151; Core 04 AC-153 | Adopted 2026-12-26, with one informative comment of Appendix C. |
| OS-27 | D-16 | Recovery NLSpec | Not drafted. Waits for the trace of G-62: what a backup records about its schema today. The Recovery NLSpec is not read. |
| OS-28 | D-19 | Harness specification, the review context | Not drafted. Waits for the trace of G-65 and the read of the review-context clause. |
| OS-29 | D-23 | Design §8.4, the paragraph on the view bar's `Clear contents`; §18.4 | Adopted 2026-12-26. One sentence, and criterion `D-AC-105`. |
| OS-30 | D-24 | Design §12.1; §18.5 | Adopted 2026-12-26. One paragraph, and criterion `D-AC-106`. |
| OS-31 | D-25 | Design §12.2, the paragraphs before the matrix; §18.4 | Adopted 2026-12-26. One paragraph, and criterion `D-AC-107`. |
| OS-32 | D-26 | Design §12.8; §18.5 | Adopted 2026-12-26. One paragraph, and criterion `D-AC-108`. |
| OS-33 | A4, G-56 | Design §6.2 and §12.5 | Drafted 2026-12-27 in two forms. Form A adopted and applied 2026-12-28 (Design 0.22.0). The type and the ink of a field's label and of a group's legend. Gates the deletion of `labelBlockStyle`. |
| OS-34 | A4, G-57 | Design §12.6 and §18.5 | Adopted 2026-12-27, as drafted (`D-AC-114`). A menu taller than its room stays inside the window and scrolls inside its surface, the rule `shared/menuRoom.ts` follows for two menus since G-25. The part's room rule on the other three surfaces waits for no unit. |
| OS-35 | A4, D-29 | Design §12.1 and §18.5 | Adopted 2026-12-27, as drafted (`D-AC-115`). The command of a native disclosure is a quiet button, or a secondary one in a bar that holds secondary commands, and keeps the browser's marker. The conversion of the 37 waits for no unit. |

Checks common to every drafted unit: each passage it changes was read
whole; Core 01, Core 03, Core 04, Design and the harness specification were
searched for restatements of the changed words. Nothing was rendered or run
for any unit.

Corrections made at adoption, 2026-12-26. The sentence above first also
said that Design §2.1's banned words do not occur in the new text. I had
not run that scan when I wrote it; I read the adopted Design text against
the list before applying, and none occurs. The appendices were not in the
search for restatements. Searching them at adoption found one, in Appendix
C (see OS-26). Design §12.1 was not read for OS-17, and it contradicts one
of that unit's three parts.

#### OS-11. Design §12.2: disabled text names the subtle ink


Adopted and applied on 2026-12-26. The two Network Analysis rules of F-65 now differ from Design.

Answer A1. No gap: the control layer already paints this ink.

In the component-state table of §12.2, replace `{colors.ink-tertiary}` with
`{colors.ink-subtle}` in the Text column of six rows: `button.disabled`,
`icon_button.disabled`, `text_input.disabled`, `chip.disabled`,
`menu_item.disabled` and `tab.disabled`. No other cell changes.

What the checks found:

- The control layer names the ink once, `disabledInk`, as
  `--ct-colors-ink-subtle` (`packages/ui-contracts/src/controlLayer.ts`).
- Computed from Design's tokens: the subtle ink is 7.63:1 on `canvas`,
  7.25:1 on `surface-1`, 6.81:1 on `surface-2`, 6.24:1 on `surface-3` and
  5.55:1 on `surface-4`. The tertiary ink is 4.11, 3.90, 3.67, 3.36 and
  2.99. §14.3 asks 4.5:1 of a disabled state that communicates
  information.
- The six rows paint on `surface-2`, `surface-1` and a transparent
  background. §14.3 declares the pair `cp.subtle.surface2` only. The unit
  adds no pair; every surface token passes by computation.
- The token block already holds `button-quiet.disabledTextColor:
  "{colors.ink-subtle}"`. No token changes, so `contracts/design` does not
  change.
- §12.3's `destructive + disabled` row is untouched.
- **Correction to A1 as it was put.** "No code changes" is not exact. Two
  rules of Network Analysis paint a disabled input and a disabled select in
  the tertiary ink on `surface-2`, 3.67:1, as today's `text_input.disabled`
  row says (`networkFlow/NetworkFlowControls.tsx`). On adoption they differ
  from Design. Recorded as F-65.

#### OS-12. Core 03 REQ-03-220: where focus goes when the inspector closes


Adopted and applied on 2026-12-26. The product does not meet it until G-43.

Answer A2. Gap G-43.

In REQ-03-220's list, replace:

> - `Esc` to close the inspector and return focus to the prior cell, after
>   higher-priority local cancellation and §13.4's grid-owned range collapse.

with:

> - `Esc` to close the inspector and return focus to the row or control it
>   was opened from, after higher-priority local cancellation and §13.4's
>   grid-owned range collapse.

What the checks found:

- Design §8.4's inspector row already says "invoking row/control after
  closing", with the active grid container as fallback, and §8.5's ladder
  says "return to eligible invoker or semantic fallback". The unit brings
  Core into line with both.
- Core 04's AC-005, AC-485 and AC-600 verify this requirement. None names
  the prior cell.
- Core 03's sentence on a collection's Escape ("Grid focus returns to the
  original semantic cell") is about a token draft and is untouched.
- Not settled by the unit: which element of an invoking row takes focus.
  Design says "row" and no more. G-43 settles it at the build, and proposes
  a Design sentence only if the build needs one.

#### OS-13. Design §8.4 and §9.4: what a focus return and a lost block size may move


Adopted and applied on 2026-12-26. Two callers of the grid adapter's focus
request leave the grid in place today, the row menu's return and the
continuity restore. The other callers, 19 by a text search, were not
classified as returns or reveals; G-43 classifies them.

Answer A4. Built in the workbook effort (§2.12 and §2.17 of its tracker).

Add to §8.4, after the paragraph that ends "obsolete requests cannot
restore focus.":

> Design contract. A focus return to a grid cell leaves the grid's scroll
> position as it is, whether or not that cell is in view. A request that
> reveals its target is not a focus return: editor activation, rejection
> recovery, correction controls, Find and keyboard navigation reveal their
> target. When the grid loses block or inline size, a focused cell that was
> in view stays in view by the least scroll.

Add to §9.4, after the paragraph that begins "Auto-resolution disclosure
remains in a compact same-sheet layout region":

> Design contract. That region sits at the block end of the work area. Its
> arrival, growth and removal move no grid row; the grid gives up block
> size at its end under §8.4.

What the checks found:

- Design uses "focus return" in §8.4 for the matrix's column and for menu
  dismissal. The new paragraph adds what a return may not move and removes
  nothing.
- The adapter focuses a cell that virtualization removed without a scroll,
  so "whether or not that cell is in view" is what is built.
- Design has no term "disclosure region"; §9.4 calls it a "compact
  same-sheet layout region", and the new paragraph refers to that.
- The second paragraph of the workbook tracker's draft said "When the grid
  loses space". The unit says "block or inline size", since an inspector
  that opens takes inline size.

#### OS-14. Design §12.5: an editor of exact-sequence text changes only the edited span


Adopted and applied on 2026-12-26.

Answer A4. Built in the workbook effort (§2.17 of its tracker).

Add to §12.5, after the paragraph that begins "Design contract.
Existing-row editor choice is driven by":

> Design contract. An editor of a field whose contract stores the exact
> code-point sequence (Core 01 REQ-01-614) submits the saved sequence with
> only the span the analyst edited replaced. Text the analyst did not
> touch, including its line endings, is submitted as saved, whatever form
> the browser's control gives it while it is edited.

What the checks found:

- Core 01 REQ-01-614 already requires the exact sequence to be stored and
  compared, "including … line endings". It binds the contract; the unit
  binds the editor.
- Design does not use "source-preserving", so the unit names the contract
  by its requirement.
- `multiline_body_v1` and `reason_note_v1` normalize line endings by their
  own rule and are outside the paragraph.

#### OS-15. Design §12.7: a pressed command keeps its place


Adopted and applied on 2026-12-26. The product does not meet the nested
case until G-45.

Answers A4 and A9. Gap G-45 builds the nested case.

Add to §12.7, after the paragraph that ends "and the body has no reading
position.":

> Design contract. While a press on an element in the body lasts, that
> element keeps its place, and the body stays where the press leaves it.
> Content that arrives, expands or collapses during the press does not
> move the element, whether it arrives in the body or in a scrollport
> nested in it.

What the checks found:

- §12.7 names focus and a reader's scroll as the two events that decide the
  reading position. A press is neither, so the paragraph adds a third rule
  and changes neither of the two.
- The body's case is built (`bdba8f636` and §2.18 of the workbook tracker).
  The nested case is not: content that arrives in a nested scrollport above
  a held control still moves the body by its height. The unit states the
  rule A9 chose, and the product does not meet its last clause until G-45.

#### OS-16. Design §7.1: what gives way in the view bar


Adopted and applied on 2026-12-26.

Answer A4. Built in the workbook effort (§2.22 of its tracker).

In the paragraph that begins "Design contract. The View bar's surface/view
group MUST take exactly", replace:

> `{layout.viewBarSavedViewInlineSize}` in base, narrow and compact desktop. Its

with:

> `{layout.viewBarSavedViewInlineSize}` in base, narrow and compact desktop
> whenever the bar's content fits at that size. Its

and add after the sentence that ends "has the same inline offset on both.":

> When the content cannot fit, as under enlarged text spacing near a band's
> least width, the bar's parts give way in this order and no control lies
> over another: the Group picker down to its least size, then the
> surface/view group. Inside the group the view's name gives way first,
> down to room for four characters, then the scope label, then the
> `Modified` mark or a status message. The group's actions control is
> never cut.

What the checks found:

- **Correction to A4 as it was put.** I said none of these rules
  contradicts adopted text. This one qualifies an adopted `MUST`: the group
  is narrower than "exactly" 15rem at 1280 px under text spacing. Design's
  three rules there (the exact group, a label on every command, no overlap)
  cannot all hold, and the build kept the last.
- The order is the one the bars row asserts at 1440 px and 1280 px under
  text spacing.
- "Four characters" is the one number in the build (`4ch`).

#### OS-17. Design §12.2 and §12.3: three paints the layer carries


Adopted and applied in part on 2026-12-26: the §12.3 row and the menu
paragraph. The `chip.conflict` row is held. Design §12.1 says its variant
matrix "is exhaustive", and its Chip row names `neutral`, `unresolved`,
`resolved`, `auto_resolved`, `dismissed`, `selected` and `disabled`; §12.2
says "Component states not listed in the matrix are invalid". A second
draft of that part, not adopted: add `conflict` to §12.1's Chip row together
with the §12.2 row below and criterion `D-AC-100`. G-57 keeps the conflict
mark as a named native exception until then.

Answer A4. Gap G-57 moves the conflict mark onto the layer.

Add to §12.3's table:

```text
| `selected + disabled` | `disabled` primary | Disabled background and text; the selected indicator or weight remains. |
```

Add to §12.2, after the component-state table:

> Design contract. A menu's surface paints `{colors.surface-1}`. That is
> the background the `menu_item.default`, `menu_item.disabled` and
> `menu_item.destructive` rows name: the item itself paints no fill at
> rest.

Add to §12.2's component-state table, with the chip rows:

```text
| `chip.conflict` | `{colors.surface-2}` | `{colors.semantic-conflict}` | `1px solid {colors.semantic-conflict}` | `{components.focus-ring.border}` | Text `Conflict` | Name from the label and its field | Opens the same-field resolver | `conditional_action_focus` | `none` | 15 |
```

What the checks found:

- The first two are what the layer paints today.
- The third is the in-cell conflict mark as it is painted today by a native
  button outside the layer: conflict border and text on `surface-2`. Its
  text is 6.31:1 on `surface-2`, computed.
- §10.8 gives a same-field conflict the locus "Cell marker and same-surface
  resolver", and the icon registry's `conflict` row allows the text
  `Conflict`. The row agrees with both.
- The last column is Precedence. By its values a lower number wins
  (`chip.disabled` 10, `chip.neutral` 60). The row takes 15, after
  `chip.disabled` and before `chip.unresolved` (20). No two chip states
  meet on the mark today, so the number is not exercised.
- Not measured: whether the layer's chip fits the 18 px the mark takes in a
  compact row. G-57 measures it before it converts the mark.

#### OS-18. Harness specification: the readings of TH-HARNESS-REQ-417


Adopted and applied on 2026-12-26. The paragraph's amendment mark gained
the date and the unit, by the harness specification's own convention.

Answer A4. Built in the workbook effort (WS-J and "Narrow the sentence").

In TH-HARNESS-REQ-417's paragraph that begins "The v5 action request",
add after the sentence that ends "and at session stop.":

> Every pointer action other than `hover`, a `resize` and a main-frame
> navigation leave the pointer at the viewport origin. The target of
> `hover` may be disabled. A response that would exceed the bound of 64
> ends the hold; it is delivered after the responses already withheld.
> `navigate` and `authenticate` end a hold before they act.

In TH-HARNESS-AC-230's pass condition, replace:

> the expired hold delivers and is reported;

with:

> the expired hold delivers and a capture taken afterwards reports
> `writes_held` false;

What the checks found:

- Each of the four sentences is a reading the requirement's own words
  support, and each has a check in the tool's tests.
- The `hover` row says the pointer stays "until the next pointer action,
  navigation or resize". The first sentence says where it goes then.
- The paragraph already says a hold ends "at `authenticate`, at a
  main-frame navigation and at session stop". The last sentence adds that
  it ends before the action, so the page that asked receives the responses.
- The criterion's phrase was left as adopted when the requirement was
  narrowed on 2026-12-24. The requirement no longer promises a report, so
  the unit gives the criterion the requirement's words.

#### OS-19. Design §8.2: what a pending cell shows


Adopted and applied on 2026-12-26. The product does not meet it until G-46.

Answer A5. Gap G-46.

In the paragraph that begins "Design contract. Cell state follows the write
and not a mounted editor.", replace:

> `dirty_or_pending` applies from local admission until authoritative acceptance,
> with or without an attached editor, and the cell shows the submitted value with
> its pending marker.

with:

> `dirty_or_pending` applies from local admission until authoritative acceptance,
> with or without an attached editor. The cell shows the submitted value with
> its pending marker wherever the client holds that value: after an editor
> commit, an inspector submission and Clear contents. After a paste, a fill
> or a tag assignment the stored value is the server's to decide, and the
> cell keeps the saved value under its pending marker until acceptance.

What the checks found:

- An editor commit already shows the submitted value. An inspector
  submission and Clear contents show the saved value today, so the product
  does not meet the new text until G-46.
- That the server decides the stored value of a paste, a fill and a tag
  assignment is taken from the workbook tracker's record of step F-6. I did
  not read those three writes again for this unit; G-46 reads them first.
- The paragraph's later sentences on `invalid` and `conflicted` cells are
  untouched.

#### OS-20. Core 03 and Design: Alt+Enter is the line break


Drafted and held on 2026-12-26; not adopted.

Answer A6. Gap G-44.

Core 03 REQ-03-218, replace:

> Multiline `Shift+Enter` MUST
> insert a newline without committing or traversing.

with:

> In a multiline editor `Alt+Enter` MUST insert a newline without
> committing or traversing; `Shift+Enter` there commits and moves as in
> every other editor.

Core 03 §2.3A, in the paragraph that begins "Ordinary Details MUST open",
replace:

> key contract under REQ-03-218, where `Shift+Enter` inserts a newline in a field
> that admits one.

with:

> key contract under REQ-03-218, where `Alt+Enter` inserts a newline in a field
> that admits one and `Shift+Enter` neither submits nor inserts.

Design §8.6, replace the row:

```text
| `Shift+Enter` | Multiline `grid_edit` | Textarea owns input. | Insert newline without traversal. | None. | No. |
```

with:

```text
| `Alt+Enter` | Multiline `grid_edit` | Textarea owns input. | Insert newline without traversal. | None. | Yes. |
```

Design §12.5, replace:

> Multiline editors use `Enter` to commit and `Shift+Enter` for a newline, including within a retained Timeline range.

with:

> Multiline editors use `Enter` to commit and `Alt+Enter` for a newline, including within a retained Timeline range.

What the checks found:

- The plan named three passages. The read found a fourth, the §12.5
  sentence.
- Design §8.6's row "`Enter` / `Shift+Enter` / `Tab` / `Shift+Tab` |
  Timeline `grid_edit`" already gives `Shift+Enter` its movement in an
  editor. With the multiline exception gone it holds in every editor, and
  the row needs no change.
- The last column becomes "Yes": a browser inserts nothing on `Alt+Enter`,
  so the editor inserts the newline and takes the key.
- **A choice inside the unit.** In the inspector's compact row there is no
  movement. Core's list of what submits an ordinary editor is closed
  (`Update`, `Ctrl/Cmd+Enter`, `Enter`), so the draft makes `Shift+Enter`
  do nothing there. The other reading is that it submits as `Enter` does;
  that would add a key to the closed list.
- **Review tool.** TH-HARNESS-REQ-417's `Key` list has no `Alt+Enter`, and
  says "a key newly assigned there takes a later interface revision". The
  seeded review cannot press the key until that revision. Browser rows can.
- No specification and no production source assigns `Alt+Enter` today.
- Core 04's AC-005 names `Shift+Enter` among keys that "work in the grid"
  and stays true.

#### OS-21. Design §12.7: `Update` sits with the unsaved change


Adopted and applied on 2026-12-26. The product does not meet it until G-47.

Answer A7. Gap G-47.

In the paragraph that begins "Design contract. An attached ordinary editor
replaces the value in its own row.", replace:

> title. The title, the dirty cue and the accepted value appear once the draft
> differs from the accepted value, and stay until it is submitted or discarded.
> Primary `Update` and `Close editor` follow the control in the same row group.

with:

> title. The title, the dirty cue, the accepted value and primary `Update`
> appear below the control once the draft differs from the accepted value, and
> stay until it is submitted or discarded. `Close editor` follows the control
> in the same row group.

What the checks found:

- The rule covers compact and narrative rows alike, so `Update` has one
  place.
- `Update` no longer shows before a draft differs. Nothing can be submitted
  then, so no command is lost; today it shows and is unavailable.
- The rows below already move when the title appears, so `Update` adds no
  second movement.
- D-AC-083's "Update and Close editor are distinct" holds. The paragraph's
  "Only Update, Ctrl/Cmd+Enter and Enter in a compact row submit" is
  untouched.
- The 77 px the control gains at the 420 px least width is arithmetic from
  the workbook tracker, not a measurement.

#### OS-22. Design §10.1, §10.5 and §10.8: the strip carries `Review recovery`


Drafted and held on 2026-12-26; not adopted.

Answer A8. Gap G-48.

§10.1, replace the paragraph:

> Design contract. When `client_txn_conflict_blocked=true`, the `Conflict` label is an entry point to the transaction-recovery panel defined in §10.5. Activating it moves focus to that panel. When a same-field resolver is the actionable conflict target, activating `Conflict` opens or focuses the first resolver by stable conflict-queue order. When overflow is the actionable target, activating `Conflict` focuses the overflow notice. The primary label remains `Conflict` in all three cases.

with:

> Design contract. While the selected secondary row's activation target lies in Recovery, the strip shows the quiet command `Review recovery` after the primary label, in every band that shows the label, and the label is text. The command is the one entry point to that target, and activating it moves focus there: the transaction-recovery panel of §10.5 when `client_txn_conflict_blocked=true`, the first resolver by stable conflict-queue order for a same-field conflict, the refused work for overflow, and the blocked edit for another terminal failure. The command does not change the primary label.

§10.1, in the label table's `Conflict` row, replace "Conflict semantic
marker and local entry point." with "Conflict semantic marker, followed by
`Review recovery`."

§10.1, in the secondary-message table, replace the activation target of
priority 3, "Overflow notice.", with "The refused work in Recovery.", and
of priority 5, "Blocking-failure notice.", with "The blocked edit in
Recovery."

§10.1, in the last paragraph, replace:

> Compact mode preserves primary status and an
> accessible secondary summary, with reduced incident-bar presence.

with:

> Compact mode preserves primary status and an
> accessible secondary summary, with reduced incident-bar presence; while
> `Review recovery` shows, it also shows the secondary message in its
> narrow form.

§10.5, replace:

> A
> visible same-surface notice remains while it is detached, including when another
> recovery item is selected; arrival never replaces that item or steals focus.

with:

> While it is detached, the status strip's statement and its `Review
> recovery` command are the visible same-surface notice, including when
> another recovery item is selected, and no work-area notice repeats them.
> Arrival never replaces that item or steals focus.

§10.8, in the `queue_overflow` row, replace "Status secondary and
same-surface overflow notice." with "Status secondary with `Review
recovery`, and the refused work in Recovery."

What the checks found:

- **The notice is adopted text, which A8 did not say.** §10.5 requires "a
  visible same-surface notice" while the panel is detached, and §10.8 names
  an overflow notice. Removing the notice changes those sentences.
- **The notice is not a repeat in every band.** In the compact band the
  strip hides its secondary message and keeps it for assistive technology
  only, so the work-area notice is the one visible statement there. The
  unit keeps a statement visible by showing the narrow form in that band
  while the command shows. Whether it fits beside the footer navigation is
  not measured; if it does not, the unit comes back.
- Core 03 REQ-03-302 requires "a visible same-surface blocking notice while
  this panel is detached" and says queue overflow "retains its required
  same-surface notice". The unit leaves Core as it is and makes the strip's
  statement that notice. Core 03's "Dismissing an overflow notice changes
  presentation only" then speaks of detaching the panel.
- Today the strip's entry point is the primary label drawn as a quiet
  button named `Open conflict recovery`, and the notice's button opens the
  Recovery list. The strip's action goes to the exact item, so nothing is
  lost with the notice.
- "Lies in Recovery" covers priorities 2, 3, 4, 5 and 7. Priorities 1 and 6
  name targets outside Recovery, an access notice and session recovery,
  each with its own command. For those the label stays the entry point, as
  built; Design was silent on it before and stays silent.
- Priority 5's "Blocking-failure notice." already disagreed with §10.8,
  which gives a refused write no notice. The unit brings the row into line.
- Below the supported minimum the strip shows the label and the command
  and no message. Whether that band shows the work-area notice today was
  not read.

#### OS-23. Harness specification: replacing named goldens


Drafted and held on 2026-12-26; not adopted.

Answer A15. Gap G-64.

TH-HARNESS-REQ-255, replace:

> Update mode MUST retain goldens that already satisfy ordinary comparison and
> replace only missing or failing captures through the reviewed candidate path.

with:

> Update mode MUST retain goldens that already satisfy ordinary comparison and
> replace only missing or failing captures through the reviewed candidate path,
> except the captures its caller names with `REPLACE`. A named capture is
> written from its fresh image through the same candidate path whether or not
> its golden satisfies ordinary comparison.

TH-HARNESS-REQ-255, in the paragraph that begins
"`browser-e2e-visual-update` MUST select only the snapshot-producing
subset", add after its first sentence:

> `REPLACE` names a file of committed golden paths under
> `apps/web/e2e/visual-goldens/`, one to a line. It does not widen the
> selection. A path that is not a golden of a selected row MUST fail as a
> usage error before any group runs.

Command input table, add:

```text
| `browser-e2e-visual-update` | `REPLACE` | `path` | no | make command line | none | omitted | `invalid` | `path_token` | file of committed golden paths, one to a line | `usage_error`, exit `2` | `value` | `argv` |
```

What the checks found:

- TH-HARNESS-REQ-056 authorizes snapshot mutation "only by
  `browser-e2e-visual-update`". The unit keeps that: the named replace is
  an input of the same command, with the same candidate directory,
  validation and atomic promotion.
- The command takes no row selection today, so a named golden is always a
  golden of a selected row unless its path is wrong.
- The row follows the form of `test-affected`'s `CHANGES`.
- "Reviewed" stays the caller's act: the strict comparison before the run
  names the captures, and the diff of the tracked images after it is the
  record. The unit adds no evidence field.
- Not read: whether an added input gives the command contract
  `cartulary.harness.command.browser_e2e_visual_update.v3` a new version.
  The unit names no version. G-64 reads that rule before it builds, and the
  unit is amended if the rule needs words here.
- The command's row in the command table describes it in prose and does not
  list inputs; it needs no change.

#### OS-25. Design §18: criteria for the units' rules


Adopted and applied on 2026-12-26 for fourteen rows: `D-AC-088` to
`D-AC-099`, `D-AC-101` and `D-AC-103`. Held: `D-AC-100` with the
`chip.conflict` row of OS-17, `D-AC-102` with OS-20 and `D-AC-104` with
OS-22. `make lint-markdown` passes with the rows; its criteria total does
not count Design's criteria.

Decision D-14. Gap G-66. Rows 096 to 104 are adopted only with the unit
each names.

Add to §18.3:

```text
| `D-AC-090` | §13.1 | Responsive geometry test | At every supported size the Network Analysis rows view shows its header row and at least three data rows at `{density.default-mode}` when the table has them; with less block size the query controls collapse to one row that names the applied query. | Fewer than three data rows shown while the table has them, or query controls that take the grid's block size when opened. |
```

Add to §18.4:

```text
| `D-AC-089` | §12.8 | Grid state review | A grid on a surface that never edits draws no interaction state and says in its accessible description that rows are read-only; a grid whose editing is withheld shows `read_only`. | An interaction-state message on a grid that never edits, or a description that omits the statement. |
| `D-AC-094` | §12.7 | Inspector state test | While a field's ordinary editor is attached, its draft, its write in flight and the outcome show at the editor and the owner contributes no attention entry; the entry appears when the editor detaches with that work unfinished. | An attention entry for an attached editor's own work, or no entry after detachment with unfinished work. |
| `D-AC-095` | §8.2 | Grid data-state test | A row block that needs refresh shows the grid's compact data state, `refreshing` while the refresh runs and `stale_error` when it fails; no row carries a stale marker of its own. | A stale marker on a row, or a failed refresh with no marker. |
```

Add to §18.5:

```text
| `D-AC-088` | §12.8 | Paged-list interaction test | A result that fits one page draws no paging command, no position and no sentence about pages; a result with another page draws Previous, Next and the position; a drawn command with no page in its direction stays in place and is unavailable; focus moves to the list when an activated command is no longer drawn. | A paging control on a one-page result, a paging command that leaves its place, or focus lost after paging. |
| `D-AC-091` | §12.1 and §12.2 | Component role review | A control that arms a tool or switches a property of the selection is a `selected` button or icon button with `aria-pressed`. | A toggle in the tab family, or a chosen toggle without `aria-pressed`. |
| `D-AC-092` | §12.5 | Form interaction test | With no file chosen the command is available; activating it sends nothing, marks the chooser invalid, shows the message as the chooser's accessible description and moves focus to the chooser; choosing a file clears the message. | A command unavailable only because no file is chosen, a submission without a file, or a live region that repeats the message. |
| `D-AC-093` | §13.2 | Header state test | The Report builder's header shows `Deck` followed by `Syncing`, `Conflict` or `Saved` in one accessible text, and the status strip's primary label does not change with the deck's state. | A save label without `Deck`, or a strip label that follows the deck. |
```

With units of this section, add to §18.3:

```text
| `D-AC-099` | §7.1 | Text-spacing geometry test | With enlarged text spacing at each band's least width, no control of the View bar lies over another and the parts give way in the stated order. | An overlap, or the actions control cut. |
```

to §18.4:

```text
| `D-AC-096` | §8.4 and §9.4 | Focus-return and layout test | A focus return to a cell leaves the grid's scroll position unchanged, with the cell in view or not; the arrival of the disclosure region moves no grid row, and a focused cell that was in view stays in view. | A scroll on a focus return, or a grid row moved by the region. |
| `D-AC-097` | §12.5 | Editor round-trip test | Editing a span of exact-sequence text submits the saved sequence with only that span replaced. | A changed code point outside the edited span, including a line ending. |
| `D-AC-098` | §12.7 | Inspector press test | Content that arrives in the body or in a nested scrollport during a press does not move the pressed element. | A pressed element that moves before release. |
| `D-AC-101` | §8.2 | Pending-cell test | With the write withheld, a cell shows the submitted value under its pending marker after an editor commit, an inspector submission and Clear contents, and the saved value after a paste, a fill and a tag assignment. | A saved value shown where the client holds the submitted one. |
| `D-AC-102` | §8.6 and §12.5 | Keyboard test | In a multiline editor `Alt+Enter` inserts a newline without committing; `Shift+Enter` commits and moves up. | A newline on `Shift+Enter`, or a commit on `Alt+Enter`. |
| `D-AC-103` | §12.7 | Attached-editor layout test | `Update` shows below the control with the unsaved change once the draft differs, and not before; `Close editor` stays in the control's row group. | `Update` in the control's line, or shown with no draft. |
| `D-AC-104` | §10.1, §10.5 and §10.8 | Status strip test | While a recovery target exists the strip shows `Review recovery` after the primary label in every band that shows the label, with a visible statement in base, narrow and compact; no work-area notice repeats it; the command opens the exact target. | A second notice, a band with the label and no command, or a command that opens the list in place of the target. |
```

and to §18.5:

```text
| `D-AC-100` | §12.2 and §12.3 | Component state review | A chosen control that is disabled takes the disabled background and text and keeps its selected cue; a menu paints its surface and an item no fill at rest; the in-cell conflict mark resolves `chip.conflict`. | A chosen and disabled control without its cue, a filled item at rest, or a conflict mark outside the control layer. |
```

What the checks found:

- The eight rules of F-64 each get one row, written from the adopted
  sentence of its unit.
- The newest criterion today is `D-AC-087`. The IDs follow it.
- OS-11 gets no row: §14.3 and `D-AC-087` already bind disabled and pointer
  contrast. OS-12, OS-18, OS-23 and OS-26 are not Design.
- Not checked: whether a tool counts Design's criteria. `make
  lint-markdown` reports a criteria total, so the adoption runs it.

#### OS-26. Core 01 and Core 04: a missing preference object is a server fault


Adopted and applied on 2026-12-26, with one consequential edit the draft
did not name: an informative comment of Appendix C said both routes "create
the preference object if absent", and now says they replace only the named
pointer of an object that already exists and never create one. The product
does not meet the unit until G-60: today a `PUT` creates a missing object.

Decision D-15. Gap G-60.

Core 01 REQ-01-150, replace:

> If the preference object does not yet exist, the route MUST create it. If it already exists, the route MUST replace only `home_sheet_ref`.

with:

> The route MUST replace only `home_sheet_ref` of that object and MUST NOT create one. A current member whose object is missing is a server fault: `GET` and `PUT` MUST fail with `500` and `error.code = internal_error` under REQ-01-229.

Core 01 REQ-01-151, replace:

> If the preference object does not yet exist, the route MUST create it. If it already exists, the route MUST replace only `default_sheet_ref`.

with:

> REQ-01-163 and REQ-01-609 create this object with the incident. The route MUST replace only `default_sheet_ref` of that object and MUST NOT create one; a missing object is a server fault and fails as REQ-01-150 states.

Core 04 AC-153, replace both occurrences of:

> creates the preference object if absent, replaces only that pointer if present,

with:

> replaces only that pointer and never creates the object,

and add to the first, after it:

> fails with `500 error.code='internal_error'` when a current member's object is missing,

What the checks found:

- REQ-01-150 already says every current membership has the object, that
  REQ-01-132, REQ-01-163 and REQ-01-609 create it, and that `GET` "MUST NOT
  fail as not found". The create clause contradicted that since OS-8.
- The incident-wide object is created by REQ-01-163 step 3 and REQ-01-609
  step 4, with the incident.
- `internal_error` is Core's registered `500` code, with the fixed envelope
  of REQ-01-229. No code is added.
- Today a member's missing object reads as `incident_not_found` (F-39).
- Not read: what `GET …/workbook-startup` (REQ-01-151.1) does when an
  object is missing. G-60 reads it before the build.
- Migration 60 gave every existing membership its object, so no data
  changes with this unit.

#### OS-29. Design §8.4: `Clear contents` is unavailable while editing is withheld

Adopted and applied on 2026-12-26, on the maintainer's "Adopt both". The
product does not meet it until G-71 is built.

Decision D-23. Gap G-71.

In the paragraph that begins "Timeline exposes a compact, keyboard-reachable
`Clear contents` view-bar action", replace:

> range and MUST NOT blur-submit authoring. An unavailable action exposes a safe
> local reason and the existing authoring/recovery path; no confirmation form is
> required for an eligible clear. Editors, native text selections, embedded controls,

with:

> range and MUST NOT blur-submit authoring. The action is unavailable while the
> grid declares the `read_only` interaction state of §12.8, and its reason is
> that state's owner label. An unavailable action exposes a safe
> local reason and the existing authoring/recovery path; no confirmation form is
> required for an eligible clear. Editors, native text selections, embedded controls,

Add to §18.4:

```text
| `D-AC-105` | §8.4 | Read-only command test | On a Timeline whose grid declares `read_only`, Clear contents is unavailable and exposes that state's owner label as its reason; on an editable Timeline it is available. | A Clear contents command that is available where nothing is writable and answers only with a refusal. |
```

Design is 0.16.0 with this unit and OS-30, under the Appendix J record
"Other surfaces OS-29 and OS-30".

What the checks found:

- The decision was put on less than Design says. I had told the maintainer
  that §8.4 speaks only of widths. The same paragraph already says "An
  unavailable action exposes a safe local reason", and the view-bar order
  of §8.3 says "Timeline Clear contents when applicable". So Design
  foresees the action being unavailable, and the unit only says when.
- The condition uses Design's own term. §12.8 says `read_only` "reports
  that editing is withheld on a surface that otherwise edits: a closed
  incident, or a role without write access". The product's two labels for
  it are "Closed, read-only" and "Read-only" (`workbookGridState.ts`).
- Core 03 §13.3.1 is untouched: the planner still rejects a selection it
  cannot clear, with a local explanation. `Delete` in the grid keeps its row
  of §8.6, "local explanation on rejection". REQ-03-220 lists the action
  and says nothing of its availability.
- Design's control table of §8.3 keeps its row for the action. Its
  "Invalid state" cell, "Existing authoring validation and recovery", is
  not contradicted.
- Core 03 §13.3.1 carries no trailer of its own, and Core 04 holds no
  criterion on the action: a search there for `Clear contents`,
  `clear_cells_v1` and Delete beside a clear finds none. Appendix J names
  the action twice, in the record of OS-19, on the pending value and not
  on availability. The other appendices and the domain document do not
  name it.
- The new sentence was scanned for the excluded words of Design §2.1, and
  none occurs. The criterion row is outside that lint.
- Found while reading, and not part of this unit (F-74): the same control
  table gives the create action "Visible only when owner behavior permits
  creation", and gives `Inspect value` and `Inspect` a disabled state with
  an explanation. The view bar draws `Add row` disabled for a viewer and
  never disables the other two. The unit follows §8.4's wording for
  `Clear contents` and leaves those three cells alone.
- Nothing was rendered or run.
- Found on the recheck before applying, 2026-12-26: Design §12.8 says a
  closed incident MUST "omit or disable every mutation entry point". The
  draft had not cited it. It agrees with the unit: the action takes the
  disabled form on a closed incident, and the unit gives a role without
  write access the same. By reading, Timeline passes the view bar its
  clear command whatever the grid's interaction state
  (`useTimelineWorkbookPresentation.tsx`), so the product meets neither
  sentence for this action.
- No earlier ledger row of Appendix J gains a later-records entry. The
  unit changes no adopted sentence, and the ledger holds no row for the
  paragraph, which entered Design on 2026-09-18.

#### OS-30. Design §12.1: a text field and a select are text inputs

Adopted and applied on 2026-12-26, on the maintainer's "Adopt both". The
product does not meet it until G-72 is built.

Decision D-24. Gap G-72.

After the paragraph "Design contract. Hover and pressed are pointer states of
a variant, not variants. §12.2 gives them.", insert:

> Design contract. A single-line text field, a multiline text field and a
> native select are instances of the Text input/editor family when they stand
> as a control of their own in a form, a bar, a panel or the inspector. Each
> takes that family's variants and, from the `text_input` rows of §12.2,
> their visual properties, accessible state, focusability and precedence. A
> select's activation chooses an option. Two editors are not instances and
> take their box from the content they edit: a grid-mode cell editor under
> §3.9, and an editor on the slide canvas under §13.2. A checkbox, a radio
> button and a file chooser are not instances of this family.

Add to §18.5:

```text
| `D-AC-106` | §12.1 | Field paint review | A single-line text field, a multiline text field and a native select that stand as controls of their own take the `text_input` rows in each state they enter. | A field that keeps the browser's default border or a paint of its own. |
```

Design is 0.16.0 with this unit and OS-29, under the Appendix J record
"Other surfaces OS-29 and OS-30".

What the checks found:

- §12.1's matrix is exhaustive, and the unit adds no family and no
  variant: it names members of a family the matrix holds.
- Neither §12.1 nor §12.2 says today what a select or a multiline field is.
  The only sentences that name a select are the editor-choice contract of
  §12.5 and a row of §8.6, both on keys and commit, and §3.9.
- §3.9 is why the grid is excepted: "The grid cell owns the outer cell box
  and border". §13.2 is why the canvas is: "tokens apply only around the
  slide". The first draft of this sentence said "outside a grid cell" only
  and would have painted the canvas editors as form fields.
- The `text_input` rows give "Edits text" as activation, which is wrong
  for a select, so the unit takes the other properties from the rows and
  states a select's activation itself.
- The unit says how a state is painted, not when a field enters it. No
  form gains a dirty or an invalid state by it.
- The typed projection under `contracts/design` holds no text-input entry
  (searched), and the five `text-input` tokens exist in the generated token
  file, so neither changes.
- The new paragraph was scanned for the excluded words of Design §2.1, and
  none occurs.
- Not measured: how many of the about 145 fields differ from the rows
  today. G-72 finds that at its goldens. Nothing was rendered or run.
- The recheck before applying, 2026-12-26, searched Design again for every
  sentence that names a text field, a select or a text input. None gives
  a field a paint of its own.

#### OS-31. Design §12.2: a control that becomes unavailable while focused keeps focus

Adopted and applied on 2026-12-26, on the maintainer's "Adopt OS-31". The
product does not meet it until parts 2 and 3 of G-41 are built, and G-72 for
fields. Decision D-25. Gap G-41, and G-72 for fields.

After the paragraph that begins "Design contract. An activation value of
`Optional action` means the component instance MAY render no action.",
and before the matrix, insert:

> Design contract. The focusability value `not_focusable` and the
> focus-indicator value `none` of a `disabled` row hold while the control
> does not hold keyboard focus. A control that enters `disabled` while it
> holds keyboard focus MUST remain focusable, MUST show
> `{components.focus-ring.border}`, MUST expose `aria-disabled=true` and
> MUST block activation until focus departs; from then its row applies in
> full. A control in `loading` is outside this rule: its row keeps it
> `tabbable` for as long as it loads.

Add to §18.4:

```text
| `D-AC-107` | §12.2 | Focus-retention test | A button that enters `loading` or `disabled` while it holds keyboard focus is still the active element afterwards, and a disabled one is no tab stop once focus has left it. | The document body as the active element after a command disables itself. |
```

Design is 0.17.0 with this unit, under the Appendix J record "Other surfaces
OS-31".

What the checks found:

- The paragraph defines a value of the matrix, as the paragraph before it
  defines `conditional_action_focus`. No row changes: the six `disabled`
  rows (`button`, `icon_button`, `text_input`, `chip`, `menu_item`, `tab`)
  keep `aria-disabled=true`, "Blocked" or "No mutation", and
  `not_focusable`.
- Design has the rule in one place today, for the browsing controls of
  §8.3: "An exhausted control remains focusable but unavailable until
  focus departs." The unit makes that sentence an instance and does not
  change it. Two more sentences agree and stay: "Controls retain focus
  through explicit loading" (§8.3) and, for the incident import in §4.5,
  "Cancel and Open expose their checking/busy state and preserve keyboard
  focus".
- Core 01, 03 and 04, the appendices and the domain document were searched
  for `aria-disabled`, "disabled control" and "not focusable"; only
  Appendix J's records name them, and none restates the rule.
- The typed projection under `contracts/design` and the contract package
  hold no focusability value (searched for `not_focusable`), so neither
  changes.
- The new paragraph was scanned for the excluded words of Design §2.1, and
  none occurs.
- The six `disabled` rows give `none` as their focus indicator, which fits
  a control that cannot hold focus. A held control does hold it, so the
  paragraph gives it the ring; the layer's stylesheet already draws the
  ring on any focused control.
- For a field the rule is met by a field that keeps its text and takes no
  edit; G-72 builds that with the field parts. A natively disabled
  `fieldset` cannot meet it for the fields inside it.
- Traced on one command, `Save profile`, in Chrome (§10.14). Not traced:
  a menu item, a tab or a chip that becomes unavailable while focused.
- The recheck before applying, 2026-12-26, read the six `disabled` rows again:
  each gives `none` as its focus indicator and `not_focusable`, so the
  paragraph's two values are the rows' own. No ledger row gains a
  later-records entry, because no adopted sentence changes. No other file
  states Design's version as current.

#### OS-32. Design §12.8: a list that appends keeps focus on its command

Drafted 2026-12-26 from the reading G-42 begins with. **Adopted and
applied 2026-12-26** on the maintainer's "Adopt OS-32", as drafted: the
paragraph is in Design §12.8, criterion `D-AC-108` in §18.5, and Design is
0.18.0, under the Appendix J record "Other surfaces OS-32". Decision D-26.
Gap G-42.

After the paragraph that begins "Design contract. A list read in pages
renders its Previous and Next commands", insert:

> Design contract. A list that appends has a command, labelled by its
> owner, that reads its next page. The command is drawn while a later page
> exists. While its page is read it is `loading` under §12.2: the rows
> already loaded stay, the command keeps keyboard focus, and rows that
> arrive never take focus. When the last page has arrived the command is
> no longer drawn, unless it holds keyboard focus; then it stays,
> `disabled` under §12.2, until focus departs. A read that fails keeps
> the loaded rows, states the failure beside the command and offers Retry
> for that read. The browsing footer of §8.3 follows this rule for each of
> its two commands, and the incident directory of §4.6 follows it.

Add to §18.5:

```text
| `D-AC-108` | §12.8 | Appending-list interaction test | On a list that appends, the command that reads the next page keeps keyboard focus through its read and no added row takes focus; after the last page the command stays, unavailable, while it holds focus and is not drawn once focus has left; a failed read keeps the loaded rows and offers Retry. | Focus on the document body or on an added row after an append, or a failed read that removes loaded rows. |
```

What the checks found:

- No adopted sentence changes. The paragraph before it ends "Lists that
  append with Load more are not read in pages", adopted with OS-3; that
  sentence stays, and the unit says what such a list does.
- Three adopted passages already say the rule for one list each, and none
  changes: the browsing footer ("Earlier rows and Load more render when
  the corresponding continuation exists, or while that control is pending
  or focused following explicit activation. An exhausted control remains
  focusable but unavailable until focus departs", and "Controls retain
  focus through explicit loading", §8.3); the incident directory
  ("Directory activity MUST NOT replace a creation draft or move focus
  away from its current control", §4.6); and the connections list
  ("Results never take focus", §12.7A). The connections list is not named
  in the new paragraph: its sentence goes on "and focus stays on the
  disclosure row", which the product reads as handing focus to that row
  when a control of the list leaves, and the unit does not settle that
  reading.
- Unit OS-31 (§12.2) gives the command its two states: `loading` keeps it
  a tab stop, and a command that becomes `disabled` while focused stays
  focusable until focus departs.
- The failure sentence agrees with §8.3 ("Continuation failure retains
  authorized rows and offers Retry for that read"), §4.6 ("pagination
  failures MUST offer local recovery without presenting a successful empty
  result") and §12.7A ("Failure offers `Retry`").
- Core 03 §14.9 says the same for the workbook's browsing commands and
  does not change: "an explicitly activated control remains present while
  pending or focused", and "An exhausted focused control remains focusable
  but unavailable until focus departs".
- Design, every Core document and appendix, the domain document and the
  harness specification were searched for "Load more", "Show more",
  "Load older" and "older entries". Beyond the passages quoted here only
  Appendix J names such a list, in the OS-3 record, and it restates no
  rule.
- The paragraph was scanned for the excluded words of Design §2.1, and
  none occurs.
- Not rendered or run. The product does not meet it until G-42 is built:
  Committed sources moves focus to the first added row when its command
  leaves, and other lists remove or relabel the command while it loads.

#### OS-33. Design §6.2 and §12.5: the type of a field's label and of a group's legend

Drafted 2026-12-27 on the maintainer's "Accept all five", in two forms. **Form
A adopted and applied 2026-12-28** on the maintainer's "Adopt form A", as
drafted: the row is in Design §6.2 and the paragraph is the last of §12.5, and
Design is 0.22.0, under the Appendix J record "Other surfaces OS-33". Form B is
not adopted. Gap G-56. The unit states no version: Design's version is read
from the file when a unit is applied, since another thread adopts into Design
at the same time. Design and Appendix J carry the adoption in the main
checkout's working tree, uncommitted, on top of Design 0.20.0 and 0.21.0,
which are uncommitted there too.

**Form A.** In the type table of §6.2, replace the row

```text
| Compact metadata | `{typography.compact-metadata}` | Constrained metadata labels and dense status summaries. |
```

with

```text
| Compact metadata | `{typography.compact-metadata}` | Constrained metadata labels, dense status summaries, the label of a field and the legend of a group of fields. |
```

After the last paragraph of §12.5, which ends "has no empty submission and is
outside this rule.", insert:

> Design contract. The label of a text field or a select, and the legend of a
> group of fields, use `{typography.compact-metadata}` in
> `{colors.ink-muted}`. A label that stands beside its control in a row of
> commands uses `{typography.button}`, as those commands do.

**Form B.** In the type table of §6.2, replace the row

```text
| Metadata and counters | `{typography.metadata}` | Badges, timestamps, row versions, counts, compact source labels. |
```

with

```text
| Metadata and counters | `{typography.metadata}` | Badges, timestamps, row versions, counts, compact source labels, the label of a field and the legend of a group of fields. |
```

and insert at the same place in §12.5:

> Design contract. The label of a text field or a select, and the legend of a
> group of fields, use `{typography.metadata}` in `{colors.ink-muted}`. A
> label that stands beside its control in a row of commands uses
> `{typography.button}`, as those commands do.

What the checks found:

- §6.2 opens "Typography MUST use the registry roles below", and no row's use
  covers the label of a form field. The nearest are "Constrained metadata
  labels" and "compact source labels". Outside the table Design names a type
  role in three sentences, and none is about a form.
- Design has no sentence on a field's label or on a group's legend. Every
  specification document was searched, white space normalized, for a legend, a
  field set, a group of fields and the type of a label; the only matches are
  in research notes and one guide.
- No typed contract restates a role's use. `contracts/design/tokens.v1.json`
  holds the roles' values, and `presentation.v2.json` does not name the role.
- **The layer draws neither form today.** Its rule for a legend and for a
  `field` label takes the size, weight and line height of the compact role and
  leaves the family and the letter spacing inherited (F-93). Form A adds the
  family, IBM Plex Sans Condensed: the face changes on every label and legend,
  those already on the layer included (Network Analysis's fields, the file
  field and the legends of the 25 groups of the three areas). Form B keeps the
  face and changes the weight from 600 to 500.
- The 116 labels that the gap converts are drawn at least four ways now:
  `labelBlockStyle` on 25 (0.84rem at weight 600 in one definition, 0.82rem at
  weight 700 in the other), `stackedLabelStyle` and `panelLabelStyle`
  (0.82rem, no weight of their own), `workbookFormFieldStackStyle` (the UI
  role) and 24 workbook labels with no style of their own. The three named
  styles that set an ink set the muted ink.
- The compact role is drawn whole in three files today, all in the workbook's
  inspector: the history's scope, the history's metadata and the feedback's
  metadata.
- The second sentence keeps the layer's `command` row. Two labels use it, both
  in the Report builder: the incident panel's kind and the canvas toolbar's
  field.
- Not stated: the label of a checkbox or a radio button, which stays default
  interface text under the `{typography.ui}` row, and a group's frame, which
  the layer draws only for a bounded group.
- The muted ink on `{colors.surface-1}` is the adopted pair
  `cp.muted.surface1`, whose contexts are "Metadata, secondary labels, and
  inspectable dismissed mention labels and markers". No pair names another
  surface under a label, and the unit adds none.
- Each quoted row and the insertion's anchor occur once in Design, in the
  working tree and at `HEAD`. The words of both forms were scanned for the
  excluded patterns of Design §2.1, and none occurs. The check is
  `check_units.py` over `units.py` in the session scratchpad: it normalizes
  white space, counts each quoted text in both copies of Design and matches
  each proposed text against the §2.1 list.
- Not rendered. My recommendation is form A, and that neither form is adopted
  before both are seen: they differ in one rule of the layer's stylesheet, and
  the first step of part B captures the same form under each.
- **Rendered, 2026-12-28.** The first step of part B captured both forms in
  the query controls and in the mapping dialog of Network Analysis, and two
  sheets of them were sent to the maintainer before the answer.
- **The recheck before applying, 2026-12-28.** Design was read as it stood in
  the main checkout, at 0.21.0. Each quoted text still occurred once. §6.2
  and §12.5 were read whole, with the `text_input.default` row of §12.2, and
  the paragraphs of Design were swept again for a legend, a field set, a
  group of fields and the type of a label: nothing new. The replaced cell is
  restated nowhere outside Design and this tracker. The words stood. Two
  readings went into the record: the paragraph binds the label of every text
  field and select, the workbook's inspector included; and it binds the role
  whole, so the face changes on the labels and legends already on the layer.

#### OS-34. Design §12.6: a menu taller than its room

Drafted 2026-12-27 on the maintainer's "Accept all five". **Adopted and
applied 2026-12-27** on the maintainer's "Yes, Adopt OS-34 and OS-35", as
drafted: the paragraph is in Design §12.6, criterion `D-AC-114` in §18.5, and
Design is 0.21.0, under the Appendix J record "Other surfaces OS-34 and
OS-35". Gap G-57, its menus.

After the paragraph of §12.6 that reads "Design contract. Menus and popovers
MUST be anchored to invoking controls, close through §8.5, and restore focus
through §8.5.", insert:

> Design contract. The surface of an open menu MUST lie inside the window and
> inside every ancestor that clips it. When its items need more block size
> than the room on the side of its control where it opens, the surface takes
> that room and the items scroll inside it; the page and the regions the menu
> lies over do not scroll. An edge of the surface that cuts items shows a band
> inside the surface, and the surface and its items keep the paint §12.2 gives
> them. The item that takes keyboard focus is brought inside the surface by
> scrolling the menu alone.

Add to §18.5, with the next free criterion number at adoption:

```text
| `D-AC-…` | §12.6 | Menu room test | In a window with less block size than a menu's items need, the open menu's box lies inside the window and inside every ancestor that clips it; each item that takes keyboard focus lies inside that box; an edge that cuts items shows its band; and the scroll positions of the page and of the regions under the menu are those from before it opened. | A menu's box that crosses an edge of the window or of a clipping ancestor, a focused item outside the box, or a page that scrolled. |
```

What the checks found:

- No adopted sentence changes. §12.6 has two paragraphs, on anchoring, closing
  and focus and on items that open nested UI, and neither speaks of a menu's
  size.
- Design speaks of a menu's place in two more passages and of its size in
  none: §4.5 keeps `Deployment administration` in the account menu at every
  band, and §7.4 says block-size pressure "MUST NOT … move the
  account/application menu". The unit moves no menu: it bounds the surface on
  the side where it opens.
- Every specification document was searched, white space normalized, for a
  sentence on a menu that scrolls, on its room or on its block size. None
  exists.
- The paragraph says what two menu surfaces do since G-25. `More views` opens
  above its control and takes the room up to the window's edge or the nearest
  clipping ancestor. The account menu opens below its control, or above when
  its items fit better there, and its panel, which holds its two menu
  elements, stays inside the window. Each scrolls inside its surface, draws a
  band at an edge that cuts items, and brings the focused item into view by
  scrolling itself alone (`shared/menuRoom.ts`, `useAccountMenuLayout.ts`).
- The other three surfaces set no limit: the Report builder's `MenuButton`,
  with seven users, the top bar's menu and the Sort menu. The product does not
  meet the paragraph for them until the menu part of G-57 is built.
- "the paint §12.2 gives them" is "A menu's surface paints
  `{colors.surface-1}`" and the `menu_item` rows. The band lies inside the
  surface's box and changes neither.
- The band's own paint is not stated. In the product it is an inset shadow of
  the ink at 45 percent. Design §3.6 has a number that controls design output
  be a token or a row of its literal registry, and the unit states no number.
- The rule is for menus. §12.6 also governs popovers, and their room is not
  stated: the saved-view popover is paged (§8.3), and Network Analysis's
  filter editor has a rule of its own in source.
- The anchor occurs once in Design, in the working tree and at `HEAD`, and the
  paragraph and the criterion hold no excluded pattern of §2.1, by the check
  named under OS-33.
- Not rendered and not run.
- **Recheck before adoption.** Four adopted passages that the draft had not
  cited were read, and the words stood. §12.6 anchors a menu to its invoking
  control, and §13.2 also offers a menu at a drop point and in a list's
  context menu: "its control" is read as what the menu is anchored to, and the
  first sentence binds every menu. The suggestion list of §13.2 is "the
  field's owned child popup" whose entries are Menu items; the unit names
  menus and does not reach it. §8.3A allows one submenu level, and a submenu's
  surface is bound as well. §3.2 says "Elevation MUST NOT encode semantic
  state"; the band is no elevation token and says only that items are cut.

#### OS-35. Design §12.1: the command of a native disclosure

Drafted 2026-12-27 from the sort of §10.24. **Adopted and applied 2026-12-27**
on the maintainer's "Yes, Adopt OS-34 and OS-35", as drafted: the paragraph is
in Design §12.1, criterion `D-AC-115` in §18.5, and Design is 0.21.0, under
the Appendix J record "Other surfaces OS-34 and OS-35". Decision D-29; gap
G-57, its disclosures.

After the paragraph of §12.1 that ends "A checkbox, a radio button and a file
chooser are not instances of this family.", insert:

> Design contract. The command that opens and closes a native disclosure is an
> instance of the Button family. It is `quiet`. In a bar that holds
> `secondary` commands it is `secondary`. From its variant's rows of §12.2 it
> takes its visual properties, pointer states, focus indicator, focusability
> and precedence, and its activation opens or closes its region. It shows the
> browser's disclosure marker before its label, and that marker is its only
> cue of open and closed. Its region takes no paint from it.

Add to §18.5, with the next free criterion number at adoption:

```text
| `D-AC-…` | §12.1 and §12.2 | Disclosure command review | The command of every native disclosure resolves the resting, hover and pressed paint of its Button variant, shows the disclosure marker before its label, and has the same paint open and closed. | A disclosure command with the browser's default paint, without its marker, or with a paint of its own for the open state. |
```

What the checks found:

- §12.1 opens "The component variant matrix below is exhaustive for required
  component families in this revision." The unit adds no family and no
  variant. As unit OS-30 did for a text field, it says which family a control
  is an instance of.
- §12.2 binds such a command already: "Pointer states MUST be declared once,
  in the shared control layer", and a component "MUST NOT set a resting
  background, foreground or border on an interactive control in a way that a
  state rule cannot override". 32 of the 37 commands have the browser's paint
  and no pointer state; three set a style of their own, and two are painted
  through a class of their parent.
- Design names a disclosure at three of the 37 places and states a paint at
  none: the record context (§7.3, "An expandable record-context block"), the
  recovery panel's completed notices (§7.4, "a collapsed Completed section")
  and the inspector's technical references (§12.7, "subordinate technical
  disclosure" and "Event disclosure"). A fourth passage, on completed
  attachment history (§11.4), is about a disclosure that is on the layer.
- Design also uses the word where the command is an ordinary button with an
  expanded state: §12.7A says so of the `Referenced by` row, and the product
  draws `Startup` of §12.4 that way. The unit says "native disclosure" and
  leaves them. Production source holds 32 `aria-expanded` attributes, on the
  buttons of menus, popovers and panels among others, and each such button has
  its family.
- The quiet row gives the button's type, the quiet padding and a least block
  size. A disclosure that is a line of small muted text today, such as
  `Reference ID` or `Technical details`, becomes a command of that size.
- "In a bar that holds `secondary` commands" is true of two of the 37, both in
  Network Analysis: `Columns` in the grid's toolbar, beside secondary
  commands, and `Advanced field filters` in the query bar, beside a primary
  and a secondary command. A class rule paints both as secondary buttons
  today. The Return control's options, on the layer already, stand beside a
  quiet command and stay quiet.
- The marker. The layer's button rule replaces the display that draws a
  marker, so a command on the part shows none unless its site restores it. Of
  the three on the part today, `Completed attachments` restores it, the Return
  control's options write the character "▾" as their label, and `Identity`
  shows nothing. With the unit the part keeps the marker itself.
- No rule in production source paints an open disclosure differently from a
  closed one, so "its only cue" removes nothing.
- §14.1 lists the states that need a cue other than colour, and the open state
  is not among them. The marker is such a cue.
- Every specification document was searched, white space normalized, for the
  summary and details elements and for a disclosure marker. Beyond the Design
  passages above nothing speaks of them.
- The anchor occurs once in Design, in the working tree and at `HEAD`, and the
  paragraph and the criterion hold no excluded pattern of §2.1, by the check
  named under OS-33.
- Not rendered. One command is drawn as the unit says today, `Completed
  attachments`. The 37 sites and the other two on the part change when G-57
  converts them, and the product does not meet the unit until then.
- **Recheck before adoption.** One adopted passage that the draft had not
  cited was read, and the words stood. §3.10 requires one outline icon family
  in the workbook shell and forbids filled icons. The marker is the browser's
  own part of a native element, as the arrow of the native select that §12.1
  admits is; it is no icon of that family and has no row in the registry of
  §3.11. A reader who counts it as an icon would want an exception named in
  §3.10, and the unit names none.

### 10.12 WS-20: the baseline, 2026-12-26

On the maintainer's "Start WS-20". Everything ran on `main@e36ebde4d`, whose
product files equal `dbc05f8d8`. The workstream changes no product file. One
browser fixture carried a recording probe while the measurements ran and is
restored byte for byte, so only this tracker differs from the commit.

#### What ran

| Check | Result |
| --- | --- |
| Selector scan | 73, 120 and 147 names in Network Analysis, the application and the Report builder. None is on no element and none is unread; one application name is read through a helper only. As in §9.32. |
| Style scan | No class rule without an element. Inline style objects: 115, 616 and 25, in the same order. |
| Marker scan | No legacy marker. Fifteen lint suppressions: eight of `useExhaustiveDependencies`, three of `noStaticElementInteractions`, and one each of `noLabelWithoutControl`, `noNoninteractiveTabindex`, `noArrayIndexKey` and `noControlCharactersInRegex`. |
| `make lint CHECK=frontend-boundary`, `make lint CHECK=frontend`, `make frontend-fallow-static` | Pass. |
| `make test-stress`, 20 repetitions under CPU load, on the Report builder's visual row (`ws20-stress-f30-20261226a`) | 17 passed, 3 failed: F-30 reproduced. |
| The same on the inspector's accessibility row (`ws20-stress-f35-20261226a`) | 20 passed: F-35 not reproduced. |
| The same on the collaboration row, twice (`ws20-stress-f40-20261226a`, `ws20-stress-f40-20261226b`) | 40 passed. The second run carried the probe, which recorded the page error of F-40 in 18 of its 20 repetitions. |
| The accessibility, stateful and functional suites with the probe (`ws20-measure-accessibility-20261226a`, `ws20-measure-stateful-20261226a`, `ws20-measure-functional-20261226a`) | Pass; 685 rows recorded. |
| A seeded review session at 1440×900, as the viewer, the account with no incident, the admin and the editor | Walked and stopped; its receipt reads closed. |
| The two goldens in which the earlier effort saw a defect | One defect is gone and one stands (F-73). |
| The traces of G-58 and G-59 | Made by two delegated readers and checked in part; see below. |

#### The three intermittent failures

- **F-30, reproduced.** Repetitions 4, 7 and 16 failed at
  `report-builder.visual.spec.ts:252`: the cover's description still read
  "Cover 1, 160 by 90 pixels at 300, 135" ten seconds after three
  `Shift+ArrowRight` presses, where the test expects 420. All three moves
  were lost each time. No trace was made; it is G-37's first step.
- **F-35, not reproduced.** Twenty of twenty passed. G-40 says what that
  does to its criterion.
- **F-40, reproduced, with its cause.** The row passes while its page
  throws. The probe recorded `RangeError: Invalid index : 4` once in each of
  18 repetitions, always with the same stack: `Array.with`, the grid
  library's row update, its editor commit and its `selectCell`, called from
  a microtask. Reading the built bundle at the stack's offsets places the
  microtask in the adapter's retained-cell effect, which reopens an editor
  whose row changed index. The library commits the editor it still holds at
  that editor's old index before it selects the new position. G-38 is
  rewritten for this cause.

#### The measuring pass of G-39

The fixture was changed for the measurement only: it appended one line for
each row, holding every console error and page error of the row's pages, to
a file outside the repository. A first probe attached its record to the
test report and gave nothing, because a passing cohort that is not visual
keeps no report.

| Measure | Result |
| --- | --- |
| Rows and files | 685 rows of 137 spec files. 142 rows in 29 files already reject runtime errors. 44 of the 179 spec files set the option; the visual suite's 23 files were not in the pass. |
| Rows that logged anything | 245, of which 182 are not gated. |
| Failed-request records, which the gate expects in every row | 642: answers 400 (43), 401 (49), 403 (15), 404 (55), 409 (70), 418 (1), 500 (51) and 503 (12), and requests that did not complete (346). |
| Refused WebSocket handshakes, also expected | 2. |
| Content-policy refusals | 8, all in gated rows of `report-builder.spec.ts` that declare them. |
| Page errors | 1: the `RangeError` of F-40, in the collaboration row. |
| Any other console error | None. |

The default would fail one row of these three suites today.

#### The walk

| Account | Walked | Seen |
| --- | --- | --- |
| Viewer | The directory, Timeline, Network Analysis, the Report builder and the six Controls panels. | Timeline states `Read-only` and disables `Add row`; `Clear contents` is offered and refuses (F-71). Network Analysis has no import command, and its query form works. The Report builder shows "No decks." and no command, which is the viewer's empty state of Design §13.2. Five Controls panels say which role their action needs; `Import workbook` does not (F-71). |
| No incident | The directory and the Profile tab of Account settings. | The directory says it is empty twice (F-72). A display name was changed with the write held and then released: "Unsaved changes.", "Saving profile. You can keep editing.", "Profile saved.", and the account button takes the new name. Focus after the save is G-41's matter. |
| Admin | Snapshots and reports, Promoted fields and Memberships. | A snapshot was created. A report failed twice with no reason shown (F-69). A promoted field was saved: "Saving promoted incident fields…", then "Saved promoted incident fields." A member's role was changed (F-70). |
| Editor | The Report builder: a new deck, a slide, the `Image` command and a held write. | `Image` opens the Incident panel on Screenshots: "This incident has no screenshots in its evidence." With a write held for 12 seconds the header reads `Deck Syncing` and the status strip `Saved`, then `Deck Saved`. That is as Design §13.2 has it: "The status strip's primary save label reports workbook work alone". |

The automated accessibility scan reported no violation on the thirteen pages
and panels whose result was read. The review listed its own `serviceWorker`
error on both Report builder pages, which is G-65's matter. What the walk
could not reach is in §10.8.

#### The traces

Two delegated readers made the traces from source; neither ran anything.

- **G-58.** Nine owners keep a list of earlier cursors, and one model
  cannot serve them without an option per owner. The gap closes unbuilt
  under D-18; §10.7 holds the result. Checked here: the seven bounds, the
  code of the one owner that changes its list before the read (F-67), both
  clause quotes, and the saved-view browser's own paging commands (F-66).
  Not read: `workbook/query/WorkbookQueryBrowser.ts`, which keeps a
  `cursors` list outside the nine.
- **G-59.** The `inspector` surface of a Timeline scalar editor is live for
  the inspector's collection inputs; three or four scalar branches behind
  it are dead. A cell's `stale` input has no source in the product (D-21).
  G-59 is rewritten. Checked here: `failedRead`, the three count lines and
  the two tests that hold the wrong plural, the one place the adapter sets
  `stale`, and Design's sentences. The dead branches and the chain of F-68
  are the reader's findings and were not checked line by line.

#### A check for each gap

| Gap | Today's check | Where the first failing check goes |
| --- | --- | --- |
| G-37 | The builder's visual row, which fails 3 of 20 runs under load; `SlideEditor.test.tsx`. | A forced-order check written from the trace, in the builder's unit or browser tests as the trace places the fault. |
| G-38 | `packages/grid-adapter/src/index.test.tsx`; no test removes rows under an open editor. The collaboration row passes while its page throws. | An adapter unit check in that file; then the gate on `collaboration.spec.ts`. |
| G-39 | The option on 44 of 179 spec files; `support/runtime/cleanup.test.ts`. | A page error seeded in one workbook row, once the default is `reject`. |
| G-40 | `workbook-inspector.a11y.spec.ts:1333`, which passes 20 of 20 today. | None can fail first by repetition. The mutation is the proof: the navigation kept folded at 1280 px. |
| G-41 | The blur guard at `AccountSecurityPanel.tsx:458` and the setup block's row. | A browser check that holds a write and reads the active element, first on `Save profile`. |
| G-42 | Each list's own rows; 21 production files hold an append command. | The new part's unit row. |
| G-43 | `timeline-grid-entry.spec.ts:153`, which asserts the return to the prior cell. | New cases in that file. |
| G-44 | None; waits for unit OS-20. | Unit rows of the Timeline keyboard model, then a browser row. |
| G-45 | `workbook-inspector-reading-position.spec.ts`. | A forced-order case in that file. |
| G-46 | `workbook-cell-departure.spec.ts`, `workbook-inspector-edit.spec.ts`, `workbook-save-status.spec.ts`. | Cases that hold the response, in the first two. |
| G-47 | `workbook-inspector-edit.spec.ts`, `workbook-inspector.visual.spec.ts`. | A geometry row in the visual file. |
| G-48 | None: no test names `Review recovery`. Waits for unit OS-22. | A browser row on the status strip. |
| G-49 | None: no check reads the view schemas for member references. Waits for unit OS-24. | A check over `contracts/view-schemas`, placed where the trace finds the schema checks. |
| G-50 | Unit rows of `accountSecurityModel.ts` and `useAccountSecurity.ts`; the `auth` browser files. The panel has no test file of its own. | Unit rows on the model, then a browser row and the Security tab's first golden. |
| G-51 | `shared/PanelHeader.test.tsx`. | A geometry check in a shell browser row. |
| G-52 | `incidentImportModel.node.test.ts`; the reference-pack model; two visual files. | Unit rows for both models. |
| G-53 | `network-flow.spec.ts:818`, the delete notice. | That row, extended to the text after the notice leaves. |
| G-54 | None asserts the roles of the two view switches (`AccountSettingsDialog.tsx:43`, `NetworkAnalysisWorkspace.tsx:679`). | An accessibility row. |
| G-55 | None on the rejected view's headers. | The header geometry check of G-13, run on that view. |
| G-56 | The lint rule `noRestrictedElements` in `biome.json`. | A seeded `fieldset` under the widened rule. |
| G-57 | Two suppressions at `useTimelineScalarRenderers.tsx:186` and `304`. | A browser check of a menu in a short window. |
| G-58 | Closed unbuilt. | None. |
| G-59 | The type lint and the dead-code gate; two browser tests hold the wrong plural. | `reference-packs.visual.spec.ts:47`, corrected first. |
| G-60 | The server's preference tests, among them `TestIncidentWorkbookPreferencesAuthorization_Integration` and `TestStoreCreateMembershipGivesTheMemberAPreferenceObject`. | Server tests that remove the object. |
| G-61 | None: nine Go files outside generated code insert into `incident_memberships` by SQL. | A seeded insert under the lint, after its owning clause is read. |
| G-62 | The backup metadata tests of `internal/modules/recovery`. | A Recovery test that restores a backup of another version. |
| G-63 | The interface-text rule of `frontend-import-boundary-check.mjs`, over three areas. | The rule widened to all of `apps/web/src`, which fails on the workbook's strings. |
| G-64 | `tools/harness/browser/tests/test-visual-promotion.mjs`. Waits for unit OS-23. | A harness row for a named passing capture. |
| G-65 | None. The walk listed the tool's own error on two pages. Waits for unit OS-28. | A contract row of the review tool. |
| G-66 | Done (§10.11). | None. |
| G-67 | None for the hook; `TimelineSupersessionEditor.test.tsx` drives the editor. Added 2026-12-26, not baselined by a run. | Unit rows for the hook: a failed `Next`, a failed `Previous`, and `Previous` again. |
| G-68 | The driver has no test file of its own; the chain was read, not run. | The reproduction in the Timeline mutation tests, which also decides whether the gap is built. |
| G-69 | `ReportingController.node.test.ts`; `reporting-releases.spec.ts`, which renders a report. A text search finds `error_summary` in no reporting browser test and nowhere under `reporting/`. | A unit row on the function that words a failed job; a browser row if the harness can fail a report job. |
| G-70 | `IncidentMembershipManagementPanel.test.tsx`, the controller's node test, and `incident-membership-management.spec.ts`. | Browser checks in that spec for where the form opens, `Save role` with the saved role, and focus after a save. |
| G-71 | Six browser files name `Clear contents`; a text search finds none that reads it as a viewer. The walk is the evidence. | A browser row as the viewer for the three sites. |
| G-72 | The layer has no field part, so its unit row covers none; the native-element rule restricts `button` only. | A seeded native `select` under the lint rule; the layer's unit row for the six states. |

#### Corrections on adding the findings, 2026-12-26

Three rows of §10.2 were corrected when the adopted text for their gaps was
read. I had recorded them from the walk and the traces without that read.

- **F-66.** The saved-view popover's own First, Previous, Next, Refresh and
  Retry are adopted text (Design §8.3 and §12.8). Only its hand-made
  pending state remains, as a site of G-41.
- **F-69.** The snapshot's identifier as text, `Cancel job` beside a
  finished job and the step count are what Design §16.5, a proposed
  companion, describes; no adopted rule speaks against them. The missing
  reason remains.
- **F-72.** The accent-yellow `Cartulary` eyebrow is the product's name,
  which Design §5.2 allows as "brand emphasis". The two double statements
  remain.

The walk's row for the account with no incident, above, still cites F-72
for the directory; that part of the finding stands.

#### Limits

- F-35 was not seen, so nothing new is known of its cause.
- The cause of F-40 is read from one stack and the built bundle. The
  forced-order unit check that G-38 starts with has not been written, so
  the order of the two steps is inferred and not yet observed.
- What the analyst sees of the editor after the exception was not looked
  at.
- The measuring pass left out the visual suite and ran each suite once.
- The walk ran at 1440×900 only and looked at no other width.
- F-66 to F-68 are read from source and not run. F-69's failure in the
  review session has no established cause.
- The traces were made by delegated readers. What was checked here is
  named with each; the rest is their reading.
- The per-gap table names files by search, not by reading each test.

### 10.13 WS-22: the run failures, 2026-12-26

On the maintainer's "Start WS-22". The four gaps are built, and every check
named below ran on the final files. No golden changed. On "Commit it" the
workstream is one commit on `main`, the commit that holds this section.

#### What is built

**G-37, a picture stays on the slide (product).**

- **Cause.** The slide kit makes a new `img` on every draw, and an `img`
  can be copied only once it has decoded. The slide view copied a pending
  picture from the picture drawn last. A cover or crop change that landed
  while that `img` was still decoding had nothing to copy, so the slide
  drew no picture until the next read answered. The editor's controls
  measure the drawn picture, so they left with it and the keys pressed in
  that time were lost.
- **Fix, in `slideViewController.ts`.** For each image block the view
  keeps the last of its pictures that could be copied, beside the picture
  drawn last, and a pending cover copies that one. A draw without a picture
  for the block ends it, so nothing shown before a withheld or unread image
  is copied later. The editor's overlay is unchanged.
- **The gap was rewritten first.** Its plan gave the controls a target from
  stored geometry. The trace showed the picture itself withdrawn, so §10.3
  was changed before the build, as the execution rules require.

**G-38, a moved editor (product).**

- **Fix, in `SemanticDataGrid.tsx`.** In the layout effect that follows a
  retained cell to its new position, the adapter closes the library's
  editor, uncommitted, before the microtask that reselects. The draft and
  the selection were already kept by the adapter and are reattached as
  before. No index is clamped and no exception is caught.
- **What the analyst saw** is now known: beside the exception, the editor
  vanished with its draft.

**G-40, the inspector row (tests).**

- **One wait, in `support/runtime/viewportBand.ts`.** It computes the band
  of the viewport width the test set, divided by the root's zoom, from the
  layout metrics the shell reads, and waits until the shell's top bar
  states that band. A page without the shell waits for nothing.
- **Where it runs.** `settledAlternative` runs it before it answers for the
  reason `responsive_presentation`, and `withPresentation` runs it before
  the observation and after the restoration. A test that asks which
  responsive presentation is on show can no longer be answered for the old
  size, and no caller changed for it.
- **The row** waits for the listed navigation at 1280 px and at 125% zoom
  and presses the section's button there. Its five size changes go through
  `viewportSettlesAt`, which sets the size and runs the wait.

**G-39, the gate (tests).**

- **No option.** `fixtures.ts` builds the gate for every row. The
  `runtimeErrors` option, its type and its default are gone.
- **Removed with it.** 44 `test.use` statements;
  `rejectUnexpectedPageErrors`, its 12 calls in 10 spec files and the 7
  hooks they left empty; `failOnUnexpectedPageError` in
  `evidence-integration.spec.ts`; the listener and its assertion in
  `timeline-range-selection.spec.ts`. The spec files were edited with the
  TypeScript parser.
- **Support tests.** The two tests of the removed check now cover request
  observation alone, and the catalog loses the title "owned page
  observations retains pageerror failure while disposing every listener and
  context". `expectConsoleErrors` on a page of a context the row does not
  own now says so.

#### What changed from the plan

- **G-37** is fixed in the slide view, not in the controls (rewritten in
  §10.3).
- **G-39** removes the option. The gap said `reject` becomes the default,
  which would have left `ignore` available to any file.
- **G-39's measuring pass of the visual suite** was not made apart. The
  suite ran with the gate on and reported nothing, which answers the same
  question.
- **G-40's sweep** became a rule in two shared helpers. What it does not
  reach is F-75.

#### What ran

| Check | Result |
| --- | --- |
| G-38 unit check, before the change | Failed: the editor was gone, with `RangeError: Invalid index : 2` |
| G-37 unit check, before the change | Failed: no pending picture |
| G-37 unit check with the rule's second half removed | Failed, as intended |
| G-37 forced key in the browser, before (`ws22-forced-g37-20261226a`) and after (`ws22-forced-g37-fixed-20261226a`) | Before: the picture and the cover's control removed for 61 ms. After: the `img` replaced by a copy, the control kept, the row passes |
| G-40 with the navigation kept folded at 1280 px (`ws22-g40-folded-20261226a`) | Failed at the wait for the listed navigation, as intended |
| G-40 with the shell learning its size late | Old row, 400 ms: failed at its first box read. Repaired row, 150 ms: passed. At 400 ms the repaired row's 60 s limit ran out in its last step, after about sixty delayed size changes |
| G-39 seeded page error (`ws22-g39-seed-20261226a`) | The row failed with `page error: seeded page error` |
| `make format`; `make generate`; `make source-check` for `generated`, `schema` and `catalog` | Pass |
| `make lint` for `types`, `frontend` and `frontend-boundary` | Pass. The first pass found the 7 emptied hooks, which were then removed |
| `make frontend-fallow-static` | Pass |
| The three unit rows whose titles changed, through `make test-slice` (`ws22-units-20261226a`, `b`, `d`) | Pass. The support row first failed on the old wording of the changed message (`c`) |
| `make browser-e2e` for `support`, `accessibility`, `stateful`, `functional` and `visual` (`ws22-suite-<suite>-20261226a`) | 16, 60, 59, 466 and 56 rows passed; 654 of them are browser rows, each run today with the gate. No golden changed |
| `make test-stress`, 20 repetitions under CPU load, for the builder's visual row, the inspector accessibility row and the collaboration row (`ws22-stress-g37`, `-g40`, `-g38-20261226a`) | 20 of 20 each. At the baseline: 17, 20 and 20 of 20, with the exception in 18 runs of the third |
| The 31 measurement rows the gate newly covers, by owner (`ws22-measure-<owner>-20261226a`) | 30 passed. `host_paste_envelope_rollback` missed its timing budget; F-76 |
| `make test-slice AFFECTED=check` over the whole change (`ws22-affected-20261226a`) | 572 rows passed |
| `make lint-markdown` | Pass |

The suites ran for a stated reason: the gate is new for the rows of 135
spec files, and no targeted row can show what those rows log.

#### Findings outside the slice

Recorded in §9.2 and not planned: F-75, size changes that return before
the shell has laid out, and F-76, the Host envelope rollback at more than
twice its budget.

#### Limits

- **G-37's criterion names the visual row.** The unit check and the forced
  key prove the order. The 20 stress runs prove only that the row no longer
  fails by chance, and the baseline's three failures in 20 make that weak
  evidence alone.
- **G-38 in the browser.** No browser row forces the order; the proof there
  is the collaboration row's 20 runs without a page error, where the
  baseline had one in 18.
- **G-40's wait reads the top bar.** A surface that takes its band from
  another source would not be waited for; none was found among the rows
  that ran.
- **The gate judges** page errors and console errors. Failed requests are
  not judged, as the gap states.
- **Not run:** `make check`, `make ci`, `make release-check`, the rows of
  `make ci` outside the affected set, and a seeded review session.
- **Source guides:** the slide view's and the grid adapter's guides each
  gained the new rule. No other guide was read for this workstream.

### 10.14 WS-23: commands that wait, first part, 2026-12-26

On the maintainer's "Start WS-23". G-41 was traced, rewritten from its trace
(§10.3) and built as far as it needs no decision. Its second and third
parts wait for decision D-25 and unit OS-31 (§10.11), and G-42 waits for
G-41. Nothing is committed, and seven goldens are not refreshed yet.

#### The trace

- **Run.** `ws23-trace-shell-20261226a`: a temporary probe in the account
  accessibility row, restored afterwards. `Save profile` held focus and was
  pressed with Enter while its request was held.
- **At the start of the request.** 6 ms after the press the command was
  natively disabled with `aria-busy="true"`. At 12 ms it received a blur
  with no related target, and the document's active element was `body`
  for as long as the request was held.
- **At its end.** `aria-busy` went back to `false` and the command stayed
  natively disabled, because the saved form had nothing to save. Tab then
  went to `Refresh profile`.
- **What it changed.** The gap kept a command focusable while its request
  runs and left native `disabled` to every other reason. On this command
  that only moves the loss to the end of the request, so G-41 now has a
  second part: a command that becomes unavailable while it holds focus
  stays focusable until focus departs. Design gives that rule to the
  browsing controls only, so the part needs D-25 and OS-31.
- **The scan.** A TypeScript-parser scan of the production `.tsx` files
  found 381 commands of the layer that take `disabled`, `aria-disabled` or
  `aria-busy`: 289 with native `disabled` (143 from an expression naming a
  pending state), 100 with a hand-written `aria-disabled` (91 of them with
  no native `disabled`, so tab stops while unavailable), and 41 with
  `aria-busy`.

#### What is built

- **The layer's `pending`** (`apps/web/src/shared/controls/controls.tsx`).
  `Button` and `IconButton` take it. A pending command carries
  `aria-busy="true"` and `aria-disabled="true"`, is never natively
  disabled whatever `disabled` says, and hears no activation: neither its
  handler nor, for a submit button, its form.
- **A type rule in place of a lint pass.** The layer's property types
  reject `aria-busy` on any of its buttons and `pending` on a menu item,
  as they already reject an inline paint. `make lint CHECK=types` is the
  check, and two `@ts-expect-error` lines in the layer's test hold it.
- **42 commands converted.** 41 hand-written `aria-busy` attributes in 24
  files became `pending` by a parser script. The compiler then found one
  more, in `WorkbookCandidateBrowsing.tsx`, where the attribute arrived
  through a spread that the scan could not see. An idle command no longer
  carries `aria-busy="false"`.
- **The saved-view browser's paging button** says `pending` and
  `disabled` and nothing else: its own ellipsis, its second
  `aria-disabled` and its click guard are gone. Its commands are
  unchanged.
- **Source guide.** The shared guide's control-layer section gained the
  rule.

#### Tests

- **New.** One unit check in the layer's file, with its title in the
  catalog. One browser check in the account accessibility row: with the
  request of `Save profile` held, the command is busy, unavailable and
  focused, and a second Enter sends nothing.
- **An idle command carries no `aria-busy`.** Seven assertions that
  expected `aria-busy="false"` now expect no attribute or no `true`: three
  unit files and `timeline-workbook.spec.ts`.
- **`Review` on an auto-resolution notice.** It was the one command that
  stayed activatable while busy: it carried `aria-busy` and nothing else,
  and its owner ignored a repeated press. A pending command is now
  unavailable at the layer, as the `loading` row's "Blocked until loading
  clears" says. Its unit test expects the press not to reach the owner,
  and its browser test expects the command focused where it expected it
  enabled.

#### What changed from the plan

- **`MenuItem` does not take `pending`.** Design has a `loading` row for
  the button and the icon button only, and no site needs one on a menu
  item.
- **No rule in the boundary lint.** The gap planned one. The type rule
  does the same with no harness change, and it sees spreads.
- **Only the sites that already declared a busy state are converted.**
  The other 143 commands that take native `disabled` from a pending state
  are not: with the second part the layer holds focus on any of them and
  no site needs reading, and without it each must be read to tell its own
  request from another reason. That is the choice D-25 makes.
- **Goldens differ, by the focus ring.** The gap expected none to differ
  because the paint of a pending command is unchanged. The command now
  keeps focus, so its ring shows.

#### What ran

| Check | Result |
| --- | --- |
| The layer's unit row before the property (`ws23-layer-before-20261226a`) | Failed on the new check |
| The same row after (`ws23-layer-after-20261226a`) | Passed |
| The account row with the layer disabling a pending command again (`ws23-shell-mutated-20261226a`) | Failed at the focus assertion: `Save profile` inactive |
| The account row on the built layer (`ws23-shell-built-20261226a`) | Passed |
| `make format`; `make generate`; `make source-check CHECK=generated` and `CHECK=catalog` | Passed |
| `make lint CHECK=types` and `CHECK=frontend`, rerun on the final files; `CHECK=frontend-boundary` | Passed |
| `make test-slice AFFECTED=check` over the change (`ws23-affected-20261226a`): 304 unit, 38 Go and 8 shell rows, no browser row | 349 passed; the `Review` notice unit row failed, and passes after its change (`ws23-notice-row-20261226a`) |
| `make browser-e2e SUITE=accessibility` and `SUITE=stateful` (`ws23-suite-…-20261226a`) | 60 and 59 rows passed |
| `make browser-e2e SUITE=functional` | 465 of 466 passed; the `Review` read row failed, and passes after its change (`ws23-review-row-20261226a`) |
| `make browser-e2e SUITE=visual` | 53 of 56 passed; three rows differ in seven captures |

The browser suites ran because the affected set held no browser row and
the change alters how 42 commands report busy and unavailable in four
areas, which a unit row cannot see in a browser. They ran before the
`Review` browser test changed; only its own row ran after.

#### The seven captures

`auth-submitting`, `auth-service-unavailable`, `auth-invalid-credentials`,
`account-settings-appearance-pending`, `incident-import-admission-pending`,
`incident-import-succeeded` and `incident-import-failed`. In each the only
difference is the focus ring on the command that was pressed: while its
request runs in three of them, and after it ended in four, where the
golden shows a command that had lost focus at the press. Six were compared
as before-and-after crops; the seventh, `incident-import-failed`, differs
in the same box as `incident-import-succeeded` and was not opened. They
are not refreshed: the second part of G-41 changes the same kind of
capture, and goldens are refreshed once per workstream. Until then three
visual rows fail on this tree.

#### Limits

- **Focus is still lost when the request ends** wherever the command is
  natively disabled afterwards. On `Save profile` that is every saved
  form. The browser check covers the held request only. The second part
  is what repairs it.
- **One area of four has a browser check.** The workbook's and the Report
  builder's converted commands already kept focus by a hand-written
  `aria-disabled`, so a check there cannot fail before the change.
  Network Analysis has commands that could; none is checked yet.
- **Not converted:** the 143 commands above, the 91 that are tab stops
  while unavailable, and the blur rule of the authenticator setup block,
  whose three commands are among the 143.
- **Five conflict commands share one busy flag** and all show the pending
  marker while one of them submits
  (`WorkbookSameFieldConflictResolver.tsx`). They did so before; the
  conversion keeps it.
- **A press that starts on another event.** The layer ignores a click on
  a pending command. A site that acts on pointer-down or key-down of its
  own would still act; none of the 42 was read for that.
- **Fields** are not touched. G-72 builds their half.
- **Not run:** `make check`, `make ci`, `make release-check`, a seeded
  review session, and the browser suites after the last test change.
- **G-42** is not started.

#### Findings outside the slice

- F-77: a pending command is painted with the disabled row, never with
  Design's loading row. Recorded in §9.2, not planned.

### 10.15 WS-23: commands that wait, second part, 2026-12-26

On the maintainer's "Adopt OS-31". Parts 2 to 4 of G-41 are built on the
adopted unit. G-42 is not built: reading the adopted text for it changed
its remediation, which now waits for decision D-26 and unit OS-32
(§10.11). Nothing is committed, and twelve goldens are not refreshed yet.

#### What is built

- **The layer's unavailable state.** `disabled` on a `Button`,
  `IconButton`, `Tab`, `MenuItem` or `Chip` disables the control natively,
  so it is no tab stop, unless it holds keyboard focus; then it stays
  focusable with `aria-disabled="true"` and a press ignored until focus
  departs ([controls.tsx](../../apps/web/src/shared/controls/controls.tsx)).
  The control tracks focus from its own focus and blur events. A blur that
  leaves the document's active element on the control (the window lost
  focus) does not end the hold. Focus that departs with no blur event, as
  when the control is moved in the document, ends it after the next
  commit.
- **The type rule.** The layer's property types forbid `aria-disabled` as
  they forbid `aria-busy`, so `make lint CHECK=types` rejects a
  hand-written one.
- **The conversion.** 99 commands in 37 production files that wrote
  `aria-disabled` by hand now say `disabled`; a TypeScript-parser script
  made the edit, and 49 click guards that only repeated the unavailable
  condition were removed with it. Four guards that test more than that
  condition stay.
- **A panel's Refresh says `pending` for its own read.** In the
  deployment audit, the membership audit, Memberships, Promoted fields and
  the workbook preferences panel the conversion had written the read into
  `disabled`. In four of the five (not Memberships) that command is where
  the panel sends focus, and a natively disabled command cannot take it;
  `pending` keeps the command focusable while it loads, as Design's
  `loading` rows say.
- **Focus returns that met an unavailable target.** Four places handed
  focus to a command that the old form kept focusable while unavailable:
  - Promoted fields: `Use this version` moved focus to
    `Save promoted fields` before the reviewed draft made it available.
    The review is now committed first (`flushSync`), then focus moves.
  - Record history: after a recovery `Retry` read the last page, focus
    moved to `Load older entries`, which has nothing left to read. Focus
    now stays on the recovery command, which was already built to stay
    under the name `Older entries loaded` until focus departs.
  - Timeline tag cell: the focus owed to a neighbouring chip after a
    removal waits until the record's change has settled, because the
    chips are unavailable until then.
  - Deployment audit: covered by `pending` above.
- **Overlay navigation.** The option `reachUnavailableItems` of
  [useRegisteredOverlayNavigation.ts](../../apps/web/src/shared/useRegisteredOverlayNavigation.ts)
  is removed with its only user, the Report builder's menus. That menu now
  takes its keys on the list through the hook's existing
  `onOverlayKeyDown`, so Escape and the arrows still answer after a
  pointer press on an unavailable item leaves focus on the list.
- **The authenticator setup block's blur rule is deleted** (part 4): a
  blur from its block now always means the analyst left it.
- **The guide.** The control layer's entry in
  [the shared guide](../../apps/web/src/shared/README.md) states both
  states and the hold.

#### What changed for the analyst

These follow from the adopted text and are stated here because each is
visible:

- **A pressed command keeps focus where focus used to move on.**
  Criterion `D-AC-107` says the command "is still the active element
  afterwards". Five places sent focus to a neighbour when the pressed
  command became unavailable, and no longer do: a column's `Move earlier`
  or `Move later` at an end of the order, a sort's move at an end,
  `Freeze through this column`, `Mark reviewed` in the row menu when
  another session reviews the record, and `Previous` or `Next` of the
  saved-view browser at an end. In each the command stays focused and
  unavailable, and Tab or the arrows go on from its place. A destination
  a site chooses for its own reason stays, such as `Unfreeze columns`
  handing focus to `Freeze through this column`.
- **About 91 commands leave the tab order while unavailable**, as Design's
  `not_focusable` says. They were tab stops before. Among them: the
  browsing footer's `Refresh` and `Load more` while another read runs,
  `Save promoted fields` on an unchanged form, and `Next` on a last page.
- **`Refresh` shows the pending marker while its list is read**, the
  first read included, in Memberships, the membership audit, Promoted
  fields and the workbook preferences panel. It was unavailable and
  unmarked there before. The deployment audit's `Refresh` shows it only
  for a read of the refresh kind and stays available during the first
  read, as before; the five panels are not made uniform.
- **The Report builder's menus and ribbon.** The arrow keys pass over an
  item that cannot apply, and an unavailable ribbon command such as `Undo`
  with nothing to undo is no tab stop. Both were reachable before, by a
  comment that cited Design §13.2 ("An action that cannot apply at the
  moment stays listed and is announced as unavailable"). The items stay
  listed and announced; Design's `menu_item.disabled` row gives
  `not_focusable`. Keeping them reachable needs a Design unit.

#### Tests

- **Unit:** the layer's row gained the hold, the release on blur, the
  release with no blur event and the type rule. 24 unit test files
  changed: the assertions that expected `aria-disabled="false"` now
  expect no attribute (32 lines across the unit and browser tests), and
  the passages that focused or reached an unavailable command were
  restated to the rule.
- **Browser:** 21 spec files changed. New checks:
  - shell: `Save profile` keeps focus while its request is held and after
    it ends, and is no tab stop once focus has left
    (`account.a11y.spec.ts`);
  - shell: after `Use this version`, `Save promoted fields` has focus
    (`incident-administration.a11y.spec.ts`);
  - workbook: `Load older entries` is busy and focused while its read is
    held; a column move at an end keeps focus and is natively disabled
    once focus has left; a sort move at an end keeps focus and the arrow
    keys go on from it; the row menu's `Mark reviewed` keeps focus when it
    becomes unavailable;
  - Network Analysis: `Next bucket` at the last bucket keeps focus and is
    natively disabled once focus has left;
  - Report builder: `Undo` pressed until nothing is left keeps focus and
    is no tab stop afterwards; a pointer press on an unavailable menu
    item changes nothing and Escape still closes the menu.
- **Proved by switching the change off or by a run before it:** the hold
  (unit row and `Save profile`, before OS-31's build); the release with
  no blur event (layer row fails with the healing switched off, run
  `ws23-heal-off-20261226a`); `Save promoted fields` after
  `Use this version` (run `ws23-before-meta-20261226a` fails); the
  recovery command after the last page (run
  `ws23-before-histunit-20261226a` fails).
- **Read one by one:** twelve browser rows failed in the first pass of
  the suites, and each was read against Design. Seven were tests written
  to the old form. Five showed a focus return that met an unavailable
  target: the deployment audit row and the four record history rows.

#### What ran

The suites ran because the change alters what `disabled` means on every
command of the layer, which no targeted row covers.

| Check | Run | Result |
| --- | --- | --- |
| Affected rows of the whole change | `ws23-affected-20261226d` | 664 pass |
| Accessibility suite | `ws23-g41-accessibility-20261226b` | 60 pass |
| Stateful suite | `ws23-g41-stateful-20261226b` | 59 pass |
| Support suite | `ws23-g41-support-20261226b` | 16 pass |
| Functional suite | `ws23-g41-functional-20261226b` | 466 pass |
| Visual suite | `ws23-g41-visual-20261226b` | 50 pass; 6 fail on the twelve captures below |
| `make format`; `make lint CHECK=types`, `frontend`, `frontend-boundary` | | Pass |
| `make source-check CHECK=generated`, `CHECK=catalog` | | Pass, after the last catalog change |
| `make lint-markdown` | | Pass |

The first pass of the five suites, before the repairs, failed twelve rows
outside the visual suite (runs `ws23-g41-<suite>-20261226a`); the second
pass above is on the repaired tree.

#### The twelve captures

Six visual rows fail on twelve captures. Each was measured, and its
difference lies in one command's box and nowhere else:

- **Seven of the first part** (`auth-submitting`,
  `auth-service-unavailable`, `auth-invalid-credentials`,
  `account-settings-appearance-pending`,
  `incident-import-admission-pending`, `incident-import-succeeded`,
  `incident-import-failed`): the pressed command keeps its focus ring.
- **Two of the same kind:** `account-settings-appearance-conflict` and
  `account-settings-appearance-recovery`, where `Save appearance` shows
  the ring it keeps after the press.
- **Three loading captures:** `membership-management-loading`,
  `membership-audit-loading` and `metadata-loading`, where `Refresh`
  shows the pending marker during the panel's first read.

A thirteenth, `administrative-audit-empty`, differed in the first pass
because focus no longer reached `Refresh`; it passes again with the
repair. The goldens are not refreshed: G-42 changes captures of the same
kind, and goldens are refreshed once per workstream. Until then the six
rows fail on this tree. (Refreshed with G-42, §10.16.)

#### Limits

- **G-41's criterion is met in part.** It asks for a browser check with a
  held request in each of four areas that fails before the change. The
  shell has one (`Save profile`). The workbook's held-request check
  (`Load older entries`) passes before the change too, because that
  command kept focus by a hand-written `aria-disabled`. Network Analysis
  and the Report builder have no check with a held request: their
  checks cover the unavailable state, which does fail before the change.
  The Report builder's commands that lost focus on their own request are
  the drawer's `Load more` commands, which G-42 converts. Network
  Analysis has several, among them `Import NetFlow CSV` and the mapping
  dialog's `Preview`; a check on one needs a file import in the row.
- **A shared busy flag stays `disabled`.** Where one flag covers several
  commands, such as a dialog's `busy`, the site cannot tell whose request
  runs, so no command there says `pending`. The pressed one keeps focus by
  the hold; it carries no `aria-busy`.
- **Read, not proved:** the code named in F-78.
- **Not checked in a browser:** the candidate chooser's unavailable
  option, which is natively disabled under an input that keeps focus; a
  tab or a chip that becomes unavailable while focused.
- **F-77 stands:** a pending command is still painted as disabled.
- **Fields** are not touched. G-72 builds their half.
- **Not run:** `make check`, `make ci`, `make release-check`, a seeded
  review session.

#### Findings outside the slice

- F-78: code that restores a focus the browser dropped from a natively
  disabled command can no longer be reached for a command of the layer.
  Recorded in §9.2, not planned.

### 10.16 WS-23: one part appends, 2026-12-26

On the maintainer's "Adopt OS-32". G-42 is built on the adopted unit, and
the workstream's goldens are refreshed once. On "Commit WS-23" the whole
workstream (§10.14 to this section) is one commit on `main`, the commit
that holds this section.

#### What is built

- **The part.** `ListAppend`
  ([ListAppend.tsx](../../apps/web/src/shared/ListAppend.tsx)) draws the
  one command of a list that appends. The owner gives its label, whether a
  later page exists, whether its page is being read and, where it has one,
  another reason the command is unavailable. The command is one element
  for its whole life. It is drawn while a later page exists and says
  `pending` while its page is read. After the last page it is drawn only
  while it holds keyboard focus, and is then unavailable. Nothing in the
  part moves focus.
- **A failed read.** An owner that passes the failure has its statement
  drawn before the command, and the same command becomes the retry of
  that read under the name `Retry`. A failure therefore moves no focus
  either.
- **One meaning of "holds keyboard focus".** The hold of G-41 tracked
  focus inside the layer's button. That tracking is now the layer's hook
  `useHoldsFocus`, and the part reads it too.
- **The seventeen sites use the part**, and no production file outside it
  draws an appending command:
  - shell: the incident directory, reference packs, reports and the users
    list;
  - imports: Committed sources;
  - Report builder: the deck list, past exports, the Incident panel and
    the screenshot picker;
  - workbook: the browsing footer's `Load more`, record history,
    Referenced by, a Note's associations, the two indicator lists, the
    Decision chooser and the Party chooser.
- **State that tells an appending read from another read.** Four owners
  had one flag for every read of the list, so the command could not say
  `pending` for its own: the reports controller now names the read
  (`releasesRead` in place of `releasesBusy`), and the Decision
  candidates, the Party candidates and a Note's association list carry
  `appending`.
- **Focus moves to an added row are removed** at Committed sources, the
  deck list and the screenshot picker, with the tab stop and the
  attribute that only the picker's move used.
- **Record history holds the pressed command in place.** The panel kept
  `Load older entries` where it was while older entries arrived above it.
  That command can now leave with the last page, so the panel keeps the
  pressed command instead: `Load older entries`, or the recovery command
  that reads for it
  ([useWorkbookHistoryReadContinuity.ts](../../apps/web/src/workbook/inspector/useWorkbookHistoryReadContinuity.ts)).
- **The guides.** The shared guide names the part, its test and the hook;
  the imports guide says Committed sources appends through the part.

#### What changed for the analyst

Each follows from the adopted paragraph and is visible:

- **No added row takes focus.** After a page arrives, focus is on the
  command at every list. Committed sources and the screenshot picker
  moved it to the first added row at the last page, and the deck list
  after every page.
- **After the last page the command stays, unavailable, while it holds
  focus,** and is not drawn once focus has left. Most lists removed it
  with the last page while it held focus.
- **An exhausted command is no longer drawn at rest.** The users list
  drew `Load more users`, disabled, with no later page, and record
  history drew `Load older entries`, disabled, once a second page had
  been read. Neither is drawn now unless it holds focus.
- **The two indicator lists keep their command through its read.** It
  left at the press before.
- **The command shows the pending marker for its own read** at every
  list. The Report builder's three drawer lists keep the label
  `Show more` in place of "Loading…".
- **After a failed read the command reads `Retry`** at Committed sources,
  past exports, the Incident panel, the screenshot picker and Referenced
  by. At the first four it kept its own name before, and the drawer
  lists' outage sentence now names `Retry` where it named `Show more`. At
  Referenced by `Retry` was a second command, and pressing it handed focus
  to the disclosure row; it is now the same element and keeps focus.

#### Tests

- **Unit:** the new row
  `web.application.regression.list_append_keeps_its_command_through_the_read`
  holds six checks of the part: drawn while a later page exists; busy,
  inert and focused during its read; kept after the last page only while
  focused; kept while pending without focus; the retry of a failed read
  beside the owner's statement; unavailable for the owner's other reason.
  Five test files were restated to the rule: Committed sources, the deck
  list, the screenshot picker, past exports and record history. Two
  catalog titles changed with them.
- **Browser, one list in each area:**
  - Report builder, the deck list (`report-builder.a11y.spec.ts`): with
    three decks read one a page, a pointer press and then Enter each add
    a deck and leave focus on `Show more`; after the last page it is
    unavailable, and it is not drawn after Shift+Tab.
  - imports, Committed sources (`import-assistant.spec.ts`): the same
    with three sources.
  - shell, reference packs (`reference-pack.spec.ts`): Enter adds a page
    and leaves `Load more` focused and available; a pointer press whose
    read is held leaves it focused and busy.
  - workbook, record history (`history-browsing.spec.ts`, four surfaces):
    a pointer press that reads the last page leaves `Load older entries`
    focused and unavailable, and it is not drawn after Shift+Tab; after a
    recovery `Retry` reads the last page the command is not drawn and
    `Retry` keeps focus and its place. The footer's existing rows already
    find `Load more` focused after a read and gone once focus has left;
    they now run through the part.
- **Real pages, not made-up ones:** in the Report builder and imports
  rows an owned route adds `limit=1` to the list request, so the server
  pages its own rows.
- **Proved by switching the change off or by a run before it:**
  - the part's row fails before the part exists
    (`ws23-g42-before-part-20261226a`) and with its focus hold off
    (`ws23-g42-hold-off-20261226a`);
  - the four area rows fail with the part's hold and busy mark off (runs
    `ws23-g42-m-rev`, `-m-ref`, `-m-rc` and `-m-imp`, each
    `-20261226a`), each at an assertion this gap added or, for record
    history, at the busy mark of G-41;
  - three of the five record history rows fail before the panel holds the
    pressed command: `Retry` moved 48 px
    (`ws23-g42-b-rev-20261226a`);
  - the five restated unit tests held the opposite assertion and failed
    on the built tree (`ws23-g42-affected-20261226a`: 660 pass, 5 fail).

#### What ran

The suites ran because the change converts seventeen lists in every area
and moves the layer's focus tracking, which every command uses, into a
hook; targeted rows cover that only where a test appends.

| Check | Run | Result |
| --- | --- | --- |
| Affected rows of the whole change | `ws23-g42-affected-20261226b` | 666 pass |
| Accessibility suite | `ws23-g42-accessibility-20261226a` | 60 pass |
| Stateful suite | `ws23-g42-stateful-20261226a` | 59 pass |
| Support suite | `ws23-g42-support-20261226a` | 16 pass |
| Functional suite | `ws23-g42-functional-20261226a` | 466 pass |
| Visual suite before the refresh | `ws23-g42-visual-20261226a` | 49 pass; 7 fail on the thirteen captures below |
| Golden refresh | `ws23-g42-visual-update-20261226a` | Thirteen goldens replaced, no other |
| Visual suite, two ordinary passes | `ws23-g42-visual-pass1-20261226a`, `-pass2-` | 56 pass, twice |
| Visual fixture registry row | `ws23-g42-registry-20261226a` | Pass |
| `make format`; `make lint CHECK=types`, `frontend`, `frontend-boundary`; `make frontend-fallow-static` | | Pass |
| `make source-check CHECK=catalog`, `generated`, `schema` | | Pass, after the refresh |
| `make lint-markdown` | | Pass |

#### The thirteen captures

- **Twelve are those of §10.15.** Each was compared with the image that
  section reviewed: ten are identical, `auth-service-unavailable` differs
  from it in one pixel by 3 levels of 255, and `metadata-loading` in 50
  pixels by at most 2.
- **`account-menu-deployment-root` is new.** The users list behind the
  menu no longer draws the disabled `Load more users`, and its panel is
  shorter by that row. Nothing else differs.

The goldens were copied first, the refresh replaced those thirteen files
and no other, with their entries in the golden manifest, and both ordinary
passes after it pass.

#### Limits

- **G-42's browser criterion is met in part.** It asks that a row append
  by pointer and by key in each area and find the command focused after
  each read. The Report builder and imports rows do all of it, with the
  last page and the departure. The shell row covers a page arriving by
  key and a held read by pointer, not the last page. The record history
  row covers a held read by key and the last page by pointer; the footer
  rows cover the rest for the workbook.
- **One list in each area has a browser check.** The others rest on the
  part's unit row and on the tests that already press their command. No
  test presses a Note's `Load more`, so its `appending` state is read and
  not run.
- **Twelve lists pass no failure.** The four shell lists, the deck list,
  the footer, record history, a Note's associations, the two indicator
  lists and the two choosers state a failed read in their own place and
  keep the recovery they had. Their command does not become `Retry`.
- **The footer's other commands** (`Earlier rows`, `Refresh`, `Retry`)
  keep the footer's own focus retention. Its retention for `Load more`
  ended when the browser's focus epoch changed; the part's ends when
  focus leaves. No row was written for that difference.
- **Referenced by** follows the paragraph, which names only the footer
  and the directory beside "a list that appends".
- **Not examined:** why `metadata-loading` differs by up to 2 levels in
  50 edge pixels between two runs of the same tree.
- **F-77 and F-78 stand.**
- **Not run:** `make check`, `make ci`, `make release-check`, a seeded
  review session.

#### The checkout

Since about 21:14 on 2026-12-26 this checkout also holds uncommitted
specification edits of another session's effort, the Report builder
authoring libraries: `docs/report-composition-nlspec.md`, Core 04, and
passages of Design and Appendix J that sit beside this workstream's OS-31
and OS-32 text. Design's front matter reads 0.19.1 by them; this
workstream's adoption ends at 0.18.0. They were not changed and are no
part of WS-23. A commit of WS-23 takes this workstream's passages of
Design and Appendix J and leaves theirs. The commit that holds this
section does so: its Design reads 0.18.0, and each of the two files in it
equals the copy taken before OS-32 plus that unit's text.

#### Findings outside the slice

None.

### 10.17 WS-24: the inspector's return and nested scrollports, 2026-12-27

On the maintainer's "Start WS-24". G-43 and G-45 are built. G-44, the key
for a line break, is not started: it waits for unit OS-20, which is drafted
and held. On "Commit ws-24" the two built gaps are one commit on `main`,
the commit that holds this section.

#### What the traces changed

- **G-43 is rewritten in §10.3.** The return had three mechanisms and no
  owner, and the first form of the gap named a fallback that Design §8.5
  does not give ("the active cell") and sent the conflict resolver's return
  through the inspector's owner, which it is not a case of.
- **A control that the grid draws cannot be held as the invoker.** Two
  probes on Hosts at 1280 px showed it (`ws24-hosts-probe-20261226b`,
  `ws24-hosts-probe-20261226c`):
  - when the inspector opens beside the grid, the grid narrows from 1278 px
    to 858 px and stops drawing the column of the row's `Inspect` command,
    so the command that was pressed leaves the page;
  - when the inspector closes, the grid widens, its scroll offset is
    clamped (1706 to 1286) and it draws that cell again a moment later. A
    return that had put focus on the command, drawn at that instant, lost
    it to the document body.
  The owner therefore never holds an element of the grid. It holds the
  cell, and the grid, which keeps a cell's focus through its own redraws,
  makes the return. A grid control returns as itself only where an owner
  can find it again when the return is made: Timeline's element registry
  does that for a collection trigger, as it did before.
- **The suites corrected two of my readings.** The first build left focus
  alone whenever it was live somewhere else at the close, and returned a
  `+N` collection trigger's Inspector to the trigger's cell. Three rows
  failed on that (`ws24-accessibility-20261227a`,
  `ws24-functional-20261227a`):
  - Core 03 REQ-03-220 makes `Esc` a close and a return, wherever the key
    is pressed. `Esc` is now a dismissal that the owner is told of; only a
    close by a control that remains leaves focus where it is.
  - The trigger was already found again by its key at the return. That is
    kept, so the trigger takes focus back as before.
  The third row expected the active cell after an Inspector that the view
  bar had opened; it now expects the view bar's control.
- **G-45 covers every held element.** Built first for the pressed element
  alone, it left the body's own restore working against the nested
  scrollport. The rule now holds for a pressed, a placed, a focused and a
  reading element alike.

#### What is built

- **G-45.** The owner of the inspector's reading position
  ([workbookInspectorReadingPosition.ts](../../apps/web/src/workbook/layout/workbookInspectorReadingPosition.ts))
  records a held element's place in every scrollport between it and the
  body. When the content changes, each nested scrollport first takes its
  own drift, and the body takes only what is left.
- **G-43, the owner.** `useWorkbookInspectorReturn`
  ([useWorkbookInspectorReturn.ts](../../apps/web/src/workbook/inspector/useWorkbookInspectorReturn.ts))
  records what an inspector is invoked from and returns there once, at
  the close. The layout calls it when the inspector's region opens and
  closes, on every surface.
- **G-43, the grid return.** `returnWorkbookGridFocus`
  ([returnWorkbookGridFocus.ts](../../apps/web/src/workbook/continuity/returnWorkbookGridFocus.ts))
  is Timeline's row-menu return made a function: the cell, the row's first
  presented field, the grid, then the shell, with the grid's scroll left
  as it is, and giving way to the analyst's next press, key or focus move.
  The row menu and the inspector's owner both use it.
- **G-43, the invocations.** On Timeline every opening command is an
  invocation, the row menu declares the cell it was opened on, and a
  collection trigger declares its cell and itself, read from the element
  registry when the return is made. An entity row's
  `Inspect` command is an invocation also while the inspector is open.
  Hosts, the other entity surfaces, the generic surfaces and Assessments
  declare nothing else: the owner reads keyboard focus when the region
  opens.
- **The conflict resolver's return** asks the grid to stay where it is,
  in place of revealing the cell and writing the earlier scroll position
  back. It keeps its own rules for giving way and does not use the owner.
- **Removed:** the continuity tokens and their capture sites on three
  surfaces; Timeline's three return paths and the focus move in its
  `Esc` handler; the layout's own record of the focused element; the
  inspector coordinator's focus port, `completeAction` and the
  `restoreFocus` option of `close`; the continuity port's `capture` and
  `restore` with the grid driver's viewport snapshot; the element
  registry's `restoreCollectionReturnFocus`; the inspector model's
  `action_completed` cause, which only `completeAction` raised.

#### What changed for the analyst

- **Timeline.** Closing the Inspector returns focus to what it was opened
  from: the cell of the row whose menu opened it, which becomes the
  active cell; the view bar's Inspector control; a `+N` collection
  trigger, or its cell once the trigger is no longer drawn. Before, a
  menu or the view bar returned to the active cell, whichever row that
  was.
- **Hosts and the other surfaces.** An inspector opened from the view bar
  returns to that control. One opened from a row's `Inspect` command
  returns to that row's cell, in the field the analyst was in or the
  row's first field. The grid's scroll position is no longer written back
  to where it was when the inspector opened.
- **`Esc` pressed outside the Timeline Inspector** closes it and returns
  focus to what it was opened from. Before, it moved focus to the active
  cell and scrolled the grid to it.
- **A close by a control that remains** leaves focus on that control:
  closing the inspector with the view bar's control keeps focus there.
- **After a resolved conflict** focus returns to the conflicted cell with
  the grid where it is.

#### Readings of mine

Adopted text says "the row or control it was opened from" and no more.
These readings are built and are the maintainer's to confirm or change:

- **Where the inspector follows the grid's active cell** (Hosts, the
  other entity surfaces, the generic surfaces, Assessments), an active
  cell that moved after the invocation is the row the inspector was last
  opened from, and the return goes there.
- **Movement inside the inspector is no invocation.** A command in the
  inspector that gives it another subject keeps the invoker.
- **A grid control stands for its cell** unless its owner can find it
  again. An entity row's `Inspect` command returns to its row's cell.
- **`Esc` returns from anywhere; a pressed control keeps focus.** `Esc`
  is Core's close and return. A close by a control that stays on screen
  leaves focus on that control, by the press rule of Design §12.7 and
  §8.4.
- **A consequence on Timeline.** Its Inspector keeps its row while the
  analyst moves in the grid, and `Esc` pressed in a cell beside it closes
  it. Focus then goes to what opened the Inspector: another row's cell,
  which becomes the active cell, or the view bar's control. Before, focus
  stayed on the active cell. F-80 records the handler behind it.

#### Tests

- **Unit, the owner** (new row
  `web.workbook.regression.useworkbookinspectorreturn_suite`, three
  titles): a control outside the grid, a cell through the grid, the row
  of a control the grid draws, a declared grid control that is found
  again and one that is gone, the ladder, a declaration, focus put
  elsewhere, a dismissal that covers one close and ends at the next
  invocation, a coordinated close, a row command pressed while open, and
  an active cell that moved.
- **Unit, restated to the rule:** the continuity port, the inspector
  coordinator and model, the entity inspector's editing, Timeline's
  element registry, composition lifecycle, feature controller and
  mention actions, and the conflict resolver's return, which now expects
  the request that leaves the grid in place. Six catalog titles changed, the
  continuity port's token title went with its test, and one row is new.
- **Browser, Timeline**
  (`module.timeline.browser.inspector_close_keeps_viewport`): the view
  bar's control takes focus back; row B's menu, then the close command
  and then `Esc`, each leave focus on B's cell with the grid's scroll
  unchanged; with the invoking row deleted while the Inspector is open,
  focus goes to the grid.
- **Browser, Hosts**
  (`module.workbook.browser.entity_inspector_reading_position_preview`):
  at the adjacent and the overlay width a row's `Inspect` command
  returns to its row's cell and the view bar's control to itself;
  `Inspect` pressed on another row while the inspector is open returns
  to that row; a command in a scrollport nested in the body keeps its
  place while content arrives above it (G-45); the surface pivot is
  pressed under the forced order of the press rule and still navigates.
- **Browser, restated:** the inspector accessibility row expected the
  active cell after an Inspector that the view bar had opened and now
  expects the view bar's control.
- **Proved by a run before the change or by switching it off:**
  - the Timeline row fails on the committed code
    (`ws24-g43-before-20261226a`) and with each of three parts off: no
    control returned, the active cell returned, no grid rung
    (`ws24-g43-m1`, `-m2`, `-m3`, each `-20261226b`);
  - the Hosts row fails without the row command's invocation and with a
    grid-drawn button held as an element (`ws24-g43-m4-20261226b`,
    `-m5-`);
  - the nested check fails with the nested places off
    (`ws24-g45-off-20261226a`);
  - the owner's unit row fails with the dismissal off, with a declared
    control ignored, and with a dismissal that outlives an invocation
    (`ws24-g43-m6`, `-m7`, `-m8`, each `-20261227a`);
  - two existing browser rows fail on the first build:
    `web.design.browser.workbook_responsive_frame_geometry_e78e1d1ac3`
    without the dismissal and
    `module.timeline.browser.collection_chips_disclose_exact_members_without_9dfb945466`
    without the trigger's own return (`ws24-functional-20261227a`).
  Every mutated file was restored from its copy and compared.

#### What ran

The suites ran because the layout of every workbook surface calls the
owner, rows that close an inspector and then use focus are spread over
all of them, and the affected set holds one browser row. They ran a
second time because the `Esc` rule changed after the first run and
applies to every inspector close; no selection finds the rows that press
`Esc` outside an inspector.

| Check | Run | Result |
| --- | --- | --- |
| Affected rows, first build | `ws24-affected-20261226a`, `-b` | 282 pass, 1 fail; then 403 pass, 1 fail. Each failure was a unit test of the old return, restated |
| Five browser suites, first build | `ws24-accessibility-20261227a`, `-functional-`, `-stateful-`, `-support-`, `-visual-` | 59 pass, 1 fail; 464 pass, 2 fail; 59, 16 and 56 pass. The three failures are the corrections above |
| The three failed rows and the two rows of this workstream, final state | `ws24-a11y-row-20261227a`, `ws24-design-row-20261227a`, `ws24-timeline-rows-20261227a` | 5 pass |
| Affected rows, final state | `ws24-affected-20261227c` | 404 pass |
| Support, accessibility, stateful and functional suites, final state | `ws24-support-20261227b`, `-accessibility-`, `-stateful-`, `-functional-` | 16, 60, 59 and 466 pass |
| Visual suite, final state | `ws24-visual-20261227b` | 56 pass. No capture differs and no golden was refreshed |
| Affected rows after the `action_completed` removal | `ws24-affected-20261227d` | 404 pass |
| Stress under CPU load, before the `Esc` and trigger rebuild | `ws24-stress-pivot-20261226a`, `-evidence-`, `-hosts-`, `-timeline-` | 12 of 12, 12 of 12, 8 of 8, 8 of 8 |
| Seeded faults and runs before the change | listed under Tests | Each fails as intended; files restored |
| `make format`; `make generate`; `make lint CHECK=types`, `frontend`, `frontend-boundary`; `make frontend-fallow-static` | | Pass, also after the removal |
| `make source-check CHECK=generated`, `catalog`, `schema` | | Pass, also after the removal |
| `make lint-markdown` | | Pass |

The two stressed commands are the surface pivot
(`module.workbook.browser.inspector_pivot_related_records_091288e57a`)
and New evidence
(`module.evidence.browser.anchored_evidence_clear_creates_unanchored_evide_8aee68c428`),
each of which once did nothing when pressed right after the inspector
opened. Both are also pressed under the forced order in the Hosts row.

#### Limits

- **G-45's browser check uses a scrollport put into the real inspector
  body.** No inspector section today has a command below content that
  arrives in a nested scrollport.
- **The pivot's forced-order press was not switched off on its own.** It
  uses the helper whose press of New evidence was proved when the press
  rule was built, and that press comes first in the same test.
- **Assessments and the generic surfaces have no browser check of the
  return of their own.** They use the same owner through the same layout
  call as Hosts.
- **The end of the scroll write-back on the entity surfaces has no
  browser check.** The Timeline row reads the grid's scroll; a unit test
  reads the request's option.
- **`Esc` pressed in a Timeline cell beside the open Inspector** is read
  from the handler and the grid's key bridge, and not run in a row with
  another row's cell focused.
- **Whether a collection trigger survives the grid's redraw** was not
  probed. It is looked up when the return is made, and its cell takes
  focus if it is gone.
- **A dismissal whose close does not come about** ends at the next
  invocation or opening. Both `Esc` handlers close without a condition
  today; the coordinator's guard against a stale command was not driven.
- **The stress runs predate the rebuild** for `Esc` and the trigger. The
  two rows passed on the final state in single runs and in their suites.
- **The `action_completed` removal came after the suites.** It deletes a
  branch of the model that no caller can reach: the type no longer has
  the value and the type check passes. The affected rows ran on it; the
  browser suites were not repeated.
- **G-44 is not started.** It waits for unit OS-20.
- **Not run:** `make check`, `make ci`, `make release-check`, a seeded
  review session.

#### The checkout

The checkout still holds another session's uncommitted specification
edits (Design, Appendix J, the Report Composition specification, Core 04)
and two untracked trackers. This workstream changes none of those files:
it adopts no unit. A commit of WS-24 takes the 46 product, test, catalog
and guide files of the workstream and this tracker, and leaves the rest.
The commit that holds this section does so.

#### Findings outside the slice

F-79 and F-80, in the table of §10.2. Neither is planned or fixed.

### 10.18 WS-25: cell state and inspector editing, 2026-12-27

On the maintainer's "Start WS-25". G-46, G-47 and G-68 are built. G-48,
`Review recovery` in the status strip, is not started: it waits for unit
OS-22, which is drafted and held. On "Commit to main" the three built gaps
are one commit on `main`, the commit that holds this section.

#### What the traces changed

- **G-68 is real.** The reproduction queued a grid edit of Raw Activity,
  joined an inspector save of tags to its unit, and answered with a
  conflict on Raw Activity. The conflict was registered at the Inspector's
  tag input (`expected 'tags' to be 'rawActivityText'`), because the unit's
  context kept one surface and one focus for all its fields, those of the
  last submission that joined.
- **G-46 needs no state for the answer.** I first built an "answered"
  state that held the cell the server returned until the surface's row
  carried it, to cover the time between the answer and the next read. A
  browser check then forced the order that would need it: the server's
  socket event reaches the client before the held answer, the client
  ignores that echo of its own write, and the next read is held too. The
  check passed with the state switched off
  (`ws25-g46-m3-20261227a`). The surface's rows already take the answered
  row in the notification that ends the marker:
  `useGenericSurfaceQuery.ts` subscribes to the inspector submission
  owner, the Timeline Inspector hands the row to its owner, and a batch
  applies its rows at acknowledgement. I removed the state. The
  projection keeps three states.
- **A Timeline editor does not start from a pending value.** G-46 said
  that an editor opened on such a cell starts from the submitted value.
  That holds on Hosts, Identities and the generic surfaces, whose editors
  read the value the cell shows. A Timeline editor reads its own draft or
  the row's saved value, and its save compares against the row. G-46 is
  rewritten in §10.3 to say so, and the case is finding F-81.
- **A record reference keeps its label.** The client holds the identifier
  of a submitted reference and not its label, so a reference cell keeps
  its saved label under the pending marker.
- **G-47 is rewritten in §10.3 against the adopted text.** The plan said
  that the line under the control belongs to the editor from the moment
  it attaches, so that no row moves when a draft first differs. Design
  §12.7 as adopted with OS-21 says that the title, the accepted value and
  `Update` "appear below the control once the draft differs". The rows
  below move then, once, as they did before this workstream.
- **The control's line also holds Clear.** My first form of the line
  check allowed the control and `Close editor` only and failed on the
  built product: a clearable field's control carries its own Clear
  command. The check and the gap now name it.
- **Enter sent an unchanged value.** With no draft, Enter in a compact
  Timeline row submitted the saved value again. The keys now submit when
  `Update` is offered and send nothing without a draft.

#### What is built

- **G-68** (`timeline/models/timelineMutationDriverPlans.ts`,
  `timelineControllerPorts.ts`,
  `timeline/mutations/createTimelineMutationDriver.ts`,
  `WorkbookTimelineMutationOwner.ts`,
  `timeline/hooks/useTimelineMutationCommands.ts`):
  `planTimelineConflictPlace` derives a conflict's row, surface and focus
  from the draft the unit captured for the conflict's own field. The
  replay context no longer stores `surface`, `focusField` and `focusKey`.
- **G-46** (`runtime/workbookCellWriteProjection.ts`,
  `WorkbookExplicitPatchOwner.ts`, `WorkbookBatchOperationOwner.ts`,
  `workbookBatchOperation.ts`): an owner outside the queue reports
  `cellWrites()`, a map from cell to its pending write with the value the
  client holds, in place of `pendingCells()`, a set of cells. The
  inspector submission owner reports the `value` of a scalar change; the
  batch owner reports an empty value for Clear contents
  (`workbookBatchSubmittedValue`) and none for a paste, a fill and a tag
  assignment. `workbookCellWriteShown` reads the value a cell shows in
  place of its row's own, and the three surface kinds use it
  (`components/EntityWorkbookSurface.tsx`, `GenericWorkbookSurface.tsx`,
  `timeline/components/useTimelineScalarRenderers.tsx`).
- **G-47** (`inspector/WorkbookInspectorDetails.tsx`,
  `timeline/components/TimelineInspectorDetails.tsx`,
  `features/generic/GenericWorkbookInspectorPresentation.tsx`,
  `features/entities/useEntityWorkbookInspectorComposition.tsx`): the
  details component draws `Update` itself, in the head line of the
  unsaved change beside its title, while a draft exists. The editor's
  `actions` slot and the three inspectors' own `Update` buttons are gone.
  The control's line holds the control, its Clear command and `Close
  editor`.

#### What changed for the analyst

- **A cell shows what the inspector submitted.** After `Update` in an
  inspector, on Timeline, Hosts, Identities and the generic surfaces, the
  grid cell shows the new value at once under its pending marker. Before,
  it showed the saved value until the server answered.
- **Clear contents empties its cells on the key press.** Before, they
  kept their values under the pending marker until the answer.
- **A paste, a fill and a tag assignment are unchanged.** Their cells keep
  the saved value under the marker, because the server decides what is
  stored.
- **A refused submission** returns the cell to its saved value.
- **No `Update` before a change.** An attached editor whose value equals
  the saved one shows no `Update`. Once the value differs, `Update`
  appears beside "Unsaved change: <field>" under the control. Enter and
  Ctrl/Cmd+Enter send nothing before that; in a compact Timeline row
  Enter used to send the saved value again.
- **The control is wider.** Its line holds the control, Clear and
  `Close editor`. In the new capture, at 1280 px, the outline of the
  Analyst control is 179 px wide; decision A7 measured about 110 px. No
  image of that state from before exists, so the gain is not measured.
- **The unsaved change is 13 px taller.** Its head line now has the
  height of `Update`. Rows below move 13 px more than before when a draft
  first differs, and revealing the editor scrolls the Inspector 13 px
  further.
- **Tab order** in an attached editor is the control, Clear,
  `Close editor`, then `Update`.
- **A conflict on a grid field** is shown at that field when an inspector
  save had joined its write, where it was shown at the Inspector's tag
  input.

#### Tests

- **Unit, G-68** (new row
  `web.workbook.regression.timeline_joined_write_conflict_place`, two
  titles in the new `createTimelineMutationDriver.node.test.ts`): a
  joined write registers a conflict where its own field was edited, and a
  conflict is placed at the draft its field captured.
- **Unit, G-46, restated inside their registered titles:** the inspector
  submission owner reports each patched cell with the value it submits
  until the server answers, and the answered row is in `latestRow` when
  the marker ends; the batch owner reports an empty value for a clear and
  none for a paste, a fill and a tag assignment.
- **Browser, G-46, inspector submissions**
  (`module.workbook.browser.inspector_submission_cell_state`, on Hosts,
  Evidence and Timeline): with the write held, the cell shows the
  submitted value under the pending marker and no other cell is marked.
  The check then forces the order that could show the saved value again:
  the server answers, its socket event reaches the client, the answer is
  held, and the next view read is held too. A recorder that samples the
  cell's text every animation frame sees the saved value, then the
  submitted one, and nothing else. A second submission is refused while
  held: the cell shows its value under the marker and returns to the
  saved value on the refusal.
- **Browser, G-46, batches**
  (`module.timeline.browser.batch_cell_state`): the cells of Clear
  contents are empty while the write is held, and the recorder sees no
  other text; the cells of a paste and a fill keep their saved text.
- **Unit, G-47, restated**
  (`web.workbook.regression.inspector_editor_in_place`,
  `inspector_entity_editing`): no `Update` without a draft; the keys send
  nothing then; with a draft `Update` is inside the unsaved change and
  `Close editor` has its line to itself; Enter, Ctrl/Cmd+Enter and a
  click each submit once.
- **Browser, G-47**
  (`module.workbook.browser.inspector_editor_in_place`): no `Update` when
  the editor attaches, and Enter then sends no write; with a draft, at the
  reference window (Inspector 420 px wide) and at 1440 and 1920 px,
  `Update` is below the control and the control, Clear and `Close editor`
  leave no room for another command on their line.
- **Browser, restated to the new rules:** the Timeline clear row
  (`module.timeline.browser.clear_membership`) expects empty cells while
  its clear is held, where it expected the saved text; the entity edit
  accessibility row
  (`module.workbook.accessibility.inspector_entity_ordinary_edit_reveal_c435d77f80`)
  follows the new Tab order.
- **Proofs.** Before the change: the G-68 row
  (`ws25-g68-repro-20261227a`), the inspector submission row
  (`ws25-g46-before-wb-20261227a`), the batch row at Clear contents
  (`ws25-g46-before-tl-20261227a`) and the editor row
  (`ws25-g47-before-20261227a`) each fail as intended. With `Update` put
  back on the control's line the editor row fails at "between Clear and
  Close editor", 81 px where under 28 is expected
  (`ws25-g47-m1-20261227a`); with the G-68 fix switched off its row fails
  (`ws25-g68-m1-20261227a`). Files were restored and compared after each.

#### Goldens

One refresh, after every difference was reviewed, with the 271 goldens
copied first.

- **`workbook-inspector-attached-edit`:** `Update` has left the line under
  the control, where `Close editor` now stands alone, and sits beside
  "Unsaved change: Activity Synopsis". Content above the editor is 13 px
  higher, by the taller unsaved change.
- **`workbook-inspector-retained-draft`:** the same 13 px of scroll and
  nothing else. With the shift taken out, the Inspector's content is equal
  pixel for pixel; a probe that restored the body's scroll after the new
  capture's steps gave the same image (`ws25-visual-row-20261227b`), so
  those steps are not the cause.
- **`workbook-inspector-compact-edit`, new:** a compact row with a draft.
  The control, Clear and the close icon share its line; `Update` is
  beside "Unsaved change: Analyst" below. It is registered in the
  normalization rules, the fixture registry and the Timeline profiles.
- **Each refreshed golden equals the image reviewed**, byte for byte of
  its pixels, and no other golden's hash changed.
- **No golden is added for G-46.** A pending cell that shows a submitted
  value is painted as the pending cell of an editor commit, which
  `timeline-grid-cell-write-states` already holds.

#### What ran

The suites ran because inspector editing and the value a pending cell
shows changed on every workbook surface, the tests that press `Update` or
read a cell under a held write are spread over all of them, and the
affected set holds almost no browser rows. The visual suite ran before
the refresh and twice after it, as the golden procedure asks.

| Check | Run | Result |
| --- | --- | --- |
| G-68 row, before and after | `ws25-g68-repro-20261227a`, `ws25-g68-fixed-20261227b` | Fails as intended; passes |
| G-46 rows before the change | `ws25-g46-before-wb-20261227a`, `ws25-g46-before-tl-20261227a` | Each fails as intended |
| G-46 with the answered state switched off | `ws25-g46-m1-20261227a`, `ws25-g46-m2-wb-20261227a`, `ws25-g46-m2-tl-20261227a`, `ws25-g46-m3-20261227a` | Each passes, which is why the state was removed |
| G-46 rows, final build | `ws25-g46-unit-20261227f`, `ws25-g46-wb-20261227f`, `ws25-g46-tl-20261227f` | 2 unit rows and 2 browser rows pass |
| G-47 row before the change | `ws25-g47-before-20261227a` | Fails as intended: `Update` shown with no draft |
| G-47 rows, built | `ws25-g47-unit-20261227a`, `ws25-g47-wb-20261227a`, `-b` | 3 unit rows pass. The browser row failed once on my own line check, which had not counted Clear, then passes |
| Affected rows | `ws25-affected-20261227a` | 319 pass, 1 fail: a unit test that expected `Update` beside `Close editor`, restated |
| Accessibility, stateful, support and functional suites | `ws25-accessibility-20261227a`, `-stateful-`, `-support-`, `-functional-` | 59 pass, 1 fail; 59 and 16 pass; 465 pass, 1 fail. The two failures are tests of the old rules, restated |
| The three restated rows | `ws25-three-unit-20261227a`, `-a11y-`, `-clear-` | 3 pass |
| Visual suite before the refresh | `ws25-visual-20261227a` | 55 pass, 1 fail: two captures differ and one has no golden |
| The refresh | `ws25-visual-update-20261227a` | Three goldens written, each equal to the image reviewed |
| Visual suite after the refresh, two passes | `ws25-visual-pass1-20261227a`, `-pass2-` | 56 pass, twice |
| Seeded faults and runs before the change | listed under Tests | Each fails as intended; files restored |
| `make format`; `make generate`; `make lint CHECK=types`, `frontend`, `frontend-boundary`; `make frontend-fallow-static` | | Pass on the final state |
| `make source-check CHECK=schema`, `generated`, `catalog` | | Pass after the refresh |
| `make lint-markdown` | | Pass |

The affected set and the four suites were not repeated after the three
tests were restated; each restated row was rerun alone.

#### Limits

- **The forced order proves less than it reads.** The part of the
  inspector row that holds the answer and the next read passes before
  this workstream too: it guards the handover of the answered row, which
  already existed. Before the change the row fails earlier, at the value
  a pending cell shows, and the refusal part comes after that.
- **Hosts, Evidence and Timeline have the browser check.** Identities and
  the other generic views read the same projection through the same two
  surface components and have no row of their own.
- **A Timeline editor opened on a pending cell** starts from the saved
  value (F-81). No row covers it.
- **A member reference shows the submitted identifier while pending,** as
  its saved cell shows an identifier today. G-49 gives such a field the
  member's name and has to settle its pending cell with it.
- **The new rows were not stressed.** The inspector row and the batch row
  passed in every run on the final build: their own and the functional
  suite's.
- **The rows below an editor still move by 32 px when it closes with its
  draft,** as G-26 left them. G-47 does not cover that.
- **Not run:** `make check`, `make ci`, `make release-check` and a seeded
  review session.

#### The checkout

The checkout still holds another session's uncommitted specification
edits (Design, Appendix J, the Report Composition specification, Core 04
and, since 2026-12-27, the harness specification) and two untracked
trackers. This workstream changes none of those files: it adopts no unit.
A commit of WS-25's built part takes the workstream's 43 product, test,
catalog, golden and guide files and this tracker, and leaves the rest.
The commit that holds this section does so.

#### Findings outside the slice

F-81 to F-83, in the table of §10.2. None is planned or fixed.

### 10.19 WS-27: account and shell, 2026-12-27

On the maintainer's "Start Ws-27". The six gaps are built: G-50 to G-52
and G-69 to G-71. On "Commit WS-27" they are one commit on `main`, the
commit that holds this section.

#### What reading and running changed

- **G-52, G-69 and G-71 were rewritten in §10.3 before their build.** The
  directory's status is its one live region and cannot say nothing. The
  maintainer answered that a failed job shows its summary's own message,
  so the function words no code. `Reason` was already read-only for a
  member who is not an admin.
- **The six new sentences were accepted before they were applied**, in the
  question dialog of this step: the pending setup begun elsewhere, the
  three sentences after a failed job's reason, `Choose a different role to
  save.`, and the Import sentence for a role that cannot import.
- **Three tests of the old rules were found by runs, not by reading.** The
  functional suite failed two: one pressed `Clear contents` on a closed
  incident, and one expected `Remove incident access` beside an open role
  form. The golden refresh stopped on a third, in the membership visual
  test, which saved the role a member already held to reach its
  `confirmed-refresh-failure` capture. Each is restated to the new rule.
  The refresh changed no golden when it stopped.
- **A race I had made in two captures.** The membership visual test went
  on to its removal captures while the five-second confirmation could
  still be shown. It now waits for the confirmation to leave.
- **The member list returns to its first page after a write** (F-85). The
  first run of my new check in `membership_management_live_pages` expected
  focus on a second-page member's `Change role`; the list had gone back to
  the first page and focus was on the list. The check is restated to that,
  and the reset is recorded, not changed.
- **An order slip, repaired.** I applied G-50's change before its failing
  check. The check was then run against the starting versions of the two
  files, where it fails (`ws27-g50-unit-before`), and with the change,
  where it passes.

#### What is built

- **G-50.** `accountSecurityModel.ts` keeps the key of its begin request
  for as long as that setup is pending and derives `none`, `held` or
  `elsewhere` in `authenticatorSetupFor`. A held setup is reopened by the
  same command with the key alone. `AccountSecurityPanel.tsx` states a
  setup begun elsewhere with its end time and offers no begin; the setup
  key and code entry take the begin command's place, and the section's
  title takes the focus the command held.
- **G-51.** `DeploymentUserActionDialog.tsx` and `IncidentCreationForm.tsx`
  draw `PanelHeader`, whose side inset is now the body's. Every card of
  the Controls grid packs its rows at the start
  (`IncidentAdminPanel.tsx`).
- **G-52.** `incidentDirectoryStatusText` words both empty results; the
  landing draws that sentence once, and the `N loaded` badge and its
  selector `incidents-count` are gone. `referencePackCancellationShown`
  keeps the cancellation sentence only until the operation ends.
- **G-69.** `commonJobFailureText` in `commonJobContract.ts`, used by
  `ReportingPanel.tsx`, `NetworkFlowMappingPanel.tsx` and
  `ImportAssistantFeature.tsx`. In Reporting the reason is part of the
  job's one status statement. `safePublicText` is exported for it.
- **G-70.** `IncidentMembershipManagementPanel.tsx` draws one
  `MembershipEditorForm` in the member's card or at the head, a settled
  confirmation through `useTransientMessageController`, and places focus
  when a form closes. The model gains `membershipRoleUnchanged` and
  `membershipConfirmationSettled`; the controller refuses an unchanged
  role and gains `dismissConfirmation`.
- **G-71.** `WorkbookViewBar.tsx` takes a `Clear contents` binding with its
  reason, and Timeline passes the grid's read-only label. The import
  state carries `roleCanWrite`, and the Import panel states the role
  sentence from it. `Reason` is described by the lifecycle panel's
  sentence.

#### What changed for the analyst

- **Security.** Closing the setup dialog loses nothing: the same command
  shows the same key again. From another page the tab says a setup is
  pending and when a new one can begin.
- **Dialogs.** The two deployment-user dialogs and New incident have the
  header of the Controls drawer, with an icon to close.
- **Incident directory.** An empty result is said once, and the count is
  shown once.
- **Reference packs.** A canceled operation no longer says it "may still
  finish".
- **A failed job** says why and whether sending again can help, in
  Reporting, the Network Analysis mapping and Import.
- **Memberships.** A member is changed in that member's card. `Save role`
  waits for a different role. A finished change is confirmed for five
  seconds and leaves no card, and focus returns to the command used.
- **Withheld editing.** `Clear contents` is unavailable on a read-only grid
  with the grid's reason. A viewer reads in the Import panel which roles
  can import.

#### Tests

Each new check failed before its change or fails with the change switched
off.

| Gap | Check | Proof |
| --- | --- | --- |
| G-50 | Unit: a begun setup is reopened with the key alone; a setup begun elsewhere shows its end time and no begin (`web.application.regression.account_frontend_operation_boundaries_4c0264caa7`). Browser, real server: begin by keyboard, a second page reads the sentence, close and reopen shows the same key (`module.auth.browser.browser_sign_in_exposes_the_ordinary_session_sur_2ec8df6229`). | `ws27-g50-unit-before` fails on the starting files. The browser check has no run without the change. |
| G-51 | Accessibility rows: the title's left edge is the body's in the drawer and three dialogs; the summary's row spacing is the same with and without a review. | `ws27-g51-a11y-before` fails four rows; `ws27-off-a11y-a` fails the spacing check without the card's alignment. |
| G-52 | Unit rows of both models; the directory's browser rows read one sentence. | `ws27-g52-dir-m1-20261227a` and `ws27-g52-ref-m1-20261227a` fail. |
| G-69 | Unit: the reason for a failed job, none for another state, unsafe text dropped (`module.reporting.frontend.retained_jobs`). Browser: an owned route reports the real snapshot job failed, and the status reads the reason. | `ws27-g69-unit-m1` and `ws27-off-rep-a` fail. |
| G-70 | Unit: the form in the card, `Save role` waiting, no request for an unchanged role, the status confirmation, the focus return, the dismissal. Browser: the same in the accessibility row, and the confirmation leaving in `membership_management_live_pages`. | `ws27-g70-unit-before`, `ws27-g70-m2`, `ws27-g70-m3`, `ws27-off2-a11y-a` and `ws27-off2-inc-a` fail. |
| G-71 | Browser as the viewer: `Clear contents` unavailable with `Read-only`, `Reason` read-only, the Import sentence; on a closed incident `Closed, read-only`; as an editor no role sentence. Unit: `roleCanWrite` by boundary. | `ws27-g71-viewer-before`, `ws27-g71-closed-before`, `ws27-off-viewer-a` and `ws27-g71-m4` fail. |

Three new unit titles and one new capture are registered in the catalog.

#### Goldens

The visual suite ran before any refresh. 67 captures differed, and six
more of the membership test were reached only after its restatement. Each
difference was reviewed against its golden and belongs to a gap:

| Captures | Difference | Gap |
| --- | --- | --- |
| 36: all of `membership-audit`, `metadata` and `workbook-preferences`, four of `lifecycle`, four of `account-settings` | The header's side inset alone. | G-51 |
| 8 more of `account-settings` | The header, and behind the dialog the directory's second sentence gone. | G-51, G-52 |
| 8 of `incident-create` | The dialog's new header; the badge and the second sentence gone. | G-51, G-52 |
| 7 of `lifecycle` | The header, and the summary's rows packed at the start. Below the header the difference is confined to the summary's column. | G-51 |
| 10 of `membership-management` | The form in the member's card, `Add existing account` secondary, the unchanged-role sentence, and `Membership role saved.` with the role `editor` where a no-op save was captured. | G-70 |
| 3 of `reference-pack` | The cancellation sentence gone from a canceled operation. | G-52 |
| `account-menu-directory-root` | The badge gone. | G-52 |

The goldens were copied, then refreshed once
(`ws27-visual-update-b`): 73 changed and one is new,
`account-settings-security`. Every changed golden equals the image
reviewed, to the comparison's tolerance, and no other golden changed. The
suite then passes twice.

#### What ran

| Check | Result |
| --- | --- |
| Affected rows of the whole change (`ws27-affected-final-a`) | 745 rows pass. The run's shape check failed on the capture that had no golden yet; `make source-check CHECK=schema` passes after the refresh. |
| `make browser-e2e SUITE=support`, `accessibility`, `stateful` | 16, 60 and 59 pass. |
| `make browser-e2e SUITE=functional` | 464 of 466 pass; the two failures were tests of the old rules, restated and rerun alone, where they pass. The suite was not repeated. |
| `make browser-e2e SUITE=visual` before the refresh | 47 pass; 9 fail on the captures above. |
| `make browser-e2e SUITE=visual` after the refresh, twice | 56 pass, twice. |
| `make format`, `make lint CHECK=types`, `frontend`, `frontend-boundary`, `make frontend-fallow-static`, `make source-check CHECK=generated`, `catalog`, `schema`, `make lint-markdown` | Pass. |

The suites ran because the change touches the header of every shell
dialog and drawer, the view bar of every Timeline surface and five
panels, and the affected set holds no product browser row.

#### Limits

- **G-50's browser check has no failing run.** Its unit check fails on the
  starting files. The key ends by four paths; the browser row covers the
  completed setup, and the unit check a setup begun elsewhere. An expired
  key and a refused begin have no check of their own.
- **G-70's focus return holds for a member on the page shown.** For a
  member on a later page the list returns to its first page (F-85).
- **G-69 in the browser is proved for a snapshot job in Reporting.** The
  Network Analysis mapping and the Import panel use the same function and
  have no browser check of a failed job.
- **Not walked:** a seeded review session. The Security tab's `elsewhere`
  state is checked on a second page of one browser, not on a second
  device.
- **The restated visual capture** `membership-management-confirmed-refresh-failure`
  now shows a real change. No capture shows a no-op answer, which the
  server can still give when another admin set the same role first.
- **Not run:** `make check`, `make ci`, `make release-check`.

#### The checkout

The checkout still holds another session's uncommitted specification
edits (Design, Appendix J, the Report Composition specification, Core 04
and the harness specification) and two untracked trackers. This
workstream changes none of those files: it adopts no unit. A commit of
WS-27 takes the workstream's 139 files, among them 27 product files, ten
unit test files, sixteen browser-test files, 74 goldens with the golden
manifest, five catalog and registry files, five source guides and this
tracker, and leaves the rest. The commit that holds this section does so.

#### Findings outside the slice

F-84 and F-85, in the table of §10.2. Neither is planned or fixed.

### 10.20 WS-28: Network Analysis, 2026-12-27

On the maintainer's "Start WS-28". The three gaps are built: G-53 to G-55.
On "Yes, commit ws-28 and the hold fix to main" they are one commit on
`main` with the fix of §10.22, the commit that holds this section.

#### What reading and running changed

- **G-53 was rewritten in §10.3 before its build.** A removal event carries
  the resource's kind, the change, a reason code and an identifier, and no
  author. A deletion made elsewhere was already answered by the named
  notice whenever the table was listed. So the hook's general sentence was
  a second statement of every removal, the analyst's own and another's.
  The gap became: a removal has one statement, the table controller's. The
  maintainer answered that several tables gone in one read say
  `2 tables were deleted.`
- **G-54 follows the tablist that was already there.** Design's keyboard
  matrix binds keys for the footer's built-in tabs only. The two new
  tablists select as the arrows move, as `Network Flow tables` does. The
  maintainer named the view tablist `Network Analysis views`; the graph's
  tablist takes the name of the hidden legend it replaces,
  `Graph workspace mode`. A sixth `Tab` that said `aria-pressed`, on the
  grid measurement page, takes `aria-current`.
- **G-55's widths come from a measurement.** The new header check ran
  before the contract change and reported the need at 100%: 90 px in the
  88 px of `Source row`, and 115 px in the 96 px of `Source column`.

#### What is built

- **G-53.** `NetworkFlowTableController` has one function for the
  sentence, `removalNotice`, and one place that states it, `stateRemoval`.
  `removeTable` returns the name the table was listed under, or nothing, so
  a table the list never held is not announced. The four paths that remove
  a table use them: the acknowledged delete, a removal event, a list read
  that no longer holds a listed table, and a write refused as not active or
  not found. `useNetworkFlowCollaborationController` no longer says
  `A Network Flow table was deleted.`; it keeps
  `Network Analysis data changed.` for the other changes.
- **G-54.** `NetworkAnalysisWorkspace.tsx` draws `Rows`, `Rejected` and
  `Graph`, and `Unsaved exploration` and `Saved graphs`, through one local
  part, `ViewTabs`: a tablist with a name, tabs with `aria-selected` and
  `aria-controls`, and one tab stop on the selected tab. The work area and
  the graph's surface are tab panels named by their selected tab. The
  layer's `Tab` rejects `aria-pressed` and `aria-checked` by type, and the
  stylesheet paints a tab chosen by `aria-selected` or `aria-current`
  only. `tabListKeyTarget` in the layer gives the tab an arrow, `Home` or
  `End` lands on, passing over disabled tabs; the three tablists of
  Network Analysis use it.
- **G-55.** `contracts/network-flow/presentation.v3.json`, schema
  `network_flow.rejected_rows.v1`: `source_row_number` is 112 px by default
  and 96 px at least (88 and 64 before); `source_column_ordinal` is 144 px
  and 120 px (96 and 72 before). `make generate` rewrote the browser
  package's reader and the backend's embedded copy with its digest.

#### What changed for the analyst

- After a table is deleted the status says so once, by the table's name.
  No second, general sentence follows it for five more seconds.
- A screen reader hears the three views, and the graph's two surfaces, as
  tabs, with the selected one said. Arrow keys, `Home` and `End` move among
  them.
- On the rejected view `Source row` and `Source column` are whole.
- Nothing else looks different: one capture of the visual suite changed.

#### Tests

Each new check failed before its change or fails with the change switched
off.

| Gap | Check | Proof |
| --- | --- | --- |
| G-53 | Unit: the controller's notice by name for a removal event, a list read and a refused write, by count for two tables, and none for a table never listed (inside `web.networkflow.regression.table_observation_continuity`); the hook says nothing of a removal and keeps its sentence for other changes (a new title). Browser: the delete row reads `0 active tables` within 2 s of the notice's end. | `ws28-unit-before-nf` fails both unit rows. With the hook's sentence restored, `ws28-off-a` fails the row with `0 active tables · A Network Flow table was deleted.` |
| G-54 | Unit: both tablists, their names, `aria-selected`, the one tab stop, the panels' names and the keys; the stylesheet row: a tab is chosen by `aria-selected` or `aria-current` and by nothing else; the layer row: `tabListKeyTarget`; types: a `Tab` with `aria-pressed` is an error. Browser: the accessibility row reads the tablist, its three tabs, selection by `ArrowRight` and `Home`, and the panel's name. | `ws28-unit-before-nf` and `ws28-unit-before-ui` fail. With the workspace as it was, `ws28-off-a` fails the accessibility row: three tabs expected, none found. |
| G-55 | Browser: every header of the rejected grid is unclipped at 100% and under text spacing (the accessibility row). | `ws28-browser-a` failed with `Source row: 90/88` and `Source column: 115/96` before the contract changed. |

Tests of the old markup were restated: 23 selectors in six files read the
switches by the tab role, and three reads of `aria-pressed` became
`aria-selected`. `control-states.spec.ts` expected a disabled tab that says
`aria-checked` or `aria-pressed` to keep its indicator; it failed
(`ws28-browser-b-design`) and now expects none. Two new unit titles are
registered in the catalog. One of them tests `tabListKeyTarget`, a new
function, and has no run without it.

#### Goldens

The visual suite ran before any refresh. One capture differed,
`network-flow-analysis-rejected-diagnostics`, inside the grid's header and
first row: the two columns are wider and both headers are whole. No capture
differs for G-54, at 1440, 1024 or 768 px.

The goldens were copied, then refreshed once (`ws28-visual-update-a`): that
one changed. It equals the image reviewed, to the comparison's tolerance,
and no other golden changed. The suite then passes twice.

#### What ran

| Check | Result |
| --- | --- |
| Affected rows of the whole change (`ws28-affected-a`) | 1,686 rows pass, among them 122 of `module.networkflow` with its backend integration rows. |
| The 32 browser rows of the touched Network Analysis specs and four measurement rows (`ws28-nf-browser-a`, `ws28-browser-b`) | Pass. |
| The three browser rows of `restore.spec.ts` (`ws28-recovery-browser-a`) | Pass. |
| `web.design.browser.control_layer_pointer_states`, restated (`ws28-design-restated`) | Pass. |
| `make browser-e2e SUITE=visual` before the refresh (`ws28-suite-visual-a`) | 55 pass; 1 fails on the capture above. |
| `make browser-e2e SUITE=visual` after the refresh, twice | 56 pass, twice. |
| The delete row, 12 times under CPU load (`ws28-stress-delete`) | 11 pass. One fails at the hold step of WS-2, not at the new check (F-88). |
| `make format`, `make lint CHECK=types`, `frontend`, `frontend-boundary`, `make frontend-fallow-static`, `make source-check CHECK=generated`, `catalog`, `schema`, `make lint-markdown` | Pass. |

The visual suite ran because the layer's tab rule paints every tab of the
client and the affected set holds no product browser row. The functional,
stateful and accessibility suites did not run whole; the rows of the six
touched spec files did.

After those runs one comment in the table controller was moved back above
its class. `make format`, the type and frontend lints and the controller's
two unit rows pass on that tree; nothing else was repeated.

#### Limits

- **The delete row failed one stressed repetition in 12.** The step is the
  pointer's hold on the notice, which this workstream did not change. Its
  cause is traced in §10.21 and fixed in §10.22 (F-88).
- **The count sentence has a unit check only.** No browser row removes two
  tables in one read.
- **The least widths are set by arithmetic.** 96 px and 120 px are the
  measured need at 100%, rounded up to 8 px. No check sizes a column to
  its least width, and under text spacing the check runs at the default
  widths.
- **The work area is one tab panel.** It is named by the selected view
  also when it shows the empty state or a blocking state.
- **Not run:** `make check`, `make ci`, `make release-check`, a seeded
  review, and the functional, stateful and accessibility suites whole.

#### The checkout

A commit of WS-28 takes 27 files: six product files, the presentation
contract with its two regenerated readers, four unit test files, six
browser-test files, one golden with the golden manifest, two catalog files
with the regenerated render index, two source guides and this tracker. It
leaves out the other session's specification edits and the two untracked
trackers. WS-28 was committed with the fix of §10.22, 31 files in all.

#### Findings outside the slice

- **F-86.** Two tablists outside Network Analysis still write their arrow
  keys by hand.
- **F-87.** The Deployment administration panel list and the users list
  mark their chosen entry with `aria-pressed`.
- **F-88.** A pointer that arrived on the notice did not hold it in one
  stressed repetition.

### 10.21 F-88 traced: a hold is lost when the pointer comes from a removed element, 2026-12-27

On the maintainer's "Trace F-88 first". The cause is established. Nothing
in the product or its tests changed for the trace, and WS-28 was
uncommitted at the time.

#### Cause

- **The browser.** When the element under the pointer is removed, Chrome
  keeps a surviving ancestor in its place. The next pointer event then gets
  no `mouseout`. It gets a `mouseover` whose related target is that
  ancestor, and the browser's own `mouseenter`. Recorded by the probe.
- **React.** React makes `onMouseEnter` and `onMouseLeave` out of
  `mouseout` and `mouseover`. It ignores a `mouseover` whose related target
  is an element it manages, because it expects the matching `mouseout` to
  have done the work. Read in the installed `react-dom` 19.2.5. With no
  `mouseout`, neither handler runs.
- **The clock.** `useTransientMessageController` sets the pointer's hold in
  `onMouseEnter`. The handler does not run, so the message's time runs out
  under the pointer.

#### The forced order

A temporary probe in the delete row, on the real clock, not kept:

- The delete request is held, with the pointer on the dialog's confirm
  command.
- The request is let go. The commit that removes the dialog and shows the
  notice keeps the page busy for 1.5 s.
- A raw pointer move onto the notice is queued meanwhile, so it is the
  first pointer event after the removal.

Twice (`ws28-probe-hold-f`, `ws28-probe-hold-g`) the page recorded one
`mouseover` on the notice from a connected section that React manages, no
`mouseout`, and the browser's `mouseenter` on the status element. The
pointer was over the notice 800 ms later, and the notice left 5.0 s after
it appeared.

Five earlier probes did not force the order. In three
(`ws28-probe-hold-a`, `-b`, `-d`) a traced Playwright call waited for the
busy page before it sent anything, so the move arrived after the browser
had reported the element under the pointer's old place. After that report
the pair of events is whole and the hold works. One watched for the wrong
element (`-e`), and one hung on a held synchronous request (`-c`).

#### The failed repetition

- **Its order fits.** The table list was read a second time 27 ms into the
  hover, on the removal event, and the work area showed `Loading` where the
  pointer had rested. The hover sent its move at 60 ms. The list returned
  at 63 ms, which removes the `Loading` section. The 6 s jump at 90 ms
  ended the notice. The notice's element was the same one throughout.
- **It kept no pointer events.** The match is by order, not by events.
- **WS-28 did not cause it.** The second read and the clock are as
  committed. The stress was not run on the committed tree.

#### What it means

- **For a run:** the delete row can fail under load, once in 12 stressed
  repetitions here.
- **For an analyst:** the pointer's first event after such a removal must
  land on the message. A hand-moved pointer passes over other elements
  first, so this is seldom met.
- **The leave has the same rule.** A held message whose element under the
  pointer is removed can miss the leave and stay. From the same source
  lines; not run.
- **Both callers are affected:** the status line's confirmation and the
  membership panel's.

#### Recommended fix, not built

Built since, on "Fix the hold": §10.22. Focus moved to the browser's
events with the pointer, so the hook returns one ref and nothing else.

- **The hook listens to the browser.** `useTransientMessageController`
  attaches the browser's own `mouseenter` and `mouseleave` to the message's
  element and returns one ref for it, in place of its two pointer handlers.
  Focus keeps its handlers; React passes focus events on as they are.
- **A failing check first.** Unit: a `mouseover` from a managed element
  with no `mouseout`, the browser's `mouseenter`, then 5 s; the message
  must stay. Browser: the probe above, run before and after, not kept, as
  for F-51.
- **Not recommended:** moving the test's pointer in two steps. It would
  hide the defect.

### 10.22 F-88 fixed: the clock takes its holds from the browser's events, 2026-12-27

On the maintainer's "Fix the hold". The cause is §10.21. On "Yes, commit
ws-28 and the hold fix to main" the fix is one commit on `main` with
WS-28, the commit that holds this section.

#### What is built

- **One ref.** `useTransientMessageController` returns a ref for the
  message's element, in place of four React handlers. On that element it
  listens to the browser's own `mouseenter`, `mouseleave`, `focusin` and
  `focusout`. The browser sends `mouseenter` when the pointer arrives,
  whatever became of the element it came from.
- **Focus moved with the pointer.** §10.21 recommended that focus keep its
  React handlers. It moved too, so a caller binds one thing and cannot bind
  half. The focus rule is unchanged: focus that moves inside the message
  keeps the hold.
- **`enabled` is gone.** Both callers passed it to say whether the message
  was rendered. The ref knows that, so a message is counted while its
  element is attached and held while it is not.
- **A second defect closes with it.** An element removed under the pointer
  gets no leave. The old hook then kept the pointer's hold, and the next
  message of the same caller never ran out. Only the membership panel keeps
  its clock across messages, so only it was exposed. From source; the old
  hook was not run for it. The pointer's and the focus's holds now go with
  the element.
- **Callers.** The status line's confirmation and the membership panel's
  confirmation put the ref on their element. The status line's lint
  exemption for pointer handlers on text is gone with the handlers.

#### What changed for the analyst

- A timed message under the pointer stays, also when the pointer's first
  event after a removal lands on it.
- Nothing else is visible: no paint, text or timing changed.

#### Tests

- **Failing first.** `holds a message when the pointer arrives from a
  removed element` sends a `mouseover` that names a surviving ancestor, no
  `mouseout`, and `mouseenter`. On the starting hook the message was
  dismissed (`f88-unit-before`); on the changed hook it stays, and it
  leaves 3 s after a `mouseleave`.
- **The attached rule.** `counts a message only while its element is
  attached` has no run on the starting hook, which had no such rule. Three
  parts of the change were switched off in turn, and each run failed this
  title alone: the first hold (`f88-off-initial-hold`), the release at
  detach (`f88-off-detach-release`) and the hold at detach
  (`f88-off-detach-hold`).
- **The older hover test** now sends `mouseenter` and `mouseleave`, the
  events the hook hears, with the same expectations.
- **Both titles are registered** in `tools/test_families/web.application.json`.

#### The forced order, again

The probe of §10.21 on the changed hook, not kept (`f88-probe-after`):

- The page recorded the same events: one `mouseover` on the notice from the
  section, no `mouseout`.
- The notice was there 6 s later, with the pointer on it.
- The pointer then moved to the work area, and the notice left within
  5.5 s.

On the starting hook the notice left under the pointer, twice
(`ws28-probe-hold-f`, `-g`).

#### What ran

| Check | Result |
| --- | --- |
| Clock's unit row, before | Fails on the new title (`f88-unit-before`) |
| Clock's, status line's and membership panel's unit rows | 3 pass (`f88-unit-after`, `f88-unit-after-2`) |
| Three switched-off runs | Each fails the second new title only |
| Format, types, frontend lints, dead-code gate, generated and catalog source checks | Pass |
| Affected rows of the whole uncommitted change | 1,686 pass (`f88-affected-a`) |
| Delete row | Pass (`f88-browser-a`) |
| Five membership browser rows and the membership accessibility row | 6 pass (`f88-browser-members`, `f88-browser-members-a11y`) |
| Delete row, 24 repetitions under CPU load | 24 pass (`f88-stress-delete`) |
| `make lint-markdown` | Pass |

- **No suite ran.** No paint changed, so the visual suite did not run. The
  rows above are the ones that show a timed message or rest a pointer on
  one.

#### Limits

- **The stress is weak evidence.** The failure came once in 12 before. If
  it still came at that rate, 24 passes would happen about one time in
  eight. The forced-order probe is the proof.
- **The probe is not kept.** It needs a busy page and a raw pointer event
  on the real clock, about 15 s a run. The unit check keeps the rule.
- **The focus holds have no browser check.** No timed message holds a
  focusable part today. The unit test covers them.
- **The missed leave** was shown in the unit test only.
- **Not run:** `make check`, `make ci`, `make release-check`, a seeded
  review, the browser suites whole.

#### The checkout

The fix adds four files to WS-28's 27: the hook, its unit test, the status
line and the membership panel. It also changes three files WS-28 already
holds: the `web.application` catalog file with the regenerated render
index, and the source guide of `apps/web/src/shared`. A commit of both
takes 31 files and leaves out the other session's specification edits and
the two untracked trackers. The commit that holds this section does so.

### 10.23 WS-29 reread at `main@514e6a161`, 2026-12-27

On "Read the current state, and update WS-29" the workstream was read
again against the tree and rewritten: its row in §10.5, its five gaps in
§10.3, three findings (F-89 to F-91), five decisions (D-27 to D-31) and
three units to draft (OS-33 to OS-35). Only this tracker changed. No
product, test, specification or generated file changed, and no harness run
or review session was started for it.

#### What moved since the plan

| Fact | State on 2026-12-27 |
| --- | --- |
| `main` | `514e6a161`, 31 commits ahead of `origin/main` (`dbc05f8d8`). The nine commits of this iteration end at `0f365248c`; 22 commits of other threads lie above it. None is pushed. |
| What the 22 changed in the client | 66 files under `apps/web/src` and `packages/ui-contracts`, 57 of them in the Report builder: charts and further diagram types, deck icons, the Mermaid text field on CodeMirror (`cd4625356`), marked changes (`bce2e1ee6`) and deck fonts. The workbook changed in five files of the Assessments work, four of them tests. The control layer changed only in `icons.tsx`. |
| Design | 0.19.1 at `HEAD`: the Report builder authoring thread's units moved it from 0.18.0, and §13.2 now makes the drawer's Mermaid text field an instance of the text field family. The checkout also holds, uncommitted, the graph drawing thread's 0.20.0 (unit GD-2: the Graph view of Network Analysis gets two tabs, `Drawing` and `Lists`). |
| The main checkout | Another session's uncommitted work: 80 changed files, most of them Go, with two test files of the client, two catalog files and eight specification files, and ten untracked files, two of them trackers (`cross-owner-residual-gaps-tracker.md` and `network-flow-graph-drawing-tracker.md`). While this was read, one harness run was active from this checkout and one from `.claude/worktrees/nf-graph-ws1`. |
| Other threads in the same files | Report builder authoring: its WS-8, WS-9, WS-10, WS-13 and WS-15 are open; WS-10 replaces the slide canvas's text box with a ProseMirror editor and keeps speaker notes and titles plain text boxes. Graph drawing: its units are adopted and its WS-1 to WS-6 are open; its plan names `NetworkFlowExplorationPanel.tsx` and `NetworkFlowQueryControls.tsx` and adds a folder `networkFlow/graphDrawing/`. Cross-owner gaps: server work, and one stale unit test of the Timeline evidence panel. None plans a field, a field group, a menu or a disclosure part. |
| Dependencies of the workstream | Met: G-68 is built (§10.18), unit OS-30 is adopted, and D-21 and D-24 are accepted. |
| The scratchpad | Emptied by a host restart at about 19:19 local time. The scan scripts and backups of WS-20 to WS-28 are gone, and the two scans below are new. |

#### Method

Two scans of production source under `apps/web/src`; tests, test support
and the measurement fixtures are left out. `scan_native.py` reads each JSX
opening tag of ten elements to its end with brace depth tracked, so an
attribute is read from the tag it stands on and a tag split over lines is
seen whole. `scan_labels.py` reads each `label` to its closing tag and
sorts it by what it holds. Both also ran on extracted copies of
`dbc05f8d8` and `0f365248c`, to tell a change from a miscount. They are
kept in the session scratchpad under `ws29/`, which a host restart clears;
this paragraph is enough to write them again.

Read by eye: the 44 `input` tags whose type is no literal, the 37
`summary` tags, the 16 `disabled` expressions of the field sets, the
fields of nine files that may be editors and not fields, the rule in
`biome.json`, the layer's parts and its stylesheet rules for a field group
and a label, `DiagramTextField.tsx` with its styles, and in Design §6 (the
type roles), §12.1, §12.2 before its matrix with the matrix's row names,
§12.5, §12.6 and the sentence of §13.2 on the Mermaid field. Read in part:
the opening, status and workstream table of each of the three other
threads' trackers.

#### Counts

Production source under `apps/web/src`, outside the layer's own file.

| Element | Count | By area | Note |
| --- | --- | --- | --- |
| `fieldset` | 49 in 39 files | Workbook 49. | 16 carry `disabled`. 23 take an inline style, 24 one of fifteen named objects, 2 none. |
| `label` | 144 in 65 files | Workbook 79, shell 46, Report builder 12, Network Analysis 7. | 116 name a field: 86 wrap it and 30 point at it. 28 wrap a checkbox or a radio. 25 carry `labelBlockStyle`. One fewer than at the plan: the Mermaid field's. |
| `summary` | 37 in 31 files | Workbook 27, Network Analysis 5, shell 4, imports 1. | 34 with neither a style nor a class, 3 that paint themselves. `DisclosureSummary`: 3 uses in 2 files. |
| `role="menu"` | 6 in 5 files | Workbook 3, shell 2, Report builder 1. | The shell's two are the account menu and its submenu. |
| `select` | 56 in 38 files | Workbook 40, shell 10, Report builder 5, Network Analysis 1. | Unchanged since the plan. |
| `textarea` | 25 in 23 files | Workbook 19, shell 3, Report builder 2, Network Analysis 1. | One fewer than at the plan: the Mermaid field's. |
| Text `input` | 70 | Shell 31, workbook 27, Report builder 11, Network Analysis 1. | Of 98 `input` elements in 55 files. |
| Checkbox and radio | 23 | Workbook 11, shell 8, Report builder 4. | And Network Analysis's choice wrapper, with 7 uses. |
| File `input` | 4 | Workbook 2, Network Analysis 1, shared 1. | The shared one is `FileSubmission.tsx`. |
| Suppressions of the native-element rule | 2 | Workbook 2. | Both in `useTimelineScalarRenderers.tsx`. |

The fields are 151: 56, 25 and 70. The plan's "about 145" took 35 of the
inputs for checkboxes, radios and file inputs, where 28 are.

#### What the read changes

- **G-67 and G-59.** Nothing but three line numbers. With D-31 two small
  findings of the same kind join G-59.
- **G-56.** The figures hold. Design names no type for a form label, so
  unit OS-33 states the layer's. A third of the workbook's field sets
  disable their contents, which is F-89.
- **G-57.** Six menu elements, not five. The disclosures are 37, not four,
  and 34 of them change their look when they convert, so that part now
  starts with a sort and waits for D-29. Design states neither a menu's
  room nor a disclosure's paint; units OS-34 and OS-35 do.
- **G-72.** 151 fields. The part takes the layer's hold for a field that
  goes unavailable while focused. It has a second box for the grid and
  canvas editors, so that the rule needs no exception, and it gives its
  rules as attributes for a field that is no native element, which the
  Mermaid field now is. How a text `input` is restricted is D-28.

#### The three parts

The workstream was one row and one commit. It is now three parts in this
order, and each ends with the question whether to commit it, so that each
reverts alone and each lands before `main` has moved far.

| Part | Gaps | Order inside | Ends with |
| --- | --- | --- | --- |
| A, removals and the candidate list | G-67 and G-59; with D-31 also F-83 and F-86. | G-67 first: its unit rows, which fail, then the list kept with the accepted page. Then G-59 site by site, each branch proved dead before it goes; the two Reference packs browser tests are corrected first. | No paint changes and no golden moves, but for a golden that shows a Reference packs count. The type lint, the dead-code gate and the affected rows. |
| B, groups, labels, menus, marks and disclosures | G-56 and G-57. | Units OS-33 and OS-34 are drafted and put first. G-56: the workbook's field sets, the labels area by area, then `labelBlockStyle` is deleted and `fieldset` restricted. G-57: the menu part and its five files, then the two conflict marks. The sort of the 37 disclosures is put with D-29 and unit OS-35, and they convert last. | One golden refresh for G-56 and one for G-57, each after every difference is reviewed. |
| C, fields | G-72; with D-30 a group's unavailable state; with D-31 the cases of F-78. | The part first, with its unit row for the six states, the hold and both boxes. Then the workbook, the shell, Network Analysis and the Report builder; then the rule. | One golden refresh. |

Units of this workstream change Design, which the checkout holds at
0.20.0, uncommitted, from another thread. A unit is drafted against the
text that is adopted when it is drafted, and applied after that thread's
commit or by hunk beside it, as the units of WS-23 were.

#### Not verified

- Nothing was rendered or run. F-89 is a reading: that a form loses focus
  this way is not shown.
- No site was read by eye beyond those named under Method. The 151 fields,
  the 144 labels and the 49 field sets are known from their tags, and the
  sort of the labels from a pattern.
- Whether an ancestor's rule paints the thirteen fields that carry neither
  a style nor a class.
- How many goldens each part moves. The visual suite holds 274, and none
  was compared.
- The Mermaid field's frame against the `text_input` rows, token by token.
- The other threads' trackers were read in part, and the code in their
  worktrees was not read.
- Design 0.20.0 was read in its first hunks only. Whether it changes a
  passage that OS-33 to OS-35 would touch is read when each is drafted.

#### The checkout

This step changes this tracker alone, and the change is uncommitted. The
other session's 80 changed and ten untracked files were not touched.

### 10.24 The sort of the disclosures (D-29), 2026-12-27

On the maintainer's "Accept all five". D-29 asks that each of the 37
disclosures outside the layer is read against what Design says of its place,
and that the sort is put to the maintainer with the paint each kind takes,
before any site converts. This section is that sort; unit OS-35 of §10.11
states its rule. Only this tracker changed.

#### Method

- `scan_disclosures.py`, in the session scratchpad, takes each `summary` that
  the scan of §10.23 found outside the layer and prints the opening tag of the
  `details` before it, the summary's content and the first of what follows it.
  Each site was then read in source where its label did not say what it opens.
- Design was read for every sentence on a disclosure, on expanding and
  collapsing, on technical details and on receipts: 39 paragraphs, of which
  four speak of such a place (unit OS-35 quotes them).
- The neighbours of the two Network Analysis disclosures and of the Return
  control's options were read, to see which commands each stands beside.

#### The kinds

| Kind | Sites | Paint with unit OS-35 | Paint today |
| --- | ---: | --- | --- |
| Opens its region in place, in a panel, a card, a form, a dialog or the inspector | 35 | A quiet button with the browser's marker | 32 have the browser's default paint. Three set a style: `Approved mapping` and `Event details` the button's type, `More details` the muted ink at weight 700. |
| Stands in a bar that holds secondary commands; its region is a popover | 2 | A secondary button with the browser's marker | A class rule of Network Analysis paints a secondary button, without a marker. |
| On the layer's part already | 3 | A quiet button with the browser's marker | Quiet. `Completed attachments` restores the marker, the Return control's options write "▾", `Identity` shows nothing. |

#### The 37 sites

By area: workbook 27, Network Analysis 5, shell 4, imports 1. The label is the
summary's text; where the text is built, the cell says of what.

| Site | Label | Opens | Variant |
| --- | --- | --- | --- |
| `CommittedSourcesPanel.tsx:385` | `Approved mapping` | Information | Quiet |
| `ImportUnitCard.tsx:106` | `Source preview` | Information; open on the first unit | Quiet |
| `ImportUnitCard.tsx:287` | `Copy local mapping draft` | A read-only text to copy | Quiet |
| `OrdinaryCreateNotice.tsx:95` | `Unfinished row (read only)` | Retained authoring; open | Quiet |
| `NoteCreateRecovery.tsx:102` | `Submission details` | Technical references | Quiet |
| `ContextualCreateRecovery.tsx:140` | `Creation receipt` | Technical references | Quiet |
| `ContextualReferenceControl.tsx:99` | `Reference ID` | A technical reference | Quiet |
| `CoordinationCreateRecovery.tsx:111` | `Submission details` | Technical references | Quiet |
| `WorkbookDecisionSupersessionRecovery.tsx:148` | `Decision receipt` | Technical references | Quiet |
| `AnchoredEvidenceOutcome.tsx:72` | `Submission details` | Technical references | Quiet |
| `useEntityWorkbookInspectorComposition.tsx:867` | `Manage aliases` | Fields and commands | Quiet |
| `useEntityWorkbookInspectorComposition.tsx:1102` | an information chip, one for each linked record | Information | Quiet |
| `WorkbookEntityMergeRecovery.tsx:151` | `Merge receipt` | Technical references | Quiet |
| `PartyLinkControls.tsx:267` | `Optional Party details` | Fields | Quiet |
| `IndicatorCanonicalAuthoring.tsx:141` | `Additional canonical details` | Fields | Quiet |
| `ObservationDetails.tsx:74` | `Observation provenance` | Information | Quiet |
| `IndicatorCreateOperationStatus.tsx:56` | `Canonical create receipt` | Technical references | Quiet |
| `WorkbookRecoveryPanel.tsx:307` | `Completed` | Completed notices | Quiet |
| `WorkbookCandidateQueryControl.tsx:58` | the field's label, then `ordering and filters` | Fields | Quiet |
| `SavedViewRecovery.tsx:324` | a label its caller gives | Information | Quiet |
| `WorkbookParkedGridDrafts.tsx:222` | Unsaved cells, with their count | Retained drafts and their commands | Quiet |
| `TimelineMentionsPanel.tsx:121` | `Mention details` | Information | Quiet |
| `TimelineMentionActionControls.tsx:93` | `Correction and resolution` | Fields and commands | Quiet |
| `TimelineMentionActionControls.tsx:400` | `More fields` | Fields | Quiet |
| `WorkbookInspectorSavedDetails.tsx:426` | `Inspect source whitespace` | The stored text | Quiet |
| `WorkbookHistoryPresentation.tsx:90` | `Event details` | Information and technical references | Quiet |
| `WorkbookInspectorFeedback.tsx:79` | `Technical details`, or a label its caller gives | Technical references | Quiet |
| `WorkbookInspectorShell.tsx:457` | `Record context` | Information | Quiet |
| `NetworkFlowSemanticGrid.tsx:859` | `Columns` | A popover of choices | Secondary |
| `IndicatorLinkDialog.tsx:470` | `Forget local recovery` | A destructive command | Quiet |
| `NetworkFlowQueryControls.tsx:276` | Advanced field filters, with their count | A popover of fields and commands | Secondary |
| `NetworkFlowQueryControls.tsx:389` | Applied filters, with their count | Information | Quiet |
| `NetworkFlowQueryControls.tsx:832` | `Applied diagnostic filters` | Information | Quiet |
| `IncidentMetadataPanel.tsx:384` | `Save with unknown outcome` | Information | Quiet |
| `ReferencePackAdminPanel.tsx:841` | `Version details` | Technical references | Quiet |
| `ReferencePackAdminPanel.tsx:894` | `Remove version` | A field and a destructive command | Quiet |
| `IncidentCreationForm.tsx:264` | `More details` | Fields | Quiet |

#### What changes on screen

- 32 disclosures get a pointer state for the first time, and the button's
  type: a line of inherited text becomes a command at least as high as the
  quiet button.
- The two in Network Analysis keep their paint and gain the marker before
  their label. Their class rule for a summary is deleted.
- `More details` of the incident form loses its weight of 700. `Approved
  mapping` and `Event details` keep the button's type, now from the layer.
- One summary holds an information chip and no text (the entity inspector's
  linked records). The chip stays its label, inside the quiet command.
- Of the three on the part, two lose their own marker handling, and `Identity`
  gains a marker.

#### Not settled here

- The Return control's options (F-92) are a menu drawn as a disclosure. The
  unit leaves them a quiet disclosure. Making them a menu of G-57's part is
  not planned.
- Whether a marker before the label suits a command whose region is a popover
  was not seen rendered. The alternative is that those two become buttons with
  an expanded state, as the workbook's `Columns` and `Filters` controls are,
  and leave the unit's scope.
- Nothing was rendered for the sort. The first conversion step of G-57
  captures one disclosure of each kind before the rest convert.

### 10.25 WS-29 part A: the candidate list and the removals, 2026-12-28

On the maintainer's "Start part A". Built in the session worktree of D-27,
`.claude/worktrees/ws29-part-a` on branch `ws29-part-a`, made from
`main@841a0602f` and bootstrapped there. `main` moved to `b3cce9846` during
the build and to `d2a394a3c` before the commit, and the part was moved onto
each. It is one commit on its branch, on `d2a394a3c`.

#### What is built

- **G-67, the candidate list.** A read of `useTimelineCandidates.ts` now
  carries the cursors of the pages before it. The page keeps two of them:
  the read whose rows are shown and the read last asked for. A page that
  is accepted makes the asked read the shown one. A read that fails or is
  superseded leaves the shown one alone. The page number, `Previous` and
  whether the list is paged are derived from the shown read, and Retry
  repeats the asked one. The two refs that were changed before the read are
  gone.
- **No bound.** The clause that owns these candidates is the
  `timeline.supersede` row of Core 03's table of flows: "A paged read of the
  Timeline base surface under its default query, independent of the working
  query." It states no bound for the list, so none is added.
- **G-59, `failedRead`.** The member is gone from the snapshot of
  `WorkbookCandidateDiscovery.ts` with its four writes. The type lint then
  named one more thing that only it had read, the `destination` parameter
  of the private `fail` method, and that is gone too.
- **G-59, Reference packs.** The three counts use `countNoun`. The panel
  reads `1 pack key selected`, `1 pack key shown` and `1 selected key is
  not in the rows shown:`. The two browser tests were corrected first; the
  functional one now also reads the count of selected keys.
- **G-59, the scalar key path.** Removed: the inspector return of
  `mapTimelineScalarEditorIntent` with its three `surface === "grid"`
  tests; the `surface` and `priorTimelineGridAnchor` inputs of that
  function, which nothing then read; the unreachable Tab arm of its last
  return; the grid test before a departure and the inspector test in
  `inspectorCanClose` in `useTimelineKeyboardController.ts`; and the
  inspector return of the blur handler in
  `useTimelineInteractionComposition.ts`.
- **G-59, the owner's `stale` input.** `GridSemanticStateInput` in
  `packages/grid-adapter/src/core.ts` no longer has the member. The
  adapter's own mark of a cell whose open editor was refused as
  `stale_target` is a member of a new type, `GridAdapterSemanticState`, in
  `semanticState.ts`, so an owner cannot pass it and the adapter still can.
  The marker and its class stay. Two comments that spoke of an owner's
  stale state are corrected, in `core.ts` and in `styles.css`.
- **F-83.** `handleMutationConflict` is gone from
  `useTimelineConflictProjectionAdapter.ts`, and with it
  `parseSameFieldConflict` from `workbookConflictModel.ts`, which had no
  other production caller.
- **F-86.** The tablists of `AccountSettingsDialog.tsx` and
  `WorkbookShellTopBar.tsx` take `tabListKeyTarget`. The account dialog
  still selects as the arrows move. The workbook's surface tabs still move
  focus only, and Enter or Space selects.

#### How each removal was confirmed

- **`failedRead`:** a text search of `apps/web` and `packages` finds no
  reader of the snapshot's member. The other uses of the name are locals of
  `useWorkbookEntityCandidates.ts`.
- **The scalar key path:** `TimelineScalarEditor.tsx` holds the constant
  `surface = "grid"` and is the only caller of the scalar key and blur
  handlers; `useTimelineScalarRenderers.tsx` holds the same constant. The
  `inspector` value enters only through `renderRelationshipEditor` of the
  inspector's sections, for the collection inputs.
- **Not removed: `useTimelineMutationCommands.ts:706`.** The plan named it
  "by inference only". It stands in `queueCollectionSave`, not in a scalar
  function, and the inspector surface reaches it. It is finding F-95.
- **The owner's `stale`:** no file of `apps/web` passes the member to a
  cell (D-21's trace, read again). After the split the type lint passes,
  which no owner that passed it would.
- **`handleMutationConflict`:** no other file names it.
  `parseSameFieldConflict` was then named only by its unit tests.

#### What changed for the analyst

- **Supersession editor.** After a `Next` or a `Previous` that fails, the
  page number and `Previous` still describe the rows shown. Before, the
  number had already moved, and a failed `Previous` dropped a page from the
  way back.
- **Reference packs.** The three sentences agree with a count of one, and
  `Clear selection` stands about 14 px further left beside the shorter
  text.
- Nothing else is visible. No paint changed.

#### Tests

- **Failing first, G-67.** A new file, `useTimelineCandidates.test.tsx`,
  with three titles in a new row,
  `web.workbook.regression.timeline_replacement_candidate_paging`. On the
  starting hook all three failed (`ws29a-g67-red2`): after a failed `Next`
  the position was not 2, after a failed `Previous` it was not 3, and
  after a denied read the page number was not 1. On the changed hook they
  pass (`ws29a-g67-green`).
- **The first run of that row is not evidence.** It ran out of heap
  (`ws29a-g67-red`) because the test made a new port on every render, which
  restarts the list each time. The test now makes one port.
- **The intent model's test.** Its first expectation passed the inspector
  surface with Escape and expected nothing. It now pins what Escape does on
  the path that remains: it closes the inspector when one can close, and is
  left to the editor when none can. Three other expectations lose the two
  inputs that are gone.
- **The controller's test.** The block that called the handler with the
  inspector surface is gone with the branch.
- **The conflict model's tests.** The two titles that called
  `parseSameFieldConflict` now call `parseSameFieldConflictPayload`, the
  parser the transport and the error policy use, with the same cases less
  the envelope. They are renamed from "envelopes" to "payloads" in the file
  and in the catalog.
- **The grid adapter's test.** The case that passed an owner's
  `{ active: true, stale: true }` passes `{ active: true, findMatch:
  "match" }`, and expects the description `Find match`. It still shows that
  an owner's second state is described under the active one and that an
  equal rerender changes no attribute.
- **F-86 has no new check.** The keys give the same tabs as before. The
  workbook's surface tabs are pressed by `WorkbookShellTopBar.test.tsx` and
  the account dialog's by the accessibility row of account settings.

#### `main` moved during the build

- **What moved.** While the first checks ran, another session landed one
  commit on `main` by fast-forward, `b3cce9846` ("Draw the Network Flow
  graph of an exploration result"): 42 files, the lockfile among them.
  Two of them are files of this part: `tools/frontend_source_ownership.json`
  and the generated render index.
- **What was done.** Nothing of the part was committed, so it was moved
  without a commit: the change was saved as a patch, those two files were
  put back to their committed content, the branch was fast-forwarded to
  `b3cce9846`, the ownership line was added again, the frontend packages
  were installed and `make generate` ran. The part is 24 changed files and
  one new file on `b3cce9846`.
- **Which checks are of which base.** The table says. The checks of the
  part's exit ran again on `b3cce9846`. The 70 browser rows and the 16 unit
  rows that only `ci` starts ran on `841a0602f` and were not repeated: the
  commit between changes Network Analysis and no file those rows load from
  this part.
- **It moved again before the commit.** When the maintainer asked for the
  commit and the landing, `main` stood at `d2a394a3c` ("Ask for no example
  row references in the Network Flow graph view"): twelve paths, ten of
  Network Analysis and its browser tests, its catalog file and the
  generated render index. The render index is the only file the part
  shares with it. The part moved the same way: the render index was put
  back, the branch was fast-forwarded and `make generate` ran. No package
  changed, so nothing was installed.
- **What ran on `d2a394a3c`.** The part's exit: the lints, the dead-code
  gate, both source checks and the affected rows, and the Reference packs
  visual row with the refreshed goldens. The visual suite whole, the
  browser rows and the rows that only `ci` starts were not repeated there.

#### Goldens

- **Ten captures differ, not one.** The plan expected "a golden that shows
  a Reference packs count". The row
  `web.design.visual.reference_pack_administration` takes ten captures that
  show the selection summary, and all ten differ.
- **Each difference is the three sentences.** In nine captures the
  differing pixels lie in one band 561 px wide and 95 px high, the summary:
  `1 pack key selected · 1 pack key shown`, with `Clear selection` about
  14 px further left, and `…key is not in the rows shown:`. In the tenth,
  `reference-pack-recovery-spacing`, they lie in the one line of the last
  sentence. Three were looked at enlarged, golden above capture; the other
  seven have the same band and the same count of differing pixels.
- **Nothing else differs.** The suite's baseline ran on both bases. 56 of its
  57 rows pass each time, and the ten errors of the failing row are all
  pixel differences (`ws29a-visual-baseline`, `ws29a2-visual-baseline`).
- **One refresh.** The goldens were copied, and
  `make browser-e2e-visual-update` ran once, on `b3cce9846`
  (`ws29a2-visual-update`). Compared by hash with the copy, these ten files
  changed and no other; the manifest changed with them. Two ordinary passes
  of the suite then pass, 57 rows each (`ws29a2-visual-pass-1`, `-2`).

#### What ran

All in the worktree, by public Make targets. "Old" is `841a0602f`, "new"
is `b3cce9846` and "last" is `d2a394a3c`, the base of the commit.

| Check | Base | Result |
| --- | --- | --- |
| G-67's row, before the change | Old | Fails on all three titles (`ws29a-g67-red2`) |
| G-67's row and the supersession editor's row, after | Old | 2 pass (`ws29a-g67-green`) |
| `make lint CHECK=types`, first run | Old | Named the unread `destination` parameter |
| Format, types, `CHECK=frontend`, `CHECK=frontend-boundary`, the dead-code gate, `source-check` `CHECK=generated` and `CHECK=catalog` | Old | Pass |
| Affected rows of the whole change | Old | 577 of 578 pass (`ws29a-affected-1`) |
| The one failing row, alone | Old | Pass (`ws29a-bootstrap-row`) |
| Reference packs browser row; account settings accessibility row | Old | 2 pass (`ws29a-browser-refpack`, `ws29a-browser-account`) |
| 16 unit rows that only `ci` starts | Old | 15 pass; one is a known failure of `main` (`ws29a-ci-*`) |
| 70 browser rows of seven files that press the Timeline's keys | Old | 70 pass (`ws29a-ci-module-timeline`, `-module-workbook`, `-web-design`) |
| Visual suite, baseline | Old | 56 of 57 rows pass; the Reference packs row fails on its ten captures (`ws29a-visual-baseline`) |
| Format, types, `CHECK=frontend`, `CHECK=frontend-boundary`, the dead-code gate, `source-check` `CHECK=generated` and `CHECK=catalog` | New | Pass |
| Affected rows of the whole change | New | 579 of 579 pass (`ws29a2-affected`) |
| Reference packs browser row; account settings accessibility row | New | 2 pass (`ws29a2-browser-refpack`, `ws29a2-browser-account`) |
| Visual suite, baseline | New | 56 of 57 rows pass; the same ten captures differ (`ws29a2-visual-baseline`) |
| Golden refresh, once | New | Ten goldens replaced (`ws29a2-visual-update`) |
| Visual suite, two ordinary passes | New | 57 of 57 rows pass, twice (`ws29a2-visual-pass-1`, `-2`) |
| Four rows that only `ci` starts: owner boundaries, generate drift and the two checker assurances of `web.architecture` | New | 4 pass (`ws29a2-ci-command-surface`, `ws29a2-ci-web-architecture`) |
| `source-check` `CHECK=generated`, after the refresh | New | Pass |
| `make lint-markdown` | New | Pass |
| `make generate`, types, `CHECK=frontend`, `CHECK=frontend-boundary`, the dead-code gate, `source-check` `CHECK=generated` and `CHECK=catalog` | Last | Pass |
| Affected rows of the whole change | Last | 579 of 579 pass (`ws29a3-affected`) |
| Reference packs visual row, with the refreshed goldens | Last | 2 of 2 rows pass (`ws29a3-visual-refpack`) |
| `make lint-markdown` | Last | Pass |

- **The affected set's one failure is not of this change.** The row is
  `app.server.process.required_bootstrap_failures_on_the_real_process_9dbfe1d620`,
  a Go test of the real server process: `missing_bootstrap_path` "timed out
  waiting for cmd/server exit". The change holds no Go file. The unit's
  pressure samples peak at 97.7% of CPU time stalled: the worktree was
  building its images for the first time, and three other sessions were
  running Make. Alone the row passes.
- **The one failing `ci` unit row is a failure of `main`.**
  `module.workbook.frontend_unit.verify_active_view_schema_id_selects_inspector_c_82f9499272`
  fails at `TimelineEvidencePanel.test.tsx:131`. It is F-1 of the
  cross-owner residual gaps tracker: the test expects a focused command to
  be disabled natively, which the layer's hold of WS-23 no longer does.
  That thread has repaired the test, uncommitted in the main checkout. It
  is not changed here.
- **Why browser rows ran.** The affected set of `check` holds no browser
  row. The removed branches stand in the handler every scalar key and blur
  of the Timeline passes through, in the grid adapter's cell state and in
  the workbook's surface tabs, and the unit rows mock the grid. So the rows
  of `keyboard.spec.ts`, `timeline-workbook.spec.ts`,
  `workbook-grid-autosave.spec.ts`, `workbook-inspector-edit.spec.ts`,
  `timeline.a11y.spec.ts`, `workbook-editing.a11y.spec.ts` and
  `workbook-shell.a11y.spec.ts` ran by row.
- **No aggregate ran.** `make check`, `make ci` and `make release-check`
  did not run, and of the browser suites only the visual one. `ci` counts
  652 rows as affected beyond those of `check`. 92 of them ran
  here: the 16 unit rows, 72 browser rows and four harness rows. The other
  560 did not: 532 browser rows and 28 shell and Go rows of harness and
  server owners. The counts are of the old base.

#### Findings recorded, not planned

Both were found while the branches of G-59 were confirmed, and both are in
the table of §10.2. Neither is removed: each is larger than the gap names.

- **F-94.** No key reaches the navigation half of the scalar key model.
  The controller handles the arrows, `Home`, `End`, Enter and Tab before
  the model is asked, so the model answers `close_inspector` or `none`, and
  its `save` and `navigate` answers and their executor are not reached.
  G-44 names this handling as a place it changes; it reads this finding
  first.
- **F-95.** `promoteToCommittedRowInspect` is false at every producer. The
  one expression that could set it is the site the plan named "by
  inference only". It stays, because the inference was not tested.

#### Limits

- **The scalar removal rests on reading and on rows that pass.** The
  surface is a constant at both callers. No probe counted which branch a
  key takes.
- **F-86's `Home` and `End` in the account dialog** are pressed by no test.
  The accessibility row presses its arrows, and the function's own rule is
  covered by the tablists of Network Analysis.
- **The load failure was not reproduced.** One row timed out once under
  load and passed alone. Its wait is `exitDeadline` in
  `internal/testutil/processtest`, another owner's.
- **Nothing was looked at in a seeded session.** The captures of the
  visual row are the only rendering that was seen.
- **On the commit's base only the exit ran.** The 70 browser rows, the 16
  unit rows that only `ci` starts, the four harness rows and the visual
  suite whole are of an earlier base. The two commits between change
  Network Analysis, its tests and its catalog; of this part's files they
  touch the ownership list and generated files only.

#### Where it stands

- **Committed:** part A is one commit on `ws29-part-a`, on `d2a394a3c`,
  the tip of `main` when it was made. It holds 36 changed files and one
  new file: 19 product and test files, two browser tests, ten goldens
  with their manifest, the catalog file, the ownership list, the
  regenerated render index, one source guide and this tracker. It is not
  pushed.
- **The landing.** The maintainer's word asks that `main` be
  fast-forwarded to that commit. The main checkout holds another
  session's uncommitted edit to the generated render index, the hash of
  the Assessments catalog. The landing carries that line onto this
  commit's copy there and recomputes `input_digest` by the generator's
  formula, as the landings of `b3cce9846` and `d2a394a3c` did. No other
  pending file of that checkout is a file of this commit.
- **Open after this part:** whether F-94 and F-95 are removed, and where.
  Parts B and C are not started.

### 10.26 WS-29 part B, G-57: the layer's menus and disclosures, 2026-12-28

On the maintainer's "Yes, start part b". Built in the session worktree
`.claude/worktrees/ws29-part-a`, on branch `ws29-part-a` at `63934c67e`,
the commit of part A. `main` was fast-forwarded to that commit before this
part began, and has since moved to `c21a987b4`, another thread's
documentation commit that touches no file of this part. Nothing of this
part is committed. G-57 is built but for its two conflict marks. G-56 was
built after this record was written (§10.27).

#### What is built

- **The menu part.** The layer has three parts for a menu, in
  `shared/controls/controls.tsx`: `Menu`, a surface that is the menu;
  `MenuPanel`, a surface that holds more than one menu; and `MenuItems`, a
  menu on a surface another part draws. The surface owns its paint
  (`surface-1`, a hairline border, `rounded-md`, the popover elevation),
  its scrolling, the band at an edge that cuts its items, the scroll that
  brings the focused item into it, and the room beside its control. An
  owner gives it a place, a size and the layout of its items through
  `MenuSurfaceStyle`, a type with no paint and no overflow. The rules are
  in `controlLayer.ts`; `menuRoom.ts` moved into `shared/controls/`.
- **The six menus.** No production file outside the part sets
  `role="menu"`. `More views` and the `Surfaces` menu are a `Menu` that
  takes the room above its control. The Sort menu is a `Menu` whose
  placement gives it the room under its control. The account menu is a
  `MenuPanel` with two `MenuItems`. The Report builder's menus are a
  `Menu`: under its button it takes the room there, at the pointer it
  takes the window's.
- **The disclosures.** The 37 native `summary` elements of §10.24 are
  `DisclosureSummary`: 35 quiet, and `Columns` and `Advanced field filters`
  of Network Analysis secondary. The layer's stylesheet gives the command
  of a disclosure `display: list-item`, so it keeps the browser's marker,
  with a box as wide as its label. Removed with them: the class rule of
  Network Analysis that painted a summary as a secondary button, the
  styles `detailsSummaryStyle` and `disclosureStyle`, two inline styles,
  the import assistant's rule for a summary's cursor, and `summary` from
  its focus rule.
- **The lint rule.** `noRestrictedElements` in `biome.json` restricts
  `summary` with `button`. A seeded native `summary` fails
  `make lint CHECK=frontend` with one error of that rule.
- **The golden.** The shell's visual test takes one more capture,
  `workbook-more-views-menu`: the open `More views` menu alone, opened from
  the keyboard at 1440 by 900. It is registered with no metadata rule and
  no Timeline profile, because it holds no generated text and no grid.
- **The guide.** `apps/web/src/shared/README.md` names the menu parts and
  the rule for a native `summary`.

#### What the plan had wrong

- **"Only `SystemViewSwitcher.tsx` limits its block size."** The Sort menu
  had a limit of `70dvh` and a placement that moved it over its control.
  The Report builder's menus had `max-block-size: calc(100vh - 14rem)`.
  Both are gone: the part's room replaces them.
- **The account panel's paint differed.** It drew `rounded-sm` and the
  panel elevation. On the part it draws `rounded-md` and the popover
  elevation, as the other menus do.
- **The `Surfaces` menu gets no scrolling check.** It has four items and
  opens above the status strip. In a supported window, 768 by 640 or
  larger, it cannot outgrow its room. `keyboard.spec.ts` presses its keys.
- **A menu under a Report builder button ends at the status strip**, not at
  the window's edge: the builder's body clips there. The check states that
  room.
- **The Return control's options keep their own glyph.** §10.24 said they
  lose it. Rendered with the browser's marker they drew `▸` beside
  `Return`, and the wider command moved the view bar 8 px in about 60
  captures. They are a menu drawn as a disclosure (F-92), so they stay as
  they were until that is decided, with a comment at the site. They are
  the one command of a disclosure that shows no browser marker.
- **The conflict marks are not converted.** See below.

#### The two conflict marks

- **Why not.** G-57 says they "become a layer part and the last two lint
  suppressions go". Unit OS-17's `chip.conflict` row is held, and its
  record says "G-57 keeps the conflict mark as a named native exception
  until then". The layer has no tone that draws the conflict colour. So
  the two suppressions in `useTimelineScalarRenderers.tsx` stay, and
  G-57's criterion "no suppression of the native-element rule remains" is
  not met.
- **The measurement OS-17 asked for.** By the tokens, a chip of the layer
  is 21.6 px high: a line of 15.6 px (13 px at 1.2), 4 px of padding and
  2 px of border. The mark is 18 px high, with text of 10.88 px at a line
  height of 1, and starts 4 px below the top of its cell. A compact row is
  24 px. A chip of the layer in the mark's place would end 1.6 px below a
  compact row. Computed from the tokens and the mark's style; not
  rendered.

#### What changed for the analyst

- **Disclosures.** The 37 commands now look and react as quiet or
  secondary buttons: the button's type in place of inherited text, the
  muted ink at rest, a pointer and a pressed state, a box at least 28 px
  high and 8 px of inset. Content below each moves down, by 8 px where the
  command was one line of text. `More details` of the incident form loses
  its weight of 700. `Identity` in the Work panel gains a marker.
- **Network Analysis.** `Columns` and `Advanced field filters` keep the
  secondary paint and gain the marker. Each is as wide as its label; the
  filter command no longer fills its cell. Each is 31.6 px high, as a
  secondary button is, where the class rule gave 32 px.
- **Account menu.** A rounder corner and a deeper shadow.
- **Sort menu.** It opens under its control and no longer moves over it.
  It is 16.4 px narrower: the part takes the size its owner states as the
  size of its box, and the old style added its padding and border to it.
  The `Surfaces` menu is narrower by the same amount for the same reason;
  that is by its style, and no golden shows it.
- **Report builder menus.** A hairline border in place of the strong
  hairline, and `rounded-md`. In a short window they scroll inside
  themselves.
- **Cut edges.** A menu that cannot show all its items shows a band at the
  edge that cuts them.

#### Tests

- **The part.** Two new titles in
  `package.ui.frontend_unit.control_layer_stylesheet` and one in
  `web.application.regression.control_layer_components`: the surface's
  paint and bands, the marker rule, that a caller cannot replace the role
  or the surface, the cut marks, the focused item brought into the
  surface, and the room above and below a control. With the marker rule,
  one band rule and the focus scroll switched off, both rows fail.
- **Menus in a short window.** `workbook-shell.a11y.spec.ts` opens the
  Sort menu at 1024 by 420. `report-builder.a11y.spec.ts` opens a slide's
  pointer menu at 1280 by 160 and the Block menu at 1280 by 260. Each
  must scroll, lie inside its room, mark the cut edge and reach its last
  item by keyboard. Each fails with its change switched off: the Sort
  menu lies 66 px over its control; the Block menu is 228 px high in a
  room of 86 px; the pointer menu is 196 px high in a window of 160 px.
- **Two first runs failed on the check itself.** At 1280 by 200 the
  slide's menu, 196 px high, did not have to scroll. The Block menu's
  room was stated to the window's edge, and it ends at the status strip.
- **One of each kind first.** Before the other 32 converted, `Record
  context` (quiet) and the two secondary commands of Network Analysis
  were captured and looked at.

#### Goldens

- **Two baselines.** The first, with the Return control's marker, had 132
  differing captures in 31 of 57 rows (`ws29b-visual-baseline`). With the
  options put back the second has 86 in 22 rows, and the new capture with
  no golden (`ws29b-visual-baseline-2`). Every error of both is a pixel
  difference or that missing golden.
- **Two of the 86 were not the conversion.** The shell's narrow and compact
  captures were 1 px higher from the view bar down. The new capture step
  stood before them, and focus on `More views` scrolls the work area by a
  pixel that stays (F-96). The step moved to the end of its test and takes
  the menu alone. Both captures then pass with their old goldens
  (`ws29b-shell-visual-3`).
- **Each of the other 84 is one of four kinds.**
  - A command of a disclosure drawn as a button, with the content below it
    lower.
  - In a capture anchored inside a scrolled inspector, lines 1 px higher
    or lower and a scrollbar thumb of another length. A disclosure above
    the anchor, out of view, changed from a line of text to a box of
    28 px, and the anchored form sits at another fraction of a pixel. By
    the anchor's code and the bands that differ; not probed.
  - The account menu's corner and shadow.
  - The Sort menu's width.
- **Two captures changed size.** Both are captures of one element.
  `workbook-inspector-destructive-confirmation` is 115 px high, from 102:
  its card holds a disclosure. `network-flow-analysis-filtered-empty-grid`
  is 398 px high, from 402: the controls above the grid are taller.
- **Looked at.** About 25 of the 84 were looked at, golden beside capture,
  enlarged where the difference is small. Five of those were looked at
  after the refresh, against the copy. The others were sorted by the band
  in which they differ.
- **One refresh.** The goldens were copied, and
  `make browser-e2e-visual-update` ran once (`ws29b-visual-update`).
  Compared by hash with the copy: 84 files changed, one is new, none is
  gone, and the 84 are the second baseline's 86 less the two shell
  captures. The manifest changed with them. Two ordinary passes of the
  suite then pass, 57 rows each (`ws29b-visual-pass-1`, `-2`).
- **Trigger.** Units OS-34 and OS-35 of Design 0.21.0, and G-57's one menu
  surface, whose border, corner and elevation Design does not state.
- **Viewport, masks, scroll, scope.** Unchanged for the 84. The new
  capture is of the menu element at 1440 by 900, with no mask.
- **Rows.** The 22 rows that failed in the second baseline; the shell's
  row holds the new golden only.
  - `module.entities.visual.capture_unresolved_token_resolved_chip_auto_reso_d3b74bd9d7`
  - `module.entities.visual.the_visual_harness_captures_unresolved_mention_a_4b882068c7`
  - `module.evidence.visual.capture_evidence_count_affordance_available_requ_cfada809e4`
  - `module.networkflow.visual.capture_deterministic_claimed_network_analysis_a_47b1c2cce6`
  - `module.networkflow.visual.capture_the_seeded_network_analysis_arrival_from_89d51000e6`
  - `module.savedviews.visual.capture_saved_view_selector_active_chips_grouped_3da7859cdc`
  - `module.workbook.visual.capture_anchored_evidence_metadata_party_selecti_8613833fa4`
  - `module.workbook.visual.capture_default_timeline_workbook_shell_with_vie_c06bbcbee0`
  - `module.workbook.visual.capture_inspector_details_relationships_evidence_a56cae74ea`
  - `module.workbook.visual.capture_referenced_by_collapsed_and_expanded_and_ec00c7e563`
  - `module.workbook.visual.contextual_task_decision_creation`
  - `module.workbook.visual.coordination_create_authoring_recovery`
  - `module.workbook.visual.decision_supersession_review_recovery`
  - `module.workbook.visual.indicator_lifecycle_authoring`
  - `module.workbook.visual.indicator_observations_authoring`
  - `module.workbook.visual.note_create_authoring_recovery`
  - `module.workbook.visual.ordinary_create_authoring_recovery`
  - `module.workbook.visual.timeline_capture_actions`
  - `web.design.visual.account_menu_root_and_nested_viewport_states_cef60727cc`
  - `web.design.visual.incident_creation_form_errors_pending_recovery_a_0d7c2a3cde`
  - `web.design.visual.metadata_editing`
  - `web.design.visual.reference_pack_administration`
- **Changed goldens**, each `<name>-linux.png` in
  `apps/web/e2e/visual-goldens`:
  `account-menu-controls-compact`, `account-menu-controls-narrow`,
  `account-menu-controls-short`, `account-menu-long-label-text-spacing`,
  `account-menu-long-label-zoom`, `account-menu-workbook-root`,
  `anchored-evidence-authoring`, `anchored-evidence-authoring-narrow`,
  `anchored-evidence-party-narrow`, `anchored-evidence-uncertain`,
  `anchored-evidence-uncertain-narrow`, `contextual-decision-authoring`,
  `contextual-decision-authoring-narrow`, `contextual-decision-recovery`,
  `contextual-decision-recovery-narrow`,
  `contextual-decision-references-narrow`,
  `contextual-task-request-authoring`,
  `contextual-task-request-authoring-narrow`,
  `contextual-task-request-references-narrow`,
  `coordination-handoff-authoring`, `coordination-lesson-authoring`,
  `coordination-recovery`, `coordination-source-narrow`,
  `coordination-status-review-authoring`,
  `decision-supersession-accepted`, `decision-supersession-review`,
  `decision-supersession-review-narrow`, `entity-mention-chip-states`,
  `evidence-affordance-states`, `incident-create-expanded-details`,
  `incident-create-initial`, `incident-create-pending`,
  `incident-create-recovery-short`,
  `incident-create-recovery-text-spacing`,
  `incident-create-recovery-zoom`, `incident-create-required-errors`,
  `indicator-lifecycle-authoring`, `indicator-lifecycle-authoring-narrow`,
  `indicator-observation-authoring`,
  `indicator-observation-authoring-narrow`, `linked-note-authoring`,
  `linked-note-authoring-narrow`, `linked-note-recovery`,
  `linked-note-recovery-narrow`, `linked-note-source-narrow`,
  `metadata-uncertain`, `network-flow-analysis-accepted-inspector`,
  `network-flow-analysis-filtered-empty-grid`,
  `network-flow-analysis-graph-contributors`,
  `network-flow-analysis-narrow-query-controls`,
  `network-flow-analysis-rejected-diagnostics`,
  `network-flow-analysis-seeded-arrival`,
  `ordinary-closed-retained-narrow`, `record-relationships-mention-chips`,
  `reference-pack-cancel-requested`, `reference-pack-canceled`,
  `reference-pack-catalog`, `reference-pack-failed`,
  `reference-pack-observation-recovery`, `reference-pack-queued`,
  `reference-pack-recovery-short`, `reference-pack-recovery-spacing`,
  `reference-pack-running`, `reference-pack-selection`,
  `reference-pack-submitted`, `reference-pack-succeeded`,
  `timeline-supersession-authoring`, `timeline-supersession-review`,
  `timeline-supersession-review-narrow`,
  `workbook-inspector-attached-edit`,
  `workbook-inspector-compact-actions`, `workbook-inspector-compact-edit`,
  `workbook-inspector-coordination-subgroup-narrow`,
  `workbook-inspector-destructive-confirmation`,
  `workbook-inspector-details`, `workbook-inspector-history`,
  `workbook-inspector-narrow-technical-details`,
  `workbook-inspector-public-error`,
  `workbook-inspector-referenced-by-collapsed`,
  `workbook-inspector-referenced-by-expanded`,
  `workbook-inspector-relationships`, `workbook-inspector-retained-draft`,
  `workbook-inspector-rollback-preview`,
  `workbook-view-bar-ordered-maximum-sort`.
- **New golden:** `workbook-more-views-menu-linux.png`.

#### What ran

All in the worktree, on `63934c67e`, by public Make targets.

| Check | Result |
| --- | --- |
| The part's two unit rows, after the change | 2 pass (`ws29b-unit-1a`, `-1b`) |
| The same rows with three rules of the part switched off | Both fail (`ws29b-unit-mut-a`, `-mut-b`) |
| The menu rows that existed: the workbook's query controls and shell rows, the account menu's row | 3 pass (`ws29b-menus-wb`, `ws29b-menus-acct`) |
| The shell's accessibility row with the Sort menu at 1024 by 420 | Pass (`ws29b-short-wb-1`); fails with the placement switched off (`ws29b-short-wb-mut1`) |
| The Report builder's accessibility row with its two short windows | Fails twice on the check's own sizes (`ws29b-short-rb-1`, `-rb-2`), then passes (`ws29b-short-rb-3`); fails with each of its two changes switched off (`ws29b-short-rb-mut1`, `-mut2`) |
| One disclosure of each kind, captured | Rendered as unit OS-35 states; the rows fail on pixels, as expected (`ws29b-kinds-nf-1`, `ws29b-kinds-wb-1`) |
| `make lint CHECK=frontend` with a seeded native `summary` | Fails with one error of the rule (`20261228T125356Z-p3440022`) |
| Format, types, `CHECK=frontend`, `CHECK=frontend-boundary`, the dead-code gate | Pass |
| `make generate`, after the catalog, ownership and capture edits | Exit 0 |
| Affected rows of the change, before the capture was registered | 739 of 739 rows pass; the run fails on the JSON shape check, which names the capture with no golden (`ws29b-affected-1`) |
| Visual suite, first baseline | 31 of 57 rows fail on 132 captures (`ws29b-visual-baseline`) |
| Visual suite, second baseline | 22 of 57 rows fail on 86 captures and the missing golden (`ws29b-visual-baseline-2`) |
| Two probes of the shell's visual row | The work area's scroll at each step (`ws29b-probe-1`, `-2`); the probe is removed |
| The shell's visual row with the capture step moved | Fails on the missing golden only (`ws29b-shell-visual-3`, `-4`) |
| `source-check` `CHECK=generated` and `CHECK=catalog`, before the refresh | Pass |
| Golden refresh, once | 84 goldens replaced, one new (`ws29b-visual-update`) |
| Visual suite, two ordinary passes | 57 of 57 rows pass, twice (`ws29b-visual-pass-1`, `-2`) |
| `source-check` `CHECK=schema` and `CHECK=generated`, after the refresh | Pass |
| Affected rows of the whole change, on the finished tree | 739 of 739 rows pass, and the run passes (`ws29b-affected-2`) |
| `make lint-markdown` | Pass |

#### Findings recorded, not planned

- **F-96.** Focus in the status strip moves the Timeline's work area by a
  pixel. It predates this part and is another owner's; the new capture
  met it.
- **F-97.** Seven overlays of the view bar are 16.4 px wider than the
  token that sizes them. The Sort menu no longer is.
- **F-92** stands: the Return control's options.

#### Limits

- **Not seen rendered:** the open `Surfaces` menu, the Report builder's
  menus, and the entity inspector's disclosure whose command holds an
  information chip. No golden shows them. Browser rows open the first
  two.
- **Menu paint ahead of Design.** Design §12.2 names the menu surface's
  colour only. Its border, corner, elevation and cut band are the part's.
  A unit for them is not drafted.
- **A capture that is one pixel wide of its box.** The `More views`
  capture is 417 px wide for a box of 416 px. The likely reason is that
  the menu starts at a fraction of a pixel; it was not measured. The
  width was the same in four runs.
- **Nothing was looked at in a seeded session.** The captures and three
  temporary images are the only rendering that was seen.
- **No aggregate ran.** `make check`, `make ci` and `make release-check`
  did not run. Of the browser suites only the visual one ran whole.

#### Where it stands

- **Uncommitted, in the worktree:** 63 changed paths besides the goldens,
  one of them a file moved (`menuRoom.ts`), with 84 changed goldens, one
  new golden and this tracker. Among the 63: six files of the layer (its
  stylesheet, its parts and their two tests), 45 product files of the
  menus and the disclosures, four browser test files, `biome.json`, the
  capture's registration, two catalog files, the ownership list, the
  golden manifest, the regenerated render index and one source guide. No
  specification file.
- **Open for the maintainer:** whether the held `chip.conflict` part of
  OS-17 is taken up, in a size that fits a compact row; whether a unit is
  drafted for the menu surface's paint; whether F-92, F-96 and F-97 are
  planned. Form A of unit OS-33 was adopted after this record was written.
- **Not started:** part C. G-56 was built after this record (§10.27).

### 10.27 WS-29 part B, G-56: field groups and labels, 2026-12-28

On the maintainer's "Adopt form A". Built in the session worktree
`.claude/worktrees/ws29-part-a`, on branch `ws29-part-a`, on top of G-57
(§10.26). `main` moved while the gap was built, each time by other
threads' commits that touch no product file of this part. The part was
moved onto its tip each time without a commit. The refresh and the last
runs were on `47703a6f0`; the part stands on `6fbf2418a`, a commit above
it that changes documentation only. Part B was not committed when this
record was written; "Where it stands" says what became of it. G-56 is
built and meets its four criteria.

#### What is built

- **The layer's rule.** In `controlLayer.ts` the legend of a `FieldGroup`
  and the label of a field take `{typography.compact-metadata}` whole, in
  `{colors.ink-muted}`: the role's family and letter spacing join the size,
  weight and line height the rule had. This is form A of unit OS-33.
- **A part for the text of a label.** `FieldLabelText` is a `span` with the
  label's attribute. A `label` that holds only its text is a `FieldLabel`.
  A `label` that also holds its field stays a native `label`, for its
  layout, and wraps the text that names the field in `FieldLabelText`.
- **Field sets.** The workbook's 49 native `fieldset` elements are
  `FieldGroup`. Production source holds 74 groups, 65 plain and 9 bounded,
  and one native `fieldset`: the part's own. Their frame resets are gone
  from 23 tags and 11 named styles. `workbookFormGroupStyle` is deleted and
  its six users take `workbookFormFieldsStyle`. The 16 groups with the
  native `disabled` pass it through.
- **Frames.** Six of the 49 drew a boundary and are `frame="bounded"`.
  Three stated a hairline: the import card's region group and the value
  lists of the boolean and the enumerated filter. Three stated no border
  and so drew the browser's own groove: the indicator's interval form, its
  supporting records, and the observation's indicator target. G-17 made
  such a group bounded (§9.23), and these follow it. Two more drew a frame
  the layer has none of, and a `div` inside the group now draws it: the
  two lines of the inspector's coordination sub-group, and the outline of
  the inspector's field editor.
- **Section titles.** Seven legends were typed as a section heading: the
  title of the generic workflow's, the note's, the coordination record's
  and the contextual create form, and `Task status`, `Anchor` and
  `Evidence metadata`. Each is now an `h4` in that type. Six name their
  group by `aria-labelledby`; the `Task status` group keeps the
  `aria-label` it had. The legends of the two candidate pickers lose their
  inline type and take the layer's.
- **Labels.** Of the 144 native `label` elements outside the layer, 29
  hold only their text and are `FieldLabel`; 86 hold their field and wrap
  their text in `FieldLabelText`; 28 wrap a checkbox or a radio and are
  unchanged; one has only hidden text and is unchanged. Three of the
  converted stand in a row of commands and take `row="command"`: `Find`,
  `Timeline presets` and `Group:`. By area: the shell 11 and 27, the
  workbook 9 and 59, the Report builder 9 and none. Production source now
  holds 33 `FieldLabel` and 86 `FieldLabelText`.
- **`labelBlockStyle` is deleted**, in both its definitions, with its 26
  uses on an element. A label that held its field takes `fieldStackStyle`
  or `fieldCellStyle`, which hold layout only; a `FieldLabel` takes none.
  The search field of the incident directory states the muted ink for its
  icon, which had taken it from the label.
- **The lint rule.** `noRestrictedElements` in `biome.json` restricts
  `fieldset` with `button` and `summary`. The harness specification states
  no rule content for the frontend lints (§9.16), so the element joins by
  configuration.
- **The browser check.** `expectFieldNamesOnControlLayer` runs inside
  `expectAllInteractiveControlsNamed`, which has 49 awaited calls in 23
  accessibility specs and the visual harness spec. It fails on a shown
  `label` of a text field or a select whose visible text is outside the
  layer, on a label's text or a legend whose computed type or ink is not
  the role's, and on a legend of a group outside the layer. A legend
  inside a menu is not compared (F-100).
- **The guide.** `apps/web/src/shared/README.md` states the two forms of a
  label, the section title that names a group, the rule for a native
  `fieldset` and the browser check.

#### Decisions taken in the build

Each is the builder's, and each can be overturned without another.

- **The text of a label, not the label, takes the type.** 86 labels hold
  their field. The role on the `label` would reach the field and a message
  inside it through inheritance. The alternative was to split each into a
  label and a field joined by `id`; that is G-72's ground, where the fields
  themselves move to the layer.
- **Seven section titles are headings.** Form A gives a legend the compact
  role. A title that heads a section of the inspector would then read like
  the label of the field under it, as the first capture of `Anchor` and
  `Evidence metadata` showed. Design §6.2 gives an inspector section the
  section heading type, so the title keeps it as a heading and the group is
  named from it. The alternative is seven compact legends.
- **A group that drew the browser's frame keeps a boundary.** It follows
  G-17. The alternative is three plain groups.
- **The check reads the role beside each part.** A probe at the page's
  root missed a reader's text spacing that a test scopes to one dialog.
- **The Sort menu's two group names are left as the layer draws them**
  (F-100).

#### What the plan had wrong

- **"Form labels use `FieldLabel`."** That fits the 29 labels that hold
  only their text. The other 86 needed the new part.
- **"Workbook field sets lose their own frame resets."** Eight of the 49
  drew a frame, three of them the browser's own, which no style stated and
  no scan for `border` finds. The first conversion left those three
  without one; the review of the captures found it.
- **Nothing was said of a legend typed as a heading.** There were seven.
- **"`labelBlockStyle` with 33 uses in seven files."** It had 26 uses on
  an element in seven files. The name occurred 35 times in nine files,
  with its two definitions and its imports.
- **"The 145 native `label` elements."** 144 stood outside the layer, as
  the reread counted.

#### What changed for the analyst

- **Labels of text fields and selects** are 12 px at weight 600 in the
  condensed face and the muted ink, on a line of 15.6 px. Before, an
  administration label was 13.1 px at weight 700; a label in a workbook
  form was 14 px at weight 400 in the primary ink; a label in a view bar
  overlay was 13.1 px in the muted ink. This is every area: sign-in,
  account settings, deployment users, the incident directory, incident
  creation, metadata, memberships, the audits, reference packs, the saved
  view actions, the filter editor, the inspector's forms, the conflict
  resolver and the supersession editor.
- **Forms are shorter.** A label's line is 15.6 px where it was about
  19 px. The filter editor ends 10 px higher after three fields.
- **Labels and legends already on the layer change face** to the condensed
  family: Network Analysis's query controls, mapping dialog, delete dialog
  and rejected rows, the import's file label and the Report builder's.
- **`Group:` in the view bar** takes the commands' type, 13 px at weight
  600 in the muted ink. The select and `Columns` beside it stand 3 px
  further right.
- **Section titles in the inspector's forms** stand 2 px further left,
  level with their fields, and the content under each is 8 px lower: a
  heading is an item of the group's grid and a legend was not.
- **Three groups of the indicator forms** show a hairline boundary with
  8 px of inset in place of the browser's two-pixel groove.
- **The Sort menu's `Applied sorts` and `Add sort`** are small muted
  labels where they were 14 px text (F-100).
- **Two filter selects of the deployment users panel** are narrower: their
  columns follow their labels.
- **No text changes.**

#### Tests

- **The rule.** New assertions inside registered titles of
  `package.ui.frontend_unit.control_layer_stylesheet` (the rule's six
  declarations) and of
  `web.application.regression.control_layer_components` (`FieldLabelText`
  in a native label).
- **The browser check, proved by a mutation.** With the layer's type rule
  switched off, `module.networkflow.accessibility.indicator_link_keyboard_recovery`
  and `web.design.accessibility.account_settings_forms_radios_recovery_71b288da44`
  fail on every label and the legend in sight (`ws29g56-a11y-mut-2`,
  `-mut-3`). A first mutation run passed where it should fail
  (`ws29g56-a11y-mut-1`): its row audits a recovery state that shows no
  label and no legend.
- **Before the labels converted** the account settings row failed on the
  check (`ws29g56-audit-red-1`), and passes after
  (`ws29g56-audit-green-1`).
- **The check failed one row on itself.** In the whole accessibility suite
  `indicator_link_keyboard_recovery` failed: "lineHeight: 18px, not
  15.6px" (`ws29g56-a11y-1`). The test scopes a reader's text spacing to
  the dialog, and the check read the role at the page's root. Reading it
  beside each part repaired it (`ws29g56-a11y-nf-2`).
- **The lint rule.** A native `fieldset` seeded in
  `WorkbookTimelinePresets.tsx` fails `make lint CHECK=frontend` with one
  error of `lint/correctness/noRestrictedElements`
  (`20261228T144126Z-p160981`). The file was restored from a copy.
- **The three boundaries.** `indicators.a11y.spec.ts` runs
  `expectFieldGroupBoundariesFromTokens` and requires a solid top border on
  the three groups. Both rows failed before the change, "Expected: solid,
  Received: none" (`ws29g56-a11y-red-ind`), and pass after
  (`ws29g56-a11y-green-ind`).
- **The section titles.** A registered title of
  `anchoredEvidenceAuthoring.test.tsx` requires `Anchor` and
  `Evidence metadata` as headings of level 4. It failed before the change
  (`ws29g56-unit-red-c`) and passes after (`ws29g56-unit-green-c`).

#### Goldens

- **Two baselines.** The first, after the labels converted, on
  `3c813008d`: 35 of 57 rows fail on 184 captures
  (`ws29g56-visual-baseline`). The second, with the three boundaries and
  the three headings below: the same 184 captures in the same 35 rows
  (`ws29g56-visual-baseline-2`). Every error of both is a pixel
  difference, but for one fixture error at the teardown of a Network
  Analysis row, which that fixture raises whenever its test failed. No
  capture changed size and none is new.
- **How they were read.** Each differing capture was cropped to the box
  that differs, golden beside capture. 35 differ only in the view bar's
  band, between 45 and 75 px from the top. 51 of the 184 were opened, at
  least one of each family of captures and each kind of authoring form at
  its full width. The others were sorted by family and by the box that
  differs, and were not opened.
- **The review changed the build twice before the refresh.**
  - The indicator's interval form, its supporting records and the
    observation's indicator target had lost the browser's frame. They are
    bounded now.
  - `Anchor` and `Evidence metadata` had become compact legends, alike to
    the `Title` label under them. With `Task status` they are headings
    now, as the four form titles already were.
- **Each difference is one of seven kinds.**
  - `Group:` in the view bar in the commands' type, with the select and
    `Columns` 3 px further right. It is in every capture that shows the
    workbook's view bar.
  - A label in the compact role, with the lines under it higher.
  - The condensed face on a label or a legend that was the layer's
    already.
  - A section title as a heading: 2 px further left, the content 8 px
    lower.
  - A hairline boundary in place of the browser's groove, in the four
    indicator captures.
  - The Sort menu's two group names as compact legends (F-100).
  - In a capture anchored inside a scrolled panel, lines 1 or 2 px higher
    or lower: a label above the anchor, out of view, is shorter. By the
    bands that differ; not probed.
- **One refresh.** `make browser-e2e-visual-update`
  (`ws29g56-visual-update`), on `47703a6f0`, after the 275 goldens were
  copied. By hash against the copy it replaced 184 goldens, the reviewed
  list and no other. None is new and none is removed.
- **Trigger.** G-56 as built: the layer's label and legend rule in form A
  of unit OS-33, the 115 converted labels, and the workbook's 49 field
  sets on the layer.
- **Viewport, masks, scroll, scope.** Unchanged for the 184. No capture
  step, mask or registration changed. One wait of
  `coordination.visual.spec.ts` reads the form's title as a heading, where
  it read a legend.
- **Validation.** Two ordinary passes of the visual suite after the
  refresh, 57 of 57 rows each (`ws29g56-visual-pass-1`, `-2`).
- **With G-57.** 70 of the 184 were replaced by G-57's refresh as well.
  Part B as a whole changes 198 goldens and adds one.
- **Rows.** The 35 rows that failed in both baselines.
  - `module.auth.visual.capture_the_anonymous_auth_gateway_across_initia_755030aa99`
  - `module.collaboration.visual.capture_presence_markers_same_field_conflict_res_f0a62c52a1`
  - `module.collaboration.visual.the_visual_harness_asserts_same_field_conflict_m_c472bd3f9c`
  - `module.collaboration.visual.the_visual_harness_asserts_syncing_same_field_co_df11cd99bc`
  - `module.entities.visual.capture_unresolved_token_resolved_chip_auto_reso_d3b74bd9d7`
  - `module.entities.visual.the_visual_harness_captures_unresolved_mention_a_4b882068c7`
  - `module.evidence.visual.capture_evidence_count_affordance_available_requ_cfada809e4`
  - `module.networkflow.visual.capture_deterministic_claimed_network_analysis_a_47b1c2cce6`
  - `module.networkflow.visual.capture_the_seeded_network_analysis_arrival_from_89d51000e6`
  - `module.savedviews.visual.capture_saved_view_selector_active_chips_grouped_3da7859cdc`
  - `module.timeline.visual.the_visual_harness_captures_a_deterministic_time_a19d57e206`
  - `module.workbook.visual.capture_anchored_evidence_metadata_party_selecti_8613833fa4`
  - `module.workbook.visual.capture_default_timeline_workbook_shell_with_vie_c06bbcbee0`
  - `module.workbook.visual.capture_inspector_details_relationships_evidence_a56cae74ea`
  - `module.workbook.visual.capture_referenced_by_collapsed_and_expanded_and_ec00c7e563`
  - `module.workbook.visual.capture_save_state_pending_replay_transaction_re_70f3e80a67`
  - `module.workbook.visual.contextual_task_decision_creation`
  - `module.workbook.visual.coordination_create_authoring_recovery`
  - `module.workbook.visual.decision_supersession_review_recovery`
  - `module.workbook.visual.indicator_lifecycle_authoring`
  - `module.workbook.visual.indicator_observations_authoring`
  - `module.workbook.visual.note_create_authoring_recovery`
  - `module.workbook.visual.ordinary_create_authoring_recovery`
  - `module.workbook.visual.preferences`
  - `module.workbook.visual.timeline_capture_actions`
  - `web.design.visual.account_menu_root_and_nested_viewport_states_cef60727cc`
  - `web.design.visual.account_settings_editing_states_5af731dc29`
  - `web.design.visual.administrative_audit_browsing`
  - `web.design.visual.incident_creation_form_errors_pending_recovery_a_0d7c2a3cde`
  - `web.design.visual.incident_import_workflow`
  - `web.design.visual.lifecycle`
  - `web.design.visual.membership_audit_browsing`
  - `web.design.visual.membership_management_visual`
  - `web.design.visual.metadata_editing`
  - `web.design.visual.reference_pack_administration`
- **Changed goldens**, each `<name>-linux.png` in
  `apps/web/e2e/visual-goldens`:
  `account-menu-controls-narrow`, `account-menu-deployment-root`,
  `account-menu-directory-root`, `account-menu-workbook-root`,
  `account-settings-appearance-conflict`,
  `account-settings-appearance-dirty`,
  `account-settings-appearance-pending`,
  `account-settings-appearance-recovery`,
  `account-settings-profile-conflict`, `account-settings-profile-dirty`,
  `account-settings-profile-long-name`, `account-settings-profile-pending`,
  `account-settings-profile-recovery`, `account-settings-security`,
  `administrative-audit-empty`, `administrative-audit-inspected`,
  `administrative-audit-inspected-narrow`,
  `administrative-audit-inspected-zoom`, `administrative-audit-loading`,
  `administrative-audit-page-two`, `administrative-audit-stale`,
  `administrative-audit-unavailable`, `anchored-evidence-authoring`,
  `anchored-evidence-authoring-narrow`, `anchored-evidence-party-narrow`,
  `anchored-evidence-uncertain`, `auth-200-zoom`, `auth-focused`,
  `auth-initial`, `auth-invalid-credentials`, `auth-invalid-mfa`,
  `auth-loading`, `auth-mfa-required`, `auth-mobile`, `auth-reduced-motion`,
  `auth-service-unavailable`, `auth-submitting`,
  `collaboration-conflict-resolver`, `collaboration-grid-blocked-conflict`,
  `collaboration-grid-conflict-resolver`,
  `collaboration-grid-conflict-resolver-compact`,
  `collaboration-grid-conflict-resolver-narrow`,
  `collaboration-presence-markers`, `contextual-decision-authoring`,
  `contextual-decision-authoring-narrow`, `contextual-decision-recovery`,
  `contextual-decision-references-narrow`,
  `contextual-task-request-authoring`,
  `contextual-task-request-authoring-narrow`,
  `contextual-task-request-recovery`,
  `contextual-task-request-references-narrow`,
  `coordination-handoff-authoring`, `coordination-lesson-authoring`,
  `coordination-recovery`, `coordination-source-narrow`,
  `coordination-status-review-authoring`, `decision-supersession-accepted`,
  `decision-supersession-review`, `entity-mention-chip-states`,
  `evidence-affordance-states`, `incident-create-confirmed-handoff-failure`,
  `incident-create-expanded-details`, `incident-create-initial`,
  `incident-create-pending`, `incident-create-recovery-short`,
  `incident-create-recovery-text-spacing`, `incident-create-recovery-zoom`,
  `incident-create-required-errors`,
  `incident-directory-default-timeline-workbook-shell`,
  `incident-directory-narrow-desktop-workbook-shell`,
  `incident-import-access-retry`, `incident-import-action-checking`,
  `incident-import-action-unconfirmed`, `incident-import-admission-pending`,
  `incident-import-cancel-requested`, `incident-import-canceled`,
  `incident-import-empty`, `incident-import-failed`,
  `incident-import-handoff-unavailable`,
  `incident-import-observation-unavailable`,
  `incident-import-queued-indeterminate`, `incident-import-recovery-short`,
  `incident-import-recovery-text-spacing`, `incident-import-required`,
  `incident-import-running-determinate`, `incident-import-succeeded`,
  `indicator-lifecycle-authoring`, `indicator-lifecycle-authoring-narrow`,
  `indicator-observation-authoring`,
  `indicator-observation-authoring-narrow`, `lifecycle-closed`,
  `lifecycle-comfortable`, `lifecycle-compact`,
  `lifecycle-confirmed-refresh-failure`, `lifecycle-pending`,
  `lifecycle-reason`, `lifecycle-review`, `lifecycle-review-narrow`,
  `lifecycle-review-zoom`, `lifecycle-uncertain`, `linked-note-authoring`,
  `linked-note-authoring-narrow`, `linked-note-recovery`,
  `linked-note-source-narrow`, `membership-audit-comfortable`,
  `membership-audit-compact`, `membership-audit-cursor-recovery`,
  `membership-audit-empty`, `membership-audit-inspected`,
  `membership-audit-inspected-narrow`, `membership-audit-inspected-spacing`,
  `membership-audit-inspected-zoom`, `membership-audit-loading`,
  `membership-audit-stale`, `membership-management-comfortable`,
  `membership-management-compact`, `membership-management-pending`,
  `membership-management-role`, `membership-management-uncertain`,
  `metadata-comfortable`, `metadata-compact`,
  `metadata-confirmed-refresh-failure`, `metadata-conflict`,
  `metadata-dirty`, `metadata-loading`, `metadata-review-spacing`,
  `metadata-review-zoom`, `metadata-saving`, `metadata-uncertain`,
  `network-flow-analysis-accepted-inspector`,
  `network-flow-analysis-delete-dialog`,
  `network-flow-analysis-graph-contributors`,
  `network-flow-analysis-mapping-dialog`,
  `network-flow-analysis-narrow-query-controls`,
  `network-flow-analysis-rejected-diagnostics`,
  `network-flow-analysis-seeded-arrival`, `ordinary-closed-retained-narrow`,
  `ordinary-recovery-1280`, `ordinary-reference-authoring`,
  `record-relationships-mention-chips`, `reference-pack-cancel-requested`,
  `reference-pack-canceled`, `reference-pack-catalog`,
  `reference-pack-failed`, `reference-pack-observation-recovery`,
  `reference-pack-queued`, `reference-pack-recovery-short`,
  `reference-pack-recovery-zoom`, `reference-pack-running`,
  `reference-pack-selection`, `reference-pack-submitted`,
  `reference-pack-succeeded`, `timeline-grid-timeline-default`,
  `timeline-mutation-pending-replay-status`,
  `timeline-mutation-transaction-recovery-panel`,
  `timeline-mutation-transaction-recovery-panel-narrow`,
  `timeline-supersession-accepted`, `timeline-supersession-authoring`,
  `timeline-supersession-review`, `workbook-inspector-attached-edit`,
  `workbook-inspector-compact-edit`, `workbook-inspector-details`,
  `workbook-inspector-history`,
  `workbook-inspector-narrow-technical-details`,
  `workbook-inspector-public-error`,
  `workbook-inspector-referenced-by-collapsed`,
  `workbook-inspector-referenced-by-expanded`,
  `workbook-inspector-relationships`, `workbook-inspector-retained-draft`,
  `workbook-inspector-rollback-preview`, `workbook-preferences-comfortable`,
  `workbook-preferences-uncertain-narrow`, `workbook-preferences-unset`,
  `workbook-query-empty-text-spacing`,
  `workbook-query-saved-view-query-controls`,
  `workbook-view-bar-filter-editing-overflow`,
  `workbook-view-bar-long-columns`,
  `workbook-view-bar-maximum-pressure-base`,
  `workbook-view-bar-maximum-pressure-narrow`,
  `workbook-view-bar-ordered-maximum-sort`,
  `workbook-view-bar-saved-view-actions`,
  `workbook-view-bar-saved-view-clean`,
  `workbook-view-bar-saved-view-modified`, `workbook-view-bar-text-spacing`.

#### What ran

All in the worktree, by public Make targets. The base is named where it
matters; the part moved from `20abdd5b2` to `3c813008d` to `47703a6f0`,
and after the last run to `6fbf2418a`, which changes documentation only.
The accessibility suite ran whole because the new check runs inside every
accessibility spec and the affected set holds no accessibility row.

| Check | Result |
| --- | --- |
| The account settings accessibility row with the new check, before the labels converted | Fails (`ws29g56-audit-red-1`); passes after (`ws29g56-audit-green-1`) |
| `make lint CHECK=frontend` with a seeded native `fieldset` | Fails with one error of the rule (`20261228T144126Z-p160981`) |
| Format, types, `CHECK=frontend`, `CHECK=frontend-boundary`, on each base | Pass |
| The dead-code gate | Fails on `textLimit` only (F-98): on `20abdd5b2` (`20261228T144235Z-p171770`) and on `47703a6f0` (`20261228T154051Z-p603442`) |
| Affected rows of the whole change, on `20abdd5b2` | 739 of 739 rows pass (`ws29g56-affected-1`) |
| Accessibility suite, first run | 60 of 61 rows pass; one fails on the check itself (`ws29g56-a11y-1`) |
| That row with the check reading the role beside each part | Pass (`ws29g56-a11y-nf-2`) |
| Two accessibility rows with the layer's type rule switched off | Both fail (`ws29g56-a11y-mut-2`, `-mut-3`); a first run, on a row with no label in sight, passes (`ws29g56-a11y-mut-1`) |
| Visual suite, first baseline, on `3c813008d` | 35 of 57 rows fail on 184 captures (`ws29g56-visual-baseline`) |
| The anchored form's unit row and the two indicator accessibility rows, before the headings and the boundaries | Fail (`ws29g56-unit-red-c`, `ws29g56-a11y-red-ind`) |
| The same three rows, after | Pass (`ws29g56-unit-green-c`, `ws29g56-a11y-green-ind`) |
| Visual suite, second baseline | 35 of 57 rows fail on the same 184 captures (`ws29g56-visual-baseline-2`) |
| `make generate`, after each move onto `main`'s tip | Exit 0 |
| Golden refresh, once, on `47703a6f0` | 184 goldens replaced (`ws29g56-visual-update`) |
| Visual suite, two ordinary passes | 57 of 57 rows pass, twice (`ws29g56-visual-pass-1`, `-2`) |
| Accessibility suite, on the finished tree | 61 of 61 rows pass (`ws29g56-a11y-2`) |
| Affected rows of the whole of part B, on the finished tree | 740 of 740 rows pass, and the run passes (`ws29g56-affected-2`) |
| The task lifecycle browser row, which shows `Task status` | Pass (`ws29g56-tasks-1`) |
| `source-check` `CHECK=generated`, `CHECK=catalog` and `CHECK=schema`, after the refresh | Pass |
| `make lint-markdown` | Pass |

#### Findings recorded, not planned

- **F-98.** The dead-code gate fails on `main` for an export of another
  thread's commit.
- **F-99.** The name of a reference field in an authoring form keeps
  14 px text beside compact labels.
- **F-100.** The headings of a menu's groups are drawn three ways.
- **F-92, F-96 and F-97** stand.

#### Limits

- **133 of the 184 differing captures were not opened.** They were
  sorted by family and by the box that differs.
- **Not seen rendered:** the Report builder's nine converted labels. None
  of its 11 goldens shows one. `Task status` as a heading has no golden
  either; its browser row passes.
- **Captures anchored inside a scrolled panel** were explained by the
  bands that differ. None was probed.
- **26 labels that hold their field keep an ink or a size of their own.**
  It now reaches only the field or the message inside the label:
  `stackedLabelStyle` on 15, the sign-in's `.cartulary-auth-field` on
  four, `panelLabelStyle` on two, and five more. They go when the fields
  take the layer's type (G-72).
- **The check sees what an audit shows.** A label that no accessibility
  spec has in sight when it audits is not compared. A legend inside a
  menu is not compared.
- **A label beside a select outside a row of commands is compact**, as
  form A states: `Reference surface` in the source picker is one.
- **The functional and stateful browser suites did not run whole.** A
  search of the browser tests found none that selects a `label`, a
  `legend` or a `fieldset` in a way the conversion changes.
- **Nothing was looked at in a seeded session.** The captures are the
  only rendering that was seen.
- **No aggregate ran.** `make check`, `make ci` and `make release-check`
  did not run.

#### Where it stands

- **Committed, 2026-12-28.** On the maintainer's
  "Commit the working tree changes with a sensible message." part B
  is one commit on the branch `ws29-part-a`, the commit that holds this
  line, on `6fbf2418a`. That word did not cover moving `main`.
- **Landed, 2026-12-28.** On the maintainer's "Land it" `main` is
  fast-forwarded to the commit, `357f795a2`. `main` had not moved since
  the commit, so nothing was moved and nothing was run again. The main
  checkout keeps its 283 pending entries: the same status listing, and
  the same patch id of the pending changes outside the render index.
  Its render index holds the commit's copy with the three input hashes
  that were pending there, and the digest recomputed.
- **In that commit:** part B whole, G-57 and
  G-56. 133 changed paths besides the goldens, one of them a file moved,
  with 198 changed goldens and one new. Among the 133: 115 files under
  `apps/web/src` (the workbook 83, the shell 16, the Report builder 7,
  Network Analysis 4, `shared` 4, the imports 1), three of
  `packages/ui-contracts`, seven browser test files, `biome.json`, two
  catalog files, the ownership list, the capture's registration, the
  golden manifest, the regenerated render index and this tracker. No
  specification file.
- **Uncommitted, in the main checkout:** Design 0.21.0 and 0.22.0 with
  their Appendix J records, on another session's uncommitted 0.20.0.
- **G-56's criteria.** No production file holds a native `fieldset` but
  the layer's own; the lint rule is on and fails on a seeded one;
  `labelBlockStyle` is gone; the differing goldens were reviewed and
  refreshed once. All four are met.
- **Part B's criterion.** One point is not met, as §10.26 states: the two
  conflict marks keep their suppressions of the native-element rule.
- **Open for the maintainer:** whether the seven section titles stay
  headings;
  whether the name of a reference field becomes its group's legend
  (F-99); which type names a group in a menu (F-100); the dead-code gate
  on `main` (F-98); and, from §10.26, the held `chip.conflict` part of
  OS-17, a unit for the menu surface's paint, and F-92, F-96 and F-97.
- **Not started:** part C, G-72.
