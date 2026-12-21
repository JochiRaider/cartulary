# links Module Refactoring Tracker and Handoff

## 1. Scope and Source Posture

**S-04 complete.** The targeted baseline and the expanded tag history checks passed on 2026-12-20. See §8 for the baseline and verification runs. The next tag slice, S-05, requires separate production authorization. The separate reference-read sequence (S-01 → S-03) has yet to start.

| Property | Value |
| --- | --- |
| Repository | `/home/jochi/code/cartulary` |
| Target | `internal/modules/links` |
| Target label | `links`, derived from the final path component and already lowercase kebab case |
| Tracker and sole write in session B | `docs/handoffs/links-module-refactor-tracker.md` |
| Framework read first | [Cartulary Modular Refactor Planning Framework](cartulary_modular_refactor_planning_framework.md) |
| Baseline | `main` at `cafb57c6b901619a50ba28c6cb4565685ea2cea7`, two commits ahead of `origin/main` |
| Sessions | 2026-12-20 UTC. A planned the work, B created this tracker, C ran the S-04 baseline, extended three existing Go tests and updated this handoff. |
| Session C scope | S-04 tests and tracker only. Production, migrations, authored contracts, generated outputs, configuration, harness and UI remain outside scope. |
| Verification posture | Sessions A and B used static inspection and Make discovery. Session C verified five selected rows. No full-owner, generated drift, performance or release claim. |

### Authority and inspected owner documents

1. Adopted subsystem NLSpecs govern their named scopes. [Testing Harness](../testing-harness-nlspec.md) §1 governs execution and accounting. [Reporting](../reporting-subsystem-nlspec.md) §12.1, REQ-RPT-055–056, governs consumption of Core party assignment facts.
2. [Core 00](../spec/00_document_set_status_and_precedence.md) §§1–5.1 allocates primary owners. [Core 01](../spec/01_architecture_storage_and_view_contracts.md) §§2, 3.3, 7.4 and 17.5 covers capabilities, routes, reads and portability. [Core 02](../spec/02_domain_model_schema_and_history.md) REQ-02-066, §§12, 15 and 18, REQ-02-267–269 and REQ-02-273 cover source state, vocabularies, history and merge. [Core 03](../spec/03_workbook_interaction_collaboration_and_workflows.md) governs Workbook interaction, publication and REQ-03-325. [Core 04](../spec/04_security_deployment_and_conformance.md) REQ-04-172 governs reference-read authorization. The relevant acceptance criteria include AC-630–632.
3. Core 05 applies only to claim-bearing timed or fixture-sensitive publication. This tracker makes no such claim.
4. [Domain vocabulary](../domain.md) §§10–11 identifies Links and Tags as a core bounded context. Repository procedure, backend and tooling guidance, and test operations govern implementation support.
5. Live code, SQL, authored contracts, generated projections, tests and routing describe current state. A mapped test does not establish conformance or a passing run.
6. The framework and prior planning session supply planning guidance. [Appendix J](../spec/J_adoption_records.md) records adoption history, including the November 9 Links clarification, December 3 reference read and December 15 malformed bundle row. Current adopted owners take precedence.

No unresolved primary-owner contradiction was found in the inspected clauses. On discovering one, record `BLOCKED: owner contradiction` against the affected decisions and slices, cite both owners and continue independent work. Record implementation or projection drift separately. Preserve observable behavior by default. Any change to it **requires later authorization** and its own owner, migration and characterization review.

### Baseline and scope of inspection

Both sessions found 39 unstaged tracked changes, no staged changes and two untracked UI/UX skill files before tracker creation. Existing changes include repository guidance, inspector, Timeline and browser evidence. Their intent is unknown. Leave them in place. During session B, before any tracker write, the unstaged diff hash changed. File timestamps show concurrent activity in Workbook inspector and browser files. The path list, index, HEAD, untracked file contents and Links hashes were stable. The second snapshot is the comparison point for this write. Reinspect overlapping changes before using UI evidence.

| Comparison evidence before creation | SHA-256 |
| --- | --- |
| Starting `git diff --no-ext-diff --binary` | `618b901a5b395d6ecc19e053d6649343acd1a0aa61ef4b900b11f05745672bc7` |
| Immediately before creation, `git diff --no-ext-diff --binary` | `39dba59e271c15980f04129196cec0db8a4d8b25c9c00a1897c561c501cd8650` |
| `git diff --cached --no-ext-diff --binary` | `e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855` |
| `git ls-files -s` | `e7bc884705f6c26c7aa504348c5df235bb277ae9d08c78c812187f6ea4bf0494` |
| Sorted `sha256sum` listing of all target files using repository-relative paths | `3a512e9bb95949177907703e2a6b4ab9d3a569d1d171dbbd5938d35b6712b591` |
| `.agents/skills/cartulary-ui-ux-refactor/SKILL.md` | `5d14865ec835cc0c339f4601ca07b126082caf92673f29cca949f969c9b2566d` |
| `.agents/skills/cartulary-ui-ux-refactor/agents/openai.yaml` | `1838da8cb181a712ed21426b1460d7079c7aff396d82b169dedaf480cd127160` |

Section 2 inventories every target file. The external Go import scan found 82 files referencing the Links tree, including tests and test support. The following register identifies the principal additional files inspected for behavior or accounting. Braces group filenames under one directory. References to individual functions below identify the inspected portions. The search did not audit every caller end to end.

| Area | Inspected repository sources |
| --- | --- |
| Procedure | `AGENTS.md`, `internal/AGENTS.md`, `tools/AGENTS.md`, `.agents/skills/cartulary-test-ops/{SKILL.md,references/command-recipes.md}` |
| Application under `internal/app/` | `server/runtime_assembly.go`, `workbookassembly/{record_references,evidence_anchors,note_associations,artifacts_capabilities,tasksdecisions_capabilities}.go`, `timelineassembly/{assembly,relationship_adapters}.go`, `timelinefactassembly/links.go`, `entitymergeassembly/{links,reference_scope}.go`, `assessmentassembly/{adapters,projectionfacts/readers}.go` |
| Other assembly under `internal/app/` | `{projectionassembly/catalog,revisionassembly/revisions,incidentportabilityassembly/catalog,recoveryassembly/state_catalog,importassembly/owner_registry}.go`, `reportingassembly/{links,links_test}.go`, `tasksdecisionassembly/{field_references,link_facts,supersession}.go` and corresponding tests, `serverprocess/nonmember_concealment_conformance_test.go` |
| Workbook and source consumers under `internal/modules/` | `workbook/{routes,keyset_list_query,record_references,record_references_integration_test}.go`, `artifacts/{note_reference_presentation,note_associations,note_association_mutation,mutation_collections,mutation_conflict,note_associations_integration_test}.go`, `tasksdecisions/{mutation_collections,mutation_conflicts}.go`, `entities/hostidentity/party_assignments.go` |
| Other modules under `internal/modules/` | `projections/{adapters/adapters,internal/runtime/link_effects}.go`, `revisions/{integration_test,rollback_apply_nonrow}.go`, `assessments/assessments_integration_test.go`, `collaboration/{routes,socket_session,upgrade_admission_integration_test}.go`, `recovery/postgres_integrity.go`, `reporting/exportprovider/source_facts.go`, `savedviews/savedviews_test.go`, `database_migrations/timeline_tag_repair_test.go`, `entities/{merge_unit,merge_route_integration,merge_reference_scope,party_assignment_integration,relationship_contracts_integration}_test.go` |
| Pagination | `internal/platform/pagination/pagination.go` |
| Fixtures and SQL | `internal/testutil/{workbookscenariotest/views,workbooksupport/links_portability,workbooksupport/owners,collaborationsupport/incidentwstest/view_events}.go`, `internal/testutil/appsupport/performancefixture/{assembly,assembly_test,production}.go`, `db/migrations/{00008_revisions,00014_links,00030_timeline_tag_labels,00058_links_tag_label_key}.sql` |
| Contracts and projections | `contracts/{openapi-source/owners/module.workbook/openapi.json,openapi/cartulary.openapi.yaml,protocol-ts/http-operations.v2.json,view-inspector/index.json}`, `internal/gen/openapioperations/catalog_gen.go`, `packages/protocol-ts/src/generated/{http-operation-bindings,view-inspector-registry}.ts`, `packages/view-contracts/src/generated/view-contract-projection.ts` |
| Browser and shell consumers | `apps/web/src/workbook/adapters/createWorkbookRecordReferenceReader.ts`, `apps/web/src/workbook/inspector/{WorkbookInspectorReferencedByRegion.tsx,WorkbookInspectorReferencedByRegion.test.tsx,WorkbookRecordReferenceReadController.ts}`, `apps/web/e2e/{record-references,notes.authoring}.spec.ts` |
| Boundaries and accounting | `tools/{backend_module_boundaries,test_support_inventory,frontend_source_ownership,generated_artifact_policy,execution_topology_manifest,test_catalog_owner}.json`, `contracts/verification/{registry,owners/module.links,release-qualification.v2}.json`, `tools/test_families/{module.links,module.workbook,module.revisions,module.entities,module.records,web.workbook}.json` |
| Commands | `Makefile`, `biome.markdown.json`, `tools/{task_surface_owner,task_surface_manifest}.json`, `tools/task_surface{,.runtime}.generated.mk`, `tools/harness/workspace/admission.{mk,sh}`, `tools/harness/command-surface/command-entry.{sh,mjs}` |

Adjacent implementation outside the selected paths remains unreviewed in depth, including generic bulk/paste execution, pending-save replay, the grid adapter, generic import lifecycle and full recovery orchestration. TODO: open those exact owners and their selectors before widening a slice to them.

## 2. Current-State Repository Inventory

Paths are relative to `internal/modules/links/`. The 57 files comprise 32 production files, 21 test files and four test-support files. There are 31 top-level Go test functions. No files are excluded. H indicates changes could affect authority, storage, authorization or atomicity. M indicates consumer or verification risk. L indicates isolated fixture support. A dash means no direct generated dependency or distinct contract was identified. Named contracts include indirect effects.

### Root production files

| Path | Current responsibility | Exported/public symbols or package surface | Inbound callers | Outbound dependencies | Tests touching it | Generated artifacts or contracts touched | Suspected target owner module | Risk level | Notes |
| --- | --- | --- | --- | --- | --- | --- | --- | --- | --- |
| `association_lookup.go` | Bounded explicit associations and ensure | `AssociationLookup`, `AssociationLink`, `ListAssociationsTx`, `LoadAssociationTx`, `EnsureAssociationTx` | Artifacts Note owner | pgx, link commands | `TestNoteAssociationResource` | Note association API | Links | H | Null field only. Ensure preserves existing provenance. |
| `collection_actions.go` | Admission, validation DTOs and target locks | Record, Party and Tag collection commands, `Validate*CollectionTx`, `CollectionValidationError` | Timeline, Artifacts, Tasks/Decisions, Entities | Records, merged facts, partyassignment | Collection locks, assignments, merged endpoints | Collection actions | Links | H | Borrowed transaction and field-scoped errors |
| `collection_mutations.go` | Scalar sync, collection writes, tag persistence | `CollectionMutationResult`, `SyncFieldReferenceWithMutationValuesTx`, `Apply*CollectionWithMutationValuesTx` | Source facades and adapters | pgx, field helpers, mutationvalue, valuecodec | Store, route, assignment, locks | Mutations and collection payloads | Links | H | Record/Party actions and tag writes have different projection paths |
| `commands.go` | Typed commands and result access | `LinkType`, `LinkProvenance`, `Mutation`, parsers, four commands, `RecordLinkCommandResult.Mutation` | Source owners and assembly | vocabulary, mutationvalue | Store, merge, route | Relationship vocabulary | Links | M | Defensive copies |
| `field_refs.go` | Field-aware link SQL and tombstoning | Private state helpers | Collection writes and sync | pgx, common link state | Store, collection locks | Field-key identity | Links | H | Distinguishes explicit and field-routed bindings |
| `history_projection.go` | Semantic history units | `projectLinkHistory`, `projectTagHistory` (private) | Revision contribution | historycontract | Contribution and route history | History units | Links | H | Distinct evidence-association kind |
| `incident_bundle_source_port.go` | Bundle contribution | `NewIncidentBundleSourcePort` | Incident portability assembly, test support | sourceport, sourcestate | Portability and contribution tests | Bundle v8 | Links | H | Thin owner entrypoint |
| `item_refs.go` | Format and parse opaque references | Record, Party and Tag item refs and parsers, `RecordLinkItemRef` | Source owners, Timeline adapter, reference read | UUID, strings | Item refs, Workbook integration | Item identity | Links | M | Keep item parsing independent of history admission |
| `merge_effects.go` | Merge effect facade | `RepointMergedLinksTx`, `RepointMergedTagsTx`, commands and results | Entity merge assembly | mergeeffects, mutationvalue | Merge, entity and Revisions tests | Merge history | Links | H | Copies mutations and invalidations |
| `projection_dependencies.go` | Bidirectional invalidation scope | `ProjectionDependentsTx` | Entity merge and Revisions assembly | pgx, retained links | Merge and rollback evidence | Projection dependencies | Links | H | Endpoint deletion can hide an existing dependency |
| `projection_mutations.go` | Collect refreshed endpoint IDs | Private `publishProjectionEffectsTx` | Link and collection commands | valuecodec, `ProjectionRows` | Writer overlap, route integration | Projection refresh | Links | H | Both mutation sides, sorted and deduplicated |
| `record_link_commands.go` | Upsert, supersede, tombstone and state conversion | `UpsertLinkCommandTx`, `InsertSupersedesCommandTx`, `TombstoneActiveLinkCommandTx` | Timeline, Evidence, Assessments, Artifacts | pgx, pgtype, valuecodec, mutationvalue | Store, endpoint locks, merged endpoints | Canonical mutations | Links | H | Preserve no-op and metadata patch semantics |
| `record_references.go` | Authorization, eligibility, keyset SQL and page assembly | `RecordReferences.List`, `NewRecordReferences`, DTOs, ports, `RecordReferenceWindow`, `ListRecordReferencesTx`, `RecordReferenceLinkTypes` | Workbook assembly, Artifacts and Projections adapters, plan test | dbport, pgx, envelopes, injected access and owner facts | Reference plan, Workbook integration | `listRecordReferences` | Links | H | Raw windows precede page-level eligibility checks |
| `recovery_state.go` | Recovery contribution | `RecoveryStateContribution` | Recovery assembly | sourcestate, recoverystate | Source state contribution test | Recovery catalog | Links | H | Authoritative and transient inventory |
| `revision_provider_contribution.go` | Register both non-row targets | `RevisionProviderContribution` | Revision assembly | Revisions, revisionprovider, valuecodec | Contribution, history, rollback | Target catalog | Links | H | Validator, references, facets and inverses |
| `store.go` | Construction, endpoint locks, metadata policy and supersession checks | `Store`, `NewStore`, `NewMutationStore`, `NewCoordinatorStore`, `ProjectionRows`, `EndpointUnavailableError`, `IsMergedEndpointTx`, `HasActiveIncomingSupersedesLinkForUpdateTx`, constants | Application assembly, Entities | Records, enveloperead, vocabulary, pgx | Store, locks, merged endpoint | Admission and storage | Links | H | Capability differences matter |

### Facts, assignment and vocabulary

| Path | Current responsibility | Exported/public symbols or package surface | Inbound callers | Outbound dependencies | Tests touching it | Generated artifacts or contracts touched | Suspected target owner module | Risk level | Notes |
| --- | --- | --- | --- | --- | --- | --- | --- | --- | --- |
| `facts/active.go` | Active snapshot reads | `FactReader.LoadIncidentTx`, `LoadRecordTx`, `LoadRecordsTx`, `ActiveFacts`, link/tag facts and `FactReadError` | Timeline, Assessments, Reporting, Tasks/Decisions assembly | Active views, pgx, vocabulary | Store and assembly tests | Snapshot facts | Links | H | Record windows include incoming supersession |
| `facts/field_references.go` | Retained field bindings | `FieldReferenceFact`, `LoadFieldReferencesTx` | Tasks/Decisions assembly | pgx, vocabulary | Field reference adapter tests | Inverse facts | Links | H | Includes endpoint-hidden relations |
| `facts/party_assignments.go` | Assignment hydration | `LoadPartyAssignmentsTx`, `LoadPartyAssignmentsForRecords` | Reporting assembly, Entities | Active view, partyassignment, vocabulary | Assignment and Entities integration | `record_party_assignment.v1` | Links | H | Reject malformed and duplicate state |
| `facts/supersession.go` | Retained supersession | `SupersessionFact`, `LoadRetainedSupersessionTx` | Tasks/Decisions assembly | pgx | Supersession adapter tests | Inverse lifecycle | Links | H | Excludes the relation's own tombstone |
| `facts/tag_labels.go` | Check canonical Timeline labels | `TimelineTagLabelsAreCanonicalTx` | Recovery integrity | fieldnorm, Links SQL view | Migration repair evidence, direct restore coverage TODO: confirm | Restore integrity | Links | M | Includes deleted bindings |
| `partyassignment/fact.go` | Immutable state and equality token | `State`, `Fact`, `NewFact`, `Validate` | Facts reader, Reporting | canonicaljson, UUID, time, SHA-256 | Party assignment facts and Reporting tests | Assignment state projection | Links | H | Preserve exact input and `rpa_` token |
| `partyassignment/fields.go` | Six assignment fields | `Fields`, `Field`, `IsField` | Collections, facts, Entities | strings | Assignment tests | Source field vocabulary | Links | M | Host and Identity by three assignment kinds |
| `vocabulary/vocabulary.go` | Closed tokens | Types, constants, parsers, `String`, `MarshalText` | Root, facts, merge, codec, adapters | fmt | Vocabulary and store tests | Link types and provenance | Links | H | Ten types, five provenances |

### Private implementation packages

| Path | Current responsibility | Exported/public symbols or package surface | Inbound callers | Outbound dependencies | Tests touching it | Generated artifacts or contracts touched | Suspected target owner module | Risk level | Notes |
| --- | --- | --- | --- | --- | --- | --- | --- | --- | --- |
| `internal/mergeeffects/merge_effects.go` | Repoint and deduplicate in SQL | Internal `RepointLinksTx`, `RepointTagsTx`, `LinkDependencies`, commands and results | Root merge facade | pgx, vocabulary, mutationvalue, valuecodec | Merge, Entities and rollback | Merge mutations | Links | H | Retained attribution and pre-move tag targets |
| `internal/mutationvalue/mutation.go` | Mutation grammar and copying | `Value`, `New`, `Copy`, accessors, target and operation constants | Commands, collections, merge | UUID, reflect | Mutation tests | Mutation carrier | Links | H | Recursive isolation on input and output |
| `internal/revisionprovider/provider.go` | Currentness and inverse planning/application | `NewProvider`, `Provider.DescribeTargetsTx`, `ApplyInversesTx`, rollback errors | Revision contribution | Records, rollbackcontract, valuecodec, fieldnorm, pgx | Store, Revisions integration | Non-row rollback | Links | H | Preserve affected records, evidence coupling and write order |
| `internal/revisionprovider/repository.go` | Batch current-state hydration | Private link/tag value loaders | Provider | pgx, pgtype, valuecodec, vocabulary | Store and rollback | Canonical current values | Links | H | Includes deleted state |
| `internal/sourcestate/manifest.go` | Relations, paths and invariant declarations | Private authored manifest and descriptor | Source port and preparation | sourceport | Manifest and contribution tests | v8 descriptor | Links | H | Two relations and three paths |
| `internal/sourcestate/port.go` | Export, staged application, validation and recovery | `NewSourcePort`, `RecoveryStateContribution` | Root contribution functions | sourceport, incidentportability, recoverystate, sqlshape, pgx | Round-trip and isolation tests | Bundle and recovery | Links | H | Actor rebinding and transient validation state |
| `internal/sourcestate/prepare.go` | Strict decoding and staged preparation | Private `prepareImport`, admission and row helpers | Source port | valuecodec, fieldnorm, incidentportability | Preparation and portability tests | NDJSON, attribution and failures | Links | H | Multi-defect precedence |
| `internal/valuecodec/valuecodec.go` | Pure encoding, decoding, identity and transition validation | Builders, decoders, identity parsers, `HistoryRecordReferences`, `ValidateHistoryMutation` | Writes, merge, rollback, portability | vocabulary, standard libraries, UUID | Codec, history, merge and portability | Canonical retained values | Links | H | PostgreSQL dependency forbidden |

### Tests

The named tests are evidence entrypoints. Section 8 maps them to Make selections. Private helpers run under their parent tests.

| Path | Current responsibility | Exported/public symbols or package surface | Inbound callers | Outbound dependencies | Tests touching it | Generated artifacts or contracts touched | Suspected target owner module | Risk level | Notes |
| --- | --- | --- | --- | --- | --- | --- | --- | --- | --- |
| `admission_members_external_test.go` | Decode request fixtures | Private `testMembers`, `testReaderMembers` | Assignment and route tests | strictjson | V-LOCK, V-STORE | Request admission | Links tests | L | Fixture framing |
| `collection_lock_test.go` | Collection locking and refusal | Private `testCollectionTargetLocking` | `TestPartyAssignmentSnapshotSource` | Entities, envelopes, pgx, deadlines | V-LOCK | Target lock semantics | Links tests | H | Record and Party additions |
| `endpoint_lock_test.go` | Endpoint serialization and overlapping writers | Private `testFreshLinkEndpointLocks`, `testLinkProjectionWriterOverlap` and projection probe | Assignment and collection tests | Records, Entities, pgx | V-LOCK | Lock ordering | Links tests | H | Wait and revalidate |
| `export_test.go` | Expose production query to external test package | `RecordReferenceWindowStatementForTest` | Reference plan test | Root SQL and arguments | V-PLAN | Query plan | Links tests | M | Test-only access |
| `internal/mutationvalue/mutation_test.go` | Grammar and copy isolation | `TestMutationRecursivelyIsolatesConstructionAndReaders`, `TestMutationConstructorRejectsInvalidGrammar` | Go harness | mutationvalue | V-MUTATION | Mutation carrier | Links tests | M | Nested maps and slices |
| `internal/sourcestate/manifest_test.go` | Manifest exactness and copying | `TestManifestProjectsExactSourceStateSurfaceAndDefensiveCopies`, `TestManifestRejectsMalformedAuthoringMatrix` | Go harness | sourcestate | V-MANIFEST | Descriptor | Links tests | H | Reject malformed authoring |
| `internal/sourcestate/prepare_test.go` | Strict import, error order, opacity | `TestPrepareImportEnforcesStrictNDJSONAndExactMembers`, `TestValidationPriorityIsFixedAcrossMultipleDefects`, `TestPreparedValueIsOpaqueCopiedAndWrongTypesDoNotPanic` | Go harness | portabilitysupport, sourceport, incidentportability | V-PREPARE | Bundle validation | Links tests | H | Multiple simultaneous defects |
| `internal/valuecodec/valuecodec_test.go` | Shape, negative cases and operation matrix | `TestDecodeRecordMutationValuesRejectLegacyShapes`, `TestDecodeRecordLinkMutationValueStrictNegativeMatrix`, `TestDecodeRecordTagMutationValueStrictNegativeMatrix`, `TestDecodedMutationValuesRetainEveryCanonicalField`, `TestBuildRecordMutationValuesEmitCanonicalFreshMaps`, `TestHistoryMutationOperationMatrix` | Go harness | valuecodec | V-CODEC | History serialization | Links tests | H | S-04 uses literal tag targets for forward and inverse operations |
| `item_refs_test.go` | Literal refs and strict parsing | `TestLinksItemRefsAreCanonical`, `TestLinksItemRefParsingIsStrict` | Go harness | Root item refs | V-ITEM | Item references | Links tests | M | Independent literal expectations |
| `merge_test.go` | Full-tuple deduplication and provenance | `TestMergeDeduplicatesOnlyFullFieldAwareTupleCharacterization` | Go harness | PostgreSQL, fixtures, rollbackcontract | V-STORE | Repoint and inverse | Links tests | H | Retained creator and owner |
| `merged_endpoint_test.go` | Refuse fresh additions and coordinator misuse | `TestFreshLinkAdditionRefusesMergedEntities` | Go harness | Entities, Records, store fixtures | V-MERGED | Admission | Links tests | H | Host and Identity |
| `party_assignment_facts_test.go` | Assignment state, snapshot and lock entrypoint | `TestPartyAssignmentSnapshotSource` | Go harness | Entities, Parties, facts, workbooksupport | V-LOCK | Assignment source | Links tests | H | Runs both lock helper suites |
| `portability_test.go` | Reject unknown link members | `TestLinksIncidentBundleRejectsUnknownLinkMembersBeforeMutation` | Go harness | Source port, PostgreSQL, fixtures | V-STORE | Bundle shape | Links tests | H | Refuse before writes |
| `record_reference_plan_test.go` | Inspect actual SQL plans | `TestRecordReferenceWindowPlanIsSubjectDriven` | Go harness | PostgreSQL, test SQL bridge | V-PLAN | Reference keyset | Links tests | H | Initial and continuation probes |
| `revision_provider_contribution_test.go` | Provider registration and reference projection | `TestRevisionProviderContributionOwnsLinkAndTagHistoryFacet_Unit` | Go harness | Revisions, owner contribution | V-PROVIDER | Association facets | Links tests | H | Both non-row targets |
| `route_projection_history_test.go` | Structured writes and cross-owner route effects | `TestTypedLinksAndTags_Unit`, `TestLinkTagProjectionHistoryQuery_Integration` | Go harness | Timeline, Workbook, server, socket, fixtures | V-STORE, V-ROUTE | HTTP, projection, history and events | Links tests | H | Both selections use services |
| `source_state_contributions_test.go` | Exact source and recovery inventory | `TestSourceStateContributionsRemainExact_Unit` | Go harness | Source and recovery ports | V-STATE | Bundle paths and recovery classes | Links tests | H | Asserts descriptor order |
| `source_state_portability_integration_test.go` | Strict import and validation isolation | `TestLinksSourceStateStrictRoundTripAndAtomicFailure_Integration`, `TestLinksBundleValidationCommitIsolation_Integration` | Go harness | pgx, portabilitysupport | V-STORE, V-BUNDLE | Bundle v8 | Links tests | H | Failure ordering and atomicity |
| `store_test.go` | Active views, validation and inverses | `TestActiveLinksAndTagsViewsV1Contract`, `TestRecordLinkOwnerValidation`, `TestFieldAwareLinkIdentityAndMergeCharacterization` | Go harness | Store fixtures, facts, rollbackcontract | V-ACTIVE, V-STORE | SQL views and mutations | Links tests | H | Includes target identity, wrong-record refusal, inverse order and stale state |
| `test_helpers_test.go` | Collection, SQL, history and canonical assertions | Private row, history and value checks | Root external tests | dbport, SQL, UUID | V-STORE, V-ROUTE, V-ACTIVE | Expected row and history shapes | Links tests | M | Keep expectations independent |
| `vocabulary/vocabulary_test.go` | Exact token round-trips and refusal | `TestLinkVocabularyExactRoundTrips`, `TestLinkVocabularyRejectsNonExactTokens` | Go harness | vocabulary | V-VOCAB | Closed tokens | Links tests | M | Reject malformed spellings |

### Owner-local test support

| Path | Current responsibility | Exported/public symbols or package surface | Inbound callers | Outbound dependencies | Tests touching it | Generated artifacts or contracts touched | Suspected target owner module | Risk level | Notes |
| --- | --- | --- | --- | --- | --- | --- | --- | --- | --- |
| `testsupport/links.go` | Seed, look up and assert links/tags | `LinkFixture`, IDs, `SeedRecordLink`, `SeedRecordTag`, `LookupActiveLink`, `RequireActiveLink` | Entities, Assessments, Revisions, Saved Views and Links tests | dbport, database/sql, sqlshape | Merge, source and integration tests | Fixture IDs | Links test support | M | Direct fixture SQL |
| `testsupport/performancefixture/production.go` | Validate fixture counts and stride | `NewProductionApplication`, `ProductionApplication.ValidateFixtureAssociations` | Performance fixture assembly | dbport | Assembly tests use the application interface. TODO: verify live adapter coverage before movement | Fixture expectations | Links test support | M | Checks stride 20 |
| `testsupport/performancefixture/provider.go` | Provider expectations and receipt | `Provider`, `Application`, `Expectations`, `New`, `Descriptor`, `Apply` | Performance fixture assembly | testutil/performancefixture | `TestClosedAssemblerProducesExactDeterministicRedactedSemantics` | Fixture ownership and counts | Links test support | M | Copies descriptor data |
| `testsupport/portability/roundtrip.go` | Exercise tag-only bundle round trip | `RequireTagExportImportRoundTrip` | Database migration tests | Links port, portabilitysupport, pgxpool | `TestTimelineTagLabelRepair_Integration` | Bundle v8 | Links test support | H | Rolls back test transaction |

## 3. Module Boundary Diagnosis

**Architectural finding.** Links and Tags has a distinct source responsibility. Core 01 REQ-01-004–005 calls for an independently testable logical boundary. Links owns decisions about field-aware identity, endpoint eligibility, provenance, deduplication and historical reconstruction. The current root mixes application coordination and persistence. Its thin contribution functions serve real consumers. Evidence supports selective internal separation, with no decision here to make the current directory permanent.

| Responsibility found | Current location | Correct owner candidate | Keep / move / split / defer | Evidence | Notes |
| --- | --- | --- | --- | --- | --- |
| Typed relationship and tag authority | Commands, store, vocabulary | Links | keep | Core 02 §§12, 18 | Preserve closed vocabulary and field-aware identity |
| SQL and command coordination | Root command, collection and field helpers | Links | defer | REQ-01-649, backend SQL policy | Keep SQL in authorized packages. No evidence for a generic platform store. |
| Reference read orchestration | `RecordReferences.List` | Links | keep | REQ-01-712 and REQ-02-273 | Page eligibility and lookahead belong together |
| Raw keyset window | `record_references.go` | Links private implementation | split | Only root read and plan test call `ListRecordReferencesTx` | Preserve production query in plan probes |
| HTTP and cursor binding | Workbook routes, keyset decoder and assembly | Workbook and platform transport | keep | `handleListRecordReferences` | Composes the read and supplies labels through the projection adapter |
| Note-specific exclusions | `artifacts.NoteReferencePresentations` | Artifacts | keep | REQ-01-675, `noteAssociationBindings` | Withhold only bindings already presented for that Note |
| Relationship invalidation facts | `projection_dependencies.go`, `projection_mutations.go` | Links | keep | Retained SQL and before/after endpoint selection | Source semantics |
| Grid refresh and query execution | Projections adapters and private runtime | Projections | keep | REQ-01-690, `RefreshLinkedRecordsTx` | Owns projection locks, storage and provider refresh |
| Timeline capture and mention decisions | Timeline assembly and source adapters | Timeline, Entities | keep | `linkAdapter`, `mentionLinkAdapter` | Links supplies typed effects. Mention and indicator observations remain distinct under REQ-02-172. |
| Entity merge | Links facade, mergeeffects, entity merge assembly | Links effects, Entities coordination | keep | REQ-02-066, REQ-02-170 | Keep caller change set and retained attribution |
| Party assignment | partyassignment, facts, hostidentity, reporting assembly | Links source, Entities editing, Reporting consumption | keep | REQ-RPT-055–056 | Keep disclosure policy out of source facts |
| Non-row history and inverse semantics | valuecodec, revisionprovider, root contribution | Links | keep | REQ-02-267–269 | Revisions coordinates history, conflicts and rollback |
| Bundle and recovery contributions | sourcestate, root ports | Links | keep | REQ-01-640 and recovery assembly | Incident Bundles and Recovery own their lifecycles |
| Import and tabular workflows | Import registry and source owner commands | Imports, Tasks/Decisions, Artifacts | keep | `taskDecisionImportDependencies` | No generic ingest lifecycle found in Links |
| Evidence anchors and assessment support | Workbook and Assessment assembly | Evidence, Timeline, Assessments, Links | keep | `AttachAnchorTx`, `ApplyInitialAssessmentSupportLinksTx` | Relationship writes stay separate from blob and assessment policy |
| Publication and authorization | Source owners, Incidents, Collaboration | Existing owners | keep | Core 00 allocation, REQ-01-690, socket session | No Links-owned socket or generic ACL |
| Fixtures and query helpers | testsupport and testutil | Links fixtures, shared testutil composition | keep | Test-support inventory | Runtime exclusion is intentional |
| Browser selection, inspector and preferences | Workbook browser, Saved Views | Workbook, Saved Views | keep | REQ-03-325 and browser reader | Reference expansion is in-memory only |
| Grid vendor and selectors | External browser packages | Grid adapter, UI contracts, view contracts | defer | Target import scan and browser consumers | No direct vendor integration or duplicate view-schema engine found here |

## 4. Public Contract and Behavior Freeze Map

Route shorthand uses `R` for `/api/v1/records/{record_id}` and `V` for `/api/v1/incidents/{incident_id}/views/{view_schema_id}`. Section 8 expands the validation IDs. Existing tests describe inspected assertions or adjacent evidence. Characterization entries identify work to preserve or gaps to resolve before the corresponding movement.

| Contract | Current owner | Evidence | Existing tests | Required characterization tests | Refactor risk | Notes |
| --- | --- | --- | --- | --- | --- | --- |
| GET `R/references` (`listRecordReferences`) | Links read, Workbook HTTP | REQ-01-712, `RecordReferences.List`, Workbook route | V-REF, V-PLAN | Equal creation times across pages, omitted continuation limit, cancellation | H | Optional `direction` accepts `incoming` or `outgoing`. Omit for both. Optional `limit` defaults to 100 on the first page and accepts 1–500. A continuation without `limit` inherits the `cursor_token` limit. |
| Membership and ordering | Links | Closed list and `recordReferenceWindowSQL` | V-REF membership and Note subtests | Interleave deleted and withheld counterparts over multiple windows, including trailing exclusions | H | Incoming any field, outgoing null field. Descending creation time then link ID. Only eligible lookahead sets `has_more`. |
| Reference success envelope | Workbook, Links | `RecordReferenceItem`, `RecordReferencesEnvelope`, generated HTTP bindings | V-REF wire items and paging | No count, total, row or version. Check missing base surface and empty items. | H | `data.record_id`, `data.items`, `meta.paging.{limit,has_more,next_cursor}`. Each item has `item_ref`, `direction`, `link_type`, nullable `field_key`, `record_id`, `display_text` and optional `view_schema_id`. |
| Reference admission and errors | Workbook, Incidents, Links | REQ-04-172, `CanReadIncidentTx`, `subjectTx`, keyset decoder | V-REF, server-process nonmember cases | Membership lost after page one, closed incident, administrator without membership | H | Check visibility before decoding the query and reauthorize each page. Preserve 401 `session_required`, concealed 404 `incident_not_found`, 400 `invalid_list_query` or `invalid_pagination_request` with reason ordering. |
| Cursor and effects | Workbook, Links | `decodeRecordReferenceListRequest`, `List`, `describeTx` | V-REF mismatched actor, record, direction and limit | Check incident and order binding. Confirm no source mutation, revision or collaboration effect after success or cancellation. | H | Last emitted `created_at` and `link_id` anchor the cursor even if the scan advances farther. Preserve session sliding on success. |
| Note associations and creation | Artifacts, Workbook, Links | REQ-01-675, `EnsureAssociationTx`, Note presentation | `TestNoteAssociationResource`, V-REF, V-NOTES | Preserve existing provenance, no-op ensure, replay and removal identity | H | GET/POST `/api/v1/records/{note_record_id}/note-associations`, POST `R/linked-notes`. Merged or deleted linked-note source yields the same 409 `record_deleted_use_restore` in the inspected test. |
| View creation, query and patch | Workbook, Timeline and source owners | `routes.go`, test helpers, timeline relationship adapter | V-ROUTE, `TestEntityPartyAssignmentWrites_Integration` | Check item identity, row version, action order, replay and field validation | H | POST `V/rows`, POST `V/query`, PATCH `R`. Preserve `client_txn_id`, `view_schema_id`, `base_row_version`, `changes`, `data.row`, `data.change_set_id` and query `data.rows` where applicable. |
| Bulk, paste, conflicts and save state | Workbook, source owners, Revisions, browser | Operation catalog, Artifacts and Tasks/Decisions conflict adapters | Related collection tests only | TODO: establish exact cross-owner selectors before touching replay, conflict resolution, pending state or batch atomicity | H | POST `V/bulk-mutations`, `V/clipboard-paste`, `R/conflicts/{conflict_token}/resolve`. No Links-owned save controller identified. |
| Supersession | Timeline, Tasks/Decisions, Links | `InsertSupersedesCommandTx`, retained supersession facts, REQ-02-168 | V-STORE, V-LOCK, assembly tests | Preserve same-family admission and superseded destination uniqueness | H | POST `R/supersede`. Timeline and Decision endpoints have owner-specific lifecycle rules. |
| Entity resolution, merge, row and query consequences | Entities, Timeline, Links | REQ-02-066, REQ-02-170, merge adapters and assignment actions | `TestEntityRelationshipContracts_Integration`, V-ENTITY, V-ROLLBACK | Assert repoint, dedupe, survivor identity, version, history, current row facts and rejected replay | H | POST `/api/v1/entity-mentions/{entity_mention_id}/resolve` and `/api/v1/records/{survivor_record_id}/merge`. Preserve Host and Identity assignment ordering. |
| Fresh endpoints and concurrency | Links, Records and Entities | REQ-02-169, REQ-02-273, `validateFreshLinkEndpointsTx` | V-LOCK, V-MERGED | Preserve canonical UUID lock order, post-wait validation and no partial effects | H | Borrowed `FOR NO KEY UPDATE` locks. Merged Host/Identity errors match deleted endpoints. Removal-only work acquires no add-target lock. |
| Collection item identifiers | Links | `item_refs.go` | V-ITEM, V-REF | Round-trip canonical UUIDs and reject malformed, extra or wrong-kind members | H | `record_ref:<record-uuid>`, `party_ref:<party-uuid>`, `record_tag:<record-uuid>:<record-tag-uuid>`. The reference read emits `record_link:<link-uuid>`. |
| Link and tag storage | Links | Migration 00014, `field_refs.go`, `collection_mutations.go` | V-ACTIVE, V-STORE, V-ITEM | Full nullable-field tuple uniqueness, normalized tag coalescing, no-op writes, tombstone identities | H | Directed same-incident distinct endpoints. No independent link row version. |
| Provenance and confidence | Links | REQ-02-177–179, REQ-02-248, REQ-02-066, store and codec | V-VOCAB, V-CODEC, V-STORE | Preserve fresh versus retained admission and original attribution | H | Ordinary manual confidence null. `auto_match` only for entity observation links at 100. Retained import, rollback and system values remain eligible. |
| History, rollback and target IDs | Links, Revisions | REQ-02-267–269, provider and history projectors | V-CODEC, V-STORE, V-PROVIDER, V-ROUTE, V-ROLLBACK | Preserve S-04 literal targets, wrong-record rejection and exact inverse pairs alongside stale and complete-row checks | H | GET `R/history`, POST `R/rollback`. Preserve `history_entry_ref`, `rollback_change_set_id`, immutable earlier history and evidence-association units. |
| Delete and restore dependencies | Revisions, Links, Projections | `ProjectionDependentsTx`, revision assembly, active views | V-ACTIVE, V-ROLLBACK (adjacent) | TODO: confirm direct endpoint-hidden restore refresh evidence before changing dependency reads | H | DELETE `R`, POST `R/restore`. Retained bindings and active views answer different questions. |
| Projection writes | Links input, Projections execution | `publishProjectionEffectsTx`, `RefreshLinkedRecordsTx` | V-LOCK, V-ROUTE | Verify failed refresh propagation, removed endpoints and suppression on no-op | H | Same transaction. Only link mutations feed the hook. Source owners handle tag and complete projection scope. |
| Socket upgrade and publication | Collaboration, source owners | Core 03 collaboration, `socket_session.go`, `route_projection_history_test.go` | `TestIncidentSocketUpgradeAdmissionOrder_Integration`, V-ROUTE | Refused writes and reference reads publish no mutation events | H | GET `/ws/v1/incidents/{incident_id}`. Preserve Origin, session, incident and membership checks, revocation and replay ordering. `record_changed` retains row version, change-set ID and changed keys. |
| Support and attachment links | Assessments, Evidence, Timeline, Links | Support applier and evidence anchor adapter | V-ROUTE, `TestAssessmentsCreateAndProjection` | TODO: confirm anchor and assessment-specific rows before adapter changes | H | Keep Timeline field attachment distinct from null-field anchors. Preserve evidence lifecycle and endpoint-error mapping. |
| Active and retained source facts | Links | `facts/active.go`, `field_references.go`, `supersession.go` | V-STORE, Tasks/Decisions adapter tests | Assert deleted-endpoint distinction and failure propagation | H | Active views require live endpoints. Retained readers exclude the binding's own tombstone. |
| Party assignment and reporting | Links, Entities, Reporting | REQ-RPT-055–056, `partyassignment.NewFact`, reporting assembly | V-LOCK, entity assignment and reporting tests | Preserve version identity, snapshot isolation, duplicate refusal and source provenance | H | Three kinds across Host and Identity. Disclosures stay with Reporting. |
| Portability and recovery | Links, Incident Bundles, Recovery | REQ-01-640, manifest, `prepareImport`, recovery contribution | V-STATE, V-MANIFEST, V-PREPARE, V-BUNDLE, V-STORE | Preserve atomic refusal, actor rebinding, source attribution and scratch invalidation | H | Bundle v8 `data/record_links.ndjson`, `data/tags.ndjson`, `data/record_tags.ndjson`. Middle file is validation data. Two authoritative and three transient tables. |
| HTTP, inspector and view projections | Workbook contract owners | OpenAPI source and output, generated operation catalog, HTTP bindings, inspector registry and view projection | V-REF, V-WEB | Check generated drift if authored inputs change | M | `relationships.referenced_by` uses `record_references`. No new view or pivot. |
| Inspector and UI selectors | Workbook browser, UI and view contracts | REQ-03-325, reader, controller and component | V-WEB, V-BROWSER, V-NOTES | Keep collapsed region quiet, abort stale requests, explicit next page and focus continuity | H | 25 per request, 100 retained, 250 ms stable selection. Explicit refresh for stale results. No subscription. |
| Saved views, preference and grid boundaries | Saved Views, Workbook, grid adapter | REQ-03-325, browser reader and Saved Views fixture | V-WEB, V-BROWSER, adjacent Saved Views tests | Confirm no expansion persistence or URL state if browser changes | M | No direct grid vendor API in target. Preserve existing selectors and item navigation. |
| Test-util query and mutation fixtures | Links test support, shared testutil | `workbookscenariotest/views.go`, `workbooksupport/links_portability.go`, fixture assembly | Route, migration and assembly evidence | Preserve row parsing, rollback isolation, seed counts and receipts | M | Test mutation SQL carries no production permission |
| Harness and release accounting | Testing Harness | Owner registry, family manifest and `relationships.tags` obligation | §8 row map | Check selectors and affected verification IDs if tests move | H | No phase label controls runtime or acceptance |

Workbook validates query syntax and encoding, duplicate members, pagination aliases, unknown members, direction, limit and finally the cursor, in that order. Preserve `details.reason_code`. An actor or route mismatch returns `invalid_cursor_token`. A different query binding returns `cursor_query_mismatch`. An invalid keyset position returns `invalid_cursor_token`. See `decodeKeysetListQuery` and the V-REF query and cursor subtests.

The reference list admits `references_record`, `supported_by`, `references_artifact`, `attached_evidence`, `derived_from` and `supersedes`. It excludes `observed_on_host`, `observed_as_identity`, `references_indicator`, `merged_into`, mentions and indicator observations. A Note also excludes null-field bindings presented by its own association route. Preserve superseded counterparts, omit deleted counterparts and use the repointed survivor after merge.

The canonical retained shapes contain 14 link members and 10 tag members. Link history uses the bare stable link UUID. Listing items use `record_link:<uuid>`. Tag history uses `record_tag:<record-uuid>:<record-tag-uuid>`. Creation addresses the after record, patch and delete address the before record, and an inverse retains the original target. The current codec checks the restored side for rollback. Preserve these distinctions when reducing duplicate formatting.

## 5. Coupling and Boundary Findings

| Finding | Evidence | Risk | Classification | Proposed owner | Required planning action |
| --- | --- | --- | --- | --- | --- |
| F-001. Composite tag history target construction is repeated | `collection_mutations.go` (`newRecordTagMutation`), mergeeffects and valuecodec (`recordTagTargetID`), revisionprovider (`matchesRecordTagTargetID`) | H, identity drift | `should_fix` | Links valuecodec | Share the pure history formatter. Retain the operation-specific choice of record ID and independent expected strings. |
| F-002. Raw SQL and page orchestration share a file | `record_references.go` contains window SQL, scans, transaction lifetime and authorization | M, accidental change to page boundaries | `should_fix` | Links | Separate the persistence implementation within the existing root package |
| F-003. Raw window methods bypass page eligibility by design | Search found `RecordReferences.List` and `record_reference_plan_test.go` calling `ListRecordReferencesTx`. No caller found for `RecordReferenceLinkTypes`. | H, future misuse | `should_fix` | Links | Recheck callers before reducing visibility. No existing external authorization bypass established. |
| F-004. One concrete store exposes several capability combinations | `NewMutationStore` requires rows and merged facts. `NewStore` relies on caller projection scope. `NewCoordinatorStore` supplies neither. | H, accidental omission of effects | `defer` | Links and assembly | Map method-level consumers first. Preserve the negative coordinator test. |
| F-005. Tag SQL and reference orchestration share a file | `collection_mutations.go` | M, incidental coupling | `defer` | Links | Separate only with a demonstrated maintenance benefit |
| F-006. Source owners use direct PostgreSQL | `links-source-tables` policy, root, facts, mergeeffects, revisionprovider and sourcestate | H, accidental permission expansion | `intentional/no_action` | Links | Keep exact SQL grants and Records-owned envelope admission. Moving to a child package confers no implicit grant. |
| F-007. Production platform imports | dbport, fieldnorm, canonicaljson, recoverystate, sqlshape | M, infrastructure coupling | `intentional/no_action` | Existing platform owners | Keep business decisions in Links and valuecodec free of pgx. Preserve retired-declaration guards. |
| F-008. Writes can synchronously refresh linked rows | `publishProjectionEffectsTx` and injected `ProjectionRows` | H, partial effects | `intentional/no_action` | Links and Projections | Preserve transaction boundaries and error propagation. Do not introduce a second refresh for caller-composed writes. |
| F-009. Active and retained reads differ | `facts/active.go`, `field_references.go`, `supersession.go`, `projection_dependencies.go` | H, lost inverse dependencies | `intentional/no_action` | Links | Preserve each read's tombstone and endpoint predicates |
| F-010. Membership checked in two places | Workbook visibility check then `CanReadIncidentTx` within the read transaction | H, concealment or revocation regression | `intentional/no_action` | Incidents, Workbook and Links | Preserve both ordering and per-page checks |
| F-011. Assignment editing and validation cross owners | `hostidentity/party_assignments.go` prelocks additions then applies actions in order | H, membership and retained identity | `intentional/no_action` | Entities and Links | Never regroup ordered actions into one adds-first command |
| F-012. External generated contracts are sensitive to shape changes | Workbook OpenAPI and inspector inputs, Go/TypeScript projections | H, wire drift | `intentional/no_action` | Contract owners | No regeneration planned. Human review of authored inputs precedes any authorized generator changes. |
| F-013. Lock evidence is easy to miss | Assignment snapshot test calls both lock helpers | M, verification omission | `should_fix` | Links verification planning | Retain V-LOCK in selection guidance. No test redistribution proposed. |
| F-014. SQL fixtures and testutil imports exist in test support | `tools/test_support_inventory.json` excludes `links/testsupport` from runtime | M, leakage | `intentional/no_action` | Links test support | Keep runtime exclusion, local SQL fixtures and shared composition separate |
| F-015. Relevant tests span owner manifests | V-REF, V-ROLLBACK and V-BROWSER live outside `module.links` | H, missing evidence | `should_fix` | Verification planning | Preserve the cross-owner selections in §8 |
| F-016. Browser evidence overlaps local changes | Inspector region and adjacent Timeline files in starting Git status | M, stale evidence | `defer` | Workbook frontend | Revalidate overlapping sources before claiming frontend readiness |
| F-017. Framework catalog understates current Links ownership | REQ-01-712, assignment facts, history providers, source and recovery ports | M, unjustified relocation | `intentional/no_action` | Links | Retain semantic contributions. The generic service template alone does not justify another facade. |
| F-018. Markdown lint can rewrite unrelated files | `tools/task_surface.generated.mk` invokes Biome `--write` over the repository and `spec-trace.mjs --mode fix` | H, scope violation if invoked | `must_fix` | Documentation execution planning | Addressed for this session by skipping the incompatible target and documenting the exception. No tooling change requested. |

The target scan found no production testutil imports, grid vendor imports, standalone HTTP or socket registration, or second view-schema engine. The framework's generic module catalog omits several current source contributions. Its broad validation examples are optional under local targeted-check guidance. Fixture names and test suffixes are unreliable selectors. For example, `TestTypedLinksAndTags_Unit` runs under a store-backed integration row.

## 6. Refactor Workstreams

These IDs follow the target-specific planning request. They condense the framework's longer graph. The prerequisites define the graph, and the successor column is its inverse. Each checkpoint states the exit condition. Frontend behavior is a consumer constraint without a frontend implementation workstream.

| Workflow ID | Name | Class: root/chain/parallel | Required previous workflows | Required subsequent workflows | Goal | Files likely involved | Validation | Handoff checkpoint |
| --- | --- | --- | --- | --- | --- | --- | --- | --- |
| WF-00 | Session and source bootstrap | root | None | WF-01 | Establish target and authorization | Framework, guidance, tracker | Compare Git and prior content | §1 records baseline and sole write |
| WF-01 | Target inventory | chain | WF-00 | WF-02, WF-04 | Inspect all Links files and relevant callers | Target tree, composition | Recursive listing against §2 | 57 distinct paths accounted for |
| WF-02 | Contract-owner mapping | chain | WF-01 | WF-03, WF-05 | Identify owners and observable surfaces | Core, NLSpecs, route handlers, contracts | Compare clauses and source | Every §4 risk has an owner |
| WF-03 | Characterization gap analysis | parallel | WF-02 | WF-06 | Locate actual evidence and missing cases | Links, Workbook and Revisions tests | Review assertions and selectors | Each risky slice names its test gate |
| WF-04 | Coupling scan | parallel | WF-01 | WF-05 | Separate legitimate capabilities from leaks | Imports, SQL, assembly, policies | Compare callers and grants | Each §5 finding classified |
| WF-05 | Ownership and facade plan | chain | WF-02, WF-04 | WF-06 | Bound the proposed API changes | Reference window and history codec | Review owner and consumer interfaces | Candidate private and retained surfaces explicit |
| WF-06 | Slice sequencing | chain | WF-03, WF-05 | WF-07 | Define two independent sequences | §7 source and test groups | Check entry gates and rollback | Every slice has a binary stop condition |
| WF-07 | Harness and accounting plan | chain | WF-06 | WF-08 | Map selectors and evidence obligations | Family manifests, verification registry | Reconcile Make inputs and rows | §8 selections resolve or carry an explicit TODO |
| WF-08 | Validation and handoff | chain | WF-07 | None | Publish this planning artifact | Tracker only | Inspect structure and compare content baseline | Tracker is the sole addition, with current handoff and verification disclosure |

## 7. Proposed Refactor Slice Plan

S-04 is complete. The remaining slices require separate authorization. Each preserves observable behavior. No owner-document, contract, migration or generated-output changes are expected. The reference sequence can proceed independently. Section 8 gives the commands and the S-04 checkpoint.

| Slice ID | Depends on | Intended change | Files/packages likely involved | Contract risks | Tests to add or preserve | Validation command | Rollback note | Completion criterion |
| --- | --- | --- | --- | --- | --- | --- | --- | --- |
| S-01 | WF-08, authorization, RB-003 baseline | Characterize reference paging and current access before moving code | `workbook/record_references_integration_test.go`, Links read tests | Concealment, ties, eligibility, cancellation | Retain V-REF and V-PLAN. Cover equal timestamps, excluded tails, continuation without limit, membership loss between pages, closed incident, administrator-only denial, cancellation and no write effects where missing. | V-REF, V-PLAN | Revert only added characterization work | Each case has named passing evidence or S-02 stays blocked |
| S-02 | S-01 | Separate window SQL, argument binding and row scan into a private implementation file within package `links`. Keep eligibility, transaction and effective limit in `RecordReferences.List`. | `record_references.go`, same-package window implementation, `export_test.go`, `record_reference_plan_test.go` | SQL order, limit plus one, query plan and last emitted cursor | Preserve actual production SQL plan probes and reference route behavior | V-PLAN, V-REF, V-BOUND | Recombine the file split without touching storage | Same SQL, results, authorization and plan behavior. No new package or policy grant. |
| S-03 | S-02, fresh caller scan | Narrow raw production window visibility. Preserve test-only access to the actual query and first-window execution. Retire the exported membership accessor only if still unused. | Links read, window implementation and plan test bridge | Internal caller breakage or exposing unfiltered facts | Keep `RecordReferenceFact` and peer presentation ports used by Artifacts. Preserve paging and plan assertions. | V-PLAN, V-REF, V-BOUND | Restore only affected Go visibility and test access | Production page consumers still use `List`. No unresolved caller or duplicated SQL. Stop if a new external consumer appears. |
| S-04 | WF-08, session C authorization and §8 baseline | `DONE` — Establish independent literal tag history targets across operations | `internal/valuecodec/valuecodec_test.go`, `store_test.go`, `revisions/integration_test.go` | Selecting the wrong side during repoint or inverse | Extended the operation matrix and store and merge tests. Preserved item references and loser-addressed patch/delete assertions. | V-CODEC, V-ITEM, V-STORE, V-ROLLBACK plus V-ROUTE | Revert only the S-04 assertions and test setup | Met. Each operation has a passing expectation independent of the formatter. |
| S-05 | S-04, RB-003 | Consolidate history target formatting and comparisons in the existing pure codec. Keep the side selection with each operation. Leave public collection parsing and mutation admission unchanged. | `collection_mutations.go`, `internal/valuecodec`, `internal/mergeeffects`, `internal/revisionprovider` | Serialized targets, merge ownership, stale state and inverse application | Preserve literal cases, route history, merge and rollback. Keep UUID and malformed-target rejection behavior. | V-CODEC, V-ITEM, V-STORE, V-ROUTE, V-ROLLBACK, V-ENTITY, V-BOUND | Restore prior formatting sites as one change. No history or data rewrite. | One Links history formatter serves these paths, with byte-identical targets and unchanged error outcomes |
| S-06 | S-03, S-05 | Check obsolete helpers, consumers, imports and verification reachability | Changed Links files and affected accounting declarations | Orphaned tests, new permissions, generated drift | Reuse compatible evidence. Recheck changed behavior only. | V-BOUND and affected §8 commands. V-CATALOG only on routing changes. | Revert isolated cleanup, retaining verified slices | No unused transitional path, changed public contract, orphan selector or out-of-scope diff |

Checkpoint before each risky movement with the current baseline, selected row results and exact expected diff. If characterization exposes a behavioral discrepancy, stop that slice and record the observed outcome, governing clause, migration implications and authorization needed. Do not freeze a known nonconformance into a structural change. Broader store redesign, schema changes, reverse-link materialization, UI changes and test ownership redistribution stay deferred or outside scope.

## 8. Validation Plan

Run future selections from the repository root. “Yes” is the recommended baseline for the named sequence before movement. Conditional checks apply only to the affected behavior. No product verification ran in either planning session. Make discovery and manifest inspection establish command availability only.

| Validation layer | Command | Scope | Required before implementation? | Notes |
| --- | --- | --- | --- | --- |
| Discovery | `make task-guide OWNER=module.links DETAIL=rows` | Recheck current row identities | Yes, at implementation restart | Repeat discovery for affected peer owners. The installed command entry has a harness runtime prerequisite, so this session used the manifests. |
| Unit V-CODEC | `make test-slice OWNER=module.links ROWS=module.links.unit.canonical_valuecodec_is_pure_and_exact_9181a7cf12` | Canonical shapes and operation matrix | Yes, tags | Preserve negative cases |
| Unit V-ITEM | `make test-slice OWNER=module.links ROWS=module.links.unit.links_item_refs_are_canonical_ade3870b93` | Item identity | Yes, tags | Independent literals |
| Unit V-MUTATION | `make test-slice OWNER=module.links ROWS=module.links.unit.immutable_mutation_value_isolated_96e35c81c9` | Defensive copying | No | If mutation carrier changes |
| Unit V-VOCAB | `make test-slice OWNER=module.links ROWS=module.links.unit.closed_vocabulary_exact_round_trips_3b5f179c21` | Exact tokens | No | If vocabulary changes |
| Unit V-PROVIDER | `make test-slice OWNER=module.links ROWS=module.links.unit.links_revision_contribution_owns_current_target_08116fb575` | History association and references | No | If contribution changes |
| Unit V-STATE | `make test-slice OWNER=module.links ROWS=module.links.unit.source_state_contributions_remain_exact_8d3f67c521` | Descriptor and recovery | No | If state inventory changes |
| Unit V-MANIFEST | `make test-slice OWNER=module.links ROWS=module.links.unit.source_state_manifest_is_immutable_and_exact_2e516fd3a4` | Manifest | No | If authored source declaration changes |
| Unit V-PREPARE | `make test-slice OWNER=module.links ROWS=module.links.unit.strict_portability_preparation_fails_closed_8617ab9352` | Strict preparation | No | If admission changes |
| Integration V-STORE | `make test-slice OWNER=module.links ROWS=module.links.store.typed_links_and_tags_persist_as_structured_rows_8daeea1ad1` | Field identity, merge, portability and writes | Yes, tags | Includes `TestTypedLinksAndTags_Unit` |
| Integration V-ACTIVE | `make test-slice OWNER=module.links ROWS=module.links.integration.active_links_and_tags_views_v1_contract_eaf4aac3b7` | Active views and admission | No | `relationships.tags` evidence |
| Integration V-LOCK | `make test-slice OWNER=module.links ROWS=module.links.integration.party_assignment_source_facts_preserve_snapshot_963c86bbbb` | Assignment facts and locks | No | Includes collection and endpoint writer tests |
| Integration V-MERGED | `make test-slice OWNER=module.links ROWS=module.links.integration.a_fresh_link_addition_refuses_a_merged_host_or_i_1c16e39c8d` | Merged endpoints | No | If fresh admission changes |
| Integration V-ROUTE | `make test-slice OWNER=module.links ROWS=module.links.integration.link_and_tag_mutations_atomically_update_project_03f8283906` | Query, projection, history, rollback and socket | Yes, tags | `relationships.tags` evidence |
| Integration V-PLAN | `make test-slice OWNER=module.links ROWS=module.links.integration.the_record_reference_window_is_answered_from_sub_b44ac64863` | Subject-index plan | Yes, references | PostgreSQL initial and continuation plans |
| Integration V-REF | `make test-slice OWNER=module.workbook ROWS=module.workbook.integration.the_record_reference_read_conceals_every_unreada_6f161ff921,module.workbook.integration.the_record_reference_read_lists_exactly_its_memb_902cc4e76d` | Workbook reference route | Yes, references | `TestRecordReferencesConcealmentAndMergedCounterparts` and `TestRecordReferencesMembershipOrderAndPaging` |
| Integration V-ROLLBACK | `make test-slice OWNER=module.revisions ROWS=module.revisions.integration.merge_aware_change_set_rollback_restores_survivo_130bd55b07` | Merge tag targets and inverse | Yes, tags | `TestMergeChangeSetRollback_Integration` checks original addresses and exact inverse pairs |
| Integration V-ENTITY | `make test-slice OWNER=module.entities ROWS=module.entities.integration.the_explicit_merge_route_repoints_live_fan_out_p_0ec76e8044` | Entity merge route | No | Use for S-05 merge producer change |
| Integration V-BUNDLE | `make test-slice OWNER=module.links ROWS=module.links.store.bundle_validation_commit_isolation` | Transaction-local validation state | No | If bundle handling changes |
| E2E/browser V-NOTES | `make test-slice OWNER=module.links ROWS=module.links.browser.the_notes_tab_supports_browser_visible_creation_ae6bdcc2da` | Linked Note creation | No | Notes exposure |
| E2E/browser V-BROWSER | `make test-slice OWNER=module.workbook ROWS=module.workbook.browser.referenced_by_is_reached_by_keyboard_and_its_ins_9e38f0b32d,module.workbook.browser.referenced_by_reads_nothing_while_collapsed_acro_aa78c687f5` | Reference request discipline, keyboard and focus | No | For browser-visible risk |
| Frontend unit V-WEB | `make test-slice OWNER=web.workbook ROWS=web.workbook.regression.the_referenced_by_region_reads_only_when_expande_947340fce6` | Reference component and controller | No | Recheck concurrent edits |
| Import-boundary/static V-BOUND | `make lint CHECK=backend-boundary` | Imports, capabilities, SQL and retired declarations | Yes, structural movement | Same checker operation as `module.records.architecture.boundary` |
| Generated drift | `make source-check CHECK=generated` | Affected projections | No | If generated inputs change, update authored inputs and use `make generate` under separate authority |
| Schema | `make source-check CHECK=schema` | Structured contracts | No | Only when relevant |
| Accounting V-CATALOG | `make source-check CHECK=catalog` | Test routing | No | Only on catalog changes |
| Full check | `make check` | Developer verification gate | No | Broaden only for a concrete uncovered risk or explicit request |
| Comprehensive | `make ci` | CI portfolio | No | No release claim here |
| Documentation | `make lint-markdown` | Repository-wide authored Markdown | No | **Skipped** under the tracker-only write restriction. The target exposes no file selector and runs two fixers. |

### Evidence accounting and failure handling

The `module.links` manifest has 16 active rows, comprising eight unit, seven integration (including store rows) and one browser. The verification contract declares `behavior_contract`, `source_contracts` and `incident_portability` under `module.links.verification`. The `relationships.tags` release obligation names V-ROUTE and V-ACTIVE. Preserve their identities and coverage. Test catalog and release assignments do not confer production ownership.

For an authorized test invocation, use a fresh explicit `CARTULARY_TEST_RUN_ID` and retain the native session, exact selection, source baseline, run root, summary and owning exit code. The default results parent is `.cartulary/test-results`. Inspect broad expansion before selection. Distinguish product failures from configuration, harness and infrastructure failures. Diagnose before retrying, reuse compatible checks and stop once the affected behavior is covered. A new top-level test needs an admitted selector. Prefer subcases of existing tests where they express the same behavior.

Sessions A and B skipped the repository-wide Markdown fixer under the original tracker-only write scope. Session C used targeted verification for mixed test and documentation work. No Markdown lint or generated drift pass is claimed.

### S-04 checkpoint, session C

Core 02 §15, REQ-02-268 and REQ-02-269, requires the tag target to identify the record and tag together. The operation determines which record supplies the address. Session C extended three existing tests without adding selectors or changing runtime behavior.

| Test file and entry point | Evidence added |
| --- | --- |
| `internal/modules/links/internal/valuecodec/valuecodec_test.go` · `TestHistoryMutationOperationMatrix` | Fixed literal targets cover create on the after record, move on the before record, delete and all three inverse operations. A move and its rollback share the original address. The matrix rejects the opposite side, wrong record, wrong tag UUID and bare UUID. |
| `internal/modules/links/store_test.go` · `TestFieldAwareLinkIdentityAndMergeCharacterization` | The expected target comes from the fixture record and the created tag value, independently of the item parser. Create and delete emit the same target. An inverse with the wrong record fails with `ErrTargetNotReversible`. The stale and noncanonical label cases remain in place. |
| `internal/modules/revisions/integration_test.go` · `TestMergeChangeSetRollback_Integration` | The moved and deduplicated tags keep the losing record's address. Each has one matching rollback mutation with the original JSON values reversed exactly. |

V-CODEC, V-ITEM, V-STORE and V-ROLLBACK are the S-04 selections. V-ROUTE adds the §8 tag baseline for persisted create and rollback history. Both passes used the same selection. The parent directory for each run is `.cartulary/test-results/`. Each run contains `run-manifest.json`, `plan.json`, `run-summary.json`, `target-summaries/test-slice.json`, row and unit results, `cleanup-results.json` and `retained-secret-scan.json`. Use fresh IDs for future runs.

| Stage | Exact invocation | Run ID | Native session | Go results | Make result |
| --- | --- | --- | --- | --- | --- |
| Baseline | `CARTULARY_TEST_RUN_ID=links-s04-baseline-links-20261220-1457 CARTULARY_OUTPUT_MODE=ci make test-slice OWNER=module.links ROWS=module.links.unit.canonical_valuecodec_is_pure_and_exact_9181a7cf12,module.links.unit.links_item_refs_are_canonical_ade3870b93,module.links.store.typed_links_and_tags_persist_as_structured_rows_8daeea1ad1,module.links.integration.link_and_tag_mutations_atomically_update_project_03f8283906` | `links-s04-baseline-links-20261220-1457` | 96043 | Replayed 4 Go rows | PASS, exit 0 |
| Baseline | `CARTULARY_TEST_RUN_ID=links-s04-baseline-revisions-20261220-1457 CARTULARY_OUTPUT_MODE=ci make test-slice OWNER=module.revisions ROWS=module.revisions.integration.merge_aware_change_set_rollback_restores_survivo_130bd55b07` | `links-s04-baseline-revisions-20261220-1457` | 61177 | Replayed 1 Go row | PASS, exit 0 |
| After edits | `CARTULARY_TEST_RUN_ID=links-s04-verify-links-20261220-1459 CARTULARY_OUTPUT_MODE=ci make test-slice OWNER=module.links ROWS=module.links.unit.canonical_valuecodec_is_pure_and_exact_9181a7cf12,module.links.unit.links_item_refs_are_canonical_ade3870b93,module.links.store.typed_links_and_tags_persist_as_structured_rows_8daeea1ad1,module.links.integration.link_and_tag_mutations_atomically_update_project_03f8283906` | `links-s04-verify-links-20261220-1459` | 27297 | Executed 4 Go rows | PASS, exit 0 |
| After edits | `CARTULARY_TEST_RUN_ID=links-s04-verify-revisions-20261220-1459 CARTULARY_OUTPUT_MODE=ci make test-slice OWNER=module.revisions ROWS=module.revisions.integration.merge_aware_change_set_rollback_restores_survivo_130bd55b07` | `links-s04-verify-revisions-20261220-1459` | 82503 | Executed 1 Go row | PASS, exit 0 |

All four commands used normal cache mode with the read boundary enforced. All selected rows passed. Cleanup completed and the retained-secret scans passed. The baseline reused compatible Go results. After the edits, the five selected items appeared in `items_run` across the two verification runs. Each command also reported two service preparation units outside the Go result cache.

| Source comparison at `cafb57c6b901619a50ba28c6cb4565685ea2cea7` | SHA-256 |
| --- | --- |
| Initial tracker content, matching session B | `ee52e724a506ce583c463def1aeb0cbc8e410855de087bb01e4f2c06d8686176` |
| Pre-existing unstaged binary diff, excluding the three S-04 paths | `773a3cc95ac18f54c32e7c4d2baa936f708a0953fffc081b4a4d44b03ee80422` |
| Both baseline manifests, dirty source | `54539965823cfa4d8bc23522f05bb567aed9b117c38e197a17c20053170197cb` |
| Both verification manifests, dirty source | `49a6dd5eef93764465b0f35c7bbf742a0aa5d0813ccac64b08b3bac0ed6ac707` |
| S-04 three-file test diff, `git diff --no-ext-diff --binary` restricted to the paths above | `f6d6bb732e40ad2e48c70f0226bcc19960ef01ab731dda954443e8a70d50ba41` |
| Sorted Links file checksum listing after S-04, same method as §1 | `1a1a543263c6a9df55686542bd68e87761f973ffb6732441abaf0ef1f09dab43` |

Session C began with 46 unstaged tracked files, the untracked tracker and the two untracked skill files from §1. These changes predated S-04. The Links tree initially matched the §1 digest. The index, unrelated diff and skill file contents stayed unchanged. The target still has 57 files and 31 top-level Go tests.

## 9. Top-Level Work Tracker

`DONE` in a planning row refers only to the stated planning artifact. T-014 covers the authorized test changes. All remaining implementation tasks require separate authorization.

| ID | Work item | Workstream | Status | Depends on | Evidence or artifact | Exit condition |
| --- | --- | --- | --- | --- | --- | --- |
| T-001 | Establish Links target, source hierarchy and baseline | WF-00 | `DONE` | None | §1 | Scope and prior worktree recorded |
| T-002 | Create tracker at authorized path | WF-00 | `DONE` | T-001 | This file | Tracker present, prior absence recorded |
| T-003 | Inventory target files | WF-01 | `DONE` | T-001 | §2 | All 57 files accounted for |
| T-004 | Establish relationship source ownership | WF-02 | `DONE` | T-003 | §3 | Owner boundaries identified |
| T-005 | Map references, security and browser consequences | WF-02 | `DONE` | T-003 | §4 | Route-to-consumer chain identified |
| T-006 | Map mutations, merge, history, projection and portability | WF-02 | `DONE` | T-003 | §4 | Risks mapped to test posture |
| T-007 | Identify characterization gaps | WF-03 | `DONE` | T-004, T-005, T-006 | §§4, 7 | Gaps linked to movement |
| T-008 | Classify coupling and framework differences | WF-04 | `DONE` | T-003 | §5 | Findings have dispositions |
| T-009 | Define ownership candidates | WF-05 | `DONE` | T-004, T-008 | §§3, 5 | Retained and candidate-private boundaries named |
| T-010 | Sequence tag and reference work | WF-06 | `DONE` | T-007, T-009 | §7 | Dependencies and rollback specified |
| T-011 | Map Make checks to owners and selectors | WF-07 | `DONE` | T-010 | §8 | Relevant selections identified |
| T-012 | Reconcile tracker and repository scope | WF-08 | `DONE` | T-002, T-011 | §§1, 10, 12 | Tracker is the sole introduced change |
| T-013 | Record documentation check disposition | WF-08 | `DONE` | T-002 | F-018 and §8 | Skipped target and reason documented |
| T-014 | Establish tag target characterization | WF-03 | `DONE` | T-012, session C authorization | S-04, §8 run records | Literal targets, negative cases and retained merge inverses pass |
| T-015 | Consolidate tag history formatting | WF-05 | `TODO` | T-014, RB-003 | S-05 | Target and rollback evidence passes |
| T-016 | Establish reference characterization | WF-03 | `TODO` | T-012, later authorization | S-01 | Access, paging and side-effect evidence passes |
| T-017 | Separate and narrow raw reference access | WF-05 | `TODO` | T-016 | S-02, S-03 | Read facade and query results equivalent |
| T-018 | Reassess store capability modes | WF-05 | `DEFERRED` | T-009 | F-004 | Caller analysis justifies a separate decision |
| T-019 | Frontend or grid refactor | WF-05 | `DROPPED` | T-005 | §3 | No target-owned frontend responsibility found |
| T-020 | Review residual paths and evidence reachability | WF-08 | `TODO` | T-015, T-017 | S-06 | No unintended changes to surfaces or accounting |

## 10. Session Handoff Log

Times are UTC on 2026-12-20. Session A was the read-only planning pass. Session B created this tracker. The only file written in B was `docs/handoffs/links-module-refactor-tracker.md`. Paths in the tables identify inspected sources unless explicitly marked written. Sessions A and B ran no product tests, generation, migrations, service operations or release workflows. Session C ran the targeted checks in §8 and edited only the three tests listed there and this tracker.

### Scope and authority

| Time | Agent/session | Current state | Files inspected or touched | Commands run | Result | Blockers | Next action |
| --- | --- | --- | --- | --- | --- | --- | --- |
| 02:20–02:26 | Codex A | Baseline captured | Framework, AGENTS chain, Core, Appendix J, domain, NLSpecs | `cat`, `sed`, `rg`, Git status and revision inspection | Target present, tracker absent | RB-001 at the time | Recheck before creation |
| 02:33 | Codex B | Documentation authorized | Framework first, guidance, target, tracker path | `pwd`, `date -u`, `git rev-parse`, `git --no-optional-locks status`, `git diff`, `git ls-files`, `sha256sum` | Starting tracked and untracked baseline matched A | None for tracker creation | Preserve unrelated edits |
| 14:56 | Codex C | S-04 tests and tracker authorized | Framework, tracker, root and backend guidance, test-ops skill, Core 02 §§12 and 15, domain vocabulary | `git --no-optional-locks status`, `git rev-parse HEAD`, `git diff`, `git ls-files`, `find`, `sha256sum` | Starting tracker and Links digests match B. §8 records the pre-existing changes by count and digest. | None for S-04 | Preserve all unrelated changes |

### Backend module boundary

| Time | Agent/session | Current state | Files inspected or touched | Commands run | Result | Blockers | Next action |
| --- | --- | --- | --- | --- | --- | --- | --- |
| 02:20–02:26 | Codex A | All files inventoried | §2 and application, source and database files in §1 | `find`, `wc`, `cat`, `sed`, `awk`, `rg`, `git ls-files` | Source boundary justified, two candidate sequences | Separate implementation authorization | Review S-04 first |
| 02:33–02:37 | Codex B | Caller and target recheck | Links tree, root constructors, raw windows, codec, merge and inverse consumers | `find`, `rg`, `sed`, read-only Python source inspection | 57 files and 82 external Go import matches. | RB-003 | Recheck consumers before changing visibility |
| 14:57–14:59 | Codex C | S-04 test changes complete | Edited the three §8 tests. Read collection mutations, mergeeffects, valuecodec, revisionprovider, Revisions `rollback_apply_nonrow.go`, item and route tests, test helpers and migration 00008. | `rg`, `sed`, `git diff --check` | Original target survives the move and its inverse. No production edits. | RB-003 for S-05 | Keep the test literals independent of any shared formatter |

### Frontend module boundary

| Time | Agent/session | Current state | Files inspected or touched | Commands run | Result | Blockers | Next action |
| --- | --- | --- | --- | --- | --- | --- | --- |
| 02:20–02:26 | Codex A | Consumer impact identified | Browser reader, controller, inspector, component and browser tests | `cat`, `sed`, `rg` | Expansion and request behavior recorded | Local inspector edits | Preserve current user work |
| 02:33–02:41 | Codex B | Concurrent activity before tracker creation | Existing inspector and Timeline diff, browser test paths | Git content comparison, `stat` | Changed unstaged content, same path list. No UI edits by this session. | None for planning | Revalidate overlapping sources if browser evidence is needed |
| 15:01 | Codex C | Frontend unchanged | Existing Workbook changes in working tree | Git diff comparison | No frontend or browser changes needed for S-04 | None for S-04 | Recheck UI evidence only if scope expands |

### Contract and codegen

| Time | Agent/session | Current state | Files inspected or touched | Commands run | Result | Blockers | Next action |
| --- | --- | --- | --- | --- | --- | --- | --- |
| 02:20–02:26 | Codex A | Contract chain mapped | Workbook OpenAPI, inspector inputs, generated Go/TS projections, policy and topology | `rg`, `sed`, `head` | No generation planned. Drift unknown. | None for planning | Preserve all wire contracts |
| 02:37–02:39 | Codex B | Route paths and target grammar rechecked | Go operation catalog, codec, mutation producers, source descriptor | `sed`, `rg` | Reference and merge routes, exact entity mention parameter and tag identity recorded | None for planning | Recheck authored inputs if scope changes |
| 14:57–14:59 | Codex C | REQ-02-268–269 characterized | Core 02, codec, store and merge integration test changes in §8 | Source inspection and §8 checks | No contract, generation or routing changes | None for S-04 | Preserve exact serialized targets in S-05 |

### Tests and harness

| Time | Agent/session | Current state | Files inspected or touched | Commands run | Result | Blockers | Next action |
| --- | --- | --- | --- | --- | --- | --- | --- |
| 02:20–02:26 | Codex A | Static selection map | Test sources, family manifests, verification contracts, Make entrypoints | `make help ALL=1`, file inspection | Make discovery succeeded. No test baseline. | RB-002, RB-003 | Verify current selections before movement |
| 02:33–02:39 | Codex B | Documentation check disposition recorded | Make recipes, Biome configuration, manifests, test sources | `make help ALL=1`, `sed`, `rg` | No tracker-only lint option. Repository-wide fixers skipped. | RB-003 for implementation | Use targeted §8 checks in a later authorized task |
| 14:56–14:59 | Codex C | Baseline and verification passed | `tools/test_families/{module.links,module.revisions}.json`, §8 tests and run artifacts | `make help ALL=1`, `make task-guide OWNER=module.links DETAIL=rows`, `make task-guide OWNER=module.revisions DETAIL=rows`, four §8 `make test-slice` commands, `jq` | Five rows replayed before editing and five executed after editing. All Make exits 0. | None for S-04 | Recheck source compatibility before reuse |

### Security and authorization

| Time | Agent/session | Current state | Files inspected or touched | Commands run | Result | Blockers | Next action |
| --- | --- | --- | --- | --- | --- | --- | --- |
| 02:20–02:26 | Codex A | Read and write boundaries mapped | Workbook handler and assembly, Links read, socket session, Core 01, 02 and 04 | `cat`, `sed`, `rg` | Concealment, endpoint admission and publication separated | RB-004 | Characterize continuation access |
| 02:33–02:37 | Codex B | Rechecked read consumers | Reference window, assembly and route tests | `sed`, `rg` | Raw access scope distinguished from authorized page facade | RB-004 | Complete S-01 before S-02 |
| 14:58–14:59 | Codex C | Incorrect record address rejected | Edited Links store and codec tests, inspected revision provider | §8 V-STORE and V-CODEC | Inverse validation refused the mismatched record. No changes to membership, reference reads or route authorization. | RB-004 remains separate | Keep S-01 as the prerequisite for read changes |

### Open risks and next session

| Time | Agent/session | Current state | Files inspected or touched | Commands run | Result | Blockers | Next action |
| --- | --- | --- | --- | --- | --- | --- | --- |
| 02:26 | Codex A | Proposed content only | §1–2 evidence, no writes | `git diff --binary`, `git ls-files`, `sha256sum` | Baseline unchanged | RB-001, RB-002 at that time | Create tracker in write-enabled session |
| 02:41–02:43 | Codex B | WF-00 through WF-08 documented | Wrote only this tracker. Inspected keyset decoder, pagination, item references and row manifests. | Exclusive file creation, `python3 -B` read-only inspection, Git and content comparisons | 57 inventory paths, 23 active row IDs, seven handoff tables and acyclic dependencies checked. No production changes. RB-001 closed by creation, RB-002 disposition documented through F-018. | RB-003 and RB-004 apply to future work | Obtain implementation authority and start T-014, or use T-016 for the independent read sequence |
| 15:01 | Codex C | S-04 and T-014 complete | Updated this tracker and the three test files in §8 | `git diff --check`, Git and SHA-256 comparisons, read-only table inspection | No product implementation, configuration or harness edits. No S-04 blockers. | RB-003 for production, RB-004 for read movement | S-05 is next for tags after separate authorization and source revalidation |

### Restart procedure

1. Start with `git --no-optional-locks status --short --branch --untracked-files=all`. Recheck HEAD, index, tracked diff, untracked content and the tracker contents against the previous session. Reconcile concurrent edits and preserve IDs and history.
2. Read changed guidance, governing clauses, target files, affected callers and verification surfaces before reusing findings. Recheck the target file count and applicable scope.
3. Confirm authorization for the specific slice. Use §8 discovery and select its minimum sufficient checks. Record exact runs and artifacts, then append new workstream entries without replacing earlier sessions.
4. Compare final content and index state with that session's baseline. Report unexpected changes without reverting other work.

## 11. Open Questions and Blockers

The original creation restriction (RB-001) ended in session B. The broad Markdown fixer issue (RB-002) is recorded as a skipped check, with no current blocker to documentation. Only the following items affect safe future implementation.

| ID | Question or blocker | Why it matters | Needed authority or evidence | Current status |
| --- | --- | --- | --- | --- |
| RB-003 | Production work remains unauthorized. The S-04 test gate is satisfied. | A future change to the formatter or reference read needs its own scope and compatible baseline | Obtain authorization for the selected slice. Revalidate §8 evidence against the current source, including V-BOUND before structural movement. | `TODO` |
| RB-004 | `BLOCKED: missing characterization` for S-02 and S-03 | A page can cross hidden rows, a membership change or an ordering tie | Resolve the S-01 cases with existing or new evidence, especially revoked access between pages, equal timestamps and excluded tails | `BLOCKED` |

## 12. Binary Completion Criteria

AC-01 through AC-14 record planning completion as of session B. AC-15 records the separate S-04 checkpoint. Product acceptance and production authorization remain separate.

| ID | Criterion | Result |
| --- | --- | --- |
| AC-01 | Exact target, safe label and output path specified | PASS |
| AC-02 | Local framework inspected first | PASS |
| AC-03 | Every target file inventoried exactly once | PASS, 57 of 57 |
| AC-04 | Module diagnosis grounded in responsibilities and authority | PASS, §3 |
| AC-05 | Each discovered contract risk has an owner and test posture | PASS, §4 including explicit evidence gaps |
| AC-06 | Every workflow has prerequisites, successors and a binary exit | PASS, §6 |
| AC-07 | All proposed slices preserve behavior and identify gates, rollback and completion | PASS, §7 |
| AC-08 | Validation commands are discovered and conditional scope is explicit | PASS, §8 |
| AC-09 | Framework differences and owner contradictions accounted for | PASS, §5. No unresolved primary-owner contradiction found. |
| AC-10 | Work tracker and handoff enable resumption after baseline revalidation | PASS, §§9–11 |
| AC-11 | Tracker exists at the requested path | PASS |
| AC-12 | Documentation verification disposition recorded | PASS, incompatible lint skipped |
| AC-13 | No persistent repository changes introduced outside the tracker | PASS, baseline comparison |
| AC-14 | Production implementation, test edits, generation and harness changes excluded | PASS in sessions A and B |
| AC-15 | S-04 has independent tag target expectations, passing targeted evidence and no production changes | PASS in session C, §8 |
