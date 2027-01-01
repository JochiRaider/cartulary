# workbook/timeline/mutations/

[Parent](../README.md) · [Source overview](../../../README.md)

Monotonic admission and projection of Timeline query, mutation, replay, and live-event results.

The coordinator admits query, mutation, replay, conflict, and live-event results
against committed-version evidence before presentation observes them.

## Files

| File | Responsibility |
| --- | --- |
| [useTimelineRowMutationCoordinator.ts](useTimelineRowMutationCoordinator.ts) | Applies accepted presentation plans and composes committed-version, conflict, transaction, save-state, collaboration, and continuity owners. |

## Tests

| File | Responsibility |
| --- | --- |
| [useTimelineRowMutationCoordinator.test.tsx](useTimelineRowMutationCoordinator.test.tsx) | Characterizes accepted/stale action and mutation admission, query/action races, conflict state partitions, and committed-version high-water behavior. |

The retained Timeline mutation owner also exposes the file-draft promotion port.
Screenshot-only creation and ordinary first input share its existing creation
identity. [timelineFileDraftRecovery.node.test.ts](timelineFileDraftRecovery.node.test.ts)
verifies both orderings, detached acceptance and follow-on edits.

A conflict is registered where its own field was edited. `planTimelineConflictPlace`
reads the draft the unit captured for that field, so a later submission that
joined the unit does not move the conflict to its own surface.
[createTimelineMutationDriver.node.test.ts](createTimelineMutationDriver.node.test.ts)
holds a joined write to that.

`createTimelineMutationDriver` receives accepted clear predecessors and accepted
inspector submissions through the Workbook driver registry. It advances later
undispatched scalar baselines without altering exact dispatched attempts or
conflicted fields. For a queued write and an inspector submission, only a baseline
that holds the value the write replaced advances: another one has met a colleague's
later change. The editor draft registry
retains newer authoring, including an editor still open at acknowledgement.
`useTimelineRowMutationCoordinator.applyAcceptedBatchRows` publishes a complete
batch receipt in one projection commit and preserves existing mention notices.

Queue admission refusal is distinct from a submitted operation's settlement.
The driver reports refusal to the command owner so its scalar/collection
deduplication entry can retire while the exact authoring revision remains.
A later explicit commit can retry that unsubmitted work; submitted failures and
uncertain requests keep their existing recovery and transaction identities.

An unsent scalar unit whose values equal the saved ones settles without a
request, unless an Inspector write on its way stores another value in the cell.

A `client_txn_conflict` halt does not settle its logical editor command. Queue recovery owns
attention while the original command remains pending; Retry or Discard settles
it once. Sending a rejection followed by acceptance to a Promise loses the later
result and can leave an acknowledged editor blocking the next gesture.

Other terminal rejections settle immediately, including validation errors, so
Find and range navigation can return to the original edit. Discarding their
retained queue unit does not settle the same command twice.

Accepted background input and fresh-draft restoration delegate to the cancellable
viewport-continuity owner. Active draft-to-record editor transfer remains here,
including newer text and native selection. Presentation cancellation cannot alter
accepted versions, acknowledgements, exact replay or required refresh reads.

`WorkbookTimelineMutationOwner` owns capture allocation, aliases and promotion even
while detached. Acknowledgement batches revision settlement and identity movement
before notifying subscribers. Active composition defers only the mounted row
replacement; retained acceptance and queue settlement proceed independently.

`createTimelineMutationDriver` marks successors with their create predecessor.
Only a never-dispatched FIFO head create can normalize its owned queued authoring;
exact dispatched replay remains immutable. Accepted successors patch owned fields,
including explicit clears, rather than diffing a whole old row. Discard settles
only captured revisions. Orphaned successors halt for local recovery instead of
becoming creates. The former row-wide discard reconstruction was removed.

`WorkbookTimelineMutationOwner` also owns the independent bulk-tag raw authoring
slot. Its authority lifecycle conceals suspended text, retains readable role/closure
work and clears retirement. Authoring publications reach only the bulk-tag leaf;
selection, queue accounting and captured batches remain separate.
