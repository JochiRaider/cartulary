# Inspector workflow connections: implementation tracker

Status: done 2026-12-04. Phase 0 and Phase 1 done 2026-12-03; Phases 2 to 6
done 2026-12-04. The owner adopted the SF-3 and SF-4 units of section 5.2 on
2026-12-04, and the Notes case of W-17 followed the same day. Section 14.4
records the completion criteria. Archiving this file and the closure tracker
waits for the owner.
Written 2026-12-03. Non-normative.

This file plans the implementation of the specification text adopted on
2026-12-03 for the inspector connection closure: Units D to M, the create
related sub-group, and the editorial patch. The adopted text is the authority.
This file restates it only to plan work, and where the two differ the adopted
text wins.

The companion file `docs/handoffs/inspector-workflow-connections-refactor-tracker.md`
records how the text was drafted and adopted. This file starts where that one
stops.

## 1. Purpose and scope

In scope:

| Unit | Adopted content | Governing identifiers |
| --- | --- | --- |
| D | Record-reference read and the Referenced by region; a fresh link to a merged Host or Identity is rejected | REQ-00-080, REQ-01-712, REQ-02-273, REQ-03-325, REQ-04-172; AC-630 to AC-632 |
| E | Evidence anchor: Evidence create and its association in one transaction, from four surfaces | REQ-01-713, REQ-03-326; AC-633, AC-634 |
| F | Merge candidates from the entity-candidates read, independent of the working query | REQ-03-322, REQ-01-676; AC-635 |
| G | Seed variants, two memberships, two pivots, coordination matrix of 15 pairs | REQ-01-674, REQ-03-256; AC-636, AC-637 |
| H | `create_related.finding`; optional-surface omission rule | Core 01 §7.4.1A; AC-638 |
| I | `canonical` reserved; corrective edit for inconsistent Evidence named | REQ-02-274, REQ-03-327; AC-639, AC-640 |
| J | `record_context_entry_v2` | REQ-01-711, REQ-03-321, REQ-04-171; AC-641, AC-642 |
| K | Network Analysis entry from an IP Indicator | REQ-01-711 row; Network Flow 10.1.0 NF-REQ-054g, NF-AC-128; AC-643 to AC-647 |
| L | Egress prohibition for Record, Commands and record-context destinations | REQ-04-173; AC-648 |
| M | Supporting material only | none |
| Sub-group | `Coordination` sub-group in the create related group | Design 0.7.4 §12.7A |
| Editorial patch | Normalization wording, trailers, glossary rows | Core 00 ledger row |

Out of scope, because the adopted text keeps them closed (Appendix E §E.1.5
lists what each needs first): reference-pack lookup, MITRE mapping, report
citation, flow-binding read-back, graph over records, a `stub -> canonical`
command, bulk mention resolution, custody event commands, source-side
write-back, and a complete Referenced by through mirrored scalar references.
Also out of scope: listing attached evidence in the Evidence section on Hosts,
Identities and Task Requests, which is an open owner question.

## 2. Authority and working rules

- Core 00 precedence governs. Adopted subsystem NLSpecs and normative Core
  sections define behavior. Typed contracts are projections of them. Tests and
  routing prove an implementation; they define nothing.
- When code or a typed contract disagrees with the adopted text, repair the
  code or the contract. When the adopted text looks wrong, stop the work item
  and report it as a specification defect (section 5.1). Do not settle it in a
  test or a contract.
- Tests, generators, runtime metadata, conformance and release evidence do not
  read, stat or hash anything under `docs/` or the README. Every fact a
  generator or test needs is typed data under `contracts/` or `tools/`.
- Generated paths, execution-topology outputs, `go.sum` and `pnpm-lock.yaml`
  are never edited by hand. Change authored inputs, then `make generate`.
- No migration, index or key change is made without a fresh, explicit owner
  authorization for that change (decision D-4).
- Backend placement follows `internal/AGENTS.md`: `cmd/*` composes,
  `internal/app/*` assembles, `internal/modules/*` own domain logic,
  `internal/platform/*` owns transport and runtime. Cross-module effects go
  through an assembly adapter, never a direct import of another module's
  internals.
- Verification routing changes follow `tools/AGENTS.md`. Test selection
  follows the test-operations skill: smallest covering rows first, owner
  slices before any full suite, no source edits while a harness run is active.

## 3. Structural decisions

These choices shape every work item. Each prefers one owner and one authored
source over a compatible second path. None preserves existing behavior for its
own sake.

| ID | Decision | Replaces |
| --- | --- | --- |
| SD-1 | The inspector registry is the only authored source of keys, membership, seeds and pivots. View-schema inspector configurations, vocabulary lists in other contracts, and client tables are generated from it or checked against it by the generator. | Membership authored in the registry and again in 17 view schemas; kind and owner lists repeated in an OpenAPI owner source and in client code |
| SD-2 | The client holds no key list. It decides how to run a create command from typed facts of the binding and its target schema: the seed bindings, and which create-only inputs the target declares. | A table keyed by `create_related.*` literals in the capability resolver |
| SD-3 | `record_context_entry_v2` replaces `v1` in place. One schema, one generator, one consumer. No alias and no second reader. | The `v1` entry shape |
| SD-4 | An anchored Evidence create is one server transaction and one client request. The two-request path and its partial-success state are deleted, not kept as a fallback. | Create, then patch the Timeline row |
| SD-5 | Merge candidates come only from the entity-candidates read. | Candidates taken from rows the surface happens to have loaded |
| SD-6 | The reference read is one Links-owned read, composed by one workbook route, with one shared region component. No surface adds code for it. | Three separate Relationships implementations growing one variant each |
| SD-7 | Each domain vocabulary has one typed owner that both the server and the generator consume: the coordination matrix, the indicator-type token set, the Network Flow entry targets. | A matrix written in Go and repeated in registry bindings; a token set that exists only in a bundle schema and an OpenAPI enum |
| SD-8 | A Network Flow grid behaves according to its presentation-registry facts (`grouping`, `server_order_only`, `columns_from_grid_schema_id`), not according to its identifier. | Conditions on a grid schema identifier literal |
| SD-9 | Tests take expected keys, membership and order from the generated registry. They pin a count or a list only where the adopted text states that number. | Expectations that must be edited for every new row |
| SD-10 | A seed travels in memory through one hand-off object owned by the shell. It is not a navigation-intent member, so no URL, history or storage writer can serialize it. | Nothing yet; this prevents the leak by construction |

## 4. Current state

Facts below were read from tracked files on 2026-12-03 at commit `25fe6973c`.
The working tree differs from that commit only under `docs/`.

### 4.1 Contracts and generators

- `contracts/view-inspector/index.json` is authored (schema
  `cartulary.view_inspector_registry.v2`). It generates
  `internal/gen/contractviewinspector/artifacts_gen.go` and
  `packages/protocol-ts/src/generated/view-inspector-registry.ts`.
  `tools/contractgen/view_contract_projection.go` also projects the
  record-context entries into
  `packages/view-contracts/src/generated/view-contract-projection.ts`.
- Each of the 17 view schemas repeats its rows in `inspector_config.feature_groups`.
  `validateInspectorConfigAgainstRegistry`
  (`tools/contractgen/view_inspector_validation.go:604-707`) requires an exact
  match.
- The route kind and owner vocabularies are repeated in
  `contracts/openapi-source/owners/platform.viewschema/openapi.json:360-396`.
- Absent from the registry: `relationships.referenced_by`,
  `create_related.finding`, route kind `record_references`, owner
  `record_references_route`, the Decisions variant of
  `create_related.task_request`, `create_related.decision` on Task Requests,
  `create_related.evidence` on Hosts, Identities and Task Requests,
  `surface_pivot.evidence` on Task Requests, `surface_pivot.task_requests` on
  Decisions, and the three new coordination bindings.
- The registry holds one record-context entry (Import). It has no
  `eligibility` member. The entry shape is `$defs.recordContextEntry` in
  `tools/schemas/cartulary.view_inspector_registry.v2.schema.json:281`.
- The Evidence view declares one create input, `evidence.initial_object_blob_id`
  (`contracts/view-schemas/cartulary.view.evidence.v1.json:80-87`).
- The coordination matrix is Go code
  (`internal/modules/artifacts/coordination_source.go:38-60`, 12 pairs). No
  typed contract holds it.
- `indicator.indicator_type` has `enum_values: null` in the Indicators view
  schema. The nine tokens exist only in
  `contracts/incident-bundles/indicators.row.v2.schema.json:35-46` and as an
  OpenAPI enum in `contracts/openapi-source/owners/module.indicators/openapi.json:866`.
- No route `GET /api/v1/records/{record_id}/references` and no operation
  `listRecordReferences` exists. The comparable Note associations operation is
  declared in the workbook OpenAPI owner source and reads through the Links
  store.
- `contracts/network-flow/workspace-entry-targets.v1.json` does not exist.
  `contracts/network-flow/presentation.v3.json` declares three grid schemas
  and not `network_flow.seeded_rows.v1`.
- The Extensions registry integrity digests cover only files under
  `contracts/extensions/` (`tools/contractgen/extensions_generation.go:1300-1378`).
  A change under `contracts/network-flow/` changes no descriptor, fragment or
  binding digest.
- No machine-readable map from acceptance criteria to test rows exists. Rows
  live in `tools/test_families/<owner>.json` and name `verification_ids`.

### 4.2 Server

- Links owns `record_links` (`db/migrations/00014_links.sql`). The only paged
  listing is `Store.ListAssociationsTx`
  (`internal/modules/links/association_lookup.go:33`): one link type,
  null-field links only. The only HTTP route over links is the Note
  associations route in the workbook module.
- Paging indexes exist for null-field incoming and outgoing links, keyed by
  link type. No index orders all incoming links of a record by creation time
  across link types and field keys.
- Link endpoint validation (`internal/modules/links/store.go:113-126`,
  `collection_actions.go:145`) requires a live record in the incident. It does
  not reject a merged Host or Identity, and its error is untyped.
- Merge repoints links to the survivor
  (`internal/modules/links/merge_effects.go:55`).
- Evidence create admits every declared create input generically
  (`internal/modules/evidence/mutation_admission_create.go:32`). It creates no
  association.
- The Timeline association is the field-keyed collection
  `timeline.attached_evidence_ids`. Mention resolve is the precedent for one
  request advancing another record's row version
  (`internal/modules/timeline/mentioneffects/mentioneffects.go:100-104`).
- Coordination create writes a `references_artifact` link in the change set
  and returns `source_record_id` and `link_type` in the receipt.
- Production code writes only `stub` and `merged` to the normalization state.
  Portability import accepts `canonical`.
- A lifecycle edit on inconsistent Evidence is admitted when its result
  satisfies the bridge (`internal/modules/evidence/source_mutation_operations.go:150-162`).
  Access handles fail closed with `evidence_inconsistent`.
- The related-record filter matches any active link in either direction plus
  direct reference fields
  (`internal/modules/projections/internal/queryengine/engine.go:384`). New
  pivots onto Evidence and Task Requests need no new predicate.
- Findings is always registered. No runtime switch turns an optional surface
  off.
- The Network Flow rows query supports `all_active_tables`,
  `network_flow.endpoint_ip` with `eq`, and sort key `network_flow_table_id`
  (`internal/modules/networkflow/query.go`, `query_scope.go`).

### 4.3 Client

- The inspector renders from the compiled configuration in
  `@cartulary/view-contracts`. The discovery response is used only to confirm
  the compiled configuration before a write.
- `apps/web/src/workbook/inspector/inspectorCapabilityResolver.ts:37-56` maps
  eight `create_related.*` keys to a target schema and a flow by literal. The
  same file repeats the kind-to-owner map near line 290.
- `features/coordination/contextualCreateModel.ts:120-149` names the seeded
  fields `task.linked_record_ids` and `decision.support_refs` in code.
- Evidence from a Timeline row takes two requests
  (`adapters/createTimelineRelatedEvidenceTransport.ts:36-75`). A failed
  second request leaves the state "Evidence created; Timeline link incomplete"
  (`features/evidence/WorkbookTimelineRelatedEvidenceOwner.ts:1162`).
- Merge candidates are the rows loaded on the surface
  (`features/entities/useEntityMergeController.ts:100-122`), and merge is
  unavailable when fewer than two rows are loaded
  (`useEntityWorkbookInspectorComposition.tsx:339`). A `listEntityCandidates`
  client exists and only the Timeline mention reader calls it.
- Relationships has three implementations: generic, entities, and the
  Timeline mentions panel. None has a Referenced by region. The Note
  association panel already renders a heading `Referenced by` for incoming
  Note bindings (`features/notes/NoteAssociationPanel.tsx:183-184`).
- `WorkbookRecordContextEntries.ts` evaluates eligibility from local state
  only. The open in group holds only record-context entries.
- Workflow groups render in declared order
  (`WorkbookInspectorContextualActions.tsx:66-83`, `:156-215`). No sub-group
  exists.
- The Network Analysis workspace takes no seed. The client calls the per-table
  query route and never `nf.rows.query`
  (`apps/web/src/networkFlow/networkFlowClient.ts:209-254`).
  `useNetworkFlowGridLayout.ts:163` branches on the contributors grid
  identifier.
- URL and history writers are `apps/web/src/app/routeState.ts` and
  `workbook/hooks/useWorkbookStartupController.ts`. The only web-storage key
  is the collaboration client instance identifier. No client telemetry exists.

### 4.4 Facts added when execution was planned

Read on 2026-12-03 at the same commit, before Phase 0 closed. They correct or
extend sections 4.1 to 4.3, and the gaps of section 6 cite them.

- The Extensions registry integrity artifact also records the raw-byte
  SHA-256 of its generator producer sources (`extensionProducerSources`,
  `tools/contractgen/extensions_provenance.go:17-33`), which include
  `contracts/index.json`, `tools/contractgen/main.go`, `validation.go` and
  `families.go`. Any edit to one of them changes the artifact, so the whole
  file cannot stay byte-identical through Phase 1. Descriptor, owner-fragment,
  implementation-binding and generated-schema digests can.
- Harness tools read authored view-schema files directly and validate them
  against the source schema: `evidence-inspector-contract.mjs:33` digests the
  Timeline file's raw bytes into the header of
  `packages/ui-contracts/src/generated/evidence-inspector-contract.ts`,
  `performance-contracts.mjs` loads a view schema, and the performance fixture
  refs in `tools/performance_fixture_snapshot_owner.json` name the source
  schema identifier, which `source_contract_digest` covers. None of them reads
  `inspector_config`.
- The authored view-schema source shape is `cartulary.view_schema_source.v1`
  and requires `inspector_config`. Emitted view schemas are canonical JSON in
  `internal/gen/contractviewschemas/artifacts_gen.go`; the configuration is
  copied from the authored file. All 233 authored group labels equal the
  registry labels. Each surface's panel list is the vocabulary panels its
  groups use, in vocabulary order. Panel labels and the fixed configuration
  members have no registry home.
- The OpenAPI vocabularies hold the same values as the registry, with route
  kinds in another order. Nothing compares them.
- The indicator-type token set has five copies: the bundle row schema, the
  OpenAPI enum, a hand-written Go list
  (`internal/modules/indicators/internal/vocabulary/vocabulary.go:4-14`),
  `contracts/reference-packs/indicator_algorithms.v1.json`, and the generated
  `packages/protocol-ts/src/generated/core-indicator-registry.ts`.
- The client chooses among five create flows, not three: contextual,
  coordination, Timeline Evidence, linked Note (route owner
  `record_linked_note_create_route`), and Assessment authoring (gated by a
  hard-coded surface list). `create_related.` literals appear in about ten
  production files, two of them as template literals
  (`features/coordination/coordinationCreateModel.ts:54,63`).
- No Links path checks merged state. Revision restore
  (`internal/modules/links/internal/revisionprovider/provider.go:63`) and
  portability import (`internal/modules/links/internal/sourcestate/port.go:169`)
  write links without endpoint validation. Merge repoints links before it
  marks the loser merged. Merged state is `hosts.host_state` and
  `identities.identity_state`; `entities/hostidentity/timeline_port.go:88`
  already queries it.
- Timeline exposes no entry through which another owner can add to
  `timeline.attached_evidence_ids`.
- `all_active_tables` is itself limited by `MaxSelectedTablesPerQuery`
  (default 16, configurable 1 to 64) and fails above it with
  `network_flow_invalid_table_scope`.
- Playwright rows live in `module.*` families; the `web.*` families hold
  Vitest rows only. Every new `.ts` or `.tsx` file is listed once in
  `tools/frontend_source_ownership.json`.

## 5. Owner decisions and specification feedback

Each decision has a recommendation. Work that depends on a decision does not
start until the owner answers it.

| ID | Decision | Recommendation | Blocks |
| --- | --- | --- | --- |
| D-1 | Land the adopted documentation set and the closure tracker in the repository before contract work | Yes, as one documentation change set. Appendix E and Design §16.6 cite a file that is untracked today. | Phase 1 |
| D-2 | Generate each view schema's inspector configuration from the registry (SD-1) | Accepted 2026-12-03. Yes, as its own change in Phase 1, proven by byte-identical emitted output | G-C1 |
| D-3 | Registry schema identifier for the entry shape change | Accepted 2026-12-03. Take the next major once, in Phase 1, and carry every registry shape change of this plan in that one step. Leave no reader for the old major. | G-C2 |
| D-4 | The one index REQ-01-712 permits for incoming keyset paging | Decide after measurement (G-B2). Default: no index. | Part of G-B2 |
| D-5 | Typed owner of the `indicator.indicator_type` token set | Accepted 2026-12-03. An Indicators-owned typed vocabulary that the generator reads. Do not change the view field's read kind for this. | G-C3 |
| D-6 | Editorial corrections recorded and left alone on 2026-12-03 | Accepted and done 2026-12-03. The §11.1 casing is fixed and the two Appendix F rows are added. The source extracts in Appendices D and G stay as source. | G-S2 |
| D-7 | Markdown lint coverage for this file | Decided 2026-12-03: the include pattern in `biome.markdown.json` is `docs/handoffs/*-tracker.md` | None |
| D-8 | Appendix F navigation lacks rows for 172 further requirements and 101 acceptance criteria | Accepted and done 2026-12-03. F.4 gained 173 rows, including one for Core 05, and F.5 gained 101. The fill read one declaration shape and missed 25 requirements, which D-9 added. | G-S4 |
| D-9 | Existing Appendix F rows disagree with their Core sources: 157 requirement rows and 92 criterion rows; F.6 lags | Accepted and done 2026-12-03. 252 rows now copy their Core source, F.4 gained the 25 rows the fill missed, and F.6 is regenerated from the Core 04 §9.0 claim manifests. Owner-section cells are left. | G-S5 |
| D-10 | The Core 04 §9.0 claim manifests list 520 of the 650 acceptance criteria. AC-619 to AC-648 are in none, so a Base claim does not depend on them | Accepted and done 2026-12-03, in two steps. The Base list holds 21 of the 30 criteria and the Import list holds AC-625, AC-626 and AC-629. AC-627 and AC-643 to AC-647 stay unlisted until Core 04 has a Network Flow manifest. The other 100 unlisted criteria stay a separate patch the owner reviews. | G-S6 |

### 5.1 Specification feedback found while planning

Confirm each item against the adopted text when its work item starts. If the
text is silent or wrong, report it; do not decide it in code.

| ID | Observation | Where it matters |
| --- | --- | --- |
| SF-1 | REQ-01-711 requires the eligibility field to have a closed token set, and AC-641 names "the field registry". No typed projection carries the indicator-type set where a generator reads it. | G-C3 |
| SF-2 | Core 01 §7.4.1A omits a create group whose target is an optional surface that is not implemented. No typed fact says whether an optional surface is implemented. | G-C6 |
| SF-3 | After Unit F the merge candidate list no longer depends on loaded rows. The condition that sets `merge_target_unavailable` needs one stated meaning for the new list. | G-F4 |
| SF-4 | The Note association panel and the new region both use the heading `Referenced by`. REQ-01-712 excludes the Note bindings from the read, so Notes shows two lists under one name unless Design §12.7A places them. | G-F2 |
| SF-5 | NF-REQ-054b adds a fourth grid schema while the Network Flow text keeps the path `contracts/network-flow/presentation.v3.json`. The file changes content under the same schema identifier. | G-N2 |
| SF-6 | Eleven requirements have no complete trailer: REQ-01-677 lacks `Verified by`; REQ-01-640, REQ-01-685 to REQ-01-689 and REQ-04-163 to REQ-04-166 lack both lines, so no claim manifest selects those ten. No criterion names the last nine. Nine criteria have no `Verifies` line: AC-264, AC-531, AC-536, AC-537, AC-538, AC-570, AC-571, AC-601 and AC-602. | G-S4, G-S5 |
| SF-7 | The claim manifests of Core 04 §9.0 list 544 of the 650 declared criteria after D-10 added 24, and AC-231 makes a Base claim depend only on listed ones. The 106 in no manifest include AC-572 to AC-597, AC-603 to AC-618, AC-627 and AC-643 to AC-647. Requirements are tagged `network_flow_activity` in the Core, and that profile has no manifest. | G-S6 |
| SF-8 | Requirement trailers and criterion `Verifies` lines disagree. Leaving the aggregate gates aside, 399 pairs are named only by a trailer and 1,663 only by a `Verifies` line; 488 tagged requirements omit their profile's gate from the trailer. In the inspector records, REQ-03-324 named AC-626 and AC-626 did not name it; that pair was corrected on 2026-12-03. The Core 00 owner rows REQ-00-078 to REQ-00-080 name 20 criteria that do not name them, as earlier owner rows do. | G-S5 |
| SF-9 | Smaller inconsistencies met during the refresh. Thirteen requirements have a table row whose profile or criteria cells differ from their own trailer, for example REQ-00-077 with `AC-596` against `AC-572–597`. The REQ-03-309 trailer holds a phrase beside its identifier. AC-444 to AC-462 and AC-619 to AC-648 sit under the §9.4 Reference Pack heading. | G-S5 |

### 5.2 Amendments adopted on 2026-12-04

Drafted on 2026-12-03 from the SF-3 and SF-4 decisions and adopted together
on 2026-12-04 with the owner's instruction "Adopt both". The text below is in
Core 01. Core 00 §1 records the adoption in the "Adopt both" paragraph and
the ledger row "Inspector connection clarifications", and section 14.1
records the outcome. Nothing in the build reads this text.

#### SF-3 unit: meaning of `merge_target_unavailable`

Adopted 2026-12-04. Location: Core 01 REQ-01-615, after the paragraph that
lists the `disabled_when[]` condition tokens.

Inserted paragraph:

> `merge_target_unavailable` holds while the merge flow has no choosable
> second record selected. It gates the flow's submit action. It never
> disables the command that opens the flow, because deciding it before the
> flow opens would need a request.

Effect: no requirement, criterion, registry row or wire shape changes. The
client stops deciding the token from the rows a surface has loaded (W-11).
No Core 04 criterion restates the token's meaning.

#### SF-4 unit: incoming Note references move to the region

Adopted 2026-12-04. Locations: Core 01 REQ-01-675, sixth paragraph; Core 01
REQ-01-712, second paragraph.

Replaced in REQ-01-675:

> Related-note reads distinguish outgoing references from incoming
> `Referenced by` entries. Incoming entries navigate to the referring Note;
> mutation from the current Note manages outgoing references only.

with:

> A `related_note` read lists the Note's outgoing references only.
> References from another Note to this Note are incoming links, which the
> record-reference read of REQ-01-712 lists in the Referenced by region.
> Mutation from the current Note manages outgoing references only.

Replaced in REQ-01-712:

> For a Note it MUST NOT list a null-field binding that REQ-01-675 presents.

with:

> For a Note it MUST NOT list a null-field binding that REQ-01-675 presents
> for that Note.

Effect: the `related_note` read loses its incoming items; the item shape
and its `direction` member stay, because `source` items remain incoming. The
Note panel drops its incoming list, and on a Note the region lists citing
Notes. No Core 04 criterion tests incoming related-note entries; AC-605 tests
labels only. Design §12.7A needs no change, because it names only the
region's headings. The work that followed the adoption, the Notes case of
W-17, is recorded in section 14.2.

## 6. Gap register

Each gap states what exists now, the remediation, the areas it changes, why,
the long-term benefit, the compatibility or migration impact, the risk of
leaving it, and when it is done. Areas are: specification, contracts, server,
client, tests, documentation.

### 6.1 Specification and governance

#### G-S1. The adopted text is not in the repository history

- **Now:** Fourteen documents under `docs/` are modified and uncommitted. The
  closure tracker is untracked, and Appendix E §E.1.5 and Design §16.6 cite it.
- **Remediation:** Land the documentation set as one change before any
  contract edit (D-1). Run `make lint-markdown` on it. Nothing else belongs in
  that change.
- **Areas:** documentation.
- **Rationale:** Every later change set cites these identifiers. A contract
  change reviewed against uncommitted prose cannot be reviewed for fidelity.
- **Long-term benefit:** One commit separates adoption from implementation, so
  history shows which behavior each implementation change answers.
- **Compatibility and migration:** None. Documentation only.
- **Risk if left:** The adopted text is lost or diverges in a working tree
  while contracts are built against it.
- **Done when:** `git status` shows no change under `docs/`; the cited tracker
  path exists at `HEAD`; `make lint-markdown` passes.

#### G-S2. Three recorded documentation defects

- **Now:** `docs/domain.md` §11.1 writes "Imports and tabular ingest" where §10
  writes "Imports and Tabular Ingest". Appendix F has no requirement row for
  REQ-04-127 or REQ-03-318. Appendices D and G keep a source sentence about
  applying `stub -> canonical` to a selection.
- **Remediation:** One editorial patch on approval (D-6): correct the casing,
  add the two Appendix F rows. Leave the source sentence, because a source
  extract records what the source said and Core 02 REQ-02-274 now governs.
- **Areas:** specification, documentation.
- **Rationale:** The first two are projection errors inside the document set.
  The third is not an error of the extract.
- **Long-term benefit:** Traceability holds for the two requirements whose
  trailers changed in this closure.
- **Compatibility and migration:** None.
- **Risk if left:** A later reader treats the casing as two contexts, or
  cannot trace AC-460 and AC-627 back to their requirements.
- **Done when:** A Core 00 ledger row records the patch; `make lint-markdown`
  passes; the §11.1 context names match §10 exactly.
- **Outcome, 2026-12-03:** Done under D-6. The 98 context cells of §11.1 all
  match a §10 context name. Section F.7 holds rows for REQ-03-318 and
  REQ-04-127. Making the patch showed that these were two of 174 missing
  requirement rows, which is gap G-S4.

#### G-S3. Verification debt carried into this work

- **Now:** Appendix E records AC-623 as partly covered and AC-628 as not
  re-run since the merge review changed.
- **Remediation:** Re-run AC-628 as part of G-F4, since Unit F changes the
  candidate list it tests. Settle AC-623 in Phase 5: name the rows that cover
  it, or record precisely what is uncovered.
- **Areas:** tests, documentation.
- **Rationale:** Unit F changes behavior under an uncovered criterion. Adding
  to merge without re-running its own criterion compounds the debt.
- **Long-term benefit:** The acceptance table in section 10 starts from a
  known state.
- **Compatibility and migration:** None.
- **Risk if left:** A merge regression ships under a criterion nobody ran.
- **Done when:** Section 10 names passing rows for AC-628 and a definite
  state for AC-623, and Appendix E's note is updated in Phase 6.

#### G-S4. Appendix F navigation lags the Core documents

- **Now:** Counted on 2026-12-03 after the D-6 patch. Of the requirements
  declared in Core 00 to Core 04, 172 have no row in F.4 or F.7. Of the
  acceptance criteria in Core 04, 101 have no row in F.5 or F.7. Whole adoption
  batches are missing, for example REQ-01-675 to REQ-01-701, REQ-03-310 to
  REQ-03-317, REQ-04-128 to REQ-04-149, and AC-569 to AC-618.
- **Remediation:** Fill F.4 and F.5 once from the `Profiles` and `Verified by`
  trailers and the `Verifies` lines of the Core documents, with a one-off
  script kept outside the repository (D-8). Leave F.7 as it is. Nothing in
  the build or the tests reads the result.
- **Areas:** documentation.
- **Rationale:** F.4 and F.5 are projections of the trailers. Adding two rows
  at a time leaves the appendix looking complete when it is not.
- **Long-term benefit:** Navigation that is complete as of a stated date, and
  a repeatable way to refresh it at each later adoption.
- **Compatibility and migration:** None. Appendix F is navigation only (F.3).
- **Risk if left:** A reader who finds no row concludes that a requirement
  has no criterion, or that a criterion verifies nothing.
- **Done when:** A count of Core requirements and criteria without an
  Appendix F row is zero; a Core 00 ledger row records the patch;
  `make lint-markdown` passes.
- **Outcome, 2026-12-03:** Done under D-8. F.4 gained 173 rows and F.5 gained
  101; the count of identifiers without a row is zero. Only rows were added:
  no existing line changed. Ten rows say `not stated` because the Core gives no
  complete trailer, and seven criterion rows are built from requirement
  trailers because the criterion has no `Verifies` line (SF-6). Checking the
  rows that already existed showed gap G-S5.
- **Correction, 2026-12-03:** The zero count was wrong. The fill read only
  requirements declared as a bare `**REQ-…**` line. Twenty-five requirements
  declared with a titled header, with a dotted identifier or only in a table
  row still had no row. The D-9 refresh added them.

#### G-S5. Existing Appendix F rows lag their Core sources

- **Now:** Measured on 2026-12-03 after the D-8 fill, against the rows that
  existed before it. Of the requirement rows in F.4 and F.7, 157 disagree with
  the requirement's trailers: 14 in the profiles and 145 in the criteria. Of
  the criterion rows in F.5 and F.7, 92 disagree with the criterion's
  `Verifies` line. The profile rows of F.6 omit requirements adopted since they
  were written, for example 153 that name the base profile, and F.6 has no row
  for `network_flow_activity`.
- **Remediation:** Refresh the existing F.4, F.5 and F.7 cells from the same
  Core sources the fill used, with the same one-off script and the same checks
  (D-9). Confirm the rule F.6 follows before touching it, since a claim row
  also carries prerequisite claims.
- **Areas:** documentation.
- **Rationale:** After the fill every identifier has a row, and a wrong row
  misleads more than a missing one. The rows are projections, so refreshing
  them is mechanical and checkable.
- **Long-term benefit:** One script regenerates the navigation at each later
  adoption, so it stops drifting.
- **Compatibility and migration:** None. Appendix F is navigation only (F.3).
- **Risk if left:** A reader trusts a row that names criteria the requirement
  no longer cites, or misses ones it now cites.
- **Done when:** No F.4, F.5 or F.7 row differs from its Core source; F.6 is
  either refreshed under a confirmed rule or recorded as left; a Core 00
  ledger row records the patch; `make lint-markdown` passes.
- **Outcome, 2026-12-03:** Done under D-9. In place, 252 rows changed: 159 in
  F.4, 84 in F.5, 7 in F.6 and 2 in F.7. F.4 also gained the 25 rows the fill
  missed. Requirement rows gained 181 criterion references and lost 136. Of
  the lost ones, 115 are still named by the criterion's `Verifies` line and so
  remain in F.5 (SF-8). F.6 follows the rule Core 04 §9.0 states, and a
  sentence in F.6 records it. Left as they were: owner-section cells, of which
  33 name a renamed heading, a description or a neighbouring section; three
  F.7 rows that list only the criteria the inspector records added; eleven
  requirement rows and nine criterion rows whose Core source has no trailer
  or no `Verifies` line (SF-6); nine criterion rows that write the same list
  in another notation. A script check after the change found every declared
  requirement and criterion with a row equal to its source.
- **Rules a later refresh follows:** Read four declaration shapes: a bare
  `**REQ-…**` line, a titled `**REQ-… — title**` line, a dotted identifier
  such as REQ-01-151.1, and a table row whose third cell from the end is the
  identifier. A requirement row copies the trailers and writes a criterion run
  of two or more as a range. A criterion row copies the `Verifies` line. The
  row of an aggregate gate lists the requirements tagged with its profile.
  An F.6 row lists the requirements tagged `base` or with its profile, and
  the Base manifest criteria together with its own.

#### G-S6. The claim manifests do not list the new criteria

- **Now:** Found on 2026-12-03 while confirming the F.6 rule. Core 04 §9.0
  defines each claim's Definition of Done as a list of acceptance criteria.
  The lists name 520 of the 650 declared criteria. AC-619 to AC-648 are in no
  list. Under AC-231 a Base claim therefore requires the inspector
  requirements to be implemented and requires none of their criteria to pass.
  The other 100 unlisted criteria predate this work (SF-7).
- **Remediation:** Add AC-619 to AC-648 to the required list of Core 04
  §9.0.1 as an adopted-line change the owner approves (D-10), then regenerate
  the F.6 criteria cells. Report the other 100 to the owner as one separate
  patch, because their profile needs reading criterion by criterion.
- **Areas:** specification, documentation.
- **Rationale:** The manifest is the normative statement of what a claim
  requires. Section 10.2 already demands a passing row for each new
  criterion, so the manifest is the one place that does not ask for them.
- **Long-term benefit:** One list answers what a Base claim requires, and
  Appendix F §F.6 mirrors it.
- **Compatibility and migration:** None at run time. A Base claim made after
  the change must pass 30 more criteria, which this plan already implements.
- **Risk if left:** A Base claim is published as conformant while the
  inspector connections are untested.
- **Done when:** D-10 is answered. If it is accepted, the §9.0.1 list names
  AC-619 to AC-648, F.6 matches it, a Core 00 record exists and
  `make lint-markdown` passes.
- **Outcome, 2026-12-03:** Partly done. The owner accepted D-10 with "Yes, add
  them". Reading each criterion before the change showed that the
  recommendation was too broad: ten of the thirty have a statement that only
  a deployment with an extension profile claimed can exercise. The Base list
  gained the other twenty: AC-619 to AC-623, AC-628, AC-630 to AC-642 and
  AC-648. F.6 is regenerated and matches. Held for the owner: AC-624 to
  AC-627, AC-629 and AC-643 to AC-647.
- **Why the ten are held:** AC-625, AC-626 and AC-643 to AC-647 exercise a
  record-context entry, which renders only when its profile is claimed.
  AC-624 covers the unclaimed state and two states that need a claimed
  profile. AC-627 opens with "With every profile claimed". AC-629 verifies
  only REQ-03-324, which is tagged `import`, and no Base-listed criterion
  verifies only requirements outside the Base selector. Earlier Base-listed
  criteria that touch another profile, such as AC-375 and AC-414, say "When
  the profile is claimed". Core 04 has no manifest for Network Flow.
- **Closed, 2026-12-03:** The owner placed the ten with "Yes, split them".
  AC-624 joined the Base list. AC-625, AC-626 and AC-629 joined the Import
  list. AC-627 and AC-643 to AC-647 stay in no manifest, as the Network Flow
  criteria AC-475 to AC-477 already do; they belong to the separate patch for
  the unlisted criteria (SF-7). F.6 is regenerated and matches both lists.
  Section 10.2 still requires a passing row for each of the thirty.

### 6.2 Contracts and generation

#### G-C1. Inspector membership is authored more than once

- **Now:** A membership row is written in the registry and again in the view
  schema, and the generator fails unless they match. The kind and owner
  vocabularies are written a third time in an OpenAPI owner source.
- **Remediation:** Make the registry the only authored source (SD-1, D-2).
  The generator projects `inspector_config` into each emitted view schema, and
  the authored view schema stops carrying it. This opens the one registry
  major step of D-3: the panel vocabulary gains labels and the registry gains
  the fixed configuration members (section 4.4), and W-06 adds its changes to
  the same step. The emitted artifacts keep `schema_id`
  `cartulary.view_schema_source.v1`, because that identifier names the
  complete view schema: the runtime decodes it and the performance fixture
  refs cite it. The authored files take a distinct identifier,
  `cartulary.view_schema_definition.v1`, for the reduced shape without
  `inspector_config`; it is a different document, not a successor, so no
  second major of one family stays live.
  The generator fails when an OpenAPI vocabulary differs from the registry as
  a set; it does not write into the authored OpenAPI source. The harness
  tools that read authored view-schema files read only fields and identifiers,
  not inspector membership, so they keep reading the authored files and
  validate them against the definition schema. Do this before adding
  any row, and prove that every emitted view schema and the client projection
  are byte-identical.
- **Areas:** contracts, tests.
- **Rationale:** This closure adds more than thirty membership rows. Writing
  each twice doubles the edit and makes the validator the only thing between a
  typing slip and a wrong configuration. Core 01 §7.4.1A already says no
  surface declares its own order.
- **Long-term benefit:** A later unit is one registry row. The exact-match
  validator and its failure mode disappear.
- **Compatibility and migration:** The authored files lose one member and
  take the definition identifier above. Emitted view schemas, the discovery
  response and the client projection do not change by one byte. The header
  digest of `evidence-inspector-contract.ts` changes once because the
  authored Timeline bytes change, and the performance fixture
  `source_contract_digest` values change once because their source refs name
  the definition identifier. No runtime migration.
- **Risk if left:** Every later unit pays the double edit. Drift is caught
  only at generation, and a reviewer must compare two files to see a change.
- **Done when:** No authored view schema contains `inspector_config`;
  `make generate` succeeds; `make source-check CHECK=generated` and
  `CHECK=schema` pass; a byte comparison of the emitted view schemas and the
  generated client projection against the Phase 0 baseline shows no
  difference; the only other generated differences are the two digest
  consumers named above and the Extensions generator-provenance digests.

#### G-C2. The record-context entry shape is `v1`

- **Now:** The typed entry has `seed` and `destination` with one kind each
  and no `eligibility` member.
- **Remediation:** Replace the shape in place (SD-3, D-3): `seed` kinds
  `selected_record_id` and `selected_field_value`; `eligibility` kinds
  `always` and `field_in` with 1 to 16 values; `destination` kinds
  `incident_control` and `extension_workspace`. Give the Import row
  `eligibility: { kind: always }`. Add the generator failures REQ-01-711
  lists: a kind outside the table, a seed field outside the closed list or not
  a scalar string field of every source schema, an eligibility field without a
  closed token set or a value outside it, a workspace key no
  `incident_workspace` contribution of the profile declares, an entry target
  absent from the owner's typed declaration, and a `selected_record_id` seed
  to a destination that admits no record identifier. Update the TypeScript
  types in `packages/view-contracts/src/types.ts` and the projection in the
  same change.
- **Areas:** contracts, tests.
- **Rationale:** The shape is the extension point for every later profile
  entry. Rules the generator enforces cannot be forgotten by the next row.
- **Long-term benefit:** A new entry is a row plus an owner declaration. No
  Extensions contribution kind, digest or discovery change is involved.
- **Compatibility and migration:** One schema major step, shared with G-C1,
  with every consumer moved in the same change. No alias. No emitted
  `inspector_config_v1`, owner fragment or descriptor digest changes (AC-642).
  The comparison is member by member, because the Extensions artifact's
  generator-provenance digests change with any producer-source edit (section
  4.4).
- **Risk if left:** Unit K cannot be expressed. A hand-written exception for
  Network Flow would become the pattern for the next profile.
- **Done when:** One generator test per failure class fails generation
  (AC-641); the byte comparison of emitted configurations, owner fragments and
  descriptor digests against the Phase 0 baseline shows no difference
  (AC-642); no reference to the old shape remains (`git grep`).

#### G-C3. Closed vocabularies the generator needs have no typed owner

- **Now:** The indicator-type token set has five copies (section 4.4),
  including a hand-written Go list. The seed field key list
  (`indicator.normalized_value`) and the control key list
  (`committed_sources`) exist only in prose.
- **Remediation:** Give each vocabulary one typed home (SD-7, D-5). The
  Indicators owner declares the indicator-type token set once, as a contract
  family under `contracts/indicators/`. The generator emits the Go list from
  it (the hand-written list is deleted) and derives the TypeScript token list
  from it. It reads the set for the eligibility rule and fails when the bundle
  schema or the OpenAPI enum differs, or when a reference-pack algorithm names
  a type outside the set. The registry declares the seed field keys and
  control keys as closed lists beside the entries.
- **Areas:** contracts, tests. Specification feedback SF-1.
- **Rationale:** A generator rule needs a typed fact. Reading the set from a
  bundle schema would couple the inspector to portability.
- **Long-term benefit:** One edit changes the token set everywhere, and the
  generator proves the three uses agree.
- **Compatibility and migration:** No wire change. The view field keeps its
  read kind and filter operators.
- **Risk if left:** The eligibility rule of AC-641 cannot be enforced, or it
  is enforced against a copy that drifts.
- **Done when:** The generator fails for an eligibility value outside the
  set, and fails when the bundle schema or OpenAPI enum differs from the
  typed set; no hand-written copy of the set remains in Go or TypeScript
  (`git grep`).

#### G-C4. Registry rows for Units D, E, G and H are missing

- **Now:** See section 4.1.
- **Remediation:** After G-C1, add to the registry only:
  - Unit D: route kind `record_references`, owner `record_references_route`,
    key `relationships.referenced_by` on all 17 surfaces.
  - Unit E: `create_related.evidence` on Hosts, Identities and Task Requests;
    on all four anchor surfaces one seed binding with `target_input_key`
    `evidence.anchor_record_id` and source `selected_record_id`; the two added
    disabled conditions `row_version_changed` and `record_deleted`;
    `surface_pivot.evidence` on Task Requests.
  - Unit G: a Decisions binding of `create_related.task_request` seeding
    `task.decision_record_id`; Hosts, Identities and Task Requests bindings of
    `create_related.decision` seeding `decision.affected_record_ids`;
    `create_related.decision` on Task Requests; `surface_pivot.task_requests`
    on Decisions; coordination bindings for Communications Log to Handoff,
    Handoff to Lesson, and Status Review to Lesson.
  - Unit H: `create_related.finding` last in the create key order, on
    Timeline, Evidence, Indicators, Assessments and Investigative Queries,
    seeding `finding.supporting_refs`.

  Take every row from Core 01 Tables 7.4.1A-M, -S, -V and -P and the key
  table. Each unit's rows land with that unit's server and client work
  (section 8), so no emitted configuration offers a command that cannot run.
- **Areas:** contracts.
- **Rationale:** The registry is the projection of §7.4.1A. Emitted order
  follows the key table, so the rows must be placed, not appended.
- **Long-term benefit:** The seventeen surfaces offer exactly what the
  adopted tables say, and the tables are the review checklist.
- **Compatibility and migration:** Emitted configurations gain keys. Server
  and browser assets ship together, so no client meets an unknown key.
- **Risk if left:** REQ-03-256 is unmet: the analyst cannot create each
  related record the registry declares.
- **Done when:** A generator-level comparison of emitted membership against a
  typed expectation derived from the registry passes; the per-surface create
  counts equal Table 7.4.1A-M (Timeline 9, Hosts 5, Identities 5, Evidence 4,
  Notes 2, Indicators 3, Assessments 4, Task Requests 5, Decisions 3, Parties
  0, Communications Log 3, Handoff 3, Status Review 3, Lesson 1, Findings 2,
  Investigative Queries 2, Forensic Keywords 1).

#### G-C5. The Evidence create contract has no anchor input

- **Now:** One create input. The receipt has no anchor members.
- **Remediation:** Declare `evidence.anchor_record_id`
  (`same_incident_record_ref_v1`, optional, nullable) in the Evidence view's
  `create_inputs`. Add the request member and the receipt members
  `anchor_record_id`, `link_type` and nullable `field_key` to the workbook
  OpenAPI owner source. Add the fingerprinted change-set entries.
- **Areas:** contracts.
- **Rationale:** REQ-01-713 makes the anchor a create-only input, never a
  field or a patch target. The create-input descriptor is the existing typed
  form for exactly that.
- **Long-term benefit:** The anchor matrix can widen later by registry rows
  and a server matrix entry, with no new input.
- **Compatibility and migration:** Additive. A request that omits the input
  keeps its previous request hash, so stored replay identities stay valid.
- **Risk if left:** The server cannot admit the input, and the client keeps
  two writes.
- **Done when:** `make generate` and `make openapi-compatibility-check` pass;
  `make source-check CHECK=schema` passes before and after generation.

#### G-C6. The optional-surface omission rule is not in the generator

- **Now:** A required surface may not omit a declared group. Findings is
  always present, so the exception has never been exercised.
- **Remediation:** Define "implemented" as "present in the view-schema index"
  and add no runtime switch. The generator omits a `view_row_create` group
  whose target schema is a standardized optional surface absent from the
  index, on every surface, and still fails for any other omission. Test it
  with a generator fixture that removes Findings.
- **Areas:** contracts, tests. Specification feedback SF-2.
- **Rationale:** The rule is a build-time property of a distribution. A
  runtime flag would create a state no deployment uses and every test must
  cover.
- **Long-term benefit:** A distribution without an optional surface is one
  index edit, and the dependent commands disappear with it.
- **Compatibility and migration:** None for this repository, which implements
  all three optional surfaces.
- **Risk if left:** The second clause of AC-638 has no proof, and a
  distribution without Findings fails generation or emits a dead command.
- **Done when:** The fixture without Findings generates, and no emitted
  configuration in it contains `create_related.finding` (AC-638).

#### G-C7. The coordination matrix has no typed owner

- **Now:** Twelve pairs in Go; the same twelve as registry bindings, with
  nothing that compares them.
- **Remediation:** Author the matrix once as typed data owned by the
  Artifacts module (SD-7), in its own file beside the Artifacts source
  catalog, at 12 pairs in Phase 1 and 15 in Phase 3. The server validates
  against the generated Go form. The generator fails when the registry's
  coordination bindings differ from it.
- **Areas:** contracts, server, tests.
- **Rationale:** REQ-01-674 states one matrix. Two hand-written copies in two
  languages will disagree at some later unit.
- **Long-term benefit:** Widening the matrix is one data edit, proven
  consistent at generation.
- **Compatibility and migration:** Three pairs that the server rejects today
  are accepted. No stored data changes.
- **Risk if left:** The inspector offers a pair the server rejects, or the
  reverse.
- **Done when:** The Go table is deleted; generation fails on a deliberately
  mismatched binding; AC-637 passes for all 15 pairs and for one rejected
  pair per source type.

#### G-C8. The reference read has no public contract

- **Now:** No path, operation, schema or client binding.
- **Remediation:** Add `GET /api/v1/records/{record_id}/references`
  (`listRecordReferences`) to the workbook OpenAPI owner source, beside the
  Note associations operation, with query members `direction`, `limit` and
  `cursor_token` only, the item shape of REQ-01-712, and the concealed `404
  incident_not_found`. Register it in the release change set (additive and
  security sensitive) and the protocol operation list.
- **Areas:** contracts.
- **Rationale:** REQ-01-712 splits the work: Links owns the read, and the
  workbook composes it and supplies labels. The public operation therefore
  sits with the composer, as the Note associations operation does, and the
  membership and ordering rules sit in Links (G-B1).
- **Long-term benefit:** Both link reads follow one placement rule, so the
  next one has an obvious home.
- **Compatibility and migration:** Additive route. No existing operation
  changes.
- **Risk if left:** The read cannot be generated, validated or called.
- **Done when:** `make generate` and `make openapi-compatibility-check` pass,
  and the generated operation catalog contains `listRecordReferences`.

### 6.3 Server

#### G-B1. The reference read is not implemented

- **Now:** No handler. The one paged link read covers one link type and
  null-field links.
- **Remediation:** Add one Links-owned store read, and one workbook route
  that composes it and supplies each item's `view_schema_id` and
  `display_text`, wired in an assembly package. Membership: active links of
  the six types `references_record`, `supported_by`, `references_artifact`,
  `attached_evidence`, `derived_from` and `supersedes`; incoming with any
  field key; outgoing with a null field key only; for a Note, without the
  bindings REQ-01-675 presents. Order: link creation time descending, then
  link identity descending. Keyset cursor bound to actor, incident, record,
  direction, ordering and effective limit; default 100, maximum 500. Each page
  reauthorizes. A soft-deleted counterpart is never listed, and a counterpart
  with no base surface is listed without a `view_schema_id`. Admission is any
  incident role in any lifecycle state (REQ-04-172); `deployment_admin` alone
  grants nothing. An absent, soft-deleted, merged-away or foreign subject, and
  a non-member caller, receive byte-identical responses.
- **Areas:** server, tests.
- **Rationale:** REQ-02-171 requires "linked from" affordances to derive from
  directed links. One read in the owning module serves every surface with no
  per-surface code (SD-6).
- **Long-term benefit:** Any later link type joins by one membership edit.
  The concealment and paging behavior is tested once.
- **Compatibility and migration:** New read. It persists nothing and rewrites
  no link data.
- **Risk if left:** Inbound references stay invisible, and each surface
  grows its own partial answer.
- **Done when:** AC-630 and AC-631 pass as Links integration rows, including
  a byte comparison of the five concealed cases and a survivor listing after a
  merge; a cursor from one actor, record or direction is rejected for another.

#### G-B2. Paging cost of incoming references is unmeasured

- **Now:** Existing paging indexes are partitioned by link type and limited
  to null-field links. A general lookup index on incident and destination
  exists.
- **Remediation:** Measure first. Build a fixture with one heavily cited
  record and read the plan with `EXPLAIN (ANALYZE, BUFFERS)` through a harness
  row, following `related_record_plan_test.go`. Add the one index REQ-01-712
  permits only if the measurement shows a need, and only after the owner
  authorizes that migration (D-4).
- **Areas:** server, tests.
- **Rationale:** The region is defined for small sets. An index on a hot
  table costs every link write, so it needs evidence.
- **Long-term benefit:** The decision is recorded with its measurement, and a
  plan test guards it.
- **Compatibility and migration:** None without the index. With it, one
  additive migration and no data rewrite.
- **Risk if left:** A heavily cited record makes the read slow, or an
  unneeded index slows link writes.
- **Done when:** The plan row passes and names an index condition keyed by
  the subject; the measurement and the D-4 outcome are recorded in section 14.

#### G-B3. A fresh link to a merged Host or Identity is accepted

- **Now:** Endpoint validation checks only that the record is live and in the
  incident. The failure it returns is untyped.
- **Remediation:** Enforce the rule at the Links command boundary for every
  fresh link addition, through one Links-declared port that reports whether a
  Host or Identity is merged, implemented by an assembly adapter over the
  entity state columns. Both endpoint validators consult it
  (`validateActiveLinkEndpointsTx` and `validateCollectionTargetRecordsTx`),
  and every Links store construction receives it through one constructor.
  Replace the unexported invalid-link error with an exported typed error
  naming the endpoint role, which each caller maps to field-scoped
  `invalid_value` at its existing mapping site. Leave the merge transaction's
  own effects, repointing, rollback, restore and portability import outside
  the rule: they are not fresh additions, and none of them passes through the
  two validators (section 4.4).
- **Areas:** server, tests.
- **Rationale:** REQ-02-273 states the rule once. Mention resolve and the
  Timeline entity port each enforce their own copy today; the link store is
  the single place every remaining path passes.
- **Long-term benefit:** No later link-writing feature can attach a record to
  a merged entity by omission.
- **Compatibility and migration:** A request that succeeds today fails with
  `invalid_value`. Existing links to merged entities were repointed at merge
  time and need no migration.
- **Risk if left:** New links point at a record every read treats as gone, so
  they are invisible and never repointed.
- **Done when:** The fresh-link clause of AC-631 passes for each link-writing
  path (record link command, collection addition, coordination source,
  evidence anchor); merge, rollback, restore and bundle import rows still
  pass.

#### G-B4. Evidence create cannot attach to an anchor

- **Now:** Evidence create writes Evidence only. The client adds the Timeline
  link with a second request.
- **Remediation:** Implement REQ-01-713 in the Evidence create transaction.
  Validate the anchor inside the transaction as active, visible, unmerged, in
  the route incident and within the matrix (Timeline, Hosts, Identities, Task
  Requests). Create exactly one `attached_evidence` link from the anchor to
  the Evidence with provenance `manual`. For a Timeline anchor, perform the
  addition through Timeline's own collection path so that the row version
  advances exactly once and a `record_changed` is published; for other
  anchors leave the anchor's row version unchanged. Return the three receipt
  members. Include the anchor input in request comparison, distinguishing
  omission, explicit null and an identifier. A rejected transaction leaves no
  Evidence, link, custody event or blob association. Reach Links and Timeline
  through assembly adapters, following the mention-resolve precedent for lock
  order. Timeline has no entry for another owner's addition (section 4.4), so
  Timeline gains one owned function that runs its existing collection path,
  advances the row version once and publishes the change.
- **Areas:** server, tests.
- **Rationale:** Two writes can leave Evidence that nothing points to. One
  transaction removes that state instead of explaining it to the user (SD-4).
- **Long-term benefit:** Evidence can be requested from any anchor surface
  with the same guarantees, and the partial-success state stops existing.
- **Compatibility and migration:** Additive input. A request without it is
  unchanged, including its hash. No data migration.
- **Risk if left:** Orphaned Evidence after a failed second write; Hosts,
  Identities and Task Requests cannot request evidence at all.
- **Done when:** AC-633 and AC-634 pass as integration rows: one change set,
  membership in `timeline.attached_evidence_ids`, Timeline version advanced by
  exactly one, Host version unchanged, each invalid anchor class rejected with
  nothing left behind, replay returning the original receipt, and a concurrent
  Timeline edit neither deadlocking nor losing the addition.

#### G-B5. Conformance for rules that need no code change

- **Now:** The server already creates every Host and Identity as `stub`,
  never writes `canonical`, accepts `canonical` on import, admits the
  corrective lifecycle edit, and fails access closed on inconsistent Evidence.
  The fields `task.decision_record_id`, `decision.affected_record_ids` and
  `finding.supporting_refs` are expected to be create-writable.
- **Remediation:** Add conformance rows and change code only where a row
  fails: resolution, merge and candidate results identical for a `stub` and a
  `canonical` fixture (AC-640); inconsistent Evidence fails preview and
  download, and a lifecycle edit that satisfies the bridge restores access
  (AC-639); the three seeded fields accept a same-incident reference at create
  and leave the source record's fields and row version unchanged (AC-636,
  AC-638).
- **Areas:** tests; server only on failure.
- **Rationale:** REQ-02-274 forbids any rule from distinguishing the two
  states. That is only true while a test says so.
- **Long-term benefit:** A later change that reads `canonical` fails a named
  test instead of silently giving the state meaning.
- **Compatibility and migration:** None.
- **Risk if left:** Behavior the specification now relies on is unguarded.
- **Done when:** The rows exist in the owning families and pass.

### 6.4 Client

#### G-F1. The client keeps its own key tables

- **Now:** A literal table maps create keys to a target and a flow. A second
  map repeats route kinds and owners. Seeded field keys are named in code.
- **Remediation:** Delete the tables (SD-2). Resolve the target schema from
  the binding. Choose the create flow from typed facts, in this order: route
  owner `record_linked_note_create_route` runs the linked Note flow; a target
  that declares `coordination.source_record_id` runs the coordination flow; a
  binding that seeds `evidence.anchor_record_id` runs the anchored Evidence
  flow; a target schema with a dedicated authoring owner (Assessments) runs
  that owner; any other binding runs the ordinary contextual create with its
  declared seed bindings. Which surfaces offer a flow comes from registry
  membership, never from a client surface list. Seed fields come only from
  `seed_bindings`. Add an architecture rule that no `create_related.` or
  `surface_pivot.` key literal, including a template-literal prefix, appears
  outside generated code and tests.
- **Areas:** client, tests.
- **Rationale:** Units G and H are registry rows. With a client table they
  are also code changes in three files, and a variant such as the Decisions
  seed cannot be expressed at all.
- **Long-term benefit:** A later create command or seed variant ships with no
  client code.
- **Compatibility and migration:** Internal. Rendered commands are unchanged
  until rows are added.
- **Risk if left:** The client silently ignores a declared variant and seeds
  the generic field, which is the defect Unit G exists to remove.
- **Done when:** The architecture rule passes; the resolver's tests take
  their expectations from the generated registry (SD-9); AC-636 passes in the
  browser for a task created from a Decision.

#### G-F2. The Referenced by region does not exist

- **Now:** Three Relationships implementations, none with the region.
- **Remediation:** Build one region component and one read controller,
  mounted by the shared declared-panel list for the key
  `relationships.referenced_by`. Behavior is REQ-03-325 and Design §12.7A:
  collapsed by default; expanding is the request; a new subject is read after
  selection is stable for 250 ms; a retarget, collapse or close aborts the
  read and a late response is discarded; `limit=25`, at most 100 items kept
  per subject, next page on activation; no count, attention mark, automatic
  retry or subscription; stale with `Refresh` after a `record_changed` for
  the subject or an accepted create whose receipt names it as source or
  anchor; results never take focus; the scope sentence names the Show related
  commands; an item without a `view_schema_id` is unavailable; each item opens
  through `relationships.open_record` and pushes one Return origin; the region
  is unavailable for a soft-deleted record and available in a closed incident;
  expansion state lives in memory. Register one Inspect command. For SF-4 the
  owner chose on 2026-12-03 that the region owns incoming references on every
  surface, and adopted the REQ-01-675 amendment on 2026-12-04: the
  `related_note` read lists outgoing references only, the Note association
  panel has no incoming `Referenced by` list, and the region on a Note lists
  the Notes that cite it.
- **Areas:** client, tests, specification, and server (the Artifacts
  `related_note` read).
- **Rationale:** One component gives all seventeen surfaces the same read
  discipline. The request rules are what keep the capture path free of cost.
  One incoming list per surface removes the two lists under one heading.
- **Long-term benefit:** Relationship reads have one place for abort, paging
  and staleness rules, and incoming references have one owner.
- **Compatibility and migration:** New region. Since the SF-4 adoption the
  `related_note` read returns no incoming items; the packaged client ships
  with the server, so no client reads them.
- **Risk if left:** The server read has no consumer, or each feature adds its
  own region with its own request behavior.
- **Done when:** AC-632 passes: zero reference requests across twenty
  selection changes while collapsed, abort on retarget, no late render, and
  both AC-627 timing predicates with the region expanded. Accessibility rows
  cover keyboard access and the absence of counts.

#### G-F3. Evidence from a record takes two requests

- **Now:** Create, then patch, with a visible partial-success state.
- **Remediation:** One anchored Evidence create owner for Timeline, Hosts,
  Identities and Task Requests (SD-4). Show the anchor by label and surface
  before submission and let the analyst clear it. Label the commit `Create
  evidence and link` with an anchor and `Create evidence` without. Issue one
  write. Keep the original record selected. Follow REQ-03-258 for retention
  and replay. Verify the receipt's anchor members. Delete the two-request
  transport and the "Timeline link incomplete" state and its recovery
  messages.
- **Areas:** client, tests.
- **Rationale:** The partial state exists only because the client composes
  two writes. With the server transaction it has no cause.
- **Long-term benefit:** One create owner for every anchor surface, and one
  fewer recovery path to maintain and test.
- **Compatibility and migration:** No fallback to the old path. Inline
  Evidence creation in the Evidence grid is unchanged and sends no anchor.
- **Risk if left:** The orphan state survives in the client even after the
  server can prevent it.
- **Done when:** A browser row on each of the four surfaces observes exactly
  one write; no reference to the removed transport or message remains;
  `timeline-related-evidence.spec.ts` is rewritten to the one-request
  behavior.

#### G-F4. Merge lists only the rows the surface has loaded

- **Now:** Candidates are the loaded rows, and merge is unavailable below two
  loaded rows.
- **Remediation:** Use the paged, searchable entity-candidates read for the
  selected record's entity type (SD-5). Omit the selected record. Read the
  chosen candidate's current row once through the locator on its base surface
  with no filter. A candidate the locator reports unavailable cannot be
  chosen. Remove the loaded-row source and the row-count gate. For SF-3 the
  owner chose on 2026-12-03 that `merge_target_unavailable` is the flow's
  submit gate, set while no choosable second record is selected; the command
  row is never disabled by it. The Core 01 clarification was adopted on
  2026-12-04. The candidate reader moves out of the Timeline adapter into a
  shared workbook adapter that both consumers import.
- **Areas:** client, tests.
- **Rationale:** A duplicate hidden by the working filter is the common case
  for a merge, and it is exactly the one the current list cannot show.
- **Long-term benefit:** Merge no longer depends on grid state, so paging or
  virtualization changes cannot affect it.
- **Compatibility and migration:** None on the wire. The route already
  exists.
- **Risk if left:** Analysts clear their filter to merge, or believe no
  duplicate exists.
- **Done when:** AC-635 passes with the duplicate filtered out of the working
  query; AC-628 is re-run and passes (G-S3).

#### G-F5. New commands, pivots and the corrective edit are not rendered

- **Now:** The rows are absent, so nothing renders.
- **Remediation:** After G-F1 the create commands and pivots of Units G and H
  render from the registry with no code. Verify each in the browser: the
  three new coordination pairs, `create_related.finding` on five surfaces,
  the two new pivots with their related-record filter and Return trail. In
  the Evidence section, show the inconsistent state and name the lifecycle
  edit that corrects it (REQ-03-327); add no repair command. Confirm that
  each new key contributes its Commands descriptor in the right family.
- **Areas:** client, tests.
- **Rationale:** These are the visible result of the closure. Verifying them
  as registry consequences also proves G-F1.
- **Long-term benefit:** The same verification pattern covers later rows.
- **Compatibility and migration:** None.
- **Risk if left:** Declared commands that render wrongly or not at all.
- **Done when:** Browser rows for AC-636, AC-638 and AC-639 pass.

#### G-F6. The `Coordination` sub-group is not rendered

- **Now:** The create related group renders a flat list.
- **Remediation:** In the group renderer, when the create related group
  holds more than six rows and the rows whose target is a coordination target
  are contiguous in declared order, render them as one nested named group
  under the sub-heading `Coordination`, at their declared position. Identify
  a coordination target by the typed fact of G-F1, not by key. Otherwise
  render no sub-group. The group-level explanation and disabled-reason rules
  stay on the whole group.
- **Areas:** client, tests.
- **Rationale:** Design §12.7A allows only a label on a contiguous run its
  owner already names. Deriving the run from typed facts keeps the rule true
  when the matrix changes.
- **Long-term benefit:** The sub-group appears or disappears with the data,
  and no surface is special-cased.
- **Compatibility and migration:** Presentation only. Only Timeline crosses
  the threshold today.
- **Risk if left:** Timeline shows nine undifferentiated create commands.
- **Done when:** Rows prove declared order is unchanged, the layout holds at
  320 CSS px and with enlarged text, and assistive technology announces the
  row after the sub-group outside it.

#### G-F7. Record-context entries implement only the Import shape

- **Now:** Eligibility uses role, closed state, route availability and
  destination presence. One seed kind and one destination kind.
- **Remediation:** Implement REQ-01-711 and REQ-03-321 for the `v2` shape:
  the `field_in` predicate on the current view row; the field-value rule
  (absent, null, not a string, longer than 256 UTF-8 bytes, or containing a
  control character makes the entry ineligible; no trimming or
  normalization); the renderable workspace set for an `extension_workspace`
  destination; omission of any kind, control key or entry target the client
  does not implement. Evaluating or rendering an entry issues no request. The
  destination receives exactly `{ record_id }` or `{ entry_target, value }`.
  Carry the seed in one in-memory hand-off object bound to its incident and
  consumed once (SD-10). On failure push no Return origin; on Return restore
  surface, record, query and scroll.
- **Areas:** client, tests.
- **Rationale:** Keeping the seed out of navigation intent makes the "never
  in a URL, history state or storage" rule a property of the design instead of
  a list of writers to audit.
- **Long-term benefit:** A later profile entry needs a destination adapter
  and nothing in the inspector.
- **Compatibility and migration:** The Import entry behaves as before.
- **Risk if left:** An indicator value reaches browser history, or the
  entry probes a profile route while rendering.
- **Done when:** AC-643, AC-644 and AC-647 pass, including a check of the
  URL, history state and web storage after activation.

#### G-F8. No conformance test for the egress prohibition

- **Now:** No test asserts REQ-04-173. No client code is known to violate it.
- **Remediation:** Add a browser row that opens Record and Commands on a
  fixture record of every surface with request interception, and fails on any
  request outside the application origin or any anchor, form, image or frame
  whose third-party URL contains a fixture value.
- **Areas:** tests.
- **Rationale:** The prohibition is a negative. It holds only while a test
  watches for the first violation.
- **Long-term benefit:** An enrichment shortcut added later fails a named
  row.
- **Compatibility and migration:** None.
- **Risk if left:** A quick link to an external lookup leaks indicators, the
  failure the research reports describe in comparable tools.
- **Done when:** AC-648 passes across all seventeen surfaces.

### 6.5 Network Flow owner

#### G-N1. No typed entry-target declaration and no registry row

- **Now:** The file NF-REQ-054g names does not exist. The registry has no
  Network Flow row.
- **Remediation:** Author `contracts/network-flow/workspace-entry-targets.v1.json`
  with its schema: one item naming entry target `network_flow.endpoint_ip`,
  the Table 13-D field key and the operator `eq`. Do not list it in the
  Network Flow contract index or the Extensions owner fragment. The
  record-context generator reads it. Then add the registry row
  `network_flow_activity` / `flows_for_ip_indicator`: source Indicators, seed
  `selected_field_value` of `indicator.normalized_value`, eligibility
  `field_in` on `indicator.indicator_type` with `ipv4_addr` and `ipv6_addr`,
  destination `extension_workspace` `network_analysis` with that entry
  target, label `Open in Network Analysis`.
- **Areas:** contracts, tests.
- **Rationale:** Core stores the entry target as an opaque token. The owner's
  typed declaration is what lets the generator admit the row without Core
  learning Network Flow's field names.
- **Long-term benefit:** A second entry target is one declaration item and
  one registry row.
- **Compatibility and migration:** Contract major 10 and state 7 are
  unchanged. The exact key set of the contract index is unchanged. No
  Extensions descriptor, owner-fragment, binding or generated-schema digest
  changes (sections 4.1 and 4.4).
- **Risk if left:** Unit K has no typed basis, and the generator rule for
  entry targets has nothing to check.
- **Done when:** Generation fails when the entry target is removed from the
  declaration; the Extensions descriptor, owner-fragment, binding and
  generated-schema digests equal the Phase 0 baseline member by member;
  `make source-check CHECK=schema` passes.

#### G-N2. No seeded-result grid schema

- **Now:** Three grid schemas. The contributors grid already takes its
  columns from the accepted-rows grid and groups by table.
- **Remediation:** Add `network_flow.seeded_rows.v1` to the presentation
  registry: resource kind `network_flow_row`, grouping
  `network_flow_table_id`, server order only, columns from the accepted-rows
  grid. Update the closed identifier list in the shape check and regenerate.
  SF-5 was settled from the text on 2026-12-03: the item uses only members the
  contributors grid already uses, so the document shape and its identifier
  `cartulary.network_flow.presentation.v3` do not change.
- **Areas:** contracts, tests.
- **Rationale:** NF-REQ-054b requires seeded results through the shared grid
  adapter under their own identifier, so their session layout does not alter
  the accepted-rows layout.
- **Long-term benefit:** Seeded and contributor grids share one rendering
  rule, expressed as data.
- **Compatibility and migration:** No wire schema changes. The generated
  presentation module gains one entry.
- **Risk if left:** Seeded results reuse a grid whose layout state and
  grouping rule differ, breaking NF-REQ-054d and NF-REQ-054e.
- **Done when:** `make generate`, `make source-check CHECK=generated` and
  `CHECK=schema` pass, and the generated presentation module contains the
  identifier.

#### G-N3. The workspace accepts no seed and has no cross-table rows client

- **Now:** No seed mechanism. The client calls only the per-table query. One
  layout branch tests a grid identifier.
- **Remediation:** Implement NF-REQ-054g in the workspace.
  - Accept at most one `{ entry_target, value }` from the shell's hand-off
    object. Validate the target against the generated declaration and the
    value against the field's `eq` contract.
  - An invalid seed gives an unseeded fresh load, one non-blocking notice,
    and no request that carries the value.
  - A valid seed resets the working query and applies one ordinary removable
    filter in the filter region. A seed selects no table.
  - Add a client for `nf.rows.query`. Issue it with `all_active_tables`, the
    one filter, and sort `network_flow_table_id` ascending. The server limits
    `all_active_tables` too (section 4.4), so when the active tables exceed
    the effective selected-table limit, use `selected_tables` with the first
    that many in workspace order, state the scope covered, and offer the
    remaining tables as further scopes. If no existing client source exposes
    the effective limit, stop and report it under section 5.1.
  - Load a further page only on explicit action. Never present an empty
    table or scope as absence of flows.
  - With no active table, show the NF-REQ-050 empty state and discard the
    seed.
  - Start no graph query, indicator link or selection.
  - Render through the shared grid adapter with the seeded-rows schema, and
    replace the identifier branch in the layout hook with the registry facts
    (SD-8).
- **Areas:** client, tests; server tests for the exact seeded request.
- **Rationale:** The workspace owns its arrival state. It receives a value
  and a token and nothing about the workbook, which keeps the two subsystems
  independent.
- **Long-term benefit:** Any later entry target reuses the same arrival path.
  The cross-table rows client is also the base for later all-table views.
- **Compatibility and migration:** No route, member, error code or closed
  token is added. The unseeded workspace behaves as before.
- **Risk if left:** The entry opens an unfiltered workspace, or shows only
  the first table and reads as "no flows".
- **Done when:** AC-645, AC-646 and NF-AC-128 pass, including a fixture with
  more active tables than the limit and a match only in the second table; a
  server row proves the exact seeded request; no request carries a discarded
  value.

### 6.6 Verification

#### G-V1. Tests pin lists and counts that the registry already states

- **Now:** Registry, view-schema and inspector tests hold expected key lists.
- **Remediation:** Before adding rows, change those tests to derive expected
  keys, membership and order from the generated registry (SD-9). Keep
  explicit fixtures for behavior, and keep a number only where the adopted
  text states it (the 15 pairs, the Table 7.4.1A-M counts in one
  generator-level check).
- **Areas:** tests.
- **Rationale:** A test that restates the registry proves the test was
  edited. It adds review noise to every unit and catches nothing.
- **Long-term benefit:** Adding a row changes one file and no test.
- **Compatibility and migration:** None.
- **Risk if left:** Each unit carries a block of mechanical test edits that
  hides the behavioral ones.
- **Done when:** Adding a throwaway registry row in a local experiment
  requires no test edit outside the one counts check.

#### G-V2. The new criteria have no rows

- **Now:** No row verifies AC-630 to AC-648 or NF-AC-128.
- **Remediation:** Add rows to the owning families as each unit lands
  (section 10), run `make generate` after each catalog edit, and confirm with
  `make source-check CHECK=catalog`. Record the row identifiers in section 10.
  The criterion-to-row map stays in this tracker; no test or tool reads the
  criteria text.
- **Areas:** tests.
- **Rationale:** Rows are the evidence. The map is a human record because
  verification inputs must not depend on specification prose.
- **Long-term benefit:** Each criterion has named, selectable evidence.
- **Compatibility and migration:** None.
- **Risk if left:** Behavior ships with no selectable proof.
- **Done when:** Every row of section 10 names at least one passing row.

#### G-V3. Performance and visual evidence

- **Now:** The AC-627 contract measures record open and typing without the
  region. Inspector goldens predate the region, the sub-group and the seeded
  arrival.
- **Remediation:** Add the region-expanded variant of both AC-627 scenarios
  to the performance contract and its measurement spec. Add goldens for the
  region collapsed and expanded, the sub-group at 320 CSS px, and the seeded
  Network Analysis arrival, following the visual golden maintenance guide.
  Update only goldens whose pixels this work changes.
- **Areas:** tests, contracts (performance contract).
- **Rationale:** AC-632 requires the timing predicates to hold with the
  region expanded. That needs its own measured scenario, since the collapsed
  case issues no request.
- **Long-term benefit:** The capture-path budget is measured with the
  feature on.
- **Compatibility and migration:** None.
- **Risk if left:** The one place this closure can slow record open is
  unmeasured.
- **Done when:** The measurement rows pass on a host with no other harness
  run active; the visual suite passes with the new goldens.

### 6.7 Documentation and handoff

#### G-D1. Module and user documentation lag the implementation

- **Now:** The inspector and Network Flow client READMEs list today's files.
  No guide describes the region, anchored Evidence or the Network Analysis
  entry.
- **Remediation:** In Phase 6, update the two client READMEs, any module
  README whose file table changed, and Appendix E's verification-debt note.
  Record the final state in both trackers. Archive the trackers on the
  owner's instruction, as earlier trackers were.
- **Areas:** documentation.
- **Rationale:** The READMEs are the map new contributors use. Documentation
  written after the code describes what was built.
- **Long-term benefit:** The next closure starts from accurate maps.
- **Compatibility and migration:** None.
- **Risk if left:** The READMEs point at deleted files such as the
  two-request transport.
- **Done when:** `make lint-markdown` passes; no README names a deleted file
  (`git grep`).

## 7. Workstreams

| ID | Workstream | Owns gaps | Depends on | Main risk | Exit criteria |
| --- | --- | --- | --- | --- | --- |
| WS-S | Specification and governance | G-S1 to G-S6; decisions D-1 to D-10; feedback SF-1 to SF-9 | Owner answers | Work starts against prose that is not in history | Documentation landed; every decision answered; every SF item answered or reported |
| WS-C | Contracts and generation | G-C1 to G-C8 | WS-S | A structural change re-keys most verification units and hides a behavioral diff | Generation and source checks pass; baseline byte comparisons hold |
| WS-B | Server | G-B1 to G-B5 | WS-C per unit | Cross-owner transaction for the Timeline anchor; the merged-endpoint rule catching a system path | Integration rows for AC-630, AC-631, AC-633, AC-634, AC-637, AC-640 pass |
| WS-F | Client | G-F1 to G-F8 | WS-C, WS-B per unit | Removing client tables breaks an unlisted consumer | Browser and unit rows for the client criteria pass; architecture rule passes |
| WS-N | Network Flow owner | G-N1 to G-N3 | G-C2, G-F7 | Table-limit fallback untested; seed leaks into a request after discard | AC-645, AC-646, NF-AC-128 pass; no Extensions descriptor, fragment, binding or generated-schema digest change |
| WS-V | Verification | G-V1 to G-V3 | Runs beside every unit | Measurement on a shared host | Section 10 complete; one `make check` passes |
| WS-D | Documentation and handoff | G-D1 | All others | Documentation written before the code settles | Lint passes; trackers closed |

## 8. Phases and sequencing

Each phase leaves the tree shippable. Within a phase, a unit lands in the
order contract, generate, server, client, rows. Registry edits are serialized:
one unit at a time changes `contracts/view-inspector/index.json`.

| Phase | Content | Depends on | Main risk | Exit criteria |
| --- | --- | --- | --- | --- |
| 0 | Baseline and decisions: G-S1, G-S2, G-S4, G-S5, G-S6; answer D-1 to D-10; capture the baseline artifacts (emitted view schemas, client projection, owner fragments, descriptor digests, Extensions integrity file) outside the repository | None | A decision left open blocks a later phase mid-change | Documentation landed; decisions recorded in section 14; baseline captured |
| 1 | Contract foundation, no behavior change: G-V1, G-C1, G-C2, G-C3, G-C6, G-C7 at 12 pairs, G-F1 | 0 | Wide re-key of verification units; an emitted byte changes | Byte comparisons hold (AC-642); AC-641 failure tests pass; owner slices for the touched owners pass |
| 2 | Unit F, then Unit D: G-F4; G-C8, G-B1, G-B2, G-B3, G-C4 (Unit D rows), G-F2 | 1 for Unit D; Unit F has no dependency and can start during 1 | Concealment differences; request discipline of the region | AC-635, AC-628, AC-630, AC-631, AC-632 pass |
| 3 | Units E, G, H, I and the sub-group: G-C5, G-B4, G-F3; G-C7 at 15 pairs; G-C4 (remaining rows); G-B5; G-F5; G-F6 | 1; G-B3 before G-B4 | Timeline version advance under concurrency | AC-633, AC-634, AC-636 to AC-640 pass; sub-group rows pass |
| 4 | Units J rows, K and L: G-N1, G-N2, G-F7, G-N3, G-F8 | 1 | Seed reaching a URL or a request after discard | AC-643 to AC-648 and NF-AC-128 pass; no Extensions descriptor, fragment, binding or generated-schema digest change |
| 5 | Acceptance: G-V3, G-S3; G-V2 closed (its rows are added with each unit in Phases 2 to 4); one `make check`; any broader run only with a stated reason | 2, 3, 4 | Shared host distorts timing | Section 10 complete; `make check` passes |
| 6 | Documentation and handoff: G-D1; close section 14 | 5 | None | Lint passes; trackers record the final state |

Phases 2, 3 and 4 do not depend on each other. Run them in this order when
one person does the work, because Unit D makes the results of Units E and G
visible on the source record. Phase 1 is the only phase whose change touches
nearly every verification unit; keep it free of behavior changes so that its
byte comparisons are the whole proof.

## 9. Work tracker

Status values: not started, in progress, blocked, done. Evidence is a run
root or summary artifact path, recorded when the item closes.

| ID | Work item | Gap | Phase | Depends on | Status | Evidence |
| --- | --- | --- | --- | --- | --- | --- |
| W-01 | Land the adopted documentation set | G-S1 | 0 | D-1 | Done | Commit `34812175f`; `make lint-markdown`: 127 files, pass, 2026-12-03 |
| W-02 | Editorial patch for recorded defects | G-S2 | 0 | D-6 | Done | `make lint-markdown`: 127 files, pass, 2026-12-03 |
| W-03 | Capture baseline artifacts | G-C1, G-C2, G-N1 | 0 | W-01 | Done | `make generate` at `34812175f`: pass, no diff, `.cartulary/test-results/20261204T021126Z-p3021043`; hashes in section 14.2 |
| W-04 | Derive test expectations from the registry | G-V1 | 1 | W-03 | Done | `web.workbook` slice: 343 of 344 rows pass at `.cartulary/test-results/20261204T025528Z-p3083121`, the failing row repaired and passed at `.cartulary/test-results/20261204T025640Z-p3089038`; `package.view_contracts` slice `.cartulary/test-results/20261204T025652Z-p3089632`; Artifacts rows `.cartulary/test-results/20261204T024427Z-p3067113` |
| W-05 | Generate view-schema inspector configurations from the registry; open the registry `v3` step | G-C1 | 1 | D-2, W-04 | Done | Generator rows `.cartulary/test-results/20261204T024504Z-p3069419`; `harness.generated_artifacts` slice `.cartulary/test-results/20261204T030148Z-p3135109`; `platform.viewschema` slice `.cartulary/test-results/20261204T030147Z-p3134835`; baseline comparison in section 14.2 |
| W-06 | Complete the registry `v3` step: `record_context_entry_v2` with generator failures | G-C2 | 1 | D-3, W-05 | Done | Generator rows `.cartulary/test-results/20261204T024504Z-p3069419`; record-context row in the `web.workbook` slice `.cartulary/test-results/20261204T025528Z-p3083121` |
| W-07 | Typed indicator-type, seed-field and control-key vocabularies | G-C3 | 1 | D-5, W-06 | Done | Generator rows `.cartulary/test-results/20261204T024504Z-p3069419`; Indicators rows `.cartulary/test-results/20261204T030024Z-p3129738` |
| W-08 | Optional-surface omission rule and fixture | G-C6 | 1 | W-05 | Done | Generator rows `.cartulary/test-results/20261204T024504Z-p3069419` |
| W-09 | Typed coordination matrix at 12 pairs; delete the Go table | G-C7 | 1 | W-05 | Done | Generator rows `.cartulary/test-results/20261204T024504Z-p3069419`; Artifacts rows `.cartulary/test-results/20261204T024427Z-p3067113` |
| W-10 | Remove client key tables; flows from typed facts; architecture rule | G-F1 | 1 | W-05 | Done | `web.workbook` slice `.cartulary/test-results/20261204T025528Z-p3083121` and `.cartulary/test-results/20261204T025640Z-p3089038`; module rows `.cartulary/test-results/20261204T025653Z-p3090062`, `.cartulary/test-results/20261204T025657Z-p3090751`, `.cartulary/test-results/20261204T025701Z-p3091121` |
| W-11 | Merge candidates from the entity-candidates read; re-run AC-628 | G-F4, G-S3 | 2 | SF-3 | Done 2026-12-04 | Browser `20261204T033320Z-p3180524` (AC-635 row and both merge rows); vitest `20261204T033028Z-p3171080`, `20261204T033047Z-p3171845`; AC-628 supersede rows `20261204T033436Z-p3186688`, `20261204T033437Z-p3186803`, `20261204T033500Z-p3191265` |
| W-12 | Reference read contract | G-C8 | 2 | W-06 | Done 2026-12-04 | `make openapi-compatibility-check` `20261204T035350Z-p3252095`; `make source-check CHECK=schema` `20261204T035351Z-p3252374`, `CHECK=catalog` `20261204T035401Z-p3252652`, `CHECK=generated` `20261204T035404Z-p3252862`; `make lint CHECK=protocol` `20261204T035418Z-p3255623` |
| W-13 | Reference read handler, cursor, concealment, authorization | G-B1 | 2 | W-12 | Done 2026-12-04 | Workbook rows `20261204T035541Z-p3259371`; Artifacts rows `20261204T035607Z-p3260872`; concealment conformance `20261204T035613Z-p3261235`; AC-631 fresh-link clause `20261204T041932Z-p3313360` |
| W-14 | Paging plan measurement and index decision | G-B2 | 2 | W-13, D-4 | Done 2026-12-04 | Plan row `20261204T035855Z-p3267346`; measurement `20261204T035929Z-p3269061`; D-4: no index |
| W-15 | Reject a fresh link to a merged Host or Identity | G-B3 | 2 | W-13 | Done 2026-12-04 | `module.links` slice `20261204T041602Z-p3302222`; Artifacts `20261204T041836Z-p3311155`, `20261204T041907Z-p3312236`; Assessments `20261204T041918Z-p3312780`; Workbook `20261204T041932Z-p3313360`; R-2 rows `20261204T042012Z-p3314471`, `20261204T042030Z-p3315130`, `20261204T042052Z-p3315863` |
| W-16 | Unit D registry rows | G-C4 | 2 | W-13 | Done 2026-12-04 | `make generate` `20261204T042724Z-p3354974`; generated-artifacts rows `20261204T043108Z-p3364718`; `platform.viewschema` slice `20261204T043108Z-p3364840`; `package.view_contracts` slice `20261204T043137Z-p3366392`; `web.workbook` inspector and Note association rows `20261204T043139Z-p3366826` |
| W-17 | Referenced by region and controller | G-F2 | 2 | W-16, SF-4 | Done 2026-12-04 on all 17 surfaces; the Notes case followed the SF-4 adoption the same day | Notes case: section 14.2. Region vitest row `20261204T044249Z-p3380745`; browser rows `20261204T044708Z-p3392830`; `web.workbook` slice `20261204T044754Z-p3397669` with its one repaired row `20261204T044907Z-p3403969`; accessibility and functional browser rows `20261204T045003Z-p3405363` and six owner runs; visual classification runs, section 14.2 |
| W-18 | Evidence anchor contract | G-C5 | 3 | W-06 | Done 2026-12-04 | `make generate` `20261204T050904Z-p3509941`; `make openapi-compatibility-check` `20261204T051101Z-p3518305`; source checks `20261204T051034Z-p3515108`, `20261204T051045Z-p3515374`, `20261204T051059Z-p3518153`; rows `20261204T051027Z-p3514834`, `20261204T051021Z-p3514283`, `20261204T051022Z-p3514415` |
| W-19 | Evidence anchor transaction | G-B4 | 3 | W-18, W-15 | Done 2026-12-04 | AC-633, AC-634 and the R-1 row `20261204T053612Z-p3599791`; Evidence rows `20261204T053624Z-p3600343` with its repaired row `20261204T053711Z-p3602039`; Timeline rows `20261204T053719Z-p3602366`; generator rows `20261204T053758Z-p3603196`; view-schema, OpenAPI and server rows `20261204T053759Z-p3603320`, `20261204T053759Z-p3603448`, `20261204T053802Z-p3603659` |
| W-20 | Unit E registry rows and anchored Evidence create owner; delete the two-request path | G-C4, G-F3 | 3 | W-19, W-10 | Done 2026-12-04 | `make generate` `20261204T061323Z-p3654604`; source checks `20261204T061344Z-p3657315`, `20261204T061348Z-p3657548`; `web.workbook` slice `20261204T060007Z-p3637039`; browser rows `20261204T061624Z-p3677014`, `20261204T061737Z-p3691085`, `20261204T061806Z-p3697706`, `20261204T061833Z-p3701579`, `20261204T063702Z-p3808191`; visual refresh `20261204T062640Z-p3750214`, validation passes `20261204T062959Z-p3768386`, `20261204T063251Z-p3786513` |
| W-21 | Coordination matrix to 15 pairs with its registry bindings | G-C7, G-C4 | 3 | W-09 | Done 2026-12-04 | `make generate` `20261204T063827Z-p3813482`; generator rows `20261204T064008Z-p3822624`; AC-637 server row `20261204T064037Z-p3823499`; browser row `20261204T064319Z-p3836105` |
| W-22 | Unit G and H registry rows | G-C4 | 3 | W-10, W-08 | Done 2026-12-04 | generator rows `20261204T064008Z-p3822624`; `web.workbook` slice `20261204T064213Z-p3829459`; view-contracts `20261204T064258Z-p3834695`; `platform.viewschema` `20261204T064305Z-p3835594`; source checks `20261204T063952Z-p3819588`, `20261204T063955Z-p3819807` |
| W-23 | Server conformance rows for Units G, H and I | G-B5 | 3 | W-22 | Done 2026-12-04 | `make generate`, catalog and generated checks `20261204T070933Z-p3947170`, `20261204T070935Z-p3947382`; generator row `20261204T071038Z-p3953796`; Evidence row `20261204T071041Z-p3954363`; workbook row `20261204T071051Z-p3954990`; entities row `20261204T071056Z-p3955295` |
| W-24 | Browser verification of new commands and pivots; corrective edit named in the Evidence section | G-F5 | 3 | W-22 | Done 2026-12-04 | browser rows `20261204T071434Z-p3975581`, `20261204T071225Z-p3962351`, `20261204T071249Z-p3966759`; unit rows `20261204T071039Z-p3953941`, `20261204T071140Z-p3956783`, `20261204T071151Z-p3957523`, `20261204T071432Z-p3975227`; `make lint CHECK=types` `20261204T071506Z-p3979464`, `CHECK=frontend` `20261204T071530Z-p3979838` |
| W-25 | `Coordination` sub-group | G-F6 | 3 | W-22 | Done 2026-12-04 | vitest rows `20261204T064720Z-p3851203`; `make lint CHECK=frontend` `20261204T064718Z-p3850989`; accessibility row `20261204T064856Z-p3855881`; visual refresh `20261204T065613Z-p3884649`, validation `20261204T070010Z-p3903842`, `20261204T070302Z-p3921765`; `CHECK=schema` `20261204T070555Z-p3939364` |
| W-26 | Network Flow entry-target declaration and registry row | G-N1 | 4 | W-07 | Done 2026-12-04 | Generator rows `20261204T072518Z-p3998483` (the registry row failed and was repaired) and `20261204T072618Z-p4010219`; generated-protocol rows `20261204T072434Z-p3994905`, `20261204T072702Z-p4013469`; Extensions member comparison in section 14.2 |
| W-27 | Seeded-rows grid schema | G-N2 | 4 | SF-5 | Done 2026-12-04 | `make generate` `20261204T074752Z-p4033681`, `20261204T075621Z-p4046312`; `make source-check CHECK=generated` `20261204T075644Z-p4049160`; `CHECK=schema` `20261204T082340Z-p4120206` |
| W-28 | Record-context entries `v2` in the client; in-memory hand-off | G-F7 | 4 | W-26 | Done 2026-12-04 | `web.workbook` rows `20261204T075738Z-p4052592` (two workbench rows failed and were repaired) and `20261204T080046Z-p4057848`; workbench hand-off row `20261204T081702Z-p4097269`; shell rows `20261204T080112Z-p4058989`; browser rows `20261204T081458Z-p4080770`, `20261204T081627Z-p4092669` |
| W-29 | Network Analysis seeded arrival and cross-table rows client | G-N3 | 4 | W-27, W-28 | Done 2026-12-04 | `web.networkflow` slice `20261204T075744Z-p4053355` with its repaired row `20261204T080049Z-p4058221`; selector and protocol rows `20261204T080125Z-p4059558`, `20261204T080127Z-p4059920`; server row `20261204T081441Z-p4080216`; browser rows `20261204T081458Z-p4080770`, `20261204T081627Z-p4092669` |
| W-30 | Egress conformance row | G-F8 | 4 | None | Done 2026-12-04 | Browser row `20261204T082159Z-p4111634` |
| W-31 | Performance scenarios and visual goldens | G-V3 | 5 | W-17, W-25, W-29 | Done 2026-12-04 | Measurement `20261204T083340Z-p4139594`; visual update `20261204T085236Z-p42001`; validation `20261204T085550Z-p64691`, `20261204T085858Z-p88508` |
| W-32 | Settle AC-623; complete section 10; one `make check` | G-S3, G-V2 | 5 | W-31 | Done 2026-12-04 | `make check` with cache reads bypassed `20261204T092408Z-p182977`: 388 units, 1,933 rows, pass; the earlier `20261204T090358Z-p114697` failed on three Phase 3 and Phase 4 omissions (section 14.2) |
| W-33 | READMEs, Appendix E note, tracker closure | G-D1 | 6 | W-32 | Done 2026-12-04 | `make lint-markdown`: 127 files, pass; README sweep: no README names a file this work deleted or renamed; section 14.4 |
| W-34 | Fill Appendix F navigation from the Core trailers | G-S4 | 0 | D-8 | Done | `make lint-markdown`: 127 files, pass, 2026-12-03 |
| W-35 | Refresh existing Appendix F rows from their Core sources | G-S5 | 0 | D-9 | Done | `make lint-markdown`: 127 files, pass, 2026-12-03 |
| W-36 | Add the inspector criteria to the claim manifests | G-S6 | 0 | D-10 | Done | `make lint-markdown`: 127 files, pass, 2026-12-03 |

## 10. Verification plan

### 10.1 Commands

Discover exact rows with `make task-guide OWNER=<owner-id> DETAIL=rows`, and
confirm every target below with `make help ALL=1` before relying on it.

| Change | Check |
| --- | --- |
| Documentation only | `make lint-markdown` |
| Any authored contract or schema | `make generate`, then `make source-check CHECK=generated` and `make source-check CHECK=schema` |
| OpenAPI owner source or change set | `make openapi-compatibility-check` |
| Test catalog or family edit | `make generate`, then `make source-check CHECK=catalog` |
| Go code | `make lint CHECK=go`, `make lint CHECK=backend-boundary`, then `make test-slice OWNER=<owner-id> ROWS=<ids>` |
| TypeScript and client code | `make lint CHECK=types`, `make lint CHECK=frontend`, `make lint CHECK=protocol`, then the owning rows |
| Tooling modules under `tools/` | `make lint CHECK=scripts`; add `CHECK=shell` when a shell file changes |
| Browser behavior | `make browser-e2e SUITE=functional`, `SUITE=accessibility`, `SUITE=stateful` by affected rows |
| Visual goldens | `make browser-e2e SUITE=visual`; refresh with `make browser-e2e-visual-update` under the maintenance guide |
| Phase 5 acceptance | `make test-affected TARGET=check` to size the run, then one `make check` |

Rules for running them:

- Start from the changed behavior and run the smallest covering rows. Stop
  when they pass.
- Prove a change on its owner slices in the exact configuration of the later
  run before any full suite.
- State the reason before any run broader than the affected rows.
- Investigate a failure before re-running. After a repair, re-check the
  affected behavior, not the whole suite.
- Make no source edit while a harness run is active. Check for a run in
  another worktree before a timing measurement, and never stop it.
- `ci` and `release-check` are not part of this plan. Run one only on the
  owner's request, after every known issue passes its targeted rows.

### 10.2 Acceptance evidence

Row identifiers are filled in as rows are added. "Owner" is the test-catalog
owner expected to hold the row. Playwright rows live in `module.*` families and
name the `web.*` owner as a collaborator (section 4.4), so a browser row listed
under `web.workbook` or `web.networkflow` below is placed in the owning module
family; the owner cell is corrected when the row is added.

| Criterion | Evidence kind | Owner | Rows | Covered |
| --- | --- | --- | --- | --- |
| AC-630 | Integration: membership, order, exclusions | `module.workbook` | `module.workbook.integration.the_record_reference_read_lists_exactly_its_memb_902cc4e76d` | Yes |
| AC-631 | Integration: byte-identical concealment, survivor, fresh-link rejection | `module.workbook`, `module.links`, `module.artifacts`, `module.assessments` | `module.workbook.integration.the_record_reference_read_conceals_every_unreada_6f161ff921`; `module.links.integration.a_fresh_link_addition_refuses_a_merged_host_or_i_1c16e39c8d`; `module.artifacts.linked_notes.note_associations_and_linked_notes_refuse_a_merg_3612f4e0d1`; `module.assessments.store.http_create_replay_projection_publication_characterization`; `app.server` concealment conformance | Yes |
| AC-632 | Browser: request count, abort; measurement: AC-627 predicates expanded | `web.workbook`, `module.workbook`, `module.timeline` | `web.workbook.regression.the_referenced_by_region_reads_only_when_expande_947340fce6`; `module.workbook.browser.referenced_by_reads_nothing_while_collapsed_acro_aa78c687f5`; `module.timeline.measurement.typing_acknowledgment_with_record_open_and_refer_4072212536`; `module.timeline.measurement.blank_row_creation_with_record_open_and_referenc_bb45be621e` | Yes: zero reads across twenty collapsed selections, abort on retarget, no late render; with the region expanded the AC-627 p95 was 25.5 ms for typing (100 ms limit) and 131.1 ms for blank-row create (150 ms limit) on a quiet host (W-31) |
| AC-633 | Integration: one change set, version effects, pivot result | `module.workbook`, `module.evidence` | `module.workbook.catalog.anchored_evidence_create_attaches_its_anchor_and_dfcabae866`; `module.evidence.browser.anchored_evidence_from_timeline_creates_and_link_7425039da9`; `module.evidence.browser.anchored_evidence_from_hosts_creates_and_links_i_f82f027289`; `module.evidence.browser.anchored_evidence_from_identities_creates_and_li_03d2352897`; `module.evidence.browser.anchored_evidence_from_task_requests_creates_and_4b6ceb43f1` | Yes |
| AC-634 | Integration: rejection leaves nothing; replay | `module.workbook`, `module.evidence` | `module.workbook.catalog.anchored_evidence_create_attaches_its_anchor_and_dfcabae866`; `module.evidence.browser.anchored_evidence_lost_creation_response_replays_4ff183dbea`; `module.evidence.browser.anchored_evidence_role_loss_at_the_write_leaves_8a5027da19` | Yes |
| AC-635 | Browser: filtered-out duplicate listed and merged | `module.entities` | `module.entities.browser.the_browser_inspector_merges_a_duplicate_the_wor_ddc3157eb5` | Yes |
| AC-636 | Integration and browser: seeded fields, unchanged sources | `module.workbook`, `module.tasksdecisions` | `module.workbook.catalog.seeded_related_creates_store_their_source_in_the_ad77cd47ba`; `module.tasksdecisions.browser.seeded_task_and_decision_creates_store_their_sou_3fe829b845` | Yes |
| AC-637 | Integration: 15 pairs, rejected pairs | `module.artifacts` | `module.artifacts.source_mutations.coordination_source_atomic_creation`; `harness.generated_artifacts.unit.coordination_matrix_matches_the_inspector_regist_9d1dae06ef` | Yes: the 15 pairs and one rejected pair per source that admits fewer than every target, derived from the generated matrix; `module.workbook.browser.coordination_create_matrix` creates each pair in the browser |
| AC-638 | Generator fixture and browser: seed, omission without Findings | `harness.generated_artifacts`, `module.workbook` | `harness.generated_artifacts.unit.inspector_registry_composes_every_inspector_conf_21cf5f2fec`; `module.workbook.catalog.seeded_related_creates_store_their_source_in_the_ad77cd47ba`; `module.workbook.browser.new_finding_lists_its_evidence_or_timeline_sourc_e432f99d50` | Yes |
| AC-639 | Integration and browser: fail closed, corrective edit, no repair key | `module.evidence`, `harness.generated_artifacts`, `web.application` | `module.evidence.integration.inconsistent_evidence_fails_closed_on_preview_an_964316504c`; `harness.generated_artifacts.unit.inspector_registry_composes_every_inspector_conf_21cf5f2fec`; `module.evidence.browser.inconsistent_evidence_names_the_lifecycle_edit_t_3988185cd6`; `web.application.regression.evidence_access_presentation_names_the_lifecycle_db03bd3bab` | Yes |
| AC-640 | Generator and integration: no closed key emitted; `stub` and `canonical` identical | `harness.generated_artifacts`, `module.entities` | `harness.generated_artifacts.unit.inspector_registry_composes_every_inspector_conf_21cf5f2fec`; `module.entities.integration.stub_and_canonical_hosts_and_identities_give_ide_2fccf0099b` | Yes |
| AC-641 | Generator: one failure per invalid row class | `harness.generated_artifacts` | `harness.generated_artifacts.unit.inspector_registry_composes_every_inspector_conf_21cf5f2fec` | Yes |
| AC-642 | Byte comparison against the Phase 0 baseline | `harness.generated_artifacts`, `module.extensions` | `harness.generated_artifacts.unit.inspector_registry_composes_every_inspector_conf_21cf5f2fec`; member comparison recorded in section 14.2 (W-05) | Yes |
| AC-643 | Unit and browser: eligibility by type and profile state | `web.workbook`, `module.networkflow` | `web.workbook.regression.record_context_entry_eligibility_8e5ed65b14`; `module.networkflow.browser.network_analysis_entry_eligible_ipv4_ipv6_only_a_535ca7fb66`; `module.networkflow.browser.network_analysis_entry_absent_when_unclaimed_uns_545efac244` | Yes |
| AC-644 | Browser: zero requests on render; value absent from URL, history, storage | `web.workbook`, `module.networkflow` | `web.workbook.regression.inspector_declared_panel_behavior`; `web.workbook.regression.workspace_seed_hand_off_binds_copies_replaces_an_dbf8e89a26`; `module.networkflow.browser.network_analysis_entry_eligible_ipv4_ipv6_only_a_535ca7fb66`; `module.networkflow.browser.network_analysis_entry_seeded_arrival_one_filter_270c82ee96` | Yes: the browser checks every request, the URL, `history.state`, local and session storage, and finds the value only in the rows-query POST body |
| AC-645 | Browser: one filter, every matching table, filter removal | `web.networkflow`, `module.networkflow` | `module.networkflow.browser.network_analysis_entry_seeded_arrival_one_filter_270c82ee96`; `web.networkflow.regression.network_analysis_workspace_seeded_entry_arrival_85d69220c9`; `web.networkflow.regression.network_analysis_entry_seed_admission_table_scop_1656cb7bb0` | Yes |
| AC-646 | Browser: second-table match, no tables, malformed seed | `web.networkflow`, `module.networkflow` | `module.networkflow.browser.network_analysis_entry_above_the_table_limit_sta_79cfabc109`; `module.networkflow.browser.network_analysis_entry_no_table_empty_state_and_b79aad6e80`; `web.networkflow.regression.network_analysis_workspace_seeded_entry_arrival_85d69220c9` | Yes: the browser row reads a limit of one from a rewritten source-profiles response; the server's own limit is proved by the NF-AC-128 integration row |
| AC-647 | Browser: Return restores state; failed activation pushes no origin | `module.networkflow`, `web.workbook` | `module.networkflow.browser.network_analysis_entry_return_restores_surface_r_8052f9458f`; `web.workbook.regression.workbench_navigation_admission` | Yes: Return in the browser; the failed-activation clause at the workbench level (section 14.2, W-28) |
| AC-648 | Browser: no third-party request or URL across 17 surfaces | `module.workbook` | `module.workbook.browser.record_and_commands_send_nothing_outside_the_app_da6bd11e6a` | Yes |
| NF-AC-128 | Integration and browser: seeded request, scope statement above the limit, no graph query | `module.networkflow`, `web.networkflow` | `module.networkflow.integration.seeded_entry_rows_query_is_exact_and_bounded_by_a3b1f57a0f`; `module.networkflow.browser.network_analysis_entry_seeded_arrival_one_filter_270c82ee96`; `module.networkflow.browser.network_analysis_entry_above_the_table_limit_sta_79cfabc109`; `module.networkflow.browser.network_analysis_entry_no_table_empty_state_and_b79aad6e80` | Yes |
| Design §12.7A, sub-group | Browser, accessibility, visual: order, 320 CSS px, enlarged text, announcement | `web.workbook`, `module.workbook` | `web.workbook.regression.inspector_declared_panel_behavior`; `module.workbook.accessibility.timeline_names_its_coordination_run_as_one_neste_33c65589f7`; `module.workbook.visual.capture_inspector_details_relationships_evidence_a56cae74ea`; `module.workbook.visual.capture_referenced_by_collapsed_and_expanded_and_ec00c7e563` | Yes: the rows passed with W-25; W-31 added the 320 CSS px golden `workbook-inspector-coordination-subgroup-narrow` |
| Design §12.7A, region | Accessibility and visual: keyboard access, no counts | `web.workbook`, `module.workbook` | `module.workbook.browser.referenced_by_is_reached_by_keyboard_and_its_ins_9e38f0b32d`; `web.workbook.regression.the_referenced_by_region_reads_only_when_expande_947340fce6`; `module.workbook.visual.capture_referenced_by_collapsed_and_expanded_and_ec00c7e563` | Yes: keyboard access, the Inspect command, no count, focus kept on the disclosure row; W-31 added the collapsed and expanded goldens |
| AC-627 | Measurement re-run with the region expanded | `module.timeline` | `module.timeline.measurement.typing_acknowledgment_with_record_open_e9efc08684`; `module.timeline.measurement.blank_row_creation_with_record_open_860cc1bcbe`; `module.timeline.measurement.typing_acknowledgment_with_record_open_and_refer_4072212536`; `module.timeline.measurement.blank_row_creation_with_record_open_and_referenc_bb45be621e` | Yes: in one run on a quiet host, Record open p95 25.9 ms typing and 128.5 ms blank-row create; with Referenced by expanded 25.5 ms and 131.1 ms |
| AC-628 | Re-run after Unit F | `module.entities`, `module.timeline`, `module.workbook`, `web.workbook` | `module.entities.browser.the_browser_inspector_merges_duplicate_entities_d0cb95b021`; `module.entities.browser.entity_merge_exact_recovery`; `module.timeline.browser.supersession_review_handoff`; `module.workbook.accessibility.decision_supersession_review_recovery`; `web.workbook.regression.decision_supersession_owner`; `web.workbook.regression.decision_supersession_review` | Yes |
| AC-623 | State recorded | `web.workbook`, `module.workbook`, `module.parties` | `web.workbook.regression.party_link_controls`; `web.workbook.regression.party_link_recovery`; `module.parties.browser.the_browser_workbook_surface_keeps_ordinary_evid_687c58e86e`; `module.workbook.integration.party_link_helper_field_writes_update_hidden_sam_014303b350`; `web.workbook.regression.decision_supersession_canonical_composition`; `module.workbook.integration.workbook_writes_rederive_current_incident_member_72a248d172` | Partly, settled: five of six clauses pass; `Clear both` has no explicit confirmation (section 14.3) |

## 11. Compatibility and migration

| Change | Visible to | Effect | Migration |
| --- | --- | --- | --- |
| `GET /api/v1/records/{record_id}/references` | API clients | New read | None |
| `evidence.anchor_record_id` and three receipt members | API clients | Additive. A request without the input keeps its hash. | None |
| Coordination matrix 12 to 15 | API clients | Three pairs accepted that were rejected | None |
| Fresh link to a merged Host or Identity | API clients | Rejected with `invalid_value` where it was accepted | None. Existing links were repointed at merge. |
| Emitted inspector configurations | The packaged client | New keys and bindings | None. Server and browser assets ship together. |
| Registry schema major and view-schema definition identifier | Build only | Authored shapes change; the authored view schemas take `cartulary.view_schema_definition.v1`; emitted output, including its `schema_id`, identical in Phase 1 | Authored files rewritten once |
| Record-context entry shape | Build and packaged client | `v2` replaces `v1`, no alias | None at run time |
| Network Flow | Nothing on the wire | Contract major 10 and state 7 unchanged; one build-time declaration; one grid schema | None |
| Extensions | Nothing | No descriptor, fragment, binding or generated-schema digest changes; the generator-provenance digests change with producer-source edits | None |
| Note associations `related_note` read | API clients | Since the SF-4 adoption on 2026-12-04, lists outgoing references only; incoming Notes appear in the record references read | None. The packaged client ships with the server. |
| Database | Nothing by default | One additive index only if D-4 authorizes it | None; no data rewrite |

Behavior deliberately not carried forward:

- the two-request Evidence create and its "Timeline link incomplete" state;
- merge candidates from loaded rows and the two-row gate;
- the client's create-target table, kind-to-owner map and named seed fields;
- the `v1` record-context entry shape;
- the hand-written Go coordination matrix;
- inspector configurations authored inside view schemas;
- test expectations that restate the registry;
- the grid-identifier branch in the Network Flow layout hook.

No compatibility layer, alias, feature flag or dual reader is added for any
of them.

## 12. Risk register

| ID | Risk | Likelihood | Impact | Mitigation |
| --- | --- | --- | --- | --- |
| R-1 | The Timeline version advance inside an Evidence create deadlocks or loses an update under a concurrent Timeline edit | Medium | High | Follow the mention-resolve lock order; add a concurrency row to G-B4 before the client depends on it |
| R-2 | The merged-endpoint rule rejects a system path (merge effects, rollback, restore, import) | Medium | High | Enforce at the command boundary for fresh additions only; run the merge, revision and bundle rows in the same change |
| R-3 | The reference read discloses existence through a response difference | Low | High | Byte comparison of the five concealed cases; no counts or totals in any response |
| R-4 | Phase 1 re-keys most verification units, so a behavioral change hides in a structural one | High | Medium | Keep Phase 1 free of behavior; byte comparisons are its proof; size with `make test-affected` before running |
| R-5 | A seed reaches a URL, history entry or request after discard | Low | High | SD-10 keeps it out of navigation intent; AC-644 and AC-646 assert absence |
| R-6 | `all_active_tables` fails above the table limit and the entry reads as empty | Medium | Medium | The client decides scope from the table list it already holds; a fixture above the limit is part of G-N3 |
| R-7 | Record open slows with the region expanded | Low | Medium | Stability delay and abort; measured scenario in G-V3 |
| R-8 | OpenAPI change-set fingerprints or the compatibility check block a contract change late | Medium | Low | Land each contract change with its change-set entries; take fingerprints from the failed generate run |
| R-9 | A timing measurement is taken while another session's run shares the host | Medium | Low | Check before measuring; never stop the other run |
| R-10 | Visual golden churn beyond the changed pixels | Medium | Low | Refresh only affected goldens under the maintenance guide |
| R-11 | A specification question surfaces mid-change and is settled in code | Medium | Medium | Section 5.1; stop the item and report |
| R-12 | An index is added without authorization, or needed and not requested | Low | High | G-B2 measures first; D-4 is the only path to a migration |
| R-13 | A claim is made while no manifest lists AC-627 and AC-643 to AC-647 | High until Core 04 has a Network Flow manifest | Low | G-S6 and SF-7; section 10.2 requires a passing row for each criterion whatever the manifests list |

## 13. Binary completion criteria

The work is complete when every statement below is true.

1. No change is pending under `docs/`, and the closure tracker is tracked.
2. Every decision D-1 to D-10 and every item SF-1 to SF-9 has a recorded
   outcome in section 14. D-2, D-3 and D-5 to D-10 are recorded.
3. No authored view schema contains an inspector configuration, and the
   Phase 1 byte comparisons were recorded as identical.
4. The registry contains every row of Core 01 Tables 7.4.1A-M, -S, -V and -P
   and the key table, and no other.
5. No `create_related.` or `surface_pivot.` literal exists in client code
   outside generated modules and tests.
6. The two-request Evidence transport, the loaded-row merge source and the Go
   coordination matrix no longer exist.
7. Every row of section 10.2 names at least one passing row, and AC-623 has a
   recorded state.
8. The Extensions descriptor, owner-fragment, implementation-binding and
   generated-schema digests equal the Phase 0 baseline member by member.
9. No migration was added without a recorded authorization.
10. `make generate` leaves no diff, the source checks pass, and one
    `make check` passed after the last source change.
11. `make lint-markdown` passes and no README names a deleted file.

## 14. Handoff and execution ledger

### 14.1 Decision and feedback outcomes

| ID | Outcome | Date | Recorded by |
| --- | --- | --- | --- |
| D-1 | Accepted with "Docs now, then per phase": the inspector documentation set, both inspector trackers and `biome.markdown.json` are committed as one change before contract work, and each later workstream is committed after its tracker update. The unrelated staged `docs/handoffs/auth-module-refactor-tracker.md` is left staged and is not committed by this work. | 2026-12-03 | Assistant session |
| D-2 | Accepted as recommended, with "Yes, accept them": each view schema's inspector configuration is generated from the registry, as its own change in Phase 1. | 2026-12-03 | Assistant session |
| D-3 | Accepted as recommended, with the same instruction: one schema major step in Phase 1 carries every registry shape change of this plan, and no reader for the old major remains. | 2026-12-03 | Assistant session |
| D-4 | No index. The W-14 plan answers both directions from existing indexes keyed by the subject (`record_links_active_identity_idx` for outgoing, a bitmap scan of `record_links_incident_dst_record_fk_idx` for incoming), each scan runs once, and no plan scans the link table. No migration was requested or added. | 2026-12-04 | Assistant session |
| D-5 | Accepted as recommended, with the same instruction: an Indicators-owned typed vocabulary that the generator reads. The view field's read kind does not change. | 2026-12-03 | Assistant session |
| D-6 | Accepted and carried out, with the same instruction. Recorded in Core 00 as the ledger row "Editorial patch", 2026-12-03, "Context-name casing corrected; two traceability rows added". | 2026-12-03 | Assistant session |
| D-7 | Widened on the owner's instruction "Yes, widen it". `docs/handoffs/*-tracker.md` replaces `docs/handoffs/*-refactor-tracker.md` in `biome.markdown.json`. The pattern admits this file and still omits the other files under `docs/handoffs/`. | 2026-12-03 | Assistant session |
| D-8 | Accepted and carried out, with "Yes, fill them". Recorded in Core 00 as the ledger row "Editorial patch", 2026-12-03, "Appendix F navigation rows filled". | 2026-12-03 | Assistant session |
| D-9 | Accepted and carried out, with "Yes, refresh them". Recorded in Core 00 as the ledger row "Editorial patch", 2026-12-03, "Appendix F navigation refreshed from the Core". The F.6 rule was confirmed from Core 04 §9.0 before F.6 changed. | 2026-12-03 | Assistant session |
| D-10 | Accepted with "Yes, add them" and carried out in part: twenty criteria added to Core 04 §9.0.1, recorded in Core 00 as the "Yes, add them" paragraph of §1 and the ledger row "Inspector connection closure, Base claim manifest". Ten profile-dependent criteria were held and then placed with "Yes, split them": AC-624 in the Base list, AC-625, AC-626 and AC-629 in the Import list, AC-627 and AC-643 to AC-647 unlisted. Recorded in Core 00 as the "Yes, split them" paragraph of §1 and the ledger row "Inspector connection closure, claim manifest placement". | 2026-12-03 | Assistant session |
| SF-1 | Settled from the text, no change: REQ-01-711 requires a field that Core 01 or Core 02 limits to a closed token set, and D-5's Indicators-owned typed vocabulary is that set's typed projection. It is the field registry AC-641 checks against. | 2026-12-03 | Assistant session |
| SF-2 | Settled from the text, no change: Core 01 §7.4.1A requires an unimplemented optional surface to be omitted from `GET /api/v1/view-schemas`, which serves the view-schema index. "Implemented" therefore means listed in `contracts/view-schemas/index.json`. No runtime switch is added. | 2026-12-03 | Assistant session |
| SF-3 | Decided with "Submit gate in the flow": `merge_target_unavailable` is set inside the merge flow while no choosable second record is selected, and never disables the command row. The Core 01 clarification was drafted as a proposed block and adopted with "Adopt both" on 2026-12-04: a paragraph of REQ-01-615, recorded in Core 00 as the "Adopt both" paragraph of §1 and the ledger row "Inspector connection clarifications". | 2026-12-03; adopted 2026-12-04 | Assistant session |
| SF-4 | Decided with "Region owns incoming": REQ-01-675 is amended so the `related_note` read lists outgoing references only, and the Referenced by region lists incoming Notes on a Note. The amendment was drafted as a proposed block and adopted with "Adopt both" on 2026-12-04, in REQ-01-675 and REQ-01-712, recorded with SF-3. The Notes case of W-17 followed the same day (section 14.2). | 2026-12-03; adopted 2026-12-04 | Assistant session |
| SF-5 | Settled from the text, no change: the seeded grid item uses only members the contributors grid already uses, so the document shape and `cartulary.network_flow.presentation.v3` stay; Network Flow 10.1.0 adopted the path. Only the closed identifier list of the shape check widens. | 2026-12-03 | Assistant session |
| SF-6 | Reported to the owner and left: the eleven incomplete trailers and nine missing `Verifies` lines predate this work. Nothing in the build reads them. | 2026-12-03 | Assistant session |
| SF-7 | Reported to the owner and left: the 106 criteria in no claim manifest, including AC-627 and AC-643 to AC-647, wait for the separate manifest patch and a Network Flow manifest. Section 10.2 still requires a passing row for each inspector criterion. | 2026-12-03 | Assistant session |
| SF-8 | One pair corrected with "Yes, add it": AC-626 now names REQ-03-324. Recorded in Core 00 as the ledger row "Editorial patch", 2026-12-03, "AC-626 names REQ-03-324". The other pairs predate this work and stay reported. | 2026-12-03 | Assistant session |
| SF-9 | Reported to the owner and left: the thirteen table-versus-trailer differences, the REQ-03-309 trailer phrase and the §9.4 heading placement predate this work. | 2026-12-03 | Assistant session |

### 14.2 Execution ledger

One row per closed work item. A failed run records its target, its summary
artifact or run root, and how it relates to the change.

| Date | Work item | Change | Commands and results | Run root or artifact | Deviation from this plan |
| --- | --- | --- | --- | --- | --- |
| 2026-12-03 | D-7, no work item | `biome.markdown.json` include pattern widened | `make lint-markdown`: 127 files, pass. `make test-slice OWNER=harness.command_surface ROWS=harness.command_surface.behavior.markdown_lint_uses_biome_with_isolated_scope_and_067b41999b`: pass, run fresh. | `.cartulary/test-results/20261204T005056Z-p2968210` | None |
| 2026-12-03 | W-02 | `docs/domain.md` §11.1 casing; Appendix F §F.7 rows for REQ-03-318 and REQ-04-127; Core 00 ledger row | `make lint-markdown`: 127 files, pass | None; documentation only | None. Found gap G-S4 while making the patch. |
| 2026-12-03 | W-34 | Appendix F: 173 rows added to F.4 and 101 to F.5; Core 00 ledger row | Checks by script: only insertions; zero identifiers without a row; every new row equals its Core source. `make lint-markdown`: 127 files, pass. | None; documentation only | Core 05 included, one row. Found gap G-S5 and feedback SF-6. Corrected by W-35: the check read one declaration shape, and 25 requirements still had no row. |
| 2026-12-03 | W-35 | Appendix F: 252 rows refreshed in place (F.4 159, F.5 84, F.6 7, F.7 2); 25 rows added to F.4; one sentence each in F.6 and F.7; Core 00 ledger row | Checks by script against a snapshot: no line deleted; every declared requirement and criterion has a row equal to its Core source, apart from the rows G-S5 lists as left. `make lint-markdown`: 127 files, pass. | None; documentation only | F.6 was refreshed and not left, because Core 04 §9.0 states its rule. Owner-section cells were left. Found gap G-S6 and feedback SF-7 to SF-9. |
| 2026-12-03 | W-36, partial | Core 04 §9.0.1 list gains AC-619 to AC-623, AC-628, AC-630 to AC-642 and AC-648; Appendix F §F.6 criteria cells regenerated in six rows; Core 00 §1 paragraph and ledger row | Checks by script against a snapshot: six lines replaced, none added or deleted; every F.6 row equals the manifests. `make lint-markdown`: 127 files, pass. | None; documentation only | The owner approved all thirty. Ten were held because each needs an extension profile claimed; see G-S6. |
| 2026-12-03 | W-36 | Core 04 §9.0.1 list gains AC-624; §9.0.2 list gains AC-625, AC-626 and AC-629; Appendix F §F.6 criteria cells regenerated in six rows; Core 00 §1 paragraph and ledger row | Checks by script against a snapshot: six lines replaced, none added or deleted; every F.6 row equals the manifests. `make lint-markdown`: 127 files, pass. | None; documentation only | Six of the thirty criteria stay unlisted, on the owner's decision. |
| 2026-12-03 | SF-8, no work item | Core 04 AC-626 `Verifies` line gains REQ-03-324; Appendix F §F.7 row for AC-626; Core 00 ledger row | Checks by script: one Appendix F line replaced; every criterion row equals its `Verifies` line. `make lint-markdown`: 127 files, pass. | None; documentation only | None |
| 2026-12-03 | Planning, no work item | Sections 4.4, 6, 7, 8, 9, 10.2, 11, 13 and 14.1 updated with the facts and owner decisions gathered when execution was planned: D-1, SF-1 to SF-7 and SF-9 outcomes; G-C1, G-C2, G-C3, G-C7, G-B3, G-B4, G-F1, G-F2, G-F4, G-N1, G-N2 and G-N3 revised; the Extensions criterion narrowed to the digests AC-642 names | `make lint-markdown`: 127 files, pass | None; documentation only | The view-schema source step became a distinct definition identifier, because the emitted artifacts carry the source identifier (G-C1). |
| 2026-12-03 | W-01 | Commit `34812175f` lands the fourteen adopted documents, both inspector trackers and `biome.markdown.json` | `git status --short` afterwards shows only the unrelated staged auth-module tracker | Commit `34812175f` | The auth-module tracker stays staged and uncommitted on the owner's decision (D-1). |
| 2026-12-03 | W-03 | Baseline copied outside the repository with a member-by-member comparison script (`compare_baseline.py`) in the session scratchpad. SHA-256 at `34812175f`: `internal/gen/contractviewschemas/artifacts_gen.go` `6c18acb93dbb7d1ded1346677655c86ea1cb6e16d08ec54bd18e57bcafc2270c`; `internal/gen/contractviewinspector/artifacts_gen.go` `8a748737f1e407378db26c0139b3bc168d3b9c832a8c1719b59829b88d7ed11d`; `internal/gen/contractextensions/artifacts_gen.go` `dfadac31a82c18a817fb4a842f3e100ec6b4853ec254b065d668cff284bdce1b` (`RegistryIntegritySHA256` `83d11d43f98cb865919777b78cd6c017dd7a568a7249d992c0941b4818c62e06`); `packages/view-contracts/src/generated/view-contract-projection.ts` `f5b03a661a4255e7b64f3d63b479aa17761b2e2187a50a7478edfb0088877a9a`; `packages/protocol-ts/src/generated/view-inspector-registry.ts` `c3b37a9a1db81da57cdd9ff954b9ed244794c873c0b52d02064167d909b88eca`; `packages/protocol-ts/src/generated/view-schema-registry.ts` `1171c949899e86b1399bbe84cfa39405a12c4473ce3e757c881197c1a86b74bb`; `packages/ui-contracts/src/generated/evidence-inspector-contract.ts` `f4fe3c65b3ca5f6008a39e27b48e3b4f2127e0f4893c8c7a045466ed56852e4c`; `internal/gen/performancefixtureprofile/catalog_gen.go` `c2f040f1ac9ee8d6ba8923e46eb7cc63fdac45f5008fbb03ba5ff68160e519f0`; `internal/gen/viewschemasource/types_gen.go` `b3f86768694195c1e916c9bdea046ec6a0515d8293e6b0be2b1afe942c7f5b33` | `make generate`: pass, 18 s, no diff. Script self-check: 18 emitted view schemas identical, all 13 integrity members identical, 7 files identical. | `.cartulary/test-results/20261204T021126Z-p3021043` | The scratchpad can be cleared; the commit and these hashes reproduce the baseline. |
| 2026-12-03 | W-04 | Pinned lists and counts replaced by expectations derived from typed facts: the view-contract test, the create-related workflow test, the draft-store test, both coordination tests and the Artifacts coordination integration test. Counts stay only where the adopted text states them (17 surfaces). | `make test-slice OWNER=web.workbook`: 343 of 344 rows pass; `coordination_create_authoring` failed because four calls still passed the old short target names, repaired and passed on a fresh run. `make test-slice OWNER=package.view_contracts`: pass. | `.cartulary/test-results/20261204T025528Z-p3083121`, `.cartulary/test-results/20261204T025640Z-p3089038`, `.cartulary/test-results/20261204T025652Z-p3089632` | Two catalog titles changed with their tests ("covers every declared coordination action", "freezes every declared coordination route"). `WorkbookInspectorPresentation.test.tsx` keeps 17, which the adopted text states. |
| 2026-12-03 | W-05 | Each emitted `inspector_config` is composed from registry `v3` (`cartulary.view.inspector.base.v3`): groups from the bindings, panels in vocabulary order with registry labels, fixed members from `inspector_config_defaults`. The 17 authored view schemas carry no `inspector_config` and use `cartulary.view_schema_definition.v1`; the emitted artifacts keep `cartulary.view_schema_source.v1`. The generator fails on a set difference between the registry vocabularies and the `platform.viewschema` OpenAPI enums. | `make generate` twice: pass, second run without diff. Member comparison against the W-03 baseline: 18 emitted view schemas identical; Extensions integrity members identical except `generator_sources` (`contracts/index.json`, `tools/contractgen/main.go`, `tools/contractgen/validation.go`); client projection differs only by the Import entry's `eligibility` member. `make source-check CHECK=generated`, `CHECK=schema`, `CHECK=catalog`: pass. `make openapi-compatibility-check`: pass. `make lint CHECK=go`, `CHECK=types`, `CHECK=frontend`, `CHECK=protocol`, `CHECK=scripts`: pass. `make lint CHECK=backend-boundary` failed first (`.cartulary/test-results/20261204T025835Z-p3113870`): the reference-pack application copy lacked the two OpenAPI owner sources the generator now reads; passed after the fix. `make test-slice OWNER=platform.viewschema` and `OWNER=harness.generated_artifacts` failed first (`.cartulary/test-results/20261204T030027Z-p3130058`, `.cartulary/test-results/20261204T030037Z-p3130498`): a test decoder still read `v2` panels as strings, and the generated-contract boundary had no entry for the new Indicators family; both passed after the fixes. | `.cartulary/test-results/20261204T025710Z-p3091667`, `.cartulary/test-results/20261204T030148Z-p3135109`, `.cartulary/test-results/20261204T030147Z-p3134835`, `.cartulary/test-results/20261204T025934Z-p3118107` | Besides the expected registry and digest outputs, `packages/ui-contracts/src/generated/performance-contracts.ts` and `tools/execution_topology_render_index.json` changed their input digests. `tools/reference-pack-modules/product-generation.json` gains the two OpenAPI owner sources as generation inputs. `internal/platform/viewschema/registry_test.go` now also checks each panel label against the registry. |
| 2026-12-03 | W-06 | Registry `v3` record-context entries carry `seed`, `eligibility` and `destination` as closed member tables, with typed Go structs, closed seed-field and workspace-target vocabularies, and a closure check against the composed views, profile fragments, Import targets and the Indicator type set. The client types and projection follow; the Workbook renders only incident-control entries that are always eligible and omits the rest. | One generator case per AC-641 failure class at the registry and closure levels. Covered by the W-05 commands. | `.cartulary/test-results/20261204T024504Z-p3069419` | The typed entry-target declarations are empty until W-26. The closure skips entries whose source is an absent optional surface. |
| 2026-12-03 | W-07 | `contracts/indicators/indicator-types.v1.json` is the one Indicator type set. The new Indicators contract family generates `internal/gen/contractindicators`; `vocabulary.go` and `generate-protocol-types.mjs` read it. Generation fails when the bundle row schema, the observations bundle schema, the dedupe-key pattern, either OpenAPI enum, the hash-forbidden list or a reference-pack policy differs. | `make test-slice OWNER=module.indicators` (vocabulary and identity rows): pass. Generator row with one case per copy: pass. | `.cartulary/test-results/20261204T030024Z-p3129738`, `.cartulary/test-results/20261204T024504Z-p3069419` | Seven copies, not five: the observations bundle schema and the dedupe-key pattern were added. No co-located JSON schema: the closed Go parse is the contract. Indicators became a contract family because every generated Go file belongs to one; the generated-contract boundary names `internal/modules/indicators/internal/vocabulary` as its consumer. |
| 2026-12-03 | W-08 | A `view_row_create` group whose target is a standardized optional surface absent from the view-schema index is omitted from composition; any other absent target still fails generation. | Generator fixture with a synthetic optional target, plus "other groups keep their target" and "a required surface cannot be omitted": pass. | `.cartulary/test-results/20261204T024504Z-p3069419` | The fixture uses a synthetic group, because the Findings rows land in W-22. |
| 2026-12-03 | W-09 | `contracts/artifacts/coordination-matrix.v1.json` generates `internal/gen/contractartifacts/coordination_matrix_gen.go`. `validateCoordinationSourceTx` validates against it and the record-type switch is deleted. Generation fails when the registry bindings that seed `coordination.source_record_id` differ from the matrix or a target lacks the input. | Generator row with deliberate mismatches in both directions: pass. `make test-slice OWNER=module.artifacts` (coordination and admission rows): pass, run fresh. | `.cartulary/test-results/20261204T024504Z-p3069419`, `.cartulary/test-results/20261204T024427Z-p3067113` | No co-located JSON schema: the closed Go parse is the contract. The integration test adds one case, a Lesson artifact as source, for an artifact subtype outside the matrix. |
| 2026-12-03 | W-10 | One flow classifier over typed facts: the Note route owner, a target that declares the coordination input, a target with a dedicated authoring owner (Assessments; Evidence bound to Timeline until W-20), then the contextual form. Note sources and coordination sources come from registry membership; the coordination variant is removed; contextual reference kinds come from the reference registry. A static row bans string and template literals starting `create_related.` or `surface_pivot.` in production web sources. | `make lint CHECK=types`, `CHECK=frontend`: pass after `make format`. `make test-slice OWNER=web.workbook`: as for W-04. Module rows for the inspector, Assessments and coordination workflow: pass. | `.cartulary/test-results/20261204T025357Z-p3078191`, `.cartulary/test-results/20261204T025451Z-p3079926`, `.cartulary/test-results/20261204T025653Z-p3090062`, `.cartulary/test-results/20261204T025657Z-p3090751`, `.cartulary/test-results/20261204T025701Z-p3091121` | An undeclared copy of a known command is now classified by its facts; the owner still refuses it because the source surface does not declare it, so no workflow or request starts. Field-key tables that restate the reference registry remain in the coordination reference map and the ordinary-create contributions; they are not feature-key literals and are left for a later change (section 14.3). |
| 2026-12-04 | W-11 | Merge candidates come from the entity-candidates read: the Timeline-only reader, port and hook are replaced by `createWorkbookEntityCandidateReader.ts`, `WorkbookEntityCandidatePort.ts` and `useWorkbookEntityCandidates.ts`, shared by mentions and merge. The merge flow lists, pages and searches candidates independent of the working query, omits the selected record, lists unchoosable candidates with their reason, and reads the chosen candidate once by locator. `merge_target_unavailable` is the flow's submit gate (SF-3); the row-count gate is deleted. | Browser rows for AC-635 and both merge rows: pass. Entity and Timeline vitest rows: pass. AC-628 supersede rows: pass. | `.cartulary/test-results/20261204T033320Z-p3180524`, `.cartulary/test-results/20261204T033028Z-p3171080`, `.cartulary/test-results/20261204T033047Z-p3171845`, `.cartulary/test-results/20261204T033436Z-p3186688`, `.cartulary/test-results/20261204T033437Z-p3186803`, `.cartulary/test-results/20261204T033500Z-p3191265` | The SF-3 clarification is drafted as a proposed block and awaits adoption; the code follows the decided behavior. |
| 2026-12-04 | W-12 | `listRecordReferences` (`GET /api/v1/records/{record_id}/references`) in the Workbook OpenAPI owner source beside the Note associations operation; additive, security-sensitive change-set entries; protocol operation list regenerated | `make format`, `make generate`: pass. `make openapi-compatibility-check`, `make source-check CHECK=schema`, `CHECK=catalog`, `CHECK=generated`, `make lint CHECK=protocol`, `CHECK=scripts`, `CHECK=go`, `CHECK=backend-boundary`: pass, each run fresh. | `.cartulary/test-results/20261204T035350Z-p3252095`, `.cartulary/test-results/20261204T035404Z-p3252862`, `.cartulary/test-results/20261204T035418Z-p3255623` | None |
| 2026-12-04 | W-13 | Links owns the read (`internal/modules/links/record_references.go`): the six-type membership, incoming any field key and outgoing null field key, keyset `(created_at, record_link_id)` descending with lookahead, merged and soft-deleted subjects concealed, soft-deleted counterparts skipped, and counterparts described in one batch. Its ports are answered by the entity owner (merged state), the Artifacts owner (the bindings a Note's association read presents, from one binding table shared with `note_associations.go`) and the projection owner (labels and base surfaces). Workbook decodes and binds the cursor through a keyset decoder shared with Note associations, and conceals every unreadable case with one `incident_not_found`. | Workbook rows for AC-630 and AC-631, the route-guard and startup rows, and the Note association rows: pass. The first run failed (`.cartulary/test-results/20261204T035446Z-p3256790`): three new success-path rows returned 500 because the read ran in a read-only transaction and admission takes `FOR SHARE`; the read now uses a default transaction. Artifacts rows and the non-member concealment conformance row: pass. | `.cartulary/test-results/20261204T035541Z-p3259371`, `.cartulary/test-results/20261204T035607Z-p3260872`, `.cartulary/test-results/20261204T035613Z-p3261235` | The AC-630 and AC-631 rows are route-level and live in `module.workbook` with Links, Artifacts, Entities and Projections as collaborators, not in `module.links`. |
| 2026-12-04 | W-14 | Plan row `TestRecordReferenceWindowPlanIsSubjectDriven`: one Decision cited by 2,000 records through the six member types, one excluded type, field-routed and tombstoned links, 100 outgoing links and 12,000 unrelated links; it asserts one scan per branch, no sequential scan of `record_links` when sequential scans are withheld, and an index condition on each endpoint column | Plan row: pass. Measurement read from a deliberate failing run and the line then removed: outgoing uses `record_links_active_identity_idx` (50 rows); incoming uses a bitmap scan of `record_links_incident_dst_record_fk_idx` (1,871 index entries, 1,300 rows kept, 415 removed by the filter); top-N heapsort 51 kB; 86 shared buffer hits; execution 0.504 ms for the first window and 0.494 ms for the continuation. Cost grows with the subject's incoming link count only. | `.cartulary/test-results/20261204T035855Z-p3267346`, `.cartulary/test-results/20261204T035929Z-p3269061` | D-4 recorded as no index (section 14.1). |
| 2026-12-04 | W-15 | Fresh link additions consult the entity owner's merged facts through the Links port `MergedEntityFacts`: `UpsertLinkCommandTx`, scalar field references and collection validation and addition refuse a merged Host or Identity exactly as they refuse a soft-deleted endpoint. Endpoint failures are the typed `links.EndpointUnavailableError` (role and record). `NewStore` and `NewMutationStore` take the facts; merge repointing and revision dependency reads use `NewCoordinatorStore`, which fails closed on any addition. Owners that reject a soft-deleted endpoint before writing ask `IsMergedEndpointTx` at that same point: the linked-Note source (`record_deleted_use_restore`), the coordination source and the Note association counterpart (`invalid_value`). Assessment support admission reads the merged facts it already holds. | New Links row (both roles, Host and Identity, link command, collection validation and addition, survivors, coordinator store) and new Artifacts row (linked Note and association, each compared with the soft-deleted error): pass. The assessment admission lock test gains `support_merged`; the record-reference concealment row gains an HTTP linked-Note comparison: pass. R-2: explicit merge route and store, entity bundle closure, merge-aware rollback, delete-restore rollback, rollback failure injection, Links bundle validation and Timeline auto-resolution rows: pass. `make lint CHECK=go`, `CHECK=backend-boundary`, `CHECK=types`, `CHECK=frontend`; `make source-check CHECK=catalog`, `CHECK=generated`: pass. | `.cartulary/test-results/20261204T041602Z-p3302222`, `.cartulary/test-results/20261204T041907Z-p3312236`, `.cartulary/test-results/20261204T041918Z-p3312780`, `.cartulary/test-results/20261204T041932Z-p3313360`, `.cartulary/test-results/20261204T042012Z-p3314471`, `.cartulary/test-results/20261204T042030Z-p3315130`, `.cartulary/test-results/20261204T042052Z-p3315863` | The plan's exported error replaces only endpoint failures; command-shape failures stay internal. Coordination sources today are Timeline, Task Request, Decision and artifact subtypes, so the coordination check has no merged-capable source until the matrix grows; mention resolution already refused merged targets. The new Artifacts row first failed on a typed-nil error in the test itself (`.cartulary/test-results/20261204T041836Z-p3311155`). |
| 2026-12-04 | W-10 regression, found in WS-2 | `noteSourceViews` followed `listViewContracts()`, which sorts by view-schema identifier, so the Note source chooser opened on Evidence instead of Timeline. It now follows `listWorkbookSurfaceContracts()`, the declared surface order. | The `module.links` browser row "Notes tab creates artifact-backed linked notes" failed in the W-15 slice (`.cartulary/test-results/20261204T041602Z-p3302222`); after the fix it passes, with both Note create vitest rows. | `.cartulary/test-results/20261204T042302Z-p3340493`, `.cartulary/test-results/20261204T042259Z-p3339830` | The WS-1 browser sizing did not include this `module.links` row. |
| 2026-12-04 | W-17 | One region and read controller, mounted by `WorkbookInspectorDeclaredPanelList` at the end of Relationships for the group whose binding is `record_references` / `record_references_route`, on all four inspector families. The disclosure row carries the authored label and no count; expanded, it lists incoming items under `Referenced by` and outgoing items under `Linked from this record`, each through the shared related-record Open control with the surface name and citing field label, and closes with the scope sentence that names the surface's Show related commands. The controller reads only while expanded for a live record: at once on expansion, after 250 ms of stable selection on a retarget, aborting every superseded read and discarding any response not current for its subject; `limit=25`, at most 100 items, Show more only on activation; Retry and Refresh only on activation, with focus returned to the disclosure row. Expansion is an in-memory store the shell supplies. `record_changed` (collaboration coordinator) and accepted linked-Note and coordination receipts naming a `source_record_id` mark a watched listing stale through `WorkbookRecordReferenceChangeSignal`, which the mutation runtime owns outside the lifecycle feature set. The Inspect command expands the region before it reveals Relationships; the `record_references` kind maps to the Inspect family. `listRecordReferences` joins the Workbook operation tables. READMEs list the new files. | New `web.workbook` vitest row (7 tests) and two `module.workbook` browser rows: pass. `web.workbook` slice: 345 of 346 passed; `decision_supersession_canonical_composition` restates the family rule and gained the `record_references` line, then passed. Accessibility and functional browser rows of the inspector-heavy specs, the Note association and inspector-action specs (39 rows, seven owners): pass. Visual rows of the inspector-heavy specs (27 rows, eight owners), classification only: 26 pass; `module.entities.visual.the_visual_harness_captures_unresolved_mention_a_4b882068c7` differs in `record-relationships-mention-chips.png` only by the new disclosure row and the sections it moves down. `make lint CHECK=types`, `CHECK=frontend`; `make source-check CHECK=generated`, `CHECK=catalog`; `make lint-markdown`: pass. | `.cartulary/test-results/20261204T044249Z-p3380745`, `.cartulary/test-results/20261204T044708Z-p3392830`, `.cartulary/test-results/20261204T044754Z-p3397669`, `.cartulary/test-results/20261204T044907Z-p3403969`, `.cartulary/test-results/20261204T045003Z-p3405363`, `.cartulary/test-results/20261204T045543Z-p3446341` | The golden refresh waits for W-31, which re-captures the inspector after W-20 and W-25 under the two-pass rule; visual rows are explicit-only, so no gate runs them meanwhile. The Notes case waits for SF-4: until then a Note shows the panel's incoming list and, when expanded, the region. Timeline declares no Show related command, so its scope sentence states only that the list is not every relationship. The first browser run failed on two test defects (a focus assertion that a grid click does not satisfy, and Commands opened without a record target): `.cartulary/test-results/20261204T044543Z-p3387252`. |
| 2026-12-04 | W-16 | The registry gains the `record_references` route kind, the `record_references_route` owner and the `relationships.referenced_by` group ("Referenced by", Relationships panel, no role minimum, non-mutating, disabled while no row is selected, authorization is lost or the record is deleted) on all 17 surfaces, placed after `relationships.open_record`. The OpenAPI `InspectorRouteBindingV1` kind and owner enums gain the same tokens; the two existing change-set entries for those pointers take the new fingerprints. `recordHistoryActionsByOwner` maps the owner to no history action. Until W-17 the group contributes only its Commands descriptor, which reveals the Relationships panel. | `make generate` (first runs failed on the change-set fingerprints, then on a malformed edit of the change set); `make openapi-compatibility-check`; `make source-check CHECK=generated`, `CHECK=schema`, `CHECK=catalog`; `make lint CHECK=protocol`, `CHECK=types`: pass. Generated-artifacts registry rows (2), `platform.viewschema` (7), `package.view_contracts` (5), `web.workbook` inspector and Note association rows (29): pass. | `.cartulary/test-results/20261204T042724Z-p3354974`, `.cartulary/test-results/20261204T043108Z-p3364718`, `.cartulary/test-results/20261204T043108Z-p3364840`, `.cartulary/test-results/20261204T043137Z-p3366392`, `.cartulary/test-results/20261204T043139Z-p3366826` | A pointer that already has a change-set entry takes the new fingerprint in that entry; a second entry for it is rejected as stale. |
| 2026-12-04 | W-18 | `evidence.anchor_record_id` (`same_incident_record_ref_v1`, optional, nullable) in the Evidence view's `create_inputs`; the Evidence create request gains the member; a new receipt schema `EvidenceAnchoredMutationData` beside `CoordinationLinkedMutationData` carries `anchor_record_id`, `link_type` (const `attached_evidence`) and nullable `field_key`; additive change-set entries; `validateMutationResultShape` admits the receipt. The OpenAPI envelope `CoordinationCreateMutationEnvelope` is renamed `ViewRowCreateMutationEnvelope`, because it now carries both linked receipts; the wire shape changes only by admitting the anchored receipt | `make generate`: pass. `make openapi-compatibility-check`: pass. `make source-check CHECK=schema`: failed before generation on stale topology inputs, as expected, then passed with `CHECK=generated` and `CHECK=catalog`. `make lint CHECK=go`, `CHECK=types`: pass. Rows: Workbook mutation contract, view-schema discovery, ordinary create authoring: pass | `20261204T050904Z-p3509941`, `20261204T051101Z-p3518305`, `20261204T050735Z-p3503900` (stale-input failure), `20261204T051034Z-p3515108`, `20261204T051045Z-p3515374`, `20261204T051059Z-p3518153`, `20261204T051027Z-p3514834`, `20261204T051021Z-p3514283`, `20261204T051022Z-p3514415` | None |
| 2026-12-04 | W-19 | Evidence admits the anchor: the request hash distinguishes omitted, explicit null and an identifier, and omission keeps the previous hash. `MutationDependencies` gains two peer capabilities, an anchor validator (active, visible, unmerged through the W-15 port, same incident, anchor type in the matrix) and an attacher. The anchor matrix is typed data (`contracts/evidence/anchor-matrix.v1.json`, owner `module.evidence`), generated into `internal/gen/contractevidence/`; the generator fails when the registry's anchor bindings differ, through the shared seed-matrix check (`tools/contractgen/seed_matrix.go`, renamed from the coordination-only check). Timeline owns one new entry (`internal/modules/timeline/anchored_evidence.go`) that adds to `timeline.attached_evidence_ids` through the existing collection path, takes the envelopes in the mention-resolve lock order, advances the row version once and appends the collaboration intent. Other anchors get one `attached_evidence` link with a null field and `manual` provenance; their version is unchanged. The receipt is stored in the idempotency payload, so replay returns the original anchor members. A superseded Timeline anchor is refused as an illegal transition and leaves nothing written. The server assembles Timeline before Evidence, so the Evidence attacher binds the Timeline entry at construction | `make generate`: pass. Rows: anchored create attaches its anchor, rejects unavailable anchors and survives a concurrent Timeline patch (AC-633, AC-634, R-1); Evidence admission, hashing, idempotency, create and blob rows; Timeline create, patch, replay and capture-state rows; generator matrix rows; view-schema, OpenAPI parity and the central admission server row: all pass. Two rows first failed on their own expectations (the coordinator's effect list gained the anchor step; the integration test read the Evidence relationship count under the wrong member); each was corrected and passed. Extensions member comparison against the Phase 0 baseline: descriptor, owner-fragment, implementation-binding and generated-schema digests identical; only `generator_sources` changed, for `contracts/index.json`, `tools/contractgen/main.go` and `tools/contractgen/validation.go` | `20261204T053230Z-p3561289`, `20261204T053545Z-p3597815` (failed), `20261204T053612Z-p3599791`, `20261204T053624Z-p3600343` (one failed), `20261204T053711Z-p3602039`, `20261204T053719Z-p3602366`, `20261204T053758Z-p3603196`, `20261204T053759Z-p3603320`, `20261204T053759Z-p3603448`, `20261204T053802Z-p3603659` | The plan named a Timeline function only; the matrix also became typed data, because REQ-01-713 states the anchor types as a matrix and the coordination matrix already had a typed home |
| 2026-12-04 | W-20 | Unit E registry rows: `create_related.evidence` on Hosts, Identities and Task Requests with Timeline, each seeding `evidence.anchor_record_id` from the selected record. One anchored Evidence create owner serves the four surfaces: the form shows the anchor row (label, surface, `Clear`), names its commit `Create evidence and link` while anchored and `Create evidence` once cleared, sends one request, retains and replays exactly per REQ-03-258, verifies the anchored receipt, and keeps the anchor selected. Deleted: `createTimelineRelatedEvidenceTransport.ts`, `WorkbookTimelineRelatedEvidenceOwner.ts`, the "Timeline link incomplete" state, `TimelineRelatedEvidenceRecovery` and its strings, their wiring in the mutation infrastructure, and the README lines. The browser spec, its support module and their rows are renamed for the anchor (`anchored-evidence.spec.ts`); the coordination spec's Evidence section asserts one request and no source patch. Visual refresh: trigger, the anchored Evidence redesign of REQ-03-326 and Design §12.7A, plus the Referenced by row of W-17 that W-31 owed; rows `module.workbook.visual.capture_anchored_evidence_metadata_party_selecti_8613833fa4` and `module.entities.visual.the_visual_harness_captures_unresolved_mention_a_4b882068c7`; captures `visual.capture.a66ee7eea4ed9af16f93`, `visual.capture.dec707b41a9a05c801b1`, `visual.capture.f4b69186fda060cfdec6`, `visual.capture.52e1a0b48d1a679f48a9`, `visual.capture.504a15ef3ca873ff99f3` and the unchanged mention-chips capture; goldens added `anchored-evidence-authoring`, `-authoring-narrow`, `-party-narrow`, `-uncertain`, `-uncertain-narrow` (`-linux.png`), changed `record-relationships-mention-chips-linux.png`, deleted the five `timeline-related-evidence-*-linux.png` goldens that reconciliation classified as orphans with zero consumers; viewport, zoom, masks, scroll normalization and screenshot scope unchanged; every image reviewed | `make generate`, `make source-check CHECK=catalog`, `CHECK=generated`: pass. `make lint CHECK=types`, `CHECK=frontend`, `make format`: pass. Vitest: the `web.workbook` slice, run whole because shared mutation wiring changed, passed after one repaired expectation. Browser rows: the four anchor surfaces, exact replay, read-only refresh, `Clear`, anchor-change review, role loss, keyboard access, authoring candidates and the coordination Evidence section: pass after two rounds of repaired history expectations (the anchor's history gains the association entry, and a Timeline anchor also its capture-state step, all in the create's change set). AC-633's pivot part: from Hosts, Identities and Task Requests, `surface_pivot.evidence` opens Evidence filtered to the anchor and lists the new Evidence, with no further write: pass. Visual: the ordinary baseline failed only on the five missing goldens and the mention-chips shift; the first update stopped on the five orphans; after their deletion the update passed with reconciliation `pass` (256 captures, 256 goldens, no orphan); two ordinary visual passes: pass. `make source-check CHECK=schema` after the update first failed on the closed contract-family order in `check-json-shapes.mjs`, which W-19 did not widen for the `evidence` family; after the fix and `make generate`, `CHECK=schema` and `make lint CHECK=scripts`, `CHECK=types`, `CHECK=frontend`: pass | `20261204T061323Z-p3654604`, `20261204T061344Z-p3657315`, `20261204T061348Z-p3657548`, `20261204T060007Z-p3637039`, `20261204T061442Z-p3661123` (failed), `20261204T061624Z-p3677014` (partly failed), `20261204T061737Z-p3691085`, `20261204T061806Z-p3697706`, `20261204T061833Z-p3701579`, `20261204T063702Z-p3808191`, `20261204T061934Z-p3711395` (baseline), `20261204T062311Z-p3731887` (update stopped on orphans), `20261204T062640Z-p3750214`, `20261204T062959Z-p3768386`, `20261204T063251Z-p3786513`, `20261204T063546Z-p3803915` (failed), `20261204T063622Z-p3804998`, `20261204T063638Z-p3807618` | The mention-chips refresh W-31 owed is settled here, because the update refreshes every failing comparison. The `evidence` family entry in the JSON-shape check belonged to W-19 |
| 2026-12-04 | W-21 | The three adopted pairs (Communications Log to Handoff, Handoff to Lesson, Status Review to Lesson) are added to `contracts/artifacts/coordination-matrix.v1.json` and to the registry bindings of `create_related.handoff` and `create_related.lesson` in one change; the generated matrix and the server validation follow without a Go change. The browser matrix is derived from the generated contracts (the create commands that seed `coordination.source_record_id`) instead of a literal table, and asserts the fifteen pairs REQ-01-674 states | `make generate`: pass. Generator rows (matrix equals registry; composition): pass. AC-637 server row, which iterates the generated matrix and one rejected pair per source that has one: pass. Browser row, retitled "All fifteen contextual coordination actions ...": pass. `make lint CHECK=types`, `CHECK=frontend`, `CHECK=go`, `make format`: pass, no change | `20261204T063827Z-p3813482`, `20261204T064008Z-p3822624`, `20261204T064037Z-p3823499`, `20261204T064319Z-p3836105`, `20261204T064410Z-p3840947`, `20261204T064433Z-p3841325`, `20261204T064435Z-p3841534`, `20261204T064455Z-p3844985` | None |
| 2026-12-04 | W-22 | Unit G: `create_related.task_request` on Decisions seeds `task.decision_record_id` in its own binding; `create_related.decision` on Hosts, Identities and Task Requests seeds `decision.affected_record_ids` (Task Requests gains the command); `surface_pivot.task_requests` on Decisions. Unit H: `create_related.finding` ("New finding", Workflow, editor) on Timeline, Evidence, Indicators, Assessments and Investigative Queries, seeding `finding.supporting_refs`, last in create order. The AC-638 generator fixture now uses the real command: without Findings no emitted configuration carries it, and with Findings it seeds `finding.supporting_refs` on all five surfaces. A new generator test checks the Table 7.4.1A-M create-related count of every surface (`TestComposedCreateRelatedCountsFollowTheMembershipTable`) | Generator rows: pass. Two client rows pinned the contextual entry-point total (23 on 15 surfaces) and excluded Task Requests; Unit G gives Task Requests a contextual command, so both pins became registry-derived assertions and the Parties exclusion stays (Table 7.4.1A-M); the authoring row's catalog title changed with the test. Then the whole `web.workbook` slice, because many client tests read every surface's registry rows: pass. View-contracts, the module.workbook inspector row and `platform.viewschema`: pass. `make source-check CHECK=catalog`, `CHECK=generated`: pass | `20261204T064008Z-p3822624`, `20261204T064048Z-p3824362` (two failed), `20261204T064145Z-p3825997`, `20261204T064201Z-p3828641`, `20261204T064213Z-p3829459`, `20261204T064258Z-p3834695`, `20261204T064300Z-p3835123`, `20261204T064305Z-p3835594`, `20261204T063952Z-p3819588`, `20261204T063955Z-p3819807` | W-04 missed the two client pins; they are derived now |
| 2026-12-04 | W-23 | Four conformance tests, no product change (every row passed on first run). AC-636 and the seed of AC-638: `TestSeededRelatedCreatesLeaveTheirSourceUnchanged` (new `module.workbook` row) creates, through the workbook create path, a Task from a Decision (`task.decision_record_id` holds it), a Decision from a Host, an Identity and a Task Request (`decision.affected_record_ids`), a Task from a Handoff, Status Review, Lesson and Communications Log record (`task.linked_record_ids`), and a Finding from a Timeline and an Evidence record (`finding.supporting_refs`); each create holds exactly one active field-scoped link to its source, and the source's row version, update time, revisions and the change-set mutations that target it are unchanged. AC-639 server part: `TestInconsistentEvidenceAccessIsRestoredByALifecycleEdit_Integration` (new `module.evidence` row) persists `quarantined` over an available Blob below the route; preview and download fail closed with `evidence_quarantined` and issue no handle; the ordinary `evidence.lifecycle_state` edit to `available` succeeds and both handles issue. An existing unit test already covered the fail-closed patch and its correction. AC-640: `TestComposedConfigurationsOfferNoClosedCapability` (added to the composition generator row) scans every composed command's key, route kind, owner, action and disabled conditions, and the route, condition and prefix vocabularies, for the normalization, canonical, bulk, custody, MITRE and repair terms; the only registry hit, `indicator.normalized_value`, is a field a seed reads and stays outside the scan. `TestStubAndCanonicalEntitiesBehaveAlike_Integration` (new `module.entities` row) runs one scenario in two incidents, Hosts and Identities created through the route (all `stub`, asserted) and then held `canonical` in the second: candidate listing and search, exact-match reuse, mention resolution, merge and the repointed mention give identical outcomes with identifiers replaced by roles | `make format`, `make generate`, `make source-check CHECK=catalog`, `CHECK=generated`, `make lint CHECK=go`, `CHECK=types`, `CHECK=frontend`: pass. The four rows: pass | `20261204T070915Z-p3944350`, `20261204T070933Z-p3947170`, `20261204T070935Z-p3947382`, `20261204T070949Z-p3950155`, `20261204T071002Z-p3953026`, `20261204T071026Z-p3953404`, `20261204T071038Z-p3953796`, `20261204T071041Z-p3954363`, `20261204T071051Z-p3954990`, `20261204T071056Z-p3955295` | None |
| 2026-12-04 | W-24 | The Evidence section now names the corrective action of REQ-03-327. For a row whose lifecycle contradicts its linked file, the message reads "This evidence has inconsistent file information. Preview and download are blocked. To correct it, edit Lifecycle to ...": `Available` when the file is available, `Quarantined` when it is quarantined (both are always legal transitions from the states that produce them), and otherwise "a state that does not need an available file, or attach the file again". The field label comes from the Evidence view contract, and the section's `Lifecycle` term uses the same constant; no repair command or route exists. New browser spec `seeded-related-create.spec.ts`, three rows: AC-636 creates, from each inspector, a Task from a Decision, a Decision from a Host, an Identity and a Task Request, and a Task from a Handoff, observing one create each, the source in the seeded field and the source's row version and writable fields unchanged, then pivots from the Decision to its related Task Requests under one `Related to` filter (the created task listed, an unrelated one not) and returns, consuming the origin; AC-638 creates a Finding from Evidence and from Timeline with the source in `finding.supporting_refs`; AC-639 shows an available Evidence read as `quarantined` (no route can persist that state, so the row is rewritten in the read the section renders) and checks the inconsistent message, the named Lifecycle edit, Preview and Download marked unavailable, and no repair command. The Commands family of every new key is covered by the registry-wide family test in `web.workbook.regression.decision_supersession_canonical_composition` | New unit test and the three browser rows: pass. Affected Evidence rows (presentation, request lifetime, the shell surfaces suite, raw storage details) and the Evidence accessibility row on blocked states: pass. The AC-636 row again after the pivot step was added: pass. `make format`, `make lint CHECK=types`, `CHECK=frontend`: pass | `20261204T071039Z-p3953941`, `20261204T071140Z-p3956783`, `20261204T071151Z-p3957523`, `20261204T071152Z-p3957887`, `20261204T071225Z-p3962351`, `20261204T071249Z-p3966759`, `20261204T071430Z-p3974908`, `20261204T071432Z-p3975227`, `20261204T071434Z-p3975581`, `20261204T071506Z-p3979464`, `20261204T071530Z-p3979838` | The Evidence section named no correction before; that was the one code change W-24 needed |
| 2026-12-04 | W-25 | A create related group with more than six rows names its one contiguous run of coordination creates as a nested group `Coordination` (Design §12.7A): the run's rows keep their declared positions, the group begins and ends with the same separator, and no other sub-heading appears. The decision is a typed model function (`workbookInspectorCoordinationRuns`, threshold and label beside it) over the W-10 coordination fact; `WorkbookInspectorContextualActions.tsx` renders the run as a `fieldset` named by its heading, one level below the group heading. Rows: two vitest titles (order and nesting from the registry; the model's split at six rows and its refusal of a split run) and one accessibility row on Timeline (order, the nested group's name and members, reachability at 320 CSS px, with text spacing and at 200% zoom). Visual refresh: trigger, the sub-group of W-25 and the Timeline `New finding` row of W-22; rows `module.workbook.visual.coordination_create_authoring_recovery` and `module.workbook.visual.capture_inspector_details_relationships_evidence_a56cae74ea`; captures `visual.capture.e6732aeecff4cc5cf13f`, `visual.capture.f503d389b4ef08f5389b`, `visual.capture.fe5dcce01485feb9f6d7`, `visual.capture.c31eeb296ef7acac909d`, `visual.capture.71cdac0894298756ae7e`, `visual.capture.d4b774bc69913520feac`; goldens `coordination-{handoff,lesson,status-review}-authoring`, `coordination-source-narrow`, `workbook-inspector-compact-actions`, `workbook-inspector-narrow-technical-details`; scope unchanged (no capture added or removed). The two inspector captures show the sub-group and `New finding`; the four coordination captures differ by a one-pixel rounding shift of one text line, because the open authoring form now sits inside the nested `fieldset` | Vitest rows: two failed on a type narrowing in the component, fixed; pass. `make lint CHECK=frontend`: pass. Accessibility row: pass. Ordinary visual baseline: two rows failed. One was a non-pixel failure: `workbook-inspector.visual.spec.ts` pinned Timeline's create rows at 8; it now reads the count from the contract (9 with `New finding`). The rest were the pixel changes above. `make browser-e2e-visual-update`: pass, six goldens changed, each reviewed. Two ordinary visual passes: pass. `make source-check CHECK=schema`: pass | `20261204T064608Z-p3848918` (failed), `20261204T064720Z-p3851203`, `20261204T064718Z-p3850989`, `20261204T064856Z-p3855881`, `20261204T064934Z-p3860943` (baseline, failed as classified), `20261204T065613Z-p3884649`, `20261204T070010Z-p3903842`, `20261204T070302Z-p3921765`, `20261204T070555Z-p3939364` | The visual spec's pinned count was a W-04 omission; it is derived now |
| 2026-12-04 | W-26 | `contracts/network-flow/workspace-entry-targets.v1.json` declares the one Network Analysis entry target (`network_analysis`, `network_flow.endpoint_ip`, field `network_flow.endpoint_ip`, operator `eq`). It is outside the Network Flow contract index and the Extensions owner fragment. `tools/contractgen/network_flow_entry_targets.go` parses it closed and checks the registry's `network_flow_activity` / `flows_for_ip_indicator` row against it; the record-context closure reads its workspace targets from it. The registry gains that row (Indicators source, `field_in` on `indicator.indicator_type` with `ipv4_addr` and `ipv6_addr`, seed `indicator.normalized_value`, minimum role viewer, closed incident unavailable). `generate-protocol-types.mjs` emits the targets for the client | Generator rows: the registry row failed once on the new closure input and was repaired; pass. Generated-protocol rows: pass. Extensions member comparison against the W-03 baseline: descriptor, owner-fragment, implementation-binding and generated-schema digests unchanged; `generator_sources` differs from commit `27b22b4f2` only in `tools/contractgen/validation.go`, a listed producer source edited here | `20261204T072518Z-p3998483` (failed), `20261204T072618Z-p4010219`, `20261204T072434Z-p3994905`, `20261204T072702Z-p4013469` | The declaration is closed by the generator's parser (exact members, draft `$schema`, owner and profile) instead of a separate JSON Schema file, because nothing at run time reads it; the removal case fails generation in `TestNetworkFlowEntryTargetDeclarationClosesTheRecordContextRow` |
| 2026-12-04 | W-27 | `network_flow.seeded_rows.v1` in `contracts/network-flow/presentation.v3.json`: grouped by table, server order only, columns from the accepted-rows grid. `check-json-shapes.mjs` admits four grids and treats the seeded grid like the contributors grid | `make generate`: pass, presentation projection regenerated. `make source-check CHECK=generated` and `CHECK=schema`: pass | `20261204T074752Z-p4033681`, `20261204T075621Z-p4046312`, `20261204T075644Z-p4049160`, `20261204T082340Z-p4120206` | None |
| 2026-12-04 | W-28 | `WorkbookRecordContextEntries.ts` implements the `v2` entry: the `field_in` predicate on the current row, the field-value rule (absent, null, not a string, over 256 UTF-8 bytes or containing a control character makes the entry ineligible, with no trimming), the renderable workspace set and the declared entry targets, and omission of any destination or seed kind the client does not implement. Rendering reads nothing; activation re-evaluates and reads the field once. `WorkbookWorkspaceSeedHandOff.ts` is the shell-owned in-memory slot (bound to incident and workspace, replaced by a later offer, consumed once, discarded when its navigation fails or other navigation starts); it is no member of navigation intent. `workbench.handOffToWorkspace` navigates through ordinary sheet selection and records the Return origin only when admitted. The four inspector families pass `rowValue` to the entries | Two workbench rows failed after the change: `open`, `openPin` and `retry` returned the navigation promise, so `act()` saw an un-awaited async callback; they return nothing now. Rows pass. New vitest title: a workspace that opens gets the seed once with one origin; one that does not gets no origin and loses the seed. Browser: eligibility on IPv4 and IPv6 Indicators only, absence for unclaimed, unsupported major and unrendered workspace, zero Network Flow requests on render, no value in URL, history state or web storage, Return restores surface, record, query and scroll | `20261204T075738Z-p4052592` (failed), `20261204T080046Z-p4057848`, `20261204T081702Z-p4097269`, `20261204T080112Z-p4058989`, `20261204T081458Z-p4080770` (two rows failed), `20261204T081627Z-p4092669` | AC-647's failed-activation clause is verified by the workbench row: a browser cannot make a rendered entry's activation fail without an availability change the client is not told about. Two browser rows first failed on their own assertions (the Import entry keeps the Open in group; Return sits under View options at 1024 pixels), corrected and passed |
| 2026-12-04 | W-29 | `NetworkAnalysisWorkspace` reads the pending seed through `useSyncExternalStore`, so no table query starts while a seed waits; it takes the seed once the tables load, admits it against the generated entry targets, and applies one removable `network_flow.endpoint_ip` `eq` filter through `seedAccepted` in the query authoring hook. A seed selects no table and starts no graph query, link or selection; changing the filter or choosing a table ends the seeded view. New `queryNetworkFlowRows` client and decoder for `nf.rows.query`, with scope checks on the result. The client reads `network_flow.max_selected_tables_per_query` from the source-profiles `effective_limits`: within it, one `all_active_tables` request; above it, consecutive `selected_tables` scopes in workspace order, a scope statement and the rest offered as further scopes. Further pages load only on request. `NetworkFlowSeededGrid` renders `network_flow.seeded_rows.v1` grouped by table, and an empty scope names that scope. The layout hook's identifier branch is replaced by presentation facts (SD-8). An invalid or unknown seed gives an unseeded load and one notice | `web.networkflow` slice: one row failed on its no-table expectation (an editor sees the Import button, not the viewer text), corrected; pass. Selector and protocol rows: pass. Server row: the exact seeded request lists the matches of both tables, fails `selected_table_limit_exceeded` above a limit of two, and reaches the third table through its own scope; its first run failed on non-canonical fixture endpoints, corrected. Browser: one filter equal to the IPv6 value, both tables' matches and no others, filter removal gives the unseeded view; above a limit of one, the scope statement and the second table's match through its further scope; no tables gives the import empty state; a malformed value injected into the row gives a notice and no request carrying it | `20261204T075744Z-p4053355` (one row failed), `20261204T080049Z-p4058221`, `20261204T080125Z-p4059558`, `20261204T080127Z-p4059920`, `20261204T081345Z-p4078369` (fixture failed), `20261204T081441Z-p4080216`, `20261204T081458Z-p4080770`, `20261204T081627Z-p4092669` | The effective limit was already exposed by the source-profiles response, so W-29 did not stop under section 5.1. The browser above-limit row rewrites that response to a limit of one, because the browser stack keeps the default of 16 for every Network Flow row |
| 2026-12-04 | W-30 | One browser row creates a record on each of the 17 surfaces (registry-derived; the IPv4 Indicator carries the Network Analysis entry), opens Record and Commands for each, fails on any request or socket outside the application origins and on any URL-bearing element whose third-party URL carries a fixture value, record identifier or the incident identifier | First run failed in fixture creation (Hosts, Identities and Handoffs need their identifiers), corrected; pass. `make lint CHECK=frontend`, `CHECK=types`, `CHECK=go`: pass | `20261204T082048Z-p4106975` (fixture failed), `20261204T082159Z-p4111634`, `20261204T082255Z-p4115988`, `20261204T082257Z-p4116260` | None |
| 2026-12-04 | W-31 | AC-627 contract: two predicates, `perf.typing_ack.record_open_referenced_by_expanded.v1` and `perf.timeline_blank_row_create.record_open_referenced_by_expanded.v1`, with the marks, keys and thresholds of their bases and a start state with the Referenced by region expanded and its listing shown. The v2 interaction schema admits them (enum, per-predicate branch, AC-627 count four), as the record-open predicates were added; the generator ties each AC-627 predicate to its base through either start-state variant and rejects duplicates. The measurement spec expands the region during setup; two `module.timeline` verification entries, fixture bindings and measurement rows. Visual: one `module.workbook` row captures the region collapsed and expanded on a one-row Timeline fixture that a Task Request cites, and the Coordination sub-group at 320 CSS px; one `module.networkflow` row captures the seeded arrival from an IPv4 Indicator. Refresh record: trigger, adopted UI contracts with no golden (Design §12.7A region and sub-group, NF-REQ-054g seeded results); owner rows `module.workbook.visual.capture_referenced_by_collapsed_and_expanded_and_ec00c7e563` and `module.networkflow.visual.capture_the_seeded_network_analysis_arrival_from_89d51000e6`; no registered fixture; goldens added `workbook-inspector-referenced-by-collapsed`, `workbook-inspector-referenced-by-expanded`, `workbook-inspector-coordination-subgroup-narrow` and `network-flow-analysis-seeded-arrival` (`-linux.png`), none changed or deleted; captures declared in the normalization policy and, for the three Timeline captures, the Timeline profiles (`sparse`); viewport, zoom, masks, scroll normalization and screenshot scope of existing captures unchanged; every new image reviewed | `make generate`, `make source-check CHECK=catalog`, `CHECK=generated`, `CHECK=schema`, `make lint CHECK=scripts`, `CHECK=types`, `CHECK=frontend`, `make format`: pass. Measurement, on a host with no other harness run: all four Record-open rows pass; p95 typing 25.9 ms open and 25.5 ms expanded (limit 100), blank-row create 128.5 ms open and 131.1 ms expanded (limit 150). Visual baseline: only the two new rows failed, on undeclared captures (infrastructure); after declaring them they failed only on missing goldens. The first update added the four goldens; review found the seeded arrival showing two table groups in table-identifier order, which varies between runs, so the fixture puts every match in one table; the second update replaced that golden. Two ordinary visual passes: pass, reconciliation `pass` with 260 capture intents, 260 goldens, no orphan or missing golden. After the update `CHECK=schema`, `CHECK=catalog`, `CHECK=generated`: pass | `20261204T083340Z-p4139594` (measurement), `20261204T084233Z-p4174567` (baseline, two undeclared captures), `20261204T084648Z-p6886` and `20261204T084712Z-p10506` (missing goldens only), `20261204T084749Z-p14318` (first update), `20261204T085200Z-p38215` (seeded arrival differs after the fixture change), `20261204T085236Z-p42001` (second update), `20261204T085550Z-p64691`, `20261204T085858Z-p88508`, `20261204T090214Z-p109943` | The predicates were added to the AC-627 contract in place, as the record-open ones were, rather than as a new contract version. The seeded-arrival golden shows one table group (section 14.3) |
| 2026-12-04 | W-32 | AC-623 settled (section 14.3): five clauses pass on named rows; the `Clear both` confirmation is open and outside Units D to M. A new `party_link_controls` test reads every emitted configuration and finds the party-pair keys on Evidence and Task Requests only, each on its own pair, and none on Parties. Every row of section 10.2 names passing rows. The first `make check` found three omissions from earlier phases, none a behavior defect: the codegen boundary test had no consumer entry for the `evidence` contract family that W-19 added (now `internal/modules/evidence`); `tools/frontend_source_ownership.json` did not list the W-28 and W-29 tests `WorkbookWorkspaceSeedHandOff.node.test.ts` and `networkAnalysisSeededQuery.node.test.ts`; and the OpenTelemetry conformance scan of browser source matched the vendor name `sentry` inside `NetworkAnalysisEntrySeed` ("Analys*isEntry*"), its port and admission function, and `networkAnalysisEntryTargets`. Those Phase 4 names became `NetworkAnalysisSeedOffer`, `NetworkAnalysisSeedOfferPort`, `admitNetworkAnalysisSeedOffer`, `NetworkAnalysisSeedTarget` and `networkAnalysisSeedTargets`, in `networkAnalysisSeedOffer.ts`; behavior is unchanged. | `make check` `20261204T090358Z-p114697`: fail (Go `TestOnlyApprovedGeneratedContractBoundariesImportGeneratedContracts`, the source-ownership Vitest row, `operation:harness.otel_conformance`). After the repairs: `make lint CHECK=frontend` fail on import order and format from the rename, `make format`, then `CHECK=frontend` and `CHECK=types` pass; `make test-slice OPERATION=harness.otel_conformance` pass; the Go boundary row, `web.architecture.boundary_support.source_ownership_policy_suite_80cf87ef19`, `web.workbook.regression.workspace_seed_hand_off_binds_copies_replaces_an_dbf8e89a26` and `web.networkflow.regression.network_analysis_entry_seed_admission_table_scop_1656cb7bb0` pass; `CARTULARY_HARNESS_CACHE_MODE=cold make check`: 388 units, 1,933 rows, no cache read, pass | `20261204T090358Z-p114697` (failed); `20261204T092302Z-p180192`, `20261204T092305Z-p180393`, `20261204T092330Z-p180891`, `20261204T092348Z-p181700`, `20261204T092349Z-p181837`, `20261204T092352Z-p182262`, `20261204T092353Z-p182376`; `20261204T092408Z-p182977` | The final check ran with cache reads bypassed because the harness was found to record a failed operation unit as passed (section 14.3). Browser rows were not re-run for the rename; it changes identifiers only, and the type check and web build in `make check` cover it. |
| 2026-12-04 | W-33 | `apps/web/src/workbook/inspector/README.md`: the create-related owners (contextual, coordination, anchored Evidence, Note) and the record-context entries (declared eligibility, `field_in`, renderable workspaces, seed capture). `apps/web/src/workbook/navigation/README.md`: `WorkbookWorkspaceSeedHandOff.ts`, the seed hand-off rule (REQ-03-321) and its tests. `apps/web/src/networkFlow/README.md`: a Seeded entry section and its four files. The Evidence feature and adapters READMEs were updated with W-20. Appendix E: a 2026-12-04 verification-debt note on AC-628 and AC-623. The closure tracker's status and unit table name the implementation state. Section 14.4 records each completion criterion. | `make lint-markdown`: 127 files, pass. README sweep: none of the 23 files deleted or renamed since `34812175f` is named by a README or a document under `docs/` other than the trackers. The link check found six broken README links, all older than this work and left as they are. `make generate`: pass, tree unchanged. Baseline comparison: section 14.4, item 8 | `20261204T093224Z-p243313` | The six older broken links were reported as a separate task. |
| 2026-12-04 | SF-3, SF-4, W-17 Notes case | The owner adopted both units of section 5.2 with "Adopt both". Core 01 REQ-01-615 gains the `merge_target_unavailable` paragraph; REQ-01-675 says a `related_note` read lists the Note's outgoing references only, with incoming Note references listed by the record-reference read; REQ-01-712 withholds only the bindings REQ-01-675 presents for that Note. Core 00 §1 gains the "Adopt both" paragraph and the ledger row "Inspector connection clarifications", whose name is added to the "later records" cells of the rows that adopted REQ-01-615 and REQ-01-712. Notes case of W-17: the `related_note` binding in `artifacts/note_associations.go` is outgoing only, so the association read drops incoming items and the record-reference read of a Note lists the Notes that cite it, through the one binding table both reads consult. `NoteAssociationPanel.tsx` drops its incoming `Referenced by` list and the read-only item variant; every listed item can be removed. Tests: the Artifacts resource test reads the cited Note's related-note list as empty and its paging fixture holds the related Notes as outgoing links; the Workbook guards test takes the item reference from the citing Note; the record-reference test lists the citing Note on the cited Note and pages three incoming items; the panel and shell vitest cases use outgoing items, with two catalog titles renamed; the Note browser spec reaches the citing Note through the Referenced by region. The notes README follows. No route, wire shape, registry row or Design text changes. | `make format`, `make generate`: pass. `module.artifacts.linked_notes.note_association_resource`; `module.workbook.integration.note_associations_public_contract` and both record-reference integration rows; `web.workbook.regression.note_associations` and `web.workbook.regression.workbookshell_surfaces_suite_668e482b1e`; `module.workbook.browser.note_associations`: pass, each executed (no cache record). `make lint CHECK=go`, `CHECK=types`, `CHECK=frontend`; `make source-check CHECK=catalog`, `CHECK=generated`, `CHECK=schema`; `make lint-markdown`: pass. `CARTULARY_HARNESS_CACHE_MODE=cold make check`: 388 units, 1,933 rows, no cache read, pass | `20261204T115230Z-p306149`, `20261204T115244Z-p309041`, `20261204T115315Z-p311519`, `20261204T115335Z-p313060`, `20261204T115620Z-p344299` | No visual golden captures a Note inspector, so no golden changes. |

### 14.3 Handoff notes

- Read `AGENTS.md`, `internal/AGENTS.md` and `tools/AGENTS.md` before the
  first change in each area, and the test-operations skill before the first
  run.
- Start with section 5. Every decision except D-4 has an outcome in section
  14.1; D-4 is answered after the W-14 measurement. Sections 4.4 and 14.1 hold
  what was added when execution was planned on 2026-12-03.
- `make lint-markdown` covers this file since D-7 was settled on 2026-12-03.
- Phase 1 left two field-key tables that restate the reference registry: the
  coordination reference map in `coordinationCreateModel.ts` and the
  `referenceViews` of the ordinary-create contributions. They select pickers,
  not owners, so the W-10 rule does not cover them. Deriving them from the
  reference registry is a separate change.
- The golden refresh found in WS-2 for
  `record-relationships-mention-chips.png` of
  `module.entities.visual.the_visual_harness_captures_unresolved_mention_a_4b882068c7`
  was settled with W-20 on 2026-12-04 (section 14.2); W-31 no longer owes it.
- The AC-639 browser row rewrites the Evidence query response, because no
  route can persist `quarantined` Evidence over an available file. If a test
  route for that state is ever added, the row should use it instead.
- The W-03 baseline and `compare_baseline.py` live in the session scratchpad.
  If it is cleared, rebuild the baseline from commit `34812175f` and the
  hashes in section 14.2.
- The AC-646 above-limit browser row rewrites the source-profiles response
  to a limit of one. If a browser runtime profile with a configured
  `max_selected_tables_per_query` is added, the row should use it instead.
- Appendix F was filled and refreshed on 2026-12-03 with one-off scripts that
  are not in the repository. G-S5 states the rules a later refresh follows.
- The seeded Network Analysis results group rows in table-identifier order,
  as NF-REQ-054g's `network_flow_table_id` sort requires, not in workspace
  order, so the group of the second imported table can come first. Browser
  runs cannot fix table identifiers (the randomness control is reachable only
  from Go integration tests), so the seeded-arrival golden places every match
  in one table. Ordering groups by workspace order would need an NF-REQ-054g
  change.
- AC-623 was settled in W-32. Five clauses pass: the five modes on each pair
  of Evidence and Task Requests (`party_link_controls`, the Parties browser
  row), each mode writing only its pair's two fields through the patch route
  (`party_link_recovery`, the helper-field integration row), Parties emitting
  no pair key (a new `party_link_controls` test reads every emitted
  configuration), Details submission only through `details.update` on every
  surface (`decision_supersession_canonical_composition`), and the patch route
  refusing a viewer whatever the client holds (the current-membership
  integration row). One clause is open: `Clear both` is sent on activation
  (`PartyLinkControls.tsx`, the `party-clear-both` button), with no explicit
  confirmation, and no row tests one. The three pair keys declare
  `requires_confirmation: false` for the key as a whole, so the confirmation
  belongs to that one mode in the client. Closing it is a client change with
  its own rows; it is outside Units D to M.
- The harness cache recorded a failed operation unit as passed while this
  work ran: a unit that fails on a test assertion may record its passed rows
  (G126), and a unit with no rows, such as `operation:harness.lint_biome`,
  then records a pass. On 2026-12-04, 23 such records were removed, and three
  runs were found to have passed on one: `make lint CHECK=frontend`
  `20261204T091532Z-p173959` and two `make source-check CHECK=schema` runs of
  WS-3 (`20261204T053337Z-p3570151`, `20261204T054521Z-p3615124`). Later fresh
  runs of the same checks passed, and the W-32 check read no cache. The harness
  fix is a separate task. Until it lands, rerun a check that failed with
  `CARTULARY_HARNESS_CACHE_MODE=cold` before trusting its next pass.
- All criteria of section 13 hold (section 14.4). The final state is
  recorded here and in the closure tracker, and the Appendix E
  verification-debt note was updated. Both trackers are archived on the
  owner's instruction. The SF-3 and SF-4 units were adopted on 2026-12-04 and
  the Notes case of W-17 is done. One item stays open after this work: the
  `Clear both` confirmation of AC-623, a client change outside Units D to M.

### 14.4 Completion record

Each statement of section 13, checked on 2026-12-04 after the last source
change (commit `5b4f5c1c8`), and checked again after the Notes case of W-17,
the last source change of this work.

| Item | State | Evidence |
| --- | --- | --- |
| 1 | True once the closing commit lands | The commit holds every remaining change under `docs/`; the closure tracker has been tracked since `34812175f`. The staged `docs/handoffs/auth-module-refactor-tracker.md` is unrelated work that D-1 keeps out of this effort. |
| 2 | True | Section 14.1 has an outcome for D-1 to D-10 and SF-1 to SF-9; SF-3 and SF-4 are adopted. |
| 3 | True | `git grep '"inspector_config"' -- contracts/view-schemas` matches no file. The Phase 1 comparisons were identical (W-05 to W-10 in section 14.2). |
| 4 | True | The Table 7.4.1A-M count check and the registry checks of W-22 and W-23 pass in `make check` `20261204T092408Z-p182977`. |
| 5 | True | The only match outside generated modules and tests is a comment in `workbookInspectorPresentationModel.ts`. The architecture row `web.workbook.regression.inspector_client_selects_behavior_from_typed_reg_7eab014226` passes in the same check. |
| 6 | True | `createTimelineRelatedEvidenceTransport.ts` does not exist; `useEntityMergeController.ts` has no `rows.find`; `coordination_source.go` has no `switch`. |
| 7 | True | Every row of section 10.2 names passing rows. AC-623 is recorded as settled with one open clause (section 14.3). |
| 8 | True | Against the W-03 baseline, the descriptor, owner-fragment, implementation-binding and generated-schema digests are identical. `generator_sources` differs only for `contracts/index.json`, `tools/contractgen/main.go` and `tools/contractgen/validation.go`, which are listed producer sources. The emitted view schemas differ only in `inspector_config` (and `create_inputs` on Evidence), which are the Unit D to L rows. |
| 9 | True | `git diff 34812175f HEAD -- db/` is empty. D-4 recorded no index. |
| 10 | True | `make generate` leaves the tree unchanged (`20261204T093224Z-p243313`, and again after the Notes case). The source checks (`json_shape_check`, `test_catalog_check`, `source_generated`, `generated_artifact_policy_check`) pass in `make check` `20261204T115620Z-p344299`, which ran after the last source change and read no cache, as `20261204T092408Z-p182977` did before it. |
| 11 | True | `make lint-markdown` passes; the README sweep of W-33 finds no deleted or renamed file. |
