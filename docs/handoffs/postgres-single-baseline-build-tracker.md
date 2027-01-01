# Cartulary PostgreSQL single-baseline build tracker

**Plan recorded 2026-12-31 on main at `79cee451b35feb1ede4818ef1f827c808790808b`.** The gap remediation plan was added the same day and execution started on branch `pg-single-baseline`. That work landed on the local `main`. **The open plan is iteration 2, [section 16](#16-iteration-2--legacy-removal-and-production-readiness).**

[Iteration 2](#16-iteration-2--legacy-removal-and-production-readiness) · [Work board](#2-work-board-and-execution-order) · [Gap plan](#gap-remediation-plan) · [SQL sections](#section-review-checklist) · [Migration inventory](#increment-review) · [Failure cases](#admission-and-interruption-matrix) · [Verification](#13-verification-routing-and-evidence) · [Handoff](#release-decision) · [Session log](#15-session-history-and-evidence-register)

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

**First action for the next session** — Iteration 1, sections 1 to 15, is done
and on the local `main`. Iteration 2, section 16, is done and on the local `main`
too, as the last row of [16.9](#169-framework-criteria-and-execution-record)
records. Two things stay open: item 11.7 of section 14, and the upgrade operation that the
first `00002` brings ([16.11](#1611-what-the-first-00002-brings)).

### Decisions and limits

| Decision | Consequence |
| --- | --- |
| One fresh-install migration | One Goose version for the initial application DDL. Named SQL sections support navigation and review. Their number and placement have no product meaning. |
| Preserve the v5.65 endpoint | Match installed behavior, privileges, data classification and supported inputs. Superseded transitions disappear. A separately justified behavior change gets its own review. |
| Keep one source of executable SQL | Author the final definitions directly. No permanent fragment compiler, second schema snapshot, compatibility views or parallel migration engine. |
| Change lineage explicitly | Old databases must fail admission. A v5 database at version 1 must never pass as v6.1. Recovery continues to require an exact position. |
| Keep the baseline immutable after acceptance | Later changes append in order. Preserve the current pre-production manifest boundary of zero unless a separate production-history decision changes it. Zero does not grant rewrite permission. |
| Refuse baseline Down | Adopted with the clauses of section 4. Keep the Goose marker and fail without mutating schema or ledger. Dispose of harness-owned databases through the harness. Test reversible mechanics on synthetic inputs. |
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
| WS-01 | Database Migrations and PostgreSQL harness · freeze v5.65 | None | Moving target or reused template | Verified inputs, fresh reference and reproducible capture | Done |
| WS-02 | Core, Testing Harness and domain owners · adopt the boundary | WS-01 | Contradictory active requirements | Reviewed clauses, decision record and requirement-to-test mapping | Done |
| WS-03 | Tooling and schema owners · detach metadata from version | WS-01, WS-02 | Silent profile or ownership reassignment | Old 65-file projection remains equivalent, negative tests fail correctly | Done |
| WS-04 | PostgreSQL harness · build the independent comparator | WS-01, WS-02 | Snapshot hides material differences | Reference self-comparison and deliberately altered controls | Done |
| WS-05 | Database Migrations, app and Recovery · prepare v6 lifecycle | WS-02, WS-03 | Incomplete initialization or stale identities | Staged runtime changes and failure tests ready for the atomic switch | Done |
| WS-06 | SQL and domain owners · author the single baseline | WS-03, WS-04, WS-05 | Missing effects or replayed history | Runnable v6.1, reviewed fold inventory and clean projections | Done |
| WS-07 | Harness and test owners · replace version-specific tests | WS-02, WS-04, WS-05 | Accidental test deletion or false passes | Reviewed suite changes, one-file and future-increment coverage | Done |
| WS-08 | PostgreSQL and security owners · prove equivalence | WS-06, WS-07 | Semantically different but valid SQL | Independent old/new diff, negative probes and privilege matrix | Done |
| WS-09 | Application, Recovery and harness · prove operation | WS-08 | Fault, performance or restore regression | Fault matrix, populated restore, cache isolation and measurements | Done |
| WS-10 | Deployment and operators · rehearse the reset | WS-09 | Wrong target or retained external state | Isolated rehearsal, refusal cases and reset record | Done |
| WS-11 | Maintainer and release owners · close and hand off | WS-10 | Unreviewed leftovers or unverifiable acceptance | Reviewed change set, evidence index and operator instructions | Done |

WS-03 and WS-04 may proceed independently once specifications settle. Prepare
WS-07 tests before switching over. Land the canonical source swap, runtime
identity, affected tests and their matching generated artifacts together.
Do not release a commit in which the provider expects one lineage and the
embedded SQL creates another. Keep the metadata-only proof separately reviewable.

## Gap remediation plan

**Recorded 2026-12-31 at `459715b93`, branch `pg-single-baseline`.** This
section is the reasoned plan behind the slices below. Each gap names one
remediation. The slices keep the task detail and the evidence.

### Rules used to choose a fix

1. State a durable rule once, at its owner. Derive every other copy from it.
2. Delete a transition once no supported database can need it.
3. Carry a feature forward only if a fresh installation uses it.
4. Test the final state and the general mechanism, never a past step.
5. Prove the endpoint is unchanged separately from any intended change.

### Gap index

| Gap | Finding | Belongs in | Workstream |
| --- | --- | --- | --- |
| G-01 | The specification fixes a 29-file v5 baseline and its v4 ancestry | Specification | WS-02 |
| G-02 | The specification requires the real baseline to roll back to zero | Specification, SQL, tests | WS-02, WS-06, WS-07 |
| G-03 | Migration numbers decide which owner and profile an object has | Tooling, specification, tests | WS-03 |
| G-04 | 59 objects lost their profile label because a version was not listed | Tooling | WS-03 |
| G-05 | Subsystem documents still order one-time cutovers | Specification | WS-02 |
| G-06 | Two owner hooks inspect databases that can no longer be admitted | Implementation, specification, tests | WS-02, WS-05 |
| G-07 | A fresh install replays 65 steps, repairs and backfills | SQL, generated artifacts | WS-06 |
| G-08 | The lineage name cannot tell a v5 database at 1 from the new baseline | Implementation, contracts, specification | WS-02, WS-05 |
| G-09 | No independent proof compares two installed schemas | Tests | WS-01, WS-04, WS-08 |
| G-10 | SQL policy is written twice and lists old lineages by hand | Tooling, tests | WS-05 |
| G-11 | Tests depend on version 29, head minus one and historical repairs | Tests | WS-07 |
| G-12 | Fixtures reach an empty database only by rolling the baseline back | Test support, specification | WS-05, WS-07 |
| G-13 | The generator rescans the whole file for each constraint | Tooling | WS-03 |
| G-14 | A Recovery example and several guides name old positions and files | Contracts, documentation | WS-05, WS-07 |
| G-15 | One large transaction has no measured lock, WAL or time cost | Tests, evidence | WS-09 |
| G-16 | The reset has no rehearsal at the new position | Operations, documentation | WS-10 |

### G-01 · The specification fixes the size and ancestry of the baseline

- **Remediation** — Core 01 §2.1A and REQ-01-661 define one baseline file at version 1, contiguous later versions and an exact lineage. Remove the 29-file count, the v4 equality sentence and the per-owner file rule. Keep the equality claim for this cutover in the adoption record. Core 02 §18 and Core 04 AC-542 refer to the rule and stop repeating its history.
- **Where** — Specification.
- **Rationale** — A count and an ancestor describe one past event. The durable rule is that version 1 creates the schema and later versions append.
- **Benefit** — Adding version 2 changes no baseline clause.
- **Compatibility and migration** — Every v5 database becomes historical and needs a fresh installation. The maintainer accepted this in D-01.
- **Risk if left** — One-file source would violate two adopted requirements, and tests would keep enforcing them.
- **Validation** — No active clause requires both behaviors. `make lint-markdown` passes with requirement and criteria counts explained. Appendix J holds the record.

### G-02 · The specification requires a destructive baseline Down

- **Remediation** — Version 1 has one Down section that raises a fixed, non-sensitive refusal. The harness disposes of its databases by dropping them. A later version may still define a reversible Down for scratch use.
- **Where** — Core 01 REQ-01-661, Core 04 AC-542, harness NLSpec REQ-810 and AC-095, the SQL file and the migration tests.
- **Rationale** — A Down that drops 166 tables serves no operator and has one user, the test that runs it. A silent Down would remove the ledger row and leave the tables, which is worse than either.
- **Benefit** — No maintained reverse copy of the schema, and no path from the ledger to data loss.
- **Compatibility and migration** — None in production, where no Down command exists.
- **Risk if left** — The 697 lines of reverse SQL in versions 1–29 must be rewritten, kept correct and secured.
- **Validation** — A scratch Down attempt fails with the exact message. The ledger, the objects and the seeded rows are equal before and after.

### G-03 · Physical allocation decides logical ownership

- **Remediation** — Replace the two version maps with one authority in `owner-allocation.mjs`. A table's owner comes from the Recovery catalog. A constraint, index or trigger takes its table's owner. Routines, views and the sequence have explicit entries keyed by qualified name. A profile follows the owner, and a trigger takes the profile of the function it runs. The drift validator uses the same parser and the same authority. PostgreSQL's installed catalog is the independent witness, through `integration.production_ddl_recurrence`.
- **Where** — `tools/database-migrations`, the drift validator, its tests, and Core 01 §2.1A allocation text.
- **Rationale** — Ownership is a fact about the object. File order is a fact about dependencies. Tying them together would clear 860 labels and move 62 objects when the files are folded.
- **Benefit** — SQL can be reordered, split or appended without touching ownership.
- **Compatibility and migration** — No database change. The manifest keeps its v2 shape.
- **Risk if left** — The fold silently reassigns ownership, and each later migration needs an edit in two maps.
- **Validation** — With the 65 files byte-identical, all 2,088 entries match the old projection except the reviewed G-04 rows. Regrouped synthetic SQL gives equal logical fields. A removed binding and a changed owner both fail.

### G-04 · Missing profile labels

- **Remediation** — Accept the label the owner rule gives to 59 objects. They are 8 from version 31, 6 from 53, 10 from 54, 33 from 55, 1 from 64 and 1 from 65. Prove parity first with the 59 listed, then remove the list in the same slice.
- **Where** — Tooling and the generated ownership manifest.
- **Rationale** — Each object belongs to an owner whose other objects all carry the label. The blank came from an unlisted version, not from a decision. An exception list would preserve an omission.
- **Benefit** — The profile rule has no exceptions to maintain.
- **Compatibility and migration** — Evidence metadata only. No grant, query or runtime path reads the field.
- **Risk if left** — A reader cannot tell a missing label from a deliberate one.
- **Validation** — The manifest diff contains exactly these 59 objects and one changed field each.

### G-05 · One-time cutovers remain active requirements

- **Remediation** — For each numbered cutover, keep the lasting invariant and delete the step. This covers the Timeline tag repair (REQ-01-322), the first-migration clause for revision facts (AC-529), Report Composition's version 2.3.0 deletion, and the Reporting and Network Flow pre-migration checks.
- **Where** — Specification.
- **Rationale** — No supported database can hold the old rows. The lineage gate already refuses every database that could.
- **Benefit** — The documents describe the system that exists.
- **Compatibility and migration** — None beyond G-01.
- **Risk if left** — Active text requires SQL that no longer exists, so review cannot tell a violation from history.
- **Validation** — No active clause orders a numbered migration. Some owner clauses still speak of rows that block a migration or of adoption into an existing database, among them REQ-02-271, NF-AC-126, AC-559 and AC-561. The two general rules of §2.1A give them their meaning: earlier data is refused, and an upgrade is a later increment. Appendix J and version history keep the past.

### G-06 · Owner hooks for unsupported databases

- **Remediation** — Remove `networkflow.ValidateMigrationAdmission`, the `reporting/migrationadmission` package, their three support functions in Imports, Auth and Jobs, and the variadic hook parameter of `ApplyWithCryptoAdmission`.
- **Where** — Implementation, tests and the clauses named in G-05.
- **Rationale** — Both hooks look for rows that current constraints forbid. They can only fire on a database the lineage gate refuses, and they run before that gate, so they replace the documented refusal with a different one.
- **Benefit** — Migration no longer calls five product owners, and one refusal covers every old database.
- **Compatibility and migration** — A v5 database reports `historical_migration_lineage` in every case. Two undocumented reasons disappear.
- **Risk if left** — Dead code with table access in four owners, and an inconsistent operator message.
- **Validation** — No caller remains. A v5 database that holds old Network Flow and Reporting rows gets the lineage report and is unchanged. Boundary lint passes without the retired grants.

### G-07 · Sixty-five executable steps for one schema

- **Remediation** — One transactional `00001_initial_schema.sql` that creates final definitions directly, in dependency order, with grants beside each object. No repair, backfill, conversion, scan or lock survives.
- **Where** — `db/migrations` and the generated projections.
- **Rationale** — A reader should find each definition once. Superseded columns, tables and functions are cost without use.
- **Benefit** — Smaller review surface, one place for each rule, faster template builds.
- **Compatibility and migration** — Reset only. Generated query code must stay byte-identical unless a listed cause changes it.
- **Risk if left** — Every install and every test template runs dead DDL, and the current definition of an object needs a search through history.
- **Validation** — The WS-08 comparison shows no unapproved difference, and each of versions 30–65 has a checked row in the increment table.

### G-08 · Position and identity

- **Remediation** — Lineage `cartulary.prod_ddl_rebaseline.v6`, boundary `prod_ddl_rebaseline_v6`, head 1. Keep the evidence and remediation schema versions, because their shapes do not change.
- **Where** — `migrations.go`, contract fixtures, facades, and Core 01, 02 and 04.
- **Rationale** — A v5 database at version 1 exists in principle. Only a new lineage separates it from the new baseline.
- **Benefit** — Recovery's exact-position rule keeps working without a special case.
- **Compatibility and migration** — A v5 backup restores only with its matching release.
- **Risk if left** — An old, partly migrated database could pass as current.
- **Validation** — v1–v5, foreign and unmarked databases get the exact report and hint and stay unchanged. A v5 backup is refused before publication.

### G-09 · No independent equivalence proof

- **Remediation** — Extend the existing catalog capture to every WS-04 dimension. Install both schemas in separate databases, then compare with a keyed differ that needs a named approval for each difference.
- **Where** — Migration owner tests, and evidence outside the runnable catalogs.
- **Rationale** — The current test compares the database with a manifest generated from the same SQL. A fold that loses a predicate changes both sides together.
- **Benefit** — The capture remains useful for each later migration.
- **Compatibility and migration** — Test only. The v5 capture is evidence and never a build input.
- **Risk if left** — A lost grant, predicate or trigger mode would ship unseen.
- **Validation** — Two v5 installations compare equal. Every planted change in WS-04 is reported at the right object.

### G-10 · Duplicate and hand-listed SQL policy

- **Remediation** — One policy per concern. The generator owns SQL text policy, and installed-catalog tests own what PostgreSQL reports. Remove the second text parser's copied lists. The catalog may name only one lineage, which replaces the `V[1-4]` pattern and needs no copy of the current name. The runner refuses a catalog whose one name is not the current one. The security-definer set stays in two places on purpose, the generator policy and the installed-catalog expectation, because one must not derive from the other. The third copy goes.
- **Where** — Generator, Go policy tests.
- **Rationale** — The current pattern would accept a v5 literal after the change, and two of the three definer lists still name two retired functions.
- **Benefit** — The next rebaseline changes the runner's constant and the seed, and no tool.
- **Compatibility and migration** — None.
- **Risk if left** — Stale lineage text can enter the baseline and pass.
- **Validation** — A v5 literal beside the v6 one and an unlisted definer each fail generation. A catalog with only a v5 literal fails the runner's postcondition.

### G-11 · Tests bound to history

- **Remediation** — Replace repair tests with final-state behavior tests. Exercise behind, ahead, partial-failure and traversal cases on a catalog made of the real baseline plus synthetic later versions.
- **Where** — Tests and test-family selectors.
- **Rationale** — The durable subject is the rule and the runner, not the step that introduced them.
- **Benefit** — The tests keep working for version 2 and later.
- **Compatibility and migration** — None.
- **Risk if left** — Tests either fail or pass for the wrong reason, because version 1 becomes head.
- **Validation** — The WS-07 disposition table is complete. Each new test fails under its planted defect.

### G-12 · No direct way to an empty scratch database

- **Remediation** — The harness capability gains an empty-database constructor. Its rollback rejects targets below 1 before it touches the database. It still accepts no caller-selected source. Owner tests that need a synthetic later version build a validated source and use the owner's provider.
- **Where** — `internal/testutil/pgtest`, harness NLSpec REQ-810.
- **Rationale** — Tests migrate to 1 and roll back to reach an empty state, so each one depends on the baseline Down by accident.
- **Benefit** — The fixture says what it provides.
- **Compatibility and migration** — None outside tests.
- **Risk if left** — Each empty-state test depends on a destructive Down.
- **Validation** — Capability tests cover the constructor, foreign handles and rejected targets.

### G-13 · Generator cost on one large file

- **Remediation** — Attribute each constraint to its statement from the lexer's statement list. Remove the backward search through the file prefix.
- **Where** — `generate-catalog-projections.mjs` and the validator.
- **Rationale** — The search is quadratic in file size, and text position is a weak guess about the parent table.
- **Benefit** — Linear cost and exact attribution.
- **Compatibility and migration** — None.
- **Risk if left** — The wrong parent table is a silent result, because the search takes the nearest earlier table name. The time cost turned out to be small, 0.23 s against 0.02 s on one folded file.
- **Validation** — Equal output on the 65 files, and generation time recorded before and after the fold.

### G-14 · Stale positions in contracts, guides and comments

- **Remediation** — Move the current Recovery manifest example to v6.1. Rewrite links and comments that name a deleted file to name the durable object. Keep historical handoff records unchanged.
- **Where** — Contracts, READMEs, code comments and operator guidance.
- **Rationale** — A comment that names a migration number stops being true at the fold.
- **Benefit** — No active text points to a file that does not exist.
- **Compatibility and migration** — None. Backup format version 5 is a separate identifier and stays.
- **Risk if left** — Dead links and wrong recovery advice.
- **Validation** — A classified search for old lineage names, file names and version thresholds in active files.

### G-15 · Unmeasured operating cost

- **Remediation** — Measure both catalogs under equal conditions, including peak locks, WAL, elapsed time and template cost. Change no server setting to make the result fit.
- **Where** — Evidence in WS-01 and WS-09.
- **Rationale** — One transaction holds every object lock until commit. The default lock table may or may not hold them.
- **Benefit** — A known margin before the first deployment.
- **Compatibility and migration** — None expected. A failed limit returns to WS-06.
- **Risk if left** — A supported installation could fail at first start.
- **Validation** — The WS-09 measurement table has values, repetitions and a decision per row.

### G-16 · Unrehearsed reset

- **Remediation** — Preview each profile with the existing dry run, rehearse on an isolated synthetic installation and correct the operator guide. No live reset is performed.
- **Where** — `deploy/mvp`, the reset procedure and evidence.
- **Rationale** — The database is only part of the state. Object storage, backup roots and Recovery state must move with it.
- **Benefit** — A second operator can repeat the cutover.
- **Compatibility and migration** — Old deployments stay whole or are retired whole.
- **Risk if left** — A database-only reset leaves incompatible retained state, which admission refuses.
- **Validation** — The WS-10 exit criteria.

### Sequence, dependencies and phase gates

| Phase | Workstreams | Starts when | Main risk | Gate to continue |
| --- | --- | --- | --- | --- |
| A · Reference | WS-01 | Input hashes match section 3 | A cloned template mistaken for a migration run | A fresh v5.65 capture with provenance and timings |
| B · Rules | WS-02 | Phase A passed | Two owners state different behavior | One active rule per subject, adoption record written |
| C · Proof tools | WS-03, WS-04 | Phase B passed | A tool change hides a schema change | Zero drift on the unchanged 65 files, planted defects caught |
| D · Switch | WS-05, WS-06, WS-07 | Phase C passed | Runtime and SQL disagree about lineage | One change set in which source, runtime, tests and artifacts agree |
| E · Proof | WS-08, WS-09 | Phase D passed | A difference is approved by count, not by object | Every difference named, every fault case observed |
| F · Handoff | WS-10, WS-11 | Phase E passed | A gap in guidance or an unreviewed leftover | Rehearsal, evidence index and release decision recorded |

WS-05 and WS-07 are prepared first and land with WS-06, because the provider
and the embedded SQL must agree at every reviewable point. Each workstream
updates this tracker before the next one starts.

### Cross-cutting risks

| Risk | Control |
| --- | --- |
| `main` gains migration 66 during the work | Compare `db/migrations` with `main` before WS-06 and before landing. Fold a new version explicitly and repeat WS-01 for it. |
| Another session holds uncommitted edits to the same documents | Work in the isolated worktree. Landing is a separate step that needs the maintainer's word. |
| Regenerated expectations hide a loss | Freeze the reference first. Compare installed catalogs, not generated files. |
| A retired test removes coverage | Write the replacement and prove it with a planted defect before removing the original. |
| Shared host load distorts timing | Record load and repetitions. Compare matched trials only. |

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

- [x] **01.1** Record the source revision, worktree state, full ordered source audit, byte hashes, owner allocation, tool pins, provisioning identity, test selection and current Recovery position. Re-read applicable repository instructions and check for concurrent changes. Compare the local branch and the release target before integration.
- [x] **01.2** Preserve a reference checkout at the pinned revision. Use the normal harness to fresh-install v5 through 65 on a new database. Prove that the reference exercised migration execution rather than cloning an already migrated template. Record exact image digest, server facts, effective role, locale and provisioning digest.
- [x] **01.3** Save the semantic capture from `TestProductionDDLCatalogManifestParity_Integration`, plus the supplemental evidence in WS-04, the ledger, initialization facts, generated sqlc tree, ownership projection and non-sensitive role evidence. Take the empty-state snapshot before adding behavioral fixtures.
- [x] **01.4** Capture representative populated behavior, restore outcomes and cold/warm timing on the same host class to be used for v6. Use synthetic inputs. Record workload, parallelism, cache mode, run IDs and command exits.
- [x] **01.5** Preserve the comparison artifacts in the approved evidence location with their provenance and retention. Keep old executable SQL in source history only. No new build dependency on a historical worktree, personal file, Markdown document or retained run.

### Accepted reference, 2026-12-31

The reference is two fresh installations of v5.65 on separate PostgreSQL
clusters, made by the product runner. The harness capture is a clone. Its
file hash equals the retained `ws21-dm4` hash, lineage timestamp included, so
both came from one sealed template. It confirms the end state but never proved
a migration run. WS-04 moves the capture to a freshly migrated database.

| Fact | Value |
| --- | --- |
| Source revision | `459715b93`, with only this tracker changed in the worktree |
| Ordered digest of the 65 SQL file digests | `877615dab87e1495b1241ebcf1631f755c3ce1f2420db4f5a5c2d540f60f92c1` |
| `deploy/mvp/postgres-provision.sql` | `7c8613f321166d969b9ac417aa956b92432465d20dd84876d7d49ba8ea91cc61` |
| Image | `postgres:18.6@sha256:e3d24f6906d0760bf4da0dae872415391ededefad23fd471c47dc53b0ddf3c42` |
| Server | `180006`, checksums on, builtin `C.UTF-8`, effective role `cartulary_schema_owner` |
| Capture digest, both installations, without `applied_at` | `6e4d2aa77e6e6ebe2c802efffc15c21ce9a17058a33b5b7070356a5df4c7b198` |
| `pg_dump -s`, equal on both installations | `708195caa53400426c20e84356178fecada5d8edbdbb3755a4884d6e662a3cfb` |
| Difference from the harness clone | Lineage timestamp, and the administrator role name on two extensions and one type |
| Fresh apply, 7 trials on one server | 731 ms median, 704 to 792 ms |
| WAL | 10.23 MB median |
| Peak object locks | 530 of 6,400 slots |
| Second apply | 3.9 to 4.9 ms |

The evidence is in `.cartulary/rebaseline-v6/reference-v5.65/` of the
execution worktree, which Git ignores. It holds the captures, the schema dump,
83 source digests, the timing records and the probe source. The digests above
let a reviewer rebuild it from the source revision with no retained run. That
folder disappears with the worktree. Section 10 holds what a sign-off needs and
a script that repeats the comparison from the repository alone.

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

- [x] **02.1** Record the accepted lineage, exact current position, explicit Down refusal, permitted comparison exceptions and future change policy in the owner documents. Avoid embedding physical placement rules in the domain model.
- [x] **02.2** Preserve `cartulary.migration_history_evidence.v2` and `cartulary.migration_remediation_report.v1` wherever their wire meanings still fit. Keep evidence read-only with `rewrite_authorized=false`. Do not bump unrelated versioned artifacts by search-and-replace.
- [x] **02.3** Specify the migration and startup response to a cryptographically admitted historical database. Use boundary `prod_ddl_rebaseline_v6`, field `schema_migration_lineage`, reason `historical_migration_lineage` and the existing derived hint pattern shown below. Preserve any higher-priority incompatible-state refusal.
- [x] **02.4** Record an adoption and traceability review, including requirement IDs, affected machine owners, test rows, deliberately retired clauses and unresolved discrepancies.

> Destroy and recreate this database, then apply the Production DDL Rebaseline v6 catalog from version 1.

### Clauses and their proof

The record is the "Production DDL Rebaseline v6" row and paragraphs of
`docs/spec/J_adoption_records.md`. The maintainer directed one fresh baseline and
a reset, and adopted these clauses on 2026-12-31 with the answer "Adopt all ten".
The record quotes it. The clauses take effect for other work when the branch
lands.

| Requirement | What changed | Proof |
| --- | --- | --- |
| Core 01 §2.1A | Names v6 at version 1, one refusal for every earlier lineage, a refusing baseline Down, ownership independent of migration numbers | `integration.production_preflight_state_matrix`, `unit.fail_closed_source_and_remediation_contract`, generator self-tests of WS-03 |
| Core 01 REQ-01-661 | One transactional baseline of final definitions. No file count, no ancestry | `unit.production_ddl_recurrence`, `integration.production_ddl_recurrence`, WS-08 comparison |
| Core 01 REQ-01-322 | Rule for every stored Timeline tag binding, in place of the version 30 repair | `integration.production_ddl_recurrence` (final-state tag test), Recovery integrity rows |
| Core 01, AC-529 paragraph | Every row carries canonical facts, in place of the first-migration step | Column constraints compared in WS-08 |
| Core 02 after REQ-02-254 | Refers to Core 01 §2.1A for the refusal | Same rows as §2.1A |
| Core 04 AC-542 | Refusal at any version, no owner check of earlier data, Down that changes nothing | WS-07 Down test, WS-09 admission matrix |
| Core 01 §2.1A on upgrades, Core 04 AC-533 | An upgrade is a later increment on the current lineage. No Down/Up reconstruction of the baseline. | `TestLaterMigrationOnPopulatedBaseline_Integration`, `TestBaselineDownRefuses_Integration` |
| Testing Harness REQ-810, REQ-811 text, AC-094, AC-095, two table rows | A scratch database is empty or at the head. The owner's tests move it. No penultimate migration. | `unit.test_harness_scratch_database_issuance`, `integration.production_preflight_state_matrix` |
| Reporting 2.0.2, Report Composition 2.14.1 | No active text orders a deletion or names version 56 | WS-08 digest and export rows |

Row names are short for `module.database_migrations.<name>`.

**Retired on purpose** — the v4 equality sentence, the 29-file count, the
per-owner file rule, rollback through zero and its residue, the Timeline label
repair, and the bundle and Reporting preflight steps.

**Left unchanged on purpose** — Core 01 REQ-01-648 and REQ-01-575 already bind
a backup to an exact position. Core 04 REQ-04-153 and REQ-04-164 and AC-599
hold no lineage or size claim. Network Flow NF-REQ-209, NF-REQ-220 and
NF-AC-126 and Core 02 REQ-02-271 keep their words, because the new §2.1A rule
states how a duty at migration time is met. That avoids a Network Flow version
change while another session edits that document.

**Discrepancy recorded, not resolved** — Reporting REQ-RPT-039b still describes
releases recorded before its step, and the SQL still accepts their recipe form.
No v6 database can hold one. Section 6 of this plan keeps the accepted shapes,
so the removal is a follow-up for the Reporting owner (11.6).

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

- [x] **03.1** Inventory all consumers of `tools/database-migrations/owner-allocation.mjs` and `generate-catalog-projections.mjs`. Separate file ordering and source provenance from logical object resolution. Keep one allocation authority. Do not add a second list of filenames.
- [x] **03.2** Use the existing table owner contributions where authoritative, including the table identities represented by `contracts/recovery/fixtures/recovery-state-catalog.v3.json`. Check the dependency direction before reusing a generated input. Maintain explicit stable mappings for the 59 routines, three views and sequence. Include routine signatures for identity resolution and reject ambiguous names.
- [x] **03.3** Derive an index, trigger or constraint's owner from its own table. For FKs that is the referencing table. Preserve the distinct Workbook owner of preference tables physically introduced in version 3. Never infer ownership from section headings, a file number, the first sorted dependency or a name prefix.
- [x] **03.4** Resolve profiles from authoritative bindings and explicit exceptions. Model an explicit null separately from a missing decision. Reconcile the 36 observed table-child differences against their owners, including 20 allocated in 25, four in 31, ten in 54 and one each in 64 and 65. Keep the approved values under stable object keys. Use the numbers here only to locate prior declarations.
- [x] **03.5** Preserve source coverage and rejection semantics in `catalog-ddl-source.mjs` and `foreign-key-coverage.mjs`. Test comments, quoted bodies, dollar quotes, late FK creation, constraint-backed indexes, partial and expression indexes, and multiple logical owners in one file. Reject duplicate resolution, missing declarations, orphan overrides, unsupported key syntax and dangling dependencies.
- [x] **03.6** Add a metamorphic test that regroups equivalent synthetic DDL. Compare all logical fields while deliberately varying version and filename. Remove one binding and change one explicit null to prove that the test detects both defects.
- [x] **03.7** Regenerate against v5.65 before moving any SQL. Require identical ordered history hashes and zero logical manifest drift across all 2,088 entries. Explain any ordering or serialization changes. Preserve the three administrator-managed identities and Goose metadata separately. Review generation cost on a large input and avoid repeatedly scanning the whole SQL prefix if measured costs are excessive.

**Exit** — The unchanged v5 input still passes. A grouped synthetic input
produces the same logical ownership and profile metadata. No generator
needs migration numbers to decide which product owner an object belongs to.

### Result, 2026-12-31

| Question | Finding |
| --- | --- |
| Consumers | The generator and the drift validator were the only importers of the version map. No runtime, grant or query code reads owner or profile |
| Authority | `owner-allocation.mjs` names 63 standalone objects by owner and seven owner profiles. Tables come from the Recovery state catalog. It holds no version or filename |
| Parser | `catalog-objects.mjs` reads one statement at a time. It replaced two copies of a pattern scanner. A declaration it cannot read is an error |
| Drift on the unchanged 65 files | 2,092 entries in the same order, history manifest byte-identical. 59 fields differ, all `extension_profile_id`, exactly the G-04 set |
| Regrouping the real catalog | All 65 Up sections joined into one file give equal owner, profile, table and dependencies for all 2,088 objects |
| Generator time | 0.19 s before the fold, five runs |
| Planted manifest defects | Wrong routine owner, lost profile, added profile and missing view, all four caught |

**Change of plan** — G-03 first kept a second parser in the validator as an
independent check. The two scanners were copies of the same patterns, so they
would fail together. The installed-catalog test already compares every table,
view, sequence, routine, trigger, constraint and index in both directions.

**Reviewable state** — tree `8abe8b5ba2a4fe43775a1f564c462273ddea8812`, metadata only, with the 65
SQL files unchanged.

## 6. WS-04 · Build the comparison before the replacement

Use `internal/modules/database_migrations/catalog_capture_test.go` and
`rebaseline_manifest_integration_test.go` as the starting points. Extend the
existing test and evidence path. Never copy a dump into the application and
call it a baseline. Compare two independently provisioned endpoints through
a common semantic projection. A schema-only dump is useful human context.

- [x] **04.1** Freeze the reference before inspecting candidate output. If the existing capture needs extra fields, run the same test-only capture revision against each source. Prove that the reference SQL, runner, engine and provisioning inputs remain unchanged. Version the capture format and record both source identities.
- [x] **04.2** Collect the dimensions below using schema-qualified catalog queries. Preserve exact integers, including the bigint sequence maximum. Use stable qualified identities and ordered ACL sets. Preserve column, index-key, operator, argument, trigger and FK order wherever meaningful. Do not globally sort semantic lists.
- [x] **04.3** Capture facts omitted by the existing test, including database locale provider, role membership paths, schema and database ACLs, extension-object permissions, sequence state and the full Goose ledger. Record dropped attributes, constraint-to-index links and dependency edges. Test actual calls for routines whose string bodies do not expose all dependencies.
- [x] **04.4** Emit a deterministic comparison grouped by owner, kind and object, with added, missing, changed and approved rows. Include both values, a reason and a reviewer for every approved difference. Exclude secrets, customer data and volatile environment identifiers from shared evidence.
- [x] **04.5** Compare two independently created v5 endpoints first. Deliberately mutate disposable fixtures or copied comparison inputs one fact at a time. Detect a removed FK, lost predicate, reversed multi-column key, mismatched profile, missing execute revoke, altered trigger mode, unexpected seed, missing digest check and changed visible column order.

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

### Result, 2026-12-31

`catalog_state_test.go` holds the capture and the comparison. Its format is
`cartulary.test.postgres_catalog_state.v2`. It reads 24 dimensions, takes
0.29 s on the full schema, and gives each object one identity. It fails if two
objects share an identity. `integration.production_ddl_recurrence` now captures
a database that the runner has just migrated, not a template copy.

| Check | Result |
| --- | --- |
| Two v5.65 installations on separate clusters | One difference, the lineage timestamp |
| Harness installation against the probe installation | Lineage timestamp, and the administrator's role name on objects it owns |
| `pg_dump -s` against the WS-01 dump | Equal, apart from the random restrict token |
| 41 single defects planted on the real v5.65 schema | 41 reported at the expected object and field |
| 29 single defects on a small fixture, kept as `TestCatalogComparisonReportsEachPlantedDifference_Integration` | 29 reported |
| Reference capture, first installation | SHA-256 `b752391b55d864be00c250b46a59af4424a02289bf67200388e44fa33811dfbd` |

**Found by the new facts** — The old round-trip test ignored two effects of a
Down. Goose keeps counting ledger rows, and version 57's Down leaves the slot
of a dropped column. Both describe how a database got here. The comparison
keeps them in the dimensions `ledger` and `altered_columns`, and only a
round-trip check may leave these two out. The v5 to v6 comparison may not.

**Exceptions** — An approval names the dimension, object, field and both exact
values, with a category, a reason and a reviewer. An approval that matches
nothing is an error, and so is a difference without one. The approval file is
evidence for WS-08 and is not part of the repository.

**Reviewable state** — tree `ef23e2908707e820486d54ad78543423218160e7`.

## 7. WS-05 · Prepare lineage and runtime changes

- [x] **05.1** Update the canonical lineage and boundary in `internal/modules/database_migrations/migrations.go`. Preserve the derived hint in `migration_remediation.go`. Exercise `migration_state.go`, `schema_readiness.go`, `position.go`, `recovery_state.go` and `migrationevidence/`. Check the exact embedded source, source digest, position and report contracts across all readers.
- [x] **05.2** Keep `db/migrations/source.go` embedding only the canonical SQL. Retain `sourcecatalog` validation for contiguous positive five-digit names, immutable snapshots, marker order, supported directives and balanced statement blocks. Preserve typed failures, safe error details, redaction, existing runner identity and no caller-selected production source.
- [x] **05.3** Inspect both generator policy and Go structural tests for hard-coded v5 text, historical v1–v4 regexes, minimum 29, frozen maximums and implicit version-2 steps. Reject stale lineage strings in current DDL. Accept a one-entry source and later valid increments. The current history schema already permits one entry.
- [x] **05.4** Preserve `ApplyWithCryptoAdmission`, independent pools bound to the same target and role, initialization exclusion, provider locking, freshness rechecks, postconditions and final crypto identity commit. Preserve cancellation, unlock and bad-session retirement behavior. No production target-version or Down command.
- [x] **05.5** Update facade projections and error expectations in `internal/app/migrate` and `internal/app/server`, plus operator and Recovery consumers. Check exact bytes in `migrate_test.go` and `server_test.go`. Keep the server's schema gate before object-store setup, mutations, jobs, handlers and readiness.
- [x] **05.6** Audit `contracts/database-migrations/`, Recovery fixtures and all generated projections. `backup-integrity-manifest.v5.json` currently contains a v5 lineage example at migration 62. Explicitly classify the example as historical or update its position and dependent digests if current. Its format version 5 is independent of migration lineage 5.
- [x] **05.7** Prove that `internal/testutil/pgschema` computes a distinct schema hash for the new input. Review `pgcontract`, `pgservice`, `pgtest`, migration fixture policy, cache closures, template clones, package smoke and any hard-coded head expectations. Reuse neither a v5 database template nor prior results keyed only on the engine.

**Exit** — Both the one-file and synthetic multi-file scenarios have test
coverage. All active consumers identify the same proposed position. The
provider and SQL changes are ready for coordinated integration in WS-06.

### Result, 2026-12-31

| Task | What changed |
| --- | --- |
| 05.1, 05.5 | `migrations.go` names lineage `cartulary.prod_ddl_rebaseline.v6` and boundary `prod_ddl_rebaseline_v6`. The hint is still derived. `app.migrate`, the server and the package smoke print a report of a v5 database at 65 against target 1 byte for byte. Their reports are written by the tests. The refusal itself is proved by `TestCryptoAdmissionOfAdmittedDatabase_Integration`. |
| 05.2 | `source.go` and `sourcecatalog` are unchanged. |
| 05.3 | `catalog-policy.mjs` is the one text policy. The generator and the manifest validator both call it. The Go copy, `rebaseline_policy_test.go`, is gone, and its cases run in `migration_catalog_policy`. Every rule has a rejected example, including four that the Go table lacked. The two retired definer names are gone. |
| 05.3 | `schema_bootstrap_guard_test.go` is gone. It searched the SQL text for its own prerequisite check. The prerequisite test proves the behavior for `pgcrypto` as well as `citext`, in the runner and in the first migration itself. |
| 05.4 | `ApplyWithCryptoAdmission` lost only the owner hooks of D-06. Four hook files are gone. |
| 05.6 | Both fixtures that held a v5 position are current examples, so they now show v6 at version 1. No digest depends on them. |
| 05.7 | `pgschema.Hash` covers the runner identity, every file name and every byte, so v6 gets a new template and new results. |

**Checks** — Pass: seven unit rows of `module.database_migrations`
(`20261231T201311Z-p2531961`), `app.migrate.unit.migrate_facade_contract`
(`…p2531962`), `lint CHECK=backend-boundary` (`…p2531960`),
`lint CHECK=scripts` (`…p2531959`), `harness-contract SUITE=contract`
(`20261231T201127Z-p2484940`). Synthetic multi-file coverage lands in WS-07.

## 8. WS-06 · Build the single SQL migration

### Authoring order

- [x] **06.1** Confirm the source tree still matches WS-01. Reconcile any concurrent migration before deleting superseded inputs. Stage one reviewed `db/migrations/00001_initial_schema.sql` and remove exactly the 65 historical SQL files from the active path. Preserve the Go embed source and authored queries. Keep history available through Git.
- [x] **06.2** Write one transactional `-- +goose Up`. Check exact administrator prerequisites before the first application object. Establish default-deny grants and protect the ledger. Create `application_crypto_format` without inserting its identity. Create and seed the single v6 lineage row. Preserve the initialization protocol described in WS-09.
- [x] **06.3** Order helper functions before checks and expression indexes, sequences before defaults, parent keys before references and views after their inputs. For cycles, create both tables and then add named constraints in the same transaction. Add grants with grantable objects. Use `StatementBegin` and `StatementEnd` only where the Goose parser needs them.
- [x] **06.4** Keep one `-- +goose Down` that raises a stable, non-sensitive refusal without executing a destructive statement. Prove the scratch attempt fails and leaves v6.1 unchanged. Do not use a silent no-op that removes the ledger entry.
- [x] **06.5** Retain schema qualification, explicit FK actions, final validated checks, ordinary indexes, revocations and strict creation. Exclude extension or role installation, broad grants, permissive object creation, replacement DDL, cascade drops, concurrent indexing, disabled transactions, unvalidated constraints and historical repair locks.
- [x] **06.6** Regenerate through Make from the authored sources. Review `tools/migration_history_manifest.json`, `tools/schema_object_ownership_manifest.json`, `sqlc.yaml` consumers and `internal/gen/sql`. Preserve public types, query behavior and field order. Resolve every generated change at its owner. No manual edits to generated artifacts.

### Section review checklist

The headings below organize a single file. The version ranges locate the v5
sources. The figures count final object identities after consolidation.
Move prerequisites earlier when necessary without changing logical ownership.

| Review | Prior foundation | Suggested section | Tables | Objects | Dependency to prove |
| --- | --- | --- | ---: | ---: | --- |
| [x] S01 | 01–03 | Foundation, authentication and incidents | 16 | 150 | Crypto table, lineage, shared text helper, user identity and membership. |
| [x] S02 | 04–06 | Recovery, administration and jobs | 10 | 133 | Candidate register before published backup FK. Preserve both recovery singletons. |
| [x] S03 | 07–08 | Records and revision history | 7 | 77 | Record envelope, history order allocator, sequence default and ownership. |
| [x] S04 | 09–11 | Parties, timeline and entities | 16 | 228 | Record discriminators, claims, aliases and input-specific triggers. |
| [x] S05 | 12–15 | Indicators, assessments, links, tasks and decisions | 13 | 180 | Active keys, link views, tag checks and statement ordering. |
| [x] S06 | 16–18 | Artifacts, evidence and saved views | 13 | 193 | Confidence helpers, blob custody, existing uniqueness and scope. |
| [x] S07 | 19–20 | Imports and Network Flow | 18 | 296 | Jobs, revisions, indicators and committed source references. |
| [x] S08 | 21–22 | Grid and graph projections | 13 | 160 | Source record families, FQDN and rebuild classifications. |
| [x] S09 | 23–24 | Reporting and deck exports | 15 | 164 | Job and release scope, document digest, freeze and chunks. |
| [x] S10 | 25 | Incident bundles | 4 | 68 | Late constraints on earlier owners, global and composite job keys. |
| [x] S11 | 26 | Reference data | 30 | 300 | Deferred root and envelope edges, pin and lookup permissions. |
| [x] S12 | 27–29 | Extensions, audit and collaboration | 11 | 139 | Jobs, administrative audit and collaboration ordering. |
| | | **Total** | **166** | **2,088** | Reconcile each identity in WS-08. |

### Increment review

For versions 30–65, check the final installed objects, access rights and at
least one behavior probe. An increment may leave only a removed object, a
privilege change or an application invariant. The manifest's creation version
alone cannot account for these effects.

| Done | v5 | Apply in | Final effect and historical work to retire |
| --- | ---: | --- | --- |
| [x] | 30 | S05, S08 | Keep the security-invoker timeline tag view. Retire the temporary NFC routine, repair audit and grid backfill. |
| [x] | 31 | S07 | Preserve statement-level row admission, parent delete, key update and truncate guards, concurrency protection and the restore predicate. Omit the superseded per-row creator FK and index. |
| [x] | 32 | S11 | Keep the nine defined operation kinds. Reject the obsolete renewal value. |
| [x] | 33 | S11 | Keep the narrowed reference owners, lookup and pin ACLs, envelope-container index and open-operation predicate. Leave obsolete copies, counts and links absent. |
| [x] | 34 | S11 | Keep runtime DELETE denied on the nine retained reference tables. Verify Recovery separately. |
| [x] | 35 | S02 | Leave redundant verification digests and change-set measurement fields absent. |
| [x] | 36 | S07 | Store each import session's source metadata once. Preserve association keys. Omit repeated stream byte copies. |
| [x] | 37 | S07 | Use ordered 64 KiB session source chunks and the final source length checks. Omit the intermediate whole-source column. |
| [x] | 38 | S07 | Keep table-level direction inputs, compact row values, orientation checks and `unmapped_values`. Omit conversion scans, temporarily disabled triggers and old evidence columns. |
| [x] | 39 | S02 | Preserve the target-local marker singleton, portable journal, valid operations, grants and exclusions. |
| [x] | 40 | S02 | Create the candidate register with both ID constraints and append-only Recovery access. |
| [x] | 41 | S02 | Keep final verification-run columns without unused restored row and blob measurements. |
| [x] | 42 | S02 | Retain SELECT and INSERT only for Recovery on the operator journal. Omit historical candidate synthesis. |
| [x] | 43 | S02 | Keep the restrictive FK from published backup sets to registered candidates. |
| [x] | 44 | S04 | Keep Entity set-based expected, release and refresh helpers alongside surviving single-record calls, validation and rebuild paths. |
| [x] | 45 | S04 | Keep corresponding Party key claim functions, caller-specific execution rights and rebuild behavior. |
| [x] | 46 | S04 | Preserve separate insert/delete and input-sensitive update triggers with their always-enabled modes. Check case-only email edits. |
| [x] | 47 | S10 | Preserve the plain actor FK index. Omit the old time-based index, five unused payload columns and the obsolete manifest digest check. |
| [x] | 48 | S10 | Leave obsolete manifest-file state and unused attribution fields absent. Match effective runtime grants. |
| [x] | 49 | S10 | Preserve intent-supplied bundle IDs, nonempty archive checks, capabilities, sections, unique storage reference and job-kind-specific payload rules. |
| [x] | 50 | S09 | Keep the single-copy principle. The version and preview tables modified here are subsequently removed. |
| [x] | 51 | S09 | Apply only surviving keys, ACLs and invariants after the later deck cutover. Do not recreate version or preview pins. |
| [x] | 52 | S09 | Use the final deck representation and index set after 54. Omit intermediate draft and obsolete binding shapes. |
| [x] | 53 | S09 | Preserve release-file chunks, ordinals, bounds and external storage. Omit inline-file conversion. |
| [x] | 54 | S09 | Keep generated reporting independent from deck composition. Preserve surviving recipe and manifest acceptance rules. Omit previews, retained versions, release bindings, obsolete jobs and cleanup DML. |
| [x] | 55 | S09 | Keep export jobs, frozen document bytes, exports and ordered PDF chunks with final ACLs and cascade behavior. |
| [x] | 56 | S09 | Keep the current deck document contract. No old decks exist on fresh install. Omit deletion of rows, exports and route receipts. |
| [x] | 57 | S08 | Include nullable `host_grid_projection.fqdn`. Test normal refresh without a historical backfill. |
| [x] | 58 | S05 | Keep the final normalized tag constraint and active uniqueness. Omit the temporary tag-only function superseded by 64. |
| [x] | 59 | S05 | Deny runtime physical deletion of links and tags. Verify tombstone updates still work. |
| [x] | 60 | S01 | Preserve membership-created preference objects. Do not insert synthetic memberships or preferences into an empty database. |
| [x] | 61 | S05 | Deny runtime physical deletion of assessments. Preserve authorized updates. |
| [x] | 62 | S04–S06 | Keep exact constraint-backed record identity coverage. Do not recreate the nine redundant indexes. |
| [x] | 63 | Across owners | Keep surviving longer B-tree prefixes. Confirm all ten redundant shorter indexes remain absent. |
| [x] | 64 | S01, S04, S05 | Keep shared Unicode folding, distinct email and alias rules, tag validation, partial predicates and lookup indexes. Retire historical collision scans and old column conversions. |
| [x] | 65 | S09 | Preserve `report_compositions_document_digest_ck` by exact name and predicate. Update either document bytes or digest alone and require a check violation. |

**Exit** — All 65 inputs are accounted for. A clean SQL source audit sees one
canonical file. The end-state comparison and tests can run without any v5
SQL in the candidate checkout.

### Result, 2026-12-31

`db/migrations/00001_initial_schema.sql` has 7,050 lines and 12 sections. It
replaces 65 files. The draft came from a scratch program that applied all 65
Up sections to one model, stopped on any statement it did not know, and wrote
the end state. The program is not part of the repository. The SQL was then read
section by section, and its comments were rewritten as reasons that hold today.

| Fact | Result |
| --- | --- |
| Statements of versions 30–65 that left nothing behind | 33 historical statements: locks, audits, repairs, backfills, deletions, and one trigger switched off and on. All are omitted. |
| Foreign keys | 336 stand inside their table. Two close real cycles in Reference data and follow it. |
| Order | No foreign key points to a later section. |
| Objects | 166 tables and 2,088 objects. Each section matches the table above. The constraint trigger `entities_assert_entity_envelope_update` stands in S04 and guards `records` of S03. |
| Generated SQL code | `internal/gen/sql` is byte-identical. |
| Ownership manifest | Every logical field is equal to v5.65. |
| Seeds | One lineage row and the two Recovery singletons |
| Down | Fails with `schema_baseline_down_refused`, SQLSTATE `0A000` |
| First comparison with v5.65 | 85 differences, all expected: 64 ledger rows, 16 tables without column history, the lineage row, and the constraint of D-10 in two dimensions (removed and added). WS-08 closes them. |

**Lock budget** — One transaction now holds 2,611 locks at its peak, against
about 530 for the largest v5 step. A default server has 6,400 nominal slots.
Six full installations at the same time on one default server all succeeded, so
no server setting changes. WS-09 records the cost.

**Known failure at this point** — `migration-drift` fails in
`TestSchemaBootstrap_Integration`, because its fixture still rolls version 1
back to zero (`20261231T201311Z-p2531958`). WS-07 replaces the fixture.

**Reviewable state** — tree `86772ff7add6852b5f948befc4fe1cbfb7281558`.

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

- [x] **07.1** Locate all hard-coded source lengths, position constants, filename scans, schema hashes, checkpoint fixtures and versioned assumptions beyond the table. Include `tools/test_families`, `contracts/verification`, fixture policies, retained change inventories, smoke and generated inputs.
- [x] **07.2** Keep no-op apply, concurrency, invalid history, missing prerequisites, cleanup ownership, FK coverage, source association, bootstrap and reference-pack bounds coverage. Do not relax a test merely because its old starting version disappeared.
- [x] **07.3** Update authored selectors, owners, suite membership and verification contracts. Record intentional row retirements through the existing routing process. Ensure package-local guards and affected harness tests run. Exercise the negative controls before accepting new expected outputs.
- [x] **07.4** Add a disposable synthetic forward change on populated baseline-shaped test data. Verify ordered apply, failed step isolation, retry under the appropriate contract, ledger integrity and reader compatibility. Do not ship a dummy migration 2. Require populated upgrade coverage when the first real increment is authored.

### Disposition of each test, 2026-12-31

Row names omit the owner prefix. The verification IDs `behavior_contract` and
`migration_mechanics` belong to `module.database_migrations` unless a row names
another owner. Every row below passes.

| Original test | Durable invariant | Replacement or reason for retirement | Row and verification |
| --- | --- | --- | --- |
| `TestProductionDDLCatalogStructuralPolicy`, its negative cases and `…SQLStandardRoutineGrantBoundary` | Authored DDL follows the SQL policy | Retired. They were a second copy of the generator's policy. The policy module runs in generation and drift, so `check` still applies it to the authored SQL. Its self-test covers every code (WS-05) and moved from `check` to `ci`, where the self-tests of the other generators run. | `harness-contract SUITE=contract` |
| `TestSchemaBootstrapMigrationGuard` | The first migration refuses missing, wrong or misplaced extensions | Retired. It searched one deleted file for text. The prerequisite test runs six real failures, for both extensions, against the runner and against the first migration alone. | `integration.production_ddl_recurrence`, both IDs |
| `TestIncidentMembershipBaseline_Integration` | A membership keeps its version history, and versions stay safe integers | The Incidents owner's version-history test now tries both violations and keeps the check of the member list index. The old test read constraint and index definitions. | `module.incidents.store.membership_version_history_survives_deletion_rol_04ee9f151d`, `behavior_contract` of Incidents |
| `TestTimelineTagLabelRepair_Integration` and `TestLinksTagKeyRepair_Integration` | One label has one key. Restored labels are canonical, deleted ones included. | `TestInstalledTextKeys_Integration` and `TestInstalledTimelineTagLabels_Integration`. The repair steps themselves have no subject any more. | `integration.production_ddl_recurrence`, both IDs |
| `TestMemberPreferenceObjectBackfill_Integration` | Each member has one preference object, and it is never overwritten | Retired. Existing Incidents tests prove creation, retention over removal and return, and rollback when the write fails. | `module.incidents.store.managed_service_assertions_for_store_create_inci_a391a222d4`, `behavior_contract` of Incidents |
| `TestComparisonKeyAudit_Integration` | Which two addresses, aliases or labels are one | `TestInstalledTextKeys_Integration` covers insert, delete and reactivation. The Entities owner keeps its alias test. | `integration.production_ddl_recurrence`, both IDs |
| `TestHistoricalProductionDDLRollbackThroughZeroResidue_Integration` | What a rollback to zero leaves | `TestBaselineDownRefuses_Integration`. The requirement changed with G-02. | `integration.production_ddl_recurrence`, both IDs |
| `TestCatalogRollbackAndForwardTraversal_Integration` | A Down restores the schema that its Up found | Kept. It runs every version after the first, and two synthetic ones. | `integration.production_preflight_state_matrix`, `behavior_contract` |
| `TestScratchRollbackPreservesCompletedSteps_Integration` | Each rollback step commits alone | Kept on synthetic versions, for a failing and for a refusing Down | Same row |
| Readiness, remediation and position tests | Behind, ahead, invalid and foreign histories | Kept. They use a three-step synthetic history of the current lineage. Every refusal of a lineage, v1 to v5 and unmarked, has a migration pending and compares the whole catalog and ledger before and after. | `integration.schema_readiness_matrix`, `integration.production_preflight_state_matrix`, `behavior_contract` |
| `TestMigrationDatabaseTargetedOperationValidation` and the cleanup, quarantine and policy contracts | Only the harness issues a scratch database | `TestMigrationDatabaseIssuance`. The capability issues an empty database or one at the head. Its version-targeted operations are gone (D-11). | `unit.test_harness_scratch_database_issuance`, both IDs |
| New | The migrate path on an admitted database of an earlier lineage, and on one with a migration pending | `TestCryptoAdmissionOfAdmittedDatabase_Integration` | `integration.cryptographic_state_admission`, `behavior_contract` |
| New | A later migration on a database with data | `TestLaterMigrationOnPopulatedBaseline_Integration` | `integration.production_ddl_recurrence`, both IDs |

### Result, 2026-12-31

- **A later version.** The synthetic version 2 changes `users` while it holds rows, and version 3 fails on one of them. The failed step leaves nothing, version 2 stays, and the lock is free. The current release then reports the database as ahead, and the later one reports it as behind. After the row is corrected the same command completes, and a repeat changes no ledger row.
- **Fixtures outside the owner.** Four fixtures assumed a version before the head: the evidence capture test, the Recovery target at another position, the Recovery selection test and the reference-pack admission fixture. Each now works for any number of versions. The Recovery target stands one version past the head.
- **Boundary policy.** The rule that only the Incidents owner inserts a membership lost its exception for the deleted backfill test.
- **Negative controls.** Nine defects were planted in the baseline, in four runs. The intended test failed for each: a Down that succeeds, an address index without `COLLATE "C"`, a label view without deleted tags, a label view without the record type, a removed history key, a relaxed version check, an alias index without its predicate, a tag index without its predicate and a relaxed key check. The file was restored and its hash checked.

| Check | Result |
| --- | --- |
| `generate`, `source-check` generated and catalog, `lint` go and backend-boundary | Pass, `20261231T202815Z` and `20261231T202834Z` |
| `source-check` schema and migration-input, `lint CHECK=scripts`, `migration-drift`, `harness-contract SUITE=contract` | Pass, `20261231T202618Z` |
| Eight integration rows and eight unit rows of the owner | Pass, `20261231T202157Z-p2574870`, `20261231T201955Z-p2566323` and `…p2566324` |
| Recovery process and selection rows | Pass, `20261231T202157Z-p2574869` |
| `app.operator` and `app.server` admission rows | Pass, `20261231T202157Z-p2574871` and `…p2574872` |
| Everything in `check` that the change affects | Pass, 296 units with 1,132 rows, `20261231T202858Z-p2683292` |

The last selection is wide for one reason. Every PostgreSQL test installs this
schema, and four fixtures outside the owner had already turned out to depend on
the old history.

**Reviewable state** — tree `e6ae60d28fadbe2d8c9fb45ede6330a632810503`.

**Exit** — Every removed assertion has a traceable disposition. No passing
test relies on version 1 being behind, a silent Down or an obsolete schema.

## 10. WS-08 · Prove semantic and security equivalence

Run the reference and candidate under equivalent provisioned roles and engine
facts, using independent databases. Compare each WS-04 dimension, then run the
behavior probes under the correct purpose identities. Inspect the actual
constraint, SQLSTATE and data outcome wherever available.

- [x] **08.1 · Platform.** Require `server_version_num=180006`, checksums on, UTF-8, builtin `C.UTF-8`, LZ4-capable build, verified TLS client certificates and administrator-provisioned `pgcrypto` 1.3 and `citext` 1.6 in `public`. Test missing, wrong-version and wrong-schema prerequisites, contamination and denied DDL. Keep provisioning separate from migrations.
- [x] **08.2 · Installed identities.** Reconcile the 2,088-object set and 1,223 additional nullability entries. Check all constraints validated and enforced, all indexes ready and valid, all triggers enabled as intended and all default privileges. Enforce exact logical owner, profile, Recovery, dependency and access metadata.
- [x] **08.3 · Indexes and scope.** Independently derive ordered FK coverage from `pg_constraint` and `pg_index`. Require non-partial valid ready B-trees with matching plain leading key attributes. Exclude INCLUDE columns and expressions from the required prefix. Test wrong order and partial alternatives. Keep both null-safe unique cases, `record_links_active_identity_idx` and `rp_versions_uq1`. Preserve the GIN history lookup. Check the 19 removals explicitly.
- [x] **08.4 · Relational behavior.** Reject cross-incident writes, type-discriminator mismatch, duplicate active links with null field keys and dangling bundle jobs when the nullable composite key is bypassed. Verify global job references, correct cascades and restrictive candidate deletion. Exercise deferred failures at commit and verify the rejected transaction leaves no rows.
- [x] **08.5 · Comparison contracts.** Preserve `users.email` as text with `lower(email COLLATE "C")`. Keep the exact `cartulary_text_fold_key_v1` normalization and Unicode translation, active alias uniqueness and lookup, and normalized tag check. Test ASCII case, non-ASCII distinctions, NFC equivalents, full folding, tombstones and reactivation against application vectors. Retain `citext` for `identities.email` and `identity_grid_projection.email`.
- [x] **08.6 · Generated and stored values.** Spell out `STORED` for `indicator_active_identities.dedupe_sha256`, `reference_pack_attempt_members.validation_summary_id` and `reference_pack_lookup_keys.lookup_sha256`. Compare all eight external-storage settings. Preserve `record_revisions_revision_id_seq` and its defaults, dependencies and privileges. Do not restore compression flags belonging to columns removed in 38.
- [x] **08.7 · Domain writes.** Exercise bulk Network Flow insert and parent update/delete/truncate with contention, restore validation, Entity and Party set refresh, indicator claims, immutable evidence, custody, preference creation, timeline tags, FQDN and projection rebuild. Test exact 64 KiB, multi-chunk and final partial chunk paths for import, release and PDF payloads.
- [x] **08.8 · Deck digest.** Preserve `document_sha256 = encode(sha256(document_bytes), 'hex'::text)`. Confirm an accepted pair, valid-looking digest for different bytes, changed bytes alone and changed digest alone. The bad pair must fail with `23514` and the exact constraint name consumed by `internal/modules/reportcomposition/store_mutations.go`. Confirm normal save, export and replay.
- [x] **08.9 · Effective privileges.** Test fresh and recycled logins for `session_user` and `current_user`. Check memberships, database and schema grants, extension and type privileges, routine paths, ledger and sequence restrictions. Verify runtime cannot assume Recovery, create objects, bypass triggers or mutate protected tables. Test denied public execution and actual allowed calls for all definer classes. Prove append-only journal and candidate behavior.
- [x] **08.10 · Difference review.** Attach the machine-readable object diff, ACL diff, sqlc diff, raw capture identities, behavioral results and exception signoff. Do not accept regenerated expectations alone as evidence.

### Result, 2026-12-31

Both schemas were installed by the product runner on two clusters of the same
pinned image, with the same provisioning. The captures were compared object by
object. Then one script ran the same statements on both and the outputs were
compared.

| Comparison | Result |
| --- | --- |
| Catalog capture, all dimensions of WS-04 | 85 differences, each with its own exact entry, none open |
| Behavior probe, 35 results | Equal |
| Privilege probe, 28 results | Equal |
| Installed index names | 603 and 603, equal |
| `sqlc` output in `internal/gen/sql` | Byte-identical |
| Planted defects on the new schema | 41 of 41 reported |
| An approval that differs from the fact in one value | Refused, exit 3 |

**The 85 reviewed differences.**

| Entries | Object | Old value | New value | Reason |
| --- | --- | --- | --- | --- |
| 64 | Ledger rows of versions 2–65 | Present | Absent | One file replaces 65 |
| 16 | Column history of the 16 tables below | Dropped positions or stored defaults | None | A table created in its final form has no such history. Live columns keep their order. |
| 4 | Constraint of D-10 and its dependency | `network_flow_rows_unmapped_raw_not_null` | `network_flow_rows_unmapped_values_not_null` | PostgreSQL's own name for the constraint. Column, definition, validation and enforcement are equal. |
| 1 | Lineage row | v5, `PostgreSQL 18.6 consolidated owner catalog.` | v6, `PostgreSQL 18.6 initial schema.` | The recorded lineage |

The 16 tables are `import_session_sources`, `import_source_streams`,
`incident_bundle_exports`, `incident_bundle_imported_actors`,
`incident_bundle_job_payloads`, `network_flow_rows`, `network_flow_tables`,
`reference_pack_current_set`, `reference_pack_index_generations`,
`reference_pack_indexes`, `reference_pack_objects`, `reference_pack_sets`,
`report_compositions`, `reporting_releases`, `reporting_render_bundle_files` and
`restore_verification_runs`. `network_flow_tables` had stored defaults, and the
others had dropped columns.

The implementing session reviewed each entry. The maintainer accepted the 85
differences on 2026-12-31 (section 14).

**Repeat the comparison.** This script needs Docker and this repository, and no
retained file. It loads both catalogs with `psql` and compares them with
`pg_dump`, so it shares no code with the capture above. Run it with `bash` from
the repository root. It prints two differences, the constraint of D-10 and the
lineage row. `pg_dump` shows no dropped column and no ledger step here.

```sh
image=docker.io/library/postgres:18.6@sha256:e3d24f6906d0760bf4da0dae872415391ededefad23fd471c47dc53b0ddf3c42
work=$(mktemp -d)
git archive 459715b93 db/migrations | tar -x -C "$work"
install() { # install <name> <migration files...>
  name=$1; shift
  docker run -d --rm --name "compare-$name" --tmpfs /var/lib/postgresql \
    -e POSTGRES_HOST_AUTH_METHOD=trust -e POSTGRES_DB=cartulary \
    -e POSTGRES_INITDB_ARGS='--data-checksums --locale-provider=builtin --locale=C.UTF-8' "$image" >/dev/null
  sql() { docker exec -i "compare-$name" "$@" -h 127.0.0.1 -U postgres -d cartulary; }
  until sql pg_isready -q; do sleep 0.3; done
  sql psql -Xq < deploy/mvp/postgres-provision.sql >/dev/null 2>&1
  { echo 'SET ROLE cartulary_schema_owner; CREATE TABLE public.goose_db_version (id integer);'
    for file in "$@"; do echo 'BEGIN;'; sed '/^-- +goose Down/,$d' "$file"; echo 'COMMIT;'; done
  } | sql psql -Xq -v ON_ERROR_STOP=1 >/dev/null
  sql pg_dump --schema-only | grep -Ev '^.(un)?restrict ' > "$work/$name.sql"
  sql pg_dump --data-only --inserts 2>/dev/null | grep -Ev '^.(un)?restrict ' > "$work/$name.data"
  docker rm -f "compare-$name" >/dev/null
}
install old "$work"/db/migrations/*.sql
install new db/migrations/00001_initial_schema.sql
diff "$work/old.sql" "$work/new.sql"; diff "$work/old.data" "$work/new.data"
```

**Installed facts.** All 2,401 constraints are validated and enforced, and all
603 indexes are valid and ready. Each of the 338 foreign keys has a plain,
complete B-tree whose leading keys match it in order. The two null-safe unique
keys, three `STORED` columns and eight external-storage columns are the named
ones. 32 index names that the old files dropped are absent, among them the 19 of
versions 62 and 63. No routine is executable by `PUBLIC`, 14 are definers, and
every routine fixes its search path.

| Task | Evidence |
| --- | --- |
| 08.1 | `TestProductionDDLExtensionPrerequisiteMatrix_Integration` for both extensions, the contaminated-target test and the `platform.postgres` admission rows |
| 08.2, 08.3 | Capture, catalog queries, `TestProductionDDLCatalogManifestParity_Integration`, `TestForeignKeyCoverageUsesInstalledIndexKeys_Integration` |
| 08.4 | Behavior probe: a link to another incident, a link to itself, a duplicate link with a null field key, a Host row on an event record, a bundle payload whose job does not exist |
| 08.5 | Behavior probe: ASCII and non-ASCII address case, fold vectors, and a digest over the fold of planes 0 and 1. `TestInstalledTextKeys_Integration` compares the fold with the Go one. |
| 08.6 | Capture and catalog queries. A write to a generated column fails with `428C9`. |
| 08.7 | Owner rows for Network Flow, Entities, Parties, Indicators, Evidence, Imports, Reporting, Report Composition, Links, Incidents and Projections. Chunk sizes 0, 1, 65,536 and 65,537 in the probe. |
| 08.8 | Behavior probe: the pair is accepted, and a digest of other bytes, changed bytes alone and a changed digest alone each fail with `23514` and `report_compositions_document_digest_ck`. `TestCompositionSaveVerifiesPersistedDocument_Integration`. |
| 08.9 | Privilege probe: every table statement as each purpose login agrees with the grant, for 167 tables. Runtime cannot create objects, assume a role, bypass a trigger or write the ledger. Recovery cannot either, except for the trigger bypass that Core 04 §12.3.1A grants it. A role without grants reaches nothing. |
| 08.10 | `.cartulary/rebaseline-v6/v6.1-review/` holds the captures, approvals, scripts and outputs |

Owner rows ran in `20261231T202858Z-p2683292`.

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

- [x] **09.1** Record every case with its starting ledger and identity facts, operation, expected diagnostic, observed side effects, post-state and applicable retry rule. Verify startup stops before bucket creation, server bootstrap, workers and request handling on refusal.
- [x] **09.2** After a successful fresh initialization and before domain fixtures, expect exactly four populated application tables. Check `schema_migration_lineage` once, `recovery_target_state` initialized at revision 1, `recovery_target_marker` as an empty marker singleton and `application_crypto_format` as the single admitted `cartulary.application_crypto_format.v1` identity. Distinguish SQL-only capture from completed application admission.
- [x] **09.3** Back up populated synthetic v6.1 data and restore through the supported Recovery path to a matching fresh v6.1 position. Compare all required units, codec and catalog digests, extension proofs, object bytes, revision order and allocator monotonicity. Preserve installation-local state, exclude security and transient state, rebuild derivations and verify readiness.
- [x] **09.4** Inject invalid links after bypass loading, claim mismatches, bad history ordering and malformed required bytes. Confirm owner validation scans and publication refusal. Exercise Network Flow parent ownership and extension/profile validators. Re-enabling triggers or seeing valid constraint flags alone does not prove restored rows.
- [x] **09.5** Exercise a v5.65 backup against v6.1, v5.1 against v6.1 and same-lineage different positions. Prove rejection without target publication. Use synthetic authenticated evidence through existing fixture helpers. No prior migration SQL in the v6 runtime or tests.
- [x] **09.6** Prove a cold v6 installation, fresh template generation, subsequent clone and no-op startup. Compare the old and new schema keys and ensure the previous template cannot be selected. Verify one isolated run at the supported parallel fixture load. Preserve service cleanup and retained-secret checks.

### Measurement record

Run matched trials with the same pinned engine, provisioning, fixture sizes,
host capacity and cache policy. Record repetitions, central value, range and
outliers. Compare fresh application separately from cached startup and cloning.
Measure the transaction's resource use before changing PostgreSQL settings.

| Measurement | v5.65 | v6.1 | Decision and evidence |
| --- | --- | --- | --- |
| Empty database through full admission, elapsed time | 868 ms, 802 to 971 | 612 ms, 547 to 694 | Seven installations each, in turn, through the product runner. About 30% faster. No budget depends on it. |
| DDL transaction duration, peak object locks and lock waits | 530 locks, 65 transactions | 2,612 locks, one transaction of about the time above | No lock wait: the target is empty. The peak is 41% of the 6,400 slots of an unchanged server. Six installations at once on one server passed. |
| WAL generated on an isolated target and peak resource use | 10.23 MB | 9.25 MB | Server memory after all probes: 180 and 250 MiB. No setting changes. |
| Source validation, manifest generation and sqlc time | 3 ms, sqlc 1,041 ms | 1 ms, sqlc 1,024 ms | Median of 7 and of 3. The generated Go is identical. |
| Test-template creation and warm clone | Clone 135 ms, 20.4 MB | Clone 132 ms, 20.0 MB | Median of nine clones each on one server. The first trials put the two on separate servers and showed 136 and 169 ms, which was the server and not the schema. |
| Second apply and warm startup | 5 ms | 5 ms | Median of 7. The second start of the rehearsal applies nothing. |
| Concurrent fixture setup, failures and cleanup | Not measured | 296 units at a load average of 25 to 40 | No failure. Cleanup and the scan for retained secrets pass. |
| Representative import, report export and populated restore | 7,420, 56,860 and 1,650 ms | 7,710, 57,040 and 1,530 ms | Twelve matched rows, all within about 10% in both directions, with another session on the host both times. No regression. |

- [x] **09.7** Reconcile results with current repository budgets. Check shared lock capacity, failure cleanup, statement duration and fixture contention. Capture the failure and isolate its cause if one transaction exceeds a supported envelope. Do not silently split the migration, raise global limits, relax budgets or claim a speedup without measurements.

### Result, 2026-12-31

**Admission and interruption.** The post-state is what the test or probe read
back. Rows belong to `module.database_migrations.integration` unless named.

| Case | Diagnostic and post-state | Proof |
| --- | --- | --- |
| Pristine target | Version 1, one lineage, one identity | `cryptographic_state_admission`, `app.migrate.integration.fresh_state_admission` |
| Second apply | No change. Ledger, lineage and files hash equal. | Same rows, and the rehearsal of WS-10 |
| Two initializers | Both succeed, one identity, with a work pool of one connection | `cryptographic_state_admission`, `concurrent_apply_locking` |
| Cancelled before any write | Nothing written, and a new attempt succeeds | `cryptographic_state_admission` |
| Baseline fails, first or last statement | Only an empty ledger stays. A retry is refused with `cryptographic_state_incompatible`, and the lock is free. | `cryptographic_state_admission`. The case after the whole schema is new. |
| Session or process killed midway | The same: 0 application objects of an attempt that held more than 1,000 locks | Two probes, one ended the backend, one killed the shipped binary |
| Storage check fails after the DDL, or the admission session is lost | No identity. A retry is refused. | `cryptographic_state_admission` |
| Identity missing or foreign with retained state | Refused before any write | `cryptographic_state_admission`, `app.migrate.integration.fresh_state_admission` |
| Earlier lineage, also at version 65 | `historical_migration_lineage`, nothing written | `cryptographic_state_admission` on the path of the migrate command, `production_preflight_state_matrix` for every earlier name, and the rehearsal against a real v5.65 database |
| Behind, ahead, invalid, contradictory | Their own codes, nothing written | `schema_readiness_matrix`, `production_preflight_state_matrix` |
| Baseline Down | `schema_baseline_down_refused`, version 1 stays | `production_ddl_recurrence` |
| Unlock or cleanup fails | The first error is kept, and the unlock has its own time limit | `module.database_migrations.unit.provider_source_and_safe_error_isolation` |
| Startup on a refused schema | Stops before object store, bootstrap, jobs, sockets and handlers | `app.server` unit rows, and the rehearsal |

**The new negative control.** The baseline now also fails after all of its
statements. A planted `COMMIT` before the failing statement made exactly that
case fail.

**After initialization** the four populated application tables are
`schema_migration_lineage`, `recovery_target_state` at revision 1,
`recovery_target_marker` and `application_crypto_format`. The SQL alone fills
the first three.

**Recovery.**

| Task | Rows of `module.recovery` |
| --- | --- |
| 09.3 | `process.canonical_operator_process_evidence_maps_the_imp_9808fdd4e9`, `process.portable_source_loss_restore`, `integration.structural_restore_completes_with_independent_co_1bd8029ccb`, `browser.ir_restored_investigation`, and the Network Flow and Report Composition restore rows |
| 09.4 | `integration.reset_preserves_crypto_format_identity`: references bypassed while loading, history order, tag labels, Network Flow parents and inactive metadata. `integration.selected_backup_restore_fails_before_readiness_w_3a6ccb7d7a`: malformed keys and extension evidence. |
| 09.5 | `integration.a_retained_backup_set_at_another_migration_posit_5551565132` and `unit.a_restore_target_at_another_migration_position_t_c6db6b1355`: earlier, later and foreign position. The foreign one has the version of the release, so the lineage alone decides, as for v5.1 against v6.1. |

**Fixtures.** The schema key changed from `66beaea20105…` to `deb74f4b7690…`,
so no old template can be selected.

**Coverage.** Every affected row outside the browser group passes: 1,259 rows
in 34 runs, `20261231T202858Z-p2683292` for `check`, 31 runs from
`20261231T204907Z-p2902658` to `20261231T205503Z-p3019500` for the rows that
only `ci` selects, and two of `20261231T205733Z`. Of the 31 affected browser
cohorts, seven rows on four full paths ran and pass: restored investigation,
import with Network Flow, report building and history editing
(`20261231T205733Z-p3092647`, `20261231T205926Z-p3150575`, `…576`, `…578`). No
cohort ran in full here. The audit ran all 31 in full (section 14).

**09.7** No budget, server setting or migration split changed.

**Reviewable state** — tree `bfb46d924acb08395b85115ec629c31d4b1f832b`.

**Exit** — Admission and recovery pass under positive and negative conditions.
No unexplained operational regression or unsupported resource change remains.

## 12. WS-10 · Rehearse pre-production reset and cutover

Use isolated synthetic installations for rehearsal. An acceptable reset policy
does not identify the target of a destructive command. Keep the chosen Compose
project, profile, cluster and dependent storage explicit. The new line contains
no conversion mechanism.

### Before the maintenance window

- [x] **10.1** Inventory every environment, deployment revision, database identifier, object-store binding, backup root, external state directory, service account, test template and operator runbook. Record ownership and disposable scope. Never record credentials or incident contents.
- [x] **10.2** Prefer a separately provisioned empty target with fresh compatible external bindings. For reuse of a dev or MVP stack inspect `tools/harness/readiness/postgres-baseline-reset.sh` and the exact Compose configuration. Review current and retired volume keys. An apparently database-only reset can still leave incompatible external state.
- [x] **10.3** Preview only the selected profile with the appropriate command below. Verify every reported project, volume and service. Stop on an ambiguous label, unexpected retired volume, unrelated binding or shared environment. The executable reset has its own destructive confirmation gate. Keep that gate intact.

```sh
CARTULARY_CLEANUP_DRY_RUN=1 POSTGRES_BASELINE_PROFILE=dev make postgres-baseline-reset
CARTULARY_CLEANUP_DRY_RUN=1 POSTGRES_BASELINE_PROFILE=mvp make postgres-baseline-reset
```

- [ ] **10.4** Record the release artifact hashes, reset owner, maintenance window, hold point before service exposure and recovery choice for failures. Notify affected operators through the normal release process. Mark old backups as matching-release only. Do not delete unrelated data or backup roots.

### Execution and failure handling

- [x] **10.5** Quiesce application writers, workers, scheduled jobs and old migrators. Check active sessions and outstanding work. Keep old and new releases isolated. Use the supported operator workflow on the approved target only. No raw ledger edits or blanket volume removal.
- [x] **10.6** Verify exact engine and prerequisite facts. The reset wrapper already invokes the selected profile's initialization path. Inspect its result before any additional action. Confirm the canonical v6.1 position, compatible identity, fresh seeds and no unexpected retained content. Record one controlled no-op reapply.
- [x] **10.7** Exercise authentication, incident and member creation, workbook state, record history, import and Network Flow visibility, evidence, report and deck export, job processing, and matching-position Recovery on an isolated rehearsal copy. Verify service restarts and permissions with the deployed binaries.
- [x] **10.8** If failure occurs before opening writes, hold service traffic. Recreate the failed disposable target with corrected inputs. Return to a retained prior deployment only as a whole with its own database and external bindings. If destroyed, that deployment is unavailable. After new writes, stop and preserve evidence before remediation. Never point the old binary at v6 or restore a v5 backup into v6.
- [x] **10.9** Record rehearsal results per supported profile. Separate build readiness, deployment approval and actual deployment status. Retire only explicitly in-scope old resources after acceptance. No inactive v5 runner ships with the release.

### Result, 2026-12-31

No environment is deployed, and no live target was reset. The rehearsal used
the real binaries of both releases on two scratch clusters. It had the shipped
provisioning and access rules, verified mutual TLS and purpose logins. The
report renderer was off, because it needs the container image. The packaged
start covers it.

| Step | Observed |
| --- | --- |
| The old release installs and serves | Version 65, ready, first administrator created |
| The new `migrate` and server meet that database | Both refuse with `historical_migration_lineage`. Ledger, lineage, users and files hash equal before and after. |
| New database, storage of the old installation | `cryptographic_state_incompatible`, and no ledger is created |
| New database, new storage | Version 1. A second apply changes nothing. The server becomes ready, stops cleanly and starts again. |
| The old `migrate` and server meet the new database | Both refuse with the same code. The new database keeps version 1. |
| The old release returns to its own installation | Ready, state as before. A return works while the old installation stays whole. |
| The first migration is killed midway | 0 application objects. A retry is refused with `cryptographic_state_incompatible`. A new database is the remedy, and it works. |

**Finding.** `make postgres-baseline-reset` replaces only the PostgreSQL volume,
as the Testing Harness specification requires. The new release then refuses
while objects, backups, packs, temporary files or exports remain. The command is
therefore one step of a cutover and not the cutover. The operator guide in
`deploy/mvp/README.md` now treats an installation as one unit, and the
repository README has the order of steps for a development environment.

**Second finding.** The package smoke accepted any ledger row, and Goose writes
row 0 before the first migration. The check could not fail. It now counts
versions above 0 (one ledger with only row 0 and one at version 1 prove it).

| Task | Outcome |
| --- | --- |
| 10.1 | No deployed environment exists. This host has three volumes of the development project `cartulary`: two PostgreSQL volumes and one object store. They stay until the maintainer says otherwise. Containers and templates of test runs belong to their runs. |
| 10.2 | The guide prescribes a new installation beside the old one. |
| 10.3 | Both previews pass and name no volume of this worktree: `20261231T205425Z-p3003390` for `dev`, `20261231T205447Z-p3015981` for `mvp` with placeholder settings. Two earlier `mvp` previews stopped on missing settings. |
| 10.4 | Open. Owner, window and notice exist only for a scheduled environment. |
| 10.5, 10.6, 10.8 | The table above. The confirmation of the destructive command was never given. |
| 10.7 | The shipped image starts from nothing: `package-release` `20261231T210123Z-p3166158`, startup check `20261231T210429Z-p3201447`. Sign-in, incidents, members, workbook, history, import, Network Flow, evidence, reports, jobs and Recovery ran through the process, integration and browser rows of WS-09 with binaries of the same source. |
| 10.9 | Build readiness is proven. Approval and deployment are separate decisions in section 14. |

Package archive: `1fea1949be5a5d83b78701f1d393310943b0e2a69ed32cd57a79c6940ee67183.tar, sha256 94954e0b4eadc3ef8150526b6b751477e84dd94576d36265215586e5d11a4241`. The script and its output are in
`.cartulary/rebaseline-v6/rehearsal/`.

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

- [x] **11.1** Review the final diff by responsibility. The only active SQL file at the cutover is `db/migrations/00001_initial_schema.sql`. Embedded bytes, history, ownership, profiles, sqlc outputs, positions and evidence agree. No temporary generator, copied old SQL, dual reader or alternate production apply path remains.
- [x] **11.2** Search active source, fixture, documentation and release surfaces for previous lineage literals, file names, version thresholds, obsolete rollback language and old cache assumptions. Classify valid negative examples and historical records. Keep unrelated backup-format identifiers intact.
- [x] **11.3** Review every specification change against executable projections and behavior. Confirm specification and tracker text are absent from runtime and test inputs. Verify no unrelated change, secret, retained local path or service artifact enters the commit.
- [x] **11.4** Attach the old and new provenance, per-object semantic diff, approved exceptions, ACL and failure matrices, routing changes, recovery proof, timing results, resource review and profile-specific rehearsal outcomes. Distinguish observed evidence from planned checks.
- [x] **11.5** Publish operator and contributor guidance. The first future migration is `00002_<durable_change>.sql`. Use an ordered, transactional, forward change with populated upgrade and interruption tests. Do not edit the accepted baseline or tie ownership to file order.
- [x] **11.6** Record out-of-scope follow-ups separately. Examples include engine patch qualification, the continuing rationale for LZ4 support, new online-migration capabilities and intentional index or privilege redesign. No compatibility scaffolding for speculative requirements.
- [ ] **11.7** Obtain the relevant owner reviews, list outstanding risks, record the release decision and identify the first supported deployment artifact. Close the tracker only when the evidence below is populated and all required workstreams pass.

### Release decision

| Decision | Initial status | Required record |
| --- | --- | --- |
| Specification adoption | Adopted by the maintainer, 2026-12-31 | Core 01, 02 and 04, Testing Harness, Reporting 2.0.2, Report Composition 2.14.1 and their records in Appendix J (section 4). Every clause has a projection and a test. |
| Build accepted | Accepted for the local `main`, 2026-12-31 | Tree `caf47c278246ed628b6c0b0c4e317044379b1e1a` on base `459715b93`, with this tracker as in the base. Later commits of the branch add documents and the merge. `make check` `20261231T215349Z-p3824042` passes. |
| Equivalence accepted | Accepted by the maintainer, 2026-12-31 | Section 10. 85 exact exceptions. The maintainer answered "Accept and merge" to the question "Commit this branch and merge it into your local main, accepting the 85 schema differences?". |
| Recovery and performance accepted | Evidence complete, maintainer decides | Section 11. |
| Deployment ready | Rehearsed. Cutover owner open. | Section 12. The fallback is the old installation, kept whole. |
| Environment deployed | Unscheduled | Separate per-environment record, activation time and smoke results |

### Gap closure

| Gap | State | Closing evidence |
| --- | --- | --- |
| G-01, G-02, G-05 | Closed | Clauses adopted on 2026-12-31 (section 4), projections and tests follow them |
| G-03, G-04, G-13 | Closed | Metadata parity and negative tests of WS-03 (section 5) |
| G-06, G-08, G-10 | Closed | Lineage v6, hooks removed, one SQL policy with a self-test (WS-05, section 7) |
| G-07 | Closed | One file, 32 removed index names absent, equal behavior (sections 8 and 10) |
| G-09 | Closed | Two independent installations compared, 41 planted defects reported (section 10) |
| G-11, G-12 | Closed | Disposition table, synthetic catalogs, empty scratch database (section 9) |
| G-14 | Closed | Examples and guides corrected, leftovers classified (WS-05, WS-07, WS-11) |
| G-15 | Closed | Measurement record (section 11) |
| G-16 | Closed for the build | Rehearsal and operator steps (section 12). A deployment needs 10.4. |

### Final review, 2026-12-31

**Scope of the diff.** One new SQL file replaces 65. Outside migrations and
documents the change removes more lines than it adds. It holds no temporary
generator, old SQL, second reader or second way to apply. The scratch probes
and the previous release's source were never in the worktree.

**Leftovers.** A search of the whole repository found the previous lineage in
three tests and one package test, each as a refused example. Higher migration
numbers occur only in synthetic catalogs. The row
`module.entities.support_integration.entity_alias_migration_31` and the file
`entity_alias_migration_test.go` keep their historical names on purpose. A new
name would change the identity of their evidence for no gain. The diff holds no
local path, credential or service artifact.

**Independence from prose.** No test, generator or runtime source reads `docs/`
or this tracker. The contributor rules are in `internal/AGENTS.md`, the
developer steps in `README.md` and the operator steps in `deploy/mvp/README.md`.

**Final checks.**

| Check | Result |
| --- | --- |
| `make check` before the audit | Pass, `20261231T211150Z-p3294180`. The audit repeated it on the repaired tree. |
| Repaired package check: the shipped image installs, starts and restarts from nothing | Pass, `20261231T211529Z-p3359673` |
| Everything in `ci` that the change affects, with all 31 browser cohorts in full | Pass, 521 units with 2,957 rows, `20261231T212540Z-p3509748`, on the tree before the audit's fixes |
| `frontend-fallow-static`, `go-gosec-audit` and `go-gosec-targeted`, which hold no test rows | Pass, `20261231T212456Z-p3495867`, `…868` and `…869`, on the same tree |
| `lint` for Go, shell, scripts and the backend boundary, `source-check` generated and catalog | Pass, `20261231T205733Z` and `20261231T211115Z` |

**Not run.** `make ci` and `release-check` as whole targets.

### Audit before landing, 2026-12-31

Three independent reviews read the change: runtime and security, tests, and
tooling with specifications. The schema held up. A second comparison that shares
no code with the first gave the same result (section 10). Seven findings had to
be repaired before a landing.

| Finding | Repair |
| --- | --- |
| The test that refuses an older database could not fail, and no test took the path of the migrate command | Every refusal now has a migration pending and compares the whole catalog and ledger. `TestCryptoAdmissionOfAdmittedDatabase_Integration` takes the command's path. |
| The shared harness kept version-targeted operations that only stubs called | Removed (D-11) |
| AC-533 asked for a Down/Up reconstruction, and the Testing Harness spoke of a penultimate migration | Both removed. Core 01 §2.1A says what an upgrade is. |
| Appendix J claimed an adoption that the maintainer had not given | The record was corrected to undecided. The maintainer then adopted the clauses, and it quotes the answer. |
| The 85 differences were listed only in a folder that Git ignores | Section 10 names them and holds a script that repeats the comparison |
| The cutover guide left old containers and timers running, and did not warn about a destructive hint | Rewritten in `deploy/mvp/README.md` |
| The ownership tool could miss an object of a later migration without a word | It rejects each statement that it cannot read in full (D-12) |

Smaller repairs: the first migration's own extension check has a test, the index
of the member list is asserted again, each dimension of the catalog capture must
prove that it sees something, and four dead links in two older trackers are
plain names. The SQL file did not change, and neither did the two manifests.

**The new tests can fail.** Three defects were planted at once: a preflight that
passes over a failed classification, a first migration that accepts a wrong
`pgcrypto`, and a member list index in another order. The intended tests failed
for each (`20261231T215256Z-p3821135` and `…136`), and the files were restored by
hash. Five loosened rules of the ownership and policy tools each fail one
self-test.

| Check of the repaired tree | Result |
| --- | --- |
| `generate` | Pass, `20261231T215009Z-p3748378` |
| Six rows of `module.database_migrations`, the Incidents history row | Pass, `20261231T215028Z-p3751180` and `…181` |
| `lint` backend-boundary, go and scripts, `source-check` catalog, generated, schema and migration-input, `migration-drift`, `harness-contract SUITE=contract` | Pass, `20261231T215028Z` and `20261231T215121Z` |
| `make check` | Pass, 409 units with 2,138 rows, `20261231T215349Z-p3824042` |

The rows that only `ci` selects ran before these repairs and not again, apart
from `harness-contract`. The repairs change no product code but one comment.

### Follow-ups outside this effort

| Follow-up | Why it is separate |
| --- | --- |
| Drop the acceptance of releases recorded before the font-role step of REQ-RPT-039b, in the Reporting rules and in SQL | After the reset no such release exists. It changes a Reporting contract, so it needs its own decision. |
| Classify the image and extension patch policy, LZ4 support, online migrations and further index or privilege changes | None is needed for the baseline. |
| Remove the three development volumes of the project `cartulary` on this host | Destructive. It needs the word of the maintainer. |

### Handoff

- **Landed 2026-12-31.** The local `main` moved from `e14b006b2` to `51999a283`,
  a merge of commit `c741e9311` with `main`. The only shared file was the
  generated render index, which was regenerated. `make check` passed on that
  merge first, with 409 units and 2,140 rows (`20261231T224235Z-p4151197`).
  Nothing was pushed.
- **After landing.** No branch or worktree here carries a migration above 65 today. One that adds its own
  must take the next number after 1. Existing development databases are
  refused until they are reset.
- **Next schema change.** `00002_<durable_change>.sql`. Its Down is tested on
  every version after the first without an entry in a list.
- **11.7** stays open. The maintainer signs the decisions above and names the
  first supported deployment artifact.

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
| 2026-12-31 | Gap plan | Verified the section 3 hashes. `main` has no migration change after the recorded base. Added the gap remediation plan with 16 gaps, phase gates and D-05 to D-09. New findings are G-04, G-06, G-10, G-12 and G-13. | Manifest analysis against the 65 files. The owner rule reproduces 2,029 of 2,088 profile labels, and the other 59 are omissions. | WS-01 |
| 2026-12-31 | WS-01 | Froze v5.65 from two independent fresh installations. Found that the harness capture is a template clone. Timed populated Recovery, Network Flow, Imports, Report Composition and `app.migrate` rows for the later comparison. | Uncached rows `production_ddl_recurrence` and `production_preflight_state_matrix`, pass, run `20261231T193754Z-p2080781`. Populated runs `20261231T194147Z-p2121340`, `…p2121342`, `20261231T194237Z-p2133551`, `…p2133552` and `20261231T194347Z-p2146593`, all pass. Scratch containers removed. | WS-02 |
| 2026-12-31 | WS-02 | Amended Core 01, 02 and 04, the Testing Harness, Reporting and Report Composition documents, and wrote the adoption record. One rule in Core 01 §2.1A now covers every migration-time duty toward earlier data. | `make lint-markdown`, pass. 1649 requirements, 720 criteria, 11724 pairs and 0 findings, equal to the counts before the change. | WS-03 |
| 2026-12-31 | WS-03 | Ownership and profiles now follow the object, not the migration number. One statement parser serves the generator and the validator. | Pass: `harness-contract SUITE=contract`, `source-check` schema, generated and migration-input, `migration-drift`, `lint CHECK=scripts` (runs `20261231T195017Z`), both `production_ddl_recurrence` rows (`20261231T195129Z-p2260571`). | WS-04 |
| 2026-12-31 | WS-04 | The catalog capture covers every planned dimension and compares object by object. The extended v5.65 reference is frozen. | Pass: `production_ddl_recurrence` (`20261231T200033Z-p2374451`), `production_preflight_state_matrix` (`20261231T195940Z-p2348731`), `lint` backend-boundary and go, `source-check CHECK=catalog`. One Go lint run failed first because another target was building the web assets that it read. It passed alone. | WS-05 |
| 2026-12-31 | WS-05, WS-06 | Switched the lineage, moved the SQL policy to one module and replaced 65 files with one. | Pass: `generate`, `source-check` schema, generated, migration-input and catalog (`20261231T201127Z`), lints and unit rows (`20261231T201311Z`). Fail, expected: `migration-drift`, see section 8. | WS-07 |
| 2026-12-31 | WS-07 | Replaced the tests bound to history, added the empty scratch database and proved a later migration on data. Four fixtures outside the owner also assumed a version before the head. | Pass: the affected `check` selection (`20261231T202858Z-p2683292`) and the runs in section 9. Failures on the way: one evidence row (`20261231T201955Z-p2566322`) and two lints (`20261231T202618Z-p2590314`, `…p2590315`), all repaired. | WS-08 |
| 2026-12-31 | WS-08 | The new schema equals v5.65 apart from 85 reviewed facts. The same probes give the same answers on both. | `v6.1-review` captures and probe outputs, owner rows in `20261231T202858Z-p2683292` | WS-09 |
| 2026-12-31 | WS-09 | Mapped every admission and interruption case to a proof. Added one missing case: the baseline fails after its whole schema. Measured both schemas on the same host. | 1,259 rows pass, and seven browser rows. Installation 612 against 868 ms. No setting changed. | WS-10 |
| 2026-12-31 | WS-10 | Rehearsed the cutover with the binaries of both releases and started the shipped package from nothing. Wrote the operator and developer steps. Repaired a package check that could not fail. | Rehearsal output, `20261231T210429Z-p3201447`, both previews. 10.4 waits for a scheduled environment. | WS-11 |
| 2026-12-31 | WS-11 | Reviewed the final diff, searched for leftovers, ran the final check and wrote the handoff. | `20261231T211150Z-p3294180` | Maintainer: section 14 decisions and landing |
| 2026-12-31 | Audit and repairs | Reviewed the whole change again before a landing, found seven faults in tests, tools, records and the cutover guide, and repaired them. The schema did not change. | Section 14. `20261231T212540Z-p3509748` before the repairs, `20261231T215349Z-p3824042` after them. | Maintainer: decide on the clauses, then the other decisions of section 14 and the landing |
| 2026-12-31 | Specification adoption | The maintainer adopted all ten changes of the clauses. Appendix J quotes the answer. Only documents changed. | `make lint-markdown`, pass | Maintainer: the equivalence sign-off and the landing |
| 2026-12-31 | Sign-off and landing | The maintainer accepted the 85 differences and asked for the merge into the local `main`. | `20261231T224235Z-p4151197` on the merge `51999a283`, which is now the local `main` | Maintainer: 11.7, the first supported deployment artifact, and the reset of the development database |
| 2026-12-31 | Iteration 2 plan | Planned the removal of legacy and dead code and the steps to production readiness: 13 gaps, five decisions, ten workstreams. Found that D-11 left two clauses that still grant targeted migrations (G-17). Only this tracker changed. | Section 16.1, probe run `20270101T001433Z-p102379` | Maintainer: D-13 to D-17, then WS-12 |

### Decision and exception log

| ID | Scope | Decision or unresolved issue | Authority and status |
| --- | --- | --- | --- |
| D-01 | Installation | One fresh baseline from versions 1–65. A pre-production reset is acceptable. | Maintainer direction, 2026-12-31 |
| D-02 | Implementation | Use v6 at version 1, preserve the Go runner, reject baseline Down and isolate synthetic history. | Adopted by the maintainer, 2026-12-31 |
| D-03 | Metadata | Require logical parity independent of filenames and sequence. Review explicit null profiles separately from unknown bindings. | Proved in WS-03, 2026-12-31 |
| D-04 | Physical comparison | Review name and position differences individually. No blanket exclusion by object family. | Closed in WS-08, 2026-12-31. 85 exact entries, none open. |
| D-05 | Profiles | A profile follows the object's owner, and a trigger takes the profile of the function it runs. Accept the 59 labels this adds. See G-04. | Proved in WS-03, 2026-12-31 |
| D-06 | Admission | Remove the owner hooks that run before the lineage gate. One refusal covers every old database. See G-06. | Adopted by the maintainer, 2026-12-31 |
| D-07 | Test support | Add an empty scratch database. Synthetic later versions stay in owner tests. See G-12. | Proved in WS-07, 2026-12-31. D-11 replaces the limit on rollback targets. |
| D-08 | SQL policy | A catalog names exactly one lineage, and the runner proves that it is the current one. Tooling holds no lineage name. See G-10. | Proved in WS-05, 2026-12-31 |
| D-10 | Constraint name | `network_flow_rows_unmapped_raw_not_null` becomes `network_flow_rows_unmapped_values_not_null`, the name PostgreSQL gives the column's constraint. Preserving the old name would write a dropped column's name into new SQL. No Go, SQL, test, contract or tool file contains the old name. | Decided in WS-06, 2026-12-31, reviewed entry in WS-08 |
| D-11 | Test support | Remove `MigrationDatabaseThroughT`, `ApplyThrough` and `RollbackThrough` from the shared harness. With one version nothing calls them, and every former caller was a test of the Database Migrations owner. Its helper `moveTo` moves any catalog to any version, so a first `00002` needs nothing else. | Audit, 2026-12-31. Adopted by the maintainer the same day. |
| D-12 | Catalog tooling | The object reader accepts only table statements that it can read in full. A constraint, index or sequence that PostgreSQL would name fails generation, and so does an owner without a profile entry. The policy also refuses `ALTER FUNCTION` and DDL inside an anonymous block. | Audit, 2026-12-31 |
| D-13 to D-17 | Iteration 2 | Remove the evidence command. Keep an authored digest record. Adopt SU-1. Connect the Indicator rebuild and refuse unknown algorithms. Specify the upgrade path now and build it with the first `00002`. | Accepted by the maintainer, 2026-12-31, [16.5](#165-decisions-for-the-maintainer) |
| D-09 | Review units | Work stays in the isolated worktree. Each slice leaves a separate tree snapshot, so the metadata-only proof stays reviewable apart from the switch. Landing needs the maintainer's word. | Execution rule, 2026-12-31 |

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

## 16. Iteration 2 · Legacy removal and production readiness

**Planned 2026-12-31 on `main@dea6cb00f`, clean tree.** The maintainer asked for
the next refactoring iteration, focused on removing legacy and dead code and on
moving the module towards a production-ready state. Section 16 controls the iteration. Sections 1 to 15 stay as the record
of the first one. Gaps, decisions and workstreams continue their numbers.

**State** — The maintainer accepted the recommended answers to D-13 to D-17 on
2026-12-31, and all ten workstreams are done. The state of each is in [16.6](#166-workstreams), and the
drafts of the specification units are in [16.10](#1610-drafts-of-the-specification-units).

The plan applies these principles:

- Prefer clean structural fixes over tactical patches.
- Remove or simplify behavior that creates an unnecessary compatibility burden.
- Carry features forward only when they materially improve the project's future state.
- Avoid changes that make future expansion more complex, brittle or difficult to maintain.
- Favor designs that make the subsystem easier to understand, test, extend and maintain.

### 16.1 Target, baseline and method

**Target.** The Database Migrations module: `internal/modules/database_migrations`,
its source `db/migrations/source.go`, its command `internal/app/migrate`, and
the tooling that describes its catalog. Recovery (WS-19) and deployment (WS-20)
are companions with their own owners.

**Out of scope.** The iteration adds no migration and changes no installed
schema. `00001_initial_schema.sql` stays byte for byte as accepted. A `00002`
needs its own authorization from the maintainer.

| Check | Result |
| --- | --- |
| Size | 1,201 lines of production Go in the module root, 344 in `sourcecatalog`, 440 in `migrationevidence`, and 4,141 lines of tests in the root |
| Functions no product binary reaches | `deadcode` v0.52.0 over `./cmd/...` reports only `SchemaHash`, in `migrations.go` and in `sourcecatalog/catalog.go`. Only tests and their support use it. |
| Functions nothing reaches, tests included | None in the module, `internal/app/migrate`, `internal/app/operator` or `internal/testutil` |
| Objects of the baseline that no product code uses | Scan of 59 routines, 166 tables and 3 views by name. One routine is left, `public.rebuild_indicator_active_identities()` (G-28). |
| Probe: edit the accepted baseline | In a scratch copy, one column was added to `00001`. The history check failed. After the normal generator ran, it passed (G-19). |
| Probe: restore one live indicator | Passes, with and without the unused routine, through the real restore transaction. Run `20270101T001433Z-p102379`, which fails by design to print its result. The test file was restored by hash. |
| Other trackers | A search of `docs/handoffs` found no open item for this module. No other worktree has commits that `main` lacks. Repeat the check before WS-13. |

**Read in full or for the relevant parts.** All production Go of the module and
`sourcecatalog`, `evidence.go`, `migrate.go`, the operator command, the history
check, the generator, the policy and ownership tools, the boundary rules, the
test rows, and the clauses named below. **Not read in full:** the operator tests,
`database_migrations_validation.go`, `internal/testutil/pgtest/pgtest.go` and the
bodies of the larger integration tests. The workstream that changes one of them
reads it first.

### 16.2 Findings

| ID | Finding | Evidence | Kind | Gap |
| --- | --- | --- | --- | --- |
| F-01 | Two clauses still give the Testing Harness version-targeted apply and rollback. Iteration 1 removed both, and TH-HARNESS-REQ-810 now forbids them. D-11 missed these clauses. | Core 04 AC-599, Core 01 REQ-01-657 last paragraph | Specification defect | G-17 |
| F-02 | Requirements describe things that no longer exist: removed columns, a removed table, and a list of forbidden leftovers | REQ-01-661, AC-599 | Legacy text | G-17 |
| F-03 | `operator migration-evidence capture` reads `tools/migration_history_manifest.json`. The shipped image holds no `tools/` folder, so the default input is missing there. Read, not run. No guide names the command. | `evidence.go`, `deploy/mvp/Containerfile` | Unusable feature | G-18 |
| F-04 | An edit of an accepted migration passes the history check as soon as the generator has run. The generator writes the digests that the check compares. | Probe in 16.1, `generate-catalog-projections.mjs` | Production risk | G-19 |
| F-05 | Names with `phase` and a boundary that is always 0 have their own fields, rules, findings and tests | `historical_phase_shaped`, `immutable_through_version`, `test-check-migrations.sh` | Legacy | G-20 |
| F-06 | `sourcecatalog` was a bridge for the test harness, which no longer imports it. It leaves duplicate types, seven forwarding functions and two boundary rules. | Importers, `migrations.go` | Legacy structure | G-21 |
| F-07 | Two readers hold the same four state queries, one for `database/sql` and one for pgx. The evidence package has a third. | `migration_state.go`, `schema_readiness.go` | Duplicate | G-22 |
| F-08 | `Apply` has no production caller. The command uses `ApplyWithCryptoAdmission`, which calls it, and one run classifies the database five times under two locks. | `migrations.go`, `crypto_admission.go`, `migrate.go` | Duplicate path | G-23 |
| F-09 | The rules for filenames and markers exist in five places and disagree. The Go source accepts `NO TRANSACTION`, which REQ-01-661 forbids. | `sourcecatalog`, `evidence.go`, `catalog-policy.mjs`, `migration-history.mjs`, the generator | Duplicate, defect | G-24 |
| F-10 | The harness installs the Goose command-line tool, and no target or script runs it. A log label `goose.log` has no writer. | `harness_producers.json`, `toolchain_pins.json`, `target-summary.mjs` | Dead | G-25 |
| F-11 | The Goose version is written by hand in three digests. Nothing compares them with `go.mod`. | `pgschema.go`, `catalog_characterization_test.go`, `performance-fixture/index.mjs` | Drift risk | G-25 |
| F-12 | Six boundary rules name nine identifiers of removed code. None of them exists where the rules look. | `tools/backend_module_boundaries.json` | Legacy guard | G-26 |
| F-13 | Tests of Imports, Recovery, Reference Data and text-key owners live in this module. Two files are named `rebaseline_*`. | Section 16.3, G-27 | Misplaced | G-27 |
| F-14 | `RunCatalogAlgorithm` knows 2 of the 27 algorithms in Recovery's catalog and reports success for the others. Its comment says that owner rebuilders run later, which is not true for the Indicator rebuild. Triggers fill that table during a restore, so nothing is lost today. | `restore.go` `RunCatalogAlgorithm`, `postgres_rebuild.go`, probe in 16.1 | Hidden failure | G-28 |
| F-15 | `package.sh start` migrates first and checks for a fresh backup afterwards. I found no check that compares the release of the installation with that of the package. Read, not run. | `deploy/mvp/scripts/package.sh` | Production gap | G-29 |

### 16.3 Gap register

| Gap | Title | Area | Priority | Workstream |
| --- | --- | --- | --- | --- |
| G-17 | The specification describes removed things | Specification | High | WS-12 |
| G-18 | An evidence command that cannot work where it ships | All | High | WS-13 |
| G-19 | An accepted migration can be edited | Specification, tooling, tests | High | WS-14 |
| G-20 | Phase names and an empty boundary | Specification, tooling, tests | Medium | WS-14 |
| G-21 | A source package without a second user | Implementation | Medium | WS-15 |
| G-22 | Copies of the state reader | Implementation | Medium | WS-15 |
| G-23 | Two ways to apply | Implementation, tests | Medium | WS-16 |
| G-24 | File rules that disagree | Implementation, tooling | Medium | WS-14, WS-15 |
| G-25 | An unused tool and copied versions | Tooling | Low | WS-17 |
| G-26 | Rules against names that are gone | Tooling | Low | WS-17 |
| G-27 | Tests in the wrong module | Tests | Low | WS-18 |
| G-28 | Restore skips algorithms silently | Recovery | Medium | WS-19 |
| G-29 | No safe path to the next version | Specification, deployment | High before the first release | WS-20 |

#### G-17 · The specification describes removed things

- **Remediation** — Correct AC-599 and REQ-01-657 so that no component offers version-targeted apply or rollback. Remove the statements about removed columns and the removed table from REQ-01-661. Replace the list of forbidden leftovers in AC-599 with the rule behind it: one implementation of each operation. Name both advisory locks.
- **Where** — Specification (Core 01, Core 04, Appendix J).
- **Rationale** — A requirement states what is true now. History belongs in the adoption record.
- **Benefit** — One answer to who may move a database to another version.
- **Compatibility and migration** — None. The code already follows the corrected text.
- **Risk if left** — A reader who follows AC-599 builds the removed operations again.
- **Validation** — `make lint-markdown` keeps its counts. A search finds no clause that grants a targeted operation.

#### G-18 · An evidence command that cannot work where it ships

- **Remediation** — Remove the command, the package `migrationevidence`, the contract `contracts/database-migrations`, its generated package, its two validators and its test rows. That is about 2,700 lines. `InspectSource` and the marker flags go with it. See D-13 for the alternative.
- **Where** — Specification, implementation, contracts, tests, threat model entry B13-R2.
- **Rationale** — Its main comparison is between the built-in source and a repository file, which the build already checks. What an operator needs is the state of the database, and `migrate up` and server startup already report that.
- **Benefit** — One contract, one ledger reader and one Operator command less to keep secure.
- **Compatibility and migration** — A public Operator command and a contract version disappear. No release has shipped them, and no guide mentions them. TH-HARNESS-REQ-065 allows the command to be absent.
- **Risk if left** — An operator finds the command during an incident, and it fails.
- **Validation** — No source, contract, catalog or specification names the schema. `operator migration-evidence` exits 2 as an unknown command. The Security owner accepts the new control text of B13-R2.

#### G-19 · An accepted migration can be edited

- **Remediation** — Make the history manifest an authored file that no generator writes. Each entry holds a version, a filename and a SHA-256. A new migration adds an entry. The check compares files with entries and prints the digest that it expected.
- **Where** — Specification (Core 01 §2.1A), generator, history check, generated-artifact policy, tests, `internal/AGENTS.md`.
- **Rationale** — A database records only a version number. If the file behind a version changes, two databases at the same version differ, and nothing can tell them apart. A check proves something only if its expectation has another source than its subject.
- **Benefit** — An edit of accepted SQL shows as a changed line in an authored record, which a reviewer sees.
- **Compatibility and migration** — The manifest moves to version 2. Authors of a migration update one digest line. Databases are not affected.
- **Risk if left** — Silent schema drift between installations, found first by a failed restore or query.
- **Validation** — The probe of 16.1 as a registered test: edit, generate, and the check still fails. A new file without an entry fails. An entry without a file fails.

#### G-20 · Phase names and an empty boundary

- **Remediation** — Remove `historical_phase_shaped`, the phase name patterns and `immutable_through_version` from the manifest, the check and the specification. One rule remains: an accepted migration does not change.
- **Where** — Specification, manifest schema, history check, `test-check-migrations.sh`.
- **Rationale** — The value is always 0 and protects nothing. REQ-01-661 already states the real rule without a number.
- **Benefit** — Nobody has to learn or set a boundary when the first production database exists.
- **Compatibility and migration** — Same manifest version change as G-19. A reset still needs a new lineage and an adopted specification change.
- **Risk if left** — A reader takes "immutable through 0" as permission to edit.
- **Validation** — No active file contains either term. Filename rules keep their own negative tests.

#### G-21 · A source package without a second user

- **Remediation** — Fold `sourcecatalog` into `database_migrations` as private code. Keep one opaque `Source` type with private fields. Delete the copied types, the forwarding functions, the second nil helper and the in-memory test filesystem in production code.
- **Where** — Implementation, and the two boundary rules that guard the bridge.
- **Rationale** — The package existed so that the test harness could use it without the owner's API. That use ended with D-11.
- **Benefit** — A reader follows one package. Go visibility does what two lint rules did.
- **Compatibility and migration** — None. The exported names `Source` and `BuildCanonicalEmbedded` stay.
- **Risk if left** — Each change to the source passes through two layers.
- **Validation** — Source construction keeps all negative cases and the proof that later changes to the input have no effect.

#### G-22 · Copies of the state reader

- **Remediation** — Keep one definition of the queries and one classifier. Two thin adapters supply the rows from `database/sql` and pgx.
- **Where** — Implementation.
- **Rationale** — `migrate up` and server startup must judge the same database in the same way.
- **Benefit** — A new state or column is added once.
- **Compatibility and migration** — None.
- **Risk if left** — The server accepts a state that the command refuses, or the reverse.
- **Validation** — One state matrix runs through both adapters with the same expected results.

#### G-23 · Two ways to apply

- **Remediation** — Keep one exported `Apply`, the one with admission. Classify three times, as AC-599 asks: first under the admission lock, then on the session that migrates, and last on the admission session. Keep the lock of the migration session, which still serializes the work if the admission connection is lost. Remove the separate locked sessions before and after.
- **Where** — Implementation, `internal/testutil/pgtest`, `internal/testutil/pgservice`, module tests.
- **Rationale** — Tests should prove the path that production takes. Today 12 of the 24 direct calls in tests and test support use the other one.
- **Benefit** — Fewer connections and states to reason about in the most sensitive operation.
- **Compatibility and migration** — No change for an operator. Reason codes and the remediation report stay as they are. Scratch databases of tests gain the cryptographic identity, so a test that needs a database without it must say so.
- **Risk if left** — A fault in the admitted path hides behind tests of the plain one.
- **Validation** — Every case of the matrix in section 11 passes on the single path. Planted defects: a skipped final check, a check on another session, and a lost admission connection.

#### G-24 · File rules that disagree

- **Remediation** — Two places keep the rules, one in each language: the Go source for the runtime and `catalog-policy.mjs` for generation. The history check and the generator use the second one. The Go source refuses `NO TRANSACTION`.
- **Where** — Implementation, tooling, tests.
- **Rationale** — REQ-01-661 forbids the directive, so the runtime must not accept it.
- **Benefit** — A rule changes in two known places with the same cases.
- **Compatibility and migration** — None. No migration uses the directive.
- **Risk if left** — A later migration runs outside a transaction and stops half way.
- **Validation** — The same list of bad files fails in both languages.

#### G-25 · An unused tool and copied versions

- **Remediation** — Remove the Goose command-line tool from the harness installation and the pins, and remove the log label. State the library version once, in `go.mod`. The Go digest takes it from the build information and the fixture builder reads `go.mod`. Probe first that a test binary holds that information.
- **Where** — Tooling and test support.
- **Rationale** — The product runs Goose as a library. Every installed tool has to be updated and audited.
- **Benefit** — Less to install. A library update also renews the cached test databases.
- **Compatibility and migration** — None for the product. The cached test databases are built again once.
- **Risk if left** — After an update of Goose, tests can use databases that the old version built.
- **Validation** — No target needs `GOOSE_BIN`. A changed version in `go.mod` changes both digests, and the two agree.

#### G-26 · Rules against names that are gone

- **Remediation** — Remove the rules for `EmbeddedPath`, `NewSource`, `HasVersion`, `sourceHasVersion`, `newMigrationSessionLocker`, `ManifestFailure` and the three old pgtest names. Keep the rules about imports, one construction of the source, and secrets.
- **Where** — `tools/backend_module_boundaries.json` and its self-test.
- **Rationale** — A rule should protect a boundary. A list of old names protects only against those spellings.
- **Benefit** — The remaining rules each state a design decision.
- **Compatibility and migration** — None.
- **Risk if left** — The list grows with every cleanup.
- **Validation** — The boundary lint passes, and a planted import across each kept boundary still fails.

#### G-27 · Tests in the wrong module

- **Remediation** — Move the import index, Recovery target, Reference Data index and text-key tests to the owners of their subjects. Rename the `rebaseline_*` files after what they prove. Keep the row identities of tests that stay.
- **Where** — Tests and the test catalog.
- **Rationale** — An owner should find the tests of its tables in its own slice.
- **Benefit** — A change to Imports selects its own index test, and the module's suite covers only migrations.
- **Compatibility and migration** — Moved rows get a new owner and identity. Their history starts again.
- **Risk if left** — An owner changes a table and misses the test.
- **Validation** — The same test functions run before and after. Each owner's slice contains its moved row.

#### G-28 · Restore skips algorithms silently

- **Remediation** — Recovery states for each algorithm in its catalog who carries it out: the restore transaction, a later rebuild, or the truncation. An algorithm without an entry fails the restore. Connect the Indicator rebuild like those of Entities and Parties, which makes the unused routine live. See D-16.
- **Where** — Recovery implementation and tests.
- **Rationale** — The catalog promises a rebuild. Today only the triggers keep that promise, and a new algorithm that nobody connects would pass unnoticed.
- **Benefit** — The catalog and the code cannot drift apart.
- **Compatibility and migration** — No change to backups, schema or catalog digest.
- **Risk if left** — A later derived table is restored empty, and only its own check could notice.
- **Validation** — A test restores a live indicator through the catalog's algorithms. An unknown algorithm fails before the commit. Restore time stays within the trials of section 11.

#### G-29 · No safe path to the next version

- **Remediation** — Specify how a populated installation moves to a release with a later migration: stop, take and verify a backup with the old release, migrate, check readiness, take a new backup. `start` refuses a pending migration on a populated database and names that operation. See D-17 for the timing.
- **Where** — Specification (Core 01, Core 04), then `deploy/mvp` and its guide.
- **Rationale** — A backup restores only at its own migration position. After a migration, older backups need the older release.
- **Benefit** — The first schema change after a release is a routine operation.
- **Compatibility and migration** — A fresh installation and a restart behave as before. Only a pending migration on existing data is refused.
- **Risk if left** — The first `00002` migrates live data with no current backup.
- **Validation** — With a synthetic second migration: a refusal without a backup, a complete upgrade with populated data, and a failure that leaves the old release usable.

### 16.4 Specification units

WS-12 drafts each unit as a proposed block. A unit counts as adopted only after
the maintainer's explicit answer, which Appendix J then quotes. **The maintainer
adopted all six on 2026-12-31**. The documents hold the first five since WS-12
and SU-6 since WS-21.

| Unit | Clauses | Change | Needed by |
| --- | --- | --- | --- |
| SU-1 | AC-599, REQ-01-657 | No component offers version-targeted apply or rollback. Draft below. | WS-12 |
| SU-2 | REQ-01-661, AC-599 | Remove statements about removed columns, tables and leftovers. Name both locks. | WS-12 |
| SU-3 | Core 01 §2.1A with Tables 2.1A-A and 2.1A-B, REQ-01-657, REQ-01-661, AC-599, Core 00 owner matrix, TH-HARNESS-REQ-065, TH-HARNESS-AC-045 and the command table | Remove migration-history evidence | WS-13, with D-13 |
| SU-4 | Core 01 §2.1A, REQ-01-661 | The manifest is authored, has no boundary field, and an accepted migration does not change | WS-14, with D-14 |
| SU-5 | Core 01, Core 04 | Upgrade of a populated installation | WS-20, with D-17 |
| SU-6 | AC-542, TH-HARNESS-AC-095, REQ-01-657 | Remove what SU-3 and SU-4 left behind. Name both locks of production apply | WS-21 |

**Draft of SU-1, adopted.** In AC-599, replace the part from "that
version-targeted apply" to "environment path remains" with:

> that neither the production surface nor a shared test capability offers
> version-targeted apply or rollback; and that each operation has one
> implementation, with no generic Goose command surface, filesystem discovery,
> process-global migration filesystem or process-global Goose logger.

In REQ-01-657, replace "source-owner schema meaning, authored SQL, or test-only
targeted migration mechanics" and the sentence after it with:

> source-owner schema meaning, or authored SQL. A test that needs another
> version reaches it on a disposable database through the owner's own test
> helper (TH-HARNESS-REQ-810). That helper MUST NOT create a production
> rollback contract.

### 16.5 Decisions for the maintainer

**Answered 2026-12-31.** To "Start iteration 2 with my recommended decisions?"
the maintainer answered "Start iteration 2". The message said that this accepts
the five recommendations, including the new wording of AC-599 and REQ-01-657
(SU-1). It adopted no other text.

| ID | Question | Options | Recommendation |
| --- | --- | --- | --- |
| D-13 | What happens to `operator migration-evidence capture`? | A: remove it. B: version 3, which reads only the built-in source and the ledger. C: leave it. | **A.** B keeps a contract and a command for facts that `migrate up` and startup already report. Choose B if you need a signed-off record of the applied migrations. |
| D-14 | How is an accepted migration protected? | A: an authored digest record without a boundary. B: compare with Git history. C: leave it. | **A.** B makes a check depend on the clone and its branches. |
| D-15 | Adopt SU-1 and SU-2? | Each unit on its own | **Adopt SU-1 now**, with the text in 16.4. It corrects clauses that contradict an adopted rule. Decide on SU-2 when WS-12 has drafted its text. |
| D-16 | What happens to the Indicator rebuild routine? | A: connect it and refuse unknown algorithms. B: remove it in a `00002` and change the catalog. | **A.** It needs no migration and closes the silent gap. |
| D-17 | When is the upgrade path built? | A: specify it in this iteration, build it with the first `00002`. B: build it now. C: leave it. | **A.** The first real migration shows what the package needs. It must exist before a supported release gets a successor. |

SU-2 to SU-5 come to the maintainer as drafts. An answer to D-13, D-14 or D-17
chooses the direction and adopts no text.

### 16.6 Workstreams

| ID | Work | Requires | Main risk | Exit criteria | State |
| --- | --- | --- | --- | --- | --- |
| WS-12 | Specification drafts, corrections and decisions (G-17) | None | A draft is treated as adopted | SU-1 and SU-2 decided and recorded. SU-3 and SU-4 drafted. `make lint-markdown` passes. | Done |
| WS-13 | Remove migration-history evidence (G-18) | D-13, SU-3 | A consumer outside the module | No reference left. Operator, contract, threat model and module rows pass. | Done |
| WS-14 | Authored history record, one rule set in the tooling (G-19, G-20, G-24) | WS-13, D-14, SU-4 | A check that regeneration still satisfies | The edit probe fails after generation. No phase or boundary field is left. | Done |
| WS-15 | One source package, one state reader (G-21, G-22, G-24) | WS-13 | A lost negative case | Same behavior, state matrix on both adapters, `NO TRANSACTION` refused | Done |
| WS-16 | One way to apply (G-23) | WS-15 | A gap in locking or admission | Section 11 matrix on one path, planted defects caught | Done |
| WS-17 | Unused tool, copied versions, old rules (G-25, G-26) | WS-15, WS-16 | A rule is dropped that still protects something | Installation without Goose, digests follow `go.mod`, kept rules proved | Done |
| WS-18 | Move and rename tests (G-27) | WS-16 | A test disappears in the move | Same functions before and after, in the right slices | Done |
| WS-19 | Recovery companion (G-28) | D-16 | Slower restore | Indicator restore test, refusal of an unknown algorithm, timing | Done |
| WS-20 | Upgrade path (G-29) | D-17, WS-14 | A design without a real case | SU-5 decided. Under option A the build is recorded as a condition of the first `00002`. | Done |
| WS-21 | Validation and handoff | All above | Old evidence taken for new | 16.9 filled in, `make check` and one `make ci` pass, tracker and contributor rules updated | Done |

**Order.** WS-12 comes first, because three later steps need its units. The line
WS-13 to WS-18 is sequential: each step makes the next one smaller, and they
share files. WS-19 and WS-20 touch other files and can run beside that line.
WS-15 changes structure and adds only the refusal of `NO TRANSACTION`. WS-16
changes how locks are used, so it stays a separate change for review.

**Start and stop.** A workstream starts with the rows of its subject passing.
For WS-16 that includes the lock, admission and state rows, run uncached. Stop
and ask if a step needs a schema change, a new reason code or a different
remediation report.

### 16.7 Execution rules

- Update this tracker after each workstream and before the next one starts.
- Work in a separate worktree. Commit, merge and push only on the maintainer's word.
- Use the smallest affected rows from [section 13](#13-verification-routing-and-evidence). Regenerate through Make, and never edit a generated file by hand.
- Add no exception lists and no new blocking check. G-19 changes the source of an existing check's expectation.
- Prove each new or changed guard with a planted defect, and restore the file by hash.
- Before a move or removal, search the full path and name in the whole repository, including contracts, fixtures and release tools.
- WS-21 runs one `make ci`. The reason is concrete: the rows that only `ci` selects, browser tests included, last ran before the repairs and the merge of iteration 1.

| Changed part | Checks |
| --- | --- |
| Specification and this tracker | `make lint-markdown` |
| Module Go code | Rows of `module.database_migrations`, `app.migrate` and `platform.postgres`, `lint` for Go and the backend boundary |
| Operator command and contracts | Rows of `app.operator`, `make generate`, `source-check` for schema, generated and catalog |
| History record and tooling | `source-check` for migration-input and schema, `migration-drift`, `harness-contract SUITE=contract`, `lint CHECK=scripts` and `CHECK=shell` |
| Test support and test moves | Fixture rows of `module.database_migrations`, the slices of each receiving owner, `source-check CHECK=catalog` |
| Recovery | Restore, integrity and reset rows of `module.recovery`, and the fixture reset rows |

### 16.8 Considered and not planned

| Idea | Why not |
| --- | --- |
| A `00002` that removes unused or old SQL | The routine of G-28 becomes live. The single-record claim functions of Entities and Parties are used by triggers. A migration for tidiness adds a version that every installation must run. |
| Drop the acceptance of old releases under REQ-RPT-039b | Stays a follow-up of section 14. It changes a Reporting contract and belongs with the first real migration of that owner. |
| A new version of the remediation report without its repeated version fields | Three fields hold the same value. The gain does not pay for a new contract, a new package script and new operator text. |
| Store the SQL digest in the database | It would detect drift at run time, but it needs a migration. G-19 prevents the cause. Reconsider if installations outside the maintainer's control appear. |
| Replace Goose | One library call, one lock and one ledger table are used. A replacement would add code and change the ledger. |
| Split `pgtest.go` | It is long, but the scan found nothing unused in it, and it belongs to the Testing Harness. |
| Rename rows such as `production_ddl_recurrence` | A new name breaks the link to earlier evidence. Only files are renamed. |

### 16.9 Framework criteria and execution record

| Criterion | Answer |
| --- | --- |
| RF-AC-001 | One primary target, the Database Migrations module. WS-19 and WS-20 are named companions. |
| RF-AC-002 | 16.1 lists what was read and what was not |
| RF-AC-003 | Surfaces that change: one Operator command, the evidence contract, the manifest schema and threat model entry B13-R2. Surfaces that stay: `migrate up`, its exit codes and reason codes, the remediation report, the schema, the lineage and position, backups. |
| RF-AC-004 | Structure only: WS-15 except `NO TRANSACTION`, WS-17, WS-18. Behavior: WS-13, WS-14, WS-16, WS-19 and WS-20. |
| RF-AC-005 | Existing rows cover locking, admission, states and readiness. New tests: the edit probe, both state adapters, the unknown algorithm and the Indicator restore. |
| RF-AC-006 | 16.6 gives entry conditions, stops and exit criteria |
| RF-AC-007 | The module gains no import. Kept boundary rules are proved again in WS-17. |
| RF-AC-008 | Generated files change only through Make. The history manifest leaves the generated set in WS-14. |
| RF-AC-009 | WS-14 removes the last phase vocabulary |
| RF-AC-010 | 16.1 gives the baseline to check again. Section 15 holds the session log. |

| Date | Workstream | Result | Evidence | Next |
| --- | --- | --- | --- | --- |
| 2026-12-31 | Plan | Section 16 written. No code, specification or test changed. | 16.1 | D-13 to D-17, then WS-12 |
| 2026-12-31 | WS-12 | The maintainer accepted the five recommendations and then adopted SU-2 to SU-5 one by one. Core 00, 01 and 04 and the Testing Harness document hold the new text, and Appendix J has the record. SU-5 was drafted here and not in WS-20, so that all texts could be judged together. | `make lint-markdown`, pass. 1649 requirements, 720 criteria, 11724 pairs and 0 findings, as before. | WS-13 |
| 2026-12-31 | WS-13 | The command, its package, contract family, two validators, generated package and five test rows are gone. The contract families behind it move up one place in the output order. One boundary rule and two stale permissions for file access went with them. Threat model entry B13-R2 now names the Goose ledger and the row that reads it, and stays `partial`. The shared fixtures of the other operator tests moved to `operator_test.go`. `InspectSource` has only tests as users now and is removed in WS-15. | Pass: `generate` (`20270101T003540Z-p344555`), `lint` go, backend-boundary and scripts, `source-check` generated and catalog, `app.operator` (`20270101T003615Z-p359683`), `source-check CHECK=schema` (`20270101T003812Z-p405716`), `schema_readiness_matrix` (`…p405717`), `harness.generated_artifacts` (`20270101T003839Z-p409307`), `platform.rootedfs` (`…p409306`), `harness-contract SUITE=contract` (`…p409308`). The schema check failed once (`20270101T003615Z-p359681`), because Git's index still listed a deleted module. Staging the deletions settled it. | WS-14 |
| 2026-12-31 | WS-14 | `tools/migration_history_manifest.json` is an authored record (`cartulary.migration_history_manifest.v2`) with version, filename and SHA-256. It left the generated set and the generator. The generator, the history check and the ownership check read the migrations through one new module, `tools/database-migrations/migration-catalog.mjs`, which refuses a misnamed file that two of them had skipped. The marker rule stays in `catalog-policy.mjs` only. The refusal of a new migration prints the entry to add. The refusal of an edited one says to append. `internal/AGENTS.md` has the step for authors. | The edit probe is a case of `test-check-migrations.sh`: the real baseline is edited and regenerated in a scratch repository, and the check still refuses it. Four planted defects in the check each fail the test. Pass: `generate` (`20270101T004158Z-p471982`, record untouched), `lint` scripts, shell and go, `source-check CHECK=all` (`20270101T004225Z-p475844`), `module.database_migrations` (`…p475846`), `migration_history_checker` (`20270101T004311Z-p488193`), `harness-contract SUITE=contract` (`…p488194`), `migration-drift` (`…p488195`). | WS-15 |
| 2026-12-31 | WS-15 | `sourcecatalog` is gone. `source.go` holds the opaque `Source` and its file rules, `provider.go` the Goose provider, the ledger and both lock keys. The copied types, `InspectSource`, seven forwarding functions, the second nil helper and `testing/fstest` left production code. `migration_state.go` has one set of statements, one reader and one classifier; `LedgerReader` needs only `QueryRow`. The Go source refuses `NO TRANSACTION`, and both languages use the same filename rule. Two boundary rules left with the package, because its code is private now. The row `owner_private_provider_policy` went too: the lock keys are checked in `TestMigrationOperationTimeouts`, and the nil cases had no caller left. | `TestSourceConstructionRejectsInvalidCatalogs` keeps its cases and has three more. Each readiness test also holds that both drivers read the same state. Planted defects: accepted `NO TRANSACTION`, accepted symbolic link, a wrong file list and a mixed lineage are each caught. Pass: `module.database_migrations` (`20270101T005144Z-p620029`), `platform.postgres` (`…p620025`), `app.migrate` (`…p620028`), `app.server` (`…p620027`), `app.operator` (`…p620030`), `source-check CHECK=all` (`…p620032`), Recovery position rows (`20270101T005536Z-p636274`), `harness-contract SUITE=contract` (`…p636275`), `lint` backend-boundary and go (`20270101T004950Z-p583102`, `…p583103`). The first boundary run (`20270101T004758Z-p537012`) refused SQL that was passed through a callback, so each driver now sends the named statements itself. | WS-16 |
| 2026-12-31 | WS-16 | `apply.go` holds the one exported `Apply`, with both handles and the inspection of other storage. It judges the database three times: under the admission lock, on the session that migrates, and last on the admission session. The locked sessions before and after the work are gone. The harness has one initializer, `pgtest.InitializeFreshDatabase`, used for scratch databases and templates, and every module test migrates through the product's path. Reason codes and the remediation report did not change. | The old tests hid one fact: a database with leftover objects and no identity answers `cryptographic_state_incompatible`, and only one that carries the current identity gets the remediation report. That is what REQ-04-164 and AC-542 say, and both cases have a test now. New tests: the lineage changes or the admission session is lost while a migration waits for its lock, the admission session writes the ledger, and both locks are held during the work. Planted defects, each caught: no final check (`20270101T011408Z-p732733`), final check on the work pool (`20270101T011426Z-p734035`), no check on the migrating session (`20270101T011444Z-p735800`), no ledger before the work (`20270101T011558Z-p743036`; it passed until its test was added, `20270101T011502Z-p737563`). One test of mine hung for ten minutes, because its role cannot see another session's state (`20270101T010122Z-p683669`); it now has a limit of 30 seconds. Pass: `module.database_migrations` (`20270101T011633Z-p743878`), `app.migrate` (`…p743880`), `lint` go and backend-boundary (`…p743876`, `…p743877`), `source-check CHECK=all` (`…p743879`), and from `20270101T011727Z` the rows of `platform.postgres`, `harness.browser`, Entities and Indicators that use these databases, `app.server` (`…p751179`) and `harness-contract SUITE=contract` (`…p751183`). | WS-17 |
| 2026-12-31 | WS-17 | The Goose command-line tool is gone from the pins, the producers, the full installation, the work graph, one test row and 23 target environments, with the log label that had no writer. `go.mod` states the version alone. The harness takes it from the build information of the running program. Three boundary rules and the name `EmbeddedPath` left, with their self-test cases; the rules on imports, the one construction of the source, raw exports and scratch databases stay. **Beyond the plan:** the measurement builder no longer works out the schema key in JavaScript. It gets the planner's key, and the Go builder refuses one that its own migrations do not give. The benchmark check of stored evidence still needs a JavaScript digest, so that one function now sits in `tools/database-migrations/schema-digest.mjs` and reads `go.mod`. | The key of this schema is unchanged (`deb74f4b7690…`) in a test program, a built program and JavaScript, so no prepared database was built again. Another version in `go.mod` gives another key. Both languages hold one fixed example. A builder with other migrations than the planner is refused, and a test holds it. My search before the removal was too narrow: the contract suite failed on two more users of the function (`20270101T012412Z-p811286`), which led to the last change. Pass: `lint` go, backend-boundary and scripts (`20270101T012656Z-p879353`, `…354`, `…355`), `source-check CHECK=all` (`…357`), `harness-contract SUITE=contract` (`…358`), `harness.browser` fixture rows (`…356`), tool version row (`20270101T012412Z-p811287`), and from `20270101T012802Z` the planner row (`…p919800`), the benchmark claim row (`…803`), fixture broker rows (`…801`), `module.database_migrations` (`…802`) and `platform.postgres` (`…804`). No measurement ran. | WS-18 |
| 2026-12-31 | WS-18 | Each test now belongs to the owner of its table. Imports: `TestImportSourceIndexPreservesAssociationsAndPrivileges` became `TestCommittedSourceAssociationPrivileges`, and the Imports half of `TestSchemaBootstrap` became `TestImportSessionSourceStorage`. Recovery: `TestRecoveryTargetControlInitializationAndPrivileges`. Reference Data: `TestReferencePackGenericIndexStorageBound`. `TestInstalledTextKeys` covered three owners and is now `TestAccountAddressKey` (Auth), `TestEntityAliasKeyOfADeletedAlias` (Entities; its other alias case was already tested there) and `TestTagTextKeys` (Links). `TestInstalledTimelineTagLabels` became `TestTimelineTagLabels` (Links). They use a copied or shared database instead of a migration run of their own. The package `links/testsupport/portability` existed only for the old place and is gone. In this module, `rebaseline_manifest_…` is now `schema_object_manifest_integration_test.go` and `rebaseline_admission_…` is `fresh_target_admission_integration_test.go`; both keep their tests. The index check of one Imports foreign key left, because the manifest test checks every foreign key. Threat B04-D2 named the bootstrap row for the Imports storage; it now names the Imports row. The bootstrap row no longer builds the `migrate` program, which it never ran. | New rows: `module.imports.integration.source_storage_schema`, `module.recovery.integration.target_state_privileges`, `module.auth.integration.account_address_key`, `module.entities.integration.deleted_alias_key`, `module.links.integration.tag_text_keys`; the last three are on the list of rows that share a database. Eight defects planted in a temporary copy of the baseline were each caught by the intended test (`20270101T013556Z`, six runs), and the baseline is again the committed file. Two mistakes of mine came first: `make generate` refused the three rows until they were on that list (`20270101T013234Z-p936932`), and one Links test wrote a deleted tag with two different times (`20270101T013333Z-p949235`). Pass: from `20270101T013333Z` `lint` backend-boundary (`…p949220`), `source-check CHECK=all` (`…222`), `module.database_migrations` (`…227`) and the Imports, Recovery, Reference Data, Auth and Entities rows (`…221`, `…226`, `…223`, `…225`, `…238`); from `20270101T013439Z` all of `module.links` (`…p973583`), `lint CHECK=go` (`…582`), `harness-contract SUITE=contract` (`…584`) and `lint CHECK=scripts` (`…585`). | WS-19 |
| 2026-12-31 | WS-19 | A release works out who runs each rebuild of its catalog when it loads that catalog. The restore transaction runs those of Entities, Parties and now Indicators; the Graph and workbook rebuilds run later and are named in one list, which the later step uses too. A catalog with a rebuild that nobody runs does not load, so no backup is taken and no restore target is opened under it (corrected by the review in WS-21; the first version refused later, when the target was already marked as being restored). **Different from the plan:** there is no list of all 27 algorithms. The catalog gives every other algorithm to a step that covers its whole kind: the truncation empties each invalidated table, and the object step writes each object family. REQ-01-575 already demanded this, so no clause changed. Backups, catalog digests and generated contracts are unchanged. | A unit test takes one rebuild off the later list, and the restore service cannot be built. A database test empties the Indicator identities, runs the catalog's rebuild and finds the live identity. Without the Indicator step four tests fail (`20270101T014447Z-p1209358`; my time limit stopped that run after the failures, and it left nothing behind). 100,000 indicators take 1.2 to 1.6 s to rebuild and about 0.5 s to check, where loading those rows takes 19 s. Pass, from `20270101T013933Z`: all of `module.recovery` (`…p1085107`), `module.indicators` (`…110`) and `module.graphprojection` (`…109`), `lint` go and backend-boundary (`…105`, `…106`), `source-check CHECK=all` (`…108`), `harness-contract SUITE=contract` (`…112`); the rows of the test reset (`20270101T014332Z-p1191898`). | WS-20 |
| 2026-12-31 | WS-20 | SU-5 is in Core 01 §2.1A and Core 04 since WS-12. The condition for the first `00002` now stands in `internal/AGENTS.md`, which every author of a migration reads, and its acceptance list in [16.11](#1611-what-the-first-00002-brings). Nothing was built, as D-17 decided. Until then the gap is open but cannot occur: one migration exists, so no start has a pending one on existing data. | `make lint-markdown` | WS-21 |
| 2026-12-31 | WS-21, review | An independent reader went through the whole change set without changing it. Nothing blocks a merge. Seven findings, all settled: (1) the Go rule missed spellings of a directive that Goose obeys, such as `--+goose NO TRANSACTION`; (2) the two languages did not refuse the same files, as G-24 asks; (3) the refusal of WS-19 came after the restore target was marked; (4) no test compared the whole schema key of both languages; (5) AC-542 and TH-HARNESS-AC-095 still named what SU-3 and SU-4 removed; (6) REQ-01-657 named one lock; (7) the closed list of package operations was missing from 16.11. Findings 1, 2 and 4 had one cause, rules kept equal by comments alone: `tools/database-migrations/shared-cases.json` now holds the cases, and the tests of both languages run it. The maintainer adopted SU-6 for 5 and 6. | `make check` before the repairs: 405 units, 2,138 rows (`20270101T014812Z-p1232705`). After them, from `20270101T020231Z`: `lint` go, backend-boundary and scripts (`…p1323562`, `…563`, `…564`), `source-check CHECK=all` (`…567`), `harness-contract SUITE=contract` (`…570`), all of `module.database_migrations` (`…566`), `platform.postgres` (`…569`) and `module.recovery` (`…572`); the benchmark claim row. Six planted defects, four in Go and two in JavaScript, are each caught. The schema key is unchanged. | `make ci` |
| 2026-12-31 | WS-21, `make ci` | **One run, which did not pass as a whole:** 543 of 545 units pass and 2 fail. One browser group failed on one test, and the second failure is the summary of its target. The test is `a11y.coordination all target fields source review and uncertain recovery support keyboard and narrow layouts`. It reached its limit of 60 s. Six earlier runs on record took 35 to 49 s. Another session had started four runs 3 s before it. This iteration changes no file of the web application or of the Workbook and Collaboration modules. Run again without the rest of `ci`, the test passes in 52 s, beside a browser run of the other session. The whole run was not repeated. | `20270101T020704Z-p1422009`, 31 min, 2,989 rows; rerun of the group's nine Workbook rows `20270101T023908Z-p1824241` | Landing |
| 2026-12-31 | Handoff | **Done:** WS-12 to WS-21. 140 files change, with about 3,050 lines added and 5,950 removed. `00001_initial_schema.sql` is the same file, byte for byte. **Not run:** `release-check`, and any real cutover. Not committed at that point. A trial merge with `main@5be26fcff` meets one conflict, in Appendix J, where both sides add text. The main checkout holds an older copy of this tracker as an uncommitted change (SHA-256 `9ba84b02…`), which the landing replaces. **Follow-up for another owner:** the accessibility test above has too little room under its limit. | This section | Landing |
| 2026-12-31 | Landing | The maintainer answered "Commit and merge". Commit `ed3234dae` holds the iteration, and `118e9b297` merges `main@5be26fcff`, which brought only documents. In Appendix J both additions stay. The local `main` moves forward to the commit that adds this row, which changes only this tracker. Nothing was pushed and no database or volume was touched. The test that timed out in `make ci` is being split in a session of its own. | `make check` on `118e9b297`: 405 units, 2,138 rows, of which 376 units reused an earlier pass with the same inputs (`20270101T025824Z-p1939769`) | Maintainer: 11.7. Next migration: 16.11 |
| 2027-01-01 | `release-check` | The maintainer asked for it. **Pass**, 27 of 27 units with 7 rows, on `68cd86947`, the local `main` of that time, with a clean tree. It holds both iterations and later work of other owners: the dagre layout, the PDF renderer without `elkjs` and `lightningcss`, and the split of the accessibility test. Migration and Recovery code is as it landed. The three package tests took 322, 489 and 515 s of their 600 s. The run took 30 min with other sessions on the host. It built a package of 776,652,800 bytes, SHA-256 `89d224f1c30429c5edfe0b0f2eff8d450a5df6df8b12c3cf20ed30965e928c54`, in the release artifacts of the worktree `pg-baseline`, which Git ignores. `release-check` does not repeat `make check` or `make ci`, and this session ran neither on that commit. | `20270101T051552Z-p3180385` | Maintainer: 11.7, with this package or a later one |

### 16.10 Drafts of the specification units

The maintainer adopted each of these drafts by name on 2026-12-31. Appendix J
quotes the answers.

#### SU-2 · Remove statements about things that no longer exist

- REQ-01-661: remove "The superseded private-payload `render_failure_summary` and
  `render_failure_sha256` columns have no current reader and are absent from the
  baseline."
- REQ-01-661: remove "The current catalog excludes `graph_projection_result_leases`;
  the baseline never creates it."
- AC-599: replace "cross-process serialization through advisory lock `4097083626`"
  with the text below. The code already holds both locks.

> cross-process serialization through the migration advisory lock `4097083626`
> and the admission advisory lock `4097083627`

#### SU-3 · Remove migration-history evidence

- Core 01 §2.1A: remove the sentence on phase-shaped filenames in evidence.
- REQ-01-657: remove "migration-history evidence" from the list of what the owner
  owns. Remove the text from "The migration-history evidence schema is" to the
  end of the paragraph on `operator migration-evidence capture`, with Tables
  2.1A-A and 2.1A-B.
- REQ-01-661: the sentence on the two contracts becomes "The remediation contract
  is `cartulary.migration_remediation_report.v1`."
- Core 00 REQ-00-069 and its row of the owner matrix: remove "evidence" from the
  list of migration subjects.
- AC-599: remove "evidence" from the list of owned subjects and from the list of
  outputs, and remove the two sentences on evidence fixtures and on the cutover
  to version 2.
- Testing Harness: remove the row `migration-evidence capture` from the command
  table. TH-HARNESS-REQ-065 becomes the text below, and TH-HARNESS-AC-045 speaks
  of database-contract rows in place of a migration-evidence wrapper.

> Harness rows for the migration manifest audit, the embedded SQL source audit,
> Goose ledger inspection, schema-object ownership drift and migration
> diagnostics MUST route through database-contract ownership. They MUST NOT be
> classified as operator-recovery conformance evidence.

#### SU-4 · An accepted migration does not change

In Core 01 §2.1A, replace the sentence that begins "The migration-history
manifest MUST declare `immutable_through_version=0`" with:

> The migration-history manifest MUST be an authored record with one entry for
> each migration: its version, its filename and the SHA-256 of its bytes. No
> generator writes it. Repository checks MUST fail when the version, filename or
> bytes of a migration differ from its entry, when a migration has no entry, and
> when an entry has no migration. A migration is accepted when its change lands
> on the repository's main line. An accepted migration and its entry MUST NOT
> change.

In the same section, replace "Once a production migration baseline is
established, applied history remains append-only unless the relevant owner
authorizes a separate reset or rebaseline contract" with:

> Migration history is append-only. Only an owner-authorized reset or rebaseline
> contract under a new lineage replaces it.

Remove "its pre-production immutable boundary is `0`, and" from the sentence that
names the lineage.

#### SU-5 · Upgrade of a populated installation

In Core 01 §2.1A, add after the paragraph that says what an upgrade is:

> A release MUST NOT apply a later increment to a populated database as part of
> an ordinary start. The package's `start` operation MUST refuse a current-line
> database below the release's migration head with reason
> `schema_migration_required`, before it migrates, and MUST leave the database
> and the stored objects unchanged. A separate package operation that the
> operator invokes explicitly performs the upgrade in this order: stop the
> application; prove a retained backup that the earlier release captured after
> that stop, at the database's current position, and verified by a restore;
> apply the pending increments; prove the migration head; capture and verify a
> new backup at that position; and only then allow serving. When an increment
> fails, the increments before it stay applied, nothing serves, and the
> operation reports the position reached. The way back is a restore of the
> proved backup with the earlier release into a fresh installation. A pristine
> database is not populated, and `start` applies the complete catalog to it.
> These rules have no case while the baseline is the only version.

In Core 04, add to the requirement on the package's lifecycle:

> An installation below the release's migration head follows the upgrade rule of
> Core 01 §2.1A.

#### SU-6 · Three clauses that SU-3, SU-4 and WS-16 left behind

Draft of 2026-12-31, found by the review of WS-21. **Adopted the same day** with
the answer "Adopt SU-6 (Recommended)".

- AC-542: replace "evidence remains v2, remediation remains v1" with
  "remediation remains v1". SU-3 removed the evidence contract.
- TH-HARNESS-AC-095: replace "The complete authored current catalog applies with
  pre-production immutable boundary 0" with "The complete authored current
  catalog applies". SU-4 removed the boundary.
- REQ-01-657: replace the part of the paragraph on production apply from
  "serialize cooperating processes" to "postcondition before success" with the
  text below. AC-599 already names both locks, and the code holds them this way.

> serialize cooperating processes with the admission advisory lock, which one
> session holds from the first classification to the final postcondition;
> execute the migrations under the separate migration advisory lock; classify
> state under the admission lock before execution; reclassify on the exact
> session that executes the migrations after that session acquires the migration
> lock; and prove the final postcondition under the admission lock before
> success

### 16.11 What the first `00002` brings

D-17 puts the upgrade operation into the change that adds the first `00002`.
Today `package.sh start` runs `migrate up` before it looks for a backup. That
change is complete when all of these hold:

- [ ] `start` refuses a populated database below the head with
  `schema_migration_required`, before it migrates, and changes nothing.
- [ ] A separate operation follows the order of Core 01 §2.1A: stop, prove a
  backup of the earlier release that a restore has verified, migrate, prove the
  head, back up and verify again, then allow serving.
- [ ] Without that backup the operation refuses and changes nothing.
- [ ] A failing migration leaves the ones before it applied and nothing serving,
  and the result names the position. The earlier release restores the backup into
  a fresh installation.
- [ ] A pristine database is still migrated by `start`.
- [ ] REQ-04-167 lists the package's operations and their gates as a closed set.
  The specification unit of that change adds the operation and its gates there,
  and the gate table in `deploy/mvp/README.md` follows.
- [ ] The guide in `deploy/mvp/README.md` describes the operation.
- [ ] The whole path runs once with the real programs of both releases and
  populated data.
