# workbook/adapters/

[Parent](../README.md) · [Source overview](../../README.md)

Private workbook protocol adapters, captured operation transport, response validation, and semantic outcome conversion.

Composition creates incident-bound adapters and injects semantic capabilities
into queries, startup, preferences, saved views, and mutation owners. Transport
status, routes, envelopes, and failures are converted here.

[WorkbookClipboardPastePort.ts](WorkbookClipboardPastePort.ts) is the private
paste admission capability that carries exact request vocabulary and a logical
delivery identity into the retained batch owner. The shared batch transport
captures bytes and validates complete source-specific receipts. General semantic
capabilities live in [ports](../ports/README.md).

## Feature mutation transport

| File | Responsibility |
| --- | --- |
| [createEvidenceFileTransport.ts](createEvidenceFileTransport.ts) | Captures and validates independent slot, byte transfer, attachment and atomic Evidence creation stages. |
| [createTimelineFileLinkTransport.ts](createTimelineFileLinkTransport.ts) | Captures original-source collection mutations and retains complete validated link receipts. |
| [createAssessmentAppendTransport.ts](createAssessmentAppendTransport.ts) | Executes captured Assessment append requests and validates correlated operation receipts. |
| [createContextualCreateTransport.ts](createContextualCreateTransport.ts) | Executes reviewed contextual Task/Decision creation through generated operations. |
| [createCoordinationCreateTransport.ts](createCoordinationCreateTransport.ts) | Executes captured coordination creation requests and validates semantic receipts. |
| [createIndicatorCreateTransport.node.test.ts](createIndicatorCreateTransport.node.test.ts) | Tests canonical creation request constraints, exact replay bytes, and complete receipt validation. |
| [createIndicatorCreateTransport.ts](createIndicatorCreateTransport.ts) | Executes captured canonical Indicator creation and validates correlated accepted receipts. |
| [createIndicatorLifecycleAdapter.node.test.ts](createIndicatorLifecycleAdapter.node.test.ts) | Tests complete lifecycle receipts, uncertain malformed success, and exact ordered-support replay. |
| [createIndicatorLifecycleAdapter.ts](createIndicatorLifecycleAdapter.ts) | Executes Indicator lifecycle requests and validates complete operation receipts. |
| [createOrdinaryCreateTransport.ts](createOrdinaryCreateTransport.ts) | Captures immutable ordinary create bytes, verifies discovery and sends the existing route. |
| [createOrdinaryCreateTransport.test.ts](createOrdinaryCreateTransport.test.ts) | Fourteen-schema discovery and complete/uncertain transport evidence. |
| [workbookCreateCapability.ts](workbookCreateCapability.ts) | Shared ordinary/contextual creation discovery comparison. |
| [createNoteCreateTransport.ts](createNoteCreateTransport.ts) | Executes captured Note creation requests and validates semantic receipts. |
| [createObservationTransport.node.test.ts](createObservationTransport.node.test.ts) | Tests exact Observation child requests, omission, replay, provenance, and receipt correlation. |
| [createObservationTransport.ts](createObservationTransport.ts) | Executes Observation capture/transition requests and validates complete correlated receipts. |
| [createPartyCreationTransport.ts](createPartyCreationTransport.ts) | Captures Party creation requests and executes them with typed receipts and outcomes. |
| [createTimelineRelatedEvidenceTransport.ts](createTimelineRelatedEvidenceTransport.ts) | Executes separately captured Evidence creation and Timeline linking operations. |
| [sendWorkbookRecordMutation.ts](sendWorkbookRecordMutation.ts) | Sends captured workbook record mutations and normalizes accepted rows and failures. |
| [workbookRecordPatchTransport.ts](workbookRecordPatchTransport.ts) | Captures exact record patches and normalizes validated mutation rows and outcomes. |

## Authoring and candidate reads

| File | Responsibility |
| --- | --- |
| [createAssessmentCandidateReader.ts](createAssessmentCandidateReader.ts) | Adapts authorized workbook queries to Assessment subject and support candidate pages. |
| [createDecisionCandidateReader.ts](createDecisionCandidateReader.ts) | Reads paged Decision replacement candidates with exact workbook context validation. |
| [createIndicatorLifecycleReader.ts](createIndicatorLifecycleReader.ts) | Reads and validates paged Indicator lifecycle resources and support candidates. |
| [createNoteCreateReader.ts](createNoteCreateReader.ts) | Adapts workbook authoring reads for Note source and reference discovery. |
| [createObservationReader.ts](createObservationReader.ts) | Reads Observation resources and candidates with validated paging. |
| [createPartyLinkReader.ts](createPartyLinkReader.ts) | Adapts workbook authoring queries to paged Party linking candidates. |
| [createWorkbookAuthoringReader.ts](createWorkbookAuthoringReader.ts) | Shared adapter for authorized workbook authoring discovery and record reads. |
| [readWorkbookAuthoringRecord.ts](readWorkbookAuthoringRecord.ts) | Reads and validates one authoring record within its workbook and source-owner context. |

## Workbook operation adapters

| File | Responsibility |
| --- | --- |
| [createWorkbookClipboardPasteAdapter.node.test.ts](createWorkbookClipboardPasteAdapter.node.test.ts) | Tests retained transport capture, exact replay, complete/malformed receipts, conflicts-only batches, no-op targets and repeated Entity reuse. |
| [createWorkbookClipboardPasteAdapter.ts](createWorkbookClipboardPasteAdapter.ts) | Admits captured Timeline and Entity paste plans into the retained batch owner; does not allocate IDs or own completion. |
| [createWorkbookDecisionSupersessionAdapter.node.test.ts](createWorkbookDecisionSupersessionAdapter.node.test.ts) | Tests complete supersession receipts, exact replay with current credentials, and candidate boundaries. |
| [createWorkbookDecisionSupersessionAdapter.ts](createWorkbookDecisionSupersessionAdapter.ts) | Executes captured Decision supersession requests through validated generated operations. |
| [createWorkbookEntityCandidateReader.ts](createWorkbookEntityCandidateReader.ts) | Reads paged, searchable entity-candidates pages for Timeline mention resolution and Entity merge, independent of the loaded grid. |
| [createWorkbookRecordReferenceReader.ts](createWorkbookRecordReferenceReader.ts) | Reads one page of both directions of the record-reference read and validates its paging. |
| [createWorkbookEntityMergeAdapter.test.ts](createWorkbookEntityMergeAdapter.test.ts) | Tests exact Entity merge replay, current CSRF, full receipts, and uncertain malformed outcomes. |
| [createWorkbookEntityMergeAdapter.ts](createWorkbookEntityMergeAdapter.ts) | Executes captured Entity merges and validates both participants' receipt identities and versions. |
| [createWorkbookIncidentAdapter.ts](createWorkbookIncidentAdapter.ts) | Loads validated incident identity and memberships with exact resource correlation. |
| [createWorkbookPendingMutationAdapter.node.test.ts](createWorkbookPendingMutationAdapter.node.test.ts) | Tests create/patch projection, identity correlation, accepted rows, and semantic failure outcomes. |
| [createWorkbookPendingMutationAdapter.ts](createWorkbookPendingMutationAdapter.ts) | Executes queued create/patch units with dispatch identity, response correlation, and view-contract normalization. |
| [createWorkbookPreferenceAdapter.test.ts](createWorkbookPreferenceAdapter.test.ts) | Tests all preference operations, explicit nullable bodies, CSRF, and resource correlation. |
| [createWorkbookPreferenceAdapter.ts](createWorkbookPreferenceAdapter.ts) | Loads and updates correlated current-user home and incident-default workbook preferences. |
| [createWorkbookRecordHistoryAdapter.test.ts](createWorkbookRecordHistoryAdapter.test.ts) | Tests retained History mutation bytes, full receipts, and uncertain transport or malformed outcomes. |
| [createWorkbookRecordHistoryAdapter.ts](createWorkbookRecordHistoryAdapter.ts) | Adapts record History reads and captured rollback/restore operations to semantic outcomes. |
| [createWorkbookSavedViewAdapter.test.ts](createWorkbookSavedViewAdapter.test.ts) | Tests paging progress, CRUD correlation, versions, immutability, and malformed responses. |
| [createWorkbookSavedViewAdapter.ts](createWorkbookSavedViewAdapter.ts) | Executes explicit saved-view paging and CRUD behind incident-bound semantic outcomes. |
| [createWorkbookStartupAdapter.ts](createWorkbookStartupAdapter.ts) | Loads validated Workbook startup state and correlated extension availability. |
| [createWorkbookStartupAndIncidentAdapters.node.test.ts](createWorkbookStartupAndIncidentAdapters.node.test.ts) | Tests startup, incident, membership, and preference operation boundaries. |
| [createWorkbookViewQueryAdapter.node.test.ts](createWorkbookViewQueryAdapter.node.test.ts) | Tests projected query requests, aborts, malformed responses, and cross-context rejection. |
| [createWorkbookViewQueryAdapter.ts](createWorkbookViewQueryAdapter.ts) | Executes one abortable Workbook query boundary with exact incident/schema correlation and contract-row normalization. |
| [WorkbookClipboardPastePort.ts](WorkbookClipboardPastePort.ts) | Exact private paste-plan admission with delivery identity and preceding-save readiness. |
| [workbookOperationExecutor.ts](workbookOperationExecutor.ts) | Executes the closed Workbook operation-ID set and converts validated success/error envelopes to semantic outcomes. |

## Contracts and result validation

| File | Responsibility |
| --- | --- |
| [entityIdentifierNormalization.ts](entityIdentifierNormalization.ts) | Adapts Entity identifier and alias normalization and normalized-value comparison. |
| [indicatorCreateProtocol.ts](indicatorCreateProtocol.ts) | Private generated contract facade for canonical Indicator creation. |
| [indicatorLifecycleProtocol.ts](indicatorLifecycleProtocol.ts) | Private generated lifecycle constraints, values, intervals, and receipt types. |
| [observationContracts.node.test.ts](observationContracts.node.test.ts) | Tests typed Observation source-span and transition contracts exclude caller-authored provenance. |
| [observationProtocol.ts](observationProtocol.ts) | Private generated contract facade for Observation operations and receipts. |
| [workbookAdapterResult.ts](workbookAdapterResult.ts) | Normalizes operation outcomes into shared semantic port results. |
| [workbookHistoryResponse.ts](workbookHistoryResponse.ts) | Private record History response types and paging adaptation. |
| [workbookOperationContract.ts](workbookOperationContract.ts) | Closed workbook operation IDs and typed executor request/response contracts. |
| [workbookOperationErrorPolicy.node.test.ts](workbookOperationErrorPolicy.node.test.ts) | Tests contract-failure and malformed-conflict rejection and exact conflict, authorization, and stale-target classification. |
| [workbookOperationErrorPolicy.ts](workbookOperationErrorPolicy.ts) | Classifies failures already decoded by the central operation client into semantic owner outcomes; it never re-parses error payloads. |
| [workbookProtocolTypes.ts](workbookProtocolTypes.ts) | Private type-only projection of the exact generated Workbook request vocabulary; prevents protocol imports from leaking into owner models, controllers, or runtime code. |

## Ordinary creation seam

| File | Responsibility |
| --- | --- |
| [workbookStringContracts.ts](workbookStringContracts.ts) | Packaged Core timezone registry membership for authoring. |

## Retained table and bulk transport

| File | Responsibility |
| --- | --- |
| [createWorkbookBatchTransport.ts](createWorkbookBatchTransport.ts) | Captures route, authority, transaction identity and serialized bytes; sends existing paste/bulk operations and validates full source-specific receipts. |

Historical Entity receipts may lack the empty conflicts member. Timeline no-op
record targets may be absent from rows; create coverage remains exact. Invalid
success data is uncertain. Accepted recovery delegates reads to the runtime.

createWorkbookReferenceMemberReader retains membership-route continuation and ordering independently of record query metadata. It validates scope and paging before exposing member candidates.

Clipboard plans capture explicit CSV/TSV format and `header_mode` with the exact
request text. Marked copies use `none`; external Timeline tables use exact
schema-header recognition (`auto`). Retained retries send the captured request
unchanged; acknowledgement recovery only reads. Server callers using omitted or
`auto` format now receive TSV semantics and must explicitly request CSV.

Authoring and Assessment candidate adapters validate response scope, opaque paging
and canonical query metadata. Scoped observation callbacks fence authority rechecks;
direct supported source-verification reads retain adapter authority rechecks.
Inventory reads return WorkbookPortResult. createContextualCreateReader's alias is
retired; its callers use createWorkbookAuthoringReader directly. Full-row source
verification remains supported by readWorkbookAuthoringRecord; browsing reduces
rows before retaining its accepted page or staged selections.
