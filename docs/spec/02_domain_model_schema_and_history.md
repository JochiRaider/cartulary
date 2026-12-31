# Cartulary Normative Core 02: Domain Model, Schema, and History

## 1. Domain-model goals

**REQ-02-001**
Cartulary MUST separate:

- raw capture from canonical entities,
- incident data from optional reference packs and derived overlays,
- authoritative source state from denormalized workbook projections.
Profiles: base, reference_pack
Verified by: profile gate

**REQ-02-002**
The domain model MUST preserve rough capture while enabling progressive normalization, typed relationships, revision history, rollback, and export derivation.
Profiles: base
Verified by: profile gate

## 2. Core record types

**REQ-02-003**
The base profile MUST support the following core objects:

- **Incident**: workspace boundary.
- **Record envelope**: common identity, version, attribution, and delete state.
- **Timeline event**: primary capture unit.
- **Host**: canonical or stub device or host record.
- **Identity**: canonical or stub account or persona record.
- **Party**: incident-scoped person, team, organization, distribution list, or other stakeholder record used for stable coordination identity.
- **Artifact**: structured text object including notes, queries, excerpts, exports, hypotheses, communications logs, handoffs, status reviews, lessons, and other source-preserving analyst material.
- **Task request**: owned unit of work or request with lifecycle state.
- **Decision**: owned incident-scoped rationale-bearing decision record.
- **Indicator**: canonical incident-scoped linkable value or pattern.
- **Evidence record**: user-facing evidence envelope that may later reference a blob.
- **Object blob**: storage metadata for binary content.
- **Entity mention**: rough textual reference captured before canonical resolution.
- **Indicator observation**: source-bound occurrence of an indicator value or pattern inside another record field.
- **Indicator lifecycle interval**: append-only incident-scoped state window attached to a canonical indicator.
- **Compromise assessment**: incident-scoped assessment record about a host or identity.
- **Record link**: typed relationship between two records.
- **Tag**: lightweight incident-scoped label.
- **Reference pack**: versioned optional vocabulary, framework, or enrichment dataset.
- **View schema**: contract for a built-in sheet or system view.
- **Saved view**: workbook configuration over a projection or view schema.
- **User workbook preferences**: incident-scoped per-user startup surface preference.
- **Incident workbook preferences**: incident-wide fallback startup surface preference.
Profiles: base, reference_pack
Verified by: AC-277

**REQ-02-258**
Inspector configuration is view-schema metadata. It is not incident source state, not a first-class incident record, not an artifact subtype, not a saved view, not a workflow record, and not an inspector-state record family. Inspector actions MUST read, create, update, delete, restore, roll back, merge, supersede, resolve, dismiss, attach, detach, link, or pivot only through existing Core-owned record families, typed links, evidence records, entity mentions, indicator observations, task requests, decisions, parties, artifacts, history, and route contracts. The base profile MUST NOT introduce a generalized workflow engine, hidden sub-workspace, record-specific ACL system, or mandatory forms-first capture path to support inspector behavior. Core 01 §7.4 owns emitted feature-group registry content; this section owns only the source-state boundary and no-new-record-family rule.
Profiles: base
Verified by: AC-453

**REQ-02-272**
A record-context entry under Core 01 REQ-01-711 is registry metadata. It is not incident source state, not a
record family, not a typed link, not an artifact subtype, not a saved view, and
not a workflow or inspector-state record. Opening an entry MUST NOT create,
update, or delete any record, link, mention, observation, or history entry. Any
later change is made by the destination owner through that owner's existing
record families and route contracts.
Profiles: base
Verified by: AC-624

## 3. Record envelope contract

**REQ-02-004**
Every user-visible first-class record MUST own one record-envelope row.
Profiles: base
Verified by: profile gate

**REQ-02-005**
The record envelope MUST include, at minimum:

- stable `record_id`,
- owning `incident_id`,
- `record_type`,
- creation attribution,
- update attribution,
- current `row_version`,
- soft-delete state.
Profiles: base
Verified by: profile gate

**REQ-02-262**
The current-profile first-class record-type registry is closed to exactly
`timeline_event`, `host`, `identity`, `party`, `indicator`, `artifact`,
`task_request`, `decision`, `evidence`, and `assessment`. Every one of these
types consumes exactly one current record envelope. A later Core or adopted
extension-profile revision MAY add a first-class record type only by assigning
its domain meaning, source owner, envelope behavior, history consequences,
view or route consequences where applicable, portability source family and
subtype-presence contribution, and conformance evidence in the same adoption.
Implementation packaging, a database row, a projection, or an unadopted
provider MUST NOT widen the registry.
Profiles: base, incident_portability
Verified by: AC-509..AC-510, AC-513..AC-514

**REQ-02-007**
Internal users, auth-provider identities, sessions, incident memberships, local-account credential lifecycle state, and first-deployment-admin bootstrap-completion state are authoritative normalized administrative state but are not user-visible first-class incident records. They MUST NOT consume `record_id` values, MUST NOT be modeled as generic record-envelope rows, MUST NOT be the target of workbook row-mutation routes.
Profiles: base
Verified by: AC-343, AC-346

**REQ-02-008**
User-account, incident-membership, and successful first-deployment-admin bootstrap mutations MUST remain auditable, but they MUST use a dedicated deployment-local administrative audit substrate rather than incident `change_set` or `record_revisions` rows.
Profiles: base
Verified by: AC-343, AC-346

## 4. Normalized versus flexible data

### 4.1 Normalized data

**REQ-02-009**
The following data classes MUST remain normalized structured state:

- incidents, users, and memberships,
- primary records,
- typed links,
- tags,
- revisions and change sets,
- blob metadata,
- canonical host, identity, and indicator fields,
- indicator observations and indicator lifecycle intervals,
- compromise assessments,
- reference-pack manifests, activation state, attestation metadata, and type registries,
- view schemas, saved views, and workbook preference objects,
- promoted operational fields on incident, host, identity, party, task-request, indicator, and evidence surfaces as defined in §4.4, §4.5, and §19,
- snapshot descriptors, canonical export-model metadata, versioned template-contract metadata, versioned redaction-profile metadata, redaction manifests, and artifact release records when the Snapshot and Reporting Extension Profile is implemented.
Profiles: base, snapshot_reporting, reference_pack
Verified by: AC-097..AC-101, AC-277

### 4.2 Flexible data

The following MAY remain flexible or extensible:

- bounded normalized source provenance attached to Timeline records,
- `custom_attrs` on major record types,
- free-text details and notes,
- low-frequency incident-specific metadata that is not promoted by §4.4 and §4.5.

### 4.3 JSONB discipline

JSONB MAY be used for:

- raw import remnants,
- optional enrichment metadata,
- low-frequency custom fields,
- normalized saved-view query state,
- saved-view layout configuration.

**REQ-02-010**
JSONB MUST NOT be the authoritative storage for:

- timestamps used for sorting,
- canonical names or primary identifiers,
- record relationships,
- evidence metadata required for retrieval,
- saved-view identity, scope, ownership, or startup/default surface selection,
- any field that requires reliable filtering or indexing at operational scale.
Profiles: base
Verified by: AC-097..AC-101, AC-360

Saved-view `query_json` MAY remain in JSONB only when it stores the canonical persisted user query state defined by Core 01 §3.3.5.2 rather than the route's applied effective sort. Persisted `query_json` MUST use only top-level members `sort`, `filters`, and optional `group_by`; `sort` and `filters` MUST always be arrays and MUST use `[]` as the only canonical stored representation of no user override or no filters; inactive grouping omits `group_by`; `group_by` MUST NOT be stored as JSON `null`; and `record_id` and `row_version` MUST NOT appear anywhere in `query_json`. Persisted `query_json.sort` stores only the normalized user sort override list; comparator policy, sortable-field eligibility, applied default-tail expansion, and response-side `meta.query` semantics remain owned by Core 01. Saved-view `layout_json` MAY remain in JSONB only when it stores the canonical `cartulary.layout.v2` object defined by Core 01 §3.3.5.2. Persisted `layout_json` MUST NOT remain `{}` after a conformant write. Breaking changes to shared-layout semantics require a new `layout_schema_id` rather than silent reinterpretation of persisted v1 keys. Neither `query_json` nor `layout_json` MAY be the authoritative source for saved-view identity, scope, ownership, authorization, or startup/default surface selection.

**REQ-02-011**
Multi-valued relationships MUST NOT remain only in `custom_attrs` or other JSONB fields. They MUST use typed link rows or dedicated child tables. Scalar convenience projections MAY exist, but they MUST NOT be the authoritative relationship store.
Profiles: base
Verified by: AC-097..AC-101

### 4.4 Promotion rule for recurrent incident-specific fields

**REQ-02-012**
A field MUST be promoted from `custom_attrs` or other JSONB storage to first-class structured state when both of the following are true:

- the field recurs across independent SoD-style incident workbooks or equivalent real-world incident trackers,
- analysts need the field for deterministic sort, filter, join, lifecycle tracking, dedupe, queueing, or reporting.
Profiles: base
Verified by: AC-097..AC-101

Rationale: A field stays flexible when it is low-frequency, framework-specific, integration-specific, presentation-only, or better modeled as a typed link or child record.

**REQ-02-013**
A promoted field MUST be available as named structured state on the authoritative record model or on a deterministic projection derived from authoritative structured inputs. It MUST NOT require JSON parsing of `custom_attrs`, scans of raw note text, or scans of raw evidence text on the hot path.
Profiles: base
Verified by: AC-097..AC-101

### 4.5 Current-profile promoted field sets

**REQ-02-014**
The current profile closes the incident-specific custom-metadata question with the following minimum promoted field sets. An implementation MAY add more structured fields. It MUST NOT demote these fields into JSONB-only storage.
Profiles: base
Verified by: AC-097..AC-101, AC-211..AC-214

**REQ-02-015**
The incident record MUST expose, as structured state:

- `description`,
- `severity`,
- `tlp`,
- `current_phase`,
- `primary_external_case_ref`.
Profiles: base
Verified by: AC-097..AC-101, AC-211..AC-214

**REQ-02-016**
An incident MUST also persist a first-class `incident_key`. The deployment MUST enforce deployment-wide uniqueness on the canonical `incident_key` form produced by trimming leading and trailing Unicode whitespace and applying Unicode NFC normalization. The implementation MAY store that canonical form explicitly or derive it through an equivalent deterministic uniqueness mechanism.
Profiles: base
Verified by: AC-097..AC-101, AC-211..AC-214

Core 01 §3.3.5.3 owns the public incident resource, create contract, metadata patch contract, writable-string bindings, and omitted-versus-`null` behavior. That contract also fixes `title`, `status`, attribution fields, timestamps, `incident_version`, and `closed_at` as first-class incident state. This section owns only the persistence minimum that these incident metadata fields remain structured state rather than JSON-only payload.

**REQ-02-017**
The `task_request` model MUST expose, as structured state:

- `priority`,
- `task_kind`,
- optional `workstream`,
- optional `due_at`,
- optional `requester_party_id`,
- optional `requester_party_text`,
- optional `blocked_reason`,
- optional `completed_at`,
- optional `external_ticket_ref`.
Profiles: base
Verified by: AC-097..AC-101, AC-211..AC-214, AC-278, AC-318

**REQ-02-018**
The current `host` record type is the structured home for recurrent asset-scoping fields. A host record MUST expose, as structured state:

- `location`,
- `os_platform`,
- `business_owner`,
- `criticality`,
- `containment_status`.
Profiles: base
Verified by: AC-097..AC-101, AC-211..AC-214

**REQ-02-019**
An `identity` record MUST expose, as structured state:

- `privilege_level`,
- `mfa_state`,
- `reset_status`.
Profiles: base
Verified by: AC-097..AC-101, AC-211..AC-214

**REQ-02-020**
The canonical indicator model and indicator system-view contract MUST expose, as structured state:

- observation-derived `first_observed_at`,
- observation-derived `last_observed_at`,
- `defanged_value` when applicable,
- optional `hash_algorithm`,
- optional `hash_value`.
Profiles: base
Verified by: AC-097..AC-101, AC-211..AC-214

**REQ-02-021**
An evidence record or its deterministic joined projection from authoritative object metadata MUST expose, as structured state:

- `requested_at`,
- `received_at`,
- `storage_ref`,
- `blob_hash`,
- optional `collector_party_id`,
- `collector_party_text`,
- optional `source_party_id`,
- `source_party_text`.
Profiles: base
Verified by: AC-097..AC-101, AC-211..AC-214, AC-278, AC-280, AC-318

**REQ-02-022**
The current profile standardizes a standalone incident-scoped `party` record as the stable coordination-identity substrate for requester, collector, source, audience, attendee, and similar party-like references. `party_id` is the only stable base-profile party-reference shape. `user_id`, auth-provider identity, email text, or other ad hoc identifiers MUST NOT be treated as equivalent stable party references. When requester, collector, or source surfaces preserve raw or source wording, that wording MUST remain in first-class structured text fields alongside any optional `*_party_id` link. These fields MUST NOT live only in `custom_attrs`.
Profiles: base
Verified by: AC-097..AC-101, AC-211..AC-214, AC-277..AC-280, AC-318

**REQ-02-023**
If the implementation exposes structured findings, communications logs, investigative queries, or forensic keywords as dedicated surfaces or typed artifact subtypes, their defining fields MUST also be structured state rather than JSON-only payload:

- findings: `kind`, `state`, `confidence_score`, `owner_user_id`, optional `closed_at`,
- communications logs: `comm_type`, `audience`,
- investigative queries: `query_id`, `platform`, `purpose`, `query_text`, `created_by_user_id`,
- forensic keywords: `keyword_id`, `pattern`, `reason`.
Profiles: base
Verified by: AC-097..AC-101, AC-211..AC-214

The following are not first-class fields of the base profile. They remain flexible or separately modeled unless a profile standardizes them:

- framework-specific overlays such as ATT&CK, D3FEND, VERIS, kill-chain, or procedure mapping,
- threat-intel enrichment such as `asn`, `geo`, or `reputation`,
- campaign, attribution, or reporting-specific metadata such as `intrusion_set`, `threat_actor_name`, `target_country`, or `target_sector`,
- presentation-only flags such as `visual`, `pin`, or similar UI-state markers,
- long governance or free-text metadata such as bridge details, legal-hold narrative, confidentiality narrative, working-hours text, or notification-scope text.

## 5. Partial and uncertain data

**REQ-02-024**
The implementation MUST permit rough and uncertain input.
Profiles: base
Verified by: AC-406

At minimum:

- the Timeline v2 visible operational fields MAY be null,
- Activity Date text MAY be unparseable or incomplete without invalidating the Timeline row,
- MITRE, Device/Object, IP Address, RAW Activity, and Data Source source text MAY remain unresolved or unlinked,
- confidence MAY be unset,
- `timeline.raw_activity_text` MAY remain unstructured source-preserved text when a timeline event captures verbatim or excerpted source material.

**REQ-02-025**
The system MUST preserve original rough capture even after later normalization or resolution.
Profiles: base
Verified by: AC-406

**REQ-02-025A**
A `timeline_event` MUST persist the ten Timeline v2 visible operational fields from Core 01 §7.4.1 as structured state, not only in `custom_attrs`, source-provenance rows, JSONB extension payloads, projection-only columns, or label-derived mappings. The fields are `date_entered_text`, `analyst_text`, `mitre_stage_text`, `device_object_text`, `ip_address_text`, `activity_utc_text`, `activity_local_text`, `raw_activity_text`, `activity_synopsis_text`, and `data_source_text`. Derived MITRE, entity, indicator, tag, evidence, conversion, or link records MUST NOT overwrite these source-preserved text fields.

A Timeline mutation that requires both its Records envelope and typed source row
MUST acquire the envelope lock before the typed-row lock in the same borrowed
transaction. A coordinator protecting several existing Timeline envelopes MUST
acquire that envelope set in canonical record-ID order before locking their typed
rows. Single-row and coordinated mutations MUST use this same relative order.
After waiting, admission MUST use the current envelope and typed source, including
current incident, deletion, version and capture state. This rule does not require
a source-only provenance append to acquire an envelope it does not otherwise use;
it MUST NOT subsequently acquire one in the reverse order. Exact committed replay
retains its precedence over fresh mutation admission.
A standalone interactive Timeline create MUST prepare the complete set of existing
reference envelopes before its first reference admission or mutation. The set is
the union of explicit Host/Identity targets, attached Evidence additions, and
initially unique automatic-resolution candidates across both Mention fields. It
MUST acquire this deduplicated set through Records-owned `FOR NO KEY UPDATE` locks
in canonical record-ID order. Preparation MUST NOT reorder action validation,
collection mutation, or history emission, and a lock alone MUST NOT admit an
ineligible reference. The new source identity is private to the creating transaction
and is not an existing reference endpoint in this preparation set.
Ordinary and applied-conflict Timeline patches, coordinated clipboard/bulk writes,
and direct Entity Mention lifecycle actions MUST use the same complete-set order.
Their prepared set MUST also include all existing source envelopes, current previous
resolved targets of addressed Mentions, and attached Evidence removal targets.
A coordinated write MUST prepare the union across all its rows before acquiring
any typed source or Mention lock. Locks acquired for preparation MUST NOT be
upgraded to envelope `FOR UPDATE` locks; non-key source changes use the retained
`FOR NO KEY UPDATE` protection. Preparation MUST NOT substitute for ordinary
current-state, authorization, transition or target validation.
Timeline supersession with an explicit replacement MUST prepare the union of
the superseded source and replacement envelopes in this same canonical non-key
order before locking either typed source. Both identities are request-defined;
replacement eligibility MUST use its current protected state after waiting.
Read-only discovery of source/reference facts is provisional. After acquiring the
set, the coordinator MUST verify that the source or Mention version governing that
discovery remains current. If it changed, the coordinator MUST roll back that
attempt before preparing again; it MUST NOT acquire an undiscovered target while
retaining the old set. This retry is limited to preparation-version change, MUST
obey caller cancellation, and MUST preserve the request's initial automatic-match
decisions. Ordinary failures and completed writes MUST NOT be retried by this rule.
Profiles: base
Verified by: AC-444, AC-448, AC-452

## 6. Mention, stub, and entity-origin contract

### 6.1 Separation invariant

An unresolved mention is **not** a low-quality entity.

**REQ-02-026**
An `entity_mention` is an observation tied to a source record and field. A stub entity is a host or identity record with its own `record_id` and lifecycle. The implementation MUST keep these object types separate.
Profiles: base
Verified by: AC-019, AC-188..AC-190, AC-221..AC-223

**REQ-02-027**
The same source-observation-versus-canonical-record separation MUST apply to indicators. An `indicator_observation` is a source-bound occurrence tied to a record and field. A canonical `indicator` is a first-class record with its own identity and lifecycle.
Profiles: base
Verified by: AC-019, AC-188..AC-190, AC-221..AC-223

### 6.2 Binding modes

**REQ-02-028**
Every entity-bearing field in a view contract, import mapping, or API contract MUST declare `entity_binding_mode` with one of the following values:

- **`mention_origin`**: the field captures an observed reference within another record. The write path MUST create `entity_mentions`. It MUST NOT implicitly create host or identity records.
- **`entity_origin`**: the field creates or updates a host or identity record directly. The write path MUST create or upsert a host or identity record. It MUST NOT synthesize `entity_mentions` unless the action is explicitly anchored to an existing mention.
Profiles: base
Verified by: AC-118, AC-188..AC-190, AC-221..AC-223

**REQ-02-029**
Binding behavior MUST depend on the contract, not on the visible column header.
Profiles: base
Verified by: AC-118, AC-188..AC-190, AC-221..AC-223

### 6.3 Required binding behavior by context

| Context | Binding mode | Required behavior | Requirement ID | Profiles | Verified by |
| --- | --- | --- | --- | --- | --- |
| Timeline, Notes, and other non-entity record cells that reference hosts or identities | `mention_origin` | MUST persist a raw `entity_mention`; MUST NOT auto-create a stub entity; MAY return candidate matches | REQ-02-030 | base | AC-019..AC-020, AC-022, AC-028..AC-029, AC-188..AC-190, AC-201, AC-221..AC-225 |
| Clipboard paste into non-entity sheets | `mention_origin` | MUST create one mention per observed cell value and source row; MUST NOT coalesce repeated mentions or auto-create stubs | REQ-02-031 | base | AC-019..AC-020, AC-022, AC-028..AC-029, AC-188..AC-190, AC-201, AC-221..AC-225 |
| XLSX, CSV, or API import mapped into non-entity records | `mention_origin` | MUST preserve mentions as mentions; MUST attach import provenance; MUST NOT auto-create stubs during ingest | REQ-02-032 | base, import | AC-019..AC-020, AC-022, AC-028..AC-029, AC-188..AC-190, AC-201, AC-221..AC-225, AC-393 |
| Inspector action `Resolve` to existing entity | `mention_origin` | MUST resolve the selected mention to an existing entity; MUST keep the raw mention unchanged | REQ-02-033 | base | AC-019..AC-020, AC-022, AC-028..AC-029, AC-188..AC-190, AC-201, AC-221..AC-225 |
| Inspector action `Create host` or `Create identity` from a mention | `mention_origin` plus explicit create | MUST create a stub if no unique exact-match entity exists; MUST keep the mention; MUST resolve the selected mention to the created stub | REQ-02-034 | base | AC-019..AC-020, AC-022, AC-028..AC-029, AC-188..AC-190, AC-201, AC-221..AC-225 |
| Direct row creation or paste on Hosts or Identities sheets | `entity_origin` | MUST create or upsert a host or identity record; a created record MUST start in `stub` state, whether or not its identifiers are complete (REQ-02-274) | REQ-02-035 | base | AC-019..AC-020, AC-022, AC-028..AC-029, AC-188..AC-190, AC-201, AC-221..AC-225 |
| Entity-primary imports such as Systems/Hosts or Accounts/Identities mappings | `entity_origin` | MUST upsert an existing entity on a unique exact match; otherwise MUST create a stub; MUST preserve source values as provenance plus server-classified identifier state; for host or identity seed values in the exact-match classes named by REQ-02-060, that preserved state MUST participate as `exact_match_reuse`; other preserved seed values MUST be `provenance_only`; MUST NOT auto-merge pre-existing entities | REQ-02-036 | base | AC-019..AC-020, AC-022, AC-028..AC-029, AC-188..AC-190, AC-201, AC-221..AC-225 |

### 6.4 Suggestion boundary

**REQ-02-037**
Automatic background matching MAY suggest candidates or pre-fill a resolution UI. It MUST NOT create stubs or merge entities without either:

- an explicit `entity_origin` contract, or
- an explicit analyst action.
Profiles: base
Verified by: AC-020, AC-028..AC-029

**REQ-02-038**
Creating a stub from one mention MUST resolve only that selected mention by default. Bulk resolution of sibling mentions MUST be a separate explicit action.
Profiles: base
Verified by: AC-020, AC-028..AC-029

### 6.5 Entity-mention lifecycle

**REQ-02-039**
`entity_mentions.resolution_status` MUST use the closed vocabulary `unresolved`, `resolved`, and `dismissed`.
Profiles: base
Verified by: AC-188..AC-190, AC-221..AC-225

**REQ-02-040**
- **`unresolved`**: the mention remains a source-bound observation awaiting analyst action. It participates in unresolved-mention flags and resolution queues.
- **`resolved`**: the mention remains a source-bound observation bound to an existing entity through resolution metadata such as `resolved_record_id`. The raw mention and normalized mention text remain preserved alongside the canonical link.
- **`dismissed`**: the mention remains preserved for provenance and history, but it is excluded from active resolution work. A dismissed mention MUST retain `raw_text`, `normalized_text`, stable row identity, source locator, and other provenance, MUST clear active resolution metadata such as `resolved_record_id`, `resolved_by_user_id`, `resolved_at`, and `resolution_method`, and MUST NOT contribute to active relationship-cell values or unresolved-mention derived flags.
Profiles: base
Verified by: AC-188..AC-190, AC-221..AC-225

**REQ-02-041**
Ordinary user-facing restore of a dismissed mention MUST return it to `unresolved`. Recovering the exact pre-dismiss state, including any prior resolved target, MUST be handled by rollback rather than ordinary restore.
Profiles: base
Verified by: AC-188..AC-190, AC-221..AC-225

### 6.6 Entity normalization state

**REQ-02-274**
In the current profile every Host and Identity is created in state `stub`, in
every context of §6.3 and whether or not its identifiers are complete. No
route, command, or automatic rule moves an entity to `canonical`. The value
`canonical` is reserved. Portability import and rollback MUST accept it where a
prior state carries it. The state field is shown, sorted, and filtered as Core
01 declares. Beyond that, no rule in the current profile may distinguish
`stub` from `canonical`: resolution, candidate discovery, merge eligibility,
projection membership, and export treat them alike. Defining a
`stub -> canonical` transition requires an amendment that states what
`canonical` asserts, who may set it, how it reverses, and at least one
behavior that reads it.
Profiles: base
Verified by: AC-640

## 7. Provenance requirements

### 7.1 Mention provenance

**REQ-02-042**
For every `entity_mention`, the implementation MUST persist:

- `source_record_id`,
- `entity_type`,
- `source_field_key`,
- `origin_kind`,
- `origin_locator`,
- `raw_text`,
- `normalized_text`,
- creator or ingest actor,
- creation timestamp,
- when resolved: `resolved_record_id`, `resolved_by_user_id`, `resolved_at`, and `resolution_method`.
Profiles: base
Verified by: AC-021, AC-188..AC-190, AC-221..AC-223

**REQ-02-043**
`origin_kind` MUST use the exact closed vocabulary defined in §18.
Profiles: base
Verified by: AC-021, AC-188..AC-190, AC-221..AC-223

**REQ-02-044**
`origin_locator` MUST identify the source position deterministically, such as sheet/row/column for import or view/field for interactive entry.
Profiles: base
Verified by: AC-021, AC-188..AC-190, AC-221..AC-223

### 7.2 File-based import provenance

**REQ-02-045**
When a record, mention, indicator observation, or alias is created or updated through file-based import, the implementation MUST persist provenance sufficient to identify the import source deterministically.
Profiles: import
Verified by: AC-027..AC-029, AC-063..AC-067

**REQ-02-046**
At minimum, file-based import provenance MUST include:

- `source_file_kind`,
- `source_content_sha256`,
- `parser_version`.
Profiles: import
Verified by: AC-027..AC-029, AC-063..AC-067

**REQ-02-047**
If the source is sheet-based or region-based, the provenance MUST also identify the selected sheet and rectangular region deterministically.
Profiles: import
Verified by: AC-027..AC-029, AC-063..AC-067

#### 7.2.1 Import-session, unit, and mapping identity

**REQ-02-048**
When file-based import is implemented, the implementation MUST persist enough metadata to reconstruct which uploaded bytes, discovered source unit, and operator-approved mapping produced a given record, mention, indicator observation, or alias.
Profiles: import
Verified by: AC-027..AC-029, AC-063..AC-067

**REQ-02-049**
At minimum, file-based import-created or file-based import-updated data MUST be attributable to:

- `import_session_id`,
- `import_unit_id`,
- `mapping_fingerprint`,
- `parser_profile_id`,
- `source_file_kind`,
- `source_content_sha256`,
- `parser_version`,
- `origin_locator`.
Profiles: import
Verified by: AC-027..AC-029, AC-063..AC-067

**REQ-02-050**
For imported rows, mentions, aliases, and indicator observations, `origin_locator` MUST be derivable from the canonical import-unit locator plus deterministic `source_row_ref` and `source_column_ordinal`, using the same 1-based unit-local coordinate systems used by preview and mapping.
Profiles: import
Verified by: AC-027..AC-029, AC-063..AC-067

**REQ-02-051**
An `import_unit` MUST have a semantic identity equal to the tuple `source_content_sha256 + canonical_locator + parser_version`. If the implementation stores one derived key for that identity, it MUST compute that key as the SHA-256 of the canonical JSON serialization of `{source_content_sha256, locator, parser_version}`.
Profiles: import
Verified by: AC-027..AC-029, AC-063..AC-067

**REQ-02-052**
`mapping_fingerprint` MUST identify the operator-approved header-to-field mapping plan deterministically. The fingerprint input MUST be the fully closed current-profile mapping plan owned by Core 01 §17.2 and Core 03 §11.2.5. It MUST include, at minimum, mapping contract version, target view schema identifier, header-row reference, data-start-row reference, `unknown_column_policy`, and the canonical `source_columns[]` entry shape, with one exhaustive ordered entry per discovered source column containing `source_column_ordinal`, raw imported `source_header_text`, `field_key`, `entity_binding_mode`, `transform_id`, `transform_options`, and `empty_value_policy`. The implementation MUST serialize that mapping input canonically with lexicographically sorted object keys and source columns ordered by `source_column_ordinal`, then hash the result as lower-hex SHA-256.
Profiles: import
Verified by: AC-027..AC-029, AC-063..AC-067

**REQ-02-053**
Preserved unknown columns from file-based import MUST NOT be keyed only by visible header text. The preserved structure MUST retain, at minimum, `import_unit_id`, `source_column_ordinal`, `source_header_text`, and raw value for each retained cell or row value. Duplicate visible headers MUST remain distinguishable by ordinal and source unit.
Profiles: import
Verified by: AC-027..AC-029, AC-063..AC-067

**REQ-02-259**
Every owner create facade invoked by file-based import MUST persist the Core 02 import provenance required for every created or updated record, mention, alias, indicator observation, or relationship it creates. The facade MUST NOT treat import provenance as optional diagnostics or as import-session-only metadata.
Profiles: import
Verified by: AC-463, AC-465, AC-467

### 7.3 Entity provenance

**REQ-02-054**
For every host or identity record created outside direct entity sheets, the implementation MUST persist:

- `entity_origin`,
- an optional seed mention reference when created from a mention,
- full `change_set` and revision lineage,
- server-owned classification for every preserved non-canonical host or identity identifier value created from seed input or later merge carry-forward.

For host and identity preserved identifier values, the closed classification vocabulary is exactly:

- `exact_match_reuse`,
- `suggestion_only`,
- `provenance_only`.

For the current profile:

- host exact-match classes are `aad_device_id`, `fqdn`, and `hostname`,
- identity exact-match classes are `aad_object_id`, `sid`, `upn`, `email`, and `sam_account_name`,
- a preserved host or identity seed value belonging to one of those exact-match classes MUST be stored as `exact_match_reuse`,
- any other preserved host or identity seed value MUST be stored as `provenance_only`.

This identifier-classification contract does not widen party exact-match reuse or standardize party-merge behavior in the current profile.
Profiles: base
Verified by: AC-186, AC-209

**REQ-02-055**
`entity_origin` MUST use the exact closed vocabulary defined in §18.
Profiles: base
Verified by: AC-186, AC-209

### 7.4 Indicator observation provenance

**REQ-02-056**
For every `indicator_observation`, the implementation MUST persist:

- `source_record_id`,
- `source_field_key`,
- `origin_kind`,
- `origin_locator`,
- `observed_text`,
- optional parsed `indicator_type`,
- optional `normalized_candidate`,
- when the source is inline text, a deterministic span or selection locator,
- creator or ingest actor,
- creation timestamp,
- when resolved: `resolved_indicator_record_id`, `resolved_by_user_id`, `resolved_at`, and `resolution_method`,
- when machine-assisted: extraction method or parser version and confidence.
Profiles: base
Verified by: AC-017, AC-072..AC-079, AC-122

**REQ-02-057**
`origin_kind` MUST use the exact closed vocabulary defined in §18.
Profiles: base
Verified by: AC-017, AC-072..AC-079, AC-122

## 8. Deduplication and auto-upsert rules

### 8.1 Mention deduplication

**REQ-02-058**
Repeated mentions with identical `normalized_text` MUST remain separate mention rows.
Profiles: base
Verified by: AC-021, AC-028, AC-188

**REQ-02-059**
The implementation MAY group such mentions for review. It MUST NOT merge or coalesce them, because each mention is a distinct observation with distinct provenance.
Profiles: base
Verified by: AC-021, AC-028, AC-188

### 8.2 Entity exact-match precedence

Entity deduplication is incident-scoped and applies only to active entities.

**REQ-02-060**
Exact-match selection MUST follow this precedence order:

- hosts: `aad_device_id`, then `fqdn`, then `hostname`,
- identities: `aad_object_id`, then `sid`, then `upn`, then `email`, then `sam_account_name`,
- parties: `primary_email` compared by the locale-independent case-insensitive
  equality value produced by `email_address_v1`, then `external_ref` compared
  by the exact Unicode code-point sequence produced by `locator_text_v1`.
Profiles: base
Verified by: AC-022, AC-028, AC-186..AC-187, AC-279, AC-559, AC-561

**REQ-02-061**
A unique exact match on one of these keys MUST reuse the existing active entity or party row. For hosts and identities, the search domain for each exact-match class is the union of that class's canonical field plus every active preserved identifier of the same class classified as `exact_match_reuse` on that record. Comparison and normalization for this search MUST use the same deterministic substrate already used for create-or-upsert and deduplication. For parties, exact-match reuse remains limited to the canonical fields named in REQ-02-060.

Reuse of a host or identity MUST NOT change its display name unless the request supplies a non-empty display name. A display name derived from another identifier applies only to a record the request creates. A derived display name MUST satisfy `display_name_line_v1`. A request whose derived display name does not MUST be rejected as an invalid value of the record's display-name field.

Party matching MUST resolve every supplied non-null exact-match claim before
precedence is applied. In a valid serving state, the REQ-02-271 claim key has
at most one active owner. Competing authoritative values are an upgrade,
Incident Bundle import, or recovery/readiness failure and MUST be rejected
before serving or publication; they are not a public Party mutation outcome.
Supplied keys that resolve to different Parties MUST fail. Only when all
non-empty matches converge on one Party may that Party be reused; precedence
then selects only the internal match reason. Reuse MUST NOT overwrite or
enrich the matched Party.
Profiles: base
Verified by: AC-022, AC-028, AC-186..AC-187, AC-279, AC-559, AC-561

### 8.3 Suggestion boundary

**REQ-02-062**
Only non-authoritative candidate mechanisms are suggestion inputs. Exact matches on `suggestion_only` aliases and fuzzy or trigram matches MAY be surfaced as suggestions. They MUST NOT:

- auto-resolve mentions, except when exact alias equality satisfies the interactive auto-resolution policy owned by Core 03 §12,
- auto-create stubs,
- auto-merge entities,
- auto-create parties,
- auto-link party references,
- participate in host or identity exact-match reuse.

Values classified as `exact_match_reuse` MUST participate in REQ-02-061 instead of this suggestion-only rule.
Profiles: base
Verified by: AC-028..AC-029, AC-279, AC-559, AC-561

**REQ-02-063**
If a create or update would assign one of the exact-match keys to more than one active entity or party row, the operation MUST fail as a merge or conflict case rather than silently rekeying, linking, or merging entities or parties.

For Parties, the closed conflict reasons are `cross_key_exact_match` and
`exact_match_key_claimed`. `cross_key_exact_match` means supplied claim keys
resolve to different active Parties. `exact_match_key_claimed` means a patch,
restore, or rollback would acquire a claim owned by another active Party. A
Party conflict MUST identify only a sorted, duplicate-free, non-empty subset
of `party.primary_email` and `party.external_ref`; source values, Party
identifiers, database diagnostics, and storage topology are forbidden from the
safe result. Competing source rows or claim rows cannot introduce another
public reason: migration, Incident Bundle import, and recovery MUST fail their
operator/readiness boundary without choosing a winner.
Profiles: base
Verified by: AC-028..AC-029, AC-279..AC-280, AC-559, AC-561

**REQ-02-270**
Host and Identity exact-match identity MUST be enforced through one
Entities-owned, database-enforced active-claim model. The claim key is exactly
`(incident_id, entity_type, identifier_type, normalized_value)`, and the claim
target is exactly one `record_id`. A claim exists if and only if the Records
envelope is not soft-deleted, the source row is in `stub` or `canonical` state,
and the value is either a populated canonical field named by REQ-02-060 or an
active preserved identifier of the same class classified
`exact_match_reuse`. Canonical and preserved copies of the same normalized
value on one record form one claim. Merged and soft-deleted records hold no
claim.

The version-1 Host/Identity identifier normalizer is a closed function over
the eight classes named by REQ-02-060. It applies Unicode NFC, removes leading
and trailing Unicode White_Space scalars, rejects empty output and any Unicode
`Cc` or `Cf` scalar, lowercases `aad_device_id`, `fqdn`, `hostname`,
`aad_object_id`, `upn`, `email`, and `sam_account_name`, and uppercases `sid`.
Casing and NFC use Unicode 16.0, independently of runtime locale or later
Unicode assignments. Casing is context-independent and scalar-to-scalar,
without full-string expansions. NFC MUST NOT insert stream-safe separator
scalars. SID uppercase maps U+00DF (`ß`) to U+1E9E (`ẞ`), preserving the
existing database-enforced identifier and active-claim identity; it does not
expand that scalar to `SS`.
The machine projection records the assigned repertoire, canonical combining
classes and casing maps. Normalization reconciliation MUST reject an upgrade
that would alter an existing canonical claim key or invalidate a preserved
identifier, including historical sources needed for rollback. It MUST NOT
rewrite sources, active claims, revisions or idempotency receipts. Existing
create/patch request normalization and retained request hashes are separate
from identifier comparison and MUST remain compatible.
An unknown class is invalid; it MUST NOT fall through to generic line
normalization. Go and PostgreSQL projections MUST be proven equal against one
versioned owner corpus before either projection changes.

Every mutation that may acquire, release, or transfer claims MUST lock the
complete old, current, and proposed normalized claim tuples in canonical
lexical tuple order before matching or mutation. Database uniqueness remains
the final integrity boundary for direct or future writers. When submitted
identifiers match active claims, all matched claims MUST resolve to the same
record before REQ-02-060 precedence selects that record. Matches distributed
across records fail through `entity_match_conflict` without mutation. Delete
releases claims; restore reacquires them or fails closed; rollback, merge,
import, Incident Bundle import, and recovery MUST reproduce the same claim set
atomically.

The claim relation is derived and rebuildable. It is not an incident source
record, revision target, portable row, or authoritative backup member, and it
MUST NOT become a generic cross-module identity service.
Profiles: base, import, incident_portability
Verified by: AC-022..AC-023, AC-028..AC-029, AC-559

**REQ-02-271**
Party exact-match identity MUST be enforced through one Parties-owned,
database-enforced active-claim model. The claim key is exactly
`(incident_id, party_key_kind, normalized_value)`, where `party_key_kind` is
exactly `primary_email` or `external_ref`, and the claim target is exactly one
`party_record_id`. A claim exists if and only if the Records envelope is
active and the corresponding Party field is non-null. Claims are derived and
rebuildable; they are not records, workbook rows, links, portable rows,
authoritative backup members, or a generic identity service.

Every create, reuse, patch, clear, delete, restore, rollback, Imports write,
Incident Bundle import, and recovery operation that can affect Party identity
MUST use the Party field registry and maintain the exact claim set in the same
transaction. Before resolution or mutation it MUST lock the complete old,
current, and proposed claim tuples in ascending UTF-8 byte order. An absent
tuple MUST be serialized with a transaction-scoped advisory lock, and database
uniqueness remains the final integrity boundary. Clear and delete release
claims; restore and rollback reacquire the exact resulting set or fail
atomically. Recovery rebuilds claims from authoritative Records and Party rows,
validates exact set equality, and blocks readiness on duplicate or divergent
state.

Migration preflight MUST reject invalid normalized values and competing active
claims without choosing, merging, deleting, or editing a winner. Operator
diagnostics may contain only bounded counts, record identifiers, field keys,
and closed safe reasons. No rejected Party operation may commit a source or
Records change, claim, revision, projection refresh, Collaboration event,
idempotent success, or Imports outcome.
Profiles: base, import, incident_portability
Verified by: AC-561, AC-563

## 9. Merge behavior

**REQ-02-064**
Entity merges MUST be explicit reviewer or admin actions.
Profiles: base
Verified by: AC-023, AC-186..AC-187, AC-209

**REQ-02-065**
The implementation MUST NOT auto-merge entities based only on alias similarity, repeated mention text, or fuzzy matching.
Profiles: base
Verified by: AC-023, AC-186..AC-187, AC-209

**REQ-02-066**
When two entities are merged:

- the survivor `record_id` MUST remain unchanged,
- the losing entity MUST remain as a historical row with state `merged` and `merged_into_record_id` set,
- active `entity_mentions.resolved_record_id`, active `record_links`, assessments whether or not soft-deleted, and active tags pointing at the losing entity MUST be repointed to the survivor in the same `change_set`, or otherwise tombstoned and recreated deterministically,
- duplicate links or tags created by repointing MUST be deduplicated without losing revision history,
- raw mention text MUST NOT be rewritten or deleted,
- loser-side host or identity identifier values MUST be evaluated using the same normalization and comparison substrate already used by REQ-02-061,
- for each loser-side host or identity value classified `exact_match_reuse`:
  - null is a no-op,
  - if the normalized value already exists on the survivor in the same exact-match class, it is a duplicate no-op,
  - if the survivor's canonical field for that exact-match class is empty, the loser value MUST be promoted into that canonical field,
  - if the survivor's canonical field for that exact-match class is populated with a different value, the loser value MUST be preserved as an active secondary `exact_match_reuse` value on the survivor,
  - if preserving the loser value would make that normalized value an active exact match for a third same-incident record other than survivor or loser, the merge MUST fail closed,
- for loser-side `suggestion_only` alias values, every normalized-distinct value MUST be copied to the survivor and duplicates already present on the survivor are no-op,
- for loser-side `provenance_only` values, the historical loser row MUST preserve them; an optional copy to survivor provenance MAY occur only when it cannot affect matching, reuse, suggestions, or merge preconditions,
- no value capable of affecting future exact-match reuse may be silently dropped; each `exact_match_reuse` value MUST be promoted, carried as an active secondary reusable value, treated as a duplicate no-op, or rejected through fail-closed merge-precondition failure.

Merge transforms admitted retained relationship state; it MUST NOT apply the
narrower ordinary-create provenance admission to that transformation. Every valid
retained provenance in §18 MUST remain eligible, subject to the canonical
provenance/confidence rules and valid resulting same-incident endpoints. A
soft-deleted counterpart does not make a retained link ineligible and is never a
reason to refuse a merge.
Ordinary command admission remains restricted to manual links and the permitted
automatic entity-observation matches; merge MUST NOT broaden that capability.

When a link is tombstoned and recreated to change its endpoint, the recreated
link MUST preserve `field_key`, `provenance`, `confidence`, `owner_user_id`,
`created_by_user_id`, `decided_at`, and `created_at` independently. The new link
identity and repointed endpoint identify the replacement; its deletion members
are null. The merge change set records the merge actor and time. Ownership MUST
NOT substitute for creation attribution, and decision time MUST NOT substitute
for creation time. Self-links produced by repointing are tombstoned; collisions
are deduplicated by the complete field-aware active identity without losing
retained history. These rules do not rewrite pre-existing history or expand the
canonical link-patch identity grammar.

A soft-deleted Assessment that a merge repoints stays soft-deleted, and
restoring it makes it active on the survivor. After the merge `change_set`
commits, no Assessment of the incident names the losing entity as its subject.
The merge's whole-`change_set` rollback returns each repointed Assessment to the
losing entity and leaves its deletion state unchanged.

Within each exact-match class, merge candidates MUST be evaluated with the
loser's populated canonical value first, followed by its active secondary
`exact_match_reuse` values in ascending normalized-value order. Comparison for
this order is lexical Unicode scalar order (equivalently UTF-8 byte order), not
locale collation or collection array position. Candidates with the same
normalized value MUST be coalesced before evaluation, retaining the first
candidate's source value. Each survivor-duplicate candidate is a no-op before
promotion is considered; the first remaining distinct candidate fills an empty
canonical field and subsequent distinct candidates are carried as secondary
reusable values. This order does not make the public reusable-identifier
collection ordered and does not admit suggestion-only or provenance-only values
to exact-match evaluation.

Merge planning MUST be read-only. After acquiring the complete protected
record set and the complete normalized claim tuple set, the transaction MUST
revalidate both source records and all third-record collision facts, release
the loser's active claims, apply survivor promotion and carry-forward, and
mark the loser merged in one deterministic effect sequence. Planning MUST NOT
insert preserved identifiers, mutate canonical fields, or otherwise rely on
effects that occur before the lock set is complete.
Claim preparation MUST retain the normalized union discovered for both sources.
After destructive record protection and current source/base-version admission,
Merge MUST compare that union with the current source-owned normalized union.
If it changed while claim protection was being acquired, Merge MUST reject with
`merge_precondition_failed`, `reason_code=protected_set_changed`, before effects
or disclosure of a prepared semantic collision. It MUST NOT acquire additional
claim locks while holding the protected source rows. A fresh attempt may prepare
the new complete set; a rejected attempt MUST NOT consume its transaction identity.
Profiles: base
Verified by: AC-023, AC-186..AC-187, AC-209, AC-559

## 10. Notes, artifacts, indicators, and assessments

### 10.1 Notes

**REQ-02-067**
Ad hoc notes MUST be modeled as artifacts with `artifact_type='note'`.
Profiles: base
Verified by: AC-068, AC-070, AC-089, AC-112, AC-185

**REQ-02-068**
The base profile MUST NOT introduce a Notes-specific source table or Notes-only persistence model. Standalone note creation from the built-in Notes sheet and contextual `add linked note` actions MUST create the same underlying artifact record shape and use the same revision, tag, and link semantics.
Profiles: base
Verified by: AC-068, AC-070, AC-089, AC-112, AC-185

**REQ-02-069**
A note artifact MUST be able to persist, at minimum, `title`, `body`, and generic tags through `record_tags`.
Profiles: base
Verified by: AC-068, AC-070, AC-089, AC-112, AC-185

**REQ-02-070**
Lightweight free-text fields MAY remain on timeline events, hosts, identities, evidence, or other records. Text that requires standalone history, tags, search, or reuse across records MUST be modeled as an artifact with `artifact_type='note'`.
Profiles: base
Verified by: AC-068, AC-070, AC-089, AC-112, AC-185

**REQ-02-071**
Analyst-work objects other than ad hoc notes MUST use either a distinct `artifact_type`, a structured artifact discriminator on a distinct `artifact_type`, or a distinct first-class `record_type`. In the current profile, `task_request` and `decision` are first-class `record_type`s, `comm_log`, `handoff`, `status_review`, and `lesson` use distinct artifact types, and hypothesis tracking remains artifact-backed through `artifact_type='finding'` plus `finding.kind='hypothesis'`. None of these objects MAY overload `artifact_type='note'`.
Profiles: base
Verified by: AC-068, AC-070, AC-089, AC-112, AC-185

### 10.2 Indicator contract

**REQ-02-072**
The base profile MUST model canonical indicators as first-class `indicator` records.
Profiles: base
Verified by: AC-017, AC-072..AC-079, AC-122, AC-533

**REQ-02-073**
A canonical indicator record MUST be incident-scoped and MUST own, at minimum:

- `indicator_type` as a registry key,
- `value_kind` from the exact closed vocabulary defined in §18,
- a canonical display value,
- `normalized_value` when applicable,
- a deterministic incident-scoped dedupe key,
- `defanged_value` when applicable,
- optional hash algorithm and hash value,
- optional `stix_pattern`,
- current `row_version` and revision lineage.
Profiles: base
Verified by: AC-017, AC-072..AC-079, AC-122, AC-533

**REQ-02-074**
Canonical indicator identity MUST be derived from the incident and the exact type-specific `dedupe_key` returned by Reference Data's `EvaluateIndicatorValue` for the effective immutable registry set. `value_kind`, optional `hash_algorithm`/`hash_value`, `defanged_value`, and `stix_pattern` do not add private identity components. Normalization, validation, default defanging, and dedupe use the Reference Pack algorithm registry; Indicators MUST NOT implement competing algorithms. An explicitly supplied defanged presentation and STIX pattern may be retained as metadata. Type and value-kind tokens are exact registry tokens; aliases are invalid. New assignments participate in Reference Data's registry-usage transaction boundary. Stored identities that this normalization did not produce require an explicit reset and MUST never be silently rekeyed or merged. HTTP, import preview/apply, browser request construction, and transaction participants MUST preserve raw identity values until owner evaluation; they MUST NOT run generic line normalization first. Raw display and supplied normalized values are bounded to 8192 Unicode scalars. The text family admits the newlines and tabs defined by its Reference Pack algorithm. Every successful stored row has a non-null canonical normalized value. The versioned portability projection is `cartulary.incident_bundle.indicators.row.v2`, and browser creation constraints are `cartulary.indicators.create_constraints.v2`.
Profiles: base
Verified by: AC-017, AC-072..AC-079, AC-122, AC-533

**REQ-02-074A**
The current-profile indicator type registry MUST designate exact IP-literal tokens:

- `ipv4_addr` for IPv4 address literals. This token is the compatibility token for existing IPv4 indicator data and MUST remain valid.
- `ipv6_addr` for IPv6 address literals.

No generic `ip_addr`, `ip`, mixed-family, or display-label-derived token is current-profile canonical state. IP-literal indicator rows MUST use `value_kind='atomic'`; create, import, or owner-participant requests that pair `ipv4_addr` or `ipv6_addr` with any other `value_kind` MUST fail before mutation. For IP-literal indicator rows, `normalized_value` is mandatory and MUST equal the canonical display value byte-for-byte. `hash_algorithm` and `hash_value` MUST NOT be populated for IP-literal indicator rows and MUST NOT be used to distinguish one IP-literal indicator from another. `defanged_value` and `stix_pattern` MAY be retained for presentation or export when supplied by an owning route, but they MUST NOT participate in canonical identity.
Profiles: base
Verified by: AC-017, AC-072..AC-079, AC-122, AC-533

**REQ-02-074B**
IP-literal canonicalization MUST be exact and family-specific:

- `ipv4_addr` input MUST parse as a dotted-decimal IPv4 address with exactly four decimal octets in the inclusive range `0..255`, no sign, no empty octet, and no leading zero except the single digit `0`. The canonical value is the shortest dotted-decimal form emitted from those four octets, for example `192.0.2.1`.
- `ipv6_addr` input MUST parse as an IPv6 address literal with no zone identifier, no brackets, no port, no CIDR suffix, no dotted-quad IPv4 suffix, and no IPv4-mapped or IPv4-compatible coercion. The canonical value MUST follow RFC 5952 lowercase compressed text, using `::` only for the longest eligible zero run, the leftmost run on ties, and no leading zeroes in any hextet.
- A value parsed as one address family MUST NOT be accepted by the other family token. IPv4-mapped IPv6 literals such as `::ffff:192.0.2.1` MUST NOT canonicalize into either `ipv4_addr` or `ipv6_addr`.

Owner APIs MAY accept noncanonical but parseable source input for canonical indicator creation, provided the committed `display_value`, `normalized_value`, dedupe input, exported view value, and transaction-participant result all use the canonical value. Contracts that require exact confirmation, including extension binding confirmations, MAY require the caller's confirmation string to already equal this canonical value and reject instead of normalizing.
Profiles: base
Verified by: AC-017, AC-072..AC-079, AC-122, AC-533

**REQ-02-074C**
The indicator owner MUST provide an internal transaction participant for canonical indicator lookup and creation. The participant is named `indicator_find_or_create_participant_v2` and accepts, as closed input, `incident_id`, actor identity, `indicator_type`, `value_kind`, requested display value, optional requested normalized value, and an owner-supplied operation context. The caller MUST acquire the Reference Data registry mutation guards before incident and record locks. The participant MUST run inside the caller's active Core unit of work; it MUST NOT commit, publish, or audit independently.

For a non-replay invocation, the participant MUST normalize and validate through the same registry behavior as direct indicator creation, find an active same-incident canonical indicator by the type-specific dedupe key, or insert exactly one canonical indicator row when none exists. Concurrent same-key invocations MUST resolve to one canonical indicator. The participant result MUST identify whether the canonical indicator was `reused` or `created`, and MUST return only Core-owned indicator reference data and canonical identity fields needed by the caller. If any later participant in the same unit of work fails, every row inserted by this participant MUST roll back with the caller's transaction.

The participant does not create `indicator_observation` rows, indicator lifecycle intervals, record links, or extension-owned bindings by itself. Those effects require their own owner contracts and MUST participate in the same unit of work when an operation requires all-or-nothing behavior.
Profiles: base
Verified by: AC-017, AC-072..AC-079, AC-122, AC-533

**REQ-02-075**
A canonical indicator record is not the raw source occurrence. Source-bound occurrences inside timeline, artifact, note, evidence, or other record fields MUST be stored separately as `indicator_observation` rows. `indicator_observation` rows MUST remain distinct from generic `record_links`.
Profiles: base
Verified by: AC-017, AC-072..AC-079, AC-122, AC-530, AC-533

Non-record analytical extension resources, including Network Flow analytical tables and rows, MUST NOT be used as `indicator_observation.source_record_id` in the current profile. A later profile that wants extension-sourced observations MUST first define a closed observation origin token, an extension-resource source-reference shape, rollback behavior, authorization, and portability semantics. Until then, extension integrations may create or reuse canonical indicators only through explicit owner-approved binding or link contracts and MUST return an empty observation-ref set when no Core source record observation is created.

**REQ-02-076**
Every `indicator_observation` MUST bind to a source record and field and MUST preserve the raw observed value or text span. It MUST be able to store, at minimum, the observed text, parsed indicator type guess, normalized parse output when available, deterministic source locator, resolution status, optional resolved indicator reference, and attribution timestamps. Repeated identical observed values across different source rows MUST remain distinct observations with distinct provenance.
Profiles: base
Verified by: AC-017, AC-072..AC-079, AC-122, AC-530, AC-533

**REQ-02-077**
A source value such as a hostname or MAC address MAY participate in both the host or identity model and the indicator model. The implementation MUST NOT force one object type to subsume the other. A single source span MAY therefore yield both an `entity_mention` and an `indicator_observation`, with separate later resolution to a host or identity record and a canonical indicator record.
Profiles: base
Verified by: AC-017, AC-072..AC-079, AC-122, AC-530, AC-533

**REQ-02-078**
The base profile MUST preserve raw source text when capturing or resolving indicator observations. Timeline v2 may expose operational source-text columns such as `timeline.ip_address_text`, `timeline.raw_activity_text`, and `timeline.data_source_text`, but canonical indicator objects and indicator observations remain separate derived/link records and MUST NOT replace or rewrite those visible strings.
Profiles: base
Verified by: AC-017, AC-072..AC-079, AC-122, AC-530, AC-533

**REQ-02-079**
Indicator lifecycle state MUST be modeled as append-only incident-scoped history attached to the canonical indicator, not as an overwrite of the indicator row and not as a rewrite of the source observation. Each lifecycle interval MUST carry, at minimum:

- `indicator_record_id`,
- incident-scoped state or disposition,
- `valid_from`,
- `valid_to`,
- confidence,
- rationale,
- optional supporting record links,
- assessor,
- timestamp.
Profiles: base
Verified by: AC-017, AC-072..AC-079, AC-122, AC-530, AC-533

**REQ-02-080**
`first_observed_at` and `last_observed_at` are derived from indicator observations. They MUST remain distinct from lifecycle `valid_from` and `valid_to`.
Profiles: base
Verified by: AC-017, AC-072..AC-079, AC-122, AC-474, AC-530, AC-533

**REQ-02-260**
`indicator_observation` and `indicator_state_interval` mutation targets MUST participate in row-centric history and rollback without becoming first-class record envelopes. An observation mutation MUST be visible from its `source_record_id` and from every canonical `indicator` record referenced by its reversible before or after value. An interval mutation MUST be visible from its `indicator_record_id`.

Rollback of an observation resolution MUST restore the exact prior resolution state and attribution values. Rollback of an observation or interval creation MUST retain the source row and mark it inactive through paired nullable `deleted_at` and `deleted_by_user_id` tombstone state; it MUST NOT hard-delete the row or rewrite its semantic source fields. Active owner reads, matching, aggregates, and projections MUST exclude tombstoned observation and interval rows, while retained history and incident portability MUST preserve them. Current retained Observation and interval history requires explicit tombstone members; no missing-member compatibility default remains.

Current `indicator_observation` retained history has exactly nineteen required
members: `indicator_observation_id`, `incident_id`, `source_record_id`,
`source_field_key`, `origin_kind`, `origin_locator`, `observed_text`,
`parsed_indicator_type`, `normalized_candidate`, `resolution_status`,
`resolved_indicator_record_id`, `row_version`, `created_by_user_id`, `created_at`,
`resolved_by_user_id`, `resolved_at`, `resolution_method`, `deleted_at`, and
`deleted_by_user_id`. UUIDs are canonical lowercase nonzero strings. Text is
valid UTF-8 without NUL; source field, locator and observed text are non-empty
and preserved exactly. Origin, parsed type and resolution status use the exact
owner vocabularies. Parsed type and candidate may be null; a populated candidate
is non-empty and requires a populated parsed type. The complete resolution tuple
is null for `unresolved`; `resolved` has target, actor, clock and non-empty method;
`dismissed` has actor, clock and non-empty method but null target. Paired deletion
members are both null or both populated. Resolution is not before creation, and
deletion is not before creation or resolution. Retained clocks use canonical UTC
RFC3339Nano with `Z`, years 1 through 9999, at most six fractional digits. Version
is a canonical positive signed-64-bit integer, without floating-point coercion.

The sole Observation target identifier is its bare physical UUID and matches
both retained sides. `create` has null before and complete active after at
version1 in `unresolved` or `resolved` state. `resolve`, `dismiss`, and `restore`
retain complete active before/after values, implement exactly REQ-02-264 and
increment version by one without overflow. Only the resolution tuple and version
may change. `rollback` has complete active before and either a tombstoned after
for creation reversal (only paired deletion fields and version change), or a
complete active after with a different resolution tuple for exact prior-state
restoration (only that tuple and version change). Every non-create pair preserves
physical identity, incident, source binding, raw provenance, parse metadata and
creation attribution exactly. No-op, partial, inferred, alternate-target or
alternate-operation mutations are invalid. All ordinary/inverse writers share
the typed owner encoder and capture actual stored clocks and exact integers.
Indicators contributes a required pure Observation history validator to generic
Revisions admission. History lacking this complete shape requires reset; there
is no missing-tombstone or partial-value reader.

Current `indicator_state_interval` retained history has exactly sixteen required
members: `indicator_state_interval_id`, `incident_id`, `indicator_record_id`,
`lifecycle_state`, `valid_from`, `valid_to`, `confidence`, `rationale`,
`support_refs`, `assessor`, `assessed_at`, `row_version`, `created_by_user_id`,
`created_at`, `deleted_at`, and `deleted_by_user_id`. Only `valid_to`,
`confidence`, `rationale`, `assessor`, and the paired deletion members may be
null. UUIDs are canonical lowercase nonzero UUID strings. Text is valid UTF-8
without NUL; nullable rationale and assessor preserve even empty text. Lifecycle
state uses REQ-02-263. Support references are an ordered array of unique canonical
UUID strings, including an explicit empty array. Confidence is a canonical
integer from 0 through 100. Row version is a canonical positive signed-64-bit
integer; floating-point approximations are not admitted. Retained clocks use
canonical UTC RFC3339Nano with `Z`, years 1 through 9999, and at most six
fractional digits. `valid_to` is not before `valid_from`; deletion is not before
creation. Assessment, validity and creation retain their separate meanings.

The sole target identifier is the bare physical interval UUID and matches each
retained side. `create` has null before and complete active after at version1.
`rollback` of creation has complete active before and tombstoned after, changes
only the paired deletion fields and increments version by exactly one without
overflow. All other fields, including support-reference order and creation facts,
are immutable across this pair. No-op, partial, inferred, alternate-operation
or alternate-target forms are invalid. Ordinary and inverse writers share the
complete typed owner encoder and preserve actual stored clocks and exact
integers. Indicators contributes a required pure interval history validator to
the generic Revisions catalog. Interval history lacking this shape requires
reset; no missing-member default or compatibility reader exists.

Before applying a supported Observation or interval inverse, Indicators MUST
compare the complete authoritative current child value with the complete retained
`after_value` through its typed owner codec. Equality includes raw provenance,
parse metadata, lifecycle and validity facts, ordered support references,
assessment and creation attribution, version, resolution and tombstone state.
Checking only identity, version, resolution or deletion status is insufficient.
A well-formed current value that differs MUST fail with
`rollback_precondition_failed` and reason `stale_target`, without committing
source, history, idempotency, projection or publication effects. This check is
part of authoritative revalidation after the full protected set is locked and
is repeated immediately before inverse application. It does not expand the
supported inverse operations or replace generic later-mutation checks.

The protected set for one of these rollback targets MUST contain every first-class record whose authoritative state or derived workbook projection changes. Successful rollback MUST advance each affected record envelope, append inverse target-level history and record revisions, rebuild affected projections, and use ordinary `record_changed` publication. For observation effects, the exact source `source_field_key` and the affected Indicator derived field keys are the owner-defined changed-field effects. For interval effects, `indicator.lifecycle_summary` is the owner-defined changed-field effect.
Profiles: base, incident_portability
Verified by: AC-474, AC-530, AC-533

**REQ-02-263**
The current-profile Indicator lifecycle vocabulary is closed to exactly:

- `active`: the Indicator is currently relevant to the incident and has not
  been dispositioned;
- `benign`: the represented value is legitimate in the incident context;
- `false_positive`: the Indicator attribution or detection was evaluated and
  rejected for the incident context;
- `retired`: the Indicator is intentionally no longer current for incident
  handling while its prior lifecycle remains retained.

Every new interval MUST use one exact token with no trimming, case folding,
alias, or fallback. A valid interval uses a canonical `valid_from`, nullable
canonical `valid_to` not earlier than `valid_from`, nullable integer confidence
from 0 through 100, nullable rationale, a JSON array of canonical same-incident
first-class record UUIDs as `support_refs`, nullable assessor text, and
server-owned actor and creation/assessment time. Repeated support UUIDs are
invalid rather than silently deduplicated. Appending an interval does not
overwrite or close an earlier interval implicitly.

Nullable rationale and assessor text MUST preserve null, empty, whitespace-only
and populated values distinctly through ordinary admission, storage, responses,
history and portability. Populated text MUST be valid UTF-8 without NUL; neither
field is required to contain a non-whitespace or non-empty value.
Profiles: base, incident_portability
Verified by: AC-532, AC-533

**REQ-02-264**
Manual observation creation is source-bound. The caller supplies one source
`field_key`, a half-open UTF-8 byte span `[span_start_byte, span_end_byte)`,
and optionally one exact Indicator type plus one existing resolved Indicator
target. The server MUST read the transaction-visible source field through its
owning source-text port, verify the source record is active and same-incident,
verify the field belongs to the source record's active view contract, verify
the supplied base Records version, and verify that both byte offsets are UTF-8
code-point boundaries with `0 <= start < end <= len(source_bytes)`. The server
derives `observed_text` as the exact selected bytes,
`origin_locator` from stable source-record, field, and byte-span identity, and
`origin_kind='manual_entry'`. Callers cannot submit or override any of those
three provenance members. When a parsed type is supplied, the normalized
candidate is derived by the canonical Indicator identity service; callers do
not submit it.

Observation resolution transitions are closed. `resolve` accepts an
`unresolved` observation or a `resolved` observation whose target differs and
produces the exact resolved tuple. `dismiss` accepts `unresolved` or `resolved`
and produces `dismissed` with no target and with server-owned actor, time, and
method. `restore` accepts only `dismissed` and produces the exact unresolved
tuple. A same-state action and every other transition fail with `409` and
`error.code='illegal_transition'`. Transition or concurrency failure leaves
the child, every affected Records envelope, history, projection, idempotency
success, and Collaboration publication unchanged.
Profiles: base
Verified by: AC-532

**REQ-02-081**
The system MUST expose a stable indicator system-view and API contract over canonical indicators with fields named:

- `indicator_type`,
- `value_kind`,
- `display_value`,
- `normalized_value`,
- `defanged_value`,
- `hash_algorithm`,
- `hash_value`,
- `stix_pattern`,
- `first_observed_at`,
- `last_observed_at`,
- `observation_count`,
- `lifecycle_summary`,
- `supporting_link_count`.
Profiles: base
Verified by: AC-017, AC-072..AC-079, AC-122

**REQ-02-082**
This contract MUST remain stable across import, export, reporting, and future storage evolution.
Profiles: base
Verified by: AC-017, AC-072..AC-079, AC-122

### 10.3 Compromise assessments

**REQ-02-083**
Compromise state MUST be modeled as incident-scoped assessment history attached to a host or identity rather than as a static property on the entity.

Fresh Assessment creation MUST admit the union of its subject and initial
support references through Records-owned transaction-scoped `FOR NO KEY UPDATE`
envelope locks in canonical record-identity order, held through completion.
Admission precedes assessor validation and any Assessment or relation creation.
After any wait, the subject MUST be a non-deleted same-incident Host or Identity
of the requested type whose typed source remains in `stub` or `canonical` state.
Current typed eligibility MUST be evaluated after the envelope locks, following
the source writer/merge lock order. Every support reference MUST be present,
non-deleted and same-incident in the admitted set; a previously missing reference
MUST NOT become eligible through an unlocked later read. A later projection or
Link lock is not reference admission. Subject validation precedes support
validation, which precedes assessor validation. Invalid references retain
`invalid_mutation_payload` with field `assessment.subject_ref` or
`assessment.support_refs`, respectively, and reason `invalid_value`, with no
partial source, relation, history, projection, publication or receipt effect.
Exact committed replay precedes fresh reference admission, including after
subject deletion or merge or support deletion. Failed admission consumes no
request identity. This does not reinterpret retained Assessment history or
change merge's required repoint behavior.
Profiles: base
Verified by: AC-018, AC-080..AC-084, AC-121

**REQ-02-084**
`assessment_state` MUST use this closed vocabulary:

- `unknown`: no meaningful assessment yet; evidence is insufficient or not yet reviewed.
- `suspected`: there is credible evidence of compromise, but not enough to confirm.
- `confirmed`: compromise is supported by sufficient evidence.
- `disproven`: the subject was investigated and compromise is not supported for the scoped incident context.
- `cleared`: the subject was previously suspected or confirmed compromised, and is now assessed as no longer actively compromised as of this assessment.
Profiles: base
Verified by: AC-018, AC-080..AC-084, AC-121

**REQ-02-085**
`assessment_state` MUST represent evidentiary judgment about compromise for the subject at the time of assessment.
Profiles: base
Verified by: AC-018, AC-080..AC-084, AC-121

**REQ-02-086**
Operational-response terms such as `contained`, `isolated`, `disabled`, `reset`, or `monitored` MUST NOT be used as assessment states. Response posture belongs in linked timeline events, evidence, tasks, decisions, or a future separate response-state model.
Profiles: base
Verified by: AC-018, AC-080..AC-084, AC-121

**REQ-02-087**
`disproven` and `cleared` MUST remain distinct because the former records a negative investigation result and the latter records post-remediation or post-validation state after actual or plausible compromise.
Profiles: base
Verified by: AC-018, AC-080..AC-084, AC-121

**REQ-02-088**
Each assessment MUST carry:

- `assessment_state`,
- `assessed_at`,
- assessor,
- nullable `confidence_score` in the range `0..100`,
- rationale,
- optional supporting record links.
Profiles: base
Verified by: AC-018, AC-080..AC-084, AC-121

**REQ-02-089**
`confidence_score=NULL` means unspecified. `confidence_score` MUST express confidence in the correctness of the assessment entry itself. It MUST NOT be reused as severity, impact, priority, or urgency.
Profiles: base
Verified by: AC-018, AC-080..AC-084, AC-121

**REQ-02-090**
Assessment history MUST be append-only. A new judgment MUST append a new assessment record for the incident-scoped subject. It MUST NOT overwrite or silently mutate prior assessments.
Profiles: base
Verified by: AC-018, AC-080..AC-084, AC-121

**REQ-02-091**
The system MUST expose a deterministic derived `confidence_band` with the following mapping:

- `unset` when `confidence_score IS NULL`,
- `low` when `confidence_score BETWEEN 0 AND 39`,
- `medium` when `confidence_score BETWEEN 40 AND 69`,
- `high` when `confidence_score BETWEEN 70 AND 100`.

The canonical ascending comparison order for any current-profile `confidence_band` derived from this mapping is `unset`, `low`, `medium`, `high`.
Profiles: base
Verified by: AC-018, AC-080..AC-084, AC-121

**REQ-02-092**
The system MUST expose a stable compromise-assessment system-view and API contract over assessment history with fields named:

- `subject_ref`,
- `subject_type`,
- `assessment_state`,
- `confidence_score`,
- `confidence_band`,
- `rationale`,
- `assessor`,
- `assessed_at`,
- `supporting_link_count`.
Profiles: base
Verified by: AC-018, AC-080..AC-084, AC-121

**REQ-02-093**
This contract MUST remain stable across filtering, reporting, and future storage evolution.
Profiles: base
Verified by: AC-018, AC-080..AC-084, AC-121

### 10.4 Analyst-work tracking

Tags and notes remain sufficient only for unassigned, non-transactional working material such as rough observations, ad hoc reminders, local analytic prose, and other low-stakes annotations that do not need accountable ownership, explicit lifecycle state, handoff durability, queue-oriented views, or later reconstruction as coordination artifacts.

**REQ-02-094**
Analyst work MUST be promoted out of tags or notes and into a structured analyst-work object when any of the following becomes true:

- it needs one accountable owner,
- it needs explicit lifecycle state,
- it needs due-date or blocker tracking,
- it must survive handoff or status review,
- it must be queryable as a queue, board, or owner workload view,
- it must explain or justify an operational action later,
- it must link multiple records as one durable unit of work.
Profiles: base
Verified by: AC-085..AC-090, AC-137..AC-145

#### 10.4.1 `task_request` record type

**REQ-02-095**
The base profile MUST model owned work and requests as first-class `task_request` records.
Profiles: base
Verified by: AC-085, AC-137..AC-140, AC-145

**REQ-02-096**
A `task_request` record MUST carry, at minimum:

- stable `record_id`,
- owning `incident_id`,
- `task_kind` from the exact closed vocabulary defined in §18,
- `title`,
- `status` from the exact closed vocabulary defined in §18,
- `owner_user_id`,
- `priority` from the exact closed vocabulary defined in §18,
- `created_at`,
- `updated_at`.
Profiles: base
Verified by: AC-085, AC-137..AC-140, AC-145

**REQ-02-097**
A `task_request` record MUST also be able to persist, at minimum, the following optional fields when present:

- `workstream`,
- `due_at`,
- `requester_party_text`,
- `blocked_reason`,
- `completed_at`,
- `external_ticket_ref`,
- `linked_record_ids[]`,
- `decision_record_id`,
- `closure_summary`.
Profiles: base
Verified by: AC-085, AC-137..AC-140, AC-145

**REQ-02-098**
If `status='blocked'`, `blocked_reason` MUST be non-empty.
Profiles: base
Verified by: AC-085, AC-137..AC-140, AC-145

**REQ-02-099**
If `status='done'`, `completed_at` MUST be present and MUST NOT be earlier than `created_at`.
Profiles: base
Verified by: AC-085, AC-137..AC-140, AC-145

**REQ-02-100**
An active `task_request` with `status` not in `done` or `canceled` MUST NOT be ownerless.
Profiles: base
Verified by: AC-085, AC-137..AC-140, AC-145

**REQ-02-101**
If `linked_record_ids[]` or `decision_record_id` are persisted as denormalized convenience fields, authoritative cross-record association MUST still be representable through generic `record_links`.
Profiles: base
Verified by: AC-085, AC-137..AC-140, AC-145

**REQ-02-233**
When `decision_record_id` is present on a live (non-deleted) `task_request`, it MUST reference one same-incident active `decision` record. Inverse application, including whole-row restore, MUST establish this against the current Records envelope and Decision source in the applying transaction. A retained reference whose target is deleted, absent, of another type or incident, or lacks its Decision source MUST reject the inverse with `target_not_reversible` and no partial mutation; a null retained reference requires no Decision target. If `decision_record_id` is implemented as a denormalized convenience scalar, set and clear operations for that field MUST remain atomically consistent with the authoritative `record_links` representation required by REQ-02-101. Ordinary Task create and patch MUST hold transaction-scoped `FOR NO KEY UPDATE` locks on each supplied non-null Decision envelope and shared locks on its typed source through commit. Envelope admission MUST precede mirrored Link writes, serializing overlapping Decision-reference writers without a shared-lock upgrade, and MUST recheck active same-incident typed state after any wait and before writing. Invalid targets retain the field-scoped `invalid_mutation_payload/invalid_value` response with no source, history, projection, publication or receipt changes. Null clears require no target lock; exact committed replay precedes fresh reference admission.
A deleted Task MAY retain a reference to a deleted same-incident typed Decision;
its retained reference MUST still resolve to both the Decision envelope and source.
Deleting a Decision with any live Task scalar reference MUST fail closed, including
references from done or canceled Tasks and references without a materialized Link.
The Task/Decision owner MUST evaluate this after the Decision envelope lock is held,
including references committed while deletion awaited that lock. A rejection MUST
return non-retryable `record_delete_blocked` with only the target Decision record ID
and `reason_code=active_incoming_task_decision_reference`, preserving source,
envelope, versions, history, projections, Collaboration intents and receipts.
Clearing the reference or deleting its Task permits retry of the same failed
Decision delete request. Deleted Tasks contribute no active incoming reference.
Restoring a Task Request to live state MUST validate every retained non-null
requester Party and Decision reference against its current same-incident active
Records envelope and typed source. After protecting the Task envelope and checking
version/tombstone state, validation MUST hold non-waiting locks on referenced
envelopes and sources in ascending record UUID order through commit: Party
envelopes and both typed sources use shared locks; Decision envelopes use
`FOR NO KEY UPDATE` to avoid later mirrored-Link or projection lock upgrades.
An unavailable target returns `record_restore_blocked` with
`reason_code=inactive_task_reference`; dependency-lock contention returns retryable
`record_locked` for the Task. Details MUST disclose only the Task record ID and,
for the blocked response, that safe reason. Rejection MUST preserve the Task's
tombstone, source, version, history, projections, Collaboration intent and receipt.
Repairing a dependency permits the same failed restore request to be retried.
Null references require no dependency lookup. Restoration MUST preserve requester
text independently and MUST NOT synthesize or remove non-row associations.

Task inverse application MUST preserve coherence with materialized distinguished
Decision associations. Before applying a retained scalar, the Task owner MUST
read Links-owned, non-deleted bindings for its `task.decision_record_id` field,
including bindings hidden from active-link views by a deleted endpoint. If any
binding exists, exactly one MUST have type `references_record` and destination
equal to the retained non-null Decision scalar. A retained null scalar, unequal
destination, wrong link type or multiple bindings MUST reject the inverse as
`target_not_reversible` without partial effects. An absent materialized binding
alone does not reject the scalar; the current typed-target guard still applies.
This comparison MUST use a typed Links-owned read capability. Whole-row restore
MUST NOT synthesize, delete or revive Links to satisfy it; whole-change-set inverse
MAY satisfy it through the declared companion mutations in reverse source order.

Profiles: base
Verified by: AC-319

##### 10.4.1.1 Task-request lifecycle machine

The current profile defines `task_request.status` as a normative lifecycle machine rather than only a closed vocabulary.

The authoritative machine condition is determined by persisted `status` together with `blocked_reason`, `completed_at`, `owner_user_id`, and `created_at`.

The machine states mean:

- `open`: the task exists and is not currently being worked,
- `in_progress`: the task is actively being worked,
- `blocked`: the task cannot proceed until a prerequisite or dependency is resolved,
- `done`: the task is complete,
- `canceled`: the task is no longer being pursued.

Allowed lifecycle triggers are record creation that sets an initial `status` and later record patches that change `status` or one of the guard fields above.

Initial creation MAY set `status` to any value in the closed vocabulary.

The legal persisted status transitions are:

- `open` -> `in_progress`, `blocked`, `done`, or `canceled`,
- `in_progress` -> `open`, `blocked`, `done`, or `canceled`,
- `blocked` -> `open`, `in_progress`, `done`, or `canceled`,
- `done` -> `open`, `in_progress`, or `blocked`,
- `canceled` -> `open`, `in_progress`, or `blocked`.

**REQ-02-102**
A write that leaves `status` unchanged is not a transition. It MUST be treated as legal under this machine if the resulting record still satisfies all guards in this subsection. Core 01 REQ-01-058 decides, as for any record patch, whether the write changes anything, and refuses one that does not.
Profiles: base
Verified by: AC-085, AC-137..AC-140, AC-145

**REQ-02-103**
The resulting authoritative row MUST satisfy all of the following guards:

- if `status='blocked'`, `blocked_reason` MUST be non-empty,
- if `status!='blocked'`, `blocked_reason` MUST be absent or empty,
- if `status='done'`, `completed_at` MUST be present and MUST NOT be earlier than `created_at`,
- if `status!='done'`, `completed_at` MUST be absent,
- if `status` is `open`, `in_progress`, or `blocked`, `owner_user_id` MUST be present.
Profiles: base
Verified by: AC-085, AC-137..AC-140, AC-145

**REQ-02-104**
When a successful write changes `status` away from `blocked`, the implementation MUST clear persisted `blocked_reason` before commit.
Profiles: base
Verified by: AC-085, AC-137..AC-140, AC-145

**REQ-02-105**
When a successful write changes `status` away from `done`, the implementation MUST clear persisted `completed_at` before commit.
Profiles: base
Verified by: AC-085, AC-137..AC-140, AC-145

**REQ-02-106**
When a successful write sets `status='done'` and the client did not supply `completed_at`, the implementation MUST set `completed_at` to the commit timestamp before commit.
Profiles: base
Verified by: AC-085, AC-137..AC-140, AC-145

**REQ-02-107**
Any other attempted write set that would leave the resulting record outside these invariants MUST be rejected as an illegal transition.
Profiles: base
Verified by: AC-085, AC-137..AC-140, AC-145

**REQ-02-108**
A requested transition from `done` to `canceled` or from `canceled` to `done` MUST be rejected as an illegal transition.
Profiles: base
Verified by: AC-085, AC-137..AC-140, AC-145

**REQ-02-109**
A successful lifecycle transition MUST be committed through the ordinary record-mutation path, increment `row_version`, append a `change_set` and mutation entries, update derived projections, and emit the ordinary `record_changed` signal for that record. A rejected lifecycle transition MUST return the stable lifecycle-validation error defined by Core 01 §3.3.6 and MUST leave authoritative persisted state unchanged.
Profiles: base
Verified by: AC-085, AC-137..AC-140, AC-145

**REQ-02-109a — Task-request fail-closed behaviour**
The Task-request machine condition is `status`; `blocked_reason`, `completed_at`, `owner_user_id`, and `created_at` are its guard fields under REQ-02-103. The behaviour follows the persisted state:

- A persisted `status` outside the closed vocabulary is a storage invariant failure. Any request that reads the row's machine condition or mutates the row MUST fail with `internal_error`, MUST commit nothing, and MUST NOT report `illegal_transition`.
- A persisted row whose `status` is legal but which violates REQ-02-103 is inconsistent. Every mutation of it MUST fail with `409 illegal_transition`, `reason_code = inconsistent_machine_state`, and `violated_guards[]` naming each violated REQ-02-103 guard, and it MUST commit nothing.
- The exception is a mutation or rollback whose resulting row satisfies every REQ-02-103 guard and whose status change, if any, is legal under this subsection. That is the explicit corrective action, and it commits through the ordinary path.
- Restore of a Task whose restored row violates REQ-02-103 MUST be blocked with `record_restore_blocked` and `reason_code=task_lifecycle_inconsistent` (Core 01 restore admission); it commits nothing.
- Outside that inconsistency, a write rejected by the transition matrix uses `reason_code = transition_not_allowed`, and a write whose resulting row violates a guard uses `reason_code = guards_not_satisfied`.

Profiles: base
Verified by: AC-145, AC-313, AC-606

#### 10.4.2 `decision` record type

**REQ-02-110**
The base profile MUST model rationale-bearing incident coordination choices as first-class `decision` records.
Profiles: base
Verified by: AC-086, AC-141..AC-145

**REQ-02-111**
A `decision` record MUST carry, at minimum:

- stable `record_id`,
- owning `incident_id`,
- `decision_type` from the exact closed vocabulary defined in §18,
- `summary`,
- `status` from the exact closed vocabulary defined in §18,
- `owner_user_id`,
- `decided_at`,
- `rationale`.
Profiles: base
Verified by: AC-086, AC-141..AC-145

**REQ-02-112**
A `decision` record and its Decision view MUST also support, at minimum, the following optional authored or projected fields when present:

- `support_refs[]`,
- `affected_record_ids[]`,
- read-only projected `supersedes_record_id` derived from the authoritative supersession relation.
Profiles: base, snapshot_reporting
Verified by: AC-086, AC-141..AC-145

**REQ-02-113**
If `affected_record_ids[]` are persisted as denormalized convenience fields, authoritative cross-record association MUST still be representable through typed `record_links`. `supersedes_record_id` MUST NOT be persisted as authoritative Decision source state in the current profile; when exposed, it is only a read-only computed projection of the active typed `record_links` supersession relation.
Profiles: base
Verified by: AC-086, AC-141..AC-145

##### 10.4.2.1 Decision lifecycle machine

**REQ-02-114**
The current profile defines `decision.status` as a normative lifecycle machine rather than only a closed vocabulary. The `approved` state is an incident-coordination state. It MUST NOT be interpreted as a generalized reviewer or administrator approval gate for ordinary row edits.
Profiles: base
Verified by: AC-086, AC-141..AC-145, AC-314

The authoritative machine condition is determined by persisted `status` together with the authoritative decision-to-decision `record_links` relation using `link_type='supersedes'`, `owner_user_id`, and `decided_at`. Any exposed `supersedes_record_id` field remains a read-only computed projection of that relation and MUST NOT be treated as Decision source state. If these persisted inputs do not resolve to exactly one legal machine condition, the decision record is inconsistent. Ordinary Decision grid mutations, including direct status writes, non-status scalar writes, relationship collection writes, and ordinary explicit supersession actions, MUST fail closed while the decision record is inconsistent. Returning the decision record to a legal machine condition MUST require rollback or another explicit corrective action that restores exactly one legal machine condition.

Decision deletion MUST leave every surviving live Decision directly connected by
an active `supersedes` relation in a legal machine condition after excluding the
deleted endpoint's relations. The source owner MUST evaluate this in the current
transaction after Revisions protects the affected envelopes, using Links-owned
facts and protected Decision source state. A violation returns non-retryable
`record_delete_blocked` with only the selected Decision record ID and
`reason_code=decision_supersession_dependency`. The Task-reference guard in
REQ-02-233 precedes this guard. Rejection preserves all source, envelope, history,
projection, Collaboration and receipt state. Deletion MUST NOT repair a surviving
Decision by changing its status or deleting its retained relation rows. Deleting
the superseded target first permits retry of a previously blocked replacement
delete when the remaining live machines are legal.

A deleted Decision MAY retain its source status while endpoint deletion hides its
supersession relations. The active-relation machine requirement applies to live
Decisions; deleted state does not waive source scalar, actor, type or incident
validity. Restoring an endpoint MUST re-establish legal live machine state for
that Decision and every live directly related Decision after reactivating exactly
the retained non-deleted supersession relations whose other endpoint is live.
Retained supersession endpoints MUST be distinct typed Decisions in the same
incident. A peer that remains deleted contributes no active relation and need not
satisfy the active machine. The owner MUST read retained relations through Links,
validate current typed source after Revisions protects the affected envelopes,
and acquire typed source locks in UUID order without waiting. Invalid prospective
state returns non-retryable `record_restore_blocked` with only the selected
Decision ID and `reason_code=decision_supersession_dependency`. Source lock
contention returns retryable `record_locked` identifying only the selected record.
Both failures preserve source, envelope, history, projection, Collaboration and
receipt state. Restore MUST NOT normalize statuses or mutate retained relations;
retry after an explicit corrective action uses ordinary unconsumed request identity.

The machine states mean:

- `proposed`: candidate decision under consideration,
- `approved`: accepted as the current intended course of action but not necessarily yet carried out,
- `rejected`: considered and declined,
- `executed`: carried out,
- `superseded`: overtaken before execution by a later accepted decision.

Allowed lifecycle triggers are record creation that sets an initial `status`, later record patches that change `status`, and the explicit supersession flow that links one decision to another.

**REQ-02-115**
Initial creation MAY set `status` to `proposed`, `approved`, `rejected`, or `executed`. Initial creation MUST NOT set `status='superseded'`.
Profiles: base
Verified by: AC-086, AC-141..AC-145

The legal direct status transitions are:

- `proposed` -> `approved`, `rejected`, or `executed`,
- `approved` -> `executed`.

**REQ-02-116**
A direct write that leaves `status` unchanged is not a transition. It MUST be treated as legal under this machine if the resulting record still satisfies this subsection, except that a direct write whose requested or resulting `status` is `superseded` MUST still be rejected because `superseded` is reachable only through the explicit supersession flow. Core 01 REQ-01-058 decides, as for any record patch, whether the write changes anything, and refuses one that does not.
Profiles: base
Verified by: AC-086, AC-141..AC-145

`rejected`, `superseded`, and `executed` are terminal persisted statuses for direct status writes.

**REQ-02-117**
A direct write that would change `status` from `approved` to `rejected`, from `rejected` to `proposed`, from `executed` to any other value, or to `superseded` MUST be rejected as an illegal transition. A later contrary choice MUST be modeled as a new decision rather than as an in-place reversal of a `rejected`, `superseded`, or `executed` record.
Profiles: base
Verified by: AC-086, AC-141..AC-145

**REQ-02-118**
The explicit supersession flow MUST satisfy all of the following:

- the superseding decision and the target decision MUST be different records in the same incident,
- the superseding decision MUST already have `status` `approved` or `executed`,
- the target decision MAY have `status` `proposed`, `approved`, or `executed`,
- the committed action MUST persist the authoritative supersession relation as a typed `record_links` row with `link_type='supersedes'` from the superseding decision to the target decision; the Decision view MUST derive any exposed `decision.supersedes_record_id` read-only field from that active relation,
- if the target decision has `status` `proposed` or `approved`, the same committed action MUST set the target decision's persisted `status` to `superseded`,
- if the target decision has `status` `executed`, the target decision MUST remain `executed`; the decision view MUST surface `decision.is_superseded=true` for that record, and the persisted `status` MUST NOT change away from `executed`.
Profiles: base
Verified by: AC-086, AC-141..AC-145

**REQ-02-119**
A successful lifecycle transition or explicit supersession action MUST be committed through the ordinary record-mutation path, increment `row_version` on every changed record, append a `change_set` and mutation entries, update derived projections, and emit the ordinary `record_changed` signal for each changed record. A rejected lifecycle transition or supersession action MUST return the stable lifecycle-validation error defined by Core 01 §3.3.6 and MUST leave authoritative persisted state unchanged.
Profiles: base
Verified by: AC-086, AC-141..AC-145

#### 10.4.3 Ownership and hot-path boundary

`ownership` is not a standalone current-profile record type.

**REQ-02-120**
Ownership MUST instead be modeled as a required `owner_user_id` on coordination objects such as `task_request`, `decision`, `status_review`, `lesson`, handoff artifacts that require accountable follow-through, and evidence-request records when the evidence model is used in request mode. Supplemental party references such as requester, collector, source, audience, or attendee links MUST NOT replace this accountable internal assignee field.
Profiles: base
Verified by: AC-085..AC-086, AC-090, AC-278

**REQ-02-121**
Routine timeline, host, identity, note, and evidence editing MUST NOT require owner, approver, challenge, or checklist fields merely to preserve the primary capture path.
Profiles: base
Verified by: AC-085..AC-086, AC-090

**REQ-02-122**
The base profile MUST NOT introduce a generalized approval workflow for ordinary row edits in order to support analyst-work coordination objects.
Profiles: base
Verified by: AC-085..AC-086, AC-090

#### 10.4.4 Structured coordination artifact types

**REQ-02-123**
The current profile MUST keep the following coordination surfaces artifact-backed rather than promoting them to first-class `record_type`s:

- communications log artifacts with `artifact_type='comm_log'`,
- handoff artifacts with `artifact_type='handoff'`,
- status-review artifacts with `artifact_type='status_review'`,
- lesson or follow-up artifacts with `artifact_type='lesson'`.

Workbook-native view schemas, and any non-canonical helper configuration used to realize them, do not change this artifact-backed storage decision.
Workbook-native public surface identity does not make workbook presentation code the source-record owner for these artifact-backed coordination objects. The artifact-backed source model owns their create, patch, minimum-signal validation, defaults, and structured state; typed links own durable inter-record relationships; projections own row/query materialization; revisions own history and conflict substrate; and collaboration publication owns replayable record-change event emission after successful commits.
Profiles: base
Verified by: AC-087..AC-089, AC-281..AC-284

**REQ-02-124**
A `comm_log` artifact MUST carry, at minimum:

- `comm_id`,
- `comm_type` from the exact closed vocabulary defined in §18,
- `timestamp_utc`,
- `audience`,
- `channel_or_meeting`,
- `summary`.

`audience` remains required source-preserving text even when supplemental party references are also present. `comm_id` MUST be immutable after first commit.
Profiles: base
Verified by: AC-087..AC-089, AC-278, AC-281

**REQ-02-125**
A `comm_log` artifact MUST also be able to persist, at minimum, the following optional fields when present:

- `decision_ids[]`,
- `action_task_ids[]`,
- `next_report_at`,
- `privilege_tag`,
- `audience_party_ids[]`,
- `attendee_party_ids[]`.

These supplemental party references MUST NOT replace required `audience` text. The base profile defines no separate `comm_log.attendee_text` source field; attendee participant structure is carried by `attendee_party_ids[]`.
Profiles: base
Verified by: AC-087..AC-089, AC-278, AC-281

**REQ-02-126**
A `handoff` artifact MUST carry, at minimum:

- `handoff_id`,
- `timestamp_utc`,
- `outgoing_owner_user_id`,
- `incoming_owner_user_id`,
- `current_state_summary`.

`handoff_id` MUST be immutable after first commit.
Profiles: base
Verified by: AC-087..AC-089, AC-282

**REQ-02-127**
A `handoff` artifact MUST also be able to persist, at minimum, the following optional fields when present:

- `open_task_ids[]`,
- `open_decision_ids[]`,
- `open_risk_refs[]`,
- `next_checks`,
- `acknowledged_at`.

The system MUST also expose deterministic derived `handoff.ack_state` with exact tokens `pending` and `acknowledged`. `handoff.ack_state` MUST be `pending` when `acknowledged_at IS NULL` and `acknowledged` when `acknowledged_at IS NOT NULL`. The canonical ascending comparison order is `pending`, then `acknowledged`.
Profiles: base
Verified by: AC-087..AC-089, AC-282

**REQ-02-128**
A `status_review` artifact MUST carry, at minimum:

- `status_review_id`,
- `timestamp_utc`,
- `review_owner_user_id`,
- `current_state_summary`.

`status_review_id` MUST be immutable after first commit.
Profiles: base
Verified by: AC-087..AC-089, AC-282..AC-283

**REQ-02-129**
A `status_review` artifact MUST also be able to persist, at minimum, the following optional fields when present:

- `blocked_task_ids[]`,
- `pending_evidence_ids[]`,
- `open_decision_ids[]`,
- `active_risks_summary`,
- `next_report_at`.
Profiles: base
Verified by: AC-087..AC-089, AC-282..AC-283

**REQ-02-130**
A `lesson` artifact MUST carry, at minimum:

- `lesson_id`,
- `timestamp_utc`,
- `summary`,
- `owner_user_id`.

`lesson_id` MUST be immutable after first commit.
Profiles: base
Verified by: AC-087..AC-089, AC-282..AC-284

**REQ-02-131**
A `lesson` artifact MUST also be able to persist, at minimum, the following optional fields when present:

- `follow_up_task_ids[]`,
- `closure_state`,
- `evidence_refs[]`.

`closure_state` MUST use the exact closed vocabulary defined in §18.
Profiles: base
Verified by: AC-087..AC-089, AC-282..AC-284

**REQ-02-132**
These coordination artifact types MUST reuse the shared artifact model, revision history, tags, `record_links`, projections, and `view_schema_id` contracts. They MUST NOT introduce Notes-specific or artifact-type-specific standalone storage silos.
Profiles: base
Verified by: AC-087..AC-089, AC-281..AC-284

**REQ-02-133**
- The nine coordination record-reference fields `comm_log.decision_ids[]`, `comm_log.action_task_ids[]`, `handoff.open_task_ids[]`, `handoff.open_decision_ids[]`, `status_review.blocked_task_ids[]`, `status_review.pending_evidence_ids[]`, `status_review.open_decision_ids[]`, `lesson.follow_up_task_ids[]`, and `lesson.evidence_refs[]` are denormalized convenience projections that use the public `record_ref` family defined by Core 01. Their authoritative association remains representable through typed `record_links`.
- Where such fields are realized through `record_links`, the field-derived base-profile relation token is `references_record`, and the public item kind remains `record_ref` rather than `decision_ref`, `task_ref`, or `evidence_ref`.
- `comm_log.audience_party_ids[]` and `comm_log.attendee_party_ids[]` are public `party_ref` collections whose public target identifier remains `party_id` even when storage uses a record envelope internally.
- `handoff.open_risk_refs[]` uses dedicated child rows with stable `risk_ref_id` and source-preserving `risk_ref_text`. Each `risk_ref_id` is scoped to exactly one parent `handoff` artifact, is not a generic `record_id`, and coalesces duplicates only within that parent `handoff` by normalized `risk_ref_text`. This model does not imply a first-class `risk` record type in the current profile.
Profiles: base
Verified by: AC-087..AC-089, AC-281..AC-284

#### 10.4.4A Tagged-variant registry for artifact-backed notes, coordination artifacts, and structured findings

**REQ-02-250**
The current profile MUST define one closed tagged-variant registry for the artifact-backed family consisting exactly of `note`, `comm_log`, `handoff`, `status_review`, `lesson`, and `finding`. The canonical registry row order is that same sequence. This registry inventories current-profile variant membership for artifact-backed notes, structured coordination artifacts, and structured findings. It MUST NOT be interpreted as a registry for every artifact-backed workbook surface in the current profile.
Profiles: base
Verified by: AC-410

**REQ-02-251**
Each registry row MUST define exactly:

- `artifact_variant_id`,
- `durable_discriminator`,
- optional `subkind_dimension`,
- `public_surface_ref`,
- `identifier_field`,
- `required_structured_state[]`,
- `optional_structured_state[]`,
- `lifecycle_notes`.

A name's presence in `required_structured_state[]` means the variant contract defines that structured-state dimension in the current profile. It does not by itself define create-time non-null policy, omitted-versus-`null` behavior, defaults, write targets or actions, or public discovery metadata. `required_structured_state[]` and `optional_structured_state[]` inventory variant membership and minimum structured-state shape only. Exhaustive per-surface field membership, create-time behavior, omitted-versus-`null` behavior, defaults, write targets or actions, and public discovery metadata remain owned by Core 01 §7.4.
Profiles: base
Verified by: AC-410

**REQ-02-252**
The current-profile registry rows are:

- `note`: `artifact_variant_id='note'`; `durable_discriminator=artifact_type='note'`; `public_surface_ref=cartulary.view.notes.v1 (required built-in sheet)`; `identifier_field=record_id`; `required_structured_state[]=[title, body]`; `optional_structured_state[]=[tags via record_tags]`; `lifecycle_notes=shared artifact lifecycle only; Notes-sheet create and add-linked-note create use the same underlying artifact shape`.
  The Note title/body members are nullable under Core01 REQ-01-329; required structured state names the represented members, not a requirement for both non-null values. The minimum create signal is not an ongoing retained-row invariant.
- `comm_log`: `artifact_variant_id='comm_log'`; `durable_discriminator=artifact_type='comm_log'`; `public_surface_ref=cartulary.view.comm_log.v1 (required workbook-native coordination surface)`; `identifier_field=comm_id`; `required_structured_state[]=[comm_id, comm_type, timestamp_utc, audience, channel_or_meeting, summary]`; `optional_structured_state[]=[decision_ids[], action_task_ids[], next_report_at, privilege_tag, audience_party_ids[], attendee_party_ids[]]`; `lifecycle_notes=audience text remains required source-preserving text even when supplemental party refs are present`.
- `handoff`: `artifact_variant_id='handoff'`; `durable_discriminator=artifact_type='handoff'`; `public_surface_ref=cartulary.view.handoff.v1 (required workbook-native coordination surface)`; `identifier_field=handoff_id`; `required_structured_state[]=[handoff_id, timestamp_utc, outgoing_owner_user_id, incoming_owner_user_id, current_state_summary]`; `optional_structured_state[]=[open_task_ids[], open_decision_ids[], open_risk_refs[], next_checks, acknowledged_at]`; `lifecycle_notes=derived ack_state uses exact tokens pending|acknowledged; risk refs are child rows rather than first-class risk records`.
- `status_review`: `artifact_variant_id='status_review'`; `durable_discriminator=artifact_type='status_review'`; `public_surface_ref=cartulary.view.status_review.v1 (required workbook-native coordination surface)`; `identifier_field=status_review_id`; `required_structured_state[]=[status_review_id, timestamp_utc, review_owner_user_id, current_state_summary]`; `optional_structured_state[]=[blocked_task_ids[], pending_evidence_ids[], open_decision_ids[], active_risks_summary, next_report_at]`; `lifecycle_notes=coordination artifact only; no separate subtype lifecycle machine beyond ordinary artifact lifecycle`.
- `lesson`: `artifact_variant_id='lesson'`; `durable_discriminator=artifact_type='lesson'`; `public_surface_ref=cartulary.view.lesson.v1 (required workbook-native coordination surface)`; `identifier_field=lesson_id`; `required_structured_state[]=[lesson_id, timestamp_utc, summary, owner_user_id]`; `optional_structured_state[]=[follow_up_task_ids[], closure_state, evidence_refs[]]`; `lifecycle_notes=closure_state uses the exact closed vocabulary defined in §18; lessons remain artifact-backed and reuse shared history and links`.
- `finding`: `artifact_variant_id='finding'`; `durable_discriminator=artifact_type='finding'`; `subkind_dimension=finding.kind`; `public_surface_ref=cartulary.view.findings.v1 (standardized optional workbook surface)`; `identifier_field=record_id`; `required_structured_state[]=[finding.kind, statement, state, confidence_score, owner_user_id]`; `optional_structured_state[]=[closed_at, supporting_refs[], contradictory_refs[]]`; `lifecycle_notes=this is the only current-profile row that covers both findings and hypotheses; finding.kind is required structured state; finding.state uses the exact open|closed vocabulary defined in §18; closed_at is server-managed`.
Profiles: base
Verified by: AC-410

**REQ-02-253**
The registry in this subsection is closed for the current profile and MUST apply the following exclusions:

- there is no separate `hypothesis` registry row, no `artifact_type='hypothesis'`, and no `cartulary.view.hypotheses.v1`; current-profile hypotheses are represented only by the `finding` row with `finding.kind='hypothesis'`,
- `task_request` and `decision` are excluded because they are first-class `record_type`s rather than artifact-backed tagged variants,
- `investigative_query` and `forensic_keyword` are excluded because they remain separately governed optional artifact-backed surfaces under §10.4.6 rather than members of this closed tagged family.
Profiles: base
Verified by: AC-410

#### 10.4.5 Hypothesis boundary

**REQ-02-134**
Current-profile hypotheses MUST remain artifact-backed. The canonical durable current-profile representation of a hypothesis is `artifact_type='finding'` with required `finding.kind='hypothesis'`. New current-profile writes MUST NOT use `artifact_type='hypothesis'`. An implementation MAY accept legacy `artifact_type='hypothesis'` only through migration or import pathways that normalize the row to `artifact_type='finding'` plus `finding.kind='hypothesis'` before durable commit. Hypotheses MUST NOT be promoted to a first-class `record_type` until repeated usage demonstrates a need for explicit competing-hypothesis tracking, support and contradiction sets, state transitions, or reviewer-visible hypothesis history that artifact-backed tracking cannot satisfy.
Profiles: base
Verified by: AC-089, AC-101, AC-285, AC-410

#### 10.4.6 Optional structured findings, investigative-query, and forensic-keyword surfaces

The base profile does not require dedicated built-in sheets for findings, investigative queries, or forensic keywords.

The current implementation exposes all three standardized optional workbook surfaces as contract-backed system views. Findings use the tagged artifact-variant discriminator `artifact_type='finding'` plus `finding.kind`; investigative queries and forensic keywords use the separate durable artifact discriminators `artifact_type='investigative_query'` and `artifact_type='forensic_keyword'`. Those two discriminators are optional-surface source filters only and MUST NOT be added to the closed tagged artifact-variant registry in §10.4.4A.

**REQ-02-135**
If the implementation exposes findings, investigative queries, or forensic keywords as workbook surfaces in the current profile, those surfaces MUST remain artifact-backed and their defining fields MUST be persisted as structured state rather than only in `custom_attrs`.
Profiles: base
Verified by: AC-089, AC-101, AC-285..AC-287

**REQ-02-136**
A structured finding row MUST be able to persist, at minimum:

- `finding.kind` from the exact closed vocabulary defined in §18,
- `statement`,
- `state` from the exact closed vocabulary defined in §18,
- `confidence_score`,
- `owner_user_id`,
- optional `closed_at`,
- optional supporting or contradictory record references.

`finding.kind` MUST be required structured state. It MUST be writable ordinary state with full history, and it MUST NOT be inferred from `artifact_type`, free text, or workbook-surface identity. The lightweight `finding.state` lifecycle remains the exact `open | closed` vocabulary defined in §18. `closed_at` MUST be server-managed and MUST be set only when the finding transitions to `state='closed'`. Supporting or contradictory references MUST remain structured link or child-row state rather than JSON-only blobs. The system MUST also expose read-only derived `finding.confidence_band` using the mapping and canonical ascending comparison order defined by REQ-02-091.
Profiles: base
Verified by: AC-089, AC-101, AC-285

**REQ-02-137**
A structured investigative-query subtype MUST be able to persist, at minimum:

- `query_id`,
- `platform`,
- `purpose`,
- `query_text`,
- `created_by_user_id`.

`query_id` MUST be immutable after first commit.
Profiles: base
Verified by: AC-101, AC-286

**REQ-02-138**
A structured forensic-keyword subtype MUST be able to persist, at minimum:

- `keyword_id`,
- `pattern`,
- `reason`,
- `match_mode` from the exact closed vocabulary defined in §18,
- `case_sensitive`.

`keyword_id` MUST be immutable after first commit.
Profiles: base
Verified by: AC-101, AC-287

### 10.5 Snapshot and reporting extension objects

**REQ-02-139**
If the Snapshot and Reporting Extension Profile is implemented, the domain model MUST also support structured metadata for:

- immutable snapshot descriptors,
- canonical export-model fields and blocks with stable export-model paths over the current base-profile workbook surfaces,
- versioned redaction profiles,
- versioned template contracts,
- redaction manifests,
- artifact release records.
Profiles: snapshot_reporting
Verified by: AC-030..AC-032, AC-056..AC-062, AC-071, AC-091, AC-104..AC-106, AC-113..AC-115, AC-333

**REQ-02-140**
At minimum, an immutable snapshot descriptor MUST persist:

- `snapshot_id`,
- `incident_id`,
- `created_by_user_id`,
- `created_at`,
- `snapshot_at`,
- `source_change_set_high_watermark`,
- an internal canonical source-boundary JSON object sufficient to reproduce the public boundary token,
- `derivation_version`,
- `export_model_sha256`.

These fields are snapshot-boundary state only. Template selectors, redaction-profile selectors, release-state metadata, approval metadata, and rendered-output hashes belong to release records rather than to the snapshot descriptor.
Profiles: snapshot_reporting
Verified by: AC-030..AC-032, AC-056..AC-062, AC-071, AC-091, AC-104..AC-106, AC-113..AC-115

**REQ-02-141**
For rendered-output lifecycle, the authoritative persisted state MUST be artifact-scoped release records plus any bound approval records. Public release resources MAY surface snapshot-boundary fields by deterministic join to the bound immutable snapshot descriptor, but those fields MUST NOT require the snapshot descriptor itself to persist template, redaction-profile, output, or lifecycle state.
Profiles: snapshot_reporting
Verified by: AC-030..AC-032, AC-056..AC-062, AC-071, AC-091, AC-104..AC-106, AC-113..AC-115

For this lifecycle, the logical output slot is the bound release tuple excluding `output_sha256` and including canonical `recipient_partition_refs[]`.

**REQ-02-142**
`release_state` MUST use the exact closed vocabulary defined in §18. `approved_at`, `invalidated_at`, `published_at`, and optional `invalidation_reason` are artifact-scoped release metadata and MUST remain on the release record rather than on the snapshot descriptor.
Profiles: snapshot_reporting
Verified by: AC-030..AC-032, AC-056..AC-062, AC-071, AC-091, AC-104..AC-106, AC-113..AC-115

A rendered output enters `pending_approval` when bytes and `output_sha256` exist for one immutable release tuple but the required approvals are not yet satisfied. It enters `approved` only when the required approvals are satisfied for that exact release record. It enters `published` only through an explicit publish action after approval. It enters `invalidated` when a different artifact for the same logical output slot supersedes it, when `output_sha256` changes for that slot, or when the implementation can no longer attest that the required approval set applies to that exact artifact. It enters `render_failed` only for an admitted durable render candidate that fails closed before output bytes exist; in that state output and manifest fields are nullable and `render_failed_reason_code` is required.

**REQ-02-143**
Each exportable field or block in the canonical export model MUST persist:

- a stable export-model path,
- exactly one `content_class`,
- deterministic order metadata sufficient to reproduce export ordering,
- a `source_family` when the field or block is derived from a workbook family,
- when `content_class='curated_narrative'`, zero or more `support_refs[]`.
Profiles: snapshot_reporting
Verified by: AC-030..AC-032, AC-056..AC-062, AC-071, AC-091, AC-104..AC-106, AC-113..AC-115, AC-333

**REQ-02-143a**
If the Snapshot and Reporting Extension Profile is implemented, Core source state MUST expose the Reporting-facing fields needed for deterministic recipient partitioning and timeline ordering:

- `record_party_assignment.v1` for Host and Identity subjects, with exactly one active assignment per `(subject_record_id, party_id, assignment_kind)` at a snapshot boundary;
- a stable `party_partition_segment` for every Party that can appear in `recipient_partition_refs[]`;
- a Party public-directory-eligibility flag whose omitted or absent value means not eligible for public Party labeling;
- immutable `record_created_at` for every selected timeline event, available at the same snapshot boundary as the event source record.

These fields are source-state facts only. Core 02 MUST NOT define report redaction, recipient-specific rendering, token substitution, diagram labels, or release approval behavior. If any required field is unavailable for an external-release render, the Snapshot and Reporting profile MUST fail closed through the Reporting owner rather than deriving an implementation-local substitute.
Profiles: snapshot_reporting
Verified by: AC-030..AC-032, AC-056..AC-062, AC-071, AC-091, AC-104..AC-106, AC-113..AC-115

**REQ-02-143a.1 — Timeline ordering facts at the snapshot boundary**
For the Snapshot and Reporting Extension Profile, the Timeline owner MUST supply one typed ordering fact per selected Timeline source record, in the same transaction as its source fields. It contains the explicit record ID, immutable `records.created_at`, `activity_sort_ts`, `activity_parse_state`, `activity_precision_rank`, `date_entered_sort_key`, and `time_bucket`. Missing, duplicate, foreign, or invalid facts fail snapshot materialization; consumers MUST NOT synthesize them from record selectors, snapshot capture time, mutable projections, or viewer settings.

The owner attempts the existing explicit-UTC Activity UTC forms first, then the existing explicit-offset Activity Local forms. A successful interpretation produces UTC, `parsed`, `parsed_time`, and precision rank `5` for minute input or `6` for second input. Fractional seconds use a decimal point and one through six digits; precision beyond microseconds is unresolved, never rounded or truncated. Source text is preserved. Ordering timestamps and immutable creation time serialize with exactly six fractional digits. Empty or absent activity inputs produce `missing`. If neither input resolves, classify the first nonempty input: a valid local wall-clock minute/second value without an offset is `ambiguous`; a valid year, year-month, date, or date plus hour is `incomplete`; other values are `unparseable`. All unresolved cases have null activity timestamp, precision rank `0`, and `unresolved_time`. No timezone or missing component is inferred.

The date-entered key is an exact valid ISO date or the UTC date of a supported explicit UTC/offset date-time; otherwise it is null. These rules define Reporting-facing source facts only and do not change live workbook sorting or editing. Reporting owns row ordering, template selection, display formatting, and redaction of source time text; raw source text MUST NOT be duplicated into an ungoverned display channel.
Profiles: snapshot_reporting
Verified by: AC-030..AC-032, AC-056..AC-062, AC-071, AC-091, AC-104..AC-106, AC-113..AC-115

**REQ-02-143a.2 — Assignment source ownership and version identity**
Host and Identity party assignments use Links-owned `references_record`
collections. Their exact field keys are `host.subject_party_ids`,
`host.responsible_party_ids`, `host.observer_party_ids`, and the corresponding
`identity.*` keys. The field prefix MUST match the source record type, and the
destination MUST be a live Party in the same incident. The three suffixes map
only to `subject_party`, `responsible_party`, and `observer_party`, respectively.
Generic references and other Party collections do not imply an assignment.
The Host/Identity owner coordinates authorized writes, parent record versioning,
history and publication; Links owns collection identity, uniqueness and retained
source facts. Reporting neither writes assignments nor interprets arbitrary link
labels as assignments.

The active assignment projection MUST read the existing active-link relation
and its endpoint types in the same snapshot transaction as source records.
`assignment_id` is the exact link identity; incident, subject, Party, provenance,
creator and creation time come from that source row. The current projection
contains active assignments only, with `assignment_state='active'`,
`source_ref=null`, `superseded_by_assignment_id=null`, and `deleted_at=null`.
Null source reference means this source relation has no separate source-reference
object; a storage selector MUST NOT be invented as provenance. Deleted links or
deleted endpoints do not contribute active facts. Invalid endpoint types,
unavailable identities, unsupported provenance and duplicate active assignments
fail the source projection rather than disappearing from it.

An assignment's `row_version` is an opaque source-state token, not a revision
counter or a claim about unseen history. It is `rpa_` followed by lowercase
SHA-256 hexadecimal over the UTF-8 prefix
`cartulary.record_party_assignment_state.v1` followed by LF and the RFC 8785
canonical JSON of the complete Table 12-A projection excluding `row_version`.
All other members, including explicit nulls, participate; UUIDs use canonical
lowercase text and `created_at` uses UTC with exactly six fractional digits.
No BOM or trailing LF is added to that JSON. Identical projected source state
has the same token; changed projected state has a different token. Consumers
MUST compare tokens for equality only and MUST NOT infer ordering or historical
mutation counts. A later projection shape or token algorithm requires a new
version identity.

The Party owner's current `party_partition_segment` is its immutable canonical
lowercase UUID `record_id`. Public-directory eligibility is false when the
source does not explicitly store an affirmative eligibility decision. Neither
a display label, email address, user identity, nor recipient request establishes
eligibility. These values MUST be exposed as typed source facts and frozen with
the snapshot; they MUST NOT be recovered from mutable current records during
release rendering or from rendered display values.
Profiles: snapshot_reporting
Verified by: AC-030..AC-032, AC-056..AC-062, AC-071, AC-091, AC-104..AC-106, AC-113..AC-115

**REQ-02-143b**
Core 02 owns the exact current-profile source-boundary object identified by
`cartulary.source_boundary.v1`. Its UTF-8 bytes MUST be a whitespace-free JSON object
with members emitted in exactly this order:

```json
{"incident_id":"<lowercase UUID>","incident_version":1,"latest_change_set_id":null,"latest_change_set_created_at":null}
```

`incident_id` and a non-null `latest_change_set_id` MUST use canonical lowercase UUID
text. `incident_version` MUST be the positive integer version visible at the same
snapshot boundary. `latest_change_set_created_at` MUST be JSON `null` exactly when
`latest_change_set_id` is JSON `null`; otherwise it MUST be the selected change set's
timestamp normalized to UTC and encoded as RFC3339Nano with the `Z` suffix. No member
may be omitted, renamed, reordered, or added.

The latest visible change set MUST be selected by `created_at DESC, change_set_id DESC`.
Selection, incident-version reading, and canonical serialization MUST use the same
repeatable-read transaction snapshot as snapshot materialization. The public token is
the lowercase hexadecimal SHA-256 digest over exactly those object bytes, prefixed by
`cartulary.source_boundary.v1:`. The hash input MUST NOT include the schema identifier,
prefix, a byte-order mark, whitespace, or a trailing newline. Exact replay MUST retain
the originally committed object bytes and token instead of resolving current state.

Retained relational JSON storage may change whitespace or member order. Its
reader MUST validate the complete closed value through the source-boundary
owner before recovering the exact ordered bytes above. Unknown, duplicate,
omitted, nullability-invalid or noncanonical UUID/timestamp values are invalid;
the token MUST agree with the recovered producer bytes. This is storage
validation, not permission to repair source values or resolve a new boundary.
Profiles: snapshot_reporting
Verified by: AC-030..AC-032, AC-056..AC-062, AC-071, AC-091, AC-104..AC-106, AC-113..AC-115, AC-266

The current canonical derivation id is `cartulary.reporting_derivation_profile.v2`, which materializes `cartulary.reporting_export_model.v8` under the Reporting NLSpec. It covers incident metadata plus active base-profile workbook/reporting surfaces needed for reports: record envelopes, Timeline, hosts, identities, parties, evidence metadata, task requests, decisions, notes, findings and hypotheses, coordination artifacts, active record links, tags, entity mentions, support refs, disclosure-partition refs, and the structural sections, blocks, records, relationships, timeline events, subjects, diagrams, assets, support index, and validation summary required by Reporting. The model MUST retain its exact Reference Pack set ID, digest and immutable provenance captured at snapshot admission. Retired derivation and export-model representations are rejected; no guessed historical binding is assigned and no reader for them exists. The public `source_change_set_high_watermark` value is the opaque token owned by REQ-02-143b. The canonical export model MUST exclude raw blob bytes, blob hashes, storage references, mutable history, deployment auth or admin state, job records, and idempotency records.

**REQ-02-144**
When recipient-specific reporting is implemented, each exportable field or block MUST also be able to carry zero or more stable incident-local `disclosure_partition_refs[]`. Each `disclosure_partition_ref` names an export-only withholding boundary such as an affected party or other approved recipient partition. `disclosure_partition_refs[]` MUST be stored as snapshot or export metadata only. They MUST NOT change live workspace authorization.
Profiles: snapshot_reporting
Verified by: AC-030..AC-032, AC-056..AC-062, AC-071, AC-091, AC-104..AC-106, AC-113..AC-115

**REQ-02-145**
A release record MUST bind, at minimum:

- `release_id`,
- `incident_id`,
- `snapshot_id`,
- `template_id`,
- `template_version`,
- `redaction_profile_id`,
- `redaction_profile_version`,
- `redaction_profile_sha256`,
- `output_kind`,
- `output_media_type`,
- `release_scope`,
- canonical `recipient_partition_refs[]`,
- `output_sha256`,
- `redaction_manifest_sha256`,
- `release_state`,
- `render_failed_reason_code`,
- `created_by_user_id`,
- `created_at`,
- `approved_at`,
- `invalidated_at`,
- `published_at`,
- optional `invalidation_reason`.
Profiles: snapshot_reporting
Verified by: AC-030..AC-032, AC-056..AC-062, AC-071, AC-091, AC-104..AC-106, AC-113..AC-115

The release record, redaction manifest artifact, and approval records MUST all bind the same canonical `recipient_partition_refs[]`, `redaction_profile_sha256`, `output_sha256`, and `redaction_manifest_sha256` values for the artifact under review. A later render whose recipient partitions, profile bytes, manifest bytes, or output bytes differ MUST be represented as a distinct candidate and MUST NOT inherit approval state.

**REQ-02-146**
If approval state is stored, it MUST bind to the release record rather than to mutable incident rows.
Profiles: snapshot_reporting
Verified by: AC-030..AC-032, AC-056..AC-062, AC-071, AC-091, AC-104..AC-106, AC-113..AC-115

`redaction_manifest.v1` MUST be stored as a persisted render artifact or sibling artifact. Its canonical digest MUST be retained even when the full manifest is not included in the public release resource.

## 11. Type registries and view contracts

**REQ-02-147**
Type and icon choices MUST be driven by stable registry keys rather than hard-coded display text.
Profiles: base
Verified by: AC-146..AC-151, AC-152..AC-153, AC-478

**REQ-02-148**
Host types, evidence types, and indicator types MUST resolve through the immutable Reference Pack registries keyed by stable IDs, with the closed content profiles, display labels, categories, icon keys, and stable algorithm IDs defined by the Reference Pack NLSpec. Mutable deployment-local overrides are unsupported. Organization-specific replacements MUST be complete immutable operator-imported pack versions, validated and selected through Reference Data. This requirement does not introduce a registry-token assignment field into a source-owner record schema that has no such field.
Profiles: base
Verified by: AC-146..AC-151, AC-152..AC-153, AC-478

**REQ-02-149**
Indicator-type registries MUST define normalization, validation, defanging, and dedupe behavior for each indicator type. Optional STIX export or mapping data MAY be present in the registry, but it MUST NOT control canonical indicator identity.
Profiles: base
Verified by: AC-146..AC-151, AC-152..AC-153, AC-478

**REQ-02-150**
Entity-bearing columns and import mappings MUST carry stable `field_key` values and `entity_binding_mode` so that mention-versus-entity behavior never depends on a visible header such as `Host`, `User`, or `Account`.
Profiles: base
Verified by: AC-146..AC-151, AC-152..AC-153, AC-478

**REQ-02-151**
View contracts and import mappings that support structured indicator capture from source text MUST declare the eligible `field_key` values. Visible labels MUST NOT determine indicator-capture behavior.
Profiles: base
Verified by: AC-146..AC-151, AC-152..AC-153, AC-478

Timeline v2 import, paste, extraction, and suggestion behavior MUST derive only from stable field keys such as `timeline.ip_address_text` and `timeline.raw_activity_text`; display labels such as `IP Address` and `RAW Activity` are not behavior owners except for the exact header-mapping contract in Core 01 §7.4.1.

### 11.1 Saved-view contract

**REQ-02-152**
A saved view MUST be an incident-scoped configuration object over exactly one
registered `view_schema` admitted by the active base or claimed-extension
profile. A portable saved view MUST bind only to such an admitted schema and
MUST NOT define, infer, or create a custom sheet or custom `view_schema`.
Profiles: base
Verified by: AC-146..AC-149, AC-151, AC-152

**REQ-02-153**
A saved view MUST persist, at minimum:

- stable `saved_view_id`,
- owning `incident_id`,
- immutable `view_schema_id`,
- `scope` with one of `private`, `shared`, or `system`,
- `display_name`,
- normalized `query_json`,
- `layout_json`,
- `owner_user_id`,
- `created_at`,
- `updated_at`,
- monotonically increasing `saved_view_version`.
Profiles: base
Verified by: AC-146..AC-149, AC-151, AC-152

**REQ-02-154**
`owner_user_id` MUST be present for `private` and `shared` saved views. It MAY be null only for `system` saved views.
Profiles: base
Verified by: AC-146..AC-149, AC-151, AC-152

**REQ-02-155**
`query_json` MUST preserve saved-view sort, filter, and grouping state using stable `field_key` values, stable grouping identifiers, and normalized scalar values. It MUST NOT store visible labels as the authoritative identifier for any saved sort, filter, or grouping element. Persisted `query_json.sort` MUST always be an array and MUST use `[]` as the canonical stored representation of no user sort override. Persisted `query_json.filters` MUST always be an array and MUST use `[]` as the canonical stored representation of no persisted filters. Persisted `query_json.group_by` MUST be omitted when grouping is inactive and MUST NOT be stored as JSON `null`. Persisted `query_json.sort` stores only the normalized user sort override list rather than the effective default-extended sort. `query_json.filters[]` MUST use the exact filter predicate wire shape defined by Core 01 §3.3.4.1, preserve the operator-specific `arg` object, and persist canonical `filters[]` ordering by `field_key asc`. Persisted `layout_json` MUST be the canonical `cartulary.layout.v2` object defined by Core 01 §3.3.5.2 and MUST NOT remain `{}` after a conformant write.
Profiles: base
Verified by: AC-146..AC-149, AC-151, AC-152, AC-360

**REQ-02-156**
A saved view created by duplicating another saved view MUST persist a full normalized canonical copy of the source `view_schema_id`, `query_json`, and `layout_json`. The new saved view MUST NOT carry a runtime dependency on the source `saved_view_id`.
Profiles: base
Verified by: AC-146..AC-149, AC-151, AC-152

**REQ-02-157**
The schema MUST enforce immutability of `saved_view_id`, `incident_id`, and `view_schema_id` after creation.
Profiles: base
Verified by: AC-146..AC-149, AC-151, AC-152

### 11.2 Workbook startup preference objects

**REQ-02-158**
The schema MUST support two distinct workbook-startup preference objects:

- `user_workbook_preferences`, keyed by `(incident_id, user_id)`,
- `incident_workbook_preferences`, keyed by `incident_id`.
Profiles: base
Verified by: AC-150, AC-153, AC-478

**REQ-02-159**
`user_workbook_preferences` MUST persist, at minimum:

- `incident_id`,
- `user_id`,
- nullable `home_sheet_ref`,
- `created_at`,
- `updated_at`.
Profiles: base
Verified by: AC-150, AC-153, AC-478

**REQ-02-160**
`incident_workbook_preferences` MUST persist, at minimum:

- `incident_id`,
- nullable `default_sheet_ref`,
- `created_at`,
- `updated_at`,
- `updated_by_user_id`.
Profiles: base
Verified by: AC-150, AC-153, AC-478

**REQ-02-161**
Both `home_sheet_ref` and `default_sheet_ref` MUST use the `sheet_ref` union defined by Core 01 §3.3.10.1 and MUST be nullable so the implementation can clear an invalid or unwanted pointer without deleting the preference object.

An automatic startup repair MUST condition its write on the persisted pointer still equaling the exact value proven invalid. An effective clear MUST advance `updated_at` exactly once and, for `incident_workbook_preferences`, set `updated_by_user_id` to the authenticated caller whose request triggered the repair. A comparison miss, an already-null pointer, or any other no-op MUST preserve timestamps and attribution.
Profiles: base
Verified by: AC-150, AC-153, AC-478

**REQ-02-162**
The schema MUST NOT overload saved-view rows with a generic `is_default` flag or any equivalent bit that conflates per-user startup selection, incident-wide fallback selection, or system-seeded queue surfaces.
Profiles: base
Verified by: AC-150, AC-153, AC-478

## 12. Typed relationships

**REQ-02-163**
The implementation MUST provide the generic typed relationship store `record_links`.
Profiles: base
Verified by: AC-205..AC-210, AC-388..AC-392, AC-394..AC-395

### 12.1 `record_link` object contract

A `record_link` is a stable, incident-scoped, directed, soft-deletable non-record mutation target between two first-class record-envelope rows in the same incident.

**REQ-02-164**
A `record_link` MUST include, at minimum:

- stable `record_link_id`,
- owning `incident_id`,
- `src_record_id`,
- `dst_record_id`,
- `link_type` from the exact closed vocabulary defined in §18,
- nullable exact canonical `field_key`, where `null` identifies an explicit
  action route with no owning collection field,
- `provenance` from the exact closed vocabulary defined in §18,
- nullable `confidence` in the range `0..100`,
- `created_by_user_id`,
- `created_at`,
- nullable `deleted_at`,
- nullable `deleted_by_user_id`.
Profiles: base
Verified by: AC-205..AC-210, AC-388..AC-392, AC-394..AC-395

Stable `record_link_id` values are the mutation-target identity for history, rollback, and deterministic link-level reconstruction.

**REQ-02-165**
Both endpoints MUST reference first-class record-envelope rows. A `record_link` MUST NOT target `entity_mentions`, `indicator_observations`, or any other non-record mutation target.
Profiles: base
Verified by: AC-205..AC-210, AC-388..AC-392, AC-394..AC-395

**REQ-02-166**
`src_record_id` and `dst_record_id` MUST belong to the same `incident_id` as the `record_link` row. A `record_link` MUST NOT connect a record to itself.
Profiles: base
Verified by: AC-205..AC-210, AC-388..AC-392, AC-394..AC-395

**REQ-02-167**
A `record_link` is not a record-envelope row. It MUST NOT participate in the generic record-scoped delete or restore routes defined for first-class records, and it MUST NOT introduce a standalone `row_version` optimistic-concurrency contract in the current profile.
Profiles: base
Verified by: AC-205..AC-210, AC-388..AC-392, AC-394..AC-395

**REQ-02-168**
There MUST be at most one non-deleted `record_link` for the same
`(incident_id, src_record_id, dst_record_id, link_type, field_key)` tuple, using
null-safe `field_key` equality: two null values compare equal for identity and
two different non-null values remain distinct. A field-routed link MUST carry
the exact validated canonical field key. A link created by an explicit action
route with no owning collection field MUST carry `field_key=null`. For active
Timeline-to-Timeline `supersedes` links, there MUST also be at most one
non-deleted `record_link` whose `link_type='supersedes'` and whose
`dst_record_id` is the same superseded `timeline_event`. That
superseded-destination rule is independent of field-aware tuple identity. The
same replacement `timeline_event` MAY remain the `src_record_id` for multiple
non-deleted `supersedes` links to different superseded Timeline rows.
Profiles: base
Verified by: AC-205..AC-210, AC-329, AC-388..AC-392, AC-394..AC-395

**REQ-02-169**
For projection, count, ordinary export, snapshot-source derivation, and incident portability purposes, a link is active only when the `record_link` row is not soft-deleted and both endpoint records are not soft-deleted. Soft-deleted links and links whose endpoint records are soft-deleted MUST remain reconstructible through history and rollback.

Ordinary Link create/upsert, non-null field-reference synchronization and
supersedes insertion MUST hold transaction-scoped `FOR NO KEY UPDATE` locks on
both current endpoint envelopes through caller transaction completion. Links
MUST obtain these through Records in canonical UUID order before relationship
writes, serializing overlapping writers without a later shared-lock upgrade for
projection refresh, and validate same-incident, non-deleted state after any wait;
supersedes retains its source-owner/type rules. Rejection MUST precede
relation, projection, history, publication or receipt effects. Existing invalid-
link error causes and source-owned public admission mappings remain unchanged.
This does not require add-endpoint locks for removal-only work or reinterpret
retained endpoint-hidden relationships as active. A later projection refresh lock
is not endpoint admission.

Ordinary Record-reference and Party-reference collection additions MUST hold
transaction-scoped `FOR NO KEY UPDATE` locks on every added target envelope
through caller completion. Admission MUST obtain these through Records in
canonical UUID order without changing the caller's input arrays, serializing
writers before application and projection rather than upgrading shared locks,
then validate current same-incident, non-deleted state and any required target
type after waiting. Missing, deleted,
foreign or wrong-type targets retain the field-scoped collection validation error
and MUST leave no partial relation, projection, history, publication or receipt
state. Validation and application both enforce this condition in their borrowed
transaction; neither owns commit or rollback. Empty additions and removal-only
requests acquire no add-target lock. This rule does not turn retained endpoint-
hidden relations into active ones or relax restore/inverse admission.
Profiles: base
Verified by: AC-196, AC-205..AC-210, AC-332, AC-388..AC-392, AC-394..AC-395, AC-553

**REQ-02-170**
Merge-time repoint semantics from §9 apply to `record_links`. Incoming and
outgoing active links to a losing entity MUST be repointed or deterministically
recreated on the survivor in the same `change_set`. Duplicate active full tuples
created by repointing MUST be deduplicated deterministically without losing
history; otherwise-identical links with different non-null `field_key` values
MUST remain distinct. A merge also repoints, by the same rules, each link of the
losing entity that is not itself soft-deleted and whose other endpoint record is
soft-deleted. That link stays inactive under REQ-02-169, and restoring the
endpoint makes it active on the survivor.
Profiles: base
Verified by: AC-205..AC-210, AC-388..AC-392, AC-394..AC-395

**REQ-02-171**
All persisted `record_links` MUST be directed. The base profile MUST NOT require mirrored reverse rows, per-row symmetry flags, or inverse-type columns. Reverse traversal, reverse counts, and equivalent "linked from" UI affordances MUST be derived from the current directed links.
Profiles: base
Verified by: AC-205..AC-210, AC-388..AC-392, AC-394..AC-395

**REQ-02-273**
The record-reference read of Core 01 REQ-01-712 is a derivation of the current
directed links under REQ-02-171. It persists no reverse row, count, or summary.

A fresh link addition whose source or destination is a Host or Identity in
state `merged` MUST be rejected with the same error the owning mutation returns
for a soft-deleted endpoint. Merge-time repointing under REQ-02-170 is not a
fresh addition. Exact replay of a committed request is not a fresh addition.
Profiles: base
Verified by: AC-630, AC-631

**REQ-02-172**
`record_links` MUST remain distinct from `entity_mentions` and `indicator_observations`. Mention-origin references MUST use `entity_mentions`. Source-bound indicator occurrences MUST use `indicator_observation` rows. A canonical indicator association MAY also be represented by a `record_link` when the applicable `link_type` is `references_indicator`.
Profiles: base
Verified by: AC-205..AC-210, AC-388..AC-392, AC-394..AC-395

### 12.2 Relationship vocabulary and canonical direction

**REQ-02-173**
The relationship vocabulary MUST be controlled by application code or equivalent authoritative configuration. It MUST NOT be free-text user input in the UI.
Profiles: base
Verified by: AC-205..AC-210, AC-388..AC-392, AC-394..AC-395

**REQ-02-174**
The relationship vocabulary MUST support, at minimum, the exact base-profile `link_type` tokens defined in §18:

- `observed_on_host`,
- `observed_as_identity`,
- `references_indicator`,
- `attached_evidence`,
- `references_artifact`,
- `derived_from`,
- `merged_into`,
- `supported_by`,
- `references_record`,
- `supersedes`.
Profiles: base
Verified by: AC-205..AC-210, AC-388..AC-392, AC-394..AC-395

**REQ-02-175**
For persisted `record_links`, `src_record_id` and `dst_record_id` MUST use these canonical directions:

- `observed_on_host`: source record -> host,
- `observed_as_identity`: source record -> identity,
- `references_indicator`: source record -> canonical indicator,
- `attached_evidence`: anchor record -> evidence record,
- `references_artifact`: anchor record -> artifact record,
- `derived_from`: derived record -> source record,
- `merged_into`: losing record -> survivor,
- `supported_by`: assessment or decision -> supporting record,
- `references_record`: task request or other coordination record -> referenced record,
- `supersedes`: superseding decision -> superseded decision, or replacement `timeline_event` -> superseded `timeline_event`.

In the base profile, `link_type='supersedes'` is legal only for `decision -> decision` and `timeline_event -> timeline_event` endpoint pairs.
Profiles: base
Verified by: AC-196, AC-205..AC-210, AC-332, AC-388..AC-392, AC-394..AC-395

**REQ-02-176**
Client-visible reverse traversal or reverse counts MUST be derived from these canonical directions. They MUST NOT imply a second persisted link.
Profiles: base
Verified by: AC-205..AC-210, AC-388..AC-392, AC-394..AC-395

### 12.3 Link metadata semantics

The exact `provenance` tokens are defined in §18. The following semantics apply:

- `manual`: explicit analyst action created the link,
- `auto_match`: the link was created by the interactive host or identity auto-resolution flow defined by Core 03 §12.3,
- `import`: the link was created by a file or API import flow,
- `rollback`: the link was recreated or restored by rollback,
- `system`: the link was created by another system-managed action.

`provenance` is required.

**REQ-02-177**
`confidence` is a nullable `0..100` score about the correctness of a machine-produced link assertion. It MUST NOT be reused as evidence strength, assessment confidence, severity, impact, or priority.
Profiles: base
Verified by: AC-205..AC-210, AC-388..AC-392, AC-394..AC-395

**REQ-02-178**
A link created by explicit analyst action in the base profile MUST use `provenance='manual'` unless the applicable write path is the Core 03 §12.3 auto-resolution flow.
Profiles: base
Verified by: AC-205..AC-210, AC-388..AC-392, AC-394..AC-395

**REQ-02-179**
`provenance='auto_match'` is valid only for interactive host and identity auto-resolution. Such links MUST set `confidence=100`.
Profiles: base
Verified by: AC-205..AC-210, AC-388..AC-392, AC-394..AC-395

**REQ-02-248**
For any `record_link` newly created by a current-profile write path whose resulting `provenance` is `manual`, `confidence` MUST be `null`. The current profile defines no analyst-supplied or machine-supplied scoring contract for manual link creation. A non-null `confidence` on a newly created manual link is non-conformant unless a later profile explicitly defines that write path and scoring model.
Profiles: base
Verified by: AC-394, AC-395, AC-397

**REQ-02-180**
The current profile defines no link-local narrative member. A `record_link`
MUST NOT contain or accept `note`, `description`, `comment`, or an equivalent
free-text extension. Narrative requiring authorship, history, search, reporting,
or reuse MUST be represented by an owning first-class record, Decision, or
Artifact and related through a typed `record_link`. A future profile may add
link-local narrative only by defining its complete value, authorization,
conflict, revision, portability, reporting, disclosure, redaction, search, and
migration contracts together.
Profiles: base
Verified by: AC-205..AC-210, AC-388..AC-392, AC-394..AC-395

**REQ-02-181**
A timeline event MUST be able to relate to:

- hosts and identities via typed record links,
- canonical indicators via typed record links,
- unresolved host and account strings via entity mentions,
- source-bound indicator occurrences via `indicator_observation` rows,
- notes and other artifacts via typed record links,
- evidence via typed record links to evidence records,
- other Timeline events via typed `supersedes` links for direct replacement or supersession.

Any surfaced Timeline `replacement_record_id` MUST remain a read-only computed or denormalized convenience projection over the authoritative `record_links` relation. It MUST NOT be the authoritative store for Timeline supersession.
Profiles: base
Verified by: AC-196, AC-205..AC-210, AC-331..AC-332, AC-388..AC-392

**REQ-02-182**
Hosts, identities, and evidence records MUST also be able to relate to note artifacts and canonical indicators through the same generic typed relationship store.
Profiles: base
Verified by: AC-205..AC-210, AC-388..AC-392

**REQ-02-183**
When a note is created from timeline, host, identity, or evidence context, the association MUST be persisted through generic `record_links` rather than a Notes-specific foreign key on the source record.
Profiles: base
Verified by: AC-205..AC-210, AC-388..AC-392

A single note artifact MAY relate to zero, one, or many source records through `record_links`.

**REQ-02-184**
Task requests, decisions, and coordination artifacts MUST also be able to relate to timeline events, hosts, identities, canonical indicators, evidence records, notes, and each other through the same generic typed relationship store.
Profiles: base
Verified by: AC-205..AC-210, AC-388..AC-392

**REQ-02-185**
The implementation MUST NOT rely on task-specific, decision-specific, or handoff-specific foreign-key columns on timeline, host, identity, or evidence rows as the only supported linkage mechanism.
Profiles: base
Verified by: AC-205..AC-210, AC-388..AC-392

## 13. Evidence and object metadata

**REQ-02-186**
The implementation MUST store authoritative blob-slot create-contract fields and observed object metadata in structured storage, including:

- blob identifier,
- owning `incident_id`,
- route-scoped create idempotency key,
- storage backend,
- bucket and key,
- accepted `filename_hint`,
- accepted `content_type_hint`,
- declared `byte_size`,
- optional expected SHA-256,
- observed content type,
- observed size,
- observed SHA-256,
- upload state,
- `terminal_reason`,
- `failed_at`,
- `cleanup_due_at`,
- `cleaned_up_at`.
Profiles: base
Verified by: AC-015..AC-016, AC-053, AC-100, AC-102..AC-103, AC-128, AC-154..AC-155

**REQ-02-187**
The binary content MUST live in object storage. Structured storage MUST remain the authoritative pointer and metadata source. Caller-supplied `filename_hint` and `content_type_hint` are advisory accepted-contract metadata only. They MUST NOT determine storage keys, authorization, portability layout, preview allowlisting, or release posture. After upload, observed size and verified hash are authoritative object metadata, and observed media metadata drives preview policy.
Profiles: base
Verified by: AC-015..AC-016, AC-053, AC-100, AC-102..AC-103, AC-128, AC-154..AC-155

**REQ-02-188**
The evidence model MUST support both:

- requested or pending evidence with no blob yet attached,
- received or available evidence with custody events and optional blob linkage.
Profiles: base
Verified by: AC-015..AC-016, AC-053, AC-100, AC-102..AC-103, AC-128, AC-154..AC-155

Cartulary defines two linked but separate evidence-related lifecycle machines:

- a blob-upload machine authoritative on `object_blobs.upload_state`,
- an evidence-custody and availability machine authoritative on `evidence_records.lifecycle_state` plus append-only custody events.

The blob-upload machine uses the exact closed vocabulary defined in §18.

The evidence-custody and availability machine uses the exact closed vocabulary defined in §18.

**REQ-02-189**
These machines MUST remain separate. `object_blobs.upload_state` MUST NOT be treated as the user-facing evidence lifecycle, and an evidence record MUST be able to exist with no blob at all.
Profiles: base
Verified by: AC-015..AC-016, AC-053, AC-100, AC-102..AC-103, AC-107..AC-111, AC-128, AC-154..AC-155, AC-313

### 13.1 Evidence-custody lifecycle machine

The authoritative machine condition is determined by persisted `evidence_records.lifecycle_state` together with the optional `object_blob_id` link and the linked blob's current `upload_state`. Append-only custody events are authoritative history, but they do not by themselves override the persisted current-state field.

The machine states mean:

- `requested`: the evidence is sought or expected but not yet received,
- `pending_receipt`: collection or transfer is in progress but receipt is not yet confirmed,
- `received`: receipt is confirmed, but the evidence is not yet available for normal blob-backed access,
- `available`: the evidence is available for normal access through a linked blob,
- `quarantined`: the evidence is withheld from normal access because the linked blob is quarantined or because the evidence record is being held in a non-accessible quarantine state,
- `released`: the evidence is available and marked released for downstream reporting or release workflows.

Allowed lifecycle triggers are evidence-record creation, later record patches that change `evidence.lifecycle_state`, and system-applied bridge updates that move a linked evidence row to `quarantined` when a linked blob enters `upload_state='quarantined'`.

`released` is a base-profile evidence state. It is not confined to the Snapshot and Reporting Extension Profile.

The legal persisted lifecycle transitions are:

- `requested` -> `pending_receipt`, `received`, or `available`,
- `pending_receipt` -> `requested`, `received`, or `available`,
- `received` -> `pending_receipt`, `available`, or `quarantined`,
- `available` -> `received`, `quarantined`, or `released`,
- `quarantined` -> `received` or `available`,
- `released` -> `available` or `quarantined`.

A write that leaves `lifecycle_state` unchanged is not a transition. It is legal under this machine only if the resulting evidence record still satisfies all guards and bridge rules in this section. Core 01 REQ-01-058 decides, as for any record patch, whether the write changes anything, and refuses one that does not.

Direct transition into `released` is legal only from `available`. Direct transition from `quarantined` to `released`, or from `released` to `requested`, `pending_receipt`, or `received`, is illegal.

Evidence creation establishes an initial state and MUST NOT invent a prior
state solely to apply the later-transition graph. The exact legal initial-state
matrix is:

| Initial Evidence lifecycle | No blob | Blob finalized `available` in the same create |
| --- | --- | --- |
| `requested` | allowed | allowed |
| `pending_receipt` | allowed | allowed |
| `received` | allowed | allowed |
| `available` | rejected | allowed |
| `quarantined` | allowed | rejected |
| `released` | rejected | rejected |

An omitted initial lifecycle is `requested`, including for blob-backed create.
Finalizing and associating a blob MUST NOT auto-promote the Evidence lifecycle.
A linked available blob on Evidence in `requested`, `pending_receipt`, or
`received` remains non-previewable until a later legal lifecycle change.
Initial or later entry to `released` without the documented
`available -> released` transition is forbidden.

### 13.2 Blob-upload lifecycle machine

The authoritative machine condition is determined by persisted `object_blobs.upload_state` together with `terminal_reason`, `failed_at`, `target_expires_at`, `pending_expires_at`, `cleanup_due_at`, and `cleaned_up_at`.

The machine states mean:

- `pending`: the slot exists and may still be uploaded and explicitly finalized,
- `available`: the accepted create contract is satisfied and the blob is available for ordinary evidence linkage and access,
- `failed`: finalization or timeout has reached a terminal failure state,
- `quarantined`: a previously available blob is withheld from ordinary access until quarantine is explicitly cleared.

Allowed lifecycle triggers are slot creation, explicit finalization while the slot is `pending`, background timeout handling while the slot is `pending`, and explicit quarantine entry or clear actions.

Slot creation produces `upload_state='pending'`.

The legal persisted lifecycle transitions are:

- slot creation -> `pending`,
- `pending` -> `available`,
- `pending` -> `failed`,
- `available` -> `quarantined`,
- `quarantined` -> `available`.

`failed` is terminal.

The closed quarantine-entry trigger set is exactly `content_inspection_quarantine` and `admin_quarantine`.

The closed quarantine-clear trigger set is exactly `content_inspection_clear` and `admin_clear`.

A write that leaves `upload_state` unchanged is a legal idempotent in-state write only if the resulting blob slot still satisfies the guards in this section.

Retained portable blob state MUST preserve a coherent lifecycle tuple. Creation
and update clocks are ordered. Because the single-upload lease cannot be renewed,
target expiry is creation plus 60 minutes and pending expiry is creation plus 24 hours.
A pending slot has no finalized observation, finalization clock, terminal reason,
failure clock or cleanup clocks. A failed slot has no finalized observation or
finalization clock; it has exactly one closed terminal reason and a failure clock
at or after creation, cleanup due exactly 45 minutes later, and an optional cleanup
completion at or after that due time. A pending-timeout failure cannot predate
pending expiry. Available and quarantined slots have a finalization clock between
creation (inclusive) and pending expiry (exclusive), observed size/digest matching
the accepted create contract, and no failure or cleanup tuple. Observed content
type is nullable advisory metadata. Every finalization, failure or completed
cleanup clock is at or before the row's update clock. These retained-state guards
do not authorize a lifecycle transition, refresh a lease, or restore credentials.

A direct `pending -> quarantined` transition is illegal. Any transition out of `failed` is illegal. A direct `available -> failed` transition is illegal except for the terminal failure causes already defined for pending-slot finalization and timeout. A transition from `quarantined` to `available` is legal only when the stored object bytes remain present and the slot otherwise still satisfies the accepted create contract.

Any attempted blob or evidence lifecycle transition outside the legal transition sets above MUST be rejected as an illegal transition. A rejected lifecycle transition MUST return the stable lifecycle-validation error defined by Core 01 §3.3.6 and MUST leave authoritative persisted state unchanged. A successful evidence lifecycle transition MUST commit through the ordinary record-mutation path or a documented bridge update, increment `row_version` on every changed evidence record, append a `change_set` and mutation entries, update derived projections, and surface the ordinary `record_changed` signal plus the corresponding evidence-access availability outcome. A successful blob lifecycle transition MUST surface through the ordinary finalization path or through the documented timeout or quarantine work, and it MUST NOT partially mutate blob state or evidence linkage.

**REQ-02-189a — Blob-upload fail-closed behaviour**
The Blob machine condition is `upload_state` alone. The dependent fields MUST satisfy the coherent lifecycle tuple above in live state as well as in retained portable state. Those fields are `terminal_reason`, `failed_at`, `target_expires_at`, `pending_expires_at`, `cleanup_due_at`, `cleaned_up_at`, the finalization clock, and the observed size, digest, and content type. The rules are:

- The implementation MUST verify that tuple whenever it loads a Blob to change its state, to link it, or to decide an Evidence bridge against it. That covers finalization, timeout, quarantine, quarantine clear, Evidence create with an initial Blob, attachment, patch, restore and rollback, and cleanup claim and completion.
- A loaded Blob that violates the tuple, or whose `upload_state` is outside the closed vocabulary, is a storage invariant failure. The operation MUST fail with `internal_error`, MUST commit nothing, and leaves repair to operator recovery.
- A background sweep (timeout, cleanup claim, cleanup completion) that loads such a Blob MUST leave it unchanged, continue with the other Blobs, and report the sweep as failed with the invariant-violation error class (OpenTelemetry NLSpec `cartulary.evidence.cleanup.operations`). It MUST NOT skip the Blob silently, and MUST NOT let one Blob stop the sweep.
- Because the condition derives from one field, the machine defines no legal-value contradiction.
- Storage MUST enforce the failed slot's cleanup due time: a `failed` Blob whose `cleanup_due_at` is absent or not exactly 45 minutes after `failed_at` is unrepresentable, so every failed Blob remains claimable by cleanup and restore cannot admit one that is not.
- A rejected Blob transition uses `409 illegal_transition` with `reason_code = transition_not_allowed` and empty `violated_guards[]`.

Profiles: base
Verified by: AC-015..AC-016, AC-053, AC-100, AC-102..AC-103, AC-107..AC-111, AC-128, AC-154..AC-155, AC-313, AC-606, AC-609

**REQ-02-190**
The evidence-custody guards and blob bridge rules are:

- an evidence record in `requested` or `pending_receipt` MAY have no `object_blob_id`,
- an evidence record in `available` or `released` MUST reference a linked blob in `upload_state='available'`,
- an evidence record in `quarantined` MUST either have no linked blob or reference a linked blob in `upload_state='quarantined'`,
- if a linked blob enters `upload_state='quarantined'` while the evidence row is `available` or `released`, the evidence row MUST transition to `quarantined`,
- if a linked blob is `quarantined` while the evidence row is `requested`, `pending_receipt`, or `received`, the evidence row MAY remain in that current state, but it MUST remain non-previewable and MUST NOT surface as `available` or `released`,
- recovery from `quarantined` is legal only to `received` or `available`; after quarantine clears, re-entering `released` requires a later explicit transition from `available`,
- any attempted evidence-state write that violates these guards or the legal transition set above MUST be rejected as an illegal transition.

One `object_blob_id` MUST be associated with at most one Evidence row. This is
an authoritative persistence invariant, not an application-only precheck.
Every create, existing-record attach, or rollback that associates a blob MUST
lock the blob's authoritative row under REQ-02-190a and recheck, in the caller
transaction, that the blob is same-incident, finalized (`available` or
`quarantined`), not associated with another Evidence row, and not claimed for
cleanup. A database uniqueness constraint remains the final concurrent-write
guard. Competing association or
uniqueness failure MUST leave the losing transaction with no partial Evidence
row, custody, history, projection, collaboration, or idempotency effect.
Portable current state MUST preserve a same-incident finalized Blob association:
every linked Blob is `available` or `quarantined`, never pending, failed, missing
or foreign. The at-most-one association rule includes deleted Evidence. For live
Evidence, lifecycle bridge guards use the linked Blob's actual current state,
not the retained Evidence `upload_state` scalar. That scalar remains preserved
source state and need not change when an earlier Evidence lifecycle remains
unchanged during Blob quarantine. Deleted Evidence MAY retain its prior
lifecycle after its Blob is quarantined; portable admission MUST preserve that
retained state without making it live or granting access.
Restoring deleted Evidence MUST validate its prospective live state against
the associated Blob's actual current state, preserving the retained Evidence
lifecycle, upload-state scalar and hash. A present association MUST resolve to
a same-incident finalized (`available` or `quarantined`) Blob, and the live
bridge above MUST hold. A violated guard returns `record_restore_blocked` with
`reason_code=evidence_blob_state_conflict`, without partial envelope, source,
history, projection, Collaboration or receipt changes. This validation follows
the Party-reference admission in REQ-02-198. After protecting the Evidence
envelope, restore MUST lock its Blob non-waitingly through commit under
REQ-02-190a. Contention returns retryable `record_locked` for the Evidence
target without exposing the Blob identity or database text. Repairing the dependency permits retry of the same failed request.
Profiles: base
Verified by: AC-015..AC-016, AC-053, AC-100, AC-102..AC-103, AC-107..AC-111, AC-128, AC-154..AC-155, AC-313, AC-522..AC-523, AC-609

**REQ-02-190a — Evidence and Blob lock order**
Every write that locks an Evidence record and its Blob MUST lock in one order:
the Evidence record envelope or envelopes in ascending `record_id`, then the
incident (shared), then the Blob.

- The order covers Evidence create with an initial Blob (which has no prior
  envelope), attachment, patch, restore, rollback and quarantine.
- Quarantine locks the Evidence row linked to the Blob, whatever its
  lifecycle, before it locks the Blob. It then rechecks the association under
  the Blob lock. Associations change only under the Blob lock, so a changed
  link means a competing association committed first; quarantine repeats the
  lookup a bounded number of times. If the association still changes on the
  last attempt, quarantine fails closed: it commits nothing and leaves the
  Blob and every linked Evidence row unchanged.
- A write that decides a REQ-02-190 bridge against a linked Blob holds a lock
  on that Blob (shared suffices) through commit.
- Destructive operations take these locks non-waitingly under REQ-01-104 and
  return retryable `record_locked` on contention. Ordinary writes wait.
- Paths that touch only an unassociated Blob (upload, verification, timeout
  and cleanup) lock only the Blob.
Profiles: base
Verified by: AC-015..AC-016, AC-053, AC-100, AC-102..AC-103, AC-107..AC-111, AC-128, AC-154..AC-155, AC-313, AC-609

**REQ-02-191**
Abandoned pending uploads MUST fail closed. A blob slot left in `pending` without successful finalization MUST NOT create or imply an attached evidence record, MUST NOT increment visible evidence counts, and MUST remain eligible only for retry, timeout handling, or administrative cleanup.
Profiles: base
Verified by: AC-015..AC-016, AC-053, AC-100, AC-102..AC-103, AC-107..AC-111, AC-128, AC-154..AC-155, AC-313

**REQ-02-192**
Each pending blob slot MUST persist `target_expires_at` and `pending_expires_at`. In the base profile, `target_expires_at` MUST be 60 minutes after upload-target issuance and `pending_expires_at` MUST be 24 hours after blob-slot creation. These timers MUST remain separate, and timeout handling MUST reuse `upload_state='failed'` rather than introduce a distinct expired lifecycle state.
Profiles: base
Verified by: AC-015..AC-016, AC-053, AC-100, AC-102..AC-103, AC-107..AC-111, AC-128, AC-154..AC-155, AC-313

**REQ-02-193**
The base profile MUST treat each pending blob slot as a single-upload lease bound to one accepted create contract. If the upload target expires before successful upload, retry requires a fresh blob-slot creation call rather than same-slot refresh or lease renewal. The base profile MUST NOT require resumable upload semantics.
Profiles: base
Verified by: AC-015..AC-016, AC-053, AC-100, AC-102..AC-103, AC-107..AC-111, AC-128, AC-154..AC-155, AC-313

**REQ-02-194**
Background verification (Core 01 REQ-01-452a) MUST compare stored bytes against the accepted create contract. A size mismatch fails the Job and the blob immediately with `terminal_reason=declared_size_mismatch`; an expected SHA-256 mismatch does the same with `terminal_reason=expected_sha256_mismatch`. Record creation and attach consume only the retained successful observation bound to the completed lease. Missing verification returns `blob_pending` without changing the blob or record. Object-store unavailability, cancellation, and timeout establish no integrity verdict and leave an otherwise eligible slot pending for an explicit new verification Job. No finalization-attempt counter or retry-exhaustion transition is retained. The existing pending expiry and cleanup deadlines remain. Content-type hints and filenames remain advisory.
Profiles: base
Verified by: AC-015..AC-016, AC-053, AC-100, AC-102..AC-103, AC-107..AC-111, AC-128, AC-154..AC-155, AC-313

**REQ-02-195**
A pending blob slot that is not successfully finalized by `pending_expires_at` MUST transition from `pending` to `failed`, persist `terminal_reason='pending_timeout'`, and record `failed_at`. For a failed blob slot that remains unattached to evidence, `cleanup_due_at` MUST equal `failed_at + 45 minutes`, orphaned blob bytes MUST be deleted no later than 1 hour after terminal failure, and failed unattached slot metadata MUST remain queryable for at least 7 days after cleanup completion before automatic hard deletion is allowed. `cleaned_up_at` MUST record completion of object-byte cleanup when that cleanup occurs.

Cleanup ownership MUST be coordinated by the Evidence-private durable
`evidence_blob_cleanup_claims` relation. Each sweep MUST first fail expired
pending slots and then claim no more than 100 eligible failed/unattached blobs
using row locks with `SKIP LOCKED`, so that concurrent sweeps neither claim the
same blob nor wait for one another. A claim MUST carry an opaque claim token, a
5-minute lease, attempt count, and retry or completion timestamps. Object-byte
deletion MUST occur outside the claim transaction under a 1-minute timeout.
Object-not-found MUST be idempotent success. Other failures MUST retry after 1,
5, and 15 minutes for attempts one, two, and three respectively; every later
failure MUST continue at 15-minute intervals without terminal exhaustion.

Completion MUST atomically recheck the claim token, current failed state, and
absence of an Evidence association before setting `cleaned_up_at`. From claim
acquisition until claim removal, database enforcement MUST reject association,
finalization, quarantine, replacement, import, restore, or other authoritative
blob-state mutation. Expired leases MUST be reclaimable after process restart,
concurrent instances MUST never own the same unexpired claim, and hard deletion
of the blob metadata and its claim MUST occur only after cleanup metadata has
remained queryable for at least 7 days.

The private dispatcher identity MUST be
`evidence.failed_unattached_blob_cleanup.v1`. Application composition MUST
start it only after serving readiness opens, it MUST begin its first sweep only
after that activation, and it MUST run subsequent sweeps every 15 minutes. It
MUST stop with application shutdown and MUST NOT publish a common Jobs kind,
route, result, or progress resource. Object deletion MUST use the typed
object-store purpose `evidence_cleanup`; provider-specific error strings MUST
not determine not-found or retry behavior.
Profiles: base
Verified by: AC-015..AC-016, AC-053, AC-100, AC-102..AC-103, AC-107..AC-111, AC-128, AC-154..AC-155, AC-313

**REQ-02-196**
If structured state violates the legal guards and bridge outcomes in this section, the implementation MUST fail closed: preview and download MUST be blocked and the record MUST surface as inconsistent until repaired by an explicit corrective action or re-finalization path. This includes, at minimum, any evidence row persisted as `available` or `released` while its linked blob is `pending`, `failed`, missing, or `quarantined`, and any evidence row persisted as `quarantined` while its linked blob is neither `quarantined` nor absent.
Profiles: base
Verified by: AC-015..AC-016, AC-053, AC-100, AC-102..AC-103, AC-107..AC-111, AC-128, AC-154..AC-155, AC-313

**REQ-02-196a — Evidence-custody fail-closed behaviour**
The Evidence-custody machine condition is `lifecycle_state` together with link presence and the linked Blob's actual current `upload_state` under REQ-02-190. The retained Evidence `upload_state` scalar and custody events never decide it. The behaviour follows the persisted state:

- A persisted `lifecycle_state` outside the closed vocabulary is a storage invariant failure. The request MUST fail with `internal_error`, MUST commit nothing, and MUST NOT report `illegal_transition`.
- Legal values that violate the REQ-02-190 bridge make the record inconsistent under REQ-02-196:
  - preview and download fail with `409 evidence_access_unavailable` and `reason_code = evidence_inconsistent`;
  - attachment fails with `409 evidence_attach_rejected` and `reason_code = evidence_inconsistent`;
  - any other mutation fails with `409 illegal_transition`, `reason_code = inconsistent_machine_state`, and the violated bridge guard.
- The exception is a mutation whose resulting state satisfies the bridge, or re-finalization. That is the corrective action.
- Rollback MUST evaluate the bridge against the linked Blob's live state, and MUST NOT commit a restored lifecycle state that violates it. A rollback that re-links a Blob MUST also satisfy the REQ-02-190 association rule. Either violation fails with `409` and `target_not_reversible`.
- Every mutation decides the bridge against the linked Blob held under the REQ-02-190a lock through commit.

Profiles: base
Verified by: AC-015..AC-016, AC-053, AC-100, AC-102..AC-103, AC-128, AC-154..AC-155, AC-313, AC-606, AC-609

**REQ-02-197**
An evidence record or its deterministic joined projection from authoritative object metadata MUST be able to expose, at minimum:

- `requested_at`,
- `received_at`,
- `storage_ref`,
- `blob_hash`,
- optional `collector_party_id`,
- `collector_party_text`,
- optional `source_party_id`,
- `source_party_text`.
Every Evidence source string, including nullable attachment metadata and
retained historical snapshot strings, MUST be valid Unicode without NUL.
Admission MUST reject unrepresentable strings before mutation and MUST NOT
repair them by replacement, deletion, trimming or normalization outside their
field's explicit text contract.
Profiles: base
Verified by: AC-015..AC-016, AC-053, AC-100, AC-102..AC-103, AC-128, AC-154..AC-155, AC-278, AC-280

**REQ-02-198**
`requested_at` and `received_at` MUST remain first-class structured state. `storage_ref` MAY be a human-usable repository locator derived from the authoritative object-blob pointer, but it MUST be filterable and exportable without parsing `custom_attrs`. When present, `collector_party_id` and `source_party_id` MUST remain first-class structured state and MUST reference same-incident active `party` records.
For retained portable current state, each present Party ID MUST resolve to both
a same-incident `party` envelope and its Party source row. Live Evidence requires
the Party envelope to be non-deleted. Deleted Evidence MAY retain a reference to
a deleted Party, because it contributes no active incoming reference; deletion
does not permit a missing, wrong-type or foreign-incident target. This distinction
does not require historical snapshots to reference currently active Parties.
Restoring Evidence to live state MUST revalidate both retained Party references
against current same-incident, non-deleted Party envelopes and source rows.
A failed reference guard MUST leave the Evidence tombstone, version, source,
history, projections, Collaboration and receipt state unchanged, returning
`record_restore_blocked` with `reason_code=inactive_evidence_party_reference`.
After the Evidence envelope is protected, validation MUST hold shared locks on
the distinct referenced Party envelopes in ascending UUID order through commit,
serializing admission against Party deletion. These locks MUST be non-waiting;
contention returns retryable `record_locked` for the Evidence target, without
disclosing the referenced Party or database error text. Restoring the Party
first permits a later retry of the same failed Evidence restore request.
Ordinary Evidence create (including import-create), patch and resolved-conflict
writes MUST serialize new collector/source references against Party deletion.
Create MUST hold ordinary shared locks on the distinct same-incident Party
envelopes in ascending UUID order before insertion. Patch MUST acquire its
Evidence target and newly supplied Party targets in one ascending UUID order
before protected version evaluation; ordinary exclusive row locks are permitted
for that set. After waiting for any lock, validate current same-incident active
Party envelopes and source rows before writing. Failed validation retains the
existing field-scoped `invalid_mutation_payload/invalid_value` response and
commits no source, history, projection, Collaboration or receipt change. These
are ordinary transaction locks, not the fail-fast destructive-operation family;
null clears introduce no Party dependency and exact committed replay precedes
fresh locks and reference validation.
Profiles: base
Verified by: AC-015..AC-016, AC-053, AC-100, AC-102..AC-103, AC-128, AC-154..AC-155, AC-278, AC-280

**REQ-02-199**
When an evidence record represents requested or pending evidence rather than already received material, the model MUST be able to store `owner_user_id` so accountable follow-up does not require a separate timeline field. A linked `task_request` MAY also exist. Supplemental `collector_party_id` or `source_party_id` links MUST NOT replace this accountable assignee field.
The accountable owner is nullable and defaults to unassigned. An explicit
assignment uses the current incident-member reference contract; clearing is
allowed. Assignment does not create a membership, permission or authorization
binding. It remains authoritative source state across receipt, availability,
quarantine and release until explicitly changed or cleared. It MUST survive
History, rollback, delete/restore and portability. Portability preserves the
historical assigned actor in attribution and binds its runtime user reference to
the importing local actor, as with other imported user references; it MUST NOT
create a user or incident membership for the historical actor.
Profiles: base
Verified by: AC-015..AC-016, AC-053, AC-100, AC-102..AC-103, AC-128, AC-154..AC-155, AC-278

**REQ-02-200**
An implementation MAY persist a non-authoritative `sensitivity_class` on evidence records and MAY project that label onto exportable evidence-derived blocks. In the base profile, `sensitivity_class` is metadata for preview labeling, default export-redaction behavior, and audit or reporting only. It MUST NOT change incident authorization or hide live workspace content.
Profiles: base, snapshot_reporting
Verified by: AC-015..AC-016, AC-053, AC-100, AC-102..AC-103, AC-128, AC-154..AC-155

**REQ-02-201**
When custody narrative or handoff commentary is preserved as authoritative workflow state, it MUST be modeled as append-only custody events or equivalent child rows. A convenience `custody_note` or similar summary field MAY exist, but it MUST NOT be the sole authoritative custody history.

The current custody-event vocabulary is `requested`, `received`,
`made_available`, `transferred`, `quarantined`, and `released`. An event records
retained history; its label MUST NOT independently set or reconstruct current
Evidence lifecycle. Each event identifies its incident and Evidence record,
has a non-null occurrence time, and may have a historical actor, location text
and note. Location and note preserve their exact admitted strings, including
empty strings; null is distinct from empty. Metadata is an opaque JSON object,
not an authorization or actor-reference registry. Nested metadata names and
strings MUST NOT create actors, users, memberships or permissions.

Custody chronology is increasing occurrence time with custody-event UUID as a
deterministic tie-break. Event identity remains the transport order under Core01
REQ-01-686; occurrence time need not increase in that transport order. Retained
historical events may predate source-record creation and remain attached to a
soft-deleted Evidence record. Their references MUST still resolve to same-incident
Evidence and its Evidence envelope. Neither retained history nor import revives
the record or overrides current lifecycle. Portability preserves the complete
source and historical actor attribution under Core01 REQ-01-696.
Profiles: base
Verified by: AC-015..AC-016, AC-053, AC-100, AC-102..AC-103, AC-128, AC-154..AC-155

## 14. Schema invariants

### 14.1 Persistence realization status and deployment-local invariants

**REQ-02-202**
The current profile does **not** standardize one exact physical persistence schema, table set, column set, index set, migration topology, or storage-engine-specific realization. The schema MUST instead realize the exact persistence invariants defined in this section and in the owner requirements it references, including mention and indicator provenance, record links, assessments, reference-pack lifecycle state, incident operational fields, deployment-local user, account-preference, credential, bootstrap-completion, enterprise-auth provider-definition, auth-binding, administrative-audit, and membership state, saved views and workbook preferences, and host, identity, party, task-request, evidence, and coordination-artifact state. Appendix C is illustrative only and does not define current-profile conformance.
Profiles: base, import, snapshot_reporting, reference_pack
Verified by: AC-017..AC-018, AC-072..AC-075, AC-118, AC-128, AC-154..AC-155, AC-188..AC-190, AC-200..AC-204, AC-277..AC-278, AC-280, AC-343, AC-346, AC-440

**REQ-02-243**
Incident persistence MUST realize the exact `incident_key` canonicalization and deployment-wide uniqueness contract in REQ-02-016 and the first-class incident persistence minima in REQ-02-203. A conformant realization MAY use a stored helper column, a generated column, or a functional unique index, but those are realization choices rather than additional normative schema shape.
Profiles: base
Verified by: AC-170, AC-174

**REQ-02-244**
Deployment-local local-account persistence MUST use the authoritative user `email` as the only base-profile local login namespace. Deployment-wide uniqueness for local users MUST be enforced on the same deterministic comparison substrate used by `POST /api/v1/users`, `PATCH /api/v1/users/{user_id}`, `POST /api/v1/auth/login`, and incident-membership-by-email resolution. The current profile defines no second persisted local-login identifier distinct from the authoritative user `email`, and any display-preserving source text retained for administrative use is non-authoritative for login lookup and uniqueness.
Profiles: base
Verified by: AC-175..AC-176, AC-178

**REQ-02-245**
Deployment-local credential lifecycle state for a login-capable local user MUST persist enough authoritative structured state to realize the public credential-management and session-revocation contracts in Core 01 §3.3.2.2 and Core 04 §1.1.1, including password-hash state, `password.changed_at`, `mfa_required`, active TOTP enrollment state, at most one pending TOTP enrollment, one non-reversible bootstrap-token lookup substrate with expiry and consumption state, `is_active`, `is_deployment_admin`, timestamps, `last_login_at`, and monotonically increasing `user_version` or an equivalent deterministic concurrency token. Cleartext passwords, cleartext TOTP seeds, raw bootstrap tokens, `secret_base32`, and `otpauth_uri` MUST NOT be authoritative stored state.
Profiles: base
Verified by: AC-175, AC-177, AC-335..AC-342

**REQ-02-255**
Deployment-local current-account profile and account-preference state MUST persist enough authoritative structured state to realize the public current-account contract in Core 01 §3.3.2.3. The account profile resource MAY be realized from the authoritative local user row, but it MUST preserve stable `user_id`, authoritative `email`, `display_name`, `user_version`, `created_at`, and `updated_at` values. `email` remains the deployment-local login identifier and MUST NOT become self-service writable through the current-account profile route.

The account-preference resource MUST have exactly one logical resource per login-capable user. It MUST persist, at minimum, `user_id`, nullable `density_mode`, `preferences_version`, `created_at`, and `updated_at`. `density_mode` MUST be either null or exactly one of `compact`, `default`, and `comfortable`. New users, and existing users before conformant serving, MUST be initialized with `density_mode=null`, `preferences_version=1`, and stable timestamps. The account-preference resource MUST NOT persist locale, time zone, notification settings, theme selection, global default incident, global `home_sheet_ref`, custom density values, or custom row heights in the current profile.

Account profile and account-preference state are deployment-local normalized user state. They MUST NOT be record-envelope rows, MUST NOT be workbook-row mutation targets, MUST NOT be saved-view state, MUST NOT be incident-scoped workbook preference state, and MUST NOT be serialized as incident-portability content. The per-incident `user_workbook_preferences.home_sheet_ref` remains a distinct incident-scoped workbook preference keyed by `(incident_id, user_id)`.
Profiles: base
Verified by: AC-429, AC-431, AC-432

**REQ-02-246**
The deployment-local bootstrap-completion marker MUST persist exactly one consumed first-deployment-admin bootstrap record per deployment with `bootstrap_schema_id`, `bootstrap_artifact_id`, `artifact_sha256` computed from the exact raw manifest bytes consumed, `created_user_id`, and `consumed_at`. This marker remains deployment-local administrative state, is not a record-envelope row, is not workbook mutation state, and is not incident-portability content.
Profiles: base
Verified by: AC-343..AC-344, AC-346

**REQ-02-247**
Reference-pack persistence MUST be sufficient to realize the public lifecycle, health, disablement, activation, and attestation contracts owned by Core 01 §17.4, Core 04 §4.1, and the Reference Pack NLSpec §24. At minimum, authoritative state MUST retain attributable candidates and execution attempts; immutable logical identities and byte digests; successful envelopes and their history; exact trust roots and rollback scopes; current health independently from administrative disablement; active selection and removal history; immutable sets with their first-success provenance; attestations, validation summaries, reproducibility pins, and frozen operation inputs. Successful envelope renewal changes the current-envelope pointer without rewriting logical content or historical set provenance. Public conditions derive from health and disablement; `active` is a separate boolean. A staged candidate has explicit nulls for success-only facts. No migration may manufacture successful trust, historical pack-set bindings, or rewritten incident identities from legacy rows.
Profiles: reference_pack
Verified by: AC-093..AC-095

**REQ-02-256**
Enterprise-auth provider-definition persistence MUST persist, at minimum, one stable provider anchor, `provider_key`, immutable `provider_type`, mutable `display_name`, mutable enabled state, and enough normalized protocol configuration to realize Core 01 §20 and Core 04 §12.3.4 behavior. Persisted provider state MUST retain a provider omitted from the current startup manifest and represent it as disabled rather than deleting the provider row or changing its stable provider anchor. Provider definitions remain deployment-local administrative state. They MUST NOT be record-envelope rows, MUST NOT be workbook-row mutation targets, MUST NOT be serialized as incident-portability content, and MUST NOT be created, edited, or deleted by browser routes.
Profiles: enterprise_authentication
Verified by: AC-435, AC-436

**REQ-02-257**
Administrative audit state is immutable deployment-local authorization and audit state. Persistence MUST retain enough structured data to realize both administrative audit read projections in Core 01 §3.3.5.1A, including stable event identity, scope kind and scope identifier, occurrence timestamp, actor classification, source, action code, target kind and target identifier, reason code, ordered changed-field entries, and per-change visible-versus-redacted state. A conformant realization MAY denormalize fields, store append-only payload fragments, or maintain projection-specific indexes, but it MUST NOT depend on incident `change_set`, `record_revisions`, workbook-row history, or portable incident content as the authoritative source for administrative audit reads.

Administrative audit state MUST be retained for the deployment lifetime, MUST be included in operational backup state, and MUST be excluded from whole-incident portability content. Existing pre-contract records that cannot be mapped safely to one Core 01 §3.3.5.1A projection without exposing forbidden values or crossing the deployment-versus-incident authorization boundary MUST fail closed under Core 04 §3 rather than being discarded or exposed through the wrong projection.
Profiles: base
Verified by: AC-437, AC-439, AC-440

**REQ-02-234**
The enterprise-auth binding persistence model MUST persist, at minimum:

- stable `auth_binding_id`,
- stable `user_id`,
- stable `provider_id` or an equivalent resolved provider anchor,
- `provider_key`,
- `provider_type`,
- authoritative `provider_subject`,
- `created_at`,
- `created_by_user_id`,
- nullable `last_auth_at`,
- nullable `retired_at`,
- nullable `retired_by_user_id`,
- optional `retire_reason`,
- optional `replaced_by_auth_binding_id`.
Profiles: enterprise_authentication
Verified by: AC-348..AC-351, AC-435

**REQ-02-235**
The schema MUST enforce at most one active binding for each `(provider_id, provider_subject)` tuple and at most one active binding for each `(user_id, provider_id)` tuple. Rotation MUST be realizable as retire-plus-create with stable lineage from the retired binding to its replacement binding.
Profiles: enterprise_authentication
Verified by: AC-349..AC-351, AC-435

**REQ-02-236**
Auth bindings remain deployment-local administrative state. They MUST NOT be record-envelope rows, MUST NOT be workbook-row mutation targets, MUST NOT be serialized as incident-portability content, and MUST NOT require incident memberships or audit lineage to depend on provider subject rather than stable `user_id`.
Profiles: enterprise_authentication
Verified by: AC-348, AC-351..AC-352, AC-435..AC-436

**REQ-02-237**
The local safe-user binding summary defined by Core 01 §3.3.5.1 is a derived read-model projection from the authoritative local user row. It MUST use `provider_type='local'`, `provider_key='local'`, `username` equal to the authoritative user `email`, and `created_at` equal to the user `created_at`. It MUST NOT consume `auth_binding_id`, MUST NOT persist local `provider_subject` or local `last_auth_at` state, MUST NOT be realized as a persisted enterprise-auth binding row of its own, and MUST NOT be created, rotated, or retired by the enterprise binding-management routes in Core 01 §20 except through safe-user re-rendering.
Profiles: enterprise_authentication
Verified by: AC-175, AC-348, AC-351, AC-435

**REQ-02-203**
For incidents created through the public base-profile route, the schema MUST support first-class authoritative storage of `status`, `incident_version`, `closed_at`, `created_at`, `updated_at`, `created_by_user_id`, and `updated_by_user_id` on the incident resource. Core 01 §3.3.5.3 is the sole owner of create-time values, omitted-versus-`null` behavior, and initial attribution semantics for those fields.
Profiles: base
Verified by: AC-017..AC-018, AC-072..AC-075, AC-118, AC-128, AC-154..AC-155, AC-170, AC-188..AC-190, AC-200..AC-204

**REQ-02-204**
Internal-user, account-profile, account-preference, session, auth-binding, bootstrap-completion, administrative-audit, and incident-membership state MUST remain deployment-local authorization, user, credential, and audit state. Whole-incident portability import MAY map historical actor descriptors to existing local users, but import MUST NOT synthesize login-capable users, account preferences, password hashes, active or pending TOTP state, bootstrap-token lookup state, deployment-admin flags, auth bindings, bootstrap-completion markers, active sessions, deployment-local administrative audit or idempotency state, or active memberships without explicit deployment-local administrative action.

The Revisions bounded context owns incident change sets, mutation entries,
record revisions, history reconstruction, and rollback coordination. It does
not own deployment-local administrative audit. Administrative-audit policy,
retention, authorization, and publication remain in Authentication and
Administration under Core 04 even when an administrative action also causes an
incident revision.
Profiles: base, incident_portability
Verified by: AC-017..AC-018, AC-072..AC-075, AC-118, AC-128, AC-154..AC-155, AC-188..AC-190, AC-200..AC-204, AC-409, AC-432, AC-440, AC-525, AC-529, AC-564

**REQ-02-249**
Whole-incident portability content MUST exclude deployment-local authorization, user, credential, and audit state, including internal-user rows, account profile and account-preference state, local-account credential lifecycle state such as password-hash state, active or pending TOTP state, bootstrap-token lookup state, auth bindings, bootstrap-completion markers, active sessions, active memberships, deployment-admin flags, and deployment-local administrative audit or idempotency state.
Profiles: incident_portability
Verified by: AC-409, AC-432, AC-440

### 14.2 Rollback granularity substrate

**REQ-02-205**
A conformant history schema MUST include both:

- immutable `change_set` attribution records, including the actor import-context
  provenance defined by Core01 REQ-01-701, and
- mutation-entry records at target granularity.
Profiles: base
Verified by: AC-215..AC-218, AC-412, AC-474

**REQ-02-206**
`record_revisions` MAY retain row snapshots such as `before_json` and `after_json` for audit and whole-row restore. They MUST NOT be the sole rollback substrate.
Profiles: base, snapshot_reporting
Verified by: AC-215..AC-218, AC-412, AC-474

**REQ-02-207**
Whole-row restore driven by a `record_revisions` snapshot MUST restore only authoritative row-backed fields for the selected `record_id` and revision number. It MUST NOT, by itself, recreate or delete non-row mutation targets such as `record_links`, `record_tags`, `entity_mentions`, `indicator_observations`, or evidence associations. Soft-delete state is not a row-backed field; Core 01 REQ-01-098 states what a whole-row restore does with a revision retained while the record was soft-deleted.
Profiles: base, snapshot_reporting
Verified by: AC-215..AC-218, AC-412, AC-474

### 14.3 Mutation targets

**REQ-02-208**
The mutation-entry model MUST support, at minimum:

- row-field edits,
- record links,
- record tags,
- entity mentions,
- indicator observations,
- indicator lifecycle intervals,
- compromise assessments,
- evidence associations,
- merge and repoint fan-out.
Profiles: base
Verified by: AC-125, AC-200..AC-208, AC-388..AC-391, AC-474

**REQ-02-209**
Stable mutation targets MUST use deterministic serialization, for example `record_link:<record_link_id>`. Composite targets MUST serialize canonically, for example `record_tag:<record_id>:<tag_id>`.
Profiles: base
Verified by: AC-125, AC-200..AC-208, AC-388..AC-391, AC-474

### 14.4 Soft delete

**REQ-02-210**
User-visible records MUST be soft-deletable. Links MUST be soft-deletable. Revisions MUST be append-only in normal operation.
Profiles: base
Verified by: AC-181..AC-183, AC-474

Blobs MAY be hard-deleted only through an explicit administrative purge or retention workflow.

The current profile defines no whole-incident purge, no private Network Flow purge cascade, and no extension-specific bypass around the future-only incident-removal boundary in Core 00. Extension resources may define active, soft-deleted, and retained states for their own lifecycle, but removal caused by whole-incident deletion or retention expiry requires a later generic Core incident-removal profile with an explicit cascade-participant contract.

### 14.5 Snapshot and reporting extension fields

**REQ-02-211**
If the Snapshot and Reporting Extension Profile is implemented, the schema MUST support:

- stable export-model paths,
- `content_class`,
- stable incident-local `disclosure_partition_refs[]` on exportable fields or blocks,
- `support_refs[]` on `curated_narrative` blocks,
- versioned template identifiers,
- versioned redaction-profile identifiers,
- `release_scope`,
- `recipient_partition_refs[]`,
- `export_model_sha256`,
- `output_sha256`,
- nullable output/manifests fields for durable `render_failed` releases,
- redaction-manifest entries keyed by stable export-model path and rule identifier.
Profiles: snapshot_reporting
Verified by: AC-057, AC-060..AC-062, AC-113..AC-115, AC-333, AC-474

## 15. History and rollback

### 15.1 Attribution unit

**REQ-02-212**
For each committed action, the implementation MUST create one immutable `change_set`.
Profiles: base
Verified by: AC-215..AC-217, AC-412, AC-474

**REQ-02-213**
A `change_set` MUST record, at minimum:

- incident,
- actor,
- timestamp,
- immutable positive incident-local `history_order`,
- source,
- optional reason,
- optional client transaction identifier.
Profiles: base
Verified by: AC-215..AC-217, AC-412, AC-474, AC-613

Revisions MUST assign native `history_order` values transactionally in serialized
incident commit order, independently of timestamps and UUIDs. Values MUST be
unique within the incident and representable as positive signed 64-bit integers.
A Revisions-owned per-incident allocator MUST assign them when the writing
transaction commits: it takes its serialization lock at commit and holds it
through commit or rollback, and a transaction MUST NOT hold it while doing owner
work. Before commit a native change set has no `history_order`, and nothing in
the writing transaction may depend on one. Aborted allocations MUST roll back.
Imported values MUST be preserved exactly, and imported maxima MUST advance that
allocator at commit so subsequent native actions follow all imported history.
Exhaustion MUST fail the commit atomically; values MUST NOT wrap or be reused for
committed actions. No committed change set may lack a `history_order`. The allocator is derived
operational state, reconstructed by admitted import inserts, not portable source
history. Full deployment recovery MUST preserve it with the history substrate.
Rollback currentness MUST use `(history_order, mutation sequence)` within the
incident, not clock or UUID order. For row targets, sameness is the canonical
record identity across every row target kind admitted for that record type by
the immutable source-owner catalog, including the generic `record` kind.
Different admitted spellings MUST NOT allow an old reversal to bypass later
committed changes to that record. Non-row target identity remains source-owned;
Revisions MUST NOT guess it from JSON or source-table vocabulary. This does not
change the public history page ordering or cursor contract. Missing historical order MUST NOT be inferred from
timestamps or UUIDs; adoption requires empty history state.

### 15.2 Mutation-entry unit

**REQ-02-214**
Each committed action MUST also create one or more mutation entries.
Profiles: base
Verified by: AC-215..AC-217, AC-412, AC-474

**REQ-02-215**
Each mutation entry MUST record:

- target kind,
- stable target identifier,
- operation kind,
- deterministic order within the parent `change_set`,
- pre-change and post-change version identifiers,
- reversible before/after values or an equivalent reversible patch.
Profiles: base
Verified by: AC-215..AC-217, AC-412, AC-474

**REQ-02-216**
The history substrate MUST also support a stable opaque public `history_entry_ref` for any row-centric logical history item that maps to exactly one mutation target eligible for `target.kind='history_entry'` addressing. The public rollback interface MUST round-trip that reference without exposing storage-primary-key mutation-entry identifiers. Once such a selector exists, later loss of current rollback eligibility for that logical history item MUST be surfaced through the current route fields and rollback failure semantics rather than by removing or reassigning `history_entry_ref` within that deployment's retained-history lifetime.
Profiles: base
Verified by: AC-215..AC-217, AC-384, AC-412, AC-474, AC-529, AC-564

Implementation ownership: the history substrate owns selector stability and reversible mutation accounting. It MUST NOT own the source-state field vocabulary or source-table reconstruction rules for every record family; those rules remain with the source owner that defines the authoritative state being reconstructed or reversed.

### 15.3 Reconstruction requirement

**REQ-02-217**
The history model MUST preserve enough information to reconstruct:

- the full row snapshot at any revision,
- the exact field, link, mention, tag, evidence, or merge delta introduced by a `change_set`.
Profiles: base, snapshot_reporting
Verified by: AC-215, AC-217, AC-412, AC-474, AC-525, AC-529, AC-564

**REQ-02-218**
Projection tables MUST NOT be authoritative history.

Revisions owns generic immutable change-set and revision mechanics, history
query/materialization coordination, revision-window reads, stable history
selectors, and generic rollback planning/transaction coordination. Each
authoritative source owner retains its field and collection vocabulary,
current-state materialization, mutation-target legality, revalidation, inverse
application, and source persistence. Revisions MUST consume those semantics
through immutable application-composed provider catalogs and MUST NOT add a
central source-type switch, relation-name registry, or projection-derived
fallback.

Every admitted source contribution MUST provide pure semantic History projection
for its record or non-row target family. The projector consumes validated
retained before/after facts and returns the closed public units defined by
Core 01 REQ-01-052A. It MUST NOT query current source/projection state, mutate
history, or infer schema-less historical shapes. Application composition MUST
reject missing, duplicate or invalid projectors before serving History.
Source-owned public field/relation vocabulary and explicit value selection MUST
exclude private storage and access material. Revisions coordinates projection
without taking ownership of that source vocabulary.
Profiles: base
Verified by: AC-215, AC-217, AC-412, AC-474, AC-525, AC-529, AC-564

**REQ-02-265**
Every first-class row mutation and every live or historical record revision MUST
retain a complete non-null after snapshot. Row deletion retains the tombstoned
row; it MUST NOT use a missing after image. A null before snapshot denotes the
creation boundary. Typed append entry points MUST reject a missing after snapshot
before history persistence with the canonical invalid-snapshot error. This rule
does not change source-owned non-row relationship/collection absence semantics.

Native live and historical record-revision append MUST bind the declared
positive row version to the captured after snapshot. Version `1` requires a null
before snapshot; every later revision requires a captured before snapshot at
exactly the preceding version. Both captures retain the same record identity and
schema. A mismatch MUST fail with the canonical invalid-snapshot error before
inserting a revision or conflict facts. This is a row-revision rule, not a demand
for one revision per intermediate mutation entry in a coalesced action.

The native Revisions append facade MUST enforce its typed boundary. The raw
non-row entry point accepts only registered non-row targets. A row mutation MUST
use captured opaque snapshots and resolve its target kind and captured record
type through the compiled source-owner row-provider catalog before persistence.
A dispatch-class or record-type mismatch fails with the canonical invalid-target-
semantics error; unknown-target lookup errors remain available through error
unwrapping. The generic `record` target retains its explicitly admitted record
types; target-kind spelling is not a substitute for the catalog. Non-row values
continue through their source-owned pure validator.

Every newly persisted non-null row snapshot in `change_set_mutations` or
`record_revisions` MUST be a closed canonical snapshot envelope containing
exactly `snapshot_schema_id`, `record`, and `source`. `record` is the complete
authoritative current record-envelope object observed in the caller-owned
transaction. `source` is the complete source-owner row object required for
row restoration, including its current row version and deletion tuple.
Separately revisioned collections and relationships, projection labels,
counts, chips, joined summaries, preview handles, grouping/sorting/layout
state, authorization or UI state, external enrichment, and binary/object bytes
MUST NOT be folded into the row snapshot.

For an Indicator row, the complete `source` object contains exactly
`record_id`, `incident_id`, `indicator_type`, `value_kind`, `display_value`,
`normalized_value`, `dedupe_key`, `defanged_value`, `hash_algorithm`, `hash_value`,
and `stix_pattern`. Only the last four members may be null. Records remains the
sole envelope/version/deletion authority for this subtype. Indicator rollback
MUST validate this complete source through the same intrinsic source validator
used by snapshot admission and restore its full retained values; it MUST NOT
overlay a sparse object onto current source state or infer omitted members.
Optional presentation text preserves explicit null, empty and non-empty text
under its source contract. Normalized identity, hash-pair form and type/value
rules remain owner-validated; transactional restoration additionally verifies
normalization and dedupe against the operation's immutable Reference Data set.
No partial-history compatibility reader exists.

For an Assessment row, the complete `source` object contains exactly the 13
members that Core 01 REQ-01-691 lists for `data/compromise_assessments.ndjson`,
in the forms and under the relations among members that the requirement states,
apart from its rules on the import context, on stream order and on the bundle
actor catalog. `record_id` and `incident_id` equal those of the snapshot's
`record`. Only `confidence_score`, `deleted_at` and `deleted_by_user_id` may be
null. Assessment rollback MUST validate this complete source through the same
intrinsic source validator used by snapshot admission and restore
`subject_record_id`, `subject_type`, `assessment_state`, `confidence_score`,
`rationale`, `assessor_user_id` and `assessed_at` from it; it MUST NOT overlay a
sparse object onto current source state or infer omitted members. Inverse
application MUST establish against the current Records envelope in the applying
transaction that the retained subject is a record of the Assessment's incident
whose record type is the retained `subject_type`. A retained subject that is
absent, of another record type or of another incident MUST reject the inverse
with `target_not_reversible` and no partial mutation. A deleted subject remains
admissible. Restoration keeps `created_at`, applies ordinary edit-clock
advancement to `updated_at`, and changes neither `deleted_at` nor
`deleted_by_user_id`. Whole-row restore is not legal for an Assessment: its
semantic members are append-only under Core 01 REQ-01-335, and a merge's repoint
of its subject reverses only with the merge's whole change set. `GET
/api/v1/records/{record_id}/history` MUST offer neither `row_restore` nor
`revision_no` on an item of an Assessment. A rollback request with
`target.kind='row_restore'` that names a retained revision of a live Assessment
MUST fail with `rollback_precondition_failed` and
`reason_code=target_not_reversible`, and no mutation.

An ordinary live record revision MUST also derive narrow optimistic-
concurrency facts from the explicit live-change value in the same transaction.
For each changed live-change cell, the fact MUST bind the record revision and
exact `field_key` to explicit before/after presence plus the corresponding JSON
values. These facts exist only to reconstruct revision-window conflicts for
scalar or collection values that are intentionally absent from canonical row
snapshots. They MUST NOT be read as row-history or rollback truth, folded back
into a canonical snapshot, used by generic history lookup, or treated as
projection authority. Imported historical revisions do not synthesize these
facts, and the facts are not Incident Bundle members.

Every non-null timestamp scalar in the canonical snapshot's `source` object MUST
be UTC RFC 3339 in years `0001` through `9999`, with at most
microsecond precision, no trailing fractional zeroes, and either `Z` or `+00:00`.
Validation MUST reject other representations without rounding, truncation or
rewriting retained facts. Source owners retain authority over nullable fields,
independent clock meanings and lifecycle ordering; this common scalar rule does
not add a chronology relation between fields.

The current snapshot-schema registry is exact:

| Record type | `snapshot_schema_id` | Source owner |
| --- | --- | --- |
| `artifact` | `cartulary.revisions.snapshot.artifact.v2` | Artifacts |
| `assessment` | `cartulary.revisions.snapshot.assessment.v1` | Assessments |
| `decision` | `cartulary.revisions.snapshot.decision.v1` | Tasks/Decisions |
| `evidence` | `cartulary.revisions.snapshot.evidence.v2` | Evidence |
| `host` | `cartulary.revisions.snapshot.host.v1` | Entities |
| `identity` | `cartulary.revisions.snapshot.identity.v1` | Entities |
| `indicator` | `cartulary.revisions.snapshot.indicator.v1` | Indicators |
| `party` | `cartulary.revisions.snapshot.party.v2` | Parties |
| `task_request` | `cartulary.revisions.snapshot.task_request.v1` | Tasks/Decisions |
| `timeline_event` | `cartulary.revisions.snapshot.timeline_event.v1` | Timeline |

For Artifact snapshot v2, `source` MUST contain every one of the 28 parent row
members listed for `data/artifacts.ndjson` in Core01 REQ-01-692, plus exactly
three required members: `finding`, `investigative_query` and `forensic_keyword`.
Each additional member is either null or the complete closed corresponding
subtype row listed in that requirement, including its own record/incident IDs,
creation/update timestamps, creator and owner where applicable. A finding,
investigative query or forensic keyword MUST have exactly its named child;
the other children MUST be null. The five parent-only artifact types MUST have
all three child members null. Child record/incident IDs MUST equal the parent.

All parent and child facts MUST survive capture and retained-history validation
without concatenating their objects or overwriting colliding names. Independent
parent and child clocks, creators and owners MUST NOT be forced equal. Their
own source invariants, including subtype lifecycle and bound text, still apply.
History and conflict projections MUST read each field from its owner-declared
parent or child path. Rollback MUST consume the same complete v2 source while
applying ordinary version/edit-clock advancement. The current profile rejects
flattened v1 snapshots; it MUST NOT invent missing parent/child facts or retain
a reader for them. Separately revisioned
handoff-risk references remain outside the row snapshot.

For Indicator snapshots, pure retained-source validation MUST enforce exact
type/kind vocabularies, non-empty display/normalized/dedupe values, the 8192-scalar
display and normalized bounds, and the canonical paired hash representation.
Strings MUST contain no NUL. Hash algorithms are non-empty trimmed lowercase
text; hash values are non-empty lowercase hexadecimal text. IP-literal sources
MUST use `atomic`, have equal display and normalized values, and omit both hash
fields. Optional defanged and STIX presentation text, including explicit null
and empty text, remains unchanged. These intrinsic checks MUST NOT recompute
identity using an unrelated current registry or implement a competing value
algorithm. Full normalization and dedupe evaluation remains Reference Data's
registry-bound responsibility under REQ-02-074/074A.

For Timeline snapshots, the retained source row version MUST be positive and
the ten visible text fields MUST satisfy `timeline_visible_text_v1` without
rewriting their code points or collapsing empty text to null. Capture state
MUST be exactly `rough`, `enriched`, `reviewed` or `superseded`. Each review or
supersession actor/timestamp pair MUST be wholly present or wholly null. Rough
and enriched rows have neither pair; reviewed rows require only the review
pair; superseded rows require the supersession pair and MAY retain a prior
complete review pair.

Timeline pair state MUST be one of the six REQ-01-312 tokens. At most one Activity
Date field may be marked generated, and that field MUST contain the exact
server-generated format specified there. `empty` requires both Activity Date
values to be null or empty and neither generated flag. `paired_generated`
requires two non-empty values and exactly one generated flag;
`paired_user_preserved` requires two non-empty values and neither generated
flag; `paired_mismatch` requires two non-empty values. `disabled` and
`conversion_unavailable` MAY retain a generated value and its flag. Pure
historical validation MUST NOT recompute pair state from today's conversion
profile. Conversion consistency and cross-envelope attribution remain separate
owner-coordinated checks.

Timeline rollback MUST restore the retained Activity Date text, both generated
flags and pair state together. It MUST NOT clear a generated flag or recompute
conversion from the current profile. Ordinary rollback version, edit timestamp
and actor advancement still applies; it does not change those retained date facts.

Evidence snapshot v2 adds the required nullable `source.owner_user_id` to the
complete authoritative Evidence source. A populated owner is a canonical nonzero
UUID and remains a historical assignment; snapshot admission MUST NOT require
current incident membership. The retired v1 shape is not an active registry
binding and MUST NOT be repaired by inventing an unassigned owner. Rollback
restores the retained assignment or null together with the other row-backed
source values.

For Evidence snapshots, `source.lifecycle_state` and `source.upload_state` MUST
belong to their closed owner vocabularies. The retained `object_blob_id` presence
and retained upload-state mirror MUST satisfy the REQ-02-190 lifecycle bridge:
available/released require a linked available blob; quarantined permits no link
or a linked quarantined blob. Pure historical validation uses those retained
facts and MUST NOT query today's blob state or apply initial-create restrictions
to a previously committed lifecycle. This intrinsic check does not prove that
historical blob metadata, actors or external references agree; those remain
separate owner-coordinated history and portability checks.

A retained Evidence `storage_ref` using the reserved `object://` scheme MUST be
the canonical logical reference for that same source object's non-null
`object_blob_id`. Malformed, orphaned and mismatched logical references MUST be
rejected without rewriting retained source. External locators and null remain
permitted with or without a linked blob; neither changes that association.

For Party snapshots, the Records envelope is the sole authority for creation
and update timestamps, row version, actors and deletion state. The v2 `source`
object contains exactly `record_id`, `incident_id`, `display_name`, `party_kind`,
`organization_name`, `role_title`, `primary_email`, `timezone_name`, `external_ref`
and `notes`; it contains no duplicate clocks. Party projection and Reporting
timestamp fields derive from the same Records envelope. Incident portability
retains this envelope and the independent ten-field Party source without
fabricating source timestamps at import. Retained Party v1 snapshots are not
reinterpreted as v2. Incompatible Party state MUST be rejected before migration
or source mutation; rollback requires a matching application/data backup or
fresh initialization.

For Host and Identity snapshots, each of the nine text members of `source`
that Core 01 REQ-01-666 names for the record type MUST be the value that
requirement admits for the same member of a bundle row: `null` only where the
member is nullable, never empty text, and text that the string contract of its
field stores unchanged. Snapshot admission and pure retained-source validation
MUST apply this rule whatever the retained state, without trimming, composing
or clearing a retained value. Host and Identity rollback MUST apply it to
every text member of the retained source it restores; a member that fails it
MUST reject the inverse with `target_not_reversible` and no partial mutation.

For Party, Task Request, Decision and Artifact snapshots, the complete `source`
holds the members listed above for a Party and for an Artifact, and in Core 01
REQ-01-700 for a Task Request and for a Decision. A nullable member without a
value is present as JSON `null`. Rollback of such a row MUST admit the retained
snapshot through the same intrinsic source validator that snapshot admission
uses, and MUST restore every mutable member from it, `null` included. It MUST
NOT overlay a sparse object onto current source state, read an absent member as
unchanged or infer an omitted one. A retained snapshot that the validator
refuses, one with a missing or an unknown member included, MUST reject the
inverse with `target_not_reversible` and no partial mutation. No reader for a
sparse snapshot exists.

The `snapshot_schema_id` MUST match the envelope record type and the exact
source-owner validator admitted at application startup. Unknown, missing,
mismatched, malformed, projection-derived, or schema-less snapshots fail
closed. Member-presence inference is prohibited. Active and deleted records
use the same schema; nullable deletion members remain present.

The current persisted mutation `target_kind` vocabulary is exactly
`assessment`, `entity_alias`, `entity_mention`,
`entity_preserved_identifier`, `evidence`, `host`, `identity`, `indicator`,
`indicator_observation`, `indicator_state_interval`, `record`, `record_link`,
`record_tag`, and `timeline_record`. A future target kind requires an adopted
owner amendment, a source-owner contribution, an updated machine projection,
and tests before it may be persisted.

Each mutation entry MUST persist `history_record_ids` and
`history_entry_record_ids` as sorted unique arrays of non-nil canonical UUIDs.
The first array is the complete set of incident records whose history includes
the mutation. The second is the subset for which the mutation is one
individually addressable logical history entry. Both arrays are deterministic
facts produced from the admitted target-semantics version before persistence;
they are not inferred later from target IDs, snapshot keys, display values, or
source-table queries. Generic history lookup MUST use the indexed
`history_record_ids` fact. Unknown targets have no association or
addressability and fail producer/catalog admission.

Each exact target kind has one immutable application-composed source-owner
contribution with a pure history facet and a rollback dispatch class. A row
entry declares admitted record types and uses the matching record-type source
provider. A non-row entry uses its source-owned provider. Revisions owns
catalog validation, association canonicalization, opaque selector lifecycle,
sibling-mutation loading, transaction and lock order, idempotency, history
publication, projection refresh, Collaboration intent publication, result
ordering, and safe error mapping. Source owners own current-state vocabulary,
association meaning, companion selection, revalidation, inverse planning, and
inverse application. Generic Revisions code may branch only on `row` versus
`non_row`; it MUST NOT contain a target-kind/source-type switch, target-to-
relation map, source JSON-key predicate, global provider registry, dynamic SQL,
or legacy fallback. A source-owner contribution MAY declare, as data, the
members of its row `source` whose change makes a change set reverse only as a
whole, and that a change set holding a mutation of its non-row target kind
reverses only as a whole. Revisions compares a declared member by its declared
name and gives the name no meaning; that comparison is not a source JSON-key
predicate of Revisions.

Every non-row target contribution MUST also supply a non-nil pure retained
reference projector, independently of its full-value history validator and
public history association facet. Catalog admission MUST reject an absent
projector. The projector receives the immutable imported incident and both
retained object sides, selects only source-owned reference fields, and returns
typed incident/record identities without querying or mutating state.

| Target owner and kind | Incident scope | Record references in each retained object side |
| --- | --- | --- |
| Entities `entity_mention` | Supplied immutable incident; this retained value has no incident member | Required `source_record_id`; required nullable `resolved_record_id` |
| Entities `entity_alias`, `entity_preserved_identifier` | Required `incident_id` | Required `record_id` |
| Indicators `indicator_observation` | Required `incident_id` | Required `source_record_id`; required nullable `resolved_indicator_record_id` |
| Indicators `indicator_state_interval` | Required `incident_id` | Required `indicator_record_id`; every member of required `support_refs` array |
| Links `record_link` | Required `incident_id` | Required `src_record_id` and `dst_record_id` |
| Links `record_tag` | Required `incident_id` | Required `record_id` |

Each non-null reference scalar MUST be a canonical lowercase nonzero UUID.
Interval `support_refs` MUST be a non-null array of unique canonical lowercase
nonzero UUID strings, including an explicit empty array. Its references on both
retained sides MUST resolve to authoritative source records in the retained
incident, independently of public History association or addressability. Missing,
malformed, duplicate, foreign, absent or envelope-only support references fail
the reference-completeness invariant before lower-priority history checks.
Missing required members, including required nullable members, and wrongly typed
or noncanonical references fail closed without normalization. A null nullable
reference contributes no identity. Null sides contribute no references;
non-object sides still fail full history admission. Both retained sides matter,
including references absent from public history associations. Full value shape,
source-type legality, target grammar and transitions remain with their source
owner; a valid reference projection alone does not admit a mutation.

Current `entity_mention` retained before/after values MUST use one Entities-owned
closed encoding with exactly these seventeen members: `entity_mention_id`,
`source_record_id`, `entity_type`, `source_field_key`, `origin_kind`,
`origin_locator`, `raw_text`, `normalized_text`, `resolution_status`,
`row_version`, `ordinal`, `created_by_user_id`, `created_at`,
`resolved_record_id`, `resolved_by_user_id`, `resolved_at`, `resolution_method`.
All members are required. Only the four `resolved_*`/`resolution_method` members
may be null. The value contains no derived `incident_id`; scope is established
through its source record. Ordinary resolution, merge repointing and inverse
capture MUST use the same complete owner encoder, preserving creation and ordinal
facts rather than inventing them during replay.

UUID members MUST be canonical lowercase nonzero UUID strings. `row_version`
is a positive exact signed-64-bit integer and `ordinal` is an integer in
`1..2147483647`. Text is preserved without normalization, contains no NUL, and is
valid UTF-8; field key, locator, raw text, normalized text and any non-null
resolution method are nonblank. Entity type, origin kind and resolution status
use their closed owner vocabularies. Clocks use canonical UTC RFC3339Nano `Z`,
years `0001..9999` and at most microsecond precision. Resolved status requires
all four resolution members; unresolved or dismissed status requires all four
to be null. No additional clock ordering is implied by this scalar contract.

The sole retained Mention target identifier is its canonical bare Mention UUID.
A write that creates a Mention in a reversible change set MUST record a `create`
mutation for it in that change set, with a null before value and the complete
created Mention as its after value, at row version 1. Its inverse is a
`rollback` mutation with the complete current Mention as its before value and a
null after value; applying it deletes the Mention. Current `patch` and
`rollback` mutations of an existing Mention require both complete retained sides
with that same identity. Source record, entity type, source field, origin,
observed raw/normalized text, ordinal and creation attribution/time are immutable
across the pair. The after row version is exactly the before version plus one,
without overflow, and resolution status or its tuple MUST change. A version-only
no-op is not a mutation. Other operation kinds and partial or alternate shapes
are invalid. Entities MUST supply the required pure full-value validator through
the immutable target catalog; it runs before append, history description,
rollback planning/application and Incident Bundle persistence. Owner reference
projection remains independent and precedes lower-ranked imported-history
validation. Partial Mention history must be discarded and regenerated from reset
state; no alias, inferred default, migration or compatibility reader is
admitted.

Mention inverse admission MUST compare the complete typed authoritative current
Mention with the complete selected retained `after_value`, including provenance,
ordinal, creation attribution, row version and the entire resolution tuple.
A well-formed divergent current value fails with `rollback_precondition_failed`
and reason `stale_target`, committing no Mention, companion-link, record,
history, idempotency, projection or publication effect. The source owner performs
this check during authoritative revalidation after acquiring the full protected
set and repeats it immediately before inverse application. Scope/identity checks,
supported inverse operations and generic later-mutation checks remain required.
Reversal of a Mention's creation also fails with `rollback_precondition_failed`
and reason `dependent_later_changes` while a Host or Identity names the Mention
as its seed.

Current `entity_preserved_identifier` history values MUST contain exactly the
eleven source members `entity_preserved_identifier_id`, `incident_id`,
`record_id`, `entity_type`, `identifier_type`, `raw_value`, `normalized_value`,
`classification`, `created_by_user_id`, `created_at` and `deleted_at`. Every
member is required; only `deleted_at` may be null. UUIDs are canonical lowercase
nonzero strings. Text is valid UTF-8 without NUL; raw and normalized values are
nonblank, and the normalized value already equals the adopted owner normalizer
for the declared identifier class. Entity type, identifier class and classification
use the closed combinations defined by the Entities owner. Clocks use canonical
UTC RFC3339Nano `Z`, years `0001..9999` and at most microsecond precision. A
non-null deletion clock MUST be greater than or equal to the creation clock;
reversal of creation cannot predate that creation.

The sole current target identity is
`entity_preserved_identifier:<canonical-physical-row-uuid>`, matching the retained
row's `entity_preserved_identifier_id`. A `create` has a null before value and a
complete active after value. A retained `rollback` of that create has two
complete values with all members unchanged except `deleted_at`, which changes
from null to a non-null canonical clock. Other operations, partial values and
base64 logical compound target forms are invalid. The owner insert boundary MUST
return the actual inserted identity and creation facts; merge history MUST NOT
reconstruct an incomplete value from the insertion seed. Inverse capture and
catalog admission MUST use the same complete owner encoder and required pure
validator. Claim preparation retains the declared classification's meaning.
Partial or composite preserved-identifier history requires reset; no inferred
physical identity, fallback, backfill or compatibility reader is admitted.

Current `entity_alias` retained values MUST contain exactly `entity_alias_id`,
`incident_id`, `record_id`, `entity_type`, `raw_text`, `normalized_text`,
`classification`, `created_by_user_id`, `created_at` and `deleted_at`. Every member
is required and only `deleted_at` may be null. UUIDs are canonical lowercase
nonzero strings; entity type is `host` or `identity`, and classification is
`suggestion_only`. Both text members MUST equal the same canonical
`alias_text_v1` value under REQ-01-495, without case-folding. Invalid or missing
retained text is rejected rather than repaired. Clocks use canonical UTC
RFC3339Nano `Z`, years `0001..9999` and at most microsecond precision. A non-null
deleted clock MUST be greater than or equal to the created clock.

The sole current Alias target identity is
`entity_alias:<canonical-physical-row-uuid>`, matching `entity_alias_id` in every
retained side. A `create` has null before and complete active after. A `delete`
has two complete values and changes only `deleted_at` from null to a non-null
clock. A `rollback` has two complete values and toggles that same deletion state
in either direction; every other member is immutable across the pair. No-op,
partial, alternate-operation and logical composite-target values are invalid.
Ordinary create/delete, merge and inverse capture MUST share the complete owner
encoder and required pure catalog validator. Insert and delete writers MUST
retain the actual stored clocks. Partial or composite Alias history is rejected
and requires reset; the implementation MUST NOT infer physical IDs, fill fields,
reinterpret other shapes, or retain a compatibility reader.

Alias and preserved-identifier inverse admission MUST compare the complete typed
authoritative current collection row with the complete selected retained
`after_value`. Identity, owner binding, text/classification, creation attribution
and the exact nullable deletion clock all participate; deletion status alone is
insufficient. A well-formed divergent current value fails with
`rollback_precondition_failed` and reason `stale_target`, committing no source,
record, history, idempotency, projection or publication effect. This source-owned
check runs after the full protected set is locked and again immediately before
inverse application. Existing scope, claim, supported-operation and whole-change-set
requirements remain in force.

The current profile provides no compatibility reader or backfill for
schema-less snapshots or mutation rows without the canonical association
facts. A database containing such rows MUST be reset rather than upgraded
through historical-shape inference.
Profiles: base, incident_portability
Verified by: AC-215, AC-217, AC-412, AC-529, AC-711

**REQ-02-266**
The sole valid current Timeline version-identifier grammar is
`timeline_record:<canonical-record-uuid>:<positive-row-version>`. Timeline
MUST derive every non-null pre-change and post-change value from the stable
target record identifier and the exact authoritative snapshot row version by
using one source-owned formatter. This rule applies both to primary Timeline
row mutations and to subordinate Entity-mention effects emitted by a Timeline
change. The persisted mutation target kind remains `timeline_record`, and the
source record type remains `timeline_event`.

Revisions, rollback coordination, Incident Portability, and every other
generic consumer MUST treat version identifiers as opaque values. No generic
reader may parse a prefix to select authorization, dispatch, source ownership,
SQL, snapshot, or provider behavior. The `timeline:` grammar is not a valid
Timeline value. The implementation MUST provide no alias, migration, backfill,
translation, dual read, or dual write for it; a database containing that grammar
MUST be destructively reset before current code is deployed.
Profiles: base, incident_portability
Verified by: AC-549, AC-550

**REQ-02-267**
Every current-profile `record_link` mutation value MUST be a closed canonical
JSON object containing exactly these fourteen members:

1. `record_link_id`;
2. `incident_id`;
3. `src_record_id`;
4. `dst_record_id`;
5. `link_type`;
6. `field_key`;
7. `provenance`;
8. `confidence`;
9. `owner_user_id`;
10. `created_by_user_id`;
11. `decided_at`;
12. `created_at`;
13. `deleted_at`;
14. `deleted_by_user_id`.

Every member is required. Only `field_key`, `confidence`, `deleted_at`, and
`deleted_by_user_id` may be JSON `null`; every other member is non-null. UUID
members MUST be canonical lowercase UUID strings. Timestamp members MUST be
UTC RFC 3339 values emitted by one Links-owned RFC3339Nano encoder. `link_type`
and `provenance` MUST use the exact current vocabularies in §18. `field_key`,
endpoint direction, active identity, and tombstone state MUST satisfy
§12.1-§12.3. Manual provenance requires `confidence=null`.
`provenance='auto_match'` is valid only for `observed_on_host` and
`observed_as_identity`, and requires `confidence=100`. Links is the sole owner
of this encoding; callers MUST NOT construct partial or alternate link-history
objects.
Profiles: base, incident_portability
Verified by: AC-554, AC-556, AC-557

**REQ-02-268**
Every current-profile `record_tag` mutation value MUST be a closed canonical
JSON object containing exactly these ten members:

1. `record_tag_id`;
2. `incident_id`;
3. `record_id`;
4. `tag_name`;
5. `normalized_tag_name`;
6. `created_by_user_id`;
7. `created_at`;
8. `updated_at`;
9. `deleted_at`;
10. `deleted_by_user_id`.

Every member is required. Only `deleted_at` and `deleted_by_user_id` may be JSON
`null`; every other member is non-null. UUID members MUST be canonical lowercase
UUID strings, and timestamp members MUST be UTC RFC 3339 values emitted by the
Links-owned RFC3339Nano encoder. The sole current target identifier grammar is
`record_tag:<canonical-record-uuid>:<canonical-record-tag-uuid>`. A create
target uses the after value's `record_id`; a patch or delete target uses the
before value's `record_id`. The target components MUST match the canonical
value pair. A bare tag UUID, `tag_id` value member, compact value, inferred
member, or alternate grammar is invalid. Links is the sole owner of this
encoding; callers MUST NOT construct partial or alternate tag-history objects.
Profiles: base, incident_portability
Verified by: AC-555, AC-556, AC-557

**REQ-02-269**
The current `record_link` and `record_tag` history operations MUST obey these
exact invariants:

- `create` has `before_value=null` and one canonical active `after_value`;
- `patch` has two canonical values with stable target identity and only a legal
  source-owner transition;
- `delete` has two canonical values with stable target identity, an active
  before value, and an after value carrying the exact deletion actor and time;
- a command that makes no authoritative change emits no mutation; and
- inverse planning and application require and validate both retained canonical
  sides and the complete current source row through the Links-owned codec;
  every current source field MUST equal the retained after value, including
  endpoint ownership, metadata, attribution, creation and deletion clocks;
  a difference fails with the owner-neutral stale-target error before mutation;
  the inverse retains the addressed original target and restores every retained
  field exactly, including original creation attribution and timestamps.

The current-line Timeline tag repair under REQ-01-322 preserves both retained
mutation sides. A repaired display label that differs from the retained after
value makes the target stale. Inverse application MUST reject an inverse that
would restore a noncanonical Timeline tag label with `target_not_reversible`
before mutation. Neither condition permits rewriting retained values.

Each Links command MUST produce its mutation atomically with the source write in
the caller-owned transaction. The Links owner MUST contribute one pure history
validator to the application-composed Revisions target-semantics catalog.
Catalog admission MUST reject a missing or nil required validator before serving
or importing. The typed target registry MUST explicitly declare whether each
target requires this capability; `record_link` and `record_tag` require it in the
current profile. This requirement MUST be enforced through generic catalog
policy, without a Revisions target-kind switch. A target whose owner does not
require this capability may omit it; a supplied nil implementation is invalid.
Revisions MUST invoke that validator with the operation kind and both retained
sides before local append, history description, inverse planning or
application, and Incident Bundle mutation. Revisions MUST remain ignorant of
Links field names and target grammar. Missing, extra, mistyped, noncanonical,
default-dependent, or operation-inconsistent values and targets fail closed
through owner-neutral errors before persistence or import-side mutation.

For Incident Bundle admission, the Links contribution MUST also expose the typed
incident and record references through its separate reference projector in each
retained object side: both link endpoints
or the tag's record. This is a pure bounded projection owned by Links, separate
from full value/transition validation. Every reference scalar in an object side
MUST be a canonical nonzero UUID; neither current live association rows nor
Revisions guesses at Links field names may substitute for these retained facts.
Both sides matter, including a tag that moved between records. Revisions MUST
check the exposed references against the immutable imported incident and resolve
each referenced Records envelope and authoritative current source through owner
capabilities before applying imported history, and recheck during validation.

A database or retained Incident Bundle containing another Links history shape or
tag-target grammar MUST be discarded and regenerated from reset state. The
implementation MUST NOT add a migration, history rewrite, alias, fallback,
inferred default, dual reader, dual writer, forwarding shim, compatibility mode,
or bundle-version translation for such values.
Profiles: base, incident_portability
Verified by: AC-554, AC-555, AC-556, AC-557

#### 15.3.1 Retained history and rollback horizon

**REQ-02-238**
For an extant incident record in the current profile, retained history is the full authoritative history substrate needed to materialize that record's row history and rollback semantics, including the relevant immutable `change_set` rows, mutation-entry rows, and `record_revisions` rows.

A retained row-revision chain MUST begin at row version `1`, with a null before
snapshot and a complete non-null creation after snapshot. Every later revision
MUST retain non-null before and after snapshots; adjacent row versions are
consecutive. Along increasing row versions, the parent change-set `history_order`
MUST NOT decrease. Distinct change sets therefore advance in committed order;
versions belonging to one change set may share its order. Gaps caused by other
incident actions are valid. This comparison is independent of timestamps, UUIDs
and revision IDs. Within one capture context the prior after snapshot equals the next
before snapshot exactly, including actors. Across recorded import contexts,
actor comparison MUST follow Core01 REQ-01-701's directional context-path rule;
all non-actor facts remain exact and retained actor IDs are never rewritten.
Soft deletion retains a complete tombstoned after snapshot. The current profile
admits no partial-prefix or null-after truncation.
Profiles: base
Verified by: AC-383, AC-386, AC-474

**REQ-02-239**
The current profile MUST retain that history for the full life of the incident record within the current deployment, including after incident closure. The current profile defines no age-based purge, no closure-based purge, no per-record purge, and no operator-configurable history-retention horizon for extant incidents.
Profiles: base
Verified by: AC-383, AC-385, AC-474

**REQ-02-240**
Delete, restore, rollback, supersede, and merge MUST append history but MUST NOT remove, rewrite, or narrow prior retained history for an extant incident record.
Profiles: base
Verified by: AC-383, AC-474

**REQ-02-241**
Current rollback eligibility MAY narrow over time, but history visibility MUST NOT. If a logical history item has a `history_entry_ref` because it is eligible for single-entry addressing, that item MUST remain visible and MUST retain that selector for the retained-history lifetime in the current deployment. Current ineligibility MUST be expressed only through `reversible`, `available_rollback_actions[]`, and the existing rollback failure codes.
Profiles: base
Verified by: AC-384, AC-386, AC-474

**REQ-02-242**
Any history-purge workflow beyond the current profile MUST be defined only by a later explicit profile or NLSpec that also defines authorization, user-visible truncation semantics, selector invalidation, portability behavior, and rollback failure semantics.
Profiles: base
Verified by: AC-474

**REQ-02-275**
A change set is reversible unless it holds a mutation of one of these four kinds, each of which rollback refuses with `target_not_reversible`: a row mutation with no retained before value, such as a record creation; a mutation of a target kind that no rollback provider owns; a mutation that a rollback request appended, whichever target kind the request had; or a mutation that the delete or the restore of a record appended (Core 01 REQ-01-078). Reversibility is decided from the change set's mutations; no class is stored. A change set that holds a creation keeps only its producer's own limits. A change set's affected records are the records whose history its mutations name.
Profiles: base
Verified by: AC-668..AC-669, AC-705

**REQ-02-276**
Whole-change-set rollback of a reversible change set of at most 500 records whose rows it changes, 1,500 affected records and 3,000 mutations MUST meet AC-011, whatever order its producer appended its mutations in. This interactive envelope holds every change set one analyst gesture produces within its admission limits: a Timeline explicit bulk mutation or clipboard paste of at most 500 targets with one collection action per cell (REQ-01-672, REQ-03-147), a Host or Identity clipboard paste of at most 500 rows (REQ-03-147), and a single-record patch. No producer refuses a change set because it falls outside the envelope.
Profiles: base
Verified by: AC-011, AC-668

**REQ-02-277**
A write MUST NOT commit a reversible change set of more than 5,000 affected records or 20,000 mutations, and the rule has no exception by source. A whole-change-set rollback appends exactly one mutation for each mutation it reverses and names no record outside the affected records of the change set it reverses; a rollback of one history entry or of one row is no larger. The rollback of a change set within the ceiling is therefore within it. This safety ceiling is a product constant, the same in every deployment, because Incident Bundles carry retained change sets between deployments. A later revision MAY raise either number and MUST NOT lower it. A producer whose work would exceed the ceiling MUST fail with no committed mutation, projection, history, idempotency or collaboration effect:

- Entity merge fails with `409`, `error.code = merge_precondition_failed`, and `error.details.reason_code = reversible_change_set_limit_exceeded`.
- Incident Bundle import fails closed before publication with `incident_bundle_import_rejected` and `reason_code = reversible_change_set_limit_exceeded` when the bundle holds a larger reversible retained change set.
- Timeline explicit bulk mutation and clipboard paste, and Host and Identity clipboard paste, fail with `409` and `error.code = reversible_change_set_limit_exceeded`. Only requests with many collection actions per cell reach the ceiling.
- Any other producer keeps its reversible change sets within the ceiling through its own admission limits, and rollback keeps within it by the property above; a write that would still exceed it fails as an internal error with no committed effect.

A reversible change set between the REQ-02-276 envelope and the ceiling commits, and its whole-change-set rollback succeeds atomically but may take longer than AC-011 allows.
Profiles: base, incident_portability
Verified by: AC-669..AC-670, AC-672

### 15.4 Entity-merge history

**REQ-02-219**
When entities are merged, the merge `change_set` MUST preserve enough detail to reconstruct both:

- the pre-merge graph,
- the post-merge graph.
Profiles: base
Verified by: AC-023, AC-186, AC-209, AC-412

**REQ-02-220**
Live mention resolutions and live links MUST NOT continue to point at a merged-away record after the merge `change_set` commits.

The condition holds for rollback as well. A live mention resolution or live link that an inverse writes MUST NOT name a Host or Identity that is in state `merged` once every inverse of that rollback is applied. The server MUST reject a rollback that would leave one, with `rollback_precondition_failed` and `reason_code=target_not_reversible`, and no partial mutation, and `GET /api/v1/records/{record_id}/history` MUST NOT offer the action that would. The rollback of a merge's whole `change_set` writes such references to the losing entity and is legal, because it returns that entity from state `merged` in the same transaction.
Profiles: base
Verified by: AC-023, AC-186, AC-209, AC-412

## 16. Search and indexing expectations

The public workbook search and discovery contract is owned by Core 01 §3.3.4 and §3.3.4.1. Nothing in this section widens `full_text` or defines a second public discovery surface.

A conformant implementation MAY use SQL full-text, token tables, trigram indexes, denormalized projections, alias indexes, or equivalent mechanisms to realize the owner-defined public contract.

This section defines no public route, operator, scorer, threshold, ranking, limit, or error behavior.

Alias- or unresolved-mention exact-match, trigram, or fuzzy matching MAY be used only as implementation detail or suggestion input for explicit analyst-driven resolution flows. The mutation boundary for those flows remains governed by REQ-02-037 and REQ-02-038.

## 17. Domain invariants

**REQ-02-221**
A conformant implementation MUST preserve all of the following invariants:

1. mentions and entities are different object types,
2. repeated mentions remain distinct observations,
3. exact-match entity reuse follows a deterministic precedence,
4. merges are explicit and auditable,
5. notes are artifacts,
6. notes and tags remain only for unassigned, non-lifecycle working material,
7. current-profile owned work uses structured `task_request`, `decision`, or coordination-artifact objects rather than overloading notes,
8. current-profile ownership is a field on coordination objects rather than a standalone object,
9. canonical indicators and source-bound indicator observations are different object types,
10. repeated indicator observations remain distinct observations,
11. indicator lifecycle intervals append rather than overwrite and remain distinct from observation times,
12. assessments append rather than overwrite,
13. relationship semantics are typed,
14. history is reversible at mutation-entry granularity,
15. projection state is derived rather than authoritative,
16. current-profile hypotheses remain artifact-backed until later promotion criteria are met,
17. reference-pack manifests, activation state, and attestation metadata remain incident-external structured state, and at most one version per `pack_key` is active at a time.
Profiles: base, reference_pack
Verified by: profile gate

## 18. Canonical closed-vocabulary registry

**REQ-02-222**
This section owns the exact token sets for closed vocabularies that are persisted in structured state or surfaced through contract-backed views, portability bundles, or public API payloads. Earlier descriptive wording is resolved here, but conformant public-boundary sections MUST already use the exact tokens listed here rather than relying on this registry for disambiguation. A conformant implementation MUST persist and emit the exact tokens listed here.
Profiles: base, incident_portability
Verified by: AC-076..AC-084, AC-121..AC-122, AC-137..AC-145, AC-170, AC-212, AC-214, AC-219..AC-220, AC-252..AC-253, AC-277, AC-284..AC-285, AC-287, AC-335, AC-416, AC-425, AC-532..AC-533

Where an earlier section also defines lifecycle rules, semantic meanings, or guard behavior for a token family, that earlier section remains authoritative for those semantics. This registry owns the exact token spellings and membership of the token set.

| Structured field or token family | Exact tokens |
| --- | --- |
| `incident.status` | `active`, `closed` |
| `incident.tlp` / `cartulary.tlp.v1` | `TLP:CLEAR`, `TLP:GREEN`, `TLP:AMBER`, `TLP:AMBER+STRICT`, `TLP:RED` |
| `entity_mentions.resolution_status` | `unresolved`, `resolved`, `dismissed` |
| `entity_mentions.origin_kind` and `indicator_observation.origin_kind` | `manual_entry`, `clipboard_paste`, `csv_import`, `xlsx_import`, `api_import`, `extraction`, `system` |
| `host.entity_origin` and `identity.entity_origin` | `entity_sheet`, `entity_import`, `created_from_mention`, `system_upsert` |
| host and identity preserved identifier classification | `exact_match_reuse`, `suggestion_only`, `provenance_only` |
| `party.party_kind` | `person`, `team`, `organization`, `distribution_list`, `other` |
| `credential_state.recovery_model` | `admin_assisted` |
| `credential_state.totp_state` | `not_enrolled`, `pending`, `active` |
| `indicator.indicator_type` | `ipv4_addr`, `ipv6_addr`, `domain_name`, `url`, `sha256`, `email_addr`, `registry_key`, `process_name`, `text` |
| `indicator.value_kind` | `atomic`, `pattern`, `reference` |
| `indicator_observation.resolution_status` | `unresolved`, `resolved`, `dismissed` |
| `indicator_state_interval.lifecycle_state` | `active`, `benign`, `false_positive`, `retired` |
| `assessment_state` | `unknown`, `suspected`, `confirmed`, `disproven`, `cleared` |
| `task_request.task_kind` | `question`, `request`, `collection`, `containment`, `follow_up` |
| `task_request.status` | `open`, `in_progress`, `blocked`, `done`, `canceled` |
| `task_request.priority` | `low`, `normal`, `high`, `urgent` |
| `decision.decision_type` | `scope`, `containment`, `communication`, `evidence`, `reporting` |
| `decision.status` | `proposed`, `approved`, `rejected`, `superseded`, `executed` |
| `record_links.link_type` | `observed_on_host`, `observed_as_identity`, `references_indicator`, `attached_evidence`, `references_artifact`, `derived_from`, `merged_into`, `supported_by`, `references_record`, `supersedes` |
| `record_links.provenance` | `manual`, `auto_match`, `import`, `rollback`, `system` |
| `artifact.comm_type` for `artifact_type='comm_log'` | `meeting`, `notification`, `approval`, `briefing`, `handoff` |
| `handoff.ack_state` | `pending`, `acknowledged` |
| `lesson.closure_state` | `open`, `closed` |
| `finding.kind` | `finding`, `hypothesis` |
| `finding.state` | `open`, `closed` |
| `finding.confidence_band` | `unset`, `low`, `medium`, `high` |
| `forensic_keyword.match_mode` | `literal`, `regex` |
| `release_state` | `pending_approval`, `approved`, `invalidated`, `published`, `render_failed` |
| `object_blobs.upload_state` | `pending`, `available`, `failed`, `quarantined` |
| `object_blobs.terminal_reason` | `pending_timeout`, `finalize_retry_exhausted`, `declared_size_mismatch`, `expected_sha256_mismatch` |
| `evidence_records.lifecycle_state` | `requested`, `pending_receipt`, `received`, `available`, `quarantined`, `released` |
| `evidence-access media_class` | `image`, `pdf`, `text`, `audio`, `video`, `archive`, `office_document`, `binary`, `active_content` |
| `evidence-access preview_kind` | `image_inline`, `pdf_inline`, `text_inline` |

A token family listed here MAY be emitted by deriving from authoritative metadata, server-side inspection, or lifecycle state rather than by persisting a same-named storage column. The presence of a token family in this registry MUST NOT be interpreted as a requirement to add a same-named column to the physical schema.

**REQ-02-223**
A current-profile implementation MUST NOT persist alternate spellings, display labels, or semantically equivalent synonyms for any token listed here in authoritative structured state. Client and export presentation layers MAY map these tokens to display labels, but the canonical token value MUST remain stable in stored state and machine-readable payloads.
Profiles: base
Verified by: AC-076..AC-084, AC-121..AC-122, AC-137..AC-145, AC-170, AC-212, AC-214, AC-219..AC-220, AC-252..AC-253, AC-277, AC-416, AC-425

**REQ-02-254**
For current-profile incident status, authoritative storage MUST accept only exact stored values `active` or `closed`. An incident with `status='active'` MUST have `closed_at=NULL`; an incident with `status='closed'` MUST have non-null `closed_at`. Any other status value or status/`closed_at` invariant violation MUST fail at the current schema or route boundary rather than being silently retained, rewritten, mapped to a display label, inferred from timestamps, or otherwise coerced.
Profiles: base
Verified by: AC-425

For current-profile incident TLP, authoritative storage MAY contain only `TLP:CLEAR`, `TLP:GREEN`, `TLP:AMBER`, `TLP:AMBER+STRICT`, or `TLP:RED` when non-null. Alternate labels, legacy aliases, unknown non-null values, and case variants MUST fail at the current schema or route boundary rather than being silently retained, mapped heuristically, or converted to `null`. `description`, `severity`, `current_phase`, and `primary_external_case_ref` MUST satisfy the Core 01 string-contract bounds for those fields.

A database with v1, v2, v3 or v4 lineage, another lineage, unmarked nonzero Goose history, or pre-existing Cartulary application objects MUST NOT be upgraded in place. Repository migration tooling MUST fail before applying current-line DDL with `schema_id='cartulary.migration_remediation_report.v1'`, `boundary='prod_ddl_rebaseline_v5'`, and a finding whose `field='schema_migration_lineage'` and `reason_code='historical_migration_lineage'`. The remediation hint MUST be exactly `Destroy and recreate this database, then apply the Production DDL Rebaseline v5 catalog from version 1.` The current profile defines no export/import transition, row-level bridge, compatibility view, dual catalog, downgrade, or automatic remediation for this boundary. This requirement does not standardize a physical table, index, file, or privilege topology.

A future incompatible TLP vocabulary MUST use a new vocabulary version or new API major semantics. Existing `cartulary.tlp.v1` token meanings MUST NOT be silently reinterpreted.


## 19. Incident-scoped party model

**REQ-02-224**
The current profile MUST standardize incident-scoped `party` as a first-class record type used for stable coordination identity without becoming a deployment-global contact directory or CRM.
Profiles: base
Verified by: AC-277

**REQ-02-225**
A `party` record MUST expose, as structured state:

- required `display_name`,
- required `party_kind`,
- optional `organization_name`,
- optional `role_title`,
- optional `primary_email`,
- optional `timezone_name`,
- optional `external_ref`,
- optional `notes`.
Profiles: base
Verified by: AC-277

**REQ-02-226**
`party_id` is the only stable base-profile party-reference shape. A base-profile party reference MUST target a same-incident `party` row and MUST NOT be substituted by `user_id`, auth-provider subject, email text, or any other ad hoc identifier.
Profiles: base
Verified by: AC-278, AC-280

**REQ-02-227**
For paired party fields such as `requester_party_id` plus `requester_party_text`, `collector_party_id` plus `collector_party_text`, and `source_party_id` plus `source_party_text`, the implementation MUST preserve the text field independently from the ref field. Text present with ref null means free-text only or unresolved; ref present with text null means canonical link only; both present means canonical link plus preserved raw wording; both null means unknown or intentionally omitted.
Profiles: base
Verified by: AC-278

**REQ-02-228**
Clearing preserved party text MUST NOT clear the linked `party_id`. Clearing a linked `party_id` MUST NOT clear preserved party text. A deliberate clear-both action MUST clear both.
Profiles: base
Verified by: AC-278

**REQ-02-229**
Ordinary text entry into requester, collector, source, audience, or attendee text surfaces MUST NOT auto-create or auto-link `party` records. Explicit create-from-text or link-existing flows MAY do so from the inspector or the Parties system view.
Profiles: base
Verified by: AC-279

**REQ-02-230**
For direct party creation or explicit create-from-text flows, the implementation MUST admit every supplied field and evaluate exact committed replay before reading current Party or claim state. A divergent replay MUST fail as `client_txn_conflict`. Fresh evaluation MUST resolve every supplied active same-incident `primary_email` and `external_ref` claim under REQ-02-271, fail an ambiguous or divergent result, reuse the one converged Party without enrichment, or create one Party only after acquiring every proposed claim. Display name, organization, role title, and phone-like text MAY inform suggestions but MUST NOT be auto-upsert keys.
Profiles: base
Verified by: AC-279, AC-561

**REQ-02-231**
A `*_party_id` write MUST fail unless the referenced `party` row is active and belongs to the same incident as the referencing record. Task Request inverse application, including whole-row restore, MUST establish a non-null retained requester reference against the current same-incident active Party envelope and Party source in the applying transaction. An unavailable target MUST reject the inverse with `target_not_reversible` and no partial mutation. A null retained reference requires no Party target, and requester text MUST remain independently preserved. Deleting a `party` row that still has active incoming references MUST fail closed. Ordinary Task create and patch MUST hold transaction-scoped shared locks on each supplied non-null requester Party envelope and source through commit, rechecking active same-incident typed state after any wait and before writing. Invalid targets retain the field-scoped `invalid_mutation_payload/invalid_value` response with no source, history, projection, publication or receipt changes. Null clears require no target lock; exact committed replay precedes fresh reference admission.
For retained portable Task state, a non-null requester Party ID MUST resolve to
both a same-incident Party envelope and its typed source. Live Tasks require the
Party to be non-deleted. Deleted Tasks MAY retain a deleted Party reference, because
they contribute no active incoming reference; a missing, wrong-type, foreign or
source-less target remains invalid. Null references remain null and requester
text MUST be preserved independently. This portable-state distinction does not
relax ordinary write or inverse admission.
Task restore uses the current-reference guard and safe failure semantics in REQ-02-233.
Party-reference collection writers MUST use REQ-02-169's protected current
envelope admission. Together with the post-envelope-lock incoming-reference
check on Party deletion, a committed collection addition is observed before
delete admission, or a completed deletion is observed before addition admission.
A pre-lock read cannot authorize adding a reference to a deleted Party.
Profiles: base
Verified by: AC-279..AC-280, AC-318

**REQ-02-232**
The current profile MUST NOT standardize party-merge behavior or phone-number normalization as part of the base party model. Implementations MAY surface duplicate suggestions, but they MUST NOT auto-merge parties or treat phone-like text as a canonical dedupe key.
Profiles: base
Verified by: AC-279..AC-280

## 20. Coordinated extension-state ownership boundary

**REQ-02-261**
When the Extensions Subsystem is atomically adopted, an `extension_versioned` profile's state presence is derived only from members in its digest-bound authoritative database and object-reference family declarations. Generic extension metadata, state metadata, migration ledgers, jobs, caches, projections, audit rows, temporary files, staged or orphan objects, and every other coordination record are never authoritative family members and never make profile state present. `empty_state_policy='allowed'` permits committed metadata with no authoritative member while preserving `state_present=false`; `forbidden` requires at least one authoritative member before initialization metadata commits. Shared owners bind logical families to storage but cannot reclassify metadata, write another owner's authoritative family, or supply an executable presence callback. Network Flow Activity selects `allowed`.
Profiles: base, network_flow_activity
Verified by: EXT-AC-142
