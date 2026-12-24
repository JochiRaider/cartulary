# workbook/timeline/presentation/

[Parent](../README.md) · [Source overview](../../../README.md)

Timeline presentation derivation and stateless surface regions.

Presentation derives render models from the composition projection plus narrow
entity, layout, Indicator, and query-control inputs. It receives no mutation or
pending runtime, collaboration coordinator, authorization-recovery callback,
generated protocol, or browser service. The presentation hook owns visible-column
synchronization; the view and regions render statelessly.

## Files

| File | Responsibility |
| --- | --- |
| [TimelineWorkbookInspectorRegion.tsx](TimelineWorkbookInspectorRegion.tsx) | Stateless Timeline inspector and Indicator supplement region. |
| [TimelineWorkbookOverlayRegion.tsx](TimelineWorkbookOverlayRegion.tsx) | Stateless notices and row-context-menu overlay region. |
| [TimelineWorkbookView.tsx](TimelineWorkbookView.tsx) | Stateless Timeline surface layout and region assembly. |
| [TimelineWorkbookViewBarRegion.tsx](TimelineWorkbookViewBarRegion.tsx) | Stateless query, saved-view, Find/Clear, add-row and inspector-toggle controls; tag authoring lives in the work-area feedback leaf. |
| [useTimelineInspectorPresentation.tsx](useTimelineInspectorPresentation.tsx) | Derives Timeline inspector sections, action bindings, and feedback presentation. |
| [useTimelineWorkbookPresentation.tsx](useTimelineWorkbookPresentation.tsx) | Derives renderer, column, grid-row, load-state, inspector, status, view-bar, notice, and context-menu models. |

`useTimelineWorkbookPresentation` attaches a small subscription for unavailable
committed grid drafts. It reads exact source-owned registry values for local copy
or discard and conceals them with current authority. Inline review compares the
retained authoring baseline with the latest committed row, independently of the
vendor editor's captured render row.

Timeline Find is projected by the root composition. This region passes the
Find binding and the Clear contents command to the shared view bar, which owns
their places in its trailing group; the shared control renders the floating
panel without another toolbar row. Grid registration binds the
Adapter presentation port; cell states add the orthogonal Find cue. These regions
do not execute queries, retain drafts or own search state.

The presentation hook passes a stable file-owner reference to the grid. Attachment
and admission subscriptions live in `TimelineAttachmentFeedback`; progress-only
publications do not rebuild the grid presentation. Accepted row projections keep
the existing render path. Surface regions remain stateless.

Timeline consumes the supplied Workbook view-bar working set. Filter authoring
and query-control validation belong to the shared Workbook query controller.
Timeline retains header sorting and filtered-empty recovery: clearing applied
filters preserves sort, group and the shell’s raw filter authoring. Canonical
query presentation, continuation, row-version guards and lifecycle feedback stay
with their existing query, mutation and presentation owners.
