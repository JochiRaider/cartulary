# workbook/features/notes/

[Parent](../README.md) · [Source overview](../../../README.md)

Source-bound and Notes-sheet authoring with retained atomic Note creation and recovery.

Inspector source attachment and Notes-sheet authoring use the same operation
owner without silently retargeting retained contextual drafts. Transport and
source discovery use [workbook adapters](../../adapters/README.md).

## Files

| File | Responsibility |
| --- | --- |
| [NoteCreateContext.ts](NoteCreateContext.ts) | React context and sheet attachment for retained Note creation ownership. |
| [NoteCreateForm.tsx](NoteCreateForm.tsx) | Note authoring form with source context and reviewed submission; moves focus only on an explicit open. |
| [noteCreateModel.ts](noteCreateModel.ts) | Note source identities, drafts, read capabilities, validation, and request preparation. |
| [noteCreateOperation.ts](noteCreateOperation.ts) | Note creation reviews, immutable attempts, receipts, outcomes, and owner entries. |
| [NoteCreateRecovery.tsx](NoteCreateRecovery.tsx) | Retained Note creation replay and reconciliation recovery controls. |
| [NoteSheetAuthoring.tsx](NoteSheetAuthoring.tsx) | Notes sheet authoring bound to the Note creation owner. |
| [NoteSourceControl.tsx](NoteSourceControl.tsx) | Note source selection and source-context presentation. |
| [useNoteCreateAttachment.ts](useNoteCreateAttachment.ts) | Attaches Note presentation to retained source-bound creation state. |
| [WorkbookNoteCreateOwner.ts](WorkbookNoteCreateOwner.ts) | Source-bound Note drafts, atomic creation attempts, replay, and reconciliation ownership; keeps presentation attachment through suspension and records which attachment `begin` or `resume` opened. |

## Tests

| File | Responsibility |
| --- | --- |
| [noteCreateAuthoring.test.tsx](noteCreateAuthoring.test.tsx) | Tests contextual Note sources, retained inspector drafts, independent sheet authoring, and in-place restoration after suspension without moving focus. |
| [noteCreateRecovery.node.test.ts](noteCreateRecovery.node.test.ts) | Tests Note receipt integrity, newer source evidence, and renewed review after authority restoration. |

`noteRecoveryItems.ts` projects one logical creation across its draft, captured attempt
and acknowledged refresh. The recovery component subscribes to this owner and
attaches its existing form through the shared boundary. Detachment releases the
presentation token while retaining raw authoring and captured execution.

NoteSourceControl stages one source through bounded Workbook discovery across its
four adopted source surfaces. Retained source metadata includes its reviewed row
version, never the full row. Surface changes and query edits preserve the staged
source; explicit Apply or Clear changes the parent source. Unlinked creation and
source replacement review remain Note-owner decisions.

## Existing Note associations

`WorkbookNoteAssociationOwner.ts` retains association attempts separately from
creation drafts. Source and related-note contributions appear in Relationships;
evidence appears in Evidence. `NoteAssociationPanel.tsx` uses asynchronously paged
reads, explicit empty/loading/stale/access states, canonical action bindings and
existing reference discovery. The related-note read lists the inspected Note's
outgoing references only, and each can be removed from it; the Notes that cite
it appear in the Referenced by region, as other incoming links do.

Related-note navigation uses the required navigation action supplied by generic
inspector composition. The workbench locates and admits the destination before replacing
selection and opening Record. Association authoring still uses its owner reader;
there is no providerless navigation scan or extra retained navigated row.

Transport captures immutable POST bytes and original transaction identity.
`NoteAssociationRecovery.tsx` remains reachable after inspector closure. Accepted
receipts survive failed reads, and Retry refresh never writes. Current editor
access permits exact replay after incident closure; fresh writes still require an
open incident. Suspension conceals state; account replacement or incident
retirement clears the prior owner's protected state.

The public association contract is owned by Artifacts and composed through
Workbook; Links retains canonical identities, provenance and revisions. Notes
fields are not extended with invented PATCH keys. `noteAssociations.test.tsx`
and the owner-routed browser scenarios cover replay, refresh, directional
navigation, authoring and authority lifetimes.

Note source review uses the shared single-target radios with full wrapping labels
and IDs. The accepted source summary also shows its full ID. Apply/Cancel stays
inside the existing source owner: retained record ID, view identity, reviewed row
version and label remain associated across paging, surface changes and cancellation.
No detail read is added to display identity; authorization concealment covers the
selected label and ID.
