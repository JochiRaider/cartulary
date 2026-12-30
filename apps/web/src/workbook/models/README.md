# workbook/models/

`WorkbookGridDraftStore` retains exact ordinary grid authoring, explicit clear,
baseline and revision identity in the account/incident runtime. It is separate
from inspector drafts and captured mutation requests. `workbookGridEditValue`
constructs declared direct-value intent without rewriting raw authoring.

[Parent](../README.md) · [Source overview](../../README.md)

Pure workbook request, row, query, registry, startup, saved-view, and presentation models.

Models consume typed package facades and represent workbook-local decisions.
App workflow state remains in [app](../../app/README.md), operation lifetime in
[runtime](../runtime/README.md), and Timeline-specific models in
[Timeline models](../timeline/models/README.md).

## Record and mutation models

| File | Responsibility |
| --- | --- |
| [workbookTimestampFilterOperand.ts](workbookTimestampFilterOperand.ts) | Explicit-zone timestamp query parsing and nanosecond comparison, independent of write workflows. |
| [WorkbookGridDraftStore.ts](WorkbookGridDraftStore.ts) | Retained raw grid input, revision-specific validation, original baseline, explicit clear and authorization lifetime. |
| [WorkbookGridDraftStore.node.test.ts](WorkbookGridDraftStore.node.test.ts) | Exact input, stale completion, review and account/incident retirement evidence. |
| [WorkbookChosenUserNames.ts](WorkbookChosenUserNames.ts) | The names users were chosen by, shown in a cell from its submission until the server answers with the saved name. |
| [workbookGridEditValue.ts](workbookGridEditValue.ts) | Declared grid-only scalar and reference validation without changing unfinished text. |
| [workbookGridEditValue.node.test.ts](workbookGridEditValue.node.test.ts) | Field-family input, explicit-null and non-editable-field dispositions. |
| [assessmentWorkbookModel.node.test.ts](assessmentWorkbookModel.node.test.ts) | Tests contract-backed Assessment defaults, creation payloads, confidence, and support models. |
| [assessmentWorkbookModel.ts](assessmentWorkbookModel.ts) | Assessment workbook draft, payload, confidence-band, and support-row helpers. |
| [entityClipboardPastePlan.node.test.ts](entityClipboardPastePlan.node.test.ts) | Tests Entity scalar routing, exact-origin all-create requests, and fail-closed target/authority handling. |
| [entityClipboardPastePlan.ts](entityClipboardPastePlan.ts) | Pure Entity scalar-versus-batch paste planning with current-record, writable-field, grouping, create-capability, and exact-surface admission. |
| [entityCellPresentation.ts](entityCellPresentation.ts) | Shared committed renderer labels and independent readable Find fragments for Hosts and Identities. |
| [entityCellPresentation.node.test.ts](entityCellPresentation.node.test.ts) | Exact fallbacks, collection fragment boundaries and metadata/placeholder exclusions for both schemas. |
| [entityIdentifierClasses.ts](entityIdentifierClasses.ts) | Entity identifier field classification used by merge review. |
| [entityMergePlan.node.test.ts](entityMergePlan.node.test.ts) | Tests owner-aligned identifier normalization, promotion ordering, duplicates, and alias policy. |
| [entityMergePlan.ts](entityMergePlan.ts) | Pure Entity merge identifier outcomes and review explanation. |
| [entityWorkbookModel.node.test.ts](entityWorkbookModel.node.test.ts) | Tests Entity identifier editability, row normalization, and workbook payload construction. |
| [entityWorkbookModel.ts](entityWorkbookModel.ts) | Host/identity entity row, merge-plan, grouping, and payload helpers. |
| [evidenceLifecycleViewModel.node.test.ts](evidenceLifecycleViewModel.node.test.ts) | Tests owner-valid Evidence lifecycle and object-blob upload combinations. |
| [evidenceLifecycleViewModel.ts](evidenceLifecycleViewModel.ts) | Evidence lifecycle display/count view-model helpers. |
| [genericWorkbookModel.node.test.ts](genericWorkbookModel.node.test.ts) | Tests generic creation/edit payloads, omission, explicit clears, and authoring minima. |
| [genericWorkbookModel.ts](genericWorkbookModel.ts) | Generic system-view create/edit payload, enum and validation helpers, and the labels of rows and cells: a record reference reads as its record's label, a user as their name. |
| [workbookClipboardPaste.node.test.ts](workbookClipboardPaste.node.test.ts) | Tests bounded paste columns/targets and exact generated paste-capable surface identities. |
| [workbookClipboardPaste.ts](workbookClipboardPaste.ts) | Exact generated paste-capable view parser plus bounded column/target constructors and semantic surface validation. |
| [workbookIncidentIdentity.ts](workbookIncidentIdentity.ts) | Incident identity normalization and loading-state model. |
| [workbookRequestDecoders.node.test.ts](workbookRequestDecoders.node.test.ts) | Tests exact creation, linked-note, collection, and patch request validation. |
| [workbookRequestDecoders.ts](workbookRequestDecoders.ts) | Fail-closed exact create, patch, linked-note, and collection-action request decoders with exhaustive generated action coverage. |

## Queries and surface registration

| File | Responsibility |
| --- | --- |
| [workbookColumnSizing.ts](workbookColumnSizing.ts) | Shared integer width validation downstream of the authored design projection. |
| [workbookContractRows.ts](workbookContractRows.ts) | Contract-backed row normalization and grid-column materialization helpers for workbook surfaces. |
| [workbookBooleanFilterOperand.ts](workbookBooleanFilterOperand.ts) | Contract boolean eligibility, strict typed operand admission and lossless restoration; server owns set normalization. |
| [workbookEnumFilterOperand.ts](workbookEnumFilterOperand.ts) | Active-contract enum choice projection, exact set-member edits, and mounted operand focus order; no query authority. |
| [workbookGridQueryControls.node.test.ts](workbookGridQueryControls.node.test.ts) | Tests ordered-sort lifecycle, duplicate/limit rejection, and reference-preserving no-ops. |
| [workbookGridQueryControls.ts](workbookGridQueryControls.ts) | Pure query-control projection, closure-free command descriptors, exact controlled-value parsers, ordered-sort commands, and surface-keyed transient reducer. |
| [workbookQuery.node.test.ts](workbookQuery.node.test.ts) | Tests declared query operators, argument shapes, sort, and grouping construction. |
| [workbookQuery.ts](workbookQuery.ts) | Workbook query, filter, sort, grouping, and request-building helpers, with the names and the order of groups of users. |
| [workbookSurfaceQueryRuntime.ts](workbookSurfaceQueryRuntime.ts) | Resolves exact view-schema contracts and rejects unknown schemas. |
| [workbookSurfaceRegistration.node.test.ts](workbookSurfaceRegistration.node.test.ts) | Tests for policy registration completeness, uniqueness, and extension-workspace exclusion. |
| [workbookSurfaceRegistration.ts](workbookSurfaceRegistration.ts) | Exact `view_schema_id` registration and bounded-context policy registry for all exposed workbook schemas. |
| [workbookSurfaceRegistry.node.test.ts](workbookSurfaceRegistry.node.test.ts) | Tests for workbook surface registry invariants. |
| [workbookSurfaceRegistry.ts](workbookSurfaceRegistry.ts) | Built-in/system/optional workbook surface registry and stable view-schema IDs. |

## Inspector and presentation models

| File | Responsibility |
| --- | --- |
| [workbookGridEntryFocus.ts](workbookGridEntryFocus.ts) | Generation-keyed grid-entry focus request and exact-acknowledgement model. |
| [workbookGridState.ts](workbookGridState.ts) | Contract-grid load-state presentation, incident-role interaction-mode helpers, and the one accessible name of a cell's value control (`workbookCellEditorName`: field, then saved row text or `new row`). |
| [workbookInspectorModel.node.test.ts](workbookInspectorModel.node.test.ts) | Tests immutable inspector configuration, default-closed state, subjects, and declared no-row behavior. |
| [workbookInspectorModel.ts](workbookInspectorModel.ts) | Pure inspector state machine for default-closed state, semantic subjects, active panels, no-row state, and invalidation generations. |
| [workbookRelationshipChip.ts](workbookRelationshipChip.ts) | Cross-surface relationship-chip presentation contract with no Timeline interpretation. |
| [workbookShellPresentation.ts](workbookShellPresentation.ts) | Pure account, active-system-surface, and Network Analysis presentation decisions. |
| [workbookViewBarWorkingSet.ts](workbookViewBarWorkingSet.ts) | Query-entry identities and descriptors for the view bar, the pivot-arrival description, and the query-entry capacity of each chrome mode. |

## Saved views and startup

| File | Responsibility |
| --- | --- |
| [workbookSavedViewControl.node.test.ts](workbookSavedViewControl.node.test.ts) | Tests saved-view resource states, active-surface filtering, and editable scope validation. |
| [workbookSavedViewControl.ts](workbookSavedViewControl.ts) | Saved-view control resource states, action feedback, and active-surface projections. |
| [workbookSavedViewPaginationMachine.node.test.ts](workbookSavedViewPaginationMachine.node.test.ts) | Tests saved-view page correlation, ordered accumulation, and terminal-page publication. |
| [workbookSavedViewPaginationMachine.ts](workbookSavedViewPaginationMachine.ts) | Pure saved-view pagination admission, page validation, accumulation, and completion. |
| [workbookSavedViewRuntime.node.test.ts](workbookSavedViewRuntime.node.test.ts) | Tests saved-view identity updates, display ordering, selection, and dirty-state helpers. |
| [workbookSavedViewRuntime.ts](workbookSavedViewRuntime.ts) | Saved-view runtime selection, dirty-state, and command helpers. |
| [workbookSavedViews.node.test.ts](workbookSavedViews.node.test.ts) | Tests saved-view normalization and persistence preserve saved-view and view-schema identities. |
| [workbookSavedViews.ts](workbookSavedViews.ts) | Saved-view resource normalization and payload helpers. |
| [workbookStartup.node.test.ts](workbookStartup.node.test.ts) | Tests the startup query read from a URL and the normalization of the server's startup selection. |
| [workbookStartup.ts](workbookStartup.ts) | The startup query read from a URL and the normalization of the server's startup selection. The server resolves the fallback order. |

## Ordinary creation seam

| File | Responsibility |
| --- | --- |
| [workbookAuthoringValues.ts](workbookAuthoringValues.ts) | Neutral declared writable-string and timestamp normalization, separate from raw authoring. |
| [workbookLineEndings.ts](workbookLineEndings.ts) | The relation between a stored value and the text of the text area that edits it: the text area holds line feeds only, and an edit changes only the span the analyst changed. |
| [workbookLineEndings.node.test.ts](workbookLineEndings.node.test.ts) | Kept carriage returns outside an edit, and every edit of every short value reading back as the text the analyst sees. |

[workbookSavedValues.ts](workbookSavedValues.ts) compares canonical saved field
values for independent draft review and explicit patch preparation.

[WorkbookLocalDraftStore.ts](WorkbookLocalDraftStore.ts) retains scalar editor values
for one source surface in a live Workbook runtime. It holds no mounted controls or
source-specific capture behavior; runtime retirement clears its values.
