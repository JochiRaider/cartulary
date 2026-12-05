# parties Module Refactoring Tracker and Handoff

## 1. Scope and Source Posture

**Planning complete.** This tracker was created at `docs/handoffs/parties-module-refactor-tracker.md`. The only authorized change was this handoff. All implementation slices in §7 await separate authorization.

**Remediation authorized (2026-12-04).** The user authorized end-to-end remediation with this tracker as the controlling plan, one workstream per slice, and a tracker update after each workstream. §13 holds the remediation plan, the gap register and the execution record. Where §13 differs from §§7–9, §13 governs. DDL remains unauthorized, and no remediation slice requires it. Specification text is drafted as proposed units in §13.4 and is not applied to the adopted Core.

**Remediation complete (2026-12-05).** RW-00 through RW-09 are done and validated (§13.5), and the changes are committed on `main` (RB-005). Two decisions remain open: adopting or declining the proposed specification units SP-1 and SP-2 (§13.4, T-011), and authorizing the Auth and platform follow-ups F-01–F-03 (T-012). No DDL, stored-data migration or wire change was made.

**Iteration 2 planned (2026-12-05).** §14 plans the next iteration: removing dead and legacy code and hardening the module for production. It is a plan only, and no code, test, catalog or specification text changed. Execution needs the user's authorization. LW-08 also needs DDL authorization (RB-006), and iteration 1 should be committed before LW-00 (RB-005).

**Current state (2026-12-05, 13:24 EST).** Iteration 1 and this tracker are committed on `main`, in the commit that adds this file, directly on top of `ff55ea47f` (the F-02 commit). Neither commit is pushed. `ff55ea47f` changes no Parties source or test file. Before the commit, `make generate` refreshed `tools/execution_topology_render_index.json` against `ff55ea47f`, and `make source-check CHECK=generated` passed (§10). LW-00 is the next step and needs the user's authorization.

**Boundary finding.** Workbook and Imports call the same Parties-owned code to create a coordination identity, reuse an active Party without enrichment, or reject competing claims. Core 02 assigns those decisions to Parties. The proposed changes address claim-field enumeration and replay metadata. The cross-owner delete guard needs additional evidence before any move.

| Item | Finding |
| --- | --- |
| Target | `/home/jochi/code/cartulary/internal/modules/parties`. Its final path component produces the lowercase kebab-case label `parties`. |
| Baseline | `main` at `483bf08beb2166ed99e8f72c696a63bfa51343cc`. There were 26 pre-existing changed paths, including application tests, harness mappings and backend boundary policy. The target was clean. |
| Permitted write | `docs/handoffs/parties-module-refactor-tracker.md` only. The path was absent at the start of both sessions. Future editors should reconcile concurrent changes and append handoff entries. |
| Implementation authority | Superseded for §13 by the 2026-12-04 remediation authorization; migrations remain unauthorized. As filed: **All production changes, tests, migrations, contract updates, regeneration and harness edits require a later authorized task.** No production refactor was performed. Non-goals include reassigning runtime owners, changing schemas, generating outputs or changing test routing in this task. |
| Authority inspected | Core 00 precedence and adoption, Core 01 Workbook and Party contracts, Core 02 §§8.2 and 19 and REQ-02-271, Core 03 §20 and inspector routing, Core 04 acceptance criteria including AC-277–280 and AC-561–563. The adopted Reporting NLSpec governs disclosure and the Testing Harness NLSpec governs execution. Core 05 applies only to claim-bearing publication. |
| Supporting sources | Repository and backend instructions, tooling instructions, test-operations skill and command recipes, the live domain vocabulary and the local planning framework. The framework was read first. Both attachments matched their local counterparts by SHA-256. |
| Implementation evidence | All 41 target files are identified below. Adjacent inspection covered Workbook handlers and assembly, Imports assembly, revision and recovery assembly, projection storage and query plans, reporting facts, incident portability, reference consumers, browser adapters and tests, the Party migration, contract inputs and generated projections, verification manifests, boundary policy and Make recipes. |
| Commands run | Read-only discovery using `rg`, `cat`, `sed`, `head`, `wc`, Python JSON inspection, Git status/diffs, `sha256sum`, and `make help ALL=1`. The staged and unstaged diff digests from the first planning session matched the start of filing. The final comparison is recorded below. No product verification, generation, or Markdown lint ran. |

Source precedence follows the adopted subsystem NLSpec within its named scope, then the applicable Core 00–04 primary owner. Core 05 governs only timed or fixture-sensitive publication. Domain vocabulary and implementation-support guides explain ownership and operations. Code, contracts and tests establish implementation state. The framework and prior handoffs provide planning context. Record `BLOCKED: owner contradiction` only if applicable primary owners remain irreconcilable. Relevant sections include the [local framework](../../docs/handoffs/cartulary_modular_refactor_planning_framework.md), [Core 01 Party surface](../../docs/spec/01_architecture_storage_and_view_contracts.md#L14025), [Core 02 active claims](../../docs/spec/02_domain_model_schema_and_history.md#L751), and [Core 02 Party model](../../docs/spec/02_domain_model_schema_and_history.md#L3774).

**Inspection index.** Section 2 lists each target file. These adjacent files locate the owners, implementations and assertions used in sections 3–8. The investigation followed Party call paths. Peer packages and their suites were inspected selectively. Product verification, database parity and generated drift have no run result in this handoff.

| Evidence | Files inspected |
| --- | --- |
| Authority and guidance | [00_document_set_status_and_precedence.md](../../docs/spec/00_document_set_status_and_precedence.md), [01_architecture_storage_and_view_contracts.md](../../docs/spec/01_architecture_storage_and_view_contracts.md), [02_domain_model_schema_and_history.md](../../docs/spec/02_domain_model_schema_and_history.md), [03_workbook_interaction_collaboration_and_workflows.md](../../docs/spec/03_workbook_interaction_collaboration_and_workflows.md), [04_security_deployment_and_conformance.md](../../docs/spec/04_security_deployment_and_conformance.md), [05_claim_publication_and_benchmark_reproducibility.md](../../docs/spec/05_claim_publication_and_benchmark_reproducibility.md), [domain.md](../../docs/domain.md), [reporting-subsystem-nlspec.md](../../docs/reporting-subsystem-nlspec.md), [testing-harness-nlspec.md](../../docs/testing-harness-nlspec.md) |
| Workbook and source composition | [routes.go](../../internal/modules/workbook/routes.go), [routes_mutation.go](../../internal/modules/workbook/routes_mutation.go), [routes_query.go](../../internal/modules/workbook/routes_query.go), [routes_locate.go](../../internal/modules/workbook/routes_locate.go), [routes_batch.go](../../internal/modules/workbook/routes_batch.go), [workbookassembly/catalog.go](../../internal/app/workbookassembly/catalog.go), [party_adapters.go](../../internal/app/workbookassembly/party_adapters.go), [party_capabilities.go](../../internal/app/workbookassembly/party_capabilities.go), [party_capabilities_test.go](../../internal/app/workbookassembly/party_capabilities_test.go), [owner_registry.go](../../internal/app/importassembly/owner_registry.go), [reference_targets.go](../../internal/app/tasksdecisionassembly/reference_targets.go) |
| Projection, revision, portability and reporting consumers | [build.go](../../internal/app/projectionassembly/build.go), [revisions.go](../../internal/app/revisionassembly/revisions.go), [incidentportabilityassembly/catalog.go](../../internal/app/incidentportabilityassembly/catalog.go), [state_catalog.go](../../internal/app/recoveryassembly/state_catalog.go), [storage/party.go](../../internal/modules/projections/internal/storage/party.go), [queryengine/party.go](../../internal/modules/projections/internal/queryengine/party.go), [appender_facade.go](../../internal/modules/revisions/appender_facade.go), [keep_saved.go](../../internal/modules/revisions/conflicts/keep_saved.go), [export_materializer.go](../../internal/modules/reporting/export_materializer.go) |
| Other behavior owners | [party_assignments.go](../../internal/modules/entities/hostidentity/party_assignments.go), [record_references.go](../../internal/modules/links/record_references.go), [party_assignments.go](../../internal/modules/links/facts/party_assignments.go), [api.go](../../internal/modules/savedviews/api.go), [routes.go](../../internal/modules/collaboration/routes.go), [record_changed.go](../../internal/modules/collaboration/protocol/record_changed.go), [workbooksupport/owners.go](../../internal/testutil/workbooksupport/owners.go), [intents.go](../../internal/testutil/collaborationsupport/intents.go) |
| Adjacent test evidence | [parties_integration_test.go](../../internal/modules/workbook/parties_integration_test.go), [surface_contracts_integration_test.go](../../internal/modules/workbook/surface_contracts_integration_test.go), [party_assignment_integration_test.go](../../internal/modules/entities/party_assignment_integration_test.go), [party_reference_concurrency_integration_test.go](../../internal/modules/evidence/party_reference_concurrency_integration_test.go), [rebuild_test.go](../../internal/modules/projections/internal/runtime/rebuild_test.go), [query_test.go](../../internal/modules/projections/internal/runtime/query_test.go), [source_owner_transition_test.go](../../internal/modules/revisions/source_owner_transition_test.go), [routes_party_portability_integration_test.go](../../internal/modules/incidentbundles/routes_party_portability_integration_test.go), [compatibility_contract_test.go](../../internal/modules/imports/ownerfacade/compatibility_contract_test.go), [source_projection_integration_test.go](../../internal/modules/reporting/source_projection_integration_test.go), [upgrade_admission_integration_test.go](../../internal/modules/collaboration/upgrade_admission_integration_test.go), [stream_intent_integration_test.go](../../internal/modules/collaboration/stream_intent_integration_test.go) |
| Browser and shared contracts | [createPartyCreationTransport.ts](../../apps/web/src/workbook/adapters/createPartyCreationTransport.ts), [createPartyLinkReader.ts](../../apps/web/src/workbook/adapters/createPartyLinkReader.ts), [WorkbookPartyLinkOperationOwner.ts](../../apps/web/src/workbook/features/parties/WorkbookPartyLinkOperationOwner.ts), [parties.authoring.spec.ts](../../apps/web/e2e/parties.authoring.spec.ts), [parties.recovery.spec.ts](../../apps/web/e2e/parties.recovery.spec.ts), [contracts.ts](../../packages/view-contracts/src/contracts.ts) |
| Authored schema and generated surfaces | [00009_parties.sql](../../db/migrations/00009_parties.sql), [field_registry.v1.json](../../contracts/parties/field_registry.v1.json), [normalization_corpus.v1.json](../../contracts/parties/normalization_corpus.v1.json), [safe_error_fixtures.v1.json](../../contracts/parties/safe_error_fixtures.v1.json), [parties.row.v1.schema.json](../../contracts/incident-bundles/parties.row.v1.schema.json), [cartulary.view.parties.v1.json](../../contracts/view-schemas/cartulary.view.parties.v1.json), [module.workbook/openapi.json](../../contracts/openapi-source/owners/module.workbook/openapi.json), [module.revisions/openapi.json](../../contracts/openapi-source/owners/module.revisions/openapi.json), [platform.viewschema/openapi.json](../../contracts/openapi-source/owners/platform.viewschema/openapi.json), [index.schema.json](../../contracts/ws/index.schema.json), [party_policy.go](../../tools/contractgen/party_policy.go), [registry_gen.go](../../internal/gen/partypolicy/registry_gen.go), [artifacts_gen.go](../../internal/gen/contractparties/artifacts_gen.go) |
| Verification and boundary rules | [module.parties.json](../../contracts/verification/owners/module.parties.json), [module.parties.json](../../tools/test_families/module.parties.json), [module.projections.json](../../tools/test_families/module.projections.json), [module.workbook.json](../../tools/test_families/module.workbook.json), [module.records.json](../../tools/test_families/module.records.json), [backend_module_boundaries.json](../../tools/backend_module_boundaries.json), [generated_artifact_policy.json](../../tools/generated_artifact_policy.json), [execution_topology_manifest.json](../../tools/execution_topology_manifest.json), [task_surface_owner.json](../../tools/task_surface_owner.json), [task_surface.generated.mk](../../tools/task_surface.generated.mk) |

The staged and unstaged Git binary diff SHA-256 values at the start of filing were `c24aab1e57026f92c512a8d47024111c0db425c3d30c43a0a30e7a36a4597abf` and `6f4430ebcc81548b214fd70bd03dfbac2eb505cbcb1621c8c83c6c70a54a0569`, respectively. The existing auth tracker also changed during filing (20:39 EST). The subsequent unstaged diff digest was `325f4699a5a93667f966907bada018b84c457f7fc4c1c82caed03b072938346d`. The staged digest and the 26 pre-existing status entries were stable at that observation. This session wrote only the Parties tracker. The intent of the other edits was outside this review. There were no pre-existing untracked files. The SHA-256 of the path-sorted `sha256sum` listing of all target files was `2ae57432bbf2121811a97e15692dbeb22a8632184ebba51652b81c3bc8a7204c`.

## 2. Current-State Repository Inventory

Paths are relative to [the target directory](../../internal/modules/parties). There are **28 production files and 13 test files across 10 Go packages**. In the contract column, “registry” means `cartulary.parties.field_registry.v1`, “view” means `cartulary.view.parties.v1`, and “snapshot” means `cartulary.revisions.snapshot.party.v2`. Risk measures the consequence of changing the file.

| Path | Current responsibility | Exported/public symbols or package surface | Inbound callers | Outbound dependencies | Tests touching it | Generated artifacts or contracts touched | Suspected target owner module | Risk level | Notes |
| --- | --- | --- | --- | --- | --- | --- | --- | --- | --- |
| [active_key_claims.go](../../internal/modules/parties/active_key_claims.go) | Expose safe source conflicts | `PartyMatchConflictError`, two reason constants | Workbook adapter, import contribution | Private source errors | `parties_test.go`, active-claim integration | Safe-error fixtures | Parties | High | Public detail contains field keys and a reason. |
| [conflict_snapshot.go](../../internal/modules/parties/conflict_snapshot.go) | Map retained Party fields into conflict cells | Private projector factory | `NewMutationContribution` | Revisions conflict projector | Mutation composition and revision-window tests, indirect | Snapshot, eight field mappings | Parties | High | Snapshot version matters when changing mappings. |
| [create_shared.go](../../internal/modules/parties/create_shared.go) | Apply create defaults and perform transactional create or reuse | Private `admitCreateValues`, `createOrReusePartyTx` | Workbook and Imports paths | Policy, source, Records insert | `create_shared_test.go`, `parties_test.go` | Registry, Records envelope | Parties | High | Existing shared seam. |
| [history_projection.go](../../internal/modules/parties/history_projection.go) | Project Party history units | Private `projectRecordHistory` | Revision contribution | Revisions history contract | Revision history consumers, indirect | Party history field names | Parties | Medium | Historical representation has its own compatibility requirements. |
| [import_create.go](../../internal/modules/parties/import_create.go) | Adapt admitted import fields and finalize one source row | `NewImportContribution`, `ImportDependencies`, `ImportRecordEnvelopeCapability` | `importassembly` owner registry | Imports owner facade, Records, projection rows, Revisions, Collaboration | Shared-create and composition tests | `module.parties@1`, import result and safe-error shape | Parties, with Imports coordinating | High | Uses the caller’s transaction, change set and sequence number. |
| [mutation_admission.go](../../internal/modules/parties/mutation_admission.go) | Strictly decode create, patch and resolution requests and calculate replay hashes | `AdmitCreateJSON`, `AdmitPatchJSON`, `AdmitConflictResolveJSON`, admission DTOs and errors | Workbook assembly | Strict JSON, canonical JSON, policy, generated registry | Admission and hash tests | Registry, mutation-request hash v1 | Parties | High | Hashes are observable through replay of existing receipts. |
| [mutation_capabilities.go](../../internal/modules/parties/mutation_capabilities.go) | Define required operations and typed stored results | `MutationDependencies`, capability interfaces, stored-result constructors, `ViewSchemaID` | Workbook assembly, facade, test composition | Records, Revisions, projection and publication contracts | Composition and adapter tests | View, receipt operation kinds | Parties | High | Required and typed-nil dependencies are tested. |
| [provider_contributions.go](../../internal/modules/parties/provider_contributions.go) | Expose source-provider factories | Projection, Reporting, Incident Bundle and subtype contributions | Projection assembly, Reporting materializer, portability assembly | Private providers and consumer contracts | Projection, reporting and portability tests | Provider identities and descriptors | Parties | Medium | Existing entry points hide private providers. |
| [publication.go](../../internal/modules/parties/publication.go) | Build revision facts and append record-change intent in the source transaction | Private Party publication functions | Workbook create/patch and import finalization | Revisions, Collaboration protocol/appender | Store and stream evidence, partly indirect | `record_changed`, affected views, field keys | Parties and Collaboration | High | Carries mutation ordinal and selects patch or invalidation. |
| [recovery_state.go](../../internal/modules/parties/recovery_state.go) | Classify authoritative and rebuildable tables | `RecoveryStateContribution` | Recovery assembly | Platform recovery-state contract | Active-claims recovery test | `parties.restore_active_key_claims.v1` | Parties contribution, Recovery coordination | High | `parties` is authoritative. `party_active_key_claims` is rebuildable. |
| [revision_provider_contribution.go](../../internal/modules/parties/revision_provider_contribution.go) | Register Party history, snapshots, rollback and delete/restore | `NewRevisionContribution` | Revision assembly | Revisions and private providers | Composition, rollback and transition tests | Snapshot, `parties.parties` view route | Parties contribution, Revisions coordination | High | One registration binds the source behaviors together. |
| [workbook_conflict.go](../../internal/modules/parties/workbook_conflict.go) | Resolve admitted conflicts and load the locked target | `ConflictCommand`, `MutationFacade.ResolveConflict` | Workbook conflict adapter | Records, incident state, view schema, Revisions keep-saved | Revision-window, composition and Workbook conflict evidence | Token, row, receipt, optional change set | Parties | High | Keep-saved and value-changing resolutions have different effects. |
| [workbook_facade.go](../../internal/modules/parties/workbook_facade.go) | Coordinate create, reuse, patch, replay and conflict production | `MutationFacade`, constructor, commands, result, outcomes and typed conflict errors | Workbook assembly and test composition | Source, transaction runner, Records, Revisions, projections, Collaboration | Party store, claims, admission, hash and composition tests | Row envelopes, snapshot, change set, receipt and event | Parties | High | Transaction and replay ordering are observable. |
| [references/labels.go](../../internal/modules/parties/references/labels.go) | Load bounded labels for live Parties in one incident | `LoadLabels` | Entities host/identity assignment reader | Parties and Records SQL | Entity assignment integration, indirect | Reference display text | Parties | Medium | Preserves the `Untitled party` fallback. |
| [references/locking.go](../../internal/modules/parties/references/locking.go) | Lock typed Party presence in a borrowed transaction | `SourceLocker.LockSourceTx` | Task/Decision reference-target assembly | Party source SQL, pgx | Task/reference and contention evidence | Active same-incident target | Parties | High | Caller admits and locks the envelope first. |
| [workbookprojection/contribution.go](../../internal/modules/parties/workbookprojection/contribution.go) | Define source inputs, read/refresh ports and provider intent | `Rows`, `SourceReader`, `ProjectionInput`, `Contribution`, `Descriptor`, `SurfaceIntent`, `Ports` | Projection runtime and assembly, Workbook, Imports | Provider contract and view-schema registry | Local contribution tests and projection rebuild tests | View, provider `party`, `party_grid_projection` descriptor | Parties contribution | High | Declares the projection table. Its SQL writer lives in Projections. |
| [internal/policy/value.go](../../internal/modules/parties/internal/policy/value.go) | Normalize a field into stored, equality, claim and hash representations | Internal `Value`, `Admit`, `AdmitStored`, `IsStoredExact`, registry accessors | Admission, source and retained-state providers | Generated Party and string contracts | Normalization corpus, hash, shared-create and rollback tests | Registry and normalization corpus | Parties | High | Admission and database normalization need parity evidence. |
| [internal/source/active_keys.go](../../internal/modules/parties/internal/source/active_keys.go) | Lock, match, validate, release and refresh claims | Internal claim operations and `MatchConflictError` | Create, patch, restore and rollback | Policy, claim SQL and advisory locks | Claims, store and portability integration | Claim tuple, constraint names and error reasons | Parties | High | Lock ordering and public error-field ordering are separate contracts. |
| [internal/source/mutations.go](../../internal/modules/parties/internal/source/mutations.go) | Insert, lock, compare and patch source rows | Internal `InsertPartyTx`, `LoadPartyValuesForUpdateTx`, `ApplyPatchTx` | Shared create, patch, restore and rollback | Policy, source SQL and claim helpers | Store, claims and rollback tests | Party fields and active claims | Parties | High | Compares equality values before issuing a fixed-column update. |
| [internal/providers/deleterestore/provider.go](../../internal/modules/parties/internal/providers/deleterestore/provider.go) | Snapshot Party state, block referenced deletes and preflight restores | Internal `Source` implementing `DeleteRestoreSource` | Revision contribution | Party source, Evidence, Task Requests, active Links, Records | Workbook delete guards, Evidence contention, Revisions transitions | `active_incoming_party_reference`, claim-conflict details | Parties guard, contributing source owners | High | One SQL statement observes multiple owners after envelope protection. |
| [internal/providers/deleterestore/snapshot.go](../../internal/modules/parties/internal/providers/deleterestore/snapshot.go) | Validate exact retained source shape and canonical scalar values | Internal `ValidateSnapshotSource` | Revision contribution | Revisions shape validation, Party policy | `create_shared_test.go` historical-state cases | Snapshot | Parties | High | Must reject invalid retained values without rewriting them. |
| [internal/providers/incidentbundle/portability.go](../../internal/modules/parties/internal/providers/incidentbundle/portability.go) | Export, prepare, apply and validate Party bundle rows | Private prepared stream, codec and callbacks | Bundle source port | Portability primitives, Party policy and transaction SQL | Local portability tests and bundle route tests | `data/parties.ndjson`, Party row v1, bundle v8 | Parties | High | Preserve validation precedence, exact state and failure atomicity. |
| [internal/providers/incidentbundle/source_port.go](../../internal/modules/parties/internal/providers/incidentbundle/source_port.go) | Bind paths, versions, dependencies and invariants | Internal `NewContribution` | Root contribution | Incident Bundles source port | Local portability and public bundle tests | Family `parties`, dependency `timeline`, five invariant IDs | Parties | High | Timeline is a bundle ordering dependency. |
| [internal/providers/incidentbundle/subtype_presence.go](../../internal/modules/parties/internal/providers/incidentbundle/subtype_presence.go) | Enumerate typed Party bindings for portability | Internal `SubtypeContribution` | Portability assembly through root | Records subtype contract, Party SQL | Bundle integration, indirect | `party` subtype and stable record order | Parties | Medium | Shares typed presence facts with Records. |
| [internal/providers/projection/contribution.go](../../internal/modules/parties/internal/providers/projection/contribution.go) | Construct the projection contribution with its source | Internal `NewContribution` | Root projection factory | Local source, public projection contract | Contribution and assembly coverage | Provider `party` | Parties | Low | Small construction seam. |
| [internal/providers/projection/source.go](../../internal/modules/parties/internal/providers/projection/source.go) | Read active source inputs singly or by incident page | Internal `Source`, single and list methods | Projections via `SourceReader` | Party and Records SQL | Projection runtime rebuild test | Source DTO, cursor and envelope clock | Parties | High | Stable record-ID order, lookahead, limits 1–1000. |
| [internal/providers/reporting/provider.go](../../internal/modules/parties/internal/providers/reporting/provider.go) | Contribute active Party fields and disclosure facts | Internal `Provider.CollectFactsTx` | Reporting materializer through root | Reporting provider contract, source SQL | Reporting source-projection integration | `party:` partition, directory eligibility | Parties contribution, Reporting policy | High | Uses the caller’s snapshot. Directory eligibility is false. |
| [internal/providers/rollback/provider.go](../../internal/modules/parties/internal/providers/rollback/provider.go) | Validate retained fields, restore source and manage claim transfer | Internal `Provider`, row rollback and claim-restore methods | Revisions via root contribution | Policy, source, Revisions rollback contract | Local rollback tests and revision consumers | Retained values and closed rollback failures | Parties | High | Omitted fields and present-null fields have distinct meanings. |
| [active_key_claims_integration_test.go](../../internal/modules/parties/active_key_claims_integration_test.go) | Exercise claims, concurrent create, safe conflicts and recovery | Two Go integration tests | Parties claims row | Application server, PostgreSQL, migrations | This file | HTTP, database privileges and claim inventory | Parties test evidence | High | Database-backed. |
| [clock_cutover_integration_test.go](../../internal/modules/parties/clock_cutover_integration_test.go) | Verify absence of duplicate Party timestamps | `TestPartyBaselineUsesEnvelopeClocks_Integration` | Parties claims row | Migration database | This file | Records envelope clock ownership | Parties test evidence | Medium | Checks schema state directly. |
| [create_shared_test.go](../../internal/modules/parties/create_shared_test.go) | Check Workbook/Imports defaults, scalar admission and retained values | Two Go unit tests | Parties shared-create row | Policy, Imports, revision contribution | This file | Eight writable fields, snapshot | Parties test evidence | Medium | Distinguishes omission, null and invalid values. |
| [mutation_admission_test.go](../../internal/modules/parties/mutation_admission_test.go) | Exercise public admission identity, field limits, clears and malformed input | Three Go unit tests | Parties admission row | Public admission functions | This file | Mutation bodies and safe errors | Parties test evidence | High | Includes unknown and duplicate members. |
| [mutation_composition_test.go](../../internal/modules/parties/mutation_composition_test.go) | Check constructor requirements, shared facade and row-version typing | Four Go unit tests | Parties composition and row-version rows | Capability doubles and contribution constructors | This file | Composition and exact `int64` row versions | Parties test evidence | Medium | Does not establish transactional behavior. |
| [mutation_hash_test.go](../../internal/modules/parties/mutation_hash_test.go) | Lock hash vectors, equivalence and rejected patch shape | Three Go unit tests | Two Parties hash rows | Admission and canonical hashing | This file | Mutation-request hash v1 | Parties test evidence | High | Retains fixed digests for create, patch and resolution. |
| [parties_test.go](../../internal/modules/parties/parties_test.go) | Exercise exact-match reuse, replay, no-op, restore conflicts and raw text | `TestPartyExactMatchReuseAndRawTextPreservation_Unit` | Parties store row | PostgreSQL store, test composition, Evidence, Revisions | This file | Source, claims, row, history and receipts | Parties test evidence | High | Despite the `_Unit` suffix, the harness classifies it as integration. |
| [party_refs_test.go](../../internal/modules/parties/party_refs_test.go) | Check active same-incident targets and rejected writes | `TestPartyReferenceTargetsRequireSameIncidentActiveParties_Integration` | Parties references row | Workbook support, Evidence and Tasks | This file | Foreign, deleted, wrong-type and deployment-user targets | Cross-owner test evidence | High | Checks that rejected writes preserve field and version. |
| [revision_window_classification_test.go](../../internal/modules/parties/revision_window_classification_test.go) | Distinguish unavailable history from operational errors | `TestPartyRevisionWindowClassification_Unit` | Parties revision-window row | Typed Revisions window error | This file | Row-version conflict versus internal failure | Parties test evidence | High | Prevents infrastructure errors becoming client conflicts. |
| [workbookprojection/contribution_test.go](../../internal/modules/parties/workbookprojection/contribution_test.go) | Check construction, descriptor, schema lookup and defensive copies | Four Go unit tests | Parties and Projections rows | Source stub, public projection contract | This file | View, provider descriptor and intent | Parties/Projections test evidence | Medium | Unknown-view coverage is routed under Projections. |
| [internal/policy/value_test.go](../../internal/modules/parties/internal/policy/value_test.go) | Compare all four representations with the canonical corpus | `TestNormalizationCorpus` | Parties normalization row | Generated `contractparties` artifact | This file | Normalization corpus v1 | Parties test evidence | High | Exercises Go policy. Database parity needs separate evidence. |
| [internal/providers/incidentbundle/portability_test.go](../../internal/modules/parties/internal/providers/incidentbundle/portability_test.go) | Check strict preparation, exact state, collisions and rollback | One unit and two integration tests | Parties portability rows | Source port, portability fixtures, PostgreSQL | This file | Bundle row, ordered invariants and claims | Parties test evidence | High | Public error closure also has an Incident Bundles route test. |
| [internal/providers/rollback/provider_test.go](../../internal/modules/parties/internal/providers/rollback/provider_test.go) | Check source presence, required values and generated policy | Three Go unit tests | Two Parties rollback rows | Private rollback provider | This file | Retained Party source | Parties test evidence | High | Covers malformed and nullable retained fields. |

## 3. Module Boundary Diagnosis

| Responsibility found | Current location | Correct owner candidate | Keep / move / split / defer | Evidence | Notes |
| --- | --- | --- | --- | --- | --- |
| Incident-scoped coordination identity and exact-match decisions | Party policy, private source and shared create | Parties | Keep | Core 02 REQ-02-224, 230, 271. Workbook and Imports call the same transactional create body. | This is the durable module boundary. |
| Orchestrate a Party mutation | Root mutation facade and publication helper | Parties, using injected peer capabilities | Keep | Create and patch coordinate source, revision, projection, event and receipt writes. | A mutation coordinator with substantial behavior. |
| Generic projection, event delivery, import lifecycle and revision coordination | Peer modules and application assembly | Projections, Collaboration, Imports and Revisions | Keep | Public contribution constructors, descriptor storage owner and caller-owned import transaction | Preserve the distinction between contributing facts and coordinating a subsystem. |
| Detect active incoming references before Party deletion | Private delete/restore provider | Parties owns the refusal. Evidence, Tasks and Links own the contributing facts. | Defer | Existing SQL reads all three families. Backend policy explicitly permits the Tasks read. | Any split must preserve the protected read and concurrency semantics. |
| Read revision metadata for Party replay | Workbook application assembly | Revisions for history facts, Workbook assembly for receipt translation | Split candidate | The assembly query joins four revision-history relations. Its adapter test substitutes a metadata loader. | Candidate for a later, separately characterized slice. |
| Inspector state, save/recovery state, candidate paging, selectors and grid interaction | Browser Workbook features, adapters and package contracts | Web Workbook and existing shared packages | Keep | Browser recovery tests and creation transport use generated protocol, view and selector contracts. | No target-owned frontend, saved-view lifecycle, grid-vendor integration, or test-util runtime was found. |

## 4. Public Contract and Behavior Freeze Map

| Contract | Current owner | Evidence | Existing tests | Required characterization tests | Refactor risk | Notes |
| --- | --- | --- | --- | --- | --- | --- |
| `POST /api/v1/incidents/{incident_id}/views/{view_schema_id}/rows` | Workbook route, Parties semantics | OpenAPI owner fragment, `routes_mutation.go`, Party adapter | Store, claims, Workbook surface, browser recovery | For replay-reader movement, exercise first create, fresh reuse and exact replay with the real reader. | High | New create returns 201. Fresh reuse and exact replay return 200. Preserve `data.view_schema_id`, `data.row` and `data.change_set_id`. Reuse keeps the existing row and records a reuse mutation. |
| `PATCH /api/v1/records/{record_id}` and `POST /api/v1/records/{record_id}/conflicts/{conflict_token}/resolve` | Workbook, Parties, Revisions conflicts | Admission, facade, conflict adapter | Admission, hash, revision-window, Workbook surface tests | Mixed effective change plus email-case-only change. For replay movement, include resolved patch and keep-saved. | High | Preserve request hashes, error classes, token scope, version selection and absent change set on keep-saved. |
| `POST /api/v1/incidents/{incident_id}/views/{view_schema_id}/query` and `/locate` on the same view prefix. `GET /api/v1/view-schemas` and `GET /api/v1/view-schemas/{view_schema_id}`. Saved-view query and layout configuration. | Workbook, Projections, platform view schema, Saved Views | Workbook OpenAPI, Party view JSON, Party query plan, saved-view API | Surface matrix, projection paging, browser picker | Preserve current tests for structural claim work. Add a test only if the row shape or projection seam moves. | High | System view, two minimum create fields, default sort by display name then record ID. |
| Claims, persistence and recovery | Parties and Records, with Recovery rebuilding claims | Go policy, source helpers, migration `00009`, recovery contribution | Normalization corpus, active claims, concurrency and recovery | Compare Go and SQL normalization on the same inputs, including non-ASCII email case and internal format controls. | High | Preserve one active same-incident owner, safe conflict details, sorted locks and atomic refusal. |
| Reference writes, entity assignments and delete refusal | Evidence, Tasks, Entities, Links, Parties and Revisions | Source locker, label reader and delete guard | Party references, Workbook integration, Evidence contention, entity assignment integration | Before moving the guard, map both lock orders and each direct or collection reference family. | High | Text and ID remain independent. The inspector references read has different membership from the destructive guard. |
| Authorization and visibility | Central HTTP admission, Workbook and incident-role owner, then Party transaction | Workbook mutation/query handlers and Party transaction checks | Workbook integration, cross-incident reference tests, Collaboration upgrade tests | Before moving an admission boundary, verify role denial, concealed target, closed incident and replay ordering at the route. | High | Query requires membership. Mutation handlers require editor, reviewer or admin incident role. Exact replay follows route admission and precedes fresh source-state checks. |
| Change sets and live revisions. `DELETE /api/v1/records/{record_id}`, `POST` to `/restore` or `/rollback`, and `GET` on `/history` under the same record prefix. | Revisions with Party providers | Revision contribution, snapshot validator and rollback provider | Rollback, store, Workbook delete guards and source transition tests | Verify replay metadata for create/patch versus reuse, including a reuse without a live revision. | High | Preserve snapshot v2, original versions, change-set sequence and omitted/null distinctions. |
| `GET /ws/v1/incidents/{incident_id}` and `record_changed` | Collaboration, with Party source intent | Collaboration routes and protocol, Party publication helper | Upgrade and stream-intent tests provide shared evidence | Before changing publication, assert actual Party event counts for create, patch, reuse, replay and refusal. | High | Keep incident authorization, affected view, sorted field keys, patch/invalidation and import ordinal. |
| Imports, incident bundles and reporting | Respective coordinators, with Party source contributions | Import assembly, bundle source port, Reporting provider | Import safe-error, bundle preparation/apply/public refusal, Reporting source-projection tests | Preserve existing evidence unless a provider changes. | High | Import reuse, bundle v8 exact-state restoration and reporting disclosure have different semantics. |
| Test-util row, query and mutation paths | Workbook application assembly and test support | `workbooksupport.NewPartyOwner` injects the revision catalog, projection rows and collaboration appender. Browser specs query rows through Workbook HTTP. | Store, Party reference integration, browser authoring and recovery | Preserve ordinary route tests for transport status and authorization. Use direct facade tests for source outcomes. | Medium | Direct facade calls bypass HTTP role admission. Test fixtures and their publication catalog are harness inputs. |
| Browser save state, inspector, selectors and grid | Web Workbook, UI/view contracts and grid adapter | Party creation transport, link operation owner, authoring and recovery specs | Browser authoring and seven recovery scenarios | Preserve on backend-only work. Select recovery scenarios when receipt or link behavior changes. | Medium | Lost responses, source changes during create and refresh failure are separate outcomes. |
| Generated surfaces and harness accounting | Contract authors, generators and Testing Harness | Authored Party registry, view schema, OpenAPI fragments, WS schema, generated policy, verification owner and family rows | Hash vectors, corpus, projection contract tests, routed owner rows | Check drift only when authored inputs change. Check row membership if tests move. | Medium | `module.parties` has 20 rows. Other owners carry additional Party evidence. |

The Workbook assembly registers Party create, patch and conflict providers. Its clipboard catalog contains Timeline, Hosts and Identities, and its bulk catalog contains Timeline. The corresponding handlers return `invalid_mutation_payload` with `view_schema_id` / `unsupported_view_schema` for an unregistered surface after route admission. Keep this dispatch separate from the Parties row supported by the Imports owner registry.

## 5. Coupling and Boundary Findings

| Finding | Evidence | Risk | Classification | Proposed owner | Required planning action |
| --- | --- | --- | --- | --- | --- |
| Go and database claim normalization use different operations | Go uses `strings.ToLower` and rejects Unicode `Cf`. SQL uses `lower(... COLLATE "C")` and explicitly checks C0/C1 ranges. Inspected concurrency cases use ASCII email. | A claim lookup, database constraint or recovery rebuild may disagree. Runtime parity is unverified. | `must_fix` | Parties with Database Migrations and Recovery | Establish parity before changing normalization. A confirmed divergence requires a separate correction and existing-state impact review. |
| Claim roles are independently enumerated in source helpers | `activeKeyTuples` and `fieldKeysForClaims` name the two fields already described by the generated registry’s `ClaimRole`. | Drift in locking, lookup or safe conflict-field reporting | `should_fix` | Parties private source | Plan one internal consolidation against the existing registry. Preserve both ordering rules and the closed error shape. |
| Effective-field detection occurs at two different levels | Source mutation compares admitted equality values. The facade derives changed keys by comparing projected cells. | A mixed patch can affect history, conflict facts and events differently from a single-field no-op. | `defer` | Parties, with Revisions and Collaboration as consumers | Characterize stored spelling, row version, changed keys and event facts before changing either comparison. |
| Workbook assembly reads revision storage directly | `postgresPartyReplayMetadata.Load` joins change sets, mutations, revisions and conflict facts. | Storage changes can silently affect replay after an otherwise successful mutation. | `should_fix` | Revisions for the read, Workbook assembly for translation | Characterize the real query before extracting it. Keep the Revisions appender write-only. |
| Party deletion reads peer source tables | One `EXISTS` covers Evidence, Task Requests and selected active record links. | A replacement could change visibility, field membership or lock timing. | `defer` | Parties and contributing source owners | Retain the existing query pending transaction-equivalence evidence. |
| Platform primitives and source-provider adapters have bounded uses | Strict JSON and canonical JSON in admission, pgx in transactional source, typed projection inputs and appender ports | Broad movement could separate operations that must commit together. | `intentional/no_action` | Existing owners | Keep these dependencies visible in the inventory. |
| Framework examples differ from live routing | A store-backed `_Unit` test routes as integration. One Party projection test routes under Projections. Browser/controller code and PostgreSQL projection writers are outside the target. | False test-coverage or ownership claims | `intentional/no_action` | Testing Harness for routing | Use actual selectors and fixtures. Treat framework workflow IDs as template guidance. |

No unresolved primary-owner contradiction was identified. The normalization question is an implementation-evidence gap. Relevant sources include the [Go policy](../../internal/modules/parties/internal/policy/value.go), [database normalizer](../../db/migrations/00009_parties.sql#L21), [delete guard](../../internal/modules/parties/internal/providers/deleterestore/provider.go#L58), and [assembly replay query](../../internal/app/workbookassembly/party_capabilities.go#L208).

## 6. Refactor Workstreams

| Workflow ID | Name | Class: root/chain/parallel | Required previous workflows | Required subsequent workflows | Goal | Files likely involved | Validation | Handoff checkpoint |
| --- | --- | --- | --- | --- | --- | --- | --- | --- |
| WF-00 | Scope and baseline | root | None | WF-01 | Bind target, authority and one-file write limit | Tracker, framework, Git baseline | Confirm path and tracker identity | Baseline and prior history recorded |
| WF-01 | Party inventory | chain | WF-00 | WF-02, WF-04 | Account for every file and public consumer | Target and assembly callers | Reconcile inventory with live file list | 41 paths accounted for at this baseline |
| WF-02 | Contract owners | chain | WF-01 | WF-03 | Bind HTTP, source, provider and browser behavior to owners | Core, adopted NLSpecs and contract inputs | Compare owner clauses with actual handlers/providers | Every freeze row has an owner |
| WF-03 | Characterization gaps | chain | WF-02 | WF-05, WF-07 | Distinguish direct tests, indirect tests and missing evidence | Target tests, adjacent integration and E2E tests | Inspect assertions and selectors | Each risky move has an entry gate |
| WF-04 | Dependency diagnosis | parallel | WF-01 | WF-05 | Identify supported keep, split and defer findings | Source, SQL, assembly, boundary policy | Trace each dependency to a caller | Every proposed move has a concrete reason |
| WF-05 | Select candidate seams | chain | WF-03, WF-04 | WF-06 | Select private claim enumeration and the adjacent replay reader | Parties source, Workbook assembly, Revisions | Compare projected behavior with freeze map | Candidate and deferred decisions recorded |
| WF-06 | Sequence slices | chain | WF-05 | WF-08 | Define independent gates and rollback points | Slice table | Check dependencies and binary exits | Each slice independently reviewable |
| WF-07 | Verification accounting | parallel | WF-03 | WF-08 | Bind slices to exact Make rows | Test families, verification owners and Make surface | Check row selectors and fixture requirements | Commands and conditional checks recorded |
| WF-08 | File and handoff | chain | WF-06, WF-07 | None | Write the tracker and append the actual session record | Tracker only | Recheck inventory, Git baseline, IDs and tables | Tracker exists and the write-boundary comparison is complete |

## 7. Proposed Refactor Slice Plan

The commands referenced as V1–V7 are listed in §8. All slices are future work. A failing characterization does not authorize a production fix.

> **Superseded for execution.** §13.3 replaces this table. S-04 changed from relocating the replay query to removing it, S-05 needs no migration, and S-06 to S-09 were added.

| Slice ID | Depends on | Intended change | Files/packages likely involved | Contract risks | Tests to add or preserve | Validation command | Rollback note | Completion criterion |
| --- | --- | --- | --- | --- | --- | --- | --- | --- |
| S-01 | Later test authorization | Add shared-input Go/PostgreSQL characterization for email case, external-reference case, NFC, null and internal format controls. Check stored claims and recovery rebuild. | Party policy and active-claims integration tests | Exact-match reuse, divergent claims, recovery readiness | Extend existing claims evidence and preserve the normalization corpus | V1, V2 | Test-only slice. Retain evidence of any discrepancy. | Each input has an observed Go result, database result and owner-aligned disposition. |
| S-02 | S-01 for affected claim cases | Derive the two claim roles used by tuple construction and safe-error field collection from the existing Party registry. | Party private source `active_keys.go` and `mutations.go` | Lock order, field order, null claims, safe error details | Preserve single-key, both-key, cross-key and concurrent-create cases | V1, V2, V3 | Revert private enumeration together. No data conversion. | Same claims, lock order, outcomes and safe fields. No contract or generated diff. |
| S-03 | Later test authorization, independent of S-01 | Exercise stored replay with the production metadata reader for create, reuse, patch and value-changing resolution. Include a later row version, divergent request hash, and keep-saved’s separate path. | Workbook assembly adapter tests and Party store fixture | Original committed row, status, actor/scope, field keys and side effects | Preserve the existing adapter test. Add missing real-reader assertions. | V3, V4 | Test-only slice. | Real persisted history reconstructs the expected result and replay adds no effects. |
| S-04 | S-03 | Move only the revision-fact query behind a narrow Revisions reader keyed by change set and record. Retain receipt decoding, HTTP interpretation and Party outcome translation in assembly. | Workbook assembly and Revisions | Missing metadata, reuse without a live revision, sorted changed keys | Run S-03 unchanged against the new reader | V3, V4, V6 | Restore the original reader and wiring together. No receipt rewrite. | Assembly no longer queries the four history relations and all characterized outcomes agree. |
| S-05 | S-01 demonstrates divergence | `requires later authorization`. Correct only the demonstrated claim-normalization discrepancy after assessing stored rows, collisions, migration preflight and recovery. | Parties, migration and recovery owners | Existing claims, competing records, retained receipts, operator failure behavior | Require collision and readiness evidence before selecting a migration | V1, V2. `TODO:` select migration/recovery rows once the correction is known. | Establish the data rollback or fail-closed recovery plan before authorizing a migration. | Owner-approved correction and migration impact are documented and verified independently. |

The incoming-reference guard has no movement slice. The existing user-facing Links references read includes different relationship types and omits direct Evidence and Task scalar references. Substitution would change deletion behavior.

S-01 and S-03 are independent test-design entry points. S-02 and S-04 are `BLOCKED: missing characterization` until their respective entry evidence is available. S-05 opens only for a demonstrated divergence. Mixed-patch behavior (RB-004) gates changes to equality or publication, independently of the replay-reader move.

## 8. Validation Plan

From the repository root, use the commands below only for their stated scope. These are discovered commands for later authorized work. **No test result or generated-drift result is claimed.**

| Validation layer | Command | Scope | Required before implementation? | Notes |
| --- | --- | --- | --- | --- |
| Unit · V1 | `make test-slice OWNER=module.parties ROWS=module.parties.unit.normalization_corpus_c9b7db05c6` | Go field-policy corpus | Yes for claim changes | Add database evidence through V2. |
| Integration · V2 | `make test-slice OWNER=module.parties ROWS=module.parties.claims.party_active_claims_are_migration_safe_concurren_9ad2db3764` | Claims, concurrency, recovery and envelope clocks | Yes for claim changes | Requires database-backed fixtures. |
| Integration · V3 | `make test-slice OWNER=module.parties ROWS=module.parties.store.party_create_reuses_exactly_one_active_same_inci_f7f18f1c5c` | Real Party mutation, reuse and replay | Yes for S-02 and S-04 | Integration despite test name. |
| Integration · V4 | `make test-slice OWNER=module.parties ROWS=module.parties.idempotency.party_replay_storage_preserves_semantic_results_478b92a552` | Assembly replay adapter | Yes for S-04 | Existing metadata double leaves the real-reader gap in S-03. |
| E2E/browser · V5 | `make test-slice OWNER=module.parties ROWS=module.parties.browser.source_link_recovery` | Contextual create, lost response, paging and recovery | Conditional | Select when an implementation can affect browser-visible receipt or recovery behavior. |
| Import-boundary/static · V6 | `make lint CHECK=backend-boundary` | Backend dependency and storage policy | For a boundary change | Inspect the live policy again because it had pre-existing edits. |
| Generated drift · V7 | `make source-check CHECK=generated` | Authored-input/generated-output agreement | Conditional | No proposed structural slice requires a generated edit. |
| Full check | `make check` | Broad developer gate | No | Reserve for a concrete uncovered risk or explicit broader acceptance. |
| Documentation | `make lint-markdown` | Repository-wide Markdown fixes and spec-trace fixes | No | **Skip under the single-file write restriction.** Its recipe runs Biome with `--write .` and spec-trace with `--mode fix`. |
| Discovery | `make help ALL=1`. Later row discovery uses `make task-guide OWNER=module.parties DETAIL=rows`. | Public commands and precise selectors | Recheck at resumption | Only `make help ALL=1` was run. Row IDs and selectors were read from the live manifests. |

The evidence includes the [Party verification rows](../../tools/test_families/module.parties.json), [verification owner](../../contracts/verification/owners/module.parties.json), and [Markdown lint recipe](../../tools/task_surface.generated.mk#L467).

## 9. Top-Level Work Tracker

| ID | Work item | Workstream | Status | Depends on | Evidence or artifact | Exit condition |
| --- | --- | --- | --- | --- | --- | --- |
| T-001 | Establish Party owner and live baseline | WF-00 | DONE | None | §1 | Authority, target and write boundary recorded |
| T-002 | Inventory 28 production and 13 test files | WF-01 | DONE | T-001 | §2 | Every target path represented |
| T-003 | Map Party contracts and external owners | WF-02 | DONE | T-002 | §§3–4 | Each discovered risk has an owner and test posture |
| T-004 | Identify claim, mixed-patch and replay evidence gaps | WF-03 | DONE | T-003 | §§4–5 | Missing evidence distinguished from observed failures |
| T-005 | Isolate source claim enumeration and assembly replay SQL | WF-04, WF-05 | DONE | T-002, T-004 | §§5–7 | Candidates have independent boundaries |
| T-006 | Record targeted Make commands and rollback points | WF-06, WF-07 | DONE | T-005 | §§7–8 | Commands resolve to live targets or explicit discovery conditions |
| T-007 | Reassess incoming-reference SQL movement | WF-05 | DONE | RB-003 | §13.2 G-06; §13.5 RW-07 | Resolved without moving the SQL: one protected statement keeps its lock order, and a unit test checks its membership against the registry |
| T-008 | File tracker and append the creation record | WF-08 | DONE | T-006 | §10 filing session | Tracker exists, all target paths are present and any concurrent changes are accounted for |
| T-009 | Execute a refactor slice | WF-06 | DONE | Remediation authorization (2026-12-04) | §13.3, §13.5 RW-01–RW-07 | Each slice reached its §13.3 exit criterion |
| T-010 | Remediate the gap register end to end | RW-00–RW-09 | DONE | T-009 | §13 | Every §13.2 gap is closed in code, drafted as a proposed unit, or recorded as a follow-up with an owner |
| T-011 | Adopt or decline SP-1 and SP-2 | Specification | TODO | User decision per unit | §13.4 | Each unit adopted under the proposed-unit procedure, or declined |
| T-012 | Auth and platform follow-ups F-01–F-03 | Other owners | IN PROGRESS | Separate authorization; F-01 also needs SP-1 | §13.2 G-08. F-02 is committed to `main` as `ff55ea47f`, which also moved reason-note and multiline checks in other modules onto shared `fieldnorm` normalizers. | Each owner applies or explicitly declines the change |
| T-013 | Plan iteration 2: legacy removal and production readiness | Planning | DONE | T-010 | §14 | Findings, workstreams, phases and gates recorded |
| T-014 | Execute LW-00–LW-07 | LW-00–LW-07 | TODO | RB-005, user authorization | §14.6 | Each workstream meets its §14.4 exit criterion |
| T-015 | Enforce Party invariants in the database | LW-08 | BLOCKED | RB-006 | §14.2 L-08 | Constraints validated, or the proposal declined |
| T-016 | Workbook and Revisions follow-ups F-04–F-06 | Other owners | TODO | RB-007 | §14.2 L-09 | Each owner applies or explicitly declines the change |
| T-017 | Iteration 2 validation and handoff | LW-09 | TODO | T-014, and T-015 if authorized | §14.6 | Phase D exit criterion met |

## 10. Session Handoff Log

The 20:30 entries are the read-only planning session. The filing session resumed on the same commit and target digest. Times use America/New_York. In the entries below, “tracker” means `docs/handoffs/parties-module-refactor-tracker.md`.

### Scope and authority

| Time | Agent/session | Current state | Files inspected or touched | Commands run | Result | Blockers | Next action |
| --- | --- | --- | --- | --- | --- | --- | --- |
| 2026-12-04, 20:30 EST | Codex planning | New tracker, destination absent | Framework, Core, NLSpecs, domain, instructions. No writes. | `cat`, `sed`, `sha256sum`, Git status/diff | Sources and baseline established | RB-001 | Recheck destination and baseline before writing |
| 2026-12-04, 20:38 EST | Codex filing | Baseline rechecked and prior draft filed | Inspected framework, repository instructions, Git baseline. Created tracker. | `rg --files`, Git status/diff, SHA-256 comparison | RB-001 closed. No tracker existed at filing. | None | Recheck the target and affected files before reusing this baseline. |

### Backend module boundary

| Time | Agent/session | Current state | Files inspected or touched | Commands run | Result | Blockers | Next action |
| --- | --- | --- | --- | --- | --- | --- | --- |
| 2026-12-04, 20:30 EST | Codex planning | Source ownership established | All §2 paths, assembly readers, provider consumers, migration and boundary policy | `rg`, `cat`, `sed` | Keep Party identity ownership. Two bounded structural candidates. | RB-002, RB-003 affect particular slices | Start with S-01 or the independent S-03 |
| 2026-12-04, 20:38 EST | Codex filing | Retained Parties source ownership | Inspected claim helpers, fixed-column patch, incoming-reference query and replay reader. | `sed`, `rg`, content-digest comparison | 41 target files matched the planning baseline. S-02 and S-04 remain proposals. | RB-002/RB-003 for affected work | Characterize claim parity or the real replay reader under separate authorization. |

### Frontend module boundary

| Time | Agent/session | Current state | Files inspected or touched | Commands run | Result | Blockers | Next action |
| --- | --- | --- | --- | --- | --- | --- | --- |
| 2026-12-04, 20:30 EST | Codex planning | Browser is a contract consumer | Party creation transport, link reader and operation owner, view contracts, authoring and recovery specs | `rg`, `sed`, `head` | Save-state, inspector and navigation recovery have browser coverage | None for tracker | Use V5 if a later change affects those outcomes |
| 2026-12-04, 20:38 EST | Codex filing | Browser scope recorded in tracker | Reviewed prior inspection of web adapters and authoring/recovery specs. Inspected Workbook provider catalog. | `sed`, `rg` | Backend command ownership and UI recovery remain separately accounted for. | None for filing | Use V5 when changing browser-visible receipts or recovery. |

### Contract and codegen

| Time | Agent/session | Current state | Files inspected or touched | Commands run | Result | Blockers | Next action |
| --- | --- | --- | --- | --- | --- | --- | --- |
| 2026-12-04, 20:30 EST | Codex planning | Authored and generated surfaces identified | Party registry/corpus/fixtures, view and bundle schemas, OpenAPI owner fragments, WS index, generated Go registry and artifact policy | `rg`, Python JSON reads, `sed` | No generated edit needed for proposed structural slices | None for tracker | Revalidate affected surfaces if inputs change |
| 2026-12-04, 20:38 EST | Codex filing | Registry and provider contracts recorded | Inspected contract/error fixtures, provider descriptors and generated-artifact policy references. | `sed`, `cat`, `sha256sum` | The structural slices target authored Go files. Generated drift was not run. | None for filing | Recheck authored inputs before considering generation. |

### Tests and harness

| Time | Agent/session | Current state | Files inspected or touched | Commands run | Result | Blockers | Next action |
| --- | --- | --- | --- | --- | --- | --- | --- |
| 2026-12-04, 20:30 EST | Codex planning | Selector and fixture inspection complete | Party verification and family manifests, adjacent owner rows, Make recipes, command recipes | `make help ALL=1`, `rg`, Python JSON reads | 20 Party rows identified. No tests ran. | Real-reader and normalization parity evidence outstanding | Preserve existing row IDs and distinguish newly required assertions |
| 2026-12-04, 20:38 EST | Codex filing | Validated documentation inventory and row selections | Inspected Party family and verification manifests, Make recipe and test-operations guidance. Filed validation table in tracker. | `make help ALL=1`, Python read-only document/manifest checks | Exact Make selections accounted for. Product and repository-wide Markdown checks were skipped (§8). | No product baseline established | Use the smallest affected row after later implementation authorization. |

### Security and authorization

| Time | Agent/session | Current state | Files inspected or touched | Commands run | Result | Blockers | Next action |
| --- | --- | --- | --- | --- | --- | --- | --- |
| 2026-12-04, 20:30 EST | Codex planning | Route, source and reference checks mapped | Workbook mutation/query handlers, Collaboration route, Party facade and safe errors, reference and contention tests | `rg`, `cat`, `sed` | Role checks precede dispatch. Source checks protect transaction state. | RB-003 for guard movement | Preserve concealment, value-free errors and zero effects on refusal |
| 2026-12-04, 20:38 EST | Codex filing | Reference and replay admissions recorded | Inspected delete guard, Workbook dispatch, idempotency metadata and safe-error fields. | `sed`, `rg`, `cat` | Preserve current-incident reference locking, denial outcomes and replay ordering. | RB-003 for delete-guard movement | Characterize both concurrency orders before moving that check. |

### Open risks and next session

| Time | Agent/session | Current state | Files inspected or touched | Commands run | Result | Blockers | Next action |
| --- | --- | --- | --- | --- | --- | --- | --- |
| 2026-12-04, 20:30 EST | Codex planning | Draft ready to file | Output path checked. No files touched. | Git status, staged/unstaged diff digests | No production refactor or validation run | RB-001 prevents filing | Write only the tracker, verify its 41 paths and append the actual write result |
| 2026-12-04, 20:38 EST | Codex filing | Tracker created and checked | Touched only the tracker. Compared Git status and binary diff digests with the filing baseline. | Python inventory/link/table/selector checks, Git status and diff, SHA-256 comparison | Document checks covered all 12 sections, 41 target rows and workflow dependencies. The pre-existing auth tracker changed concurrently. No production refactor. | RB-002–004 limit future implementation only | Restart with `git status --short` and the §1 baseline. Select S-01 or S-03 when authorized. |
| 2026-12-05, 00:30 EST | Claude remediation | RW-00–RW-09 complete, uncommitted | Party policy, source, facade, conflict and delete/restore provider; Workbook assembly adapter; normalization corpus; Parties catalog and transaction approvals; five new or rewritten tests; this tracker | `make generate`, `make test-slice` by owner, `make lint CHECK=backend-boundary`, `make lint CHECK=go`, `make source-check CHECK=generated`, `make source-check CHECK=catalog`, `make lint-markdown` | All gaps closed in code, drafted (SP-1, SP-2) or assigned (F-01–F-03). Every selected check passes (§13.5). Nothing committed. | SP-1/SP-2 adoption is the user's decision. F-01–F-03 need other owners' authorization. | Review the diff and commit. Decide SP-1 and SP-2 (T-011). Raise F-01–F-03 with their owners (T-012). |
| 2026-12-05, 10:50 EST | Claude iteration-2 planning | §14 filed. Nothing executed. Iteration-1 changes still uncommitted. | Every production file in the target; Workbook assembly Party, keep-saved and result adapters; Workbook `MutationResult`; Revisions keep-saved and rollback contracts; migration `00009_parties.sql`; Party view schema; Party catalog rows. Touched only this tracker. | `git grep`, `go doc`, `sed`, Python JSON reads, `make lint-markdown` | Nine findings (L-01–L-09), ten workstreams (LW-00–LW-09), three gates (RB-005–RB-007) | RB-005 before LW-00; RB-006 for LW-08; RB-007 for F-04–F-06 | Commit iteration 1, then run LW-00 on the new HEAD. |
| 2026-12-05, 12:33 EST | Claude, recording the F-02 session | The F-02 session fast-forwarded `main` to `ff55ea47f` from branch `claude/clever-mirzakhani-ecbadc` (not pushed). Iteration-1 Parties changes remain uncommitted on top. | Verified the commit's 34 files: none is a Parties source or test file, and the only path shared with the Parties work is the render index. The F-02 session reports that it brought this checkout's 33 other committed paths up to date with Git commands and left the render index as the Parties working copy; `git status` shows those paths match HEAD. Touched only this tracker. | `git show --stat`, `git reflog`, `git status`, `make source-check CHECK=generated` | The generated check fails only on `tools/execution_topology_render_index.json` drift (run `20261205T173304Z-p2590316`). The working copy predates the commit's edits to the Auth, Entities, Imports, Revisions, Timeline and `platform.viewquery` catalogs. Parties code and tests are unaffected. | RB-005 | Run `make generate`, then `make source-check CHECK=generated`, before committing iteration 1. Never hand-edit the render index. |
| 2026-12-05, 13:22 EST | Claude render-index refresh | Iteration-1 Parties changes uncommitted on `ff55ea47f` | `make generate` rewrote only `tools/execution_topology_render_index.json`. It now differs from HEAD only in its input digest and the hashes of `tools/test_families/module.parties.json` and `tools/postgres_fixture_policy_registry.json`, the two catalog files iteration 1 edits. | `make generate` (run `20261205T182157Z-p2603981`), `make source-check CHECK=generated` (run `20261205T182228Z-p2607026`), `git diff` | Generated drift cleared. The check passes. No other file changed. | RB-005 (the user's commit) | Commit iteration 1, then start LW-00. |
| 2026-12-05, 13:24 EST | Claude iteration-1 commit | Iteration 1 committed on `main` at the user's request | Committed every iteration-1 path listed in §13.5, the regenerated render index and this tracker, in one commit on top of `ff55ea47f`. Nothing else was in the working tree. | `git add`, `git commit` | The commit that adds this file holds iteration 1. Find it with `git log --diff-filter=A -- docs/handoffs/parties-module-refactor-tracker.md`. It is not pushed. Its rows were validated before `ff55ea47f`, and the generated check passed on the final tree. | None for LW-00 except the user's authorization | Run LW-00: P-Go and Static on the new HEAD, then recheck each §14.2 finding. |

## 11. Open Questions and Blockers

| ID | Question or blocker | Why it matters | Needed authority or evidence | Current status |
| --- | --- | --- | --- | --- |
| RB-002 | Do the Go and database normalizers produce the same active claims across admitted Unicode inputs? | Unique ownership, reuse and recovery depend on exact equality. | S-01 parity characterization, plus stored-state and collision assessment if it fails. | CLOSED. RW-01 showed they did not (non-ASCII case, `Cf` admission). RW-02 aligned Go with the database's ASCII-only fold without DDL or a stored-claim change. The parity row now passes. SP-1 records the comparison form. |
| RB-003 | Can incoming-reference reads cross owner ports while retaining the current protected observation? | A change can permit a referenced Party to be deleted or reject a valid delete. | Exact family membership, envelope-lock ordering, both concurrent commit orders and equivalent transaction visibility. | RESOLVED, not pursued. Owner ports would add seams without improving correctness (G-06). RW-07 kept one protected statement and made its membership typed and registry-checked. The contention rows pass unchanged. |
| RB-004 | Which fields should history and publication report when a real patch also contains an equality-equivalent email spelling? | Source equality and projected-cell comparison are different mechanisms. | A mixed-patch case covering source spelling, changed keys, conflict facts, receipt and event against REQ-01-668. | CLOSED. Only the fields that actually changed are reported. The stored spelling is kept, and changed keys, conflict facts and published keys agree (RW-04). SP-2 states the rule. |
| RB-005 | Is iteration 1 (RW-01–RW-09) committed before LW-00? | LW-00's baseline and each later diff must separate iteration 2 from iteration 1. | `make generate` and a passing `make source-check CHECK=generated` on the current tree, because the render index drifted after `ff55ea47f`. Then the user's commit of the iteration-1 changes. | CLOSED. Regenerated and checked at 13:22 EST. Iteration 1 was committed on `main` at 13:24 EST, in the commit that adds this tracker. |
| RB-006 | Is the LW-08 migration authorized? | DDL needs explicit authorization. | Authorization naming the constraints in L-08, then a preflight showing no violating rows. | OPEN. Blocks LW-08 only. |
| RB-007 | Do the Workbook and Revisions owners accept F-04–F-06? | Parties can drop `MutationResult.ChangedFieldKeys` and its keep-saved compensation only after them. | Each owner's authorization. | OPEN. Blocks nothing in LW-00–LW-09. |

## 12. Binary Completion Criteria

| Criterion | Result at this baseline |
| --- | --- |
| Every target file inventoried or excluded with reason | **Pass.** 41 of 41 inventoried. |
| Every discovered contract risk has an owner and test posture | **Pass for planning.** Missing characterization is explicit. |
| Every workflow has dependencies and an exit condition | **Pass.** WF-00 through WF-08 form an acyclic graph. |
| Each proposed implementation slice preserves behavior or identifies authorization for change | **Pass.** S-05 is explicitly conditional and requires later authorization. |
| Validation commands discovered or missing discovery explained | **Pass for planning.** Commands, applicability and the lint write conflict are recorded. |
| Any unresolved primary-owner contradiction marked `BLOCKED: owner contradiction` | **Pass.** None identified among the inspected owners. |
| Framework/repository differences recorded | **Pass.** Test classification, cross-owner routing and actual implementation boundaries are recorded in §§2–5. |
| Handoff usable without broad rediscovery | **Pass.** Section 10 records the filing session and restart point. Recheck changed evidence and baseline on resumption. |
| Requested tracker created or updated | **Pass.** Created at the path in §1. The checked inventory matches the target. The filing session wrote this file only. Section 1 records the independently changing auth tracker. |

Remediation completion (2026-12-05, §13):

| Criterion | Result |
| --- | --- |
| Phase A: Go and SQL claims agree, admission matches the C0/C1 contracts, no hand-written claim list | **Pass.** RW-01 parity row passes after RW-02. `policy.ClaimFields()` replaced the three lists (RW-03). |
| Phase B: equality-equivalent changes are per-field no-ops | **Pass.** RW-04 mixed-patch row. |
| Phase C: replay depends only on the receipt and the Records envelope; characterization unchanged | **Pass.** The RW-05 row passed before and after RW-06. The revision-storage reader is deleted. |
| Phase D: guard membership checked against the registry | **Pass.** RW-07 unit row, with overlay mutations shown to fail. |
| Phase E: SP-1 and SP-2 drafted for adoption | **Pass.** §13.4. No adopted text changed. |
| Phase F: targeted rows, boundary lint and generated drift pass; §§9–12 reflect the final state | **Pass.** RW-09: 81 targeted rows across 15 owners, Go lint, generated drift, the catalog check, boundary lint and Markdown lint. §§9–12 updated. |
| No DDL, stored-data migration, wire change or hand-edited generated file | **Pass.** Generated outputs changed only through `make generate`. |
| Every gap closed or recorded with an owner | **Pass.** G-01–G-06 and G-09 closed in code. G-07 is drafted as SP-1/SP-2, pending the user's decision (T-011). G-08 follow-ups F-01–F-03 belong to Auth and platform owners (T-012). |

Iteration 2 completion (§14):

| Criterion | Result |
| --- | --- |
| Phase 0: baseline on a committed tree, findings rechecked | Pending (LW-00; RB-005 is closed) |
| Phase A: no L-01 item remains; the cutover test is replaced and test names match their class | Pending |
| Phase B: the registry is the only field list; one routine records mutations; one function decides changed fields | Pending |
| Phase C: Party errors are Party types; the exported surface is documented; LW-08 done or still gated | Pending (LW-08 needs RB-006) |
| Phase D: X-Owners and Static pass; §§9–12 and §14.6 reflect the final state; F-04–F-06 with their owners | Pending |
| No wire, receipt, request-hash or stored-data change outside LW-08; no hand-edited generated file; no DDL without RB-006 | Pending |

## 13. Remediation Plan and Execution Record

This section is the controlling plan for the 2026-12-04 remediation. It was written after re-reading the live code at `f11a9e286` (Auth commits `17051d97b` and `f11a9e286` landed after the §1 baseline; the 26 pre-existing changes were committed and only this tracker was staged). Each workstream updates §13.5 before the next begins.

### 13.1 Decision principles

- The adopted Core and the generated Party registry are the authority. Implementation, contract corpora and tests conform to them, and an ambiguity is resolved by drafting a proposed specification unit (§13.4), not by local interpretation alone.
- One representation is computed in one place. The PostgreSQL claim key is the final integrity boundary (REQ-02-271), so request-path values must equal what the database derives.
- Prefer removing a dependency over relocating it. Prefer a no-DDL remedy only when it is also the cleanest design; anything needing DDL is proposed for authorization, not executed.
- Every structural change ships with characterization that fails on the defect and passes on the fix.

### 13.2 Gap register

**G-01 — claim case folding diverges between Go and PostgreSQL (RB-002, `must_fix`).**

- *Evidence.* The Party policy computes the email equality and claim value with `strings.ToLower` (Unicode simple mapping from Go's tables). `parties_normalize_active_key_v1` uses `lower(candidate COLLATE "C")`, which folds only `A`–`Z`. The trigger stores the SQL value, while lookup and advisory locks use the Go value. For an address with a non-ASCII capital, an identical resubmission misses the stored claim, inserts, and fails on the claim key as `exact_match_key_claimed` instead of reusing. The advisory lock also protects a tuple other than the stored key.
- *Remediation.* Define the `locale_independent_case_insensitive` representation as ASCII-only case folding: `A`–`Z` map to `a`–`z`, and every other scalar compares exactly after NFC. Implement it in the Party policy. The SQL function already does this and stays unchanged.
- *Area.* Implementation, tests, the authored normalization corpus (regenerated), and specification clarification SP-1.
- *Rationale.* The database already enforces ASCII folding, so aligning Go removes the divergence without DDL, claim rebuild or recovery change. ASCII folding does not depend on Unicode, Go, glibc or PostgreSQL versions, so claims cannot drift on a toolchain upgrade. Unicode lowercasing merges visually distinct addresses (`U+0130 LATIN CAPITAL LETTER I WITH DOT ABOVE` becomes `i`, so `İnfo@…` reuses `info@…`), which opens a reuse-spoofing path. NFC already maps compatibility-looking singletons such as `U+212A KELVIN SIGN` to `K`, so the remaining merges come only from case mapping. It also has no standing for mail addresses: RFC 6531 leaves non-ASCII local parts case-sensitive, and internationalized domains need IDNA mapping rather than lowercasing.
- *Long-term benefit.* Go admission, claim lookup, locks, the claim key, recovery rebuild and bundle validation share one version-independent form.
- *Compatibility and migration.* No stored row or claim changes, because stored claims are already ASCII-folded. Equality and canonical-hash values change only for addresses that contain non-ASCII cased letters. A patch that changes only non-ASCII letter case becomes an effective change, and a pre-fix receipt for such an address no longer matches its retry hash (`client_txn_conflict`), consistent with the REQ-01-669 clean-cutover posture. The hash algorithm identifier is unchanged.
- *Risk if unresolved.* Exact resubmission of a valid address fails with a conflict, locks do not serialize the real key, and the single-owner guarantee rests on the unique index alone.
- *Validation.* The S-01 parity test shows equal Go and SQL claims for every tested input, including ASCII and non-ASCII case, the Kelvin-sign NFC singleton, dotted capital I, decomposed NFC input and format characters. An identical non-ASCII resubmission reuses the Party, and `İnfo@…` does not reuse `info@…`. V1, V2 and V3 pass.

**G-02 — Party admission rejects Unicode format characters that the contracts admit.**

- *Evidence.* The policy rejects `unicode.Cc` and `unicode.Cf`. REQ-01-489, REQ-01-491, REQ-01-493, REQ-01-497 and REQ-01-498 reject only C0/C1 controls, and REQ-01-494 states that format characters remain source data. The SQL claim check also rejects only C0/C1.
- *Remediation.* Reject only C0/C1 controls (`Cc`), keeping the multiline `LF` and `TAB` exceptions.
- *Area.* Implementation, tests and corpus.
- *Rationale.* REQ-01-668 forbids consumer-specific normalization. Names in Persian, Hindi and Malayalam, and emoji sequences, use `ZWNJ`/`ZWJ`. Incident tooling must preserve source text, and bidirectional display safety belongs to rendering.
- *Long-term benefit.* Party admission becomes an exact projection of the shared string contracts, and Go and SQL admit the same claimable set.
- *Compatibility and migration.* Widening only. Inputs that were rejected never reached storage or the hash domain.
- *Risk if unresolved.* Legitimate source names are refused at intake and import, and Go and SQL admission differ.
- *Validation.* Corpus cases accept `ZWNJ` in a display name and `ZWSP` in an external reference, and NUL is still rejected. The parity test covers a format character in a claim field.

**G-03 — claim roles are enumerated by hand (`should_fix`).**

- *Evidence.* `activeKeyTuples`, `fieldKeysForClaims` and `RefreshActiveKeyClaimsTx` each list the two claim fields, which the generated registry already declares as `ClaimRole`.
- *Remediation.* Derive the claim descriptors once from the generated registry and use them for tuples, safe-conflict fields and refresh errors.
- *Area.* Implementation.
- *Rationale and benefit.* The registry is the sole Party registry (REQ-01-668). A single derivation removes three drift points.
- *Compatibility and migration.* None. Lock order, conflict-field order and outcomes are unchanged.
- *Risk if unresolved.* A registry change updates admission but not locking or safe errors.
- *Validation.* V1–V3 pass with no contract or generated diff beyond §13 changes. A unit assertion ties the derived descriptors to the registry and to the database key kinds.

**G-04 — mixed patches rewrite equality-equivalent values (RB-004).**

- *Evidence.* `ApplyPatchTx` compares complete equality maps. Once any field changes, it writes every proposed stored value. A patch of `display_name` plus `primary_email` `A@x` over stored `a@x` rewrites the email spelling and reports `party.primary_email` in changed keys, revision conflict facts and `record_changed`. The same email change alone is `no_effective_change`.
- *Remediation.* Overlay a change only when its equality value differs from the current one. Fields that are equal by equality keep their stored spelling, and changed-field detection then reports exactly the fields whose equality changed, plus the envelope clock cell.
- *Area.* Implementation, tests, and specification clarification SP-2.
- *Rationale.* One per-field rule that does not depend on the other fields in the request, using the registry's declared equality posture as REQ-01-668 requires.
- *Long-term benefit.* History, conflict windows and events carry only meaningful changes, so concurrent editors do not get false same-field conflicts.
- *Compatibility and migration.* Request hashes are unchanged. Mixed patches stop overwriting stored spelling. No data migration.
- *Risk if unresolved.* Spurious conflict facts produce false same-field conflicts, and stored spelling depends on unrelated fields.
- *Validation.* A mixed-patch test shows the email spelling unchanged, `party.primary_email` absent from changed keys, conflict facts and event field keys, and one row-version advance.

**G-05 — replay reconstruction reads revision storage (§5 replay finding, S-03/S-04).**

- *Evidence.* `postgresPartyReplayMetadata` joins `change_sets`, `change_set_mutations`, `record_revisions` and `record_revision_conflict_facts` to rebuild outcome, incident and changed keys. The receipt key already binds actor, route, scope and client transaction. Artifacts and Party keep-saved derive replay identity from the receipt and the immutable Records envelope.
- *Remediation.* This revises the §7 plan to move the query into Revisions. Make the receipt the only replay authority instead: derive the outcome from route kind and stored status, resolve the incident through the facade's existing `RecordEnvelopes` capability (as keep-saved does), remove `IncidentID` and `ChangedFieldKeys` from `StoredRowMutationResult`, and delete the metadata loader.
- *Area.* Implementation and tests.
- *Rationale.* REQ-01-669 requires replay to return the original committed result, and the receipt is that result. A new Revisions read API would only re-derive what the receipt records. Removing the read eliminates the coupling instead of relocating it.
- *Long-term benefit.* Revisions storage can evolve without breaking Party replay, and one replay rule covers create, reuse, patch and value-changing resolution.
- *Compatibility and migration.* No wire change, so status and body are byte-identical and existing receipts stay valid. Replayed results carry empty internal `ChangedFieldKeys`. That field is not observable, because replay publishes nothing and Workbook does not serialize it.
- *Risk if unresolved.* A Revisions storage change can turn a successful mutation's retry into an internal error.
- *Validation.* The S-03 real-reader replay test passes unchanged before and after S-04 (create, reuse, patch, value-changing resolution, keep-saved, divergent hash, later row version, deleted Party). The adapter test is rewritten without the metadata double, and V6 passes.

**G-06 — delete-guard membership is a hand-maintained literal (RB-003).**

- *Evidence.* The guard reads Evidence collector/source IDs, the Task requester ID and eight literal collection field keys. The canonical membership is the view-references registry (`contracts/view-references/index.json`, `target_domain=party`). A new Party reference field would let a referenced Party be deleted unless someone also edits the guard.
- *Remediation.* Keep one protected statement after the envelope lock. Declare the direct columns and collection field keys as typed Go membership, bind the collection keys as a parameter, and add a unit test that compares membership with the registry's Party-domain fields. Do not split the guard into owner ports.
- *Area.* Implementation and tests.
- *Rationale.* Parties owns the refusal (REQ-02-231). Owner ports would add three composition seams and three snapshots without improving correctness. The test turns a silent fail-open into a failing unit test.
- *Long-term benefit.* New Party reference fields cannot be forgotten.
- *Compatibility and migration.* Identical membership today. No behavior change.
- *Risk if unresolved.* A referenced Party can be deleted after a surface gains a reference field.
- *Validation.* The drift unit test passes and fails on a removed member. The existing Workbook delete-guard and Evidence contention rows pass.

**G-09 — Party single-line fields collapse interior whitespace (found in RW-02).**

- *Evidence.* The Party policy collapsed every interior whitespace run in `display_name_line_v1` fields to one space before the control check. REQ-01-489 requires interior whitespace to be preserved exactly and every C0/C1 control to be rejected. Collapsing silently accepted interior `TAB`, `LF` and `NEL`, and the corpus projection asserted the collapse. Auth's `display_name_line_v1` implementation does not collapse.
- *Remediation.* Preserve interior whitespace exactly and let the C0/C1 check reject interior controls. Repair the corpus case and the retained-snapshot test.
- *Area.* Implementation, tests and the corpus projection.
- *Rationale and benefit.* REQ-01-668 forbids consumer-specific normalization. Party labels now match every other `display_name_line_v1` binding.
- *Compatibility and migration.* Stored values were collapsed and remain canonical under the new rule, so `IsStoredExact`, bundle import and rollback accept them. New inputs keep their spacing. Inputs with interior controls are now rejected (`control_character_not_allowed`). Request hashes change only for inputs with interior whitespace runs.
- *Risk if unresolved.* Source spacing is rewritten, and controls are accepted contrary to the contract.
- *Validation.* Corpus cases `display_name_nfc_trim_preserves_interior_spacing`, `display_name_interior_tab_rejected` and `display_name_c1_control_rejected`, plus the retained-snapshot subtest `display interior control`.

**G-07 — specification ambiguity behind G-01 and G-04.** REQ-01-497 says "case-insensitive comparison" without fixing the case mapping, and REQ-01-668 does not state the per-field no-op rule. Remediation is the proposed units SP-1 and SP-2 (§13.4). They stay proposed until the user adopts them. The implementation already lies within the adopted wording.

**G-08 — cross-owner follow-ups (recorded, not executed).**

- F-01: Auth applies `email_address_v1` with Go `strings.ToLower` and a `citext` column under the database's libc collation. If SP-1 is adopted, Auth must adopt the same comparison form under its own authorization.
- F-02: `authn.NormalizeEmailAddress`, `authn.NormalizeDisplayNameLine` and `fieldnorm.NormalizeLine` also reject `Cf`, contrary to the same contracts. Resolved by `ff55ea47f`, which also moved other modules' reason-note and multiline checks onto shared `fieldnorm` normalizers.
- F-03: Go `x/text` normalizes with Unicode 17.0 tables and PostgreSQL 18 with Unicode 16.0. Stability policy makes NFC output agree for assigned characters, and the S-01 parity test monitors this. Pinning tables as Entities does would need DDL.

### 13.3 Workstreams

Phases run in order. Inside a phase, workstreams run in the listed order because they share files.

| ID | Slice | Depends on | Goal | Files | Validation | Exit criterion | Main risk |
| --- | --- | --- | --- | --- | --- | --- | --- |
| RW-00 | Plan | None | Record gap register and sequence | Tracker | Tracker review | §13 written before code | Plan drift; mitigated by §13.5 updates |
| RW-01 | S-01 | RW-00 | Characterize Go/SQL claim parity and non-ASCII resubmission | New parity integration test, catalog row | New row fails on G-01/G-02 inputs before RW-02 | Failure recorded with inputs | Fixture choice; uses the store fixture |
| RW-02 | S-05 | RW-01 | ASCII claim fold, C0/C1-only admission and exact interior spacing (G-01, G-02, G-09) | Party policy, normalization corpus, generated corpus | V1, RW-01 row, V2, V3, generated drift | RW-01 row passes; corpus regenerated | Hash-vector or corpus fallout |
| RW-03 | S-02 | RW-02 | Registry-derived claim descriptors | `internal/source` | V1, V2, V3 | No hand-written claim lists remain | Lock-order regression |
| RW-04 | S-06 | RW-03 | Per-field effective patch | `internal/source/mutations.go`, mixed-patch test, catalog row | New row, V3 | Mixed patch keeps spelling and reports one changed field | Conflict-resolution path regression |
| RW-05 | S-03 | RW-00 | Real-reader replay characterization | Replay integration test, catalog row | New row passes on current code | Covers every outcome kind | Test passes vacuously; assertions cover status, row and change set |
| RW-06 | S-04 | RW-05 | Receipt and envelope as replay authority | Workbook assembly adapter, Party facade, stored-result type, adapter test | RW-05 row unchanged, V4, V3, V6 | Metadata loader removed | Hidden consumer of replay changed keys |
| RW-07 | S-07 | RW-00 | Registry-checked delete-guard membership | Delete/restore provider, unit test, catalog row | New unit row, Workbook delete-guard and Evidence contention rows | Membership equals registry | Query-plan change from parameter binding |
| RW-08 | S-08 | RW-02, RW-04 | Draft SP-1 and SP-2 | Tracker §13.4 | `make lint-markdown` | Units ready for adoption | None |
| RW-09 | S-09 | RW-01–RW-08 | Validation and handoff | Tracker §§9–12, §13.5 | Affected owner rows, boundary lint, generated drift, `make lint-markdown` | Every gap closed or recorded with an owner | Pre-existing failures; investigate before rerun |

Phase exit criteria:

- **Phase A, claims (RW-01–RW-03).** Go and SQL claims agree for every parity input, admission matches the C0/C1 contracts, and no hand-written claim list remains.
- **Phase B, mutation semantics (RW-04).** Equality-equivalent changes are per-field no-ops in single and mixed patches and in value-changing resolution.
- **Phase C, replay (RW-05–RW-06).** Replay depends only on the receipt and the Records envelope, and the characterization passes unchanged across the change.
- **Phase D, delete guard (RW-07).** Guard membership is checked against the registry.
- **Phase E, specification (RW-08).** SP-1 and SP-2 are drafted for adoption.
- **Phase F, validation and handoff (RW-09).** Targeted rows, boundary lint and generated drift pass, and §§9–12 reflect the final state.

### 13.4 Proposed specification units

Each unit below can be adopted on its own and changes adopted text only when the user names it. The implementation from RW-02 and RW-04 already satisfies the adopted wording, so leaving a unit unadopted blocks no code.

**REQ-01-497 — proposed comparison-form amendment (SP-1)**

Proposed and not adopted.

On adoption, replace the REQ-01-497 bullet "deterministic comparison and exact-match reuse MUST use the trimmed Unicode-NFC form with case-insensitive comparison," with:

- deterministic comparison and exact-match reuse MUST use the trimmed Unicode-NFC form with ASCII-only case folding: each of `A`–`Z` (U+0041–U+005A) compares equal to the corresponding letter `a`–`z`, every other Unicode scalar value compares by exact code point, and the result MUST NOT depend on locale, collation, or Unicode case-mapping tables,

and add this sentence after the bullet list, before the base-profile paragraph:

> This comparison form is the identity equality of every `email_address_v1` binding. It is distinct from the REQ-01-488 query-time text-comparison substrate, which continues to apply locale-independent Unicode case folding to text sorts and case-insensitive filters.

- *Why.* "Case-insensitive" does not say which case mapping applies, and Go and PostgreSQL implemented different ones (G-01). ASCII-only folding is the form the database claim already enforces. It does not change with Unicode, Go, libc or PostgreSQL versions, so stored claims cannot drift on an upgrade. It does not merge distinct non-ASCII spellings such as `İnfo` and `info`. Mail systems treat the local part as case-sensitive (RFC 5321 §2.4), and the common ASCII-insensitive convention is preserved. This resolves the ambiguity by narrowing the Unicode-aware reading.
- *Consequential text.* REQ-01-668 ("locale-independent case-insensitive values"), the Party bullet of REQ-02-060 and AC-561 ("Email equality is case-insensitive") defer to the `email_address_v1` equality value and remain true without edits. The unit adds no requirement or criterion, so no trailer, Appendix F row or document version changes.
- *Cross-owner consequence (F-01).* REQ-01-497 also governs local-login `username`, user-account `email` and membership-by-email in Auth, and Core 01 requires local-account lookup to use the same substrate. Auth compares with Go `strings.ToLower` and a `citext` column under the database's libc collation. Adoption obliges Auth to adopt this form under its own authorization. Until then, Auth and Parties fold non-ASCII letters differently, which the adopted wording permits.
- *Evidence already in place.* Corpus cases `email_non_ascii_case_compares_exactly` and `email_dotted_capital_i_is_not_folded`, and row `module.parties.claims.go_admission_and_the_database_derive_identical_p_2b51132988`.

**REQ-01-668 — proposed per-field effective-change amendment (SP-2)**

Proposed and not adopted.

On adoption, insert after the first paragraph's sentence ending "generic line-versus-note distinction, or newline presence.":

> No-op and changed-field detection is per field. A submitted value whose `equality_value` equals the current `equality_value` of its field changes nothing for that field, whether or not other fields in the same request change, and the current `stored_value` is retained. A mutation is effective only when at least one field changes. Its changed-field keys, revision conflict facts and `record_changed` `changed_field_keys[]` MUST NOT name a field whose submitted value was equality-equivalent.

- *Why.* The adopted text lists "no-op and changed-field detection" among the consumers of the admitted value without saying whether detection is per field or per request. Before RW-04, a mixed patch rewrote an equality-equivalent email spelling and published it as changed (G-04). The per-field rule is the only reading under which the equality value means the same thing in single-field and mixed patches.
- *Consequential text.* Value-changing conflict resolution already consumes the same admitted result under REQ-01-668, so it needs no separate edit. The unit adds no requirement or criterion.
- *Evidence already in place.* Row `module.parties.store.equality_equivalent_changes_keep_the_stored_spel_5b31e615b6`.

The interior-whitespace repair (G-09) and Unicode format-character admission (G-02) restore conformance with REQ-01-489..REQ-01-498 as adopted, so they need no unit.

### 13.5 Execution record

| Workstream | Status | Result | Evidence |
| --- | --- | --- | --- |
| RW-00 | DONE | Plan, gap register and sequence recorded | This section |
| RW-01 (S-01) | DONE | Characterization added and failing on current code, as intended. Go and SQL claims differ for `ÉVE@Example.Test` (Go `éve@…`, database `Éve@…`) and `İnfo@Example.Test` (Go `info@…`, database `İnfo@…`). Go rejects `ZWSP` and `ZWJ` inputs that the database admits. Resubmitting the identical address `ÉVE@Example.Test` fails with `exact-match conflict` instead of reusing. ASCII case, the Kelvin-sign NFC singleton, decomposed input, Unicode-space trimming and external references already agree. | `claim_normalization_parity_test.go`; row `module.parties.claims.go_admission_and_the_database_derive_identical_p_2b51132988`; run `20261205T050010Z-p2101447` (1 failed unit, `test_assertion_failure`) |
| RW-02 (S-05) | DONE | Party policy folds only `A`–`Z`, rejects only C0/C1 controls and preserves interior whitespace. Corpus gained six cases and one case was repaired, then regenerated. All 19 Parties Go rows pass, including the RW-01 parity row. No DDL, stored-data or hash-algorithm change. | `internal/policy/value.go`; `contracts/parties/normalization_corpus.v1.json`; `make generate` run `20261205T050240Z-p2106742`; `make test-slice OWNER=module.parties ROWS=<19 Go rows>` run `20261205T050304Z-p2109449` (pass) |
| RW-03 (S-02) | DONE | `policy.ClaimFields()` derives claim fields and key kinds from the generated registry. Tuple construction, safe-conflict fields and refresh errors use it, and the three hand-written lists are gone. `TestClaimFieldsFollowRegistry` ties registry roles to the database's closed key kinds and joined the corpus row. Lock order and conflict-field order are unchanged (both sorted). All 19 Parties Go rows pass. | `internal/policy/value.go`, `internal/source/active_keys.go`, `internal/source/mutations.go`; generate run `20261205T050431Z-p2113239`; test-slice run `20261205T050449Z-p2115908` (pass) |
| RW-04 (S-06) | DONE | `ApplyPatchTx` overlays a change only when its equality value differs, so an equality-equivalent change keeps the stored spelling in single and mixed patches and in value-changing resolution, which reuses the same path. Before the fix, the mixed patch reported `[party.display_name party.primary_email party.updated_at]` and rewrote the email spelling. After it, changed keys, revision conflict facts and stored spelling agree. `valuesEqual` was removed. All 20 Parties Go rows and the Workbook Party surface row pass. RB-004 is closed. | `internal/source/mutations.go`; `mixed_patch_effective_change_test.go`; row `module.parties.store.equality_equivalent_changes_keep_the_stored_spel_5b31e615b6`; failing run `20261205T050550Z-p2118424`; passing runs `20261205T050632Z-p2122554` and `20261205T050654Z-p2124164` |
| RW-05 (S-03) | DONE | Replay characterization added through the production assembly and the real replay reader. It passes on current code, as intended. Identical retries of a create, a reuse, a superseded patch, a `use_unsaved` resolution and a `keep_saved` resolution each return their original outcome identity: incident, record, row version and change set (none for keep-saved), with byte-identical rows. They do so while the record is live and again after it is soft-deleted. A retry of the superseded patch with a different value fails with `ErrClientTxnConflict`. Replayed changed-field keys are deliberately not asserted: no Workbook consumer reads them on a replay, and Evidence replays carry none. `softDeletePartyFor` now delegates to a version-parameterized `softDeletePartyAtVersion`. | `replay_committed_result_test.go`; row `module.parties.idempotency.replay_returns_the_original_committed_result_for_972717d520`; generate run `20261205T051055Z-p2128129`; test-slice run `20261205T051114Z-p2130841` (pass, cache miss) |
| RW-06 (S-04) | DONE | The receipt is now the only replay authority. The assembly adapter derives the outcome from route kind and stored status (create `201` at row version 1 is created, create `200` is reused, patch or resolution `200` is updated) and rejects any other receipt. `postgresPartyReplayMetadata`, its loader interface and its join over `change_sets`, `change_set_mutations`, `record_revisions` and `record_revision_conflict_facts` are deleted. `StoredRowMutationResult` lost `IncidentID` and `ChangedFieldKeys`. One facade helper, `replayIncident`, resolves the incident from the immutable Records envelope for create, patch and keep-saved replay; a create replay must also match the incident its receipt scope bound. Replayed results carry empty changed keys; no consumer read them (Workbook copies them into a result it never serializes, and Party publication happens only inside the committing transaction). The removed actor, source and client-transaction cross-check duplicated the receipt key. The adapter test was rewritten without the metadata double and now covers all four receipt kinds plus three out-of-set receipts. The RW-05 row passed unchanged, along with all 21 Parties Go rows, the Workbook Party surface row and the Workbook conflict-route row that resolves Party conflicts over HTTP. Boundary lint passes. | `internal/app/workbookassembly/party_capabilities.go` and its test; `internal/modules/parties/mutation_capabilities.go`, `workbook_facade.go`, `workbook_conflict.go`; Parties run `20261205T051408Z-p2135357` (12 units: 5 exact-cache hits outside the changed packages, all replay and store rows executed); Workbook run `20261205T051430Z-p2136894` (`the_parties_system_view…7c96f60552`, `keep_saved_clears_the_conflict…c65a9c3099`); `make lint CHECK=backend-boundary` run `20261205T051453Z-p2137534` (pass) |
| RW-07 (S-07) | DONE | Delete-guard membership is now typed Go data in `deleterestore/references.go`: three direct references, each tied to the column predicate the guard evaluates, and eight collection field keys bound as `$3::text[]`. The guard stays one statement after the envelope lock, with no owner-port split. `TestDeleteGuardMembershipFollowsViewReferenceRegistry` reads the generated view-references registry and requires the membership, kinds included, to equal its `target_domain=party` fields (11 today). It also requires every direct column to appear as a `= $2` predicate in the statement. Overlay mutations confirm it fails when a collection key is removed and when a direct column is renamed. Membership is unchanged, so behavior is unchanged. PostgreSQL plans `IN (…)` as `= ANY(ARRAY[…])`, so binding the keys does not change the plan shape. RB-003 is resolved. All 22 Parties Go rows pass, as do the four cross-owner rows that assert `active_incoming_party_reference` (Workbook link helpers, Evidence reference concurrency, Entities assignments, Revisions source-owner transitions). Boundary lint passes. | `deleterestore/provider.go`, `references.go`, `references_test.go`; row `module.parties.unit.delete_guard_membership_equals_the_view_referenc_21ece4c689`; generate run `20261205T051733Z-p2151689`; Parties run `20261205T051815Z-p2154863`; Workbook `20261205T051837Z-p2156471`; Evidence `20261205T051851Z-p2156868`; Entities `20261205T051904Z-p2157292`; Revisions `20261205T051919Z-p2157781`; boundary lint `20261205T051947Z-p2158479` (all pass; cross-owner rows executed, not cached) |
| RW-08 (S-08) | DONE | SP-1 (REQ-01-497 comparison form: ASCII-only case folding, kept distinct from the REQ-01-488 sort and filter substrate) and SP-2 (REQ-01-668 per-field effective change) are drafted in §13.4 as independently adoptable proposed units. A sweep found that REQ-01-668, REQ-02-060 and AC-561 defer to the `email_address_v1` equality value, so neither unit needs consequential edits, trailer changes or Appendix F rows. SP-1 records the Auth obligation (F-01). No adopted specification text was changed. | Tracker §13.4; `make lint-markdown` (127 files checked, no fixes; spec-trace 0 findings) |
| RW-09 (S-09) | DONE | Validation was targeted per AGENTS.md. For the code changes alone, `make test-affected TARGET=check` reaches 196 units and 913 rows, because the server assembly imports Parties; the catalog edits re-key more. The selection was every active Go row in a changed package, plus every row whose test function exercises Parties in a package that imports a changed package, plus every cross-owner row that names Parties or lists it as a collaborator. That came to 81 rows across 15 owners, and all passed in 70 units. The 10 Parties units were exact-cache hits of the RW-07 tree, which is unchanged since; every other owner executed. Go format, vet and staticcheck, generated drift, the generated-artifact policy check and the catalog check all executed and passed. Boundary lint passed on the final code in RW-07. Browser and visual rows were not selected. Receipt bytes are unchanged, and no browser test submits the inputs whose admission changed (format characters, doubled interior spaces, non-ASCII cased email letters). `make check` and `make ci` were not run: no concrete risk outside the selection was identified. | Runs `20261205T052401Z-p2173555` (Artifacts), `…052406Z-p2173978` (Assessments), `…052414Z-p2174398` (Entities), `…052427Z-p2174876` (Evidence), `…052429Z-p2175108` (Imports), `…052431Z-p2175298` (Incident Bundles), `…052642Z-p2176521` (Indicators), `…052643Z-p2176645` (Links), `…052652Z-p2177259` (Parties, 22 rows), `…052703Z-p2177660` (Projections), `…052708Z-p2178130` (Reporting), `…052724Z-p2178632` (Revisions), `…052733Z-p2179103` (Tasks/Decisions), `…052742Z-p2179717` (Timeline), `…052744Z-p2179841` (Workbook, 23 rows); `make lint CHECK=go` `20261205T052844Z-p2180787`; `make source-check CHECK=generated` `20261205T052859Z-p2188184`; `make source-check CHECK=catalog` `20261205T052914Z-p2190902`; `make lint-markdown` (final) |

## 14. Iteration 2 Plan: Legacy Removal and Production Readiness

**Status: planned, not started (2026-12-05).** This section is the controlling plan for the next iteration. It was written from a re-read of every production file in the target at `f11a9e286` with the uncommitted iteration-1 changes applied (§13.5). The re-read also covered the Workbook assembly Party adapters, Workbook's `MutationResult`, the Revisions keep-saved and rollback contracts, [00009_parties.sql](../../db/migrations/00009_parties.sql), the Party view schema and the Party catalog rows. No code, test, catalog, generated output or specification text changed. Each workstream updates §14.6 before the next begins. `main` has since moved to `ff55ea47f`, which changes no Parties file. LW-00 rechecks the findings on whatever HEAD it starts from.

### 14.1 Principles

- Delete rather than move. Code with no production consumer is removed, not relocated or wrapped.
- The generated Party registry (`internal/gen/partypolicy`) is the only list of Party fields, source columns, requiredness and enum values. Go structures derive from it. SQL stays static text so it remains reviewable, and a unit test pins each statement's Party column list to the registry.
- One routine per effect. Every mutation issues its revision, publication and receipt writes through one sequence, and each derived fact (changed fields, outcome, incident) has one authority.
- Party errors are Party types. Driver sentinels such as `pgx.ErrNoRows` carry no domain meaning across the module boundary.
- Behavior is frozen outside LW-08: no wire, receipt, request-hash, stored-data or public-error change. Each workstream's characterization passes unchanged across it.
- Tests assert durable invariants, not completed cutovers.

### 14.2 Finding register

**L-01 — dead code and unreachable branches.**

- *Evidence.*
  - `KeepSavedResult.ClientTxnID` and `KeepSavedResult.ViewSchemaID` are set by the Workbook assembly adapter and never read.
  - `PatchAdmission.AdmittedBaseRowVersion()` has no production caller.
  - The root re-exports `PartyMatchCrossKeyExactMatch` and `PartyMatchExactKeyClaimed` are read only by Parties' own tests.
  - `ResolveConflict` checks `f.keepSaved == nil`, which the constructor already rules out.
  - `createValueInput.present` is true at every call site, so `admitCreateValues` tests it for nothing.
  - `source.CreateParams` wraps a single map.
  - `partyRecordMeta` and `loadPartyRecordMetaForUpdateTx` copy three Records envelope fields.
  - `Patch` computes `beforeVersionID` twice.
  - `refreshImportRowTx` re-checks the view schema that `CreateImportRowTx` has already checked.
  - `createOrReusePartyTx` checks for a nil record ID after it has inserted with that ID.
  - `partyRecordInserter` and `ImportRecordEnvelopeCapability` declare the same single method.
  - Rollback `RestoreTx` admits the retained source three times, and `canonicalStoredValue` restates `policy.IsStoredExact`.
- *Remediation.* Delete each item and keep one record-inserter interface. A test that reads a removed accessor asserts the behavior instead.
- *Area.* Implementation and tests, plus the Workbook assembly keep-saved adapter.
- *Rationale and benefit.* Readers stop defending against states that cannot occur, and unused API stops attracting new dependencies.
- *Compatibility.* None. Every item is internal or has no production consumer.
- *Risk if unresolved.* Dead fields look like contracts, so later work preserves or extends them.
- *Validation.* P-Go, W-Party and Static pass unchanged, and `git grep` finds no removed identifier.

**L-02 — the field registry is bypassed in eight files.**

- *Evidence.* The registry declares each field's `SourceColumn`, `Required` and `EnumValues`, yet the eight Party fields or their columns are listed by hand about twenty times:
  - the source INSERT, SELECT, UPDATE and scan map in [mutations.go](../../internal/modules/parties/internal/source/mutations.go);
  - the rollback field list and UPDATE in [rollback/provider.go](../../internal/modules/parties/internal/providers/rollback/provider.go);
  - the bundle member list, export JSON, apply INSERT, validation SELECT, row decoder, normalization list and the `party_kind` enum in the lifecycle query, all in [portability.go](../../internal/modules/parties/internal/providers/incidentbundle/portability.go);
  - the projection SELECT in [projection/source.go](../../internal/modules/parties/internal/providers/projection/source.go);
  - the reporting JSON in [reporting/provider.go](../../internal/modules/parties/internal/providers/reporting/provider.go);
  - the snapshot shape groups in [deleterestore/snapshot.go](../../internal/modules/parties/internal/providers/deleterestore/snapshot.go);
  - the conflict snapshot map in [conflict_snapshot.go](../../internal/modules/parties/conflict_snapshot.go) and the history field list in [history_projection.go](../../internal/modules/parties/history_projection.go).

  The snapshot schema ID `cartulary.revisions.snapshot.party.v2` is also written twice.
- *Remediation.*
  - Add one ordered field binding to `internal/policy`, derived from the generated registry: field key, column, required flag and enum values.
  - Derive every Go-side list, map, field group and decoder from that binding.
  - Keep SQL as static text. Add a unit test for each statement that extracts its Party column list and requires it to equal the binding, in order wherever the statement binds by position.
  - Bind the `party_kind` enum from the registry instead of embedding it, and declare the snapshot schema ID once.
- *Area.* Implementation and tests.
- *Rationale.* G-03 removed the hand-written claim lists. This finishes the job for every other projection of the registry (REQ-01-668). SQL generated at run time was rejected, because it would take statements out of review.
- *Long-term benefit.* Adding or renaming a Party field becomes a registry change plus the SQL edits the drift tests point to, instead of a search across eight files.
- *Compatibility.* None. Column order, JSON member names and bundle bytes stay the same.
- *Risk if unresolved.* A new field reaches admission but silently misses rollback, bundle export, reporting or history.
- *Validation.* Each drift test passes, and fails under `go test -overlay` when a column is removed from its statement. P-Go passes, along with the Revisions source-transition, Incident Bundles public-failure, Projections rebuild and Reporting source-projection rows.

**L-03 — four hand-sequenced mutation-recording paths.**

- *Evidence.* Workbook create, Workbook reuse, Workbook patch and import finalization each issue their own subset, in their own order, of change-set append, snapshot capture, record mutation, live revision, `record_changed` publication and receipt write. The sequences are in [workbook_facade.go](../../internal/modules/parties/workbook_facade.go) and [import_create.go](../../internal/modules/parties/import_create.go). Operation kinds (`create`, `reuse`, `patch`) and the target kind `record` are string literals at each site. `appendPartyRecordChangedTx` takes eleven positional arguments, and a method wrapper exists only to fix the mutation ordinal at 0.
- *Remediation.* Add one internal routine that records a committed Party mutation from a typed input: operation kind, before and after snapshots and versions, change set and sequence number, mutation ordinal, and whether the operation publishes. Workbook and import both call it. Publication takes a struct, and operation and target kinds become typed constants.
- *Area.* Implementation.
- *Rationale.* The four paths differ only in their inputs: who owns the change set, the mutation ordinal, and whether the operation publishes. Today those differences are spread across four sequences.
- *Long-term benefit.* Effects are always written in the same order. A new operation, such as a merge, adds an input value instead of a fifth sequence.
- *Compatibility.* None. Effect order, values and receipt bytes are unchanged.
- *Risk if unresolved.* One path drifts from the others. Workbook and import already format version IDs and choose operation kinds independently.
- *Validation.* P-Go, W-Party, the Imports Party rows and the Collaboration stream-intent row pass unchanged.

**L-04 — changed fields have two authorities.**

- *Evidence.* Since RW-04, `ApplyPatchTx` decides per field which values change. The facade and import then derive changed keys again by comparing projected cells with `reflect.DeepEqual` (`changedFieldKeys`). Those keys feed revision conflict facts and `record_changed`. The only Party view cell that is not a source field is `party.updated_at`.
- *Remediation.* `ApplyPatchTx` returns the changed field keys. The L-03 routine adds `party.updated_at` when the envelope clock value changes, and a create reports every cell on its row. `changedFieldKeys` and the `reflect` import are deleted.
- *Area.* Implementation and tests.
- *Rationale.* The decision is made once, where the registry's equality values live, instead of being repeated over a rendering of the row.
- *Long-term benefit.* Adding a derived cell to the view cannot change which fields a patch reports as changed.
- *Compatibility.* None expected, and the entry gate pins today's keys before the change.
- *Risk if unresolved.* A future derived cell, such as a display rendering, appears in history and events as a change nobody made.
- *Validation.* The entry gate extends the mixed-patch and store tests to assert changed keys, conflict facts and event field keys for create, patch, clear, mixed patch, `use_unsaved` and `merged_value`. They pass on current code first, then pass unchanged after the change. One case covers a patch whose clock value does not move.

**L-05 — driver sentinels and overloaded errors cross the boundary.**

- *Evidence.*
  - `Patch` returns `pgx.ErrNoRows` for a record that is not a Party. `loadConflictTarget` returns it for a wrong record type, a wrong view or a non-writable field. The Workbook adapter maps `pgx.ErrNoRows` to the concealed not-found response in [party_adapters.go](../../internal/app/workbookassembly/party_adapters.go).
  - `ErrStoredMutationKindMismatch` covers five conditions: wrong receipt kind, malformed receipt, outcome outside the closed set, incident mismatch, and an envelope that is not a Party.
  - Rollback `RestoreTx` and several source helpers return driver errors without saying which operation failed.
- *Remediation.*
  - Add `ErrPartyNotFound` for every concealed target. The Workbook adapter maps it to the response it gives today.
  - Rename `ErrStoredMutationKindMismatch` to `ErrInvalidStoredReceipt`, which states what it means.
  - Wrap driver errors with the failing operation.
  - Keep one error-to-response table in the Workbook adapter.
- *Area.* Implementation and the Workbook assembly adapter.
- *Rationale.* The public mapping should depend on Party's error contract, not on how a query happens to report an empty result.
- *Long-term benefit.* A future query that legitimately returns `pgx.ErrNoRows` cannot become a concealed not-found, so an internal failure is never reported as a missing record.
- *Compatibility.* No public status, code or body changes.
- *Risk if unresolved.* Any helper that leaks `pgx.ErrNoRows` by accident becomes a not-found response and hides an internal failure.
- *Validation.* W-Party, the Party references row, the revision-window row and the idempotency row pass with byte-identical responses. A unit test requires each concealed path to return `ErrPartyNotFound`.

**L-06 — the exported surface is undocumented.**

- *Evidence.* The root package exports about forty identifiers, and most have no doc comment, including the commands, outcomes, conflict types and most capability interfaces. Neither the root package nor `workbookprojection` has a package comment stating its boundary.
- *Remediation.* After L-01 to L-05, add package comments that state what Parties owns (incident-scoped coordination identity, exact-match claims, mutation coordination) and what it leaves to peers. Document every remaining exported identifier, and unexport anything exported only for tests.
- *Area.* Implementation comments and tests.
- *Rationale and benefit.* A reader can check the module boundary from the code instead of from this tracker.
- *Compatibility.* None.
- *Risk if unresolved.* New consumers depend on symbols whose intended scope is unclear.
- *Validation.* Static passes, and a review confirms every exported identifier has a comment and a production consumer.

**L-07 — tests that encode past states or the wrong class.**

- *Evidence.* `TestPartyBaselineUsesEnvelopeClocks_Integration` checks only that the pre-rebaseline `created_at` and `updated_at` columns stay dropped. `TestPartyExactMatchReuseAndRawTextPreservation_Unit` is an integration test with a `_Unit` suffix (§2).
- *Remediation.* Replace the clock test with a registry-driven schema test: the live `parties` columns must equal `record_id`, `incident_id` and the registry's source columns. That catches the old regression and any other drift between the registry and the table. Rename the misnamed test with an `_Integration` suffix, and update both row selectors.
- *Area.* Tests and the Party catalog.
- *Rationale and benefit.* The replacement guards a durable invariant that the cutover test covered only in part.
- *Compatibility.* None.
- *Risk if unresolved.* A registry field without a column, or a column outside the registry, goes unnoticed until runtime.
- *Validation.* The schema test passes, and fails under `go test -overlay` when its expected set changes. `make generate`, the catalog check, and the claims and store rows pass.

**L-08 — the database does not enforce required and enum invariants (needs DDL).**

- *Evidence.* `parties.display_name` and `parties.party_kind` are nullable, and `party_kind` has no CHECK constraint. Integrity rests on Go admission plus the bundle's post-apply `parties.identity_lifecycle` query, which embeds the enum.
- *Remediation.* This is a proposal and needs authorization (RB-006).
  - Add a v5-lineage migration, after a preflight shows no violating rows. It sets both columns NOT NULL and adds a CHECK that limits `party_kind` to the registry enum.
  - Add a test that compares the CHECK's enum with the registry.
  - Once the constraints are validated, the lifecycle query cannot fail. `parties.identity_lifecycle` is a declared bundle failure, so retire the query, or keep it as an assertion, only with the Incident Bundles owner's agreement.
- *Area.* Schema and tests, and possibly the bundle contract.
- *Rationale.* The database should be the final integrity boundary, as it already is for claims (REQ-02-271).
- *Long-term benefit.* Recovery, bundle apply and any future writer cannot store a Party without a name or with an unknown kind.
- *Compatibility.* Valid data is unaffected. A write that breaks the rules fails instead of committing.
- *Risk if unresolved.* A non-Go writer, or a defect in a future writer, stores Parties that the rest of the system cannot admit.
- *Validation.* The preflight count is zero. The migration rows that the test-operations skill selects for a new migration pass, along with the claims, portability and recovery rows and the enum drift test.

**L-09 — cross-owner legacy (recorded, not executed).**

- F-04 (Workbook): `workbook.MutationResult.ChangedFieldKeys` is filled by five assembly adapters and only copied by `cloneMutationResult`. Nothing reads it. Removing it lets Parties drop `MutationResult.ChangedFieldKeys`, which exists only to fill it.
- F-05 (Revisions): keep-saved replay returns a zero `IncidentID` and `RowVersion`, although it decodes the stored row version (`keep_saved.go`). Parties compensates by tolerating a zero version and looking the incident up in the envelope. Once Revisions returns the stored version, Parties can require it.
- F-06 (Revisions): the generic rollback contract declares `ErrPartyExactMatchKeyClaimed`, so Revisions names a Party error. A generic identifier-claim conflict error would remove that reverse dependency.

### 14.3 Validation sets

| Set | Command | Scope |
| --- | --- | --- |
| P-Go | `make test-slice OWNER=module.parties ROWS=<rows>`, listing every `module.parties` row except the two `browser.*` rows | 22 rows at the iteration-1 close, plus rows added here |
| W-Party | `make test-slice OWNER=module.workbook ROWS=<rows>` | The Party surface row (`…7c96f60552`), the conflict-route row (`…c65a9c3099`) and the link-helper delete-guard row. Get full IDs from `make task-guide OWNER=module.workbook DETAIL=rows`. |
| X-Owners | The RW-09 selection rule (§13.5), recomputed on the final tree | Cross-owner Party rows: 81 rows across 15 owners at the iteration-1 close |
| Static | `make lint CHECK=go`, `make lint CHECK=backend-boundary`, `make source-check CHECK=generated`; after catalog edits, `make generate` and `make source-check CHECK=catalog` | Format, vet, staticcheck, boundaries and generated drift |
| Docs | `make lint-markdown` | Tracker updates |

Browser rows (V5) are selected only when a workstream changes a public response. No workstream may change one.

### 14.4 Workstreams

| ID | Finding | Depends on | Goal | Main files | Validation | Exit criterion | Main risk |
| --- | --- | --- | --- | --- | --- | --- | --- |
| LW-00 | — | RB-005 | Baseline on a committed tree | Tracker | `make generate` first, then P-Go and Static | Baseline run IDs recorded, and every finding rechecked at the new HEAD | Iteration-1 work still uncommitted |
| LW-01 | L-01 | LW-00 | Remove dead code | Facade, conflict, capabilities, admission, shared create, import, source mutations, rollback provider; Workbook keep-saved adapter | P-Go, W-Party, Static | No L-01 item remains | A field read only through serialization; checked with `git grep` and W-Party |
| LW-02 | L-07 | LW-01 | Durable schema test and accurate names | Clock test, `parties_test.go`, Party catalog | Claims and store rows, catalog check | Cutover test removed; schema test pins the table columns to the registry | A selector or transaction approval missed; run `make generate` |
| LW-03 | L-02 | LW-01 | One field binding | Policy, source, all five providers, conflict snapshot, history projection | P-Go and the cross-owner rows in L-02 | No hand-written field or column list outside SQL text and the binding; every Party SQL statement has a drift test | A column-order slip in a positional statement; the drift tests compare order |
| LW-04 | L-03 | LW-01 | One recording routine | Facade, import, publication | P-Go, W-Party, Imports and Collaboration rows | One routine issues every mutation's revision, publication and receipt writes | Changed effect order; the characterization rows catch it |
| LW-05 | L-04 | LW-03, LW-04 | One changed-field authority | Source mutations, the recording routine, tests | Entry-gate tests before and after, P-Go, W-Party | `changedFieldKeys` and `reflect` removed, and characterization unchanged | A patch whose clock does not move |
| LW-06 | L-05 | LW-05 | Party error contract | Facade, conflict, capabilities, rollback, source; Workbook Party adapter | W-Party; references, revision-window and idempotency rows | No `pgx.ErrNoRows` as a domain signal, and responses byte-identical | A path whose concealment relied on the sentinel |
| LW-07 | L-06 | LW-06 | Documented, minimal surface | Root package and public subpackages | Static | Package comments present; every export documented and consumed | None significant |
| LW-08 | L-08 | RB-006, LW-03 | Database invariants | New migration, tests, possibly bundle validation | Preflight; migration, claims, portability and recovery rows | Constraints validated and the enum drift test passes | Existing rows violate; the preflight runs first |
| LW-09 | All | LW-00–LW-07, and LW-08 if authorized | Validation and handoff | Tracker §§1, 9–12 and 14.6 | X-Owners, Static, Docs | Every finding closed, gated or assigned to an owner | Pre-existing failures; investigate before rerunning |

LW-03 and LW-04 touch different files and could run in separate sessions. In a single session, run them in table order.

### 14.5 Phases and exit criteria

- **Phase 0, baseline (LW-00).** Iteration 1 is committed, P-Go passes on the new HEAD, and every finding is confirmed at that commit.
- **Phase A, removal (LW-01–LW-02).** No L-01 item remains, the cutover test is replaced, and every Party test is named for its class.
- **Phase B, consolidation (LW-03–LW-05).** The registry is the only field list, one routine records mutations, and one function decides changed fields. Characterization passes unchanged.
- **Phase C, hardening (LW-06–LW-08).** Party errors are Party types and the exported surface is documented. LW-08 is either done or still waiting on RB-006.
- **Phase D, close (LW-09).** X-Owners and Static pass, §§9–12 and §14.6 reflect the final state, and F-04–F-06 are with their owners.

Across the iteration: no wire, receipt, request-hash or stored-data change outside LW-08, no hand-edited generated file, and no DDL without RB-006.

### 14.6 Execution record

| Workstream | Status | Result | Evidence |
| --- | --- | --- | --- |
| LW-00 | TODO | RB-005 closed. Waiting on the user's authorization. | — |
| LW-01 | TODO | — | — |
| LW-02 | TODO | — | — |
| LW-03 | TODO | — | — |
| LW-04 | TODO | — | — |
| LW-05 | TODO | — | — |
| LW-06 | TODO | — | — |
| LW-07 | TODO | — | — |
| LW-08 | BLOCKED | Waiting on RB-006 | — |
| LW-09 | TODO | — | — |
