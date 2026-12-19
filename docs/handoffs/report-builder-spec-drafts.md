# Report builder specification drafts

Status: drafts of 2026-12-16 for Phase 1 of the
[report builder build tracker](report-builder-build-tracker.md). Nothing here is
adopted. Each unit is adopted on its own by the maintainer; an adopted unit is
applied to its owner documents and recorded in
[Appendix J](../spec/J_adoption_records.md) (a §J.1 paragraph and a §J.2 row).
Until then the adopted documents do not change.

The design these units carry is the tracker's §2 and §4. Where a unit and the
tracker disagree, the tracker is the intent and the unit is the defect.

## Decisions settled by recommendation (BW-1.1)

The tracker's §6 says each recommendation applies unless the maintainer says
otherwise before the phase that needs it. These are the Phase 1 and Phase 5
answers the drafts below use.

| Question | Answer used |
| --- | --- |
| Q3. Should an exported PDF record an incident snapshot? | No. An export records the document it rendered, that document's SHA-256 and the export time. |
| Q4. Who may download a PDF? | Anyone who may read the deck. For a generated report, anyone who may read the release. |
| Q5. How long are exports kept? | The newest 20 per deck, each with the document it rendered. |
| Q6. How many visual themes? | One light theme. Its color names are `red`, `blue`, `navy`, `grey` and `dashed`. |
| Q11. Are decks part of incident bundles? | No. |
| Q13. Keep Slidev as the deck print host? | Yes. |

## Units

| Unit | Owner documents | Needed by | State |
| --- | --- | --- | --- |
| SU-3 | Core 00 REQ-00-065; Core 01 §§3.3.3, 12.1, 17.1, 17.3; Reporting §22; Core 03 REQ-03-287b; Core 04 acceptance criteria; Extensions 0.14.12 | Phase 2 | Drafted |
| SU-1 | Report Composition NLSpec 2.0.0 | Phase 3 | Drafted |
| SU-2 | Reporting NLSpec 2.0.0; Core 02 REQ-02-143b | Phase 3 | Drafted |
| SU-4, SU-5 | Core 01 | Phase 3 | Drafted |
| SU-6 | Core 03 | Phase 3 (Part A), Phase 6 (Part B) | Drafted |
| SU-7 | Core 04 | Phase 3 | Drafted |
| SU-8 | Core 00, Extensions, Report Composition 2.1.0, OpenTelemetry, Reference Pack | Phase 3 (parts a, c), Phase 6 (part b) | Drafted |
| SU-9 | Core 01 Evidence operations, Core 04 criteria | Phase 4 | Drafted |
| SU-10 | Domain | Phase 3 (part a), Phase 6 (part b) | Drafted |
| SU-11 | Design | Phase 6 | Drafted |

## SU-3. Open generated reports

Closes G-1 for today's generated reports. It stands alone: it does not depend on
any other unit, and Phase 2 can start once it is adopted and migration 00053 is
authorized.

**Why.** A finished release cannot be opened. No route serves its file, and
REQ-03-287b forbids the workbook from implying a download endpoint. The only file
route, retained report artifacts, serves imported history to editors and above.

**What it changes.** Two read routes: the incident's releases, newest first, and
the primary file of one release. The workbook lists releases and offers `Open` and
`Download`. No new error code, Job, state or stored member; release bytes and
manifests do not change. Who may read a file is who may read the release today:
any current incident member. Invalidated releases are not served, so invalidation
keeps its meaning. Release files move into database chunks (G-12) with outputs unchanged. The
only adopted text that names a storage form is the Core 01 REQ-01-647 object
family "Reporting render and preview members", which covers the object-storage
branch that nothing writes; it is removed with that branch.

### Core 01 §3.3.3

**Insert in the REQ-01-033 route-family list, after `/api/v1/releases/*`:**

> `/api/v1/incidents/{incident_id}/releases`,

**Insert in the `snapshot_reporting` entry of the REQ-01-544 mapping, first in
its ordered list:**

> - `/api/v1/incidents/{incident_id}/releases`

### Core 01 §12.1

**Replacement for the sentence of REQ-01-647 that begins "The current object
families are":**

> The current object families are Evidence blobs, import source streams,
> Extension staged objects, Incident Bundle files and Reference Pack members.

### Core 01 §17.1

**Replacement for the reserved roots of the `Snapshot and Reporting` row of Table
17.1-A:**

> `/api/v1/incidents/{incident_id}/report-compositions`, `/api/v1/snapshots`,
> `/api/v1/releases`, `/api/v1/incidents/{incident_id}/releases`,
> `/api/v1/incidents/{incident_id}/retained-report-artifacts`

### Core 01 §17.3

**Replacement for the opening sentence of REQ-01-476, through the route roots:**

> The Snapshot and Reporting Extension Profile MUST expose this minimum public
> route surface under `/api/v1/snapshots/*`, `/api/v1/releases/*`,
> `/api/v1/incidents/{incident_id}/releases`,
> `/api/v1/incidents/{incident_id}/retained-report-artifacts/*`, and
> `/api/v1/incidents/{incident_id}/report-compositions/*`:

**Insert in the REQ-01-476 list, after `GET /api/v1/releases/{release_id}`:**

> - `GET /api/v1/incidents/{incident_id}/releases`,
> - `GET /api/v1/releases/{release_id}/content`,

**Replacement for the `Verified by` line of REQ-01-476:**

> Verified by: AC-266, AC-267, AC-268, AC-678, AC-679

**Insert in Table 17.3-A, after the `GET /api/v1/releases/{release_id}` row:**

> | `GET /api/v1/incidents/{incident_id}/releases` | Incident-scoped collection read; Core cursor pagination query only | Page of `release` resources, newest first (REQ-01-478a) | No | `incident_not_found`, `invalid_pagination_request` |
> | `GET /api/v1/releases/{release_id}/content` | Singleton read | Streamed primary release file with attachment disposition (REQ-01-478b) | No | `release_not_found`, `release_state_conflict`, `invalid_pagination_request` |

**New requirements, after REQ-01-478:**

> **REQ-01-478a**
> `GET /api/v1/incidents/{incident_id}/releases` MUST return a Core cursor page
> of `release resource` objects serialized exactly as REQ-01-478 defines them,
> one for each release of the route incident in every `release_state`. The
> logical collection is ordered by `created_at` descending, then by `release_id`
> descending in exact code point order of its canonical text, before
> pagination. The route has no filter. Omitted pagination members use the Core
> default limit.
>
> A caller may list the releases of an incident exactly when that caller may
> read each of them through `GET /api/v1/releases/{release_id}`: current
> incident membership in any role. The `deployment_admin` capability alone
> grants nothing. An unknown incident, or one the caller cannot see, returns
> `incident_not_found`. The incident is named by the route path, so this error
> does not disclose a hidden reporting resource under REQ-01-479.
> Profiles: snapshot_reporting
> Verified by: AC-678
>
> **REQ-01-478b**
> `GET /api/v1/releases/{release_id}/content` MUST return the bytes of the
> release's primary file: the `files[]` member at the bundle manifest's
> `primary_path` (Reporting §22). For `output_kind='slidev'` this is the PDF;
> for `output_kind='mermaid'` it is the SVG. It is a singleton read: pagination
> and other query members fail with `invalid_pagination_request`.
>
> A caller who cannot read the release through `GET /api/v1/releases/{release_id}`
> receives `release_not_found`. A release whose `release_state` is
> `render_failed` has no file and fails with `409`, `release_state_conflict` and
> `reason_code='render_failed'`. An `invalidated` release fails with `409`,
> `release_state_conflict` and `reason_code='already_invalidated'`. Releases in
> `pending_approval`, `approved` and `published` are served, so reviewers can
> read what they approve.
>
> A successful response is `200` with `Content-Type` equal to the file item's
> `media_type`, `Content-Length` equal to its `byte_size`,
> `Content-Disposition: attachment` with the file name `release-` followed by
> the canonical `release_id` and the extension for that media type,
> `X-Content-Type-Options: nosniff`, `Cache-Control: no-store`, and
> `Content-Security-Policy: sandbox; default-src 'none'`. The body is never
> wrapped in the success envelope.
>
> The server streams the file in bounded pieces and never holds a whole file
> in memory. It checks the byte count and the file item's `sha256` while
> streaming. A mismatch, or a read that cannot finish, aborts the response
> before its last byte, so a client never receives a complete substitute.
> Authorization and file selection share one read transaction.
> Profiles: snapshot_reporting
> Verified by: AC-679

**Append to REQ-01-479, after "Terminal-state failures MUST use
`release_state_conflict`.":**

> Content reads of a `render_failed` or `invalidated` release also use
> `release_state_conflict` (REQ-01-478b). The incident-scoped release list
> returns `incident_not_found` for an incident the caller cannot see.

**Replacements for two rows of the `release_state_conflict` reason-code table:**

> | `already_invalidated` | The requested approve, publish or invalidate action, or a content read, targeted a release already in `invalidated` state. |
> | `render_failed` | The release render failed, so the release cannot be published or invalidated and has no file to read. |

### Reporting §22

**New requirement, after REQ-RPT-107a:**

> **REQ-RPT-107b**
> A successful release's primary file is the `files[]` member named by
> `primary_path`. Reporting MUST retain the bytes of every listed file, unchanged,
> for as long as the release record exists, so that Core 01 REQ-01-478b can serve
> and verify them against the file item's `byte_size` and `sha256`. Serving a
> file does not change the release, its manifest, its approvals or its state.

### Core 03 §4.3.2

**Replacement for the sentence of REQ-03-287b that begins "The UI MUST identify
the output as an internal draft":**

> The UI MUST identify the output as an internal draft and MUST NOT imply
> approval or publication. The control MUST list the incident's releases, newest
> first, through `GET /api/v1/incidents/{incident_id}/releases`, and MUST offer
> `Open` and `Download` for each release that Core 01 REQ-01-478b serves.
> `Download` saves the bytes from the content route. `Open` shows the same bytes
> from browser memory: a PDF in the browser's PDF viewer, an SVG as an image. The
> UI MUST NOT load a release file as an HTML or SVG document of the application's
> origin.

### Core 04 acceptance criteria

**New criteria, in §9.3 after AC-307 (the Snapshot and Reporting criteria). The
IDs continue the document's sequence after AC-677:**

> - **AC-678**: `GET /api/v1/incidents/{incident_id}/releases` returns every
>   release of the incident, in every `release_state`, as exact REQ-01-478
>   `release resource` objects, newest `created_at` first with `release_id` as
>   the tie-breaker, across Core cursor pages; any current incident member may
>   list; a deployment administrator without membership, an unknown incident and
>   a hidden incident all receive `incident_not_found`.
>   - Claim: `snapshot_reporting`
> - **AC-679**: `GET /api/v1/releases/{release_id}/content` returns the primary
>   file of a `pending_approval`, `approved` or `published` release with its
>   recorded media type and size, attachment disposition, `nosniff`, `no-store`
>   and a sandbox content security policy, and bytes whose SHA-256 equals the
>   file item's; a caller who cannot read the release, including a member of
>   another incident, receives `release_not_found`; a `render_failed` release
>   fails with `release_state_conflict` and `reason_code='render_failed'`, an
>   `invalidated` one with `reason_code='already_invalidated'`; stored bytes that
>   no longer match the recorded digest end the response before its last byte.
>   - Claim: `snapshot_reporting`

### Core 00 and Extensions (SU-3)

The release
file route sits under the already reserved `/api/v1/releases` and needs no
major; the incident release list is a new unreserved family.

**Core 00 §4.2. Replacement for the `snapshot_reporting` row of the REQ-00-065
table:**

> | `snapshot_reporting` | `true` | `2` | adopted Reporting and Report Composition owner documents | `[]` |

**Extensions. Replacement for the front-matter line
`document_version: 0.14.11`:**

> document_version: 0.14.12

**Insert before the paragraph that begins "Version `0.14.11` is
adopted/current":**

> Version `0.14.12` is adopted/current by the maintainer's adoption of report builder unit SU-3, recorded in Appendix J. It is a coordinated patch: Table 6-A names `snapshot_reporting` contract major `2`, which adds the route family `/api/v1/incidents/{incident_id}/releases` for an incident's releases. The release file route sits under the already reserved `/api/v1/releases`. Extensions contract major 2 and every Extensions schema and algorithm are unchanged. The generated registry, owner-fragment, client-support and integrity artifacts change because the Snapshot and Reporting descriptor changes.

**Replacement for the opening words of the paragraph that begins "Version
`0.14.11` is adopted/current.":**

> Version `0.14.11` was adopted.

**Replacement for the `snapshot_reporting` row of Table 6-A:**

> | `snapshot_reporting` | `true` | `2` | `snapshot_reporting.claimed` | `/api/v1/incidents/{incident_id}/releases`; `/api/v1/incidents/{incident_id}/report-compositions`; `/api/v1/incidents/{incident_id}/retained-report-artifacts`; `/api/v1/releases`; `/api/v1/snapshots` | `[]` | none |

Phase 2 then sets `contract_major` 2 on the `snapshot_reporting` entry of the
authored `contracts/extensions/fragments/core00.recognition.json`, beside SU-3's
route contribution, and runs `make generate`, which rewrites
`contracts/extensions/build/client-support.json`.

### Projections and what adoption does not do (SU-3)

Adoption changes the documents above only. Phase 2 then updates the typed
projections through Make: the two operations in
`contracts/openapi-source/owners/module.reporting` and its change set, the
`snapshot_reporting.incident_releases_route` contribution in
`contracts/extensions/fragments/snapshot_reporting.participation.json`, the
removal of the `reporting.render_preview_members` object family from Reporting's
recovery contribution and the Recovery contracts, and `make generate`. Adoption does not authorize migration 00053 (tracker Q2).

## Shared identifiers for the Phase 3 to 6 units

The units below cite these names and sections. SU-1 defines them; the other units
only refer to them.

| Name | Meaning |
| --- | --- |
| Report Composition NLSpec 2.0.0 | The SU-1 replacement. Sections: §1 scope and authority, §2 normative language, §3 purpose and non-goals, §4 concepts and identifiers, §5 deck lifecycle, §6 routes, §7 deck document, §8 text, §9 diagrams, §10 images, §11 exports, §12 saving and collaboration, §13 limits, §14 fixed rules, §15 validation and errors, §16 acceptance. |
| `cartulary.report_composition.v2` | The deck document (§7) |
| `cartulary.report_composition_resource_view.v2`, `cartulary.report_composition_list_item.v2` | Deck resource views (§6) |
| `cartulary.report_composition_export_view.v1` | One export (§11) |
| `/api/v1/incidents/{incident_id}/report-compositions` | Deck routes, with `/exports` below each deck (§6, §11). Images have no route of their own: the builder uses Evidence's preview handles, and the export Job makes the pixels (§10). |
| `snapshot_reporting.composition_export_v1` | The export Job kind; success code `composition_exported`; one resource reference of kind `composition_export` |
| `snapshot_reporting` contract major 2 | Removes the composition preview Job, the release composition tuple and the `versions`, `validate` and `preview` routes; adds the export Job and its routes, and the deck invalidation stream (`extension_resource_changed`) |
| Workspace key `report_builder` | The builder workspace (SU-6, SU-8); declared with its screen in Phase 6 |
| Error codes | Report Composition keeps its three `error.code` values, `invalid_request`, `not_found` and `conflict`, with a composition validation code naming the condition (§15). One new public code, `composition_export_failed`, is used only as the export Job's `error_summary.code` (SU-1 Table 11-B, SU-4). |

## SU-1. Report Composition NLSpec 2.0.0: the deck

The full replacement text is
[report-composition-nlspec-2.0.0-draft.md](report-composition-nlspec-2.0.0-draft.md).
On adoption its content, with the front-matter `status` set to
`adopted/current`, replaces `docs/report-composition-nlspec.md`.

**Why.** The 1.x document defines a composition as eleven edit operations
applied to a generated report through semantic anchors, with authored-text
roles, placeholders, diagram declarations, frozen versions, a validate route and
a preview Job. No screen uses it, it cannot express a slide an analyst draws, and
much of it exists to carry composition text safely through release approval,
which decks no longer enter (S-12). The design is tracker §4.

**What it changes.**

- §§1 to 3 are rewritten around the deck: the owner boundary names Evidence and
  Reporting's renderer and sandbox, and Table 3-A drops the ban on case facts and
  the template rows. It keeps the rule that a deck never changes workbook
  records, and adds evidence records, files, snapshots, templates and releases.
  REQ-RC-012 to 015 are rewritten.
- The lifecycle, replay, paging and role rules stay (REQ-RC-019 to 022, 027,
  027a, 029 to 034a), adapted: no template binding, no versions, a `title` on
  the resource (REQ-RC-022a), and the current version in conflict details.
- The deck document is §7, with rows of columns, three block kinds, steps, marks,
  badges and source entries, and every member required. Its digest covers the
  whole canonical document (REQ-RC-041).
- New sections: §8 text, §9 diagrams (with the deck SVG list of Table 9-B and the
  constructs that are not drawn, Table 9-A), §10 images (the builder shows them
  through Evidence's preview; the export Job makes the covered pixels, so nothing
  is stored and Core 01 REQ-01-452 holds), §11 exports, §12
  saving and the builder, §13 limits, and §14, which points to the fixed rules
  that Core 04 owns (SU-7, REQ-04-046d to REQ-04-046h). Saving checks structure
  and limits only (REQ-RC-170); what a diagram or image draws is found when it
  is drawn, so the deck always saves (S-10).
- §§8 to 11 and §13 of 1.x, the validate route and its summary schemas, the
  version and preview routes and schemas, and the preview Job are removed.

**Removed identifiers.** Requirements: REQ-RC-018, 023 to 026, 028, 034b (its
bounds move to REQ-RC-150), 035 to 035c, 039, 043 to 071b, 072 to 076 and 077 to
083a. Schemas: `cartulary.report_composition.v1`,
`cartulary.report_composition_resource_view.v1`,
`cartulary.report_composition_list_item.v1`,
`cartulary.report_composition_version_view.v1`,
`cartulary.report_composition_preview_view.v1`,
`cartulary.report_composition_preview_source.v1`,
`cartulary.report_composition_validate_request.v2`,
`cartulary.report_composition_validation_summary.v3`, `composition_issue.v1`,
`composition_op.v1`, `authored_text.v1`, `composition_diagram_decl.v1`,
`composition_diagram_layout.v1`, `composition_label_override_target.v1` and the
four anchor grammars. Route operations: `create_composition_draft_v1`,
`update_composition_draft_v1`, `freeze_composition_version_v1`. Validation codes:
every Table 12-E code not in the new Table 15-A. Job kind:
`snapshot_reporting.composition_preview_v4` and its success code
`composition_preview_rendered`. Scenario labels `RC-FIX-001` to `RC-FIX-027` and
the acceptance IDs for anchors, authored text, operations, validation, preview
and diagram layout.

**Citations elsewhere.** Outside the 1.x document, only Appendix J cites
REQ-RC identifiers, as history. Code and contracts cite them 163 times, all in
`internal/modules/reportcomposition`, one Reporting test and the OpenAPI 2.0.0
change set; Phase 3 replaces that code.

**Projections and what adoption does not do.** Phase 3 rewrites the OpenAPI owner
`module.reportcomposition` and its change-set entries, the Composition document
schemas, the extension fragments (SU-8) and the threat model. Phase 4 adds the
Evidence reader port and the image functions, with no route or table. Phase 5
adds the export Job. Adoption authorizes neither migration 00054 nor
00055 (tracker Q2).

**Checks against S-10 (K-4, BR-1.2).** The only content-facing rules are the
Core 04 rules that Table 14-A points to. Saving never depends on what a deck says. The builder's only content
warnings are the small-text warning and the reasons a diagram or image is not
drawn (REQ-RC-142). `sources` entries are checked for form only (REQ-RC-106).

## SU-2. Reporting NLSpec 2.0.0: generated reports only

Closes Reporting's side of G-3, G-5 and G-7 and carries A-2. It depends on SU-1:
the new REQ-RPT-021a cites Report Composition NLSpec 2.0.0 §9 and §11. SU-2 is
adopted together with SU-1, SU-4 and SU-7.

**Why.** Decks leave the release flow, and Reporting stops importing Composition
(S-12, A-2). Today Reporting accepts a composition through the release tuple and
through the composition preview Job. About 61 requirements carry branches that
exist only for compositions: the composition tuple, anchors, eleven operations,
authored text, manual diagram layout, preview identity, and their stage, failure,
reason and safe-detail codes. Several generated-report schemas also carry members
that exist only for those branches. They also hold two rules written for
generated reports that the builder must not inherit: the authored-text gate (G-3)
and the narrow Mermaid grammar (G-5).

**What it changes.** Reporting renders generated reports only. The composition
tuple, the composition preview Job, Table 17-D, authored text, anchors, manual
layout, `derive_deck_v2`, the composition reachability algorithm and every
composition-only code are removed. The members that served only compositions and
previews leave the generated-report schemas in one versioned step (new
REQ-RPT-039b and Table 9-L): `allow_authored_presentation_text`,
`preview_attempt_id`, `presentation_texts[]`, `layout_mode`,
`composition_layout`, and the `presentation_text` content class with its count.
Each schema that loses a member gets a new identifier, and the built-in
redaction profiles move to version `6`. New releases use Job kind
`snapshot_reporting.release_create_v5` with recipe v2. v4 Jobs are not
translated: the cutover rejects v4 Jobs still queued or running, and finished
ones are history. Releases recorded before the step keep their bytes and are
checked only against the digests they recorded, with no reader for any
superseded schema; they keep opening and downloading unchanged. The cutover
deletes stored preview Jobs, preview failure records, preview outputs and
preview reveal maps, and no reader remains for them. REQ-RPT-062e, 081, 084 and
085 are narrowed to generated reports. The new REQ-RPT-021a states the owner
boundary: Report Composition NLSpec 2.0.0 §11 uses Reporting's installed renderer
and render sandbox for deck PDF export under its own document contract. The
release tuple, Table 24-E, the render bundle and the §23 registries stay
generated-report rules. The render sandbox policy (§24.3) and Table 24-E do not
change. Two older defects are fixed as separately marked items: the missing
Table 23-F row for `diagram_direction_unsupported`, and the §16.2 stage version.
No new error code, Job type, route or stored member is added.

### Front matter and §1

**Replacement for the front-matter line `document_version: 1.6.0`:**

> document_version: 2.0.0

**Replacement for the first sentence of §1, which begins "Version `1.6.0` is adopted/current":**

> Version `2.0.0` is adopted/current by the maintainer’s adoption of report
> builder unit SU-2, recorded in Appendix J: Reporting renders generated reports
> only, accepts no report composition input, and decks leave the release flow
> (REQ-RPT-021a); the members that served compositions and previews leave the
> generated-report schemas in one versioned step (REQ-RPT-039b). Version `1.6.0`
> was adopted by the maintainer’s 2026-12-16 answer adopting the composition
> release-creation envelope and its reason-code correction, recorded in
> Appendix J.

**Replacement for REQ-RPT-001:**

> **REQ-RPT-001**
> This NLSpec governs only reporting-subsystem behavior inside the Snapshot and Reporting Extension Profile:
>
> - canonical reporting export-model derivation;
> - report, deck, and diagram intermediate models;
> - party-scoped disclosure partitioning after snapshot materialization;
> - redaction, token substitution, token manifests, and reveal-map production;
> - Mermaid source generation, validation, and local rendering;
> - Slidev source generation, validation, rendering, and export;
> - reveal-only presentation click steps;
> - the installed renderer and render sandbox, including their use by Report Composition deck export under REQ-RPT-021a;
> - render validation;
> - deterministic render-bundle packaging and hashing;
> - reporting-subsystem behavioral acceptance outcomes.

**Remove these rows of Table 1-A:** `Core 01 composition tuple` and `Core 04 authored presentation text gate`.

**Replacement for the `Report Composition NLSpec` row of Table 1-A:**

> | Report Composition NLSpec (`docs/report-composition-nlspec.md`) | Version 2.0.0 is adopted as the owner of the deck document and deck export outside the release flow (REQ-RPT-021a). |

### §3 and §4

**Replacement for the row of Table 3-A that begins "How are identities, hosts, indicators":**

> | How are identities, hosts, indicators, evidence, parties, and related entities represented in diagrams? | Completed Graph Projection consumption, diagram objects, Mermaid source generation, source references, overflow reporting, and validation. |

**Replacement for the row of Table 3-A that begins "How are Slidev decks generated reproducibly?":**

> | How are Slidev decks generated reproducibly? | `cartulary.reporting_slide_deck.v3`, Slidev subset validation, reveal-only click-step profile, toolchain snapshot, and deterministic render bundle. |

**Replacement for the six rows of Table 4-A from `Composition authoring ownership` through `Composition-authored case facts`:**

> | Report composition input | Reporting MUST NOT accept a report composition, a deck document, a composition preview, or authored presentation text as render input. Decks are authored and exported under Report Composition NLSpec 2.0.0 and never become releases (REQ-RPT-021a). |

### §5

**Remove these rows of Table 5-B:** the Core 01 row whose interaction begins
"Nullable composition tuple fields", the Core 01 row whose interaction begins
"Report-composition preview job or attempt identity", and the Core 04 row whose
interaction begins "Redaction-profile `allow_authored_presentation_text` control".

**Replacement for the `Report Composition NLSpec` row of Table 5-B:**

> | Report Composition NLSpec 2.0.0 (`docs/report-composition-nlspec.md`) | Deck document, deck lifecycle and deck PDF export. Its export (§11) uses Reporting's installed renderer and render sandbox under its own document contract and creates no snapshot, release, approval or redaction input. | `adopted-subsystem-current` | REQ-RPT-021a |

**Replacements for three rows of Table 5-C:**

> | Core 01 | `closed` | Reporting v1 route output vocabulary, `render_admitted_at`, `output_options`, `output_sha256=bundle_manifest_sha256`, redaction-manifest byte form, and `graph_projection_refs[]`. |
> | Core 04 | `closed` | Reveal-map sensitive-artifact authorization and retention, render sandbox boundary, superseded-record external-release default, `neutral_token_family` default, recipient partition validation boundary, and public Party-label permission default. |
> | Report Composition NLSpec | `closed` | The adopted Report Composition NLSpec 2.0.0 owns the deck document and deck export outside the release flow, satisfying REQ-RPT-021a. |

**Replacement for REQ-RPT-019a (from `**REQ-RPT-019a**` through the line before `**REQ-RPT-019b**`):**

> **REQ-RPT-019a**
> The Core-managed `snapshot_reporting` profile selects
> `snapshot_reporting_mode='no_participation'`. Its routes, Jobs, worker,
> renderer-runtime admission and state ownership remain Reporting-owned, except
> the deck routes, Job and state that Report Composition NLSpec 2.0.0 owns under
> REQ-RPT-021a. Rendering is execution of this subsystem, not an extension source
> contribution. Reporting consumes only explicitly selected typed sources admitted
> under Extensions EXT-REQ-232; no profile is queried merely because it is claimed.
>
> Release execution MUST admit the exact frozen
> `cartulary.reporting_export_model.v8` under the current derivation and
> schema-domain digest before rendering. Admission validates model identity,
> retained preparation and Reference Pack bindings, the frozen redaction profile,
> schema, canonical bytes, field classification and item limits. A changed model
> MUST NOT be accepted merely because a replacement digest is internally
> consistent. Canonical model bytes are bounded at 67,108,864 and model items at
> 1,048,576. The item count is the sum of sections, records, relationships,
> timeline events, subjects, diagrams, assets, support/source indices and all
> nested reporting blocks. No invocation envelope is added to these bounds. A
> rejected model causes no renderer call or output.
>
> Admission returns an isolated model so subsequent mutation cannot alter the
> retained input. It respects cancellation and the manifest-owned
> `export_model_materialization` deadline within the original total-attempt
> deadline. Failed-preparation, failed-render, atomic publication, proven-commit
> and indeterminate-commit rules remain unchanged. There is no render-export
> self-participant, generic emit context/result or injected identity transformation.
>
> The exact durable job facts Reporting owns in this profile are
> `snapshot_reporting.snapshot_create_v4` ->
> `snapshot_reporting.snapshot_create` with progress unit
> `snapshot_reporting.snapshot_create.materialization.v1`, and
> `snapshot_reporting.release_create_v5` ->
> `snapshot_reporting.release_create` with progress unit
> `snapshot_reporting.release_create.render_attempt.v1`. Their only worker kind is
> `snapshot_reporting.job_worker_v2`. Both jobs require route-scoped
> idempotency, a proof on terminal success, and precommit-observable
> cancellation under Core 01 REQ-01-634. Snapshot create permits one `snapshot`
> resource ref, and release create permits one `release` resource ref.
>
> Release v5 Jobs MUST retain a closed
> `cartulary.reporting_render_admission.v2` recipe before enqueue commits. The
> recipe freezes `preparation_algorithm=materialize_retained_reporting_render_v1`,
> the exact request, actor, snapshot metadata and source-capture digest, Reference
> Pack binding, release identity, fixed admission timestamp, complete template
> manifest and files, exact authored redaction policy, output options, recipients
> and Graph results. Authored policy, template, Graph and whole-recipe
> schema-domain digests MUST also be retained as independent typed admission
> metadata. Readers reject unknown members, missing members, changed bytes,
> retired algorithms or a mismatch with Jobs or snapshot admission. Private byte
> arrays use JSON base64 before canonicalization. The recipe MUST NOT contain an
> expanded snapshot or export model.
>
> Source expansion and content-dependent policy materialization MUST run as
> cancelable worker preparation, without retaining a Jobs transition lock. An
> unsupported selector or malformed public request still rejects before enqueue.
> Recipient membership in retained source is checked during preparation; failure
> produces a failed Job with owner diagnostics and no publishable output. This
> distinction MUST NOT weaken authentication, snapshot visibility, role or CSRF
> checks at admission. Worker preparation uses the retained authored policy
> bytes, never a fresh selector resolution. The public request/idempotency digest
> remains the exact normalized public request and is not replaced by a recipe or
> model digest.
>
> If the snapshot's exact pinned Reference Pack set cannot be reconstructed during
> worker preparation, the Job MUST fail with `error.code=required_reference_pack_unavailable`.
> The retained render diagnostic uses `failure_code=export_model_invalid`,
> `reason_code=required_reference_pack_unavailable`, and stage
> `export_model_materialization`. Infrastructure errors and cancellation MUST NOT
> be classified as missing content. No active or built-in set may be substituted.
>
> A completed preparation MUST retain only the closed
> `cartulary.reporting_render_preparation.v1` seal: `schema_id`,
> `admission_sha256`, `source_capture_sha256`, `snapshot_model_id`, `export_model_id`,
> `export_model_sha256`, `source_facts_sha256`, and `redaction_profile_sha256`.
> Its independent schema-domain digest binds the exact seal. Restart derives the
> same inputs from the recipe and capture and compares this seal; it MUST NOT
> rewrite a different preparation. Preparation, model admission, rendering,
> validation and publication share one manifest-owned total-attempt deadline.
> Cancellation or execution loss drains active work before terminal mutation.
>
> Candidate validation MUST finish before the final Jobs lock. The owner passes
> an opaque, detached candidate into publication; the transaction rechecks its
> recipe and preparation bindings and the live execution fence before committing
> output. No incident-sized model construction or redaction runs under that lock.
> A failure before preparation has no valid model or materialized-profile digest:
> it retains Job diagnostics and MUST NOT invent a release row or sentinel digest.
> After preparation, failed release rendering retains the truthful `render_failed`
> release identity and prepared digests. Recovery accepts these distinct states
> only with their exact retained evidence.
>
> Release/preview v2 and v3 Jobs and their full-model input formats are retired.
> The pre-production cutover rejects incompatible history before mutation; it
> provides no legacy reader, inferred provenance or in-place downgrade. Release v4
> Jobs are superseded under REQ-RPT-039b. Composition preview v4 Jobs are
> retired: the cutover deletes every retained composition preview Job, preview
> failure record, preview output and preview reveal map, and Reporting keeps no
> reader for any of them.
>
> Reporting admits only the immutable frozen model and its original digest before
> redaction and rendering. Release creation requires the
> `snapshot_reporting` claim and exact retained snapshot. Profile-local extension
> state metadata, migrations, codecs and backup bindings remain forbidden for this
> Core-managed profile. The former `snapshot_reporting.render_export` contribution
> and `snapshot_reporting.render_export_v1` emitter are retired; no compatibility
> callback or alternate rendering path is provided.

### §6

**Remove these rows of Table 6-A:** `manual diagram SVG`, `report composition`
and `composition anchor`.

**Replacement for the `Mermaid source` row of Table 6-A:**

> | `Mermaid source` | Validated `.mmd` text generated by this subsystem for retained diagrams from redacted export-model and graph-projection data. |

**Replacements for nine rows of Table 6-B** (the rows naming the export model,
section, token manifest, reveal map, redaction profile view, diagram, slide deck,
bundle manifest and redaction manifest schemas, each in its current place):

> | `cartulary.reporting_export_model.v8` | schema | §9 |
> | `cartulary.reporting_section.v3` | schema | §9 |
> | `cartulary.reporting_token_manifest.v4` | schema | §13 |
> | `cartulary.reporting_token_reveal_map.v4` | schema | §13 |
> | `cartulary.reporting_redaction_profile_view.v3` | schema | §13 |
> | `cartulary.reporting_diagram.v3` | schema | §15 |
> | `cartulary.reporting_slide_deck.v3` | schema | §17 |
> | `cartulary.render_bundle_manifest.v4` | schema | §22 |
> | `cartulary.redaction_manifest.v6` | schema | §13 |

**Marked correction. Append these rows to Table 6-B**, which says it lists
exactly the identifiers this revision defines but omitted six schemas defined in
§5, §9 and §24:

> | `cartulary.reporting_render_admission.v2` | schema | §5 |
> | `cartulary.reporting_render_preparation.v1` | schema | §5 |
> | `cartulary.reporting_snapshot_capture.v1` | schema | §9 |
> | `cartulary.reporting_snapshot_admission.v1` | schema | §9 |
> | `cartulary.reporting_snapshot_model.v7` | schema | §9 |
> | `cartulary.reporting_render_failure_record.v1` | schema | §24 |

**Remove these rows of Table 6-B:** `derive_deck_v2`,
`template_and_composition_reachable_records_v1` and
`diagram_layout_svg_serialize_v2`.

**Replacement for REQ-RPT-021a and Table 6-B1 (from `**REQ-RPT-021a**` through the last row of Table 6-B1):**

> **REQ-RPT-021a**
> Reporting MUST NOT accept report composition input. A render attempt binds no
> composition, deck document, composition preview, authored presentation text,
> operation, anchor or diagram layout, and Reporting imports no Report Composition
> identifier. Decks leave the release flow: Report Composition NLSpec 2.0.0 owns
> the deck document, its lifecycle and its PDF export, and an exported deck never
> becomes a release, an approval subject or a render-bundle member.
>
> Report Composition NLSpec 2.0.0 §11 uses Reporting's installed renderer (§20)
> and render sandbox (§24.3) for deck PDF export under its own document contract.
> Reporting continues to own that renderer, its runtime admission and the sandbox
> policy. Report Composition owns the deck document, how a deck is drawn, the SVG
> allow-list for deck diagrams, its export Job and its failures. The release tuple
> (§7.2), Table 24-E, the render bundle (§22) and the §23 failure and reason
> registries govern generated reports only.

### §7

**Remove these rows of Table 7-A:** `composition_id`, `composition_version` and
`composition_sha256`.

**Remove REQ-RPT-027f** (from `**REQ-RPT-027f**` through the line before
`**REQ-RPT-027a**`, both of its paragraphs).

**Replacement for the sentence of REQ-RPT-027g that begins "A graph-derived template or composition diagram":**

> A graph-derived template diagram MUST resolve its `source_graph_view_id` against `graph_projection_refs[]` to exactly one item.

**Replacement for the `record_selection_algorithm` row of Table 7-A2:**

> | `record_selection_algorithm` | string | Yes | No | None | Exact `template_binding_reachable_records_v1`. |

**Remove the second paragraph of REQ-RPT-027d**, which begins "The
`record_selection_algorithm` token MUST match the composition tuple state". A
profile naming any other token already fails under the first paragraph.

**Replacement for the `template_binding_reachable_records_v1` row of Table 7-A3:**

> | `template_binding_reachable_records_v1` | Parse every valid template `bindings[]`, section `bindings[]`, narrative-slot binding, timeline declaration, and diagram declaration into source-family and source-record predicates. Exact stable-ID predicates select only the named record. Wildcard predicates select every snapshot record of the addressed source family that has at least one addressed field or relationship, sorted by `(record_type, record_id)`. Relationship predicates also select their endpoint records. Evidence and artifact references reachable only as support material produce support refs but do not become record summaries unless a binding addresses their record family directly. Deleted records are selected only for validation counts and never for rendered bytes. |

**Remove the `template_and_composition_reachable_records_v1` row of Table 7-A3.**

**Replacement for the paragraph of REQ-RPT-027e that begins "Required derivation dependencies are explicit":**

> Required derivation dependencies are explicit: a Party expansion using
> `{expansion_label}` selects its participating Party's `display_name`; a
> Timeline diagram selects the fields of its exact declared event IDs. A selected
> relationship selects its structural source fields and endpoint Core records.
> Support-only references retain citation metadata without selecting record
> values. Each dependency undergoes the same disclosure, lifecycle and Core
> action checks as ordinary bindings. Dependency selection never restores a
> dropped display value; required unresolved uses fail at their owning validation
> stage.

**Replacement for the sentence of REQ-RPT-028a that begins "For this coordinated cutover, `cartulary.redaction.tokenized_review` version `5`":**

> For this coordinated cutover, `cartulary.redaction.tokenized_review` version `6` is an internal-scope profile that permits review of source-evidence subjects through tokenized display values.

**Replacement for the sentence of REQ-RPT-028a that begins "Core's coordinated projection identifies `internal_passthrough`":**

> Core's coordinated projection identifies `internal_passthrough` as
> `cartulary.redaction.internal@6`; no additional selector alias is admitted.

**Replacement for the two rows of Table 7-C:**

> | `mermaid` | Generate canonical `.mmd` source using `mermaid_source_serialize_v4` for every retained diagram, render SVG when required by §7.5, reject unsupported rendered PNG requests, validate security and bundle requirements. |
> | `slidev` | Generate canonical `slides.md` using `slidev_markdown_serialize_v2`, route diagrams through Mermaid, render PDF for external release, reject unsupported PPTX/PNG requests, validate click steps, security, toolchain, and bundle requirements. |

**Remove the row of Table 7-E** whose conflict is "Internal `source_only=true`
with any retained manual-layout diagram".

**Replacement for REQ-RPT-032a:**

> **REQ-RPT-032a**
> When `source_only=true` (valid only for `internal_draft` and `internal_review`), default materialization MUST force `pdf`, `svg`, `png`, `pptx`, and `rendered_diagrams` to `false`, and the render bundle MUST contain only source-role files plus the mandatory manifest and validation-role files required by §22. A request that sets `source_only=true` together with any of those members explicitly `true` MUST fail before render output bytes with `error.code='invalid_release_request'` and `reason_code='source_only_conflict'`. `source_only` retains its default `false` when omitted.

### §8

**Replacement for REQ-RPT-036a:**

> **REQ-RPT-036a**
> `safe_string` members MUST be single-line unless this NLSpec explicitly allows multiline text for that member. Documentary `fields[].value` strings inside blocks whose `block_kind='paragraph'`, and their frozen record and Timeline field copies, MUST retain HT (U+0009), LF (U+000A), and CR (U+000D) exactly. Immutable source capture MUST preserve those code points, including CRLF pairs, without whitespace normalization. All other C0/C1 controls remain invalid. This documentary allowance MUST NOT broaden identifier, label, or path admission. A LF in any other `safe_string` member MUST fail with `failure_code='export_model_invalid'` and `reason_code='invalid_multiline_value'`. Generated source escaping owns safe presentation; it MUST NOT rewrite retained source values.

### §9

**Replacement for the first sentence of REQ-RPT-038, which begins "`cartulary.reporting_export_model.v7` is the only canonical case-content render input":**

> `cartulary.reporting_export_model.v8` is the only canonical case-content render input for this subsystem.

**Replacement for the title of Table 9-A:**

> **Table 9-A. `cartulary.reporting_export_model.v8` top-level schema**

**Replacements for four rows of Table 9-A** (`schema_id`, `release_id`,
`sections[]` and `diagrams[]`):

> | `schema_id` | string | Yes | No | None | Exact `cartulary.reporting_export_model.v8`. |
> | `release_id` | `identifier` | Yes | No | None | Exact admitted release identity. |
> | `sections[]` | array of `cartulary.reporting_section.v3` | Yes | No | `[]` invalid for external release | Ordered by `ordering_key`, then `section_id`; empty external-release sections fail with `reason_code='empty_export_model_sections'`. |
> | `diagrams[]` | array of `cartulary.reporting_diagram.v3` | Yes | No | `[]` | Ordered by `diagram_id`. |

**Remove these rows of Table 9-A:** `preview_attempt_id` and `presentation_texts[]`.

**Replacement for the first paragraph of REQ-RPT-039a, which begins "The release/preview identity union changes adopted artifact schemas.":**

> Generated artifacts carry the release identity only (REQ-RPT-039b). The current
> slide-deck schema is v3; token and reveal artifacts are v4, keeping the
> subject/use ownership correction in §13, and the redaction manifest is v6 with
> the closed field and structural-removal evidence defined there. Retired variants
> are not admitted for new releases. Immutable capture uses
> `cartulary.reporting_snapshot_capture.v1`, snapshot materialization uses
> `cartulary.reporting_snapshot_model.v7`, and the admitted render projection uses
> `cartulary.reporting_export_model.v8`. Their identity preimages retain the exact
> schema identifiers in §10; artifact revisions do not implicitly rename them.

**Replacement for the sentence of REQ-RPT-039a that begins "Render preparation derives `cartulary.reporting_snapshot_model.v6`":**

> Render preparation derives `cartulary.reporting_snapshot_model.v7` from the retained capture and then binds the release identity.

**Replacement for the sentence of REQ-RPT-039a that begins "These private source facts are frozen at the consistent snapshot capture":**

> These private source facts are frozen at the consistent snapshot capture and retained in release Job input with their schema-domain digest; replay additionally compares them to the independently retained snapshot.

**Replacement for the paragraph of REQ-RPT-039a that begins "An authoritative composition preview uses":**

> Generated artifacts carry the required, non-null `release_id` of the admitted
> release; Reporting admits no preview identity. The render model, redacted model,
> redaction/token/reveal manifests, deck and bundle retain the exact snapshot ID
> and release identity. Their generated timestamps follow §10, including the
> required `created_at` on retained toolchain and validation objects and
> `bundle_created_at` on the bundle.

**Replacement for the sentence of REQ-RPT-039a that begins "Candidate validation, replay and recovery MUST recompute canonical":**

> Candidate validation, replay and recovery MUST recompute canonical
> presentation models and generated source from the independently retained recipe and capture,
> profile, template and output options, and compare the exact bytes
> and required member identities. A release recorded before the REQ-RPT-039b
> step is checked only under REQ-RPT-039b.

**Insert after the last paragraph of REQ-RPT-039a** (the paragraph that ends
"This is distinct from portable historical artifact integrity, which retains its
own provenance and admission requirements.") and before `**REQ-RPT-040**`:

> **REQ-RPT-039b**
> Version 2.0.0 removes the members that served report compositions and
> composition previews from generated reports in one versioned step. Table 9-L
> names every identifier and version the step changes. Every other Reporting
> identifier keeps its version, including the snapshot create Job
> `snapshot_reporting.snapshot_create_v4`,
> `cartulary.reporting_snapshot_admission.v1`,
> `cartulary.reporting_snapshot_capture.v1`,
> `cartulary.reporting_render_preparation.v1`,
> `materialize_retained_reporting_render_v1`,
> `cartulary.reporting_derivation_profile.v2`, `cartulary.reporting_block.v3`,
> `cartulary.reporting_field.v1`, `cartulary.reporting_render_failure_record.v1`,
> `cartulary.reporting_toolchain_snapshot.v2`, the generated-identifier preimages
> of Table 10-B, and every serializer, derivation and render algorithm.
>
> **Table 9-L. Identifiers changed by the 2.0.0 generated-report step**
>
> | Identifier | Before | After | Change |
> | --- | --- | --- | --- |
> | Core authored redaction profile schema | `cartulary.redaction_profile.v3` | `cartulary.redaction_profile.v4` | Drops `allow_authored_presentation_text`. Core 01 owns this schema. |
> | Built-in profiles `cartulary.redaction.internal`, `cartulary.redaction.tokenized_review`, `cartulary.redaction.external` | version `5` | version `6` | Profile bytes use schema v4; `internal_passthrough` is `cartulary.redaction.internal@6`. |
> | Redaction profile view | `cartulary.reporting_redaction_profile_view.v2` | `cartulary.reporting_redaction_profile_view.v3` | Drops `allow_authored_presentation_text`. |
> | Section | `cartulary.reporting_section.v2` | `cartulary.reporting_section.v3` | `content_class_summary` drops `presentation_text`. |
> | Snapshot model | `cartulary.reporting_snapshot_model.v6` | `cartulary.reporting_snapshot_model.v7` | Carries section v3. |
> | Diagram | `cartulary.reporting_diagram.v2` | `cartulary.reporting_diagram.v3` | Drops `layout_mode` and `composition_layout`. |
> | Export model | `cartulary.reporting_export_model.v7` | `cartulary.reporting_export_model.v8` | Drops `preview_attempt_id` and `presentation_texts[]`; `release_id` is not nullable; carries section v3 and diagram v3. |
> | Slide deck | `cartulary.reporting_slide_deck.v2` | `cartulary.reporting_slide_deck.v3` | Drops `preview_attempt_id` and the slide member `speaker_notes`, which only `set_speaker_notes` filled; speaker-note blocks stay. |
> | Token manifest | `cartulary.reporting_token_manifest.v3` | `cartulary.reporting_token_manifest.v4` | Drops `preview_attempt_id`; `release_id` is not nullable. |
> | Reveal map | `cartulary.reporting_token_reveal_map.v3` | `cartulary.reporting_token_reveal_map.v4` | Drops `preview_attempt_id`; `release_id` is not nullable. |
> | Redaction manifest | `cartulary.redaction_manifest.v5` | `cartulary.redaction_manifest.v6` | Drops `preview_attempt_id`; `release_id` is not nullable. |
> | Bundle manifest | `cartulary.render_bundle_manifest.v3`, `manifest_version` `3` | `cartulary.render_bundle_manifest.v4`, `manifest_version` `4` | Drops `preview_attempt_id`; `release_id` is not nullable. |
> | Render admission recipe | `cartulary.reporting_render_admission.v1` | `cartulary.reporting_render_admission.v2` | Drops the composition bytes and tuple, the preview identity and a preview's expected materialized profile digest; retains profile v4 bytes. |
> | Release Job kind | `snapshot_reporting.release_create_v4` | `snapshot_reporting.release_create_v5` | Retains recipe v2. Job type `snapshot_reporting.release_create` and progress unit `snapshot_reporting.release_create.render_attempt.v1` are unchanged. |
>
> Only release v5 Jobs admit, prepare and render a release. A release v4 Job is
> never translated into a v5 Job, re-admitted or run, and Reporting provides no
> inferred provenance or in-place conversion for it. The pre-production cutover
> rejects, before mutation, a deployment that holds a release v4 Job that is still
> queued or running, including cancel-requested. Finished v4 Jobs are retained
> history.
>
> A release recorded before this step, including a `render_failed` release and
> its failure record, keeps the bytes it recorded: its admission recipe,
> preparation seal, bundle and manifests, profile view, redaction and token
> artifacts, reveal map and approvals are not rewritten. Readiness, recovery,
> download and portable export check such a release only by comparing its
> stored bytes with the digests it recorded: `output_sha256`, each file's
> SHA-256, and the manifest, recipe, seal, reveal-map and failure-record digests
> as stored. They recompute nothing and parse no superseded identifier of
> Table 9-L, and Reporting keeps no reader for any of them. Such a release keeps
> opening and downloading unchanged. Its recorded identifiers never admit,
> prepare or render a new release.
>
> Portable import MUST refuse, before any change, a bundle that carries a release
> recorded before this step. An imported bundle supplies its own digests, so
> digest comparison alone cannot show that its manifest names the imported
> release and snapshot; only the current representations are imported.

**Replacement for REQ-RPT-040's sentence "`cartulary.reporting_section.v2` MUST use Table 9-B.":**

> `cartulary.reporting_section.v3` MUST use Table 9-B.

**Replacement for the `schema_id` row of Table 9-B:**

> | `schema_id` | string | Yes | No | None | Exact `cartulary.reporting_section.v3`. |

**Replacement for the `content_class` row of Table 9-C:**

> | `content_class` | string | Yes | No | None | `source_evidence`, `derived_analytic`, `curated_narrative`, `working_material`, `support_reference`, `validation`, or `template_boilerplate`; admission by origin follows REQ-RPT-041a. |

**Replacement for REQ-RPT-041a (from `**REQ-RPT-041a — Classification and origin**` through the line before the next requirement):**

> **REQ-RPT-041a — Classification and origin**
> Source materialization MUST preserve the four Core 01 REQ-01-377 classifications
> verbatim: `source_evidence`, `derived_analytic`, `curated_narrative`, and
> `working_material`. Snapshot case-data blocks admit only those four tokens.
> Release scope, template choice, rendering, or summary generation MUST NOT
> reclassify them. The former `case_fact` and `derived_summary` tokens are retired,
> not aliases. Source owners cannot contribute the three generated categories.
>
> Reporting-generated `support_reference`, `validation`, and
> `template_boilerplate` remain distinct closed categories. Their eligibility is
> defined by the respective derivation and security owners: support references
> use REQ-RPT-046, diagnostics use §23, and static template text uses §21.
> Copying or transforming case content into a generated block MUST first satisfy
> the source classification, support, partition and redaction rules; changing its
> category cannot authorize a value. Profile content-class selectors admit exactly
> the seven Table 9-C tokens; missing, padded, retired and unknown tokens are
> invalid before rendering.

**Replacement for the sentence of REQ-RPT-042a that begins "A retained canonical export model MUST NOT contain a field whose":**

> A retained canonical export model MUST NOT contain a field whose `redacted_value_state` is `dropped` or `blocked`; those outcomes appear only in `cartulary.redaction_manifest.v6`.

**Replacement for the paragraph of REQ-RPT-043a that begins "Eligibility MUST precede Core rule selection.":**

> Eligibility MUST precede Core rule selection. Exact path rules bind against
> the full admitted candidate inventory; a valid rule bound to a lifecycle-excluded
> candidate remains inactive, including an admitted nullable-field rule. Unknown
> or unsupported bindings still fail. Excluded candidates cannot be
> restored by a profile rule and MUST NOT be represented as fabricated Core drop
> decisions or redaction structural removals. Reference-bearing fields inherit
> the lifecycle restriction of their explicit support target; link endpoints,
> mention source/resolved records, and tag record bindings inherit the strongest
> restriction of those Core dependencies. Restrictions propagate transitively
> through frozen reference chains and cycles using the same dependency graph as
> disclosure labels, without converting lifecycle states to disclosure tokens.
> Auxiliary IDs MUST NOT be conflated
> with Core IDs. An external superseded candidate requires both profile permission
> and a matching opted-in template declaration. Selection in one declaration
> MUST NOT grant it to another declaration. Exact bindings to a deleted record
> or Timeline identity MUST fail with `deleted_record_not_releasable`. No
> lifecycle decision may query current mutable state during replay. A template
> diagram inherits its owning section's opt-in. Derived diagram selection and the
> final source-bound slide content MUST enforce these restrictions before any
> renderer receives bytes.

**Remove the `presentation_text` row of Table 9-J.**

**Replacement for the sentence of REQ-RPT-046rp that begins "Snapshot export models, release inputs, composition previews":**

> Snapshot export models, release inputs, render outputs and rerenders MUST preserve this binding.

**Replacement for the sentence of REQ-RPT-046rv that begins "This check does not substitute":**

> This check does not
> substitute for release-bundle, pending-job or restored object
> inventory validation.

**Replacement for the first sentence of REQ-RPT-046rr, which begins "Before application readiness, Reporting MUST validate every native release":**

> Before application readiness, Reporting MUST validate every native release
> against its independently retained release Job admission and originating
> snapshot admission; a release recorded before the REQ-RPT-039b step is checked
> only under REQ-RPT-039b.

**Replacement for the sentence of REQ-RPT-046rr that begins "Immutable bindings include the derived release identity":**

> Immutable bindings include the derived release identity,
> incident, actor, transaction identity, snapshot/capture boundary, derivation,
> source-model digest, template, profile, output kind/options, graph selection,
> recipient partitions, scope and fixed render-admission time.

**Replacement for the sentence of REQ-RPT-046rr that begins "This boundary does not establish renderer/sandbox conformance":**

> This boundary does not establish renderer/sandbox conformance and does
> not replace pending-job recovery validation.

**Replacement for the sentence of REQ-RPT-046pa that begins "A release manifest must bind the catalog release and snapshot":**

> A release manifest must bind the catalog release and snapshot and preserve its
> generated admission time. A bundle that carries a release recorded before the
> REQ-RPT-039b step is refused at import under REQ-RPT-039b.

**Replacement for the sentence of REQ-RPT-046pa that begins "The template/composition reachability and redaction rules":**

> The template reachability and redaction rules select the report
> content; the resulting canonical export model remains subject to the unchanged
> `export_model.canonical_bytes` operative limit before rendering.

### §10

**Remove the last sentence of REQ-RPT-048**, which begins "Report Composition
imports this serialization profile".

**Replacement for the `support_ref_id` row of Table 10-B:**

> | `support_ref_id` | `sup_` | Canonical object `{schema_id:'cartulary.reporting_support_ref_id.v1', snapshot_id, support_kind, support_target_ref}` hashed under REQ-RPT-049. The identity belongs to the snapshot and is preserved across release bindings. |

**Remove the three rows of Table 10-B** whose ID cell begins `Preview`:
Preview `export_model_id`, Preview `deck_id` and Preview `token_id`.

### §11

**Remove the row of Table 11-A whose order is `3a`** (Validate composition input).

**Replacement for the sentence after Table 11-A that begins "Composition operations and chunking work on independent copies":**

> Chunking works on an independent copy and MUST NOT mutate the canonical model.

**Remove REQ-RPT-053a** (from `**REQ-RPT-053a**` through the line before
`**REQ-RPT-054**`, including its list).

**Remove the row of Table 11-B** whose condition is "Composition tuple digest,
template binding, schema, or vocabulary invalid".

### §13

**Replacement for the title of Table 13-A:**

> **Table 13-A. `cartulary.reporting_redaction_profile_view.v3`**

**Replacement for the `schema_id` row of Table 13-A:**

> | `schema_id` | string | Yes | No | None | Exact `cartulary.reporting_redaction_profile_view.v3`. |

**Remove the `allow_authored_presentation_text` row of Table 13-A.**

**Replacement for the first sentence of REQ-RPT-062a, which begins "The redaction manifest byte form MUST be":**

> The redaction manifest byte form MUST be `cartulary.redaction_manifest.v6` from §13.5, serialized under `reporting_canonical_json_v1` and hashed under REQ-RPT-049.

**Replacement for REQ-RPT-062e (narrowed to generated reports):**

> **REQ-RPT-062e**
> Redaction profiles govern only the generated reports that Reporting renders.
> Reporting MUST NOT admit authored presentation text, raw Markdown, raw Mermaid,
> raw HTML, post-redaction edits, arbitrary diagram nodes or edges, or workbook
> mutations into a release, and no redaction-profile member can admit them. This
> requirement and the redaction profile do not apply to a deck: Report
> Composition NLSpec 2.0.0 decks are not releases (REQ-RPT-021a), and nothing in
> this NLSpec limits what an analyst writes in one.

**Replacement for the sentence after Table 13-A1, "The coordinated cutover admits built-in profile revision `3`.":**

> The current built-in profile version is `6` (REQ-RPT-039b).

**Replacement for the first sentence of REQ-RPT-067, which begins "`cartulary.reporting_token_manifest.v3` MUST contain exactly":**

> `cartulary.reporting_token_manifest.v4` MUST contain exactly the top-level fields in Table 13-D.

**Replacement for the `schema_id` and `release_id` rows of Table 13-D:**

> | `schema_id` | string | Yes | No | None | Exact `cartulary.reporting_token_manifest.v4`. |
> | `release_id` | `identifier` | Yes | No | None | Exact admitted release identity. |

**Remove the `preview_attempt_id` row of Table 13-D.**

**Replacement for REQ-RPT-068's sentence, which begins "`cartulary.reporting_token_reveal_map.v3` MUST use Table 13-E":**

> `cartulary.reporting_token_reveal_map.v4` MUST use Table 13-E and MUST be retained only as a Core-authorized internal sensitive release artifact.

**Replacement for the `schema_id` and `release_id` rows of Table 13-E:**

> | `schema_id` | string | Yes | No | None | Exact `cartulary.reporting_token_reveal_map.v4`. |
> | `release_id` | `identifier` | Yes | No | None | Exact admitted release identity. |

**Remove the `preview_attempt_id` row of Table 13-E.**

**Replacement for the first sentence of REQ-RPT-069, "Reveal maps MUST remain private Reporting adjuncts, separately persisted from all shareable release and preview bundle members.":**

> Reveal maps MUST remain private Reporting adjuncts, separately persisted from all shareable release bundle members.

**Replacement for the second paragraph of REQ-RPT-069, which begins "The sensitive adjunct and its parent output MUST commit atomically.":**

> The sensitive adjunct and its parent output MUST commit atomically. A private map MUST bind the exact release identity, snapshot, admission time, token-manifest digest, canonical subject-display digests and the complete token inventory. Missing, mismatched, truncated, duplicate or altered adjuncts MUST prevent successful output persistence. Core 04 authorization and retention apply independently of ordinary bundle access; this separation introduces no public reveal-map read route.

**Replacement for the sentence of REQ-RPT-069 that begins "Native completion and recovery MUST additionally verify redaction":**

> Native completion and recovery MUST additionally verify redaction, token and
> private-map bytes against the exact retained admission model and profile; a
> release recorded before the REQ-RPT-039b step is checked only under
> REQ-RPT-039b.

**Replacement for the last paragraph of REQ-RPT-069, which begins "Full deployment recovery MUST preserve the canonical sensitive bytes":**

> Full deployment recovery MUST preserve the canonical sensitive bytes and their schema-domain digests in Reporting's authoritative state. Before readiness, Reporting MUST validate each retained map against its own parent and token manifest in a consistent read-only transaction, using bounded per-record traversal without portable-catalog limits; a map recorded before the REQ-RPT-039b step is checked only against its recorded digest under REQ-RPT-039b. Missing or altered required maps block readiness and MUST NOT be reconstructed. This adjunct check does not substitute for complete release, renderer, or authorization qualification. Bundle v2 already excludes the sensitive role; enforcing this boundary corrects implementation without changing that schema identity.

**Replacement for the first sentence of REQ-RPT-069a, which begins "`cartulary.redaction_manifest.v5` MUST use Table 13-F.":**

> `cartulary.redaction_manifest.v6` MUST use Table 13-F.

**Replacement for the `schema_id` and `release_id` rows of Table 13-F:**

> | `schema_id` | string | Yes | No | None | Exact `cartulary.redaction_manifest.v6`. |
> | `release_id` | `identifier` | Yes | No | None | Exact admitted release identity. |

**Remove the `preview_attempt_id` row of Table 13-F.**

### §14

**Replacement for the sentence of REQ-RPT-075 that begins "Notes attached to the
unchunked slide by `set_speaker_notes`":**

> Speaker-note blocks stay with the chunk containing those blocks.

### §15

**Replacement for the sentence of REQ-RPT-076 that begins "Its adapter validates incident ownership":**

> Its adapter validates incident ownership, active
> declaration visibility, selected exact result, alternate immutable source
> boundary, and all digests using the same database transaction and visibility
> snapshot that admits the release.

**Replacement for the sentence of REQ-RPT-079 that begins "`template_static` is future-only in Reporting v1":**

> `template_static` is future-only in Reporting v1 and MUST fail template validation with `reason_code='template_static_future_only'` before render output bytes.

**Replacement for the paragraph of REQ-RPT-079b that begins "Network Flow graph-source v3 supplies no Core subject mapping.":**

> Network Flow graph-source v3 supplies no Core subject mapping. Reporting MUST
> NOT infer one from IP text, a Graph label, or a source object reference. A
> token-backed rule therefore fails the ordinary unique-subject binding check.
> A future source contract introducing subject mappings must also implement the
> token-priority rules; it cannot inherit this v3 absence of mappings.

**Replacement for the sentence of REQ-RPT-079d that begins "With no retained template or composition diagram declaration":**

> With no retained template diagram declaration, Mermaid output fails with
> `mermaid_invalid` / `no_diagrams_selected` before renderer execution.

**Remove the last sentence of the Timeline adjacency paragraph of REQ-RPT-079d**,
"A composition declaration alone cannot authorize the external template-owned
summarization exception."

**Remove REQ-RPT-079e** (from `**REQ-RPT-079e**` through the line before
`## 15.3 Diagram object`, all four paragraphs).

**Replacement for REQ-RPT-080's first sentence, "`cartulary.reporting_diagram.v2` MUST include Table 15-D fields.":**

> `cartulary.reporting_diagram.v3` MUST include Table 15-D fields.

**Replacement for the `schema_id` row of Table 15-D:**

> | `schema_id` | string | Yes | No | None | Exact `cartulary.reporting_diagram.v3`. |

**Remove the `layout_mode` and `composition_layout` rows of Table 15-D.**

**Replacement for REQ-RPT-080b, and remove Table 15-E** (from `**REQ-RPT-080b**`
through the last row of Table 15-E):

> **REQ-RPT-080b**
> Every retained diagram MUST render through `mermaid_source_serialize_v4` and
> Mermaid rendering. Its source artifact is `diagrams/{diagram_id}.mmd`, and it is
> valid for output kinds `mermaid` and `slidev`.

### §16

**Replacement for REQ-RPT-081 (narrowed to generated reports):**

> **REQ-RPT-081**
> Mermaid source that Reporting generates for a generated report MUST be a
> `flowchart` or `sequenceDiagram` source; Reporting MUST reject every other
> Mermaid diagram type. This requirement, REQ-RPT-084 and REQ-RPT-085 govern only
> source produced by `mermaid_source_serialize_v4`. They do not govern a deck
> diagram: Report Composition NLSpec 2.0.0 §9 owns the Mermaid text, diagram types
> and constructs a deck may use.

**Replacement for the first sentence of REQ-RPT-084, "Flowchart source MUST use this grammar exactly after variable substitution:" (narrowed to generated reports):**

> Flowchart source that Reporting generates for a generated report MUST use this grammar exactly after variable substitution:

**Replacement for REQ-RPT-085 (narrowed to generated reports; from `**REQ-RPT-085**` through the line before `**REQ-RPT-086**`):**

> **REQ-RPT-085**
> Sequence source that Reporting generates for a generated report MUST use this grammar exactly after variable substitution:
>
> ```text
> sequenceDiagram
>   participant {participant_id} as {escaped_label}
>   {from_participant_id}->>{to_participant_id}: {escaped_message}
> ```
>
> Sequence diagrams admit only `forward` and `reverse`; reverse swaps the
> message endpoints. Undirected or bidirectional selections MUST fail with
> `failure_code=mermaid_invalid` and `reason_code=diagram_direction_unsupported`.
> Timeline sequence edges explicitly use `forward`. Only `participant`
> declarations and `->>` messages are valid in generated sequence source. Mermaid notes, loops, boxes, links, actor menus, autonumber, styling, activation, comments, and other arrows are future-only for generated reports.
>
> Direction MUST survive selection, redaction, freezing and the serializer.
> Frozen input v2 and diagram v3 retain explicit topology. Removing a label
> component never changes topology and MUST NOT recover values from Graph
> properties or selectors. Admitted frozen inputs continue to render
> independently of later source removal, restart or derived reconstruction under
> REQ-RPT-099g.

**Replacement for REQ-RPT-086a (from `**REQ-RPT-086a**` through the line before `**REQ-RPT-086b**`):**

> **REQ-RPT-086a**
> `render_mermaid_bundle_v1` MUST emit one source file for every retained diagram after disclosure filtering, redaction, and diagram selection. Retained diagrams sort bytewise ascending by `diagram_id`; each retained diagram emits exactly one `diagrams/{diagram_id}.mmd` file whose bytes are produced by `mermaid_source_serialize_v4`. A conforming implementation MUST NOT concatenate multiple diagrams into one `.mmd` file, drop a retained diagram because another diagram rendered successfully, or synthesize a placeholder diagram for an empty selection.
>
> For `release_scope='external_release'` and `output_kind='mermaid'`, every retained diagram MUST also emit exactly one `diagrams/{diagram_id}.svg` rendered under the §16 security profile. For internal scopes with `source_only=true`, rendered SVG and PNG diagram artifacts are omitted and only the `.mmd` files plus required validation and manifest artifacts are emitted. Mermaid PNG output is future-only; the current profile rejects its request before rendering. If no diagrams remain after filtering and selection for `output_kind='mermaid'`, render MUST fail before publishable bundle bytes with `failure_code='mermaid_invalid'` and `reason_code='no_diagrams_selected'`.

**Replacement for REQ-RPT-086b and REQ-RPT-086c (from `**REQ-RPT-086b**` through the line before `# 17. Slide-deck model`) with this paragraph, which continues REQ-RPT-086a.**
**Separately marked fix (existing defect, not from S-12):** the stage version
below changes from "v4" to "v5" and the retired range from "v1/v2/v3" to "v1 to
v4", to match §22 and the code (`cartulary.reporting_render_stage_request.v5`
and `cartulary.reporting_render_stage_result.v5`; the renderer rejects v1 to v4).

> The private stage request/result v5 bind local assets independently of source
> text. Retired stage v1 to v4 requests and results have no reader fallback.
> Completion and recovery recompute source and model members from frozen inputs;
> matching hashes among substituted bundle files alone do not establish fidelity.

### §17

**Replacement for REQ-RPT-087's sentence "`cartulary.reporting_slide_deck.v2` MUST use Table 17-A.":**

> `cartulary.reporting_slide_deck.v3` MUST use Table 17-A.

**Replacement for the `schema_id` row of Table 17-A:**

> | `schema_id` | string | Yes | No | None | Exact `cartulary.reporting_slide_deck.v3`. |

**Remove the `speaker_notes` row of Table 17-B.** Speaker notes reach a slide
only as `speaker_note` blocks.

**Marked correction (existing gap, not from S-12). Insert in Table 17-A after the `release_id` row:**
REQ-RPT-039a already requires the deck to retain the admission identity, and
the code's deck model serializes `render_admitted_at`, but Table 17-A did not
list it. The row adds no bytes.

> | `render_admitted_at` | `timestamp` | Yes | No | None | Exact normalized admission time; never recomputed during rendering or recovery. |

**Insert after the last paragraph of REQ-RPT-087a**, which reads "Two conforming
implementations given the same post-redaction export model and template manifest
MUST produce byte-identical canonical deck models.":

> A `diagram_ref` block carries exactly one derived field named `diagram_id`,
> whose string value identifies the retained diagram. It has no children. Its
> content class is `derived_analytic`; its field and container reference unions
> come from that diagram, never from an inferred source path or a default public
> partition. Template-owned diagram references appear in their declaring section,
> in declaration-array order.

**Remove REQ-RPT-087d, REQ-RPT-087e, REQ-RPT-087f, REQ-RPT-087g and REQ-RPT-087h**
(from `**REQ-RPT-087d**` through the line before `**REQ-RPT-088**`), including the
unnumbered anchor table under REQ-RPT-087e and Table 17-D. The `diagram_ref`
paragraph inserted above keeps the part of REQ-RPT-087g that generated reports use.

### §18

**Replacement for the two sentences of REQ-RPT-091a that begin "Slide-level
speaker notes, when present":**

> Speaker-note block values form the single final note comment, which is subject
> to the per-slide limit and delimiter check.

**Replacement for the `Diagram refs` row of Table 18-A:**

> | Diagram refs | Emit exact opening ```` ```mermaid```` and canonical `.mmd` source bytes inside. |

**Replacement for the `diagram_ref` row of Table 18-D:**

> | `diagram_ref` | Serialize as a Mermaid fence per Table 18-A containing the referenced diagram's canonical `.mmd` bytes verbatim. |

### §20 and §21

**Replacement for the first sentence of REQ-RPT-099g, "Admission of a release or preview that names completed Graph Projection results":**

> Admission of a release that names completed Graph Projection results
> MUST retain the exact source-owner contributions inside the same admission
> transaction: the complete projection binding, ordered vertices and edges,
> canonical result object, and typed label candidates.

**Replacement for the sentence of REQ-RPT-099g that begins "Admission of a release or composition preview naming Graph results":**

> Admission of a release naming Graph results MUST require
> the source profile's successful current claim and the source's current derived
> Graph readiness.

**Replacement for the sentence of REQ-RPT-099g that begins "An admitted release or preview therefore":**

> An admitted release therefore does not depend on subsequent source
> profile availability, derived reconstruction, declaration retirement or result
> cleanup.

**Remove the last sentence of the expansion-title paragraph of REQ-RPT-103a**,
"Section anchors bind the declaration and exact dimension key." Section anchors
are composition `section_anchor` targets; generated reports bind no anchor. In
the code, the declaration and expansion key they bind (`deckSectionOrigin`) are
read only by `composition_deck.go`.

**Replacement for REQ-RPT-103c:**

> **REQ-RPT-103c**
> Template manifest v3 rejects the retired aggregate allowlist member under
> REQ-RPT-060b. Its `manifest_version` is exactly `3`. The required built-in
> candidate is `cartulary.report.default@4`; earlier built-in versions are retired
> without aliases. Redaction profile schema v4 and normalized view v3 omit the
> retired bucketing setting and the retired `allow_authored_presentation_text`
> member. The current built-in redaction profile version is `6`; prior built-in
> revisions cannot satisfy current admission. Revision `5` remains only in the
> recorded bytes of releases recorded before the REQ-RPT-039b step, which are
> checked only against their recorded digests.

**Replacement for the sentence of REQ-RPT-103d that begins "No release or preview request supplies":**

> No release request supplies file paths, bytes, URLs, executable code
> or a resolver capability.

**Replacement for the sentence of REQ-RPT-103d that begins "Release and preview admission retain":**

> Release admission retains the complete manifest and exact file bytes
> in the frozen job input.

### §22

**Replacement for REQ-RPT-107's first sentence, "`cartulary.render_bundle_manifest.v3` MUST include exactly the fields in Table 22-A.":**

> `cartulary.render_bundle_manifest.v4` MUST include exactly the fields in Table 22-A.

**Replacements for four rows of Table 22-A** (`schema_id`, `manifest_version`,
`release_id`, `admitted_export_model_sha256`, in their current places):

> | `schema_id` | string | Yes | No | None | Exact `cartulary.render_bundle_manifest.v4`. |
> | `manifest_version` | string | Yes | No | None | Exact `4`. |
> | `release_id` | `identifier` | Yes | No | None | Exact admitted release identity. |
> | `admitted_export_model_sha256` | `sha256_hex` | Yes | No | None | Schema-domain digest of the frozen admitted model before redaction and final assembly; equals the release admission's `export_model_sha256`. |

**Remove the `preview_attempt_id` row of Table 22-A.**

**Replacement for the `source_mermaid` row of Table 22-B:**

> | `source_mermaid` | `diagrams/{diagram_id}.mmd` | `text/vnd.cartulary.mermaid; charset=utf-8` | Every retained diagram under REQ-RPT-086a, including diagrams embedded in Slidev decks | `true` |

**Replacement for the `rendered_svg` row of Table 22-B whose path is `diagrams/{diagram_id}.svg`:**

> | `rendered_svg` | `diagrams/{diagram_id}.svg` | `image/svg+xml` | External `mermaid` for every retained diagram, or requested diagram render | `true` |

**Replacement for the paragraph after REQ-RPT-108a that begins "The private stage v5 transports exact file octets":**

> The private stage v5 transports exact file octets as canonical padded base64,
> alongside path, media type and raw-byte SHA-256. Its asset digest uses the domain
> `cartulary.reporting_render_assets.v2` plus NUL, followed in bytewise path order
> by decimal-byte-length/colon framed path, media type and raw file octets. It has
> no executable, source-directory or network-selector fields. Stage admission
> allows at most 500 declared local assets and theme members (50 MiB each, 250 MiB
> total); operative template limits remain additional. Source text is bounded at
> 64 MiB and the entire private JSON request at 768 MiB. Unknown fields,
> noncanonical base64, duplicate/escaping paths, hash disagreement and other media
> reject before copying. The runtime writes only into the fresh attempt's private
> `public/assets` and `public/theme` trees with exclusive file creation. The
> bounded theme profile and complete font inventory and the closed
> structural-redaction model define renderer version 21; earlier renderer evidence
> cannot qualify these added paths.

### §23

**Replacement for REQ-RPT-111:**

> **REQ-RPT-111**
> Validation stage tokens MUST use this exact ordered vocabulary:
>
> ```text
> route_admission
> export_model_materialization
> redaction
> token_manifest
> diagram_model
> mermaid_source
> mermaid_render
> deck_model
> slidev_source
> slidev_export
> bundle_manifest
> determinism
> security_sandbox
> release_state
> ```

**Replacements for rows 3 and 5 of Table 23-B2:**

> | 3 | Source kind | `export_model_path`, then `bundle_path`, then `safe_detail_only`, then `unattributed`. |
> | 5 | Source array name | `graph_projection_refs`, `assets`, `sections`, `blocks`, `fields`, then exact code point order for future named arrays. |

**Remove these rows of Table 23-C:** `composition_id`, `composition_version`,
`composition_op_id` and `composition_anchor_kind`.

**Remove the `composition_invalid` row of Table 23-E.**

**Remove these 20 rows of Table 23-F:** `composition_tuple_incomplete`,
`composition_not_found`, `composition_version_not_found`,
`composition_digest_mismatch`, `composition_template_mismatch`,
`composition_anchor_unresolved`, `composition_anchor_ambiguous`,
`composition_drop_invalid_for_external_release`,
`composition_duplicate_diagram_insert`, `composition_replacement_target_missing`,
`authored_text_not_permitted`, `authored_subject_ref_unresolved`,
`authored_title_limit_exceeded`, `authored_text_limit_exceeded`,
`diagram_label_override_invalid`, `diagram_layout_invalid`,
`diagram_layout_missing_node_position`, `diagram_layout_duplicate_target`,
`diagram_layout_unknown_target` and `manual_layout_not_supported_for_output_kind`.

**Replacements for two rows of Table 23-F.** `template_static_future_only` keeps
its pre-admission pairing only. Template validation runs when a template pack is
registered and at release-request admission, before enqueue. A template admitted
to a recipe has already passed it, so this reason cannot arise after admission.

> | `diagram_selection_missing_ref` | `graph_projection_unavailable` |
> | `template_static_future_only` | null before admission |

**Separately marked fix (existing defect, not from S-12). Insert in Table 23-F after the `diagram_hard_limit_exceeded` row:**
REQ-RPT-085 emits this reason, and the code pairs it with `mermaid_invalid`, but
the registry did not list it.

> | `diagram_direction_unsupported` | `mermaid_invalid` |

### §24

**Replacement for the first paragraph of REQ-RPT-130:**

> On every snapshot or release attempt, Reporting MUST derive
> the initiating actor, incident and job kind from the fenced, independently bound
> Jobs admission before processing private input. The user MUST exist and be
> active, and the incident MUST exist with current membership granting the
> initiating operation. Snapshot and release creation require `editor`, `reviewer`
> or `admin`. Deployment administration alone grants no incident access. Active
> and closed incidents remain permitted under the existing initiating route rules.

**Replacement for the sentence of REQ-RPT-130 that begins "Release and preview denial MUST use":**

> Release denial MUST use
> `release_render_failed` with `reason_code='initiating_actor_unavailable'`; its
> validation summary MUST use stage `release_state`, failure code
> `authorization_denied`, and that reason code.

**Replacement for the first bullet of REQ-RPT-131, which begins "Release and Composition preview failures and cancellations":**

> - Release failures and cancellations retain exactly one
>   immutable `cartulary.reporting_render_failure_record.v1` per Job. Reporting
>   owns that record independently of private recipe/preparation presence and
>   validity. Successful attempts have no failure record.

**Replacement for the sentence in the second bullet of REQ-RPT-131 that begins "`job_kind` is exactly":**

> `job_kind` is exactly `snapshot_reporting.release_create_v5`; a record retained
> from a release v4 Job keeps `snapshot_reporting.release_create_v4` under
> REQ-RPT-039b.

**Remove the last sentence of the seventh bullet of REQ-RPT-131**, "A preview never
allocates a release identity."

**Replacement for REQ-RPT-117c's first paragraph (from "Failed and canceled admitted render attempts" through "The pre-production cutover rejects incompatible retained history before mutation."):**

> Failed and canceled admitted render attempts
> MUST retain their canonical Table 23-B validation summary in the independent
> Jobs-admission-bound record defined by REQ-RPT-131. The summary and terminal Jobs
> outcome MUST commit atomically with
> the failed release state when validated retained preparation permits that row.
> An unprepared attempt MUST retain admission-bound diagnostics without creating a
> release row with fabricated source or model facts. Diagnostic
> retention MUST survive public Jobs response expiry and full recovery; it MUST
> NOT turn failed output into a release bundle or add diagnostics to the portable
> shareable-artifact catalog. Recovery MUST reject missing,
> altered or admission-mismatched diagnostics, including after Jobs response expiry;
> a failure record of a release recorded before the REQ-RPT-039b step is checked
> only under REQ-RPT-039b. An exact terminal replay MUST preserve the original bytes; it MUST NOT reconstruct
> missing diagnostics from a reason code or rerun a participant. The pre-production
> cutover rejects incompatible retained history before mutation.

**Replacement for REQ-RPT-120:**

> **REQ-RPT-120**
> `render_mermaid_bundle_v1` MUST execute these steps in order: validate release tuple and output options; materialize export model; apply redaction and token manifests; resolve template-owned diagrams; serialize `.mmd` bytes for retained diagrams under §16; render the admitted SVG output according to §7.5 and §22; validate rendered SVG security when SVG is emitted; validate sandbox evidence; build bundle manifest; run determinism validation for external release under REQ-RPT-122a; persist bundle only after validation passes.

**Replacement for REQ-RPT-121:**

> **REQ-RPT-121**
> `render_slidev_bundle_v1` MUST execute these steps in order: validate release tuple and output options; materialize export model; apply redaction and token manifests; resolve template-owned diagrams; for each retained diagram in `diagram_id` order, produce Mermaid source and rendered SVG through `mermaid_source_serialize_v4`; generate the deck model using `derive_deck_v1`; embed diagram outputs into the deck model using local bundle paths only; serialize `slides.md` under §18; render the admitted PDF output according to §7.5 and §22; validate rendered SVG security for emitted diagram SVG files; validate click page count; validate sandbox evidence; build bundle manifest; run determinism validation for external release under REQ-RPT-122a; persist bundle only after validation passes.

### §25 to §30

**Remove these rows of Table 25-A:** `composition.authored_title_chars` and
`composition.authored_text_chars`.

**Replacements for five rows of Table 26-A:**

> | `RPT-FIX-002` | Minimal external Slidev release with one diagram. | Passes and emits `slides.md`, PDF, `.mmd`, SVG, validation, manifests, and deterministic `output_sha256`. |
> | `RPT-FIX-011` | Mermaid golden source. | `.mmd` bytes match exactly. |
> | `RPT-FIX-030` | Internal `source_only=true` deck, including an explicit rendered-output true case. | Explicit `pdf=true` fails with `source_only_conflict`; valid defaults suppress all rendered-output roles and emit a source-only bundle. |
> | `RPT-FIX-042` | Redaction manifest with `allow`, tokenized, and partition-filter-dropped entries. | `cartulary.redaction_manifest.v6` bytes match the golden and contain no literal source or replacement values. |
> | `RPT-FIX-071` | Template diagram declaration using `diagram_source_kind='template_static'`. | Fails before render output bytes with `template_static_future_only`. |

**Replacement for the `RPT-FIX-074` row of Table 26-A:**

> | `RPT-FIX-074` | Mermaid output with three retained diagrams and with zero retained diagrams after filtering. | Multi-diagram output emits one `.mmd` and required render per retained diagram in `diagram_id` order; zero diagrams fail with `no_diagrams_selected`. |

**Remove these 14 rows of Table 26-A:** `RPT-FIX-059`, `RPT-FIX-060`,
`RPT-FIX-061`, `RPT-FIX-062`, `RPT-FIX-063`, `RPT-FIX-064`, `RPT-FIX-065`,
`RPT-FIX-066`, `RPT-FIX-072`, `RPT-FIX-075`, `RPT-FIX-077`, `RPT-FIX-078`,
`RPT-FIX-079` and `RPT-FIX-080`. Generated Slidev goldens stay covered by
`RPT-FIX-012` and `RPT-FIX-040`.

**Remove these 8 rows of Table 27-A:** `RPT-AC-COMP-001` through
`RPT-AC-COMP-006`, `RPT-AC-DIAGRAM-LAYOUT-001` and `RPT-AC-PREVIEW-001`.

**Replacements for four rows of Table 27-A:**

> | `RPT-AC-OPT-003` | Internal `source_only=true` forces every rendered-output member to `false`; an explicit rendered-output `true` fails with `source_only_conflict`. |
> | `RPT-AC-REDACT-001` | `cartulary.redaction_manifest.v6` canonical bytes match the digest-bound artifact, include allow and removal entries, and exclude source and replacement values. |
> | `RPT-AC-DOCUMENTARY-001` | Source capture and paragraph field projections preserve Unicode, HT, CR, and CRLF exactly; generated Markdown encodes HT/CR as inert character references, while one-line fields retain stricter admission and other control characters fail. |
> | `RPT-AC-MMD-005` | Mermaid bundles emit one `.mmd` and required render per retained diagram in `diagram_id` order; zero retained diagrams fail with `no_diagrams_selected`. |

**Remove these 7 rows of Table 28-A:** `Standalone manual-diagram export`;
`Raw Markdown, Mermaid, HTML, or rendered-byte composition editing`;
`Post-redaction composition editing`;
`Composition-driven workbook, snapshot, or projection mutation`;
`Cross-template composition portability`; `Collaborative composition editing`;
and `Free-text sensitive-value scanning of authored presentation text`.

**Replacements for two rows of Table 29-A:**

> | Mermaid closure | `.mmd` bytes are deterministically serializable from diagram objects; mermaid bundles emit one source and required render per retained diagram, and zero retained diagrams fail closed. |
> | Redaction-manifest bytes | `cartulary.redaction_manifest.v6` is defined, digest-bound, safe, and acceptance-covered. |

**Remove these 8 rows of Table 29-A:** `Manual layout closure`,
`Composition tuple closure`, `Composition consumer-boundary closure`,
`Composition reachability closure`, `Composition anchor closure`,
`Authored-presentation-text closure`, `Composition diagram closure` and
`Deck v2 closure`.

**Replacement for the `docs/research/R07-spreadsheet-of-doom-sod-report.cr.md` row of Table 30-A (non-normative):**

> | `docs/research/R07-spreadsheet-of-doom-sod-report.cr.md` | Supported keeping source-of-truth findings and case facts in structured source records or narrative slots rather than treating presentation composition as an evidence source. | Reporting accepts no authored presentation text (REQ-RPT-062e); decks are outside the release flow (REQ-RPT-021a). |

### Core 01 part (moved to SU-4)

The Core 01 passages on the authored redaction profile schema and the built-in
profile versions are in SU-4, section "Core 01 §10.3 redaction profiles (R-6)".

### Core 02 part

Adopted with SU-2. The paragraph is unnumbered text after REQ-02-143b's
`Verified by:` line in `docs/spec/02_domain_model_schema_and_history.md`.

**Replacement for the first sentence of the paragraph that begins "The current canonical derivation id is" (line 1983):**

> The current canonical derivation id is `cartulary.reporting_derivation_profile.v2`, which materializes `cartulary.reporting_export_model.v8` under the Reporting NLSpec.

The rest of the paragraph stands. Its sentence "Retired derivation and
export-model representations are rejected; no guessed historical binding is
assigned and no reader for them exists" already matches REQ-RPT-039b.

**Replacement for the second sentence of REQ-02-143's paragraph that begins
"These fields are source-state facts only":**

> Core 02 MUST NOT define report redaction, recipient-specific rendering, token
> substitution, diagram labels, or release approval behavior.

### Removed identifiers (SU-2)

For BW-1.5 to search the corpus. Each disappears from the Reporting NLSpec.

- Requirements (10): REQ-RPT-027f, REQ-RPT-053a, REQ-RPT-079e, REQ-RPT-086b,
  REQ-RPT-086c, REQ-RPT-087d, REQ-RPT-087e, REQ-RPT-087f, REQ-RPT-087g,
  REQ-RPT-087h.
- Tables (3, plus one unnumbered): Table 6-B1, Table 15-E, Table 17-D, and the
  unnumbered anchor table of REQ-RPT-087e.
- Reporting schema identifiers (4): `cartulary.reporting_presentation_text.v1`,
  `cartulary.reporting_preview_export_model_id.v1`,
  `cartulary.reporting_preview_deck_id.v1`,
  `cartulary.reporting_preview_token_id.v1`.
- Reporting algorithm identifiers (3): `derive_deck_v2`,
  `template_and_composition_reachable_records_v1`,
  `diagram_layout_svg_serialize_v2`.
- Job facts (3): Job kind `snapshot_reporting.composition_preview_v4`, job type
  `snapshot_reporting.composition_preview`, progress unit
  `snapshot_reporting.composition_preview.render_attempt.v1`.
- Release tuple members (3): `composition_id`, `composition_version`,
  `composition_sha256` (also the "composition tuple" and its all-null/all-non-null
  rule).
- Generated-report members (5): `allow_authored_presentation_text` (profile and
  profile view); `preview_attempt_id` (export model, deck, token manifest, reveal
  map, redaction manifest, bundle manifest, render identity); `presentation_texts[]`
  (export model); `layout_mode` and `composition_layout` (diagram). Also the value
  `layout_mode='manual'` and the terms "auto-layout" and "manual-layout".
- Content class (1): `presentation_text`, with its Table 9-J count.
- Failure code (1): `composition_invalid`.
- Stage token (1): `composition_validation`; and materialization stage `3a`.
- Issue sort tokens (6): source kind `composition_source`; source array names
  `deck_ops`, `diagram_decls`, `authored_texts`, `layout.node_positions`,
  `layout.edge_routes`.
- Safe-details keys (4): `composition_id`, `composition_version`,
  `composition_op_id`, `composition_anchor_kind`.
- Reason codes (20): `composition_tuple_incomplete`, `composition_not_found`,
  `composition_version_not_found`, `composition_digest_mismatch`,
  `composition_template_mismatch`, `composition_anchor_unresolved`,
  `composition_anchor_ambiguous`, `composition_drop_invalid_for_external_release`,
  `composition_duplicate_diagram_insert`, `composition_replacement_target_missing`,
  `authored_text_not_permitted`, `authored_subject_ref_unresolved`,
  `authored_title_limit_exceeded`, `authored_text_limit_exceeded`,
  `diagram_label_override_invalid`, `diagram_layout_invalid`,
  `diagram_layout_missing_node_position`, `diagram_layout_duplicate_target`,
  `diagram_layout_unknown_target`, `manual_layout_not_supported_for_output_kind`.
- Resource limit keys (2): `composition.authored_title_chars`,
  `composition.authored_text_chars`.
- Concept terms (3, Table 6-A): `manual diagram SVG`, `report composition`,
  `composition anchor`; and the term "section anchor" (REQ-RPT-103a).
- Imported Report Composition identifiers no longer referenced (11):
  `cartulary.report_composition.v1`, `composition_op.v1`, `section_anchor`,
  `record_anchor`, `block_anchor`, `diagram_anchor`, `authored_text.v1`,
  `composition_diagram_decl.v1`, `composition_diagram_layout.v1`,
  `cartulary.report_composition_preview_source.v1`,
  `cartulary.report_composition_preview_view.v1`. Also their members and
  vocabulary that Reporting named: the eleven `op_kind` values of Table 17-D
  (`exclude_section`, `reorder_sections`, `override_slide_layout`,
  `override_title`, `set_speaker_notes`, `insert_authored_block`,
  `exclude_block`, `override_click_profile`, `insert_diagram_slide`,
  `exclude_diagram`, `override_diagram_labels`), the text roles `title_override`
  and `authored_text`, `authored_text_id`, `text_role`, `replaces_decl_id`,
  `on_unresolved`, `node_positions`, `coordinate_space`, `preview_source_sha256`,
  and the placeholder form `{{subject:<stable_subject_ref>}}`. The slide member
  `speaker_notes` goes with slide deck v3, because only `set_speaker_notes`
  filled it; `speaker_note` blocks and the `speaker_notes_chars_per_slide` limit
  stay.
- Scenario labels (14): `RPT-FIX-059`, `RPT-FIX-060`, `RPT-FIX-061`,
  `RPT-FIX-062`, `RPT-FIX-063`, `RPT-FIX-064`, `RPT-FIX-065`, `RPT-FIX-066`,
  `RPT-FIX-072`, `RPT-FIX-075`, `RPT-FIX-077`, `RPT-FIX-078`, `RPT-FIX-079`,
  `RPT-FIX-080`.
- Acceptance IDs (8): `RPT-AC-COMP-001` to `RPT-AC-COMP-006`,
  `RPT-AC-DIAGRAM-LAYOUT-001`, `RPT-AC-PREVIEW-001`.
- Checklist rows (8, Table 29-A) and future-only rows (7, Table 28-A) named above.

**Superseded identifiers (14, Table 9-L).** These leave current use, and
Reporting keeps no reader for them. They survive only as recorded bytes inside
releases recorded before the step, which are checked by digest alone
(REQ-RPT-039b). Search hits in history, release records and fixtures of
recorded releases are expected:
`cartulary.redaction_profile.v3`; built-in profile version `5`
(`cartulary.redaction.internal@5`, `cartulary.redaction.tokenized_review@5`,
`cartulary.redaction.external@5`);
`cartulary.reporting_redaction_profile_view.v2`; `cartulary.reporting_section.v2`;
`cartulary.reporting_snapshot_model.v6`; `cartulary.reporting_diagram.v2`;
`cartulary.reporting_export_model.v7`; `cartulary.reporting_slide_deck.v2`;
`cartulary.reporting_token_manifest.v3`; `cartulary.reporting_token_reveal_map.v3`;
`cartulary.redaction_manifest.v5`; `cartulary.render_bundle_manifest.v3`
(`manifest_version` `3`); `cartulary.reporting_render_admission.v1`;
`snapshot_reporting.release_create_v4`.

Narrowed, not removed: REQ-RPT-062e, REQ-RPT-081, REQ-RPT-084, REQ-RPT-085.

### Citations elsewhere (SU-2)

Places outside the Reporting NLSpec that cite a removed, superseded or narrowed
Reporting identifier. Found with `git grep` over `docs/`, leaving out
`docs/archive` and `docs/handoffs`, at commit `73f1c06b3` plus the untracked
handoffs.

Core 01 (`docs/spec/01_architecture_storage_and_view_contracts.md`), for SU-4 and SU-5:

- :399 REQ-01-661: `reporting_render_failure_records` stores REQ-RPT-131 bytes;
  new records carry `job_kind` `snapshot_reporting.release_create_v5`.
- :420 REQ-01-661: "A Reporting release composition binding is either entirely
  absent or has a non-null identity, version and digest."
- :4959 to :4963 `invalid_release_request` reason table: rows
  `composition_tuple_incomplete` (cites REQ-RPT-027f), `composition_not_found`,
  `composition_version_not_found`, `composition_digest_mismatch`,
  `composition_template_mismatch`.
- :4965 the sentence that lists, among others, the reason codes "Reporting
  NLSpec Table 23-F pairs with the refusal". Some of the codes it lists are
  removed.
- :8915 to :8916 REQ-01-378: "Composition-authored text additionally requires
  Core 04's explicit permission and Reporting REQ-RPT-087f admission."
- :9034, :9045 to :9046 and :9054: the authored profile schema
  `cartulary.redaction_profile.v3`, built-in version `5` and
  `cartulary.redaction.internal@5`. The replacement text is in "Core 01 part
  for SU-4" above.
- :9482 REQ-01-647: object families include "Reporting render and preview
  members".
- :14150 REQ-01-477: optional composition tuple members on `POST /api/v1/releases`
  and `composition_tuple_incomplete`.
- :14160 REQ-01-477: "release and preview denial use `release_render_failed`"
  (cites REQ-RPT-130, whose preview branch is removed).
- :14227 the reservation of `/report-compositions` "When
  `docs/report-composition-nlspec.md` is adopted". This is the route family
  (SU-4). It has no Reporting identifier and is listed because it describes
  composition input.
- :15082 to :15083 REQ-01-634 cites REQ-RPT-130 and REQ-RPT-131; text needs no
  change.

Core 02 (`docs/spec/02_domain_model_schema_and_history.md`):

- :1983, after REQ-02-143b: "`cartulary.reporting_derivation_profile.v2`, which
  materializes `cartulary.reporting_export_model.v7`". The replacement is in
  "Core 02 part" above, adopted with SU-2.

Core 04 (`docs/spec/04_security_deployment_and_conformance.md`), for SU-7:

- :1141 to :1143 release tuple members `composition_id`, `composition_version`,
  `composition_sha256`.
- :1368 REQ-04-046a `allow_authored_presentation_text` control row.
- :1372 REQ-04-046a reveal-map row: "Release and preview reveal maps".
- :1381 REQ-04-046a: "Composition-authored text uses its explicit permission and
  redaction rules".
- :1791 performance scenario "Do not request graphs, composition, ...": still
  true; no change needed.
- :2746 AC-541 recovery evidence "complete composition tuples".
- :3454 AC-267 and :3456 AC-268: composition tuple fields on release create and
  the release resource.
- :3655 AC-106: "different composition tuple".

Core 00 (`docs/spec/00_document_set_status_and_precedence.md`), for SU-8:

- :136 profile description "report-composition authoring inputs".
- :196 adoption sentence naming the Reporting NLSpec as render/export authority
  and the Report Composition NLSpec beside it. If it cites a version, the
  version moves to 2.0.0.

Domain (`docs/domain.md`), for SU-10:

- :72 "A Reporting preview is an internal-draft render attempt with its own
  identity".
- :634 `Composition diagram layout` (manual layout) and :635 `Composition
  preview`, citing `cartulary.report_composition_preview_source.v1` and
  `preview_attempt_id`.
- :425, :482, :1049 list report compositions as Reporting artifacts.

Reference Pack (`docs/reference-pack-subsystem-nlspec.md`):

- :133 `RP-GATE-006`: "Report Composition supplies the exact admitted preview
  identity and time." No unit owns this file today, so it needs a follow-up
  edit.

Report Composition (`docs/report-composition-nlspec.md`) is rewritten by SU-1.
These lines name removed Reporting identifiers or the preview boundary: 43,
131, 132, 134, 143, 228 (cites REQ-RPT-130 for previews), 247, 248, 266, 272,
289, 290, 295, 296, 360, 415, 421, 427, 434, 451, 457, 478, 541, 576, 593, 601
(`content_class='presentation_text'`), 607, 610, 613, 619, 625, 643, 644, 650,
670, 676, 722, 725, 817, 821, 822, 827, 865, 867, 887, 925, 937, 938, 962 to
989, 996, 1001, 1016, 1050, 1052, 1054, 1059, 1064, 1067, 1068, 1087, 1098.

Historical records are not edited: `docs/spec/J_adoption_records.md` :2954,
:2990, :2998, :3035, :3046 to :3083, :3100 and :3241.

### Projections and what adoption does not do (SU-2)

Adoption changes the Reporting NLSpec only. Phase 3 (BW-3.2, BW-3.3, BW-3.6)
then brings the code and typed projections to Table 9-L through Make. That covers:

- Reporting's own types:
  - the schema constants in `internal/modules/reporting`;
  - `contracts/reporting/render-failure-record.v1.schema.json`: the `job_kind`
    values, the `composition_invalid` failure code and its reason pairs, and
    `diagram_direction_unsupported`;
  - `contracts/reporting/render-identity.v1.schema.json`: the preview arm goes,
    leaving the release identity only.
- The API and its registries:
  - the release, redaction-profile-view and preview members in
    `contracts/openapi-source/owners/module.reporting/openapi.json`;
  - the `snapshot_reporting` 2.0.0 change set in
    `contracts/openapi-releases/2.0.0.change-set.json`;
  - the composition error entries in `contracts/errors/index.json`.
- Extensions: the preview Job and the release v5 job contract in
  `contracts/extensions/fragments/snapshot_reporting.participation.json` and its
  generated job contracts, under SU-8's contract major 2.
- Telemetry: the preview Job signal in
  `contracts/otel/cartulary_signal_registry.v2.json`.
- Recovery: preview storage in the `contracts/recovery/` fixtures.
- Security: the matching entries of `contracts/security/threat-model.v1.json`.
- Finally, `make generate` for the generated Go and TypeScript contract code.

The Core 01 profile schema v4 and built-in version `6` land with SU-4 (Core 01
part above).

Phase 3 also deletes every reader of the superseded identifiers in Table 9-L.
Releases recorded before the step are then checked only against their recorded
digests (REQ-RPT-039b), and they keep opening and downloading unchanged, as the
Phase 3 exit requires.

Migration 00054 (Phase 3, BW-3.5, after Q2) does two things. It deletes stored
preview Jobs, preview failure records, preview outputs and preview reveal maps;
no reader remains for them. It also carries the cutover check of REQ-RPT-039b,
which rejects release v4 Jobs still queued or running. Stored releases are not
rewritten.

Phase 3's exit criterion for generated reports becomes: they differ from before
only in what Table 9-L names, and every golden change is explained by it.
Expected changes are:

- the bytes of `validation/redaction-profile-view.json`, the redaction and token
  manifests, `intermediate/deck-model.json`, `intermediate/diagrams/*.json`, the
  bundle manifest and the private reveal map;
- every digest that covers those bytes or the export model:
  `redaction_profile_sha256`, `admitted_export_model_sha256`,
  `export_model_sha256`, `redaction_manifest_sha256` and `output_sha256`;
- the built-in profile version `6` in the tuple.

`slides.md`, `.mmd`, SVG and PDF bytes and every Table 10-B identifier should
not change. Any other difference is a defect.

The `template_static` check is a code gap. Today `validateTemplateContract`
rejects a `template_static` declaration with `bundle_manifest_invalid` and
`invalid_scalar_value`, and lists `template_static_future_only` only under
`composition_invalid`. Phase 3 should emit `template_static_future_only` before
admission, as REQ-RPT-079 already requires.

The renderer stage changes later. Until Phase 5, the code's render stage
request/result v5 still carries the manual-SVG members and the `public/diagrams`
tree, which go unused once Reporting stops producing manual diagrams. BW-5.4
removes them with render stage request v6 (operation `deck_pdf`). That is when
the renderer version moves (its toolchain snapshot bytes change then, as the
Phase 5 exit lists), and when the Reporting NLSpec's stage and renderer version
numbers in §16.2 and §22 move with it.

Adoption does not authorize migrations 00053, 00054 or 00055 (tracker Q2).
Apart from the Core 02 part, it does not change Core 00, Core 01, Core 02,
Core 04, the Domain document or the Report Composition NLSpec. SU-1, SU-4 (with
the Core 01 part), SU-7, SU-8 and SU-10, and the Reference Pack follow-up named
above, carry those. SU-2 mentions no report image or `/report-images`
route. Images reach decks only through Report Composition and Evidence preview
handles.

### Open points (SU-2)

1. Settled: portable import refuses a bundle carrying a release recorded before
   the step (REQ-RPT-039b, REQ-RPT-046pa), because an imported bundle supplies
   its own digests. Releases stored in the deployment keep the digest-only check.
2. Settled: Table 6-B gains the six omitted schema IDs as a marked correction.

## SU-4. Core 01: decks leave the release flow

Settles S-12, A-1, A-2 and A-9 in Core 01. This unit assumes SU-3 is adopted
first: where both touch the same text, the replacements below already contain
SU-3's text. One location, marked **Phase 6 part**, is adopted with SU-8's
workspace part, not with the rest of this unit.

**Why.** Core 01 still describes the 1.x composition model. A release request
and the release resource carry a composition tuple, the release error registry
has five composition reason codes and a list of composition reader refusals, the
baseline paragraph requires a composition binding, Jobs are called
"release/preview", and REQ-01-479a delegates version freeze, preview digests and
release-bound deletion to Report Composition. A deck is internal and needs no
approval, redaction or recipient rules (A-2), and an export holds the document
it rendered (A-9, Q3). REQ-01-371 binds every rendered artifact to a release
tuple, which a deck export cannot do. Core 01's JSON body classes still name the removed `validate` and `preview`
operations.

**What it changes.** The release request, the release resource, Tables 17.3-A
and 17.3-B and the release error registry lose every composition member, rule
and code. A body that still sends `composition_id`, `composition_version` or
`composition_sha256` fails as any undeclared member does (`unknown_field`).
Generated reports keep every other behavior; their output bytes do not change.
REQ-01-479a now hands the `report-compositions` route family, with its export
routes, to Report Composition NLSpec 2.0.0 §§6, 10 and 11, and keeps only
envelopes, the idempotency substrate, incident path scoping, family discovery,
one error code and one resource-reference kind in Core 01. REQ-01-369 states
that decks and their exports are not releases, so §§10.2 to 10.7 do not reach
them. The JSON body table drops `validateReportComposition` and
`previewReportComposition`; create and save stay in the Document class (8 MiB),
which admits the 4 MiB canonical deck document of Report Composition NLSpec
2.0.0 §13 with its envelope. The export start, export delete and retire bodies
(Tables 11-A, 11-C and 6-D of that NLSpec) stay in the Command class (64 KiB),
which the table covers without naming them. `extension_resource_changed`
(REQ-01-252A) gains the Snapshot and Reporting profile, because decks announce
their changes with it. The export Job gets one Core error code,
`composition_export_failed`, used only as a Job `error_summary.code`, and one
resource-reference kind, `composition_export`. The `report_builder` workspace
enters the discovery mapping in Phase 6. No requirement ID is removed or
renumbered.

### Core 01 §2.1A

**Replacement for the paragraph of REQ-01-661 that begins "The baseline MUST
preserve same-incident relational identity":**

> The baseline MUST preserve same-incident relational identity with composite
> foreign keys for incident-scoped relationships. Deployment-scoped import jobs
> retain operation-ID references even when their output belongs to an incident.
> Nullable import/export payloads retain a global job FK alongside the composite
> export FK, so MATCH SIMPLE cannot bypass job existence. Entity child
> references MUST also retain their entity-type discriminator. Optional link
> field keys compare null-safely under the active `deleted_at IS NULL` uniqueness
> predicate. Required constraints MUST be fully enforced and validated, and all
> indexes MUST be ready and valid at installation.

### Core 01 §3.3.3.1

**Phase 6 part. Replacement for the workspace sentence of REQ-01-544 ("The
current workspace mapping is exactly"), adopted with SU-8's workspace part:**

> The current workspace mapping is exactly `network_flow_activity -> ["network_analysis"]` and `snapshot_reporting -> ["report_builder"]`; every other current profile maps to `[]`. The current capability mapping is `[]` for every profile.

### Core 01 §3.3.6

**Replacement for the `Record` and `Document` rows of Table 3.3.6-C (REQ-01-716):**

> | Record | 1,048,576 | `createIncident`, `patchIncident`, `createRecordLinkedNote`, `resolveRecordSameFieldConflict`, `applyWorkbookBulkMutation`, `appendIndicatorStateInterval`, `applyImportSession`, `createIncidentSavedView`, `patchIncidentSavedView`, `locateWorkbookViewRecord`, `createRelease`. |
> | Document | 8,388,608 | `createViewRow`, `patchRecord`, `queryWorkbookView`, `putImportUnitMapping`, `previewImportUnitExtensionMapping`, `createReportComposition`, `updateReportCompositionDraft`, and every Network Flow route that takes a JSON body. |

### Core 01 §3.3.6.1

**Insert in the REQ-01-234 registry, after the `release_render_failed` row:**

> | `composition_export_failed` | `409` | `false` | A deck export Job failed. `error.details` carry `reason_code` from Report Composition NLSpec 2.0.0 Table 11-B and, when a slide is at fault, `slide_number` and `slide_id`, with `block_id` when one block is. It appears only as a common Job `error_summary.code`, never as a route response. | REQ-01-479a | snapshot_reporting |  |

### Core 01 §3.3.6.2

**Remove from the `invalid_release_request` reason-code table (REQ-01-238) the
five rows `composition_tuple_incomplete`, `composition_not_found`,
`composition_version_not_found`, `composition_digest_mismatch` and
`composition_template_mismatch`, and remove the paragraph that follows the table,
which begins "A stored composition version that the Report Composition reader
refuses at release creation".** The table then ends with the
`recipient_partitions_not_allowed` row, and the `release_render_failed`
reason-code table follows it.

### Core 01 §3.3.9.1

**Replacement for the `resource_refs[]` bullet (REQ-01-248, REQ-01-249):**

> - `resource_refs[]` is a compact, non-exhaustive navigation summary of durable outputs or newly relevant durable resources, not a deep result payload. The current-profile closed `resource_refs[].kind` vocabulary is exactly `incident`, `import_session`, `snapshot`, `release`, `composition_export`, `reference_pack_version`, `incident_bundle`, `network_flow_table`, and `network_flow_graph_view`. Current-profile emissions MUST NOT use `job`, `blob`, `preview_handle`, `download_handle`, `saved_view`, `view_schema`, or free-form family-defined kinds. `network_flow_graph_view` refs MUST identify the declaration ID and canonical `/api/v1/incidents/{incident_id}/network-flow/graph-views/{graph_view_id}` read route, only while Network Flow is claimed. `network_flow_table` refs MUST be emitted only by an adopted and claimed Network Flow Activity import apply path and MUST NOT be emitted while `network_flow_activity` is unclaimed. `composition_export` refs MUST be emitted only by the report-composition export Job (REQ-01-479a) and MUST identify the export and its `/api/v1/incidents/{incident_id}/report-compositions/{composition_id}/exports/{export_id}` read route.

**Replacement for the `resource_refs[].id` bullet:**

> - For `incident`, `import_session`, `snapshot`, `release`, `composition_export`, `incident_bundle`, `network_flow_table`, and `network_flow_graph_view`, `resource_refs[].id` MUST equal the existing public identifier for that resource kind. For `reference_pack_version`, `route` is required and `id` MUST equal the exact canonical `route` string.

### Core 01 §10.1

**Replacement for REQ-01-369:**

> **REQ-01-369**
> The **Snapshot and Reporting Extension Profile** is optional for base conformance. If implemented, it MUST satisfy all requirements in this section and the corresponding criteria in Core 04.
>
> Report compositions and their exports belong to this profile under Report Composition NLSpec 2.0.0 (REQ-01-479a). They are not releases. A composition export is not a rendered artifact of §§10.2 to 10.7: it binds no snapshot, export model, template, redaction profile, release tuple, release scope or approval.
> Profiles: snapshot_reporting
> Verified by: AC-030, AC-046

### Core 01 §10.2

**Replacement for the first sentence of the paragraph after REQ-01-373 that
begins "Release/preview Job admission":**

> Release Job admission MUST retain the exact authored policy bytes and
> digest before enqueue commits, with that digest also retained independently.

### Core 01 §10.3

**Replacement for the paragraph of REQ-01-378 that begins "Reporting-generated
presentation text":**

> Reporting-generated presentation text, support-reference presentation,
> validation diagnostics and static template boilerplate use the four separate
> Reporting categories defined by REQ-RPT-041a. They do not replace the source
> classifications above. Source-derived values used in those categories MUST
> first pass this eligibility matrix, required support, partition filtering and
> redaction. The existence of a generated category never admits raw blob bytes,
> working material or unsupported curated narrative to external output.

### Core 01 §17.1

**Replacement for the `Snapshot and Reporting` row of Table 17.1-A:**

> | Snapshot and Reporting | `/api/v1/incidents/{incident_id}/report-compositions`, `/api/v1/snapshots`, `/api/v1/releases`, `/api/v1/incidents/{incident_id}/releases`, `/api/v1/incidents/{incident_id}/retained-report-artifacts` | Yes for mutations | No | Snapshot create, release create, and report-composition export use job or attempt identity as declared by the owner specs; release approve, publish, and invalidate are synchronous | `snapshot`, `release`, `report_composition`, and `report_composition_export` resources |

### Core 01 §17.3

**Replacement for REQ-01-476 (SU-3's text, with the export routes named):**

> **REQ-01-476**
> The Snapshot and Reporting Extension Profile MUST expose this minimum public route surface under `/api/v1/snapshots/*`, `/api/v1/releases/*`, `/api/v1/incidents/{incident_id}/releases`, `/api/v1/incidents/{incident_id}/retained-report-artifacts/*`, and `/api/v1/incidents/{incident_id}/report-compositions/*`:
>
> - `POST /api/v1/snapshots`,
> - `GET /api/v1/snapshots/{snapshot_id}`,
> - `POST /api/v1/releases`,
> - `GET /api/v1/releases/{release_id}`,
> - `GET /api/v1/incidents/{incident_id}/releases`,
> - `GET /api/v1/releases/{release_id}/content`,
> - `POST /api/v1/releases/{release_id}/approve`,
> - `POST /api/v1/releases/{release_id}/publish`,
> - `POST /api/v1/releases/{release_id}/invalidate`,
> - `GET /api/v1/incidents/{incident_id}/retained-report-artifacts`,
> - `GET /api/v1/incidents/{incident_id}/retained-report-artifacts/{artifact_id}/content`,
> - the report-composition route family, including its export routes, owned by Report Composition NLSpec 2.0.0 §§6 and 11 under REQ-01-479a.
> Profiles: snapshot_reporting
> Verified by: AC-266, AC-267, AC-268, AC-678, AC-679

**Replacement for the `POST /api/v1/releases` row of Table 17.3-A:**

> | `POST /api/v1/releases` | JSON object with required `snapshot_id`, `client_txn_id`, `template_id`, `template_version`, `redaction_profile_id`, `redaction_profile_version`, and `output_kind`; optional `release_scope` defaulting to `internal_draft`; optional non-null `recipient_partition_refs[]`, `output_options`, and `graph_projection_refs[]` | Common job resource; terminal success emits one `release` ref; failure after preparation persists a `render_failed` release; failure before preparation retains Job diagnostics without a release | Yes | `invalid_release_request`, `release_render_failed` |

**Replacement for the `release` row of Table 17.3-B:**

> | `release` | `release_id`, `incident_id`, `snapshot_id`, `snapshot_at`, `source_change_set_high_watermark`, `derivation_version`, `export_model_sha256`, `template_id`, `template_version`, `redaction_profile_id`, `redaction_profile_version`, `redaction_profile_sha256`, `output_kind`, `output_options`, `output_media_type`, `release_scope`, `recipient_partition_refs`, `graph_projection_refs`, `render_admitted_at`, `output_sha256`, `redaction_manifest_sha256`, `release_state`, `render_failed_reason_code`, `created_by_user_id`, `created_at`, `approved_at`, `invalidated_at`, `published_at`, `invalidation_reason` |

**Remove the `Composition tuple rule` row of Table 17.3-B.**

**Replacement for the sentence of REQ-01-477 that begins "The recipe and
independently sealed preparation":**

> The recipe and independently sealed preparation govern release v4 Jobs; retired v2/v3 full-model Jobs are not translated.

**Replacement for the paragraph of REQ-01-477 that begins "`POST
/api/v1/releases` MAY also include":**

> `POST /api/v1/releases` MAY also include optional `output_options` and optional `graph_projection_refs[]`. For `output_options`, omission means the Reporting §7.5 default object, explicit JSON `null` is invalid, and the materialized object participates in idempotency comparison and release tuple hashing. For `graph_projection_refs[]`, omission means `[]`, explicit JSON `null` is invalid, duplicate `graph_view_id` values are invalid, and the canonical form sorts by exact `graph_view_id`. At durable render admission, Core MUST assign `render_admitted_at` exactly once, persist it in the independently bound render admission, and pass it unchanged to Reporting. A subsequently published release record MUST copy that same instant; an unprepared failed attempt MUST NOT create a release record with invented model or profile facts.

**Replacement for the last paragraph of REQ-01-477, through its `Verified by`
line:**

> Current execution authority and authority-denial outcomes MUST follow Reporting
> REQ-RPT-130 before input processing and in the final success transaction.
> Snapshot authority denial uses `authorization_denied`; release denial uses
> `release_render_failed` and `initiating_actor_unavailable`.
> Profiles: snapshot_reporting
> Verified by: AC-266, AC-267

**Remove from the REQ-01-478 member list the three items `composition_id`,
`composition_version` and `composition_sha256`, and remove the serialization
bullet that begins "`composition_id`, `composition_version`, and
`composition_sha256` MUST serialize as JSON `null` together".** The list then
runs from `graph_projection_refs` directly to `render_admitted_at`.

**Replacement for REQ-01-479a:**

> **REQ-01-479a**
> Report Composition NLSpec 2.0.0 (`docs/report-composition-nlspec.md`) owns, within the Snapshot and Reporting Extension Profile, the report-composition route family `/api/v1/incidents/{incident_id}/report-compositions`, including its export routes (§§6, 10 and 11): route inventory, roles, request and response bodies, the deck document, validation codes, how image blocks show and export evidence images, the export Job with its `composition_exported` success summary, the `reason_code` values of `composition_export_failed`, and export retention. Core 01 owns only the public route envelope, the common idempotency substrate and Job resource, incident path scoping, reserved-family discovery (REQ-01-544), the `composition_export_failed` error code (§3.3.6.1) and the `composition_export` resource-reference kind (§3.3.9.1) for this family. If Report Composition NLSpec 2.0.0 is not adopted, every request to the family MUST fail as unavailable for the claimed profile rather than accepting implementation-local composition bytes.
> Profiles: snapshot_reporting
> Verified by: profile gate

### Core 01 §3.3.10.1

**Replacement for the `Profiles` line of REQ-01-252A:**

> Profiles: base, network_flow_activity, snapshot_reporting

**Replacement for the sentence of REQ-01-267A that begins "`resource_kind` MUST be
an owner-defined extension resource kind":**

> `resource_kind` MUST be an owner-defined extension resource kind; Network Flow
> Activity registers `network_flow_table`, `network_flow_graph_view`, and
> `network_flow_indicator_binding` within their adopted Network Flow scopes, and
> Snapshot and Reporting registers `snapshot_reporting.report_composition` under
> Report Composition NLSpec 2.0.0 REQ-RC-140.

**Append `snapshot_reporting` to the `Profiles` line of REQ-01-267A.**

### Core 01 §10.3 redaction profiles (R-6)

Core 01 owns the authored redaction profile schema and the built-in profile
versions that Reporting Table 9-L changes. Both passages are unnumbered text
after REQ-01-386's `Verified by:` line.

**Replacement for the paragraph that begins "Core's adopted authored profile projection is" (lines 9033 to 9051):**

> Core's adopted authored profile projection is
> `cartulary.redaction_profile.v4`. It explicitly binds lifecycle status,
> allowed release scopes and superseded-record policy in addition to the rule and
> presentation policies. Retired time-bucket granularity, aggregate
> declassification and `allow_authored_presentation_text` members are rejected,
> including null or empty values.
> Reporting consumes the normalized Tables 13-A through 13-A3 view; mask and
> stub defaults are materialized as literals, and an explicit empty literal
> remains empty. `rule_order` is the positive one-based position in Core's
> authored rule list; the profile default has order `1`. Rule IDs break
> ordering ties in the normalized interface, but duplicate selectors at the
> same precedence remain invalid. Rule order never authorizes two competing
> rules for one path or content class. Built-in profiles
> `cartulary.redaction.internal`, `cartulary.redaction.tokenized_review`, and
> `cartulary.redaction.external` are at version `6`; their version `1`–`5` tuples
> and authored profile schemas v1 to v3 are unsupported for new admission. A
> release recorded before Reporting NLSpec REQ-RPT-039b keeps its version `5`
> profile bytes, which are checked only against their recorded digests. The
> first two permit only internal draft/review; the external
> profile permits only external release. External use requires
> `profile_status='adopted_current'`. Status and scopes MUST be explicit;
> neither is inferred from an arbitrary profile identifier or retained hash.

**Replacement for the sentence that begins "The Core `internal_passthrough` materialization is the exact" (lines 9053 to 9054):**

> The Core `internal_passthrough` materialization is the exact
> `cartulary.redaction.internal@6` profile, not a second selector or alias.

### Core 01 §21

**Replacement for the sentence of REQ-01-634 that begins "Snapshot/Reporting
owns its job and worker facts":**

> Snapshot/Reporting owns its job and worker facts in the adopted Reporting
> NLSpec, except the report-composition export Job
> `snapshot_reporting.composition_export_v1`, whose job and worker facts Report
> Composition NLSpec 2.0.0 §11 owns.

### Removed identifiers (SU-4)

- Requirement IDs: none. REQ-01-479a is rewritten in place; every other
  requirement keeps its ID.
- Release request members: `composition_id`, `composition_version`,
  `composition_sha256` on `POST /api/v1/releases` (REQ-01-477, Table 17.3-A).
- Release resource members: the same three (REQ-01-478, Table 17.3-B).
- Table rows: Table 17.3-B `Composition tuple rule`; the five composition rows of
  the `invalid_release_request` reason-code table.
- Reason codes, from the `invalid_release_request` family only:
  `composition_tuple_incomplete`, `composition_not_found`,
  `composition_version_not_found`, `composition_digest_mismatch`,
  `composition_template_mismatch`. `composition_not_found` and
  `composition_digest_mismatch` live on as Report Composition 2.0.0 validation
  codes (draft Table 15-A), not as Core release codes.
- The REQ-01-238 paragraph listing the Reporting Table 23-F reader refusals
  (`authored_title_limit_exceeded`, `authored_text_limit_exceeded`,
  `authored_subject_ref_unresolved`, `diagram_label_override_invalid`,
  `diagram_selection_missing_ref`, `composition_replacement_target_missing`,
  `diagram_layout_invalid`, `diagram_layout_duplicate_target`,
  `diagram_layout_unknown_target`, `composition_duplicate_diagram_insert`, and
  the composition uses of `invalid_schema_id` and `invalid_scalar_value`).
- Operation names in Table 3.3.6-C: `previewReportComposition`,
  `validateReportComposition`.
- Durable output in Table 17.1-A: `report_composition_version`.
- Sentences: the REQ-01-661 release composition binding; the REQ-01-378
  composition-authored text admission; the REQ-01-477 composition tuple rules,
  the `cartulary.report_composition.v1` digest byte form and the freeze at
  release binding; "preview" in REQ-01-477 (Jobs and authority denial) and §10.2
  (Job admission); the REQ-01-479a version
  freeze, preview-source digest and release-bound deletion delegations.

Added: error code `composition_export_failed`; resource-reference kind
`composition_export`; durable output `report_composition_export`; the
`snapshot_reporting` profile on REQ-01-252A; workspace `report_builder`
(Phase 6 part).

### Citations elsewhere (SU-4)

Outside Core 01, excluding `docs/archive` and `docs/handoffs`:

- `docs/spec/04_security_deployment_and_conformance.md:1141`–`1143`: REQ-04-032
  release tuple lists `composition_id`, `composition_version`,
  `composition_sha256` (SU-7).
- `docs/spec/04_security_deployment_and_conformance.md:1368` and `:1381`:
  `allow_authored_presentation_text` and composition-authored text, the Core 04
  side of the REQ-01-378 sentence removed here (SU-7).
- `docs/spec/04_security_deployment_and_conformance.md:1372`: "Release and
  preview reveal maps" (SU-7).
- `docs/spec/04_security_deployment_and_conformance.md:1791`: performance
  workload "Do not request graphs, composition, …", vacuous after removal (SU-7).
- `docs/spec/04_security_deployment_and_conformance.md:2746`: AC-542 "complete
  composition tuples", the evidence for the REQ-01-661 sentence removed here
  (SU-7).
- `docs/spec/04_security_deployment_and_conformance.md:3454` (AC-267), `:3456`
  (AC-268), `:3651` (AC-104), `:3655` (AC-106): composition tuple members and
  rules (SU-7).
- `docs/reporting-subsystem-nlspec.md:67`, `:167`, `:196`: dependency rows on
  Core 01 composition tuple fields, digest byte form and freeze at release
  binding (SU-2).
- `docs/reporting-subsystem-nlspec.md:238`–`246`: the
  `snapshot_reporting.composition_preview_v4` Job facts behind Core 01's
  "release/preview" wording (SU-2).
- `docs/reporting-subsystem-nlspec.md:801`–`806`: REQ-RPT-027f, cited by the
  removed `composition_tuple_incomplete` row (SU-2).
- `docs/reporting-subsystem-nlspec.md:3099`: REQ-RPT-087f, cited by the removed
  REQ-01-378 sentence (SU-2).
- `docs/reporting-subsystem-nlspec.md:4270`–`4274`: Table 23-F rows for the five
  removed reason codes; `:4828` RPT-FIX-060; `:5028` composition tuple closure
  (SU-2).
- `docs/report-composition-nlspec.md:200`, `:272`, `:289`–`290`, `:295`,
  `:964`–`969`: 1.6.0 composition tuple and codes, replaced whole by SU-1.
- `docs/spec/00_document_set_status_and_precedence.md:136` ("report-composition
  authoring inputs") and `:171` (workspace `[]`) (SU-8).
- `docs/opentelemetry-instrumentation-nlspec.md:792`–`807`: OTEL-REQ-142 must map
  the new `composition_export_failed` to one class. No unit owns this yet (see
  Open points).
- `docs/reference-pack-subsystem-nlspec.md:133` and `:258`: RP-GATE-006 "Report
  Composition supplies the exact admitted preview identity and time". Preview
  is gone. No unit owns this yet.
- `docs/domain.md:327`–`328`: `composition_id` and `composition_version` as
  "Reporting release tuple references"; `:72` and `:635`: composition preview
  (SU-10).
- `docs/spec/F_source_traceability_matrix.md:899`: the REQ-01-479a row. Its
  section, profile and verification stay the same, so no change is needed.
- `docs/spec/J_adoption_records.md:2954`–`3079`: adoption history of the removed
  codes. History, unchanged.

### Projections and what adoption does not do (SU-4)

Adoption changes Core 01 only. Phase 3 then updates the typed projections
through Make, without hand-editing generated outputs:

- `contracts/openapi-source/owners/module.reporting`: drop the three composition
  members from the `createRelease` request and the release resource schemas,
  and the five composition reason codes from `invalid_release_request`.
- `contracts/openapi-source/owners/module.reportcomposition`: remove
  `freezeReportCompositionVersion`, `getReportCompositionVersion`,
  `validateReportComposition` and `previewReportComposition`; add the export
  operations of Report Composition NLSpec 2.0.0 Table 6-A. Their
  `x-cartulary-json-body.max_bytes` values follow Table 3.3.6-C: 8,388,608 for
  create and save, 65,536 for retire, export start and export delete.
- `contracts/openapi-releases/2.0.0.change-set.json`: record the removed and
  added operations and the changed schemas, then `make generate`, which
  regenerates `contracts/openapi/cartulary.openapi.yaml`.
- `contracts/errors/index.json`: add `composition_export_failed` (`409`) with
  the Table 11-B reason codes. Revise the `conflict` summary that mentions a
  "release-bound version".
- OTel class registration: add `composition_export_failed` to the OTEL-REQ-142
  table (recommended class `policy_rejected`, beside `release_render_failed`) and
  to `contracts/otel/error_class_registry.json`. OTEL-REQ-142 is adopted prose,
  so its row needs its own companion amendment. Check it with the OTel
  conformance operation.
- `contracts/extensions/fragments/snapshot_reporting.participation.json`:
  contract major 2; the export Job kind in place
  of `snapshot_reporting.composition_preview_v4`, with resource-reference kind
  `composition_export` (one) and success code `composition_exported`; the
  `report_builder` workspace only in Phase 6. Then `make generate` refreshes
  `contracts/extensions/build/`.
- `contracts/recovery/` and the state catalog: the composition version, preview
  and binding tables. (SU-3 removes the `reporting.render_preview_members` object
  family in Phase 2.)
- `contracts/reporting/render-failure-record.v1.schema.json`: the composition
  preview Job kind and composition codes (with SU-2).

Adoption does not authorize migration 00054, which drops the release composition
columns and the binding table, or 00055 (tracker Q2). It does not change code,
contracts or generated files, and it does not declare the `report_builder`
workspace before Phase 6.

### Open points (SU-4), as settled

1. The release-list root now sits in SU-3, with REQ-01-033, REQ-01-544 and Table
   17.1-A.
2. SU-1 now has a read route for one export; `composition_export` references it.
3. `composition_export_failed` now reads "A deck export Job failed", and SU-1
   makes the slide members conditional.
4. The Table 11-B reasons stay in Report Composition under REQ-01-479a; they are
   defined once. REQ-01-471's §3.3.6.2 registries are for family `error.code`
   tokens of routes; this code is a Job summary code.
5. Operation IDs are projections; Phase 3 keeps or renames them in the OpenAPI
   owner, and the Document row follows.
6. Report images no longer exist as routes: the builder uses Evidence previews and
   the export Job makes the pixels, so REQ-01-452 holds.
7. REQ-01-252A gains `snapshot_reporting` here; SU-8 declares the invalidation
   stream; SU-1 REQ-RC-140 now cites Core 01.
8. SU-3 removes the Reporting object family with the object-storage branch.
9. Core 01 describes the schema after migration 00054. Adopt SU-4 together with
   the 00054 authorization, or apply it when 00054 lands.
10. The REQ-01-369 paragraph stays where it is.
11. OTEL-REQ-142 and Reference Pack RP-GATE-006 go to SU-8 (see there).

## SU-5. Core 01 §10.6: generated text only

**Why.** REQ-01-395 says generated presentations must not invent facts,
timestamps, actors or causal chains. It was written for what Reporting
generates from the export model, but it does not say so. Read against a deck,
it would forbid an analyst's slide title from stating what happened, which
contradicts S-4 and S-10 (G-3).

**What it changes.** REQ-01-395 keeps its five prohibitions for generated
releases, word for word. A closing paragraph says the requirement covers what
the server generates and does not limit what an analyst writes in a deck.
Analyst-authored record text in a release stays under §10.3, as today.
Generated reports do not change.

### Core 01 §10.6

**Replacement for REQ-01-395:**

> **REQ-01-395**
> Generated presentations MUST NOT:
>
> - invent new facts, timestamps, actors, or causal chains,
> - synthesize commands or terminal sessions that were not observed,
> - interpolate missing steps between observed events,
> - rewrite unreviewed working material into releasable claims,
> - present a reenactment as externally releasable observed operator activity unless the represented steps are themselves explicit evidence.
>
> This requirement governs content the server generates: what Reporting, its templates and its renderers derive, summarize, arrange, label or write from the export model. It does not limit what an analyst writes. It does not apply to the text, titles, notes, diagrams or marks of a report composition (Report Composition NLSpec 2.0.0), which are the analyst's own presentation content and may state what happened, in the deck and in its exports. Analyst-authored record content in a release remains governed by §10.3.
> Profiles: snapshot_reporting
> Verified by: AC-031, AC-061..AC-062

### Removed identifiers (SU-5)

None.

### Citations elsewhere (SU-5)

- `docs/spec/F_source_traceability_matrix.md:741`: the REQ-01-395 row. Section,
  profile and verification are unchanged, so no change is needed.
- `docs/spec/04_security_deployment_and_conformance.md:3420`, `:3434`,
  `:3442` (AC-031, AC-061, AC-062): test generated outputs only, unchanged.
- Related rules that SU-5 does not edit: `docs/reporting-subsystem-nlspec.md:2165`
  (REQ-RPT-062e, narrowed to generated reports by SU-2) and Report Composition
  1.6.0 Table 3-A (the case-fact ban, removed by SU-1).

### Projections and what adoption does not do (SU-5)

No typed contract, test or generated file projects REQ-01-395. Adoption changes
the requirement text only. Phase 3 removes the composition checks that enforced
the 1.x case-fact ban (G-3) under SU-1, not under this unit.

## SU-6. Core 03: the report builder workspace

**Why.** REQ-03-287a lets the workbook link to report-composition, validation
and preview routes, and lists composition operation effects, authored-text
substitution and report-builder schema conformance as things Core 03 leaves to
their owners. The deck model (S-12, A-1) removes every one of them: there are no
operations, no authored-text placeholders, and no `validate`, `versions` or
`preview` routes. The builder becomes an extension workspace in the incident,
beside Network Analysis (BR-6.1), and Core 03 is where extension workspaces are
named by exact profile and key (REQ-03-011A).

**What it changes.** Two parts with different timing.

- Part A, needed by Phase 3: REQ-03-287a is rewritten for the deck model. The
  workbook may open a workspace the profile declares. The builder's behavior
  belongs to Report Composition NLSpec 2.0.0 and its security rules to Core 04.
  Decks are not authoritative source state, so closing an incident does not by
  itself disable deck work; Report Composition NLSpec 2.0.0 §5 (REQ-RC-020a)
  owns what may change on a closed incident. Core 03 states no rule about what a
  deck says, cites or contains (S-10).
- Part B, adopted when the Phase 6 screen ships, together with SU-8's workspace
  part and SU-4's Phase 6 part (the Core 01 REQ-01-544 workspace sentence), so
  that no build offers an empty workspace (tracker §5.3): REQ-03-011A declares
  `workspace_key='report_builder'` under `extension_profile_id='snapshot_reporting'`
  and its client support row, mirroring `network_analysis`. REQ-03-092 says that
  report builder presence carries no record or field anchor, as Network Flow
  presence does not. The `Profiles:` trailers of the five generic
  extension-workspace requirements that carry `network_flow_activity` also gain
  `snapshot_reporting`.

Counts: one requirement replaced (REQ-03-287a); five requirements edited in
part (REQ-03-011A, REQ-03-029, REQ-03-031, REQ-03-092, REQ-03-098A). No
requirement or criterion is added or removed. No `Verified by:` line changes;
the existing criteria (AC-424, EXT-AC-156, EXT-AC-157, AC-129, AC-150 and their
ranges) already test the generic workspace rules and the closed-incident report
actions. In document order, Part B's locations come before Part A's.

### Core 03 §2.2 (Part B, Phase 6)

**Replacement for the last sentence of the second paragraph of REQ-03-011A,
which begins "For Network Flow Activity":**

> For Network Flow Activity, after that profile is adopted and claimed, the only
> current-profile extension workspace key is `workspace_key='network_analysis'`
> under `extension_profile_id='network_flow_activity'`; its user-facing label MAY
> be `Network Analysis`. For Snapshot and Reporting, when that profile is
> claimed, the only current-profile extension workspace key is
> `workspace_key='report_builder'` under
> `extension_profile_id='snapshot_reporting'`; its user-facing label MAY be
> `Report builder`. Each workspace is its own entry in the incident's workbook
> shell; neither replaces or contains the other.

**Replacement for the clause of the third paragraph of REQ-03-011A that begins
"The support registry MUST contain a row":**

> The support registry MUST contain a row for every claimable profile with
> workspaces; its Network Flow row MUST select the current contract major
> adopted by Network Flow Activity NF-REQ-006a and workspace `network_analysis`;
> its Snapshot and Reporting row MUST select the `snapshot_reporting` major of
> Extensions Table 6-A and workspace `report_builder`; capability arrays are
> empty.

**Replacement for the `Profiles` line of REQ-03-011A:**

> Profiles: base, network_flow_activity, snapshot_reporting

### Core 03 §2.4 (Part B, Phase 6)

**Replacement for the `Profiles` line of REQ-03-029:**

> Profiles: base, network_flow_activity, snapshot_reporting

**Replacement for the `Profiles` line of REQ-03-031:**

> Profiles: base, network_flow_activity, snapshot_reporting

### Core 03 §4.3.1 (Part B, Phase 6)

**Replacement for the second sentence of the third paragraph of REQ-03-092,
which begins "In the current Network Flow Activity revision":**

> In the current Network Flow Activity and Snapshot and Reporting revisions,
> extension-workspace presence MUST NOT populate `record_id` or `field_key`,
> because Network Flow tables and rows and report builder decks are not Core
> record envelopes or view-schema fields.

**Replacement for the `Profiles` line of REQ-03-092:**

> Profiles: base, network_flow_activity, snapshot_reporting

**Replacement for the `Profiles` line of REQ-03-098A:**

> Profiles: base, network_flow_activity, snapshot_reporting

### Core 03 §4.3.2 (Part A, Phase 3)

**Replacement for REQ-03-287a, its trailer unchanged:**

> **REQ-03-287a**
> For the Snapshot and Reporting Extension Profile, Core 03 owns only
> workbook-surface interaction with source-state fields and extension-route
> affordances. It MUST expose ordinary inspector controls for the six Core-owned
> Host/Identity party assignment collections, using the ordinary Party picker,
> retained drafts, current row version, and entity mutation authority. The
> controls MUST remain readable when editing is unavailable and MUST apply the
> existing lifecycle and conflict behavior. It MAY link to snapshot and release
> routes allowed by Core 01 and Core 04, and it MAY open an extension workspace
> that the profile declares under REQ-03-011A. It MUST NOT define report
> export-model derivation, render bytes, redaction outcomes, generated-report
> diagram layout, or release approval; those remain owned by the Reporting
> Subsystem NLSpec, Core 01, and Core 04. The report builder's own behavior,
> including its decks, slides, diagrams, image blocks, saving, conflict
> handling and exports, is owned by Report Composition NLSpec 2.0.0, and its
> security rules by Core 04. Core 03 states no rule about what a deck says,
> cites or contains. Decks are not authoritative source state under
> REQ-03-287: closing an incident MUST NOT by itself disable the report
> builder's deck actions, whose lifecycle and roles on a closed incident are
> owned by Report Composition NLSpec 2.0.0 §5 (REQ-RC-020a).
> Profiles: snapshot_reporting
> Verified by: AC-424

### Removed identifiers (SU-6)

None. No requirement or criterion identifier is removed or renumbered.

Text removed from REQ-03-287a: the links to "report-composition, validation, or
preview routes", and the owner list entries "composition operation effects",
"authored-text substitution" and "report-builder schema conformance".
"Diagram layout semantics" becomes "generated-report diagram layout", which
Reporting keeps (SU-2 narrows REQ-RPT-081, 084 and 085 to generated reports).

### Citations elsewhere (SU-6)

Searched in `docs/` without `docs/archive` and `docs/handoffs`.

- `docs/spec/03_workbook_interaction_collaboration_and_workflows.md:4124`
  (REQ-03-320) cites REQ-03-287a for the party assignments. That part is kept,
  so the citation stands.
- `docs/spec/01_architecture_storage_and_view_contracts.md:1263` (REQ-01-544):
  "The current workspace mapping is exactly
  `network_flow_activity -> ["network_analysis"]`". SU-4 replaces this sentence
  as its Phase 6 part, adopted with Part B.
- `docs/extension-subsystem-nlspec.md:627`: Table 6-A gives `snapshot_reporting`
  workspace keys `[]`. SU-8 changes it to `["report_builder"]` with Part B.
- `docs/report-composition-nlspec.md:25`, `:117`, `:1004` to `:1028` and `:1096`
  (§13 Builder UI Boundary, `RC-AC-BUILDER-001`): the builder as an emitter of
  operations, validation and preview requests. SU-1 replaces them.
- `docs/domain.md:117`, `:141`, `:636`, `:637` and `:742`: "Report builder" as an
  authoring surface that "creates, validates, versions, and previews report
  composition data". SU-10 replaces them.
- `docs/design.md:2923`: "Report/export artifact design and full builder | Not
  owned by this design contract." SU-11 adds the workspace section.

### Projections and what adoption does not do (SU-6)

Adoption changes the Core 03 text above only. Part A has no typed projection.
Part B is followed in Phase 6 (BW-6.1) by the workspace entry in
`contracts/extensions/` (SU-8), the client support registry row, the
`extensionWorkspaceIdentities.ts` and `WorkbookActiveSurfacePresentation.tsx`
entries, and owner `web.report_builder` in `frontend_source_ownership.json`,
regenerated through Make. Appendix F §F.4 to §F.6 are regenerated by
`make lint-markdown` and are not edited by hand. Adoption records go in
Appendix J (§J.1 paragraph, §J.2 row).

## SU-7. Core 04: deck security rules

**Why.** Decks leave the release flow (S-12, A-2). The release tuple's
composition members, the redaction-profile switch for composition-authored text,
the "preview" reveal maps and the composition-tuple evidence of AC-542 lose their
subject. Safety moves from save time to drawing time (G-4). Tracker §4.9 is the
complete list of rules that protect a person or a system, and §4.4 adds the
builder's network-free drawing frame, because Mermaid fetches `img:` addresses
while drawing, before its output can be checked (§3.3, Phase 0 hostile
diagrams). Core 04 is where the corpus states security rules, so each rule
becomes a requirement here, with criteria for each rule and for every hostile
input of tracker §11.3. Report Composition NLSpec 2.0.0 Table 14-A points to
these requirements and restates none of them.

Images follow the revised design (tracker R-5): there is no report-image route
and no stored image. The builder shows an image block through Evidence's
ordinary preview handle, withholds it when the handle's incident is not the
deck's (REQ-RC-121), and applies the crop and covers to the pixels before
showing them (REQ-RC-122). Only the export Job makes the PDF's pixels: it reads
the evidence file through an Evidence reader port, crops it, fills the covers
with opaque black and encodes a PNG from pixels alone, so covered pixels never
reach the PDF.

Removing `allow_authored_presentation_text` is part of SU-2's one versioned step
for generated reports (tracker R-6): the built-in redaction profiles get new
versions without the member, and stored releases keep the bytes they recorded.
Core 04 pins no built-in profile version or digest, so nothing else here
changes for that step, and SU-7 makes no claim that generated reports keep their
bytes across it.

**What it changes.**

- REQ-04-028: one matrix row names the deck route family: `deployment_admin` is
  not required and is insufficient by itself; membership and the route-family
  roles of Report Composition NLSpec 2.0.0 §6 are required. Core 04 had no
  report-composition rows before.
- REQ-04-032: the release tuple loses `composition_id`, `composition_version` and
  `composition_sha256`.
- REQ-04-046a: the `allow_authored_presentation_text` row and the sentence on
  composition-authored text are removed; reveal maps are release reveal maps
  only.
- REQ-04-046b: one sentence makes deck exports resolve fonts only from the same
  pinned local font set; its `Verified by:` line gains AC-680.
- Five new requirements, REQ-04-046d to REQ-04-046h, carry the five rules of
  §4.9 and the drawing frame of §4.4, as mapped below. Their hostile-input
  clauses bind §11.3 to the closed document of Report Composition NLSpec 2.0.0
  §7, the diagram counts of its §9 Table 9-A and the limits of its §13; they add
  no limit of their own.
- REQ-04-158 (Reporting job-progress workload) stops mentioning composition.
- AC-056, AC-104, AC-106, AC-267, AC-268 and AC-542 lose the composition tuple.
  AC-267 now expects a release request that names composition members to fail
  as any undeclared member does (`unknown_field`, which SU-4 keeps).
- Eleven new criteria, AC-680 to AC-690, at the end of §9.3 after SU-3's AC-679.
  The image criteria test the builder's preview and the export PDF.

Counts: five requirements edited (REQ-04-028, REQ-04-032, REQ-04-046a,
REQ-04-046b, REQ-04-158), five added (REQ-04-046d to REQ-04-046h); six criteria
replaced in whole or part (AC-056, AC-104, AC-106, AC-267, AC-268, AC-542),
eleven added (AC-680 to AC-690). No requirement or criterion identifier is
removed. Nothing here states what a deck must say, cite or contain.

| Tracker rule | Who it protects | Requirement | Criteria |
| --- | --- | --- | --- |
| §4.9 row 1: no scripts or network loading; Mermaid `click`, `href`, configuration blocks, remote images and icons refused in diagrams; HTML and Vue shown as plain characters in text and in diagram labels | Everyone who opens the deck | REQ-04-046d | AC-680, AC-681, AC-682, AC-683 |
| §4.4: the builder draws diagrams in a frame that can make no network request | Everyone who opens the deck | REQ-04-046e | AC-684 |
| §4.9 row 2: an image only while Evidence would preview its file; a quarantined file never shows, whether quarantined before or after it was placed | The viewer, and the incident | REQ-04-046f | AC-685 |
| §4.9 row 4: images only from the same incident | Other incidents | REQ-04-046f | AC-686 |
| §4.9 row 3: the original never changes; covers are applied to the pixels in the builder before showing and in the export before storing | The evidence, and the people in it | REQ-04-046g | AC-687, AC-688 |
| §4.9 row 5: a deck is internal | Affected parties | REQ-04-046h | AC-689, AC-690 |

"A quarantined file cannot be put on a slide" (§4.9 row 2) is met by showing:
Report Composition NLSpec 2.0.0 REQ-RC-170 forbids save-time checks on evidence
files, so a block that names such a file saves, is drawn withheld, and fails an
export.

| Tracker §11.3 hostile input | Criterion |
| --- | --- |
| `<script>`, `<img onerror>`, Vue `{{ }}` and Slidev components in every text field, and HTML and Vue in diagram labels | AC-680 |
| Mermaid configuration blocks, `click`, `href`, remote images and icons | AC-681 |
| `img:` on a box, drawn in the builder's frame with the text check turned off | AC-684 |
| A diagram made to hang the browser (refused by size or arrow count) | AC-682 |
| An image with huge dimensions, a wrong type, cut-off data or extra data at the end | AC-688 |
| An evidence ID from another incident on an image block | AC-686 |
| A quarantined file, before and after it is put on a slide | AC-685 |
| Export after losing incident access, or while being removed from it | AC-690 |
| A deck document with repeated members, unknown members or deep nesting | AC-683 (repeated members also by the existing AC-671) |

### Core 04 §2

**Insert in the REQ-04-028 matrix, after the row that begins "Network Flow
Activity routes under":**

> | Report Composition routes under `/api/v1/incidents/{incident_id}/report-compositions` when Snapshot and Reporting is claimed | Not required and insufficient by itself; current incident membership and the route-family roles of Report Composition NLSpec 2.0.0 §6 are required (REQ-04-046h). |

### Core 04 §2.1

**Replacement for the list of REQ-04-032, its trailer unchanged:**

> Each release approval record MUST bind, at minimum, to:
>
> - `snapshot_id`,
> - `template_id`,
> - `template_version`,
> - `redaction_profile_id`,
> - `redaction_profile_version`,
> - `redaction_profile_sha256`,
> - `output_kind`,
> - `output_options`,
> - `release_scope`,
> - `recipient_partition_refs[]`,
> - `graph_projection_refs[]`,
> - `render_admitted_at`,
> - `output_sha256`,
> - `redaction_manifest_sha256`.

### Core 04 §4.2

**Remove this row from the REQ-04-046a control table:**

> | `allow_authored_presentation_text` | `false` | External releases reject composition-authored presentation text unless the selected redaction profile explicitly enables it. |

**Replacement for the "Reveal-map access and retention" row of the REQ-04-046a
control table:**

> | Reveal-map access and retention | Sensitive internal artifact | Release reveal maps require separate sensitive-artifact authorization and parent retention controls. They remain outside ordinary workbook reads, bundle manifests, downloads and incident-portability inventories; full deployment recovery retains and validates them. |

**Remove this sentence from the last paragraph of REQ-04-046a:**

> Composition-authored text uses its explicit permission and redaction rules;
> Reporting MUST NOT invent curation or supporting evidence for that text.

The opening sentence of REQ-04-046a still names the Report Composition NLSpec:
deck exports consume its "Render sandbox" control. Its trailer is unchanged.

**Insert in REQ-04-046b, after the sentence "Templates and release input MUST
NOT override them.":**

> Deck exports of Report Composition NLSpec 2.0.0 §11 MUST resolve fonts under
> the same rule, only from this pinned local font set and font configuration; a
> deck document MUST NOT select or override a font source.

**Replacement for the `Verified by` line of REQ-04-046b:**

> Verified by: AC-031, AC-057, AC-059..AC-062, AC-091, AC-113..AC-115, AC-164..AC-169, AC-680

**Insert after REQ-04-046c, before REQ-04-047:**

> **REQ-04-046d**
> The content of a Report Composition deck MUST NOT run a script or cause a
> network request wherever one of its slides is drawn: in the report builder's
> live view, in presentation, and in the render sandbox of REQ-04-046a that
> makes an export. An image reaches a slide only through Evidence: in the
> builder through an Evidence preview handle (REQ-04-156), and in an export
> through the export Job's read of the evidence file (REQ-04-046f); never
> through an address in deck content.
>
> Deck text is incident-authored content under REQ-04-053 CWE-79. In the deck
> title, slide titles, text blocks, speaker notes, and the words of images,
> badges and marks, HTML, Vue expressions and Slidev components MUST be shown as
> the characters typed and never interpreted. Report Composition NLSpec 2.0.0 §8
> defines the small Markdown subset that is interpreted; a web address in deck
> text is shown as text, not as a link.
>
> In a diagram label, HTML tags and Vue expressions MUST be drawn as the
> characters typed and never interpreted, as in text blocks; Mermaid's `<br>`
> line break stays a line break. A diagram MUST NOT be drawn, and the builder
> MUST show a reason that names the construct, when its Mermaid text holds a
> configuration directive or front matter; `click`, `href`, `call` or another
> link or callback; or an image, an icon or another outside resource, whether
> named by `img`, `icon`, box metadata or `url(` in a style. Report Composition
> NLSpec 2.0.0 Table 9-A names the exact constructs. The refusal
> applies when a diagram is drawn, not when its deck is saved. The render
> sandbox MUST apply the same refusals to the document it receives before it
> draws, so a deck saved without the builder gains nothing. An exported PDF
> holds no script and no link or action that opens an address.
>
> Deck documents and diagram text are hostile input. The server MUST refuse,
> before any change, a deck document that repeats a member, holds a member that
> Report Composition NLSpec 2.0.0 §7 does not define, or nests deeper than §7
> defines. The builder and the render sandbox MUST refuse a diagram by size or
> arrow count rather than draw it: text over the Report Composition NLSpec
> 2.0.0 §13 Mermaid text limit before Mermaid parses it, and a diagram over a
> count of its §9 Table 9-A, such as the boxes and arrows of a flowchart or the
> participants and messages of a sequence, before Mermaid lays it out. Report
> Composition NLSpec 2.0.0 §9 and §13 own those limits.
>
> This requirement and REQ-04-046e to REQ-04-046h are the deck-specific
> security rules. Core 04 states no rule about what a deck says, cites or
> contains.
> Profiles: snapshot_reporting
> Verified by: AC-680, AC-681, AC-682, AC-683
>
> **REQ-04-046e**
> The report builder MUST draw each Mermaid diagram, in its live view and in
> presentation, inside a sandboxed frame whose page can start no network
> request to any origin, the application's included, and can read none of the
> application's cookies, web storage or document. The frame receives a
> diagram's text and returns its drawing by message. The application page MUST
> show only that drawing after the passive SVG conversion of Report Composition
> NLSpec 2.0.0 §9, never the frame's own output. The frame protects against a
> construct that the refusals of REQ-04-046d miss: Mermaid fetches some image
> addresses while it draws, before its output can be checked, and inside the
> frame such a fetch loads nothing. The render sandbox of REQ-04-046a gives an
> export the same protection.
> Profiles: snapshot_reporting
> Verified by: AC-684
>
> **REQ-04-046f**
> An image block names an evidence record (Report Composition NLSpec 2.0.0
> §10). The builder MUST show it only through an Evidence preview handle issued
> under REQ-04-156, so its file is shown exactly while Evidence would preview it
> to the viewer. The export Job MUST read the file through Evidence only while
> Evidence would issue the export's requester a preview handle for it with an
> image preview kind, evaluated when the Job reads it; a decision made earlier,
> such as at admission or when the block was added, MUST NOT authorize that
> read. A file that Evidence would not preview, such as a quarantined one,
> therefore never appears on a slide, whether its quarantine began before or
> after its block was added: the builder draws the block withheld, and an export
> of a deck that uses it fails naming the slide and stores no PDF. Both work
> again once Evidence would preview the file.
>
> An image MUST come only from the deck's own incident. Because a preview handle
> is not scoped to an incident, the builder MUST compare the handle's
> `incident_id` with the deck's incident and withhold the image when they
> differ (Report Composition NLSpec 2.0.0 REQ-RC-121), even though Evidence
> issued the viewer that handle. The export Job MUST treat a record of another
> incident as one that does not exist: the export fails naming the slide, with a
> reason that does not distinguish the other incident's record from an absent
> one, and no PDF holds pixels from another incident's file.
> Profiles: snapshot_reporting
> Verified by: AC-685, AC-686
>
> **REQ-04-046g**
> Showing an image block and exporting a deck MUST NOT change the evidence
> record, its file, or the file's recorded size and SHA-256. Covers are applied
> to the pixels. In the builder's live view and in presentation, the crop and
> covers MUST be applied to the image's pixels before it is shown, and the
> uncovered original MUST NOT be drawn on a slide. Before an export is stored,
> the export Job MUST crop the decoded pixels, fill every covered area with
> opaque black, and encode a new PNG from those pixels alone, carrying no
> metadata, embedded preview or other data of the original file. No covered
> pixel's original value reaches the PDF, and the PDF never holds the original
> file, or the original with a shape drawn over it.
>
> Evidence files are hostile content under REQ-04-053 CWE-434. Before it
> decodes pixels, the export Job MUST read the file's declared dimensions and
> refuse a file over the Report Composition NLSpec 2.0.0 §13 source-image limit.
> It MUST refuse a file whose bytes do not decode completely as an image type
> that §10 supports, whatever its declared media type or filename. A refused
> file fails the export naming the slide.
> Profiles: snapshot_reporting
> Verified by: AC-687, AC-688
>
> **REQ-04-046h**
> A deck is internal to its incident. A deck and its exports are incident data
> under REQ-04-022: only current members of the deck's incident may reach them,
> under the route-family roles of Report Composition NLSpec 2.0.0 §6, and
> `deployment_admin` alone grants nothing. An image block's file is shown under
> Evidence's own authorization (REQ-04-156) and gains no reader from its deck.
>
> No release, approval, publication, redaction profile or recipient partition
> applies to a deck or an export, and no route serves one to anyone other than a
> current member of its incident. Sharing a deck outside the organization
> requires its own adopted design.
>
> An export Job MUST re-derive its requester's authority under REQ-04-023
> before it reads the deck and again before it stores the PDF. A requester who
> no longer holds that authority receives no PDF.
> Profiles: snapshot_reporting
> Verified by: AC-689, AC-690

### Core 04 §9 (REQ-04-158, Reporting job-progress workload)

**Replacement for the sentence that begins "Do not request graphs":**

> Do not request graphs, external recipients, PNG or PPTX.

### Core 04 §9.1A

**Replacement for the sentence of AC-542 that begins "Behavioral evidence
proves incident isolation":**

> Behavioral evidence proves incident isolation, null-safe active-link identity,
> and rejection and rollback of bypass-loaded orphans, of change sets without
> `history_order`, and of incidents whose history-order allocator is absent or
> below their greatest restored order, even when catalog constraints remain
> marked valid.

### Core 04 §9.3

**Replacement for the second sentence of AC-056:**

> The binding includes the original release identity and admission instant,
> immutable snapshot capture, exact Reference Pack set, template and redaction
> policy, graph inputs, and output options.

**Replacement for AC-267, its `Claim` line unchanged:**

> - **AC-267**: `POST /api/v1/releases` requires exact `snapshot_id`, `template_id`, `template_version`, `output_kind`, and `client_txn_id`; both redaction-profile selector members are required for external releases and may be omitted together only for internal scopes, which materialize the exact current internal profile; partial, null or empty selector tuples reject; render admission fixes `render_admitted_at` and retains the immutable recipe and authored policy, while cancelable preparation seals the materialized `redaction_profile_sha256` and export model before rendering; successful release provenance binds those original values, and failure before preparation never fabricates a release or model digest; the only allowed `output_kind` values are `slidev` and `mermaid`; omitting `release_scope`, `recipient_partition_refs[]`, `output_options`, and `graph_projection_refs[]` materializes the declared defaults; explicit `null` fails; a request that supplies `composition_id`, `composition_version` or `composition_sha256` fails with `400 error.code='invalid_release_request'` and `reason_code='unknown_field'` and creates no Job; the only allowed `release_scope` values are `internal_draft`, `internal_review`, and `external_release`; non-empty recipient partitions are valid only for `external_release`; `graph_projection_refs[]` sorts by `graph_view_id`; omission and explicit defaults compare equal for idempotency and replay; requests using `latest`, `current`, or missing required version selectors fail closed with `400 error.code='invalid_release_request'`; render starts as a `202` common job rather than a blocking route; and on success the terminal job summary uses `result_summary.code='release_created'` and exactly one `resource_refs[]` item `{ kind='release', id=<release_id>, route='/api/v1/releases/{release_id}' }`, with the durable `release resource` always serializing the materialized release tuple fields.

**Replacement for AC-268, its `Claim` line unchanged:**

> - **AC-268**: `GET /api/v1/releases/{release_id}` returns exactly the durable `release resource` members including `recipient_partition_refs`, `output_options`, `graph_projection_refs`, `render_admitted_at`, `redaction_profile_sha256`, `output_media_type`, `redaction_manifest_sha256`, and `render_failed_reason_code`, and no composition member; nullable timestamps, invalidation reason, and render failure reason serialize as JSON `null` when unset; output and manifest fields are non-null except on `render_failed` releases; rendered release resources use only current-profile closed-vocabulary `output_kind`, current-profile closed-vocabulary `release_scope`, and only `pending_approval`, `approved`, `invalidated`, `published`, and `render_failed` as `release_state`; `internal_draft` candidates become `approved` immediately on successful render; `approve`, `publish`, and `invalidate` each require `client_txn_id`, reject pagination members, and enforce their declared legal state transitions without introducing `queued`, `running`, or `rendering` into `release_state`; `publish` and `invalidate` additionally require current incident `admin` role; and the durable release resource never inlines approval records, full redaction manifests, rendered bytes, or worker-phase status.

**New criteria, after AC-679, which SU-3 places after AC-307 at the end of
§9.3; each carries its `Claim` line:**

> - **AC-680**: With `snapshot_reporting` claimed, a deck whose title, slide
>   titles, text blocks, speaker notes, image `alt`, `caption` and `badge`, the
>   contents of `:badge`, `:swatch` and `:seg` items, and the labels of marks on
>   diagrams and images each hold `<script>`, `<img src=x onerror=...>`, a
>   `javascript:` address, a Vue `{{ }}` expression and a Slidev component tag
>   shows each as the characters typed in the builder's live view, in
>   presentation, and in an exported PDF; no script runs, no expression is
>   evaluated, no component mounts, no request is made to an address taken from
>   the deck, and the PDF holds no script and no link or action that opens an
>   address. For each diagram type Report Composition NLSpec 2.0.0 §9 allows,
>   a diagram whose box, arrow and other labels hold HTML tags, including
>   `<script>` and `<img src=x onerror=...>`, and a Vue `{{ }}` expression is
>   drawn, with each label shown as the characters typed, in the builder's live
>   view, in presentation and in an exported PDF, with the same results; a
>   `<br>` in a label draws a line break. Every font embedded in that PDF comes
>   from the pinned local font set of REQ-04-046b, and the export requests no
>   font.
>   - Claim: `snapshot_reporting`
> - **AC-681**: For each diagram type Report Composition NLSpec 2.0.0 §9 allows
>   and each construct that type accepts, a diagram whose Mermaid text holds a
>   `%%{init}%%` directive, front matter, `click`, `href`, `call`, a sequence
>   `link` or `links` line, an `img` or `icon` member or other box metadata naming an image, an
>   icon or an address, or `url(` in `classDef`, `style` or `linkStyle` is
>   refused when drawn: the live view and presentation show a reason that names
>   the construct and draw nothing from that text, and an export of a deck
>   holding it, including a deck saved through the route without the builder,
>   fails naming the slide and stores no PDF. Saving that deck is not refused
>   for the construct.
>   - Claim: `snapshot_reporting`
> - **AC-682**: A diagram one byte over the Report Composition NLSpec 2.0.0 §13
>   Mermaid text limit is refused in the builder and in the render sandbox
>   before Mermaid parses it; a diagram one over any count of Report
>   Composition NLSpec 2.0.0 Table 9-A, among them a flowchart one box and one
>   arrow over its counts and a sequence one participant and one message over
>   its counts, is refused before Mermaid lays it out. Each shows its reason in
>   the builder, and an export of a deck holding it fails naming the slide
>   without a PDF. A diagram exactly at each limit is not refused for its size
>   or count.
>   - Claim: `snapshot_reporting`
> - **AC-683**: A create or save whose deck document repeats a member at any
>   depth, holds a member that Report Composition NLSpec 2.0.0 §7 does not
>   define at that place, or nests arrays or objects deeper than §7 defines, up
>   to thousands of levels within the Core 01 REQ-01-716 body bound, is refused;
>   the deck's title, stored document, draft version and exports are unchanged,
>   and no change is announced.
>   - Claim: `snapshot_reporting`
> - **AC-684**: In the builder's live view and in presentation, with the text
>   refusals of REQ-04-046d turned off for the test, a flowchart whose box
>   carries `img:` with an address on a test server, and a diagram that names
>   an icon, start no network request from the diagram frame to any origin, the
>   application's included; script in the frame cannot read the application's
>   cookies, web storage or document; and the application page holds only
>   converted SVG, with no element or attribute outside the Report Composition
>   NLSpec 2.0.0 §9 deck list.
>   - Claim: `snapshot_reporting`
> - **AC-685**: An image block that names an evidence file quarantined before
>   the block was added, and one whose file's quarantine begins after the slide
>   was made, each show as withheld in the builder, with Evidence's reason and
>   no pixel of the file, because Evidence refuses a preview handle; an export
>   of a deck holding either, including one admitted before the quarantine began
>   whose Job reads the file during it, fails naming the slide and stores no
>   PDF; when the quarantine ends, the builder shows the image and the export
>   succeeds. The same holds while the evidence record is deleted, while its
>   blob is missing, pending, failed or inconsistent, and for a file that
>   Evidence would not preview as an image for its size or kind.
>   - Claim: `snapshot_reporting`
> - **AC-686**: For a caller who is a current member of incidents A and B, a
>   deck in A whose image block names an evidence record of B shows the block
>   withheld in the builder, with no pixel of B's file, although Evidence issues
>   that caller a preview handle for it whose `incident_id` is B; an export of
>   the deck fails naming the slide, with the reason given for an evidence
>   record that does not exist, and no byte or pixel of B's file reaches any
>   PDF. A member of A alone gets the same results.
>   - Claim: `snapshot_reporting`
> - **AC-687**: Showing an image block with a crop and covers in the builder,
>   presenting it, and exporting a deck that uses it leave the evidence record,
>   its row version, and its file's bytes, size and recorded SHA-256 unchanged.
>   In the builder's live view and in presentation, no pixel under a cover shows
>   the original's value and no element of the slide draws the uncovered
>   original. For a source PNG and a source JPEG that carry location and author
>   metadata and an embedded thumbnail, the exported PDF holds the image as a
>   PNG encoded from the cropped pixels with every covered pixel opaque black;
>   no covered pixel's original value, no metadata, no thumbnail and no copy of
>   the original file can be found in the PDF, and the PDF holds no shape drawn
>   over the original.
>   - Claim: `snapshot_reporting`
> - **AC-688**: An export of a deck whose image block names an evidence file
>   whose header claims 100,000 by 100,000 pixels fails naming the slide before
>   decoding, raising server memory by less than 10 MiB; an export fails the
>   same way for a file whose bytes are not an image type that Report
>   Composition NLSpec 2.0.0 §10 supports, whatever its declared media type or
>   filename, and for a file whose image data is cut off; for a file with data
>   after the end of its image, the PDF holds an image made from the decoded
>   pixels alone, without that data.
>   - Claim: `snapshot_reporting`
> - **AC-689**: With `snapshot_reporting` claimed, every route under
>   `/api/v1/incidents/{incident_id}/report-compositions` gives a caller without
>   current membership in the incident, a deployment administrator included, the
>   answer given for an incident that does not exist; with the minimum roles of
>   Report Composition NLSpec 2.0.0 Table 6-A, a current `viewer` can list and
>   read decks and list and download exports, and is refused without effect
>   when creating, saving, retiring or exporting a deck or deleting an export,
>   which `editor`, `reviewer` and `admin` can each do; and no release, approval
>   or publication route accepts or returns a deck or export identifier.
>   - Claim: `snapshot_reporting`
> - **AC-690**: An export whose requester loses membership in the deck's
>   incident, or is demoted below `editor`, after the export is admitted and
>   before its Job reads the deck, and one whose requester loses it after the Job
>   reads the deck and before it stores the PDF, each end without a PDF, and no
>   PDF of either can be downloaded; an export of the same deck by an unaffected
>   requester finishes.
>   - Claim: `snapshot_reporting`

### Core 04 §9.9.0

**Replacement for the first clause of AC-104, through `output_sha256`:**

> - **AC-104**: Rendering a report or presentation artifact creates a release
>   record bound to one immutable release tuple, including materialized
>   `output_options`, canonical `recipient_partition_refs[]`, canonical
>   `graph_projection_refs[]`, `render_admitted_at`,
>   `redaction_profile_sha256`, `redaction_manifest_sha256`, and
>   `output_sha256`;

The rest of AC-104, from "the record starts in `pending_approval`", is
unchanged.

**Replacement for the first sentence of AC-106:**

> - **AC-106**: Rendering a superseding artifact for the same logical output
>   slot with a different bound tuple, different graph projection binding,
>   different `redaction_profile_sha256`, different `redaction_manifest_sha256`,
>   or different `output_sha256` creates a distinct candidate and invalidates the
>   prior current artifact rather than inheriting its approval or publication
>   state.

### Removed identifiers (SU-7)

None. No requirement or criterion identifier is removed or renumbered; REQ-04-046a,
REQ-04-032 and the six changed criteria keep their numbers.

Names removed from Core 04:

- the redaction-profile control `allow_authored_presentation_text`
  (REQ-04-046a table);
- the release tuple members `composition_id`, `composition_version` and
  `composition_sha256` (REQ-04-032, AC-268), and "composition tuple" in AC-056,
  AC-104, AC-106 and AC-542; AC-267 names the three members only to expect
  their refusal;
- "preview reveal maps" (REQ-04-046a table);
- the sentence on composition-authored text (REQ-04-046a);
- "composition" in the REQ-04-158 workload.

### Citations elsewhere (SU-7)

Searched in `docs/` without `docs/archive` and `docs/handoffs`. Each is changed by
the unit named, not by SU-7.

- `allow_authored_presentation_text`: `docs/report-composition-nlspec.md:625`
  (SU-1); `docs/reporting-subsystem-nlspec.md:68`, `:178`, `:2102` (Table 13-A,
  view schema `cartulary.reporting_redaction_profile_view.v2`), `:2166`
  (REQ-RPT-062e), `:3144` and `:4830` (`RPT-FIX-062`) (SU-2, with the R-6 profile
  and schema versions).
- Release composition tuple:
  `docs/spec/01_architecture_storage_and_view_contracts.md:420` (REQ-01-661:
  "A Reporting release composition binding is either entirely absent or has a
  non-null identity, version and digest"), `:4959` to `:4965` (composition
  reason codes), `:14084`, `:14095` (Table 17.3-B `release` row), `:14100`,
  `:14150`, `:14188` to `:14190` and `:14210` (SU-4);
  `docs/reporting-subsystem-nlspec.md:67`, `:167`, `:196`, `:802`, `:804`,
  `:846`, `:860`, `:1817`, `:1880`, `:3066`, `:4664`, `:4667`, `:4828`,
  `:4908` and `:5028` (SU-2); `docs/report-composition-nlspec.md:200`
  (REQ-RC-025, SU-1); `docs/domain.md:327` and `:328` (SU-10).
- Preview reveal maps: `docs/reporting-subsystem-nlspec.md:2361` ("release and
  preview bundle members", SU-2).
- Trailers that name the changed criteria keep working, because no identifier
  is removed: Core 01 `:444`, `:8787`, `:8806`, `:8815`, `:8822`, `:8847`,
  `:8876`, `:8881`, `:14074`, `:14163`, `:14219`; Core 02 `:1837` to `:2023`;
  `docs/testing-harness-nlspec.md:2288`.

### Projections and what adoption does not do (SU-7)

Adoption changes the Core 04 text above only. Later phases update the typed
projections through Make:

- `contracts/security/threat-model.v1.json`: drop the `validate` route and add
  the threats of REQ-04-046d to REQ-04-046h and tracker §11.3; REQ-04-050
  already requires this before a release that adds a report surface. Two
  existing entries need care in Phase 6: line 492 states "No
  `dangerouslySetInnerHTML`, `innerHTML`, `insertAdjacentHTML`, `eval` or
  `srcdoc` in `apps/web/src`", which the drawing frame and the insertion of
  converted SVG must respect or change with evidence; line 4218 lists
  "Expensive report or preview jobs", and preview jobs go.
- Redaction profiles (Phase 3, SU-2's R-6 step): the member in
  `internal/modules/reporting/redaction.go:77`,
  `internal/modules/reporting/redaction_profile_view.go:29` and `:90`, its use
  in `internal/modules/reporting/composition_render_input.go:84`, and Reporting
  Table 13-A. The profile digest is taken over canonical JSON that holds this
  member (`ValidateRedactionProfile`), so the built-in profiles get new versions
  and digests; stored releases keep the ones they recorded.
- `contracts/openapi-source/owners/module.reporting`: the release request and
  resource lose the composition members, recorded in the 2.0.0 change set
  (BW-3.6).
- Migration 00054 drops the composition columns of `reporting_releases` and
  `reporting_releases_composition_tuple_ck`;
  `internal/modules/database_migrations/baseline_integrity_test.go:101` to
  `:106`, which proves that constraint for AC-542, changes with it.
- `contracts/reporting/render-failure-record.v1.schema.json` and the Core 01
  composition reason codes (SU-2, SU-4).
- The Evidence reader port that hands the export Job a checked file (SU-9), and
  the export Job's image step (Phase 5), carry REQ-04-046f and REQ-04-046g; the
  export renderer's font configuration carries the REQ-04-046b sentence.
- Test rows for AC-680 to AC-690 in `contracts/verification/` and
  `tools/test_families/` (Phases 4 to 6). Each security test is proven once to
  fail when its protection is removed (tracker §11.1).
- Appendix F §F.4 to §F.6 are regenerated by `make lint-markdown`, not edited by
  hand. Adoption records go in Appendix J (§J.1 paragraph, §J.2 row).

Adoption does not authorize migrations 00054 to 00056 (tracker Q2), change any
contract or code, or adopt SU-1, SU-2, SU-4 or SU-9, which own the deck
document, the Reporting side, the Core 01 routes and the Evidence reader these
requirements cite.

## Open points (SU-6 and SU-7)

### Settled

1. Redaction profile digests: SU-2 takes the R-6 versioned step; SU-7 makes no
   byte-identity claim (Why, Projections).
2. Diagram counts: Report Composition NLSpec 2.0.0 Table 9-A bounds boxes,
   arrows, participants, messages, tasks, events and states; REQ-04-046d and
   AC-682 keep "size or arrow count" and cite §9 and §13.
3. Same-incident check in the builder: REQ-04-046f cites REQ-RC-121.
4. Criteria placement: AC-680 to AC-690 follow AC-679 at the end of §9.3, each
   with a `Claim` line.
5. Workspace timing: SU-4's Phase 6 part carries the Core 01 REQ-01-544
   sentence, adopted with SU-6 Part B.
6. Roles: REQ-04-046h and the REQ-04-028 row cite Report Composition NLSpec
   2.0.0 §6; AC-689 tests the Table 6-A minimum roles.
7. One statement of the fixed rules: Report Composition Table 14-A points to
   REQ-04-046d to REQ-04-046h.
8. Composition members on a release request: SU-4 removes them from the
   request contract, so the existing `unknown_field` reason applies; AC-267
   names it.
9. Fonts for deck exports: REQ-04-046b gains one sentence; AC-680 checks it.
10. Closed incidents: Report Composition REQ-RC-020a lets deck work continue;
    REQ-03-287a says closing does not by itself disable it and cites §5.
11. Hostile-input clauses stay in REQ-04-046d and REQ-04-046g, citing the SU-1
    limits.
12. Tracker text from the dropped image design: corrected by R-5.
13. HTML and Vue in diagram labels: drawn as the characters typed, as in text
    blocks, with Mermaid's `<br>` kept as a line break; Report Composition
    Table 9-A gains no row. REQ-04-046d says so, AC-680 tests the labels, and
    AC-681 no longer lists them. Tracker §4.9 row 1 needs the same wording.
14. Resource kind: neither SU-6 nor SU-7 names a resource kind; deck
    invalidation uses `report_composition` (SU-4, SU-8).

### Open

None.

## SU-8. Core 00 and Extensions: snapshot_reporting major 3

Four parts with different timing.

- The Extensions part for SU-3, adopted with SU-3 (Phase 2): contract major `2`
  for the new route family `/api/v1/incidents/{incident_id}/releases`.
- Part (a), needed by Phase 3: contract major `3`, the Job kinds and the deck
  invalidation stream.
- Part (b), adopted when the Phase 6 screen ships (tracker §5.3), with SU-6
  Part B and the Phase 6 part of SU-4: workspace `report_builder`.
- Part (c), adopted with part (a): two adopted documents outside Core that name
  what this build adds or removes, and that no other unit owns.

**Why.** Extensions Table 14-B makes a new unreserved route family a contract
major increment, so SU-3's incident release list takes major `2` on its own. The
deck model then removes the composition preview Job, the release composition
tuple and the composition `versions`, `validate` and `preview` routes, and adds
an export Job and a deck invalidation stream (S-12); a removed route,
contribution or required Job result is another major increment, `3`. Core 00
REQ-00-065 is the sole authority for the current major, and Extensions Table 6-A
summarizes it. Images get no route of their own: the builder shows them through
Evidence's ordinary preview handle, and the export Job makes the pixels (SU-1
§10, SU-9). The workspace waits for its screen so that no build advertises an
empty workspace. The OpenTelemetry error-class table must map the new public
code, and the Reference Pack gate table names the removed composition preview.

**What it changes.**

- SU-3 part: the Core 00 REQ-00-065 row and Extensions Table 6-A name major
  `2` with SU-3's route families; Extensions version `0.14.12`.
- (a) Core 00 §4.2: the profile summary line and the adoption sentence name
  decks; the REQ-00-065 row moves to major `3`. Core 00 lists no document
  version for Reporting or Report Composition, so no version entry changes;
  adoption records go to Appendix J. Extensions: version `0.14.13` and the Table
  6-A major. The deck resource kind is `snapshot_reporting.report_composition`,
  which the Table 4-B grammar admits unchanged. Neither Core 00
  nor Extensions lists Snapshot and Reporting Job kinds; the version paragraph
  names the change, and SU-1, SU-2 and SU-4 change the lists. Extensions keeps no
  per-profile contribution list (EXT-REQ-032), so the owner declaration of the
  resource kind and its `websocket_invalidation` contribution is Report
  Composition NLSpec 2.0.0 REQ-RC-140, whose replacement text is below for the
  coordinator to apply to the SU-1 draft, as Network Flow declares its own in
  NF-REQ-185.
- (b) Report Composition `2.1.0` declares the `incident_workspace` contribution
  for `report_builder`: Table 14-B makes a new additive workspace a minor of the
  profile owner's document (Table 14-A) and keeps the contract major. Extensions
  `0.14.14`, a coordinated patch: Table 6-A workspace keys, EXT-REQ-211 and
  EXT-AC-156 name `report_builder`. A separate correction in
  EXT-REQ-211 makes the Network Flow major `11`, as in Table 6-A, Core 00 and
  `contracts/extensions/fragments/core00.recognition.json`.
- (c) OpenTelemetry OTEL-REQ-142 maps `composition_export_failed` to
  `policy_rejected`. This build removes no public error code (SU-4 removes only
  reason codes), so no row is removed. Reference Pack becomes `0.7.1`: RP-GATE-006,
  its Table 4-B dependency row and one qualification sentence drop Report
  Composition, and the two Core 00 lines that name `0.7.0` follow.

No requirement or acceptance-criterion identifier is added or removed.

### Core 00 and Extensions part for SU-3 (Phase 2)

Moved into SU-3 (section "Core 00 and Extensions (SU-3)"), which is adopted
first.

### Part (a). Core 00 §4.2

**Replacement for the Snapshot and Reporting line of the profile list, which
begins "- **Snapshot and Reporting Extension Profile**":**

> - **Snapshot and Reporting Extension Profile** for immutable incident snapshots, self-contained report or presentation outputs, and slide decks that analysts build and export as PDFs.

**Replacement for the `snapshot_reporting` row of the REQ-00-065 table:**

> | `snapshot_reporting` | `true` | `3` | adopted Reporting and Report Composition owner documents | `[]` |

**Replacement for the first sentence of the paragraph that begins "For the
Snapshot and Reporting Extension Profile, Core 00 adopts":**

> For the Snapshot and Reporting Extension Profile, Core 00 adopts `docs/reporting-subsystem-nlspec.md` as the Reporting render/export authority and `docs/report-composition-nlspec.md` as the authority for decks (report compositions) and their exports when those documents are marked adopted/current by the repository document-status process.

### Part (a). Extensions §1 and Table 6-A

**Replacement for the front-matter line `document_version: 0.14.12`:**

> document_version: 0.14.13

**Insert before the paragraph that begins "Version `0.14.12` is
adopted/current":**

> Version `0.14.13` is adopted/current by the maintainer's adoption of report builder unit SU-8 part (a), recorded in Appendix J. It is a coordinated patch: Table 6-A names `snapshot_reporting` contract major `3`. That major removes Job kind `snapshot_reporting.composition_preview_v4`, the release composition tuple, and the composition `versions`, `validate` and `preview` routes, and adds Job kind `snapshot_reporting.composition_export_v1`, the deck resource kind `snapshot_reporting.report_composition` and its `websocket_invalidation` contribution (Report Composition NLSpec 2.0.0 REQ-RC-140). It adds no route family. Extensions contract major 2 and every Extensions schema and algorithm are unchanged. The generated registry, owner-fragment, client-support and integrity artifacts change because the Snapshot and Reporting descriptor changes.

**Replacement for the opening words of the paragraph that begins "Version
`0.14.12` is adopted/current.":**

> Version `0.14.12` was adopted.

**Replacement for the `snapshot_reporting` row of Table 6-A:**

> | `snapshot_reporting` | `true` | `3` | `snapshot_reporting.claimed` | `/api/v1/incidents/{incident_id}/releases`; `/api/v1/incidents/{incident_id}/report-compositions`; `/api/v1/incidents/{incident_id}/retained-report-artifacts`; `/api/v1/releases`; `/api/v1/snapshots` | `[]` | none |

### Part (a). Report Composition NLSpec 2.0.0, REQ-RC-140

The deck's invalidation declaration is REQ-RC-140 of the SU-1 draft, adopted
with SU-1; Network Flow declares its own the same way in NF-REQ-185.

### Part (b). Report Composition NLSpec 2.1.0 (Phase 6)

**Replacement for the front-matter line `document_version: 2.0.0`:**

> document_version: 2.1.0

**Insert after the §1 sentence that ends "no 1.x document, version, preview or
route is carried forward.":**

> Version 2.1.0 adds the `report_builder` incident workspace (REQ-RC-140), a
> document minor under Extensions Table 14-B that keeps contract major `3`.

**Replacement for the last sentence of REQ-RC-140, which begins "The profile
declares exactly one":**

> The profile declares exactly one `extension_resource_kind` contribution,
> `snapshot_reporting.report_composition_resource`, for that resource kind, one
> `websocket_invalidation` contribution,
> `snapshot_reporting.websocket_invalidation`, covering it, and one
> `incident_workspace` contribution for workspace `report_builder`.

### Part (b). Extensions §1, Table 6-A, §18 and §28 (Phase 6)

**Replacement for the front-matter line `document_version: 0.14.13`:**

> document_version: 0.14.14

**Insert before the paragraph that begins "Version `0.14.13` is
adopted/current":**

> Version `0.14.14` is adopted/current by the maintainer's adoption of report builder unit SU-8 part (b), recorded in Appendix J. It is a coordinated patch: Table 6-A, EXT-REQ-211 and EXT-AC-156 name workspace `report_builder` for `snapshot_reporting`, which Core 03 REQ-03-011A and Report Composition NLSpec 2.1.0 REQ-RC-140 declare. Under Table 14-B a new additive workspace is a minor of the profile owner's document and keeps the contract major, so `snapshot_reporting` stays at major `3`. A separate correction in the same version makes EXT-REQ-211 name Network Flow contract major `11`, the major of Table 6-A, Core 00 and the authored owner fragments; it said `10`. Extensions contract major 2 and every Extensions schema and algorithm are unchanged. The generated registry, owner-fragment, client-support and integrity artifacts change because the Snapshot and Reporting descriptor gains a workspace.

**Replacement for the opening words "Version `0.14.13` is adopted/current" of
the paragraph that continues "by the maintainer's adoption of report builder unit
SU-8 part (a)":**

> Version `0.14.13` was adopted

**Replacement for the Workspace keys cell of the `snapshot_reporting` row of
Table 6-A:**

> `["report_builder"]`

**Replacement for the last sentence of the second paragraph of EXT-REQ-211,
"The required Network Flow row MUST select contract major `10` and workspace
`network_analysis` exactly." The `11` is the separate drift correction; the
second sentence is the workspace change:**

> The required Network Flow row MUST select contract major `11` and workspace `network_analysis` exactly. The required Snapshot and Reporting row MUST select contract major `3` and workspace `report_builder` exactly.

**Replacement for the EXT-AC-156 row:**

> | `EXT-AC-156` | The standard client registry covers every claimable workspace profile including the current Network Flow major adopted by NF-REQ-006a and workspace `network_analysis` and Snapshot and Reporting major `3` and workspace `report_builder`, and linearized reservation, stale/current generation, concurrency, rollover, authorization loss, and Base identity preservation are exact. |

### Part (c). Core 00 §4.2

**Replacement for the `reference_pack` row of the REQ-00-065 table:**

> | `reference_pack` | `true` | `4` | Reference Pack owner sections in Core 01, specialized by the coordinated Reference Pack NLSpec, version `0.7.1` | `[]` |

**Replacement for the second sentence of the paragraph that begins "The
subsystem boundary in `docs/reference-pack-subsystem-nlspec.md` owns format":**

> The subsystem NLSpec is adopted/current at 0.7.1 within those boundaries; 0.6.0, 0.7.0 and 0.7.1 amend the 0.5.0 generic cutover without changing the major.

### Part (c). OpenTelemetry Instrumentation NLSpec §8.5.1

**Replacement for the `policy_rejected` row of the OTEL-REQ-142 table:**

> | `policy_rejected` | `blob_create_rejected`, `evidence_attach_rejected`, `import_source_unsupported`, `import_source_rejected`, `release_render_failed`, `composition_export_failed`, `reference_pack_verification_failed`, `evidence_blob_verification_failed`, `incident_bundle_export_rejected`, `incident_bundle_import_rejected`, `object_upload_rejected` |

### Part (c). Reference Pack Subsystem NLSpec

**Replacement for the front-matter line `document_version: 0.7.0`:**

> document_version: 0.7.1

**Insert after the §1 paragraph that begins "Version 0.7.0, adopted
2026-12-06":**

> Version 0.7.1, adopted by the maintainer's adoption of report builder unit
> SU-8 part (c), recorded in Appendix J, is an editorial correction and nothing
> else. Report Composition 2.0.0 admits no preview, so RP-GATE-006 and the §13.4
> qualification sentence name Reporting only, and Table 4-B drops the Report
> Composition row. Contract major 4, pack contract v3, canonical bytes,
> identities, request and result shapes, public errors and every consumer answer
> are unchanged, which is why RP-REQ-019 permits a patch version.

**Replacement for the `RP-GATE-006` row of Table 1-A:**

> | `RP-GATE-006` | Reporting Subsystem NLSpec | Reporting binds every pack-sensitive derivation to the snapshot's exact `reference_pack_set_id`. |

**Remove the row of Table 4-B that begins "| Report Composition Subsystem
NLSpec | Exact admitted preview identity and time |".**

**Replacement for the words "Reporting/Composition" in the §13.4 qualification
paragraph that begins "Qualification MUST include independent canonical/trust
vectors":**

> Reporting

### Removed identifiers (SU-8)

- Job kind `snapshot_reporting.composition_preview_v4` (named only in the
  Extensions version paragraph here; its listings are SU-1, SU-2 and SU-4).
- Reference Pack Table 4-B dependency row "Report Composition Subsystem NLSpec".

Added: contract majors `2` (SU-3 part) and `3` (part a); Job kind
`snapshot_reporting.composition_export_v1` (named here); resource kind
`snapshot_reporting.report_composition`; contributions
`snapshot_reporting.report_composition_resource` and
`snapshot_reporting.websocket_invalidation`; owner reasons `created`, `saved` and
`exports_changed`; workspace `report_builder` (part b); OTel class mapping for
`composition_export_failed`; Reference Pack `0.7.1`.

### Citations elsewhere (SU-8)

- Core 01 REQ-01-252A and REQ-01-267A (SU-4): REQ-01-252A's Profiles line gains
  `snapshot_reporting`, and the coordinator adds
  `snapshot_reporting.report_composition` to REQ-01-267A's owner list.
- Core 01 REQ-01-544 workspace mapping (SU-4, Phase 6 part):
  `snapshot_reporting -> ["report_builder"]`.
- Core 03 REQ-03-011A (SU-6 Part B) declares `report_builder` and cites "the
  `snapshot_reporting` major of Extensions Table 6-A"; part (b) is adopted with
  it.
- SU-3's own "Extensions Table 6-A" instruction is replaced by the SU-3 part
  above.
- Job kind listings: Reporting NLSpec lines 232 to 241 (SU-2), Report
  Composition NLSpec REQ-RC-076a (SU-1), Core 01 Table 17.1-A and the Core 01
  sentence "Snapshot/Reporting owns its job and worker facts in the adopted
  Reporting NLSpec" (SU-4).
- Core 01 §3.3.6.1 registers `composition_export_failed` (SU-4); part (c) gives
  its class.
- Appendix J §J.1 and §J.2 record the Reference Pack `0.7.1` adoption with
  part (c).

### Projections and what adoption does not do (SU-8)

Adoption changes the documents above only. Phase 3 then updates through Make:
`contracts/extensions/fragments/core00.recognition.json` (`contract_major` 3);
`contracts/extensions/fragments/snapshot_reporting.participation.json` (the
`composition_preview_v4` job-kind contract out; the `composition_export_v1`
contract and its worker in, with resource-reference contract
`composition_export` and success code `composition_exported`; the
`extension_resource_kind` and `websocket_invalidation` contributions);
`contracts/extensions/build/client-support.json` (`contract_major` 3 on the
`snapshot_reporting` row); `contracts/errors/index.json` and
`contracts/otel/error_class_registry.json` for `composition_export_failed`; and
`make generate`. Phase 6 adds the `incident_workspace` contribution
`snapshot_reporting.report_builder_workspace`, the
`contracts/extensions/fragments/core01.discovery.json` workspace fact, and
`workspace_keys: ["report_builder"]` in `client-support.json`. Appendix J gains a
§J.1 paragraph and a §J.2 row for each part. Adoption authorizes no migration;
Phase 3's migration 00054 needs its own authorization (tracker Q2). No generated
artifact is changed by hand.

### Open points (SU-8)

1. Settled: the deck resource kind is `snapshot_reporting.report_composition`,
   which Table 4-B admits without change; bare tokens stay legacy-only.
2. Settled: part (b) makes Report Composition 2.1.0, the profile owner's minor,
   and Extensions takes a coordinated patch.
3. **EXT-REQ-086.** It pins the Network Flow discovery item, including its
   workspace keys. No Snapshot and Reporting counterpart is added, because the
   tracker does not ask for one; Table 6-A gives the baseline.

## SU-9. Evidence: image previews for decks

**Why.** A screenshot picker must list only images, but the evidence metadata
route reports whether a file can be previewed, not whether it is an image (G-9).
The builder shows an image block through Evidence's ordinary preview handle, so it
needs nothing new from Evidence. The export Job, a background Job, must read the
image file to make the PDF's pixels; Core 01 REQ-01-452 requires such evidence
processing to run in background Jobs, and no current Evidence rule lets another
owner read a file. Opening or downloading a file writes no custody event today,
and an image in a deck is a derived view of a file its reader can already open
(tracker Q10).

**What it changes.** Two additions in Core 01 and two criteria in Core 04.

- `preview_kind` in each evidence metadata item, from the classifier that
  preview-handle issuance already uses. The values are the three the code
  produces today (`classifyMedia` in `internal/modules/evidence`):
  `image_inline` (PNG, JPEG, GIF, WebP, BMP, TIFF), `pdf_inline` and
  `text_inline`, or null.
- New REQ-01-465a: a server-internal Evidence reader port that only the
  export Job calls. It reads a file only while Evidence would preview it as an
  image (`preview_kind='image_inline'`, not quarantined), only within the same
  incident. It returns a checked file (tracker BR-4.1): the SHA-256 of the bytes
  read must equal the recorded digest, or nothing is returned. It changes
  nothing: no custody event, revision, projection, handle or idempotency effect.
  It does not decide the image type; Report Composition decides that from the
  bytes (SU-1 REQ-RC-123), so Core 02 REQ-02-187 is untouched.
- REQ-01-247 says the reader is not a preview or download.
- AC-691 (Base) and AC-692 (Snapshot and Reporting).

No public route, error code, reason code or role changes. The builder's use of
`POST /api/v1/evidence-records/{record_id}/preview-handle` and its redeem route
changes no Core 01 text; Core 04 §2.0A already permits preview to viewers.

### Core 01 §3.3.5

**Replacement for the success cell of the
`POST /api/v1/incidents/{incident_id}/evidence-metadata` row of Table
3.3.5-A:**

> Ordered current metadata, preview kind and preview eligibility for every requested record

### Core 01 §3.3.8

**Insert at the end of the first paragraph of REQ-01-247 (after "or treat a
`pending` blob slot as attached evidence."):**

> The Evidence image reader of REQ-01-465a is a server-internal read for the Report Composition export Job; it is not a preview or a download and issues no handle.

### Core 01 §7.4.4

**Replacement for the sentence of REQ-01-328a that begins "Items preserve
request order and contain exactly":**

> Items preserve request order and contain exactly
> `record_id`, positive integer `row_version`, nullable `title`, `lifecycle_state`,
> `has_blob`, nullable `upload_state`, nullable `preview_kind`, and
> `preview_eligibility`.

**Insert after the sentence of REQ-01-328a that ends "and otherwise uses the
existing blob-state vocabulary.":**

> Preview kind is the Core 02 §18 `preview_kind` token that
> preview-handle issuance derives from the same blob media metadata under
> REQ-01-461: `image_inline`, `pdf_inline`, or `text_inline`. It is null without
> associated blob metadata and for media that has no inline preview kind. It
> reports the media kind only; lifecycle, upload state, quarantine and size stay
> in `preview_eligibility`, so a quarantined image reports `image_inline` with
> `eligible=false`.

**Replacement for the `Verified by` line of REQ-01-328a:**

> Verified by: AC-045, AC-097, AC-118, AC-124..AC-125, AC-691

### Core 01 §16

**Insert after REQ-01-465 and its example, at the end of §16:**

> **REQ-01-465a — Evidence image reader for deck exports**
> Evidence MUST provide one narrow reader port that application assembly
> supplies only to the Report Composition export Job,
> `snapshot_reporting.composition_export_v1`. The port is not a public route,
> handle, preview, or download, and no browser request reaches it. Its input is
> exactly one `incident_id` and one evidence `record_id`.
>
> At the time of each read, the port MUST apply to that record the same
> metadata, lifecycle, upload-state, quarantine, media-kind and size rules as
> preview-handle issuance under REQ-01-461, and MUST additionally require
> `preview_kind='image_inline'`. When they hold, it MUST read the complete file,
> compute the SHA-256 of the bytes read, and compare it with the blob's recorded
> SHA-256, the `sha256` that preview-handle issuance reports under REQ-01-460.
> Only when the two are equal MUST it return the bytes with that `size_bytes`
> and `sha256`; it returns the whole file or nothing. A record that does not
> exist, is deleted, or belongs to another incident MUST yield a not-found result
> that does not reveal the record's incident. Every other refusal MUST yield an
> unavailable result with the §3.3.6.2 `evidence_access_unavailable` reason code
> that preview-handle issuance would return for the record, `unsupported_preview`
> when its preview kind is not `image_inline`, or `blob_missing` when the blob
> has no recorded SHA-256 or the bytes read do not match it. The port does not
> decide the image type: Report Composition decides it from the bytes (Report
> Composition NLSpec 2.0.0 REQ-RC-123).
>
> A read MUST NOT change the evidence record, its linked blob, or its
> `row_version`, and MUST NOT write a custody event, revision, projection,
> handle, or idempotency record. The port authorizes no user: Report Composition
> checks the requester's current access before the read (Report Composition
> NLSpec 2.0.0 REQ-RC-131). Because only the export Job calls the port, making
> deck image pixels from evidence remains background evidence processing under
> REQ-01-452.
> Profiles: snapshot_reporting
> Verified by: AC-692

### Core 04 §9.3

**Insert at the end of §9.3, after AC-307 (and after any criteria other units
place there):**

> - **AC-692**: The Evidence image reader of Core 01 REQ-01-465a returns the whole file, with the `size_bytes` and `sha256` that preview-handle issuance reports, for a live same-incident Evidence record whose available blob has `preview_kind='image_inline'`, is within `limits.previews.max_previewable_payload_bytes`, and whose stored bytes match its recorded SHA-256. It yields not found for a missing, deleted or other-incident record, and unavailable with the preview reason code for a record with no visible blob, a pending, failed or quarantined blob, and a file over the preview size ceiling, with `unsupported_preview` for a PDF or text file, and with `blob_missing` and no bytes when the stored object's bytes were replaced so that their SHA-256 differs from the recorded one. After every read, successful or refused, the record's `row_version`, custody history, revisions and projections are unchanged and no handle exists. No browser-reachable route reaches the reader.
>   - Claim: `snapshot_reporting`

### Core 04 §9.10

**Insert after AC-256:**

> - **AC-691**: Each item of `POST /api/v1/incidents/{incident_id}/evidence-metadata` carries `preview_kind`: `image_inline`, `pdf_inline` or `text_inline` for a linked blob whose media metadata preview-handle issuance classifies so, and `null` for a record without blob metadata and for media with no inline preview kind. `preview_kind` does not depend on lifecycle, upload state, quarantine or size: a quarantined PNG reports `image_inline` with `preview_eligibility.eligible=false`. The route still reads no blob bytes.
>   - Claim: `base`

### Removed identifiers (SU-9)

None.

### Citations elsewhere (SU-9)

- Report Composition NLSpec 2.0.0 draft, Table 1-A and REQ-RC-123: "the
  Evidence reader port of the Evidence operations of Core 01" can cite
  REQ-01-465a by number. SU-1 maps the Evidence reason codes to its
  `image_reason` values; its list has no value named for a digest mismatch
  (`blob_missing`), so SU-1 picks the one it maps to.
- Tracker G-9 fix and BR-4.12: the picker keeps items whose kind is
  `image_inline`.
- SU-11 (§13.2) uses `preview_kind` and `preview_eligibility` for the picker.

### Projections and what adoption does not do (SU-9)

Adoption changes the documents above only. Phase 4 then updates, through Make:
the metadata item schema in
`contracts/openapi-source/owners/module.evidence/openapi.json` (required,
nullable `preview_kind` with the three tokens) and its entry in
`contracts/openapi-releases/2.0.0.change-set.json`; `make generate` for the
assembled OpenAPI and client types; the Evidence metadata query and the reader
port in `internal/modules/evidence`; and the backend-boundary policy entry for
the new cross-owner port supplied by application assembly. Appendix F regenerates
under `make lint-markdown`. Phase 4 needs no migration, and adoption changes no
generated artifact by hand.

### Open points (SU-9)

1. **Mismatch reason.** A digest mismatch or a missing recorded digest uses the
   existing `blob_missing` ("blob content that cannot currently be located or
   opened"), so the §3.3.6.2 registry does not grow. A distinct reason would be a
   new public reason code.

## SU-10. Domain: deck vocabulary

Two parts. The main part is needed by Phase 3; part (b) is adopted with SU-8 part
(b) when the Phase 6 screen ships.

**Why.** `domain.md` defines a report composition as eleven edit operations on a
generated report through semantic anchors, with authored presentation text,
diagram declarations, layouts, frozen versions and a preview. The deck model
removes all of them (S-12, A-1). Analysts build slide decks; "report
composition" stays the technical name in routes, schemas and storage (tracker
§7).

**What it changes.** Deck, slide, block, image block and deck export replace the
twelve composition glossary terms. Every row that names composition authoring,
versions or previews is rewritten, the release tuple reference is dropped from
`composition_id`, `composition_version` is removed, and `export_id` is added. A
new context-map row records that Evidence supplies decks through its preview
and export reader. The Reporting preview sentence goes, because Reporting admits
no preview after SU-2. Part (b) adds the `report_builder` workspace in the same
places as Network Analysis. No acceptance-criterion identifier changes.

### Incident membership and report qualification terminology

**Replacement for the paragraph that begins "Local composition validation
describes authoring validity only.":**

> Deck vocabulary describes presentation content only: saving a deck checks its structure and limits, never what it says or cites. A release has its own identity and qualification workflow. Report Composition owns decks, their exports and the report builder's conformance rules; Reporting owns generated reports, render admission, retained dependencies and output derivation, and its render sandbox policy and toolchain pins also govern deck exports. The current owners are Reporting 2.0.0 and Report Composition 2.0.0. Core 00 §1.2 preserves the historical coordinated adoption of Reporting 1.4.0 and Composition 1.3.0; later adopted amendments govern the current revisions. This vocabulary statement does not independently establish implementation or release conformance.

### §4 Document relationship map

**Replacement for the `Report Composition NLSpec` row:**

> | Report Composition NLSpec | Deck resource lifecycle, the deck document, text, diagrams, image blocks, deck exports, saving and the report builder's conformance boundaries. | Provides extension-profile vocabulary for decks only and MUST NOT redefine reports, templates, workbook artifacts, snapshots, evidence records, or release outputs. |

### §4.1 Cross-spec dependency and delegation matrix

**Replacement for the `Report Composition NLSpec` row:**

> | Report Composition NLSpec | Deck, slide, block, image block, deck export, and report builder vocabulary. | Deck routes, resource lifecycle, the deck document schema, diagram drawing, image handling, the export Job, saving and collaboration, and builder conformance boundaries. | Deck terms are incident-scoped presentation content and MUST NOT be promoted to report, template, workbook artifact, snapshot, evidence, or release-output terms. |

### §5 Resolved terminology decisions

**Replacement for the row that begins "| Report composition versus
report/template/workbook artifact |":**

> | Deck (report composition) versus report/template/workbook artifact | A deck is an incident-scoped slide presentation that an analyst builds and exports as a PDF. It is not a report, template, workbook artifact, snapshot, release, or release output, and it never changes a workbook record or an evidence file. | Treating deck editing as generated-source editing, workbook mutation, evidence mutation, template mutation, snapshot mutation, or release-byte editing. | `docs/report-composition-nlspec.md`; `docs/reporting-subsystem-nlspec.md` |

### §6.2 Alias, deprecated-term, and forbidden-term registry

**Replacement for the `report composition` row:**

> | report composition | Limited | Deck | Technical name of the deck in routes, schemas, storage and code. | Report, report template, workbook artifact, snapshot, release output, live workbook record, generated source file, or user-facing label. | Report Composition NLSpec |

### §8 Canonical identifier vocabulary

**Replacement for the `composition_id` row:**

> | `composition_id` | Incident-scoped deck resource; "report composition" is the deck's technical name. | Report Composition NLSpec deck routes, exports and invalidation events. | Report identity, template identity, workbook artifact identity, snapshot identity, or release output identity. | Report Composition NLSpec | `extension-profile` | `current-extension-when-claimed` |

**Replacement for the `composition_version` row:**

> | `export_id` | One PDF export of a deck, kept with the exact document it was made from. | Report Composition NLSpec export routes and the export Job's `composition_export` resource reference. | Release identity, retained report artifact identity, snapshot identity, or Job identity. | Report Composition NLSpec | `extension-profile` | `current-extension-when-claimed` |

### §10 Bounded contexts

**Replacement for the `Reporting and Snapshots` row:**

> | Reporting and Snapshots | `supporting_context` | Immutable snapshots, export models, release records, redaction profiles, rendered outputs, decks and their exports. | Live workbook write path, workbook artifacts, report templates, snapshots as mutable state, evidence files, or incident-member visibility. | §11 Snapshot, Release, Recipient partition, Deck, Slide, Block, Image block, and Deck export rows; §13.13. | Core 01 for snapshots/reporting; Core 04 for release gates and redaction; Report Composition NLSpec for decks. | Release/authorization disputes resolve through Core 04; deck disputes resolve through the Report Composition NLSpec. | `extension-profile` |

### §10.1 Strategic subdomain classification

**Replacement for the `Reporting and Snapshots` row:**

> | Reporting and Snapshots | `supporting` | Derives output artifacts from incident state and holds analyst-built decks without changing live collaboration. | Keep release vocabulary artifact-scoped and deck vocabulary presentation-scoped. | Export redaction cannot become live workspace authorization, and deck editing cannot become source-record or evidence mutation. |

### §10.2 Strategic context map

**Replacement for the row that begins "| Reporting and Snapshots | Incident
Workspace |":**

> | Reporting and Snapshots | Incident Workspace | `published_language` | snapshot, release, recipient partition, deck. | Core 01/Core 04/Report Composition NLSpec/Reporting Subsystem NLSpec | Snapshot/reporting may derive immutable outputs from incident state, and a deck may copy incident text and show evidence previews. | Release redaction MUST NOT hide live workspace content, and deck editing MUST NOT mutate source records or evidence. | Any change to snapshot, release, redaction, recipient, or deck vocabulary MUST preserve the live-workspace/export boundary or identify a breaking corpus change. |

**Insert after that row:**

> | Evidence | Reporting and Snapshots | `customer_supplier` | evidence record, `preview_kind`, preview eligibility, preview handle, export image reader. | Core 01/Core 04; Report Composition NLSpec | An image block names an evidence record; the builder shows its file through an Evidence preview handle, and the deck export Job reads it through the Evidence image reader. | A deck MUST NOT change an evidence record or file, write a custody event, or show a file Evidence would not preview. | Any change to preview eligibility, preview kinds, or the export image reader MUST be reviewed against image blocks. |

### §10.4 Context stewardship and review triggers

**Replacement for the `Reporting and Snapshots` row:**

> | Reporting and Snapshots | Core 01/Core 04 owner sections, Report Composition NLSpec, and Reporting Subsystem NLSpec. | Any change to snapshot, export model, release, redaction profile, rendered output, recipient-partition vocabulary, or deck vocabulary. |

### §11 Core domain glossary

**Replacement for the twelve rows from `Report composition` through `Report
builder`:**

> | Deck | Incident-scoped slide presentation that an analyst builds from incident material and exports as a PDF. "Report composition" is its technical name in routes, schemas, and storage. | Report, generated report, report template, workbook artifact, snapshot, release, release output, live workbook record, or generated source file. | `composition_id`, `draft_version`, `cartulary.report_composition.v2`, `/report-compositions` | §11 | Report Composition NLSpec | `extension-profile` | `current-extension-when-claimed` |
> | Slide | One page of a deck: a title, speaker notes, and rows of columns that hold blocks. | Workbook row, Base surface, generated report page, release page, or template section. | `slide_id` | §11 | Report Composition NLSpec | `extension-profile` | `current-extension-when-claimed` |
> | Block | One item in a slide column: text, a diagram, or an image. | Workbook record, field, cell, Notes artifact, generated report block, or Graph result. | `block_id` | §11 | Report Composition NLSpec | `extension-profile` | `current-extension-when-claimed` |
> | Image block | Block that shows one evidence record's file with a crop, covers, and marks. The builder shows the file through Evidence's preview; a deck export makes the covered pixels. | Evidence record, object blob, stored image copy, custody event, or downloaded file. | `evidence_record_id` in the block | §11 | Report Composition NLSpec; Core 01 Evidence operations for preview and the export image reader | `extension-profile` | `current-extension-when-claimed` |
> | Deck export | One PDF of a deck, kept with the exact document it was made from. | Release, retained report artifact, snapshot, generated report, approval evidence, or Job. | `export_id`, `snapshot_reporting.composition_export_v1`, `composition_export` | §11 | Report Composition NLSpec | `extension-profile` | `current-extension-when-claimed` |
> | Report builder | Browser surface where analysts build, present, and export decks. | Workbook editor, template editor, report renderer, release approval surface, or owner of generated report bytes. | `/api/v1/incidents/{incident_id}/report-compositions` | §11 | Report Composition NLSpec; Core 01/Core 04 for envelopes and authorization | `extension-profile` | `current-extension-when-claimed` |

### §11.1 Term-to-bounded-context map

**Replacement for the twelve rows from `Report composition` through `Report
builder`:**

> | Deck | Reporting and Snapshots | Extension-profile slide-presentation language. |
> | Slide | Reporting and Snapshots | Extension-profile deck structure language. |
> | Block | Reporting and Snapshots | Extension-profile deck content language. |
> | Image block | Reporting and Snapshots | Extension-profile deck image language. |
> | Deck export | Reporting and Snapshots | Extension-profile deck output language. |
> | Report builder | Reporting and Snapshots | Extension-profile builder UI language. |

### §13.13

**Replacement for the heading:**

> ### 13.13 Snapshots, reports, releases, recipient partitions, and decks

**Replacement for the paragraph under it:**

> Snapshot/report/release and deck terminology applies only when the Snapshot and Reporting Extension Profile is implemented. Snapshots and reports derive from incident state. They do not define live workbook state. Recipient partitions are export-only disclosure boundaries and MUST NOT be described as live workbook authorization, row visibility, field visibility, or saved-view scope. Decks are incident-scoped slide presentations that analysts build from incident material; they MUST NOT be described as reports, templates, workbook artifacts, snapshots, release outputs, live workbook records, or generated source files. A deck never changes a workbook record or an evidence file. An analyst exports a deck as a PDF; decks do not pass through snapshots, redaction profiles, or release approval.

### §14 Defaults and boundary conditions

**Replacement for the `Report composition authoring` row:**

> | Deck editing | Deck lifecycle, the deck document, saving and merging, diagrams, image blocks, and deck exports belong to the Report Composition NLSpec; Reporting supplies only the render sandbox policy and toolchain pins that deck exports use. | Report Composition NLSpec; Reporting Subsystem NLSpec |

### §14.1 Defaults and omitted-case coverage disposition

**Replacement for the `Reporting and Snapshots` row:**

> | Reporting and Snapshots | `extension-only` | Snapshot/report/release and deck terms are current only when the extension profile is claimed. | Core 01/Core 04; Report Composition NLSpec; Reporting Subsystem NLSpec |

### §16 External-system and extension boundaries

**Replacement for the row that begins "| Report templates, report
compositions, and rendered outputs |":**

> | Report templates, decks, and rendered outputs | Snapshot/reporting extension artifacts and analyst-built decks. | Do not treat deck editing or report release state as live workbook approval. |

### §16.1 External anti-corruption map

**Replacement for the row that begins "| Report
template/composition/rendered output |":**

> | Report template/deck/rendered output | Template ID, composition ID, export ID, rendered file path, release bundle. | Snapshot/reporting extension artifact metadata and deck metadata. | Snapshot, release, recipient partition, deck, deck export, rendered output. | Core 01/Core 04/Report Composition NLSpec/Reporting Subsystem NLSpec | Release state MUST NOT become live row approval or saved-view scope, and a deck MUST NOT become a workbook artifact, template, snapshot, or release output. |

### §18.1 Required update triggers

**Replacement for the item "- snapshot/report/release and report-composition
vocabulary;":**

> - snapshot/report/release and deck vocabulary;

### §19 Acceptance criteria

**Replacement for the words "and report composition versus
report/template/workbook artifact" in DOMAIN-AC-TERMS-001:**

> and deck (report composition) versus report/template/workbook artifact

**Replacement for the words "snapshots/releases, and report compositions" in
DOMAIN-AC-WORKFLOW-001:**

> snapshots/releases, and decks

### Part (b) (Phase 6). §6.2

**Insert after the `Network Analysis` row:**

> | Report builder | Limited visible label | Report builder workspace | User-facing extension-workspace label after canonical identity is stated. | Stable identifier, Base built-in tab, system view, saved view, or module identity. | Core 01/Core 03; Report Composition NLSpec |

### Part (b) (Phase 6). §10

**Replacement for the words "Image block, and Deck export rows" in the
`Reporting and Snapshots` row (as the main part sets it):**

> Image block, Deck export, and Report builder workspace rows

### Part (b) (Phase 6). §10.2

**Insert after the row that begins "| Network Flow Analysis | Workbook
Interaction |":**

> | Reporting and Snapshots | Workbook Interaction | `published_language` | extension workspace identity, deck invalidation, current authorization. | Core 01/Core 03; Report Composition NLSpec | A claimed Snapshot and Reporting profile may contribute the report builder without expanding the Base `view_schema_id` registry. | Visible labels, React components, deck titles, and routes MUST NOT define extension resource identity. | Any workspace-identity change MUST preserve the extension/Base surface boundary and owner-defined `sheet_ref` vocabulary. |

### Part (b) (Phase 6). §11 and §11.1

**Replacement for the §11 `Report builder` row:**

> | Report builder workspace | Claimed extension workspace where analysts build, present, and export decks. | Base built-in tab, system view, saved view, `view_schema_id`, full application module, workbook editor, template editor, release approval surface, or identity inferred from the `Report builder` label. | `workspace_key='report_builder'` and the `extension_workspace` `sheet_ref` variant | §11 | Core 01/Core 03; Report Composition NLSpec | `extension-profile` | `current-extension-when-claimed` |

**Replacement for the §11.1 `Report builder` row:**

> | Report builder workspace | Reporting and Snapshots | Current claimed extension-workspace language distinct from the Base surface registry. |

### Part (b) (Phase 6). §19

**Replacement for the words "`system view`, `flow table`, and `Network
Analysis`" in DOMAIN-AC-TWO-AGENT-001:**

> `system view`, `flow table`, `Network Analysis`, and `Report builder`

### Removed identifiers (SU-10)

Glossary and map terms: Report composition (as a glossary term; it stays as an
alias), Report composition resource, Composition draft, Composition version,
Composition operation, Semantic composition anchor, Authored presentation text,
Composition diagram declaration, Composition diagram layout, Composition
preview, Builder boundary. Identifier row `composition_version`. Tokens no
longer named: `cartulary.report_composition.v1`, `composition_op.v1`,
`op_kind`, `section_anchor`, `record_anchor`, `block_anchor`, `diagram_anchor`,
`authored_text.v1`, `text_role`, `composition_diagram_decl.v1`,
`composition_diagram_layout.v1`, `decl_id`, `layout_mode`,
`cartulary.report_composition_preview_source.v1`, `preview_attempt_id`,
`composition_sha256`.

### Citations elsewhere (SU-10)

- Reporting NLSpec line 344 ("`report composition` | Digest-bound
  companion-spec document ...") and its other composition terms (SU-2).
- SU-6's citations of `domain.md` lines 117, 141, 636, 637 and 742 are covered
  here.

### Projections and what adoption does not do (SU-10)

`domain.md` has no typed projection; adoption changes this document only and
needs `make lint-markdown`. It adds no requirement or route.

### Open points (SU-10)

1. **"Report image".** The task named "image (report image)". With the image
   route family dropped, SU-1 defines no report image resource; the term here is
   "Image block". Add a "report image" alias row only if SU-1 brings the term back.
2. **"Deck export".** Used instead of bare "export" to keep it apart from export
   models and Incident Bundle export.
3. **Historical adoption sentence.** The rewritten first paragraph keeps "Core 00
   §1.2 preserves the historical coordinated adoption"; adoption records now live
   in Appendix J. Left as is.

## SU-11. Design: the report builder

Adopted when the Phase 6 screen ships, with SU-8 part (b) and SU-10 part (b).

**Why.** The report builder becomes an incident workspace beside Network
Analysis (BR-6.1), and `design.md` has no direction for it. §16.2 says the design
contract owns no report builder, and §16.3 lists the builder as a future profile.
Cartulary is still not a long-form report editor, but it now has a presentation
builder.

**What it changes.** Version `0.8.0`. §4.1 gains one paragraph that names the
presentation builder and keeps the long-form report editor out. New §13.2 gives
the workspace's direction, after §13.1 in structure and tone, from tracker §4 and
BR-6.1 to BR-6.16, including one contrast rule for the slide theme. §8.5 (the
Escape ladder) and §14.2 (live regions) gain builder rows for the Phase 6
surfaces. §16.2 and §16.3 stop listing the builder as unowned or future and list
what stays out. No token, fixture, or machine projection changes. Phases 7 and 8
(the visual flowchart editor, the "From the incident" panel, marks, covers,
reveal steps and change marks) get their own design unit, SU-12, drafted when
Phase 7 starts.

### Front matter and §1

**Replacement for the front-matter line `version: 0.7.6`:**

> version: 0.8.0

**Insert after the §1 paragraph that begins "Version 0.7.6 adds the
incident-access row" (before "Typed design projections and rendered"):**

> Version 0.8.0 adds the Report builder extension workspace direction as §13.2,
> a presentation-builder paragraph to §4.1, report builder rows to §8.5 and
> §14.2, and report builder rows to §16.2 and §16.3, adopted by the maintainer's
> adoption of report builder unit SU-11, recorded in Appendix J. It changes no
> token, fixture, or machine projection.

### §4.1 Product thesis

**Insert after the paragraph that begins "Non-goal. Cartulary is not a
dashboard":**

> Design contract. Cartulary has one presentation builder, the Report builder extension workspace of §13.2, where analysts build slide decks from incident material. It MUST NOT become the default workbook model or a long-form report editor.

### §8.5 Escape priority ladder

**Replacement for the last row of the ladder, "| 10 | No dismissible layer |
No-op. |":**

> | 10 | Report builder presenting | Leave presenting and return focus to Present. |
> | 11 | Report builder move, resize or crop gesture in progress, by pointer or keyboard | Cancel only that gesture and restore the previous geometry. |
> | 12 | Report builder in-place text, title or notes editor owns focus | Leave the editor, keeping its text, and return focus to the edited block, title or notes region. |
> | 13 | Report builder drawer owns focus | Close the drawer and return focus to the control that opened it, or to the selected block when that control no longer exists. |
> | 14 | No dismissible layer | No-op. |

### §13.2 (new)

**Insert after §13.1, before "## 14. Accessibility contract":**

> ### 13.2 Report builder extension workspace direction
>
> Design contract. This subsection applies only when an owner document exposes a claimed Snapshot and Reporting extension workspace named Report builder. It controls visual and interaction direction for that workspace and does not itself create, require, or claim the extension workspace.
>
> External dependency. Report Composition NLSpec 2.0.0 (`docs/report-composition-nlspec.md`) §§5 to 12 owns decks, the deck document, the slide kit, diagram drawing, image blocks, exports, saving, conflict merging, and the builder's conformance rules. Core 03 REQ-03-011A owns the `report_builder` workspace identity and REQ-03-287a its place in the workbook. Core 04 §2 owns roles. Core 01 REQ-01-328a and §16 own Evidence metadata and preview handles.
>
> Design contract. Report builder MUST use the shared workbook shell, density rhythm, adjacent drawer pattern, typography, iconography, and color tokens defined by this document for every region outside the slide itself. Its entry appears under Extensions in More views (§7.2). The first screen MUST be the deck list or an open deck, not a landing page, marketing page, hero treatment, product-tour surface, or explanatory onboarding screen.
>
> Design contract. The deck list MUST be a dense list with one row per active deck showing its title and last change. Editors and above see Create, Open, Rename, Copy, and Retire; viewers see Open. Retire uses the destructive-confirmation dialog of §12.8. Create MUST offer three starting points in one flow: an empty deck, a starter deck, and a single starter slide, with the starters full map, key step with evidence, before and after, overlap, sequence, text, and blank. A starter inserts ordinary content; the builder MUST NOT label, badge, or otherwise mark content that came from a starter.
>
> Design contract. An open deck MUST use four regions: a header band with the deck title, the save state, Undo, Redo, Present, and Export PDF; a slide list in presentation order; the slide canvas, with the slide's speaker notes below it; and an adjacent drawer for block controls, the diagram editor, the screenshot picker, and exports. The slide list MUST offer add, copy, delete, and reorder. Undo and redo are local to the browser and MUST cover at least the last 100 changes.
>
> Design contract. The canvas MUST show the slide drawn by the owner's slide kit at the slide's own proportions, scaled to fit the region, so the builder shows what the export prints. The slide's light theme and its colors `red`, `blue`, `navy`, `grey`, and `dashed` are deck content, not design tokens; tokens apply only around the slide. Rows, columns, widths, heights, and block order MUST be editable on the canvas, and a block MUST be movable to another column or row. Text blocks, slide titles, and speaker notes MUST be edited in place, with no edit dialog.
>
> Design contract. Every text color of the slide theme MUST have a contrast ratio of at least 4.5:1 against the slide background, and every mark color at least 3:1. The slide kit chooses the colors; this rule binds the choice.
>
> Design contract. A diagram block MUST be edited in the drawer as Mermaid text with its drawing beside the text. The drawing MUST update within 500 ms after typing pauses. When the text does not parse, the last good drawing stays on screen and the error shows its line next to the text; saving continues. When the owner's small-text condition holds, the drawer MUST show a local message styled with `{colors.semantic-caution}` that offers to split the slide; the message MUST NOT block saving, presenting, or export. Apart from that message and the reasons a diagram or image is not drawn or shown, the builder MUST NOT warn about, refuse, or mark deck content.
>
> Design contract. The screenshot picker MUST list the incident's evidence whose `preview_kind` is `image_inline`, each with its title and a small preview that is requested only when the item scrolls into view. An item whose `preview_eligibility` is not eligible shows Evidence's reason in place of the preview and MUST NOT be insertable. Evidence with any other preview kind is hidden by default. The picker MAY offer a control that shows the hidden evidence; shown items are not insertable. Omission behavior: without that control, the hidden evidence stays out of the picker.
>
> Design contract. An image block MUST load its file through an Evidence preview handle and show it with the crop and covers applied to the pixels; covered pixels are opaque black, and marks are drawn over the result. The crop MUST be adjustable on the canvas and from the block controls. An image block whose file Evidence does not preview MUST be drawn as a withheld placeholder of the block's size that shows Evidence's reason; the builder MUST NOT show that file by another path.
>
> Design contract. The header band MUST show the save state at all times with the §10.1 labels: `Syncing` while a save waits or is in flight, including unsaved changes kept across a lost connection or a reload; `Conflict` while a slide changed on both sides awaits the analyst's choice; `Saved` otherwise. In a conflict, the canvas MUST show both versions of each such slide side by side at the same scale, with one action to keep each.
>
> Design contract. Export PDF MUST open a compact nonmodal panel in the drawer that offers one page per slide, the default, or one page per step, then shows progress in slides drawn with Cancel. On success the panel shows `Open` and `Download`; on failure it names the slide number, the slide title, and the owner's reason. The panel MUST list the deck's past exports, newest first, each with its time, its page choice, `Open`, and `Download`. The canvas, slide list, and save state stay usable while an export runs.
>
> Design contract. Present MUST show the deck full screen from the selected slide, one slide at a time with its steps in order, drawn by the slide kit. Right Arrow, Space, and Page Down advance one step; Left Arrow and Page Up go back one step; Escape leaves presenting and returns focus to Present. Speaker notes are not shown while presenting.
>
> Design contract. Every drag action MUST have a keyboard path through focusable controls that makes the same change: reordering slides, moving a block to another column or row, changing column widths and row heights, and adjusting the crop.
>
> Design contract. A viewer opens decks, presents, and opens or downloads past exports. Create, Rename, Copy, Retire, slide and block controls, the drawer editors, Undo, Redo, and Export PDF are absent for a viewer, and the canvas and notes are read-only.
>
> Design contract. With no decks, the deck list MUST be an operational empty state inside the workspace shell. When owner behavior permits creation, Create is the primary action; for a viewer the empty state is a compact status region with no create action. Loading, unavailable, and permission states follow §12.8.
>
> Design contract. When owner behavior supplies `sheet_ref.kind='extension_workspace'` for `report_builder`, design state, active-surface indication, focus anchoring, visual fixture selectors, and accessibility relationships MUST preserve that extension workspace identity. Decks, slides, and blocks are identified by `composition_id`, `slide_id`, and `block_id`; design state MUST NOT substitute a deck title, slide number, list position, block position, visible label, local component ID, CSS class, or route helper name as their identity.
>
> Design contract. Withheld, stale, invalidated, unauthorized, conflicted, and failed-export states MUST use local workbook semantic-state styling from existing tokens such as `{colors.semantic-caution}`, `{colors.semantic-conflict}`, `{colors.ink-muted}`, and `{components.focus-ring.border}`. The builder MUST NOT introduce a builder-only color scale outside the slide, hidden instruction text, or label-only state that lacks a non-color cue.
>
> Design contract. Escape follows the Report builder rows of §8.5. Closing the drawer or leaving presenting returns focus to the control that opened it. Deleting a slide moves focus to the next slide in the list, or to the previous slide when the deleted slide was last. Save-state announcements use the existing save-state rows of §14.2; other announcements follow its Report builder rows, and authorization loss uses an assertive announcement under §12.8.
>
> Non-goal. This subsection does not define deck routes, the deck document, slide-kit drawing, diagram parsing or conversion, image handling, export behavior, WebSocket payloads, authorization, storage, the slide theme's colors, or public wire shapes, and adds no token or §15.2 fixture row. Product conformance remains owned by the Report Composition NLSpec and Core owner documents. Omission behavior: without a claimed Snapshot and Reporting profile and its `report_builder` workspace, no Report builder entry appears.

### §14.2 Live-region event matrix

**Insert after the last row of the matrix, "| Find awaits editor acceptance or
loses its target | ... |":**

> | Report builder slide or block move completes | Polite, once per completed move. | The new position, such as `Slide 3 of 8` or the block's row and column; no deck text. |
> | Report builder diagram text stops parsing | Polite, once per new error, not per keystroke. | `Diagram not drawn` and the error's line number. |
> | Report builder small-text warning appears | Polite, once until the condition clears. | The small-text warning and the name of the split action. |
> | Report builder export starts | Polite. | `Export started`. |
> | Report builder export progress | No live announcement for each slide drawn. | The progress control exposes slides drawn and the total. |
> | Report builder export completes | Polite. | `Export ready`, with `Open` and `Download` available. |
> | Report builder export fails | Polite. | Slide number, slide title and the owner's reason. |
> | Report builder presenting moves to another slide | Polite, once per slide change; steps within a slide do not announce. | `Slide <n> of <total>`. |
> | Report builder image withheld | No live announcement. | The placeholder's accessible text carries Evidence's reason. |

### §16.2 Current non-goals

**Replacement for the `Light theme` row:**

> | Light theme | Not supported. | No theme switcher entry; omission is conformant. The light slide theme inside the Report builder canvas (§13.2) is deck content drawn by the slide kit, not an application theme. |

**Replacement for the row that begins "| Report/export artifact design and full
builder |":**

> | Generated report artifact design | Not owned by this design contract. | The limited job-control companion in §16.5 does not define rendered artifact design. The Report builder workspace is §13.2; its exported PDF is drawn by the owner's slide kit, not by this contract. |

**Insert after that row:**

> | Long-form report editor | Not supported. | The Report builder (§13.2) edits slide decks only; no written-document, page-flow, or word-processor editor appears. |

### §16.3 Future-profile candidates

**Replacement for the row that begins "| Full reporting and composition UI |":**

> | Full reporting UI | External release review, approval artifacts, artifact browsing and fixture rules beyond §16.5. |

**Insert after that row:**

> | Report builder additions | Written documents, PowerPoint export, sharing outside the organization or deployment, several people typing in one slide at once, comments, custom themes, a speaker-notes window, and saved Network Flow graph insertion each need an adopted Report Composition revision, §13.2 direction, and fixtures first. |

### Removed identifiers (SU-11)

§16.2 row "Report/export artifact design and full builder"; §16.3 row "Full
reporting and composition UI".

### Citations elsewhere (SU-11)

- §16.5 (Proposed Reporting job-control companion) says "Full builder, release
  ..." near line 3113; it describes the release job-control companion and is left
  unchanged.
- SU-6's citation of `design.md:2923` is covered here.

### Projections and what adoption does not do (SU-11)

`contracts/design/tokens.v1.json` and `contracts/design/presentation.v2.json`
do not change. Phase 6 (BW-6.8) adds browser tests, accessibility tests and
visual goldens under the visual golden maintenance guide; §15.2 gains no fixture
row. Adoption changes this document only and needs `make lint-markdown`.

### Design choices to confirm (SU-11)

These go beyond the tracker's words. Each can change without touching another
unit.

1. Present starts from the slide selected in the slide list.
2. Present keys: Right Arrow, Space and Page Down advance one step; Left Arrow
   and Page Up go back one step; Escape leaves.
3. After a slide is deleted, focus moves to the next slide, or to the previous
   one when the deleted slide was last.
4. The header band reuses the workbook save-state labels of §10.1 (`Syncing`,
   `Saved`, `Conflict`) and their §14.2 announcements.
5. The export panel sits in the drawer and is nonmodal.
6. Escape in an in-place text, title or notes editor keeps the text (the deck
   autosaves; undo reverts).
7. The builder Escape rows sit after the Dock row (§8.5 rows 10 to 13), because
   builder layers never coexist with grid, Timeline or Details layers.
8. An export failure is announced politely, since no immediate action is
   required.

### Later phases (SU-11)

Phases 7 and 8 (the visual flowchart editor, the "From the incident" panel,
marks, covers, reveal steps and change marks) get their own design unit, SU-12,
drafted when Phase 7 starts.

## SU-13. Consistency corrections found during adoption

Applying SU-1 to SU-11 left six adopted passages that no unit edits and that now
contradict an adopted unit or name something removed. Each correction changes
wording only; no route, code, schema or stored data changes.

**C1. Core 01 REQ-01-234, the `release_state_conflict` row: replacement for the
meaning cell.** SU-3 made content reads answer with this code.

> The addressed release exists, but its current `release_state` does not allow
> the requested approve, publish, or invalidate action, or a read of its file
> (REQ-01-478b). `error.details.reason_code` MUST use the
> `release_state_conflict` registry in §3.3.6.2.

**C2. Core 04 AC-269: replacement for the opening words through
"`release_render_failed`;".** AC-678 requires `incident_not_found` from the
release list, and REQ-01-471's common codes already apply.

> - **AC-269**: Snapshot and release routes use only `invalid_snapshot_request`,
>   `snapshot_not_found`, `snapshot_source_boundary_conflict`,
>   `invalid_release_request`, `release_not_found`, `release_state_conflict`,
>   `release_approval_rejected`, and `release_render_failed`, besides the common
>   codes of Core 01 REQ-01-471 and the incident release list's
>   `incident_not_found` (AC-678);

**C3. Core 04 REQ-04-031 and AC-104.** Read literally, both made every rendered
output a release, which REQ-04-046h denies for deck exports.

REQ-04-031, replacement for "a narrow artifact-scoped release gate for rendered
outputs.":

> a narrow artifact-scoped release gate for the outputs Reporting renders. A
> Report Composition deck export is not a release (REQ-04-046h).

AC-104, replacement for "Rendering a report or presentation artifact creates":

> Rendering a Reporting report or presentation artifact creates

**C4. Core 04 REQ-04-046a: replacement for its opening sentence.** Decks use only
the render sandbox row.

> For the Snapshot and Reporting Extension Profile, Core 04 MUST provide the
> security controls consumed by the Reporting NLSpec with the following defaults
> and omission behavior; a Report Composition deck export uses only the
> `Render sandbox` row (REQ-04-046d, REQ-04-046h):

**C5. Core 03 REQ-03-287b: replacement for "The UI MUST identify the output as an
internal draft and MUST NOT imply approval or publication."** An internal draft
is `approved` as soon as it renders (AC-268), so a list that showed the state
alone would present the UI's own drafts as approved.

> The UI MUST label every `internal_draft` release as an internal draft,
> whatever its `release_state`, and MUST NOT present it as approved or
> published.

**C6. Reporting NLSpec 2.0.0: two sentences that name what is gone.**

In the 2026-11-05 amendment at the end of the document, replacement for
"Retained composition, snapshot, graph inputs":

> Retained snapshot, graph inputs

In REQ-RPT-069, replacement for "Bundle v2 already excludes the sensitive role;
enforcing this boundary corrects implementation without changing that schema
identity.":

> The bundle manifest already excludes the sensitive role, so enforcing this
> boundary changes no schema identity.

## SU-14. The file a release serves

Building Phase 2 showed that SU-3 names the wrong manifest member. A render
bundle's `primary_path` is the release's source: `slides.md` for `slidev`, and
the first diagram's `.mmd` file for `mermaid` (the Slidev and Mermaid bindings,
Reporting Table 22-B). The PDF is the separate `rendered_pdf` member `deck.pdf`,
and an SVG is the `rendered_svg` member beside its `.mmd` source. A release
rendered with `source_only=true`, or with `pdf=false` or `svg=false`, has no
rendered file at all. SU-3's text says both "the member at `primary_path`" and
"for `slidev` this is the PDF", which cannot both hold. These corrections keep
the stated intent, the PDF or the SVG, and add the missing case. No route,
schema or stored data changes; the client already sees `output_kind` and
`output_options` in every listed release.

**C1. Core 01 REQ-01-478b: replacement for its first paragraph.**

> `GET /api/v1/releases/{release_id}/content` MUST return the bytes of the
> release's rendered file (Reporting REQ-RPT-107b): for `output_kind='slidev'`
> the `rendered_pdf` member `deck.pdf`; for `output_kind='mermaid'` the
> `rendered_svg` member of the primary diagram, whose path is the bundle
> manifest's `primary_path` with its final `.mmd` replaced by `.svg`. It is a
> singleton read: pagination and other query members fail with
> `invalid_pagination_request`.

In its second paragraph, after the sentence that ends
"`reason_code='already_invalidated'`.", insert:

> A release whose output options left out its rendered file (`source_only`,
> `pdf=false` for `slidev`, or `svg=false` for `mermaid`) fails with `409`,
> `release_state_conflict` and `reason_code='no_rendered_file'`.

**C2. Core 01 §3.3.6.2: a new row in the `release_state_conflict` registry,
after `render_failed`.**

> | `no_rendered_file` | A content read targeted a release whose output options left out its rendered PDF or SVG, so it has no file to read. |

**C3. Core 01 REQ-01-479 and the §17.3 summary table: "render-failed, and
invalid-state cases" becomes "render-failed, no-rendered-file, and
invalid-state cases" in both.** In the §17.3 route table, the content route's
response cell "Streamed primary release file with attachment disposition"
becomes "Streamed rendered release file with attachment disposition".

**C4. Reporting REQ-RPT-107b: replacement for its first sentence.**

> A successful release's rendered file is its `rendered_pdf` member for
> `slidev`, or the `rendered_svg` member of its primary diagram for `mermaid`;
> a release whose output options turn that output off has none.

**C5. Core 04 AC-679: replacement for "returns the primary file of a".**

> returns the rendered file of a

and, after "`reason_code='already_invalidated'`,", insert:

> a release rendered without that file with `reason_code='no_rendered_file'`,

## SU-15. Image coordinates, an empty crop, the release list's query error, the export worker, and construct names

Building Phase 4 found two questions the image rules leave open, Phase 2
left one route-table omission, and Phase 5 found that the export Job's worker
is unnamed and that Table 9-A's constructs have no names. None changes a
route, schema or stored data.

1. Table 7-F3 places a crop and covers "in its pixels", but a JPEG may carry an
   orientation tag. A browser applies the tag when it draws the file; Go's
   decoder, and any export that carries no metadata, does not. Unless both
   sides use one grid, a cover drawn in the builder lands somewhere else in
   the PDF. The stored grid is the one both can reach without reading
   metadata, so the builder draws the file without applying its orientation.
2. A crop is clipped to the image, but one that misses it entirely keeps no
   pixel and cannot be exported. Table 11-B has no reason for it, so today it
   fails as `render_failed`, which tells the analyst nothing. A new image
   reason names it.
3. Core 01's route table lists the release list's errors as `incident_not_found`
   and `invalid_pagination_request`. REQ-01-583 also makes any unknown query
   member fail with `invalid_list_query`, which the route returns.
4. REQ-RC-131 says the export Job runs "with its own worker" but names neither
   the worker kind nor the Job's progress unit, which Extensions requires every
   owner to declare and which Reporting names for its own Jobs. The worker
   follows Extensions EXT-AC-159's bound for existing workers, eight attempts
   per process; REQ-RC-130's four running exports per incident still apply.
5. An export that fails on a Table 9-A construct carries "the construct's
   name" (Table 11-B, Table 15-B), but Table 9-A names none, so the renderer
   had to choose them. A public error detail needs a closed vocabulary that
   the builder can show and the server can check.

**C1. Report Composition Table 7-F3: replacement for the `crop` and `covers`
rules.**

> | `crop` | `{ "x", "y", "w", "h" }` of `finite_integer` | Yes | Area of the original kept, in its stored pixel grid (§10.3); `null` keeps all of it. `w` and `h` are positive. |
> | `covers` | array of `{ "x", "y", "w", "h" }` of `finite_integer` | No | 0 to 50 areas of the original, in its stored pixel grid (§10.3), removed from the image (§10.2). |

and in the `marks` row of the same table, "in the original's pixels" becomes
"in the original's stored pixel grid (§10.3)".

**C2. Report Composition: a new §10.3 after REQ-RC-125.**

> ## 10.3 The pixel grid
>
> **REQ-RC-126**
> An image block's crop, covers and marks MUST be read in the original's
> stored pixel grid: the decoded file's pixels as stored, with column 0 and
> row 0 at the top left, and no orientation or other metadata applied. A GIF's
> grid is its logical screen, showing its first frame. The builder MUST draw
> the previewed file in the same grid, without applying an orientation tag,
> so that what an analyst covers in the builder is what the export covers.

**C3. Report Composition REQ-RC-123: replacement for the last sentence's list
of image reasons.**

> `quarantined`, `file_unavailable` (the stored file is missing or does not
> match its recorded digest), `unsupported_type`, `too_large` or
> `crop_outside_image` (the crop keeps no pixel of the image).

**C4. Core 01 §17.3 route table, `GET /api/v1/incidents/{incident_id}/releases`
row: the error cell becomes**

> `incident_not_found`, `invalid_pagination_request`, `invalid_list_query`

**C5. Core 04 AC-269: replacement for "and the incident release list's
`incident_not_found` (AC-678)".**

> the incident release list's `incident_not_found` (AC-678), and the base
> list-query error `invalid_list_query` (Core 01 REQ-01-583)

**C6. Report Composition Table 4-B: two new rows after the
`snapshot_reporting.composition_export_v1` row; and REQ-RC-131: replacement
for its first sentence.**

> | `snapshot_reporting.composition_export_worker_v1` | worker kind | §11 | The export Job's only worker. |
> | `snapshot_reporting.composition_export.slide.v1` | progress unit | §11 | One slide drawn by the export Job. |

> Report Composition MUST run the export Job with its own worker kind,
> `snapshot_reporting.composition_export_worker_v1`, which handles no other Job
> kind and runs at most eight attempts per process, as Extensions EXT-AC-159
> bounds existing workers. The Job's progress unit is
> `snapshot_reporting.composition_export.slide.v1`.

**C7. Report Composition Table 9-A: replacement, adding the name each
construct carries as `construct` in an export failure (Table 11-B,
Table 15-B).**

> | Construct | `construct` | Reason |
> | --- | --- | --- |
> | Configuration directives (`%%{ ... }%%`) | `directive` | They can change the security settings of REQ-RC-112 and turn on HTML labels. |
> | Front matter (`---` blocks) | `front_matter` | As for directives. |
> | `click`, `href` and `call` statements | `href` for a statement that opens an address, `call` for one that calls a function, otherwise `click` | They make links or run code. |
> | Sequence `link` and `links` statements, and links a participant gains any other way | `link`, `links` | They make links. |
> | A box's `img` | `img` | Mermaid fetches the address while drawing. |
> | A box's or participant's `icon` | `icon` | Mermaid fetches the icon while drawing. |
> | `url(` anywhere in `classDef`, `style` or `linkStyle` | `url` | It names an outside resource. |
> | A flowchart with more than 80 boxes or 160 arrows | `flowchart_boxes`, `flowchart_arrows` | Drawing size, as Reporting Table 16-A bounds generated diagrams. |
> | A sequence with more than 24 participants or 160 messages | `sequence_participants`, `sequence_messages` | As above. |
> | A Gantt chart, timeline or state diagram with more than 160 tasks, events (each period and each of its events) or states (notes not counted) | `gantt_tasks`, `timeline_events`, `state_states` | As above. |
>
> A diagram that uses more than one construct names one of them: directives
> and front matter first, then statements in the order they appear, then box
> and participant members, then size.

## SU-16. A diagram frame can navigate itself

Building the live view (BW-6.3) showed that REQ-04-046e asks for something no
browser frame can give. A sandboxed frame can always navigate itself: by
assigning its location, following a link, or through a refresh element added to
its document. No Content Security Policy directive governs that (the
`navigate-to` directive was withdrawn), and the sandbox flags govern only
navigation of the top window and of popups. A navigation is a network request,
so "can start no network request to any origin" cannot hold for any frame. In
Chromium 153, CSP blocked every other kind of request the frame tried (22 kinds,
Mermaid's own `img:` load included), and none reached the network.

A navigation could carry only what the frame holds, the diagram text the deck's
own analysts wrote, plus the fact that someone opened the deck: the viewer's
address and the time. It needs Mermaid's output to start one. Mermaid's strict
security level turns off its click handlers and sanitizes its output, and the
text refusals of REQ-04-046d reject links before Mermaid runs. The page can see
a navigation, because the frame loads again, but cannot stop it.

**C1. Core 04 REQ-04-046e: replacement for its first sentence, and one added
sentence after "never the frame's own output."**

> The report builder MUST draw each Mermaid diagram, in its live view and in
> presentation, inside a sandboxed frame whose page can start no network
> request to any origin, the application's included, other than a navigation
> of the frame itself, and can read none of the application's cookies, web
> storage or document.

> The frame's own document MUST NOT navigate the frame. When the frame loads a
> second time, the application page MUST discard the frame and any answer it
> was waiting for, show the diagram it was drawing as not drawn with the
> reason `diagram_conversion_refused`, and draw later diagrams in a new frame;
> it MUST NOT ask a new frame to draw that diagram's text again.

**C2. Core 04 AC-684: replacement.**

> - **AC-684**: In the builder's live view and in presentation, with the text
>   refusals of REQ-04-046d turned off for the test, a flowchart whose box
>   carries `img:` with an address on a test server, and a diagram that names
>   an icon, start no network request from the diagram frame to any origin, the
>   application's included; script in the frame cannot read the application's
>   cookies, web storage or document; and the application page holds only
>   converted SVG, with no element or attribute outside the Report Composition
>   NLSpec 2.0.0 §9 deck list. A test frame that navigates itself while drawing
>   is discarded: that diagram shows as not drawn with
>   `diagram_conversion_refused`, and the next diagram is drawn in a new frame.

## SU-17. The deck fonts in the vendored font manifest

The builder draws slides with the renderer's Liberation fonts, served from
`apps/web/public/assets/fonts/liberation/` (BW-6.3). The vendored font
manifest, `FONT_MANIFEST.json`, does not list them, so three things miss them:
the visual captures verify only the files that manifest lists, the release
licence evidence lists only its families, and the font notice does not name
them. The report builder's visual goldens (BW-6.8) would then draw with font
bytes nothing verifies.

The manifest gains a family `Liberation` with the six files and a new
activation status, `active_runtime`, for a family that one named module
declares on the page at run time instead of `fonts.css`: the slide kit's
`packages/slide-kit/src/fonts.ts`, which declares the same faces for the
builder and for the renderer's export page. The font bundle check requires
that module to name every file of the family and refuses a reference to those
files in `fonts.css`. The manifest's SHA-256 changes from
`c21f8663e6c8fe72681b2be644aa8398538afc59a0f0cda06b94d46d5fbba5fe` to
`c47e7d7ea3d012302dfd4890586f08cca0af1f6edfc521ff8ae44e7215589ec1`, and the
visual renderer profile follows it. No committed golden changes: the existing
captures load no Liberation face, and the golden manifest records the profile
ID, which stays.

**C1. Testing Harness NLSpec, the visual renderer profile paragraph: replace
the vendored-font manifest SHA-256.**

> vendored-font manifest SHA-256
> `c47e7d7ea3d012302dfd4890586f08cca0af1f6edfc521ff8ae44e7215589ec1`

## SU-18. A criterion for typing in a large deck

Phase 6's exit item "typing in a 60-slide deck shows each key within 100 ms"
has no adopted criterion. AC-043 binds typing acknowledgment only within the
large-grid operating envelope, and Core 04 REQ-04-157 closes the performance
fixtures to the grid's, so no measurement row can carry the item: the
measurement finalizer admits only predicates of a performance contract that
names an adopted criterion and a closed fixture. Without this unit the item
can be met once by a recorded run, as Phase 0's export times were, but nothing
then keeps it.

With this unit, a performance contract `cartulary.performance.ac693.v1` names
one predicate, `perf.report_builder_typing_ack.v1`, started by the text
editor's accepted input and stopped by the paint that shows it. A measurement
row in `release-measure` runs it, and the builder's text editor records the two
marks. Nothing else changes; no route, schema or stored data changes.

**C1. Core 04 REQ-04-157: add a closed fixture after the large-grid fixture.**

> With `snapshot_reporting` claimed, `cartulary.perf.report_deck_60.v1`
> contains one incident with one deck of 60 slides. Each slide has one row with a diagram block seven columns wide and a
> text block five columns wide; each diagram is a three-box flowchart. It uses
> a 1920 by 1080 viewport, the deck fonts loaded, one authenticated analyst,
> and no other session on the incident.

REQ-04-157's `Verified by` line gains AC-693.

**C2. Core 04, after AC-692: add a criterion.**

> - **AC-693**: With `snapshot_reporting` claimed, on fixture
>   `cartulary.perf.report_deck_60.v1`, typing acknowledgment in the text block
>   of slide 30 edited in place on the canvas, from the key's accepted input to
>   the first paint that shows its character, remains at or below 100 ms p95
>   over 40 keys.

**C3. Core 05 REQ-05-011's list of timed or fixture-sensitive criteria: add
`AC-693` after `AC-668`.**

## SU-19. AC-693's predicate and sampling

SU-18 as adopted leaves AC-693 inconsistent with the rules it joins. Core 05
REQ-05-011 binds each timed criterion to an exact `measurement_predicate_id`
in Core 04 REQ-04-158's closed registry, which has no row for AC-693. Core 04
REQ-04-159 fixes every p95 predicate at one discarded warm-up and exactly 100
measured operations, so AC-693's "over 40 keys" contradicts it. This unit adds
the registry row and leaves sampling to REQ-04-159. Nothing else changes.

**C1. Core 04 REQ-04-158: add a row after `perf.anchor_stability_under_live_updates.v2`.**

> | `perf.report_builder_typing_ack.v1` | `AC-693` | Slide 30 of the fixture's deck is selected on the canvas and its text block is in in-place edit; the editor is focused; the caret is collapsed at the rendered text end; there is no selection and IME composition is inactive; the literal ASCII character `x` is accepted. | The same editor visibly renders the prior text plus one trailing `x` inside the slide canvas, the owning viewport. The save state, the slide list, the block drawer and network completion do not satisfy this predicate. | `cartulary.perf.report_deck_60.v1`; p95 |

REQ-04-158's `Verified by` line gains AC-693, and so does REQ-04-159's.

**C2. Core 04 AC-693: replace the criterion.**

> - **AC-693**: With `snapshot_reporting` claimed, `perf.report_builder_typing_ack.v1` remains at or below 100 ms p95 on fixture `cartulary.perf.report_deck_60.v1`.

## SU-20. A navigated frame's drawings are all withdrawn

REQ-04-046e has the page refuse "the diagram it was drawing" when the diagram
frame loads a second time. The page sees a navigation only when the new
document loads, and a stress run of the AC-684 browser test showed the old
document answering the text that started the navigation before the new one
loaded: the page showed that drawing and refused the next text instead. Only
the frame's own document sees when a navigation starts, and no supported
browser mechanism lets the page rely on that, so the page cannot tell which
text started it. The builder therefore refuses every text the navigated frame
was asked to draw, for the rest of the builder session, and withdraws any
drawing of one already shown. That behaviour meets every requirement of
REQ-04-046e as adopted; this unit makes the text say it.

**C1. Core 04 REQ-04-046e: replace the sentences from "When the frame loads a
second time" to "that diagram's text again."**

> When the frame loads a second time, the application page MUST discard the
> frame and any answer it was waiting for and draw later diagrams in a new
> frame. A navigation can finish after the frame has answered, so the page
> MUST treat every diagram text that frame was asked to draw as refused for
> the rest of the builder session: it shows each such diagram as not drawn
> with the reason `diagram_conversion_refused`, withdraws any drawing of one
> already shown, and MUST NOT ask a new frame to draw any of those texts.

**C2. Core 04 AC-684: replace its last sentence.**

> A test frame that navigates itself while drawing is discarded: every
> diagram that frame drew, the one it was drawing included, shows as not drawn
> with `diagram_conversion_refused`, and the next diagram is drawn in a new
> frame.

## SU-21. A slide-centric open deck

The maintainer's first review of the Phase 6 builder (2026-12-17) found that
too much of the screen went to controls around the slide, and asked for a
slide-centric layout after PowerPoint. BW-6.10 rebuilds the open deck that
way: the header band keeps the deck's commands, one ribbon row under it holds
the slide and canvas tools, the slide list becomes a rail of numbered
thumbnails drawn by the slide kit, the canvas fills the rest, and the speaker
notes take two lines under the slide until the analyst types in them. Every
behaviour Design §13.2 requires is kept, and every drag keeps its keyboard
path through the ribbon's menus. Two adopted sentences fit the old layout
only: "four regions" with a header band that lists only the deck commands, and
a slide list that itself offers add, copy, delete and reorder. This unit
rewords them. It changes no route, schema, token, fixture row or stored
data.

**C1. Design §13.2: replace the paragraph "An open deck MUST use four
regions: … at least the last 100 changes."**

> Design contract. An open deck MUST use four regions: a header band; a slide
> list in presentation order; the slide canvas, with the slide's speaker notes
> below it; and an adjacent drawer for block controls, the diagram editor, the
> screenshot picker, and exports. The header band holds the deck title, the
> save state, Undo, Redo, Present, and Export PDF, and for editors one ribbon
> row of slide and canvas tools: adding a slide or a starter slide, the
> selected slide's actions, adding blocks, and the menus and height choices
> that are the canvas's keyboard path. The slide list MUST show each slide as
> a numbered thumbnail drawn by the owner's slide kit and MUST offer add,
> copy, delete, and reorder, in its own context menu or the ribbon. The
> canvas MUST take every part of the open deck that the other regions do not
> use, and the speaker notes MUST stay compact until they are edited, so the
> slide is shown as large as the window allows. Undo and redo are local to
> the browser and MUST cover at least the last 100 changes.

**C2. Design §13.2: in the paragraph "Every drag action MUST have a keyboard
path through focusable controls …", add after its first sentence:**

> Menu controls count as focusable controls: a menu opens from its button
> with Enter, Space, or Down Arrow, moves with the arrow keys, and closes with
> Escape, returning focus to its button. An action that cannot apply at the
> moment stays listed and is announced as unavailable.

## SU-12. Drawing on the slide, and the Incident panel

Phase 7 adds a visual editor for flowcharts and a panel that brings incident
records onto slides. Under the slide-centric layout of SU-21 a drawing is
edited where it is shown, on the slide, as a presentation program edits its
shapes; the drawer keeps the Mermaid text, which follows every change. The
screenshot picker becomes the Screenshots view of the new Incident panel, so
all incident material comes from one place. The drawer stops repeating the
diagram's drawing beside its text, because the slide beside the drawer
already shows it at a larger size.

Phase 8's tools (drafted maps, steps for diagram parts, update offers, image
marks and covers, and copy and dim) are left to a unit drafted when Phase 8
starts. `Copy slide and dim the rest` needs a document member that Report
Composition 2.1.0 does not define, so the tracker's A-10 is wrong on that
point; the other tools are better designed on top of the built editor.

The unit changes no route, schema, token, fixture row or stored data. C1 to
C5 make Design 0.9.0, C6 makes Report Composition 2.2.0, and C7 is a sentence
of Core 04 REQ-04-046e.

**C1. Design §13.2: replace the paragraph "A diagram block MUST be edited in
the drawer as Mermaid text with its drawing beside the text. … the builder
MUST NOT warn about, refuse, or mark deck content." with:**

> Design contract. A diagram block's Mermaid text MUST be editable in the
> drawer, and the drawing on the slide MUST update within 500 ms after typing
> pauses. When the text does not parse, the last good drawing stays on the
> slide and the error shows its line next to the text; saving continues. When
> the owner's small-text condition holds, the drawer MUST show a local message
> styled with `{colors.semantic-caution}` that offers to split the slide; the
> message MUST NOT block saving, presenting, or export. Apart from that
> message and the reasons a diagram or image is not drawn or shown, the
> builder MUST NOT warn about, refuse, or mark deck content.
>
> Design contract. A flowchart MUST also be editable as a drawing on the
> canvas. Choosing a selected flowchart block again, or Edit drawing, starts
> drawing editing for that block: each box, group, and arrow becomes a
> focusable control placed over the drawn diagram, and the ribbon shows the
> drawing tools: add box, add group, connect, label, shape, color, line,
> delete, and Arrange automatically. Dragging a box moves it; dragging from a
> box's connector to another box adds an arrow between them. While a drag
> runs, an outline follows the pointer, and the drawing is redrawn when the
> drag ends. Double-click, Enter, or F2 edits the label of the focused box,
> group, or arrow in place. Arrange automatically removes every hand
> placement of the block. Each action is one change for Undo, and the
> Mermaid text in the drawer follows it. A flowchart the editor cannot read
> in full, and every other diagram type, is edited as text only: drawing
> editing is unavailable, and the drawer names the first line the editor
> cannot read.

**C2. Design §13.2: replace the paragraph "The screenshot picker MUST list
the incident's evidence whose `preview_kind` is `image_inline`, … Omission
behavior: without that control, the hidden evidence stays out of the
picker." with:**

> Design contract. The drawer MUST offer an Incident panel that finds the
> incident's events, hosts, accounts, findings, notes, and screenshots by
> search, one kind at a time. Each result is a compact row with the record's
> main text and, for an event, its time. A result can be dragged onto the
> canvas, or chosen and inserted from the keyboard through a menu of the
> insertions the current selection allows: text in the selected column, a
> box in the flowchart being drawn, an arrow from the focused box, or, for a
> screenshot, an image. A drop on the canvas offers the same menu at the drop
> point, with the insertion for that spot first. An event inserted on a
> flowchart box can become an arrow from that box to another box, labelled
> with the next number after the flowchart's numbered arrows or with the
> event's text; with two boxes selected, the arrow runs from the first to the
> second. Inserted content is ordinary deck content; the builder MUST NOT
> label, badge, or otherwise mark content that came from the incident.
> Findings appear only when the incident offers the findings surface.
>
> Design contract. The panel's Screenshots view is the screenshot picker. It
> MUST list the incident's evidence whose `preview_kind` is `image_inline`,
> each with its title and a small preview that is requested only when the
> item scrolls into view. When the slide holds content that came from events,
> the screenshots attached to those events MUST be listed first, under a
> heading that says so. An item whose `preview_eligibility` is not eligible
> shows Evidence's reason in place of the preview and MUST NOT be insertable.
> Evidence with any other preview kind is hidden by default. The picker MAY
> offer a control that shows the hidden evidence; shown items are not
> insertable. Omission behavior: without that control, the hidden evidence
> stays out of the picker.

**C3. Design §13.2: in the paragraph "Every drag action MUST have a keyboard
path …", replace "and adjusting the crop." with:**

> adjusting the crop, moving a box in a drawing, connecting two boxes, and
> inserting a record from the Incident panel. In drawing editing, Tab and
> Shift+Tab move between boxes, groups, and arrows; an arrow key moves the
> focused box one step and Shift with an arrow key moves it further; and
> Connect lists the other boxes.

**C4. Design §8.5: replace rows 11 and 12 of the Escape priority ladder
with:**

> | 11 | Report builder move, resize, crop, connect, or insert gesture in progress, by pointer or keyboard | Cancel only that gesture and restore the previous geometry; nothing is inserted. |
> | 12 | Report builder in-place text, title, notes, or label editor owns focus | Leave the editor, keeping its text, and return focus to the edited block, title, notes region, box, group, or arrow. |

**and insert after row 12 (renumbering rows 13 and 14 to 14 and 15):**

> | 13 | Report builder drawing editing owns focus | Leave drawing editing and return focus to the diagram block. |

**C5. Design §14.2: insert after the row "Report builder slide or block move
completes":**

> | Report builder drawing change completes | Polite, once per completed move, connection, insertion, or deletion. | What changed, such as `Box moved`, `Arrow added`, or `Box deleted`; no deck text. |
> | Report builder Incident panel results settle | Polite, once for the latest settled search. | The number of results and their kind; no searched text. |
> | Report builder drawing editing unavailable | No live announcement. | The drawer's text names the first line the editor cannot read. |

**C6. Report Composition REQ-RC-141: add to the list of what a conforming
builder MUST do, after "keep the last good drawing of a diagram on screen
while its text does not parse.":**

> - change a flowchart's text from its drawing editor only in the lines that
>   the action concerns, and keep every other character of the text;
> - offer drawing editing only for text it reads exactly as Mermaid does, and
>   otherwise leave the text to the text editor;
> - drop the hand placement of a box that the diagram text no longer
>   contains once the analyst leaves the text, and not while the analyst is
>   typing.

**C7. Core 04 REQ-04-046e: after "The frame receives a diagram's text and
returns its drawing by message.", insert:**

> With a flowchart's drawing the frame MAY also return the names of its
> boxes, groups and arrows and where each was drawn, in the drawing's units.
> The application page MUST read only names and finite numbers from that
> answer and MUST use them only to place its own editing controls over the
> drawing it shows and to check that the builder read the text as Mermaid
> did.

## SU-22. Search and read by ID in the workbook query

The Incident panel of SU-12 searches six kinds of record through the workbook
query route, as BW-7.3 requires, and Phase 7 (screenshots of the slide's
events first) and Phase 8 (change checks) read records by ID in batches
(BW-7.5). The route can do neither today. Of the six view schemas only Notes
declares a text search (`note.full_text`); Timeline, Evidence and Findings
have no text filter at all, and Hosts and Identities filter by prefix on
states only, not names. No schema can filter by `record_id`, and the only
batch read by ID is Evidence's metadata route, which fails the whole request
when one ID is missing.

The cleanest fix keeps one query path: generalize the Notes text search to a
declared predicate that each view schema may name over its own text fields,
and add a record-ID predicate that takes up to 100 IDs. Both are additive
under REQ-01-290: no `view_schema_id` changes and no saved query changes
meaning. The workbook's own filter controls gain text search on those
surfaces as a side effect. An ID that is absent, deleted or in another
incident simply returns no row, so a change check can tell a missing record
from a changed one without a failed request.

**C1. Core 01 §3.3.4.1: insert after REQ-01-709:**

> **REQ-01-719**
> A view schema MAY declare one synthetic filter predicate whose key is the
> schema's field-key prefix followed by `.full_text`. The predicate is
> filter-only. It MUST NOT appear in `fields[]`, `sort_fields`, or
> `grouping_fields`, and it MUST declare `filter_ops=['full_text']`. It
> binds to the `full_text` operator contract of this subsection over the
> union of the normalized text of the source fields its schema section names.
>
> The current profile declares exactly six such predicates, each a member of
> its schema's `synthetic_filter_predicates`: `note.full_text`,
> `timeline.full_text`, `host.full_text`, `identity.full_text`,
> `evidence.full_text`, and `finding.full_text`. Declaring the predicate is
> additive under REQ-01-290: it reinterprets no persisted `query_json` and
> does not change any `view_schema_id`.
> Profiles: base
> Verified by: AC-387, AC-694
>
> **REQ-01-720**
> A view schema MAY declare one synthetic filter predicate whose key is the
> schema's field-key prefix followed by `.record_id`. The predicate is
> filter-only. It MUST NOT appear in `fields[]`, `sort_fields`, or
> `grouping_fields`, and it MUST declare `filter_ops=['eq']`.
>
> Its operand MUST be exactly `{ "values": [<record_id>, ...] }` holding 1 to
> 100 canonical lowercase non-nil record identifiers after duplicates
> coalesce. `value`, `null`, an empty set, more than 100 identifiers, and any
> other shape MUST fail with `400`, `error.code = invalid_view_query`, and
> the most specific existing operand reason under REQ-01-043 through
> REQ-01-046. A row matches when its `record_id` is one of the identifiers.
> An identifier that is absent, deleted, merged away, or in another incident
> matches no row, and the response MUST NOT distinguish those cases. The
> predicate determines membership only; ordering, paging, cursor binding,
> and saved-view persistence follow the ordinary rules, and the canonical
> stored form is the sorted set of lowercase identifiers.
>
> The current profile declares exactly six such predicates:
> `note.record_id`, `timeline.record_id`, `host.record_id`,
> `identity.record_id`, `evidence.record_id`, and `finding.record_id`.
> Declaring the predicate is additive under REQ-01-290.
> Profiles: base
> Verified by: AC-695

**C2. Core 01 §7.4.1 (`cartulary.view.timeline.v2`): replace the
`synthetic_filter_predicates` line and the line after it with:**

> - `synthetic_filter_predicates`: `timeline.related_record`, `timeline.full_text`, `timeline.record_id`
> - `timeline.related_record` is the filter-only related-record predicate of REQ-01-709, with `label='Related record'` and `filter_ops=['eq']`.
> - `timeline.full_text` is the filter-only text predicate of REQ-01-719, with `label='Text'`, over `timeline.activity_synopsis_text`, `timeline.raw_activity_text`, `timeline.device_object_text`, `timeline.ip_address_text`, `timeline.data_source_text`, and `timeline.mitre_stage_text`.
> - `timeline.record_id` is the filter-only record-ID predicate of REQ-01-720, with `label='Record'`.

**C3. Core 01, the Hosts, Identities and Evidence sections: in the same
way, extend each `synthetic_filter_predicates` line and add the two
sentences:**

> - Hosts: `host.full_text` (`label='Text'`) over `host.display_name`, `host.hostname`, and `host.fqdn`; `host.record_id` (`label='Record'`).
> - Identities: `identity.full_text` (`label='Text'`) over `identity.display_name`, `identity.upn`, `identity.email`, and `identity.sam_account_name`; `identity.record_id` (`label='Record'`).
> - Evidence: `evidence.full_text` (`label='Text'`) over `evidence.title`; `evidence.record_id` (`label='Record'`).

**C4. Core 01, the Notes section: replace the `synthetic_filter_predicates`
line and the `note.full_text` sentence with:**

> - `synthetic_filter_predicates`: `note.full_text`, `note.record_id`
> - `note.full_text` is the filter-only text predicate of REQ-01-719, with `label='Full Text'`, over `note.title` and `note.body`. It is not a writable field and need not be a visible column.
> - `note.record_id` is the filter-only record-ID predicate of REQ-01-720, with `label='Record'`.

**C5. Core 01 §7.4.15 (`cartulary.view.findings.v1`): insert after the
`filter_fields` line:**

> - `synthetic_filter_predicates`: `finding.full_text`, `finding.record_id`
> - `finding.full_text` is the filter-only text predicate of REQ-01-719, with `label='Text'`, over `finding.statement`.
> - `finding.record_id` is the filter-only record-ID predicate of REQ-01-720, with `label='Record'`.

**C6. Core 04: insert after AC-621:**

> - **AC-694**: The six text predicates of REQ-01-719 are discoverable as
>   filter-only synthetic predicates. On each surface a row matches exactly
>   when every query token is a token of one of the predicate's source
>   fields; a token found only in another field matches no row, and
>   `note.full_text` returns the same rows as before.
> - **AC-695**: The six record-ID predicates of REQ-01-720 are discoverable
>   as filter-only synthetic predicates. A set of 1 to 100 identifiers
>   returns exactly the active rows among them in the addressed incident, in
>   the ordinary sort order. `value`, `null`, an empty set, 101 identifiers
>   and a malformed identifier fail with `invalid_view_query`. Identifiers
>   that are absent, deleted, merged away, or in another incident return no
>   row, and the response is identical across those cases.

## SU-23. Phase 8 tools: drafted maps, steps, dimming, change offers and image marks

Phase 8 adds the builder's extra help: a map drafted from selected events,
step controls, `Copy slide and dim the rest`, offers to update copied text
when its record changes, and highlights, arrows, labels and covers drawn on
images. Reading the adopted text for it found three things this unit settles.

- Dimming has no document member (the tracker's A-10 exception). This unit
  adds `dimmed` to a block and `dimmed_boxes` to a diagram. An arrow with a
  dimmed end is drawn dimmed, so the selection's arrows need no list of their
  own.
- An image block names its evidence record but not the file. Evidence lets an
  editor attach a new file to an existing record (Core 01 attach-blob, a
  replacement transition), and the builder and the export Job would then
  apply the crop, covers and marks set on the old file to the new one. A
  cover hiding a secret on one screenshot would land on the wrong spot of
  another. This unit adds `file_sha256` to the image block. The builder draws
  an image only when the file's SHA-256 matches it, and the export Job
  refuses a mismatch with `file_changed`. Core 01 needs no change: preview
  handles report the file's `sha256` (REQ-01-460), and the export reader
  returns the verified `sha256` (REQ-01-465a).
- A Timeline event records which hosts and accounts it involved, not which
  way it went (`timeline.host_refs` and `timeline.identity_refs` are mention
  collections without a role). A drafted map therefore draws an event with
  two ends as a numbered line without arrowheads, and the line tool gains an
  arrowhead at the start alone, so the analyst sets a direction with one
  choice.

Change offers need no new member: `Keep mine` writes the current text's
digest into the source entry, so the offer comes back only when the field
changes again. The sources limit rises from 50 to 200 per block, so that a
drafted map of 50 events and its key keep a source for every part.

Compatibility. The deck document `cartulary.report_composition.v2` and
`snapshot_reporting` contract major `3` have not been released; the Report
Composition 2.x work is still uncommitted. Extensions Table 14-B classifies
released changes, so, as with the Extensions 0.6.2 pre-release cutover, the
new members become part of the v2 document and major `3` instead of a v3
document and a major `4`. A deck stored before this change is not a supported
input. Migration 00056 removes every stored deck and deck export, and the
builder discards unsaved changes kept in a tab that no longer validate. No
compatibility reader is kept.

C1 to C12 make Design 0.10.0. R1 to R13 make Report Composition 2.3.0. No
route, token, Core requirement or §15.2 fixture row changes.

**C1. Design: after the paragraph "Version 0.9.0 adds drawing editing … It
changes no token, fixture, or machine projection.", add:**

> Version 0.10.0 adds the Report builder's Phase 8 tools to §13.2: steps,
> dimming, drafted maps from the Incident panel, changed-record markers with
> `Update` and `Keep mine`, highlights, arrows, labels and covers drawn on
> images, a withheld state for a replaced image file, and selection of
> several boxes in drawing editing. It also adds a §8.5 row wording and three
> §14.2 rows, adopted by the maintainer's adoption of report builder unit
> SU-23, recorded in Appendix J. It changes no token, fixture, or machine
> projection.

**C2. Design §13.2: at the end of the paragraph "Every text color of the
slide theme MUST have a contrast ratio of at least 4.5:1 … this rule binds
the choice.", add:**

> Content the analyst dims (Report Composition REQ-RC-107) is exempt from
> these ratios; content left undimmed keeps them.

**C3. Design §13.2: in the paragraph "A diagram block's Mermaid text MUST be
editable in the drawer …", replace its last sentence with:**

> Apart from that message, the reasons a diagram or image is not drawn or
> shown, and the changed-record markers described below, the builder MUST
> NOT warn about, refuse, or mark deck content.

**C4. Design §13.2: replace the paragraph "A flowchart MUST also be editable
as a drawing on the canvas. … the drawer names the first line the editor
cannot read." with:**

> Design contract. A flowchart MUST also be editable as a drawing on the
> canvas. Choosing a selected flowchart block again, or Edit drawing, starts
> drawing editing for that block: each box, group, and arrow becomes a
> focusable control placed over the drawn diagram, and the ribbon shows the
> drawing tools: add box, add group, connect, label, shape, color, line, step,
> dim, delete, and Arrange automatically. Clicking a box, group, or arrow
> selects it; Shift with a click, or Space on the focused part, adds it to the
> selection or takes it out, and selecting an arrow also selects its two
> ends. Connect and the Incident panel's arrow insertion use the first two
> selected boxes, in the order selected. Dragging a box moves it; dragging
> from a box's connector to another box adds an arrow between them. While a
> drag runs, an outline follows the pointer, and the drawing is redrawn when
> the drag ends. Double-click, Enter, or F2 edits the label of the focused
> box, group, or arrow in place. The line tool sets an arrow's line and which
> of its ends have arrowheads: the end, the start, both, or neither. Arrange
> automatically removes every hand placement of the block. Each action is one
> change for Undo, and the Mermaid text in the drawer follows it. A flowchart
> the editor cannot read in full, and every other diagram type, is edited as
> text only: drawing editing is unavailable, and the drawer names the first
> line the editor cannot read.

**C5. Design §13.2: after the paragraph of C4, add:**

> Design contract. The ribbon's Step menu sets the step from which the
> selected block, the selected image mark, or, in drawing editing, the
> selected boxes and arrows appear: `Always shown`, or a step from 1 to one
> past the slide's last step, at most 20. The ribbon's step control shows the
> slide at any of its steps as presenting shows it. While a slide is edited, a
> small step number beside each block, box, arrow, and mark that has a step
> identifies it; the number is a builder control, not slide content, and is
> not drawn in the slide list's thumbnails, in presenting, or in an export.
>
> Design contract. Copy slide and dim the rest, in the ribbon's slide actions
> and the slide list's context menu, inserts a copy of the selected slide
> after it in which every block except the selected one is dimmed and, when
> the selected block is a flowchart in drawing editing, every box of it
> outside the selection is dimmed too. The original slide is unchanged. The
> ribbon's Dim action turns dimming on or off for the selected block or, in
> drawing editing, for the selected boxes. Dimmed content is drawn faded by
> the owner's slide kit and stays editable.

**C6. Design §13.2: at the end of the paragraph "The drawer MUST offer an
Incident panel … Findings appear only when the incident offers the findings
surface.", add:**

> In the Events view each result also has a checkbox, the view offers
> `Select all shown`, and `Draft map` inserts after the selected slide a new
> slide holding a map of the selected events, drawn under the owner's
> drafting rules (Report Composition REQ-RC-143), with the events' key beside
> it, and selects that slide. At most 50 events can be selected; a further
> checkbox stays listed and is announced as unavailable. The drafted slide is
> ordinary deck content.

**C7. Design §13.2: replace the paragraph "An image block MUST load its file
through an Evidence preview handle … the builder MUST NOT show that file by
another path." with:**

> Design contract. An image block MUST load its file through an Evidence
> preview handle and show it with the crop and covers applied to the pixels;
> covered pixels are opaque black, and marks are drawn over the result. The
> crop MUST be adjustable on the canvas and from the block controls. With an
> image block selected, the ribbon offers Highlight, Arrow, Label, and Cover:
> dragging across the image draws a highlight box, an arrow, a label, or a
> cover, and choosing one from the keyboard adds it, focused, in the middle
> of the image. Each mark and cover is then a focusable control that moves
> and resizes by drag or by keyboard and is removed with Delete; a label's
> words are edited in place, and the Color menu sets a mark's color. A new
> cover is drawn as removed pixels at once, never as a box over the original.
> An image block whose file Evidence does not preview MUST be drawn as a
> withheld placeholder of the block's size that shows Evidence's reason; the
> builder MUST NOT show that file by another path. An image block whose file
> was replaced after its crop, covers, and marks were set MUST be drawn as a
> withheld placeholder that says so and offers `Use the new file`, which shows
> the new file under the same crop, covers, and marks for the analyst to
> check.

**C8. Design §13.2: after the paragraph of C7, add:**

> Design contract. When a deck opens, a block holding text copied from a
> record that has changed since the text was copied, updated, or kept carries
> a small marker at its corner, and its slide carries one beside its
> thumbnail in the slide list; both use the stale styling of the
> semantic-state paragraph below, with a non-color cue and the accessible
> name `Changed in the incident`. Selecting the block shows `Changed in the
> incident` in the ribbon, a menu that names each changed record with its
> current text and offers `Update` and `Keep mine`; activating the marker
> opens the same menu. Nothing on the slide changes until the analyst
> chooses. The markers are builder controls, not slide content, and are not
> drawn in thumbnails, in presenting, or in an export.

**C9. Design §13.2: in the paragraph "Every drag action MUST have a keyboard
path …", replace "and inserting a record from the Incident panel." with:**

> inserting a record from the Incident panel, selecting several boxes in a
> drawing, and drawing, moving, and resizing a mark or cover on an image.
> With a mark or cover focused, an arrow key moves it one step, Shift with
> an arrow key moves it further, and Alt with an arrow key resizes it.

**C10. Design §13.2: in the paragraph "Withheld, stale, invalidated,
unauthorized, conflicted, and failed-export states MUST use …", replace
"Withheld, stale, invalidated," with:**

> Withheld, replaced-file, changed-record, stale, invalidated,

**C11. Design §8.5: in row 11, replace "Report builder move, resize, crop,
connect, or insert gesture in progress, by pointer or keyboard" with:**

> Report builder move, resize, crop, connect, mark, cover, or insert gesture
> in progress, by pointer or keyboard

**C12. Design §14.2: after the row "Report builder Incident panel results
settle", add three rows, and give the rows "Report builder drawing change
completes", "Report builder Incident panel results settle" and "Report
builder drawing editing unavailable" their missing leading `|` (editorial):**

> | Report builder map drafted | Polite, once per draft. | `Map drafted` with the number of events, boxes, and lines; no deck or record text. |
> | Report builder changed records found when a deck opens | Polite, once per opening. | The number of slides with changed records; no record text. |
> | Report builder update or keep completes | Polite, once per choice. | `Updated` or `Kept`; no record text. |

**R1. Report Composition §1: after "Version 2.2.0 adds three builder rules for
the drawing editor to REQ-RC-141; it keeps contract major `3`.", add:**

> Version 2.3.0 adds the builder's Phase 8 tools: dimming (`dimmed` on a
> block and `dimmed_boxes` on a diagram, REQ-RC-107), offers to update or
> keep copied text (REQ-RC-106), drafted maps (REQ-RC-143), arrows that wait
> for their ends (REQ-RC-116), and `file_sha256`, which ties an image block's
> crop, covers and marks to the file they were set on (REQ-RC-120,
> REQ-RC-123). A block holds up to 200 sources. The v2 document and contract
> major `3` had not been released, so the new members are part of them under
> a pre-release cutover: a deck stored before 2.3.0 is not a supported input,
> and migration 00056 removes every such deck and its exports.

**R2. Report Composition Table 7-E: after the `step` row, add the row below,
and in the `sources` row replace "0 to 50 entries" with "0 to 200 entries":**

> | `dimmed` | boolean | No | Drawn faded (REQ-RC-107). |

**R3. Report Composition Table 7-F2: after the `reveals` row, add:**

> | `dimmed_boxes` | array of `diagram_ref` | No | Boxes drawn faded (REQ-RC-107). Ordered by UTF-8 bytes; each name once; at most 500. |

**R4. Report Composition Table 7-F3: after the `evidence_record_id` row,
add:**

> | `file_sha256` | `sha256_hex` | No | SHA-256 of the file the crop, covers and marks were set on (REQ-RC-120, REQ-RC-123). |

**R5. Report Composition Table 7-H: replace the `text_sha256` rule "SHA-256
of the copied text's UTF-8 bytes." with:**

> SHA-256 of the field's text, as the builder read it, when the text was
> copied, last updated or last kept (REQ-RC-106).

**R6. Report Composition: replace REQ-RC-106 with the two requirements
below:**

> **REQ-RC-106**
> A `sources` entry records where copied content came from: the record, the
> field, the digest of the field's text as the builder read it, and, for a
> diagram, the box or arrow the content went into. The server MUST check only
> that entries are well formed. Nothing drawn or printed shows them, and no
> server rule depends on them.
>
> When a deck opens, a conforming builder MUST read the current text of every
> source's field through the workbook query's record-ID predicate (Core 01
> REQ-01-720), in one request per record kind for each 100 records. For each
> block with an entry whose field text no longer has its `text_sha256`, or
> whose record is no longer in the incident, it MUST offer `Update` and `Keep
> mine`, and it MUST NOT change the deck until the analyst chooses:
>
> - `Update` puts the record's current text where the builder put the copy:
>   in a text block whose entries all name that record, the text the
>   Incident panel would insert for the record now replaces the block's text;
>   a box or an arrow named by `target` takes the current text as its label,
>   unless its label is a number, which `Update` leaves. The entries then
>   take the current text's digest. `Update` is not offered for a record that
>   is no longer in the incident.
> - `Keep mine` gives the entries the current text's digest and changes
>   nothing else, so the offer returns only when the field changes again. For
>   a record no longer in the incident, it removes that record's entries from
>   the block.
>
> Both are ordinary edits that Undo reverses.
>
> **REQ-RC-107**
> A block whose `dimmed` is true MUST be drawn at 40% opacity. In a
> flowchart, each box named in `dimmed_boxes`, each arrow with a dimmed end,
> and each group whose boxes are all dimmed MUST be drawn at 40% opacity.
> Dimming never hides, moves or resizes anything. A name that is not in the
> drawing is kept and ignored, and for other diagram types `dimmed_boxes` is
> ignored.

**R7. Report Composition REQ-RC-116: after "hidden boxes leave their space.",
add:**

> An arrow is hidden while either of its ends is hidden, and a group while
> all of its boxes are hidden, whatever their own step.

**R8. Report Composition: replace REQ-RC-120 with:**

> **REQ-RC-120**
> The builder MUST show an image block through Evidence's ordinary preview:
> it issues a preview handle for the block's `evidence_record_id` through
> `POST /api/v1/evidence-records/{record_id}/preview-handle`, redeems it, and
> draws the crop, the covers and the marks over the previewed image. It MUST
> draw the image only when the handle's `sha256` equals the block's
> `file_sha256` and the redeemed bytes have that SHA-256. Otherwise the
> record's file is not the one the crop, covers and marks were set on, and
> the builder MUST draw a withheld placeholder that says so and offers `Use
> the new file`, which gives `file_sha256` the current file's SHA-256 and
> keeps the crop, covers and marks for the analyst to check. A handle whose
> `sha256` is `null` withholds the image with no such offer. When the builder
> inserts an image, it takes `file_sha256` from the handle it shows the image
> with. Report Composition adds no image route and stores no image.

**R9. Report Composition REQ-RC-123: after the list item "- the file is PNG,
JPEG or GIF, as its bytes show;", add the item below, and in the reasons
after "its recorded digest)," add "`file_changed` (the file's SHA-256 is not
the block's `file_sha256`),":**

> - the SHA-256 the reader returns equals the block's `file_sha256`;

**R10. Report Composition: replace REQ-RC-142 with:**

> **REQ-RC-142**
> The builder MUST NOT refuse, warn about or mark content for what it says or
> cites. The only notices it gives on content are the small-text warning of
> REQ-RC-114, the reasons a diagram or image is not drawn or shown, and the
> offers of REQ-RC-106 for copied text whose record changed. They appear only
> in the builder, never on a slide as presented or exported.

**R11. Report Composition: after REQ-RC-142, add:**

> **REQ-RC-143**
> A builder that drafts a map from selected Timeline events MUST draw only
> links the incident records, and the same events with the same record states
> MUST give the same document, whatever order they were selected in:
>
> - Events are numbered from 1 by `timeline.activity_sort_ts`, events without
>   one after those with one, ties by `record_id`.
> - An event's ends are the records named by the resolved items of its
>   `timeline.host_refs` and then its `timeline.identity_refs` (Core 01), in
>   each field's served order, each record once. Unresolved items are not
>   drawn.
> - Each end is one box, in order of first appearance, labelled with the
>   item's display text and shaped as the Incident panel inserts a box for
>   that kind of record.
> - An event with exactly two ends is one line between them, labelled with
>   its number and drawn without arrowheads: the record says which records an
>   event involved, not which way it went.
> - Any other event is a circle labelled with its number, joined to each of
>   its ends by a line without a label or arrowheads.
> - A key lists each event on its own numbered line, as the Incident panel
>   inserts the event as text. A key longer than one text block's limits
>   continues in the next block.
> - Every box, line and circle has a `sources` entry for its record with
>   `target` set; the key's entries have `target` `null`.
>
> The map is a flowchart, `flowchart LR`, in a new slide titled `Event map`,
> with the map in an eight-twelfths column and the key, in small text, in a
> four-twelfths column. The draft is ordinary content that nothing marks. The
> builder MUST refuse, naming the limit and changing nothing, a selection of
> more than 50 events or one whose map would hold more than 150 boxes.

**R12. Report Composition Table 13-A: in the row "Positions in a diagram;
marks on a block; covers on an image; sources on a block", replace "500; 50;
50; 50" with "500; 50; 50; 200".**

**R13. Report Composition §16: add to Table 16-A, after `RC-FIX-118`, and to
Table 16-B, after `RC-AC-IMAGE-002`:**

> | `RC-FIX-119` | Thirty selected events with branches, failed attempts, parallel activity, a return, an event with one end and one with three, selected in two different orders. | Each event appears once; every line names its event in `sources`; no line lacks a recorded event; the two drafts are byte-identical. |
> | `RC-FIX-120` | A record copied into a text block and into a box changes, then the deck opens; `Keep mine`, then a reopen; another change, then a reopen; a record deleted. | Each change is offered and nothing on the slide changes until the analyst chooses; after `Keep mine` there is no offer until the next change; the deleted record is offered with `Keep mine` only. |
> | `RC-FIX-121` | A screenshot's file replaced after its covers were set. | The builder shows it withheld with `Use the new file`, and an export fails with `image_unavailable` and `file_changed`. |
> | `RC-FIX-122` | A slide with stepped blocks, a stepped mark, and stepped boxes whose arrows have no step. | Present and the one-page-per-step PDF show the same parts at each step, and no arrow shows before both of its ends. |
> | `RC-FIX-123` | `Copy slide and dim the rest` with a flowchart box selected in drawing editing. | The copy dims the other blocks, the other boxes and their arrows; the original slide is unchanged. |

> | `RC-AC-IMAGE-003` | Covers stay on the file they were set on. | §10 | RC-FIX-121 holds. | A crop, cover or mark is drawn or exported on another file. |
> | `RC-AC-SOURCE-001` | Copies change only by the analyst's choice. | §7 | RC-FIX-120 holds. | Opening a deck changes a slide, or a kept copy is offered again before its record changes. |
> | `RC-AC-MAP-001` | Drafted maps use only recorded links. | §12 | REQ-RC-143 holds for RC-FIX-119. | A line without a recorded event, a drawn direction, or two drafts of one selection that differ. |

## SU-24. Update is offered only where it changes the block

Building BW-8.3 found that REQ-RC-106 as adopted requires `Update` for every
changed record still in the incident, while it defines what `Update` does in
two places only: a text block that one record filled, and a box or arrow
named by an entry. Everywhere else `Update` would only refresh the digest,
which is what `Keep mine` does. That happens for every event in a drafted
map: its line or circle is labelled with the event's number, which `Update`
leaves, and its key holds several events' text, so the key has no one place
for the new text. Two choices that do the same thing mislead an analyst
reading the menu.

This unit offers `Update` only where it changes the block's text or a label,
and says what the opening check covers: content the deck held when it opened,
and records whose read succeeded. A viewer can choose nothing, so a viewer is
offered nothing. For a text block, the copy's entries replace the block's
entries, so a field the copy now includes (an event's time added since) is
checked from then on. Wording only: no member, route, schema or stored data
changes. Report Composition becomes 2.3.1 and Design 0.10.1.

**C1. Report Composition REQ-RC-106: replace "it MUST offer `Update` and
`Keep mine`, and it MUST NOT change the deck until the analyst chooses:"
with:**

> it MUST offer `Keep mine`, and `Update` where the record's current text has
> a place in the block, as below, to an analyst who can edit the deck; it
> MUST NOT change the deck until the analyst chooses. The check covers the
> entries the deck held when it opened; content copied later was read later.
> A record whose read failed is not offered.

**C2. Report Composition REQ-RC-106: replace the `Update` list item with:**

> - `Update` puts the record's current text where the builder put the copy:
>   a text block whose entries all name that record takes the text the
>   Incident panel would insert for the record now, and that copy's entries
>   replace the block's entries; a box or an arrow named by `target` takes
>   the current text as its label, unless its label is a number, which
>   `Update` leaves, and the record's entries take the current text's digest.
>   `Update` is offered only where it would change the block's text or a
>   label, so never for a record no longer in the incident.

**C3. Report Composition §1: after "and migration 00056 removes every such
deck and its exports.", add:**

> Version 2.3.1 offers `Update` only where it changes a block (REQ-RC-106);
> it changes no member or route.

**C4. Design §13.2: in the paragraph "When a deck opens, a block holding
text copied from a record that has changed …", replace "a menu that names
each changed record with its current text and offers `Update` and `Keep
mine`" with:**

> a menu that names each changed record with its current text and offers
> `Keep mine`, and `Update` where the record's text now has a place in the
> block

**C5. Design: add a version history entry 0.10.1: "Report builder change
offers show `Update` only where it changes a block (SU-24). No token,
fixture or machine projection changes."**

## SU-25. Phase 9 review corrections

The Phase 9 review (tracker findings F-04, F-09, F-19 and F-23 to F-29) found
adopted text that the code cannot or should not follow, and places where the
text is unclear. One change adds a rule: F-09 refuses a Gantt chart's
`excludes` statement, because Mermaid walks every day of each task while it
reads a chart that uses one, with no bound on a task's length. A chart of
under 100 bytes held the builder's diagram frame and the renderer for
minutes. Capping task length is not enough: a chart that excludes every
weekday makes Mermaid try 10,000 days per task. `excludes` is a scheduling
feature (working days), which an incident's timeline does not need; without
it, `includes` changes nothing. Every other change is wording for what the
code already does. No route, schema or stored data changes; a stored deck
that uses `excludes` saves as before, and its export fails naming the slide.
Report Composition becomes 2.3.2, Design 0.10.2.

**C1 (F-04). Core 01 REQ-01-478b: replace "It is a singleton read:
pagination and other query members fail with `invalid_pagination_request`."
with:**

> It is a singleton read: pagination members fail with
> `invalid_pagination_request` and `reason_code='pagination_not_supported'`,
> as on `GET /api/v1/releases/{release_id}`.

**C2 (F-23). Core 01 REQ-01-479: replace "The snapshot and release route
family MUST use only `invalid_snapshot_request`, `snapshot_not_found`,
`snapshot_source_boundary_conflict`, `invalid_release_request`,
`release_not_found`, `release_state_conflict`, `release_approval_rejected`,
and `release_render_failed`." with:**

> The snapshot and release route family MUST use only
> `invalid_snapshot_request`, `snapshot_not_found`,
> `snapshot_source_boundary_conflict`, `invalid_release_request`,
> `release_not_found`, `release_state_conflict`, `release_approval_rejected`
> and `release_render_failed`, with the common `invalid_pagination_request`
> and `invalid_list_query` of its reads and the release list's
> `incident_not_found`.

**C3 (F-24). Report Composition Table 13-A: replace the row "Positions in a
diagram; marks on a block; covers on an image; sources on a block | 500; 50;
50; 200" with:**

> | Positions in a diagram; dimmed boxes in a diagram; marks on a block; covers on an image; sources on a block | 500; 500; 50; 50; 200 |

**C4 (F-24). Report Composition REQ-RC-022a: after "a `line_text` of 0 to
200 scalar values.", add:**

> A longer title is not a document limit: it fails as every other invalid
> request member does, with `composition_schema_invalid` naming `title`.

**C5 (F-26). Report Composition Table 4-C: in the `diagram_ref` row replace
"without controls or whitespace" with "without Unicode controls (general
category `Cc`) or whitespace"; in the `line_text` row replace "without C0 or
C1 controls" with "without Unicode controls (general category `Cc`: C0,
U+007F and C1)"; in the `client_txn_id` row replace "without C0 or C1
controls, as Core 01 REQ-01-166b defines it for Incidents" with "without
Unicode controls (general category `Cc`)".**

**C6 (F-27). Report Composition REQ-RC-027: replace "Retiring a deck ends
its editing and its exporting." with:**

> Retiring a deck ends its editing and refuses new exports (REQ-RC-027a). An
> export Job already running finishes, and its export is kept with the
> deck's others.

**C7 (F-28). Report Composition REQ-RC-135: replace "The Job shows progress
in slides drawn and can be canceled as Core 01 common Jobs are." with:**

> The Job counts its progress in slides: the total is the number of slides
> to draw, and the count reaches it when the render ends. It can be canceled
> as Core 01 common Jobs are.

**C8 (F-09). Report Composition Table 9-A: after the row for `url(`, add:**

> | A Gantt chart's `excludes` statement | `excludes` | Mermaid walks every day of each task while it reads the chart, with no bound on a task's length. |

**C9 (F-19). Report Composition REQ-RC-121: replace "MUST be drawn as a
withheld placeholder with Evidence's reason." with:**

> MUST be drawn as a withheld placeholder with Evidence's reason; a slide
> presented gives no reason (REQ-RC-142), and its placeholder is an empty
> space of the image's size.

**C10 (F-29). Report Composition REQ-RC-114: replace "the builder MUST say
so and offer to split the slide." with:**

> the builder MUST say so, and offer to split the slide when the diagram
> shares it.

**C11 (F-29). Report Composition REQ-RC-120: replace "When the builder
inserts an image, it takes `file_sha256` from the handle it shows the image
with." with:**

> When the builder inserts an image, it takes `file_sha256` from a preview
> handle it issues for the record as it inserts it.

**C12 (F-29). Report Composition REQ-RC-143: replace "Every box, line and
circle has a `sources` entry for its record with `target` set" with:**

> Every box, every line between an event's two ends and every circle has a
> `sources` entry for its record with `target` set; the lines that join a
> circle to its ends have none, since the circle's entry names their event

**C13 (F-25). Core 04 AC-682: replace "and an export of a deck holding it
fails naming the slide without a PDF." with:**

> and an export of a deck holding a diagram over a Table 9-A count fails
> naming the slide without a PDF. Saving refuses Mermaid text over the §13
> limit (REQ-RC-150), so no stored deck holds it.

**C14 (F-29). Design §13.2: replace "A flowchart the editor cannot read in
full, and every other diagram type, is edited as text only: drawing editing
is unavailable, and the drawer names the first line the editor cannot
read." with:**

> A flowchart the editor cannot read in full, and every other diagram type,
> is edited as text only and drawing editing is unavailable; for a flowchart
> the drawer names the first line the editor cannot read.

**C15. Report Composition §1: after the 2.3.1 note, add:**

> Version 2.3.2 refuses a Gantt chart's `excludes` statement (Table 9-A) and
> corrects wording found in review; it changes no member or route.

**C16. Design: add a version history entry 0.10.2: "Report builder wording
from the Phase 9 review (SU-25). No token, fixture or machine projection
changes."**

## SU-26. Export memory and storage bounds

Open decision Q14 (tracker finding F-30) found two unbounded costs of deck
exports. First, memory: REQ-RC-123 bounds a source image at 40 million pixels
whatever its sample depth, so a 16-bit PNG of that size decodes to 320 MB of
pixels before the export copies the kept area and encodes it, and an export
attempt also holds its source file, its exported images (up to 100 MiB) and the
PDF (up to 250 MiB). REQ-RC-131 lets the worker run eight attempts per process,
while Core 04's reference deployment gives the application 2 GiB. Second,
storage: each deck keeps its newest 20 exports of up to 250 MiB each, and an
incident's decks are not counted together.

The maintainer's answer "Draft SU-26 now (Recommended)" accepted bounding a
source image by its decoded size, 160 MiB read from the header before decoding,
and capping the PDF bytes an incident stores, refusing a new export once the
cap is reached. This unit states both, and adds a third change that the memory
bound needs: the export worker runs one attempt at a time per process, as
Network Flow's graph materialization already does, because a per-image bound
alone leaves eight attempts able to hold several GiB.

An 8-bit image of 40 million pixels decodes to 160 MB and stays admitted; only
16-bit images above 20 million pixels are newly withheld, in the builder as in
the export. The storage cap is checked when an export starts, so stored PDFs can
exceed it by at most the four running exports. Report Composition becomes
2.4.0 and Extensions 0.14.15. No route, schema or stored data changes; a new
Table 15-A code is added.

**C1. Report Composition REQ-RC-123: replace "the image's header declares at
most 40 million pixels, and the file is within Evidence's preview size
ceiling." with:**

> the image's header declares at most 40 million pixels, or 20 million when
> its samples are 16-bit, so that its decoded pixels take at most 160 MiB, and
> the file is within Evidence's preview size ceiling.

**C2. Report Composition REQ-RC-130: replace "refuse when the incident already
holds four running export Jobs, with `409` and
`composition_export_limit_exceeded`;" with:**

> refuse when the incident already holds four running export Jobs, with `409`
> and `composition_export_limit_exceeded`; refuse when the PDFs of the
> incident's stored exports hold 5 GiB or more in all, with `409` and
> `composition_export_storage_exceeded`;

**C3. Report Composition REQ-RC-131: replace "and runs at most eight attempts
per process, as Extensions EXT-AC-159 bounds existing workers." with:**

> and runs one attempt at a time per process (Extensions EXT-AC-159): an
> attempt may hold its source file, a decoded image, the exported images and
> the PDF, about half a GiB at the §13 limits.

**C4. Report Composition Table 13-A: replace the row "| Source image | 40
million pixels, and Evidence's preview size limit |" with the first row below,
and after the row "| Export Jobs running per incident | 4 |" add the other
two:**

> | Source image | 40 million pixels, or 20 million at 16-bit samples, and Evidence's preview size limit |
> | Export attempts per process | 1 |
> | PDF bytes stored per incident | An export starts only below 5 GiB |

**C5. Report Composition Table 15-A: after the row for
`composition_export_limit_exceeded`, add:**

> | `composition_export_storage_exceeded` | `409` | The incident's stored exports hold 5 GiB of PDF or more. |

**C6. Report Composition Table 16-A (behavior scenarios): in `RC-FIX-109` replace "and an
image declaring too many pixels" with "an image declaring too many pixels and a
16-bit PNG declaring 21 million pixels"; after `RC-FIX-123` add:**

> | `RC-FIX-124` | An incident whose stored exports hold 5 GiB of PDF, then the same incident after one export is deleted. | The first refuses a new export with `composition_export_storage_exceeded` and admits no Job; the second admits it. |

**C7. Report Composition §1: after the 2.3.2 note, add:**

> Version 2.4.0 bounds a 16-bit source image at 20 million pixels
> (REQ-RC-123), runs one export attempt per process (REQ-RC-131) and refuses
> a new export while an incident's stored exports hold 5 GiB (REQ-RC-130); it
> adds Table 15-A code `composition_export_storage_exceeded` and changes no
> member or route.

**C8. Extensions EXT-AC-159: replace "enforce maximum `1` for Network Flow
graph materialization and `8` for existing workers" with:**

> enforce maximum `1` for Network Flow graph materialization and Report
> Composition's deck export (`snapshot_reporting.composition_export_worker_v1`)
> and `8` for the other existing workers

**C9. Extensions §1: before the 0.14.14 note, add:**

> Version `0.14.15` is adopted/current by the maintainer's adoption of report
> builder unit SU-26, recorded in Appendix J. It is a coordinated patch:
> EXT-AC-159 bounds `snapshot_reporting.composition_export_worker_v1` at one
> active attempt per process, as Report Composition 2.4.0 REQ-RC-131 requires.
> No contract major, route or schema changes.

## SU-27. Progressive JPEG bound

The audit of the uncommitted work found that SU-26's 160 MiB bound on a source
image's decoded pixels does not bound a progressive JPEG. Go's progressive
decoder keeps every DCT coefficient, four bytes a sample, until the last scan,
then decodes the pixels and converts them for drawing. Measured peaks of the
export's image step, over its starting heap:

| Image | Peak |
| --- | --- |
| 20 million pixels, 16-bit PNG (SU-26's case) | 231 MiB |
| 40 million pixels, baseline JPEG, full colour | 300 MiB |
| 40 million pixels, progressive JPEG, full colour | 766 MiB |

This unit bounds a progressive JPEG by its samples, read from its frame header
before decoding: the sum over its components of the component's width and
height at its sampling (ITU-T T.81 A.1.1). At 30 million samples the
coefficients take at most 120 MB. Measured at that bound, a full-colour image
of 10 million pixels peaks at 192 MiB, a 4:2:0 image of 20 million pixels at
143 MiB, and a grey image of 30 million pixels at 278 MiB, all below the
300 MiB a baseline JPEG already reaches. Baseline JPEG, PNG and GIF keep their
bounds.

The builder applies the same bound, so an image it withholds is one the export
refuses, with the same reason `too_large`. Both read a JPEG by its marker
segments, as the builder already did. A file whose segments do not follow one
another is not one this subsystem reads, because junk between segments could
hide a progressive frame header. Such a file is refused as `unsupported_type`;
the builder already refused it, while Go's decoder skipped the junk. Report
Composition becomes 2.5.0. No route, schema, stored data or error code changes.

**C1. Report Composition REQ-RC-123: replace "the image's header declares at
most 40 million pixels, or 20 million when its samples are 16-bit, so that its
decoded pixels take at most 160 MiB, and the file is within Evidence's preview
size ceiling." with:**

> the image's header declares at most 40 million pixels, or 20 million when
> its samples are 16-bit, so that its decoded pixels take at most 160 MiB; a
> progressive JPEG's frame header declares at most 30 million samples, summed
> over its components at their sampling, so that its coefficients take at
> most 120 MB; a JPEG is read by its marker segments, each following the last;
> and the file is within Evidence's preview size ceiling.

**C2. Report Composition Table 13-A: replace the row "| Source image | 40
million pixels, or 20 million at 16-bit samples, and Evidence's preview size
limit |" with:**

> | Source image | 40 million pixels, or 20 million at 16-bit samples; 30 million samples for a progressive JPEG; and Evidence's preview size limit |

**C3. Report Composition Table 16-A: in `RC-FIX-109` replace "and a 16-bit PNG
declaring 21 million pixels" with ", a 16-bit PNG declaring 21 million pixels
and a full-colour progressive JPEG declaring 11 million pixels".**

**C4. Report Composition §1: after the 2.4.0 note, add:**

> Version 2.5.0 bounds a progressive JPEG source image at 30 million samples
> and reads a JPEG by its marker segments (REQ-RC-123); it changes no member,
> route or error code.
