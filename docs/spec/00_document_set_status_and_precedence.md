# Cartulary Normative Core 00: Document Set Status, Precedence, and Conformance

## 1. Status

The current Network Flow major-10/state-7 declarations and coordinated owner
amendments are adopted under the complete incident portability instruction recorded below.
Earlier adoption records, including major 8 in §1.3, remain historical evidence.
Implementation evidence remains separate from adoption and
specification-to-projection fidelity.

This document set is the authoritative normative core for the current Cartulary
profile.

Core 00 through Core 04 are the implementation-conformance corpus for the
current profile. Core 05 is a separate normative companion for claim
publication and benchmark reproducibility only. It governs claim-bearing
publication requirements for timed or fixture-sensitive criteria and is not
part of Base Profile or extension-profile implementation conformance.
Appendices remain non-normative.

`docs/design.md` is the sole normative design-direction owner for the current
profile. The UI/UX design guide is non-normative design support: it may restate
owner decisions and explain their rationale or implementation consequences,
but it does not own product behavior, defaults, interfaces, acceptance claims,
or release evidence. Runtime code, generators, test routing, conformance
checks, and release evidence MUST NOT consume either guide text or other
Markdown as a behavioral input; executable design values are projected through
the machine contracts identified by `docs/design.md`.

Versioned schemas, enums, limits, mappings, algorithms, fixtures, generated
artifacts, implementation, tests, and retained evidence are downstream of the
applicable normative owner. A difference between an adopted specification and
a derived machine artifact is a defect in that projection or implementation;
executable tools do not resolve the defect by parsing the specification text.

It is derived from the exploratory design artifact preserved in Appendix G. For the current profile, the base profile and the currently defined extension-profile boundaries are closed here. The normative core is authoritative for current-profile requirements, closed design decisions, and current conformance claims. Roadmap items, rationale, illustrative UI mockups, explanatory diagrams, source extracts, and historical source-question material are non-normative unless restated in the normative core as explicit requirements.

This revision records behavior-affecting closure for deployment administration entry, imported-incident initial access, Reference Pack list search and filters, prohibited aggregate administration concepts, the Timeline operational-field refactor, view-schema-owned workbook inspector configuration, exhaustive inspector feature-group workflow routing, single-click committed-cell editing with bounded fill-down behavior, the deployment-local Collaboration stream-quarantine requeue contract, Recovery's complete authored public-base-table catalog, and typed-only Object Store initialization failure classification. With those contracts adopted in Core 00 through Core 04, current-profile behavior, profile boundaries, and implementation-conformance scope are closed again here.

Contract-owner coverage for repeated families is complete in Core 00 §5.1. Appendix E is roadmap, historical source-question material, and future-only editorial backlog; it is not a live source of unresolved current-profile contract decisions. Any later typo, formatting, link, or similar non-substantive correction is corpus maintenance only and does not reopen current-profile design status, conformance scope, or profile boundaries.

The application cryptographic cutover in Core 04 §1.3 is a subsequent
behavior-affecting source amendment coordinated with Core 01, Reference Pack,
OpenTelemetry and Testing Harness owners. It defines fresh-state compatibility,
credential/sealed formats, certificate authentication, transport and execution
qualification; its implementation and qualification must be established before
claiming the revised behavior. It does not alter Reference Pack signed bytes or
method identity, adopt a draft subsystem owner, qualify an operating environment,
or approve deployment. Source amendment, implementation completion, package
qualification and production adoption retain separate recorded dispositions.
The current implementation/release target for this cutover is an Ubuntu x86_64
Linux host with a Linux Docker engine; Windows is not a target. This target
decision does not grant formal CMVP applicability to that stack. The
engineering reference profile and its evidence are owned by Core 04 §1.3 and
Testing Harness §§13.7–14, independently of formal deployment claims.

Current-profile workbook-surface identity and registry closure, including pack-dependent surface constraints, are owned by Core 01 §7.4 and Core 03 §2. Appendices may describe future candidates but do not define current-profile workbook surfaces.

**REQ-00-051**
Non-normative supporting-guidance artifacts MAY describe recommended operator practice for tracker hygiene, companion findings-document discipline, handoff quality, status-review cadence, workload redistribution, debrief discipline, challenge/escalation practice, and inspector-supported row-context cleanup. Such guidance MUST NOT define implementation-conformance requirements, required row-creation cadence, required per-edit ritual, mandatory row-level approval, required inspector workflow cadence, required authorization behavior, or required runtime workflow unless the behavior is restated normatively in Core 00 through Core 04.
Profiles: base
Verified by: profile gate

**REQ-00-062**
Projection behavior is governed by Core 00 through Core 04 and by adopted ADR, SPEC, or NLSpec artifacts only when those artifacts are explicitly adopted for their named scope. A projections-specific subsystem NLSpec is authoritative only when it is explicitly marked `Adopted` and listed as adopted by the project document taxonomy. `docs/graph_projection_nlspec.md` is `status: adopted/current` and authoritative for the graph-projection subsystem only. Draft, research, exploratory, or evidence documents, including research reports R01 through R09, are informative unless promoted through the adopted-document process.

When a projections-specific NLSpec is adopted or substantively revised, projection-related Core sections, implementation trackers, provider descriptors, rebuild behavior, query behavior, and boundary guard tests MUST be re-audited before accepting new projection changes. Graph Projection NLSpec 2.2.0 has completed that owner-level re-audit against Core 01's workbook projection provider and restore adapter contracts, Core 04's generation, serving-lease, journal, and reinitialization rules, the Graph implementation tracker, Network Flow producer, Reporting consumer, Recovery contribution, and positive boundary guards. GP4 machine projections and behavioral evidence remain downstream work and cannot be inferred from this owner adoption.

Graph Projection NLSpec 2.2.0 owns the distinct catalog-resolved Graph restore participant and pure deterministic graph derivation. Network Flow owns saved graph declarations and public routes; Reporting owns exact-result release consumption. Graph Projection does not redefine workbook-grid projection tables, `view_row_v1`, workbook query routes, Core saved views, import owner facades, the workbook `RestoreProjectionRebuilder`, workbook provider descriptors, public HTTP routes, WebSocket messages, or deployment-configuration keys. The phrase "workbook restore rebuild" names the Core 01 provider path; the phrase "Graph restore participant" names only current `graphprojection.restore_rebuild.v5`. Earlier Graph rebuild bindings are unsupported and rejected before mutation. Neither path is an alias for the other.
Profiles: base
Verified by: AC-469


The maintainer's 2026-11-09 instruction to implement the Links remediation plan
adopts the Core 02 REQ-02-066 clarification separating retained-link merge
validation from ordinary command admission and preserving independent relationship
attribution. It also confirms REQ-RPT-026d includes recognized Host/Identity Party
assignment links. These changes introduce no history-format, bundle-version,
public-route, or migration compatibility layer. Implementation and validation
completion are separate from this adoption.

The maintainer's 2026-12-02 instruction "Adopt all three" adopts the inspector
connection amendments as three units. Unit A replaces the inspector
feature-group registry with one complete binding per key (Core 01 REQ-01-617,
REQ-01-710 and §7.4.1A; Core 03 REQ-03-320 and REQ-03-323). Unit B adds the
related-record predicate, the `record_location` binding, executable pivots,
and related-record opening (Core 01 REQ-01-615, REQ-01-615a and REQ-01-709;
Core 03 REQ-03-319 and REQ-03-322; Core 04 REQ-04-127a). Unit C adds the
Core-owned record-context entry registry with its one Import entry (Core 01
REQ-01-711; Core 02 REQ-02-272; Core 03 REQ-03-321; Core 04 REQ-04-171). Core
04 AC-619 through AC-628 are the acceptance criteria. Removed feature keys get
no alias, no `view_schema_id` changes, and no Extensions or Network Flow
contract changes. This is a pre-production cutover with no compatibility
reader. Typed projections, implementation, and validation are downstream work
and are separate from this adoption.

The maintainer's 2026-12-03 approval of the closing remediation plan corrects
those amendments in five places. Core 03 REQ-03-321 step 3 no longer reserves
an availability generation at activation; REQ-03-303 already reserves it
before the destination's first request. Core 01 REQ-01-615a states one rule
for every related-record reference: a collection item or the cell of a single
record-reference field supplies its own identifier and `view_schema_id`, and
such a cell also carries `display_text`. The `assessment.subject_ref` clause is
removed, and that field leaves the Assessments sort fields. Core 04 REQ-04-127a
and AC-622 follow that rule. Core 04 AC-627 names two predicates measured with
Record open. Design 0.7.1 §12.7 adds the command and commit naming contract.
The same approval corrects the party-assignment citations of Reporting
Table 5-B and removes a superseded Reference Pack restatement from Core 03;
both are corpus maintenance and change no document version.

The maintainer's 2026-12-03 instruction "F, D and E" adopts three of the ten
inspector connection closure units, lettered D to M. Unit D adds the
Links-owned record-reference read and the `relationships.referenced_by` key on
every surface (REQ-00-080; Core 01 REQ-01-712, the REQ-01-032A inventory row
and §7.4.1A; Core 02 REQ-02-273; Core 03 REQ-03-319 and REQ-03-325; Core 04
REQ-04-172). Unit E makes contextual Evidence creation one transaction through
the create-only input `evidence.anchor_record_id`, offered from Timeline,
Hosts, Identities, and Task Requests (Core 01 REQ-01-328, REQ-01-713 and
§7.4.1A; Core 03 REQ-03-323 and REQ-03-326). Unit F draws merge candidates
from Core 01 REQ-01-676, independent of the working query (Core 03
REQ-03-322). Core 04 AC-630 through AC-635 are the acceptance criteria, and
Design 0.7.2 §12.7A carries the presentation companion. The record-reference
read adds one operation to the closed Workbook inventory. No key gets an
alias, no `view_schema_id` changes, and no Extensions or Network Flow contract
changes. Units G through M remain proposed and unadopted. Typed projections,
implementation, and validation are downstream work and are separate from this
adoption.

The maintainer's 2026-12-03 instruction "Adopt G and H" adopts two more
closure units. Unit G seeds the specific field through two binding variants,
offers a decision from a Task Request and related task requests from a
Decision, widens the coordination source and target matrix from 12 to 15
pairs, and makes Core 03 REQ-03-256 defer to the Core 01 registry (Core 01
REQ-01-674 and §7.4.1A; Core 03 REQ-03-256, REQ-03-258 and REQ-03-323). Unit H
adds `create_related.finding`, which is omitted while the optional Findings
surface is not implemented (Core 01 §7.4.1A). Core 04 AC-636 through AC-638
are the acceptance criteria. No command writes a created record's identifier
into the selected record, no key gets an alias, no `view_schema_id` changes,
and no Extensions or Network Flow contract changes. The Design version is
unchanged. Units I through M remain proposed and unadopted. Typed projections,
implementation, and validation are downstream work and are separate from this
adoption.

The maintainer's 2026-12-03 instruction "Adopt I and L" adopts two more
closure units. Unit I states two base closures in Core. Every Host and
Identity is created in state `stub`, `canonical` is a reserved value, and no
rule distinguishes the two beyond showing, sorting, and filtering the state
field (Core 02 REQ-02-274). The explicit repair of inconsistent Evidence is an
ordinary lifecycle edit or an attachment whose resulting state satisfies the
bridge, and the current profile defines no repair command (Core 03
REQ-03-327). Unit L replaces the second paragraph of Core 04 REQ-04-127 with
Core 04 REQ-04-173, which states what the Record destination, Commands, and
every record-context destination must not send, render, dereference, or
store, and the conditions an extension profile must meet before it may offer
external enrichment. Core 04 AC-639, AC-640, and AC-648 are the acceptance
criteria, and AC-453 and AC-460 also verify REQ-04-173. No key, route, field, or
`view_schema_id` changes, and no Extensions or Network Flow contract changes.
The Design version is unchanged. Units J, K, and M remain proposed and
unadopted. Typed projections, implementation, and validation are downstream
work and are separate from this adoption.

The maintainer's 2026-12-03 instruction "Adopt J" adopts closure Unit J.
`record_context_entry_v2` replaces `record_context_entry_v1` in place, with no
alias. An entry may seed the selected record identifier or one field value,
may be conditional on a closed-token field of the selected row, and may open
an incident control or a claimed profile's extension workspace through an
opaque entry target that the destination owner declares (Core 01
REQ-01-711). A field-value seed is held in memory only and never reaches a
URL, storage, or telemetry (Core 03 REQ-03-321), and a destination uses it
only as a value operand of an input its own contract validates (Core 04
REQ-04-171). The REQ-00-079 owner row names the new shape. Core 04 AC-641 and
AC-642 are the acceptance criteria. The unit adds no registry row: the one
Import entry is restated with `eligibility` `always`, and the seed field keys
and entry targets are empty. No emitted `inspector_config_v1`, Extensions
contribution, owner fragment, or binding digest changes. The Design version
is unchanged. Units K and M remain proposed and unadopted. Typed projections,
implementation, and validation are downstream work and are separate from this
adoption.

The maintainer's 2026-12-03 instruction "Adopt K" adopts closure Unit K, on
three answers the maintainer accepted as the Network Flow owner. The Core
record-context registry gains its second row, `flows_for_ip_indicator`: an
IPv4 or IPv6 Indicator hands its normalized value to the Network Analysis
workspace as an endpoint filter (Core 01 REQ-01-711; Core 03 REQ-03-321; Core
04 REQ-04-171; Core 04 AC-643 through AC-647). Network Flow Activity `10.1.0`
defines what the workspace does with the seed in NF-REQ-054g. Its Table 1-A
gains the change class that makes workspace entry behavior a minor version,
so contract major 10 and state 7 are unchanged. The entry targets are
declared in a standalone typed file that is outside the contract index and
the Extensions owner fragment. The row is unavailable in a closed incident,
because every Network Flow operation requires an open incident. Extensions
`0.14.10` is an editorial patch that names the Network Flow version. Design
`0.7.3` adopts the entry's presentation. No route, request or response member,
error code, closed wire token, persisted resource, Extensions contribution,
owner fragment, descriptor, or binding digest changes, and the workspace
never receives a record identifier. Unit M remains proposed and unadopted.
Typed projections, implementation, and validation are downstream work and are
separate from this adoption.

The maintainer's 2026-12-03 instruction "Adopt M" adopts closure Unit M, the
supporting material, without the Create related grouping. Appendix A gains
the last closure rationale paragraph. Appendix E §E.1.5 replaces its list of
future-only entries with a table of the items that stay closed and what each
needs first, records the verification debt of Units A to C, and names the
archived tracker and its successor. The Create related grouping of Design
§16.6 is not adopted: it conflicts with the declared-order rule of Design
§12.7 and §12.7A and stays a proposed candidate. Unit M creates no
requirement and no acceptance criterion and changes no document version. No
closure unit remains proposed.

The maintainer's 2026-12-03 instruction "Adopt it" adopts the Create related
sub-group, the last candidate of the inspector connection closure, into
Design §12.7A as version `0.7.4`. The candidate was redrawn first, at the
maintainer's request, so that it keeps declared order: when the create
related group holds more than six rows, the four coordination targets of Core
01 REQ-01-674 render under one sub-heading, `Coordination`, at their declared
position, and no row moves. In the current profile only Timeline is affected.
The adoption is presentation only. It changes no Core requirement, acceptance
criterion, registry row, key order, command, or label, and Design §16.6 holds
no further candidate. Typed design projections, implementation, and
validation are downstream work and are separate from this adoption.

The maintainer's 2026-12-03 instruction "Yes, add them" adds acceptance
criteria of the inspector connection records to the Base claim manifest of
Core 04 §9.0.1: AC-619 through AC-623, AC-628, AC-630 through AC-642, and
AC-648. Before this record no claim manifest listed any of AC-619 through
AC-648, so a Base claim selected the inspector requirements and required
none of their criteria to pass. The instruction named all thirty. Ten are not
added by this record: AC-624 through AC-627, AC-629, and AC-643 through
AC-647. Each has a statement that only a deployment with an extension profile
claimed can exercise, and AC-629 verifies only a requirement tagged `import`.
Their placement stays open as decision D-10 of
`docs/handoffs/inspector-workflow-implementation-tracker.md`.
The record changes what a Base claim requires. It changes no requirement, no
criterion text, and no document version. Appendix F §F.6 is regenerated from
the changed list.

The maintainer's 2026-12-03 instruction "Yes, split them" places the ten
criteria the previous record left unlisted. AC-624 joins the Base claim
manifest of Core 04 §9.0.1, because its subject is the absence of a
record-context entry. AC-625, AC-626, and AC-629 join the additional
acceptance criteria of the Import claim manifest of Core 04 §9.0.2, because
each exercises the Import record-context entry or the committed-source
control. AC-627 and AC-643 through AC-647 stay in no manifest: AC-627 needs
every profile claimed, AC-643 through AC-647 need the Network Flow Activity
profile, and Core 04 §9.0 has no manifest for that profile. The record
changes what a Base claim and an Import claim require. It changes no
requirement, no criterion text, and no document version. Appendix F §F.6 is
regenerated from the changed lists.

The maintainer's 2026-12-04 instruction "Adopt both" adopts two
clarifications that the implementation of the inspector connection closure
raised, recorded as feedback SF-3 and SF-4 of
`docs/handoffs/inspector-workflow-implementation-tracker.md`. SF-3 states the
meaning of the `merge_target_unavailable` condition token now that merge
candidates no longer come from the rows a surface has loaded: the token holds
while the merge flow has no choosable second record selected, gates the
flow's submit action, and never disables the command that opens the flow
(Core 01 REQ-01-615). SF-4 gives incoming Note references one owner. A
`related_note` read of the Notes association resource lists the Note's
outgoing references only, and references from another Note appear in the
Referenced by region through the record-reference read (Core 01 REQ-01-675).
The record-reference read's Note exclusion covers only the bindings that the
association resource presents for that Note (Core 01 REQ-01-712). No
requirement or acceptance criterion is added, no trailer changes, and no
route, request member, item shape, registry row, or key changes; the
`related_note` read returns fewer items. The Design version is unchanged,
because Design §12.7A names only the region's headings. Typed projections,
implementation, and validation are downstream work and are separate from this
adoption.

The maintainer's 2026-12-04 answer "Yes, T1 to T7", with "Base and import"
for the Network Flow Activity prerequisite, adopts the seven traceability and
claim units of `docs/handoffs/closure-follow-on-remediation-tracker.md`.
Unit T1 replaces the first paragraph of §5.2 so that each traceability fact
has one statement. A requirement's trailer, or the table row that declares
it, states its profiles and criteria, and any other table row that names it
repeats that statement. Aggregate gates follow from `Profiles:` and appear in
no trailer, and a requirement that only its gate verifies states `Verified
by: profile gate`. Each criterion carries one `Claim:` line, and the
documentation checker `tools/docs/spec-trace.mjs` enforces these rules. The
pairs of every Core 04 and Core 05 `Verifies:` line were merged into the
trailers they name before those lines were deleted. Fourteen pairs that name
subsystem requirements are held for those documents' next amendments. Unit
T2 replaces the range lists of the Core 04 §9.0 and Core 05 §5 manifests with
criterion selectors and rewords the gates and the gate paragraph. It gives
each of the 106 criteria that no list named a claim: 89 Base, 4 Import, 5
Incident Portability and 8 Network Flow Activity. AC-440 is claimed by
Incident Portability only. Core 05 PC-001 through PC-005 move under a new
§5.1, so that the gate PC-006 alone is declared in the manifest section. Unit
T3 adds the Core 04 §9.0.7 Network Flow Activity manifest, with Base and
Import as prerequisites, gate AC-649 and the claim of NF-REQ-179, and names it
in REQ-00-064. Unit T4 rewords AC-627 to hold with every profile the
implementation claims. Unit T5 moves the criteria filed under Core 04 §9.4 to
the sections of their claims: new §9.16 and §9.17, and the ends of §9.2 and
§9.1B. Unit T6 makes Appendix F §F.4 to §F.6 generated and folds §F.7 into
them. Unit T7 completes the trailers of eleven requirements and adds AC-650
through AC-659. Identifiers are unchanged and none is reused. The Base, Import, Enterprise
Authentication and Incident Portability claims now require criteria that their
lists did not name. No document version changes. Rows that exercise AC-649 through AC-659 are
downstream work and are separate from this adoption.

The maintainer's further 2026-12-04 answers adopt two follow-ups of these
units. "Yes" adopts companion C-1 of
`docs/handoffs/closure-follow-on-companion-drafts.md`. Testing Harness
TH-HARNESS-REQ-608 and its §4.3 `lint-markdown` row now run the
documentation checker after Biome; the checker regenerates Appendix F §F.4
to §F.6 and fails on any remaining finding, and the command ID becomes
`cartulary.harness.command.lint_markdown.v3`. The TH-HARNESS-REQ-811 trailer
gains AC-542, one of the fourteen held pairs. "Yes adopt the text" adds the
§5.2 rule that a table row naming several requirements repeats the union of
their statements. Identifiers are unchanged, and no document version
changes.

The maintainer's 2026-12-04 answer "Yes, adopt C3 to C7" adopts companions
C-3 to C-7 of `docs/handoffs/closure-follow-on-companion-drafts.md`, with the
recommended answers to its questions Q-1 to Q-4. Network Flow 11.0.0
(contract major 11, state 7 unchanged) adds the sort token
`network_flow_table_order`, so that seeded groups follow workspace order, and
corrects ten schema identifiers that lagged the contracts. Extensions 0.14.11
names that major and gains five trailer pairs. The §4.2 profile table, Core 01
REQ-01-267A, and Core 04 AC-370, AC-568 and the complete incident portability
amendment follow the major; Core 03 REQ-03-011A selects it by reference and
does not change. A destination at major 11 rejects Network Flow members
exported at major 10 before publication (Q-1). The two Network Flow pairs of
the held fourteen are retired, because the Network Flow document carries no
requirement trailers (Q-2). The Testing Harness gains the Evidence custody
fault fixture route in TH-HARNESS-REQ-450, a new §12.2.10 and
TH-HARNESS-AC-008. Implementation is downstream work and separate from this
adoption.

The maintainer's further 2026-12-04 answer "All four" adopts companions C-7a,
C-7b, C-6a and C-4a of the same file. Testing Harness §12.2.10: the custody
fault also refreshes the record's Evidence grid projection row in the same
transaction, as product writes do (C-7a); no other test persists a state
that violates REQ-02-190 below the product boundaries, and the fixture admits
every such state for the record's current blob (C-7b). Network Flow 11.0.1,
an editorial patch, restates `target_table_schema_id` as the persisted
mapping target `cartulary.network_flow_table.v2` in three table rows, and the
§4.2 profile table, NF-REQ-181 and Extensions EXT-REQ-170 name that version
(C-6a). Extensions EXT-AC-064 no longer names a Network Flow major (C-4a);
Extensions stays at 0.14.11. Contract majors, states, identifiers and wire
behavior are unchanged.

The maintainer's further 2026-12-04 answer "Adopt it" adopts closure
follow-on unit E1, supporting material. Appendix E gains §E.1.6, which
records what the closure follow-on remediation closed and the one
traceability item it leaves: the six Reporting pairs of companion draft C-2,
which reach the Reporting document with its next adopted amendment. Unit E1
creates no requirement and no acceptance criterion and changes no document
version.

The maintainer's 2026-12-06 answer "Yes, all four" adopts the four Reference
Data amendment units of
`docs/handoffs/reference_data-spec-amendment-drafts-tracker.md` as drafted.
Unit U-1 gives Reference Pack integrity one model: a consumer operation
answered from the index opens no retained object, an operation that opens
retained bytes verifies what it opens, and a private scanner checks every
eligible version every 3600 seconds (RP-REQ-019, RP-REQ-092, RP-REQ-202,
RP-REQ-205, RP-REQ-252, new RP-REQ-284 and RP-AC-055). Unit U-2 bounds the
local operator import with `--timeout-seconds`, exit code `4` and a closed
`internal_error` reason registry (RP-REQ-180, RP-REQ-182 and new RP-AC-056;
Core 01 REQ-01-714; Core 04 AC-660). Unit U-3 registers the operation
`reference_pack.integrity_scan` and two last-success-age gauges in the
OpenTelemetry NLSpec and corrects two parity statements there (the Reference
Pack paragraphs of OTEL-REQ-060, the OTEL-REQ-078 table and new
OTEL-AC-026C). Unit U-4 makes a failed maintenance sweep a telemetry
observation and loss of a maintenance loop `published_component_lost`
(RP-REQ-200; Core 04 REQ-04-174 and AC-661). Reference Pack becomes 0.6.0.
Contract major 4, pack contract v3, canonical bytes, identities, request and
result shapes and errors are unchanged. The Core 04 REQ-04-028 matrix is not
part of this adoption and is unchanged. Implementation is downstream work and
separate from this adoption.

A correction of the same day, approved by the maintainer, amends that adoption
in one place. `LookupPackEntries` for a generic dataset profile opens the
retained descriptor that RP-REQ-277 requires, verifies it as
`GetPackDescriptor` does, and is a detection source for it (RP-REQ-202 and
RP-AC-055). Unit U-1 as drafted listed that operation among those that open no
retained object, which a generic pack cannot satisfy: the derived index does
not hold the descriptor. Every other statement of the adoption stands, and
Reference Pack stays 0.6.0.

The maintainer's 2026-12-06 answer "Adopt U-5 and U-6" adopts two further
units of the same drafts file as drafted. Unit U-5 gives derived index
generations a lifecycle: a generation is current, in preparation or
collectable, and the serving collector deletes collectable generations in
bounded batches as the last stage of each cadence sweep after readiness (new
RP-REQ-285 and RP-AC-057). Unit U-6 completes the reason registry of the local
operator import: `retained_state_unavailable` and `job_execution_failed` name
two failing steps that had no reason, and a deployment that does not claim the
profile is answered with `extension_profile_not_claimed` and not with
`internal_error` (RP-REQ-182 and new RP-AC-058). Reference Pack becomes 0.7.0.
Contract major 4, pack contract v3, canonical bytes, identities, request and
result shapes, public errors, the operator result schema and its exit codes
are unchanged. The answer does not name the optional companion O-2 of the
drafts, so it is not adopted: the Core 04 REQ-04-028 matrix and AC-427 are
unchanged, and the labelled block after REQ-04-028 stays proposed.
Implementation is downstream work and separate from this adoption.

The maintainer's 2026-12-06 answer "Adopt U-7" adopts a further unit of the
same drafts file as drafted. Unit U-7 adds one runtime access class to Core 04
REQ-04-153: `table_read_insert_update` grants table `SELECT`, `INSERT` and
`UPDATE`, for state that its owner changes in place and never deletes. Until
this unit a table could receive `UPDATE` only together with `DELETE`. No other
runtime class, no Recovery class and no runtime exclusion changes, and no
requirement identifier, acceptance criterion or subsystem version changes.
The adoption assigns no table to the class. An assignment changes the
object-ownership manifest and that table's grants, so it needs a migration
under its own authorization. The optional companion O-2 stays proposed.
Implementation is downstream work and separate from this adoption.

The maintainer's 2026-12-06 answer "I approve O-2" adopts the optional
companion O-2 of unit U-6, as drafted in the same drafts file. Core 01
REQ-01-714 authorizes `operator reference-pack import` as the recovery CLI is
authorized: by local operator authorization, not by `deployment_admin`. Core
04 REQ-04-028 calls its matrix exhaustive for the deployment-local operator
families that reference `deployment_admin`, and the matrix had no row for that
command. The matrix gains the row "Invoke `operator reference-pack import`
when `reference_pack` is claimed", after "Invoke recovery CLI" and with the
same cell. The clause of AC-427 that proves the recovery CLI
`deployment_admin irrelevant` now also names the Reference Pack operator
import, when `reference_pack` is claimed. The labelled block after REQ-04-028
is removed. The adoption changes no authorization: it records in Core 04 what
REQ-01-714 already requires. No requirement identifier, acceptance-criterion
identifier or subsystem version changes. This paragraph supersedes the
statements of the two paragraphs above that the companion is not adopted.
Implementation is downstream work and separate from this adoption.

The maintainer's 2026-12-07 answer "Adopt all three" adopts units IA-1, IA-2
and IA-3 of the workbook authority uncertainty plan,
`docs/handoffs/workbook-authority-uncertainty-remediation-plan.md`, as
drafted. Unit IA-1 adds a paragraph to Core 03 REQ-03-100 that defines the
incident-authority uncertainty lifecycle: what makes incident authorization
uncertain, suspension of all the incident's protected work together, one
authoritative observation and its outcomes, a bounded retry after a failed
observation, obsolete observations, freshness checks, and independence from
mounted presentation. Unit IA-2 adds Core 04 AC-662 with a Base claim and adds
it to REQ-03-100's `Verified by` line; the Base manifest selects it through
`claim:base`. Unit IA-3 adds the `incident_authorization_uncertain` family,
its restatement and its restoration rule to Design §10.8 and two rows to
§14.2, as Design version `0.7.5`. Appendix F navigation is regenerated from
the trailers. No requirement identifier, other acceptance criterion or
subsystem version changes. The typed error-presentation projection and the
client behavior are downstream implementation, separate from this adoption.

The maintainer's 2026-12-07 answer "Adopt IA-4" adopts unit IA-4 of the same
plan, drafted in Design §16.7, as drafted. It adds an incident-access row first
in the Design §10.1 secondary-message table, renumbers the other rows, and adds
a contract paragraph after the table: the candidate is workbook-global and
applies from the start of an uncertainty episode until an observation settles
it, whether or not work is pending; the authentication row applies only while
replay waits for account-session recovery; and the footer status stays silent,
since §14.2 owns the announcements. Design §16.7 keeps a closing note. The
result is Design version `0.7.6`. No requirement identifier, acceptance
criterion or subsystem version changes. The typed status-secondary projection
and the client behavior are downstream implementation, separate from this
adoption.

The maintainer's 2026-12-07 answer "Adopt IA-5" adopts unit IA-5 of the same
plan as drafted. It adds Core 03 REQ-03-299b after REQ-03-299a: after a
collaboration connection attempt that closes before its socket opens, which
may be an upgrade refused under Core 01 REQ-01-708, the client observes
incident authorization with a REQ-03-100 freshness check that suspends
nothing and joins an observation in progress. Access loss follows REQ-03-299,
session loss follows REQ-03-100's account-session recovery, and an authorized
observation or a failed read changes neither presentation nor the REQ-03-299a
backoff. It adds Core 04 AC-663 after AC-607 with a Base claim, cited in
REQ-03-299b's `Verified by` line; the Base manifest selects it through
`claim:base`. Appendix F navigation is regenerated from the trailers. No other
requirement identifier, acceptance criterion or subsystem version changes.
The client behavior is downstream implementation, separate from this adoption.

The maintainer's 2026-12-08 answer "Adopt both units" adopts units A and B of
the import discovery-output amendment drafted as REQ-04-175 in Core 04 §12.3.1,
as drafted. Unit A adds `limits.imports.max_units_per_session`, default `1000`,
and unit B adds `limits.imports.max_discovered_cells_per_session`, default
`5000000`, to the REQ-04-079 table. REQ-04-175 requires discovery of one source
to stop at the first unit that would exceed either ceiling, to fail its job with
`413 error.code='import_source_rejected'`, to create no import unit and to
leave the session `failed` with its blocking diagnostic. Core 01 REQ-01-475 and
the REQ-01-238 `import_source_rejected` reason table gain
`import_units_exceeded` and `import_discovered_cells_exceeded`. Core 04 adds
AC-664 and AC-665 after AC-325 with Import claims, cited in the trailers of
REQ-04-175, REQ-04-079, REQ-01-238 and REQ-01-475; the Import manifest selects
them through `claim:import`. Appendix F navigation is regenerated from the
trailers. No other requirement identifier, acceptance criterion or subsystem
version changes. Enforcement is downstream implementation, separate from this
adoption.

The maintainer's further 2026-12-08 answers "Rows, bytes, streaming", "Raise
to 400,000", "Export-width rows" and "Amend Table 1-A" adopt support for exports
of up to 400,000 rows from a common flow-search product. Network Flow 11.1.0
gives Table 1-A a minor-version change class for a raised Table 20-A default
within that limit's unchanged minimum and maximum, raises the Table 20-A
defaults of `network_flow.max_rows_per_csv`,
`network_flow.max_accepted_rows_per_table` and
`network_flow.max_contributing_rows_per_graph` from 250,000 to 400,000, and
requires NF-REQ-171a evidence rows at least as wide as the 116-column
NF-FIX-029 export. Core 04 REQ-04-079 raises the
`limits.imports.max_csv_source_bytes` default from `33554432` to `536870912`,
and AC-323 rejects a CSV source of `536870913` bytes. The §4.2 profile table,
NF-REQ-181 and Extensions EXT-REQ-170 name Network Flow 11.1.0; Extensions
stays at 0.14.11. Contract major 11, state 7, configuration major 2 and every
requirement and acceptance-criterion identifier are unchanged. Streaming
uploads into chunked storage and the capacity evidence are downstream
implementation, separate from this adoption.

The maintainer's further 2026-12-08 answers "Optimize, then remeasure", "Once
per table" and "Amend Table 1-A again" adopt Network Flow 11.2.0. A
400,000-row, 116-column export stored about 29 KB of retained unmapped JSON for
each 1 KB source row and missed the NF-REQ-171a budget. NF-REQ-106a stores each
table's retained unmapped header text once, in the new Table 25-A `tables`
field `unmapped_source_columns`, and each row's non-empty unmapped values only,
in the `rows` field `unmapped_values` that replaces `unmapped_raw`; every read
rebuilds the unchanged public `unmapped_raw` object. Table 1-A gains a
minor-version class for such a storage-only change, and NF-REQ-184 names the
logical row contract `cartulary.network_flow_activity.postgres_rows.v4`, so
backups written under `v3` are not restorable. The §4.2 profile table,
NF-REQ-181 and Extensions EXT-REQ-170 name Network Flow 11.2.0; Extensions
stays at 0.14.11. Contract major 11, state 7, configuration major 2, every
route, wire contract, row object, digest and identifier, and every earlier
requirement and acceptance-criterion identifier are unchanged. Migration 38
and the rebuilt reads are downstream implementation.

The maintainer's 2026-12-09 answer "Adopt SA-4" adopts unit SA-4 of
`docs/handoffs/recovery-module-refactor-tracker.md`, as drafted. Core 01
REQ-01-678 bounds the portable transfer manifest to 16 MiB and no longer bounds
it to 4096 artifact references. Every stored object is one transfer artifact
reference, so the count made export fail at about 4,000 stored objects while
backup of the same deployment succeeded. The 16 MiB bound still caps manifest
memory, and Recovery chunk limits still bound artifact streaming. AC-538 is
unchanged. No requirement identifier, acceptance criterion, trailer, transfer
format or document version changes. Removing the count from export and import
is downstream implementation, separate from this adoption.

The maintainer's 2026-12-09 answer "Adopt all three" adopts units SA-5, SA-6 and
SA-7 of `docs/handoffs/recovery-module-refactor-tracker.md`, as inserted. SA-5
makes `retained_until` the earliest disposal time instead of an end of
selection: a missed backup schedule no longer stops restore, export or
verification of bytes that still exist. Core 01 REQ-01-573 gains the disposal
algorithm of the new logical command `operator backup prune` (`backup_prune`),
which keeps the newest intact set and every newer one and removes only leftovers
that its own journal proves it owns. REQ-01-593 to REQ-01-596 and REQ-01-678,
Core 04 REQ-04-113 and AC-428 carry the command, its timeout, phases and failure
code, and capture records its candidate `backup_set_id` in its journal admission
record. REQ-01-573 now names AC-428 in its trailer, with the matching Appendix F
rows. SA-6 requires envelope encryption for every backup-storage realization and
defines Core 04 REQ-04-108's managed binding: `CARTULARY_S3_<REF>_*` resolved by
Recovery commands only, separated from object storage by reference, endpoint and
bucket, and access key. SA-7 keeps the target-admission marker and the portable
operation journal in Recovery-owned recovery metadata of the target database,
where portable completion and its audit derivative commit in one transaction,
and keeps Recovery scratch in `roots.temporary_work` (Core 01 REQ-01-647 and
REQ-01-679, Core 04 REQ-04-113 and REQ-04-168). No requirement or
acceptance-criterion identifier or document version changes. The command, the
selection change, the migration, the managed backend and the move of target
state are downstream implementation, separate from this adoption.

The maintainer's 2026-12-09 answer "Adopt SA-8" adopts unit SA-8 of
`docs/handoffs/recovery-module-refactor-tracker.md`, as inserted. Core 04
REQ-04-153's closed list of Recovery access classes gains `table_read_update`
(table `SELECT` and `UPDATE`, for a Recovery-owned `recovery_metadata` singleton
that a migration seeds and that capture and restore exclude) and
`table_append_only` (table `SELECT` and `INSERT`, for a Recovery-owned
`recovery_metadata` journal that capture and restore exclude). The
object-ownership manifest already assigned `table_read_update` to the
target-state singleton, and it assigns both classes to the target-local state
that SA-7 adopted, so the list had fallen behind the manifest. No runtime class,
requirement or acceptance-criterion identifier, or document version changes.

The maintainer's 2026-12-09 answer "Adopt SA-9" adopts unit SA-9 of
`docs/handoffs/recovery-module-refactor-tracker.md`, as inserted. Core 04
REQ-04-113 now requires Recovery operation scratch, including a portable
restore's captured input and every plaintext read spool, to use unnamed private
files on the operation's deployment `roots.temporary_work`, which no other
process can open and which are reclaimed when closed or when the process ends,
so no operation leaves scratch for another to remove. This replaces the
per-operation directory that SA-7 adopted: a named directory outlives a process
that dies, and portable restore stages before it holds the exclusion, so no
later operation could tell live scratch from abandoned scratch. Step 3 of the
Core 01 REQ-01-573 prune algorithm no longer removes Recovery scratch
directories. No requirement or acceptance-criterion identifier, or document
version changes.

The maintainer's 2026-12-09 answer "Adopt SA-10" adopts unit SA-10 of
`docs/handoffs/recovery-module-refactor-tracker.md`, as inserted. Step 2 of the
Core 01 REQ-01-596 `backup_create` algorithm now records the allocated
`backup_set_id` in the journal admission record and in the deployment's backup
candidate register in one transaction. REQ-01-596 defines that register as
Recovery-owned recovery metadata, with rows only appended, that backup capture
excludes and that restore and restore-verification reset never read or write.
Step 3 of the Core 01 REQ-01-573 prune algorithm now proves that a leftover
belongs to the deployment through that register instead of the recovery
journal, and Core 04 AC-428 follows. The journal is restored state and the
published backup sets are not, so under journal ownership a restored deployment
that kept its source's backup root would have removed every source backup. No
requirement or acceptance-criterion identifier, or document version changes.

The maintainer's 2026-12-10 answer "Yes, SA-11" adopts unit SA-11 of
`docs/handoffs/recovery-module-refactor-tracker.md`, as inserted. Core 04
REQ-04-113 now requires admission to be atomic per operation ID: Recovery
decides whether the ID already holds journal evidence and appends the admission
record in one serialized step, whether or not the operation acquires the
exclusion boundary, and appends at most one terminal record per operation ID,
operation and attempt. That serialization covers only a journal write and is
not the exclusion boundary. Core 01 REQ-01-595 now states that the no-due
evidence of `restore_verify_due` is identified by the operation ID alone, and
each selected verification by its attempt ID under that operation ID. No
adopted text had said how concurrent reuse of one operation ID behaves, and the
no-due invocation, which acquires no mutating-operation lock, could have been
read as forbidding any serialization of its admission. Both parts are additive
and replace no adopted sentence. No requirement or acceptance-criterion
identifier, or document version changes.

The maintainer's 2026-12-10 answer "Yes, SA-12" adopts unit SA-12 of
`docs/handoffs/recovery-module-refactor-tracker.md`, as inserted. Core 01
REQ-01-578 now states that a stored `cartulary.restore_verification.v5`
artifact is restore-verification evidence only while the deployment's
restore-verification state records a run with the artifact's
`verification_attempt_id` and result for the same `backup_set`. An artifact
with no such run is a leftover: it is not reported in `artifact_refs`, an
admitted attempt may replace one that carries its own
`verification_attempt_id`, and prune removes it. Step 3 of the Core 01
REQ-01-573 prune algorithm now removes, under a `backup_set_id` that the backup
candidate register holds, every artifact when no published `backup_set` names
it and otherwise each restore-verification artifact whose attempt no
restore-verification run records, and the `operator backup prune` row of the
REQ-01-593 command table follows. The artifact and the run are written to two
stores that cannot commit together, and no adopted text had said which of them
decides, so the artifact of an attempt whose result was never recorded could be
read as evidence. Core 04 AC-428 is unchanged: prune still removes only
leftovers under a set that its own register records. No requirement or
acceptance-criterion identifier, or document version changes.

The maintainer's 2026-12-10 answer "Adopt both" adopts units IMP-1 and IMP-2,
as inserted after Core 01 REQ-01-620c. Under IMP-1 the REQ-01-620c trailer
gains Core 04 AC-467, written in the trailer's range form as
`AC-464..AC-467A`, and Appendix F follows in its REQ-01-620c and AC-467 rows.
AC-467 already stated that requirement's atomic unit commit, its
failure-before-commit clause and its recovery-after-commit clause, and no
trailer or matrix row had joined the two. Under IMP-2 REQ-01-620c now requires
that a later attempt of the same apply job that finds a unit committed,
whatever ended the earlier attempt, recovers the committed outcome without
repeating owner mutation, in place of the sentence that named a crash. The
last clause of AC-467 follows: an idempotent session/job finalizer completes
such an attempt, repeats no owner mutation and creates no owner resource. Core
01 REQ-01-453 owns why an attempt ends and when the next is eligible, so the
guarantee no longer names one cause. No requirement or acceptance-criterion
identifier, or document version changes.

The maintainer's 2026-12-10 answer "Yes, SA-13" adopts unit SA-13 of
`docs/handoffs/recovery-module-refactor-tracker.md`, as inserted. Core 01
REQ-01-595 now requires `restore_latest` and `restore_verify_latest` to acquire
the deployment recovery-operation exclusion boundary before latest-backup
selection and to hold it for the rest of the operation, so no `backup_set` is
published or disposed of between selection and the operation's end.
`restore_latest` compares `--confirm-backup-set-id` under the same hold, and
`backup_inspect_latest` still selects without the boundary. Core 04 REQ-04-113
requires the boundary before target mutation, which permitted selection outside
it, so a backup published after selection could leave either command working on
a set that was no longer the latest. Core 04 REQ-04-113 is unchanged. The part
is additive and replaces no adopted sentence. No requirement or
acceptance-criterion identifier, or document version changes.

The maintainer's 2026-12-10 answer "Adopt all three" adopts units PG-1, PG-2
and PG-3 of `docs/handoffs/postgres-glibc-image-tracker.md`, as drafted. Under
PG-1 Core 04 REQ-04-153 requires provisioning to create the cluster with a
database default collation of PostgreSQL's builtin `C.UTF-8` locale, so that
text orders by Unicode code point independently of the server's C library, and
a PostgreSQL 18.6 data directory with any other database default collation
joins PostgreSQL 16 data directories as unsupported. Under PG-2 the closed
resolver failure list of the same requirement gains
`postgres_database_collation_mismatch` as item 11, `postgres_admission_failed`
becomes item 12, and every newly created or recycled physical connection
verifies the collation with the other engine facts. Under PG-3 the Testing
Harness disposable PostgreSQL migration capability uses the same collation,
`make postgres-baseline-reset` in §13.2.1 and its §4.3 registry row name
retired and current volume labels in place of legacy and current ones, and
TH-HARNESS-AC-095 adds the other-collation state to those that fail before v5
DDL. Two C libraries can order one collation name differently, and the catalog
does not record which library created a data directory; the builtin locale
does not depend on the library. No requirement or acceptance-criterion
identifier, or document version changes.

The maintainer's 2026-12-10 answer "Adopt SA-14 (Recommended)" adopts unit
SA-14 of `docs/handoffs/recovery-module-refactor-tracker.md`, as inserted. Step
3 of the Core 01 REQ-01-573 prune algorithm now removes, under a
`backup_set_id` that the backup candidate register holds and that a published
`backup_set` names, every restore-verification artifact that is not
restore-verification evidence under REQ-01-578, in place of each artifact whose
attempt no restore-verification run records. A leftover that cannot be listed
or removed no longer prevents steps 4 and 5: the operation completes them and
then fails with `code='backup_prune_failed'` and
`reason_code='artifact_sweep_failed'`. Core 01 REQ-01-578 now states that the
storage key of a `cartulary.restore_verification.v5` artifact names its
`verification_attempt_id` and its result, so evidence is told from a leftover
without reading the artifact. Evidence is defined by attempt and result, and
the adopted sweep removed by attempt alone, so an artifact whose result
disagreed with its recorded run was never removed, and one entry that could
not be listed stopped disposal. The step 3 change replaces words that the
"Recovery verification evidence" record adopted; the other parts are additive.
No requirement or acceptance-criterion identifier, or document version
changes.

The maintainer's 2026-12-10 answer "Adopt SA-15 (Recommended)" adopts unit
SA-15 of `docs/handoffs/recovery-module-refactor-tracker.md`, as inserted. Core
01 REQ-01-596 now defines the operator recovery journal as Recovery-owned
recovery metadata of the same kind as the backup candidate register: rows are
only appended, backup capture excludes it, and restore and restore-verification
reset never read or write it. Core 04 REQ-04-113 now states that the journal is
deployment-local: a restored deployment starts with no journal rows, an
operation ID that only its source deployment journaled is unused there, and the
Recovery role holds `SELECT` and `INSERT` on the journal and nothing else
(`table_append_only`, REQ-04-153). Journal records were already append-only
under REQ-04-113, but restore truncated and refilled the journal, so the
Recovery role held the rights to rewrite and erase it. Both parts are additive,
and the owner catalog under `contracts/recovery` follows: the journal leaves
the authoritative set. No requirement or acceptance-criterion identifier, or
document version changes.

The maintainer's 2026-12-10 answer "Adopt SA-16 (Recommended)" adopts unit
SA-16 of `docs/handoffs/recovery-module-refactor-tracker.md`, as inserted. Core
01 REQ-01-648 now defines canonical bytes per Recovery document family. A
document stored in a backup set, and the preimage of any digest over it, uses
`extension_registry_canonical_json_v1` with its final LF. A row line of a
`cartulary.postgres_snapshot_unit.v1` unit follows the same member-order,
string and whitespace rules and keeps each number in the exact lexical form
PostgreSQL produced. A deployment-local Recovery record uses RFC 8785. Adopted
text fixed a form only for the snapshot artifact, and Recovery encoded its
other documents in a form no specification defined, so a change of field order
or encoder could invalidate stored digests. The part is additive. Bytes and
digests of the listed documents change once; schema identifiers do not. No
requirement or acceptance-criterion identifier, or document version changes.

The maintainer's 2026-12-10 answer "Adopt OT-1 (Recommended)" adopts unit OT-1
of `docs/handoffs/recovery-module-refactor-tracker.md` (its §21.10), as
drafted, into `docs/opentelemetry-instrumentation-nlspec.md`. The SDK term of
OTEL-REQ-010 and the telemetry bootstrap row of OTEL-REQ-019 now name the
operator process while it runs a Recovery command beside the server.
OTEL-REQ-019 gains a Recovery operator commands row, OTEL-REQ-020 the scope
`cartulary.recovery`, and OTEL-REQ-042 the seventeen Core 01 REQ-01-594
progress phases (bound 22), the eight Recovery operation tokens and the Core 01
REQ-01-595 operator codes as a `cartulary.error_code` source. OTEL-REQ-143
gains the error class `target_release_failed`, OTEL-REQ-060 the
`recovery.<operation>` and `recovery.phase` span family with its result
mapping, OTEL-REQ-078 the histogram `cartulary.recovery.operation.duration`,
§12.7 the operator telemetry lifecycle after OTEL-REQ-111, and §15.5
OTEL-AC-026D. Adopted text set up the SDK only in the server and forbade an
unregistered scope, so Recovery commands could emit no telemetry. The term and
the bootstrap row replace adopted words; the rest is additive. No requirement
identifier changes, and OTEL-AC-026D is new.

The maintainer's 2026-12-10 answer "Adopt OT-3 (Recommended)" adopts unit OT-3
of `docs/handoffs/recovery-module-refactor-tracker.md` (its §21.13), as
drafted, into `docs/opentelemetry-instrumentation-nlspec.md`. It follows the
same day's answer "Map codes to classes", which declined unit OT-2.
OTEL-REQ-141 gains a third source of `cartulary.error_code`: a Core 01
REQ-01-595 Recovery operator code, only on a Recovery span. The new
OTEL-REQ-153 maps each of the twelve REQ-01-595 codes to one existing
`cartulary.error_class` and adds no class. The Recovery span paragraph of
OTEL-REQ-060 is replaced: a span whose result is `rejected`, `conflict`,
`timeout` or `failed` carries the code, its class and `error.type` equal to the
class; a `success` or `canceled` span carries none of them; and the last phase
span ends with the operation's result. The OTEL-REQ-143 scope of
`target_release_failed` limits that class to a `success` or `canceled`
operation span. OTEL-AC-026D admits `error.type` under the same rules. The OT-1
text gave failed Recovery spans no class and carried a code that OTEL-REQ-141
did not admit, against the OTEL-REQ-052 status table. The paragraph, the scope
cell and OTEL-AC-026D replace words that "Recovery operator telemetry" adopted;
OTEL-REQ-141's third item and OTEL-REQ-153 are additive. OTEL-REQ-153 is new;
no other requirement or acceptance-criterion identifier, or document version
changes.

The maintainer's 2026-12-11 answer "Adopt all three" adopts units RG-1, RG-2
and RG-3 of `docs/handoffs/recovery-residual-gaps-tracker.md`, as drafted.
Under RG-1 the Testing Harness executable-input policy becomes
`cartulary.executable_input_policy.v2`: TH-HARNESS-REQ-606 replaces standalone
documentation-maintenance sources with documentation-maintenance roots, whose
whole subtree is documentation tooling, and TH-HARNESS-REQ-607 classifies
documentation from a repository-relative path alone, through one classifier
read from the policy, so the directories that contain a checkout or a run
root are never classified. TH-HARNESS-REQ-275 and the schema attachment table
name v2 and retire v1 with no reader, and TH-HARNESS-AC-067 adds the nested
checkout and run-root fixture and failure. Under RG-2 the new Core 04
REQ-04-176 requires `cmd/migrate` to write exactly one standard-error line on
failure: the `cartulary.migration_remediation_report.v1` document, or one code
from a closed set that adds `cryptographic_execution_rejected`,
`cryptographic_state_incompatible` and `migrate_invocation_invalid`, with no
cause text and unchanged exit statuses; AC-666 follows AC-542 with a Base
claim. Under RG-3 Core 04 REQ-04-167 gains the
`cartulary.package_operation_result.v2` result line with a closed reason and
a closed gate set for each package operation; the paragraph after AC-602 now
requires every failed operation, not only startup, to identify its gate and
reason; and AC-667 follows that paragraph with a Base claim, cited in the
REQ-04-167 trailer. The Base manifest selects both criteria through
`claim:base`, and Appendix F navigation is regenerated from the trailers. The
evidence reader matched documentation names anywhere in an absolute path, and
the policy named two of the eight documentation tooling files; the migrate
command wrote English sentences that no contract defined, and the package
result line had no schema, no reason, and gates that named another step. The
TH-HARNESS-REQ-606 and TH-HARNESS-REQ-607 parts, the TH-HARNESS-REQ-275 and
table schema names and the AC-602 paragraph sentence replace adopted words; the
rest is additive. REQ-04-176, AC-666 and AC-667 are new; no
other requirement or acceptance-criterion identifier, or document version
changes. The implementation is downstream, separate from this adoption.

On 2026-12-11 the maintainer adopted the residual-gap unit RG-4 as drafted
("Adopt as drafted"). Core 01 REQ-01-656 now requires `operator object-store
init`, on a failure after its arguments are accepted, to write exactly one
standard-error line, the selected reason code, with
`cryptographic_state_incompatible` for incompatible application cryptographic
state and unchanged exit statuses; Core 04 AC-536 gains the matching clause;
and the reason sentence of Core 04 REQ-04-167 adds that code line as a reason
source of a package step. Object initialization had reported its typed reason
inside a free-form log line, so a failed package step read `unclassified` and
the package chose retries by searching that text. Every change is additive to
adopted sentences; no requirement or acceptance-criterion identifier, or
document version changes. The implementation is downstream, separate from this
adoption.

The maintainer's 2026-12-12 answer "Adopt both" adopts the G-14 and G-15
proposals of `docs/handoffs/revisions-module-refactor-tracker.md`. Under G-15
the new Core 01 REQ-01-715, in §3.3.6 after REQ-01-233, requires every public
operation whose request body is declared as JSON to admit exactly one
duplicate-free JSON object before its own processing and before any idempotency
lookup; a malformed, non-object, duplicate-member or trailing body fails `400`
with the operation's declared malformed-body error code and reason code and no
effect. The drafted block named `request_not_object` as the reason for every
operation, which contradicted the `malformed_locator_request` answer of
REQ-01-683, the closed `invalid_view_query` family of REQ-01-238 and the
block's own statement that malformed-body codes do not change; the adopted text
keeps each operation's current reason code and gives `request_not_object` to a
new operation whose error code has no family or a family that lists it. AC-671
follows AC-371 with a Base claim. Under G-14 the new Core 02 REQ-02-275 to
REQ-02-277, after REQ-02-242, define a reversible change set and its affected
records; require whole-change-set rollback within AC-011 for an interactive
envelope of 500 changed rows, 1,500 affected records and 3,000 mutations in any
append order; and set a safety ceiling of 5,000 affected records or 20,000
mutations for every write other than a rollback. Above the ceiling, entity
merge fails with `merge_precondition_failed`, Incident Bundle import with
`incident_bundle_import_rejected`, and Timeline, Host and Identity paste and
bulk mutation with the new error code `reversible_change_set_limit_exceeded`,
each with no committed effect. Core 01 adds that code to the §3.3.6.1 registry
and to the Table 3.3.5-A rows of the clipboard-paste and bulk-mutation routes,
and the same token as a `merge_precondition_failed` reason and as an
`incident_bundle_import_rejected` reason in §3.3.6.2 and the closed list of
REQ-01-486; the REQ-01-238 trailer gains AC-669 and AC-670, and the REQ-01-486
trailer AC-670. Core 04 AC-668 and AC-669 follow AC-026 with Base claims, and
AC-670 follows AC-656 with an Incident Portability claim. The drafted envelope
named a single-record create, which is never reversible; the adopted text names
a single-record patch. AC-011 stated no change-set size, so its time bound now
covers whole-change-set rollback only within the envelope, and a merge, import,
paste or bulk mutation whose reversible change set exceeds the ceiling now
fails where it committed. Rollback is exempt from the ceiling, so no retained
change set loses its rollback, and no retained data changes. AC-668 is timed
but has no measurement predicate in Core 04 REQ-04-158 and is not in the Core
05 list of timed criteria; that binding is left to a later proposal. Appendix F
navigation is regenerated from the trailers. REQ-01-715, REQ-02-275 to
REQ-02-277 and AC-668 to AC-671 are new; no other requirement or
acceptance-criterion identifier, or document version, changes. The
implementation is downstream, separate from this adoption.

The maintainer's 2026-12-12 answer "Adopt VQ-1" adopts unit VQ-1 of
`docs/handoffs/revisions-module-refactor-tracker.md` (view-query request
bodies). The view-query operation answered a body that is not a JSON object with
`invalid_view_query` and `reason_code=request_not_object`, a token the closed
`invalid_view_query` family of REQ-01-238 did not list, and REQ-01-715 left that
operation outside its rule. Core 01 adds `request_not_object` to the
`invalid_view_query` family in §3.3.6.2 after `invalid_record_id`, adds it as
the first row of Table 3.3.4.1-B, and replaces the view-query clause of
REQ-01-715's final paragraph: a view-query operation admits an empty body, or a
body of only JSON whitespace, as `{}`, and otherwise follows REQ-01-715 with
`invalid_view_query` and `request_not_object`, so AC-671 now covers it. A
repeated member or trailing data in a view-query body, which the operation
admitted, now fails. The locator route keeps `malformed_locator_request` under
REQ-01-683. No requirement or acceptance-criterion identifier, trailer, or
document version changes. The implementation is downstream, separate from this
adoption.

The maintainer's 2026-12-12 answer "Adopt MB-1" adopts unit MB-1 of
`docs/handoffs/revisions-module-refactor-tracker.md` (malformed-body failure
classes). REQ-01-715 let an operation declare at most one malformed-body reason
code, while three adopted NLSpecs, which §2 ranks above the core, fix more: the
Reporting NLSpec §8 fails a duplicate member with `duplicate_object_member`,
the Report Composition NLSpec imports that rule and adds the validation code
`composition_schema_invalid`, and the Network Flow NLSpec registers
`malformed_json`, `body_not_object` and `duplicate_member` for NF-REQ-020.
REQ-01-715 now defines four failure classes: a body that is empty or does not
open an object; a body that is not valid JSON, including rejected malformed
UTF-8 or unpaired surrogate escapes; a repeated member name; and trailing data.
A body failing more than one class fails with the class met first when it is
read from its start, and rejected Unicode is met first. An operation declares at
most one reason code per class, an operation whose adopted NLSpec fixes a reason
for a class declares it, and an operation may declare further `error.details`
members that every malformed-body failure carries. The Core 01 §3.3.6.2
`invalid_snapshot_request` and `invalid_release_request` families gain
`duplicate_object_member`, and Core 04 AC-671 tests the reason code declared for
each failure class. No requirement or acceptance-criterion identifier, trailer,
or document version changes. The implementation is downstream, separate from
this adoption.

The maintainer's 2026-12-13 answer "lifecycle_conflict (Recommended)" maps the
Core 01 §3.3.6.1 code `reversible_change_set_limit_exceeded`, which the G-14
record above added, to the `lifecycle_conflict` row of the OpenTelemetry
Instrumentation NLSpec OTEL-REQ-142 table. OTEL-REQ-142 requires every public
error code to map to exactly one `cartulary.error_class`, and the G-14 adoption
had added none. The class matches the code's `409` status and its neighbours
`record_locked` and `merge_precondition_failed`, and it is one of the two
classes OTEL-REQ-052 allows for a `conflict` outcome. No requirement identifier
changes, and the NLSpec carries no document version. The typed projection is
downstream, separate from this adoption.

The maintainer's 2026-12-13 answer "Adopt E-1" adopts unit E-1 of
`docs/handoffs/revisions-module-refactor-tracker.md` (rendered envelope rollback
predicates). It binds AC-668, which the G-14 record above left without a
measurement predicate and outside the Core 05 list of timed criteria. Core 04
REQ-04-158 gains the predicates
`perf.timeline_paste_envelope_rollback.rendered.v1`,
`perf.host_paste_envelope_rollback.rendered.v1` and
`perf.entity_merge_envelope_rollback.rendered.v1` after
`perf.timeline_row_restore.rendered.v2`. Each runs on
`cartulary.perf.large_grid.v1` with one observation strictly below 2,000 ms.
REQ-04-158 also gains envelope rollback workload paragraphs after the
Timeline history workloads. Each workload starts from a fresh fixture
population, keeps the change set's records out of background updates, prepares
through ordinary interactive routes with auto-resolved tokens, and follows the
start, keypress, two-frame and single-observation rules of the history
workloads. The Timeline workload reverses a 500-row paste of a tag and a host
and identity token per row, and the Host workload a 500-row alias paste. The
merge workload links the loser from the largest number of Timeline rows whose
merge stays within Core 02 REQ-02-276, records that number, and shows that one
more link would exceed the envelope. The REQ-04-158 trailer gains AC-668, and so
does the Core 05 REQ-05-011 list of timed criteria. Appendix F navigation is
regenerated from the trailers. No requirement or acceptance-criterion
identifier, or document version, changes. The typed predicate contract and the
measurement rows are downstream, separate from this adoption.

The maintainer's 2026-12-13 answer "Adopt E-2 (Recommended)" adopts unit E-2 of
`docs/handoffs/revisions-module-refactor-tracker.md` (Host and Identity
preparation pastes that match existing records). It corrects three preparation
steps of the E-1 envelope rollback workloads in Core 04 REQ-04-158. A Hosts or
Identities sheet paste creates or upserts records through the Core 02 §8.2
exact-match precedence (Core 01 §7.4.2 and §7.4.3), so no ordinary paste can put
an alias onto an existing record by position. The Timeline workload's alias
pastes therefore become 500 by 2 blocks of `host.hostname` or `identity.upn`
with the alias, and so does the Host workload's paste of `host.hostname` and
`host.aliases`. In each block, every row exact-matches the record in that
position of the sheet's default order and adds its alias. In the merge workload,
an explicit empty alias cell refuses a Host create, so one paste creates
`Envelope survivor` and a second creates `Envelope loser` with its alias. The
REQ-04-158 workload paragraph also states the upsert rule. No requirement or
acceptance-criterion identifier, predicate, stop predicate, threshold, trailer
or document version changes. The implementation is downstream, separate from
this adoption.

The maintainer's 2026-12-13 answer "Adopt E-3 (Recommended)" adopts unit E-3 of
`docs/handoffs/revisions-module-refactor-tracker.md` (display names under host
and identity reuse). Core 02 REQ-02-061 gains a paragraph: reuse of a host or
identity changes its display name only when the request supplies a non-empty
display name, and a display name derived from another identifier applies only
to a record the request creates. Before this record REQ-02-061 left the point
open. The implementation applied the create-time default before matching, so a
Hosts sheet paste that added aliases by hostname renamed every record it
matched. The E-2 preparation pastes depend on the rule. No requirement or
acceptance-criterion identifier, trailer or document version changes. The
implementation is downstream, separate from this adoption.

The maintainer's 2026-12-13 answer "Adopt E-4 (Recommended)" adopts unit E-4 of
`docs/handoffs/revisions-module-refactor-tracker.md` (reversible Mention
creation). The Core 02 Mention history paragraphs now require a write that
creates a Mention in a reversible change set to record a `create` mutation for
it, with a null before value and the complete created Mention at row version 1.
Its inverse is a `rollback` mutation with a null after value that deletes the
Mention, and that reversal fails with `rollback_precondition_failed` and reason
`dependent_later_changes` while a Host or Identity names the Mention as its
seed. Before this record a created Mention had no history, so whole-change-set
rollback of a Timeline paste removed the paste's mention-backed links but left
each pasted Mention resolved. The AC-668 Timeline paste workload depends on the
rule. No requirement or acceptance-criterion identifier, trailer or document
version changes. The implementation is downstream, separate from this adoption.

### Adoption ledger

This ledger lists the adoption records of this document set under the
identifiers that other documents cite. A citation of "Core 00 §1.N" anywhere in
the corpus identifies the ledger row with that record identifier. A row records
that the maintainer made the named adoption decision on that date. It does not
state that the adopted revision is still current: each document's status header
and the current-profile declarations in §4.2 govern current status. Adoption
never establishes implementation conformance, release qualification, or
deployment approval.

The full text of every record dated on or before 2026-11-08 was removed from
this section on 2026-11-09. It is retained in repository history, in this
document as of commit `8501d4449f17975aeac917f6c239a9104aa0f583`. Later
records are in this document or in the document the row names. Executable
contracts, tests, generators, runtime admission, and release evidence MUST NOT
read, stat, hash, or otherwise consume this ledger or any other Markdown.

| Record | Date | Adoption decision | Scope adopted on that date | Later records that amend it |
| --- | --- | --- | --- | --- |
| §1.1 | 2026-10-06 | Investigation workbench amendment | Core 00 REQ-00-077; Core 01 REQ-01-680 through REQ-01-684 and §3.3.1; Core 03 REQ-03-311 through REQ-03-318, §2 and §14.9; Core 04 REQ-04-169, REQ-04-170 and AC-572 through AC-597; Design 0.6.0. Source baseline commit `886750d965278a32452dbbeced77f55910f758f5`. | Editorial patch of 2026-12-03 (normalization wording and trailers), for the REQ-03-318 trailer |
| §1.2 | 2026-10-28 | Incident hard cutover and coordinated Reporting adoption | Reporting 1.4.0 and Report Composition 1.3.0 with the reviewed incident amendments in Core 00 through Core 04. Reviewed candidate commit `6d3472ff6758100c963d8dafc20eb03189188885`. | §1.7 for the Reporting source and render boundaries |
| §1.3 | 2026-10-29 | Network Flow bounded-import adoption | Network Flow 8.0.0 (major 8, state 5), Extensions 0.13.0, and their coordinated amendments in Core 00, Core 01, Core 03 and Core 04. Candidate prepared from commit `b6d073974802489edfeb892d39f48b128b9d00c4`. | §1.5, §1.5.1, complete incident portability |
| §1.4 | 2026-10-29 | Target-neutral CSV source admission | Core 01 §17.2, Core 03 §11, Core 04 AC-262 through AC-264A, Network Flow §10.1, and the Extensions §1 coordination statement. | §1.5 |
| §1.5 | 2026-10-29 | Approval integrity and pre-production compatibility retirement | The fresh-environment boundary and the Core 01 Imports inventory with its mutation classification. It supersedes the predecessor-plan preservation, registry translation and migrated-workflow commitments of §1.3 and §1.4. | None |
| §1.5.1 | 2026-11-04 | Orientation-aware Network Flow | Network Flow 9.0.0 (major 9, state 6, minimum state 6), Reporting 1.5.0, Extensions 0.14.8, and the Graph Projection 2.2.2 Recovery interfaces. | §1.5.3, complete incident portability |
| §1.5.2 | 2026-11-05 | Imports progress-or-success performance amendment | Core 04 REQ-04-158, AC-027 and the Imports portion of AC-046; Imports performance contracts and proofs v2. | None |
| §1.5.3 | 2026-11-05 | Network Flow validation completion | Identical canonical endpoint admission, operand-local orientation-conflict diagnostics, and diagnostic-ID v2 as the sole current algorithm. Major 9 and state 6 unchanged. | Complete incident portability |
| §1.6 | 2026-10-29 | Sparse CSV interpretation and security accounting | Core 01 §17.1 and §17.2 and the Core 04 amendments for incremental preview, sparse CSV approval, absent-field mapping and nested security accounting. | None |
| §1.7 | 2026-10-31, with follow-up adoptions through 2026-11-03 | Extensions coordinated owner contracts | Extensions 0.14.2 through 0.14.7 (public contract major 2); Network Flow 8.0.2; Core 01 REQ-01-424, REQ-01-625A and REQ-01-648; Core 04 REQ-04-113, REQ-04-144 and REQ-04-146; Graph Projection 2.2.1; Reporting 1.4.1; Report Composition 1.3.1. | §1.5.1 |
| §1.8 | 2026-11-07 | Reference Pack transport remediation | Core 01 §17.4 nine-operation inventory, REQ-01-547 and REQ-01-548; Extensions EXT-REQ-096 and EXT-REQ-098. | None |
| Native ATT&CK coordinated adoption | 2026-11-06 | Reference Pack 0.3.0 and pack contract v2 | Reference Pack 0.3.0 (contract major 3) with the coordinated Core 01, Reporting, Composition and Recovery bindings. | Generic reference packs and independence |
| Entra reference pack v2 | 2026-11-07 | Entra content and profile v2 cutover | The Entra v2 content profile, and the clarification that offline source producers may parse pinned upstream Markdown datasets. | Generic reference packs and independence |
| VERIS reference pack v2 | 2026-11-07 | Native VERIS amendment | RP-REQ-270 through RP-REQ-274. | Generic reference packs and independence |
| Reference Pack temporary-resource completion | 2026-11-07 | Cleanup clarification | RP-REQ-094, RP-REQ-098, RP-REQ-238 and RP-REQ-239. | None |
| Generic reference packs and independence | 2026-11-08 | Reference Pack 0.5.0 | Reference Pack 0.5.0 (major 4), pack contract v3 and generic dataset v1, with the coordinated Core, Extensions, Reporting, Composition, Recovery and Testing Harness amendments. | Reference Data amendment units; Editorial patch of 2026-12-07 (Recovery catalog identity), for REQ-01-647 |
| Complete incident portability | 2026-11-05 | Network Flow major 10 and incident portability | The record is the final section of this document. | Inspector connection closure, Unit K, for the Network Flow document version within major 10; Closure follow-on Network Flow major 11, for the Network Flow major and document version; Editorial patch of 2026-12-08 (Recovery generation reference), for REQ-01-689 and AC-657 |
| Links remediation | 2026-11-09 | Core 02 REQ-02-066 clarification | The record is the last paragraph of §1 above this ledger. | None |
| Linux reference profile | 2026-11-25 | Package qualification target | Core 04 §1.3 and Testing Harness §§13.7–14, as summarised in §1 above. | None |
| Inspector connection amendments | 2026-12-02 | Units A, B and C adopted together | Core 00 REQ-00-078 and REQ-00-079; Core 01 REQ-01-615, REQ-01-615a, REQ-01-617, REQ-01-709, REQ-01-710, REQ-01-711 and §7.4.1A; Core 02 REQ-02-272; Core 03 REQ-03-319 through REQ-03-323; Core 04 REQ-04-127a, REQ-04-171 and AC-619 through AC-628; Design 0.7.0 §12.7A. The record is the paragraph of §1 above this ledger. | Inspector connection corrections; Inspector connection closure; Inspector connection closure, Units G and H; Inspector connection closure, Units I and L, for the REQ-03-323 trailer; Inspector connection closure, Unit J, for REQ-00-079, REQ-01-711, REQ-03-321 and REQ-04-171; Inspector connection closure, Unit K, for the same four; Editorial patch of 2026-12-03 (normalization wording and trailers), for the first REQ-03-323 item; Editorial patch of 2026-12-03 (AC-626 `Verifies` line), for AC-626; Inspector connection clarifications, for REQ-01-615 |
| Editorial patch | 2026-12-02 | Stale parity statements corrected | The Network Flow row of the §4.2 profile table, the Core 01 REQ-01-544 Import route-family mapping, Extensions Table 6-A, and Network Flow Tables 4-A and 17-A for saved graph views. Recorded in the status headers of Extensions 0.14.9 and Network Flow 10.0.1. | Inspector connection closure, Unit K, for the Extensions and Network Flow versions |
| Inspector connection corrections | 2026-12-03 | Closing remediation approved | Core 01 REQ-01-615a, the `view_row_v1` cell rule and the Assessments sort fields; Core 03 REQ-03-321 step 3; Core 04 REQ-04-127a, AC-622 and AC-627 with two performance predicates; Design 0.7.1 §12.7. The record is the 2026-12-03 paragraph of §1 above this ledger. | Inspector connection closure, Unit J, for REQ-03-321 step 3 |
| Editorial patch | 2026-12-03 | Wrong citations and a superseded restatement removed | Reporting Table 5-B party-assignment rows cite REQ-RPT-055 through REQ-RPT-061; the "Native Reference Pack coordinated amendment" section of Core 03 is deleted. No document version changes. | None |
| Editorial patch | 2026-12-03 | Formative analyst protocol removed | The "Formative analyst protocol" section of Appendix D, the two other mentions of it in Appendix D, and the clause of the Design §12.7A rationale that cited it. All were non-normative guidance. No document version changes. | None |
| Inspector connection closure | 2026-12-03 | Units D, E and F adopted; Units G through M remain proposed | Core 00 REQ-00-080; Core 01 REQ-01-032A, REQ-01-328, REQ-01-712, REQ-01-713 and §7.4.1A; Core 02 REQ-02-273; Core 03 REQ-03-319, REQ-03-322, REQ-03-323, REQ-03-325 and REQ-03-326; Core 04 REQ-04-172 and AC-630 through AC-635; Design 0.7.2 §12.7A. The record is the "F, D and E" paragraph of §1 above this ledger. | Inspector connection closure, Units G and H, for REQ-03-323 and §7.4.1A; Inspector connection closure, Units I and L, for the REQ-03-323 trailer; Inspector connection clarifications, for REQ-01-712 |
| Editorial patch | 2026-12-03 | Stale create-input statements corrected | The Core 01 §6 create-input rule names the four coordination views that declare `coordination.source_record_id` under REQ-01-674, and Core 01 REQ-01-070 names the association members of REQ-01-674 and REQ-01-713 as the one exception to its rule against echoing an input. Both statements lagged REQ-01-674. No discovery output, behavior, or document version changes. | None |
| Inspector connection closure, Units G and H | 2026-12-03 | Units G and H adopted; Units I through M remain proposed | Core 01 REQ-01-674 matrix and count, Table 7.4.1A-K, V, M and S rows, the optional-surface sentence of §7.4.1A and the Table 7.4-B intent cells; Core 03 REQ-03-256, REQ-03-258 and REQ-03-323; Core 04 AC-636 through AC-638 and the count in AC-569. The record is the "Adopt G and H" paragraph of §1 above this ledger. | Finding draft rule; Inspector connection closure, Units I and L, for the REQ-03-323 trailer |
| Finding draft rule | 2026-12-03 | Contextual draft rule extended to the Finding action | The second paragraph of Core 03 REQ-03-256 names the contextual Finding action beside Task Request and Decision, so the `create_related.finding` draft adopted with Unit H is retained, verified, and replayed under the same rule. The maintainer approved this on 2026-12-03; the record is this row. | None |
| Inspector connection closure, Units I and L | 2026-12-03 | Units I and L adopted; Units J, K and M remain proposed | Core 02 REQ-02-274 and §6.6; Core 03 REQ-03-327 and the trailer of REQ-03-323; Core 04 REQ-04-173, the second paragraph of REQ-04-127, AC-639, AC-640 and AC-648, and the `Verifies` lines of AC-453 and AC-460. The record is the "Adopt I and L" paragraph of §1 above this ledger. | Editorial patch of 2026-12-03 (normalization wording and trailers), for the REQ-04-127 trailer; Closure follow-on traceability and claims, for the `Verifies` lines of AC-453 and AC-460 |
| Inspector connection closure, Unit J | 2026-12-03 | Unit J adopted; Units K and M remain proposed | The REQ-00-079 owner row; Core 01 REQ-01-711 member table, vocabularies, generation rules, eligibility conditions and row table; Core 03 REQ-03-321 steps 1 and 3 and its seed paragraph; Core 04 REQ-04-171 seed-operand paragraph, AC-641 and AC-642; the `docs/domain.md` glossary token. The record is the "Adopt J" paragraph of §1 above this ledger. | Inspector connection closure, Unit K, for REQ-00-079, REQ-01-711, REQ-03-321 and REQ-04-171 |
| Inspector connection closure, Unit K | 2026-12-03 | Unit K adopted with Network Flow 10.1.0 and Extensions 0.14.10; Unit M remains proposed | The §4.2 Network Flow profile row and the REQ-00-079 owner row; Core 01 REQ-01-711 second registry row, vocabularies and closing sentence; Core 03 REQ-03-321 step 5 and trailer; Core 04 REQ-04-171 trailer and AC-643 through AC-647; Network Flow 10.1.0 with NF-REQ-054g, NF-REQ-054b through NF-REQ-054d, Tables 1-A, 1-B, 4-A, 7-A, 7-C and 23-A, and NF-REQ-181; Extensions 0.14.10 with EXT-REQ-170; Design 0.7.3 §12.7A. The record is the "Adopt K" paragraph of §1 above this ledger. | Closure follow-on Network Flow major 11, for the Network Flow and Extensions versions |
| Inspector connection closure, Unit M | 2026-12-03 | Unit M adopted without the Create related grouping; no closure unit remains proposed | Appendix A closure rationale; Appendix E §E.1.5 table of closed items, verification-debt note and tracker reference. Supporting material only: no requirement, acceptance criterion or document version changes. The Create related grouping of Design §16.6 stays a proposed candidate. The record is the "Adopt M" paragraph of §1 above this ledger. | Inspector connection closure, Create related sub-group, for the Design §16.6 candidate |
| Editorial patch | 2026-12-03 | Stale normalization wording and trailers corrected; two glossary rows added | Core 03 REQ-03-246 no longer words a `stub -> canonical` transition as a current permission, and the first item of REQ-03-323 no longer cites that permission; both point to Core 02 REQ-02-274. The Core 02 REQ-02-035 row says a created Host or Identity starts in `stub` whether or not its identifiers are complete. The Core 04 REQ-04-127 trailer lists AC-459 and AC-460 and the Core 03 REQ-03-318 trailer lists AC-627, matching the `Verifies` lines of those criteria. `docs/domain.md` §11 and §11.1 gain rows for the record-reference read and the evidence anchor. The maintainer approved the corrections with "Yes, fix them". The Core 00 §8.2 entry for stub entity and the `docs/domain.md` Stub entity row no longer define a stub by incomplete detail; both follow REQ-02-274, approved with "Yes, align them". The §8.2 entry for canonical entity names the reserved `canonical` state and says a requirement that names canonical entities applies to records in either state, approved with "Yes, align it". `docs/domain.md` §11.1 gains the twenty context-map rows it lacked for existing §11 terms, so that every term maps once, approved with "Yes, add them". No behavior, acceptance criterion, or document version changes. | Closure follow-on traceability and claims, for the REQ-03-318 and REQ-04-127 trailers |
| Inspector connection closure, Create related sub-group | 2026-12-03 | Redrawn candidate adopted; no inspector closure text remains proposed | Design 0.7.4 §12.7A: two Design contract paragraphs, one rationale paragraph and one validation sentence, with REQ-01-674 added to the §12.7A owner list; Design §16.6 holds no candidate. Presentation only: no Core requirement, acceptance criterion, registry row, or key order changes. The record is the "Adopt it" paragraph of §1 above this ledger. | None |
| Editorial patch | 2026-12-03 | Context-name casing corrected; two traceability rows added | The `docs/domain.md` §11.1 row for Committed source names its context `Imports and Tabular Ingest`, as §10 spells it. Appendix F §F.7 gains navigation rows for Core 03 REQ-03-318 and Core 04 REQ-04-127, two earlier requirements whose trailers the inspector connection records changed. The source sentences on multi-row state changes in Appendices D and G are left as source. The maintainer approved these corrections with "Yes, accept them", as decision D-6 of `docs/handoffs/inspector-workflow-implementation-tracker.md`. No behavior, acceptance criterion, or document version changes. | Closure follow-on traceability and claims, which removes §F.7 |
| Editorial patch | 2026-12-03 | Appendix F navigation rows filled | Appendix F §F.4 gains 173 requirement rows and §F.5 gains 101 acceptance-criterion rows, so that every requirement declared in Core 00 through Core 05 and every acceptance criterion declared in Core 04 has a navigation row. A requirement row gives the requirement's nearest numbered section and copies its `Profiles` and `Verified by` trailers. A criterion row copies the criterion's `Verifies` line; for the seven criteria that have none (AC-536, AC-537, AC-538, AC-570, AC-571, AC-601 and AC-602) it lists the requirements whose trailers name the criterion. Ten requirements carry no complete trailer, and their rows say `not stated`: REQ-01-677 has no `Verified by` line, and REQ-01-685 through REQ-01-689 and REQ-04-163 through REQ-04-166 have neither line. No existing row changes. Navigation only: no behavior, acceptance criterion, or document version changes. The maintainer approved the fill with "Yes, fill them", as decision D-8 of `docs/handoffs/inspector-workflow-implementation-tracker.md`. | Editorial patch of 2026-12-03 (Appendix F navigation refreshed from the Core), which adds 25 requirement rows this fill did not read; Closure follow-on traceability and claims, which generates §F.4 to §F.6 |
| Editorial patch | 2026-12-03 | Appendix F navigation refreshed from the Core | Appendix F rows that disagreed with their Core source now copy it. In §F.4 and §F.7, 160 requirement rows take the requirement's `Profiles` and `Verified by` trailers; 14 of them change the profiles cell. In §F.5 and §F.7, 77 criterion rows take the criterion's `Verifies` line; the rows for AC-231 through AC-236 and PC-006 list the requirements tagged with the profile their selector names; the PC-002 row gains REQ-05-014. §F.6 is regenerated under the rule Core 04 §9.0 states: a profile row lists the requirements tagged `base` or with its profile, and the criteria of the Base manifest together with its own. A sentence in §F.6 states that rule. §F.4 gains 25 rows for requirements the earlier fill did not read, because they are declared with a titled header, with a dotted identifier, or only in a table row. Three §F.7 rows keep only the criteria the inspector connection records added (REQ-01-617, REQ-03-256 and REQ-03-258), and a sentence in §F.7 says so. Left unchanged: owner-section cells; rows whose Core source has no trailer or no `Verifies` line; nine criterion rows that write the same list in another notation. Where a requirement trailer and a criterion's `Verifies` line disagree, each row follows its own source, and the Core text is unchanged. Navigation only: no behavior, acceptance criterion, or document version changes. The maintainer approved the refresh with "Yes, refresh them", as decision D-9 of `docs/handoffs/inspector-workflow-implementation-tracker.md`. | Editorial patch of 2026-12-03 (AC-626 `Verifies` line), for the §F.7 row of AC-626; Closure follow-on traceability and claims, which generates §F.4 to §F.6 |
| Inspector connection closure, Base claim manifest | 2026-12-03 | Twenty inspector criteria added to the Base manifest; ten remain unlisted | Core 04 §9.0.1 required acceptance criteria gain AC-619 through AC-623, AC-628, AC-630 through AC-642, and AC-648. Appendix F §F.6 criteria cells are regenerated for the six profile rows. AC-624 through AC-627, AC-629, and AC-643 through AC-647 are in no manifest. The record is the "Yes, add them" paragraph of §1 above this ledger. | Inspector connection closure, claim manifest placement, for AC-624, AC-625, AC-626 and AC-629; Closure follow-on traceability and claims, which replaces the list with a criterion selector |
| Inspector connection closure, claim manifest placement | 2026-12-03 | Four held criteria placed; six remain unlisted | Core 04 §9.0.1 required acceptance criteria gain AC-624. Core 04 §9.0.2 additional acceptance criteria gain AC-625, AC-626, and AC-629. Appendix F §F.6 criteria cells are regenerated for the six profile rows. AC-627 and AC-643 through AC-647 are in no manifest. The record is the "Yes, split them" paragraph of §1 above this ledger. | Closure follow-on traceability and claims, which replaces the lists with criterion selectors |
| Editorial patch | 2026-12-03 | AC-626 names REQ-03-324 | The `Verifies` line of Core 04 AC-626 gains REQ-03-324. That requirement already names AC-626 in its trailer, and AC-626 tests two of its statements: imported-record provenance is reached only through the `committed_sources_for_record` entry, and dismissal leaves query, selected record, and scroll position unchanged. The Appendix F §F.7 row for AC-626 follows. No behavior, criterion statement, or document version changes. The maintainer approved the correction with "Yes, add it", recorded as feedback SF-8 of `docs/handoffs/inspector-workflow-implementation-tracker.md`. | Closure follow-on traceability and claims, which merges the line into the REQ-03-324 trailer and deletes it |
| Inspector connection clarifications | 2026-12-04 | Feedback SF-3 and SF-4 adopted | Core 01 REQ-01-615, the paragraph after the `disabled_when[]` condition tokens; Core 01 REQ-01-675, the sentences on related-note reads; Core 01 REQ-01-712, the Note exclusion sentence. No requirement, acceptance criterion, trailer, or document version changes. The record is the "Adopt both" paragraph of §1 above this ledger. | None |
| Closure follow-on traceability and claims | 2026-12-04 | Units T1 to T7 adopted, with Base and Import as the Network Flow Activity prerequisites | §5.2 first paragraph and REQ-00-064; every requirement trailer and every table statement in Core 00 through Core 05; Core 04 §9.0 with §9.0.7, AC-231 through AC-236, AC-627, AC-649 through AC-659, one `Claim:` line on every criterion, the removal of every `Verifies:` line, and the §9.4 criteria moved to §9.1B, §9.2, §9.16 and §9.17; Core 05 §5 and §5.1; Appendix F §F.3, generated §F.4 to §F.6, and §F.7 removed. Follow-ups of the same date: the §5.2 rule for table rows naming several requirements, and Testing Harness TH-HARNESS-REQ-608, the §4.3 `lint-markdown` row (command ID v3) and the TH-HARNESS-REQ-811 trailer. The record is the "Yes, T1 to T7" paragraph of §1 above this ledger and the paragraph after it. | None |
| Closure follow-on Network Flow major 11 | 2026-12-04 | Companions C-3 to C-7 adopted | Network Flow 11.0.0 (contract major 11) and its identifier corrections; Extensions 0.14.11; the §4.2 profile table; Core 01 REQ-01-267A; Core 04 AC-370, AC-568 and the complete incident portability amendment; Testing Harness TH-HARNESS-REQ-450, §12.2.10 and TH-HARNESS-AC-008. The record is the "Yes, adopt C3 to C7" paragraph of §1 above this ledger. | None |
| Closure follow-on custody fault and identifier patch | 2026-12-04 | Companions C-7a, C-7b, C-6a and C-4a adopted | Testing Harness §12.2.10 (the custody fault refreshes the Evidence grid projection row; which tests may persist a REQ-02-190 violation; the admitted values); Network Flow 11.0.1 (`target_table_schema_id` rows, NF-REQ-181); the §4.2 profile table; Extensions 0.14.11 EXT-REQ-170 and EXT-AC-064. The record is the "All four" paragraph of §1 above this ledger. | None |
| Closure follow-on Appendix E note | 2026-12-04 | Unit E1 adopted | Appendix E §E.1.6: what the closure follow-on remediation closed, and the six Reporting pairs of companion draft C-2 that wait for a Reporting amendment. Supporting material only: no requirement, acceptance criterion or document version changes. The record is the "Adopt it" paragraph of §1 above this ledger. | None |
| Reference Data amendment units | 2026-12-06 | Units U-1 to U-4 adopted as drafted; RP-REQ-202 and RP-AC-055 corrected the same day for the generic-profile lookup | Reference Pack 0.6.0: RP-REQ-019, RP-REQ-092, RP-REQ-180, RP-REQ-182, RP-REQ-200, RP-REQ-202, RP-REQ-205, RP-REQ-252, RP-REQ-284, RP-AC-055 and RP-AC-056. OpenTelemetry: the Reference Pack paragraphs of OTEL-REQ-060, the OTEL-REQ-078 table and OTEL-AC-026C. Core 01 REQ-01-714; Core 04 REQ-04-174, AC-660 and AC-661; the §4.2 profile table. Contract major 4 and pack contract v3 are unchanged. The record is the "Yes, all four" paragraph of §1 above this ledger. | Reference Data amendment units U-5 and U-6 |
| Reference Data amendment units U-5 and U-6 | 2026-12-06 | Units U-5 and U-6 adopted as drafted; the optional companion O-2 not adopted | Reference Pack 0.7.0: RP-REQ-182, new RP-REQ-285, RP-AC-057 and RP-AC-058; the §4.2 profile table. Contract major 4 and pack contract v3 are unchanged, and so are Core 04 REQ-04-028 and AC-427. The record is the "Adopt U-5 and U-6" paragraph of §1 above this ledger. | Reference Data amendment companion O-2 |
| Reference Data amendment unit U-7 | 2026-12-06 | Unit U-7 adopted as drafted; the optional companion O-2 still not adopted | Core 04 REQ-04-153: the runtime access class `table_read_insert_update`. No table is assigned to it, and no Recovery class, requirement identifier or acceptance criterion changes. The record is the "Adopt U-7" paragraph of §1 above this ledger. | Recovery access classes, for the Recovery class list |
| Reference Data amendment companion O-2 | 2026-12-06 | Companion O-2 of unit U-6 adopted as drafted | Core 04 REQ-04-028: the matrix row "Invoke `operator reference-pack import` when `reference_pack` is claimed". Core 04 AC-427: the audit clause names the Reference Pack operator import beside the recovery CLI. No authorization, requirement identifier, acceptance-criterion identifier or subsystem version changes. The record is the "I approve O-2" paragraph of §1 above this ledger. | None |
| Editorial patch | 2026-12-07 | Recovery catalog identity restated | Core 01 REQ-01-647 names `cartulary.recovery_state_catalog.v3` in place of its retired v2 predecessor. The Recovery amendment adopted with "Generic reference packs and independence" had already made v3 the current catalog and retired v2, and Core 04 "Generic Reference Pack coordinated amendment — 2026-11-08" rejects a predecessor catalog digest during transfer preflight. No behavior, requirement identifier, acceptance criterion, trailer or document version changes. The maintainer approved the correction with "Yes, adopt SA-1", recorded as unit SA-1 of `docs/handoffs/recovery-module-refactor-tracker.md`. | None |
| Editorial patch | 2026-12-07 | Restore format qualifier removed | The second paragraph of Core 01 REQ-01-575 begins "Recovery restores only `authoritative_required` units" in place of "For vNext backups, Recovery restores only `authoritative_required` units". "vNext" named the format that was next during the transition to frozen catalogs. The same paragraph allows one current format and forbids a legacy decoder, format converter or dual writer, so the qualifier restricted nothing. No behavior, requirement identifier, acceptance criterion, trailer or document version changes. The maintainer approved the correction with "Adopt SA-2", recorded as unit SA-2 of `docs/handoffs/recovery-module-refactor-tracker.md`. | None |
| Workbook incident-authority uncertainty | 2026-12-07 | Units IA-1 to IA-3 adopted as drafted | Core 03 REQ-03-100: the incident-authority uncertainty paragraph and AC-662 in its trailer. Core 04 AC-662 with a Base claim. Design 0.7.5: the §10.8 `incident_authorization_uncertain` row, its restatement and restoration rule, and two §14.2 rows. Appendix F navigation. No requirement identifier, other acceptance criterion or subsystem version changes. The record is the "Adopt all three" paragraph of §1 above this ledger. | Workbook incident-authority footer status |
| Workbook incident-authority footer status | 2026-12-07 | Unit IA-4 adopted as drafted | Design 0.7.6: the first §10.1 secondary-message row, the renumbered rows, the contract paragraph after the table and the §16.7 closing note. No requirement identifier, acceptance criterion or subsystem version changes. The record is the "Adopt IA-4" paragraph of §1 above this ledger. | None |
| Workbook refused-connection observation | 2026-12-07 | Unit IA-5 adopted as drafted | Core 03 REQ-03-299b after REQ-03-299a, with AC-663 in its trailer. Core 04 AC-663 with a Base claim. Appendix F navigation. No other requirement identifier, acceptance criterion or subsystem version changes. The record is the "Adopt IA-5" paragraph of §1 above this ledger. | None |
| Editorial patch | 2026-12-08 | Recovery generation reference | Core 01 REQ-01-689 and Core 04 AC-657 now identify the current Recovery generation as the one named in Core 04 "Generic Reference Pack coordinated amendment — 2026-11-08", instead of restating the identifier that was current when "Complete incident portability" was adopted. The Recovery generation registry moved past that identifier on 2026-11-06. Core 04 has named the later current generation since the 2026-11-08 amendment; its 2026-11-14 restatement as `recovery.revision_history_order.v5` has no ledger row of its own. The current generation carries the content REQ-01-689 requires: committed-source records and blobs, and Network Flow state 7. No behavior, requirement identifier, acceptance criterion, trailer or document version changes. The maintainer approved the correction with "Yes, adopt SA-3", recorded as unit SA-3 of `docs/handoffs/recovery-module-refactor-tracker.md`. | None |
| Import discovery-output ceilings | 2026-12-08 | Units A and B of REQ-04-175 adopted as drafted | Core 04 REQ-04-175, the REQ-04-079 keys `limits.imports.max_units_per_session` and `limits.imports.max_discovered_cells_per_session`, and AC-664 and AC-665 with Import claims. Core 01 REQ-01-475 and the REQ-01-238 `import_source_rejected` reasons `import_units_exceeded` and `import_discovered_cells_exceeded`. Appendix F navigation. No other requirement identifier, acceptance criterion or subsystem version changes. The record is the "Adopt both units" paragraph of §1 above this ledger. | None |
| Network Flow 400,000-row exports | 2026-12-08 | Network Flow 11.1.0 and the Core 04 CSV source-byte default adopted | Network Flow 11.1.0: the status paragraph, the Table 1-A change class, the Table 20-A defaults of `network_flow.max_rows_per_csv`, `network_flow.max_accepted_rows_per_table` and `network_flow.max_contributing_rows_per_graph`, NF-REQ-171a and NF-REQ-181. Core 04 REQ-04-079 (`limits.imports.max_csv_source_bytes`) and AC-323. The §4.2 profile table and Extensions EXT-REQ-170 name 11.1.0; Extensions stays at 0.14.11. No contract major, state, requirement or acceptance-criterion identifier changes. The record is the "Rows, bytes, streaming" paragraph of §1 above this ledger. | None |
| Network Flow unmapped storage | 2026-12-08 | Network Flow 11.2.0 adopted | Network Flow 11.2.0: the status paragraph, the Table 1-A storage-only change class, NF-REQ-106a, Table 25-A (`tables.unmapped_source_columns`; `rows.unmapped_values` replaces `rows.unmapped_raw`), NF-REQ-184 (`postgres_rows.v4`) and NF-REQ-181. The §4.2 profile table and Extensions EXT-REQ-170 name 11.2.0; Extensions stays at 0.14.11. Backups written under `postgres_rows.v3` are not restorable. No contract major, state, row object, digest, requirement or acceptance-criterion identifier changes. The record is the "Optimize, then remeasure" paragraph of §1 above this ledger. | None |
| Recovery transfer reference count | 2026-12-09 | Unit SA-4 adopted as drafted | Core 01 REQ-01-678: the portable transfer manifest is bounded to 16 MiB, without the 4096 artifact-reference count. AC-538 is unchanged. No requirement identifier, acceptance criterion, trailer, transfer format or document version changes. The record is the "Adopt SA-4" paragraph of §1 above this ledger. | None |
| Recovery backup disposal | 2026-12-09 | Unit SA-5 adopted as inserted | Core 01 REQ-01-573 (`retained_until` is the earliest disposal time; the `operator backup prune` algorithm; trailer gains AC-428), REQ-01-593 (eighth command and its timeout), REQ-01-594 (operation token and phases), REQ-01-595 (`backup_prune_failed`; `selected_backup_not_retained` reports a disposed set), REQ-01-596 (candidate ID in the admission record; retention leaves the fallback rule; prune SHOULD follow create) and REQ-01-678 (retention leaves export selection). Core 04 REQ-04-113 (both operation lists; disposal under the exclusion boundary) and AC-428 (eight commands; prune clauses). Appendix F rows for REQ-01-573 and AC-428. No requirement or acceptance-criterion identifier or document version changes. The record is the "Adopt all three" paragraph of §1 above this ledger. | Recovery operation scratch, for REQ-01-573 step 3; Recovery backup candidate register, for REQ-01-596 step 2, REQ-01-573 step 3 and AC-428; Recovery verification evidence, for REQ-01-573 step 3 and the REQ-01-593 command table |
| Managed backup storage | 2026-12-09 | Unit SA-6 adopted as inserted | Core 04 REQ-04-108: envelope encryption for every backup-storage realization; the `managed_service` binding resolves `CARTULARY_S3_<REF>_*` in Recovery commands only, differs from `roots.object_storage` by reference, endpoint and bucket, and access key ID, holds only artifacts and extracts, and fails a capture over its per-object bound before publication. No requirement or acceptance-criterion identifier or document version changes. The record is the "Adopt all three" paragraph of §1 above this ledger. | None |
| Recovery target-local state | 2026-12-09 | Unit SA-7 adopted as inserted | Core 01 REQ-01-679 (portable journal in Recovery-owned recovery metadata of the target database; completion and audit derivative in one transaction) and REQ-01-647 (marker table and portable journal catalogued like `recovery_target_state`). Core 04 REQ-04-113 (marker in the target database; scratch under `roots.temporary_work`; portable publication in one transaction) and REQ-04-168. No requirement or acceptance-criterion identifier or document version changes. The record is the "Adopt all three" paragraph of §1 above this ledger. | Recovery operation scratch, for the REQ-04-113 scratch sentence |
| Recovery access classes | 2026-12-09 | Unit SA-8 adopted as inserted | Core 04 REQ-04-153: the Recovery access classes `table_read_update` (`SELECT`, `UPDATE`; a seeded Recovery-owned `recovery_metadata` singleton that capture and restore exclude) and `table_append_only` (`SELECT`, `INSERT`; a Recovery-owned `recovery_metadata` journal that capture and restore exclude). No runtime class, requirement or acceptance-criterion identifier, or document version changes. The record is the "Adopt SA-8" paragraph of §1 above this ledger. | None |
| Recovery operation scratch | 2026-12-09 | Unit SA-9 adopted as inserted | Core 04 REQ-04-113 (operation scratch, including captured portable input and plaintext read spools, uses unnamed private files on the operation's deployment `roots.temporary_work`; no operation leaves scratch for another to remove) and Core 01 REQ-01-573 (prune step 3 no longer removes Recovery scratch directories). No requirement or acceptance-criterion identifier, or document version changes. The record is the "Adopt SA-9" paragraph of §1 above this ledger. | None |
| Recovery backup candidate register | 2026-12-09 | Unit SA-10 adopted as inserted | Core 01 REQ-01-596 (step 2 records the candidate in the admission record and the backup candidate register in one transaction; the register is Recovery-owned recovery metadata, rows only appended, that capture excludes and restore and restore-verification reset never read or write) and REQ-01-573 (step 3 proves ownership of a leftover by that register). Core 04 AC-428 (prune removes only leftovers its own register records). No requirement or acceptance-criterion identifier, or document version changes. The record is the "Adopt SA-10" paragraph of §1 above this ledger. | Recovery verification evidence, for REQ-01-573 step 3 |
| Recovery atomic admission | 2026-12-10 | Unit SA-11 adopted as inserted | Core 04 REQ-04-113 (admission is atomic per operation ID: the decision on prior journal evidence and the admission record are one serialized step, with or without the exclusion boundary; at most one terminal record per operation ID, operation and attempt; the serialization is not the exclusion boundary) and Core 01 REQ-01-595 (the no-due evidence is identified by the operation ID alone, and each selected verification by its attempt ID under that operation ID). Both parts are additive. No requirement or acceptance-criterion identifier, or document version changes. The record is the "Yes, SA-11" paragraph of §1 above this ledger. | None |
| Recovery verification evidence | 2026-12-10 | Unit SA-12 adopted as inserted | Core 01 REQ-01-578 (a stored `cartulary.restore_verification.v5` artifact is evidence only while the deployment's restore-verification state records a run with its `verification_attempt_id` and result for the same `backup_set`; an artifact with no such run is a leftover that is not reported in `artifact_refs`, that an admitted attempt may replace when it carries the attempt's own ID, and that prune removes), REQ-01-573 (step 3 removes leftovers only under a `backup_set_id` the backup candidate register holds: every artifact when no published set names it, and otherwise each restore-verification artifact whose attempt no run records) and REQ-01-593 (the `operator backup prune` row names unrecorded leftovers). The REQ-01-578 part is additive. No requirement or acceptance-criterion identifier, or document version changes. The record is the "Yes, SA-12" paragraph of §1 above this ledger. | Recovery prune leftovers and verification key, for REQ-01-573 step 3 |
| Import unit-commit recovery on a later attempt | 2026-12-10 | Units IMP-1 and IMP-2 adopted as inserted | Core 01 REQ-01-620c: the trailer gains AC-467, and the recovery sentence names a later attempt of the same apply job, whatever ended the earlier one, in place of a crash. Core 04 AC-467: its last clause follows, and adds that the finalizer repeats no owner mutation. Appendix F: the REQ-01-620c and AC-467 rows. No requirement or acceptance-criterion identifier, or document version changes. The record is the 2026-12-10 "Adopt both" paragraph of §1 above this ledger. | None |
| Recovery latest selection | 2026-12-10 | Unit SA-13 adopted as inserted | Core 01 REQ-01-595 (`restore_latest` and `restore_verify_latest` acquire the deployment recovery-operation exclusion boundary before latest-backup selection and hold it for the rest of the operation; `restore_latest` compares `--confirm-backup-set-id` under the same hold; `backup_inspect_latest` selects without the boundary). The part is additive. No requirement or acceptance-criterion identifier, or document version changes. The record is the "Yes, SA-13" paragraph of §1 above this ledger. | None |
| PostgreSQL database default collation | 2026-12-10 | Units PG-1, PG-2 and PG-3 adopted as drafted | Core 04 REQ-04-153: cluster creation requires the builtin `C.UTF-8` database default collation, and a PostgreSQL 18.6 data directory with another database default collation is unsupported; the closed resolver failure list gains `postgres_database_collation_mismatch` as item 11, with `postgres_admission_failed` as item 12; every newly created or recycled physical connection verifies the collation. Testing Harness §2.1 (the disposable PostgreSQL migration capability), §4.3 (the `postgres-baseline-reset` row), §13.2.1 and TH-HARNESS-AC-095. No requirement or acceptance-criterion identifier, or document version changes. The record is the 2026-12-10 "Adopt all three" paragraph of §1 above this ledger. | None |
| Recovery prune leftovers and verification key | 2026-12-10 | Unit SA-14 adopted as inserted | Core 01 REQ-01-573 (step 3 removes, under a published set that the backup candidate register holds, every restore-verification artifact that is not restore-verification evidence under REQ-01-578; a leftover that cannot be listed or removed does not prevent steps 4 and 5, and the operation then fails with `backup_prune_failed` and `artifact_sweep_failed`) and REQ-01-578 (the artifact's storage key names its `verification_attempt_id` and its result). The step 3 part replaces words that "Recovery verification evidence" adopted; the rest is additive. No requirement or acceptance-criterion identifier, or document version changes. The record is the "Adopt SA-14 (Recommended)" paragraph of §1 above this ledger. | None |
| Recovery deployment-local journal | 2026-12-10 | Unit SA-15 adopted as inserted | Core 01 REQ-01-596 (the operator recovery journal is Recovery-owned recovery metadata, rows only appended, that capture excludes and restore and restore-verification reset never read or write) and Core 04 REQ-04-113 (the journal is deployment-local; a restored deployment starts with no journal rows; the Recovery role holds only `SELECT` and `INSERT` on it, `table_append_only`). Both parts are additive. No requirement or acceptance-criterion identifier, or document version changes. The record is the "Adopt SA-15 (Recommended)" paragraph of §1 above this ledger. | None |
| Recovery canonical bytes | 2026-12-10 | Unit SA-16 adopted as inserted | Core 01 REQ-01-648 (backup-set documents and digest preimages use `extension_registry_canonical_json_v1` with its final LF; snapshot unit row lines follow its member-order, string and whitespace rules with exact PostgreSQL numbers; deployment-local Recovery records use RFC 8785). The part is additive. No requirement or acceptance-criterion identifier, or document version changes. The record is the "Adopt SA-16 (Recommended)" paragraph of §1 above this ledger. | None |
| Recovery operator telemetry | 2026-12-10 | Unit OT-1 adopted as drafted | OpenTelemetry Instrumentation NLSpec: the OTEL-REQ-010 SDK term and the OTEL-REQ-019 telemetry bootstrap row (the operator process for Recovery commands), the OTEL-REQ-019 Recovery operator commands row, the OTEL-REQ-020 scope `cartulary.recovery`, the OTEL-REQ-042 phase, operation and error-code rows, the OTEL-REQ-143 class `target_release_failed`, the Recovery paragraphs of OTEL-REQ-060, the OTEL-REQ-078 row `cartulary.recovery.operation.duration`, the §12.7 operator lifecycle paragraph and OTEL-AC-026D. No requirement identifier changes. The record is the "Adopt OT-1 (Recommended)" paragraph of §1 above this ledger. | Recovery operator error classes, for the Recovery span paragraph of OTEL-REQ-060, the OTEL-REQ-143 `target_release_failed` scope and OTEL-AC-026D |
| Recovery operator error classes | 2026-12-10 | Unit OT-3 adopted as drafted | OpenTelemetry Instrumentation NLSpec: OTEL-REQ-141 (a Core 01 REQ-01-595 Recovery operator code as a third `cartulary.error_code` source, only on a Recovery span), OTEL-REQ-153 (new: each REQ-01-595 code maps to exactly one existing `cartulary.error_class`), the Recovery span paragraph of OTEL-REQ-060 (a `rejected`, `conflict`, `timeout` or `failed` span carries the code, its class and `error.type`; a `success` or `canceled` span carries none of them; the last phase span ends with the operation's result; `target_release_failed` only on a `success` or `canceled` operation span), the OTEL-REQ-143 `target_release_failed` scope and OTEL-AC-026D. The paragraph, the scope cell and OTEL-AC-026D replace words that "Recovery operator telemetry" adopted; the rest is additive. OTEL-REQ-153 is new. The record is the "Adopt OT-3 (Recommended)" paragraph of §1 above this ledger. | None |
| Residual gap contracts | 2026-12-11 | Units RG-1, RG-2 and RG-3 adopted as drafted | Testing Harness TH-HARNESS-REQ-606 (policy v2 with documentation-maintenance roots), TH-HARNESS-REQ-607 (one repository-relative documentation classifier; containing directories never classified), TH-HARNESS-REQ-275 and the schema attachment table (v2; v1 retired with no reader) and TH-HARNESS-AC-067. Core 04 REQ-04-176 (new: one closed standard-error line from `cmd/migrate` on failure) and AC-666; REQ-04-167 (the `cartulary.package_operation_result.v2` line, its closed reason and per-operation gate sets), the paragraph after AC-602 (every failed operation identifies its gate and reason) and AC-667. Appendix F navigation. REQ-04-176, AC-666 and AC-667 are new; no other requirement or acceptance-criterion identifier, or document version changes. The record is the 2026-12-11 "Adopt all three" paragraph of §1 above this ledger. | None |
| Object-store initialization failure line | 2026-12-11 | Unit RG-4 adopted as drafted | Core 01 REQ-01-656 (one standard-error line, the reason code, on a failure after the arguments are accepted); Core 04 AC-536 (matching clause) and the reason sentence of REQ-04-167 (that line is a package step's reason source). No requirement or acceptance-criterion identifier, or document version changes. The record is the 2026-12-11 RG-4 paragraph of §1 above this ledger. | None |
| Reversible change sets and JSON request bodies | 2026-12-12 | G-14 and G-15 adopted | Core 01 REQ-01-715 (new: one duplicate-free JSON object per JSON request body, before the operation's processing and any idempotency lookup, failing with the operation's declared malformed-body codes) and Core 04 AC-671. Core 02 REQ-02-275 to REQ-02-277 (new: reversible change sets, the interactive rollback envelope, and the safety ceiling with rollback exempt). Core 01 `reversible_change_set_limit_exceeded` in the §3.3.6.1 registry and Table 3.3.5-A, and as a reason in the `merge_precondition_failed` and `incident_bundle_import_rejected` registries and REQ-01-486, with the REQ-01-238 and REQ-01-486 trailers. Core 04 AC-668 and AC-669 with Base claims and AC-670 with an Incident Portability claim. Appendix F navigation. No other requirement or acceptance-criterion identifier, or document version changes. The record is the 2026-12-12 "Adopt both" paragraph of §1 above this ledger. | View-query request bodies (2026-12-12), for the REQ-01-715 view-query clause; Malformed-body failure classes (2026-12-12), for the REQ-01-715 reason clauses and AC-671; Ceiling error-code telemetry class (2026-12-13), for the OTEL-REQ-142 class of `reversible_change_set_limit_exceeded`; AC-668 rendered envelope rollback predicates (2026-12-13), for the AC-668 measurement binding |
| View-query request bodies | 2026-12-12 | Unit VQ-1 adopted | Core 01 `request_not_object` in the §3.3.6.2 `invalid_view_query` family and as the first row of Table 3.3.4.1-B; the view-query clause of REQ-01-715 (an empty or whitespace-only body is `{}`; any other body follows REQ-01-715 with `invalid_view_query` and `request_not_object`). No requirement or acceptance-criterion identifier, trailer, or document version changes. The record is the 2026-12-12 "Adopt VQ-1" paragraph of §1 above this ledger. | None |
| Malformed-body failure classes | 2026-12-12 | Unit MB-1 adopted | Core 01 REQ-01-715 (four malformed-body failure classes, read-order precedence, at most one reason code per class, a reason an adopted NLSpec fixes for a class, declared further `error.details` members) and `duplicate_object_member` in the §3.3.6.2 `invalid_snapshot_request` and `invalid_release_request` families; Core 04 AC-671 (the reason code declared for each failure class). No requirement or acceptance-criterion identifier, trailer, or document version changes. The record is the 2026-12-12 "Adopt MB-1" paragraph of §1 above this ledger. | None |
| Ceiling error-code telemetry class | 2026-12-13 | Error-class mapping adopted | OpenTelemetry Instrumentation NLSpec OTEL-REQ-142 (`reversible_change_set_limit_exceeded` in the `lifecycle_conflict` row). No requirement identifier changes. The record is the 2026-12-13 "lifecycle_conflict (Recommended)" paragraph of §1 above this ledger. | None |
| AC-668 rendered envelope rollback predicates | 2026-12-13 | Unit E-1 adopted | Core 04 REQ-04-158 (the predicates `perf.timeline_paste_envelope_rollback.rendered.v1`, `perf.host_paste_envelope_rollback.rendered.v1` and `perf.entity_merge_envelope_rollback.rendered.v1` bound to AC-668, their envelope rollback workloads, and AC-668 in the trailer); Core 05 REQ-05-011 (AC-668 in the list of timed criteria). Appendix F navigation. No requirement or acceptance-criterion identifier, or document version changes. The record is the 2026-12-13 "Adopt E-1" paragraph of §1 above this ledger. | Envelope preparation pastes (2026-12-13), for the Host and Identity preparation pastes of the envelope rollback workloads; Reversible Mention creation (2026-12-13), which lets the Timeline paste workload remove its pasted members |
| Envelope preparation pastes | 2026-12-13 | Unit E-2 adopted | Core 04 REQ-04-158 (the Hosts and Identities preparation pastes of the envelope rollback workloads exact-match existing records by `host.hostname` or `identity.upn`, and the merge workload creates its survivor and loser with two pastes). No requirement or acceptance-criterion identifier, predicate, trailer or document version changes. The record is the 2026-12-13 "Adopt E-2 (Recommended)" paragraph of §1 above this ledger. | Display names under host and identity reuse (2026-12-13), which keeps the matched records' names and default order |
| Display names under host and identity reuse | 2026-12-13 | Unit E-3 adopted | Core 02 REQ-02-061 (reuse of a host or identity changes its display name only when the request supplies one; a derived display name applies only to a created record). No requirement or acceptance-criterion identifier, trailer or document version changes. The record is the 2026-12-13 "Adopt E-3 (Recommended)" paragraph of §1 above this ledger. | None |
| Reversible Mention creation | 2026-12-13 | Unit E-4 adopted | Core 02 Mention history (a write that creates a Mention in a reversible change set records a `create` mutation whose inverse deletes the Mention; reversal fails with `dependent_later_changes` while a Host or Identity names the Mention as its seed). No requirement or acceptance-criterion identifier, trailer or document version changes. The record is the 2026-12-13 "Adopt E-4 (Recommended)" paragraph of §1 above this ledger. | None |

## 2. Precedence

The order of authority is:

1. future Cartulary NLSpecs derived from this core, once adopted,
2. this normative core,
3. non-normative appendices,
4. the exploratory source artifact.

If two normative core documents appear to conflict, the apparent contradiction is a corpus defect to be repaired. Overlapping contract families resolve through the primary owner identified in §5.1 rather than through later document numbering.

When the normative core and an appendix differ, the normative core governs.

## 3. Normative language

**REQ-00-001**
The key words **MUST**, **MUST NOT**, **SHOULD**, **SHOULD NOT**, and **MAY** are normative.
Profiles: base
Verified by: profile gate

**REQ-00-002**
- **MUST / MUST NOT** indicates a conformance requirement.
- **SHOULD / SHOULD NOT** indicates a strong default whose exceptions must remain compatible with the rest of this core.
- **MAY** indicates an optional behavior whose omission semantics are explicit.
Profiles: base
Verified by: profile gate

## 4. Conformance model

### 4.1 Base profile

**REQ-00-003**
An implementation that claims **Cartulary Base Profile** conformance MUST satisfy all requirements in:

- Core 00,
- Core 01,
- Core 02,
- Core 03,
- the Base Profile criteria in Core 04.
Profiles: base
Verified by: profile gate

The Base Profile covers the workbook-first incident workspace, record model, mention resolution, evidence attachment, collaboration, revision history, rollback, local authentication, deployment baseline, and the built-in/system views defined by this core.

Implementation conformance and claim publication are separate. An implementation MAY conform to the Base Profile and any claimed extension profiles without making any public timed or fixture-sensitive claim. Claim-bearing benchmark publication is governed by Core 05.

### 4.2 Extension profiles

The source artifact mixes current-state requirements with roadmap language in several areas. To preserve all source information without forcing contradictory scope into a single profile, this core defines optional extension profiles.

An implementation MAY additionally claim any of the following extension profiles:

- **Import Extension Profile** for file-based structured import beyond clipboard paste, including bounded CSV and XLSX onboarding.
- **Snapshot and Reporting Extension Profile** for immutable incident snapshots, report-composition authoring inputs, and self-contained report or presentation outputs.
- **Incident Portability Extension Profile** for full-fidelity administrative whole-incident export/import between trusted Cartulary deployments.
- **Reference Pack Extension Profile** for offline authenticated import, immutable pack selection, verification, refresh, removal, and exact-set enrichment. Required release-bound Base registries initialize independently of this optional administration profile.
- **Enterprise Authentication Extension Profile** for OIDC and SAML provider integration.
- **Network Flow Activity Extension Profile** for incident-scoped Network Analysis tables, flow-row query, graph composition, and explicit indicator-link initiation.

**REQ-00-064**
The **Network Flow Activity Extension Profile**, identified by the stable
`profile_id='network_flow_activity'`, is a claimable current extension profile
only through `docs/network-flow-activity-nlspec.md` while that document is
marked `status: adopted/current` by the repository document-status process. A
deployment that does not claim the profile MUST continue to enumerate the
reserved identity as unclaimed and MUST NOT expose Network Flow routes or a
Network Analysis workspace. A deployment that claims the profile MUST satisfy
the Network Flow Activity NLSpec, the owner interfaces imported from Core 01
through Core 04, the adopted Graph Projection NLSpec, and the adopted Testing
Harness evidence boundary for that extension. Its Core claim manifest is Core
04 §9.0.7, which also requires the claim of NF-REQ-179. This profile does not
add Base Profile behavior, Base Profile workbook surfaces, Core record
families, Core saved views, or any whole-incident purge claim.
Profiles: base
Verified by: profile gate

**REQ-00-065**
Core 00 owns profile recognition. Human adoption records identify coordinated owner revisions; executable Extensions inputs contain only typed operational facts under Extensions §1.1.

With `docs/extension-subsystem-nlspec.md` and every companion named by its coordinated-adoption gates adopted/current together, Core 00 recognizes exactly the six current profile identities listed below and is the sole authority for their claimability, current contract major, primary owner, and runtime dependencies. Generated descriptors, packaged code, route presence, deployment configuration, tests, and prose MUST NOT add, remove, recognize, retire, or reclassify a profile.

| `profile_id` | `claimable` | Current contract major | Primary owner | Exact runtime dependencies |
| --- | --- | ---: | --- | --- |
| `enterprise_authentication` | `true` | `1` | Enterprise Authentication owner sections in Core 01/Core 04 | `[]` |
| `import` | `true` | `1` | Import owner sections in Core 01 | `[]` |
| `incident_portability` | `true` | `1` | Incident Portability owner sections in Core 01 | `[]` |
| `network_flow_activity` | `true` | `11` | `docs/network-flow-activity-nlspec.md` version `11.2.0` | exactly `import@1` |
| `reference_pack` | `true` | `4` | Reference Pack owner sections in Core 01, specialized by the coordinated Reference Pack NLSpec, version `0.7.0` | `[]` |
| `snapshot_reporting` | `true` | `1` | adopted Reporting and Report Composition owner documents | `[]` |

The Reference Pack major-4 row is the coordinated generic pre-production cutover amendment and matches `contracts/extensions/fragments/core00.recognition.json`. The subsystem boundary in `docs/reference-pack-subsystem-nlspec.md` owns format, trust, profiles, immutable sets and consumer semantics; Core retains recognition, public transport, common Jobs and the other outer owner boundaries. The subsystem NLSpec is adopted/current at 0.7.0 within those boundaries; 0.6.0 and 0.7.0 amend the 0.5.0 generic cutover without changing the major. Adoption establishes requirements, not implementation readiness or a production profile-conformance claim; its execution and publication conditions remain explicit in that document. A second implementation or recreation/interchangeability report is not a pre-production acceptance prerequisite.

Primary-owner references in this table are human navigation and adoption evidence. Executable dependency declarations MUST identify only imported typed schemas, algorithms, and artifacts with real executable resolvers, as required by Extensions §1.1. They MUST NOT bind document versions, document digests, owner-document manifests, or requirement-accounting metadata. Tests, generators of product contracts, runtime metadata and release evidence MUST NOT read, stat, hash or otherwise depend on Markdown. The explicit offline upstream-data producer exception in the Entra v2 adoption applies. Capability facts are prohibited in Extensions contract major `2`; every required capability array is present and empty, and attempted activation fails with `extension_capability_not_supported`. A structurally valid nonempty capability array is an activation attempt even when it contains an unknown future string; callers MUST NOT receive a token-specific classification or have any supplied token echoed. Structural array or member-type failures remain request or manifest validation failures. This requirement is current through the atomic Extensions companion adoption; no pre-adoption recognition or capability contract remains current.
Profiles: base
Verified by: EXT-AC-145..EXT-AC-146, EXT-AC-157

**REQ-00-066**
Core 01 is the primary owner for generic Import Extension Profile orchestration: upload and source
integrity, sessions and units, mapping approval storage, target selection, the generated target
registry, common authorization, idempotency, cancellation, durable unit outcomes, session/job
finalization, and the internal analytical-facade binding shape. Each adopted analytical target
NLSpec is the exclusive owner of the exact mapping, preview, apply, result, diagnostic, error, and
resource-mutation schemas referenced by its binding. Core MUST NOT duplicate those exact target
member lists, and a target owner MUST NOT redefine Core import lifecycle or job behavior.
View-schema import targets remain owned by their source-owner create facades.
Profiles: import, network_flow_activity
Verified by: AC-264A, AC-464, AC-465, NF-AC-106

**REQ-00-004**
If an implementation claims an extension profile, it MUST satisfy the matching profile-specific requirements and acceptance criteria in Core 01 through Core 04.
Profiles: import, snapshot_reporting, incident_portability, reference_pack, enterprise_authentication, network_flow_activity
Verified by: NF-AC-106

For the Snapshot and Reporting Extension Profile, Core 00 adopts `docs/reporting-subsystem-nlspec.md` as the Reporting render/export authority and `docs/report-composition-nlspec.md` as the report-composition authoring authority when those documents are marked adopted/current by the repository document-status process. If either required NLSpec is absent, not adopted, or marked blocked for a claimed behavior, the affected external-release or report-composition conformance claim MUST fail closed; implementations MAY expose internal experimental behavior only when public validation reports the missing owner dependency explicitly.

An adopted subsystem revision remains authoritative while its working document
contains a proposed successor only when a human-reviewed adoption record names
the adopted version, immutable repository commit and document path, applicable
behavior scope, and satisfied companion dependencies. `adopted_base_version`
alone does not satisfy an owner dependency. A proposed revision neither replaces
the adopted text nor excuses a conflict with it. Claims about changed behavior
remain blocked until coordinated adoption of the successor and its required
companions. A missing, contradictory, or incomplete adoption record fails the
affected claim closed. These are human document-review obligations: executable
contracts, generators, tests, runtime admission, and release evidence MUST NOT
read, stat, hash, or otherwise consume documents or adoption records.

### 4.3 Unsupported future areas

The source artifact mentions several future areas without defining enough detail for current conformance, including restricted evidence visibility beyond the incident-scoped workspace model, promotion of `hypothesis` to a first-class record type, generalized workflow engines beyond the bounded analyst-work coordination and lifecycle model defined in this core, duplicate-resolution suggestions, cross-incident analytics, and presentation automation beyond the bounded snapshot and reporting controls defined in this core. These areas are reserved for future specification work and are non-conformant claims unless later NLSpecs define them.

This reservation also includes local-account WebAuthn or passkey support, including registration, assertion, credential enumeration, credential revocation or reset, and recovery semantics. Such support is non-conformant in the current profile unless later NLSpecs define it.

Incident archive, incident hard deletion, incident soft deletion, incident purge, and any equivalent incident-removal lifecycle are also future-only areas. The current profile defines only `active` and `closed` incident lifecycle states plus close and reopen actions; removal, retention, tombstone, or purge semantics for whole incidents MUST NOT be claimed unless a later NLSpec defines them.

The Network Flow Activity boundary does not narrow this reservation. Its
claimable v1 revision defines terminal soft delete for its own analytical
tables, but it MUST NOT claim whole-incident removal or install a private
incident-purge lifecycle. A future generic incident-removal profile may define a
cascade participant for Network Flow after that owner boundary exists.

## 5. Document map

- **Core 01** defines authoritative system topology, storage boundaries, view contracts, public success/error envelope registries, projections, portability, failure handling, and background-job behavior.
- **Core 02** defines authoritative record types, identifiers, mention/entity semantics, canonical closed vocabularies, provenance, deduplication, merge rules, schema invariants, and history mechanics.
- **Core 03** defines authoritative workbook interactions, collaboration semantics, workflow contracts, auto-resolution policy, grouping behavior, and write-back rules.
- **Core 04** defines authoritative security, deployment, trust boundaries, and acceptance criteria.
- **Core 05** defines authoritative claim publication and benchmark reproducibility for public timed or fixture-sensitive claims. It is normative companion material and is not part of Base Profile or extension-profile implementation conformance.

Adopted subsystem NLSpecs derived from this core MAY define bounded implementation-conformance requirements for their named subsystem only. Each adopted subsystem NLSpec MUST state its scope, non-goals, owner interactions, and whether it adds deployment-configuration keys. An adopted telemetry NLSpec owns telemetry generation, telemetry configuration, telemetry export, resource identity, privacy, and telemetry verification only. An adopted graph-projection NLSpec owns graph-oriented projection input, output, lifecycle, validation, identity, and consumer-query behavior only. Adopted subsystem NLSpecs do not redefine Core 00 through Core 04 product behavior or Core 05 claim-publication behavior unless a later Core revision explicitly says so.

`docs/network-flow-activity-nlspec.md` is `status: adopted/current` and owns
only its analytical table, immutable flow row, graph-adapter, indicator-binding,
and Network Analysis workspace semantics inside the owner interfaces provided
by Core 01 through Core 04. It must not promote flow tables or rows into Core
records, `view_schema` resources, saved views, or Base Profile workbook
surfaces.

`docs/domain.md` is a first-class domain vocabulary and concept-reference document for repository terminology and owner-section navigation. It does not replace Core 00 through Core 05, appendices, or owner sections, and it does not add implementation-conformance behavior. If `docs/domain.md` and an owner section differ, the owner section governs and the difference is documentation drift.

### 5.1 Contract-owner matrix

**REQ-00-005**
A contract family that appears in more than one normative core document MUST have one primary owner section. Non-owner sections MAY restate the owner only to declare local consequences, UI affordances, storage realization, or conformance checks. Owner-owned create-time behavior includes, at minimum, minimum semantic create signal, zero-field-create eligibility, create-time writeability, omitted-member defaults, create-time omitted-versus-`null` behavior, and server-managed initial values. Core 04 acceptance criteria MAY repeat owner-held create-time behavior only to verify it. Outside the owner section, and outside such Core 04 verification text, non-owner sections MUST NOT define or restate those owner-owned create-time behaviors as independent normative behavior. When a non-owner restatement and the owner differ, the owner governs and the restatement is editorial drift that MUST be repaired.
Profiles: base
Verified by: profile gate

**REQ-00-067**
The authoritative current record envelope and retained record history are
distinct ownership concerns. Core 02 §3 owns record-envelope meaning and the
closed current-profile record-type registry. Core 01 owns the internal
current-envelope boundary, physical-relation ownership, transaction
direction, and Incident Portability row contract. Core 02 owns history
meaning; Core 01 owns public history, delete, restore, and rollback routes; and
the internal Revisions concern owns change-set, mutation-entry,
record-revision, rollback, and destructive-operation coordination.

An implementation MUST NOT infer that retained-history ownership transfers
authority over current envelope state. A current-envelope mutation coordinated
by Revisions or another source owner MUST use the current-envelope owner's
transaction port, while history append, projection refresh, collaboration
publication, authorization, and transport mapping remain with their existing
owners.
Profiles: base, incident_portability
Verified by: AC-509, AC-510, AC-511, AC-512, AC-514

**REQ-00-068**
The deployment-local Collaboration stream-quarantine requeue operation is one
cross-document contract family with three distinct primary owners. Core 03
owns the semantic transition and its atomic state effects. Core 01 owns the
logical CLI grammar, typed result envelope, error/reason registry, and exit
mapping. Core 04 owns local invocation authority, configuration-path trust,
redaction, cancellation and timeout safety, private journal constraints, and
negative public-surface requirements. None of those owners transfers semantic
authority to the Operator application facade, the Collaboration contract
projection, the Testing Harness, or an implementation guide.
Profiles: base
Verified by: AC-535

**REQ-00-069**
Database migration lifecycle ownership is distinct from PostgreSQL connection
adapter ownership and from the source owners whose schemas are evolved. Core 01
§2.1A owns migration source identity, typed execution, lineage readiness,
remediation, evidence, and recovery metadata. Core 04 owns the secret boundary
and conformance proof. Source-owner specifications retain schema meaning;
OpenTelemetry retains PostgreSQL signal and privacy requirements; and the
Testing Harness retains execution/evidence accounting. Package location, SQL
location, test location, and verification routing MUST NOT transfer those
responsibilities.
Profiles: base
Verified by: AC-599

**REQ-00-070**
Core 01 §2.1 is the adopted implementation
architecture contract for the workbook-grid Projections module only. It owns
the package capability topology, constructor boundary, and
repository-internal compatibility posture. It MUST NOT define or change public workbook query behavior,
`view_row_v1`, saved-view behavior, cursor semantics, authorization,
Collaboration publication, restore result vocabulary, projection descriptor
wire shape, database schema, or source-owner semantics.

Core 01 remains the behavioral owner for workbook-grid projections, provider
descriptors, query behavior, physical projection storage, and restore rebuilds.
Core 04 remains the conformance owner. The adopted Graph Projection NLSpec
remains authoritative only for the graph-projection subsystem. The architecture contract MUST be revised or withdrawn when it conflicts with a
later adopted behavioral owner; implementation or tracker text MUST NOT be used
to settle such a conflict.
Profiles: base
Verified by: AC-539

**REQ-00-071**
Core 01 §2.1 is the adopted implementation
architecture contract for Revisions only. It owns the exact internal
composition boundary, provider/catalog topology, and removal
of repository-internal compatibility paths defined by that owner. It MUST NOT
redefine public history, delete, restore, rollback, conflict, WebSocket, or
Incident Bundle behavior; source-owned current state; history and snapshot
meaning; or security and conformance.

Core 01 remains authoritative for application, route, portability, and storage
boundaries. Core 02 remains authoritative for canonical snapshots, mutation
targets, history association, selector meaning, and rollback semantics. Core
03 remains authoritative for Collaboration consequences. Core 04 remains
authoritative for security and conformance. The architecture contract MUST be revised or
withdrawn when it conflicts with a later adopted behavioral owner; an
implementation, contract projection, test, tracker, or generated artifact MUST
NOT settle such a conflict.
Profiles: base, incident_portability
Verified by: AC-529

**REQ-00-072**
Core 01 §2.1 is the adopted implementation
architecture contract for the backend Workbook module only. It owns the exact
internal application-facade boundary, consumer-owned contribution topology,
application-composed source adapters and removal of
repository-internal compatibility paths defined by that owner. It MUST NOT
redefine public Workbook routes or payloads, startup, query, cursor, mutation,
history, projection, Collaboration, restore-verification, source-state,
security, or conformance behavior.

Core 01 remains authoritative for application, route, startup, query,
mutation, projection, storage-boundary, and restore-probe behavior. Core 02
remains authoritative for source state, record envelopes, history, and
rollback meaning. Core 03 remains authoritative for Workbook interaction and
Collaboration consequences. Core 04 remains authoritative for security and
conformance. The architecture contract MUST be revised or withdrawn when it conflicts with
a later adopted behavioral owner; an implementation, tracker, test, contract
projection, or generated artifact MUST NOT settle such a conflict.
Profiles: base
Verified by: AC-552

**REQ-00-073**
Core 01 §2.1 is the adopted implementation
architecture contract for the Entities module only. It owns the bounded-root
responsibility whitelist, direct-consumer and import topology, typed
cross-owner port boundary, caller-transaction borrowing rule, construction
rules, and repository-internal compatibility posture defined by that owner.
It MUST NOT redefine public entity routes or payloads, view schemas, query or
mutation behavior, source records and identifiers, history or rollback
meaning, Timeline automatic-resolution policy or source transaction,
Collaboration consequences, portability, recovery, security, or conformance.

Core 01 remains authoritative for application, route, view-schema, query,
mutation, storage, import, recovery, and portability behavior. Core 02 remains
authoritative for record, identifier, history, and rollback meaning. Core 03
remains authoritative for Timeline interaction and Collaboration
consequences. Core 04 remains authoritative for security and conformance. The
architecture contract MUST be revised or withdrawn when it conflicts with a later adopted
behavioral owner; an implementation, tracker, test, contract projection, or
generated artifact MUST NOT settle such a conflict.
Profiles: base
Verified by: AC-558

**REQ-00-074**
Core 01 §2.1 is the adopted implementation
architecture contract for the Indicators module only. It owns the bounded
source-owner responsibility whitelist, owner-local package and import
topology, caller-transaction borrowing, construction posture, immutable
vocabulary and source-state placement, and repository-internal compatibility
contraction defined by that owner. It MUST NOT redefine public Indicator
routes or payloads, view schemas, canonical identity, observation or lifecycle
meaning, history or rollback behavior, source storage, portability, Recovery,
Workbook or Collaboration consequences, Network Flow behavior, security, or
conformance.

Core 01 remains authoritative for application, route, view-schema, query,
mutation, storage, import, recovery, and portability behavior. Core 02 remains
authoritative for Indicator identity, observation, lifecycle, history,
rollback, and closed-vocabulary meaning. Core 03 remains authoritative for
Workbook interaction and Collaboration consequences. Core 04 remains
authoritative for security and conformance. The architecture contract MUST be revised or
withdrawn when it conflicts with a later adopted behavioral owner; an
implementation, tracker, test, contract projection, or generated artifact
MUST NOT settle such a conflict.
Profiles: base
Verified by: AC-560

**REQ-00-075**
Core 01 §2.1 is the adopted implementation
architecture contract for the Collaboration capability only. It owns the
exact runtime-facade, protocol, private route/hub, stream-store, dispatcher,
recovery, test-support, import-direction, application-composition,
source-owner fact-port, transition, and repository-internal compatibility
topology defined by that owner. It MUST NOT create a Collaboration domain
bounded context or redefine public WebSocket, view-row, replay, job,
extension-event, recovery CLI, history, conflict, portability, authorization,
storage-schema, or telemetry behavior.

Core 01 remains authoritative for public routes, envelopes, view rows, durable
stream behavior, jobs, extensions, recovery transport, storage boundaries, and
portability. Core 02 remains authoritative for source records, history,
rollback, and private conflict-fact meaning. Core 03 remains authoritative for
Workbook Interaction presence, Collaboration behavior, publication effects,
and client consequences. Core 04 remains authoritative for security,
deployment-local recovery authority, and conformance. `docs/domain.md` remains
authoritative for classifying Collaboration as implementation-support language
rather than a bounded context.

Source owners derive private Revisions facts and public Collaboration effects
independently and pass them through separate consumer-owned ports in one
borrowed source transaction. Revisions and Collaboration MUST NOT derive from,
import, call, or translate one another's representations. The architecture contract MUST be
revised or withdrawn when it conflicts with a later adopted behavioral owner;
an implementation, tracker, test, contract projection, or generated artifact
MUST NOT settle such a conflict.
Profiles: base, incident_portability
Verified by: AC-564

**REQ-00-076**
Graph Projection NLSpec §8.1 is the adopted
implementation architecture contract for Graph Projection only. It owns the
pure root package, Graph-owned restore subpackage, positive import/export and
construction allowlists, consumer-owned port posture, mandatory restore
reconciliation dependency, application-composition path, and
repository-internal compatibility removal defined by that owner. It MUST NOT
redefine Graph Projection v2 protocol or result identity, Network Flow saved
graph or public behavior, Reporting consumption, Recovery selection and target
lifecycle, database schemas, authorization, jobs, public routes, or domain
vocabulary.

The Graph Projection NLSpec remains authoritative for deterministic engine and
Graph restore behavior. Network Flow remains authoritative for declarations,
graph-view identity, materialization, and public resources. Recovery remains
authoritative for selection, binding admission, orchestration, and target
lifecycle. Reporting remains authoritative for release jobs and exact leased
consumption. Core 04 remains authoritative for security and conformance. The
architecture contract MUST be revised or withdrawn when it conflicts with a later adopted
behavioral owner; an implementation, tracker, test, contract projection, or
generated artifact MUST NOT settle such a conflict.
Profiles: base, network_flow_activity, snapshot_reporting
Verified by: AC-568

**REQ-00-077**
The investigation workbench is one coordinated contract family: Core 01 owns
locator wire behavior, consistency, cursor issuance and errors; Core 03 owns
interaction, pins, Return, presets and lifetimes; Core 04 owns security and
acceptance; Design owns shell geometry, command placement and the Escape ladder.
Domain and Appendices D/H supply vocabulary, illustrations, research and operator
guidance only. Source owners retain writes and record meaning. Typed projections,
tests and runtime MUST NOT consume Markdown. Missing implementation evidence
MUST NOT be interpreted as a deferred requirement or an implementation pass.
Profiles: base
Verified by: AC-572..AC-597

| Contract family | Primary owner | Allowed secondary sections | Ownership rule | Requirement ID | Profiles | Verified by |
| --- | --- | --- | --- | --- | --- | --- |
| Investigation workbench | Core 01 §3.3.4.3; Core 03 §2.5; Core 04 §2.2 | Design §§7–8; Domain vocabulary; Appendices D/H | Wire, interaction, security and design remain separate owners; supporting prose and typed projections do not create a second authority. | REQ-00-077 | base | AC-572..AC-597 |
| Graph Projection implementation topology, pure root, restore placement, narrow ports, mandatory construction, positive boundary, and repository-internal compatibility removal | Graph Projection NLSpec §8.1 for implementation structure; Graph Projection NLSpec for engine and restore behavior | Network Flow for saved graphs and graph-view identity; Recovery for orchestration; Reporting for consumption; Core 04 for security/conformance; `docs/domain.md` vocabulary; implementation tracker | The architecture owner governs internal package, constructor, import, port, and compatibility topology only. It cannot redefine Graph protocol/result identity, saved-graph/public behavior, Recovery target lifecycle, Reporting meaning, storage schema, authorization, jobs, routes, or vocabulary. | REQ-00-076 | base, network_flow_activity, snapshot_reporting | AC-568 |
| Collaboration implementation topology, runtime lifecycle, private stream/recovery placement, independent source-owner fact ports, test-support placement, and repository-internal compatibility removal | Core 01 §2.1 for implementation structure; Core 01 and Core 03 for public and interaction behavior | Core 02 history/conflict meaning; Core 04 security/conformance; `docs/domain.md` vocabulary; Core 01 §2.1 for the separate private-fact consumer; implementation trackers | The architecture owner governs internal package, constructor, lifecycle, import, port, and compatibility topology only. It cannot create a domain context or redefine public WebSocket, view-row, stream, recovery, history, portability, authorization, schema, or telemetry behavior. | REQ-00-075 | base, incident_portability | AC-564 |
| Indicators implementation topology, bounded source-owner responsibilities, Records capability boundary, immutable vocabulary and source-state placement, caller-transaction borrowing, and repository-internal compatibility contraction | Core 01 §2.1 for implementation structure; Core 01 and Core 02 for application and source behavior | Core 03 Workbook/Collaboration consequences; Core 04 security/conformance; `docs/domain.md` vocabulary navigation; implementation trackers | The architecture owner governs internal package, constructor, import, and port topology only. It cannot redefine public Indicator behavior, identity, observation or lifecycle meaning, history, projections, portability, recovery, Network Flow behavior, or security. | REQ-00-074 | base | AC-560 |
| Entities implementation topology, bounded-root responsibilities, direct-consumer and import boundaries, typed cross-owner ports, caller-transaction borrowing, and repository-internal compatibility posture | Core 01 §2.1 for implementation structure; Core 01 for application and source behavior | Core 02 record/history meaning; Core 03 Timeline and Collaboration consequences; Core 04 security/conformance; `docs/domain.md` vocabulary; implementation trackers | The architecture owner governs internal package, constructor, and port topology only. It cannot redefine public entity behavior, source meaning, Timeline policy, history, projections, portability, recovery, or security. | REQ-00-073 | base | AC-558 |
| Backend Workbook implementation topology, contribution composition, source-adapter placement, and repository-internal compatibility removal | Core 01 §2.1 for implementation structure; Core 01 for application behavior | Core 02 source/history meaning; Core 03 interaction and Collaboration consequences; Core 04 security/conformance; `docs/domain.md` vocabulary; implementation trackers | The architecture owner governs internal package, provider, and constructor structure only. It cannot redefine public Workbook behavior, source state, history, projections, restore results, or security. | REQ-00-072 | base | AC-552 |
| Revisions implementation topology, source-provider composition, and repository-internal compatibility removal | Core 01 §2.1 for implementation structure; Core 01 and Core 02 for behavior | Core 03 Collaboration consequences; Core 04 security/conformance; `docs/domain.md` vocabulary; implementation trackers | The architecture owner governs internal package and constructor structure only. It cannot redefine source state, retained-history meaning, public contracts, portability, or conformance. | REQ-00-071 | base, incident_portability | AC-529 |
| Workbook-grid Projections implementation topology and repository-internal compatibility removal | Core 01 §2.1 for implementation structure; Core 01 §8 and §12.2 for behavior | Core 04 §9.1A; Appendix I; implementation guides and trackers | The architecture owner governs exact package and constructor structure only. It cannot redefine projection behavior, storage meaning, source semantics, public contracts, or conformance. | REQ-00-070 | base | AC-539 |
| Current record-envelope authority versus retained record history | Core 02 §3 for envelope meaning and record-type membership; Core 01 §1 and §12.3 for implementation ownership and portability | Core 01 record mutation/history routes; Core 02 history substrate; Core 04 conformance; `docs/domain.md` for vocabulary only | The current-envelope owner controls current envelope persistence and transaction ports. Revisions controls history and destructive coordination but MUST NOT become current-envelope authority. | REQ-00-067 | base, incident_portability | AC-509..AC-512, AC-514 |
| Collaboration stream-quarantine requeue transition | Core 03 §4.3.3 | Core 01 §12.2.2 transport; Core 04 §2 security and conformance; `docs/domain.md` vocabulary; implementation guide | Core 03 alone owns admission, repaired-state proof, locking, preserved/reset fields, atomic journal participation, concurrency, typed semantic outcomes, and forbidden semantic effects. | REQ-00-068 | base | AC-535 |
| Collaboration requeue deployment-local CLI grammar, result envelope, and error/exit registry | Core 01 §12.2.2 | Core 03 §4.3.3 transition; Core 04 §2 security and conformance; typed projections under `contracts/collaboration` | Core 01 alone owns accepted tokens and values, config/timeout flags, schema/member/order rules, closed code/reason pairs, stream behavior, and exit mapping. The typed contract family is a projection, not an owner. | REQ-00-068 | base | AC-535 |
| Collaboration requeue local authority, redaction, private journal, timeout/cancellation safety, and negative surfaces | Core 04 §2 | Core 01 §12.2.2 transport; Core 03 §4.3.3 transition; Core 04 conformance | Core 04 alone owns the local trust boundary, forbidden values, journal visibility, resource closure, and the absence of browser, HTTP, WebSocket, job, session, CSRF, bearer, and public audit surfaces. | REQ-00-068 | base | AC-535 |
| Database migration lifecycle, readiness, remediation, evidence, and recovery metadata | Core 01 §2.1A | Core 04 security and conformance; source-owner specifications; OpenTelemetry NLSpec; Testing Harness NLSpec; implementation guides | Core 01 owns the typed lifecycle boundary. PostgreSQL connectivity and secrets remain in the platform adapter; source owners retain schema meaning; authored SQL and evidence routing do not transfer lifecycle ownership. | REQ-00-069 | base | AC-599 |
| Extension-profile recognition, claimability, current major, primary owner, dependencies, and adopted-document status | Core 00 §4.2 and §5 | Core 01 extension discovery; Core 04 claim authorization and conformance; adopted Extensions NLSpec | Core 00 alone owns whether an extension identity is recognized and claimable/current and assigns its current major, primary owner, and dependencies. Core 01 enumerates only Core-00-recognized identities and owns the public discovery shape. Core 04 owns authorization and lifecycle consequences. The Extensions NLSpec owns shared mechanics only after coordinated adoption and cannot create recognition. | REQ-00-064, REQ-00-065 | base | EXT-AC-145..EXT-AC-146, EXT-AC-157 |
| Adopted subsystem NLSpec deployment-config namespace | Adopted subsystem NLSpec for namespace-local keys; Core 04 §12 for artifact, discovery, overlay, unknown-key, and startup validation mechanics | Core 04 §12, subsystem NLSpec | Core 04 owns the deployment-config container and fail-closed validation mechanics. The adopted subsystem NLSpec owns only its closed key namespace and namespace-local cross-key rules. | REQ-00-052 | base | profile gate |
| Public success/error envelope and public error-code and reason-code registries | Core 01 §3.3.6, §3.3.6.1, and §3.3.6.2 | Core 03 §3.3.4; Core 04 §9.6, §9.9, and §9.10 | Secondary sections MAY require a specific code or payload member but MUST NOT assign a conflicting meaning, transport status, or retry hint. | REQ-00-006 | base | profile gate |
| Background-job resource shell, cancel semantics, retention semantics, and reusable `job_progress` payload members | Core 01 §3.3.9 and §3.3.9.1 | Core 01 §3.3.10.1; Core 03 §4.3.1 and §4.4; Core 04 §2 and §9.10; Appendix E and Appendix F | Core 01 owns the canonical HTTP job resource, cancel route semantics, post-terminal retention contract, the shared `scope`, `status`, `progress`, `cancelable`, `result_summary`, `error_summary`, and `retained_until` members reused by `job_progress`, the common `result_summary.code` rules, the shared `result_summary.resource_refs.kind`, `id`, and `route` semantics, and the fact that `job_progress` inherits those exact result-summary semantics from the canonical job resource. Core 03 owns only local client behavior under replay, resync, auth churn, and same-surface terminal-result rendering. Core 04 owns only authorization and conformance criteria. | REQ-00-024 | base | profile gate |
| Canonical `view_row_v1` and `view_row_patch_v1` objects, full-row field inclusion, row-refresh payloads, and sparse collaboration row patches | Core 01 §3.3.4, §3.3.5, §3.3.10.1, and §7.4 | Core 03 §4.3.1 and §16.2; Core 04 §9.0, §9.1, and §9.10; Appendix C; Appendix D; Appendix F | Core 01 owns the canonical row-envelope family, full-row `cells` membership derived from the active `view_schema` field registry, `data.row` row-refresh responses for row-returning create, patch, and attach-blob success paths, `patch_cells` omission-versus-`null` semantics, and the `invalidate` fallback when a safe sparse patch cannot be expressed. Core 03 owns only client-application behavior and inspector consequences. Core 04 owns only conformance. Appendices MAY describe realization, worked examples, or traceability only. | REQ-00-025 | base | profile gate |
| Workbook row-query search/filter semantics and any public discovery contract for workbook surfaces | Core 01 §3.3.4 and §3.3.4.1 | Core 02 §6.4 and §16; Core 03 §12, §13.2, §14, and §16.2; Core 04 §9.1 and §9.10; Appendix C; Appendix D; Appendix E; Appendix F; Appendix I | Core 01 owns the public route inventory, route/viewquery contract, operator vocabulary, operand normalization, tokenization, thresholds, result ordering, limits, cursor binding, saved-view query validation, public error mapping, and any future public discovery surface. Core 02 owns only suggestion-boundary consequences and realization notes. Core 03 owns only workbook UI consequences such as quick link/resolve entry points and same-surface suggestion presentation. Core 04 owns only conformance. Appendices MAY describe realization, rationale, examples, characterization matrices, or backlog only. No implementation file name is normative for this contract family. | REQ-00-026 | base | AC-471 |
| Projection provider descriptors, projection descriptor validation manifests, restore-rebuild adapter boundary, and production import-boundary guardrails | Core 01 §8 and §12.2 | Core 04 §9.1A; Appendix I; `docs/domain.md`; implementation guides | Core 01 owns projection-derived-state invariants, code-backed provider descriptor invariants, the validation-only descriptor manifest boundary, restore projection-rebuild adapter semantics, and production projection import-boundary policy. Core 04 owns only conformance criteria. Appendix I MAY record evidence, characterization matrices, current implementation allowlists, and guard-test guidance but MUST NOT become runtime authority. | REQ-00-063 | base | AC-469..AC-473 |
| Collaboration payload-array canonicalization for `presence_snapshot.payload.presences[]`, `record_changed.payload.changed_field_keys[]`, and `record_changed.payload.affected_views[]` | Core 01 §3.3.10.1 | Core 03 §4.3.1; Core 04 §9.10; Appendix C; Appendix D; Appendix E; Appendix F | Core 01 owns required presence, explicit empty-array rules, duplicate prohibition, canonical exact-identifier ordering, keyed-list or set semantics, and canonicalization across live, replay, and reset pathways for these public arrays. Core 03 owns only client interpretation and UI consequences. Core 04 owns only conformance. Appendices MAY describe realization, worked examples, roadmap notes, or traceability only. | REQ-00-027 | base | profile gate |
| Benchmark-profile registry, benchmark manifests, measurement-predicate registry, and claim-bearing publication rules for timed or fixture-sensitive implementation criteria | Core 05 | Core 04 §9; Appendix B; Appendix D; Appendix E; Appendix F | Core 04 owns behavioral thresholds, user-visible states, semantic timed-state terms, and implementation claim manifests. Core 05 owns benchmark-profile identifiers, exact benchmark-environment fields, the benchmark-manifest contract, the measurement-predicate registry, the claim-bearing versus informative distinction, and audit-bundle retention for public timed or fixture-sensitive claims. Appendices MAY describe topology diagrams, example manifests, timing illustrations, historical notes, or traceability only. | REQ-00-028 | claim_publication | profile gate |
| Session resource shape and expiry fields | Core 01 §3.3.2.1 | Core 03 §4.4; Core 04 §1.1.1 and §9.10 | Core 01 owns the authenticated-session resource fields returned to clients. | REQ-00-029 | base | profile gate |
| Session issuance, expiry, revocation, and concurrent-session behavior | Core 04 §1.1.1 | Core 01 §3.3.2.1 and §3.3.10.1; Core 03 §4.4 | Non-owner sections MAY reference `session_expires_at`, `session_revoked`, and retry behavior but MUST NOT widen allowed lifetime or revocation semantics. | REQ-00-007 | base | profile gate |
| Authenticated root landing and visible-incident directory selection | Core 01 §3.3.2.1A | Core 01 §3.3.5.3.1; Core 03 §2.4; Core 04 §1, §2, and §9.10; Appendix D; Appendix E; Appendix F; UI/UX guide | Core 01 owns `/` as the default authenticated post-login destination, the stable visible-incident directory for every collection size, explicit directory/create workbook opens without a launch `sheet_ref`, the incident-visibility-loss fallback, and prohibited selection heuristics. Core 03 owns only workbook-internal startup after a workbook open begins. Core 04 owns only authorization and conformance checks. Appendices and guides MAY describe traceability, sequence illustrations, or composition only. | REQ-00-053 | base | AC-414 |
| Deployment administration browser entry, panels, and prohibited aggregate admin concepts | Core 01 §3.3.2.1B | Core 03 §2.4; Core 04 §2 and §9.10; Appendix D; Appendix E; Appendix F; `docs/design.md`; UI/UX guide | Core 01 owns the canonical browser identity, route boundary, globally reachable entry, allowed panel set, and prohibited all-incident catalog or generic deployment-settings concepts. Core 04 owns only authorization, capability-loss behavior, and conformance. Core 03 owns only workbook-startup non-interaction. Appendices, design material, and guides MAY describe presentation, sequence examples, and traceability only. | REQ-00-057 | base | AC-414, AC-427, AC-441 |
| Credential-lifecycle public contract, bootstrap-token transport, and deployment-admin credential reset or revoke-all actions | Core 01 §3.3.2.2 and §3.3.5.1 | Core 02 §3 and §14.1; Core 03 §4.4; Core 04 §1.1, §1.1.1, §2, §3, and §9.10; Appendix C; Appendix D; Appendix E; Appendix F | Core 01 owns public route inventory, request and response bodies, bootstrap-token transport, route-scoped idempotency, and error use. Core 02 owns deployment-local credential-state persistence minima only. Core 03 owns only client auth-loss behavior after session revocation. Core 04 owns only security invariants, authorization boundaries, audit constraints, and conformance. | REQ-00-030 | base | profile gate |
| Current-account profile and account-preference public contract | Core 01 §3.3.2.3 | Core 02 §14.1; Core 03 §2 and §4; Core 04 §1.1.1, §2, §3, and §9.10; Appendix C; Appendix D; Appendix E; Appendix F; `docs/domain.md`; `docs/design.md`; UI/UX guide | Core 01 owns `/api/v1/account/profile` and `/api/v1/account/preferences` route inventory, resource shapes, exact mutation members, omitted-versus-`null` behavior, density defaults, idempotency ordering, no-op behavior, and forbidden adjacent features. Core 02 owns deployment-local persistence minima only. Core 03 owns only workbook-density rendering consequences. Core 04 owns current-session authorization, audit, route classification, and conformance. Appendices, domain text, design material, and guides MAY illustrate or trace the contract only. | REQ-00-054 | base | AC-429..AC-432 |
| Administrative audit read projections | Core 01 §3.3.5.1A | Core 02 §14.1; Core 04 §2, §3, and §9.10; Core 01 §12; Appendix C; Appendix D; Appendix E; Appendix F; UI/UX guide | Core 01 owns `/api/v1/administrative-audit-events` and `/api/v1/incidents/{incident_id}/membership-audit-events`, resource shape, action-code and target-kind registries, list filters, ordering, pagination, cursor binding, and response semantics. Core 02 owns deployment-local persistence invariants only. Core 04 owns authorization, redaction, audit emission, immutability, retention, and conformance. Core 01 §12 owns backup inclusion and incident-portability exclusion consequences. Appendices and guides MAY illustrate realization, workflow, traceability, or UI presentation only. | REQ-00-056 | base | AC-437..AC-440 |
| Persistence realization status and deployment-local persistence invariants | Core 02 §14.1 | Core 04 §3 and §9.10; Appendix C; Appendix F | Core 02 owns the statement that exact physical persistence realization is non-normative in the current profile and owns the exact persistence invariants for deployment-local credential, bootstrap-completion, auth-binding, reference-pack, and portability-boundary state. Core 04 owns only audit, secrecy, authorization, and conformance consequences. Appendix C MAY describe realization only. | REQ-00-031 | base | profile gate |
| First-deployment-admin bootstrap artifact, validation, consumption algorithm, one-time semantics, and handoff into ordinary MFA bootstrap | Core 01 §3.3.5.1 | Core 02 §3 and §14.1; Core 04 §2, §3, §9.12, and §12; Appendix B; Appendix C; Appendix D; Appendix E; Appendix F | Core 01 owns the bootstrap-admin manifest schema, allowed and forbidden fields, normalization, startup-time consumption algorithm, one-time semantics, created-user defaults, and reuse of the ordinary TOTP bootstrap flow. Core 02 owns deployment-local persistence minima only. Core 04 owns trust boundaries, config-gated startup preflight, audit constraints, fail-closed behavior, and conformance. Appendices MAY describe examples, DDL sketches, diagrams, roadmap notes, or traceability only. | REQ-00-032 | base | profile gate |
| First-admin bootstrap deployment-configuration binding, path rules, and startup-preflight diagnostics | Core 04 §12.3.2 and §12.6 | Core 01 §3.3.5.1; Core 04 §9.12; Appendix B; Appendix E; Appendix F | Core 04 owns the stable config key, absolute-path rules, when bootstrap validation is required, fail-closed startup behavior, and the bootstrap-specific `invalid_deployment_config` reason-code registry. Core 01 owns only the cross-referenced artifact and consumption semantics. Core 04 §9.12 owns conformance only. | REQ-00-033 | base | profile gate |
| Saved-view route, mutability, and authorization contract | Core 01 §3.3.5.2 | Core 02 §11.1; Core 03 §2.3-§2.4; Core 04 §9.10 | Core 02 owns persistence fields only. Core 03 owns workbook discoverability and startup interaction only. | REQ-00-034 | base | profile gate |
| Workbook startup-preference objects | Core 02 §11.2 | Core 01 §3.3.5.2; Core 03 §2.4; Core 04 §9.10 | `home_sheet_ref` and `default_sheet_ref` semantics MUST remain separate and MUST NOT be collapsed into saved-view flags. | REQ-00-008 | base | profile gate |
| Incident resource shape, incident-create contract, incident-metadata mutability, and incident lifecycle closure | Core 01 §3.3.5.3, §3.3.5.3.1, §3.3.5.3.2, and §3.3.10 | Core 02 §4.5, §14.1, and §18; Core 03 §4.4; Core 04 §9.10; Appendix C; Appendix D; Appendix E; Appendix F; `docs/domain.md`; UI/UX guide | Core 01 owns the public incident resource fields, `POST /api/v1/incidents` request and response contract, server-managed initial values, the create-only versus patchable field boundary, lifecycle transition routes, closed-incident operation boundaries, lifecycle route idempotency, and closed-state source-mutation serialization. Core 02 owns persistence minima and closed-vocabulary token membership only. Core 03 owns only workbook and local-pending-queue consequences after a closed-state signal. Archive, hard deletion, soft deletion, and purge are future-only and out of current-profile scope. Appendices, `docs/domain.md`, and guides MAY describe migration realization, examples, traceability, vocabulary guidance, or presentation consequences only. | REQ-00-035 | base | AC-418..AC-426 |
| Same-field conflict transport and `collection_review` resolver payloads | Core 03 §3.3.4 | Core 01 §3.3.5 and §3.3.6; Core 04 §9.6 and §9.10 | Core 01 owns the common envelope. Core 03 owns the conflict object, resolver semantics, and `collection_value_v1` conflict payload rules. | REQ-00-036 | base | profile gate |
| Domain closed-vocabulary registry | Core 02 §18 | Core 01 view contracts; Core 03 workflow surfaces; Core 04 conformance criteria | Non-owner sections MAY require a subset only when they reference the exact tokens owned by Core 02. | REQ-00-037 | base | profile gate |
| Lifecycle-machine states and legal transitions for `task_request` and `decision` | Core 02 §10.4.1.1 and §10.4.2.1 | Core 01 §3.3.6; Core 03 §6 and §16.4; Core 04 §9.9 | Core 02 owns state sets, legal transitions, and post-commit guard semantics. Core 01 owns the common illegal-transition transport shape. Core 02 does not own omitted-on-create defaults, owner-assignment defaults, priority defaults, decided-at defaults, or any other create-time initial-value policy. Core 01 owns those create-time defaults where the relevant workbook surface is defined. Core 04 owns pass/fail verification. | REQ-00-038 | base | profile gate |
| Lifecycle-machine states, legal transitions, bridge-derived outcomes, and quarantine or recovery semantics for `object_blobs.upload_state` and `evidence_records.lifecycle_state` | Core 02 §13.1 and §13.2 | Core 01 §3.3.6; Core 03 §8.3-§8.4; Core 04 §9.9 | Core 02 owns the closed state sets, legal transitions, bridge-derived outcomes, contradiction handling, recovery paths from `quarantined`, and post-commit observable signals for the blob-upload and evidence-custody machines. Core 01 owns only the common illegal-transition transport shape. Core 03 owns only workbook-surface consequences and blocked-state presentation. Core 04 owns only pass/fail fixtures and contradiction checks. | REQ-00-039 | base | profile gate |
| Timeline supersede replacement relation | Core 01 §3.3.5 and §7.4.1 | Core 02 §12.1-§12.3; Core 03 §6; Core 04 §9.1 and §9.11; Appendix C; Appendix D; Appendix E; Appendix F | Core 01 owns the supersede-route request and response contract, idempotency comparison, and the Timeline read-side field. Core 02 owns the authoritative `record_links` realization, legal endpoint pairs, canonical direction, active-link cardinality, and source-state export consequences. Core 03 owns reviewer-surface invocation, nearby visibility, row-history presentation, and correction-path semantics. Core 04 owns conformance only. Appendices MAY describe realization, illustrations, roadmap notes, or traceability only. | REQ-00-040 | base | profile gate |
| Deployment topology, application-unit boundary, and authoritative service separation | Core 01 §1 | Core 04 §5.2-§8; Appendix B; Appendix F | Core 01 owns the modular-monolith choice, the one web application deployable boundary, and the authoritative Postgres service plus S3-compatible object-storage service. Secondary sections MAY describe deployment-profile consequences, explanatory rationale, traceability, or conformance only. Secondary sections MUST NOT restate, weaken, or relax those topology rules as independent normative behavior. | REQ-00-041 | base | profile gate |
| Operational backup, coherent restore, retention floor, equivalence, restore verification, and operator recovery CLI | Core 01 §12.1 and §12.2 | Core 04 §2, §4.4, §4.5, §6, §9.0.1, §9.14, and §12; adopted source-owner subsystem specifications; Appendix B; Appendix E; Appendix F; Appendix I | Core 01 owns `backup_set`, `backup_attestation`, `consistency_point_at`, the recovery-state contribution and catalog protocols, backup creation admission and publication, failed-candidate non-publication, latest-success selection stability, minimum artifact-set requirements, coherent capture and restore semantics, versioned recovery artifact selection, restore order, restore projection-rebuild adapter contract, retention floor, restore verification, owner-registered workbook-probe coordination, per-backup due-verification execution, equivalence criteria, separation from incident portability, logical operator recovery command grammar, typed semantic failure mapping, operator recovery output schemas, timeout defaults and bounds, exit codes, operator error vocabulary, and the boundary that backup scheduling is deployment-owned external orchestration. Each source owner owns the classification, inventory, validation, rebuild, or invalidation behavior for its state contribution. Core 04 owns only deployment-local operator authorization, no-listener and no-browser trust boundaries, recovery-operation exclusion, bound restore-target markers, the serving-lease safety proof, restore-target preflight, backup-storage binding, encrypted-root consequences, operator output redaction, typed encrypted recovery journal requirements, atomic safe administrative-audit completion, and pass/fail conformance criteria. Appendices MAY describe realization examples, operator checklists, roadmap notes, characterization matrices, or traceability only. | REQ-00-023 | base | AC-472 |
| Destructive-operation concurrency and public contention failure for restore, rollback, and merge | Core 01 §3.3.5.0 | Core 03 §5; Core 04 §9.1; Appendix C; Appendix D; Appendix E; Appendix F | Core 01 owns destructive-operation family membership, protected-set rules, canonical lock-acquisition order, fail-fast contention behavior, evaluation precedence, and required use of `record_locked`. Secondary sections MAY describe only local workbook consequences, non-normative realization notes, or conformance checks. | REQ-00-042 | base | profile gate |
| Reference-pack storage-independent semantics, durable version conditions, and verification/activation lifecycle | Core 01 §11.3, §11.3.1, §11.4, §11.4.1, and §17.4 | Core 02 §14.1 and §17; Core 04 §4.1, §6, §9.4, §12.3.1, §12.4, and §12.6; Appendix C; Appendix F; implementation guides | Core 01 owns Reference Pack meaning, logical storage references, the public durable-condition vocabulary, the storage-to-public derivation boundary, legal activation preconditions, and verification/activation lifecycle semantics. Core 02 owns persistence minima only. Core 04 owns admitted roots, resource limits, hostile-path and hostile-content safety, secret-safe diagnostics, and conformance. Physical Go package placement is non-normative implementation structure and MUST NOT transfer semantic ownership or security authority. Appendix C and implementation guides MAY describe storage realization only. Appendix F MAY record traceability only. | REQ-00-043 | reference_pack | profile gate |
| Base-profile `view_schema` registry and per-schema field registries | Core 01 §7.4 and §19 | Core 03 §14, §16.1, and §20; Core 04 §9.1; Appendix E and Appendix F | Core 01 owns the exact base-profile `view_schema_id` set and the exhaustive per-field contracts for each schema, including stable `field_key`, default sort, filter whitelist, minimum create signal, zero-field-create eligibility, create-time writeability, omitted-member defaults, create-time omitted-versus-`null` behavior, server-managed initial values, write target or action, `conflict_resolution_class`, and `entity_binding_mode` where applicable. Secondary sections MAY describe local interaction, conformance, or roadmap consequences only. | REQ-00-044 | base | profile gate |
| Timeline time-conversion profile resource | Core 01 §3.3.5 and §7.4.1 | Core 02 §14.1; Core 03 §15; Core 04 §2 and §9.1 | Core 01 owns the public route inventory, request and response shape, fixed-offset semantics, disabled defaults, concurrency token, and row-write consequences. Core 02 owns persistence minima only. Core 03 owns workbook rendering and editing consequences only. Core 04 owns authorization and conformance checks only. | REQ-00-060 | base | AC-444, AC-449, AC-451 |
| Writable direct-temporal-scalar contract registry | Core 01 §18A | Core 01 §7.4 and §19; Core 03 §13.1; Core 04 §9.0 and §9.1; Appendix C; Appendix D; Appendix E; Appendix F | Core 01 §18A owns accepted timestamp lexical form, canonical UTC normalization and equality, and authoritative clear semantics for writable temporal scalars bound through `direct_scalar_contract_id`. Core 01 §7.4 and §19 own only per-field bindings and `clearable` declarations. Core 03 §13.1 owns only workbook-surface invalid-draft and failed-clear consequences for fields bound to `direct_scalar_contract_id=timestamp_instant_v1`. Core 04 owns only claim manifests and conformance checks. | REQ-00-045 | base | profile gate |
| Writable direct-reference-scalar contract registry | Core 01 §18B | Core 01 §7.4 and §19; Core 04 §9.0 and §9.1; Appendix C; Appendix D; Appendix E; Appendix F | Core 01 §18B owns accepted lexical shape, normalization and equality, and authoritative clear semantics for writable direct-reference scalars bound through `direct_reference_contract_id`. Core 01 §7.4 and §19 own only per-field bindings and `clearable` declarations. Core 04 owns only claim manifests and conformance checks. | REQ-00-020 | base | profile gate |
| Evidence blob attachment and evidence-access handle issuance and redemption | Core 01 §3.3.8 for `POST /api/v1/evidence-records/{record_id}/attach-blob`, and Core 01 §16 for handle issuance and redemption | Core 02 §13 and §18; Core 03 §8.1 and §8.4; Core 04 §2, §4.3, §4.5, and §9.10; Appendix F | Core 01 §3.3.8 owns `POST /api/v1/evidence-records/{record_id}/attach-blob`, including request shape, record-scoped idempotency, normalized replay comparison, optimistic-concurrency behavior, and route-specific error use. Core 01 §16 owns preview and download issuance plus redeem semantics, handle lifetime, revocation, filename and disposition rules, and route-specific error use. Core 02 owns only the exact tokens, metadata fields, and bridge preconditions referenced by those route contracts; the lifecycle-machine states and legal transitions themselves are owned by the dedicated Core 02 §13.1 and §13.2 lifecycle row above. Core 03 owns workbook-surface invocation and blocked-state UI only. Core 04 owns authorization re-derivation, active-content blocking, and fail-closed behavior only. | REQ-00-046 | base | profile gate |
| Extension route-family public contracts for imports, reference packs, snapshots and releases, and incident bundles | Core 01 §17 | Core 03 §11.2; Core 04 §9.0, §9.2, §9.3, §9.4, and §9.11; Appendix E and Appendix F | Core 01 owns exact route inventory, request and response defaults, omitted-versus-`null` behavior, route-scoped idempotency, reuse of the common job resource, family-specific error registries, durable terminal-state representation, family-specific terminal success-code mappings, and the required `result_summary.resource_refs[]` kind/count/route mapping for each route family. Core 03 owns only underlying workflow and same-surface UI semantics. Core 04 owns only claim manifests and conformance checks. | REQ-00-047 | import, snapshot_reporting, incident_portability, reference_pack | profile gate |
| Import orchestration, target registry, analytical binding shape, and exact analytical target payload ownership | Core 01 §17.2 for upload/session/unit/mapping/source integrity, dispatch, generated registry, common authorization, unit outcomes, finalization, and binding shape; each adopted analytical target NLSpec for its referenced exact mapping, preview, apply, result, diagnostic, error, and resource-mutation schemas | Core 03 §11.2 for workflow consequences; Core 04 §9.2 for security and conformance; Extensions NLSpec for contribution admission; target NLSpecs for exact analytical semantics | Core MUST NOT duplicate an analytical target's exact payload members. An analytical target MUST NOT redefine Core import lifecycle, authorization, idempotency, cancellation, unit/session outcomes, or job publication. The typed binding joins the two owners and is not a callback bus or public API. View-schema targets continue to use their source-owner create facades. | REQ-00-066 | import, network_flow_activity | AC-264A, AC-464..AC-465, NF-AC-106 |
| Incident-bundle import initial-admin bootstrap membership | Core 01 §12.3.6 and §17.5 | Core 02 §14.1; Core 03 §2.4; Core 04 §2, §3, and §9.11; Appendix D; Appendix E; Appendix F; Appendix H; UI/UX guide | Core 01 owns admission binding to the submitting internal user, final-publication validation, atomic target-local membership, workbook-preference and audit creation, replay behavior, and failure reason. Core 02 owns deployment-local persistence minima only. Core 03 owns only imported-incident open behavior. Core 04 owns authorization, audit constraints, and conformance. Appendices and guides MAY describe operator practice, UI action placement, and traceability only. | REQ-00-058 | incident_portability | AC-442 |
| Reference Pack list-query and browser request-generation contract | Core 01 §17.4 | Core 04 §2 and §9.4; Appendix D; Appendix E; Appendix F; `docs/design.md`; UI/UX guide | Core 01 owns the accepted query members, source fields, exact filters, ordering, complete-collection evaluation, cursor binding, route-specific list-query failures, and browser request-generation algorithm for `GET /api/v1/reference-packs`. Core 04 owns authorization and conformance only. Appendices, design material, and guides MAY illustrate sequencing and presentation but MUST NOT redefine admission, pending, stale-response, cursor, or authorization-loss behavior. | REQ-00-059 | reference_pack | AC-443 |
| Runtime extension discovery and reserved-unclaimed extension-family semantics | Core 01 §3.3.3 and §3.3.6.1 | Core 04 §2 and §9.10 | Core 01 owns `GET /api/v1/extensions`, the exact current-profile `profile_id` registry exposed by that route, the exact `profile_id -> route_families[]` mapping, reserved-family path matching, dispatch precedence, and required use of `extension_profile_not_claimed` for reserved but unclaimed extension-family paths. Core 04 owns only route authorization and conformance checks. | REQ-00-022 | base | AC-370..AC-371 |
| Inspector configuration and row-context workflow entry | Core 01 §6 and §7.4 for discovery shape, `inspector_config_v1`, route-binding vocabulary, feature-key grammar, route-owner tokens, and the exhaustive per-surface feature-group registry; Core 03 §2.3 and §2.3A for interaction behavior and deterministic inspector workflow algorithms | Core 02 §2 for source-state boundary; Core 04 §2 for authorization and egress security; appendices and guides for non-normative usage and design only; Core 05 only for claim-bearing timing if later asserted | Core 01 owns view-schema metadata shape, emitted config validity, and feature-group routing registry. Core 02 owns the statement that inspector configuration is not incident source state and introduces no record family. Core 03 owns default-closed behavior, saved-view inheritance, no-row state, stale row-bound invalidation, scroll separation, continuity, and deterministic row-context workflow execution. Core 04 owns authorization re-derivation and base-profile non-egress. Appendices and guides MAY illustrate usage but MUST NOT create required workflow cadence, per-edit rituals, authorization behavior, or route semantics. | REQ-00-061 | base | AC-453 |
| Inspector connections: registry completeness, related-record predicate, record location, and executable pivots | Core 01 §3.3.4.1 for the related-record predicate; Core 01 §6 and §7.4.1A for the `record_location` binding, pivot bindings, the key, variant and membership tables, and registry completeness | Core 03 §2.3A and §16.2 for pivot, related-record opening, and key interaction semantics; Core 04 §2 and §9 for read authorization and conformance; appendices and guides for non-normative usage only | Core 01 owns the predicate, binding vocabulary, key table, binding variants, and per-surface membership. Core 03 owns interaction. Core 04 owns authorization, non-disclosure, and acceptance. | REQ-00-078 | base | AC-619..AC-623, AC-628 |
| Record-context entry: hand-off of one selected record to a claimed profile's declared entry | Core 01 §7.4.1A for the `record_context_entry_v2` shape, closed registry and its rows, admission, and rendering eligibility; each profile's primary owner for its destination behavior | Core 02 §2 for the source-state boundary; Core 03 §16.2 for interaction and Return; Core 04 §2 and §9 for authorization, egress, and conformance; appendices and guides for non-normative usage only | Core 01 owns shape, rows, and eligibility. The profile whose route family a row names owns what its destination does with the seed. No Extensions contribution, owner fragment, or binding digest changes. Extensions typed owner fragments are read by the generator only. Core 03 owns rendering, activation, and continuity. Core 04 owns authorization and non-egress. | REQ-00-079 | base, import, network_flow_activity | AC-624..AC-627, AC-641..AC-647 |
| Record-reference read: links that cite a selected record | Core 01 §7.4.1A and §7.4.5B for the read contract, item shape, membership, and the `record_references` binding | Core 02 §12.1 for derivation and the merged-endpoint rule; Core 03 §16.2 for interaction; Core 04 §2 and §9 for authorization, non-disclosure, and conformance; appendices and guides for non-normative usage only | Core 01 owns the read and its membership. Core 02 owns the derivation rule. Core 03 owns interaction. Core 04 owns authorization and acceptance. | REQ-00-080 | base | AC-630..AC-632 |
| Enterprise-auth route family, callback/correlation-state semantics, provider-claim mapping, and provider-to-session convergence public contract | Core 01 §20 | Core 04 §1.2 and §9.5; Appendix C; Appendix E; Appendix F | Core 01 owns exact route inventory, discovery and initiation request and response defaults, callback transport, server-side correlation-state semantics, omitted-versus-`null` behavior, explicit non-idempotency exceptions, family-specific error registries, and provider-claim mapping. Core 04 owns only security invariants and conformance. Appendix C owns only persistence minima and deployment-local auth-state notes. | REQ-00-048 | enterprise_authentication | profile gate |
| Enterprise-auth identity-binding lifecycle and deployment-admin binding mutation contract | Core 01 §20 | Core 01 §3.3.5.1; Core 02 §14.1; Core 04 §1.2, §2, §3, and §9.5; Appendix C; Appendix E; Appendix F | Core 01 §20 owns the deployment-admin binding route inventory, request and response defaults, enterprise-binding summary shape, route-scoped idempotency, callback interaction, and family-specific error use. Core 01 §3.3.5.1 owns only the base safe-user resource shell and local-binding summary. Core 02 owns deployment-local persistence minima and active-binding invariants only. Core 04 owns authorization, audit, session-revocation, and conformance only. Appendices MAY describe realization, roadmap notes, or traceability only. | REQ-00-021 | enterprise_authentication | profile gate |
| Enterprise-auth claim activation, provider manifest, startup validation, and provider-definition reconciliation | Core 04 §12.3.4 and §12.6 | Core 01 §20; Core 02 §14.1; Core 04 §1.2 and §9.5; Appendix B; Appendix C; Appendix D; Appendix E; Appendix F; implementation guides | Core 04 owns the `enterprise_authentication.claimed` and `enterprise_authentication.provider_manifest_path` deployment-configuration keys, manifest schema, defaults, omitted-versus-`null` behavior, bounds, referenced-file and `secret_ref_v1` validation, fail-closed startup diagnostics, and deterministic provider-definition reconciliation. Core 01 owns only the public route consequences, including safe provider discovery and the absence of runtime provider-definition mutation routes. Core 02 owns only deployment-local provider-definition persistence invariants. Appendices and guides MAY illustrate, trace, or support implementation but MUST NOT widen the runtime provider configuration surface. | REQ-00-055 | enterprise_authentication | AC-433..AC-436 |
| Deployment configuration artifact, discovery and override precedence, application public origin, root-binding key registry, binding-kind model, filesystem-root path validation, disconnected-layout defaults, and startup validation contract | Core 04 §12 | Core 01 §14; Core 04 §6 and §9.12; Appendix B; Appendix E; Appendix F | Core 04 §12 owns the operator-facing config artifact, key names, browser application origin binding, binding semantics, default disconnected-layout locations, validation error family, and fail-closed startup behavior. Core 01 §14 may state only local packaging and runtime consequences. Core 04 §6 may summarize runtime-root consequences and Core 04 §9.12 may verify them, but neither may redefine the config surface. | REQ-00-049 | base | profile gate |
| Deployment resource-limit registry and numeric safety boundaries | Core 04 §12.3.1 Resource-limit registry | Core 01 §3.3.8; Core 01 §16; Core 01 §17.2; Core 01 §17.4; Core 01 §12.3.6; Core 04 §9.13; Appendix B; Appendix E; Appendix F | Core 04 §12.3.1 owns stable resource-limit key names, exact defaults, units, numeric domains, omitted-key semantics, per-family overrides, and computation rules for deployment-configurable resource ceilings only. This registry does not own or parameterize the fixed public-contract ceilings on `sort[]`, `filters[]`, `changes[]`, or `collection_actions_v1.actions[]`; those ceilings are owned by Core 01 owner sections and MUST remain deployment-invariant in the current profile. Core 01 MAY bind route behavior, transport status, and route-family error consequences to registry keys only where Core 04 declares such keys, and Core 04 §9.13 MAY verify both the registry keys and the exclusion of those fixed public ceilings from `limits.*`. | REQ-00-050 | base | profile gate |

### 5.2 Editorial traceability and corpus-maintenance notes

The corpus uses stable `REQ-*` and acceptance-criterion identifiers and
never reuses a retired identifier. Each traceability fact has one statement:

- A requirement's profiles and verifying criteria are stated by its
  `Profiles:` and `Verified by:` trailer. A requirement declared by a table
  row is stated by that row's `Profiles` and `Verified by` cells. Any other
  table row that names a requirement repeats its statement exactly. A table
  row that names several requirements, as a list or a range, repeats the
  union of their statements: every profile and every criterion that any of
  them states, or `profile gate` when none of them names a criterion.
- `Verified by:` names non-aggregate criteria only, companion criteria of
  other documents included. A profile's aggregate gate follows from
  `Profiles:` and is not written. A requirement whose only verifier is its
  profile gate states `Verified by: profile gate`. Core 04 §9.0 limits when
  a gate may be the sole verifier.
- A criterion's claim is stated by one `Claim: <profile_id>` line under it.
  Core 04 and Core 05 criteria carry no `Verifies:` line.
- In a reference list, a range `A..B` covers every declared identifier
  between its ends, suffixed identifiers included.

Appendix F §F.4 to §F.6 are generated from these statements and are not
edited by hand. The documentation checker `tools/docs/spec-trace.mjs`, run
by `make lint-markdown`, reports a missing or malformed trailer, an unknown
identifier, an aggregate gate named in a trailer, a non-gate criterion that
no trailer names, a criterion without exactly one `Claim:` line naming an
existing manifest, a table row that differs from its requirement's
statement or from the union of the statements it names, and an Appendix F
that differs from its projection.

These controls are important for document quality, linting, navigation, and change review. They are not implementation-conformance requirements and they are not part of the Base Profile Definition of Done.

Corpus-maintenance failures MAY still be enforced in CI, spec-lint, or editorial review. Such failures are editorial corpus failures rather than implementation-conformance failures.

For corpus maintenance, every contract-owner matrix row must populate `Requirement ID`, `Profiles`, and `Verified by`. Blank cells are corpus defects. Non-owner sections and appendices must either describe local consequences, realization examples, traceability, or historical context, or be promoted into the owner section.

## 6. System boundary

Cartulary is an incident-scoped, workbook-first investigation system for multi-user incident response work.

Cartulary is within scope for:

- incident workspaces,
- timeline capture,
- host and identity normalization,
- notes and artifacts,
- task requests, decisions, and structured coordination artifacts,
- evidence envelopes and blob-backed evidence,
- typed record relationships,
- tags,
- revision history and rollback,
- workbook views and saved views,
- optional reference-pack overlays,
- immutable snapshots and derived outputs when the Snapshot and Reporting Extension Profile is implemented,
- whole-incident export/import bundles when the Incident Portability Extension Profile is implemented.

The following are out of scope for current conformance unless a later normative document adds them:

- fully offline browser sync,
- multi-master replication,
- formulas, macros, merged cells, and spreadsheet computation engines,
- manual row-range grouping,
- unrestricted record-level ACL design,
- automatic entity merge based on fuzzy similarity alone,
- free-form user-defined grouping expressions,
- arbitrary field-picker rollback from historical snapshots.

## 7. Supported operating envelope

**REQ-00-013**
The implementation MUST support the following operating assumptions:

- a single incident workspace typically has 2 to 8 active users and MAY reach 25 active users,
- a serious incident MAY accumulate 1,000 to 20,000 timeline rows,
- a serious incident MAY accumulate hundreds to low thousands of host and identity records,
- a serious incident MAY accumulate tens of GB of evidence,
- initial deployments are single-tenant,
- “disconnected” means isolated deployment operation and MUST NOT be interpreted as a requirement for offline browser sync or multi-master replication,
- the default client is a browser UI,
- rough capture and progressive normalization MUST preserve original user-entered text,
- large binary evidence MUST NOT be stored inline in Postgres,
- optional reference packs MAY be present or absent by deployment and the core workbook MUST remain usable without them,
- report and presentation artifacts, when generated, MUST be renderable without remote runtime assets.
Profiles: base, reference_pack
Verified by: AC-043..AC-046

## 8. Canonical terms and identifiers

### 8.1 Core identifiers

**REQ-00-014**
- **`incident_id`**: stable identifier of the incident workspace boundary.
- **`record_id`**: stable identifier of a user-visible record envelope or other record-bearing object defined by this core.
- **`row_version`**: monotonically increasing version for a mutable record or mention row used by optimistic concurrency control.
- **`change_set`**: immutable attribution and transaction grouping unit for one committed user or system action.
- **mutation entry**: one reversible change target recorded within a parent `change_set`.
- **`history_entry_ref`**: stable opaque identifier emitted by record history for one row-centric logical history item that maps to exactly one reversible mutation target. Clients MUST NOT parse or synthesize it.
- **`view_schema_id`**: stable identifier of a built-in sheet or contract-backed system view.
- **`saved_view_id`**: stable identifier of a saved-view configuration scoped to an incident or system-owned seed.
- **`field_key`**: stable identifier of a contract-declared field in a view contract, import mapping, or API contract, or of a synthetic filter predicate declared by a view contract.
- **`client_txn_id`**: client-generated identifier used to correlate a batch of mutations with the user action that produced them.
- **`entity_mention_id`**: stable identifier of an entity-mention row captured from source text before or after explicit resolution.
- **`object_blob_id`**: stable identifier of a stored binary blob slot or authoritative object-metadata row.
- **`conflict_token`**: opaque server-issued token that binds one same-field conflict payload to one current saved-field version and one explicit resolution attempt.
- **`job_id`**: stable identifier of a background job exposed through the public API or live-update stream.
- **`cursor_token`**: opaque pagination token bound to one versioned list or view-query contract.
Profiles: base
Verified by: AC-116, AC-118, AC-123..AC-125, AC-127..AC-129, AC-452

### 8.2 Domain terms

- **record envelope**: the common record identity, version, attribution, and delete-state wrapper shared across first-class records.
- **primary record**: a user-visible record that owns a `record_id` and participates directly in linking, revisions, and projection materialization.
- **projection row**: a denormalized row materialized for a workbook sheet or system view. Projection rows are derived state.
- **saved view**: a user- or system-scoped workbook tab configuration over a projection or `view_schema_id`.
- **reference pack**: a separately versioned vocabulary, framework, registry, or enrichment dataset that is not incident data.
- **entity mention**: an observed textual reference captured inside another record before or without canonical normalization.
- **stub entity**: a host or identity record with its own stable identity whose normalization state is `stub`. In the current profile every host and identity record is created in that state, whether or not its identifiers are complete (Core 02 REQ-02-274).
- **canonical entity**: a host or identity record whose normalization state is `canonical`. The state is reserved in the current profile and nothing sets it (Core 02 REQ-02-274). Because no rule may distinguish it from `stub`, a requirement that names canonical entities applies to host and identity records in either state.
- **active entity**: a host or identity record that is neither soft-deleted nor merged away.
- **system view**: a contract-backed workbook surface whose semantics come from `view_schema_id`, not from visible labels.

### 8.3 Binding-mode terms

- **`mention_origin`**: a field contract in which typed or imported text creates `entity_mentions` rather than host or identity records.
- **`entity_origin`**: a field contract in which typed or imported text creates or updates a host or identity record directly.

## 9. Global invariants

**REQ-00-015**
Cartulary implementations MUST satisfy all of the following invariants:

1. The workbook metaphor lives at the view layer. Source data MUST remain disciplined relational state rather than independent sheet silos.
2. Behavior MUST follow explicit contracts and stable identifiers rather than visible tab names, column headers, or UI labels.
3. Rough capture and later normalization MUST preserve original analyst-entered text and provenance.
4. Every mutation MUST be attributable to an authenticated actor or an explicitly identified system process.
5. Projection rows, exports, overlays, and reports MUST derive from canonical source state or an explicitly versioned snapshot of canonical derivation state.
6. The client MUST address mutable rows by `record_id` and `row_version`, never by visible row position or displayed values.
7. Incident data and optional reference packs MUST version independently.
8. History MUST be authoritative at `change_set` plus mutation-entry granularity rather than row-snapshot granularity alone.
9. The public client/server wire contract MUST be versioned and keyed by stable identifiers rather than visible labels, displayed row positions, or storage-specific table names.
10. Optional overlays and enrichment MUST NOT block the primary capture path.
11. If the implementation cannot stay within one interaction of spreadsheet-style row creation and editing for the primary capture flow, it fails the design objective preserved from the source artifact.
Profiles: base, snapshot_reporting, reference_pack
Verified by: profile gate

### 9.1 Lifecycle state-machine notation

Cartulary MAY define an explicit lifecycle state machine only for a conformance-critical flow whose legal transitions, failure handling, or recovery semantics are not already fully determined by simpler field constraints.

Explanatory workflow sequences, lifecycle arrows, and illustrative diagrams in appendices are non-normative unless the normative core restates them as an explicit machine contract.

**REQ-00-016**
Any normative lifecycle machine MUST declare, at minimum:

- the closed set of machine states or machine conditions,
- the allowed events or transition triggers,
- required guards or preconditions for each transition,
- the authoritative persisted representation, including which structured fields or records determine the current state,
- when more than one persisted field, record, relation, or declared bridge rule determines the current machine condition, the deterministic derivation rule, the handling of contradictory persisted inputs, and the fail-closed behavior when no legal machine condition can be derived,
- the observable signals exposed to analysts, APIs, jobs, or logs,
- CI-verifiable conformance checks for happy path, terminal failure paths, illegal transitions, idempotent retry after simulated crash, and deterministic rerun from the same starting state.
Profiles: base
Verified by: AC-107..AC-111, AC-313

**REQ-00-017**
This notation is a specification pattern. It MUST NOT be read as a requirement to adopt a runtime finite-state-machine library or framework.
Profiles: base
Verified by: AC-107..AC-111

Representational lifecycle diagrams, sequences, and arrows that summarize a normative lifecycle machine are editorial aids. They remain non-normative, identify the owner section for the authoritative machine contract, and do not create additional implementation-conformance requirements.

**REQ-00-019**
If one normative lifecycle machine depends on another machine's result, the dependency MUST be expressed only through the other machine's contracted persisted state, declared bridge fields, or explicit terminal outcome. A lifecycle machine MUST NOT depend on another machine's in-memory state, UI-local state, background-worker-local state, or undeclared side effects.
Profiles: base
Verified by: AC-313

## 10. Source-preservation note

The exploratory artifact contained several mixed-status areas, especially around:

- the boundary between clipboard paste and file-based structured import,
- immutable snapshot and report generation,
- reference-pack refresh and distribution.

This core resolves those areas as follows:

- current closed behavior is expressed normatively here,
- optional extension profiles capture source behaviors that were described as important but not uniformly day-one,
- future-evolution questions, historical source-question material, and editorial backlog remain in Appendix E,
- the original artifact remains preserved in Appendix G.


## Complete incident portability adoption (2026-11-05)

The maintainer explicitly adopts Network Flow major 10/state 7, Incident Bundle
version 6, all-applied-unit committed provenance and historical selected graphs.
This coordinated amendment supersedes earlier current-line declarations of
Network Flow major 9/state 6, bundle version 5 and Network Flow portability
blocking. Earlier adoption records remain historical; no converter is adopted.

Core 01 REQ-01-685 through REQ-01-689 own committed provenance, streamed bundle
coordination, atomic publication and Recovery distinction. Network Flow section
30 owns its participant and selected-source semantics. Extensions owns scoped
member-stream participation, Graph Projection owns exact computation and scoped
publication, Reporting owns retained input/disclosure rules, and Core 04 owns
security and deployment admission. Typed contracts are downstream projections.
Completion requires independent transfer, operator restore, public API/browser
verification and compatible retained evidence; adoption alone is not validation.
