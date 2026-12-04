# workbook/features/parties/

[Parent](../README.md) · [Source overview](../../../README.md)

Party candidate discovery, independent reference-pair edits, and staged creation/linking recovery.

Party creation and source reference changes are separate operations with
independent receipts. Candidate discovery preserves Party identity through
paging; recovery can finish linking without repeating accepted creation.

## Files

| File | Responsibility |
| --- | --- |
| [PartyLinkControls.tsx](PartyLinkControls.tsx) | Party pair selection, independent clearing, and new-Party authoring controls; renders only the modes the pair values make meaningful. |
| [partyLinkModel.ts](partyLinkModel.ts) | Supported Party reference pairs, offered modes, actions, reviewed values, and source patch preparation. |
| [PartyLinkPanel.tsx](PartyLinkPanel.tsx) | Party linking panel composing candidate selection and source-pair actions. |
| [PartyLinkRecovery.tsx](PartyLinkRecovery.tsx) | Party creation and source-patch status with independent recovery actions. |
| [partyLinkStyles.ts](partyLinkStyles.ts) | Shared Party linking input and layout styles. |
| [useGenericPartyLinkWorkflow.ts](useGenericPartyLinkWorkflow.ts) | Binds generic workbook inspectors to Party linking ownership and commands. |
| [usePartyCandidates.ts](usePartyCandidates.ts) | Paged Party candidate discovery with retained results and explicit retry. |
| [usePartyModeFocus.ts](usePartyModeFocus.ts) | Moves focus to the nearest surviving pair mode when an activated mode stops being offered. |
| [WorkbookPartyLinkOperationOwner.ts](WorkbookPartyLinkOperationOwner.ts) | Coordinates Party creation and source linking as separately captured and recoverable operations. |

## Tests

| File | Responsibility |
| --- | --- |
| [partyLinkControls.test.tsx](partyLinkControls.test.tsx) | Tests independent pair edits, deliberate Party authoring, and candidate-page retry. |
| [WorkbookPartyLinkOperationOwner.test.ts](WorkbookPartyLinkOperationOwner.test.ts) | Tests Party/source receipt retention, coordinated admission, and link-only recovery after creation. |

## Ordinary creation seam

| File | Responsibility |
| --- | --- |
| [partyOrdinaryCreate.ts](partyOrdinaryCreate.ts) | Ordinary Party preparation and packaged timezone admission; matching stays with Parties. |

Single-target discovery uses the shared bounded native radio presentation with
wrapping labels and full IDs. The selected target and current link remain
inspectable. Clear selected party changes only staged target state and restores
focus to the first enabled candidate or loaded-Party filter; it does not clear a
saved link or source wording. Link existing party remains the explicit mutation
boundary. The accumulated-page reader and revision invalidation remain Party-owned.
Authority concealment applies to both labels and IDs.

The five pair modes follow the pair values: a mode the current values make
meaningless is not rendered, and an offered mode is disabled only while it is
transiently unavailable, such as during a pending patch. When a focused mode's
own submission removes it, focus moves to the nearest surviving mode, then the
first enabled candidate or loaded-Party filter. The panel holds that intention
across the remount each row revision causes, and it waits while the controls
are transiently unavailable; newer interaction or a different record, pair or
authority context discards it.

`Clear both` is the one mode that asks first: it opens the shared inline
confirmation below its trigger with focus on Cancel. Cancel or Escape sends
nothing and returns focus to `Clear both`; Confirm returns focus there, sends
one patch clearing the pair's two fields and is disabled while the controls
are. A saved row version remounts the controls and drops an open
confirmation. The other four modes stay one-step.
