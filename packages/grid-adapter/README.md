# Grid Adapter

The package owns semantic grid interaction and its production RDG binding.
Workbook query requests, cursors, retained work and server normalization stay with
Workbook and its source owners.

Ordinary structural gutter headers share the internal `gridRowGutterLabel`
normalizer in production and test bindings: omitted, null, boolean and blank
string labels render `Row`; explicit React content remains intact. Content stays
in the compiled column name so grouping can replace it with the grouping label
or field-key fallback. The header's accessible name comes from that content,
or from the gutter's `accessibleLabel` when a surface's visible label
abbreviates its name; a grouped grid's name stays the grouping's.

A grid on a surface that never edits (`surface.kind: "extension_grid"`)
declares no interaction mode. It passes `readOnlyDescription`, which the grid
carries in its accessible description and gives as the answer to an edit or
paste attempt, and no interaction state is drawn over its rows (Design §12.8).
`resolveSemanticGridCapabilities` refuses such a grid without the description.

The grid has no least block size of its own. It fills its `GridViewport` and
scrolls inside it; a surface that must show a least number of rows keeps that
room in its own layout.

## Creation draft row

A grid with a `draftRow` renders one creation draft row, and the adapter
places it: directly after the last loaded committed row while those rows leave
room in the scrollport, and at the scrollport's lower edge once they fill it.
The row is the same element in both positions and as committed rows arrive, so
a control in it keeps focus, text and selection.

The adapter names the row's gutter cell with `gridNewRowGutterName` in the
production and test bindings. The owner supplies `gutterContent`, which shows
the `add_row` icon alone or on the owner's create control. The row draws its
own upper boundary and carries no pattern.

A draft row held at the lower edge paints over the cells that scroll under it
and bounds the work area of an editor above it. A draft row that rests after
the last row does neither: it lies under that row's active cell and under an
open editor's toolbar, like any next row. While a control in the draft row has
focus, the committed active cell keeps its place and shows no indicator.

## Record-selection presentation

The opt-in `GridCoreRecordBulkSelection` requires
`getRecordSelectionPresentation(row)` with a readable action label and optional
secondary description. Producers own source context; the adapter reads no feature
fields and performs no record-detail fetch. Production and test bindings apply
the same native checkbox naming. Presentation changes do not change selected
record IDs, checked state, mutation identity or selection mechanics.

## Bounded workbook windows

`GridHandle.cancelEdit` clears the matching editor without moving focus from an
external recovery panel or another control. Keyboard cancellation inside the
grid retains its normal cell focus.

`GridHandle.detachEdit` separates editor presentation from the caller's retained
draft. `getActiveCell` exposes the semantic anchor used by Workbook when explicitly
browsing or leaving a sheet. Appending rows preserves captured selection;
eviction prunes selected identities and invalidates ranges whose original members
are no longer contiguous. Focus fallback preserves the eligible field and does
not steal focus from a newer interaction or a browsing control. Core-record
fallback does not replace extension-owned page focus. Operational-state actions
retain their return anchor across deferred acceptance and temporary document-body
focus caused by a disabled control.

`rowsConcealed` marks rows that their owner withdraws while it confirms
authority. Before the withdrawing render commits, `viewportRetention.ts` reads
the record at the top of the scrollport and its offset. When rows return after a
concealment, the scrollport returns to that record, or to its former position if
the record left, and focus stays where it is. Rows withdrawn without concealment
return at the top.

`focusedCellRetention.ts` keeps the focused cell in view when the scrollport
loses space, for example to a notice that arrives beside the grid. If the cell
was in view on the axis that lost space, the grid scrolls by the least amount
that shows it again. A cell that was already out of view, a scrollport that
grows and a grid without focus move nothing, and an open editor keeps its own
reveal. A row's command that holds focus is kept in view by the same rule.

A control of the layer that stands in a cell draws its focus ring inside its
own box (Design §3.9). `styles.css` has the one rule for it, so a renderer
states no ring; it keeps the control itself no higher than a compact row's
cell. A selection checkbox keeps its ring outside its box.

`commandCellHold.ts` keeps a row's command drawn while it holds focus. The
vendor draws only the columns near the viewport and the column of its selected
cell. While a command has focus, the adapter gives the vendor the command's
cell as its selected cell, so the command is not dropped when the grid
narrows or scrolls, and publishes the analyst's active cell, selection and
range unchanged. The hold ends when focus leaves the command. It keeps a
position and not a record: rows that move under a command that is scrolled out
of view can still cost it its focus.

Reordering reconciles the vendor editor position by semantic record and field
even when an external control owns focus. The adapter closes the vendor's
editor, uncommitted, before it selects the record's new position: the vendor
commits an open editor at its old numeric position, and beside a draft row
that position can lie past the last record. Reattachment retains the exact draft
and text selection without a write; only an editor that previously owned focus
may restore focus and scroll. Recovery controls and ordinary external controls
keep their focus while the query presentation changes.

Grouping descriptors may supply `compareValues` for owner-defined bucket order.
The adapter preserves incoming row order within each bucket and never turns that
comparison into a server query sort. The package's generic default remains
insertion order for callers that do not supply a comparator.

Select-all names its loaded-record scope. Workbook adds the loaded-window
accessible description and explicit continuation controls outside the grid.

## Verification

Column sizing uses `columnSizing.ts` for normalization and cancellable intrinsic
measurement of production DOM. `useGridColumnSizing.ts` binds viewport/font and
presentation lifetime; `ColumnResizeHandle.tsx` translates pointer deltas into
CSS pixels. Semantic bounds come from callers. The neutral port returns
measurements without storing widths or defining saved-view behavior. Editors and
owner-declared local-value presentations are excluded. `columnSizing.test.tsx`
covers command translation, bounds, unavailable geometry and cancellation;
production geometry requires browser evidence.

Compiled `GridColumn.width` is the only width input. The adapter does not seed a
second vendor width map: a grouped remount or saved configuration replacement
must render the owner's current widths. Viewport observation follows replacement
grid roots and clipping ancestors. Completed measurements remain fixed until
another explicit command; observer and font events only invalidate pending work
and update availability.

Use `make task-guide OWNER=package.grid_adapter` from the
repository root to select current semantic, production-binding, browser,
accessibility and visual evidence. Application fakes cannot establish RDG focus,
virtualization or scrolling behavior. See the frontend implementation testing
guide and visual golden maintenance guide under `docs/guides/`.

Nested editor popups declare `data-grid-editor-interaction` on their owned controls. Capture handlers defer keyboard navigation and dismissal to that boundary; ordinary cell typing and commit/navigation retain their existing semantics. Keep popups inside editor DOM ownership so internal focus movement does not blur-commit the cell.

## Clipboard representation boundary

[clipboardCodec.ts](src/clipboardCodec.ts) owns portable copy representations,
MIME precedence, inert HTML extraction and strict delimited decoding. It returns
scalar, rectangular table, no-op or explicit failure before semantic planning.
Cartulary-marked HTML carries version and data intent only; identifiers and field
rights never come from the clipboard. Formula-safe plain text is the fallback.
Single-line plain text is scalar; multiline/tab text is TSV. Explicit CSV requires
its MIME representation. Native editors keep their own clipboard behavior.

Workbook owns schema-header recognition, field contracts and mutation admission.
The grid publishes a destination range only after synchronous source acceptance;
asynchronous scalar completion does not move a newer selection. Native event
identity deduplicates delivery, while separate gestures remain distinct actions.
The authored JSON corpus under `contracts/tabularingest` is shared with Go tests.

The report builder reads copied cells by a rule of its own and takes three
things from here, through the `./clipboard` entry: the size limits, whether a
table is the workbook's copy, and the value behind an added apostrophe. The
entry holds this module alone, so the builder's chunk carries no grid.

## Contiguous cell interaction

`GridCellRange` remains the only completed selection. `gridInteractionController`
classifies stationary release, drag and Shift extension; `gridInteractionDom`
owns capture, current registered-cell geometry and bounded edge scrolling.
`useGridInteraction` binds their mounted lifetime. Tentative outlines are private
and never authorize clipboard or mutation operations. Keyboard and pointer
extension share `extendSemanticCellRange`; explicit semantic navigation replaces
selection, while vendor focus notifications only acknowledge the active cell.
Admitted destinations use the semantic focus owner even when the vendor already
considers the endpoint active. Entering a native recordless draft clears the
completed range without creating a record or taking ownership of its text.

An explicitly authorized consumer enables `cellRangeSelection` with kind
`contiguous` and an opaque accepted-surface `scopeKey`. Omission preserves existing
keyboard selection and ordinary editing without enabling pointer ranges. No
consumer supplies pointer IDs, coordinates, DOM nodes or a second selection store.
Scope/authority changes cancel intentions; captured ordered membership is retained
only when `retainGridCellRange` accepts it. Value/version refreshes and appends
outside the range can preserve selection. Group headers, collapsed rows, hidden
fields and drafts are excluded. Read-only members gain no mutation rights.

An editor closes with nothing to commit when its owner holds no edit of the cell
(`GridEditorAdapter.hasEdit`): text it opened with is no edit, and neither is a
caret the analyst placed. `commitEditorDraft` is the one place that asks.

The editor session is the commit gate, and its answer is immediate:
`GridEditCommitResult` is `admitted` or a refusal. An admitted edit closes its
editor and the gesture begins at once; a refused edit keeps its exact draft, its
editor and focus, and spends the pointer. The adapter waits for no server
outcome and holds no pending destination. What happens to an admitted write
afterwards is cell state, which the owner supplies through `getCellState`
(`pending`, `invalid`, `conflicted`). The old mouse-down/window mouse-up timer, vendor click activation and
unconditional vendor range collapse have been retired. Native editors, embedded
actions, column sizing/reordering and fill handles keep their separate ownership.

A cell's state glyphs lie over its inline end. The stylesheet states the room
they take as `--cartulary-grid-state-marker-room`, measured from the edge the
cell's content is laid out to, in the read state and in an editor. A renderer
that places a mark of its own at that end keeps this room free after it.

## Semantic Find seam

`GridHandle.presentation` publishes ordered visible semantic field keys and
presented row identities, including virtualized membership and excluding collapsed
records. It contains no cell values. `navigateToCell` commits the active
scalar editor, and on admission invokes the existing cancellable
reveal/focus owner in the same call; on a refusal it reveals nothing. `requestFocus` remains a restoration command and forwards its
AbortSignal without adding an editor commit. Overlay owners can opt into
`preserveSelection` to restore a cell outside a completed range without replacing
that range; ordinary navigation keeps its existing selection policy. A request
reveals its target. A focus return opts into `preserveViewport`: the cell takes
focus where it is, in view or not, and the scrollport does not move. New interactions cancel an
older destination, never an admitted write. `ownsNavigationFocus` keeps callers
out of vendor DOM details when deciding focus-scoped application shortcuts.

Sources provide the optional `findMatch` semantic state. Its accessible marker
and current-match indication coexist with primary state, focus and selection.

## Retained range keyboard entry

An adopted consumer may enable `cellRangeSelection.keyboardEntry: "cycle"`.
Timeline uses this capability. Omission retains each consumer's existing policy.
`semanticKeyboardPolicy` computes Tab row-major and Enter column-major cycles
from `resolveSemanticCellRange`, with Shift reversing the order. Active identity
moves independently of the original endpoints. `semanticCellNavigation` captures
the same decision before it commits the open editor; exact membership,
scope, authority and newer input determine whether focus may apply.
A refusal retains the original editor. Abandoning a destination does not cancel
an admitted write. No traversal fetches records or includes creation drafts.
`decideEditorDeparture` is the one rule for Enter and Tab in an open editor; the
compiler's editor frame and the test adapter both apply it, and no editor
control handles those keys itself.

Printable entry and F2 retain valid geometry; F2 preserves the value and puts a
supported text caret at the end. Native select Enter, reference popups, nested
controls and IME keep their local keys. In a multiline editor Alt+Enter enters a
line break and the editor stays open; Shift+Enter leaves it as it leaves any
other editor. A browser need not give Alt+Enter a meaning, so
`enterEditorLineBreak` (`domInteraction.ts`) enters the line break through the browser's own text entry,
which reports it as input and keeps it in the Undo history. The new row and the
Inspector's compact rows, whose editors no editor session holds, call the same
function. Editor Escape
precedes grid-owned Escape, which collapses a multi-cell range to its active
member. Shift+Arrow extends from that member while retaining the original anchor.
Explicit replacement navigation (including Find) still replaces selection;
restoring focus within a retained range does not. Delete/Backspace retain their
single-cell policy. Managed editor focus does not request Inspector selection.

The retired editor-completion calculation is now a semantic plan taken before the commit;
there is no second traversal session or mutation gate. `rangeKeyboard.node.test.ts`,
`semanticCellNavigation.node.test.ts` and the production binding tests establish the
neutral policy and the admission boundary; Timeline browser rows establish physical
focus, native editing, virtualization and layout behavior.

`GridHandle.setAccessibleDescription` accepts caller context such as loaded-window
limits. Adapter composes it with its own keyboard guidance and owns the DOM
attribute; callers must not overwrite that presentation through the scrollport.

The opt-in `onClearCells` intent captures visible semantic membership through
`src/semanticClear.ts`. Unmodified Delete in navigation and
`GridHandle.captureClearIntent` share this capture; source owners decide eligibility
and mutation meaning. The adapter preserves native editor Delete and Backspace.


## Frozen semantic data prefix

`frozenDataColumnPrefix` admits only a contiguous leading prefix of visible
semantic columns. `useFrozenDataColumns.ts` measures resolved production CSS grid
tracks and the clipped viewport independently of sticky placement, then applies
the typed minimum scrollable budget. The whole prefix is active or suspended;
there is no vendor layout store. Structural columns remain private. The read-only
`GridHandle.frozenColumns` port reports changes in effective status without
writing layout or reclaiming focus.

`viewportGeometry.ts` owns structural, frozen-data and scrollable work areas for
focus reveal, pointer hit testing, range edge scrolling, measurement and editor
correction access. Frozen correction controls may use the full data area;
scrollable targets remain beyond the frozen boundary. Compilation changes sticky
flags on existing semantic cells without changing keys, order or mutation rights.

Editor compilation requires the admitted semantic seed, so a vendor edit position
left behind by reordering cannot open a different field. A retained editor that
remounts while a layout command owns focus respects the existing external-action
boundary; explicit editor activation still restores normal input focus.
