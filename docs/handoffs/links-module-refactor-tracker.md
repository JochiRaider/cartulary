# links Module Refactoring Tracker and Handoff

## 1. Current State

**Session H planned, 2026-12-21 UTC.** Sessions A to G are committed on `main`: session D as `09fb9a40c`, the session E plan as `15b509d94`, session E as `2f25c8cdc`, session F as `a7ded35b4` and session G as `5d2e0cbc8`. Session G, S-27 to S-34, ran on 2026-12-21, each slice under the owner's authorization of that slice, and the owner granted RB-009 for migration 00059. Its plan and slice records are §16, in the History part. The session H plan is §17. It was written as a documentation-only step, and no slice of it is authorized (RB-010). SP-1 awaits approval by name.

**Session F.** Every owner that writes a Links collection applies `actions[]` in request order, through one ordered reference command and one ordered tag command (S-19, S-20). Bundle preparation and merge repointing build nothing they discard (S-21). The history entry has one typed path and no reflection (S-22). Each stored row has one shape, one scanner and one statement home, `internal/rowstore`, and merge tag history comes from the stored rows (S-23, F-039). A missing Note association is a Links sentinel, and every read that crosses the boundary names itself in its error (S-24). Names, inventory and routing match the code (S-25). S-26 checked §15.5 and consolidated this tracker. The plan and slice records are §15, in the History part.

**Session G.** Session G removes redundant work and unused authority. S-27 characterizes first. Then session G admits each collection addition once per request (S-28), decodes each retained value once (S-29) and gives ensure a single lookup (S-30). It moves every root statement on the two tables into `rowstore` under a checked rule (S-31) and narrows the runtime grant (S-32). S-27 to S-34 are done. S-27 found that a create checked its fields in map order (F-047), and S-28 gave creates the field-key order that patches use. S-29 found that the merge recheck can fail on rows the table admits, so it stays, on the typed row. S-30 gave ensure one locked lookup and moved the association reads into `rowstore`. Ensure now checks its command before it reads. S-31 moved the root's last three statements on the two tables into `rowstore`. One policy rule per table now admits writes only in `rowstore` and `sourcestate`, and locks only in `rowstore`. S-31 also deleted a rule that restated Go's `internal/` rule. S-32 added migration 00059, which revokes the runtime `DELETE` on both tables, and the registered rollback test now round-trips it. S-33 folded the two duplicates and removed a production export that only the plan test used. S-34 checked §16.5 and consolidated this tracker. The plan and the slice records are §16.

**Session H.** Planned, not started. Session G left no unreachable function, no legacy marker and no unused export. What remains is narrower: a rule applied where it does not belong, work repeated after a write, and checks that cannot fail.

- Merge repointing applies the endpoint admission of a fresh addition to each link that it only transforms. By code reading, a merge then fails with an unmapped error when a link of the loser has a soft-deleted counterpart (F-048).
- One of the nine owner call sites of a single-link command maps the endpoint refusal that the command can return (F-049).
- Rollback reads back every row it has just written (F-050).
- One guard repeats its only caller's check, one interface has one implementation, two target checks cannot be reached, and the codec accepts two integer types that nothing sends (F-051).
- Three row reads lock without saying so (F-052), and `facts` repeats one read loop six times (F-053).

F-048 and F-049 rest on code reading, so S-35 characterizes both before any change. If it confirms F-048, the outcome for an endpoint-hidden link is the owner's decision (RB-011), and SP-2 states the recommended rule. The plan is §17.

**Module.** `internal/modules/links` owns record links and record tags. The public packages are:

- the root `links`: writes, the record-reference read, merge coordination, and the history, bundle and recovery contributions;
- `facts`: read-only source facts for other owners;
- `vocabulary`: the closed link type and provenance vocabularies;
- `partyassignment`: assignment fields and facts.

Private packages under `internal/` hold the canonical history codec (`valuecodec`), the history entry (`mutationvalue`), merge repointing (`mergeeffects`), rollback (`revisionprovider`), bundle and recovery state (`sourcestate`) and every statement on the two tables outside `facts` and `sourcestate` (`rowstore`). Every package has a package comment that states its ownership.

**Production readiness, as §14 defines it.**

| Property | State | Evidence |
| --- | --- | --- |
| Every Links-owned guarantee has evidence that fails when the guarantee breaks | Met for the mapped guarantees. §4 lists the characterization a change to an untouched contract needs first. | S-10; §8 V-RESTORE, V-TAGLABEL, V-SUPPORT, V-ANCHOR |
| One public name per concept | Met | S-11, S-13 |
| No exported symbol exists only for its own package | Met | S-14 and S-18 export scans |
| Boundary policy states invariants, not history | Met. Five structural Links rules remain since S-31, which replaced the `facts` read-only rule with one rule per table. | S-12; §8 V-BOUND, V-CHECKER |
| Construction fails in one documented way | Met. Every constructor returns an error. | S-15 |
| Ownership and invariants are readable from the code | Met. Package and API doc comments are in place. | S-16 |

**Production readiness, as §15 extends it.** Session F met all five properties. Each names the slice that met it.

| Property | State | Planned slice |
| --- | --- | --- |
| A collection command applies its actions in request order | Met. Links has one ordered reference command and one ordered tag command, and every owner passes request order. The S-19 case matrices pass in all four owners. | S-20 |
| Each addition is locked and admitted once per command | Met. The command locks the source and its additions in one statement and admits them once. The upsert no longer admits. | S-20 |
| No code computes a value that nothing reads | Met. S-21 resolved F-036 and F-037, S-22 resolved F-034. | S-21, S-22 |
| Each stored row has one shape, one scanner and one home for its statements | Met. One typed value, one scanner and one statement package per table (S-23). | S-23 |
| An error that crosses the Links boundary is a Links error with context | Met. No Links contract returns a driver sentinel, and each boundary read names itself (S-24). | S-24 |

**Production readiness, as §16 extends it.** Session G met all five properties. Each names the slice that met it.

| Property | State | Planned slice |
| --- | --- | --- |
| Each addition is locked and admitted once per request, and only an admitted collection can be applied | Met. Owners prepare each collection once and apply the prepared value, which only preparation makes and which applies once (F-041). | S-28 |
| Each operation decodes each retained value once and reads each row once | Met. Since S-29 the rollback provider decodes each target once and `mergeeffects` checks the typed row (F-042). Since S-30 ensure reads the link once, with the lock the upsert takes (F-043). | S-29, S-30 |
| Outside `facts` and `sourcestate`, every statement on the two tables is in `rowstore`, and the checker enforces where writes and locks may appear | Met. Since S-31 the root holds no statement on the two tables. `links-record-links-owner-access` and `links-record-tags-owner-access` admit writes only in `rowstore` and `sourcestate`, and locks only in `rowstore` (F-044). | S-30, S-31 |
| Boundary policy states only what the Go toolchain does not already enforce | Met. S-31 deleted `link-revision-provider-import`, which restated Go's `internal/` rule (F-045). | S-31 |
| On the two tables, the runtime role holds only the privileges that their owner uses | Met. Since S-32, migration 00059 revokes the runtime `DELETE`, and both tables have runtime class `table_read_insert_update` (F-038). | S-32, after RB-009 |

**Production readiness, as §17 extends it.** Session H plans six more properties. None is met yet.

| Property | State | Planned slice |
| --- | --- | --- |
| A merge transforms the loser's retained links. It applies no fresh-addition rule to them and takes no lock that the merge already holds. | Planned. Today each link passes the endpoint admission of a fresh addition in a statement of its own (F-048). | S-35, S-36, after RB-011 where S-35 requires it |
| A refusal that Links returns reaches the user as the owner's error for that refusal, or cannot reach that call site | Planned. One of nine call sites of a single-link command matches the endpoint refusal, and the others are not yet traced (F-049). | S-35, S-37 |
| Every write to the two tables returns the rows it stored, and no operation reads a row that it has just written | Planned. The four batch writes return a count or nothing, and rollback reads the rows back (F-050). | S-38 |
| No check repeats what its only caller established, no interface has a single implementation that nothing substitutes, and a function that locks says so in its name | Planned (F-051, F-052). | S-39 |
| Each `facts` read goes through one row loop that closes its cursor | Planned. Six loops, and eight hand-written closes in `active.go` (F-053). | S-40 |
| Every exported declaration in every Links package has a doc comment, and each vocabulary token is spelled in one place | Planned. Twelve declarations in private packages have none, and two files spell tokens that `vocabulary` owns (F-054). | S-41 |

**Open items.**

| Item | State | Where |
| --- | --- | --- |
| Session H execution | Not authorized. Each slice needs the owner's authorization. | §11 RB-010, §17.3 |
| Endpoint-hidden links at merge, and the proposed REQ-02-170 clause SP-2 | A decision is needed only if S-35 confirms F-048. SP-2 states the recommended rule, proposed only. | §11 RB-011, §17.2 |
| SP-1, the proposed AC-631 clause (G-23) | Awaits approval by name. No adopted line changes until then. | §11, §13.4 |
| Characterization preconditions, including bulk, paste, conflicts and save state | Required before a change to the named contracts. S-19 covered the collection-order part: §8 V-ORDER-*, V-CONFLICT and V-PASTE. | §4 |
| Owners next to Links that no session reviewed in depth | Generic bulk and paste execution, pending-save replay, the grid adapter, the generic import lifecycle and full recovery orchestration. Open them and their selectors before widening a slice to them. | §1A |

**Reading order.** Read §2 for the inventory, §4 for contracts, §5 for standing and open findings, §8 for validation selections, §11 for open questions and the restart procedure, and §17 for the session H plan, which sits before the History heading until session H closes. The part after the History heading records sessions A to G, with session F's plan and slice records in §15 and session G's in §16. Its sections keep their numbers, so references such as §13.5, §14.6, §15.7 and §16.7 still resolve.

## 2. Current-State Repository Inventory

Paths are relative to `internal/modules/links/`. After S-23, the 62 files comprise 34 production files, 24 test files and four test-support files. There are 32 top-level Go test functions. Session D added `coordinator.go`, `record_reference_window.go` and `record_references_test.go`. Session E added no file and removed five empty, untracked directories. S-20 added `collection_order_test.go` and S-22 added `projection_refresh_test.go`. S-23 replaced `field_refs.go` and `internal/revisionprovider/repository.go` with `internal/rowstore/links.go` and `tags.go`. S-31 replaced `record_reference_window.go` with `internal/rowstore/link_reads.go`, so the counts hold. Every Links package now has a package comment. No files are excluded. H indicates changes could affect authority, storage, authorization or atomicity. M indicates consumer or verification risk. L indicates isolated fixture support. A dash means no direct generated dependency or distinct contract was identified. Named contracts include indirect effects.

### Root production files

| Path | Current responsibility | Exported/public symbols or package surface | Inbound callers | Outbound dependencies | Tests touching it | Generated artifacts or contracts touched | Suspected target owner module | Risk level | Notes |
| --- | --- | --- | --- | --- | --- | --- | --- | --- | --- |
| `association_lookup.go` | Bounded explicit associations and ensure | `ErrAssociationNotFound`, `AssociationLookup`, `AssociationLink`, `ListAssociationsTx`, `LoadAssociationTx`, `EnsureAssociationTx` | Artifacts Note owner | pgx, rowstore, link commands | `TestNoteAssociationResource`, V-STORE, V-MERGED | Note association API | Links | H | Null field only. Ensure preserves existing provenance. A missing association is the Links sentinel, and other failures name the read (S-24). Since S-30 it holds no SQL: ensure looks the link up once, locked, and admits the endpoints only to create it. |
| `collection_actions.go` | Ordered collection commands, their preparation and admission | `ReferenceCollection`, `ReferenceAction` with `AddReference` and `RemoveReference`, `PrepareReferenceCollectionTx`, `PreparedReferenceCollection`, `ReferenceCollectionWrite`, `TagCollectionCommand`, `TagAction` with `AddTag` and `RemoveTag`, `TagText`, `RecordTagRef`, `ValidateTagCollection`, `CollectionValidationError` | Timeline assembly, Artifacts, Tasks/Decisions, Entities | Records, merged facts, partyassignment | Collection order and locks, assignments, merged endpoints | Collection actions | Links | H | Preparation locks the additions, and a named source, in one statement in canonical UUID order. A prepared collection is bound to its transaction and applies once. Borrowed transaction and field-scoped errors. |
| `collection_mutations.go` | Scalar sync and ordered reference and tag collection writes | `CollectionMutationResult` with `Mutations` and `ChangedTargetIDs`, `SyncFieldReferenceTx`, `PreparedReferenceCollection.ApplyTx`, `ApplyTagCollectionTx` | Source facades and adapters | pgx, rowstore, mutationvalue, valuecodec | Store, route, assignment, locks, order | Mutations and collection payloads | Links | H | Applying a prepared collection admits only a source that preparation could not name, then applies the actions in request order. Reference and tag writes have different projection paths. The tag create and delete constructors each name the record their operation addresses. No SQL since S-23. |
| `commands.go` | Typed commands and result access | `Mutation`, four commands typed with `vocabulary.LinkType` and `vocabulary.LinkProvenance`, `RecordLinkCommandResult.Mutation` | Source owners and assembly | vocabulary, mutationvalue | Store, merge, route | Relationship vocabulary | Links | M | Entries are immutable, so results return them without copying (S-22) |
| `coordinator.go` | Merge repointing and projection-dependency capability | `Coordinator`, `NewCoordinator` | Entity merge and Revisions assembly | None; its methods live in `merge_effects.go` and `projection_dependencies.go` | Merge, Entities and Revisions tests | Merge history and projection dependencies | Links | H | Holds no merged facts and has no write method |
| `history_projection.go` | Semantic history units | `projectLinkHistory`, `projectTagHistory` (private) | Revision contribution | historycontract | Contribution and route history | History units | Links | H | Distinct evidence-association kind |
| `incident_bundle_source_port.go` | Bundle contribution | `NewIncidentBundleSourcePort` | Incident portability assembly, test support | sourceport, sourcestate | Portability and contribution tests | Bundle v8 | Links | H | Thin owner entrypoint |
| `item_refs.go` | Format and parse opaque references | Record, Party and Tag item refs and parsers; private `recordLinkItemRef` | Source owners, Timeline adapter, reference read | UUID, strings | Item refs, Workbook integration | Item identity | Links | M | Keep item parsing independent of history admission |
| `merge_effects.go` | Merge effect facade | `Coordinator.RepointMergedLinksTx`, `Coordinator.RepointMergedTagsTx`, command aliases and results | Entity merge assembly | mergeeffects, mutationvalue | Merge, entity and Revisions tests | Merge history | Links | H | The commands alias the package's types (S-21). Copies mutations and invalidations on read. Passes only endpoint admission (S-23). |
| `projection_dependencies.go` | Bidirectional invalidation scope | `Coordinator.ProjectionDependentsTx` | Entity merge and Revisions assembly | pgx, rowstore | Merge and rollback evidence | Projection dependencies | Links | H | Endpoint deletion can hide an existing dependency. Every failure names the read (S-24). Since S-31 the statement is `rowstore.ListLinkedRecordIDsTx`. |
| `projection_mutations.go` | Refresh the records a write's links join | Private `publishProjectionEffectsTx` | Link and collection commands | `ProjectionRows` | `projection_refresh_test.go`, writer overlap, route integration | Projection refresh | Links | H | Each write passes the endpoints of the links it changed; sorted and deduplicated (S-22) |
| `record_link_commands.go` | Upsert, supersede and tombstone | `UpsertLinkCommandTx`, `InsertSupersedesCommandTx`, `TombstoneActiveLinkCommandTx` | Timeline, Evidence, Assessments, Artifacts | pgx, rowstore, valuecodec, mutationvalue | Store, endpoint locks, merged endpoints | Canonical mutations | Links | H | Preserve no-op and metadata patch semantics. Since S-30 upsert, ensure and supersede share the command check, the locked lookup and the insert step. Since S-33 the no-op test is the codec's `HasProvenanceAndConfidence`. |
| `record_references.go` | Authorization, eligibility, the window check and loop, and page assembly | `RecordReferences.List`, `NewRecordReferences`, DTOs, ports, `RecordReferenceFact` | Workbook assembly, Artifacts and Projections adapters | dbport, pgx, rowstore, envelopes, injected access and owner facts | Reference plan, cancellation, Workbook integration | `listRecordReferences` | Links | H | Each page re-derives authorization and eligibility. A failed read returns a zero page. Since S-31 `listRecordReferenceWindowTx` checks each window, reads it through `rowstore` and maps it to facts. No other production code reads a window. |
| `recovery_state.go` | Recovery contribution | `RecoveryStateContribution` | Recovery assembly | sourcestate, recoverystate | Source state contribution test | Recovery catalog | Links | H | Authoritative and transient inventory |
| `revision_provider_contribution.go` | Register both non-row targets | `RevisionProviderContribution` | Revision assembly | Revisions, revisionprovider, valuecodec | Contribution, history, rollback | Target catalog | Links | H | Validator, references, facets and inverses |
| `store.go` | Construction, endpoint locks, metadata policy and supersession checks | `Store`, `MergedEntityFacts`, `NewStore` and `NewMutationStore` (both return errors), `ProjectionRows`, `EndpointRole` and its constants, `EndpointUnavailableError`, `IsMergedEndpointTx`, `HasActiveIncomingSupersedesLinkForUpdateTx` | Application assembly, Entities | Records, enveloperead, rowstore, vocabulary, pgx | Store, locks, merged endpoint | Admission and storage | Links | H | Both writer modes refuse absent merged facts with an error. The supersedes lookup relies on its unique index (S-23). Since S-31 the lookup is `rowstore.LockActiveIncomingSupersedesTx`, and the file holds no SQL. Since S-33 one endpoint lock returns both envelopes. The active, fresh and supersedes checks build on it. |

### Facts, assignment and vocabulary

| Path | Current responsibility | Exported/public symbols or package surface | Inbound callers | Outbound dependencies | Tests touching it | Generated artifacts or contracts touched | Suspected target owner module | Risk level | Notes |
| --- | --- | --- | --- | --- | --- | --- | --- | --- | --- |
| `facts/active.go` | Active snapshot reads | `FactReader.LoadIncidentTx`, `LoadRecordTx`, `LoadRecordsTx`, `ActiveFacts`, link/tag facts and `FactReadError` | Timeline, Assessments, Reporting, Tasks/Decisions assembly | Active views, pgx, vocabulary | Store and assembly tests | Snapshot facts | Links | H | Record windows include incoming supersession |
| `facts/field_references.go` | Retained field bindings | `FieldReferenceFact`, `LoadFieldReferencesTx` | Tasks/Decisions assembly | pgx, vocabulary | Field reference adapter tests | Inverse facts | Links | H | Includes endpoint-hidden relations |
| `facts/party_assignments.go` | Assignment hydration | `LoadPartyAssignmentsTx`, `LoadPartyAssignmentsForRecords` | Reporting assembly, Entities | Active view, partyassignment, vocabulary | Assignment and Entities integration | `record_party_assignment.v1` | Links | H | Reject malformed and duplicate state |
| `facts/supersession.go` | Retained supersession | `SupersessionFact`, `LoadRetainedSupersessionTx` | Tasks/Decisions assembly | pgx | Supersession adapter tests | Inverse lifecycle | Links | H | Excludes the relation's own tombstone |
| `facts/tag_labels.go` | Check canonical Timeline labels | `TimelineTagLabelsAreCanonicalTx` | Recovery integrity | fieldnorm, Links SQL view | Migration repair evidence, V-TAGLABEL | Restore integrity | Links | M | Includes deleted bindings. A failed read is a `FactReadError` (S-24). |
| `partyassignment/fact.go` | Immutable state and equality token | `State`, `Fact`, `NewFact`, `Validate` | Facts reader, Reporting | canonicaljson, UUID, time, SHA-256 | Party assignment facts and Reporting tests | Assignment state projection | Links | H | Preserve exact input and `rpa_` token |
| `partyassignment/fields.go` | Six assignment fields | `Fields`, `Field`, `IsField` | Collections, facts, Entities | strings | Assignment tests | Source field vocabulary | Links | M | Host and Identity by three assignment kinds |
| `vocabulary/vocabulary.go` | Closed tokens | Types, constants, parsers, `String`, `MarshalText` | Root, facts, merge, codec, adapters | fmt | Vocabulary and store tests | Link types and provenance | Links | H | Ten types, five provenances |

### Private implementation packages

| Path | Current responsibility | Exported/public symbols or package surface | Inbound callers | Outbound dependencies | Tests touching it | Generated artifacts or contracts touched | Suspected target owner module | Risk level | Notes |
| --- | --- | --- | --- | --- | --- | --- | --- | --- | --- |
| `internal/mergeeffects/merge_effects.go` | Repoint and deduplicate | Internal `RepointLinksTx`, `RepointTagsTx`, `LinkDependencies` (endpoint admission only), commands and results | Root merge facade | pgx, rowstore, mutationvalue, valuecodec | Merge, Entities and rollback | Merge mutations | Links | H | Retained attribution and pre-move tag targets. One tombstone path for every link (S-21). No SQL, and every history side is a stored row (S-23). A stored link that history cannot hold stops the merge, checked on the typed row (S-29). |
| `internal/mutationvalue/mutation.go` | Mutation grammar | `Value`, `NewRecordLink`, `NewRecordTag`, accessors | Commands, collections, merge | UUID, valuecodec | Mutation tests | Mutation carrier | Links | H | Sides are codec row values, kept as their canonical maps. Accessors return copies, and an absent side is an untyped nil. Targets must match the canonical grammar. |
| `internal/revisionprovider/provider.go` | Currentness and inverse planning/application | `NewProvider`, `Provider.DescribeTargetsTx`, `ApplyInversesTx`; returns the `rollbackcontract` errors directly | Revision contribution | Records, rollbackcontract, rowstore, valuecodec, fieldnorm, pgx | Store, Revisions integration | Non-row rollback | Links | H | Preserve affected records, evidence coupling and write order. No SQL since S-23: it plans runs and the row package writes them. Since S-29 each target is decoded once into a typed link or tag target, the stored row stays typed, and maps are built only for the results. |
| `internal/rowstore/links.go` | Every full-row `record_links` statement and its one scanner | Internal `LinkKey`, `ErrNotFound`, `InsertLinkTx`, `InsertFieldReferenceTx`, `GetActiveLinkTx`, `ListActiveFieldReferencesTx`, `LockActiveLinksOfRecordTx`, `LoadLinksTx`, `UpdateLinkMetadataTx`, `TombstoneLinkTx`, `TombstoneFieldReferenceTx`, `TombstoneLinksTx`, `RestoreLinksTx` | Root writers, mergeeffects, revisionprovider | pgx, pgtype, valuecodec, vocabulary | Store, locks, merge, route, rollback | Stored link rows | Links | H | One column list. Holds the field-reference tombstone's exact `records` read grant. Statements are literals or constant concatenations, which V-BOUND resolves. The package comment states the S-31 write and lock rules. |
| `internal/rowstore/link_reads.go` | The `record_links` reads that return a narrow projection | Internal `Association`, `AssociationWindow`, `ListAssociationsTx`, `LoadAssociationTx`, `ReferenceWindow`, `Reference`, `ListReferenceWindowTx`, `ListLinkedRecordIDsTx`, `LockActiveIncomingSupersedesTx` | The root's association, record-reference, projection-dependents and supersedes reads | pgx, vocabulary | V-STORE, V-ASSOC, V-PLAN, V-CANCEL, V-REF, V-RESTORE, V-ORDER-TIMELINE | Association, reference window and dependents reads | Links | H | The association reads since S-30, the rest since S-31. Each statement moved unchanged. S-33 removed `ReferenceWindowStatement`, which only the plan test used. |
| `internal/rowstore/tags.go` | Every full-row `record_tags` statement and its one scanner | Internal `InsertTagTx`, `GetActiveTagTx`, `LockActiveTagsTx`, `ActiveTagExistsTx`, `LoadTagsTx`, `RepointTagTx`, `TombstoneTagTx`, `TombstoneTagsTx`, `RestoreTagsTx` | Root tag collection, mergeeffects, revisionprovider | pgx, pgtype, valuecodec | Store, route, merge, rollback | Stored tag rows | Links | H | One column list. Each single-row write returns the stored row. The two batch writes, `TombstoneTagsTx` and `RestoreTagsTx`, do not (F-050). |
| `internal/sourcestate/manifest.go` | Relations, paths and invariant declarations | Private authored manifest and descriptor | Source port and preparation | sourceport | Manifest and contribution tests | v8 descriptor | Links | H | Two relations and three paths |
| `internal/sourcestate/port.go` | Export, staged application, validation and recovery | `NewSourcePort`, `RecoveryStateContribution` | Root contribution functions | sourceport, incidentportability, recoverystate, sqlshape, pgx | Round-trip and isolation tests | Bundle and recovery | Links | H | Actor rebinding and transient validation state |
| `internal/sourcestate/prepare.go` | Strict decoding and staged preparation | Private `prepareImport`, admission predicates and row helpers | Source port | valuecodec, fieldnorm, incidentportability | Preparation and portability tests | NDJSON, attribution and failures | Links | H | Multi-defect precedence. Admission builds no row value (S-21). |
| `internal/valuecodec/valuecodec.go` | Pure encoding, decoding, identity and transition validation | Target and operation constants; typed row values `RecordLinkMutationValue` and `RecordTagMutationValue` with `Map`, typed `Equal` and `Validate`, and the link's `HasProvenanceAndConfidence` (S-33); typed entries `RecordLinkMutation` and `RecordTagMutation` and their decoders; value decoders, `RecordTagTargetID`, `ParseRecordTagTargetID`, `HistoryRecordReferences`, `ValidateHistoryMutation`; a private member reader | Writes, merge, rollback, portability, mutation carrier | vocabulary, standard libraries, UUID | Codec, history, merge and portability | Canonical retained values | Links | H | PostgreSQL dependency forbidden. Sole encoder and parser of the tag history target. One typed value per table (S-22). A value decode reads members, then calls `Validate`, and validation is the entry decode (S-29). |

### Tests

The named tests are evidence entrypoints. Section 8 maps them to Make selections. Private helpers run under their parent tests.

| Path | Current responsibility | Exported/public symbols or package surface | Inbound callers | Outbound dependencies | Tests touching it | Generated artifacts or contracts touched | Suspected target owner module | Risk level | Notes |
| --- | --- | --- | --- | --- | --- | --- | --- | --- | --- |
| `admission_members_external_test.go` | Decode request fixtures | Private `testMembers`, `testReaderMembers` | Assignment and route tests | strictjson | V-LOCK, V-STORE | Request admission | Links tests | L | Fixture framing |
| `collection_lock_test.go` | Collection locking and refusal | Private `testCollectionTargetLocking` | `TestPartyAssignmentSnapshotSource` | Entities, envelopes, pgx, deadlines | V-LOCK | Target lock semantics | Links tests | H | Additions through the one reference command. Runs the ordered-command tests and the projection refresh evidence first. |
| `projection_refresh_test.go` | Records each write refreshes | Private `testProjectionRefreshEndpoints` and a recording projection | `testCollectionTargetLocking` | Entities, envelopes, decisions, parties, pgx | V-LOCK | Projection refresh | Links tests | H | Upsert, tombstone, supersedes, field reference and collection writes, and the writes that change nothing (S-22) |
| `collection_order_test.go` | Ordered collection commands and their locks | Private `testOrderedCollectionCommands` | `testCollectionTargetLocking` | Entities, envelopes, pgx, deadlines | V-LOCK | Action order, canonical lock order, removal-only locks | Links tests | H | Added in S-20 |
| `endpoint_lock_test.go` | Endpoint serialization and overlapping writers | Private `testFreshLinkEndpointLocks`, `testLinkProjectionWriterOverlap` and projection probe | Assignment and collection tests | Records, Entities, pgx | V-LOCK | Lock ordering | Links tests | H | Wait and revalidate |
| `export_test.go` | Expose the record-reference membership to the external test package | `RecordReferenceLinkTypesForTest` | Reference plan test | Root membership | V-PLAN | Query plan | Links tests | M | Test-only access. Since S-31 the plan test reads the window statement from `rowstore`. |
| `internal/mutationvalue/mutation_test.go` | Grammar and isolation | `TestMutationIsolatesConstructionAndReaders`, `TestMutationConstructorRejectsInvalidGrammar` | Go harness | mutationvalue | V-MUTATION | Mutation carrier | Links tests | M | Producer changes after construction, reader copies, copied entries and untyped-nil absent sides. S-25 dropped "Recursively" from the first test's name. |
| `internal/sourcestate/manifest_test.go` | Manifest exactness and copying | `TestManifestProjectsExactSourceStateSurfaceAndDefensiveCopies`, `TestManifestRejectsMalformedAuthoringMatrix` | Go harness | sourcestate | V-MANIFEST | Descriptor | Links tests | H | Reject malformed authoring |
| `internal/sourcestate/prepare_test.go` | Strict import, error order, opacity | `TestPrepareImportEnforcesStrictNDJSONAndExactMembers`, `TestValidationPriorityIsFixedAcrossMultipleDefects`, `TestPreparedValueIsOpaqueCopiedAndWrongTypesDoNotPanic` | Go harness | portabilitysupport, sourceport, incidentportability | V-PREPARE | Bundle validation | Links tests | H | Multiple simultaneous defects |
| `internal/valuecodec/valuecodec_test.go` | Shape, negative cases and operation matrix; the literal canonical maps of each typed value (S-22) | `TestDecodeRecordMutationValuesRejectLegacyShapes`, `TestDecodeRecordLinkMutationValueStrictNegativeMatrix`, `TestDecodeRecordTagMutationValueStrictNegativeMatrix`, `TestDecodedMutationValuesRetainEveryCanonicalField`, `TestRecordMutationValuesEmitCanonicalFreshMaps`, `TestHistoryMutationOperationMatrix` | Go harness | valuecodec | V-CODEC | History serialization | Links tests | H | S-04 uses literal tag targets for forward and inverse operations. Since S-29 the matrix also decodes each entry, and typed `Validate` and `Equal` cases agree with the canonical form. Since S-33, `HasProvenanceAndConfidence` compares only those two members, by value. |
| `item_refs_test.go` | Literal refs and strict parsing | `TestLinksItemRefsAreCanonical`, `TestLinksItemRefParsingIsStrict` | Go harness | Root item refs | V-ITEM | Item references | Links tests | M | Independent literal expectations |
| `merge_test.go` | Full-tuple deduplication and provenance; tag history against stored rows | `TestMergeDeduplicatesOnlyFullFieldAwareTupleCharacterization` | Go harness | PostgreSQL, fixtures, rollbackcontract | V-STORE | Repoint and inverse | Links tests | H | Retained creator and owner. Since S-23, a tag repoint under a nanosecond clock and its rollback. |
| `merged_endpoint_test.go` | Refuse fresh additions and stores without merged facts | `TestFreshLinkAdditionRefusesMergedEntities` | Go harness | Entities, Records, store fixtures | V-MERGED | Admission | Links tests | H | Host and Identity |
| `party_assignment_facts_test.go` | Assignment state, snapshot and lock entrypoint | `TestPartyAssignmentSnapshotSource` | Go harness | Entities, Parties, facts, workbooksupport | V-LOCK | Assignment source | Links tests | H | Runs both lock helper suites |
| `portability_test.go` | Reject unknown link members | `TestLinksIncidentBundleRejectsUnknownLinkMembersBeforeMutation` | Go harness | Source port, PostgreSQL, fixtures | V-STORE | Bundle shape | Links tests | H | Refuse before writes |
| `record_reference_plan_test.go` | Inspect actual SQL plans | `TestRecordReferenceWindowPlanIsSubjectDriven` | Go harness | PostgreSQL, the `rowstore` window read, the root membership, the store test's statement recorder | V-PLAN | Reference keyset | Links tests | H | Initial and continuation probes. Since S-33 it explains the statement and arguments that `rowstore.ListReferenceWindowTx` sends, captured by a recording transaction. |
| `record_references_test.go` | Cancellation of the reference read | `TestRecordReferenceReadStopsAtCancellation` | Go harness | PostgreSQL, storesupport, access and counterpart probes | V-CANCEL | Reference read | Links tests | H | Three cancellation points, each returning a zero page |
| `revision_provider_contribution_test.go` | Provider registration and reference projection | `TestRevisionProviderContributionOwnsLinkAndTagHistoryFacet_Unit` | Go harness | Revisions, owner contribution | V-PROVIDER | Association facets | Links tests | H | Both non-row targets |
| `route_projection_history_test.go` | Structured writes and cross-owner route effects | `TestTypedLinksAndTagsPersistAsStructuredRows`, `TestLinkTagProjectionHistoryQuery_Integration` | Go harness | Timeline, Workbook, server, socket, fixtures | V-STORE, V-ROUTE | HTTP, projection, history and events | Links tests | H | Both selections use services |
| `source_state_contributions_test.go` | Exact source and recovery inventory | `TestSourceStateContributionsRemainExact_Unit` | Go harness | Source and recovery ports | V-STATE | Bundle paths and recovery classes | Links tests | H | Asserts descriptor order |
| `source_state_portability_integration_test.go` | Strict import and validation isolation | `TestLinksSourceStateStrictRoundTripAndAtomicFailure_Integration`, `TestLinksBundleValidationCommitIsolation_Integration` | Go harness | pgx, portabilitysupport | V-STORE, V-BUNDLE | Bundle v8 | Links tests | H | Failure ordering and atomicity |
| `store_test.go` | Active views, validation and inverses | `TestActiveLinksAndTagsViewsV1Contract`, `TestRecordLinkOwnerValidation`, `TestFieldAwareLinkIdentityAndMergeCharacterization` | Go harness | Store fixtures, facts, rollbackcontract | V-ACTIVE, V-STORE | SQL views and mutations | Links tests | H | Includes target identity, wrong-record refusal, inverse order and stale state. Since S-24, the association sentinel for a field reference and an unknown link. Since S-30, the statements ensure sends. Since S-33, the recorder also keeps each statement's arguments, for the plan test. |
| `test_helpers_test.go` | Collection, SQL, history and canonical assertions | Private row, history and value checks | Root external tests | dbport, SQL, UUID | V-STORE, V-ROUTE, V-ACTIVE | Expected row and history shapes | Links tests | M | Keep expectations independent |
| `vocabulary/vocabulary_test.go` | Exact token round-trips and refusal | `TestLinkVocabularyExactRoundTrips`, `TestLinkVocabularyRejectsNonExactTokens` | Go harness | vocabulary | V-VOCAB | Closed tokens | Links tests | M | Reject malformed spellings |

### Owner-local test support

| Path | Current responsibility | Exported/public symbols or package surface | Inbound callers | Outbound dependencies | Tests touching it | Generated artifacts or contracts touched | Suspected target owner module | Risk level | Notes |
| --- | --- | --- | --- | --- | --- | --- | --- | --- | --- |
| `testsupport/links.go` | Seed, look up and assert links/tags | `LinkFixture`, IDs, `SeedRecordLink`, `SeedRecordTag`, `LookupActiveLink`, `RequireActiveLink` | Entities, Assessments, Revisions, Saved Views and Links tests | dbport, database/sql, sqlshape | Merge, source and integration tests | Fixture IDs | Links test support | M | Direct fixture SQL |
| `testsupport/performancefixture/production.go` | Validate fixture counts and stride | `NewProductionApplication`, `ProductionApplication.ValidateFixtureAssociations` | Performance fixture assembly | dbport | Assembly tests use the application interface. The live adapter is composed in `internal/testutil/appsupport/performancefixture/production.go` and runs under `harness.browser.integration.performance_fixture_snapshot_lifecycle` | Fixture expectations | Links test support | M | Checks stride 20 |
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
| Note associations and creation | Artifacts, Workbook, Links | REQ-01-675, `EnsureAssociationTx`, Note presentation | `TestNoteAssociationResource`, V-REF, V-NOTES | Preserve existing provenance, no-op ensure, replay and removal identity | H | GET/POST `/api/v1/records/{note_record_id}/note-associations`, POST `R/linked-notes`. Merged or deleted linked-note source yields the same 409 `record_deleted_use_restore` in the inspected test. A missing association is `links.ErrAssociationNotFound`, which Artifacts reports as the `actions` validation error (S-24). S-27: an add naming an existing association is a no-op whatever the provenance, with outcome `updated`, no change set and no history entry. A counterpart deleted since is refused as the `actions` validation error, and its link stays as it was. |
| View creation, query and patch | Workbook, Timeline and source owners | `routes.go`, test helpers, timeline relationship adapter | V-ROUTE, `TestEntityPartyAssignmentWrites_Integration` | Check item identity, row version, action order, replay and field validation | H | POST `V/rows`, POST `V/query`, PATCH `R`. Preserve `client_txn_id`, `view_schema_id`, `base_row_version`, `changes`, `data.row`, `data.change_set_id` and query `data.rows` where applicable. |
| Bulk, paste, conflicts and save state | Workbook, source owners, Revisions, browser | Operation catalog, Artifacts and Tasks/Decisions conflict adapters | Related collection tests only | TODO: establish exact cross-owner selectors before touching replay, conflict resolution, pending state or batch atomicity | H | POST `V/bulk-mutations`, `V/clipboard-paste`, `R/conflicts/{conflict_token}/resolve`. No Links-owned save controller identified. |
| Collection action order | Source owners, Links | Core 01 REQ-01-069 and Table 3.3.5-E, `PrepareReferenceCollectionTx` and `ApplyTx`, `ApplyTagCollectionTx`, the owners' action adapters | V-ORDER-ARTIFACTS, V-ORDER-TASKS, V-ORDER-ENTITIES, V-ORDER-TIMELINE, V-CONFLICT, V-PASTE, V-LOCK | Covered by S-19 and S-20: every owner that writes a Links collection runs one case matrix of actions that name an item twice, and V-LOCK runs it against the Links command | H | `actions[]` order is semantic and applies atomically (REQ-01-069). Every owner sends one ordered command per field, and the command cannot regroup. Conflict previews apply request order too. S-27 recorded which refusal a request names when several changes are refused. A request names the refused field whose key sorts first: a patch because admission sorts its changes, and a create since S-28 (F-047). |
| Supersession | Timeline, Tasks/Decisions, Links | `InsertSupersedesCommandTx`, retained supersession facts, REQ-02-168 | V-STORE, V-LOCK, assembly tests | Preserve same-family admission and superseded destination uniqueness | H | POST `R/supersede`. Timeline and Decision endpoints have owner-specific lifecycle rules. |
| Entity resolution, merge, row and query consequences | Entities, Timeline, Links | REQ-02-066, REQ-02-170, merge adapters and assignment actions | `TestEntityRelationshipContracts_Integration`, V-ENTITY, V-MERGE-STORE, V-ENVELOPE, V-ROLLBACK | Assert repoint, dedupe, survivor identity, version, history, current row facts and rejected replay. Required before a change to merge repointing: a loser link whose other endpoint is soft-deleted, incoming and outgoing, with and without a field key (F-048, S-35). | H | POST `/api/v1/entity-mentions/{entity_mention_id}/resolve` and `/api/v1/records/{survivor_record_id}/merge`. Preserve Host and Identity assignment ordering. |
| Fresh endpoints and concurrency | Links, Records and Entities | REQ-02-169, REQ-02-273, `validateFreshLinkEndpointsTx` | V-LOCK, V-MERGED | Preserve canonical UUID lock order, post-wait validation and no partial effects. Required before a change to an endpoint refusal or its mapping: for each owner call site, whether the refusal can reach the route and what the route then returns (F-049, S-35). | H | Borrowed `FOR NO KEY UPDATE` locks. Merged Host/Identity errors match deleted endpoints. Removal-only work acquires no add-target lock. Since S-20, V-LOCK probes the canonical order whatever the action order, and removal-only work against a held target. |
| Collection item identifiers | Links | `item_refs.go` | V-ITEM, V-REF | Round-trip canonical UUIDs and reject malformed, extra or wrong-kind members | H | `record_ref:<record-uuid>`, `party_ref:<party-uuid>`, `record_tag:<record-uuid>:<record-tag-uuid>`. The reference read emits `record_link:<link-uuid>`. |
| Link and tag storage | Links | Migration 00014, `internal/rowstore`, `collection_mutations.go` | V-ACTIVE, V-STORE, V-ITEM | Full nullable-field tuple uniqueness, normalized tag coalescing, no-op writes, tombstone identities | H | Directed same-incident distinct endpoints. No independent link row version. |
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
| F-006. Source owners use direct PostgreSQL | `links-source-tables` policy over facts, rowstore and sourcestate (since S-23; the root left in S-31), and since S-31 one access rule per table | H, accidental permission expansion | `intentional/no_action` | Links | Keep exact SQL grants and Records-owned envelope admission. Moving to a child package confers no implicit grant. |
| F-007. Production platform imports | dbport, fieldnorm, canonicaljson, recoverystate, sqlshape | M, infrastructure coupling | `intentional/no_action` | Existing platform owners | Keep business decisions in Links. The `links-valuecodec-no-postgres-dependency` rule keeps valuecodec free of pgx. Session E retired the name-based guards (S-12). |
| F-008. Writes can synchronously refresh linked rows | `publishProjectionEffectsTx` and injected `ProjectionRows` | H, partial effects | `intentional/no_action` | Links and Projections | Preserve transaction boundaries and error propagation. Do not introduce a second refresh for caller-composed writes. |
| F-009. Active and retained reads differ | `facts/active.go`, `field_references.go`, `supersession.go`, `projection_dependencies.go` | H, lost inverse dependencies | `intentional/no_action` | Links | Preserve each read's tombstone and endpoint predicates |
| F-010. Membership checked in two places | Workbook visibility check then `CanReadIncidentTx` within the read transaction | H, concealment or revocation regression | `intentional/no_action` | Incidents, Workbook and Links | Preserve both ordering and per-page checks |
| F-012. External generated contracts are sensitive to shape changes | Workbook OpenAPI and inspector inputs, Go/TypeScript projections | H, wire drift | `intentional/no_action` | Contract owners | No regeneration planned. Human review of authored inputs precedes any authorized generator changes. |
| F-013. Lock evidence is easy to miss | Assignment snapshot test calls both lock helpers | M, verification omission | `should_fix` | Links verification planning | Retain V-LOCK in selection guidance. No test redistribution proposed. Standing selection rule (G-08). |
| F-014. SQL fixtures and testutil imports exist in test support | `tools/test_support_inventory.json` excludes `links/testsupport` from runtime | M, leakage | `intentional/no_action` | Links test support | Keep runtime exclusion, local SQL fixtures and shared composition separate |
| F-015. Relevant tests span owner manifests | V-REF, V-ROLLBACK and V-BROWSER live outside `module.links` | H, missing evidence | `should_fix` | Verification planning | Preserve the cross-owner selections in §8. Standing selection rule (G-08). |
| F-017. Framework catalog understates current Links ownership | REQ-01-712, assignment facts, history providers, source and recovery ports | M, unjustified relocation | `intentional/no_action` | Links | Retain semantic contributions. The generic service template alone does not justify another facade. |
| F-048. Merge repointing admits retained links as fresh additions. Candidate, from code reading. | For each link of the loser that is not a self-link, `mergeeffects.RepointLinksTx` calls the injected `ValidateEndpoints`, which is the root's `validateActiveLinkEndpointsTx`: one `FOR NO KEY UPDATE` statement on both envelopes, through Records. The merge already holds both. `planMergeProtectedRecordIDsTx` collects every record linked to the survivor or the loser, and `LockDestructiveOperationRecordsNowaitTx` locks that set `FOR UPDATE` before any repoint. The composite foreign keys of migration 00014 guarantee that each endpoint exists in the link's incident. The check's one remaining effect is to return `EndpointUnavailableError` when a link's other endpoint is soft-deleted, and no merge code matches that error. The same merge repoints every resolved mention of the loser whatever the state of its source record (`entities/mentions/merge_repoint.go`). REQ-02-170 orders the repointing of active links, REQ-02-169 calls a link with a soft-deleted endpoint inactive and names the writes that lock endpoints without naming merge, and REQ-02-273 says that merge-time repointing is not a fresh addition. No clause says what a merge does with an endpoint-hidden link. A search of the eleven test files that exercise a merge, in Entities, Links and Revisions, found no case that soft-deletes a counterpart. | H if confirmed: a Host or Identity cannot be merged while a soft-deleted record still links to it, and the route answers with an internal error. M either way: one lock statement per link that changes nothing, 999 in the AC-668 envelope merge. | `must_fix` if S-35 confirms the refusal. `should_fix` for the repeated lock either way. | Links, with Entities for the route | S-35 characterizes it (G-39). S-36 fixes it (G-40), after RB-011 if the fix changes what a merge does. |
| F-049. An endpoint refusal is mapped at one of nine call sites. Candidate, from code reading. | The comment on `EndpointUnavailableError` says that an owner returns for it the error it returns for a soft-deleted endpoint. Nine call sites outside Links call a single-link command that can return it: `UpsertLinkCommandTx` (five), `InsertSupersedesCommandTx` (two), `EnsureAssociationTx` and `SyncFieldReferenceTx`. One, `workbookassembly/evidence_anchors.go:110`, matches the type. The other eight return the error unchanged. Preparing or applying a reference collection also returns it, but only for the source, which is the owner's own record. Whether each owner has locked and admitted both endpoints before its call, which would make the refusal unreachable there, was not traced. | M, a refusal that REQ-02-169 gives an owner mapping may reach the user as an internal error when an endpoint is deleted between the owner's check and the Links lock | `should_fix` | Links and each calling owner | S-35 traces each site (G-39). S-37 maps what a route can reach (G-41). |
| F-050. Rollback reads back the rows it has just written | `revisionprovider.ApplyInversesTx` writes through `writeRecordLinksTx` and `writeRecordTagsTx`. It then calls `rowstore.LoadLinksTx` and `LoadTagsTx` for the same IDs to build the after values, with two not-found branches that no input reaches. `TombstoneLinksTx` and `TombstoneTagsTx` return a count, and `RestoreLinksTx` and `RestoreTagsTx` return only an error. Every single-row write returns the stored row. | L, two statements per rollback, two unreachable branches and two write contracts in one package | `should_fix` | Links | Planned in S-38 (G-42) |
| F-051. Checks that cannot fail, a seam with one implementation, and decoding that nothing needs | `listRecordReferenceWindowTx` (`record_references.go:238`) rechecks the limit and direction that `List` admitted, for a window that its only caller builds from that request. `recordReferenceEnvelopes` has one implementation, `recordenvelope.Reader{}`, and nothing substitutes another. In `mutationvalue.validateTarget`, the default branch and the canonical-text test of a link target cannot be reached through `NewRecordLink` and `NewRecordTag`, which pass a constant kind and, for a link, `uuid.String()`. `valuecodec.nullableInteger` accepts `int32` and `int64`. The producers the survey found send `int` (typed values), `float64` (Revisions, from stored JSON) and `json.Number` (bundle import). | L, a branch that cannot run reads like a guarantee | `should_fix` | Links | Planned in S-39 (G-43). The integer cases are deleted only after a probe run. |
| F-052. Three row reads lock without saying so | `rowstore.GetActiveLinkTx`, `GetActiveTagTx` and `ListActiveFieldReferencesTx` take `FOR UPDATE`. The package's other locking reads are named `LockActiveLinksOfRecordTx`, `LockActiveTagsTx` and `LockActiveIncomingSupersedesTx`. | L, a caller takes a lock, and may wait, without seeing it. A lock-order review must read every statement. | `should_fix` | Links | Planned in S-39 (G-43) |
| F-053. `facts` repeats one read loop | Six row loops in five files, with 24 sites that wrap a failure in `FactReadError`. `active.go` closes its two cursors by hand at eight sites, because the second query needs the first cursor closed. `rowstore` reads rows through one generic collector, `collectRows`. | L, a new return path that forgets to close leaves the connection busy for the next statement | `should_fix` | Links | Planned in S-40 (G-44) |
| F-054. Residue | (a) `sourcestate.validateDatabasePreconditions` gives a check the incident argument by its position in the list (`index >= 2`). (b) The bundle version 8 is written in `port.go`, three times in the authored manifest and once in `validateManifest`. (c) `history_projection.go` spells `"attached_evidence"`, and `partyassignment/fact.go` spells four provenance tokens, all of which `vocabulary` owns. (d) Twelve exported declarations in private packages have no doc comment: three accessors of `mutationvalue.Value`, which are public through `links.Mutation`, two result types in `mergeeffects`, four declarations in `revisionprovider`, two in `sourcestate` and `valuecodec.HistoryRecordReference`. (e) `record_link_commands.go` writes the command identity and time check three times, and the tombstone command restates the endpoint tuple check of `validateRecordLinkCommand`. | L, drift between copies, and a private surface that explains itself less than the public one | `should_fix` | Links | Planned in S-41 (G-45) |
| F-055. This tracker cannot be read in one pass | With §17 the file is about 450 KB. The History part is about 330 KB of it, and the current part is about 80 KB plus §17. The restart procedure asks each session to read the tracker. | M, a session reads part of the record, or spends its context on history | `should_fix` | Documentation | Planned in S-42 (G-46) |

The target scan found no production testutil imports, grid vendor imports, standalone HTTP or socket registration, or second view-schema engine. The framework's generic module catalog omits several current source contributions. Its broad validation examples are optional under local targeted-check guidance. Fixture names and test suffixes are unreliable selectors. For example, the store-backed test that S-25 renamed `TestTypedLinksAndTagsPersistAsStructuredRows` was named `TestTypedLinksAndTags_Unit`.

## 8. Validation Plan

Run selections from the repository root. “Yes” marks the recommended baseline for the named area before a structural change. Conditional checks apply only to the affected behavior. Session records in §§13.5 and 14.6 hold every run so far.

| Validation layer | Command | Scope | Required before implementation? | Notes |
| --- | --- | --- | --- | --- |
| Discovery | `make task-guide OWNER=module.links DETAIL=rows` | Recheck current row identities | Yes, at implementation restart | Repeat discovery for affected peer owners |
| Unit V-CODEC | `make test-slice OWNER=module.links ROWS=module.links.unit.canonical_valuecodec_is_pure_and_exact_9181a7cf12` | Canonical shapes and operation matrix | Yes, tags | Preserve negative cases. Since S-29, typed `Validate` and `Equal` cases. Since S-33, `HasProvenanceAndConfidence` cases. |
| Unit V-ITEM | `make test-slice OWNER=module.links ROWS=module.links.unit.links_item_refs_are_canonical_ade3870b93` | Item identity | Yes, tags | Independent literals |
| Unit V-MUTATION | `make test-slice OWNER=module.links ROWS=module.links.unit.immutable_mutation_value_isolated_96e35c81c9` | Entry grammar and isolation | No | If mutation carrier changes. Since S-22, producer changes, reader copies, copied entries and untyped-nil absent sides. |
| Unit V-VOCAB | `make test-slice OWNER=module.links ROWS=module.links.unit.closed_vocabulary_exact_round_trips_3b5f179c21` | Exact tokens | No | If vocabulary changes |
| Unit V-PROVIDER | `make test-slice OWNER=module.links ROWS=module.links.unit.links_revision_contribution_owns_current_target_08116fb575` | History association and references | No | If contribution changes |
| Unit V-STATE | `make test-slice OWNER=module.links ROWS=module.links.unit.source_state_contributions_remain_exact_8d3f67c521` | Descriptor and recovery | No | If state inventory changes |
| Unit V-MANIFEST | `make test-slice OWNER=module.links ROWS=module.links.unit.source_state_manifest_is_immutable_and_exact_2e516fd3a4` | Manifest | No | If authored source declaration changes |
| Unit V-PREPARE | `make test-slice OWNER=module.links ROWS=module.links.unit.strict_portability_preparation_fails_closed_8617ab9352` | Strict preparation | No | If admission changes |
| Integration V-STORE | `make test-slice OWNER=module.links ROWS=module.links.store.typed_links_and_tags_persist_as_structured_rows_8daeea1ad1` | Field identity, merge, portability and writes | Yes, tags | Includes `TestTypedLinksAndTagsPersistAsStructuredRows`, named `TestTypedLinksAndTags_Unit` before S-25. Since S-23, the merge characterization's tag history and rollback under a nanosecond clock. Since S-29, subtest "retained refusals keep their precedence". Since S-30, subtest "ensure looks a link up once". |
| Integration V-ACTIVE | `make test-slice OWNER=module.links ROWS=module.links.integration.active_links_and_tags_views_v1_contract_eaf4aac3b7` | Active views and admission | No | `relationships.tags` evidence |
| Integration V-LOCK | `make test-slice OWNER=module.links ROWS=module.links.integration.party_assignment_source_facts_preserve_snapshot_963c86bbbb` | Assignment facts and locks | No | Includes collection and endpoint writer tests, since S-20 the ordered-command matrix and two lock probes, since S-22 the projection refresh endpoints of every link write, and since S-28 the prepared-collection cases |
| Integration V-MERGED | `make test-slice OWNER=module.links ROWS=module.links.integration.a_fresh_link_addition_refuses_a_merged_host_or_i_1c16e39c8d` | Merged endpoints | No | If fresh admission changes. Since S-30 it checks ensure as well as the upsert. |
| Integration V-ROUTE | `make test-slice OWNER=module.links ROWS=module.links.integration.link_and_tag_mutations_atomically_update_project_03f8283906` | Query, projection, history, rollback and socket | Yes, tags | `relationships.tags` evidence |
| Integration V-PLAN | `make test-slice OWNER=module.links ROWS=module.links.integration.the_record_reference_window_is_answered_from_sub_b44ac64863` | Subject-index plan | Yes, references | PostgreSQL initial and continuation plans. Since S-33 the test explains what `rowstore.ListReferenceWindowTx` sends, captured by a recording transaction. |
| Integration V-CANCEL | `make test-slice OWNER=module.links ROWS=module.links.integration.the_record_reference_read_stops_at_cancellation_7f018fe604` | Reference read cancellation | Yes, references | Added in session D |
| Integration V-REF | `make test-slice OWNER=module.workbook ROWS=module.workbook.integration.the_record_reference_read_conceals_every_unreada_6f161ff921,module.workbook.integration.the_record_reference_read_lists_exactly_its_memb_902cc4e76d` | Workbook reference route | Yes, references | `TestRecordReferencesConcealmentAndMergedCounterparts` and `TestRecordReferencesMembershipOrderAndPaging` |
| Integration V-ROLLBACK | `make test-slice OWNER=module.revisions ROWS=module.revisions.integration.merge_aware_change_set_rollback_restores_survivo_130bd55b07` | Merge tag targets and inverse | Yes, tags | `TestMergeChangeSetRollback_Integration` checks original addresses and exact inverse pairs |
| Integration V-ENTITY | `make test-slice OWNER=module.entities ROWS=module.entities.integration.the_explicit_merge_route_repoints_live_fan_out_p_0ec76e8044` | Entity merge route | No | If merge repointing changes |
| Integration V-MERGE-STORE | `make test-slice OWNER=module.entities ROWS=module.entities.store.explicit_merge_store_behavior_repoints_live_ment_0560122310` | Entity merge at the store: repointing, deduplication and counts | Yes, merge repointing | `TestExplicitEntityMerge_Unit`. Named in the session H plan. |
| Integration V-ENVELOPE | `make test-slice OWNER=module.revisions ROWS=module.revisions.integration.entity_merge_envelope_link_limit` | The AC-668 envelope merge: 999 links and 3,000 mutations, against the REQ-02-276 limits | Yes, merge repointing | `TestEntityMergeEnvelopeLinkLimit`. A change to what a merge records for each link changes its counts. Named in the session H plan. |
| Unit V-FACTS-TASKS | `make test-slice OWNER=module.tasksdecisions ROWS=module.tasksdecisions.composition.link_facts_adapter_is_copy_safe_3f86c2a1d4` | The Tasks/Decisions adapter over Links facts | No | If a `facts` read or its error changes. Named in the session H plan. |
| Integration V-BUNDLE | `make test-slice OWNER=module.links ROWS=module.links.store.bundle_validation_commit_isolation` | Transaction-local validation state | No | If bundle handling changes |
| Integration V-RESTORE | `make test-slice OWNER=module.revisions ROWS=module.revisions.integration.projection_dependencies` | Endpoint-hidden restore refresh | No | If `ProjectionDependentsTx` or restore dependencies change. Mapped in S-10. |
| Integration V-TAGLABEL | `make test-slice OWNER=module.recovery ROWS=module.recovery.integration.reset_preserves_crypto_format_identity` | `TimelineTagLabelsAreCanonicalTx` through the restore integrity check | No | Canonical, non-canonical active and non-canonical tombstoned labels. Mapped in S-10. |
| Integration V-SUPPORT | `make test-slice OWNER=module.assessments ROWS=module.assessments.store.http_create_replay_projection_publication_characterization` | Assessment `supported_by` links | No | If the support applier changes. Mapped in S-10. |
| Integration V-ANCHOR | `make test-slice OWNER=module.workbook ROWS=module.workbook.catalog.anchored_evidence_create_attaches_its_anchor_and_dfcabae866` | Evidence anchor relationships | No | If the anchor adapter changes. Mapped in S-10. |
| Integration V-ORDER-ARTIFACTS | `make test-slice OWNER=module.artifacts ROWS=module.artifacts.collection_semantics.artifact_collection_mutations_preserve_typed_col_ab3546b03e` | Ordered actions on Artifact record-reference, party-reference and tag fields | Yes, collection commands | Subtest "ordered actions" of `TestArtifactCollectionMutationContractMatrix`. Added in S-19. The full matrix since S-20. Subtest "refusal precedence" since S-27, with field-key order for creates since S-28. |
| Integration V-ORDER-TASKS | `make test-slice OWNER=module.tasksdecisions ROWS=module.tasksdecisions.integration.direct_reference_concurrency` | Ordered actions on Task linked records over HTTP | Yes, collection commands | Subtest "ordered collection actions" of `TestTaskDirectReferenceConcurrency_Integration`. Added in S-19. The full matrix since S-20. Subtest "request refusal precedence" since S-27, with field-key order for creates since S-28. |
| Integration V-ORDER-ENTITIES | `make test-slice OWNER=module.entities ROWS=module.entities.integration.entity_party_assignment_writes_preserve_authorit_9fb842a70d` | Ordered Host and Identity assignment actions over HTTP | Yes, collection commands | `exerciseEntityPartyActionOrder` in `party_assignment_order_test.go`. Mapped in S-19. |
| Integration V-ORDER-TIMELINE | `make test-slice OWNER=module.timeline ROWS=module.timeline.integration.real_http_create_patch_review_supersede_replay_m_37e5c78ca1` | Ordered Timeline tag and attachment actions, and collection previews | Yes, collection commands | `exerciseTimelineTagActionOrder`, `exerciseTimelineAttachmentActionOrder` and `exerciseTimelineCollectionPreviews`. Mapped in S-19. |
| Integration V-CONFLICT | `make test-slice OWNER=module.workbook ROWS=module.workbook.catalog.collection_review_fields_use_collection_value_v1_4efe5fcdae` | Same-field collection conflicts and their resolution for Artifacts, Tasks/Decisions and Entities fields | No | If a collection command, its validator or a conflict preview changes. Mapped in S-19. |
| Integration V-PASTE | `make test-slice OWNER=module.workbook ROWS=module.workbook.integration.shared_ingest_workbook_clipboard_paste_persists_5ae6dc0770` | Timeline and Entities clipboard paste and bulk mutation | No | Paste and bulk reach only Timeline and Entities. Mapped in S-19. |
| Integration V-ASSOC | `make test-slice OWNER=module.artifacts ROWS=module.artifacts.linked_notes.note_association_resource` | Note association resource over HTTP, including the S-24 missing-association cases | Yes, association path | Session G names it V-ASSOC. Subtest "an add keeps an existing association" since S-27. |
| Migration V-DDL | `make test-slice OWNER=module.database_migrations ROWS=module.database_migrations.unit.production_ddl_recurrence,module.database_migrations.integration.production_ddl_recurrence,module.database_migrations.integration.production_preflight_state_matrix` | Migration objects and their parity with the ownership manifest | Yes, migration or grant change | Above 29, registered tests run only the Downs that `TestCatalogRollbackAndForwardTraversal_Integration` round-trips, in the preflight row: 57, 58 and, since S-32, 59. The preflight row joined V-DDL in S-32. The `production_ddl_recurrence` integration row's `TestImportSourceIndexPreservesAssociationsAndPrivileges_Integration` shows that a cascade removes child rows that the deleting role cannot delete (S-27). |
| Integration V-ACL | `make test-slice OWNER=platform.postgres ROWS=platform.postgres.integration.purpose_identity_roles_and_acl` | Fixed roles, ownership and privileges against the manifest classes | Yes, grant change | Since S-32 it checks both Links tables against `table_read_insert_update`. |
| E2E/browser V-NOTES | `make test-slice OWNER=module.links ROWS=module.links.browser.the_notes_tab_supports_browser_visible_creation_ae6bdcc2da` | Linked Note creation | No | Notes exposure |
| E2E/browser V-BROWSER | `make test-slice OWNER=module.workbook ROWS=module.workbook.browser.referenced_by_is_reached_by_keyboard_and_its_ins_9e38f0b32d,module.workbook.browser.referenced_by_reads_nothing_while_collapsed_acro_aa78c687f5` | Reference request discipline, keyboard and focus | No | For browser-visible risk |
| Frontend unit V-WEB | `make test-slice OWNER=web.workbook ROWS=web.workbook.regression.the_referenced_by_region_reads_only_when_expande_947340fce6` | Reference component and controller | No | Recheck concurrent edits |
| Import-boundary/static V-BOUND | `make lint CHECK=backend-boundary` | Imports, capabilities, SQL and the five structural Links rules | Yes, structural movement | Same checker operation as `module.records.architecture.boundary` |
| Checker self-test V-CHECKER | `make test-slice OWNER=harness.command_surface ROWS=harness.command_surface.behavior.owner_boundaries` | Boundary checker tests, including the synthetic package-root declaration case | No | When boundary policy or checker fixtures change. Added in S-12. Since S-31 the Links policy test pins both per-table rules and the root's exclusion. |
| Generated drift | `make source-check CHECK=generated` | Affected projections | No | If generated inputs change, update authored inputs and use `make generate` under separate authority |
| Schema | `make source-check CHECK=schema` | Structured contracts | No | Only when relevant |
| Accounting V-CATALOG | `make source-check CHECK=catalog` | Test routing | No | Only on catalog changes |
| Full check | `make check` | Developer verification gate | No | Broaden only for a concrete uncovered risk or explicit request |
| Comprehensive | `make ci` | CI portfolio | No | No release claim here |
| Documentation | `make lint-markdown` | Repository-wide authored Markdown | No | For documentation changes. Sessions D and E and the session F planning step ran it with no fixes. |

### Evidence accounting and failure handling

The `module.links` manifest has 17 active rows, comprising eight unit, eight integration (including two store rows) and one browser. Session D added the V-CANCEL row. Session E added none. The verification contract declares `behavior_contract`, `source_contracts` and `incident_portability` under `module.links.verification`. The `relationships.tags` release obligation names V-ROUTE and V-ACTIVE. Preserve their identities and coverage. Test catalog and release assignments do not confer production ownership.

For an authorized test invocation, use a fresh explicit `CARTULARY_TEST_RUN_ID` and retain the native session, exact selection, source baseline, run root, summary and owning exit code. The default results parent is `.cartulary/test-results`. Inspect broad expansion before selection. Distinguish product failures from configuration, harness and infrastructure failures. Diagnose before retrying, reuse compatible checks and stop once the affected behavior is covered. A new top-level test needs an admitted selector. Prefer subcases of existing tests where they express the same behavior.

## 11. Open Questions and Blockers

SP-1 and SP-2 are the open questions. RB-010 and RB-011 are the open blockers, both for session H. Closed blockers RB-003 to RB-009 are in §11A.

| ID | Question or blocker | Why it matters | Needed authority or evidence | Current status |
| --- | --- | --- | --- | --- |
| SP-1 | Should AC-631 gain the clause proposed in §13.4? | REQ-01-712 and REQ-04-172 state the read's cancellation, no-effect, closed-incident, deployment-administrator and revoked-membership rules, but no acceptance criterion names them | Approval of SP-1 by name | `OPEN`, proposed only. S-01 supplies the evidence it would cite. |
| SP-2 | Should REQ-02-170 gain the clause proposed in §17.2? | REQ-02-170 orders the repointing of active links. No clause says what a merge does with a link whose other endpoint is soft-deleted. | Approval of SP-2 by name. S-35 would supply the evidence it cites. | `OPEN`, proposed only. It matters only if S-35 confirms F-048. |
| RB-010 | Session H execution is not authorized | S-35 to S-41 change production code and tests in Links and in the owners that call it. S-42 changes this tracker. | Authorization of session H, or of named slices | `OPEN` |
| RB-011 | `BLOCKED: missing characterization`, then the owner's decision, for the behavior change in S-36 | If S-35 confirms F-048, S-36 changes what a merge does when a link of the loser has a soft-deleted counterpart. The current outcome rests on code reading, and the specification does not state the right one. | S-35's observed outcomes. Then the owner's choice among the three outcomes in G-40: repoint the link (recommended, SP-2), leave it on the loser, or refuse the merge with a mapped precondition. | `OPEN`. It closes without a decision if S-35 shows that no merge reaches the refusal. |

### Restart procedure

This procedure moved here from §10 at session E close.

1. Start with `git --no-optional-locks status --short --branch --untracked-files=all`. Recheck HEAD, index, tracked diff, untracked content and the tracker contents against the previous session. Reconcile concurrent edits and preserve IDs and history.
2. Read changed guidance, governing clauses, target files, affected callers and verification surfaces before reusing findings. Recheck the target file count and applicable scope.
3. Confirm authorization for the specific slice. Use §8 discovery and select its minimum sufficient checks. Record exact runs and artifacts, then append new workstream entries without replacing earlier sessions.
4. Compare final content and index state with that session's baseline. Report unexpected changes without reverting other work.

## 17. Remediation Plan, Session H

Session H removes a rule that Links applies where it does not belong, the work it repeats after a write and the checks that cannot fail, and moves the module further toward a production-ready state. This section was written on 2026-12-21 UTC as a documentation-only step against `main` at `5d2e0cbc8`, with a clean tree. No code, test, policy, migration or generated file changed. Execution needs authorization (RB-010). One slice may also need the owner's decision on a behavior that the specification does not state (RB-011).

Session G left no unreachable function, no legacy marker, no unused export and no statement outside its home. What remains is narrower:

- merge repointing applies the endpoint admission of a fresh addition to each link that it only transforms, in a statement of its own, and by code reading it refuses a merge when a link's other endpoint is soft-deleted (F-048);
- one of the nine owner call sites of a single-link command maps the endpoint refusal that the command can return (F-049);
- rollback reads back every row it has just written (F-050);
- one guard repeats its only caller's check, one interface has one implementation, two target checks cannot be reached, and the codec accepts two integer types that nothing sends (F-051);
- three row reads take a lock that their names do not state (F-052);
- `facts` repeats one read loop six times and closes two cursors by hand (F-053);
- small residue: a positional argument rule, a repeated version literal, tokens spelled outside `vocabulary`, twelve undocumented exports and a repeated command check (F-054);
- this tracker cannot be read in one pass (F-055).

Session H keeps the properties in §§14 to 16 and adds six:

1. A merge transforms the loser's retained links. It applies no fresh-addition rule to them and takes no lock that the merge already holds.
2. A refusal that Links returns reaches the user as the owner's error for that refusal, or cannot reach that call site.
3. Every write to the two tables returns the rows it stored, and no operation reads a row that it has just written.
4. No check repeats what its only caller established, no interface has a single implementation that nothing substitutes, and a function that locks says so in its name.
5. Each `facts` read goes through one row loop that closes its cursor.
6. Every exported declaration in every Links package has a doc comment, and each vocabulary token is spelled in one place.

### 17.1 Survey method and results

The scans are survey aids. `make lint CHECK=go`, V-BOUND and the §8 rows remain the canonical checks. This step ran no test and no Make target except `make lint-markdown`. Every result below comes from reading the tree at `5d2e0cbc8`, so a result that describes behavior is a candidate until S-35 observes it.

| Check | Method | Result |
| --- | --- | --- |
| Unreachable functions and legacy markers | The S-33 `deadcode` result, which still applies because the tree is the session G commit, and `git grep` for legacy, compat, deprecated, transitional, fallback, TODO, FIXME and similar words in Links production code | None in Links |
| Discarded results and unused parameters | Blank assignments and blank parameters in Links production code | Two blank assignments, both kept: the middle result of `partyassignment.Field`, and the `attributedTable` column list that §16.1 kept. One blank parameter, which the history contract's signature requires. |
| Exported symbols and fields | A caller scan of every export of the four public packages outside Links, and a reader scan of every exported field | Every exported function has a production caller, and every `facts` field has a reader. `EndpointRole`, its two constants and the two fields of `EndpointUnavailableError` are read only by Links tests and by `Error()`. Kept, below. |
| Full read of the production code | All 34 production files, with their callers in Entities, Timeline, Artifacts, Tasks/Decisions, Assessments, Revisions and the assemblies | F-048 to F-054 |
| Merge repointing against the merge that calls it | `mergeeffects.RepointLinksTx` and the root facade; `entities/merge/transaction.go` and `admission.go`; `records/destructive_lock.go`; `entities/mentions/merge_repoint.go`; migration 00014; Core 02 §9, REQ-02-169, REQ-02-170 and REQ-02-273; the eleven test files that exercise a merge | The merge locks every record linked to the survivor or the loser before it repoints. Links then locks both endpoints of each link again, one statement per link, and requires both to be active. The foreign keys already guarantee existence and incident. The mention repoint in the same merge has no such rule. No test soft-deletes a counterpart before a merge. (F-048) |
| Errors that cross the boundary | Every Links error type and sentinel, and each place outside Links that matches one | `CollectionValidationError` is matched at four sites, `ErrAssociationNotFound` in Artifacts and `ErrRecordReferenceSubjectNotFound` in the Workbook assembly. `EndpointUnavailableError` is matched at one of the nine call sites of a single-link command. (F-049) |
| Statements per operation | The statements that each write, merge and rollback path sends, by reading | Rollback sends two reads after its writes, for rows that the writes could return. Merge sends one endpoint lock per link. No other path repeats a statement. (F-050, F-048) |
| Guards against their callers | Each validation in a private function, compared with what its callers have already checked | F-051 |
| Decoder inputs | Each type that `nullableInteger` accepts, against the producers of the maps it reads | `int`, `float64` and `json.Number` have producers. The survey found none for `int32` or `int64`. (F-051) |
| Locks against names | Every `FOR UPDATE` in `rowstore`, against the name of its function | Seven locking statements in six functions. Three of the functions are not named for the lock. (F-052) |
| Row loops | Every `rows.Next()`, `rows.Close()` and error wrap in `facts` | F-053 |
| Schema objects | The 15 indexes on the two tables, each against a constraint or a statement | Each is unique, backs a foreign key, or serves a statement by reading. `record_links_active_party_ref_dst_lookup_idx` serves the Parties delete and restore provider. No unused object was found, so no migration is planned. |
| Boundary policy | The five Links rules in `tools/backend_module_boundaries.json`, against the tree | Current. No change is planned. |
| Doc comments | Every exported declaration in Links production code with no comment line above it | Twelve, all in private packages (F-054) |

The survey checked and dropped two hypotheses. They are recorded so that a later session does not repeat the work.

- Rollback reads its targets without a row lock and then restores them unconditionally. This is not a lost update. Revisions locks the affected records before it describes the targets, and every Links writer holds a record lock: both endpoints for an addition, and the owner's lock on the source record otherwise.
- Merge repointing cannot deadlock on endpoint locks. The merge locks its whole protected set first, in one statement that does not wait.

Considered and kept, with reasons:

- `EndpointRole`, its constants and the two fields of `EndpointUnavailableError` stay. They are the diagnostic content of the one refusal that a user can cause, the Links tests pin them, and S-37 may need the role to choose an owner's field.
- The merge result keeps its link types as strings, in a map keyed by source record. The Entities merge port owns that shape. Timeline matches the tokens, then sorts and compacts what it derives, so a repeated type costs nothing. Raw link-type tokens at owner boundaries are the repository's convention: 17 production files outside Links spell one.
- Set-based merge repointing is not planned. Once S-36 removes the endpoint lock, the loop sends three statements per link, and it keeps the history order plain. No measurement shows a need: the AC-668 rendered rows observe the rollback of the envelope merge, not the merge. S-35 records the statement count, so a later session can decide with numbers.
- Record-type tokens such as `"timeline_event"` and `"host"` stay as literals, which is the repository's convention at every owner.
- The Artifacts checks through `IsMergedEndpointTx` stay. They give the owner's refusal its place in the owner's own ordering.
- `facts` keeps its own statements, as §16.1 decided. S-40 changes how it reads rows, not where its SQL lives.
- Everything that §§15.1 and 16.1 kept stays kept, for the reasons given there.

### 17.2 Gap register

Areas: S = specification, I = implementation, T = tests, D = documentation, P = boundary or routing policy.

| Gap | Source | Remediation | Area | Rationale | Long-term benefit | Compatibility and migration impact | Risk if unresolved | Validation criteria | Slice |
| --- | --- | --- | --- | --- | --- | --- | --- | --- | --- |
| G-39 | F-048, F-049 | Before any change, characterize what S-36 and S-37 must preserve or repair. (1) Merge a loser that holds a link, not itself deleted, whose other endpoint is soft-deleted. Cover an incoming and an outgoing link, a relationship link with a null field key and a field reference, a Host and an Identity, alone and beside ordinary links. Record what the store and the route return, what is written, and whether a refused merge leaves any row, history entry or event. (2) If such a merge succeeds, record what its rollback restores, and what restoring the endpoint then shows. (3) Record the statements that `RepointLinksTx` sends for each link, with the store test's statement recorder. (4) For each of the nine call sites of a single-link command, and for the collection commands' source refusal, record whether the owner has locked and admitted both endpoints before the call. Where it has not, record what the route returns when the endpoint is soft-deleted between the owner's check and the Links lock, using a held lock as V-LOCK does. Prefer subtests of registered tests, and prove each with a probe run. | T | REQ-02-170 orders the repointing of active links, and no clause states what a merge does with an endpoint-hidden one, so only evidence can say what happens today. Both findings rest on code reading. A fix planned on a reading can repair a failure that does not occur, or miss one that does. | Each structural slice changes code under evidence that fails if behavior changes | Test additions only | S-36 or S-37 changes what a route returns without knowing what it returned before | Every case has a recorded outcome in §17.7. An internal error or a nonconformance is recorded, never asserted as correct. | S-35 |
| G-40 | F-048 | Merge repointing becomes a transformation of stored rows. `RepointLinksTx` stops calling endpoint admission, so it sends no lock statement for records that the merge holds, and `mergeeffects.LinkDependencies` and its one injected function are deleted. If S-35 shows that no merge reaches the refusal, that is the whole change. If S-35 confirms the refusal, the outcome for an endpoint-hidden link is the owner's decision (RB-011). Recommended, as SP-2 proposes: repoint it like any other retained link. Under that choice the repoint reads no endpoint state at all. Each alternative needs that state, read once per merge through Records and passed to `mergeeffects` as data: leave the link on the loser, or refuse the merge with a mapped precondition. Whichever applies, `validateActiveLinkEndpointsTx` is left with one caller, `validateFreshLinkEndpointsTx`, and is folded into it. | I, T, S | REQ-02-273 says that merge-time repointing is not a fresh addition, and REQ-02-169 names the writes that lock endpoints without naming it. For an active link, the foreign keys and the merge's own lock already guarantee everything the check tests. A rule applied where it does not belong costs a statement per link and, by reading, turns one retained row into a refused merge. The recommended outcome matches what the same merge already does for mentions, which it repoints whatever the state of their source record, so the mention and the link of one deleted event agree again. A restored endpoint then shows the survivor and never a merged entity, and the merge's rollback restores the exact pair. Leaving the link was rejected as the default: once its endpoint is restored it names a merged entity, which REQ-02-273 refuses for a fresh addition. Refusing the merge was rejected as the default: it adds a public reason, and it makes a soft-deleted record block a merge, which no clause asks for. Keeping the check and only mapping its error was rejected for the same reason, and it keeps the statement per link. | A merge reads like REQ-02-066: load, transform, record. One statement fewer per link, 999 in the envelope merge. No injected function between two Links packages. | Internal to Links unless RB-011 applies. Under the recommended outcome, a merge that is refused today succeeds, and its change set gains two entries for each endpoint-hidden link. No wire shape, stored shape or migration changes. §17.4 states the alternatives. | By reading, a Host or Identity cannot be merged while a soft-deleted record links to it, and the user sees an internal error | The S-35 cases pass with the outcome that RB-011 decides, or unchanged where S-35 found no refusal. V-MERGE-STORE, V-ENTITY, V-ENVELOPE with unchanged counts, V-ROLLBACK, V-STORE, V-LOCK, V-MERGED, V-RESTORE, V-BOUND and Go lint pass. The recorded statements show no endpoint lock per link. `git grep` finds no `LinkDependencies`. | S-36 |
| G-41 | F-049 | For each call site that S-35 shows a route can reach with an endpoint refusal, the owner maps `EndpointUnavailableError` to the error it already returns for a soft-deleted endpoint, as the evidence anchor adapter does. For each site that cannot receive one, because the owner has locked and admitted both endpoints, record the proof in §17.7 and leave the code alone. Then make the type's comment name the commands that return it. No error code, status or reason is added. If an owner has no existing error for a soft-deleted endpoint on that route, stop and record it. A new public error is a contract change and belongs to another slice. | I, T | REQ-02-169 keeps the existing invalid-link causes and the source owners' public admission mappings, so the owner's error is already specified. A refusal that depends on timing is the kind that tests miss and production finds. Translating the refusal inside Links was considered and rejected: Links does not know an owner's field or the order of its refusals. | A deleted endpoint is refused in the same way whether the owner or Links notices it | Internal Go in the owners that S-35 names. A request that can end in an internal error today returns the owner's existing refusal. No wire shape changes. | An internal error on an ordinary write, which appears only under a race | Each mapped site has a case that fails without the mapping, proven by a mutation run. The rows of each changed owner from `make task-guide`, V-LOCK, V-MERGED, V-SUPPORT, V-ANCHOR, V-ASSOC, V-ORDER-TIMELINE, V-ORDER-TASKS, V-BOUND and Go lint pass. | S-37 |
| G-42 | F-050 | The four batch writes return the rows they stored. `TombstoneLinksTx`, `RestoreLinksTx`, `TombstoneTagsTx` and `RestoreTagsTx` add `RETURNING` with the table's one column list, and scan through its one scanner. The provider keeps the returned rows by ID and builds each after value from them. Delete the two reads after the writes, `linkTargetIDs`, `tagTargetIDs` and the two not-found branches. The stale check counts the returned rows. First establish whether one request can address a row twice. If it can, each target's after value must stay what it is today, the row as the request leaves it. | I, T | Every single-row write already returns its stored row, and S-23 made stored rows the source of every history side. A batch write that returns less forces a second statement, and branches for a state that the write has just excluded. After values must come from the database and not from the request, because the database truncates the clock (F-039). | One write contract for the row package: a write returns what it stored. Rollback reads like its rules: describe, check, write, report. | Private packages only. Rollback results, refusal precedence and write order are unchanged. | Two statements per rollback that return what the writes already knew, and a row package with two write contracts | V-STORE, V-ROLLBACK, V-ROUTE, V-PROVIDER, V-ENTITY, V-BOUND and Go lint pass. The merge characterization's rollback under a nanosecond clock still passes, and a mutation run that reports the request's value instead of the stored row fails it. `ApplyInversesTx` calls no load function after a write. | S-38 |
| G-43 | F-051, F-052 | Delete what cannot run, and name what locks. (1) Delete the guard in `listRecordReferenceWindowTx`. (2) Replace `recordReferenceEnvelopes` with the concrete `recordenvelope.Reader`. (3) In `mutationvalue`, `NewRecordLink` checks that the link ID is not nil, and `NewRecordTag` parses its target through the codec. Delete the kind switch in `validateTarget` and the canonical-text test of a link target. (4) Make the `int32` and `int64` cases of `nullableInteger` fail in a probe run over the Links, Revisions, Entities and Incident Bundles rows. Delete each case that nothing reaches. Keep a case that something reaches, and name its producer in a comment. (5) Rename `GetActiveLinkTx` to `LockActiveLinkTx`, `GetActiveTagTx` to `LockActiveTagTx` and `ListActiveFieldReferencesTx` to `LockActiveFieldReferencesTx`, with their statements unchanged. Before deleting a branch, confirm that an earlier check refuses every input that would reach it. | I, T | A branch that cannot run reads like a guarantee it does not give, and an interface with one implementation suggests a substitution that does not exist. A lock is part of a function's contract, because it decides who waits and in what order. | The private surface says what it does. A lock-order review reads names, not statements. | Private to Links. No statement text, plan or response changes. | Dead branches invite wrong fixes, and a caller takes a lock that it did not see | V-REF, V-PLAN, V-CANCEL, V-MUTATION, V-CODEC, V-PROVIDER, V-STORE, V-LOCK, V-MERGED, V-ROLLBACK, V-BUNDLE, V-ENTITY, V-BOUND and Go lint pass. `git grep` finds none of the old names. §17.7 holds the probe outcome for each integer case. | S-39 |
| G-44 | F-053 | Give `facts` one private read helper, shaped like `rowstore`'s `collectRows`: it takes the opened rows, scans each through a typed function, closes the cursor and wraps any failure in `FactReadError`. The six loops become six scan functions. Each statement stays at its own `tx.Query` call, where V-BOUND resolves it. Statements, their order, result shapes and the error type do not change. | I, T | `active.go` closes its two cursors by hand at eight sites, because the second query needs the first cursor closed. A helper removes the pattern, where a close on each new return path only repeats it. `rowstore` already reads rows this way. | A new fact read is a statement and a scan function, and no return path can leave a cursor open | Internal to `facts`. No exported name, statement or result changes. | A new return path leaves the connection busy, and the next statement fails with a driver error | V-STORE, V-ACTIVE, V-LOCK, V-TAGLABEL, V-FACTS-TASKS, the rows of each consumer from `make task-guide`, V-BOUND and Go lint pass. `facts` calls `rows.Close()` nowhere outside the helper. | S-40 |
| G-45 | F-054, residue | After S-36 to S-40: (a) give each `sourcestate` database check its arguments by declaration, not by position; (b) name the bundle version once; (c) use the `vocabulary` constants and parser in `history_projection.go` and, where the boundary policy lets the package import `vocabulary`, in `partyassignment/fact.go`; (d) document the twelve exported declarations; (e) give the three link commands one identity and time check, and let the tombstone command use the tuple check it restates. Then recheck unused code, legacy markers, doc comments, names, routing and generated drift, and refresh §2, §4 and §8. | I, D | Each structural slice can orphan a helper or a comment, and copies of one rule drift apart. A private package that other Links packages call deserves the same comments as a public one. | Inventory, names and comments match the code | Internal only | Stale inventory, and small copies that diverge | V-STATE, V-MANIFEST, V-PREPARE, V-BUNDLE, V-PROVIDER, V-LOCK, V-STORE and Go lint pass. The S-25 scans pass, and the doc-comment scan of §17.1 finds nothing. `make source-check CHECK=generated` passes, and V-CATALOG passes if routing changed. | S-41 |
| G-46 | F-055 | Move the History part, unchanged, to `docs/handoffs/links-module-refactor-history.md`. Every section keeps its number, and every run ID and evidence row is kept. This file keeps the current part and one paragraph that names the companion. Session H's own sections move there in the same step, as §§15 and 16 moved at their close. | D | The restart procedure asks each session to read the tracker. The History part is the record, not the state, and it is about three quarters of the file. Deleting it was rejected, because slice records cite its run IDs. | A session reads the whole current state in one pass, and the record stays one `git grep` away | One new documentation file. No test, generator or tool reads `docs/`, so nothing else depends on the path. | Sessions read part of the tracker, or spend their context on history | The moved text is byte-identical to the text it replaces. Every section reference in the current part resolves in one of the two files. `git grep` finds no other reference to a moved anchor. `make lint-markdown` passes. | S-42 |
| G-23 | SP-1, G-07 | Carried forward unchanged | S | Approval belongs to the owner | — | None until adopted | Acceptance stays silent on the read's normative rules | Recorded as awaiting approval | — |

**Proposed specification unit SP-2.**

> **Proposed, not adopted: unit SP-2, REQ-02-170 clause.** A merge also repoints, by the same rules, each link of the losing entity that is not itself soft-deleted and whose other endpoint record is soft-deleted. That link stays inactive under REQ-02-169, and restoring the endpoint makes it active on the survivor. The state of a link's other endpoint is never a reason to refuse a merge.

SP-2 adds a clause to the adopted REQ-02-170. It states the outcome that G-40 recommends. Adopting it requires approval of SP-2 by name, and until then it lives only in this tracker. It is needed only if S-35 confirms F-048, and S-35 would supply the evidence it cites. If the owner chooses another outcome under RB-011, SP-2 is rewritten to state that outcome before it is put forward.

### 17.3 Slices and sequence

Each slice is one workstream. The tracker is updated after each slice and before the next begins.

| Slice ID | Depends on | Intended change | Files/packages likely involved | Contract risks | Tests to add or preserve | Validation command | Rollback note | Completion criterion |
| --- | --- | --- | --- | --- | --- | --- | --- | --- |
| S-35 | RB-010 | Characterize merges with endpoint-hidden links, and trace endpoint refusals (G-39) | `merge_test.go` and the store test's statement recorder in Links; the Entities merge store and route tests; for each call site that S-35 finds reachable, a registered test of that owner | A case shows an internal error or a nonconformance. Record it and do not assert it as correct. | The G-39 cases, as subtests of registered tests | V-STORE, V-MERGE-STORE, V-ENTITY, V-ROLLBACK and the rows of each traced owner, each with a probe run | Remove the new cases | Every case has a recorded outcome. RB-011 is closed, or put to the owner with the evidence. S-36 and S-37 have their entry evidence. |
| S-36 | S-35; RB-011 if S-35 confirms the refusal | Merge repointing without fresh admission (G-40) | `internal/mergeeffects/merge_effects.go`, `merge_effects.go`, `store.go`; `internal/app/entitymergeassembly/links.go` only for an outcome other than the recommended one | What a merge writes for an active link, its mutation counts, lock order, and the rollback of the merge | The S-35 cases with their decided outcome, and the statement count per link | V-STORE, V-MERGE-STORE, V-ENTITY, V-ENVELOPE, V-ROLLBACK, V-LOCK, V-MERGED, V-RESTORE, V-BOUND, Go lint | Revert | No endpoint lock per link, no `LinkDependencies`, and the decided outcome for an endpoint-hidden link |
| S-37 | S-35 | Endpoint refusals mapped where a route can reach them (G-41) | The adapters and mutation files that S-35 names, among `internal/app/assessmentassembly`, `internal/app/timelineassembly`, `internal/modules/artifacts` and `internal/modules/tasksdecisions`; `store.go` for the type's comment | The order of refusals inside each owner, and a route with no existing error for a deleted endpoint | One case per mapped site, proven by a mutation run | The rows of each changed owner from `make task-guide`, V-LOCK, V-MERGED, V-SUPPORT, V-ANCHOR, V-ASSOC, V-ORDER-TIMELINE, V-ORDER-TASKS, V-BOUND, Go lint | Revert | Every reachable site maps the refusal, every other site has a recorded proof, and the comment matches |
| S-38 | RB-010 | Batch writes return stored rows (G-42) | `internal/rowstore/links.go`, `internal/rowstore/tags.go`, `internal/revisionprovider/provider.go` | After values under a nanosecond clock, stale and not-found precedence, write order, and a row addressed twice in one request | The merge characterization's rollback, and a mutation run that reports the request's value | V-STORE, V-ROLLBACK, V-ROUTE, V-PROVIDER, V-ENTITY, V-BOUND, Go lint | Revert | No read after a write in `ApplyInversesTx`, and one write contract in `rowstore` |
| S-39 | S-36, S-38 | Unreachable checks, the single seam, the integer cases and the lock names (G-43) | `record_references.go`, `internal/mutationvalue/mutation.go`, `internal/valuecodec/valuecodec.go`, `internal/rowstore`, and every caller of the three renamed functions | A deleted branch that some input reaches, and an integer type that has a producer | The probe run for the integer cases. Existing cases are preserved. | V-REF, V-PLAN, V-CANCEL, V-MUTATION, V-CODEC, V-PROVIDER, V-STORE, V-LOCK, V-MERGED, V-ROLLBACK, V-BUNDLE, V-ENTITY, V-BOUND, Go lint | Revert | None of the named branches, the interface or the old names remains |
| S-40 | RB-010 | One read helper in `facts` (G-44) | The five files of `facts` | Statement text and order, result order, the error type, and V-BOUND's static resolution | Existing cases are preserved. Add a failing-scan case if no test reaches the helper's error path. | V-STORE, V-ACTIVE, V-LOCK, V-TAGLABEL, V-FACTS-TASKS, the consumers' rows from `make task-guide`, V-BOUND, Go lint | Revert | No `rows.Close()` in `facts` outside the helper |
| S-41 | S-36 to S-40 | Residue (G-45) | `internal/sourcestate`, `history_projection.go`, `partyassignment/fact.go`, `record_link_commands.go`, the twelve declarations; §2, §4 and §8 | Bundle validation order, and the assignment state token | — | V-STATE, V-MANIFEST, V-PREPARE, V-BUNDLE, V-PROVIDER, V-LOCK, V-STORE, Go lint, the S-25 scans, `make source-check CHECK=generated`, and V-CATALOG if routing changed | Revert | No unused path, stale name or undocumented export, and the inventory matches the code |
| S-42 | S-41 | Validation, consolidation and handoff (G-46) | This tracker and the new `docs/handoffs/links-module-refactor-history.md` | Losing evidence, or breaking a section reference, when the History part moves | — | `make lint-markdown`, a byte comparison of the moved part, and the final diff audit | Restore the tracker from Git and delete the new file | §17.5 met |

Sequence:

1. S-35 runs first, so that S-36 and S-37 change code under evidence.
2. S-36 follows S-35. It waits for RB-011 only if S-35 confirms the refusal. If RB-011 then stays open, S-36 is skipped, G-40 stays planned, and S-35's evidence stays recorded for later.
3. S-37 needs only S-35. It shares no file with S-36 except `store.go`, where it changes one comment.
4. S-38 and S-40 share no file with the other slices. Each may run at any point after authorization.
5. S-39 follows S-36 and S-38, because it renames functions that they call and edits files that they change.
6. S-41 and S-42 close the session.

Risks that cross slices:

- **The outcome in S-36.** A merge that repoints an endpoint-hidden link writes history for a soft-deleted record. The mention repoint already does that for a deleted source, so S-35 will show whether the merge's later steps accept it: the Timeline invalidations, the projection refresh and the change-set append. S-36 must also show that the merge's rollback restores the pair while the endpoint is still deleted. REQ-02-169 keeps restore and inverse admission as they are. If inverse admission refuses that rollback, stop and take it to RB-011, because a merge that cannot be rolled back is worse than a merge that is refused.
- **Mutation counts in S-36.** V-ENVELOPE pins 999 links and 3,000 mutations against the REQ-02-276 limits. S-36 must not change what a merge records for an active link.
- **Locks in S-36.** Under the recommended outcome the repoint depends on no endpoint state, so it needs no endpoint lock. Under either alternative it reads endpoint state that must not change before commit, and only the merge's own lock of its protected set holds that state. In that case, state the reliance in the comment of `RepointLinksTx` and pin it with a V-MERGE-STORE case. The row locks on the loser's links and on a duplicate do not change.
- **The order of refusals in S-37.** Each owner maps the refusal where it already orders its own. If the mapped error would change which refusal a request names, record the before and after, and stop before changing a case that S-27 recorded.
- **A row addressed twice in S-38.** Today every target's after value is the row as the whole request leaves it, because the read follows all the writes. If one request can address a row twice, a per-statement result differs. Establish that first, from the rollback contract and a probe, and keep today's values.
- **Static SQL resolution in S-38 and S-40.** Keep each statement a literal or a constant concatenation at its `tx.Query` call. Do not weaken the checker.
- **The move in S-42.** The moved text must be byte-identical, and the sections must keep their numbers. Check every reference to the tracker's path in the repository before the move. At planning time the only other files that name it are two archives under `docs/archive`, which hold older copies. No product check may read either file.

Selection rules for every slice:

- Run the rows that the slice names. Include V-BOUND when the slice adds or moves SQL text or cross-owner calls, and Go lint when it removes or renames code.
- For a slice that touches several owners (S-35, S-36, S-37), take the rows of each changed package from `make task-guide OWNER=<owner> DETAIL=rows`. Size the selection with `make test-affected` before choosing anything broader.
- Prove new subtests with a probe or mutation run, because passing runs keep no subtest output.
- No `make check`, `ci` or release run is planned. Broaden only for a concrete risk that the targeted rows cannot cover, and record the reason first.

### 17.4 Compatibility and migration summary

No slice changes a wire shape, stored data, an authored contract, the boundary policy or the schema. No migration is planned, so no schema authorization is needed. Generated outputs do not change.

One response may change, in S-36, and only if S-35 confirms F-048:

- Under the recommended outcome, a merge that is refused today succeeds. Its change set gains a delete entry and a create entry for each endpoint-hidden link, as for any other repointed link.
- If the owner chooses to leave such links on the loser, the merge succeeds and records nothing for them.
- If the owner chooses to refuse the merge, the route returns a mapped precondition. That adds a public reason, which is contract work with its own authorization. S-36 then removes only the repeated lock, keeps today's outcome, and records the rest as a follow-up.

If S-35 finds no refusal, no response changes.

S-37 changes a response only where a request can end in an internal error today. It then returns the owner's existing refusal for a deleted endpoint.

S-36 and S-38 to S-41 change internal Go in Links. S-37 changes the owners that S-35 names. S-42 adds one documentation file.

No compatibility layer is planned. The injected endpoint function, the reads after rollback's writes, the unreachable branches, the single-implementation interface, the unused integer cases and the old function names are removed, not kept alongside their replacements. Stored data needs no migration, and backups are unaffected.

### 17.5 Completion criteria for session H

1. G-39 to G-46 are resolved, with evidence in §17.7. If RB-011 applies and stays open, G-40 stays planned, with the S-35 evidence recorded. G-23 stays recorded.
2. No wire shape, stored data, authored contract, boundary policy, migration or generated output changes, except the outcome that RB-011 decides. Catalog routing changes only where a slice record names the change.
3. Each slice's rows pass after its last edit. Any rerun follows a diagnosis.
4. `RepointLinksTx` sends no endpoint lock statement, `mergeeffects.LinkDependencies` is gone, and a registered case pins the decided outcome of a merge with an endpoint-hidden link.
5. Every call site of a single-link command either maps the endpoint refusal or has a recorded proof that it cannot receive one.
6. `ApplyInversesTx` reads no row after it writes, and every write in `rowstore` returns the rows it stored.
7. None of the F-051 branches, the `recordReferenceEnvelopes` interface or the three old lock names remains.
8. `facts` closes no cursor outside its one helper.
9. Every exported declaration in Links production code has a doc comment. Outside `vocabulary` and SQL text, no Links production file spells a link type or provenance token.
10. `make lint CHECK=go` and V-BOUND pass.
11. This tracker holds the current part only, and the History part is in its companion file, byte for byte.
12. `make lint-markdown` passes, and every change it makes is reviewed.
13. The final diff touches only the paths named in §17.7.

AC-27 records the planning step: the session H plan gives every gap a remediation, area, rationale, benefit, compatibility impact, risk and validation, and every slice its dependencies, risks and exit criteria. Result: PASS, §17. AC-28 will record execution against this list. Result: pending.

### 17.6 Work items and planning log

These rows move to §9 and §10 when session H closes.

| ID | Work item | Workstream | Status | Depends on | Evidence or artifact | Exit condition |
| --- | --- | --- | --- | --- | --- | --- |
| T-049 | Plan session H | WF-06 | `DONE` | T-048 | §17 | Findings, gap register, slices, dependencies, risks and exit criteria recorded |
| T-050 | Characterize merges with endpoint-hidden links, and trace endpoint refusals | WF-03 | `TODO` | T-049, RB-010 | S-35 | Every G-39 case has a recorded outcome |
| T-051 | Merge repointing without fresh admission | WF-05 | `TODO` | T-050; RB-011 if S-35 confirms the refusal | S-36 | No endpoint lock per link, and the decided outcome for an endpoint-hidden link |
| T-052 | Endpoint refusals mapped where a route can reach them | WF-05 | `TODO` | T-050 | S-37 | Every reachable site maps the refusal, and every other site has a recorded proof |
| T-053 | Batch writes return stored rows | WF-05 | `TODO` | T-049, RB-010 | S-38 | No read after a write in rollback |
| T-054 | Unreachable checks, the single seam, the integer cases and the lock names | WF-05 | `TODO` | T-051, T-053 | S-39 | None of the named code remains |
| T-055 | One read helper in `facts` | WF-05 | `TODO` | T-049, RB-010 | S-40 | No cursor closed outside the helper |
| T-056 | Residue, validation and handoff | WF-08 | `TODO` | T-051 to T-055 | S-41, S-42 | §17.5 criteria met |

| Time | Agent/session | Current state | Files inspected or touched | Commands run | Result | Blockers | Next action |
| --- | --- | --- | --- | --- | --- | --- | --- |
| 20:33–20:57 | Claude, session H planning | Documentation-only planning step on `main` at `5d2e0cbc8`, with a clean tree | All 34 Links production files; their callers in Entities, Timeline, Artifacts, Tasks/Decisions, Assessments, Revisions and the assemblies; `records/destructive_lock.go`; `entities/mentions/merge_repoint.go`; migration 00014; `tools/backend_module_boundaries.json`; `contracts/performance/history.v3.json`; the test catalogs; Core 02 §9, REQ-02-169, REQ-02-170 and REQ-02-273 | `git grep`, and export, field, blank-assignment, lock-name and doc-comment scans; catalog row lookups | §17 written. No code, policy, test, migration or generated change. | RB-010, RB-011 | `make lint-markdown` |
| 20:57–20:57 | Claude, session H planning | Session H planned | This tracker | `make lint-markdown`, a diff audit | Passed with no fixes. §17, F-048 to F-055, G-39 to G-46, S-35 to S-42, T-049 to T-056, RB-010, RB-011, SP-2, AC-27, AC-28 and the §8 rows V-MERGE-STORE, V-ENVELOPE and V-FACTS-TASKS added. §§1, 2, 4, 5, 8, 11 and 12 updated. Nothing committed. | RB-010, RB-011 | Start S-35 after authorization |

### 17.7 Session H slice records

No slice has run. Each slice's record goes here, in the order the slices run.

## History, Sessions A to G

The sections below are the record of sessions A to G. They moved here at the close of sessions E, F and G, and every run ID and evidence row is kept. Each keeps its section number, so references from slice records still resolve. Inside the sections of sessions A to E, a reference to §1 means §1A, and a reference to the §10 restart procedure means §11. §5A, §8A and §11A hold the parts of §§5, 8 and 11 that are no longer current, so a finding or blocker that §15 or §16 cites as in §5 or §11 is in §5A or §11A once resolved or closed. §15 and §16, the session F and session G plans and their slice records, are last.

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

These rows moved from §5 at session E close, unchanged except F-029. The rows after F-029 moved at session F close, unchanged, and the rows after F-040 at session G close, unchanged. Rows from F-019 onwards, and every row after F-029, name their resolving slice. The earlier ones were resolved as follows:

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
| F-005. Tag SQL and reference orchestration share a file | `collection_mutations.go` | M, incidental coupling | `defer` | Links | Resolved by S-23 as a side effect: the tag statements are in `internal/rowstore/tags.go`, and the file keeps only orchestration. |
| F-011. Assignment editing and validation cross owners | `hostidentity/party_assignments.go` prelocks additions then applies actions in order | H, membership and retained identity | `intentional/no_action` | Entities and Links | Resolved by S-20: Entities sends one ordered command per field, and the Links command applies request order, so no caller can regroup (§15.7). |
| F-030. A pure check carries a transactional signature | `Store.ValidateTagCollectionTx` ignores its context and transaction. Artifacts calls it through a port beside the two reference validators, which read the transaction. | L, misleading contract | `should_fix` | Links and Artifacts | Found in S-13 of session E. Resolved by S-20: `ValidateTagCollection` is a pure package function (§15.7). |
| F-031. Collection commands reorder ordered actions | `applyReferenceCollectionTx` and `ApplyTagCollectionTx` apply every addition, then every removal. Core 01 Table 3.3.5-E makes `actions[]` order semantic. Entities (party assignments) and Timeline (attached evidence, tags) pre-lock the additions and call one command per action, at three sites. Artifacts (record references, party references, tags) and Tasks/Decisions (record references) regroup the actions into additions and removals, at four sites, and neither refuses an item that two actions name. By code reading, `[remove X, add X]` there leaves X removed when X was present, and succeeds with a create and a delete when X was absent. Each addition is locked and admitted twice: by the caller's validator and inside the per-record upsert. | H, candidate nonconformance, and a command shape that callers must work around | `must_fix`, confirmed by S-19 | Links, Artifacts, Tasks/Decisions, Entities, Timeline | Resolved by S-20: one ordered command per field, one admission per command, request order in every owner (§15.7) |
| F-032. The collection surface is duplicated and carries unread members | `RecordRefCollectionCommand` and `PartyRefCollectionCommand` have the same fields and delegate to one private command. `ValidateRecordRefCollectionTx` and `ValidatePartyRefCollectionTx` have the same body. Links never reads their `RemoveRecordIDs` and `RemovePartyIDs`. `CollectionValidationError.ReasonCode` is `"invalid_value"` at every construction site; two assembly adapters read it and two hard-code the same token. Tasks/Decisions constructs the Links error type for its own parse failures. | M, two names for one behavior, and members that promise a check nobody makes | `should_fix` | Links, Artifacts, Tasks/Decisions, Entities, Timeline, Workbook assembly | Resolved by S-20: one command and one validation type, no reason member, and each owner reports its own parse failures (§15.7) |
| F-033. One stored row has four shapes and three scanners | For `record_links`, root `recordLinkState`, `mergeeffects.mergeLinkRecord` and the codec's `RecordLinkMutationInput` and `RecordLinkMutationValue` hold the same 14 fields. The root, `mergeeffects` and `revisionprovider` each scan the row, and 15 statements in five files list every column. `record_tags` repeats the pattern with 10 fields, nine statements and four files. Root and codec each declare the same pointer-copy helpers. `recordLinkInsert.fieldKey` is never set. Four single-row lookups carry `ORDER BY … LIMIT 1`. `mergeeffects.LinkDependencies` injects a tombstone function only because that row write lives in the root. | M, a column change to `record_links` touches 22 places, and a missed one fails at run time | `should_fix` | Links | Resolved by S-23: one typed value, one scanner and one statement package per table (§15.7) |
| F-034. The history entry is more general than its producers and is copied repeatedly | `mutationvalue.Value` holds its sides as `any` and clones them with about 70 lines of reflection, though every producer passes a flat map from the codec. `Copy` rebuilds each immutable value and discards the constructor's error. Merge results are copied on construction and again on read. `publishProjectionEffectsTx` decodes each entry through the codec to recover endpoint IDs the writer already holds. Target and operation tokens are constants in `mutationvalue` and raw literals in the root, the codec and `revisionprovider`. `Build…MutationValue` returns a second struct of which production callers read only `.Map()`. | M, dead generality and a discarded error on the history path | `should_fix` | Links | Resolved by S-22: typed sides, one typed value per table, tokens defined once, writer-supplied refresh endpoints (§15.7) |
| F-035. Links contracts speak in driver terms | `LoadAssociationTx` documents `pgx.ErrNoRows` as its not-found result, and Artifacts matches it at two sites. `EnsureAssociationTx` compares that error with `!=`, not `errors.Is`. The association reads, the reference window and the dependency reads return driver errors without context. `facts.TimelineTagLabelsAreCanonicalTx` returns raw errors, while the `FactReader` methods wrap theirs in `FactReadError`. | M, another owner depends on the Links driver, and failures carry no context | `should_fix` | Links and Artifacts | Resolved by S-24: `ErrAssociationNotFound`, wrapped boundary reads and `FactReadError` for the tag-label check (§15.7) |
| F-036. Bundle preparation builds values it discards | In `sourcestate`, `parseLink`, `parseTag` and `parseRecordTag` fill `preparedLinkRow`, `preparedTagCatalogRow` and `preparedRecordTagRow`. Their only caller, `rowAdmitted`, keeps the boolean. `sourceStateError.reason` is set at six sites and never read; `Error()` returns a fixed message, which `TestPreparedValueIsOpaqueCopiedAndWrongTypesDoNotPanic` pins as the safe form. `walkMembers` repeats the three logical paths that the manifest's `pathSpec` already holds. | L, dead data that reads like a typed import model | `should_fix` | Links | Resolved by S-21: admission predicates, an empty error type and manifest paths (§15.7) |
| F-037. Merge repointing carries unreachable and duplicate code | In `mergeeffects`, a guard skips links that touch neither merged record, though the query selects only links that do. `existingID` is scanned and then blanked. One tombstone statement applies `COALESCE(deleted_at, …)` to rows it selected as active under a row lock. Two of the three tombstone branches are the same code, and `mergeLinkRecordWithDeletedAt` has one caller. The root's `RepointMergedLinksCommand` and `RepointMergedTagsCommand` repeat the package's command structs field for field. | L, misleading branches in the highest-risk Links write | `should_fix` | Links | Resolved by S-21: one tombstone path, no dead statement members, aliased commands (§15.7) |
| F-039. Merge repointing records tag history from the command clock | `RepointTagsTx` writes `updated_at`, and on a collision `deleted_at`, from `command.Now`, then builds the entry's after side from `command.Now` too, not from the stored row. Production passes `time.Now().UTC()`, which carries nanoseconds, and pgx stores microseconds. Rollback compares the stored tag with the entry's after side exactly, so it would refuse the merge's tag targets as stale. Merged links are not affected: their history comes from `RETURNING`. V-ROLLBACK and V-ENTITY use microsecond clocks, so no test reaches this. | H, merge rollback refused in production for tags | `must_fix` | Links | Found in S-22. Resolved by S-23: both tag writes return the stored row, and the entries use it. Reproduced on the old code and passing on the new (§15.7). |
| F-040. Rollback restore reinserts a row that preparation already required | `revisionprovider` restored each run with an `UPDATE` and then inserted every value whose row the update missed. `prepareTx` refuses a target with no row as `ErrTargetNotFound` in the same transaction, and no Links statement deletes a row (F-038), so the insert ran only after a concurrent hard delete by another role. It would then resurrect a row that the rollback never checked. The per-target code before the batching in `0f44dc697` had the same order. | M, an unreachable fallback with an unsafe effect | `should_fix` | Links | Found and resolved in S-23: the restore reports a vanished row, which the provider returns as `ErrTargetNotFound` (§15.7) |
| F-038. A runtime grant has no Links statement behind it | Migration 00014 grants `cartulary_runtime` `DELETE` on `record_links` and `record_tags`, and no later migration changes it. No Links runtime statement deletes from either table; rows are tombstoned. The two generated whole-table statements in `internal/platform/maintenancequery/catalog_generated.go` run only in the harness reset, and three test files delete rows as fixture setup. Otherwise, rows are removed physically only by the `ON DELETE CASCADE` from `records` and `incidents`, and no runtime statement deletes either. Core 04 REQ-04-153 defines `table_read_insert_update` for this state (§16.1). | M, a wider grant than the owner's writes need | `should_fix` | Links and the schema owner | Resolved by S-32: migration 00059 revokes the grant, and the runtime class is `table_read_insert_update` (§16.7) |
| F-041. A collection addition is admitted twice in one request | Artifacts (`mutation_collections.go:70`) and Tasks/Decisions (`mutation_collections.go:47`) call `ValidateReferenceCollectionTx` before their first write. `ApplyReferenceCollectionTx` then locks and admits the same additions again in `admitReferenceCollectionTx`. Each owner parses the payload twice. The Entities conflict preview calls the validation entry only to lock and admit. | M, a second lock pass and two shapes for one command | `should_fix` | Links | Resolved by S-28: one prepared collection per field, applied once, and one lock pass for patches (§16.7) |
| F-042. Retained values are decoded more than once | In `revisionprovider/provider.go`, `validateRetainedTarget` decodes both sides and `parseTarget` decodes them again. `prepareTx` turns typed rows into maps, which `requireCompleteCurrentLink`, `requireCompleteCurrentTag`, `writeRecordLinksTx` and `writeRecordTagsTx` decode again. The identity checks at lines 340 and 405 repeat checks that `parseTarget` made. `mergeeffects/merge_effects.go:74` decodes `link.Map()` of a typed row. | M, unreachable branches and several decode sites for each shape | `should_fix` | Links | Resolved by S-29: one typed decode per target, typed stored rows, and the merge recheck on the typed row (§16.7) |
| F-043. Ensure looks a link up twice | `EnsureAssociationTx` reads the null-field link, and on a miss `UpsertLinkCommandTx` reads it again with a lock. `ListAssociationsTx` selects `*` in both branches. | L, a redundant read | `should_fix` | Links | Resolved by S-30: one locked lookup per ensure, and the association reads in `rowstore` with named columns (§16.7) |
| F-044. The root holds statements on the two tables | Six statements in `association_lookup.go`, `store.go`, `projection_dependencies.go` and `record_reference_window.go`, one of them with `FOR UPDATE`. `links-source-tables` admits `internal/modules/links/*.go`, and no rule restricts where writes and locks may appear. | M, an unchecked property | `should_fix` | Links and boundary policy | Resolved by S-30 and S-31: no root statement on the two tables, and one rule per table for reads, writes and locks (§16.7) |
| F-045. A policy rule restates Go's visibility rule | `link-revision-provider-import` allows `internal/modules/links/**`, which is exactly what Go's `internal/` rule allows | L, policy noise | `should_fix` | Boundary policy | Resolved by S-31: the rule is deleted (§16.7) |
| F-046. Two small duplicates | `intPointersEqual` in `store.go` repeats the codec's `equalIntPointers`. `validateSupersedesEndpointsTx` repeats the admission in `validateActiveLinkEndpointsTx`. | L, drift | `should_fix` | Links | Resolved by S-33: one endpoint lock serves all three checks, and the codec's `HasProvenanceAndConfidence` replaces the copy (§16.7) |
| F-047. A create checks its fields in map order | Artifacts `validateArtifactReferencesTx` (`mutation_collections.go:18`) and Tasks/Decisions `validateCreateReferencesTx` (`mutation_create.go:190`) range over the value map and then the collection map. Patch admission sorts changes by field key, and patch validation walks that order. So a create names a refused member or direct reference before any collection. Among several refused values or collections, both the field named and the order in which additions are locked follow Go's randomized map iteration. S-27 recorded each outcome. | L, a refusal that is not reproducible, and a lock order that differs between identical requests | `should_fix` | Artifacts and Tasks/Decisions | Resolved by S-28: a create checks its fields in field-key order (§16.7) |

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
| T-033 | Plan session F | WF-06 | `DONE` | T-032 | §15 | Findings, gap register, slices, dependencies, risks and exit criteria recorded |
| T-034 | Characterize collection action order | WF-03 | `DONE` | T-033, RB-006 | S-19 | §15.7 S-19 record. RB-007 closed. |
| T-035 | Ordered collection commands | WF-05 | `DONE` | T-034; RB-007 for step two | S-20 | No pre-lock or per-action loop outside Links |
| T-036 | Dead data in private packages | WF-05 | `DONE` | T-033, RB-006 | S-21 | Scan clean |
| T-037 | One typed history value path | WF-05 | `DONE` | T-035 | S-22 | One typed row value per table |
| T-038 | One row shape and row package | WF-05, WF-07 | `DONE` | T-037 | S-23 | Row-shape count clean |
| T-039 | Links-owned error contract | WF-05 | `DONE` | T-038 | S-24 | No driver sentinel in a Links contract |
| T-040 | Residue, validation and handoff | WF-08 | `DONE` | T-036, T-039 | S-25, S-26 | §15.5 criteria met |
| T-041 | Plan session G | WF-06 | `DONE` | T-040 | §16 | Findings, gap register, slices, dependencies, risks and exit criteria recorded |
| T-042 | Characterize request precedence, ensure and grant use | WF-03 | `DONE` | T-041, RB-008 | S-27 | Every G-32 case has a recorded outcome |
| T-043 | Prepared collection admission | WF-05 | `DONE` | T-042 | S-28 | One admission per request, and `ReferenceCollectionValidation` gone |
| T-044 | Decode each retained value once | WF-05 | `DONE` | T-041, RB-008 | S-29 | No repeated decode or map round trip |
| T-045 | One ensure path, with association reads in `rowstore` | WF-05 | `DONE` | T-042 | S-30 | No SQL in `association_lookup.go` |
| T-046 | Root statements in `rowstore`, plus write and lock rules | WF-04, WF-05 | `DONE` | T-045 | S-31 | The root holds no statement on the two tables, and V-BOUND refuses a probe |
| T-047 | Narrow the runtime grant | WF-05, WF-07 | `DONE` | T-042, RB-009 | S-32 | Runtime class `table_read_insert_update` on both tables, and V-ACL passes |
| T-048 | Residue, validation and handoff | WF-08 | `DONE` | T-043 to T-047 | S-33, S-34 | §16.5 criteria met |

## 10. Session Handoff Log

Times are UTC on 2026-12-20, except sessions D to G, which ran on 2026-12-21. Its harness runs published between 01:39 and 02:02. The time suffixes in session D run IDs are labels, not timestamps. Session A was the read-only planning pass. Session B created this tracker. The only file written in B was `docs/handoffs/links-module-refactor-tracker.md`. Paths in the tables identify inspected sources unless explicitly marked written. Sessions A and B ran no product tests, generation, migrations, service operations or release workflows. Session C ran the targeted checks in §8 and edited only the three tests listed there and this tracker.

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
| 13:39–14:03 | Claude, session F planning | Documentation-only planning step | All 34 Links production files; their callers in Entities, Timeline, Artifacts, Tasks/Decisions and the assemblies; migration 00014; boundary policy; `module.links.json`; Core 01 §3.3.5 | `deadcode`, `git grep`, row-shape and unused-parameter scans | §15 written. No code, policy, test or generated change. | RB-006, RB-007 | Authorize session F |
| 14:04 | Claude, session F planning | Session F planned | This tracker | `make lint-markdown` | §15, F-031 to F-038, G-24 to G-31, S-19 to S-26, T-033 to T-040, RB-006 and RB-007 added. §§1, 2, 4, 5 and 11 updated. | RB-006, RB-007 | Start S-19 after authorization |
| 14:20–14:42 | Claude, session F | Session F authorized. S-19 executed. | Core 01 REQ-01-063 and REQ-01-069; Artifacts, Tasks/Decisions, Entities and Timeline collection writers, conflict previews and order tests; Workbook paste, bulk and conflict adapters | `make test-slice` probe, mutation and verification runs, `make lint CHECK=backend-boundary` | Nonconformance observed in Artifacts and Tasks/Decisions only. Two order tests added. RB-006 and RB-007 closed. | None | S-20 |
| 14:43–15:07 | Claude, session F | S-20 executed | Links collection files; Entities, Timeline, Artifacts and Tasks/Decisions collection writers; Timeline and Workbook assemblies; Links lock and store tests | `make test-slice` step-one, step-two, mutation and verification runs; `make lint CHECK=backend-boundary`; `make lint CHECK=go` | One ordered reference command and one ordered tag command. Every owner passes request order. F-011, F-030, F-031 and F-032 resolved. | None | S-21 |
| 15:08–15:12 | Claude, session F | S-21 executed | `sourcestate` preparation and port; `mergeeffects`; root merge facade and coordinator; Links merge characterization | `make test-slice` for seven rows, `make lint CHECK=backend-boundary`, `make lint CHECK=go` | Admission builds no row value. Merge repointing has one tombstone path and no dead statement member. F-036 and F-037 resolved. | None | S-22 |
| 15:13–15:31 | Claude, session F | S-22 executed | `valuecodec`, `mutationvalue`, `mergeeffects`, `revisionprovider`; root writers, merge facade, projection refresh, provider contribution; Timeline assembly; codec, entry, lock and refresh tests; `testsupport/links.go` | `make test-slice` verification and mutation runs, an overlay differential against `HEAD`, `make lint CHECK=backend-boundary`, `make lint CHECK=go` | One typed history value path, byte-identical serialized history, writer-supplied refresh endpoints. F-034 resolved. F-039 found. | None | S-23 |
| 15:32–15:55 | Claude, session F | S-23 executed | New `internal/rowstore`; root writers, collection writes, `store.go`, merge facade, `mergeeffects`, `revisionprovider`; `merge_test.go`; `tools/backend_module_boundaries.json` | `make test-slice` reproduction and verification runs, `make lint CHECK=backend-boundary`, `make source-check CHECK=generated`, `make lint CHECK=go` | One shape, scanner and statement home per table. F-033, F-039 and F-005 resolved. F-040 found and resolved. | None | S-24 |
| 15:56–16:03 | Claude, session F | S-24 executed | `association_lookup.go`, `record_reference_window.go`, `projection_dependencies.go`, `facts/tag_labels.go`, `store_test.go`; Artifacts `note_association_mutation.go` and its integration test | `make test-slice` verification and mutation runs, `make lint CHECK=backend-boundary`, `make lint CHECK=go` | Links-owned error contract. F-035 resolved. | None | S-25 |
| 16:04–16:08 | Claude, session F | S-25 executed | Three Links test files, `tools/test_families/module.links.json`, regenerated `tools/execution_topology_render_index.json`, tracker §2, §4 and §8 | `make generate`, `make source-check CHECK=catalog`, `make source-check CHECK=generated`, `make lint CHECK=go`, `make test-slice`, a pinned `deadcode` survey | Names, inventory and routing match the code. T-040 stays `TODO` until S-26. | None | S-26 |
| 16:09–16:14 | Claude, session F | S-26 complete; session F closed | This tracker | §15.5 scans, the diff audit, a final `make lint CHECK=backend-boundary`, `make lint-markdown` | §15.5 met. Tracker consolidated. Nothing committed. | SP-1 approval | Commit when the owner decides |
| 16:25–16:51 | Claude, session G planning | Documentation-only planning step on `main` at `a7ded35b4`, with a clean tree | The Links write, history, association and row paths; their callers in Artifacts, Tasks/Decisions, Entities, Timeline and the assemblies; `tools/backend_module_boundaries.json`; migration 00014; `tools/schema_object_ownership_manifest.json` and its generator; Core 01 §3.3.5 and REQ-01-705; Core 04 §12.3.1A | `git grep`, export and field scans, catalog row lookups | §16 written. No code, policy, test, migration or generated change. | RB-008, RB-009 | `make lint-markdown` |
| 16:51–16:51 | Claude, session G planning | Session G planned | This tracker | `make lint-markdown`, a diff audit | Passed with no fixes. §16, F-041 to F-046, G-32 to G-38, S-27 to S-34, T-041 to T-048, RB-008, RB-009, AC-25, AC-26 and the §8 rows V-ASSOC, V-DDL and V-ACL added. §§1, 5, 8, 11 and 12 updated. Nothing committed. | RB-008, RB-009 | Start S-27 after authorization |
| 16:57–17:17 | Claude, S-27 | S-27 authorized alone. `main` at `a7ded35b4`, with the session G plan uncommitted. | Artifacts and Tasks/Decisions create and patch admission and validation; the Note association mutation; the pgtest, pgservice and harness reset roles; migrations 00014 and 00019 and the cascade test; this tracker | Three probe runs, `make test-slice` for V-ORDER-ARTIFACTS, V-ORDER-TASKS, V-ASSOC and the V-DDL integration row, V-BOUND, `make lint CHECK=go` | Every G-32 case recorded in §16.7. F-047 added and folded into G-33. G-31's validation now includes the cascade on the Links tables. Two planning-log times corrected. All checks passed. Nothing committed. | RB-008 for S-28 to S-34; RB-009 | `make lint-markdown` |
| 17:17–17:17 | Claude, S-27 | S-27 recorded | This tracker | `make lint-markdown`, a diff audit | Passed with no fixes. The audit found only the intended 23 lines replaced and each new ID in one row. | RB-008 for S-28 to S-34; RB-009 | Start S-28 after authorization |
| 17:20–17:39 | Claude, S-28 | S-28 authorized. S-27 and the session G plan uncommitted. | The Links collection code and every caller in Artifacts, Tasks/Decisions, Entities and the Timeline assembly; the Links lock and order tests; the test catalog; this tracker | `make test-affected TARGET=check`, `make test-slice` for six owners, V-BOUND, `make lint CHECK=go`, three mutation runs | Prepared collection admission in place, and the old API gone. F-041 and F-047 resolved. All 52 rows and both lints passed, and each mutation failed only its target cases. Nothing committed. | RB-008 for S-29 to S-34; RB-009 | `make lint-markdown` |
| 18:36–18:54 | Claude, S-29 | S-29 authorized. The session G plan, S-27 and S-28 uncommitted. | The codec, the rollback provider, merge effects, the `record_links` and `record_tags` constraints, the history appender, the Links and Revisions tests and catalog rows; this tracker | `make test-slice` for Links, Revisions and Entities, V-BOUND, `make lint CHECK=go`, three mutation runs | Each retained value decoded once, typed stored rows, the merge recheck kept on the typed row. F-042 resolved. 31 rows and both lints passed, and each mutation failed only its target cases. Nothing committed. | RB-008 for S-30 to S-34; RB-009 | `make lint-markdown` |
| 18:55–19:11 | Claude, S-30 | S-30 authorized. The session G plan and S-27 to S-29 uncommitted. | The ensure, upsert and supersede commands, the association reads, `rowstore`, the Note association mutation, merge repointing and the destructive lock; the Links tests and the catalog rows of every caller; this tracker | `make test-slice` for seven owners and V-NOTES, V-BOUND, `make lint CHECK=go`, three mutation runs | One locked lookup per ensure, the association reads in `rowstore`, and no SQL in `association_lookup.go`. F-043 resolved. 33 rows and both lints passed, and each mutation failed only its target cases. Nothing committed. | RB-008 for S-31 to S-34; RB-009 | `make lint-markdown` |
| 19:21–19:37 | Claude, S-31 | S-31 authorized. The session G plan and S-27 to S-30 uncommitted. | The three root statements and their callers; the boundary policy, the checker's table rules and the policy test; this tracker | `make test-slice` for seven owners, V-BOUND, a probe run, `make lint CHECK=go`, `make lint CHECK=scripts`, two policy mutation runs | No root statement on the two tables, and one rule per table for reads, writes and locks. F-044 and F-045 resolved. 25 rows and the three lints passed. The probe raised exactly its four violations, and each mutation failed only the new policy test. Nothing committed. | RB-008 for S-32 to S-34; RB-009 | `make lint-markdown` |
| 19:38–19:49 | Claude, S-32 | S-32 authorized, then RB-009 for 00059 at 19:40. The session G plan and S-27 to S-31 uncommitted. | The next migration number, grant-only precedents, the generator's class lists and owner allocation, the rollback test, the cascade path; this tracker | `make generate`, three source checks, a probe run, a Down mutation run, `make test-slice` for five owners, `make lint CHECK=go`, `make lint CHECK=scripts` | Migration 00059 revokes the runtime `DELETE` on both tables, and the rollback test round-trips it. F-038 resolved and RB-009 closed. The probe showed the refusals and both cascades. The mutation failed only the round trip. 23 rows, the generation, the source checks and the lints passed. Nothing committed. | RB-008 for S-33 and S-34 | `make lint-markdown` |
| 20:13–20:25 | Claude, S-33 | S-33 authorized. The session G plan and S-27 to S-32 uncommitted. | The two duplicates, `deadcode` over the S-25 scopes, removed names, legacy markers, doc comments, §§2, 4, 5 and 8 | `make test-slice` for eight owners, two mutation runs, `make source-check CHECK=generated`, V-BOUND, `make lint CHECK=go` | F-046 resolved. One endpoint lock serves all three endpoint checks, and the codec owns the provenance and confidence test. The plan test captures the statement the read sends, so `ReferenceWindowStatement` is gone. 33 rows and the checks passed. Each mutation failed only the cases that depend on it. Nothing committed. | RB-008 for S-34 | `make lint-markdown` |
| 20:26–20:30 | Claude, S-34 | S-34 authorized. The session G plan and S-27 to S-33 uncommitted. | This tracker | §16.5 scans, the diff audit, `make lint-markdown` | §16.5 met. Tracker consolidated. Nothing committed. | SP-1 approval | Commit when the owner decides |

## 11A. Closed Blockers

The original creation restriction (RB-001) ended in session B. The broad Markdown fixer issue (RB-002) was a skipped check until session D ran `make lint-markdown` without fixes. Only the following items affect safe future implementation.

| ID | Question or blocker | Why it matters | Needed authority or evidence | Current status |
| --- | --- | --- | --- | --- |
| RB-003 | Production work remains unauthorized. The S-04 test gate is satisfied. | A future change to the formatter or reference read needs its own scope and compatible baseline | Obtain authorization for the selected slice. Revalidate §8 evidence against the current source, including V-BOUND before structural movement. | `CLOSED` in session D, which authorizes every remaining slice |
| RB-004 | `BLOCKED: missing characterization` for S-02 and S-03 | A page can cross hidden rows, a membership change or an ordering tie | Resolve the S-01 cases with existing or new evidence, especially revoked access between pages, equal timestamps and excluded tails | `CLOSED` by S-01 in session D, §13.5 |
| RB-005 | Session E execution is not authorized | S-10 to S-17 change production code, tests and boundary policy across several owners | Authorization of session E, or of named slices | `CLOSED` on 2026-12-21 by the request to execute the session E plan |
| RB-006 | Session F execution is not authorized | S-19 to S-25 change production code, tests, boundary policy and the test catalog across several owners | Authorization of session F, or of named slices | `CLOSED` on 2026-12-21 by the request to execute the session F plan |
| RB-007 | `BLOCKED: missing characterization` for the behavior change in S-20 | Step two of S-20 makes Artifacts and Tasks/Decisions apply `actions[]` in request order. The current outcomes, and the reading of Core 01 Table 3.3.5-E that calls them nonconforming, rest on code reading only (F-031). | S-19's observed outcomes for each owner. If preview, paste, conflict or replay paths depend on the current outcome, the owner's decision on the change. | `CLOSED` by S-19: the outcomes are observed, and no preview, paste, conflict or replay path depends on them (§15.7) |
| RB-008 | Session G execution is not authorized | S-27 to S-33 change production code, tests and boundary policy across several owners | Authorization of session G, or of named slices | `CLOSED` on 2026-12-21: the owner authorized S-27 to S-34 one at a time, and all eight are done (§16.7). |
| RB-009 | S-32 needs a schema authorization | Revoking the runtime `DELETE` on `record_links` and `record_tags` is a migration, and each migration needs the owner's authorization by number | Authorization of one grant-only migration by number, 00059 if that is still the next, revoking `DELETE` on both tables from `cartulary_runtime` | `CLOSED` on 2026-12-21: asked by number, the owner authorized migration 00059. S-32 spent it (§16.7). |

## 12. Binary Completion Criteria

AC-01 through AC-14 record planning completion as of session B. AC-15 records the separate S-04 checkpoint. AC-16 to AC-20 record session D against §13.3. AC-21 records the session E planning step. AC-22 records its execution against §14.5. AC-23 records the session F planning step, and AC-24 its execution against §15.5. AC-25 records the session G planning step, and AC-26 its execution against §16.5. AC-27 records the session H planning step, and AC-28 will record its execution against §17.5. Product acceptance and production authorization remain separate.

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
| AC-23 | Session F plan gives every gap a remediation, area, rationale, benefit, compatibility impact, risk and validation, and every slice its dependencies, risks and exit criteria | PASS, §15 |
| AC-24 | Session F meets every §15.5 criterion | PASS, §15.7 S-26 record. G-23 (SP-1) awaits approval. G-31 (F-038) stays recorded. |
| AC-25 | Session G plan gives every gap a remediation, area, rationale, benefit, compatibility impact, risk and validation, and every slice its dependencies, risks and exit criteria | PASS, §16 |
| AC-26 | Session G meets every §16.5 criterion | PASS, §16.7 S-34 record. G-23 (SP-1) awaits approval. |
| AC-27 | Session H plan gives every gap a remediation, area, rationale, benefit, compatibility impact, risk and validation, and every slice its dependencies, risks and exit criteria | PASS, §17 |
| AC-28 | Session H meets every §17.5 criterion | Pending. No slice is authorized (RB-010). |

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

## 15. Remediation Plan, Session F

Session F removes the legacy and dead code that remains inside reachable code and moves the Links module further toward a production-ready state. This section was written on 2026-12-21 UTC as a documentation-only step against `main` at `2f25c8cdc`. No code, test, policy or generated file changed. Execution needs authorization (RB-006). The request of 2026-12-21 gave it, and the section moved into the History part when session F closed.

Session E left no unreachable function, no legacy marker and no second public name. What remains cannot be found by counting references. It is a command shape that callers must work around, one stored row declared under several shapes, values that are built and discarded, and contracts stated in driver terms.

Session F keeps the six properties in §14 and adds five:

1. A collection command applies its actions in request order, so a caller cannot express an order the specification forbids.
2. Each addition is locked and admitted once per command.
3. No code computes a value that nothing reads.
4. Each stored row has one shape, one scanner and one home for its statements.
5. An error that crosses the Links boundary is a Links error with context. No driver sentinel is part of a Links contract.

### 15.1 Survey method and results

`deadcode` and the scans below are survey aids. `make lint CHECK=go` and the §8 rows remain the canonical checks.

| Check | Method | Result |
| --- | --- | --- |
| Unreachable functions | `deadcode` from `golang.org/x/tools` v0.52.0, run from the command roots, from the command and tool roots, and with tests included | No unreachable function in `internal/modules/links` in any configuration |
| Legacy markers | `git grep` for legacy, compat, deprecated, transitional, fallback, TODO and similar words in Links production code | None, as in §14.1 |
| Unused parameters | A syntactic scan of every production function for a parameter its body never reads | Only F-030 |
| Full read | All 34 production files, read in full, with the callers of each exported symbol in other owners | F-031 to F-037 |
| Collection callers | Every call to a collection command or validator outside Links | Three sites pre-lock and call one command per action. Four sites regroup ordered actions into additions and removals. (F-031) |
| Row shapes | Counts of full-row column lists, row structs and scanners for each table | `record_links`: 15 lists in five files, four structs, three scanners. `record_tags`: nine lists in four files, four structs, three scanners. (F-033) |
| Raw table access | References to the two tables outside Links | Production code in eight other owners reads only the `active_record_*_v1` views, in 11 files. Consistent with `links-source-tables`. |
| Hard deletes and grants | `DELETE` statements against the two tables, and grants in `db/migrations` | No Links runtime statement deletes a row. The runtime role holds `DELETE` on both tables. (F-038) |
| Evidence rows | The eleven cross-owner row IDs in §14.6, against `tools/test_families` | All present |
| Test names | Name suffixes against the rows that run them | `_Unit` and `_Integration` are used across the repository, on 682 and 592 tests. `TestTypedLinksAndTags_Unit` is store-backed and runs under a store row. S-25 renamed it `TestTypedLinksAndTagsPersistAsStructuredRows`, after that row. |
| Test support | References to each exported `testsupport` symbol | All used. The performance fixture's live adapter has a registered row, so the §2 TODO is resolved. |

Considered and kept, with reasons:

- `BeforeValue` and `AfterValue` keep returning `any`. Eight consumer sites store a side in an `any` field, where a nil map would no longer equal nil. The four type assertions in assembly stay.
- The Note association reads stay in the root. Moving them to `facts` would split the Artifacts port across two packages, and `HasActiveIncomingSupersedesLinkForUpdateTx` takes a lock, which `links-retained-field-facts-read-only` forbids in `facts`.
- The two `Store` writer modes stay, as session D decided (G-06).
- The `sourcestate` manifest validates itself, as every bundle contributor does.
- Timeline keeps its string-typed `LinkPort`. It is Timeline's boundary and keeps Timeline free of a Links import.
- `testsupport` accepts both `*sql.DB` and `dbport.DB`, because both harness types are in use.
- `facts.LoadPartyAssignmentsForRecords` has no `Tx` suffix, because Entities calls it without a transaction.
- The other five suffixed test names follow the repository convention and match their rows.
- The `active_record_*_v1` views expose two deletion columns that their predicate fixes to null. `TestActiveLinksAndTagsViewsV1Contract` pins the column set and eight owners read the views, so removing the columns is a schema change with no functional gain.
- `sourceStateError` keeps its fixed message, which is deliberately free of detail. Only its unread member goes.
- Links calls `records.NewStore()` for transaction-scoped envelope locks. Records offers that form and V-BOUND admits the import. S-20 reduces the number of calls by admitting once.

### 15.2 Gap register

Areas: S = specification, I = implementation, T = tests, D = documentation, P = boundary or routing policy.

| Gap | Source | Remediation | Area | Rationale | Long-term benefit | Compatibility and migration impact | Risk if unresolved | Validation criteria | Slice |
| --- | --- | --- | --- | --- | --- | --- | --- | --- | --- |
| G-24 | F-031 | Observe, before any change, what happens when two actions in one mutation name the same item. Cases: `[remove X, add X]` with X present and with X absent, and `[add X, remove X]` with X absent and with X present. Cover the Links store directly; Artifacts record references, party references and tags; Tasks/Decisions record references; and, as the baseline, the Entities assignment and Timeline attached-evidence and tag paths. Record membership, link or tag identity, history entries and the response. Find the preview, paste and conflict selectors that touch these fields and map them into §8. Prefer subtests of registered tests. A new test function needs `make author-test-row-id`. | T, D | F-031 rests on code reading. §7 forbids carrying a known nonconformance through a structural change, so the outcomes must be observed first. | Action order has evidence in every owner that writes a Links collection | Tests only. A new row also needs V-CATALOG and `make generate`. | S-20 changes behavior without a baseline, or the nonconformance stays unnoticed | Each case has a recorded outcome against Table 3.3.5-E. A case that conforms is asserted, passes on unchanged code and fails under a mutation run. A case that does not conform is recorded from a probe run and is not asserted as correct; its request-order assertion lands with S-20. The collection part of the §4 TODO names its selectors. | S-19 |
| G-25 | F-031, F-032, F-030 | Replace the set-shaped commands with one ordered reference-collection command and one ordered tag-collection command. A command carries its actions in request order. Links locks and admits the whole addition set once, in canonical UUID order, then applies each action in turn. One command type and one validation type serve record and party references; the expected target type is data. The validation input holds additions only. `ValidateTagCollection` becomes a pure function. `SyncFieldReferenceTx` admits its target once. Remove `CollectionValidationError.ReasonCode`, so the four assembly adapters emit the wire token. Tasks/Decisions returns its own error for its own parse failures. Step one changes the command and keeps every outcome: Entities and Timeline drop their pre-lock and per-action loop, and Artifacts and Tasks/Decisions pass their regrouped order explicitly. Step two makes those two owners pass request order. | I, T | Table 3.3.5-E makes order semantic. A set command lets a caller regroup, and the only defences today are a rule in this tracker (F-011) and a comment in Entities. An ordered command makes the forbidden order inexpressible. Adding a per-action loop to Artifacts and Tasks/Decisions was rejected, because it would copy the workaround to seven sites and keep two lock passes for each addition. | One command shape for every collection field. A new collection field cannot choose the wrong order. One lock pass per command. | Internal Go API in Links, Entities, Timeline, Artifacts, Tasks/Decisions and the Timeline and Workbook assemblies. Step two is the plan's one observable change, held by RB-007: in Artifacts and Tasks/Decisions, a mutation whose actions name one item twice follows request order. No wire shape, stored shape or migration changes. No set command is kept beside the ordered one. | Two owners keep a candidate nonconformance, and every new collection caller must know an unwritten rule | No caller outside Links locks additions before a collection command or calls one command per action. `git grep` finds no `PartyRefCollection` type and no `RemoveRecordIDs` or `RemovePartyIDs` member. After step one, every S-19 outcome is unchanged. After step two, the S-19 cases pass in request order in every owner. V-LOCK shows one lock pass in canonical order and no add-target lock for removal-only work. The rows in §15.3, V-BOUND and Go lint pass. | S-20 |
| G-26 | F-036, F-037 | In `sourcestate`, the three parsers return only whether a row is admissible, and the three prepared-row structs go. `sourceStateError` loses its unread member. `walkMembers` takes each logical path from `pathSpec`. In `mergeeffects`, delete the unreachable guard, the blanked scan target and the dead `COALESCE`, and fold the duplicate tombstone branches and the one-use helper. The root declares each repoint command once, as an alias of the package's type. Confirm that each item is unreachable or unread before deleting it. | I | Each item is computed and never observed, or cannot execute. Together they make the bundle import and the merge write harder to read than what they do. | The two highest-risk private packages state only what runs | None. Private packages, and aliases that keep the root names. | A reader takes the structs for an import model, or trusts a branch that cannot run | `git grep` finds no `prepared…Row` type and no `reason` member. V-PREPARE, V-MANIFEST, V-STATE, V-BUNDLE, V-STORE, V-ENTITY, V-ROLLBACK and Go lint pass. | S-21 |
| G-27 | F-034 | The history entry takes its sides only from the codec's typed row values, so a side is a flat map by construction. The entry package depends on the codec, and the codec defines the target and operation tokens once for the root, the codec and `revisionprovider`. Delete the reflection clone and `Copy`; an entry is immutable, so copying a slice of entries shares nothing mutable. Results copy their entries once. Merge the codec's `Input` and `Value` structs into one typed row value per table, with `vocabulary` types for link type and provenance. `publishProjectionEffectsTx` takes the endpoint IDs from the write that produced the entry. Remove `timelineassembly.cloneLinkMutationMap`, which copies a map the accessor already returns fresh. | I, T | Every producer is inside Links and passes the codec's output. The support for nested and typed-slice sides is tested but never used, and it is the reason for the reflection and the discarded error. Narrowing the constructor's input removes the need to defend against shapes that cannot arrive. | The history value has one typed definition and one map form. A new member is added in one struct. | Internal to Links, plus one helper in Timeline assembly. `BeforeValue` and `AfterValue` keep their signatures. The serialized history shape must stay byte-identical. | A row change must be mirrored in two structs, and a constructor failure inside `Copy` would pass silently | The canonical 14-member and 10-member shapes and the S-04 literal targets are unchanged. `git grep` finds no `reflect` import in Links and no raw target or operation literal outside the definition. V-MUTATION is rewritten to assert the isolation that producers rely on. V-CODEC, V-MUTATION, V-STORE, V-PROVIDER, V-ROUTE, V-ROLLBACK and Go lint pass. | S-22 |
| G-28 | F-033 | One private package, indicatively `internal/rowstore`, owns the full-row statements and the single scanner for `record_links` and `record_tags`. It scans into the typed row value from G-27, so each table has one struct. The root, `mergeeffects` and `revisionprovider` call it. `mergeeffects.LinkDependencies` keeps only the endpoint admission function. Delete the root and merge row structs, their scanners, the duplicate pointer helpers and the unset `fieldKey` insert member. Drop `ORDER BY … LIMIT 1` from each lookup that a unique index bounds to one row, after checking the lookup's predicate against the index. Add the package's path to `links-source-tables`. | I, P | The row is one fact. Each package grew its own copy when code moved out of the root. Sharing only the struct was rejected, because the column lists and scanners would still drift. Keeping the copies under a parity test was rejected, because that guards a hazard which one definition removes. | A column is added in one struct, one scanner and one package's statements. The reference window, the facts reads and the bundle statements keep their own narrower projections. | Internal to Links, plus one allowed path in the boundary policy, to which tooling guidance applies. Statement text may change form but not meaning. No schema, grant or query plan change is intended. | A column change misses one of 22 places and fails at run time in a path its tests do not reach | The §15.1 row-shape count finds one struct and one scanner per table, and full-row column lists only in the row package. V-STORE, V-ACTIVE, V-LOCK, V-MERGED, V-ROUTE, V-PROVIDER, V-ROLLBACK, V-ENTITY, V-BOUND and Go lint pass. | S-23 |
| G-29 | F-035 | `LoadAssociationTx` returns a Links sentinel, `ErrAssociationNotFound`, and Artifacts matches that. `EnsureAssociationTx` uses `errors.Is`. Each read that crosses the Links boundary wraps its driver error with `%w` and the operation name. `facts.TimelineTagLabelsAreCanonicalTx` reports failures as `FactReadError`, like the `FactReader` methods. | I, T | A driver sentinel in a contract makes Artifacts depend on how Links reads. A found flag was considered. The sentinel was chosen because both Artifacts sites already branch on an error. | Links can change its driver calls without breaking another owner, and a failure names the read that failed | Internal Go API in Links and two Artifacts sites. Error text changes for failures only. No wire code changes. | Another owner stays coupled to the Links driver, and a failure cannot be traced to its read | `git grep 'pgx.ErrNoRows'` finds nothing in the Artifacts note association code. A test asserts the sentinel for a missing association. Cancellation still surfaces through the wrapped error (V-CANCEL). V-NOTES, `module.artifacts.linked_notes.note_association_resource`, V-REF, V-TAGLABEL, V-RESTORE and Go lint pass. | S-24 |
| G-30 | Residue | After S-20 to S-24, recheck unused code, stale names, doc comments, routing and generated drift. Rename `TestTypedLinksAndTags_Unit` to match the store row that runs it, and update its catalog selector. Refresh §2, §4 and §8. | T, D, P | Every structural slice can orphan a helper or a comment. §5 already cites this test name as a misleading selector. | Inventory, names and routing match the code | One test function name and its selector, which needs `make generate` and V-CATALOG. The row ID must not change. If it would, keep the name and record why. | Stale inventory and a misleading selector | Go lint, generated drift and V-CATALOG pass. V-STORE passes under the same row ID. A `deadcode` run reports nothing in Links. | S-25 |
| G-31 | F-038 | Not planned. Identify the role that runs the generated maintenance statements, check the Core 04 access class of the two tables, and decide whether the runtime `DELETE` grant can go. | S, I | Links tombstones rows and never deletes them, so the grant may be wider than needed. A revoke is a migration, which needs the owner's authorization by number, and the evidence is incomplete. | Least privilege on the two authoritative tables | A migration. The portability test helper deletes rows and would need another route. | The runtime role keeps a privilege that its owner never uses | None in session F | — |
| G-23 | SP-1, G-07 | Carried forward unchanged | S | Approval belongs to the owner | — | None until adopted | Acceptance stays silent on the read's normative rules | Recorded as awaiting approval | — |

### 15.3 Slices and sequence

Each slice is one workstream. The tracker is updated after each slice and before the next begins.

| Slice ID | Depends on | Intended change | Files/packages likely involved | Contract risks | Tests to add or preserve | Validation command | Rollback note | Completion criterion |
| --- | --- | --- | --- | --- | --- | --- | --- | --- |
| S-19 | RB-006 | Characterize collection action order (G-24) | Collection tests in Links, Artifacts, Tasks/Decisions, Entities, Timeline and Workbook; §4 and §8 | A case shows nonconformance. Record it under RB-007 and do not assert it as correct. | The four G-24 cases, as subtests of registered tests | Collection evidence rows below | Remove the new cases | Every case has a recorded outcome, and RB-007 is closed or restated with the evidence |
| S-20 | S-19; RB-007 for step two | Ordered collection commands and one reference-collection surface (G-25) | `collection_actions.go`, `collection_mutations.go`, `field_refs.go`; `entities/hostidentity/party_assignments.go`; Timeline `mentions_collections_store.go` and `ports.go`; `timelineassembly/relationship_adapters.go`; Artifacts and Tasks/Decisions `mutation_collections.go`; four `workbookassembly` adapters | Action order, lock order, retained link identity, replay | The S-19 cases; a single lock pass under V-LOCK | Collection evidence rows below, V-STORE, V-LOCK, V-MERGED, V-ROUTE, V-ENTITY, V-BOUND, Go lint | Step two reverts alone. Step one restores the set commands and the callers' loops. | No caller pre-locks or loops per action. One reference command type. The S-19 cases pass in request order in every owner. |
| S-21 | RB-006 | Dead data and unreachable code in private packages (G-26) | `internal/sourcestate/{prepare,port}.go`, `internal/mergeeffects/merge_effects.go`, root `merge_effects.go` and `coordinator.go` | Bundle admission and merge repointing must not change | Existing tests, unchanged | V-PREPARE, V-MANIFEST, V-STATE, V-BUNDLE, V-STORE, V-ENTITY, V-ROLLBACK, Go lint | Revert | No discarded struct, unread member or unreachable branch remains in the two packages |
| S-22 | S-20 | One typed history value path (G-27) | `internal/valuecodec`, `internal/mutationvalue`, `record_link_commands.go`, `collection_mutations.go`, `projection_mutations.go`, `merge_effects.go`, `internal/revisionprovider/provider.go`, `timelineassembly/relationship_adapters.go` | Serialized history shape, literal targets, inverse pairs, nil sides | V-MUTATION rewritten; codec cases preserved | V-CODEC, V-MUTATION, V-STORE, V-PROVIDER, V-ROUTE, V-ROLLBACK, Go lint | Revert | One typed row value per table. No `reflect` import. No raw token literal outside the definition. |
| S-23 | S-22 | One row shape, one scanner and one home for row statements (G-28) | New `internal/rowstore`; `field_refs.go`, `record_link_commands.go`, `collection_mutations.go`, `store.go`, `internal/mergeeffects`, `internal/revisionprovider`; `tools/backend_module_boundaries.json` | Statement meaning, lock order, query plans, table access policy | Existing tests, unchanged | V-STORE, V-ACTIVE, V-LOCK, V-MERGED, V-ROUTE, V-PROVIDER, V-ROLLBACK, V-ENTITY, V-BOUND, Go lint | Revert, including the policy path | The row-shape count finds one struct and one scanner per table |
| S-24 | S-23 | Links-owned error contract (G-29) | `association_lookup.go`, `record_reference_window.go`, `projection_dependencies.go`, `facts/`, Artifacts `note_association_mutation.go` | Not-found versus failure at the Note association route; cancellation | A sentinel case for a missing association | V-NOTES, `module.artifacts.linked_notes.note_association_resource`, V-REF, V-CANCEL, V-TAGLABEL, V-RESTORE, Go lint | Revert | No driver sentinel in a Links contract |
| S-25 | S-21, S-24 | Residue, names and inventory (G-30) | Changed paths, one test name, `tools/test_families/module.links.json`, §2, §4 and §8 | Routing drift, a changed row ID | — | Go lint, `make source-check CHECK=generated`, V-CATALOG, V-STORE | Restore the name | No unused path or stale name. The inventory matches the code. |
| S-26 | S-25 | Validation and handoff | This tracker | Losing evidence when session F moves into the history part | — | `make lint-markdown` and the final diff audit | Restore the tracker from Git | §15.5 met |

Collection evidence rows for S-19 and S-20:

- Links: V-STORE and V-LOCK.
- Artifacts: `module.artifacts.collection_semantics.artifact_collection_mutations_preserve_typed_col_ab3546b03e`.
- Tasks/Decisions: `module.tasksdecisions.integration.direct_reference_concurrency` and `module.tasksdecisions.composition.mutation_and_import_composition_fails_closed_and_9add8849f4`.
- Entities: `module.entities.integration.entity_party_assignment_writes_preserve_authorit_9fb842a70d`.
- Timeline: `module.timeline.store.successful_timeline_create_and_patch_each_write_686ca358f8` and `module.timeline.integration.real_http_create_patch_review_supersede_replay_m_37e5c78ca1`.
- Workbook: `module.workbook.catalog.collection_review_fields_use_collection_value_v1_4efe5fcdae` and `module.workbook.integration.shared_ingest_workbook_clipboard_paste_persists_5ae6dc0770`.
- `internal/modules/workbook/hostidentity_collection_conflict_test.go` already sends `[remove, add]` for one Host/Identity item, and `internal/modules/timeline/collection_preview_duplicates_test.go` asserts that a re-added tag gets a new identity. This survey did not resolve their rows. Find them with `make task-guide OWNER=<owner> DETAIL=rows`.

Sequence:

1. S-19 runs first, so that S-20 changes behavior under evidence.
2. S-20 follows directly, before any structural slice. §7 forbids carrying a known nonconformance through a structural change, and the later slices then restructure less code.
3. S-21 touches neither the collection commands nor their callers. It may run at any point after authorization.
4. S-22 precedes S-23, because the row package scans into the typed value that S-22 defines.
5. S-24 follows S-23, because both edit the association and row reads.
6. S-25 and S-26 close the session.

Risks that cross slices:

- **RB-007 stays open.** Step one of S-20 changes no outcome and can land alone. Step two waits for the decision. S-22 to S-24 do not depend on step two. *Outcome:* S-19 closed RB-007, and step two ran in S-20.
- **S-19 contradicts F-031.** If an owner already follows request order, or another clause permits regrouping, record the evidence, correct F-031 and drop step two for that owner. Step one still removes the workaround.
- **Nil sides in S-22.** A create has no before side and a delete has no after side. The accessors must keep returning an untyped nil for an absent side.
- **Static SQL resolution in S-23.** The boundary checker resolves statement text statically. Keep each statement a literal or a resolvable template inside the row package. If a shared column list cannot be resolved, repeat the list inside that one package. Do not weaken the checker.
- **Lock order in S-20 and S-23.** Canonical UUID lock order, validation after the lock wait, and no add-target lock for removal-only work are §4 contracts. V-LOCK and V-MERGED must run after each of the two slices.

Selection rules for every slice:

- Run the rows that the slice names. Each slice includes V-BOUND when it adds or moves SQL text, policy or cross-owner calls, and Go lint when it removes or renames code.
- For a slice that touches several owners (S-19, S-20, S-24), take the rows of each changed package from `make task-guide OWNER=<owner> DETAIL=rows`. Size the selection with `make test-affected` before choosing anything broader.
- Prove new subtests with a probe or mutation run, because passing runs keep no subtest output.
- No `make check`, `ci` or release run is planned. Broaden only for a concrete risk that the targeted rows cannot cover, and record the reason first.

### 15.4 Compatibility and migration summary

No slice changes a wire shape, stored data, a migration, a grant, an authored contract or a generated output, apart from catalog routing in S-19 and S-25. Internal Go API changes reach Entities, Timeline, Artifacts, Tasks/Decisions and the Timeline and Workbook assemblies in S-20, and Artifacts in S-24. The boundary policy gains one allowed path in S-23.

The one observable change is step two of S-20. In Artifacts and Tasks/Decisions, a collection mutation whose actions name the same item twice would follow request order. By code reading, two outcomes change. `[remove X, add X]` with X present ends with X present under a new link identity, where today X ends removed. `[remove X, add X]` with X absent is refused as an invalid removal, where today it succeeds and records a create and a delete. A mutation that names each item once is unaffected. The change moves toward the adopted Table 3.3.5-E and needs no specification change. If S-19 shows that the adopted text should permit regrouping, that is a specification question for the owner and outside this plan.

No compatibility layer is planned. The set commands, the duplicate command types, the unread members and the driver sentinel are removed, not kept beside their replacements.

*Outcome.* The plan held, with three differences:

- S-19 changed no routing, because its cases are subtests of registered tests.
- S-23 did not add one allowed path. It replaced the two `links-source-tables` paths of `mergeeffects` and `revisionprovider` with `internal/rowstore`, and moved one read grant with its statement.
- S-23 also fixed F-039, which S-22 found. A rollback of a merge's tag entries had been refused as stale and now succeeds.

S-25's routing change regenerated `tools/execution_topology_render_index.json`. Nothing else generated changed.

### 15.5 Completion criteria for session F

1. G-24 to G-30 are resolved, with evidence in §15.7. G-23 and G-31 stay recorded.
2. No wire shape, stored data, migration, grant, authored contract or generated output changes, except catalog routing.
3. Each slice's rows pass after its last edit. Any rerun follows a diagnosis.
4. Every owner that writes a Links collection applies `actions[]` in request order, or RB-007 records the owner's decision otherwise.
5. No caller outside Links pre-locks additions or calls a collection command once per action. An owner may still validate a whole request before its first write (S-20 record).
6. Each stored row has one struct and one scanner. Links imports no `reflect`.
7. No driver sentinel is part of a Links contract.
8. `make lint CHECK=go` and V-BOUND pass.
9. `make lint-markdown` passes, and every change it makes is reviewed.
10. The final diff touches only the paths named in §15.7.

AC-23 records the planning step: the session F plan gives every gap a remediation, area, rationale, benefit, compatibility impact, risk and validation, and every slice its dependencies, risks and exit criteria. Result: PASS, §15. AC-24 records execution against this list. Result: PASS, §15.7 S-26 record.

### 15.6 Work items and planning log

The work items T-033 to T-040 moved to §9, and the planning log to §10, when session F closed.

### 15.7 Session F slice records

Each slice's record follows, in the order the slices ran.

#### S-19 record: collection action order characterized (G-24)

**Governing text.** Core 01 REQ-01-069 says: "For `collection_actions_v1`, the server MUST apply `actions[]` atomically and in request order within the parent field mutation." Table 3.3.5-E says the same. REQ-01-063 allows duplicate-add coalescing, so a second addition of an active item is a no-op.

**Evidence added.** Two exercise files run as subtests of registered tests. They use the case matrix of the existing Entities and Timeline tests. Each case checks:
- the outcome, or the refusal and its field;
- membership, and link or tag identity;
- the history entries in sequence;
- exact replay;
- that a refusal leaves no effect.

The two files:
- `internal/modules/artifacts/artifact_collection_action_order_test.go`, run by `TestArtifactCollectionMutationContractMatrix` as "ordered actions". It covers `finding.supporting_refs`, `comm_log.audience_party_ids` and `note.tags` through the mutation facade.
- `internal/modules/tasksdecisions/collection_action_order_test.go`, run by `TestTaskDirectReferenceConcurrency_Integration` as "ordered collection actions". It covers `task.linked_record_ids` over HTTP.

**Evidence found.** Entities and Timeline already run the matrix. The planning survey had missed it:
- `exerciseEntityPartyActionOrder` in `entities/party_assignment_order_test.go`, for all six assignment fields;
- `exerciseTimelineTagActionOrder` and `exerciseTimelineAttachmentActionOrder` in `timeline/`.

§8 maps all four as V-ORDER-ARTIFACTS, V-ORDER-TASKS, V-ORDER-ENTITIES and V-ORDER-TIMELINE.

**Outcomes.** These are probe runs on unchanged production code, with the cache off: `links-s19-probe-artifacts-20261221-1434`, `links-s19-probe2-tasksdecisions-20261221-1436` and `links-s19-probe-{entities,timeline}-20261221-1435`. X is the referenced record, or for tags the existing tag.

| Case | Request order requires | Entities and Timeline | Artifacts and Tasks/Decisions |
| --- | --- | --- | --- |
| replace: `[remove X, add X]`, X present | X present under a new identity. History: delete, create. | Conform | One delete, and X is absent. Tasks/Decisions serves an empty collection. Artifacts tags (remove-add): one delete, no tag left. |
| recreate: `[add X, remove X, add X]`, X absent | X present. History: create, delete, create. | Conform | Create, delete, and X is absent |
| missing-first: `[remove X, add X]`, X absent | Refused, with no effect | Conform | Accepted. The row version advances and history records a create and a delete. |
| transient `[add, remove]`, duplicate `[add, add]`, later-invalid; tag add-remove, late-invalid, missing-first, duplicate-only | As the Timeline and Entities tests state | Conform | Conform |

The case Artifacts tags call remove-add-duplicate fails like remove-add. Both owners call the Links set command with their regrouped sets, so these runs observe the Links store's outcome directly. That command cannot express request order. S-20 adds Links-level cases for the ordered command.

The first Tasks/Decisions probe, `links-s19-probe-tasksdecisions-20261221-1435`, panicked: the test indexed an empty item list. The test now checks the length first, and `-probe2` is the corrected run.

**Asserted now.** Only the conforming cases. The full matrix is kept for S-20, which restores the replace, recreate and missing-first cases and the two tag cases.

**Mutation proof.** Each run had the cache off. Afterwards each product file was restored and its digest checked.

| Mutation | Runs | Failed cases |
| --- | --- | --- |
| Links applies every removal before any addition | `links-s19-mut-{artifacts,tasksdecisions}-20261221-1437` | Every transient case, and Artifacts tag add-remove |
| Entities and Timeline send one set command per field, which is the hazard their per-action loops avoid. Links is unchanged. | `links-s19-mut2-entities-20261221-1438`, `links-s19-mut2-timeline-20261221-1439` | Replace, recreate and missing-first for every assignment field and for attachments, and tag remove-add and remove-add-duplicate: exactly the cases Artifacts and Tasks/Decisions fail today |

The first Entities and Timeline mutation runs, `links-s19-mut-entities-20261221-1437` and `links-s19-mut-timeline-20261221-1438`, also had the Links mutation applied. They failed the transient and recreate cases instead, so both orders of regrouping are detected.

**Preview, paste, conflict and replay (RB-007).**
- Conflict previews already evaluate actions in request order: `applyCollectionConflictActions` in Artifacts `mutation_conflict.go` and in Tasks/Decisions `mutation_conflicts.go`. Artifacts' own risk references apply in order too. Only the Links-backed write regroups, so today a conflict preview can show an outcome that the write would not produce.
- Clipboard paste and bulk mutation reach only Timeline and Entities (`workbookassembly/action_adapters.go`, `entity_adapters.go`), which already apply in order.
- Exact replay returns the committed result and is unaffected.

§8 maps the conflict and paste rows as V-CONFLICT and V-PASTE. No path depends on the regrouped outcome, and request order is the adopted text, so RB-007 is closed. Step two of S-20 proceeds under the session authorization.

**Checks.** All passed:
- `links-s19-verify-{artifacts,tasksdecisions}-20261221-1439` ran the conforming cases and executed, with no cache hits;
- `links-s19-boundary-20261221-1440` ran V-BOUND, because the tests add SQL text.

**Paths changed.** `internal/modules/artifacts/{artifact_collection_action_order_test,artifact_collection_integration_test}.go`, `internal/modules/tasksdecisions/{collection_action_order_test,reference_concurrency_integration_test}.go`, this tracker.

#### S-20 record: ordered collection commands and one reference-collection surface (G-25)

**Links surface.**
- One reference-collection command serves record and party references. `ReferenceCollectionCommand` carries its actions in request order as `ReferenceAction` values, built by `AddReference` and `RemoveReference`. The expected target type is data.
- `ReferenceCollectionValidation` holds additions only. `ValidateReferenceCollectionTx` serves owners that validate a request before their first write.
- The record and party pairs of commands, validations and methods are gone, and so are `RemoveRecordIDs` and `RemovePartyIDs`.
- `TagCollectionCommand` carries `TagAction` values, built by `AddTag` and `RemoveTag`. `TagCollectionAdd` is now `TagText`. `ValidateTagCollection` is a pure package function (F-030).

**Admission and order.**
- `ApplyReferenceCollectionTx` locks the source and every added record in one statement, in canonical UUID order. It then admits them once:
  - each addition as a collection target;
  - the source of an assignment field as a record of the field's family;
  - the source of any addition as a fresh endpoint.
- Each action then applies to the collection as the earlier actions left it.
- A removal-only command on an ordinary field locks no record.
- `upsertFieldReferenceStateTx` no longer admits, so `SyncFieldReferenceTx` also admits its target once.
- `ApplyTagCollectionTx` applies tag actions in request order.
- `CollectionMutationResult.ChangedTargetIDs` names the records whose reference the command created or deleted. Timeline refreshes those Evidence rows from it, so no caller tracks actions or parses history values for this.

**Errors (F-032).**
- `CollectionValidationError` has no `ReasonCode`. The Artifacts and Tasks/Decisions Workbook adapters now emit `invalid_value`, as the other two already did.
- Artifacts and Tasks/Decisions report their own parse failures with their own `ValidationError`.
- The Timeline assembly reports an Evidence refusal as `timeline.InvalidCollectionActionError`.
- Every one of these maps to the same `invalid_value` failure for the field, so the wire result is unchanged.
- `errInvalidTag` and the tag upsert's empty-text guard are removed. `ValidateTagCollection` refuses an empty tag first, so the guard could not fire.

**Callers.**
- Entities: `applyPartyAssignmentActionsTx` sends one ordered command per field. The pre-lock and the per-action loop are gone (F-011).
- Timeline: one ordered command for attached evidence and one for tags.
  - The Links pre-lock, both per-action loops and the port's `ValidateRecordRefCollectionTx` are gone.
  - The Evidence check runs after the command, under the locks the command took. A refusal rolls the transaction back.
- Artifacts and Tasks/Decisions: step one passed their regrouped order explicitly, and step two passes request order.
- The Timeline assembly and the four Workbook adapters use the new surface.

**G-25 refinement.** G-25 asked that no caller outside Links lock additions before a command. Three callers still validate before they write, and each runs an admission phase, not the per-action workaround F-031 named:
- Artifacts validates a whole create or patch before its first write.
- Tasks/Decisions does the same.
- The Entities conflict preview locks additions before it reads their labels.

They keep `ValidateReferenceCollectionTx`. The validator and the command lock the same records in the same order within one transaction, so the command re-enters locks the transaction already holds. No caller pre-locks to protect a per-action loop, and none calls a command once per action. §15.5 criterion 5 now says so.

**Step one.** `links-s20-step1-{links,artifacts,tasksdecisions,entities,timeline,workbook}-20261221-*` ran the 15 rows listed under Checks below. All passed and executed, with no cache hits. Every S-19 outcome was unchanged.

**Step two.** `links-s20-step2-{artifacts,tasksdecisions,workbook}-20261221-1500` passed with the full S-19 matrices restored:
- replace, recreate and missing-first for Artifact record references, Artifact party references and Task linked records;
- Artifact tag remove-add and remove-add-duplicate.

These are the cases that failed on the S-19 probe.

**Links evidence added.** `collection_order_test.go` runs from `testCollectionTargetLocking`, so V-LOCK selects it:
- Reference cases: transient, duplicate, recreate, replace, present duplicate, missing first and later invalid. Each checks history operations, `ChangedTargetIDs`, active membership and link identity.
- Tag cases: duplicate normalized additions coalesce, remove then add gives a new tag identity, and a stale removal is refused.
- A lock-order probe. With the lowest record held elsewhere, a command that adds `[high, low]` waits while neither the higher record nor the source is locked.
- A removal-only probe. A removal completes while its target is locked elsewhere.

`collection_lock_test.go` and `endpoint_lock_test.go` merged their record and party modes into one collection mode, because both modes now drive the same command.

**Mutation proof.** The cache was off. Both mutations were applied together:
- M1: Links applies every addition before any removal, for references and tags.
- M2: Links locks the source and each named record one statement at a time, in request order, and includes removal targets.

Afterwards `collection_mutations.go` was restored and its digest checked.

| Run | Failed cases |
| --- | --- |
| `links-s20-mut-links-20261221-1501` | Ordered recreate, replace, missing first and tags (M1). The lock-order probe, with `55P03` on the higher record, and the removal-only probe, at its deadline (M2). The other V-LOCK subtests passed. |
| `links-s20-mut-artifacts-20261221-1502` | Replace, recreate and missing-first for record and party references, and tag remove-add and remove-add-duplicate |
| `links-s20-mut-tasksdecisions-20261221-1502` | Replace, recreate and missing-first |
| `links-s20-mut-entities-20261221-1502` | Replace, recreate and missing-first. The eight failures reported in detail cover the three Host fields; the harness omitted 11 more from the detail. |
| `links-s20-mut-timeline-20261221-1502` | Tag remove-add and remove-add-duplicate, and attachment replace, recreate and missing-first |

**Not covered.** The single lock pass rests on structure: `admitReferenceCollectionTx` is the command's only lock site. No test counts statements, and the lock-order probe would also pass with a second canonical pass.

**Checks.** All passed on the final tree:
- `links-s20-verify-*-20261221-1503` to `-1504` ran these rows:
  - Links: V-LOCK, V-STORE, V-MERGED and V-ROUTE;
  - V-ORDER-ARTIFACTS;
  - V-ORDER-TASKS and the Tasks/Decisions composition row;
  - V-ORDER-ENTITIES and V-ENTITY;
  - the Timeline store row and V-ORDER-TIMELINE;
  - V-CONFLICT and V-PASTE.
- Artifacts and Tasks/Decisions were exact cache hits on the step-two runs. The other owners executed.
- `make lint CHECK=backend-boundary` (V-BOUND, run `20261221T150502Z-p649471`), because the new test adds SQL text.
- `make lint CHECK=go` (run `20261221T150602Z-p661654`), because code was removed and renamed.

**Paths changed.** `internal/modules/links/{collection_actions,collection_mutations,field_refs,store,collection_lock_test,collection_order_test,endpoint_lock_test,merged_endpoint_test,party_assignment_facts_test,store_test}.go`, `internal/modules/entities/hostidentity/party_assignments.go`, `internal/modules/timeline/{mentions_collections_store,ports}.go`, `internal/app/timelineassembly/{relationship_adapters,entity_evidence_adapters}.go`, `internal/app/workbookassembly/{artifact_adapters,taskdecision_adapters}.go`, `internal/modules/artifacts/{mutation_collections,mutation_shared,artifact_collection_action_order_test}.go`, `internal/modules/tasksdecisions/{mutation_collections,mutation_capabilities,collection_action_order_test}.go`, this tracker.

#### S-21 record: dead data and unreachable code in private packages (G-26)

**Bundle preparation (F-036).** Each item was confirmed unread before it was deleted.

| Item | Evidence that nothing reads it | Change |
| --- | --- | --- |
| `preparedLinkRow`, `preparedTagCatalogRow`, `preparedRecordTagRow` | `rowAdmitted` was the only caller of the three parsers and discarded the struct. | Deleted. `linkIdentityAdmitted`, `tagCatalogIdentityAdmitted` and `recordTagIdentityAdmitted` return only whether the row is admissible, with the same checks. `canonicalUUIDValue` lost its last value reader and folded into `canonicalRequiredUUID`. |
| `sourceStateError.reason` | Set at six sites in `port.go` and `prepare.go`. `Error()` returns a fixed message, and the one test reads the type and that message. | The type is empty. Its comment states that the fixed message discloses nothing about the value. |
| The logical paths in `walkMembers` | Each repeated `pathSpec.logicalPath` from the manifest. | `walkMembers` takes the `pathSpec` and walks its `logicalPath`. |

A duplicated first line of the `attributedTable` comment was also removed.

**Merge repointing (F-037).**

| Item | Evidence | Change |
| --- | --- | --- |
| Guard skipping links that touch neither merged record | The query selects only rows where `src_record_id = $2 OR dst_record_id = $2`. | Deleted |
| `existingID` scan target blanked with `_ =` | Only the existence of a survivor tag was read. | The lookup is `SELECT EXISTS (…)` into a boolean. |
| `COALESCE(deleted_at, $2)` and `COALESCE(deleted_by_user_id, $3)` | The statement updates rows the repoint selected with `deleted_at IS NULL … FOR UPDATE`. | The tombstone sets both members outright. |
| Three tombstone branches, two identical | The self-link branch and the duplicate branch ran the same statements and recorded the same entry. The repoint branch differed only in its error text and the create that follows. | One `tombstoneMergedLinkTx` path for every link. A self-link or a link the survivor already has is counted as deduplicated. Any other link is recreated on the survivor. |
| `mergeLinkRecordWithDeletedAt` | One caller, in a folded branch | Deleted |
| Root `RepointMergedLinksCommand` and `RepointMergedTagsCommand` | Field-for-field copies of the package's commands, converted at each call | Aliases of `mergeeffects.RepointLinksCommand` and `mergeeffects.RepointTagsCommand`. The root names remain. |

`coordinator.go` needed no change. It declares only the stateless `Coordinator`.

**Error text.** The tombstone error of a link repoint now reads `tombstone merged link: …` on all three paths. Before, one path wrapped it as `tombstone merged link before repoint` and two returned the dependency's error unwrapped. No caller or test matches the text.

**Evidence.** `TestMergeDeduplicatesOnlyFullFieldAwareTupleCharacterization` (V-STORE) drives all three merge outcomes in one command: a loser-to-survivor link becomes a self-link, two loser links duplicate survivor links, and one moves. It asserts three deduplications, one repoint and five history entries. The Entities merge route (V-ENTITY) covers the tag collision and the tag move. No test was added, because each change removes code that cannot run or values that nothing reads.

**Checks.**

| Check | Run | Result |
| --- | --- | --- |
| V-PREPARE, V-MANIFEST, V-STATE, V-BUNDLE, V-STORE | `links-s21-links-20261221-1511` | PASS, 5 rows, 6 of 6 units, no cache hits |
| V-ENTITY | `links-s21-entities-20261221-1511` | PASS, 3 of 3 units, no cache hits |
| V-ROLLBACK | `links-s21-revisions-20261221-1511` | PASS, 3 of 3 units, no cache hits |
| V-BOUND (SQL text changed) | `make lint CHECK=backend-boundary` | PASS |
| Go lint | `make lint CHECK=go` | PASS |
| `git grep` for `prepared…Row`, `reason:`, `existingID`, `COALESCE(deleted` and the removed guard in `internal/modules/links` | — | No match |

**Paths changed.** `internal/modules/links/internal/sourcestate/{prepare,port}.go`, `internal/modules/links/internal/mergeeffects/merge_effects.go`, `internal/modules/links/merge_effects.go`, this tracker.

#### S-22 record: one typed history value path (G-27)

**Codec.** `valuecodec` defines the target kinds and operations once: `TargetRecordLink`, `TargetRecordTag`, `OperationCreate`, `OperationPatch`, `OperationDelete` and `OperationRollback`. The root, `mergeeffects`, `revisionprovider`, `mutationvalue` and the codec's own validators name them through these constants. `RecordLinkMutationInput`, `RecordTagMutationInput` and both `Build…MutationValue` functions are gone. Each table has one typed row value: `RecordLinkMutationValue` and `RecordTagMutationValue`, with exported members and `vocabulary.LinkType` and `vocabulary.LinkProvenance` for the link's type and provenance. `Map` builds the canonical history map from the members on every call, and `Equal` compares two canonical maps. The decoders return the typed value and no longer keep the input map. `reflect.DeepEqual` in the transition checks became `Equal`, and the pointer-copy and map-clone helpers went.

**Entry.** `mutationvalue.NewRecordLink(operation, before, after)` and `NewRecordTag(operation, targetID, before, after)` take pointers to typed row values, with nil for an absent side. A link entry's target is the link that its sides hold, and two sides that hold different links are refused. A tag entry keeps the producer's explicit side choice (Core 02 REQ-02-268). The entry stores each side's canonical map. `BeforeValue` and `AfterValue` keep their `any` signatures and return a fresh copy, or an untyped nil for an absent side. The reflection clone, `isNil` and `Copy` are deleted. Results now copy their entries only on read, with `slices.Clone`: the collection result, the merge facade (which also stopped copying on construction) and `RecordLinkCommandResult.Mutation`.

**Projection refresh.** `publishProjectionEffectsTx` takes the records to refresh from the write, not from decoding entries. Upsert, supersedes and tombstone pass the link's two endpoints. `SyncFieldReferenceTx` passes the endpoints of each link it deleted or created. `ApplyReferenceCollectionTx` passes the source and every changed target. A write that changes no link passes nothing. The refresh call still sorts and deduplicates.

**Other sites.** `revision_provider_contribution.go` names the two target kinds through the codec constants. `revisionprovider` compares typed link types with `vocabulary` constants, passes `.String()` tokens to its restore statements and uses `Equal` instead of `reflect.DeepEqual`. Its loaders scan into the typed values. Timeline assembly's `cloneLinkMutationMap` is deleted at all three sites: the first two copied a map the accessor had just returned fresh, and the third passes on the Entities mention maps, which come from that accessor and are not kept. `testsupport/links.go` compares the confidence pointer without `reflect`.

**Left as they are.**

- The `record_tag` prefix in `item_refs.go` is the public collection item reference, a separate contract (S-05 record).
- The provenance tokens in `partyassignment/fact.go` and `vocabulary.go` are vocabularies, not history tokens.
- Links test files keep `reflect.DeepEqual` as an assertion tool. No production or test-support file in Links imports `reflect`.
- The test names `TestMutationRecursivelyIsolatesConstructionAndReaders` and `TestBuildRecordMutationValuesEmitCanonicalFreshMaps` now describe behaviour that no longer exists. Renaming them changes catalog routing, which §15.4 confines to S-19 and S-25. S-25 renames both and regenerates once.

**Serialized shape.** A scratchpad test, added only through `go test -overlay`, copied `HEAD`'s map construction for both tables. It compared it with the new `Map` over 20,000 random link rows and 20,000 random tag rows, covering every link type and provenance, nullable members, deletion and non-UTC zones. It also decoded each value from its JSON form and compared it with `HEAD`'s decoded map. All 40,000 maps and 20,643 decoded values were byte-identical as JSON. In the tree, `TestBuildRecordMutationValuesEmitCanonicalFreshMaps` now pins the literal 14-member and 10-member maps of an active and a deleted value per table, their freshness and their decode round trip.

**Projection refresh evidence.** The S-22 mutation runs found that no row pinned which records a write refreshes: with the source dropped from every refresh, V-ROUTE, V-LOCK and V-ORDER-TIMELINE all passed. This gap predates S-22. The new `projection_refresh_test.go`, run from `testCollectionTargetLocking` under V-LOCK, records each refresh. It covers 13 writes: upsert create and no-op, tombstone and tombstone of nothing, supersedes, a field reference set, kept, replaced, cleared and already clear, collection additions, a duplicate addition and a removal, and a tag collection. The metadata patch path is not covered, because no fresh command can change a manual link's provenance. It uses the same `endpoints` helper as create and delete.

**Mutation proof.** Each run used cache mode `off`. The tree was restored from a digest-checked backup after each run.

| Mutation | Run | Result |
| --- | --- | --- |
| `Map` drops `field_key`, and an absent side reads as a typed nil map | `links-s22-mutbd-links-20261221-1524` | V-CODEC failed on the deleted auto-match value with a field. V-MUTATION failed with "absent before side = map[string]interface {}(nil), want untyped nil". |
| Readers get the stored side itself | `links-s22-muta2-links-20261221-1527` | V-MUTATION failed with "a reader's copy shares state with the entry". The first attempt, `links-s22-muta-links-20261221-1524`, did not compile because the mutation left `maps` unused. It proves nothing. |
| Link commands refresh only the destination, and collections drop the source | `links-s22-mutc-*-20261221-1524`, before the refresh evidence existed | V-ROUTE, V-LOCK and V-ORDER-TIMELINE passed: the gap above |
| The same, with the refresh evidence | `links-s22-mutc2-links-20261221-1527` | V-LOCK failed at "upsert create refreshed [destination], want one refresh of [source destination]". |
| Collections drop the source only | `links-s22-mutc3-links-20261221-1529` | V-LOCK failed at "collection additions" |

**F-039, found while reading the merge path for S-23.** `RepointTagsTx` builds the after side of each tag entry from `command.Now` instead of the stored row. See §5. S-22 changed nothing there, because S-23 moves those writes into the row package, and the entries will then come from the rows it returns.

**Checks.**

| Check | Run | Result |
| --- | --- | --- |
| V-CODEC, V-MUTATION, V-PROVIDER, V-PREPARE, V-STORE, V-ROUTE, V-LOCK | `links-s22-links-20261221-1521` | PASS, 7 rows, 9 of 9 units, no cache hits |
| V-ROLLBACK | `links-s22-revisions-20261221-1521` | PASS, no cache hits |
| V-ENTITY | `links-s22-entities-20261221-1522` | PASS, no cache hits |
| Timeline store row and V-ORDER-TIMELINE (Timeline assembly changed) | `links-s22-timeline-20261221-1522` | PASS, 2 rows, no cache hits |
| V-LOCK with the refresh evidence | `links-s22-refresh-links-20261221-1526` | PASS, no cache hits |
| V-BOUND (the new test adds SQL text) | `make lint CHECK=backend-boundary`, run `20261221T152654Z-p762491` | PASS |
| Go lint, after the last edit | `make lint CHECK=go`, run `20261221T152946Z-p777653` | PASS |
| `git grep` for `reflect` in Links production and test-support files, `mutationvalue.Copy`, `MutationInput`, `BuildRecord`, `cloneLinkMutationMap`, and raw target or operation tokens | — | Only the cases listed under "Left as they are" |

**Paths changed.** `internal/modules/links/internal/valuecodec/{valuecodec,valuecodec_test}.go`, `internal/modules/links/internal/mutationvalue/{mutation,mutation_test}.go`, `internal/modules/links/internal/mergeeffects/merge_effects.go`, `internal/modules/links/internal/revisionprovider/{provider,repository}.go`, `internal/modules/links/{commands,collection_mutations,record_link_commands,projection_mutations,merge_effects,revision_provider_contribution,collection_lock_test,projection_refresh_test}.go`, `internal/modules/links/testsupport/links.go`, `internal/app/timelineassembly/{relationship_adapters,entity_evidence_adapters}.go`, this tracker.

#### S-23 record: one row shape, one scanner and one statement home (G-28)

**Row package.** The new private package `internal/rowstore` holds every full-row statement of `record_links` and `record_tags`, and one scanner per table, `scanLink` and `scanTag`. Both scan into the typed values that S-22 defined, so each table has one struct. Each column list is a package constant, joined to the statement text by constant concatenation as other owners do. `links.go` holds 12 statements and `tags.go` nine. A lookup or write that finds no row returns the package's `ErrNotFound`, so no caller sees `pgx.ErrNoRows`. A fresh insert takes a typed value and refuses one that carries an identity or a deletion.

**Callers.**

- `record_link_commands.go` and `collection_mutations.go` keep orchestration only. `field_refs.go` is deleted. So are the root's `recordLinkState`, `recordTagState`, `recordLinkInsert` (with its never-set `fieldKey`), both scanners, both `historyValue` methods and the three not-found sentinels in `store.go`. Each fresh field reference is built by one helper, `newFieldReference`.
- `mergeeffects` has no SQL. `mergeLinkRecord`, `mergeTagRecord`, their scanners and converters, and the duplicate `timePointer` and `uuidPointerFromPG` helpers are deleted. `LinkDependencies` keeps only `ValidateEndpoints`: the injected tombstone existed only because the row write lived in the root. The merge's survivor lookup now uses the same `GetActiveLinkTx` as the root commands, and the root insert, supersedes insert and merge insert are now one `InsertLinkTx`.
- `revisionprovider` has no SQL. `repository.go` is deleted. The provider plans the key-disjoint runs, and the row package writes each run. The restore columns are typed arrays, built per column by the row package, in place of `rollbackcontract.RestoreColumns` over `[]any` rows.

**Single-row lookups.** `ORDER BY … LIMIT 1` is gone from all four lookups. Each predicate was checked against `db/migrations/00014_links.sql`:

| Lookup | Bounding unique index |
| --- | --- |
| Active relationship link (`field_key IS NULL`) | `record_links_active_identity_idx`, `NULLS NOT DISTINCT`, `WHERE deleted_at IS NULL` |
| Active field reference (`field_key = $5`) | The same index |
| Merge survivor lookup | The same index. The former `field_key IS NOT DISTINCT FROM $5` became the two forms above, so the field key is now an index condition rather than a filter. This is the one intended plan change. |
| `HasActiveIncomingSupersedesLinkForUpdateTx` | `record_links_active_timeline_supersedes_dst_idx` on `(incident_id, dst_record_id, link_type)` `WHERE deleted_at IS NULL AND link_type = 'supersedes'` |

**Unchanged meaning.** Each statement keeps its predicate, its lock and its position in its command, so §4's lock order holds. The merge survivor lookup locks the same row it locked before, and now reads all of it. Two forms changed without changing what is written. The field reference and tag inserts take `manual`, the null confidence and the actor as parameters rather than literals. The merge's tag writes gained `AND deleted_at IS NULL` and `RETURNING`, and their rows were already locked as active. Error texts changed where the row package now names the operation, for example `get active record link`. No caller matches those texts, and S-24 settles the error contract. The duplicate-addition lookup in `InsertFieldReferenceTx` stays: it locks the existing reference, and the callers ignore the row it returns.

**F-039.** A new subtest of `TestMergeDeduplicatesOnlyFullFieldAwareTupleCharacterization`, "tag history matches stored rows" under V-STORE, repoints one moving tag and one colliding tag. The clock is `now + 1m + 123456789ns`. The subtest compares each entry's after side with the stored row, then applies the merge's tag inverses through the provider. It ran first on the unchanged code, in `links-s23-repro-links-20261221-1537`. Both after sides carried `…00.123456789Z` against the stored `…00.123456Z`, and the rollback failed with "rollback provider: stale target". With the row package, `RepointTagTx` and `TombstoneTagTx` return the stored row, the entries use it, and the subtest passes.

**F-040.** The restore that S-23 moved also inserted every value whose row its `UPDATE` missed. `prepareTx` has already refused any target with no row, in the same transaction, and nothing in Links deletes a row. The insert therefore ran only after a concurrent hard delete by another role, and then it resurrected a row that the rollback never checked. `RestoreLinksTx` and `RestoreTagsTx` now report such a row as `ErrNotFound`, and the provider returns `rollbackcontract.ErrTargetNotFound`, as preparation does. The `RETURNING` membership check stays, because one run may name a deleted link twice. Both reinsert statements are deleted.

**Boundary policy.** `tools/backend_module_boundaries.json` changed in two places:

- `links-source-tables` now allows `internal/rowstore/*.go` and no longer allows `internal/mergeeffects/*.go` or `internal/revisionprovider/*.go`. A table statement in either of those packages now fails V-BOUND.
- The exact `records` read grant for the field-reference tombstone moved from `internal/modules/links` and `tombstoneFieldReferenceStateTx` to `internal/modules/links/internal/rowstore` and `TombstoneFieldReferenceTx`. The statement keeps its tokens, so the granted SQL is unchanged.

No generated output digests the policy, and `make source-check CHECK=generated` passed.

**Row-shape count.** After S-23:

- **Structs.** Each table has one: `valuecodec.RecordLinkMutationValue` and `valuecodec.RecordTagMutationValue`.
- **Scanners.** Each table has one, in the row package.
- **Full-row column lists.** These appear only in the row package and in the bundle manifest, which G-28 keeps.
- **Narrower scans kept.** The `facts` reads, the association and reference-window reads, the projection dependency read and the bundle export each keep their own projection.

**Checks.**

| Check | Run | Result |
| --- | --- | --- |
| V-STORE on the unchanged code, with the F-039 subtest | `links-s23-repro-links-20261221-1537` | Failed as expected, as above |
| V-STORE, V-ACTIVE, V-LOCK, V-MERGED, V-ROUTE, V-PROVIDER | `links-s23-links-20261221-1546` | PASS, 6 rows, 6 of 6 units, no cache hits |
| V-ROLLBACK | `links-s23-revisions-20261221-1546` | PASS, no cache hits |
| V-ENTITY and V-ORDER-ENTITIES | `links-s23-entities-20261221-1547` | PASS, 2 rows, no cache hits |
| V-ORDER-ARTIFACTS, V-ORDER-TASKS, V-ORDER-TIMELINE (the root writers serve every owner) | `links-s23-{artifacts,tasksdecisions}-20261221-1547`, `links-s23-timeline-20261221-1548` | PASS, no cache hits |
| V-STORE, V-PROVIDER and V-ROLLBACK after F-040 | `links-s23b-links-20261221-1550`, `links-s23b-revisions-20261221-1550` | PASS, no cache hits |
| V-BOUND, before and after F-040 | `make lint CHECK=backend-boundary`, runs `20261221T154434Z-p794557` and `20261221T155057Z-p820952` | PASS |
| Generated outputs | `make source-check CHECK=generated`, run `20261221T154539Z-p806734` | PASS |
| Go lint, after the last edit | `make lint CHECK=go`, run `20261221T155154Z-p833148` | PASS |
| `git grep --untracked` for the deleted structs, scanners, helpers and sentinels | — | No matches |

**Paths changed.** `internal/modules/links/internal/rowstore/{links,tags}.go` (new), `internal/modules/links/{field_refs.go,internal/revisionprovider/repository.go}` (deleted), `internal/modules/links/{record_link_commands,collection_mutations,store,merge_effects,merge_test}.go`, `internal/modules/links/internal/mergeeffects/merge_effects.go`, `internal/modules/links/internal/revisionprovider/provider.go`, `tools/backend_module_boundaries.json`, this tracker.

#### S-24 record: Links-owned error contract (G-29)

**Change.**

| Path | Change |
| --- | --- |
| `association_lookup.go` | A new `ErrAssociationNotFound`. `LoadAssociationTx` returns it for a missing association, and its documentation says so. Other failures, including a link type that does not parse, are wrapped as `load association: …`. `EnsureAssociationTx` tests the no-rows case with `errors.Is`, not `!=`, and wraps any other failure as `look up association: …`. `ListAssociationsTx` collects its rows with `pgx.CollectRows` and wraps failures as `list associations: …`. |
| `record_reference_window.go` | The window collects with `pgx.CollectRows` and wraps every failure as `list record references: …`, the link type parse included |
| `projection_dependencies.go` | The scan and iteration failures now carry the read's existing name, as the query failure already did |
| `facts/tag_labels.go` | `TimelineTagLabelsAreCanonicalTx` reports a failed query, scan or iteration as `FactReadError`, as the `FactReader` methods do. Recovery already wraps the result as `validate restored Timeline tag labels: …`. |
| Artifacts `note_association_mutation.go` | Both sites match `links.ErrAssociationNotFound` instead of `pgx.ErrNoRows` |

Every wrap uses `%w`, so a cause such as `context.Canceled` still matches through `errors.Is`. V-CANCEL asserts exactly that. Nothing on the wire changes: a missing association is still the `actions` validation error, and any other failure is still internal.

**Left as they are.** `note_associations.go` keeps three `pgx.ErrNoRows` uses. They are Artifacts' own not-found convention for its Note and view reads, not a Links contract. Inside Links, `pgx.ErrNoRows` appears only where `association_lookup.go` and `internal/rowstore` translate it.

**Evidence.**

- *V-STORE.* `TestFieldAwareLinkIdentityAndMergeCharacterization` now loads the null-field link as an association. It then requires `ErrAssociationNotFound`, and never `pgx.ErrNoRows`, for a field reference and for an unknown link ID.
- *Artifacts.* `TestNoteAssociationResource` previously required only some error for a duplicate removal. It now requires the `actions` validation error in two cases:
  - **Unknown association:** the removal names an unknown association, so the check before any write refuses it.
  - **Duplicate removal:** the same association is removed twice, so the second removal finds nothing.
- *A failed first attempt.* The first run built the unknown reference as `record_link:<UUID>`, and Note admission refused it. A Note association `item_ref` is the base64url form of the link UUID's 16 bytes. This was a fault in the test, fixed in the second run.

**Mutation proof.** Each run used cache mode `off`, and the two files were restored from digest-checked backups after each run.

| Mutation | Run | Result |
| --- | --- | --- |
| `LoadAssociationTx` returns the driver error again | `links-s24-mutl-{links,artifacts}-20261221-1601` | V-STORE failed at "load field reference association error = no rows in result set". The Artifacts row failed at "unknown association error = no rows in result set". |
| The check before writes matches `pgx.ErrNoRows` | `links-s24-muta1-artifacts-20261221-1601` | Failed at "unknown association error = links: association not found" |
| The second removal matches `pgx.ErrNoRows` | `links-s24-muta2-artifacts-20261221-1601` | Failed at "duplicate removal error = links: association not found" |

**Checks.**

| Check | Run | Result |
| --- | --- | --- |
| V-STORE, V-CANCEL, V-NOTES | `links-s24-links-20261221-1556` | PASS, 3 rows, 14 of 14 units, no cache hits |
| `module.artifacts.linked_notes.note_association_resource` | `links-s24-artifacts-20261221-1556`, then `links-s24b-artifacts-20261221-1600` | Failed on the malformed test reference above, then PASS |
| V-REF | `links-s24-workbook-20261221-1557` | PASS, 2 rows, no cache hits |
| V-TAGLABEL | `links-s24-recovery-20261221-1557` | PASS, no cache hits |
| V-RESTORE | `links-s24-revisions-20261221-1558` | PASS, no cache hits |
| V-BOUND (reads restructured, SQL text unchanged) | `make lint CHECK=backend-boundary`, run `20261221T155825Z-p868217` | PASS |
| Go lint, after the last edit | `make lint CHECK=go`, run `20261221T160150Z-p906141` | PASS |
| `git grep pgx.ErrNoRows` in `note_association_mutation.go` and the S-24 Links files | — | Only the two translations in `association_lookup.go` |

**Paths changed.** `internal/modules/links/{association_lookup,record_reference_window,projection_dependencies,store_test}.go`, `internal/modules/links/facts/tag_labels.go`, `internal/modules/artifacts/{note_association_mutation,note_associations_integration_test}.go`, this tracker.

#### S-25 record: residue, names and inventory (G-30)

**Renames.** The functions changed name and the sorted selectors in `tools/test_families/module.links.json` followed. No row ID changed.

| Old name | New name | Row | Why |
| --- | --- | --- | --- |
| `TestTypedLinksAndTags_Unit` | `TestTypedLinksAndTagsPersistAsStructuredRows` | `module.links.store.typed_links_and_tags_persist_as_structured_rows_8daeea1ad1` | The test is store-backed and runs under a store row, so `_Unit` misled. The new name is the row's. |
| `TestMutationRecursivelyIsolatesConstructionAndReaders` | `TestMutationIsolatesConstructionAndReaders` | `module.links.unit.immutable_mutation_value_isolated_96e35c81c9` | S-22 replaced the recursive copy with typed values. Nothing recursive is left to test. |
| `TestBuildRecordMutationValuesEmitCanonicalFreshMaps` | `TestRecordMutationValuesEmitCanonicalFreshMaps` | `module.links.unit.canonical_valuecodec_is_pure_and_exact_9181a7cf12` | S-22 removed the builders. The test now checks the typed values' `Map`. It sorts last in its selector. |

`make generate` changed one generated file, `tools/execution_topology_render_index.json`. Only its hash of the family manifest and its input digest changed.

**Residue sweep.**

| Check | Method | Result |
| --- | --- | --- |
| Unused code | `deadcode` from `golang.org/x/tools` v0.52.0, built from the local module cache into the scratchpad, with the direct Go environment | Nothing in Links. Three scopes were run: `./cmd/...`, then `./cmd/... ./tools/...`, then test mode over `./cmd/... ./tools/...`, Links and the packages that import Links test support (Entities, Assessments, Database Migrations, the app performance fixture). A test-mode run over Links tests alone reports ten test-support helpers. Every one has a caller outside Links. |
| Removed identifiers | `git grep --untracked` outside `docs/` for every type, function and error that S-20 to S-24 removed, and for the two deleted file names | None remain. The `RepointMerged*Command` hits are S-21's aliases. `RecordRefCollectionCommand` in Timeline is Timeline's own type. |
| Driver sentinel | `git grep pgx.ErrNoRows` in Links production code | Only translations: `association_lookup.go` (two), `internal/rowstore` (three) and `store.go` (one, into a boolean) |
| Doc comments | The renamed tests and the files S-20 to S-24 changed | They match the code. The new names needed no comment change. |
| §2 inventory | Every Links Go file in the tree against the §2 rows, by path | 62 rows and 62 files, none missing and none uninventoried. There are still 32 top-level test functions. |
| §4 and §8 | Every `.go` path and test name in both sections | `field_refs.go` in §4 and the old store test name in §8 were stale, and are corrected. The §4 Note association row now states the S-24 sentinel. |

**Evidence that the renamed tests ran.** A passing run keeps no test output. The plan's `-run` patterns name all three new functions. The test-service journal of the store row records `TestTypedLinksAndTagsPersistAsStructuredRows`. A direct `go test -v` of the two pure packages, used only to confirm the names resolve, ran and passed both renamed tests.

**Checks.**

| Check | Run | Result |
| --- | --- | --- |
| `make generate` | `20261221T160520Z-p910767` | PASS |
| V-CATALOG, `make source-check CHECK=catalog` | `20261221T160619Z-p914427` | PASS |
| `make source-check CHECK=generated` | `20261221T160622Z-p914576` | PASS |
| Go lint, `make lint CHECK=go` | `20261221T160637Z-p917477` | PASS |
| V-STORE, V-CODEC and V-MUTATION, same row IDs | `links-s25-links-20261221-1606` | PASS, 3 rows, 5 of 5 units, no cache hits |

**Paths changed.** `internal/modules/links/route_projection_history_test.go`, `internal/modules/links/internal/{mutationvalue/mutation_test,valuecodec/valuecodec_test}.go`, `tools/test_families/module.links.json`, `tools/execution_topology_render_index.json` (generated), this tracker.

#### S-26 record: validation, consolidation and handoff

**Consolidation.** The tracker leads with current state again:

- §1 states that session F is complete and not committed. It adds `rowstore` to the module shape and drops the three open items that S-20 and S-23 resolved.
- §5 keeps the standing findings and F-038. F-006 names the table policy paths that S-23 set.
- The twelve findings session F resolved moved to §5A unchanged: F-005, F-011, F-030 to F-037, F-039 and F-040. Each names its resolving slice.
- §11 keeps SP-1 and the restart procedure. RB-006 and RB-007 moved to §11A.
- T-033 to T-040 moved to §9, and the session F planning log to §10. T-040 is `DONE`.
- §15 moved into the History part after §14, with its number unchanged. Its plan text is kept. Outcome notes now follow the two places where the result differs from the plan: the RB-007 risk in §15.3, and the routing and policy sentences in §15.4.
- §12 gains AC-23 and AC-24.

A scratchpad script made the move. It compared the source and the result before writing:

- each finding, work item, blocker and criterion row appears exactly once, and every gap and slice row keeps its count;
- every run ID present before is still present;
- every source line survives, apart from the edits this record lists.

**§15.5 criteria.**

| Criterion | Evidence | Result |
| --- | --- | --- |
| 1. G-24 to G-30 resolved, G-23 and G-31 recorded | G-24 S-19, G-25 S-20, G-26 S-21, G-27 S-22, G-28 S-23, G-29 S-24, G-30 S-25. G-23 is SP-1, which awaits approval. G-31 is F-038, recorded and not planned. | PASS |
| 2. No wire shape, stored data, migration, grant, authored contract or generated output change, except catalog routing | No changed path under `contracts/`, `db/`, `packages/`, `apps/`, `web/` or `internal/gen/`, and no SQL file. Outside `internal/` and this tracker, three files changed: the boundary policy (S-23), the Links family manifest (S-25) and the render index that `make generate` derives from it (S-25). Error texts inside the server changed in S-23 and S-24. No response carries them. | PASS |
| 3. Each slice's rows pass after its last edit, and any rerun follows a diagnosis | Each record's check table. The mutation and reproduction runs failed by design. The one unplanned failure was S-24's first Artifacts run, which failed on a malformed test reference. It was diagnosed and fixed before the rerun. | PASS |
| 4. Every owner applies `actions[]` in request order, or RB-007 records otherwise | S-19 closed RB-007. The S-20 record shows request order in Links, Artifacts, Tasks/Decisions, Entities and Timeline, and the S-19 case matrices pass in all four owners. | PASS |
| 5. No caller outside Links pre-locks additions or calls a collection command per action | S-20 record. Artifacts and Tasks/Decisions still validate a whole request before the first write, which the criterion permits. | PASS |
| 6. One struct and one scanner per stored row, and no `reflect` in Links | `git grep --untracked` on the final tree. `valuecodec.RecordLinkMutationValue` and `RecordTagMutationValue` are the only full-row structs. `scanLink` and `scanTag` in `internal/rowstore` are the only scanners. No Links production or test-support file imports `reflect`. | PASS |
| 7. No driver sentinel in a Links contract | S-24 record and the S-25 sweep. In Links production code, `pgx.ErrNoRows` appears only where it is translated. | PASS |
| 8. `make lint CHECK=go` and V-BOUND pass | Go lint `20261221T160637Z-p917477` ran after the last code edit, in S-25. V-BOUND `20261221T161012Z-p922573` ran on the final tree. | PASS |
| 9. `make lint-markdown` passes, and every change it makes is reviewed | Run after the consolidation: 159 files checked and no fixes applied. Spec-trace found nothing. | PASS |
| 10. The final diff touches only the paths named in §15.7 | A scratchpad audit expanded every **Paths changed** entry in §15.7 and compared the result with `git status --porcelain --untracked-files=all`. It found 55 paths named and 55 changed (47 modified, six new, two deleted), with no change unnamed and no named path unchanged. `git diff --check HEAD` is clean, and the six new files have no trailing whitespace. | PASS |

**Behavior.** Session F changed observable behavior in two places:

- As planned, Artifacts and Tasks/Decisions apply a collection mutation's actions in request order (S-20, Core 01 REQ-01-069). A mutation that names each item once is unaffected.
- A rollback of a merge's tag entries, which preparation had refused as stale, now succeeds (S-23, F-039).

No wire shape and no stored data changed.

**Handoff state.**

1. Nothing in session F is committed. The working tree holds the 55 paths above and no other change. Two deletions, `internal/modules/links/field_refs.go` and `internal/modules/links/internal/revisionprovider/repository.go`, are not staged. The six new files are untracked.
2. SP-1 (§13.4) awaits approval by name.
3. F-038 (G-31) is the next Links candidate. It needs evidence about the maintenance role and then a schema authorization.
4. No `make check`, `ci` or release run was made. Each slice's targeted rows covered its changes, and no change introduced a risk that only a broader suite would expose.
5. A later session starts with the §11 restart procedure and the §8 selections.

Final Markdown lint, after the last edit to this tracker: `make lint-markdown` passed, with 159 files checked, no fixes applied and the `git status` list unchanged.

**Paths changed.** This tracker.

## 16. Remediation Plan, Session G

Session G removes the work that Links still does twice and the authority it holds without using, and moves the module further toward a production-ready state. This section was written on 2026-12-21 UTC as a documentation-only step against `main` at `a7ded35b4`. No code, test, policy, migration or generated file changed. Execution needs authorization (RB-008). S-32 also needs a schema authorization by number (RB-009). The owner authorized each slice on 2026-12-21 and granted RB-009 for migration 00059, and the section moved into the History part when session G closed.

Session F left no unreachable function, no legacy marker, no unread member and no second row shape. What remains is redundant work and unused authority:

- a collection addition is locked and admitted twice in one request;
- a retained history value is decoded up to four times;
- the ensure path looks a link up twice;
- six statements on the two tables sit outside the row package, where no rule checks them;
- one policy rule repeats what the compiler enforces;
- the runtime role holds a grant that no Links statement uses.

Session G keeps the properties in §§14 and 15 and adds five:

1. Each addition is locked and admitted once per request, and only an admitted collection can be applied.
2. Each operation decodes each retained value once and reads each row once. No Links code converts a typed value back to a map in order to check it.
3. Outside `facts` and `sourcestate`, every statement on `record_links` and `record_tags` is in `rowstore`, and the boundary checker enforces where writes and locks may appear.
4. Boundary policy states only what the Go toolchain does not already enforce.
5. On the two tables, the runtime role holds only the privileges that their owner uses.

### 16.1 Survey method and results

The scans are survey aids. `make lint CHECK=go`, V-BOUND and the §8 rows remain the canonical checks.

| Check | Method | Result |
| --- | --- | --- |
| Unreachable functions and legacy markers | The S-25 `deadcode` survey of this tree, and `git grep` for legacy, compat, deprecated, transitional, fallback, TODO and similar words in Links production code | None in Links |
| Discarded results | Blank assignments in Links production code | One, `_, columns, _ := attributedTable(kind)` in `sourcestate/port.go`, which needs only the column list. Kept. |
| Exported symbols and fields | The S-25 export scan, rerun, and a scan of every exported struct field in the four public packages for a reader | Every export is used, or is a signature type or an enum member. Every exported field has a reader. |
| Full read of the write, history and association paths | `collection_actions.go`, `collection_mutations.go`, `record_link_commands.go`, `association_lookup.go`, `store.go`, `projection_dependencies.go`, `record_reference_window.go`, `internal/revisionprovider`, `internal/mergeeffects`, `internal/valuecodec` and `internal/rowstore`, with their callers in Artifacts, Tasks/Decisions, Entities, Timeline and the assemblies | F-041 to F-044 and F-046 |
| Collection admission per request | Every call of `ValidateReferenceCollectionTx` and `ApplyReferenceCollectionTx` outside Links | Artifacts and Tasks/Decisions validate each collection change before their first write and then apply it, so each addition is locked and admitted twice and each payload is parsed twice. The Entities conflict preview calls the validation entry only to lock and admit additions before reading their labels. Timeline, the Entities writes and the Timeline assembly apply once. (F-041) |
| Decodes per retained value | Calls of the codec decoders and of `ValidateHistoryMutation` | The rollback provider decodes a side up to four times and converts typed current rows to maps and back. `mergeeffects` decodes `link.Map()` to recheck a row it already holds as a typed value. Bundle preparation decodes each external row once, which is input admission. (F-042) |
| Statements by package | `tx.Query`, `tx.QueryRow` and `tx.Exec` on the two tables | The root holds six statements in four files, and one takes `FOR UPDATE`. Every write is already in `rowstore` or `sourcestate`. (F-044) |
| Policy against the compiler | Each Links rule in `tools/backend_module_boundaries.json`, compared with what Go's `internal/` rule enforces | `link-revision-provider-import` admits exactly the importers that Go admits. (F-045) |
| Runtime grants | Migration 00014, `tools/schema_object_ownership_manifest.json` and its generator, Core 04 §12.3.1A REQ-04-153, and every `DELETE` on the two tables | Runtime holds `DELETE` on both tables, as class `table_read_write`. No runtime statement deletes a row. The generated `maintenancequery.Delete` runs only in the harness reset (`internal/platform/harnessruntime/reset.go`). Three test files delete rows as fixture setup. Otherwise, rows are removed physically only by the `ON DELETE CASCADE` from `records` and `incidents`, and no runtime statement deletes either. REQ-04-153 defines `table_read_insert_update` for exactly this state, and ten tables use it. The class is set in the generator's authored table lists, and the manifest is generated from them. (F-038) |

Considered and kept, with reasons:

- The link commands keep wrapping the unexported `errInvalidRecordLink`. Their callers are owner code that has already admitted the input, so an invalid tuple is a programming error. `EndpointUnavailableError` is the one outcome a user can reach, and it is exported. `CollectionValidationError` stays the error for user-supplied collection actions.
- `facts` keeps its own SQL. It is a read-only public package, and `links-retained-field-facts-read-only` already enforces that. Moving its five purpose-built reads into `rowstore` would couple them to the row package and add no check.
- `sourcestate` keeps its bundle statements, which the bundle manifest binds.
- The test fixtures that delete rows keep doing so. They run inside rolled-back test transactions. S-27 found that they connect as the cluster superuser or as the table owner, so S-32 does not affect them.
- `UpsertLinkCommand.OwnerUserID` keeps its name. The owner is a stored link field, unlike the actor that other commands name.
- `InsertFieldReferenceTx` keeps returning the locked existing row, because the lock is part of the field-reference contract.
- Everything that §15.1 kept stays kept, for the reasons given there.

### 16.2 Gap register

Areas: S = specification, I = implementation, T = tests, D = documentation, P = boundary or routing policy.

| Gap | Source | Remediation | Area | Rationale | Long-term benefit | Compatibility and migration impact | Risk if unresolved | Validation criteria | Slice |
| --- | --- | --- | --- | --- | --- | --- | --- | --- | --- |
| G-32 | F-041, F-043, F-038 | Before any change, characterize what S-28, S-30 and S-32 must preserve. (1) In Artifacts and Tasks/Decisions create and patch, send a request where a collection addition is refused alongside another refused change, in both orders. Record which error wins, and that the refused request leaves no record, link, tag, history entry or allocated identifier. (2) For Note association ensure: an existing association keeps its provenance and records no history entry. Record the outcome when the counterpart is soft-deleted and when the association is absent. (3) Gather the F-038 role evidence: the role that the store harness and the portability fixtures run as, the role of the harness reset, and that a cascade from `records` or `incidents` removes Links rows when the deleting role holds no `DELETE` on them. Prefer subtests of registered tests, and prove each with a probe run. | T | S-28 keeps validation ahead of the first write and must not change which error wins. Core 01 REQ-01-705 orders only the classification of the addressed record, and the survey found no clause that orders refusals among the changes of one request, so only evidence pins the current order. S-32 removes a privilege that no test exercises as the runtime role. | Each structural slice changes code under evidence that fails if behavior changes | Test additions only | A structural slice silently changes error precedence, or the revoke breaks a cascade or a fixture | Every case has a recorded outcome in §16.7. A nonconformance is recorded, never asserted as correct. | S-27 |
| G-33 | F-041, F-047 | Replace the validation entry and its input shape with prepare and apply. `PrepareReferenceCollectionTx` takes the incident, field, link type, expected target type and actions. It checks the field's link policy, locks the additions in one statement in canonical UUID order, admits them, and returns a prepared collection bound to that transaction. Applying the prepared collection takes only the source, actor and time. It locks and admits the source: as a member of the field's family for an assignment field, and as a fresh endpoint when there are additions. It then applies the actions in request order and publishes their effects. A prepared collection applies once. Artifacts and Tasks/Decisions prepare during their validation pass, keep the prepared collection for each field, and apply it during their write pass, so each payload is parsed once. Both owners check and prepare a request's fields in field-key order, in a create as a patch already does, so a request names the same refused field on every run and locks its additions in the same order (F-047). The Entities conflict preview prepares and does not apply. Timeline and the Entities writes prepare, then apply. Delete `ReferenceCollectionValidation` and `ValidateReferenceCollectionTx`. | I, T | Two shapes describe one command. The second admission repeats a lock statement and a merged-facts read whose answer cannot change, because the additions stay locked from the first. A value that only admission can produce makes "apply only what was admitted" a property of the types instead of a convention. Dropping the early validation was considered and rejected: it moves the refusal after the first write and can change which error wins. Checking a create's values before its collections, each in key order, was considered too. It keeps today's create outcomes but leaves creates and patches with two precedence rules. | One admission path, one lock pass and one parse per request. A caller cannot apply unadmitted additions. | Internal Go API in Links, Artifacts, Tasks/Decisions, Entities and the Timeline assembly. No wire or stored change. A create refused in more than one field can name a different field: a Task create refused in `task.owner_user_id` and `task.linked_record_ids` will name `task.linked_record_ids`, as a patch already does. In every patch path the owner already locks the source before validation. S-28 checks the create paths, where the source is new. | Every request pays a second lock statement and merged read, and two shapes must be kept in step | The §15.3 collection evidence rows, V-CONFLICT, V-PASTE, V-LOCK, V-MERGED, V-STORE, V-ENTITY and the S-27 cases pass, with the two create cases updated as F-047 plans: the Task create names `task.linked_record_ids`, and the two-collection Finding create names `finding.contradictory_refs` on every run. `git grep` finds no `ReferenceCollectionValidation`. V-BOUND and Go lint pass. | S-28 |
| G-34 | F-042 | The codec decodes a retained mutation once, into a typed value per kind that holds the operation and the typed before and after sides. `ValidateHistoryMutation` becomes that decode with its result discarded. The provider parses each target once into a prepared target for its kind, keeps the current row as the typed value from `rowstore`, and compares typed values. Delete `historyMaps`, the map-typed current value, the kind-only fields of the shared struct, the repeated decodes, and the identity checks and decode-error branches in `writeRecordLinksTx` and `writeRecordTagsTx` that `parseTarget` already decided. For `mergeeffects`, decide from the table's constraints whether the recheck of a stored row can fail. If it cannot, delete it. If it can, check the typed value directly. Before deleting each branch, confirm that an earlier check refuses every input that would reach it. | I, T | The decode is the admission, so repeating it adds no check. A branch that cannot run reads like a guarantee it does not give. Map round trips hide the typed values that S-22 and S-23 introduced. | Rollback reads like its rules: parse once, read current state once, compare, write. A change to a value's shape is made in one decode. | Private packages only. Describe results, refusal precedence and target order are unchanged. | Every shape change must be repeated in several decode sites, and the dead branches invite wrong fixes | V-CODEC, V-PROVIDER, V-ROLLBACK, V-ROUTE, V-STORE, V-ENTITY and Go lint pass. The provider and `mergeeffects` call no decoder on a value they hold as a typed value. | S-29 |
| G-35 | F-043 | Give the link commands one ensure path. Ensure looks up the null-field link once, through `rowstore`, with the lock that the upsert takes. An existing link is returned unchanged, with no history entry. Otherwise ensure admits the endpoints and inserts, through the insert step it shares with the upsert. The two association reads move into `rowstore` with their narrow projections. The list read names its columns in each branch instead of selecting `*`. | I, T | On the absent path the link is read twice. The second, locked read cannot find a row that the first missed, because callers hold both endpoint locks. `SELECT *` ties the read to the table's full column list. Taking the lock keeps the returned association active until commit. | One lookup per ensure, and Note association reads that name what they read | Internal to Links. The existing-link path now holds the link's row lock until commit. | A redundant read on the Note creation path, and a read whose meaning shifts with each new column | The S-27 ensure cases, V-ASSOC, V-NOTES, V-STORE, V-LOCK, V-ENTITY, V-BOUND and Go lint pass. `association_lookup.go` holds no SQL. | S-30 |
| G-36 | F-044 | Move the root's remaining statements into `rowstore`: the incoming-supersedes lock read, the projection-dependents read and the reference window. Each keeps its projection and its query plan, and the plan test reads the statement from `rowstore`. Then remove `internal/modules/links/*.go` from `links-source-tables`. Add one `sql_table_access` rule per table, scanning `internal/modules/links/**`. Each rule allows writes only in `rowstore` and `sourcestate`, locks only where the move leaves them (expected: `rowstore` alone), and reads in `rowstore`, `facts` and `sourcestate`. | I, P, T | Since S-23 every write lives in `rowstore` or `sourcestate`, but nothing checks it, and a new statement in the root would pass V-BOUND today. A checked rule turns that property into an invariant. | A reviewer finds every write and lock on the two tables in one package, and the checker refuses a stray one | Internal to Links and the boundary policy. Statement text and plans are unchanged. | The property holds only as long as every author remembers it | V-REF, V-PLAN, V-CANCEL, V-RESTORE, V-ROUTE, V-ORDER-TIMELINE (supersede), V-STORE, V-BOUND and Go lint pass. A probe statement added to the root fails V-BOUND and is removed. | S-31 |
| G-37 | F-045 | Delete the `link-revision-provider-import` rule. | P | It admits exactly the importers that Go's `internal/` rule admits, so it cannot fail on code that compiles. Rules that restate the compiler go unread and hide the rules that matter. | The boundary policy lists only invariants that Go cannot express | Policy data only. The policy schema and its generated validator are unaffected. | Noise in the policy | V-BOUND and V-CHECKER pass. `git grep` finds no reference to the rule ID. | S-31 |
| G-31 | F-038 | Narrow the runtime grant. In `tools/database-migrations/generate-catalog-projections.mjs`, add `record_links` and `record_tags` to `runtimeReadInsertUpdateTables`. Write a migration, 00059 if that is still the next number, that revokes `DELETE` on both tables from `cartulary_runtime`, with a Down that restores it. Regenerate the ownership manifest and its projections with `make generate`. Recovery keeps `table_restore`. The S-27 role evidence must first show that no runtime path or cascade depends on the grant. | I, T | Links tombstones rows and never deletes them, and REQ-04-153 defines `table_read_insert_update` for state that its owner changes in place and never deletes. An unused grant is attack surface, and it misstates the design. The specification needs no change: the class exists, and the generated manifest records each object's class. | The database refuses a runtime hard delete of authoritative relationship state, so the tombstone design is enforced, not merely followed | One grant-only migration, plus the regenerated manifest and catalog projections. No row changes. Restore runs as Recovery and is unaffected. | The runtime role keeps a privilege that could erase rows without a tombstone or a history entry | RB-009 is granted for the named number. `make generate`, `make source-check CHECK=schema`, `make source-check CHECK=generated`, V-DDL and V-ACL pass. A one-off Up and Down proof runs inside a registered migration test. After the revoke, a `DELETE` of a record by the runtime role still removes its rows from both tables (S-27). V-STORE, V-ROUTE, V-ROLLBACK, V-ENTITY, V-BUNDLE and V-RESTORE pass. | S-32 |
| G-38 | F-046, residue | After S-28 to S-32, fold `validateSupersedesEndpointsTx` into the shared endpoint admission plus its record-type rule. Replace `intPointersEqual` with the codec's comparison or a typed equality. Recheck unused code, legacy markers, doc comments, names, routing and generated drift. Refresh §2, §4 and §8. | I, D, P | Each structural slice can orphan a helper or a comment, and two copies of one rule drift apart | Inventory, names and routing match the code | Internal only | Stale inventory, and small duplicates that diverge | Go lint and the S-25 scans pass. `make source-check CHECK=generated` passes, and V-CATALOG passes if routing changed. | S-33 |
| G-23 | SP-1, G-07 | Carried forward unchanged | S | Approval belongs to the owner | — | None until adopted | Acceptance stays silent on the read's normative rules | Recorded as awaiting approval | — |

### 16.3 Slices and sequence

Each slice is one workstream. The tracker is updated after each slice and before the next begins.

| Slice ID | Depends on | Intended change | Files/packages likely involved | Contract risks | Tests to add or preserve | Validation command | Rollback note | Completion criterion |
| --- | --- | --- | --- | --- | --- | --- | --- | --- |
| S-27 | RB-008 | Characterize request precedence, ensure and grant use (G-32) | Artifacts and Tasks/Decisions mutation tests, the Artifacts Note association tests, Links store tests, a migration test for the cascade case, and a probe of the harness roles | A case shows nonconformance. Record it and do not assert it as correct. | The G-32 cases, as subtests of registered tests | V-ORDER-ARTIFACTS, V-ORDER-TASKS, V-ASSOC, V-STORE and V-DDL, each with a probe run | Remove the new cases | Every case has a recorded outcome, and S-28, S-30 and S-32 have their entry evidence |
| S-28 | S-27 | Prepared collection admission (G-33) | `collection_actions.go`, `collection_mutations.go`; Artifacts `mutation_collections.go`, `mutation_create.go`, `mutation_patch.go` and `mutation_shared.go`; Tasks/Decisions `mutation_collections.go`, `mutation_create.go`, `mutation_patch.go` and `mutation_capabilities.go`; Entities `hostidentity/party_assignments.go`; `timelineassembly/relationship_adapters.go` | Error precedence, lock order, action order, replay | The S-19 and S-27 cases; one lock pass per request under V-LOCK | The §15.3 collection evidence rows, V-CONFLICT, V-PASTE, V-STORE, V-LOCK, V-MERGED, V-ENTITY, V-BOUND, Go lint | Revert | No `ReferenceCollectionValidation`, and one admission per request |
| S-29 | RB-008 | Decode each retained value once (G-34) | `internal/valuecodec`, `internal/revisionprovider/provider.go`, `internal/mergeeffects/merge_effects.go`, `revision_provider_contribution.go` | Refusal precedence (not reversible, then not found, then stale), describe order, history shape | V-CODEC and V-PROVIDER cases preserved. A case for the check that covers each deleted branch, where none exists yet. | V-CODEC, V-PROVIDER, V-ROLLBACK, V-ROUTE, V-STORE, V-ENTITY, Go lint | Revert | No repeated decode, no map round trip and no unreachable branch in the two packages |
| S-30 | S-27 | One ensure path, with the association reads in `rowstore` (G-35) | `association_lookup.go`, `record_link_commands.go`, `internal/rowstore/links.go` | Existing provenance, no-op ensure, lock order against merge repointing | The S-27 ensure cases | V-ASSOC, V-NOTES, V-REF, V-STORE, V-LOCK, V-ENTITY, V-BOUND, Go lint | Revert | One lookup per ensure, and no SQL in `association_lookup.go` |
| S-31 | S-30 | Root statements in `rowstore`, write and lock rules, and the redundant rule removed (G-36, G-37) | `store.go`, `projection_dependencies.go`, `record_reference_window.go`, `export_test.go`, `record_reference_plan_test.go`, `internal/rowstore`, `tools/backend_module_boundaries.json` | Statement text and plans, cancellation, policy scope | V-PLAN against the moved statement; a probe statement that V-BOUND must refuse | V-REF, V-PLAN, V-CANCEL, V-RESTORE, V-ROUTE, V-ORDER-TIMELINE, V-STORE, V-BOUND, V-CHECKER, Go lint | Revert, including the policy | The root holds no statement on the two tables, and the new rules pass and refuse the probe |
| S-32 | S-27; RB-009 | Narrow the runtime grant (G-31) | A new migration in `db/migrations`, `tools/database-migrations/generate-catalog-projections.mjs`, and the outputs `make generate` rewrites, including `tools/schema_object_ownership_manifest.json` | A runtime path or cascade that deletes, generated drift, a wrong Down | The one-off Up and Down proof | `make generate`, `make source-check CHECK=schema`, `make source-check CHECK=generated`, V-DDL, V-ACL, V-STORE, V-ROUTE, V-ROLLBACK, V-ENTITY, V-BUNDLE, V-RESTORE | Remove the migration, revert the generator edit, and regenerate | Both tables have runtime class `table_read_insert_update`, and V-ACL passes |
| S-33 | S-28 to S-32 | Residue (G-38) | Changed paths; §2, §4 and §8 | Routing drift | — | Go lint, the S-25 scans, `make source-check CHECK=generated`, and V-CATALOG if routing changed | Revert | No unused path or stale name, and the inventory matches the code |
| S-34 | S-33 | Validation and handoff | This tracker | Losing evidence when session G moves into the History part | — | `make lint-markdown` and the final diff audit | Restore the tracker from Git | §16.5 met |

Sequence:

1. S-27 runs first, so that S-28, S-30 and S-32 change code under evidence.
2. S-28 follows S-27. It is the largest slice and the only one that crosses owners.
3. S-29 shares no file with the other slices. It may run at any point after authorization.
4. S-30 precedes S-31. Both move root statements into `rowstore`, and the S-31 policy change needs the root free of statements.
5. S-32 needs only S-27 and RB-009. Without RB-009 it is skipped, G-31 stays planned, and S-27's evidence stays recorded for later.
6. S-33 and S-34 close the session.

Risks that cross slices:

- **Error precedence in S-28.** If S-27 shows an outcome that the prepared form cannot keep, keep preparation where validation runs today. That position is the reason to prepare early. Record any outcome that still differs, and stop before changing it. S-27 found no such outcome. The only planned change of precedence is F-047's, field-key order for creates. Any other changed outcome stops the slice.
- **Lock order in S-28 and S-30.** The additions are locked in canonical UUID order, and in every patch path the owner locks the source first. S-28 checks the create paths. S-30 checks ensure's new link lock against merge repointing, which locks the loser's envelope, then its links, then their endpoints. V-LOCK, V-MERGED and V-ENTITY run after each slice.
- **Static SQL resolution in S-30 and S-31.** Keep each moved statement a literal or a resolvable template in `rowstore`. Do not weaken the checker.
- **Rule semantics in S-31.** If `sql_table_access` cannot express a write and lock rule scoped to one module's paths, stop and record it. A checker change needs its own checker tests (V-CHECKER), so it does not belong in this slice.
- **The migration in S-32.** A deployed migration is undone only by another migration. RB-009 names the number. The Down is written and proven once, because registered tests do not run Downs above 29. Edit only the generator's authored list. The manifest itself is generated. *Outcome:* the registered rollback test already round-tripped 57 and 58, so S-32 added 59 to it, and the Down proof is permanent. Generation also needed version 59 in the authored owner allocation (§16.7 S-32).

Selection rules for every slice:

- Run the rows that the slice names. Include V-BOUND when the slice adds or moves SQL text, policy or cross-owner calls, and Go lint when it removes or renames code.
- For a slice that touches several owners (S-27, S-28, S-32), take the rows of each changed package from `make task-guide OWNER=<owner> DETAIL=rows`. Size the selection with `make test-affected` before choosing anything broader.
- Prove new subtests with a probe or mutation run, because passing runs keep no subtest output.
- No `make check`, `ci` or release run is planned. Broaden only for a concrete risk that the targeted rows cannot cover, and record the reason first. For S-32, check first that V-DDL and V-ACL cover the migration.

### 16.4 Compatibility and migration summary

No slice changes a wire shape, stored data or an authored contract. S-28 changes internal Go APIs used by Artifacts, Tasks/Decisions, Entities and the Timeline assembly. S-31 changes the boundary policy: one path leaves `links-source-tables`, two rules are added and one is removed. If authorized, S-32 adds one grant-only migration and regenerates the ownership manifest and the outputs derived from it. It changes no row and no Recovery privilege. Backups are unaffected, because they restore data as Recovery, and the migrations recreate the grants.

No response changes. Two internal behaviors change. In S-30, ensure holds an existing association's row lock until commit. In S-32, the runtime role loses the ability to delete rows from the two tables, which no runtime statement does.

No compatibility layer is planned. `ReferenceCollectionValidation`, `ValidateReferenceCollectionTx`, the repeated decodes, the unreachable branches and the redundant rule are removed, not kept alongside their replacements.

*Outcome.* The plan held, with four differences:

- S-28 also changed which refusal a create names when several of its fields are refused: the field whose key sorts first, as for a patch (F-047, found in S-27). The response shape is unchanged.
- S-31 removed two rules, not one. The new `record_links` rule also states what `links-retained-field-facts-read-only` stated. `facts` gained no `record_tags` read grant, because it reads tags only through the active view.
- S-32 also allocated version 59 in `tools/database-migrations/owner-allocation.mjs`, which the plan did not name, and added 59 to the registered rollback test.
- S-33 removed `rowstore.ReferenceWindowStatement`, which S-31 had added for the plan test, and changed the wrapping text of a database failure on supersedes endpoints.

### 16.5 Completion criteria for session G

1. G-32 to G-38 are resolved, with evidence in §16.7. If RB-009 is granted, G-31 is resolved too. Otherwise it stays planned, with the S-27 evidence recorded. G-23 stays recorded.
2. No wire shape, stored data or authored contract changes. Generated outputs change only through `make generate` after the authored edits of S-32, and catalog routing changes only where a slice record names the change.
3. Each slice's rows pass after its last edit. Any rerun follows a diagnosis.
4. No caller locks or admits a collection addition twice in one request, and `ReferenceCollectionValidation` is gone.
5. No Links operation decodes a retained value twice or decodes a value that it holds as a typed value.
6. The root package holds no statement on `record_links` or `record_tags`, and V-BOUND refuses a probe statement placed there.
7. Each Links rule in the boundary policy states something that Go does not enforce.
8. If S-32 ran, both tables have runtime class `table_read_insert_update`, and V-DDL and V-ACL pass.
9. `make lint CHECK=go` and V-BOUND pass.
10. `make lint-markdown` passes, and every change it makes is reviewed.
11. The final diff touches only the paths named in §16.7.

AC-25 records the planning step: the session G plan gives every gap a remediation, area, rationale, benefit, compatibility impact, risk and validation, and every slice its dependencies, risks and exit criteria. Result: PASS, §16. AC-26 will record execution against this list. Result: pending.

### 16.6 Work items and planning log

The work items T-041 to T-048 moved to §9, and the planning log to §10, when session G closed.

### 16.7 Session G slice records

Each slice's record follows, in the order the slices ran.

#### S-27 record: request precedence, ensure and grant use characterized (G-32)

**Authority.** The owner authorized S-27 alone on 2026-12-21 ("Start S-27"). S-28 to S-34 stay under RB-008. Production code did not change.

**Governing text.** Core 01 REQ-01-705 orders only the classification of the addressed record, and no clause orders the refusals among the changes of one request, so the precedence cases below record behavior and do not test conformance. For Note associations, the Core 01 route text says that a duplicate existing add is a successful no-op that preserves existing provenance, and that deleted counterparts are refused.

**Evidence added.** All of it is in subtests of registered tests:
- `internal/modules/artifacts/artifact_refusal_precedence_test.go`, run by `TestArtifactCollectionMutationContractMatrix` as "refusal precedence", through the Findings mutation facade;
- `internal/modules/tasksdecisions/request_refusal_precedence_test.go`, run by `TestTaskDirectReferenceConcurrency_Integration` as "request refusal precedence", over HTTP;
- the subtest "an add keeps an existing association" in `TestNoteAssociationResource` (`note_associations_integration_test.go`), with its own Note, so the parent test's later counts are unchanged.

In each precedence case, one change names a stranger as the owner, a member reference that does not resolve. The other adds a record that does not exist. Every refused request is checked against a snapshot of the incident's records, links, tags, change sets, mutations, revisions and publication, as in S-19. The snapshot now also takes `record_revisions_revision_id_seq`, the only sequence these writes draw from. A rolled-back write would still advance it. Record identifiers come from `gen_random_uuid()`.

**Outcomes: request precedence.**

| Owner | Request | Changes, in the order listed | Refusal named |
| --- | --- | --- | --- |
| Artifacts (Finding) | Patch | owner, then a `finding.supporting_refs` addition | `finding.owner_user_id` |
| Artifacts (Finding) | Patch | the same two, reversed | `finding.owner_user_id` |
| Artifacts (Finding) | Create | owner and a `finding.supporting_refs` addition | `finding.owner_user_id` |
| Artifacts (Finding) | Create | additions to `finding.supporting_refs` and `finding.contradictory_refs` | One of the two. The field follows map order. |
| Tasks/Decisions (Task) | Patch | owner, then a `task.linked_record_ids` addition | `task.linked_record_ids` |
| Tasks/Decisions (Task) | Patch | the same two, reversed | `task.linked_record_ids` |
| Tasks/Decisions (Task) | Create | owner and a `task.linked_record_ids` addition | `task.owner_user_id` |

Every refusal is a 400 `invalid_mutation_payload` with reason `invalid_value` over HTTP, or the matching typed error at the facade (`artifacts.ValidationError` for a member, `links.CollectionValidationError` for a collection). No refused request left an effect, and none advanced the revision sequence.

The order in which a patch lists its changes does not matter. Patch admission sorts them by field key (Artifacts `mutation_admission_patch.go:52`, Tasks/Decisions `admission_patch.go:62`), and validation walks the sorted list, so a patch names the refused field that sorts first. The plan had assumed request order, and the first probe showed otherwise. A create checks its values, and then its collections, by ranging over Go maps (Artifacts `validateArtifactReferencesTx`, `mutation_collections.go:18`; Tasks/Decisions `validateCreateReferencesTx`, `mutation_create.go:190`). So a member or direct reference beats any collection, which the Task create case shows against key order. Among several refused values, or several refused collections, the field named varies from run to run, and so does the order in which the additions of different fields are locked. This is F-047. G-33 now plans field-key order for creates too, and the cases assert only what is deterministic today: the two-collection case accepts either field.

**Outcomes: Note association ensure.** The existing link was seeded with provenance `import`, which an add never sets.

| Case | Outcome |
| --- | --- |
| Add naming a counterpart whose association exists | Success: outcome `updated`, no change set, row version unchanged. The link row is unchanged, provenance included, and no history entry is written. The Artifacts outcome set has no separate no-op value. |
| The same add after the counterpart is soft-deleted | Refused: the `actions` validation error, from the counterpart check, which runs before any link command. The association's link is unchanged. Deleting a counterpart does not tombstone its association. |
| Add naming a counterpart with no association | Success: row version 2 and a change set with one `record_link` create entry. The new link has provenance `manual`, and its owner is the actor. |

Removing a missing association is covered since S-24, and the parent test's add-source loop covers adds of absent associations. S-30's entry evidence is complete: ensure must keep the existing link unchanged and write no history entry.

**Outcomes: role and cascade evidence for F-038.** The evidence comes from reading the code, plus the passing V-DDL run below.

| Path | Role | Effect of revoking runtime `DELETE` on the two tables |
| --- | --- | --- |
| The store harness, `BeginRollbackDBT` and `PrepareIsolatedDatabaseT`, including the fixture deletes in `links/source_state_portability_integration_test.go:60,63` and `links/testsupport/portability/roundtrip.go:52` (`AdminDSN`) | The admin login `cartulary`, the cluster superuser (`pgcontract.AdminLogin`, `pgservice/owned_cluster.go`) | None. A superuser bypasses grants. |
| Migration databases (`MigrationDatabaseThroughT`), including the fixture deletes in `database_migrations/timeline_tag_repair_test.go:61,78` | `cartulary_schema_owner`, which owns the tables | None. The owner keeps its privileges. |
| The harness reset (`harnessruntime.ResetDatabase`, through `maintenancequery.Delete` with `session_replication_role = replica`) | Recovery | None. Recovery keeps `table_restore`. |
| Product runtime code | `cartulary_runtime` | None. No runtime statement deletes from the two tables, from `records` or from `incidents` (§16.1). |
| `ON DELETE CASCADE` from `records` and `incidents` | PostgreSQL runs a referential action with the privileges of the referencing table's owner | None. `TestImportSourceIndexPreservesAssociationsAndPrivileges_Integration`, in the V-DDL integration row, shows the mechanism: runtime holds only `SELECT` and `INSERT` on `import_committed_source_records` (`00019_imports.sql:134`) and is refused a direct delete there (42501), yet its `DELETE` on `import_committed_sources` cascades the child rows away. |

Three test files delete Links rows, not the four that §16.1 counted, and §§5 and 16.1 now say three. S-32's entry evidence is complete. G-31 now also asks S-32 to show the cascade on the two Links tables themselves after the revoke.

**Probe runs.** Each probe ran with the cache off, with a temporary `t.Errorf` after the last assertion of each new case, so a case that failed only at that line had passed every assertion before it. The scratchpad script that added the probe lines also removed them, and `git grep` found none afterwards. In these run IDs, the date `20261222` is a typo for 2026-12-21.
- `links-s27-probe-artifacts-20261222-1215` ran the two Artifacts rows. The ensure cases and three precedence cases reached the probe. The Artifacts patch with the collection listed first named `finding.owner_user_id` instead of the expected collection.
- `links-s27-probe2-artifacts-20261222-1222` printed that refusal in full, after which the reading of `mutation_admission_patch.go` explained it.
- `links-s27-probe-tasksdecisions-20261222-1226` showed the Task patch naming `task.linked_record_ids` in both orders, and the create naming `task.owner_user_id`.

The patch cases were then corrected to the observed outcomes, and the probe lines were removed.

**Checks.** All passed on the final test files:
- `links-s27-verify-artifacts-20261222-1230`: V-ORDER-ARTIFACTS and V-ASSOC, both executed;
- `links-s27-verify-tasksdecisions-20261222-1232`: V-ORDER-TASKS, executed;
- `links-s27-verify-ddl-20261222-1236`: the V-DDL integration row, which holds the cascade evidence;
- `make lint CHECK=backend-boundary` (`20261221T171012Z-p971243`), because the tests add SQL text;
- `make lint CHECK=go` (`20261221T171027Z-p972026`).

Not run:
- V-STORE, because no Links code or Links test changed;
- the V-DDL unit row, because no migration or manifest changed.

The new files appear in no manifest, as with the S-19 files, and `make generate` was not needed.

**Paths changed.** `internal/modules/artifacts/{artifact_refusal_precedence_test,artifact_collection_integration_test,note_associations_integration_test}.go`, `internal/modules/tasksdecisions/{request_refusal_precedence_test,reference_concurrency_integration_test}.go`, this tracker.

#### S-28 record: prepared collection admission (G-33)

**Authority.** The owner authorized S-28 on 2026-12-21 ("Start S-28"). S-29 to S-34 stay under RB-008.

**Links API.** `ReferenceCollectionCommand`, `ReferenceCollectionValidation`, `ValidateReferenceCollectionTx` and `Store.ApplyReferenceCollectionTx` are gone. In their place:
- `ReferenceCollection` holds one field's ordered actions as a request states them: the incident, the source, the field, the link type, the expected target type and the actions. The source is zero only when the same request creates the record and prepares before creating it.
- `Store.PrepareReferenceCollectionTx` checks the field's link policy and the assignment rule. It then locks the additions, and the source when one is named, in one statement in canonical UUID order. It admits each addition as a target. A named source is admitted as a record of the field's family for an assignment field, and as an available endpoint when there are additions. The result is a `*PreparedReferenceCollection` bound to that transaction.
- `PreparedReferenceCollection.ApplyTx` takes a `ReferenceCollectionWrite`, which names the source, the actor and the time. A collection prepared without a source locks and admits the write's source first, by the same rules. The actions then write in request order, and their projection effects are published.
- Three misuses are refused as internal errors, never as a collection validation error: applying twice, applying to another source than the one prepared, and applying a value that preparation did not make.

Binding the transaction into the value means that a caller cannot apply in another transaction. Naming the source at preparation keeps S-20's lock property for patches and single-shot callers: the source and its additions are locked in one canonical statement, and nothing is locked again. Only a create takes a second lock statement, for its new record, which no other transaction can see yet.

Lock statements per collection field with additions:

| Path | Before | After |
| --- | --- | --- |
| Artifacts and Tasks/Decisions patch | Two: the additions during validation, then the source and additions again when applying | One |
| Artifacts and Tasks/Decisions create | Two: the additions, then the new source and the additions again | Two, and each record is locked once |
| Entities writes and Timeline | One | One |

Each lock statement is followed by one merged-facts read, so a patch also makes one read fewer.

**Owners.**
- Artifacts and Tasks/Decisions prepare each collection during their validation pass and keep the prepared value for each field. A patch names its record as the source, and a create names none. The write pass applies the kept value, so each payload is parsed once. In Artifacts this covers every collection kind. Reference collections are prepared by Links. Tag and risk-reference payloads are parsed once into the prepared value.
- Both owners now check a create's fields in one field-key order, values and collections together, as a patch already did (F-047). Their additions are therefore locked in the same order on every run. The functions are named for what they do: `prepareArtifactReferencesTx`, `prepareArtifactPatchReferencesTx`, `prepareCreateReferencesTx` and `preparePatchReferencesTx`.
- Each owner's `LinkCapability` names `PrepareReferenceCollectionTx` in place of the two removed methods.
- The Entities assignment write and the Timeline assembly prepare with the source, then apply. The Entities conflict preview prepares the additions without a source and never applies them.
- `ApplyTagCollectionTx` still checks its actions after Artifacts has checked them. The check is stateless, and every caller of the command gets it.

**Tests.**
- The Links tests use one helper, `applyReferences` in `store_test.go`, which prepares a collection naming its source and applies it. The endpoint lock test prepares, holds at the same point as before, then applies the prepared value, as an owner does.
- `testOrderedCollectionCommands` gains the subtest "prepared collection", which runs under V-LOCK. A transaction wrapper records which records each envelope lock statement locks. The subtest shows four things:
  - A named source is locked with its addition in one statement, and applying locks nothing more.
  - A collection prepared for a create locks only its addition, and applying locks only the source.
  - A deleted new source is refused as `EndpointUnavailableError`.
  - Each misuse is an internal error and writes nothing.
- The S-27 create cases now pin field-key order. The Task create names `task.linked_record_ids`, and the two-collection Finding create names `finding.contradictory_refs`. The Finding create with an owner and a collection still names `finding.owner_user_id`, whose key sorts first.

**Selection.** Over the changed Go files, `make test-affected TARGET=check` found 186 units and 922 rows across 34 owners, about 71 minutes of estimated work. Links is imported widely, and owner-file edits pull in browser cohorts. The slice ran instead every active row of the four changed packages that have rows (`timelineassembly` has none), plus the cross-owner rows that §16.3 names.

**Checks.** All passed on the final code. The cache was in normal mode, and every row executed:
- `links-s28-verify-links-20261221-1733`: all 11 rows of `./internal/modules/links`, including V-STORE, V-LOCK and V-MERGED;
- `links-s28-verify-artifacts-20261221-1733`: all 18 rows of `./internal/modules/artifacts`, including V-ORDER-ARTIFACTS and V-ASSOC;
- `links-s28-verify-tasksdecisions-20261221-1733`: all 13 rows of `./internal/modules/tasksdecisions`, including V-ORDER-TASKS and the composition row;
- `links-s28-verify-entities-20261221-1733`: the four rows of `./internal/modules/entities/hostidentity`, V-ORDER-ENTITIES and V-ENTITY;
- `links-s28-verify-timeline-20261221-1733`: the Timeline store row and V-ORDER-TIMELINE;
- `links-s28-verify-workbook-20261221-1733`: V-CONFLICT, which runs the Entities conflict preview, and V-PASTE;
- `make lint CHECK=backend-boundary` (`20261221T173528Z-p1000478`) and `make lint CHECK=go` (`20261221T173628Z-p1012773`).

No `check`, `ci` or release run was needed. No generated file, manifest or catalog row changed.

**Mutation proof.** The cache was off. A scratchpad script recorded each file's digest, applied the mutations, and restored the files afterwards, checking that each digest matched. `git grep` finds no mutation marker.

| Mutation | Run | Failed cases |
| --- | --- | --- |
| M1. `ApplyTx` locks and admits the source again after preparation admitted it | `links-s28-mut-links-20261221-1737` | "a named source is locked with the additions, once": a second statement locked the source |
| M2. A Task/Decision create checks values before collections | `links-s28-mut-tasksdecisions-20261221-1737` | The Task create case, which named `task.owner_user_id` |
| M3. An Artifact create checks its fields in reverse key order | `links-s28-mut-artifacts-20261221-1737` | Both Finding create cases |

No other case failed under any of the mutations.

**Compatibility.** No wire shape, stored data or authored contract changed. There is one deliberate change, the one F-047 and G-33 plan: a create refused in more than one field names the field whose key sorts first. A Task create refused in `task.owner_user_id` and `task.linked_record_ids` now names `task.linked_record_ids`.

**Paths changed.**
- Links: `internal/modules/links/{collection_actions,collection_mutations}.go` and `internal/modules/links/{collection_lock,collection_order,endpoint_lock,merged_endpoint,party_assignment_facts,projection_refresh,store}_test.go`.
- Artifacts: `internal/modules/artifacts/{mutation_collections,mutation_create,mutation_patch,mutation_shared}.go` and `artifact_refusal_precedence_test.go`.
- Tasks/Decisions: `internal/modules/tasksdecisions/{mutation_capabilities,mutation_collections,mutation_create,mutation_patch}.go` and `request_refusal_precedence_test.go`.
- Entities: `internal/modules/entities/hostidentity/party_assignments.go`.
- Timeline assembly: `internal/app/timelineassembly/relationship_adapters.go`.
- This tracker.

#### S-29 record: decode each retained value once (G-34)

**Authority.** The owner authorized S-29 on 2026-12-21 ("Start S-29"). S-30 to S-34 stay under RB-008.

**Codec.**
- `DecodeRecordLinkMutation` and `DecodeRecordTagMutation` decode each side of a retained entry once. They return the typed entry, `RecordLinkMutation` or `RecordTagMutation`, which holds the operation, the after value and, except for a create, the before value. They admit what `ValidateHistoryMutation` admitted. One comparison of the link's target with its after value is gone, since both sides must hold the same link. `ValidateHistoryMutation` is now that decode with the result discarded.
- A value decoder now reads each member in its canonical text into the typed value, then calls the value's new `Validate`. `Validate` holds the rules beyond member types:
  - non-nil identifiers, and two different link endpoints;
  - a known link type and provenance;
  - a trimmed, non-empty field key, and a confidence from 0 to 100;
  - the manual and auto-match rules;
  - a four-digit year, so that each time has a canonical text;
  - the deletion pair, and the deletion time.
- `Validate` admits exactly the values whose map the decoder admits, so a stored row is checked without a map. The private identity parsers and their structs are gone, and so is the second read of each tag name.
- `Equal` compares the typed members, each time as an instant. It no longer builds and compares two maps.

**Provider.**
- `parseTarget` decodes each target once. A prepared target holds a `linkTarget` or a `tagTarget`. That holds the typed entry and, after `prepareTx`, the stored row as `rowstore` returned it.
- Gone from the shared struct: the kind-only fields `id`, `tagRecordID`, the two tag names and `expectedLink`, and the map-typed `current`.
- Gone from the package: `historyMaps`, `loadLinkHistoryTx`, `loadTagHistoryTx`, `preparedIDs`, `validateRetainedTarget`, `requireCompleteCurrentLink` and `requireCompleteCurrentTag`.
- `prepareTx` checks each stored row with `Validate` and compares it with the entry's after value with `Equal`.
- The write functions take the typed targets. A create is reversed by tombstoning the stored row, and a patch or delete by restoring the entry's before value. The inverse result turns the stored rows into maps once, where the contract needs them.
- The provider calls a decoder once per target and calls `Map` only to build its results. `provider.go` went from 492 lines to 427.

**Deleted branches.** Each deleted branch had an earlier check that refuses the same input with the same error or one that takes precedence.

| Deleted branch | Earlier check | Case |
| --- | --- | --- |
| `parseTarget`: a link whose ID is not the target, refused as not found | The entry decode requires the target to name the link on both sides; not reversible | New subtest, below, second link target |
| `parseTarget`: a tag whose record and tag do not form the target | The entry decode requires the target to name the record the operation addresses | Existing wrong-record target in the tag inverse subtest (V-STORE); V-CODEC operation matrix |
| `parseTarget`: the second decode of the after value | The entry decode | V-CODEC operation matrix |
| `requireCompleteCurrentLink`: a missing after value | The entry decode requires an after value for every operation | V-CODEC "link missing side" |
| `requireCompleteCurrentTag`: the second decode of the after value | The entry decode | V-CODEC |
| `writeRecordLinksTx`, `writeRecordTagsTx`: the decode of the stored row | `prepareTx` refuses a stored row that `Validate` refuses, before any write | New subtest, corrupted rows |
| `writeRecordLinksTx`, `writeRecordTagsTx`: the decode of the before value | The entry decode | V-CODEC |
| `writeRecordLinksTx`: a before value of another incident or link, refused as not found | `parseTarget` refuses an entry of another incident as not found; the decode requires one link on both sides | New subtest, third link target |
| `writeRecordTagsTx`: a before value of another tag | The decode requires one tag on both sides | V-CODEC |

**Merge recheck.** `record_links` constrains the confidence range, distinct endpoints, link type and provenance. It does not constrain the manual and auto-match rules, the field key text or the deletion pair. So a stored link can fail the recheck, and the recheck stays as `link.Validate()` on the typed row. The existing subtests "reject manual references_record 37" and the three auto-match cases in `TestMergeDeduplicatesOnlyFullFieldAwareTupleCharacterization` (V-STORE) seed such rows. They require the merge to refuse with no history entry. `RepointTagsTx` makes no such check: the history appender validates every entry it stores, so an invalid stored tag stops the merge there.

**Precedence.** Unchanged: not reversible, then not found, then stale. Every target is refused at the same point and with the same error as before.

**Tests.**
- V-CODEC:
  - Each case of the operation matrix is also decoded. The decode must refuse exactly the entries that validation refuses, and an admitted entry's typed sides must be its own.
  - Both strict negative matrices gain "typed values meet the decoder's rules": 17 link and 10 tag values, each checked with `Validate` and by decoding its map.
  - `TestRecordMutationValuesEmitCanonicalFreshMaps` gains "equality agrees with the canonical form": one changed member makes values unequal, and the same instant in another zone does not.
- V-STORE: `TestFieldAwareLinkIdentityAndMergeCharacterization` gains "retained refusals keep their precedence". It describes a link create, the same entry with another link's target, the same entry for another incident, and a tag create and its other-incident copy. It then makes both stored rows values the table admits but history cannot hold: a manual link with a confidence, and a tag updated before it was created. Each target is then not reversible rather than stale. After the rows are restored, the targets are admitted again.

**Selection.** The changed packages are private to Links, so the slice ran every active Go row of `module.links` except the explicit-only ones. It also ran the 14 non-explicit `module.revisions` rows whose tests write or roll back Links history entries, found by searching the Revisions tests for the two target kinds and the Links contribution. Last, it ran V-ENTITY.

**Checks.** All passed, with the cache in normal mode:
- `links-s29-verify-links-20261221-1849`: 16 rows. 15 executed. The vocabulary row replayed an exact cache record, because nothing it reads changed.
- `links-s29-verify-revisions-20261221-1849`: 14 rows executed, including V-ROLLBACK.
- `links-s29-verify-entities-20261221-1849`: V-ENTITY executed.
- `make lint CHECK=backend-boundary` (`20261221T185052Z-p1065852`) and `make lint CHECK=go` (`20261221T185151Z-p1077975`).

No `check`, `ci` or release run was needed, and no generated file, manifest or catalog row changed. `revision_provider_contribution.go`, which the plan listed, needed no change: its validator calls `ValidateHistoryMutation`, which is now the decode.

**Mutation proof.** The cache was off. A scratchpad script recorded each file's digest, applied the mutations and then restored the files, checking that each digest matched. `git grep` finds no mutation marker.

| Mutation | Run | Failed cases |
| --- | --- | --- |
| M1. The provider compares a stored link that history cannot hold instead of refusing it | `links-s29-mut-store-20261221-1852` | "retained refusals keep their precedence": the link was stale instead of not reversible |
| M2. The same for a stored tag, applied alone | `links-s29-mut-tag-20261221-1853` | The same subtest: the tag was stale instead of not reversible |
| M3. The merge moves a stored link without the recheck | `links-s29-mut-store-20261221-1852` | The four "reject" merge subtests |
| M4. `Validate` admits a padded field key | `links-s29-mut-codec-20261221-1852` | "typed values meet the decoder's rules", padded field key |
| M5. Link equality ignores the deleting user | `links-s29-mut-codec-20261221-1852` | "equality agrees with the canonical form", deleting user |

M1, M3, M4 and M5 ran together. No other case failed. M1 stops the precedence subtest at the link check, so M2 ran alone.

**Compatibility.** No wire shape, stored value, history entry, describe result or refusal changed. The new names are in a private package.

**Paths changed.**
- Codec: `internal/modules/links/internal/valuecodec/{valuecodec,valuecodec_test}.go`.
- Provider: `internal/modules/links/internal/revisionprovider/provider.go`.
- Merge: `internal/modules/links/internal/mergeeffects/merge_effects.go`.
- Test: `internal/modules/links/store_test.go`.
- This tracker.

#### S-30 record: one ensure path, with the association reads in `rowstore` (G-35)

**Authority.** The owner authorized S-30 on 2026-12-21 ("Start S-30"). S-31 to S-34 stay under RB-008.

**Ensure.**
- `EnsureAssociationTx` checks its command, then locks and reads the null-field link once. It does this through `rowstore.GetActiveLinkTx`, the statement the upsert locks the link with.
- A link it finds is returned unchanged, with no history entry, whatever its provenance and confidence.
- A missing link is admitted as the upsert admits it, then inserted through the insert step the upsert and the supersede command share.
- Before, ensure read the link without a lock. On a miss it called `UpsertLinkCommandTx`, which admitted the endpoints and read the link again, with the lock. That second read could not find a link the first had missed, because the caller holds both endpoint locks.
- `record_link_commands.go` now holds the steps the commands share:
  - `validateUpsertLinkCommand`, the command check, which reads nothing;
  - `lockRelationshipLinkTx`, the locked lookup;
  - `freshRelationshipLink`, the link a command creates;
  - `insertLinkTx`, which stores a fresh link with its create entry and publishes its projection effects.
- `UpsertLinkCommandTx` and `InsertSupersedesCommandTx` use these steps, and their behaviour is unchanged.

**Association reads.**
- `rowstore` gains `Association`, `AssociationWindow`, `ListAssociationsTx` and `LoadAssociationTx`. Both reads return the five columns that `associationColumns` names, through one scanner that also parses the link type.
- The list keeps one `UNION ALL` branch per direction, with the same predicates, keyset bound, order and limit. Each branch now names its columns instead of selecting `*`.
- The counterpart is now worked out in Go from the two endpoints, not in SQL.
- `association_lookup.go` keeps the public types, the window check and the sentinel, and holds no SQL.
- In the Links root, three statements on the two tables remain, in `store.go`, `projection_dependencies.go` and `record_reference_window.go`. S-31 moves them.

**Lock order.** On the existing-link path, ensure now holds the link's row lock until commit. It takes that lock only while its transaction holds both endpoint envelopes `FOR UPDATE`. The Note association mutation, the only caller, locks them in key order before any action.

Merge repointing locks its records' envelopes, the survivor's and the loser's among them, `FOR UPDATE SKIP LOCKED` before it locks any link. If one is held, the merge fails at once instead of waiting. It locks a survivor link only after locking that link's endpoints `FOR NO KEY UPDATE`.

So either transaction locks a link only while it holds an envelope lock on one of that link's endpoints, and the two transactions' envelope locks conflict. The new lock adds no wait cycle.

**Behaviour.** One change, inside Links: ensure now checks its command before reading, so a malformed command is refused even when the link exists. Before, the lookup came first, and such a command could return the existing link. The only caller always sends a well-formed command, so no response changes.

Three error wrappers are gone: "look up association", "insert link" and "insert supersedes link". The `rowstore` operation names remain. The Timeline and Tasks/Decisions supersede commands still recognize the unique violation, because they test for it with `errors.As`.

**Tests.**
- V-STORE: `TestFieldAwareLinkIdentityAndMergeCharacterization` gains the subtest "ensure looks a link up once". A transaction wrapper records each statement sent on `record_links`. The subtest checks the following:
  - Ensuring a missing link sends one locked lookup and one insert.
  - Ensuring it again sends only that lookup and returns the link with no entry. The upsert sends the same single statement for an existing link.
  - Ensuring a manual observation over an auto-matched one leaves the row `auto_match`, with confidence 100.
  - A command without an owner is refused before any statement.
- V-MERGED: `TestFreshLinkAdditionRefusesMergedEntities` also ensures links to and from the merged Host, the merged Identity and the soft-deleted Host. Each must fail with the same unavailable endpoint as the upsert. Ensuring a link from each survivor succeeds.
- The S-27 Artifacts subtest "an add keeps an existing association" passes unchanged.

**Selection.** The slice ran the rows of every caller of a changed function:
- Links: the 16 non-browser rows, and V-NOTES in the browser.
- Artifacts: V-ASSOC, the merged-entity Note row, linked Note atomicity and Note association admission.
- Workbook: V-REF, the Note association public contract, the two Note unit rows, and V-ANCHOR.
- Entities: V-ENTITY.
- Timeline: V-ORDER-TIMELINE and the two supersede rows.
- Tasks/Decisions: the decision supersession row.
- Assessments: V-SUPPORT.

**Checks.** All passed, with the cache in normal mode:
- `links-s30-verify-links-20261221-1903`: 16 rows. 11 ran. The five rows in `valuecodec`, `sourcestate`, `vocabulary` and `mutationvalue`, which S-30 does not touch, replayed exact cache records.
- In the seven other runs, every unit ran:
  - `links-s30-verify-artifacts-20261221-1903`: 4 rows;
  - `links-s30-verify-workbook-20261221-1903`: 6 rows;
  - `links-s30-verify-entities-20261221-1903`: 1 row;
  - `links-s30-verify-timeline-20261221-1903`: 3 rows;
  - `links-s30-verify-tasks-20261221-1903`: 1 row;
  - `links-s30-verify-assessments-20261221-1903`: 1 row;
  - `links-s30-verify-notes-20261221-1903`: 1 row.
- `make lint CHECK=backend-boundary` (`20261221T190713Z-p1123793`) and `make lint CHECK=go` (`20261221T190809Z-p1135881`).

No `check`, `ci` or release run was needed: the selection covers every caller, and no generated file, manifest or catalog row changed.

**Mutation proof.** The cache was off. A scratchpad script recorded the file's digest, applied one set, ran its rows and restored the file, checking that the digest matched, before the next set. `git grep` finds no mutation marker.

| Mutation | Run | Failed cases |
| --- | --- | --- |
| M1. A missing link goes to the upsert, which looks it up again | `links-s30-mut-a-links-20261221-1908` | "ensure looks a link up once": the missing link took three statements. V-ASSOC, in `links-s30-mut-a-assoc-20261221-1908`, passed, since the behaviour does not change. |
| M2. Ensure inserts a missing link without admitting its endpoints | `links-s30-mut-bd-links-20261221-1908` | V-MERGED: the link to the merged Host was created |
| M3. Ensure is the upsert, so it rewrites an existing link's provenance | `links-s30-mut-c-links-20261221-1908`, `links-s30-mut-c-assoc-20261221-1908` | "ensure looks a link up once": the auto-matched observation was patched. V-ASSOC: "an add keeps an existing association". |
| M4. Ensure reads before it checks the command | `links-s30-mut-bd-links-20261221-1908` | "ensure looks a link up once": a command without an owner sent the lookup |

M2 and M4 ran together, and they fail in different tests. No other case failed.

**Compatibility.** No wire shape, stored value, history entry or response changed. As planned, the existing-link path holds the link's row lock until commit. The new `rowstore` names are in a private package.

**Paths changed.**
- Links: `internal/modules/links/{association_lookup,record_link_commands}.go` and `internal/modules/links/internal/rowstore/links.go`.
- Tests: `internal/modules/links/{store_test,merged_endpoint_test}.go`.
- This tracker.

#### S-31 record: root statements in `rowstore`, one rule per table, and the redundant rule removed (G-36, G-37)

**Authority.** The owner authorized S-31 on 2026-12-21 ("Start S-31"). S-32 to S-34 stay under RB-008, and S-32 also needs RB-009.

**Statements.** The root's last three statements on the two tables moved into the new `internal/rowstore/link_reads.go`. Each moved byte for byte, so its text and plan are unchanged.
- The incoming-supersedes lock read is now `LockActiveIncomingSupersedesTx`, which `HasActiveIncomingSupersedesLinkForUpdateTx` calls.
- The projection-dependents read is now `ListLinkedRecordIDsTx`, which `Coordinator.ProjectionDependentsTx` calls.
- The record-reference window is now `ListReferenceWindowTx`, over `ReferenceWindow` and `Reference`.
  - The root keeps the membership, which it passes in the window as `LinkTypes`.
  - The root also keeps the window check, and it maps each reference to a `RecordReferenceFact`.
  - `record_reference_window.go` is gone. Its read is now `listRecordReferenceWindowTx` in `record_references.go`.
- The S-30 association reads moved unchanged from `rowstore/links.go` to `link_reads.go`, so that `links.go` holds only full-row statements.

A script compared each moved statement, and the association block, with the files before the edit, and found them identical. The root package now holds no statement on, and no mention of, either table.

**Plan test.** `ReferenceWindowStatement` returns the statement and arguments that `ListReferenceWindowTx` runs. The plan test now runs and explains the window through `rowstore`, with the membership from `RecordReferenceLinkTypesForTest`. That is the only export left in `export_test.go`; its three window exports are gone.

**Policy.**
- `links-source-tables` no longer admits `internal/modules/links/*.go`.
- Two new rules scan `internal/modules/links/**`, `links-record-links-owner-access` and `links-record-tags-owner-access`:

| Table | Reads in | Writes in | Locks in |
| --- | --- | --- | --- |
| `record_links` | `facts`, `rowstore`, `sourcestate` | `rowstore`, `sourcestate` | `rowstore` |
| `record_tags` | `rowstore`, `sourcestate` | `rowstore`, `sourcestate` | `rowstore` |

- `link-revision-provider-import` is deleted (G-37). Go's `internal/` rule admits the same importers.
- The checker could express both rules, so it is unchanged.
- The `rowstore` package comment states the rules.

**Changes from the plan.**
- `links-retained-field-facts-read-only` is deleted too. It scanned `facts` for `record_links` and allowed only reads, which the new `record_links` rule also states. Keeping it would state one property twice. The §16.1 survey line that names it records the plan.
- The plan gave each table the same three readers. `facts` reads `record_tags` only through `active_record_tags_v1`, so the `record_tags` rule grants `facts` no read.
- The policy test named the two old rules by ID, and it required that a root file may write `record_links`. That is the property S-31 removes, so the test changed with the policy.

**Policy test.** "backend policy: retained Links field facts are an exact read-only capability" is now "backend policy: Links table statements stay in their owning packages". The operation runs the whole file, so the new title needs no catalog change. For each table, and for both a renamed and a split file, the test requires:
- in `rowstore`, a read, three writes and a lock are admitted;
- in `sourcestate`, the read and the writes are admitted, and the lock is refused;
- in `facts`, a `record_links` read is admitted, and a `record_tags` read, every write and the lock are refused;
- `links-source-tables` refuses a read in the root, under `facts` or `rowstore`, in another Links package and in another module;
- in the root, the table rule also refuses each kind of statement.

**Probe.** Three temporary files, each holding one stray statement, made V-BOUND fail with exactly these four violations (run root `20261221T192910Z-p1183996`). Then they were deleted.

| Probe | Violations |
| --- | --- |
| A root write of `record_links` | `source_table_access`, `sql_table_write_access` |
| A `record_tags` lock in `sourcestate` | `sql_table_lock_access` |
| A `record_tags` read in `facts` | `sql_table_read_access` |

**Selection.** The rows of every caller of a moved statement:
- Links: the 16 non-browser rows, which include V-PLAN, V-CANCEL, V-STORE, V-ROUTE and V-LOCK;
- Workbook: V-REF;
- Revisions: V-RESTORE;
- Entities: V-ENTITY, since the merge assembly reads projection dependents;
- Timeline: V-ORDER-TIMELINE and the two supersede rows;
- Artifacts: V-ASSOC, for the association reads that moved file;
- Harness: V-CHECKER.

**Checks.** All passed, with the cache in normal mode:
- `links-s31-verify-links-20261221-1930`: 16 rows. 11 ran. The five rows in `valuecodec`, `sourcestate`, `vocabulary` and `mutationvalue`, which S-31 does not touch, replayed exact cache records.
- In the six other runs, every unit ran:
  - `links-s31-verify-workbook-20261221-1930`: 2 rows;
  - `links-s31-verify-revisions-20261221-1930`: 1 row;
  - `links-s31-verify-entities-20261221-1930`: 1 row;
  - `links-s31-verify-timeline-20261221-1930`: 3 rows;
  - `links-s31-verify-artifacts-20261221-1930`: 1 row;
  - `links-s31-verify-checker-20261221-1930`: 1 row.
- `make lint CHECK=backend-boundary` (`20261221T192758Z-p1171491`), `make lint CHECK=go` (`20261221T193323Z-p1215474`) and, for the changed `.mjs` test, `make lint CHECK=scripts` (`20261221T193345Z-p1233573`).

No `check`, `ci` or release run was needed. No generated file, schema or catalog row changed, and the policy file is authored input.

**Mutation proof.** The cache was off. A scratchpad script recorded the policy file's digest, applied one mutation, ran V-CHECKER and restored the file, checking that the digest matched, before the next mutation. The restored file is byte-identical to the S-31 policy.

| Mutation | Run | Failed cases |
| --- | --- | --- |
| M1. `links-source-tables` admits the root again | `links-s31-mut-M1-checker-20261221-1934` | The new policy test: a root read of `record_links` was admitted |
| M2. The `record_tags` rule admits a lock in `sourcestate` | `links-s31-mut-M2-checker-20261221-1934` | The new policy test: a `sourcestate` lock of `record_tags` was admitted |

Each run had one failing test. The real tree holds no root statement, so only the policy test can catch a reversal like M1.

**Compatibility.** No wire shape, stored value, statement text, plan or error text changed. The change is internal to Links, its boundary policy and the policy test.

**Paths changed.**
- Links: `internal/modules/links/{store,projection_dependencies,record_references}.go`, and `internal/modules/links/internal/rowstore/links.go` and the new `link_reads.go`. `internal/modules/links/record_reference_window.go` is deleted.
- Tests: `internal/modules/links/{export_test,record_reference_plan_test}.go` and `tools/harness/static-analysis/tests/test-backend-boundary-policy.mjs`.
- Policy: `tools/backend_module_boundaries.json`.
- This tracker.

#### S-32 record: the runtime grant narrowed (G-31)

**Authority.** The owner authorized S-32 on 2026-12-21 ("Start S-32"). Asked by number, the owner then granted RB-009 for migration 00059 ("Authorize 00059"). S-33 and S-34 stay under RB-008.

**Entry check.** 00059 was the next free number. `db/migrations` ended at 00058, and no worktree or branch held a 00059. A fresh `git grep` found no statement outside tests that deletes from either table, apart from the two generated harness-reset statements, which run as Recovery (S-27).

**Migration.** `db/migrations/00059_links_runtime_delete_grants.sql` revokes `DELETE` on `record_links` and `record_tags` from `cartulary_runtime`, and its Down grants it back in reverse order. It follows 00034, which narrowed nine Reference Data tables the same way. Recovery keeps `table_restore`, and no row changes.

**Generation.**
- `tools/database-migrations/generate-catalog-projections.mjs` adds both tables to `runtimeReadInsertUpdateTables`.
- `tools/database-migrations/owner-allocation.mjs` allocates version 59 to `links`. The plan missed this authored list. The first `make generate` stopped with "The authored migration owner allocation requires exactly 58 migrations; found 59".
- `make generate` then rewrote two outputs, and nothing else:
  - `tools/migration_history_manifest.json` gained the 00059 entry and its digest;
  - `tools/schema_object_ownership_manifest.json` changed both tables' `runtime_access_class` from `table_read_write` to `table_read_insert_update`.
- Core 04 REQ-04-153 defines the class but assigns it no table, so the specification needs no change.

**Down proof, a change from the plan.** The plan expected a one-off proof, because it said registered tests run no Down above 29. That was out of date.
- Since `ffcc13d71` (2026-12-19), the forward pass of `TestCatalogRollbackAndForwardTraversal_Integration` applies and rolls back 57 and 58. It compares `semanticCatalogState` before and after, and that state includes each table's ACL.
- S-32 adds 59 to that list, so the Down proof is permanent. The test is in row `module.database_migrations.integration.production_preflight_state_matrix`.
- A mutation run dropped the `record_links` grant from the Down, with the cache off. Only that test failed, with "migration 59 left catalog residue" (`links-s32-mut-down-ddl-20261221-1946`). The migration was then restored, and its digest matched.

**Probe.** A temporary subtest inside the same registered test seeded one link and one tag at 00058. It ended in a marked failure, so its output was kept (`links-s32-probe-ddl-20261221-1945`).

| Step | Result |
| --- | --- |
| Privileges at 00058 | Runtime holds `SELECT`, `INSERT`, `UPDATE` and `DELETE` on both tables. Recovery holds those and `TRUNCATE`. |
| Privileges at 00059 | Runtime loses only `DELETE`, on both tables. Recovery is unchanged. |
| A runtime `DELETE` on each table | Refused with 42501. Both rows remain. |
| A runtime `DELETE` of the link's source record | Succeeds. The link and the tag are gone. |
| A runtime tag insert, then a runtime `DELETE` of the incident | Both succeed. The tag and the remaining record are gone. |
| Privileges after the Down | Equal to those at 00058 |

The probe file was deleted. `migrations_test.go` was restored from a scratchpad copy and compared byte for byte.

**Selection.**
- V-DDL, plus the preflight row, which now holds the round trip of 59;
- V-ACL;
- Links: the 16 non-browser rows, which include V-STORE, V-ROUTE and V-BUNDLE;
- Revisions: V-ROLLBACK and V-RESTORE;
- Entities: V-ENTITY.

**Checks.** All passed, with the cache in normal mode:
- `make generate` (`20261221T194139Z-p1267484`);
- `make source-check` with `CHECK=schema` (`20261221T194208Z-p1270375`), `CHECK=generated` (`20261221T194221Z-p1271095`) and `CHECK=migration-input` (`20261221T194805Z-p1281797`);
- `links-s32-verify-ddl-20261221-1947`: 3 rows, and all 4 units ran;
- `links-s32-verify-acl-20261221-1947`: 1 row, and all 3 units ran;
- `links-s32-verify-links-20261221-1947`: 16 rows. 11 ran. The five rows in `valuecodec`, `sourcestate`, `vocabulary` and `mutationvalue`, which read no schema, replayed exact cache records;
- `links-s32-verify-revisions-20261221-1947`: 2 rows, and all 3 units ran;
- `links-s32-verify-entities-20261221-1947`: 1 row, and all 3 units ran;
- `make lint CHECK=go` (`20261221T194806Z-p1282059`) for the changed test, and `make lint CHECK=scripts` (`20261221T194818Z-p1285119`) for the two `.mjs` files.

No `check`, `ci` or release run was needed. No runtime statement depends on the grant, and the rows above cover the migration, the manifest classes, the privileges and every Links caller of the tables.

**Compatibility.** A deployment applies 00059 like any other migration. No wire shape, stored value or Recovery privilege changes, and backups still restore as Recovery. The runtime role can no longer delete a link or tag row directly. A record or incident delete still removes them through the cascade.

**Paths changed.**
- Migration: `db/migrations/00059_links_runtime_delete_grants.sql`.
- Authored generator inputs: `tools/database-migrations/{generate-catalog-projections,owner-allocation}.mjs`.
- Generated: `tools/{migration_history_manifest,schema_object_ownership_manifest}.json`.
- Tests: `internal/modules/database_migrations/migrations_test.go`.
- This tracker.

#### S-33 record: residue (G-38)

**Authority.** The owner authorized S-33 on 2026-12-21 ("Start S-33"). S-34 stays under RB-008.

**F-046, two duplicates.**
- **Supersedes endpoints.** `lockActiveLinkEndpointsTx` now locks both endpoints, requires each to be an active record of the incident, and returns their envelopes.
  - `validateActiveLinkEndpointsTx`, which merge repointing and fresh additions use, discards the envelopes.
  - `validateSupersedesEndpointsTx` takes them and applies only its record-type rule. It no longer loads and checks the envelopes itself.
  - A supersedes link joins two timeline events or two decisions, never a Host or Identity, so it needs no merged read.
  - The order of refusals is unchanged: source, then destination, then record type. A database failure is now wrapped as "validate link endpoints" instead of "validate supersedes endpoints".
- **Provenance and confidence.** The plan named the codec's `equalIntPointers`, but S-29 had already replaced it with a generic `equalPointers`, which is private to the codec.
  - So `intPointersEqual` gave way to `RecordLinkMutationValue.HasProvenanceAndConfidence`, a typed method on the codec's link value.
  - `UpsertLinkCommandTx` uses it to find an unchanged link, and the codec's own link equality reuses it, so the comparison has one definition.

**A test-only export removed.** A `deadcode` run found one unreachable Links function: `rowstore.ReferenceWindowStatement`. S-31 had added it only so that the plan test could read the window statement.
- The plan test now runs `rowstore.ListReferenceWindowTx` through a recording transaction. It explains the one statement and arguments that the read sends, so the plan is still the production statement's, and no production code exists for the test.
- The recorder is the S-30 `linkStatementRecorder`, which now also keeps each statement's arguments.

**Residue sweep.**

| Check | Method | Result |
| --- | --- | --- |
| Unused code | `deadcode`, the S-25 build, over the S-25 scopes: `./cmd/...`, `./cmd/... ./tools/...`, and test mode over those, Links and the packages that call it. The test scope adds Artifacts, Tasks/Decisions and Timeline, whose Links calls session G changed. | `ReferenceWindowStatement` before the fix, which is removed. After the fix, nothing in Links. The S-25 lists hold nothing else in Links. |
| Removed identifiers | `git grep --untracked` outside `docs/` for every type, function, error text, rule ID and file name that S-28 to S-33 removed | None remain. One Tasks/Decisions test message reads "insert supersedes link", for its own call. |
| Legacy markers | `git grep` in Links for legacy, deprecated, TODO, FIXME, compatibility and similar words | Only the codec tests that refuse legacy value shapes. They pin the strict decoder, so they stay. |
| Doc comments | The comments in the 39 Go files session G changed, against the removed concepts | They match the code. |
| A second validate-then-apply pair | `ValidateTagCollection` and `ApplyTagCollectionTx` | Not the F-041 pattern. The validation reads no state, so `ApplyTagCollectionTx` repeating it as its own guard locks and reads nothing twice. It stays. |
| §2 inventory | Every Links Go file against the §2 rows, by path | 62 rows and 62 files: 34 production, 24 test and 4 test-support files. None missing or uninventoried, and still 32 top-level test functions. The rows for the seven files S-33 changed are refreshed. |
| §4 and §8 | Every `.go` path and test name in both sections | They resolve. §8 names `TestTypedLinksAndTags_Unit` only as the name before S-25. §5 still cited it as current, and is corrected. |
| Routing | `tools/test_families` and the catalog | No session G slice changed routing, so V-CATALOG was not needed. |

**Selection.** The S-30 rows, without the browser row, cover every caller of upsert, ensure, supersede and the endpoint check. V-ROLLBACK is added for merge repointing.
- Links: the 16 non-browser rows, including V-STORE, V-PLAN, V-CODEC and V-MERGED;
- Artifacts: 4 Note association rows;
- Workbook: 6 rows;
- Entities: V-ENTITY;
- Timeline: V-ORDER-TIMELINE and the two supersede rows;
- Tasks/Decisions: the decision supersession row;
- Assessments: the create and replay row;
- Revisions: V-ROLLBACK.

**Checks.** All passed, with the cache in normal mode:
- `links-s33-verify-links-20261221-2018`: 16 rows. 9 of 10 units ran, and the `vocabulary` unit, which S-33 does not touch, replayed an exact cache record;
- in the seven other runs, every unit ran:
  - `links-s33-verify-artifacts-20261221-2018`: 4 rows;
  - `links-s33-verify-workbook-20261221-2018`: 6 rows;
  - `links-s33-verify-entities-20261221-2018`: 1 row;
  - `links-s33-verify-timeline-20261221-2018`: 3 rows;
  - `links-s33-verify-tasks-20261221-2018`: 1 row;
  - `links-s33-verify-assessments-20261221-2018`: 1 row;
  - `links-s33-verify-revisions-20261221-2018`: 1 row;
- `make source-check CHECK=generated` (`20261221T202105Z-p1308568`);
- `make lint CHECK=backend-boundary` (`20261221T202122Z-p1311404`) and `make lint CHECK=go` (`20261221T202218Z-p1322987`).

No `check`, `ci` or release run was needed. The rows above cover every caller of the changed functions.

**Mutation proof.** The cache was off. A scratchpad script recorded each file's digest, applied one mutation, ran the rows and restored the file before the next one. Both files match their digests.

| Mutation | Run | Failed cases |
| --- | --- | --- |
| M1. `HasProvenanceAndConfidence` compares confidence pointers, not values | `links-s33-mut-M1-links-20261221-2023` | The new codec check. Also the codec's decoded `Equal` case and ten merge deduplication cases with a confidence, because link equality reuses the method. |
| M2. The supersedes check drops its record-type rule | `links-s33-mut-M2-links-20261221-2023`; Timeline `links-s33-mut-M2-timeline-20261221-2023` | In Links, only the mixed-type case of `TestRecordLinkOwnerValidation`. The Timeline row passed, because Timeline checks the record type before it calls Links. |

**Compatibility.** No wire shape, stored value or error code changed. Only the wrapping text of a database failure on supersedes endpoints changed.

**Paths changed.**
- Links: `internal/modules/links/{store,record_link_commands}.go`, `internal/modules/links/internal/valuecodec/valuecodec.go` and `internal/modules/links/internal/rowstore/link_reads.go`.
- Tests: `internal/modules/links/{store_test,record_reference_plan_test}.go` and `internal/modules/links/internal/valuecodec/valuecodec_test.go`.
- This tracker.

#### S-34 record: validation, consolidation and handoff

**Authority.** The owner authorized S-34 on 2026-12-21 ("Start S-34"). RB-008 closed with it.

**Consolidation.** The tracker leads with current state again:

- §1 states that session G is complete and not committed. It describes `rowstore` as the home of every statement on the two tables outside `facts` and `sourcestate`. The open items drop session G and F-038.
- §5 keeps the standing findings. The eight findings session G resolved moved to §5A unchanged: F-038 and F-041 to F-047. Each names its resolving slice.
- §11 keeps SP-1 and the restart procedure. RB-008 and RB-009 moved to §11A, both closed.
- T-041 to T-048 moved to §9, and the session G planning log to §10. T-048 is `DONE`.
- §16 moved into the History part after §15, with its number unchanged. Its plan text is kept. Outcome notes now follow the two places where the result differs from the plan: the S-32 migration risk in §16.3, and the compatibility summary in §16.4.
- The History heading now covers sessions A to G, and §10's date note covers sessions D to G. §12's AC-26 is PASS.

A scratchpad script made the move. It compared the source and the result before writing:

- each finding, work item, blocker and criterion row appears exactly once, and every gap and slice row keeps its count;
- every run ID present before is still present;
- every source line survives, apart from the edits this record lists.

**§16.5 criteria.**

| Criterion | Evidence | Result |
| --- | --- | --- |
| 1. G-32 to G-38 resolved; G-31 resolved if RB-009 was granted; G-23 recorded | G-32 S-27, G-33 S-28, G-34 S-29, G-35 S-30, G-36 and G-37 S-31, G-38 S-33. RB-009 was granted, and G-31 is resolved by S-32. G-23 is SP-1, which awaits approval. | PASS |
| 2. No wire shape, stored data or authored contract change; generated outputs change only through `make generate` after S-32's authored edits; routing changes only where a record names them | No changed path under `contracts/`, `packages/`, `apps/`, `web/` or `internal/gen/`. The one SQL file is migration 00059, which changes grants and no row. Outside `internal/` and this tracker, the changes are the boundary policy and its test (S-31), and the migration, the two authored generator inputs and the two generated manifests (S-32). The manifests changed only in `make generate` run `20261221T194139Z-p1267484`, and `make source-check CHECK=generated` passed after the last code edit (S-33). No `tools/test_families` file changed. F-047 changes which refusal a create names, not the response shape. Error texts inside the server changed in S-30 and S-33, and no response carries them. | PASS |
| 3. Each slice's rows pass after its last edit, and any rerun follows a diagnosis | Each record's checks. The probe and mutation runs failed by design. The one unplanned failure was S-32's first `make generate`, which stopped on the owner allocation. It was diagnosed and fixed before the rerun. | PASS |
| 4. No caller locks or admits a collection addition twice in one request, and `ReferenceCollectionValidation` is gone | The S-28 record and its lock-recording test. `git grep --untracked` on the final tree finds none of the three removed names outside `docs/`. | PASS |
| 5. No Links operation decodes a retained value twice or decodes a value that it holds as a typed value | The S-29 record. S-33's `HasProvenanceAndConfidence` compares typed values. | PASS |
| 6. The root package holds no statement on `record_links` or `record_tags`, and V-BOUND refuses a probe statement there | `git grep --untracked` on the final tree finds neither table named in a root production file. The S-31 probe raised the expected violations (`20261221T192910Z-p1183996`), and policy mutation M1 failed V-CHECKER. | PASS |
| 7. Each Links rule in the boundary policy states something that Go does not enforce | Five Links rules remain: `links-valuecodec-no-postgres-dependency`, a forbidden import; `links-source-tables`, `links-record-links-owner-access` and `links-record-tags-owner-access`, which govern SQL table access; and `links-no-open-vocabulary-construction`, a forbidden call. Go expresses none of them. S-31 deleted the rule that restated the `internal/` rule. | PASS |
| 8. If S-32 ran, both tables have runtime class `table_read_insert_update`, and V-DDL and V-ACL pass | The regenerated ownership manifest, `links-s32-verify-ddl-20261221-1947` and `links-s32-verify-acl-20261221-1947` | PASS |
| 9. `make lint CHECK=go` and V-BOUND pass | Go lint `20261221T202218Z-p1322987` and V-BOUND `20261221T202122Z-p1311404` ran after the last code edit, in S-33. | PASS |
| 10. `make lint-markdown` passes, and every change it makes is reviewed | Run after the consolidation: 159 files checked and no fixes applied. Spec-trace found nothing. | PASS |
| 11. The final diff touches only the paths named in §16.7 | A scratchpad audit expanded every **Paths changed** entry in §16.7 and compared the result with `git status --porcelain --untracked-files=all`. It found 47 paths named and 47 changed, this tracker included: 42 modified, four new and one deleted. No change is unnamed, and no named path is unchanged. `git diff --check HEAD` is clean, and the four new files have no trailing whitespace. | PASS |

**Behavior.** Session G changed observable behavior in four places:

- A create with more than one refused field names the field whose key sorts first, as a patch already did (S-28, F-047). Before, Go's map order chose.
- When Note association ensure finds the link, it holds the link's row lock until commit (S-30).
- Ensure refuses a malformed command before it reads (S-30). The only caller sends valid commands.
- The runtime role can no longer delete a link or tag row directly (S-32). A record or incident delete still removes them through the cascade.

No wire shape and no stored data changed.

**Handoff state.**

1. Nothing in session G is committed. The working tree holds the 47 paths above and no other change, and the index is empty.
   - One deletion, `internal/modules/links/record_reference_window.go`, is not staged.
   - Four new files are untracked: `db/migrations/00059_links_runtime_delete_grants.sql`, `internal/modules/links/internal/rowstore/link_reads.go`, `internal/modules/artifacts/artifact_refusal_precedence_test.go` and `internal/modules/tasksdecisions/request_refusal_precedence_test.go`.
   - Migration 00059, the owner allocation and the two regenerated manifests belong in one commit. `make source-check CHECK=generated` fails on a tree that holds only some of them.
2. SP-1 (§13.4) awaits approval by name.
3. No Links finding is open apart from the standing ones in §5. A later session starts with a new survey.
4. No `make check`, `ci` or release run was made. Each slice's targeted rows covered its changes, and no change introduced a risk that only a broader suite would expose.
5. A later session starts with the §11 restart procedure and the §8 selections.

Final Markdown lint, after the last edit to this tracker: `make lint-markdown` passed, with 159 files checked, no fixes applied and the `git status` list unchanged.

**Paths changed.** This tracker.
