# Inspector workflow connections: closure tracker

Status: drafted 2026-12-03. Units D, E and F were adopted on 2026-12-03 by the
maintainer's instruction "F, D and E", Units G and H by "Adopt G and H", Units I and L
by "Adopt I and L", Unit J by "Adopt J", Unit K by "Adopt K", and Unit M by "Adopt M" on
the same day; the records are Core 00 §1 and its adoption ledger. Every unit is
adopted. The Create related sub-group that Unit M left out was redrawn to keep
declared order and adopted into Design §12.7A as version 0.7.4 by "Adopt it" on
2026-12-03. No text of this work remains proposed. This file is non-normative. The adopted text is in the Core documents and, for Unit K,
in the Network Flow Activity NLSpec; where it differs from the drafts in section 5 the
adopted text governs. The typed projections, implementation and rows followed on 2026-12-03 and 2026-12-04 under `docs/handoffs/inspector-workflow-implementation-tracker.md`, whose section 14 records the final state.

## 1. Purpose and state

Units A, B and C made the inspector ("Record") the row-context entry to workflows on
2026-12-02 and 2026-12-03. They left a residue in Appendix E §E.1.5, in Core 03
REQ-03-323 and in the earlier tracker (follow-ons F1 to F6 and question Q-1). A review on
2026-12-03 swept Core 00 to 04, Appendices A to I, the subsystem NLSpecs, the guides and
research reports R01 to R09 for every workflow that touches a workbook page. It found six
more gaps. This tracker holds the proposed closure as ten independently adoptable units,
lettered D to M.

The capture hot path changes in no unit. Every addition is reached from an already
selected record, issues a request only when its command or region is activated, and adds
no column, cell editor, badge or request to grid rendering.

| Unit | Subject | Depends on | State |
| --- | --- | --- | --- |
| D | Referenced by: record-reference read and Relationships region | none | Adopted 2026-12-03. Implemented 2026-12-04, except the Notes case, which waits for the owner's adoption of feedback SF-4 of the implementation tracker. |
| E | Atomic evidence association | none | Adopted 2026-12-03. Implemented 2026-12-04. |
| F | Merge candidates independent of the working query | none | Adopted 2026-12-03. No route changes; implemented 2026-12-04. |
| G | Seeds, coordination matrix and REQ-03-256 | none; reads best with D | Adopted 2026-12-03. Implemented 2026-12-04. |
| H | Findings as a create target | none; reads best with D | Adopted 2026-12-03. Implemented 2026-12-04. |
| I | Base closures stated in Core | none | Adopted 2026-12-03. No route, key or field changes; conformance rows added 2026-12-04. |
| J | Record-context entry shape `v2` | none | Adopted 2026-12-03. Adds no row; the typed registry shape and generator checks landed 2026-12-03. |
| K | Network Flow entry from an IP Indicator | J, and Network Flow owner adoption | Adopted 2026-12-03 with Network Flow `10.1.0` and Extensions `0.14.10`. No route or wire change; the typed entry-target declaration, registry row and implementation landed 2026-12-04. |
| L | External enrichment statement | none | Adopted 2026-12-03. No contract changes; the AC-648 egress row was added 2026-12-04. |
| M | Appendices, Design and backlog | whichever units are adopted | Adopted 2026-12-03 without the Create related grouping. Creates no requirement. |

No unit is left, and no candidate remains: the Create related sub-group was adopted
on 2026-12-03 (section 8A).

On 2026-12-03 every unit was inserted as a labelled "proposed and not adopted" block
beside the section it amends. Each replacement of an adopted line was stated as
"On adoption …" inside its block and took effect only on explicit approval of that
line (section 7). Text for an adopted subsystem NLSpec stayed
in this file until that owner adopted it; the Network Flow text of Unit K is now
NF-REQ-054g.

Later on 2026-12-03 Units D, E and F were adopted. Their blocks became adopted text
and the adopted lines they replace were changed:

| Document | Adopted with Units D, E and F |
| --- | --- |
| Core 00 | §1 record paragraph and adoption-ledger row "Inspector connection closure"; owner-table row REQ-00-080 |
| Core 01 | REQ-01-712 as §7.4.5B; REQ-01-713 under "Evidence anchor for contextual creation"; `listRecordReferences` in the REQ-01-032A inventory and Table 3.3.5-A; `record_references` and `record_references_route` vocabulary rows; `relationships.referenced_by` in Table 7.4.1A-K and on all 17 rows of Table 7.4.1A-M; `create_related.evidence` key, seed and membership rows; `surface_pivot.evidence` on Task Requests; REQ-01-328 `create_inputs` and its two restatements; Table 7.4-B intent cells for Hosts, Identities and Task Requests |
| Core 02 | REQ-02-273 |
| Core 03 | REQ-03-319 Inspect row; REQ-03-322 `entity.merge` candidate cell; REQ-03-323 evidence clause removed; REQ-03-325; REQ-03-326 |
| Core 04 | REQ-04-172; AC-630 to AC-635 in the §9.4 list |
| `docs/design.md` | Version 0.7.2: Referenced by region, merge candidate list and evidence anchor in §12.7A |
| Appendices | A: closure rationale for D to F. D: inspector closure illustrations. E: unit table rows and the two closed entries. F: §F.7 rows. H: three practice rows in §3C |

Units G and H followed on 2026-12-03:

| Document | Adopted with Units G and H |
| --- | --- |
| Core 00 | §1 record paragraph and adoption-ledger row "Inspector connection closure, Units G and H" |
| Core 01 | Two Table 7.4.1A-V variants; "except as Table 7.4.1A-V states" in two Table 7.4.1A-S rows; `create_related.finding` in Tables 7.4.1A-K and S; ten Table 7.4.1A-M rows; the optional-surface sentence; the REQ-01-674 matrix (15 pairs); Table 7.4-B intent cells, including removal of "evidence refs" from the Findings cell |
| Core 03 | REQ-03-256 first sentence; REQ-03-258 count; REQ-03-323 bullets |
| Core 04 | AC-636 to AC-638 in the §9.4 list; the count in AC-569, which restates the matrix size, reads 15 |
| Appendices | A: no write-back, registry deferral and Findings rationale. D: five walkthrough rows. E: unit table rows and the REQ-03-323 summary. F: §F.7 rows. H: three practice rows |

Four details of the adopted text differ from the drafts in sections 5.1 and 5.2:

- REQ-01-712 names `404` `incident_not_found` as the concealed not-found response. Core
  01 §3.3.6.1 registers that code for a record-scoped route whose record is hidden.
- REQ-01-713 states the seed binding of `create_related.evidence` (`target_input_key`
  equal to `evidence.anchor_record_id`, `source.kind='selected_record_id'`), as
  REQ-01-674 does for coordination.
- REQ-01-713 states that its receipt members report the committed association, and
  REQ-01-070 names that exception.
- The Core 00 proposed block is now headed REQ-00-079 and covers Unit J only.

Three details of Units G and H differ from the drafts in sections 5.4 and 5.5:

- The optional-surface sentence is followed by "Such a group must be omitted from every
  surface while its target surface is not implemented." AC-638 requires absence, and
  the drafted exception only permitted it.
- The matrix cells list targets in the order the other rows use (`handoff`,
  `status_review`).
- The Unit I block in Core 03 now carries the note that REQ-03-323 gains AC-640 with
  Unit I, because the Unit G block that held it is gone.

`docs/design.md` is unchanged by Units G and H apart from its proposed §16.6. The
Create related grouping there was not adopted: it places the assessment and finding
commands ahead of the coordination commands, and Design §12.7 and §12.7A keep Workflow
rows in declared order.

Units I and L followed on 2026-12-03:

| Document | Adopted with Units I and L |
| --- | --- |
| Core 00 | §1 record paragraph and adoption-ledger row "Inspector connection closure, Units I and L" |
| Core 02 | REQ-02-274 under a new heading, §6.6 Entity normalization state |
| Core 03 | REQ-03-327 after REQ-03-126; the REQ-03-323 trailer gains AC-640 |
| Core 04 | REQ-04-173 after REQ-04-127, whose second paragraph now points to it; AC-639, AC-640 and AC-648 in the §9.4 list; AC-453 and AC-460 also verify REQ-04-173 |
| Appendices | A: the "What stays out" rationale. E: unit table rows, the external-enrichment entry and the REQ-03-323 summary. F: §F.7 rows and the AC-453 and AC-460 rows. H: one practice row |

Four details of Units I and L differ from the drafts in sections 5.6 and 5.9:

- REQ-02-274 says an entity is created `stub` "in every context of §6.3 and whether or
  not its identifiers are complete". Core 02 REQ-02-035 requires `stub` only when
  identifiers are incomplete or unverified, and the added clause settles the other case.
- REQ-02-274 says the state field is shown, sorted and filtered as Core 01 declares,
  and that no rule distinguishes the two states beyond that. Core 01 lists
  `host.host_state` and `identity.identity_state` as sort and filter fields, so the
  drafted "no rule may distinguish" was too wide.
- REQ-03-327 describes re-finalization as "an `evidence.attach_blob` attachment whose
  resulting state satisfies the bridge". Core 02 REQ-02-196a rejects attachment on an
  inconsistent record unless the resulting state satisfies the bridge, so the drafted
  "re-finalization through `evidence.attach_blob`" promised more than that rule allows.
  The requirement also opens by tying itself to the "explicit repair" of REQ-03-126.
- REQ-04-173 defines an incident-derived value with the list the replaced paragraph of
  REQ-04-127 carried (content, evidence bytes, filenames, indicators, hostnames,
  identities, investigative queries), so the prohibition is not narrowed. Its trailer
  also names AC-460, which tests the egress rule.

`docs/design.md` is unchanged by Units I and L.

Unit J followed on 2026-12-03:

| Document | Adopted with Unit J |
| --- | --- |
| Core 00 | §1 record paragraph and adoption-ledger row "Inspector connection closure, Unit J"; the REQ-00-079 owner row names `record_context_entry_v2`, says the generator reads Extensions typed owner fragments, and lists AC-641 and AC-642; the proposed block after the owner table is removed |
| Core 01 | REQ-01-711: member table (`seed`, new `eligibility`, `destination`, role hint), the no-alias sentence, closed vocabularies, generation failures, field-value seed rule, what the destination receives, three more eligibility conditions, and the `eligibility` column of the row table |
| Core 03 | REQ-03-321 steps 1 and 3 and the seed paragraph after step 6 |
| Core 04 | REQ-04-171 seed-operand paragraph; AC-641 and AC-642 in the §9.4 list |
| `docs/domain.md` | The Record-context entry glossary row names `record_context_entry_v2` |
| Appendices | A: "Core names the entry" rationale. E: unit table row. F: §F.7 rows |

Six details of Unit J differ from the draft in section 5.7:

- The seed paragraph of REQ-03-321 limits the memory-only rule to a field-value seed
  and says it reaches no URL "including a request URL". The draft applied the rule to
  every seed, which contradicted the adopted Import row: that row supplies the record
  identifier as the `record_id` query member of Core 01 REQ-01-685, and a Return
  origin holds the record anchor under Core 03 REQ-03-315. A record-identifier seed
  now reaches the destination "only as the row's owner contract admits it".
- The rule against source-preserving free-text seed fields is a rule on adding a key
  to the Core-owned seed field keys, not a generation failure. No typed marker
  classifies a field as source-preserving, so a generator could not decide it.
- The eligibility field rule says "a field whose values Core 01 or Core 02 limits to a
  closed token set" in place of the undefined term "closed-token field". The first
  adopted wording named Core 01 only; that was corrected the same day, because Core 02
  owns the `indicator.indicator_type` tokens that the Unit K row tests.
- The entry-target failure adds "or the owner publishes none", so a workspace row
  fails closed until the destination owner has a typed declaration.
- "A kind outside the member table" is listed as a generation failure, because AC-641
  tests an unknown kind.
- A field-value seed with no admissible value is listed in the eligibility conditions
  as well as in the seed rule, and REQ-01-711 states that the shape change alters no
  emitted configuration, fragment or digest, which is what AC-642 tests.

Unit J left the trailers of REQ-03-321 and REQ-04-171 unchanged. The criteria that test
their new paragraphs (AC-643, AC-644, AC-646, AC-647) need a field-value row; they
joined those trailers when Unit K was adopted.

`docs/design.md` is unchanged by Unit J apart from the wording of its proposed §16.6.

Unit K followed on 2026-12-03, on the three answers of K.3:

| Document | Adopted with Unit K |
| --- | --- |
| Network Flow Activity NLSpec | Version `10.1.0`. New §7.4 with NF-REQ-054g (workspace entry seed); NF-REQ-054b, 054c and 054d; one row each in Tables 1-A, 1-B, 4-A, 7-A and 7-C; NF-AC-128 in Table 23-A; NF-REQ-181; the Extensions pin in Table 1-B |
| Extensions NLSpec | Version `0.14.10`, an editorial pin patch: EXT-REQ-170 names Network Flow `10.1.0` |
| Core 00 | §1 record paragraph and adoption-ledger row "Inspector connection closure, Unit K"; the §4.2 Network Flow profile row names `10.1.0`; the REQ-00-079 owner row lists `network_flow_activity` and AC-643 to AC-647 |
| Core 01 | REQ-01-711: second registry row `flows_for_ip_indicator`, the seed field key and entry-target vocabularies, the label and outcome paragraph, the Hosts and Timeline paragraph, the "No other entry" sentence, and the trailer |
| Core 03 | REQ-03-321 step 5 and trailer |
| Core 04 | REQ-04-171 trailer; AC-643 to AC-647 in the §9.4 list |
| `docs/design.md` | Version 0.7.3: the `Open in Network Analysis` paragraph in §12.7A, with NF-REQ-054g named as the owner of the rest of the arrival state |
| `docs/domain.md` | The Record-context entry glossary row names `flows_for_ip_indicator` |
| Appendices | A: "Network activity from an Indicator" rationale. D: Indicators row and sequence diagram. E: unit table row; the future-only Network Flow entry removed. F: §F.7 rows. H: §3C practice row |

Ten details of Unit K differ from the drafts in section 5.8:

- Network Flow Table 1-A gained a version-change row for workspace entry behavior
  that adds no route, member, error code, closed wire token, persisted resource or
  state and changes no default: it increments the minor version. That row is what
  makes `10.1.0` the correct action.
- Table 1-B gained a "Core record-context entry" dependency row, because NF-REQ-006b
  requires a row for each dependency and the workspace now relies on the Core
  hand-off.
- The draft said the seeded result is "grouped by table". NF-REQ-054d limited grid
  grouping to contributor rows, so the adopted text adds the grid schema
  `network_flow.seeded_rows.v1` to NF-REQ-054b and extends NF-REQ-054c and 054d to
  seeded flow results.
- The seeded query sends the caller sort `network_flow_table_id` ascending, so the
  server order keeps each table's rows together and the client does not reorder.
- NF-REQ-119 fails `all_active_tables` above
  `network_flow.max_selected_tables_per_query`. The adopted text falls back to
  `selected_tables` with the first that many tables in workspace order, states the
  scope, and offers the rest as further explicit scopes.
- An invalid seed "issues no request that carries the value", which is what AC-646
  tests. The draft said only that the seed is discarded.
- The seed posture is spelled out (not in table metadata, a saved graph view, a Core
  saved view, a URL, browser storage or a server resource; lost on reload) in place
  of the reference to NF-REQ-054e.
- NF-REQ-054g names the typed declaration
  `contracts/network-flow/workspace-entry-targets.v1.json` and says it is outside the
  contract index and the Extensions owner fragment. Table 4-A gained a scope row and
  Table 23-A gained NF-AC-128.
- Core 03 REQ-03-321 step 5 says the owner shows its empty state "for that seed". It
  said "for that record", which a field-value destination never receives.
- The Core 01 row states `unavailable` in a closed incident without the "subject to
  confirmation" hedge, and the label and outcome description sit in a paragraph
  after the registry table as presentation hints.

Unit M followed on 2026-12-03, without the Create related grouping:

| Document | Adopted with Unit M |
| --- | --- |
| Core 00 | §1 record paragraph and adoption-ledger row "Inspector connection closure, Unit M" |
| Appendix A | The "Where the research is silent" paragraph; the section is now "Closure rationale, Units D to M" and names this tracker |
| Appendix E | §E.1.5: the table of closed items in place of the future-only list; the verification-debt note; the tracker reference; a unit-table row; the proposed block removed |
| `docs/design.md` | No adopted text. The §16.6 intro says Unit M was adopted without the grouping. No version change |

The rationale, illustrations, traceability rows and practice rows that section 5.10
lists for Appendices A, D, F and H were adopted with the units they describe, so Unit
M had only the Appendix A paragraph and the Appendix E entries left.

Five details of Unit M differ from the draft in section 5.10:

- The flow-binding row says "A further registry row seeded with the selected record
  id, which needs Network Flow NF-REQ-054g amended to admit a Core record
  identifier". The draft said "A second row"; the registry has two rows since Unit K,
  and NF-REQ-054g forbids the workspace from receiving a record identifier.
- The verification-debt note is dated "as of 2026-12-03".
- The paragraph on what REQ-03-323 closes gained "The table above states what each
  amendment needs first", because the table and that paragraph name the same items.
- The tracker paragraph ends "its findings are the gap register of the archived
  tracker", since "the tracker" would now read as this file.
- The Core 01 Table 7.4-B item of M.1 needed no change. The intent cells were aligned
  as each unit was adopted, and the Findings cell no longer names "evidence refs".

No block remains proposed. Design §16.6 holds a closing note only; its last candidate,
the Create related sub-group, was adopted into §12.7A on 2026-12-03 (section 8A).

## 2. The integration model

Every workflow found in the documents connects to a record through one of five
mechanisms. Each has one contract, so a new workflow becomes a registry row and not a
new mechanism.

| Mechanism | Where | Use | State after closure |
| --- | --- | --- | --- |
| Create related | Workflow section | Start the next artifact from this record, seeded | Rows and seeds corrected (E, G, H) |
| Show related | Workflow section | Grid-scale related sets on another surface | Two pivots added (E, G) |
| Referenced by | Relationships section | Small sets: what cites this record, read on demand | New (D) |
| Open in | Workflow section | Hand the record to a profile or auxiliary workspace | Shape generalised (J); Network Flow added (K) |
| Change state | Workflow, History, Relationships | Two-record and confirmed flows | Merge candidate list fixed (F) |

Three things stay out of the inspector by rule: a request that carries incident data to a
third party (L); a record marking itself for another subsystem, because row flags drift
from the report they feed (R01 L1116, R03 L768); and profile-owned read regions inside
Record (Core 03 REQ-03-321).

## 3. Decision ledger

"Closed" means the current profile still does not provide the item and Appendix E
records its prerequisites (Unit M).

| # | Question | Answer | Unit |
| --- | --- | --- | --- |
| 1 | Network Flow entry from an Indicator (F2) | Open. One registry row for IP indicators, seeded as an ordinary `network_flow.endpoint_ip` `eq` filter. No contribution or binding-digest change: an `incident_workspace` contribution is only `kind`, `contribution_id`, `workspace_key` (Extensions Table 16-B). Network Flow must adopt a workspace rule for accepting an entry seed and covering all active tables. | J, K |
| 2 | Atomic evidence association (F1); evidence from surfaces other than Timeline | Open. Create-only input `evidence.anchor_record_id` creates the `attached_evidence` link in the create transaction. Offered from Timeline, Hosts, Identities and Task Requests. | E |
| 3 | Merge candidates outside the working query (F4) | Open. Reuse Core 01 REQ-01-676; its eligibility rule equals the merge rule. One table cell changes. | F |
| 4 | Decision from a Task Request | Open. `create_related.decision` on Task Requests, seeding `decision.affected_record_ids`. | G |
| 5 | Coordination source and target matrix | Widen by three pairs that the operating-model guide already draws: Communications Log to Handoff, Handoff to Lesson, Status Review to Lesson. Not widened to Hosts, Identities, Evidence or Notes. | G |
| 6 | External enrichment | State the prohibition precisely now, with the conditions an extension profile must meet. | L |
| 7 | Reference-pack lookup beside a record | Closed. | M |
| 8 | MITRE or data-source suggestions | Closed. | M |
| 9 | Report citation or inclusion | Closed. The builder selects records; a record never marks itself. | M |
| 10 | Flow-binding read-back on Indicators | Closed. It becomes a second Open in row once Network Flow adds a binding read. Until then the entry of answer 1 shows the same rows. | M |
| 11 | Graph exploration over workbook records | Closed, lowest priority. | M |
| 12 | `stub -> canonical` normalization | Closed. Code and specification treat the two states alike, so a command would set a value nothing reads. Core 02 declares `canonical` reserved. | I |
| 13 | Bulk resolution of sibling mentions | Closed. | M |
| 14 | Evidence custody event command | Closed: no command and no region. | M |
| 15 | Typed link to a merged record; bundle identifiers (Q-1) | Closed by rule: a fresh link to a merged Host or Identity is rejected. Bundle import already preserves record identifiers (AC-165). | D |
| 16 | Sort Assessments by subject label (F6) | Already closed on 2026-12-03 by removing the sort field. A materialised label stays a recorded candidate. | M |
| 17 | Inbound references are invisible | Open. One Links-owned read and one collapsed region on every surface. Core 02 REQ-02-171 already requires "linked from" affordances to derive from directed links, and no route does. | D |
| 18 | Seeds land on the generic field | Open. Registry-only seed variants. No command writes back into the source row. | G |
| 19 | REQ-03-256 promises more than the registry offers | Narrow it to defer to Core 01 §7.4.1A. | G |
| 20 | Findings, Investigative Queries and Forensic Keywords are nearly isolated | Open in part: `create_related.finding`, and inbound citations through Unit D. | H |
| 21 | REQ-03-126 names an explicit repair that has no command | Clarify: Core 02 REQ-02-196a already defines the corrective action. | I |
| 22 | The hand-off registry admits only Import-like rows | Open: `record_context_entry_v2`. | J |

## 4. Per-page result

Every page gains the collapsed Referenced by region (Unit D) and keeps
`Open import source`. The count is Workflow-section commands excluding Open in.

| Page | Workflows the documents place on it | Added | Commands |
| --- | --- | --- | --- |
| Timeline | Mentions to entities, indicator observations, evidence, review, supersede, coordination, tasks, decisions | Evidence create becomes atomic; `New finding` | 8 to 9 |
| Hosts | Normalization and merge, parties, assessments, evidence requests | `New evidence`; merge candidates from the whole incident | 7 to 8 |
| Identities | As Hosts | As Hosts | 7 to 8 |
| Evidence | Request, receipt, availability, blobs, custody, parties, findings | `New finding`; inconsistent state names its corrective edit | 4 to 5 |
| Notes | Source links, related notes, evidence references | none | 2 |
| Indicators | Lifecycle, observations, network activity, enrichment | `New finding`; `Open in Network Analysis` for IP types | 2 to 3 |
| Assessments | Subject, prior history, re-assessment | `New finding` | 4 to 5 |
| Task Requests | Status, requester, linked records, escalation, evidence | `New decision`; `New evidence`; show related evidence | 4 to 7 |
| Decisions | Approval, supersede, follow-up work | Show related task requests; `New task` seeds the decision field | 3 to 4 |
| Parties | Where used | none | 5 |
| Communications Log | Attendees, action tasks, decisions | `New handoff` | 2 to 3 |
| Handoff | Open tasks and decisions, acknowledgement | `New lesson` | 2 to 3 |
| Status Review | Blocked tasks, open decisions, pending evidence | `New lesson` | 2 to 3 |
| Lesson | Follow-up tasks | none | 1 |
| Findings | Supporting and contradictory records | none; now a create target from five pages | 2 |
| Investigative Queries | Tasks, findings | `New finding` | 1 to 2 |
| Forensic Keywords | Tasks | none | 1 |

Timeline reaches nine create commands. The mitigation is presentation only and belongs
to Design §12.7A (Unit M).

## 5. Units

### 5.1 Unit D: Referenced by

Adopted 2026-12-03. The text below is the draft as proposed; the Core documents hold
the adopted text.

#### D.1 Core 01

**REQ-01-712 — proposed record-reference read amendment**

Proposed and not adopted. Placement: a new §7.4.5B after REQ-01-675, and one row in the
public route inventory beside `listNoteAssociations`.

Links owns the read `GET /api/v1/records/{record_id}/references`
(`listRecordReferences`). Workbook composes it and supplies labels. The read adds no
field, registry or pivot, and it persists nothing.

The read lists active links (Core 02 REQ-02-169) that have the addressed record as one
endpoint. Membership is closed:

| Direction | Link condition | Included link types |
| --- | --- | --- |
| `incoming` | The addressed record is `dst_record_id`; any `field_key` | `references_record`, `supported_by`, `references_artifact`, `attached_evidence`, `derived_from`, `supersedes` |
| `outgoing` | The addressed record is `src_record_id` and `field_key` is null | The same six types |

A field-routed outgoing link is already a field of the row and is not listed. The read
MUST NOT list `observed_on_host`, `observed_as_identity`, `references_indicator` or
`merged_into` links, entity mentions, indicator observations, or tombstoned links. For a
Note it MUST NOT list a null-field binding that REQ-01-675 presents. A link type added to
the closed vocabulary later is not listed until this membership is amended.

The request accepts only optional `direction` (`incoming` or `outgoing`; omitted means
both) and the common `limit` and `cursor_token` members. §3.3.7 applies with default 100
and maximum 500. Query validation follows the order and the error table of REQ-01-675
with `direction` in the place of `kind`, except that an omitted `direction` is valid.

Each item contains exactly: opaque `item_ref`, `direction`, `link_type`, nullable
`field_key`, counterpart `record_id`, and the counterpart's `view_schema_id` and
`display_text` under REQ-01-615a and REQ-01-333a. The response carries no row content,
row version, count or total.

Order is link creation time descending, then stable link identity descending. Paging is
live-authorized keyset. The cursor binds actor, incident, record, direction, ordering and
effective limit.

| Counterpart state | Result |
| --- | --- |
| Soft-deleted | Not listed. |
| Merged away | Its active links were repointed under Core 02 REQ-02-170, so the survivor is listed. |
| Superseded | Listed unchanged. |
| No canonical base surface | Listed without `view_schema_id`; the client shows it as unavailable. |

An addressed record that is absent, soft-deleted, merged away, in another incident, or in
an incident the caller cannot read MUST receive the same concealed not-found response
that the record history route returns for a record the caller cannot see. These cases
MUST be indistinguishable.

The read is bounded by the incident and reads active links only. It reads no free text,
history or evidence metadata, emits no mutation, revision or collaboration event, and
MUST respect cancellation. It MAY add one index that serves incoming keyset paging and
MUST NOT rewrite link data.

A direct reference field that Links does not mirror as a link is outside this read. The
surface that such a field targets MUST carry the Table 7.4.1A-P pivot to the referring
surface. In the current profile those fields are the party references, reached from
Parties, and `assessment.subject_ref`, reached from Hosts and Identities.

**Registry rows — proposed additions to closed tables**

Proposed and not adopted.

| Table | Row |
| --- | --- |
| `route_binding.kind` vocabulary | `record_references`: "Read the active links that cite the selected record, or that it holds outside a field, through REQ-01-712." |
| `route_binding.owner` vocabulary | `record_references_route`: "`GET /api/v1/records/{record_id}/references`; REQ-01-712." |
| Table 7.4.1A-K, after `relationships.open_record` | `relationships.referenced_by`; panel `relationships`; kind `record_references`; owner `record_references_route`; role `null`; `mutates=false`; `requires_confirmation=false`; disabled when `no_row_selected`, `authorization_lost`, `record_deleted`; success `preserve_selected_row`; failure `show_same_shell_error_preserve_selection` |
| Table 7.4.1A-M | Every row gains `relationships.referenced_by` after `relationships.open_record`. |

#### D.2 Core 02

**REQ-02-273 — proposed reference derivation amendment**

Proposed and not adopted. Placement: §12.1, after REQ-02-171.

The record-reference read of Core 01 REQ-01-712 is a derivation of the current directed
links under REQ-02-171. It persists no reverse row, count or summary.

A fresh link addition whose source or destination is a Host or Identity in state
`merged` MUST be rejected with the same error the owning mutation returns for a
soft-deleted endpoint. Merge-time repointing under REQ-02-170 is not a fresh addition.
Replay of an exact committed request is unchanged.

The second paragraph closes tracker question Q-1. A merged entity remains a historical
row with `merged_into_record_id` set (Core 02 §9), so without this rule a new link can
target it.

#### D.3 Core 03

**REQ-03-325 — proposed Referenced by region amendment**

Proposed and not adopted. Placement: §16.2, after REQ-03-323.

The Relationships section presents `relationships.referenced_by` as one region,
collapsed by default, with two headings: `Referenced by` for incoming items and
`Linked from this record` for outgoing items.

Opening Record, changing selection, scrolling, and choosing the section MUST NOT request
the read. Expanding the region is the request. While the region stays expanded, the
client reads a newly selected record once selection has been stable for 250 ms. A
retarget, collapse or close aborts the earlier read, and a response for an earlier
subject MUST be discarded.

The client requests `limit=25`, retains at most 100 items for one subject, and follows
`next_cursor` only on explicit activation. Expansion state is held in memory for the
browser runtime. It is not saved-view state, a workbook preference or URL state.

The region shows no count and no attention mark, issues no automatic retry, and
subscribes to no change feed. A `record_changed` for the subject, or an accepted create
whose receipt names the subject as source or anchor, marks the listing stale and offers
`Refresh`. Results MUST NOT take focus.

The region MUST NOT be presented as a complete inventory. It names the Show related
commands that reach what it omits, and an empty result reads as no listed references,
not as no relationships. Each item opens through `relationships.open_record` and pushes
one Return origin. An item without a `view_schema_id` is shown as unavailable and cannot
be opened. The region is unavailable for a soft-deleted record and available in a closed
incident.

Under REQ-03-319 the key contributes one Inspect command, which opens Record on
Relationships with the region expanded.

**Replaces adopted text** in the REQ-03-319 family table:

| Adopted | On adoption |
| --- | --- |
| `panel_read`, `evidence_access`, `details.update` → Inspect | `panel_read`, `evidence_access`, `record_references`, `details.update` → Inspect |

#### D.4 Core 04

**REQ-04-172 — proposed reference read authorization amendment**

Proposed and not adopted. Placement: §2, after REQ-04-127a.

The record-reference read of Core 01 REQ-01-712 is a read operation. It requires current
membership of the record's incident in any role and is permitted in a closed incident.
Every page MUST re-derive authorization. An addressed record or a counterpart that the
caller may not read MUST behave exactly as one that does not exist, and the response MUST
carry no count or total from which a hidden record could be inferred. `deployment_admin`
alone grants nothing. The read introduces no record-specific ACL and causes no
third-party egress.

Acceptance criteria, proposed:

- **AC-630.** For a fixture record cited through each included link type, the read
  returns exactly those items with direction, link type, field key, counterpart identity
  and label, newest first. Mention, observation, `observed_on_host`,
  `observed_as_identity`, `references_indicator`, `merged_into` and tombstoned links never
  appear, and a field-routed outgoing link never appears.
- **AC-631.** An absent, soft-deleted, merged-away or other-incident addressed record,
  and a caller who is not a member, receive byte-identical responses. A soft-deleted
  counterpart is absent. A counterpart merged after the link was created appears as its
  survivor. A fresh link addition to a merged Host or Identity fails.
- **AC-632.** With the region collapsed, opening Record and moving selection across
  twenty rows issues zero reference requests. Expanded, a retarget aborts the prior read
  and no response for an earlier subject renders. Both AC-627 timing predicates still
  hold with the region expanded.

#### D.5 Core 00

**REQ-00-080 — proposed owner-table row**

Proposed and not adopted. Placement: the owner table, after the REQ-00-079 row.

| Concern | Primary owner | Supporting | Rule | Requirement | Profile | Acceptance |
| --- | --- | --- | --- | --- | --- | --- |
| Record-reference read: links that cite a selected record | Core 01 §7.4.1A and §7.4.5B for the read contract, item shape, membership and the `record_references` binding | Core 02 §12.1 for derivation and the merged-endpoint rule; Core 03 §16.2 for interaction; Core 04 §2 and §9 for authorization, non-disclosure and conformance; appendices and guides for non-normative usage only | Core 01 owns the read and its membership. Core 02 owns the derivation rule. Core 03 owns interaction. Core 04 owns authorization and acceptance. | REQ-00-080 | base | AC-630 through AC-632 |

The adoption ledger gains one row naming the adopted units and their requirements.

#### D.6 Later contract and code areas

Names only; none changes in this step. `contracts/view-inspector/index.json`,
`contracts/view-schemas/*.json`, `contracts/openapi-source/owners/`,
`tools/contractgen/view_inspector_validation.go`, the Links migration and
`internal/modules/links/` (read and endpoint check), `internal/modules/workbook/` (route
composition), `apps/web/src/workbook/features/`.

### 5.2 Unit E: atomic evidence association

Adopted 2026-12-03. The text below is the draft as proposed; the Core documents hold
the adopted text.

#### E.1 Core 01

**REQ-01-713 — proposed evidence anchor amendment**

Proposed and not adopted. Placement: after REQ-01-674.

The existing `POST /api/v1/incidents/{incident_id}/views/{view_schema_id}/rows` route
MUST admit, for the Evidence target, optional and nullable create-only input
`evidence.anchor_record_id` with `value_contract_id='same_incident_record_ref_v1'`. The
input MUST NOT become a schema field, an Evidence scalar, a patch target, or generic
context storage. Omission supplies no anchor. Explicit JSON null records an explicitly
cleared anchor and creates no relationship. A non-null value MUST be one exact stable
record identifier, without trimming, label resolution or target creation.

The exhaustive anchor matrix is the Timeline, Hosts, Identities and Task Requests
surfaces. A saved view over one of these schemas follows the same matrix.

A non-null anchor MUST create exactly one `attached_evidence` relationship with the
anchor as `src_record_id` and the created Evidence as `dst_record_id`,
`provenance='manual'` and `confidence=null`, in the same transaction as the Evidence
record, its revision history, projection, collaboration publication intent and replay
result. `field_key` is `timeline.attached_evidence_ids` for a Timeline anchor and null
for every other anchor. The client MUST NOT issue a second association write. No
Evidence, relationship, custody event or blob association may survive a rejected
transaction.

For a Timeline anchor the relationship is an ordinary addition to the collection
`timeline.attached_evidence_ids`, which Timeline owns. The Timeline row version MUST
advance exactly once in the same change set, and a `record_changed` MUST be published
for it. The request carries no base version for the anchor; the addition follows the
collection-addition concurrency rule of the owning schema. For every other anchor the
anchor's row version is unchanged, and dependent counts and projections refresh as for
any link change.

For fresh creation the anchor MUST be validated as active, visible, unmerged, in the
route incident and within the matrix, inside the creation transaction. An invalid,
foreign, deleted, merged or unsupported anchor MUST fail with
`400 invalid_mutation_payload` identifying `evidence.anchor_record_id`, without
disclosing foreign protected content. Ordinary incident authorization and concealment
checks precede this validation.

Creation and replay with an anchor MUST return the ordinary mutation receipt plus
`anchor_record_id`, `link_type='attached_evidence'` and the nullable `field_key`.
Creation without an anchor keeps the ordinary receipt shape. Request comparison MUST
include the supplied anchor input, distinguishing omission, explicit null and
identifiers; a request that omits it keeps its previous hash. Replay, changed input
under one identity, and replay after closure follow REQ-01-674.

`evidence.initial_object_blob_id` MAY be supplied in the same request. The Evidence
minimum create signal is unchanged, and an anchor does not satisfy it.

**Replaces adopted text**

| Location | Adopted | On adoption |
| --- | --- | --- |
| REQ-01-328, `create_inputs` | "exactly one optional, non-null descriptor with `input_key=evidence.initial_object_blob_id`, `value_contract_id=object_blob_id_v1`, `required=false`, and `nullable=false`" | "exactly two optional descriptors. The first has `input_key=evidence.initial_object_blob_id`, `value_contract_id=object_blob_id_v1`, `required=false`, and `nullable=false`. The second has `input_key=evidence.anchor_record_id`, `value_contract_id=same_incident_record_ref_v1`, `required=false`, and `nullable=true`, under REQ-01-713" |
| Table 7.4.1A-K, `create_related.evidence`, disabled conditions | `no_row_selected`, `incident_closed`, `authorization_lost` | `no_row_selected`, `incident_closed`, `authorization_lost`, `row_version_changed`, `record_deleted` |
| Table 7.4.1A-S, `create_related.evidence` | "No seed. The draft creates one Evidence row through ordinary row creation. The client then associates it with the selected Timeline row through a second ordinary mutation that adds the new record to `timeline.attached_evidence_ids`. The two writes are not atomic: when the second fails, the Evidence row remains and the association stays pending for explicit retry." | "Seed selected `record_id` into editable create-only input `evidence.anchor_record_id` under REQ-01-713; the Evidence minimum create signal remains required." |

**Registry rows — proposed additions**

| Table | Change |
| --- | --- |
| Table 7.4.1A-M | `create_related.evidence` on Hosts, Identities and Task Requests; `surface_pivot.evidence` on Task Requests. |
| Table 7.4.1A-P | No change: `surface_pivot.evidence` keeps its one binding. |

No Core 00 owner row is needed. REQ-00-078 covers the registry rows, and Core 01 §7.4.4
owns the Evidence create contract.

#### E.2 Core 03

**REQ-03-326 — proposed evidence anchor draft amendment**

Proposed and not adopted. Placement: §16.4, after REQ-03-258.

A contextual Evidence create under Core 01 REQ-01-713 retains one editable draft under
the REQ-03-258 rules for retention, source editing, readiness and replay. The anchor is
shown by label and surface before submission, and the analyst MAY clear it. The command
is `New evidence`. The commit is labelled `Create evidence and link` when an anchor is
present and `Create evidence` when it is cleared. The client issues exactly one write,
and the originally selected record stays selected on success. Inline Evidence creation
in the Evidence grid is unchanged and sends no anchor.

**Replaces adopted text** in REQ-03-323:

| Adopted | On adoption |
| --- | --- |
| "`create_related.decision` is not offered from Task Requests, and `create_related.evidence` is offered only from Timeline." | "`create_related.decision` is not offered from Task Requests." Unit G removes the remaining sentence. |

#### E.3 Acceptance criteria, proposed

- **AC-633.** Creating Evidence with a Timeline anchor yields one change set, the
  Evidence in `timeline.attached_evidence_ids`, and the Timeline row version advanced by
  exactly one. With a Host anchor the Host row version is unchanged and
  `surface_pivot.evidence` from that Host returns the Evidence.
- **AC-634.** An invalid, deleted, merged or Notes-type anchor fails with
  `invalid_mutation_payload` naming the input and leaves no Evidence, link, custody event
  or blob association. Replay of a committed request returns the original receipt.

#### E.4 Later contract and code areas

`contracts/view-schemas/cartulary.view.evidence.v1.json`,
`contracts/view-inspector/index.json`, `internal/modules/evidence/` (create validation
and initial blob create), the Timeline collection store, `apps/web` Evidence create flow.
The riskiest item is the cross-owner write: an Evidence create advances a Timeline row
version. Mention resolution is the precedent.

### 5.3 Unit F: merge candidates independent of the working query

Adopted 2026-12-03. The replacement below is now the text of Core 03 REQ-03-322.

**Replaces adopted text** in the Core 03 REQ-03-322 table, `entity.merge` row,
Candidate list cell:

| Adopted | On adoption |
| --- | --- |
| "Entity rows of the same type that the active surface currently holds, excluding the selected record and any row whose normalization state is neither `stub` nor `canonical`" | "A paged, searchable read of Core 01 REQ-01-676 for the selected record's entity type, independent of the working query. The selected record is omitted. The chosen candidate's current row is read once through the Core 01 REQ-01-680 locator on its base surface with no filter. A candidate that the locator reports unavailable cannot be chosen." |

No route changes. REQ-01-676 already limits candidates to visible, non-deleted, unmerged
`stub` or `canonical` entities and returns each candidate's `row_version`.

- **AC-635, proposed.** With the working query filtering out a duplicate Host,
  `entity.merge` lists it, the review shows its merge plan, and the merge succeeds.
  AC-628 is re-run after adoption.

Later code area: the `apps/web` merge flow only.

### 5.4 Unit G: seeds, coordination matrix and REQ-03-256

Adopted 2026-12-03. The text below is the draft as proposed; the Core documents hold
the adopted text.

#### G.1 Core 01

**Registry rows — proposed additions**

Proposed and not adopted.

| Table | Row |
| --- | --- |
| Table 7.4.1A-V | `create_related.task_request` on `cartulary.view.decisions.v1`: "Seeds `task.decision_record_id` from the selected record id, in place of `task.linked_record_ids`." |
| Table 7.4.1A-V | `create_related.decision` on `cartulary.view.hosts.v1`, `cartulary.view.identities.v1` and `cartulary.view.task_requests.v1`: "Seeds `decision.affected_record_ids` from the selected record id, in place of `decision.support_refs`." |
| Table 7.4.1A-M | `create_related.decision` on Task Requests; `surface_pivot.task_requests` on Decisions; `create_related.handoff` on Communications Log; `create_related.lesson` on Handoff and on Status Review. |

**Replaces adopted text**

| Location | Adopted | On adoption |
| --- | --- | --- |
| Table 7.4.1A-S, `create_related.task_request` | "Seed selected `record_id` into `task.linked_record_ids`. Seeded links do not satisfy target create minima." | "Seed selected `record_id` into `task.linked_record_ids`, except as Table 7.4.1A-V states. Seeded links do not satisfy target create minima." |
| Table 7.4.1A-S, `create_related.decision` | "Seed selected `record_id` into `decision.support_refs`. Seeded links do not satisfy target create minima." | "Seed selected `record_id` into `decision.support_refs`, except as Table 7.4.1A-V states. Seeded links do not satisfy target create minima." |
| REQ-01-674 matrix, `cartulary.view.comm_log.v1` | `status_review` | `status_review`, `handoff` |
| REQ-01-674 matrix, `cartulary.view.handoff.v1` | `status_review` | `status_review`, `lesson` |
| REQ-01-674 matrix, `cartulary.view.status_review.v1` | `comm_log` | `comm_log`, `lesson` |
| REQ-01-674 | "Each of these 12 inspector features" | "Each of these 15 inspector features" |

#### G.2 Core 03

**Replaces adopted text**

| Location | Adopted | On adoption |
| --- | --- | --- |
| REQ-03-256, first sentence | "From a selected Timeline, Host, Identity, Evidence, Notes, Task Requests, or Decisions row, the analyst MUST be able to create or link a `task_request`, `decision`, structured coordination artifact, or incident-scoped party reference without leaving the workbook flow when the active surface exposes requester, collector, source, audience, or attendee semantics." | "From a selected row, the analyst MUST be able to create each related record that Core 01 §7.4.1A declares for the active surface, and to create, link or clear a party reference where that surface carries a party-pair key, without leaving the workbook flow." |
| REQ-03-258 | "The 12 contextual coordination actions" | "The 15 contextual coordination actions" |
| REQ-03-323, two bullets | "`create_related.decision` is not offered from Task Requests, and `create_related.evidence` is offered only from Timeline." and "The coordination source and target matrix of Core 01 REQ-01-674 is unchanged." | Both removed. One bullet added: "No command writes a created record's identifier into a field of the selected record, except the Timeline evidence collection under Core 01 REQ-01-713." Without Unit E the exception clause is omitted. |

No write-back is offered. `handoff.open_task_ids`, `handoff.open_decision_ids`,
`status_review.blocked_task_ids` and `status_review.open_decision_ids` are checkpoint
statements, and REQ-01-674 forbids source context from implying them.
`lesson.follow_up_task_ids` and `comm_log.action_task_ids` could be filled in principle;
they stay closed and are recorded in Appendix E. The created task is visible on its
source through Unit D.

#### G.3 Acceptance criteria, proposed

- **AC-636.** A task created from a Decision has `task.decision_record_id` set. A
  decision created from a Host, an Identity or a Task Request lists that record in
  `decision.affected_record_ids`. A task created from a Handoff, Status Review, Lesson or
  Communications Log record leaves the source's fields and row version unchanged.
- **AC-637.** Each of the 15 matrix pairs creates exactly one `references_artifact`
  link, and any other pair is rejected.

Later contract and code areas: `contracts/view-inspector/index.json`,
`internal/modules/artifacts/` (source matrix), `apps/web` coordination create flows.

### 5.5 Unit H: Findings as a create target

Adopted 2026-12-03. The text below is the draft as proposed; the Core documents hold
the adopted text.

**Registry rows — proposed additions**

Proposed and not adopted.

| Table | Row |
| --- | --- |
| Table 7.4.1A-K, after `create_related.assessment` | `create_related.finding`; panel `workflow`; kind `view_row_create`; owner `view_row_create_route`; role `editor`; `mutates=true`; `requires_confirmation=false`; disabled when `no_row_selected`, `incident_closed`, `authorization_lost`; success `preserve_selected_row`; failure `show_same_shell_error_invalidate_pending_action` |
| Table 7.4.1A-S | `create_related.finding`: "Seed selected `record_id` into `finding.supporting_refs`. Seeded links do not satisfy target create minima." |
| Table 7.4.1A-M | `create_related.finding` on Timeline, Evidence, Indicators, Assessments and Investigative Queries. |

**Replaces adopted text** in Core 01 §7.4.1A:

| Adopted | On adoption |
| --- | --- |
| "A required surface may not omit a declared feature group." | "A required surface may not omit a declared feature group, except a `view_row_create` group whose target is a standardized optional surface that is not implemented." |

Findings is a standardized optional surface. Its supporting and contradictory
references are link-backed, so Unit D shows the Findings that cite a record. Reference
fields on Investigative Queries and Forensic Keywords, and creating a keyword from a
finding, stay recorded candidates.

- **AC-638, proposed.** `create_related.finding` seeds `finding.supporting_refs`, and
  the key is absent from every emitted configuration when Findings is not implemented.

Later contract and code areas: `contracts/view-inspector/index.json`, `apps/web`.

### 5.6 Unit I: base closures stated in Core

Adopted 2026-12-03. The text below is the draft as proposed; the Core documents hold
the adopted text.

**REQ-02-274 — proposed normalization-state amendment**

Proposed and not adopted. Placement: Core 02 §6.

In the current profile every Host and Identity is created in state `stub`, and no route,
command or automatic rule moves an entity to `canonical`. The value `canonical` is
reserved. Portability import and rollback MUST accept it where a prior state carries it.
No rule in the current profile may distinguish `stub` from `canonical`: resolution,
candidate discovery, merge eligibility, projection and export treat them alike. Defining
a `stub -> canonical` transition requires an amendment that states what `canonical`
asserts, who may set it, how it reverses, and at least one behavior that reads it.

Optional and separate: move `host.host_state` and `identity.identity_state` from
default-visible to default-hidden, because the column reads `stub` on every row. That
changes a view schema and is not part of this unit unless approved.

**REQ-03-327 — proposed inconsistent-Evidence amendment**

Proposed and not adopted. Placement: Core 03, after REQ-03-126.

The corrective action of Core 02 REQ-02-196a is an ordinary `evidence.lifecycle_state`
edit under `details.update` whose resulting state satisfies the bridge, or
re-finalization through `evidence.attach_blob`. The Evidence section MUST show the
inconsistent state and name that edit. The current profile defines no repair command.

Acceptance criteria, proposed:

- **AC-639.** On inconsistent Evidence, preview and download fail closed, a lifecycle
  edit that satisfies the bridge restores access, and no repair command is emitted.
- **AC-640.** No emitted configuration carries a normalization, bulk-mention, custody or
  MITRE key. Resolution, merge and candidate results are identical for a `stub` and a
  `canonical` fixture.

### 5.7 Unit J: record-context entry shape `v2`

Adopted 2026-12-03. The text below is the draft as proposed; the Core documents hold
the adopted text.

This unit is Core only and adds no row. It keeps the 2026-12-02 decision that Core owns
the registry and that no Extensions contribution, owner fragment or binding digest
changes.

#### J.1 Core 01

**REQ-01-711 — proposed entry shape amendment**

Proposed and not adopted. `record_context_entry_v2` replaces `record_context_entry_v1`
in place, with no alias. The registry is a packaged build-time artifact with one
generator and one consumer.

**Replaces adopted text**: the member table of REQ-01-711.

| Member | Rule on adoption |
| --- | --- |
| `profile_id`, `entry_key`, `route_family`, `source_view_schema_ids[]`, `label`, `closed_incident` | Unchanged. |
| `seed` | Exactly one of `{ "kind": "selected_record_id" }` or `{ "kind": "selected_field_value", "field_key": <key> }`. |
| `eligibility` | Exactly one of `{ "kind": "always" }` or `{ "kind": "field_in", "field_key": <key>, "values": [1..16 tokens] }`. |
| `destination` | Exactly one of `{ "kind": "incident_control", "control_key": <key> }` or `{ "kind": "extension_workspace", "workspace_key": <key>, "entry_target": <token> }`. |
| `minimum_incident_role` | Presentation hint. A client MAY omit an entry that the caller's role cannot use. The destination still decides. |

**Replaces adopted text**: the sentence "A seed other than the selected record id, a
conditional entry, and a destination inside an extension workspace are outside this
shape; each needs its own amendment and the destination owner's adopted contract."

On adoption:

A new kind, seed field key, control key or entry target needs a Core 01 amendment. A row
whose destination a profile owns additionally needs that owner's adopted contract for
the control or entry target. `entry_target` is an opaque token that the destination
owner declares; Core assigns it no meaning.

The closed vocabularies are Core-owned:

| Vocabulary | Members |
| --- | --- |
| Seed, eligibility and destination kinds | As the member table states. |
| Seed field keys | Empty until a row adds one. |
| `control_key` | `committed_sources`. |
| `(profile_id, workspace_key, entry_target)` | Empty until a row adds one. |

A generated projection MUST fail when:

- `seed.field_key` is outside the seed field list, is not a scalar string field of every
  source schema, or is a source-preserving free-text field;
- `eligibility.field_key` is not a closed-token field of every source schema, or a value
  is outside that field's registry;
- `workspace_key` is not declared by an `incident_workspace` contribution of
  `profile_id`;
- `entry_target` is absent from the owner's typed entry-target declaration;
- a `selected_record_id` seed names a destination whose owner contract admits no Core
  record identifier.

A field-value seed is the committed value of `field_key` in the selected record's
current view row. A value that is absent, null, not a string, longer than 256 UTF-8
bytes, or contains a control character makes the entry ineligible. Core MUST NOT trim,
normalise, defang or refang it.

The destination receives exactly `{ record_id }` or `{ entry_target, value }`. It MUST
NOT receive the entry key, the source surface, the field key or the label, and for a
field-value seed it MUST NOT receive the record identifier.

Two conditions join the eligibility list:

- for an `extension_workspace` destination, `(profile_id, workspace_key)` is in the
  renderable workspace set of Core 03 REQ-03-011A;
- the `eligibility` predicate holds on the selected record's current view row.

Evaluating eligibility MUST NOT issue any request. A client MUST omit an entry whose
kind, control key or entry target it does not implement.

The existing row is restated with `eligibility: { "kind": "always" }`. Its behavior is
unchanged.

#### J.2 Core 03

**Replaces adopted text** in REQ-03-321:

| Location | Adopted | On adoption |
| --- | --- | --- |
| Step 1 | "Capture the origin under §2.5.5 and the selected record identifier." | "Capture the origin under §2.5.5 and the seed: the selected record identifier, or the field value, read once." |
| Step 3, first sentence | "Open the named incident control." | "Open the named destination: the incident control, or the extension workspace through ordinary sheet selection." |

**REQ-03-321 — proposed seed handling addition**

Proposed and not adopted. Placement: after step 6.

A seed is held in memory for one activation. It MUST NOT be written to a URL path,
query or fragment, history state, web storage, a saved view, a workbook preference, a
Return origin, a log or telemetry. It is bound to the incident in which it was captured
and is discarded when that incident is no longer active or the destination is
unavailable. A seeded arrival issues only read requests; any mutation needs a further
explicit user action. Return into an extension workspace restores its root only.

The sentence "A profile MUST NOT contribute attention, notices, counts, or read regions
to the Record destination" is unchanged.

#### J.3 Core 04

**REQ-04-171 — proposed seed operand addition**

Proposed and not adopted. Placement: appended to REQ-04-171.

A destination MUST use a field-value seed only as a value operand of an input that its
own contract already validates. It MUST NOT use the seed as a field key, operator,
scope, identifier, sort, limit, URL or markup, and MUST NOT persist it. An entry for an
extension workspace MUST NOT render for a caller to whom the shell does not render that
workspace.

#### J.4 Core 00

**Replaces adopted text** in the REQ-00-079 owner row: `record_context_entry_v1` becomes
`record_context_entry_v2`, and the row adds "Extensions typed owner fragments are read
by the generator only." The sentence "No Extensions contribution, owner fragment, or
binding digest changes." stays.

#### J.5 Acceptance criteria, proposed

- **AC-641.** Registry generation fails for each of: an undeclared workspace key, an
  undeclared entry target, a seed field outside the list, an eligibility value outside
  the field registry, and an unknown kind.
- **AC-642.** Every emitted `inspector_config_v1`, owner fragment and descriptor digest
  is byte-identical before and after the unit.

Later contract and code areas: `contracts/view-inspector/index.json`, its schema under
`tools/schemas/`, `tools/contractgen/view_inspector_validation.go`, the generated
registry packages, `apps/web/src/workbook/inspector/WorkbookRecordContextEntries.ts`.

### 5.8 Unit K: Network Flow entry from an IP Indicator

Adopted 2026-12-03. The text below is the draft as proposed; Core 01 REQ-01-711 and
Network Flow Activity NF-REQ-054g hold the adopted text.

This unit needed Unit J and the Network Flow owner's adoption of the companion text in
K.2. The Core row and the companion text were adopted together.

#### K.1 Core 01

**REQ-01-711 — proposed Network Flow entry row**

Proposed and not adopted.

| Member | Value |
| --- | --- |
| `profile_id` / `entry_key` | `network_flow_activity` / `flows_for_ip_indicator` |
| `route_family` | `/api/v1/incidents/{incident_id}/network-flow` |
| `source_view_schema_ids[]` | `cartulary.view.indicators.v1` |
| `seed` | `selected_field_value`, `indicator.normalized_value` |
| `eligibility` | `field_in`, `indicator.indicator_type`, `[ipv4_addr, ipv6_addr]` |
| `destination` | `extension_workspace`, `network_analysis`, entry target `network_flow.endpoint_ip` |
| Role hint | `viewer` |
| Closed incident | `unavailable`; confirmed under K.3 |
| Label and outcome | `Open in Network Analysis`; "Flows with this address as either endpoint" |

The same unit adds `indicator.normalized_value` to the seed field list and
`(network_flow_activity, network_analysis, network_flow.endpoint_ip)` to the entry
target list.

**Replaces adopted text** in REQ-01-711:

| Adopted | On adoption |
| --- | --- |
| "The current-profile registry has exactly one row:" | "The current-profile registry has exactly two rows:" |
| "No other entry is defined. A Network Flow entry, external enrichment, reference-pack lookup, report citation, flow-binding read-back, and graph exploration over workbook records are not current-profile entries." | "No other entry is defined. External enrichment, reference-pack lookup, report citation, flow-binding read-back, and graph exploration over workbook records are not current-profile entries." |

Hosts and Timeline are not sources. Hosts declare no IP field, and
`timeline.ip_address_text` is source-preserving free text, which the seed field rule
excludes. Their path is the Indicator observed on the row, then this entry.
`indicator.normalized_value` and `indicator.indicator_type` are identity-defining and
immutable on an existing row, and every schema-declared field appears in the full view
row whether or not it is visible, so the seed needs no read and cannot go stale.

#### K.2 Network Flow companion text

This text was the draft for the Network Flow owner. It was adopted, with the
differences listed in section 1, as NF-REQ-054g of
`docs/network-flow-activity-nlspec.md` version `10.1.0`.

**NF-REQ (number unassigned) — proposed workspace entry seed**

Network Analysis accepts at most one entry seed per navigation: a closed
`{ entry_target, value }`. The entry-eligible targets are exactly the Table 13-D field
key `network_flow.endpoint_ip`. The value MUST pass that field's `eq` value contract. A
seed with an unknown target or an invalid value is discarded, and the workspace loads as
an unseeded fresh load with one non-blocking notice.

A valid seed resets the working query to its defaults and applies exactly one filter,
`{ field_key: network_flow.endpoint_ip, op: eq, value }`, shown in the Filter selector
as an ordinary removable filter.

The seeded result MUST cover every active table the caller may read, through
`nf.rows.query` with `table_scope.mode = all_active_tables`, grouped by table. If that
scope exceeds `network_flow.max_selected_tables_per_query`, the result MUST state the
table scope it covers and offer the remaining tables. An empty result for one table MUST
NOT be presented as absence of flows for the value.

With no active table, NF-REQ-050 applies and the seed is discarded; no scoped query is
issued.

A seeded entry adds no route, request or response member, error code or Table 7-B
token. It MUST NOT start a graph query, an indicator link or a row selection. The
workspace MUST NOT receive or infer a Core record identifier, a surface or an inspector
key. The seed is session memory under the NF-REQ-054e posture.

Table edits the owner would make: one Table 7-A region for seeded cross-table results,
or an extension of the Flow table grid row; and one Table 7-C event row, "Seeded entry:
as fresh workspace load". Starting the graph automatically is rejected because
`nf.graphs.query` is audited and a seeded arrival would emit an audit event without user
intent.

#### K.3 Version and adoption consequences

| Subject | Fact | Owner's call |
| --- | --- | --- |
| Network Flow version | Table 1-A has no row for additive UI-only behavior. It is not a patch, because a patch may not alter caller-visible UI semantic state. A contract major would change discovery, the single supported client major, the descriptor, the binding digest and the backup proof. | Classification, and whether Table 1-A gains a row for additive UI-only entry behavior. |
| Entry-target declaration | The generator needs a typed declaration of entry-eligible targets. | Whether it is a member of an existing file under `contracts/network-flow/` or a new file. |
| Closed incident | Network Flow admission checks role and open lifecycle through Core incident admission. | Confirm that reads are refused in a closed incident, which fixes the row's `closed_incident` value. |
| Extensions | Extensions and Network Flow pin each other's document version. | An editorial pin patch if Network Flow revises without a major. |
| Binding digest and backup proof | Unchanged by Units J and K on a non-major action: no contribution, schema identifier or state changes. | None. |

Recommended answers, 2026-12-03. The maintainer accepted all three with the
instruction "Adopt K" on the same day.

| Subject | Recommendation | Basis |
| --- | --- | --- |
| Network Flow version | Add one Table 1-A row: new workspace entry behavior that adds no route, request or response member, error code, closed wire token, persisted resource or state, and changes no existing default, increments the minor version. Adopt the entry seed as `10.1.0`; contract major 10 and state 7 stay. | A patch may not alter caller-visible UI semantic state. A major is for a route, member, code, token or changed default, and the seed adds none: it becomes an ordinary filter in the existing `nf.rows.query` body. Core 01 REQ-01-711 says an entry is not a capability. No typed contract or code carries the document version; the pins are the front matter, NF-REQ-181, the Extensions NLSpec and the Core 00 profile table. |
| Entry-target declaration | A new standalone file, `contracts/network-flow/workspace-entry-targets.v1.json`, with its own schema. It is not listed in the contract index and is not a fact of the Extensions owner fragment. | Every existing file has a closed, versioned schema and exact path pins; the contract index holds an exact key set. `schemas.v5.json` is the wire bundle, and the target never goes on the wire. `presentation.v3.json` holds columns, and `network_flow.endpoint_ip` is a pseudo-field with no column. A fragment fact would change the fragment digest, which REQ-01-711 forbids. |
| Closed incident | `unavailable`. No owner decision is needed. | Table 21-C level 2 requires open lifecycle for every operation. Every admission check in `internal/modules/networkflow` asks for an open incident, and the admission integration test expects `409 incident_closed` from every route. Admitting reads in a closed incident would be a lifecycle change, which Table 1-A makes a major. |

#### K.4 Acceptance criteria, proposed

- **AC-643.** An IPv4 and an IPv6 Indicator each show one `Open in Network Analysis`
  command. A domain Indicator, a Host and a Timeline row show none. With the profile
  unclaimed, the major unsupported, or the workspace not renderable, nothing renders.
- **AC-644.** Rendering issues zero Network Flow requests. After activation the
  Indicator value appears in no URL, history state, web storage or telemetry, and only
  in POST bodies.
- **AC-645.** On arrival there is exactly one endpoint filter equal to the normalised
  value. Matching rows from every active fixture table are listed and no others.
  Removing the filter gives the unseeded view.
- **AC-646.** A value present only in the second table is shown. With no tables, the
  import empty state appears. A malformed seed injected by the harness produces an
  unseeded load and no request that carries it.
- **AC-647.** Return restores the surface, record, query and scroll position. A failed
  activation pushes no origin.

Later contract and code areas: the registry files of Unit J,
`apps/web/src/workbook/features/indicators/`, `apps/web/src/networkFlow/`, and the
Network Flow typed declaration the owner chooses.

### 5.9 Unit L: external enrichment statement

Adopted 2026-12-03. The text below is the draft as proposed; the Core documents hold
the adopted text.

**REQ-04-173 — proposed egress amendment**

Proposed and not adopted. Placement: Core 04 §2, after REQ-04-127.

In every profile, the Record destination, Commands, and every record-context
destination MUST NOT:

- issue a request outside the application origin that carries an incident-derived
  value;
- render, construct or open a link, form, image, frame or prefetch whose third-party URL
  contains an incident-derived value;
- dereference a URL held in incident or reference-pack content;
- store a third-party credential in incident data, a workbook row, a saved view, account
  preferences, browser storage or a portable artifact.

Copying a displayed value on explicit user action is not egress.

External enrichment MAY be offered only by a claimed profile whose `egress_mode` is
`owner_declared` and whose owner contract satisfies Extensions Table 24-A for that flow.
It MUST be server-mediated, MUST start only on an explicit per-request action that shows
the destination and the exact value before transmission, MUST be asynchronous and
cancellable, MUST be audited, and MUST return results as a profile-owned overlay that
changes no Core field. No current registry row may name such a flow, and an
egress-bearing entry class needs its own Core 01 amendment.

**Replaces adopted text**: the second paragraph of REQ-04-127.

| Adopted | On adoption |
| --- | --- |
| "The base-profile inspector MUST NOT perform external enrichment and MUST NOT send incident-authored content, evidence bytes, filenames, indicators, hostnames, identities, investigative queries, or other incident-derived values to third-party services. Future external enrichment requires an explicit extension-profile trust boundary, user-visible disclosure, route authorization rule, and audit behavior." | "External egress from the inspector is governed by REQ-04-173." |

- **AC-648, proposed.** Record and Commands produce no third-party request and no
  anchor whose third-party URL contains a fixture value.

### 5.10 Unit M: Appendices, Design and backlog

Adopted 2026-12-03 without the Create related grouping. The text below is the draft
as proposed; the Appendices hold the adopted text.

Unit M follows whichever units are adopted. It creates no requirement.

#### M.1 Content by document

| Document | Content |
| --- | --- |
| Appendix A | Rationale with research citations: a region instead of more pivots; links-only scope; no write-back; why Core names an entry and the destination owns its meaning; why seed fields are a closed list; why custody, normalization and enrichment stay out. |
| Appendix D | One inspector illustration each for Identities, Indicators, Assessments, Task Requests, Decisions, Parties, Communications Log, Lesson, Findings, Investigative Queries and Forensic Keywords. The merge diagram updated for the candidate read. One Indicator to Network Analysis illustration. |
| Appendix E | A unit table for D to M. The prerequisites of M.2 in place of the "Future-only entries" list. The sentence on merge candidates removed with Unit F. The tracker reference corrected (M.3). |
| Appendix F | Traceability rows for every adopted identifier. |
| Appendix H §3C | Practice rows: "what cites this record"; "request evidence from a host or task"; "escalate a task to a decision"; "copy the defanged value for out-of-band lookups". |
| `docs/design.md` §12.7A | The region's disclosure, headings, scope sentence, stale and Refresh states; Create related split under two fixed sub-headings, Investigation and Coordination, when a surface carries more than six create commands; the Network Analysis arrival state. |
| Core 01 Table 7.4-B | Intent cells aligned with the adopted keys. The Findings cell names "evidence refs", a field REQ-01-507 does not declare. |

#### M.2 Prerequisites for what stays closed

| Item | Needs first |
| --- | --- |
| Reference-pack lookup | A public read projection of exactly `LookupPackEntries` and `GetPackEntry`: incident-scoped, minimum `viewer`, pack set resolved server-side and echoed in provenance. It cannot sit under `/api/v1/reference-packs`, which requires `deployment_admin`. It is a new route family, so that profile's descriptor and binding digests change. Then a Core control key and row. It is an Open in entry and never a Record region or a Details typeahead. |
| MITRE or data-source mapping | The lookup above. A Core 01 hidden action field on Timeline, for example `timeline.attack_refs`: a bounded collection of inert `{framework_key, object_id}` tokens with conflict class, history, rollback, portability and reporting rules. `timeline.mitre_stage_text` is never rewritten. |
| Report citation | A builder placement. A Composition-owned resolve read: given a composition and a `record_id`, the resolved section and block anchors, or "unresolved", without disclosure. A row seeded with `selected_record_id`. No flag, count or badge on the record. |
| Flow-binding read-back | A Network Flow binding read by target Indicator (a contract major). A workspace region that lists bindings and their source rows. A second row seeded with `selected_record_id`. |
| Graph over workbook records | A named consumer owner that defines the source adapter over typed links, authorization, bounded traversal, a route family and a placement. A vertex opens through the existing record-location binding. |
| `stub -> canonical` | Core 02 states what `canonical` asserts, who may set it, how it reverses, and one behavior that reads it. Core 01 names the write and the key. |
| Bulk sibling resolution | A sibling-discovery read that defines "sibling". Explicit mention identifiers with versions and no predicate. A cap. One change set with per-item conflicts. `reviewer`. Rollback by change set. |
| Custody events | An owner decision on the custody system of record. A paged event read and an append route. A writer other than blob attach; otherwise a region repeats History. |
| Source-side write-back | Unit E implemented. A ruling on double links. A commit label that states the write. Only `lesson.follow_up_task_ids` and `comm_log.action_task_ids` are candidates. |
| Complete Referenced by | The unmirrored direct references mirrored as links: a storage change with backfill. |
| Assessments sorted by subject label | A materialised subject label that refreshes on rename and merge. |
| Reference fields on queries and keywords | Field declarations on Investigative Queries and Forensic Keywords, and keyword creation from a finding. |
| Verification debt | AC-623 is partly covered. AC-628 was not re-run and must be re-run after Unit F. |

#### M.3 Appendix E tracker reference

**Replaces adopted text** in Appendix E §E.1.5:

| Adopted | On adoption |
| --- | --- |
| "The work tracker, with the key ledger, decisions, phases, and follow-ons, is `docs/handoffs/inspector-workflow-entry-refactor-tracker.md`." | "The work tracker for Units A to C, with the key ledger, decisions, phases, and follow-ons, is archived in `docs/archive/archive-3.tar`. The tracker for Units D to M is `docs/handoffs/inspector-workflow-connections-refactor-tracker.md`." |

The cited file is no longer in the tree, so this correction is independent of every unit.

## 6. Checks that hold across units

| Concern | Rule that holds it |
| --- | --- |
| Hot path | No unit adds a request to capture, selection or opening Record. The region reads only when expanded; an entry reads only on activation; eligibility uses facts the client already holds. |
| Seed injection | A seed is only a value operand. The destination fixes field and operator and validates with its own contract. |
| Cross-incident or stale seed | A seed is bound to its incident, read once and discarded on change. Indicator seed fields are immutable. |
| Capability probing | Entries and regions are omitted, never disabled. Their presence is a subset of what the shell already shows the caller. |
| Value leakage | Seeds are memory-only and travel in POST bodies. No third-party URL may contain an incident value. |
| Disclosure through references | An unreadable addressed record or counterpart is indistinguishable from a nonexistent one. No counts or totals. |
| Forward compatibility | Closed vocabularies. An unknown kind is omitted. `v2` replaces `v1` with no alias. A request that omits a new input keeps its hash. |
| Extensibility | A future profile needs a destination, an adopted entry target and one Core row. It needs no contribution kind, digest change, discovery change or knowledge of inspector keys. |
| Coupling | Core stores `entry_target` opaquely. Network Flow never receives a record identifier, surface or key. The reference read is Links-owned and has no per-surface code. |

## 7. Approval points

Each row replaces adopted text and needs its own explicit approval. Additions to closed
vocabulary tables follow the no-alias precedent of Core 01 §7.4.1A. The rows for Units
D to M were approved and applied on 2026-12-03.

| Unit | Adopted text that changes |
| --- | --- |
| D, applied | REQ-03-319 family table, Inspect row; rows added to the `route_binding.kind` and `route_binding.owner` vocabularies, Table 7.4.1A-K and Table 7.4.1A-M; one row in the REQ-01-032A inventory |
| E, applied | REQ-01-328 `create_inputs` and its two restatements in Core 01; Table 7.4.1A-K `create_related.evidence` row; Table 7.4.1A-S `create_related.evidence` row; one REQ-03-323 bullet; Table 7.4.1A-M rows |
| F, applied | REQ-03-322 `entity.merge` Candidate list cell |
| G, applied | Two Table 7.4.1A-S rows; REQ-01-674 matrix and count; REQ-03-256 first sentence; REQ-03-258 count; REQ-03-323 bullets; Table 7.4.1A-V and Table 7.4.1A-M rows |
| H, applied | The optional-surface sentence of Core 01 §7.4.1A; Table 7.4.1A-K, S and M rows |
| I, applied | None beyond the REQ-03-323 trailer. Both requirements are additions. |
| J, applied | REQ-01-711 member table and "outside this shape" sentence; REQ-03-321 steps 1 and 3; REQ-04-171; REQ-00-079 owner row; the `docs/domain.md` glossary token |
| K, applied | REQ-01-711 row count, vocabularies and "No other entry" sentence; REQ-03-321 step 5; the Core 00 §4.2 Network Flow row; Network Flow NF-REQ-054b to 054d, NF-REQ-181 and Tables 1-A, 1-B, 4-A, 7-A, 7-C and 23-A; Extensions EXT-REQ-170 |
| L, applied | REQ-04-127 second paragraph; the `Verifies` lines of AC-453 and AC-460 |
| M, applied | Appendix E §E.1.5 future-only list and tracker reference |

## 8. Facts checked and open points

Checked on 2026-12-03 against the tree:

- The identifiers REQ-00-080, REQ-01-712, REQ-01-713, REQ-02-273, REQ-02-274, REQ-03-325
  to REQ-03-327, REQ-04-172, REQ-04-173 and AC-630 to AC-648 are unused in `docs/spec`,
  `docs/design.md` and `docs/domain.md`.
- Core 01 requires every schema-declared non-technical field in the full view row
  whether or not it is visible, so `indicator.normalized_value` is always available.
- A merge loser remains a historical row in state `merged` (Core 02 §9), and its active
  links are repointed to the survivor.
- Core 01 REQ-01-676 eligibility equals the merge candidate rule and returns
  `row_version`.
- Core 01 §7.4.2 already maps contextual evidence association to `attached_evidence`
  from the invoking record to the Evidence record.
- An `incident_workspace` contribution has only `kind`, `contribution_id` and
  `workspace_key` (Extensions Table 16-B).
- Server code creates every entity `stub` and nothing sets `canonical`.

Found while adopting Units D, E and F. The maintainer approved the first two
corrections on 2026-12-03, and Core 00 records them as an editorial patch:

- Core 01 §6 said "Every current-profile view other than
  `cartulary.view.evidence.v1` MUST declare `create_inputs=[]`". It now names the four
  coordination views that declare `coordination.source_record_id` under REQ-01-674,
  matching the typed view schemas.
- Core 01 REQ-01-070 said a successful create returns "only" the view identity, change
  set and row. It now names the association members of REQ-01-674 and REQ-01-713 as
  the one exception, matching the typed receipt.
- `docs/domain.md` had glossary rows for the inspector terms of Units A to C and none
  for the record-reference read or the evidence anchor. Both rows were added on
  2026-12-03 (see the editorial patch below).

Found while adopting Units G and H:

- Core 03 REQ-03-256 kept contextual drafts for "every contextual Task Request or
  Decision action", and no requirement stated the draft rule for
  `create_related.finding`. The maintainer approved the extension on 2026-12-03: the
  paragraph now names the Finding action, and Core 00 records it in the ledger row
  "Finding draft rule".
- The Create related grouping of Design §16.6 conflicted with the declared-order
  rule of Design §12.7 and §12.7A, as stated in section 1. It was redrawn and adopted
  on 2026-12-03 (section 8A).

Found while adopting Units I and L, and corrected on 2026-12-03 by the editorial patch
below:

- Core 03 REQ-03-246 still says a `stub -> canonical` transition "MAY be exposed
  through the inspector or another explicit flow". REQ-03-323 closes it for the
  current profile and Core 02 REQ-02-274 requires an amendment first, so the three
  agree, but the permission reads as wider than it is.
- Core 02 REQ-02-035 still words `stub` as required "if identifiers are incomplete or
  unverified". REQ-02-274 covers every case.
- Core 04 REQ-04-127 lists only AC-453 in its trailer, while AC-459 and AC-460 also
  name it in their `Verifies` lines. The asymmetry predates these units. AC-460
  tests the egress rule, so its line and the REQ-04-173 trailer now name each other.

Found while adopting Unit J, reported and not changed:

- Step 5 of Core 03 REQ-03-321 said the owner shows its empty state "for that
  record". Unit K changed it to "for that seed".
- The typed registry (`contracts/view-inspector/index.json` and its schema) holds the
  Import entry without an `eligibility` member. It lags the adopted shape until the
  projection is regenerated from authored inputs.
- Appendix E listed a Network Flow entry among the future-only entries with a
  contribution change as its prerequisite. Unit J showed no contribution change is
  needed, and the entry was removed with Unit K.

Found while adopting Unit K, reported and not changed:

- Three typed files lag the adopted text until the downstream projection work:
  `contracts/network-flow/workspace-entry-targets.v1.json` does not exist yet, so by
  the REQ-01-711 generation rule the second registry row cannot be generated before
  it does; `contracts/network-flow/presentation.v3.json` has no
  `network_flow.seeded_rows.v1` grid schema; and the typed record-context registry
  has neither the `eligibility` member nor the second row.
- The web client does not call `nf.rows.query` today. The seeded result is its first
  use there.
- Design §16.6 then held only the Create related grouping, which conflicted with
  the declared-order rule until the redraw of section 8A.
- Core 04 AC-627 names Core 03 REQ-03-318 in its `Verifies` line, and that
  requirement's trailer did not list AC-627. The asymmetry dated from Units A to C
  and was corrected by the editorial patch below.

Found while adopting Unit M, reported and not changed:

- Appendix E §E.1.5 now names this file as the tracker for Units D to M. The file is
  untracked in git until it is committed with the specification changes.
- Appendix F §F.7 still introduces its rows as "closure Units D to L". Unit M adds no
  identifier, so the sentence is accurate.

Editorial patch, 2026-12-03. The maintainer approved five corrections with "Yes, fix
them", and Core 00 records them in the ledger row "Editorial patch" of that date:

| Line | Correction |
| --- | --- |
| Core 03 REQ-03-246 | The sentence that a `stub -> canonical` transition "MAY be exposed" now says the current profile defines no normalization transition (Core 02 REQ-02-274), and that a transition a later amendment defines is an explicit flow, never an ordinary cell edit. |
| Core 02 REQ-02-035 | The §6.3 row says a created record starts in `stub` "whether or not its identifiers are complete (REQ-02-274)". |
| Core 04 REQ-04-127 | The trailer lists AC-453, AC-459 and AC-460. |
| Core 03 REQ-03-318 | The trailer lists AC-627. |
| `docs/domain.md` | §11 and §11.1 gain "Record-reference read" (Links and Tags) and "Evidence anchor" (Evidence). |
| Core 00 §8.2 stub entity | Approved separately with "Yes, align them": a record with its own stable identity whose normalization state is `stub`; every host and identity record is created in that state, whether or not its identifiers are complete. It said "incomplete or unverified canonical detail". |
| Core 00 §8.2 canonical entity | Approved with "Yes, align it": a record whose normalization state is `canonical`, a state that is reserved and that nothing sets; and, because no rule may distinguish it from `stub`, a requirement that names canonical entities applies to records in either state. It said "normalized to the point required by the implementation's entity workflow". |
| `docs/domain.md` §11.1 | Approved with "Yes, add them": twenty context-map rows for §11 terms that had none, inserted in glossary order. All 98 terms now map once. Incident lifecycle maps to Incident Workspace; Evidence quarantine to Evidence; Auxiliary dock, Session working set, Return trail and Commands to Workbook Interaction; Record locator and Window-start cursor to Projections and Search; Target kind and Canonical revision snapshot to Revisions; the four Network Flow graph terms to Network Flow Analysis; the four composition terms to Reporting and Snapshots. Collaboration stream quarantine and Collaboration requeue map to Workbook Interaction, because §5 rules out a Collaboration bounded context and names Workbook Interaction as the language home. |
| `docs/domain.md` Stub entity row | Approved with the same instruction as the stub entry: defined by the `stub` state, with "a statement that the record's identifiers are incomplete" added to the Not-this cell. It said "created with incomplete information". |

One consequential edit went with the first row: the first item of Core 03 REQ-03-323
said "the `stub -> canonical` transition that REQ-03-246 permits". It now says the
transition has no key and no route and that REQ-02-274 requires an amendment first.

Found while making the patch, reported and not changed:

- The governing documents use "canonical entity" in two senses. Core 01 REQ-01-676
  uses it for the state ("stub or canonical entities"). Core 02 §1, Core 03
  REQ-03-025, REQ-03-062 and REQ-03-318, and `docs/domain.md` §10.1 use it for host
  and identity records as opposed to mentions or raw text. The Core 00 entry now
  covers both readings, which is why it carries its last sentence; the uses
  themselves are unchanged.
- `docs/domain.md` §11.1 names the context of Committed source as "Imports and
  tabular ingest", while §10 spells it "Imports and Tabular Ingest". The casing
  difference predated this work. Corrected on 2026-12-03 under decision D-6 of
  `docs/handoffs/inspector-workflow-implementation-tracker.md`.
- Appendix F had no requirement row for REQ-04-127 or REQ-03-318, so the two trailer
  corrections had no matrix row to update. Section F.7 gained both rows on
  2026-12-03 under the same decision. They were two of 174 missing requirement
  rows. The remaining 173 requirement rows and 101 criterion rows were added
  on 2026-12-03 under decision D-8 of the implementation tracker. Rows that
  existed before were refreshed from their Core sources the same day under
  decision D-9, which also added 25 requirement rows the fill had missed and
  regenerated §F.6 from the Core 04 §9.0 claim manifests. Those manifests
  listed none of AC-619 to AC-648. Under decision D-10 of that tracker the
  Base manifest gained 21 of them and the Import manifest gained AC-625,
  AC-626 and AC-629, the same day. AC-627 and AC-643 to AC-647 stay unlisted,
  because Core 04 has no Network Flow manifest (gap G-S6).
- AC-626 did not name REQ-03-324, although that requirement's trailer names
  AC-626 and the criterion tests two of its statements. The `Verifies` line
  was corrected on 2026-12-03, as feedback SF-8 of the implementation tracker.
- Appendix D and Appendix G keep the source sentence "Multi-row state changes
  (`stub -> canonical`) can be applied to selection". Both are source extracts,
  and the same decision leaves them as source.

Open, for the named owner:

- Whether the Evidence section on Hosts, Identities and Task Requests should list
  attached evidence. Today it will not; the evidence appears in Referenced by and
  through the evidence pivot. A later `evidence.read` variant could list it.
- Whether to mirror the direct references as links so Referenced by is complete (M.2).

## 8A. Create related sub-group, redrawn and adopted 2026-12-03

Adopted on 2026-12-03 by the maintainer's instruction "Adopt it", after the redraw the
maintainer asked for with "Yes, draft it". The text is in `docs/design.md` §12.7A,
version 0.7.4, and Core 00 records it in §1 and in the ledger row "Inspector connection
closure, Create related sub-group".

| Document | Adopted |
| --- | --- |
| `docs/design.md` | Version 0.7.4. §12.7A: two `Design contract.` paragraphs after the Workflow groups paragraph, one `Rationale.` paragraph, a validation sentence in the closing rationale, and REQ-01-674 in the owner list. §16.6 keeps its number and holds a closing note |
| Core 00 | §1 record paragraph; the ledger row; the later-records cell of the Unit M row |
| Appendix E | The Unit M row of the §E.1.5 unit table says the grouping was redrawn and adopted |

Two details differ from the draft: the "Effect in the current profile" and "Earlier
candidate" paragraphs were merged into one `Rationale.` paragraph, and REQ-01-674 joined
the §12.7A owner list because the first contract paragraph cites it.

Facts the redraw rests on, checked against Core 01 on 2026-12-03:

- Core 01 §7.4.1A says emitted feature groups follow the order of the key table and no
  surface declares its own order. The create keys appear there as note, task request,
  decision, evidence, communication, handoff, status review, lesson, assessment,
  finding.
- In that order the rows fall into three runs. Only the middle run has a name in its
  owner: Core 01 REQ-01-674 calls those four "the four coordination targets".
- Only Timeline holds more than six create rows: nine, or eight when Findings is not
  implemented. Hosts, Identities and Task Requests hold five; every other surface
  holds four or fewer.

| Choice | Decision | Reason |
| --- | --- | --- |
| Sub-headings | One, `Coordination`, over the four coordination rows at their declared position | It is the only run the owner names. No row moves. |
| Other rows | Stay at the group level before and after the sub-group | Naming them needs vocabulary the documents lack: `Follow up` is a Commands family and `Work` is a destination. |
| Threshold | More than six rows in the group, as in the first candidate | Below it a sub-heading costs more than it saves: Decisions would show one sub-heading over two of three rows. |
| Membership | By create target, not by a key list in the client | The four target view schemas are the ones that declare `coordination.source_record_id`. |
| Trailing row | Announced outside the sub-group | On Timeline `New finding` follows the coordination rows and is not one. |
| Core change | None | Presentation inside one group; the four Workflow groups of Core 03 REQ-03-319 are unchanged. |

Rejected: three named sub-headings (two invented names, and a heading over the single
finding row on Timeline); amending the key-table order (changes every emitted
configuration for a presentation gain on one surface); a disclosure that hides the
coordination rows (adds a click to four commands).

Downstream, the inspector needs the sub-heading, the nested named group and a test
that the row after the sub-group is announced outside it. No typed contract changes:
membership follows from the create target.

## 9. Research support

- Navigation detours are the main cost in spreadsheet work. Prefer peeks to jumps
  (R05 L65–71; R04 L209) and on-demand detail to always-on overlays (R04 L235; R05 L221).
- A side inspector, not a routine modal, for deep structure (R04 L207). The inspector is
  the place for linked decisions, escalation and handoff context (R02 L276).
- Practitioner sources expect pivots from every major entity (R06 L494–500) and links
  between tasks, decisions and findings (R06 L183, L279–299; R07 L186, L252, L416).
- Enrichment must be optional, asynchronous and non-destructive (R06 L494; R07 L339).
  Comparable tools leak indicators through quick links and stored keys, and freeze on
  synchronous lookups (R03 L917–930, L1022, L1036; R01 L639, L1243).
- The workbook holds custody state and references, not the custody system (R06 L84,
  L129; R07 L68). Row-level report flags drift from the report (R01 L1116; R03 L768).
- The reports are silent on backlinks as a concept, bulk name resolution, graph-to-row
  return and a "cite in report" action. Those decisions rest on the Core rules.
