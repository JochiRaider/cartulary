# Inspector Workflow-Entry Remediation Tracker

Status: phases P0 through P4 are done as of 2026-12-02 and P5 verification is
mostly done. The work is one commit on local `main`, not pushed. The owner adopted
units A, B, and C together that day. Contracts emit the whole adopted
registry: 50 keys in 233 groups. The server serves the related-record
predicate and names each related item's base surface. The client runs every
pivot, opens related records from Details, Relationships, and Timeline items
without a surface chooser, presents Workflow in four groups, offers the Import
source as a Workflow `Open in` entry, gates Details submission on
`details.update`, creates an assessment from a Host or Identity, and takes
observations from Notes and Evidence. Unit rows, lints, source checks, and the
functional, stateful, and accessibility browser suites pass. Twenty-five
visual goldens were refreshed under the maintenance guide and validated twice.
One `make check` passes on the final tree. Still open: a measured predicate
plan, browser rows for several new paths,
three Design §12.7A presentation items, the Commands descriptors for
non-contextual feature groups, and the formative study. Sections 8 and 11
list each one.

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
| G18 Usability unproven | Run the Appendix D formative protocol with one pivot task and one hand-off task. | T D | None. | Results recorded here against the protocol thresholds. |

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
| WS-D Documentation and handoff | Design, domain, appendices, user guides, this tracker, formative study |

| Phase | Content | Depends on | Main risk | Exit criteria |
| --- | --- | --- | --- | --- |
| P0 Tighten and decide | Key ledger; proposal revised to D1 through D3; G9 through G11 text; adoption ledger | None | A pruned key had a real flow | Revised proposal has no open decision; `make lint-markdown` passes |
| P1 Adopt and clean | Fold the proposal into owner sections; Core 03 hygiene; subsystem patches; design, domain, appendices | P0 and the owner's adoption | Adoption assumed from tests | The ledger records adoption; no "proposed" marker for adopted text |
| P2 Contracts | Complete registry and generator checks; prune and add keys; predicate declarations; `record_location`; `record_context_entries`; OpenAPI | P1 | Generator refactor | `make generate` clean; `source-check` generated and schema pass |
| P3 Server | Predicate query kind and SQL; item base surface; locator and saved-view validation; measurement | P2 | Destination-side lookup cost | Targeted rows pass; plan evidence shows no index is needed, or DDL is authorized |
| P4 Client | Pruned bindings; party pair table; Workflow groups; open-record; pivot intent; assessment and observation entries; Import hand-off | P2; pivots and open-record also need P3 | Visual golden churn | Targeted unit, browser, and accessibility rows pass; goldens refreshed under the guide |
| P5 Verify | Affected-set review; one `make check`; evidence table for AC-619 through AC-628 | P3, P4 | Shared host load | Check passes; every criterion has a named row |
| P6 Close | Formative study; user guides and Appendix H; handoff; retire the draft file | P5 | Study needs participants | Section 12 criteria met |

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
| S-08 | Core 03 hygiene (G12) | WS-S | Done, one item left to its owner | S-06 | Agent | §21 moved after the party requirements; REQ-03-247 names five panels and the Record destination; the committed-source amendment is §22 with REQ-03-324 and AC-629 | The Reference Pack paragraph dated 2026-11-06 is untouched: see Q-3 |
| S-09 | Subsystem editorial patches (G13) | WS-S | Network Flow done; Reporting waits on Q-2 | S-06 | Agent | Network Flow Tables 4-A and 17-A, inside the uncommitted 10.0.1 patch; Table 17-A checked against `contracts/network-flow/routes.v1.json` | Each summary matches its section |
| C-01 | Registry v2 and whole-group generator check | WS-C | Done, merged with C-02 | S-07 | Agent | `contracts/view-inspector/index.json` (schema `cartulary.view_inspector_registry.v2`), `tools/contractgen/view_inspector_validation.go`, `tools/schemas/cartulary.view_inspector_registry.v2.schema.json` | The generator rejects a key without a row, a group that differs from its row, a read binding in Workflow, a missing panel read, a wrong `details.update`, and an unfilterable pivot seed |
| C-02 | Prune, `details.update`, party pairs | WS-C | Done | C-01 | Agent | The 17 view schemas, regenerated outputs | `make generate` passed |
| C-03 | Predicate declarations | WS-C | Done | C-01 | Agent | Seven view schemas declare `<prefix>.related_record` with `filter_ops=['eq']`. The generator requires the schema prefix, `eq` only, and a filter-only key. No source-only kind was needed: the key suffix is normative under REQ-01-709, and the public entry keeps its three members, so OpenAPI is unchanged. | Discovery lists seven predicates |
| C-04 | New vocabulary, pivots, open-record, entries | WS-C | Done: 50 keys, 233 groups emitted | C-02, B-01, B-02 | Agent | Registry gains `record_location`, `view_locate_route`, `evidence_metadata_route`, loses `party_text_unavailable`; 14 pivot groups; `relationships.open_record` on all surfaces; `record_context_entries` with the Import row, checked against profile route families and Import view targets; OpenAPI enums with three change-set entries (`c65e154f…`, `60eeb1ea…`, `516471ae…`) | OpenAPI compatibility passes inside `make generate`. The four groups that waited for client handlers were emitted with F-03. |
| B-01 | Item base surface | WS-B | Done; Go rows of eight owners pass | C-01 | Agent | `internal/platform/viewschema/base_surface.go` (one mapping derived from the view schemas); `queryengine/record_base_surface.go` (record and party references, assessment support references); Timeline evidence and resolved-mention items; Host and Identity party assignments; note associations use the same helper. Conflict previews carry no surface. | Every related item carries its surface or is unavailable |
| B-02 | Related-record predicate | WS-B | Done and verified by tests; plan measurement on the large fixture not done | C-03 | Agent | `internal/platform/viewschema/related_record.go`; `viewquery` record-identifier operand; `queryengine.appendRelatedRecordFilter` (operand-driven lookup over `active_record_links_v1`, row-local direct reference fields, explicit active and not-merged operand check) on the generic engine, Hosts, and Identities; SQL policy bindings; tests `TestDecode_RelatedRecordPredicate`, `TestRelatedRecordFilterSQL`, `TestRelatedRecordPredicate_Integration` | Targeted rows pass; plan evidence recorded |
| F-01 | Pruned bindings, `details.update`, pair table | WS-F | Done | C-02 | Agent | `features/parties/partyLinkModel.ts` (one binding per pair), `InspectorActionKey` type, `inspectorDetailsUpdateFeature` gating the generic, Host and Identity, and Timeline Details editors | Every emitted key has one handler |
| F-02 | Commands-only Workflow in four groups | WS-F | Done; passes the functional, stateful, and accessibility browser suites | F-01 | Agent | `WorkbookInspectorContextualActions.tsx` (groups in declared order, heading only when two groups hold a row), `workbookInspectorPresentationModel.ts` (group and Commands family derivation), the task state editor moved into the Change state group | Same grouping on every surface |
| F-03 | Pivot intent, open-record, assessment and observation entries, Import hand-off | WS-F | Done; one pivot and the hand-off run in a browser, the rest at unit level only (N-1) | C-04 | Agent | `navigation/WorkbookNavigationIntent.ts` (`pivot` entry), `useWorkbookWorkbench.ts` (`pivot` action: staged read under the seeded query, one Return origin), `inspectorCapabilityResolver.ts` (`surface_pivot` capability), `WorkbookInspectorDeclaredPanelList.tsx` (one dispatcher for every surface; unavailable without a seed), `WorkbookInspectorRelatedRecordOpen.tsx` (one `Open` and `Open and inspect` control, used by the generic reference summary, every Details reference field, Timeline evidence items, and resolved Timeline mentions), `WorkbookRecordContextEntries.ts` with the shell as destination owner (Import entry out of Details, one Return origin through `handOff`), `AssessmentAuthoringContent.tsx` and `openForSubject` (assessment from a Host or Identity), `useRecordObservationSource.ts` (observations from Notes and Evidence), `Related to {label}` filter wording from session-held subject labels | Hand-check list in Section 9 passes |
| V-01 | Registry-derived tests and new rows | WS-V | Unit level done; one new browser row and one edited (N-1 lists what has none) | C-01 | Agent | `internal/platform/viewschema/registry_test.go` and `inspectorCapabilityResolver.node.test.ts` derive expectations from the registry; `TestValidateViewInspectorRegistryRules`; new client rows `record_context_entry_eligibility_8e5ed65b14`, `related_record_open_control_f7eb81765d`, `record_observation_source_d5cd15f599`; new titles for Workflow groups, the hand-off, the Return origin, the Details gate, the command family, the Host assessment entry, and the filter wording | No test pins a group count |
| V-02 | Final verification | WS-V | Check passed; evidence table has gaps | B-02, F-03, V-01 | Agent | `.cartulary/test-results/20261202T233932Z-p1549296`; the acceptance evidence table in Section 9 | Check passes; AC-619 through AC-628 each name a row |
| D-01 | User guides, Appendix H, draft retired | WS-D | Not started | V-02 | Agent | `docs/guides`, Appendix H | No guide describes a proposal |
| D-02 | Formative study (G18) | WS-D | Not started | F-03 | Owner | Results in this file | Thresholds evaluated |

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
| AC-620 related-record predicate | `platform.viewquery` row for `TestDecode_RelatedRecordPredicate`; `module.projections` row for `TestRelatedRecordFilterSQL`; `module.workbook.catalog.related_record_predicate_public_contract_f2dbf9f70d` | Yes, except the Indicator-observation and unresolved-mention exclusions, which the integration test does not seed |
| AC-621 pivots | Generator rules in `harness.generated_artifacts`; `web.workbook.regression.inspector_declared_panel_behavior`; `web.workbook.regression.workbench_navigation_admission`; `module.workbook.browser.inspector_pivot_related_records_091288e57a` | Partly: one pivot (Hosts to Assessments) runs in a browser; the others are covered by the generator rule and the shared dispatcher only |
| AC-622 related-record opening | `web.workbook.regression.related_record_open_control_f7eb81765d`; the generic reference summary rows | Partly: no browser row opens a related record; outside-query and unavailable outcomes rely on the existing `open` path rows |
| AC-623 party pairs and Details gate | Party link rows of `web.workbook`; `web.workbook.regression.decision_supersession_canonical_composition` (Details gate title) | Partly: the gate is tested at the resolver, not through each inspector; the route's role refusal is existing server evidence |
| AC-624 unclaimed profile | `web.workbook.regression.record_context_entry_eligibility_8e5ed65b14`; `web.workbook.regression.inspector_declared_panel_behavior`; `package.view_contracts` entry title; `module.imports.browser.base_workbook_omits_unclaimed_import_assistant_6f271c8b42` | Partly: the browser row predates this work and does not assert the absent Workflow entry by name |
| AC-625 zero requests before activation | `web.workbook.regression.record_context_entry_eligibility_8e5ed65b14` (eligibility asks only local availability); `web.workbook.regression.inspector_declared_panel_behavior` (rendering opens nothing) | Partly: no browser row counts profile requests while Record opens |
| AC-626 committed sources for record | `module.imports.browser.ir_corpus_source_history_reopens_the_exact_commi_ad005b7ffd`; `web.workbook.regression.session_navigation`; `web.workbook.regression.workbench_navigation_admission` | Yes, except the empty state for a record with no committed source |
| AC-627 hot path with Record open | The existing `perf.typing_ack.v1` and blank-row measurement rows | Not run on this work |
| AC-628 merge and supersede roles | Existing merge and supersession rows | Not re-run; the text records existing behavior |
| AC-629 committed-source presentation | `module.imports.browser.ir_corpus_source_history_reopens_the_exact_commi_ad005b7ffd` and the other Import browser rows | Existing rows; one edited and passing |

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

### Compatibility notes

- Timeline stores its collection items in `timeline_grid_projection`. Rows written before the item-surface change lack `view_schema_id` on evidence and resolved-mention items until the incident's projection is rebuilt. A fresh environment needs nothing. No compatibility reader is added.
- Discovery no longer emits the pruned keys. A client older than this work omits the pivot, open-record, and added groups under `unsupported_feature_behavior=omit_feature`.
- Timeline items written before the item-surface change show their related record as unavailable to open until the projection is rebuilt, because the client never guesses a surface.
- The `party_text_unavailable` disabled condition left the public enum. The OpenAPI change-set records it as breaking against 1.0.0.

## 11. Open questions and blockers

| ID | Item | Owner | Blocks |
| --- | --- | --- | --- |
| B-2 | A destination-side link index, only if P3 measurement shows it is needed. New DDL needs explicit authorization. | Owner | Possibly B-02 |
| Q-1 | Whether a typed link can target a merged record, and whether bundle import preserves record identifiers. Partly answered: the active-link view already excludes deleted endpoints, and a merged Host or Identity keeps its record envelope with state `merged`, so the predicate checks that state explicitly. | Agent, before B-02 | Predicate edge-case tests |
| Q-2 | Reporting Table 5-B cites REQ-RPT-075..081 and 075..090 for party assignment. Those requirements cover slide chunking, graph consumption, and diagrams; party assignment is §12, REQ-RPT-055..061. The Core 03 row maps cleanly to 055..061. The Core 02 and Core 04 rows do not map by a simple shift, so the right ranges are the Reporting owner's call. A fix is an editorial patch with a Reporting version increment. | Owner | S-09 |
| N-1 | Browser evidence exists for one pivot, the Import hand-off with its Return origin, and the unclaimed-profile case. None exists yet for related-record opening from an item, the Host assessment entry, or observations from Notes and Evidence. | Agent | V-02 |
| Q-4 | REQ-03-321 step 3 says activation reserves the next availability generation and then opens the control. The client opens the control, and the destination's first request reserves the generation, as the Import button did before this work. Reserving at activation as well would drop in-flight Import responses for no gain. Either the step is reworded to "the destination's first request reserves", or the client adds the reservation. | Owner | Nothing |
| N-4 | Commands holds one descriptor for each contextual command and each record-context entry, with the family REQ-03-319 derives. It holds none for `panel_read`, `details.update`, `relationships.open_record`, the Details and Relationships patches, the task state editor, or the History actions, so "every admitted feature group contributes exactly one command" is not yet true. | Agent | AC-622 wording on Commands |
| N-5 | Three Design §12.7A items are not implemented: the polite announcement after a pivot or hand-off, a scope-summary sentence saying the list is related records and not a complete inventory, and close-before-navigate from the narrow-viewport overlay (not checked at that width). The filter chip does say `Related to {label}`. | Agent | Design conformance |
| N-3 | The command and the form's submit are both named "Create assessment" on Hosts and Identities, as on Assessments today. Two controls with one accessible name in one section is an accessibility finding for design review, not changed here. | Owner | Nothing |
| N-2 | Plan measurement of the predicate on `timeline_large_grid_snapshot_v2` with `EXPLAIN (ANALYZE, BUFFERS)` has not been done. What is established from the schema, not from a measured plan: both link directions are index-backed for an operand lookup (`record_links_active_src_lookup_idx` on source, `record_links_incident_dst_record_fk_idx` on destination), the active-link view joins `records` by key, and the direct-reference comparison is row-local on the surface's own projection, like any other unindexed filter. On that reading B-2 needs no new index. A measured plan would confirm it. | Agent | B-02 exit condition |
| Q-3 | Core 03 ends with a "Native Reference Pack coordinated amendment" paragraph dated 2026-11-06. It states Reference Pack 0.3.0 and bundle version 7 as current, which the 2026-11-08 adoption superseded. It carries no identifier and no interaction rule. Removing or renumbering it is the Reference Pack owner's call. | Owner | Nothing |

## 12. Follow-ons, not scheduled

| ID | Follow-on | Prerequisite |
| --- | --- | --- |
| F1 | Atomic evidence association: a create input that mirrors `coordination.source_record_id`, replacing the two-write recovery path, and letting Hosts, Identities, and Task Requests request evidence. | Evidence owner amendment |
| F2 | Network Flow hand-off from an Indicator. | A cross-table row view or seedable filter in the Network Flow workspace; a contribution change that alters its backup binding digest |
| F3 | Reserved entries: reference-pack lookup and report citation. | An owner contract that admits a Core record identifier |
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
10. The formative study results are recorded here.
