---
title: Cartulary Extensions Subsystem NLSpec
status: adopted/current
document_class: nlspec
profile: base
schema_id: cartulary.extensions_subsystem_nlspec.v1
document_version: 0.14.16
contract_major: 2
---

# 1. Status, scope, and authority

The 2026-11-08 coordinated amendment adopts Reference Pack 0.5.0 / profile major 4. Configuration shape/namespace and lifecycle Jobs remain v2; pack contract v3, generic dataset v1, sets/catalogs v3 and consumer bindings are owned by Reference Pack. No predecessor reader or conversion is admitted.

Version `0.14.16` is adopted/current by the maintainer's adoption of Outbound Messaging unit OM-1, recorded in Appendix J. It is a coordinated patch: Tables 6-A and 6-B name the new profile `outbound_messaging` at contract major `1`, and EXT-AC-159 bounds `outbound_messaging.deliver_worker_v1` at one active attempt per process, as the Outbound Messaging NLSpec requires. Extensions contract major 2 and every Extensions schema and algorithm are unchanged. The generated registry, owner-fragment, client-support and integrity artifacts change when the profile is built, because the registry gains a descriptor.

Version `0.14.15` was adopted by the maintainer's adoption of report builder unit SU-26, recorded in Appendix J. It is a coordinated patch: EXT-AC-159 bounds `snapshot_reporting.composition_export_worker_v1` at one active attempt per process, as Report Composition 2.4.0 REQ-RC-131 requires. No contract major, route or schema changes.

Version `0.14.14` was adopted by the maintainer's adoption of report builder unit SU-8 part (b), recorded in Appendix J. It is a coordinated patch: Table 6-A, EXT-REQ-211 and EXT-AC-156 name workspace `report_builder` for `snapshot_reporting`, which Core 03 REQ-03-011A and Report Composition NLSpec 2.1.0 REQ-RC-140 declare. Under Table 14-B a new additive workspace is a minor of the profile owner's document and keeps the contract major, so `snapshot_reporting` stays at major `3`. A separate correction in the same version makes EXT-REQ-211 name Network Flow contract major `11`, the major of Table 6-A, Core 00 and the authored owner fragments; it said `10`. Extensions contract major 2 and every Extensions schema and algorithm are unchanged. The generated registry, owner-fragment, client-support and integrity artifacts change because the Snapshot and Reporting descriptor gains a workspace.

Version `0.14.13` was adopted by the maintainer's adoption of report builder unit SU-8 part (a), recorded in Appendix J. It is a coordinated patch: Table 6-A names `snapshot_reporting` contract major `3`. That major removes Job kind `snapshot_reporting.composition_preview_v4`, the release composition tuple, and the composition `versions`, `validate` and `preview` routes, and adds Job kind `snapshot_reporting.composition_export_v1`, the deck resource kind `snapshot_reporting.report_composition` and its `websocket_invalidation` contribution (Report Composition NLSpec 2.0.0 REQ-RC-140). It adds no route family. Extensions contract major 2 and every Extensions schema and algorithm are unchanged. The generated registry, owner-fragment, client-support and integrity artifacts change because the Snapshot and Reporting descriptor changes.

Version `0.14.12` was adopted by the maintainer's adoption of report builder unit SU-3, recorded in Appendix J. It is a coordinated patch: Table 6-A names `snapshot_reporting` contract major `2`, which adds the route family `/api/v1/incidents/{incident_id}/releases` for an incident's releases. The release file route sits under the already reserved `/api/v1/releases`. Extensions contract major 2 and every Extensions schema and algorithm are unchanged. The generated registry, owner-fragment, client-support and integrity artifacts change because the Snapshot and Reporting descriptor changes.

Version `0.14.11` was adopted. It is a coordinated patch made on 2026-12-04 at the maintainer's instruction "Yes, adopt C3 to C7": Table 6-A, the discovery baseline, EXT-REQ-170, EXT-AC-110, EXT-GATE-001, EXT-GATE-007 and Appendix B.1 name Network Flow contract major `11` and document version `11.0.0`, and EXT-REQ-142 and the §31 portability note no longer name a Network Flow major. Five trailers gain Core 04 criteria that verified them through Core 04 `Verifies:` lines before those lines were removed. Extensions contract major 2 and every Extensions schema and algorithm are unchanged. The generated registry, owner-fragment and integrity artifacts change because the Network Flow descriptor's major changes. The maintainer's same-day answer "All four" completes this patch without a further version: EXT-AC-064 no longer names a Network Flow major (companion C-4a), and EXT-REQ-170 names Network Flow document version `11.0.1`, the editorial patch of companion C-6a.

Version `0.14.10` was adopted. It is an editorial patch made on 2026-12-03 at the maintainer's instruction "Adopt K": EXT-REQ-170 names Network Flow document version `10.1.0`, which adds the Network Analysis entry seed without changing a contribution, owner fragment, descriptor, or binding. No contract major, schema, algorithm, behavior, or generated artifact changes.

Version `0.14.9` was an editorial patch made on 2026-12-02 at the maintainer's instruction: Table 6-A was corrected to match the adopted owner contracts and typed owner fragments, and EXT-REQ-170 named Network Flow document version `10.0.1`. No contract major, schema, algorithm, behavior, or generated artifact changed.

Version `0.14.8` was adopted under Core 00 §1.5.1 and §1.7. The orientation amendment coordinates Network Flow major 10/state 7/minimum 7 and the current Reporting/Recovery bindings, including the
2026-11-03 explicit configuration namespace clarification, the
2026-11-02 registry normalization/fact-identity, Job success/proof byte-contract and selected terminal-contract amendments and the 2026-11-01 durable Recovery target admission and transaction byte-contract
amendments and the 2026-10-31 coordinated owner decision. It removes historical physical-codec support, defines current logical
codec resolution and snapshot binding proofs with the storage owners, and
reconciles diagnostic, transaction-limit and lifecycle contracts. Implementation
validation and operational deployment remain separate from owner adoption.

Historical version `0.13.0` was adopted by the repository maintainer's explicit
2026-10-29 adoption of the prepared Network Flow bounded-import candidate and
coordinated companions, recorded in Core 00 §1.3. This owner adoption does not
establish implementation validation or operational deployment.

This NLSpec defines the Cartulary Extensions Subsystem. The subsystem is part of the Base Profile because profile recognition, extension discovery, reserved-route dispatch, claim resolution, inactive-profile behavior, registry integrity validation, verification routing, and extension contract coordination exists even when every optional extension profile is unclaimed.

This document retains the adopted Extensions authority. Historical version `0.13.0` coordinated Network Flow major 8/state 5 with no earlier-state migration or compatibility reader; this owner amendment does not itself establish implementation or deployment completion. The coordinated pre-production `0.12.0` amendment adds Reference Pack profile major 2, explicit configuration namespaces, lifecycle Job v2 attribution, and shared commit-proof finalization; Reference Pack 0.2.0 is adopted/current within its own format, trust, profile, immutable-set and consumer boundaries. This coordinated amendment does not publish implementation conformance. Version `0.11.0` reconciles Core
registered job references, immutable initiating receipts and read-only saved-graph
cutover admission with Network Flow major 6. Version `0.10.0` separates
executable migration definitions from inert committed-ledger verification,
coordinates Network Flow Activity 6.0.0/major 6/state 4, and selects only the
Graph Recovery v4 contribution without changing extension contract major `2`.
Version `0.9.1` clarified the transaction-bound Incident Portability
publication guard and the closed shared capability error. Version `0.9.0` made the breaking projection
versions declared in Section 1.1 authoritative throughout this document, without a compatibility
reader. It also adopts the v2 extension job-kind contract and its owner-declared progress-unit
identity, coordinates the Core-owned analytical import binding shape with target-owned exact payload
schemas, requires every analytical `import_target` contribution to name its binding, and adopts the
generated worker runtime contract used by Jobs to enforce per-worker process capacity.
The historical Network Flow `8.0.0` amendment was adopted with Core 00/Core 01
and Core 03/Core 04. Network Flow Activity's current adopted owner supersedes
that major-version baseline; owner adoption, machine projection and implementation
evidence remain separate.

The target-neutral CSV source-admission amendment in Core 00 §1.4 was separately
adopted by the repository maintainer on 2026-10-29. It extends the Core-owned analytical import facade
binding with exact source-inspection request/result schema slots, with Network
Flow owning header interpretation and Core owning authorization, source custody,
dispatch and safe result admission. It creates no generic callback mechanism or
new profile major/state version. Core 00 §1.5 supersedes the earlier registry
translation commitment: the revised pre-production build requires a fresh database
initialized through the canonical migration chain, with coordinated server/browser
publication. No predecessor-plan translation is supported; old/new workers MUST
NOT mix. Current-format cancellation, recovery and replay remain required. Existing borrowed-transaction ownership
remains unchanged: Imports owns final commit and recovery, and the target owner
never ends its borrowed unit transaction. This clarification does not require a
separate staging representation or allow owner publication before commit.

The adopted VERIS native v2 content-profile replacement is scoped by
Reference Pack RP-REQ-270–274 and Core 00's 2026-11-07 adoption. That historical adoption retained major 3; the generic amendment above supersedes
that binding with major 4 and retains existing lifecycle interfaces.
VERIS v1 is rejected; no compatibility reader, migration, reset, new route or
workbook contribution is introduced. Local import and explicit activation use
the current administration and lifecycle owners.

## 1.1 Current projection and evidence boundary

This revision replaces the former document-provenance, requirement-accounting, clause-traceability, closure-catalog, conformance-manifest, and static registry-accounting design. Those mechanisms do not define product behavior and are not part of the current Extensions contract. In particular:

- adopted NLSpec behavior is the authority; machine artifacts are versioned projections of operational facts only;
- executable inputs MUST NOT read, stat, hash, parse, or resolve files under `docs/`;
- owner fragments contain typed extension facts and are admitted by the authored Extensions input catalog, not by owner-document manifests, requirement catalogs, document hashes, byte ranges, or synthetic document contract IDs;
- dependencies identify only imported typed schemas, algorithms, and artifacts that have real executable resolvers;
- generated descriptors, registries, public types, runtime inputs, and tests MUST NOT carry requirement IDs, acceptance-criterion IDs, document provenance, traceability mappings, coverage closures, conformance declarations, or static pass/claim status;
- conformance is established by behavioral tests and public verification targets. A checked-in identity, count, mapping, or status cannot establish completeness or success.

The legacy document-provenance and completeness-accounting contract families are withdrawn with no compatibility reader. Historical evidence remains historical only and cannot satisfy this revision.

The current machine projection uses these breaking versions with no compatibility reader:

- `cartulary.extension_authored_input_catalog.v3`;
- `cartulary.extension_dependency_declaration_set.v3` and `cartulary.extension_dependency_snapshot.v3`;
- `cartulary.extension_owner_fragment.v3` and `cartulary.extension_owner_input_registry.v2`;
- `cartulary.extension_profile_configuration_contract.v4`;
- `cartulary.extension_validation_surface_declaration_set.v3`;
- `cartulary.base_route_reservation_registry.v3`;
- `cartulary.extension_participant_specialization.v5`;
- `cartulary.extension_reporting_source_contract.v1`;
- `cartulary.extension_transaction_participant_contract.v3`;
- `cartulary.extension_backup_binding_codec.v4`;
- `cartulary.extension_profile_descriptor.v3`;
- `cartulary.extension_implementation_binding.v2`;
- `cartulary.extension_worker_runtime_contract.v1`;
- `cartulary.extension_registry_integrity.v2`.

Every other Extensions schema retains its current version only when its executable shape and meaning are unchanged.

**EXT-REQ-001**
The Extensions Subsystem MUST own only these behavior families:

- authored extension owner-fragment admission;
- deterministic owner-input registry construction;
- exact dependency-snapshot validation;
- generated extension-profile descriptor source and canonical descriptor contracts;
- deterministic extension-registry construction and canonical serialization;
- descriptor, registry, integrity-object, and implementation-binding validation;
- extension-registry collision detection and deterministic finding enumeration;
- deployment claim-state derivation;
- required runtime extension dependency resolution;
- extension implementation admission;
- the closed extension contribution-point vocabulary;
- public contract-major and persisted-state compatibility classification;
- shared extension state-presence, migration-ledger, and migration-lock behavior;
- non-destructive unclaim, reclaim, upgrade, and retirement mechanics;
- extension-owned job proof and reconciliation when a profile is inactive;
- the closed extension fatal-condition registry and extension-local consequences imported into the Core 04 fatal lifecycle;
- shared extension security, egress, backup, portability, observability, and conformance boundaries where those behaviors are not already owned by Core 00 through Core 04.

Profiles: base
Verified by: EXT-AC-001, EXT-AC-003, EXT-AC-004, EXT-AC-007, EXT-AC-011, EXT-AC-021, EXT-AC-071, EXT-AC-076, EXT-AC-079, EXT-AC-085, EXT-AC-090

**EXT-REQ-002**
This NLSpec MUST NOT own:

- profile recognition, claimability, or adopted-document status;
- the public HTTP success or error envelope;
- the public `GET /api/v1/extensions` route;
- Base route matching or common route authorization;
- Base record families, `view_schema` resources, saved views, workbook query semantics, or Base workbook tabs;
- deployment-configuration artifact discovery, overlay parsing, unknown-key rejection, or the top-level deployment-configuration error envelope;
- extension-specific resources, route bodies, domain algorithms, resource limits, state transitions, or authorization matrices except for the shared boundaries explicitly allocated by this NLSpec;
- Reporting derivation, report composition, Graph Projection, OpenTelemetry signal semantics, or Testing Harness verification routing, runner selection, execution profiles, scheduling, fixture lifecycle, retained evidence, or evidence-audit mechanics;
- process lifecycle, readiness-envelope shape, health-envelope shape, or process-exit semantics owned by Core 04;
- physical database-table, object-bucket, source-package, or generated-file placement;
- runtime installation, update, revocation, or execution of independently distributed third-party packages.

The owner allocations in Table 1-A MUST govern these exclusions.

Profiles: base
Verified by: EXT-AC-001, EXT-AC-059, EXT-AC-070, EXT-AC-074

**Table 1-A. Contract owner boundary**

| Contract family | Primary normative owner | Extensions Subsystem interaction |
| --- | --- | --- |
| Recognized `profile_id` values, current claimability, current contract major, adopted owner identity | Core 00 | Consumes digest-bound owner facts; MUST NOT infer or override them. |
| Public extension discovery and workbook-startup routes, response envelope, Base route-reservation registry, reserved route families, dispatch precedence, authorized workspace availability, common public errors, common job shell, cross-owner final-commit protocol, staged-object publication/cleanup, and physical backup orchestration | Core 01 | Supplies descriptor-derived inputs and imports the public contracts. |
| Core record and relationship model | Core 02 | Enforces the no-implicit-promotion and no-cross-owner-write boundaries. |
| Extension workspace rendering, startup fallback, lazy loading, unknown-value behavior, and authorization-loss consequences | Core 03 | Supplies declared workspace identities and imports client behavior. |
| Deployment configuration, claim keys, secret references, authorization, startup validation, application-process lease, extension deadline keys, publication admission gate, readiness, fatal shutdown lifecycle, and process-exit behavior | Core 04 | Defines namespace-local claim semantics and requires Core 04 companion adoption. |
| Extension-specific resources, routes, algorithms, limits, lifecycle, migration semantics, and role matrix | Named extension owner contract | Publishes owner fragments and imports shared descriptor, claim, dependency, compatibility, state, and lifecycle mechanics. |
| Graph-oriented projection | Graph Projection NLSpec | No redefinition. Extensions consume only declared interfaces admitted by their named owners. |
| Reporting and report composition | Reporting Subsystem and Report Composition NLSpecs | No redefinition. Extension participation is typed and explicit. |
| Telemetry signal shape | OpenTelemetry Instrumentation NLSpec | Consumes the canonical claimed-profile set. |
| Harness execution and retained evidence | Testing Harness NLSpec | Owns verification routing, runner selection, execution profiles, owner slices, scheduling, retained row evidence, owner summaries, evidence auditing, and harness gates. The Extensions Subsystem supplies behavior and operational typed contracts only. |
| Timed or fixture-sensitive public claims | Core 05 | This NLSpec creates no claim-publication behavior. |
| Vocabulary and owner navigation | `docs/domain.md` | Adds terms only after owner behavior is adopted. |
| Rationale, examples, operator guidance, diagrams, physical paths, and implementation mechanisms | Appendices and implementation-support guides | Non-normative only. |

**EXT-REQ-174**
The specification owner MUST author one closed `cartulary.extension_dependency_declaration_set.v3` object containing exactly `schema_id` and `dependencies[]`. The generated `cartulary.extension_dependency_snapshot.v3` MUST be the canonical, byte-stable projection of that declaration set.

Each dependency row MUST contain exactly `dependency_id`, `imported_schema_ids[]`, `imported_algorithm_ids[]`, and `imported_artifacts[]`. Arrays are required even when empty, reject explicit `null`, contain unique values, and use ascending UTF-8 byte order. Each imported artifact contains exactly `artifact_id`, `schema_id`, `artifact_sha256`, and `safe_ref` and MUST resolve to a regular, contained, non-symlink machine artifact. Imported schema and algorithm IDs MUST resolve through typed contract registries or executable implementations. A dependency MUST NOT identify a source document, requirement catalog, acceptance criterion, document hash, owner manifest, or synthetic contract invented only for provenance.

The required dependency identities remain `core00`, `core01`, `core02`, `core03`, `core04`, `network_flow_activity`, `opentelemetry`, `report_composition`, `reporting`, and `testing_harness`. Adding or removing an identity requires an adopted specification change and a new dependency contract major. The v1 and v2 dependency schemas have no compatibility reader.

Profiles: base
Verified by: behavioral dependency-generation and invalid-input tests

**EXT-REQ-003**
The Extensions Subsystem MUST NOT appear in extension discovery, MUST NOT have a `<profile_id>.claimed` key, and MUST NOT be claimable. Its Base Profile behavior MUST operate with every optional extension profile unclaimed.

Profiles: base
Verified by: EXT-AC-039, EXT-AC-070, EXT-AC-074

**EXT-REQ-004**
When this NLSpec conflicts with Core 00 through Core 04 outside the behavior allocated to it by Table 1-A, the conflict is a defect in this NLSpec. When two primary owners appear to conflict, the contradiction is a corpus defect; an implementation MUST NOT choose one side by local convention.

Profiles: base
Verified by: EXT-AC-001, EXT-AC-072

**EXT-REQ-005**
The artifact classes in Table 1-C MUST remain distinct. An artifact in one class MUST NOT acquire the authority of another class merely because it is generated, packaged, persisted, or consumed at runtime.

Profiles: base
Verified by: EXT-AC-004, EXT-AC-005, EXT-AC-072, EXT-AC-076

**Table 1-C. Artifact authority classes**

| Artifact class | Examples | Authority rule |
| --- | --- | --- |
| Owner-authored normative input | Adopted owner document and separately stored `cartulary.extension_owner_fragment.v3` explicitly adopted by that document | Normative only for the exact facts allocated to that owner. |
| Generated normalized input | Dependency snapshot and owner-input registry | Derived from owner-authored input; cannot add or override behavior. |
| Generated runtime input | Descriptor, registry, registry-integrity object | Runtime input; cannot override owner facts or establish conformance. |
| Build-time implementation declaration | `cartulary.extension_implementation_binding.v2` | Declares packaged support and generated worker runtime contracts; cannot widen the descriptor or owner contract. |
| Durable runtime state | State metadata, migration ledger, job commit proof, cancellation observation | Authoritative only for the runtime fact explicitly represented by its schema. |
| Harness evidence | Verification routes, executed rows, owner summaries, evidence-audit summaries, and retained target results | Derived evidence only; cannot define product behavior or make an incomplete specification complete. |
| Non-normative support | Examples, paths, diagrams, operator guidance, implementation recipes | No implementation-conformance authority. |

# 2. Normative language and document discipline

**EXT-REQ-006**
The key words **MUST**, **MUST NOT**, and **MAY** are normative. **MUST** and **MUST NOT** define conformance requirements. **MAY** defines optional behavior only when the same requirement, table row, or immediately following paragraph defines omission behavior.

Profiles: base
Verified by: EXT-AC-001

**EXT-REQ-007**
The word `default` defines the required value or behavior when an optional member or configuration value is omitted and omission is valid. A default is observable behavior and is not implementation advice.

Profiles: base
Verified by: EXT-AC-007, EXT-AC-011, EXT-AC-029, EXT-AC-078

**EXT-REQ-008**
Object member names, schema identifiers, algorithm identifiers, profile IDs, capability IDs, contribution kinds, route-family strings, workspace keys, error codes, reason codes, lifecycle states, and other closed-vocabulary tokens MUST be compared as exact Unicode scalar-value sequences after decoding. No trimming, case folding, Unicode normalization, locale comparison, aliasing, or visible-label matching is allowed unless this NLSpec or the primary owner defines the exact operation.

Equality and ordering are separate contracts. A statement that values are equal MUST NOT imply an ordering comparator. Every array or output that is required to be sorted MUST name its comparator. A requirement that says only `sorted` without naming a comparator is incomplete and MUST fail specification conformance review.

Profiles: base
Verified by: EXT-AC-004, EXT-AC-021, EXT-AC-040, EXT-AC-082

**EXT-REQ-009**
Every current producer schema and every canonical artifact schema defined by this NLSpec is closed. Unknown members, duplicate members, missing required members, wrong JSON type categories, and explicit JSON `null` where nullability is not declared MUST be rejected before the object is used.

A compatible consumer MAY accept unknown additive members only through a separately named decoder algorithm that explicitly defines that behavior. Omission behavior: without such a decoder, the consumer rejects the unknown member. Consumer tolerance MUST NOT be interpreted as producer permission to emit members absent from the current producer schema.

Profiles: base
Verified by: EXT-AC-008, EXT-AC-009, EXT-AC-012, EXT-AC-091

**EXT-REQ-010**
An optional source or request member whose omission has a default MUST be materialized before cross-field validation, canonical serialization, digest calculation, persistence, replay comparison, or canonical-output construction. The owning schema table MUST identify the source object in which omission is valid and the canonical object in which the materialized member is required.

Explicit JSON `null` MUST NOT be treated as omission unless the owning field contract explicitly permits null and defines its meaning.

Profiles: base
Verified by: EXT-AC-004, EXT-AC-007, EXT-AC-012, EXT-AC-078

**EXT-REQ-011**
Every set-like array defined by this NLSpec MUST reject duplicate normalized values and MUST serialize in the ordering declared for that array. An implementation MUST NOT silently coalesce duplicates unless a requirement explicitly defines duplicate coalescing.

Profiles: base
Verified by: EXT-AC-004, EXT-AC-021, EXT-AC-024, EXT-AC-082

**EXT-REQ-012**
Accepted normative text MUST NOT contain open delegation phrases such as `as appropriate`, `where needed`, `implementation-defined`, `equivalent`, `supported when available`, `owner-specific`, or `ordinary fallback` unless the same sentence or adjacent table names a closed schema, algorithm, owner contract, state matrix, or future-only boundary that makes the behavior decidable.

Profiles: base
Verified by: EXT-AC-001

**EXT-REQ-013**
Examples, rationale, research synthesis, diagrams, and implementation notes are non-normative. They MUST NOT introduce a value, default, error, interface, lifecycle rule, timeout, limit, exit code, or cleanup consequence absent from the normative requirements. A conflicting example is defective and MUST NOT override a requirement.

Profiles: base
Verified by: EXT-AC-001

**EXT-REQ-014**
`EXT-REQ-*`, `EXT-AC-*`, and `EXT-GATE-*` identifiers MUST remain unique and MUST NOT be reused after publication. Harness verification, owner, family, and row identifiers follow their imported immutability and non-reuse contracts.

Profiles: base
Verified by: EXT-AC-002

JSON members declared as integers by this NLSpec MUST use a base-10 integer lexeme with no fraction, exponent, leading plus sign, or leading zero except `0`. A negative lexeme is valid only when the owning scalar contract permits negative values. A JSON number that is mathematically integral but uses fraction or exponent syntax is not an integer under this NLSpec.

Byte limits in this NLSpec are measured over UTF-8 bytes unless the owning field explicitly states another unit. Count limits include every decoded element before semantic deduplication; an implementation MUST NOT evade a count limit by silently coalescing invalid duplicates.

Implementation freedom is intentional only when a requirement states that the mechanism is not prescribed and every permitted mechanism produces the same observable bytes, identifiers, ordering, errors, timing boundary, persistence result, authorization result, security result, recovery result, and interoperability result. Silence at any such boundary MUST NOT be interpreted as implementation freedom.

# 3. Purpose and non-goals

**EXT-REQ-015**
The Extensions Subsystem MUST provide one governed framework through which statically packaged Cartulary capabilities can be recognized, claimed, discovered, admitted, versioned, integrated, disabled non-destructively, and verified without changing Base Profile semantics or creating arbitrary execution hooks.

Profiles: base
Verified by: EXT-AC-003, EXT-AC-039, EXT-AC-070

**EXT-REQ-016**
Extension executable code and browser assets MUST be packaged with the single Cartulary application deployable. A profile claim selects from packaged capabilities; it does not install code.

Profiles: base
Verified by: EXT-AC-010, EXT-AC-070

**EXT-REQ-017**
The Extensions Subsystem MUST preserve these properties:

- Base Profile conformance with all optional profiles unclaimed;
- deterministic profile and contribution identity;
- fail-closed startup admission for requested claims;
- non-destructive unclaim;
- typed owner interfaces instead of direct cross-owner storage writes;
- explicit public and persisted-state compatibility;
- default-deny external egress;
- tolerance for unknown future profiles and capabilities at compatible client boundaries;
- no mandatory extension work on the ordinary workbook capture hot path.

Profiles: base
Verified by: EXT-AC-013, EXT-AC-022, EXT-AC-023, EXT-AC-024, EXT-AC-036, EXT-AC-039, EXT-AC-067

**EXT-REQ-018**
The current revision MUST NOT provide any behavior in Table 3-A.

Profiles: base
Verified by: EXT-AC-038, EXT-AC-070, EXT-AC-074

**Table 3-A. Current non-goals**

| Non-goal | Required current behavior |
| --- | --- |
| Extension marketplace | No marketplace route, catalog, publisher account, rating, or package-distribution surface exists. |
| Runtime extension installation | No public or operator surface installs executable extension code or UI assets. |
| Runtime extension uninstall | No public or operator surface removes packaged extension code or extension-owned state. |
| Live claim mutation | No public route, WebSocket message, file watcher, or browser action enables, disables, or reloads a profile while the process is running. |
| Independent extension deployables | Extensions remain internal modules of the one application deployable. |
| Arbitrary callback bus | No generic before/after hook, middleware chain, reflection callback, database trigger registry, or lifecycle callback registry exists. |
| Arbitrary UI injection | Extensions MUST NOT inject arbitrary React components into Base surfaces or replace Base shell components. |
| Automatic Core promotion | Extension resources do not become Core records, views, or saved views automatically. |
| Implicit report/export inclusion | Claiming an extension does not include its data in snapshots, reports, releases, or portability bundles automatically. |
| Extension-specific auth bypass | A claim does not create a new session family, incident-role model, or `deployment_admin` incident-data bypass. |
| Extension microservices | No separate extension host, sidecar, remote execution service, or plugin process is required or admitted. |

**EXT-REQ-019**
A later independently distributed extension-package model requires a separate adopted NLSpec. §30 defines the minimum topics that future specification MUST close. Nothing in this revision reserves a compatible package format or trust model.

Profiles: base
Verified by: EXT-AC-070, EXT-AC-074

# 4. Concepts and identifiers

**EXT-REQ-020**
The terms in Table 4-A have the exact meanings defined in this NLSpec.

Profiles: base
Verified by: EXT-AC-001, EXT-AC-040

**Table 4-A. Concepts**

| Term | Definition |
| --- | --- |
| `extension profile` | A recognized, bounded optional Cartulary capability identified by one stable `profile_id`. |
| `recognized profile` | A profile identity present in the current Core 00 registry, whether or not it is claimable. |
| `claimable profile` | A recognized profile that Core 00 permits a deployment to claim under its current owner contract. |
| `claim request` | Effective startup configuration value `<profile_id>.claimed=true`. It is not proof of successful admission. |
| `claimed profile` | A claimable profile whose claim request passed every admission stage and is present in the canonical resolved claim set. |
| `unclaimed profile` | A claimable profile whose claim key is omitted or false. |
| `recognized unclaimable profile` | A recognized profile for which Core 00 reports `claimable=false`. |
| `owner fragment` | Separately stored, closed `cartulary.extension_owner_fragment.v3` object explicitly adopted by one owner document and containing only facts allocated to that owner. |
| `dependency snapshot` | Canonical digest-bound list of imported typed schemas, algorithms and operational artifacts with executable resolvers; human owner-adoption references are separate. |
| `owner-input registry` | Canonical joined collection of the dependency snapshot and every adopted owner fragment used to derive descriptors. |
| `descriptor source` | Generated intermediate object that permits omission only for explicitly defaultable members. |
| `extension-profile descriptor` | Generated closed canonical object containing every materialized descriptor member for one recognized profile. |
| `canonical extension registry` | Deterministic ordered collection containing exactly one valid canonical descriptor per recognized profile. |
| `registry-integrity object` | Generated closed object that binds the dependency snapshot, owner inputs, descriptors, registry, implementation bindings, schemas, and generator provenance. |
| `implementation binding` | Build-time closed object that declares the packaged behavior implemented for exactly one profile and descriptor digest. It is not a runtime-loaded callback or package. |
| `runtime dependency` | Exact required relation from one explicitly requested extension profile to another explicitly requested profile and contract major. |
| `capability` | Additive advertised behavior not required by the profile's baseline contract major. |
| `contribution` | Typed declaration that lets a claimed profile participate in one shared owner-controlled integration point. |
| `extension resource` | Durable resource owned by a named extension profile and not automatically represented by a Core record envelope. |
| `extension workspace` | Top-level incident workbook workspace identified by `extension_profile_id` and `workspace_key`, distinct from a Base tab, system view, saved view, or `view_schema`. |
| `contract major` | Positive integer governing public caller compatibility for one extension profile. |
| `document version` | Repository document revision using the exact SemVer subset in §14; not a public runtime compatibility field. |
| `state schema version` | Positive integer governing interpretation of extension-owned durable state. |
| `migration lineage` | Stable profile-scoped identity that prevents state from one incompatible migration family from being interpreted by another family. |
| `state-presence declaration` | Declarative shared-owner contract that identifies authoritative state families whose presence proves that profile state exists. |
| `migration ledger entry` | Durable proof that one immutable consecutive migration definition committed. |
| `job commit proof` | Durable proof, committed with the authoritative effect, that binds one job to its exact original terminal success. |
| `startup finding` | Closed secret-safe diagnostic item with one canonical path, reason code, exact generic message, and reason-specific details object. |
| `strict producer schema` | Current wire or artifact schema whose producer emits exactly its declared members. |
| `compatible consumer decoder` | Named decoder that validates known required members and safely ignores declared classes of unknown additive data. |
| `resolved claim set` | Canonical sorted set of profiles admitted as claimed for the running process. |
| `retirement` | Core 00 transition that makes a recognized profile unclaimable while preserving its reserved identity and retained state. |

**EXT-REQ-021**
Identifiers defined by this NLSpec MUST satisfy Table 4-B. Owner-defined identifiers MAY use a narrower grammar but MUST NOT exceed the common bound. Omission behavior: when an owner defines no narrower grammar, Table 4-B is the complete grammar.

Profiles: base
Verified by: EXT-AC-004, EXT-AC-021, EXT-AC-040, EXT-AC-077

**Table 4-B. Identifier grammar and bounds**

| Identifier | Required grammar and bound |
| --- | --- |
| `profile_id` | ASCII; `^[a-z][a-z0-9_]{0,63}$`. |
| `owner_id` | ASCII; `^[a-z][a-z0-9_]{0,63}$`. |
| `workspace_key` | ASCII; `^[a-z][a-z0-9_]{0,63}$`. |
| Profile-local key | ASCII; `^[a-z][a-z0-9_]{0,63}$`. |
| `capability_id` | `<profile_id>.<local_key>`; maximum 129 ASCII bytes. |
| `contribution_id` | `<profile_id>.<local_key>`; maximum 129 ASCII bytes. |
| `owner_fragment_id` | `<owner_id>.<local_key>`; maximum 129 ASCII bytes. |
| `migration_lineage_id` | `<profile_id>.<local_key>`; maximum 129 ASCII bytes. |
| `migration_id` | `<profile_id>.<local_key>`; maximum 129 ASCII bytes. |
| `worker_kind` | `<profile_id>.<local_key>`; maximum 129 ASCII bytes. |
| `job_kind` | `<profile_id>.<local_key>`; maximum 129 ASCII bytes. |
| `panel_key` | `<profile_id>.<local_key>`; maximum 129 ASCII bytes. |
| `entry_key` | `<profile_id>.<local_key>`; maximum 129 ASCII bytes. |
| `target_kind` | `<profile_id>.<local_key>` unless an already adopted owner fragment declares one exact legacy token; maximum 129 ASCII bytes. |
| `resource_ref_kind` | Exact Core 01 §3.3.9.1 registered kind, or qualified `<profile_id>.<local_key>` contribution admitted by that owner; maximum 129 ASCII bytes. This admits owner-registered identities, not compatibility aliases. |
| `participant_id` | `<profile_id>.<local_key>`; maximum 129 ASCII bytes. |
| Extension resource kind | `<profile_id>.<local_key>` unless an already adopted owner fragment declares one exact legacy token; maximum 129 ASCII bytes. |
| `final_commit_id` | Exact EXT-REQ-233 safe identifier; deployment-unique. |
| `contract_major` | JSON integer in `1..2147483647`. |
| State schema version | JSON integer in `1..2147483647`. |
| Claim key | Exactly `<profile_id>.claimed`. |
| Configuration namespace | The exact `configuration_namespace` declared by the current profile configuration contract under EXT-REQ-207; it is distinct from the profile ID and claim key. |
| Fully qualified profile configuration key | `<profile_id>` followed by one or more `.`-separated segments; each segment matches `[a-z][a-z0-9_]{0,63}`; maximum 256 ASCII bytes. |

| Public schema ID | ASCII `1..160` bytes matching `[A-Za-z0-9][A-Za-z0-9_.-]{0,159}`. |
| Owner-defined extension resource ID | Non-empty UTF-8 `1..256` bytes; the named owner MUST define a narrower exact scalar contract. |
| SHA-256 digest string | Exactly 64 lowercase ASCII hexadecimal characters. |

**EXT-REQ-175**
Every schema ID, algorithm ID, and artifact ID imported by an Extensions machine input MUST identify an actual versioned typed contract or executable resolver. Resolution MUST validate identity, expected kind, uniqueness, containment where a path is involved, regular-file status, symlink rejection, and declared resource limits before product assertions execute. A document path, Markdown anchor, heading, byte range, requirement ID, or display label is not a machine contract identity.

Profiles: base
Verified by: typed-identity, containment, symlink, and resource-limit tests

**EXT-REQ-022**
Visible labels, icons, path strings other than declared route identities, package names, module names, database object names, React component names, row positions, array positions, and display order MUST NOT be used as profile, capability, contribution, workspace, migration, manifest, worker, job, or extension-resource identity.

Profiles: base
Verified by: EXT-AC-040, EXT-AC-059

**EXT-REQ-023**
A capability MUST be owned by exactly one profile, MUST use that profile's prefix, and MUST represent additive behavior whose availability can be determined from discovery. Behavior required by the profile's current contract major MUST NOT be redundantly advertised as a capability.

Profiles: base
Verified by: EXT-AC-017, EXT-AC-024, EXT-AC-029

# 5. Owner inputs and derived-artifact boundary

**EXT-REQ-024**
The canonical descriptor for one profile MUST be derived only from validated `cartulary.extension_owner_fragment.v3` objects joined through `cartulary.extension_owner_input_registry.v2`. A missing required owner fact is a registry error. The generator MUST NOT infer it from prose, code, routes, configuration, database schema, package structure, generated output, or runtime behavior.

Profiles: base
Verified by: EXT-AC-003, EXT-AC-005, EXT-AC-006, EXT-AC-072, EXT-AC-076

**Table 5-A. Sole machine-fact owner allocation**

| Fact kind or family | Sole owner-fragment producer | Supporting owner interaction |
| --- | --- | --- |
| `recognized_profile`, `runtime_dependency` | Core 00 | Other owners consume the exact identity and dependency result. |
| `route_family`, `workspace`, `public_schema` | Core 01 | Core 03 and named profile owners define behavior behind the registered identities but emit no duplicate fact. |
| `claim_configuration` | Core 04 | Named profile owners define their namespace-local value schemas but emit no duplicate claim fact. |
| `capability`, `state_ownership`, `migration_definition`, `worker_kind`, `job_kind`, `admission_validation`, `egress`, `portability`, `snapshot_reporting`, `contribution` | Named profile owner contract, including an explicit Core section when Core is that profile's owner | Shared owners admit only the typed interface and MUST NOT emit a duplicate fact. |

**EXT-REQ-025**
A profile owner contract MUST be either an adopted standalone NLSpec or an explicit adopted Core section. The Extensions Subsystem MUST NOT require a standalone document when Core already owns the profile-specific behavior completely.

Each owner that contributes descriptor facts MUST publish one or more typed owner fragments listed explicitly by the authored Extensions input catalog. The catalog entry, schema validation, and owner allocation adopt the fragment as an executable projection; documentation paths or bytes play no role.

Profiles: base
Verified by: EXT-AC-006, EXT-AC-073, EXT-AC-076

**EXT-REQ-176**
`cartulary.extension_owner_fragment.v3` MUST be a closed canonical object containing exactly `schema_id`, `owner_fragment_id`, `owner_id`, and `facts[]`. An owner fragment contains only typed operational facts allocated by Table 5-A. Every fact contains `fact_kind`, `profile_id`, and its variant-specific executable members. Requirement identifiers, acceptance identifiers, owner-document fields, document digests, owner locators, conformance declarations, and static status claims are forbidden.

The typed `admission_validation` fact carries `preflight_algorithmid` and
`post_migration_algorithmid` as exact nullable algorithm identities, alongside
`schema_id` and `dependency_probes`. Its descriptor projection retains those
identities. The implementation binding projects them to
`preflight_algorithm_id` and `post_migration_algorithm_id`; a non-null identity
MUST resolve to a statically packaged implementation. References in the logical
admission procedure identify these same algorithms; generators MUST NOT look
for prohibited owner locators in typed fragments or silently turn an algorithm
identity into `null`.

The authored `cartulary.extension_authored_input_catalog.v3` is the complete input allowlist. It MUST enumerate every owner fragment and supporting typed contract by normalized repository-relative JSON path, schema ID, owner ID, and operational artifact class. Directory scanning, filename inference, documentation parsing, and generated-output discovery MUST NOT add an input. Catalog paths MUST remain contained beneath `contracts/extensions`, reject traversal, absolute paths, backslashes, symlinks, non-regular files, duplicates, missing files, and unlisted JSON files.

`cartulary.extension_owner_input_registry.v2` MUST contain exactly `schema_id`, one complete dependency snapshot, and the canonical sorted owner-fragment set. It MUST reject duplicate fragment identities, duplicate fact identities, unrecognized profiles, invalid owner allocation, and missing per-profile scalar facts before descriptor generation. The same authored inputs MUST produce byte-identical registry bytes.

Profiles: base
Verified by: owner-input shape, catalog containment, fact-closure, and deterministic-generation tests

**EXT-REQ-177**
Owner-input normalization MUST operate only on structurally admitted typed
owner fragments and facts. It MUST preserve every declared scalar and fact;
it MUST NOT trim, case-fold, Unicode-normalize, infer, repair, coalesce or
discard values or duplicate declarations.

For each fragment, sort facts by the tuple `(profile_id, fact_kind,
canonical_identity_bytes, canonical_fact_bytes)`, comparing each component
lexicographically as unsigned UTF-8 bytes. The identity bytes are defined by
EXT-REQ-205. The final component is the complete admitted fact serialized
under `extension_registry_canonical_json_v1`; it deterministically orders
different values with the same logical identity. Byte-identical duplicate
facts remain separate entries. Their relative order is immaterial because
their values and diagnostic identities are equal.

After fact normalization, sort fragments by `(owner_id, owner_fragment_id,
canonical_fragment_bytes)` using the same byte comparison. The final
component is the entire fragment with its normalized fact array, serialized
under `extension_registry_canonical_json_v1`. Preserve duplicate fragments
for collision classification. A fragment's declared identity MUST satisfy
its owner-fragment scalar contract before it can supply a diagnostic ref.

Authored input order MUST NOT affect normalized bytes or diagnostic indices.
Published owner-input registries MUST already have this canonical order;
runtime admission MUST verify it using the same rules and MUST NOT silently
reorder a noncanonical package into an admitted one. Unknown-profile findings
use the normalized zero-based fragment/fact positions assigned here. Neither
normalization nor a computed fact identity establishes recognized-profile,
owner-allocation or executable-contract admission.

Profiles: base
Verified by: EXT-AC-004, EXT-AC-005, EXT-AC-021, EXT-AC-076

**EXT-REQ-205**
Current logical owner-fact identity is the closed object
`cartulary.extension_owner_fact_identity.v2` containing exactly `schema_id`,
`profile_id`, `fact_kind` and `identity`. `schema_id` MUST be exactly that v2
identifier. `profile_id` and `fact_kind` MUST be the unchanged values of the
structurally admitted fact. `identity` MUST be the closed object assigned
by Table 5-B below, with every named member required and no other member.
Values MUST satisfy their existing owner scalars; an unknown fact variant
has no identity and MUST be rejected, never mapped to an empty identity.

Serialize the entire object under `extension_registry_canonical_json_v1`:
UTF-8 key ordering, exact integer rules, no BOM and exactly one final LF.
`identity_sha256` MUST be the lowercase SHA-256 of those exact bytes,
including LF, with no additional prefix, separator or length framing.
The schema member supplies the version/domain binding. A fallback
`owner_fact_identity` collision token is exactly
`<fact_kind>:sha256:<identity_sha256>`.

The identity excludes fragment identity, source path, owner-document data,
complete fact values and physical storage names. These fields cannot make
duplicate logical declarations distinct. A narrower Table 13-A collision
suppresses the fallback for those declarations. Missing/unknown owner-input
failures retain EXT-REQ-185's separate safe references and formatters; they
MUST NOT expose an offending value or its derived identity hash.

Only identity v2 is current. Identity v1 is unsupported and absent from
current definitions and consumers. This transient definition adds no stored
state migration, historical reader, digest replacement or automatic deletion.

Profiles: base
Verified by: EXT-AC-021, EXT-AC-076, EXT-AC-079

**Table 5-B. Logical owner-fact identity members**

| `fact_kind` | Exact `identity` members | Value source |
| --- | --- | --- |
| `recognized_profile`, `claim_configuration`, `state_ownership`, `admission_validation`, `egress`, `portability`, `snapshot_reporting` | None: exactly `{}` | The outer profile/kind identifies each scalar fact. |
| `runtime_dependency` | `dependency_profile_id` | Same-named fact member. |
| `route_family` | `route_family` | Same-named fact member. |
| `workspace` | `workspace_key` | Same-named fact member. |
| `public_schema` | `public_schema_id` | Same-named fact member. |
| `contribution` | `contribution_id` | `contribution.contribution_id`. |
| `migration_definition` | `migration_id` | `migration_definition.migration_id`. |
| `migration_ledger_definition` | `migration_id` | `migration_ledger_definition.migration_id`. |
| `worker_kind` | `worker_kind` | Same-named fact member. |
| `job_kind` | `job_kind` | `job_kind_contract.job_kind`. |

**EXT-REQ-026**
The descriptor and registry generator MUST consume only explicit normalized owner facts from `cartulary.extension_owner_input_registry.v2`. Repository search results, Markdown tables, headings, prose, implementation package discovery, route enumeration from a running server, database introspection, generated contract scanning, and source-code reflection MAY be used as drift evidence but MUST NOT create, alter, default, or select a missing owner fact. Omission behavior: when these secondary checks are not used, owner-derived generation behavior is unchanged.

Profiles: base
Verified by: EXT-AC-005, EXT-AC-072, EXT-AC-076

**EXT-REQ-027**
Any typed fact required by a descriptor, dependency, state-version declaration, portability declaration, egress declaration, contribution declaration, or adoption gate that is absent, unresolved, or internally inconsistent MUST block generation or runtime admission according to the owning gate.

Profiles: base
Verified by: EXT-AC-073, EXT-AC-075, EXT-AC-095

# 6. Recognition and adoption

**EXT-REQ-028**
Core 00 MUST be the only owner that can add, remove, recognize, make claimable, make unclaimable, or assign the current contract major of an extension profile. A packaged implementation, owner fragment, descriptor, route, configuration key, database table, or generated artifact MUST NOT create recognition or claimability.

Profiles: base
Verified by: EXT-AC-003, EXT-AC-005, EXT-AC-014

**EXT-REQ-029**
A recognized profile MUST have exactly one Core 00 `recognized_profile` owner fact. A claimable profile MUST additionally have:

- one non-null current `contract_major`;
- one adopted primary owner contract;
- a complete adopted owner-fragment set;
- an exact dependency-snapshot match;
- one generated valid canonical descriptor;
- one matching registry-integrity entry;
- one packaged implementation binding in every build that permits the profile to be claimed;


- one complete profile configuration contract, even when it declares zero profile-local keys;
- one current job-kind contract per declared job kind and one current participant specialization contract per typed contribution;
- closed state-presence, physical-state binding, migration, final-state validation, worker, job, portability, reporting, egress, contribution, client-support, behavioral verification routes as applicable.

Profiles: base
Verified by: EXT-AC-006, EXT-AC-010, EXT-AC-073, EXT-AC-076, EXT-AC-080, EXT-AC-081, EXT-AC-095

**EXT-REQ-030**
A recognized unclaimable profile MUST remain present in the canonical registry and public discovery. Its claim key MUST be omitted or false. A true claim request MUST fail before readiness with `extension_profile_not_claimable`.

Profiles: base
Verified by: EXT-AC-009, EXT-AC-014, EXT-AC-024

**EXT-REQ-031**
Removing a recognized profile or changing its stable `profile_id` is a breaking Base Profile change because it changes discovery and reserved dispatch. Such a change requires a new Core 00 revision that changes the current Base Profile discovery contract and MUST NOT be performed through a profile document patch.

Profiles: base
Verified by: EXT-AC-003, EXT-AC-072

**EXT-REQ-032**
At coordinated adoption, normalized owner inputs MUST resolve to the current-profile baselines in Tables 6-A and 6-B. These tables are human-readable summaries of the adopted owner contracts; humans review their fidelity to those contracts and the authored typed owner fragments. They are not executable inputs or a second registry. Generation MUST reject inconsistencies among its authored machine inputs and MUST NOT read, stat, hash, generate, or parity-check Markdown.

Profiles: base
Verified by: EXT-AC-003, EXT-AC-004, EXT-AC-011, EXT-AC-016, EXT-AC-024, EXT-AC-035, EXT-AC-064, EXT-AC-065, EXT-AC-067, EXT-AC-068, EXT-AC-072, EXT-AC-076

**Table 6-A. Current-profile adoption baseline**

| `profile_id` | Claimable | Major | Claim key | Reserved route families | Workspace keys | Required runtime dependency |
| --- | ---: | ---: | --- | --- | --- | --- |
| `enterprise_authentication` | `true` | `1` | `enterprise_authentication.claimed` | `/api/v1/auth/oidc`; `/api/v1/auth/providers`; `/api/v1/auth/saml`; `/api/v1/users/{user_id}/auth-bindings` | `[]` | none |
| `import` | `true` | `1` | `import.claimed` | `/api/v1/import-sessions`; `/api/v1/incidents/{incident_id}/committed-sources` | `[]` | none |
| `incident_portability` | `true` | `1` | `incident_portability.claimed` | `/api/v1/incident-bundles` | `[]` | none |
| `network_flow_activity` | `true` | `11` | `network_flow_activity.claimed` | `/api/v1/incidents/{incident_id}/network-flow` | `["network_analysis"]` | `import`, major `1` |
| `outbound_messaging` | `true` | `1` | `outbound_messaging.claimed` | `/api/v1/incidents/{incident_id}/outbound-messages` | `[]` | none |
| `reference_pack` | `true` | `4` | `reference_pack.claimed` | `/api/v1/reference-packs` | `[]` | none |
| `snapshot_reporting` | `true` | `3` | `snapshot_reporting.claimed` | `/api/v1/incidents/{incident_id}/releases`; `/api/v1/incidents/{incident_id}/report-compositions`; `/api/v1/incidents/{incident_id}/retained-report-artifacts`; `/api/v1/releases`; `/api/v1/snapshots` | `["report_builder"]` | none |

**Table 6-B. Current-profile descriptor classifications**

| `profile_id` | `state_ownership` | `egress_mode` | `incident_portability_mode` | `snapshot_reporting_mode` |
| --- | --- | --- | --- | --- |
| `enterprise_authentication` | `core_managed` | `owner_declared` | `no_authoritative_incident_state` | `no_participation` |
| `import` | `core_managed` | `none` | `no_authoritative_incident_state` | `no_participation` |
| `incident_portability` | `core_managed` | `none` | `no_authoritative_incident_state` | `no_participation` |
| `network_flow_activity` | `extension_versioned`, current `7`, minimum `7`, lineage `network_flow_activity.state_v1`, `empty_state_policy=allowed`, initialization `empty` | `none` | `participant` | `participant` |
| `outbound_messaging` | `core_managed` | `owner_declared` | `no_authoritative_incident_state` | `no_participation` |
| `reference_pack` | `core_managed` | `owner_declared` | `no_authoritative_incident_state` | `no_participation` |
| `snapshot_reporting` | `core_managed` | `none` | `no_authoritative_incident_state` | `participant` |

**EXT-REQ-033**
At coordinated adoption, every current profile's `capability_ids[]` and `prestage_config_keys[]` MUST be empty. A later additive capability or pre-stageable configuration key requires an owner contract, owner-fragment revision, descriptor revision, observable behavioral coverage through current verification routing, and public discovery or configuration support before emission is permitted.

Profiles: base
Verified by: EXT-AC-017, EXT-AC-024, EXT-AC-029

# 7. Extension-profile descriptor

**EXT-REQ-034**
For each recognized profile, the generator MUST construct exactly one in-memory descriptor source and exactly one canonical descriptor conforming to `cartulary.extension_profile_descriptor.v3`. The source exists only to make omission materialization explicit and is not written, persisted, or hashed. The canonical descriptor is the only descriptor admitted into the registry.

Profiles: base
Verified by: EXT-AC-005, EXT-AC-008, EXT-AC-009, EXT-AC-078, EXT-AC-101

**Table 7-A. `cartulary.extension_profile_descriptor_source.v1`**

| Member | Type | Source requiredness | Omission or constraint |
| --- | --- | --- | --- |
| `schema_id` | String | Required | Exactly `cartulary.extension_profile_descriptor_source.v1`. |
| `profile_id` | String | Required | Table 4-B; exact Core 00 identity. |
| `claimable` | Boolean | Required | Exact Core 00 value. |
| `contract_major` | Integer or `null` | Required | Non-null when `claimable=true`; exact Core 00 value. |
| `owner_id` | String | Required | Exact `primary_owner_id` from the recognized-profile fact. |
| `claim_config_key` | String | Required | Exactly `<profile_id>.claimed`; generated, not independently authored. |
| `route_families[]` | Array of strings | Optional | Omission materializes `[]`. |
| `workspace_keys[]` | Array of strings | Optional | Omission materializes `[]`. |
| `capability_ids[]` | Array of strings | Optional | Omission materializes `[]`. |
| `runtime_dependencies[]` | Array of dependency objects | Optional | Omission materializes `[]`. |
| `contributions[]` | Array of contribution declarations | Optional | Omission materializes `[]`. |
| `public_schema_ids[]` | Array of strings | Optional | Omission materializes `[]`. |
| `prestage_config_keys[]` | Array of strings | Optional | Omission materializes `[]`. |
| `state_ownership` | Closed object | Required | One variant from Table 7-C. |
| `admission_validation` | Closed object | Required | One canonical `cartulary.extension_admission_validation.v1` object. |
| `egress_mode` | String | Optional | Omission materializes `none`. |
| `incident_portability_mode` | String | Required | One token from Table 7-D. |
| `snapshot_reporting_mode` | String | Required | One token from Table 7-E. |


Explicit JSON `null` is invalid for every optional source member. No required source member has an omission default.

**EXT-REQ-178**
`materialize_extension_descriptor_v1` MUST execute:

1. validate that the decoded source value is an object and contains no duplicate or unknown member;
2. validate every present member's JSON type category;
3. materialize every Table 7-A omission default;
4. replace `schema_id` with `cartulary.extension_profile_descriptor.v3`;
5. validate every scalar, collection, variant, limit, and cross-field invariant;
6. sort every set-like array under Table 7-F;
7. emit one closed canonical descriptor containing every Table 7-B member exactly once.

The algorithm identifier retains `v1` because its materialization steps and omission
semantics are unchanged. Its output schema is exclusively
`cartulary.extension_profile_descriptor.v3`; the algorithm identifier MUST NOT be used
to infer or accept a v1 descriptor.

Default materialization MUST occur before canonical serialization, descriptor digest calculation, collision detection, or registry construction. Explicit `null` MUST never invoke a default.

Each descriptor scalar MUST have exactly one source fact allocated by Table 5-A, and each descriptor set member MUST have exactly one normalized source fact. `recognized_profile.primary_owner_id` is the sole source of the descriptor's primary owner. Generation MUST reject a missing scalar source, multiple scalar sources, duplicate set members even when their values agree, and any attempt to infer a descriptor fact from source code, package imports, routes, configuration behavior, filenames, tests, or prose. The materializer may apply only the explicit Table 7-A defaults; it MUST NOT use a default to hide an absent required owner fact.

Profiles: base
Verified by: EXT-AC-078, EXT-AC-146

**EXT-REQ-209**
A descriptor-source instance is an ephemeral derivation intermediate with no canonical bytes and no digest. It MUST NOT be written to the repository, packaged output, runtime storage, logs, telemetry, evidence, or drift inputs. Runtime code MUST NOT read it. Default-valued source members MAY be omitted only until descriptor materialization executes; every canonical descriptor member is required afterward.

Profiles: base
Verified by: EXT-AC-101

**Table 7-B. `cartulary.extension_profile_descriptor.v3`**

| Member | Type | Canonical rule |
| --- | --- | --- |
| `schema_id` | String | Required; exactly `cartulary.extension_profile_descriptor.v3`. |
| `profile_id` | String | Required; Table 4-B. |
| `claimable` | Boolean | Required. |
| `contract_major` | Integer or `null` | Required; conditional nullability in EXT-REQ-039 and EXT-REQ-040. |
| `owner_id` | String | Required; exact `primary_owner_id` from the recognized-profile fact. |
| `claim_config_key` | String | Required; exactly `<profile_id>.claimed`. |
| `route_families[]` | Array | Required; Table 7-F. |
| `workspace_keys[]` | Array | Required; Table 7-F. |
| `capability_ids[]` | Array | Required; Table 7-F. |
| `runtime_dependencies[]` | Array | Required; Table 7-F. |
| `contributions[]` | Array | Required; Table 7-F. |
| `public_schema_ids[]` | Array | Required; Table 7-F. |
| `prestage_config_keys[]` | Array | Required; Table 7-F. |
| `state_ownership` | Closed object | Required; one Table 7-C variant. |
| `admission_validation` | Closed object | Required; one canonical `cartulary.extension_admission_validation.v1` object. |
| `egress_mode` | String | Required; exactly `none` or `owner_declared`. |
| `incident_portability_mode` | String | Required; one Table 7-D token. |
| `snapshot_reporting_mode` | String | Required; one Table 7-E token. |


**EXT-REQ-035**
A descriptor source or canonical descriptor MUST NOT contain secrets, resolved secret values, deployment-specific claim state, incident data, live resource counts, database table or column names, object-store keys, absolute filesystem paths, Go package names, React component names, executable callbacks, middleware, SQL, display-state caches, visible labels used as identity, remotely loadable code or asset locations, runtime timestamps, hostnames, process IDs, or build-directory names.

Profiles: base
Verified by: EXT-AC-008, EXT-AC-030, EXT-AC-069

**Table 7-C. `state_ownership` variants**

| `kind` | Exact members | Required meaning |
| --- | --- | --- |
| `none` | `kind` | The profile owns no durable state. |
| `core_managed` | `kind` | Durable state is owned and semantically versioned entirely by existing Core owners. |
| `extension_versioned` | `kind`, `current_state_version`, `minimum_migratable_state_version`, `migration_lineage_id`, `empty_state_policy`, `state_presence_schema_id`, `initialization_schema_id`, `initialization_definition_sha256`, `final_state_validation_algorithm_id` | The profile owns durable state under §21. |

For `extension_versioned`:

- `1 <= minimum_migratable_state_version <= current_state_version <= 2147483647`;
- `migration_lineage_id` MUST satisfy Table 4-B and use the profile prefix;
- `empty_state_policy` MUST equal `allowed` or `forbidden`; omission and explicit `null` are invalid;
- `state_presence_schema_id` MUST equal `cartulary.extension_state_presence_manifest.v1` and resolve with `profile_id` to the exact packaged presence manifest;
- `initialization_schema_id` MUST equal `cartulary.extension_state_initialization_definition.v1` and resolve with `profile_id` to the exact packaged initialization definition;
- `initialization_definition_sha256` MUST equal the object's `extension_state_initialization_definition_sha256_v1` digest;
- `final_state_validation_algorithm_id` MUST satisfy the public schema-ID scalar contract;
- `final_state_validation_algorithm_id` MUST resolve through the typed owner algorithm registry and implementation binding. No second alias or document locator is admitted.

**Table 7-D. Incident portability modes**

| Token | Required meaning |
| --- | --- |
| `no_authoritative_incident_state` | The profile owns no authoritative incident-scoped state that a bundle must carry. Any detected authoritative state is an owner-integrity failure. |
| `participant` | The profile owner defines versioned logical export and import contracts consumed by Incident Portability. |
| `blocked_when_present` | Incident export fails when the exact declarative blocking-state predicate in the named profile owner evaluates true. |

**Table 7-E. Snapshot and Reporting modes**

| Token | Required meaning |
| --- | --- |
| `no_participation` | Snapshot and Reporting MUST NOT query or include the profile implicitly. The omission is intentional. |
| `participant` | The profile owner defines one typed participant and exact input, empty-state, validation, ordering, limit, error, and output behavior. |

**Table 7-F. Canonical descriptor collection contracts**

| Array | Uniqueness key | Comparator | Count bound | Empty-array meaning |
| --- | --- | --- | ---: | --- |
| `route_families[]` | Exact route-family string | Ascending UTF-8 bytes of the route-family string | `0..16` | No reserved route family. |
| `workspace_keys[]` | Exact workspace key | Ascending UTF-8 bytes of the key | `0..16` | No extension workspace. |
| `capability_ids[]` | Exact capability ID | Ascending UTF-8 bytes of the ID | `0..64` | No advertised additive capability. |
| `runtime_dependencies[]` | Dependency `profile_id` | Dependency profile ID, then `required_contract_major`, ascending | `0..16` | No runtime profile dependency. |
| `contributions[]` | `contribution_id` | Contribution ID, then contribution kind, ascending UTF-8 bytes | `0..64` | No contribution. |
| `public_schema_ids[]` | Exact schema ID | Ascending UTF-8 bytes of the schema ID | `0..128` | No profile-owned public schema. |
| `prestage_config_keys[]` | Exact fully qualified key | Ascending UTF-8 bytes of the key | `0..32` | No profile-local key other than the claim key is valid while inactive. |
| `websocket_invalidation.resource_kinds[]` | Exact resource-kind token | Ascending UTF-8 bytes of the token | `1..64` | Invalid; the contribution MUST be omitted instead. |

One canonical descriptor MUST contain `1..262144` bytes including its final LF. A route-family root MUST contain `1..512` ASCII bytes and at most 32 path segments. Exceeding a descriptor, array, route-byte, or route-segment limit MUST fail with `extension_registry_limit_exceeded`; truncation is forbidden.

**EXT-REQ-036**
A `runtime_dependencies[]` item MUST be a closed object containing exactly:

- `profile_id`;
- `required_contract_major`.

`profile_id` MUST identify another recognized profile. `required_contract_major` MUST be an exact positive integer, not a range.

Profiles: base
Verified by: EXT-AC-016, EXT-AC-018, EXT-AC-019, EXT-AC-083

**EXT-REQ-037**
`prestage_config_keys[]` MUST be derived as the exact sorted set of configuration-contract keys whose `inactive_policy='syntax_only'`. The array MUST NOT be independently authored in an owner fragment, descriptor source, implementation binding, or deployment configuration. Every item MUST be an exact fully qualified key inside the declared configuration namespace, MUST NOT equal the claim key, and MUST resolve to one key row in the digest-bound `cartulary.extension_profile_configuration_contract.v4`. `[]` means no profile-local key other than the claim key is valid while the profile is unclaimed.

Profiles: base
Verified by: EXT-AC-012, EXT-AC-013, EXT-AC-087, EXT-AC-102

**EXT-REQ-038**
A `contributions[]` item MUST conform to one closed variant in §16. `contribution_id` MUST be globally unique and MUST use the owning profile prefix. A contribution declaration MUST describe only typed integration metadata; it MUST NOT carry executable behavior.

Descriptor cross-field validation MUST enforce:

- `route_families[]` equals the set of `http_route_family.route_family` values;
- `workspace_keys[]` equals the set of `incident_workspace.workspace_key` values;
- every `websocket_invalidation.resource_kinds[]` value has exactly one `extension_resource_kind` declaration;
- `incident_portability_mode='participant'` has exactly one `incident_portability_participant`; the other two portability modes have none;
- `snapshot_reporting_mode='participant'` has exactly one `snapshot_reporting_participant`; `no_participation` has none;
- every `extension_versioned` profile MUST provide the physical-state binding and current backup codecs required by EXT-REQ-234 and EXT-REQ-235. No profile backup/restore participant contribution is admitted. Extensions contributes those bindings to Recovery through its existing source-owned contribution;
- every `import_target`, `job_resource_ref_kind`, transaction participant, administration panel, and authentication entry target resolves exactly once in its shared owner registry;
- every contribution whose Table 16-A `binding_requirement` is not `none` appears in the implementation binding under EXT-REQ-182;
- every non-null admission algorithm reference resolves to one statically packaged algorithm whose identifier is declared by the implementation binding;
- `admission_validation.dependency_probes[]` is empty when `egress_mode='none'` and every declared probe is admitted by the exact owner egress contract when `egress_mode='owner_declared'`;
- no implementation binding supplies a contribution, validation algorithm, or dependency probe absent from the descriptor.

Profiles: base
Verified by: EXT-AC-021, EXT-AC-031, EXT-AC-080

**EXT-REQ-039**
A descriptor for `claimable=false` MUST have `contract_major=null`. Every contribution or capability not required solely to reserve identity MUST be absent from its arrays. Reserved route families and workspace identities MAY remain present when Core owners reserve them. Omission behavior: owner identities that are not reserved are emitted as empty arrays.

Profiles: base
Verified by: EXT-AC-009, EXT-AC-024

**EXT-REQ-040**
A descriptor for `claimable=true` MUST have a non-null `contract_major`. A valid implementation binding is not encoded in the descriptor and MUST be verified independently at startup.

Profiles: base
Verified by: EXT-AC-006, EXT-AC-010, EXT-AC-081

# 8. Canonical extension registry

**EXT-REQ-041**
The canonical extension registry MUST conform to `cartulary.extension_profile_registry.v1` and contain exactly:

```json
{
  "schema_id": "cartulary.extension_profile_registry.v1",
  "profiles": []
}
```

`profiles[]` MUST contain exactly one valid canonical descriptor for every Core 00 recognized profile and no other descriptor. It MUST contain `0..256` items and MUST be ordered by ascending UTF-8 bytes of `profile_id`.

Profiles: base
Verified by: EXT-AC-003, EXT-AC-004, EXT-AC-005, EXT-AC-082

**EXT-REQ-042**
`extension_registry_canonical_json_v1` MUST serialize every object explicitly assigned to it using these rules:

1. input values are limited to JSON object, array, string, integer, Boolean, and `null`;
2. duplicate object members are invalid;
3. object members sort by ascending UTF-8 bytes of the exact member name;
4. arrays preserve their contract-defined order;
5. integers serialize in base 10 with no leading plus sign, no leading zero except `0`, no fraction, and no exponent;
6. strings serialize in double quotes; quotation mark and reverse solidus use `\"` and `\\`; U+0008, U+0009, U+000A, U+000C, and U+000D use `\b`, `\t`, `\n`, `\f`, and `\r`; other U+0000 through U+001F scalars use lowercase `\u00xx`; solidus is not escaped; all other Unicode scalar values are emitted as UTF-8;
7. unpaired surrogate values are invalid;
8. no insignificant whitespace is emitted;
9. one canonical file or object byte form is the canonical JSON bytes followed by exactly one LF byte;
10. no BOM or trailing byte after the required LF is emitted or accepted.

`extension_dependency_snapshot_sha256_v1`, `extension_owner_fragment_sha256_v1`, `extension_descriptor_sha256_v1`, `extension_contribution_sha256_v1`, `extension_owner_input_registry_sha256_v1`, `extension_registry_sha256_v1`, `extension_implementation_binding_sha256_v1`, `extension_profile_configuration_contract_sha256_v1`, `extension_base_route_reservation_registry_sha256_v1`, `extension_client_support_registry_sha256_v1`, `client_asset_set_sha256_v1`, `extension_physical_state_binding_sha256_v1`, `extension_state_presence_manifest_sha256_v1`, `extension_state_initialization_definition_sha256_v1`, `extension_backup_binding_codec_sha256_v1`, `extension_job_kind_contract_sha256_v1`, `extension_participant_contract_sha256_v1`, `extension_validation_condition_registry_sha256_v1`, and `extension_registry_integrity_sha256_v1` are the lowercase SHA-256 hexadecimal digests of their respective canonical byte forms. No other digest input or newline convention is conformant for those identifiers.

This algorithm is a Cartulary-specific canonicalization algorithm. It MUST NOT be labeled or treated as another JSON canonicalization standard.

Profiles: base
Verified by: EXT-AC-004, EXT-AC-007, EXT-AC-079

**EXT-REQ-043**
`derive_extension_registry_v1` MUST execute these steps in order:

1. load and validate the canonical `cartulary.extension_owner_input_registry.v2` bytes and digest;
2. require exactly one normalized `recognized_profile` fact per recognized profile;
3. join every other owner fact by exact `profile_id` and fact identity key;
4. reject a recognized profile missing a required fact;
5. reject any fact naming an unrecognized profile;
6. derive `claim_config_key` as `<profile_id>.claimed` and reject owner drift;
7. construct one `cartulary.extension_profile_descriptor_source.v1` object per recognized profile;
8. execute `materialize_extension_descriptor_v1`;
9. validate every canonical descriptor scalar, collection, variant, bound, locator, and cross-field invariant;
10. calculate every `extension_descriptor_sha256_v1` digest;
11. sort descriptors by ascending UTF-8 bytes of `profile_id`;
12. execute `validate_extension_registry_collisions_v1` from §13;
13. serialize `cartulary.extension_profile_registry.v1` under `extension_registry_canonical_json_v1`;
14. enforce the registry byte limit;
15. return the canonical bytes, normalized in-memory registry, owner-input digest, and descriptor digests.

The canonical registry MUST contain `1..67108864` bytes including its final LF.

Profiles: base
Verified by: EXT-AC-004, EXT-AC-005, EXT-AC-021, EXT-AC-072, EXT-AC-076, EXT-AC-079

**EXT-REQ-044**
The same dependency snapshot, owner-fragment bytes, schemas, algorithms, and generator source bytes MUST produce byte-identical owner-input, descriptor, registry, and integrity bytes. A generated artifact governed by this section MUST NOT contain a generated timestamp, hostname, absolute checkout path, branch name, build directory, process ID, random value, file modification time, environment-dependent separator, or unordered map iteration output.

Profiles: base
Verified by: EXT-AC-004, EXT-AC-079

**EXT-REQ-179**
Coordinated generation MUST emit one closed `cartulary.extension_registry_integrity.v2` object containing exactly the members in Table 8-A.

Profiles: base
Verified by: EXT-AC-079, EXT-AC-136

**Table 8-A. `cartulary.extension_registry_integrity.v2`**

| Member | Required rule |
| --- | --- |
| `schema_id` | Exactly `cartulary.extension_registry_integrity.v2`. |
| `canonicalization_algorithm_id` | Exactly `extension_registry_canonical_json_v1`. |
| `dependency_snapshot_sha256` | Canonical dependency-snapshot digest. |
| `owner_input_registry_sha256` | `extension_owner_input_registry_sha256_v1`. |
| `registry_schema_id` | Exactly `cartulary.extension_profile_registry.v1`. |
| `registry_sha256` | Exact `extension_registry_sha256_v1` digest. |
| `descriptor_digests[]` | One closed `{profile_id, descriptor_sha256}` object per recognized profile. |

| `owner_fragment_digests[]` | One closed `{owner_fragment_id, owner_fragment_sha256}` object per owner fragment. |
| `implementation_binding_digests[]` | One closed `{profile_id, binding_sha256}` object per packaged binding. |
| `supporting_contract_artifact_digests[]` | One closed `{artifact_id, schema_id, artifact_sha256}` object per packaged static extension contract artifact not represented by another digest member. |
| `generator_id` | Stable ASCII `1..160` byte identifier. |
| `generator_sources[]` | `1..1024` closed `{source_ref, source_sha256}` objects covering every byte-affecting repo-control generator input not already represented by another digest in this object. |
| `generated_schema_digests[]` | One closed `{schema_id, schema_sha256}` object for every generated runtime schema used to validate or emit the dependency snapshot, owner inputs, descriptors, registry, integrity object, bindings, admission-validation contracts, state contracts, or proof contracts. Harness schemas are excluded. |

Each `generator_sources[]` item MUST contain exactly `source_ref` and `source_sha256`. `source_ref` MUST be a normalized repository-relative POSIX path of `1..512` UTF-8 bytes; it MUST reject an absolute path, backslash, NUL, empty segment, `.` segment, `..` segment, symlink, non-regular file, or path outside the repository root. `source_sha256` MUST be the lowercase SHA-256 digest of the exact regular-file bytes. The array MUST include every generator source file, template, schema attachment, static mapping, and lock or manifest file whose bytes the generator reads and whose effect is not already bound by `dependency_snapshot_sha256`, `owner_input_registry_sha256`, an owner-fragment digest, a descriptor digest, an implementation-binding digest, or `generated_schema_digests[]`. A generator MUST NOT read an undeclared byte-affecting repo-control file, network resource, clock, random source, host setting, or environment value.

Each `supporting_contract_artifact_digests[]` item MUST contain exactly `artifact_id`, `schema_id`, and `artifact_sha256`. It MUST include every profile configuration contract, Base route-reservation registry, client support registry, client asset-set manifest, physical-state binding, state-presence manifest, state-initialization definition, backup-binding codec, job-kind contract, participant specialization contract, and validation-condition registry required by the recognized profile set. It MUST NOT contain a deployment-generated profile configuration view, runtime state, Harness routing input, owner result, retained result, or other run evidence. Duplicate artifact IDs are invalid.

Each `generated_schema_digests[]` item MUST contain exactly `schema_id` and `schema_sha256`. The schema artifact MUST be a closed canonical JSON object serialized under `extension_registry_canonical_json_v1`; `schema_sha256` MUST be the lowercase SHA-256 digest of that canonical byte form. Duplicate schema IDs are invalid. Each array MUST reject duplicates and sort by its first identity member, then digest, using ascending UTF-8 bytes. `supporting_contract_artifact_digests[]` MUST sort by `artifact_id`, then `schema_id`, then digest; `generator_sources[]` MUST sort by `source_ref`, then `source_sha256`; `generated_schema_digests[]` MUST sort by `schema_id`, then `schema_sha256`. The integrity object MUST contain `1..8388608` bytes including its final LF. It MUST contain no timestamp or environment-dependent path.

Generation and drift verification MUST resolve every `generator_sources[]` path inside the repository root and verify its exact regular-file bytes against `source_sha256`. The build MUST package exactly one canonical dependency snapshot, owner-input registry, canonical extension registry, registry-integrity object, set of implementation bindings, and every canonical runtime supporting artifact named by the integrity object. The build MUST bind the expected `extension_registry_integrity_sha256_v1` digest into the application executable or another packaged application artifact whose bytes cannot be changed independently of that executable. The embedding mechanism is not prescribed; the expected digest's immutability and runtime comparison are required.

**EXT-REQ-180**
Before claim resolution, runtime admission MUST:

1. enforce the byte ceiling for every packaged extension contract artifact before unbounded allocation;
2. reject an absent artifact, invalid UTF-8, BOM, invalid JSON, duplicate member, unknown member, wrong type, missing member, explicit invalid `null`, noncanonical object-member order, noncanonical integer, missing final LF, extra LF, or any trailing byte;
3. decode and validate the dependency snapshot, owner-input registry, canonical registry, registry-integrity object, and every implementation binding;
4. reserialize each object and require byte identity with its packaged bytes;
5. verify the build-bound integrity-object digest;
6. verify the dependency-snapshot, owner-input, owner-fragment, descriptor, registry, binding, supporting-contract-artifact, and schema digest and exact packaged identity set;
7. require no extra or missing recognized profile, descriptor, owner fragment, binding digest, supporting contract artifact, or generated-schema digest entry;
8. execute all registry cross-field and collision validation;
9. fail before claim-key processing, listener startup, worker startup, state mutation, or external egress on any discrepancy.

Semantically equivalent but noncanonical JSON MUST fail. Runtime MUST NOT silently recanonicalize packaged bytes and continue. Runtime MUST validate each `generator_sources[]` row structurally, including its path grammar and digest grammar, but MUST NOT resolve the path, require the source bytes, or require a repository checkout. Generator sources are generation and drift provenance inputs, not runtime dependencies.

A generated or built artifact set is stale if any imported schema, algorithm, or artifact ID, owner-fragment digest, dependency-snapshot digest, owner-input digest, descriptor digest, registry digest, binding digest, supporting-contract-artifact identity or digest, generator source set or digest, generated schema ID or digest, or build-bound integrity digest differs from the generation inputs. Runtime staleness is determined only from packaged artifact bytes, their exact packaged identity sets and digests, and the embedded root integrity-object digest.

Every failure in this requirement MUST use `extension_registry_invalid`, except a declared byte or count ceiling uses `extension_registry_limit_exceeded`.

Profiles: base
Verified by: EXT-AC-005, EXT-AC-079, EXT-AC-136

**EXT-REQ-045**
The runtime MUST complete EXT-REQ-180 before evaluating claim keys. A missing, malformed, stale, extra, noncanonical, unmatched, or internally inconsistent registry artifact MUST prevent readiness.

Profiles: base
Verified by: EXT-AC-005, EXT-AC-013, EXT-AC-079

**EXT-REQ-046**
A generated dependency snapshot, owner-input registry, descriptor, registry, integrity object, schema, or runtime registry MUST NOT be hand-edited. A source-control change that modifies generated bytes without the corresponding owner-input or generator change and successful regeneration MUST fail drift validation.

Profiles: base
Verified by: EXT-AC-004, EXT-AC-072, EXT-AC-076

The required canonicalization golden set MUST cover, at minimum, non-ASCII member names, escape forms, empty objects, empty arrays, `null`, minimum and maximum admitted integers, invalid surrogate input, BOM, missing LF, extra LF, duplicate members, and noncanonical member ordering. Every supported implementation language MUST produce the same expected bytes for every valid vector and the same accept/reject classification for every invalid vector.

# 9. Claim configuration and runtime state

**EXT-REQ-047**
Core 04 MUST adopt one generic claim key for every recognized profile. The key MUST be exactly `<profile_id>.claimed`, have Boolean type, default to `false` when omitted, and reject explicit `null` and every non-Boolean value.

Profiles: base
Verified by: EXT-AC-005, EXT-AC-011, EXT-AC-012

**EXT-REQ-048**
A claim-key value of `true` is a claim request. It MUST NOT be reported as `claimed=true` until every admission stage in §10 succeeds. A claim-key value of `false` or omission means inactive.

Profiles: base
Verified by: EXT-AC-011, EXT-AC-013, EXT-AC-024

**EXT-REQ-049**
Claim keys MUST be evaluated only during process startup. The current revision defines no file watching, runtime reload, public route, operator command, WebSocket message, or browser action that changes the resolved claim set of a running process.

Profiles: base
Verified by: EXT-AC-013, EXT-AC-038, EXT-AC-070

**EXT-REQ-050**
A profile-local configuration key other than the claim key is invalid while a claimable profile is unclaimed unless its digest-bound configuration-contract row has `inactive_policy='syntax_only'`. A profile-local key for a recognized unclaimable profile is governed by the retired-key rules in EXT-REQ-208 and Table 21-B. An invalid unclaimed key MUST fail with `extension_config_without_claim`; the implementation MUST NOT ignore or use the value to start profile work.

Profiles: base
Verified by: EXT-AC-012, EXT-AC-013, EXT-AC-087, EXT-AC-102

**EXT-REQ-207**
Every `claim_configuration` fact MUST resolve to one closed canonical `cartulary.extension_profile_configuration_contract.v4` object containing exactly:

- `schema_id`, exactly `cartulary.extension_profile_configuration_contract.v4`;
- `profile_id`;
- `configuration_contract_id`;
- `configuration_contract_major`;
- `configuration_namespace`;
- `namespace_schema_id`;
- `keys[]`.

`configuration_namespace` MUST be one ASCII token matching `[a-z][a-z0-9_]{0,63}`. Every configuration key in the contract MUST be below that exact namespace. Different profiles MUST NOT claim overlapping key namespaces. The namespace and profile identifier are distinct: Reference Pack uses `reference_packs` for configuration and `reference_pack.claimed` for its claim key. Other current profiles use their profile identifier as the configuration namespace. No alias namespace is admitted.

`configuration_contract_id` MUST equal `<profile_id>.configuration.v<configuration_contract_major>`. `configuration_contract_major` MUST be a JSON integer in `1..2147483647`. `namespace_schema_id` MUST satisfy the public schema-ID scalar contract. The contract's canonical digest MUST equal the `configuration_contract_sha256` in the owner fact, and the artifact index MUST resolve that digest to exactly one configuration-contract artifact for the same profile.

Each `keys[]` row MUST contain exactly:

- `key`;
- `value_schema_id`;
- `inactive_value_schema_id`;
- `omission_policy`;
- `inactive_policy`;
- `resolution_kind`;
- `diagnostic_policy`.

`key` MUST be one fully qualified key inside the declared configuration namespace and MUST NOT equal the claim key. `value_schema_id` MUST be a non-empty public schema ID and resolve through the typed schema registry. `inactive_policy` MUST equal `forbidden` or `syntax_only`. `inactive_value_schema_id` MUST be a non-null public schema ID resolving through the inert-schema registry exactly when `inactive_policy='syntax_only'` and MUST be `null` when `inactive_policy='forbidden'`. The inactive schema vocabulary is closed to JSON type, object-member grammar, required presence of explicitly structural members, scalar grammar, collection length, string byte length, and nesting depth; it MUST NOT declare a default, semantic format, external reference existence, value substitution, conditional execution, profile algorithm, view, secret, file, trust material, DNS, endpoint, or egress behavior. `resolution_kind` MUST equal `plain`, `secret_ref`, `regular_file_ref`, or `trust_material_ref`. `diagnostic_policy` MUST equal `name_only` or `safe_value`.

`omission_policy` MUST be exactly one closed variant:

```json
{"kind":"required"}
```

```json
{"kind":"absent"}
```

```json
{"kind":"default","value":<schema-valid JSON value>}
```

The meanings are exact:

- `required`: omission is `missing_required_key`;
- `absent`: omission produces no normalized key/value row and no implied value;
- `default`: omission materializes the declared value before cross-field validation.

Explicit JSON `null` is invalid for every profile-local configuration key in contract major `1`; an optional value is omitted rather than represented by `null`. A default value MUST validate under `value_schema_id`, contain at most `16384` canonical bytes, have nesting depth at most `16`, and contain no secret, resolved reference, absolute path, environment-specific endpoint, credential, or trust-store bytes.

`keys[]` MUST contain `0..256` rows, reject duplicate keys, and sort by ascending UTF-8 bytes of `key`. The count of rows with `inactive_policy='syntax_only'` MUST be `0..32`. The complete contract MUST contain `1..1048576` canonical bytes. A configuration-contract major change, key removal, key rename, changed default, changed omission, changed explicit-null behavior, changed value schema, changed inactive policy, changed resolution kind, or changed diagnostic policy is a public configuration compatibility change and MUST follow Table 14-B.

Profiles: base
Verified by: EXT-AC-102

**EXT-REQ-208**
Core 04 MUST normalize a claimed profile namespace into one closed `cartulary.extension_profile_configuration_view.v1` object containing exactly:

- `schema_id`, exactly `cartulary.extension_profile_configuration_view.v1`;
- `profile_id`;
- `configuration_contract_sha256`;
- `values[]`.

Each `values[]` row MUST contain exactly `key`, `source`, and `value`. `source` MUST equal `explicit` or `default`. Rows MUST reject duplicate keys and sort by ascending UTF-8 bytes of `key`. A key with `omission_policy.kind='absent'` and no explicit value MUST have no row. References remain normalized reference objects at this boundary; raw secret values, file bytes, trust-store bytes, and external connection results are forbidden.

Core 04 processing MUST execute in this order:

1. parse the deployment configuration and overlays;
2. reject unknown top-level and profile-local keys;
3. materialize the claim key default;
4. load and digest-validate the exact configuration contract;
5. for a claimed profile, apply omission policies, validate every value schema, classify references, and construct the complete normalized view;
6. for an unclaimed profile, reject every `forbidden` key and validate each explicitly present `syntax_only` value only against its inert `inactive_value_schema_id`, without applying defaults or omission requirements, constructing a configuration view, retaining the value, resolving a reference or secret, reading a file, loading trust material, opening a connection, invoking profile code, or performing egress;
7. for a recognized unclaimable profile, recognize keys only from the retained last-adopted configuration-contract digest, apply each row's `forbidden` or `syntax_only` policy exactly, and keep every syntax-only value inert without semantic value validation, reference resolution, logging, diagnostics containing the value, profile code, or egress.

Required failure classes are `unknown_key`, `inactive_key_forbidden`, `explicit_null_not_allowed`, `missing_required_key`, `value_schema_mismatch`, `configuration_contract_digest_mismatch`, and `configuration_contract_major_unsupported`. Their exact diagnostic mapping MUST come from EXT-REQ-224.

The only inactive policies are `forbidden` and `syntax_only`. `syntax_only` is applied only to an explicitly present value, validates only the inert vocabulary above, and discards the accepted value before the next startup phase. Omission is accepted without materializing a required-field error or default. It MUST NOT construct any normalized profile configuration view; retain, log, or expose the value; perform secret resolution, file access, trust loading, reference-existence checks, connection validation, DNS, egress, or profile-code invocation. Local availability checks begin only for a claimed profile in Stage 2.

Profiles: base
Verified by: EXT-AC-102, EXT-AC-103, EXT-AC-129, EXT-AC-150

**EXT-REQ-051**
The runtime extension state model is closed to the three states in Table 9-A.

Profiles: base
Verified by: EXT-AC-009, EXT-AC-011, EXT-AC-024, EXT-AC-054

**Table 9-A. Runtime profile states**

| State | Core claimability | Effective claim key | Required behavior |
| --- | ---: | --- | --- |
| `recognized_unclaimable` | `false` | omitted or `false` | Reserved identity remains discoverable; routes remain unavailable; `true` fails startup; inactive behavior follows Table 21-B. |
| `unclaimed` | `true` | omitted or `false` | Reserved routes use Core unclaimed dispatch; workspaces, actions, capabilities, owner workers, and owner semantic behavior are unavailable; authoritative state is retained. |
| `claimed` | `true` | `true` | Complete startup admission succeeded; owner routes proceed to ordinary authorization. |

**EXT-REQ-052**
The current revision MUST NOT expose or internally treat as a served state any `degraded_claim`, `claimed_but_broken`, `partially_claimed`, `loading_claim`, `disabling`, or `reloading` state. A requested claim that cannot become `claimed` MUST block readiness.

Profiles: base
Verified by: EXT-AC-013, EXT-AC-054

**EXT-REQ-053**
The resolved claim set MUST contain exactly the `profile_id` values in state `claimed`, sorted by ascending UTF-8 bytes. It MUST be immutable for the lifetime of the running process and MUST have one `extension_registry_sha256_v1` and one resolved-claim-set digest bound at publication time.

The resolved-claim-set digest input MUST be the canonical JSON object `{ "profile_ids": [...] }` under `extension_registry_canonical_json_v1`, with `profile_ids[]` ordered by ascending UTF-8 bytes. `extension_resolved_claim_set_sha256_v1` is the SHA-256 digest of that canonical byte form.

Profiles: base
Verified by: EXT-AC-024, EXT-AC-054, EXT-AC-071, EXT-AC-090

**EXT-REQ-184**
The static and configured limits in Tables 9-B and 9-C are closed for contract major `1`. An implementation MUST NOT widen a static ceiling or use a configuration value outside its declared range. Exceeding a limit MUST fail before partial admission or mutation; truncation, sampling, silent dropping, and partial registry construction are forbidden.

Profiles: base
Verified by: EXT-AC-082

**Table 9-B. Static extension limits**

| Quantity | Bound | Required overflow reason |
| --- | ---: | --- |
| Recognized profiles | `0..256` | `extension_registry_limit_exceeded` |
| Owner fragments | `0..512` | `extension_registry_limit_exceeded` |
| Normalized owner facts | `0..65536` | `extension_registry_limit_exceeded` |
| Canonical owner fragment bytes | `1..1048576` | `extension_registry_limit_exceeded` |
| Canonical profile configuration contract bytes | `1..1048576` | `extension_registry_limit_exceeded` |
| Canonical client support registry bytes | `1..1048576` | `extension_registry_limit_exceeded` |
| Canonical client asset-set manifest bytes | `1..16777216` | `extension_registry_limit_exceeded` |
| Ephemeral publication plan or component bytes | `1..16777216` | `extension_registry_limit_exceeded` |
| Canonical Base route-reservation registry bytes | `1..1048576` | `extension_registry_limit_exceeded` |
| Canonical physical-state binding bytes per profile | `1..1048576` | `extension_registry_limit_exceeded` |
| Canonical state-presence manifest bytes per profile | `1..1048576` | `extension_registry_limit_exceeded` |
| Canonical state-initialization definition bytes per profile | `1..1048576` | `extension_registry_limit_exceeded` |
| Canonical backup-binding codec bytes per binding | `1..1048576` | `extension_registry_limit_exceeded` |

| Static supporting contract artifacts | `0..65536` | `extension_registry_limit_exceeded` |
| Canonical validation-condition registry bytes | `1..16777216` | `extension_registry_limit_exceeded` |
| Canonical descriptor bytes | `1..262144` | `extension_registry_limit_exceeded` |
| Canonical owner-input registry bytes | `1..67108864` | `extension_registry_limit_exceeded` |
| Canonical extension registry bytes | `1..67108864` | `extension_registry_limit_exceeded` |
| Canonical registry-integrity bytes | `1..8388608` | `extension_registry_limit_exceeded` |
| Canonical implementation-binding bytes | `1..1048576` | `extension_registry_limit_exceeded` |
| Migration definitions per profile | `0..256` | `extension_migration_path_too_long` |
| Startup findings per validation phase | `0..4096` | `extension_diagnostic_overflow` |




**Table 9-C. Core 04 extension configuration keys**

| Key | Type | Default | Valid range | Required expiration or overflow result |
| --- | --- | ---: | ---: | --- |
| `timeouts.extensions.migration_lock_seconds` | Integer | `30` | `1..300` | `extension_migration_lock_timeout` before mutation. |
| `timeouts.extensions.migration_step_seconds` | Integer | `900` | `1..3600` | Roll back the active uncommitted step when the outcome is determinate; `extension_migration_timeout`. |
| `timeouts.extensions.profile_migration_seconds` | Integer | `3600` | `60..14400` | Start no later step after expiry; `extension_migration_timeout`. |
| `timeouts.extensions.validation_seconds` | Integer | `60` | `1..600` | Stop the active profile validation algorithm and fail with `extension_admission_validation_failed`. |
| `timeouts.extensions.dependency_probe_seconds` | Integer | `30` | `1..300` | Stop the active read-only dependency probe and fail with `extension_dependency_probe_failed`. |
| `timeouts.extensions.reconciliation_seconds` | Integer | `300` | `1..3600` | Preserve nonterminal state and fail with `extension_reconciliation_timeout`. |
| `timeouts.extensions.shutdown_drain_seconds` | Integer | `30` | `1..300` | Force remaining connection and worker termination at expiry. |
| `timeouts.extensions.process_lease_acquire_seconds` | Integer | `30` | `1..300` | Fail before Stage 1 with `extension_application_process_active`; perform no profile mutation. |
| `timeouts.extensions.process_lease_loss_detection_seconds` | Integer | `5` | `1..30` | Enter fatal integrity shutdown after confirmed lease loss. |
| `timeouts.extensions.publication_seconds` | Integer | `30` | `1..300` | Keep the admission gate closed and fail startup with `extension_publication_failed`. |
| `timeouts.extensions.transaction_participant_seconds` | Integer | `30` | `1..300` | Roll back when absence of commit is proven; otherwise apply the final-commit outcome rules. |
| `timeouts.extensions.cancellation_grace_seconds` | Integer | `2` | `0..30` | Terminate the process when a canceled operation remains active after grace. |
| `intervals.extensions.staged_object_sweep_seconds` | Integer | `300` | `30..3600` | Begin the next cleanup sweep; logical inaccessibility does not depend on the sweep. |
| `limits.extensions.staged_object_cleanup_batch` | Integer | `1000` | `1..10000` | Process at most the configured ordered candidates per batch. |
| `timeouts.extensions.staged_object_cleanup_seconds` | Integer | `300` | `30..3600` | Startup remains not-ready until its captured cutoff set is drained or cleanup fails. |
| `timeouts.extensions.portability_participant_seconds` | Integer | `300` | `1..3600` | Cancel and fail the portability operation without publishing a bundle or target state, with `service_unavailable` and `reason_code='extension_participant_timeout'`. |
| `limits.extensions.max_nonterminal_jobs_per_profile` | Integer | `100000` | `1..1000000` | Fail before reconciliation mutation with `extension_reconciliation_limit_exceeded`. |

Every omitted Table 9-C key MUST materialize its default before startup validation. Explicit `null`, Boolean, string, fraction, exponent-form number, array, object, negative value, zero where excluded, or out-of-range integer MUST fail the Core 04 deployment-configuration envelope. The configured nonterminal-job limit MUST NOT exceed `1000000` and MUST be enforced by fetching at most `limit + 1` ordered rows. When the extra row exists, diagnostic `actual` MUST equal `limit + 1`; the implementation MUST NOT scan the remaining collection merely to calculate a larger count.

**EXT-REQ-213**
Contract major `1` permits exactly one active Cartulary application process to serve one deployment. Multiple threads, goroutines, listeners, and workers inside that process are permitted. Concurrent serving application processes, mixed-build rolling upgrades, and active-active replicas are future-only.

Before Stage 1, Core 04 MUST acquire one deployment-global, crash-released `application_process_lease`. The lease MUST be exclusive, remain held for the full serving-process lifetime, and be released by process exit or loss of the underlying lease session. Failure to acquire it within `timeouts.extensions.process_lease_acquire_seconds` MUST perform no migration or profile mutation, start no listener or job dequeuer, emit startup reason `extension_application_process_active`, and exit with code `2`.

The lease state machine is exactly:

```text
unacquired -> acquiring -> held -> uncertain -> held
                                      \-> lost
held -> released
```

Acquisition begins only from `unacquired`; explicit release is permitted only from `held` during orderly process shutdown. Any loss of proof by the underlying lease session transitions immediately from `held` to `uncertain`, closes readiness and every admission gate, and starts the loss-detection deadline. Only the original underlying session may prove continuous ownership and return `uncertain -> held`; a different or recreated session cannot prove recovery. Confirmed session loss or expiry of the detection deadline without continuous-owner proof transitions to `lost`. `lost` is irreversible in that process: reacquisition and return to serving are forbidden.

The runtime MUST detect confirmed lease loss within `timeouts.extensions.process_lease_loss_detection_seconds`. While ownership proof is uncertain, newly admitted HTTP work receives `503` `service_unavailable` with `reason_code='admission_paused'` and `retryable=true` (Core 04 REQ-04-145). Lease loss while starting or serving is fatal condition `application_process_lease_lost`; it MUST close readiness, stop admitting HTTP, WebSocket, and job work, and execute EXT-REQ-193 with exit code `70`. Release or process crash MUST release the underlying lease. Browser sessions, incident roles, `deployment_admin`, and profile claim state MUST NOT authorize or replace the lease. A PostgreSQL advisory lease MAY implement this contract but is not normative and MUST preserve the exact session identity and transitions above.

Before listener startup, the process MUST also acquire the application side of Core 04's recovery serving lease. Active Recovery exclusivity MUST keep listener startup closed, report `recovery_serving_lease_active`, and exit `2`. Confirmed loss of the application's recovery serving lease while starting or serving is fatal condition `recovery_serving_lease_lost`; readiness and every admission gate MUST close immediately, EXT-REQ-193 MUST run, and the process MUST exit `70` without in-process reacquisition. The application-process lease and recovery serving lease retain distinct typed identities, lock identifiers, modes, owners, and failure vocabularies even when typed wrappers reuse owner-neutral lease mechanics. Recovery's exclusive target-lease loss retains the Recovery owner mapping and MUST NOT use either application failure token.

After acquiring the serving lease and before profile initialization or
publication, application composition MUST enforce Core 04's database-owned
Recovery target admission. `recovery_target_incomplete` starts no listener
or worker and exits `2`; it does not run profile initialization to repair
incomplete Recovery state.

Profiles: base
Verified by: EXT-AC-104, EXT-AC-151, AC-404

**EXT-REQ-214**
Stage 6 MUST use this closed publication lifecycle:

```text
unpublished -> prepared -> committed -> serving
```

Any failure before `serving` transitions to terminal `failed`.

In `unpublished`, no claim set is visible to dispatch, the runtime MUST NOT dequeue an extension job, no extension workspace is available, and public readiness is false.

In `prepared`, the process MUST construct one immutable `cartulary.extension_publication_plan.v1` containing exactly:

- `schema_id`, exactly `cartulary.extension_publication_plan.v1`;
- `registry_sha256`;
- `resolved_claim_set_sha256`;
- `contribution_registry_sha256`;
- `route_dispatch_plan_sha256`;
- `workspace_registry_sha256`;
- `worker_plan_sha256`;
- `listener_plan_sha256`;
- `client_support_registry_sha256`;
- `implementation_binding_set_sha256`.

The component digests MUST be derived from the closed canonical objects in Table 9-D under `extension_registry_canonical_json_v1`.

**Table 9-D. Publication plan component digests**

| Digest member | Canonical component object |
| --- | --- |
| `contribution_registry_sha256` | `cartulary.extension_contribution_publication_set.v1`, containing exactly `schema_id` and `items[]`; each claimed-profile item contains exactly `profile_id`, `contribution_id`, `kind`, `contribution_sha256`, and `implementation_binding_sha256`. |
| `route_dispatch_plan_sha256` | `cartulary.extension_route_dispatch_plan.v1`, containing exactly `schema_id` and `routes[]`; each recognized route row contains exactly `profile_id`, `route_family`, `dispatch_state`, and `contribution_id`. `dispatch_state` is `claimed` or `inactive`; `contribution_id` is non-null only for `claimed`. |
| `workspace_registry_sha256` | `cartulary.extension_workspace_registry.v1`, containing exactly `schema_id` and `workspaces[]`; each claimed workspace row contains exactly `profile_id`, `workspace_key`, and `contribution_id`. |
| `worker_plan_sha256` | `cartulary.extension_worker_plan.v1`, containing exactly `schema_id` and `workers[]`; each row contains exactly `profile_id` and `worker_kind` for one claimed profile worker. |
| `listener_plan_sha256` | `cartulary.extension_listener_activation_plan.v1`, containing exactly `schema_id`, `http=true`, `websocket=true`, and `job_dequeue=true`. These members identify activation gates, not physical listeners. |
| `implementation_binding_set_sha256` | `cartulary.extension_implementation_binding_set.v1`, containing exactly `schema_id` and `bindings[]`; each claimed-profile row contains exactly `profile_id` and `binding_sha256`. |

`contribution_sha256` MUST equal `extension_contribution_sha256_v1` over the exact canonical contribution declaration in the descriptor. Every component collection MUST reject duplicate identities. `items[]` MUST contain `0..16384` rows, `routes[]` `0..4096`, `workspaces[]` `0..4096`, `workers[]` `0..16384`, and `bindings[]` `0..256`. Contribution items MUST sort by `profile_id`, then `contribution_id`; route rows by `route_family`, then `profile_id`; workspace rows by `profile_id`, then `workspace_key`; worker rows by `profile_id`, then `worker_kind`; binding rows by `profile_id`. All string comparisons use ascending UTF-8 bytes. Every component object and the publication plan MUST contain `1..16777216` canonical bytes. The digest member MUST equal the lowercase SHA-256 digest of the corresponding canonical component bytes. The component objects and publication plan are process-local ephemeral values; they MUST NOT be persisted, packaged, logged, or used as behavior owners.

The contribution set, workspace registry, worker plan, and binding set MUST include only profiles in the resolved claim set. The route plan MUST include every recognized reserved route family so inactive dispatch remains fixed. Each component MUST derive only from the canonical registry, resolved claim set, verified implementation bindings, and packaged client support registry; implementation package discovery, runtime reflection, or unordered registration MUST NOT add an item.

The plan is process-local and ephemeral. Every mandatory component MUST be initialized but quiescent. Listeners MAY be bound but MUST NOT accept public requests; workers MUST NOT dequeue jobs; WebSocket handlers MUST NOT accept subscriptions; workspaces and capabilities MUST remain hidden. Omission behavior: a listener not bound during `prepared` MUST bind and reach activation readiness before it acknowledges activation, and it remains incapable of accepting public work until the admission gate opens.

The `prepared -> committed` transition MUST atomically install the immutable plan as the active process-local extension epoch while the external admission gate remains closed. The `committed -> serving` transition MUST occur only after every mandatory listener and worker acknowledges activation. A listener acknowledges activation only after its event loop is ready to accept immediately when the gate opens while still accepting nothing before that point. A worker acknowledges activation only after its dependencies and claimed-profile state are validated, its run loop is ready, and it is blocked from dequeue by the same gate. A duplicate acknowledgment, acknowledgment for an identity absent from the listener or worker plan, acknowledgment before `committed`, or failure acknowledgment is `extension_publication_failed`. Acknowledgments are process-local synchronization events and MUST NOT be persisted or exposed as public state.

One atomic admission-gate transition is the public publication instant for HTTP acceptance, WebSocket upgrades, job dequeue, readiness success, discovery claim state, and workspace availability. Core 04 REQ-04-145 decides when that transition may occur while lease ownership is uncertain.

If component preparation or activation fails before `serving`, the runtime MUST keep the admission gate closed, stop every prepared component, discard the process-local plan, emit no successful extension response, fail with `extension_publication_failed`, and exit with code `2`, unless a fatal condition in EXT-REQ-134 is detected. Unexpected termination of a component after it has become prepared is `published_component_lost` and exits `70` even before bind or serving; it is distinct from a preparation/activation operation returning failure. Confirmed lease loss and other admitted fatal conditions also retain exit `70`. The complete publication operation MUST finish within `timeouts.extensions.publication_seconds`.

Profiles: base
Verified by: EXT-AC-105

**EXT-REQ-215**
`extension_deadline_v1` MUST govern every timeout in Table 9-C. Elapsed-time enforcement MUST use an authoritative monotonic clock. Persisted timestamps, audit timestamps, and operator-visible times continue to use the Core canonical UTC wall-clock contract.

For a local timeout `timeout_seconds`, the candidate monotonic deadline MUST be calculated with checked integer arithmetic as `now_monotonic_ns + timeout_seconds * 1000000000`. If the multiplication or addition would exceed `9223372036854775807`, the candidate MUST saturate to `9223372036854775807`; wraparound is forbidden. When a parent deadline exists, the effective deadline is the earlier of the parent and candidate. Equal deadlines select the inherited parent deadline so cancellation ownership and diagnostics remain stable. A deadline is expired exactly when `now_monotonic_ns >= effective_deadline_monotonic_ns`; no positive or scheduler-dependent grace exists at the semantic boundary.

The deadline boundaries in Table 9-E are exhaustive.

**Table 9-E. Extension deadline boundaries**

| Operation | Deadline starts | Deadline ends |
| --- | --- | --- |
| Application-process lease acquisition | Immediately before the first acquisition attempt | Lease acquired or acquisition failed |
| Migration lock acquisition | Immediately before the first lock attempt | Lock acquired or acquisition failed |
| Fresh state initialization | Immediately before the initialization transaction is created | Commit or rollback outcome is known |
| One migration step | Immediately before the step transaction is created | Commit or rollback outcome is known |
| Whole-profile migration | Immediately after the migration lock is acquired | Final profile-state validation completes |
| Preflight or post-migration algorithm | Immediately before invocation | Result passes schema validation |
| Dependency probe | Immediately before invocation | Result passes schema validation |
| Incident Portability participant | Immediately before the claimed-profile participant invocation | Result and referenced payload pass schema, digest, and limit validation |
| Snapshot/Reporting participant | Immediately before the claimed-profile participant invocation | Result and referenced output pass schema, digest, redaction, and limit validation |
| Cross-owner transaction protocol | Immediately before step 3 of EXT-REQ-219 constructs participant inputs | Commit or rollback outcome is known |
| Inactive-job reconciliation | Immediately before the first selected-job read | Reconciliation transaction outcome is known |
| Stage 6 publication | Immediately before component preparation begins | `serving` or `failed` |
| Staged-object startup cleanup | Immediately before the cutoff is captured | No eligible unprocessed row in the cutoff set remains, or cleanup fails |
| Fatal shutdown | On the imported lifecycle's first transition out of `starting` or `running` | Process exit |

On expiry, the runtime MUST issue cancellation, reject and discard any later normal result, roll back an active transaction where one exists, retain required locks until rollback or process termination is proven, and wait no longer than `timeouts.extensions.cancellation_grace_seconds`. A non-cooperative operation remaining active after grace MUST cause process termination; it MUST NOT continue in the background after a timeout result is reported.

Cancellation, timeout, and commit classification MUST use this precedence: a proven successful commit returns committed success or replay regardless of an earlier or simultaneous cancellation signal; a proven absent commit returns cancellation when cancellation was sampled before expiry, otherwise timeout when expiry was sampled first or at the same monotonic instant; an unknown commit or mutation outcome is fatal. Observing the effects of an operation's own proven commit, including the terminal Job state that commit published, is not a cancellation signal: it neither starts the cancellation grace nor interrupts completion that follows the commit. An equal cancellation/deadline observation is timeout. `timeouts.extensions.cancellation_grace_seconds=0` means the process-isolation or termination consequence begins immediately after cancellation is issued; it does not move the semantic deadline or permit a late normal result.

Outcome classification MUST use Table 9-F.

**Table 9-F. Deadline outcome classification**

| Condition | Required result |
| --- | --- |
| No durable mutation and rollback proven | Return the operation-specific timeout or startup failure. |
| Durable commit proven successful | Return or replay the committed success. |
| Durable commit proven absent | Return timeout, cancellation, or conflict as the owning operation specifies. |
| Commit or mutation outcome indeterminate | Enter fatal integrity shutdown with `indeterminate_database_commit`. |

For every Table 9-E operation whose deadline ends when "Commit or rollback outcome is known" or "Reconciliation transaction outcome is known", cancellation or expiry after the commit is invoked MUST NOT abandon the commit. The commit is awaited within the cancellation grace, and a commit still pending after the grace is `operation_cancellation_grace_exhausted`. A commit acknowledged by an ERROR-severity response, or by a rollback completion, is proven absent. A FATAL or PANIC response, a transport failure or a missing reply is not an acknowledgement. A commit request that the runtime proves it never transmitted to the database, because its session was already closed or the request was rejected before any of it was sent, is proven absent; the session is retired before absence is reported.

No cancellation mechanism is required by name. Any selected cooperative-cancellation, subprocess-isolation, transaction-cancellation, or process-supervision mechanism MUST satisfy every observable result above. For the cross-owner transaction protocol, queueing, participant input construction, prepare, lock acquisition, validation, write, and commit time are included. For other operations, queueing time and lock-wait time are included only where the start boundary table says they are included.

Profiles: base
Verified by: EXT-AC-106, EXT-AC-152

# 10. Claim-resolution algorithm

**EXT-REQ-054**
After acquiring the application-process lease under EXT-REQ-213, startup MUST execute `resolve_extension_claims_v1` exactly once before any HTTP listener, WebSocket listener, background-job runner, extension worker, or extension browser-asset advertisement becomes available.

Profiles: base
Verified by: EXT-AC-013, EXT-AC-020, EXT-AC-085

**EXT-REQ-055**
`resolve_extension_claims_v1` MUST execute the six stages in EXT-REQ-187 in their declared order. A later stage MUST NOT begin when an earlier stage has any finding or terminal failure. The algorithm MUST NOT serve a subset of explicitly requested profiles.

Profiles: base
Verified by: EXT-AC-013, EXT-AC-014, EXT-AC-015, EXT-AC-016, EXT-AC-018, EXT-AC-019, EXT-AC-020, EXT-AC-051, EXT-AC-085

**EXT-REQ-056**
Startup failure precedence is:

1. deployment-configuration envelope and packaged-artifact byte admission;
2. dependency snapshot, owner-input, registry integrity, and collision validation;
3. claim-key and inactive-configuration validation;
4. implementation-binding structural validation;
5. dependency validation and ordering;
6. all-profile side-effect-free preflight;
7. ordered migration;
8. post-migration validation and read-only dependency probes;
9. inactive-profile job reconciliation;
10. publication.

Within stages 1 through 6, the runtime MUST collect every deterministically detectable safe finding in the stage, up to the exact phase limit, and sort findings under §26. If the phase limit is exceeded, the phase result is the single overflow finding defined by EXT-REQ-186. During migration and post-migration validation, the runtime MUST stop at the first failing profile in dependency order and the first failing migration step in state-version order. During inactive-profile reconciliation, complete classification of the selected ordered job set MUST precede any terminal job mutation.

Profiles: base
Verified by: EXT-AC-005, EXT-AC-012, EXT-AC-016, EXT-AC-019, EXT-AC-020, EXT-AC-084, EXT-AC-085

**EXT-REQ-057**
A claim request for a profile whose packaged implementation binding is absent, duplicated, malformed, stale, descriptor-digest mismatched, or contract-major mismatched MUST fail before profile-local migration or contribution publication. The runtime MUST NOT substitute another implementation, compatibility alias, remote service, fallback profile, or older binding.

Profiles: base
Verified by: EXT-AC-010, EXT-AC-018, EXT-AC-080

**EXT-REQ-058**
Profile-local admission MUST be side-effect free until EXT-REQ-187 Stage 3 begins. A profile MUST NOT publish routes, start workers, create public resources, perform third-party egress, expose workspaces, dequeue jobs, or publish capabilities while its admission remains incomplete.

Committed migration steps are the only permitted durable side effect before publication. Their persistence and later resumption MUST follow EXT-REQ-187 and §21.

Profiles: base
Verified by: EXT-AC-013, EXT-AC-020, EXT-AC-042, EXT-AC-067, EXT-AC-085

**EXT-REQ-187**
`resolve_extension_claims_v1` MUST execute these stages.

A profile admission algorithm declared by `admission_validation` MUST be statically packaged and invoked through the shared logical contracts below. Internal language-level function signatures are not prescribed.

`cartulary.extension_admission_validation_context.v1` MUST contain exactly:

- `schema_id`, exactly `cartulary.extension_admission_validation_context.v1`;
- `phase`, exactly `preflight`, `post_migration`, or `dependency_probe`;
- `profile_id`;
- `descriptor_sha256`;
- `binding_sha256`;
- `profile_configuration_view`, one complete `cartulary.extension_profile_configuration_view.v1` object containing normalized references but no resolved secret, file, trust-material, or connection value;
- `state_present`, Boolean;
- `state_metadata`, one canonical `cartulary.extension_state_metadata.v1` object or `null`;
- `migration_definition_digests[]`, containing closed `{migration_id, migration_definition_sha256}` objects sorted by `migration_id`;
- `probe_id`, a profile-prefixed probe ID only for `phase='dependency_probe'`, otherwise `null`;
- `timeout_seconds`, the effective Table 9-C timeout for the selected phase.

`migration_definition_digests[]` MUST contain `0..256` items, contain every packaged migration definition for the profile and no other item, and equal `[]` when `state_ownership.kind` is not `extension_versioned`. `state_metadata` MUST be `null` if and only if no state metadata exists at the read boundary. The context MUST contain no raw secret value, access token, incident-authored value, absolute path, database object name, object key, resolved file or trust material, external connection result, or executable value.

`cartulary.extension_admission_validation_result.v1` MUST contain exactly:

- `schema_id`, exactly `cartulary.extension_admission_validation_result.v1`;
- `phase`, equal to the input phase;
- `algorithm_id`, equal to the anchor ID of the invoked algorithm locator;
- `findings[]`, containing `0..4096` `cartulary.extension_startup_finding.v1` objects sorted under EXT-REQ-162.

A preflight or post-migration algorithm MUST return exactly one result object before `timeouts.extensions.validation_seconds` expires. A dependency-probe algorithm MUST return exactly one result before `timeouts.extensions.dependency_probe_seconds` expires. Result classification MUST follow EXT-REQ-225: invocation failure precedes structural validity, findings overflow, remaining schema validity, semantic findings, and success. Invocation failure, including returned error, panic, cancellation or timeout, replaces partial findings with exactly one `extension_admission_validation_failed` finding for preflight/post-migration or `extension_dependency_probe_failed` for a dependency probe. Invalid structure or remaining schema, including wrong phase or algorithm identity, produces `extension_validation_result_invalid`; overflow produces the registered overflow condition before element or remaining-schema checks. This result's findings bound is 4096; another result schema's 256 bound does not narrow it. Valid nonempty findings fail that profile and phase. EXT-REQ-215 still governs cancellation grace, late results, rollback and fatal outcomes.

Preflight and post-migration algorithms MUST be deterministic, local, read-only, and free of third-party egress. A dependency probe MUST be read-only, MUST be listed in the descriptor and binding, MUST use only the owner-declared egress destination and secret-resolution interface, and MUST NOT create, update, or delete external state. When a dependency probe requires a raw secret, Core 04 MUST make that value available only through its in-process secret boundary; otherwise no raw secret value is supplied. A raw secret value MUST NOT appear in the context, result, diagnostic, log, telemetry, or retained artifact.

## Stage 1: global structural admission

The runtime MUST:

1. validate the effective Core 04 deployment-configuration container;
2. execute EXT-REQ-180 for every packaged extension contract artifact;
3. validate every registry collision;
4. materialize omitted claim keys as `false`;
5. validate every claim-key value, configuration-contract digest, omission policy, explicit-null rule, and inactive-profile configuration rule;
6. collect the explicit claim-request set;
7. require every requested profile to be claimable and have a non-null contract major;
8. validate every implementation binding structurally;
9. execute dependency validation and produce the canonical dependency order.

Stage 1 MUST perform no profile-state mutation and no third-party egress.

## Stage 2: all-profile side-effect-free preflight

For every requested profile in dependency order, the runtime MUST validate:

- the complete `cartulary.extension_profile_configuration_view.v1`;
- required `secret_ref_v1` references through the Core 04 secret-availability boundary without emitting or transmitting raw secret values;
- required local regular files and trust material only for the claimed profile;
- authoritative state-presence and state-metadata consistency;
- stored state-version compatibility;
- the complete consecutive migration path and every immutable migration-definition digest;
- required contribution, capability, worker, job, and admission-validation declarations;
- the owner preflight algorithm exactly once when `admission_validation.preflight_algorithmid` is non-null.

A null preflight algorithm reference means no additional profile-owned preflight algorithm. The shared structural checks in this stage remain mandatory. The preflight algorithm MUST use the context and result contracts in EXT-REQ-187 and MUST NOT acquire a public resource identity, create a job, modify authoritative or derived state, register a route, start a worker, publish a contribution, or perform third-party egress.

A migration MUST NOT begin unless every requested profile passes Stage 2.

## Stage 3: ordered migration

For each requested profile in dependency order, the runtime MUST:

1. acquire the profile migration lock under §21;
2. re-read authoritative state presence, state metadata, migration ledger, and packaged migration definitions after acquiring the lock;
3. initialize state metadata or apply required consecutive forward migrations under §21;
4. validate each committed step and the final local state;
5. release the profile migration lock only after the profile's final local state validation completes.

Each migration step commits independently and atomically. A committed step remains committed if a later step or later profile fails. Cross-profile rollback is forbidden. No route, workspace, capability, profile worker, or listener is published after such a failure. The next startup MUST resume from the committed state metadata and ledger.

## Stage 4: post-migration validation

For every requested profile in dependency order, the runtime MUST:

1. invoke the post-migration algorithm exactly once when `admission_validation.post_migration_algorithmid` is non-null;
2. treat a null post-migration algorithm reference as no additional profile-owned post-migration validation;
3. invoke every declared dependency probe exactly once in ascending UTF-8 order of `probe_id`;
4. use the context, result, timeout, finding, egress, and no-external-mutation contracts in EXT-REQ-187.

A failed validation or probe blocks readiness but does not reverse a committed migration. The runtime MUST stop Stage 4 at the first failing profile and first failing algorithm or probe in the declared order.

## Stage 5: inactive-profile reconciliation

For every profile in state `unclaimed` or `recognized_unclaimable`, ordered by ascending UTF-8 bytes of `profile_id`, the runtime MUST execute `reconcile_inactive_extension_jobs_v1` under §22. The runtime MUST perform no profile-local semantic migration, start no profile worker, and make no third-party request for an inactive profile.

## Stage 6: publication

The runtime MUST NOT execute the `unpublished -> prepared -> committed -> serving` lifecycle in EXT-REQ-214 until Stages 1 through 5 all succeed. After they succeed, the runtime MUST execute that exact lifecycle. The resolved claim set, contribution registry, route dispatch plan, workspace registry, worker plan, listener plan, client support registry, and implementation-binding set MUST be bound into one immutable publication plan. Discovery, dispatch, workbook startup, telemetry, job admission, and conformance MUST consume that same `serving` epoch. A publication failure MUST expose no partial epoch, accept no public work, and terminate startup with exit code `2`.

Profiles: base
Verified by: EXT-AC-085

# 11. Required runtime dependencies

**EXT-REQ-059**
The current dependency model supports only required profile dependencies. Optional dependencies, capability-gated dependencies, semantic-version ranges, alternative providers, and automatic dependency claims are unavailable in contract major `1`.

Profiles: base
Verified by: EXT-AC-016, EXT-AC-017, EXT-AC-018, EXT-AC-019

**EXT-REQ-060**
A profile dependency is satisfied only when:

- the dependency profile is recognized;
- the dependency is explicitly requested as claimed;
- the dependency is claimable;
- the dependency's current contract major equals `required_contract_major`;
- the dependency has a valid implementation binding;
- the dependency completes claim admission before the dependent profile.

Profiles: base
Verified by: EXT-AC-016, EXT-AC-018, EXT-AC-020

**EXT-REQ-061**
The implementation MUST NOT auto-claim, auto-enable, auto-install, or silently substitute a required dependency. A dependent profile whose dependency claim key is false or omitted MUST fail with `extension_dependency_not_claimed`.

Profiles: base
Verified by: EXT-AC-016, EXT-AC-017

**EXT-REQ-062**
`validate_extension_dependencies_v1` MUST execute before topological ordering:

1. validate every normalized dependency object;
2. emit one self-dependency finding per self-edge;
3. emit one duplicate-dependency finding per duplicated `(dependent_profile_id, dependency_profile_id)` pair;
4. emit one `extension_dependency_not_claimed` finding for every dependency edge whose target is absent from the explicit request set;
5. validate recognition, claimability, current contract major, required contract major, and implementation binding for every target;
6. construct a graph containing only explicitly requested vertices and only dependency edges whose target is explicitly requested;
7. compute the graph's maximal strongly connected components;
8. emit exactly one cycle finding for each component containing two or more profiles;
9. produce no topological order when any dependency finding exists.

A missing dependency MUST be classified before graph construction and MUST NOT be added as an implicit vertex, misclassified as a cycle, or auto-claimed.

Each cycle finding MUST contain every profile ID in the component and every dependency edge whose two endpoints are in the component. Profile IDs MUST be unique and sorted by ascending UTF-8 bytes. Internal edges MUST be unique and sorted by `from_profile_id`, then `to_profile_id`, ascending UTF-8 bytes. The implementation MUST NOT emit an arbitrary representative cycle or every possible cycle path.

For a valid graph, `resolve_extension_dependency_order_v1` MUST use this exact ordering algorithm:

1. For each vertex, create `unresolved_dependencies` containing the profile IDs named by its outgoing dependency edges.
2. Create `eligible` from every un-emitted vertex whose `unresolved_dependencies` is empty.
3. If `eligible` is non-empty, select its smallest `profile_id` by ascending UTF-8 bytes, append it to the output, mark it emitted, and remove its `profile_id` from every remaining vertex's `unresolved_dependencies`; then repeat step 2.
4. If `eligible` is empty and un-emitted vertices remain, fail because dependency validation did not remove a cycle.
5. If no un-emitted vertices remain, return the output.

Profiles: base
Verified by: EXT-AC-019, EXT-AC-083

**EXT-REQ-063**
The current runtime dependency registry MUST contain exactly one edge:

`network_flow_activity -> import@1`

No other current profile has a required runtime profile dependency.

Profiles: base, network_flow_activity
Verified by: EXT-AC-016, EXT-AC-017, EXT-AC-072

**EXT-REQ-064**
Build-time or conformance dependencies on Graph Projection, Testing Harness, Reporting, or other adopted subsystem NLSpecs are not runtime profile dependencies unless Core 00 explicitly adds them to the runtime dependency registry.

Profiles: base
Verified by: EXT-AC-016, EXT-AC-073

**EXT-REQ-185**
Validation finding multiplicity and grouping MUST follow Table 11-A. A validator MUST NOT substitute a summary, first-only result, every-pair expansion, or every-cycle expansion for the declared representation.

Profiles: base
Verified by: EXT-AC-083, EXT-AC-084

**Table 11-A. Canonical dependency and collision finding enumeration**

| Condition | Required finding representation |
| --- | --- |
| Missing dependency | One finding per normalized dependency edge. |
| Self-dependency | One finding per self-edge. |
| Duplicate dependency | One finding per duplicated dependent/dependency identity, containing the duplicate count. |
| Directed cycle | One finding per maximal strongly connected component containing at least two profiles. |
| Duplicate scalar identity | One grouped finding per duplicated identity, containing every conflicting profile ID. |
| Route-family overlap | One finding per unordered conflicting route-family pair. |
| Missing required owner fact | One finding per missing `(profile_id, fact_kind)` identity. |
| Unrecognized owner fact | One finding per unrecognized fact identity. |

Every grouped `conflicting_profile_ids[]` array MUST be unique and ordered by ascending UTF-8 bytes. Every unordered pair MUST be emitted with the lexically smaller canonical token or profile tuple first. Findings MUST then sort under EXT-REQ-162.

A missing required owner fact MUST use path `$.owner_fragments`, reason code
`extension_registry_invalid`, and details containing
`artifact_kind='owner_input_registry'`,
`safe_ref='cartulary:profile:<profile_id>'`,
`expected='exact:<fact_kind>'`, and `actual='missing'`. `<profile_id>` MUST be
the exact recognized profile whose required fact is absent. `<fact_kind>`
MUST be the exact closed fact-kind token required by its owner contract.
The expected and actual values use `diagnostic_exact_token_v1` and
`diagnostic_missing_v1`, respectively. Each missing `(profile_id, fact_kind)`
identity MUST produce its own finding, including when multiple affected
profiles have the same primary owner.

An unrecognized owner fact MUST use the exact normalized path
`$.owner_fragments[<fragment_index>].facts[<fact_index>].profile_id`, reason
code `extension_registry_invalid`, and details containing
`artifact_kind='owner_fragment'`,
`safe_ref='cartulary:owner_fragment:<owner_fragment_id>'`,
`expected='exact:recognized_profile_id'`, and `actual='redacted'`.
`<owner_fragment_id>` MUST be the exact admitted identity of the containing
fragment. The expected and actual values use `diagnostic_exact_token_v1` and
`diagnostic_redacted_v1`, respectively. `<fragment_index>` and `<fact_index>`
are the zero-based positions after the canonical sorting in EXT-REQ-177.

These references are non-authorizing diagnostic identities that resolve only
through the admitted recognized-profile or owner-fragment catalog. They MUST
NOT derive from the offending value, a source-document locator or a physical
storage identity. Both conditions MUST use the exact Table 26-B message and
closed details object. They MUST NOT use `collision_class`,
`conflicting_profile_ids[]`, `conflicting_tokens[]`, or `duplicate_count`.
EXT-REQ-233 continues to govern malformed packaged bytes and their declared
package-slot references.

# 12. Implementation bindings

**EXT-REQ-065**
An implementation binding MUST be registered at build time inside the application deployable and MUST associate exactly one `profile_id` with exactly one canonical descriptor digest. The binding MUST NOT be discovered from a runtime directory, database row, uploaded file, environment variable containing code, remote URL, object-store object, reference pack, or browser input.

Profiles: base
Verified by: EXT-AC-010, EXT-AC-070, EXT-AC-080

**EXT-REQ-066**
A binding MUST provide the packaged behavior required by its declared contributions, capabilities, admission algorithms, dependency probes, state ownership, migrations, worker kinds, and job kinds. The implementation mechanism and internal function signatures are not normative. Their observable effects MUST satisfy this NLSpec and the named profile owner contract.

Profiles: base
Verified by: EXT-AC-010, EXT-AC-013, EXT-AC-029, EXT-AC-051, EXT-AC-080

**EXT-REQ-067**
The runtime MUST reject duplicate bindings for one `profile_id` and any binding for an unrecognized profile. A build MAY omit a binding for a recognized unclaimable profile or for a claimable profile the build cannot claim. Omission behavior: a true claim request for a profile without one valid binding MUST fail with `extension_implementation_unavailable`.

Profiles: base
Verified by: EXT-AC-005, EXT-AC-010, EXT-AC-014

**EXT-REQ-181**
`cartulary.extension_implementation_binding.v2` MUST be a closed canonical object containing exactly the members in Table 12-A.

Profiles: base
Verified by: EXT-AC-080

**Table 12-A. `cartulary.extension_implementation_binding.v2`**

| Member | Required rule |
| --- | --- |
| `schema_id` | Exactly `cartulary.extension_implementation_binding.v2`. |
| `profile_id` | Exact recognized profile ID. |
| `contract_major` | Exact canonical descriptor contract major; non-null. |
| `descriptor_sha256` | Exact `extension_descriptor_sha256_v1` digest. |
| `implemented_contribution_ids[]` | Unique declared executable contribution IDs. |
| `supported_capability_ids[]` | Unique capability IDs actually supported by the packaged implementation. |
| `state_ownership_kind` | Exactly `none`, `core_managed`, or `extension_versioned`. |
| `preflight_algorithm_id` | Algorithm anchor ID from the descriptor admission-validation object, or `null`. |
| `post_migration_algorithm_id` | Algorithm anchor ID from the descriptor admission-validation object, or `null`. |
| `initialization_definition_sha256` | EXT-REQ-234 definition digest for `extension_versioned`, otherwise `null`. |
| `initialization_algorithm_id` | Algorithm variant anchor ID, or `null` for `empty` and non-versioned profiles. |
| `final_state_validation_algorithm_id` | Final state-validator anchor ID for `extension_versioned`, otherwise `null`. |
| `dependency_probe_ids[]` | Unique probe IDs implemented by the packaged binding. |
| `migration_definitions[]` | Closed migration binding objects. |
| `physical_state_binding_sha256` | EXT-REQ-223 binding digest for `extension_versioned`, otherwise `null`. |
| `backup_codec_bindings[]` | Closed binding-to-codec identity and digest rows. |
| `rebuild_algorithm_ids[]` | Exact derived-state rebuild algorithm set. |
| `transaction_participant_limits` | Closed EXT-REQ-219 limit object. |
| `supporting_schema_ids[]` | Exact packaged shared/profile supporting schema set required by this binding. |
| `worker_kinds[]` | Unique implemented worker kinds. |
| `worker_runtime_contracts[]` | Closed generated per-worker runtime contracts. |
| `job_kind_contracts[]` | Closed implemented job-kind contract bindings. |
| `participant_contracts[]` | Closed implemented participant-contract bindings. |

A `migration_definitions[]` item MUST contain exactly:

- `migration_id`;
- `from_state_version`;
- `to_state_version`;
- `migration_definition_sha256`;
- `apply_algorithm_id`;
- `validation_algorithm_id`.

The versions, digest, and algorithm IDs MUST exactly match one normalized owner `migration_definition` fact. The array MUST contain `0..256` items and sort by `from_state_version`, then `to_state_version`, then `migration_id`.

A `job_kind_contracts[]` item MUST contain exactly `job_kind` and `job_kind_contract_sha256`. The digest MUST equal the canonical digest of the normalized owner `cartulary.extension_job_kind_contract.v3`, including `progress_unit_id`. The array MUST contain `0..64` items and sort by ascending UTF-8 bytes of `job_kind`.

A `worker_runtime_contracts[]` item MUST conform to
`cartulary.extension_worker_runtime_contract.v1` and contain exactly
`schema_id`, `profile_id`, `worker_kind`, `job_kinds[]`, and
`max_active_attempts_per_process`. `schema_id` is exactly
`cartulary.extension_worker_runtime_contract.v1`; `profile_id` and
`worker_kind` equal one normalized owner worker fact; `job_kinds[]` contains
`1..64` unique owner-declared job kinds handled by that worker and sorts by
ascending UTF-8 bytes; and `max_active_attempts_per_process` is a JSON integer
in `1..8`. Every job kind in the binding MUST occur in exactly one worker
runtime contract and every listed job kind MUST resolve to the same packaged
handler identity. Existing worker contracts declare `8`; the Network Flow
graph-materialization worker declares `1`. The array sorts by `worker_kind`.
These contracts are generated packaging facts consumed by Jobs; they are not
configuration, a public resource, a handler-local semaphore, or a runtime-
discovered callback map.

A `participant_contracts[]` item MUST contain exactly `participant_id`, `participant_contract_sha256`, and `algorithm_ids[]`. The digest MUST equal the canonical digest of the participant contract selected by the contribution. `algorithm_ids[]` MUST equal every packaged algorithm ID required by that contract, contain `1..16` unique values, and sort by ascending UTF-8 bytes. The array MUST contain `0..64` items, reject duplicate participant IDs, and sort by ascending UTF-8 bytes of `participant_id`.

A `backup_codec_bindings[]` item MUST contain exactly `binding_id`, `backup_codec_id`, and `backup_codec_sha256`. It MUST equal one physical-state binding row and one packaged EXT-REQ-235 codec. The array MUST contain `0..4096` rows, reject duplicate binding and codec identities, and sort by `binding_id`.

`transaction_participant_limits` MUST contain exactly `participant_input_bytes=67108864`, `aggregate_input_bytes=67108864`, `serialization_keys_per_participant=1024`, `aggregate_serialization_keys=4096`, `result_bytes=1048576`, and `validation_findings=256`. `result_bytes` applies to each validation or write result; it MUST NOT be applied to prepare results. EXT-REQ-219 separately bounds each prepare result and their aggregate to `67108864` canonical bytes. These values are parity declarations, not configurable limits; projections MUST derive them from one authored machine input for the shared transaction protocol. `supporting_schema_ids[]` MUST contain `0..4096` unique current schema IDs sorted by UTF-8 bytes. `rebuild_algorithm_ids[]` MUST contain `0..4096` unique current algorithm IDs sorted by UTF-8 bytes.

All other binding arrays, including `dependency_probe_ids[]`, MUST sort by ascending UTF-8 bytes of their exact token. A null algorithm ID is valid only when the matching descriptor algorithm reference is null. A canonical binding MUST contain `1..1048576` bytes including its final LF.

**EXT-REQ-182**
Implementation-binding admission MUST enforce all rows in Table 12-B. A mismatch MUST fail with `extension_implementation_unavailable` before migration or contribution publication, except a migration-definition digest mismatch with a committed ledger entry uses `extension_migration_definition_changed`.

Profiles: base
Verified by: EXT-AC-080

**Table 12-B. Binding-to-descriptor parity**

| Binding surface | Required parity |
| --- | --- |
| `profile_id` | Exact equality with the descriptor. |
| `contract_major` | Exact equality with the non-null descriptor major. |
| `descriptor_sha256` | Exact equality with the packaged canonical descriptor digest. |
| `state_ownership_kind` | Exact equality with `descriptor.state_ownership.kind`. |
| `preflight_algorithm_id` | Equal to the preflight algorithm locator anchor ID, or `null` exactly when the descriptor reference is `null`. |
| `post_migration_algorithm_id` | Equal to the post-migration algorithm locator anchor ID, or `null` exactly when the descriptor reference is `null`. |
| `initialization_definition_sha256` | Equal to `descriptor.state_ownership.initialization_definition_sha256` for `extension_versioned`; `null` otherwise. |
| `initialization_algorithm_id` | Equal to the EXT-REQ-234 algorithm ID for `kind='algorithm'`; `null` for `kind='empty'` and non-versioned profiles. |
| `final_state_validation_algorithm_id` | Equal to `descriptor.state_ownership.final_state_validation_algorithm_id` for `extension_versioned`; `null` otherwise. |
| `dependency_probe_ids[]` | Exact equality with descriptor `admission_validation.dependency_probes[].probe_id`. |
| `implemented_contribution_ids[]` | Exact equality with descriptor contribution IDs whose Table 16-A `binding_requirement` is `handler`, `participant`, or `worker`. |
| `supported_capability_ids[]` | Subset of descriptor `capability_ids[]`; every emitted discovery capability must also be present here and pass capability-specific admission. |
| `migration_definitions[]` | Exact equality with normalized owner migration definitions for `extension_versioned`; `[]` for the other state kinds. |
| `physical_state_binding_sha256` | Exact digest of the required EXT-REQ-223 object for `extension_versioned`; `null` otherwise. |
| `backup_codec_bindings[]` | Exact binding ID, codec ID, and codec digest set from the physical-state binding; `[]` when no binding exists. |
| `rebuild_algorithm_ids[]` | Exact non-null rebuild algorithm set from derived binding rows. |
| `transaction_participant_limits` | Exact equality with the closed EXT-REQ-219 limits. |
| `supporting_schema_ids[]` | Exact current runtime schema set required by the descriptor, initialization, migration, state, transaction, backup, job, and participant contracts supplied by the binding; Harness-only schemas remain integrity-accounted and are not binding dependencies. |
| `worker_kinds[]` | Exact equality with normalized owner `worker_kind` facts. |
| `worker_runtime_contracts[]` | Exact equality with generated owner worker/job assignments, including the closed per-process maximum; every job kind appears exactly once. |
| `job_kind_contracts[]` | Exact equality with normalized owner job-kind identities and canonical contract digests. |
| `participant_contracts[]` | Exact equality with every contribution that requires a participant, its canonical contract digest, and every algorithm ID declared by that contract. |

An extra contribution, capability, admission algorithm, dependency probe, initialization, migration, physical binding, codec, rebuild algorithm, schema, worker, job, participant contract, or participant algorithm declaration is invalid. A missing required declaration in any of those families is invalid. Capability omission is valid because capabilities are additive; an omitted capability MUST NOT be advertised or invoked.

# 13. Registry collision detection

**EXT-REQ-068**
`validate_extension_registry_collisions_v1` MUST reject every collision class in Table 13-A before claim-state resolution.

Profiles: base
Verified by: EXT-AC-021, EXT-AC-022, EXT-AC-023, EXT-AC-083

**Table 13-A. Closed collision registry**

| `collision_class` | Collision key or predicate | Required `conflicting_tokens[]` derivation | Required reason family |
| --- | --- | --- | --- |
| `profile_id` | Duplicate `profile_id` | One exact duplicated profile ID | `extension_registry_conflict` |
| `owner_fragment_id` | Duplicate `owner_fragment_id` | One exact duplicated owner-fragment ID | `extension_registry_conflict` |
| `claim_key` | Duplicate `claim_config_key` | One exact duplicated claim key | `extension_registry_conflict` |
| `configuration_namespace` | Duplicate exact admitted `configuration_namespace` across configuration-contract declarations | One exact duplicated namespace | `extension_registry_conflict` |
| `capability_id` | Duplicate `capability_id` | One exact duplicated capability ID | `extension_registry_conflict` |
| `contribution_id` | Duplicate `contribution_id` | One exact duplicated contribution ID | `extension_registry_conflict` |
| `workspace_identity` | Duplicate tuple `(profile_id, workspace_key)` | One `<profile_id>/<workspace_key>` token | `extension_registry_conflict` |
| `extension_resource_kind` | Duplicate exact resource-kind token | One exact duplicated resource-kind token | `extension_registry_conflict` |
| `import_target` | Duplicate exact `target_kind` | One exact duplicated target kind | `extension_registry_conflict` |
| `job_resource_ref_kind` | Duplicate exact `resource_ref_kind` | One exact duplicated resource-reference kind | `extension_registry_conflict` |
| `public_schema_id` | Duplicate exact schema ID | One exact duplicated schema ID | `extension_registry_conflict` |
| `transaction_participant` | Duplicate exact `participant_id` | One exact duplicated participant ID | `extension_registry_conflict` |
| `deployment_admin_panel` | Duplicate exact `panel_key` | One exact duplicated panel key | `extension_registry_conflict` |
| `authentication_entry` | Duplicate exact `entry_key` | One exact duplicated entry key | `extension_registry_conflict` |

| `migration_lineage_id` | Duplicate lineage across different profiles or incompatible declarations | One exact duplicated lineage ID | `extension_registry_conflict` |
| `migration_id` | Duplicate exact migration ID | One exact duplicated migration ID | `extension_registry_conflict` |
| `migration_edge` | Duplicate `(profile_id, from_state_version, to_state_version)` | One `<profile_id>:<from_state_version>-><to_state_version>` token | `extension_registry_conflict` |
| `worker_kind` | Duplicate exact worker kind | One exact duplicated worker kind | `extension_registry_conflict` |
| `job_kind` | Duplicate exact job kind | One exact duplicated job kind | `extension_registry_conflict` |
| `implementation_binding_duplicate` | More than one binding declares the same recognized `profile_id` | One exact duplicated binding profile ID | `extension_registry_conflict` |
| `owner_fact_identity` | Duplicate `cartulary.extension_owner_fact_identity.v2` bytes not assigned a narrower collision class in this table | One token equal to `<fact_kind>:sha256:<identity_sha256>`, where `identity_sha256` is derived exactly by EXT-REQ-205 | `extension_registry_conflict` |
| `route_family_overlap` | Equal or overlapping extension route-family templates | The two exact route roots, sorted by UTF-8 bytes | `extension_registry_conflict` |
| `base_route_capture` | Extension route overlaps a Base route-family root | Extension root and Base root, sorted by UTF-8 bytes | `extension_registry_conflict` |
| `dependency_self` | Self-dependency | One `<profile_id>-><profile_id>` token | `extension_registry_conflict` |
| `dependency_duplicate` | Duplicate dependency edge | One `<dependent_profile_id>-><dependency_profile_id>` token | `extension_registry_conflict` |
| `dependency_cycle` | Maximal strongly connected component containing at least two profiles | Every internal `<from_profile_id>-><to_profile_id>` edge token, sorted | `extension_registry_conflict` |

When one duplicate declaration satisfies both `owner_fact_identity` and a narrower Table 13-A class, the validator MUST emit only the narrower class. A binding for an unrecognized profile is not a collision; it MUST fail implementation-binding validation under EXT-REQ-067 with `extension_implementation_unavailable`.

**EXT-REQ-069**
Core 01 MUST adopt `route_family_template_v1` with these lexical rules:

- the string begins with `/api/v1/`;
- the string contains `1..512` ASCII bytes and no more than 32 segments;
- the string contains no query, fragment, percent escape, backslash, NUL, empty segment, `.` segment, `..` segment, or trailing slash;
- a literal segment contains one or more ASCII characters from `[A-Za-z0-9._~-]`;
- a parameter segment is exactly `{` + a parameter name + `}`;
- a parameter name matches `[a-z][a-z0-9_]{0,63}`;
- parameter names are identity-neutral for overlap comparison;
- the root identifies itself and every descendant route beneath it.

Profiles: base
Verified by: EXT-AC-022, EXT-AC-023, EXT-AC-082

**EXT-REQ-070**
Core 01 MUST adopt `route_family_overlap_v1` with this algorithm:

1. parse both roots under `route_family_template_v1`;
2. compare segments from the beginning through the shorter segment count;
3. two compared segments are compatible when they are equal literals or either segment is a parameter;
4. if any compared segments are incompatible, the roots do not overlap;
5. if all compared segments are compatible, the roots overlap because an equal-length path or a descendant of the shorter root can match both.

Two roots that overlap under this algorithm MUST NOT coexist in the combined Base and extension route-family registry.

Profiles: base
Verified by: EXT-AC-022, EXT-AC-023

**EXT-REQ-210**
Core 01 MUST produce one canonical `cartulary.base_route_reservation_registry.v3` object containing exactly:

- `schema_id`, exactly `cartulary.base_route_reservation_registry.v3`;
- `reservations[]`.

Each `reservations[]` row MUST contain exactly:

- `reservation_id`;
- `path_template`;
- `match_scope`;
- `owner_id`.

`reservation_id` MUST satisfy the public schema-ID scalar contract. `path_template` MUST satisfy `route_family_template_v1`. `match_scope` MUST equal `exact` or `descendants`. `owner_id` MUST equal `core01`; the reservation is an operational routing fact, not a requirement locator. Rows MUST reject duplicate reservation IDs and duplicate `(path_template, match_scope)` tuples and sort by `path_template`, then `match_scope`, then `reservation_id`, all by ascending UTF-8 bytes.

The registry reserves path namespaces independently of HTTP method. An `exact` row reserves the named path for every method. A `descendants` row reserves the named path and every descendant path. For overlap comparison, a literal segment is compatible only with the same literal; a parameter segment is compatible with every legal literal or parameter segment in contract major `1`. The closed overlap matrix is Table 13-B.

**Table 13-B. Base route-reservation overlap matrix**

| Left scope | Right scope | Collision condition |
| --- | --- | --- |
| `exact` | `exact` | Same segment count and every segment compatible. |
| `exact` | `descendants` | The exact path has at least the root segment count and its prefix is compatible with the descendant root. |
| `descendants` | `exact` | Symmetric to the prior row. |
| `descendants` | `descendants` | Either root is a compatible prefix of the other. |

Every extension `route_family` is treated as `descendants`. `validate_extension_registry_collisions_v1` MUST consume only the digest-bound Base registry imported by EXT-REQ-174 when evaluating `base_route_capture`. Parsing Core prose, reflecting a running router, enumerating handlers, or scanning OpenAPI output MUST NOT create the normative reservation set. Runtime route enumeration MAY provide parity evidence only. Omission behavior: when enumeration is not performed, route-collision admission remains unchanged and uses only the canonical Base registry.

The Base registry MUST cover every current Base public path namespace exactly once and MUST contain no extension-owned namespace. A broad descendant reservation MUST NOT capture an intentionally extensible incident root. Its canonical digest MUST appear in the dependency snapshot, registry-integrity object, and drift validation.

Profiles: base
Verified by: EXT-AC-107

**EXT-REQ-071**
Collision detection MUST compare normalized owner declarations, not visible labels, implementation package names, database tables, generated type names, or array positions. A collision MUST fail before any requested profile performs profile-local preflight or migration.

Profiles: base
Verified by: EXT-AC-021, EXT-AC-022

**EXT-REQ-072**
Registry collision output MUST use `cartulary.extension_startup_finding.v1` and the grouping rules in EXT-REQ-185. After grouping, findings MUST sort by:

1. `path` ascending UTF-8 bytes;
2. `reason_code` ascending UTF-8 bytes;
3. canonical `details` bytes under `extension_registry_canonical_json_v1`.

A route-overlap pair MUST be emitted only once with the lexically smaller route-family string first. A duplicate scalar identity MUST produce one grouped finding containing every conflicting profile ID. A collision output MUST NOT depend on owner-fragment order, hash-map order, search ranking, or the first conflict encountered.

Profiles: base
Verified by: EXT-AC-004, EXT-AC-021, EXT-AC-083, EXT-AC-084

# 14. Contract, document, capability, and state compatibility

**EXT-REQ-073**
The subsystem MUST keep the version families in Table 14-A distinct. An implementation MUST NOT infer one version from another. `document_version` MUST use exactly three dot-separated base-10 integers `MAJOR.MINOR.PATCH`, each in `0..2147483647`, with no leading zero except `0`, no `v` prefix, no prerelease suffix, and no build metadata.

Profiles: base
Verified by: EXT-AC-015, EXT-AC-018, EXT-AC-028

**Table 14-A. Version families**

| Version | Purpose | Public discovery | Primary owner |
| --- | --- | ---: | --- |
| `contract_major` | Public caller compatibility and dependency compatibility | Yes | Core 00 plus named profile owner |
| `document_version` | Human-readable specification revision | No | Named profile owner |
| `state_schema_version` | Interpretation of extension-owned durable state | No | Named profile owner plus this lifecycle contract |
| Schema or algorithm version suffix | Canonical member, byte, identity, or algorithm interpretation | Only when the public owner exposes the identifier | Owning schema or algorithm document |

**EXT-REQ-074**
A profile owner MUST classify every behavior-affecting change according to Table 14-B. A change not represented by one row is a specification defect and MUST NOT be released until this table or a narrower owner table classifies it.

Profiles: base
Verified by: EXT-AC-015, EXT-AC-018, EXT-AC-028, EXT-AC-050, EXT-AC-093

**Table 14-B. Required version action**

| Change class | Required action |
| --- | --- |
| Editorial correction with no observable effect | Increment document patch only. |
| Added test, fixture, or conformance evidence with no behavior change | Increment document patch only. |
| Implementation fix restoring already specified behavior | Increment document patch; no contract-major change. |
| New additive advertised capability | Increment document minor; retain contract major; advertise only when available. |
| New additive workspace or resource kind that compatible clients safely ignore and discovery explicitly advertises | Increment document minor; retain contract major. |
| New route beneath an already reserved route family with no changed existing route semantics | Increment document minor; retain contract major. |
| New optional response member accepted by the named tolerant consumer decoder | Increment document minor; retain contract major. |
| New optional request member | Retain major only when capability-advertised and clients send it only while advertised; otherwise increment contract major. |
| New error code for a new condition | Retain major only when an unknown-error fallback is normative and HTTP status, retryability, and existing condition mapping do not change. |
| Changed error code, HTTP status, retryability, precedence, or required details for an existing condition | Increment contract major. |
| New unreserved public route family | Increment contract major. |
| Removed, renamed, or semantically changed route, required field, workspace, resource kind, contribution, capability definition, public schema, or required job result | Increment contract major. |
| Changed default, limit, ordering, normalization, identity, digest, lifecycle, authorization, disclosure, audit behavior, persistence interpretation, or recovery behavior visible to callers | Increment contract major and every affected schema or algorithm ID. |
| Changed extension-owned persisted interpretation without a public behavior change | Increment state schema version; define a consecutive forward migration. |
| Changed persisted interpretation visible to callers | Increment state schema version and contract major. |
| Changed canonicalization or digest input | Introduce a new algorithm ID and every dependent digest or schema ID; do not reinterpret old bytes. |
| Changed published migration definition | Introduce a new migration ID and, when required, a later state version; reusing the old migration ID is forbidden. |
| Removed support for an advertised capability in a later deployment release | Increment contract major unless the capability owner explicitly defined revocability and the current request consistency rule. |

**EXT-REQ-075**
Clients and dependent profiles MUST determine compatibility from `contract_major` and advertised capabilities. They MUST NOT infer compatibility from `/api/v1`, route presence, document filename, document version, package version, implementation version, registry digest, or state schema version.

Profiles: base
Verified by: EXT-AC-015, EXT-AC-018, EXT-AC-026, EXT-AC-093

**EXT-REQ-076**
A runtime dependency requires exact contract-major equality. A range, minimum, maximum, wildcard, document-version comparison, or capability-based substitution is invalid in contract major `1`.

Profiles: base
Verified by: EXT-AC-018, EXT-AC-019

**EXT-REQ-077**
Capabilities are disabled in contract major `1`. A capability owner fact, descriptor member, implementation binding, client-support row, discovery item, resolved claim value, or other generated or runtime capability array MUST be present where its schema requires the member and MUST equal `[]`. Any nonempty capability fact or array MUST fail generation or startup as applicable. Any public, browser, operator, or internal attempt to activate a capability MUST fail without side effects using exact reason code `extension_capability_not_supported`; it MUST NOT be dispatched, ignored as successful, or translated into profile behavior. A later capability model requires an adopted owner contract defining execution, authorization, lifecycle, compatibility, and conformance before any nonempty value is admitted.

Profiles: base
Verified by: EXT-AC-017, EXT-AC-029, EXT-AC-080, EXT-AC-157

**EXT-REQ-078**
Removing support for an advertised capability from a running deployment requires restart and a new discovery result. A request admitted while the capability was advertised MUST use the owning route's ordinary consistency and job semantics; the subsystem MUST NOT silently change the claim set or reinterpret the request as another capability.

Profiles: base
Verified by: EXT-AC-054

**EXT-REQ-079**
A stored state version greater than the packaged `current_state_version`, lower than `minimum_migratable_state_version`, separated by a missing consecutive migration, or associated with another `migration_lineage_id` MUST be incompatible and MUST block the profile claim before profile mutation.

Profiles: base
Verified by: EXT-AC-028, EXT-AC-044, EXT-AC-045, EXT-AC-046, EXT-AC-086

**EXT-REQ-196**
Every profile owner, Core companion, generated schema, implementation binding, and client compatibility registry MUST apply the same Table 14-B classification. Validation MUST fail when two typed artifacts classify the same change differently or when a behavior-affecting change lacks the required specification, contract, state, schema, or algorithm version action.

Profiles: base
Verified by: EXT-AC-093

# 15. Public extension discovery integration

**EXT-REQ-080**
Core 01 MUST expose one generic producer item schema named `cartulary.extension_discovery_item.v1` containing exactly the members in Table 15-A. Profile-specific discovery item shapes are invalid.

Profiles: base
Verified by: EXT-AC-024, EXT-AC-025, EXT-AC-026, EXT-AC-092

**Table 15-A. `cartulary.extension_discovery_item.v1` strict producer schema**

| Member | Type | Required behavior |
| --- | --- | --- |
| `profile_id` | String | Exact recognized identity. |
| `claimable` | Boolean | Exact Core 00 value. |
| `claimed` | Boolean | `true` only when present in the resolved claim set. |
| `contract_major` | Integer or `null` | Exact Core 00 value; `null` for a recognized profile without a current claimable contract. |
| `route_families[]` | Array of strings | All reserved roots, including while inactive. |
| `workspace_keys[]` | Array of strings | All declared workspace identities, including while inactive. |
| `capabilities[]` | Array of strings | Currently admitted capabilities; empty while inactive. |

**EXT-REQ-081**
`GET /api/v1/extensions` MUST return every recognized profile ordered by ascending UTF-8 bytes of `profile_id`. The item count MUST be `0..256`. Every nested set-like array MUST be unique and ordered by ascending UTF-8 bytes. Pagination remains unsupported under the Core 01 singleton-discovery contract. The route requires a current authenticated session, requires no incident membership, and requires no `deployment_admin` capability. Exceeding the item bound MUST fail; truncation is forbidden.

Profiles: base
Verified by: EXT-AC-024, EXT-AC-025, EXT-AC-082

**EXT-REQ-082**
Reserved route families and workspace keys MUST remain present while a profile is inactive. Their presence reserves stable identity and dispatch only; it MUST NOT expose owner resources, authorize the caller, start workers, or render an extension workspace.

Profiles: base
Verified by: EXT-AC-016, EXT-AC-027, EXT-AC-028, EXT-AC-034

**EXT-REQ-083**
The public discovery item MUST NOT contain `document_version`, singular `route_root`, implementation package version, build revision, stored state version, registry digest, secret-reference names, provider metadata, live resource counts, incident data, table names, or configuration values.

Profiles: base
Verified by: EXT-AC-026, EXT-AC-030, EXT-AC-069, EXT-AC-092

**EXT-REQ-084**
`claimed=true` means only that startup admission succeeded for the profile. It MUST NOT imply that any resource exists, that any capability is available unless advertised, or that the current caller is authorized for every route or incident workspace.

Profiles: base
Verified by: EXT-AC-024, EXT-AC-032

**EXT-REQ-085**
Compatible clients MUST process discovery only through `decode_extension_discovery_item_v1` from EXT-REQ-194. They MUST NOT treat an unknown profile, member, capability, or workspace as a Base workbook surface, Core record, route authorization grant, or executable instruction.

Profiles: base
Verified by: EXT-AC-023, EXT-AC-039, EXT-AC-091

**EXT-REQ-086**
For the coordinated adoption baseline, the `network_flow_activity` discovery item MUST report `claimable=true`, `contract_major=11`, the reserved Network Flow route family, `workspace_keys=["network_analysis"]`, and `capabilities=[]` whether claimed or unclaimed; only `claimed` changes with the resolved claim set.

Profiles: base, network_flow_activity
Verified by: EXT-AC-003, EXT-AC-016, EXT-AC-027, EXT-AC-028, EXT-AC-029

**EXT-REQ-194**
The current server producer and compatible client decoder MUST be intentionally asymmetric:

- a current v1 producer MUST emit exactly the seven Table 15-A members and no unknown member;
- `decode_extension_discovery_item_v1` MUST accept unknown additive members while enforcing every known v1 member.

`decode_extension_discovery_item_v1` MUST:

1. reject invalid UTF-8, invalid JSON, duplicate members, or a non-object item;
2. require every known v1 member;
3. validate the exact type, nullability, grammar, bound, uniqueness, and ordering of every known member;
4. ignore unknown additional members after the enclosing Core response byte limit is enforced;
5. never treat an unknown member as a route, component, callback, schema, authorization fact, or executable instruction;
6. pass known values to the unknown-value matrix in §18;
7. treat a missing or malformed known member as an invalid complete discovery response;
8. on an invalid complete discovery response, expose no extension workspace or action from that response and continue the Base workbook through the Core 03 Base fallback surface.

A tolerant decoder MUST NOT repair a malformed known member, infer a missing field, or accept duplicate members using first-wins or last-wins parser behavior.

Profiles: base
Verified by: EXT-AC-091

**EXT-REQ-195**
The coordinated discovery transition MUST retain the existing Core 01 members `profile_id`, `claimed`, and `route_families[]` unchanged and add exactly:

- `claimable`;
- `contract_major`;
- `workspace_keys[]`;
- `capabilities[]`.

The transition is additive on `/api/v1/extensions`; no public v2 route is created by this revision. Core 01 remains the discovery owner. The Network Flow Activity owner MUST remove its competing `document_version` and singular `route_root` discovery requirements and MUST import `cartulary.extension_discovery_item.v1`. A server MUST NOT emit both the generic item and a profile-local discovery variant.

This requirement resolves the prior owner contradiction in favor of the Core 01 generic discovery owner. A repository MUST NOT adopt this NLSpec while the competing Network Flow item remains normative.

Profiles: base, network_flow_activity
Verified by: EXT-AC-092

**EXT-REQ-231**
The generic seven-member discovery item is the sole discovery contract. Network
Flow Activity's current contract major, declared by its adopted NF-REQ-006a,
MUST be projected atomically through Core 00 recognition, owner fragments, dependency
snapshots, descriptors, implementation bindings, client support, and behavioral
verification routing. Network Flow Activity owns its current semantic-query,
effective-limit, time-bucket and graph schema contracts; this shared owner does
not retain a predecessor query union or schema version. A client that does not
support the current adopted major omits the workspace. A profile-local
item, dual decoder, compatibility alias, or partial major update is invalid.

Profiles: base, network_flow_activity
Verified by: EXT-AC-110

# 16. Closed contribution-point registry

**EXT-REQ-087**
An extension MUST integrate with shared application owners only through one of the contribution kinds in Table 16-A. An unknown contribution kind is invalid and MUST block registry validation.

Profiles: base
Verified by: EXT-AC-021, EXT-AC-031, EXT-AC-070

**Table 16-A. Current contribution kinds**

| `kind` | Required target | Target grammar | Primary shared owner registry | `binding_requirement` |
| --- | --- | --- | --- | --- |
| `http_route_family` | `route_family` | `route_family_template_v1` | Core 01 route-family registry | `handler` |
| `incident_workspace` | `workspace_key` | Table 4-B | Core 01/Core 03 workspace registry | `handler` |
| `deployment_admin_panel` | `panel_key` | Table 4-B | Core 01/Core 04 administration-panel registry | `handler` |
| `authentication_entry` | `entry_key` | Table 4-B | Core 01/Core 04 authentication-entry registry | `handler` |
| `import_target` | `target_kind` | Table 4-B | Core 01 Imports target registry | `participant` |
| `extension_resource_kind` | `resource_kind` | Table 4-B | Named profile resource-kind registry | `none` |
| `websocket_invalidation` | `resource_kinds[]` | Table 4-B extension resource kind | Core 01/Core 03 invalidation registry | `participant` |
| `job_resource_ref_kind` | `resource_ref_kind` | Table 4-B | Core 01 common-job reference registry | `none` |
| `cross_owner_transaction_participant` | `participant_id` | Table 4-B | Invoking owner transaction-participant registry | `participant` |
| `snapshot_reporting_participant` | `participant_id` | Table 4-B | Snapshot and Reporting participant registry | `participant` |
| `incident_portability_participant` | `participant_id` | Table 4-B | Incident Portability participant registry | `participant` |

The closed `binding_requirement` values are `none`, `handler`, `participant`, and `worker`. A later contribution kind MAY use `worker` only after this table defines its owner registry and observable invocation contract. Omission behavior: no current contribution kind uses `binding_requirement='worker'`.

**EXT-REQ-088**
Every contribution declaration MUST contain exactly `kind`, `contribution_id`, and the kind-specific members in Table 16-B. Members belonging only to another variant are invalid.

Profiles: base
Verified by: EXT-AC-008, EXT-AC-021

**Table 16-B. Contribution declaration variants**

| `kind` | Additional exact members |
| --- | --- |
| `http_route_family` | `route_family` |
| `incident_workspace` | `workspace_key` |
| `deployment_admin_panel` | `panel_key` |
| `authentication_entry` | `entry_key` |
| `import_target` | `target_kind`, `facade_binding_id` |
| `extension_resource_kind` | `resource_kind` |
| `websocket_invalidation` | `resource_kinds[]` |
| `job_resource_ref_kind` | `resource_ref_kind` |
| `cross_owner_transaction_participant` | `participant_id`, `participant_contract_ref`, `participant_contract_sha256` |
| `snapshot_reporting_participant` | `participant_id`, `participant_contract_ref`, `participant_contract_sha256` |
| `incident_portability_participant` | `participant_id`, `participant_contract_ref`, `participant_contract_sha256` |

The byte size of one contribution object MUST be measured by serializing that object in isolation under `extension_registry_canonical_json_v1`, including the required final LF. That byte size MUST be `1..16384`. `contributions[]` MUST contain `0..64` items. `websocket_invalidation.resource_kinds[]` MUST contain `1..64` items. A contribution that has no target items MUST be omitted rather than emitted with an empty required collection.

For `import_target`, `facade_binding_id` MUST satisfy the public schema-ID scalar grammar,
MUST use the owning profile prefix, and MUST resolve exactly once in the Core Imports analytical
binding input set. Two import-target contributions MUST NOT name the same binding, and one binding
MUST NOT select more than one target.

**EXT-REQ-089**
For every contribution declaration:

- `contribution_id` MUST use the owning profile prefix;
- the target token MUST satisfy the exact grammar named by Table 16-A;
- the target MUST resolve exactly once in the shared owner registry named by Table 16-A;
- zero target matches and multiple target matches are registry errors;
- the named profile contract MUST define its behavior;
- the shared owner MUST admit the contribution before this NLSpec is adopted or the profile becomes claimable;
- the implementation binding MUST satisfy the Table 16-A binding requirement.

Profiles: base
Verified by: EXT-AC-021, EXT-AC-031, EXT-AC-073, EXT-AC-080

**EXT-REQ-090**
The current revision MUST NOT expose a generic callback bus, arbitrary `before` or `after` hook, mutation-cancellation hook, HTTP middleware hook, database trigger registry, reflection-discovered lifecycle hook, arbitrary event subscriber, arbitrary browser component injection point, or runtime contribution-registration API.

Profiles: base
Verified by: EXT-AC-038, EXT-AC-070

**EXT-REQ-091**
A contribution declaration is metadata only. The implementation binding supplies packaged behavior, and the shared owner controls invocation. Deployment configuration, incident data, reference-pack content, owner-fragment content, and browser input MUST NOT supply contribution callbacks or executable functions.

Profiles: base
Verified by: EXT-AC-031, EXT-AC-070

**EXT-REQ-092**
An `import_target` contribution MUST name exactly one `facade_binding_id` that resolves to a valid
`cartulary.imports.analytical_facade_binding.v1` with the same `target_kind`, owning profile, and
contract major. The binding supplies the Core semantic slots and references target-owned exact
mapping, preview, apply, result, error, translation, and unit-commit contracts; it is not a
callback or executable contribution. The Import owner MUST NOT write extension-owned tables
directly or duplicate the target payload members. A target unavailable because its profile,
binding, schema, translator, facade implementation, or required transaction participant is
inactive or invalid MUST fail rather than fall back to another target.

Profiles: import, network_flow_activity
Verified by: EXT-AC-031, EXT-AC-055, EXT-AC-056, EXT-AC-057

**EXT-REQ-093**
A `websocket_invalidation` contribution MUST use the Core 01 `extension_resource_changed` envelope. It MUST NOT create a second read API, transmit raw resource values, or identify an extension resource by a Core `record_id`, visible label, route, or storage name.

Profiles: base
Verified by: EXT-AC-039, EXT-AC-059

**EXT-REQ-094**
A `snapshot_reporting_participant`, `incident_portability_participant`, or `cross_owner_transaction_participant` MUST be typed and owner-admitted. `participant_contract_ref` MUST equal the current typed contract schema ID and resolve, together with `profile_id` and `participant_id`, to the exact packaged shared-interface specialization or typed source contract; `participant_contract_sha256` MUST match its canonical bytes. The profile claim alone MUST NOT authorize implicit data discovery, serialization, rendering, transport, or cross-owner mutation.

Profiles: base
Verified by: EXT-AC-033, EXT-AC-034, EXT-AC-035, EXT-AC-061, EXT-AC-062, EXT-AC-063

# 17. Route-family and dispatch integration

**EXT-REQ-095**
An extension profile MUST use separate route families under `/api/v1`. It MUST NOT overload Base workbook routes, reinterpret an existing Base request body, or intercept a Base route through middleware or fallback dispatch.

Profiles: base
Verified by: EXT-AC-022, EXT-AC-023, EXT-AC-031

**EXT-REQ-096**
Core 01 REQ-01-547/548 owns path classification and dispatch precedence. After common process admission, Extensions MUST use this order:

1. original Base-route match without structural path rewriting;
2. reserved inactive extension-family match in either the original or structurally cleaned escaped path;
3. claimed extension-family handling only when neither path form matches an inactive family;
4. ordinary unknown route.

A reserved inactive match covers both `unclaimed` and `recognized_unclaimable`. It MUST return HTTP `404` with `error.code='extension_profile_not_claimed'` under the Core common error envelope. An inactive match wins over a different claimed-family match in the other path form, in either traversal direction and for every HTTP method and caller. The response identifies a matching inactive profile and family. No claimed-family authentication, authorization, redirect or operation dispatch may occur first. A cleaned path targeting Base does not gain original Base-route precedence. Public route dispatch MUST NOT expose a separate invented read-only or retired route mode. Claimability remains visible through discovery and startup configuration diagnostics.

Profiles: base
Verified by: EXT-AC-031, EXT-AC-032, EXT-AC-033, EXT-AC-087

**EXT-REQ-097**
A reserved inactive match MUST occur before family-specific authentication beyond the common route envelope, authorization, incident lookup, path-parameter validation, request-body validation, idempotency lookup, cursor validation, resource lookup, job admission, secret resolution, or external dependency access. Matching imports Core 01 REQ-01-547's original and structurally cleaned escaped-path classification before redirects; this does not authorize URL rewriting or a claimed-family compatibility alias.

Profiles: base
Verified by: EXT-AC-031

**EXT-REQ-098**
After EXT-REQ-096 excludes inactive-family matches in both path forms, a claimed-family request MUST proceed to the named profile's ordinary authentication, authorization, validation, resource visibility, capability, and error-precedence contract. Reference Pack imports Core 01 §17.4 for its family gate and subsequent method, CSRF and query admission; Extensions does not duplicate that policy. It MUST NOT return `extension_profile_not_claimed` because the family has no resources, the caller lacks authorization, one capability is unavailable, or an external dependency failed.

Profiles: base
Verified by: EXT-AC-032, EXT-AC-033

**EXT-REQ-099**
A profile-local error-precedence table applies only after claimed-family dispatch. The current Network Flow Activity owner MUST remove its local inactive-profile precedence row and import Core 01 dispatch.

Profiles: base, network_flow_activity
Verified by: EXT-AC-033, EXT-AC-072

# 18. Extension workspace and client behavior

**EXT-REQ-100**
An extension workspace identity MUST use the Core 01 `sheet_ref.kind='extension_workspace'` shape with exact `extension_profile_id` and `workspace_key`. It MUST NOT use `id`, `view_schema_id`, `saved_view_id`, visible label, icon, route, component name, or inner-tab label as identity.

Profiles: base
Verified by: EXT-AC-034, EXT-AC-040

**EXT-REQ-101**
The workbook shell MUST render an extension workspace entry only when the exact identity is present in the deterministic intersection defined by EXT-REQ-212. Local component presence, route success observed earlier, cached membership, visible label, or discovery alone MUST NOT satisfy that intersection.

If the identity is absent from the intersection, the entry MUST be omitted. Explicit launch and persisted-pointer handling MUST follow EXT-REQ-197 and the Core 01/Core 03 fallback algorithm.

Profiles: base
Verified by: EXT-AC-034, EXT-AC-038, EXT-AC-093

**EXT-REQ-211**
Every packaged browser build MUST contain one canonical `cartulary.client_extension_support_registry.v1` object containing exactly:

- `schema_id`, exactly `cartulary.client_extension_support_registry.v1`;
- `client_build_id`;
- `client_build_class`, exactly `standard`;
- `asset_set_sha256`;
- `profiles[]`.

`client_build_id` MUST contain `1..160` ASCII bytes and match `[A-Za-z0-9][A-Za-z0-9_.:-]{0,159}`. It has no default and MUST identify one immutable packaged browser build. `asset_set_sha256` MUST be a SHA-256 digest string and MUST equal `client_asset_set_sha256_v1` from EXT-REQ-220.

Each `profiles[]` row MUST contain exactly:

- `profile_id`;
- `supported_contract_majors[]`;
- `workspace_keys[]`;
- `capability_ids[]`;
- `public_schema_ids[]`.

`client_build_class` has no omission default; `standard` is the only admitted build class in this revision. `profiles[]` MUST contain `0..256` rows, reject duplicate profile IDs, and sort by ascending UTF-8 bytes of `profile_id`. A row is required for every canonical descriptor with `claimable=true` and a nonempty `workspace_keys[]`; omission of any such row is invalid. Omission of a row for a claimable profile without a workspace means that browser build supports no contract major, capability, or public schema for that profile. A profile row is valid only when the canonical descriptor has `claimable=true` and a non-null `contract_major`; a recognized-unclaimable profile MUST be omitted. In contract major `1`, each `supported_contract_majors[]` array MUST contain exactly one positive integer equal to the canonical descriptor's current `contract_major` for that profile. Supporting more than one profile contract major in one browser build is future-only until a later revision defines digest-bound historical owner inputs and decoder-selection behavior. `workspace_keys[]` MUST exactly equal the descriptor workspaces for every required row and contain `0..64` values; `capability_ids[]` MUST equal `[]`; `public_schema_ids[]` MUST contain `0..256` values. Each array must reject duplicates and sort by ascending UTF-8 bytes. The required Network Flow row MUST select contract major `11` and workspace `network_analysis` exactly. The required Snapshot and Reporting row MUST select contract major `3` and workspace `report_builder` exactly.

The registry declares semantic support only. It MUST NOT contain React component names, source-package paths, chunk names, URLs, DOM selectors, display labels, icons, or callback identifiers. It MUST serialize under `extension_registry_canonical_json_v1`, contain `1..1048576` canonical bytes, and have digest `extension_client_support_registry_sha256_v1`. Build validation MUST fail when the registry advertises a profile absent from the canonical extension registry; when its one supported major differs from the canonical descriptor; when it advertises a workspace, capability, or public schema absent from that descriptor; when packaged assets do not match `asset_set_sha256`; or when an implementation binding claims client participation absent from this registry.

Profiles: base
Verified by: EXT-AC-108, EXT-AC-156

**EXT-REQ-220**
Every packaged browser build MUST produce one canonical `cartulary.client_asset_set_manifest.v1` object containing exactly:

- `schema_id`, exactly `cartulary.client_asset_set_manifest.v1`;
- `assets[]`.

Each `assets[]` row MUST contain exactly:

- `logical_path`;
- `byte_length`;
- `sha256`.

The manifest MUST enumerate every immutable regular file that the packaged application can serve through its static browser-asset mapping, including static HTML, JavaScript, CSS, fonts, images, and other browser-consumable bytes. A file absent from the serving mapping MUST NOT appear. A served source map or debug asset MUST appear; omitting it from the production package is the only way to omit it from the manifest.

`logical_path` MUST be a repository-independent POSIX path relative to the browser asset root, contain `1..512` UTF-8 bytes, and reject a leading slash, backslash, NUL, empty segment, `.`, `..`, duplicate normalized path, symlink, and non-regular file. `byte_length` MUST equal the exact file length and be a JSON integer in `0..1073741824`. `sha256` MUST hash the exact raw file bytes. Rows MUST sort by ascending UTF-8 bytes of `logical_path`.

The client support registry and the asset-set manifest themselves MUST be packaged as application contract artifacts outside the static browser-asset mapping and MUST NOT appear in `assets[]`; this prevents a digest cycle. A dynamically generated browser-bootstrap response that carries their values is not a static asset and MUST NOT be included. Every static byte referenced by such a bootstrap response remains included through its own row.

`client_asset_set_sha256_v1` MUST equal the lowercase SHA-256 digest of the manifest's canonical byte form under `extension_registry_canonical_json_v1`. Build and startup validation MUST verify every listed raw file against its row, reject an extra served static file, reject a missing listed file, and require the client support registry's `asset_set_sha256` to equal this digest. The manifest MUST contain `1..16777216` canonical bytes and `1..65536` asset rows. A packaged browser build with no served static asset is invalid under the current Core 01 packaged-browser boundary.

Profiles: base
Verified by: EXT-AC-108, EXT-AC-127

**EXT-REQ-212**
Core 01 MUST add one required `data.extension_workspace_availability` member to the successful common response envelope for:

```text
GET /api/v1/incidents/{incident_id}/workbook-startup
```

The member MUST conform to `cartulary.extension_workspace_availability.v1` and contain exactly:

- `schema_id`, exactly `cartulary.extension_workspace_availability.v1`;
- `incident_id`, exactly the addressed incident identity;
- `workspaces[]`.

`workspaces[]` MUST always be present and contain `0..64` closed rows. Each row MUST contain exactly:

- `extension_profile_id`;
- `workspace_key`.

Rows MUST reject duplicate identities and sort by `extension_profile_id`, then `workspace_key`, ascending UTF-8 bytes. The response MUST include a row only when the profile is in the resolved claim set and the current caller is authorized at response construction time to open that workspace shell for the addressed incident. The object MUST disclose no denial reason, required role, hidden resource count, or profile-local authorization detail.

`workspaces[]` MUST be present even when empty. Every successful response from this route MUST use `Cache-Control: no-store`; an ETag validator, `If-None-Match` reuse, and HTTP `304` response are forbidden. An error response MUST use the Core error envelope and MUST NOT carry `extension_workspace_availability`. An older compatible client that does not know the additive member MUST ignore it under the Core tolerant-consumer rule.

The client MUST compute:

```text
renderable_extension_workspaces =
    discovered claimed workspace identities
    INTERSECT client-supported profile-major workspace identities
    INTERSECT extension_workspace_availability.workspaces
```

The intersection is by exact `(extension_profile_id, workspace_key)`. A client version that requires the member MUST treat a missing member, malformed object, incident mismatch, stale response, or invalid client-support registry as an extension protocol defect: it MUST clear incident-local extension state, hide every extension workspace, retain Base behavior, and MUST NOT enter an automatic retry loop. A later explicit user action or a Core 03 current-authorization invalidation event MAY initiate one new workbook-startup request; when neither occurs, no request is initiated. Discovery does not authorize a workspace, and hiding a workspace does not replace route-time authorization.

For each `(client_instance_id, incident_id)`, the client MUST maintain:

- `extension_availability_epoch_id`, exactly 64 lowercase hexadecimal characters generated from 32 cryptographically secure random bytes; and
- `extension_availability_generation`, an unsigned 64-bit integer initialized to `0`.

Generation reservation is one linearizable client-local operation. Before a workbook-startup request, before every HTTP request initiated from an extension route contribution for extension workspace or resource state, and immediately upon any current-authorization invalidation affecting that incident, the client MUST atomically reserve exactly one next generation and tag all resulting local request work with the reserved `(extension_availability_epoch_id, extension_availability_generation)` tuple. Concurrent reservations MUST produce distinct, strictly increasing generations in reservation order. A response is eligible to update client state only when both tagged values equal the current tuple; an eligible response MUST then be processed under its owner response contract. A response tagged with another epoch or a lower generation MUST be ignored without rendering, caching, queue replay, draft mutation, or automatic retry.

On a reservation when the current generation equals `18446744073709551615`, the same linearizable operation MUST generate a new epoch ID, reset the generation to `1`, clear incident-local extension state, and return that new tuple; no request may observe an intermediate old-epoch generation or duplicate generation. It MUST NOT change `client_instance_id`. The epoch and generation are local-only, non-authorizing, non-persisted across a client-instance restart, and never transmitted. If secure randomness is unavailable when an epoch is required, the client MUST disable extension rendering for that client instance and retain Base behavior.

An explicit launch, home, default, presence, or deep-link target absent from the intersection MUST use the Core 03 unavailable-target fallback. When authorization is lost while a workspace is open, the client MUST advance the tuple, discard loaded profile data, invalidate every pending extension-route result tagged with an older tuple, ignore every later response from that tuple, remove the workspace from navigation, execute Base fallback, and retain no cached content that can be reopened without a new authorized response. The client MAY additionally issue transport-level cancellation; omission means tuple invalidation and response discard remain mandatory.

Epoch creation, rollover, invalidation, and extension fallback MUST preserve the Core WebSocket resume identity, `client_instance_id`, Base drafts, and the Core pending queue. Extension state MUST NOT be stored in or recovered from those Base or transport identities.

Profiles: base
Verified by: EXT-AC-109, EXT-AC-139, EXT-AC-156

**EXT-REQ-102**
An extension workspace is not a Base built-in tab, `view_schema`, system view, saved view, or member of the Base surface registry. Claiming any profile MUST NOT change the five Base built-in tabs or the canonical Base `view_schema_id` ordering.

Profiles: base
Verified by: EXT-AC-035, EXT-AC-059

**EXT-REQ-103**
Packaged extension UI assets MAY be code-split. Omission behavior: when they are not code-split, they remain packaged local assets and MUST still perform no profile work merely because the Base workbook opens. Opening an incident workbook or switching among Base surfaces MUST NOT require loading extension resource data, starting profile-specific browser polling, calling extension external services, or waiting for extension route responses.

Profiles: base
Verified by: EXT-AC-036, EXT-AC-037, EXT-AC-042

**EXT-REQ-104**
Extension resource loading MUST begin only after the user selects the extension workspace or invokes an explicit extension action that requires the resource. Discovery metadata MAY be loaded during ordinary application bootstrap. Omission behavior: when discovery is not loaded at bootstrap, the client MUST load and validate it before presenting extension navigation.

Profiles: base
Verified by: EXT-AC-036, EXT-AC-037

**EXT-REQ-105**
When extension work cannot complete immediately, the UI MUST display the exact user-facing semantic state defined by the named profile owner or common job contract. A claimable profile that exposes long-running work MUST define that state vocabulary and every transition that can reach it. The UI MUST NOT invent an undeclared state or expose reducers, RPC method names, queue internals, storage keys, SQL, object-store paths, or synchronization implementation details as user-facing status.

Profiles: base
Verified by: EXT-AC-036, EXT-AC-039

**EXT-REQ-106**
Client cleanup MUST distinguish authoritative server cache, derived cache, cursor or continuation state, pending request, queued mutation, optimistic mutation, and unsent user edit. The exact consequences are defined by EXT-REQ-201. A client MUST NOT use the phrase `pending owner data` as an untyped cleanup category.

Profiles: base
Verified by: EXT-AC-038, EXT-AC-039, EXT-AC-096

**EXT-REQ-107**
Unknown future profiles, capabilities, workspace keys, discovery members, error codes, extension resource kinds, and invalidation reasons MUST follow EXT-REQ-197. They MUST NOT fail the Base workbook or WebSocket solely because they are unknown, and they MUST NOT be executed or treated as authorization.

Profiles: base
Verified by: EXT-AC-023, EXT-AC-039, EXT-AC-093

**EXT-REQ-108**
Current extension workspaces MUST NOT use `field_key` in presence or startup identity. A later writable extension-workspace field contract requires an explicit Core 01 amendment and a new profile contract major when it changes public interaction semantics.

Profiles: base
Verified by: EXT-AC-040

**EXT-REQ-109**
An extension MUST NOT introduce mandatory checklists, challenge-and-response prompts, approval dialogs, detached forms, external lookups, or profile configuration steps into ordinary Base row creation, inline edit, paste, correction, or rough capture.

Profiles: base
Verified by: EXT-AC-036, EXT-AC-039

**EXT-REQ-197**
A client that recognizes `profile_id` but does not support the discovered `contract_major` MUST enter state `unsupported_contract_major` for that profile. In that state it MUST:

- omit every profile workspace and action;
- make no profile route call;
- decode no extension resource body;
- discard profile-scoped cursors, query results, graph results, cached resources, selections, optimistic mutations, and queued mutations;
- preserve server-side workbook home and default pointers unchanged;
- execute the Core 03 Base fallback surface algorithm for an explicit, home, default, presence, or deep-link target;
- present a safe `extension_version_unsupported` state only when a user explicitly attempts to open the profile.

Unknown values MUST follow Table 18-A.

Profiles: base
Verified by: EXT-AC-093

**Table 18-A. Unknown-value handling**

| Unknown value | Required client behavior |
| --- | --- |
| Unknown `profile_id` in valid discovery | Ignore behaviorally after validating the generic item. |
| Unknown discovery member | Ignore under `decode_extension_discovery_item_v1`. |
| Unknown capability ID | Do not expose or invoke the capability. |
| Unknown workspace key | Do not render or navigate to the workspace. |
| Unknown public error code | Render generic failure from HTTP status and `retryable`; do not branch on message text. |
| Unknown invalidation reason for a known resource kind | Treat as `invalidate`, purge that resource's derived state, and refetch after current authorization succeeds. |
| Unknown resource kind for a known profile | Purge all cached resource, cursor, query, graph, and selection state for that profile; refetch discovery; infer no Core resource effect. |
| Unknown profile in a WebSocket event | Validate the generic envelope, advance the replay high-water mark, and ignore the event behaviorally. |
| Known profile with unsupported contract major | Apply `unsupported_contract_major`; do not process the event semantically. |
| Unknown contribution metadata in runtime data | Reject; contribution metadata is not a compatible public runtime extension container. |

**EXT-REQ-201**
The client state categories and cleanup behavior in Tables 18-B and 18-C are closed.

Profiles: base
Verified by: EXT-AC-096

**Table 18-B. Client state categories**

| Category | Definition |
| --- | --- |
| `authoritative server cache` | Last successfully authorized server resource representation retained by the client. |
| `derived cache` | Client-computed query, graph, grouping, display, or lookup state reproducible from authorized server data. |
| `cursor` | Opaque continuation or replay position bound to an authorized query or event stream. |
| `pending request` | Request transmitted or ready for transmission whose authoritative result is not known. |
| `queued mutation` | Mutation retained for automatic replay under the Core transient-failure queue contract. |
| `optimistic mutation` | Client-visible provisional effect awaiting authoritative acceptance. |
| `unsent user edit` | User-authored text or structured input not yet admitted as a queued mutation or server request. |

**Table 18-C. Client cleanup matrix**

| Condition | Authoritative and derived cache | Pending request, queued mutation, and optimistic mutation | Unsent user edit |
| --- | --- | --- | --- |
| Transient transport loss | Preserve. | Preserve and replay under the Core FIFO retry contract. | Preserve; replay only after it becomes an admitted mutation. |
| Session expired or revoked while current incident authorization has not been rederived | Hide protected state; preserve it only in volatile memory and never reveal it to a newly authenticated user before current authorization is rederived. | Pause; do not transmit or replay. | Preserve in volatile memory; no replay until reauthentication and reauthorization both succeed. |
| Write permission lost while read permission remains | Refresh authorized read state. | Cancel writes and remove optimistic effects. | Preserve as visibly non-authoritative, copyable draft; a fresh user action is required after write permission returns. |
| Complete incident read authorization lost | Purge all profile resources, labels, cursors, handles, query/graph state, selection, queues, optimistic effects, and drafts for that incident. | Cancel and do not replay. | Discard. |
| Resource-specific authorization lost or resource removed | Purge all state for the resource and dependent derived state. | Cancel resource-scoped work and do not replay. | Discard resource-scoped drafts. |
| Profile becomes inactive, retired, or unsupported on a new discovery/session boundary | Purge all profile-scoped resources, cursors, queues, optimistic effects, and drafts; execute Base fallback. | Cancel and do not replay. | Discard profile-scoped drafts. |
| Incident becomes closed | Preserve currently authorized read state. | Cancel writes and remove optimistic effects. | Preserve rejected drafts as locally visible and copyable; do not replay while closed or automatically after reopen. |
| Hard refresh, tab close, or browser restart | No durability guarantee in contract major `1`. | Terminate volatile work. | MAY be lost; omission behavior is no browser-local durable draft store. |

No matrix row authorizes client state to bypass route-time authorization. A client MUST NOT automatically replay a copy-only or closed-incident draft after permission or lifecycle state changes; a fresh user action is required.

# 19. Extension data ownership

**EXT-REQ-110**
Every profile that owns a durable resource or public interface MUST define, in its named owner contract:

- every public and internal owner interface that affects callers or shared owners;
- request and response schemas;
- omission, explicit-`null`, and default behavior;
- scalar, collection, byte, time, and work limits;
- stable resource identifier grammar and generation;
- normalization, canonicalization, ordering, pagination, and cursor behavior;
- incident-scoped or deployment-scoped ownership;
- authoritative fields and source of truth;
- mutable and immutable fields;
- optimistic concurrency and idempotency, or explicit unavailability of mutation;
- complete authorization and disclosure matrices;
- lifecycle states and complete transition matrix;
- delete, restore, supersession, retention, and purge behavior;
- error codes, reason codes, detail schemas, precedence, HTTP or internal status, and retryability;
- audit occurrences and safe fields;
- revision behavior or explicit absence of per-resource revisions;
- state schema version, migration lineage, state-presence declaration, and migration definitions;
- durable job kinds, proof, cancellation, reconciliation, and terminal result behavior;
- derived cache and projection status;
- object-storage use and publication boundary;
- client UI states and cleanup consequences;
- security, secret, trust, and egress behavior;
- backup and restore classification;
- portability and Snapshot/Reporting participation;
- current behavioral obligations and their primary-owner verification routes.

Profiles: base
Verified by: EXT-AC-059, EXT-AC-060, EXT-AC-061, EXT-AC-064, EXT-AC-073, EXT-AC-095

**EXT-REQ-111**
An extension-owned resource is not a Core record envelope, `view_schema`, saved view, system view, entity mention, indicator observation, evidence record, projection source record, or Base workbook surface unless the primary owner named in Table 1-A is amended explicitly.

Profiles: base
Verified by: EXT-AC-035, EXT-AC-059, EXT-AC-060

**EXT-REQ-112**
An extension MUST NOT directly write another owner's authoritative tables, Core projection tables, Core record envelopes, saved views, common job tables except through the common job interface, audit tables except through an admitted audit participant, or indicator state except through the Core indicator participant.

Profiles: base
Verified by: EXT-AC-031, EXT-AC-055, EXT-AC-058, EXT-AC-060

**EXT-REQ-113**
A cross-owner effect MUST use one typed owner façade or transaction participant declared by the shared owner. Parser-shaped rows, vendor-grid coordinates, filesystem paths, object-store keys, visible labels, or implementation-private storage DTOs MUST NOT cross that owner boundary as authoritative domain state.

Profiles: base
Verified by: EXT-AC-031, EXT-AC-055, EXT-AC-059

**EXT-REQ-114**
A profile MAY retain derived caches or projections only when its owner declares them rebuildable and non-authoritative. Omission behavior: when no derived state is declared, the profile retains authoritative state only. Backup, restore, portability, state-presence, and state-version admission MUST distinguish authoritative state from rebuildable state.

Profiles: base
Verified by: EXT-AC-061, EXT-AC-062, EXT-AC-063

Every `extension_versioned` profile owner MUST publish one `cartulary.extension_state_presence_manifest.v1` under §21. The manifest MUST use logical authoritative database-family and object-reference-family IDs, not physical table, bucket, key, or package names. Physical binding of those logical families remains implementation-support manifest data owned by the storage and backup implementation.

**EXT-REQ-200**
Each claimable profile MUST define its current behavior completely through adopted specification clauses and typed executable contracts. Reviewers MUST evaluate public interfaces, schemas, omission behavior, bounds, identities, ordering, authorization, concurrency, errors, lifecycle, jobs, migration, client states, security, audit, backup, portability, and reporting participation when applicable. This is a human specification-review obligation, not a generated coverage matrix.

Completeness MUST NOT be represented by a closure catalog, one-to-one requirement mapping, conformance manifest, checked-in pass status, or count of identifiers. Observable retained behavior is validated by direct production-facing tests or public verification targets. Behavior intentionally removed or moved to a future profile requires the owning specification change before executable coverage is removed.

Profiles: base
Verified by: behavior tests and owner review

**EXT-REQ-115**
An operation that commits extension state together with Core, import, job, audit, idempotency, indicator, release, portability, object-reference, or other owner state MUST define one final atomic database commit boundary.

Profiles: base
Verified by: EXT-AC-055, EXT-AC-056, EXT-AC-057, EXT-AC-058, EXT-AC-089

**EXT-REQ-116**
The final atomic commit MUST include every Table 20-A item whose inclusion condition evaluates true. Omitting such a participant is a contract defect; the implementation MUST fail before public resource publication rather than commit a partial result.

Profiles: base
Verified by: EXT-AC-055, EXT-AC-056, EXT-AC-058

**Table 20-A. Common final-commit participants**

| Participant | Inclusion condition |
| --- | --- |
| Extension resource mutation | The operation creates, updates, deletes, or binds an extension resource. |
| Core owner mutation | The operation changes Core source state. |
| Import session/unit state | The operation is admitted by the Import owner. |
| Idempotency success record | The public or owner route defines idempotency. |
| Common job terminal publication | The operation runs as a common job. |
| Extension job commit proof | The operation runs as a durable extension-owned or extension-producing job. |
| Domain audit outbox or occurrence | The owner requires a domain audit occurrence. |
| Change set or revision | A participating Core owner requires history. |
| Indicator participant | The operation finds, creates, or binds Core indicator state. |
| Collaboration invalidation outbox | The committed effect requires an `extension_resource_changed` event. |
| Authoritative object reference and digest | The operation publishes authoritative non-database bytes. |
| Portability/reporting/release binding | The operation creates a durable cross-owner reference. |

**EXT-REQ-117**
All participant validation MUST complete before final commit. A third-party network call, browser callback, or non-transactional external API MUST NOT be part of the atomic commit. When an operation requires post-commit external work, it MUST use the durable outbox or job contract named by the operation's primary owner and MUST NOT report the external effect as complete before that contract's terminal success.

Profiles: base
Verified by: EXT-AC-056, EXT-AC-057, EXT-AC-067

**EXT-REQ-118**
A failure or cancellation observed before final commit MUST leave no queryable extension resource and no terminal success. A crash, cancellation, or worker restart after final commit MUST recover to exactly one committed resource and exactly one terminal success without duplicating audit, idempotency, object-reference, or participant effects.

Profiles: base
Verified by: EXT-AC-052, EXT-AC-053, EXT-AC-056, EXT-AC-057, EXT-AC-088, EXT-AC-089

**EXT-REQ-119**
Participant ordering before commit MUST be deterministic for validation and diagnostics: participants sort by exact `participant_id` ascending UTF-8 bytes. Database statement ordering inside one atomic transaction is implementation freedom only when it cannot change observable results, errors, lock acquisition, deadlock behavior, publication timing, or recovery.

Profiles: base
Verified by: EXT-AC-004, EXT-AC-058

**EXT-REQ-219**
Every cross-owner final commit MUST use the shared typed transaction-participant protocol. A `cross_owner_transaction_participant` contribution MUST resolve to one canonical `cartulary.extension_transaction_participant_contract.v3` containing exactly:

- `schema_id`, exactly `cartulary.extension_transaction_participant_contract.v3`;
- `participant_id`;
- `owner_profile_id`, a profile ID or `null` for a Core-owned participant;
- `participant_input_schema_id`;
- `prepare_algorithm_id`;
- `validation_algorithm_id`;
- `write_algorithm_id`;
- `serialization_key_kinds[]`;
- `owned_state_family_ids[]`.

The participant ID and owner profile MUST equal the contribution. Schema and algorithm IDs MUST resolve through typed registries and the implementation binding. `serialization_key_kinds[]` MUST contain `1..32` unique profile-prefixed or Core-owner-prefixed key-kind tokens sorted by UTF-8 bytes. `owned_state_family_ids[]` MUST contain `1..64` unique logical state-family IDs sorted by UTF-8 bytes. The participant error mapping MUST resolve through the registered validation conditions selected by the typed participant validation surface; document locators and synthetic error-contract references are forbidden. The canonical contract MUST contain `1..1048576` bytes and have digest `extension_participant_contract_sha256_v1`.

The resolved participant set for one transaction MUST contain `1..16384` participants. Zero participants and participant `16385` MUST fail before input construction or transaction creation. There is no unbounded or empty legacy mode.

Each participant input and each prepare, validation and write result MUST
use `extension_registry_canonical_json_v1` from EXT-REQ-042 as its canonical
byte form. The assignment covers the complete closed object and all nested
JSON values. Each independently encoded input or result MUST end with
exactly one LF, and every individual or aggregate byte limit in this
protocol MUST count that LF. A nested value is embedded as its JSON value;
it is not an independently encoded byte string and adds no separate LF.

At a byte input boundary, the coordinator MUST strictly decode the original
bytes, require exact equality with this canonical byte form, and validate
the selected participant input schema before any prepare invocation or
transaction creation. Malformed or noncanonical original bytes MUST fail
input admission; the coordinator MUST NOT normalize them into an accepted
input. Input construction MAY encode an already validated owner value into
this byte form. These requirements apply to the internal participant input,
not to the public HTTP request or another owner-defined transport that
supplies values for its construction. Owner request-digest algorithms
remain governed by their own contracts.

Typed result adapters MUST construct exactly the declared closed result
object for schema validation and canonical byte measurement. A process-local
transaction capability or owner receipt MUST NOT be added to that object
or serialized into this protocol. An owner receipt used by the shared
finalizer remains outside the protocol result and continues to follow its
owner's value and publication rules. This assignment does not require a
serialized callback transport or permit capabilities in a byte artifact.
The existing participant order, result-validation precedence, first-invalid
stopping, rollback and commit-outcome rules remain in force.

The current canonical input and result byte contracts MUST use distinct
schema identities from their predecessors without an explicit byte-form
assignment. Each participant contract MUST select its owner's current input
schema and current prepare, validation and write algorithm identities.
Previous input schemas, result schemas and algorithm bindings MUST reject;
no implicit normalization, historical reader or compatibility alias is
permitted. The encoding algorithm remains the existing
`extension_registry_canonical_json_v1`; its definition and already assigned
byte forms do not change.

The shared logical interfaces are:

- `cartulary.extension_transaction_participant_context.v1`;
- `cartulary.extension_transaction_participant_prepare_result.v2`;
- `cartulary.extension_transaction_participant_validation_result.v2`;
- `cartulary.extension_transaction_participant_write_result.v2`;
- `cartulary.extension_transaction_participant_finding.v1`.

The context MUST contain exactly:

- `schema_id`, exactly `cartulary.extension_transaction_participant_context.v1`;
- `phase`;
- `operation_id`;
- `participant_id`;
- `owner_profile_id`, a profile ID or `null`;
- `normalized_request_sha256`;
- `participant_input`;
- `cancellation_requested`, Boolean;
- `deadline_monotonic_ns`;
- `transaction_access`.

`phase` MUST equal `prepare`, `validate`, or `write`. `participant_input` MUST conform to the contract's `participant_input_schema_id`, contain no value outside the participant's declared operation scope, and contain `1..67108864` canonical bytes per participant. The aggregate participant input constructed at step 3 MUST contain `1..67108864` canonical bytes. `deadline_monotonic_ns` MUST be a process-local JSON integer in `1..9223372036854775807` and MUST represent the Table 9-E deadline. `operation_id` MUST use the exact Core operation-ID scalar imported by the invoking owner. `transaction_access` MUST be `null` for `prepare`, a shared read-only transaction capability for `validate`, and a shared read-write transaction capability for `write`.

The transaction capability is process-local and MUST NOT be serialized, persisted, logged, or returned. The read-only capability MUST read only declared mutable preconditions and declared logical state families. The read-write capability MUST mutate only `owned_state_family_ids[]`. Each capability MUST NOT acquire an undeclared lock, commit, roll back, open another transaction, perform egress, read a secret not present in `participant_input`, or access another state family.

The prepare result MUST contain exactly `schema_id`, `participant_id`, and `serialization_keys[]`. Each serialization key MUST contain exactly `participant_id`, `key_kind`, and `key`. `key_kind` MUST occur in the participant contract. `key` MUST be an internal non-secret UTF-8 scalar of `1..512` bytes. Keys MUST reject duplicates and sort by `participant_id`, then `key_kind`, then ascending UTF-8 bytes of `key`. `serialization_keys[]` MUST contain `0..1024` rows per participant, and their aggregate union MUST contain `0..4096` rows. Each canonical prepare result MUST contain `1..67108864` bytes, and aggregate canonical prepare-result bytes across all participants MUST contain `1..67108864` bytes.

The validation result MUST be exactly one closed variant:

```json
{"schema_id":"cartulary.extension_transaction_participant_validation_result.v2","participant_id":"...","status":"valid","findings":[]}
```

or:

```json
{"schema_id":"cartulary.extension_transaction_participant_validation_result.v2","participant_id":"...","status":"invalid","findings":[...]}
```

`findings[]` MUST contain `0..256` `cartulary.extension_transaction_participant_finding.v1` objects. Each finding MUST contain exactly `path`, `reason_code`, `message`, and `details`. `path` MUST use `extension_diagnostic_path_v1` against the normalized participant input. `reason_code`, `message`, and the exact closed `details` shape MUST resolve through those registered owner conditions; unknown members and owner-unmapped tokens are invalid. Findings MUST contain no secret or physical identity, reject duplicates, and sort by `path`, then `reason_code`, then canonical `details` bytes. `valid` requires `[]`; `invalid` requires `1..256` findings. Each canonical validation result MUST contain `1..1048576` bytes.

The write result MUST contain exactly:

```json
{"schema_id":"cartulary.extension_transaction_participant_write_result.v2","participant_id":"...","status":"written"}
```

The canonical write result MUST contain `1..1048576` bytes.

The final-commit protocol MUST execute exactly:

1. resolve the exact participant set from admitted contributions and Table 20-A;
2. sort participants by `participant_id` ascending UTF-8 bytes;
3. construct and schema-validate every participant input;
4. invoke every prepare algorithm side-effect free with `phase='prepare'`;
5. reject malformed, duplicate, undeclared-kind, or contradictory serialization keys;
6. sort the union of serialization keys by the comparator above;
7. begin one final database transaction;
8. acquire serialization locks in that exact order;
9. re-read every mutable precondition inside the transaction;
10. invoke every validation algorithm in participant order with `phase='validate'` and read-only access;
11. if every validator returns `valid`, invoke every write algorithm in the same order with `phase='write'` and read-write access;
12. require every write result to equal the exact `written` result;
13. write shared job proof, idempotency outcome, audit outbox, history, collaboration invalidation, staged-object publication references, and terminal result as applicable;
14. commit exactly once.

At every numbered boundary, immediately before and immediately after each participant invocation, and immediately before transaction begin, every lock acquisition, rollback request, and commit invocation, the coordinator MUST sample cancellation and the effective deadline under EXT-REQ-215. Participant inputs and results MUST be validated in participant order, and validation MUST stop at the first invalid participant or first aggregate-bound violation. A later participant MUST NOT be invoked to replace, aggregate, or reorder that first failure.

Prepare and validation algorithms MUST be side-effect free. Write algorithms MUST NOT begin until every validation passes. Contract major `1` performs no automatic transaction retry. A deadlock or serialization abort with a proven absent commit MUST return HTTP `409` where public, `error.code='transaction_conflict'`, `reason_code` equal to exactly one of `deadlock_detected` or `serialization_failure`, and `retryable=true`. A timeout with proven absent commit MUST return HTTP `503` where public, `error.code='service_unavailable'`, `reason_code='extension_transaction_timeout'`, and `retryable=true`. Any caller retry MUST use the owning idempotency contract; without a retry, the conflict or timeout is terminal for that invocation.

After rollback proves absence, the shared coordinator MUST classify raw or wrapped database failures from initiating-owner preconditions, participant writes and finalization using the same conflict rules as transaction begin, lock acquisition and a proven-aborted commit. SQLSTATE `40P01` yields `deadlock_detected` and `40001` yields `serialization_failure`, preserving the cause chain. Selected cancellation, timeout and fatal-integrity outcomes retain their precedence. Other owner failures retain their identity. Participant-validation invocation failures remain subject to the registered validation-result classifier. An uncertain rollback MUST remain fatal even when the original cause is a recognized conflict. A conflict verdict MUST NOT cause the coordinator to retry the transaction automatically.

The EXT-REQ-215 deadline interval includes establishing the rollback outcome. A completion lifetime failure or unproven absence MUST remain fatal. Once rollback proves absence, the coordinator MUST preserve an already selected fatal, cancellation or timeout outcome; otherwise it MUST apply the first operation interruption recorded through rollback completion before returning any ordinary owner failure, registered validation failure or database conflict. An already classified database conflict has the same precedence as a raw database conflict. The recorded first interruption MUST determine cancellation versus timeout; a later observation MUST NOT replace it. Without an applicable interruption, the existing owner-error, validation-result and database-conflict classifications remain unchanged.

Cancellation or timeout before step 7 MUST cancel without opening a database transaction. During steps 7 through 13, it MUST request rollback and MUST report cancellation or timeout only after rollback or other absence of commit is proven. The final-commit boundary begins when step 14 invokes database commit. From that point, the operation MUST return only committed success, committed replay, a proven absent-commit cancellation, timeout or conflict classified by EXT-REQ-215 and the precedence below, or the fatal outcome for an indeterminate commit or an exhausted cancellation grace. It MUST NOT report ordinary cancellation, timeout, or conflict while commit outcome is unknown.

Cancellation or deadline expiry after step 14 has invoked database commit MUST NOT abandon the commit request or close its database session before the commit's acknowledgement or proven absence is received. The coordinator MUST await that acknowledgement for no longer than the cancellation grace that began at the first recorded interruption. An acknowledgement received within the grace is classified under EXT-REQ-215. A commit still unacknowledged when the grace is exhausted is `operation_cancellation_grace_exhausted`. When commit is proven absent, the first interruption recorded through commit completion determines cancellation versus timeout and takes precedence over a database conflict or other commit failure, as it does after rollback.

Profiles: base
Verified by: EXT-AC-111, EXT-AC-130, EXT-AC-153

**EXT-REQ-192**
An operation that publishes authoritative non-database bytes MUST use one shared non-public `cartulary.extension_staged_object.v1` record containing exactly:

- `schema_id`, exactly `cartulary.extension_staged_object.v1`;
- `staging_id`, an ASCII identifier of `1..160` bytes matching `[A-Za-z0-9][A-Za-z0-9_.:-]{0,159}` and unique within the deployment;
- `owner_profile_id`;
- `storage_identity`, an opaque non-secret UTF-8 string of `1..512` bytes under the shared object-storage owner;
- `expected_byte_size`, a JSON integer in `0..9223372036854775807` that also satisfies the owning operation's lower ceiling;
- `expected_sha256`, a SHA-256 digest string;
- `staged_at`, a Core canonical UTC timestamp;
- `staging_expires_at`, a Core canonical UTC timestamp;
- `ready_at`, a canonical timestamp or `null`;
- `published_at`, a canonical timestamp or `null`;
- `abandoned_at`, a canonical timestamp or `null`;
- `state`, exactly `allocated`, `ready`, `published`, or `abandoned`;
- `delete_state`, exactly `not_applicable`, `pending`, or `deleted`;
- `delete_attempt_count`, a JSON integer in `0..2147483647`;
- `next_delete_attempt_at`, a canonical timestamp or `null`;
- `last_delete_error_code`, a safe ASCII token of `1..128` bytes or `null`.

At allocation, the exact defaults are `ready_at=null`, `published_at=null`, `abandoned_at=null`, `state='allocated'`, `delete_state='not_applicable'`, `delete_attempt_count=0`, `next_delete_attempt_at=null`, and `last_delete_error_code=null`; each value MUST be written explicitly and MUST NOT be inferred from a missing column, zero value, or historical representation.

`staging_expires_at` MUST equal `staged_at + 24 hours`. Every transition timestamp MUST use the Core canonical UTC timestamp contract. At or after `staging_expires_at`, redemption of every unpublished object MUST fail before object-storage access, independently of janitor progress. Published objects follow their authoritative resource contract and MUST NOT be invalidated by staging expiry. Physical deletion has no completion service-level guarantee during deployment downtime or storage failure.

The allowed state transitions are `allocated -> ready -> published`, `allocated -> abandoned`, and `ready -> abandoned`. No reverse transition is valid. `ready_at` MUST be non-null only in `ready` or `published`. `published_at` MUST be non-null only in `published`. `abandoned_at` MUST be non-null only in `abandoned`. `delete_state='not_applicable'` is required in `allocated`, `ready`, and `published`; `delete_state` is `pending` or `deleted` only in `abandoned`. `next_delete_attempt_at` and `last_delete_error_code` MUST be null unless `delete_state='pending'`.

`stage_extension_bytes_v1` MUST:

1. allocate one immutable storage identity and `allocated` record before upload;
2. write the complete bytes to that identity;
3. validate exact byte size and every required digest;
4. prohibit overwrite with different bytes;
5. keep the bytes inaccessible through Cartulary because no authoritative resource reference exists;
6. transition to `ready` only after validation;
7. complete every final-commit participant validation;
8. transition to `published` in the same database final commit that publishes the resource reference, idempotency result, audit, history, job result, job proof, and invalidation;
9. treat the database commit instant as the exact public publication instant.

An upload error, cancellation, digest mismatch, byte-length mismatch, or indeterminate upload outcome before `ready` MUST immediately transition the staging record to `abandoned` with `delete_state='pending'` and `next_delete_attempt_at` equal to the current Core wall time before reporting the operation failure. If that transition cannot be made durable, the operation is an integrity failure and MUST NOT be retried as a normal upload.

The staged storage identity MUST be the final referenced identity. Public correctness MUST NOT depend on a post-commit move or rename. A final publication commit at or after `staging_expires_at` is forbidden. An existing storage identity MUST satisfy idempotent replay only when the owning idempotency contract proves the same normalized request and committed result and the stored bytes match the committed size and digest exactly. In every other identity-reuse case, the operation MUST fail integrity validation; different bytes MUST NOT overwrite.

The shared janitor, not an inactive profile worker, MUST execute `cleanup_extension_staged_objects_v1` at startup before Stage 6 and every `intervals.extensions.staged_object_sweep_seconds` while serving. At most one sweep may execute per deployment. A timer firing while a sweep is active MUST coalesce into exactly one follow-up sweep; multiple missed intervals MUST NOT queue multiple sweeps or execute concurrently. One sweep cycle MUST:

1. capture one Core canonical UTC `cycle_cutoff_at` before its first candidate read;
2. repeatedly select eligible rows using the exact predicate `(state IN ('allocated','ready') AND staging_expires_at <= cycle_cutoff_at) OR (state='abandoned' AND delete_state='pending' AND next_delete_attempt_at <= cycle_cutoff_at)`, ordered by the applicable eligibility timestamp (`staging_expires_at` for the first branch and `next_delete_attempt_at` for the second), then `staging_id`;
3. process at most `limits.extensions.staged_object_cleanup_batch` rows in one database transaction;
4. continue bounded batches until no eligible row at or before the cutoff remains; and
5. leave every later expiration for the next cycle.

For each candidate, the janitor MUST:

1. re-read authoritative references in a database transaction;
2. enter fatal integrity shutdown if a committed authoritative reference exists while the staging record is not `published`;
3. otherwise transition `allocated` or `ready` to `abandoned`, set `abandoned_at`, `delete_state='pending'`, and `next_delete_attempt_at` to the current Core wall time;
4. commit the inaccessible state before attempting physical deletion;
5. after the state transaction has committed and no database transaction or lock is held, attempt physical deletion and classify the outcome through Table 20-B;
6. durably record the exact Table 20-B result;
7. for every outcome that preserves `delete_state='pending'`, increment `delete_attempt_count` with saturation at `2147483647`, record one safe error code, and calculate `next_delete_attempt_at` only after the increment using:

```text
retry_delay_seconds = min(60 * 2^(delete_attempt_count - 1), 86400)
```

No random jitter is permitted in contract major `1`. After saturation, retries continue every `86400` seconds.

The retry eligibility check, reference check, durable abandonment, physical deletion, result classification, attempt increment, delay calculation, and durable retry write MUST occur in exactly the order above. Physical deletion while a database transaction or row lock is held is a contract violation. Failure of the cleanup dependency at startup blocks readiness; while serving it sets readiness to `degraded_dependency` without reopening access to expired bytes.

**Table 20-B. Staged-object physical deletion outcomes**

| Outcome | Required behavior |
| --- | --- |
| Success or object already absent | Set `delete_state='deleted'`, clear `next_delete_attempt_at` and `last_delete_error_code`, and durably record the outcome. |
| Retryable or unknown failure | Preserve `delete_state='pending'` and use the retry schedule above. |
| Authorization or storage-configuration failure | Preserve `delete_state='pending'`, use the same retry schedule, and expose Core readiness `degraded_dependency` with reason `extension_staged_object_cleanup_dependency_failed` until the dependency succeeds. |
| Digest, storage identity, publication-state, or authoritative-reference contradiction | Invoke fatal integrity shutdown under EXT-REQ-134. |

Logical inaccessibility is enforced at redemption and has no sweep lag. Startup cleanup MUST capture its cutoff set, continue bounded batches until no row in that set remains unprocessed, and complete within `timeouts.extensions.staged_object_cleanup_seconds`; otherwise startup fails and remains not-ready. A physical deletion that has not succeeded MUST remain pending only under the durable retry state above. Authorization or storage-configuration failure may leave physical bytes pending indefinitely, but it MUST NOT make them accessible through Cartulary.

A preview, download, owner route, object-store handle, portability payload, snapshot, or report MUST NOT expose `allocated`, `ready`, or `abandoned` bytes. The shared owner MAY retain a non-secret deleted staging record under its diagnostic-retention contract. Omission behavior: without such retention, the record is removed only after the deletion outcome is durable.

If the storage-write outcome is indeterminate, final database commit MUST NOT begin. If final database-commit outcome is indeterminate, the runtime MUST invoke fatal integrity shutdown. Post-commit finalization MAY be retried only when it is idempotent and cannot change public identity or committed bytes; omission behavior is no required post-commit finalization.

Profiles: base
Verified by: EXT-AC-089, EXT-AC-112, EXT-AC-131, EXT-AC-154

# 21. Unclaim, reclaim, retirement, and state migration

**EXT-REQ-120**
On restart with a previously claimed profile now inactive, the runtime MUST:

- retain the profile descriptor and reserved identities;
- omit profile workspaces, controls, and active capabilities;
- reject new family work through Core inactive dispatch;
- start no profile worker;
- perform no profile-local external dependency probe;
- perform no profile-local semantic migration;
- preserve authoritative extension state unchanged except for generic job reconciliation under §22;
- perform no down migration, automatic deletion, downgrade, detach, or Core reclassification;
- preserve Core records previously created through valid Core owner operations as ordinary Core records.

Profiles: base
Verified by: EXT-AC-024, EXT-AC-041, EXT-AC-042, EXT-AC-087

**EXT-REQ-121**
Unclaiming or retirement is an availability and conformance decision, not an uninstall, purge, deletion, or retention event. The current revision defines no public or operator extension-data purge.

Profiles: base
Verified by: EXT-AC-041, EXT-AC-050, EXT-AC-070

**EXT-REQ-122**
Reclaiming retained extension state MUST validate state presence, metadata, lineage, compatibility, immutable migration definitions, and apply only required forward migrations before route, workspace, action, capability, or worker availability. Reclaim MUST preserve stable resource IDs, owner provenance, committed idempotency semantics, and existing Core references. It MUST NOT duplicate imported resources, bindings, jobs, audit occurrences, migration ledger entries, or object references.

Profiles: base
Verified by: EXT-AC-043, EXT-AC-047, EXT-AC-048, EXT-AC-086

**EXT-REQ-123**
Retirement in contract major `1` is represented only by Core 00 changing `claimable` to `false`. A retired profile remains recognized, discoverable, and route-reserved; its state remains preserved. This revision defines no automatic read-only retirement route state.

Profiles: base
Verified by: EXT-AC-050, EXT-AC-087

**EXT-REQ-124**
A future read-only retirement mode requires a later contract major that defines readable routes, write prohibitions, authorization, export behavior, final supported state version, retention, migration path, client cleanup, and conformance. An implementation MUST NOT invent such a mode locally.

Profiles: base
Verified by: EXT-AC-050, EXT-AC-074

**EXT-REQ-188**
Every `extension_versioned` profile MUST publish one closed `cartulary.extension_state_presence_manifest.v1` object containing exactly:

- `schema_id`, exactly `cartulary.extension_state_presence_manifest.v1`;
- `state_presence_manifest_id`, exactly `<profile_id>.state_presence.v1`;
- `profile_id`;
- `migration_lineage_id`;
- `empty_state_policy`, exactly the descriptor's `allowed` or `forbidden` value;
- `database_family_ids[]`;
- `object_reference_family_ids[]`;
- `presence_mode`, exactly `any_authoritative_member`.

The two arrays contain authoritative families only. Each array MUST contain `0..4096` family IDs. The combined unique count MUST be `1..4096`. Each family ID MUST use `<profile_id>.<local_key>`, be unique across both arrays, and sort by ascending UTF-8 bytes. A shared storage owner MUST bind logical family IDs to physical storage through implementation-support manifests. The profile MUST NOT provide an arbitrary executable state-presence callback.

State presence is true exactly when at least one authoritative member exists in any declared database or object-reference family. Generic extension metadata, state metadata, migration ledgers, jobs, caches, projections, temporary files, staged or orphan objects, audit rows, conformance artifacts, and every other non-family record MUST NOT appear in the manifest and MUST NOT make state presence true. A shared owner or profile MUST NOT reclassify metadata as authoritative state.

When no authoritative member exists, `state_present=false`. Pending or committed generic metadata with `state_present=false` is valid only when `empty_state_policy='allowed'`; with `forbidden`, initialization and final validation MUST produce at least one authoritative member before metadata may commit. `allowed` does not create a synthetic member and does not make state present. Network Flow Activity MUST declare `empty_state_policy='allowed'`.

The state-presence manifest MUST serialize under `extension_registry_canonical_json_v1`, contain `1..1048576` canonical bytes, and have digest `extension_state_presence_manifest_sha256_v1`. Its schema, canonical bytes, digest, and identity MUST appear in registry integrity and implementation-binding parity.

Profiles: base
Verified by: EXT-AC-086, EXT-AC-132, EXT-AC-142

**EXT-REQ-234**
Every `extension_versioned` profile MUST publish exactly one closed `cartulary.extension_state_initialization_definition.v1` object containing exactly:

- `schema_id`, exactly `cartulary.extension_state_initialization_definition.v1`;
- `profile_id`;
- `migration_lineage_id`;
- `target_state_version`;
- `initialization`.

`target_state_version` MUST equal the descriptor's `current_state_version`. `initialization` MUST be exactly one of these closed variants:

```json
{"kind":"empty"}
```

```json
{"kind":"algorithm","algorithm_id":"...","algorithm_definition_sha256":"..."}
```

For `kind='algorithm'`, `algorithm_id` MUST satisfy the public schema-ID scalar, `algorithm_definition_sha256` MUST bind the exact canonical algorithm definition resolved by that locator. For `kind='empty'`, all three algorithm members are absent. The initialization definition MUST serialize under `extension_registry_canonical_json_v1`, contain `1..1048576` canonical bytes, and have digest `extension_state_initialization_definition_sha256_v1`. The descriptor, owner facts, implementation binding, and registry integrity object MUST agree on the exact definition identity and digest.

An algorithm initialization MUST receive one closed `cartulary.extension_state_initialization_context.v1` object containing exactly:

- `schema_id`, exactly `cartulary.extension_state_initialization_context.v1`;
- `profile_id`;
- `migration_lineage_id`;
- `target_state_version`;
- `authoritative_state_family_ids[]`;
- `initialization_definition_sha256`;
- `deadline_monotonic_ns`;
- `scoped_write_capability_id`.

`authoritative_state_family_ids[]` MUST equal the state-presence manifest's combined family set and sort by ascending UTF-8 bytes. The digest MUST equal the verified definition digest. The local initialization deadline MUST use
`timeouts.extensions.migration_step_seconds` and the fresh-initialization
start/end boundaries in Table 9-E. Its effective deadline MUST be the earlier
of that local deadline and the whole-profile migration deadline under
EXT-REQ-215, with equality selecting the inherited deadline. The context's
`deadline_monotonic_ns` MUST be a process-local integer in
`1..9223372036854775807` representing that effective deadline. The scoped capability is transaction-local, permits writes only to the declared authoritative families and pending state metadata, and cannot commit or roll back. The context and capability MUST expose no secret, wall clock, incident-authored value, egress, filesystem, unrestricted SQL, Core-owned family, or other-profile family.

The algorithm MUST return exactly:

```json
{"schema_id":"cartulary.extension_state_initialization_result.v1","status":"ready_to_validate"}
```

Initialization runs inside the initial metadata transaction. `kind='empty'` is permitted only when `empty_state_policy='allowed'`; it performs no profile-code invocation and constructs empty authoritative state plus pending metadata. `kind='empty'` with `forbidden` is invalid at generation. `kind='algorithm'` invokes only the digest-bound packaged algorithm and, when the policy is `forbidden`, MUST leave at least one authoritative member before final validation. Both variants then invoke the final state validator exactly once against pending state and metadata and commit exactly once only when it returns `valid` and the policy/presence relation is satisfied. A malformed result, forbidden access, timeout, policy violation, or final validation failure rolls back the complete initialization transaction and blocks claim publication.

A returned error, panic, cancellation, forbidden scoped access, or result
outside `cartulary.extension_state_initialization_result.v1` from the
initialization algorithm MUST fail initialization with
`extension_state_initialization_failed`, except when an expired selected
deadline or an admitted fatal condition requires the outcome below. The
diagnostic's `algorithm_id` MUST identify the admitted initializer that was
invoked. The runtime MUST NOT invoke final validation after such an
initializer failure or name an unexecuted final validator in its diagnostic.
A malformed or missing packaged initializer definition or implementation
remains a registry/binding admission failure before invocation.

Expiry of the selected local initialization budget MUST use
`extension_state_initialization_timeout` and the effective configured
`timeouts.extensions.migration_step_seconds` value. This rule covers both
initialization variants and all work within the initialization transaction's
Table 9-E interval, including rollback or commit outcome determination.
Expiry of a selected inherited whole-profile budget MUST instead use
`extension_migration_timeout` with `operation_kind='profile_migration'`,
null migration identity/version members, and the effective configured
`timeouts.extensions.profile_migration_seconds` value. The selected budget's
origin MUST survive further deadline nesting. If a final-state validator's
own validation budget expires first, its failure MUST use
`extension_state_validation_failed` with that validator's admitted identity;
if its inherited initialization or profile deadline expires first or ties,
the corresponding initialization or profile timeout above applies. Report
the selected budget's configured value, not remaining time, an unrelated
budget or an inferred default.

A forbidden empty-state result retains `extension_state_incomplete`. A
failure from an actually invoked final validator retains its final-state
validation or validation-result diagnostic under EXT-REQ-217/225 unless the
selected enclosing deadline requires the timeout above. None of these
diagnostics may fabricate a migration ID, migration version transition,
algorithm identity or raw failure detail. EXT-REQ-215 continues to govern
sampled cancellation and commit proof, and EXT-REQ-193 continues to govern
fatal outcomes. A proven successful commit is not reclassified as an
initialization timeout; unknown mutation outcome remains fatal. Every
noncommitted initialization failure rolls back pending state and metadata,
writes no migration ledger row, and prevents claim publication. An
initialization commit proven absent under EXT-REQ-215 commits no state or
metadata and blocks claim publication. It is a state-storage startup failure,
not an initializer outcome: it produces no Table 26-A finding and ends startup
with exit code `2`. An indeterminate initialization commit outcome invokes the
fatal integrity-shutdown contract.

Profiles: base
Verified by: EXT-AC-132, EXT-AC-133, EXT-AC-142

**EXT-REQ-216**
Every `extension_versioned` profile MUST implement the shared migration interfaces:

- `cartulary.extension_migration_context.v1`;
- `cartulary.extension_migration_apply_result.v1`;
- `cartulary.extension_migration_validation_context.v1`;
- `cartulary.extension_migration_validation_result.v1`;
- `cartulary.extension_final_state_validation_context.v1`;
- `cartulary.extension_final_state_validation_result.v1`.

The migration context MUST contain exactly:

- `schema_id`, exactly `cartulary.extension_migration_context.v1`;
- `profile_id`;
- `migration_lineage_id`;
- `migration_id`;
- `from_state_version`;
- `to_state_version`;
- `migration_definition_sha256`;
- `state_family_ids[]`;
- `metadata_before_sha256`;
- `deadline_monotonic_ns`;
- `state_access_capability_id`.

`state_access_capability_id` is an internal transaction-scoped opaque capability. It MUST expose only the profile's declared authoritative state families. It MUST NOT expose unrestricted SQL, Core-owned state, another profile's state, deployment configuration outside `cartulary.extension_profile_configuration_view.v1`, unrelated secrets, arbitrary filesystem access, or network egress.

The apply result MUST equal exactly:

```json
{"schema_id":"cartulary.extension_migration_apply_result.v1","status":"ready_to_validate"}
```

`state_family_ids[]` in every migration or final-state context MUST equal the profile's authoritative state-family set, reject duplicates, and sort by ascending UTF-8 bytes. Every digest member MUST be a SHA-256 digest string over the named canonical object. Every capability ID MUST identify one process-local capability created for the current invocation and MUST NOT be reused after transaction end or lock release.

The migration-validation context MUST contain exactly:

- `schema_id`, exactly `cartulary.extension_migration_validation_context.v1`;
- `profile_id`;
- `migration_lineage_id`;
- `migration_id`;
- `from_state_version`;
- `to_state_version`;
- `migration_definition_sha256`;
- `state_family_ids[]`;
- `metadata_before_sha256`;
- `deadline_monotonic_ns`;
- `state_access_capability_id`, exactly the capability supplied to the apply algorithm for the same transaction.

The final-state context MUST contain exactly:

- `schema_id`, exactly `cartulary.extension_final_state_validation_context.v1`;
- `profile_id`;
- `migration_lineage_id`;
- `state_version`;
- `state_family_ids[]`;
- `state_metadata_sha256`;
- `state_presence_manifest_sha256`;
- `read_only_state_access_capability_id`;
- `deadline_monotonic_ns`.

The migration-validation result MUST be exactly one closed variant:

```json
{"schema_id":"cartulary.extension_migration_validation_result.v1","status":"valid","findings":[]}
```

or:

```json
{"schema_id":"cartulary.extension_migration_validation_result.v1","status":"invalid","findings":[...]}
```

The final-state validation result MUST use the same two variants with `schema_id='cartulary.extension_final_state_validation_result.v1'`. In either result, `findings[]` MUST contain `0..256` `cartulary.extension_startup_finding.v1` objects whose paths are relative to the validated profile state. `status='valid'` requires `findings=[]`; `status='invalid'` requires `1..256` findings. Findings MUST be secret-safe and ordered under EXT-REQ-162.

A wrong schema, wrong profile, wrong migration identity, wrong algorithm identity, thrown error, panic, timeout, malformed or unsorted finding, or result outside the closed variants is validation failure.

Profiles: base
Verified by: EXT-AC-113

**EXT-REQ-217**
One migration step MUST execute exactly:

1. open one scoped database transaction;
2. invoke the definition's apply algorithm through `cartulary.extension_migration_context.v1`;
3. validate the apply result;
4. invoke the definition's validation algorithm against pending transaction state;
5. if apply or validation fails, times out, or returns `invalid`, roll back, write no ledger row, and do not advance metadata;
6. if valid, write the migration ledger row and updated metadata inside the same transaction;
7. commit exactly once;
8. re-read committed ledger and metadata through shared runtime code and verify their exact digests and version transition.

Owner semantic validation MUST NOT first occur after commit. Any migration mutation MUST be limited to transactionally protected structured state. When immutable object bytes are required, it MUST use the staged-object contract and publish only references in a final database commit; it MUST NOT perform an irreversible external mutation that cannot be rolled back, abandoned, or reconciled.

After the complete migration sequence, including an already-current or zero-step path, the runtime MUST invoke the final state validator exactly once with read-only state access while holding the profile migration lock. It MUST NOT invoke the final validator after each migration step; each step uses only its migration-definition pending-state validator. Fresh initialization invokes the final validator exactly once against pending state and pending metadata inside the initialization transaction. Fresh metadata becomes authoritative only when that result is `valid`. A final validation failure after earlier committed migration steps leaves those steps committed, leaves the profile unclaimed, preserves the resumable state version, and emits `extension_state_validation_failed`.

Profiles: base
Verified by: EXT-AC-114

**Table 21-A. State metadata and authoritative-state consistency**

| State metadata | Authoritative owner state | Required result |
| --- | --- | --- |
| Absent | Absent | Execute the exact EXT-REQ-234 initialization variant. `kind='empty'` is legal only for `empty_state_policy='allowed'`; an algorithm initializer may satisfy `forbidden` only by creating authoritative state. Create pending state and metadata, invoke final validation once, and commit once only when valid; no migration ledger row is created. |
| Absent | Present | Fail `extension_state_metadata_missing`; do not infer or initialize a version. |
| Present | Absent | With `empty_state_policy='allowed'`, continue to lineage and stored-version validation, migration when required, and final validation. With `forbidden`, fail `extension_state_incomplete`; do not treat the profile as fresh. |
| Present | Present | Validate lineage and stored version; migrate when required. |

`cartulary.extension_state_metadata.v1` MUST contain exactly:

- `schema_id`, exactly `cartulary.extension_state_metadata.v1`;
- `profile_id`;
- `migration_lineage_id`;
- `state_version`;
- `last_migration_id`, string or `null`;
- `metadata_version`.

There MUST be exactly one current metadata object per deployment and profile. `metadata_version` MUST be a JSON integer in `1..2147483647`, MUST equal `1` on first metadata creation, and MUST increase by exactly one on every committed metadata change. `state_version` MUST be a JSON integer in `1..2147483647`. `last_migration_id` MUST be `null` on fresh metadata initialization and MUST equal the most recently committed ledger `migration_id` after any migration.

**EXT-REQ-189**
Every committed migration step MUST create one `cartulary.extension_migration_ledger_entry.v1` object containing exactly:

- `schema_id`, exactly `cartulary.extension_migration_ledger_entry.v1`;
- `profile_id`;
- `migration_lineage_id`;
- `migration_id`;
- `from_state_version`;
- `to_state_version`;
- `migration_definition_sha256`;
- `committed_at` under the Core canonical UTC timestamp contract;
- `resulting_state_version`.

`from_state_version` and `to_state_version` MUST be JSON integers in `1..2147483647`; `to_state_version` MUST equal `from_state_version + 1`; `resulting_state_version` MUST equal `to_state_version`; and the tuple `(profile_id, migration_lineage_id, from_state_version, to_state_version)` MUST be unique. `committed_at` MUST satisfy the Core canonical RFC3339 UTC timestamp contract. A committed `migration_id` MUST always have the same `migration_definition_sha256`. A changed digest MUST fail with `extension_migration_definition_changed`; the implementation MUST NOT reapply, replace, or reinterpret the committed step.

**EXT-REQ-237**
Every generated `cartulary.extension_state_registry.v1` profile row for an
`extension_versioned` profile MUST contain two distinct collections:

- `migration_definitions[]`, containing only current executable consecutive
  forward steps from the minimum migratable version to the current version;
  each row retains the apply and pending-state validation algorithm identities;
  and
- `migration_ledger_definitions[]`, containing every migration identity that
  may validly appear in retained committed ledger history, including every
  executable step and any explicitly owner-retained inert historical step.

Each `migration_ledger_definitions[]` item is the closed
`cartulary.extension_migration_ledger_definition.v1` value containing exactly
`schema_id`, `profile_id`, `migration_lineage_id`, `migration_id`,
`from_state_version`, `to_state_version`, and
`migration_definition_sha256`. It contains no algorithm ID, locator, handler,
callback, validator, option, or executable value. Items are unique and sort by
from version, to version, then migration ID. Every transition is consecutive,
belongs to the profile lineage, and has an immutable definition digest.

Preflight validates every stored ledger row against exactly one ledger
definition before choosing a forward path. A stored row need not resolve to an
executable migration definition. The executable collection alone determines
which steps can run. An inert ledger definition MUST NOT satisfy a missing
forward step, lower `minimum_migratable_state_version`, register an algorithm,
or cause owner code to execute. Missing, duplicate, extra, partial, reordered,
wrong-lineage, wrong-transition, wrong-identity, or wrong-digest retained
history fails before the first mutation.

The current Network Flow owner initializes directly at state 7 and rejects
all earlier state versions without migration. It declares no executable step or
retained earlier-state ledger definition. Unexpected stored ledger history fails
admission without rewriting or deleting it. The distinction between executable
steps and admitted inert history remains a generic Extensions invariant for an
owner that actually declares such history; it does not retain compatibility for
retired Network Flow states.

Profiles: base, network_flow_activity
Verified by: EXT-AC-045, EXT-AC-086, EXT-AC-160, AC-568

A deployment-global exclusive migration lock for the profile MUST be acquired before evaluating Table 21-A, initializing metadata, or applying a migration. Profiles MUST be processed in dependency order. No migration-lock mechanism is required by name. The selected mechanism MUST provide the same deployment-global exclusion and crash-release behavior. It MUST wait no longer than `timeouts.extensions.migration_lock_seconds`; timeout fails before mutation with `extension_migration_lock_timeout`. After acquiring the lock, the runtime MUST re-read state presence, metadata, ledger, packaged executable migration definitions, and the immutable ledger-definition registry.

The lock MUST remain held through the Stage 3 final local state validation and MUST be released before Stage 4 dependency probes. The owner post-migration algorithm in Stage 4 runs after lock release. Each migration step MUST atomically commit only after EXT-REQ-217 pending-state validation passes:

- the step's authoritative state changes;
- one migration ledger entry;
- the resulting state metadata version and `last_migration_id`.

A step is limited by `timeouts.extensions.migration_step_seconds`; the complete profile sequence is limited by `timeouts.extensions.profile_migration_seconds`. A later step MUST NOT begin after the profile deadline. A timed-out active step with a determinate uncommitted outcome MUST roll back and fail with `extension_migration_timeout`. An indeterminate commit outcome MUST invoke the fatal integrity-shutdown contract. A step whose commit is proven absent under EXT-REQ-215 for any reason other than its deadline commits nothing, writes no ledger entry and fails with `extension_migration_failed` under condition class `commit_absent`. Migrations MUST make no third-party request.

Profiles: base
Verified by: EXT-AC-086

**EXT-REQ-125**
For `state_ownership.kind='extension_versioned'`, `migrate_extension_state_v1` MUST execute:

1. acquire the profile lock and re-read state under EXT-REQ-189;
2. evaluate Table 21-A;
3. if fresh initialization applies, execute the exact EXT-REQ-234 definition in one initialization transaction, construct pending state and metadata at `current_state_version`, run the final state validator exactly once against that pending state, and commit only when the result is `valid`;
4. require metadata `migration_lineage_id` to equal the descriptor lineage;
5. if the stored version equals `current_state_version`, run the final validator exactly once without migration;
6. if the stored version is greater than `current_state_version`, fail with `extension_state_version_unsupported` before mutation;
7. if the stored version is lower than `minimum_migratable_state_version`, fail with `extension_state_version_unsupported` before mutation;
8. validate the complete stored ledger against EXT-REQ-237, then for each integer version from the stored version through `current_state_version - 1`, require exactly one executable owner migration definition from N to N+1 and one matching implementation-binding declaration;
9. reject invalid historical ledger facts or a missing, duplicate, changed-digest, nonconsecutive, or wrong-lineage executable step before applying the first migration;
10. apply each migration in ascending version order and validate pending state before atomically committing under EXT-REQ-189 and EXT-REQ-217;
11. verify each committed ledger and metadata transition after commit;
12. after every required step has committed, validate final state exactly once at `current_state_version` before profile availability.

Profiles: base
Verified by: EXT-AC-044, EXT-AC-045, EXT-AC-046, EXT-AC-047, EXT-AC-048, EXT-AC-086

**EXT-REQ-126**
A migration step MUST be deterministic and idempotent with respect to a crash before its atomic commit. A committed ledger entry MUST prevent reapplication. A missing consecutive step, validation failure, migration failure, timeout, or lock failure MUST block the profile claim with no route, listener, workspace, capability, or profile worker publication.

Profiles: base
Verified by: EXT-AC-046, EXT-AC-047, EXT-AC-048, EXT-AC-086

**EXT-REQ-127**
Production down migration is unavailable. An older implementation MUST NOT reinterpret newer extension state. Unsupported downgrade MUST fail claim admission before extension mutation.

Profiles: base
Verified by: EXT-AC-028, EXT-AC-049

**EXT-REQ-128**
A profile with `state_ownership.kind='core_managed'` MUST use the Core migration and restore contracts named by its owner declaration and MUST NOT run a second profile-local semantic migration line. A profile with `kind='none'` MUST create no authoritative extension state, state metadata, migration ledger, or state-presence manifest.

Profiles: base
Verified by: EXT-AC-061, EXT-AC-063

**EXT-REQ-129**
For the current adoption baseline, `network_flow_activity` MUST declare:

- `state_ownership.kind='extension_versioned'`;
- `current_state_version=7`;
- `minimum_migratable_state_version=7`;
- `migration_lineage_id='network_flow_activity.state_v1'`;
- one adopted `cartulary.extension_state_presence_manifest.v1` owner declaration;
- one `cartulary.extension_state_initialization_definition.v1` with `initialization={"kind":"empty"}`;
- no executable migration into state 7;
- historical migration evidence retained only as history; and
- one state-7 final validation algorithm and implementation binding.

Profiles: network_flow_activity
Verified by: EXT-AC-004, EXT-AC-044, EXT-AC-072, EXT-AC-086

**EXT-REQ-190**
Inactive profiles MUST follow Table 21-B. The table is exhaustive for shared inactive behavior.

Profiles: base
Verified by: EXT-AC-087

**Table 21-B. Inactive-profile behavior**

| Behavior | `unclaimed` | `recognized_unclaimable` |
| --- | --- | --- |
| `claimed=true` | Ordinary requested-profile admission. | Fail `extension_profile_not_claimable`. |
| Claim key omitted or false | Accepted. | Accepted. |
| `inactive_policy='forbidden'` key present | Fail `extension_config_without_claim`. | Fail `extension_config_without_claim` using the last-adopted contract. |
| `inactive_policy='syntax_only'` key present | Validate only JSON shape, scalar/reference grammar, bytes, and depth; keep inert. | Apply the same checks using the last-adopted contract; keep inert. |
| Unknown profile-local key | Fail. | Fail. |
| Syntax-only value handling | Do not semantically validate, resolve, log, emit, or transmit the value. | Same. |
| Secret resolution | None. Syntax-only checks validate reference grammar, bytes, and depth only. | None. |
| File or trust-material resolution | None. Syntax-only checks validate reference grammar, bytes, and depth only. | None. |
| Third-party egress or dependency probe | Forbidden. | Forbidden. |
| Profile-local semantic migration | Forbidden. | Forbidden. |
| Profile worker | Zero. | Zero. |
| New profile resource work | Rejected through reserved-unclaimed dispatch. | Rejected through reserved inactive dispatch. |
| Declarative shared state-presence check | Permitted. | Permitted. |
| Generic nonterminal-job reconciliation | Required. | Required. |
| Authoritative state | Preserve unchanged. | Preserve unchanged. |
| Reserved route and workspace identity | Preserve in registry and discovery. | Preserve in registry and discovery. |
| Later activation | Ordinary reclaim admission. | Ordinary reclaim admission only after Core 00 makes the profile claimable again. |

Local availability, secret-existence, file-existence, and trust-material checks begin only for a claimed profile in Stage 2. No inactive-policy exception exists in contract major `1`.

The set of last-adopted known retired keys MUST come from the retained digest-bound owner fragment, not from implementation code or local configuration history.

# 22. Jobs and runtime failure isolation

**EXT-REQ-218**
Every durable extension job kind MUST be declared by one closed canonical `cartulary.extension_job_kind_contract.v3` containing exactly:

- `schema_id`, exactly `cartulary.extension_job_kind_contract.v3`;
- `profile_id`;
- `job_kind`;
- `progress_unit_id`;
- `operation_kind`;
- `proof_policy`;
- `idempotency_policy`;
- `idempotency_identity_schema_id`;
- `terminal_result_schema_id`;
- `terminal_success_codes[]`;
- `resource_ref_contracts[]`;
- `cancellation_policy`;
- `max_proof_bytes`.

`operation_kind` MUST equal `<profile_id>.<local_key>` under the Table 4-B local-key grammar. `progress_unit_id` MUST contain no more than 191 ASCII bytes and MUST match `[a-z][a-z0-9_]{0,62}(\.[a-z][a-z0-9_]{0,62})+\.v[1-9][0-9]*`. It is immutable semantic identity, not a display label, counter value, telemetry attribute, or caller-selected option. `proof_policy` MUST equal `required_on_terminal_success` or `forbidden`. `idempotency_policy` MUST equal `required` or `none`. `cancellation_policy` MUST equal `precommit_observable` or `not_cancelable`. `terminal_result_schema_id` MUST be a non-null public schema ID that resolves through the current typed schema registry and implementation binding. `idempotency_policy='required'` requires a non-null public identity schema ID that resolves through the same typed boundaries; `none` requires `idempotency_identity_schema_id=null`. Core 01 owns both route identity versions. A declared v2 identity admits its closed human/local-operator union; finalization and inactive-job reconciliation MUST validate that exact declared version and actor branch. Local operator outcomes bind the common Job itself and do not fabricate a human route receipt. A job that can publish any extension-owned or cross-owner resource MUST use `required_on_terminal_success`. A proof-required terminal success MUST commit one proof even when `resource_refs=[]`. A proof-forbidden job MUST never create a proof.

`terminal_success_codes[]` MUST contain `1..64` distinct Table 4-B local-key tokens, sorted by ascending UTF-8 bytes. The set MUST equal the adopted initiating owner's permitted successful outcomes; it MUST NOT contain `job_canceled`. Live terminal publication and retained-success/proof admission MUST validate the selected code and all resource cardinalities through the same pure typed terminal policy. This validation MUST NOT invoke profile code, resolve resources or perform authorization. Core 01 owns the corresponding immutable policy for every recognized Job kind, including base Jobs.

`resource_ref_contracts[]` MUST contain `0..64` rows. Each row MUST contain exactly `resource_ref_kind`, `resource_id_schema_id`, `min_refs`, and `max_refs`. `resource_ref_kind` MUST satisfy Table 4-B. `resource_id_schema_id` MUST be a public schema ID that resolves through the current typed schema registry and implementation binding. Rows MUST reject duplicate kinds and sort by ascending UTF-8 bytes of `resource_ref_kind`. `max_refs` MUST be a JSON integer in `1..1024`; `min_refs` MUST be a JSON integer in `0..max_refs`. Successful results MUST satisfy every declared minimum and maximum and MUST NOT contain an undeclared kind. Current owner-required primary references have `min_refs=max_refs=1`; optional outputs retain zero minima. A kind that permits no references MUST be omitted rather than declared with zero. The sum across rows MUST NOT exceed `1024`. `max_proof_bytes` MUST be a JSON integer in `1..1048576`.

A proof-required job MUST have at most one immutable proof, and its committed terminal success MUST have exactly one immutable proof. Proof replacement and proof deletion are forbidden while the job or its idempotency outcome is retained. The proof's total nesting depth MUST NOT exceed `32`; resource references MUST sort by `resource_ref_kind`, then canonical resource-ID bytes. The job-kind contract MUST serialize under `extension_registry_canonical_json_v1`, contain `1..1048576` canonical bytes, and have digest `extension_job_kind_contract_sha256_v1`; that existing digest algorithm covers the complete v3 object, including `progress_unit_id`, `terminal_success_codes[]`, and the resource-reference minima and maxima. Reconciliation MUST determine proof requiredness only from this digest-bound contract and MUST reject a proof present under `forbidden` or absent under a committed required success.

The v3 adoption is a clean internal cutover. No active runtime input may use
`cartulary.extension_job_kind_contract.v1` or
`cartulary.extension_job_kind_contract.v2`. No predecessor reader, alias, defaulted
unit or terminal policy, mixed catalog, or dual digest path is permitted.

The one immutable Jobs definition catalog MUST include every packaged,
recognized current contract required to validate retained jobs and reconcile
inactive profiles. The resolved claim set MUST derive a separate immutable
runnable selection that contains exactly the admitted job kinds and MAY be
empty. An empty runnable selection is the required all-unclaimed Base Profile
case: the common job-dequeue component remains quiescent, performs no
profile-local work, and registers or invokes no profile handler. The
implementation MUST NOT substitute an empty definition catalog, a synthetic
job kind, permissive catalog validation, or inactive handler registration.
Inactive-job reconciliation uses the complete catalog before publication;
admission, recovery, claiming, renewal, and execution use only the runnable
selection.

Profiles: base
Verified by: EXT-AC-115

**EXT-REQ-130**
Every durable job owned by or producing an extension resource MUST carry internal `owner_profile_id`, `job_kind`, and `progress_unit_id`. `owner_profile_id` MUST equal the exact profile ID, and `job_kind` MUST resolve to one `cartulary.extension_job_kind_contract.v3` whose digest is present in the implementation binding. `progress_unit_id` MUST equal the value in that resolved contract and MUST be derived by Jobs from the immutable catalog rather than trusted from a caller. These members are internal job ownership metadata and MUST NOT appear in the Core 01 public job resource, OpenAPI, TypeScript, WebSocket, frontend, logs, or telemetry.

The `0.6.2` adoption is a clean pre-release cutover. A database containing a
nonterminal or retained job whose handler identity is `imports.discovery`,
`imports.apply`, `incident_bundles.execute`, `reference_data.execute`, or
`reporting.execute` is not a supported migration source. Before changing any
job row or extension coordination state, startup or migration MUST reject that
database with a reset-and-reseed diagnostic. Implementations MUST NOT provide a
legacy handler alias, compatibility reader, metadata backfill, synthetic proof,
or dual reconciliation path. A fresh database or a database with no such row is
the only supported input to this adoption.

Profiles: base
Verified by: EXT-AC-051, EXT-AC-080

**EXT-REQ-191**
A durable job whose final commit can publish an extension or cross-owner resource MUST commit one `cartulary.extension_job_commit_proof.v2` in the same final database transaction as the authoritative effect and canonical terminal success.

The proof MUST contain exactly:

- `schema_id`, exactly `cartulary.extension_job_commit_proof.v2`;
- `job_id`;
- `owner_profile_id`;
- `operation_kind`;
- `final_commit_id`;
- `idempotency_identity`;
- `normalized_request_sha256`;
- `terminal_result`;
- `terminal_result_sha256`;
- `resource_refs[]`;
- `audit_correlation_id`;
- `committed_at` under the Core canonical UTC timestamp contract.

`idempotency_identity` MUST conform to the exact schema selected by the job-kind contract or be `null` exactly when `idempotency_policy='none'`. `job_id`, `audit_correlation_id`, and `final_commit_id` MUST satisfy EXT-REQ-233. `audit_correlation_id` is `null` exactly when the owner declares no audit occurrence. `terminal_result` MUST satisfy the selected current Core terminal-success
v2 contract and contain the exact original canonical success value committed
to the public Job. Its digest is the SHA-256 of the bytes assigned by Core 01
§17. `resource_refs[]` MUST be the same ordered references, including the
explicit empty array when the canonical terminal object omits that member.

After validating every required member and selected identity contract, the
complete commit proof MUST serialize as RFC-8785 canonical JSON in UTF-8,
without a BOM or trailing LF. `max_proof_bytes` counts exactly this complete
canonical encoding. Equality with the limit is valid; a larger encoding or
nesting depth greater than 32 is invalid before final mutation. Physical
database text, ordinary HTTP JSON, and a language-specific struct encoder
MUST NOT determine that byte count. Canonicalization does not repair invalid
members, types, identities, duplicate keys or Unicode.

Only commit-proof v2 is supported by current bindings. A retained proof MUST
still match the current selected Job contract and its original terminal
digest. No historical terminal/proof encoder, compatibility fallback, stored
digest replacement, conversion or automatic data deletion is introduced.

Committed replay MUST preserve both original correlation identifiers.

A durable precommit cancellation observation MUST conform to `cartulary.extension_job_cancellation_observation.v1` and contain exactly:

- `schema_id`, exactly `cartulary.extension_job_cancellation_observation.v1`;
- `cancellation_request_id`;
- `job_id`;
- `observed_at`;
- `observed_before_final_commit`, exactly `true`.

`cancellation_request_id` and `job_id` MUST satisfy the exact Core owner scalars imported by EXT-REQ-233. `observed_at` MUST satisfy the Core canonical UTC timestamp contract.

When a claimed-profile handler publishes the authoritative effect and terminal
success, its owner transaction MUST first validate the live opaque Jobs
execution identity under the Jobs transition lock. Validation by bare job ID,
validation outside the owner transaction, or reuse of a previously validated
execution is forbidden. A stale, expired, released, or superseded execution
MUST leave the owner effect, proof, terminal job state, idempotency outcome,
audit occurrence, and Collaboration intent unchanged.

Profiles: base
Verified by: EXT-AC-088

**EXT-REQ-131**
`reconcile_inactive_extension_jobs_v1` MUST process each inactive profile as follows:

1. select nonterminal jobs ordered by `submitted_at`, then `job_id`, ascending;
2. fetch at most configured limit plus one and fail before mutation with `extension_reconciliation_limit_exceeded` if the extra row exists;
3. classify every selected job without changing job state;
4. load the digest-bound job-kind contract and validate proof policy, proof schema, proof ownership, request digest, terminal-result schema and digest, resource-reference contracts and bounds, audit correlation, and cancellation observation;
5. fail the complete profile reconciliation before any terminal mutation when any proof is missing where required, malformed, contradictory, or digest-inconsistent;
6. after complete classification succeeds, obtain one opaque Jobs-owned inactive-job grant for each selected row under the Jobs transition lock and apply every typed terminal outcome through those grants in one atomic database transaction and in the same deterministic order; open status strings, raw terminal JSON, and a validate-then-mutate API pair are forbidden;
7. commit no terminal update when classification fails, the reconciliation timeout expires before commit, or any selected update fails;
8. treat an indeterminate reconciliation transaction commit outcome as the fatal `indeterminate_database_commit` condition under EXT-REQ-134.

Outcome precedence MUST use Table 22-A.

**Table 22-A. Inactive-job reconciliation outcome precedence**

| Evidence | Required terminal result |
| --- | --- |
| Valid final-commit proof | Publish the exact stored original terminal success. |
| No final-commit proof and valid precommit cancellation observation | Set `status='canceled'` under the Core common-job contract. |
| Neither proof | Set `status='failed'`, `error_summary.code='extension_profile_unclaimed'`, and `retryable=false`. |
| Invalid, missing-required, or contradictory proof | Fail startup with `extension_unclaim_reconciliation_failed`; do not guess a terminal state. |

A valid final-commit proof takes precedence over cancellation because the authoritative effect committed. The original success MUST be replayed from the stored canonical terminal result; it MUST NOT be reconstructed from current resource state.

The algorithm MUST NOT start an extension worker, create, delete, migrate, or reinterpret extension domain resources, or perform third-party egress.

Profiles: base
Verified by: EXT-AC-052, EXT-AC-053, EXT-AC-088

**EXT-REQ-132**
If the runtime cannot determine a safe reconciliation outcome, startup MUST fail with `extension_unclaim_reconciliation_failed`. It MUST NOT leave the job indefinitely nonterminal after reporting readiness, guess success, select cancellation over a valid commit proof, or publish a newly reconstructed result.

Profiles: base
Verified by: EXT-AC-052, EXT-AC-053, EXT-AC-088

**EXT-REQ-133**
A runtime request, job, renderer, parser, or external dependency failure inside one claimed extension MUST fail the addressed operation under the named owner contract. It MUST NOT automatically remove the profile from the resolved claim set, change discovery to inactive, silently invoke another profile, mutate Base authorization, or initiate process shutdown unless EXT-REQ-134 identifies a fatal integrity condition.

Profiles: base
Verified by: EXT-AC-054

**EXT-REQ-134**
The extension framework MUST initiate fatal integrity shutdown only after detecting one of these conditions:

- an indeterminate final atomic database transaction outcome;
- a canceled operation still active after its EXT-REQ-215 cancellation grace, classified as `operation_cancellation_grace_exhausted`;
- an in-memory canonical-registry, registry-integrity, or resolved-claim-set digest mismatch;
- a committed extension migration-ledger version or digest that does not match committed extension state metadata;
- confirmed loss of the deployment-global application-process lease while the process is starting or serving;
- confirmed loss of the application's recovery serving lease while the process is starting or serving, classified as `recovery_serving_lease_lost`;
- unexpected termination of a mandatory publication listener, job-dequeue gate, or worker after it was prepared or published, classified as `published_component_lost`;
- a staged-object digest, storage-identity, publication-state, or authoritative-reference contradiction, including a committed authoritative object reference whose staging record is not `published`, or a `published` staging record whose committed object reference is absent or digest-inconsistent.

An individual request, job, poll, or listener-handled operation failure is not component termination and MUST remain isolated under EXT-REQ-133. Component loss before listener bind, between bind and serving, or while serving is fatal; the process MUST NOT restart or replace the component in-process. Every other runtime extension failure MUST remain isolated under EXT-REQ-133. A profile owner MUST NOT add a fatal condition through a profile-local error mapping. Adding another fatal condition requires a revision of this requirement and Table 26-A1.

Profiles: base
Verified by: EXT-AC-054, EXT-AC-090, EXT-AC-104, EXT-AC-112

**EXT-REQ-193**
Core 04 is the sole lifecycle and process-exit owner. This subsystem imports the adopted Core 04 fatal and ordinary lifecycles (REQ-04-146 and REQ-04-146a) and MUST NOT define an independent lifecycle. The imported lifecycle MUST admit exactly these transitions:

```text
starting -> terminating -> exited
running  -> quiescing -> terminating -> exited
```

For fatal detection while `starting`, the imported lifecycle MUST close the admission gate, cancel or roll back every precommit operation, close any prepared or bound listener without admitting a public socket, preserve committed state and durable queued jobs, emit exactly one safe fatal diagnostic, and exit with code `70`. It MUST emit no WebSocket terminal event when no public WebSocket was admitted.

For fatal detection while `running`, the imported lifecycle MUST:

1. transition atomically from `running` to `quiescing`; a repeated fatal signal MUST NOT restart the drain deadline;
2. set `/readyz` to HTTP `503` with safe status token `fatal_integrity_failure`;
3. keep `/healthz` at HTTP `200` only while the process remains alive;
4. reject newly admitted HTTP work with HTTP `503`, `error.code='service_unavailable'`, `reason_code='extension_integrity_failure'`, and `retryable=true`;
5. reject new WebSocket upgrades and stop common-job dequeue;
6. close every existing WebSocket with close code `1001` and no terminal event, as Core 04 REQ-04-146a defines for both lifecycles;
7. cancel work that has not crossed its final-commit boundary;
8. allow work whose final commit is already in progress or committed to complete only the publication required to make that committed outcome recoverable;
9. preserve queued durable jobs and committed state;
10. wait no longer than `timeouts.extensions.shutdown_drain_seconds` from entry to `quiescing`;
11. transition to `terminating`, force-close remaining connections and workers, and emit one safe fatal diagnostic;
12. exit with process exit code `70`.

A repeated signal for the same or another fatal condition MUST be idempotent: it MUST NOT reopen admission, duplicate the safe diagnostic, restart a timeout, or change the selected exit code. A startup configuration or ordinary admission failure MUST start no public listener and exit with code `2`; it MUST NOT use fatal shutdown. Core 04 MUST reserve these exact exit codes and readiness/health behaviors before coordinated adoption. A fatal diagnostic MUST NOT contain a secret, incident value, storage identifier, SQL, or raw cryptographic detail.

For `published_component_lost`, the same lifecycle MUST close readiness and admission immediately, drain under the existing deadline, preserve every committed state and queued durable job, and exit `70`. The process MUST NOT return to `running`, rebuild the publication plan, or restart the listener, dequeue gate, or worker in-process; recovery belongs to the external supervisor starting a new process.

For `operation_cancellation_grace_exhausted`, the imported lifecycle MUST close
admission and begin forced termination immediately, with no additional ordinary
drain wait or unbounded callback join. It preserves already committed state and
durable jobs and exits `70`. A normal timeout result MUST NOT be returned while
the operation remains active. Locks and transaction capabilities MUST NOT be
released for reuse by another operation while that callback can still access
them; proven rollback or process termination ends their lifetime. A separately
proven indeterminate commit retains its `indeterminate_database_commit`
classification.

For `recovery_serving_lease_lost`, the same lifecycle MUST close readiness and every admission gate immediately, drain under the existing deadline, preserve committed state and durable queued work, and exit `70`. The process MUST NOT reacquire the lease or return to serving in-process. Recovery's loss of its exclusive target lease is not this fatal condition and remains governed by the Recovery owner contract.

Profiles: base
Verified by: EXT-AC-090, EXT-AC-137, EXT-AC-158

**EXT-REQ-135**
Profile workers MUST start only for claimed profiles and only after complete Stage 6 publication. Inactive profiles MUST have zero active profile workers.

Profiles: base
Verified by: EXT-AC-042, EXT-AC-087

# 23. Backup, restore, portability, and reporting participation

**EXT-REQ-236**
The Extensions shared owner MUST publish one
`cartulary.recovery_state_contribution.v1` contribution for its durable
physical-state bindings. The contribution classifies
`extension_job_cancellation_observations`, `extension_job_commit_proofs`,
`extension_migration_ledger`, `extension_staged_object_references`,
`extension_staged_objects`, and `extension_state_metadata` as
`authoritative_required`. It also declares the Extension staged-object family
and uses the exact physical-state binding, current codec,
snapshot-scoped inventory, post-restore validator, and owner rebuild identities
already governed by this section.

The contribution is declarative shared-owner input. Recovery aggregates and
orchestrates it; Recovery MUST NOT inspect Extension table names, infer staged
object keys, or invoke inactive profile code. Missing, duplicate, or
digest-mismatched Extension contribution data fails recovery-catalog admission.
A restored claimed profile remains unavailable until the existing
compatibility, migration, final validation, and publication gates pass.
Profiles: base
Verified by: EXT-AC-135, EXT-AC-155

**EXT-REQ-136**
Physical backup MUST preserve all authoritative extension state, state-presence logical-family bindings, extension state metadata, migration ledger entries, required idempotency references, job commit proofs, and authoritative object-store content regardless of whether the profile is claimed at backup time.

Required idempotency references include the committed initiating route receipt
for human-owned jobs. Operational Recovery MUST preserve these receipts even
while the owning profile is unclaimed. Preservation MUST NOT invoke the profile,
bypass current authorization, or fabricate a human receipt for a local-operator
job. Core 01 REQ-01-647 owns the authoritative receipt classification and the
separate invalidation of session and authentication-handshake state.

Profiles: base
Verified by: EXT-AC-061

**EXT-REQ-137**
Every profile with durable state MUST register authoritative database object families and authoritative object-storage reference families in the repository schema-ownership and backup manifests. It MUST separately declare derived caches, projections, staged objects, and temporary files as discardable or rebuildable. Physical table, bucket, and object-key layout remains implementation-support data.

Profiles: base
Verified by: EXT-AC-061, EXT-AC-063, EXT-AC-073

**EXT-REQ-223**
Every profile with `state_ownership.kind='extension_versioned'` MUST have one canonical `cartulary.extension_physical_state_binding.v1` build-time object containing exactly:

- `schema_id`, exactly `cartulary.extension_physical_state_binding.v1`;
- `profile_id`;
- `state_presence_manifest_sha256`;
- `bindings[]`.

Each `bindings[]` row MUST contain exactly:

- `binding_id`;
- `logical_family_id`;
- `storage_kind`;
- `physical_ref`;
- `state_class`;
- `backup_inclusion`;
- `restore_order_group`;
- `backup_codec_id`;
- `backup_codec_sha256`;
- `post_restore_validation_algorithm_id`;
- `rebuild_algorithm_id`.

`state_presence_manifest_sha256` MUST equal the current canonical profile manifest's `extension_state_presence_manifest_sha256_v1` digest.

`binding_id` MUST equal `<profile_id>.<local_key>` under Table 4-B. `storage_kind` MUST equal `postgres`, `object_store`, or `filesystem`. `state_class` MUST equal `authoritative` or `derived`. An authoritative row's `logical_family_id` MUST resolve exactly once in the digest-bound state-presence manifest. A derived row's `logical_family_id` MUST NOT resolve in that manifest; the binding row is its sole family declaration. Logical family IDs MUST be unique across authoritative and derived rows. `backup_inclusion` MUST equal `required` or `excluded_rebuildable`. An authoritative binding MUST use `backup_inclusion='required'`. A derived binding MUST use `backup_inclusion='excluded_rebuildable'` and declare a rebuild algorithm. In contract major `1`, every `filesystem` binding MUST be derived and `excluded_rebuildable`; authoritative filesystem binding is invalid. `restore_order_group` MUST be a JSON integer in `0..1024`.

`physical_ref` MUST be an opaque, non-secret implementation-local storage selector containing `1..512` UTF-8 bytes. It MUST contain no credential, endpoint host, bucket name, object key, database name, absolute filesystem path, query, fragment, C0 or C1 control, or incident value. It MUST NOT appear in public responses, ordinary diagnostics, telemetry, portability payloads, profile descriptors, or conformance findings. Its resolution to actual implementation storage is build-time implementation data and MUST preserve the exact one-to-one binding checks in this requirement.

`backup_codec_id` MUST satisfy the public schema-ID scalar and identify the exact EXT-REQ-235 codec for the row. `backup_codec_sha256` MUST equal that codec's `extension_backup_binding_codec_sha256_v1` digest. `post_restore_validation_algorithm_id` MUST equal the exact shared storage-owner algorithm in Table 23-E for the row's `storage_kind`. It MUST resolve through the Core backup/restore algorithm registry and packaged Core implementation binding, not through profile executable code. `rebuild_algorithm_id` MUST be non-null exactly when `state_class='derived'` and `backup_inclusion='excluded_rebuildable'`; otherwise it MUST be `null`. A rebuild algorithm MUST resolve through the typed algorithm registry and profile implementation binding. Any rebuild execution MUST occur only after the profile is claimed and its compatibility and final-state admission have succeeded.

`bindings[]` MUST contain `1..4096` rows, reject duplicate `binding_id`, `logical_family_id`, and `physical_ref` values, and sort by `restore_order_group`, then `logical_family_id`, then `binding_id`, using ascending numeric or UTF-8 order as applicable. Every authoritative logical family in the state-presence manifest MUST have exactly one required backup binding. Every physical authoritative store owned by the implementation MUST appear exactly once. Derived state never affects state presence and MUST NOT be a backup source for authoritative state.

The object MUST serialize under `extension_registry_canonical_json_v1`, contain `1..1048576` canonical bytes, and have digest `extension_physical_state_binding_sha256_v1`.

Backup, restore, and conformance MUST use this digest-bound mapping. The implementation binding MUST repeat and exactly match every initialization algorithm and definition digest, backup codec ID and digest, rebuild algorithm, transaction-participant limit, and supporting schema identity required by the profile. Physical names remain implementation-specific and do not become public interoperability contracts. During inactive-profile restore, the shared storage-owner validator MUST verify restored count, byte length, codec, and digest parity against the backup manifest for the binding without parsing profile semantics or executing profile code. Excluded rebuildable derived state remains absent until a later successful claim invokes its rebuild algorithm. Missing authoritative binding, extra undeclared authoritative storage, inactive-profile exclusion, unvalidated restore, or unrebuildable excluded derived state is a conformance failure.

Profiles: base
Verified by: EXT-AC-116, EXT-AC-132, EXT-AC-135

**EXT-REQ-235**
Every physical-state binding MUST resolve to one canonical `cartulary.extension_backup_binding_codec.v4` object containing exactly:

- `schema_id`, exactly `cartulary.extension_backup_binding_codec.v4`;
- `backup_codec_id`;
- `binding_id`;
- `storage_kind`;
- `codec_contract_ref`;
- `logical_identity_algorithm_id`;
- `content_encoding_algorithm_id`;
- `max_items`;
- `max_entry_bytes`;
- `max_binding_bytes`.

The codec ID and binding ID MUST equal the physical-binding row. `storage_kind` MUST equal that row's storage kind. The three algorithm or contract identifiers MUST resolve to exact packaged implementation-binding definitions covered by registry integrity. `codec_contract_ref` names the versioned logical contract; its immutable identity MUST change when its logical interpretation changes. It MUST NOT be a documentation path, inferred database serialization, unversioned name, or executable callback. Shared storage support MUST resolve it through a typed admitted catalog. A missing, ambiguous, wrong-storage-kind or unresolved reference is `extension_registry_invalid` before capture or mutation. `max_items` MUST be a JSON integer in `1..1048576`; `max_entry_bytes` and `max_binding_bytes` MUST be JSON integers in `1..9223372036854775807`, with `max_entry_bytes <= max_binding_bytes`. An empty binding remains admitted because its actual item and content-byte counts are zero. The codec object MUST serialize under `extension_registry_canonical_json_v1`, contain `1..1048576` bytes, and have digest `extension_backup_binding_codec_sha256_v1`. The removed `historical_restore_codecs` member, including `[]` or `null`, is an unknown member and MUST fail closed; no default, alias or compatibility collection exists.

For any byte string `x`, define:

```text
frame(x) = uint64_big_endian_length(x) || x

digest_input =
  "cartulary.extension.binding.v1\0"
  + frame(binding_id_utf8)
  + frame(storage_kind_utf8)
  + frame(decimal_item_count_ascii)
  + each ordered entry

entry =
  frame(logical_identity_bytes)
  + frame(raw_32_byte_content_sha256)
  + frame(decimal_byte_length_ascii)

binding_digest = SHA256(digest_input)
```

The length prefix is the unsigned 64-bit length of `x` in exactly eight big-endian bytes. Decimal counts and byte lengths use base-10 ASCII with no sign and no leading zero except `0`. Entry identities MUST contain `1..4096` bytes. The item count MUST be `0..max_items`; each entry byte length MUST be `0..max_entry_bytes`; and the sum of entry content byte lengths MUST be `0..max_binding_bytes`. The first excess MUST fail before partial backup publication; truncation is forbidden. Entries sort by unsigned lexicographic `logical_identity_bytes`; duplicate identities are invalid. An empty binding has item count `0`, no entries, and the digest of the remaining framed input. `binding_digest` is stored as exactly 64 lowercase hexadecimal characters encoding the raw SHA-256 result. The backup manifest MUST record the exact binding ID, storage kind, item count, binding digest, codec ID, and codec digest.

A PostgreSQL codec MUST map each row to canonical JSON under `extension_registry_canonical_json_v1` using stable logical field IDs declared by `codec_contract_ref`, use those canonical bytes as the content bytes, and hash those exact bytes; physical table or column names and database-native row serialization are forbidden digest inputs. An object-store codec MUST hash the exact immutable object bytes and use the codec's declared logical object identity. A filesystem codec MUST use a normalized relative POSIX path as logical identity and hash exact regular-file bytes; a leading slash, backslash, NUL, empty segment, `.`, `..`, symlink, or non-regular file is invalid.

Restore MUST select only the exact current codec ID and digest from backup metadata before any restore mutation. A noncurrent, unrecognized or unpackaged pair MUST fail with `backup_binding_codec_unsupported`; codec v3 is not current. A recognized current pair whose packaged bytes do not match its digest is `extension_registry_invalid`. Historical readers, converters, dual writers, inference, aliases and best-effort decoding are forbidden. Incompatible input MUST NOT cause automatic reset or deletion of existing state.

Restore contract v1 admits only a stopped deployment whose target authoritative state, extension metadata, migration ledger, authoritative object references, and nonterminal extension jobs are all empty. A running, serving, quiescing, or nonempty target MUST be rejected before any restore mutation; in-place or merge restore is unsupported. Restore MUST sort bindings by ascending numeric `restore_order_group`, then ascending UTF-8 `logical_family_id`, then `binding_id`. It MUST decode, enforce bounds, write, and run the shared post-restore validator for one binding before advancing to the next. Parallel binding mutation is forbidden. Core 01 REQ-01-648 owns the authenticated current PostgreSQL snapshot and proof transport; it imports these logical codec and binding-digest rules.

A failed or interrupted target MUST remain non-serving and MUST NOT be admitted by startup until the restore owner proves a complete valid restore or the target is discarded through an owner-defined recovery procedure. Profile semantic admission code MUST never be invoked during structural restore, regardless of the backup's prior claim state. Current-codec structural restore MUST enforce the contributed Network Flow endpoint ordering, closed direction/evidence and source-profile correspondence constraints through owner-declared SQL predicates inside the restore transaction. These structural predicates do not invoke a live profile, repair data, or establish claim readiness. Derived extension state remains absent during restore and may be rebuilt only after a later successful claim has completed compatibility, migration, final validation, and publication admission. Physical preservation does not certify profile semantic validity or availability.

Physical backup is implementation-binding-specific. Incident Portability remains the logical cross-implementation interchange boundary and MUST NOT expose physical codec frames or storage identities.

Profiles: base
Verified by: EXT-AC-135, EXT-AC-155

**Table 23-E. Shared post-restore binding validators**

| `storage_kind` | Required `post_restore_validation_algorithm_id` | Exact validation scope |
| --- | --- | --- |
| `postgres` | `extension_validate_postgres_binding_restore_v1` | Apply the exact EXT-REQ-235 codec, then compare binding identity, codec ID/digest, row count, entry identities, byte lengths, content hashes, and binding digest with the backup manifest. |
| `object_store` | `extension_validate_object_store_binding_restore_v1` | Apply the exact EXT-REQ-235 codec, then compare binding identity, codec ID/digest, object count, entry identities, exact immutable-byte hashes, byte lengths, and binding digest. |
| `filesystem` | `extension_validate_filesystem_binding_restore_v1` | Apply the exact EXT-REQ-235 codec, reject forbidden path or file forms, then compare binding identity, codec ID/digest, ordered relative paths, file hashes, byte lengths, and binding digest. |

Every validator result MUST be `valid` or `invalid` under `cartulary.extension_binding_restore_validation_result.v1`. A storage read failure, missing item, extra item, digest mismatch, byte-length mismatch, symlink, non-regular file, or manifest mismatch is `invalid`; it MUST NOT be repaired, ignored, or converted into a profile-semantic validation result.

**EXT-REQ-138**
Restore MUST preserve inactive extension state without invoking profile semantic code, semantically migrating it, or exposing it. A profile claimed after restore MUST complete physical binding and codec validation, state-presence and metadata validation, compatibility and any migration, and then final state validation exactly once before availability. A migrated restored profile uses each migration step's pending-state validator but no intermediate final validator. Derived state, when rebuilt after successful claim admission, MUST use only declared authoritative inputs.

Profiles: base
Verified by: EXT-AC-062, EXT-AC-063

**EXT-REQ-139**
Every incident-scoped profile MUST declare exactly one `incident_portability_mode`. Silent omission of authoritative extension state from an incident bundle is forbidden unless the selected mode explicitly declares that no authoritative incident state exists.

Profiles: base
Verified by: EXT-AC-034, EXT-AC-066, EXT-AC-073, EXT-AC-094

**EXT-REQ-232**
Every `incident_portability_participant` contribution MUST resolve to one canonical `cartulary.extension_participant_specialization.v5` containing exactly:

- `schema_id`, exactly `cartulary.extension_participant_specialization.v5`;
- `profile_id`;
- `participant_id`;
- `participant_kind`;
- `shared_context_schema_id`;
- `operations[]`.

`participant_kind` MUST equal `incident_portability`. `shared_context_schema_id` MUST equal the exact context in Table 23-D. Each `operations[]` row MUST contain exactly:

- `operation_kind`;
- `result_schema_id`;
- `algorithm_id`;
- `output_schema_id`;
- `ordering_algorithm_id`;
- `state_family_ids[]`;
- `max_input_bytes`;
- `max_output_bytes`;
- `max_items`.

`operations[]` MUST reject duplicate `operation_kind` values and sort by ascending UTF-8 bytes of `operation_kind`; array position has no other semantic meaning, and the specialization digest uses that order. The operation set and each `result_schema_id` MUST equal Table 23-D for the participant kind and operation. `shared_context_schema_id` is the complete serialized input schema for every operation of that specialization; an operation MUST NOT extend the shared context with profile-local members. Algorithm, result, and output schema IDs MUST resolve through current typed registries and implementation bindings. Authorization, redaction, and error behavior remains normative in the applicable product specifications and MUST be exercised directly; participant contracts MUST NOT carry requirement identifiers or synthetic provenance references.

`state_family_ids[]` MUST contain `0..64` unique logical state-family IDs sorted by UTF-8 bytes. Portability IDs MUST resolve in the authoritative state-presence manifest. `max_input_bytes` and `max_output_bytes` MUST be JSON integers in `1..67108864` and `0..67108864`, respectively; `max_items` MUST be a JSON integer in `0..1048576`. `max_input_bytes` limits canonical context and member-catalog metadata. Bulk member bytes are governed separately by Core archive limits and owner record bounds. `max_items` independently limits both the selected input item count and emitted output item count. `max_output_bytes=0` permits shared-owner omission only in matrix rows that require no participant invocation. A required serialized participant result exceeds that limit; the limit does not introduce an empty or omit participant-result variant. `max_items=0` means the scoped input accessor exposes no selected item and the result emits no item. `ordering_algorithm_id` is required even when the output can contain at most one item; in that case it MUST resolve to an exact identity-order algorithm.

Portability accounting MUST use the selected operation's admitted limits and
state-family selection. Export and import limits remain independent even when
their current values coincide. No projection or shared owner may substitute a
constant or the other operation's limits. Input and output accounting is:

| Operation | Selected input items | Emitted output items | Input metadata bytes | Output metadata bytes |
| --- | --- | --- | --- | --- |
| Export | The operation's selected logical state-family streams, including empty streams. | The members actually emitted into the profile catalog, including zero-byte members. | Canonical shared context. | Canonical export result plus canonical member catalog. |
| Import | The verified members in the admitted profile catalog, including zero-byte members. | Operation-owned preparation members plus staged publication members; each member counts once. | Canonical shared context plus the exact admitted canonical catalog. | Canonical preparation result plus the shared owner's canonical publication metadata. |

Each standalone canonical metadata object includes its canonical framing bytes.
The two item counts are independently bounded by `max_items`; input and output
byte sums are independently bounded by their respective limits. Count selected
input before exposing a participant capability, and enforce output item limits
before allocating or writing the next member. Metadata overflow rejects before
publication and abandons operation-owned output. Re-reading a selected member
does not select a second item. Rows inside streamed members and bulk blob bytes
are not metadata items or metadata bytes; Core archive ceilings and the source
owner's record limits still apply. The generic accessor accounting in
EXT-REQ-221 uses these portability-specific units.

The specialization MUST define all profile-specific input selection, payload/output schema, ordering, authorization, redaction, error mapping, state-family access, and limits. It MUST NOT contain physical table, bucket, object key, package, component, callback, secret, incident value, or deployment endpoint data. It MUST serialize under `extension_registry_canonical_json_v1`, contain `1..1048576` canonical bytes, and have digest `extension_participant_contract_sha256_v1` equal to the contribution's `participant_contract_sha256`.

Profiles: base
Verified by: EXT-AC-117, EXT-AC-134, EXT-AC-144

A `snapshot_reporting_participant` that reads selected immutable Graph input
MUST instead bind `cartulary.extension_reporting_source_contract.v1`. This closed
object contains exactly `schema_id`, `profile_id`, `participant_id`,
`participant_kind` (exactly `snapshot_reporting`), `projection_schema_id`,
`label_schema_id`, `read_algorithm_id`, `ordering_algorithm_id`,
`state_family_ids`, `max_vertices`, `max_edges`, and `max_label_bytes`.
It uses the same canonical encoding, digest, logical-only metadata and exact
state-family ownership rules as a specialization. Its schema and algorithm
references MUST resolve to the actual typed implementation before publication.
Vertex and edge limits are positive integers bounded by the current Graph owner
limits; the label-byte limit is a positive integer at most 67,108,864.

This native source read is distinct from Table 23-D/F's artifact `emit` operation.
Only an admitted claimed source may be registered. A read requires current
readiness and an exact selected result. Missing, inactive, stale, malformed,
over-limit or unavailable selections fail closed without an invented empty
result. The caller owns authorization, the transaction and its deadline. The
source MUST respect cancellation and MUST NOT commit, mutate state, create a
transaction, perform egress or apply presentation redaction. Reporting applies
disclosure and redaction to the typed candidates before freezing its input.
Structural Recovery MUST NOT invoke a source reader. Source contracts MUST NOT
carry a generic emission context, output reference or result envelope.

**Table 23-D. Participant specialization operation sets**

| `participant_kind` | `shared_context_schema_id` | Exact operation-to-result mapping |
| --- | --- | --- |
| `incident_portability` | `cartulary.extension_portability_participant_context.v2` | `export` -> `cartulary.extension_portability_export_result.v2`; `import` -> `cartulary.extension_portability_import_preparation_result.v2` |

**Table 23-F. Shared-owner and profile-code invocation matrix**

| Operation | Authoritative-state and claim condition | Required invocation behavior |
| --- | --- | --- |
| Portability export | No authoritative state; any claim state | Shared owner returns `omit`; invoke no profile code. |
| Portability export | Authoritative state present; claimed and participant mode | Invoke the typed participant. |
| Backup enumerate | Any state or claim condition | Shared owner enumerates the physical-state binding; invoke no profile code. |
| Restore validate | Any state or claim condition | Shared storage validator executes EXT-REQ-235; invoke no profile code. |
| Restore rebuild | Claimed profile with an excluded derived binding requiring rebuild | Invoke only that binding's declared rebuild algorithm. |
| Restore rebuild | Every other condition | Perform no rebuild and invoke no profile code. |
| Portability import with payload | Claimed and compatible | Invoke the typed participant irrespective of prior target state. |
| Portability import with payload | Any other condition | Fail under Table 23-B before profile-code invocation. |

**EXT-REQ-221**
The shared portability and Snapshot/Reporting participant boundaries are closed logical interfaces. Each participant contribution MUST bind its specialization or typed Reporting source contract through `participant_contract_ref` and `participant_contract_sha256`. Generic participant invocation MUST follow Table 23-F exactly; typed source reads follow EXT-REQ-232. Both may occur only for `claim_state='claimed'`. Shared-owner enumeration, omission, empty-result, and storage validation are not participant-algorithm invocations and MUST run in the Table 23-F rows that require them.

The shared `claim_state` vocabulary is exactly `claimed`, `unclaimed`, and `recognized_unclaimable`. `state_present` is Boolean. For an `extension_versioned` profile with present authoritative state, `state_version` MUST be the exact stored positive state version; otherwise it MUST be `null`. Every `authorization_view_sha256`, `redaction_profile_sha256`, payload digest, output digest, and physical-binding digest MUST be a SHA-256 digest string. Every `timeout_seconds` MUST equal the effective Table 9-C value for the participant kind.

`cartulary.extension_portability_participant_context.v2` binds the operation,
profile, public contract major, claim, incident and exact content schema. Import
also binds its destination operation, stored state version and canonical member
catalog digest. Authorization comes from the admitting shared owner and MUST be
rechecked before publication. Process-local capabilities are separate from
serialized metadata: export receives an owner-specific incident-scoped snapshot
reader, confined member writer and typed actor-reference collector; import
receives only declared verified members, the admitted historical actor roster,
and operation-scoped staging. No capability exposes SQL, transaction lifecycle,
physical object paths, permissions or profile activation to participant code.

The shared owner MUST omit absent authoritative state without invoking a
participant. A participant invoked for present state MUST emit at least one
member and return `cartulary.extension_portability_export_result.v2` containing
exactly `schema_id`, `kind='members'`, `content_schema_id`, `contract_major`, and
`state_version`. The shared owner records the members actually emitted and writes
`ext/extensions/{profile_id}/catalog.json`, with schema
`cartulary.incident_bundle_extension_members.v2` and exactly `schema_id`,
`profile_id`, `contract_major`, `state_version`, `content_schema_id`, and `members`.
Each member contains exactly `path`, `byte_size`, and unprefixed lowercase
`sha256`; paths MUST be unique, confined below
`ext/extensions/{profile_id}/members/`, and sorted by UTF-8 bytes in the catalog.
Catalog bytes use `extension_registry_canonical_json_v1`. Unknown, missing,
duplicate, changed or undeclared members MUST reject before participant execution.
The profile content schema owns record ordering, counts, dependency declarations,
source identity and semantic cross-reference validation.

Import MUST return `cartulary.extension_portability_import_preparation_result.v2`
with exactly `schema_id`, `status='prepared'`, `participant_input`,
`participant_input_sha256`, and `staged_output_refs`. The descriptor MUST bind the
operation, incident, participant contract and admitted catalog/content identities.
It remains inert until supplied to EXT-REQ-219. References MUST be unique sorted
`extension_safe_logical_ref_v1` values issued by this operation's scoped staging
capability. Preparation cannot mutate authoritative state or publish objects.
All authoritative writes and ownership publication MUST share the final commit;
precommit failure abandons staging, while uncertain outcomes first resolve the
durable operation receipt.

Per-participant and aggregate metadata/prepared-descriptor ceilings remain
`67108864` bytes. Bulk bytes use the separate Core archive ceilings, including
cumulative extracted-byte and member-count limits; each owner additionally bounds
individual records. No bulk base64/inline representation, predecessor payload
reader or compatibility adapter is permitted. Shared owners collect typed actor
references from every participant before finalizing the portable roster.

The former generic Snapshot/Reporting emitter context/result v1 and
`cartulary.extension_participant_specialization.v3` are retired and MUST be
rejected at generation and admission. No reader, alias or conversion is
provided. `timeouts.extensions.snapshot_reporting_participant_seconds` is an
unknown configuration key. Reporting uses its manifest-owned deadlines; native
source reads use the caller deadline. The transaction-participant timeout does
not replace either owner deadline.

The shared storage validator receives the exact admitted physical binding,
current codec, expected binding proof and a read-only accessor restricted to that
binding. These process-local inputs are not a profile callback or a serialized
participant context. They MUST expose no other binding or profile capability.
Its result MUST contain exactly `schema_id`, `binding_id`, `status` and
`findings`. `schema_id` MUST equal
`cartulary.extension_binding_restore_validation_result.v1`; `binding_id` MUST
equal the requested binding. `status` MUST be `valid` with an empty findings
array or `invalid` with 1..256
`cartulary.extension_transaction_participant_finding.v1` entries. Findings obey
EXT-REQ-219's path, owner mapping, secrecy, uniqueness and ordering rules.
Unknown members, duplicate members, wrong types and invalid null are rejected.
Result classification obeys EXT-REQ-225, including overflow precedence;
canonical result bytes are bounded at 67108864. The caller derives the owner
from the admitted binding, never from returned content. A failed result stops
advancement to the next binding and follows the Recovery failure/quarantine
contract. No profile code may execute.

Enumeration returns the admitted physical-binding catalog through the Recovery
source port. Rebuild dispatch uses each excluded derived binding's declared
typed algorithm after successful claim admission; neither requires a generic
participant result or a second operation registry. Recovery operations retain
their Recovery-owned deadlines and cancellation behavior; later claim/rebuild
work retains its existing lifecycle deadline.

`cartulary.extension_participant_contract.v1`, the retired profile backup
participant context/result, and the `backup_restore` specialization kind are
not current and MUST be rejected at generation and admission. No reader,
converter, alias or historical support is admitted. The current closed
specialization contract is `cartulary.extension_participant_specialization.v5`;
only its current canonical digest is admitted. The removed
`timeouts.extensions.backup_restore_participant_seconds` key is unknown
configuration, with no alias or replacement Extensions key.

All serialized participant inputs and results MUST reject unknown members, duplicate members, wrong types, and explicit invalid `null`. For a claimed-profile generic specialization invocation, the shared owner MUST provide one process-local read-only input accessor constrained to the exact context references and `state_family_ids[]` in the specialization. The accessor MUST enforce `max_input_bytes` and `max_items` using EXT-REQ-232's operation-specific metadata and logical-item units, MUST apply the specialization ordering before exposure, and MUST reject any attempt to enumerate or read another incident, snapshot, payload, binding, or logical family. The accessor MUST NOT be serialized, persisted, logged, returned, or retained after invocation.

A participant result returned after its deadline is discarded under EXT-REQ-215. Backup and restore for inactive profiles MUST use the physical state binding and shared validators without profile code. A participant MUST NOT discover physical storage, incident data, another owner's state, secrets, or egress capability outside its exact context, scoped accessor, and specialization.

Profiles: base
Verified by: EXT-AC-117, EXT-AC-134

**EXT-REQ-140**
For `incident_portability_mode='participant'`, the named profile owner MUST specialize the context and result schemas in EXT-REQ-221. The specialization MUST define logical export and import schema IDs and versions, canonical payload bytes and digest, authorization inputs, state and claim behavior, validation and errors, byte and item bounds, ordering, target publication participation, and every compatibility case in EXT-REQ-198. Unknown payloads remain inert and MUST NOT be executed.

Profiles: base
Verified by: EXT-AC-066, EXT-AC-073, EXT-AC-094

**EXT-REQ-141**
For `incident_portability_mode='blocked_when_present'`, Incident Portability MUST evaluate the exact `cartulary.extension_state_blocking_predicate.v1` object under EXT-REQ-222. When it evaluates true, export MUST fail before bundle publication with `incident_bundle_export_rejected`, `reason_code='extension_state_not_portable'`, `retryable=false`, and the selected safe `profile_id`. Error details contain exactly `reason_code` and `profile_id`; a family ID, count, physical identity, capability value, or profile-authored detail is forbidden. When multiple profiles block, Incident Portability evaluates recognized profiles in ascending UTF-8 byte order and discloses only the first blocking profile. The implementation MUST NOT silently omit state or publish a partial-success bundle.

The authoritative evaluation MUST run inside the final export publication transaction after acquiring the shared per-incident serialization boundary used by authoritative state-changing paths. Every current or future owner of a `blocked_when_present` family MUST acquire that same boundary before committing state for the incident. An earlier read MAY avoid bundle construction but is not authoritative. The successful descriptor and terminal result MUST commit only after the final evaluation passes. A final blocking result MUST roll back publication and remove any physical object written before the decision, leaving no durable or public reference. The evaluator remains declarative: it MUST NOT invoke profile code, accept a profile callback, or learn profile-owned physical storage identities.

Profiles: base
Verified by: EXT-AC-034, EXT-AC-064, AC-544

**EXT-REQ-222**
`cartulary.extension_state_blocking_predicate.v1` is closed in contract major `1` to exactly:

```json
{
  "schema_id":"cartulary.extension_state_blocking_predicate.v1",
  "kind":"any_authoritative_state_present",
  "family_ids":["..."]
}
```

`family_ids[]` MUST contain `1..256` unique logical family IDs declared by the profile's state-presence manifest and sort by ascending UTF-8 bytes. The shared evaluator returns true when any named family contains at least one retained authoritative member.

Present state includes active state, soft-deleted retained state, failed-but-retained state, retained authoritative job or resource state assigned to the family, and migration metadata only when the profile owner explicitly classifies that metadata as authoritative state. Disposable projections, caches, temporary files, staged orphan objects, ordinary audit rows, and generic job rows do not count unless explicitly assigned to an authoritative family.

The evaluator MUST use shared state-presence bindings and MUST NOT invoke inactive or retired profile code, migrations, workers, dependency probes, external egress, or arbitrary callbacks. A new predicate kind requires a new schema or contract major.

Profiles: base
Verified by: EXT-AC-118, AC-544

**EXT-REQ-142**
Network Flow MUST use `incident_portability_mode='participant'` under section 31. Its contribution includes all five retained families, selected-source bindings and Imports-owned committed-source dependencies. Unsupported or disabled destinations reject before incident publication.

Profiles: network_flow_activity
Verified by: EXT-AC-064, EXT-AC-072

**EXT-REQ-143**
Every profile MUST declare `snapshot_reporting_mode`. A profile with `no_participation` MUST NOT be queried or included by Snapshot and Reporting because it is claimed, visible in the UI, referenced by browser-local state, or present in physical backup. That omission is intentional and complete for contract major `1`.

Profiles: base
Verified by: EXT-AC-035, EXT-AC-065, EXT-AC-073, EXT-AC-094

**EXT-REQ-144**
A `snapshot_reporting_mode='participant'` owner MUST bind the typed source contract in EXT-REQ-232 and define exact selected inputs, immutable source references, claim/readiness behavior, typed result schemas, ordering, redaction interaction, errors and byte/item limits. Selection is explicit; no source read or state-presence probe occurs merely because a profile is claimed or retains unrelated state. Snapshot and Reporting owners retain orchestration and output ownership. The Core-managed `snapshot_reporting` profile itself uses `no_participation`; its own rendering is not a source contribution.

Profiles: base
Verified by: EXT-AC-035, EXT-AC-065, EXT-AC-094

**EXT-REQ-198**
Incident Portability MUST apply Tables 23-A and 23-B. The shared declarative state-presence evaluator MUST run whenever the selected matrix row depends on whether authoritative state is present. For publication-blocking decisions its reads MUST use the final publication transaction and shared incident serialization boundary required by EXT-REQ-141. Omission behavior: it is not invoked for a row whose result is independent of state presence. Arbitrary profile code, profile migration, profile workers, external probes, and third-party egress MUST NOT run for an inactive profile during portability admission.

Profiles: base
Verified by: EXT-AC-094, AC-544

**Table 23-A. Incident portability export matrix**

| Portability mode | Authoritative state present | Source claim state | Required export result |
| --- | ---: | --- | --- |
| `no_authoritative_incident_state` | No | Any | Emit no profile payload. |
| `no_authoritative_incident_state` | Yes | Any | Fail owner-integrity validation before bundle publication. |
| `participant` | No | Any | Shared owner returns `omit` and emits no profile payload without invoking profile code. |
| `participant` | Yes | Claimed | Invoke the typed participant and require the valid nonempty member result and catalog defined by EXT-REQ-221. |
| `participant` | Yes | Unclaimed or recognized unclaimable | Fail before bundle publication with `extension_state_unavailable_for_portability`. |
| `blocked_when_present` | No | Any | Continue without profile payload. |
| `blocked_when_present` | Yes | Any | Fail before bundle publication with the owner blocking reason. |

**Table 23-B. Incident portability import matrix**

| Profile payload | Target condition | Required import result |
| --- | --- | --- |
| Absent | Any | Perform no profile action. |
| Present | Profile unrecognized | Fail before target publication; retain no active payload interpretation. |
| Present | Profile recognized unclaimable | Fail before target publication. |
| Present | Profile claimable but unclaimed | Fail before target publication. |
| Present | Profile claimed with unsupported contract major, state version, lineage, schema, or digest | Fail before target publication. |
| Present | Profile claimed and compatible | Invoke the typed participant irrespective of prior target state and join final target publication. |

Contract major `1` defines no store-now-activate-later portability payload. Unknown or inactive payloads remain inert and cause import failure before publication.

**EXT-REQ-199**
Snapshot and Reporting MUST apply Table 23-C.

Profiles: base
Verified by: EXT-AC-094

**Table 23-C. Snapshot and Reporting claim-state matrix**

| Mode | Explicit source selection | Claim/readiness | Required behavior |
| --- | --- | --- | --- |
| `no_participation` | None | Any | No profile query or contribution. |
| `no_participation` | Requested | Any | Reject the unsupported selection under the Reporting owner mapping. |
| `participant` | None | Any | No source read or implicit state enumeration; Core snapshot/report execution remains available. |
| `participant` | Requested | Claimed and ready | Read only the exact selected current result through the typed source port; reject missing, stale, malformed or over-limit input before publication. |
| `participant` | Requested | Unclaimed, recognized unclaimable or not ready | Reject the selection under the Reporting owner mapping without executing source code. |

A future read-only inactive-state portability or reporting adapter requires a later contract major. An implementation MUST NOT create one locally in v1.

**EXT-REQ-145**
This NLSpec creates no generic whole-incident extension purge. A future Core incident-removal owner MUST explicitly include each extension owner, idempotency references, job proofs, migration metadata, retained diagnostics, bindings, object references, and audit-retention consequences in one owner-approved removal contract.

Profiles: base
Verified by: EXT-AC-041, EXT-AC-050

# 24. Security, secrets, and external egress

**EXT-REQ-146**
All executable extension code and browser assets MUST be packaged with the application and covered by the ordinary build, dependency, provenance, vulnerability, and release controls. Uploaded documents, reference packs, portability bundles, import files, database values, owner fragments, descriptors, bindings, and object-store objects MUST be treated as data, not executable extension packages.

Profiles: base
Verified by: EXT-AC-066, EXT-AC-070

**EXT-REQ-147**
Every claimed extension request, job read, job cancellation, workspace open, preview, download, and mutation MUST rederive current authentication and authorization through the Core 04 contract named by the route, job, or workspace owner. Profile claim, discovery visibility, workspace visibility, cached browser state, implementation binding, and `deployment_admin` alone MUST NOT authorize incident data.

Profiles: base
Verified by: EXT-AC-032, EXT-AC-034, EXT-AC-038

**EXT-REQ-148**
An extension MUST use Core 04 `secret_ref_v1` for deployment-local secret material. Raw secrets MUST NOT appear in dependency snapshots, owner fragments, descriptors, registries, integrity objects, bindings, discovery, browser state, incident data, workbook rows, public errors, startup findings, jobs, job proofs, audit output, readiness output, logs, telemetry, generated fixtures outside a harness-owned secret boundary, or WebSocket payloads.

Stage 2 secret validation MAY establish that a declared reference can be resolved through the Core 04 local secret boundary. Omission behavior: it MUST NOT reveal, persist in an extension artifact, transmit, compare in diagnostics, or consume the secret for third-party authentication during preflight.

Profiles: base
Verified by: EXT-AC-069

**EXT-REQ-149**
`egress_mode` defaults to `none`. A profile with `egress_mode='none'` MUST make no third-party request from its HTTP routes, workers, browser code, migrations, startup preflight, validation, background reconciliation, portability admission, reporting admission, or fatal shutdown. Calls to Cartulary's own Postgres, object storage, same-origin application routes, and deployment-local secret provider are not third-party egress.

Profiles: base
Verified by: EXT-AC-067

**EXT-REQ-150**
A profile with `egress_mode='owner_declared'` MUST define every item in Table 24-A. A missing item, unresolved locator, or open delegation blocks claimability.

Profiles: base
Verified by: EXT-AC-068, EXT-AC-073

**Table 24-A. Required egress declaration**

| Egress concern | Required owner contract |
| --- | --- |
| Destination | Exact configuration keys and destination validation. |
| Protocol | Exact allowed protocol and method family. |
| TLS | Certificate and hostname validation; no insecure bypass. |
| Allowed data | Exhaustive data categories permitted to leave the deployment. |
| Prohibited data | Exhaustive sensitive categories that MUST NOT leave. |
| Initiator | Exact role, route, action, and whether explicit user action is required. |
| Disclosure | User-visible disclosure before transmission when incident data leaves the deployment. |
| Audit | Exact admitted, success, failure, and cancellation occurrences. |
| Timeout | Exact default, maximum, and timeout result. |
| Retry | Exact retry count, retryable conditions, and deterministic backoff. |
| Rate limit | Exact deployment and actor limit. |
| Size limits | Exact request and response byte ceilings. |
| Cancellation | Observable cancellation and post-send behavior. |
| Disconnected behavior | Exact failure without fallback or hidden queueing. |
| Redaction | Exact transformation before transmission. |
| Secret handling | Exact `secret_ref_v1` keys and no-secret-output rules. |
| Partial result | Exact retain, discard, or publish behavior. |
| Startup probe | Exact read-only probe, timeout, safe result, and prohibition on external mutation. |

**EXT-REQ-151**
Browser code MUST NOT send incident-authored content, evidence bytes, filenames, indicators, hostnames, identities, investigative queries, or extension resource values directly to third-party endpoints. An owner-declared egress flow MUST be server-mediated unless a later adopted security owner defines a browser boundary explicitly.

Profiles: base
Verified by: EXT-AC-067, EXT-AC-068

**EXT-REQ-152**
A profile that accepts uploaded or imported data MUST define byte ceilings, record ceilings, nesting limits, archive limits when archive input is accepted, explicit archive rejection when it is not accepted, parsing timeouts, cancellation, inert-content handling, and safe diagnostics. HTML, scripts, macros, formulas, remote assets, executable metadata, and package manifests MUST remain inert unless an adopted owner defines one safe non-executable transformation.

Registry, binding, migration-definition, and job-proof digests are integrity evidence. They MUST NOT be accepted as passwords, bearer credentials, signing keys, authorization grants, or substitutes for current authentication and authorization.

Profiles: base
Verified by: EXT-AC-066, EXT-AC-069

**EXT-REQ-153**
The current revision MUST expose no route or operator command for extension install, uninstall, enable, disable, reload, executable upload, package download, package update, publisher registration, or package permission grant.

Profiles: base
Verified by: EXT-AC-038, EXT-AC-070

# 25. Observability and audit

**EXT-REQ-154**
The canonical resolved claim set MUST be the only input to any telemetry resource attribute that represents claimed profiles. A separate hand-maintained claim list is invalid.

Profiles: base
Verified by: EXT-AC-071, EXT-AC-072

**EXT-REQ-155**
Telemetry MAY identify a profile by low-cardinality `profile_id`, contract major, operation family, and safe terminal classification. Omission behavior: when profile-specific attributes are not emitted, the canonical claimed-profile resource identity remains the only profile telemetry requirement. Extension telemetry MUST NOT include incident-authored values, extension resource values, raw route inputs, filenames, source cells, provider assertions, secrets, object keys, or stable incident identifiers.

Profiles: base
Verified by: EXT-AC-069, EXT-AC-071

**EXT-REQ-156**
An extension MUST NOT configure or ship a separate telemetry exporter, browser-to-third-party telemetry path, or privacy policy. It MUST use the adopted OpenTelemetry subsystem and Core 04 deployment configuration.

Profiles: base
Verified by: EXT-AC-067, EXT-AC-071

**EXT-REQ-157**
Every extension mutation or high-value read that the named owner audit matrix marks as auditable MUST use the stable audit code and safe field set from that matrix. When the operation participates in an atomic commit, the audit occurrence or transactional outbox record MUST join that same commit.

Profiles: base
Verified by: EXT-AC-056, EXT-AC-058, EXT-AC-069

**EXT-REQ-158**
Exact committed idempotency replay MUST return the original success and original audit correlation without creating a duplicate extension domain audit occurrence.

Profiles: base
Verified by: EXT-AC-053, EXT-AC-057, EXT-AC-058

# 26. Errors and startup diagnostics

**EXT-REQ-233**
`extension_safe_logical_ref_v1` MUST have exactly this form:

```text
<namespace>:<kind>:<opaque-id>
```

`namespace` and `kind` MUST each match `[a-z][a-z0-9_.-]{0,63}`. `opaque-id` MUST match `[A-Za-z0-9][A-Za-z0-9._~-]{0,381}`. The complete value MUST contain `5..512` UTF-8 bytes and exactly two colons. A slash, backslash, whitespace, control character, credential, endpoint, physical storage identity, absolute path, or incident-authored text is forbidden. A safe logical reference is non-authorizing and MUST resolve only through the owning scoped accessor; parsing its opaque ID into a physical identity is forbidden.

The shared identifier closures are:

- `audit_correlation_id` and `final_commit_id` MUST match `[A-Za-z0-9][A-Za-z0-9_.:-]{0,159}` and contain `1..160` ASCII bytes;
- `final_commit_id` MUST be unique within one deployment;
- committed replay MUST return the original, identical `audit_correlation_id` and `final_commit_id`;
- `operation_id`, `job_id`, and `cancellation_request_id` MUST import the exact scalar and bound from their adopted Core owner and MUST NOT define a local extension substitute; and
- `config_path` MUST use `extension_diagnostic_path_v1` against the normalized configuration view, including the exact normalized key path.

For malformed packaged bytes, `extension_registry_invalid.details.safe_ref` MUST derive only from the package slot's declared artifact kind and declared artifact identity, never from the malformed content. The value MUST be `cartulary:<artifact_kind>:<declared-artifact-id>` when that value satisfies this grammar. Otherwise it MUST be `cartulary:<artifact_kind>:sha256-<digest>`, where `<digest>` is the lowercase SHA-256 of the UTF-8 declared slot identity. It MUST NOT hash, quote, truncate, or encode malformed artifact bytes.

Profiles: base
Verified by: EXT-AC-138

**EXT-REQ-159**
Core 04 MUST add the extension configuration and claim startup-admission reason codes in Table 26-A under top-level `error.code='invalid_deployment_config'`. `recovery_serving_lease_active` and `recovery_target_incomplete` are instead Core 04 process-lifecycle admission reasons: they MUST start no listener or worker and exit `2`, and MUST NOT be represented as invalid deployment configuration. The three rows explicitly owned by transaction, backup/restore, and readiness use their stated non-startup envelopes. The fatal runtime reason `extension_integrity_failure` uses the Core runtime `service_unavailable` and fatal-readiness envelopes defined in §22. Profile-local startup codes MAY replace a generic code only under EXT-REQ-186.

Profiles: base
Verified by: EXT-AC-005, EXT-AC-009, EXT-AC-010, EXT-AC-012, EXT-AC-013, EXT-AC-016, EXT-AC-018, EXT-AC-028, EXT-AC-084

**Table 26-A. Generic extension reason-code registry**

| `reason_code` | Required use |
| --- | --- |
| `extension_registry_invalid` | Missing, malformed, stale, extra, unmatched, noncanonical, or owner-inconsistent contract artifact. |
| `extension_registry_limit_exceeded` | Static registry, fragment, fact, descriptor, binding, or artifact byte/count ceiling exceeded. |
| `extension_registry_conflict` | Collision defined by Table 13-A. |
| `extension_profile_not_claimable` | Configuration requests a recognized unclaimable profile. |
| `extension_implementation_unavailable` | Requested profile has no valid packaged binding or binding parity fails. |
| `extension_admission_validation_failed` | A preflight or post-migration validation algorithm returned an invalid result, failed, or timed out. |
| `extension_dependency_probe_failed` | A declared read-only dependency probe returned an invalid result, failed, or timed out. |
| `extension_dependency_not_claimed` | Required dependency is not explicitly claimed. |
| `extension_dependency_incompatible` | Required dependency has a different current contract major or incompatible binding. |
| `extension_config_without_claim` | Profile-local configuration is present while inactive and is not permitted by Table 21-B. |
| `extension_state_metadata_missing` | Authoritative state exists but state metadata does not. |
| `extension_state_incomplete` | State metadata exists without declared authoritative state while `empty_state_policy='forbidden'`. |
| `extension_state_version_unsupported` | Stored state is newer, too old, wrong-lineage, or has no complete forward path. |
| `extension_migration_path_too_long` | Migration-definition count exceeds the static maximum. |
| `extension_migration_definition_changed` | A committed migration identity has a different canonical definition digest. |
| `extension_state_initialization_failed` | The invoked fresh-state initializer failed or returned an invalid readiness result. |
| `extension_state_initialization_timeout` | Fresh state initialization exceeded its selected local initialization budget. |
| `extension_migration_lock_timeout` | Profile migration lock was not acquired within the configured timeout. |
| `extension_migration_timeout` | One migration step or complete profile migration exceeded its configured timeout. |
| `extension_migration_failed` | A required forward migration or post-step validation failed. |
| `extension_reconciliation_limit_exceeded` | Inactive-profile nonterminal job count exceeds the configured maximum. |
| `extension_reconciliation_timeout` | Inactive-profile reconciliation exceeded its configured timeout. |
| `extension_unclaim_reconciliation_failed` | Nonterminal extension work cannot be reconciled safely while inactive. |
| `extension_application_process_active` | Another application process owns the deployment-global serving lease. |
| `recovery_serving_lease_active` | Recovery owns the exclusive target serving lease, so application listener startup is prohibited. |
| `recovery_target_incomplete` | Current database-owned Recovery completion is absent, invalid or incomplete. |
| `extension_publication_failed` | Stage 6 could not reach the externally visible `serving` state. |
| `extension_transaction_timeout` | Cross-owner transaction deadline expired and absence of commit was proven; HTTP `503`, `error.code='service_unavailable'`, and `retryable=true`. |
| `extension_participant_timeout` | An Incident Portability participant invocation exceeded `timeouts.extensions.portability_participant_seconds`; the operation was canceled and failed without publishing a bundle or target state, and its Job terminal error uses `error.code='service_unavailable'` and `retryable=true`. |
| `backup_binding_codec_unsupported` | Backup metadata names a codec ID and digest that are not explicitly packaged for the binding; fail before restore mutation. |
| `extension_staged_object_cleanup_dependency_failed` | Authorization or storage configuration prevents physical staged-object deletion; Core readiness is `degraded_dependency`. |
| `extension_state_validation_failed` | Fresh, current-version, migrated, or restored profile state failed the final state validator. |
| `extension_validation_result_invalid` | An owner algorithm returned malformed validation-result bytes or a structurally invalid result. |
| `extension_diagnostic_overflow` | A validation phase or valid findings array would produce more than 4096 findings. |

| `extension_integrity_failure` | Fatal runtime integrity condition in EXT-REQ-134. |

**Table 26-A1. Closed diagnostic detail token registries**

| Detail member | Closed values or derivation |
| --- | --- |
| `artifact_kind` | Exactly one current typed Extensions artifact family: dependency snapshot, owner fragment/input, configuration, descriptor/registry/integrity, binding, client support, route reservation, state, backup codec, job, participant, validation, generated schema, or generator source. |
| `phase` | Exactly one current execution phase: dependency/owner input, configuration, descriptor/registry generation, collision admission, claim, process lease, binding/dependency validation, preflight, migration/state validation, probe, transaction, backup/restore, reconciliation, cleanup, or publication. |
| `collision_class` | Exactly one `collision_class` token from Table 13-A; owner-input completeness and unrecognized-profile failures are not collision classes. |
| Migration-timeout `operation_kind` | Exactly `migration_step` or `profile_migration`. |
| `fatal_condition` | Exactly `indeterminate_database_commit`, `in_memory_contract_digest_mismatch`, `migration_ledger_state_mismatch`, `application_process_lease_lost`, `recovery_serving_lease_lost`, `published_component_lost`, `operation_cancellation_grace_exhausted`, or `staged_object_publication_mismatch`. |

`staged_object_publication_mismatch` is the single safe classification for every digest, storage-identity, publication-state, or authoritative-reference contradiction in Table 20-B; it MUST NOT disclose the physical identity or select another fatal token.

**EXT-REQ-160**
Every generic finding MUST conform to `cartulary.extension_startup_finding.v1` and the reason-specific detail contract in Table 26-B. No unlisted detail member is valid.

Profiles: base
Verified by: EXT-AC-069, EXT-AC-084

**Table 26-B. Generic messages and exact detail members**

| Reason code | Exact `message` | Exact `details` members |
| --- | --- | --- |
| `extension_registry_invalid` | `The extension contract artifact set is invalid.` | `artifact_kind`, `safe_ref`, `expected`, `actual`; `expected` and `actual` are nullable. |
| `extension_registry_limit_exceeded` | `An extension registry limit was exceeded.` | `phase`, `limit`, `actual`. |
| `extension_registry_conflict` | `The extension registry contains conflicting declarations.` | `collision_class`, `conflicting_profile_ids[]`, `conflicting_tokens[]`, `duplicate_count`. |
| `extension_profile_not_claimable` | `The requested extension profile is not claimable.` | `profile_id`. |
| `extension_implementation_unavailable` | `The requested extension implementation is unavailable or incompatible.` | `profile_id`, `expected_contract_major`, `actual_contract_major`; `actual_contract_major` is nullable. |
| `extension_admission_validation_failed` | `Extension admission validation failed.` | `profile_id`, `phase`, `algorithm_id`, `timed_out`, `timeout_seconds`. |
| `extension_dependency_probe_failed` | `An extension dependency probe failed.` | `profile_id`, `probe_id`, `algorithm_id`, `timed_out`, `timeout_seconds`. |
| `extension_dependency_not_claimed` | `A required extension dependency was not explicitly claimed.` | `profile_id`, `dependency_profile_id`. |
| `extension_dependency_incompatible` | `A required extension dependency is incompatible.` | `profile_id`, `dependency_profile_id`, `expected_contract_major`, `actual_contract_major`. |
| `extension_config_without_claim` | `Extension configuration is present while the profile is inactive.` | `profile_id`, `config_path`. |
| `extension_state_metadata_missing` | `Authoritative extension state is missing required state metadata.` | `profile_id`, `migration_lineage_id`. |
| `extension_state_incomplete` | `Extension state metadata requires authoritative state under the declared empty-state policy.` | `profile_id`, `migration_lineage_id`. |
| `extension_state_version_unsupported` | `Stored extension state is not supported by the packaged implementation.` | `profile_id`, `migration_lineage_id`, `minimum_migratable_state_version`, `current_state_version`, `stored_state_version`. |
| `extension_migration_path_too_long` | `The extension migration path exceeds the supported limit.` | `profile_id`, `limit`, `actual`. |
| `extension_migration_definition_changed` | `A committed extension migration definition changed.` | `profile_id`, `migration_id`, `expected_digest`, `actual_digest`. |
| `extension_state_initialization_failed` | `Extension state initialization failed.` | `profile_id`, `algorithm_id`; both are non-null admitted identities. |
| `extension_state_initialization_timeout` | `Extension state initialization exceeded its timeout.` | `profile_id`, `timeout_seconds`; the timeout is the effective configured `timeouts.extensions.migration_step_seconds` value. |
| `extension_migration_lock_timeout` | `The extension migration lock could not be acquired before timeout.` | `profile_id`, `timeout_seconds`. |
| `extension_migration_timeout` | `Extension state migration exceeded its timeout.` | `profile_id`, `operation_kind`, `migration_id`, `from_state_version`, `to_state_version`, `timeout_seconds`; `migration_id`, `from_state_version`, and `to_state_version` are nullable for a profile-wide timeout. |
| `extension_migration_failed` | `Extension state migration failed.` | `profile_id`, `migration_id`, `from_state_version`, `to_state_version`. |
| `extension_reconciliation_limit_exceeded` | `Inactive extension job reconciliation exceeds the supported limit.` | `profile_id`, `limit`, `actual`. |
| `extension_reconciliation_timeout` | `Inactive extension job reconciliation exceeded its timeout.` | `profile_id`, `timeout_seconds`. |
| `extension_unclaim_reconciliation_failed` | `Extension-owned nonterminal work could not be reconciled safely.` | `profile_id`, `job_id`; `job_id` is nullable. |
| `extension_application_process_active` | `Another Cartulary application process is active for this deployment.` | `timeout_seconds`. |
| `recovery_serving_lease_active` | `Recovery is active for this deployment; application listener startup is closed.` | None; `details` is exactly `{}`. |
| `recovery_target_incomplete` | `Recovery target completion is not established; application startup is closed.` | None; `details` is exactly `{}`. |
| `extension_publication_failed` | `Extension publication did not reach the serving state.` | `phase`, `timeout_seconds`. |
| `extension_transaction_timeout` | `The extension transaction did not complete before its deadline.` | `operation_id`, `timeout_seconds`. |
| `extension_participant_timeout` | `The extension participant did not complete before its deadline.` | `operation_id`, `timeout_seconds`. |
| `backup_binding_codec_unsupported` | `The backup binding codec is not supported by this build.` | `profile_id`, `binding_id`, `backup_codec_id`, `backup_codec_sha256`. |
| `extension_staged_object_cleanup_dependency_failed` | `Staged-object cleanup cannot access its storage dependency.` | None; `details` is exactly `{}`. |
| `extension_state_validation_failed` | `Extension state failed final validation.` | `profile_id`, `phase`, `algorithm_id`. |
| `extension_validation_result_invalid` | `An extension validation algorithm returned an invalid result.` | `profile_id`, `phase`, `algorithm_id`, `actual`; `profile_id` and `algorithm_id` are nullable; `actual` MUST use a safe formatter token from Table 26-D. |
| `extension_diagnostic_overflow` | `Extension validation produced too many findings.` | `phase`, `limit`, `actual`. |

| `extension_integrity_failure` | `The process detected an extension integrity failure and is shutting down.` | `fatal_condition`. |

All identifiers and digests in details MUST satisfy their owning scalar contracts. `artifact_kind`, `phase`, `collision_class`, migration-timeout `operation_kind`, and `fatal_condition` MUST use Table 26-A1. `safe_ref` MUST satisfy EXT-REQ-233. Nullable `expected` and `actual` under `extension_registry_invalid` MUST each be either `null` or a non-secret UTF-8 string of `0..512` bytes. `conflicting_profile_ids[]` MUST contain every recognized profile ID whose normalized declaration participates in the collision, no other profile ID, and `0..256` unique values sorted by ascending UTF-8 bytes; it MUST be `[]` only when the collision is not attributable to a recognized profile. `conflicting_tokens[]` MUST contain unique strings derived exactly by Table 13-A and sorted by ascending UTF-8 bytes. For `collision_class='dependency_cycle'`, it MUST contain `1..4096` items. For every other collision class, it MUST contain `1..256` items. A cycle finding MUST contain every distinct internal edge of its maximal strongly connected component; the implementation MUST NOT truncate, partition, or omit those edges to satisfy a smaller diagnostic bound. `duplicate_count` MUST equal the actual normalized declaration or edge count as a JSON integer in `2..2147483647` when the Table 13-A predicate requires two or more declarations or duplicate edges. It MUST be `null` exactly for `route_family_overlap`, `base_route_capture`, `dependency_self`, and `dependency_cycle`. `timed_out` is Boolean. `timeout_seconds` MUST equal the effective Table 9-C value. For `extension_admission_validation_failed`, diagnostic `phase` MUST be `profile_preflight` when context phase is `preflight` and `post_migration_validation` when context phase is `post_migration`. For `extension_dependency_probe_failed`, diagnostic `phase` is not a details member and the startup phase is `dependency_probe`. `algorithm_id` and `probe_id` MUST satisfy their owning identifier contracts. `limit` and numeric `actual` values are non-negative JSON integers. `timeout_seconds` for `extension_application_process_active`, `extension_publication_failed`, and `extension_transaction_timeout` MUST equal the effective Table 9-C value for the applicable operation. For diagnostic overflow, `limit` MUST equal `4096` and `actual` MUST equal `4097`, representing the first finding beyond the permitted set. A string-valued `actual` MUST be one exact safe formatter output admitted by Table 26-D.

Both initialization diagnostics use path `$` and the existing
`migration_validation` startup phase. Their identifiers come only from the
admitted profile and initialization definition. Neither permits a
`migration_id`, migration version member, final-validator identity, raw
result, or raw exception in details. The initialization-timeout finding
applies to `kind='empty'` and `kind='algorithm'`; only an actually invoked
algorithm can produce `extension_state_initialization_failed`.

**EXT-REQ-161**
Diagnostics MUST NOT include raw secret values, transformed secret values, incident content, provider assertions, access tokens, table names, column names, SQL, object keys, bucket names, database names, raw endpoint credentials, source cells, file bytes, raw cryptographic failure details, or absolute filesystem paths. A `safe_ref` MUST be a non-secret `extension_safe_logical_ref_v1`. Malformed packaged bytes use the package-slot derivation in EXT-REQ-233.

Profiles: base
Verified by: EXT-AC-069

**EXT-REQ-162**
`extension_diagnostic_path_v1` MUST use Table 26-E.

**Table 26-E. Diagnostic path grammar**

| Path part | Required syntax |
| --- | --- |
| Root | `$` |
| Object member matching ASCII path identifier `[A-Za-z_][A-Za-z0-9_]*` | `.` followed by the exact member name |
| Other object member | `[` + canonical JSON string for the exact member name + `]` |
| Array element | `[` + zero-based decimal index with no leading zero except `0` + `]` |

Paths identify normalized input or contract artifact locations, not source-code, database, or UI locations.

Within one phase, findings MUST sort by:

1. `path` ascending UTF-8 bytes;
2. `reason_code` ascending UTF-8 bytes;
3. canonical `details` bytes under `extension_registry_canonical_json_v1`.

Profiles: base
Verified by: EXT-AC-004, EXT-AC-021, EXT-AC-084

**EXT-REQ-186**
`cartulary.extension_startup_finding.v1` MUST be a closed object containing exactly:

- `path`;
- `reason_code`;
- `message`;
- `details`.

`path` MUST satisfy `extension_diagnostic_path_v1`. A generic reason code MUST use the exact Table 26-B message and exact closed details object. A profile-local reason code MAY replace one generic reason only when the adopted profile owner contains an exact mapping from that generic code to the local code, local exact message, local closed details schema, startup phase, retryability, and public status when the mapped error is public; a non-public mapped error MUST declare that no public status applies. Without that mapping, the generic code is mandatory.

A validation phase MUST stop constructing ordinary findings when it would construct finding 4097. It MUST discard the ordinary phase finding list and emit exactly one `extension_diagnostic_overflow` finding at path `$`, with `phase`, `limit=4096`, and `actual=4097`. It MUST fail readiness. It MUST NOT emit a truncated list as complete or continue scanning merely to calculate a larger actual count.

An owner-produced result with a decoded `findings` array of 4097 or more elements MUST use EXT-REQ-225. The implementation MUST NOT classify that result through a profile-local replacement before the generic structural and overflow precedence has been applied.

Profiles: base
Verified by: EXT-AC-084, EXT-AC-119, EXT-AC-120

**EXT-REQ-224**
Every validation owner MUST author one closed `cartulary.extension_validation_surface_declaration.v3` containing exactly `schema_id`, `schema_surfaces[]`, and `procedural_surfaces[]`. Every reachable invalid condition in a schema surface MUST carry one explicit condition annotation binding its schema location and constraint to a condition ID. Every procedural surface MUST provide a closed, exhaustive decision table whose mutually exclusive rows cover every outcome and bind every invalid row to one condition ID. Empty arrays are present; omission and explicit `null` are invalid. A declaration with a missing, duplicate, stale, extra, overlapping, or unreachable row is invalid.

Coordinated generation MUST produce one canonical `cartulary.extension_validation_condition_registry.v2` object solely from those declarations and the digest-bound owner inputs. It MUST contain exactly:

- `schema_id`, exactly `cartulary.extension_validation_condition_registry.v2`;
- `conditions[]`, containing exactly one row for every invalid condition reachable through dependency and owner-input derivation, descriptor materialization, registry generation, startup admission, migration, participant validation, runtime contract validation.

Each `conditions[]` row MUST contain exactly:

- `condition_id`;
- `phase`;
- `condition_class`;
- `path_algorithm_id`;
- `reason_code`;
- `expected_formatter_id`;
- `actual_formatter_id`;
- `multiplicity`;
- `secret_policy`.

`condition_id` MUST satisfy `^[a-z][a-z0-9_]{0,127}$` and be globally unique. `phase` MUST use Table 26-A1. `condition_class` MUST use Table 26-C. `path_algorithm_id` and both formatter IDs MUST resolve through the typed operational algorithm and formatter contracts admitted under §1.1. No owner-document manifest or document locator participates in that resolution. `multiplicity` MUST equal `single`, `one_per_occurrence`, `one_per_identity`, or `one_per_profile`. `secret_policy` MUST equal `safe_value` or `redacted`. A row with `secret_policy='redacted'` MUST use `actual_formatter_id='diagnostic_redacted_v1'`.

Rows MUST sort by `phase`, then `condition_id`, using ascending UTF-8 bytes. The array MUST contain `1..16384` rows. The canonical object MUST contain `1..16777216` bytes and serialize under `extension_registry_canonical_json_v1`. `extension_validation_condition_registry_sha256_v1` is the lowercase SHA-256 digest of that canonical byte form.

The registry MUST include exact rows for transaction deadline expiry with proven absent commit using `extension_transaction_timeout`, Incident Portability participant deadline expiry using `extension_participant_timeout`, unsupported backup codec selection using `backup_binding_codec_unsupported`, and staged-object cleanup authorization or storage-configuration failure using `extension_staged_object_cleanup_dependency_failed`. Their paths, formatters, multiplicity and secrecy MUST match EXT-REQ-219, EXT-REQ-235, and Table 20-B; omission of any row is invalid.

An implementation MUST NOT infer a diagnostic path, reason code, expected value, actual value, multiplicity, or secret policy from local validation-library behavior. Every schema constraint and procedural decision row MUST resolve to exactly one registry condition, and every registry condition MUST be reachable from exactly one declared surface. A condition absent from the canonical registry is a specification or generator defect and MUST fail conformance rather than produce an implementation-selected diagnostic. A validator that attempts to emit an unregistered condition MUST terminate that validation surface with `extension_validation_result_invalid`; it MUST NOT expose the invented condition or library error.

Every public error token named by an extension profile but owned elsewhere MUST resolve through the imported typed operational error contract to the exact owner-defined contract for HTTP status or process outcome, `error.code`, reason-code vocabulary, retryability, and closed safe details. A locator that proves only the token spelling is insufficient.

Profiles: base
Verified by: EXT-AC-119, EXT-AC-126, EXT-AC-147

**Table 26-C. Closed validation condition classes**

| `condition_class` | Required scope |
| --- | --- |
| `invalid_utf8` | Input bytes are not valid UTF-8. |
| `invalid_json` | Input bytes are not syntactically valid JSON. |
| `duplicate_member` | A closed object contains the same decoded member name more than once. |
| `unknown_member` | A closed object contains an undeclared member. |
| `missing_required_member` | A non-defaulted required member is absent. |
| `wrong_type` | A value has the wrong JSON type category. |
| `explicit_null` | Explicit JSON `null` is supplied where null is forbidden. |
| `invalid_scalar` | A scalar fails its exact grammar or domain. |
| `noncanonical_bytes` | Valid semantic input is not in the required canonical byte form. |
| `digest_mismatch` | An expected and actual digest differ. |
| `locator_not_found` | No anchor of the required identity exists. |
| `locator_kind_mismatch` | An anchor exists under a different kind. |
| `locator_range_invalid` | A declared anchor byte range is invalid or stale. |
| `duplicate_identity` | A normalized semantic identity occurs more than once. |
| `multiplicity_mismatch` | A required exact, minimum, or maximum declaration count is violated. |
| `limit_exceeded` | A byte, count, depth, time, or work limit is exceeded. |
| `collision` | Two or more otherwise valid declarations collide under a closed collision predicate. |
| `algorithm_result_invalid` | An invoked algorithm returns bytes or a value outside its result schema. |
| `timeout` | A declared deadline expires. |
| `dependency_unavailable` | A required scoped storage or authorization dependency cannot be used. |
| `commit_indeterminate` | A durable mutation or commit outcome cannot be proven. |
| `commit_absent` | A durable commit failed and its absence is proven under EXT-REQ-215. |

**Table 26-D. Closed diagnostic formatter outputs**

| Formatter ID | Exact output rule |
| --- | --- |
| `diagnostic_missing_v1` | Exactly `missing`. |
| `diagnostic_json_type_v1` | Exactly `type:<token>`, where token is `null`, `boolean`, `integer`, `string`, `array`, or `object`. |
| `diagnostic_exact_token_v1` | Exactly `exact:<token>`; `<token>` MUST be a non-secret closed-vocabulary value of `1..128` ASCII bytes. |
| `diagnostic_integer_range_v1` | Exactly `integer:<minimum>..<maximum>` using base-10 integers. |
| `diagnostic_count_v1` | Exactly `count:<decimal>` using a non-negative base-10 integer. |
| `diagnostic_sha256_v1` | Exactly `sha256:<64-lowercase-hex>`. |
| `diagnostic_safe_logical_ref_v1` | Exactly one `extension_safe_logical_ref_v1` value; no quoting or transformation. |
| `diagnostic_redacted_v1` | Exactly `redacted`. |

A configuration value classified as `secret_ref`, `regular_file_ref`, `trust_material_ref`, or `diagnostic_policy='name_only'` MUST use `diagnostic_redacted_v1`. Raw value interpolation, library exception text, parser excerpts, SQL errors, storage names, or absolute paths are forbidden.

**EXT-REQ-225**
Owner-produced admission, migration-validation, state-validation, participant-validation, and conformance-check invocations and result bytes MUST use this precedence before owner-local semantic findings are interpreted:

1. invocation failure, panic, cancellation without a schema result, or inaccessible result bytes MUST fail with the invocation surface's registered generic failure;
2. invalid UTF-8, invalid JSON, a non-object result, or an absent or non-array `findings` member MUST fail with `extension_validation_result_invalid`;
3. a `findings` array containing `4097` or more elements MUST discard every ordinary element and produce exactly one `extension_diagnostic_overflow` finding with `limit=4096` and `actual=4097`;
4. after the count is below overflow, any remaining closed-schema defect in the result or an individual finding, including a result whose owning schema permits at most `256` findings but contains `257..4096`, MUST fail with `extension_validation_result_invalid`;
5. otherwise a schema-valid nonempty finding set MUST be normalized and sorted under its owning result contract and returned as that contract's valid semantic invalidity result;
6. otherwise a schema-valid empty finding set MUST return that contract's valid empty success result.

Invocation failure precedes all byte classification because no valid result exists. Structural invalidity precedes overflow unless a valid top-level findings array count is available. Overflow precedes defects inside individual findings. Counts `257..4096` are ordinary violations of an owning `0..256` result schema, never overflow. Counts `4097+` always report bounded `actual=4097`, not the complete larger count. No truncated ordinary list is conformant.

Profiles: base
Verified by: EXT-AC-120, EXT-AC-143

**EXT-REQ-163**
Invalid requested-profile admission MUST cause process exit code `2` and MUST start no HTTP listener, WebSocket listener, common job runner, or profile worker. The runtime MUST NOT serve a partial profile set when any explicitly requested claim fails.

Profiles: base
Verified by: EXT-AC-013, EXT-AC-020, EXT-AC-090

# 27. Behavioral verification and evidence

**EXT-REQ-164**
The Testing Harness NLSpec owns verification routing, runner selection, execution profiles, owner slices, retained evidence, and auditing. Extensions owns only the behavior and typed operational inputs that those tests exercise. Verification artifacts MUST identify what ran; they MUST NOT restate requirements, acceptance criteria, document status, document hashes, or completeness claims.

The Extensions generator MUST produce dependency, owner-input, descriptor, registry, integrity, binding, state, backup, participant, validation-condition, client-support, job, and generated-schema artifacts required by current runtime behavior. It MUST NOT generate requirement coverage, clause traceability, contract closure, conformance manifests, manifest indexes, or registry accounting.

Every current behavior retained by this NLSpec MUST be exercised through a real production-facing test or public target. A row that only proves an ID, mapping, status, count, or checked-in declaration is not evidence. Moved behavior remains routed through its real primary owner. Planned behavior is not executable evidence.

Canonical artifact validation MUST preserve closed shapes, bounds, canonical bytes, digest checks for real machine artifacts, deterministic ordering, containment, symlink rejection, redaction, and failure invariance. Markdown content and arrangement MUST have no effect on generation, routing, runtime admission, or evidence identity.

Profiles: base
Verified by: module.extensions owner slices, generated-artifact drift checks, and Harness routing checks

# 28. Acceptance criteria

The implementation and coordinated specification set are conformant only when every current criterion below passes. When a criterion names an absent optional condition, it passes only by proving the specified omission behavior through observable behavior.

**Table 28-A. Acceptance criteria**

| ID | Binary criterion |
| --- | --- |
| `EXT-AC-001` | The adopted document has one owner for every behavior family and contains no unresolved contradiction or open delegation in normative text. |
| `EXT-AC-002` | Every current behavior family has a human-reviewed disposition and observable evidence; identifiers are unique and never reused. |
| `EXT-AC-003` | Core 00, the canonical registry, and public discovery contain the same recognized profile IDs and current contract majors. |
| `EXT-AC-004` | The same owner inputs produce byte-identical descriptors and canonical registry bytes under `extension_registry_canonical_json_v1`. |
| `EXT-AC-005` | A missing, duplicate, extra, malformed, stale, or unrecognized descriptor fails before listeners or workers start. |
| `EXT-AC-006` | Every claimable profile has a non-null contract major, canonical descriptor, and admitted implementation binding. |
| `EXT-AC-007` | Omitted descriptor and configuration defaults materialize before validation and canonical serialization. |
| `EXT-AC-008` | Unknown descriptor, registry, dependency, state-variant, or contribution members are rejected. |
| `EXT-AC-009` | A recognized unclaimable profile remains discoverable and rejects a true claim request before startup. |
| `EXT-AC-010` | A missing, duplicate, unrecognized, or major-mismatched implementation binding fails before profile migration or contribution registration. |
| `EXT-AC-011` | Every omitted claim key materializes as `false`; explicit `false` produces the same resolved unclaimed state; true is only a request until admission succeeds. |
| `EXT-AC-012` | Explicit null, string, integer, array, or object claim values fail; unclaimed profile-local config is either forbidden or syntax-only under its exact configuration-contract row. |
| `EXT-AC-013` | Any requested-claim failure starts no HTTP listener, WebSocket listener, or background-job runner and yields non-zero exit. |
| `EXT-AC-014` | A requested unclaimable profile fails with `extension_profile_not_claimable`. |
| `EXT-AC-015` | Public compatibility is determined by contract major and capabilities, not route version, document version, or package version. |
| `EXT-AC-016` | `network_flow_activity.claimed=true` with `import.claimed=false` fails with `extension_dependency_not_claimed`. |
| `EXT-AC-017` | Import is never auto-claimed and current unclaimed profiles emit empty capability arrays. |
| `EXT-AC-018` | A dependency contract-major mismatch fails with `extension_dependency_incompatible`, and an implementation-binding mismatch fails with `extension_implementation_unavailable`, before profile migration. |
| `EXT-AC-019` | Self-dependencies, duplicate dependency rows, and cycles fail deterministically before profile-local validation. |
| `EXT-AC-020` | Claim resolution processes dependencies before dependents, breaks independent ties by profile ID, and starts listeners only after complete success. |
| `EXT-AC-021` | Every collision class in Table 13-A fails deterministically before claim-state resolution. |
| `EXT-AC-022` | Equal, parameter-compatible, ancestor, or descendant route roots collide; incompatible literal roots do not. |
| `EXT-AC-023` | An extension route that captures a Base route fails, and unknown future extension identities do not fail compatible Base clients. |
| `EXT-AC-024` | Discovery returns every recognized profile in profile-ID order with accurate claimable, claimed, major, reserved roots, workspace keys, and capabilities. |
| `EXT-AC-025` | Every current discovery item emits the exact generic v1 members and canonical nested-array ordering. |
| `EXT-AC-026` | Public discovery emits no `document_version`, singular `route_root`, implementation version, state version, or secret-bearing metadata. |
| `EXT-AC-027` | Reserved route families remain listed while unclaimed. |
| `EXT-AC-028` | Declared workspace keys remain listed while unclaimed. |
| `EXT-AC-029` | Unclaimed profiles emit `capabilities=[]`; claimed profiles emit only capabilities declared by the owner descriptor and admitted under EXT-REQ-077. |
| `EXT-AC-030` | Discovery contains no provider maps, live resource counts, incident data, configuration values, or storage details. |
| `EXT-AC-031` | Reserved-unclaimed dispatch occurs before family authorization, incident lookup, request validation, resource lookup, idempotency, cursor handling, or job admission. |
| `EXT-AC-032` | Claimed-family authorization denial or zero-resource state never returns `extension_profile_not_claimed`. |
| `EXT-AC-033` | Network Flow local error precedence begins only after Core claimed-family dispatch. |
| `EXT-AC-034` | An extension workspace renders only when claimed, declared, and currently authorized. |
| `EXT-AC-035` | Extension claims do not alter the five Base tabs or promote workspaces into the Base view registry. |
| `EXT-AC-036` | Base workbook startup and Base surface switching do not wait for extension resources or external services. |
| `EXT-AC-037` | Extension resource loading begins only after workspace selection or an explicit extension action. |
| `EXT-AC-038` | No current public or operator surface changes claim state or installs, removes, reloads, or uploads executable extensions. |
| `EXT-AC-039` | Authorization loss clears stale extension state, and unknown future extension values do not fail the Base workbook or WebSocket. |
| `EXT-AC-040` | Profile, workspace, capability, contribution, and resource identity never depends on visible label, route, row position, or component name. |
| `EXT-AC-041` | Unclaim removes routes, workspaces, actions, and workers without deleting, rewriting, downgrading, or reclassifying authoritative state. |
| `EXT-AC-042` | Unclaimed profiles start no workers, perform no profile-local external probe, and run no extension-local semantic migration. |
| `EXT-AC-043` | Reclaiming compatible state restores the same resource IDs and does not duplicate imports, bindings, jobs, or audit occurrences. |
| `EXT-AC-044` | Stored state newer than the packaged implementation fails claim admission before mutation. |
| `EXT-AC-045` | Stored state below the minimum migratable version fails claim admission before mutation. |
| `EXT-AC-046` | A missing consecutive migration fails claim admission. |
| `EXT-AC-047` | A committed migration step is not reapplied after restart. |
| `EXT-AC-048` | An interrupted uncommitted migration can be retried without duplicating committed effects. |
| `EXT-AC-049` | Production downgrade never uses a down migration to reinterpret newer state. |
| `EXT-AC-050` | Retirement is represented by `claimable=false`, preserves state and reserved identity, and exposes no invented read-only mode. |
| `EXT-AC-051` | Every extension-owned durable job has internal owner profile identity. |
| `EXT-AC-052` | A pre-commit nonterminal job becomes canceled or failed during unclaim reconciliation without publishing a resource. |
| `EXT-AC-053` | A post-commit job recovers to exactly one original success without duplicate resource, result, or audit effects. |
| `EXT-AC-054` | A runtime extension failure does not silently change the resolved claim set or substitute another extension. |
| `EXT-AC-055` | Import and other shared owners never write extension-owned authoritative tables directly. |
| `EXT-AC-056` | A failed or canceled pre-commit cross-owner operation leaves no queryable extension resource and no terminal success. |
| `EXT-AC-057` | A crash after final commit recovers one resource and one terminal success. |
| `EXT-AC-058` | Applicable owner, idempotency, job, audit, indicator, history, and invalidation participants commit atomically. |
| `EXT-AC-059` | An extension resource is not assigned Core record, view-schema, saved-view, or Base surface identity without a Core amendment. |
| `EXT-AC-060` | An extension cannot create or mutate Core indicator observations or other Core state except through an admitted typed participant. |
| `EXT-AC-061` | Physical backup preserves claimed and unclaimed authoritative extension state and state-version metadata. |
| `EXT-AC-062` | Restore preserves unclaimed state without interpreting or migrating it. |
| `EXT-AC-063` | A claimed profile becomes available after restore only after compatibility, migration, and post-restore validation. |
| `EXT-AC-064` | Incident-bundle export evaluates recognized blocking profiles in UTF-8 order at the transaction-bound publication guard; a recognized blocking profile with retained authoritative state returns only `incident_bundle_export_rejected`, `extension_state_not_portable`, and the safe profile ID, and leaves no descriptor or object. Network Flow state 7 instead participates completely, including soft-deleted tables and retired graph declarations; incompatible destinations reject without publication. |
| `EXT-AC-065` | A profile with no Snapshot and Reporting participant contributes no snapshot, report, diagram, or release content implicitly. |
| `EXT-AC-066` | Unknown extension payloads and uploaded content remain inert and are not executed or interpreted as extension code. |
| `EXT-AC-067` | A profile with `egress_mode='none'` performs no third-party request from routes, workers, migrations, validation, or browser code. |
| `EXT-AC-068` | An owner-declared egress profile satisfies every Table 24-A contract and fails closed when one dimension is invalid. |
| `EXT-AC-069` | Secrets and prohibited sensitive values do not appear in descriptors, discovery, errors, audit, telemetry, jobs, readiness, browser state, or WebSocket payloads. |
| `EXT-AC-070` | No runtime package installation, marketplace, arbitrary callback bus, arbitrary UI injection, separate extension host, or extension microservice is present. |
| `EXT-AC-071` | OpenTelemetry claimed-profile identity derives from the canonical resolved claim set. |
| `EXT-AC-072` | Drift among adopted specifications, typed owner inputs, descriptors, discovery behavior, telemetry, and verification routing fails the owning canonical gate. |
| `EXT-AC-073` | Every claimable profile has complete typed owner, dependency, contribution, state, portability, reporting, and egress contracts plus observable behavioral evidence. |
| `EXT-AC-074` | Base Profile conformance passes with every optional profile unclaimed and with no dynamic-package behavior. |
| `EXT-AC-075` | Concrete owner requirements, dependencies and compatibility decisions contain no unresolved placeholder at source adoption. Required typed projections and behavioral tests are completed and validated before implementation/module-readiness completion, under EXT-REQ-168. |
| `EXT-AC-076` | Every descriptor fact derives from a digest-bound adopted owner fragment; arbitrary prose, implementation, route, and database extraction cannot create a fact. |
| `EXT-AC-077` | Every machine artifact reference resolves exactly once within its declared root; absolute, traversal, backslash, symlink, stale, zero-match, and multi-match cases fail before use. |
| `EXT-AC-078` | Descriptor-source omissions materialize exactly as specified, explicit `null` never invokes a default, and every canonical descriptor member is present. |
| `EXT-AC-079` | Generation and build verify every declared generator-source path and byte digest, while runtime accepts only the exact packaged canonical artifact identity and digest sets plus the embedded root digest and does not require source bytes. |
| `EXT-AC-080` | Binding profile, major, descriptor digest, contributions, capabilities, admission, initialization, state, migration, codec, rebuild, transaction-limit, schema, worker, job, and participant declarations satisfy exact parity. |
| `EXT-AC-081` | Every claimable descriptor has exact registry-integrity and implementation-binding parity; stale or extra fields fail runtime admission. |
| `EXT-AC-082` | Every static and configured limit accepts both valid boundaries and rejects the first value outside the domain with the exact reason and no partial admission. |
| `EXT-AC-083` | Missing dependency edges are reported before graph ordering; each maximal multi-profile strongly connected component produces one canonical cycle finding; duplicate and pair findings follow the closed multiplicity table. |
| `EXT-AC-084` | Startup finding paths, exact generic messages, closed detail objects, ordering, profile-local replacement rules, and overflow behavior match §26. |
| `EXT-AC-085` | Every requested profile completes side-effect-free preflight before the first migration; a later failure publishes no routes or workers, while earlier committed migration steps remain resumable. |
| `EXT-AC-086` | State presence, metadata consistency, lineage, migration lock, immutable definition digest, ledger, step timeout, profile timeout, and indeterminate-commit handling produce their exact outcomes. |
| `EXT-AC-087` | Unclaimed and recognized-unclaimable profiles satisfy every Table 21-B row; syntax-only values remain inert, local availability checks never run, and generic job reconciliation remains shared-owner behavior. |
| `EXT-AC-088` | Valid commit proof takes precedence over cancellation, the exact stored original success is replayed once, absent proof fails or cancels as specified, and contradictory proof blocks startup. |
| `EXT-AC-089` | Authoritative non-database bytes are durable before database publication, become queryable exactly at final database commit, reject different-byte replay, and orphan within the required interval. |
| `EXT-AC-090` | Every closed fatal condition, including both application-owned lease-loss tokens, follows the Core 04 REQ-04-146 lifecycle, preserves committed state and durable jobs, is idempotent under repeated signals, closes WebSockets with `1001` and no terminal event, and exits `70`; ordinary admission failure exits `2`. |
| `EXT-AC-091` | Current discovery producers emit no extra member; compatible consumers ignore additive unknown members but reject malformed known members and never execute unknown data. |
| `EXT-AC-092` | Discovery retains the existing three Core fields, adds exactly the four generic fields, and no Network Flow profile-local discovery item remains normative or emitted. |
| `EXT-AC-093` | Every compatibility-matrix row causes the required document, contract, state, schema, or algorithm action; unsupported majors and unknown values follow their exact client outcomes. |
| `EXT-AC-094` | Every portability state/claim combination and every explicit Reporting source selection/claim/readiness combination follows its owned include, omit, read or fail rule. |
| `EXT-AC-095` | Every affected current behavior has a recorded RETAIN-ROUTE, IMPLEMENT, or prior SPEC-PRUNE/FUTURE disposition. |
| `EXT-AC-096` | Every transport, session, authorization, closure, unclaim, retirement, unsupported-major, and resource-removal condition produces the exact cache, request, queue, optimistic-state, and draft consequence. |
| `EXT-AC-097` | Every active Extensions verification routes to a real test or public target; mapping-only and status-only rows are rejected. |
| `EXT-AC-098` | The authored input catalog admits every typed owner fragment exactly once; path containment and schema/owner parity hold, and Markdown cannot add an input. |
| `EXT-AC-099` | Every owner fact kind produces exactly one declared canonical identity object, and the same identity bytes drive ordering, duplicate rejection, collision reporting, and identity digests. |
| `EXT-AC-100` | Zero recognized profiles produce exact canonical empty owner-input, registry, integrity, and discovery states without placeholder facts. |
| `EXT-AC-101` | Descriptor-source instances remain ephemeral and are never persisted, hashed, packaged, logged, drift-checked, or consumed at runtime. |
| `EXT-AC-102` | Every profile-local configuration key has a value schema, omission policy, inactive policy, resolution kind, diagnostic policy, and bound; claimed normalization produces the exact configuration view. |
| `EXT-AC-103` | Inactive and retired configuration performs only JSON-shape, scalar/reference-grammar, byte, and depth checks and never performs resolution, existence checks, DNS, connection validation, egress, or profile code. |
| `EXT-AC-104` | Exactly one application process owns the deployment-global application lease; a concurrent process performs no mutation or listener start; active Recovery exclusivity reports `recovery_serving_lease_active` and exits `2`; and confirmed loss of either application-owned lease reports its distinct fatal condition and exits `70`.  Missing, invalid or incomplete database-owned Recovery target admission reports `recovery_target_incomplete`, exits `2`, and performs no profile mutation, listener publication or worker activation. |
| `EXT-AC-105` | Stage 6 exposes no route, workspace, job dequeue, WebSocket subscription, or readiness success before every mandatory component reaches the atomic `serving` transition. |
| `EXT-AC-106` | Every declared timeout uses the exact monotonic start/end points, included queue/lock work, cancellation checkpoint, grace, late-result discard, rollback/lock behavior, and final-commit outcome classification. |
| `EXT-AC-107` | Every Base public path namespace appears exactly once in the canonical Base route-reservation registry, and exact/descendant overlap with every extension route family is deterministic. |
| `EXT-AC-108` | The packaged client support registry advertises only digest-bound current profile majors, workspace keys, capabilities, and public schemas present in the canonical extension registry. |
| `EXT-AC-109` | The no-store workbook-startup member and local epoch/generation tuple gate the exact discovery/support/authorization intersection; stale or defective extension responses cannot render or alter Base behavior. |
| `EXT-AC-110` | Network Flow discovery uses only the generic seven-member discovery item under explicitly adopted contract major 11; an unsupported client omits the workspace and no dual profile decoder is current. |
| `EXT-AC-111` | Cross-owner participants satisfy exact input, result, key, finding, deadline, ordering, cancellation, conflict, timeout, replay, and final-commit outcomes with no automatic retry or partial result. |
| `EXT-AC-112` | At expiry, unpublished staged bytes fail before storage access independently of cleanup; cutoff batches and every physical-deletion outcome follow the closed table, and integrity contradictions are fatal. |
| `EXT-AC-113` | Every migration receives only its closed scoped context and returns only the closed apply and validation result variants; undeclared state and cross-owner access are impossible through the interface. |
| `EXT-AC-114` | Fresh initialization commits only after one final validation; current, fully migrated, and restored paths each invoke final validation exactly once, while migration steps use only pending-state validation and remain resumable after later failure. |
| `EXT-AC-115` | Proof requiredness, proof prohibition, idempotency identity, terminal result, resource-reference contract, proof bounds, and cancellation behavior derive from the job-kind contract alone. |
| `EXT-AC-116` | Every authoritative and derived family has exact presence/binding classification, codec, backup inclusion, restore ordering, validator, and rebuild parity; filesystem is derived-only and inactive restore invokes no profile code. |
| `EXT-AC-117` | Participant operations have canonical order and unique kinds; closed contexts/results, scoped access, limits, logical references, findings, and every shared-owner/profile-code invocation row are exact. |
| `EXT-AC-118` | Inactive-state portability blockage is evaluated only by the declarative shared predicate over declared logical state families; inactive and retired profile code never executes. |
| `EXT-AC-119` | Every reachable invalid condition, including transaction timeout, unsupported backup codec, and cleanup dependency failure, maps to exactly one phase, path algorithm, reason, formatter set, multiplicity, and secret policy. |
| `EXT-AC-120` | Validation-result precedence distinguishes invalid bytes, invalid shape, 4097-item overflow, remaining schema defects, and valid ordinary findings exactly, without a truncated result. |
| `EXT-AC-121` | Human owner review confirms each retained current behavior family has an adopted specification disposition and observable behavioral evidence. |
| `EXT-AC-122` | No checked-in status, claim, count, mapping, or broad target result can establish Extensions conformance. |
| `EXT-AC-123` | Every retained independently observable branch is exercised through production-facing behavior, and evidence identifies the executed route and result. |
| `EXT-AC-124` | Human source review confirms coherent requirements and unique acceptance IDs. Markdown lint checks documentation maintenance only; no source parser, source hash or documentation-lint result participates in product conformance, generation, runtime admission or release evidence. |
| `EXT-AC-125` | Every canonical extension artifact enforces total bytes, nesting, members, strings, arrays, and first-overflow without partial output or digest. |
| `EXT-AC-126` | Every public error token owned outside the profile resolves to the exact owner contract for status, code, reason vocabulary, retryability, and closed safe details. |
| `EXT-AC-127` | Registry integrity and runtime admission cover every owner fragment and required supporting typed artifact with exact identity/digest parity while generator source bytes remain build-only provenance. |
| `EXT-AC-128` | No current-scope typed input, behavior test, generated artifact, or adoption gate contains an unresolved `TODO` placeholder or open delegation phrase. |
| `EXT-AC-129` | Inactive syntax-only configuration never resolves, probes, validates existence of, or activates an external or local resource. |
| `EXT-AC-130` | Transaction input, result, finding, key, and deadline bounds; cancellation checkpoints; and commit-boundary outcomes are exact. |
| `EXT-AC-131` | Staged bytes become inaccessible independently of cleanup, and every storage outcome follows Table 20-B. |
| `EXT-AC-132` | Authoritative/derived families, filesystem restriction, state-presence bytes and digest, and implementation-binding parity are exact. |
| `EXT-AC-133` | Fresh, already-current, fully migrated, and restored paths invoke initialization and final validation exactly as specified. Initializer invocation/result failures identify the invoked initializer; local initialization, inherited profile and local final-validation expiry select the exact owning diagnostic and configured budget, including equal and nested deadlines. Failed initialization rolls back state and metadata without a ledger row or claim publication; fatal/commit-proof precedence and secret-safe closed details remain exact. |
| `EXT-AC-134` | Participant operation ordering and every state/claim invocation-matrix row are exact. |
| `EXT-AC-135` | Current v4 backup codec framing, logical references, bounds, ordering, empty state and digests are exact; old schemas, removed historical fields and noncurrent ID/digest pairs reject before mutation without conversion or deletion. |
| `EXT-AC-136` | Build verifies generator-source bytes while runtime needs only packaged artifacts and the embedded root digest. |
| `EXT-AC-137` | Fatal conditions during startup and serving use the imported Core lifecycle and the correct idempotent exit-code behavior; application-process, recovery-serving, and Recovery target-lease failures retain distinct owner mappings. |
| `EXT-AC-138` | Every new or reused scalar satisfies its exact grammar, bound, secrecy, derivation, owner-import, and replay rule. |
| `EXT-AC-139` | Workbook startup carries no-store availability; stale responses cannot render; `client_instance_id` and every Base/transport identity remain stable through epoch rollover. |
| `EXT-AC-140` | Module readiness requires compatible successful evidence for the complete required Extensions portfolio and every affected collaborator obligation, including explicit-only and real-boundary witnesses where applicable. Current Testing Harness contracts own selection, row accounting, evidence classes and compatibility. An explicit-root evidence audit closes every required partition; a subset, broad-target name, stale root or historical fallback cannot substitute for missing evidence. Unaffected collaborator obligations need not rerun merely because they share an owner. |
| `EXT-AC-141` | Human owner review confirms consistent requirements and acceptance criteria through `EXT-AC-160`; repository Markdown lint is documentation maintenance only and cannot participate in product conformance or release evidence. |
| `EXT-AC-142` | Empty-state policy is required and exact; metadata never establishes state presence; every metadata/state/policy combination and empty initialization obeys `allowed` or `forbidden`, with Network Flow selecting `allowed`. |
| `EXT-AC-143` | Validation results apply invocation, structural, overflow, remaining-schema, valid-findings, and valid-empty precedence exactly for counts `0`, `256`, `257`, `4096`, and `4097`. |
| `EXT-AC-144` | Portability export and import use distinct result schemas; import preparation is side-effect free, uses only scoped staged output and the shared final transaction, and rejects per-participant or aggregate byte `67108865`. |
| `EXT-AC-145` | The authored dependency declaration set requires present non-null arrays and exact imported typed artifact identities and digests; empty, omitted, null, duplicate, extra, stale, and mismatched declarations classify exactly, with no phase-shaped reader. |
| `EXT-AC-146` | Every descriptor scalar and set member resolves to exactly one typed operational fact allocated to its owner; zero or multiple scalar sources, duplicate sets, invalid owner allocations and code/prose inference fail generation. Owner-document manifests are not executable inputs. |
| `EXT-AC-147` | Every schema constraint and procedural decision maps exactly once through a complete validation-surface declaration, and missing, duplicate, stale, extra, incomplete, or emitted-unregistered conditions fail closed. |
| `EXT-AC-148` | Behavioral tests and public verification targets validate each applicable subject and contribution boundary. Human review assesses requirement completeness; a generated closure catalog or static accounting row cannot establish it under §1.1. |
| `EXT-AC-149` | Specification prose, formatting, headings, paths, and file arrangement do not alter Extensions generation, runtime admission, routing, or evidence identity. |
| `EXT-AC-150` | `syntax_only` requires an inert non-null schema and never applies omission/default semantics, creates a view, retains a value, resolves a resource or secret, performs egress, or invokes profile code. |
| `EXT-AC-151` | The application lease follows every declared acquisition, held, uncertainty, recovery, loss, release, crash, session-identity, deadline, and no-reacquisition branch with startup exit `2` and confirmed-loss exit `70`. |
| `EXT-AC-152` | Deadline calculation checks and saturates arithmetic, selects the inherited minimum with deterministic equal ties, expires at `now >= deadline`, supports zero grace, and applies cancellation/timeout/proven-commit precedence exactly. |
| `EXT-AC-153` | Transaction participant counts `0`, `1`, `16384`, and `16385`, every 64 MiB boundary, first-invalid order, result validity, and cancellation checkpoint execute exactly with no partial effects. |
| `EXT-AC-154` | Every staged-object default, expiry/retry predicate, upload abandonment, deletion outcome/order, transaction-free delete, serialized sweep, missed-interval coalescing, startup dependency, and readiness branch executes exactly. |
| `EXT-AC-155` | Restore accepts only stopped empty targets, processes numeric groups and sequential bindings with validation before advance, never serves failure, invokes no inactive code, uses only digest-bound codecs, and rebuilds only after claim. |
| `EXT-AC-156` | The standard client registry covers every claimable workspace profile including the current Network Flow major adopted by NF-REQ-006a and workspace `network_analysis` and Snapshot and Reporting major `3` and workspace `report_builder`, and linearized reservation, stale/current generation, concurrency, rollover, authorization loss, and Base identity preservation are exact. |
| `EXT-AC-157` | Every capability surface emits `[]`; nonempty facts, arrays, and activation attempts are rejected with `extension_capability_not_supported` and execute no behavior. |
| `EXT-AC-158` | A preparation/activation operation failing before `serving` prevents publication and exits `2` under EXT-REQ-214 unless an admitted fatal condition occurs. Unexpected termination after a mandatory component becomes prepared invokes fatal shutdown and exits `70` before bind, before serving or while serving. Confirmed lease loss and other admitted fatal-integrity conditions also exit `70` during startup. State and committed jobs are preserved, ordinary operation failure does not imply component loss, and fatal components never restart in-process. |
| `EXT-AC-159` | Generated worker runtime contracts assign every runnable job kind exactly once, enforce maximum `1` for Network Flow graph materialization, Report Composition's deck export (`snapshot_reporting.composition_export_worker_v1`) and outbound message delivery (`outbound_messaging.deliver_worker_v1`) and `8` for the other existing workers, reject malformed or duplicate assignments before readiness, and let non-saturated worker kinds progress while another kind is saturated. |
| `EXT-AC-160` | State-registry and runtime evidence distinguish executable migrations from inert ledger definitions; fresh state 7 initializes normally, and state 1/2/3/4/5/6 rejects unchanged at claim. Structural restore preserves exact current-codec state without profile semantic execution; invalid retained diagnostics or v1 graph declarations fail subsequent claim before publication. No failed structural restore serves. Historical ledger facts expose no executable migration into state 7. |

# 29. Coordinated adoption gates and required companion amendments

**EXT-REQ-168**
An owner amendment MUST remain draft until its concrete behavioral changes and affected owner dependencies receive explicit human adoption. Table 29-A contains both source-adoption requirements and subsequent implementation/readiness requirements; passing tests cannot confer adoption, and implementation evidence is not a prerequisite for adopting a concrete source amendment. No document may claim a new contract is adopted before its normative dependencies are adopted. Source adoption, implementation completion, module readiness, release qualification and deployment MUST be reported separately.

Profiles: base
Verified by: EXT-AC-001, EXT-AC-072, EXT-AC-075, EXT-AC-128

**Table 29-A. Source and implementation completion gates**

| Gate ID | Required closure |
| --- | --- |
| `EXT-GATE-001` | Core 00 adopts this NLSpec for shared extension mechanics, separates human owner adoption from typed operational dependencies under §1.1, sets every current profile major, sets `network_flow_activity@11`, and records `network_flow_activity -> import@1`. |
| `EXT-GATE-002` | Core 01 adopts the strict seven-member discovery producer, tolerant decoder, Base route reservations, exact workbook-startup availability member and no-store behavior, reserved inactive routes, route overlap, and public dispatch precedence. |
| `EXT-GATE-003` | Core 01 adopts the bounded transaction protocol and errors, staged-object access/cleanup and errors, backup codec selection/error, job proof/reconciliation, typed portability/reporting/backup participation, final-commit boundary, and recovery. |
| `EXT-GATE-004` | Core 02 adopts or confirms the generic extension-resource boundary, authoritative/derived logical state-family ownership boundary, state-presence exclusion rules, and cross-owner authoritative-write prohibition. |
| `EXT-GATE-005` | Core 03 adopts availability epoch/generation, stable `client_instance_id` and WebSocket identity, exact discovery/support/authorization intersection, lazy loading, unsupported-major behavior, Base fallback, authorization-loss disposal, and Base cache/request/queue/draft preservation. |
| `EXT-GATE-006` | Core 04 adopts forbidden/syntax-only inactive processing, every timeout, process lease, single-active-process rule, Stage 6 publication, readiness including cleanup dependency degradation, the REQ-04-146 and REQ-04-146a lifecycles, and exit codes `2` and `70`. |
| `EXT-GATE-007` | Network Flow Activity publishes its typed owner fragments through generic discovery, adopts current major 11/state 7/minimum 7/configuration major 2, and declares Import dependency, empty initialization, no executable prior-state migration, inert historical ledger facts, state-7 final claim validation including diagnostics, shared structural restore validation, state presence/bindings/logical codecs, saved-graph job/worker/resource, generated graph-worker capacity `1`, Reporting participant, current-only Graph rebuild v5 after claim, and member-stream incident portability participation. |
| `EXT-GATE-008` | Reporting and Report Composition import descriptors, claims, compatibility, typed source contracts and lifecycle rules without transferring model admission, reporting or composition ownership. |
| `EXT-GATE-009` | The Testing Harness remains adopted/current; every Extensions verification routes to a real test or public target; runner and execution profiles validate; and no compatibility reader or historical run can close adoption. |
| `EXT-GATE-010` | OpenTelemetry derives `cartulary.profile.claims` only from the canonical resolved claim set and its published digest and records no profile-local secret or incident content. |
| `EXT-GATE-011` | `docs/domain.md` and implementation-support guides remove stale discovery, unclaimable, multi-process, migration, client-support, and owner-boundary language and add the adopted extension vocabulary without becoming behavior owners. |
| `EXT-GATE-012` | Every required typed extension artifact, generated schema, behavioral verification route, and execution-profile reference exists; every current acceptance criterion passes; and no required placeholder or open delegation remains. |
| `EXT-GATE-013` | The authored input catalog contains every contributing typed owner fragment exactly once, with schema and owner parity and no unlisted JSON input. |
| `EXT-GATE-014` | Dependency snapshot, owner input, descriptors, registry/integrity, bindings, state-presence/init/codec artifacts, schemas, and embedded root digest generate and validate without drift. |
| `EXT-GATE-015` | Core 04 and the Extensions generator adopt every static/configurable limit, timeout, validation-condition row, new runtime reason, diagnostic formatter, exact message/details object, readiness state, lifecycle import, and exit code. |
| `EXT-GATE-016` | Every state-owning profile adopts state presence, initialization definition, physical binding, backup codecs, migration definitions/interfaces, exact-once final validation, rebuild algorithms, metadata, ledger, locks, and job-kind contracts. |
| `EXT-GATE-017` | Core 01 and Network Flow complete the additive generic discovery transition under the adopted major-version action, and no competing profile-local discovery item or inactive precedence remains normative or emitted. |
| `EXT-GATE-018` | Shared owners adopt their actual typed boundaries: Portability contexts/results/findings, explicit Reporting source selection, logical-reference scalars, invocation matrices, declarative inactive predicates and shared structural Recovery codecs. |
| `EXT-GATE-019` | Every claimable profile has complete typed inputs and observable behavioral tests for retained current behavior. |
| `EXT-GATE-020` | Every active Extensions verification routes to a real test or public target, and no mapping-only or static-pass row is counted as evidence. |
| `EXT-GATE-021` | The packaged browser assets include one digest-bound client support registry whose profile majors, workspaces, capabilities, and public schemas pass registry parity. |
| `EXT-GATE-022` | The canonical Base route-reservation registry covers every Base public path namespace exactly once and passes parity against packaged Base handlers without capturing an extension-owned namespace. |
| `EXT-GATE-023` | Exact current catalog selectors prove second-process denial and crash release; Recovery-exclusive startup denial; application-process and recovery-serving lease loss before bind, after bind before serving, and while serving; and preservation of the distinct Recovery target-lease failure mapping. |
| `EXT-GATE-024` | Exact current catalog selectors prove empty/algorithm initialization, scoped access, pending-state validation, rollback, exact-once final validation, resumability, and fresh/current/migrated/restored outcomes. |
| `EXT-GATE-025` | Exact current catalog selectors inject failure or cancellation at every ordered transaction position and prove input/result/key limits, deadline, lock order, no retry, exact conflict/timeout/commit outcomes, and no partial effects. |
| `EXT-GATE-026` | Exact current catalog selectors prove multi-batch staged-object cutoff sweeping, access denial at expiry independently of cleanup, every deletion outcome, deterministic retry, no exposure, readiness degradation, and fatal contradictions. |
| `EXT-GATE-027` | EXT-AC-140's complete required portfolio has compatible successful row accounting, owner summaries and required evidence-class witnesses under the current Testing Harness contract. An explicit-root audit closes every required partition; subset, broad-target, stale-root, newest-run and historical fallback cannot establish completeness. |
| `EXT-GATE-028` | Markdown lint passes, aggregate-limit behavioral tests prove no partial output or digest, and no documentation-lint result is promoted into product evidence. |

**EXT-REQ-169**
Core 00 MUST preserve ownership of recognition and claimability after adoption. This NLSpec's current-profile parity tables and generated registry MUST be regenerated when Core 00 changes; they MUST NOT prevent a valid later profile addition or retirement performed through a new coordinated contract revision.

Profiles: base
Verified by: EXT-AC-003, EXT-AC-072

**EXT-REQ-170**
Core 00, Core 01, Core 03, Core 04, and the Network Flow Activity NLSpec MUST be amended together so that discovery has one generic seven-member shape, inactive dispatch has one precedence, client support uses one major, and the current Network Flow contract-major action is explicit.

The current coordinated action is Network Flow `contract_major=11`, document
version `11.7.0`, state version `7`, minimum migratable state `7`, configuration
contract major `2`, and the exact owner-declared semantic-query-v3-only,
ledger-verification, saved-graph, worker-runtime, cleanup, current Recovery, and
Reporting contributions. A partial major, state, job,
participant, rebuild, client-support, or generated-artifact update is invalid.

A repository MUST NOT publish or claim implementation readiness for this cutover while an older competing discovery item, inactive-route precedence, client major, owner fragment, compatibility reader, or generated artifact remains current. Explicit source adoption precedes these dependent implementation/projection corrections under EXT-REQ-168.

Profiles: base, network_flow_activity
Verified by: EXT-AC-025, EXT-AC-026, EXT-AC-027, EXT-AC-031, EXT-AC-033, EXT-AC-072, EXT-AC-092, EXT-AC-110

**EXT-REQ-171**
Appendices and guides MAY preserve rationale, examples, diagrams, operator procedures, physical path suggestions, implementation mechanisms, and future package research only. Omission behavior: no supporting appendix or guide is required for runtime conformance. They MUST NOT be the sole owner of a claim key, descriptor member, default, bound, timeout, algorithm, error, exit code, state, contribution, compatibility rule, cleanup consequence, or acceptance criterion.

Profiles: base
Verified by: EXT-AC-001, EXT-AC-072

The coordinated adoption and implementation order is mandatory:

1. prepare this owner amendment as draft and concrete amendments to affected Core and profile owners; record no-change parity for other collaborating owners;
2. review source precedence, exact schemas/algorithms/bounds, errors, compatibility and companion dependencies; pass documentation lint separately from product evidence;
3. obtain explicit human adoption of that concrete coordinated candidate and record the decision in Core 00; no test or generated artifact supplies this authority;
4. project adopted behavior into authored typed inputs, runtime, tests and routing; generate through the public Make interface; amend Testing Harness only for an actual new public harness contract;
5. finalize the coherent current-only implementation, freeze source, execute the complete required portfolio and audit explicitly selected compatible roots under EXT-AC-140;
6. record implementation/module-readiness completion only after their gates pass, independently of release qualification and deployment.

An intermediate artifact MUST NOT claim the generic Extensions Subsystem is current while importing an older competing discovery, state, diagnostic, or lifecycle contract.

# 30. Future-only independently distributed extension packages

**EXT-REQ-172**
A future NLSpec that permits independently distributed extension packages MUST define at least:

- publisher identity and authorization;
- package manifest and canonical bytes;
- package signatures and threshold trust;
- trusted root rotation and revocation;
- rollback, freeze, mix-and-match, and wrong-package protection;
- dependency pinning and resolution;
- provenance, SBOM, and vulnerability response;
- package permission declarations;
- process, filesystem, database, browser, and network isolation;
- secret access and incident-data access permissions;
- installation, update, rollback, disable, uninstall, and retained-state behavior;
- package-supplied migration restrictions;
- compatibility, recovery, audit, and conformance fixtures.

Profiles: future-only
Verified by: EXT-AC-070, EXT-AC-074

**EXT-REQ-173**
Until that future NLSpec is adopted, no current input surface accepts an independently distributed executable extension package. Bytes presented to an existing upload or import surface MUST be processed only under that surface's inert-data contract and MUST be rejected when they violate that contract. The runtime MUST NOT recognize, install, execute, or reserve a compatible format for an executable extension package.

Profiles: base
Verified by: EXT-AC-066, EXT-AC-070

# Appendix A. Non-normative research rationale

This appendix is non-normative. It explains why the normative contract uses static packaging, typed registries, stable identity, lazy workspace loading, and strict owner boundaries.

R01 and R03 document the maintenance problems created by global controller state, schema-by-convention, rudimentary migration behavior, and unclear integration ownership. Those findings support generated descriptors, explicit state-version admission, and typed owner façades rather than feature discovery through implementation structure.[^1][^2]

R02 supports keeping coordination and review mechanisms adjacent to the workbook while avoiding mandatory challenge, checklist, or approval ritual on ordinary row editing. That evidence supports EXT-REQ-109 rather than a generic extension workflow hook.[^3]

R04 and R05 treat responsiveness as preservation of the perception-action loop and semantic continuity, not merely throughput. They support local packaged assets, lazy extension-resource loading, meaningful progress states, and insulation from transport and storage internals.[^4][^5]

R06 and R07 treat the spreadsheet-like workbook as a coordination surface over structured and auditable state, not as a SIEM, binary evidence repository, or unrestricted integration container. That supports the extension-resource versus Core-record boundary and explicit reporting and portability participation.[^6][^7]

R08 demonstrates the value of declarative plugin registration, dependency checks, explicit enablement, and lifecycle cleanup. It also demonstrates the coupling risk of a generalized hook substrate. The current contract adopts the declarative registration pattern but rejects arbitrary hooks.[^8]

R09 demonstrates the importance of stable owner-provided row identity, controlled state, explicit renderer boundaries, and browser/node/visual verification. Those findings support stable extension workspace and resource identifiers, closed contribution points, and conformance fixtures that do not depend on visible position or labels.[^9]

Across R01 through R09, the recurring architectural lesson is that boundaries must remain visible at failure and recovery time. That rationale supports explicit migration and shutdown commit boundaries, trust-isolated initialization and validation capabilities, stale-result suppression that does not rotate Base identity, and separation of authoritative state from rebuildable projections. It also supports the selected static typed extension points: stable identity and owner-controlled interfaces allow extensibility without a generic executable hook bus.

The reports remain supporting evidence only. Product behavior, public compatibility, security outcomes, and conformance conditions belong in the Core Documents and named NLSpecs; worked examples, operational recipes, library observations, and design advice remain in appendices or implementation-support guides. This ownership split prevents research guidance from becoming an accidental second normative contract.

# Appendix B. Non-normative worked examples

These examples illustrate the normative contracts. They do not add behavior.

## B.1 Selected Network Flow descriptor fields

The following object is an illustrative field fragment, not a conforming complete descriptor. Required fields not relevant to this example are omitted.

```json
{
  "profile_id": "network_flow_activity",
  "claimable": true,
  "contract_major": 11,
  "owner_id": "network_flow_activity",
  "claim_config_key": "network_flow_activity.claimed",
  "route_families": [
    "/api/v1/incidents/{incident_id}/network-flow"
  ],
  "workspace_keys": [
    "network_analysis"
  ],
  "capability_ids": [],
  "runtime_dependencies": [
    {
      "profile_id": "import",
      "required_contract_major": 1
    }
  ],
  "contributions": [
    {
      "kind": "http_route_family",
      "contribution_id": "network_flow_activity.route_family",
      "route_family": "/api/v1/incidents/{incident_id}/network-flow"
    },
    {
      "kind": "incident_workspace",
      "contribution_id": "network_flow_activity.network_analysis_workspace",
      "workspace_key": "network_analysis"
    },
    {
      "kind": "import_target",
      "contribution_id": "network_flow_activity.import_target",
      "target_kind": "network_flow_table",
      "facade_binding_id": "network_flow_activity.import_facade.v1"
    },
    {
      "kind": "extension_resource_kind",
      "contribution_id": "network_flow_activity.network_flow_table_resource",
      "resource_kind": "network_flow_table"
    }
  ],
  "state_ownership": {
    "kind": "extension_versioned",
    "current_state_version": 7,
    "minimum_migratable_state_version": 7,
    "migration_lineage_id": "network_flow_activity.state_v1",
    "state_presence_schema_id": "cartulary.extension_state_presence_manifest.v1",
    "initialization_schema_id": "cartulary.extension_state_initialization_definition.v1",
    "initialization_definition_sha256": "0000000000000000000000000000000000000000000000000000000000000000",
    "final_state_validation_algorithm_id": "network_flow_activity.validate_state_v7"
  },
  "egress_mode": "none",
  "incident_portability_mode": "participant",
  "snapshot_reporting_mode": "participant"
}
```

A conforming complete descriptor would add every required member and the exhaustive owner-derived contribution and public-schema declarations.

## B.2 Unclaimed discovery item

```json
{
  "profile_id": "network_flow_activity",
  "claimable": true,
  "claimed": false,
  "contract_major": 3,
  "route_families": [
    "/api/v1/incidents/{incident_id}/network-flow"
  ],
  "workspace_keys": [
    "network_analysis"
  ],
  "capabilities": []
}
```

## B.3 Dependency failure

```text
network_flow_activity.claimed = true
import.claimed = false
```

The configuration fails before readiness with top-level `invalid_deployment_config` and reason code `extension_dependency_not_claimed`. The runtime does not change `import.claimed`.

## B.4 Non-destructive unclaim

```text
Previous run: network_flow_activity.claimed = true
Current run:  network_flow_activity.claimed = false
```

The current run retains Network Flow authoritative state, starts no Network Flow worker, omits the Network Analysis workspace, and returns Core's reserved-unclaimed route error for the Network Flow family. Reclaim on a later restart validates the retained state before restoring availability.

## B.5 Transaction cancellation positions

If cancellation is already present before protocol step 7, the shared coordinator opens no database transaction. If cancellation arrives while step 10 validates participants, the coordinator requests rollback and reports cancellation only after absence of commit is proven. If cancellation races with the step-14 commit invocation, the ordinary cancellation response is no longer eligible; the result follows the normative final-commit outcome classification.

## B.6 Staged-object sweep cutoff

Suppose a cycle captures cutoff `T` and its eligible set needs three configured-size batches. Objects expiring at or before `T` remain in that cycle until all three batches are processed. An object expiring immediately after `T` waits for the next cycle. Independently, redemption of any unpublished object fails at its own expiry before storage access, so cleanup backlog does not extend logical availability.

## B.7 Fresh state initialization

Network Flow selects the `empty` initialization variant. The shared coordinator creates pending empty authoritative state and metadata in one transaction, invokes no profile initialization code, runs the final validator once against that pending state, and commits once only after a valid result. A profile selecting the algorithm variant follows the same transaction and final-validation boundary but invokes only its digest-bound scoped algorithm.

## B.8 Backup binding framing

For an empty binding, the digest input contains the domain-separation prefix and the framed binding ID, storage kind, and ASCII item count `0`; it has no entry frames. For a populated binding, entries are first ordered by their logical identity bytes, then each identity, raw content digest, and ASCII byte length is framed. These examples merely illustrate EXT-REQ-235; the appendix does not define another codec.

## B.9 Availability epoch rollover

When a generation increment would overflow, the client clears incident-local extension state, generates a new epoch, and continues at generation `1`. The existing `client_instance_id`, WebSocket resume identity, Base drafts, and Core pending queue remain unchanged. A response tagged with the prior epoch is ignored even if its numeric generation happens to match.

## B.10 Owner evidence accounting

A bounded integer still requires exact executable selector inventory for both admitted endpoints and each representable first invalid neighbor. One catalog row may register several exact symbols, titles, or scenarios, but the runner adapter must observe and account for every registered case before that row passes. The resulting row record contributes only to its resolved owner/target partition; full adoption additionally requires the compatible full-owner slice, applicable evidence-class gates, paired row-accounting and owner-summary shards, and a successful evidence audit over the exact roots.

## Sources

[^1]: `docs/research/R01-aurora_incident_response_report.md`, §1 “Executive Summary,” lines 3–17. The report is research evidence, not implementation authority.
[^2]: `docs/research/R03-Kanvas_technical_research_report.md`, §1 “Executive summary,” lines 2–20. The report is research evidence, not implementation authority.
[^3]: `docs/research/R02-cartulary_crm_tem_dfir_research_report.md`, §§1–2, lines 4–22. The report explicitly treats product implications as selective translations rather than direct authority.
[^4]: `docs/research/R04-responsive_browser_spreadsheet_ui_research_memo.md`, §§1–2, lines 7–21. The research is used only for responsiveness rationale.
[^5]: `docs/research/R05-responsive-interface-design-report.cr.md`, “Thesis” and “Executive summary,” lines 3–19. The research is used only for interaction rationale.
[^6]: `docs/research/R06-spreadsheet_of_doom_dfir_research_report.md`, §1 “Executive Summary,” lines 8–26. The report is practitioner-architecture evidence only.
[^7]: `docs/research/R07-spreadsheet-of-doom-sod-report.cr.md`, §§1–2, lines 7–21. The report is practitioner-architecture evidence only.
[^8]: `docs/research/R08-handsontable-react-research-report.md`, “Plugin / Extension Flow,” lines 602–628. The cited pattern is informative and does not authorize a runtime plugin system.
[^9]: `docs/research/R09-react-data-grid-research-report.md`, “Row model,” “Controlled versus internal props,” and row-key discussion, lines 95–119 and 259–265. The repository report is implementation evidence only.

## Saved-graph initiating receipt boundary

Core 01 owns the narrow Common Job reference and permits adopted initiating
owners to return their committed resource alongside that reference. This does
not expose job/worker kinds or execution metadata. Network Flow owns its exact
saved-graph receipt and preserves it immutably. Finalization reconciles that
receipt through a transaction-bound owner port that validates request hash,
target and job identity without replacing bytes. Other Core job owners retain
their declared terminal-receipt behavior. Proof validation and job execution
remain Extensions/Common Jobs responsibilities; neither current declaration
reads nor retained handler payloads reconstruct historical acknowledgement.

Network Flow major-10 admission uses its declared read-only preflight algorithm
through existing admission and owner ports. Incompatible retained declarations,
receipts, jobs or proofs block readiness without modification. Job retention
expiry does not waive route-idempotency obligations.


## 31. Incident portability member-stream successor

The 2026-11-05 coordinated incident-portability amendment replaces section 23's
inline-only portability specialization, context and export-result representation
with version-2 member-stream contracts. Reporting specializations are unchanged.
The generic `blocked_when_present` policy remains valid for other profiles;
Network Flow state 7 declares `participant` for all five families.

The shared context carries only bounded metadata and scoped capabilities:
restricted snapshot reads, declared member emission on export, admitted member
reads on import, typed actor collection and operation-scoped streamed staging.
Capabilities are process-local, non-serializable and cannot authorize arbitrary
SQL, storage paths, profile activation or publication. The shared owner omits
profiles when the state-and-claim matrix requires no invocation. An invoked
export participant returns a sealed nonempty member catalog.
Import yields an inert prepared descriptor and staged logical references for
the existing cross-owner transaction protocol. Metadata/prepared inputs retain
64 MiB per-participant and aggregate ceilings; bulk members use Core archive
limits and owner record bounds. No bulk base64 payload or inline adapter remains.
Prepared scratch members are confined to `prepared/{profile_id}/` in an
operation-owned scope. All profiles' scratch and staged outputs share one
preparation byte and member-count budget, bounded by the admitted archive
ceilings. Scratch is sealed before transaction participation and abandoned after
either committed publication or rollback. Lack of streaming capability is
reported as an absent capability, never a usable handle with missing storage.
Every staged output allocation supplies a typed logical resource kind and identity.
The shared owner captures its actual sealed size and hash; the participant cannot
substitute these at publication. The operation finalizer publishes the complete
transfer set through the caller's final transaction before success is recorded.
Merely transferring a scope does not publish its objects. Preparation scratch is
never published as a durable resource. Core Evidence uses the same staging lifecycle
with an application-injected owner identity resolver and an immutable reservation;
no participant receives arbitrary physical-path allocation.
Recovery inventory `extensions.snapshot_staged_object_inventory.v2` includes ready
objects and published unnamed shared objects. A published resource with a named
owner reservation is inventoried exclusively by its durable source owner. Its
staging registry and publication reference remain in the deployment database
inventory. Unpublished named resources remain covered by shared staging.

Shared owners validate declared families, dependencies, algorithms, contract
identities, member hashes and counts, and current claim compatibility. They
collect actor references before closing the roster and read every participant
from the same export snapshot. A missing or incompatible participant rejects
before incident publication. Successful import publishes all owner state,
selected derived Graph results and object ownership in one final transaction.
