# links Module Refactoring Tracker and Handoff

## 1. Current State

**Status at session E close, 2026-12-21 UTC.** Sessions A to E are complete. Session D is committed on `main` as `09fb9a40c`, and the session E plan as `15b509d94`. At this handoff, session E's code, test, policy and tracker changes are uncommitted in the working tree. SP-1 awaits approval by name.

**Module.** `internal/modules/links` owns record links and record tags. The public packages are:

- the root `links`: writes, the record-reference read, merge coordination, and the history, bundle and recovery contributions;
- `facts`: read-only source facts for other owners;
- `vocabulary`: the closed link type and provenance vocabularies;
- `partyassignment`: assignment fields and facts.

Private packages under `internal/` hold the canonical history codec (`valuecodec`), the history entry (`mutationvalue`), merge repointing (`mergeeffects`), rollback (`revisionprovider`) and bundle and recovery state (`sourcestate`). Every package has a package comment that states its ownership.

**Production readiness, as §14 defines it.**

| Property | State | Evidence |
| --- | --- | --- |
| Every Links-owned guarantee has evidence that fails when the guarantee breaks | Met for the mapped guarantees. §4 lists the characterization a change to an untouched contract needs first. | S-10; §8 V-RESTORE, V-TAGLABEL, V-SUPPORT, V-ANCHOR |
| One public name per concept | Met | S-11, S-13 |
| No exported symbol exists only for its own package | Met | S-14 and S-18 export scans |
| Boundary policy states invariants, not history | Met. Four structural Links rules remain. | S-12; §8 V-BOUND, V-CHECKER |
| Construction fails in one documented way | Met. Every constructor returns an error. | S-15 |
| Ownership and invariants are readable from the code | Met. Package and API doc comments are in place. | S-16 |

**Open items.**

| Item | State | Where |
| --- | --- | --- |
| SP-1, the proposed AC-631 clause (G-23) | Awaits approval by name. No adopted line changes until then. | §11, §13.4 |
| F-030: `ValidateTagCollectionTx` takes a transaction it never reads | Deferred to a later iteration | §5 |
| Characterization preconditions, including bulk, paste, conflicts and save state | Required before a change to the named contracts | §4 |
| Owners next to Links that no session reviewed in depth | Generic bulk and paste execution, pending-save replay, the grid adapter, the generic import lifecycle and full recovery orchestration. Open them and their selectors before widening a slice to them. | §1A |

**Reading order.** Read §2 for the inventory, §4 for contracts, §5 for standing findings, §8 for validation selections, and §11 for the open question and the restart procedure. The part after the History heading records sessions A to E. Its sections keep their numbers, so references such as §13.5 and §14.6 still resolve.

## 2. Current-State Repository Inventory

Paths are relative to `internal/modules/links/`. After session E, the 60 files comprise 34 production files, 22 test files and four test-support files. There are 32 top-level Go test functions. Session D added `coordinator.go`, `record_reference_window.go` and `record_references_test.go`. Session E added no file and removed five empty, untracked directories. Every Links package now has a package comment. No files are excluded. H indicates changes could affect authority, storage, authorization or atomicity. M indicates consumer or verification risk. L indicates isolated fixture support. A dash means no direct generated dependency or distinct contract was identified. Named contracts include indirect effects.

### Root production files

| Path | Current responsibility | Exported/public symbols or package surface | Inbound callers | Outbound dependencies | Tests touching it | Generated artifacts or contracts touched | Suspected target owner module | Risk level | Notes |
| --- | --- | --- | --- | --- | --- | --- | --- | --- | --- |
| `association_lookup.go` | Bounded explicit associations and ensure | `AssociationLookup`, `AssociationLink`, `ListAssociationsTx`, `LoadAssociationTx`, `EnsureAssociationTx` | Artifacts Note owner | pgx, link commands | `TestNoteAssociationResource` | Note association API | Links | H | Null field only. Ensure preserves existing provenance. |
| `collection_actions.go` | Admission, validation DTOs and target locks | Record, Party and Tag collection commands, `Validate*CollectionTx`, `CollectionValidationError` | Timeline, Artifacts, Tasks/Decisions, Entities | Records, merged facts, partyassignment | Collection locks, assignments, merged endpoints | Collection actions | Links | H | Borrowed transaction and field-scoped errors |
| `collection_mutations.go` | Scalar sync, collection writes, tag persistence | `CollectionMutationResult`, `SyncFieldReferenceTx`, `Apply*CollectionTx` | Source facades and adapters | pgx, field helpers, mutationvalue, valuecodec | Store, route, assignment, locks | Mutations and collection payloads | Links | H | Record/Party actions and tag writes have different projection paths. The tag create and delete constructors each name the record their operation addresses. |
| `commands.go` | Typed commands and result access | `Mutation`, four commands typed with `vocabulary.LinkType` and `vocabulary.LinkProvenance`, `RecordLinkCommandResult.Mutation` | Source owners and assembly | vocabulary, mutationvalue | Store, merge, route | Relationship vocabulary | Links | M | Defensive copies |
| `coordinator.go` | Merge repointing and projection-dependency capability | `Coordinator`, `NewCoordinator` | Entity merge and Revisions assembly | None; its methods live in `merge_effects.go` and `projection_dependencies.go` | Merge, Entities and Revisions tests | Merge history and projection dependencies | Links | H | Holds no merged facts and has no write method |
| `field_refs.go` | Field-aware link SQL and tombstoning | Private state helpers | Collection writes and sync | pgx, common link state | Store, collection locks | Field-key identity | Links | H | Distinguishes explicit and field-routed bindings |
| `history_projection.go` | Semantic history units | `projectLinkHistory`, `projectTagHistory` (private) | Revision contribution | historycontract | Contribution and route history | History units | Links | H | Distinct evidence-association kind |
| `incident_bundle_source_port.go` | Bundle contribution | `NewIncidentBundleSourcePort` | Incident portability assembly, test support | sourceport, sourcestate | Portability and contribution tests | Bundle v8 | Links | H | Thin owner entrypoint |
| `item_refs.go` | Format and parse opaque references | Record, Party and Tag item refs and parsers; private `recordLinkItemRef` | Source owners, Timeline adapter, reference read | UUID, strings | Item refs, Workbook integration | Item identity | Links | M | Keep item parsing independent of history admission |
| `merge_effects.go` | Merge effect facade | `Coordinator.RepointMergedLinksTx`, `Coordinator.RepointMergedTagsTx`, commands and results | Entity merge assembly | mergeeffects, mutationvalue | Merge, entity and Revisions tests | Merge history | Links | H | Copies mutations and invalidations |
| `projection_dependencies.go` | Bidirectional invalidation scope | `Coordinator.ProjectionDependentsTx` | Entity merge and Revisions assembly | pgx, retained links | Merge and rollback evidence | Projection dependencies | Links | H | Endpoint deletion can hide an existing dependency |
| `projection_mutations.go` | Collect refreshed endpoint IDs | Private `publishProjectionEffectsTx` | Link and collection commands | valuecodec, `ProjectionRows` | Writer overlap, route integration | Projection refresh | Links | H | Both mutation sides, sorted and deduplicated |
| `record_link_commands.go` | Upsert, supersede, tombstone and state conversion | `UpsertLinkCommandTx`, `InsertSupersedesCommandTx`, `TombstoneActiveLinkCommandTx` | Timeline, Evidence, Assessments, Artifacts | pgx, pgtype, valuecodec, mutationvalue | Store, endpoint locks, merged endpoints | Canonical mutations | Links | H | Preserve no-op and metadata patch semantics |
| `record_reference_window.go` | One bounded keyset window: SQL, arguments and row scan | Private `recordReferenceWindow`, `listRecordReferenceWindowTx` | `RecordReferences.List`, plan test through `export_test.go` | pgx | Reference plan, cancellation, Workbook integration | `listRecordReferences` | Links | H | Unfiltered by design, so only `List` reads a window |
| `record_references.go` | Authorization, eligibility, window loop and page assembly | `RecordReferences.List`, `NewRecordReferences`, DTOs, ports, `RecordReferenceFact` | Workbook assembly, Artifacts and Projections adapters | dbport, pgx, envelopes, injected access and owner facts | Reference plan, cancellation, Workbook integration | `listRecordReferences` | Links | H | Each page re-derives authorization and eligibility. A failed read returns a zero page. |
| `recovery_state.go` | Recovery contribution | `RecoveryStateContribution` | Recovery assembly | sourcestate, recoverystate | Source state contribution test | Recovery catalog | Links | H | Authoritative and transient inventory |
| `revision_provider_contribution.go` | Register both non-row targets | `RevisionProviderContribution` | Revision assembly | Revisions, revisionprovider, valuecodec | Contribution, history, rollback | Target catalog | Links | H | Validator, references, facets and inverses |
| `store.go` | Construction, endpoint locks, metadata policy and supersession checks | `Store`, `MergedEntityFacts`, `NewStore` and `NewMutationStore` (both return errors), `ProjectionRows`, `EndpointRole` and its constants, `EndpointUnavailableError`, `IsMergedEndpointTx`, `HasActiveIncomingSupersedesLinkForUpdateTx` | Application assembly, Entities | Records, enveloperead, vocabulary, pgx | Store, locks, merged endpoint | Admission and storage | Links | H | Both writer modes refuse absent merged facts with an error |

### Facts, assignment and vocabulary

| Path | Current responsibility | Exported/public symbols or package surface | Inbound callers | Outbound dependencies | Tests touching it | Generated artifacts or contracts touched | Suspected target owner module | Risk level | Notes |
| --- | --- | --- | --- | --- | --- | --- | --- | --- | --- |
| `facts/active.go` | Active snapshot reads | `FactReader.LoadIncidentTx`, `LoadRecordTx`, `LoadRecordsTx`, `ActiveFacts`, link/tag facts and `FactReadError` | Timeline, Assessments, Reporting, Tasks/Decisions assembly | Active views, pgx, vocabulary | Store and assembly tests | Snapshot facts | Links | H | Record windows include incoming supersession |
| `facts/field_references.go` | Retained field bindings | `FieldReferenceFact`, `LoadFieldReferencesTx` | Tasks/Decisions assembly | pgx, vocabulary | Field reference adapter tests | Inverse facts | Links | H | Includes endpoint-hidden relations |
| `facts/party_assignments.go` | Assignment hydration | `LoadPartyAssignmentsTx`, `LoadPartyAssignmentsForRecords` | Reporting assembly, Entities | Active view, partyassignment, vocabulary | Assignment and Entities integration | `record_party_assignment.v1` | Links | H | Reject malformed and duplicate state |
| `facts/supersession.go` | Retained supersession | `SupersessionFact`, `LoadRetainedSupersessionTx` | Tasks/Decisions assembly | pgx | Supersession adapter tests | Inverse lifecycle | Links | H | Excludes the relation's own tombstone |
| `facts/tag_labels.go` | Check canonical Timeline labels | `TimelineTagLabelsAreCanonicalTx` | Recovery integrity | fieldnorm, Links SQL view | Migration repair evidence, V-TAGLABEL | Restore integrity | Links | M | Includes deleted bindings |
| `partyassignment/fact.go` | Immutable state and equality token | `State`, `Fact`, `NewFact`, `Validate` | Facts reader, Reporting | canonicaljson, UUID, time, SHA-256 | Party assignment facts and Reporting tests | Assignment state projection | Links | H | Preserve exact input and `rpa_` token |
| `partyassignment/fields.go` | Six assignment fields | `Fields`, `Field`, `IsField` | Collections, facts, Entities | strings | Assignment tests | Source field vocabulary | Links | M | Host and Identity by three assignment kinds |
| `vocabulary/vocabulary.go` | Closed tokens | Types, constants, parsers, `String`, `MarshalText` | Root, facts, merge, codec, adapters | fmt | Vocabulary and store tests | Link types and provenance | Links | H | Ten types, five provenances |

### Private implementation packages

| Path | Current responsibility | Exported/public symbols or package surface | Inbound callers | Outbound dependencies | Tests touching it | Generated artifacts or contracts touched | Suspected target owner module | Risk level | Notes |
| --- | --- | --- | --- | --- | --- | --- | --- | --- | --- |
| `internal/mergeeffects/merge_effects.go` | Repoint and deduplicate in SQL | Internal `RepointLinksTx`, `RepointTagsTx`, `LinkDependencies`, commands and results | Root merge facade | pgx, vocabulary, mutationvalue, valuecodec | Merge, Entities and rollback | Merge mutations | Links | H | Retained attribution and pre-move tag targets |
| `internal/mutationvalue/mutation.go` | Mutation grammar and copying | `Value`, `New`, `Copy`, accessors, target and operation constants | Commands, collections, merge | UUID, reflect, valuecodec | Mutation tests | Mutation carrier | Links | H | Recursive isolation on input and output. Targets must match the canonical grammar. |
| `internal/revisionprovider/provider.go` | Currentness and inverse planning/application | `NewProvider`, `Provider.DescribeTargetsTx`, `ApplyInversesTx`; returns the `rollbackcontract` errors directly | Revision contribution | Records, rollbackcontract, valuecodec, fieldnorm, pgx | Store, Revisions integration | Non-row rollback | Links | H | Preserve affected records, evidence coupling and write order |
| `internal/revisionprovider/repository.go` | Batch current-state hydration | Private link/tag value loaders | Provider | pgx, pgtype, valuecodec, vocabulary | Store and rollback | Canonical current values | Links | H | Includes deleted state |
| `internal/sourcestate/manifest.go` | Relations, paths and invariant declarations | Private authored manifest and descriptor | Source port and preparation | sourceport | Manifest and contribution tests | v8 descriptor | Links | H | Two relations and three paths |
| `internal/sourcestate/port.go` | Export, staged application, validation and recovery | `NewSourcePort`, `RecoveryStateContribution` | Root contribution functions | sourceport, incidentportability, recoverystate, sqlshape, pgx | Round-trip and isolation tests | Bundle and recovery | Links | H | Actor rebinding and transient validation state |
| `internal/sourcestate/prepare.go` | Strict decoding and staged preparation | Private `prepareImport`, admission and row helpers | Source port | valuecodec, fieldnorm, incidentportability | Preparation and portability tests | NDJSON, attribution and failures | Links | H | Multi-defect precedence |
| `internal/valuecodec/valuecodec.go` | Pure encoding, decoding, identity and transition validation | Builders, decoders, `RecordTagTargetID`, `ParseRecordTagTargetID`, `HistoryRecordReferences`, `ValidateHistoryMutation`; private identity parsers | Writes, merge, rollback, portability, mutation carrier | vocabulary, standard libraries, UUID | Codec, history, merge and portability | Canonical retained values | Links | H | PostgreSQL dependency forbidden. Sole encoder and parser of the tag history target. |

### Tests

The named tests are evidence entrypoints. Section 8 maps them to Make selections. Private helpers run under their parent tests.

| Path | Current responsibility | Exported/public symbols or package surface | Inbound callers | Outbound dependencies | Tests touching it | Generated artifacts or contracts touched | Suspected target owner module | Risk level | Notes |
| --- | --- | --- | --- | --- | --- | --- | --- | --- | --- |
| `admission_members_external_test.go` | Decode request fixtures | Private `testMembers`, `testReaderMembers` | Assignment and route tests | strictjson | V-LOCK, V-STORE | Request admission | Links tests | L | Fixture framing |
| `collection_lock_test.go` | Collection locking and refusal | Private `testCollectionTargetLocking` | `TestPartyAssignmentSnapshotSource` | Entities, envelopes, pgx, deadlines | V-LOCK | Target lock semantics | Links tests | H | Record and Party additions |
| `endpoint_lock_test.go` | Endpoint serialization and overlapping writers | Private `testFreshLinkEndpointLocks`, `testLinkProjectionWriterOverlap` and projection probe | Assignment and collection tests | Records, Entities, pgx | V-LOCK | Lock ordering | Links tests | H | Wait and revalidate |
| `export_test.go` | Expose the private window to the external test package | `RecordReferenceWindowForTest`, `ListRecordReferenceWindowForTest`, `RecordReferenceWindowStatementForTest` | Reference plan test | Root window SQL, arguments and execution | V-PLAN | Query plan | Links tests | M | Test-only access |
| `internal/mutationvalue/mutation_test.go` | Grammar and copy isolation | `TestMutationRecursivelyIsolatesConstructionAndReaders`, `TestMutationConstructorRejectsInvalidGrammar` | Go harness | mutationvalue | V-MUTATION | Mutation carrier | Links tests | M | Nested maps and slices |
| `internal/sourcestate/manifest_test.go` | Manifest exactness and copying | `TestManifestProjectsExactSourceStateSurfaceAndDefensiveCopies`, `TestManifestRejectsMalformedAuthoringMatrix` | Go harness | sourcestate | V-MANIFEST | Descriptor | Links tests | H | Reject malformed authoring |
| `internal/sourcestate/prepare_test.go` | Strict import, error order, opacity | `TestPrepareImportEnforcesStrictNDJSONAndExactMembers`, `TestValidationPriorityIsFixedAcrossMultipleDefects`, `TestPreparedValueIsOpaqueCopiedAndWrongTypesDoNotPanic` | Go harness | portabilitysupport, sourceport, incidentportability | V-PREPARE | Bundle validation | Links tests | H | Multiple simultaneous defects |
| `internal/valuecodec/valuecodec_test.go` | Shape, negative cases and operation matrix | `TestDecodeRecordMutationValuesRejectLegacyShapes`, `TestDecodeRecordLinkMutationValueStrictNegativeMatrix`, `TestDecodeRecordTagMutationValueStrictNegativeMatrix`, `TestDecodedMutationValuesRetainEveryCanonicalField`, `TestBuildRecordMutationValuesEmitCanonicalFreshMaps`, `TestHistoryMutationOperationMatrix` | Go harness | valuecodec | V-CODEC | History serialization | Links tests | H | S-04 uses literal tag targets for forward and inverse operations |
| `item_refs_test.go` | Literal refs and strict parsing | `TestLinksItemRefsAreCanonical`, `TestLinksItemRefParsingIsStrict` | Go harness | Root item refs | V-ITEM | Item references | Links tests | M | Independent literal expectations |
| `merge_test.go` | Full-tuple deduplication and provenance | `TestMergeDeduplicatesOnlyFullFieldAwareTupleCharacterization` | Go harness | PostgreSQL, fixtures, rollbackcontract | V-STORE | Repoint and inverse | Links tests | H | Retained creator and owner |
| `merged_endpoint_test.go` | Refuse fresh additions and stores without merged facts | `TestFreshLinkAdditionRefusesMergedEntities` | Go harness | Entities, Records, store fixtures | V-MERGED | Admission | Links tests | H | Host and Identity |
| `party_assignment_facts_test.go` | Assignment state, snapshot and lock entrypoint | `TestPartyAssignmentSnapshotSource` | Go harness | Entities, Parties, facts, workbooksupport | V-LOCK | Assignment source | Links tests | H | Runs both lock helper suites |
| `portability_test.go` | Reject unknown link members | `TestLinksIncidentBundleRejectsUnknownLinkMembersBeforeMutation` | Go harness | Source port, PostgreSQL, fixtures | V-STORE | Bundle shape | Links tests | H | Refuse before writes |
| `record_reference_plan_test.go` | Inspect actual SQL plans | `TestRecordReferenceWindowPlanIsSubjectDriven` | Go harness | PostgreSQL, test SQL bridge | V-PLAN | Reference keyset | Links tests | H | Initial and continuation probes |
| `record_references_test.go` | Cancellation of the reference read | `TestRecordReferenceReadStopsAtCancellation` | Go harness | PostgreSQL, storesupport, access and counterpart probes | V-CANCEL | Reference read | Links tests | H | Three cancellation points, each returning a zero page |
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

## 4. Public Contract and Behavior Freeze Map

Route shorthand uses `R` for `/api/v1/records/{record_id}` and `V` for `/api/v1/incidents/{incident_id}/views/{view_schema_id}`. Section 8 expands the validation IDs. Existing tests describe inspected assertions or adjacent evidence. The characterization column says what evidence already covers, marked "Covered", and what a change to that contract must preserve or characterize first. No slice has yet needed to change a contract whose entry is still a precondition (G-12).

| Contract | Current owner | Evidence | Existing tests | Characterization: covered, or required before a change | Refactor risk | Notes |
| --- | --- | --- | --- | --- | --- | --- |
| GET `R/references` (`listRecordReferences`) | Links read, Workbook HTTP | REQ-01-712, `RecordReferences.List`, Workbook route | V-REF, V-PLAN, V-CANCEL | Covered by S-01: equal creation times across pages and a continuation without `limit` (V-REF), and cancellation (V-CANCEL), which since S-02 also returns no page | H | Optional `direction` accepts `incoming` or `outgoing`. Omit for both. Optional `limit` defaults to 100 on the first page and accepts 1–500. A continuation without `limit` inherits the `cursor_token` limit. |
| Membership and ordering | Links | Closed list and `recordReferenceWindowSQL` | V-REF membership and Note subtests | Covered by S-01: deleted counterparts across several scan windows on two pages, with a trailing run. Required before a change: withheld Note bindings across several windows. | H | Incoming any field, outgoing null field. Descending creation time then link ID. Only eligible lookahead sets `has_more`. |
| Reference success envelope | Workbook, Links | `RecordReferenceItem`, `RecordReferencesEnvelope`, generated HTTP bindings | V-REF wire items and paging | No count, total, row or version. Check missing base surface and empty items. | H | `data.record_id`, `data.items`, `meta.paging.{limit,has_more,next_cursor}`. Each item has `item_ref`, `direction`, `link_type`, nullable `field_key`, `record_id`, `display_text` and optional `view_schema_id`. |
| Reference admission and errors | Workbook, Incidents, Links | REQ-04-172, `CanReadIncidentTx`, `subjectTx`, keyset decoder | V-REF, server-process nonmember cases | Covered by S-01: membership lost after page one, a closed incident, and a deployment administrator without membership | H | Check visibility before decoding the query and reauthorize each page. Preserve 401 `session_required`, concealed 404 `incident_not_found`, 400 `invalid_list_query` or `invalid_pagination_request` with reason ordering. |
| Cursor and effects | Workbook, Links | `decodeRecordReferenceListRequest`, `List`, `describeTx` | V-REF mismatched actor, record, direction and limit | Covered by S-01: a successful page walk changes no link, record, change set, change-set mutation, revision or collaboration intent. Required before a change: the cursor's incident and order binding, and no effect after cancellation. | H | Last emitted `created_at` and `link_id` anchor the cursor even if the scan advances farther. Preserve session sliding on success. |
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
| Delete and restore dependencies | Revisions, Links, Projections | `ProjectionDependentsTx`, revision assembly, active views | V-RESTORE, V-ACTIVE, V-ROLLBACK | V-RESTORE asserts that restoring a deleted endpoint refreshes the counterpart the deletion hid, and fails when the dependency read requires live endpoints (S-10) | H | DELETE `R`, POST `R/restore`. Retained bindings and active views answer different questions. |
| Projection writes | Links input, Projections execution | `publishProjectionEffectsTx`, `RefreshLinkedRecordsTx` | V-LOCK, V-ROUTE | Verify failed refresh propagation, removed endpoints and suppression on no-op | H | Same transaction. Only link mutations feed the hook. Source owners handle tag and complete projection scope. |
| Socket upgrade and publication | Collaboration, source owners | Core 03 collaboration, `socket_session.go`, `route_projection_history_test.go` | `TestIncidentSocketUpgradeAdmissionOrder_Integration`, V-ROUTE | Refused writes and reference reads publish no mutation events | H | GET `/ws/v1/incidents/{incident_id}`. Preserve Origin, session, incident and membership checks, revocation and replay ordering. `record_changed` retains row version, change-set ID and changed keys. |
| Support and attachment links | Assessments, Evidence, Timeline, Links | Support applier and evidence anchor adapter | V-SUPPORT, V-ANCHOR, V-ROUTE | V-SUPPORT fails when the applier writes no `supported_by` link. V-ANCHOR fails when a non-Timeline anchor gets a link of another type (S-10). | H | Keep Timeline field attachment distinct from null-field anchors. Preserve evidence lifecycle and endpoint-error mapping. |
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

This table holds the standing and open findings. Resolved findings are in §5A, with the slice that resolved each one.

| Finding | Evidence | Risk | Classification | Proposed owner | Required planning action |
| --- | --- | --- | --- | --- | --- |
| F-005. Tag SQL and reference orchestration share a file | `collection_mutations.go` | M, incidental coupling | `defer` | Links | Separate only with a demonstrated maintenance benefit. Session D decided on no change (G-11). |
| F-006. Source owners use direct PostgreSQL | `links-source-tables` policy, root, facts, mergeeffects, revisionprovider and sourcestate | H, accidental permission expansion | `intentional/no_action` | Links | Keep exact SQL grants and Records-owned envelope admission. Moving to a child package confers no implicit grant. |
| F-007. Production platform imports | dbport, fieldnorm, canonicaljson, recoverystate, sqlshape | M, infrastructure coupling | `intentional/no_action` | Existing platform owners | Keep business decisions in Links. The `links-valuecodec-no-postgres-dependency` rule keeps valuecodec free of pgx. Session E retired the name-based guards (S-12). |
| F-008. Writes can synchronously refresh linked rows | `publishProjectionEffectsTx` and injected `ProjectionRows` | H, partial effects | `intentional/no_action` | Links and Projections | Preserve transaction boundaries and error propagation. Do not introduce a second refresh for caller-composed writes. |
| F-009. Active and retained reads differ | `facts/active.go`, `field_references.go`, `supersession.go`, `projection_dependencies.go` | H, lost inverse dependencies | `intentional/no_action` | Links | Preserve each read's tombstone and endpoint predicates |
| F-010. Membership checked in two places | Workbook visibility check then `CanReadIncidentTx` within the read transaction | H, concealment or revocation regression | `intentional/no_action` | Incidents, Workbook and Links | Preserve both ordering and per-page checks |
| F-011. Assignment editing and validation cross owners | `hostidentity/party_assignments.go` prelocks additions then applies actions in order | H, membership and retained identity | `intentional/no_action` | Entities and Links | Never regroup ordered actions into one adds-first command |
| F-012. External generated contracts are sensitive to shape changes | Workbook OpenAPI and inspector inputs, Go/TypeScript projections | H, wire drift | `intentional/no_action` | Contract owners | No regeneration planned. Human review of authored inputs precedes any authorized generator changes. |
| F-013. Lock evidence is easy to miss | Assignment snapshot test calls both lock helpers | M, verification omission | `should_fix` | Links verification planning | Retain V-LOCK in selection guidance. No test redistribution proposed. Standing selection rule (G-08). |
| F-014. SQL fixtures and testutil imports exist in test support | `tools/test_support_inventory.json` excludes `links/testsupport` from runtime | M, leakage | `intentional/no_action` | Links test support | Keep runtime exclusion, local SQL fixtures and shared composition separate |
| F-015. Relevant tests span owner manifests | V-REF, V-ROLLBACK and V-BROWSER live outside `module.links` | H, missing evidence | `should_fix` | Verification planning | Preserve the cross-owner selections in §8. Standing selection rule (G-08). |
| F-017. Framework catalog understates current Links ownership | REQ-01-712, assignment facts, history providers, source and recovery ports | M, unjustified relocation | `intentional/no_action` | Links | Retain semantic contributions. The generic service template alone does not justify another facade. |
| F-030. A pure check carries a transactional signature | `Store.ValidateTagCollectionTx` ignores its context and transaction. Artifacts calls it through a port beside the two reference validators, which read the transaction. | L, misleading contract | `should_fix` | Links and Artifacts | Found in S-13 of session E; deferred to a later iteration |

The target scan found no production testutil imports, grid vendor imports, standalone HTTP or socket registration, or second view-schema engine. The framework's generic module catalog omits several current source contributions. Its broad validation examples are optional under local targeted-check guidance. Fixture names and test suffixes are unreliable selectors. For example, `TestTypedLinksAndTags_Unit` runs under a store-backed integration row.

## 8. Validation Plan

Run selections from the repository root. “Yes” marks the recommended baseline for the named area before a structural change. Conditional checks apply only to the affected behavior. Session records in §§13.5 and 14.6 hold every run so far.

| Validation layer | Command | Scope | Required before implementation? | Notes |
| --- | --- | --- | --- | --- |
| Discovery | `make task-guide OWNER=module.links DETAIL=rows` | Recheck current row identities | Yes, at implementation restart | Repeat discovery for affected peer owners |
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
| Integration V-CANCEL | `make test-slice OWNER=module.links ROWS=module.links.integration.the_record_reference_read_stops_at_cancellation_7f018fe604` | Reference read cancellation | Yes, references | Added in session D |
| Integration V-REF | `make test-slice OWNER=module.workbook ROWS=module.workbook.integration.the_record_reference_read_conceals_every_unreada_6f161ff921,module.workbook.integration.the_record_reference_read_lists_exactly_its_memb_902cc4e76d` | Workbook reference route | Yes, references | `TestRecordReferencesConcealmentAndMergedCounterparts` and `TestRecordReferencesMembershipOrderAndPaging` |
| Integration V-ROLLBACK | `make test-slice OWNER=module.revisions ROWS=module.revisions.integration.merge_aware_change_set_rollback_restores_survivo_130bd55b07` | Merge tag targets and inverse | Yes, tags | `TestMergeChangeSetRollback_Integration` checks original addresses and exact inverse pairs |
| Integration V-ENTITY | `make test-slice OWNER=module.entities ROWS=module.entities.integration.the_explicit_merge_route_repoints_live_fan_out_p_0ec76e8044` | Entity merge route | No | If merge repointing changes |
| Integration V-BUNDLE | `make test-slice OWNER=module.links ROWS=module.links.store.bundle_validation_commit_isolation` | Transaction-local validation state | No | If bundle handling changes |
| Integration V-RESTORE | `make test-slice OWNER=module.revisions ROWS=module.revisions.integration.projection_dependencies` | Endpoint-hidden restore refresh | No | If `ProjectionDependentsTx` or restore dependencies change. Mapped in S-10. |
| Integration V-TAGLABEL | `make test-slice OWNER=module.recovery ROWS=module.recovery.integration.reset_preserves_crypto_format_identity` | `TimelineTagLabelsAreCanonicalTx` through the restore integrity check | No | Canonical, non-canonical active and non-canonical tombstoned labels. Mapped in S-10. |
| Integration V-SUPPORT | `make test-slice OWNER=module.assessments ROWS=module.assessments.store.http_create_replay_projection_publication_characterization` | Assessment `supported_by` links | No | If the support applier changes. Mapped in S-10. |
| Integration V-ANCHOR | `make test-slice OWNER=module.workbook ROWS=module.workbook.catalog.anchored_evidence_create_attaches_its_anchor_and_dfcabae866` | Evidence anchor relationships | No | If the anchor adapter changes. Mapped in S-10. |
| E2E/browser V-NOTES | `make test-slice OWNER=module.links ROWS=module.links.browser.the_notes_tab_supports_browser_visible_creation_ae6bdcc2da` | Linked Note creation | No | Notes exposure |
| E2E/browser V-BROWSER | `make test-slice OWNER=module.workbook ROWS=module.workbook.browser.referenced_by_is_reached_by_keyboard_and_its_ins_9e38f0b32d,module.workbook.browser.referenced_by_reads_nothing_while_collapsed_acro_aa78c687f5` | Reference request discipline, keyboard and focus | No | For browser-visible risk |
| Frontend unit V-WEB | `make test-slice OWNER=web.workbook ROWS=web.workbook.regression.the_referenced_by_region_reads_only_when_expande_947340fce6` | Reference component and controller | No | Recheck concurrent edits |
| Import-boundary/static V-BOUND | `make lint CHECK=backend-boundary` | Imports, capabilities, SQL and the four structural Links rules | Yes, structural movement | Same checker operation as `module.records.architecture.boundary` |
| Checker self-test V-CHECKER | `make test-slice OWNER=harness.command_surface ROWS=harness.command_surface.behavior.owner_boundaries` | Boundary checker tests, including the synthetic package-root declaration case | No | When boundary policy or checker fixtures change. Added in S-12. |
| Generated drift | `make source-check CHECK=generated` | Affected projections | No | If generated inputs change, update authored inputs and use `make generate` under separate authority |
| Schema | `make source-check CHECK=schema` | Structured contracts | No | Only when relevant |
| Accounting V-CATALOG | `make source-check CHECK=catalog` | Test routing | No | Only on catalog changes |
| Full check | `make check` | Developer verification gate | No | Broaden only for a concrete uncovered risk or explicit request |
| Comprehensive | `make ci` | CI portfolio | No | No release claim here |
| Documentation | `make lint-markdown` | Repository-wide authored Markdown | No | For documentation changes. Sessions D and E ran it with no fixes. |

### Evidence accounting and failure handling

The `module.links` manifest has 17 active rows, comprising eight unit, eight integration (including two store rows) and one browser. Session D added the V-CANCEL row. Session E added none. The verification contract declares `behavior_contract`, `source_contracts` and `incident_portability` under `module.links.verification`. The `relationships.tags` release obligation names V-ROUTE and V-ACTIVE. Preserve their identities and coverage. Test catalog and release assignments do not confer production ownership.

For an authorized test invocation, use a fresh explicit `CARTULARY_TEST_RUN_ID` and retain the native session, exact selection, source baseline, run root, summary and owning exit code. The default results parent is `.cartulary/test-results`. Inspect broad expansion before selection. Distinguish product failures from configuration, harness and infrastructure failures. Diagnose before retrying, reuse compatible checks and stop once the affected behavior is covered. A new top-level test needs an admitted selector. Prefer subcases of existing tests where they express the same behavior.

## 11. Open Questions and Blockers

SP-1 is the only open question. Closed blockers RB-001 to RB-005 are in §11A.

| ID | Question or blocker | Why it matters | Needed authority or evidence | Current status |
| --- | --- | --- | --- | --- |
| SP-1 | Should AC-631 gain the clause proposed in §13.4? | REQ-01-712 and REQ-04-172 state the read's cancellation, no-effect, closed-incident, deployment-administrator and revoked-membership rules, but no acceptance criterion names them | Approval of SP-1 by name | `OPEN`, proposed only. S-01 supplies the evidence it would cite. |

### Restart procedure

This procedure moved here from §10 at session E close.

1. Start with `git --no-optional-locks status --short --branch --untracked-files=all`. Recheck HEAD, index, tracked diff, untracked content and the tracker contents against the previous session. Reconcile concurrent edits and preserve IDs and history.
2. Read changed guidance, governing clauses, target files, affected callers and verification surfaces before reusing findings. Recheck the target file count and applicable scope.
3. Confirm authorization for the specific slice. Use §8 discovery and select its minimum sufficient checks. Record exact runs and artifacts, then append new workstream entries without replacing earlier sessions.
4. Compare final content and index state with that session's baseline. Report unexpected changes without reverting other work.

## History, Sessions A to E

The sections below are the record of sessions A to E. They moved here at session E close, and every run ID and evidence row is kept. Each keeps its section number, so references from slice records still resolve. A reference to §1 inside these sections means §1A, and a reference to the §10 restart procedure means §11. §5A, §8A and §11A hold the parts of §§5, 8 and 11 that are no longer current.

## 1A. Scope and Source Posture, Sessions A to E

**Session D complete.** S-04 completed on 2026-12-20. Session D, authorized on 2026-12-21 UTC, executed the remediation plan in §13: S-01 → S-02 → S-03, then S-05 → S-07 → S-08, then S-06 and S-09. §13.5 records each slice. Its changes are committed on `main` as `09fb9a40c`. SP-1 in §13.4 awaits approval by name and changes no adopted line until then.

**Session E in progress.** Authorized on 2026-12-21 UTC, it executes the §14 plan to remove legacy and dead surface and bring the module to a production-ready state: S-10, then S-11 → S-12 → S-13, S-14, S-15, S-16, S-17 and S-18. §14.6 records each slice.

| Property | Value |
| --- | --- |
| Repository | `/home/jochi/code/cartulary` |
| Target | `internal/modules/links` |
| Target label | `links`, derived from the final path component and already lowercase kebab case |
| Tracker and sole write in session B | `docs/handoffs/links-module-refactor-tracker.md` |
| Framework read first | [Cartulary Modular Refactor Planning Framework](cartulary_modular_refactor_planning_framework.md) |
| Baseline | `main` at `cafb57c6b901619a50ba28c6cb4565685ea2cea7`, two commits ahead of `origin/main` |
| Sessions | 2026-12-20 UTC, and 2026-12-21 UTC for D. A planned the work, B created this tracker, C ran the S-04 baseline, extended three existing Go tests and updated this handoff. |
| Session C scope | S-04 tests and tracker only. Production, migrations, authored contracts, generated outputs, configuration, harness and UI remain outside scope. |
| Session D scope | Every §13 slice: production code, tests, one catalog row and its generated index, the Links retired-declaration guard and this tracker. No migration, authored contract, configuration, harness or UI change. |
| Verification posture | Sessions A and B used static inspection and Make discovery. Session C verified five selected rows. No full-owner, generated drift, performance or release claim. Session D ran the targeted rows, V-BOUND, Go lint, catalog, generated drift and Markdown checks recorded in §13.5. No `make check`, `ci`, performance or release claim. |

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

## 5A. Resolved Findings

These rows moved from §5 at session E close, unchanged except F-029. Rows from F-019 onwards name their resolving slice. The earlier ones were resolved as follows:

- F-001 by S-05 (G-04)
- F-002 by S-02 (G-02)
- F-003 by S-03 (G-03)
- F-004 by S-08 (G-06)
- F-016 by the S-09 recheck (G-09)
- F-018 by the S-09 `make lint-markdown` run (G-10)

| Finding | Evidence | Risk | Classification | Proposed owner | Required planning action |
| --- | --- | --- | --- | --- | --- |
| F-001. Composite tag history target construction is repeated | `collection_mutations.go` (`newRecordTagMutation`), mergeeffects and valuecodec (`recordTagTargetID`), revisionprovider (`matchesRecordTagTargetID`) | H, identity drift | `should_fix` | Links valuecodec | Share the pure history formatter. Retain the operation-specific choice of record ID and independent expected strings. |
| F-002. Raw SQL and page orchestration share a file | `record_references.go` contains window SQL, scans, transaction lifetime and authorization | M, accidental change to page boundaries | `should_fix` | Links | Separate the persistence implementation within the existing root package |
| F-003. Raw window methods bypass page eligibility by design | Search found `RecordReferences.List` and `record_reference_plan_test.go` calling `ListRecordReferencesTx`. No caller found for `RecordReferenceLinkTypes`. | H, future misuse | `should_fix` | Links | Recheck callers before reducing visibility. No existing external authorization bypass established. |
| F-004. One concrete store exposes several capability combinations | `NewMutationStore` requires rows and merged facts. `NewStore` relies on caller projection scope. `NewCoordinatorStore` supplies neither. | H, accidental omission of effects | `defer` | Links and assembly | Map method-level consumers first. Preserve the negative coordinator test. |
| F-016. Browser evidence overlaps local changes | Inspector region and adjacent Timeline files in starting Git status | M, stale evidence | `defer` | Workbook frontend | Revalidate overlapping sources before claiming frontend readiness |
| F-018. Markdown lint can rewrite unrelated files | `tools/task_surface.generated.mk` invokes Biome `--write` over the repository and `spec-trace.mjs --mode fix` | H, scope violation if invoked | `must_fix` | Documentation execution planning | Addressed for this session by skipping the incompatible target and documenting the exception. No tooling change requested. |
| F-019. Timeline rebuilt the Links tag history target | `timelineassembly` parsed the target with the public item-ref parser and Timeline formatted it again | H, identity drift | `should_fix` | Links and Timeline | Resolved by S-07 in session D |
| F-020. A failed reference read returned a filled page | `describeTx` committed, so `List` returned the page with the commit error | M, misleading contract | `should_fix` | Links | Resolved by S-02 in session D |
| F-021. The root restates the vocabulary under a second name | `store.go` re-exports 17 `vocabulary` constants; `commands.go` aliases `LinkType` and `LinkProvenance` and wraps both parsers. Outside Links, 28 references use the root spelling and three assembly files import `vocabulary`. `facts` returns `vocabulary` types, so that package must stay public. | M, two spellings for every token | `should_fix` | Links | Resolved by S-11 in session E |
| F-022. Migration-era method names persist | `Apply{RecordRef,PartyRef,Tag}CollectionWithMutationValuesTx` and `SyncFieldReferenceWithMutationValuesTx` are the only variants. The tombstone guards forbid declaring or calling the plain names. | L, misleading API | `should_fix` | Links | Resolved by S-13 in session E |
| F-023. Links retirement guards freeze names, not capabilities | Nine Links rules in `tools/backend_module_boundaries.json` list retired identifiers. `links-retired-string-mutators` has no `scan_paths`, so `.Tags(`, `.UpsertLinkTx(` and 20 other method names are forbidden in every backend package. Harness checker tests use four of these rules as fixtures. | M, cross-owner coupling and naming tax | `should_fix` | Links and harness tooling | Resolved by S-12 in session E |
| F-024. Private packages export package-local symbols | `valuecodec`: `ParseRecordLinkIdentity`, `ParseRecordTagIdentity`, `RecordLinkIdentity`, `RecordTagIdentity`, `StringFromMap`. `revisionprovider` re-exports three `rollbackcontract` errors that no caller uses. The root exports `RecordLinkItemRef`, used only inside the package. | L, accidental surface | `should_fix` | Links | Resolved by S-14 in session E |
| F-025. One type has two construction contracts | `NewStore` panics without merged facts (S-08). `NewMutationStore` and `NewRecordReferences` return errors. Entities builds a Links store on every call at two sites in `hostidentity/party_assignments.go`. | M, inconsistent failure modes and a hidden cross-owner dependency | `should_fix` | Links and Entities | Resolved by S-15 in session E |
| F-026. The module documents itself only through this tracker | One package comment exists, in `partyassignment`. 60 of 87 exported root declarations have no doc comment. `MergedEntityFacts`, a `Store` dependency, is declared in `record_references.go`. | M, onboarding and review cost | `should_fix` | Links | Resolved by S-16 in session E |
| F-027. Some Links-owned guarantees lack direct evidence | `facts.TimelineTagLabelsAreCanonicalTx` has no direct test; only Recovery calls it. The §4 rows for endpoint-hidden restore refresh and support or attachment links still carry TODOs. | H, silent integrity regression | `must_fix` | Links verification | Resolved by S-10 in session E: the evidence existed and is now mapped |
| F-028. Empty directories remain in the local tree | `readshape`, `valuecodec`, `reportingprovider`, `revisionprovider` and `internal/incidentbundle` under `internal/modules/links` are empty, untracked and date from August 2026 | L, confusion only | `should_fix` | Local working tree | Resolved by S-17 in session E |
| F-029. The tracker hides current state behind history | About 125 KB covering sessions A to D. Current facts are spread across §§1–13. | M, later sessions act on superseded rows | `should_fix` | Documentation | Resolved by S-18 in session E |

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

S-01 to S-09 are complete: S-04 in session C, the rest in session D (§13.5). S-10 to S-18 are the session E plan in §14, authorized on 2026-12-21; §14.6 records each completed slice. Each preserves observable behavior. No owner-document, contract, migration or generated-output changes are expected. The reference sequence can proceed independently. Section 8 gives the commands and the S-04 checkpoint.

| Slice ID | Depends on | Intended change | Files/packages likely involved | Contract risks | Tests to add or preserve | Validation command | Rollback note | Completion criterion |
| --- | --- | --- | --- | --- | --- | --- | --- | --- |
| S-01 | WF-08, authorization, RB-003 baseline | `DONE` — Characterize reference paging and current access before moving code | `workbook/record_references_integration_test.go`, Links read tests | Concealment, ties, eligibility, cancellation | Retain V-REF and V-PLAN. Cover equal timestamps, excluded tails, continuation without limit, membership loss between pages, closed incident, administrator-only denial, cancellation and no write effects where missing. | V-REF, V-PLAN | Revert only added characterization work | Each case has named passing evidence or S-02 stays blocked |
| S-02 | S-01 | `DONE` — Separate window SQL, argument binding and row scan into a private implementation file within package `links`. Keep eligibility, transaction and effective limit in `RecordReferences.List`. | `record_references.go`, same-package window implementation, `export_test.go`, `record_reference_plan_test.go` | SQL order, limit plus one, query plan and last emitted cursor | Preserve actual production SQL plan probes and reference route behavior | V-PLAN, V-REF, V-BOUND | Recombine the file split without touching storage | Same SQL, results, authorization and plan behavior. No new package or policy grant. |
| S-03 | S-02, fresh caller scan | `DONE` — Narrow raw production window visibility. Preserve test-only access to the actual query and first-window execution. Retire the exported membership accessor only if still unused. | Links read, window implementation and plan test bridge | Internal caller breakage or exposing unfiltered facts | Keep `RecordReferenceFact` and peer presentation ports used by Artifacts. Preserve paging and plan assertions. | V-PLAN, V-REF, V-BOUND | Restore only affected Go visibility and test access | Production page consumers still use `List`. No unresolved caller or duplicated SQL. Stop if a new external consumer appears. |
| S-04 | WF-08, session C authorization and §8 baseline | `DONE` — Establish independent literal tag history targets across operations | `internal/valuecodec/valuecodec_test.go`, `store_test.go`, `revisions/integration_test.go` | Selecting the wrong side during repoint or inverse | Extended the operation matrix and store and merge tests. Preserved item references and loser-addressed patch/delete assertions. | V-CODEC, V-ITEM, V-STORE, V-ROLLBACK plus V-ROUTE | Revert only the S-04 assertions and test setup | Met. Each operation has a passing expectation independent of the formatter. |
| S-05 | S-04, RB-003 | `DONE` — Consolidate history target formatting and comparisons in the existing pure codec. Keep the side selection with each operation. Leave public collection parsing and mutation admission unchanged. | `collection_mutations.go`, `internal/valuecodec`, `internal/mergeeffects`, `internal/revisionprovider` | Serialized targets, merge ownership, stale state and inverse application | Preserve literal cases, route history, merge and rollback. Keep UUID and malformed-target rejection behavior. | V-CODEC, V-ITEM, V-STORE, V-ROUTE, V-ROLLBACK, V-ENTITY, V-BOUND | Restore prior formatting sites as one change. No history or data rewrite. | One Links history formatter serves these paths, with byte-identical targets and unchanged error outcomes |
| S-07 | S-05 | `DONE` — Carry the Links tag history target through Timeline verbatim (G-05, F-019) | `timeline/{ports,store,mentions_collections_store}.go`, `timelineassembly/relationship_adapters.go` | Timeline history order and rollback | Timeline tag history and rollback rows | Timeline rows named in §13.5 | Restore the parse and rebuild step | No Timeline code formats or parses a history target |
| S-08 | S-05 | `DONE` — Move merge repointing and dependency reads to a `Coordinator` type (G-06, F-004) | `store.go`, `merge_effects.go`, `projection_dependencies.go`, entity merge and revision assembly | Lost restore refresh or merge effects | V-STORE, V-MERGED, V-LOCK, V-ENTITY, V-ROLLBACK, Revisions projection scope | Rows named in §13.5 plus V-BOUND | Restore `NewCoordinatorStore` | `Store` has no coordinator methods and the coordinator has no write methods |
| S-06 | S-03, S-07, S-08 | `DONE` — Check obsolete helpers, consumers, imports and verification reachability | Changed Links files and affected accounting declarations | Orphaned tests, new permissions, generated drift | Reuse compatible evidence. Recheck changed behavior only. | V-BOUND and affected §8 commands. V-CATALOG only on routing changes. | Revert isolated cleanup, retaining verified slices | No unused transitional path, changed public contract, orphan selector or out-of-scope diff |
| S-09 | S-06 | `DONE` — Validation and handoff: documentation lint, final diff audit, SP-1 draft, tracker and report | This tracker | Out-of-scope diffs | — | `make lint-markdown` and the final diff audit | Not applicable | §13.3 criteria met |
| S-10 | RB-005 | `DONE` — Add direct evidence for Links-owned guarantees (G-14) | `facts` tests, Revisions or Links restore evidence, §8 | Integrity and restore refresh | New tag-label and restore cases. Map support and attachment rows. | Rows named in §14.6 | Remove the new cases | Each case passes on unchanged code, and a mutation run shows it fails when its guarantee breaks |
| S-11 | S-10 | `DONE` — One public vocabulary (G-15) | `commands.go`, `store.go`, callers in Timeline, Artifacts, Evidence, Assessments, Tasks/Decisions and assembly, vocabulary guard | Wrong token at a call site | V-VOCAB, V-STORE, V-ROUTE, V-LOCK, V-MERGED and touched owner rows | Rows named in §14.6 plus V-BOUND | Restore the re-exports | No `links.LinkType`, `links.LinkProvenance` or root token constant remains |
| S-12 | S-11 | `DONE` — Replace name tombstones with structural guards (G-16) | `tools/backend_module_boundaries.json`, `tools/harness/static-analysis/tests/test-backend-boundary-{admission,mechanics}.mjs` | Losing a guard that protects an invariant | Checker tests with synthetic rules | V-BOUND and the `harness.harness_boundary_contract` operation | Restore the rules | No Links tombstone rule remains, and every structural rule still fires on its fixture |
| S-13 | S-12 | `DONE` — Canonical collection method names (G-17) | `collection_mutations.go`, callers in Timeline, Artifacts, Tasks/Decisions, Entities and Timeline assembly | Missed call site | V-STORE, V-LOCK, V-MERGED, V-ROUTE and touched owner rows | Rows named in §14.6 plus V-BOUND | Restore the suffix | No `WithMutationValues` identifier remains |
| S-14 | S-10 | `DONE` — Narrow package-local exports (G-18) | `internal/valuecodec`, `internal/revisionprovider`, `item_refs.go` | None outside each package | V-CODEC, V-PROVIDER, V-ITEM, V-STORE, V-ROLLBACK | Rows named in §14.6 plus Go lint | Re-export | The §14.1 scan finds no package-local export outside exported signatures |
| S-15 | S-13 | `DONE` — One construction contract (G-19) | `store.go`, `merged_endpoint_test.go`, `entities/hostidentity`, import, Timeline and Workbook assembly | Startup composition failure, Entities assignment order | V-MERGED, V-LOCK, V-STORE, Entities assignment and assembly rows | Rows named in §14.6 plus V-BOUND | Restore the panic | Every Links constructor with injected dependencies returns an error, and no `links.NewStore` call remains outside composition |
| S-16 | S-11, S-13, S-14, S-15 | `DONE` — Package and API documentation (G-20) | Every Links package, `record_references.go`, `store.go` | None | Compile and Go lint | `make lint CHECK=go` | Revert comments | Every package has a package comment, and every exported declaration in the public packages has a doc comment |
| S-17 | S-16 | `DONE` — Residue, reachability and local cleanup (G-21) | Changed paths, §2, §8, empty local directories | Orphaned helpers, routing drift | Go lint, generated drift, V-CATALOG on routing change | Commands named in §14.6 | Not applicable | No unused path, stale name or empty directory remains |
| S-18 | S-17 | `DONE` — Validation, tracker consolidation and handoff (G-22) | This tracker | Losing evidence during consolidation | — | `make lint-markdown` and the final diff audit | Restore the pre-consolidation tracker from Git | §14.5 criteria met |

Checkpoint before each risky movement with the current baseline, selected row results and exact expected diff. If characterization exposes a behavioral discrepancy, stop that slice and record the observed outcome, governing clause, migration implications and authorization needed. Do not freeze a known nonconformance into a structural change. Broader store redesign, schema changes, reverse-link materialization, UI changes and test ownership redistribution stay deferred or outside scope.

## 8A. Validation History, Sessions A to C

This text moved from §8 at session E close.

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
| T-015 | Consolidate tag history formatting | WF-05 | `DONE` | T-014, RB-003 | S-05 | Target and rollback evidence passes |
| T-016 | Establish reference characterization | WF-03 | `DONE` | T-012, session D authorization | S-01, §13.5 | Access, paging and side-effect evidence passes |
| T-017 | Separate and narrow raw reference access | WF-05 | `DONE` | T-016 | S-02, S-03, §13.5 | Read facade and query results equivalent |
| T-018 | Reassess store capability modes | WF-05 | `DONE` | T-009 | F-004, §13.1 G-06 | Session D caller analysis: coordinator split justified, writer modes kept |
| T-019 | Frontend or grid refactor | WF-05 | `DROPPED` | T-005 | §3 | No target-owned frontend responsibility found |
| T-020 | Review residual paths and evidence reachability | WF-08 | `DONE` | T-015, T-017, T-021, T-022 | S-06 | No unintended changes to surfaces or accounting |
| T-021 | Carry Timeline tag targets verbatim | WF-05 | `DONE` | T-015 | S-07 | Timeline stores Links targets unchanged |
| T-022 | Split the coordinator capability | WF-05 | `DONE` | T-015 | S-08, replaces T-018 | Coordinator and writer capabilities are distinct types |
| T-023 | Validation and handoff | WF-08 | `DONE` | T-020 | S-09 | §13.3 criteria met |
| T-024 | Plan session E | WF-06 | `DONE` | T-023 | §14 | Gap register, slices, dependencies, risks and exit criteria recorded |
| T-025 | Direct evidence for Links-owned guarantees | WF-03 | `DONE` | T-024, RB-005 | S-10 | §14.6 S-10 record |
| T-026 | One public vocabulary | WF-05 | `DONE` | T-025 | S-11 | No root token re-export remains |
| T-027 | Structural guards replace tombstones | WF-07 | `DONE` | T-026 | S-12 | No Links tombstone rule remains |
| T-028 | Canonical collection method names | WF-05 | `DONE` | T-027 | S-13 | No `WithMutationValues` identifier remains |
| T-029 | Narrow package-local exports | WF-05 | `DONE` | T-025 | S-14 | Scan clean |
| T-030 | One construction contract | WF-05 | `DONE` | T-028 | S-15 | Constructors return errors, and Entities composes its Links store |
| T-031 | Package and API documentation | WF-05 | `DONE` | T-026, T-028, T-029, T-030 | S-16 | Documentation scan clean |
| T-032 | Residue, consolidation and handoff | WF-08 | `DONE` | T-031 | S-17, S-18 | §14.5 criteria met |

## 10. Session Handoff Log

Times are UTC on 2026-12-20, except sessions D and E, which ran on 2026-12-21. Its harness runs published between 01:39 and 02:02. The time suffixes in session D run IDs are labels, not timestamps. Session A was the read-only planning pass. Session B created this tracker. The only file written in B was `docs/handoffs/links-module-refactor-tracker.md`. Paths in the tables identify inspected sources unless explicitly marked written. Sessions A and B ran no product tests, generation, migrations, service operations or release workflows. Session C ran the targeted checks in §8 and edited only the three tests listed there and this tracker.

### Scope and authority

| Time | Agent/session | Current state | Files inspected or touched | Commands run | Result | Blockers | Next action |
| --- | --- | --- | --- | --- | --- | --- | --- |
| 02:20–02:26 | Codex A | Baseline captured | Framework, AGENTS chain, Core, Appendix J, domain, NLSpecs | `cat`, `sed`, `rg`, Git status and revision inspection | Target present, tracker absent | RB-001 at the time | Recheck before creation |
| 02:33 | Codex B | Documentation authorized | Framework first, guidance, target, tracker path | `pwd`, `date -u`, `git rev-parse`, `git --no-optional-locks status`, `git diff`, `git ls-files`, `sha256sum` | Starting tracked and untracked baseline matched A | None for tracker creation | Preserve unrelated edits |
| 14:56 | Codex C | S-04 tests and tracker authorized | Framework, tracker, root and backend guidance, test-ops skill, Core 02 §§12 and 15, domain vocabulary | `git --no-optional-locks status`, `git rev-parse HEAD`, `git diff`, `git ls-files`, `find`, `sha256sum` | Starting tracker and Links digests match B. §8 records the pre-existing changes by count and digest. | None for S-04 | Preserve all unrelated changes |
| 01:30–02:10 | Claude D | §13 remediation authorized and executed | Tracker, AGENTS chain, backend and tooling guidance, test-ops skill, the Core 01, 02 and 04 clauses in §13.1 | `git status`, `git diff`, `git grep`, `make task-guide`, `make author-test-row-id` | Every §13 slice done in order. RB-003 and RB-004 closed. | SP-1 awaits approval | Approve SP-1 or leave it proposed |
| 02:03–02:16 | Claude, session E planning | Documentation-only planning step | Links tree, boundary policy, checker tests, constructors, package docs, §§3–5 | AST symbol scan, reference counts, `git grep`, `find` | §14 written. No code, policy or test change. | RB-005 | Authorize session E |

### Backend module boundary

| Time | Agent/session | Current state | Files inspected or touched | Commands run | Result | Blockers | Next action |
| --- | --- | --- | --- | --- | --- | --- | --- |
| 02:20–02:26 | Codex A | All files inventoried | §2 and application, source and database files in §1 | `find`, `wc`, `cat`, `sed`, `awk`, `rg`, `git ls-files` | Source boundary justified, two candidate sequences | Separate implementation authorization | Review S-04 first |
| 02:33–02:37 | Codex B | Caller and target recheck | Links tree, root constructors, raw windows, codec, merge and inverse consumers | `find`, `rg`, `sed`, read-only Python source inspection | 57 files and 82 external Go import matches. | RB-003 | Recheck consumers before changing visibility |
| 14:57–14:59 | Codex C | S-04 test changes complete | Edited the three §8 tests. Read collection mutations, mergeeffects, valuecodec, revisionprovider, Revisions `rollback_apply_nonrow.go`, item and route tests, test helpers and migration 00008. | `rg`, `sed`, `git diff --check` | Original target survives the move and its inverse. No production edits. | RB-003 for S-05 | Keep the test literals independent of any shared formatter |
| 01:39–02:02 | Claude D | S-02, S-03, S-05, S-07 and S-08 complete | Links root and private packages, Timeline ports and stores, Timeline, entity merge and revision assembly | `go build`, `go vet`, `gofmt`, `make lint CHECK=backend-boundary`, `make lint CHECK=go` | Read separated from persistence, raw window private, one tag target codec, Timeline stores targets verbatim, `Coordinator` type | None | None in this plan |

### Frontend module boundary

| Time | Agent/session | Current state | Files inspected or touched | Commands run | Result | Blockers | Next action |
| --- | --- | --- | --- | --- | --- | --- | --- |
| 02:20–02:26 | Codex A | Consumer impact identified | Browser reader, controller, inspector, component and browser tests | `cat`, `sed`, `rg` | Expansion and request behavior recorded | Local inspector edits | Preserve current user work |
| 02:33–02:41 | Codex B | Concurrent activity before tracker creation | Existing inspector and Timeline diff, browser test paths | Git content comparison, `stat` | Changed unstaged content, same path list. No UI edits by this session. | None for planning | Revalidate overlapping sources if browser evidence is needed |
| 15:01 | Codex C | Frontend unchanged | Existing Workbook changes in working tree | Git diff comparison | No frontend or browser changes needed for S-04 | None for S-04 | Recheck UI evidence only if scope expands |
| 02:05 | Claude D | Frontend unchanged | Final diff path audit | `git status`, `git diff --name-only` | No `apps/` path changed, so no browser evidence was needed | None | Recheck only if scope widens |

### Contract and codegen

| Time | Agent/session | Current state | Files inspected or touched | Commands run | Result | Blockers | Next action |
| --- | --- | --- | --- | --- | --- | --- | --- |
| 02:20–02:26 | Codex A | Contract chain mapped | Workbook OpenAPI, inspector inputs, generated Go/TS projections, policy and topology | `rg`, `sed`, `head` | No generation planned. Drift unknown. | None for planning | Preserve all wire contracts |
| 02:37–02:39 | Codex B | Route paths and target grammar rechecked | Go operation catalog, codec, mutation producers, source descriptor | `sed`, `rg` | Reference and merge routes, exact entity mention parameter and tag identity recorded | None for planning | Recheck authored inputs if scope changes |
| 14:57–14:59 | Codex C | REQ-02-268–269 characterized | Core 02, codec, store and merge integration test changes in §8 | Source inspection and §8 checks | No contract, generation or routing changes | None for S-04 | Preserve exact serialized targets in S-05 |
| 01:39–02:02 | Claude D | No contract change | Generated-artifact policy, render index, OpenAPI chain unchanged | `make source-check CHECK=catalog`, `make generate`, `make source-check CHECK=generated` | `make generate` changed only the render index hash of `module.links.json` | None | None |

### Tests and harness

| Time | Agent/session | Current state | Files inspected or touched | Commands run | Result | Blockers | Next action |
| --- | --- | --- | --- | --- | --- | --- | --- |
| 02:20–02:26 | Codex A | Static selection map | Test sources, family manifests, verification contracts, Make entrypoints | `make help ALL=1`, file inspection | Make discovery succeeded. No test baseline. | RB-002, RB-003 | Verify current selections before movement |
| 02:33–02:39 | Codex B | Documentation check disposition recorded | Make recipes, Biome configuration, manifests, test sources | `make help ALL=1`, `sed`, `rg` | No tracker-only lint option. Repository-wide fixers skipped. | RB-003 for implementation | Use targeted §8 checks in a later authorized task |
| 14:56–14:59 | Codex C | Baseline and verification passed | `tools/test_families/{module.links,module.revisions}.json`, §8 tests and run artifacts | `make help ALL=1`, `make task-guide OWNER=module.links DETAIL=rows`, `make task-guide OWNER=module.revisions DETAIL=rows`, four §8 `make test-slice` commands, `jq` | Five rows replayed before editing and five executed after editing. All Make exits 0. | None for S-04 | Recheck source compatibility before reuse |
| 01:39–02:02 | Claude D | Characterization and every slice selection passed | Workbook and Links reference tests, codec, carrier and merged-endpoint tests, `module.links.json` | Targeted `make test-slice` rows in §13.5, cache-off probe runs, direct `go test -v` on two pure packages | Every selected row passed after its slice's last edit. One new row, V-CANCEL. | None | Reuse the §13.5 selections |

### Security and authorization

| Time | Agent/session | Current state | Files inspected or touched | Commands run | Result | Blockers | Next action |
| --- | --- | --- | --- | --- | --- | --- | --- |
| 02:20–02:26 | Codex A | Read and write boundaries mapped | Workbook handler and assembly, Links read, socket session, Core 01, 02 and 04 | `cat`, `sed`, `rg` | Concealment, endpoint admission and publication separated | RB-004 | Characterize continuation access |
| 02:33–02:37 | Codex B | Rechecked read consumers | Reference window, assembly and route tests | `sed`, `rg` | Raw access scope distinguished from authorized page facade | RB-004 | Complete S-01 before S-02 |
| 14:58–14:59 | Codex C | Incorrect record address rejected | Edited Links store and codec tests, inspected revision provider | §8 V-STORE and V-CODEC | Inverse validation refused the mismatched record. No changes to membership, reference reads or route authorization. | RB-004 remains separate | Keep S-01 as the prerequisite for read changes |
| 01:39–02:02 | Claude D | Read authorization characterized and preserved | Workbook concealment test, Links read, merged-endpoint admission | V-REF, V-CANCEL, V-PLAN, V-MERGED | Per-page reauthorization, closed incident, deployment administrator and revoked membership asserted. Raw window unexported. No store without merged facts. | None | SP-1 would add the read rules to AC-631 |

### Open risks and next session

| Time | Agent/session | Current state | Files inspected or touched | Commands run | Result | Blockers | Next action |
| --- | --- | --- | --- | --- | --- | --- | --- |
| 02:26 | Codex A | Proposed content only | §1–2 evidence, no writes | `git diff --binary`, `git ls-files`, `sha256sum` | Baseline unchanged | RB-001, RB-002 at that time | Create tracker in write-enabled session |
| 02:41–02:43 | Codex B | WF-00 through WF-08 documented | Wrote only this tracker. Inspected keyset decoder, pagination, item references and row manifests. | Exclusive file creation, `python3 -B` read-only inspection, Git and content comparisons | 57 inventory paths, 23 active row IDs, seven handoff tables and acyclic dependencies checked. No production changes. RB-001 closed by creation, RB-002 disposition documented through F-018. | RB-003 and RB-004 apply to future work | Obtain implementation authority and start T-014, or use T-016 for the independent read sequence |
| 15:01 | Codex C | S-04 and T-014 complete | Updated this tracker and the three test files in §8 | `git diff --check`, Git and SHA-256 comparisons, read-only table inspection | No product implementation, configuration or harness edits. No S-04 blockers. | RB-003 for production, RB-004 for read movement | S-05 is next for tags after separate authorization and source revalidation |
| 02:10 | Claude D | Session D complete | This tracker | `make lint-markdown`, `git diff --check`, path audit against §13.5 | §13.3 met. Nothing committed. | SP-1 approval | Review the diff and commit when the owner decides |
| 02:16 | Claude, session E planning | Session E planned | This tracker | `make lint-markdown` | §14, F-019 to F-029, S-10 to S-18, T-024 to T-032 and RB-005 added | RB-005 | Start S-10 after authorization |
| 02:24 | Claude E | S-10 complete | This tracker; four product files mutated and restored | Four baseline and four mutation `make test-slice` runs | Evidence mapped, no test code needed | None | S-11 |
| 02:29 | Claude E | S-11 complete | 28 Go files, boundary policy, this tracker | V-BOUND, `make lint CHECK=go`, seven owner selections | All passed, no cache hits | None | S-12 |
| 02:33 | Claude E | S-12 complete | Boundary policy, two checker test files, this tracker | Two probes, V-BOUND, `make lint CHECK=scripts`, the checker row, `make source-check CHECK=generated` | All passed; each probe failed as intended | None | S-13 |
| 02:37 | Claude E | S-13 complete | 16 Go files, this tracker | V-BOUND, `make lint CHECK=go`, six owner selections | All passed, no cache hits | None | S-14 |
| 02:41 | Claude E | S-14 complete | Four Links files, this tracker | `make lint CHECK=go`, two owner selections, export scan | All passed, no cache hits | None | S-15 |
| 02:45 | Claude E | S-15 complete | 20 Go files, this tracker | V-BOUND, `make lint CHECK=go`, seven owner selections | All passed, no cache hits | None | S-16 |
| 02:46 | Claude E | S-16 complete | 26 Links Go files, this tracker | Documentation scan, `make lint CHECK=go`, V-ITEM and V-VOCAB | All passed, no cache hits | None | S-17 |
| 02:49 | Claude E | S-17 complete | Five empty directories removed; this tracker | `make source-check CHECK=generated`, V-BOUND | Both passed; no regeneration or routing change | None | S-18 |
| 02:55 | Claude E | S-18 complete; session E closed | This tracker | §14.5 scans, diff audit, `make lint-markdown` | §14.5 met. Tracker consolidated. | SP-1 approval | Commit when the owner decides |

## 11A. Closed Blockers

The original creation restriction (RB-001) ended in session B. The broad Markdown fixer issue (RB-002) was a skipped check until session D ran `make lint-markdown` without fixes. Only the following items affect safe future implementation.

| ID | Question or blocker | Why it matters | Needed authority or evidence | Current status |
| --- | --- | --- | --- | --- |
| RB-003 | Production work remains unauthorized. The S-04 test gate is satisfied. | A future change to the formatter or reference read needs its own scope and compatible baseline | Obtain authorization for the selected slice. Revalidate §8 evidence against the current source, including V-BOUND before structural movement. | `CLOSED` in session D, which authorizes every remaining slice |
| RB-004 | `BLOCKED: missing characterization` for S-02 and S-03 | A page can cross hidden rows, a membership change or an ordering tie | Resolve the S-01 cases with existing or new evidence, especially revoked access between pages, equal timestamps and excluded tails | `CLOSED` by S-01 in session D, §13.5 |
| RB-005 | Session E execution is not authorized | S-10 to S-17 change production code, tests and boundary policy across several owners | Authorization of session E, or of named slices | `CLOSED` on 2026-12-21 by the request to execute the session E plan |

## 12. Binary Completion Criteria

AC-01 through AC-14 record planning completion as of session B. AC-15 records the separate S-04 checkpoint. AC-16 to AC-20 record session D against §13.3. AC-21 records the session E planning step. AC-22 records its execution against §14.5. Product acceptance and production authorization remain separate.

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
| AC-16 | Every G-01 to G-10 gap resolved or explicitly awaiting approval, with evidence | PASS in session D. G-07 (SP-1) awaits approval. |
| AC-17 | Adopted wire contracts preserved. No migration, generated output or authored contract changes, except routing for the new row. | PASS, §13.5 S-06 |
| AC-18 | Each slice's selected rows pass after its last edit | PASS, §13.5 |
| AC-19 | `make lint-markdown` passes and every change it makes is reviewed | PASS, no fixes applied |
| AC-20 | The final diff touches only the paths named in §13.5 | PASS, 30 paths |
| AC-21 | Session E plan gives every gap a remediation, area, rationale, benefit, compatibility impact, risk and validation, and every slice its dependencies, risks and exit criteria | PASS, §14 |
| AC-22 | Session E meets every §14.5 criterion | PASS, §14.6 S-18 record. G-23 (SP-1) awaits approval. |

## 13. Remediation Plan, Session D

Session D began on 2026-12-21 UTC at `main` `fcfa0af93cd686413b43f72cc5b4c088d096f6cc` with a clean worktree. The S-04 tests and this tracker were committed with the earlier unstaged work. The Links tree still holds 57 files and 31 top-level Go tests. The request that opened session D authorizes every remaining slice, so RB-003 is closed. This section replaces the earlier rule that behavior is preserved by default. A slice may remove or simplify a surface when that improves the module, provided no adopted requirement or observable wire contract changes. Adopted specification lines change only on explicit approval of each item, so specification gaps appear here as proposed units.

### 13.1 Gap register

The register covers every open finding in §5, the characterization gaps in §4, RB-003 and RB-004, and two findings recorded in session D: F-019 and SP-1. Areas: S = specification, I = implementation, T = tests, D = documentation, P = boundary or routing policy.

| Gap | Source | Remediation | Area | Rationale | Long-term benefit | Compatibility and migration impact | Risk if unresolved | Validation criteria | Slice |
| --- | --- | --- | --- | --- | --- | --- | --- | --- | --- |
| G-01 | RB-004, §4 reference rows | Add characterization for timestamp ties across pages, exclusions that span several scan windows including a trailing run, a continuation without `limit`, membership revoked between pages, a closed incident, a deployment administrator without membership, cancellation, and the absence of history, revision, collaboration or link writes | T | REQ-01-712 and REQ-04-172 state these rules. Without evidence, S-02 and S-03 could change them unnoticed. | Every normative clause of the read has a named failing-if-broken test | None. Tests only. | Structural changes to the read rest on unverified paging and access behavior | V-REF and a new Links row pass with each case asserted. RB-004 closed. | S-01 |
| G-02 | F-002 | Move the window statement, its arguments and the row scan into a private file as a package function. `RecordReferences` stops constructing a write `Store` to reach a read. | I | The read needs no write capability. Page eligibility, the transaction and the effective limit belong with `List`, persistence elsewhere. | One reason to change per file. The read cannot acquire write coupling through `Store`. | None. Same SQL, order, limit and plan. | Reviews of paging logic keep tripping over SQL and vice versa. The read holds an unused merged-facts writer. | V-PLAN and V-REF pass. V-BOUND passes. The SQL text is byte-identical. | S-02 |
| G-03 | F-003 | Unexport the raw window type and function. Retire the unused `RecordReferenceLinkTypes`. Give the plan test its access through `export_test.go`. Add the retired names to the Links retired-declaration guard. | I, P | Only `List` and the plan test call the window. An exported unfiltered read invites a caller to skip eligibility and reauthorization (REQ-04-172). | A non-member cannot be served a raw window through a future caller. The public read surface is exactly `List` and its ports. | Internal Go API only. No external caller exists after a fresh scan. | A future consumer lists hidden counterparts or skips per-page authorization | Fresh caller scan finds no production consumer. V-PLAN, V-REF and V-BOUND pass. | S-03 |
| G-04 | F-001 | Make `valuecodec` the sole encoder and parser of the `record_tag` history target. Have collection writes, merge repointing, the revision provider and the mutation carrier use it. State each producer's side choice explicitly. Validate the carrier against the canonical grammar. | I, T | REQ-02-268 names Links as the sole owner of one canonical grammar. Today four sites format it, the carrier accepts noncanonical UUIDs, and the collection producer lets the after side win implicitly. | One grammar, one parser. A future target change is made once. Noncanonical targets fail at construction. | No stored history changes. Producers already emit canonical lowercase targets. | Identity drift between producers, validators and rollback. A patch producer would address the wrong record. | S-04 literals and the new carrier cases pass. V-CODEC, V-ITEM, V-MUTATION, V-STORE, V-ROUTE, V-ROLLBACK, V-ENTITY and V-BOUND pass. No other formatter remains in Links. | S-05 |
| G-05 | F-019, session D | Carry the Links tag history target through Timeline unchanged. Remove Timeline's parse and rebuild step and the silent skip of zero identities. | I | Every other source owner appends `mutation.TargetID()` verbatim. Timeline parses the target with the public item-ref parser and rebuilds it, so it constructs the Links encoding itself, contrary to REQ-02-268. | Timeline no longer depends on the target grammar. The item ref and history target can evolve separately. | None. The same string is stored. | A grammar change silently diverges in Timeline history. A malformed mutation is dropped from history instead of failing. | Timeline tag history and rollback rows pass. No Timeline code formats a history target. | S-07 |
| G-06 | F-004 | Move merge repointing and projection-dependency reads to a separate `links.Coordinator` type. Remove `NewCoordinatorStore` and its fresh-addition guard. Keep the two writer modes, which differ by legitimate projection ownership. | I, T, P | The coordinator never adds links. Today it is a `Store` whose fresh additions fail at run time. A distinct type removes that hazard at compile time. | Capability is visible in the type. The writer cannot repoint and the coordinator cannot write. | Internal Go API. Three production call sites change constructors. | A misassembled coordinator is caught only at run time, if at all | V-STORE, V-MERGED, V-LOCK, V-ENTITY, V-ROLLBACK, the Revisions projection-scope row and V-BOUND pass. Coordinator methods are absent from `Store`. | S-08 |
| G-07 | SP-1, session D | Draft a proposed acceptance clause for the read's cancellation, no-effect, per-page authorization, closed-incident and deployment-administrator rules | S | REQ-01-712 and REQ-04-172 state these rules, but AC-630 through AC-632 verify none of them | Acceptance names every normative rule of the read | None until adopted. Adoption adds an acceptance clause, no wire change. | Conformance claims omit normative behavior | The proposed block is present in §13.4, labelled proposed, and no adopted line changed | S-09 |
| G-08 | F-013, F-015 | Keep V-LOCK, V-MERGED and the cross-owner rows in each affected slice's selection | D | Their evidence sits outside the obvious rows | Future sessions select the right rows | None | Lock or cross-owner regressions pass unnoticed | Each slice record names its rows and results | All |
| G-09 | F-016 | Recheck the overlap. No frontend or browser change is planned. | D | The overlapping local edits were committed before session D | Browser evidence is not stale | None | None now | `git status` clean at start. No `apps/` path in any slice diff. | S-09 |
| G-10 | F-018, RB-002 | Run `make lint-markdown` on the now-clean tree and review any rewrite | D | The fixers can only touch files that need fixes. A clean start makes every rewrite attributable. | Documentation lint is no longer skipped | None | Tracker formatting drifts from repository rules | The command passes. Any rewrite outside this tracker is reviewed and reported. | S-09 |
| G-11 | F-005 | No change | — | Tag SQL and collection orchestration change together. A file split would move code without removing a dependency. | No churn | None | None identified | Recorded decision | — |
| G-12 | §4 TODO rows | Keep each TODO as a precondition for the change it guards. No slice changes bulk, paste, conflict or save state, anchors, assessment adapters, tag-label integrity or the performance fixture. | D | These TODOs guard work outside this plan | Preconditions stay attached to the work they protect | None | A later session changes them without evidence | Slice diffs do not touch those owners. S-08 selects restore-dependency evidence because it moves `ProjectionDependentsTx`. | S-06 |
| G-13 | RB-003 | Closed by the session D request | — | Authorization is granted | — | — | — | Recorded | — |

### 13.2 Phases and workstreams

Each slice is one workstream. The tracker is updated after each slice and before the next begins. Two chains are independent until S-06.

| Phase | Slice | Depends on | Sequencing | Risks | Exit criteria |
| --- | --- | --- | --- | --- | --- |
| P1 Characterize | S-01 | §8 discovery | First | A case exposes nonconformance. Stop the read chain and record it. | Every G-01 case passes on unchanged production code. RB-004 closed. |
| P2 Read structure | S-02 | S-01 | After S-01 | Changing SQL or limits when moving code | Byte-identical SQL. V-PLAN, V-REF and V-BOUND pass. |
| P2 Read structure | S-03 | S-02 and a fresh caller scan | After S-02 | A hidden consumer of the raw window | No exported raw window. Guard updated. V-PLAN, V-REF and V-BOUND pass. |
| P3 Tag identity | S-05 | S-04 | After S-03, so slices do not interleave | Choosing the wrong side, or rejecting retained history | Single encoder and parser. Tag rows pass. |
| P3 Tag identity | S-07 | S-05 | After S-05 | Timeline history ordering or rollback | Timeline passes targets verbatim. Timeline tag rows pass. |
| P4 Capabilities | S-08 | S-05, because both touch merge effects | After S-07 | Missing a coordinator consumer, or losing restore refresh | `Coordinator` type. Store rows, merge rows, rollback rows and V-BOUND pass. |
| P5 Residue | S-06 | S-03, S-07, S-08 | After every production slice | Orphaned helpers, routing drift | No unused path, import or selector. V-BOUND and V-CATALOG pass when routing changed. |
| P6 Validation and handoff | S-09 | S-06 | Last | Out-of-scope diffs | §13.3 criteria met. Tracker, handoff and report complete. |

### 13.3 Completion criteria for session D

1. Every G-01 to G-10 row is resolved or explicitly awaiting approval, with evidence in §13.5.
2. Production changes preserve adopted wire contracts. No migration, generated output or authored contract changes, except routing for a new test row.
3. Each slice's selected rows pass after its last edit. Any rerun follows a diagnosis.
4. `make lint-markdown` passes. Every change it makes is reviewed.
5. The final diff touches only the paths named in §13.5.

### 13.4 Proposed specification unit SP-1

> **Proposed, not adopted: unit SP-1, AC-631 clause.** A further page of the record-reference read after the caller's membership ends receives the concealed not-found response. The read succeeds in a closed incident. A deployment administrator without membership receives the concealed response. A successful page walk and a cancelled read change no link, history, revision or collaboration state, and a cancelled read returns no page.

SP-1 adds a clause to the adopted AC-631, which verifies REQ-04-172, and names the REQ-01-712 cancellation and no-effect rules. Adopting it requires approval of SP-1 by name. Until then it lives only in this tracker. S-01 supplies the evidence it would cite.

### 13.5 Session D slice records

Slice records are appended below as each slice completes.

#### S-01 reference read characterization — `DONE`

S-01 added tests only. No production file changed. Every case passed on the unchanged read.

| Test and entry point | Cases added |
| --- | --- |
| `internal/modules/workbook/record_references_integration_test.go` · `TestRecordReferencesMembershipOrderAndPaging` | Five links with one creation time page by descending link identity across four pages. Nine links to soft-deleted counterparts span several two-link scan windows on both pages, the last run trailing, and never count towards a page. A continuation without `limit` keeps the cursor's limit. A page walk changes no link, record, change set, change-set mutation, revision or collaboration intent. |
| Same file · `TestRecordReferencesConcealmentAndMergedCounterparts` | A deployment administrator without membership receives the byte-identical concealed response. A walk continues after the incident closes. After membership ends, both the continuation and a fresh first page receive the concealed response. |
| `internal/modules/links/record_references_test.go` · `TestRecordReferenceReadStopsAtCancellation` (new) | A read cancelled before it starts, while it authorizes or before its page commits fails with `context.Canceled`. |

The new test has its own row, `module.links.integration.the_record_reference_read_stops_at_cancellation_7f018fe604`, from `make author-test-row-id`. Its fixture is `postgres_dedicated`, since the test commits its seed data. A first draft used `postgres_transaction`, which `make source-check CHECK=catalog` rejected because that capability needs a transaction-row approval and proven single-connection rollback. `make generate` then refreshed only the `module.links.json` hash in `tools/execution_topology_render_index.json`.

A temporary probe run with the cache off (`links-s01-probe-workbook-20261221-0205`, `links-s01-probe-links-20261221-0205`) showed that each new case runs to its end. The probes were the only failures, and the probe lines were removed before verification. The probe text is absent from the tree.

| Stage | Command | Run ID | Result |
| --- | --- | --- | --- |
| Verify | `make test-slice OWNER=module.workbook ROWS=` V-REF rows | `links-s01-verify-workbook-20261221-0150` | PASS, exit 0, cache miss |
| Verify | `make test-slice OWNER=module.links ROWS=` V-PLAN and the new row | `links-s01-verify-links-20261221-0150` | PASS, exit 0, with the first fixture draft |
| Routing | `make source-check CHECK=catalog` | `links-s01-catalog-20261221-0215` | FAIL, transaction-row approval missing. Fixed by the fixture change. |
| Routing | `make source-check CHECK=catalog` | `links-s01-catalog-20261221-0222` | PASS |
| Generated | `make source-check CHECK=generated` | `links-s01-generated-20261221-0224` | FAIL, render index stale after the catalog edit |
| Generation | `make generate` | `links-s01-generate-20261221-0226` | PASS, one hash refreshed |
| Generated | `make source-check CHECK=generated` | `links-s01-generated-20261221-0229` | PASS |
| Verify | `make test-slice OWNER=module.links ROWS=` V-PLAN and the new row | `links-s01-verify-links-20261221-0229` | PASS, exit 0, final fixture |

Finding F-020: when its commit fails, `RecordReferences.List` returns the filled page together with the error, because `describeTx` commits. Workbook discards the page on error, so no response shows it. S-02 corrects this contract and tightens the cancellation test.

RB-004 is closed. The SP-1 evidence now exists.

#### S-02 window persistence separated from the read — `DONE`

| Change | Detail |
| --- | --- |
| `internal/modules/links/record_reference_window.go` (new) | Holds the window type, `recordReferenceWindowSQL`, its arguments and the private `listRecordReferenceWindowTx`. The SQL text is byte-identical to `HEAD`. `(*Store).ListRecordReferencesTx` remains only as a delegate, which S-03 removes. |
| `internal/modules/links/record_references.go` | `RecordReferences` no longer holds or constructs a `Store`. `List` now opens the transaction, re-derives the subject, calls `pageTx` for the scan loop and `describeTx` for labels, and commits. `describeTx` labels items in place and no longer commits. Any failure returns a zero page, which corrects F-020. |
| `internal/modules/links/record_references_test.go` | Each cancelled read must also return a zero page. |
| `internal/modules/workbook/record_references_integration_test.go` | S-01 correction: the no-effect case now reads collaboration intents through `collaborationsupport.SnapshotIntentContent` instead of raw SQL. |

V-BOUND found the S-01 defect. `collaboration-table-sql-is-owner-or-physical-evidence-only` forbids collaboration-table SQL outside its owner and the evidence helpers. S-01 had not selected V-BOUND because it changed tests only. From S-02 onward, every slice that adds SQL text to a test selects V-BOUND.

| Stage | Command | Run ID | Result |
| --- | --- | --- | --- |
| Verify | `make test-slice OWNER=module.links ROWS=` V-PLAN and the cancellation row | `links-s02-verify-links-20261221-0240` | PASS, exit 0 |
| Verify | `make test-slice OWNER=module.workbook ROWS=` V-REF | `links-s02-verify-workbook-20261221-0240` | PASS, exit 0 |
| Boundary | `make lint CHECK=backend-boundary` | `links-s02-boundary-20261221-0240` | FAIL, two collaboration-table tokens in the S-01 Workbook test |
| Verify | V-REF after the correction | `links-s02-verify-workbook-20261221-0255` | PASS, exit 0 |
| Boundary | `make lint CHECK=backend-boundary` | `links-s02-boundary-20261221-0255` | PASS, exit 0 |

#### S-03 raw window narrowed to the package — `DONE`

The fresh caller scan, `git grep` for the three names under `internal/`, found only the read and the plan test. No consumer appeared after S-02.

| Change | Detail |
| --- | --- |
| `record_reference_window.go` | `RecordReferenceWindow` became `recordReferenceWindow`. The `(*Store).ListRecordReferencesTx` delegate is gone. The window's documentation states why it is private. |
| `record_references.go` | The unused `RecordReferenceLinkTypes` accessor is retired. The closed membership stays as the private `recordReferenceLinkTypes`. |
| `export_test.go` | `RecordReferenceWindowForTest`, `ListRecordReferenceWindowForTest` and `RecordReferenceWindowStatementForTest` give the plan test the production statement and first-window execution. |
| `record_reference_plan_test.go` | Uses the bridge and no longer constructs a `Store`. |
| `tools/backend_module_boundaries.json` | `links-retired-production-declarations` gains `ListRecordReferencesTx`, `RecordReferenceLinkTypes` and `RecordReferenceWindow`, so none can be declared again in the Links root. |

The production surface of the read is now `NewRecordReferences`, `RecordReferences.List`, the request and page types, and the access, merged-facts, presentation and counterpart ports. `RecordReferenceFact` stays public because the Artifacts presentation port receives it.

| Stage | Command | Run ID | Result |
| --- | --- | --- | --- |
| Verify | `make test-slice OWNER=module.links ROWS=` V-PLAN and the cancellation row | `links-s03-verify-links-20261221-0305` | PASS, exit 0 |
| Verify | `make test-slice OWNER=module.workbook ROWS=` V-REF | `links-s03-verify-workbook-20261221-0305` | PASS, exit 0 |
| Boundary | `make lint CHECK=backend-boundary` | `links-s03-boundary-20261221-0305` | PASS, exit 0 |

#### S-05 one codec for the tag history target — `DONE`

| Change | Detail |
| --- | --- |
| `internal/valuecodec/valuecodec.go` | The private formatter becomes the exported `RecordTagTargetID`, the sole encoder of `record_tag:<record UUID>:<record tag UUID>`. The new `ParseRecordTagTargetID` is its strict inverse: exact prefix, exactly two segments, and canonical lowercase, non-nil UUIDs. The operation validators call the encoder. |
| `collection_mutations.go` | `newRecordTagMutation`, which let the after record win implicitly, becomes `newRecordTagCreateMutation(after)` and `newRecordTagDeleteMutation(before, after)`. Each names the record its operation addresses (REQ-02-268): create addresses the after record, delete the before record. |
| `internal/mergeeffects/merge_effects.go` | Both repoint sites encode through `valuecodec.RecordTagTargetID`, using the losing record before the move. The local formatter is deleted. |
| `internal/revisionprovider/provider.go` | Currentness compares against `valuecodec.RecordTagTargetID`. The local `matchesRecordTagTargetID` is deleted. |
| `internal/mutationvalue/mutation.go` | A `record_link` target must be a canonical, non-nil UUID. A `record_tag` target must pass `valuecodec.ParseRecordTagTargetID`. The carrier previously accepted uppercase, braced, URN and nil forms. |
| `internal/valuecodec/valuecodec_test.go` | Subtest "the tag target grammar is exact" checks the literal encoding, the parse of the destination target and 13 rejected forms. |
| `internal/mutationvalue/mutation_test.go` | Seven rejected carrier targets: uppercase, braced and nil link IDs, an uppercase record segment, a URN tag segment, an extra segment and a nil tag ID. |

Production Links code now spells the grammar once, in `valuecodec`. The only other `record_tag:` literal in Links is `RecordTagItemRef` in `item_refs.go`. That is the public collection item ref, a separate Core 01 contract that happens to share the shape today, and it stays independent. Timeline still rebuilds the history target from that item ref, which S-07 removes.

The §7 row said to keep the carrier's rejection behavior. G-04 supersedes that: the carrier now rejects more forms and accepts nothing new. No producer emits a form that is newly rejected. Stored history is unchanged, because producers already wrote canonical lowercase targets.

Passing runs keep no subtest output. A direct `go test -v` run of the two pure packages showed the grammar subtest and all seven new carrier cases executing. That is iteration evidence only; the canonical evidence is in the table.

| Stage | Command | Run ID | Result |
| --- | --- | --- | --- |
| Verify | `make test-slice OWNER=module.links ROWS=` V-CODEC, V-ITEM, V-MUTATION, V-PROVIDER, V-STORE and V-ROUTE | `links-s05-verify-links-20261221-0320` | PASS, 7 of 7 units, no cache hits |
| Verify | `make test-slice OWNER=module.revisions ROWS=` V-ROLLBACK | `links-s05-verify-revisions-20261221-0320` | PASS, 3 of 3 units, no cache hits |
| Verify | `make test-slice OWNER=module.entities ROWS=` V-ENTITY | `links-s05-verify-entities-20261221-0320` | PASS, 3 of 3 units, no cache hits |
| Boundary | `make lint CHECK=backend-boundary` | `links-s05-boundary-20261221-0320` | PASS, exit 0 |

#### S-07 Timeline carries the tag history target verbatim — `DONE`

| Change | Detail |
| --- | --- |
| `internal/modules/timeline/ports.go` | `RecordTagMutation` holds `TargetID` in place of `RecordTagID` and `RecordID`. Its documentation states that the target is the Links-owned history target, which Timeline stores and never parses or builds (REQ-02-268). |
| `internal/modules/timeline/store.go` | The private `recordTagMutation` mirrors the port type, so the existing conversion still holds. |
| `internal/modules/timeline/mentions_collections_store.go` | `insertRecordTagMutationEntriesTx` appends `mutation.TargetID` as received. The silent skip of nil identities is gone: a malformed mutation now fails in the Links carrier instead of being dropped from history. |
| `internal/app/timelineassembly/relationship_adapters.go` | The adapter passes `mutation.TargetID()` through. It no longer parses the history target with the public item-ref parser. |

Every source owner now appends Links targets verbatim. Timeline's remaining `record_tag:` strings build public item refs in conflict values and the workbook projection. That is the Core 01 item-ref contract, not the history target, and G-05 does not cover it.

The S-07 rows cover all three paths that write Timeline tag history. TestCreatePatchReplayAndRollback_Integration asserts ordered tag targets. The Workbook clipboard row drives the batch path through `applyBatchTagActionsTx`. V-ROUTE rolls back a tag mutation that Timeline wrote. The explicit-only Revisions measurement row was not needed.

| Stage | Command | Run ID | Result |
| --- | --- | --- | --- |
| Verify | `make test-slice OWNER=module.timeline ROWS=` the create, patch and rollback integration row and the create-and-patch history store row | `links-s07-verify-timeline-20261221-0350` | PASS, 4 of 4 units, no cache hits |
| Verify | `make test-slice OWNER=module.links ROWS=` V-ROUTE | `links-s07-verify-links-20261221-0350` | PASS, 3 of 3 units, no cache hits |
| Verify | `make test-slice OWNER=module.workbook ROWS=` the shared-ingest clipboard paste row | `links-s07-verify-workbook-20261221-0350` | PASS, 3 of 3 units, no cache hits |
| Boundary | `make lint CHECK=backend-boundary` | `links-s07-boundary-20261221-0350` | PASS, exit 0 |

#### S-08 coordinator capability as its own type — `DONE`

| Change | Detail |
| --- | --- |
| `coordinator.go` (new) | `Coordinator` and `NewCoordinator`. The type holds no state and has no write method. |
| `merge_effects.go`, `projection_dependencies.go` | `RepointMergedLinksTx`, `RepointMergedTagsTx` and `ProjectionDependentsTx` move from `*Store` to `Coordinator`. Their bodies are unchanged. |
| `store.go` | `NewCoordinatorStore` is removed. `NewStore` panics when merged entity facts are absent. The add-time check and `errMergedFactsUnavailable` are deleted, because no `Store` without merged facts can exist. |
| `internal/app/entitymergeassembly/{links,reference_scope}.go`, `internal/app/revisionassembly/revisions.go` | The three production call sites use `links.NewCoordinator()`. |
| `merge_test.go` | Three repoint calls use `NewCoordinator()`. |
| `merged_endpoint_test.go` | The coordinator-store refusal case becomes a check that `NewStore(nil)` panics. |
| `tools/backend_module_boundaries.json` | `links-retired-production-declarations` gains `NewCoordinatorStore`. |

This revises the T-018 note. T-018 kept the run-time nil check for `NewStore(nil)`. With the coordinator split out, no composition legitimately lacks merged facts: every production `NewStore` call passes `hostidentity.NewSourceFacts()`. The check therefore guarded only a wiring defect. Refusing at construction reports that defect when the assembly is built, which for application assembly is at startup. `NewMutationStore` already refused nil merged facts, so both writer modes now share the invariant. The error-returning form was rejected: it would add a branch that can never run at five production sites, three of them inline expressions. A panic marks a programming defect, as the Reference Data owner already does.

The Coordinator has no fresh-addition path, so the old negative test, which proved that a coordinator's additions failed at run time, has no subject left. The compiler now enforces it: `Coordinator` has no link command. REQ-02-273 admission is unchanged, and V-MERGED proves it for Host and Identity in both endpoint roles.

Besides the planned rows, the selection adds `module.entities.integration.managed_service_assertions_for_merge_protected_s_4cdfe9a9e1`. That row composes the real `entitymergeassembly.NewReferenceScope`.

| Stage | Command | Run ID | Result |
| --- | --- | --- | --- |
| Verify | `make test-slice OWNER=module.links ROWS=` V-STORE, V-MERGED and V-LOCK | `links-s08-verify-links-20261221-0420` | PASS, 4 of 4 units, no cache hits |
| Verify | `make test-slice OWNER=module.entities ROWS=` V-ENTITY and the merge protected-set composition row | `links-s08-verify-entities-20261221-0420` | PASS, 4 of 4 units, no cache hits |
| Verify | `make test-slice OWNER=module.revisions ROWS=` V-ROLLBACK, `projection_dependencies`, the delete-restore rollback row and `projection_scope` | `links-s08-verify-revisions-20261221-0420` | PASS, 4 of 4 units, no cache hits |
| Boundary | `make lint CHECK=backend-boundary` | `links-s08-boundary-20261221-0420` | PASS, exit 0 |

Every one of the nine selected rows ended `passed` in its row record. Rows in one Go package share a test unit, so the unit counts are lower than the row counts.

#### S-06 residue and reachability — `DONE`

| Check | Result |
| --- | --- |
| Unused code | `make lint CHECK=go` passed. Its staticcheck unit runs U1000 under `staticcheck.conf`, so no unexported helper, field or import is orphaned by S-02 to S-08. |
| Stale names | `git grep` for `ListRecordReferencesTx`, `RecordReferenceLinkTypes`, `RecordReferenceWindow`, `NewCoordinatorStore`, `matchesRecordTagTargetID`, `recordTagTargetID`, `newRecordTagMutation` and `errMergedFactsUnavailable` finds them only in the retired-declaration guard, this tracker and the archived tar. One stale comment remained: the `TestFreshLinkAdditionRefusesMergedEntities` documentation still described a coordinator store. It now says no store can be composed without merged facts. |
| Retired-declaration guard | The four session D names form one sorted group at the end of `links-retired-production-declarations`, which follows the list's existing convention of one sorted group per session. |
| Routing and generated drift | The only catalog change is the S-01 row, which V-CATALOG accepted in S-01. `make source-check CHECK=generated` passed. The boundary policy is not an input of any generated output. |
| Guarded owners (G-12) | No slice touched bulk, paste, conflict or save state, anchors, assessment adapters, tag-label integrity, the performance fixture, `apps/`, migrations or contracts. |
| Inventory | §2 now lists `coordinator.go`, `record_reference_window.go` and `record_references_test.go`, the 60-file count, and the changed surfaces of the read, the store, the codec, the carrier and the coordinator. §8 names the cancellation row V-CANCEL and counts 17 active Links rows. |

| Stage | Command | Run ID | Result |
| --- | --- | --- | --- |
| Go lint | `make lint CHECK=go` | `links-s06-lint-go-20261221-0450` | PASS, 6 of 6 units, no cache hits |
| Generated drift | `make source-check CHECK=generated` | `links-s06-generated-20261221-0450` | PASS, exit 0 |
| Boundary | `make lint CHECK=backend-boundary` before the guard reorder | `links-s06-boundary-20261221-0450` | PASS, exit 0 |
| Boundary | `make lint CHECK=backend-boundary` after the guard reorder | `links-s06-boundary-20261221-0510` | PASS, exit 0 |
| Verify | `make test-slice OWNER=module.links ROWS=` V-MERGED after the comment edit | `links-s06-verify-merged-20261221-0515` | PASS, 3 of 3 units, no cache hits |

#### S-09 validation and handoff — `DONE`

| §13.3 criterion | Evidence | Result |
| --- | --- | --- |
| 1. G-01 to G-10 resolved or awaiting approval | G-01 S-01, G-02 S-02, G-03 S-03, G-04 S-05, G-05 S-07, G-06 S-08, G-08 every slice record names its rows, G-09 and G-10 below. G-07 is SP-1 in §13.4. G-11 and G-13 need no action. G-12 was checked in S-06. | PASS. G-07 awaits approval. |
| 2. Wire contracts preserved | No path under `contracts/`, `db/migrations/`, `packages/` or `apps/` changed. `make generate` changed only the render index hash of `module.links.json`. The reference read's SQL is byte-identical, and stored tag targets are unchanged. | PASS |
| 3. Rows pass after each slice's last edit | Each record's table. V-MERGED was rerun in S-06 after the comment edit, and V-BOUND after the guard reorder. | PASS |
| 4. Markdown lint | `make lint-markdown`: 159 files checked, no fixes applied. The `git status` list, the binary diff digest and the tracker bytes matched the snapshot taken before the run. | PASS |
| 5. Final diff only in §13.5 paths | 27 tracked changes and three new files, each named in a slice record. `git diff --check` is clean. | PASS |

G-09: no `apps/` path appears in the final diff, so no browser evidence goes stale. G-10: the Markdown fixers changed nothing.

Session D changed observable behavior only where the plan called for stricter refusal. The mutation carrier rejects noncanonical history targets. Timeline no longer drops a tag mutation without identities, so a malformed one fails. `NewStore` panics without merged facts. `RecordReferences.List` returns no page with an error. No accepted input or produced output changed for well-formed callers.

Handoff state:

1. Nothing is committed. The working tree holds the 30 paths of §13.5 and no other change.
2. SP-1 (§13.4) awaits approval by name. Until then, no adopted specification line changes.
3. No `make check`, `ci` or release run was made. The slices' targeted selections cover the changed behavior. No change introduced a risk that only a broader suite would expose.
4. A later session starts with the §10 restart procedure and the §8 selections, including V-CANCEL.

## 14. Remediation Plan, Session E

Session E removes legacy and dead surface and brings the Links module to a production-ready state. This section was written on 2026-12-21 UTC as a documentation-only step against `main` at `09fb9a40c`. No code, test, policy or generated file changed. Execution needs authorization (RB-005).

For this plan, production-ready means:

1. Every Links-owned guarantee has named evidence that fails when the guarantee breaks.
2. Each concept has exactly one public name.
3. No exported symbol exists only for its own package.
4. Boundary policy states invariants rather than history.
5. Construction fails in one documented way.
6. A reader can learn ownership and invariants from the code and a short handoff.

### 14.1 Survey method and results

| Check | Method | Result |
| --- | --- | --- |
| Exported surface | A `go/ast` scan of non-test files listed 225 exported declarations in 12 packages. For each one, it counted references inside the package, outside it in production code, and outside it in tests, considering only files that import the package. | No fully dead symbol. 33 symbols are used only inside their package, most of them types in exported signatures that must stay exported. The rest are in F-021 and F-024. Two symbols are referenced only by tests outside the package: root `LinkTypeObservedOnHost` and `facts.FactReadError`. |
| Unexported dead code | Staticcheck U1000, which runs under `make lint CHECK=go` (`links-s06-lint-go-20261221-0450`), plus a scan for unexported production functions that only tests reach | None |
| Legacy markers | `git grep` for legacy, compat, deprecated, transitional, fallback, TODO and similar words in Links production code | None. The `_v1` names are view and digest contract versions. `sourcestate` accepts only bundle version 8. |
| Vocabulary spellings | References outside Links | 28 through root re-exports, plus three assembly files that import `vocabulary` (F-021) |
| Boundary policy | Links rules in `tools/backend_module_boundaries.json`, and references to their IDs | Nine tombstone rules (F-023). Four are fixtures in the checker tests. The structural rules are `links-valuecodec-no-postgres-dependency`, `links-source-tables`, `links-retained-field-facts-read-only` and `links-iteration3-no-open-vocabulary-construction`. |
| Construction | Every Links constructor, and every `links.NewStore` call | Mixed contracts and per-call construction in Entities (F-025) |
| Documentation | Package comments and doc comments on exported declarations | F-026 |
| Evidence | Callers of `TimelineTagLabelsAreCanonicalTx`, and the §4 TODO rows | F-027 |
| Local tree | `find internal/modules/links -type d -empty` | Five directories (F-028) |

Considered and kept, with reasons:

- `facts.FactReadError` hides SQL detail and still unwraps its cause.
- `EndpointRole` and its constants type a field of the exported `EndpointUnavailableError`.
- `links.Mutation` is the one public name of the history mutation carrier.
- The raw literals in `testsupport`, such as `LinkProvenanceAutoMatch`, are independent expectations (the S-04 principle).
- Tests named "Legacy" assert that legacy shapes are refused.
- The F-005 file split stays declined (G-11).
- The `testsupport` panic on an unsupported database type is test support only.

### 14.2 Gap register

Areas: S = specification, I = implementation, T = tests, D = documentation, P = boundary or routing policy, L = local working tree only.

| Gap | Source | Remediation | Area | Rationale | Long-term benefit | Compatibility and migration impact | Risk if unresolved | Validation criteria | Slice |
| --- | --- | --- | --- | --- | --- | --- | --- | --- | --- |
| G-14 | F-027 | Add a direct test that `TimelineTagLabelsAreCanonicalTx` accepts canonical labels and refuses a non-canonical label on an active binding and on a tombstoned one. Locate or add an assertion that restoring a deleted endpoint refreshes the counterpart whose link the deletion hid. Map the assessment-support and evidence-anchor rows into §8. Prefer subtests of registered tests. A new test function needs `make author-test-row-id`. | T, D | Recovery, Revisions and Projections rely on these guarantees, and the later slices change the code around them | Every Links-owned contract has evidence that fails when the contract breaks | Tests only. A new row also needs V-CATALOG and `make generate`. | An integrity check or restore refresh regresses with no failing test | Each case passes on unchanged code, and a mutation run makes it fail. The three §4 TODO rows name their evidence. | S-10 |
| G-15 | F-021 | Delete the root's 17 token constants, the `LinkType` and `LinkProvenance` aliases, and the `ParseLinkType` and `ParseLinkProvenance` wrappers. Commands and callers use `links/vocabulary`. Retarget `links-iteration3-no-open-vocabulary-construction` to `vocabulary.LinkType(` and `vocabulary.LinkProvenance(`. | I, P | `facts` returns `vocabulary` types, so `vocabulary` must stay public. The root names are therefore a second spelling of every token. Keeping the root names as the only public surface was rejected, because it would need `facts` to stop exposing `vocabulary`, inverting a correct dependency. | One name and one import per token. A new link type is added in one place. | Internal Go API. About 28 references in Timeline, Artifacts, Evidence, Assessments, Tasks/Decisions and assembly change spelling. No wire or stored change. | Every new token widens two surfaces, and the guard covers only one spelling | `git grep` finds no `links.LinkType`, `links.LinkProvenance` or root token constant. The S-11 rows, V-BOUND and Go lint pass. | S-11 |
| G-16 | F-023 | Delete the Links rules that forbid names: `links-retired-production-declarations`, `links-retired-string-mutators`, `links-iteration3-retired-conflict-calls`, the four `links-iteration3-retired-*-declarations`, `links-iteration3-retired-provider-wrappers` and `links-retired-incidentbundle-package-import`. Keep the four structural rules in §14.1. Rewrite the checker test cases that use deleted rules so they build synthetic policies. | P, T | A tombstone forbids a spelling, not a capability, so any other name bypasses it. Unscoped rules make every backend owner avoid Links' old method names. The compiler already rejects imports of the deleted package. Session D's own additions in S-03 and S-08 go too, because the unexported window, the S-01 tests and the `Coordinator` type now carry those protections. | The policy lists invariants that a reader can check. Names are free for canonical use. The checker tests stop depending on Links history. | Policy and harness test change only. Tooling guidance (`tools/AGENTS.md`) applies. | Naming tax and cross-owner coupling grow with every retirement | No Links rule lists retired identifiers. V-BOUND passes. The `harness.harness_boundary_contract` operation, which runs both checker test files, passes; confirm with `make task-guide` that `make test-slice OPERATION=` accepts it before relying on it. Each kept structural rule still flags its fixture. | S-12 |
| G-17 | F-022 | Rename `Apply{RecordRef,PartyRef,Tag}CollectionWithMutationValuesTx` to `Apply{…}CollectionTx` and `SyncFieldReferenceWithMutationValuesTx` to `SyncFieldReferenceTx` | I | Only one variant of each remains. The suffix records the string-mutator migration. | Names describe behavior | Internal Go API. Ten production call sites in Timeline, Artifacts, Tasks/Decisions, Entities and Timeline assembly, and 21 test sites in Links. | The suffix suggests a second variant, and the tombstones would make the name permanent | `git grep WithMutationValues` is empty. The S-13 rows and V-BOUND pass. | S-13 |
| G-18 | F-024 | Unexport the five `valuecodec` identity and map helpers. Delete the `revisionprovider` error aliases and use `rollbackcontract` directly. Unexport `RecordLinkItemRef`. | I | An exported name promises a consumer. These have none outside their package, and the aliases restate another owner's contract. | Each package's surface shows its real consumers | None outside each package | Accidental dependencies accumulate | The §14.1 scan finds no export used only by its own package, apart from types in exported signatures. The S-14 rows and Go lint pass. | S-14 |
| G-19 | F-025 | `NewStore` returns `(*Store, error)`, like `NewMutationStore` and `NewRecordReferences`. Entities receives its Links store from composition instead of building one per call. Assemblies handle the error once. `TestFreshLinkAdditionRefusesMergedEntities` asserts the error. | I, T | Error-returning constructors are the repository convention. S-08 chose a panic so as not to put dead error branches at five call sites, three of them inline. Two of those sites exist only because Entities constructs per call. Composing the store once removes them. This revises the S-08 decision. | One failure contract per type. Entities' dependency on Links shows in its composition. Construction failures follow the existing startup error path. | Internal Go API in Links, Entities `hostidentity` and three assemblies. No behavior change for well-formed composition. | Two failure modes for one type, and a hidden cross-owner dependency | `git grep 'links.NewStore('` finds calls only in composition code and tests. The S-15 rows and V-BOUND pass. | S-15 |
| G-20 | F-026 | Add a package comment to every Links package naming its responsibility and governing clauses. Document every exported declaration in `links`, `facts`, `vocabulary` and `partyassignment`. Move `MergedEntityFacts` next to `Store`. | I, D | Core 01 REQ-01-004–005 asks for an independently understandable boundary. Go doc is what other owners read. | Ownership and invariants live with the code, and this tracker can shrink | Comments and one declaration move. No staticcheck configuration change; that would be a repository-wide decision. | Knowledge stays in the tracker and the specification only | A mechanical scan finds no undocumented package or exported public declaration. Go lint passes. | S-16 |
| G-21 | F-028 and residue | Remove the five empty directories with `rmdir`, which refuses a non-empty directory. Recheck unused code, stale names, routing and generated drift after S-11 to S-16. Refresh §2 and §8. | L, D, P | Moves since August left these directories, and every structural slice can orphan code | The working tree matches the repository, and the inventory matches the code | None. The directories are untracked. | Phantom packages and stale inventory | `find internal/modules/links -type d -empty` is empty. Go lint, generated drift and, on any routing change, V-CATALOG pass. | S-17 |
| G-22 | F-029 | At session E close, make §1 a one-screen statement of current state and open items. Show only current facts in §§2, 4, 5 and 8. Move the sessions A to D planning tables and slice records into a closing history part without deleting any evidence. | D | Readers must cross four sessions to find current state | Later sessions start from current facts | Documentation only | Later sessions act on superseded rows | Every run ID from sessions C to E still appears. `make lint-markdown` passes. | S-18 |
| G-23 | SP-1, G-07 | Carried forward unchanged | S | Approval belongs to the owner | — | None until adopted | Acceptance stays silent on the read's normative rules | Recorded as awaiting approval | — |

### 14.3 Phases and workstreams

Each slice is one workstream. The tracker is updated after each slice and before the next begins. The slices run in one chain. S-14 depends only on S-10 and may run earlier if nothing else is in flight.

| Phase | Slice | Depends on | Sequencing | Risks | Exit criteria |
| --- | --- | --- | --- | --- | --- |
| P1 Evidence | S-10 | RB-005 | First, so later slices change code under evidence | A case exposes nonconformance. Record it and fix it before S-11 if it is Links-owned. | G-14 validation met |
| P2 Public surface | S-11 | S-10 | Before S-12, because both edit the vocabulary guard | A call site picks the wrong token. The compiler catches spelling, and the owner rows catch semantics. | No root token surface. Rows, V-BOUND and Go lint pass. |
| P2 Public surface | S-12 | S-11 | Before S-13, which needs the freed names | Deleting a rule that protects an invariant | Only structural Links rules remain. Checker tests pass with synthetic fixtures. |
| P2 Public surface | S-13 | S-12 | After the guards | A missed call site, which the compiler catches | No `WithMutationValues`. Rows pass. |
| P2 Public surface | S-14 | S-10 | Any time after S-10 | None outside the packages | Scan clean. Rows pass. |
| P3 Construction | S-15 | S-13, because both edit `party_assignments.go` | After the renames | Entities' ordered assignment actions, and startup composition | One contract. No per-call construction. Rows pass. |
| P4 Documentation | S-16 | S-11, S-13, S-14, S-15 | After every API change | Comments describing superseded names | Documentation scan clean |
| P5 Residue | S-17 | S-16 | After every code slice | Orphaned helpers and routing drift | G-21 validation met |
| P6 Validation and handoff | S-18 | S-17 | Last | Losing evidence while consolidating | §14.5 met |

Selection rules for every slice:

- Run the rows that the slice's §14.6 record names. Each slice includes V-BOUND when it adds SQL text, policy or cross-owner calls, and Go lint when it removes or renames code.
- For a slice that touches several owners (S-11, S-13, S-15), take the rows of each changed package from `make task-guide OWNER=<owner> DETAIL=rows`. Size the selection with `make test-affected` before choosing anything broader.
- Prove new subtests with a probe or mutation run, because passing runs keep no subtest output.
- No `make check`, `ci` or release run is planned. Broaden only for a concrete risk that the targeted rows cannot cover, and record the reason first.

### 14.4 Compatibility and migration summary

No slice changes a wire contract, stored data, a migration, an authored contract or a generated output, apart from routing for any new test row. Internal Go API changes reach Timeline, Artifacts, Evidence, Assessments, Tasks/Decisions, Entities and five assembly packages in S-11, S-13 and S-15. Policy changes are confined to Links rules (S-11, S-12) and the two checker test files (S-12). The only behavior change is in S-15, where a store composed without merged facts fails with an error instead of a panic.

### 14.5 Completion criteria for session E

1. G-14 to G-22 are resolved, with evidence in §14.6. G-23 awaits approval.
2. No wire contract, stored data, migration, authored contract or generated output changes, except routing for new test rows.
3. Each slice's rows pass after its last edit. Any rerun follows a diagnosis.
4. The §14.1 scan finds no package-local export outside exported signatures. No `links.LinkType`, `links.LinkProvenance` or `WithMutationValues` identifier remains. U1000 passes.
5. The boundary policy holds no Links tombstone rule. V-BOUND and the checker tests pass.
6. Every Links package has a package comment, and every exported declaration in the public packages has a doc comment.
7. `make lint-markdown` passes, and every change it makes is reviewed.
8. The final diff touches only the paths named in §14.6.

### 14.6 Session E slice records

Slice records are appended below as each slice completes.

#### S-10 record: direct evidence for Links-owned guarantees (G-14)

**Outcome.** The four guarantees already have direct evidence in registered rows, so S-10 adds no test code. A new test would duplicate assertions and add a row to maintain. S-10 maps the rows into §8 as V-RESTORE, V-TAGLABEL, V-SUPPORT and V-ANCHOR, and resolves F-027.

| Guarantee | Evidence | Mutation | Failure observed |
| --- | --- | --- | --- |
| `TimelineTagLabelsAreCanonicalTx` refuses non-canonical labels on active and tombstoned bindings | V-TAGLABEL: `TestRestoreRejectsBypassedReferentialIntegrity_Integration`, subtest "Timeline tag labels on a migrated target". Recovery is the function's only caller, and the subtest restores canonical, non-canonical active and non-canonical tombstoned labels. | Skip the canonical check | Both non-canonical subtests fail at `postgres_integrity_integration_test.go:133`: the restore admitted the binding. The canonical subtest passes. |
| Restoring a deleted endpoint refreshes the counterpart its deletion hid | V-RESTORE: `TestHistoryProjectionDependencies_Integration` deletes and restores an Evidence endpoint and requires the Timeline counterpart's `record_changed` intent | Join `ProjectionDependentsTx` to live endpoints only | Fails at `integration_test.go:133`, the restore step: no dependent intent |
| The assessment support applier writes `supported_by` links | V-SUPPORT: `TestAssessmentsCreateAndProjection` | Apply no support links | `assessment.supporting_link_count` is 0, want 2 |
| A non-Timeline Evidence anchor gets a field-less `attached_evidence` link | V-ANCHOR: `TestEvidenceAnchoredCreateAttachesAnchor` | Write `references_record` instead | The host, identity and task-request subtests find no anchor relationship |

**Deviation.** G-14's validation counts three §4 TODO rows. The third, "Bulk, paste, conflicts and save state", is a G-12 precondition for changing replay, conflict resolution, pending state or batch atomicity. Session E changes none of those, so the TODO stays as written. S-13 renames collection methods that those paths call. The compiler checks the rename, and S-13 selects the affected owners' rows.

**Runs.** All passed on unchanged code: `links-s10-base-{recovery,revisions,assessments,workbook}-20261221-0225`. The Revisions run replayed an exact cache record from session D; the other three executed. With the mutations applied and `CARTULARY_HARNESS_CACHE_MODE=off`, `links-s10-mut-{recovery,revisions,assessments,workbook}-20261221-0240` each failed exactly the named assertion. The mutation script restored the four product files, and `git status` showed them clean. The `-0225` and `-0240` suffixes are labels, not times. Both sets ran between 02:10 and 02:22 UTC.

**Paths changed.** This tracker only.

#### S-11 record: one public vocabulary (G-15)

**Change.** Deleted the root package's 17 vocabulary constants from `store.go`, and the `LinkType` and `LinkProvenance` aliases and the `ParseLinkType` and `ParseLinkProvenance` wrappers from `commands.go`. Commands, results and callers now name `vocabulary.LinkType` and `vocabulary.LinkProvenance` directly. A scratchpad tool built on `go/ast` rewrote 28 files: it deleted the declarations, qualified unqualified uses inside the root package, retargeted `links.` selectors elsewhere and fixed imports. `gofmt` and a regrouping pass put each new import in the local import group. The `links-iteration3-no-open-vocabulary-construction` rule now names `vocabulary.LinkProvenance(` and `vocabulary.LinkType(`. The checker matches by substring, so the rule also covers the `linkvocabulary` import alias. No production file converts that way today.

**Scope.** Before the edit, root-vocabulary identifiers appeared outside the root package in 19 files, and the root package used them unqualified in 9 more. After the edit, `git grep` finds no `links.LinkType`, `links.LinkProvenance`, `links.ParseLinkType` or `links.ParseLinkProvenance` in Go, harness or policy files. The deleted names were aliases of the vocabulary names, so no behavior changes. `go build ./...` and `go vet` of the 25 packages that import `links` or `vocabulary`, test files included, passed before the harness runs.

**Rows.** One selection per changed package, so each package's test binary compiles under the harness and the rewritten call sites run. All passed, with no cache hits:

| Run | Rows |
| --- | --- |
| `links-s11-boundary-20261221-0226` | V-BOUND (`module.records.architecture.boundary`) |
| `links-s11-lint-go-20261221-0226` | `make lint CHECK=go`, including U1000 |
| `links-s11-links-20261221-0226` | V-STORE, V-LOCK, V-MERGED |
| `links-s11-reporting-20261221-0226` | `module.reporting.unit.logical_support_target_provider_composition_62b6d3190a` |
| `links-s11-tasksdecisions-20261221-0226` | `module.tasksdecisions.composition.link_facts_adapter_is_copy_safe_3f86c2a1d4`, `module.tasksdecisions.integration.direct_reference_concurrency` |
| `links-s11-artifacts-20261221-0226` | `module.artifacts.linked_notes.note_association_resource`, `module.artifacts.collection_semantics.artifact_collection_mutations_preserve_typed_col_ab3546b03e` |
| `links-s11-entities-20261221-0226` | `module.entities.integration.entity_party_assignment_writes_preserve_authorit_9fb842a70d` |
| `links-s11-timeline-20261221-0226` | `module.timeline.integration.real_http_create_patch_review_supersede_replay_m_37e5c78ca1` |
| `links-s11-workbook-20261221-0226` | V-ANCHOR |

The run IDs carry the launch time, read from `date -u` just before launch. The retargeted rule is proven by the S-12 probe, which also covers its rename.

**Paths changed.** `internal/app/reportingassembly/{links,links_test}.go`, `internal/app/tasksdecisionassembly/{field_references_test,link_facts_test}.go`, `internal/app/timelineassembly/relationship_adapters.go`, `internal/app/workbookassembly/evidence_anchors.go`, `internal/modules/artifacts/{mutation_collections,mutation_create,note_association_mutation,note_associations,note_associations_integration_test}.go`, `internal/modules/entities/hostidentity/party_assignments.go`, `internal/modules/links/{association_lookup,collection_actions,collection_lock_test,collection_mutations,commands,endpoint_lock_test,field_refs,merged_endpoint_test,party_assignment_facts_test,record_link_commands,record_reference_window,record_references,store,store_test}.go`, `internal/modules/tasksdecisions/{mutation_collections,mutations}.go`, `tools/backend_module_boundaries.json`, this tracker.

#### S-12 record: structural guards replace tombstones (G-16)

**Change.** Deleted eight Links rules from `tools/backend_module_boundaries.json`:
- five declaration tombstones: `links-retired-production-declarations` (45 names), and the `links-iteration3-retired-` conflict, codec, provider-wrapper and source-state rules;
- one import tombstone: `links-retired-incidentbundle-package-import`, for a package that no longer exists;
- two call tombstones: `links-iteration3-retired-conflict-calls` and `links-retired-string-mutators`. The latter had no `scan_paths`, so it forbade `.Tags(` and 21 other method names in every backend package.

F-023 counted nine rules. The ninth is the vocabulary rule, which guards a structural invariant and stays. Four Links rules remain, each guarding a structural invariant:
- `links-valuecodec-no-postgres-dependency` keeps the codec pure;
- `links-source-tables` lets only Links and maintenance code touch `record_links` and `record_tags`;
- `links-retained-field-facts-read-only` keeps `facts` from writing;
- `links-no-open-vocabulary-construction` forbids converting arbitrary values to the closed vocabulary types. It is renamed from `links-iteration3-no-open-vocabulary-construction`, because the iteration label was session history. No file referenced the old ID.

The Entities-owned `entity-mentions-no-links-implementation` is unchanged. The compiler now stops any reintroduced use of a deleted name. The tombstones only blocked reusing names, and S-13 needs four of them.

**Checker tests.** The two checker test files used five Links rule IDs as fixtures.
- `test-backend-boundary-admission.mjs` checked a package-root declaration rule through `links-retired-production-declarations`. A synthetic `fixture-root-declarations` rule now covers the case. It adds a nested-path case, because a single star matches one path segment.
- `test-backend-boundary-mechanics.mjs` lost its four Links cases. The remaining cases there still cover each mechanism those cases exercised: an unexported symbol (`database-migrations-single-lock-policy-owner`), several scan paths (`targeted-migrations-remain-pgtest-only`) and a test file (`database-migrations-no-retired-state-helpers`).

**Probes.**
- `links-s12-probe-boundary-20261221-0230` appended `var _ = vocabulary.LinkType(1)` to `commands.go`. V-BOUND failed with exactly one violation, `forbidden_go_call` on `vocabulary.LinkType(` in that file. That proves both the S-11 retarget and the rename.
- `links-s12-probe-checker-20261221-0232` ran with the cache off and the nested case expecting one violation. Only "backend policy: newly effective root declaration, import and token rules" failed, at the nested assertion.
- After each probe, the file was restored byte for byte.

**Checks.** All passed:
- `links-s12-boundary-20261221-0232`: V-BOUND;
- `links-s12-lint-scripts-20261221-0232`: `make lint CHECK=scripts`;
- `links-s12-checker-20261221-0232`: `harness.command_surface.behavior.owner_boundaries`, which runs `harness.harness_boundary_contract` with both checker files;
- `links-s12-generated-20261221-0232`: `make source-check CHECK=generated`.

The checker row and generated drift executed, with no cache hits. The boundary run replayed one unit that does not read the policy and executed the boundary check.

**Paths changed.** `tools/backend_module_boundaries.json`, `tools/harness/static-analysis/tests/test-backend-boundary-admission.mjs`, `tools/harness/static-analysis/tests/test-backend-boundary-mechanics.mjs`, this tracker.

#### S-13 record: canonical collection method names (G-17)

**Change.** Dropped the `WithMutationValues` suffix:
- `ApplyRecordRefCollectionWithMutationValuesTx`, `ApplyPartyRefCollectionWithMutationValuesTx` and `ApplyTagCollectionWithMutationValuesTx` are now `ApplyRecordRefCollectionTx`, `ApplyPartyRefCollectionTx` and `ApplyTagCollectionTx`;
- `SyncFieldReferenceWithMutationValuesTx` is now `SyncFieldReferenceTx`;
- the private `applyReferenceCollectionWithMutationValuesTx` is now `applyReferenceCollectionTx`.

S-12 had freed the names, and none was declared anywhere before the edit. The consumer ports renamed with the Links store are Artifacts `mutation_shared.go`, Tasks/Decisions `import_create.go` and `mutation_capabilities.go`, and Timeline `ports.go`. The Timeline assembly adapter that implements Timeline's port was renamed too. All 46 occurrences in 16 files changed with one token-boundary rewrite. Afterwards `git grep` finds no `WithMutationValues` outside this tracker. `go build ./...`, `go vet` of the changed packages and `gofmt -l` were clean before the harness runs. Behavior is unchanged.

**Rows.** All passed, with no cache hits:

| Run | Rows |
| --- | --- |
| `links-s13-boundary-20261221-0234` | V-BOUND |
| `links-s13-lint-go-20261221-0234` | `make lint CHECK=go` |
| `links-s13-links-20261221-0234` | V-STORE, V-LOCK, V-MERGED, V-ROUTE |
| `links-s13-artifacts-20261221-0234` | `module.artifacts.collection_semantics.artifact_collection_mutations_preserve_typed_col_ab3546b03e` |
| `links-s13-entities-20261221-0234` | `module.entities.integration.entity_party_assignment_writes_preserve_authorit_9fb842a70d` |
| `links-s13-tasksdecisions-20261221-0234` | `module.tasksdecisions.integration.direct_reference_concurrency`, `module.tasksdecisions.composition.mutation_and_import_composition_fails_closed_and_9add8849f4` |
| `links-s13-timeline-20261221-0234` | `module.timeline.integration.real_http_create_patch_review_supersede_replay_m_37e5c78ca1`, `module.timeline.store.successful_timeline_create_and_patch_each_write_686ca358f8` |
| `links-s13-workbook-20261221-0234` | `module.workbook.integration.shared_ingest_workbook_clipboard_paste_persists_5ae6dc0770`, the paste path named in the S-10 deviation |

**Finding for a later iteration (F-030).** `ValidateTagCollectionTx` ignores its context and transaction: it is a pure check. Artifacts calls it through a port next to the two reference validators, which do read the transaction. Making it a plain `ValidateTagCollection` would change an Artifacts port. The session E plan does not cover that, so S-13 leaves it.

**Paths changed.** `internal/app/timelineassembly/relationship_adapters.go`, `internal/modules/artifacts/{mutation_collections,mutation_shared}.go`, `internal/modules/entities/hostidentity/party_assignments.go`, `internal/modules/links/{collection_lock_test,collection_mutations,endpoint_lock_test,merged_endpoint_test,party_assignment_facts_test,store_test}.go`, `internal/modules/tasksdecisions/{import_create,mutation_capabilities,mutation_collections,mutations}.go`, `internal/modules/timeline/{mentions_collections_store,ports}.go`, this tracker. Eleven of these files also carry S-11 edits.

#### S-14 record: narrow package-local exports (G-18)

**Change.**
- `internal/valuecodec`: unexported `ParseRecordLinkIdentity`, `ParseRecordTagIdentity`, `RecordLinkIdentity`, `RecordTagIdentity` and `StringFromMap`. Only code inside the package used them.
- `internal/revisionprovider`: deleted the `ErrTargetNotFound`, `ErrStaleTarget` and `ErrTargetNotReversible` aliases. The provider now returns the `rollbackcontract` errors by name. They are the same variables, so `errors.Is` results are unchanged.
- Root package: unexported `RecordLinkItemRef`. `RecordTagItemRef` stays exported because it is the public collection item reference.

**Scan.** The §14.1 declaration and reference scan was rerun over the production Links packages and finds 175 exported declarations. Every export without a reference outside its package appears in an exported signature, or is a member of a closed enumeration:
- result types: `RepointMergedLinksResult`, `RepointMergedTagsResult`, and `RepointLinksResult` and `RepointTagsResult` in `mergeeffects`;
- reference-read parameter types: `RecordReferenceDirection`, `RecordReferenceAccess`, `RecordReferencePresentations`;
- `MergedEntityFacts`;
- `EndpointRole` and its two values;
- `revisionprovider.Provider`;
- `vocabulary` constants.

S-11, S-13 and S-14 removed or renamed 34 production exports, so criterion 4 of §14.5 holds for exports.

**Rows.** All passed, with no cache hits:
- `links-s14-lint-go-20261221-0238`: `make lint CHECK=go`;
- `links-s14-links-20261221-0238`: V-CODEC, V-ITEM, V-PROVIDER, V-STORE (its rollback cases check `rollbackcontract.ErrStaleTarget` with `errors.Is`) and V-PLAN;
- `links-s14-workbook-20261221-0238`: V-REF, whose wire items carry `record_link:<uuid>`.

**Paths changed.** `internal/modules/links/internal/valuecodec/valuecodec.go`, `internal/modules/links/internal/revisionprovider/provider.go`, `internal/modules/links/{item_refs,record_references}.go`, this tracker.

#### S-15 record: one construction contract (G-19)

**Change.** `links.NewStore` now returns `(*Store, error)` and refuses absent merged facts with an error, as `NewMutationStore` and `NewRecordReferences` do. This revises the S-08 choice to panic. S-08 accepted the panic because an error return would have added dead error branches at five call sites. Two of those sites built a store on every Entities call. They now build it once at composition, so the other sites handle the error once.

**Entities.**
- `newMutationCore` builds the Links store with the owner's own merged facts and keeps it as `mutationCore.partyLinks`. It returns an error, and both constructors that use it, `NewStore` and `NewImportCreateFacade`, wrap that error.
- The store is passed explicitly to everything that uses it: the party assignment functions, the conflict preview, the two `apply…Patch` registry methods, and the `collectionFieldPatchApplier` type. The alias applier ignores the parameter.
- No `links.NewStore` call remains on an Entities request path.

The plan said Entities receives its store "from composition". Entities builds it in its own constructors rather than taking it from assembly. The store needs Entities' own merged facts, and an assembly-supplied store could carry the wrong facts.

**Assembly and tests.**
- The import registry, the Timeline bundle and the Workbook note association provider each build the store once and wrap the error with their existing composition message.
- Links tests share a `newStore(t)` helper in `store_test.go`.
- `TestFreshLinkAdditionRefusesMergedEntities` now asserts that `NewStore(nil)` returns an error and no store, in place of its `recover` block.
- The Artifacts note association test reuses one store across its paging fixtures. Before, it built one for every fixture.
- The Tasks/Decisions composition helpers build the store as they already build their field resolver.

**Behavior.** The one intended change: composing a Links store without merged facts now fails with an error instead of a panic. Nothing on a production path composes it that way.

**Rows.** All passed, with no cache hits:

| Run | Rows |
| --- | --- |
| `links-s15-boundary-20261221-0242` | V-BOUND |
| `links-s15-lint-go-20261221-0242` | `make lint CHECK=go` |
| `links-s15-links-20261221-0242` | V-MERGED, V-LOCK, V-STORE |
| `links-s15-entities-20261221-0242` | `module.entities.integration.entity_party_assignment_writes_preserve_authorit_9fb842a70d`, `module.entities.unit.the_host_identity_store_rejects_every_missing_or_55dc4a9f0e` |
| `links-s15-workbook-20261221-0242` | `module.workbook.catalog.collection_review_fields_use_collection_value_v1_4efe5fcdae`, the Entities party-label conflict preview |
| `links-s15-imports-20261221-0242` | `module.imports.unit.owner_create_registry_contract` |
| `links-s15-artifacts-20261221-0242` | `module.artifacts.linked_notes.note_association_resource`, `module.artifacts.linked_notes.note_associations_and_linked_notes_refuse_a_merg_3612f4e0d1` |
| `links-s15-tasksdecisions-20261221-0242` | `module.tasksdecisions.composition.mutation_and_import_composition_fails_closed_and_9add8849f4` |
| `links-s15-timeline-20261221-0242` | `module.timeline.integration.real_http_create_patch_review_supersede_replay_m_37e5c78ca1`, which composes the Timeline bundle |

**Paths changed.** `internal/modules/links/{store,store_test,party_assignment_facts_test,endpoint_lock_test,collection_lock_test,merged_endpoint_test}.go`, `internal/modules/artifacts/{merged_endpoint_integration_test,note_associations_integration_test}.go`, `internal/modules/tasksdecisions/mutation_composition_test.go`, `internal/app/importassembly/owner_registry.go`, `internal/app/timelineassembly/assembly.go`, `internal/app/workbookassembly/note_associations.go`, `internal/modules/entities/hostidentity/{construction,import_create,party_assignments,upsert,field_registry,patch_store,collection_conflict,scalar_conflict}.go`, this tracker.

#### S-16 record: package and API documentation (G-20)

**Change.**
- Added a package comment to the 11 Links packages that lacked one: the root, `facts`, `vocabulary`, the five `internal` packages and the three `testsupport` packages. `partyassignment` already had one.
- Documented the 96 exported declarations in `links`, `facts`, `vocabulary` and `partyassignment` that had no doc comment. The three constant blocks share one block comment each.
- Moved `MergedEntityFacts` from `record_references.go` to `store.go`, next to `Store`, which consumes it.

The comments state what each declaration does, as the code shows it. For example, `LoadRecordTx` returns the record's outgoing links and the supersedes links that point at it, not every link that involves the record. The `ValidateTagCollectionTx` comment states that it reads no state (F-030). No code changed apart from the move.

**Checks.**
- A scratchpad `go/ast` scanner lists packages without a package comment and undocumented exported declarations in the four public packages. It found 107 gaps before the edit and none after.
- A comment scan for the superseded names (`WithMutationValues`, the root vocabulary aliases, the S-14 names, `NewCoordinatorStore`, the iteration labels) found none in Links, Entities or assembly. The four other `panic` mentions describe unrelated test fixtures.
- `go build ./...`, `go vet` of the Links packages and `gofmt -l` were clean.
- `links-s16-lint-go-20261221-0246` (`make lint CHECK=go`) and `links-s16-links-20261221-0246` (V-ITEM, V-VOCAB) passed, with no cache hits.

**Paths changed.** 26 Go files under `internal/modules/links`: the root package's `association_lookup`, `collection_actions`, `collection_mutations`, `commands`, `incident_bundle_source_port`, `item_refs`, `merge_effects`, `record_link_commands`, `record_references`, `recovery_state`, `revision_provider_contribution` and `store`; `facts/{active,field_references,supersession}.go`; `partyassignment/{fact,fields}.go`; `vocabulary/vocabulary.go`; the package files of `internal/{mergeeffects,mutationvalue,revisionprovider,sourcestate,valuecodec}`; and `testsupport/{links.go,performancefixture/provider.go,portability/roundtrip.go}`. Also this tracker.

#### S-17 record: residue and local cleanup (G-21)

**Change.** Removed five empty, untracked directories with `rmdir`, which refuses a non-empty directory: `readshape`, `valuecodec`, `reportingprovider`, `revisionprovider` and `internal/incidentbundle` under `internal/modules/links`. Before removal, each had no entry and no tracked path, and they were the only empty directories under Links. Git never recorded them, so the removal has no diff and affects this checkout only.

**Residue.**
- `make lint CHECK=go` (U1000 included) passed after the last code edit, in S-16, so no orphaned helper remains.
- `git status` shows no untracked file.
- Session E added no test row and no routing input, so V-CATALOG does not apply.
- `links-s17-generated-20261221-0247` (`make source-check CHECK=generated`) passed with no regeneration. `links-s17-boundary-20261221-0247` (V-BOUND) passed after S-16 added text to 26 files. Both had no cache hits.

**Tracker refresh.**
- §2 now gives the file and test counts after session E, and the current surfaces of `collection_mutations.go`, `commands.go`, `item_refs.go`, `store.go`, `internal/revisionprovider` and `internal/valuecodec`.
- §8 describes V-BOUND by its structural rules and adds V-CHECKER for the boundary checker tests.
- F-028 is resolved.

**Paths changed.** This tracker. The directory removal leaves no tracked change.

#### S-18 record: validation, consolidation and handoff (G-22)

**Consolidation.** The tracker now leads with current state, and the session record follows it:

- §1 is a one-screen statement of status, module shape, production readiness and open items.
- §§2, 4, 5, 8 and 11 hold only current facts.
- §4's characterization column marks what S-01 covered, and keeps the rest as preconditions for changing each contract.
- §5 keeps the standing findings and F-030. The 17 resolved findings moved to §5A, which names the slice that resolved each one. F-007 no longer refers to the retired guards.
- §11 holds SP-1 and the restart procedure, moved from §10. The closed blockers moved to §11A.
- Everything else moved into the History part with its section number unchanged: the original §1 as §1A, then §§3, 6, 7, 9, 10, 12, 13 and 14, and the history parts of §8 as §8A.

A scratchpad script made the move. It compared the source and result before writing:

- every run ID of sessions C to E is still present;
- each of F-001 to F-030 appears exactly once;
- every source line survives, apart from the edits listed in this record.

**§14.5 criteria.**

| Criterion | Evidence | Result |
| --- | --- | --- |
| 1. G-14 to G-22 resolved, G-23 awaiting approval | G-14 S-10, G-15 S-11, G-16 S-12, G-17 S-13, G-18 S-14, G-19 S-15, G-20 S-16, G-21 S-17, G-22 this record. G-23 is SP-1. | PASS. G-23 awaits approval. |
| 2. No wire contract, stored data, migration, authored contract or generated output change | No changed path under `contracts/`, `db/`, `packages/`, `apps/` or `internal/gen/`, and no SQL file. No test row or routing input changed. `make source-check CHECK=generated` passed in S-12 and S-17. | PASS |
| 3. Rows pass after each slice's last edit | Each record's run table. The S-10 mutation runs failed by design. No other run failed, and nothing was rerun. | PASS |
| 4. Export scan, identifiers, U1000 | The rerun scan lists 195 exported declarations and methods. The 18 with no reference outside their package are types in exported signatures, the `EndpointRole` constants, or `vocabulary` enum members. `git grep` outside `docs/` finds no `links.LinkType`, `links.LinkProvenance` or `WithMutationValues`. `make lint CHECK=go`, which includes U1000, passed in S-16 after the last code edit. | PASS |
| 5. No Links tombstone rule, V-BOUND and checker tests pass | Links rules: `links-valuecodec-no-postgres-dependency`, `links-source-tables`, `links-retained-field-facts-read-only` and `links-no-open-vocabulary-construction`. `entity-mentions-no-links-implementation` is an Entities import boundary. V-BOUND passed in S-17, and V-CHECKER in S-12. | PASS |
| 6. Package and doc comments | The documentation scan reports nothing missing | PASS |
| 7. `make lint-markdown` | `links-s18-lint-markdown-20261221-0255`: 159 files checked, no fixes applied, spec-trace found nothing. The `git status` list and binary diff digests matched before and after. A final run after this row was filled in is recorded below. | PASS |
| 8. Final diff only in §14.6 paths | A scratchpad audit expanded every **Paths changed** entry in §14.6 and compared it with `git diff --name-only HEAD`. 68 changed paths, each named, none named but unchanged, no untracked file. `git diff --check HEAD` is clean after this consolidation removed an extra blank line at the end of the tracker. | PASS |

**Behavior.** Session E changed observable behavior in one place, as planned. Composing a Links store without merged facts now returns an error instead of panicking, and no production path composes it that way. No accepted input or produced output changed.

**Handoff state.**

1. Nothing in session E is committed. The working tree holds the 68 paths above and no other change.
2. SP-1 (§13.4) awaits approval by name.
3. No `make check`, `ci` or release run was made. Each slice's targeted rows covered its changes, and no change introduced a risk that only a broader suite would expose.
4. F-030 is the next candidate for a Links iteration. A later session starts with the §11 restart procedure and the §8 selections.

Final Markdown lint, after the last edit to this tracker: `links-s18-lint-markdown-final-20261221` passed, with no fixes and the tree unchanged.

**Paths changed.** This tracker.
