# Appendix A: Problem Framing, Rationale, Trade-offs, and Sanity Check

This appendix is **non-normative**.

It preserves explanatory context from the exploratory source artifact so future editors can see why the normative core was shaped the way it was.

## Inspector state and interaction rationale

Core 03 §2.3A and Design §12.7 distinguish saved observations, retained authoring,
read availability, and command admission. A panel is a presentation boundary,
not a transaction or cache boundary: independent Note association reads and
Evidence access failures must not erase readable siblings. Ordinary Details
uses explicit submission so reading, navigation, and field switching cannot
accidentally write. Timeline grid autosave and relationship token interactions
retain their independently owned behavior. Required blocked actions remain
discoverable under Core 01; concealment follows read authority, not editability.
These choices retire Timeline inspector scalar blur-save without adding a
compatibility mode, public route, or durable draft guarantee.

## Inspector connection rationale

This section explains the inspector connection and record-context entry
amendments adopted on 2026-12-02 in Core 00 through Core 04. It adds no
requirement.

The inspector is the row-context entry point for work that sits on top of rough
capture, so the amendment adds connections rather than surface area. The five
panels stay closed. R04 and R05 place deep structure, provenance, history and
conflict work in an adjacent inspector and treat routine modal forms as an
anti-pattern, while warning that always-on context clutters a dense grid. A
sixth panel would spend the 420-pixel dock on navigation that Workflow commands
already provide.

Pivots use one related-record predicate per target surface instead of a filter
per relationship field. No pivot target lists a relationship field as
filterable today, so every declared pivot was unexecutable. One predicate has
one meaning on every surface and is direction-agnostic across typed links and
reference fields. Per-field filters would have added a dozen field-specific
semantics for the same analyst question, "what is connected to this record".
For the same reason a pivot is named for its target surface only. A pivot
named for a role, such as a party's use as requester, would promise a narrower
result than the predicate returns.

A pivot names exactly one target surface. Sets that span several surfaces, such
as a note's source records, are therefore opened item by item through the
existing record locator instead of through a pivot that would have to pick one
surface or invent a mixed-type view.

The registry keeps a key only for a distinct behavior: its own route or route
action, a specialised multi-step flow, or navigation. About fifty registered
groups named one ordinary field edit each, and the client already performs
those edits through one Details path. They are removed, and one binding per
hosting panel stands for ordinary editing. Seven more groups were reads of one
field that Details already shows; they are removed too. Handoff and Status
Review therefore show their open tasks, decisions, and risks as fields of the
row. A related-record pivot from those rows would also return records linked
for other reasons, which would misstate a checkpoint. R02 places cross-row
awareness in saved views, which remain the live queue.

Every key has one complete binding, with no wildcard family and no default to
inherit. Families let seventeen keys ship with no defining row. Three keys
keep named variants, because their read owner or seed really differs by
surface, and a variant may differ in nothing else.

Profile-owned workflows are reached by hand-off, not hosted in the inspector.
R01 and R03 show comparable tools launching row-level work from the row itself
and losing coherence when launch points scatter across the window. They also
show heavy derived views, such as graphs, reports and framework summaries, as
case-scoped surfaces that a row only seeds. Hosting profile UI inside Record
would add a hidden sub-workspace, which Core 01 already forbids. A hand-off
keeps the profile's own authorization, state and failure handling in one place.

Record-context entries live outside `inspector_config_v1` so that claiming a
profile never changes Base discovery. They are omitted, not disabled, when
unavailable, which keeps an unclaimed profile invisible. The registry is
Core-owned and binds each row to a route family the profile already declares.
A contribution kind in the Extensions subsystem would have changed every
profile's backup binding digest to describe one button. The seed is the
selected record identifier and stays inside the application origin. Only the
Import source entry is defined. A Network Flow entry is deferred: its
workspace has no row view that a record could seed.
R01 and R03 document record-launched lookups that send indicator values to
third parties and store keys in shared files; the amendment keeps that class of
integration prohibited.

The grid-library reports support keeping heavy interaction outside cells. R08
describes rich in-cell React UI as working against the grid engine. R09 shows
that replacing a row object closes an open editor and that an outside pointer
press commits it, so inspector refresh must not churn grid rows. No report
covers docking, narrow viewports or focus return between grid and panel; those
rules rest on `docs/design.md` §7.

### Closure rationale, Units D to M

This subsection explains closure Units D to M, adopted on 2026-12-03. It adds
no requirement. The tracker,
`inspector-workflow-connections-refactor-tracker.md`, is archived in
`docs/archive/archive-3.tar`.

One region instead of more pivots. A record could show what references it
only through the pivots on Hosts, Identities, Evidence, Parties and
Assessments. Completing that by rule would need the related-record predicate
on ten more surfaces and up to a dozen navigation commands per record, each a
jump to another grid that may come back empty. R05 reports that spreadsheet
users spend about 40% of their time on information-seeking detours and
recommends peeks over jumps (R05 L65–71; R04 L209). R04 and R05 also warn
that always-on overlays become clutter (R04 L235; R05 L221). The Referenced
by region is therefore one collapsed list in Relationships that is read only
when expanded. Pivots stay for sets that need a grid: the Timeline rows on a
host, the observations of an indicator.

Links only. The region lists what Links stores. A few direct references are
scalars with no link, such as the party references and an assessment's
subject. Listing them would need a storage change with backfill. The
existing pivots already reach each of them, so the region says what it omits
and names the command that covers it.

Evidence in one write. The earlier Timeline path created the Evidence row and
then attached it with a second write, so a failed second write left an
unlinked row and a pending retry. A create-only anchor makes the link part of
the create, as the coordination source input already does, and lets Hosts,
Identities and Task Requests request evidence without a new route. The anchor
is not a field, so it adds no column, cell editor or patch target.

Merge candidates from the whole incident. A duplicate is often not in view
when a reviewer decides to merge, because the working query hides it. The
existing entity-candidate read already applies the merge eligibility rule, so
the candidate list uses it and no route changes.

No write-back. A task created from a handoff or status review is not written
into that record's open-task or blocked-task field. Those fields are
checkpoint statements authored by the person who signs them, and a source
link must not imply them. The new task appears on its source through the
Referenced by region. Practitioner sources ask for the link between an
action and the decision that approved it (R06 L628; R07 L420), which the
Decision seed variant gives without writing to the source.

The registry decides what can be created. Core 03 REQ-03-256 named source
surfaces and targets that the Core 01 registry never offered, so a MUST
promised more than any client could provide. It now defers to the registry.
The coordination matrix gains only the three pairs that the coordination
rhythm already draws: a call that feeds a handoff, and a handoff or status
review that feeds a lesson. Hosts, Identities, Evidence and Notes stay
outside it because no documented workflow starts a coordination record
there.

Findings as a create target. Findings could be created only from their own
sheet, so the records that support a finding were linked by hand afterwards.
The command seeds the supporting reference from Timeline, Evidence,
Indicators, Assessments and Investigative Queries, and it is absent while
the optional Findings surface is not implemented.

What stays out. Comparable desktop tools send indicators to third parties
through quick-link buttons, keep API keys in the case file, and freeze on
synchronous lookups (R03 L917–930, L1022, L1036; R01 L639, L1243).
Practitioner sources want enrichment to be optional, asynchronous and
non-destructive (R06 L494; R07 L339). Core 04 REQ-04-173 states exactly what
is prohibited and what an extension profile must meet first. Custody events
stay out because the workbook holds custody state and references and is not
the custody system (R06 L84, L129; R07 L68). A normalization command stays
out because no behavior reads the `canonical` state, so a command would set
a value with no consequence; Core 02 REQ-02-274 reserves the value until an
amendment gives it a meaning. Inconsistent Evidence gets no repair command
because the ordinary lifecycle edit and attachment already correct it, and
Core 03 REQ-03-327 only names them. A report flag on the row stays out
because such flags drift from the report they feed (R01 L1116; R03 L768).

Core names the entry; the destination owns the meaning. A hand-off row names
a seed, an eligibility rule and a destination. Core stores the destination's
entry target as an opaque token, and the destination validates the value
under its own contract. A destination profile therefore learns nothing about
inspector keys, and with a field-value seed nothing about record identifiers,
while Core learns none of the profile's filter grammar. Seed fields are a
closed list of short scalar fields so that free text an analyst pasted cannot
reach a profile. The shape was widened before any row needs it so that the
first profile entry is one registry row and one owner declaration, with no
new mechanism.

Network activity from an Indicator. Practitioner sources expect a pivot from
every major entity (R06 L494–500). The entry starts from an IP Indicator
because its normalized value is canonical and immutable; a Host has no IP
field and Timeline address text is free text an analyst typed. The workspace
receives the address as an ordinary, removable endpoint filter and searches
every active table, so an empty first table is not read as absence. It starts
no graph, because a graph query is audited and an arrival is not the analyst
asking for one. The change is a Network Flow minor version: it adds no route
and no wire member, so discovery, the client support major and the backup
proof stay as they are.

Where the research is silent. The reports are silent on backlinks as a
concept, bulk name resolution, graph-to-row return and a "cite in report"
action. Those decisions rest on the Core rules.

## 1. Executive summary

I recommend a **modular monolith**: a browser-based workbook UI backed by **Postgres as the source of truth** and **S3-compatible object storage** for binary evidence, packaged for three-container deployment in the smallest useful form. The core design thesis is that the spreadsheet metaphor should survive **at the view layer**, not at the storage layer: analysts work in sheet-like grids, while the system stores normalized records, typed relationships, revisions, versioned reference packs, and evidence metadata underneath. Built-in sheets should remain intentionally few, with additional tabs expressed as saved or system views over the same projections rather than new storage silos. The key mechanism is **capture first, structure later**: a timeline row can be created with partial facts and unresolved host/account strings, and those rough tokens are preserved as first-class records until another analyst resolves them into canonical hosts and identities. That preserves the low-friction spreadsheet feel without collapsing into an uncontrolled spreadsheet. The system justifies replacing Excel by adding capabilities spreadsheets handle badly: **explicit links across events/entities/evidence, reliable search/correlation, attributed edits, revision history, rollback, binary evidence attachment, and self-contained report/export snapshots**. Reports and presentation artifacts should be generated from immutable incident snapshots using the same canonical derivation layer as operator-facing views, so UI and export do not drift. If the product cannot get within one interaction of Excel for creating and editing rows, it will fail regardless of how good the schema is.


## 2. Problem framing

The SOD exists because it is operationally honest. Excel does four things extremely well in an M365 incident response workflow: it is familiar, it is instantly shareable, it tolerates incomplete information, and it lets analysts type directly into cells with almost no ceremony. That is not a cosmetic advantage; during active IR, it is the difference between capturing a fact now and intending to capture it later.

Replacing it is hard because most purpose-built systems optimize for structure before speed. They assume records should be created through forms, validation should happen up front, and relationships should be explicit at entry time. That is exactly backwards for live investigations, where the first useful version of a fact is often messy: “probably jdoe on WS-023 via VPN; screenshot attached; time maybe 09:14.” A good replacement must preserve that immediacy while adding structure later.

The primary jobs-to-be-done are different by role:

- **Front-line analysts** need to capture observations fast, paste blocks of data, attach screenshots/files, and keep working when facts are incomplete or uncertain.
- **Incident commanders / leads** need shared visibility, common views, rapid filtering, a trustworthy timeline, and awareness of what has or has not been normalized.
- **Reviewers / report writers** need lineage, edit attribution, stable references, evidence retrieval, and the ability to inspect or revert mistaken changes.

Low-friction capture is the make-or-break requirement because IR work is lossy under stress. If an analyst has to leave the grid, open a form, satisfy validation, or decide where a fact “belongs” before typing it, the system is already worse than the workbook it is trying to replace.


## 3. Design principles and assumptions

### Assumptions

- A single incident workspace usually has **2–8 active users**, occasionally up to **25**.
- A serious incident may accumulate **1k–20k timeline rows**, **hundreds to low thousands** of host/identity records, and **tens of GB** of evidence.
- Deployments are **single-tenant** initially.
- “Disconnected” means the deployment can run in an isolated environment; it does **not** imply fully offline browser sync or multi-master replication.
- The default client is a **browser UI**, not a desktop app.
- The system must support **rough capture first** and **progressive normalization** without losing original user-entered text.
- Timeline visible cells are operational source text. Framework, entity, indicator, tag, and evidence structure should be derived into inspector-side records or hidden fields instead of rewriting the analyst-authored cell strings.
- Binary evidence may be large; it should not be stored inline in Postgres.
- Optional reference packs such as framework mappings, type registries, and enrichment datasets may be present or absent by deployment; the core workbook must remain usable without them.
- Report and presentation exports may need to run in disconnected environments and therefore cannot require remote runtime assets.

### Design principles

1. **Grid first, forms second.**\
   The primary interaction model is a workbook-like grid with inline editing, keyboard navigation, and paste. Forms belong in a side inspector for enrichment, not as the default path.

1. **Capture first, structure later.**\
   Rough rows, unresolved host/account strings, uncertain timestamps, and ad hoc notes are valid first-class records. The system must preserve raw input and support later normalization.

1. **Collaborative editing with attribution by default.**\
   Every mutation must be tied to an authenticated user and written with revision history. Collaboration cannot assume single-user ownership of a row.

1. **Preserve context during live investigations.**\
   Common actions—create row, attach screenshot, link host, inspect history—must happen without forcing the analyst into full-page navigation or modal-heavy flows.

1. **Operational simplicity beats architectural purity.**\
   Put the complexity in the data model and UI behavior, not in distributed infrastructure. Prefer a modular monolith over microservices.

1. **Views may be denormalized; source data may not be sloppy.**\
   Spreadsheet-style sheets should be projections over disciplined source tables, not the source of truth themselves.

1. **Few built-in sheets, many saved/system views.**
   The workbook should expose a small set of core tabs. Indicators and assessments can remain contract-backed system views even when backed by first-class records; required base-profile workbook surfaces, including Task Requests and Decisions, are canonically the standardized `view_schema_id` surfaces, and implementation-owned `scope='system'` saved views remain additive presets only; pack-dependent framework overlays are not standardized workbook surfaces in the current profile, and any future ATT&CK, D3FEND, VERIS, or similar workbook surface belongs in a dedicated extension profile with its own explicit contract.

1. **Reference packs and enrichment are optional overlays.**
   Framework mappings, type registries, and other enrichment datasets must be versioned separately from incident data and cannot sit on the hot capture path.

1. **Behavior follows explicit contracts, not labels.**
   View semantics, computed columns, and write-back rules must be keyed by stable identifiers such as `view_schema_id`, not by visible tab names, column headers, or UI control names.

1. **One canonical derivation layer feeds every derived surface.**
   Visualizations, report sections, framework rollups, and exports should reuse the same extraction/query logic so filters and counts do not drift between UI and output.

1. **Keep live collaboration broad; apply withholding at export time.**\
   Analysts, reviewers, and incident leads need shared visibility inside a live incident workspace. When an incident affects multiple parties, recipient-specific withholding should happen on immutable snapshots and exported artifacts through deterministic redaction policy rather than by hiding live workbook content or adding generalized record-level ACLs.

## 13. Trade-offs, risks, and rejected alternatives

### Rejected approach 1: strict normalized forms-first application

This is the easiest backend to design and the easiest schema to keep “clean.” It is also the fastest way to lose analyst adoption. Forcing users to decide whether a rough fact is a timeline item, host, identity, or note **before typing it** is exactly the wrong interaction model for live IR.

### Rejected approach 2: single-user local notebook/tool

Single-user notebooks can be fast and flexible. They also fail the collaboration, attribution, shared visibility, and evidence governance requirements. That makes them a poor replacement for an M365-hosted workbook that multiple analysts already use simultaneously.

### Recommended approach: spreadsheet-like grid on top of relational source tables

This is the hardest option to implement well, but it is the only one that attacks the actual problem. It preserves near-spreadsheet entry friction while adding the relational and audit capabilities that justify migration.

### Why the current profile chooses live-authorized pagination

Live-authorized pagination is the safer current-profile choice for operational workbook and list surfaces. It keeps every continuation request behind current session, route, membership, and visibility checks, avoids retaining large in-process row snapshots, and makes cursor tokens continuation hints rather than authorization caches. Immutable snapshot-stable pagination remains appropriate only for explicit snapshot/reporting artifacts or a future opt-in route family whose authorization and resource-budget rules are specified separately.

### First-deployment-admin bootstrap: why the current profile chooses a deployment-local manifest

A setup-page wizard or other unauthenticated bootstrap route would move first-admin creation onto the public surface and would create avoidable ambiguity around trust, replay, and one-time semantics. The deployment-local manifest approach keeps the runtime contract small and deterministic: the application reads one operator-supplied file at startup, validates one exact schema, records one completion marker, and then hands the created account into the ordinary local-auth and MFA lifecycle.

CLI-only bootstrap, direct environment-variable user creation, and manual database writes were also rejected as the normative contract. Those can remain helper-tooling strategies that produce the same manifest artifact, but they are not second runtime mechanisms. That choice better matches disconnected or low-infrastructure deployments, the portable workbook-centric operating posture visible in SoD-style practice, and the local-file administration patterns seen in tools such as Aurora and Kanvas.

### Hardest implementation risks

1. **Write-back correctness from denormalized cells to normalized source tables.**\
   This is where bugs will hide. Relationship cells cannot be implemented as naive string fields.

1. **Concurrency UX.**\
   Field-level optimistic merge is manageable; same-cell conflicts need careful UX to avoid annoyance or silent data loss.

1. **Projection freshness and rebuild discipline.**\
   Projection tables must be treated as disposable caches and consistently rebuilt on change.

1. **Entity resolution UX.**\
   If resolving rough host/account strings feels slow or unclear, analysts will stay in unresolved text forever.

1. **Grid performance at realistic incident sizes.**\
   Virtualization, batched mutations, and projection indexing are not optional.

1. **Allowing view behavior to depend on headers, labels, or duplicated derivation logic.**
   If UI views, framework overlays, and exports each implement their own extraction rules, the product will drift into brittle inconsistencies.

### One more rejected alternative: full CRDT/Google-Sheets-style cell engine

It is possible to build a true collaborative cell engine. It is also the wrong place to spend complexity budget for this product. IR needs auditable records, typed links, and rollback more than it needs character-by-character co-editing of the same cell.


## 14. Comparison table

| Dimension                 | Excel-based SOD              | Proposed system                                                    | Typical single-user IR notebook/tool |
| ------------------------- | ---------------------------- | ------------------------------------------------------------------ | ------------------------------------ |
| Entry friction            | Excellent                    | **Near-Excel by design; must be close enough to be credible**      | Good for one user                    |
| Collaboration             | Good in M365                 | **Strong: shared views, presence, live updates, attributed edits** | Weak                                 |
| Structure / relationships | Weak, implicit               | **Strong: typed links, canonical entities, unresolved mentions**   | Medium                               |
| Auditability              | Weak                         | **Strong: per-user revisions, change sets, rollback**              | Medium                               |
| Evidence handling         | Weak; attachments awkward    | **Strong: object-backed evidence linked to rows/entities**         | Medium                               |
| Search / correlation      | Weak beyond filters          | **Strong: links, aliases, FTS, relation-driven navigation**        | Medium                               |
| Deployment simplicity     | Excellent if already in M365 | Good: 3-container footprint                                        | Good locally, poor for teams         |
| Training burden           | Very low                     | Moderate but workbook-shaped                                       | Moderate                             |
| Rollback / versioning     | Weak and workbook-wide       | **Strong: row-centric history with mutation-entry rollback**        | Variable                             |
| Data discipline           | Low                          | **Balanced: fast capture with progressive structure**              | Medium                               |

The proposed system does **not** need to beat Excel on raw familiarity. It **does** need to clearly beat Excel on **relationships, evidence handling, auditability, rollback, and collaborative visibility**, while staying close enough on entry speed that analysts do not resent it.


## Design sanity check

- **Does the design preserve spreadsheet-like low-friction entry?** Yes — the grid is the primary UI, row creation is inline, and unresolved mentions allow rough entry without forms.
- **Does it support multi-user concurrent editing?** Yes — WebSocket presence plus field-level optimistic concurrency, row versioning, and stable `record_id` binding.
- **Does it support progressive structuring of partial data?** Yes — rough rows and unresolved mentions can later resolve into canonical hosts and identities.
- **Does it support explicit links between events, identities, hosts, artifacts, evidence, and compromise assessments?** Yes — typed `record_links` are first-class, evidence is modeled as a lifecycle-aware envelope, and assessments are incident-scoped records rather than static flags.
- **Does it keep incident data portable while making framework and enrichment overlays optional?** Yes — incident data and reference packs are separated, and missing packs degrade overlays rather than blocking capture.
- **Does it prevent UI/export drift?** Yes — views, overlays, and exports are contract-backed and share a canonical derivation layer or immutable snapshot boundary.
- **Does it provide attribution, version history, and rollback?** Yes — every mutation writes `change_sets`, `change_set_mutations`, and row-centric `record_revisions`, and rollback is an attributed new change.
- **Can it run as a standalone portable deployment?** Yes — the recommended footprint is app + Postgres + MinIO containers with explicit pack and export roots.
- **Does the proposed UI feel closer to Excel than to a ticketing system?** Yes — the main surface is a workbook grid with direct typing, paste, sheet views, and overlays that stay within the workbook mental model.
