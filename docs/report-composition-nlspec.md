---
title: Cartulary Report Composition NLSpec
status: adopted/current
document_class: nlspec
profile: snapshot_reporting
document_version: 2.16.0 schema_id: cartulary.report_composition_nlspec.v1
---

# 1. Status, Scope, And Authority

This NLSpec defines Report Composition, the deck builder of the Snapshot and
Reporting Extension Profile. An analyst builds a slide presentation of an
incident, sees it drawn as it will print, and exports it as a PDF. Version 2.0.0,
adopted on 2026-12-16 and recorded in Appendix J, replaces the 1.x composition
model; no 1.x document, version, preview or route is carried forward.
Version 2.1.0 adds the `report_builder` incident workspace (REQ-RC-140), a
document minor under Extensions Table 14-B that keeps contract major `3`.
Version 2.2.0 adds three builder rules for the drawing editor to REQ-RC-141;
it keeps contract major `3`.
Version 2.3.0 adds the builder's Phase 8 tools: dimming (`dimmed` on a
block and `dimmed_boxes` on a diagram, REQ-RC-107), offers to update or
keep copied text (REQ-RC-106), drafted maps (REQ-RC-143), arrows that wait
for their ends (REQ-RC-116), and `file_sha256`, which ties an image block's
crop, covers and marks to the file they were set on (REQ-RC-120,
REQ-RC-123). A block holds up to 200 sources. The v2 document and contract
major `3` had not been released, so the new members are part of them under
a pre-release cutover: a deck stored before 2.3.0 is not a supported input.
Version 2.3.1 offers `Update` only where it changes a block (REQ-RC-106);
it changes no member or route.
Version 2.3.2 refuses a Gantt chart's `excludes` statement (Table 9-A) and
corrects wording found in review; it changes no member or route.
Version 2.4.0 bounds a 16-bit source image at 20 million pixels
(REQ-RC-123), runs one export attempt per process (REQ-RC-131) and refuses
a new export while an incident's stored exports hold 5 GiB (REQ-RC-130); it
adds Table 15-A code `composition_export_storage_exceeded` and changes no
member or route.
Version 2.5.0 bounds a progressive JPEG source image at 30 million samples
and reads a JPEG by its marker segments (REQ-RC-123); it changes no member,
route or error code.

Version 2.6.0 adopts FU-2 and FU-3 on 2026-12-18. It pins diagram layout,
distinguishes layout failures, permits verified image reuse and applies
the shared download rules.

Version 2.6.1 clarifies source availability, map comparison, image
eligibility and source metadata under FX-S1 in Appendix J. Routes, the
document schema, limits and error codes stay unchanged.

Version 2.7.0 adds two diagram types, the bar and line chart and the pie chart,
with their bounds in Table 9-A; it changes no member, route or error code.
Version 2.8.0 adds the deck icon list (REQ-RC-119, Table 9-C): a flowchart box
draws a listed icon from glyphs that ship with the slide kit, and Table 9-A
keeps refusing every other icon; it changes no member, route or error code.
Version 2.9.0 adds three diagram types, the quadrant chart, the Sankey and the
fishbone, with their bounds in Table 9-A and the Sankey's link color in
REQ-RC-112; it changes no member, route or error code.
Version 2.10.0 draws text without variation selectors (REQ-RC-108): a deck's
fonts hold one form of each character, so a selector is stored and not drawn; it
changes no member, route or error code.
Version 2.11.0 stores a text block's content as paragraphs, code blocks,
lists and strips whose text members hold characters only (Tables 7-F1 to
7-F1h, REQ-RC-100, REQ-RC-102 and REQ-RC-109), in the deck document
`cartulary.report_composition.v3`. Contract major `3` had still not been
released, so the new form replaces the `markdown` member under a
pre-release cutover: a deck stored as v2 is not a supported input, and
nothing converts or removes one, because no deployment holds a deck. It
changes no route or error code.
Version 2.12.0 lets a code block name its language (Table 7-F1b,
REQ-RC-100a): a block whose `language` is a name of Table 4-C's
`code_language` draws its text colored by kind of token. Contract major `3`
had still not been released, so `language` joins the deck document
`cartulary.report_composition.v3` under a pre-release cutover: a document
whose code block lacks the member is not a supported input, and nothing
converts one, because no deployment holds a deck. It changes no route or
error code.
Version 2.13.0 ends the forms that the builder's text field read from
typing (REQ-RC-109): a character typed or pasted into a text block is stored
as that character, and the builder's commands give text its forms. It changes
no member, route or error code.
Version 2.14.0 adds the table to a text block's content (Tables 7-F1, 7-F1i and
7-F1j, REQ-RC-100b), beside the paragraph, the code block, the list and the
strip. Contract major `3` had still not been released, so the new kind of node
joins the deck document `cartulary.report_composition.v3`. Every document that
was valid stays valid. It changes no route or error code. Cells copied from the
workbook or from a spreadsheet paste as a table (REQ-RC-109).
Version 2.14.1 is an editorial patch: the sentence on version 2.3.0 no longer
names a migration, because Core 01 §2.1A refuses every database that could hold
an older deck.
Version 2.15.0 lays out flowcharts and state diagrams with the slide kit's own
layout in place of ELK (REQ-RC-115). Their boxes stand in other places than
before unless a box was placed by hand. It says how their arrows are drawn
(REQ-RC-115a). It changes no member, route or error code.
Version 2.16.0 says how closely an exported page agrees with the builder's
slide (REQ-RC-132a), now that the renderer draws without a web browser
(Reporting REQ-RPT-119). It changes no member, route or error code.

**REQ-RC-001**
This NLSpec owns:

- the deck document `cartulary.report_composition.v3` (§7) and its text, diagram
  and image members (§§8 to 10);
- the deck resource, its saving and its retirement (§§5, 6, 12);
- the route family under `/api/v1/incidents/{incident_id}/report-compositions`;
- how an image block shows an evidence file, and how an export makes its pixels
  from that file, a crop and covered areas (§10);
- exports: the Job kind `snapshot_reporting.composition_export_v1`, its PDF and
  the retention of exports (§11);
- the limits and the fixed rules of decks (§§13, 14), and the builder's
  conformance boundary (§12).

**REQ-RC-002**
This NLSpec MUST NOT own snapshots, report templates, export models, redaction,
release tuples, release approval or publication, Reporting render bundles,
evidence records and their stored files, the renderer installation, the render
sandbox policy, or the Core route envelope. Those remain owned by Core 01,
Core 04, the Evidence operations of Core 01 and `docs/reporting-subsystem-nlspec.md`.

**REQ-RC-003**
A deck is not release input. Reporting MUST NOT read decks, and a deck MUST NOT
read or bind a snapshot. A deck is internal: no route of this NLSpec shares a
deck or an export outside the deployment's incident members.

**REQ-RC-004**
When this NLSpec conflicts with Core 00 through Core 04 outside Report
Composition, the conflict is a defect in this NLSpec. When it conflicts with
`docs/reporting-subsystem-nlspec.md`, the owner boundary in Table 1-A decides
where the defect is.

**Table 1-A. Owner Boundary**

| Area | Owner | Boundary rule |
| --- | --- | --- |
| Route envelopes, error envelope, idempotency, cursor paging, common Job resource | Core 01 | This NLSpec names route-specific members, codes and effects only. |
| Incident roles, authorization, deployment-admin limits, security acceptance, the fixed rules of §14 | Core 04 | This NLSpec imports role names and creates no other access model. Core 04 owns the §14 rules; §14 points to them. |
| Evidence records, stored files, quarantine, preview eligibility, preview handles | Evidence operations of Core 01 | The builder shows an image through Evidence's ordinary preview. The export Job reads an evidence file only through the Evidence reader port (§10). Neither changes a record or a file. |
| Renderer installation, render sandbox policy, toolchain pins | Reporting §§20, 24.3 | Exports render through the installed renderer under that policy and those pins. The deck document and the export Job are this NLSpec's. |
| Rendered SVG safety subset | Reporting Table 24-E | Generated reports use it unchanged. Decks use the deck SVG list of §9.4, which this NLSpec owns. |
| Deck document, deck routes, exported images, exports | This NLSpec | No other document redefines them. |
| Domain vocabulary | `docs/domain.md` | Terms are added there before they are used here. |

**REQ-RC-005**
The deck document is the only stored form of a deck. Slidev Markdown, SVG
drawings, PDFs and exported image pixels are derived from it and MUST NOT be stored
or edited as deck content.

**REQ-RC-006**
Several people typing in the same slide at once, comments, custom themes,
speaker-notes windows, PowerPoint output, written documents and sharing outside
the deployment are future-only in this revision.

# 2. Normative Language And Document Discipline

**REQ-RC-007**
The key words **MUST**, **MUST NOT**, and **MAY** are normative in this NLSpec. **MUST** and **MUST NOT** define conformance requirements. **MAY** defines optional behavior only when omission behavior is explicit in the same requirement, table row, or immediately following paragraph.

**REQ-RC-008**
The word `default` defines the required value or behavior used when an optional member is omitted and omission is valid.

**REQ-RC-009**
A conforming implementation MUST treat object member names, schema identifiers, route path segments, validation codes, reason codes, role tokens, and closed-vocabulary values as exact Unicode code point sequences. It MUST NOT apply case folding, trimming, locale comparison, or Unicode normalization unless this NLSpec names the exact operation.

**REQ-RC-010**
Accepted normative prose MUST NOT use open delegation phrases. A delegation is valid only when it names the exact owner document, schema, algorithm, route convention, or future-only boundary that closes the behavior.

**REQ-RC-011**
A defaulted member omitted from a route request MUST be materialized before
validation. Stored deck documents and export documents contain no defaulted
members: every member of §7 is present.

# 3. Purpose And Non-Goals

**REQ-RC-012**
Report Composition MUST help an incident's analysts build a clear slide
presentation of what happened, quickly, from the incident they already have.
The analyst decides what the slides say and how they look.

**REQ-RC-013**
A deck MUST be data: one `cartulary.report_composition.v3` document, drawn by
the slide kit in the builder and by the renderer for export (§§9, 11). The
builder's drawing and the export's pages come from the same document, the same
stylesheet and the same diagram profile.

**REQ-RC-014**
A deck MUST NOT change workbook records, evidence records or files, snapshots,
templates or releases. Content an analyst inserts from the incident is copied
into the deck, so the deck holds everything needed to draw it and cannot change
behind the analyst's back.

**REQ-RC-015**
This NLSpec MUST NOT introduce the non-goals in Table 3-A.

**Table 3-A. Non-Goals**

| Non-goal | Required omission behavior |
| --- | --- |
| Rules about content | No rule requires a deck to contain, cite, mark or structure anything. §14 is the complete list of rules a deck must follow, and each protects a person or a system. |
| Workbook or evidence mutation from the builder | Deck routes MUST NOT create, update, delete, reorder or annotate workbook records, evidence records or evidence files. |
| Release flow | Decks have no approval, redaction, recipient partition, publication or release binding. |
| New access model | Deck access uses incident roles only. There are no deck-level, slide-level or block-level access lists. |
| Builder implementation prescription | Component libraries, editor internals and visual design beyond the slide kit's drawing are outside this NLSpec. |

# 4. Concepts And Identifiers

**REQ-RC-016**
The terms in Table 4-A have the meanings defined here inside this NLSpec.

**Table 4-A. Concepts**

| Term | Definition |
| --- | --- |
| `deck` | An incident-scoped slide presentation. "Report composition" is its technical name in routes, schemas and storage. |
| `deck resource` | The server resource that holds one deck's title, its current document and its `draft_version`. |
| `deck document` | The `cartulary.report_composition.v3` value: the slides. |
| `slide` | One page of a deck: a title, notes and one to three rows. |
| `row`, `column` | The slide's grid. A row holds one to four columns whose widths add up to 12. |
| `block` | One item in a column: text, a diagram or an image. |
| `step` | A reveal step. Step 0 shows at once; a block, mark or diagram part with a higher step appears on that click. Steps only add. |
| `mark` | A box, arrow or label drawn over a diagram or an image. |
| `cover` | An area of an image that an export removes from its pixels (§10). |
| `export` | One PDF of a deck, with the exact document it was made from (§11). |
| `slide kit` | The shared drawing code that draws a slide in the builder and in the renderer. |

**REQ-RC-017**
This revision defines the identifiers in Table 4-B. Each identifier MUST have the owner and use shown in the table.

**Table 4-B. Closed Identifiers**

| Identifier | Kind | Owner section | Required use |
| --- | --- | --- | --- |
| `cartulary.report_composition.v3` | document schema | §7 | The deck document. |
| `cartulary.report_composition_resource_view.v2` | route schema | §6 | A deck resource with its document. |
| `cartulary.report_composition_list_item.v2` | route schema | §6 | A deck resource without its document. |
| `cartulary.report_composition_export_view.v1` | route schema | §11 | One export. |
| `snapshot_reporting.composition_export_v1` | Job kind | §11 | The export Job. |
| `snapshot_reporting.composition_export_worker_v1` | worker kind | §11 | The export Job's only worker. |
| `snapshot_reporting.composition_export.slide.v1` | progress unit | §11 | One slide drawn by the export Job. |

**REQ-RC-019**
The identifiers `composition_id` and `export_id` are opaque and server-assigned, and never change. Clients MUST NOT parse them.

**REQ-RC-019a**
Route requests, route responses, deck documents and export documents MUST import the Reporting §§8 and 10 JSON and scalar rules for UTF-8 decoding, duplicate JSON member rejection, explicit `null` handling, closed-object handling, canonical JSON serialization, `identifier`, `timestamp`, `sha256_hex` and `finite_integer`, unless Table 4-C defines a narrower contract. A duplicate JSON object member at any depth MUST fail before route side effects with validation code `composition_schema_invalid`.

**Table 4-C. Scalar and grammar contracts**

| Contract | Definition |
| --- | --- |
| `positive_integer` | Reporting `finite_integer` with value in `[1, 9007199254740991]`. |
| `share` | `finite_integer` from 1 to 12, or `null` for automatic. |
| `local_id` | JSON string of 1 to 64 characters from `A`–`Z`, `a`–`z`, `0`–`9`, `_` and `-`. |
| `diagram_ref` | JSON string of 1 to 128 Unicode scalar values without Unicode controls (general category `Cc`) or whitespace: a Mermaid box ID, or an arrow ID written with Mermaid's `id@` syntax. |
| `color` | One of `red`, `blue`, `navy`, `grey`, `dashed`. Colors carry no meaning of their own. |
| `line_text` | JSON string without Unicode controls (general category `Cc`: C0, U+007F and C1). Length is counted in Unicode scalar values. |
| `block_text` | JSON string whose only controls are LF (U+000A) and HT (U+0009). CR is invalid; line ends are LF. Length is counted in Unicode scalar values. |
| `inline_text` | A `block_text` of at least 1 scalar value without LF: one line of characters. HT is valid. |
| `code_language` | One of `powershell`, `shell`, `kql`, `spl`, `log`, `json`, `sql`: PowerShell, a Unix shell, the Kusto Query Language, the Search Processing Language, the lines of a log, JSON and SQL. |
| `client_txn_id` | Nonblank JSON string of at most 128 UTF-8 bytes without Unicode controls (general category `Cc`). Its identity is exact. |

**REQ-RC-019b**
Every request-envelope member with a declared default in Tables 6-B, 6-C and
11-A MUST materialize to that default before validation. Members of the deck
document have no defaults: every member of Tables 7-A to 7-H MUST be present,
and an omitted member fails with validation code `composition_schema_invalid`.

**REQ-RC-019c**
Canonical JSON remains imported from Reporting until a Core owner adopts a shared canonical JSON profile. A later Core-owned profile MAY replace the owner document only if it preserves the canonical bytes of every conforming document.

**REQ-RC-019d**
A route request body MUST NOT contain U+0000 in any member name or string value, at any depth. A body that does MUST fail with `400` / `invalid_request` and validation code `composition_schema_invalid` after Core 01 body admission (REQ-01-715) and before any other member validation, idempotency lookup or effect. `details.field` names the top-level member whose value holds it; U+0000 in a top-level member name is not attributable. No stored document, route receipt or response holds U+0000.

# 5. Deck Lifecycle

**REQ-RC-020**
A deck resource MUST be scoped to exactly one `incident_id`, fixed when it is
created.

**REQ-RC-020a**
Closing an incident MUST NOT end deck work. On a closed incident, decks MAY be
created, saved, retired and exported under the same roles as on an open
incident. A deck changes no incident source state
(REQ-RC-014).

**REQ-RC-021**
A deck resource MUST hold one current document and one `draft_version`. The
resource is created with `draft_version=1`. A successful save MUST increment
`draft_version` by exactly one.

**REQ-RC-022**
Saving and retiring MUST carry `base_draft_version`. If it does not equal the
current `draft_version`, the request MUST fail with `409`,
`error.code='conflict'` and validation code `composition_draft_version_conflict`,
whose details carry `current_draft_version`. The builder uses it to merge (§12).

**REQ-RC-022a**
A deck resource MUST have a `title`: a `line_text` of 0 to 200 scalar values. A longer title is not a document limit: it fails as every other invalid request member does, with `composition_schema_invalid` naming `title`.
The title belongs to the resource, not the document, so renaming changes no
document bytes.

**REQ-RC-027**
Retiring a deck ends its editing and refuses new exports (REQ-RC-027a). An export Job already running finishes, and its export is kept with the deck's others. A retired deck and its
exports MUST remain readable, and its exports MAY still be downloaded and deleted.

**REQ-RC-027a**
When a deck is retired, `retired_at` MUST be the route-time timestamp assigned
by the server and MUST NOT change afterwards. A retired deck MUST reject saving
and export requests with `409`, `error.code='conflict'` and validation code
`composition_resource_retired`. Repeating the same successful retire request
through Core 01 idempotency MUST return the same retired resource view and MUST
NOT change `retired_at`.

# 6. Public Route Family

**REQ-RC-029**
The route family root MUST be
`/api/v1/incidents/{incident_id}/report-compositions`. All routes MUST use Core 01
success and error envelopes, except that the export content route returns PDF
bytes (§11). Mutating routes MUST use Core 01 idempotency keyed by
`client_txn_id`.

**REQ-RC-030**
All route authorization MUST be derived at route time from current incident
membership and Core 04 incident role rules. The `deployment_admin` capability
alone MUST NOT grant access to any route of this NLSpec. The export Job checks
access again during execution (§11).

**REQ-RC-031**
Routes MUST use the minimum incident roles in Table 6-A. Paths are relative to
`/api/v1/incidents/{incident_id}`.

**Table 6-A. Route Inventory**

| Method and path | Operation | Minimum role | Idempotency | Request body | Success body |
| --- | --- | --- | --- | --- | --- |
| `GET /report-compositions` | List decks | `viewer` | No | Core cursor pagination query only | Page of `cartulary.report_composition_list_item.v2` |
| `POST /report-compositions` | Create a deck | `editor` | `client_txn_id` | Table 6-B | `cartulary.report_composition_resource_view.v2` |
| `GET /report-compositions/{composition_id}` | Read a deck | `viewer` | No | None | `cartulary.report_composition_resource_view.v2` |
| `PATCH /report-compositions/{composition_id}` | Save the title, the document or both | `editor` | `client_txn_id` | Table 6-C | `cartulary.report_composition_resource_view.v2` |
| `DELETE /report-compositions/{composition_id}` | Retire a deck | `editor` | `client_txn_id` | Table 6-D | `cartulary.report_composition_resource_view.v2` |
| `POST /report-compositions/{composition_id}/exports` | Start an export | `editor` | `client_txn_id` | Table 11-A | Core 01 common Job resource |
| `GET /report-compositions/{composition_id}/exports` | List exports | `viewer` | No | Core cursor pagination query only | Page of `cartulary.report_composition_export_view.v1` |
| `GET /report-compositions/{composition_id}/exports/{export_id}` | Read an export | `viewer` | No | None | `cartulary.report_composition_export_view.v1` |
| `GET /report-compositions/{composition_id}/exports/{export_id}/content` | Download an export's PDF | `viewer` | No | None | PDF bytes (REQ-RC-136) |
| `DELETE /report-compositions/{composition_id}/exports/{export_id}` | Delete an export | `editor` | `client_txn_id` | Table 11-C | `cartulary.report_composition_export_view.v1` of the deleted export |

**REQ-RC-031a**
`GET /report-compositions` MUST page every deck of the route incident, including
retired decks. The collection is ordered with active decks before retired decks,
then by `updated_at` descending, then by `composition_id` in exact code point
order, before pagination. `GET /report-compositions/{composition_id}/exports`
pages the deck's exports by `created_at` descending, then `export_id`. Neither
route has a filter. Omitted pagination members use the Core default limit.
Singleton routes in this family MUST reject pagination query members.

**REQ-RC-031b**
Table 6-A1 defines the route-visible effects. Implementations MAY use any
storage only when the observable states, replay behavior, codes and responses
are identical.

**Table 6-A1. Route effects**

| Operation | Required effect |
| --- | --- |
| Create a deck | Allocate a new `composition_id`; set the incident; set `title` and `document` from the body or their defaults; set `draft_version=1`, `created_at`, `updated_at` and `retired_at=null`; validate (§15) before persisting. |
| Save | Require an active deck and a matching `base_draft_version`; replace `title` and `document` when present; validate; persist and increment `draft_version` once; set `updated_at`; announce the change (§12). |
| Retire | Require an active deck and a matching `base_draft_version`; set `retired_at`; announce the change. |
| Read | Return the current resource. Reading a retired deck is valid. |
| Start an export | §11.1. |
| Delete an export | Remove the export, its document and its PDF; announce the change. |

**REQ-RC-032**
The route path `incident_id` selects the incident. A deck or export of another incident is not found under REQ-RC-033. No request body has an `incident_id` member.

**REQ-RC-033**
A route path `composition_id` MUST identify a deck of the route incident, and an
`export_id` an export of that deck. A request that matches nothing MUST fail with
`404`, `error.code='not_found'` and validation code `composition_not_found` or
`composition_export_not_found`.

**REQ-RC-033a**
A rejection owned by this NLSpec MUST use exactly one of three `error.code`
values, chosen by status: `invalid_request` (`400`), `not_found` (`404`) or
`conflict` (`409`). The validation code identifies the condition (§15).
Core-owned rejections, such as authentication, authorization,
`client_txn_conflict` and `internal_error`, keep their Core codes. Observable
outcomes MUST follow Table 6-A2.

**Table 6-A2. Route outcome and idempotency matrix**

| Condition | HTTP status / Core error | Validation code | Side effect rule |
| --- | --- | --- | --- |
| Invalid JSON, duplicate member, unknown member, invalid null, invalid scalar or closed-token violation | `400` / `invalid_request` | `composition_schema_invalid` when attributable | No change and no idempotency success record. |
| A document or request member exceeds a §13 limit | `400` / `invalid_request` | `composition_limit_exceeded` | No change. |
| The caller lacks the Table 6-A role, including deployment-admin-only access | Core authorization envelope | None | No change, and no existence leak beyond Core 04 rules. |
| A path resource does not exist in the incident | `404` / `not_found` | REQ-RC-033 code | No change. |
| `base_draft_version` differs from the current `draft_version` and no exact replay applies | `409` / `conflict` | `composition_draft_version_conflict` | No change. |
| The deck is retired and the request saves or exports | `409` / `conflict` | `composition_resource_retired` | No change. |
| Exact replay of a committed mutating request | Core replay success | Original result | Return the original committed response before any current-state check. |
| Same idempotency scope and `client_txn_id` with a different normalized body | `409` / `client_txn_conflict` | None | No change. |
| First successful mutating request | Route success status from Core 01 | None | Persist exactly the Table 6-A1 effect, then record the idempotency result. |

For idempotency comparison, omitted members that materialize to defaults compare
equal to explicit defaults, and bodies compare after scalar validation and
default materialization. A failed request MUST NOT create an idempotency success
result. For a route that addresses an existing deck, the replay and
`client_txn_conflict` checks follow the incident visibility gate (Core 01
REQ-01-704), the route's minimum role, the request-body checks of the first
Table 6-A2 row and the REQ-RC-033 binding. They precede every check of the deck's
current state. A committed result is replayed only through the incident that owns
its deck.

**Table 6-B. Create Body**

| Member | Type | Required | Nullable | Default | Rule |
| --- | --- | ---: | ---: | --- | --- |
| `client_txn_id` | `client_txn_id` | Yes | No | None | Core 01 idempotency key. |
| `title` | `line_text` | No | No | `""` | REQ-RC-022a. |
| `document` | `cartulary.report_composition.v3` | No | No | `{"schema_id":"cartulary.report_composition.v3","slides":[]}` | The first document. A copy of another deck's document is valid. |

**Table 6-C. Save Body**

| Member | Type | Required | Nullable | Default | Rule |
| --- | --- | ---: | ---: | --- | --- |
| `client_txn_id` | `client_txn_id` | Yes | No | None | Core 01 idempotency key. |
| `base_draft_version` | `positive_integer` | Yes | No | None | Must equal the current `draft_version`. |
| `title` | `line_text` | No | No | No change | REQ-RC-022a. |
| `document` | `cartulary.report_composition.v3` | No | No | No change | Replaces the whole document. |

A save body MUST contain `title`, `document` or both; a body with neither fails
with `composition_schema_invalid`.

**Table 6-D. Retire Body**

| Member | Type | Required | Nullable | Default | Rule |
| --- | --- | ---: | ---: | --- | --- |
| `client_txn_id` | `client_txn_id` | Yes | No | None | Core 01 idempotency key. |
| `base_draft_version` | `positive_integer` | Yes | No | None | Must equal the current `draft_version`. |

**REQ-RC-034**
`cartulary.report_composition_resource_view.v2` MUST contain exactly the members
in Table 6-G.

**Table 6-G. Resource View**

| Member | Type | Nullable | Rule |
| --- | --- | ---: | --- |
| `composition_id` | identifier | No | Resource identity. |
| `incident_id` | identifier | No | The deck's incident. |
| `title` | `line_text` | No | REQ-RC-022a. |
| `draft_version` | `positive_integer` | No | Current version. |
| `document` | `cartulary.report_composition.v3` | No | Current document. |
| `document_sha256` | `sha256_hex` | No | REQ-RC-041 digest of `document`. |
| `created_at` | timestamp | No | Creation time. |
| `updated_at` | timestamp | No | Time of the last successful create, save or retire. |
| `updated_by_user_id` | identifier | No | The user of that request. |
| `retired_at` | timestamp | Yes | `null` while active. |

**REQ-RC-034a**
Each item of the deck list MUST use `cartulary.report_composition_list_item.v2`:
exactly the Table 6-G members except `document`, with the same types and rules.

# 7. Deck Document

**REQ-RC-036**
The deck document schema identifier MUST be `cartulary.report_composition.v3`.

**REQ-RC-037**
The deck document and each of its objects MUST contain exactly the members of
Tables 7-A to 7-H. Unknown members are invalid. All members are required. A
member is `null` only where its table says it is nullable. A text node and an
inline item are read by `kind`: the object MUST contain exactly the members of
the table of its `kind` (Tables 7-F1a to 7-F1i), and any other `kind` is
invalid.

**Table 7-A. Deck Document**

| Member | Type | Nullable | Rule |
| --- | --- | ---: | --- |
| `schema_id` | string | No | Exact `cartulary.report_composition.v3`. |
| `slides` | array of Table 7-B | No | 0 to 120 slides, in presentation order. |

**Table 7-B. Slide**

| Member | Type | Nullable | Rule |
| --- | --- | ---: | --- |
| `slide_id` | `local_id` | No | Unique in the document; kept for the life of the slide. |
| `title` | `line_text` | No | 0 to 200 scalar values. May state what happened. |
| `notes` | `block_text` | No | Speaker notes, 0 to 10,000 scalar values. Never drawn on a slide or printed. |
| `rows` | array of Table 7-C | No | 1 to 3 rows, top to bottom. |

**Table 7-C. Row**

| Member | Type | Nullable | Rule |
| --- | --- | ---: | --- |
| `height` | `share` | Yes | Share of the slide's free height, or `null` to fit its content. |
| `columns` | array of Table 7-D | No | 1 to 4 columns, left to right. Their widths add up to 12. |

**Table 7-D. Column**

| Member | Type | Nullable | Rule |
| --- | --- | ---: | --- |
| `width` | `finite_integer` | No | 1 to 12 twelfths. |
| `blocks` | array of Table 7-E | No | Top to bottom. A slide holds at most 30 blocks in all. |

**Table 7-E. Block**

| Member | Type | Nullable | Rule |
| --- | --- | ---: | --- |
| `block_id` | `local_id` | No | Unique in the document; kept when the block moves. |
| `kind` | string | No | `text`, `diagram` or `image`. |
| `height` | `share` | Yes | Share of the column's free height, or `null` to fit its content. |
| `step` | `finite_integer` | No | 0 to 20 (REQ-RC-104). |
| `dimmed` | boolean | No | Drawn faded (REQ-RC-107). |
| `sources` | array of Table 7-H | No | 0 to 200 entries (REQ-RC-106). |
| `text` | Table 7-F1 | Yes | Non-null exactly when `kind='text'`. |
| `diagram` | Table 7-F2 | Yes | Non-null exactly when `kind='diagram'`. |
| `image` | Table 7-F3 | Yes | Non-null exactly when `kind='image'`. |

**Table 7-F1. Text Block Body**

| Member | Type | Nullable | Rule |
| --- | --- | ---: | --- |
| `content` | array of text nodes | No | 0 or more nodes, drawn top to bottom. A node is a paragraph, a code block, a list, a strip or a table, by its `kind` (Tables 7-F1a, 7-F1b, 7-F1c, 7-F1e and 7-F1i). Table 13-A bounds the content, and a failure of either bound names `content`. |
| `size` | string | No | `small`, `normal` or `large`. |

**Table 7-F1a. Paragraph**

| Member | Type | Nullable | Rule |
| --- | --- | ---: | --- |
| `kind` | string | No | Exact `paragraph`. |
| `lines` | array of lines | No | 1 or more lines, drawn with a line break between them. A line is an array of 1 or more inline items (Tables 7-F1g and 7-F1h). |

**Table 7-F1b. Code Block**

| Member | Type | Nullable | Rule |
| --- | --- | ---: | --- |
| `kind` | string | No | Exact `code`. |
| `text` | `block_text` | No | 0 or more scalar values, drawn in the mono face with its line ends and spaces kept. |
| `language` | `code_language` | Yes | The language the text is colored as (REQ-RC-100a), or `null` to draw it in one color. |

**Table 7-F1c. List**

| Member | Type | Nullable | Rule |
| --- | --- | ---: | --- |
| `kind` | string | No | Exact `list`. |
| `ordered` | boolean | No | True for a numbered list, false for a bulleted one. |
| `items` | array of Table 7-F1d | No | 1 or more items, top to bottom. |

**Table 7-F1d. List Item**

| Member | Type | Nullable | Rule |
| --- | --- | ---: | --- |
| `marker` | string | No | In a numbered list, an `inline_text` of 1 to 16 scalar values that is drawn before the item, such as `3.`. In a bulleted list, exactly `""`. |
| `content` | array of inline items | No | 0 or more inline items (Tables 7-F1g and 7-F1h). |

**Table 7-F1e. Strip**

| Member | Type | Nullable | Rule |
| --- | --- | ---: | --- |
| `kind` | string | No | Exact `strip`. |
| `segments` | array of Table 7-F1f | No | 1 or more segments, left to right. |

**Table 7-F1f. Strip Segment**

| Member | Type | Nullable | Rule |
| --- | --- | ---: | --- |
| `text` | `inline_text` | No | 1 to 200 scalar values. |
| `color` | `color` | No | The segment's color. |

**Table 7-F1g. Run**

| Member | Type | Nullable | Rule |
| --- | --- | ---: | --- |
| `kind` | string | No | `plain`, `bold`, `italic` or `code`. |
| `text` | `inline_text` | No | The run's characters. |

**Table 7-F1h. Badge Or Swatch**

| Member | Type | Nullable | Rule |
| --- | --- | ---: | --- |
| `kind` | string | No | `badge` or `swatch`. |
| `text` | `inline_text` | No | 1 to 200 scalar values. |
| `color` | `color` | No | Its color. |

**Table 7-F1i. Table**

| Member | Type | Nullable | Rule |
| --- | --- | ---: | --- |
| `kind` | string | No | Exact `table`. |
| `header` | boolean | No | True when the first row holds the headings of the columns. |
| `widths` | array of `finite_integer` | No | 1 to 12 entries, each from 1 to 100: one for each column, left to right (REQ-RC-100b). |
| `rows` | array of rows | No | 1 to 40 rows, top to bottom. A row is an array of cells (Table 7-F1j), left to right, as many as `widths` has entries. |

**Table 7-F1j. Table Cell**

| Member | Type | Nullable | Rule |
| --- | --- | ---: | --- |
| `lines` | array of lines | No | 0 or more lines, each as in a paragraph (Table 7-F1a). An empty cell has none. |

**Table 7-F2. Diagram Block Body**

| Member | Type | Nullable | Rule |
| --- | --- | ---: | --- |
| `mermaid` | `block_text` | No | The diagram text, at most 64 KiB of UTF-8 (§9). |
| `positions` | array of `{ "box": diagram_ref, "x": finite_integer, "y": finite_integer }` | No | Centre point, in drawing units, of each box moved by hand. Ordered by `box`; one entry per box; at most 500. Empty means that no box was moved by hand. |
| `reveals` | array of `{ "step": positive_integer, "boxes": [diagram_ref], "arrows": [diagram_ref] }` | No | Boxes and arrows that appear on a later step. Ordered by `step`; one entry per step; each step at most 20. |
| `dimmed_boxes` | array of `diagram_ref` | No | Boxes drawn faded (REQ-RC-107). Ordered by UTF-8 bytes; each name once; at most 500. |
| `marks` | array of Table 7-G | No | 0 to 50 marks, in drawing units. |

**Table 7-F3. Image Block Body**

| Member | Type | Nullable | Rule |
| --- | --- | ---: | --- |
| `evidence_record_id` | identifier | No | The evidence record whose file is shown (§10). |
| `file_sha256` | `sha256_hex` | No | SHA-256 of the file the crop, covers and marks were set on (REQ-RC-120, REQ-RC-123). |
| `crop` | `{ "x", "y", "w", "h" }` of `finite_integer` | Yes | Area of the original kept, in its stored pixel grid (§10.3); `null` keeps all of it. `w` and `h` are positive. |
| `covers` | array of `{ "x", "y", "w", "h" }` of `finite_integer` | No | 0 to 50 areas of the original, in its stored pixel grid (§10.3), removed from the image (§10.2). |
| `badge` | `{ "label": line_text, "color": color }` | Yes | Short label beside the image, 1 to 16 scalar values, such as a step number. |
| `alt` | `line_text` | No | 0 to 500 scalar values. |
| `caption` | `line_text` | No | 0 to 300 scalar values, drawn under the image. |
| `marks` | array of Table 7-G | No | 0 to 50 marks, in the original's stored pixel grid (§10.3). |

**Table 7-G. Mark**

| Member | Type | Nullable | Rule |
| --- | --- | ---: | --- |
| `kind` | string | No | `box`, `arrow` or `label`. |
| `step` | `finite_integer` | No | 0 to 20. |
| `color` | `color` | No | Outline, line or border color. |
| `x`, `y` | `finite_integer` | No | Top-left corner of a box or label, or start of an arrow. |
| `w`, `h` | `finite_integer` | No | For a box, its positive size. For a label, its width (positive) and height (0 means it fits its text). For an arrow, the end point is `x + w`, `y + h`, and the two are not both 0. |
| `text` | `line_text` | No | A label's words, 1 to 300 scalar values; empty for a box or an arrow. |

**Table 7-H. Source Entry**

| Member | Type | Nullable | Rule |
| --- | --- | ---: | --- |
| `record_id` | identifier | No | The workbook record the content was copied from. |
| `field` | `line_text` | No | The field it was copied from, 1 to 128 scalar values. |
| `text_sha256` | `sha256_hex` | No | SHA-256 of the field's text, as the builder read it, when the text was copied, last updated or last kept (REQ-RC-106). |
| `target` | `diagram_ref` | Yes | For a diagram, the box or arrow the content went into. |

**REQ-RC-038**
`slide_id` values MUST be unique in a document, and `block_id` values MUST be
unique in a document. A duplicate fails with `composition_duplicate_id`.

**REQ-RC-040**
Canonical JSON serialization MUST use `reporting_canonical_json_v1` as imported
from the Reporting Subsystem NLSpec until Core adopts a shared canonical JSON
owner. A document MUST NOT contain floating-point numbers. Strict decoding MUST
reject duplicate members, invalid Unicode and non-integer number tokens before any
decoding or reserialization can discard that evidence.

**REQ-RC-041**
`document_sha256` MUST be the plain SHA-256 of the canonical JSON serialization
of the deck document, as 64 lowercase hexadecimal characters. The document has
no digest member, so nothing is deleted before hashing.

**REQ-RC-042**
The server MUST verify a stored document inside the transaction that stores it:
the canonical bytes and digest read back MUST equal those it computed. A mismatch
MUST fail the request with `409`, `error.code='conflict'` and validation code
`composition_digest_mismatch`, and nothing persists.

# 8. Text

**REQ-RC-100**
A text block's `content` is drawn top to bottom. A paragraph draws its lines
with a line break between them. A code block draws its `text` in the mono
face, with its line ends and spaces kept. A list draws each item after a
bullet, or in a numbered list after the item's `marker`. A strip draws its
segments as equal parts of one row, such as a row of dates. A table draws its
cells in rows and columns (REQ-RC-100b). A run draws its `text` plain, bold,
italic or as inline code, by its `kind`. Every `text` and `marker` holds
characters only: no character in one is read as a mark, as a format or as the
end of its member.

**REQ-RC-100a**
A code block whose `language` is not `null` draws its `text` with each token in
the color of its kind, such as a comment, a string, a number or a keyword of
that language. The slide kit decides the kinds and their colors. Coloring MUST
NOT move, resize, add or drop a character: the block draws the characters that
the same block with a `null` `language` draws, each where that block draws it.
A color tells a token's kind and nothing else: coloring MUST NOT mark text as
wrong, unknown or unsafe, and text the slide kit reads as no kind is drawn as
in a block with `null`. Every element, class and color that coloring adds MUST
come from the slide kit's own fixed sets, and none from the text. The work to
color a block MUST grow no faster than in proportion to the number of its
scalar values, so that no text Table 13-A admits holds up the builder or an
export.

**REQ-RC-100b**
A table takes the whole width of its text block. A column takes the part of that
width that its entry in `widths` is of the sum of all entries, and nothing that
a cell holds changes it. A row is as high as its highest cell needs. A cell
draws its `lines` from its top left, with a line break between them, and a line
longer than the cell is wide goes on below in the same cell. An empty cell keeps
its place. Nothing that a cell holds is drawn outside it: a badge wider than its
cell is cut at the cell's edge. When `header` is true, the cells of the first
row are the headings of their columns, and the slide kit draws them apart from
the other cells by more than a color. The slide kit MUST expose the table, its
rows, its heading cells and its other cells to assistive technology as what they
are.

**REQ-RC-101**
Text MUST NOT be interpreted as HTML, Vue, Slidev or Mermaid syntax, and web
addresses MUST be shown as text, never as links. Text is drawn only as text
nodes.

**REQ-RC-102**
A badge, a swatch and a strip segment each hold a `text` and a `color` from
Table 4-C. A badge is drawn round when its `text` has one or two scalar
values, and as a tag otherwise. A badge that is the first inline item of a
list item hangs in the margin, in place of the bullet or the marker. A swatch
draws a color sample followed by its `text`, for a key.

**REQ-RC-109**
The builder MUST NOT read a character that the analyst types or pastes into a
text block, other than a line end, or a run of such characters, as a form of
Tables 7-F1 to 7-F1j. What it stores of them it stores as those characters,
in the member they were typed or pasted into: `**`, a backtick, `- ` at the
start of a line and `:badge[x]{.red}` stay the characters typed. A line end
is stored as LF in a code block; anywhere else it is not stored as a
character and ends the line, the paragraph, the list item or the strip
segment it stands in. Text copied from a text block of the builder is pasted
into a text block with its forms, as far as the place it is pasted into takes
them; text copied from anywhere else is pasted as its characters, without the
formatting it had there, except the copied cells named below.

Forms come from the builder's commands. The builder MUST offer the analyst a
command for each: a paragraph, a code block and its `language`, a bulleted
list, a numbered list, a strip, a table, the `kind` of a run, a badge, a swatch,
and the `color` of a badge, a swatch and a strip segment. A command that gives
text a form, changes its form or takes it away MUST keep every character of
the `text` members it works on, other than a line end, in order, and MUST NOT
join the text of two lines, list items, strip segments or table cells. Apart
from a list's numbers, below, editing a text block MUST leave every character
and every form that the analyst did not change as it was, and a text block that
is opened for editing and left without a change MUST NOT change the deck.

The builder numbers a numbered list. When the analyst makes one, or adds,
removes or moves an item of one, the builder gives each of its items, in order,
a `marker` of a number followed by `.`, counting up by one from the list's
start. A list made from text that was not in a numbered list starts at 1. Any
other list starts at the number that the `marker` of its first item held before
the change, when that marker was 1 to 14 digits followed by `.`, and at 1
otherwise. The builder MUST also offer a command that sets a list's start to a
whole number of at most 14 digits; it then numbers the list's items from that
number. The builder MUST NOT renumber a list in a case this paragraph does not
name, so a list that continues another, such as the key of an event map
(REQ-RC-143), keeps its numbers while its text is edited.

The builder MUST also offer commands that work on a table by its cells. They add
a row above or below a cell, add a column left or right of it, remove the rows
or the columns of the selected cells with all they hold, set `header`, and set
the part of the table's width that a column takes. Adding or removing rows or
columns MUST leave `header`, every other cell and every other column's entry in
`widths` as they were. Removing every row or every column removes the table. The
command that makes a table makes one row of each line it works on, with the line
in the row's first cell, and gives the table at least two rows, at least two
columns and a `header` of false. The command that takes a table away makes one
paragraph of each cell that has lines, row by row. Two or more cells copied from
a table of the builder and pasted into a paragraph make a table. Copied cells
pasted into a cell replace what that cell and the cells to its right and below
it hold, and the table gains the rows and columns it lacks for them.

Cells copied outside the builder, from the workbook, from a spreadsheet or from
a table in a document or on a web page, are read as cells when the copy carries
markup that holds one table of at least two cells and no other text, and the
copy is pasted into a paragraph or into a cell. They are then pasted as cells
copied from a table of the builder are, and a table they make has a `header` of
false. The builder takes from the markup the place of each cell and its
characters, and nothing else: a line end inside a cell ends the line, and a cell
that spans several places holds its characters in the first of them and leaves
the others empty. Cells that would take the text block past a limit of Table
13-A are refused whole, the limit is named, and nothing changes. A copy pasted
without its markup is pasted as its characters. The apostrophe that the
workbook's copy adds before some values (Core 03 §11.1) is not one of a value's
characters and MUST NOT be pasted from a copy that carries the workbook's
markup, whether one cell is copied or several.

The server and the slide kit read no form out of a stored character.

**REQ-RC-103**
Slide titles, notes, captions, alt text, badge labels and mark labels are plain
text. No format applies to them.

**REQ-RC-108**
A character with the Unicode property `Variation_Selector` is stored as typed
and MUST NOT be drawn. The builder and the renderer MUST draw slide text, and
MUST hand a diagram's text to Mermaid, as the stored text without those
characters and otherwise unchanged. Where this NLSpec has text shown or drawn as
the characters typed, it means those characters without variation selectors.
Saving and the limits of §13 read the stored text.

**REQ-RC-104**
A block, a mark or a diagram reveal with step `n` MUST be hidden on steps before
`n` and shown from step `n` on, without moving anything else on the slide. A
slide's step count is its highest step plus one.

**REQ-RC-105**
The builder MAY copy text from the incident into a deck. A copy is ordinary deck
text: it MUST NOT change when the record changes. The builder MUST store the
record's characters as characters: none is read as a form of Tables 7-F1 to
7-F1j.

**REQ-RC-106**
A `sources` entry records where copied content came from: the record, the
field, the digest of the field's text as the builder read it, and, for a
diagram, the box or arrow the content went into. The server MUST check only
that entries are well formed. Nothing drawn or printed shows them, and no
server rule depends on them.

When a deck opens, a conforming builder MUST read the current text of every
source's field through the workbook query's record-ID predicate (Core 01
REQ-01-720), in one request per record kind for each 100 records. For each
block with an entry whose field text no longer has its `text_sha256`, or
whose record is no longer in the incident, it MUST offer `Keep mine`, and
`Update` where the record's current text has a place in the block, as below,
to an analyst who can edit the deck; it MUST NOT change the deck until the
analyst chooses. The check covers the entries the deck held when it opened;
content copied later was read later. A record whose read failed is not
offered. A field that the workbook does not serve for any offered record
kind cannot be read. The builder MUST leave that entry unchanged and
omit it from the check. An unavailable field alone never proves deletion.

- `Update` puts the record's current text where the builder put the copy:
  a text block whose entries all name that record takes the text the
  Incident panel would insert for the record now, and that copy's entries
  replace the block's entries; a box or an arrow named by `target` takes
  the current text as its label, unless its label is a number, which
  `Update` leaves, and the record's entries take the current text's digest.
  `Update` is offered only where it would change the block's text or a
  label, so never for a record no longer in the incident.
- `Keep mine` gives the entries the current text's digest and changes
  nothing else, so the offer returns only when the field changes again. For
  a record no longer in the incident, it removes that record's entries from
  the block.

Both are ordinary edits that Undo reverses.

**REQ-RC-107**
A block whose `dimmed` is true MUST be drawn at 40% opacity. In a
flowchart, each box named in `dimmed_boxes`, each arrow with a dimmed end,
and each group whose boxes are all dimmed MUST be drawn at 40% opacity.
Dimming never hides, moves or resizes anything. A name that is not in the
drawing is kept and ignored, and for other diagram types `dimmed_boxes` is
ignored.

# 9. Diagrams

## 9.1 Diagram text

**REQ-RC-110**
A diagram's `mermaid` member holds Mermaid text of one of these types:
flowchart, sequence, Gantt, timeline, state, bar and line chart (Mermaid's
`xychart`), pie chart, quadrant chart, Sankey and fishbone (Mermaid's
`ishikawa`). Adding a type is a revision of this
NLSpec with a test diagram. Within these types, everything the pinned Mermaid
draws is allowed except the constructs of Table 9-A.

**REQ-RC-111**
Saving MUST NOT check whether diagram text parses or is allowed. Text that does
not parse, is of another type or uses a Table 9-A construct is saved like any
other text; it is not drawn, the builder says why (§12), and an export fails
naming the slide (§11). When allowed text parses but drawing fails during
layout, the same saving and export rules apply with `diagram_layout_failed`.
The builder MUST leave drawing editing whenever the current drawing fails.

**Table 9-A. Constructs that are not drawn**

| Construct | `construct` | Reason |
| --- | --- | --- |
| Configuration directives (`%%{ ... }%%`) | `directive` | They can change the security settings of REQ-RC-112 and turn on HTML labels. |
| Front matter (`---` blocks) | `front_matter` | As for directives. |
| `click`, `href` and `call` statements | `href` for a statement that opens an address, `call` for one that calls a function, otherwise `click` | They make links or run code. |
| Sequence `link` and `links` statements, and links a participant gains any other way | `link`, `links` | They make links. |
| A box's `img` | `img` | Mermaid fetches the address while drawing. |
| A box's `icon` that is not a name of the deck icon list (REQ-RC-119) | `icon` | The builder and the renderer hold glyphs for that list only. For any other name the pinned Mermaid draws a placeholder in a font outside the deck's. |
| A participant's `icon` | `icon` | It draws an image element from an address or a reference in the text. |
| `url(` anywhere in `classDef`, `style` or `linkStyle` | `url` | It names an outside resource. |
| A Gantt chart's `excludes` statement | `excludes` | Mermaid walks every day of each task while it reads the chart, with no bound on a task's length. |
| A flowchart with more than 80 boxes or 160 arrows | `flowchart_boxes`, `flowchart_arrows` | Drawing size, as Reporting Table 16-A bounds generated diagrams. |
| A sequence with more than 24 participants or 160 messages | `sequence_participants`, `sequence_messages` | As above. |
| A Gantt chart, timeline or state diagram with more than 160 tasks, events (each period and each of its events) or states (notes not counted) | `gantt_tasks`, `timeline_events`, `state_states` | As above. |
| A bar and line chart with more than 400 plotted values: for each `bar` and `line` statement, one per x-axis category when the axis lists categories, and otherwise one per value given | `xychart_values` | As above. |
| A pie chart with more than 160 slices | `pie_slices` | As above. |
| A quadrant chart with more than 160 points | `quadrant_points` | As above. |
| A Sankey diagram with more than 160 links | `sankey_links` | As above. |
| A fishbone diagram with more than 160 causes (every line after the first) | `fishbone_causes` | As above. |

A diagram that uses more than one construct names one of them: directives
and front matter first, then statements in the order they appear, then box
and participant members, then size.

## 9.2 Drawing

**REQ-RC-112**
One Mermaid profile MUST serve the builder and the renderer. It MUST set
`securityLevel` to `strict`, turn HTML labels off, use deterministic IDs with a
fixed seed and a fixed `handDrawnSeed`, use the deck font, and switch off
drawing filters. HTML tags and Vue expressions in a label are therefore drawn as
the characters typed; Mermaid's `<br>` remains a line break. The rest of the
profile is the slide kit's visual design and is pinned with the renderer
toolchain (Reporting §20). The profile MUST name the layout of REQ-RC-115 for
flowcharts and state diagrams. A Sankey diagram's links
MUST each be drawn in one plain color: the pinned Mermaid's default link color
is a gradient, and the deck SVG list refuses the `url()` value a gradient needs.
Neither host may retry a failure using a different engine.

**REQ-RC-113**
Two drawings of the same diagram text, positions and block size in the same
host MUST produce the same SVG bytes. A drawing in the builder and one in the
renderer agree under REQ-RC-132a.

**REQ-RC-114**
A diagram MUST be drawn to fit its block without changing its proportions.
When its smallest text falls below 10 px on the 1280 px slide, the builder MUST say so, and offer to split the slide when the diagram shares it. It MUST NOT refuse to save or export.

## 9.3 Hand placement, reveals and marks

**REQ-RC-115**
Flowcharts and state diagrams MUST use the slide kit's own layout, which is
built on dagre. It arranges every box first, the same way whatever `positions`
holds, so placing a box by hand moves no other box. Each box named in
`positions` is then moved so that its centre is at the given point; a group is
redrawn around its boxes with its own padding; an arrow that touches a moved box
is drawn straight between its ends, or around the boxes that stand between them
(REQ-RC-115a), and two such arrows between the same boxes are bent apart so both
stay visible. Shapes, colors, arrows and labels remain Mermaid's. A position
whose box is not in the drawing is kept and ignored. For a diagram that is not a
flowchart `positions` is ignored.

**REQ-RC-115a**
In a flowchart and in a state diagram, with and without hand placement:

- the line of an arrow MUST NOT run behind a box that is not one of its ends.
  The layout leads the line around the box and moves no box for it;
- every arrow MUST have a visible line between its ends, except one that the
  text itself makes invisible. An arrow between a box or a group and a group
  around it runs between the inner one and the outer one's edge;
- a box or a group MUST NOT cover the name of another, or an arrow's label.

Where the analyst places boxes over each other, over a name or over a label,
the placement stands: the second and third rules then do not apply to what it
covers, and the diagram is still drawn.

**REQ-RC-116**
For a flowchart, the boxes and arrows named in a `reveals` entry appear on its
step, and hidden boxes leave their space. An arrow is hidden while either of
its ends is hidden, and a group while all of its boxes are hidden, whatever
their own step. A name that is not in the drawing is kept and ignored. For
other diagram types, the whole block appears on the block's step.

**REQ-RC-117**
Marks on a diagram are placed in drawing units, the units of the converted SVG's
view box, so they stay on their spot when the block changes size.

## 9.4 Passive SVG

**REQ-RC-118**
Every drawing MUST be converted to passive SVG before it is shown or printed.
Passive SVG MUST satisfy Reporting Table 24-E, with the additions in Table 9-B
(the deck SVG list). The builder and the renderer show only converted SVG.

**Table 9-B. Deck SVG list: additions to Reporting Table 24-E**

| Addition | Rule |
| --- | --- |
| `stroke-dasharray`, `stroke-dashoffset`, `stroke-linecap`, `stroke-linejoin` | Kept as presentation attributes with numeric or keyword values. Dashes are not turned into shapes. |
| `font-style` | `normal` or `italic`. |
| Marker paths of length zero | Allowed, for sequence numbering. |
| Marker `orient` given as a number | Allowed, for sequence participant types. |

Filters, clip paths, masks, `foreignObject`, scripts, event attributes, links,
external references and `url()` values other than references to markers in the
same SVG remain refused.

## 9.5 Icons

**REQ-RC-119**
A flowchart box MAY name one icon of the deck icon list, Table 9-C, in its
`icon` member, written as `deck:` followed by the name. Omitting it draws the
box as its shape. The form's other members, `img` excepted (Table 9-A), are
drawn as the pinned Mermaid draws them. The builder's diagram frame and the
renderer MUST draw a listed icon from glyph data that ships with the slide kit,
the same in both, and MUST NOT take a glyph from an address, a font or a file
outside the installation. The glyphs are part of the slide kit's visual design
and are pinned with the renderer toolchain (Reporting §20). Adding a name is a
revision of this NLSpec.

**Table 9-C. Deck icon list**

| Group | Names |
| --- | --- |
| Hosts and devices | `server`, `workstation`, `laptop`, `phone`, `printer`, `camera`, `container`, `controller` (an industrial controller), `storage`, `usb` (removable media) |
| Networks | `internet`, `cloud`, `firewall`, `router`, `switch`, `wifi`, `vpn` |
| People and accounts | `user`, `group`, `admin`, `service-account`, `attacker` |
| Data and services | `mail`, `database`, `file`, `folder`, `backup`, `web` (a web application), `api`, `chat` |
| Security | `key`, `lock`, `certificate`, `shield`, `alert` |
| Code and tools | `script`, `terminal`, `malware`, `command-and-control` |
| Places | `building` |

# 10. Images

## 10.1 Images in the builder

**REQ-RC-120**
The builder MUST show an image block through Evidence's ordinary preview:
it issues a preview handle for the block's `evidence_record_id` through
`POST /api/v1/evidence-records/{record_id}/preview-handle` for each new paint. After checking
current preview permission, incident, image type and digest, it MAY reuse
verified source bytes or their decoded pixels in this workspace for the
same user, incident, record and digest. Otherwise it MUST redeem the handle
and verify the bytes. It MUST discard cached results on withholding, record
invalidation, loss of access or workspace closure. It then
draws the crop, the covers and the marks over the previewed image. It MUST
draw the image only when the handle's `sha256` equals the block's
`file_sha256` and the redeemed bytes have that SHA-256. Otherwise the
record's file is not the one the crop, covers and marks were set on, and
the builder MUST draw a withheld placeholder that says so and offers `Use
the new file`, which gives `file_sha256` the current file's SHA-256 and
keeps the crop, covers and marks for the analyst to check. A handle whose
`sha256` is `null` withholds the image with no such offer. When the builder inserts an image, it takes `file_sha256` from a preview handle it issues for the record as it inserts it. Report Composition adds no image route and stores no image.

**REQ-RC-121**
Because the builder shows images only through Evidence's preview, a user sees an
image only while Evidence lets that user preview its file. A record of another
incident, a file Evidence would not preview as an image, and a quarantined file
MUST be drawn as a withheld placeholder with Evidence's reason; a slide presented gives no reason (REQ-RC-142), and its placeholder is an empty space of the image's size. Because a preview
handle is not scoped to an incident, the builder MUST compare the handle's
`incident_id` with the deck's incident and withhold the image when they differ.
The builder MUST NOT show such a file by another path. Evidence preview
permission alone does not establish decodability. The builder MUST also
withhold unsupported formats and images outside the decoding bounds of
REQ-RC-123, explaining the image limitation in the builder only.

**REQ-RC-122**
In the builder and while presenting, the builder MUST apply the crop and covers
to the image's pixels before showing it, and MUST NOT draw the uncovered original
on a slide. An export applies them again from the file (REQ-RC-124).

## 10.2 Images in an export

**REQ-RC-123**
The export Job MUST read each image block's file through the Evidence reader port
of the Evidence operations of Core 01, inside the Job, and MUST use it only when
all of these hold in that read:

- the record belongs to the deck's incident;
- its file is uploaded and Evidence would preview it as an image now, which
  excludes a quarantined file;
- the file is PNG, JPEG or GIF, as its bytes show;
- the SHA-256 the reader returns equals the block's `file_sha256`;
- the image's header declares at most 40 million pixels, or 20 million when
  its samples are 16-bit, so that its decoded pixels take at most 160 MiB; a
  progressive JPEG's frame header declares at most 30 million samples, summed
  over its components at their sampling, so that its coefficients take at
  most 120 MB; a JPEG is read by its marker segments, each following the last;
  and the file is within Evidence's preview size ceiling.

In particular, a foreign record gives `not_found`, a quarantined file
gives `quarantined`, and a previewable image whose bytes identify an
unsupported format (including WebP) gives `unsupported_type`.

If any condition fails the Job fails with reason `image_unavailable`, naming the slide and the
block, with `image_reason` `not_found`, `not_uploaded`, `not_previewable`,
`quarantined`, `file_unavailable` (the stored file is missing or does not match
its recorded digest), `file_changed` (the file's SHA-256 is not the block's
`file_sha256`), `unsupported_type`, `too_large` or `crop_outside_image` (the
crop keeps no pixel of the image).

**REQ-RC-124**
The export Job MUST make an image's pixels from the decoded file only: take the
crop, fill each cover with opaque black, and encode the result as PNG with no
metadata, no text chunks and no color profile. A cover outside the crop changes
nothing. An image larger than 10 MiB after encoding fails the Job with reason
`image_too_large`. The same file, crop and covers MUST give the same bytes.
Nothing is kept after the Job.

**REQ-RC-125**
Reading an evidence file for an export MUST NOT change the evidence record or its
file and writes no evidence custody event.

## 10.3 The pixel grid

**REQ-RC-126**
An image block's crop, covers and marks MUST be read in the original's
stored pixel grid: the decoded file's pixels as stored, with column 0 and
row 0 at the top left, and no orientation or other metadata applied. A GIF's
grid is its logical screen, showing its first frame. The builder MUST draw
the previewed file in the same grid, without applying an orientation tag,
so that what an analyst covers in the builder is what the export covers.

# 11. Exports

## 11.1 Starting an export

**Table 11-A. Export Request**

| Member | Type | Required | Nullable | Default | Rule |
| --- | --- | ---: | ---: | --- | --- |
| `client_txn_id` | `client_txn_id` | Yes | No | None | Core 01 idempotency key. |
| `base_draft_version` | `positive_integer` | Yes | No | None | The version the analyst is looking at; must equal the current `draft_version`. |
| `pages` | string | No | No | `slides` | `slides`: one page per slide with every step shown. `steps`: one page per step of each slide. |

**REQ-RC-130**
Starting an export MUST, in one transaction: check the route role, that the deck
is active and that `base_draft_version` matches; refuse a deck with no slides
with `409` and `composition_export_empty`; refuse when the incident already
holds four running export Jobs, with `409` and `composition_export_limit_exceeded`;
refuse when the PDFs of the incident's stored exports hold 5 GiB or more in
all, with `409` and `composition_export_storage_exceeded`;
copy the current document bytes and their `document_sha256` into the Job's frozen
input; and admit one `snapshot_reporting.composition_export_v1` Job. The response
is the Core 01 common Job resource. Later saves MUST NOT change what the Job
renders.

## 11.2 The export Job

**REQ-RC-131**
Report Composition MUST run the export Job with its own worker kind,
`snapshot_reporting.composition_export_worker_v1`, which handles no other Job
kind and runs one attempt at a time per process (Extensions EXT-AC-159): an
attempt may hold its source file, a decoded image, the exported images and
the PDF, about half a GiB at the §13 limits. The Job's progress unit is
`snapshot_reporting.composition_export.slide.v1`. The Job MUST
check, before it reads the frozen document and again in the transaction that
stores the PDF, that the requester is an active user with at least the route's
role in the incident. If either check fails, the Job ends without a PDF with
reason `access_lost`.

**REQ-RC-132**
The Job MUST draw each slide with the slide kit from the frozen document, in the
installed renderer, under the Reporting §24.3 sandbox policy and the Reporting
§20 toolchain pins, with no network access. It MUST make each image under
REQ-RC-123 and REQ-RC-124 and pass the pixels to the renderer. Speaker notes MUST
NOT appear in the PDF.

**REQ-RC-132a**
A page of the PDF MUST agree with the builder's drawing of the same slide on
the same step:

- both hold the same lines of text, each with the same characters in the same
  order, and the same blocks, marks and diagram parts;
- each line of text starts, ends and stands within 1 CSS pixel of its place in
  the builder's drawing, and so does each edge of a block, an image, a mark, a
  box and an arrow, measured on the slide of 1280 by 720 CSS pixels.

This holds for every text that Table 13-A admits and for every script, and
does not depend on the browser or the screen the analyst uses. A character
that no deck font holds is drawn as the same empty box in both.

**REQ-RC-133**
The PDF MUST have exactly the expected number of pages for its `pages` mode,
contain no JavaScript, no embedded files and no link or action that opens an
address, and be at most 250 MiB, as Reporting Table 25-A bounds a rendered PDF.
An export uses at most 250 images and 100 MiB of image bytes in all. Two exports
of the same document and mode MUST have the same pages, text and drawing
positions.

**REQ-RC-134**
A failed export MUST end the Job with error code `composition_export_failed`,
whose details carry `reason_code` from Table 11-B and, when a slide is at fault,
`slide_number` (counting from 1) and `slide_id`, plus `block_id` when one block
is at fault. A Job that fails or is canceled stores nothing.

**Table 11-B. Export failure reasons**

| `reason_code` | Meaning |
| --- | --- |
| `diagram_unparsable` | The diagram text does not parse. |
| `diagram_layout_failed` | The diagram could not be laid out. |
| `diagram_type_unsupported` | The diagram is not of a REQ-RC-110 type. |
| `diagram_construct_refused` | The text uses a Table 9-A construct; details carry the construct's name. |
| `diagram_conversion_refused` | The drawing has content outside the deck SVG list. |
| `image_unavailable` | An image's evidence file does not meet REQ-RC-123; details carry `image_reason`. |
| `image_too_large` | An image is larger than 10 MiB after crop and covers. |
| `export_too_large` | The REQ-RC-133 page, PDF or image bounds would be exceeded. |
| `access_lost` | REQ-RC-131. |
| `render_failed` | The renderer failed for another reason; details carry no renderer output. |

**REQ-RC-135**
On success the Job MUST, in one transaction: store the export with its frozen
document and the PDF, then delete the deck's oldest exports beyond the newest 20.
It completes with `result_summary.code='composition_exported'` and exactly one
resource reference of kind `composition_export`, whose route is the export's
read route. The Job counts its progress in slides: the total is the number of slides to draw, and the count reaches it when the render ends. It can be canceled as Core 01 common Jobs are.

## 11.3 Exports

**REQ-RC-136**
`cartulary.report_composition_export_view.v1` MUST contain exactly `export_id`,
`composition_id`, `draft_version`, `document_sha256`, `pages`, `page_count`,
`byte_size`, `pdf_sha256`, `created_at` and `created_by_user_id`. The export's
document is the frozen document; it is read only through the PDF and its digest.

`GET .../exports/{export_id}/content` MUST return the PDF with
`Content-Type: application/pdf`, an exact `Content-Length`,
`Content-Disposition: attachment` with a file name made from the deck title
(characters other than letters, digits, space, `.`, `_` and `-` replaced by `_`,
at most 100 characters, `deck` when empty) and `.pdf`,
`X-Content-Type-Options: nosniff`, `Cache-Control: no-store` and
`Content-Security-Policy: sandbox; default-src 'none'`. The PDF is streamed in
bounded pieces and checked against `byte_size` and `pdf_sha256`; a mismatch
aborts the response before its last byte. Core 01 REQ-01-721 applies.

**Table 11-C. Export Delete Body**

| Member | Type | Required | Nullable | Default | Rule |
| --- | --- | ---: | ---: | --- | --- |
| `client_txn_id` | `client_txn_id` | Yes | No | None | Core 01 idempotency key. |

# 12. Saving, Collaboration And The Builder

**REQ-RC-140**
After every successful create, save, retire, export or export deletion, the
server MUST announce the change with the Core 01 REQ-01-252A
`extension_resource_changed` event for the deck, with
`extension_profile_id='snapshot_reporting'`,
`resource_kind='snapshot_reporting.report_composition'` and `resource_id` equal to the deck's
`composition_id`. Under Core 01 REQ-01-267A:

- create uses `change_kind='invalidate'` and reason `created`;
- a save that changes only the title uses `invalidate` and the Core reason
  `renamed`;
- every other save uses `invalidate` and reason `saved`;
- an export that is stored or deleted uses `invalidate` and reason
  `exports_changed`;
- retirement uses `change_kind='remove'` and the Core reason `soft_deleted`;
- an event that announces loss of access uses `remove` and the Core reason
  `authorization_lost`.

`created`, `saved` and `exports_changed` are owner-declared additive reasons.
An exact replay emits no new event. The profile declares exactly one
`extension_resource_kind` contribution,
`snapshot_reporting.report_composition_resource`, for that resource kind, one
`websocket_invalidation` contribution,
`snapshot_reporting.websocket_invalidation`, covering it, and one
`incident_workspace` contribution for workspace `report_builder`.

**REQ-RC-141**
A conforming builder MUST:

- save by itself shortly after the analyst stops changing the deck, with one save
  in flight at a time;
- on `composition_draft_version_conflict`, merge by slide with the current
  document: slides changed on one side only are taken from that side, and when
  both sides changed one slide it shows both and the analyst picks. Nothing is
  dropped without the analyst seeing it;
- repeat a save whose answer was lost with the same `client_txn_id`;
- keep unsaved changes across a lost connection or a reload;
- draw slides with the slide kit, so the builder shows what the export prints;
- draw diagrams in a sandboxed frame whose page cannot make network requests,
  and show the reason when a diagram is not drawn (REQ-RC-111), leaving
  drawing editing on a fault even when an older drawing remains visible;
- show images only through Evidence's preview (REQ-RC-120, REQ-RC-121);
- keep the last good drawing of a diagram on screen while its text does not
  parse;
- change a flowchart's text from its drawing editor only in the lines that
  the action concerns, and keep every other character of the text;
- offer drawing editing only for text it reads exactly as Mermaid does, and
  otherwise leave the text to the text editor;
- drop the hand placement of a box that the diagram text no longer
  contains once the analyst leaves the text, and not while the analyst is
  typing.

**REQ-RC-142**
The builder MUST NOT refuse, warn about or mark content for what it says or
cites. The only notices it gives on content are the small-text warning of
REQ-RC-114, the reasons a diagram or image is not drawn or shown, and the
offers of REQ-RC-106 for copied text whose record changed. They appear only
in the builder, never on a slide as presented or exported.

**REQ-RC-143**
A builder that drafts a map from selected Timeline events MUST draw only
links the incident records, and the same events with the same record states
MUST give byte-identical canonical map slides before insertion, whatever
order they were selected in. When comparing inserted slides, replace only
the freshly allocated slide and block IDs with their respective ordinals
in document order. All other members, including diagram identifiers,
sources and their order, MUST match exactly. The drafting rules follow.

- Events are numbered from 1 by `timeline.activity_sort_ts`, events without
  one after those with one, ties by `record_id`.
- An event's ends are the records named by the resolved items of its
  `timeline.host_refs` and then its `timeline.identity_refs` (Core 01), in
  each field's served order, each record once. Unresolved items are not
  drawn.
- Each end is one box, in order of first appearance, labelled with the
  item's display text and shaped as the Incident panel inserts a box for
  that kind of record.
- An event with exactly two ends is one line between them, labelled with
  its number and drawn without arrowheads: the record says which records an
  event involved, not which way it went.
- Any other event is a circle labelled with its number, joined to each of
  its ends by a line without a label or arrowheads.
- A key lists each event on its own numbered line, as the Incident panel
  inserts the event as text. A key longer than one text block's limits
  continues in the next block.
- Every box, every line between an event's two ends and every circle has a `sources` entry for its record with `target` set; the lines that join a circle to its ends have none, since the circle's entry names their event; the key's entries have `target` `null`.

The map is a flowchart, `flowchart LR`, in a new slide titled `Event map`,
with the map in an eight-twelfths column and the key, in small text, in a
four-twelfths column. The draft is ordinary content that nothing marks. The
builder MUST refuse, naming the limit and changing nothing, a selection of
more than 50 events or one whose map would hold more than 150 boxes.

# 13. Limits

**REQ-RC-150**
Requests and documents MUST stay within Table 13-A. A save or create that would
exceed a document limit fails with `composition_limit_exceeded`, whose details
carry `field` and `limit`; the canonical document bound carries `limit` only.

**Table 13-A. Limits**

| What | Limit |
| --- | --- |
| Slides in a deck | 120 |
| Rows on a slide; columns in a row | 3; 4 |
| Blocks on a slide | 30 |
| Steps on a slide | 20 (steps 0 to 20) |
| Slide title; speaker notes | 200; 10,000 scalar values |
| Text block | 5,000 scalar values over every `text` and `marker`; 2,000 parts, counting each node, line, list item, strip segment, table row, table cell and inline item |
| Rows of a table in text; columns of one | 40; 12 |
| Mermaid text in a diagram | 64 KiB of UTF-8 |
| Positions in a diagram; dimmed boxes in a diagram; marks on a block; covers on an image; sources on a block | 500; 500; 50; 50; 200 |
| Whole document, canonical | 4 MiB |
| Source image | 40 million pixels, or 20 million at 16-bit samples; 30 million samples for a progressive JPEG; and Evidence's preview size limit |
| An exported image after crop and covers | 10 MiB of PNG |
| Images in one export | 250, and 100 MiB together |
| PDF | 250 MiB |
| Export Jobs running per incident | 4 |
| Export attempts per process | 1 |
| PDF bytes stored per incident | An export starts only below 5 GiB |
| Exports kept per deck | The newest 20 |

# 14. Fixed Rules

**REQ-RC-160**
A deck follows only these rules beyond its structure and limits. Each protects a
person or a system. Core 04 owns them as security requirements; this table points
to them and adds nothing.

**Table 14-A. Fixed rules**

| Rule | Owner | Who it protects |
| --- | --- | --- |
| Slides run no scripts and load nothing from a network; the builder draws diagrams where no network request can leave (§9) | Core 04 REQ-04-046d, REQ-04-046e | Everyone who opens the deck |
| An image is shown or exported only while Evidence would preview its file, and only from the deck's incident (§10) | Core 04 REQ-04-046f | The viewer, the incident and other incidents |
| The original evidence file never changes; covers are applied to the pixels (§10) | Core 04 REQ-04-046g | The evidence, and the people in it |
| A deck is internal; sharing beyond the incident's members needs its own design | Core 04 REQ-04-046h | Affected parties |

# 15. Validation And Error Registry

**REQ-RC-170**
Creating or saving a deck MUST check only the document's structure (§7) and the
limits (§13), in that order, and report the first failure. It MUST NOT check
what diagram text draws, whether an evidence file can be shown, or what text
says. Those are drawing outcomes (§§9 to 11).

**REQ-RC-171**
Route rejections use the validation codes of Table 15-A in `error.details.code`,
with the safe detail keys of Table 15-B and no others. A conforming
implementation MUST NOT emit another validation code without revising this table.

**Table 15-A. Validation Codes**

| Code | Status | Meaning |
| --- | --- | --- |
| `composition_schema_invalid` | `400` | A closed-schema, type, null, token, grammar or cross-member rule of §§6, 7 or 10 is broken. |
| `composition_duplicate_id` | `400` | A `slide_id` or `block_id` repeats. |
| `composition_limit_exceeded` | `400` | A §13 limit is exceeded. |
| `composition_not_found` | `404` | No such deck in the incident. |
| `composition_export_not_found` | `404` | No such export of the deck. |
| `composition_draft_version_conflict` | `409` | `base_draft_version` is not current. |
| `composition_resource_retired` | `409` | The deck is retired. |
| `composition_digest_mismatch` | `409` | Stored bytes did not read back identically. |
| `composition_export_empty` | `409` | The deck has no slides. |
| `composition_export_limit_exceeded` | `409` | The incident has four running exports. |
| `composition_export_storage_exceeded` | `409` | The incident's stored exports hold 5 GiB of PDF or more. |

The export Job's failure code `composition_export_failed` and its reasons are in
Table 11-B.

**Table 15-B. Safe Detail Keys**

| Key | Type | Rule |
| --- | --- | --- |
| `code` | string | The validation code. |
| `field` | string | Member path without values. |
| `limit` | `finite_integer` | The limit exceeded. |
| `current_draft_version` | `positive_integer` | With `composition_draft_version_conflict`. |
| `reason_code` | string | With `composition_export_failed`. |
| `image_reason` | string | With reason `image_unavailable`. |
| `slide_number`, `slide_id`, `block_id` | integer, `local_id`, `local_id` | With `composition_export_failed`. |
| `construct` | string | With `diagram_construct_refused`: the Table 9-A construct's name. |

**REQ-RC-076a**
Report Composition consumes no generic Extensions transaction, portability,
backup/restore, Snapshot/Reporting participant, state-presence or capability
interface. Its export Job is declared by the `snapshot_reporting` profile and run
by Report Composition's worker; it reaches the renderer installation only
through the narrow rendering port that Reporting §24 defines for the sandbox.
Decks are not part of incident bundles.

# 16. Behavioral Acceptance Scenarios

**REQ-RC-084**
Tables 16-A and 16-B summarize observable behavior for implementation and
review. They do not require a fixture corpus, one test per row, stable test
identities, or a requirement-to-test completeness map. Current behavior without
observable evidence MUST be implemented and tested, or this NLSpec MUST be
revised before that behavior is removed or moved to a future profile.

**Table 16-A. Behavior Scenarios**

| Scenario label | Scenario | Pass condition |
| --- | --- | --- |
| `RC-FIX-101` | The six shared test decks: a full map, a key step with screenshots, before and after, an overlap, a sequence and text only, with a branch, a failed attempt, parallel activity, a return, an unlinked step, a hand-placed diagram, reveal steps and a covered screenshot. | Each saves, draws and exports; the PDF pages match the builder's drawing within 1 px. |
| `RC-FIX-102` | The same document serialized with members in another order. | `document_sha256` is the same. |
| `RC-FIX-103` | Duplicate `slide_id` and `block_id`; unknown members; explicit nulls where not nullable; widths that do not add up to 12. | Each fails with its §15 code before any change. |
| `RC-FIX-104` | Every §13 limit at its bound and one past it. | The bound saves; one past fails with `composition_limit_exceeded`. |
| `RC-FIX-105` | A save with a stale `base_draft_version`. | `composition_draft_version_conflict` with `current_draft_version`; nothing changes. |
| `RC-FIX-106` | Diagram text that does not parse, of another type, and using each Table 9-A construct. | Each saves; none is drawn; the builder names the reason; an export fails naming the slide and the reason. |
| `RC-FIX-107` | Text with HTML, Vue, Slidev syntax, Mermaid syntax and web addresses. | Shown as typed; no element, link or request results. |
| `RC-FIX-108` | A hand-placed flowchart with groups and dashed arrows. | Boxes are at their positions, groups enclose their boxes, and two drawings are byte-identical. |
| `RC-FIX-109` | Image blocks from a PNG, a JPEG, a GIF, a WebP file, a quarantined file, another incident's record, an image declaring too many pixels, a 16-bit PNG declaring 21 million pixels and a full-colour progressive JPEG declaring 11 million pixels. | The first three show in the builder and export; the others show as withheld and fail the export with `image_unavailable` and their `image_reason`. |
| `RC-FIX-110` | A covered screenshot exported to PDF. | The covered pixels are absent from the PDF, the generated PNG has no metadata, and no source metadata or original image survives PDF encoding. |
| `RC-FIX-111` | A file quarantined after its image was put on a slide. | The builder shows it as withheld and an export fails with `image_unavailable`. |
| `RC-FIX-112` | Two exports of a covered, cropped image. | The image bytes in both PDFs are the same. |
| `RC-FIX-113` | A broken diagram on slide 7. | The export fails with `slide_number=7`. |
| `RC-FIX-114` | 21 exports of one deck. | The oldest is gone after the 21st. |
| `RC-FIX-115` | Access lost before the Job reads the deck, and before it stores the PDF. | No PDF in either case. |
| `RC-FIX-116` | Route authorization for viewer, editor, reviewer, admin, no membership and deployment-admin only. | Table 6-A roles hold, and deployment-admin-only access is refused. |
| `RC-FIX-117` | Route idempotency: exact replay, same key with another body, stale version, schema failure, not found, authorization failure, success. | Outcomes match Table 6-A2. |
| `RC-FIX-118` | Retire, then read, save, export, download and delete an export. | Read, download and delete succeed; save and export fail with `composition_resource_retired`. |
| `RC-FIX-119` | Thirty selected events with branches, failed attempts, parallel activity, a return, an event with one end and one with three, selected in two different orders. | Each event appears once; each numbered line and circle names its event in `sources`; spokes have no separate source and join only recorded ends; the drafts match byte for byte under REQ-RC-143. |
| `RC-FIX-120` | A record copied into a text block and into a box changes, then the deck opens; `Keep mine`, then a reopen; another change, then a reopen; a record deleted. | Each change is offered and nothing on the slide changes until the analyst chooses; after `Keep mine` there is no offer until the next change; the deleted record is offered with `Keep mine` only. |
| `RC-FIX-121` | A screenshot's file replaced after its covers were set. | The builder shows it withheld with `Use the new file`, and an export fails with `image_unavailable` and `file_changed`. |
| `RC-FIX-122` | A slide with stepped blocks, a stepped mark, and stepped boxes whose arrows have no step. | Present and the one-page-per-step PDF show the same parts at each step, and no arrow shows before both of its ends. |
| `RC-FIX-123` | `Copy slide and dim the rest` with a flowchart box selected in drawing editing. | The copy dims the other blocks, the other boxes and their arrows; the original slide is unchanged. |
| `RC-FIX-124` | An incident whose stored exports hold 5 GiB of PDF, then the same incident after one export is deleted. | The first refuses a new export with `composition_export_storage_exceeded` and admits no Job; the second admits it. |
| `RC-FIX-125` | A bar and line chart with categories, one with a numeric axis and a pie chart, each at its Table 9-A bound and one past it. | At its bound each saves, draws and exports, and two drawings are byte-identical. One past it each saves and is not drawn, and the builder and a failed export name its construct. |
| `RC-FIX-126` | A flowchart whose boxes name icons of the deck icon list, laid out automatically and with hand placement; a box that names an icon outside the list; a sequence participant with an `icon`. | The first two draw their glyphs with no request, export, and are byte-identical in two drawings. The others save and are not drawn, and the builder and a failed export name `icon`. |
| `RC-FIX-127` | A quadrant chart, a Sankey diagram and a fishbone diagram, each at its Table 9-A bound and one past it. | At its bound each saves, draws and exports, two drawings are byte-identical, and the Sankey's drawing holds no gradient. One past it each saves and is not drawn, and the builder and a failed export name its construct. |
| `RC-FIX-128` | A slide whose text and diagram labels hold symbols, an emoji written with a variation selector, and a character no deck font holds. | It saves with its selectors, draws without them and exports; the PDF page matches the builder's drawing within 1 px. |
| `RC-FIX-129` | A record whose text holds `*`, backticks, `- ` at a line start and `:badge[x]{.red}`, copied into a text block; and documents whose text content breaks each rule of Tables 7-F1 to 7-F1j and each text bound of Table 13-A. | The copy is stored and drawn as its characters; each such document is refused, naming the member. |
| `RC-FIX-130` | A code block in each language of Table 4-C's `code_language` and one with `null`; code blocks at the text bound, in each language, whose `text` is one character or one pair repeated, as one line and as many; and documents whose code block lacks `language` or holds another value. | Each block saves, draws and exports. A block with a language shows its kinds of token in colors, with each character where the `null` block draws it, and its PDF page matches the builder's drawing within 1 px. Coloring one of those texts repeated sixteen times takes less than sixty-four times as long as coloring it once. Each such document is refused with `composition_schema_invalid`. |
| `RC-FIX-131` | A text block into which the analyst types and pastes `**a**`, a backtick, `- ` at a line start and `:badge[x]{.red}`; pastes bold text copied outside the builder and bold text copied from a text block; uses each command of REQ-RC-109 on selected text and takes each form away again; adds, removes and moves an item of a numbered list whose first `marker` is `31.`, then edits the text of one item; and opens a text block for editing and leaves it unchanged. | The typed and pasted characters are stored and drawn as those characters. The outside text is stored plain and the builder's copy bold. Each command stores the form it names with every character of the selected text in order, and taking the form away leaves those characters. After each change of its items the list is numbered from 31 in order, and the edit of one item's text changes no `marker`. The unchanged block changes nothing in the deck. |
| `RC-FIX-132` | A numbered list whose start the analyst sets to 7, and to which the analyst then adds an item. | Its items are numbered from 7 in order, before and after the item is added. |
| `RC-FIX-133` | A table of 40 rows and 12 columns with a short text in each cell; and, in a text block of each `size`, a table whose `widths` are 1, 30 and 100, whose `header` is true, and whose cells hold nothing, two lines, each `kind` of run, a badge, a swatch and 64 letters without a space. | Each saves, draws and exports, and its PDF page matches the builder's drawing within 1 px. Each column has its part of the table's width, and nothing of a cell is drawn outside it. |
| `RC-FIX-134` | A text block in which the analyst makes a table of three lines, adds a row and a column, removes a row and a column, sets `header` and the width of a column, copies a range of two rows and two columns into the last cell, and takes the table away. | The table starts with a row for each line and two columns. Adding and removing change no other cell, no other entry in `widths` and not `header`. The copied cells stand in the last cell and in the rows and columns the table gained for them. Taking the table away leaves a paragraph for each cell that had lines, row by row, with its characters and forms. |
| `RC-FIX-135` | Cells copied outside the builder: three rows of four, one cell with a line end and one that spans two columns; one cell alone; 41 rows; two cells of the workbook and one cell of it, each with a value that starts with `-`; and a table whose markup holds a script, an image address with an error handler and a style that names an address. Each pasted into a paragraph; the first also into a table's last cell, into a code block, and without its markup. | The first makes a table of three rows and four columns, without headings, whose cells hold their characters and no form; in the last cell the table grows for it; in the code block and without its markup it is stored as its characters. The single cell is pasted as characters. The 41 rows are refused with the limit named and change nothing. The workbook's values are pasted without an added apostrophe, the two as a table and the one as characters. The last pastes its cells' characters; no script runs and no request is made. |
| `RC-FIX-136` | A flowchart drawn without hand placement, then with one box placed by hand, then without it again. | No other box moves in the second drawing. The third is byte-identical to the first. |
| `RC-FIX-137` | Flowcharts and state diagrams whose arrows pass several rows of boxes and cross groups, up to the bounds of Table 9-A; arrows between a box and a group around it, in both directions; the flowcharts again with boxes placed by hand. | No line runs behind a box that is not one of its ends. Every arrow has a visible line. Without hand placement no name or label is covered. Two drawings are byte-identical. |
| `RC-FIX-138` | The six shared test decks of RC-FIX-101; a slide whose text holds a web address and a file path that each need several lines, Greek, Cyrillic, Hebrew and accented text, symbols and an emoji; a slide with a table and a code block; and a slide for each diagram type of REQ-RC-110, each in the builder and in its exported PDF. | REQ-RC-132a holds for every page. |

**Table 16-B. Acceptance Criteria**

| ID | Criterion | Owner section | Pass condition | Failure condition |
| --- | --- | --- | --- | --- |
| `RC-AC-AUTH-001` | The authority boundary is explicit. | §1 | Decks, images and exports are this NLSpec's; generated reports and releases are Reporting's. | A deck reads a snapshot or enters a release. |
| `RC-AC-SCOPE-001` | No rule governs content. | §§3, 14 | Saving and exporting never depend on what text says or cites. | A save or export fails, or the builder warns, because of content. |
| `RC-AC-LIFE-001` | Saving is deterministic. | §5 | Saves need the current `draft_version`, which grows by one. | A stale save changes the deck. |
| `RC-AC-ROUTE-001` | Routes are unambiguous. | §6 | Each route has its role, idempotency, request and response. | A route lacks one. |
| `RC-AC-ROUTE-002` | Route outcomes and replay are deterministic. | §6 | Table 6-A2 holds. | A failed request changes state, or a replay is checked against current state. |
| `RC-AC-CANON-001` | Document bytes and digest are stable. | §7 | `document_sha256` depends only on the document's canonical bytes. | It depends on member order, whitespace or storage. |
| `RC-AC-TEXT-001` | Text cannot run code or link. | §8 | Text is drawn as text nodes only. | Text produces an element, a link or a request. |
| `RC-AC-DIAGRAM-001` | Diagrams draw safely. | §9 | Table 9-A constructs are not drawn; passive SVG meets the deck SVG list. | A drawing runs code, links, fetches or carries a refused element. |
| `RC-AC-DIAGRAM-002` | Drawings are reproducible. | §9 | Two drawings are byte-identical. | They differ. |
| `RC-AC-IMAGE-001` | Images come only from previewable evidence of the incident. | §10 | The builder shows images only through Evidence's preview, and every export applies REQ-RC-123. | A quarantined, foreign or non-image file is shown or exported. |
| `RC-AC-IMAGE-002` | Covers remove pixels from exports. | §10 | Covered pixels are absent from the exported PDF. | A covered area is recoverable from the PDF. |
| `RC-AC-IMAGE-003` | Covers stay on the file they were set on. | §10 | RC-FIX-121 holds. | A crop, cover or mark is drawn or exported on another file. |
| `RC-AC-SOURCE-001` | Copies change only by the analyst's choice. | §7 | RC-FIX-120 holds. | Opening a deck changes a slide, or a kept copy is offered again before its record changes. |
| `RC-AC-MAP-001` | Drafted maps use only recorded links. | §12 | REQ-RC-143 holds for RC-FIX-119. | A line without a recorded event, a drawn direction, or two drafts of one selection that differ. |
| `RC-AC-EXPORT-001` | An export holds what it printed. | §11 | The export's document digest and PDF digest match what was rendered. | An export changes after a later save. |
| `RC-AC-EXPORT-002` | Failures name the slide. | §11 | `slide_number` and `reason_code` identify the problem. | The analyst cannot tell which slide failed. |
| `RC-AC-BUILDER-001` | The builder shows what prints. | §12 | The builder and the export draw with the same kit, profile and fonts. | They differ by more than 1 px. |
| `RC-AC-BEHAVIOR-001` | Current behavior has durable evidence or a prior specification disposition. | §16 | Production-facing tests or public targets prove retained behavior without relying on IDs, counts, or status rows. | A current behavior is represented only by accounting metadata or an executable placeholder. |
