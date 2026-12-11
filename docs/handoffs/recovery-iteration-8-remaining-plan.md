# Recovery Iteration 8: Remaining Work, for Execution in a New Thread

Written 2026-12-10 by the thread that planned Iteration 8 and executed its ungated half. This file is the entry point for the thread that executes the rest. It is self-contained for orientation and decisions; it points into the tracker for long drafts instead of copying them.

- **Tracker:** `docs/handoffs/recovery-module-refactor-tracker.md`. §9 holds the tasks (T-076 to T-088), §10 the execution log, §11 the questions (RB-030 to RB-035), §20 the open-work catalog, §21 the Iteration 8 plan.
- **Goal of Iteration 8:** every entry of tracker §20 ends as fixed, or as kept with a stated reason.
- **What is left:** the adoption edits for four specification units, three implementation workstreams (WS-65, WS-66, WS-67), the rest of the test gaps (WS-68) and the final validation (WS-69).

## 1. Where things stand

### 1.1 Repository

| Fact | Value on 2026-12-10, 19:35 EST |
| --- | --- |
| Checkout | `/home/jochi/code/cartulary`, branch `main` |
| HEAD | `703949210`. Two commits by another session sit on top of `4c92ea8f8`: `c062e106e` "Run PostgreSQL on the glibc image under the builtin C.UTF-8 collation" and `703949210`, its specification text. Nothing is pushed. |
| Working tree | 109 modified, 336 deleted, 16 untracked. **Nothing of this effort is committed.** The tree holds Recovery Iterations 5 to 8 and other sessions' uncommitted Imports edits. |
| The 336 deletions | `fixtures/reference-packs/historical-v1/`, deleted by this effort (G-67). They are intended. |
| Migration head | 41 (`db/migrations/00041_restore_verification_run_measurements.sql`, untracked). |
| Committing | The maintainer's step. Do not commit, push or stash unless asked. |

### 1.2 Iteration 8 workstreams

| Workstream | Subject | State | Record |
| --- | --- | --- | --- |
| R7 | Plan recorded as tracker §21 | Done | §10 |
| WS-58 | Baseline smoke; closed-progress-reader failure proven | Done | §10 WS-58 row |
| WS-59 | SA-14, SA-15, SA-16 drafted as proposed blocks; OT-1 drafted in §21.10 | Done; all six questions answered (§2) | §21.5, §21.10, §11 |
| WS-60 | One restore pipeline, progress at phase start, `service.go` split | Done | §10 WS-60 row |
| WS-61 | One Recovery session: every Recovery write commits on the lock's connection | Done | §10 WS-61 row |
| WS-62 | One verified backup value; export; `backup_stream.go` split | Done | §10 WS-62 row |
| WS-63 | Capture snapshot commits before stored objects stream; retention lease holds no snapshot | Done | §10 WS-63 row |
| WS-64 | Progress pipe, directory sync, fixture deletion | Done | §10 |
| WS-68, ungated part | Two operator process checks; three gaps closed or struck | Done | §10 WS-68 row |
| **Adoption edits** | SA-14, SA-15, SA-16 into Core; OT-1 into the OpenTelemetry NLSpec | **To do (§6)** | |
| **WS-65** (T-084) | Prune by evidence keep-list | **To do (§7)** | |
| **WS-66** (T-085) | Generation change: journal, register key, encoders, migrations 42 and 43 | **To do (§8)** | |
| **WS-67** (T-086) | Operator telemetry for Recovery commands | **To do (§9)** | |
| **WS-68, rest** (T-087) | Prune tests; one open capture gap | **To do (§10)** | |
| **WS-69** (T-088) | Validation, tracker closure | **To do (§11)** | |

### 1.3 Last verification, and why it must be repeated first

These are the last runs of this effort. All ran before commit `c062e106e` was made.

| Check | Result | Run |
| --- | --- | --- |
| `make lint CHECK=go` | Pass | `20261210T221948Z-p95389` |
| `make lint CHECK=backend-boundary` | Pass | `20261210T220911Z-p47910` |
| `make test-slice OWNER=module.recovery`, 30 units | Pass | `20261210T221143Z-p69808` |
| The process row with the two WS-68 checks, alone | Pass | `20261210T221653Z-p88412` |
| `make test-slice OWNER=module.reference_data`, 41 units | Pass | `20261210T221001Z-p60807` |
| `make test-slice OWNER=app.operator`, 12 units | Pass | `20261210T221336Z-p82275` |
| `make lint-markdown` | Pass; requirements 1625, criteria 673, pairs 11560, findings 0 | |

Not run at all in Iteration 8: `make test-slice SUITE=beyond-check`, `make check`, `make ci`, `make release-check`. The `ci`-only rows have not run since WS-61.

**Step 0 of the remaining work is a re-baseline.** Commit `c062e106e` moved the test PostgreSQL to another image and collation after the runs above. Whether its files were already in the working tree during those runs is unknown. Before changing anything, run `make test-slice OWNER=module.recovery` and `make test-slice OWNER=app.operator` on the tree as it is, and settle any failure before new work. One place is known to depend on collation: capture orders rows with `ORDER BY to_jsonb(snapshot_row)::text` (`internal/app/recoveryassembly/capture_sources.go`).

## 2. Approvals in force

The maintainer gave each of these as its own answer in a question dialog on 2026-12-10. The same record is in tracker §11 (RB-030 to RB-035). Nothing beyond the stated scope is approved.

| Item | Question as asked | Answer |
| --- | --- | --- |
| SA-14 | "Adopt SA-14 into Core 01 (REQ-01-573 and REQ-01-578)? Prune would remove every restore-verification artifact that is not recorded evidence, keep disposing past a leftover it cannot remove, and the artifact's storage key would name its result (pass or fail)." | "Adopt SA-14 (Recommended)" |
| SA-15 | "Adopt SA-15 into Core 01 and Core 04? The operator recovery journal would become deployment-local: backup and restore leave it out, and the Recovery role may only read and append to it." | "Adopt SA-15 (Recommended)" |
| SA-16 | "Adopt SA-16 into Core 01 REQ-01-648? It defines canonical bytes for Recovery: backup-set documents use the Extension registry canonical JSON form, table row lines keep each number exactly as PostgreSQL wrote it, and deployment-local records use RFC 8785." | "Adopt SA-16 (Recommended)" |
| OT-1 | "Adopt OT-1 into the OpenTelemetry NLSpec? It adds a Recovery scope (cartulary.recovery), one span per operation with a child span per phase, one duration histogram, closed tokens only, and telemetry start-up in the operator process for Recovery commands." | "Adopt OT-1 (Recommended)" |
| Migration Recovery 42 | "Authorize migration Recovery 42 (file 00042)? It revokes UPDATE, DELETE and TRUNCATE on operator_recovery_journal from the Recovery role, and inserts a candidate-register row for every published backup set that has none." | "Authorize 42 (Recommended)" |
| Migration deployment_admin 43 | "Authorize migration deployment_admin 43 (file 00043)? It adds a foreign key from backup_sets.backup_set_id to recovery_backup_candidates, so a published backup set must be registered." | "Authorize 43 (Recommended)" |

Earlier scoping answers of the same day, which set what the plan contains:

| Question | Answer |
| --- | --- |
| Operator journal | "Make it deployment-local" |
| Observability | "Add spans and metrics" |
| Accepted risks | "Reopen all with a fix" |
| Outside Recovery | "Delete fixtures, hand off Imports" |

Limits that still apply:

- Each migration has a reversing Down and exactly the scope in its question. Any other DDL needs a new authorization.
- An adopted sentence changes only as its unit's block says. If implementing a unit shows that another adopted sentence contradicts it, do not edit that sentence: add a labelled proposed block and ask.
- If the new thread wants to confirm an approval, it asks the maintainer. A record in a file is evidence of what was answered, not a new permission.

## 3. Rules that bind this work

The repository's `AGENTS.md`, `internal/AGENTS.md` and `tools/AGENTS.md` govern. Read the nested files before editing a subtree. The points below are the ones this effort has tripped over.

**Scope and authority**

- Tests, generators, runtime metadata and release evidence never read `docs/` or specification prose.
- Never hand-edit generated paths (`tools/generated_artifact_policy.json`), `go.sum` or lockfiles. Change the authored input and run `make generate`.
- Use public Make targets from the repository root for all verification. Direct `go build`, `go vet` and `gopls` are for iteration only.

**Tests**

- New checks go inside test functions the catalog already registers. Do not add a top-level `Test…` function or rename a test or a `t.Run` title without a catalog change: an unregistered check is not run.
- A passing run keeps no subtest output. Prove every new check once with a mutation run (§4.4).
- Never run an unfiltered `go test` in a fixture package. To compile tests without running them: `go test -c -gcflags=-e -tags cartulary_harness -o /dev/null <pkg>`.
- Verify with the smallest rows that cover the change. State the concrete reason before any broad run. After a failure, find the cause before rerunning, and do not rerun a full suite automatically.
- Do not rerun `make ci` or `make release-check` until every known issue has passed in a targeted run alone.

**Shared checkout**

- Other sessions work in this same checkout. They edit Imports files and run Imports rows, some of them timing measurements. Before starting a run or a mutation window, check for their runs (§4.5). Never stop a run you did not start.
- A harness unit reads the working tree as it launches. While a run of yours is in flight, edit only Markdown.
- Do not use `git stash`, `git checkout` or `git restore` on this tree. Compare with `git show HEAD:path` in a scratch directory.
- Search with `git grep --untracked`, options before the pattern and the pathspec after `--`. `grep -r` from the root walks 30 GiB of results.

**Documentation**

- Documentation-only changes use `make lint-markdown` and nothing else. Compare the spec-trace counts line before and after and explain any difference.
- Do not create a new file without first checking that the path is absent.

**The maintainer's design principle**

- Prefer the fix after which the hazard cannot arise. A design that needs a guard or a caveat to stay safe is treated as the defect.
- No backup made before a format change needs to stay restorable (decision of 2026-12-06). Report the effect each time.

## 4. Working method

### 4.1 Harness commands

```bash
make test-slice OWNER=module.recovery
```

```bash
make test-slice OWNER=module.recovery ROWS=<row_id>,<row_id>
```

```bash
make lint CHECK=go
```

```bash
make lint CHECK=backend-boundary
```

```bash
make source-check CHECK=schema
```

```bash
make source-check CHECK=generated
```

```bash
make test-affected TARGET=check CHANGES=<file> JSON=1
```

- `test-slice` takes exactly one of `OWNER`, `SUITE`, `OPERATION` or `AFFECTED`. `ROWS` narrows an owner.
- A run writes `.cartulary/test-results/<run-id>/`. Read `run-summary.json` (`status`, `unit_counts`, `cache`), then `unit-logs/<unit>/stderr.log`, where failures are marked `[GO FAILURE]`.
- A unit served from the exact-input cache did not execute. Say so when reporting.
- `make lint CHECK=backend-boundary` also checks SQL: every statement form needs a grammar entry and a policy grant. A new session command or a new relation in a query fails it until both exist. The grammar has a registered test, row `harness.command_surface.behavior.owner_boundaries`.

### 4.2 Direct Go iteration

```bash
export GOFLAGS= GOWORK=off GOENV=off CGO_ENABLED=0 GOPROXY=off GOMODCACHE=$HOME/.cache/cartulary/go/mod GOCACHE=$HOME/.cache/cartulary/go/build PATH=$HOME/.local/go/bin:$PATH
```

Then `go build ./internal/...`, `go vet -tags cartulary_harness <pkg>`, `gofmt -l <dir>` and `~/go/bin/gopls imports -w <one file>`. An `undefined: productionServerProfile` error in `internal/app/server/server_test.go` under that tag is a build-tag artifact and not a defect.

### 4.3 Finding the catalog row of a test

Rows live in `tools/test_families/<owner>.json`. A row object has a `row_id` and names its test functions. Search the owner's file for the test function name and read the enclosing `row_id`. Rows used so far:

| Row | Carries |
| --- | --- |
| `module.recovery.process.canonical_operator_process_evidence_maps_the_imp_9808fdd4e9` | Five tests in `internal/modules/recovery/operatortest/operator_process_test.go`: `TestCanonicalOperatorBackupCreate_Process` (which holds the prune checks), `TestCanonicalOperatorBackupInspectLatest_Process`, `TestCanonicalOperatorRestoreLatest_Process`, `TestCanonicalOperatorRestoreVerifyLatest_Process` and `TestCanonicalOperatorRestoreVerifyDue_Process` |
| `module.recovery.integration.restore_readiness_selects_the_latest_retained_su_e71d710085` | `TestRestoreProjectionRebuildReceivesStructuredRequest` (restore read counts) |
| `module.recovery.unit.current_capture_and_restore_use_the_exact_genera_c1e3f0dafe` | `TestCurrentCaptureRestoreUsesExactCatalogAndCodecs_Unit` (export read counts, export bound) |
| `module.extensions.integration.real_staged_object_recovery_inventory_selects_sn_6ddc5dc4a3` | `TestExtensionRecoveryCaptureRejectsInvalidBytes_Integration` in `internal/app/recoveryassembly/extension_inventory_integration_test.go` (capture with a real database) |
| `module.reference_data.integration.canonical_persistence` | Reference Data capture, restore and the retention guard |
| `app.server.process.a_running_server_exposes_no_public_http_or_web_s_2934cde8e0` | `internal/app/serverprocess/recovery_sentinel_test.go` |
| `module.networkflow.integration.saved_graph_lifecycle_v2`, `module.reportcomposition.integration.preview_reporting_delegation_ecdd2bc64a`, `module.reporting.integration.current_snapshot_workers_enforce_initiating_auth_ae8ac370b2`, `module.reference_data.integration.unregistered_generic_dataset` | Other owners' tests that back up and restore through `internal/testutil/appsupport` |

### 4.4 Mutation run

1. Confirm no other `make` run is active (§4.5).
2. Copy the product file to a scratch directory. Register a shell `trap … EXIT` that copies it back and compares with `cmp`.
3. Apply the mutation with an exact-string replacement that asserts one match.
4. Run only the rows that carry the check. Read the failure line in `unit-logs/*/stderr.log`.
5. After the run, confirm the file equals the copy. Never leave the turn with a mutated file.

A check is proven only if the mutated run fails with the check's own message. One check in this effort passed under mutation and was vacuous (§12, item 3).

### 4.5 Checking for other runs

```bash
ps -eo pid,etimes,args | grep -E "^ *[0-9]+ +[0-9]+ make "
```

Anchor the pattern at the start of the argument string, as above, so the waiter cannot match itself. To wait, poll that condition in a background command and start the run when it clears.

## 5. What the finished workstreams left in the code

The remaining work builds on these. The §10 rows of the tracker give the full record.

**Package layout, `internal/modules/recovery`**

| File | Holds |
| --- | --- |
| `backup_stream.go` | Schema constants, `Snapshot`, `SnapshotRepository` (`WithinCapture`), document types, digest helpers |
| `object_inventory.go` | `ObjectMember`, inventory providers and catalog, `validateObjectMember` |
| `capture_service.go` | `CaptureService`: `Capture`, `captureSnapshot`, `captureStoredObjects`, unit and manifest writers |
| `restore_service.go` | `restoreService` (unexported), unit decoder, manifest validators |
| `verified_backup.go` | `VerifiedBackup` |
| `verification.go`, `restore_verification_artifact.go` | Verification service, artifact and basis |
| `catalog.go`, `restore_admission.go`, `transfer.go`, `captured_transfer.go`, `store.go`, `target_state.go` | Selection, admission, export, bundle, metadata store, control tables |
| `application/` | `operation_lock.go`, `restore_pipeline.go`, `restore_latest.go`, `restore_due.go`, `portable_restore.go`, `prune.go`, `transfer.go`, `backup_create.go`, `evidence.go`, `failure_classification.go`, `types.go` |

**One Recovery session (WS-61).** The operation lock is a session-level advisory lock on one connection taken out of the pool (`recoveryassembly.OpenLockSession`). The lock is also the operation's database handle:

- `service.acquireOperationLock(ctx, pool)` returns the lock. `lock.store()` is the Recovery metadata store on the lock's connection, `lock.journal()` the journal, `lock.assertHeld(ctx)` the liveness check before a storage step, `lock.release()` the end.
- Journal admissions, succeeded terminal records, the candidate register, backup publication, verification runs and disposal commit through the lock. A failed terminal record goes through the pool.
- A source check allows only `operationLock.store` and one named unlocked reader to build a Recovery store (`application/failure_classification_test.go`). New code that needs the store takes the lock.
- The session runs one transaction at a time and refuses a second.
- `restore latest` and `restore-verify latest` hold the journal's per-ID lock from their "ID unused" check until their admission commits.
- A statement that fails because the session ended is reported as `operation_lock_unavailable`.

**One restore pipeline (WS-60).** `service.runAdmittedRestore(admitted, runner, verified, identity, restoreSteps{admit, settle, refused, run})` in `application/restore_pipeline.go` runs `restore latest`, `restore-verify latest`, each due attempt and `restore bundle`. Progress goes through `reportProgress(progress, phase, done, total)` and `phaseProgress(progress)`, and each phase is emitted when its work starts. WS-67 instruments here.

**One verified backup (WS-62).**

- `BackupCatalog.VerifyBackupSet(ctx, backupSet)` returns a `*VerifiedBackup`. `IntactRetainedBackup` and `RestoreCandidateBackup` return one too.
- `VerifiedBackup` has `BackupSet()`, `GenerationIdentity()` and `Restore(ctx, target, phases)`.
- `StreamingBackupStorage.ResolveArtifactStream(ctx, identity, dst)` authenticates by plaintext identity and returns the envelope proof it read. `ReadArtifactStream(ctx, proof, dst)` is the pinned consuming read.
- `recovery.NewRestoreRunner(extensionBackups, stateCatalog)` holds no backup storage. `recovery.NewRestoreVerificationService(repository, runner, storage)` takes the storage its artifact is written to.
- `ExportTransfer(ctx, verified, release, now, destination)`; the 16 MiB manifest bound is applied to the verified value before any destination write or source copy.
- Measured reads: `restore latest` reads each unit and object envelope twice and each of six manifests once. Export reads each source envelope twice and each staged member once.

**Capture in two phases (WS-63).**

- `SnapshotRepository.WithinCapture(ctx, snapshot, stored)` runs `snapshot` inside the repeatable-read, read-only transaction, commits, then runs `stored`. The Reference Data retention lease is taken before the transaction and held until `stored` returns.
- An `ObjectMember` has exactly one reader. `Open(ctx)` is for a member held in a store and runs after the snapshot ends. `OpenInSnapshot(ctx, snapshot)` is for a member whose bytes are database rows and runs inside it. The two Imports families, `imports.source_streams` and `imports.committed_sources`, use `OpenInSnapshot`.
- `internal/modules/reference_data/byte_retention.go`: the guard's two lock statements take no parameters and are sent with `pgx.QueryExecModeSimpleProtocol`. Do not add a parameter or a second statement to the lease transaction without rerunning the session check in the Extensions capture row.

**Operator process checks added (WS-68, in `TestCanonicalOperatorRestoreVerifyLatest_Process`).** A trigger on `restore_verification_runs` makes the run record fail; a read-only `restore_verifications` directory makes the artifact store fail. Both expect `verification_failed` / `attestation_update_failed` with exit 4. Both pass `--operation-id`, which is the run ID. The first also asserts that the stored artifact stays under the run's key as a leftover: **WS-65 changes the key depth, so that assertion's path and the earlier glob `restore_verifications/*/restore_verification.json` in the same test must follow.**

## 6. Step 1: adoption edits

Documentation only. Verify with `make lint-markdown`.

Five proposed blocks are in the Core documents. Find them with:

```bash
git grep -n "Proposed, not adopted" -- docs/spec
```

| Unit | Block | What the block says to do |
| --- | --- | --- |
| SA-14 | Core 01, "prune leftover rule, unit SA-14 (REQ-01-573)" | Step 3 reads: "remove only leftovers under a `backup_set_id` that this database's backup candidate register holds: every artifact when no published `backup_set` names it, and otherwise every restore-verification artifact that is not restore-verification evidence under REQ-01-578;". The paragraph after the list gains: "A leftover that cannot be listed or removed MUST NOT prevent steps 4 and 5. The operation completes them and then fails with `code='backup_prune_failed'` and `reason_code='artifact_sweep_failed'`." The first change **replaces** the adopted words of step 3 from "and otherwise" to its end. |
| SA-14 | Core 01, "verification artifact key, unit SA-14 (REQ-01-578)" | Insert: "The storage key of a `cartulary.restore_verification.v5` artifact names its `verification_attempt_id` and its result, so evidence is told from a leftover without reading the artifact." Additive. |
| SA-15 | Core 01, "deployment-local recovery journal, unit SA-15 (REQ-01-596)" | Insert: "The operator recovery journal is Recovery-owned recovery metadata of the same kind. Rows are only appended. Backup capture excludes it, and restore and restore-verification reset never read or write it, so a restored database holds no other database's journal." Additive. |
| SA-15 | Core 04, "deployment-local recovery journal, unit SA-15 (REQ-04-113)" | Insert: "The journal is deployment-local. A restored deployment starts with no journal rows, and an operation ID that only its source deployment journaled is unused there. The Recovery role holds `SELECT` and `INSERT` on the journal and nothing else (`table_append_only`, REQ-04-153)." Additive. |
| SA-16 | Core 01, "canonical bytes of Recovery documents, unit SA-16 (REQ-01-648)" | Insert the paragraph quoted in the block: three document families (§8.4 of this file summarises them). Additive. |

Procedure, modelled on the SA-12 and SA-13 adoptions (tracker §18.10 and §19.9):

1. Read each block in full. Apply exactly the text it quotes, at the place it names, and delete the block. Change no other adopted line.
2. In Core 00 (`docs/spec/00_document_set_status_and_precedence.md`), add a §1 paragraph per unit that quotes the maintainer's answer, and a ledger row. The SA-13 paragraph begins "The maintainer's 2026-12-10 answer "Yes, SA-13" adopts unit SA-13"; its ledger row is "Recovery latest selection". Another session edited Core 00 in commit `703949210`; work from the current text.
3. SA-14's step-3 change replaces adopted words. Check how Core 00 records a replacing unit (the SA-12 adoption amended the same step) and add the later-records entry that convention requires.
4. The Iteration 8 plan also named REQ-01-647, REQ-04-153, a required-table count and a Core 00 note on SA-10 as places SA-15 touches. The drafted blocks do not cover them. Read those sentences. If one now contradicts the adopted unit, add a proposed block and ask; do not edit it.
5. OT-1 is not in the NLSpec yet. Tracker §21.10 is the whole unit: eight items, with the span text, lifecycle text and criterion OTEL-AC-026D quoted. Write them into `docs/opentelemetry-instrumentation-nlspec.md`. Items 1 and 2b replace adopted wording; the others are additive. Record the adoption in Core 00 as for the others.
6. Check whether Appendix F (`docs/spec/F_source_traceability_matrix.md`) needs a row for any new identifier.
7. In the tracker: add an adoption subsection, mark T-078 done, and note in RB-030 to RB-033 that the text is in.
8. `make lint-markdown`. Counts before these edits: requirements 1625, criteria 673, pairs 11560, findings 0.

## 7. Step 2: WS-65, prune by evidence keep-list (G-59, T-084)

Gap text: tracker §21.3, G-59. Adopted text: SA-14.

**Today.** `application/prune.go`:

- `backupPrune` selects the newest intact set, calls `sweepLeftovers`, then `disposeExpiredBackupSets`. A sweep error returns before disposal.
- `sweepLeftovers` lists the IDs under `backup_sets/`, reads the register through `lock.store().RegisteredBackupCandidates`, and removes the whole prefix of an unpublished registered set. Under a published set it lists the run IDs under `restore_verifications/` and removes each run prefix that has no run row (`RecordedRestoreVerificationRuns`). It stops at the first error.
- The artifact key is built in `verification.go`: `RestoreVerificationRunPrefix(backupSetID, runID) + "/restore_verification.json"`.
- A child of the verification prefix that is not a canonical run ID is kept (a WS-53 decision that SA-14 reverses).

**Change.**

1. **Key.** `backup_sets/<set>/restore_verifications/<run>/<pass|fail>/restore_verification.json`. The artifact's own result tokens are `pass` and `fail`. A run row's `verification_state` is `verified` or `failed`.
2. **Keep-list.** Under a published set, keep exactly the entries that recorded verification state names: for each run row of that set, the artifact under the result that matches the row's state. Remove everything else under `restore_verifications/`. One rule then covers an unrecorded run, a `pass` artifact beside a `failed` row, an artifact under today's key and a child that is not a run ID. Derive the keep-list only from run rows read through `lock.store()`.
3. **Old names outside `restore_verifications/`.** Tracker §18.6 records verification artifacts under older names. Decide from the adopted sentence which entries under a published set are restore-verification artifacts, and record the decision.
4. **Independence.** Sweep per registered set and continue past a set that cannot be listed or removed. Run steps 4 and 5 regardless. If any leftover could not be listed or removed, the operation then ends failed with `backup_prune_failed` / `artifact_sweep_failed` (`FailurePruneArtifactSweep`, already mapped in `internal/app/operator/internal/recoverycli/cli.go`, exit 4). Decide what the failed result reports about sets it did dispose of, and record it.
5. **Readers of the key.** `verification.go` (`clearRunArtifacts`, `writeRestoreVerificationArtifact`, `updateAttestation`), the bundle capture and export paths if they copy verification artifacts, and tests that glob the old depth. The result's `artifact_refs` are unchanged (`restore_verification:<run>`).
6. **A residual from WS-61 to settle here.** `restore-verify latest` reuses its operation ID as its run ID on a retry. A prune that has lost its lock can still finish the one deletion it had started, and that deletion could remove a run prefix the retry wrote in the same instant. Decide whether the new key removes this, and say so.

**Effect to report.** The first prune after this change removes verification artifacts stored under today's key. Their run rows stay.

**Tests.** The prune process checks are in `TestCanonicalOperatorBackupCreate_Process` (`operator_process_test.go`, around the `"backup", "prune"` calls). Unit-level coverage is in `backup_metadata_store_test.go`, `verification_attestation_internal_test.go` and `recoverycli/cli_test.go`. Add, inside registered tests and each proven by mutation:

- each of the three leftover kinds is removed and recorded evidence is kept;
- a prune with one leftover that cannot be removed still disposes of an expired set and ends failed with the code above.

**Done when.** G-59's criteria hold, both lints pass, and `make test-slice OWNER=module.recovery` and `OWNER=app.operator` pass.

## 8. Step 3: WS-66, the generation change (G-60, G-61, G-62, T-085)

The widest change. It alters the recovery-state catalog digest and the bytes of every Recovery document, once. Do the three parts in the order below and verify between them. Each part can be dropped alone if it proves unworkable; say so and stop that part.

### 8.1 G-61: the journal becomes deployment-local

- `internal/modules/recovery/recovery_state.go` declares `operator_recovery_journal` with `recoverystate.AuthoritativeTables`. Move it to the recovery metadata the control tables use.
- `internal/modules/recovery/target_state.go`: `ControlTableNames()` lists the tables that capture, restore and verification reset never touch. The journal joins it. That list is what keeps a table out of restore's truncation.
- `tools/harness/generated-artifacts/generate-maintenance-sql.mjs` carries a list that must match `ControlTableNames`.
- Regenerate with `make generate`. Outputs that change include `contracts/recovery/fixtures/recovery-state-catalog.v3.json` (the journal's entry becomes `recovery_metadata` / `excluded_recovery_metadata` / `ignore`, like `recovery_backup_candidates`), `internal/platform/maintenancequery/catalog_generated.go` and `internal/gen/contractrecovery`.
- The harness database reset no longer clears the journal. Tests that count journal rows must select by operation ID.
- Run `make source-check CHECK=schema` and `CHECK=generated`. Sweep hand-built fixtures and test SQL for the table.

Effects to report (the full list is in tracker §21.3, G-61):

- No backup made before this change restores. None exist.
- A restored deployment starts with an empty journal, and operation IDs journaled before the backup are usable again there.
- `restore latest` writes its terminal record in the source, so the restored deployment holds no journal row of its own restore.
- Restored audit entries for recovery have no journal rows behind them.
- A restored deployment no longer removes its predecessor's leftover export stages.

### 8.2 Migrations 42 and 43 (G-60, and the grant half of G-61)

Models: `db/migrations/00039_recovery_target_local_state.sql`, `00040_recovery_backup_candidates.sql`, `00041_restore_verification_run_measurements.sql`. Files use `-- +goose Up` and `-- +goose Down`.

| Migration | Owner | Up | Down |
| --- | --- | --- | --- |
| `00042_…` | Recovery | `REVOKE UPDATE, DELETE, TRUNCATE ON TABLE public.operator_recovery_journal FROM cartulary_recovery` (today's grant, in `00004_recovery.sql`, is `INSERT, SELECT, UPDATE, DELETE, TRUNCATE`). Insert a `recovery_backup_candidates` row for every `backup_sets` row that has none. | Restore the grant. Decide and document what Down does with the inserted register rows; the register is append-only for the Recovery role. |
| `00043_…` | deployment_admin (it owns `backup_sets`) | Foreign key from `backup_sets.backup_set_id` to `recovery_backup_candidates(backup_set_id)`, which is that table's primary key. | Drop the key. |

Points to settle before writing them:

- **Order.** 8.1 must be in place before 42: restore and verification reset truncate and refill the journal as the Recovery role today, which is why the same revoke was left out of migration 39 on 2026-12-09. 42 must precede 43, which relies on the backfill.
- **Register columns.** `recovery_backup_candidates` has `backup_set_id`, `operation_id` and `allocated_at`. The backfill needs values for all three; choose them from the set's own row and record the choice.
- **Access class.** A grant must match an access class of Core 04 REQ-04-153. The journal's class becomes `table_append_only`. The ownership manifest, the migration generator's class sets (`tools/database-migrations/generate-catalog-projections.mjs`) and two class tests (in `platform.postgres` and `module.database_migrations`) project that.
- **Cross-owner key.** 43 is a key from a deployment_admin table to a Recovery table. Check the DDL policy for cross-owner foreign keys before writing it.
- **Migration comments** must not name their own number; the DDL policy regex rejects that.
- **Down proof.** Downs above 29 never run in registered tests. Do a one-off Up and Down proof inside a registered migration test, with no temporary tables, comparing the catalog without column positions.
- **Fixtures.** After 43, every path that publishes a set without `backup create` must insert the register row first. `Store.createCapturedBackupSet` (`store.go`) is the one insert path in product code; `seedOperatorRecoveryBackupSet` and `backup_metadata_store_test.go` are known fixtures. Planning estimated about ten.
- **The assertion goes.** Remove the "published implies registered" assertion and its comment (see the comment above `sweepLeftovers` in `application/prune.go` and its callers).
- **Number.** Confirm 42 and 43 are still free when you start; another session may have added a migration.

Done when (G-60): the migration test proves Up and Down for both; inserting a set with no register row fails in the database; leftovers under a set published before migration 40 are swept. Done when (G-61): a restore and a verification reset leave the target's journal untouched; `UPDATE`, `DELETE` and `TRUNCATE` by the Recovery role fail.

### 8.3 Reminder on developer databases

After 8.1, 8.2 and 8.4, a developer database that holds older journal rows, target markers or backups needs a reset. `make db-reset` and the object-store reset are destructive. Do not run either without the maintainer's explicit confirmation.

### 8.4 G-62: canonical bytes

Adopted SA-16 defines three families:

| Family | Encoding | Documents |
| --- | --- | --- |
| Stored in a backup set, and the preimage of any digest over it | `extension_registry_canonical_json_v1`, with its final LF. Implemented by `canonicaljson.MarshalExtension` and `CanonicalizeExtension` (`internal/platform/canonicaljson/extension.go`). | Integrity manifest, PostgreSQL snapshot artifact, object-store manifest and summary, header and trailer lines of a snapshot unit, restore-verification artifact, verification basis, recovery-state catalog |
| Row line of a `cartulary.postgres_snapshot_unit.v1` unit | The same member-order, string and whitespace rules, with each number kept in the exact lexical form PostgreSQL produced | Every row line |
| Deployment-local record | RFC 8785: `canonicaljson.Marshal` and `Canonicalize` (`canonicaljson.go`) | Journal payloads, target marker, target binding identities, portable transfer manifest, portable journal records |

What planning found (tracker §21.5, "WS-59 inventory finding"):

- Recovery serialises three ways today. Fifteen digest-bearing call sites use Go `encoding/json`, which no specification defines.
- Row lines come from `to_jsonb` and hold fractions and exponents. The first form rejects them and RFC 8785 would round them (`canonicaljson` writes numbers as IEEE doubles). So the row-line profile needs a new encoder path that passes number text through unchanged.

Sites that use `encoding/json` today, from `git grep --untracked -n "json\.Marshal(" -- internal/modules/recovery internal/app/recoveryassembly ':!*_test.go'`:

| File | Lines (2026-12-10) | What |
| --- | --- | --- |
| `backup_stream.go` | 192, 196, 207, 220 | Canonical and digest helpers |
| `capture_service.go` | 210, 439, 567 | Manifest, unit record line, JSON artifact |
| `restore_verification_artifact.go` | 39, 201 | Verification basis, artifact |
| `application/target_admission.go` | 181 | Target marker |
| `internal/app/recoveryassembly/evidence_repository.go` | 353 | Journal admission payload |
| `target_bindings.go` | 61, 66 | Target binding identities |
| `streaming_encryption.go` | 520, 521 | Strings inside the envelope's authenticated data |

The last row is **not** named by SA-16: the envelope is not one of the listed documents. Leave it unless the adopted text is read to cover it, and say which reading you took.

Readers must change with writers: every place that recomputes a digest or checks canonical form (`strictDecodeJSON`, the manifest validators in `restore_service.go`, the journal payload readers in `evidence_repository.go`).

Two findings sit beside this and are not part of SA-16. Report them; do not fold them in silently:

- `contracts/recovery/index.json` declares a canonicalization token, `cartulary.recovery_canonical_json.v1`, that nothing defines.
- The journal admission payload's reader checks stored bytes against `payload_sha256` but does not reject non-canonical bytes, unlike the terminal payload's reader.

Done when (G-62): no Recovery document is encoded with `encoding/json.Marshal`; a row holding a `bigint` above 2^53 and a 30-digit `numeric` round-trips exactly; frozen fixtures are regenerated through Make.

Effect to report: bytes and digests of every listed document change. Schema identifiers and JSON values do not.

### 8.5 Verification for WS-66

- `make generate`, then review what changed.
- `make source-check CHECK=schema` and `CHECK=generated`; rerun `CHECK=schema` after any later `make generate`.
- `make lint CHECK=go`, `make lint CHECK=backend-boundary`.
- The migration rows of `module.database_migrations`, with the one-off Up and Down proof.
- `make test-slice OWNER=module.recovery`, `OWNER=app.operator`, `OWNER=module.reference_data`, and the other-owner rows of §4.3.
- `go.mod` is not expected to change. If it does, most units re-key; follow the repository's format-library re-pin procedure.

## 9. Step 4: WS-67, operator telemetry (G-63, T-086)

Adopted text: OT-1, tracker §21.10, once written into the NLSpec in step 1.

**What to build.**

- Scope `cartulary.recovery`, registered beside `ScopeReferencePack` in `internal/platform/telemetry/accessors.go`.
- One span per operator invocation, named `recovery.<operation>` for the eight operation tokens, and one child span `recovery.phase` per progress phase entered. Internal spans, no links or events.
- One histogram, `cartulary.recovery.operation.duration`, in seconds, with only `cartulary.operation` and `cartulary.result` (metric names live in `internal/platform/telemetry/registry.go`).
- Attributes are closed tokens only: `cartulary.operation`, `cartulary.phase`, `cartulary.result`, `cartulary.error_code` and `cartulary.error_class`. No identifier, path, endpoint, key or message text. Use `telemetry.SafeAttributes` (`privacy.go`). `reason_code` is not emitted.
- The target lease's release error, discarded today, is recorded on the operation span with the new error class `target_release_failed`.
- The operator process bootstraps telemetry only for a Recovery command, after configuration load and before the operation starts, and shuts it down once after the terminal result is written, flushing for at most `telemetry.shutdown.flush_timeout_ms`.
- A bootstrap, instrument, export or flush failure changes no result, exit code, journal record or progress record. With exporter kind `none`, no network connection is opened.

**Where.**

- Pattern to follow: `internal/app/referenceassembly/telemetry.go` and its test.
- Bootstrap: `telemetry.Bootstrap(ctx, cfg, deploymentProfile, env, opts...)` and `Runtime.Shutdown` in `internal/platform/telemetry/bootstrap.go`.
- Operator: `cmd/operator/main.go`, `internal/app/operator/operator_recovery.go`, `internal/app/operator/internal/recoverycli/cli.go`.
- Instrumentation point: the progress reporter of §5. Recovery itself should receive an observer; it should not import the telemetry SDK.
- The closed-token registries have typed projections outside Go. Find them by searching `contracts/` and `tools/` for `cartulary.reference_pack`, and add the Recovery scope, metric, phase and operation tokens wherever the Reference Pack ones appear.

**Open point, to settle first.** `telemetry.Bootstrap` requires a resolved-claim identity, and the operator holds only requested claims. The OT-1 draft says WS-67 resolves the identity through the same extension plan resolution the server uses, and that if the plan does not resolve, the operator starts no telemetry and the command proceeds.

**Done when (G-63).** A captured-export test shows the spans and the histogram for a successful and a failed operation, with only allowlisted attributes. `make otel-conformance` and `make test-slice OWNER=platform.telemetry` pass, with both lints and the Recovery and operator slices.

## 10. Step 5: WS-68, the rest of the test gaps (G-66, T-087)

State of tracker §20.6 after the work so far:

| Gap | State |
| --- | --- |
| Backup published inside the selection window | Closed (WS-62 row) |
| Operator binary through a failing artifact store and a failing record | Closed (WS-68 row) |
| Export bound | Closed with a narrower claim (WS-62 row) |
| Two targets on one backup root | Struck; coverage exists |
| Object manifest over 1 GiB | Kept: the test database is on a 1 GiB tmpfs |
| A real `imports.source_streams` member is never backed up in a Go test | **Open**, found during WS-63 |

To do:

1. The prune tests of §7, with WS-65.
2. The open capture gap. `TestExtensionRecoveryCaptureRejectsInvalidBytes_Integration` already captures a real committed import source (two chunks, `import_committed_source_blobs` and `import_committed_source_chunks`), which needs no parent rows. A session source needs an import session, an incident and a user. Prefer seeding those rows in that same registered test over editing Imports test files, which another session is changing. If the seeding cost is out of proportion, record the gap as kept with that reason.
3. Not proven end to end, recorded in the WS-61 row: the operation ID reservation is proven at the journal repository with a real lock session, not with an operator `restore-verify due` run racing a restore. Add the process check if it is cheap; otherwise leave the record as it is.

## 11. Step 6: WS-69, validation and closure (T-088)

Order:

1. Size the change: `make test-affected` for `check` and for `ci`, compared by rows and not by unit IDs.
2. Run the `ci`-only rows the change reaches, by owner. After WS-61 these were three Recovery browser rows and two operator rows.
3. `make test-slice SUITE=beyond-check` (about 17 minutes, every browser cohort).
4. One `make check`.
5. One `make release-check`. The stated reason: release evidence code (`tools/packagerecovery`, the operational-recovery smoke) changed in Iteration 4 and again here, and only this target runs it.
6. A separate `make ci` only if the plans show rows that `check` plus `beyond-check` do not cover; then run that difference by owner.

Rules for this step:

- Fix and pass each failure in a targeted run before any rerun of a broad target.
- The full check covers the whole uncommitted tree, including other sessions' Imports edits. A failure there may not be this effort's; diagnose before attributing.
- Check machine uptime before judging `release-check` timing; its smokes run about a fifth slower after four days up.

Closure:

- Tracker §§9 to 12 final. Every §20 entry has its disposition (§21.2 lists the intended ones). T-084 to T-088 marked. The §10 log has a row per workstream with run roots.
- Core 00 holds the four adoption records (step 1).
- Final report per `AGENTS.md`: substantive changes; each command with its result and run root; skipped checks with reasons; for a failure, the target, the summary artifact and its relation to the change; the effects of §13.

## 12. Findings from the first half that are easy to repeat

1. **A lingering snapshot is invisible in code review.** pgx sends a statement with arguments over the extended protocol, and PostgreSQL then keeps the statement's portal and its snapshot until the transaction's next statement. An idle transaction that ran one parameterised `SELECT` holds back vacuum. A statement without arguments, or with `pgx.QueryExecModeSimpleProtocol`, does not.
2. **The Recovery role cannot read other sessions' `state`, `query` or `backend_type` in `pg_stat_activity`.** Its pool runs under a group role. `backend_xmin`, `backend_xid` and `usename` are visible. A filter on a hidden column silently matches nothing.
3. **That is how one check became vacuous.** A session check filtered on `backend_type` and passed under the mutation that should have failed it (`20261210T220507Z-p3768`). Only the mutation run showed it.
4. **A test that names a table must be run before it is trusted.** One new check locked `recovery_target_control`, which does not exist; the table is `recovery_target_state`.
5. **No Go test backed up an object the database holds** until WS-63 added one. Coverage of a changed path is worth checking with a mutation, not by reading.
6. **Capture does not check that every inventoried member reached the manifest.** Membership follows from `Open` and `OpenInSnapshot` being exclusive. If a third kind of reader is ever added, that needs a check.
7. **Delegated agents** adapted test files well under these limits: no `make`, no `go test`, no Docker, no nested agents, compile-only verification. One of their fixtures verified a backup twice per admission and reached into an unexported field; review what comes back.

## 13. Decisions already taken, and effects to report

Decisions the Iteration 8 plan took, which the maintainer saw and did not change (tracker §21.7):

1. After a lost lock, a failure record may be written on an ordinary connection. A success record may not.
2. The target's `restoring` state stays before journal admission (Core 01 REQ-01-648).
3. On a restored deployment, operation IDs from before the backup are reusable, and its own restore is journaled only in the source.
4. The first prune after G-59 removes verification artifacts stored under today's key.
5. Row lines keep exact numbers; backup-set documents use the Extension registry form; deployment-local records use RFC 8785 (as revised in SA-16).
6. An operation continues when its progress reader goes away.
7. Telemetry carries closed tokens only.

Kept, with reasons (tracker §21.4): a killed export's stage in a parent never exported to again; the longer lock hold of `restore latest` and `restore-verify latest`, which SA-13 requires and WS-62 shortened; older backups do not restore; folding the portable journal into the operator journal was not chosen.

Effects the final report must state: those of G-59 (§7), G-61 (§8.1) and G-62 (§8.4); that no backup made before the generation change restores; and that developer databases need a reset that only the maintainer may order.

## 14. Outside this effort

- The Imports apply-margin investigation ran as its own session and produced commits `c062e106e` and `703949210`. Its other Imports edits in the working tree are uncommitted and are not this effort's.
- `git status` shows nine or more modified Imports test files and several Imports product files from other sessions. Leave them alone. The one Imports change of this effort is two lines in `internal/modules/imports/recovery_inventory.go` (`Open` became `OpenInSnapshot`).
