# services/

[Source overview / parent](../README.md)

Browser transport, generated-contract adapters, bounded observation, and shared operation clients.

Transport handles credentials, CSRF, cancellation, decoding, and public errors.
App and feature controllers own workflow decisions. Extension discovery and
availability live in [extensions](../extensions/README.md).

## Files

| File | Responsibility |
| --- | --- |
| [asyncObservation.ts](asyncObservation.ts) | Abortable bounded reads, operation observation, and delays over an injectable clock. |
| [browserApi.ts](browserApi.ts) | Owner-neutral browser JSON, multipart, and generated-operation transport with path/query derivation, response validation, operation-declared public-error decoding, CSRF, and public-error extraction. |
| [clientTransactionId.ts](clientTransactionId.ts) | Secure prefixed client transaction ID generation using Web Crypto UUIDs or RFC 4122 v4 fallback formatting. |
| [commonJobContract.ts](commonJobContract.ts) | Shared common-job validation, terminal-state classification, and non-regression checks. `commonJobFailureText` is what a failed Job says of itself in every panel that shows one: its summary's own message, as far as any server text is shown, and whether sending the request again can help. |
| [httpTransport.ts](httpTransport.ts) | Same-origin JSON and multipart transport mechanics for credentials, CSRF, cancellation, parsing, optional runtime decoding, and sanitized contract failures. |
| [deckFontFiles.ts](deckFontFiles.ts) | Reads the report deck's vendored font files from the web build, each requested once for a reader's life, for the builder page's faces and its diagram frame's. |
| [evidenceImageCatalog.ts](evidenceImageCatalog.ts) | The incident's evidence as the report builder's screenshot picker lists it: Evidence view pages completed with preview metadata, checked page by page. |
| [evidencePreviewClient.ts](evidencePreviewClient.ts) | Evidence preview handles for one record and their redemption into the file's bytes, with Evidence's refusal reasons. |
| [incidentRecordCatalog.ts](incidentRecordCatalog.ts) | The incident's records as the report builder's Incident panel finds them: one workbook view per kind, searched with its text predicate and read back by ID with its record-ID predicate, with each copied field's text; refused pages are not shown. |
| [importClient.ts](importClient.ts) | Typed workbook Import transport with captured writes, validated reads, receipts, and failures. |
| [importContractAdapter.ts](importContractAdapter.ts) | Thin generated-protocol alias facade for Import and common-job operations and workflow resource types. |
| [importJobContract.ts](importJobContract.ts) | Validates workbook import jobs and extracts correlated session references from receipts. |
| [importTargetContractAdapter.ts](importTargetContractAdapter.ts) | Thin generated-protocol facade for Import target discovery and target-specific mapping contracts. |
| [networkFlowContractAdapter.ts](networkFlowContractAdapter.ts) | Thin post-decode Network Flow presentation type and decoder facade; contains no handwritten wire model. |
| [networkFlowIndicatorAdapter.ts](networkFlowIndicatorAdapter.ts) | Adapts Core Indicator target discovery and atomic-IP compatibility for Network Flow linking. |
| [publicErrorIdentity.ts](publicErrorIdentity.ts) | Validates structured public-error reason codes, including Evidence access reasons. |
| [referencePacks.ts](referencePacks.ts) | Reference Pack catalog, lifecycle, import, and job transport with captured command outcomes. |
| [reportCompositionClient.ts](reportCompositionClient.ts) | Typed Report Composition deck and export transport, with the export Job's common Job read and cancel; checks each deck document with the slide kit and reads export PDFs into memory. |
| [protectedRequest.ts](protectedRequest.ts) | Binds denial reporting and one obsolete read retry to the shell revision at dispatch. |
| [storedFileContent.ts](storedFileContent.ts) | Reads a stored release or export file into memory typed as its record says, bounding the wait for the server's answer and for each piece of the body rather than the whole read; holds the object URLs given to new tabs and revokes each once its tab has had time to load it. |
| [workbookEvidence.ts](workbookEvidence.ts) | Evidence upload/attach client helpers and evidence public-error mapping. |

## Tests

| File | Responsibility |
| --- | --- |
| [browserApi.test.ts](browserApi.test.ts) | Tests for browser API base/path helpers and operation-contract public-error decoding. |
| [clientTransactionId.node.test.ts](clientTransactionId.node.test.ts) | Tests that browser mutation IDs use secure entropy rather than clocks or insecure randomness, plus platform UUID use, secure-random fallback formatting, prefixes, and unavailable-crypto failure. |
| [deckFontFiles.node.test.ts](deckFontFiles.node.test.ts) | Tests that a deck font file is requested once and answered with the same bytes, and that a failed read stays the file's answer. |
| [evidenceImageCatalog.test.ts](evidenceImageCatalog.test.ts) | Tests view paging with metadata in order, empty pages, access refusals, and pages refused for another incident, repeated records, broken paging or mismatched metadata. |
| [evidencePreviewClient.test.ts](evidencePreviewClient.test.ts) | Tests handle issue and redemption, refusal reasons, foreign records and links, and network failures. |
| [incidentRecordCatalog.test.ts](incidentRecordCatalog.test.ts) | Tests text search per kind, unfiltered lists, reads by ID with the predicate's limit, and refused pages, sessions and incidents. |
| [importClient.test.ts](importClient.test.ts) | Tests exact workbook upload replay, acceptance/resource separation, and selection receipts. |
| [importTargetContractAdapter.node.test.ts](importTargetContractAdapter.node.test.ts) | Tests for strict Import target contract decoding and generated-protocol alignment. |
| [networkFlowContractAdapter.node.test.ts](networkFlowContractAdapter.node.test.ts) | Tests that a Network Flow route error is named only by its registered code and status. |
| [referencePacks.test.ts](referencePacks.test.ts) | Tests Reference Pack inline/asynchronous outcomes and exact selected-scope replay. |
| [reportCompositionClient.node.test.ts](reportCompositionClient.node.test.ts) | Tests deck, export and export Job routes, list paging, payload unwrapping, kit-refused documents as contract failures, and PDF content checks. |
| [storedFileContent.node.test.ts](storedFileContent.node.test.ts) | Tests typed reads, refused types and statuses, a slow file that arrives and a stalled one that fails, an unanswered request, stopping, and timed and closing revocation of tab URLs. |
| [workbookEvidence.test.ts](workbookEvidence.test.ts) | Tests for evidence client helpers and error mapping. |

[reportingClient.ts](reportingClient.ts) projects generated snapshot/release and
common-Job operations for the retained Reporting workflow, with exact built-in
template identity and ordinary authenticated/CSRF browser transport.
