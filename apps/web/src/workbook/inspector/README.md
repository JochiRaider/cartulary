# workbook/inspector/

[Parent](../README.md) · [Source overview](../../README.md)

Canonical inspector subjects, declared capability admission, related-record workflows, and History composition.

Canonical subjects and declared feature capabilities determine inspector content.
Source-specific composition belongs in [features](../features/README.md) and
[Timeline](../timeline/README.md). Shared History operation lifetime belongs in
[history](../history/README.md); this directory owns its inspector binding.

## Subdirectories

| Directory | Responsibility |
| --- | --- |
| [presentation/](presentation/README.md) | Shared inspector shells, panels, actions, feedback, and History event rendering. |

## Declared inspector composition

| File | Responsibility |
| --- | --- |
| [canonicalInspectorAdmission.ts](canonicalInspectorAdmission.ts) | Admits exact canonical inspector features and derives stable feature identity. |
| [inspectorCapabilityResolver.node.test.ts](inspectorCapabilityResolver.node.test.ts) | Tests exact canonical schema/feature tuples and contextual or History action classification. |
| [inspectorCapabilityResolver.ts](inspectorCapabilityResolver.ts) | Resolves canonical inspector capabilities, the admitted groups a panel presents itself (each still one Commands descriptor), and supported record History actions. |
| [useWorkbookInspectorCoordinator.test.tsx](useWorkbookInspectorCoordinator.test.tsx) | Direct tests for retargeting, lifecycle invalidation and idempotent close. |
| [useWorkbookInspectorCoordinator.ts](useWorkbookInspectorCoordinator.ts) | Schema-bound inspector lifecycle coordinator for explicit open/close, stable row subjects and ordered feature invalidation. |
| [useWorkbookInspectorReturn.test.tsx](useWorkbookInspectorReturn.test.tsx) | Tests the return to a control outside the grid, to a cell through the grid, to the row of a control the grid draws, down the ladder when the invoker is gone, a declared invoker, a declared grid control that its owner finds again, an active cell that moved where the inspector follows it, focus that the analyst put elsewhere, and a dismissal by the inspector's key. |
| [useWorkbookInspectorReturn.ts](useWorkbookInspectorReturn.ts) | Sole owner of where focus goes when an inspector closes: to the row or control it was invoked from. It records the invoker at each invocation, from keyboard focus or from a declaration when the invoker is gone by the close, and returns there once: when the closing region took focus along, or when the analyst dismissed the inspector with `Esc`, pressed inside it (Core 03 REQ-03-220). A close by a control that remains leaves focus on it. A control outside the grid takes focus itself. The grid keeps a row's command drawn while it holds focus, so such a command takes focus back too; once the grid has drawn it anew, or where the inspector follows the active cell and that cell has moved, the cell takes its place. A control inside a field's cell is declared by an owner that finds it again at the return, or stands for its cell, and every other return goes through the grid. The layout calls it at the region's opening and closing and tells it of its own `Esc` close. |
| [WorkbookInspectorContextualActions.tsx](WorkbookInspectorContextualActions.tsx) | Renders admitted contextual inspector actions from canonical feature declarations, and the Workflow section in its four groups. |
| [WorkbookInspectorDetails.tsx](WorkbookInspectorDetails.tsx) | The attached field editor in its value's place: its group, key rule, focus, and the unsaved-change region with its `Update` command. Source owners supply the control and its feedback. |
| [WorkbookInspectorSavedDetails.tsx](WorkbookInspectorSavedDetails.tsx) | Independent saved-value reading in declared order with optional presentation slots, and the one rule that lays a field out as a compact property row or a narrative. |
| [inspectorSavedCellText.ts](inspectorSavedCellText.ts) | The one wording of a saved value: its empty states, or the text it reads as. Saved details and the notice of a changed saved field share it. |
| [WorkbookInspectorDeclaredPanelList.tsx](WorkbookInspectorDeclaredPanelList.tsx) | Renders declared inspector panels in their owner-defined order. |
| [WorkbookInspectorReferencedByRegion.test.tsx](WorkbookInspectorReferencedByRegion.test.tsx) | Tests that Referenced by reads only when expanded, aborts on retarget, pages on request, marks itself stale without reading, and keeps focus on its disclosure row. |
| [WorkbookInspectorReferencedByRegion.tsx](WorkbookInspectorReferencedByRegion.tsx) | The Referenced by disclosure at the end of Relationships: incoming and outgoing links, text states, Retry, Refresh, Show more and the scope sentence. |
| [WorkbookInspectorRelatedRecordOpen.test.tsx](WorkbookInspectorRelatedRecordOpen.test.tsx) | Tests that a related record opens on the surface its own reference supplies, from Details and from items. |
| [WorkbookInspectorRelatedRecordOpen.tsx](WorkbookInspectorRelatedRecordOpen.tsx) | The open-record command beside one related-record reference, shared by every Record panel, including the assessment subject, whose surface its subject type names. |
| [WorkbookRecordContextEntries.node.test.ts](WorkbookRecordContextEntries.node.test.ts) | Tests record-context entry eligibility and its re-evaluation at activation. |
| [WorkbookRecordContextEntries.ts](WorkbookRecordContextEntries.ts) | Eligible record-context entries from declared eligibility (always, or a field value in a closed set), local availability and the renderable workspaces; the field-value seed captured at activation; and the port the shell fills with their destination owners. |
| [WorkbookRecordReferenceContext.ts](WorkbookRecordReferenceContext.ts) | The record-reference reader, stale marks and in-memory expansion the shell supplies to the region. |
| [WorkbookRecordReferenceReadController.ts](WorkbookRecordReferenceReadController.ts) | Read discipline for one region: read on expansion, settle a retarget, abort superseded reads, retain at most one hundred items. |

## Related-record authoring

| File | Responsibility |
| --- | --- |
| [InspectorCreateRelatedWorkflow.tsx](InspectorCreateRelatedWorkflow.tsx) | Inspector related-record authoring presentation over declared feature commands. |
| [inspectorRelatedRecordModel.node.test.ts](inspectorRelatedRecordModel.node.test.ts) | Tests related-record field and input seeds. |
| [inspectorRelatedRecordModel.ts](inspectorRelatedRecordModel.ts) | Shared draft seed builder and retained-owner presentation types. |
| [useInspectorCreateRelatedWorkflow.test.tsx](useInspectorCreateRelatedWorkflow.test.tsx) | Checks every authored creation feature has exactly one retained owner and unbound actions cannot dispatch. |
| [useInspectorCreateRelatedWorkflow.ts](useInspectorCreateRelatedWorkflow.ts) | Presentation attachments to the retained contextual, coordination, anchored Evidence and Note create owners. |

## Record History

| File | Responsibility |
| --- | --- |
| [useWorkbookRecordHistoryController.ts](useWorkbookRecordHistoryController.ts) | Binds shared History reads/actions to the canonical Inspector subject or an explicit Recovery read locator and the existing History owner. |
| [useWorkbookRecordHistoryFocus.ts](useWorkbookRecordHistoryFocus.ts) | History action focus coordination using stable action and rollback identities. |
| [workbookHistoryPresentationModel.node.test.ts](workbookHistoryPresentationModel.node.test.ts) | Tests consistent History technical-field ordering and rollback/pending labels. |
| [workbookHistoryPresentationModel.ts](workbookHistoryPresentationModel.ts) | Builds History event, rollback-label, and pending-operation presentation. |
| [workbookHistoryRecovery.characterization.test.tsx](workbookHistoryRecovery.characterization.test.tsx) | Tests acknowledgement before refresh completion and selection-lifetime fencing of admitted effects. |
| [WorkbookInspectorRecordHistory.test.tsx](WorkbookInspectorRecordHistory.test.tsx) | Tests advertised History loading, stable rollback selectors, and exact tombstone restore versions. |
| [WorkbookInspectorRecordHistory.tsx](WorkbookInspectorRecordHistory.tsx) | Record History inspector composition and browsing controls. |
| [workbookRecordHistoryModel.node.test.ts](workbookRecordHistoryModel.node.test.ts) | Tests stable subject references and rejection of events from obsolete phases or identities. |
| [workbookRecordHistoryModel.ts](workbookRecordHistoryModel.ts) | Subject attachment and unsubmitted review over the sole accepted History browsing representation; display phases are derived. |
| [useWorkbookRecordHistoryState.ts](useWorkbookRecordHistoryState.ts) | Allocates one presentation state instance shared with the controller and, for Timeline, subject composition. |
| [workbookRecordHistoryOperation.ts](workbookRecordHistoryOperation.ts) | Builds inspector feedback for completed record History operations. |
| [workbookRecordHistoryOwnerEffects.ts](workbookRecordHistoryOwnerEffects.ts) | Coordinates History owner effects with inspector subject and presentation lifetime. |
| [WorkbookRecordHistoryPresentation.tsx](WorkbookRecordHistoryPresentation.tsx) | Loaded record History presentation with action and pending-state bindings. |

## Subjects and feedback

| File | Responsibility |
| --- | --- |
| [workbookInspectorErrorModel.node.test.ts](workbookInspectorErrorModel.node.test.ts) | Tests safe primary messages, decoded version-conflict identity, and sanitized details. |
| [workbookInspectorErrorModel.ts](workbookInspectorErrorModel.ts) | Shared inspector error and operation-feedback presentation models. |
| [workbookInspectorSubject.ts](workbookInspectorSubject.ts) | Constructs and compares canonical live/deleted inspector subjects and row bindings. |

## Ordinary edit drafts

| File | Responsibility |
| --- | --- |
| [WorkbookInspectorDraftStore.ts](WorkbookInspectorDraftStore.ts) | Account/incident-scoped raw drafts, explicit attachment, dependency review and revision-fenced retirement. |
| [useWorkbookInspectorEditDraft.ts](useWorkbookInspectorEditDraft.ts) | Canonical field/action binding and presentation detachment, independent from query object identity. |
| [WorkbookInspectorEditControl.tsx](WorkbookInspectorEditControl.tsx) | Accessible ordinary value control with retained reference identity and explicit clear intent. A compact property row gets the field's one-line control. |
| [WorkbookInspectorDraftFeedback.tsx](WorkbookInspectorDraftFeedback.tsx) | Local Resume/Discard and changed saved-value review. |
| [prepareWorkbookInspectorChange.ts](prepareWorkbookInspectorChange.ts) | Patch capability and scalar/action serialization; creation remains separately admitted. |
| [workbookInspectorOrdinaryAttention.ts](workbookInspectorOrdinaryAttention.ts) | Immutable draft/PATCH attention projection; preserves distinct newer authoring and captured operations, and leaves out a draft or operation whose editor is attached and presents it (Design §12.7). |
| [WorkbookInspectorDraftStore.node.test.ts](WorkbookInspectorDraftStore.node.test.ts) | Draft, capability, review, security and captured-revision regressions. |
| [useWorkbookInspectorEditDraft.test.tsx](useWorkbookInspectorEditDraft.test.tsx) | Frozen field/action binding through refresh, detachment, no-row and explicit return. |

[WorkbookExplicitPatchRecovery.tsx](WorkbookExplicitPatchRecovery.tsx) keeps
ordinary explicit attempt recovery reachable on its surface after inspector closure.
At its field a notice states the outcome on one wrapping line, names the field
only in its commands' accessible names, and carries the saved version as
`data-row-version`.

## Query windows

`useRetainedInspectorRow.ts` retains one source-accepted observation independently
of query-window membership. Query and operation adapters attach record, version,
and the existing runtime account/session/incident scope and read-revocation epoch when accepting
evidence. Conversions preserve that observation; rendering cannot create it.
Admission filters all candidates by identity, version and authority before choosing
the newest. An absent query member does not establish deletion. Authority changes
require fresh evidence, while interaction permissions and window eviction do not
revoke readable observations. Late write receipts retain their dispatch scope and
independent recovery lifetime; they cannot grant current read authority.

An authority suspension holds the observation instead of withdrawing it
(REQ-03-100). The hook returns it as `concealed` while the runtime is suspended,
and after restoration until its source accepts the record under the new lifetime
of the same account and incident. The held row keeps the inspector subject, so
the coordinator does not reset owner state; surfaces pass `concealed` to the
shell. A selection change, access loss, withdrawal without suspension or another
account settles the hold as before.

## Explicit presentation and feedback

Every live declared panel requires a feature-owned presentation model. Data state
and access are independent: read-only content remains readable, while concealed
panels expose neither content nor feedback. Shared rendering does not inspect
React children to guess emptiness or dispatch requests. A missing contribution
fails coverage instead of becoming an empty panel.

`useWorkbookInspectorFieldFeedback.ts` captures canonical field/action identity,
authoring revision and attachment with each attempt. Only matching authoring
receives field feedback; unassociated failures stay beside the originating action.
Changing raw text, null intent or reference selection retires obsolete feedback.
The draft and mutation owners retain recovery independently of this presentation.

Ordinary retained failure notices remain readable without another live-region
announcement. The attached field or originating action announces the rejection;
uncertain-operation and saved-refresh recovery retain their own status semantics.

## Saved values and region delivery

`WorkbookInspectorDetails.tsx` presents accepted fields in contract order and one
explicit editor attachment. The editor takes the value's place in its row: the
label stays, the field's read actions give way to the editor's commands, and the
rows below move only when the control itself grows. Its boundary is an outline,
which takes no room. `inspectorFieldLayout` in `WorkbookInspectorSavedDetails.tsx`
decides the row's layout for the saved value and the editor alike. A compact
property row holds the field's control in a one-line box, with the close
command as an icon so the control keeps its width; a narrative row holds a
multiline control that grows with its text. Source-preserving text gets a
multiline control in both, so a line break in a compact value survives an edit.
The control's line holds the control, its Clear command and Close editor.
`Update` belongs to the unsaved change: the component draws it beside that
region's title once a draft exists, so it takes no room on the control's line.
Update and Ctrl/Cmd+Enter submit everywhere, and Enter submits in a compact
row, where Alt+Enter inserts a line break and Shift+Enter does nothing; a
narrative row keeps Enter for its text. Without a draft there is nothing to submit and the keys send nothing. Blur retains the attached
editor; field switching, closing and Escape detach without submitting.

A saved field's read actions sit in the row's last column. Copy and Edit are
icon buttons named `Copy <field>` and `Edit <field>`, with the name as their
tooltip, so the column is two dense targets wide and the value keeps the room.
Every other field action keeps its label: `Manage` on a collection, and
`Resume draft` or `Review draft` for retained work.

The editor attaches without a title. Once the draft store holds a draft, the
group is named `Unsaved change: <field>` and shows the accepted value, the
explanation of explicit submission and `Discard draft`, until the draft is
submitted or discarded. A first value equal to the accepted one makes no draft.
An editor that cannot edit and holds no draft is not attached, so a read-only
row shows its saved value. A saved value is drawn anew when its editor attaches
or detaches, so `WorkbookInspectorSavedDetails.tsx` keeps which value each field
was expanded for.
Draft and PATCH owners retain work and receipts independently. `useWorkbookInspectorNotice.ts` asks the retained
operation owner's notice ledger to admit one announcement for an attempt and
transition. A remounted view does not own or reset that ledger.

Panel contributions contain nonempty ordered region descriptors. Synchronous
accepted values use snapshot regions; subscribed owners deliver a typed region
model through a render callback. This delivery slot preserves component identity
and existing lazy reads without an aggregate ready wrapper or another cache.
Each readable region distinguishes data from commands and authoring. Concealed
variants contain no renderable payload. Unrequested History remains neutral.

## Closed shell and saved-value presentation

`WorkbookInspectorShell` accepts exactly one saved, empty or creation variant.
Saved subjects require the admitted section sequence; empty selection has no
sections; creation requires its source context and local admitted sections. A
concealed saved subject keeps its identity, and with it focus recovery, but
renders no sections, labels, feedback or record metadata (Design §12.7).
The same sequence drives navigation and mounted content. Source compositions
resolve the variant before rendering, and creation context must match the schema.

`WorkbookInspectorSavedDetails` consumes accepted rows independently of editing.
`WorkbookInspectorDetails` supplies field attachments through an explicit
presentation contract of controls, commands and feedback. It does not import a
draft hook or draft store type. Source owners retain authoring state and supply
commands; append-only sources use the reader directly. Preserve null, unloaded,
empty text, false and zero as distinct saved values.

Query port identity follows accepted read scope, including its revocation epoch;
an unchanged authorization recheck does not reset a browsing chain or interrupt
an acknowledged operation's refresh. Timeline partial action receipts carry the
transport's dispatch-time observation. They can advance a saved-row projection
only from a matching admitted base version and scope; receipt retention itself
remains independent of whether protected content may currently be shown.

Related creation requires an explicit retained owner in the capability resolver.
Contextual Task/Decision, coordination, Note and anchored Evidence forms submit
through their own attachment leases; Assessment follow-on authoring uses its
Assessment owner. The inspector owns no fallback draft reducer, generic form or
direct create transport. Unknown additive actions are omitted. New features must
provide owner admission, captured attempts, receipts, authority and recovery before
joining the typed binding and authored-feature coverage check.

## History read continuity

[useWorkbookHistoryReadContinuity.ts](useWorkbookHistoryReadContinuity.ts) owns
presentation scroll/focus continuity for History reads. Its semantic control
anchor is scoped to the mounted panel, record/view, authorization lifetime and
request/cursor generation. It asks the inspector body's reading position to
hold the older-page control during a continuation and to place the panel after
a refresh; it writes no scroll position or ancestor style itself. User
interaction, replacement, detachment or obsolete completion cancels it.
The initiating recovery control remains mounted and focusable while its admitted
read is pending, independently of the cleared failure flag. It is busy and
unavailable for repeat activation; a repeated failure restores the current
recovery action. Success moves focus to a surviving read control only while the
initiating interaction still owns it. If a newer interaction cancels that move
while the old control remains focused, the control shows a neutral completed
label until focus leaves. Focus restoration uses `preventScroll`. Accepted pages,
cursor chains and read admission remain with the retained History owner. All
four browser History surfaces share the continuation/retry and late-response
checks.

## Review and attachment lifetime

The shared coordinator publishes the same subject-change classification to its
owner-reset callback and reducer. `record_updated` advances `reviewGeneration`
for a new version of the same live record while preserving
`attachmentGeneration`. Forms, confirmations, version-bound navigation, and
registered inspector elements use review/version identity. Completion continuity
uses attachment identity plus its operation and current interaction/authority
scope. Closing, retargeting, lifecycle replacement, and explicit reopening cannot
revive an older attachment. Ordinary retained authoring remains source-owned.

Consumers that combine an inspector subject with its lifecycle metadata receive
the coordinator snapshot as a unit. Timeline observation management must not
combine a freshly selected subject with an earlier snapshot's generations or
cause during a React layout transition.
