# testing/

[Source overview / parent](../README.md)

Reusable frontend fixtures, Vitest setup, and source/import policy and semantic readiness tests.

Runtime application code must not import this directory. Colocated tests remain
with the behavior they cover; these fixtures support reuse across owners.
Source accounting and policy checks consume machine-readable inputs, not READMEs.

## App and administrative fixtures

| File | Responsibility |
| --- | --- |
| [administrativeAuditTestSupport.ts](administrativeAuditTestSupport.ts) | Deployment audit actor, event, page, and response-envelope fixtures. |
| [appShellTestSupport.ts](appShellTestSupport.ts) | Shared app-shell test helpers and fixtures. |
| [incidentImportTestSupport.ts](incidentImportTestSupport.ts) | Incident import job identities, resources, envelopes, and captured-upload helpers. |
| [incidentMembershipAuditTestSupport.tsx](incidentMembershipAuditTestSupport.tsx) | Incident membership audit composition fixture for presentation and lifecycle tests. |
| [incidentMembershipManagementTestSupport.ts](incidentMembershipManagementTestSupport.ts) | Membership authorities, resources, pages, envelopes, and deferred-response helpers. |
| [incidentMetadataTestSupport.ts](incidentMetadataTestSupport.ts) | Incident metadata authorities, resources, envelopes, and deferred-response helpers. |
| [referencePackTestSupport.ts](referencePackTestSupport.ts) | Reference Pack actors, versions, catalog pages, and job fixtures. |
| [incidentMetadataSurfaceTestSupport.tsx](incidentMetadataSurfaceTestSupport.tsx) | Incident metadata presentation composition; tests supply fixture authority. |
| [incidentLifecycleSurfaceTestSupport.tsx](incidentLifecycleSurfaceTestSupport.tsx) | Incident lifecycle presentation composition; tests supply fixture authority. |
| [incidentMembershipManagementSurfaceTestSupport.tsx](incidentMembershipManagementSurfaceTestSupport.tsx) | Incident membership management presentation composition; tests supply fixture authority. |

## Feature workflow fixtures

| File | Responsibility |
| --- | --- |
| [decisionSupersessionTestSupport.ts](decisionSupersessionTestSupport.ts) | Decision supersession authority, row, review, request, and receipt fixtures. |
| [entityMergeTestSupport.ts](entityMergeTestSupport.ts) | Entity merge survivor/loser identities, authority, rows, reviews, and receipts. |
| [indicatorCreateTestSupport.ts](indicatorCreateTestSupport.ts) | Canonical Indicator creation contracts, values, responses, and composed fixtures. |
| [indicatorLifecycleTestSupport.ts](indicatorLifecycleTestSupport.ts) | Indicator lifecycle authorities, intervals, rows, and receipt fixtures. |
| [observationTestSupport.ts](observationTestSupport.ts) | Observation source/target identities, authority, receipts, and reader fixtures. |

## Workbook and Timeline fixtures

| File | Responsibility |
| --- | --- |
| [extensionAvailabilityTestSupport.ts](extensionAvailabilityTestSupport.ts) | Deterministic ready extension-availability controller fixture for workbook and feature tests. |
| [fetchMockTestSupport.ts](fetchMockTestSupport.ts) | Fetch mock helpers and decoded operation-failure fixtures for unit and integration-style frontend tests. |
| [taskWorkbookTestSupport.ts](taskWorkbookTestSupport.ts) | Task lifecycle authority, record, intent, and receipt fixtures. |
| [timelineCaptureActionTestSupport.ts](timelineCaptureActionTestSupport.ts) | Reviewed Timeline capture-action fixture construction. |
| [timelineMentionTestSupport.ts](timelineMentionTestSupport.ts) | Timeline mention review, receipt, workbook row, inspector, and entity-creation fixtures. |
| [timelineWorkbookRenderTestSupport.tsx](timelineWorkbookRenderTestSupport.tsx) | Shared Timeline render helpers used by component characterization tests. |
| [TimelineWorkbookRuntimeFixture.tsx](TimelineWorkbookRuntimeFixture.tsx) | Timeline runtime fixture using the production query controller and shared view-bar binding, with configurable shell, layout, entity and interaction inputs and the production recovery-focus owner. |
| [timelineWorkbookTestSupport.test.tsx](timelineWorkbookTestSupport.test.tsx) | Tests for Timeline workbook test-support helpers. |
| [timelineWorkbookTestSupport.ts](timelineWorkbookTestSupport.ts) | Timeline DOM interaction, socket and route-mock helpers; pure rows and envelopes live in workbookFixtureData. |
| [workbookAuthorizationTestSupport.ts](workbookAuthorizationTestSupport.ts) | Deterministic workbook authorization-recovery port fixture, and the owner authority port fake for owner tests. |
| [workbookFixtureData.ts](workbookFixtureData.ts) | Pure workbook/query/Timeline rows, metadata and response envelopes shared by Node and DOM tests. |
| [workbookHistoryTestSupport.ts](workbookHistoryTestSupport.ts) | Complete semantic History events and explicitly accepted presentation pages shared by tests; never a production fallback. |
| [workbookImportTestSupport.ts](workbookImportTestSupport.ts) | Workbook import scopes, mappings, units, approvals, previews, and session fixtures. |
| [workbookInspectorTestSupport.test.tsx](workbookInspectorTestSupport.test.tsx) | Tests for delayed entity-inspector readiness and safe subject diagnostics. |
| [workbookInspectorTestSupport.ts](workbookInspectorTestSupport.ts) | Entity-inspector readiness waits and diagnostics keyed by stable surface, record, and row-version identity. |
| [workbookPreferenceTestSupport.ts](workbookPreferenceTestSupport.ts) | Workbook preference authorities, sheet targets, and home/default resource fixtures. |
| [workbookSchemaTestSupport.ts](workbookSchemaTestSupport.ts) | Public discovery fixtures projected from typed contracts. |
| [workbookSavedViewTestSupport.ts](workbookSavedViewTestSupport.ts) | Saved-view authorities, resources, controllers, and React application bindings for tests. |

## Workbook lifecycle conformance probes

The lifecycle conformance test runs every `WorkbookFeatureLifecycle` member of
the composed runtime through one incident-authority scenario. Each member's
probe seeds retained work through the owner's public API and reads what the
owner exposes of it; a composed member without a probe fails the test.

| File | Responsibility |
| --- | --- |
| [lifecycleConformanceTestSupport.ts](lifecycleConformanceTestSupport.ts) | Probe, view and context types, and the coverage check that names composed members without a probe. |
| [lifecycleAuthoringProbeTestSupport.ts](lifecycleAuthoringProbeTestSupport.ts) | Probes for ordinary, Note, coordination, contextual and Assessment authoring and Note association attempts. |
| [lifecycleEvidenceProbeTestSupport.ts](lifecycleEvidenceProbeTestSupport.ts) | Probes for Evidence attachments, Timeline files, anchored Evidence and Party link creation. |
| [lifecycleIndicatorProbeTestSupport.ts](lifecycleIndicatorProbeTestSupport.ts) | Probes for Indicator creation, observation and lifecycle drafts. |
| [lifecycleRecordProbeTestSupport.ts](lifecycleRecordProbeTestSupport.ts) | Probes for explicit patches, entity merge, Decision supersession, record History and batches. |
| [lifecycleTimelineProbeTestSupport.ts](lifecycleTimelineProbeTestSupport.ts) | Probes for Timeline capture review, mention operations and bulk-tag authoring. |

Isolated query consumers use the required browsing provider through
`workbookQueryTestSupport` render helpers. `TimelineWorkbookRuntimeFixture`
mounts the production query controller beneath that provider and shares
`workbookQueryViewBarBinding` with the shell. Tests activate Filters through its
ordinary control; no fixture-specific query state or raw-draft overrides remain.
Selection fixtures admit real query results
before exercising membership-dependent commands; they do not synthesize a
missing-provider fallback.

## Setup and architecture policies

Timeline scalar fixtures exercise current control values on Enter/Tab, matching
the production Grid Adapter. Its test-support renderer must preserve that contract
even when DOM input and retained React state temporarily differ.

| File | Responsibility |
| --- | --- |
| [publicErrorCodeBranchPolicy.node.test.ts](publicErrorCodeBranchPolicy.node.test.ts) | Static public-error branch policy; code comparisons outside Network Flow and collaboration name only declared operation codes or client-local codes. |
| [sourceOwnershipPolicy.node.test.ts](sourceOwnershipPolicy.node.test.ts) | Exact non-Markdown frontend source-ownership parity and manifest-shape policy. |
| [testSetup.dom.ts](testSetup.dom.ts) | DOM-specific Vitest setup. |
| [testSetup.ts](testSetup.ts) | Common Vitest setup for frontend tests. |
| [transportBoundaryPolicy.node.test.ts](transportBoundaryPolicy.node.test.ts) | Static same-origin transport policy; raw fetch is limited to the shared transport and server-issued Evidence upload target. |

## Recovery composition

`WorkbookRecoveryFixture` places isolated owner content inside the reusable
production work-area frame without a query runtime. `WorkbookRecoveryProvidersFixture`
supplies only Recovery composition for a child that supplies its own frame;
Timeline and Network Flow use this variant. Network Flow tests inject the same
extension frame as the shell. There is no optional-frame or legacy overlay path.

Accessible role/name queries may assert content or actual focus. Readiness
helpers observe stable surface, record and version identity within configured
deadlines. Their behavioral tests cover delayed identity, persistent mismatch,
payload-free diagnostics and unchanged focus/actions; no matcher grammar or
selector-prefix inventory is required. Inspector versions match exactly; browser
post-mutation convergence retains its separately owned accepted-version floor.


Browser HTTP helpers preserve response envelopes for assertions, while failure
messages use the shared operation/status/registered-code diagnostic. Request and
response bodies, private URLs, authoring data and capabilities do not belong in
retained failure text. Unknown response codes are reported as unrecognized;
the authored error projection supplies the supported vocabulary.

Replay fixtures acquire the accepting patch observer before a disconnected front
interceptor. Configure the exact-record hold while that front still blocks
requests, then remove the front to admit replay. Release test-owned holds and
retire interceptors in reverse acquisition order.

Saved View activation completes with the existing ordinary creation target focused. When a scenario immediately edits a query chip, await that destination before starting the next gesture; unchanged row membership alone cannot establish that the activation finished. Recovery panel dismissal belongs to its current attachment: test Escape and reopening before explicit sheet navigation, then reveal retained drafts for the next real authoring action. Navigation does not remove the underlying recovery obligation.
