# Inspector Workflow-Entry Remediation Tracker

Status: phases P0 through P6 are done as of 2026-12-03. The first commit,
`2044a0894`, is on `main` and on
`origin/main`. The work of 2026-12-03 described below is in the working tree
and not committed. Contracts emit the whole adopted registry: 50 keys in 233 groups,
with one authored label for each key. The server serves the related-record
predicate, with a link lookup that runs once for a statement, and names each
related item's base surface. The client runs every pivot, opens related
records from Details, Relationships, and Timeline items, presents Workflow in
four groups, offers the Import source as a Workflow `Open in` entry, gates
Details submission on `details.update`, creates an assessment from a Host or
Identity, takes observations from Notes and Evidence, lists every admitted
feature group in Commands, and announces a pivot or hand-off once. Every new
path has a browser row. Still open: the follow-ons in
Section 12. Section 11 lists the open questions.

Closing remediation, done on 2026-12-03: the owner approved a closing plan for
six remaining gaps and decided D4 through D7 (Section 3). All six phases are
done in the working tree and not committed. Section 14 records the plan, what
each phase changed, its evidence, the deviations, and a harness defect found
and fixed on the way.

## 1. Purpose

Make the workbook inspector the row-context entry point for the work that sits
on top of rough capture, without adding cost to grid entry. A review on
2026-12-02 found that the inspector registry declares connections it cannot
run, leaves keys undefined, and has no contract for handing a record to a
workflow owned by a claimed profile.

Target state: one registry that is complete by construction, connections that
run, one governed hand-off (Import source), and no declared key without a
client handler.

## 2. Authority and scope

- Core 00 through Core 04 and adopted subsystem NLSpecs govern behavior. This
  tracker records work and evidence. It defines no requirement.
- The owner adopted the inspector connection amendments on 2026-12-02. The
  Core 00 adoption ledger records it. Adoption is not implementation
  conformance.
- Typed contracts are downstream projections. Tests, generators, and release
  evidence must not read this file or any other Markdown.
- Out of scope: Network Flow hand-off (follow-on F2), atomic evidence
  association (F1), reference lookup and report citation entries (F3), and any
  change to the Extensions contribution model.

## 3. Owner decisions (2026-12-02)

| ID | Decision | Effect |
| --- | --- | --- |
| D1 | Prune redundant per-field keys | A key exists only for a distinct behavior. Ordinary field and collection edits are one key per panel that hosts them. No alias for a removed key. |
| D2 | Core-owned hand-off registry | Record-context entries bind to a route family the profile already owns. No Extensions contribution kind, no binding-digest change. |
| D3 | Defer the Network Flow hand-off | Only the Import committed-source entry is defined. The Network Flow text is reserved in follow-on F2. |

Decisions for the closing remediation, 2026-12-03:

| ID | Decision | Effect |
| --- | --- | --- |
| D4 | One naming rule everywhere | A command names the opening (`New …`); the form's primary action names the commit (`Create …`). The label lives in the registry row and the generator enforces it. |
| D5 | Table 5-B takes the §12 ranges with no version increment | A citation correction recorded in the Core 00 ledger; no version cascade. |
| D6 | All five single record-reference fields carry a label and a surface | One reference rule for items and single fields; the subject special case is deleted; Subject leaves the sort fields. |
| D7 | AC-627 gets two timed predicates | Typing and blank-row creation measured with Record open and every profile claimed. |
| D8 | The formative study is removed (decided after the remediation closed) | Gap G18, work item D-02, and the completion criterion that asked for study results are withdrawn. The formative analyst protocol is deleted from Appendix D, with the Design §12.7A clause and the workbench handoff note that cited it. The Core 00 ledger records the deletion as an editorial patch. |

Refinements made while tightening the proposal. Each follows from D1 through
D3 or from the design review, and each is open to the owner's correction at
adoption.

| ID | Refinement | Reason |
| --- | --- | --- |
| R1 | Pivots are named by target surface only: `surface_pivot.<target>`. The four `party.usage_pivot.*` keys go. | The related-record predicate matches any reference, so a role-named pivot would promise a narrower result than it returns. One pivot key now has one binding on every surface. |
| R2 | Three keys carry binding variants with explicit, disjoint surface sets: `relationships.read`, `evidence.read`, `create_related.assessment`. | Their read owner or seed differs by surface today. A variant may differ only in `route_binding` and `seed_bindings`. Every other key has one binding. |
| R3 | `details.read` on Indicators takes the common disabled tokens. | The extra tokens are projection drift. Core never stated them. |
| R4 | Hosts and Identities keep no Relationships-panel patch key. Timeline alone keeps `relationships.manage`. | The client edits Host and Identity aliases and party assignments in Details. Timeline edits three collections in Relationships. |
| R5 | `create_related.task_request` is not added to Task Requests. | No owner requirement names a task-from-task flow. |
| R6 | The adoption ledger is a compact table under the cited record identifiers. | The owner removed the long records on 2026-11-09. Citations resolve unchanged and no subsystem NLSpec is edited. |
| R7 | `assessment.prior_history` becomes a pivot. The seven `*.review` keys and `assessment.subject_pivot` go. | A read-only binding in Workflow is not a command. The review keys repeat fields that Details shows. The subject opens through `relationships.open_record`. |
| R8 | Emitted feature-group order follows the key table. | Removes a second authored ordering per surface. |
| R9 | The predicate's cost is bounded by measurement, not by an indexing claim. | Reference fields have no index. A new index needs the owner's DDL authorization. |
| R10 | The `party_text_unavailable` disabled token leaves the vocabulary. | A pair key now covers the clear modes, which need no text. Mode availability follows from the row's own values. |
| R11 | The second-record rules of merge and supersede are written as they behave today (REQ-03-322). | The plan asked for characterisation. The one weakness found is recorded as follow-on F4, not changed silently. |

## 4. Gap register

Areas: S specification, C contracts and generators, B server, F client,
T tests, D documentation.

| Gap | Remediation | Areas | Compatibility | Validation |
| --- | --- | --- | --- | --- |
| G1 Registry not machine-complete | One complete binding per key plus surface membership. No wildcard families, no resolution policy. The generator checks every authored group and enforces structural rules. | S C T | None on the wire. Registry schema moves to v2 with no v1 reader. | The generator fails on a key without a binding. Tests derive expectations from the registry and pin no counts. |
| G2 Redundant or undefined keys | Remove 55 group instances. Add `details.update` on the 15 surfaces with an existing-row writable field. | S C F T | Discovery payload shrinks. No alias. | Every emitted key maps to exactly one client handler. |
| G3 Fragmented party pair actions | One key per pair. Core 03 defines its four modes. No party key on Parties. | S C F | Key removals only. | Each pair offers every mode on Evidence and Task Requests. |
| G4 Behaviors without a binding | `details.update`; `indicator.observations.manage` on Notes and Evidence; `create_related.assessment` on Hosts and Identities; Timeline `evidence.read` bound to the evidence metadata route. | S C F | Additive. | An observation is created from a Note and from Evidence. An assessment draft opens seeded from a Host. |
| G5 Pivots cannot run | Filter-only predicate `<prefix>.related_record` on seven surfaces. Every pivot seeds it. | S C B F T | Additive predicate reusing `eq`. | Each pivot returns the linked fixture rows and no others. Absent, deleted, merged, and foreign operands look empty. |
| G6 Opening a related record is unregistered | Binding kind `record_location`, one key `relationships.open_record` on every surface. The target surface comes from the reference. | S C B F | Additive item member. | Every related item opens directly, with Open and inspect, and Return comes back. |
| G7 Commands derivation unspecified | One descriptor per admitted command. Its family follows from the binding. | S F | None. | One descriptor per admitted command, asserted from the registry. |
| G8 No profile hand-off contract | Core-owned `record_context_entries` registry with one Import row, shown in a Workflow "Open in" group. | S C F T D | None on the wire. One browser spec changes. | With Import unclaimed nothing renders. Opening Record issues no profile request. |
| G9 Flows without an interaction contract | Write current merge and supersede selection behavior into Core 03 (REQ-03-322). | S T | None; the text matches behavior. | AC-628. Existing evidence: `apps/web/e2e/merge.spec.ts`, `timeline-workbook.spec.ts`, `tasks-decisions.authoring.spec.ts`, and the unit tests of the merge controller and the two supersession editors. |
| G10 Permissions with no owner | State what the current profile does not provide. Record each in Appendix E. | S | None. | No MAY lacks a route. |
| G11 Evidence creation association | Correct the `create_related.evidence` seed row to the two-step contract. Follow-on F1 makes it atomic. | S now, B F later | None now. | Seed row matches the emitted binding. |
| G12 Core 03 structure defects | Move the §21 heading; give the two 2026-11-06 amendments identifiers; align REQ-03-247 with five panels; define the inspector as the Record destination. | S | None. | Every normative paragraph in §2.3A, §16, §20, §21 has an identifier. |
| G13 Subsystem inconsistencies | Network Flow Table 4-A and route count; Reporting Table 5-B citation. Editorial patches with coordinated versions. | S | None. | Each statement matches the section it summarises. |
| G14 Adoption records not locatable | Adoption ledger in Core 00 §1. Done in P0. | S D | None. | No citation of a Core 00 record without a ledger row. |
| G15 Proposed blocks are deltas | Revise to D1 through D3 (done in P0), then fold into owner sections at adoption. | S D | None. | No "proposed" marker remains for adopted text. |
| G16 Client omits declared features | One handler per binding kind. Commands-only Workflow in four groups. | F | Inspector captures change. | Unit, browser, and accessibility rows. Refreshed goldens. |
| G17 Tests pin counts | Registry-derived assertions. New tests for completeness, pivots, non-disclosure, zero-request hand-off, hot-path non-regression. | T | None. | Every criterion AC-619 through AC-628 names a cataloged row. |

## 5. Target registry

Current contracts emit 247 feature groups under 94 keys. The target is 233
groups under 50 keys: 55 instances removed, 41 added. The figures come from
the authored view schemas in `contracts/view-schemas/` on 2026-12-02.

### 5.1 Keys kept or added

"All" means all seventeen surfaces. New keys are marked.

| Panel | Key | Binding | Surfaces |
| --- | --- | --- | --- |
| details | `details.read` | `panel_read` / `current_row_projection` | All |
| details | `details.update` (new) | `record_patch` / `record_patch_route` | The 15 surfaces with an existing-row writable field: all except Indicators and Assessments |
| relationships | `relationships.read` | `panel_read` / `current_row_projection`; on Notes `note_associations` / `note_associations_route` | All |
| relationships | `relationships.open_record` (new) | `record_location` / `view_locate_route` | All |
| relationships | `relationships.manage` | `record_patch` / `record_patch_route` | Timeline |
| relationships | `entity.merge` | `record_action` / `record_merge_route` | Hosts, Identities |
| relationships | `entity_mentions.resolve`, `.create_host`, `.create_identity`, `.dismiss`, `.restore` | `entity_mention_action` / `entity_mention_resolve_route` | Timeline |
| relationships | `indicator.observations.manage` | `indicator_observations` / `indicator_observations_route` | Timeline; Evidence and Notes (new) |
| relationships | `indicator.observations.pivot` | `indicator_observations` / `indicator_observations_route` | Indicators |
| relationships | `artifact.source_links.manage`, `artifact.related_notes.manage` | `note_associations` / `note_associations_route` | Notes |
| relationships | `party.collector.link`, `party.source.link` | `record_patch` / `record_patch_route` | Evidence |
| relationships | `task.requester_party.link` | `record_patch` / `record_patch_route` | Task Requests |
| evidence | `evidence.read` | `panel_read` / `current_row_projection`; on Notes `note_associations` / `note_associations_route`; on Timeline `panel_read` / `evidence_metadata_route` (new owner) | Timeline, Hosts, Identities, Evidence, Notes, Task Requests, Decisions, Communications Log, Status Review, Lesson, Findings, Investigative Queries, Forensic Keywords |
| evidence | `evidence.attach_blob`, `evidence.preview_handle`, `evidence.download_handle` | Existing evidence routes | Timeline, Evidence |
| evidence | `artifact.evidence_refs.manage` | `note_associations` / `note_associations_route` | Notes |
| history | `history.read`, `history.rollback`, `record.delete`, `record.restore` | Existing history and lifecycle routes | All |
| history | `timeline.mark_reviewed`, `timeline.supersede` | Existing record actions | Timeline |
| history | `decision.supersede` | `record_action` / `record_supersede_route` | Decisions |
| history | `indicator.lifecycle.read`, `indicator.lifecycle.manage` | `indicator_lifecycle` / `indicator_lifecycle_route` | Indicators |
| workflow | `task.status.transition` | `record_patch` / `record_patch_route` | Task Requests |
| workflow | `create_related.note` | `record_action` / `record_linked_note_create_route` | Timeline, Hosts, Identities, Evidence |
| workflow | `create_related.task_request` | `view_row_create` / `view_row_create_route` | All except Parties and Task Requests |
| workflow | `create_related.decision` | `view_row_create` / `view_row_create_route` | Timeline, Hosts, Identities, Evidence, Notes, Indicators, Assessments, Findings |
| workflow | `create_related.evidence`, `create_related.handoff` | `view_row_create` / `view_row_create_route` | Timeline |
| workflow | `create_related.comm_log` | `view_row_create` / `view_row_create_route` | Timeline, Task Requests, Decisions, Status Review |
| workflow | `create_related.status_review` | `view_row_create` / `view_row_create_route` | Timeline, Task Requests, Decisions, Communications Log, Handoff |
| workflow | `create_related.lesson` | `view_row_create` / `view_row_create_route` | Timeline, Task Requests |
| workflow | `create_related.assessment` | `view_row_create` / `view_row_create_route`; seeds differ on Assessments, Hosts, Identities | Assessments; Hosts and Identities (new) |
| workflow | `surface_pivot.timeline` | `surface_pivot` / `view_query_route` | Hosts, Identities, Evidence |
| workflow | `surface_pivot.evidence` | `surface_pivot` / `view_query_route` | Hosts, Identities; Parties (new) |
| workflow | `surface_pivot.assessments` | `surface_pivot` / `view_query_route` | Hosts, Identities |
| workflow | `surface_pivot.task_requests`, `surface_pivot.comm_log`, `surface_pivot.hosts`, `surface_pivot.identities` (new) | `surface_pivot` / `view_query_route` | Parties |
| workflow | `assessment.prior_history` | `surface_pivot` / `view_query_route` (rebound from a read) | Assessments |

### 5.2 Keys removed

| Surface | Removed keys | Reason |
| --- | --- | --- |
| Communications Log | `comm.action_tasks.link`, `comm.decisions.link`, `comm.next_report.manage`, `comm.parties.manage` | Ordinary field edit; `details.update` covers it; no client handler. |
| Decisions | `decision.affected_records.manage`, `decision.status.transition`, `decision.support_refs.manage` | Same. |
| Findings | `finding.close_or_reopen`, `finding.contradictory_refs.manage`, `finding.evidence_refs.manage`, `finding.owner.manage`, `finding.support_refs.manage` | Same. `finding.close_or_reopen` never had a defining row. |
| Forensic Keywords | `keyword.evidence_refs.manage`, `keyword.findings.link`, `keyword.timeline_rows.link` | Same. |
| Investigative Queries | `query.evidence_refs.manage`, `query.findings.link`, `query.result.link`, `query.source.link` | Same. |
| Lesson | `lesson.close_or_reopen`, `lesson.evidence_refs.manage`, `lesson.followup_tasks.manage`, `lesson.owner.manage` | Same. `lesson.close_or_reopen` never had a defining row. |
| Handoff | `handoff.acknowledge`, `handoff.next_checks.manage` | Ordinary field edit; `handoff.acknowledge` never had a defining row. |
| Handoff | `handoff.open_decisions.review`, `handoff.open_tasks.review`, `handoff.risks.review` | Read-only binding in Workflow that repeats a Details field. |
| Status Review | `status_review.next_report.manage` | Ordinary field edit. |
| Status Review | `status_review.blocked_tasks.review`, `status_review.open_decisions.review`, `status_review.pending_evidence.review`, `status_review.risks.review` | Read-only binding in Workflow that repeats a Details field. |
| Notes | `artifact.tags.manage` | Ordinary field edit. |
| Notes | `surface_pivot.source_records` | Names a set that spans several surfaces. `relationships.open_record` replaces it. |
| Task Requests | `task.links.manage`, `task.decision.link`, `task.decision.clear` | Ordinary field edit. |
| Task Requests | `task.requester_party.clear` | Folded into `task.requester_party.link` (G3). |
| Hosts, Identities | `entity.aliases.read`, `entity.relationships.manage` | Aliases and party assignments are read and edited in Details. |
| Evidence | `relationships.manage` | Evidence edits every writable field in Details. |
| Evidence | `party.reference.clear` | Folded into the two pair keys (G3). |
| Evidence | `surface_pivot.linked_records` | Spans several surfaces. `relationships.open_record` replaces it. |
| Parties | `party.reference.link`, `party.reference.clear`, `party.reference.clear_both` | A Party row cannot name the record these would change. |
| Parties | `party.usage_pivot.requester`, `party.usage_pivot.collector_source`, `party.usage_pivot.audience_attendee`, `party.usage_pivot.owner_stakeholder` | Replaced by `surface_pivot.<target>` keys (R1). |
| Indicators | `relationships.manage` | Indicators has no existing-row writable field. |
| Assessments | `assessment.subject_pivot` | The subject opens through `relationships.open_record` (R7). |

## 6. Design-review reconciliation

An independent review of the contracts and server approach reported after the
plan was approved. Each finding is placed here.

| Finding | Disposition | Phase |
| --- | --- | --- |
| Three keys vary by surface, which REQ-01-617 forbids. | Explicit variants for three keys (R2). `details.read` unified (R3). | P0 done in text; P2 in contracts |
| The registry JSON Schema is not applied to the registry document. | Replace it with a v2 schema and attach it, so the schema check runs. Keep the `view_schema_source.v1` schema identifier. | P2 |
| Related-record items come from more producers than the query engine: Timeline collection facts, conflict previews, party references. | Each producer supplies the item's base surface through one shared type-to-surface helper. Conflict previews omit it. Timeline facts are stored, so a projection rebuild is needed. | P3 |
| `artifact` records map to eight surfaces. | The item carries `view_schema_id`; record type alone is not enough. `ViewCell` admits additional properties, so no OpenAPI change. | P3 |
| The public synthetic-predicate entry is closed at three members. | Add an internal source-only kind. `loadQuerySpecs` stops reading the public resource list. | P2, P3 |
| The reference arm must use grid-projection columns, which have no index. | REQ-01-709 no longer claims indexed lookup (R9). Drive SQL from the operand, with an explicit active-operand check. Measure on `timeline_large_grid_snapshot_v2` and a high-fan-in database test with `EXPLAIN (ANALYZE, BUFFERS)`. An index is proposed only on evidence and needs DDL authorization. | P3 |
| `record_context_entries[]` can stay registry-only. | It reaches the client through the existing registry projection. A generator cross-check ties each row to a declared profile route family. No OpenAPI change. | P2 |
| Each new OpenAPI property is its own additive change-set entry. | Do not add to `required`. OpenAPI lands in the slice that first emits a new token. | P2 |
| Suggested slices: (1) complete bindings with unchanged output; (2) prune, `details.update`, party pairs, with the client; (3) item surface; (4) predicate; (5) new vocabulary, pivots, open-record, hand-off, with the client. | Adopted as the P2 through P4 slice order. | P2–P4 |
| Not verified by the review: the `packages/view-contracts` type surface, whether a link can target a merged record, whether bundle import preserves record identifiers. | Check before the predicate slice. | P3 |

## 7. Workstreams and phases

| Workstream | Covers |
| --- | --- |
| WS-S Specification and governance | Proposal revision, adoption, Core 03 hygiene, subsystem patches, adoption ledger |
| WS-C Contracts and generation | Complete registry, generator checks, schemas, OpenAPI and change-set, generated outputs |
| WS-B Server | Related-record predicate, item base surface, locator and saved-view validation |
| WS-F Client | Handlers, Workflow groups, pivot and open-record navigation, party pairs, hand-off |
| WS-V Verification | Test replacement and additions, catalog rows, goldens, final check |
| WS-D Documentation and handoff | Design, domain, appendices, user guides, this tracker |

| Phase | Content | Depends on | Main risk | Exit criteria |
| --- | --- | --- | --- | --- |
| P0 Tighten and decide | Key ledger; proposal revised to D1 through D3; G9 through G11 text; adoption ledger | None | A pruned key had a real flow | Revised proposal has no open decision; `make lint-markdown` passes |
| P1 Adopt and clean | Fold the proposal into owner sections; Core 03 hygiene; subsystem patches; design, domain, appendices | P0 and the owner's adoption | Adoption assumed from tests | The ledger records adoption; no "proposed" marker for adopted text |
| P2 Contracts | Complete registry and generator checks; prune and add keys; predicate declarations; `record_location`; `record_context_entries`; OpenAPI | P1 | Generator refactor | `make generate` clean; `source-check` generated and schema pass |
| P3 Server | Predicate query kind and SQL; item base surface; locator and saved-view validation; measurement | P2 | Destination-side lookup cost | Targeted rows pass; plan evidence shows no index is needed, or DDL is authorized |
| P4 Client | Pruned bindings; party pair table; Workflow groups; open-record; pivot intent; assessment and observation entries; Import hand-off | P2; pivots and open-record also need P3 | Visual golden churn | Targeted unit, browser, and accessibility rows pass; goldens refreshed under the guide |
| P5 Verify | Affected-set review; one `make check`; evidence table for AC-619 through AC-628 | P3, P4 | Shared host load | Check passes; every criterion has a named row |
| P6 Close | User guides and Appendix H; handoff; retire the draft file | P5 | None | Section 13 criteria met |

## 8. Work tracker

| ID | Work item | Workstream | Status | Depends on | Owner | Evidence or artifact | Exit condition |
| --- | --- | --- | --- | --- | --- | --- | --- |
| S-01 | Key keep/remove ledger | WS-S | Done | None | Agent | Section 5 | Every current key is kept or removed with a reason |
| S-02 | Adoption ledger in Core 00 §1 | WS-S | Done | None | Agent | Core 00 "Adoption ledger" | Every cited Core 00 record has a row |
| S-03 | Proposal revised to D1 through D3 | WS-S | Done | S-01 | Agent | Proposed blocks in Core 00 through Core 04 | No open decision in proposed text |
| S-04 | G9, G10, G11 text | WS-S | Done | S-03 | Agent | Core 03 REQ-03-322 (with AC-628), REQ-03-323; Core 01 `create_related.evidence` seed row | Text matches current behavior |
| S-05 | Companions aligned | WS-D | Done | S-03 | Agent | `docs/design.md` §16.6, `docs/domain.md` §20, Appendices A, D, E, F, H | Companions name no withdrawn construct |
| S-06 | Owner adoption of units A, B, C | WS-S | Done 2026-12-02 ("Adopt all three") | S-03 | Owner | Core 00 §1 paragraph and adoption ledger row | Adoption recorded |
| S-07 | Fold adopted text into owner sections | WS-S | Done | S-06 | Agent | Core 01 REQ-01-615, 615a, 617, 709, 710, 711, §7.4.1A, Table 7.4-B, seven surface predicate declarations; Core 02 REQ-02-272; Core 03 §2.3A algorithms, REQ-03-319 to 323; Core 04 REQ-04-127a, 171, AC-619 to 628; Design 0.7.0 §12.7A; domain §11 rows; Appendices A, D, E, F, H | No "proposed" marker for adopted text |
| S-08 | Core 03 hygiene (G12) | WS-S | Done | S-06 | Agent | §21 moved after the party requirements; REQ-03-247 names five panels and the Record destination; the committed-source amendment is §22 with REQ-03-324 and AC-629 | The stale Reference Pack paragraph dated 2026-11-06 was deleted on 2026-12-03 (Section 14, P1) |
| S-09 | Subsystem editorial patches (G13) | WS-S | Done. Reporting Table 5-B was corrected on 2026-12-03 under D5 (Section 14, P1). | S-06 | Agent | Network Flow Tables 4-A and 17-A, inside the uncommitted 10.0.1 patch; Table 17-A checked against `contracts/network-flow/routes.v1.json` | Each summary matches its section |
| C-01 | Registry v2 and whole-group generator check | WS-C | Done, merged with C-02 | S-07 | Agent | `contracts/view-inspector/index.json` (schema `cartulary.view_inspector_registry.v2`), `tools/contractgen/view_inspector_validation.go`, `tools/schemas/cartulary.view_inspector_registry.v2.schema.json` | The generator rejects a key without a row, a group that differs from its row, a read binding in Workflow, a missing panel read, a wrong `details.update`, and an unfilterable pivot seed |
| C-02 | Prune, `details.update`, party pairs | WS-C | Done | C-01 | Agent | The 17 view schemas, regenerated outputs | `make generate` passed |
| C-03 | Predicate declarations | WS-C | Done | C-01 | Agent | Seven view schemas declare `<prefix>.related_record` with `filter_ops=['eq']`. The generator requires the schema prefix, `eq` only, and a filter-only key. No source-only kind was needed: the key suffix is normative under REQ-01-709, and the public entry keeps its three members, so OpenAPI is unchanged. | Discovery lists seven predicates |
| C-04 | New vocabulary, pivots, open-record, entries | WS-C | Done: 50 keys, 233 groups emitted | C-02, B-01, B-02 | Agent | Registry gains `record_location`, `view_locate_route`, `evidence_metadata_route`, loses `party_text_unavailable`; 14 pivot groups; `relationships.open_record` on all surfaces; `record_context_entries` with the Import row, checked against profile route families and Import view targets; OpenAPI enums with three change-set entries (`c65e154f…`, `60eeb1ea…`, `516471ae…`) | OpenAPI compatibility passes inside `make generate`. The four groups that waited for client handlers were emitted with F-03. |
| B-01 | Item base surface | WS-B | Done; Go rows of eight owners pass | C-01 | Agent | `internal/platform/viewschema/base_surface.go` (one mapping derived from the view schemas); `queryengine/record_base_surface.go` (record and party references, assessment support references); Timeline evidence and resolved-mention items; Host and Identity party assignments; note associations use the same helper. Conflict previews carry no surface. | Every related item carries its surface or is unavailable |
| B-02 | Related-record predicate | WS-B | Done. The plan was measured on 2026-12-03; the measurement found and fixed a per-row lookup (ledger). | C-03 | Agent | `internal/platform/viewschema/related_record.go`; `viewquery` record-identifier operand; `queryengine.appendRelatedRecordFilter` (operand-driven lookup over `active_record_links_v1`, row-local direct reference fields, explicit active and not-merged operand check) on the generic engine, Hosts, and Identities; SQL policy bindings; tests `TestDecode_RelatedRecordPredicate`, `TestRelatedRecordFilterSQL`, `TestRelatedRecordPredicate_Integration`, `TestRelatedRecordPredicatePlanIsOperandDriven` | Targeted rows pass; plan evidence recorded |
| F-01 | Pruned bindings, `details.update`, pair table | WS-F | Done | C-02 | Agent | `features/parties/partyLinkModel.ts` (one binding per pair), `InspectorActionKey` type, `inspectorDetailsUpdateFeature` gating the generic, Host and Identity, and Timeline Details editors | Every emitted key has one handler |
| F-02 | Commands-only Workflow in four groups | WS-F | Done; passes the functional, stateful, and accessibility browser suites | F-01 | Agent | `WorkbookInspectorContextualActions.tsx` (groups in declared order, heading only when two groups hold a row), `workbookInspectorPresentationModel.ts` (group and Commands family derivation), the task state editor moved into the Change state group | Same grouping on every surface |
| F-03 | Pivot intent, open-record, assessment and observation entries, Import hand-off | WS-F | Done; every path runs in a browser row (Section 9) | C-04 | Agent | `navigation/WorkbookNavigationIntent.ts` (`pivot` entry), `useWorkbookWorkbench.ts` (`pivot` action: staged read under the seeded query, one Return origin), `inspectorCapabilityResolver.ts` (`surface_pivot` capability), `WorkbookInspectorDeclaredPanelList.tsx` (one dispatcher for every surface; unavailable without a seed), `WorkbookInspectorRelatedRecordOpen.tsx` (one `Open` and `Open and inspect` control, used by the generic reference summary, every Details reference field, Timeline evidence items, and resolved Timeline mentions), `WorkbookRecordContextEntries.ts` with the shell as destination owner (Import entry out of Details, one Return origin through `handOff`), `AssessmentAuthoringContent.tsx` and `openForSubject` (assessment from a Host or Identity), `useRecordObservationSource.ts` (observations from Notes and Evidence), `Related to {label}` filter wording from session-held subject labels | Hand-check list in Section 9 passes |
| V-01 | Registry-derived tests and new rows | WS-V | Done: six new browser rows and one edited | C-01 | Agent | `internal/platform/viewschema/registry_test.go` and `inspectorCapabilityResolver.node.test.ts` derive expectations from the registry; `TestValidateViewInspectorRegistryRules`; new client rows `record_context_entry_eligibility_8e5ed65b14`, `related_record_open_control_f7eb81765d`, `record_observation_source_d5cd15f599`; new titles for Workflow groups, the hand-off, the Return origin, the Details gate, the command family, the Host assessment entry, and the filter wording | No test pins a group count |
| V-02 | Final verification | WS-V | Done. The last check ran on 2026-12-03 after the closing remediation. | B-02, F-03, V-01 | Agent | `.cartulary/test-results/20261203T175834Z-p2748488`; the acceptance evidence table in Section 9 | Check passes; AC-619 through AC-628 each name a row |
| D-01 | User guides, Appendix H, draft retired | WS-D | Done 2026-12-03 | V-02 | Agent | Appendix H §3C already states the adopted behavior; no file under `docs/user_guides` or `docs/guides` describes a proposal; the superseded draft is removed and Appendix E says so | No guide describes a proposal |
| F-04 | One Commands descriptor for every admitted feature group (N-4) | WS-F | Done 2026-12-03 | F-02 | Agent | `inspectorHomeFeatures` in `inspectorCapabilityResolver.ts`; `WorkbookInspectorHomeCommand` and the shared record command in `presentation/WorkbookInspectorActions.tsx`; the section reveal context the shell provides | Rows and home commands partition the admitted groups of every surface |
| F-05 | Design §12.7A presentation items (N-5) | WS-F | Done 2026-12-03 | F-03 | Agent | `arrival` on the workbench and the `Navigation updates` status region; `scopeNote` on a related-record query entry, shown in the chip description and the Filters panel; the overlay band checked by a browser row | One announcement; the scope sentence is reachable; the overlay closes before the destination takes focus |
| C-05 | One authored label for each feature key | WS-C | Done 2026-12-03 | C-04 | Agent | 147 labels rewritten in the 17 view schemas; regenerated outputs | No label is a title-cased key; a key has the same label on every surface |

## 9. Verification plan

- Documentation slices: `make lint-markdown`.
- Contracts: `make generate`, `make openapi-compatibility-check`,
  `make source-check CHECK=generated`, `CHECK=schema` (again after generate),
  `CHECK=catalog`. Sweep hand-built fixtures, including ci-only rows, for new
  required members. Edit the view-schema files with a JSON-aware script.
- Rows: `make task-guide OWNER=<owner> DETAIL=rows`, then
  `make test-slice OWNER=<owner> ROWS=<ids>` for `platform.viewschema`,
  `harness.generated_artifacts`, `platform.viewquery`, `module.projections`,
  `module.workbook`, `module.savedviews`, `package.view_contracts`,
  `package.protocol_ts`, `web.workbook`, `module.imports`, `module.indicators`.
- Lints as touched: `make lint CHECK=go|types|frontend|protocol|backend-boundary`,
  plus `CHECK=scripts` when a module under `tools/` changes.
- Browser: `make browser-e2e SUITE=functional|accessibility`. Visual goldens
  only through the update target, with a recorded trigger.
- By hand in the running app: from a Host, show related Timeline rows and
  Return; open a linked task from a Status Review; create an assessment from a
  Host; open the import source from an imported Timeline row; confirm typing
  and paste are unaffected with Record open.
- Final: `make test-affected TARGET=check`, then one `make check`. No source
  edits while a harness run is live.

### Acceptance evidence

Each criterion names the cataloged rows that exercise it. "Partly" means a
named part of the criterion has no row yet. The rows passed in the runs the
execution ledger records; none of this is release evidence.

| Criterion | Rows | Covered |
| --- | --- | --- |
| AC-619 registry completeness | `harness.generated_artifacts` rows for `TestValidateViewInspectorRegistryRules` and the contractgen completeness test; `platform.viewschema` registry row; `web.workbook.regression.decision_supersession_canonical_composition` (resolver tests derived from the emitted contracts) | Yes |
| AC-620 related-record predicate | `platform.viewquery` row for `TestDecode_RelatedRecordPredicate`; `module.projections` row for `TestRelatedRecordFilterSQL`; `module.workbook.catalog.related_record_predicate_public_contract_f2dbf9f70d` | Yes. The integration row seeds a record related only through an Indicator observation, through an unresolved and then a dismissed mention, and through a removed link; none matches. `module.projections.query.related_record_predicate_plan_is_operand_driven_ec8170002c` measures the plan. |
| AC-621 pivots | Generator rules in `harness.generated_artifacts`; `web.workbook.regression.inspector_declared_panel_behavior`; `web.workbook.regression.workbench_navigation_admission`; `module.workbook.browser.inspector_pivot_related_records_091288e57a` | Yes for the mechanism: one pivot (Hosts to Assessments) runs in a browser at the adjacent and overlay widths (`module.workbook.browser.inspector_overlay_pivot_announcement_0f4db9e07e`); the other pivots share the generator rule and the one dispatcher |
| AC-622 related-record opening | `web.workbook.regression.related_record_open_control_f7eb81765d`; the generic reference summary rows; `module.workbook.browser.inspector_related_record_open_74f812a97b`; `module.projections.query.compiled_surface_iteration3` (`TestReferenceCellMembers`) and `TestReferenceCellMembers_Integration` in the predicate contract row | Yes for opening, Return, and Open and inspect. A single record reference opens by the label and surface its own cell carries. Outside-query and unavailable outcomes rely on the existing `open` path rows. |
| AC-623 party pairs and Details gate | Party link rows of `web.workbook`; `web.workbook.regression.decision_supersession_canonical_composition` (Details gate title) | Partly: the gate is tested at the resolver, not through each inspector; the route's role refusal is existing server evidence |
| AC-624 unclaimed profile | `web.workbook.regression.record_context_entry_eligibility_8e5ed65b14`; `web.workbook.regression.inspector_declared_panel_behavior`; `package.view_contracts` entry title; `module.imports.browser.base_workbook_omits_unclaimed_import_assistant_6f271c8b42` | Yes. The browser row opens Record on a row of a Base-profile incident and asserts no `Open in` group, no record-context entry, and no `Open import source` text. |
| AC-625 zero requests before activation | `web.workbook.regression.record_context_entry_eligibility_8e5ed65b14`; `web.workbook.regression.inspector_declared_panel_behavior`; `web.workbook.regression.extension_availability_lifecycle_792bc604af`; `module.imports.browser.ir_corpus_source_history_reopens_the_exact_commi_ad005b7ffd` | Yes. The browser row counts requests to the Import route prefixes while Record opens, follows selection to a second row and back, and renders the entry: none. After activation it sees committed-source requests only. The lifecycle row shows that an eligibility check reserves no availability generation and the destination's first request reserves one (REQ-03-321 step 3). |
| AC-626 committed sources for record | `module.imports.browser.ir_corpus_source_history_reopens_the_exact_commi_ad005b7ffd` (also asserts the one announcement); `module.imports.browser.import_source_empty_state_for_typed_record_433f490a8a`; `web.workbook.regression.session_navigation`; `web.workbook.regression.workbench_navigation_admission` | Yes. The second row opens the Import source from a record that was never imported: the scope line, the owner's empty state, and Return and inspect. |
| AC-627 hot path with Record open | `module.timeline.measurement.typing_acknowledgment_with_record_open_e9efc08684`; `module.timeline.measurement.blank_row_creation_with_record_open_860cc1bcbe`; `web.workbook.regression.timeline_autosave_subscription_isolation` (Record-following title); `module.workbook.browser.open_grid_editor_survives_record_follow_5fba6eb4a4` | Yes. Measured on 2026-12-03 with every profile claimed and Record open on Details: typing acknowledgement p95 26.3 ms against 100 ms, blank-row creation p95 126 ms against 150 ms. The same host and tree with Record closed gave 26.6 ms and 128.2 ms. The unit title shows that following selection keeps the grid row objects and the open editor; the browser row shows the editor keeps focus and text and commits. One host and one run each; not release evidence. |
| AC-628 merge and supersede roles | Existing merge and supersession rows | Not re-run; the text records existing behavior |
| AC-629 committed-source presentation | `module.imports.browser.ir_corpus_source_history_reopens_the_exact_commi_ad005b7ffd` and the other Import browser rows | Existing rows; one edited and passing |
| Design §12.7 command and commit names | Generator rules in `harness.generated_artifacts` (a group label that differs from its registry row, and a `create_related.*` label without `New `, both fail); `web.workbook.regression.decision_supersession_canonical_composition` (create-command title); the shared form openers under `apps/web/e2e/support/workbook`, which assert that the command's name differs from every button in the content it opened | Yes |
| Design §12.7A narrow layout | `module.workbook.browser.inspector_connections_narrow_layout_1e4b03ee42` | Yes: group order, heading suppression, and `Open` controls present and unclipped at 320 CSS px and with text spacing. Semantic assertions, no golden. |

### Visual golden refresh record (2026-12-02)

- Accepted trigger: an adopted UI contract intentionally changed. Design
  0.7.0 §12.7A and Core 03 REQ-03-319 and REQ-03-321 move the Import source
  entry from Details to a Workflow `Open in` group.
- Semantic owner rows:
  `module.workbook.visual.capture_inspector_details_relationships_evidence_a56cae74ea`,
  `module.workbook.visual.contextual_task_decision_creation`,
  `module.workbook.visual.decision_supersession_review_recovery`,
  `module.workbook.visual.indicator_lifecycle_authoring`,
  `module.workbook.visual.indicator_observations_authoring`,
  `module.workbook.visual.timeline_capture_actions`,
  `module.entities.visual.capture_unresolved_token_resolved_chip_auto_reso_d3b74bd9d7`,
  `module.entities.visual.the_visual_harness_captures_unresolved_mention_a_4b882068c7`.
- Stable fixtures: `visual.fixture.base_inspector`,
  `visual.fixture.inspector_compact_actions`,
  `visual.fixture.mention_chip_state_matrix`,
  `visual.fixture.indicator_lifecycle_authoring`,
  `visual.fixture.indicator_observations_authoring`. The twelve contextual
  creation, supersession, and mention-chip grid captures are active captures
  with no registry entry.
- Changed goldens, 25 files under `apps/web/e2e/visual-goldens/`, each with
  the `-linux.png` suffix: `contextual-decision-authoring`,
  `contextual-decision-authoring-narrow`,
  `contextual-decision-references-narrow`,
  `contextual-task-request-authoring`,
  `contextual-task-request-authoring-narrow`,
  `contextual-task-request-references-narrow`, `decision-supersession-review`,
  `decision-supersession-review-narrow`, `entity-mention-chip-states`,
  `indicator-lifecycle-authoring`, `indicator-lifecycle-authoring-narrow`,
  `indicator-observation-authoring`, `indicator-observation-authoring-narrow`,
  `record-relationships-mention-chips`, `timeline-supersession-authoring`,
  `timeline-supersession-review`, `timeline-supersession-review-narrow`,
  `workbook-inspector-attached-edit`, `workbook-inspector-compact-actions`,
  `workbook-inspector-details`, `workbook-inspector-history`,
  `workbook-inspector-public-error`, `workbook-inspector-relationships`,
  `workbook-inspector-retained-draft`, `workbook-inspector-rollback-preview`.
  `tools/frontend_visual_golden_manifest.json` was regenerated by the update.
- Viewport, browser zoom, masks, scroll normalization, and screenshot scope:
  unchanged.
- Review outcome: every changed image was compared with its diff before the
  update. `workbook-inspector-details` loses the Import history row and its
  fields move up. `workbook-inspector-compact-actions` gains the `Open in`
  heading, the `Open import source` row, and its outcome line. The other 23
  keep their layout and content; their inspector text shifts by a pixel or
  less because the Details block above the captured region is one row
  shorter. No clipping, overflow, missing content, or focus change was seen.
- Runs: baseline `.cartulary/test-results/20261202T231247Z-p1418166` (8 rows
  failed on pixel comparison only), update
  `.cartulary/test-results/20261202T231920Z-p1439017`, first validation
  `.cartulary/test-results/20261202T232251Z-p1455267` (passed), second
  validation `.cartulary/test-results/20261202T232619Z-p1471178` (passed).
- Not captured by any golden: the desktop Workflow group headings, a pivot
  row, the item `Open` controls, and the Host assessment form. Design §12.7A
  asks for validation of group order and of `Open` controls at 320 CSS px;
  no visual row exists for either.
### Visual golden refresh record (2026-12-03)

- Accepted trigger: an adopted UI contract intentionally changed. Design
  0.7.1 §12.7 names a command for the opening (`New …`) and a form's primary
  action for the commit (`Create …`). Core 01 REQ-01-615a, as amended on
  2026-12-03, opens every reference by the surface its own item or cell
  carries.
- Semantic owner rows:
  `module.workbook.visual.capture_inspector_details_relationships_evidence_a56cae74ea`,
  `module.workbook.visual.coordination_create_authoring_recovery`,
  `module.workbook.visual.note_create_authoring_recovery`.
- Stable fixtures: `visual.fixture.base_inspector`,
  `visual.fixture.inspector_compact_actions`,
  `visual.fixture.inspector_narrow_technical_details`,
  `visual.fixture.contextual_coordination_creation`. The two linked-note
  captures are active captures with no registry entry.
- Changed goldens, 10 files under `apps/web/e2e/visual-goldens/`, each with
  the `-linux.png` suffix: `coordination-handoff-authoring`,
  `coordination-lesson-authoring`, `coordination-status-review-authoring`,
  `linked-note-authoring`, `linked-note-authoring-narrow`,
  `workbook-inspector-compact-actions`, `workbook-inspector-history`,
  `workbook-inspector-narrow-technical-details`,
  `workbook-inspector-public-error`, `workbook-inspector-rollback-preview`.
  `tools/frontend_visual_golden_manifest.json` was regenerated by the update.
- Viewport, browser zoom, masks, scroll normalization, and screenshot scope:
  unchanged. `coordination.visual.spec.ts` changed only where it asserted a
  legend by its old text.
- Review outcome: every changed image was compared with its golden and its
  diff before the update. Seven show the renamed text and nothing else. The
  three coordination captures and the two linked-note captures show the new
  legend (`New handoff`, `New lesson`, `New status review`, `New linked note`);
  the linked-note submit reads `Create linked note` and is wider, so
  `Close draft` and `Discard draft` sit further right.
  `workbook-inspector-compact-actions` and
  `workbook-inspector-narrow-technical-details` show the renamed command rows
  in the same positions. The three History captures keep their content and
  layout; their text shifts by a pixel or less. No clipping, overflow, missing
  content, or focus change was seen.
- Cause of the History shift, measured: the Details block above the captured
  region is 69.19 px taller. Its `Attached Evidence` row now carries the two
  Open controls of the attached item, because Details opens every item by the
  surface the item carries; before, it offered Open only for a field with a
  reference-registry entry. The anchored panel's offset from the pixel grid
  moves from -0.39 px to -0.20 px. The measurement ran the owner row with a
  layout probe at commit `2044a0894` in a temporary worktree, where every
  capture matched its golden
  (`20261203T173658Z-p2662829`, in that worktree and not retained), and in the
  working tree (`.cartulary/test-results/20261203T172919Z-p2653222`), and compared the two trees.
  Replacing the new labels with the old ones in the page changed no geometry.
- Runs: baseline `.cartulary/test-results/20261203T171959Z-p2627801` (3 rows failed on pixel
  comparison only, 10 captures), update `.cartulary/test-results/20261203T174636Z-p2676229`, first
  validation `.cartulary/test-results/20261203T174955Z-p2693402` (passed), second validation
  `.cartulary/test-results/20261203T175309Z-p2711864` (passed).
- An earlier update on the same day (`.cartulary/test-results/20261203T161402Z-p2369792`) failed and
  wrote no golden: `coordination.visual.spec.ts` still asserted the legend
  `Create Communications Log`. The two runs after it failed for the same
  reason.
- Not captured by any golden: the Open controls of the `Attached Evidence` row
  in Timeline Details. A unit assertion covers them
  (`web.workbook.regression.related_record_open_control_f7eb81765d`, run root
  `.cartulary/test-results/20261203T174539Z-p2675264`).

## 10. Execution ledger

| Date | Step | Command or action | Result |
| --- | --- | --- | --- |
| 2026-12-02 | Review and first proposal | Units A, B, C inserted as proposed text; companions drafted | Not adopted |
| 2026-12-02 | Stale adopted statements corrected on the owner's instruction | Core 00 Network Flow row; REQ-01-544; Extensions Table 6-A; Extensions 0.14.9, Network Flow 10.0.1 | `make lint-markdown` passed |
| 2026-12-02 | Plan approved; D1 through D3 decided | None | Recorded in Section 3 |
| 2026-12-02 | P0: adoption ledger, key ledger, proposal revised, companions aligned | Edits to Core 00 through Core 04, design, domain, Appendices A, D, E, F, H, the draft file, this tracker | Proposed text only; additive against `61a3a548a` apart from the three corrections above |
| 2026-12-02 | P0 verification | `make lint-markdown` | Passed; 131 files checked |
| 2026-12-02 | Owner adoption | "Adopt all three" | Recorded in Core 00 §1 and the adoption ledger |
| 2026-12-02 | P1: fold, hygiene, companions, Network Flow summaries | Scripted edits to Core 00 through Core 04, design (0.7.0), domain, Appendices A, D, E, F, H, Network Flow | `make lint-markdown` passed |
| 2026-12-02 | Contracts slice 1 (C-01 with C-02) | `make generate`; `make source-check CHECK=generated`, `CHECK=schema`, `CHECK=catalog`; `make test-slice` for `harness.generated_artifacts` (contractgen row), `platform.viewschema` (registry row), `web.workbook` (77 inspector, feature and party rows), `module.workbook` (inspector model row), `package.view_contracts`, `package.protocol_ts` (entrypoints row); `make lint CHECK=types`, `CHECK=go`, `CHECK=frontend` | All passed. Browser rows not run. |
| 2026-12-02 | Server slices B-01 and B-02 | `make generate`; source checks; `make lint CHECK=go`, `scripts`, `backend-boundary`; every Go row of `module.assessments`, `module.entities`, `module.projections`, `module.artifacts`, `module.tasksdecisions`, `module.timeline`, `module.workbook`, `module.evidence`, `module.savedviews`, `platform.viewquery`, `platform.viewschema`, `harness.generated_artifacts` | All passed after three test-helper fixes and one conflict-preview fix. New row `module.workbook.catalog.related_record_predicate_public_contract_f2dbf9f70d` passes. |
| 2026-12-02 | Contracts slice C-04 | `make generate`; source checks; `make lint CHECK=types`, `go`, `frontend`; contractgen row; `platform.viewschema`; `package.view_contracts`; `package.protocol_ts`; 74 `web.workbook` inspector and feature rows | All passed with the four groups held back. With them emitted, three client guard tests fail because no handler exists; that is the intended signal. |
| 2026-12-02 | Client pivot and related-record opening | `make format`; `make generate`; `make lint CHECK=types`, `frontend`; every vitest row of `web.workbook` (340) and `module.workbook` (26) | All passed. Two presentation tests lost a pinned total and a role assumption that pivots made false. |
| 2026-12-02 | Merge and supersede characterisation | Read-only review of the entity merge controller and the Timeline and Decision supersession editors | Facts recorded in REQ-03-322; no test run |
| 2026-12-02 | Client hand-off, Workflow groups, Details gate, Open controls | `make generate`; `make format`; `make lint CHECK=types`; every vitest row of `web.workbook`, `module.workbook`, `package.view_contracts` | Passed after three exact-equality expectations took the new item surface member. `import-assistant.spec.ts` edited for the Workflow entry; not run. |
| 2026-12-02 | Defect found and fixed in the pivot work | The generic and Host and Identity compositions always set `pivot_target_unavailable`, a leftover from when pivots could not run, so every pivot rendered disabled in the app although its unit test passed | Token removed from both compositions. No browser row covered a pivot; one is owed under V-02. |
| 2026-12-02 | First browser evidence | `make test-slice` for `module.workbook.browser.inspector_pivot_related_records_091288e57a` (new), `module.imports.browser.ir_corpus_source_history_reopens_the_exact_commi_ad005b7ffd` (edited), `module.imports.browser.base_workbook_omits_unclaimed_import_assistant_6f271c8b42` | All three pass. The pivot row shows the Show related group, exactly the related assessment, the `Related to` filter name, and Return restoring the host. |
| 2026-12-02 | Defect found by the Import browser row and fixed | A hand-off from an inspector opened through the row menu recorded a Return origin with no record anchor, because the grid held no active cell; `Return and inspect` was then disabled | Navigation that starts in the Record destination now anchors its origin on the inspected record (`handOff` and `pivot` take the selected record). Unit title added; the browser row passes. |
| 2026-12-02 | Functional browser suite | `make browser-e2e SUITE=functional`, run root `.cartulary/test-results/20261202T225044Z-p1315906` | 403 of 404 rows passed. `module.networkflow.browser.cisco_flow_search_upload_builds_and_saves_the_co_06fe25b179` failed inside its own `waitForResponse` predicate (a response body read after navigation), in a spec this work does not touch. It passed when re-run alone (`20261202T230354Z-p1366977`). Treated as a load-sensitive race, not a regression. |
| 2026-12-02 | Accessibility browser suite | `make browser-e2e SUITE=accessibility`, run root `.cartulary/test-results/20261202T230700Z-p1375214` | All 57 rows passed, with the plain-group Workflow markup |
| 2026-12-02 | Stateful browser suite | `make browser-e2e SUITE=stateful`, run root `.cartulary/test-results/20261202T231023Z-p1391994` | All 59 rows passed |
| 2026-12-02 | Visual goldens | Baseline `make browser-e2e SUITE=visual`, `make browser-e2e-visual-update`, then two ordinary visual runs | 25 goldens refreshed; both validations passed. See the refresh record above. |
| 2026-12-02 | Source checks on the final tree | `make generate`; `make source-check CHECK=generated`, `schema`, `catalog`; `make lint-markdown` | Passed after one regeneration: a catalog title added after the previous `make generate` had left the topology inputs stale |
| 2026-12-02 | First final check | `make check`, run root `.cartulary/test-results/20261202T233133Z-p1496802` | 1,910 of 1,911 rows passed. `web.architecture.boundary_support.source_ownership_policy_suite_80cf87ef19` failed: the seven TypeScript files this work adds were not in `tools/frontend_source_ownership.json`. They are now registered under `web.workbook`, and the row passes alone (`20261202T233856Z-p1545763`). |
| 2026-12-02 | Final check | `make check`, run root `.cartulary/test-results/20261202T233932Z-p1549296` | Passed: 387 units, 1,911 rows; 331 units came from the exact cache and 25 ran again after the manifest edit |
| 2026-12-02 | Functional rows on the final Workflow markup | `make test-slice` for the pivot row and the Import source-history row | Both pass. The full functional suite ran before the plain-group change; the accessibility, stateful, and visual suites ran after it. |
| 2026-12-02 | Workflow groups made plain groups | Headed groups are reset fieldsets named by their heading; a lone group has no name and no heading | `make format`, `make lint CHECK=types`, `CHECK=frontend`, and the declared-panel unit row pass |
| 2026-12-02 | Go rows after the registry change | Every Go row of `harness.generated_artifacts`, `platform.viewschema`, `module.workbook`, `module.entities`, `module.artifacts`, `module.evidence`, `module.assessments` | All passed |
| 2026-12-02 | Assessment from Hosts and Identities; observations from Notes and Evidence; four held-back groups emitted | Registry rebuilt (diff checked: four groups only); `make generate`; `make source-check CHECK=generated`, `schema`, `catalog`; `make lint CHECK=types`, `frontend`, `go`, `scripts`; every vitest row of `web.workbook` (343), `module.workbook` (26), `package.view_contracts`, `package.protocol_ts` | All passed |
| 2026-12-03 | Feature labels (C-05) | Scripted rewrite of 147 labels in the 17 view schemas; `make generate` | Passed. Before this, command rows and Commands showed title-cased keys such as `Surface Pivot Timeline` and `Indicator Observations Manage`. |
| 2026-12-03 | Commands descriptors and presentation items (F-04, F-05) | `make format`; `make generate`; `make lint CHECK=types`; `make test-slice OWNER=web.workbook`, run root `.cartulary/test-results/20261203T024722Z-p1626716` | Passed |
| 2026-12-03 | New browser rows, first run | `make test-slice OWNER=module.workbook` for five rows, run root `.cartulary/test-results/20261203T025317Z-p1638512` | Four passed: the overlay pivot with its announcement and scope note, the Note and Evidence observations, and the existing pivot row. `module.workbook.browser.inspector_related_record_open_74f812a97b` failed: an assessment's Subject showed no Open control. |
| 2026-12-03 | Defect found by the related-record browser row and fixed | `assessment.subject_ref` has no reference-registry entry, so the Core 01 REQ-01-615a rule for it was not implemented and Details offered nothing to open | `inspectorTypedSubjectRecords` resolves the surface from `assessment.subject_type`. A unit title was added, and the row passes (`.cartulary/test-results/20261203T025651Z-p1653897`). |
| 2026-12-03 | Defect found while writing that row and fixed | Related-record opening recorded a Return origin with no record anchor when the grid held no active cell, the gap fixed on 2026-12-02 for pivots and hand-offs | `open` takes the inspected record, like `pivot` and `handOff`. Unit expectations were updated. |
| 2026-12-03 | Host assessment and Import hand-off rows | `make test-slice OWNER=module.assessments ROWS=module.assessments.browser.host_starts_assessment_ba13cbd95c` (`.cartulary/test-results/20261203T025735Z-p1659097`); `make test-slice OWNER=module.imports` for the source-history and unclaimed-profile rows (`.cartulary/test-results/20261203T025757Z-p1663415`) | All passed. The source-history row now asserts the one announcement. |
| 2026-12-03 | Predicate plan measured (N-2) | New row `module.projections.query.related_record_predicate_plan_is_operand_driven_ec8170002c`: 300 Timeline rows, 120 tasks, one host linked from 60 tasks; the engine's own statement under `EXPLAIN (ANALYZE, BUFFERS)`; run root `.cartulary/test-results/20261203T030440Z-p1680107` | Defect found. The link lookup named the surface row's incident column, so it ran once for every surface row: 300 loops and 3,732 shared buffer hits on the Timeline case with sequential scans withheld. |
| 2026-12-03 | Per-row lookup fixed | `appendRelatedRecordFilter` scopes the lookup and the operand check by the statement's incident parameter | Each link scan runs once (`loops=1`). The source direction uses `record_links_incident_src_record_fk_idx` and the destination direction uses `record_links_incident_dst_record_fk_idx`, each with an index condition on the operand. The operand check is one initial plan with 5 buffer hits. The row passes (`.cartulary/test-results/20261203T030818Z-p1684572`). No new index is needed. |
| 2026-12-03 | Lints and affected rows after the SQL change | `make lint CHECK=go`, `backend-boundary`, `frontend`, `types`, `scripts`; `make test-slice` for the predicate integration row and the pivot browser row; `make test-slice OWNER=module.projections`, `OWNER=web.workbook`, `OWNER=package.view_contracts` | All passed |
| 2026-12-03 | Visual goldens after the label and presentation changes | `make browser-e2e SUITE=visual`, run root `.cartulary/test-results/20261203T031051Z-p1708223` | All 48 rows passed with no differing capture. No golden changed, so no refresh was needed. |
| 2026-12-03 | Draft retired (D-01) | `git rm docs/handoffs/ui-ux/inspector-workflow-entry-amendment-draft.md`; Appendix E sentence updated | Done |
| 2026-12-03 | Source checks | `make source-check CHECK=generated`, `schema`, `catalog` | Passed |
| 2026-12-03 | Browser suites on the final tree | `make browser-e2e SUITE=accessibility` (`.cartulary/test-results/20261203T031516Z-p1729879`), `SUITE=stateful` (`.cartulary/test-results/20261203T031803Z-p1744817`), `SUITE=functional` (`.cartulary/test-results/20261203T032014Z-p1769628`) | All passed: 57, 59, and 409 rows. The functional suite includes the six rows this work adds. |
| 2026-12-03 | Final check | `make check`, run root `.cartulary/test-results/20261203T033244Z-p1816015` | Passed: 387 units, 1,912 rows |
| 2026-12-03 | Closing plan approved; D4 through D7 decided | None | Recorded in Sections 3 and 14 |
| 2026-12-03 | Closing P1 through P4 | Section 14 lists what each phase changed. After P4: `make source-check CHECK=generated`, `schema`, `catalog`; `make lint CHECK=go`, `frontend`, `scripts`; `make browser-e2e SUITE=accessibility` (`.cartulary/test-results/20261203T154708Z-p2230316`), `SUITE=stateful` (`.cartulary/test-results/20261203T154955Z-p2245681`), `SUITE=functional` (`.cartulary/test-results/20261203T155209Z-p2270799`); `make check` (`.cartulary/test-results/20261203T160430Z-p2318420`) | All passed. `make browser-e2e SUITE=visual` (`.cartulary/test-results/20261203T154354Z-p2211916`) failed on the renamed text, as expected before a refresh. |
| 2026-12-03 | P5 contract, registries, and rows | `contracts/performance/ac627.v1.json`; the interaction schema, the fixture profile bindings, two verification owners and two measurement rows; `make generate`; `make format`; `make lint CHECK=types` | Passed |
| 2026-12-03 | P5 measurement rows, first runs | `make test-slice OWNER=module.timeline ROWS=…`, one row at a time; run roots `.cartulary/test-results/20261203T163150Z-p2429327`, `.cartulary/test-results/20261203T163433Z-p2434586`, `.cartulary/test-results/20261203T164301Z-p2442156` | Each test passed and each run failed in fixture cleanup: `[RUNTIME-CLEANUP] stage=browser_clone cause=internal`. The lease artifact recorded the session and database steps as failed and the bucket step as complete. |
| 2026-12-03 | Harness defect found and fixed | Since `fccdf0deb` (2026-11-26), `tools/harness/browser/browser-acquisition.mjs` built the lease-cleanup child with the object-store names only, so the Postgres steps of `performancefixturelifecycle.CleanupLease` had no administration connection. No retained run had retired a real performance fixture clone since the `release-measure` runs of 2026-11-25; the leases that `check` and `ci` write come from the harness's own lifecycle tests. | The launcher forwards `CARTULARY_PGTEST_ADMIN_DSN` by name, and the acquisition test asserts the child's environment. `make harness-contract SUITE=ui-review` (`.cartulary/test-results/20261203T165826Z-p2458254`) and `SUITE=regression` (`.cartulary/test-results/20261203T171708Z-p2531865`, 44 units) passed. The next fixture-owning run recovered the three stranded runtimes at startup. Two `make test-run-recover` attempts made before the fix failed and changed nothing. |
| 2026-12-03 | P5 measurement rows after the fix | `make test-slice OWNER=module.timeline` for the typing row (`.cartulary/test-results/20261203T170003Z-p2499577`), the blank-row row (`.cartulary/test-results/20261203T170256Z-p2504760`), and the two existing rows as a baseline (`.cartulary/test-results/20261203T170611Z-p2510066`) | All passed with every cleanup step complete. Results are in Section 14. |
| 2026-12-03 | AC-627 second sentence | Unit title in `web.workbook.regression.timeline_autosave_subscription_isolation` (`.cartulary/test-results/20261203T171531Z-p2526758`); browser row `module.workbook.browser.open_grid_editor_survives_record_follow_5fba6eb4a4` (`.cartulary/test-results/20261203T171547Z-p2527463`) | Both passed |
| 2026-12-03 | Checks after P5 | `make generate`; `make format`; `make source-check` (`.cartulary/test-results/20261203T171906Z-p2623938`); `make lint CHECK=scripts`, `frontend`, `types` | Passed |
| 2026-12-03 | Visual goldens after the naming and reference changes | Baseline, layout comparison against commit `2044a0894`, `make browser-e2e-visual-update`, two ordinary visual runs | 10 goldens refreshed; both validations passed. See the 2026-12-03 refresh record. |
| 2026-12-03 | Details Open controls on a collection with no registry entry | Assertion added to `web.workbook.regression.related_record_open_control_f7eb81765d`; `make test-slice OWNER=web.workbook ROWS=…` (`.cartulary/test-results/20261203T174539Z-p2675264`) | Passed |
| 2026-12-03 | Browser rows that use the coordination form helper, which changed after the suites ran | `make test-slice OWNER=module.workbook` for four accessibility rows, five functional rows and one stateful row; run root `.cartulary/test-results/20261203T175713Z-p2728856` | All 10 passed. Since the three suites ran after P4, no client or server behaviour changed: the later changes are tests, browser test support, the AC-627 performance contract with its generated projections, and harness tooling. |
| 2026-12-03 | Source checks on the final tree | `make source-check`, run root `.cartulary/test-results/20261203T175817Z-p2745487` | Passed |
| 2026-12-03 | Final check | `make check`, run root `.cartulary/test-results/20261203T175834Z-p2748488` | Passed: 387 units, 1,912 rows; 319 units came from the exact cache and 37 ran again |
| 2026-12-03 | Owner removed the formative study requirement (D8) | Gap G18, work item D-02, and completion criterion 10 deleted from this tracker; the status lines follow. | `make lint-markdown` passed |
| 2026-12-03 | Owner removed the formative protocol itself (D8) | The "Formative analyst protocol" section of Appendix D and its two other mentions there; the clause of the Design §12.7A rationale that cited it; the study note and one disclaimer phrase in `docs/handoffs/ui-ux/workbook-workbench-implementation.md`; one editorial-patch row in the Core 00 ledger. No document version changes. | `make lint-markdown` passed |

### Compatibility notes

- Timeline stores its collection items in `timeline_grid_projection`. Rows written before the item-surface change lack `view_schema_id` on evidence and resolved-mention items until the incident's projection is rebuilt. A fresh environment needs nothing. No compatibility reader is added.
- Discovery no longer emits the pruned keys. A client older than this work omits the pivot, open-record, and added groups under `unsupported_feature_behavior=omit_feature`.
- Timeline items written before the item-surface change show their related record as unavailable to open until the projection is rebuilt, because the client never guesses a surface.
- The `party_text_unavailable` disabled condition left the public enum. The OpenAPI change-set records it as breaking against 1.0.0.

## 11. Open questions and blockers

| ID | Item | Owner | Blocks |
| --- | --- | --- | --- |
| Q-1 | Whether a typed link can target a merged record, and whether bundle import preserves record identifiers. Partly answered: the active-link view already excludes deleted endpoints, and a merged Host or Identity keeps its record envelope with state `merged`, so the predicate checks that state explicitly. | Agent, before B-02 | Predicate edge-case tests |

Resolved on 2026-12-03: B-2 (the measured plan needs no new index), N-1
(browser rows exist for related-record opening, the Host assessment entry, and
observations from Notes and Evidence), N-2 (plan measured), N-4 (every admitted
feature group has one Commands descriptor), and N-5 (the announcement, the
scope sentence, and the overlay band).

Resolved on 2026-12-03 by the closing remediation (Section 14): Q-2 (Table 5-B
cites REQ-RPT-055 through 061 and REQ-RPT-016, recorded as a citation
correction under D5), Q-3 (the stale Reference Pack section is deleted from
Core 03), Q-4 (REQ-03-321 step 3 reserves nothing at activation), N-3 (commands
read `New …` and commits read `Create …`, enforced by the generator), N-6 and
N-7 (a single record reference carries its label and surface in its own cell;
the client constant is gone), and N-8 (Section 9 names a passing row for each
evidence gap; the layout items are covered by semantic assertions at 320 CSS
px, not by new goldens).

## 12. Follow-ons, not scheduled

| ID | Follow-on | Prerequisite |
| --- | --- | --- |
| F1 | Atomic evidence association: a create input that mirrors `coordination.source_record_id`, replacing the two-write recovery path, and letting Hosts, Identities, and Task Requests request evidence. | Evidence owner amendment |
| F2 | Network Flow hand-off from an Indicator. | A cross-table row view or seedable filter in the Network Flow workspace; a contribution change that alters its backup binding digest |
| F3 | Reserved entries: reference-pack lookup and report citation. | An owner contract that admits a Core record identifier |
| F6 | Sorting Assessments by the subject's label. `assessment.subject_ref` left the sort fields under D6, because the label is computed at query time. | A materialised label for the subject |
| F4 | Merge candidates independent of the working query. Today the loser is chosen from the entity rows the surface holds, so a duplicate outside the current filter cannot be picked. The two supersede flows already read candidates from the server. | A bounded entity candidate read like the Decision one; REQ-03-322 changes with it |

## 13. Binary completion criteria

1. The Core 00 adoption ledger has a row that adopts the inspector connection
   amendments, and no Core document carries a "proposed" marker for them.
2. `contracts/view-inspector/index.json` holds a complete binding for every
   emitted key, and the generator fails when a key, seed, or panel placement
   cannot be justified.
3. Discovery emits exactly the keys in Section 5.1 and none in Section 5.2.
4. Every pivot returns the linked fixture rows and no others, and an operand
   that is absent, deleted, merged, or in another incident returns no rows.
5. Every related-record item opens on its base surface in one activation, and
   Return restores the origin.
6. With the Import profile unclaimed, no record-context entry renders, and
   opening Record issues no request to a profile route family.
7. Every emitted key has exactly one client handler, and no test pins a
   feature-group count.
8. AC-619 through AC-628 each name a cataloged test row that passes.
9. One `make check` passes on the final tree.

## 14. Closing remediation (2026-12-03)

The plan covers six gaps: G-C1 REQ-03-321 step 3, G-C2 command and commit
names, G-C3 Reporting Table 5-B, G-C4 the stale Reference Pack section, G-C5
missing conformance evidence, and G-C6 single record references.

| Phase | Content | Status | Evidence |
| --- | --- | --- | --- |
| P1 Specification | Core 03 REQ-03-321 step 3 reserves nothing at activation; the stale Reference Pack section is deleted; Appendix D follows; Reporting Table 5-B cites REQ-RPT-055 through 061; Core 01 REQ-01-615a is one rule for items and single references, with `display_text` and `view_schema_id` on the cell; `assessment.subject_ref` leaves the sort fields; Core 04 REQ-04-127a, AC-622 and AC-627 follow, with two predicate rows; Design 0.7.1 §12.7 naming contract; Core 00 paragraph and two ledger rows | Done | `make lint-markdown` passed |
| P2 Naming | `label` on every registry row; generator rejects a group label that differs and a `create_related.*` label without `New `; ten labels changed; one function derives each create form's commit text; shared opener assertion in the browser helpers | Done | Generator row, registry row, `web.workbook` unit rows, and one browser row per create-form opener passed |
| P3 Reference cells | Query engine adds `display_text` and `view_schema_id` to the cells of the five single record-reference fields from one SQL source; Evidence, which builds write rows from source state, takes the same members through `ReferenceMembersTx`; conflict facts store `value` only; `ViewCell` declares the members in OpenAPI and the socket schema; the client carries, presents, and opens by them; the hard-coded subject rule is deleted | Done | Go rows of eight owners, `TestReferenceCellMembers`, `TestReferenceCellMembers_Integration`, unit owners `package.view_contracts` and `web.workbook`, lints, source checks, and the related-record, pivot and assessment browser rows passed |
| P4 Evidence rows | AC-620 exclusions (observation, unresolved and dismissed mention, removed link); AC-624 absent entry by name; AC-625 zero Import requests before activation; AC-626 empty state; 320-pixel layout and text-spacing assertions; generation-reservation unit test for REQ-03-321 step 3 | Done | Each new row passed alone |
| P5 Timing | `contracts/performance/ac627.v1.json` with two predicates; the interaction schema admits both contracts, each with its own criterion and predicate set; the Import large-grid fixture profile binds the predicates, and the interactive adapter serves both large-grid profiles; two verification owners and two measurement rows on the `network_flow_claimed` runtime; `prepareMeasurement` opens Record on Details; a unit title and a browser row for the second sentence of AC-627 | Done | Typing acknowledgement with Record open: p50 18.2 ms, p95 26.3 ms, threshold 100 ms (`.cartulary/test-results/20261203T170003Z-p2499577`). Blank-row creation with Record open: p50 85.9 ms, p95 126 ms, threshold 150 ms (`.cartulary/test-results/20261203T170256Z-p2504760`). Record closed, same host and tree: 14.5 and 26.6 ms; 87.9 and 128.2 ms (`.cartulary/test-results/20261203T170611Z-p2510066`). Unit row `.cartulary/test-results/20261203T171531Z-p2526758`; browser row `.cartulary/test-results/20261203T171547Z-p2527463`. |
| P6 Verify and hand off | Visual golden refresh under the guide; targeted harness rows for the cleanup fix; one `make check` on the final tree; this tracker | Done | Visual refresh: update `.cartulary/test-results/20261203T174636Z-p2676229`; validations `.cartulary/test-results/20261203T174955Z-p2693402` and `.cartulary/test-results/20261203T175309Z-p2711864`, 48 rows each. `make harness-contract SUITE=regression` and `SUITE=ui-review` after the cleanup fix. Ten coordination browser rows (`.cartulary/test-results/20261203T175713Z-p2728856`). `make source-check` (`.cartulary/test-results/20261203T175817Z-p2745487`). `make check` (`.cartulary/test-results/20261203T175834Z-p2748488`): 387 units, 1,912 rows. Not rerun on the final tree: the full accessibility, stateful and functional suites, which passed after P4 (ledger). Not run: `make test-slice SUITE=beyond-check`, `ci`, `release-measure`, `release-check`. |

Deviations from the approved plan, with reasons:

- Evidence keeps its source-state row producer. The plan said to load Evidence
  rows through the compiled plan. Twelve integration rows then failed: writes
  and fixtures in seven modules read Evidence from source inside the write
  transaction, before a projection row exists. Evidence now takes the
  reference members from the same SQL (`ReferenceMembersTx`), so its write
  responses carry the cells a page carries.
- The record-reference test is a typed helper, not a generated flag.
  `isRecordReferenceField` in `packages/view-contracts` reads the field's
  `directReferenceContractId`; a unit test fails when a new reference contract
  is not classified. The generator cannot import the server's list without a
  bootstrap cycle.
- A referenced record that is deleted cannot be produced through the public
  routes (a referenced Party cannot be deleted, and a merge re-points an
  assessment). The integration test therefore covers present and null
  references; the absent-target case is covered at unit level.

Found during P5 and fixed, outside the plan:

- Fixture cleanup for a measurement row. The first runs of the new rows passed
  their tests and failed in cleanup with
  `[RUNTIME-CLEANUP] stage=browser_clone cause=internal`. The launcher
  `tools/harness/browser/browser-acquisition.mjs` passed the lease-cleanup
  child the object-store names only, so the session and database steps had no
  Postgres administration connection. The regression dates from `fccdf0deb`
  (2026-11-26) and reached every row that retires a real performance fixture
  clone; no retained run had done that since 2026-11-25. The launcher now
  forwards `CARTULARY_PGTEST_ADMIN_DSN`, and
  `tools/harness/browser/tests/test-browser-acquisition.mjs` asserts the
  child's environment. The existing measurement rows were run after the fix
  only; that they failed before it follows from the shared code path and was
  not observed.

A visible consequence of P3 that no plan line names:

- Timeline Details offers Open and Open and inspect on each item of
  `Attached Evidence`. Opening no longer depends on the reference registry, so
  a collection without a registry entry opens its items by the surface each
  item carries. The Evidence section already offered the same controls. A unit
  assertion covers the Details controls; no browser row or golden does.

Remaining after the closing remediation: Q-1 and follow-ons F1 through F4 and
F6. In the acceptance table, AC-623 and AC-628 stand as they did before the
closing plan, which did not list them. Nothing is committed after `2044a0894`.
