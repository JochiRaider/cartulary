# workbook/query/

[Parent](../README.md) · [Source overview](../../README.md)

Instance-owned surface queries, committed-record capabilities, latest-request admission, and live-row reconciliation.

Queries bind admission, live reconciliation, protected-state cleanup, and
teardown to the consuming workbook instance. Shared query-row contracts belong
here and are consumed by Timeline as well as other surfaces.

## Files

| File | Responsibility |
| --- | --- |
| [useAssessmentSurfaceQuery.ts](useAssessmentSurfaceQuery.ts) | Assessment-owned query construction, admission, live reconciliation, refresh, access cleanup, and cancellation. |
| [useEntitySurfaceQuery.ts](useEntitySurfaceQuery.ts) | Independent Hosts and Identities reads with Entity-owned conversion and partial indexing. |
| [useGenericSurfaceQuery.ts](useGenericSurfaceQuery.ts) | Schema-keyed generic query admission, schema matching, Notes normalization, live reconciliation, stale-row retention, access cleanup, and cancellation. |
| [WorkbookCommittedRecordPort.ts](WorkbookCommittedRecordPort.ts) | Semantic capabilities for authoritative committed records and complete accepted mutation receipts, independent of subsequent query reads. |
| [workbookLatestRequest.ts](workbookLatestRequest.ts) | Instance-local latest-request sequencing, supersession abort, and current-result admission. |
| [WorkbookQueryRow.ts](WorkbookQueryRow.ts) | Shared schema-keyed view-query row shape below Timeline ownership. |
| [workbookQueryRowPatch.ts](workbookQueryRowPatch.ts) | Pure sparse-patch application for shared query rows. |
| [WorkbookViewQueryPort.ts](WorkbookViewQueryPort.ts) | Shared abortable query capability returning correlated, contract-normalized rows. |
| [WorkbookQueryBrowser.ts](WorkbookQueryBrowser.ts) | Staged complete-result admission, bounded windows, request checkpoints, continuation and restart. |
| [WorkbookQuerySurfaceLayout.tsx](WorkbookQuerySurfaceLayout.tsx) | Explicit query-provider adapter for the reusable frame, presentation binding and browsing controls. |
| [WorkbookQueryBrowsingControls.tsx](WorkbookQueryBrowsingControls.tsx) | Explicit keyboard continuation, earlier checkpoints, cursor-free refresh, and local query Retry/Revert. `workbookBrowsingStatus` derives the strip's row-count sentence together with the facts it states (`data-browsing-rows`, `data-browsing-continuation`, `data-browsing-pending` on the status element), which are what tests read; `data-browsing-status` marks the element in every state. A continuation is stated only while no read is in flight, so a test that expects one waits for the read to settle. |
| [WorkbookQueryBrowsingContext.tsx](WorkbookQueryBrowsingContext.tsx) | Workbook-scoped browsing lifetimes and accepted query presentation. |
| [workbookQueryMetadata.ts](workbookQueryMetadata.ts) | Canonical metadata validation and authored-intent preservation. |

## Tests

| File | Responsibility |
| --- | --- |
| [workbookQueryMetadata.node.test.ts](workbookQueryMetadata.node.test.ts) | Canonical query correlation, required paging, authored-sort preservation and continuation mismatch rejection. |
| [WorkbookQueryBrowser.node.test.ts](WorkbookQueryBrowser.node.test.ts) | Window bounds, opaque cursors, checkpoint exhaustion, atomic admission, supersession and recovery. |
| [ordinaryCreateQuery.test.tsx](ordinaryCreateQuery.test.tsx) | Ordinary accepted-version floors, filtered membership and concealment of obsolete reads. |
| [useAssessmentSurfaceQuery.test.tsx](useAssessmentSurfaceQuery.test.tsx) | Direct rapid-filter, stale-error, live-patch, access-loss, inactive-surface, and teardown characterization. |
| [useEntitySurfaceQuery.test.tsx](useEntitySurfaceQuery.test.tsx) | Independent-sheet reads, reference revalidation, stale-result, live-patch, access-loss, cleanup and teardown. |
| [useGenericSurfaceQuery.test.tsx](useGenericSurfaceQuery.test.tsx) | Direct Notes normalization, schema-switch, mismatched-envelope, stale-row, access-loss, inactive-surface, and teardown characterization. |
| [workbookLatestRequest.node.test.ts](workbookLatestRequest.node.test.ts) | Tests exclusive latest-request ownership and supersession aborts. |

## Browsing lifetime

`WorkbookQueryBrowsingProvider` is required for query-connected surfaces and
their isolated fixtures. Provider-free layout and Recovery fixtures do not
construct query browsing.
Render prepares only a binding identity. Layout effects commit its unique token,
create or reuse the browser, subscribe, and register the matching reader before
dependent reads. Inactive and uncommitted bindings have no browser; an
acceptance-required read rejects instead of dispatching through an alternate
owner. A replaced token cannot admit results, remove a successor's reader, or
detach its browser.

Detachment cancels reads and releases passive rows while retaining eligible
bounded checkpoints and anchors. Authority invalidation and provider retirement
clear protected state and reject late results. An explicit refresh routes through
the current committed reader; it has no direct-refresh fallback.

Each active surface retains at most three pages of 100 records and twenty
request-only return checkpoints. Explicit refresh retires the old cursor chain,
including after a failed restart. Live invalidations coalesce and re-read only
the current window. Selection refers to loaded query members; drafts, inspectors
and mutation receipts remain independent.

For deliberate navigation, the registry stages a bounded locator/query page for
its source reader to accept. It returns an opaque acceptance handle with current
state and membership checks; release discards only that handle's unaccepted
request, leaving an accepted page under query ownership. Replaced requests cannot
cancel their successors. The [navigation coordinator](../navigation/README.md)
sequences committed selection, semantic grid focus and explicit inspector focus.
The registry publishes presentation bindings on a separate subscription channel
so grid-handle refresh does not produce a React query-state render loop. Mounted
presentation, grid eligibility and inspector readiness remain distinct. Ordinary
entry-focus behavior stays with its existing surface owner.

Presentation ownership is acquired once when a surface commits its mount.
Subsequent readiness and detachment updates are accepted only from that token;
an older still-mounted surface cannot reclaim ownership by rendering again.
Cleanup also checks the token, so retiring an old surface preserves its successor.

The incident collaboration coordinator keeps a stable invalidation binding while
sheet readers change. Initial authorization recovery has its own effect; neither
reference-broker replacement nor a sheet query restarts that authority loop.
Grouping uses full-row `group_values`, with owner-supplied bucket comparison;
server row ordering remains unchanged within buckets.

Startup authorization may replace an in-flight reference broker. The Entity
reference reader completes that unfinished obligation through the replacement;
an already accepted reference set does not trigger another eager read.

Timeline mention rendering retains a named, bounded Host/Identity observation in useEntityReferenceRows. It reads the existing query port directly, separately from authored Entity sheet queries. It no longer depends on the ordinary reference broker. Specialized mention resolution continues to own its own candidate workflow.

Acceptance-required recovery rejects failed, aborted or superseded Entity reference
reads. Silent ordinary reference observations cannot settle a feature-owned
acknowledged refresh obligation.

Entity sheet activation requires an exact active schema: Hosts and Identities
read only while selected. Timeline reference observations retain an independent
bounded reader; inactive sheets cannot satisfy acceptance-required recovery.
