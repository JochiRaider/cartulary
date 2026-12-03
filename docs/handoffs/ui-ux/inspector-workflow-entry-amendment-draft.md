# Inspector workflow-entry amendment draft

Status: superseded on 2026-12-02. Nothing in this file is adopted, and it is no
longer the current proposal. The current proposed text is in Core 00 through
Core 04, and the work is tracked in
`docs/handoffs/inspector-workflow-entry-refactor-tracker.md`. This file is kept
for its findings (section 2) until the tracker's close phase retires it.

The owner decided three points after this draft was written, and sections 4
through 7 do not reflect them:

- Redundant per-field keys are pruned, not defined. The family rows, panel
  assignments and exact rows in sections 4.4 through 4.6, and the key semantics
  in section 5.3, are replaced by the key, variant and membership tables
  proposed in Core 01 §7.4.1A and by Core 03 REQ-03-320.
- The hand-off registry is Core-owned and binds to a route family the profile
  already declares. The Extensions companion in section 7.1 is withdrawn.
- The Network Flow hand-off is deferred. Section 7.2 is reserved for a later
  amendment and is not part of the current proposal.

Section 8 is also superseded: Core 03 REQ-03-322 and REQ-03-323 now close its
open items.

The original status text follows.

Draft for owner review, written 2026-12-02 against `main` at `61a3a548a`.
It proposes text for Core 01, Core 03 and Core 04 and lists the companion rows
other owners need.

Units A and B were inserted into Core 00, Core 01, Core 03 and Core 04 on
2026-12-02 as proposed, unadopted text beside the sections they amend. The
adopted registries, typed projections and implementation are unchanged. The
inserted identifiers are REQ-00-078, REQ-01-615a, REQ-01-709, REQ-01-710,
REQ-03-319, REQ-03-320, REQ-04-127a and AC-619 through AC-623.

Unit C was inserted the same way into Core 00, Core 01, Core 02, Core 03 and
Core 04 on 2026-12-02, as REQ-00-079, REQ-01-711, REQ-02-272, REQ-03-321,
REQ-04-171 and AC-624 through AC-627. Its Extensions companion is drafted in
section 7.1 of this file and is deliberately not inserted into the adopted
Extensions NLSpec. Identifiers are assigned for real only at adoption.

Companion entries were added on 2026-12-02 as proposed or explanatory text:
`docs/design.md` §16.6, two rows in `docs/domain.md` §20, Appendix A
(rationale), Appendix D (three illustrations), Appendix E §E.1.5, Appendix F
§F.7 and Appendix H §3C. The Network Flow companion is drafted in section 7.2
and, like the Extensions companion, is not inserted into its adopted document.

## 1. Purpose

The inspector is the row-context entry point for work that sits on top of rough
capture. Its registry is closed and well governed, but it cannot yet connect
pages or hand a record to a workflow the Base profile does not own. This draft
closes that without adding a panel, a workflow engine, inspector state, or any
capture prerequisite.

## 2. Findings this draft answers

| # | Finding | Where it shows |
| --- | --- | --- |
| F1 | Nine `surface_pivot.*` groups cannot execute. No pivot target lists a relationship field in `filter_fields`, and the typed projection seeds every pivot with `record_id`, which is a technical field and never filterable. | Core 01 §7.4.1–§7.4.9 `filter_fields`; REQ-01-310; `contracts/view-schemas/*.json` |
| F2 | Seventeen registered keys match no family row and have no exact row. The projection resolved them itself; six pivot-named keys are emitted as passive reads in the commands-only Workflow panel. | Core 01 §7.4.1A family table (L6057–6083) against the per-surface list (L6134–6152) |
| F3 | `party.reference.link`, `.clear` and `.clear_both` on Parties have no executable meaning. Party patches admit direct field values only (REQ-01-669) and a Party row cannot name the referencing record. The projection emits `clear_both` as a passive read, contradicting the `*.clear_both` family row. | Core 01 L6145, L6071; `cartulary.view.parties.v1.json` |
| F4 | Core 03 assigns work to the inspector that has no key: ordinary Details `Update`, Host and Identity party assignment (REQ-03-287a), indicator observations on Notes and Evidence (REQ-03-135, REQ-03-136), `Clear both` outside Parties (REQ-03-268). | Core 03 §2.3A, §9.1, §20 |
| F5 | The Timeline Evidence inspector reads through `POST …/evidence-metadata` (REQ-01-328a, REQ-03-248a), but `evidence.read` is bound to `current_row_projection` and no owner token names that route. | Core 01 L5789–5811 |
| F6 | The `*.manage`, `*.link`, `*.clear`, `*.clear_both` and `*.transition` families give their panel as "declared row panel", and no table declares one. Prefixes `entity`, `timeline` and `artifact` are used by registered keys but absent from REQ-01-617. | Core 01 L6042, L6068–6072 |
| F7 | There is no contract for handing a selected record to a workflow owned by a claimed profile. Import provenance is composed into Details as a private region that calls a profile route. | Core 01 L6052–6055; Core 03 L4296–4302 |

## 3. Adoption units

The text is split so each unit can be adopted on its own.

| Unit | Content | Depends on |
| --- | --- | --- |
| A | Registry repair: defining rows, panels, prefixes, missing keys, removals | Nothing outside Core 01, Core 03, Core 04. The six pivot-named keys and `relationships.open_record` stay pending until Unit B. |
| B | Connections: `record_location` binding, `related_record` predicate, executable pivots, `relationships.open_record` | Unit A |
| C | Record-context entries: hand-off to a claimed profile's declared entry | Unit A, plus coordinated Extensions adoption (section 7.1) |

## 4. Core 01 amendment text

### 4.1 REQ-01-615 vocabularies (Units A and B)

Applied to Core 01 as REQ-01-615a. The record-context clause of the `workflow`
meaning and the private-region sentence belong to Unit C and are stated in
REQ-01-711.

Replace the `workflow` row of the closed panel vocabulary with:

| `panel_id` | Meaning |
| --- | --- |
| `workflow` | Commands for the selected record that create or link existing Cartulary record types, change a declared record state, navigate to related records on another workbook surface, or open an admitted record-context entry, without interrupting ordinary grid editing. This panel carries commands only. Read regions belong to `details`, `relationships`, `evidence` or `history`. |

Add to the closed `route_binding.kind` vocabulary:

| `kind` | Required use |
| --- | --- |
| `record_location` | Open exactly one related record on its canonical base surface, inside the same workbook shell, through the bounded record locator in §3.3.4.3. |

Add to the closed `route_binding.owner` vocabulary:

| `route_binding.owner` | Required owner |
| --- | --- |
| `view_locate_route` | `POST /api/v1/incidents/{incident_id}/views/{view_schema_id}/locate`; REQ-01-680. |
| `evidence_metadata_route` | `POST /api/v1/incidents/{incident_id}/evidence-metadata`; REQ-01-328a. |

Add after the `seed_bindings[]` paragraph:

> A `record_location` binding MUST carry `seed_bindings=[]` and exactly one
> `record_source` member. `record_source.kind` is `selected_field_value`, which
> names a `source_field_key` whose current value is one record identifier, or
> `relationship_item`, which means the record identifier of the related-record
> item the analyst activated inside the feature's own panel region. The binding
> MUST carry either `target_view_schema_id` or `target_type_source`, never both.
> `target_type_source.kind` is `item_record_type`, or `selected_field_value` with
> a `source_field_key` whose closed vocabulary names the target record type. The
> client maps a record type to its surface only through Table 7.4-A.
>
> A `surface_pivot` binding MUST carry `target_view_schema_id` and exactly one
> seed binding. That seed's `target_field_key` MUST be a member of the target
> schema's `filter_fields` or `synthetic_filter_predicates`, and its source MUST
> be `selected_record_id` or `selected_field_value`. `record_id`, `row_version`
> and every other technical field are invalid seed targets.

Add to the invalid-conformance paragraph: a `record_location` binding without
exactly one `record_source`, a `surface_pivot` binding whose seed target is not
filterable on its target schema, and any read-only binding placed in the
`workflow` panel.

Replace the second sentence of the paragraph at §7.4.1A that begins "Core 03
§2.3A governs independent read-region presentation" with:

> Private presentation regions do not add discovery members, capabilities or
> routes and do not change this registry's membership, ordering or
> disabled-feature rules. A private presentation region MUST NOT issue a request
> to a claimed-profile route family. Record-scoped access to a profile-owned
> workflow uses a record-context entry under §7.4.1B.

Drafting note: the `relationship_item` source assumes each related-record item
exposes its record identifier and a record type through its `item_kind`, as
party-reference items do under REQ-01-327a. Confirm this for every collection
family before adoption.

### 4.2 Related-record predicate (Unit B)

Insert in §3.3.4.1 after REQ-01-567.

**REQ-01-709 (proposed)**
A view schema MAY declare one synthetic filter predicate whose key is the
schema's field-key prefix followed by `.related_record`. The predicate is
filter-only. It MUST NOT appear in `fields[]`, `sort_fields` or
`grouping_fields`, and it MUST declare `filter_ops=['eq']`.

Its operand MUST be exactly `{ "value": <record_id> }`, where the value is one
canonical lowercase non-nil record identifier. `values[]`, `null` and any other
shape MUST fail with `400 invalid_view_query` and the most specific existing
operand reason under REQ-01-043 through REQ-01-046.

A row matches operand `X` only when `X` is an active record in the addressed
incident and at least one of the following holds for the row's source record
`R`:

- an active typed link exists between `R` and `X` in either direction;
- a schema-declared field of the addressed surface that is bound to
  `same_incident_record_ref_v1`, `same_incident_party_ref_v1` or
  `same_incident_decision_ref_v1` has current value `X`;
- a schema-declared collection field of the addressed surface has an active item
  whose resolved record identifier is `X`;
- `R` owns an active Indicator observation resolved to `X`.

Unresolved and dismissed mentions, dismissed observations, tombstoned links and
provenance-only identifiers never match. When `X` is absent, deleted, merged
away or in another incident, the predicate matches no row. The response MUST
NOT distinguish those cases and MUST NOT redirect to a survivor or replacement.
The predicate determines membership only. Ordering, paging, cursor binding and
saved-view persistence follow the ordinary rules, and the canonical stored form
is the lowercase identifier.

Evaluation MUST use bounded indexed lookup over links, reference fields and
observation children. It MUST NOT scan free text, evidence metadata or history.

The current profile declares exactly these seven predicates: `timeline.related_record`,
`host.related_record`, `identity.related_record`, `evidence.related_record`,
`assessment.related_record`, `task.related_record` and
`comm_log.related_record`. Adding a predicate reinterprets no persisted
`query_json` and does not change any `view_schema_id`.
Profiles: base
Verified by: AC-620, AC-621

Add the predicate to `synthetic_filter_predicates` in §7.4.1, §7.4.2, §7.4.3,
§7.4.4, §7.4.7, §7.4.8 and the Communications Log addendum in §19.

Drafting note: REQ-01-290 calls changes to `synthetic_filter_predicates`
breaking when they reinterpret persisted queries. This addition does not, as
with the earlier `note.full_text` declaration. If the owner reads REQ-01-290
more strictly, the seven surfaces need new schema identifiers instead.

### 4.3 REQ-01-617 prefixes and registry completeness (Unit A)

In REQ-01-617, add `entity`, `timeline` and `artifact` to the owner-prefix list.

**REQ-01-710 (proposed)**
Every feature key in the per-surface registry MUST resolve to exactly one exact
row or, failing that, exactly one family row in §7.4.1A. A key that resolves to
neither is a specification defect, and a generated projection MUST fail rather
than choose a binding. For the `*.manage`, `*.link`, `*.clear`, `*.clear_both`
and `*.transition` families, "declared row panel" means the panel assigned to
that key in Table 7.4.1A-P.
Profiles: base
Verified by: AC-619

### 4.4 Family rows and panel assignments (Unit A)

Add these rows to the family-defaults table in §7.4.1A:

| Feature-key family | `panel_id` | `route_binding.kind` | `route_binding.owner` | `minimum_incident_role` | `mutates` | `requires_confirmation` | Default success behavior | Default failure behavior |
| --- | --- | --- | --- | --- | ---: | ---: | --- | --- |
| `*.review` | `relationships` | `panel_read` | `current_row_projection` | `null` | `false` | `false` | `preserve_selected_row` | `show_same_shell_error_preserve_selection` |
| `*.acknowledge` | `workflow` | `record_patch` | `record_patch_route` | `editor` | `true` | `false` | `preserve_selected_row` | `show_same_shell_error_invalidate_pending_action` |
| `*.close_or_reopen` | `workflow` | `record_patch` | `record_patch_route` | `editor` | `true` | `false` | `preserve_selected_row` | `show_same_shell_error_invalidate_pending_action` |
| `details.update` | `details` | `record_patch` | `record_patch_route` | `editor` | `true` | `false` | `preserve_selected_row` | `show_same_shell_error_invalidate_pending_action` |
| `relationships.open_record` | `relationships` | `record_location` | `view_locate_route` | `null` | `false` | `false` | `surface_pivot` | `show_same_shell_error_preserve_selection` |

`details.update` uses `disabled_when=[no_row_selected, incident_closed,
authorization_lost, record_deleted]`. It omits `row_version_changed` because
§2.3A lets an ordinary draft derive current authority after a version change.
`relationships.open_record` uses `disabled_when=[no_row_selected,
authorization_lost, pivot_target_unavailable]`, `record_source` of kind
`relationship_item` and `target_type_source` of kind `item_record_type`.

The `surface_pivot.*` family row is unchanged. The pivot-named keys that do not
start with `surface_pivot.` get exact rows in §4.5 of this draft, and every pivot
gets its target and seed from the binding table in §4.6.

Insert **Table 7.4.1A-P. Panel assignment for patch families**. It records the
panel each key uses today so the assignment has a Core owner.

| `panel_id` | Keys |
| --- | --- |
| `relationships` | `relationships.manage`, `entity.relationships.manage`, `entity.party_assignments.manage`, `party.collector.link`, `party.source.link`, `party.reference.clear` and `party.reference.clear_both` on Evidence, `task.links.manage`, `task.requester_party.link`, `task.requester_party.clear`, `task.requester_party.clear_both`, `decision.support_refs.manage`, `comm.decisions.link`, `comm.action_tasks.link`, `lesson.followup_tasks.manage`, `finding.support_refs.manage`, `finding.contradictory_refs.manage` |
| `evidence` | `lesson.evidence_refs.manage`, `finding.evidence_refs.manage`, `query.evidence_refs.manage`, `keyword.evidence_refs.manage` |
| `workflow` | `artifact.tags.manage`, `task.decision.link`, `task.decision.clear`, `task.status.transition`, `decision.affected_records.manage`, `decision.status.transition`, `comm.parties.manage`, `comm.next_report.manage`, `handoff.next_checks.manage`, `status_review.next_report.manage`, `lesson.owner.manage`, `finding.owner.manage`, `query.source.link`, `query.result.link`, `query.findings.link`, `keyword.timeline_rows.link`, `keyword.findings.link` |

The three Notes association keys keep their `note_associations` exact rows.

### 4.5 Exact rows (Units A and B)

Add to the exact-row table in §7.4.1A. `seed_bindings[]` is `[]` unless §4.6
gives one.

| `view_schema_id` | `feature_group_key` | `panel_id` | `route_binding.kind` | `route_binding.owner` | `minimum_incident_role` | `mutates` | `requires_confirmation` | `disabled_when[]` | Success behavior | Failure behavior |
| --- | --- | --- | --- | --- | --- | ---: | ---: | --- | --- | --- |
| `cartulary.view.timeline.v2` | `evidence.read` | `evidence` | `panel_read` | `evidence_metadata_route` | `null` | `false` | `false` | `no_row_selected`, `authorization_lost`, `record_deleted` | `preserve_selected_row` | `show_same_shell_error_preserve_selection` |
| `cartulary.view.hosts.v1`, `cartulary.view.identities.v1` | `entity.aliases.read` | `relationships` | `panel_read` | `current_row_projection` | `null` | `false` | `false` | `no_row_selected` | `preserve_selected_row` | `show_same_shell_error_preserve_selection` |
| `cartulary.view.assessments.v1` | `assessment.subject_pivot` | `workflow` | `record_location` | `view_locate_route` | `null` | `false` | `false` | `no_row_selected`, `authorization_lost`, `record_deleted`, `pivot_target_unavailable` | `surface_pivot` | `show_same_shell_error_preserve_selection` |
| `cartulary.view.assessments.v1` | `assessment.prior_history` | `workflow` | `surface_pivot` | `view_query_route` | `null` | `false` | `false` | `no_row_selected`, `authorization_lost`, `record_deleted`, `pivot_target_unavailable` | `surface_pivot` | `show_same_shell_error_preserve_selection` |
| `cartulary.view.parties.v1` | each `party.usage_pivot.*` key | `workflow` | `surface_pivot` | `view_query_route` | `null` | `false` | `false` | `no_row_selected`, `authorization_lost`, `record_deleted`, `pivot_target_unavailable` | `surface_pivot` | `show_same_shell_error_preserve_selection` |
| `cartulary.view.status_review.v1` | `status_review.risks.review` | `details` | `panel_read` | `current_row_projection` | `null` | `false` | `false` | `no_row_selected` | `preserve_selected_row` | `show_same_shell_error_preserve_selection` |
| `cartulary.view.notes.v1`, `cartulary.view.evidence.v1` | `indicator.observations.manage` | `relationships` | `indicator_observations` | `indicator_observations_route` | `editor` | `true` | `false` | `no_row_selected`, `incident_closed`, `authorization_lost`, `row_version_changed`, `record_deleted` | `preserve_selected_row` | `show_same_shell_error_invalidate_pending_action` |

For `assessment.subject_pivot`, `record_source` is
`{ "kind": "selected_field_value", "source_field_key": "assessment.subject_ref" }`
and `target_type_source` is
`{ "kind": "selected_field_value", "source_field_key": "assessment.subject_type" }`.

Each `*.review` key presents one declared field of the selected row and adds no
route:

| Key | Field presented |
| --- | --- |
| `handoff.open_tasks.review` | `handoff.open_task_ids` |
| `handoff.open_decisions.review` | `handoff.open_decision_ids` |
| `handoff.risks.review` | `handoff.open_risk_refs` |
| `status_review.blocked_tasks.review` | `status_review.blocked_task_ids` |
| `status_review.pending_evidence.review` | `status_review.pending_evidence_ids` |
| `status_review.open_decisions.review` | `status_review.open_decision_ids` |
| `status_review.risks.review` | `status_review.active_risks_summary` |

`handoff.acknowledge` writes only `handoff.acknowledged_at`.
`lesson.close_or_reopen` writes only `lesson.closure_state`.
`finding.close_or_reopen` writes only `finding.state`. Each uses the ordinary
patch route and the field's existing contract.

Drafting note: the two new `indicator.observations.manage` rows rely on the
generic source-record observation routes in Table 3.3.5-A and on a source-text
port for the Notes and Evidence owners (Core 02 REQ-02-264). Confirm those ports
exist, or narrow REQ-03-136 instead of adding the rows.

### 4.6 Per-surface key changes and pivot bindings (Units A and B)

Change the per-surface required key list in §7.4.1A as follows. Removed keys get
no alias, following the adopted Assessments correction.

| `view_schema_id` | Add | Remove |
| --- | --- | --- |
| All seventeen surfaces | `relationships.open_record` | |
| Every surface except Indicators and Assessments | `details.update` | |
| `cartulary.view.hosts.v1`, `cartulary.view.identities.v1` | `entity.party_assignments.manage`, `create_related.assessment` | |
| `cartulary.view.evidence.v1` | `indicator.observations.manage`, `party.reference.clear_both` | `surface_pivot.linked_records` |
| `cartulary.view.notes.v1` | `indicator.observations.manage` | `surface_pivot.source_records` |
| `cartulary.view.task_requests.v1` | `task.requester_party.clear_both`, `create_related.task_request` | |
| `cartulary.view.parties.v1` | `party.usage_pivot.hosts`, `party.usage_pivot.identities` | `party.usage_pivot.owner_stakeholder`, `party.reference.link`, `party.reference.clear`, `party.reference.clear_both` |

Reasons for the removals:

- `surface_pivot.linked_records` and `surface_pivot.source_records` each name a
  set that spans several surfaces. A pivot has exactly one target surface, so
  `relationships.open_record` replaces them item by item.
- `party.usage_pivot.owner_stakeholder` spans Hosts and Identities and becomes
  two keys.
- The three `party.reference.*` keys on Parties cannot identify the referencing
  record they would mutate (finding F3). The pair actions stay on Task Requests
  and Evidence, where the pair fields live.

`entity.party_assignments.manage` writes only the six collections in
REQ-01-327a through the ordinary patch route.

Replace the `create_related.assessment` row of the seed table with:

| Feature family | Required seed behavior |
| --- | --- |
| `create_related.assessment` | From `cartulary.view.assessments.v1`, seed the selected row's `assessment.subject_ref` and `assessment.subject_type` into the same fields of a fresh draft. From `cartulary.view.hosts.v1` or `cartulary.view.identities.v1`, seed `assessment.subject_ref` from the selected `record_id` and `assessment.subject_type` from the literal `host` or `identity`. No other field or relationship is seeded, and seeds do not satisfy create minima. |

Extend the paragraph that fixes the `create_related.assessment` binding to cover
all three source schemas with the same binding values.

Add the pivot binding table. Every pivot applies its seed with `op='eq'`.

| `view_schema_id` | `feature_group_key` | `target_view_schema_id` | Seed `target_field_key` | Seed source |
| --- | --- | --- | --- | --- |
| `cartulary.view.hosts.v1`, `cartulary.view.identities.v1` | `surface_pivot.timeline` | `cartulary.view.timeline.v2` | `timeline.related_record` | `selected_record_id` |
| `cartulary.view.hosts.v1`, `cartulary.view.identities.v1` | `surface_pivot.evidence` | `cartulary.view.evidence.v1` | `evidence.related_record` | `selected_record_id` |
| `cartulary.view.hosts.v1`, `cartulary.view.identities.v1` | `surface_pivot.assessments` | `cartulary.view.assessments.v1` | `assessment.related_record` | `selected_record_id` |
| `cartulary.view.evidence.v1` | `surface_pivot.timeline` | `cartulary.view.timeline.v2` | `timeline.related_record` | `selected_record_id` |
| `cartulary.view.assessments.v1` | `assessment.prior_history` | `cartulary.view.assessments.v1` | `assessment.related_record` | `selected_field_value` of `assessment.subject_ref` |
| `cartulary.view.parties.v1` | `party.usage_pivot.requester` | `cartulary.view.task_requests.v1` | `task.related_record` | `selected_record_id` |
| `cartulary.view.parties.v1` | `party.usage_pivot.collector_source` | `cartulary.view.evidence.v1` | `evidence.related_record` | `selected_record_id` |
| `cartulary.view.parties.v1` | `party.usage_pivot.audience_attendee` | `cartulary.view.comm_log.v1` | `comm_log.related_record` | `selected_record_id` |
| `cartulary.view.parties.v1` | `party.usage_pivot.hosts` | `cartulary.view.hosts.v1` | `host.related_record` | `selected_record_id` |
| `cartulary.view.parties.v1` | `party.usage_pivot.identities` | `cartulary.view.identities.v1` | `identity.related_record` | `selected_record_id` |

In Table 7.4-B, update the feature-intent cell for Hosts and Identities to add
"append an assessment for the subject and manage party assignments", and for
Parties to read "Pivot to task requests, evidence, communications, hosts and
identities that reference the party."

### 4.7 Record-context entry registry (Unit C)

Applied to Core 01 as the subsection "Proposed record-context entry registry"
at the end of §7.4.1A.

**§7.4.1B Record-context entry registry**

**REQ-01-711 (proposed)**
A record-context entry is a declared hand-off from one selected workbook record
to an entry owned by a claimed profile. It is not a feature group, not a member
of `inspector_config_v1`, not a capability and not a route. Claiming or
unclaiming a profile MUST NOT change any emitted `inspector_config_v1`.

Each entry is one closed `record_context_entry_v1` object:

| Member | Rule |
| --- | --- |
| `profile_id` | One Core 00 profile identity. |
| `entry_key` | Lower-snake token, unique within the profile. Identity is `(profile_id, entry_key)`. |
| `source_view_schema_ids[]` | Non-empty set of standardized workbook surfaces whose selected record may be handed off. |
| `label` | Non-authoritative display hint. |
| `seed` | Exactly `{ "kind": "selected_record_id" }` or `{ "kind": "selected_field_value", "source_field_key": <field_key> }`. One seed only. |
| `seed_condition` | Optional `{ "source_field_key": <field_key>, "values": [<token>, ...] }` over a closed-vocabulary field of the source row. When it does not hold, the entry is omitted for that row. |
| `destination` | Exactly `{ "kind": "extension_workspace", "workspace_key": <key> }` or `{ "kind": "incident_control", "control_key": <key> }`. |
| `minimum_incident_role` | Presentation hint only. |
| `closed_incident` | `available` or `unavailable`. |

The registry is closed and generated from owner fragments. The owning profile
declares each row through the Extensions contribution kind, and the row's
`entry_key` resolves exactly once in this registry. Core owns this shape,
admission and rendering eligibility. The closed current `control_key`
vocabulary is exactly `committed_sources`. A
row MUST NOT name a component, URL, label-derived identity, storage name or
callback. An entry never mutates state, never requires confirmation, and
carries no executable content.

An entry is eligible to render for a selected record only when all of these
hold:

- the active surface is in `source_view_schema_ids[]` and a saved row is
  selected;
- current discovery reports the profile with `claimed=true`;
- the packaged client support registry declares support for the profile's exact
  discovered contract major;
- for an `extension_workspace` destination, the workspace is present in the
  current `extension_workspace_availability`;
- the client's current local availability epoch and generation are valid;
- `seed_condition`, when present, holds for the selected row.

An ineligible entry MUST be omitted, never rendered disabled. Omission MUST be
indistinguishable from ordinary unavailability. Rendering an eligible entry
MUST NOT issue a request to any profile route family and MUST NOT reserve an
availability generation. Activation hands the seed to the destination owner,
which re-derives authorization at its own route.

The seed is a record identifier or one declared field value of the selected
row. A destination owner MUST treat it as untrusted input, MUST validate it
under its own contract, and MUST NOT widen its result when the seed does not
resolve. A profile route accepts a Core record identifier only where that
profile's owner contract already admits one.

The current-profile rows are:

| `profile_id` | `entry_key` | `source_view_schema_ids[]` | `seed` | `destination` | Role hint | Closed incident | Effective |
| --- | --- | --- | --- | --- | --- | --- | --- |
| `import` | `committed_sources_for_record` | Every surface in the generated Import view-schema target registry | `selected_record_id`, supplied as the `record_id` list-query member of REQ-01-685 | `incident_control` / `committed_sources` | `editor` | `available` | On adoption of Unit C |
| `network_flow_activity` | `network_analysis_for_indicator` | `cartulary.view.indicators.v1` | `selected_field_value` of `indicator.normalized_value`, with `seed_condition` on `indicator.indicator_type` limited to `ipv4_addr` and `ipv6_addr` | `extension_workspace` / `network_analysis` | `viewer` | `available` | Only when the Network Flow owner adopts a seeded entry that applies the value to its existing either-endpoint IP predicate |

No other entry is defined. External enrichment, reference-pack lookup, report
citation, flow-binding read-back and graph exploration over workbook records are
not current-profile entries.
Profiles: base, import, network_flow_activity
Verified by: AC-624, AC-625, AC-626

## 5. Core 03 amendment text

### 5.1 §2.3A algorithms (Units A, B and C)

In `execute_feature_group`, add step 8:

> 8. A feature group in the `workflow` panel renders as a command. It MUST NOT
>    render a read region, a count, or data fetched for display.

Replace the `surface_pivot(binding)` algorithm with:

> Algorithm: `surface_pivot(binding)`.
>
> 1. Capture the origin under §2.5.5 before navigation begins.
> 2. Construct the target `sheet_ref` as the canonical base surface named by
>    `target_view_schema_id`. A pivot MUST NOT select, modify or create a saved
>    view.
> 3. Construct exactly one target filter from the declared seed, with
>    `op='eq'` and the seed value as `arg.value`. Use default sort and inactive
>    grouping.
> 4. If the seed value is absent or null, do not navigate; the feature is
>    disabled with `pivot_target_unavailable`.
> 5. Execute navigation inside the same workbook shell. Preserve browser
>    session, incident context and status strip.
> 6. An empty result is a successful pivot. The target shows its ordinary
>    filtered-empty state and the active filter in the query context row.
> 7. Do not use visible labels, storage tables, row indexes or grid vendor
>    coordinates as pivot identity.

Add after it:

> Algorithm: `open_related_record(binding, item)`.
>
> 1. Resolve the target record identifier from `record_source`. For
>    `relationship_item`, use the identifier of the item the analyst activated;
>    selection, focus and row order MUST NOT supply a substitute.
> 2. Resolve the target surface from `target_view_schema_id`, or from
>    `target_type_source` through Core 01 Table 7.4-A. An unresolved type means
>    the action is unavailable; the client MUST NOT guess a surface.
> 3. Invoke record-directed navigation under §2.5.4 with the target surface's
>    default query. Located, outside-query, unavailable, failure and superseded
>    outcomes follow REQ-03-314 unchanged.
> 4. A located target is selected in navigation mode. Record opens only when
>    the analyst chose an explicit Inspect destination.

**REQ-03-319 (proposed)**
Pivots and related-record opening are navigation. They MUST NOT submit, discard
or detach authoring beyond what §2.5.4 already permits, MUST NOT mutate source
state, and MUST push exactly one Return origin on success. A pivot filter is an
ordinary working query filter: the analyst MAY remove it, combine it, or save it
through the ordinary saved-view path. The UI MUST label the result as records
related to the named subject and MUST NOT present it as a complete inventory of
any single relationship.
Profiles: base
Verified by: AC-621, AC-622

### 5.2 §2.5 workbench (Units B and C)

In the REQ-03-315 stack-effect table, replace the first row with:

| Event | Stack effect |
| --- | --- |
| Successful explicit surface pivot, related-record opening, record-context entry, pin open or record-location action | Push origin captured when navigation began. |

Add to REQ-03-312 after the descriptor table:

> Every admitted inspector feature group and every eligible record-context
> entry contributes exactly one command with target kind `committed record`.
> Its family is derived from the binding, never from a label:
>
> | Binding | Family |
> | --- | --- |
> | `panel_read`, `evidence_access` | Inspect |
> | `details.update` | Inspect |
> | `record_patch`, `entity_mention_action`, `indicator_observations` and `note_associations` in the `relationships` or `evidence` panel | Relate |
> | `view_row_create`, linked-note creation, `surface_pivot`, `record_location`, `workflow`-panel patches, record-context entries | Follow up |
> | Every binding in the `history` panel | Review |
>
> Commands derives these descriptors from the same admitted contributions the
> Record destination renders. It MUST NOT hold a second registry of inspector
> actions or of profile entries.

### 5.3 §16 and §20 semantics (Unit A)

**REQ-03-320 (proposed)**
The following keys have the stated interaction meaning. None adds a role gate,
record lock or approval step beyond the registry's `minimum_incident_role`.

- `details.update` is the single mutating binding for ordinary Details
  submission under §2.3A. It adds no behavior to that contract.
- `handoff.acknowledge` sets `handoff.acknowledged_at` to the commit time. Any
  current editor MAY invoke it. The acting user is shown through History, not
  through a separate field. Clearing an acknowledgement is an ordinary Details
  edit of the clearable field. Acknowledgement does not complete, close or
  reassign any linked task or decision.
- `lesson.close_or_reopen` and `finding.close_or_reopen` toggle the declared
  two-state field. Reopening is always permitted to a current editor.
- A `*.review` key presents the declared field's current items with each
  item's authorized label. Each item offers `relationships.open_record`. The
  region MUST NOT fetch the referenced records' state when the inspector opens.
- `entity.party_assignments.manage` is the inspector control REQ-03-287a
  requires. It MUST remain readable when editing is unavailable.
- On Timeline, `evidence.preview_handle`, `evidence.download_handle` and
  `evidence.attach_blob` target the linked Evidence item the analyst activated
  in the Evidence window of REQ-03-248a. The selected Timeline record is never
  the route target.
- On Evidence, `party.reference.clear` and `party.reference.clear_both` apply to
  the collector or source pair whose region invoked them and submit the patch
  shapes in REQ-03-274.

The five party actions of REQ-03-268 map to keys as follows:

| Named action | Key |
| --- | --- |
| `Create party from text`, `Link existing party` | The pair's `*.link` key, as two modes of one authoring flow |
| `Clear party link` | The pair's `*.clear` key |
| `Clear party text` | `details.update` on the source-preserving text field |
| `Clear both` | The pair's `*.clear_both` key |

Mention resolution is exposed only for `timeline.host_refs` and
`timeline.identity_refs`, the fields the mention route supports in the Base
profile. No other surface exposes it.
Profiles: base
Verified by: AC-619, AC-623

In REQ-03-305, replace "from a selected assessment" with "from a selected
assessment, host or identity", and add: "From a host or identity, the draft
seeds only the subject reference and subject type, and success preserves the
selected host or identity."

### 5.4 Record-context hand-off (Unit C)

Applied to Core 03 as REQ-03-321 in §16.2.

**REQ-03-321 (proposed)**
Eligible record-context entries render as command rows in the Workflow section,
after every feature-group command, with an outcome description that names the
destination. They render only for a selected saved row and never in
`no_row_selected`.

Algorithm: `open_record_context_entry(entry, subject)`.

1. Capture the origin under §2.5.5 and the seed value from the selected row.
2. Re-evaluate eligibility under Core 01 REQ-01-711. If it no longer holds,
   remove the entry and do nothing else.
3. Reserve the next availability generation, then open the destination: an
   extension workspace through its owner-declared root entry, or the named
   incident control.
4. Hand the seed to the destination owner. The owner validates it, applies it
   to its own existing inputs, and owns every later read, write, error and
   focus destination.
5. If the seed does not resolve, the owner opens its ordinary entry with a
   local explanation. It MUST NOT silently broaden the scope.
6. On success push one Return origin. Return restores the originating surface,
   record anchor and Record destination under §2.5.5.

Opening Record, changing selection, or rendering an entry MUST NOT call a
profile route, start profile polling, or load profile data. A destination that
replaces the Record presentation MUST detach it without retiring owner work,
and its dismissal MUST leave the originating query, selected record and scroll
position unchanged. A profile MUST NOT contribute attention, notices, counts or
read regions to the Record destination.

Incident-scoped work has no record-context entry. Importing a file, creating a
snapshot or report, incident export, pack administration and membership
administration stay in incident controls or deployment administration.
Profiles: base, import, network_flow_activity
Verified by: AC-624, AC-625, AC-626, AC-627

Amend the committed-source investigation amendment so that "imported-record
provenance" navigation is the `committed_sources_for_record` entry.

## 6. Core 04 amendment text

### 6.1 Authorization and egress

Applied to Core 04 as REQ-04-127a:

> Related-record opening and surface pivots are read operations and are
> authorized as the ordinary locate and query routes. The related-record
> predicate MUST match only records the caller may read in the addressed
> incident, and an operand the caller may not read MUST behave exactly as an
> operand that does not exist.

**REQ-04-171 (proposed)**
Eligibility of a record-context entry is not authorization. The destination
owner MUST re-derive authentication and authorization at its own route from the
caller's current session, incident membership, role and claim state. A rendered,
cached or stale entry MUST NOT authorize or deny a profile action.
`deployment_admin` alone MUST NOT make an entry eligible, and no entry may open
a deployment-administration surface.

A seed MUST stay within the application origin. No entry may send a record
identifier, field value or other incident-derived value to a third party, and
no entry may dereference a URL carried in incident or reference-pack content.
An unclaimed, unsupported or unauthorized profile MUST leave no visible trace
in the Record destination, including no disabled command, count or label.
Profiles: base, import, network_flow_activity
Verified by: AC-624, AC-625

### 6.2 Acceptance criteria

Add to §9 under the inspector criteria. AC-619 through AC-623 are applied to
Core 04 as proposed text; AC-624 through AC-627 belong to Unit C.

- **AC-619**: Every feature key emitted for every surface resolves to exactly
  one exact or family row of Core 01 §7.4.1A. No read-only binding is emitted
  in the `workflow` panel. `details.update` is emitted on every surface that
  has an existing-row writable field and on no other.
  - Verifies: REQ-01-615a, REQ-01-710, REQ-03-320
- **AC-620**: The seven related-record predicates are discoverable as
  filter-only synthetic predicates. A request with `values[]`, `null` or a
  malformed identifier fails with `invalid_view_query`. An operand that is
  absent, deleted, merged away, or in another incident returns an empty page
  that is indistinguishable across those cases.
  - Verifies: REQ-01-709, REQ-04-127a
- **AC-621**: Every emitted `surface_pivot` binding names a seed target that is
  filterable on its target schema; a binding seeded with `record_id` fails
  validation. For each pivot in the Core 01 pivot table, activation opens the
  target base surface with exactly the seeded filter and returns the linked
  fixture rows and no unrelated row.
  - Verifies: REQ-01-615a, REQ-01-709, REQ-03-319
- **AC-622**: Related-record opening locates the activated item on its base
  surface, handles outside-query and unavailable outcomes without disclosing
  existence, pushes one Return origin, and Return restores the originating
  record. Neither pivots nor opening submit or discard authoring.
  - Verifies: REQ-01-615a, REQ-03-319, REQ-04-127a
- **AC-623**: `handoff.acknowledge`, `lesson.close_or_reopen` and
  `finding.close_or_reopen` each write exactly their one declared field through
  the ordinary patch route and leave linked records unchanged.
  - Verifies: REQ-03-320
- **AC-624**: With a profile unclaimed, unsupported or unavailable, no
  record-context entry for it renders, and every emitted `inspector_config_v1`
  is identical to the claimed deployment's.
  - Verifies: REQ-01-711, REQ-03-321, REQ-04-171
- **AC-625**: Opening Record, changing selection and rendering eligible entries
  issue zero requests to any profile route family and reserve no availability
  generation. Activation by a caller whose role the destination denies fails at
  the destination route with that route's ordinary error.
  - Verifies: REQ-01-711, REQ-03-321, REQ-04-171
- **AC-626**: `committed_sources_for_record` opens the committed-source control
  filtered to the selected record, shows the owner's empty state for a record
  with no source, and its dismissal leaves query, selection and scroll
  unchanged.
  - Verifies: REQ-01-711, REQ-03-321
- **AC-627**: With every profile claimed and Record open on Details, the
  `perf.typing_ack.v1` and blank-row creation predicates meet their existing
  thresholds. Following selection with Record open does not replace grid row
  objects or close an active grid editor.
  - Verifies: REQ-03-318, REQ-03-321

## 7. Companion rows required for adoption

Every row is applied as proposed or explanatory text except two that target
adopted subsystem documents: the Extensions row, drafted in section 7.1, and
the Network Flow row, drafted in section 7.2.

| Owner | Required change |
| --- | --- |
| Core 00 §5.1 | Extend the REQ-00-061 row to cover `record_location`, the related-record predicate and registry completeness. Units A and B are applied as the proposed row REQ-00-078. For Unit C add a row "Record-context entry" (proposed REQ-00-079): Core 01 §7.4.1B owns shape, admission and eligibility; each profile owner owns its rows and destination; Core 03 owns interaction; Core 04 owns authorization and egress. |
| Core 02 §2 | Applied as the proposed REQ-02-272: a record-context entry creates no record family, link, inspector state or workflow record. |
| Extensions NLSpec | New contribution kind `record_context_entry`. Full proposed text is in section 7.1. |
| Network Flow NLSpec | Seeded entry `network_analysis_for_indicator`, mapped onto the existing `network_flow.endpoint_ip` filter of `nf.rows.query`. Full proposed text is in section 7.2. |
| Design | Applied as `docs/design.md` §16.6, a proposed companion: Workflow group order, review regions in Relationships, item `Open` controls, pivot wording in the query-context row, absent hand-off rows, overlay close-before-navigate. |
| Domain | Applied as two rows in `docs/domain.md` §20, because the terms are not current. Glossary rows in §11 follow adoption. |
| Appendix A, D, E, F, H | Applied: rationale section in A; three illustrations in D with a note that the UI concept 3 extract is outdated; §E.1.5 tracking the proposals, reserved entries and open decisions; §F.7 navigation rows; §3C practice rows in H, marked not yet available. |

### 7.1 Extensions NLSpec companion (proposed text, not inserted)

This text is written for `docs/extension-subsystem-nlspec.md` but is kept here.
That document is `status: adopted/current` at version `0.14.9`. Core 00 §4.2
says an adopted subsystem revision stays authoritative while its working
document contains a proposed successor only when a human-reviewed adoption
record names the adopted version, commit and path. No such record could be
confirmed, so the adopted document is left untouched. Insert the text at
coordinated adoption, or earlier once the adoption record exists.

Proposed version action: document version `0.15.0`, contract major `2`
retained. Identifiers are the next free ones in that document.

In Table 16-A add:

| `kind` | Required target | Target grammar | Primary shared owner registry | `binding_requirement` |
| --- | --- | --- | --- | --- |
| `record_context_entry` | `entry_key` | Table 4-B | Core 01/Core 03 record-context entry registry | `handler` |

In Table 16-B add:

| `kind` | Additional exact members |
| --- | --- |
| `record_context_entry` | `entry_key` |

In Table 14-B add:

| Change class | Required action |
| --- | --- |
| New contribution kind whose declarations add no route, request member, discovery member, capability or durable state, and which clients that do not support it omit | Increment document minor; retain contract major. |
| New record-context entry for a profile | Increment that profile's document minor; retain its contract major. |
| Removed record-context entry, or changed seed, source surfaces or destination of an existing entry | Increment that profile's contract major. |

**EXT-REQ-238 (proposed)**
A profile MAY declare record-context entries through the contribution kind
`record_context_entry`. Each declaration's `entry_key` MUST resolve exactly once
in the Core 01 record-context entry registry for that profile, and that
registry, not this NLSpec, owns the entry's source surfaces, seed, destination
and eligibility. A declaration is metadata only under EXT-REQ-091. The shared
workbook owner renders an eligible entry as one of its own command rows; the
profile supplies no component, label identity, callback or markup into a Base
surface, so the contribution is not a browser component injection point under
EXT-REQ-090. The implementation binding supplies only the destination handler
that receives the seed.

A record-context entry adds no discovery member. The generic discovery item
keeps exactly seven members, `capabilities[]` remains `[]`, and the
`cartulary.client_extension_support_registry.v1` row shape is unchanged. The
set of entries for a profile is fixed by its contract major. A browser build
supports a profile's entries exactly when its support registry declares that
profile's contract major; for a claimable profile without a workspace, that
means the build includes a support row for it with an empty `workspace_keys[]`.

Profiles: base
Verified by: EXT-AC-161

**EXT-REQ-239 (proposed)**
Rendering an eligible record-context entry is not an extension action. It MUST
NOT load extension resource data, start profile polling, reserve an
availability generation, or issue a request to an extension route family, and
EXT-REQ-103 applies unchanged. Activating an entry is an explicit extension
action under EXT-REQ-104: generation reservation, lazy loading, stale-response
discard and authorization-loss disposal under EXT-REQ-212 apply from that
moment. An entry whose destination is a workspace is eligible only when that
workspace is in `renderable_extension_workspaces`. An entry is omitted whenever
its profile is unclaimed, unsupported at the discovered major, or unavailable,
and the cleanup matrix that hides the profile's workspaces hides its entries in
the same step. EXT-REQ-147 governs every request the destination then makes.
EXT-REQ-109 continues to forbid any entry on the ordinary capture path.

Profiles: base
Verified by: EXT-AC-161, EXT-AC-162

In Table 29-A add:

| Gate ID | Required closure |
| --- | --- |
| `EXT-GATE-029` | Core 00, Core 01, Core 02, Core 03 and Core 04 adopt the record-context entry registry, its eligibility, interaction, source-state boundary, authorization and non-egress rules; every declaring profile's owner adopts the destination behavior for each of its entries. |

Add acceptance criteria:

| ID | Criterion |
| --- | --- |
| `EXT-AC-161` | Registry validation rejects a `record_context_entry` declaration whose `entry_key` resolves to zero or more than one Core registry row, and rejects any added discovery member or nonempty capability array. With the profile unclaimed or its major unsupported by the packaged client, no entry renders. |
| `EXT-AC-162` | Rendering eligible entries issues zero requests to any extension route family and reserves no availability generation; activation reserves exactly one generation before the first destination request; authorization loss removes the profile's entries together with its workspaces. |

### 7.2 Network Flow NLSpec companion (proposed text, not inserted)

This text is written for `docs/network-flow-activity-nlspec.md` and is kept
here for the same reason as section 7.1: that document is
`status: adopted/current` at version `10.0.1`, and its own §3 allows that
status only while every adoption gate holds. Insert the text at coordinated
adoption.

Proposed version action: document version `10.1.0`, contract major `10`
retained. The entry adds no public route, request member, response member,
error code, closed token, audit occurrence or durable state. Identifiers are
the next free ones in that document.

In Table 1-A add:

| Change class | Required version action |
| --- | --- |
| New record-context entry that adds no public route, request member, response member, error code or closed token | Increment minor version. |

In the NF-REQ-185 contribution list add:

- one `record_context_entry` for `network_analysis_for_indicator`.

In Table 3-A add:

| Gate ID | Required closure |
| --- | --- |
| `NF-GATE-013` | Core 00, Core 01, Core 03 and Core 04 adopt the record-context entry contract and its `network_analysis_for_indicator` row; the Extensions NLSpec adopts the `record_context_entry` contribution kind; and Core 00 lists the same contract major as this NLSpec. |

**NF-REQ-226 (proposed)**
The profile declares one record-context entry, `network_analysis_for_indicator`,
in the Core 01 record-context entry registry. Core owns its eligibility, source
surface and seed. This NLSpec owns only what the Network Analysis workspace
does with the seed.

The entry delivers exactly one string to the workspace. The workspace MUST treat
it as untrusted input and MUST validate and canonicalize it under
`ip_literal_v1`. It MUST NOT accept or retain a Core `record_id`, an indicator
identifier, a label, or any second value. NF-REQ-030 is unchanged.

When the seed is a valid IP literal and at least one active table is visible,
the workspace MUST open its cross-table row view with
`table_scope.mode='all_active_tables'` and exactly one filter:
`field_key='network_flow.endpoint_ip'`, `op='eq'`, and `value` equal to the
canonical seed. It applies the default row sort and carries no other filter,
time range or selection from the workbook. It issues the ordinary
`nf.rows.query` request and no other Network Flow request. The filter is
ordinary unsaved working state shown in the Filter selector; the analyst MAY
change or remove it, and omitting any change leaves it applied.

When the seed is not a valid IP literal, the workspace MUST open at its
ordinary root entry, MUST issue no request derived from the seed, and MUST show
a local explanation that the value is not an IP address. When no active table
exists, NF-REQ-050 applies unchanged and the empty state additionally names the
requested address. A query that returns no row uses the ordinary empty result
state. The workspace MUST NOT widen the filter to a CIDR, another address
family, another field or a soft-deleted table.

The entry is navigation into the workspace. It MUST NOT create or reuse an
indicator binding, create an observation, start a graph query or start an
import. Indicator linking remains the explicit in-workspace action of §15,
initiated from a selected flow value. The entry consults no binding, so the
workspace MUST NOT present the opened rows as the flows linked to the
indicator.

Authorization is the accepted-row query rule of Table 5-A, re-derived at the
route under NF-REQ-022. Row queries emit no audit occurrence, and the entry adds
none. The entry declares no egress. NF-REQ-051 holds: every inspection after
activation happens inside the workspace. Return to the workbook is owned by
Core 03.

Profiles: network_flow_activity
Verified by: NF-AC-131

Add the acceptance criterion:

| ID | Criterion |
| --- | --- |
| `NF-AC-131` | Activating `network_analysis_for_indicator` with a canonical IPv4 or IPv6 seed issues exactly one `nf.rows.query` with `all_active_tables` scope and one `network_flow.endpoint_ip` `eq` filter, and no other Network Flow request. An invalid seed issues none. A result with no row is not widened. No binding, observation, graph query, import or audit occurrence results. With the profile unclaimed the entry is absent. |

## 8. Owner decisions not drafted

Each item lacks a contract precise enough to write requirement text.

| Item | Why it is not drafted |
| --- | --- |
| `create_related.evidence` beyond Timeline | Core says the selected record seeds "evidence-related context", but Evidence declares no field or create input for it and the projection emits no seed. |
| `create_related.decision` from Task Requests | The seed target is ambiguous among `decision.support_refs`, `decision.affected_record_ids` and the task's own `task.decision_record_id`. |
| Coordination creation from Notes, Hosts, Identities, Evidence; Lesson from Status Review or Handoff | The REQ-01-674 source and target matrix is closed and would need its own amendment. |
| Evidence custody events and lifecycle transitions | No inspector entry or route binding is named in Core 01, Core 02 or Core 03. |
| Merge counterpart, Timeline supersede replacement row, Decision supersede replacement | The supersede route fixes the selected record as the superseded target and names `replacement_record_id` (Core 01 REQ-01-087A), but Core 03 has no interaction contract for choosing the replacement or the merge counterpart. |
| `stub → canonical` normalization | REQ-03-246 permits an inspector flow and no key exists. Either add one or close it by prohibition. |
| Bulk resolution of sibling mentions | Core 02 requires a separate explicit action that no owner defines. |
| MITRE and data-source suggestions | REQ-03-276 permits them through declared hidden fields; no field key exists. State that none is declared. |
| Reserved entries | Reference-pack lookup needs a public projection of the consumer operations and its authorization. Report citation needs a record-level read and a placement for the builder. Flow-binding read-back is excluded in Network Flow v1. Graphs over workbook records need a new Graph source adapter. |
| Import route-family reservation | Resolved on 2026-12-02. The REQ-01-544 discovery mapping now lists `/api/v1/incidents/{incident_id}/committed-sources` for `import` beside `/api/v1/import-sessions`, matching REQ-01-033, Core 01 Table 17.1-A and the typed discovery fragment. |
| Network Flow contract major | Resolved on 2026-12-02. The Core 00 REQ-00-065 table row was a leftover from before the 2026-11-05 adoption of major 10 and now reads major 10, matching the Network Flow and Extensions NLSpecs and the typed recognition fragment. |
| Extensions Table 6-A | Resolved on 2026-12-02. The summary table now lists the committed-sources family for Import, major 10 for Network Flow and the retained-report-artifacts family for Snapshot and Reporting, matching the typed owner fragments. Because the two subsystem documents pin each other's version, the correction was recorded as one coordinated editorial patch: Extensions `0.14.9`, Network Flow `10.0.1`, and the Core 00 row. |

## 9. After adoption

This section is informative.

Typed projections follow the adopted text and are regenerated through Make,
never edited by hand: `contracts/view-inspector/index.json`, the per-surface
files under `contracts/view-schemas/`, the OpenAPI owner sources that carry the
vocabularies, and the generated Go and TypeScript packages. Schema edits need
`make source-check CHECK=schema` before and after generation.

The client needs handlers for `record_location` and the repaired
`surface_pivot`; until then REQ-03-306 keeps those features omitted, so the
amendment can be adopted ahead of implementation. Unit C replaces the Import
region currently composed into Details with the registered entry.

The formative study in Appendix D has not been run. Extending its protocol with
one pivot task and one hand-off task would give the first usability evidence for
these connections.
