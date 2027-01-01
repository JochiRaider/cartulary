# workbook/timeline/hooks/

[Parent](../README.md) · [Source overview](../../../README.md)

Timeline query, mutation, inspector, owner-action, and interaction coordination.

Hooks execute owner-local effects over semantic capabilities and pure
[models](../models/README.md). Root assembly belongs in
[composition](../composition/README.md); captured action ownership belongs in
[actions](../actions/README.md).

## Interaction and continuity

| File | Responsibility |
| --- | --- |
| [useTimelineClipboardPasteController.ts](useTimelineClipboardPasteController.ts) | Captures and admits semantic table targets and preceding autosaves; preserves scalar paste with its editor/creation owner. |
| [useTimelineGridAnchorController.ts](useTimelineGridAnchorController.ts) | Resolves Timeline grid anchors, paste targets, selected cells, and focus anchors across committed and draft rows. |
| [useTimelineGridInteractions.ts](useTimelineGridInteractions.ts) | Coordinates Timeline grid refs, keyboard helpers, and grid interaction commands. |
| [useTimelineRowActionMenu.ts](useTimelineRowActionMenu.ts) | Owns committed-cell menu admission, semantic focus return, and dismissal independently of Inspector selection. The return goes through the shared grid return and keeps the analyst's range and the grid's scroll position. An Inspector opened from the menu is declared as invoked from the menu's cell. |
| [useTimelineKeyboardController.ts](useTimelineKeyboardController.ts) | Owns Timeline collection and new-row editor keys, grid navigation/range commands, work-area shortcuts, event consumption, and focus priority. |
| [useTimelineViewportContinuityController.ts](useTimelineViewportContinuityController.ts) | Owns one cancellable presentation lifetime across semantic focus, owned scrolling, geometry stabilization, registered-input recovery and named refresh barriers. |

## Queries and committed rows

| File | Responsibility |
| --- | --- |
| [useTimelineCommittedRecordIdle.ts](useTimelineCommittedRecordIdle.ts) | Adapts cancellable runtime readiness to committed Timeline evidence, rechecking authority and publications and performing at most one missing-version refresh without polling. |
| [useTimelineCommittedRows.ts](useTimelineCommittedRows.ts) | Derives committed Timeline row collections from row/runtime state. |
| [useTimelineRows.ts](useTimelineRows.ts) | Owns Timeline row state, the stable row ref, initial draft row, monotonic draft allocation, and semantic replace/update commands. |
| [useTimelineRowsLoader.ts](useTimelineRowsLoader.ts) | Executes the pure load machine around exact query, freshness, local-draft hydration, created-row pinning, access-loss, and continuity boundaries. |
| [useTimelineWorkbookRuntime.ts](useTimelineWorkbookRuntime.ts) | Reduces Timeline lifecycle state and applies declared-field header sorting to caller-owned query state. |

## Mutation and recovery

| File | Responsibility |
| --- | --- |
| [useTimelineConflictProjectionAdapter.ts](useTimelineConflictProjectionAdapter.ts) | Timeline render-state adapter for shell-owned same-field conflict registration, projection, and resolution. |
| [useTimelineConflicts.ts](useTimelineConflicts.ts) | Coordinates Timeline same-field conflict state. |
| [useTimelineMutationCommands.ts](useTimelineMutationCommands.ts) | Applies pure scalar/collection admission plans, publishes optimistic rows, and queues exact Timeline owner envelopes. |
| [useTimelineMutationDriver.ts](useTimelineMutationDriver.ts) | Registers the exact Timeline row driver and applies owner-local admission, revalidation, settlement, conflict, discard, and accepted-result plans. |
| [useTimelineMutationRuntimeBindings.ts](useTimelineMutationRuntimeBindings.ts) | Lifecycle-registers concrete Timeline refresh, conflict-application, focus-restoration, and blocked-edit-discard commands with the workbook mutation runtime. |
| [useTimelineSaveStatePresentation.ts](useTimelineSaveStatePresentation.ts) | Coordinates Timeline save-state labels, pending queue snapshot publication, refresh blocking, runtime drain requests, and beforeunload warning state. |
| [useTimelineSourceWriteCoordination.ts](useTimelineSourceWriteCoordination.ts) | Coordinates Timeline source-owner actions with pending record writes and committed versions. |

## Inspector and owner actions

| File | Responsibility |
| --- | --- |
| [useTimelineCreateRelatedWorkflow.ts](useTimelineCreateRelatedWorkflow.ts) | Coordinates Timeline inspector related-row workflow state, draft values, semantic creation, and Evidence linking. |
| [useTimelineEvidenceAttach.ts](useTimelineEvidenceAttach.ts) | Coordinates semantic Timeline Evidence attachment, validation feedback, and save/continuity handoff. |
| [useTimelineLinkedEvidenceReview.tsx](useTimelineLinkedEvidenceReview.tsx) | Binds linked Evidence actions and Space intent to current Timeline row, link, inspector, and authority identity. |
| [useTimelineHistoryActions.ts](useTimelineHistoryActions.ts) | Coordinates semantic Timeline history load, rollback, delete, restore, preview, and confirmation actions. |
| [useTimelineHistoryState.ts](useTimelineHistoryState.ts) | Coordinates Timeline history panel and row-history state. |
| [useTimelineInspectorFeatureController.ts](useTimelineInspectorFeatureController.ts) | Owns fail-closed Timeline inspector feature routing, mutually exclusive workflow activation, cancellation, and lifecycle invalidation. |
| [useTimelineInspectorSelection.ts](useTimelineInspectorSelection.ts) | Coordinates selected Timeline row, inspector feedback and closure, row-bound feature invalidation, deleted-row history, and focus-safe inspector interactions. |
| [useTimelineMentionActions.ts](useTimelineMentionActions.ts) | Coordinates semantic Timeline mention resolution, entity creation, undo/review actions, and inspector updates. |
| [useTimelineMentions.ts](useTimelineMentions.ts) | Coordinates Timeline mention-resolution state and actions. |
| [useTimelineObservationSource.ts](useTimelineObservationSource.ts) | Prepares committed Timeline source text for Observation authoring and revalidates source changes. |

## Bounded query observations

`useTimelineCommittedRows` releases evicted passive observations while retaining
sources needed by drafts, the inspector and accepted writes. Source coordination
uses that independent capability after eviction; query membership is not a
source-existence test. `useTimelineRowsLoader` shares the two-attempt freshness
budget with cursor recovery and retains the single latest-created-row pin.

## Local Find binding

`useTimelineFindSource.ts` binds the neutral Workbook Find owner to accepted query
membership, Adapter presentation, Timeline committed text and existing editor
admission. Shared `find/useWorkbookFind` owns authority and recovery lifetime. The source
adapter borrows editor focus through the retained draft registry. The root composer supplies narrow
capabilities; stateless presentation receives controls and semantic match state.
The hook cannot fetch pages or author record payloads.

Once the write queue admits the open editor's edit, Find interrupts the viewport
continuity owner's pending restoration and reveals its semantic destination; it
does not wait for the server. A collection departure moves on admission in the
same way; ordinary source saves retain their existing continuity path.
Cancellation never interrupts an admitted write.

The editor of a committed cell keeps every edit as a draft, and its `hasEdit`
says whether there is one. Without one the grid closes the editor and no commit
arrives here. Every value that does arrive is an edit, such as a paste over a
selected cell. An edit equal to
the saved value is no change, unless a write on its way stores another value in
the cell: then it is sent, or that write would replace it. The text of a write
on its way typed again is authoring of its own (Core 03 REQ-03-111); the driver
settles it without a request where its predecessor already stored it.

## Cell state and rejected writes

`useTimelineMutationCommands.ts` answers a grid commit with the queue's
admission. A cell's later state comes from the runtime's cell-write projection:
pending until acceptance, and marked with the rejected value when a terminal
failure names it. A rejected value is never sent again. Committing it unchanged
is refused at the cell; a correction is admitted and then withdraws the rejected
change; Escape withdraws it with no new write; and a write to another field of
the row leaves the rejected value out of its payload. Enter on the creation row
has no row below it until its create is accepted, so that one departure opens
the next creation row at acceptance, and only while the analyst has started
nothing newer: after a later pointer, key or input the promoted row keeps the
editor in use. Tab and every committed-row departure move at admission.

`../useTimelineRowActionMenu.test.tsx` covers compatible refresh, hidden membership,
authority invalidation and cancellation across the complete semantic return chain.
Production invocation and geometry evidence is routed through the Timeline browser
and workbook accessibility owners.

The row-menu admission owner also guards admitted secondary pointer-down focus,
so a following context menu borrows focus without accepting a collection-editor
departure. Native controls and primary pointer interaction retain their owners.

Every item opens the Inspector at a panel and is gone once it is open. Focus
moves to that panel (History for Mark reviewed and Supersede), and the item
declares the cell the menu was opened on as the Inspector's invoker. Closing
the Inspector returns focus there through the shared grid return, down its
ladder (design §8.5), whichever cell is active. A capture action that cannot
start dismisses the menu to its invoking cell.

Timeline has no `Esc` rule of its own for the Inspector. The shared layout
closes it on `Esc` pressed inside it, on every surface (design §8.5), and in
the grid the key belongs to the cell.

Deferred continuity yields document-wide to pointer, key, wheel, native input and
external focus. Only the current exact input or semantic navigation target is
recognized as restoration-owned focus. The composition-supplied accepted scope
and live authority fence every pass; cancellation aborts Adapter requests and
cancels frames/timers without changing mutation settlement. Adapter registration
notifications own virtualized target readiness. Only unnotified registered-input
or transient geometry readiness retains the bounded 50 ms / 60-retry fallback.

Only a scroll of the grid or of a container around it moves the invoking semantic
cell, and only that dismisses its row menu under the owned-focus policy. Scrolls
elsewhere do not: a grid editor, native input and textarea text, including
Inspector authoring during row-menu focus borrowing, and the Inspector body
keeping its reading position.
