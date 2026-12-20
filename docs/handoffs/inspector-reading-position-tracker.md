# Inspector reading position and opener row: specification drafts

Status: drafted on 2026-12-20. Units RP-1a, RP-2 and RA-1 (form A) were
adopted and applied on 2026-12-20 on the maintainer's "Adopt RP-1a, RP-2,
RA-1", RP-1a in the corrected wording the maintainer chose. Design is now
0.10.5; Core 04 gained AC-701; Appendix J holds the record. RP-1b and RP-3
remain proposed. Phase 3 of the remediation plan (2026-12-20, uncommitted)
made the client meet RA-1 and RP-1b; RP-1b gained a field-editor sentence
while it was built. Building it also produced RP-4, which says a scroll the
client makes is not newer user intent. RP-1b, RP-3 and RP-4 were adopted and
applied on 2026-12-20 on the maintainer's "Adopt all three"; Design is now
0.10.6, and Appendix J holds the record. Every unit is adopted.

Date: 2026-12-20.

## Source

Two gaps found after the twelve workbook inspector refactor stages.

- **G1, reading position.** The inspector body keeps a section in place
  when content above it finishes loading after the section was placed.
  Design §12.7 says which section is current but not where the body shows
  it, what late layout change may do, or what ends that. Only the source
  guide `apps/web/src/workbook/inspector/presentation/README.md` records
  it. One adopted §12.7 sentence, "the reverse transfer uses the current
  direct control without scrolling the body", forbids the correction the
  body makes when text spacing reflows Details.
- **G11, opener row.** Design §8.3 says the Inspect control's "Open state
  reflects the active row context". The view-bar Inspect control opens the
  row last selected by a pointer gesture or a row command, while the arrow
  keys move the active cell without selecting its row. Space, Alt+H and
  the Commands entry "Inspect selected record" all open the active cell's
  row.

Units RP-1a to RP-4 settle G1, and unit RA-1 settles G11. Each unit can be
adopted on its own, apart from the dependencies stated with it.

## Governing text

- Design §12.7 Inspector sections: the third and fourth `Design contract.`
  paragraphs (section retention, passive selection, explicit navigation,
  reverse transfer).
- Design §8.3A: the paragraph that begins "Design contract. An overlay
  MUST contain focus".
- Design §8.3 View-bar control table: the row "Inspector opener
  (Inspect)".
- Design §8.6: "Find match, Inspector context and bulk checkbox selection
  remain independent."
- Core 03 REQ-03-292, algorithm `open_inspector(origin,
  selected_record_id)`.
- Core 03 §2.5 Commands: "Commands MUST capture its semantic target".

## What the code does today

Checked on branch `workbook-inspector-refactor` after Phase 3, on the
uncommitted working tree.

- `workbookInspectorReadingPosition.ts` is the one owner of the inspector
  body's scroll position. Its state is `none`, `top` (the body shown from
  its top), `placed` (a section or target put at the usable top),
  `focused` (the control focus last moved to) or `reading` (the element a
  reader scroll left at the usable top). The latest event decides.
- The owner watches the body, its children and added children with one
  resize observer and corrects any drift of half a CSS pixel or more by
  scrolling the same amount. An element that leaves the body or loses its
  box ends its state.
- A scroll event is the reader's unless the owner's own write moved the
  body to exactly that position, or the body's size changed (a clamp).
  Navigation and History no longer keep their own markers.
- A field editor keeps its own control, caret and context in view
  (`workbookInspectorFieldReveal.ts`). While one holds focus, focus and
  scroll events leave the owner with no position.
- When the body resizes, the focused control is revealed again unless a
  reader scroll left it out of view (the Stage 6 rule).
- `workbookInspectorNavigation.ts` decides what to place and asks the
  owner to place it. The Details exception still applies: when only
  collapsed Record context precedes Details, the body is shown from its
  top. It indicates the current section from the owner's passive signal.
- `workbookInspectorCapacity.ts` decides between direct section buttons
  and the Sections chooser. It writes no scroll position.
- `useWorkbookHistoryReadContinuity.ts` asks the owner to hold the older
  History control while more history loads and to place the panel after a
  refresh. It writes no scroll position or ancestor style.
- Pending focus continuations (candidate pages, reference reads, the
  supersession review, mention reads, saved-tag removal) yield to newer
  user intent through one listener, `workbookUserIntent.ts`: focus, key,
  pointer, text input, wheel and touch. Scroll events no longer count; the
  owner's own scrolls had been retiring them (see RP-4).
- Focus reveals in reference and Party controls (`revealLocalFocus`) and in
  Timeline collection cells call the owner's `revealFocus` for the
  inspector body, so their scrolls are not mistaken for a reader's.
- `WorkbookViewBar.tsx`: the Inspect button selects the active cell's row,
  when it is a loaded saved record, before opening (RA-1).

## Units

### RP-1a: Reading position contract (Design §12.7)

Adopted and applied on 2026-12-20. Rechecking the draft against the client
before applying it showed that the body-top exception is not limited to a new
subject. The maintainer chose "Corrected wording (Recommended)", which is the
text below. The drafted sentence was "A new subject without an explicit
destination, whose body holds nothing above Details except collapsed record
context, is shown from its top instead."

Insert as a new paragraph after the §12.7 paragraph that ends "Passive
observation MUST NOT move focus or initiate a read."

> Design contract. Opening, reopening and choosing a section place that
> section, or the explicit target within it, at the usable body top, as far
> as the body's scroll range allows. When the placed section is Details and
> the body holds nothing above it except collapsed record context, the body
> is shown from its top instead. The body's reading position is its placed
> target, or its top when it is shown from its top. Later layout change
> elsewhere in the body, including content above the target that loads,
> expands or collapses, MUST NOT move the reading position. A placement ends
> when, after it is made, the reader scrolls the body, focus moves within
> the body, an owner reveals other body content, newer deliberate navigation
> places another target, the subject is retargeted, or the placed target is
> concealed or leaves the body. A scroll that only clamps the body to a
> changed size is not the reader's. A request that only brings an owner's
> target into view is not a placement. Layout change while a placement holds
> MUST NOT change the current section; once it ends, passive selection
> applies. Keeping the reading position MUST NOT move focus, initiate a read
> or open a disclosure.

Why: the behaviour exists and is tested, but no adopted text states it.
Without it, a reviewer cannot tell a correct hold from a stray scroll
write, and the "Sections: History" label can again name a section the
body no longer shows.

Scope: inspector scroll bodies only. The wording names no inspector
mechanism, so another scroll body could later adopt the same paragraph
(question Q-3).

### RP-1b: Focused control and reader scroll keep their place (Design §12.7)

Adopted and applied on 2026-12-20. Depends on RP-1a. Phase 3 built it. The last sentence was added while building it, because an
attached field editor already keeps its own control, caret and context in
view, and two owners scrolling the body for one control fought (the
lower-edge Edit reveal test failed until the owner stood back).

Insert after the RP-1a paragraph.

> Design contract. Focus moving to a control within the body makes that
> control the reading position; a reader scroll makes the element then at
> the usable body top the reading position. The more recent of the two
> decides, and either lasts until the other occurs or a new placement
> replaces it. A focused reading position MUST stay fully visible below
> sticky chrome. While an attached field editor holds focus, the editor's
> own reveal keeps its control, caret and context in view and the body has
> no reading position.

Why: RP-1a protects only placed sections. Tabbing into History, or
scrolling slightly, while content above is still loading currently lets
that content push the reader down, at 320 px out of view.

### RP-2: Reverse transfer keeps the reading position (Design §12.7)

Adopted and applied on 2026-12-20. Depends on RP-1a, which defines the
reading position.

On adoption, replace "the reverse transfer uses the current direct control
without scrolling the body." with "the reverse transfer uses the current
direct control without moving the reading position."

Why: when text spacing returns the Sections chooser to direct buttons,
Details reflows above the current section and the body must scroll to keep
that section in place. The adopted words forbid that scroll; what the
reader needs is an unchanged place.

### RP-3: Focus visibility pointer (Design §8.3A)

Adopted and applied on 2026-12-20. Depends on RP-1a.

On adoption, after "Focus MUST remain visible below sticky chrome." insert
"Inspector bodies also keep the reading position of §12.7."

Why: §8.3A is where a reader looks for focus visibility. The pointer adds
no rule, so it can be left out without effect.

### RP-4: Scrolling the client makes is not newer user intent (Design §8.3A)

Adopted and applied on 2026-12-20. Depends on RP-1a. RP-1b cannot hold
without it.

Insert after the RP-3 pointer in §8.3A.

> Design contract. Newer user intent, to which a pending focus
> continuation yields (Core 03), is user input: focus movement, keys,
> pointer presses, text input, wheel and touch. A scroll the client makes,
> such as keeping the reading position, clamping or revealing a control,
> is not newer intent.

Why: Phase 3 showed that five components treated any scroll event as the
user moving on. When content above a focused control settled, the owner
scrolled to keep its place, and those components dropped the focus they
were holding. In supersession the prepared Confirm never appeared. A
user's own scrolling is always preceded by wheel, touch, key or pointer
input, so dropping scroll events loses no user signal in Chromium. The one
case without such input is a scroll made by assistive technology, which
would no longer retire a pending continuation; the continuation still only
moves focus to the result the user asked for.

### RA-1: Inspect opens the active cell's row (Design §8.3, Core 03, Core 04)

Adopted and applied on 2026-12-20 in form A, which answers Q-1. The client
does not yet meet it: the view-bar Inspect control still opens the last
selected row. Phase 3 of the remediation plan changes the client.

**Form A.**

1. Design §8.3, row "Inspector opener (Inspect)": on adoption, replace the
   Active state cell "Open state reflects the active row context." with
   "Opens on the active cell's row, which becomes the selected row; with
   no active cell, on the selected row."
2. Core 03 REQ-03-292: on adoption, insert after the line "Algorithm:
   `open_inspector(origin, selected_record_id)`." the paragraph:

   > An origin that names no row of its own, such as the view-bar Inspect
   > control, takes the row of the surface's active cell as its selected
   > row; with no active cell it keeps the selected row.

   A creation-draft row is not a saved row, so step 2 then opens
   `no_row_selected`.
3. Core 04: add a criterion with the next free number (AC-701 when
   drafted) after the last inspector criterion, claim `base`, and add it
   to REQ-03-292's `Verified by` trailer and the Base claim manifest:

   > With the inspector closed, after keyboard movement from one saved row
   > to another, the Inspect control opens the inspector on the active
   > cell's row in the adjacent dock and in each overlay layout; on
   > Timeline, Space and Alt+H on that cell open the same row.

Form A keeps Design §8.6 as it is: while the inspector is open, moving the
active cell does not retarget it.

**Form B.** Keep the opener on the selected row and replace the cell with
"Open state reflects the selected row." Keyboard users then reach another
row's Details only through Commands. Form B needs no Core 03 or Core 04
change.

Why form A: four openers would read one row source instead of two. A user
who arrows to a row and presses Inspect expects that row; today they get
the last clicked one and could edit the wrong record. Form B documents the
trap instead of removing it.

## Rule-to-test table

Each row names the registered rows that test the rule. Updated 2026-12-20
after Phase 3 of the remediation plan: the three reproductions that failed
in Phase 2 now pass.

| Unit and rule | Registered rows | What the tests assert |
| --- | --- | --- |
| RP-1a: choosing a section places it at the usable top | `web.workbook.regression.inspector_persistent_context`, `web.workbook.regression.inspector_reading_position` | History activation scrolls the body to History's offset and focuses `Open history` |
| RP-1a: reopening places the retained section | `module.workbook.browser.inspector_reading_position_late_content`, `module.workbook.browser.entity_inspector_reading_position_preview` | After close and reopen with the late read held, History stays within 1 CSS px of its place when the read completes, at 1280 and 320 px, on Timeline (references) and Hosts (Dependent Timeline preview) |
| RP-1a: an explicit opener destination is placed | `module.workbook.browser.inspector_reading_position_late_content` | The row History action at 1280 px holds History; Space on the row's cell at 1280 and 320 px holds the focused Evidence entry |
| RP-1a: a body shown from its top stays there | `web.workbook.regression.inspector_reading_position` | Content arriving above Details on a first open leaves the body at 0. No browser test: a late attention entry cannot be produced without focus in the body |
| RP-1a: layout change above does not move the target | Unit and browser rows above | Growth and shrink above History keep its offset; the late reads keep History within 1 px |
| RP-1a: a reader scroll ends the placement; a clamp does not | `web.workbook.regression.inspector_persistent_context`, `web.workbook.regression.inspector_reading_position` | Clamp scrolls before and after the resize observer cancel nothing; a scroll at settled geometry ends the placement |
| RP-1a: focus in the body, an owner reveal, newer navigation, retargeting and concealment end the placement | `web.workbook.regression.inspector_reading_position` | After each ending, growth above History leaves the body where it was |
| RP-1a: layout change while held keeps the current section | `web.workbook.regression.inspector_reading_position`, both browser rows above | `aria-current` stays on History; the shared indicator check (`expectSectionIndicatorMatchesBody`) finds the current section at the usable top after each late read |
| RP-1a: keeping the position moves no focus and opens no disclosure | `web.workbook.regression.inspector_reading_position` | Focus stays on `Open history`, no owner work is cancelled, and a closed disclosure in Details stays closed. No test observes reads: the unit harness has none, and the browser reads are the regions' own |
| RP-1b: a reader scroll keeps the reader's place | `module.workbook.browser.inspector_reading_position_after_reading_scroll`, `web.workbook.regression.inspector_reading_position` | History stays within 1 px when the references read completes after a reader scroll; in the unit test, growth and shrink above keep the reader's element |
| RP-1b: focus moving on keeps the focused control's place | `module.workbook.browser.inspector_reading_position_after_focus_moves`, `web.workbook.regression.inspector_reading_position` | The focused control stays within 1 px at 1280 and 320 px; in the unit test, growth above keeps the focused older-history control |
| RP-1b: an attached field editor keeps its own reveal | `module.workbook.accessibility.inspector_timeline_ordinary_edit_reveal_f4bd40fdfb`, `web.workbook.regression.inspector_reading_position` | The lower-edge editor stays fully in view across 320 and 1024 px; in the unit test, focus in an editor, and a scroll while it has focus, leave the body where it was |
| RP-1b: only a reader's scroll counts as one | `web.workbook.regression.inspector_reading_position` | A placement that cannot move the body leaves no marker, so the next scroll is the reader's |
| RP-4: a scroll the client makes is not newer intent | `web.workbook.regression.timeline_capture_authoring`, `module.timeline.frontend.collection_inspection_preserves_draft_text_and_s_f5c8c4c211`, `module.workbook.browser.authoring_candidates_parties`, `module.timeline.browser.a_reviewer_session_browser_flow_visibly_performs_c3aaf62d89`, `module.timeline.browser.saved_timeline_tag_removal_preserves_exact_ident_42963ccf0e` | A scroll event alone leaves the supersession review and the saved-tag focus restoration to complete; a wheel retires them. In the browser, candidate Retry keeps focus as the list shrinks, the review's Confirm takes focus, and the next tag takes focus after a removal |
| RP-1b: late content keeps a reader's place in supersession | `module.timeline.browser.supersession_review_handoff` | After a wheel scroll, late preparation keeps the element at the usable top within 1 px |
| RP-2: reverse transfer keeps the reading position | `module.workbook.accessibility.verify_keyboard_open_close_panel_navigation_esc_42b98cf08e` | With text spacing on and off, the Relationships heading stays within 1 px while focus moves to Sections and back |
| RA-1: Space and Alt+H open the active cell's row | `module.workbook.browser.inspect_opens_active_cell_row` | After a pointer selection of one row and ArrowDown, Space and Alt+H open the lower row |
| RA-1: Inspect opens the active cell's row | `module.workbook.browser.inspect_opens_active_cell_row` | After the same moves, the view-bar Inspect button opens the lower row |

Not covered: a mention focused with nearest placement followed by late
growth (RP-1b). Separately, the capacity row now checks that a web font
still loading shows Sections and that its `loadingdone` restores the direct
buttons (`web.workbook.regression.inspector_persistent_context`).

## Questions for the owner

- **Q-1.** Answered 2026-12-20: the active cell's row (RA-1 form A).
- **Q-2.** Should RA-1 also let the open inspector follow the active cell
  as it moves? Not drafted, and not recommended: Core 03 REQ-03-292 makes
  a selected-row change invalidate pending confirmations and workflow
  forms, so each arrow press would discard them and start new reads.
- **Q-3.** Should the reading position later cover other scroll bodies,
  such as standalone History surfaces? RP-1a is worded so a later unit can
  extend it without rewording.

## On adoption

- Design units (RP-1a, RP-1b, RP-2, RP-3, RP-4, RA-1 step 1) go into their
  sections with their statement class. The design version goes from
  0.10.4 to the next patch, with one sentence in the `External
  dependency.` version paragraph naming the units.
- RA-1 steps 2 and 3 change Core 03 and Core 04. `make lint-markdown`
  regenerates Appendix F from the trailer.
- Each adoption gets a §J.1 paragraph quoting the instruction and a §J.2
  ledger row in Appendix J.
- The source guide `apps/web/src/workbook/inspector/presentation/README.md`
  is aligned with the adopted wording.
- This tracker's status line records each adopted unit.
