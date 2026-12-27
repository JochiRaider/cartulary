# imports/

[Source overview / parent](../README.md)

Workbook Import workflow ownership, captured requests, mapping, and job observation.

Transport and generated protocol aliases live in
[services](../services/README.md). Mapping interpretation stays with the
consuming feature. The [app bindings](../app/README.md) retain workflow lifetime,
and the [Import Assistant](../workbook/features/README.md) supplies presentation.

## Files

| File | Responsibility |
| --- | --- |
| [CommittedSourceContext.tsx](CommittedSourceContext.tsx) | Narrow navigation capability from imported data to immutable source inspection. |
| [CommittedSourcesPanel.tsx](CommittedSourcesPanel.tsx) | Source list and detail observations, original attribution and explicit byte download. The list appends a page with `Load more sources` through the shared `ListAppend` part, so the command keeps keyboard focus and no added row takes it; the list keeps its loaded rows while a source is open, and returns focus to the opened row. |
| [importCoordinator.ts](importCoordinator.ts) | Paginated discovery, preview, mapping approval, selection, apply, polling, and cancellation orchestration over validated Import/job operations. |
| [importRequests.ts](importRequests.ts) | Captures immutable upload and write attempts with scope and transaction identity for replay. |
| [WorkbookImportController.ts](WorkbookImportController.ts) | Workbook import workflow owner for upload, mapping, approval, selection, apply, and recovery. |
| [workbookImportBinding.ts](workbookImportBinding.ts) | Feature-owned presentation inputs with typed extension route readiness. |
| [workbookImportMapping.ts](workbookImportMapping.ts) | Workbook mapping drafts, advisory suggestions, validation, request construction, and clipboard rectangles. |
| [workbookImportState.ts](workbookImportState.ts) | Workbook import session, unit, and operation state with apply blockers and outcome projections. `roleCanWrite` says whether the member's role may import at all, apart from a closed incident, so the panel can state that reason. |

## Tests

| File | Responsibility |
| --- | --- |
| [importCoordinator.test.ts](importCoordinator.test.ts) | Characterization for opaque cursor traversal, exact envelopes, preview/approval separation, stale fingerprints, CSRF, and public errors. |
| [importJobObservation.node.test.ts](importJobObservation.node.test.ts) | Tests bounded import job reads, explicit observation recovery, aborts, and regression rejection. |
| [WorkbookImportController.node.test.ts](WorkbookImportController.node.test.ts) | Tests import-stage authority fencing, advisory mapping suggestions, and duplicate destination errors. |

Presentation closure pauses observation. Temporary readiness loss pauses and
conceals same-lifetime work. Rebinding restores
review without resuming observation; explicit observation/recovery uses retained
receipts and exact captured requests. Unsupported versions, definitive claim/access loss or a current
protocol defect retires protected Import state. The browser does not implicitly
cancel server jobs. `workbookImportBinding.ts` owns the presentation input type;
its readiness comes from the extension availability owner rather than a UI Boolean.

Discovery and apply timing marks separate user acceptance, each transport attempt, and the
exact admitted job. They retain only opaque correlation identities and never
file contents, filenames, credentials, or an inferred completion timestamp.

Apply acceptance precedes the mandatory current-session and selection reads; a
replay retains the same transaction and records another dispatch, not another
accepted action.

[CommittedSourcesPanel.test.tsx](CommittedSourcesPanel.test.tsx) covers separate application identities for equal bytes, inert text, deliberate downloads, detached/read-denied observations, and a list that appends later pages with focus kept on its command, keeps its rows while a source is open and keeps them when a later page fails.
