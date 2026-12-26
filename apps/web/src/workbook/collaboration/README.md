# workbook/collaboration/

[Parent](../README.md) · [Source overview](../../README.md)

Workbook interpretation of decoded collaboration events, presence, reset, and authorization recovery.

The [browser session](../../collaboration/README.md) owns WebSocket mechanics.
This layer interprets decoded events and coordinates workbook state.
Incident authorization belongs to the retained runtime's
[incident authority](../runtime/WorkbookIncidentAuthority.ts): it owns the one
authoritative read and its retry. The coordinator is its subscriber: whoever
reports uncertainty, it conceals collaboration state once per episode and acts on
the first observation that settles after it. An episode withdraws presence, rows
and query results but resets no inspector, continuity or Evidence presentation, so
restoration finds forms in place; terminal loss applies the full plan. The stream's own uncertainty reaches
the authority as a report like any owner's. These modules do not own
authentication transport.

## Files

| File | Responsibility |
| --- | --- |
| [useWorkbookCollaborationCoordinator.ts](useWorkbookCollaborationCoordinator.ts) | React external-store subscription, Strict Mode-safe lifetime lease, and collaboration-session adapter for the coordinator. |
| [WorkbookCollaborationCoordinator.ts](WorkbookCollaborationCoordinator.ts) | Sole shell-lifetime effect coordinator for decoded collaboration plans, injected timing, the collaboration side of authorization recovery (concealment, surface refresh, resume and reconnect), reset settlement, and active-surface reconciliation. |
| [workbookCollaborationEventPlan.ts](workbookCollaborationEventPlan.ts) | Pure closed routing from session events to Workbook-owned effects. |
| [workbookCollaborationInvalidationPlan.ts](workbookCollaborationInvalidationPlan.ts) | Pure ordered invalidation plans for reset, authorization suspension and loss, role, closure, and disposal transitions. |
| [workbookCollaborationMessages.ts](workbookCollaborationMessages.ts) | The record-changed message types and the workbook presence input helper. |
| [workbookCollaborationResetMachine.ts](workbookCollaborationResetMachine.ts) | Pure session-and-surface-keyed reset admission model. |
| [workbookCollaborationTiming.ts](workbookCollaborationTiming.ts) | Clock and cancellable scheduler capabilities used by the coordinator effect shell. |
| [workbookPresencePresentation.ts](workbookPresencePresentation.ts) | Projects deduplicated, scoped workbook presence into display modes and user summaries. |
| [workbookPresenceProjection.ts](workbookPresenceProjection.ts) | Pure exact-key presence snapshot/delta projection and active-sheet derivation. |
| [workbookPresencePublicationMachine.ts](workbookPresencePublicationMachine.ts) | Pure bounded debounce and stale-callback rejection for outgoing presence. |
| [workbookSurfacePort.ts](workbookSurfacePort.ts) | Active-surface identity and live-row reconciliation capabilities. |

## Tests

| File | Responsibility |
| --- | --- |
| [WorkbookCollaborationCoordinator.node.test.ts](WorkbookCollaborationCoordinator.node.test.ts) | Tests for presence, reset, cleanup ordering, authorization recovery, role downgrade, access loss, and late-work rejection. |
| [workbookCollaborationMessages.node.test.ts](workbookCollaborationMessages.node.test.ts) | Tests for Base, saved-view, and extension-workspace presence message construction. |
| [workbookCollaborationTransitionModels.node.test.ts](workbookCollaborationTransitionModels.node.test.ts) | Tests closed event routing and ordered reset, authorization, role, closure, and disposal plans. |

Record-change delivery advances the retained explicit-patch committed cache before
active-surface projection or client-transaction suppression. Contiguous validated
patches can complete a cached row; missing predecessors retain a version floor
until a full read. This observation does not acknowledge pending requests.

After an authorized observation, a cancelled presentation refresh is retried after
one second: React authority attachment or a newer query can cancel that read. A
transient or refused refresh reports uncertainty again, and the incident authority
starts that observation no sooner than one second after its previous uncertainty
read; a report arriving while that refresh runs cancels it and awaits the next
observation without concealing again; a contract failure leaves the coordinator suspended until recovery is
requested again. Replay waits for a current accepted read in every case. Loss found by any
observation conceals collaboration state; the shell forwards it to the
application.

Read-only consumers subscribe to `getReadAuthorization` through the coordinator.
It retires immediately on session/incident authority loss and resumes only after
current authorization and accepted surface confirmation. Mutation replay can
remain paused for a recovered viewer; that write policy does not prohibit reads.
