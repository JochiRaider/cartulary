# workbook/features/evidence/

[Parent](../README.md) · [Source overview](../../../README.md)

Evidence access and attachment workflows, including anchored Evidence creation
from Timeline, Host, Identity and Task Request inspectors.

Object-blob slot creation/upload, Evidence attachment, and source linking keep
their own operation identities. Shared message severity belongs to
[workbook Evidence presentation](../../evidence/README.md).

An anchored Evidence create is one write: the create request names the anchor
record, and the server creates the Evidence and attaches it to that anchor in
one change set. The draft shows the anchor by label and surface; `Clear` sends
an explicit null and creates unanchored Evidence. A receipt is accepted only
when its anchor members match the request. Refresh recovery sends reads only;
accepted writes and their receipts are never recreated.


## Files

| File | Responsibility |
| --- | --- |
| [evidenceFileOperation.ts](evidenceFileOperation.ts) | Single-file admission, captured upload/finalization attempts and full receipt contracts. |
| [EvidenceBlobVerification.ts](EvidenceBlobVerification.ts) | Retains verification admission, observes the Common Job, and preserves exact cancellation and recovery identity. |
| [EvidenceUploadSession.ts](EvidenceUploadSession.ts) | Retains the File and validated slot; confines the opaque session-bound target to one transfer. |
| [EvidenceFileFinalization.ts](EvidenceFileFinalization.ts) | Retains immutable finalization attempts and accepted receipts independently of presentation. |
| [WorkbookEvidenceAttachmentOwner.ts](WorkbookEvidenceAttachmentOwner.ts) | Existing-Evidence attachment, source review, exact recovery and read reconciliation. |
| [WorkbookTimelineFileOwner.ts](WorkbookTimelineFileOwner.ts) | Checks original-source availability before upload without submitting editors, then owns atomic file-backed Evidence creation and original Timeline association with separate receipts. |
| [timelineFileOperation.ts](timelineFileOperation.ts) | Timeline source identity, captured link receipts and the original draft promotion port. |
| [EvidenceAttachmentContext.ts](EvidenceAttachmentContext.ts) | Supplies both incident-retained file owners to grid and inspector presentations. |
| [EvidenceFileRecovery.tsx](EvidenceFileRecovery.tsx) | Compact local stage feedback and explicit review, resume, fresh upload, discard and refresh controls. |
| [EvidenceAccessActions.tsx](EvidenceAccessActions.tsx) | Evidence preview/download actions with access feedback and shared control styles. |
| [resolveSolePreviewableEvidence.ts](resolveSolePreviewableEvidence.ts) | One bounded sequential Space discovery, returning an exact sole item only after complete observations. |
| [useEvidenceHandleAccess.tsx](useEvidenceHandleAccess.tsx) | Shared bounded handle issuance, current-identity admission, preview/download effects, and focus-safe recovery. |
| [EvidenceAttachmentEntry.tsx](EvidenceAttachmentEntry.tsx) | Shared chooser captures its invoking callback until completion/cancellation, including presentation detachment. Named drop/paste regions delegate once to their source owner; external actions borrow editor focus. |
| [RelatedEvidenceReferenceControl.tsx](RelatedEvidenceReferenceControl.tsx) | Reference selection controls for anchored Evidence authoring, one per registered reference field. |
| [AnchoredEvidenceContext.ts](AnchoredEvidenceContext.ts) | React context exposing the anchored Evidence owner. |
| [AnchoredEvidenceForm.tsx](AnchoredEvidenceForm.tsx) | Anchor row with `Clear`, Evidence metadata authoring, review and the commit labelled by anchor presence; moves focus only on an explicit open. |
| [anchoredEvidenceModel.ts](anchoredEvidenceModel.ts) | Anchored draft, lifecycle-state choices, validation, the one create request and receipt anchor matching. |
| [anchoredEvidenceOperation.ts](anchoredEvidenceOperation.ts) | Reviews, immutable attempts, receipts, transport outcomes and retained entries. |
| [AnchoredEvidenceRecovery.tsx](AnchoredEvidenceRecovery.tsx) | Recovery items, retained draft and submission recovery for anchored Evidence work. |
| [useEvidenceWorkbookBindings.tsx](useEvidenceWorkbookBindings.tsx) | Evidence-owned access, preview, download, and semantic attachment binding for the contract surface. |
| [useAnchoredEvidenceAttachment.ts](useAnchoredEvidenceAttachment.ts) | Attaches inspector presentation to the retained anchored Evidence draft. |
| [WorkbookAnchoredEvidenceOwner.ts](WorkbookAnchoredEvidenceOwner.ts) | Owns the retained anchored Evidence draft, its one write, exact replay and read-only refresh; keeps presentation attachment through suspension and records which attachment `begin` or `resume` opened. |

| [evidenceWorkAttention.ts](evidenceWorkAttention.ts) | Narrow source-owned work/category/outcome attention contract. |
| [useEvidenceInspectorAttention.ts](useEvidenceInspectorAttention.ts) | Subscribes existing owners and admits current-record navigation without requests. |
| [AnchoredEvidenceInspectorWork.tsx](AnchoredEvidenceInspectorWork.tsx) | Original-command local retained form and submission outcomes using the existing owner. |
| [AnchoredEvidenceOutcome.tsx](AnchoredEvidenceOutcome.tsx) | Shared local/Recovery submission feedback, exact replay and read-only refresh commands. |

## Tests

| File | Responsibility |
| --- | --- |
| [EvidenceAttachmentEntry.test.tsx](EvidenceAttachmentEntry.test.tsx) | Chooser invocation lifetime, draft replacement, cancellation, native text paste, and external-action focus borrowing. |
| [evidenceFileRecovery.test.ts](evidenceFileRecovery.test.ts) | Stage uncertainty, complete receipts, source identity, retirement and current-authority recovery. |
| [anchoredEvidenceAuthoring.test.tsx](anchoredEvidenceAuthoring.test.tsx) | Tests anchor surfaces, the anchor row and `Clear`, commit labels, authoring minima, exact omission, and in-place restoration after suspension without moving focus. |
| [anchoredEvidenceRecovery.test.tsx](anchoredEvidenceRecovery.test.tsx) | Tests duplicate reservation, the one write, receipt anchor matching, exact replay and read-only refresh. |
| [resolveSolePreviewableEvidence.test.ts](resolveSolePreviewableEvidence.test.ts) | Tests exact Space discovery, deadline indeterminacy, fresh display issuance, and stale-result fences. |
| [useEvidenceWorkbookBindings.test.tsx](useEvidenceWorkbookBindings.test.tsx) | Tests bounded Preview/Download, explicit transient recovery, current identity, and stale-result fences. |

## Ordinary creation seam

| File | Responsibility |
| --- | --- |
| [evidenceOrdinaryCreate.ts](evidenceOrdinaryCreate.ts) | Ordinary metadata minimum signals, explicit timestamp intent and upload/lifecycle boundaries. |

File work survives permitted presentation detachment in the incident/account
runtime. Accepted bytes and Evidence custody remain independent. No reload or
persistent-storage recovery is promised. Long transfers are separate from short
coordinated record writes. The Timeline mutation owner resolves the original
draft key through ordinary creation or screenshot-only creation; this directory
does not own a second Timeline creation queue.

RelatedEvidenceReferenceControl uses bounded Workbook discovery for each
reference field the reference registry declares on Evidence: the collector and
source Parties and the owner member. Its parent retains labels only for currently
referenced identities. Candidate reads and retries never modify Party text,
create Evidence, replay creation, or run the separate linking operation.

The Timeline file snapshot projects unconditional work identity, stable outcome
identity and typed feedback classification without file bytes, upload targets or
captured requests. Uncertainty and stopped work are not completed; accepted
attachment plus complete refresh is completed and excluded from attention.
Admission notices have event identity even when their wording repeats. Timeline
owns compact disclosure and announcements; the shared recovery renderer keeps
its existing-Evidence consumers and commands unchanged.
