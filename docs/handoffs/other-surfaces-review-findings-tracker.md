# Other surfaces review findings tracker

Status, 2026-12-24: **recorded, not planned.** These are the findings of step
K-2 of the
[workbook interaction feedback remediation](workbook-interaction-feedback-remediation-tracker.md):
one rendered walk of Network Analysis, the Report builder and deployment
administration after the control layer changed them. That effort puts new
findings out of its scope (§10), so they were recorded and not fixed. Since
then N-1 and R-1 are fixed, on the maintainer's "Yes, fix the menu" of
2026-12-24 (§7), and so is the status text found on the way (§8). No decision
has been asked for or given on the others.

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

## 3. Report builder

| ID | Finding | Evidence | Kind |
| --- | --- | --- | --- |
| R-1 | **The footer wraps.** `Saved` drops to a second line at the left edge, with no inline padding, under the surface tabs. | Builder at 1440 and 768 px. The committed golden `report-builder-open-deck-linux.png` shows the same at `bdba8f636`. | Defect, present before the remediation. **Fixed, §7:** it had the cause of N-1. |
| R-2 | **Ribbon items differ in type.** `Dim` and `Row height` are 14 px regular; the other ribbon items are 13 px semibold. | Computed styles in the builder. | The remediation's open item on ribbon toggles as tabs. |
| R-3 | **A slide thumbnail has no hover state.** | Hover capture; background and ink unchanged. | Minor. |
| R-4 | **One console error.** `Failed to read the 'serviceWorker' property from 'Navigator'` in a sandboxed frame, on the deck list and in the builder. | Console record of two captures. | Not determined whether it appears outside the review browser. |
| R-5 | **`Saved` shows twice,** beside the deck title and in the footer. | Builder at 1440 px. | Design opportunity. |

## 4. Deployment administration

| ID | Finding | Evidence | Kind |
| --- | --- | --- | --- |
| A-1 | **The user detail reads as stored state.** Labels `Loaded user ID` (with the identifier), `Is active` with `true`, `Deployment admin` with `false`, `Base user version`, `User version`; statuses `Loaded target user`, `Deployment users loaded`, `Deployment administration ready.`; and in the audit section `Page 1: 10 events. No further events on this continuation.` | Deployment users with one user selected; Administrative audit. | Against Design §12.8, the wording rule the remediation adopted. |
| A-2 | **Reference packs show a raw timestamp,** with nanoseconds: `2026-12-24T08:38:19.201558734Z`. | Reference packs section. | The shared list timestamp of the remediation's step I-3 is not used here. |
| A-3 | **The incident directory announces twice.** `Loaded 2 incidents.` is in two status regions. | Directory as the admin account. | Not determined whether both are live regions. |
| A-4 | **Three destructive commands read as links.** `Reset password`, `Reset TOTP` and `Revoke all sessions` are red text with no boundary, side by side. | Credential actions. | This is Design §12.2's rest paint for a destructive button; a design question, not a departure. |

## 5. Workbook items outside the eight findings

Seen while repeating the remediation's review (its §2.25).

| ID | Finding | Evidence | Kind |
| --- | --- | --- | --- |
| W-1 | **A generic grid's cell editor has the new-row input's name.** On Hosts both are `Display Name value`, with no row in the name. Timeline's editor is named by field and row synopsis. | Hosts, an open cell editor. | Accessibility. Step I-4 covered Timeline only. |
| W-2 | **`More views` shows ten of its eighteen lines at 900 px height.** The menu is 28rem tall at most and an entry is 38 px since the control layer; the rest scrolls, and no scrollbar or cue shows that it does. | Timeline at 1440×900. | Design opportunity. |
| W-3 | **In the inspector a typed character moves the rows.** `Unfinished work` appears above Details (114 px) and the unsaved-change box opens in the row (159 px more); after a save the change notice keeps the rows below 173 px lower until it is dismissed. | Timeline, Analyst field. | Recorded in the remediation's §2.14 as open; repeated here so the later plan has it. |

## 6. Not walked

- The incident's Controls panels and Account settings.
- Reference pack operations and Incident import beyond opening them.
- Network Analysis import, rejected rows, saved graphs and the advanced filter
  editor.
- The Report builder's Present and Export, the diagram drawer and the incident
  panel.
- No record was created or deleted except one starter deck in the seeded
  incident, which went with the session.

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
