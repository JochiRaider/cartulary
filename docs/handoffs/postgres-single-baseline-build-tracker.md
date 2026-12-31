# Cartulary PostgreSQL single-baseline build tracker

**Plan recorded 2026-12-31 on main at `79cee451b35feb1ede4818ef1f827c808790808b`.** Planning is complete. Specification adoption, implementation, installation, reset and release validation are open.

[Work board](#2-work-board-and-execution-order) · [SQL sections](#section-review-checklist) · [Migration inventory](#increment-review) · [Failure cases](#admission-and-interruption-matrix) · [Verification](#13-verification-routing-and-evidence) · [Handoff](#release-decision) · [Session log](#15-session-history-and-evidence-register)

## 1. Outcome and scope

Replace the 65 executable SQL migrations in `db/migrations` with one reviewed
`00001_initial_schema.sql`. It must create the application state reached by
`cartulary.prod_ddl_rebaseline.v5` at version 65 on a pristine, admitted
PostgreSQL 18.6 target. The proposed position is
`cartulary.prod_ddl_rebaseline.v6` at version 1. Preserve the current Go
provider, embedded SQL, sqlc pipeline and apply-to-head interface.

The maintainer accepts a **pre-production reset**. Plan for a fresh target and
a coordinated service cutover. No data bridge, ledger restamping, dual catalog,
automatic database deletion or cross-lineage backup restore is in scope. This
tracker authorizes no live reset. Code and data cleanup belong to the separate
execution and operator steps below.

**First action for the next session** — Start WS-01 in an isolated checkout.
Verify the input hashes in section 3 before replacing any SQL. Preserve the
reference capture outside both runnable catalogs. If the branch already
includes version 66 or a changed input, reconcile it in the decision log.
Never lose another contributor's migration by replacing the directory.

### Decisions and limits

| Decision | Consequence |
| --- | --- |
| One fresh-install migration | One Goose version for the initial application DDL. Named SQL sections support navigation and review. Their number and placement have no product meaning. |
| Preserve the v5.65 endpoint | Match installed behavior, privileges, data classification and supported inputs. Superseded transitions disappear. A separately justified behavior change gets its own review. |
| Keep one source of executable SQL | Author the final definitions directly. No permanent fragment compiler, second schema snapshot, compatibility views or parallel migration engine. |
| Change lineage explicitly | Old databases must fail admission. A v5 database at version 1 must never pass as v6.1. Recovery continues to require an exact position. |
| Keep the baseline immutable after acceptance | Later changes append in order. Preserve the current pre-production manifest boundary of zero unless a separate production-history decision changes it. Zero does not grant rewrite permission. |
| Refuse baseline Down | Proposed policy for adoption in WS-02. Keep the Goose marker and fail without mutating schema or ledger. Dispose of harness-owned databases through the harness. Test reversible mechanics on synthetic inputs. |
| Keep the engine constant | Use exact PostgreSQL 18.6 on both sides. Qualify later minor releases and reassess the LZ4 build requirement separately. |
| Keep production authority narrow | Production applies the embedded source to head. Targeted versions, synthetic catalogs, failure injection and scratch rollback remain test capabilities only. |

The fixed count of 29, one migration per owner and a reversible walk through
an empty baseline are existing design choices. This plan replaces them with
checks for one complete installation, durable ownership, exact refusal behavior
and recovery. The baseline has one version at cutover. Do not introduce a
permanent one-file ceiling that prevents version 2.

## 2. Work board and execution order

Use `Open`, `Active`, `Blocked` and `Done`. Check an item only after recording
its evidence in section 15. Preserve earlier records and append corrections.
A design decision closes no implementation or validation item. Each workstream
has a named lead area, prerequisites, a principal risk and an exit test.

| ID | Lead and work | Requires | Principal risk | Exit evidence | State |
| --- | --- | --- | --- | --- | --- |
| WS-01 | Database Migrations and PostgreSQL harness · freeze v5.65 | None | Moving target or reused template | Verified inputs, fresh reference and reproducible capture | Open |
| WS-02 | Core, Testing Harness and domain owners · adopt the boundary | WS-01 | Contradictory active requirements | Reviewed clauses, decision record and requirement-to-test mapping | Open |
| WS-03 | Tooling and schema owners · detach metadata from version | WS-01, WS-02 | Silent profile or ownership reassignment | Old 65-file projection remains equivalent, negative tests fail correctly | Open |
| WS-04 | PostgreSQL harness · build the independent comparator | WS-01, WS-02 | Snapshot hides material differences | Reference self-comparison and deliberately altered controls | Open |
| WS-05 | Database Migrations, app and Recovery · prepare v6 lifecycle | WS-02, WS-03 | Incomplete initialization or stale identities | Staged runtime changes and failure tests ready for the atomic switch | Open |
| WS-06 | SQL and domain owners · author the single baseline | WS-03, WS-04, WS-05 | Missing effects or replayed history | Runnable v6.1, reviewed fold inventory and clean projections | Open |
| WS-07 | Harness and test owners · replace version-specific tests | WS-02, WS-04, WS-05 | Accidental test deletion or false passes | Reviewed suite changes, one-file and future-increment coverage | Open |
| WS-08 | PostgreSQL and security owners · prove equivalence | WS-06, WS-07 | Semantically different but valid SQL | Independent old/new diff, negative probes and privilege matrix | Open |
| WS-09 | Application, Recovery and harness · prove operation | WS-08 | Fault, performance or restore regression | Fault matrix, populated restore, cache isolation and measurements | Open |
| WS-10 | Deployment and operators · rehearse the reset | WS-09 | Wrong target or retained external state | Isolated rehearsal, refusal cases and reset record | Open |
| WS-11 | Maintainer and release owners · close and hand off | WS-10 | Unreviewed leftovers or unverifiable acceptance | Reviewed change set, evidence index and operator instructions | Open |

WS-03 and WS-04 may proceed independently once specifications settle. Prepare
WS-07 tests before switching over. Land the canonical source swap, runtime
identity, affected tests and their matching generated artifacts together.
Do not release a commit in which the provider expects one lineage and the
embedded SQL creates another. Keep the metadata-only proof separately reviewable.

## 3. WS-01 · Establish the reference

### Research evidence

The local revision above contained 65 SQL files plus `db/migrations/source.go`.
Versions 1–29 form the v5 baseline. Versions 30–65 are 36 increments. The
retained integration run `ws21-dm4` recorded a passing result on 2026-12-31.
Its plan matched all 65 SQL file digests and 12 supporting inputs. It used a
dirty worktree. Treat the capture as corroboration, never as sole acceptance
evidence. The v5.64 capture lacks the deck digest constraint introduced in 65.

| Reference | SHA-256 or declared digest |
| --- | --- |
| `tools/migration_history_manifest.json` | `0c7569eb81b7ff3e882735b2bdc72f96353f272af97a067ab8124cf94e6afcc2` |
| `tools/schema_object_ownership_manifest.json` | `440f7fcab6afdfc91462d2110e3ecf6c6d192203d5f8ab2b908986f095772ed2` |
| `00065_report_composition_document_digest.sql` | `9465544dbfe9b0b775246cea1a1f3a51b4fb0d5aa8f351a33d4212c0bcd8f745` |
| Historical `postgres-catalog-state.json` in `ws21-dm4` | `12550f0387f4789e7d9f202011bef9f563817c417e85cd586c360e50d1216ced` |
| Recovery state catalog `catalog_digest_sha256` | `5a243529b5150eb08f4b3caf3f7268fd51224891235a1171c496f721bc3dbfa1` |

The raw capture hash identifies only that artifact. A new installation has a
new lineage timestamp. Reproduce the semantic content and verify the timestamp independently.

### Reference inventory

| Surface | Observed final state |
| --- | --- |
| Authored identities | 2,088 across 30 logical owners. Separately classified are the public schema, two provisioned extensions and Goose ledger. |
| Relations | 166 tables, 3 views and 1 owned sequence. The ledger and its sequence are checked separately. |
| Visible columns | 1,770 table columns plus 31 view columns. Three stored generated expressions and eight columns with external storage. |
| Managed constraints | 166 primary keys, 79 unique, 338 foreign keys, 577 checks and 13 constraint-trigger entries, totaling 1,173. |
| PostgreSQL 18 nullability | 1,223 additional `NOT NULL` rows in `pg_constraint`, yielding 2,396 rows in the captured scope. |
| Indexes | 602 valid and ready. 601 B-tree and one GIN. 265 are unique and 56 partial. These categories overlap. |
| Foreign keys | 92 composite. All 338 had a matching leading key in the retained capture. Confirm by catalog attributes on both builds. |
| Routines and triggers | 59 routines including 14 security definers. 84 non-internal triggers, 10 always enabled and 74 enabled for origin/local. |
| Recovery table classes | 121 authoritative, 16 rebuildable, 10 security state, 10 transient, 7 recovery metadata and 2 schema metadata. |
| Shared access | Distinct migration, runtime and Recovery identities. No broad grants, public routine execution or implicit extension installation. |

These counts are reconciliation aids for this cutover. Compare the exact sets
and definitions. Never use counts alone as a permanent schema contract.

### Tasks

- [ ] **01.1** Record the source revision, worktree state, full ordered source audit, byte hashes, owner allocation, tool pins, provisioning identity, test selection and current Recovery position. Re-read applicable repository instructions and check for concurrent changes. Compare the local branch and the release target before integration.
- [ ] **01.2** Preserve a reference checkout at the pinned revision. Use the normal harness to fresh-install v5 through 65 on a new database. Prove that the reference exercised migration execution rather than cloning an already migrated template. Record exact image digest, server facts, effective role, locale and provisioning digest.
- [ ] **01.3** Save the semantic capture from `TestProductionDDLCatalogManifestParity_Integration`, plus the supplemental evidence in WS-04, the ledger, initialization facts, generated sqlc tree, ownership projection and non-sensitive role evidence. Take the empty-state snapshot before adding behavioral fixtures.
- [ ] **01.4** Capture representative populated behavior, restore outcomes and cold/warm timing on the same host class to be used for v6. Use synthetic inputs. Record workload, parallelism, cache mode, run IDs and command exits.
- [ ] **01.5** Preserve the comparison artifacts in the approved evidence location with their provenance and retention. Keep old executable SQL in source history only. No new build dependency on a historical worktree, personal file, Markdown document or retained run.

**Exit** — A second reviewer can identify the exact input catalog, reproduce
the comparison and distinguish installation facts from seeded test behavior.

## 4. WS-02 · Clean up the specifications

Resolve conflicts through `docs/spec/00_document_set_status_and_precedence.md`.
Adopt the new behavior in its primary owner before updating downstream
contracts. Treat this tracker as planning material. Production, tests,
generators and release checks must never parse it.

| Owner | Required change | Acceptance |
| --- | --- | --- |
| Core 01 §2.1A, REQ-01-657 and REQ-01-661 | Replace the v5-only 29-file rule and v4.62 reference with a v6.1 fresh baseline equivalent to v5.65. Separate physical allocation from ownership. Keep contiguous future versions, immutable embedded input and exact ledger checks. | One-file source accepted, second genuine increment supported, previous line refused. |
| Core 01 REQ-01-648 and Recovery owners | Carry forward exact migration position binding. Separate backup format version, recovery catalog generation and DDL lineage. | Matching v6 restore succeeds. A v5 backup fails regardless of equal logical table coverage. |
| Core 02 §18 and dependent contract language | Align historical-lineage rejection, scope of retained-data obligations, finding and exact operator hint. Preserve logical behavior and incident invariants. | One consistent rejection contract shared with Core 01 and application facades. |
| Core 04 AC-542, AC-599, REQ-04-153 and REQ-04-164 | Replace obsolete baseline size and reversibility claims. Retain provisioning, role boundaries, crypto-first admission, failure ordering and process-level readiness. | Fault and privilege matrices in WS-08 and WS-09. |
| `docs/testing-harness-nlspec.md` §2.1, §9 and TH-HARNESS-AC-095 | Replace the mandated rollback of the real baseline through zero with explicit refusal, scratch disposal and separate synthetic traversal coverage. Include v5 among historical lines. | No executable historical SQL in fixtures. Failure and cleanup tested independently. |
| `docs/report-composition-nlspec.md` and `docs/reporting-subsystem-nlspec.md`, including REQ-RPT-039b | Retire live references to the 00056 deletion path. Preserve accepted document/recipe shapes, reporting separation, current export behavior and digest enforcement. | No transient preview schema or destructive historical DML. Correct and mismatched documents tested. |
| Other adopted subsystem owners | Find numbered cutovers, one-time audits and preservation clauses for imports, Network Flow, entities, parties, links, workbook, bundles and reference packs. Distinguish active invariants from past transitions. | Each affected requirement has a retained behavior test or a documented historical disposition. |
| Documentation and operator guidance | Align current startup, reset, restore, recovery and contributor guidance. Keep historical session records accurate. Update generated documentation via the documentation workflow. | No active instructions to replay v5, stamp a ledger, restore across lineages or downgrade the baseline. |

- [ ] **02.1** Record the accepted lineage, exact current position, explicit Down refusal, permitted comparison exceptions and future change policy in the owner documents. Avoid embedding physical placement rules in the domain model.
- [ ] **02.2** Preserve `cartulary.migration_history_evidence.v2` and `cartulary.migration_remediation_report.v1` wherever their wire meanings still fit. Keep evidence read-only with `rewrite_authorized=false`. Do not bump unrelated versioned artifacts by search-and-replace.
- [ ] **02.3** Specify the migration and startup response to a cryptographically admitted historical database. Use boundary `prod_ddl_rebaseline_v6`, field `schema_migration_lineage`, reason `historical_migration_lineage` and the existing derived hint pattern shown below. Preserve any higher-priority incompatible-state refusal.
- [ ] **02.4** Record an adoption and traceability review, including requirement IDs, affected machine owners, test rows, deliberately retired clauses and unresolved discrepancies.

> Destroy and recreate this database, then apply the Production DDL Rebaseline v6 catalog from version 1.

**Exit** — No active owner requires both the old and new behaviors. The hint
is a diagnostic string. It must never trigger automatic destruction.

## 5. WS-03 · Remove migration-number ownership

**Do this while the original 65 SQL files remain byte-identical.** The generator
currently uses `ownersByVersion` and `profileByVersion`. Grouping all definitions
under version 1 with today's defaults would clear 860 profile labels and
reassign 62 standalone objects. A table-only profile inference would still
misclassify 36 child objects. Those are simulations of metadata changes, not
observed data loss. Preserve the current logical results during this work.

| Current profile | Objects |
| --- | ---: |
| `enterprise_authentication` | 90 |
| `import` | 172 |
| `incident_portability` | 68 |
| `network_flow_activity` | 116 |
| `reference_pack` | 300 |
| `snapshot_reporting` | 114 |
| Explicitly unassigned | 1,228 |

- [ ] **03.1** Inventory all consumers of `tools/database-migrations/owner-allocation.mjs` and `generate-catalog-projections.mjs`. Separate file ordering and source provenance from logical object resolution. Keep one allocation authority. Do not add a second list of filenames.
- [ ] **03.2** Use the existing table owner contributions where authoritative, including the table identities represented by `contracts/recovery/fixtures/recovery-state-catalog.v3.json`. Check the dependency direction before reusing a generated input. Maintain explicit stable mappings for the 59 routines, three views and sequence. Include routine signatures for identity resolution and reject ambiguous names.
- [ ] **03.3** Derive an index, trigger or constraint's owner from its own table. For FKs that is the referencing table. Preserve the distinct Workbook owner of preference tables physically introduced in version 3. Never infer ownership from section headings, a file number, the first sorted dependency or a name prefix.
- [ ] **03.4** Resolve profiles from authoritative bindings and explicit exceptions. Model an explicit null separately from a missing decision. Reconcile the 36 observed table-child differences against their owners, including 20 allocated in 25, four in 31, ten in 54 and one each in 64 and 65. Keep the approved values under stable object keys. Use the numbers here only to locate prior declarations.
- [ ] **03.5** Preserve source coverage and rejection semantics in `catalog-ddl-source.mjs` and `foreign-key-coverage.mjs`. Test comments, quoted bodies, dollar quotes, late FK creation, constraint-backed indexes, partial and expression indexes, and multiple logical owners in one file. Reject duplicate resolution, missing declarations, orphan overrides, unsupported key syntax and dangling dependencies.
- [ ] **03.6** Add a metamorphic test that regroups equivalent synthetic DDL. Compare all logical fields while deliberately varying version and filename. Remove one binding and change one explicit null to prove that the test detects both defects.
- [ ] **03.7** Regenerate against v5.65 before moving any SQL. Require identical ordered history hashes and zero logical manifest drift across all 2,088 entries. Explain any ordering or serialization changes. Preserve the three administrator-managed identities and Goose metadata separately. Review generation cost on a large input and avoid repeatedly scanning the whole SQL prefix if measured costs are excessive.

**Exit** — The unchanged v5 input still passes. A grouped synthetic input
produces the same logical ownership and profile metadata. No generator
needs migration numbers to decide which product owner an object belongs to.

## 6. WS-04 · Build the comparison before the replacement

Use `internal/modules/database_migrations/catalog_capture_test.go` and
`rebaseline_manifest_integration_test.go` as the starting points. Extend the
existing test and evidence path. Never copy a dump into the application and
call it a baseline. Compare two independently provisioned endpoints through
a common semantic projection. A schema-only dump is useful human context.

- [ ] **04.1** Freeze the reference before inspecting candidate output. If the existing capture needs extra fields, run the same test-only capture revision against each source. Prove that the reference SQL, runner, engine and provisioning inputs remain unchanged. Version the capture format and record both source identities.
- [ ] **04.2** Collect the dimensions below using schema-qualified catalog queries. Preserve exact integers, including the bigint sequence maximum. Use stable qualified identities and ordered ACL sets. Preserve column, index-key, operator, argument, trigger and FK order wherever meaningful. Do not globally sort semantic lists.
- [ ] **04.3** Capture facts omitted by the existing test, including database locale provider, role membership paths, schema and database ACLs, extension-object permissions, sequence state and the full Goose ledger. Record dropped attributes, constraint-to-index links and dependency edges. Test actual calls for routines whose string bodies do not expose all dependencies.
- [ ] **04.4** Emit a deterministic comparison grouped by owner, kind and object, with added, missing, changed and approved rows. Include both values, a reason and a reviewer for every approved difference. Exclude secrets, customer data and volatile environment identifiers from shared evidence.
- [ ] **04.5** Compare two independently created v5 endpoints first. Deliberately mutate disposable fixtures or copied comparison inputs one fact at a time. Detect a removed FK, lost predicate, reversed multi-column key, mismatched profile, missing execute revoke, altered trigger mode, unexpected seed, missing digest check and changed visible column order.

| Dimension | Facts that must survive |
| --- | --- |
| Environment and bindings | Server facts, encoding, collation provider and locale, extension schema/version/owner, role attributes and memberships, effective purpose rights and default ACLs. |
| Relations and columns | Kind, persistence, owner, storage options, row security, replica identity, view definitions and options, ordered visible names, type modifiers, collation, default, identity, generation expression, nullability, column grants, storage and compression. |
| Integrity and indexes | Names, expressions, validation and enforcement, deferrability and timing, FK column pairs and actions, access method, ordered keys, opclasses, collations, sort direction, null order, INCLUDE list, predicate, uniqueness, null equality, readiness and validity. |
| Executable objects | Function signature, return type, language, body, volatility, strictness, parallel safety, security mode, owner, search path and grants. Trigger events, timing, conditions, transition tables, constraint behavior and enabled state. |
| Sequence and seed data | Type, bounds, increment, cache, cycle, ownership, default reference, initial call state, expected rows and absence of other application data. |
| Repository projections | Source identities, owner/profile assignments, dependency identities, access and Recovery classes, sqlc input flags, generated code, evidence schemas and exact migration position. |

### Allowed differences

| Category | Treatment |
| --- | --- |
| Environment noise | Resolve OIDs to names. Ignore only incidental allocation identifiers and ACL ordering. Compare all privilege contents. |
| Lineage and ledger | Expect v6.1 instead of v5.65, the new description and application timestamp, the new ordered history, physical allocations and derived source hashes. Validate each side independently. Do not ignore the ledger. |
| Attribute numbers | A direct create removes gaps from dropped columns. The capture shows 31 internal gaps across 11 tables. Inspect trailing dropped attributes too. Compare the same visible order and every column property. |
| Generated constraint names | Investigate `network_flow_rows_unmapped_raw_not_null` on today's `unmapped_values`. Preserve the existing name when possible. A rename needs a single reviewed entry, evidence of no name-dependent consumer and unchanged enforcement. |

Everything else fails comparison until explained and reviewed. In particular,
do not normalize away grantor, owner, scope, search path, constraint errors,
function bodies, types, data classifications or selected schema semantics.

**Exit** — The comparator accepts the reference twice, catches every planted
difference and has a narrowly reviewed exception policy.

## 7. WS-05 · Prepare lineage and runtime changes

- [ ] **05.1** Update the canonical lineage and boundary in `internal/modules/database_migrations/migrations.go`. Preserve the derived hint in `migration_remediation.go`. Exercise `migration_state.go`, `schema_readiness.go`, `position.go`, `recovery_state.go` and `migrationevidence/`. Check the exact embedded source, source digest, position and report contracts across all readers.
- [ ] **05.2** Keep `db/migrations/source.go` embedding only the canonical SQL. Retain `sourcecatalog` validation for contiguous positive five-digit names, immutable snapshots, marker order, supported directives and balanced statement blocks. Preserve typed failures, safe error details, redaction, existing runner identity and no caller-selected production source.
- [ ] **05.3** Inspect both generator policy and Go structural tests for hard-coded v5 text, historical v1–v4 regexes, minimum 29, frozen maximums and implicit version-2 steps. Reject stale lineage strings in current DDL. Accept a one-entry source and later valid increments. The current history schema already permits one entry.
- [ ] **05.4** Preserve `ApplyWithCryptoAdmission`, independent pools bound to the same target and role, initialization exclusion, provider locking, freshness rechecks, postconditions and final crypto identity commit. Preserve cancellation, unlock and bad-session retirement behavior. No production target-version or Down command.
- [ ] **05.5** Update facade projections and error expectations in `internal/app/migrate` and `internal/app/server`, plus operator and Recovery consumers. Check exact bytes in `migrate_test.go` and `server_test.go`. Keep the server's schema gate before object-store setup, mutations, jobs, handlers and readiness.
- [ ] **05.6** Audit `contracts/database-migrations/`, Recovery fixtures and all generated projections. `backup-integrity-manifest.v5.json` currently contains a v5 lineage example at migration 62. Explicitly classify the example as historical or update its position and dependent digests if current. Its format version 5 is independent of migration lineage 5.
- [ ] **05.7** Prove that `internal/testutil/pgschema` computes a distinct schema hash for the new input. Review `pgcontract`, `pgservice`, `pgtest`, migration fixture policy, cache closures, template clones, package smoke and any hard-coded head expectations. Reuse neither a v5 database template nor prior results keyed only on the engine.

**Exit** — Both the one-file and synthetic multi-file scenarios have test
coverage. All active consumers identify the same proposed position. The
provider and SQL changes are ready for coordinated integration in WS-06.

## 8. WS-06 · Build the single SQL migration

### Authoring order

- [ ] **06.1** Confirm the source tree still matches WS-01. Reconcile any concurrent migration before deleting superseded inputs. Stage one reviewed `db/migrations/00001_initial_schema.sql` and remove exactly the 65 historical SQL files from the active path. Preserve the Go embed source and authored queries. Keep history available through Git.
- [ ] **06.2** Write one transactional `-- +goose Up`. Check exact administrator prerequisites before the first application object. Establish default-deny grants and protect the ledger. Create `application_crypto_format` without inserting its identity. Create and seed the single v6 lineage row. Preserve the initialization protocol described in WS-09.
- [ ] **06.3** Order helper functions before checks and expression indexes, sequences before defaults, parent keys before references and views after their inputs. For cycles, create both tables and then add named constraints in the same transaction. Add grants with grantable objects. Use `StatementBegin` and `StatementEnd` only where the Goose parser needs them.
- [ ] **06.4** Keep one `-- +goose Down` that raises a stable, non-sensitive refusal without executing a destructive statement. Prove the scratch attempt fails and leaves v6.1 unchanged. Do not use a silent no-op that removes the ledger entry.
- [ ] **06.5** Retain schema qualification, explicit FK actions, final validated checks, ordinary indexes, revocations and strict creation. Exclude extension or role installation, broad grants, permissive object creation, replacement DDL, cascade drops, concurrent indexing, disabled transactions, unvalidated constraints and historical repair locks.
- [ ] **06.6** Regenerate through Make from the authored sources. Review `tools/migration_history_manifest.json`, `tools/schema_object_ownership_manifest.json`, `sqlc.yaml` consumers and `internal/gen/sql`. Preserve public types, query behavior and field order. Resolve every generated change at its owner. No manual edits to generated artifacts.

### Section review checklist

The headings below organize a single file. The version ranges locate the v5
sources. The figures count final object identities after consolidation.
Move prerequisites earlier when necessary without changing logical ownership.

| Review | Prior foundation | Suggested section | Tables | Objects | Dependency to prove |
| --- | --- | --- | ---: | ---: | --- |
| [ ] S01 | 01–03 | Foundation, authentication and incidents | 16 | 150 | Crypto table, lineage, shared text helper, user identity and membership. |
| [ ] S02 | 04–06 | Recovery, administration and jobs | 10 | 133 | Candidate register before published backup FK. Preserve both recovery singletons. |
| [ ] S03 | 07–08 | Records and revision history | 7 | 77 | Record envelope, history order allocator, sequence default and ownership. |
| [ ] S04 | 09–11 | Parties, timeline and entities | 16 | 228 | Record discriminators, claims, aliases and input-specific triggers. |
| [ ] S05 | 12–15 | Indicators, assessments, links, tasks and decisions | 13 | 180 | Active keys, link views, tag checks and statement ordering. |
| [ ] S06 | 16–18 | Artifacts, evidence and saved views | 13 | 193 | Confidence helpers, blob custody, existing uniqueness and scope. |
| [ ] S07 | 19–20 | Imports and Network Flow | 18 | 296 | Jobs, revisions, indicators and committed source references. |
| [ ] S08 | 21–22 | Grid and graph projections | 13 | 160 | Source record families, FQDN and rebuild classifications. |
| [ ] S09 | 23–24 | Reporting and deck exports | 15 | 164 | Job and release scope, document digest, freeze and chunks. |
| [ ] S10 | 25 | Incident bundles | 4 | 68 | Late constraints on earlier owners, global and composite job keys. |
| [ ] S11 | 26 | Reference data | 30 | 300 | Deferred root and envelope edges, pin and lookup permissions. |
| [ ] S12 | 27–29 | Extensions, audit and collaboration | 11 | 139 | Jobs, administrative audit and collaboration ordering. |
| | | **Total** | **166** | **2,088** | Reconcile each identity in WS-08. |

### Increment review

For versions 30–65, check the final installed objects, access rights and at
least one behavior probe. An increment may leave only a removed object, a
privilege change or an application invariant. The manifest's creation version
alone cannot account for these effects.

| Done | v5 | Apply in | Final effect and historical work to retire |
| --- | ---: | --- | --- |
| [ ] | 30 | S05, S08 | Keep the security-invoker timeline tag view. Retire the temporary NFC routine, repair audit and grid backfill. |
| [ ] | 31 | S07 | Preserve statement-level row admission, parent delete, key update and truncate guards, concurrency protection and the restore predicate. Omit the superseded per-row creator FK and index. |
| [ ] | 32 | S11 | Keep the nine defined operation kinds. Reject the obsolete renewal value. |
| [ ] | 33 | S11 | Keep the narrowed reference owners, lookup and pin ACLs, envelope-container index and open-operation predicate. Leave obsolete copies, counts and links absent. |
| [ ] | 34 | S11 | Keep runtime DELETE denied on the nine retained reference tables. Verify Recovery separately. |
| [ ] | 35 | S02 | Leave redundant verification digests and change-set measurement fields absent. |
| [ ] | 36 | S07 | Store each import session's source metadata once. Preserve association keys. Omit repeated stream byte copies. |
| [ ] | 37 | S07 | Use ordered 64 KiB session source chunks and the final source length checks. Omit the intermediate whole-source column. |
| [ ] | 38 | S07 | Keep table-level direction inputs, compact row values, orientation checks and `unmapped_values`. Omit conversion scans, temporarily disabled triggers and old evidence columns. |
| [ ] | 39 | S02 | Preserve the target-local marker singleton, portable journal, valid operations, grants and exclusions. |
| [ ] | 40 | S02 | Create the candidate register with both ID constraints and append-only Recovery access. |
| [ ] | 41 | S02 | Keep final verification-run columns without unused restored row and blob measurements. |
| [ ] | 42 | S02 | Retain SELECT and INSERT only for Recovery on the operator journal. Omit historical candidate synthesis. |
| [ ] | 43 | S02 | Keep the restrictive FK from published backup sets to registered candidates. |
| [ ] | 44 | S04 | Keep Entity set-based expected, release and refresh helpers alongside surviving single-record calls, validation and rebuild paths. |
| [ ] | 45 | S04 | Keep corresponding Party key claim functions, caller-specific execution rights and rebuild behavior. |
| [ ] | 46 | S04 | Preserve separate insert/delete and input-sensitive update triggers with their always-enabled modes. Check case-only email edits. |
| [ ] | 47 | S10 | Preserve the plain actor FK index. Omit the old time-based index, five unused payload columns and the obsolete manifest digest check. |
| [ ] | 48 | S10 | Leave obsolete manifest-file state and unused attribution fields absent. Match effective runtime grants. |
| [ ] | 49 | S10 | Preserve intent-supplied bundle IDs, nonempty archive checks, capabilities, sections, unique storage reference and job-kind-specific payload rules. |
| [ ] | 50 | S09 | Keep the single-copy principle. The version and preview tables modified here are subsequently removed. |
| [ ] | 51 | S09 | Apply only surviving keys, ACLs and invariants after the later deck cutover. Do not recreate version or preview pins. |
| [ ] | 52 | S09 | Use the final deck representation and index set after 54. Omit intermediate draft and obsolete binding shapes. |
| [ ] | 53 | S09 | Preserve release-file chunks, ordinals, bounds and external storage. Omit inline-file conversion. |
| [ ] | 54 | S09 | Keep generated reporting independent from deck composition. Preserve surviving recipe and manifest acceptance rules. Omit previews, retained versions, release bindings, obsolete jobs and cleanup DML. |
| [ ] | 55 | S09 | Keep export jobs, frozen document bytes, exports and ordered PDF chunks with final ACLs and cascade behavior. |
| [ ] | 56 | S09 | Keep the current deck document contract. No old decks exist on fresh install. Omit deletion of rows, exports and route receipts. |
| [ ] | 57 | S08 | Include nullable `host_grid_projection.fqdn`. Test normal refresh without a historical backfill. |
| [ ] | 58 | S05 | Keep the final normalized tag constraint and active uniqueness. Omit the temporary tag-only function superseded by 64. |
| [ ] | 59 | S05 | Deny runtime physical deletion of links and tags. Verify tombstone updates still work. |
| [ ] | 60 | S01 | Preserve membership-created preference objects. Do not insert synthetic memberships or preferences into an empty database. |
| [ ] | 61 | S05 | Deny runtime physical deletion of assessments. Preserve authorized updates. |
| [ ] | 62 | S04–S06 | Keep exact constraint-backed record identity coverage. Do not recreate the nine redundant indexes. |
| [ ] | 63 | Across owners | Keep surviving longer B-tree prefixes. Confirm all ten redundant shorter indexes remain absent. |
| [ ] | 64 | S01, S04, S05 | Keep shared Unicode folding, distinct email and alias rules, tag validation, partial predicates and lookup indexes. Retire historical collision scans and old column conversions. |
| [ ] | 65 | S09 | Preserve `report_compositions_document_digest_ck` by exact name and predicate. Update either document bytes or digest alone and require a check violation. |

**Exit** — All 65 inputs are accounted for. A clean SQL source audit sees one
canonical file. The end-state comparison and tests can run without any v5
SQL in the candidate checkout.

## 9. WS-07 · Replace historical tests without losing coverage

Record the original test, durable invariant, replacement test or retirement
reason, verification ID, selected row and result. Add the replacement first.
Use owned, disposable test catalogs for synthetic history. Never retain a
second runnable product catalog merely to generate old test fixtures.

| Existing dependency | Replacement and negative control |
| --- | --- |
| `catalog_characterization_test.go`, `rebaseline_policy_test.go` and generator guards | Verify the one-entry manifest and identical embedded bytes. Keep rejection for gaps, duplicates, invalid names, unknown markers, stale lineage and invalid source. Verify an independent future two-entry example. |
| `incident_membership_baseline_test.go` creates through 3 | Assert the same membership history and permissions at current head. Exercise the case with no membership. |
| `timeline_tag_repair_test.go` traverses 29→30 and 57→58 | Replace repair fixtures with final-state NFC, unsupported text, active and deleted tags, historical display and timeline projection tests. |
| `member_preference_backfill_test.go` traverses 59→60 | Prove membership creation yields one preference object, repeated reads retain it and an existing preference is never overwritten by initialization. |
| `comparison_key_audit_test.go` traverses 63→64 and back | Test the current email, alias and tag equivalence rules at insertion, update and reactivation. Keep allowed distinctions as well as collision cases. |
| `migrations_test.go`, `rebaseline_admission_integration_test.go` | Replace the 29-step walk, the version-57 threshold and the old rollback residue assertion with atomic fresh apply, baseline Down refusal, idempotence and verified disposal. Preserve partial multi-step cleanup failures on synthetic migrations. |
| `schema_readiness_test.go`, `migration_remediation_test.go` and lock tests | Version 1 is now head. Use a pristine target for empty, a synthetic version 2 target for behind, and controlled history for ahead. Remove dependencies on a second real ledger insert when injecting failure. |
| `internal/testutil/pgtest/migration_contract_test.go` | Update the assumption that a real version-1 database can roll back to zero. Retain capability validation, stale-handle rejection and synthetic reversible traversal. |
| `internal/app/migrate/migrate_test.go` and `internal/app/server/server_test.go` | Update exact response bytes, target positions and safe hints. Verify refusal before startup side effects. |
| Recovery and reporting owner tests | Verify same-lineage position mismatch, historical backup rejection, absent data publication and exact constraint-name handling. Keep `TestCompositionSaveVerifiesPersistedDocument_Integration`. |

- [ ] **07.1** Locate all hard-coded source lengths, position constants, filename scans, schema hashes, checkpoint fixtures and versioned assumptions beyond the table. Include `tools/test_families`, `contracts/verification`, fixture policies, retained change inventories, smoke and generated inputs.
- [ ] **07.2** Keep no-op apply, concurrency, invalid history, missing prerequisites, cleanup ownership, FK coverage, source association, bootstrap and reference-pack bounds coverage. Do not relax a test merely because its old starting version disappeared.
- [ ] **07.3** Update authored selectors, owners, suite membership and verification contracts. Record intentional row retirements through the existing routing process. Ensure package-local guards and affected harness tests run. Exercise the negative controls before accepting new expected outputs.
- [ ] **07.4** Add a disposable synthetic forward change on populated baseline-shaped test data. Verify ordered apply, failed step isolation, retry under the appropriate contract, ledger integrity and reader compatibility. Do not ship a dummy migration 2. Require populated upgrade coverage when the first real increment is authored.

**Exit** — Every removed assertion has a traceable disposition. No passing
test relies on version 1 being behind, a silent Down or an obsolete schema.

## 10. WS-08 · Prove semantic and security equivalence

Run the reference and candidate under equivalent provisioned roles and engine
facts, using independent databases. Compare each WS-04 dimension, then run the
behavior probes under the correct purpose identities. Inspect the actual
constraint, SQLSTATE and data outcome wherever available.

- [ ] **08.1 · Platform.** Require `server_version_num=180006`, checksums on, UTF-8, builtin `C.UTF-8`, LZ4-capable build, verified TLS client certificates and administrator-provisioned `pgcrypto` 1.3 and `citext` 1.6 in `public`. Test missing, wrong-version and wrong-schema prerequisites, contamination and denied DDL. Keep provisioning separate from migrations.
- [ ] **08.2 · Installed identities.** Reconcile the 2,088-object set and 1,223 additional nullability entries. Check all constraints validated and enforced, all indexes ready and valid, all triggers enabled as intended and all default privileges. Enforce exact logical owner, profile, Recovery, dependency and access metadata.
- [ ] **08.3 · Indexes and scope.** Independently derive ordered FK coverage from `pg_constraint` and `pg_index`. Require non-partial valid ready B-trees with matching plain leading key attributes. Exclude INCLUDE columns and expressions from the required prefix. Test wrong order and partial alternatives. Keep both null-safe unique cases, `record_links_active_identity_idx` and `rp_versions_uq1`. Preserve the GIN history lookup. Check the 19 removals explicitly.
- [ ] **08.4 · Relational behavior.** Reject cross-incident writes, type-discriminator mismatch, duplicate active links with null field keys and dangling bundle jobs when the nullable composite key is bypassed. Verify global job references, correct cascades and restrictive candidate deletion. Exercise deferred failures at commit and verify the rejected transaction leaves no rows.
- [ ] **08.5 · Comparison contracts.** Preserve `users.email` as text with `lower(email COLLATE "C")`. Keep the exact `cartulary_text_fold_key_v1` normalization and Unicode translation, active alias uniqueness and lookup, and normalized tag check. Test ASCII case, non-ASCII distinctions, NFC equivalents, full folding, tombstones and reactivation against application vectors. Retain `citext` for `identities.email` and `identity_grid_projection.email`.
- [ ] **08.6 · Generated and stored values.** Spell out `STORED` for `indicator_active_identities.dedupe_sha256`, `reference_pack_attempt_members.validation_summary_id` and `reference_pack_lookup_keys.lookup_sha256`. Compare all eight external-storage settings. Preserve `record_revisions_revision_id_seq` and its defaults, dependencies and privileges. Do not restore compression flags belonging to columns removed in 38.
- [ ] **08.7 · Domain writes.** Exercise bulk Network Flow insert and parent update/delete/truncate with contention, restore validation, Entity and Party set refresh, indicator claims, immutable evidence, custody, preference creation, timeline tags, FQDN and projection rebuild. Test exact 64 KiB, multi-chunk and final partial chunk paths for import, release and PDF payloads.
- [ ] **08.8 · Deck digest.** Preserve `document_sha256 = encode(sha256(document_bytes), 'hex'::text)`. Confirm an accepted pair, valid-looking digest for different bytes, changed bytes alone and changed digest alone. The bad pair must fail with `23514` and the exact constraint name consumed by `internal/modules/reportcomposition/store_mutations.go`. Confirm normal save, export and replay.
- [ ] **08.9 · Effective privileges.** Test fresh and recycled logins for `session_user` and `current_user`. Check memberships, database and schema grants, extension and type privileges, routine paths, ledger and sequence restrictions. Verify runtime cannot assume Recovery, create objects, bypass triggers or mutate protected tables. Test denied public execution and actual allowed calls for all definer classes. Prove append-only journal and candidate behavior.
- [ ] **08.10 · Difference review.** Attach the machine-readable object diff, ACL diff, sqlc diff, raw capture identities, behavioral results and exception signoff. Do not accept regenerated expectations alone as evidence.

**Exit** — No unapproved difference or missing probe. Record each allowed
exception with exact old and new values and a named owner.

## 11. WS-09 · Prove lifecycle, recovery and operating cost

### Admission and interruption matrix

A single Goose migration gives the application DDL one transaction. The
admission session can establish the ledger before that transaction begins.
It commits the crypto identity only after migration and postconditions.
Those separate boundaries determine which interrupted targets are safe.

| Setup or injected fault | Required outcome |
| --- | --- |
| Pristine admitted database and fresh external dependencies | Migrate to v6.1 once. Effective Goose history contains zero and 1 as expected. One lineage and one compatible crypto identity. Startup succeeds. |
| Same v6.1 database, second apply | No new ledger step, reseed, grant drift or DDL. Compare structured before/after state. |
| Two initializers or migrators | Serialize through existing locks. Recheck after acquisition. No duplicate identity, deadlock or work-pool starvation. |
| Cancellation before any retained state | No mutation. A genuinely pristine target can start again. |
| Ledger initialized, middle or last DDL fails | No partial application objects or successful version-1 application. Inspect ledger residue. Retained state without compatible identity refuses normal retry. |
| DDL committed, dependency recheck or identity commit fails | No serving readiness. The installed schema alone must not authorize relabeling or retry. Test lost admission connection and lock cancellation. |
| Incompatible or missing identity with retained state | Crypto admission wins before migration work. No probes that mutate storage, metadata repair, bootstrap or leases. |
| Cryptographically admitted v1–v5, foreign lineage or unmarked nonzero history | Typed historical remediation before candidate DDL, even for an old version numerically equal to or above v6 head. Preserve existing state. |
| Current lineage behind or ahead | Startup rejects with `schema_migration_required` or `schema_version_ahead` respectively. Exercise a real synthetic behind case. Do not conflate empty crypto state with a valid older version. |
| Invalid or contradictory history | Reject gaps, duplicate applied rows, invalid flags and malformed lineage through the existing typed classification order. No writes. |
| Baseline Down in a scratch database | Explicit refusal. Version 1 and all application facts remain intact. Dispose only the owned database. |
| Failure during unlock or cleanup | Preserve safe primary error, bounded cleanup and session retirement. Verify a later independent migrator can obtain the lock. |

- [ ] **09.1** Record every case with its starting ledger and identity facts, operation, expected diagnostic, observed side effects, post-state and applicable retry rule. Verify startup stops before bucket creation, server bootstrap, workers and request handling on refusal.
- [ ] **09.2** After a successful fresh initialization and before domain fixtures, expect exactly four populated application tables. Check `schema_migration_lineage` once, `recovery_target_state` initialized at revision 1, `recovery_target_marker` as an empty marker singleton and `application_crypto_format` as the single admitted `cartulary.application_crypto_format.v1` identity. Distinguish SQL-only capture from completed application admission.
- [ ] **09.3** Back up populated synthetic v6.1 data and restore through the supported Recovery path to a matching fresh v6.1 position. Compare all required units, codec and catalog digests, extension proofs, object bytes, revision order and allocator monotonicity. Preserve installation-local state, exclude security and transient state, rebuild derivations and verify readiness.
- [ ] **09.4** Inject invalid links after bypass loading, claim mismatches, bad history ordering and malformed required bytes. Confirm owner validation scans and publication refusal. Exercise Network Flow parent ownership and extension/profile validators. Re-enabling triggers or seeing valid constraint flags alone does not prove restored rows.
- [ ] **09.5** Exercise a v5.65 backup against v6.1, v5.1 against v6.1 and same-lineage different positions. Prove rejection without target publication. Use synthetic authenticated evidence through existing fixture helpers. No prior migration SQL in the v6 runtime or tests.
- [ ] **09.6** Prove a cold v6 installation, fresh template generation, subsequent clone and no-op startup. Compare the old and new schema keys and ensure the previous template cannot be selected. Verify one isolated run at the supported parallel fixture load. Preserve service cleanup and retained-secret checks.

### Measurement record

Run matched trials with the same pinned engine, provisioning, fixture sizes,
host capacity and cache policy. Record repetitions, central value, range and
outliers. Compare fresh application separately from cached startup and cloning.
Measure the transaction's resource use before changing PostgreSQL settings.

| Measurement | v5.65 | v6.1 | Decision and evidence |
| --- | --- | --- | --- |
| Empty database through full admission, elapsed time | Pending | Pending | Pending |
| DDL transaction duration, peak object locks and lock waits | Pending | Pending | Pending |
| WAL generated on an isolated target and peak resource use | Pending | Pending | Pending |
| Source validation, manifest generation and sqlc time | Pending | Pending | Pending |
| Test-template creation and warm clone | Pending | Pending | Pending |
| Second apply and warm startup | Pending | Pending | Pending |
| Concurrent fixture setup, failures and cleanup | Pending | Pending | Pending |
| Representative import, report export and populated restore | Pending | Pending | Pending |

- [ ] **09.7** Reconcile results with current repository budgets. Check shared lock capacity, failure cleanup, statement duration and fixture contention. Capture the failure and isolate its cause if one transaction exceeds a supported envelope. Do not silently split the migration, raise global limits, relax budgets or claim a speedup without measurements.

**Exit** — Admission and recovery pass under positive and negative conditions.
No unexplained operational regression or unsupported resource change remains.

## 12. WS-10 · Rehearse pre-production reset and cutover

Use isolated synthetic installations for rehearsal. An acceptable reset policy
does not identify the target of a destructive command. Keep the chosen Compose
project, profile, cluster and dependent storage explicit. The new line contains
no conversion mechanism.

### Before the maintenance window

- [ ] **10.1** Inventory every environment, deployment revision, database identifier, object-store binding, backup root, external state directory, service account, test template and operator runbook. Record ownership and disposable scope. Never record credentials or incident contents.
- [ ] **10.2** Prefer a separately provisioned empty target with fresh compatible external bindings. For reuse of a dev or MVP stack inspect `tools/harness/readiness/postgres-baseline-reset.sh` and the exact Compose configuration. Review current and retired volume keys. An apparently database-only reset can still leave incompatible external state.
- [ ] **10.3** Preview only the selected profile with the appropriate command below. Verify every reported project, volume and service. Stop on an ambiguous label, unexpected retired volume, unrelated binding or shared environment. The executable reset has its own destructive confirmation gate. Keep that gate intact.

```sh
CARTULARY_CLEANUP_DRY_RUN=1 POSTGRES_BASELINE_PROFILE=dev make postgres-baseline-reset
CARTULARY_CLEANUP_DRY_RUN=1 POSTGRES_BASELINE_PROFILE=mvp make postgres-baseline-reset
```

- [ ] **10.4** Record the release artifact hashes, reset owner, maintenance window, hold point before service exposure and recovery choice for failures. Notify affected operators through the normal release process. Mark old backups as matching-release only. Do not delete unrelated data or backup roots.

### Execution and failure handling

- [ ] **10.5** Quiesce application writers, workers, scheduled jobs and old migrators. Check active sessions and outstanding work. Keep old and new releases isolated. Use the supported operator workflow on the approved target only. No raw ledger edits or blanket volume removal.
- [ ] **10.6** Verify exact engine and prerequisite facts. The reset wrapper already invokes the selected profile's initialization path. Inspect its result before any additional action. Confirm the canonical v6.1 position, compatible identity, fresh seeds and no unexpected retained content. Record one controlled no-op reapply.
- [ ] **10.7** Exercise authentication, incident and member creation, workbook state, record history, import and Network Flow visibility, evidence, report and deck export, job processing, and matching-position Recovery on an isolated rehearsal copy. Verify service restarts and permissions with the deployed binaries.
- [ ] **10.8** If failure occurs before opening writes, hold service traffic. Recreate the failed disposable target with corrected inputs. Return to a retained prior deployment only as a whole with its own database and external bindings. If destroyed, that deployment is unavailable. After new writes, stop and preserve evidence before remediation. Never point the old binary at v6 or restore a v5 backup into v6.
- [ ] **10.9** Record rehearsal results per supported profile. Separate build readiness, deployment approval and actual deployment status. Retire only explicitly in-scope old resources after acceptance. No inactive v5 runner ships with the release.

**Exit** — A second operator can rehearse the documented cutover, distinguish
partial initialization from an empty installation and follow the failure path
without guessing which data may be removed.

## 13. Verification routing and evidence

Use public Make commands from the repository root. Read current `AGENTS.md`,
`internal/AGENTS.md`, `tools/AGENTS.md` and relevant nested guidance. Use the
repository test-operations procedure for selection, execution and observation.
The commands below are for implementation sessions. No product check was
executed in preparing this plan.

### Select the smallest affected rows

```sh
make help ALL=1
make task-guide OWNER=module.database_migrations DETAIL=rows JSON=1
make task-guide OWNER=app.migrate DETAIL=rows JSON=1
make task-guide OWNER=platform.postgres DETAIL=rows JSON=1
make task-guide OWNER=app.server DETAIL=rows JSON=1
make task-guide OWNER=module.recovery DETAIL=rows JSON=1
make task-guide OWNER=module.reportcomposition DETAIL=rows JSON=1
make test-affected TARGET=ci JSON=1
```

For a planned selection put the exact inputs in a temporary JSON document,
then use `make target-plan TARGET=test-slice INPUTS=<selection.json> DETAIL=rows`.
Check that each selector still contains the intended tests. Example for the
reference capture and post-switch comparison follows.

```json
{
  "OWNER": "module.database_migrations",
  "ROWS": "module.database_migrations.integration.production_ddl_recurrence,module.database_migrations.integration.production_preflight_state_matrix"
}
```

Use this example only after confirming the row names. Retain fresh evidence
for the comparison. Cache bypass alone does not prove migration execution
when the fixture itself clones a template.

```sh
CARTULARY_HARNESS_CACHE_MODE=off make test-slice OWNER=module.database_migrations ROWS=module.database_migrations.integration.production_ddl_recurrence,module.database_migrations.integration.production_preflight_state_matrix
```

### Verify by change surface

| Changes | Selection and required proof |
| --- | --- |
| Documentation alone | `make lint-markdown`. Review its safe fixes. Skip product verification, generation, formatting and finalization for documentation maintenance. |
| Authored SQL and generated inputs | `make generate` then `make source-check CHECK=generated`. Run `make source-check CHECK=migration-input` and `make migration-drift`. Add `make source-check CHECK=schema` for changed schemas or structured inputs. Review generated diffs and drift diagnostics. |
| Source, policies and projections | `module.database_migrations` unit rows for production DDL recurrence, fail-closed source and remediation, embedded source, provider isolation and migration evidence. Include fixture capability and source-policy negative cases. |
| Migration lifecycle | Integration rows for `production_ddl_recurrence`, `production_preflight_state_matrix`, `concurrent_apply_locking`, `cryptographic_state_admission`, `migration_evidence_database_semantics`, `schema_bootstrap`, `schema_readiness_matrix` and Recovery target control. |
| Application and purpose separation | `app.migrate.integration.fresh_state_admission`, `app.migrate.integration.reference_pack_schema_boundary`, `app.migrate.unit.migrate_facade_contract`, `platform.postgres.integration.fresh_fixture_admission` and `platform.postgres.integration.purpose_identity_roles_and_acl`. Select startup, operator and template rows by discovery. |
| Domain invariants | Select the owners of the affected SQL and tests. Include `module.reportcomposition.integration.composition_store_mutations_replay_committed_res_255a291e09` for the named digest check. Verify the selected tests still include `TestCompositionSaveVerifiesPersistedDocument_Integration`. |
| Recovery | Include `module.recovery.integration.a_retained_backup_set_at_another_migration_posit_5551565132` and `module.recovery.unit.a_restore_target_at_another_migration_position_t_c6db6b1355`. Add matching-position populated restore, state classification, reference data, Network Flow and structural validation selections. |
| Harness and distribution | Verify actual fixture lifecycle, service resources, regeneration, boundary policy and deployment smoke. If unit read boundaries, cache closures or unit launch change, include the cold beyond-check selection required by tooling guidance. |

Record a concrete reason before running a broader bundle. Use `make check` or
a wider release selection only when coverage requires it. On failure, retain the
exact failing target, run root, summary and cleanup status. Diagnose before
rerunning. Never trade a false-green selector, unexplained golden refresh or
weakened guard for a passing build.

## 14. WS-11 · Release and handoff checklist

- [ ] **11.1** Review the final diff by responsibility. The only active SQL file at the cutover is `db/migrations/00001_initial_schema.sql`. Embedded bytes, history, ownership, profiles, sqlc outputs, positions and evidence agree. No temporary generator, copied old SQL, dual reader or alternate production apply path remains.
- [ ] **11.2** Search active source, fixture, documentation and release surfaces for previous lineage literals, file names, version thresholds, obsolete rollback language and old cache assumptions. Classify valid negative examples and historical records. Keep unrelated backup-format identifiers intact.
- [ ] **11.3** Review every specification change against executable projections and behavior. Confirm specification and tracker text are absent from runtime and test inputs. Verify no unrelated change, secret, retained local path or service artifact enters the commit.
- [ ] **11.4** Attach the old and new provenance, per-object semantic diff, approved exceptions, ACL and failure matrices, routing changes, recovery proof, timing results, resource review and profile-specific rehearsal outcomes. Distinguish observed evidence from planned checks.
- [ ] **11.5** Publish operator and contributor guidance. The first future migration is `00002_<durable_change>.sql`. Use an ordered, transactional, forward change with populated upgrade and interruption tests. Do not edit the accepted baseline or tie ownership to file order.
- [ ] **11.6** Record out-of-scope follow-ups separately. Examples include engine patch qualification, the continuing rationale for LZ4 support, new online-migration capabilities and intentional index or privilege redesign. No compatibility scaffolding for speculative requirements.
- [ ] **11.7** Obtain the relevant owner reviews, list outstanding risks, record the release decision and identify the first supported deployment artifact. Close the tracker only when the evidence below is populated and all required workstreams pass.

### Release decision

| Decision | Initial status | Required record |
| --- | --- | --- |
| Specification adoption | Open | Owner, revision, changed clauses and downstream coverage |
| Build accepted | Open | Candidate revision, hashes, generated diff and test results |
| Equivalence accepted | Open | Comparison run pair, exceptions and reviewer |
| Recovery and performance accepted | Open | Matched restore and refusal results, operating measurements |
| Deployment ready | Open | Reset rehearsal, scope, cutover owner and fallback |
| Environment deployed | Unscheduled | Separate per-environment record, activation time and smoke results |

**Stop release** for unexplained schema or access drift, unresolved owner or
profile changes, a missing negative control, unverified crypto/ledger ordering,
a cross-lineage restore, an unproven fresh installation, a failed reset rehearsal
or any unsafe cleanup. Do not condition build closure on performing an actual
deployment when the agreed deliverable is readiness and handoff.

## 15. Session history and evidence register

Append a row for each execution session. Keep failures visible after repair.
Use repository-relative paths or durable artifact references, with run IDs,
command exits, cache status and cleanup outcome. Do not include credentials.

| Date | Session | Work and finding | Evidence | Next action |
| --- | --- | --- | --- | --- |
| 2026-12-31 | Planning | Maintainer chose one baseline and accepted a pre-production reset. Reviewed current 65-file end state, projection dependencies and harness assumptions. No implementation or reset performed. | Section 3 and retained `ws21-dm4` research capture | WS-01, establish a new independent reference |

### Decision and exception log

| ID | Scope | Decision or unresolved issue | Authority and status |
| --- | --- | --- | --- |
| D-01 | Installation | One fresh baseline from versions 1–65. A pre-production reset is acceptable. | Maintainer direction, 2026-12-31 |
| D-02 | Implementation | Use v6 at version 1, preserve the Go runner, reject baseline Down and isolate synthetic history. | Proposed, adopt in WS-02 |
| D-03 | Metadata | Require logical parity independent of filenames and sequence. Review explicit null profiles separately from unknown bindings. | Proposed, prove in WS-03 |
| D-04 | Physical comparison | Review name and position differences individually. No blanket exclusion by object family. | Proposed, close in WS-08 |

Append new entries with the affected owner, source fact, proposed alternative,
risk, resulting test or exception, reviewer, decision date and superseded ID.
Keep superseded entries available for subsequent sessions.

### Template for the next session

- **Date, owner, workstream and revision** — Record start and end revisions, branch and any unrelated changes.
- **Completed items** — List task IDs, decisions, authored inputs and reviewed generated outputs.
- **Verification** — Record selection, command, status, run or artifact location, fresh versus reused work, cleanup and any skipped check with its reason.
- **Differences and exceptions** — Identify object, old and new values, consequence, decision and reviewer. Link failure investigations.
- **Remaining risk and next action** — State the next unblocked task, dependencies and any owner decision still needed.

### Technical references

- [PostgreSQL 18 constraints](https://www.postgresql.org/docs/18/ddl-constraints.html), [generated columns](https://www.postgresql.org/docs/18/ddl-generated-columns.html) and [dependency tracking](https://www.postgresql.org/docs/18/ddl-depend.html)
- [Constraint catalog](https://www.postgresql.org/docs/18/catalog-pg-constraint.html), [index catalog](https://www.postgresql.org/docs/18/catalog-pg-index.html), [column storage](https://www.postgresql.org/docs/18/catalog-pg-attribute.html) and [trigger modes](https://www.postgresql.org/docs/18/catalog-pg-trigger.html)
- [Default privileges](https://www.postgresql.org/docs/18/sql-alterdefaultprivileges.html), [function security](https://www.postgresql.org/docs/18/sql-createfunction.html) and [lock management](https://www.postgresql.org/docs/18/runtime-config-locks.html)
- [Goose SQL migrations](https://github.com/pressly/goose#sql-migrations) and [sqlc migration ordering](https://docs.sqlc.dev/en/latest/howto/ddl.html)
