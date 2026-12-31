# Revisions

Revisions is the generic history substrate for incident records. It stores
immutable change sets, record revisions and mutations. It reads history back
as public items. It coordinates delete, restore and rollback across the
modules that own the records. It knows no source record type: every
type-specific behavior comes from a provider that the record's owner
contributes at startup.

The owner text is authoritative. This guide names the clauses it relies on
and does not restate them. Core 02 REQ-02-218 sets the division of
responsibility below.

## What Revisions owns

- Change sets, record revisions, row and non-row mutations, and the canonical
  record snapshots they retain. Source owners write them through the
  `Appender` in their own transactions.
- The record history read, `GET /api/v1/records/{record_id}/history`: paging,
  logical item identity, attribution and current rollback eligibility. Field
  meaning comes from each owner's projector.
- Delete and restore coordination, including the `DeleteRestoreSource` port and
  the admitted-record-type catalog (Core 01 REQ-01-650).
- Rollback planning and transaction coordination for the `history_entry`,
  `change_set` and `row_restore` targets.
- The record bookkeeping that delete, restore and rollback share, offered to a
  source owner's own multi-record route as `OperationEffects`
  ([`operation_effects.go`](operation_effects.go)): the refresh scope, the
  commit of each record the route changes beside its primary ones, the
  projection refresh and the publication of dependents. The entity merge is the
  one route that uses it.
- Revisions-private conflict facts, revision-window reads and conflict tokens
  ([`conflicts`](conflicts)).
- The history participant in Incident Bundle export and import, and the
  source boundary that Reporting exports pin ([`sourceboundary`](sourceboundary)).

## What it does not own

- Field and collection vocabulary, current state, target legality,
  revalidation, inverse application and source persistence. Each source owner
  keeps these (Core 02 REQ-02-218).
- The record envelope: row version, incident and delete state. The `records`
  refinement owns it; Revisions reads and advances it through
  `RecordEnvelopePort`.
- Served rows. One `LiveRecordReader` serves every admitted record view:
  Projections serves its query surfaces and Entities serves Hosts and
  Identities ([`revision_live_records.go`](../../app/projectionassembly/revision_live_records.go)).
- Views and their fields. They are declared in `contracts/view-schemas` and read
  through [`internal/platform/viewschema`](../../platform/viewschema).
- Incident authorization, idempotency storage and `record_changed` delivery.
  Application assembly adapts these to `CommandAuthorizer`, `IdempotencyPort`
  and `RecordPublicationPort`.
- The registries in `contracts/revisions`. They are authored contracts; Go
  reads them through the generated `internal/gen/contractrevisions` package.

## Packages

| Package | Role |
| --- | --- |
| `revisions` | `Appender`, `CommandService`, the startup catalogs, history reads, delete and restore, rollback, and the Incident Bundle participant. |
| [`httpapi`](httpapi) | The four routes: `getRecordHistory`, `deleteRecord`, `restoreRecord` and `rollbackRecord`. |
| [`historycontract`](historycontract) | Closed public history types, the `Projector` function type, and the `Row`, `Collection` and `Fields` helpers that projectors build on. |
| [`deleterestorecontract`](deleterestorecontract) | The `DeleteRestoreSource` port and the optional `EnvelopeMirrorSource`. |
| [`rollbackcontract`](rollbackcontract) | The row and non-row rollback provider interfaces and their optional identifier-claim extensions. |
| [`conflicts`](conflicts) | The conflict-token codec and key ring, revision-window reads, the field resolver catalog and merge suggestions. |
| [`sourceboundary`](sourceboundary) | Resolves and validates the incident source boundary that Reporting exports retain. |

The Incident Bundle participant is the `incident_bundle_*.go` files of the root package. It is a leaf: those files use the rest of the package, and no other production file uses a name they declare. Put a helper that core code also needs in a core file, and a lookup that only the bundle needs in a participant file.

## How the module is assembled

[`internal/app/revisionassembly`](../../app/revisionassembly) is the one join
point. `CurrentProviderContributions` returns one `ProviderContribution` per
source owner. `Build` admits them, and startup fails when the set does not
match the registries:

- `contracts/revisions/snapshot-schema-registry.v1.json` lists each record type
  with its source owner and snapshot schema.
- `contracts/revisions/target-semantics-registry.v1.json` lists each mutation
  target kind with its owner, dispatch class (`row` or `non_row`), admitted
  record types, history record-ID fields and addressability.

A missing, duplicate or unexpected contribution is an error, as is an owner
that contributes a record type it does not own. `Build` also admits every
record-view route against the public view surfaces. It then derives the
conflict field resolver from the fields of each routed view.
`NewCommandService` refuses a `LiveRecordReader` that does not serve every
admitted view.

## What a source owner provides

A source owner returns one `ProviderContribution` that names its
`SourceOwnerModule`. Each record type it owns is a `RecordProviderContribution`:

| Field | Type | Contract |
| --- | --- | --- |
| `SnapshotSchemaID`, `ValidateSnapshotSource` | `SnapshotSourceValidator` | Admits the owner's `source` member of a canonical snapshot. Pure. |
| `HistoryProjector` | `historycontract.Projector` | Turns validated retained before and after facts into public history units. Pure: it never reads current state (Core 02 REQ-02-218). |
| `HistoryTargetKinds` | `[]string` | Row target kinds that resolve to this record type. Empty means the record type itself; the generic `record` target belongs to Revisions. |
| `DeleteRestoreSource` | `deleterestorecontract.DeleteRestoreSource` | Snapshots, delete-state persistence, the record's view and state-transition checks, with fixed SQL owned by the source. |
| `RowRollbackProvider` | `rollbackcontract.RowSourceProvider` | Validates a retained value and restores it. A retained value holds the complete source row, so a provider restores the row whole or refuses the value: the owner gives its provider the validator that admits its snapshots, as a `rollbackcontract.SnapshotAdmission` (Core 02 REQ-02-265). A provider whose restore changes active exact identifiers also implements `IdentifierClaimRestoreProvider`. A provider whose records can be in a state that admits no live reference from another record also implements `ReferenceClosureProvider`: Entities does for Hosts and Identities, which admit none while merged (Core 02 REQ-02-220). |
| `WholeRowRestore` | `WholeRowRestore` | The owner's statement on the `row_restore` target. The zero value admits it. With `WholeRowRestoreNotLegal`, history offers neither `revision_no` nor `row_restore` for the record type and the route refuses the selector; the row provider still serves the `history_entry` and `change_set` scopes. Assessments declares it (Core 02 REQ-02-265). |
| `ChangeSetBoundMembers` | `[]string` | Names of members of the owner's snapshot `source` whose values change only with the whole change set that changed them. Most record types name none. Entities names `merged_into_record_id` for Hosts and Identities, which is their merge lineage (Core 01 REQ-01-108). Each name is given once, spelled as the source spells it. Revisions compares a declared member by that name and gives the name no meaning (Core 02 REQ-02-265). |
| `RecordViewRoutes` | `[]RecordViewRouteContribution` | One route for each public view that lists the record type, each naming exactly one view. Only `artifact` routes carry a `Variant` (kind `artifact_type`), so every other record type has one view. The conflict-field descriptors come from the routed views' schemas, so the owner writes none. |

Each non-row target kind it owns is a `NonRowProviderContribution`:

| Field | Type | Contract |
| --- | --- | --- |
| `HistoryFacet` | `HistoryFacet` | How a mutation names its records and whether it is individually addressable. Build it with `NewFieldAssociationHistoryFacet`. |
| `HistoryValidator` | `HistoryValidator` | Admits retained mutation values. Pure. |
| `HistoryReferences` | `HistoryReferenceProjector` | The complete retained record references of a mutation. |
| `HistoryProjector` | `historycontract.Projector` | As for records. |
| `ChangeSetBound` | `bool` | Declares that a change set which holds a mutation of the target kind reverses only as a whole. Most target kinds leave it unset. Entities sets it for `entity_alias` and `entity_preserved_identifier`, which are written beside the row change of their Host or Identity (Core 02 REQ-02-265). |
| `RollbackProvider` | `rollbackcontract.NonRowTargetProvider` | Describes the current target and applies the inverse. The description names the records the inverse leaves a live reference to (`LiveReferenceRecordIDs`): Links names both endpoints of a link the inverse restores, and Entities names the record a restored mention resolution names. A provider whose inverse changes one record's active exact identifiers also implements `IdentifierClaimNonRowProvider`. |

On its own writes, a source owner calls the `Appender` in the same
transaction:

1. `AppendChangeSetTx` opens the change set.
2. `CaptureRecordSnapshotTx` captures the record before and after the write.
3. `AppendLiveRevisionTx` stores the revision. Its `ConflictFacts` come from
   `WritableValueFacts`, applied to the record's served row before and after
   the write.
4. `AppendRecordMutationTx` or `AppendNonRowMutationTx` stores each mutation.

## Invariants

| Invariant | Owner clause | Where |
| --- | --- | --- |
| Revisions has no source-type switch and no projection fallback. Providers come from immutable catalogs composed at startup. | Core 02 REQ-02-218 | [`provider_contributions.go`](provider_contributions.go), [`target_semantics_catalog.go`](target_semantics_catalog.go) |
| Every row mutation and revision retains a complete after snapshot. | Core 02 REQ-02-265 | [`canonical_snapshot.go`](canonical_snapshot.go) |
| History items, `diff_summary` and stable item identity. | Core 01 REQ-01-049, REQ-01-052A, REQ-01-053 | [`historycontract`](historycontract), [`history_projection.go`](history_projection.go) |
| Rollback actions on history items, and `history_entry_ref` only for an item with exactly one eligible target. | Core 01 REQ-01-053A, REQ-01-054, Core 02 REQ-02-216 | [`history_rollback_actions.go`](history_rollback_actions.go) |
| History carries `revision_no` and offers `row_restore` only where whole-row restore is legal. The owner declares a record type that has none, and the restore plan is the one place that reads the declaration. | Core 01 REQ-01-047, Core 02 REQ-02-265 | [`provider_contributions.go`](provider_contributions.go), [`rollback_query_selectors.go`](rollback_query_selectors.go) |
| What an owner binds to whole change sets reverses in no smaller scope. An owner binds a change set in one of two ways, both declared on its contribution and read by one statement: a row mutation of the change set changed a bound member, or the change set holds a mutation of a bound non-row target kind. Such a change set refuses every single-entry rollback before any entry is described. A non-row owner whose target binds only named row entries, as Links does for an attached-evidence link, says so in its description instead (`RequiresWholeChangeSetWith`). The refusal is `entry_requires_change_set` where rollback reverses the whole change set and `target_not_reversible` where it does not, as for the creation of a Host with an alias, so no answer sends a caller to a change-set rollback that is refused too. A whole-row restore refuses a revision that holds another value for a bound member than the record's newest revision. History reads both answers from the same plans, so it offers neither action. | Core 01 REQ-01-108, Core 02 REQ-02-265, Core 04 AC-412, AC-712 | [`rollback_change_set_bound.go`](rollback_change_set_bound.go), [`rollback_query_selectors.go`](rollback_query_selectors.go), [`rollback_alias_change_sets_test.go`](rollback_alias_change_sets_test.go) |
| A rollback leaves no live reference on a record that admits none. The rule is about the state the whole rollback leaves, so the plan is checked, not each inverse: the records the plan's inverses leave live references to, each judged by its row owner as the plan's own restore of it leaves it. A refusal is `target_not_reversible`. History and the route make the same check, and the route first locks any referenced record its scope does not hold. | Core 02 REQ-02-220, Core 04 AC-412 | [`rollback_live_references.go`](rollback_live_references.go), [`rollbackcontract/contract.go`](rollbackcontract/contract.go) |
| Which mutations rollback reverses is one rule, with a Go form and an SQL form in one file. A change set is reversible unless it holds a row mutation with no retained before value, a mutation of a target kind that no provider owns, a mutation that a rollback request appended (a whole-row restore's included), or the row entry of a record's delete or restore. The planner, the history read and the count taken when a change set is written or imported all ask this rule, and one test compares the three with a table case by case. On an entry of the last two kinds history offers neither `history_entry` nor `change_set`, and the route answers `target_not_reversible` before it asks an owner anything. Such an item keeps its `history_entry_ref`. What a rollback undid is done again through the route that first did it, and a whole-row restore is undone by another one. | Core 02 REQ-02-275, Core 01 REQ-01-723, Core 04 AC-705 | [`rollback_reversibility.go`](rollback_reversibility.go), [`change_set_count_parity_test.go`](change_set_count_parity_test.go), [`rollback_appended_entries_test.go`](rollback_appended_entries_test.go) |
| No rollback changes a record's soft-delete state. The Records envelope holds it, and within Revisions only the delete and restore store calls the envelope's delete-state writer. A whole-row restore writes row-backed fields, so the revision a delete appends is a restore target like any other once the record is live, and restoring it leaves the record live. | Core 01 REQ-01-098 | [`rollback_apply_row.go`](rollback_apply_row.go), [`delete_restore_store.go`](delete_restore_store.go) |
| Delete and restore go through the `DeleteRestoreSource` catalog; the owner's port names the record's view. | Core 01 REQ-01-650 | [`delete_restore_source_catalog.go`](delete_restore_source_catalog.go), [`record_view_catalog.go`](record_view_catalog.go) |
| Delete and restore request bodies and their normalization. | Core 01 REQ-01-072, REQ-01-488 | [`httpapi/delete_restore_decoding.go`](httpapi/delete_restore_decoding.go) |
| Delete and restore publish `record_changed` with empty `changed_field_keys` and store no conflict facts. | Core 01 REQ-01-081, Core 04 AC-181, AC-182 | [`delete_restore_store.go`](delete_restore_store.go), [`projection_scope.go`](projection_scope.go) |
| Conflict facts and the public `record_changed` effect are derived independently from served rows. | Core 00 REQ-00-075, Core 04 AC-564 | [`conflict_facts.go`](conflict_facts.go), [`destructive_outputs.go`](destructive_outputs.go) |
| Projection rows change in the same transaction as the source write. | Core 01 REQ-01-351 | [`projection_scope.go`](projection_scope.go) |
| One rule serves every operation that changes more than its own record. The scope is the changed records and their direct dependents. A record whose source the operation writes gains one row version, one revision and one `record_changed`. Any other scope member whose served fields changed is published at its unchanged row version. Delete, restore, rollback and the entity merge all take this from the same functions. | Core 01 REQ-01-191, REQ-01-194, REQ-01-351 | [`projection_scope.go`](projection_scope.go), [`rollback_apply_effects.go`](rollback_apply_effects.go), [`operation_effects.go`](operation_effects.go) |
| Restore and rollback take the destructive-operation locks; delete does not. | Core 01 REQ-01-104 | [`delete_restore_store.go`](delete_restore_store.go), [`rollback_locker.go`](rollback_locker.go) |
| A server failure is never reported as a conflict or a missing record, and internal causes never reach the response. | Core 04 AC-614, Core 01 REQ-01-229 | [`rollback_failure_injection_test.go`](rollback_failure_injection_test.go), [`httpapi/routes.go`](httpapi/routes.go) |
| Routes are admitted centrally before a handler runs. | Core 01 REQ-01-707 | [`httpapi/routes.go`](httpapi/routes.go) |
| Startup requires the conflict-token key-ring manifest. | Core 04 AC-526 | [`conflicts/key_ring.go`](conflicts/key_ring.go) |
| Incident Bundle import validates and applies in the owner's order. | Core 01 REQ-01-641 | [`incident_bundle_validation.go`](incident_bundle_validation.go), [`incident_bundle_prepared_rows.go`](incident_bundle_prepared_rows.go) |

## Extending the module

### Add a record type

1. Add the record type, its source owner and its snapshot schema to
   `contracts/revisions/snapshot-schema-registry.v1.json`. Add or extend the
   row target kinds that admit it in
   `contracts/revisions/target-semantics-registry.v1.json`.
2. Run `make generate`, then `make source-check CHECK=schema`.
3. In the owning module, add a `RecordProviderContribution` with every field
   in the record table above. A new owner also needs a `SourceOwnerModule`
   constant in [`provider_contributions.go`](provider_contributions.go) and an
   entry in `revisionassembly.CurrentProviderContributions`.
4. Write history through the `Appender` on every write.
5. Make sure the `LiveRecordReader` serves each view the record routes to.
   Startup fails otherwise.

### Add a non-row target kind

1. Add the target kind to `contracts/revisions/target-semantics-registry.v1.json`
   with `dispatch_class` `non_row`, its record-ID fields, whether a history
   validator is required, and its addressability. Regenerate as above.
2. Add a `NonRowProviderContribution` to the owner's contribution. The facet's
   record-ID fields and addressability must equal the registry entry. If the
   target is a live reference from one record to another, its description
   names the records an inverse leaves that reference to.
3. Append its mutations with `AppendNonRowMutationTx`.

### Add a view for a record type

1. Declare the view in `contracts/view-schemas` with the record type among its
   `source_record_types`, and regenerate. Startup then requires a route to it.
2. Add a `RecordViewRouteContribution` with a new `ContributionID` and the one
   view schema ID. A second view for a record type needs its own selector, and
   only `artifact` routes have one: a `Variant` of kind `artifact_type`.
3. Serve its rows through Projections or Entities so that the
   `LiveRecordReader` supports it. The view's fields supply the conflict-field
   descriptors.

## Tests

List the rows with `make task-guide OWNER=module.revisions`. The rows are
defined in `tools/test_families/module.revisions.json`.

| Capability | Tests |
| --- | --- |
| Catalog admission and assembly | `catalog_admission_test.go`, `target_semantics_*_catalog_test.go`, `delete_restore_source_catalog_test.go`, `generic_dispatch_test.go`, `application_boundary_test.go`; [`internal/app/revisionassembly`](../../app/revisionassembly) |
| Appender | `appender_*_test.go`, `*_history_writer_test.go` |
| History reads | `history_*_test.go`, `httpapi/history_pagination_test.go`, `imported_attribution_boundary_test.go` |
| Delete and restore | `delete_restore_test.go`, `decision_*_test.go`, `task_restore_references_test.go`, `destructive_outputs_test.go`, `httpapi/reason_decoding_test.go` |
| Rollback | `rollback_*_test.go`, `*_currentness_test.go`, `locks_test.go`, `mention_rollback_history_test.go` |
| Commands, receipts and routes | `command_*_test.go`, `routes_admission_integration_test.go`, `http_security_precedence_test.go`, `integration_test.go` |
| Conflicts | `conflicts/*_test.go`, `revision_window_reader_test.go` |
| Incident Bundle | `incident_bundle_*_test.go` |
| Source boundary | `sourceboundary/*_test.go` |

Shared fixtures live in
[`internal/testutil/revisionsupport`](../../testutil/revisionsupport) and
[`internal/testutil/conflicttest`](../../testutil/conflicttest). Each source
owner tests its own contribution in its module.
