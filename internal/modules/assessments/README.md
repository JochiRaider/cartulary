# Assessments

Assessments owns compromise assessments: incident-scoped judgments about a
host or an identity. Assessment history is append-only. A new judgment is a new
record, and no path edits the judgment of an existing one (Core 02 REQ-02-083,
REQ-02-090).

The owner text is authoritative. This guide names the clauses it relies on and
does not restate them.

## What Assessments owns

- The `assessments` table: one source row for each `assessment` record.
- The stored value of an assessment and every rule about it
  ([`internal/sourcevalue`](internal/sourcevalue),
  [`internal/policy`](internal/policy)).
- Create, on two paths: an interactive create through the Workbook row-create
  route, and the create of an imported row through Imports.
- The owner's part of delete, restore and rollback, which Revisions
  coordinates, and the declaration that an assessment has no whole-row
  restore (Core 02 REQ-02-265).
- The repoint of every assessment of the losing entity, soft-deleted or not,
  when two entities merge (Core 02 REQ-02-066).
- The `assessments` family of the Incident Bundle: the member
  `data/compromise_assessments.ndjson` (Core 01 REQ-01-691).
- The source reads behind the Assessments view, `cartulary.view.assessments.v1`
  (Core 01 REQ-01-332).

## What it does not own

- Record envelopes. Records creates and locks them; the module asks for them
  through its ports.
- Change sets, revisions, history reads, and the coordination of delete,
  restore and rollback. Revisions owns these (Core 02 REQ-02-218).
- The projection table `assessment_grid_projection` and the view's queries.
  Projections stores and serves the rows; the module supplies their source.
- Support links. Links stores them; a create derives them from
  `assessment.support_refs` (Core 01 REQ-01-333, REQ-01-334).
- The HTTP route. The module has no HTTP package. Workbook admits the
  row-create route and calls the `Facade` through
  [`assessment_adapter.go`](../../app/workbookassembly/assessment_adapter.go).
- Edits to an existing row. The module contributes a create provider and no
  patch provider, so Workbook refuses them (Core 01 REQ-01-335).
- Create receipts. `CreateIdempotencyPort` is implemented over route
  idempotency in
  [`assessment_facade.go`](../../app/workbookassembly/assessment_facade.go),
  with the receipt codec in
  [`assessment_idempotency.go`](../../app/workbookassembly/assessment_idempotency.go).
- The `record_changed` event. Collaboration delivers it.
- The web surface. See
  [`apps/web/src/workbook/features/assessments`](../../../apps/web/src/workbook/features/assessments/README.md).

## Packages

| Package | Role |
| --- | --- |
| `assessments` | The ports, the two create facades over one create service, merge effects, and the constructors of every contribution. |
| [`admission`](admission) | `DecodeCreateRequest`: the public create body, decoded into `CreateInput`. |
| [`workbookprojection`](workbookprojection) | The contract with Projections: the provider descriptor, the surface's field keys, `ProjectionInput`, and the `Rows` port that Projections implements. |
| [`internal/policy`](internal/policy) | The view identity, the state and subject vocabularies, the confidence bands, the rationale's string contract and the support-reference limit. |
| [`internal/sourcevalue`](internal/sourcevalue) | The stored value: `Row`, its exact parse, its three legality rules and snapshot admission. |
| [`internal/recordscope`](internal/recordscope) | `Reader`: where a record's current envelope is, and of what type. |
| [`internal/providers/deleterestore`](internal/providers/deleterestore) | The `DeleteRestoreSource` of Revisions: snapshots and the delete state. |
| [`internal/providers/rollback`](internal/providers/rollback) | The row rollback provider of Revisions: restores a retained value. |
| [`internal/providers/projection`](internal/providers/projection) | The source reader of the Assessments view. |
| [`internal/providers/incidentbundle`](internal/providers/incidentbundle) | The Incident Bundle source port and the subtype-presence source. |
| [`testsupport`](testsupport) | `SeedAssessment`, `InsertAssessment` for a record that has its envelope, `DeleteAssessmentSource` and `LookupAssessmentSubject`, for tests of any owner. |

## The stored value

`sourcevalue.Row` is the one definition of a stored assessment. It has
thirteen members: `record_id`, `incident_id`, `subject_record_id`,
`subject_type`, `assessment_state`, `confidence_score`, `rationale`,
`assessor_user_id`, `assessed_at`, `created_at`, `updated_at`, `deleted_at` and
`deleted_by_user_id`.

`sourcevalue.Parse` admits only that exact shape, with canonical identifiers,
instants and integers. Three rules then decide legality:

| Rule | What it holds | Owner clause |
| --- | --- | --- |
| `SubjectLegal` | The row belongs to the incident, the subject type is `host` or `identity`, and an assessment is not its own subject. | Core 02 REQ-02-083; Core 01 REQ-01-691 |
| `JudgmentLegal` | The state is in the closed vocabulary, the score is absent or within 0 to 100, and the rationale is in its stored form. | Core 02 REQ-02-084, REQ-02-088; Core 01 REQ-01-491, REQ-01-691 |
| `LifecycleLegal` | The instants are ordered, and the deletion instant and the deleting user are present together or absent together. | Core 01 REQ-01-691 |

The vocabularies, the confidence bands (Core 02 REQ-02-091) and the
rationale's contract are in
[`internal/policy/assessment.go`](internal/policy/assessment.go).
`CanonicalRationale` is the one predicate for a stored rationale: the text
equals its own `multiline_body_v1` normalization and has at most 16,384
Unicode scalar values. The public create body is normalized in `admission`
before the owner sees it. The owner then holds every create path to the
predicate and changes nothing.

Every path that admits a stored value uses these functions:

| Path | Entry |
| --- | --- |
| Snapshot validation for Revisions | `sourcevalue.ValidateSnapshotSource` |
| Rollback of a retained value | `sourcevalue.AdmitSnapshot`, in the rollback provider |
| Incident Bundle import | `sourcevalue.Parse` and the three rules, in [`import.go`](internal/providers/incidentbundle/import.go) |
| Create | `validateCreateInputShape` in [`facade.go`](facade.go), over the same `policy` functions |

`AdmitSnapshot` also binds a retained source to the record and the incident of
its envelope. A retained value is restored whole or refused. Core 02 REQ-02-265
states the retained source and the seven members that rollback restores from
it.

## Create

Both paths run one `assessmentCreateService`
([`create_service.go`](create_service.go)). It holds the steps they share, in
one order:

1. `writeSourceTx` admits the subject and the support references, resolves
   and validates the assessor, creates the record envelope and inserts the
   source row.
2. `servedRowTx` refreshes the projection and loads the row the create
   serves, with its version.
3. `effects.recordTx` appends the history and then publishes `record_changed`
   with every field key the served row carries.

Each path adds only its own steps around them.

| Step | Interactive ([`facade.go`](facade.go)) | Import ([`import_create.go`](import_create.go)) |
| --- | --- | --- |
| Transaction | Opens its own, at read committed. | Joins the import's. |
| Replay | Admits the receipt first. A replay returns the stored result and runs no participant (Core 01 REQ-01-061). | None in the owner. |
| Incident lifecycle | Re-read in the transaction before any write (Core 01 REQ-01-590, REQ-01-591). | None in the owner. Imports requires an open incident when an apply starts. |
| Support links | Applied between steps 1 and 2. | None. An imported row carries no support references. |
| Change set | Opens one after step 2. The record mutation is its first. | Takes the import's change set and allocates its sequence number. |
| Receipt | Stored last, before commit. | None. |

`createRequestHash` in [`create_identity.go`](create_identity.go) defines
which requests are the same request. A receipt keeps the create-time default
assessment time, and a replay is compared against it.

## Ports and who implements them

Application assembly is the join point. Adapters live in
[`internal/app/assessmentassembly`](../../app/assessmentassembly) unless the
table says otherwise.

| Port | Used by | Implemented by |
| --- | --- | --- |
| `ReferenceAdmission` | Every create | `NewReferenceAdmission`, over Records envelope locks and Entities source facts |
| `AssessorValidator` | Every create | `NewAssessorValidator` |
| `RecordEnvelopeCreator` | Every create | `NewRecordEnvelopeCreator`, over Records |
| `AssessmentProjectionPort` | Every create | `NewProjectionPort`, over the `workbookprojection.Rows` of Projections |
| `CreateHistoryAppender` | Every create | `RevisionHistory`, over the Revisions `Appender` |
| `CreatePublisher` | Every create | `NewCreatePublisher`, over Collaboration |
| `CreateChangeSetOpener` | Interactive create | `RevisionHistory` |
| `InitialSupportLinkApplier` | Interactive create | `NewSupportLinkApplier`, over Links |
| `IncidentLifecyclePort` | Interactive create | The Incidents admission checker, wired in `workbookassembly` |
| `CreateIdempotencyPort` | Interactive create | `assessmentIdempotencyAdapter` in `workbookassembly` |
| `RecordScopeReader` | Rollback, Incident Bundle apply | `NewRecordScopeReader`, over the Records envelope reader |
| `MergedSubjectReader` | Incident Bundle apply and validate | `NewMergedSubjectReader`, over the Entities source facts |
| `workbookprojection.EnvelopeReader`, `SupportFactReader` | The projection source | [`projectionfacts`](../../app/assessmentassembly/projectionfacts), over Records and Links |

`CreateDependencies` holds the six participants of every create, and
`NewCreateDependencies` is the one builder that both paths call.
`FacadeDependencies` adds the four that only the interactive path has. A constructor refuses a nil
or typed-nil participant and names it.

## What the module contributes

| Contribution | Constructor | Joined in |
| --- | --- | --- |
| Interactive create | `NewFacade` | [`workbookassembly`](../../app/workbookassembly/assessment_facade.go) |
| Import create | `NewImportCreateFacade` | [`importassembly`](../../app/importassembly/assessment_facade.go) |
| Revisions provider: history projector, snapshot validator, delete and restore source, rollback provider, view route, and the whole-row restore declaration | `RevisionProviderContribution` | [`revisionassembly`](../../app/revisionassembly/revisions.go) |
| Projection provider | `NewProjectionContribution` | [`projectionassembly`](../../app/projectionassembly/build.go) |
| Incident Bundle source port and subtype presence | `NewIncidentBundleSourcePort`, `IncidentBundleSubtypeContribution` | [`incidentportabilityassembly`](../../app/incidentportabilityassembly/catalog.go) |
| Merge effects | `NewMergeEffects` | [`entitymergeassembly`](../../app/entitymergeassembly/store.go), adapted for Entities in [`assessments.go`](../../app/entitymergeassembly/assessments.go) |
| Recovery state: the authoritative table | `RecoveryStateContribution` | [`recoveryassembly`](../../app/recoveryassembly/state_catalog.go) |

## Invariants

| Invariant | Owner clause | Where |
| --- | --- | --- |
| A judgment is appended and never edited. Three statements update a stored row: the delete state, the restore of a retained value, and the subject repoint of a merge. | Core 02 REQ-02-090; Core 01 REQ-01-335 | [`deleterestore/provider.go`](internal/providers/deleterestore/provider.go), [`rollback/provider.go`](internal/providers/rollback/provider.go), [`merge_effects.go`](merge_effects.go) |
| A removed assessment is tombstoned and kept. No statement of the module deletes a row, and the serving role holds no `DELETE` on the table. | Core 04 REQ-04-153 | the grants of `assessments` in [`00001_initial_schema.sql`](../../../db/migrations/00001_initial_schema.sql) |
| References are admitted before the assessor is validated and before any write. | Core 02 REQ-02-083 | [`create_service.go`](create_service.go) |
| A create and all of its effects commit together or not at all. | Core 01 REQ-01-334 | [`facade.go`](facade.go) |
| The projection row changes in the transaction of the source write. | Core 01 REQ-01-351 | `servedRowTx` in [`create_service.go`](create_service.go) |
| A replay returns the stored result. A receipt that cannot be compared fails closed. | Core 01 REQ-01-061 | [`facade.go`](facade.go) |
| History is projected from retained values only. | Core 02 REQ-02-218 | [`history_projection.go`](history_projection.go) |
| A rollback restores a whole retained value or refuses it. | Core 02 REQ-02-265 | [`rollback/provider.go`](internal/providers/rollback/provider.go) |
| A restored subject must be a record of its declared type in the assessment's incident. A soft-deleted subject is admitted. The subject's entity state is not looked at. | Core 02 REQ-02-265 for the check and the deleted subject; the entity state is the provider's own behavior | [`rollback/provider.go`](internal/providers/rollback/provider.go) |
| A rollback keeps `created_at`, sets `updated_at` to its own instant and changes neither deletion member. | Core 02 REQ-02-265 | [`rollback/provider.go`](internal/providers/rollback/provider.go) |
| An assessment has no whole-row restore. The record contribution declares `WholeRowRestoreNotLegal`. Revisions then puts neither `revision_no` nor `row_restore` on an item of the record's history, and answers a `row_restore` request that names a retained revision with `target_not_reversible`. The rollback provider is reached through the `history_entry` and `change_set` scopes only. | Core 02 REQ-02-265 | [`revision_provider_contribution.go`](revision_provider_contribution.go); read by `loadRowRestorePlanTx` in [`rollback_query_selectors.go`](../revisions/rollback_query_selectors.go) |
| A merge moves every assessment whose subject is the losing entity, soft-deleted or not. The repoint writes the subject and `updated_at` and nothing else, so a soft-deleted assessment stays soft-deleted. | Core 02 REQ-02-066; Core 01 REQ-01-191 | [`merge_effects.go`](merge_effects.go) |
| A repointed assessment is a changed record. The merge has Revisions commit it: one row version, one revision, a refreshed row and one `record_changed`. The merge effects take no dependency and write none of these. | Core 01 REQ-01-191; Core 04 AC-186 | [`merge_effects.go`](merge_effects.go), [`operation_effects.go`](../revisions/operation_effects.go) |
| A merge repoints exactly the protected set that was loaded, and fails when the set changed. | Core 02 REQ-02-066 | [`merge_effects.go`](merge_effects.go) |
| A bundle import admits every row and every scope before its one write, then compares the stored state exactly. | Core 01 REQ-01-641, REQ-01-691 | [`incidentbundle/import.go`](internal/providers/incidentbundle/import.go) |
| A bundle import refuses a row, soft-deleted or not, whose subject is a Host or an Identity in state `merged`. Apply asks the Entities owner about the subjects of each window of staged rows before the first write, and Validate asks again before the comparison. The failure is `assessments.subject_type_scope`. A soft-deleted subject is admitted, and a subject with no typed row is not judged here. | Core 01 REQ-01-691, REQ-01-640 | [`incidentbundle/import.go`](internal/providers/incidentbundle/import.go) |
| Only the owner's packages and Recovery's generated maintenance queries name the table in production SQL. | Rule `assessments-source-owner-access` | `tools/backend_module_boundaries.json` |

## Extending the module

### Add a stored field

A stored field is named in each place below. Change them together.

1. The table. A migration needs the owner's explicit authorization.
2. `sourcevalue.Row`, the member list of `Parse`, and the legality rule the
   field belongs to. A new vocabulary or bound goes in `internal/policy`.
3. The insert in [`source_repository.go`](source_repository.go) and the
   restore statement in the rollback provider.
4. The Incident Bundle: the export query in
   [`portability.go`](internal/providers/incidentbundle/portability.go), and
   `assessmentColumns` with its codec in `import.go`. The member row is
   normative text, so this also needs a change to Core 01 REQ-01-691.
5. The history fields in [`history_projection.go`](history_projection.go).
6. For a field the view serves: `ProjectionInput`, the provider's source
   read, the field keys of `surfaceIntent`, the view schema in
   `contracts/view-schemas`, and the projection storage in Projections.
7. For a field a create accepts: `CreateInput`, `validateCreateInputShape`,
   the decoder in `admission`, the field kinds in `import_create.go`, and
   `createRequestHash`. A change to the hash changes which stored receipts
   match a replay.

Run `make generate` after a contract change, then
`make source-check CHECK=schema`.

### Add a create participant

1. Declare the port beside the others in [`facade.go`](facade.go).
2. A participant of every create is a field of `CreateDependencies` with a
   case in `missing`, and its call goes in `assessmentCreateService`. A
   participant of the interactive path only is a field of
   `FacadeDependencies` with a case in `NewFacade`.
3. Write the adapter in `internal/app/assessmentassembly`. Build a shared
   participant in `NewCreateDependencies`, so that both paths receive it.
4. Extend `TestAssessmentFacadeCreateParticipantOrder` with its position, the
   participant-failure test with its rollback, and the constructor tests with
   its nil and typed-nil refusals.

Do not give a shared step a switch on the path. A step that only one path
runs belongs in that path's facade.

### Change which assessments a merge moves

`LoadProtectedRecordIDsTx` and `RepointTx` in
[`merge_effects.go`](merge_effects.go) select by the same three conditions:
the incident, the subject type and the subject. Change both together. When
the repoint selects a row that the protected set left out, the merge is
refused with `protected_set_changed` and writes nothing.

Neither statement filters on deletion, so neither can use
`assessments_active_subject_lookup_idx`, which covers only rows that are not
deleted ([`00001_initial_schema.sql`](../../../db/migrations/00001_initial_schema.sql)).

### Add SQL that names the table

`make lint CHECK=backend-boundary` enforces the rule
`assessments-source-owner-access`. A new statement in a package the rule does
not list fails the lint. Add the package to the rule only when it belongs to
the owner.

## Tests

List the rows with `make task-guide OWNER=module.assessments`. They are
defined in `tools/test_families/module.assessments.json`.

| Capability | Rows |
| --- | --- |
| Vocabularies, bands and the rationale contract | `module.assessments.store.service_free_contract_assertions_for_compromise_d48d9308ef`, `module.assessments.store.managed_service_assertions_for_compromise_assess_98ae87986a` |
| Create body decoding | `module.assessments.unit.assessment_create_admission_and_replay_hashing_r_40fd1c88bb` |
| Constructors, request identity, import field kinds and the whole-row restore declaration | `module.assessments.unit.facade_and_import_contracts` |
| Participant order, rollback on a participant failure, replay | `module.assessments.store.facade_transaction_participant_rollback_and_replay` |
| Create through the server: replay, projection, publication, reference locks | `module.assessments.store.http_create_replay_projection_publication_characterization`, `module.assessments.store.http_filter_validation_characterization` |
| Create receipt codec | `module.assessments.store.assessment_create_idempotency_codec_rejects_malf_9c202126fd` |
| Import create and assessor membership | `module.assessments.store.assessment_import_create_facade_contract_7282c4a7e3`, `module.assessments.store.assessment_assessor_membership_contract_743da311fe` |
| Support links of a create | `module.assessments.store.assessment_support_refs_task_linked_record_ids_d_9c08a8f2f2` |
| Rollback provider | `module.assessments.unit.source_for_rollback_value_excludes_derived_confi_07ea307691` |
| Projection contract and view queries | `module.assessments.unit.new_contribution_requires_source_26ecdba696`, `module.assessments.store.assessment_projection_query_remains_owner_backed_172051cb0d` |
| Incident Bundle | `module.assessments.incident_portability.admission`, `module.assessments.incident_portability.transaction` |
| Web model, surface and query | The five `module.assessments.frontend.*` rows |
| Browser flows | The six `module.assessments.browser.*` rows. They run in `ci`, not in `check`. |

Other owners prove the behavior they coordinate:

| Capability | Row |
| --- | --- |
| Merge repoint of active and soft-deleted assessments, and its rollback | `module.revisions.integration.merge_aware_change_set_rollback_restores_survivo_130bd55b07` |
| No whole-row restore: the history, the route and the target catalog | `module.revisions.store.covers_rollback_route_admission_derived_rollback_c6c889199c`, `module.revisions.providers.catalog_guards`, and in `ci` `module.revisions.browser.history_browsing_3bb5a426ad51` |
| Merge protected set | `module.entities.integration.managed_service_assertions_for_merge_protected_s_4cdfe9a9e1`, `module.entities.integration.service_free_contract_assertions_for_merge_prote_3fc92527ec` |
| Paging of the projection source | `module.projections.rebuild.managed_service_assertions_for_restore_contract_f5f84e9227` |
| Table grants | `platform.postgres.integration.purpose_identity_roles_and_acl` |
