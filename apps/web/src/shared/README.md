# shared/

[Source overview / parent](../README.md)

Cross-feature validation, public errors, semantic contracts, and interaction helpers.

These helpers serve multiple features. Workbook-specific coordination stays
in [workbook](../workbook/README.md). The recovery boundary is shared with
Network Analysis and imports no concrete feature owner. Registered overlay-menu
navigation uses semantic element refs without timers.

## Files

| File | Responsibility |
| --- | --- |
| [auditReadValues.ts](auditReadValues.ts) | Shared audit filter fields, timestamp normalization, validation, and JSON display formatting. |
| [displayName.ts](displayName.ts) | Shared display-name validation. |
| [incidentResource.ts](incidentResource.ts) | Incident-resource validation and ordering of authoritative observations. |
| [publicError.ts](publicError.ts) | Shared public-error normalization helpers and the closed client-local error-code set. |
| [publicErrorPresentation.ts](publicErrorPresentation.ts) | Maps structured public errors and operation families to safe presentation. |
| [sheetRef.ts](sheetRef.ts) | Workbook sheet-reference validation, stable keys, and semantic equality. |
| [useRegisteredOverlayNavigation.ts](useRegisteredOverlayNavigation.ts) | Overlay keyboard navigation and focus restoration through registered semantic element refs; arrow keys reach `aria-disabled` items only when the consumer asks. |
| [useTransientMessageController.ts](useTransientMessageController.ts) | Transient-message visibility timer with interaction pauses and explicit dismissal. |
| [workbookShellContracts.ts](workbookShellContracts.ts) | Shared app/workbook shell contracts for account identity, application menu handoff, incident-controls renderer props, and the authorization-recovery capability and outcomes. |

## Tests

| File | Responsibility |
| --- | --- |
| [publicError.node.test.ts](publicError.node.test.ts) | Direct tests for allowlisted public detail projection, unsafe-message sanitization, and client code disjointness from registered server codes. |
| [publicErrorPresentation.node.test.ts](publicErrorPresentation.node.test.ts) | Tests structured error presentation by operation context without inspecting human messages. |
| [useRegisteredOverlayNavigation.test.tsx](useRegisteredOverlayNavigation.test.tsx) | Tests registered overlay focus reconciliation, restoration cancellation, and removed items. |
| [useTransientMessageController.test.tsx](useTransientMessageController.test.tsx) | Tests visible-time dismissal, hover/focus pausing, and transient-message lifetime. |

## Recovery presentation boundary

| File | Responsibility |
| --- | --- |
| [workbookRecoveryNavigation.ts](workbookRecoveryNavigation.ts) | Instance-scoped metadata registration, logical-work counts, semantic parent routing, selected attachment and disposal; a selection whose source conceals its item while the runtime is suspended stays selected until that source's next update settles it. No execution state. |
| [WorkbookRecoveryBoundary.tsx](WorkbookRecoveryBoundary.tsx) | Owner adapters, detail portals and inspector/dialog attachment coordination. |
| [workbookRecoveryNavigation.node.test.ts](workbookRecoveryNavigation.node.test.ts) | Identity continuity, deduplication, ordering, stale registration/activation, withdrawal, selections held through suspension, and disposal. |

Publish safe metadata only while the owner authorizes it. Preserve the owner's
logical identity through capture and refresh, with child conflicts and covered
surface reads attributed to their parent. Each owner subscribes independently;
registration tokens fence retired publishers. The Workbook shell owns one list
and detail host; features own their forms, requests, receipts and detach policy.

Workbook layout owns the single auxiliary dock host for Record, Work and
Recovery. Its adjacent and responsive overlay geometry keeps navigation and
status outside the panel; feature owners retain operation state.

Overlay consumers may supply `onRestoreFocus` to `useRegisteredOverlayNavigation`
when return focus belongs to a semantic owner. Without it, the registered DOM
trigger/fallback behavior is unchanged. Consumers wire item focus and overlay
blur; focus exit closes without restoration and Tab remains native by default.
