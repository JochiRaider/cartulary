# Test Execution Efficiency Remediation Plan

**Status.** Active remediation tracker, last updated 2026-11-30. Phases 1 to 9 are closed and handed off. Phase 8's work is commit `f67cebedb`; Phase 9 ([Section 18](#18-phase-9-plan--boundary-coverage-diagnosis-and-web-closures)) is validated and handed off in 18.17, and its work is commit `c140d8180`. Of the plan's steps, P9-6 stopped at its gate (18.15): the owner chose the root fix for G111 (18.16) over the workspace split, which stays open with G109 and G110. Phase 10 ([Section 19](#19-phase-10-plan--one-reuse-rule-and-one-home-per-fact)) was approved by the owner on 2026-11-29, with the direction to carry every step through validation and handoff: it plans one reuse rule for every unit kind, one home for each harness fact, and reusable browser cohorts, Vitest files and analysis verdicts behind measured gates. P10-0 to P10-7 and P10-10 are done (19.8 to 19.15, 19.17), P10-8 stopped at its gate (19.9) and P10-9 at its spike (19.16); the phase is validated and handed off in 19.17, uncommitted over `c140d8180`. `check` runs in about 430 s, `ci` in about 1,180 s, and an unchanged `check` in 45 s ([Section 3](#3-principles-and-targets)).

**Phase 4–7 history.** The Go-planned `check` ran at 593–626 s graph wall from 2026-11-24 (1,341 s at the 2026-11-22 baseline). The release redesign took quiet measurement out of `ci`, which then ran in 1,618–1,735 s (3,279 s in `ws1-ci01`). Phase 4 ([Section 13](#13-phase-4-plan--daily-check-and-ci)) targeted the two everyday commands, `check` and `ci`, and the stability of `ci`, which had passed 3 of its last 11 runs. Phase 5 (Section 14) flattened the catalog and thinned Make. Phase 6 ([Section 15](#15-phase-6-plan--phase-5-residuals)) removed Phase 5's residuals (15.11). Phase 7 ([Section 16](#16-phase-7-plan--run-root-size-and-wall-time-margin), D35 to D53) cut run roots and wall time: P7-0 to P7-4 and G62 (16.6 to 16.12), the P7-5 replan (16.13), P7-5b to P7-5d (16.14 to 16.18), P7-5e closed without a change, P7-5f kept four browser lanes and three-token browser claims, P7-5g closed with G70 (16.19), and P7-6 validated the phase and fixed G71, G72 and G74 (16.20).

**Phase 1–3 history (2026-11-23).** All phase-1 work is committed. Phase 2 ([Section 12](#12-phase-2-plan--check-wall-clock)) landed G7 and G6; G6 brought the `check` graph wall from 1,022–1,157 s to under 900 s. In G17 (phase 3), G17b and G17c landed, G17a was not adopted, and disk stall was identified as the contention the failing tests hit. G17f withdrew A17 and added A18 (WAL compression, −22% container writes), and G17g bounded test-side waits by the test deadline. G17 is closed. G27 (heavy-row test work) is done: graph wall 800–840 s, the best recorded. G28 measured the disk flushes and, with owner-approved options A (session slides persist at most once a minute on every route) and C (Go test temp work in RAM), cut heavy work 14–27% and brought the graph wall to 702–710 s, the best recorded. The run now ends with a late-starting Vitest cohort (G29). `make distclean` on 2026-11-22 deleted every retained run, so the run IDs in Section 11 before that date are a record, not retrievable evidence.

The latest plan is [Section 19](#19-phase-10-plan--one-reuse-rule-and-one-home-per-fact), validated and handed off in 19.17; [Section 18](#18-phase-9-plan--boundary-coverage-diagnosis-and-web-closures) is the previous completed plan, and Sections 12 to 17 keep the records of Phases 2 to 8. Original framing: this document authorizes no implementation by itself.
Each specification amendment in [Section 8](#8-specification-amendment-ledger) needs
owner approval before its workstream starts. Workstream 0 is the only work that
needs no new decision.

## 1. Scope, Authority and Evidence Posture

| Item | Baseline |
| --- | --- |
| Goal | Reduce wall time and host resource use of `make check`, `ci` and `release-check`, plus the shared harness costs every graph target pays. |
| Checkout | `/home/jochi/code/cartulary`, branch `main`, HEAD `6712f0408` ("Increase default PostgreSQL heavy lane capacity") at baseline; HEAD `500e3bdda` on 2026-11-22. |
| Host | WSL2, 24 logical CPUs, 31 GiB memory. All timings below come from this host. |
| Authority | The [Testing Harness NLSpec](../testing-harness-nlspec.md) owns harness mechanics. Machine inputs (`tools/scheduler_resource_registry.json`, `tools/execution_topology_manifest.json`, `tools/harness_work_graph_owner.json`, schemas) are projections of it. Product test changes stay inside their owning module's NLSpec and Core sections. |
| Fixed constraint | TH-HARNESS-REQ-804 preserves `fsync`, full-page writes, synchronous commit, checksums and normal checkpoint behavior for harness PostgreSQL. No remediation below weakens durability. |
| Evidence | Retained runs `eff-base-check01` (2 heavy lanes) and `eff-heavy3-check01` (3 heavy lanes), both `make check HARNESS_DIAGNOSTICS=basic CARTULARY_HARNESS_CACHE_MODE=off` on commit `fa24d95f6`; ten earlier `check` runs (`slowrows-*`, `post1210-*`, `tcr-*`); `make target-plan` output for `test-fast`, `check`, `ci` and `release-check`; source inspection cited per gap. |
| Evidence limits | One run per treatment. The ten historical `check` runs varied between 1,077 s and 1,352 s. `ci` and `release-check` have no retained runs; their figures are authored planner estimates. Host-admission diagnostics retained 3,153 of 173,449 records in the baseline, so admission counts are samples. |

## 2. Measured Baseline

| Measure | 2 heavy lanes | 3 heavy lanes (current default) |
| --- | ---: | ---: |
| `check` graph wall | 1,341 s | 1,164 s |
| `check` outer command wall | 1,471 s | 1,290 s |
| Time before graph start | 6.7 s | 4.2 s |
| Time after graph end (retained-secret scan) | ~120 s | ~121 s |
| Heavy-lane work (17 units) | 2,589 s | 3,294 s |
| CPU-only units waiting more than 300 s to start | 197 of 239 | 199 of 239 |
| CPU-only ready-to-start wait, summed | 108,391 s | 143,766 s |
| Fixture acquisition, summed | 1,243 s | 1,391 s |
| Peak sampled RSS sum | 12.9 GB | 15.0 GB |
| Retained run root | 1.1 GB | 1.1 GB |

Additional facts:

- **Head-of-line blocking.** For the first ~600 s, 9–12 of 19 logical CPU tokens are held by PostgreSQL units waiting in physical host admission. The graph engine reserves logical claims and emits `started` before the unit enters the `host_admission` phase ([engine.go](../../internal/testutil/harnessruntime/engine.go) `admit` → `reserve`; [lifecycle.go](../../internal/testutil/harnessruntime/lifecycle.go) `host_admission`).
- **Admission deficits.** Sampled denials name `process` (1,386) and `postgres` (1,377). Each exclusive unit is charged once for its own claim and again for its PostgreSQL container, whose resident claim is 8 process slots and 1 PostgreSQL lane ([execution_topology_manifest.json](../../tools/execution_topology_manifest.json) `physical_resource_claims`). The pool is 76 process slots (4 × 19 CPU tokens) and 16 PostgreSQL lanes. Both run out at about 8 concurrent exclusive units.
- **Heavy-lane contention.** Moving from 2 to 3 lanes made heavy units run 21–27% slower, and restore or checkpoint rows up to 3× slower (`recovery.integration.reset_preserves_crypto_format_identity`: 42 s → 135 s).
- **Heavy work concentration.** Seven rows account for 45% of heavy-row time: `imports.integration.current_workflows` (226 s), `incidentbundles.integration.network_flow_portability` (194 s), `recovery.integration.attack_production_recovery` (138 s), `networkflow.integration.saved_graph_lifecycle_v2` (114 s), `incidentbundles.integration.attack_pack_portability_…` (114 s), `incidentbundles.integration.incident_bundle_export_and_import_…` (102 s) and `reportcomposition.integration.preview_reporting_delegation_…` (98 s).
- **Run-root composition.** 599 MB of each 1.1 GB root is `_shared/test-services`, mostly six copies of a 95,482,880-byte signed ATT&CK `container.pack` that reference-data test support deliberately writes ([dataset_fixture.go](../../internal/modules/reference_data/testsupport/dataset_fixture.go)). `unit-events.ndjson` is 159 MB and holds 110,873 `wait_started`/`wait_ended` pairs; one unit records 680 segments. Network Flow fixture materializations add up to 113 MB per fixture (38 directories per run).
- **Secret scan.** The post-graph scan walks the root on one thread and runs `bytes.Contains` once per secret per 64 KiB chunk ([harnesssession/scan_linux.go](../../internal/testutil/harnesssession/scan_linux.go)).
- **Temporary-directory leaks.** `~/.cache/cartulary/go/tmp` holds 52,843 `go-build*` directories and about 2,600 test temporary directories (3.5 GB), back to 2026-08-06. A clean `check` leaks about 20 directories from five `_Process` tests. The children re-execute the test binary and leave via `os.Exit`, which skips `t.Cleanup` ([publication_deadline_test.go](../../internal/app/server/publication_deadline_test.go)). The leaked directories contain test TLS private keys. Clean runs leak no `go-build*` directories; those come from interrupted runs.
- **Retention.** `.cartulary/test-results` holds 15,994 runs (122 GB). `make clean` removes all of them or none. The Go build cache is 182 GB, and nearly all of it was accessed within the last five days, so Go's own 5-day trim is working and the volume is real churn.
- **Aggregates (planned).** `ci` plans 506 units and adds 33 browser units (about 15,800 s estimated), including 4 quiet measurement groups (7,324 s). `release-check` plans 585 units, including 33 quiet measurement groups of about 1,831 s each (60,423 s). Quiet groups take the exclusive `host_activity` lock ([browser.mjs](../../tools/harness/scheduler/work-graph/browser.mjs) lines 395–396), so they run alone.
- **`ci` (measured, `ws1-ci01`).** Graph wall 3,279 s; outer 3,464 s, of which about 181 s follows the graph (scan and publication of a 1.4 GB root). 505 of 506 units passed; the failure is unrelated (G15). The four quiet measurement groups took 96 s in total, not the 7,324 s estimated. The host sat nearly idle instead: average admitted concurrency 3.9 units, 32% of CPU tokens in use, 3 or fewer units running for 2,000 of 3,279 s, and 27,061 unit-seconds spent waiting in host admission. At 2,000 s, 11 CPU-only units (no PostgreSQL) waited in host admission while 2 units ran. The critical path ends in `row:harness.release.behavior.package_readiness_contract` (4 CPU, 20 process slots), eligible at 0.8 s but started at 3,165 s after 2,976 s of graph-level waiting for CPU (2,822 s), process (783 s) and the quiet-measurement barrier (285 s). Summed fixture time was 2,817 s. `unit-events.ndjson` reached 305 MB, and the admission log kept 3,105 records and dropped 2,269,576, so it covers only the first 669 s.

## 3. Principles and Targets

Decision rules applied to every gap:

1. Fix the model that produces a symptom, not the symptom. Capacity should be stated explicitly, not emerge from arithmetic side effects.
2. Retained data must earn its bytes. Keep evidence needed to judge a result; keep bulk bytes only for failures.
3. Schema changes cut over. Older retained runs stay historical evidence and are not translated, matching the NLSpec's current-epoch reader rule.
4. Measure before and after every change with the protocol in [Section 9](#9-validation-protocol).
5. Durability, isolation scope and secret-scan coverage are not traded for speed.

Targets are hypotheses to confirm against measurements, not commitments. "Current"
was refreshed on 2026-11-30 from the Phase 10 validation (19.17): the paired
`check` (`p10-10-check01`, `-check02`), one `ci` (`p10-10-ci01`) and
`release-check` (`p10-10-release01`) on the Phase 10 tree, uncommitted over
`c140d8180`, and four probes through `make cache-probe`, one per invocation. Single runs vary by
about ±30 s for `check` and ±60 s for `ci`; compare treatments with two
repetitions each.

| Metric | Current (2026-11-30, Phase 10) | Target |
| --- | ---: | ---: |
| `check` graph wall, all units run | 428 s and 429 s, 386 units and 1,905 rows (`p10-10-check01`, `-check02`); 431 s and 434 s in Phase 9 | ≤ 500 s (met) |
| `check` graph wall after a change, by class (normal cache mode; D55) | Measured by `make cache-probe` (`p10-10-probe-*`): unchanged 44.8 s (354 hits); leaf-module change 163 s (41 misses); hub-module change 383 s (166 misses); web-leaf change 140 s (38 misses); tooling-only change not run (its file holds the phase's uncommitted work). Phase 9: 62 s, 169 s, 390 s and 63 s | A leaf-module change and the median change-set ≤ 300 s (met); a hub-module change ≤ a full `check` (accepted, G78; met); unchanged ≤ 40 s (not met: 44.8 s, G120) |
| Change-set distribution (`make cache-impact WINDOW=100`, the commits that hold the last 100 product change-sets; D55, D88) | Restated once under the new window on 2026-11-30 (P10-1, 19.9): 153 commits hold the last 100 product change-sets; the other 53 reach no unit, and none reaches only the harness's units. Over the 100 product change-sets the median re-runs 819 s of estimated work and the 90th percentile 5,023 s; the median longest unit a change runs is 137 s and the 90th percentile 199 s. Over all 153: 2 invalidate every eligible unit, the median re-runs 266 s and the 90th percentile 4,954 s. Before: over the last 150 commits, 2 invalidated every unit and 52 none, median 266 s, 90th percentile 4,839 s. Exclusive cost per origin replaces first-contributor totals for sizing a closure change (19.9) | At most 10 of 150 invalidate every unit after P8-3 (G40; met) |
| `ci` graph wall | 1,180 s, 519 units and 2,661 rows (`p10-10-ci01`); 1,186 s in Phase 9 | ≤ 1,450 s after the component work (met); ≤ 1,200 s after G31 (met); unchanged `ci` in normal cache mode ≤ 180 s (not measured: browser cohorts are not reused, G116) |
| `ci` pass rate | 1 of 1 in P10-10, at the first attempt | No load-dependent failure in the phase's validation runs; every failure diagnosable from its first occurrence (met) |
| `check` pass rate | 15 of 15 in Phase 10: `p10-6-check01`, the P10-7 probes' four, the P10-10 pair and the eight P10-10 probe runs. Every failed step run of the phase was a defect of that step, found and fixed on a segment (19.14, 19.15) | No load-dependent failure (met) |
| `release-check` | 418 s, all 7 release rows and the SeaweedFS gate (`p10-10-release01`); 435 s in Phase 9 | Met |
| Cached one-row slice, outer | Not re-measured in Phase 10; 0.55 s in Phase 9, the median of six warm runs on 2026-11-29 | ≤ 0.8 s (met) |
| Post-graph overhead per invocation | Not re-measured in Phase 10; `check` 5 s, `ci` 7 s in Phase 9 (outer minus graph) | ≤ 15 s (met) |
| Successful run root | 65 MB `check`, 96 MB `ci`, 8 MB `release-check`; event logs 3 MB and 7 MB | ≤ 150 MB `check`, ≤ 200 MB `ci`; event log ≤ 10 MB and ≤ 20 MB (D38; met) |
| Harness environment registry | Not re-measured; 251 names at P6-4 (15.9) | Only crossing names (met) |
| Temporary directories leaked per clean run | Not re-measured; 0 at P4-7 | 0 |
| Retained results | 29.7 GiB in 2,554 roots after the owner-confirmed prune of 2026-11-30, which removed 60 roots (2.1 GiB) for budget; a second preview removes nothing (19.17) | Bounded by an owner-set budget: 14 days, 30 GiB, five newest per target (D59; met) |

## 4. Gap Register

| ID | Gap | Areas | Workstream | Priority |
| --- | --- | --- | --- | --- |
| G1 | `gofmt` drift keeps `make check` red at HEAD (resolved in `3bd5875af`) | Implementation | WS0 | Closed |
| G2 | Heavy-lane default too low (resolved in `6712f0408`) | Specification, implementation, tests | WS0 follow-up | Closed at three lanes: four lanes rejected twice, before and after G6 (Section 12, G2) |
| G3 | Heavy tests repeat expensive setup; a few oversized rows dominate | Tests, test support | WS3 / W2-2, W2-3 | Closed for phase 2: fixes 1–3 and 2b committed (`500e3bdda`); G3.5, G3.6 and G3.9 measured no gain and were dropped; G3.7 rejected; G3.4 deferred until G17 gives per-subtest timings |
| G4 | Graph admission ignores physical footprint (head-of-line blocking) | Specification, implementation, tests | WS2 | G4a (host backfill) committed (`500e3bdda`); G4b (graph footprint) deferred: after G5a, host admission no longer blocks `check` |
| G5 | PostgreSQL concurrency emerges from process-slot arithmetic and double-charged lanes | Specification, machine inputs, implementation | WS2 | G5a (process slots from the OS limit) committed (`500e3bdda`); G5b (single lane) reverted |
| G6 | Exclusive PostgreSQL generation startup and residency cost | Specification, implementation | W2-4 | Done (`b42e9bf20`): seeded generations and harness-assigned identity; `check` graph 887–889 s |
| G7 | Retained-secret scan costs ~120 s per `check` | Implementation, tests | WS4 / W2-6 | Done (`75b5ffea5`): memoized matcher, 21.7 s → 0.72 s on a full root |
| G8 | Run roots retain bulk fixture bytes on success | Specification, test support | WS4 | Done (`a5df06952`) |
| G9 | Wait-segment and admission-record churn | Specification, implementation | WS4 | Closed: stage 1 committed (`500e3bdda`); stage 2 (wait segments) was done as G56 in Phase 7 (16.7), and the `check` event log is now 4 MB |
| G10 | Temporary-directory leaks, including private keys | Implementation, tests, specification | WS5 | Done (`a5df06952`); zero leaks after the G6 checks |
| G11 | Unbounded retained-result growth | Specification, implementation | WS5; Phase 8, P8-6 | Closed (17.14): `make test-results-prune`; the one-time cleanup is the owner's to run |
| G12 | Go build-cache growth without a budget | Implementation, specification | WS5; Phase 8, P8-6 | Closed without a command (D64, 17.14): 27.8 GiB, all used within two days |
| G13 | `release-check` unmeasured; quiet measurement runs inline in aggregates | Measurement, specification, process | WS1, WS6 | Closed by the release redesign (2026-11-24): `ci` has no quiet units, and `release-check` (477–497 s) and `release-measure` are measured |
| G14 | Estimates drift and diagnostics truncate | Machine inputs, implementation | WS1, WS4 | Superseded by G33 (estimate drift) and G9 (event volume) |
| G15 | Fallow web dead-code policy fails `ci` on 5 unused exports | Implementation (frontend) | WS0 follow-up | Closed: `frontend_fallow_static` passes in the passing `ci` runs |
| G16 | Admission waiters re-run a full cross-process transaction every 50 ms | Implementation, specification | WS2 | Folded into G30 (one admission authority) |
| G17 | Heavy-lane critical path: subtest timings are discarded; process tests used fixed hang guards; disk stalls (`guest:io` `full` about 10% of the run) are the binding contention, and template-clone I/O (about 38 of 62 GB per `check`) is unattributed | Specification, machine inputs, implementation, tests | Phase 3 | Closed: G17b, G17c, G17g and A18 committed; G17a not adopted; A17 withdrawn; follow-ups G27 and G28 (Section 5) |
| G18 | Retained ATT&CK release metadata expires 2026-12-08T20:40:00Z; tests import it against the real clock | Fixtures, tests | Separate task | Closed (`181413312`): retained-release tests pin the Reference Pack trusted clock to the release envelope's issue time |
| G19 | `DROP DATABASE` checkpoints can exceed the fixed 35 s cleanup budget under I/O load, poisoning the unit's generation | Specification, implementation | WS2/WS3 | Done: retirement and hardening (`500e3bdda`), retirement event (`a5df06952`); G6 removed most checkpoint backlog |
| G20 | A Git repository nested in the checkout (such as an agent worktree under `.claude/worktrees/`) breaks source enumeration and is scanned by a whole-checkout filesystem walk | Specification, implementation | WS4 | Done (`500e3bdda`, regression fix `a5df06952`) |
| G21 | `clean`/`distclean` miss declared build outputs and harness scratch (root `dist`, reference-pack builders and module staging, `apps/web/.cartulary`) | Specification, implementation | WS5 | Done (`a5df06952`) |
| G22 | Readiness cache stamps vouch for external Docker images that may have been removed | Specification, implementation | WS5 | Done (`a5df06952`); the regression, `installed-readiness.mjs` importing private browser modules and failing `harness.command_surface.behavior.owner_boundaries`, was fixed in `259ade0ca`, which routes the import through the browser facade |
| G23 | The pinned browser-trust package was removed upstream; only the local readiness cache kept bootstrap working | Implementation | WS0 | Done (`a5df06952`) |
| G24 | Heavy units hold a heavy lane while queued in host admission behind ordinary PostgreSQL units | Specification, implementation | WS2 | Done (`fb5c7b63d`): about 150 s of `check` wall |
| G25 | Unattributed I/O regression: checkpoint sync and graph wall up since the morning's passing runs | Measurement, possibly implementation | W2-1 | Closed: the cost was per-generation provisioning checkpoints, amplified by host disk state; G6 removed it (checkpoint sync 1,156 s → 4 s) |
| G26 | Packing omits PostgreSQL generation acquisition | Specification, machine inputs, implementation | W2-5 | Closed without a change: not worth implementing (Section 12, G26 decision); A14 withdrawn |
| G27 | Heavy-lane wall sits in a few long single tests (import workflows, ATT&CK production restore, Network Flow incident transfer, the two bundle round trips) | Tests (module owners) | Phase 3 follow-up | Done: `7a62a435a`, `9f01fdc27`; changed tests −48%, graph wall −50 s (800/840 s); remaining saving lost to disk contention (G28) |
| G28 | Heavy units spent about 15% of their time waiting on their own synchronous flushes (WAL commits and product file fsyncs); stall follows host flush latency, not guest flush or byte rates | Measurement, product, specification | Phase 3 follow-up | Done: options A and C (`d8654d75a`, `42849a1e7`); graph wall 702–710 s, heavy work −14–27%, host flushes −56% |
| G29 | The 377-row Vitest cohort waits for two CPU tokens until 372–442 s and then ends every run: first-fit backfill starves multi-token claims | Scheduling (REQ-802), coupled to host admission (G4b) | Phase 3 follow-up | Folded into G30 and G31. The Vitest cohort no longer ends `check` (it starts at 333 s and ends at 516 s); the same starvation now delays the `ci` browser chain |
| G30 | Two admission layers again: PostgreSQL units hold CPU tokens and logical lanes while they wait in host admission, because each generation is charged twice | Specification, machine inputs, implementation | Phase 4, P4-5 | Done (`1862c9c20` to `2237b4519`): paired `check` 577 s and 567 s (from about 705 s); no unit waits in host admission while holding work (13.14) |
| G31 | The `ci` browser chain, its critical path, is eligible at 134 s but starts at 504–540 s | Scheduling (REQ-802, REQ-803) | Phase 4, P4-6 | Done (`36674c969`): adopted (D17); `ci` 1,445 s (from 1,688 s) with browser groups starting at 211 s instead of 551 s; paired `check` 597 s and 591 s (13.15) |
| G32 | Browser lanes are fixed chains packed from estimates that are about twice the actual time: lane loads 904–1,155 s against an even 1,031 s | Planner, scheduling | Phase 4, P4-2 | Done (`7ebf2d0af`): browser phase −102 s in one diagnostic `ci` (13.12) |
| G33 | Heavy units start in estimate order, and the estimates have drifted: the longest heavy unit starts at 260 s | Machine inputs, planner | Phase 4, P4-1 | Done (`540af9d6e`): plans use observed estimates; builds start when eligible. `check` wall unchanged, now bound by the heavy lanes and by G30/G31 (13.11) |
| G34 | Heavy placement and capacities were tuned before G28 cut host flushes by 56% | Measurement, machine inputs | Phase 4, P4-1 | Done: four heavy lanes adopted through the gate (`d77ba4a25`); placement audit inconclusive, placement unchanged; ten generations gave no gain over eight after G30 and are not adopted (13.11, 13.14) |
| G35 | PostgreSQL-backed rows are never cached, so `check` costs the same for a one-line change as for a full run | Specification, implementation | Phase 4, P4-3 | Done (`f9bbdc749`, D12): 313 of 366 `check` units cacheable; an unchanged `check` takes 90 s (13.13) |
| G36 | Every test row's cache key includes the whole harness tree, schemas, contracts, scripts and the Makefile, so tooling commits invalidate every cached row | Machine inputs, specification | Phase 4, P4-3 | Done (`f9bbdc749`): Go rows run from the plan; keys hold the runner's closure. All-invalidating commits 101 → 60 of the last 150; the rest is G40 (13.13) |
| G37 | Builds on the `ci` critical path (renderer installation 76 s, server harness 56 s) run every time | Machine inputs, implementation | Phase 4, P4-3 | Done (`f9bbdc749`): a reused renderer installation costs 31 s instead of 94–137 s, and repeated builds no longer flip the receipt (13.13) |
| G38 | A browser cohort stops at its first failure, so the rest of its tests report `infrastructure_failed` and their outcomes are lost | Implementation, possibly specification | Phase 4, P4-2 | Done (`7ebf2d0af`); exercised by `p7-5f-tok2-l5-ci01`, whose one failing browser row reported alone while the other 2,653 rows passed and none was `infrastructure_failed` |
| G39 | Load-dependent defects surface one per `ci` run and are reproduced by hand | Tests, harness, process | Phase 4, P4-4 | Done: host pressure and stress command (`465a30afe`), wait audit (`bdd8f4e1d`); the 13.2 rows pass `REPEAT=10` under mixed load (13.10) |
| G40 | Test-row cache keys still hold broad harness inputs (harness owner models, harness test families, schemas, generated validators, task surface), because tests read repository files through paths they compute, which no closure rule can see; 60 of the last 150 commits invalidate every cached unit | Machine inputs, specification, tests | Phase 8, P8-3 | Closed (17.16 to 17.18): the read boundary, declared inputs, and no blanket; 2 of the last 150 commits invalidate every unit |
| G41 | The installed-renderer test read the receipt twice, so a receipt moved by a concurrent build broke it; 13.12 credited G37 with fixing this, which was wrong | Tests | Phase 4, P4-6 | Done: every renderer in the test binds the installation it opened; proven on a segment (13.15) |
| G42 | Build-artifact cache keys held per-run locations (each graph run's Go temporary directory, the per-run web source path), so every graph run missed and re-linked shared binaries | Machine inputs, specification | Phase 4, P4-6 | Done: locations leave the keyed command and input directories are keyed by content; proven on a segment (13.15) |
| G43 | Test rows launch nested graphs and real `make` runs that rebuild shared repository outputs under the Go test's toolchain environment while the outer run uses them; their failures are cut to the first 4 KiB and reclassified as product assertions | Tests, harness, specification | Phase 5 | Closed: P5-0 fenced the Go-hosted nested graphs (14.5); P5-2 moved the six nesting rows to explicit presets and refuses a graph beneath an aggregate run of the same repository (14.22) |
| G44 | Make and the planner both own ordering, freshness, environment and prerequisite skipping: 26 operations re-enter Make, 17 targets carry two recipes chosen by `GRAPH_CHILD`, five freshness mechanisms coexist, and graph-only Make edges run work twice | Machine inputs, implementation, specification | Phase 5 | Closed: P5-0 removed the renderer double run (14.5); P5-1 made every test script a row and removed five duplicate operations (14.6); P5-3 removed every Make re-entry, the 17 graph-child recipes and every file rule, and moved freshness into one artifact store (14.25 to 14.32); P6-2 removed the last three mode switches (15.7), and P6-5 gave every graph artifact one producer (15.10) |
| G45 | Units inherit the graph process's whole environment (the shell's variables and up to 127 Make exports), minus hand-kept strip lists; harness code reads 478 `CARTULARY_*` names with no declaration, so leaks, stale names and typos fail silently | Machine inputs, implementation, specification | Phase 5, P5-4 | Closed: P5-4a registered every harness name and enforces it (14.8); P5-4b made unit environments default-deny (14.9); P5-4c slices 1 to 3 made every outside launcher explicit (14.11 to 14.13); P5-4d slices 1 to 4 gave 57 names a single owner and enforce it in Node, Go and shell, covering every multi-writer invocation-context, fixture-binding and step-runtime name (14.14 to 14.17); the P5-4d exit is met. P5-3 removed the overlay (14.31) and the strip lists except the UI-review recipes' public-input strip (14.32); left: that strip and the mode switches that still have readers (14.32); the environment tidy classified product-derived names, folded fixture identity into the browser binding, replaced the cleanup marker with an argument, deleted the constant Playwright worker names and closed two check blind spots (14.23); P6-3 removed the UI-review strip and made entry tools default-deny (15.8), and P6-2 removed the mode switches (15.7) |
| G46 | A runtime whose cleanup fails is preserved for recovery behind a seal while it still holds resources, but startup recovery skips every sealed root on the rule that sealed roots have drained. A stranded `p58-browser` resident held one of the eight PostgreSQL generation slots in every later run | Specification, implementation | Phase 5 | Closed: `p58-browser` recovered, startup recovery decides by resource records, and the eight legacy roots were removed with owner approval (14.19) |
| G47 | Build-artifact keys come from hand-listed source roots. The server, operator and migrate binaries import 22, 22 and 19 `internal/gen` packages that none of their keys covers, and the server key also omits `db/migrations`, which the server embeds: a migration-only or generator-only change reuses a stale binary | Machine inputs, implementation | Phase 5, P5-3a | Closed: every Go build Make runs is keyed by its import closure from `go list -deps` (14.25) |
| G48 | Ambient mode switches select between three execution paths; four are set for every unit and 30 operations strip them again | Specification, implementation, tests | Phase 6, P6-2 | Closed: the `mode_switch` role is gone; residual test isolation noted in 15.7 |
| G49 | UI-review recipes bypass the command entry and keep a public-input strip list; entry tools are not default-deny | Specification, implementation, tests | Phase 6, P6-3 | Closed (15.8) |
| G50 | 449 registered environment names, many used in one file; browser-stack secrets cross a shell boundary as environment variables | Implementation, tests, machine inputs | Phase 6, P6-4 | Closed (15.9) |
| G51 | A cached one-row slice costs 1.85 s, mostly planning and a `go run` producer call; the frontend installation is produced twice | Implementation, specification | Phase 6, P6-5 | Closed (15.10) |
| G52 | The release inventory producer has never run and has no isolated entry; 14.30 misstates its validation | Tests, documentation | Phase 6, P6-1 | Closed: its rows passed alone (15.6) and in `p6-6-release02` (15.11) |
| G53 | The diagnostic scope scan reported a scope unresolved when it caught any same-user process mid-exit for over 10 ms, failing UI-review diagnostics under load | Implementation, tests | Phase 6, found in P6-2c | Closed: an exiting process with no address space settles like a zombie (`7e639c3d2`, 15.7) |
| G54 | Cacheable rows that run a built server, operator or migrate binary were keyed only by their test packages, so a change confined to the binary could replay a stale pass (26 rows); the SeaweedFS release gate rejected every cacheable recovery unit and had been blocked since G35 | Implementation, specification, tests | Phase 6, found in P6-6 | Closed: a unit's key holds each consumed binary's import closure and embedded inputs, and the gate admits keyed reuse (`2947948a4`, 15.11) |
| G55 | The server wrote Go's raw connection errors to stderr, and the AC-604 process test sent its stop before the server could have read the held request; both failed `ordinary_shutdown_ac604` rarely under load | Implementation, tests | Phase 6, found in P6-6 | Closed: structured server errors and a 100 Continue handshake in the test (`3f9139070`, 15.11) |
| G56 | Wait segments restart on every change of blocking holders and carry the full holder list: 99% of the event log | Specification, implementation, schemas, tests | Phase 7, P7-1 | Closed (16.7): a segment changes with the wait reason only; event logs are 4 MB and 6 MB |
| G57 | Successful runs retain raw diagnostic bulk: duplicate Playwright checkpoints, raw Playwright and Fallow reports | Specification, implementation, tests | Phase 7, P7-2 | Closed (16.8) |
| G58 | Fixture materializations land at the run root's top level and keep copies of committed inputs; the top level is an open namespace | Specification, implementation, tests | Phase 7, P7-2 | Closed (16.9) |
| G59 | Post-graph time grows with retained bytes, so large roots slow every command | Implementation, measurement | Phase 7, P7-3 | Closed (16.10): 7 to 10 s outside the graph |
| G60 | Long units admitted before the critical browser chain is eligible starve it for about 170 s; reservation covers waiting units only | Specification, implementation, tests | Phase 7, P7-4 | Closed (16.11) |
| G61 | Browser lane capacity is a fixed default of 4 with CPU and memory headroom | Measurement, machine inputs, specification | Phase 7, P7-5f | Closed, default kept: four lanes (D52, 16.19) |
| G62 | Harness PostgreSQL data lives on the virtual disk, which bounds `check` and the Go phase of `ci` | Specification, implementation, tests, machine inputs | Phase 7, P7-5a | Closed (16.12) |
| G63 | The everyday metric, a `check` after a localized change, had not been measured since 2026-11-25 | Measurement, documentation | Phase 7, P7-6; Phase 8, P8-1 and P8-8 | Closed: P8-8 (17.27). The metric is the change-set distribution and four probes (D55): unchanged 62 s, leaf-module change 167 s, hub-module change 386 s, tooling-only change 64 s |
| G64 | Rank ignores the pool that bounds the run: bottleneck work and its short gates wait behind side work for CPU | Specification, implementation, tests | Phase 7, P7-4 | Closed (16.11, D42) |
| G65 | A generation is charged its whole 4 GiB cap, 2.6 times its use, so memory caps generations and lanes before the hardware does | Specification, implementation, topology, tests | Phase 7, P7-5c | Closed (16.15, 16.17) |
| G66 | The generation count (8) comes from a disk-bound measurement; `check` is now bound by it | Measurement, capacity policy, specification | Phase 7, P7-5d | Closed, default kept: eight generations (16.18, 16.20) |
| G67 | Service CPU (PostgreSQL, SeaweedFS) is uncharged and lives in the 25% margin, untested beyond eight generations | Measurement; capacity policy if needed | Phase 7, P7-5c and P7-5d | Closed (16.16, 16.18) |
| G68 | Object-store data sits on disk, and its pool is near-binding in `ci` | Specification, implementation, topology, tests | Phase 7, P7-5b | Closed without a change (16.14) |
| G69 | Direct-owner PostgreSQL suites keep disk volumes without a per-suite reason | Audit; implementation if material | Phase 7, P7-5b | Closed without a change (16.14) |
| G70 | Browser temporary data's disk cost is unmeasured | Measurement | Phase 7, P7-5g | Closed without a change (16.19): about 1% I/O pressure |
| G71 | The run summary's resource pressure holds physical claims until the terminal event, after the host lease is released, so peak use reads above capacity and saturation is overstated | Specification, implementation, tests | Phase 7, P7-6 | Closed (`609bd21ac`, 16.20) |
| G72 | A nested Make in a scratch copy inherits the caller's capacity override, so a relative override fails `assurance_toolchain_pins` | Implementation, tests | Phase 7, P7-6 | Closed (`609bd21ac`, 16.20) |
| G73 | The spec's capacity rows were stale since P4-5: no `postgres_generation` resource, registry v8, schema v1 and sixteen PostgreSQL lanes | Specification | Phase 7, P7-5d | Closed (repaired 2026-11-28, 16.18) |
| G74 | Target summaries read service journals through a guard that rejects any concurrent append, so a passing unit can fail while another unit's fixture writes | Specification, implementation, tests | Phase 7, P7-6; Phase 8, P8-8 | Closed: fixed (`654d908f5`, 16.20) and proven by P8-8's full runs, none of which reported a changed local file (17.27) |
| G75 | Nothing shows what a change invalidates or why a unit missed: a miss says only `record_missing`, and the replay figures came from scratch scripts | Implementation, schemas, task surface, specification, tests | Phase 8, P8-1 | Closed (17.9): `make cache-impact` and `explain-run DETAIL=cache` |
| G76 | Unit closures come from a second, over-approximate derivation (the planner's own import parser and whole directory trees), beside the `go list -deps` closure that build keys use | Specification, implementation, tests | Phase 8, P8-3 | Closed (17.17): Go closures come from `go list` per package, memoized by the package's files |
| G77 | Light test helpers share packages with the application starter, so tests that never start the application link all of it | Implementation, tests, machine inputs | Phase 8, P8-2 | Closed (17.10): test binaries linking the application 40 to 30 |
| G78 | A change to a package the application links (a hub-module change) re-runs every unit that starts the application: about 100 units and 2,817 unit-seconds | Decision, documentation | Phase 8, P8-8 | Closed: accepted by the owner (D55, 2026-11-28); the per-class targets are in Section 3 |
| G79 | A target summary depends on every service journal in the run and reads them three times, even for a unit that uses no service | Specification, implementation, schemas, tests | Phase 8, P8-4 | Closed (17.11): journals sit under their target |
| G80 | The strict read is the default for files that writers replace by rename (the service lease, the session descriptor), against REQ-289 | Specification, implementation, tests | Phase 8, P8-4 | Closed (17.11): three named readers; the replaced reader fixed |
| G81 | The chooser browser test reads an unloaded candidate list, and Escape on the trigger of an open chooser closes the whole assessment draft | Tests, product, possibly design | Phase 8, P8-5 | Closed (17.12): the helper waits for the list; the open chooser owns Escape on its trigger |
| G82 | 16 analysis units re-run in every `check` and are part of the 63 s floor of an unchanged run | Measurement, machine inputs, specification | Phase 8, P8-7 | Closed without a change (D61, 17.13): no wall-time gain |
| G83 | The register, ledger and status text had drifted, and cache policy has four homes in the spec | Documentation, specification | Phase 8, P8-0 | Closed (17.8) |
| G84 | 31 assurance operations strip three environment names for the tests they run (15.7 follow-up) | Tests, machine inputs | Phase 8, P8-7 | Closed (17.13): the tests clear the names themselves |
| G85 | A planner test asserts fixture file modes that follow the process umask, and the explicit-only real-output rows nest real runs under `umask 077`, so each nested run failed on the planner row; those rows had not run since the assertion was added | Tests | Phase 8, found in P8-7 | Closed (17.13): the test sets its fixture modes |
| G86 | Vitest unit keys omitted files the runner reads: three harness modules it executes, including the one that runs Vitest, and four registries; a change to any could replay a stale Vitest result | Machine inputs | Phase 8, found in P8-3a | Closed (17.15): added to the Vitest profile's runner entries and paths |
| G87 | Rows that scan or plan the whole repository were reusable on the key of their own package: 12 Go rows (import-boundary, audit and filesystem-effect guards, route inventories, the planner's own tests) and one Vitest row; a violation added elsewhere replayed their pass | Machine inputs, implementation | Phase 8, found in P8-3b | Closed (17.16): `whole_repository` broad rows, keyed on the whole source snapshot |
| G88 | 43 rows in 10 owner families read `fixtures/**` without declaring fixture roots; three tests read a registry file through joined path segments; two tests copied fixture directories whole, including a Git-ignored file | Machine inputs, tests | Phase 8, found in P8-3b | Closed (17.16): roots declared, files named by repository path, the copies narrowed |
| G89 | The two cache-eligible boundary-check operations read `contracts`, `db` and the root TypeScript configuration outside their profiles' registered roots | Machine inputs | Phase 8, found in P8-3b | Closed (17.16): roots added |
| G90 | Vitest keys: P8-3a's registry change made every Vitest unit broad without notice, and before it no Vitest key held the harness modules that test files import or start from `tools/harness` | Machine inputs, implementation, tests | Phase 8, found in P8-3b | Closed (17.16, 17.17): closures follow the imports that leave a workspace, reads are declared beside the code, and a planner test fails when any unit of `ci` falls back without a broad row |
| G91 | Three rows read inputs today's closure cannot name (a directory of migrations, the whole test catalog); they are `undeclared_inputs` broad rows and re-run on every source change | Machine inputs, tests | Phase 8, P8-3c | Closed (17.17): the three rows declare their inputs with reads directives, and the `undeclared_inputs` reason is gone |
| G92 | Eleven rows cannot run inside a Landlock domain: three start the production renderer sandbox and eight inspect processes they did not start; they run unconfined on a whole-snapshot key | Decision | Phase 8, P8-3b | Closed (17.19, D66): the renderer rows keep a narrow key over declared inputs, unconfined; the process-inspection rows stay on the whole snapshot |
| G93 | The JavaScript row runner loads the test catalog, the verification contracts, the contract families and nine registries before it runs a row, so every Vitest key holds the contract tree and those registries; the Go row runner takes its rows from the plan | Implementation | Phase 8, found in P8-3d | Closed by P8-11 (17.22): Vitest and shell bindings carry their rows' selection and the runner takes them from the plan; no closure holds a catalog file. The smallest narrow Vitest key fell from 1,242 files to 394 |
| G94 | Build keys and unit closures derive what a Go build reads separately: the planner per package, validated against the source snapshot, and the artifact store per producer through `go list -deps`, with a second memo. Nothing tests that a runtime binary's build key and the inputs of the units that run it agree | Specification, implementation, tests | Phase 8, noted in P8-3c | Closed: P8-13 (17.24) |
| G95 | An owned object-store container that never accepts a connection is polled for the whole 120 s readiness window, is not replaced, and leaves no evidence of why: startup counts as complete when a port mapping exists | Specification, implementation, schema, tests | Phase 8, one occurrence in P8-3c | Closed: P8-12 (17.23) |
| G96 | The OpenAPI assembler and compatibility check are build-time tooling inside `internal/platform`, imported only by two tools, and carry three reads directives in the product tree | Implementation, machine inputs | Phase 8, found in P8-3d | Closed (17.21): each library is part of its tool's package, and a guard keeps reads directives out of runtime Go files |
| G97 | Nothing reports what a reads directive adds to keys, a directive that is redundant, or one whose read was removed; the 126 directive lines were reviewed as a list | Specification, implementation, task surface, tests | Phase 8, found in P8-3d | Closed: P8-14 (17.25) |
| G98 | A fixture acquisition failure inside a harness self-test reaches the run as `product/test_assertion_failure`: the lifecycle tests fail with `t.Fatal` instead of the test-failure contract | Tests | Phase 8, found while tracing G95 | Closed: P8-12 (17.23) |
| G99 | A replaced object-store container is recorded only in its suite's service scope (the retry count and the first attempt's message). No run summary, `explain-run` section or terminal line reports it, so a store that often needs its second attempt can go unnoticed in passing runs | Implementation, specification | Phase 8, found in P8-12 | **Closed 2026-11-29 (P9-4, 18.12).** The run summary counts the service startups that needed more than one attempt, the run prints one `[SERVICE-STARTUP]` notice, and `explain-run` lists each |
| G100 | The JavaScript row runner's module closure reaches two registry readers that no Vitest unit runs: `operations.mjs` (`tools/harness_work_graph_owner.json`) and `runtime-binary-registry.mjs` (`tools/execution_topology_manifest.json`). A change to either file re-runs 7 to 12 Vitest units that the audit shows never read it: 18,985 replayed unit-seconds over the last 150 commits | Implementation, machine inputs, tests | Phase 8, found by the reads audit in P8-14 | Closed: P8-15 (17.26) |
| G101 | The release inventory lists Go dependencies with VCS stamping left on, so the Go command asks Git for the checkout's state. The read boundary refuses Git's directory to a confined unit, and `ci` failed its release-inventory operation. `ci` had not run since the boundary was enforced | Implementation, tests | Phase 8, first occurrence in `p8-8-ci01` | Closed: P8-8 (17.27) |
| G102 | Step validation never runs the confined units outside `check`: about 100 cacheable units of `ci` (93 Go, 7 Vitest, 2 operations; about 2,400 unit-seconds). P8-3b changed what each may read and none ran until P8-8 | Machine inputs, implementation, documentation, tests | Phase 9, traced from G101 | **Closed 2026-11-29 (P9-1, 18.9).** `make test-slice SUITE=beyond-check` is the planner-derived difference of `ci` and `check`: 184 rows and two operations, 122 s cold |
| G103 | A boundary refusal the unit does not print leaves no evidence: G101 reached its run as `harness/tool_diagnostic_failure` with no `[READ-BOUNDARY]` line | Specification, implementation, tests | Phase 9, traced from G101 | **Closed 2026-11-29 (P9-2, 18.10).** A confined failure that names no refused file gets a `[READ-BOUNDARY-HINT]` line with the command for the same work outside the boundary; `test-slice READ_BOUNDARY=off` is that diagnostic run, for exact rows or one operation; manifest v4 marks it and evidence readers refuse it |
| G104 | No single rule keeps Go commands inside units from asking Git for the checkout's state: "no VCS stamping" is repeated in individual commands | Specification, machine inputs, implementation, tests | Phase 9, traced from G101 | **Closed 2026-11-29 (P9-3, 18.11).** The pinned Go environment's `GOFLAGS` are `-buildvcs=false`; the planner puts them in every unit's command environment; tools that set `GOFLAGS` extend them; ten arguments that repeated the rule are gone |
| G105 | Web Vitest keys hold 316 harness modules that only the Playwright files under `apps/web/e2e` import: 26,492 replayed unit-seconds over 150 commits, in 41 of them | Specification, implementation, machine inputs, tests | Phase 8, recorded in 17.26 | Open, not scheduled (18.15, 18.16); Phase 10 proposes to close it through per-file Vitest keys (G115, 19.2), with the split as the alternative. The owner chose the root fix for G111 instead of the split. What the split would still spare, after 18.16, is the six web source units when only e2e files or the few modules only e2e reaches change |
| G106 | Nested registration records a scope error for a nested graph that rejected the scope's owner and hung up, depending on timing; one runtime test case fails about half the time under plain `go test` | Specification, implementation, tests | Phase 8, seen in P8-14 | **Closed 2026-11-29 (P9-5, 18.13).** A nested graph says hello once it has accepted the scope's owner and is registered only by the scope's answer; a peer that leaves before that leaves no error. The rejection cases pass 200 of 200 repetitions under plain `go test`; `foreign_owner` failed 62 of 200 before |
| G107 | The four everyday probes are a hand procedure; two Phase 8 runs failed on the session's own edits | Implementation, task surface, documentation | Phase 8, P8-8 | **Closed 2026-11-29 (P9-7, 18.14).** `make cache-probe` runs a warm-up `check` and one `check` after each registered no-op change, and restores the changed file after success, failure, interruption and a kill |
| G108 | The tracker said nothing of Phase 8 was committed after the owner committed it as `f67cebedb`, whose message does not name the phase | Documentation | Phase 9 | Closed: P9-0 (18.8) |
| G109 | The spec's command table and one example name `cartulary.harness.command.test_slice.v4`; the task surface and every run manifest have said `v5` since `cc8c87c41` | Specification | Phase 9, seen in P9-2 | **Closed 2026-11-29 (P10-0, 19.8).** The spec's table and example say `v5` (D87) |
| G110 | Only Go units and the store's builds run under the pinned Go environment. An operation's own Go commands get the pinned `GOFLAGS` (P9-3), `GOTOOLCHAIN` and `GOFIPS140`, and nothing else: `CGO_ENABLED` follows whether the host has a C compiler, and `GOENV` lets a user's Go environment file reach a cacheable operation | Specification, implementation, tests | Phase 9, seen in P9-3 | **Closed 2026-11-30 (P10-5, 19.13).** Every unit runs under the whole pinned Go environment; the Makefile includes generated pins; no cgo-only file exists, so analysis loses nothing (D86) |
| G111 | Every Vitest unit's key holds all 272 generated schema validators. The contract module's validator registry names every validator file, and the planner follows each name wherever that module is reached: through the row runner for every unit, and through the e2e imports for the seven web units. Any schema change re-runs all 13 Vitest units of `check` (710 unit-seconds): 13 of the last 150 commits touched only those files inside the runner closure | Implementation, tests | Phase 9, found at the P9-6 gate | **Closed 2026-11-29 (18.16).** Each validator is compiled alone and changes only with its own schema; the 14 validating modules in Vitest closures import their validators; the registry by ID has a module of its own that no Vitest closure holds. Vitest keys hold 19 or 26 validators, not 272 |
| G112 | The everyday metric's window measures harness work (126 of the last 150 commits touch only harness, tooling and document paths), and `cache-impact` cannot size a candidate: it has no exclusive cost per origin, no closure for a unit kind that is not reused today, and no wall figure | Implementation, specification, documentation, tests | Phase 10 planning | **Closed 2026-11-30 (P10-1, 19.9).** `cache-impact` v3: classes by owner, `WINDOW`, exclusive cost per origin, candidate closures for every unit kind, the longest unit a change runs and the floors |
| G113 | Cache policy has three homes that disagree (the owner's `cache_policy`, the registry's operation lists, the planner's computed answer: 2 of 27 listed operations are ever reused in `check`), and reuse is decided by a list of unit kinds | Specification, machine inputs, implementation, tests | Phase 10 planning | **Closed 2026-11-30 (P10-6, 19.14).** Reuse is one property in REQ-807; the owner names an operation's profile, the registry says what a profile holds, the catalog carries a row's reuse exception; policy is derived, `same_run` is gone, and an undeliverable declaration fails planning. Eligibility unchanged |
| G114 | 54 units (452 unit-seconds) run in every `check`. The 62 s floor is three chains, the migration unit and two analysis operations; D61 judged the analysis chain alone | Specification, machine inputs, implementation | Phase 10 planning; G82 | **Closed 2026-11-30 (P10-7, 19.15).** Analysis verdicts and 15 owned-fixture rows are reusable; the unchanged `check` went from 61.6 s to 45.2 s (gate 15 s, gained 16.4 s) |
| G120 | The unchanged `check`'s floor is now the two reference-pack checks (36 s and 21 s). Each builds a `bwrap` sandbox of its own, which the kernel refuses inside the read boundary, so neither can qualify for reuse under P10-7's rule | Specification, machine inputs | P10-7 | Open, for the owner: an operation analogue of `process_inspection` (whole-snapshot key, unconfined) would let both be reused; it is an unenforced key, so it needs a decision |
| G115 | Vitest reuse is all or nothing for a workspace: any web change re-runs seven units (701 unit-seconds). The cache has no record below the unit | Specification, implementation, schemas, tests | Phase 10 planning; holds G105 | **Stopped at its gate 2026-11-30 (19.9).** Per-file keys would re-run a mean of 71% of today's Vitest work, above the 60% gate; open for the owner with G105 |
| G116 | `ci` costs about 1,190 s whatever changed: its 27 browser groups (4,422 of 10,555 unit-seconds) are never reused | Specification, implementation, tests | Phase 10 planning | **Stopped at the P10-9 spike 2026-11-30 (19.16).** The cohort runner reads the whole catalog, and the finalizer cannot take a replayed group; open for the owner with a four-stage design |
| G121 | The browser group runner and its reporter load the whole test catalog, which walks every test source, although REQ-807 says no row runner reads it (G93); Playwright bindings carry no selectors | Implementation, specification, tests | P10-9 spike | Open: stage 1 of 19.16's design |
| G117 | Two validation styles (306 by-ID call sites in 118 files, 16 files with direct imports) and a contract facade with 173 importers, separated by convention | Implementation, specification, tests | Phase 10 planning; 18.16 | **Closed 2026-11-30 (P10-3, 19.11).** The contract facade is removed; 176 by-ID calls with a known schema validate with imported validators; the schema check refuses a facade import and a registry call on a validator's own `schemaID`. Residual: 26 helper calls handed an ID |
| G118 | 716 harness schema IDs are string literals in 235 authored files, and tests build manifests by hand; a version bump is a sweep | Implementation, generated artifacts, tests | Phase 10 planning; seen in P9-2 | **Closed 2026-11-30 (P10-2, 19.10).** One generated name per schema (a Go package, a version-free validator module); no schema ID as a string in harness code, enforced by the schema check; a run-document builder; a trial bump edits schemas and the registry only |
| G119 | A task-surface input type is implemented in three places: the generator's validation, the JavaScript contract and the planner | Machine inputs, implementation, tests | Phase 10 planning; seen in P9-2 | **Closed 2026-11-30 (P10-4, 19.12).** The owner's `input_types` table; one interpreter of kinds in each language; a shared case table holds for both |

## 5. Gap Remediation Detail

### G1 — `gofmt` drift at HEAD

- **Evidence.** Both measured runs failed only `operation:harness.lint_go_format` on `internal/modules/links/internal/sourcestate/prepare.go`.
- **Remediation.** Run `make format`, review the diff, commit.
- **Area.** Implementation.
- **Rationale.** Every later measurement needs a passing `check`; otherwise each comparison carries a known failure.
- **Long-term benefit.** A green baseline makes regressions visible.
- **Compatibility.** None.
- **Risk if unresolved.** Every aggregate stays red, and a real failure can hide behind the known one.
- **Validation.** `make lint` passes; the next `make check` reports `status=pass`.

### G2 — Heavy-lane default (closed)

- **Evidence.** 2 → 3 lanes cut graph wall 1,341 s → 1,164 s. Committed as `6712f0408` in the NLSpec Section 10.2 capacity table, the registry default and `test-compilation.mjs`.
- **Remediation.** None now. After WS3 shrinks heavy work, re-measure 3 against 4 lanes once.
- **Area.** Specification and machine input, already changed.
- **Rationale.** Contention is I/O-bound, so the lane count stays an authored policy, not a CPU-derived one.
- **Long-term benefit.** The default reflects measured contention instead of a guess.
- **Compatibility.** Override files that set `postgres_heavy_lanes` still apply.
- **Risk if unresolved.** Not applicable.
- **Validation.** The WS7 re-baseline records 3- and 4-lane walls and per-row slowdown.

### G3 — Heavy test cost

- **Evidence.** Seven rows are 45% of heavy-row time. Reference-data support signs a fresh 95 MB ATT&CK container per test. The envelope embeds expiry times derived from the caller's `now` (`signDataset`), so each test produces a distinct digest; six per run. `imports.integration.current_workflows` is one 226 s row, the longest unbreakable item in the heavy tail.
- **Remediation.**
  1. Profile the seven rows: Go CPU profile, per-subtest timing and PostgreSQL statement statistics. Classify each cost as setup that recurs, setup unique to the test, or the behavior under test.
  2. Build immutable fixtures once per test process from deterministic inputs: fixed signing time and key, content-addressed in memory. Identical inputs yield one signature and one digest.
  3. Where several tests need the same seeded database state and do not test the seeding itself, seed once into a sealed snapshot and clone it, reusing the existing performance-fixture snapshot mechanism (builder unit, fixture profile, snapshot key) instead of adding a new one.
  4. Split rows over the 225 s heavy packing target into independently selectable rows along real behavioral seams, so LPT packing can balance the tail.
- **Area.** Tests and test support; catalog rows in `tools/test_families/**`; no harness specification change.
- **Rationale.** Heavy work is the critical path: wall ≈ heavy work ÷ lanes. Removing repeated work is the only lever that shortens the path without adding contention.
- **Long-term benefit.** Faster heavy tests also speed `test-slice` runs and leave room in the lane budget as the suite grows.
- **Compatibility.** Row splits change row IDs; follow the existing row-migration process (`tools/test_catalog_row_migrations.json`). Deterministic signing must not weaken tests that assert time-bound signature behavior; those keep their explicit clock.
- **Risk if unresolved.** Heavy work grows with every new import or recovery feature and `check` grows with it.
- **Validation.** Heavy-row time in `check` drops by at least 30% at unchanged row coverage. Each changed row keeps its assertions, verified by the owner's targeted rows. ATT&CK container digests are identical across tests in one run.

#### G3 profile (2026-11-22)

Sources: row durations from five diagnostic `check` runs (`eff-base-check01` through `g5-check01`); per-database and per-generation timings from the test-services journals in `g5-check01/_shared/test-services/*/journals/*.ndjson` (`timing-span`, `postgres-db-created`, `postgres-db-dropped`, each with `duration_ms` and `test_name`); four read-only code investigations, with key claims re-checked against the code. Subtest-level timing is not retained on success (G17), so splits inside a single test function come from code structure, older failing-run logs and sibling-test estimates, and are marked as estimates.

**Where heavy time goes.** Heavy units ran 2,766 s in `g5-check01`. About 19% is infrastructure: container start 91 s and template migration 118 s across 17 exclusive generations, 266 s of `DROP DATABASE` across 479 databases, and 61 s of clones. The remaining ~81% is the tests' own work. Across all units in the run, container start totals 749 s (median 5.4 s) and template migration 1,070 s (median 9.8 s, up to 28.7 s under load); drops total 787 s (median 0.26 s, p99 8.0 s, max 24.3 s; the 43 drops over 2 s account for 332 s).

**Two kinds of slow row.** Stable rows (spread at most 1.3× across the five runs) are bound by their own work: `imports current_workflows` 217–251 s, `incidentbundles network_flow_portability` 186–226 s, `recovery attack_production_recovery` 138–177 s, `reference_data workspace_cleanup_lifecycle` 65–77 s. Contention-sensitive rows (1.5–2.7×) inflated when G5 let 15–18 units run beside the heavy lanes: incident-bundle export/import 56–152 s, ATT&CK pack portability 81–151 s, reference-pack activation 51–103 s, report-composition preview 87–149 s.

**Findings per test, ranked by expected saving on the heavy lanes.**

| # | Test (row) | Cause, with evidence | Fix | Expected saving | Needs |
| --- | --- | --- | --- | --- | --- |
| 1 | `TestReferenceWorkspaceOperationCleanup_Integration` (workspace_cleanup_lifecycle) | The `timeout` case blocks indexing and waits for the real verification deadline, configured to 60 s, the validator minimum (`workspace_lifetime_integration_test.go:36-70`, `config/validation.go:415`). Measured 60.1 s in an older log | Inject the coordinator's deadline/clock through the existing composition seam, or prove `verification_timeout` classification in a unit test; cancel and index-failure cases already prove scratch cleanup | ~59 s (measured) | Test support |
| 2 | `TestCurrentImportWorkflows_Integration` (current_workflows, 217–251 s) | 22 serial subtests, each a full deployment; 86 server starts and ~126 PBKDF2 (600,000-iteration) hashes; the replay loop restarts twice (`current_workflow_integration_test.go:238-254`); six fault subtests wait on the production job policy's 5 s retry plus 5 s recovery scan (`platform/jobs/manager.go:29-33`) | Replay once and reuse the session; give tests a short job policy (see #9) | ~25–35% of the row from replay (estimate); ~30 s from the job policy | Test change; #9 for timers |
| 3 | `TestApprovedMappingApplyAdmission` (approved_mapping, 59–91 s) | 2 profiles × 21 cases, each starting a full deployment (`approved_mapping_integration_test.go:102-124`): clone, bucket, runtime, bootstrap hash, drop | One deployment per profile, adding each case through the existing `addSource` seam with distinct IDs | ~85–95% of the row (estimate: ~2 s per case is setup) | Test change |
| 4 | ATT&CK tests (`attack_production_recovery`, `attack_pack_portability`, reference-data lifecycle, report-composition preview) | Every import loads 40,853 index rows and 14,490 lookup keys as single-row INSERTs in batches of at most 128 rows/keys, each batch its own transaction (`reference_data/canonical_index.go:80`, `writeIndexBatch`); tests import the same full pack 2–3 times; recovery restores it 4 times; signed containers differ only by random keys and `now`-based expiry, so 6 are built per run where 3 would be byte-identical | (a) Deterministic keys and fixed expiry, built once per process; (b) a sealed post-import snapshot for tests that do not test import; (c) fewer redundant full passes (lifecycle "authentic-replay" re-import, recovery fault probes) | (a) 3 builds and ~285 MB of retained bytes; (b)/(c) tens of seconds per test (estimate) | Test support; (c) needs owner judgment; batching itself is production behavior under the reference-pack NLSpec |
| 5 | `TestIncidentReferenceCatalogSurvivesUnavailablePackRoundTrip_Integration` | 12 servers; drops total 38.5 s; three identical plain sources; fault cohorts take ~5 s longer, consistent with one job retry | Share one plain source across reporting, embedded and main flows; job policy (#9) | ~10–20 s plus timers (estimate) | Test change; #9 |
| 6 | `TestNetworkFlowIncidentTransferThroughPublicOperations_Integration` (186–226 s) | One dependent chain: 4 large exports, 2 bundle imports, operator backup/restore; A-side reads repeated after A stops changing; page size 200 where the API allows 500 | Read A once; use limit 500; run the independent unclaimed-destination leg concurrently | ~10–20% (estimate) | Test change |
| 7 | Network Flow saved-graph restore targets | The same capture restored 14 times into fresh databases | Restore once, seal as a template (`pgtest` already has seal/clone helpers), clone per fault target | ~60–80% of the restore phase (estimate) | Test support |
| 8 | Every exclusive generation | Container start plus template migration ~15 s median per generation; 209 s on heavy units, 1,819 s per `check` overall | G6: seed generations from a sealed, migrated data directory keyed by provisioning identity | ~10 s per generation | Spec A3 |
| 9 | Fault tests across modules | Job retries wait the production `RecoveryScan` 5 s and `RetryDelays` 5 s/30 s | A test-scoped job policy through server options (production defaults unchanged) | ~30 s in imports, ~12–15 s in incident bundles (estimate) | Product test seam; owner decision |
| 10 | Per-test database drops in exclusive single-unit generations | 266 s on heavy tests (787 s per `check`), with 4–24 s stalls consistent with forced checkpoints; REQ-357 requires eager per-test retirement and REQ-804 preserves normal checkpoint behavior | Let databases inside a single-unit exclusive generation retire with the generation | Up to 266 s heavy work | Spec change (REQ-357); weigh against eager-cleanup intent |

Tier 1 (rows 1, 2-replay, 3, 5-sharing, 6) are test-local and need no spec change: about 200–280 s of heavy work, roughly 70–90 s of `check` wall at 3 lanes. Rows 4a, 7 are shared test-support changes. Rows 8–10 need owner or spec decisions.

#### G3 fixes applied (2026-11-22, committed `500e3bdda`)

| Fix | Change | Row before | Row after | Notes |
| --- | --- | ---: | ---: | --- |
| 1 | `TestReferenceWorkspaceOperationCleanup_Integration` keeps `content_rejection`, `cancel`, `index_failure` and the historical cases; the `timeout` case moves to `TestReferenceWorkspaceVerificationTimeout_Integration` in new row `module.reference_data.integration.verification_timeout_classifies_the_operation_an_4ef0203684` (profile `standard`, still exclusive and dedicated) | 65–77 s heavy | 4.0 s heavy + 61.5 s on an ordinary lane | Same assertions; row ID from `make author-test-row-id`; estimates 17 s and 70 s; `source-check CHECK=catalog` passes |
| 2 | `TestCurrentImportWorkflows_Integration` restarts once and replays twice on that server, instead of restarting before each replay | 194.9 s (isolated) | 185.8 s | Same assertions (replay after restart, repeated replay stable). Saves 20 server starts and logins, about 9 s; the code-read estimate of 25–35% was wrong |
| 2b | Contention robustness for the same test: seeded actor and session (`SeedActor` + `SeedSession`) instead of `SeedLocalUserFlags` and four password logins per subtest; `pg_locks` waits scoped to the test database; this test's 10–20 s waits raised to a 2-minute bound and the shared `importtest.WaitJobTerminal` bound raised from 5 s to 60 s | 185.8 s | 175.0 s | About 88 fewer 600,000-iteration PBKDF2 hashes per run. Waits still return as soon as state settles, so only a stuck run is affected. The 5 s job retry and recovery-scan waits (~45 s per run) remain; they need the job-policy seam (#9) |
| 3 | `TestApprovedMappingApplyAdmission` builds all 42 cases first and shares one deployment; each case gets its own session, unit and table IDs and idempotency keys, the injected change is armed only around its apply with counters reset, and the outcome check is scoped to its session. `publicationFixtureRuntime.bindTest` points failures at the running subtest | 59–91 s | 4.6 s | A temporary probe failing only case 42 proved all 42 cases run |

First combined measurement (`g3-check01`, fixes 1–3, before 2b): graph 959 s (984 s before); heavy work 2,386 s (2,766 s before, −14%). The run failed in an unchanged unit (G19).

### G4 — Graph admission ignores physical footprint

- **Evidence.** In `check`, up to 12 of 19 CPU tokens held by units blocked in host admission; 197 CPU-only units waited more than 300 s while CPUs were idle. In `ci`, the same blocking sets most of the wall: average concurrency 3.9, and the critical-path unit waited 2,822 s for logical CPU held largely by units stuck in host admission. CPU-only units also queue inside host admission behind larger waiters, which needs the untruncated admission log (G9) to attribute between resident occupancy and the oldest-waiter rule (REQ-803). The compiler already computes combined physical allocations per unit ([model.mjs](../../tools/harness/scheduler/work-graph/model.mjs) around line 155), but the engine does not use them for admission.
- **Attribution from the complete admission log (`g9-check01`).** The largest denial class has no resource deficit at all: 361 decision records, spanning 2,723 s of observed waiting, were denied only by queue priority. For CPU-only units it is 123 records and 1,482 s. Their persistent deficits are empty, so REQ-803 forbids backfill: fitting work may not bypass an older waiter that would fit once active work drains. Where a deficit exists it is mostly `process`; at those denials resident services hold a median of 66 of the 76 slots and active work holds 10. Blocking therefore has two layers: logical CPU tokens held by units waiting in host admission (graph level), and the oldest-waiter rule amplified by resident occupancy (host level).
- **Remediation.** Two parts. (a) Host level: amend REQ-803 to permit deficit-disjoint backfill. A fitting request may bypass an older waiter when its claims draw on none of the resources in that waiter's current deficit, so the waiter's progress is never delayed by the bypass. With G5 removing resident process-slot charges, CPU-only work becomes disjoint from PostgreSQL waiters. (b) Graph level: make graph-local admission footprint-aware.
- **Status.** (a) is committed (`500e3bdda`) as a deficit-non-increase rule rather than a disjointness test: a later request may go ahead of an older shared waiter only if admitting it increases none of that waiter's current deficits (computed with the same weighted evaluator, including the later request's prospective residents). Descendants of a branch admitted ahead of a waiter stay bound by that waiter, because weighted descendants can exceed their ancestor's claim; branches admitted before the waiter keep their drain entitlement, so no deadlock arises. Code in `mutate` in [admission_linux.go](../../internal/testutil/harnessadmission/admission_linux.go); new tests `deficit_disjoint_backfill_never_delays_an_older_waiter` and `backfilled_branch_descendants_respect_the_bypassed_waiter`; three existing tests updated where both requests fit after a release. Alone, (a) changed little (`g4a-check01`, 990 s) because nearly every waiter lacked process slots, which every unit claims. With G5 (`g5-check01`), host-admission waiting fell from 5,485 to 705 unit-seconds and only one or two units wait at a time, so (b) is deferred: re-evaluate it with `ci`, whose browser lanes add residents. A unit's admission footprint is its active claims plus the prospective resident claims it would create (an exclusive cluster, a first shared service). The engine starts a unit only when the footprint fits the graph's view of capacity, and otherwise keeps ranking smaller fitting work. Host admission stays the cross-process authority (TH-HARNESS-REQ-381 and TH-HARNESS-REQ-803 oldest-waiter priority), so the two queues stay separate as the observation rules require.
- **Area.** Specification (Section 2.1, REQ-803; Section 10.2), implementation (`engine.go`, `model.mjs`), tests (scheduler self-tests and engine tests).
- **Rationale.** One claim model, read from the topology, drives both queues. The graph stops making promises the host will refuse, which removes the blocking at its source instead of compensating for it.
- **Long-term benefit.** Adding a service type or resident profile changes one topology entry, and the scheduler follows automatically. Starvation becomes structurally impossible within one invocation.
- **Compatibility.** Unit events keep their vocabulary. Infeasible units stay queued instead of emitting `started` early. The admission-record schema gains footprint fields (version bump shared with WS4).
- **Risk if unresolved.** Every aggregate that mixes PostgreSQL and CPU-only work loses 10+ minutes of parallelism, and adding more service-backed rows makes it worse.
- **Validation.** No CPU-only unit waits more than 30 s while CPU tokens are free. CPU-only units are never denied for priority alone when they draw on none of the oldest waiter's deficit resources. The `check` wall falls with heavy work held constant. Scheduler fairness tests (oldest-waiter, exclusive barrier, rank) pass. New engine tests cover a footprint-infeasible unit not blocking a fitting one.

### G5 — PostgreSQL concurrency as an emergent property

- **Evidence.** Exclusive units are charged a PostgreSQL lane twice and 9 process slots against a pool derived from CPU count. The effective cap of about 8 concurrent exclusive units appears nowhere as a stated policy.
- **Remediation (G5a committed in `500e3bdda`; G5b reverted).** Two changes, chosen over the originally proposed `postgres_clusters` resource because each fixes the meaning of an existing resource instead of adding one:
  - **G5a.** `process_slots` now derive from the effective operating-system process limit (the smaller of the soft per-user limit and a positive cgroup `pids.max`) with a 25% margin, falling back to 4 × CPU tokens only when no limit is available. Section 10.2 capacity table amended; registry and schema cut over to `cartulary.scheduler_resource_registry.v9` (policy `process_limit_with_margin`), v8 retired. On this host: 95,394 slots instead of 76. Code: `processSlotsFor` and `processLimit` in [capability.mjs](../../tools/harness/scheduler/work-graph/capability.mjs); validation in [scheduler-resources.mjs](../../tools/harness/scheduler/scheduler-resources.mjs).
  - **G5b (reverted).** It stopped charging a Go unit a second `postgres` lane for its own exclusive generation. That doubled concurrent PostgreSQL work to about 16 units, saturated this host's disk (checkpoint sync per `check` 611–720 s before, 1,270–1,480 s after) and made I/O-heavy tests and cleanup budgets fail, without shortening the heavy-lane-bound wall. Lowering the lane default to 8 instead would throttle browser lanes (four lanes need 12). Reverting restores the calibrated accounting: about 8 concurrent Go units on 16 lanes, browser math unchanged. REQ-803 now states that the active and resident `postgres` claims are distinct and that the default lane count is calibrated for both.
- **Area.** Specification (Section 10.2, REQ-804 resident charging), machine inputs (registry, topology claims, schemas: registry v8 → v9, capability snapshot v1 → v2, override v1 → v2), implementation (`capability.mjs`, `scheduler-resources.mjs`, native admission), tests.
- **Rationale.** Capacity that matters should be named and owned, so it can be tuned and reasoned about.
- **Long-term benefit.** Each knob means one thing. Hosts with more memory can run more clusters without touching unrelated pools.
- **Compatibility.** Override files using v1 must be rewritten; no dual schema support. Retained snapshots stay historical.
- **Risk if unresolved.** Tuning any pool has unpredictable effects on PostgreSQL concurrency, and the hidden cap persists after G4.
- **Validation.** Capability snapshot reports `postgres_clusters` with its source. Admission diagnostics show no `process` or `postgres` deficits caused by resident double charging. With G4, PostgreSQL-backed concurrency reaches the authored cluster cap.

### G6 — Exclusive generation startup and residency

- **Evidence.** Measured from test-services journals in `g5-check01`: container start median 5.4 s (749 s over 89 generations) and template migration median 9.8 s, up to 28.7 s under load (1,070 s). Heavy units pay 209 s of this on the critical path. Single-use generations are retired asynchronously after terminal release.
- **Remediation.**
  1. Add allocation-lifecycle phase records for container start, readiness, role initialization, template migration, sealing checkpoint and retirement (WS1 profiling, made affordable by WS4 volume cuts).
  2. If template migration dominates, seed new exclusive generations from a sealed, migrated data directory keyed by provisioning identity (image digest, migration digest, role policy). Sealing and its checkpoint already exist (REQ-804); the snapshot persists that sealed state across generations.
  3. If retirement lag holds capacity, release a single-use generation's claims at settlement of its terminal release and make retirement concurrency an authored bound.
- **Area.** Specification (REQ-804 provisioning identity and retirement), implementation (`harnessfixtures`), tests.
- **Rationale.** Startup cost is paid 125 times per `check`. Caching the deterministic part removes it without sharing mutable state between units.
- **Long-term benefit.** Adding migrations no longer increases every exclusive unit's startup.
- **Compatibility.** Provisioning identity gains a snapshot digest; attached sessions with older identity are rejected and rebuilt.
- **Risk if unresolved.** Startup grows with schema size and multiplies with exclusive row count.
- **Validation.** Median exclusive acquisition ≤ 3 s. Template isolation and durable-WAL acceptance criteria in REQ-804 still pass.

### G7 — Retained-secret scan cost

- **Evidence.** ~120 s after every `check`; single-threaded; per-secret substring search; a new slice allocated per 64 KiB chunk.
- **Remediation.** Keep the walk and its per-entry safety checks (ownership, symlink refusal, mode, link count, stability). Scan file contents in a bounded worker pool. Replace per-secret `bytes.Contains` with one multi-pattern automaton built once per scan. Reuse buffers.
- **Area.** Implementation (`harnesssession/scan_linux.go`), tests. TH-HARNESS-REQ-600 already permits this; no specification change.
- **Rationale.** The scan is mandatory and must stay complete; making it efficient is the only acceptable lever besides retaining fewer bytes (G8).
- **Long-term benefit.** Scan cost scales with bytes ÷ cores instead of bytes × secrets.
- **Compatibility.** Verdicts and the `cartulary.harness_retained_secret_scan.v1` record are unchanged.
- **Risk if unresolved.** Every graph target pays a cost proportional to retained bytes, and it grows as fixtures grow.
- **Validation.** Same verdicts on the redaction and scan fixtures behind TH-HARNESS-AC-011 and TH-HARNESS-AC-160, plus new cases for chunk-boundary matches and many secrets. Post-graph time ≤ 15 s on a successful `check` root after G8.

### G8 — Bulk fixture bytes retained on success

- **Evidence.** Six 95 MB ATT&CK packs per run; Network Flow materializations up to 113 MB, which TH-HARNESS-REQ-407 requires under the run root until result-root cleanup.
- **Remediation.**
  1. Reference-data support records each envelope's manifest, digests and signature metadata in the run root and writes pack bytes only when the owning test fails. Deterministic signing (G3) collapses duplicates.
  2. Amend REQ-407 so a passing Network Flow fixture comparison keeps `actual.json`, transcript comparisons and digests, and releases the remaining materialization at unit finalization. A failing comparison keeps the full bundle.
- **Area.** Specification (REQ-407), test support, tests.
- **Rationale.** Evidence must let a reviewer judge the result. A digest plus the compared outputs does that for a pass; the full bundle matters only for diagnosis.
- **Long-term benefit.** Run roots shrink tenfold, which also shrinks scan time, retention pressure and copy cost.
- **Compatibility.** Tools that read retained packs from passing runs, if any, must read the digest record. Search confirms before cut-over.
- **Risk if unresolved.** Disk growth of about 1 GB per `check` and scan cost both scale with fixture size.
- **Validation.** Successful `check` root ≤ 150 MB. A deliberately failing fixture comparison retains its full bundle. A deliberately failing reference-data test retains its pack.

- **Status (2026-11-22, uncommitted).** Done as amended REQ-407. `networkflowfixtures.Run` releases `inputs/` and `produced/` after a pass and records `materialized_input_root: null`; the summary keeps manifest, bundle and produced-artifact digests. Keeping `actual.json` was dropped: a pass means it matched the committed expectation, and it reaches 17 MB. `irfixtures` writes `comparison.json` (now with `inputs_retained`) and releases the admitted copy unless the test failed. Reference-pack fixtures always publish `public/bootstrap.json` under the container-digest directory and publish `failure/container.pack` only when the owning test fails, in a separate tree so passing and failing tests sharing a digest never conflict. Shared helper `fixtureartifacts.ReleaseTree` restores owner permissions on the sealed read-only copies before removal.

### G9 — Wait-segment and admission-record churn

- **Evidence.** 110,873 wait-segment pairs per `check` (63,988 `resources`, 46,885 `rank`). TH-HARNESS-REQ-371 closes a segment whenever blocking unit IDs change, so every admission re-segments every waiting unit. The spec already tells reducers to compact holders. Host-admission records: 173,449 in the baseline and 311,463 with 3 lanes, of which about 3,200 fit the cap.
- **Remediation.** Two stages.
  1. **Admission records (verified, uncommitted).** On `g9-check01` the host-admission section is `complete` with 0 omissions: 2,366 records (1,262 decisions) for 547,957 observations in 5.8 MB, against 186,482 omitted records in the reference run. `make harness-observability-check` passes with `full_validity=1`, and the critical-path `host-admission` view reports complete coverage. TH-HARNESS-REQ-857 now defines decision identity: request, mode, grant and transaction outcome, requested claims, effective capacities, required ancestors, the sets of resources in current and persistent deficit, and whether priority or exclusive-fence blockers exist. Consecutive decisions coalesce while identity holds; queue position, deficit amounts, residents, holders and blocker identities are context carried from the last observation. Zero claim and deficit quantities are omitted; capacities stay complete. The record shape is unchanged, so `cartulary.harness_host_admission_record.v3` and its readers stay; existing records are valid instances of the relaxed rule. Code: `decisionIdentity` and `compactDecision` in [admission_observation_linux.go](../../internal/testutil/harnessruntime/admission_observation_linux.go); test `TestRuntimeObservations/admission_decisions_coalesce_by_identity_not_retry_frequency`.
  2. **Wait segments (reopened).** Replaying `ws0-baseline-check01` showed that dropping blocking units from segment identity removes only 5% of segments (109,012 → 103,124), and keying on reason alone still leaves 93,276. The churn is waiting units flipping between `resources` and `rank` at each scheduling instant (93,000 of the transitions; up to 385 boundaries at one instant). I expected G4/G5 to shrink it by shortening waits; `g5-check01` disproved that (109,042 pairs, 175 MB) even though host-admission waiting fell 87%. The queue is inherent: 364 units contend for 19 CPU tokens for the first ~600 s, and every token release flips every ready unit. A remedy must change REQ-371's segment model itself, for example recording a ready unit's rank/resource alternation as one segment with per-reason totals; it needs its own design before any schema change.
- **Area.** Specification (REQ-371, observation records), schemas, implementation (engine, admission observation, readers), tests.
- **Rationale.** The record should describe why a unit waited, not every change in who else ran.
- **Long-term benefit.** Event volume scales with units instead of units × transitions. Diagnostics stop truncating, which unblocks G6 profiling.
- **Compatibility.** Readers drop v4/v3 support; older runs stay historical evidence. `explain-run` and `test-run-status` change in step.
- **Risk if unresolved.** Event volume grows quadratically with graph size; diagnostics stay sampled.
- **Validation.** Stage 1: host-admission section `complete` with zero omitted records on a diagnostic `ci`, and the retained-evidence readers accept the run. Event volume: `unit-events.ndjson` ≤ 10 MB for `check` after G4, with no change to segment semantics.

- **Footprint note (2026-11-22).** With G8 in place, the event log dominates a `check` root: in `post-distclean-check01` (diagnostics off), `unit-events.ndjson` is 163 of 208 MB, and 98% of it is 102,968 `wait_started`/`wait_ended` pairs. The REQ-371 wait-segment redesign is therefore also the main remaining disk lever per run.

### G10 — Temporary-directory leaks

- **Evidence.** About 20 leaked directories per clean `check` from five `_Process` tests, containing TLS private keys. 52,843 `go-build*` directories from interrupted runs. All test processes share one machine-wide `TMPDIR`/`GOTMPDIR`.
- **Remediation.**
  1. Give every graph invocation a private scratch root for `TMPDIR` and `GOTMPDIR`, removed by invocation cleanup and reclaimed by the stale janitor after dead-owner proof, like other harness runtime roots.
  2. Fix the re-exec pattern: the child helper runs its work and returns an exit code without calling `os.Exit` inside a test function. Any directory it needs comes from the parent's `t.TempDir()` by explicit argument. Add a shared test helper so new process tests follow it.
  3. After both land and with owner approval, remove the existing leaked directories once.
- **Area.** Specification (Section 13 runtime-root ownership), implementation (runner environment), tests (`internal/app/server`, `internal/app/operator`).
- **Rationale.** Scoping temporary space to an owner makes leaks impossible to outlive the invocation, whatever a test does.
- **Long-term benefit.** No private key material lingers on disk; no manual cleanup.
- **Compatibility.** Tests that assume a stable machine-wide temporary directory break visibly; none is known.
- **Risk if unresolved.** Unbounded disk growth and lingering secrets outside the retained-secret scan's reach.
- **Validation.** After a clean `check`, a cancelled `check` and a `test-slice`, no new entries exist under the machine temporary roots. The janitor reclaims a scratch root left by a killed invocation.

- **Status (2026-11-22, uncommitted).** Cause found: Go's `t.TempDir()` creates roots under `GOTMPDIR` when set, not `TMPDIR`, so the five `_Process` tests' `TMPDIR=` override never applied and each child that exits through `os.Exit` leaked a TLS-key directory into the shared `GO_TMP_DIR` (7 per run of one test, measured in `g10-probe02`). Fixes: (1) the graph runtime creates `invocation-*` beneath `GO_TMP_DIR` with an owner proof, projects it as `GO_TMP_DIR` and `GOTMPDIR` to units and fixtures, removes it at settlement and reclaims dead-owner siblings (`harnessruntime/gotemp_linux.go`); (2) the `_Process` tests pass `GOTMPDIR` with `TMPDIR`. `TMPDIR` is deliberately not scoped: host admission and the session socket registries live there.

### G11 — Unbounded retained-result growth

- **Evidence.** 15,994 runs, 122 GB. `make clean` removes all default results or none, and the NLSpec forbids caller-supplied deletion lists.
- **Remediation.** Add a public retention command with an authored policy: maximum age, maximum total size and a minimum number of recent runs per target. Protect pinned roots: any root named by an evidence-roots file, release evidence or an explicit pin. Follow the Section 13.4 dry-run contract and report what would be removed. Optionally warn at run start when the budget is exceeded; never delete automatically.
- **Area.** Specification (Section 13), task surface, implementation, tests.
- **Rationale.** Evidence retention needs a lifecycle; all-or-nothing deletion pushes users to keep everything.
- **Long-term benefit.** Disk use stays bounded without risking roots that release evidence depends on.
- **Compatibility.** Additive command. `make clean` is unchanged.
- **Risk if unresolved.** Disk exhaustion. Users fall back to `make clean` and lose evidence they meant to keep.
- **Validation.** Dry-run lists exactly the expected roots on a synthetic tree. Pinned and referenced roots survive. The command refuses roots it cannot prove it owns.

### G12 — Go build-cache growth

- **Evidence.** 182 GB, about 40 GB per day of genuine churn; Go's trim works.
- **Remediation.** First measure cache bytes written per invocation and per build variant (race, tags, CGO setting). Remove variants that carry no semantic weight. Then add a bounded cache-maintenance command under the readiness-cache owner with a size budget, separate from `make clean`, which must not remove external caches.
- **Area.** Implementation, specification (Section 13 cache ownership).
- **Rationale.** Fewer variants reduce both cache growth and recompilation time; a budget handles the rest.
- **Long-term benefit.** Predictable disk use; faster cold builds.
- **Compatibility.** None for results.
- **Risk if unresolved.** Disk pressure on smaller hosts.
- **Validation.** Recorded bytes per variant before and after; cache size stays under budget across a week of normal use.

### G13 — Aggregate composition and missing measurements

- **Evidence.** In `ws1-ci01` the four quiet measurement groups ran 96 s against 7,324 s estimated (about 76× too high), plus a 285 s drain before them. Planner estimates put `release-check` measurement at 60,423 s; at the `ci` ratio the real figure may be under 15 minutes, but that is unmeasured. Other browser estimates also miss (the six a11y groups: 1,419 s estimated, 658 s observed in total in an earlier run).
- **Remediation.**
  1. Measure one `ci` and one `release-check` with diagnostics (WS1), on an otherwise idle host.
  2. Recalibrate authored estimates from qualified runs, as TH-HARNESS-REQ-865 permits.
  3. Decide with the Core 05 owner whether performance measurement stays inline. The recommended structure: `release-check` verifies measurement evidence from explicitly supplied retained roots through `release-evidence-verify` (2026-11-06 targeted release amendment), and measurement runs as its own explicit qualification command. `ci` runs no quiet measurement groups.
- **Area.** Measurement; specification (aggregate membership clauses); Core 05 alignment for benchmark evidence; machine inputs.
- **Rationale.** Correctness gates and performance qualification have different cadence and host requirements. Coupling them makes every correctness run pay for quiet, serialized measurement.
- **Long-term benefit.** `ci` and `release-check` become fast enough to run routinely; measurement keeps its quiet-host fidelity on its own schedule.
- **Compatibility.** Release procedures must name measurement roots explicitly. Existing aggregates lose members, recorded in the spec.
- **Risk if unresolved.** Wrong estimates distort LPT ranking for every aggregate. The structural decoupling matters less for `ci` than first estimated; decide D3 after measuring `release-check`.
- **Validation.** Measured walls recorded. Release evidence verification fails without measurement roots and passes with qualifying ones.

### G14 — Estimate drift and diagnostic truncation

- **Evidence.** Execution index capped at 4,096 records. Host-admission records: about 2% retained in `check`, and 0.14% in `ci` (2,269,576 dropped; coverage ends at 669 s of 3,279 s), which hides the main `ci` bottleneck. Measurement estimates are about 76× too high; other browser estimates miss by about 2×.
- **Remediation.** After G9, confirm diagnostics fit their caps; raise caps only if a measured `check` still truncates. Run the existing estimate audit (`estimate_audit`, `heavy_lane_candidate`) on each qualified baseline and update authored estimates in the same change as the behavior that moved them.
- **Area.** Machine inputs, implementation.
- **Rationale.** Scheduling quality depends on estimates; diagnosis depends on untruncated records.
- **Long-term benefit.** LPT packing stays accurate as tests change.
- **Compatibility.** None.
- **Risk if unresolved.** Packing and ranking degrade silently.
- **Validation.** Zero omitted records on `check`; estimate audit reports no findings above its threshold.

- **Packing rebalance (2026-11-22, uncommitted).** From the qualified audit of `pack-base-check01`, 29 row estimates moved to the mean observed test time of two passing runs (`pack-base-check01`, `post-distclean-check02`), rounded up to whole seconds, wherever the change exceeded both 5 s and 25%. These were 22 heavy rows and the two drifted non-heavy cohorts' rows; 7 rows that used the 5 s evidence-class default gained their own estimates. The planner now splits the reference-data heavy rows into cohorts of 224 s and 146 s instead of one that overran at 302 s. Measured in `pack-rebal-check01`: makespan excess over a perfect three-lane split fell from 58 s to 42 s and partly idle lane time from 93 s to 66 s, but heavy work grew 3,263 → 3,375 s, so the graph wall moved 1,152 → 1,171 s, within noise. Packing is not a significant lever while G24 and fixture acquisition (G6) hold the heavy lanes; the estimates stay because they are more accurate.

### G15 — Fallow web dead-code policy failure

- **Evidence.** `operation:harness.frontend_fallow_static` failed in `ws1-ci01`. The bounded web policy found five symbols: `reconnectBaseDelayMs` and `reconnectMaxDelayMs` in `apps/web/src/collaboration/incidentCollaborationSessionPlan.ts`, `publicErrorStatusText` and `publicErrorCode` in `apps/web/src/shared/publicError.ts` (unused exports), and `HistoryActionOperation` in `apps/web/src/workbook/history/workbookHistoryOperation.ts` (unused type).
- **Remediation.** For each symbol, confirm it has no consumer, then remove the export, or the symbol if nothing uses it internally. Do not add suppressions; the policy forbids per-file suppression growth.
- **Area.** Implementation (frontend).
- **Rationale.** Same as G1: aggregates must be green before they can serve as measurement baselines.
- **Long-term benefit.** `ci` failures stay meaningful.
- **Compatibility.** None; the symbols are unused.
- **Risk if unresolved.** Every `ci` stays red.
- **Validation.** `make frontend-fallow-static` passes; `make lint CHECK=frontend` and the affected Vitest rows pass.

### G16 — Admission polling

- **Evidence.** A request that misses admission sleeps 50 ms and retries ([lease_linux.go](../../internal/testutil/harnessadmission/lease_linux.go) line 168). Each retry rebuilds logical residents, runs a cross-process transaction under `flock` (spinning in 1 ms steps on contention) and runs a pressure-retirement evaluation. `ws1-ci01` made about 2.34 million decision observations in 55 minutes, about 690 a second, with 10–17 waiters for long stretches.
- **Remediation.** Give the admission root a state generation that every committed grant, release or reclamation advances. A waiter re-runs its transaction only when the generation changes, when its own logical preparation changes, or after a bounded fallback interval that preserves dead-owner reclamation. Keep the oldest-waiter priority unchanged.
- **Area.** Implementation (`harnessadmission`), specification (REQ-803/REQ-381 waiting semantics), tests.
- **Rationale.** Admission can only change when shared state changes; retrying on a timer spends CPU and lock time to rediscover the same answer.
- **Long-term benefit.** Waiting cost becomes proportional to state changes, not waiters × time, so larger graphs and parallel invocations scale.
- **Compatibility.** Admission state root gains a generation file; the root is already versioned by generation, so a new root generation cuts over cleanly.
- **Risk if unresolved.** Admission overhead grows with the number of waiters and competes with test work for CPU and the admission lock.
- **Validation.** Same grant order on the scheduler fairness tests; admission transactions per `ci` drop by at least 10×; dead-owner reclamation tests pass.

### G17 — Heavy-lane critical path: attribution and contention

Rescoped 2026-11-23 from "Subtest timings are discarded" after phase 2. `check`
is now bound by heavy-lane test work (about 2,500 s ÷ 3 lanes). This entry holds
everything known about what that work waits on, and the fixes in order.

**Evidence.**

- *Attribution gap (the original G17).* The Go runner records every test and
  subtest's terminal action and elapsed time from `go test -json` (the
  `terminal` map in [go.mjs](../../tools/harness/execution/runners/go.mjs)) but
  keeps only top-level row durations. Passing runs retain no Go output,
  including in verbose mode (`g3-verbose-probe01`). TH-HARNESS-REQ-844 forbids
  test titles in the secure execution index.
- *Correction to the phase-2 close-out.* Heavy units do not slow each other on
  CPU. In `g6-check01` and `g2b-lane4-check02` the host uses 6–9 of 24 cores
  (`cgroup_context` samples in `diagnostics/resource-samples.ndjson`), with CPU
  stall (`guest:cpu` pressure, `some`) at 1–3% outside short bursts.
  Long-lived test processes average 0.3–0.6 cores. Heavy-lane time is
  latency-bound, and the disk still stalls work: `guest:io` `full` pressure is
  9–17% of the run. G6 removed the provisioning I/O, not the tests' own I/O.
- *CPU bursts from under-declared operations.* Static-analysis and build
  operations (`go_gosec_targeted`, `go_vulncheck`, `lint_go_staticcheck`,
  `lint_go_vet`, `lint_go_format`, `sourcecheck_build`, `codegen_toolchain`,
  `json_shape_check`, `reference_pack_runtime`) declare no resource claims in
  [harness_work_graph_owner.json](../../tools/harness_work_graph_owner.json),
  so each is admitted as one CPU token. The tools nonetheless run with default
  `GOMAXPROCS` across all 24 cores. When the block runs, the host jumps to
  14–21 cores with 21–65% CPU stall: 380–410 s in `g6-check01`, then 690 s and
  740–750 s in `g2b-lane4-check02`. The spec's rule that CPU contention is
  bounded by `cpu_tokens` (§10.2 `process_slots` row) does not hold for them;
  TH-HARNESS-REQ-379 bounds `GOMAXPROCS` only for Go test children.
- *Why the same two tests fail.* Both failures in `g2b-lane4-check02` (and in
  the pre-G6 four-lane pair) coincide with a burst. Four lanes scheduled those
  rows into the burst; on three lanes they ran in the quiet tail, overlapping
  5–6 units instead of 50–115. Both rows run single-processor: a PostgreSQL Go
  unit's `GOMAXPROCS` equals its one-lane PostgreSQL claim
  (TH-HARNESS-REQ-354), so the in-process app server shares that processor, and
  spawned operator processes inherit it. Each also has little slack:
  - `TestNetworkFlowPublicDefaultLimitsCommitAcceptedRowLimit` asserts a
    product claim: the default 250,000 accepted rows commit within the default
    30 s extension transaction-participant budget. The whole row takes 28–31 s
    on three lanes (`w27-check01`, `g6-check01`, `g6-check02`) and 34–36 s on
    four. In the failing run the two 25 MB source passes took 5.3 s and 24.1 s
    before `extension_transaction_timeout`. On three lanes the second pass
    takes 16–20 s (corrected after G17d; this said "instead of 5.3 s", which is
    the first pass).
  - `TestCanonicalOperatorRestoreBundle_Process/expired_source_retention` was
    killed by the test's own hang guard. `runOperatorBinary` kills the operator
    after a fixed 15 s; the call was a quick `stale_backup_unacknowledged`
    rejection that asserts no timing. The row takes about 31 s on three lanes
    and 78–90 s on four. Twenty-two calls share that 15 s guard
    (`operator_process_test.go` 15, `portable_restore_process_test.go` 5,
    `target_control_process_test.go` 2).
- *Where test I/O goes.* PostgreSQL containers write 62.4 GB per `check`
  (`g6-check01`; 70.9 GB in `w27-check01`) while using about 1,000 s of CPU in
  total. Template clones dominate: 1,302 per `check`, each `CREATE DATABASE …
  STRATEGY WAL_LOG` of a 19 MB template writing 9.8 MB of WAL plus 19 MB of
  dirty pages that a later checkpoint or the cluster's shutdown flushes. That is
  about 38 GB. Clones are spread at about one per test across roughly a
  thousand tests (the largest test makes 6), so there is no hotspot. Retired
  generations shut down gracefully, flushing dirty clone pages just before the
  volume is deleted. That cost is not yet measured.
- *Four lanes.* Heavy work rose 2,490–2,537 s → 3,019–3,026 s (runner time
  2,379–2,407 → 2,804–2,806 s) with checkpoint sync unchanged at 4 s, so the
  fourth lane's capacity goes to I/O contention and the CPU bursts.
- *Correction after the G17a validation.* The CPU bursts are not what the
  failing tests wait on, and operations are not their only source:
  - Total CPU stall is small: 21–35 stall-seconds per `check` in every run
    before and after G17a, concentrated in 3–5 windows of 10 s.
  - The harness samples attribute only 3–7 of the 13–19 busy cores in a burst.
    The rest belongs to short-lived children (compilers, workers) that start
    and exit between samples. Bounding operation `GOMAXPROCS` left the bursts
    in place, so their source is not yet identified.
  - The disk is the binding contention. `guest:io` `full` pressure averages
    8–12% of the run, with 9–33 windows of 10 s above 15%, often in the
    window after a write surge. During the failing step of each of the four
    post-G17a failures (two of them first seen in 20 retained runs), CPU stall
    was 0–10% and the host used 3–12 of 24 cores, while `io_full` was 13–27%:
    - `module.reference_data`, `TestRefreshAdmissionEligibilityMatrix_Integration`,
      at 188 s: the server went fatal (`extension_integrity_failure`) while
      cancelling a job blocked at a test barrier.
    - `module.incidentbundles`, the ATT&CK round-trip, at 79–109 s: an import
      job did not finish within the test's 30 s poll.
    - The network-flow row-limit test in both four-lane runs.
  - In `g2b-lane4-check02` the network-flow failure did end in a CPU burst
    (740 s) after 700–720 s at 12–15% `io_full`, so both pressures can push
    that row over its budget.

**Remediation**, in order:

1. **G17a — Bound operations to their CPU claim** (specification, machine
   inputs, implementation). Every operation unit declares a resource profile
   whose CPU claim reflects its real parallelism. The compiler gives it
   `GOMAXPROCS` (and, for `go` commands, `-p`) equal to that claim, as REQ-379
   already does for Go test children. Operations are off the heavy critical
   path, so bounding them costs no wall time. Amendment A16. **Not adopted:**
   validation failed (see Results); the attempt is kept on local branch
   `g17a-attempt` (`2f23c6e44`).
2. **G17b — Derive process-test hang guards from the test deadline** (tests).
   `runOperatorBinary` and similar helpers bound a child by the remaining
   `t.Deadline()` minus a settlement margin, not a fixed 15 s. Explicit product
   deadlines a test asserts stay as they are. No assertion changes.
3. **G17c — Per-subtest timings** (specification, implementation, tests; the
   original G17). Under `HARNESS_DIAGNOSTICS=basic`, retain a bounded per-unit
   artifact of subtest durations keyed by the row's catalog identity plus an
   ordinal or digest of the subtest name, with names kept only where the spec
   permits. Decide the naming rule in the spec first (REQ-844). **Done**
   (`b98e95e17`, TH-HARNESS-REQ-869): redacted names beside the unit logs,
   outside the execution index (see G17c and G17f results).
4. **G17d — Capacity-row margin** (measurement, then machine inputs if needed).
   After G17a, measure the row-limit test's apply duration against its 30 s
   budget. Keep the product default; it is what the test proves. If the margin
   stays under about a third, give that row a capacity profile with two CPU
   tokens (and the matching PostgreSQL claim the rule requires), so its server
   is not single-processor. **Measured; no change:** a second CPU could
   shorten only the 5 s CPU-bound first pass (see Results).
5. **G17e — Four lanes, third attempt** (measurement). Rerun the G2 criteria
   after G17a and G17b. **Rejected a third time** (see Results).
6. **G17f — Test I/O** (measurement first, then specification where needed).
   - Measure the shutdown checkpoint of retired single-unit generations from
     the container log before removal. If material, propose an immediate stop
     for generations whose databases all retire with them. The harness keeps
     graceful shutdown deliberately (`published_harness_retains_ordinary_graceful_shutdown`),
     so this needs an owner decision (A17).
   - Critical-path priority: heavy-unit containers and processes get a higher
     CPU and block-I/O weight than ordinary units. Measure first whether the
     WSL virtual disk honours I/O weights.
   - With G17c data, move tests that clone only to read or to roll back onto
     the transaction capability, row by row (successors of G3.4).
   - **Measured** (see G17c and G17f results): retired generations have no
     shutdown checkpoint (A17 withdrawn), I/O weights are unavailable here, and
     clones are spread too thinly for a few moves to matter. WAL compression
     (A18) was added instead.
7. **G17g — Test-side waits from the test deadline** (test support, tests,
   REQ-864 clarification). A zero-timeout `Poll`/`PollJob` takes the test's
   deadline less a 30 s settlement margin. The sub-minute job-poll hang guards
   drop their fixed timeouts. **Done** (`4a30fd00c`).

- **Implementation (2026-11-23).**
  - *G17a (not adopted; branch `g17a-attempt`, `2f23c6e44`).* Drafted A16 in
    TH-HARNESS-REQ-379 and the resource-profile list. The topology gained
    `parallel_toolchain` (4 CPU, 2 I/O, 1,536 MB, 16 processes), assigned to the
    Go analysis operations (`staticcheck`, `vet`, `govulncheck`, both `gosec`
    and both error-declaration operations), Biome lint, the Go and web builds,
    the Go toolchain installs, the two Go `go run` compatibility checks, and new
    policy entries for the two `go test -race` contract operations. The
    work-graph compiler set `GOMAXPROCS` and `RAYON_NUM_THREADS` to every
    operation's CPU claim. A compiler test asserted both variables equal the
    claim for every operation in `check`.
  - *G17b (committed `3373cd3b5`).* `runOperatorBinary` bounds each operator
    child by the test's remaining deadline minus 30 s (five minutes without a
    deadline). All 13 explicit 30 s and 60 s guards now use it. The
    interruption test's 30 s command context and 15 s progress waits use the
    same bound.
  - *Targeted checks.* `g17a-generate01`, `g17-lintgo01`, `g17-recovery01`
    (the four operator process rows), `g17-srcgen01`, `g17-srcschema01`,
    `g17-mdlint01b`, `g17-contract-exec01` (`harness-contract SUITE=execution`,
    which runs the compiler tests): all pass.
  - *Baseline for validation.* Every earlier run has 48–66% CPU-stall windows
    during the analysis block (`g6-check01`, `g6-check02`, `g17-probe-check01`,
    `g2b-lane4-check01`, `g2b-lane4-check02`).
- **Results (2026-11-23).** Four diagnostic `check` runs (cache off) with G17a
  and G17b applied, against `g6-check01` and `g6-check02` (pass, graph 887 s and
  889 s, heavy work 2,490 s and 2,537 s, peak CPU stall 65% and 66%):

  | Run | Lanes | Result | Graph | Heavy work | Peak CPU stall | Failed rows |
  | --- | ---: | --- | ---: | ---: | ---: | --- |
  | `g17a-check01` | 3 | Pass 365/365 | 918 s | 2,552 s | 47% | — |
  | `g17a-check02` | 3 | Fail 364/365 | 948 s | 2,631 s | 50% | `module.reference_data` refresh-admission matrix |
  | `g17a-lane4-check01` | 4 | Fail 364/365 | 966 s | 3,067 s | 49% | Network-flow row limit |
  | `g17a-lane4-check02` | 4 | Fail 363/365 | 921 s | 2,881 s | 51% | Network-flow row limit; `module.incidentbundles` ATT&CK round trip |

  - *G17a: both criteria failed; not adopted.* Each run still has 3–5 windows
    above 10% CPU stall, peaking at 47–51%. Three-lane graph wall rose to 918 s
    and 948 s. At four CPUs the analysis operations' own durations stayed
    within their earlier ranges (`gosec` 18–19 s against 18–26 s,
    `govulncheck` 12–15 s against 4–18 s, `staticcheck` 2–5 s against
    2–13 s). The 4-CPU build operations (`build_server_harness`,
    `build_report_renderer`) used to start in the run's first 110 s. They now
    started at 584–654 s on three lanes, because four free tokens appear only
    once the heavy phase thins out. Heavy work also rose, and windows above
    15% `io_full` went from 9–16 to 24–27 per three-lane run. PostgreSQL
    concurrency in the first 600 s was unchanged (11.9–15.9 units in each
    150 s window, both pairs), so the extra disk stall points to host disk
    state, as in G25. The attempt was taken out of the working branch.
  - *G17b: met.* The operator process rows passed in both four-lane runs; they
    failed in `g2-lane4-check02` and `g2b-lane4-check02`.
  - *G17d: recorded, no change.* Both 25 MB source passes share the 30 s
    participant budget: in the failing four-lane runs they stopped at 29.9 s
    and 30.0 s (5.4 + 24.5 s and 7.4 + 22.6 s, after 15.7 MB and 18.9 MB of the
    second pass). The two passes took 21.0–24.1 s on three lanes (four runs),
    a margin of 20–30%, and 28.3 s in the passing four-lane run. Even in a
    quiet window (`g17a-check01`, 1–3% `io_full`, CPU idle) they took 21.3 s.
    The test process runs at about 1.0 core for the 5 s first pass and about
    0.5 core for the second, which waits on PostgreSQL. In the failing runs that
    wait coincided with 13–27% `io_full`. A two-CPU profile could shorten only
    the first pass, by at most about 2 s, so the row is left unchanged. It runs
    the product default close to its budget on this host. That headroom is a
    product-owner question, not a harness one.
  - *G17e: four lanes rejected a third time.* Both runs failed, and graph wall
    (966 s and 921 s) showed no gain over three lanes. The row-limit test has
    now failed in 4 of 6 four-lane runs and in none of 14 three-lane runs.
  - *New failures.* The `reference_data` and `incidentbundles` failures are the
    first for those rows in 20 retained runs. Both came early in the run (188 s;
    79–109 s) during `io_full` windows of 15–25%. The `reference_data` server
    selected a fatal integrity outcome while a cancelled job unwound from a test
    barrier; the response does not carry the fatal reason code, so the cause
    (likely a 2 s default cancellation grace overrun under disk stall) is
    inferred. Neither test changed.
- **G17c and G17f results (2026-11-23).**
  - *G17c (committed `b98e95e17`).* TH-HARNESS-REQ-869 and
    `cartulary.harness_go_test_durations.v1`. Under basic diagnostics each Go
    unit writes `unit-logs/row-<row-id>/go-test-durations.json`, with every test
    and subtest's outcome and Go-reported elapsed time from the parse that
    settles row outcomes. Names are redacted like unit logs (URL credentials and
    `cursor_token` values were masked in 13 real names) and kept out of the
    secure execution index. The file holds at most 4,096 observations; overflow
    is counted (901 in the Network Flow alias-fixture unit, 14 in one graph
    projection unit). Targeted checks: `g17c-generate01`, `g17c-contract01`
    (Go row-runner assertions in `public_registry_parity`), `g17c-shapes01`,
    `g17c-srcgen01`, `g17c-srcschema01`, `g17c-lintscripts02`; all pass.
    `g17c-check01` wrote files for 312 of 312 Go units and the retained-secret
    scan passed (4,731 files). Its one failure (`incidentbundles`
    `network_flow_portability`, first in 24 runs) ran while a WAL probe of mine
    added disk load (run mean `io_full` 13.3%, the highest recorded). The
    participant-deadline expiry and the contract-compatibility rejection share
    one error mapping, so that reason code cannot tell them apart.
  - *Heavy-lane attribution* (`g17c-check01`, inflated by the probe; shares,
    not absolutes). Heavy-lane time sits in a few long single tests, not in
    setup or clones: `TestCurrentImportWorkflows_Integration` 210 s (one test,
    no subtests), `TestATTACKProductionPackRestoresPinnedHistory_Integration`
    181 s, the Network Flow incident transfer 153 s, the ATT&CK snapshot
    bundle round trip 100 s (68 s in the production-license subtest), the
    reference-catalog round trip 93 s (61 s in embedded-destination
    verification), and the recovery referential-integrity test 94 s (29 s and
    24 s in two subtests). Build and binary start add 5–25 s per heavy unit.
  - *Shutdown checkpoint: none; A17 withdrawn.* Suite termination
    (`terminateLeasedService` in `tools/testservices/main.go`) force-removes
    each generation container with its volumes. Docker events show SIGKILL
    (signal 9, exit 137), so PostgreSQL writes no shutdown checkpoint. Teardown
    took 111 s over 90 generations (median 0.93 s, max 4.8 s) in `g17a-check01`,
    and heavy-unit release 33–41 s per run: at most about 11 s of wall.
  - *I/O priority: unavailable on this host.* Every WSL virtual disk uses the
    `none` scheduler (BFQ not offered), and the cgroups have no `io.weight` or
    `io.cost`. `io.latency` exists, but Docker's container cgroups are
    root-owned. Not pursued.
  - *Clones.* 1,300 template clones per `check` across 579 tests, at most 39 in
    any one test (`TestOperatorReferencePackRetainedAdmission_Integration` 39,
    `TestServerReferencePackRetainedAdmission_Integration` 35,
    `TestCredentialStateAndBootstrapFlows_Integration` 35,
    `TestStateRuntimeAdmit_ServiceBacked_InitializationValidationRollback` 34,
    `TestRestoreRejectsBypassedReferentialIntegrity_Integration` 30). Creation
    took 384 s in total, spread across lanes. Moving the top tests to the
    transaction capability would remove about a fifth of the clone I/O through a
    module-by-module test refactor, so it is deferred to row owners.
  - *WAL compression (A18).* A seed-container probe measured the WAL of one
    `WAL_LOG` clone of the migrated template under each `wal_compression` mode
    (bytes by LSN difference, five clones each):

    | Mode | WAL per clone | Five clones | Update after checkpoint |
    | --- | ---: | ---: | ---: |
    | `off` (current) | 9,451 KiB | 1,235 ms | 77,972 KiB |
    | `pglz` | 3,458 KiB | 2,602 ms | 66,672 KiB |
    | `lz4` | 3,797 KiB | 923 ms | 67,079 KiB |
    | `zstd` | 2,680 KiB | 3,151 ms | 61,496 KiB |

    `lz4` cuts clone WAL by 60% at no time cost (about 7 GB of the 62–63 GB
    containers write per `check`); `zstd` saves more but is CPU-bound. A18 adds
    `wal_compression=lz4` to the harness server command and the REQ-804 clone
    paragraph. Full-page writes, `fsync` and synchronous commit are unchanged,
    and the seeded-generation test now asserts all four settings. The setting
    enters the provisioning identity, so a new seed image was built. Targeted
    checks: `a18-lintgo01`, `a18-slice-pg01`, `a18-slice-hb01`
    (`harness.browser.integration.postgres_template_preparation`); all pass.
    Validation: one diagnostic `check`, `a18-check01`. Per the owner's
    direction, one `check` confirms correctness and paired runs are kept for
    final validations; `a18-check02` was stopped before it started.

    | Run | Container writes | Mean `io_full` | Windows > 15% | Graph | Heavy work |
    | --- | ---: | ---: | ---: | ---: | ---: |
    | `g6-check01`, `g6-check02` | 61.8 GB, 63.0 GB | 8.1%, 9.6% | 9, 16 | 887 s, 889 s | 2,490 s, 2,537 s |
    | `g17a-check01`, `g17a-check02` | 62.3 GB, 62.8 GB | 9.7%, 10.4% | 24, 27 | 918 s, 948 s | 2,552 s, 2,631 s |
    | `a18-check01` | 48.6 GB | 10.6% | 26 | 961 s | 2,737 s |

    A18 cut container writes by 22%, about twice the WAL estimate. Disk stall
    and wall did not improve, which fits a virtual disk whose stall follows
    flush count rather than bytes (every commit still flushes WAL). Since G6,
    graph wall has drifted from 887–889 s to 918–961 s and heavy work by up to
    10% with no code on the path that explains it, as with G25's host-state
    drift. One run cannot separate A18 from that drift. The run failed one
    row: the `incidentbundles` ATT&CK snapshot round trip, whose import job did
    not finish within the test's fixed 30 s poll (`waitJob` in
    `routes_helpers_integration_test.go`). This was the second such failure
    after `g17a-lane4-check02`, again early in the run (82–112 s) at 13–21%
    `io_full` with the CPU idle. That wait is a test hang guard, not a product
    budget, like the G17b operator guards. A18 is kept for the write reduction;
    adoption awaits owner review.
- **G17g (committed `4a30fd00c`).** A zero-timeout `Poll` or `PollJob` takes
  the test's deadline less a 30 s settlement margin, never below one second,
  as REQ-864 allowed; the spec now says a hang guard uses the test's deadline
  and a fixed deadline is for a wait the test asserts. Six sub-minute
  hang guards drop their fixed timeouts: `incidentbundles` `waitJob` (30 s),
  `waitJobWithStatus` (10 s) and `waitFailedJob` (40 s), the Network Flow job
  wait (10 s), fixture publication (15 s) and the harness fault test (12 s).
  Polls with one minute or more, and product budgets the tests assert (the
  30 s participant budget, the 2 s cancellation grace), are unchanged.
  Targeted checks: `g17g-generate01`, `g17g-lintgo01`, `g17g-slice01`
  (`harness.browser.unit.httptestx_helper_contract` with the new
  `TestPollDefaultsToTheTestDeadline`), `g17g-srcgen01`, `g17g-mdlint01`; all
  pass.
- **Closed (2026-11-23).** G17a was not adopted. G17b, G17c, G17g and A18 are
  committed. A17 was withdrawn, and G17d and G17e are recorded with no change.
  The rest moves to two follow-up gaps: heavy-row test work (G27, owner-level
  test changes guided by G17c timings), and flush-bound disk stall plus the
  unattributed CPU bursts (G28, measurement first). Final validation: a
  paired diagnostic `check` on `4a30fd00c` (cache off), against the G6 pair:

  | Run | Result | Graph | Outer | Heavy work | Container writes | Mean `io_full` | Windows > 15% |
  | --- | --- | ---: | ---: | ---: | ---: | ---: | ---: |
  | `g6-check01`, `g6-check02` | Pass, pass | 887 s, 889 s | 899 s, 900 s | 2,490 s, 2,537 s | 61.8 GB, 63.0 GB | 8.1%, 9.6% | 9, 16 |
  | `g17-final-check01` | Pass 365/365 | 857 s | 870 s | 2,383 s | 46.2 GB | 7.3% | 5 |
  | `g17-final-check02` | Pass 365/365 | 882 s | 893 s | 2,496 s | 48.4 GB | 8.7% | 21 |

  Both runs pass with no deadline failures, and graph wall is at or below the
  G6 pair (best yet: 857 s). Container writes are down 23–26% (A18). The
  mid-run analysis block still peaks at 67–70% CPU stall (G28). Duration files
  were written for 312 of 312 Go units in both runs; no leaked volumes.
- **Area.** Specification (A16; REQ-844 naming for G17c; A17 if adopted),
  machine inputs (operation resource profiles), implementation (work-graph
  compiler, Go runner), tests (process-test helpers).
- **Rationale.** The critical path is latency-bound heavy work that collides
  with unaccounted CPU bursts and shared disk I/O. Fixing the accounting
  model removes the bursts at their source. Per-subtest timings then show where
  the remaining heavy-lane time goes.
- **Long-term benefit.** Capacity means what the spec says it means; new
  operations cannot silently oversubscribe the host. Process tests stop
  failing on load alone. Test-cost work becomes measurable.
- **Compatibility.** Operation claims change packing and admission order, not
  results. Run-root schemas gain a bounded subtest artifact (G17c). A17 would
  change retirement behavior, so it waits for a decision.
- **Risk if unresolved.** Any change that shifts heavy rows into the analysis
  block reintroduces the two failures, even on three lanes. Four lanes stay
  out of reach, and test-cost work keeps relying on estimates.
- **Validation.**
  - G17a: in two diagnostic checks, no 10 s window exceeds 10% CPU stall; the
    analysis operations' own durations are recorded; wall is unchanged or
    better.
  - G17b: the operator rows pass under a four-lane run.
  - G17c: a diagnostic `check` retains subtest timings for every Go unit
    within the bound, and the secret scan and redaction tests pass.
  - G17d: the apply duration and budget are recorded.
  - G17e: the G2 criteria.
  - G17f: measured shutdown-checkpoint bytes and any priority effect, recorded
    here with run IDs.

### G27 — Heavy-row test work

Opened 2026-11-23 as a G17 follow-up. Heavy lanes are saturated for most of a
`check`, so cutting heavy work saves about a third of it in wall time.

**Evidence.** G17c timings from `g17-final-check01` and `g17-final-check02`:
145 heavy top-level tests, 2,259 s on average. Three tests take 28%:
`TestNetworkFlowIncidentTransferThroughPublicOperations_Integration` 247 s,
`TestCurrentImportWorkflows_Integration` 215 s and
`TestATTACKProductionPackRestoresPinnedHistory_Integration` 166 s. Because
code-reading estimates failed in W2-2, each was profiled before any change.
Temporary phase marks plus a forced failure in cleanup kept the Go JSON
stream, then both were removed (`g27-prof-cw01`, `g27-prof-nf01`,
`g27-prof-attack01`; isolated runs, so absolute times are lower than under
`check`). The harness keeps only the last 1 MiB of a failing unit's output, so
the workflow profile covers 12 of 22 subtests.

| Test | Isolated | Largest measured phases |
| --- | ---: | --- |
| Current import workflows | 191 s | Waiting for the recovered job after restart, 6.0 s per subtest (about 130 s in all); commit-fault recovery 5.5 s per fault case; server starts 0.45–0.65 s each |
| Network Flow incident transfer | 173 s | Investigation, indicator, report release and edits 44 s; operator backup and restore 37 s; transfer import 27 s; core corpus import 14 s; two re-exports 5–6 s each; two paged table comparisons 6–8 s each |
| ATT&CK production restore | 109 s | Three fault probes at 17–18 s each, each a full restore of the captured backup up to its reference-pack fault; final restore about 17 s; pack import 12 s; backup capture 7 s |

**Cause in the workflow test.** A restarted server activates its job runner
during startup publication, before admission opens. The activation scan skips
every candidate (`candidateReady` requires open admission), so a recovered job
waits for the next scan at the production 5 s cadence. That is product ordering
under Core 01 and is not changed here.

**Change (committed `7a62a435a`).** Core 01 makes the production Jobs policy
immutable but lets "harness-owned composition" inject shorter values.
`server.Options.JobPolicy` (nil selects `jobs.ProductionRuntimePolicy()`,
through `jobRuntimePolicy`, with `TestJobRuntimePolicySelection_Unit`) is that
seam; deployment configuration has no path to it. The current-workflow tests
inject a 100 ms recovery scan and keep production retry delays and leases. The
commit-fault scenarios rely on those, stopping after one failure before the
server closes. In isolation `current_workflows` went from 169–208 s to 71 s
and `current_cancellation` from 14–17 s to 4.6 s (`g27-slice-imports01`).
Targeted checks: `g27-generate01`, `g27-lintgo02`, `g27-srcgen01`,
`g27-slice-server01`, `g27-slice-imports01`; all pass. Confirming `check`
`g27-check01` on `7a62a435a`: **pass 365/365**. In it the workflow test took
116 s, against 208–221 s in the final G17 pair (−99 s of heavy work). Graph
wall was 945 s and heavy work 2,671 s, because nearly every other heavy test
ran slower on host disk state: mean `io_full` 11.5% against 7.3–8.7%, and up
to +45 s per test, as in G25. One run cannot show the wall gain under that
noise; the per-test saving is direct.

**Owner-approved options (committed `9f01fdc27`, 2026-11-23).** The owner
approved every remaining option. Isolated row times are from the
`g27b-slice-*` runs:

1. *ATT&CK restore probes run concurrently.* `RestoreServer` prepares every
   probe target on the test goroutine, then runs each probe on its own
   goroutine beside the final restore; each already used its own fresh
   target. `probeTB` turns `Fatal`, `FailNow` and `Skip` into goroutine-safe
   errors that end only the probe, and the test fails once all have finished.
   `attack_production_recovery`: 109 s → 70.6 s.
2. *The Network Flow incident transfer verifies one destination.* The
   operator backup/restore leg (a third server and a second full
   verification) is removed. Restored Network Flow claims and Graph readiness
   stay qualified by `TestRestoredNetworkFlowClaimBoundary_Process`. The row no
   longer needs the operator binary, and the unused
   `BackupRestoreServerWithOperator` and `pollImportJSON` are deleted.
   `network_flow_portability`: 173 s → 119.9 s.
3. *The report composition preview imports a 1 MB Entra pack* instead of the
   95 MB ATT&CK corpus; it only checks that the current pack set binds into
   the snapshot. The row drops the ATT&CK fixture root and moves from
   `postgres_heavy` to `standard`, like the Entra binding row, because its work
   is no longer dominated by PostgreSQL bulk I/O. 91 s → 22.0 s.
4. *`appsupport.ShortJobRecoveryScan`*, a `ConfigureRuntime` hook shortening
   only the recovery scan, is used by the current-workflow tests, the import
   crash-recovery restart and the incident-bundle queued-export restart.
   `unit_commit_crash_recovery`: 26 s → 14.1 s; export job row: 9–10 s →
   2.4 s.

Estimates for the seven changed rows were scaled to the new durations. Checks:
`g27b-lintgo03` (after `make format`), `g27b-srccat02`, `g27b-srcgen01`,
`g27b-generate02`, and `g27b-slice-rec01`, `-ib01`, `-rc01`, `-imp01` (all
seven rows pass).

**Final validation (paired diagnostic `check` on `9f01fdc27`).**

| Run | Result | Graph | Outer | Heavy unit work | Changed tests (heavy) | Other heavy tests | Mean `io_full` |
| --- | --- | ---: | ---: | ---: | ---: | ---: | ---: |
| `g17-final-check01` (before G27) | Pass | 857 s | 870 s | 2,383 s | 711 s | 1,496 s | 7.3% |
| `g17-final-check02` (before G27) | Pass | 882 s | 893 s | 2,496 s | 747 s | 1,564 s | 8.7% |
| `g27-final-check01` | Pass | 800 s | 811 s | 2,243 s | 378 s | 1,714 s | 9.5% |
| `g27-final-check02` | Pass | 840 s | 853 s | 2,355 s | 376 s | 1,772 s | 11.2% |

Rows under `check` load (before pair → after pair): current workflows
208/221 → 80/81 s, current cancellation 16/15 → 6/6 s, crash recovery 26/27 →
16/15 s, Network Flow transfer 241/254 → 188/179 s, export job 10/9 → 5/2 s,
ATT&CK restore 159/174 → 106/114 s, composition preview 93/90 → 37/65 s (now
off the heavy lanes). All 1,890 rows still run; the preview row now packs into
a standard cohort, so units are 364 rather than 365.

The total change is a graph wall 50 s lower on average (857/882 → 800/840 s,
the best recorded) and 140 s less heavy unit work. The changed tests saved
352 s (−48%), but every other heavy test ran 14% slower in both runs (+213 s),
and mean `io_full` rose from 7–9% to 9–11%. Container writes did not change
(46–48 GB). The same disk work in a shorter run contends harder, which is the
G28 flush-bound limit showing up: further heavy-row cuts will keep losing part
of their saving until disk stall falls.

**Remaining.** G27's identified options are done. The next wall-clock lever is
G28 (disk flushes), not more heavy-row work.

### G28 — Synchronous flushes on the heavy-lane path

Opened 2026-11-23 as a G17 follow-up, measurement first. The premise was that
disk stall follows flush count, so cutting flushes would cut stall for every
test. The measurement does not support that premise.

**Method.** Three scratch instruments, not committed. A sampler read
per-second flush and write counters for the two virtual disks: `sdd`, the Ubuntu
root, holds the harness, Go test temp directories and caches, and `sde`, Docker
Desktop's data disk, holds PostgreSQL and SeaweedFS. Every 5 s it also read
`pg_stat_io`, `pg_stat_wal` and `pg_stat_database` from each test cluster, less
the counters a seeded cluster restores from the seed build. A tracer counted
`fsync`-family syscalls of the whole `make` tree with seccomp user notification,
recording caller, unit and file. Runs: `g28-measure-check01` (sampler; pass,
graph 742 s), `g28-measure-check02` (sampler and tracer; graph 805 s; the two
report-renderer sandbox rows failed because a process tree can hold only one
seccomp listener, an instrument artifact; every other row passed), and
`g28-prof-ib01` (the eight heaviest incident-bundle rows, per-database
counters; pass).

| Run | `sdd` flushes | `sde` flushes | `sdd` written | `sde` written | Mean `io_full` |
| --- | ---: | ---: | ---: | ---: | ---: |
| `g28-measure-check01` | 160,517 | 118,625 | 23.6 GB | 70.6 GB | 8.0% |
| `g28-measure-check02` | 153,884 | 118,920 | 23.7 GB | 70.8 GB | 9.3% |

**Findings.**

1. *PostgreSQL flushes are commits.* Clusters issued 81,445 WAL fsyncs, 74,461
   of them by client backends at commit, and the checkpointer only 337 (one
   seal checkpoint per generation). PostgreSQL wrote 40.2 GB: clone copies
   12.8 GB, background writer 9.4 GB, WAL 8.9 GB, and 7.0 GB zero-filling 417
   new 16 MB WAL segments, since short-lived clusters never recycle WAL.
2. *Host flushes are mostly product storage in tests.* Of 99.6k fsyncs to
   disk-backed paths, 61.8k came from product storage under the Go test temp
   directories (reference-pack storage, backup sets, and transfer staging at
   423 fsyncs per stage) and about 36k from harness and test-service state,
   10.4k of which are execution observations written only under diagnostics.
   The harness's 175.6k admission-state fsyncs go to `/tmp`, which is tmpfs on
   this host, so they reach no disk.
3. *Stall follows flush latency, not flush or byte rates.* Over 156 ten-second
   windows, flush and write rates on both disks explain little of `io_full`
   (joint regression R² 0.15). Stall tracks mean flush latency (r 0.64 and
   0.88). Latency rises from about 2 ms at idle to 3–6 ms under any load and
   does not scale with guest writes (r ≤ 0.32), so the host sets it. This
   corrects the G27 reading: run-to-run `io_full` differences are host
   latency, not contention from compressing the same work.
4. *Each test pays for its own flushes.* Heavy units issued 48.6k WAL and
   43.8k host fsyncs. At the run's mean latencies that is about 330 s of their
   2,245 s (15%) spent waiting on their own flushes. The largest: two
   incident-bundle round-trip units (11.5k and 10.6k WAL fsyncs), the
   reference-data fresh-runtime unit (6.1k WAL, 3.6k host), and two recovery
   units (11.0k and 9.8k host fsyncs from backup storage).
5. *Server settings cannot remove commit flushes.* Isolated `pgbench`
   micro-benchmarks on `sde`: `commit_delay` of 1 ms halves flushes per commit
   at four clients but cuts throughput 36% (23% at two clients), so it is
   rejected. `wal_init_zero=off` keeps throughput and costs 1.05 instead of
   1.00 flushes per commit, removing only the zero-fill. A larger
   `shared_buffers` would cut background-writer bytes, which do not set
   latency. Synchronous commit, `fsync` and checkpoint behavior are fixed by
   the NLSpec.
6. *Commit sources in the incident-bundle rows.* `g28-prof-ib01` saw 62k
   commits. The ATT&CK import commits about 20 rows per transaction (60k rows
   in 2.7–3.5k commits). Several databases commit 2–7k transactions with few
   inserts, mostly updates. These are not session slides, which Core 04 lets
   routes throttle to one per minute and the product does, and not the
   import. Their source (job leases and progress, or 25 ms test polling) is
   not yet attributed.

**Options (owner decisions).**

- *A. Cut per-request and job commits in the heaviest rows.* Attribute them
  with per-table counters, then change tests or product. Halving the top
  units' commits would save roughly 50–80 s of heavy work under `check`.
- *B. Batch fsyncs in product backup and transfer staging.* A product
  durability design change (recovery owner).
- *C. Put Go test temp directories on tmpfs when capacity allows.* This
  removes about 62k disk flushes, but conflicts with TH-HARNESS-AC-092 (cache
  roots resolve outside `/tmp`) and moves test data into memory.
- *D. `wal_init_zero=off`.* Needs a spec sentence like A18; small and
  uncertain gain.

**Owner decision (2026-11-23): A and C.** B and D are not pursued.

**A: profile and change.** A temporary `pg_stat_statements` preload (removed
after profiling) ranked the statements that write WAL in the heaviest
incident-bundle and reference-data rows (`g28-pgss-ib01`, `g28-pgss-rd01`).
The import itself commits in batches. The avoidable commits were session
slides: 3,457 `UPDATE user_sessions` in the incident-bundle rows and 1,634 in
the reference-data rows, about one per job poll. Core 04 REQ-04-011 lets a
route skip persisting a slide while the stored activity is under a minute
old. Only the workbook routes did; 17 other routes slid on every request (the
2026-11-19 cadence review recorded the difference as conformant). Now
`httpauth.SlideSessionIfNeeded` persists at most once per
`SessionSlideWriteInterval` on every route, and the separate workbook-only
helper is gone. Four tests that expected a write right after login now
start from activity one interval old: the httpauth cadence test, extension
discovery's service-backed slide test, and the auth credential-state and
Network Flow session-maintenance unit tests. Staged-object state transitions
(about 12k single-row writes in the incident-bundle rows) are a durable
product state machine and are unchanged. Committed `d8654d75a`, `42849a1e7`.

**C: Go test temp work in RAM (amendment A20).** A graph invocation creates
its private Go temporary-work directory beneath
`/dev/shm/cartulary-go-tmp-<uid>` when `/dev/shm` is tmpfs with at least
8 GiB available and the root is a real directory owned by the user with mode
`0700`; otherwise it uses `GO_TMP_DIR` as before. Test `TempDir` trees and
build work then live in memory, and product `fsync` calls in tests wait for
no disk flush. `GO_TMP_DIR` resolution, `doctor` and the machine-cache
defaults are unchanged. The NLSpec's invocation-scoped paragraph and
TH-HARNESS-AC-092 record the rule; `TestRuntimeGoTemporaryWork` covers
eligible, disk-backed, under-capacity, unavailable, permissive,
symbolic-link, non-directory and foreign-owned roots. Committed `d8654d75a`.

**Checks.** `g28a-format01`, `g28a-lintgo01`, `g28a-slice-cs01`
(`harness.command_surface.unit.native_runtime`), `g28a-slice-http01`,
`g28a-slice-srv01`, `g28a-slice-auth01`, `g28a-mdlint01`, `g28a-srcgen01`:
all pass. The first confirming `check`, `g28a-check01`, failed three rows: the
two unit tests above (fixed, `g28a-slice-auth02` and `g28a-slice-nf01` pass)
and `platform.jobs.integration.supervised_runner`, whose cleanup closes the
runner within a fixed 1 s; it passed on rerun (`g28a-slice-jobs01`) and
touches neither sessions nor temp directories.

**Final validation (paired diagnostic `check` on `42849a1e7`, flush
sampler attached).**

| Run | Rows | Graph | Heavy unit work | Host-disk flushes | Host-disk writes | Docker-disk flushes | WAL fsyncs | Mean `io_full` | `/dev/shm` peak |
| --- | --- | ---: | ---: | ---: | ---: | ---: | ---: | ---: | ---: |
| `g27-final-check01`, `-02` (before G28) | 1,890, 1,890 | 800 s, 840 s | 2,243 s, 2,355 s | — | — | — | — | 9.5%, 11.2% | — |
| `g28-measure-check01` (before) | 1,890 | 742 s | 2,064 s | 160,517 | 23.6 GB | 118,625 | 81,445 (`-02`) | 8.0% | — |
| `g28a-final-check01` | 1,890 | 710 s | 1,768 s | 69,432 | 5.3 GB | 96,617 | 59,465 | 5.0% | 2.2 GB |
| `g28a-final-check02` | 1,889 | 702 s | 1,725 s | 70,091 | 5.5 GB | 96,520 | 58,837 | 5.3% | 2.2 GB |

Graph wall 702–710 s is the best recorded (800/840 s before G27's pair,
742 s for the unchanged measurement run). Heavy unit work fell 14–27%, host
flushes 56%, host writes 77% and WAL fsyncs 28%; `io_full` dropped to 5%.
The largest per-row cuts were file-heavy recovery and reference-data rows:
capture-target admission 240 s → 110 s, absent optional packs 143 s → 97 s,
canonical operator process 94 s → 55 s (`g28a-check01` against
`g28-measure-check01`). Memory stayed ample: `/dev/shm` peaked at 2.2 GB and
available memory never fell below 12.1 GB (9.4 GB in `g28a-check01`).

Both runs exit non-zero, neither from this change:

- *`harness.go_vulncheck` (both runs, and `g28a-check01`).* The Go
  vulnerability database added GO-2026-6974
  (`go.opentelemetry.io/otel` AttributeValueLengthLimit bypass, fixed in
  v1.47.0) at 2026-11-23 20:05 UTC; the symbol is reachable, so the scan
  blocks every `check` until the dependency is upgraded. Tracked as a
  separate task.
- *`module.imports.integration.network_flow_public_default_limits_commit_the_ac_fc9396304e`
  (`-02` only).* The known row-limit test (G17): two source passes share the
  30 s participant budget the test asserts. The second pass took 22.0 s
  against 6.2 s for the first while Docker-disk flush latency rose from 2 ms
  to 6–9 ms; it passed in the other two runs.

**What bounds the wall now.** Heavy lanes finish at 637–646 s. The run ends
when the 377-row Vitest cohort `vitest_cohort:16a12aa1…` does; it is eligible
at 1 s but waits for two CPU tokens until 372–442 s (617 waits in
`g28a-check01`) while one-token units keep taking them, then runs 300–330 s.
Starting it early would put the wall near 650 s. That is G29.

### G29 — Long Vitest cohort starts late

Opened 2026-11-23 from the G28 validation. The 377-row frontend Vitest cohort
`vitest_cohort:16a12aa1…` (claims 2 CPU, 4 process slots) takes 300–450 s.
Across runs it started at 6, 161, 213, 372, 380 and 442 s although it is
eligible at 1 s; its rows carry no duration estimates, and its wait reason is
`cpu` (two-token deficit) behind one-token units. Since G28 it ends every run.
Candidates: estimates for its rows so ranking places it early, or splitting
the cohort.

**Cause.** Estimates are not the problem: at 378 s the cohort is already the
highest-ranked unit in the graph. TH-HARNESS-REQ-802 admits the highest-ranked
fitting unit and backfills with any lower-ranked fitting unit, without
reservation. A two-token unit is skipped whenever one token is free, and in
`g28a-final-check02` 268 lower-ranked one-token units each took a token at
exactly that moment. Aging raises rank but cannot admit a unit that never
fits, so REQ-802's "backfill cannot starve work" does not hold for multi-token
claims. In runs where it started at 6 s, only 8 such backfills occurred.

**Attempt (reverted).** The logical scheduler adopted REQ-803's
deficit-disjoint backfill: lower-ranked fitting work may not draw down what the
highest-ranked capacity-lacking unit lacks (`70565c792`), then a narrower form
that protects only resources it currently lacks (`6a006b67a`). Scheduler tests
passed, and the cohorts started at 2–4 s. Both validation runs were about
200 s slower:

| Run | Rule | Graph | Heavy-lane idle | Go `host_admission` | Rows |
| --- | --- | ---: | ---: | ---: | --- |
| `g28a-final-check02` | First-fit (before) | 702 s | 186 lane-s | 4,186 unit-s | 1,889 |
| `g29-check01` | Deficit-disjoint | 899 s | 1,113 lane-s | — | 1,889 |
| `g29-check02` | Current deficits only | 903 s | 999 lane-s | 9,298 unit-s | 1,889 |

Held-back work (`rank`) accounts for almost none of the idle heavy-lane time.
Heavy units instead waited on `postgres` and `object_store` lanes held by
ordinary units, and Go units spent twice as long in physical host admission
while holding their logical tokens and lanes. Changing the logical order shifts
which units queue at host admission, and the head-of-line coupling between the
logical and physical schedulers (G4b) dominates. Reverted in `b5d0935a8`; the
spec and engine are back to `578259802`. G29 stays open: a fix must address
the G4b coupling first, or start the cohort by about 300 s without
reordering the rest. The two failing rows were unrelated:
`module.networkflow.integration.saved_graph_lifecycle_v2` (`g29-check01`) is a
live-runner race in the test, fixed in `408e11948`, and
`module.extensions.integration.managed_service_assertions_for_state_admission_m_55b90ea265`
(`g29-check02`) is not yet investigated.

**Saved-graph test race (fixed `408e11948`).**
`TestNetworkFlowSavedGraphLifecycleRoutes_Integration` restores against a live
server whose Jobs runner keeps its 5 s recovery scan. Restore reconciliation
leaves the Network Flow job `running` with no attempt, a recovery-scan
candidate, so a scan landing between the restore commit and the test's read
re-claimed it under a fresh attempt (`8b2a7936…`, not the seeded `…9105`); one
failure in 33 retained runs. The test now asserts that the restored attempt was
released, and seeds the job in one transaction through the new
`JobsCapability.CreateTx`, so the runner never sees it queued. Checks:
`race-lintgo01`, `race-slice-nf01`, `race-slice-cs01`; all pass.

### G18 — ATT&CK release fixture expiry

- **Evidence.** `container.pack` under `fixtures/reference-packs/dataset-v1/attack/release/envelopes/83ec1d97…/` carries `metadata/snapshot.json`, `targets.json` and `timestamp.json` with `"expires":"2026-12-08T20:40:00Z"`. Envelope validation requires `verified_at` before `trust_valid_until` ([envelope.go:52](../../internal/modules/reference_data/internal/packformat/envelope.go)), and the recovery test imports with `CLOCK_TRUSTED=true` against the real clock. The failure after that date is inferred, not yet reproduced.
- **Remediation.** Tracked as a separate task: confirm with a pinned clock, then refresh the fixture through the reference-pack Make targets or pin the tests' verification clock, preferring the fix that does not recur.
- **Risk if unresolved.** `module.recovery` and `module.incidentbundles` ATT&CK rows fail from 2026-12-08.

### G19 — Drop checkpoints exceed the cleanup budget under load

- **Evidence.** `g3-check01` failed `module.incidentbundles.integration.incident_bundle_export_and_import_…`: a `forced_drop` in `TestIncidentReferenceCatalogSurvivesUnavailablePackRoundTrip_Integration` hit its 35 s operation budget while PostgreSQL waited on `CheckpointDone`, with the checkpointer in `DataFileSync` (`sync_ms` 70,465 for 19,425 buffers). The cleanup failure quarantined the unit's generation, so the remaining subtests failed setup with `fixture_error`. The same failure appeared on 2026-11-20 in `tcr-s1130-check02` (`attack_production_recovery`) and `tcr-s1130-check03` (`reset_preserves_crypto_format_identity`), before any change in this programme, so it is pre-existing. G5 roughly doubled concurrent PostgreSQL-backed work, which plausibly raises its frequency; one run cannot establish a rate. Drop latency in `g5-check01` already reached 24.3 s.
- **Reproduction (2026-11-22).** After the G3 fixes the failure reproduced in 2 of 2 diagnostic `check` runs (`g3-check01`, `g3-check02`), each time in `TestIncidentReferenceCatalogSurvivesUnavailablePackRoundTrip_Integration` (`sync_ms` 70,465 and 52,294). Fix 1's estimate change (workspace row 64 s → 17 s) re-packed the reference-data heavy cohorts, so the incident-bundles unit now overlaps the Network Flow heavy cohort for 260–290 s instead of 60 s (`g5-check01`, which passed). Restoring the old estimate would only move the collision; the work should not be committed until G19 has a structural fix.
- **Remediation options.** (a) Retire dedicated databases inside a single-unit exclusive generation with the generation instead of eagerly (spec change to REQ-357's eager retirement), which removes the forced checkpoints entirely; (b) bound concurrent PostgreSQL I/O explicitly, for example a lower `postgres_lanes` default or a dedicated cluster capacity, restoring the headroom the old process-slot arithmetic provided by accident. The NLSpec forbids longer cleanup budgets and weaker durability, so neither of those is an option.
- **Area.** Specification, harness capacity policy.
- **Implemented (option a, committed `500e3bdda`).** REQ-357 now retires dedicated and migration databases with a single-unit exclusive generation (allocation `postgres:unit:<unit>`) instead of eagerly; REQ-804's matching sentence is updated. Shared, browser-lane, measurement, owned and persistent clusters keep eager drops, and explicit drops remain available. Code: `retiresWithGeneration` guards `registerDatabaseCleanupT` in [pgtest.go](../../internal/testutil/pgtest/pgtest.go), keyed on the harness's admitted binding; `RetireClonedDatabaseT` applies the same rule to databases a test clones itself (used by `TestTimelineTagLabelRepair_Integration`). `TestDatabaseFixtureCleanup` gains `unit_generation` (no drop) and `lane_generation` (eager drop) modes; disabling the rule fails exactly the three `unit_generation` cases. A real attachment run (`g19-platform01`) created two databases, issued no drop attempts and terminated the cluster once.
- **Effect.** `g19-check01` issued 2 drops instead of about 1,325. Its one failure was the timeline-repair test's own backup cleanup drop (1,693 buffers, still stalled in `DataFileSync`), which is now routed through `RetireClonedDatabaseT`. Drop latency shows why G5 mattered: median 0.11 s and p99 about 4 s before G5, median 0.25 s and p99 6–8 s after, with drops over 10 s rising from 1–5 to 10–12 per run.
- **Disk saturation is the underlying limit.** `g19-check02` failed differently: an ATT&CK bundle job in `TestATTACKSnapshotReferencesSurviveBundleRoundTrip_Integration` was still running after the test's 30 s wait. PostgreSQL checkpoint diagnostics show total checkpoint sync time per `check` of 611–720 s before G5 and 1,270–1,480 s after. Generation retirement cut checkpoints from 1,464 to 92 but not the total sync (1,212–1,450 s), because the data still reaches the disk. G5 doubled concurrent PostgreSQL work without shortening the wall (heavy lanes bound it), so the extra concurrency only saturated the disk. Option (b) is therefore needed as well: an explicit bound on concurrent PostgreSQL work, replacing the accidental process-slot cap, while CPU-only units keep the G4a/G5 gains. Experiment: `postgres_lanes` 8 through the override file (`g19-pg8-check01`).
- **Postgres cap experiment (`g19-pg8-check01`, `postgres_lanes` 8 by override).** Total checkpoint sync fell to 569 s (below the pre-G5 611–720 s; max single checkpoint 18.6 s) and the graph wall was 942 s, the best so far; CPU-only units still ran 15–18 wide early. Two units still failed: (1) the deliberate source drop in `TestCanonicalOperatorRestoreBundle_Process` waited past 35 s on a checkpoint already in progress (`requested=2 done=1`); (2) `TestHostRegistryProfileConsumer_Integration` exceeded a short job wait. Finding (1) is a side effect of generation retirement: without frequent drop checkpoints, each remaining checkpoint carries a larger backlog (median 4.6 s capped, 12–17 s uncapped, against well under 0.1 s before), so the few remaining deliberate drops are more exposed than before.
- **Hardening (committed `500e3bdda`).** Scenario removals now rename instead of drop inside a single-unit generation: `pgtest.Harness.RemoveDatabase` ends the database's sessions and renames it to a fixed-length `rm_<uuid>` name, forcing no checkpoint, and drops elsewhere; REQ-357 documents this. `TestCanonicalOperatorRestoreBundle_Process` uses it for its source-loss step (`g19b-restore01`: 5 creates, 0 drop attempts). The reference-data `requireJob` bound rises from 5 s to 1 minute, like the imports waits. G5b is reverted (see G5).
- **Remaining exposure.** Deliberate drops that are part of a scenario or of drop diagnostics stay eager: the recovery operator's portable-restore source drop, the drop-diagnostic tests, the explicit-only reset characterization, and browser-lane and measurement fixtures. If they surface, option (b) caps concurrent PostgreSQL I/O.
- **Risk if unresolved.** Intermittent `check` failures under load, with no product defect behind them.
- **Validation.** Several consecutive diagnostic `check` runs without a cleanup `deadline_exceeded`, and drop latency p99 well under the budget.

### G20 — Static checks scan nested worktrees

- **Evidence.** In `g19b-check02`, `lint_biome` (nested root `biome.json`), `lint_shell` and `json_shape_check` (`executable input path is not normalized`) and `otel_conformance` (telemetry import boundary in the nested copy) all failed on files under `.claude/worktrees/zealous-vaughan-849873/`, a git worktree another session created inside the checkout at 17:50:40, seven minutes into the run. Every service-backed unit passed. While that worktree exists, `make lint-markdown` fails the same way (nested root `biome.json`), and the planning source snapshot fails too, so every graph target would fail before starting.
- **Cause.** `lint_shell`, `json_shape_check` and the source snapshot already enumerate inputs through Git (tracked plus non-ignored untracked files, as REQ-153 requires). Git lists an untracked nested repository as one `dir/` entry, which path admission rejected with an unhelpful message. `otel_conformance` walked the filesystem itself, and Biome discovers configuration files itself.
- **Remediation (done, committed `500e3bdda`).** REQ-153 now states that enumeration fails naming a non-ignored nested repository, that whole-checkout scans use this enumeration, and that third-party tools honour Git ignore rules (A10). One Git enumeration in `restricted-input-boundary.mjs` serves the source snapshot, the executable-input policy and the static-analysis file lists. `check-otel-conformance.mjs` takes its repository index from it, keeping its build-output walk. `.gitignore` ignores `/.claude/worktrees/`. Restricting checks to tracked files was rejected: it contradicts REQ-153 and would leave new files unlinted and outside cache keys.
- **Area.** Specification (REQ-153); implementation (source enumeration, OTel conformance); repository ignore rules.
- **Risk if unresolved.** Any agent worktree created under the checkout turns `make check` red without a defect.
- **Validation.** With the worktree still present: `make lint-markdown`, `make lint CHECK=shell`, `make lint CHECK=frontend`, `make source-check CHECK=schema` and `make otel-conformance` pass. The source-snapshot contract test covers the named failure and the ignored case. The Git index matches the old walk's 3,862 Go files exactly, without the nested copy.

### G21 — Cleanup layout misses declared outputs

- **Evidence.** Audit on 2026-11-22. The task surface declares root `dist` (from `build`, `package-release`, `package-inspect` and `credential-capacity-assessment`) and `.cartulary/reference-packs/builders` and `modules` (from the reference-pack producer and module-check commands) as build outputs. None is registered in `tools/workspace_layout.json`, so both cleanup commands preserved them; builders alone held 1.4 GB. `apps/web/.cartulary` holds Vitest group scratch from `test-vitest-diagnostics.mjs`, but only its legacy `test-results` child was registered. A stale Vite cache from an older fixture root sat in `apps/web/src/testing/fixtures/node_modules`. The `.cache/cartulary` children `graph-v2` (native graph cache, 1 GB) and `static-analysis` were covered by their parent but unregistered.
- **Remediation (done, uncommitted).** Registered `dist`, `.cartulary/reference-packs/builders` and `apps/web/.cartulary` (with the legacy results nested beneath it) at the `clean` tier; `.cartulary/reference-packs/modules` at `distclean` with the other dependency installs; the fixture Vite cache as legacy `clean`; and both cache children under `cache`. The REQ-505 disposition table records the new classes, and the cleanup contract test covers each path plus a preserved sibling (`.cartulary/reference-packs/isolation`, which holds qualification evidence).
- **Left preserved by design.** External caches (`~/.cache/cartulary`: Go build, module and temporary work, harness scratch), `temp`, `.cartulary/retained-work`, runtime roots, browser leases, and ad-hoc custom roots under `.cartulary` (about 4 GB of manual qualification and remediation output, including the other `.cartulary/reference-packs/*` folders).
- **Validation.** `make harness-contract SUITE=regression` (cleanup contract) and a `make distclean` preview list exactly the registered paths.

### G22 — Readiness stamps vouch for removed images

- **Evidence.** `harness-contract SUITE=regression` (`clean-regression01/02`) failed `native_graph_observations` and `native_fixture_lifecycle` at the renderer `image` stage: the pinned Playwright renderer image was no longer in the local Docker store (only the SeaweedFS and PostgreSQL images remained), while the `playwright-install` readiness stamp still recorded a successful install, so the pull never re-ran. A run with the G10 scoping disabled (`g10-ab-off01`) failed identically.
- **Remediation (done, uncommitted).** Same rule the spec already applied to test-service images, now stated for the browser installation: a hit must prove the pinned renderer image is present with its repository digest and platform (spec text beside the test-service image paragraph). `installed-readiness.mjs` gains `rendererImageReadiness`, built on the lease's own `verifyRendererImage`, used by the installed-only browser probe and a `renderer-image` CLI mode; it reports under the existing `chromium` subject with `playwright_install` recovery, so the closed failure vocabulary is unchanged. `playwright-install.sh --invalidate-stale-stamp`, run by the stamp recipe before the readiness cache, drops the stamp when that proof fails.
- **Validation.** New tests cover present, missing and replaced images for both the probe and the stamp invalidation (`ui_review_contract`, `ui_review_lifecycle` rows pass). End to end: with the image removed and the stamp still on disk, `make bootstrap PART=browser` reported the missing image, reinstalled and restored it; `native_graph_observations` and `native_fixture_lifecycle` then passed (`g22-native01`).

### G23 — Pinned security package removed upstream

- **Evidence.** After `make distclean`, `make bootstrap` failed at `playwright-install`: `libnss3-tools_3.98-1ubuntu0.2_amd64.deb` returns 404 from `security.ubuntu.com`, which drops superseded security builds. The cached copy under `.cache/cartulary/playwright/trust-tools` had hidden this. `post-distclean-check01` then failed `playwright_install` and skipped 10 dependent units.
- **Fix (uncommitted).** `browser_trust_tool` in `tools/toolchain_pins.json` moves to `2:3.98-1ubuntu0.3` (615,126 bytes, SHA-256 `0bb79191…88c0`). Provenance: the `noble-security` `InRelease` file verifies with the Ubuntu archive key, lists the `main/binary-amd64/Packages.gz` digest, and that index lists this package's size and digest; the download matches.
- **Remaining risk.** The next security update will break the pin again. A durable fix would pin to an archive that keeps superseded builds, or retain the verified package in a release-evidence cache that cleanup preserves.

### G24 — Heavy lanes idle while waiting for PostgreSQL capacity

- **Evidence (`pack-base-check01`, complete admission log).** Heavy units spent 443 s in host admission while holding a heavy lane, plus 262 s acquiring fixtures. Of the admission wait, 432 s was a `postgres` deficit: ordinary PostgreSQL Go units (each one active and one resident lane) held all 16 lanes. Six heavy units waited 40–132 s each, mostly in the first 700 s; one sat seventh in the queue. About 410 s of heavy-lane time, roughly 135 s of wall at three lanes, went unused. The graph grants the logical heavy lane first, and the heavy unit then joins the cross-process queue behind ordinary PostgreSQL waiters that arrived earlier (oldest-waiter order, REQ-803).
- **Options.** (a) Reserve PostgreSQL capacity for the heavy lanes: ordinary PostgreSQL work may use at most `postgres_lanes − 2 × postgres_heavy_lanes` lanes, so a heavy unit always finds its active and resident lanes. (b) Order host admission by graph rank, so critical-path requests precede ordinary ones. (a) is a capacity statement in the spirit of G5; (b) changes REQ-803's ordering. The `postgres_lanes` 8 experiment (`g19-pg8-check01`, best graph wall 942 s) suggests ordinary PostgreSQL work tolerates fewer lanes.
- **Validation.** Heavy-unit host-admission wait near zero; heavy-lane idle time before the tail near zero; ordinary PostgreSQL units still finish before the heavy tail.
- **Implemented (option b, uncommitted).** REQ-803 amended: waiter priority stays arrival order, except that between shared requests one that claims a `postgres_heavy` lane with no deficit on that lane precedes requests claiming no heavy lane. The existing deficit-non-increase rule then keeps ordinary work from drawing down the PostgreSQL lanes the heavy request still lacks, which reserves capacity only while a heavy unit needs it; this avoids option (a)'s static reservation, which would starve `ci` browser lanes. A heavy request still waiting for its lane gains no precedence, and exclusive, drain and observation requests keep arrival order, so the exclusive barrier is unchanged. Code: `precedes`/`heavyReady` in `mutate` ([admission_linux.go](../../internal/testutil/harnessadmission/admission_linux.go)); subtests `available_heavy_lane_precedes_older_ordinary_postgres_waiters` and `heavy_request_without_its_lane_keeps_arrival_order`.
- **Result (`g24-check01`).** Pass 365/365, graph 1,022 s against 1,152 s and 1,171 s in the two preceding runs. Heavy-unit host admission 443–454 s → 35 s; heavy work 3,263–3,375 s → 2,921 s; lanes all busy 946 s, makespan 42 s above a perfect split. Ordinary PostgreSQL units: admission wait unchanged (6,184–6,837 → 6,761 unit-seconds) and their last unit still finishes before the heavy tail (960 s against 1,015 s). CPU-only admission wait stays about 1 s. Checkpoint sync 871 s (was 1,000–1,066 s).

## 6. Rejected Alternatives

| Alternative | Reason rejected |
| --- | --- |
| Turn off `fsync`, full-page writes or synchronous commit, or put PGDATA on tmpfs | Forbidden by TH-HARNESS-REQ-804, and recovery and restore tests would stop exercising real durability. |
| Four or more heavy lanes now | Three lanes already slowed heavy units 21–27% and restore rows up to 3×. Revisit only after G3. |
| Release logical CPU tokens while a unit waits in host admission | Causes thrash, starves large units and breaks oldest-waiter priority (REQ-803). G4 removes the cause instead. |
| Raise `process_slots` through the override file | Bounded at 4 × CPU by policy, treats a symptom and keeps the hidden cluster cap. |
| Skip the secret scan for large or binary files | A security regression under REQ-600. |
| Prune old results automatically inside every run | A surprising destructive side effect, contrary to Section 13's no-implicit-deletion stance. |

## 7. Workstreams, Sequencing and Exit Criteria

Phase-1 workstreams. For remaining `check` wall-clock work, [Section 12](#12-phase-2-plan--check-wall-clock) supersedes WS2, WS3, WS4 and WS7.

```text
WS0 ──┬─> WS1 ──┬─> WS2 ──┐
      │         ├─> WS3 ──┼─> WS7
      │         └─> WS6 ──┤
      ├─> WS4 ─────────────┤
      └─> WS5 ─────────────┘
```

WS2 and WS3 can run in parallel but are measured together, because both move the heavy tail. WS4 and WS5 need only WS0. WS4's G9 change should land before WS2's admission-record changes so the schema bumps happen once.

### WS0 — Baseline hygiene

- **Scope.** G1; confirm G2 in a passing run.
- **Dependencies.** None.
- **Steps.** `make format`; commit; one `make check HARNESS_DIAGNOSTICS=basic CARTULARY_HARNESS_CACHE_MODE=off` as the new reference.
- **Risks.** None material.
- **Exit criteria.** `make check` passes at HEAD; the reference run ID is recorded in this tracker.
- **Status.** Complete on 2026-11-22. `3bd5875af` fixed the format drift; `ws0-baseline-check01` passed all 364 units on commit `1cd7d19e7` and is the reference run for later workstreams.

### WS1 — Measurement and decision inputs

- **Scope.** G13 measurement, G14 audit, G3 and G6 profiling.
- **Dependencies.** WS0.
- **Steps.** One `ci` and one `release-check` with diagnostics on an idle host (schedule overnight). Profile the seven heavy rows. Add temporary local instrumentation for generation startup phases, or wait for WS4's G9 to lift truncation. Run the estimate audit.
- **Risks.** `release-check` may run for many hours. Bound it by measuring its measurement projection separately if the owner prefers.
- **Exit criteria.** Measured walls and critical paths for `ci` and `release-check`; per-row cost breakdowns for the seven heavy rows; generation startup breakdown; owner decisions D1–D5 recorded in [Section 10](#10-open-decisions-and-handoff).
- **Status.** In progress. `ci` measured on 2026-11-22 (`ws1-ci01`); see Section 2. Its admission log truncated at 669 s, so attributing the mid-run admission stall needs G9 (or a temporarily raised record cap) before WS2 design is final. Remaining: `release-check`, heavy-row profiles, generation startup breakdown, estimate audit.

### WS2 — Scheduler and admission model

- **Scope.** G4, G5, G6 residency.
- **Dependencies.** WS1 baseline; approved amendments A1–A3.
- **Steps.** Amend the NLSpec (Sections 2.1, 10.2), then registry, topology and schemas, then regenerate through `make generate`. Implement footprint-aware graph admission, then the explicit cluster capacity. Extend scheduler and engine self-tests before switching defaults.
- **Risks.** Admission deadlock or fairness regressions; capacity mis-tuning on smaller hosts. Mitigate with the existing fairness tests, new starvation tests and a two-host check if a second host is available.
- **Exit criteria.** No CPU-only unit waits more than 30 s while tokens are free; no resident double-charge deficits; scheduler, engine and admission self-test rows pass; `make source-check CHECK=generated` passes; `check` graph wall improves measurably at constant heavy work.

### WS3 — Test and fixture cost

- **Scope.** G3, G6 startup, deterministic fixtures for G8.
- **Dependencies.** WS1 profiles. G6 snapshot seeding needs amendment A3.
- **Steps.** Per row: remove repeated setup, introduce deterministic fixture construction, adopt snapshot clones where the test does not exercise seeding, split rows over the packing target with catalog migrations. Then implement snapshot-seeded generations if WS1 shows migration dominates startup.
- **Risks.** Weakening a test's behavioral coverage. Each change keeps its assertions and runs its owner's targeted rows plus a mutation check where practical.
- **Exit criteria.** Heavy-row time down at least 30%; median exclusive acquisition ≤ 3 s if seeding lands; affected owners' targeted rows pass.

### WS4 — Evidence pipeline efficiency

- **Scope.** G7, G8, G9, G14 diagnostics.
- **Dependencies.** WS0. G8 needs amendment A5; G9 needs A4.
- **Steps.** G7 first (implementation only). Then G9 schema cut-over with all readers. Then G8 retention changes in test support.
- **Risks.** Scan regressions are security regressions. Gate G7 on the redaction acceptance fixtures and new boundary cases. Reader cut-over can break `explain-run`; update readers in the same change.
- **Exit criteria.** Post-graph overhead ≤ 15 s; successful `check` root ≤ 150 MB; events ≤ 10 MB; zero omitted diagnostic records on `check`.

### WS5 — Host hygiene and retention

- **Scope.** G10, G11, G12.
- **Dependencies.** WS0. G10 and G11 need amendment A6.
- **Steps.** Fix the re-exec tests (no amendment needed) first. Then invocation-scoped scratch roots, then the retention command, then build-variant measurement and the cache budget. Finally, with owner approval, a one-time removal of existing leaks and old results through the new commands.
- **Risks.** Destructive commands. Use the dry-run contract, ownership proofs and pin protection; never delete without dry-run output reviewed.
- **Exit criteria.** Zero leaked temporary entries after clean and cancelled runs; retention dry-run and apply pass their tests; result and cache totals under the owner's budgets.

### WS6 — Aggregate composition

- **Scope.** G13 structural change.
- **Dependencies.** WS1 measurements; decision D3; amendment A7.
- **Steps.** Amend aggregate membership; move quiet measurement to its explicit qualification command; extend `release-evidence-verify` inputs to require measurement roots; recalibrate estimates.
- **Risks.** Release gating gaps if measurement evidence becomes optional by accident. Verification must fail closed without qualifying roots.
- **Exit criteria.** `ci` contains no quiet measurement groups; `release-check` correctness portion ≤ 1.5 × `check`; release verification fails closed without measurement roots.

### WS7 — Validation and handoff

- **Scope.** Whole programme.
- **Dependencies.** All other workstreams that were approved.
- **Steps.** Re-baseline `check`, `ci` and `release-check` with the Section 9 protocol; re-measure 3 against 4 heavy lanes (G2); update `.agents/skills/cartulary-test-ops` recipes if public commands changed; record final numbers here.
- **Risks.** Host noise masking small gains; use two repetitions per treatment.
- **Exit criteria.** Section 3 targets met or each miss explained with data; every amendment adopted with its projections regenerated; tracker updated with run IDs.

## 8. Specification Amendment Ledger

| ID | Section or requirement | Change | Gap | Schema impact |
| --- | --- | --- | --- | --- |
| A0 | §10.2 capacity table | Heavy lanes default 3 (adopted, `6712f0408`) | G2 | None |
| A1 | §10.2 `process_slots` row; REQ-803 lane accounting | Process slots from the OS process limit with margin; active and resident `postgres` claims stated as distinct (the single-charge change was reverted) (adopted, `500e3bdda`) | G5 | Registry v9 (v8 retired) |
| A2 | §2.1 REQ-803 | Deficit-non-increase backfill at host admission, with descendants of a backfilled branch bound by the bypassed waiter (adopted, `500e3bdda`). Graph-local footprint admission (G4b) deferred | G4 | None |
| A3 | REQ-804, REQ-811 | Rewritten in Section 12.6: harness-assigned generation identity and seed-image provisioning (previous text: snapshot-seeded provisioning identity; single-use generation claims released at terminal settlement) | G6 | Attachment identity |
| A4a | REQ-857 | Admission decisions coalesce on a defined decision identity; zero quantities omitted (adopted with G9 stage 1, `500e3bdda`) | G9 | None |
| A4b | REQ-371 | Withdrawn: replay shows segment churn comes from waiting-unit volume (G4), not holder changes | G9 | None |
| A9 | REQ-357; REQ-804 | Databases in a single-unit exclusive generation retire with the generation instead of eager `DROP DATABASE` (adopted, `500e3bdda`); the `postgres-db-retired` evidence event followed in `a5df06952` | G19 | None |
| A10 | REQ-153 | Non-ignored nested repositories fail enumeration by name; whole-checkout scans use the Git enumeration; third-party tools honour ignore rules (adopted, `500e3bdda`) | G20 | None |
| A11 | REQ-505 | Disposition table adds root `dist`, reference-pack builders and module staging, and the whole `apps/web/.cartulary` (adopted, `a5df06952`) | G21 | None |
| A12 | Readiness cache profiles (beside the test-service image rule) | A browser-installation hit must prove the pinned renderer image is present by digest and platform; otherwise the stamp is invalidated (adopted, `a5df06952`) | G22 | None |
| A13 | REQ-803 | Between shared requests, one claiming an available `postgres_heavy` lane precedes requests claiming none; otherwise arrival order (adopted, `fb5c7b63d`) | G24 | None |
| A14 | Lifecycle estimates beside REQ-865 | Withdrawn (Section 12, G26 decision) | G26 | None |
| A15 | §10.2 capacity table | Not adopted: four lanes gained no wall time and added contention failures (Section 12, G2 result) | G2 | None |
| A16 | REQ-379; §10.2 `cpu_tokens` and `process_slots` rows | Not adopted: bounding operation children to their CPU claim left the CPU-stall bursts in place and moved 4-CPU builds to the run's tail (G17 Results); the draft is on local branch `g17a-attempt` | G17 | None |
| A17 (conditional) | REQ-357; REQ-804 retirement | Withdrawn: suite termination already force-removes generation containers, so there is no shutdown checkpoint to skip (G17f) | G17 | None |
| A18 | REQ-804 clone paragraph | Harness clusters run with `wal_compression=lz4`, cutting `WAL_LOG` clone WAL by about 60% and container writes per `check` by 22% (`a18-check01`); durability settings unchanged; part of the provisioning identity. Disk stall and wall unchanged in one run (committed `81f709c2d`; adopted by the owner 2026-11-28, D60) | G17 | None (new seed image) |
| A19 | REQ-869 (new) | Go test and subtest durations retained under basic diagnostics beside the unit logs, redacted and bounded, outside the execution index (committed `b98e95e17`; the owner keeps redacted names rather than digests, D60, 2026-11-28) | G17 | Schema `cartulary.harness_go_test_durations.v1` |
| A20 | §13 invocation-scoped temporary work; TH-HARNESS-AC-092 | A graph invocation places its private Go temporary-work directory beneath `/dev/shm/cartulary-go-tmp-<uid>` when `/dev/shm` is tmpfs with at least 8 GiB available and the root is a private directory owned by the user, otherwise beneath `GO_TMP_DIR` (owner decision 2026-11-23, committed `d8654d75a`) | G28 | None |
| A21 | REQ-806 quiet admission; Section 10 scheduler contract | A unit holding `host_activity` exclusively becomes ready at the first scheduling decision at which its dependencies are satisfied and no shared `host_activity` unit is ready, and stays ready; ordinary work runs before quiet work and released quiet units run as one block. The no-backfill barrier is unchanged (owner decision 2026-11-24; work-graph overhaul tracker, "Wall-clock: quiet work last") | Work-graph overhaul | None |
| A8 | REQ-803; REQ-381 | Admission waiters re-evaluate on admission-state change, with a bounded fallback for dead-owner reclamation | G16 | None expected |
| A5 | REQ-407 | A passing fixture comparison keeps its digest record only (Network Flow summary with `materialized_input_root` null, IR `comparison.json`, reference-pack `bootstrap.json`); a failing one keeps its full material (adopted, `a5df06952`) | G8 | None |
| A6 | §5 Go path table; §14 readiness | Invocation-scoped `GOTMPDIR`/`GO_TMP_DIR` beneath the machine path, removed at settlement, dead-owner reclamation; `TMPDIR` stays host-wide (adopted, `a5df06952`). The retention and cache-maintenance commands (G11, G12) move to A33 (17.6) | G10 | None |
| A7 | Aggregate membership; Core 05 alignment | Quiet measurement leaves `ci`/`release-check`; release verification requires measurement roots | G13 | Aggregate projections |

Each amendment lands spec-first in one change with its machine projections, regenerated outputs (`make generate`) and the tests that exercise it, following [tools/AGENTS.md](../../tools/AGENTS.md).

## 9. Validation Protocol

1. **Host state.** No other harness invocation, no running harness containers, normal background load.
2. **Command.** `CARTULARY_TEST_RUN_ID=<fresh-id> CARTULARY_OUTPUT_MODE=ci make check HARNESS_DIAGNOSTICS=basic CARTULARY_HARNESS_CACHE_MODE=off`, with an override file only when the treatment is a capacity change.
3. **Repetitions.** Two per treatment, sequential, same commit apart from the change under test.
4. **Comparison.** `make explain-run RESULTS_DIR=<run> DETAIL=performance JSON=1 COMPARE_RESULTS_DIR=<reference> COMPARISON=equivalent`, plus the metrics in Section 3. The comparison is descriptive, never a gate (REQ-865).
5. **Correctness.** Each change runs its targeted rows per [AGENTS.md](../../AGENTS.md). Spec and machine-input changes also run `make source-check CHECK=generated` and, for documents, `make lint-markdown`. A diagnostic `make check` is the default broad verification and measurement vehicle. Owner direction (2026-11-22): keep `ci` and `release-check` runs to a minimum because of their run time, and use them only when a change affects behavior only they exercise (browser lanes, quiet measurement, release qualification), stating that reason first. If one must be stopped, settle it with `make test-run-recovery-status` and `make test-run-recover RESULTS_DIR=<exact run>`; stopping the task alone leaves harness containers running.
6. **Recording.** Append run IDs, walls and deltas to Section 11 of this tracker.

## 10. Open Decisions and Handoff

| ID | Decision | Needed by | Recommendation |
| --- | --- | --- | --- |
| D1 | Approve amendments A1–A7 individually | Each workstream's start | Approve A4 and A2 first; they unblock diagnostics and the largest structural gain. |
| D2 | Retention budget defaults and what counts as pinned | WS5 | Age 14 days, 30 GB, keep the 5 newest per target; pin anything named in evidence-roots files. |
| D3 | Whether quiet measurement leaves `ci`/`release-check` | WS6 | Defer until `release-check` is measured; in `ci` measurement costs only 96 s plus a 285 s drain. Needs Core 05 owner alignment either way. |
| D4 | One-time removal of existing leaked directories and old results | WS5 exit | Yes, through the new commands' dry-run then apply. |
| D5 | Confirm or adjust the Section 3 targets | WS1 exit | Keep, then revise with `ci`/`release-check` data. |

Phase 4 decisions (D11–D17) are listed in [Section 13.8](#138-decisions-and-amendments). D2 and D4 are restated as D59 in Section 17.5. Phase 9 leaves three decisions with the owner: the workspace split (G105), the spec's `test_slice` command version (G109) and the pinned Go environment for operations (G110); see 18.17. Phase 10 ([Section 19.5](#19-phase-10-plan--one-reuse-rule-and-one-home-per-fact)) proposes D80 to D88, which take up G109 and G110 and fold G105 into G115; the owner approved them with the plan on 2026-11-29.

**Handoff checklist for the next session.**

- Read this tracker, the [test-operations skill](../../.agents/skills/cartulary-test-ops/SKILL.md) and the NLSpec sections in the amendment ledger.
- Start with WS0; do not start an amendment-dependent workstream without its decision recorded above.
- Keep measurement runs sequential and never attach to the newest run implicitly.
- Record every run ID used as evidence in Section 11.

## 11. Execution Log

| Date | Workstream | Change | Evidence run IDs | Result |
| --- | --- | --- | --- | --- |
| 2026-11-22 | Baseline | Measurement, 2 heavy lanes | `eff-base-check01` | Graph 1,341 s; `lint_go_format` failed (G1) |
| 2026-11-22 | Baseline | Measurement, 3 heavy lanes via override | `eff-heavy3-check01` | Graph 1,164 s; `lint_go_format` failed (G1) |
| 2026-11-22 | G2 | Default heavy lanes 2 → 3 | `eff-heavy3-slice01`, `eff-heavy3-generated01`, `eff-heavy3-mdlint01` | Committed `6712f0408` |
| 2026-11-22 | WS0 / G1 | `make format` removed one blank line in `prepare.go` | `ws0-format01`, `ws0-lintgo01` (`lint CHECK=go`) | Pass; committed `3bd5875af` |
| 2026-11-22 | WS0 | Reference `check`, diagnostics on, cache off, default 3 lanes | `ws0-baseline-check01` | Pass, 364/364. Graph 1,007 s; outer 1,134 s; post-graph scan 120.5 s; heavy work 2,839 s; 188 CPU-only units waited more than 300 s; 109,012 wait pairs; run root 1.1 GB; admission denials `postgres` 1,243 and `process` 1,193 (sampled, 186,482 records omitted) |
| 2026-11-22 | WS1 / G13 | `ci`, diagnostics on, cache off, default 3 lanes, 4 browser lanes | `ws1-ci01` | 505/506; `frontend_fallow_static` failed (G15). Graph 3,279 s; outer 3,464 s; post-graph about 181 s; average concurrency 3.9; CPU tokens 32% used; quiet measurement 96 s; heavy work 4,975 s; fixture time 2,817 s; run root 1.4 GB; events 305 MB; admission records 2,269,576 dropped |
| 2026-11-22 | G9 stage 1 | Decision-identity coalescing and zero-quantity omission (REQ-857 amended) | `g9-native-runtime01` (row `harness.command_surface.unit.native_runtime`), `g9-mutation01`, `g9-lintgo01`, `g9-mdlint01` | Row passed; with the old exact-match rule restored the new subtest fails ("identity-preserving retries produced 3 records"); uncommitted |
| 2026-11-22 | G9 stage 1 | Diagnostic `ci` stopped at owner direction after 16 min; replaced by a diagnostic `check` | `g9-ci01` (stopped), `20261122T173425Z-p56152` (recovery status), `20261122T173437Z-p56894` (recovery) | Stop left 9 harness containers; exact-run recovery removed all 9 |
| 2026-11-22 | G9 stage 1 | Diagnostic `check` with coalescing | `g9-check01`; `harness-observability-check CHECK=all`; `explain-run DETAIL=critical-path VIEW=host-admission` | Pass 364/364, graph 976 s. Host admission complete, 0 omitted, 2,366 records, 5.8 MB; readers `full_validity=1`. Denials: priority-only 361 records / 2,723 s (CPU-only 123 / 1,482 s); process-deficit denials show residents holding a median 66 of 76 slots |
| 2026-11-22 | G4a | Deficit-non-increase backfill (REQ-803 amended) | `g4-admission03` (row `harness.evidence_accounting.behavior.observation_admission`), `g4-mutation01`, `g4-mutation02`, `g4-runtime01`, `g4-browserfixtures01` | All pass; mutations caught (strict priority restored fails 4 subtests; descendant rule disabled fails its test) |
| 2026-11-22 | G4a | Diagnostic `check` | `g4a-check01` | Pass 364/364, graph 990 s. Priority-only denials 2,723 → 1,364 s observed (CPU-only 1,482 → 804 s); `process` now the dominant deficit, residents holding a median 58 of 76 slots; `postgres` denials show residents 7 + holders 8 of 16 lanes |
| 2026-11-22 | G5 | Process slots from OS limit (registry v9); single lane for exclusive borrowers | `g5-cmdsurface01`, `g5-browser02`, `g5-catalog01`, `g5-boundary01`, `g5-source-generated`, `g5-source-schema`, `g5-mutation01`, `g5-generate01` | All pass; one browser-lane assertion that encoded the old 76-slot cap now checks the PostgreSQL bound; mutation caught |
| 2026-11-22 | G4a + G5 | Diagnostic `check` | `g5-check01` | Pass 364/364, graph 984 s, outer about 1,109 s. Host-admission waiting 5,485 → 705 unit-seconds; admission transaction time 236 → 35 s; 15–18 units run for the first ~450 s (CPU tokens 17–18 of 19); CPU-only units waiting more than 300 s 188 → 26, last done at 616 s. Wall unchanged: after ~600 s only the 3 heavy lanes run (2,766 s ÷ 3). Wait pairs unchanged at 109,042 (175 MB), disproving the G9 stage 2 assumption. Fixture acquisition 998 → 1,921 s summed with more concurrent container starts |
| 2026-11-22 | G3 | Heavy-test profile: cross-run row durations, test-services journals, four read-only code investigations | `eff-base-check01`, `ws0-baseline-check01`, `g9-check01`, `g4a-check01`, `g5-check01`; `g3-verbose-probe01` | Heavy work 2,766 s: ~19% infrastructure (start, migration, clones, drops), ~81% test work. Ten ranked fixes recorded in the G3 profile; G6 measured; G17 and G18 opened |
| 2026-11-22 | G3 fixes 1–3 | Timeout split, single restart for replays, shared deployment for approved mapping | `g3-approved01`, `g3-approved-probe01`, `g3-currentworkflows01`, `g3-currentworkflows-base01`, `g3-workspace01`, `g3-source-catalog`, `g3-source-generated`, `g3-lintgo01` | All targeted rows pass; durations in the G3 fixes table |
| 2026-11-22 | G3 | Diagnostic `check` with fixes 1–3 | `g3-check01` | Fail 364/365: harness `fixture_error` from a 35 s forced-drop budget (G19, pre-existing mode). Graph 959 s; heavy work 2,386 s |
| 2026-11-22 | G3 fix 2b | Contention robustness for current workflows | `g3-currentworkflows02`, `g3-lintgo02` | Pass; `current_workflows` 175.0 s, `current_cancellation` 14.4 s |
| 2026-11-22 | G3 fixes 1–3, 2b | Diagnostic `check` | `g3-check02` | Fail 364/365, G19 again in the same unit (`sync_ms` 52,294). All five changed rows pass under contention: `current_workflows` 229.6 s, `current_cancellation` 16.9 s, `approved_mapping` 8.4 s, workspace 5.3 s, timeout 64.0 s. Graph 931 s; heavy work 2,326 s |
| 2026-11-22 | G19 | Generation retirement for unit-generation databases (REQ-357/804 amended) | `g19-contract01`, `g19-pgtest01`, `g19-platform01`, `g19-mutation01`, `g19-lintgo01`, `g19-mdlint01` | Pass; mutation caught; real attachment: 2 creates, 0 drop attempts, 1 cluster termination |
| 2026-11-22 | G19 | Diagnostic `check` | `g19-check01` | Fail 364/365: `TestTimelineTagLabelRepair_Integration`'s own backup drop timed out (test-owned cleanup). Drops 1,325 → 2. Graph 990 s |
| 2026-11-22 | G19 | Route test-cloned databases through the same rule (`RetireClonedDatabaseT`) | `g19-migrations01`, `g19-lintgo03` | Pass |
| 2026-11-22 | G19 | Diagnostic `check` | `g19-check02` | Fail 364/365: ATT&CK bundle job exceeded the test's 30 s wait under I/O load. Drops 2 (max 17.2 s). Checkpoint sync 1,450 s total. Graph 1,019 s |
| 2026-11-22 | G19 + cap | Diagnostic `check`, `postgres_lanes` 8 by override | `g19-pg8-check01` | Fail 363/365: deliberate restore-scenario drop past 35 s; short job wait in `TestHostRegistryProfileConsumer_Integration`. Checkpoint sync 569 s total; graph 942 s |
| 2026-11-22 | G19 hardening + cap | Revert G5b; `RemoveDatabase` rename for scenario removal; `requireJob` 1-minute bound | `g19b-restore01`, `g19b-profile01`, `g19b-fixtures01`, `g19b-pgtest01`, `g19b-lintgo01` | All pass; restore scenario issued no drops |
| 2026-11-22 | Validation 1 of 2 | Diagnostic `check`, default capacities | `g19b-check01` | **Pass 365/365.** Graph 970 s, outer 1,097 s; checkpoint sync 594 s; CPU-only host-admission wait 7 s |
| 2026-11-22 | Validation 2 of 2 | Diagnostic `check`, default capacities | `g19b-check02` | Fail 361/365: only the four static checks failed, all on a git worktree another session created inside the checkout mid-run (G20); every service-backed unit passed. Graph 996 s; checkpoint sync 692 s; admission log complete |
| 2026-11-22 | G20 remediation | Targeted: `test-slice` (command-surface parity, owner boundaries), `lint CHECK=shell`, `lint CHECK=frontend`, `source-check CHECK=schema`, `otel-conformance`, `lint-markdown`; nested worktree present throughout | `g20-slice01`, `g20-lintshell01`, `g20-lintfe01`, `g20-schema02`, `g20-otel01` | Pass. `g20-schema01` failed only on stale generated topology digests; fixed by `make generate` (`g20-generate01`) |
| 2026-11-22 | One-time cleanup | Removed fixture copies from retained runs for passed comparisons and packs not named in a failed test's log (60 GiB); leaked `GO_TMP_DIR` entries older than 1 day (55,357, 2.5 GiB); Go build-cache entries unused for 2 days (146 GiB). Disk use 462 → 253 GB | — | Kept: every summary, log, diagnostic, event log, Playwright output, 1,452 Network Flow and 50 IR folders tied to failures, 115 failure-referenced packs, 33 possibly live runs |
| 2026-11-22 | G8 + G10 validation | Targeted slices across six owners; diagnostic `check` | `g810-*01`, `g810-check01` | Slices pass; no new shared Go temp entries. `check` 363/365: a `staticcheck` ST1005 finding in `gotemp_linux.go` (fixed) and `network_flow_portability` (import participant error under load; passes alone in `g810-nfport01`). Check root 249 MB, 174 MB of it the diagnostics event log |
| 2026-11-22 | Regression suite | `harness-contract SUITE=regression` | `clean-regression01`, `clean-regression02` | First run: 5 failures. Fixed 3 caused by committed work: two tests intercept `spawnSync` for the shared Git listing (G20 had switched it to `execFileSync`), and the selected-services test required a drop for every owned database (G19 retirement; now a `postgres-db-retired` event, REQ-357). Remaining 2 are G22 |
| 2026-11-22 | Cleanup audit and `distclean` | Registered missing build outputs and scratch (G21); `make distclean` preview then run | — | 39 roots removed in 53 s; disk use 251 → 127 GB. External Go caches and custom `.cartulary` roots preserved |
| 2026-11-22 | Post-`distclean` check 1 | `make bootstrap`, `make check` | `post-distclean-check01` | Bootstrap failed (G23). Check 352/365 + 10 skipped: `playwright_install` (G23) and two stale-generation failures (generation not re-run after a late edit; fixed by `make generate`). Run root 208 MB without diagnostics |
| 2026-11-22 | Post-`distclean` check 2 | NSS pin updated (G23), `make bootstrap`, `make check` | `post-distclean-check02` | **Pass 365/365.** Graph 1,181 s with cold caches; no new entries in the shared `GO_TMP_DIR`; run root 222 MB, mostly the event log (G9) |
| 2026-11-22 | Packing baseline | Warm diagnostic `check`, cache off | `pack-base-check01` | **Pass 365/365.** Graph 1,152 s. Heavy work 3,263 s (runner 2,528 s, host admission 443 s, fixture acquire 262 s); lanes all busy 1,052 s, one or two busy 93 s; makespan 57 s above perfect balance. Estimate audit: 3 findings (reference-data heavy cohort 302 s over the 300 s bound; two drifted non-heavy cohorts). G24 opened |
| 2026-11-22 | Packing rebalance | 29 row estimates updated from observations (G14) | `pack-generate01`, `pack-catalog01`, `pack-rebal-check01` | **Pass 365/365.** Graph 1,171 s. Makespan excess 58 → 42 s; heavy work 3,375 s (host admission 454 s, fixture acquire 341 s). Both packing runs are about 180 s slower than `g19b-check01` (970 s): total checkpoint sync is now 1,000–1,066 s against 594–692 s then, for the same 91 checkpoints, so the disk is slower or busier. Cause not attributed: the earlier runs were deleted by `distclean`. Candidates: the uncommitted G8/G10/G22/G23 changes and the retirement event, the ATT&CK clock commit `181413312`, or host disk state after about 300 GB of deletions |
| 2026-11-22 | G24 | Heavy-lane precedence in host admission (REQ-803 amended) | `g24-generate01`, `g24-admission01` (row `harness.evidence_accounting.behavior.observation_admission`), `g24-runtime01` (row `harness.command_surface.unit.native_runtime`), `g24-lintgo01`; mutation check (precedence disabled fails the new subtest) | All pass |
| 2026-11-22 | G24 | Diagnostic `check` | `g24-check01` | **Pass 365/365.** Graph 1,022 s (from 1,152–1,171 s); heavy host admission 35 s (from 443–454 s); heavy work 2,921 s; checkpoint sync 871 s |
| 2026-11-22 | W2-0 | Phase-2 reference, second run on the landed code (`fb5c7b63d`; `g24-check01` is the first) | `w20-ref-check02` | **Pass 365/365.** Graph 1,054 s; heavy work 3,027 s (fixture acquire 331 s, host admission 54 s); lanes all busy 985 s; makespan 40 s above a perfect split; checkpoint sync 975 s. Reference pair: 1,022 s and 1,054 s |
| 2026-11-23 | W2-1 / G25 | Side A: `500e3bdda` plus the G23 pin, diagnostic `check` twice | `g25-a-generate01`, `g25-a-check01`, `g25-a-check02` | Pass 365/365 both. Graph 1,112 s and 1,144 s; checkpoint sync 845 s and 1,012 s; heavy host admission 413 s and 386 s (no G24). Same as side B, so the regression is not in the code |
| 2026-11-23 | W2-1 / G25 | Host disk probe: `pg_test_fsync -s 3` in the pinned PostgreSQL image, idle host | — | `fdatasync` 2,102 µs/op, `fsync` 3,785 µs/op, `open_datasync` 1,990 µs/op. Root mounted `ext4 … discard`. Recorded as host baseline |
| 2026-11-23 | W2-2 | G3.6 and G3.9 implemented, measured isolated against clean `HEAD`, then reverted | `w22-imports01`, `w22-nfport01`, `w22-before-imports02`, `w22-before-nfport02` | `network_flow_portability` 177.9 → 174.8 s; `current_workflows` 169.3 → 175.3 s; `ir_corpus_core` 15.7 s with the higher page size. No meaningful gain, so no change kept. A first before-run (`w22-before-*01`) was invalid: a path-limited `git stash` left the working tree unchanged |
| 2026-11-23 | W2-3 | G3.7 rejected (recovery binding digests forbid clone-per-target); G3.4 deferred pending G17 | — | No code change |
| 2026-11-23 | W2-4 / G6 spike | Fresh start vs seed image (copy-on-write, then volume-initialized); template clone and write cost | — | Copy-on-write rejected (clone 6.7 s vs 0.2 s; writes 8× slower). Volume-initialized seed ready in 0.7–1.0 s with fresh-volume write speed. Projected saving about 10 s per generation |
| 2026-11-23 | W2-5 / G2 | Four heavy lanes by capacity override, diagnostic `check` twice | `g2-lane4-check01`, `g2-lane4-check02` | Fail 364/365 each (contention timeouts). Graph 1,029 s and 1,052 s (three lanes: 1,022 s and 1,054 s); heavy work 3,659 s and 3,509 s; checkpoint sync 881 s and 755 s. Rejected |
| 2026-11-23 | W2-6 / G7 | Secret-scan profile, then a memoized matcher with a differential test | `g7-generate01`, `g7-session01` (row `harness.evidence_accounting.behavior.native_session`), `g7-lintgo01`; mutation check | Scan of `g24-check01` root 22.3 s → 0.72 s; all pass; mutation caught |
| 2026-11-23 | W2-7 (interim) | Diagnostic `check` with the memoized scan | `w27-check01` | **Pass 365/365.** Outer 1,168 s, graph 1,157 s; post-graph to scan completion 8 s (was about 28 s); heavy work 3,307 s; checkpoint sync 1,156 s, the highest recorded, so the graph wall reflects host disk state |
| 2026-11-23 | W2-4 / G6 | Seeded generations: targeted rows, Go lint, generated-projection check, Markdown lint | `g6-generate01`, `g6-slice-pg01`, `g6-slice-mig01`, `g6-slice-hb01`, `g6-lintgo01`, `g6-srcgen01`, `g6-mdlint01` | All pass (4, 1 and 9 units). Broker-provided exclusive generation acquired in 1.0 s |
| 2026-11-23 | W2-7 / G6 | Diagnostic `check`, first run | `g6-check01` | **Pass 365/365.** Outer 899 s, graph 887 s; heavy work 2,490 s (from 3,307 s); heavy fixture acquisition 39 s in total, median 2.1 s (from 438 s, median 25.1 s); acquisition across all 126 PostgreSQL units 251 s (from 2,126 s); checkpoint sync 4 s (from 1,156 s); no leaked volumes or builder containers |
| 2026-11-23 | G17 | Contention analysis of the three-lane and four-lane runs: `cgroup_context`, `guest` pressure, process and container samples; unit overlap; template-clone count; one seed-container probe of clone cost | `g6-check01`, `g2b-lane4-check02`, `w27-check01` | CPU 6–9 of 24 cores, stall 1–3% except bursts of 14–21 cores and 21–65% stall from static-analysis operations; both failures sit in a burst. Containers write 62.4 GB; 1,302 clones at 9.8 MB WAL plus 19 MB pages each. G17 rescoped |
| 2026-11-23 | W2-5 / G2 | Four heavy lanes by capacity override after G6, diagnostic `check` twice | `g2b-lane4-check01`, `g2b-lane4-check02` | Pass 365/365, graph 874 s; then fail 363/365, graph 825 s (contention timeouts in the network-flow row-limit and operator-restore tests). Heavy work 3,026 s and 3,019 s; checkpoint sync 4 s. Rejected again |
| 2026-11-23 | W2-7 / G6 | Diagnostic `check`, second run | `g6-check02` | **Pass 365/365.** Outer 900 s, graph 889 s; heavy work 2,537 s; heavy fixture acquisition 56 s, median 2.6 s; all PostgreSQL units 283 s; checkpoint sync 4 s; no leaks. G6 validation met in both runs |
| 2026-11-23 | G17a, G17b | Targeted checks: generation, Go lint, operator process rows, generated and schema projections, Markdown lint, `harness-contract SUITE=execution` | `g17a-generate01`, `g17-lintgo01`, `g17-recovery01`, `g17-srcgen01`, `g17-srcschema01`, `g17-mdlint01b`, `g17-contract-exec01` | All pass |
| 2026-11-23 | G17a | Diagnostic `check` twice, three lanes | `g17a-check01`, `g17a-check02` | Pass 365/365, graph 918 s; then fail 364/365, graph 948 s (`reference_data` refresh-admission matrix, fatal during cancellation in an `io_full` window). Peak CPU stall 47% and 50%. Not adopted |
| 2026-11-23 | G17b, G17e | Diagnostic `check` twice, four lanes by capacity override | `g17a-lane4-check01`, `g17a-lane4-check02` | Fail 364/365, graph 966 s; fail 363/365, graph 921 s (network-flow row limit both times; `incidentbundles` ATT&CK round trip once). Operator process rows passed: G17b met. Four lanes rejected a third time |
| 2026-11-23 | G17 | Contention re-analysis: per-window `guest` CPU and I/O pressure, unit overlap, process CPU of the network-flow unit, source-pass timings | The eight runs above and `g6-check01/02`, `g2b-lane4-check01/02` | All four failures fall in `io_full` windows of 13–27% with CPU stall 0–10%; CPU stall totals 21–35 s per `check`. G17d: passes share the 30 s budget, three-lane margin 20–30%; no change |
| 2026-11-23 | G17a, G17b | Commits; projection check after removing G17a | `g17-srcgen02` | G17b `3373cd3b5`; G17a kept on local branch `g17a-attempt` (`2f23c6e44`); generated projections match their inputs |
| 2026-11-23 | G17c | Targeted checks: generation, `harness-contract SUITE=contract`, JSON-shape and Go row-runner rows, generated and schema projections, script lint | `g17c-generate01`, `g17c-contract01`, `g17c-shapes01`, `g17c-srcgen01`, `g17c-srcschema01`, `g17c-lintscripts02` | All G17c checks pass. `g17c-contract01` also failed `harness.command_surface.behavior.owner_boundaries`: `installed-readiness.mjs` imports private browser modules, from G22's `a5df06952`; not in `check`; split into a separate task |
| 2026-11-23 | G17c | Diagnostic `check` | `g17c-check01` | Fail 364/365 (`incidentbundles` `network_flow_portability`, during a concurrent WAL probe; run mean `io_full` 13.3%). Durations retained for 312 of 312 Go units; retained-secret scan pass. Committed `b98e95e17` |
| 2026-11-23 | G17f | Shutdown-checkpoint trace (Docker events), I/O scheduler and cgroup controllers, clone census from journals, `wal_compression` probe on the seed image | `g17a-check01`, `g17c-check01` | No shutdown checkpoint (force removal, SIGKILL); no I/O weights; 1,300 clones over 579 tests; `lz4` −60% WAL per clone. A17 withdrawn, A18 drafted |
| 2026-11-23 | A18 | Go lint, PostgreSQL rows, seeded-generation template row, then one diagnostic `check` | `a18-lintgo01`, `a18-slice-pg01`, `a18-slice-hb01`, `a18-check01` | Targeted checks pass. `a18-check01` fail 364/365 (`incidentbundles` ATT&CK round trip, fixed 30 s poll under `io_full`); container writes 48.6 GB (from 61.8–63.0 GB); `io_full` 10.6%; graph 961 s |
| 2026-11-23 | G17g | Generation, Go lint, httptestx helper row with the new deadline test, generated projections, Markdown lint | `g17g-generate01`, `g17g-lintgo01`, `g17g-slice01`, `g17g-srcgen01`, `g17g-mdlint01` | All pass. Committed `4a30fd00c` |
| 2026-11-23 | G17 | Final validation: paired diagnostic `check` on `4a30fd00c` | `g17-final-check01`, `g17-final-check02` | **Pass 365/365 twice.** Graph 857 s and 882 s (G6 pair 887 s and 889 s); heavy work 2,383 s and 2,496 s; container writes 46.2 GB and 48.4 GB (from 61.8–63.0 GB); mean `io_full` 7.3% and 8.7%. G17 closed |
| 2026-11-23 | G27 | Profiling of the three heaviest tests with temporary phase marks (removed after) | `g27-prof-cw01`, `g27-prof-nf01`, `g27-prof-attack01`, `g27-prof-cw02` | Workflow test idle about 6 s per subtest waiting on the 5 s recovery scan after restart; transfer and ATT&CK time is product work. With a 100 ms injected scan the workflow row fell from 191 s to 86 s (instrumented) |
| 2026-11-23 | G27 | Targeted checks, then one confirming diagnostic `check` | `g27-generate01`, `g27-lintgo02`, `g27-srcgen01`, `g27-slice-server01`, `g27-slice-imports01`, `g27-check01` | All pass; `check` 365/365. Workflow test 116 s (from 208–221 s). Graph 945 s on noisy host disk (`io_full` 11.5%). Committed `7a62a435a` |
| 2026-11-23 | G27 | Four owner-approved options: concurrent restore probes, one transfer destination, Entra setup pack, shared recovery-scan hook; targeted checks and changed rows | `g27b-lintgo03`, `g27b-srccat02`, `g27b-srcgen01`, `g27b-generate02`, `g27b-slice-rec01`, `g27b-slice-ib01`, `g27b-slice-rc01`, `g27b-slice-imp01` | All pass; seven rows 31–76% faster in isolation. Committed `9f01fdc27` |
| 2026-11-23 | G27 | Final validation: paired diagnostic `check` on `9f01fdc27` | `g27-final-check01`, `g27-final-check02` | **Pass twice.** Graph 800 s and 840 s (from 857 s and 882 s); heavy unit work 2,243 s and 2,355 s; changed tests −352 s, other heavy tests +213 s on higher disk stall (`io_full` 9.5% and 11.2%) |
| 2026-11-23 | G28 | Diagnostic `check` with a per-second disk-flush and PostgreSQL I/O sampler | `g28-measure-check01` | Pass; graph 742 s. Host disk 160,517 flushes, Docker disk 118,625; PostgreSQL sampling missed seeded clusters (image-ID filter), fixed for the next run |
| 2026-11-23 | G28 | Diagnostic `check` with the sampler and a seccomp `fsync` tracer | `g28-measure-check02` | Graph 805 s; two report-renderer sandbox rows failed on the tracer's seccomp listener (instrument artifact), all other rows passed. 81,445 WAL fsyncs, 337 checkpointer fsyncs; 99.6k host fsyncs to disk; heavy units about 15% in their own flush waits |
| 2026-11-23 | G28 | `pgbench` micro-benchmarks for `commit_delay` and `wal_init_zero`; per-database commit profile of the eight heaviest incident-bundle rows | `g28bench` (scratch), `g28-prof-ib01` | `commit_delay` rejected (−23–36% throughput); `wal_init_zero=off` marginal; 62k commits, import batched about 20 rows per commit, remaining commit source unattributed |
| 2026-11-23 | G28 | Statement profile with a temporary `pg_stat_statements` preload (removed after) | `g28-pgss-ib01`, `g28-pgss-rd01` | Pass. Avoidable commits are per-request session slides (3,457 and 1,634); the import is batched |
| 2026-11-23 | G28 | Options A and C: throttled slides on every route; Go test temp work in `/dev/shm` (A20); targeted checks | `g28a-format01`, `g28a-lintgo01`, `g28a-slice-cs01`, `g28a-slice-http01`, `g28a-slice-srv01`, `g28a-slice-auth01`, `g28a-mdlint01`, `g28a-srcgen01` | All pass. Committed `d8654d75a` |
| 2026-11-23 | G28 | Confirming diagnostic `check` | `g28a-check01` | Graph 750 s, heavy work 1,732 s. Failed: two unit tests expecting an immediate slide (fixed, `42849a1e7`; `g28a-slice-auth02`, `g28a-slice-nf01` pass), the jobs runner 1 s close budget (passed on rerun, `g28a-slice-jobs01`), and `harness.go_vulncheck` on a newly published otel advisory |
| 2026-11-23 | G28 | Final validation: paired diagnostic `check` on `42849a1e7` | `g28a-final-check01`, `g28a-final-check02` | Graph 710 s and 702 s (best recorded); heavy work 1,768 s and 1,725 s; host flushes −56%, WAL fsyncs −28%. Rows 1,890 and 1,889 passed; both runs fail `harness.go_vulncheck` (GO-2026-6974, external), and `-02` failed the load-sensitive Network Flow row-limit test |
| 2026-11-23 | OTel | GO-2026-6974 advisory: OpenTelemetry Go v1.47.0 (log v1, OTLP log exporters v0.23.0), deprecated log/global calls replaced, snapshot and identity tests updated | `otel-bootstrap01`, `otel-vuln02`, `otel-lintgo02`, `otel-telemetry02`, `otel-conformance02`, `otel-slice-srv01`, `otel-slice-nf01`, `otel-srcgen01` | All pass; `govulncheck` has no blocking finding. Committed `578259802` |
| 2026-11-23 | G29 | Deficit-disjoint logical backfill, then current-deficit form; scheduler rows and one diagnostic `check` each | `g29-slice-sched01`, `g29-check01`, `g29-slice-sched02`, `g29-check02` | Cohort starts at 2–4 s, but graph 899 s and 903 s (from 702–710 s): heavy lanes idle behind host-admission waits. Reverted `b5d0935a8` |
| 2026-11-23 | G29 | Saved-graph lifecycle test race: assert released restored attempt; transactional job seeding | `race-lintgo01`, `race-slice-nf01`, `race-slice-cs01` | All pass. Committed `408e11948` |
| 2026-11-24 | Go planner (work-graph tracker) | `check` after the Go planner became the default (slices 3b–4d, Stage 2) | `20261124T022650Z-p16111`, `20261124T161533Z-p41508`, `20261124T171701Z-p83767`, `20261124T180212Z-p90231`, `20261124T185203Z-p57224`, `20261124T193704Z-p20922`, `20261124T212414Z-p1022` | Graph 856 s, then 593–626 s. Six passed; `-p1022` failed one row on a real privilege defect in a new migration. The drop from about 700 s is not attributed to a single change |
| 2026-11-24 to 25 | Release redesign (release-qualification tracker) | Eleven `ci` runs during the release attempts | `20261124T200215Z-p34171.ci` through `20261125T160715Z-p42612.ci` | Graph 1,618–1,735 s; 3 passed. Failures in Section 13.2 |
| 2026-11-25 | Phase 4 analysis | Unit-event profiles of `check` `-p20922` and `ci` `-p42612`: phase occupancy, lane loads, estimate ratios, cache facts; commit-history simulation of cache invalidation | `20261124T193704Z-p20922`, `20261125T160715Z-p42612.ci`, the plans of the five 2026-11-24 `check` runs | Findings G30–G39 and Section 13. No code change |
| 2026-11-25 | P4-0 | Reference runs at `c9502cb39`, diagnostics on, cache off | `p40-ref-check01`, `p40-ref-ci01` | **Pass both.** `check` 368/368, graph 691 s; `ci` 502/502, graph 1,791 s. Detail in 13.9 |
| 2026-11-25 | P4-4 / G39 | Failure-scoped host pressure and `make test-stress` (REQ-870, REQ-871) | Owner rows `harness.command_surface` (native runtime, stress command) | Pass. Committed `465a30afe` |
| 2026-11-25 | P4-4 / G39 | Stability gate: each 13.2 row `REPEAT=10` with `LOAD=mixed` at `465a30afe` | `p44-gate-{ext,rel,imp,inc,wb,rep}`, repetitions `-r01` to `-r10` | **60 of 60 passed.** Detail in 13.10 |
| 2026-11-25 | P4-1 / G33 | Observed estimates and `make estimate-refresh`; folded `p40-ref-check01` and `p40-ref-ci01` (2,604 rows, 80 operations) | `p41-cs`, `p41-ea`, `p41-src`, `p41-lintgo`, `p41-cs4`; diagnostic `check` `p41-g33-check01` | Rows and checks pass. `check` 719 s (reference 691 s). Committed `540af9d6e`. Detail in 13.11 |
| 2026-11-25 | P4-1 / G34 | Four heavy lanes by override, paired diagnostic `check`; G28 sampler on the first | `p41-heavy4-check01`, `p41-heavy4-check02` | **Pass both:** 706 s and 704 s. Adopted as the default (`d77ba4a25`; `p41-heavy4-cs`, `p41-heavy4-src` pass) |
| 2026-11-25 | P4-2 / G32, G38 | Browser lanes as a runtime capacity; test-owned cohorts run to completion | `p42-cs2`, `p42-hb`, `p42-src`, `p42-lintgo`, `p42-md`; diagnostic `ci` `p42-ci01` | Targeted rows pass. `ci` 2,647 of 2,648 rows, graph 1,688 s (reference 1,791 s); the failure is the renderer receipt race (13.12). Committed `7ebf2d0af` |
| 2026-11-25 | P4-3 / G35, G36, G37 | Go rows run from the plan; runner-closure and named-input keys; cacheable PostgreSQL rows; renderer reuse | `p43-src`, `p43-lintgo`, `p43-lintscripts`, `p43-md`, `p43-cs`, `p43-ea`; `check` with the cache on, `p43-check01` (all misses) and `p43-check02` (repeat) | All pass. `check` 663 s with every row executed, then 90 s with 313 of 313 eligible units reused. Committed `f9bbdc749` |
| 2026-11-25 to 26 | P4-5 / G30 | Host ledger as the admission authority; PostgreSQL work and generations stated once; four defects found and fixed (13.14) | Targeted: `p45-cs`, `p45-ea`, `p45-hb`, `p45-tc`, `p45-rel`, `p45-src2`, `p45-fix*`, `p45-ci-*`, `p45-f-*`, `p45-g-*`. Diagnostic `check`: `p45-check01` to `-05` (graph aborted, defects), `p45-check06` and `-07` (pass); `p45-gen10-check01`, `-02`; `ci` `p45-ci01`, `-02` (failed on the defects) | Paired `check` pass: 577 s and 567 s. Ten generations: 573 s and 558 s, not adopted. Committed `1862c9c20` to `2237b4519` |
| 2026-11-26 | P4-6 / G31, G41, G42 | Critical-path reservation; renderer test binds one installation; location-free build keys | Gate: `p46-check01`, `p46-check02`, `p46-ci01`, `p46-ci02` (stopped); segments `seg-ontest-before`, `seg-ontest-after`, `seg-cache01`, `seg-cache02`; `fx-lintgo`, `fx-lintscripts`, `fx-md`, `fx-src` | `check` pair pass (597 s, 591 s). `ci01` 2,648 of 2,649 rows, graph 1,445 s; the failure is G41. The owner stopped `ci02` after the same failure. Segments prove both fixes; targeted checks pass (13.15) |
| 2026-11-26 | P5-0 / G43, G44 | Nested launches undo the unit overlay; graph-only renderer prerequisite removed; nested failures keep their tail and class; Go build failures keep compiler output | Segments `p50-nested-before`, `p50-nested-after2`, `p50-nested-warm`, `p50-nested-steady`; rows `p50-units`, `p50-nest2`; `p50-lintgo`, `p50-md`, `p50-src` | HEAD's nested graph moved the receipt, replaced the shared server-harness binary and missed three build caches; fenced, it changes nothing in steady state. All rows and checks pass (14.5) |
| 2026-11-26 | P5-1 / G44 | Every test script is a shell row; catalog enforces it; five duplicate operations removed | Catalog probes; plans of `check`, `ci` and `harness-contract SUITE=regression`; rows `p51-cs`, `p51-ea`, `p51-ea2`, `p51-cs2`, `p51-ea3`; `p51-lintscripts`, `p51-md`, `p51-src2` | Catalog 2,774 rows (from 2,754). `check` and `ci` plan the same units (366, 501); each gains only `public_wrapper_smoke` as a row. New rows run alone and pass (14.6) |
| 2026-11-26 | P5-4a / G45 | Environment registry of every harness `CARTULARY_*` name and its check in `check`, `ci` and `source-check`; one dead mode switch deleted | Registry probes; plans of `check` and `ci`; rows `p54-cs`, `p54-cs2`, `p54-ea`, `p54-hb`; `p54-src2`, `p54-surface`, `p54-lintscripts` | 480 names registered and 8 declared inputs cover all 488 harness names. `check` and `ci` gain only the new check (and its test row in `ci`). All rows and checks pass (14.8) |
| 2026-11-26 | P5-4b / G45 | Default-deny unit environments derived from the registry; dead strip entries removed | Segments `p57-units`, `p57-planner`, `p57-report`, `p57-pg`, `p57-vitest`, `p57-browser`, `p57-nested`, `p57-strip`; `p57-src2`, `p56-lintgo3`, `p57-lintscripts`; diagnostic `check` `p57-check01` | Every segment passes. A captured unit environment holds 100 names, not 164; 64 shell, agent and desktop variables no longer reach units. `check` passes, 1,894 rows, graph 576 s (14.9) |
| 2026-11-26 | P5-4c slice 1 / G45 | Explicit child environments for the services session, frontend publication and browser acquisition; launcher scope enforced by the registry check | Segments `p58-*` (two failures found and fixed), `p59-hb`, `p59-browser`, `p59-ea`, `p59-cs`; `p59-src`, `p59-lintscripts` | Every segment passes after the fixes. The registry check holds the three launchers to the rule with no findings (14.11) |
| 2026-11-26 | P5-4c slice 2 / G45 | Explicit child environments for UI-review preparation and the native review client | Direct preparation tests (52); segment `p60-review` (all eight UI-review rows, including both seeded rows); `p60-cs`, `p60-src`, `p60-lintscripts` | All pass. Five launcher files are now under the registry's `explicit_launchers` scope with no findings (14.12) |
| 2026-11-26 | P5-4c slice 3 / G45 | Go test support starts product processes with `childenv.Build`; the check covers Go launchers | Segments `p61-cs`, `p61-app-server` (18 rows), `p61-module-recovery` (5 rows, including the restore browser rows), `p61-module-extensions`, `p61-module-networkflow`; `p61-lintgo2`, `p61-lintscripts`, `p61-src2` | All pass after removing a helper the change left unused (14.13) |
| 2026-11-26 | P5-4d slice 1 / G45 | Registry `owners` and a write check; owners for the suite-runtime handle, suite attachment and runtime binary names; the review server's copied binary defaults removed | `p62b-generate`, `p62b-lintgo`; segments `p62b-cs`, `p62b-ea`, `p62b-hb-units`, `p62b-hb` (including the seeded default review), `p62b-browser`; `p62b-lintscripts`, `p62b-src` | All pass. The first generate found the new Go test uncataloged; it joined the `suiteservices` helper row (14.14) |
| 2026-11-26 | P5-4d slice 2 / G45 | `run_context` owner (Node `run-context.mjs`, Go `runcontext`) for the invocation context and results root; owners for the runner script and failure context; 70 write sites converted; a stale guide assertion from P5-1 fixed | `p63-generate`, `p63-lintgo`; segments `p63-cs` (14 rows), `p63-ea` (7), `p63-rel` (3), `p63-hb-native` (15), `p63-hb`, `p63-rep`, `p63-browser`; reruns `p63r-tc`, `p63r-hb`; `p63-lintscripts`, `p63r-src` | All pass. `routing_contract` had failed since P5-1 on a stale assertion; `native_fixture_lifecycle` failed once on a tracked-file edit made during the run (14.15) |
| 2026-11-26 | P5-4d slice 3 / G45 | `browser_binding` owner (Node `browser-binding.mjs`, Go `browserbinding`); resource dependencies join `run_context`, the PostgreSQL allocation joins `suite_services` | Planner equivalence: `ci` and `release-measure` plans with and without the change (`p64-plan-*`); `p64-generate`, `p64-lintgo`; segments `p64-cs`, `p64-ea`, `p64-hb-native` (16 rows), `p64-hb`, `p64-obj`, `p64-pg`, `p64-browser`; `p64-lintscripts`, `p64-src` | All pass; every unit digest is unchanged. Seven of the 20 names are product secrets that any launcher may set, and five had only one Node or Go writer (14.16) |
| 2026-11-26 | P5-4d slice 4 / G45 | The registry check reads shell and Make recipes; `step_runtime` owner with one summary writer replacing four copies; `--target` and `--timing-bucket` step-runner options; the step artifact directory joins `run_context` | `p65-generate`, `p65-lintgo`; segments `p65-cs` (8 rows), `p65-ea` (3 step accounting rows), `p65-hb`, `p65-browser`; `p65-lintscripts`, `p65-src` | All pass. Shell checking surfaced nine writes of names already owned; entry points and the browser stack joined owner paths, and three launchers stopped writing the target (14.17) |
| 2026-11-26 | P5-4 close-out | One `check` after P5-4c and P5-4d | `p66-check01`; after the fix, `p66-lintshell` and `p66-cache` | All 1,897 rows pass. One operation failed: ShellCheck SC2034 on a variable that slice 4 left unused in `build-go-artifact.sh`. `lint CHECK=scripts` does not run ShellCheck; `lint CHECK=shell` does. The script now requires the target without assigning it, and the shell lint and build-artifact rows pass. The graph took 617 s (577 s at P5-4b), while unit work fell from 7,559 to 7,438 s. The same units finish last; the renderer ran 22 s longer. It is 20 s past the earlier 576 to 597 s spread, so one sample cannot separate noise from regression (14.17; settled in 14.18) |
| 2026-11-26 | P5-4 second check / G46 | A second `check` to settle the timing | `p67-check02`; `p67-ac604-1` to `-3` | 1,896 of 1,897 rows pass. `app.server.process.ordinary_shutdown_ac604` failed once (WebSocket close status -1, not 1001) and passed three isolated reruns; it has passed 75 of 76 runs. The graph took 674 s. Not a P5-4 regression: since `p58-browser`, whose cleanup failed, a stranded resident has held one of the eight PostgreSQL generation slots, so PostgreSQL units ran 7 at a time instead of 8 in `p66` and `p67`. This run also rebuilt the report renderer (153 s) because its cache key includes `build-go-artifact.sh`. That delayed the server-harness build to 167 s, so the server-process unit started last and ran to the end of the run (14.18) |
| 2026-11-26 | G46 repair | Recover `p58-browser`; startup recovery decides by resource records, not the seal (owner-approved spec amendment) | `p68-recover`; `p68-lintgo`, `p68-session`, `p68-fixtures`, `p68-md` | Pass. The ledger holds no residents, so all eight PostgreSQL generation slots are free. Every top-level graph now reports eight legacy October roots as `[RECOVERY-FAIL]`: their records predate the current ledger and boot, and they hold nothing physically. Removing them needs owner approval (14.19) |
| 2026-11-26 | Never-run rows | Promote the four browser accessibility self-tests from `explicit_only` to `full`; keep the eight on-demand rows (owner decision) | `p69-plan-*` (every graph target and suite); `p69-a11y`; `p70-generate`, `p70-catalog`, `p70-generated`, `p70-routing`, `p70-lintscripts`, `p70-plan-ci`, `p70-plan-check` | Pass. 12 of 2,778 rows were never planned by any target or suite. `ci` now plans the four promoted rows (2,658 rows) in its existing 506 units; `check` is unchanged (14.20) |
| 2026-11-26 | Child CPU budget | The registry's `budget` names (`GOMAXPROCS`) pass to every child that a launcher builds, and never come from the graph's environment; `processtest` helper launches pass their mode explicitly | `p71-generate`, `p71-lintgo`, `p71-lintscripts`, `p71-cs`, `p71-server`, `p71-surface`, `p71-generated`; `p72-lintgo`, `p72-cs`, `p72-server`, `p72-nf`, `p72-browser`, `p72-md` | Pass. `p71-cs` failed the `ci`-only `processtest` row, a P5-4c regression: its helper mode reached the child only by inheritance. It passes after the repair, as do the other seven `ci`-only rows that start processes through `childenv` (14.21) |
| 2026-11-26 | P5-2 / G43 | The six rows that start nested graphs are `explicit_only` in five explicit `harness-contract` presets; a graph refuses to start beneath an aggregate run of the same repository (D20) | `p73-generate`, `p73-plan-*`, `p73b-plan-*`; `p74-generate`, `p74-lintgo`, `p74-catalog`, `p74-generated`, `p74-runtime`, `p74-refused`, `p74-allowed`, `p74-nested`, `p74-realout`, `p74-lifetime`, `p74-md` | Pass. `ci` plans 2,652 rows in 500 units (2,658 in 506); `check` is unchanged; the presets keep their rows. A stand-in `ci` process refuses a real nested `test-slice`, and a stand-in `harness-contract` allows it (14.22) |
| 2026-11-26 | Environment tidy / G45 | `product_derived` role for 14 names; fixture identity in `browser_binding`; `cleanup-web-e2e --process-cleanup` replaces its marker; Playwright worker names deleted; the check counts quoted shell assignments and loop-variable writes | `p75-generate`, `p75-format`, `p75-lint*`, `p75-surface`, `p75-catalog`, `p75-identity`, `p75-generated`, `p75-cs`, `p75-hb`, `p75-incidents`, `p75-md`; `p75-plan-measure-old` and `-new` | Pass. The registry holds 477 names (480) and its check has no findings; the new loop rule's one finding is repaired. `release-measure` plans identically before and after (14.23) |
| 2026-11-26 | P5-3a / G47 | Go build keys are each binary's import closure; receipts are built for the staged binary; the 17 graph-child recipes, 11 unused Makefile variables, one runtime macro and four dead switches removed | `p77-*` (segments, real builds, pre-graph timing), `p78-lintshell`, `p78-lintscripts`, `p78-cache`, `p79-check01` | Pass. Segments found ShellCheck SC2016 on two intended strings and a test cleanup defeated by read-only module files; both repaired. `p79-check01` passed all 1,897 rows in a 543 s graph (14.25) |
| 2026-11-26 | P5-3b | The Go artifact store: content-addressed sealed roots, key records and single-link copy views; all seven Go binaries built through `tools/harnessbuild` with import-closure keys; unit cache keys use result identity; `BUILD_GO_ARTIFACT_IMPL` removed | `p80`, `p81` (segments), `p82-check01`, `p83`, `p84` (segments), `p85-check01`, `p86` | Pass. `p82-check01` failed two operator recovery rows with `release_mismatch`: hard-link views broke the product's single-link rule, so views are copies (D25 adjusted). `p85-check01` passed all 1,898 rows in a 518 s graph (14.26) |
| 2026-11-26 | P5-3c step 1 | The producer registry and `harnessbuild produce`; Go tools and ShellCheck join the Go binaries in the store; artifact bindings and generated recipes run producers instead of re-entering Make; caller-set bindings are provided executables; 15 file rules and the tool bootstrap scripts removed | `p87-generate`, `p88`, `p90`, `p91` (segments), `p92-check01` | Pass. Segments found a stale registry name, a direct run-context write, a renderer caller without producers, a test of the deleted server rule and a shell-lint smoke that cannot have passed since P5-4b; all repaired. `p92-check01` passed all 1,898 rows in a 510 s graph (14.27) |
| 2026-11-26 | P5-3c step 2 | Web bundles and embedded assets join the store: `frontend-artifact.mjs build` copies the sealed bundle into the run's private artifact; embedded assets package the run's artifact; bundles always carry source maps (D29); unrecorded roots get a collection grace; three file rules and two scripts removed | `p93-generate`, `p94` (segment), `p95-check01` | Pass. `p95-check01` passed all 1,898 rows in a 513 s graph; the web unit took 3.5 s (6.7 s) reusing its bundle (14.28) |
| 2026-11-26 | P5-3c step 3 | Installations become producers: the Node runtime with pnpm, the frontend dependencies and the Playwright browsers install in place under receipts, with declared requirements; readiness and static-analysis controls fold into the store's two (D28); bundles carry hidden source maps and the server package leaves them out (D29); four file rules, three scripts and the Node bootstrap smoke removed | `p96-generate`, `p97` (segment), `p98`, `p99-check01` | Pass. `p99-check01` passed all 1,898 rows in a 515 s graph (14.29) |
| 2026-11-26 | P5-3c step 4 | The renderer builds its launcher through the store and reuses by root seal, with collection; the release inventory and the test service images become producers; every prerequisite names a producer, nothing re-enters Make, and Make has no file rules; `cache-artifact.sh` and four more scripts removed | `p100-generate`, `p101` (segment), `p102`, `p103-check01` | Pass. `p103-check01` passed all 1,898 rows in a 514 s graph; the renderer unit took 3.1 s (20.3 s) (14.30) |
| 2026-11-26 | P5-3d | One pinned Go environment (`go_environment` in the toolchain pins) for every build and test: the planner, the store, selector resolution, browser fixtures and release scripts read it; builds apply it last; cgo off (D26) and `-trimpath` (D27) for every store-built binary; the unit overlay record and `NestedEnvironment` removed | `p104-generate3`, `p105` (segment, with the release package rows), `p106`, `p107-check01` | Pass. `p107-check01` passed all 1,899 rows in a 577 s graph; the 63 s over `p103` is the one-time rebuild of Go tools and a cold staticcheck cache under the new environment (14.31) |
| 2026-11-26 | P5-3e step 1 | The harness command entry: every graph target's recipe is the Node runtime and one entry call, which admits the inputs in process, produces the target's producers and launches the graph with the environment Make used to assemble; renderer and entry share one input module | `p109-generate2`, `p110` (segment), `p111`, `p112-check01` | Pass. `p112-check01` passed all 1,899 rows in a 559 s graph; a one-row slice takes 0.9 s (1.24 s). Go rows ran 5 to 10% slower than in `p103`, but the same slice is as slow at the pre-P5-3d commit: the machine, not this work (14.32) |
| 2026-11-26 | P5-3e step 2 | The step commands, Node and owner tools and bootstrap run through the command entry: 62 of 74 public recipes are the Node runtime and one entry call; help, the Markdown lint, the run-status tool, UI review and cleanup stay in Make; the entry writes the target through `run_context` | `p116` (segment), `p117`, `p118-check01` | Pass. `p118-check01` passed all 1,899 rows in a 567 s graph. One `reference_pack_package` failure in `p116` (the destination's migration gate) did not reproduce (14.32) |
| 2026-11-26 | P5-3e step 3 | Make parses once: each managed recipe takes shared admission for its own command, and the admitted launcher readies Node before the entry; every entry target is one rule with one call; the entry sets target exports; the dead renderer branches and four recipe types go. Fixes a P5-3d fixture regression in a `full`-tier row | `p120` (segment), `p121` (owner slices, 70 rows), `p122-check01` | Pass. `p122-check01` passed all 1,899 rows in a 570 s graph; `make help` takes 8 ms (37 ms) (14.32) |
| 2026-11-27 | P4-7 | Segments for the `ci`-only rows; two paired `check` runs; five `ci` runs, three failed and then the passing pair; five defects fixed: Find navigation during a follow-up rescan (`5b50fefb7`), Vitest teardown attribution and the cleanup-test races (`e02cece8b`), admitted Timeline actions cancelled by presentation detachment (`6bd99b2e5`), and a fixed 30 s Go parse timeout (`0cd0e8dc8`) | `p123` (segment), `p47-check01`, `p47-check02`, `p47-ci01`, `p47-ci02`; `p124`, `p125`, `p129`; `p130` to `p136`; `p48-check01`, `p48-check02`, `p48-ci01`; `p138`; `p49-ci01`, `p49-ci02` | Pass. `p48` passed all 1,899 rows in 520 s graphs; `p49` passed all 2,652 rows in 1,328 s and 1,361 s graphs. Section 3 refreshed (13.16) |
| 2026-11-27 | P4-7 follow-up | Admitted Timeline mention operations and capture and mention preparation survive presentation detachment and sheet switches (`02ba63702`) | `p140`, `p141`, `p142` (segment), `p143`, `p144` | Pass. 32 targeted rows, lint, types, boundaries, generated and catalog checks (13.17) |
| 2026-11-27 | Phase 6 plan | Traced the five Phase 5 residuals and proposed Phase 6 (P6-0 to P6-6, G48 to G52, D30 to D34) | `p147` (startup timing), registry and work-graph scans | Proposed; awaiting the owner's decisions (15.5) |
| 2026-11-27 | Phase 7 plan | Traced the two Phase 6 residuals (run-root size, wall-time margin) and proposed Phase 7 (P7-0 to P7-6, G56 to G63, D35 to D41) | `p6-6-check02`, `p6-6-ci04`, `p7-0-psi-check` (host pressure, disk and PostgreSQL size sampling) | Approved as recommended (16.5) |
| 2026-11-27 | P7-0 | Post-graph time split; readers of wait events and of raw Playwright, Fallow and fixture output inventoried; the 16.1 scan inference corrected | `p7-0-split-check` (timed runtime), scan copies of `p6-6-check02` and `p6-6-ci04` | Recorded (16.6) |
| 2026-11-27 | P7-1 / G56 | Wait segments change only with their reason; `wait_ended` carries bounded attribution; unit events v5 and critical path v6; every reader cut over | Same-run v4-to-v5 conversion of `p6-6-check02` and `p6-6-ci04`; `p7-1-seg-contract`, `p7-1-seg-cmd`, `p7-1-seg-ev`, `p7-1-seg-browser`, `p7-1-check01`, `p7-1-seg-lintgo`, `p7-1-seg-cmd2` | Pass after a format fix. Event log 270 to 3.2 MB, root 317 to 65 MB, 4.5 s outside the graph (16.7) |
| 2026-11-27 | P7-2a / G57 | `HARNESS_DIAGNOSTICS=raw`; passing cohorts and Fallow keep only normalized evidence; checkpoint removed once the report parses; browser group result v12, Fallow summary v3 | `p7-2a-seg-regression`, `-contract`, `-adapter`, `-uireview`, `-cmd`, `-ev`, `-browser`, `-browser-raw`, `-fallow`, `-fallow-raw` | Pass. Browser slice 13 to 3.1 MB, Fallow 23 to 2.1 MB (16.8) |
| 2026-11-27 | P7-2b / G58 | Closed run-root top level enforced by the runtime; fixture copies and test evidence under `unit-artifacts/<unit>/`; Node Network Flow comparisons release inputs after a pass; target-less nested steps stay in their enclosing step; the P7-2a registry entry added | `p7-2b-seg-*` (16 segments and their rechecks), `p7-2-check01` | Pass after the registry fix. `check` root 64 MB with only declared entries (16.9) |
| 2026-11-27 | P7-3 / G59 | Post-graph time measured after G56 to G58; `ci` projected from its retained composition; no remedy needed | `p7-0-split-check`, `p7-2-check01`, `p6-6-ci04` | `check` 11.1 to 4.5 s outside the graph; `ci` projected 30 to about 6 s, confirmed in P7-6 (16.10) |
| 2026-11-27 | P7-4 / G60, G64 | Look-ahead reservation over the whole need chain; estimates refreshed from current runs; pool-aware rank (D42); the entry producer's records declared | `p7-4-check01` to `-check03`, `p7-4-ci01`, `-ci02` (cancelled), `-ci03`, segments | `check` 477 s graph (483 s outer); `ci` 1,219 s graph, first cohorts at 5.8 s (16.11) |
| 2026-11-28 | P7-5a / G62 | Broker PostgreSQL generations on a 4 GiB tmpfs with unchanged durability; resident claim 4,352 MB with no disk volume; baselines retaken on the 47 GiB host | `p7-5-base-check01`, `p7-5-seg-*`, `p7-5-check01`, `-check02`, `p7-5-ci01` | Gate passed on `check` (481 to 447 and 428 s); `ci` 1,167 s with one test fixed after (16.12) |
| 2026-11-28 | P7-5 continuation plan | Traced why G62's gain was modest and what limits next; proposed G65 to G70, P7-5b to P7-5g and D43 to D47 | `p7-5-base-check01`, `p7-5-check01`, `-check02`, `p7-5-ci01`, `p7-5-gen10-check01`, `-check02` | Approved as recommended (16.13) |
| 2026-11-28 | P7-5c / G65 | Topology v17 PostgreSQL profiles; unit generations sized from per-row footprints (estimates v2); the broker sizes each `tmpfs` from its resident claim; `terminate-suite` records `postgres-footprint.json` | `p7-5c-seg-footprint`, `-footprint2`, eight segments | Implemented; gate pending (16.15) |
| 2026-11-28 | P7-5c / G65 gate | D49 shares recorded and folded; sized `check` pair and `ci` | `p7-5c-ci04` (recording), `p7-5c-check01`, `-check02`, `p7-5c-ci05` | Gate passed: no memory-blocked wait, no peak over claim, at least 22 GB available (16.15) |
| 2026-11-28 | P7-5c / G67 | Browser cohorts claim their renderer core; analyzer profiles claim and cap their cores; gosec runs through a single-load driver on gosec v2.30.0; a stale launcher defers a registry it rejects | `p7-5c-ci03` (measurement), parity runs, 13 targeted segments and the three analyzer targets | Pass; targeted only, at the owner's direction (16.16) |
| 2026-11-28 | P7-5b | Generation peaks by profile, service CPU, object-store and direct-owner shares measured; D43 revised to per-row footprints for unit generations; G68 and G69 closed without change | `p7-5b-check01`, `p7-5b-ci01` | Recorded (16.14) |
| 2026-11-28 | P7-5d / G66, G67 | 10 and 12 generations by override; ledger CPU and process CPU sampled; two defects found (G71, G72) | `p7-5d-gen10-check01`, `-check02`, `p7-5d-gen12-check01`, `-check02`, `p7-5d-gen10-ci01`, `p7-5d-pins-rel`, `-none` | Ten: `check` 435 to 405 s, `ci` unchanged; twelve gains nothing; margin holds; eight kept (D50, 16.18) |
| 2026-11-28 | G73 | Spec capacity rows repaired: the `postgres_generation` resource and `postgres_generations` capacity, registry v10, snapshot and override v2, eight PostgreSQL lanes, REQ-803's resident claim; P7-5e closed without a change (G68, 16.14) | `make lint-markdown` | Documentation only |
| 2026-11-28 | P7-5f / G61, G70 | Five browser lanes only, at the owner's direction; browser container I/O and host I/O pressure sampled | `p7-5f-lanes5-ci01`, `-ci02` against `p7-5c-ci05` | `ci` 1,189 and 1,185 s against 1,187 s: CPU token claims bound it; four lanes kept (D52); G70 and P7-5g closed; two-token browser claim proposed (D53, 16.19) |
| 2026-11-28 | P7-5f / D53 | Browser cohorts at two CPU tokens, measured in an uncommitted tree and reverted | `p7-5f-tok2-l4-ci01`, `p7-5f-tok2-l5-ci01`, four segments | `ci` 1,180 s at four lanes and 1,173 s at five, which fails the gate (cohort time +22%, one test race exposed); three tokens stay (16.19) |
| 2026-11-28 | P7-6 / G71, G72 | Host lease spans the unit's lifetime, released by the scheduler with the terminal event; Go and Node project physical claims from the host grant; the capacity override is no longer forwarded to units | `g71-*` (ten segments), `g71-browser-row` (observability check) | Pass; committed `609bd21ac` (16.20) |
| 2026-11-28 | P7-6 validation | Paired `check`, paired `ci`, `release-check`, G63 in normal cache mode | `p7-6-check01`, `-check02`, `p7-6-ci01`, `-ci02`, `p7-6-release01`, `p7-6-g63-warm`, `-unchanged`, `-change` | `check` 427 and 431 s; `ci` 1,194 and 1,190 s; `release-check` 421 s; G63 63 s unchanged and 391 s after a one-line change; the warm-up failed on G74 (16.20) |
| 2026-11-28 | P7-6 / G74 | Service journals read as they stood when opened | `g74-*` (four segments), `g74-journals-off` | Pass; committed `654d908f5` (16.20) |
| 2026-11-28 | Phase 8 plan | Traced the Phase 7 handoff items and the open register rows to their causes; proposed Phase 8 (P8-0 to P8-8, G75 to G84, D54 to D61, A29 to A34) | `p7-6-g63-unchanged`, `-change`, `-warm` and `p7-5f-tok2-l5-ci01` re-read; no new runs | Approved by the owner 2026-11-28 (Section 17) |
| 2026-11-28 | P8-0 / G83 | Register carries G56 to G84; G9, G18, G22, G26 and G38 corrected; ledger rows settled against `main`; unit cache identity given one home in the spec (TH-HARNESS-REQ-807) | `make lint-markdown` | Pass (17.8); documentation only |
| 2026-11-28 | P8-1 / G75, G63 | `make cache-impact`: the cached units a change-set would re-run, from the plan's closures; baseline over the last 150 commits | `p8-1-src-generated`, `-schema2`, `-catalog`, `-surface`, `p8-1-lint-go`, `-scripts`, `-types`, `p8-1-rows`, `p8-1-routing`, `p8-1-contract` | Pass. The P7-6 change-set reports the probe's 138 units; 66 of 150 change-sets invalidate every unit (17.9). `p8-1-src-schema` failed on a test literal under a restricted root, since changed |
| 2026-11-28 | P8-1 / G75, D62 | `explain-run DETAIL=cache`: a run's misses explained by comparing its retained plan with an earlier run's | `p8-1b-src-generated`, `-schema`, `-catalog`, `-surface`, `p8-1b-lint-scripts`, `-types`, `p8-1b-evidence`, `p8-1b-rows`, `p8-1b-routing`, `p8-1b-contract`; read `p7-6-g63-change`, `-unchanged`, `-warm` | Pass. All 138 misses of the P7-6 probe are explained by the one changed file (17.9) |
| 2026-11-28 | P8-2 / G77, D63 | The application test server and the store and owner helpers split into their own packages; two boundary rules; two catalog rows split | `p8-2-boundary`, `-boundary-seed` (seeded, fails as intended), `p8-2-src-catalog-2`, `-generated-2`, `-schema-2`, `p8-2-lint-go`, `p8-2-appserver`, `p8-2-browser-unit`, `p8-2-check01`, `p8-2-full-*` (18 owner slices) | Pass. `check` 427 s, 373 units and 1,900 rows; the 69 rows outside `check` on changed packages pass (17.10) |
| 2026-11-28 | P8-4 / G79, G80 | Service journals under their target (journal event v3); one journal read per summary; immutable, replaced and appended readers; the replaced reader accepts a replacement in progress | `p8-4b-rows-*` (12 rows incl. `native_fixture_lifecycle`), `p8-4b-pg-off`, `p8-4b-browser-row`, `p8-4b-contract`, `p8-4c-src-generated`, `-schema`, `-catalog`, `p8-4-lint-go`, `-scripts`, `-types` | Pass (17.11). `p8-4-rows-harness-evidence_accounting` failed on the new replacement test, which exposed the reader defect, since fixed; `p8-4b-src-generated` and `-schema` failed on a stale render index until regeneration |
| 2026-11-28 | P8-5 / G81, D58 | Candidate lists expose their loading state and the chooser helper waits for it; the open support chooser owns Escape on its trigger | `p8-5-lint-frontend`, `-types`, `p8-5-frontend-unit`, `p8-5-browser-module-workbook`, `p8-5-stress` (`-r01` to `-r10`) | Pass (17.12): 757 frontend unit rows, 9 browser rows, and the chooser row 10 of 10 under mixed load |
| 2026-11-28 | P8-7 / G82, G84, G85 | Analysis verdict reuse measured and not adopted; 31 operations lose their environment strips and their tests clear the names; a umask-dependent planner test fixed | `p7-6-g63-unchanged` re-read; `p8-7-src-*`, `p8-7-lint-shell`, `p8-7b-lint-scripts`, `-types`, `p8-7-rows-*` (31 rows), `p8-7c-real` | 26 of 31 rows passed; the five that nest real runs failed on G85 and three pass after its fix (17.13). The two that nest a full `check` were not rerun |
| 2026-11-28 | P8-6 / G11, G12, D65 | `make test-results-prune` with an authored policy and a local pin list; Go build cache measured | `p8-6-src-*`, `p8-6-lint-go`, `-scripts`, `-types`, `p8-6-rows`, `p8-6-contract`; a real preview | Pass (17.14). The preview plans 160 of 2,007 roots (11.5 of 41.2 GiB) and removes nothing; no removal was run on the real tree |
| 2026-11-28 | P8-3a / G40, G86 | Confinement spike: five real units run through a throwaway Landlock launcher; the hook is reverted. Vitest keys gain the inputs the spike found missing | `p8-3a-go`, `p8-3a-process1`, `-process2`, `p8-3a-vt-*`, `p8-3a-vu-*`, `p8-3a-renderer`, `p8-3a-src-*`, `p8-3a-frontend-unit` | Gate passed (17.15). The renderer sandbox row fails confined, as expected, and is the exempt class |
| 2026-11-28 | P8-3b / G40, G87 to G92, D66 | The read boundary: `cartulary-harness confine`, read sets in every cache mode, broad rows, unkeyed reads, cache registry v5; undeclared reads found and fixed suite by suite | `p8-3b-rows0*`, `p8-3b-backend-unit0*`, `p8-3b-backend-integration-0*`, `p8-3b-frontend-unit-0*`, `p8-3b-check01`, `p8-3b-*-final`, `p8-3b-src-*`, `p8-3b-lint-*`, `p8-3b-contract` | Every suite and segment passes confined after the fixes (17.16). `p8-3b-check01` took 431 s with two operations failing on G89, since fixed; no full run after the last fixes, and none of `ci` or `release-check` |
| 2026-11-29 | P8-3c / G76, G90, G91, D57, D67 | Go closures from `go list` per package with kept answers; the reads directive in Go, JavaScript and TypeScript; Vitest closures follow imports that leave a workspace; the `undeclared_inputs` reason retired; a guard against silent fallback over `ci` | `p8-3c-backend-unit0*`, `p8-3c-backend-store-03`, `p8-3c-backend-process-01`, `p8-3c-backend-integration-01`, `p8-3c-frontend-unit-0*`, `p8-3c-conv-*`, `p8-3c-check01`, `p8-3c-contract` | Pass (17.17). `p8-3c-check01` passed 383 units and 1,902 rows in 433 s, cold and confined. No `ci` or `release-check` run |
| 2026-11-29 | P8-3d / G40, G93 | The blanket unit inputs and the string-literal rule deleted; 99 Go and 26 JavaScript or TypeScript reads directives declare what units read; the Vitest runner's reads declared in its modules | `p8-3d-backend-unit0*`, `p8-3d-backend-store-0*`, `p8-3d-backend-process-0*`, `p8-3d-backend-integration-01`, `p8-3d-frontend-unit-*`, `p8-3d-check01`, `p8-3d-contract` | Pass (17.18). 2 of the last 150 commits invalidate every unit (66 before); `p8-3d-check01` passed 383 units and 1,902 rows in 435 s, cold and confined. No `ci` or `release-check` run |
| 2026-11-29 | D66, D67 / G92 | Row exceptions: the three renderer-sandbox rows keep a narrow key over declared inputs and run unconfined. One `checkout` helper replaces every way Go tests and test support found the repository, in 138 files | `p8-d67-*` (six owner slices), `p8-d67-check01`, `p8-d66-leaf2`, `p8-d67-contract` | Pass (17.19). `p8-d67-check01` passed 384 units and 1,903 rows in 447 s, cold and confined; a `check` after a one-line leaf change took 63 s (122 s before D66). No `ci` or `release-check` run |
| 2026-11-29 | P8-9 / G93 to G98, D68 to D74 | The five residuals reported after P8-3 traced to six gaps and planned as P8-10 to P8-14; the lifecycle timeout traced to an object-store container that never accepted a connection | `p8-3c-backend-integration-01` and `p8-3c-native-fixture` (read, not re-run) | Recorded (17.20). Documentation only |
| 2026-11-29 | P8-10 / G96, D72 | The OpenAPI assembler and compatibility check leave `internal/platform` and become part of their tools' packages; a guard fails on a reads directive in a runtime Go file | `p8-10-openapi`, `p8-10-guard`, `p8-10-compat`, `p8-10-contract` | Pass (17.21). Generated outputs unchanged |
| 2026-11-29 | P8-11 / G93, D69 | Vitest and shell bindings carry their rows' selection (graph and plan v11); the runtime hands the JavaScript row runner its bindings on standard input; no closure holds a catalog file; six tests declare the contract files they read | `p8-11-frontend` (7 refused reads), `p8-11-frontend2`, `p8-11-go3`, `p8-11-contract2` | Pass (17.22). Median change-set work 322 s to 266 s |
| 2026-11-29 | P8-12 / G95, G98, D71, D74 | An owned object-store container has started at first contact (30 s an attempt) and is replaced once if it never accepts a connection; readiness diagnostic v2 states contact, the listener inside the container and the lane's cleanup apart from the probe's; test-failure envelope v5 lets a self-test report its fixture's failure class | `p8-12-unit-browser2`, `p8-12-unit-evidence` (one guard failure), `p8-12-unit-evidence2`, `p8-12-unit-rows2`, `p8-12-integration`, `p8-12-contract`, `p8-12-stress` | Pass (17.23). 10 of 10 stress repetitions; no replacement in 26 real starts; G99 registered |
| 2026-11-29 | P8-13 / G94, D70 | One package provider (`internal/testutil/gopackages`) answers what the Go command builds a package from, for unit closures, runtime-binary inputs and build keys; the store's derivation and key memo and the planner's own are deleted | The equality gate (a direct test run, then deleted); `p8-13-unit`, `p8-13-unit2`, `p8-13-runtime`, `p8-13-server-process`, `p8-13-operator-process`, `p8-13-contract`; five warm one-row slices | Pass (17.24). 11 closures (8,307 files) and 16 keys equal the old derivation's; cached one-row slice 0.55 s; the unchanged `check` not measured |
| 2026-11-29 | P8-14 / G97, D73 | Every closure member has one origin, recorded in plan v12 and reported by `cache-impact` v2 and the cache explanation v2; `make reads-audit` says what each reads directive path adds and, with `RUN=1`, whether it is read; the refusal line names checkout-relative sources and a Vitest row runner's refusals; the one-time review over 155 paths | `p8-14-unit` (one fixture failure), `p8-14-unit3`, `p8-14-contract2`, `p8-14-audit-final`, `p8-14-audit-rest3`, `p8-14-check01` (one failure from a stray binary), `p8-14-surface` | Pass (17.25). 65 paths needed, 21 unused, none stale; no directive narrowed; G100 registered |
| 2026-11-29 | P8-15 / G100 | `restore.spec.ts` imports the fixture process, not the browser facade, and the contract facade re-exports no registry reader; a change to the graph owner or the execution topology re-runs no Vitest unit | `p8-15-planner`, `p8-15-frontend-unit`, `p8-15-restore`, `p8-15-contract`, `p8-15-lint`, `p8-15-surface` | Pass (17.26). 16 units and 117 unit-seconds re-run where 7 to 12 Vitest units did |
| 2026-11-29 | P8-8 / G63, G74, G101 | Phase 8 validation under the Section 9 protocol: paired `check`, four probes in normal cache mode, paired `ci`, one `release-check`; the release inventory stamps no VCS state | `p8-8-check01`, `-check02`; `p8-8-probe-warm`, `-unchanged`, `-leaf` (failed on a probe edit), `-leaf2`, `-hub`, `-tooling`; `p8-8-ci01` (failed one operation), `p8-8-inventory`, `p8-8-ci02`, `-ci03`; `p8-8-release01` | Pass (17.27). `check` 427 s and 429 s; unchanged 62 s, leaf 167 s, hub 386 s, tooling 64 s; `ci` 1,179 s and 1,178 s; `release-check` 428 s |
| 2026-11-29 | D59, D4 / G11 | The retention prune, confirmed by the owner: 206 result roots removed for budget | `make test-results-prune` preview, then with its confirmation; a second preview | Applied (17.27). 13.5 GiB removed; 29.9 GiB in 2,246 roots remain, within the 30 GiB budget |
| 2026-11-29 | Phase 9 plan / G102 to G108, D75 to D79 | The Phase 8 handoff's open items traced to seven gaps and planned as P9-0 to P9-8; the tracker corrected for `f67cebedb` | `p8-8-ci03`, `p8-8-check01` and `p8-8-release01` plans (read, not re-run) | Recorded (18). Documentation only |
| 2026-11-29 | P9-1 / G102 | The work-graph owner (v15) declares a derived selection, the reusable work `ci` runs beyond `check`; the planner takes it from the two compiled graphs; `make test-slice SUITE=beyond-check` runs it | `p9-1-unit`, `p9-1-beyond`, `p9-1-beyond-reverted` (failed as intended), `p9-1-contract` | Pass (18.9). 184 rows and two operations in 108 units, 122 s cold; with the inventory fix reverted the slice fails on the release inventory alone |
| 2026-11-29 | P9-2 / G103, D76 | A confined failure that names no refused file gets a hint line with its diagnostic command, repeated by `explain-run`; `test-slice READ_BOUNDARY=off` runs exact rows or one operation outside the boundary; `test-slice OPERATION=` selects one reusable operation; run manifest v4 states the boundary's mode and evidence readers refuse `off` | `p9-2-op`, `p9-2-op-reverted` (failed as intended), `p9-2-op-diagnostic`; `p9-2-cs`, `p9-2-ea`, `p9-2-rel`, `p9-2-br`; `p9-2-beyond`; `p9-2-contract` | Pass (18.10). With the inventory fix reverted the operation fails confined with the hint and passes with the hint's command; retained runs before this step have manifest v3, which readers no longer accept |
| 2026-11-29 | P9-3 / G104, D77 | The pinned `GOFLAGS` are `-buildvcs=false` and reach every unit through its command environment; four scanner wrappers and the release inventory extend them; ten arguments that repeated the rule are removed | `p9-3-op`, `p9-3-op-unpinned` (failed as intended); `p9-3-cs`, `p9-3-rel`, `p9-3-br`; `p9-3-gosec`, `p9-3-errdecl`, `p9-3-gosec-audit`, `p9-3-vuln`, `p9-3-crypto`; `p9-3-beyond`; `p9-3-contract` | Pass (18.11). The inventory passes confined with no flag of its own and fails with the pin removed; only Go units and store builds ran under the pinned environment before, so the planner now delivers the flags to every unit; the rest of that environment still does not reach operations (G110) |
| 2026-11-29 | P9-4 / G99 | The run summary counts the service startups that needed more than one attempt; the run prints one notice after its status line and `explain-run` lists each; the lines a run prints beside its status have one tested owner | `p9-4-cs`, `p9-4-ea`, `p9-4-services`, `p9-4-contract` | Pass (18.12). The summary section is optional, so the schema ID is unchanged; no real retried startup was observed, and the path is proven on seeded service scopes |
| 2026-11-29 | P9-5 / G106 | Nested registration completes on a hello and the scope's answer; a peer that leaves before that is not registered and leaves no error; the lifecycle channel names its handshake version | 200 repetitions of the nested cases under plain `go test`; 50 under the race detector; `p9-5-cs`, `p9-5-nested`, `p9-5-contract`, `p9-5-boundary` (failed: a P9-4 defect); after the fix `p9-5-cs2`, `p9-5-nested2`, `p9-5-nested3`, `p9-5-boundary2`, `p9-5-contract2` | Pass (18.13). `foreign_owner` failed 62 of 200 repetitions before and none after; the `runtime-boundary` preset exposed a P9-4 defect, a cancelled run that published no summary, which is fixed and proven on the same preset |
| 2026-11-29 | P9-7 / G107 | `make cache-probe` measures the everyday metric from a registry of probe files: a warm-up `check`, then one `check` per probe with a one-line edit that is restored afterwards, also after failure, interruption and a kill | `p9-7-cs`, `p9-7-contract`; `p9-7-probe` (`.warm`, `.tooling`) | Pass (18.14). The tooling probe re-runs 15 of 332 units in 65 s, as in Phase 8; its warm-up is the first full `check` of the Phase 9 tree and passes in 421 s |
| 2026-11-29 | P9-6 gate / G105, G111, D78 | Before the spike, the split's effect was measured from the plan of `p9-7-probe.warm` and the last 150 commits: it would spare the six web source Vitest units in 8 commits, not 41; the larger cause is the runner closure, which holds every generated schema validator (G111) | Plan and history read; nothing run, no code changed | Stopped for an owner decision (18.15) |
| 2026-11-29 | G111 root fix (in place of P9-6) | Validators are compiled one schema at a time; the 14 validating modules in Vitest closures import their validators and 19 modules stop importing the contract facade; the registry by ID moves to its own module | `g111-frontend` (failed: two undeclared reads of the registry), `g111-frontend2`; `g111-cs`, `g111-br`, `g111-ea`, `g111-rel`, `g111-web`, `g111-gen`; `g111-contract`, `g111-boundary`, `g111-beyond`; `g111-check01` | Pass (18.16). Vitest keys hold 19 or 26 validators, not 272; an unrelated schema change re-runs 15 units, 111 unit-seconds, in `check`, not 28 and 821; the boundary caught two fixture modules that loaded the registry by a computed path; `check` passes in 428 s |
| 2026-11-29 | P9-8 | Phase 9 validation under the Section 9 protocol: a browser isolation segment, the paired `check`, the four probes through `make cache-probe`, one `ci` and one `release-check`; Section 3 refreshed | `p9-8-restore`, `p9-8-support`; `p9-8-check01`, `-check02`; `p9-8-probe` (`.warm`, `.unchanged`, `.leaf`, `.hub`, `.tooling`); `p9-8-ci01`; `p9-8-release01` | Pass (18.17), every run at its first attempt. `check` 431 s and 434 s; `ci` 1,186 s; `release-check` 435 s; no refused read and no retried service startup in any run |
| 2026-11-29 | Phase 10 plan | Section 19 written: ten gaps (G112 to G119, with G109 and G110 carried and G105 folded into G115), decisions D80 to D88, amendments A48 to A57. Sized from retained evidence only | Read: `p9-8-ci01`, `p9-8-check01`, `p9-8-release01`, `p9-8-probe.unchanged`, `.leaf`, `.hub`; the last 150 and 600 commits. Nothing run | Proposed; awaits the owner's approval (D80). `make lint-markdown` passes |
| 2026-11-29 | P10-0 / G109, D80 to D88 | The owner approved Phase 10; the spec's `test_slice` command version corrected to `v5` | None | Done (19.8). `make lint-markdown` passes |
| 2026-11-30 | P10-1 / G112, D88 | `cache-impact` v3: classes by owner, `WINDOW`, exclusive cost per origin, candidate closures for every unit kind, floors and the longest unit; the Vitest runner's directive narrowed to its setup files | `p10-1-planner`, `p10-1-planner2`; `p10-1-package.*` (five), `p10-1-reporting`, `p10-1-workbook`; `p10-1-beyond`; `p10-1-contract`, `p10-1-contract2` | Pass (19.9). Gate figures: P10-7 floor 23 s if every kind were reused; P10-8 fails (71% re-run); P10-9 passes (45% to 58% of change-sets re-run no reusable cohort) |
| 2026-11-30 | P10-2 / G118 | One Go package and one version-free validator module per schema; about 900 schema-ID strings in harness code replaced; the literal check in `harness.json_shape_check`; the run-document builder; `postgres_readiness_diagnostic.v3` retired | `p10-2-contract-full` (10 of 61 failed), `p10-2-harness.*` (three failed, two passed), `p10-2-beyond` (discovery only); after the fixes `p10-2-types`, `-cs2`, `-ea2`, `-ga2`, `-rel2`, `-beyond2`, `-contract`, `-ga3`, `-contract2` | Pass (19.10). The first round found six conversion defects, all fixed; a trial run-manifest bump edits four schema-side files and no code |
| 2026-11-30 | P10-3 / G117, D85 | The contract facade removed and its 157 importers pointed at leaf modules; 52 more by-ID calls validate with imported validators; the schema check refuses a facade import and a registry call on a validator's own `schemaID` | `p10-3-planner`, `p10-3-contract-full` (1 of 61 failed), `p10-3-harness.*` (six; one drift from a mid-run edit), `p10-3-beyond` (one failure from a mid-run edit); after the fix `p10-3-assurance`, `p10-3-ga2`, `p10-3-beyond2` | Pass (19.11). The nested real `check` passed; 26 helper calls that take an ID remain a residual |
| 2026-11-30 | P10-4 / G119 | Input types as owner data: the task-surface owner (v5) declares each type's kind and parameters; the JavaScript contract and the Go planner interpret kinds; manifest v17 | `p10-4-planner`, `p10-4-cs`, `p10-4-ga`, `p10-4-contract` | Pass (19.12). A shared case table of 37 values holds for both layers; the row-ID drift between them is gone |
| 2026-11-30 | P10-5 / G110, D86 | Every unit runs under the whole pinned Go environment; the Makefile's five pin copies become a generated include and their drift check goes; analysis wrappers stop repeating `GOWORK` | `p10-5-planner`, `-toolchain`, `-lint-go`, `-backend-boundary`, `-gosec`, `-gosec-audit`, `-vuln`, `-errdecl`, `-user-goenv`, `-beyond`, `-release`; `p10-5-contract` (failed on three fixtures), then `p10-5-pins`, `-cs`, `-ea`, `-contract2` | Pass (19.13). No cgo-only file exists, so analysis sees the same files |
| 2026-11-30 | P10-6 / G113, A53 | One reuse rule in REQ-807 and one home for each fact: the owner's `cache_profile` (v16), a registry of what profiles hold (v6, five profiles), the catalog's `reuse_exception` (v16); `same_run`, declared policies and the scan's dead profile and fields removed; undeliverable declarations fail planning | `p10-6-src-*` (four), `-browser`, `-ea`, `-beyond`, `-contract`; `p10-6-lint-go` and `p10-6-cs` failed on leftovers, then `p10-6b-*` (ten) pass; `p10-6-check01` (437 s, cache off) | Pass (19.14). `check` 332 of 386 units eligible, `ci` 394 of 519, unchanged |
| 2026-11-30 | P10-7 / G114, D82, A54 | Verdicts as reusable outputs; a `snapshot` strategy and `repository_scan` profile; 16 analysis operations and 15 owned-fixture rows reusable (migration and process-exclusive); a characterization row `host_state`; the reference-pack runtime check stops resetting the pinned Go environment | `p10-7-probe-base`; `p10-7-*` (eight), `p10-7b-*` (twenty), `p10-7c-*` (five), failures in 19.15; `p10-7-probe` | Pass (19.15). Unchanged `check` 61.6 s to 45.2 s, gate met; G120 opened |
| 2026-11-30 | P10-9 / G116 | Spike by reading the runner, reporter, runtime and finalizer: the cohort runner loads the whole catalog (G121), the finalizer cannot take a replayed group, residents' inputs and two side-effecting specs need keys or exceptions | None (no change) | Stopped (19.16); back to the owner with a four-stage design |
| 2026-11-30 | P10-10 | Phase 10 validated: a web-leaf probe (probe registry v2), the paired `check`, the probes one at a time, one `ci`, one `release-check`; Section 3 restated; handoff (19.17) | `p10-10-src-schema`, `-src-generated`, `-lint-scripts`, `-cs`, `-contract`; `p10-10-check01`, `-check02`; `p10-10-probe` (refused: the tooling probe's file is modified), `p10-10-probe-unchanged`, `-leaf`, `-hub`, `-web_leaf`; `p10-10-ci01`; `p10-10-release01` | Pass. `check` 428 s and 429 s, `ci` 1,180 s, `release-check` 418 s; unchanged `check` 44.8 s |
| 2026-11-30 | D59 / G11 | The retention prune, confirmed by the owner after Phase 10's handoff: 60 result roots from 2026-11-25 removed for budget, none of them Phase 10 evidence | `make test-results-prune` preview, then with its confirmation; a second preview | Applied (19.17). 2.1 GiB removed; 29.7 GiB in 2,554 roots remain, within the 30 GiB budget |
| 2026-11-27 | P6-1, P6-2 / G48, G52, G53 | Release inventory rows in `ci`; four mode switches removed; one became run-context data, two producer arguments, two reclassified; the diagnostic scan race fixed | `p6-1-*`, `p6-2a`, `p6-2b`, `p6-2c`, `p6-2d`, `p6-2e` (segments), `scan-churn`, `p6-2-check01`, `p6-2-check02` | Pass. `p6-2-check02` passed all 1,899 rows in a 579 s graph; the `mode_switch` role is deleted (15.6, 15.7) |
| 2026-11-25 | P4-4 / G39 | Wait audit: 31 whole-test hang guards derive from the test deadline (`testdeadline`) | `p44-port-*` (16 owner slices, every row holding a converted guard) | Pass. Committed `bdd8f4e1d` |

## 12. Phase 2 Plan — `check` Wall Clock

**Status.** Proposed 2026-11-22, after G24; worked through 2026-11-23. It
supersedes Section 7 for the remaining `check` wall-clock work; Section 7 keeps
the phase-1 history.

| Workstream | Outcome |
| --- | --- |
| W2-0 | Done: plan committed; reference pair 1,022 s and 1,054 s |
| W2-1 (G25) | Done: host disk state, not code; `pg_test_fsync` baseline recorded |
| W2-2 (G3.5, G3.6, G3.9) | Measured, no material gain; reverted or dropped |
| W2-3 (G3.7, G3.4) | G3.7 rejected (recovery binding fence); G3.4 deferred pending G17 |
| W2-4 (G6) | Done: harness-assigned identity and volume-initialized seed images; graph 887 s in `g6-check01` |
| W2-5 (G26, G2) | G26 not worth implementing; four lanes rejected, and rejected again after G6 |
| W2-6 (G7) | Done: memoized scan matcher; post-graph time about 28 s → 8 s |
| W2-7 | Done: `g6-check01` and `g6-check02` passed, graph 887 s and 889 s; Section 3 targets and the gap register refreshed |

Before G6, graph wall on unchanged code ranged 1,022–1,157 s with checkpoint
sync 755–1,156 s. G6 removed almost all of that sync (see the G25
follow-up): graph wall 887 s, checkpoint sync 4 s. `check` is again bound by
heavy-lane test work (2,490 s ÷ 3 ≈ 830 s).

### 12.1 Starting Point

`g24-check01` (warm, diagnostics on, cache off) passed in 1,022 s. The three
heavy lanes were all busy for 946 s, so the wall is heavy-lane work divided by
three plus packing imbalance:

| Component | Value |
| --- | ---: |
| Heavy-lane work | 2,921 s |
| Of which test time | 2,442 s (top 8 rows 1,097 s) |
| Of which PostgreSQL generation acquisition | 354 s (median 19 s per unit) |
| Of which host admission and fixture release | 69 s |
| Makespan above a perfect three-lane split | 42 s |
| Post-graph time (scan and publication) | about 28 s |
| Checkpoint sync, whole run | 871 s (594–692 s in the morning's passing runs) |

Every second removed from heavy-lane work saves about a third of a second of
wall at three lanes. The ≤ 750 s target needs about 800 s less heavy work at
three lanes, or a fourth lane that the disk can sustain.

### 12.2 Principles for Phase 2

The Section 3 rules still apply. In addition:

1. Remove repeated work before adding parallelism. On this host the disk, not
   the CPU, saturates first.
2. A test keeps every assertion. Shared setup is built once from the same
   public operations the test would run, then cloned; anything a test mutates
   is cloned, never shared.
3. One mechanism per concept. Snapshot, clone and seed reuse the harness's
   existing primitives (`SealTemplateDatabase`, `CloneDatabase`, the
   performance-fixture object snapshot) instead of adding parallel ones.
4. Production policy is never weakened to speed tests. Shorter timers enter only
   through harness-owned composition, which the Core specification already
   permits for job timers.
5. Measure every treatment twice. Single-run wall varies by about ±150 s, so
   judge by heavy-lane work and lane occupancy first and wall second.

### 12.3 Gap Remediation

#### G25 — Unattributed I/O regression

- **Evidence.** This morning's passing runs had graph wall 970–996 s and
  checkpoint sync 594–692 s. Every run since `distclean` shows 1,022–1,181 s
  and 871–1,066 s for the same 91 checkpoints. The earlier roots were deleted,
  so nothing can be compared directly.
- **Remediation.** Compare `500e3bdda` with the G23 pin cherry-picked against
  `a5df06952`, twice each. Pre-G23 commits cannot bootstrap: the old pinned
  package is gone upstream. Each run uses a worktree outside the checkout (G20).
  If the bundle is at fault, revert its G8 and G10 parts separately in a scratch
  worktree to isolate them. If both are slow, test the host: record raw `fsync`
  latency with `pg_test_fsync` in the pinned PostgreSQL image, then repeat after
  host-side trim and compaction of the WSL disk image. Fix the culprit, or
  record the new host baseline and move every target with it.
- **Area.** Measurement; implementation if a commit is at fault.
- **Rationale.** Every later saving is 10–70 s; an unexplained 50–150 s drift
  makes them unmeasurable.
- **Long-term benefit.** A recorded disk probe makes later I/O regressions
  attributable in minutes instead of hours.
- **Compatibility.** None.
- **Risk if unresolved.** Savings are misattributed, or a real regression ships.
- **Validation.** Two runs on each side of the bisection reproduce or rule out
  the difference beyond noise. A fix, if any, restores checkpoint sync to the
  morning range. The `fsync` probe result is recorded here.
- **Result (W2-1, 2026-11-23).** Not the code. Side A (`500e3bdda` plus the G23
  pin, the code of the morning's 970 s run) took 1,112 s and 1,144 s with
  checkpoint sync 845 s and 1,012 s (`g25-a-check01`, `g25-a-check02`). Side B
  (`a5df06952` content) took 1,152 s and 1,171 s with 1,000 s and 1,066 s
  (`pack-base-check01`, `pack-rebal-check01`). The slowdown is host disk state.
  Likely mechanism: the root filesystem is mounted with `discard`, so the
  day's roughly 300 GB of deletions were passed to the WSL virtual disk as TRIM;
  later writes land in deallocated space and pay allocation on the Windows host.
  Host baseline with `pg_test_fsync` in the pinned PostgreSQL image, idle host:
  `fdatasync` 2.1 ms per 8 kB write (476 ops/s), `fsync` 3.8 ms, `open_datasync`
  2.0 ms. Remedies are host-side and need the owner: compact the virtual disk
  from Windows after `wsl --shutdown`, or mount without `discard` and trim on a
  schedule. The phase-2 targets are measured against the reference pair
  (1,022 s and 1,054 s); rerun the probe before comparing any later treatment.
- **Follow-up (G6, 2026-11-23).** Most of that checkpoint sync was
  provisioning I/O, not test I/O. Each generation's template-seal checkpoint
  fsynced about 1,433 files that `initdb` and the migration had written: 13–15
  s per generation, 2,614 s of checkpoint time in `w27-check01`. Seeded
  generations receive those files by Docker volume copy, so each seal
  checkpoint now syncs 5 files in about 9 ms. Total checkpoint sync per `check`
  fell from 1,156 s to 4 s (`g6-check01`). The disk state explains why that
  cost varied from run to run; the host remedies above now matter much less.

#### G3.6 — Network Flow transfer re-reads frozen state

- **Evidence.** `TestNetworkFlowIncidentTransferThroughPublicOperations_Integration`
  (254 s) verifies both destinations against side A. Side A stops changing
  after line 158, yet each verification re-reads it: investigation views, three
  tables and about 23 table pages at limit 200. The API allows 500.
  `irCommittedSources` pages at limit 1.
- **Remediation.** Read side A once, after it stops changing, into an immutable
  expectation value and compare both destinations against it. Page table and
  view reads at the API maximum. Keep one deliberately multi-page traversal so
  pagination stays covered. Do not split the unclaimed-destination leg: it
  needs the full bundle, so a split repeats the whole side-A setup and adds
  work.
- **Area.** Tests.
- **Rationale.** Re-reading frozen state is repeated work, not coverage.
- **Long-term benefit.** The row falls under the 225 s packing target, so the
  packer can pair it instead of running it alone.
- **Compatibility.** None. The row ID is unchanged; its estimate is refreshed.
- **Risk if unresolved.** The longest single row keeps setting the heavy tail.
- **Validation.** Identical assertions; a probe that changes one expected value
  fails; row time drops in two checks (estimate 15–30%).

#### G3.7 — Saved-graph restore fan-out

- **Evidence.** `assertFrozenReportingRestores` captures once, then restores the
  same capture 15 times into fresh databases and object-store namespaces:
  resumption, 8 authority faults (one nested) and 5 retained-input corruptions.
  appsupport has no "restore once, clone per target" helper.
- **Remediation.** Add one appsupport helper. It restores a capture once,
  seals the database (`SealTemplateDatabase`) and the object namespace,
  then gives each target a database clone (`CloneDatabase`,
  `RetireClonedDatabaseT`) and its own copy of the objects. Reuse the
  performance-fixture object snapshot (`sealObjectSnapshot`,
  `restoreObjectSnapshot`) by moving it to shared test support, with one owner,
  rather than writing a second copier.
- **Area.** Test support (appsupport, pgtest, performance-fixture support);
  tests.
- **Rationale.** Cloning is the harness's existing isolation primitive; fifteen
  identical restores add nothing.
- **Long-term benefit.** Recovery fault probes, including the ATT&CK recovery
  test's three, can use the same helper.
- **Compatibility.** The object-snapshot code moves package; its single caller
  moves with it.
- **Risk if unresolved.** Every new fault target adds a full restore.
- **Validation.** Every fault still produces its expected outcome. An isolation
  probe shows one target's mutation is invisible to the next, for both database
  and objects. Row time drops (estimate 30–50% of 84 s).

#### G3.4 — ATT&CK fixture cost

- **Evidence.** Each test builds its own signing context with random keys, so
  identical packs get different digests. Tests import the 95 MB pack two or
  three times (the lifecycle "replay" uses a new `client_txn_id`, so it is a
  full second import); recovery restores it four times; reporting imports it
  once for setup only. Each import writes about 40,853 index rows in several
  hundred transactions.
- **Remediation.**
  1. One deterministic signing context per test process: keys derived from a
     fixed seed and `now` pinned to one second through the existing
     `ReferencePackClock`. Pack bytes are memoized per dataset and version.
     Tests that assert key or expiry behavior keep explicit contexts.
  2. For tests whose subject is not import (reporting composition preview,
     incident-bundle source setup, recovery setup), import once per package
     process into a sealed template database plus a read-only pack-storage
     snapshot, and clone per test with the G3.7 helper.
  3. Owner review of redundant passes: decide whether the lifecycle "replay"
     should assert receipt replay (same `client_txn_id`) or a second import; move
     recovery's three fault probes onto the G3.7 helper.
- **Out of scope.** COPY-based index writes would speed production imports
  too, but batching is product behavior under the reference-pack NLSpec. Raise it
  with that owner separately.
- **Area.** Test support (`reference_data/testsupport`,
  `referencepackfixture`); tests.
- **Rationale.** Identical inputs should yield one artifact; setup that is not
  under test should be built once.
- **Long-term benefit.** New reference-pack tests start from a snapshot instead
  of adding a 20–40 s import each.
- **Compatibility.** None for product code.
- **Risk if unresolved.** ATT&CK rows stay contention-sensitive (81–151 s
  spreads) and keep growing with pack size.
- **Validation.** Container digests are identical across tests in one run.
  Each changed test keeps its assertions. Owners' targeted rows pass. Heavy
  time for the four ATT&CK rows drops (estimate 60–120 s in total).

#### G3.9 — Production job timers in fault tests

- **Evidence.** `server.Options` has no job-policy field;
  `runtime_assembly.go` hard-codes `ProductionRuntimePolicy()` (5 s recovery
  scan, 5 s and 30 s retries) for manager and runner. Fault tests wait on these
  real timers (about 45 s in `current_workflows`, 12–15 s in incident bundles).
  Core 01 makes the values normative and says "Tests MAY inject shorter values
  through harness-owned composition; deployment configuration MUST NOT redefine
  these values."
- **Remediation.** Add one composition field, `server.Options.JobPolicy`, where
  nil means the production policy; it drives both manager and runner.
  appsupport sets a short policy only for fault tests that exercise retry or
  recovery and do not assert production cadence. Replace the tests that reach
  the unexported dependency hook with this field.
- **Area.** Implementation (`internal/app/server` composition, appsupport);
  tests. No specification change.
- **Rationale.** The seam the specification already permits, in one place,
  instead of per-test workarounds.
- **Long-term benefit.** Fault tests run at test speed without touching
  production defaults.
- **Compatibility.** None. `cmd/server` never sets the field.
- **Risk if unresolved.** Each new fault test adds 5–35 s of idle waiting.
- **Validation.** A composition test proves deployment configuration cannot set
  the policy and that nil yields production values. The existing manager tests
  still assert the production values. Fault tests keep their classification
  assertions and get faster.

#### G3.5 — Duplicated plain sources

- **Remediation.** Share one plain source across the reporting, embedded and
  main flows of
  `TestIncidentReferenceCatalogSurvivesUnavailablePackRoundTrip_Integration`.
- **Area.** Tests. **Benefit.** Estimate 10–20 s. **Compatibility.** None.
- **Validation.** Same assertions; row time.

#### G6 — Seeded PostgreSQL generations (replaces the earlier G6 plan)

- **Evidence.** Every exclusive generation runs `initdb`, roles, template
  creation, the full migration chain, seal and checkpoint. That is a median of
  19 s per heavy unit, 354 s of heavy work and about 1,800 s per `check` across
  89 generations. Everything is discarded at retirement. Attachments are keyed
  by PostgreSQL's `system_identifier`, which a copied or seeded data directory
  would share. `ProvisioningDigest` and `TemplateDigest` already identify
  everything a seed depends on.
- **Remediation.**
  1. **Generation identity (G6a).** Each generation receives a harness-minted
     identity at initialization, recorded in the cluster and verified on
     attach. Attachments bind it instead of `system_identifier`. This is a
     prerequisite for seeding and also removes a hidden dependency on `initdb`.
  2. **Seed image (G6b).** Build one immutable seed image per `TemplateDigest`.
     It holds an initialized, role-provisioned, migrated, sealed and
     checkpointed data directory at a PGDATA path outside the base image's
     declared volume, so containers start copy-on-write. The full migration
     chain runs in the seed build, which is the owner proof that line 840 of the
     NLSpec requires; checksums and every durability setting are unchanged.
     Exclusive generations start from the seed, set their identity, and publish
     the already-sealed template. There is no per-generation `initdb` or
     migration path left to maintain.
  3. **Ownership.** The seed is a content-addressed build artifact owned by the
     readiness cache. It is verified on each use (the G22 rule), labelled for
     cleanup, and never holds live data. It is not an allocation retained
     across runs (NLSpec line 760); the specification must say so explicitly.
- **Alternatives rejected.** Copying a data directory per generation adds I/O
  on a disk-bound host and still needs G6a. Prefetching generations ahead of the
  lane moves work instead of removing it, and resembles the asynchronous
  replenishment the NLSpec forbids.
- **Area.** Specification (A3, rewritten: REQ-804 and REQ-811 identity, seed
  provenance, artifact ownership); implementation (`pgtest` owned cluster,
  `testservices`, attachment registry, readiness cache); tests.
- **Rationale.** The migration chain is deterministic for a digest; running it
  89 times per `check` proves nothing the first run did not.
- **Long-term benefit.** New migrations stop multiplying every generation's
  start, and PostgreSQL lanes free sooner, which also helps ordinary units.
- **Compatibility.** The attachment identity cuts over; attached sessions with
  the old identity are rejected and rebuilt. The image gains a cleanup
  registration.
- **Risk if unresolved.** Startup grows with every migration, multiplied by
  every exclusive unit.
- **Main risk of the fix.** Write performance on the overlay filesystem
  (copy-up on first write of each relation file). A spike measures it before
  adoption; if it hurts, populate a named volume from the seed instead and
  measure again.
- **Validation.** Median exclusive acquisition ≤ 6 s. The REQ-804 acceptance
  checks for template and clone isolation and durable WAL progress pass. The
  migration owner keeps its full-chain proof. Two checks show heavy-unit
  acquisition below 100 s in total.
- **Implementation (2026-11-23).** Amendment A3 landed in REQ-804, REQ-811
  and the two clarifications. In `internal/testutil/pgtest`:
  - *Identity (G6a).* Each startup attempt mints a positive 63-bit decimal,
    passes it as `-c cluster_name=…` outside the provisioning digest, and
    rejects a server reporting another value. Attachment and drop observation
    read `current_setting('cluster_name')` instead of `system_identifier`.
  - *Seed (G6b).* `seed.go` resolves `cartulary-postgres-seed:<TemplateDigest>`
    under a host-wide lock: shared to use, exclusive to build, prune or reclaim
    builders. The builder is an ordinary fresh `startOwned` cluster with PGDATA
    outside the declared volume. It runs cluster prerequisites, creates and
    migrates the template without sealing it, deletes its TLS files and init
    script, and shuts down cleanly. Then it is committed with a digest label,
    and inherited Testcontainers labels are blanked so no reaper can claim the
    image. Generations start from the image ID with an anonymous volume over
    `/pgseed`. A generation renames the seed template to its own template name
    under catalog admission (same ownership ledger and creation event), then
    seals it. Builds keep three seeds and never fail startup on pruning.
  - *Corrections found while testing.* A sealed seed template is marked
    `IS_TEMPLATE`, and PostgreSQL refuses to drop it, so disposing a failed
    publication left it behind. The seed now carries an unsealed migrated
    template, and sealing stays per generation.
  - *Measured.* Seed layer 78 MB; first build about 10 s on an idle host.
    Seeded generation through the broker acquired in 1.0 s
    (`g6-slice-pg01`). Two owned seeded generations started, adopted,
    cloned and closed in 3.5 s.

#### G26 — Packing omits generation acquisition

- **Evidence.** Heavy cohorts are packed against 225 s using row estimates plus
  a 5 s Go startup allowance. The closed lifecycle-estimate set has no
  PostgreSQL generation acquisition, so about 19 s per heavy unit is invisible
  to packing and ranking.
- **Remediation.** Add `postgres_generation_acquire` to the closed
  lifecycle-estimate set. The packer reserves it once per exclusive cohort, as
  the specification already does for browser acquisition. Re-derive the value
  after G6, and refresh row estimates from two qualified runs after W2-2 and
  W2-3.
- **Area.** Specification (lifecycle estimates beside REQ-865); machine input
  (`lifecycle_estimates_ms`); implementation (compiler packing); tests.
- **Rationale.** Packing should charge every cost the cohort pays exactly once.
- **Long-term benefit.** Balance stays correct as acquisition cost changes.
- **Compatibility.** Cohort composition and unit IDs change; this is planning
  data only.
- **Risk if unresolved.** Cohorts overrun the target, and the tail stays uneven.
- **Validation.** The estimate audit reports no `over_packing_bound`; makespan
  above a perfect split ≤ 20 s in two checks.
- **Decision (2026-11-23).** Not implemented. Acquisition costs about the same
  for every heavy cohort, so charging it changes no longest-first order among
  heavy units, and charging it in packing only makes cohorts smaller, which adds
  generations that each pay about 19 s. The remaining 33–49 s imbalance is
  granularity, and G6 shrinks the per-cohort overhead directly. A14 is
  withdrawn.

#### G2 (revisited) — Heavy lane count

- **Remediation.** After G25 is settled and W2-2 to W2-4 land, run three lanes
  against four (capacity override), twice each. Adopt four as the default only
  if graph wall improves beyond noise, checkpoint sync stays within 20% of the
  three-lane runs, and no cleanup or deadline failure appears (the G19 pattern).
- **Area.** Measurement; specification §10.2 default if adopted (A15).
- **Risk.** Disk saturation turns speed into flakiness, as G5b showed.
- **Validation.** The acceptance criteria above, recorded with run IDs.
- **Result (2026-11-23).** Rejected; A15 is not adopted. Four lanes by override
  (`g2-lane4-check01`, `g2-lane4-check02`): graph 1,029 s and 1,052 s against
  1,022 s and 1,054 s on three lanes. Heavy work rose from 2,921–3,027 s to
  3,509–3,659 s (runner time alone 2,494–2,607 → 2,940–2,955 s), so the fourth
  lane's capacity went to contention. Each run also failed one unit on a
  contention timeout (`extension_transaction_timeout` in
  `TestNetworkFlowPublicDefaultLimitsCommitAcceptedRowLimit`; an operator
  process killed on its deadline in `TestCanonicalOperatorRestoreBundle_Process`).
- **Re-measured after G6 (2026-11-23).** Still rejected. The first run predated
  W2-4, contrary to the plan's sequencing, so it was repeated once G6 removed
  the checkpoint I/O (`g2b-lane4-check01`, `g2b-lane4-check02`). Graph 874 s
  (pass) and 825 s (2 units failed, so the wall is not comparable) against
  887 s and 889 s on three lanes. Heavy work rose from 2,490–2,537 s to
  3,019–3,026 s (runner 2,379–2,407 → 2,804–2,806 s); checkpoint sync stayed
  at 4 s. The same two tests failed together in the second run: the import's
  second source pass took 24.1 s instead of 5.3 s before
  `extension_transaction_timeout`, and the operator restore process was killed
  on its deadline (exit −1). The disk is no longer the constraint: heavy units
  slow each other on CPU and time-bounded work, so the fourth lane gains
  nothing beyond noise and makes two fixed-deadline tests flaky.

#### G7 (done, uncommitted at writing) — Secret scan

- **Profile (`g24-check01` root, 229 MB, 4,404 files).** The scan took 22.3 s;
  the 177 MB event log took 16.6 s, and 16.5 s of that was the syntactic
  matcher alone. Per-secret `bytes.Contains` was negligible, so the planned
  worker pool and multi-pattern automaton would have missed the cost: one large
  file dominates, and the matcher ran at about 10.7 MB/s.
- **Remediation.** The matcher was a Thompson NFA simulation walking the
  program for every rune. It now memoizes each step as a lazily built DFA
  whose states are exactly the Thompson counter sets, with a per-matcher bound
  of 2,048 states that clears on overflow. Memoization is exact because the
  policy's only assertions are end-of-text (`$`), which depends on the current
  rune alone. A program with any assertion that reads the previous rune keeps
  the Thompson path. Code: `scan_syntax_linux.go`; no specification change
  (REQ-600 already permits it).
- **Validation.** A differential subtest feeds 6,000 seeded inputs built from
  the policy's tokens, marker fragments, multi-byte and invalid UTF-8 through
  both paths at random chunk boundaries and requires identical verdicts. A
  mutation that drops half the pending counters fails it. The existing scan
  subtests pass (row `harness.evidence_accounting.behavior.native_session`),
  and `lint CHECK=go` passes. The same root now scans in 0.72 s instead of
  21.7 s, so every graph target saves about 21 s of outer wall.

### 12.4 Workstreams

```text
W2-0 ─> W2-1 ─┬─> W2-4 ──┐
              ├─> W2-2 ──┼─> W2-5 ─> W2-7
              └─> W2-3 ──┘
W2-6 (independent) ───────────────> W2-7
```

#### W2-0 — Land and baseline

- **Scope.** The phase-1 work and this plan.
- **Status.** The owner landed the work before this step:
  - `a5df06952` (pushed) bundles G8, G10, the G19 retirement event, the G20
    `spawnSync` fix, G21, G22 and G23;
  - `fb5c7b63d` holds G24 and the G14 estimates.

  The published bundle is not rewritten; W2-1 isolates its parts instead. This
  plan is the remaining commit.
- **Steps.** Commit this plan; take two warm diagnostic `check` runs on the
  landed code as the phase-2 reference (`g24-check01` ran on the same executable
  source and counts as the first).
- **Dependencies.** None.
- **Exit criteria.** Clean tree; two reference runs recorded in Section 11.
- **Result.** Complete. The plan is committed as `dd8dfdd62`, and the reference
  pair is `g24-check01` (1,022 s) and `w20-ref-check02` (1,054 s), with
  checkpoint sync of 871 s and 975 s.

#### W2-1 — Attribution

- **Scope.** G25. Optional enabler: G17 (subtest timings) if the owner settles
  its naming rule, because it makes W2-2 and W2-3 measurable inside tests.
- **Dependencies.** W2-0.
- **Risks.** Host noise; mitigate with two runs per side and the `fsync` probe.
- **Exit criteria.** Cause identified and fixed, or a host baseline recorded
  and Section 3 targets restated against it.

#### W2-2 — Test-local heavy fixes

- **Scope.** G3.6, G3.5, G3.9.
- **Dependencies.** W2-0. Can run alongside W2-1; measure after it.
- **Risks.** Lost coverage; every change keeps its assertions and gets a
  mutation probe.
- **Exit criteria.** Owners' targeted rows pass; heavy work down by at least
  100 s across two checks.
- **Result (2026-11-23).** Not met; both changes reverted after measurement.
  Isolated rows against clean `HEAD` (`w22-before-imports02`,
  `w22-before-nfport02` against `w22-imports01`, `w22-nfport01`):
  - G3.6, capturing side A once at limit 500: `network_flow_portability`
    177.9 s → 174.8 s.
  - G3.9, advancing the recovering server's clock to the persisted retry
    instant: `current_workflows` 169.3 s → 175.3 s. Closing and restarting the
    server already outlasts the 5 s retry delay, so the job was due anyway.

  The code-reading estimates (15–30% and about 45 s) were wrong: exports,
  imports, restores and server starts dominate these rows, not re-reads or
  timers. G3.5 was dropped before implementation: the reporting source needs
  template packs, so sharing would save one server start (about 3 s). D7 is not
  needed.

#### W2-3 — Shared fixture support

- **Scope.** G3.7 helper, then G3.4.
- **Dependencies.** W2-0; G3.4 step 2 needs the G3.7 helper.
- **Risks.** Shared state leaking between tests; the isolation probe is
  mandatory.
- **Exit criteria.** Identical ATT&CK digests within a run; isolation probes
  pass; heavy work down by a further 80 s or more.
- **Result (2026-11-23).** Not started; both items stopped on evidence.
  - G3.7 is rejected as designed: a restored target records binding digests
    for its database, object store, pack storage and export outputs
    (`recovery_target_state`), which the server checks at startup. A database
    clone has a different binding, so clone-per-target would need a bypass of a
    recovery safety fence.
  - G3.4 is deferred. Signing cost is mostly hashing and archiving 95 MB
    (about a second per build), and the import-snapshot saving is an unmeasured
    code-reading estimate of the kind W2-2 just disproved. Resume it only with
    per-subtest timings (G17) showing import time inside the ATT&CK rows.

#### W2-4 — Seeded generations

- **Scope.** G6a, then a G6b spike, then G6b.
- **Steps.** Spike: build one seed by hand and measure container start and an
  I/O-heavy test on overlay against a fresh generation. Then rewrite A3, land
  G6a with its attachment cut-over, then G6b.
- **Dependencies.** W2-1 (stable baseline); decision D6.
- **Risks.** Overlay write cost; attachment cut-over breaking attached
  sessions. Mitigate with the spike and with rejection, not translation, of old
  attachments.
- **Exit criteria.** G6 validation met; REQ-804 acceptance checks pass.
- **Spike result (2026-11-23, idle host, pinned PostgreSQL image).**
  - Fresh container (entrypoint `initdb`) is ready in 1.5 s warm (4.1 s cold).
    A seed with PGDATA outside the declared volume starts in 0.56 s.
  - Copy-on-write seed: rejected. On the overlay filesystem a template clone
    took 6,669 ms against 205 ms on a volume, and a 200k-row insert with
    checkpoint 6,227 ms against 740 ms. Copy-up of whole relation and WAL
    files on first write makes every test clone slow.
  - Volume-initialized seed: viable. An anonymous volume mounted over the
    seed's data path is filled from the image at create (84 MB synthetic data
    directory). Ready in 0.70–0.96 s, clone 244 ms, and writes match a fresh
    volume in alternating trials (417–467 ms against 440–484 ms).
  - Projection: each generation skips `initdb`, roles, template migration
    (median 9.8 s under load), seal and checkpoint, about 10 s per generation,
    so roughly 170–200 s of heavy work and about 60 s of wall.
  - G6b therefore uses volume initialization; Docker's copy replaces
    `initdb` and the migration's writes, so per-generation I/O stays about
    the same.

#### W2-5 — Scheduling

- **Scope.** G26, estimate refresh, then the G2 lane experiment.
- **Dependencies.** W2-2, W2-3 and W2-4, so estimates reflect the new costs.
- **Exit criteria.** G26 validation met; lane-count decision recorded with
  evidence.

#### W2-6 — Post-graph

- **Scope.** G7.
- **Dependencies.** None.
- **Exit criteria.** Same verdicts on the redaction and scan fixtures;
  post-graph time ≤ 15 s.

#### W2-7 — Validation and handoff

- **Steps.** Two final diagnostic `check` runs; Section 3 targets updated with
  the outcome; amendments adopted with projections regenerated; test-ops skill
  recipes updated only if public commands changed; tracker and memory updated.
- **Exit criteria.** Every gap above closed or explicitly deferred with data.

### 12.5 Expected Effect

Estimates, before measurement; heavy-work savings convert to wall at about
one third.

| Lever | Heavy work saved | Wall saved |
| --- | ---: | ---: |
| G25 | — | 0–150 s, unknown |
| G3.6, G3.5, G3.9 | 100–160 s | 35–55 s |
| G3.7, G3.4 | 80–160 s | 25–55 s |
| G6 | about 220 s | about 70 s |
| G26 | — | 10–20 s |
| G7 | — | about 13 s, outer only |
| G2, four lanes | — | unknown; up to about 240 s if the disk holds |

Without G2 and G25 the expected graph wall is about 820–880 s. Reaching
≤ 750 s needs either a fourth lane the disk sustains, or G25 recovering the
morning's I/O headroom.

Measured: G6 alone saved about 800 s of heavy work and brought the graph wall
from 1,022–1,157 s to 887–889 s, far above its estimate, because it also
removed the provisioning checkpoint I/O behind G25. G7 saved about 20 s outside
the graph. The other levers gave nothing measurable or were rejected, including
four lanes after G6.

**Phase 2 closed (2026-11-23).** Every Section 12 gap is closed or deferred
with data. `check` (887–889 s graph, about 900 s outer) misses the 750 s target
by about 140 s. It is bound by heavy-row test work (about 2,500 s ÷ 3 lanes),
not by provisioning, admission, the disk or the post-graph scan. The remaining
lever is that test work itself. [G17](#g17--heavy-lane-critical-path-attribution-and-contention)
now holds the plan: bound operations to their CPU claim, derive process-test
hang guards from the test deadline, retain per-subtest timings, then test
I/O. Outside wall clock, open items are G9 stage 2 (run root 242–249 MB, event
log 178–185 MB), G15, G16, G11, G12 and G13.

Update after G17a and G17b (2026-11-23): the process-test guards landed; the
operation CPU bound did not remove the CPU bursts and was not adopted; four
lanes failed a third time. Disk stall, not CPU, is the contention that the
failing tests hit, so G17c and then G17f come next. G17 has since closed (Section 5): G17c, G17g and A18 landed, A17 was withdrawn, and G27 and G28 hold what remains.

### 12.6 Amendments and Decisions

| ID | Section or requirement | Change | Gap |
| --- | --- | --- | --- |
| A3 (rewritten) | REQ-804, REQ-811; line 760 clarification | Harness-assigned generation identity; exclusive generations start from a content-addressed seed proven by a full-chain build; the seed is an immutable build artifact, not a retained allocation | G6 |
| A14 | Lifecycle estimates beside REQ-865 | `postgres_generation_acquire` joins the closed set and is reserved once per exclusive cohort | G26 |
| A15 (conditional) | §10.2 capacity table | Heavy lanes default 4, only if the G2 criteria hold | G2 |

| ID | Decision | Needed by | Recommendation |
| --- | --- | --- | --- |
| D6 | Approve rewritten A3 and the seed-image approach after the spike | W2-4 | Approved 2026-11-23 and implemented |
| D7 | Add `server.Options.JobPolicy` (product composition) | W2-2 | Approve; Core 01 already permits it |
| D8 | Lifecycle "replay": receipt replay or second import | W2-3 | Reference-data owner decides; keep whichever the NLSpec claim names |
| D9 | Commit plan for the uncommitted work | W2-0 | Logical commits, so W2-1 can bisect |
| D10 | Four-lane adoption criteria | W2-5 | As stated under G2 |

## 13. Phase 4 Plan — Daily `check` and `ci`

**Status.** Approved 2026-11-25; done 2026-11-27 (P4-7, 13.16). The owner approved
D11–D16 as recommended on 2026-11-25; D17 is decided by the 13.7 gate after
P4-5. Progress is recorded per workstream in 13.5 and Section 11. The owner set the priority. Developers use
`check` and `ci` to validate everyday changes, so their wall time and
stability come before `release-measure`, which runs rarely. Each component is
improved and measured first. Changes that make phases run concurrently (G31)
come last, because overlap can introduce instability that targeted tests do
not show.

### 13.1 Current State

**Evidence.** The profiles come from `check` `20261124T193704Z-p20922`
(605 s, pass) and `ci` `20261125T160715Z-p42612.ci` (1,660 s, pass). Neither
ran with diagnostics, so they are read from the phase events in
`unit-events.ndjson`; Section 11 lists the runs behind the ranges. The host is
as in Section 1: 24 logical CPUs and 19 CPU tokens.

`check` units by class. Unit time runs from `started` to `completed`, so it
includes host admission.

| Class | Units | Unit time | Runner | Host admission | Cache |
| --- | ---: | ---: | ---: | ---: | --- |
| PostgreSQL-backed Go | 109 | 5,495 s | 1,819 s | 3,380 s | Never (by spec) |
| Heavy-lane Go | 15 | 1,599 s | 1,509 s | 30 s | Never (by spec) |
| Plain Go | 186 | 837 s | 801 s | 1 s | 182 eligible |
| Vitest | 13 | 463 s | 462 s | 0 s | Eligible |
| Operations | 43 | 420 s | 415 s | 0 s | 2 eligible; builds are not |

`ci` runs 502 units: the same classes, a few more Go units and operations,
and 29 browser groups with 4,125 s of unit time.

**What bounds `check` (605 s).**

- *0–430 s: PostgreSQL generations.* In every 30 s sample from 30 s to 390 s,
  7–9 PostgreSQL units waited in host admission while 6–8 ran tests. The
  logical layer admits 16 PostgreSQL units: the capacity is 16 and each unit
  claims one lane. Host admission charges each unit's own lane and again its
  resident generation's lane (`physical_resource_claims.postgres` in the
  topology manifest), so only 8 run. Units that use the object store are
  charged the same way: 8 lanes, 2 per unit, so 4 at a time. Units waiting in
  host admission keep their CPU tokens. All 19 tokens were claimed for 435 s,
  and plain Go units waited 30,091 unit-seconds for one.
- *0–604 s: the three heavy lanes.* There are 15 heavy units with 1,599 s of
  work. An even split is 533 s, longest first on the actual durations is
  544 s, and the heavy lanes finished at 604 s. Heavy units start in estimate
  order, but the estimates range from 9% under to 2.5 times the actual time.
  A unit estimated at 221 s that ran 89 s started first. The longest unit (`network_flow_portability`, 193 s,
  estimated 176 s) started at 260 s.
- *After 450 s,* only heavy units run, three and then one.

**What bounds `ci` (1,660 s).**

- *Builds.* Renderer installation (76 s) and then the server harness (56 s)
  run every time (cache policy `none`). The browser chain becomes eligible at
  134 s.
- *Starved critical path.* The four browser lane heads started at
  504–540 s. Each browser group claims 2 CPU tokens, 2 PostgreSQL lanes and an
  object-store lane at once. First-fit backfill gives every freed single token
  to a ready Go unit, the G29 starvation. The spec already forbids this:
  "Noncritical policy work MUST NOT starve the functional critical path."
- *Fixed browser lanes.* From 504 s to 1,659 s the browser groups run on four
  lanes fixed at plan time. The lanes were busy 969, 1,096, 1,155 and 904 s,
  against an even 1,031 s. The planner packs longest first by estimate, and
  the estimates are about twice the actual time (actual/estimate 0.26–0.82,
  median 0.5). Lane 4 sat idle for the last 244 s.
- *Idle host.* From 690 s, six or fewer units run; from 1,110 s, four or
  fewer. From 690 s, at most five PostgreSQL-backed units run, browser
  groups included.

**Cache in daily development.** `check` and `ci` default to cache mode
`normal`.

- In `check`, 197 of 367 units are cache-eligible, with 1,300 s of the
  8,814 s unit time. The 124 PostgreSQL-backed units (7,095 s) are
  ineligible: Section 8.3 of the NLSpec keeps "stateful tests, lifecycle,
  migration assertions, browser work, measurement, cleanup, destructive
  safeguards ..." uncached. The builds are ineligible too (policy `none`).
- The five `check` runs of 2026-11-24 were on successive commits, and each
  hit 0 or 1 units. No eligible unit kept its input digest from one commit to
  the next. The `test_rows` profile puts these paths in every closure, 1,092
  files in all: `tools/harness/**`, `tools/schemas/**`, `tools/generate*`,
  `contracts`, `configs`, `scripts`, the Makefile and the task-surface files.
- Over the last 150 commits:
  - 101 touched those paths and invalidated a median of all 197 eligible
    units;
  - 9 product-only commits invalidated a median of 3;
  - 40 documentation-only commits invalidated none.
- *Simulation for PostgreSQL-backed rows.* This uses the planner's closure
  rule (selected packages and their repository-local imports). The closures
  reach a median of 344 local packages, because integration tests compose the
  whole server. In the last 800 commits there were 37 product-only Go
  commits. Under a content-addressed key, those would rerun a median of 10 of
  the 124 units (about 700 s of the 7,095 s) and a mean of 51. Two in five
  would still rerun 92–124.

**Run roots.** A `check` root is 212 MB, 190 MB of it the event log (112,286
wait-segment pairs, G9 stage 2). A `ci` root is 567 MB, with a 345 MB event
log.

### 13.2 Stability Record

`ci`, eleven runs from 2026-11-24 to 25, three passed. The release-qualification
tracker has the detail on each failure.

| Run | Failure | Cause | Resolution |
| --- | --- | --- | --- |
| `-p34171` | NF-REQ-171a: the 250,000-row commit exceeded its 30 s budget | Capacity margin under load | Row-key migration and single-pass apply; the row now takes 16 s alone |
| `-p60919` | Release readiness contract | Test runner: a module-level scenario starved by a synchronous test | Registered async test |
| `-p89370` | Membership management live pages | Product race in paging after a confirmed write | Controller waits for the follow-up access check |
| `-p92912` | State-admission result precedence | Test fixture built inside a 1 s validation deadline | Fixture built before admission |
| `-p12690` | UI review stop; renderer sandbox Mermaid bundle | Lifecycle window; for the renderer, a concurrent forced rebuild republished the receipt under the running test (found in P4-2, 13.12) | Stop waits for the owner; UI review left `ci`; renderer reuse makes repeated builds republish the same installation (G37) |
| `-p61824` | Entity Find editing | Test pressed Enter while a rescan disabled navigation | Waits for the status first |
| `-p44999` | IR corpus import: the timeline apply job stalled for 30 s | Unknown | Stall diagnostics |
| `-p97887` | Backend module boundary check | Static rule broken by the stall diagnostics change | Package restructured |

- **Seven of the eight failing runs were load-dependent.** Each row passed
  alone, and each failure was a real defect in the product, a test or test
  support, not noise. Load is what exposed them, so the load stays.
- **Each one cost a `ci` run of about 28 minutes to find.** In three runs the
  failing browser test stopped its cohort, so 26, 37 and 6 other tests
  reported `infrastructure_failed` without running.
- **Every reproduction was manual:** the row alone, then beside 48 CPU-bound
  processes.
- **`check`.** Six of the seven Go-planned runs passed; the seventh failed on a
  real privilege defect in a new migration. Phase 3's load-sensitive
  Network Flow row limit has not failed since the single-pass apply.

### 13.3 Constraints

- **Coverage.** No row is removed, made `explicit_only` or narrowed to save
  time.
- **Isolation.** Every PostgreSQL unit keeps its dedicated generation, and
  every browser group its stack. No change introduces shared mutable state.
- **Reliability.** No retries: Playwright retries are already refused, and no
  Go rerun is added. No durability change (REQ-804). A timeout changes only by
  deriving it from the test deadline or an observable state. A cache hit must
  prove its whole key; any doubt is a miss.
- **Capacity is a physical stability limit.** Raising it needs the paired-run
  gate in 13.7.
- **Order.** Components first (P4-1 to P4-4), then the scheduler's structural
  fix (P4-5), then overlap (P4-6).
- **Verification** follows the owner's rules: targeted rows for each change;
  one diagnostic `check` when scheduling or capacity changes; paired runs only
  to adopt a gap; `ci` only when a change affects browser or `ci`-only work,
  with the reason stated; no release reruns in this phase.

### 13.4 Gap Detail

#### G30 — One admission authority, capacities stated once

- **Evidence.** 13.1: about 8 PostgreSQL units hold CPU tokens and logical
  lanes while they wait in host admission for 430 s of every `check`.
- **Fix.** Stage 3 of the work-graph tracker. One ledger decides admission
  over a unit's claims and its residents together, and a unit takes no token
  until every claim, its generation included, is available. Each capacity
  names the physical thing it bounds and is charged once per resident:
  `postgres_generations` 8 (today's effective limit of 16 lanes charged
  twice) and object stores 4. Physical concurrency is unchanged, so the disk
  load is unchanged. G16's 50 ms polling is redesigned with it: waiters wake
  on release.
- **Expected effect.** Little on `check`, which the heavy lanes and the eight
  generations bound. Plain Go, Vitest and operations finish earlier. In
  `ci`, browser groups may start as soon as generations free, which is
  partial overlap; validation must compare browser start times and failures.
- **Checks.** The scheduling, admission and native-runtime rows, the planner
  rows, one diagnostic `check`; to adopt, a paired `check` and one `ci`
  (browser start times change).
- **Risk.** G29 and Stage 0 each changed one layer and lost 200–270 s. That is
  why both layers become one, delivered in separately verified slices.

#### G31 — Critical-path reservation

- **Evidence.** The browser chain waits 370–406 s in every `ci`.
- **Fix, after G30.** The highest-ranked waiting unit reserves resources as
  they free, and lower-ranked units backfill only beside the reservation.
- **Expected effect.** The browser chain starts when its builds finish. The
  Go phase stretches, because four browser stacks hold four of the eight
  generations; it still ends inside the browser phase. `ci` ≈ builds plus
  about 1,050 s of browser work, about 1,150–1,250 s.
- **Risk.** Browser tests, the most load-sensitive, would run beside the
  PostgreSQL-heavy Go phase. This is the overlap the owner deferred. Adopt
  only through the 13.7 stability gate.

#### G32 — Browser lanes as a runtime capacity

- **Fix.** Browser lanes become a runtime capacity of stacks (default 4,
  maximum 6, as today). The planner stops chaining groups; when a stack
  frees, the scheduler starts the next ready group, longest first. A stack
  still serves consecutive groups of one execution, so stack reuse is kept.
  Estimates decide only the order, no longer the assignment.
- **Expected effect.** The browser phase approaches an even split: about
  1,155 s → 1,040–1,060 s.
- **Checks.** The planner browser rows, the scheduler rows, the lane-policy
  contract, one `ci` (browser scheduling changes).

#### G33 — Estimates from observations

- **Evidence.** Heavy units ran 604 s against 544 s longest-first; browser
  estimates are about twice the actual time. The authored estimates were last
  rebalanced on 2026-11-22 (G14), before G27 and G28 changed the heavy rows.
- **Fix.** A maintenance command refreshes the authored row estimates from
  named passing runs (median of the observations) and writes them as an
  ordinary reviewable change. The source tree stays the plan's only input, so
  plans stay reproducible, and the existing estimate audit becomes the drift
  check.
- **Expected effect.** `check` −40 to −60 s; the browser order in G32 also
  depends on it.
- **Checks.** The estimate audit, the planner rows, one diagnostic `check`.

#### G34 — Heavy placement and capacity after G28

- **Evidence.** Four heavy lanes were rejected three times on 2026-11-23 for
  contention failures (the Network Flow row limit, operator restore and an
  ATT&CK round trip). That was before G28 cut host flushes by 56%, and before
  the single-pass apply cut the Network Flow row from 22 s to 16 s alone. The
  limit of eight generations dates from G19 and G5b (2026-11-22).
- **Fix.**
  - *Placement audit.* Measure each heavy row's flushes and WAL with the G28
    sampler, and move rows whose I/O is now ordinary to ordinary generations.
  - *Re-test capacity.* Try four heavy lanes, and separately ten generations,
    by capacity override, with paired diagnostic `check` runs for each.
- **Expected effect.** `check` toward 450–500 s if either holds, nothing if
  both are rejected.
- **Risk.** These are the conditions that failed before, so the 13.7 gate
  applies in full: a single contention failure rejects.

#### G35 — Cache PostgreSQL-backed rows

- **Fix (amendment).** A Go row with a dedicated generation, and optionally an
  object store, becomes eligible for content-addressed caching. Its key binds
  today's closure plus the seed template digest (which binds the
  migrations), the service image digests, the fixture roots and the
  test-services helper. Everything else in the Section 8.3 list stays
  uncached: lifecycle, migration assertions, process tests, browser,
  measurement and destructive safeguards. A row whose outcome depends on
  wall-clock or host state opts out in the catalog.
- **Reliability.** Release qualification runs its `ci` with the cache off, so
  every release still executes every row.
- **Expected effect.** For the median product change, about 700 s of service
  work instead of 7,095 s. `check` after a localized change is then bounded
  by the longest invalidated unit plus the builds: ≤ 300 s. Full runs are
  unchanged.
- **Decision.** D12.

#### G36 — Narrow the test-row cache inputs

- **Fix.** The registered broad unit inputs give way to what a row's result
  depends on: the row runner's own implementation closure (its imports; once
  the row runner is in Go, the harness binary's package closure), the schemas
  it writes, the topology and scheduler inputs it reads, the toolchain pins
  and the selected owner manifests (already included). A check fails when the
  runner reads a file outside its declared closure, so the key stays
  closed-world.
- **Expected effect.** Harness and tooling commits stop invalidating product
  rows; 101 of the last 150 commits invalidated every eligible unit.
- **Risk.** An undeclared input gives a stale hit, which is why the closure
  is derived mechanically and checked.

#### G37 — Reusable build outputs

- **Fix.** `build_report_renderer`, `build_server_harness` and the other builds
  on the browser path get content-addressed reusable-output contracts. The
  NLSpec already allows build caches under a cache profile.
- **Expected effect.** `ci` −76 s when the renderer inputs are unchanged
  (most commits), and −56 s more when no server input changed. `check` is
  unaffected, because the builds are not its critical path.

#### G38 — Browser cohorts run to completion

- **Evidence.** `tools/harness/browser/browser-catalog-group-cli.mjs` passes
  `--max-failures=1`. Three failing `ci` runs left 26, 37 and 6 tests
  unexecuted.
- **Fix.** Cohorts whose state is `test_owned` drop `--max-failures=1`: each
  test owns its state, so one failure cannot poison the next. Cohorts whose
  tests share state, and harness or stack failures, keep stopping at the
  first failure.
- **Expected effect.** No change on passing runs. A failing run reports every
  failing test, so one `ci` run finds all of a cohort's defects.
- **Decision.** D14, if the NLSpec requires stop-on-first-failure.

#### G39 — Find load-dependent defects without `ci`

- **Stress command.** `make test-stress ROWS=… REPEAT=N LOAD=<profile>` runs
  rows repeatedly beside a declared synthetic load (CPU, disk flushes, or
  both) and records each repetition. This replaces the manual runs beside
  48 CPU-bound processes. It is a new public target (D15).
- **Failure-scoped host evidence.** A 1 Hz in-memory ring of host pressure
  (CPU, I/O and memory PSI). The window around each failed unit is written
  into its unit logs, so every load-dependent failure carries its load
  context without `HARNESS_DIAGNOSTICS=basic`.
- **Wait audit.** Go tests have 84 `time.Sleep` calls and 199
  fixed-duration `context.WithTimeout` calls; the browser specs set 47
  explicit timeouts. Classify each one as deadline-derived (the G17g pattern),
  an observable-state wait, or justified. Fix the rest owner by owner.
- **Open defects.** The renderer sandbox flake (1 in 51) and the IR corpus
  apply stall now retain their cause class. Record each recurrence here.
- **Expected effect.** No wall change; fewer `ci` runs spent finding defects.
- **Outcome (P4-4).** Delivered as planned; the gate result and the audit
  inventory are in 13.10. Neither open defect recurred in 20 repetitions of
  its row under load.

### 13.5 Workstreams

| Step | Work | Gaps | Exit |
| --- | --- | --- | --- |
| P4-0 | Reference runs: one diagnostic `check` and one diagnostic `ci` at HEAD with the cache off, because the 13.1 runs have no pressure samples | — | Both pass; recorded in Section 11. **Done 2026-11-25:** `p40-ref-check01` and `p40-ref-ci01` (13.9) |
| P4-1 | Go phase components | G33, G34 | Estimates refreshed; placement audited; capacity re-tests adopted or rejected through the gate. **Done 2026-11-25** (13.11): estimates refreshed, four heavy lanes adopted, placement unchanged; the ten-generation re-test moves after P4-5 |
| P4-2 | Browser phase components | G32, G38 | Dynamic lanes adopted after one `ci`; failure policy decided. **Done 2026-11-25** (13.12): adopted; the `ci` failed one row on the renderer receipt race, fixed in P4-6 (G41; 13.12's cause was wrong) |
| P4-3 | Daily-development cache | G36, G37, then G35 | Hit rates measured on representative commits; G35 only after D12. **Done 2026-11-25** (13.13) |
| P4-4 | Stability tooling | G39 (host evidence first, then the stress command, wait audit and open defects) | The week's failing rows pass `REPEAT=10` under load. **Done 2026-11-25:** 60 of 60 repetitions passed (13.10) |
| P4-5 | One admission authority | G30 | Paired `check` and one `ci`. **Done 2026-11-26** (13.14): paired `check` pass; by owner decision its `ci` folds into P4-6's paired `ci`, and correctness was validated with targeted rows, `ci`-only rows included |
| P4-6 | Overlap | G31 | Through the 13.7 gate, or recorded as rejected. **Done 2026-11-26** (13.15): adopted; the paired `ci` exposed G41 and G42, both fixed and proven on segments; the passing paired `ci` folds into P4-7 |
| P4-7 | Validation and handoff | — | Paired `check`, paired `ci`, Section 3 refreshed. **Done 2026-11-27** (13.16): paired `check` (`p48`) and paired `ci` (`p49`) pass; the `ci` runs before them exposed five defects, all fixed and proven on segments; Section 3 refreshed |

P4-1 to P4-4 are independent and can proceed in any order. P4-5 starts after
P4-1 and P4-2, so the scheduler change is measured on stable components.
P4-6 comes last.

**Execution order (2026-11-25).** P4-0, P4-4, P4-1, P4-2, P4-3, P4-5, P4-6,
P4-7. P4-4 moved first because G34's capacity re-tests can be adopted only
through the 13.7 gate, which needs the stress command.

### 13.6 Expected Effect

| Lever | `check`, full | `check`, localized change | `ci` |
| --- | ---: | ---: | ---: |
| G33 | −40 to −60 s | same | small |
| G34 | 0 to −100 s | same | small until G31 |
| G32 | — | — | −100 to −120 s |
| G37 | — | — | −76 to −132 s when unchanged |
| G36 | — | tooling commits stop invalidating rows | same for `ci`'s cached rows |
| G35 | — | about 600 s → ≤ 300 s | its Go rows likewise |
| G30 | 0 to −30 s | — | prerequisite for G31 |
| G31 | — | — | −300 to −400 s |
| G38, G39 | — | — | fewer runs to find defects |

**Projection.**

- *`check`, full run:* about 545–565 s after P4-1, and ≤ 500 s only if G34
  holds.
- *`check`, localized product change:* ≤ 300 s after G35.
- *`ci`:* about 1,450–1,500 s after P4-2 and P4-3, and about 1,150–1,250 s
  after G31.

### 13.7 Validation Protocol and Stability Gate

- **Per change.** Targeted rows, found through `make task-guide`.
- **Scheduler, capacity or planner change.** One diagnostic `check`
  (`HARNESS_DIAGNOSTICS=basic`, cache off), compared with the P4-0 reference.
- **Browser scheduling change.** One diagnostic `ci`, with the reason stated.
- **Adopting a gap.** Paired runs of the affected command.
- **Stability gate.** Any change that raises concurrency or overlap (G31,
  G34) is adopted only if all of these hold:
  - its paired runs pass;
  - heavy-unit work and browser runner time grow by no more than 15%;
  - the rows that failed in 13.2 pass `REPEAT=10` under the stress command's
    declared load.

### 13.8 Decisions and Amendments

| ID | Decision | Needed by | Recommendation |
| --- | --- | --- | --- |
| D11 | Make Stage 3 (one admission authority) phase-4 work, after P4-1 and P4-2 | P4-5 | Approve; it answers the work-graph tracker's open question. **Approved 2026-11-25** |
| D12 | Cache PostgreSQL-backed rows under a key that binds the seed template and service images | P4-3 | Approve, with release `ci` run cache-off. **Approved 2026-11-25** |
| D13 | Narrow test-row cache inputs to the runner's own closure | P4-3 | Approve. **Approved 2026-11-25** |
| D14 | Run test-owned browser cohorts to completion | P4-2 | Approve unless the NLSpec requires stop-on-first-failure. **Approved 2026-11-25** |
| D15 | Add a public stress command | P4-4 | Approve. **Approved 2026-11-25** |
| D16 | Re-test four heavy lanes and ten generations | P4-1 | Approve as measurement; adopt only through the 13.7 gate. **Approved 2026-11-25** |
| D17 | Critical-path reservation, overlapping the browser and Go phases | P4-6 | **Adopted 2026-11-26** on the `check` pair and `p46-ci01`; the passing paired `ci` moves to P4-7 (13.15) |
| D18 | Fold P4-5's `ci` into P4-6's paired `ci`; validate P4-5 with targeted rows | P4-5 | **Owner decision 2026-11-26** |

| ID | Section or requirement | Change | Gap |
| --- | --- | --- | --- |
| A22 | Scheduling and host admission (REQ-802, REQ-803) | One admission ledger; capacities per physical resource, charged once | G30 |
| A23 | REQ-802, REQ-803 | Reservation for the highest-ranked waiter; backfill only beside it | G31 |
| A24 | Browser lane policy | Lanes are a runtime stack capacity, not a plan-time chain | G32 |
| A25 | Section 8.3 cache policy | Go rows with dedicated services become cacheable under the extended key | G35 |
| A26 | Unit-aware closure rules | The runner's implementation closure replaces the registered broad unit inputs | G36 |
| A27 | Browser failure policy | Test-owned cohorts run to completion | G38, if needed |
| A28 | Command tables | Stress command | G39 |

### 13.9 Phase 4 Reference (P4-0)

Both runs used `HARNESS_DIAGNOSTICS=basic` and `CARTULARY_HARNESS_CACHE_MODE=off`
on `c9502cb39`. Diagnostics add time: the 13.1 `check` without them took 605 s.

| Measure | `check` `p40-ref-check01` | `ci` `p40-ref-ci01` |
| --- | ---: | ---: |
| Result | Pass, 368/368 | Pass, 502/502 |
| Graph wall | 691 s | 1,791 s |
| Guest pressure: CPU some, I/O full | 5.1%, 7.5% | 4.6%, 5.3% |
| PostgreSQL units (not heavy): host admission, runner | 3,799 s, 2,132 s | 4,642 s, 2,485 s |
| Heavy units: work; lanes end | 1,836 s; 690 s (longest first on actual durations: 623 s) | 1,880 s; 745 s |
| Run root; event log | 242 MB; 174 MB | 621 MB |

- **`check` critical path.** `build_report_renderer` (137 s), then
  `build_server_harness`, eligible at 140 s but started at 372 s, then a
  heavy unit (`recovery.process.inactive_current_restore…`), eligible at 422 s,
  started at 609 s when a heavy lane freed, ending the run at 690 s. Multi-token
  and scarce-lane starvation (G31) therefore bounds `check` too, not only `ci`.
- **Heavy order.** Heavy estimates ran 0.49–1.29 of actual; the longest unit
  (`network_flow_portability`, 206 s) started at 307 s.
- **`ci` browser phase.** The four lane heads became eligible at 129 s and
  started at 600–606 s. Lane loads were 984, 1,116, 1,189 and 935 s against an
  even 1,056 s; browser runner time was a median 0.47 of its estimates
  (0.16–0.82). Fresh stack acquisition took 8–16 s and a reused stack's reset
  4 s, so the 11 reuses in a `ci` save about 66 s of lane time, about 16 s of
  wall (input to G32).
- **Build estimates.** `build_report_renderer` ran 137 s against a 15 s
  estimate, `build_server_harness` 50–68 s against 5 s (input to G33).

### 13.10 Stability Gate and Wait Audit (P4-4)

Each row that failed `ci` in 13.2 and is still in `ci` ran
`make test-stress OWNER=<owner> ROWS=<rows> REPEAT=10 LOAD=mixed` at
`465a30afe`: two busy threads per CPU and four `fdatasync` writers beside every
repetition, the selected rows executed fresh each time.

| Owner | 13.2 rows | Repetitions passed | Wall per repetition (median, range) |
| --- | --- | ---: | --- |
| `module.extensions` | State-admission result precedence | 10/10 | 61 s (57–75) |
| `harness.release` | Release readiness contract | 10/10 | 277 s (266–283) |
| `module.imports` | Network Flow row limit; IR corpus import | 10/10 | 181 s (176–222) |
| `module.incidents` | Membership management live pages | 10/10 | 161 s (154–168) |
| `module.workbook` | Entity Find editing | 10/10 | 153 s (148–159) |
| `module.reporting` | Renderer installed sandbox | 10/10 | 260 s (253–272) |

- **All 60 repetitions passed**, so the 13.7 gate's third condition holds at
  this commit, and no failure window was written. It is a baseline, not an
  adoption: a change that raises concurrency still needs its own paired runs.
- **Open defects.** The renderer sandbox and IR corpus rows passed 10 of 10
  each; neither the sandbox flake nor the apply stall recurred.
- **Wait audit, Go.** The scan found 297 `context.WithTimeout` calls with a
  fixed or computed duration (13.4's 199 counted fewer patterns) and, after
  the conversion, 87 `time.Sleep` calls.
  - *Converted (31 in 27 files, `bdd8f4e1d`).* Every whole-test hang guard,
    the first statement of a test or of a function a test runs as a subtest,
    now derives from the test deadline less a 30 s settlement allowance
    (`internal/testutil/testdeadline`), as G17g did for process tests; the
    `httptestx` poll helper uses the same rule.
  - *Justified as they stand.* 35 sleeps are poll intervals of an
    observable-state wait, 7 park a helper process, and 45 hold a negative
    window or pace a fixture; 53 timeouts bound cleanup, 11 already derive
    from a deadline, 38 are deliberately short probes of timeout behaviour
    and 7 take a computed duration; two whole-test bounds time a
    characterization (180 s) and a process harness (30 min).
  - *Next candidates.* 155 fixed bounds scope a helper, subtest or single
    call (58 under the test context, 97 under `context.Background` or
    another parent). A scoped bound fails only when its operation is slow,
    which `make test-stress` now exposes; convert them owner by owner as
    stress runs implicate them.
- **Wait audit, browser.** The 70 explicit timeouts bound observable-state
  assertions (`toBeVisible`, `toPass`, `poll`); the 64 `test.setTimeout` calls
  set test budgets; the one fixed wait is a 500 ms negative window proving no
  further queries arrive. None needs conversion.

### 13.11 Go Phase Components (P4-1)

All runs are diagnostic `check` runs with the cache off; each passed 1,893 rows.

| Measure | `p40-ref-check01` | `p41-g33-check01` (G33) | `p41-heavy4-check01`, `-02` (G33, four heavy lanes) |
| --- | ---: | ---: | ---: |
| Graph wall | 691 s | 719 s | 706 s, 704 s |
| Heavy units; their work | 15; 1,836 s | 13; 1,989 s | 13; 1,979 s, 1,966 s |
| Heavy lanes end (second-last, last unit) | 616 s, 690 s | 653 s, 718 s | 506 s, 668 s (both) |
| `build_server_harness` eligible, started | 140 s, 372 s | 127 s, 127 s | 70 s, 70 s; 65 s, 65 s |
| Ordinary PostgreSQL host-admission wait | 3,799 s | 3,173 s | 3,917 s, 3,944 s |

- **G33 removed the build delay but not the wall.** With observed estimates
  the server-harness build starts the moment it is eligible, and
  `build_report_renderer` is planned at its observed 98 s median instead of
  15 s. Accurate estimates also let the heavy packing target hold more rows,
  so the heavy rows formed 13 units instead of 15; the three largest started
  together and heavy work rose 8%, within the gate's 15%. With three heavy
  lanes the heavy phase (about 663 s of work per lane) ends the run.
- **Four heavy lanes end the heavy phase by 506 s**, without growing heavy
  work, but `check` gains only 13–15 s: the run now ends on an ordinary
  PostgreSQL unit (`app.server.process.a_fresh_process…`, 11 rows, 133 s)
  that was eligible at 144–147 s and waited 424 s for object-store and
  PostgreSQL lanes and CPU while shorter units were admitted ahead of it.
  The last heavy unit (`recovery.process.inactive_current_restore…`) waited
  the same way. That starvation is G30/G31, so the gain of four lanes
  appears only after P4-5 and P4-6.
- **Adoption.** The 13.7 gate holds: paired runs pass, heavy work does not
  grow against three lanes, and the 13.2 rows pass under load (13.10). Four
  lanes are the default from `d77ba4a25`; P4-5 and P4-6 measure with them.
- **Placement audit: inconclusive, placement unchanged.** The G28 sampler's
  per-database statistics were matched to units by test-process database
  names and time; only 23 of 122 PostgreSQL units matched, and database
  tuple writes miss the file and object-store I/O that keeps several rows
  heavy (bundle round trips, imports). Rows stay where G27 and G28 left
  them; a placement change needs per-unit I/O evidence the harness does not
  yet record.
- **Ten generations moves after P4-5.** Today a unit and its generation
  each charge a PostgreSQL lane, so ten generations need 20 lanes, and the
  policy bounds lanes by CPU tokens (19 on this host). P4-5 states
  generations as their own capacity; the re-test runs there.

### 13.12 Browser Phase Components (P4-2)

One diagnostic `ci` with the cache off, `p42-ci01` on `7ebf2d0af`, against the
P4-0 reference. It ran because G32 changes how browser groups are scheduled,
which only `ci` exercises.

| Measure | `p40-ref-ci01` | `p42-ci01` |
| --- | ---: | ---: |
| Result | Pass, 2,646 rows | Fail, 2,647 of 2,648 rows (renderer receipt race) |
| Graph wall; browser phase end | 1,791 s; 1,789 s | 1,688 s; 1,687 s |
| Browser groups; runner time | 29; 3,906 s | 27; 3,848 s |
| First four ordinary groups started | 600–606 s | 551, 569, 588, 713 s |
| Stack acquisition, median and total | 8 s; 264 s | 9 s; 291 s |

- **G32 adopted.** Groups now start whenever a lane frees, ranked by their
  observed estimates; the browser phase ends 102 s earlier with the same
  runner time, the low end of the 100–120 s expected. Every group acquires a
  fresh stack: 27 s more acquisition than the reference's reuse, as
  expected. The first groups still wait from 108 s (eligible) to 551 s for
  resources the Go phase holds; that is G31.
- **G38 adopted, not yet exercised.** No browser test failed, so the
  run-to-completion policy had nothing to show; the next browser failure
  will report its whole cohort.
- **The failure is the renderer sandbox defect of 13.2, now explained.**
  `module.reporting.integration.renderer_installed_sandbox` failed with
  "candidate toolchain is not bound to its installation". The test binds
  the installation the receipt names when it starts; at 156 s
  `harness.assurance_release_readiness_evidence`, whose recipe re-enables
  Make prerequisites and forces `$(REPORT_RENDERER_RECEIPT)`, rebuilt the
  renderer and published a receipt naming a different installation, so the
  test's later renderer loaded another one. Renderer builds are not
  reproducible (four distinct installation identities from unchanged
  sources), so every forced rebuild can flip the receipt under a running
  renderer test. G37's input-keyed reuse makes a repeated build republish
  the same installation, which removes the flip; P4-3 verifies it.

### 13.13 Daily-Development Cache (P4-3)

- **Design change from 13.4 (owner-approved).** G36's runner closure was first
  built as a scan of the JavaScript row runner's imports. That runner loaded
  the whole catalog for every Go unit, so Go rows moved to a Go row runner
  inside the harness runtime (TH-HARNESS-REQ-872): the planner emits each Go
  unit's exact `go test` command and per-row tests, and the runtime settles
  rows from the event stream. Graph and plan move to v10 and the runner
  registry to v4. The JavaScript runner keeps Vitest and shell rows.
- **Correctness addition.** Harness test support launches Node modules by
  literal path (for example the PostgreSQL resource stop module, reached by
  182 units), so a Go key also holds every repository file its Go code names
  by a literal path, with a named module's closure. Without it, narrowing
  would have reused stale results after such a module changed.
- **Measured.** `p43-check01`, the first `check` after the change, missed
  every eligible unit, executed all 1,893 rows through the new runner and
  passed in 663 s. `p43-check02`, run straight after, reused 313 of 313
  eligible units; the 53 uncached units (lifecycle, migration, measurement,
  process and similar work) bound it at 90 s.
- **Hit rates on representative commits.** Replaying the last 150 commits
  against these keys: the 44 documentation-only commits invalidate nothing;
  the 9 product-only commits invalidate a median of 6 of 313 units (mean
  33); of the 97 commits touching tools, contracts or the Makefile, 60 still
  invalidate every unit (101 of 150 did before G36). A change to a module's
  root package reaches 120–177 units, because test support assembles the
  whole application.
- **G40.** Those 60 commits change inputs every key still holds: harness
  owner models and test families, schemas, generated validators and the task
  surface. Tests read such files through paths they compute, which no
  closure rule can see, so removing them needs each package to declare what
  it reads at run time and a way to enforce it. That is a separate change.
- **G37.** The first build recorded its input key in 94 s; every later build
  in both runs, including the forced rebuild inside `build_server_harness`,
  reported the same installation "(reused)". Reuse costs 31 s, mostly hashing
  the Chromium directory and verifying the 1.4 GB root against its manifest.
  Because repeated builds now republish the same installation, the receipt
  race behind the renderer sandbox failure (13.12) cannot flip the
  installation under a running test.

### 13.14 One Admission Authority (P4-5)

G30 as planned: the scheduler evaluates its ranked ready units against one
ledger view and transacts only for units the view admits, so a waiting unit
holds no token; waiters wake on ledger changes; and PostgreSQL work (8 lanes)
and generations (8, charged by resident clusters) are stated once instead of
16 lanes charged twice. Registry v10, capability snapshot v2, override v2,
resident allocation v3, local session v5, host admission record v4,
execution index v7 and critical path v5 carry the new `postgres_generation`
resource.

| Measure | P4-1, four heavy lanes | `p45-check06`, `-07` | `p45-gen10-check01`, `-02` (ten generations) |
| --- | ---: | ---: | ---: |
| Graph wall | 706 s, 704 s | 577 s, 567 s | 573 s, 558 s |
| Heavy units' work; heavy lanes end | 1,979 s, 1,966 s; 668 s | 1,961 s, 1,939 s; 552 s, 556 s | 1,958 s, 1,915 s; 510 s, 545 s |
| Time units spent inside host admission | 3,917 s, 3,944 s | 0 s, 0 s | 0 s, 0 s |

- **`check` −130 s.** Units no longer hold CPU and lanes while they wait,
  so long ordinary units start when their resources free. The run now ends
  when PostgreSQL generation throughput runs out: its last unit
  (`schema_bootstrap`, 17 s) waited for generations behind higher-ranked
  work. Heavy work did not grow.
- **Ten generations not adopted.** They changed nothing measurable after
  G30 (573 s and 558 s against 577 s and 567 s); eight stay, and G34 is
  closed.
- **Defects found, all fixed with targeted tests.** The first diagnostic
  runs aborted (`harness/fixture_error`) whenever generations ran short:
  a unit denied for capacity held only through another unit's resident, or
  outside the graph, published a wait no event vocabulary allows. Holders now
  include residents; otherwise one unit waits in host admission, where
  pressure retirement frees idle generations, and the rest wait by rank. A
  ledger evaluation error now fails only its unit. Each single admission
  attempt is now its unit's `host_admission` phase, so diagnostic evidence
  validates. The JavaScript registry validator and the resident and
  observation schemas gained the new resource. A selected-service boundary
  test now asks for fresh execution (`--fresh`), because G35 made its probe
  rows cacheable.
- **Correctness validation (D18).** Targeted rows: the runtime, scheduler,
  admission, fixture, session, observation and collection rows, the nested
  graph and service boundary rows, the release and Playwright adapter rows,
  and one real browser group under diagnostics
  (`module.incidents.browser.membership_management_live_pages`), plus the
  source checks and lints. The `ci` measurement of G30's browser effect
  moves to P4-6's paired `ci`.

### 13.15 Overlap (P4-6)

G31 as planned: when graph units hold the deficits of the highest-ranked
waiting unit, the scheduler reserves them, and other units start only when
they claim none of the reserved resources.

| Measure | Reference | P4-6 | Gate |
| --- | ---: | ---: | --- |
| `check` graph wall | 577 s, 567 s (`p45-check06`, `-07`) | 597 s, 591 s | Both pass |
| `check` heavy-unit work | 1,961 s, 1,939 s | 1,964 s, 1,892 s | Within +15% |
| `ci` graph wall | 1,688 s (`p42-ci01`) | 1,445 s (`p46-ci01`) | — |
| `ci` first browser group start | 551 s | 211 s | — |
| `ci` browser runner time | 3,848 s | 4,279 s (+11%) | Within +15% |
| `ci` heavy-unit work | 2,147 s | 1,848 s | Within +15% |
| `ci` rows | 2,647 of 2,648 | 2,648 of 2,649 | One failure, G41 |

- **Effect.** `ci` is 243 s faster than P4-2 and 346 s faster than the P4-0
  reference (1,791 s). This includes G30, whose `ci` measurement folded here
  (D18). Browser groups start 340 s earlier. `check` is 20 s slower, inside
  the ±30 s spread. The projection was 1,150–1,250 s; `ci` now ends on the
  browser phase, whose 4,279 s of runner time over four lanes is about
  1,070 s, so browser lane capacity bounds it.
- **G41, the failure.** Both `ci` runs failed
  `module.reporting.integration.renderer_installed_sandbox`, as P4-2's `ci`
  had. The test opened the installation the receipt named when it started,
  then built each renderer by reading the receipt again. In `ci`, the nested
  graph of `harness.browser.integration.native_graph_observations` runs its
  own renderer build in the Go test's environment, reuses a different
  installation (`c9d0…` against `d438…`) and moves the receipt about 8 s after
  the test starts. 13.12's explanation (a forced rebuild from release
  readiness) and its claim that G37 removed the race were wrong: every build
  in these runs reused an installation. Every renderer in the test now binds
  the installation it opened; production still opens the receipt once at
  startup. Proof: with the receipt moved 2 s after the test binary starts,
  HEAD fails with the `ci` message (`seg-ontest-before`) and the fix passes
  (`seg-ontest-after`). Two earlier replays that moved the receipt at fixed
  times passed HEAD by luck, so the trigger follows the test process.
- **G42, found while tracing G41.** Fifteen build profiles put the Go
  temporary directory on the keyed command, and every graph run creates a new
  one, so every run missed. `build-server-harness` gained one record per run
  with an unchanged output digest. `embedded-web-assets` also keyed its
  per-run web source path. Locations now reach producers through the
  environment, input directories are keyed by content (specification
  amended), and the cache test gains a relocation case. Proof: two
  consecutive runs of `harness.browser.boundary_support.https_trust`. The
  first wrote one record per Go build profile (new key format), the second
  none, and its build operations took 10.9 s against 18.6 s.
- **Left for Phase 5.** During `ci` the nested graph wrote a different server
  binary (`7117…` against `74e9…`) into the shared path (G43).
  `build_server_harness` still repeats the renderer reuse check through a Make
  prerequisite the graph does not model: 8 s on a hit, about 20 s under
  `check` load (G44).
- **Gate.** The `check` pair passes and every work limit holds. The `ci` pair
  did not pass: `ci01` failed on G41 alone, and the owner stopped `ci02` after
  it failed the same row. G31 is adopted (D17). The passing paired `ci` folds
  into P4-7's final validation, and the stress condition keeps the 13.10
  baseline.

### 13.16 Validation and Handoff (P4-7, done)

P4-7 validates Phases 4 and 5 together with a paired `check` and a paired
`ci` under the Section 9 protocol (`CARTULARY_OUTPUT_MODE=ci`, basic
diagnostics, cache off, sequential, idle host). No `ci` had run since P4-6,
so the `ci`-only rows were proven on segments first.

- **Segment (`p123`).** Every step passed under `ci`'s settings:
  - the 171 non-browser `ci`-only rows, as 27 owner slices; the harness
    owners' `full`-tier rows had passed in `p121`;
  - the complete accessibility suite (57 rows);
  - the smallest group of each other browser suite.
- **Paired `check` at `4dd0b3b98`.** `p47-check01` and `p47-check02` passed
  all 1,899 rows in 538 s and 544 s graphs (548 s and 557 s outer).
- **`p47-ci01`: one failure.** `module.workbook.browser.entity_find_editing`
  failed in the same step as the release tracker's ninth attempt.
  - **Cause.** Every saved edit is followed by a re-read of the view. Its
    rows arrived after the Find status already showed the matches, and the
    rescan they started ignored the Enter press that landed during it. The
    trace shows the re-read completing at +911 ms and Enter pressed between
    +897 ms and +924 ms. Navigation is unavailable during recomputation by
    design, so `9d431d604`'s wait for the status could not close this window.
  - **Fix (`5b50fefb7`).** Both Find specs navigate through one support
    helper that repeats the keystroke until the panel collapses. An ignored
    keystroke has no effect, and an Enter that never navigates still fails
    at the 10 s bound.
  - **Proof (`p124`).** The 20 Find rows pass under `ci`'s settings, and the
    editing row passes `REPEAT=10` under mixed load.
- **`p47-ci02`: two failures.**
  - **`public_registry_parity`.** It failed in the cleanup cancellation
    test. The row then failed 6 of 10 runs under stress (`p125`), and the
    stress runs exposed two defects:
    - **Vitest teardown attribution.** Depending on when a fork's teardown
      settles, Vitest also reports a file's environment-teardown error as an
      unhandled runner error. The invocation treated it as a run failure,
      stopped before the next file and marked every row
      `infrastructure_failed`. It now drops a run-scope error identical to
      the file's teardown error and records it once, for that file.
    - **Three races in the cleanup test.** It read the interrupt barrier
      before the shell finished writing it. It read stderr on `exit`,
      before the stream drained. It required the killed sleeper to be a
      zombie in the window after it closes its files.

    Fixed in `e02cece8b`. The row passes `REPEAT=10` under mixed load
    (`p129`), and so does the whole `harness.browser` owner. A first theory,
    a fixed 30 s spawn guard, was wrong and was reverted.
  - **`module.workbook.accessibility.timeline_capture_actions`.** Confirm on
    a reviewed Timeline supersession reported "needs another review. No
    action was sent" (`preparation_failed`).
    - **Cause: a product defect.** Confirm admits the action. The owner
      reserves it, and Recovery lists it as in progress. Preparation then
      waits for earlier saves and reads the replacement row. Afterwards it
      re-checked the presentation:
      - the inspector still open, with the same origin and selection;
      - the editor still showing the review.

      The test opens Recovery right after Confirm, and opening Recovery
      detaches the inspector. In `p47-ci02` the replacement read took 78 ms,
      and the Recovery click came 76 ms after Confirm, inside the read. Core
      03 forbids cancelling here. REQ-03-100: a presentation attachment
      supplies presentation effects, not the lifetime of admitted work.
      REQ-03-311: opening another destination must not cancel an admitted
      operation.
    - **Diagnosis (`p130`).** Temporary instrumentation named each failed
      check. A reproduction delayed the read by 400 ms and failed the same
      way. Authority, generation, review, versions, the committed row and
      the replacement all passed. Only the presentation checks failed: the
      inspector had closed, the origin had changed and the editor's review
      was gone.
    - **Fix (`6bd99b2e5`).**
      - Admission still requires the presentation to show the review.
      - A Review press admits nothing, so its preparation stays bound to
        the presentation.
      - After admission, preparation checks only authority, generation, row
        versions, drafts, pending History and that the surface is mounted
        and readable.

      The owner test's selection case had expected a selection change after
      admission to cancel the action; it now expects dispatch. The shell
      test "fences a changed inspector selection" is renamed for what it
      verifies: the newer selection is kept while the stale action fails on
      its row version.
    - **Tests.** A jsdom regression holds the replacement read, opens
      Recovery and expects the supersession to be sent and acknowledged.
      That regression and the owner case both fail without the fix (`p131`).
    - **Proof.**
      - **Segment (`p132`, `p134`).** These passed:
        - frontend lint, types and the generated and catalog checks;
        - the four capture Vitest rows and the shell row;
        - the accessibility and visual capture rows;
        - seven Timeline capture and supersession browser rows.
      - **The reproduction (`p135`).** With the fix, the 400 ms
        reproduction passes.
      - **Stress (`p136`).** The row passes `REPEAT=10` under mixed load.
    - **Known gaps.** Not in this change; both are closed in 13.17:
      - Mention resolution has the same presentation-bound preparation.
      - Both owners still end preparation when the Timeline surface
        unmounts, because preparation reads surface-scoped ports.
- **Paired `check` at `eed54855e`.** `p48-check01` and `p48-check02` passed
  all 1,899 rows in 520 s graphs (531 s and 532 s outer).
- **`p48-ci01`: one failure.** `module.records.architecture.boundary`
  reported a product assertion failure. The check had killed its Go import
  parse: `spawnSync sourcecheck ETIMEDOUT`.
  - **Cause.** The backend boundary check, the projection SQL check and the
    SQL relation analysis parse every collected Go source in one
    `sourcecheck` child under a fixed 30 s timeout. The row takes 12 to 16 s
    under `check`, but 25 to 26 s in both `p47` `ci` runs. In `p48-ci01`, CPU
    pressure was 70 to 85%, and the parse passed 30 s. TH-HARNESS-REQ-864
    forbids this: a hang guard uses the test's deadline, so load alone
    cannot fail it.
  - **Fix (`0cd0e8dc8`).** The parse has no fixed timeout. The enclosing
    unit's deadline (600 s by default) stops a stuck parser and reports it
    as a timeout, not as an assertion. The other fixed child-process
    timeouts in the tooling run only in release evidence or in standalone
    tool targets, not in `ci`.
  - **Proof (`p138`).** These passed:
    - the scripts and backend-boundary lints;
    - the three rows that run the parse;
    - the boundary row, `REPEAT=5` under mixed load (18 to 20 s each).

    The stress profile did not drive the parse past 30 s, so the `ci` pair
    is the proof that matters.
- **Paired `ci` at `0cd0e8dc8`.** `p49-ci01` and `p49-ci02` passed all 2,652
  rows in 1,328 s and 1,361 s graphs (1,357 s and 1,389 s outer). The
  boundary row took 27.1 s and 12.8 s. The `check` pair at `eed54855e` is
  reused: the only later change removes this timeout, and its rows passed on
  segments.
- **Section 3** is refreshed from these runs.
- **Handoff.**
  - The `check` graph is 520 s against the 500 s target. The `ci` graph is
    1,328 to 1,361 s; that meets the 1,450 s component target but not the
    1,200 s G31 target.
  - Run roots grew to 326 MB for `check` and about 750 MB for `ci`. The
    event log is most of it. The 150 MB target is not met.
  - `ci` spends 28 to 32 s outside the graph, against 10 to 13 s for
    `check`; that time is not yet split into before and after the graph.
  - The Timeline known gaps above are closed in 13.17.

### 13.17 Timeline Follow-up: Retained Preparation (done)

13.16 left two Timeline gaps after `6bd99b2e5`. `02ba63702` closes both.
Core 03 requires that explicit sheet switching "allow presentation to detach
while retaining admitted work". REQ-03-100 makes dispatch capability belong to
the retained runtime, independently of mounted surface callbacks.

- **Mention operations.** The mention owner rechecked the presentation after
  preparation, as the capture owner had.
  - Admission still requires the presentation to show the review.
  - After admission, authority, the reviewed intent and the mention version
    fence resolution and creation preparation. Presentation does not.
  - The owner test's selection case had expected detachment to cancel an
    admitted operation. It now has its own case, which expects dispatch.
- **Linking after creation is unchanged.** Linking a created entity is a later
  admission. Core 03 §8.1 says presentation detachment "withdraws linking
  readiness until renewed local review" for Evidence linking. The mention
  flow follows the same rule: detachment during creation keeps the entity
  and waits for renewed review.
- **Sheet switches.** Preparation read the mounted surface's committed-version
  ledger, rows and draft registry, so it stopped when Timeline unmounted. The
  retained Timeline mutation owner now provides committed-record evidence
  (`retainedRecords`):
  - It waits for earlier writes to the record. It shares the surface's wait,
    so the publication and authority checks are identical.
  - An attached surface lends its committed rows. A detached owner uses its
    retained rows or retained accepted patches.
  - The unsaved-authoring check reads the retained draft store.

  Both hooks' bindings prepare through it and check presentation only at
  admission. A capture whose row has advanced still refreshes the surface, if
  one is mounted.
- **Tests.**
  - **Mention owner.** An admitted operation survives detachment, and a
    detached presentation admits nothing. A creation admitted before
    detachment is created, and its link waits for renewed review.
  - **Mention hook.** An operation admitted before the surface unmounts is
    sent and accepted.
  - **Mutation owner.** The committed-record wait holds for an in-flight
    patch and cancels on abort. After detachment it resolves with the
    retained accepted row.
- **Proof.**
  - Lint `frontend`, `types` and `frontend-boundary`, `make format`,
    `make generate`, and `source-check` `generated` and `catalog` passed
    (`p140`, `p141`, `p143`).
  - **Segment (`p142`).** All 32 rows passed:
    - 23 Vitest rows across `web.workbook`, `module.timeline`,
      `module.evidence` and `module.workbook`;
    - 9 browser rows: mention resolution, dismissal, candidate and creation
      recovery, the stateful mention lifecycle, the Timeline reviewer and
      auto-resolution flows, and the destination-handoff supersession.
  - **Recheck (`p144`).** After a final refactor with no behavior change,
    lint, types and the 7 owner and shell rows passed again.
- **Not run.** `check` and `ci`. The change is frontend-only and its affected
  rows passed in isolation; the next `ci` includes them.

## 14. Phase 5 Proposal — Flat Catalog and Thin Make

Status: proposed 2026-11-26 at the owner's request. P5-0, P5-1 and P5-2 done (14.5, 14.6, 14.22); P5-4 done (14.7 to 14.21, 14.23); P5-3 done (14.24 to 14.32), with its `ci` passed in P4-7 (13.16).

### 14.1 Findings

- **Nested executions (G43).** Five `ci` rows drive real repository builds
  from inside a running graph:
  - `native_graph_observations` (two nested graphs)
  - `native_selected_service_lifecycle` (four)
  - `native_nested_cancellation` (`make test-slice`, three modes)
  - `frontend_artifact_lifetime` (two concurrent `make build`)
  - the `real_output_*` shell rows

  They inherit the Go test's toolchain environment (`CGO_ENABLED=0`,
  `GOENV=off`, `GOWORK=off`), so their build keys differ and they rename
  different binaries over shared outputs that outer units are using. Their
  failures are reported as the first 4 KiB of output (`%.4096s`) and always
  classed as product assertions, and their rows are never counted.
- **Make and planner duplication (G44).**
  - A `make check` parses the Makefile at least twice (admission re-entry).
  - The 26 artifact and installation operations run `make -- <files>` again.
    Each such call re-parses everything and hits FORCE rules that
    `cache-artifact.sh` keys separately from their Make prerequisites.
  - Six switches decide whether prerequisites run (`SKIP_PREREQUISITES`,
    `GRAPH_CHILD`, an unread `GRAPH_ARTIFACT_CHILD`, and others), and 17
    targets have two recipes chosen by `GRAPH_CHILD`.
  - Freshness has five owners: planner cache policy, `cache-artifact.sh`,
    the renderer store, web staging and Make mtimes.
  - Build profiles and test units use different toolchain environments.
- **Catalog layering.** There are 2,754 rows, 51 private selections (six
  contain other selections) and 183 operations. Some checks are policy
  operations with no row (the build cache test is reachable only through
  `harness-contract SUITE=regression`), so they cannot be run alone as a
  segment.

### 14.2 Proposed workstreams

| Step | Work | Gaps |
| --- | --- | --- |
| P5-0 | Fences: nested graphs get an allowlisted environment and a private build root instead of the shared repository outputs; `build-go-artifact.sh` publishes the binary and its crypto receipt together; nested failure output keeps the tail and the child's failure class; the graph-only renderer prerequisite of the server harness build goes. **Done 2026-11-26** (14.5): the environment fence made the private build root unnecessary, and the binary and receipt pairing moved to P5-3 | G43, G44 |
| P5-1 | Flat catalog: every check is a row with an owner, so any of them runs alone with `ROWS=`; selections list rows and operations, not other selections. **Done 2026-11-26** (14.6): every test script is a row and duplicates are gone; selection nesting stays (14.6) | G44 |
| P5-2 | Unnest: harness-mechanics probes run as first-class graph rows against private outputs, or move to an explicit harness suite outside `ci`; a source check forbids rows that launch `make` or `graph` against the shared repository | G43 |
| P5-4 | Declared environment: a registry of every harness variable, default-deny unit environments, one typed unit context document, fixture bindings in that document (14.7) | G43, G45 |
| P5-3 | Thin Make: Make only admits the workspace and forwards to the harness; build operations become data with declared inputs, environment keys and outputs; one Go content-addressed store replaces `cache-artifact.sh`, the renderer store and web staging; no unit re-enters Make; one toolchain environment from the pins for builds and tests. **Planned 2026-11-26** (14.24): five steps, P5-3a to P5-3e; P5-3a done (14.25); P5-3b done (14.26); P5-3c done (14.27 to 14.30); P5-3d done (14.31); P5-3e done (14.32); its `ci` passed in P4-7 (13.16), so P5-3 is done | G44 |

P5-0 is small and removes the hazards seen in `ci`. P5-1 makes segments
possible for every check. P5-3 is the largest and needs specification
amendments.

### 14.3 Constraints

- The NLSpec's public-behavior gate requires specification changes before
  target identity, `command_id` or task-surface metadata change. Its
  graph-child clauses encode Make prerequisite semantics.
- The generated-artifact policy requires the three generated `.mk` files.
- The execution topology names Make variables (`output_make_variable`).
- `CARTULARY_MAKE_INPUT_SOURCES` relies on Make's `$(origin)`.
- Retired Make names are part of the command contract.

### 14.4 Decisions

| ID | Decision | Recommendation |
| --- | --- | --- |
| D19 | Approve Phase 5 scope and order (P5-0, P5-1, P5-2, P5-3) | Approve P5-0 now; decide P5-1 to P5-3 after it. **P5-0 and P5-1 approved by the owner 2026-11-26**, with authority to deprecate tests covered elsewhere |
| D20 | Where harness-mechanics probes run | An explicit harness suite outside `ci`, run when harness code changes. **Decided by the owner 2026-11-26: explicit `harness-contract` presets** (14.22) |
| D21 | Approve P5-4 scope and order (P5-4a to P5-4d); P5-4c redefined by the owner on 2026-11-26 as single-writer ownership (14.10), and P5-4d as single owners (14.14) | Approve P5-4a and P5-4b now; decide P5-4c and P5-4d on P5-4b's measurements. **Approved 2026-11-26** |
| D22 | How a unit finds its context document | A path in one variable: it survives Make re-entry and child tools; the admission lease keeps its file descriptor. **Approved 2026-11-26** |
| D23 | P5-4 against P5-2 and P5-3 | P5-4a and P5-4b before P5-2, since unnesting is simpler once children start from a declared environment; mode switches leave with P5-3. **Approved 2026-11-26** |
| D24 | Where the P5-3 store lives | Repository-local `.cache/cartulary/store`, beside today's caches, so locks and collection stay within one checkout; sharing across worktrees is a later change. **Approved 2026-11-26** |
| D25 | How conventional paths stay valid | Published views swapped by rename: single-link copies for files and an atomically renamed tree for directories. Never a symbolic link, which the container build would copy as a link. **Approved 2026-11-26**; files changed from hard links to copies in P5-3b, because product code opens its own executable only as a single-link file |
| D26 | cgo for shipped binaries | `CGO_ENABLED=0` everywhere, as tests and the package probes already use; adopted only if the release package rows pass. **Approved 2026-11-26; adopted in P5-3d (14.31)**: the release package rows passed with cgo-free binaries |
| D27 | Checkout-independent binaries | `-trimpath` for product binaries, so a binary's digest does not depend on the checkout path; the one-time digest change is recorded. **Approved 2026-11-26; adopted in P5-3d (14.31)** for every store-built Go binary, harness binaries included, since none reads its source paths |
| D28 | Cache controls | Keep the public `CARTULARY_BUILD_CACHE_DISABLE` and `CARTULARY_FORCE_REBUILD` as the store's two controls; fold the readiness, reinstall and static-analysis variants into them. **Approved 2026-11-26** |
| D29 | Web bundle flags and the output mode | Bundles always carry source maps, as every default and ci build did; the verbose output mode no longer changes the bundle or the server's embedded archive. Taken in P5-3c step 2 (14.28). **Decided by the owner 2026-11-26: hidden source maps; the production package leaves them out, so the server serves no source** (14.29) |

### 14.5 Fences (P5-0)

Approved by the owner on 2026-11-26 (D19, P5-0 only).

- **Nested environment.** The runtime records in
  `CARTULARY_HARNESS_UNIT_OVERLAY` what each unit's own overlay replaced: its
  planned command environment and, for Go units, the runtime's Go binding.
  `harnessruntime.NestedEnvironment` undoes it. The three Go-hosted nested
  launches (`native_graph_observations`, `native_selected_service_lifecycle`,
  `native_nested_cancellation`) start from it instead of their test's
  `CGO_ENABLED=0`, `GOENV=off` Go build context. Their builds therefore key
  like the enclosing run's and are cache hits. This replaces the planned
  private build root: a nested build with matching keys writes nothing, so a
  second output tree is unnecessary. Specification amended.
- **Renderer prerequisite.** In graph-child mode the server-harness build no
  longer re-runs the renderer build through Make; the graph already orders it.
- **Nested failures.** The nested launch sites report the last 4 KiB of
  output (they printed the first 4 KiB) and the nested run's own failure class
  and reason. While running these segments, a compile error in a boundary test
  surfaced only as `infra/missing_selector_result`, with the compiler text
  left in the unit's standard output. The Go row runner now puts the last
  4 KiB of compiler output at the head of the failure detail
  (`[GO BUILD FAILURE]`). Specification amended.
- **Moved to P5-3.** Publishing a binary and its cryptographic receipt as one
  unit needs a single pointer over a content-addressed directory, which is
  P5-3's store. With the environment fence, no nested build republishes them
  during a run.

`native_graph_observations`, one row with two nested graphs:

| Segment | Renderer receipt | Shared server-harness binary | New build cache records | Nested server-harness build |
| --- | --- | --- | --- | --- |
| `p50-nested-before` (HEAD) | Moved to `c9d0…` | Replaced (`101da0…` → `dd659a…`) | `build-migrate`, `build-server-harness`, `testservices-build`: one each | 9.6 s; re-ran the renderer |
| `p50-nested-steady` (fenced, second run) | Stayed `d438…` | Unchanged | None | 1.1 s |

The nested https graph took 28.8 s against 46.3 s. The rows whose launch code
changed pass (`p50-nest2`, `p50-units`). Not exercised: the nested launch
sites' failure reporting, which needs a failing nested graph; compilation
covers it.

### 14.6 Flat Catalog (P5-1)

Approved by the owner on 2026-11-26, with authority to deprecate tests covered
elsewhere.

- **Every test script is a row.** 99 of 150 policy operations had no row. Of
  those, 23 ran repository test scripts: `make test-slice … ROWS=` could not
  reach them, and their failures were operation failures, not row results. 20
  now have shell rows with the existing operation binding. 19 are
  `explicit_only`, because they ran only in the explicit `harness-contract`
  suites, and their suites keep running them. `public_wrapper_smoke` is
  `standard`, because it already ran in `check` and `ci` through
  `contract_smoke`. Owners follow the existing bound rows: 16 in
  `harness.command_surface` (the release task-surface test moved there in
  P5-4b, because explicit-only `harness.release` rows are release package
  rows), and two each in `harness.evidence_accounting` and
  `harness.generated_artifacts`. One shell
  verification, `harness.command_surface.verification.helper_scripts`, covers
  the harness helper scripts. Of the other 76 unbound operations, four run
  `go test` directly (below); the rest are commands (lints, static analysis,
  builds, dev and db tools) that keep their own public targets.
- **Enforced.** The catalog's source coverage now includes the shell runner,
  which it skipped before. Every operation that runs a `tests/test-*.sh` or
  `tests/test-*.mjs` script must be selected by exactly one shell row. Two
  operations may run the same script only for different cases: environment
  assignments other than output presentation, or arguments after the script.
  Violations are `catalog_coverage` failures (specification amended).
- **Duplicates removed.** Five operations re-ran tests that cataloged rows or
  bound operations already run:
  - `assurance_observability`, `assurance_agent_finalize` and
    `assurance_canonical_evidence` ran the same files as the `ci` operations
    `harness_observation_contract` and `harness_evidence_contract`;
  - `assurance_fixture_broker_matrix` and
    `assurance_work_graph_scheduler_matrix` ran Go tests that the rows
    `harness.browser.unit.native_fixtures` and
    `harness.command_surface.unit.native_runtime` select.

  `contract_regression` now lists the covering operations and rows, so the
  regression suite keeps its coverage (49 planned units).
- **Unchanged composition.** `check` and `ci` plan the same 366 and 501 units
  as before. Their only new row is `public_wrapper_smoke`, bound to a unit they
  already ran.
- **Kept.** `harness_fixture_contract` and `harness_runtime_contract` run whole
  harness packages under `-race`. That coverage exists nowhere else, so these
  are not duplicates, but they are tests outside the catalog. The catalog
  already has a per-row race context (`go_race`); a selection-level race
  context would let these suites select rows instead.
- **Selection nesting stays.** Six selections contain other selections. They
  compose lists at plan time and create no nested execution, so expanding them
  would duplicate member lists without removing a hazard.

Segments: the cache test and `public_wrapper_smoke` each ran alone through
their new rows and passed (`p51-cs`). The catalog's own test rows, which hold
the new shell-coverage test, pass (`p51-ea`, `p51-ea2`).

### 14.7 Declared Environment (P5-4, planned)

Status: planned 2026-11-26 at the owner's request. D21 to D23 approved as recommended on 2026-11-26; P5-4a and P5-4b done (14.8, 14.9).

**Problem (G45).** A unit's environment starts as a copy of the graph
process's environment. That copy holds the user's shell (72 variables on the
reference host) and up to 127 names Make exports. The planner then clears the
public inputs, and the runtime adds its own variables. Harness code reads
these names:

| Role | Names | References |
| --- | ---: | ---: |
| Harness context (run identity, results root, lease, suite runtime, fixture identity, failure context) | 52 | 2,063 |
| Fixture and service bindings (PostgreSQL, object store, browser stacks, test services) | 105 | 801 |
| Product configuration (`CARTULARY__*`) | 97 | 486 |
| Mode switches (graph child, skip prerequisites, suppress child success, preparation policy, build-cache switches) | 9 | 418 |
| Not yet classified (step runtime, readiness, layout, visual renderer, dev stack, release packaging) | 337 | 1,718 |

Consequences already seen in this phase:

- The Go test environment leaked into nested builds (G43).
- The owner keeps 342 `env -u` entries by hand.
- Each nested launch site kept its own strip list; P5-0 replaced them with
  an overlay record, which is one more variable.
- Mode switches make one Make target two programs.
- An unread or misspelled name does nothing and reports nothing.

The specification already closes public inputs: undeclared public inputs must
not reach children (`child_forwarding`). P5-4 extends that rule to every
harness variable.

**Target.** Environment variables remain at three boundaries only:

1. Public inputs of `make <target>`, already declared.
2. Variables that external tools read themselves (`PATH`, `HOME`, `LANG`,
   `GOCACHE`, `GOFLAGS`, `PLAYWRIGHT_BROWSERS_PATH`, `NODE_OPTIONS`).
3. Product configuration (`CARTULARY__*`) for product processes that tests
   start.

Everything the harness passes to its own code travels in one typed document
per unit.

**Workstreams.**

| Step | Work | Exit |
| --- | --- | --- |
| P5-4a | Environment registry. An authored `tools/harness_environment_registry.json` lists every name harness Go, Node and shell code reads or writes, with its role, writer and scope (top level, unit, nested). A source check rejects a read of an unregistered name and a registered name that nothing reads. | Every name registered or deleted, including the 337 not yet classified; the source check runs in `check` |
| P5-4b | Default-deny unit environment. The runtime builds each unit's environment from the registry's unit-scope names, the runner's declared tool variables and its own bindings, never by copying its parent. Nested launches build from the registry's top-level scope. | The 342 `env -u` entries, the remaining strip lists and `CARTULARY_HARNESS_UNIT_OVERLAY` removed; each runner's rows pass on segments, then one `check` |
| P5-4c | Single-writer ownership (redefined 2026-11-26, 14.10). Every internal harness variable has one owning component that writes it; only the planner and runtime write what the test population sees; components that start their own processes use their own names and build their children's environment explicitly. The registry declares components and writers, and its check rejects write sites outside the owner | Every invocation-context, step-runtime and fixture-binding name has one writer; the check runs in `check` |
| P5-4d | Single owners (redefined 2026-11-26, 14.14). Each remaining name has one owning component and an owner function; the registry's `owners` section declares them and its check rejects any other write. Product processes keep receiving `CARTULARY__*` configuration. | Every multi-writer invocation-context, fixture-binding and step-runtime name has an owner |

The nine mode switches leave with P5-3, when no unit re-enters Make.

**Order and validation.** P5-4a comes first because it measures and freezes
the surface. P5-4b is small and removes the leak class. P5-4c and P5-4d are
wide but mechanical. Every slice is proven on segments first: the rows of each
runner it touches, then one `check` at the end of P5-4b and of P5-4c. `ci`
folds into P4-7's final validation.

**Risks.**

- A unit that silently relies on an inherited variable fails under
  default-deny. The registry's source check finds static reads. A diagnostic
  mode that records each name the runtime withheld finds dynamic ones, such as
  names built at run time or read by child tools.
- Tools that read their own variables (`go`, `node`, `pnpm`, Playwright,
  Docker) need those names declared per runner.
- Until P5-3, operation units re-enter Make, so Make's exported variables
  remain a declared scope.

**Specification.** Amend the public-input forwarding rule (Section 5.5) to
cover every harness name, the Go row runner's binding (REQ-872) and the launch
context. Add the `cartulary.harness_unit_context.v1` schema and the runner
registry's tool-variable declarations.

### 14.8 Environment Registry (P5-4a)

- **Registry.** `tools/harness_environment_registry.json` registers 480
  `CARTULARY_*` names in eight roles; the task surface's 8 declared public
  inputs cover the rest of the 488 names harness code mentions.

  | Role | Names |
  | --- | ---: |
  | `fixture_binding` | 186 |
  | `test_internal` | 85 |
  | `invocation_context` | 49 |
  | `tool_option` | 43 |
  | `step_runtime` | 35 |
  | `location` | 34 |
  | `product_interface` | 28 |
  | `mode_switch` | 20 |

  The registry names its harness and excluded path scopes; every other
  admitted path is product code. Roles are a first classification from name
  families and where each name is mentioned; P5-4b refines them when the
  runtime first uses them.
- **Check.** `harness.environment_registry_check` fails on an unregistered
  name, a stale registration, a name in two roles, a declared input registered
  again, or a product boundary mismatch: a name both sides mention must be a
  `product_interface`, and only such a name. It runs in `check`, `ci` and
  `make source-check` (`CHECK=surface`, `CHECK=all`); its tests have their own
  row (`harness.command_surface.behavior.environment_registry`). Specification
  amended (Section 5.5).
- **Deleted.** `CARTULARY_HARNESS_GRAPH_ARTIFACT_CHILD` was set by the review
  recipes and stripped by 38 operations, but its only reader was a Make macro
  the generated surface never emits. The switch, the macro and the 38 strip
  entries are gone.
- **Boundary findings.** The run-evidence package
  `internal/platform/harnessruntime` is harness code compiled only into the
  harness server profile; it now sits in harness scope. The product reads
  three harness test hooks (`ENABLE_TEST_ROUTES`, `TEST_RUNTIME_MARKER`,
  `TEST_ROUTE_TOKEN`); the registry marks them `product_interface`, so the
  dependency is visible.
- **Left for P5-4b.** 101 names are mentioned exactly once. Most are knobs read
  with a default or child markers defined as constants, but each is a
  candidate for deletion when P5-4b decides which names reach units.

### 14.9 Default-Deny Unit Environment (P5-4b)

- **Change.** A unit inherits only declared names from the environment its graph
  starts in. The planner derives the set and passes it with the launch state;
  the runtime filters before it clears public inputs and adds forwarded inputs,
  bindings and its own variables. The set is:
  - registered names outside `product_interface` and `test_internal`, so an
    operator's shell cannot inject product configuration or test markers;
  - the registry's new `inherited` process and tool names (44) and prefixes
    (`LC_`, `TESTCONTAINERS_`);
  - the task surface's global inputs;
  - the Make variables operation executions name.

  Specification amended (Section 5.5).
- **Measured.** A unit captured from a live run had 164 variables before and
  100 after. Of the 72 shell variables, 8 still reach it (`HOME`, `LANG`,
  `LOGNAME`, `PATH`, `SHELL`, `TERM`, `USER`, `XDG_RUNTIME_DIR`). The 64
  withheld include the coding agent's variables, among them a messaging token
  and the user's email address, which every test process had received.
- **Defects found on segments.**
  - The first attempt failed every run within 2 s. The operation runner
    resolves the Make variables an operation's execution names from its
    environment, and a recipe's bindings do not cover all of them. They are
    now inherited, derived from the same owner data the Make renderer exports.
  - The planner row caught a P5-1 regression: explicit-only `harness.release`
    rows are release package rows, so the release task-surface row moved to
    `harness.command_surface`.
- **Strip entries.** The 38 `-u CARTULARY_MAKE_INPUT_SOURCES` entries were dead:
  the plan clears that name before any unit sees it. They are removed.
- **Plan correction.** 14.7 expected P5-4b to remove all strip entries and the
  P5-0 overlay record. Both stay:
  - The 226 remaining entries strip the runtime's own mode switches
    (`GRAPH_CHILD`, `SKIP_PREREQUISITES`, `SUPPRESS_CHILD_SUCCESS`) and
    inherited declared names (`CARTULARY_TEST_TARGET`, `VERBOSE`,
    `CI_VERBOSE`) before a unit runs `make` again.
  - A nested `make` launched from a Go test still starts from that test's
    process, so the overlay record keeps its `CGO_ENABLED=0` context out of
    nested builds.

  Both leave with P5-3, when no unit re-enters Make.
- **Validation.** Segments across every runner (Go, PostgreSQL-backed Go, the
  installed renderer, Vitest, a browser group, nested graphs, shell operations)
  pass. Diagnostic `check` `p57-check01` passes, 1,894 rows, graph 576 s.

### 14.10 P5-4c Redefined: Single-Writer Ownership

Status: redefined by the owner on 2026-11-26; replaces the typed context document.

- **Why.** The context document assumed each context variable had one writer,
  the runtime's process launcher. A write-site scan found 89 harness variables
  written by more than one component. The admission lease alone is written by
  the runtime, the fixture suite, the UI-review driver and the services
  session, and every child reads it as "the lease I'm under". A launcher that
  forgets to set its own value silently passes on a grandparent's. The
  suite-runtime handles belong to the services session but are also written by
  browser, readiness and review code. Changing how values travel would not fix
  that; giving each name one writer does.
- **Rule.** Every internal harness variable has one owning component, and only
  that component writes it. Only the planner and runtime write what the test
  population sees. A component that starts its own processes uses its own
  names, which units never inherit, and builds its children's environment
  explicitly instead of copying its own (default-deny at every launcher). Public
  inputs and product configuration stay writable by any launcher, because
  setting a command's inputs or a product's configuration is what launching it
  means.
- **Mechanism.** The registry declares components by path and a writer for each
  owned name; its check rejects a write site outside the owner. Tests are
  exempt, since they fake contexts on purpose.
- **Order.** Invocation context (13 multi-writer names), then step runtime (14),
  then fixture bindings (28, with P5-4d). Mode switches leave with P5-3.

| Multi-writer names by role | Names | Plan |
| --- | ---: | --- |
| Fixture bindings | 28 | One owner each |
| Product interface | 20 | Any launcher; a single product-launch helper later |
| Step runtime | 14 | One owner each |
| Invocation context | 13 | One owner each, first |
| Mode switches | 8 | Removed by P5-3 |
| Locations and public inputs | 6 | Any launcher |

### 14.11 Explicit Child Environments (P5-4c, slice 1)

- **What the write sites showed.** Most of the 89 multi-writer names are not
  rival owners. They are launchers setting a child command's inputs. The
  services session gives its start and terminate commands its own lease, and
  browser acquisition gives its cleanup the suite-runtime handle. Each sets
  the value explicitly, with one meaning. What pollutes is pass-through:
  `{ ...process.env, ... }` hands a child everything the parent had, so a
  value another component set reaches processes it was never meant for. The
  enforceable form of the single-writer rule is therefore: a component that
  starts processes for another component passes on only process and tool
  basics, and forwards or sets every harness variable explicitly.
- **Change.** `childEnvironment` (`tools/harness/runtime/child-environment.mjs`)
  builds those environments. It passes the registry's inherited basics and the
  global inputs, the names the launcher forwards (`pass`) and the values it
  sets (`set`). Libraries that read harness variables from a given environment
  declare them: `runtimeEnvironment` (the session client and native session
  command) and `launchEnvironment` (launch contexts). The services session,
  frontend publication and browser acquisition use it, and the registry's new
  `explicit_launchers` scope makes the check reject any pass-through in their
  files. The browser stack's own two spawns run inside the unit and carry an
  explicit marker. Specification amended.
- **A collision this removes.** A services session is a standalone suite
  command and should request the full service scope. Started from inside a
  unit, it inherited the unit's narrower service selection
  (`CARTULARY_HARNESS_SERVICE_DEPENDENCIES`) by pass-through.
- **Hidden dependencies the segments exposed.**
  - Browser stack retirement needs the group's object-store binding (the
    `S3TEST` names and the service selection its suite hash covers). It now
    forwards that binding by name, and the stack no longer fails to clean up.
  - Recovery records need the session client's run placement and recovery
    attempt. That interface is now declared as `runtimeEnvironment`.
- **Remaining.** Slice 2: the UI-review recipes and native client. Then the Go
  launchers outside the runtime (`harnessaccount`, `harnessreview`,
  `processtest`, `recoverybrowsertest`, `webstacklisten`). Then the step-runtime
  and fixture-binding owners, with P5-4d. Top-level tools that hand the
  operator's environment to `docker`, `go` or `package.sh` are left as they
  are, because they do not feed the test population.

### 14.12 Explicit Child Environments (P5-4c, slice 2)

- **Change.** The UI-review chain runs `make ui-review`, then the native
  client, the Go review driver, the Node adapter, the recipes and finally the
  operation runner. Its two Node launchers copied their parent's environment
  and deleted a regular expression of name families. That is default-allow:
  anything the expression missed, such as shell, agent and editor variables,
  crossed, and a Go test's `GOROOT` needed its own deletion. Both now use
  `childEnvironment` and forward one declared set, `reviewForwarded`: the Make
  variables operation executions name, minus public target inputs, plus
  `PLAYWRIGHT_BROWSERS_PATH`. The deletion expressions and the `GOROOT` special
  case are gone. The recipe environment is passed as `recipe`, because it is
  an explicit object, not the process environment.
- **Found while converting.** Operation executions name a public review input
  (`REVIEW_PROFILE`), so the operation-variable set alone would have let it
  cross. Public inputs reach the native review owner only through its request,
  so the forwarded set excludes them.
- **Validation.** All eight UI-review rows pass, including both seeded rows,
  which drive the whole chain against a live browser stack.
- **Remaining.** The Go launchers outside the runtime (`harnessaccount`,
  `harnessreview`, `processtest`, `recoverybrowsertest`, `webstacklisten`).
  Then single owners for the step-runtime and fixture-binding names, with
  P5-4d.

### 14.13 Explicit Child Environments (P5-4c, slice 3)

- **Classification.** Five Go sites copied `os.Environ()` into a child.
  - Three are correct as they are. `harnessaccount` wraps the user's public
    command for accounting, so the command must see its full environment.
    `webstacklisten` wraps the browser stack's backend inside the unit's own
    fixture. `harnessreview` copies an environment the native client already
    made explicit in slice 2.
  - Two are outside riders that start product processes from Go tests:
    `processtest`, which starts the server, and the recovery browser test's
    operator launcher. The server received the whole test-unit environment:
    harness context, fixture bindings, the Go build context and the test master
    key the runtime binds into Go units. The operator received every
    non-`CARTULARY_` variable, including the operator's shell and agent
    settings.
- **Change.** `internal/testutil/childenv` is the Go counterpart of
  `childEnvironment` and reads the same registry and task-surface
  declarations. Both launchers use it. Their configuration was already
  explicit (`configtest` sets the master key and secrets), so nothing they
  needed came by inheritance. The registry check now also flags
  `append(os.Environ(), ...)`, `range os.Environ()` and `Env = os.Environ()` in
  Go launcher files; seven files are in the launcher scope. The new package's
  test has its own row (`harness.command_surface.unit.child_environment`).
  Specification amended.
- **Validation.** Every row that starts a server or operator through these
  launchers passes: 18 `app.server` rows, the recovery process rows and the
  three restore browser rows, and the extensions and network-flow
  packaged-server rows. Staticcheck caught a helper the change left unused
  (`envPairs`); it is removed.
- **Remaining in P5-4c.** Single owners for the step-runtime and
  fixture-binding names, taken with P5-4d.


### 14.14 Single Writers (P5-4d, slice 1)

Status: P5-4d redefined by the owner on 2026-11-26. Instead of moving fixture
bindings into a typed document (14.7), it gives each name one writer, the rule
of 14.10.

- **Mechanism.** The registry gains `owners`. Each component names its paths
  and the names that only it writes. The registry check rejects any write of
  an owned name outside the owner's paths in Node or Go code that is not a
  test. A write is:
  - a bracket, property or map-key assignment;
  - a `Setenv`;
  - a `NAME=value` literal;
  - in Go, any of these through a constant declared for the name.

  A read, a switch case or forwarding by name is not a write. Shell is not
  checked, because its writes are prefixes or exports scoped to one command.
  Specification amended.
- **Owners.**

  | Component | Owned names | Writer functions | Paths |
  | --- | --- | --- | --- |
  | `runtime_session` | Suite-runtime root, lease and run ID (3) | `runtimeHandleEnvironment` | Session client, `harnesssession` |
  | `suite_services` | Suite ID, call mode, lifecycle mode, persistent borrower (4) | `suiteAttachmentEnvironment`, `suiteservices.Attachment` | Services session, `suiteservices`, `testservices` |
  | `runtime_binaries` | The seven runtime binary paths (7) | `runtimeBinaryEnvironment`, the planner's launch bindings | Runtime binary registry, `harnessplan`, `Makefile` |

- **What moved.**
  - These callers now call the owner functions instead of spelling the names:
    the services session's start, attach and terminate; browser acquisition's
    two borrows and its cleanup; frontend publication; and the UI-review
    recipes.
  - In Go, the managed-suite fixture and its recovery set the suite ID through
    `suiteservices.Attachment`. `testservices` uses it for its three owned
    starts.
- **A second writer removed.** The Go review server filled in its own defaults
  for four of the seven binary paths. That was a copy of the planner's
  bindings, and it had no operator, server or sourcecheck path. The native
  review client launches the review server. It now sets all seven paths
  through `runtimeBinaryEnvironment`, and the review server only reads them.
- **Validation.** With the owners declared, the check first found two
  writers: the managed-suite fixture's suite ID and the review server's
  defaults. Both are converted, and the check now passes with no findings.
  The owner scan adds about 0.1 to 0.4 s to the check's 3 to 4 s. Every
  segment passes:
  - the registry and child-environment rows, with two new owner tests;
  - the `suiteservices` helper row, with a new `Attachment` test, and current
    epoch evidence;
  - the native fixture, native review, test-services lifecycle and broker
    smoke rows;
  - local session, UI-review lifecycle and execution, artifact assurance and
    the seeded default review;
  - the incidents browser row.
- **Remaining.** By the 2026-11-26 write-site scan, these names still have
  more than one writer and no owner:
  - 11 invocation-context names, among them run ID, target, work unit,
    admission lease and service selection;
  - 20 fixture bindings: the browser stack, PostgreSQL and object-store
    allocation, and service-binding leases;
  - the 14 step-runtime names.

### 14.15 Single Writers: Invocation Context (P5-4d, slice 2)

- **What the write sites showed.** The 11 invocation-context names had 70
  write sites in Node and Go. Almost all were launchers giving a child command
  its context, setting each name by hand:
  - which run it is and where results go;
  - which target and work unit it reports for;
  - which admission lease it runs under;
  - where its inputs came from.

  Two names already had one writer: the runner script and the runtime's
  failure context.
- **Owner.** The new `run_context` owner holds the 10 context names plus the
  results root, which every one of those sites set alongside the run ID.
  - The Node writer is `tools/harness/contract/run-context.mjs`. The Go writer
    is `internal/testutil/runcontext`, a package with no dependencies, so the
    planner can use it without importing test support.
  - `Context` writes only the fields that are set, because an empty identity
    or lease is never meaningful.
  - The service selection and input sources always write, because an empty
    list means "none" rather than "inherit". The planner and managed suite
    rely on that difference.
  - The generated Make entry point keeps writing the names for top-level
    commands. Its renderer is in the owner's paths.

  The runner script and the failure context each get their existing writer as
  owner (`runner_context`, `runtime_failure_scope`).
- **What moved.** Every other writer now calls the owner:
  - Go: the planner, runtime, fixtures, review driver, session, stress,
    accounting and `testservices`;
  - Node: the services session, browser acquisition, frontend publication,
    review recipes and adapter, operation runner, runner CLI, finalizer,
    evidence and release CLIs, and the renderer build.

  Two false positives became simpler code:
  - the contract's two-entry defaults object is now one constant;
  - the tool-run summary records its settings from a list of names.
- **Found by the segments.**
  - The `routing_contract` row had been failing since P5-1. It runs only in
    `ci`, so the P5-1 segments did not include it. P5-1 gave the command
    surface 15 explicit-only rows, but a guide test still assumed the owner
    had none and therefore planned nothing. The test now uses an
    explicit-free owner from the catalog for that property.
  - No explicit command binds those 15 rows, so they run only through
    `test-slice`. Several of them are nested real-target runs, which are P5-2
    material.
  - `native_fixture_lifecycle` failed once because I edited a tracked file
    while the segment ran. Its fixture compares the prepared frontend's source
    digest with the tree's current digest. It passes on rerun.
- **Validation.** The registry check has no findings. Every segment passes:
  - 14 command-surface rows: the planner, native runtime, stress, scheduler,
    registry parity, the release task surface, Node bootstrap, pinned tools,
    three real-output cases and the registry and context rows;
  - 7 evidence-accounting rows, including both invocation-accounting rows;
  - 3 release rows;
  - the routing contract;
  - 15 native fixture, review and test-services rows;
  - the browser review chain with the seeded review;
  - the installed renderer row;
  - the incidents browser row.

  The renderer installation was reused, so the renderer build's changed line
  did not run.
- **Remaining.** By the same scan, 20 fixture bindings (the browser stack,
  PostgreSQL and object-store allocation, and service-binding leases) and the
  14 step-runtime names still have more than one writer.

### 14.16 Single Writers: Fixture Bindings (P5-4d, slice 3)

- **What the 20 names turned out to be.** The scan's count of fixture bindings
  with more than one writer overcounted, in three ways:
  - **Product secrets.** Seven names (the primary object-store endpoint,
    credentials, bucket and TLS switch, the primary runtime DSN and a conflict
    token) are product secrets. The server reads them by a computed name, and
    the browser stack and dev stack each set them for the server they start.
    Like product configuration, any launcher may set them. Their
    `fixture_binding` role is a misfiling, because product code computes
    their names instead of naming them.
  - **Shell reads.** Five names had only one Node or Go writer; the scan had
    counted shell reads with defaults (`${NAME:-}`) as writes. These are the
    cohort label, acquisition file, session lease file, services binding
    lease and Playwright worker offset.
  - **Real second writers.** Eight names did have several: the browser stage,
    runtime profile, service requirement, session group and reset drain
    timeout; the resource dependencies; and the PostgreSQL isolation and
    allocation reference.
- **Owners.**

  | Component | Owned names | Writer functions | Paths |
  | --- | --- | --- | --- |
  | `browser_binding` (new) | The browser stage, runtime and resource profiles, service requirement, session contract and group, stack key, preparation label and timeout, reset drain timeout, cohort label, acquisition file, session lease file and private session root (14) | `browserBindingEnvironment`, `browserbinding.Binding` | `browser-binding.mjs`, `internal/testutil/browserbinding` |
  | `run_context` | Adds the resource dependencies, an always-written JSON list | `resourceDependenciesEnvironment`, `runcontext.ResourceDependencies` | As before |
  | `suite_services` | Adds the PostgreSQL isolation and allocation reference, always written together | `postgresAllocationEnvironment`, `suiteservices.PostgresAllocation` | As before |

  The browser binding owns the single-writer browser names too. The planner
  and fixture write them in the same statements as the contested ones, so
  each site now builds one binding. `browserbinding` has no dependencies, so
  the planner can use it.
- **Write semantics.**
  - **Browser binding: only set fields.** Every reader treats an empty
    binding value as unset. All 47 batch partitions set every planner field.
  - **Resource dependencies and allocation: always written.** The old code
    wrote empty values there to clear inherited ones.
- **What moved.**
  - **Planner.** Its browser units and fixture-snapshot builders.
  - **Browser fixture.** Its stack environment, cohort label, acquisition
    file, stack attachment and reset.
  - **Six resource-dependency sites.** Attachment, proxy, renderer, managed
    suite (two) and work; the fixtures' private JSON helper is gone.
  - **Elsewhere.** The runtime's empty list, the review driver's profile,
    the UI-review recipes, the browser cohort CLI and the services session's
    allocation.
- **Planner equivalence.** I planned `ci` and `release-measure` with and
  without the planner change. Every unit's semantic digest and both graph
  digests match. The semantic digest covers the unit's command environment.
  The plans cover 27 `ci` browser groups and 33 measurement groups with their
  4 fixture-snapshot builders. Fixture-profile cohorts run only in
  measurement, which is too heavy for a segment.
- **Validation.** The registry check has no findings. Every segment passes:
  - the browser-binding, context, registry and planner rows;
  - the `suiteservices` helper row, with a new allocation test;
  - 16 native fixture, review and test-services rows, including the
    object-store namespace lifecycle;
  - the browser review chain with both seeded reviews;
  - the object-store proxy's streaming row;
  - a transaction and a dedicated PostgreSQL row;
  - the incidents browser row, which exercises the planner's browser
    binding, the stack fixture, and the renderer and work leases.
- **Remaining.**
  - The 14 step-runtime names.
  - Shell writers are still not checked. Inside the browser stack, shell
    scripts still set names for their own children; for example
    `start-web-e2e.sh` passes the session lease file to its Node helper.

### 14.17 Single Writers: Step Runtime and Shell (P5-4d, slice 4)

- **What the write sites showed.** Shell writes all 14 step-runtime names,
  so the check could not see any of them.
  - **The step protocol was written four times.** `step-runtime.sh` (twice),
    `run-vitest-step.sh` and `run-playwright-step.sh` each spelled out the
    same twelve summary names for the summary helper: label, directory,
    command, start and end, three durations, exit status, runner log and the
    two output logs.
  - **The timing bucket.** The browser stack set it as a prefix on its seven
    timed steps.
  - **The step artifact directory.** The Go runtime writes it for units and
    the step runtime for steps.
- **The check now reads shell and Make recipes.** In those files a write is:
  - an assignment or a command prefix;
  - an `export`, `local`, `readonly` or `declare`;
  - a `${NAME=...}` expansion.

  Comment lines, quoted text and test scripts are not checked. Once shell
  was checked, nine shell writes of names owned in slices 1 to 3 appeared:
  - **Entry points.** `admission.sh` creates the accounted invocation root,
    and `step-runtime.sh` resolves run placement for top-level steps. Both
    join the `run_context` owner's paths, like the Makefile.
  - **The browser stack.** `start-web-e2e.sh` and `playwright-owned-stack.sh`
    canonicalize the runtime profile they receive and pass it, with the
    session lease file, to their own processes. They join the
    `browser_binding` owner's paths, because the stack is where the binding
    takes effect.
  - **Launchers setting a child's target.**
    - `build-web-artifact.sh` now passes `--target` to the step runner.
    - `build-go-artifact.sh` re-set the target it had just read from its own
      environment, so it no longer sets it.
    - The generate drift check unsets the inherited target, so the nested
      `generate` recipe uses its own target, as it declares.
- **Owners.**
  - **`step_runtime` (new).** It owns the 12 summary names and the timing
    bucket, and its only path is `step-runtime.sh`.
  - **One summary writer.** `step_publish_summary` writes those names from
    named fields: a field that is not given is not set, and one given empty
    is set empty. All four writers now call it. Names specific to one step
    kind, such as the Vitest request or the Playwright output directory, are
    single-writer and still reach the helper from the caller.
  - **New step-runner options.** `run_step_command` and `run-step.sh` accept
    `--target` and `--timing-bucket`. They set them as function-local exports,
    so nested steps still inherit the enclosing step's bucket and the values
    are restored on return.
  - **Artifact directory.** It joins `run_context`: `runcontext.Context`
    gains `ArtifactDir`, and the Node form gains `artifactDir`.
- **Validation.** The registry check has no findings, and its tests cover
  shell writes. Every segment passes:
  - `make generate`, which runs the changed step runtime at top level;
  - the build-artifact, generate-drift, capacity-failure, release-task-surface,
    registry-parity and native-runtime rows;
  - the Vitest, Playwright and shell step accounting rows;
  - artifact assurance, the seeded review and native fixture lifecycle;
  - the incidents browser row;
  - script lint and the full source-check, whose drift check runs the nested
    `generate` with the target unset.
- **Remaining.** Every multi-writer invocation-context, fixture-binding and
  step-runtime name now has one owner, which meets the P5-4d exit criterion.
  The check does not see:
  - a quoted shell assignment such as `env "NAME=value"`;
  - a write through a variable key.

  The seven product secrets keep a misfiled `fixture_binding` role.
- **Close-out check.** `p66-check01` passed all 1,897 rows. It failed one
  operation: ShellCheck found the `target` variable this slice left unused in
  `build-go-artifact.sh`. The script now only requires the target. The shell
  lint and build-artifact rows pass, and the full `check` was not repeated.
  The graph took 617 s against 577 s at P5-4b, but unit work fell by 121 s
  and the same units finish last. Section 14.18 traces the 40 s to a
  stranded PostgreSQL generation, not to P5-4.

### 14.18 P5-4 Timing: A Stranded Generation

- **Question.** `p66-check01` took 617 s against 577 s at P5-4b
  (`p57-check01`). A second check, `p67-check02`, took 674 s.
- **Not P5-4.** Unit work fell in each run (7,559, 7,438 and 7,145 s), and so
  did PostgreSQL work (4,312, 4,048 and 3,920 s). The PostgreSQL lanes were
  busy less of the time:

  | Run | Running PostgreSQL units, steady state | Waiting units are blocked on |
  | --- | ---: | --- |
  | `p57-check01` | 8.0 | `postgres` and `postgres_generation`, 8 holders |
  | `p66-check01` | 7.0 | `postgres_generation` only, 7 holders |
  | `p67-check02` | 7.0 | `postgres_generation` only, 7 holders |

- **The holder.** Host-admission decisions in `p66` and `p67` show the same
  generation resident from t = 0 to the end of each run. The host-admission
  ledger holds three residents owned by the dead process of `p58-browser`, a
  P5-4c segment run:
  - an object store;
  - a PostgreSQL generation;
  - a browser stack.

  That run's cleanup failed at the `browser_namespace` stage, so its runtime
  was preserved for recovery. No container or process remains; only the
  ledger charge does. `make test-run-recovery-status` reports the run as
  `runtime_bound`.
- **Why startup recovery missed it.** Every close path fences detail producers
  first, and fencing writes the `finalizing` seal. That includes the failure
  path, `PreserveRecovery`, so a preserved runtime is sealed while it still
  holds resources. Startup recovery skips sealed roots because the spec says
  "a sealed root drained its resources before sealing". That is false for
  preserved runtimes. It also conflicts with the same paragraph's rule that a
  stopped or killed run never leaves admission capacity charged for later
  runs (G46).
- **Proposed repair (needs owner approval).** Amend the rule so startup
  recovery decides by resource records rather than by the seal:
  - a dead root with unresolved resource records is recovered, even when
    sealed;
  - a sealed root with none stays for exact recovery of its publication
    authority.

  Then run `make test-run-recover RESULTS_DIR=.cartulary/test-results/p58-browser`
  to release the stranded residents.
- **The `p67` tail.** `p67` rebuilt the report renderer (153 s) instead of
  reusing it (20 to 42 s in the runs before and after). Its installation key
  includes `build-go-artifact.sh`, which the ShellCheck fix changed. The chain
  that followed:
  - The server-harness build waits for the renderer, so it finished at 167 s
    rather than 27 to 49 s.
  - The server-process unit (`internal/app/serverprocess`, 138 s estimated)
    depends on that build.
  - Meanwhile the other PostgreSQL units aged in the queue, and 110
    lower-ranked units started first.
  - The server-process unit ran from 566 s to the end of the run.

  Rank aging adds a unit's wait to its rank, so a long unit that becomes
  eligible late falls behind short units that were eligible earlier.
- **Flake.** In `p67-check02`,
  `TestOrdinaryShutdownAC604_Process/job_ignores_cancellation` received WebSocket
  close status -1 instead of 1001. It then passed three isolated reruns.
  `wstest.RequireClose` does not print the underlying error, so the run cannot
  show whether the socket first saw a message, a reset or EOF.

### 14.19 Startup Recovery by Resource Records (G46)

- **Recovery.** `make test-run-recover RESULTS_DIR=.cartulary/test-results/p58-browser`
  (`p68-recover`) passed. The host-admission ledger now holds no residents,
  and the `p58-browser` runtime root is gone, so all eight PostgreSQL
  generation slots are free.
- **Spec amendment (owner-approved).** In REQ-855, resource records, not the
  finalization seal, now decide whether a dead root needs startup recovery:
  - A run whose cleanup fails seals its root before preserving the resources
    it could not release, so a seal does not prove those resources settled.
  - Recovering a sealed root releases its resources and keeps the sealed,
    resource-free root for exact recovery. A UI-review root can still hold
    terminal publication authority after its resources drain, and its own
    recovery path needs that root.
  - Sealed roots without resource records stay untouched, as before.
- **Implementation.**
  - `harnesssession.DeadRuntimes` offers a dead sealed root only when its
    validated resource journal is non-empty, and reports the seal. A seal
    with unexpected content fails closed.
  - Startup recovery settles a sealed root with `PreserveRecovery` instead of
    `Close`, so the root stays. Explicit `test-run-recover` still closes and
    removes it.
- **Validation.** All passed:
  - `make lint CHECK=go` (`p68-lintgo`);
  - `harness.evidence_accounting.behavior.native_session` (`p68-session`):
    the inspector offers a dead sealed root with a resource record and
    reports its seal. It omits drained and corruptly sealed roots, as well as
    live, busy and foreign ones;
  - `harness.browser.unit.native_fixtures` (`p68-fixtures`): startup recovery
    releases a sealed root's resource, reports it and keeps the seal. It
    leaves a drained sealed root alone;
  - `make lint-markdown` (`p68-md`).
- **Eight legacy roots now fail on every run.** Since the change, each
  top-level graph prints eight `[RECOVERY-FAIL]` lines. They come from the
  October runtimes in `~/.cache/cartulary/harness-scratch/suite-runtime`,
  which the seal rule used to hide. Current recovery cannot admit them:
  - **Six fail as unsafe.** Their resident records name the pre-generation
    ledger `/tmp/cartulary-host-admission-1000` and lack current claims such
    as `postgres_generation`.
  - **Two fail at `process_identity`.** Their helper processes were recorded
    under an earlier boot, which the harness treats as unresolved.

  They hold nothing physically. No ledger, legacy or current, holds their
  residents. No harness container remains, and every anonymous volume dates
  from 23 November or later. Their run directories were deleted, so explicit
  `test-run-recover` cannot settle them either. The owner approved removing
  them, and they were deleted on 2026-11-26. `p69-a11y`, the next graph run,
  reported no recovery failures.

### 14.20 Never-Run Rows

- **Question.** The owner asked to deprecate unused tests.
- **Method.** Every target and suite that runs a work graph was planned, and
  their row sets were compared with the catalog (`p69-plan-*`). That covers
  `check`, `ci`, `test-fast`, `release-check`, `release-measure`, the 11
  `harness-contract` suites, the five `browser-e2e` suites,
  `browser-e2e-visual-update` and `package-inspect CHECK=all`.
  `otel-conformance`, the SeaweedFS gates and `ui-review` run no work graph.
- **Result.** 12 of 2,778 rows were never planned, all `explicit_only`. None
  is dead: each is the only row for its test, and no compatibility code or
  test for retired formats remains.
  - **Four browser accessibility self-tests:** contrast, accessible names and
    presentation restoration (Vitest, `harness-node`), and the accessibility
    observation scenario (Playwright). The helpers they test are used by
    about 30 accessibility and visual specs each. These tests had not run
    since they were added on 2026-10-26, and they pass (`p69-a11y`).
  - **Three spec-required tools:** PostgreSQL transport qualification, reset
    characterization and delegated-cgroup invocation accounting. The harness
    spec defines each as an explicit capability.
  - **Five on-demand evidence rows:** the network-flow import scaling sweep,
    graph capacity certification, and the Entra, VERIS and Windows
    real-release imports. They have not been run in this review.
- **Decision (owner, 2026-11-26).** Promote the four self-tests to `full`,
  where their 23 siblings run, and keep the other eight as on-demand rows.
- **Change.** The four rows' placement is `full`. They join units `ci` already
  runs: the browser batch manifest already partitioned the observation
  scenario, so only the render index digest changed. A task-guide test used
  the contrast row as its explicit-only example; it now uses
  `visual_anchor_geometry`, which `browser-e2e SUITE=visual` plans.
- **Validation.** All passed: `make generate`, `source-check CHECK=catalog`
  and `CHECK=generated`, the `harness.test_catalog.behavior.routing_contract`
  row and `lint CHECK=scripts`. `ci` plans 2,658 rows (2,654 before) in the
  same 506 units, and `check` is unchanged at 1,897 rows. The rows were not
  run inside a full `ci`.

### 14.21 Child CPU Budget (P5-4 follow-up)

- **Defect.** Since P5-4c, a product process that a Go unit starts through
  `childenv.Build` received only the registry's `inherited` names. The plan
  binds `GOMAXPROCS` to a Go unit's CPU tokens, and that binding was dropped.
  The server or operator child therefore ran on every host CPU while its unit
  claimed only its tokens, against REQ-379: "Each child claims exactly its
  scheduler-owned `GOMAXPROCS` CPU budget."
- **Why not `inherited`.** The planner reads the same list to decide what a
  unit takes from its graph's environment. Adding `GOMAXPROCS` there would let
  an operator's shell value reach every non-Go unit.
- **Repair.** The registry gains `budget`, which lists `GOMAXPROCS`:
  - A unit never takes a budget name from its graph's environment.
  - Both child builders, Go `childenv.Build` and Node `childEnvironment`,
    keep the parent's value, so a process a unit starts runs within the
    unit's CPU claim.
  - The registry check validates the list and rejects a budget name that is
    also inherited. Specification amended (Section 5.5).
- **Tests.** The child-environment tests in Go and Node expect the budget to
  pass and the Go build context not to. The planner's preparation test asserts
  that a real plan never inherits `GOMAXPROCS`. The registry tests cover the
  new shape rules.
- **A second P5-4c regression.** The segment failed
  `harness.command_surface.process.processtest_helper_contract`, a `ci`-only
  row:
  - Its tests set the helper mode with `t.Setenv` and relied on the started
    process inheriting it.
  - Under P5-4c's explicit child environments the marker is withheld, so the
    child test binary ran the whole suite instead of serving, and two tests
    timed out.
  - Every launch now passes its helper mode explicitly.

  No segment after P5-4c ran this row, because `check` does not select it.
- **`ci`-only launcher rows.** Eight `full` rows start processes through
  `childenv` and had not run since P5-4c: this row, four `app.server` process
  smokes, the packaged network-flow server and two recovery-browser rows.
  All eight pass with the repair (`p72-cs`, `p72-server`, `p72-nf`,
  `p72-browser`). One of the recovery-browser rows runs in-process lifecycle
  tests and starts no child.
- **Validation.** All passed:
  - `make generate`, which changed nothing (`p71-generate`);
  - `lint CHECK=go` and `lint CHECK=scripts` (`p71-lintgo`,
    `p71-lintscripts`, `p72-lintgo`);
  - the child-environment, registry and planner rows (`p71-cs`);
  - the AC-604 shutdown row (`p71-server`);
  - `source-check CHECK=surface` and `CHECK=generated` (`p71-surface`,
    `p71-generated`);
  - `lint-markdown` (`p72-md`).

  The repaired `processtest` row passes (`p72-cs`). The rest of `ci` has not
  run since P5-4b, so other `ci`-only rows could hide the same inherited-marker
  pattern. The eight rows above are the ones that start processes through
  `childenv`.

### 14.22 Unnesting (P5-2)

Decision D20 (owner, 2026-11-26): nested harness probes run in explicit
`harness-contract` presets, outside `ci`.

- **What nests.** The last retained `ci` with diagnostics (`p46-ci01`) holds
  nested run manifests from exactly six rows, and `p67-check02` holds none:

  | Row | Nested graphs it starts |
  | --- | --- |
  | `native_graph_observations` | two `test-slice` |
  | `native_nested_cancellation` | three `test-slice` |
  | `native_selected_service_lifecycle` | four `harness-contract` |
  | `frontend_artifact_lifetime` | two concurrent `make build` |
  | `real_output_owner_json` | one `test-slice` |
  | `real_output_source_schema` | one `source-check` |

  Other tests call `make` read-only (status, `target-plan`, `-q`, help, retired
  targets) or in scratch fixture repositories, and the physical-fixture
  lifecycle tests start fixtures without a graph. They stay where they are.
  `real_output_invalid_usage` starts no graph and stays in `ci`.
- **Moved.** The six rows are `explicit_only`. Each was already a member of an
  explicit preset, but a selection drops explicit-only rows unless the owner
  lists it in `explicit_selections`. The owner now lists `runtime-boundary`,
  `artifact-consumers`, `execution`, `regression` and `full`. Those five
  presets select no other explicit-only rows, and the presets plan the rows
  they planned before (5, 2, 10, 40 and 57). `ci` plans 2,652 rows in 500
  units (2,658 in 506), and `check` is unchanged.
- **Guard.** The planned source check would have relied on text patterns: a
  scan of every row's sources found ten hits that are messages, scratch
  Makefiles or read-only calls, and a Playwright fixture that no file-level
  rule can see. The runtime decides exactly instead. A graph whose process
  ancestry holds an aggregate graph (`cartulary-harness graph --selection
  aggregate`) working in the same repository stops before planning with
  `config/configuration_error` at the new stage `nested_aggregate` and prints
  `[NESTED-REFUSED] enclosing_target=<target>`. It reads the process table,
  not the environment, because nested launchers clear their children's
  environments. A graph under `test-slice`, an explicit preset or
  `agent-finalize`, or in a scratch repository, is unaffected. Only the
  runtime binary calls `Run`, so no test graph runs in-process. Specification
  amended (the `harness-contract` presets and the startup stage table).
- **Trade-off.** A row that nests but is placed in a daily lane passes its own
  segment and fails in `check` or `ci`, with the refusal line naming the cause.
- **Validation.** All passed (`p74-*`):
  - `make generate`, `lint CHECK=go`, and `source-check CHECK=catalog` and
    `CHECK=generated`;
  - the runtime row, with the new ancestry tests: a fixed process table covers
    `ci`, `check`, an explicit suite, another repository, another program, a
    top-level graph, an exited ancestor and a cyclic ancestry, and a fake
    `/proc` covers the parser;
  - a stand-in process with the argument vector of a `ci` aggregate graph,
    which runs a real `make test-slice`: the nested graph stops with exit 2,
    `[NESTED-REFUSED] enclosing_target=ci` and stage `nested_aggregate`
    (`p74-refused`). The same stand-in naming `harness-contract` lets it run
    (`p74-allowed`);
  - the six moved rows under `test-slice`, whose nested graphs start
    (`p74-nested`, `p74-realout`, `p74-lifetime`);
  - `lint-markdown`.

  No aggregate run was repeated. Retained evidence shows no nested graph in
  `check`, and in `ci` only from the six moved rows.

### 14.23 Environment Tidy (P5-4 follow-up)

- **What remained.** A write-site scan after P5-4d and the budget repair found
  no owner for names that more than one component writes. Apart from the five
  mode switches that P5-3 removes, they fell into four groups.
- **Product configuration under derived names.** Fourteen registered names are
  configuration that the product reads under a name it derives from a
  reference, such as `CARTULARY_S3_<ref>_ENDPOINT` from an object-store
  service reference or `CARTULARY_SECRET_<name>` from a key-ring secret:
  - the primary migration and runtime DSNs;
  - six primary object-store names;
  - six secrets.

  Product code never spells them, so the check could not file them as
  `product_interface`, and they sat in `fixture_binding`. They now have the
  role `product_derived`. Like a product interface, any launcher may set one
  for the product process it starts, and no unit inherits one from its
  graph's environment. The check rejects a `product_derived` name that product
  code spells. Specification amended (Section 5.5).
- **Performance-fixture identity.** The planner, the Go browser fixture and the
  session-evidence module each wrote a cohort's snapshot names:
  - the profile, snapshot key, builder unit, row and predicate;
  - the clone lease and ordinal.

  They join the `browser_binding` owner as seven fields of its Go `Binding`
  and Node `browserBindingEnvironment`, which write only set values. Every
  reader trims and treats an empty value as unset, and a populated fixture
  always has a profile, key, builder and exactly one predicate. So the
  environments the planner writes are unchanged.
- **The cleanup marker becomes an argument.** Two launchers told
  `cartulary-test-services cleanup-web-e2e` through
  `CARTULARY_FIXTURE_PROCESS_CLEANUP_COMPLETE` whether the browser processes
  using a fixture had stopped, and the service set the same marker in its own
  copy of the environment. The command now takes a required
  `--process-cleanup complete|incomplete` and passes it as a parameter to the
  lease cleanup, and the name is gone.
- **Constant Playwright worker names are deleted.**
  `CARTULARY_PLAYWRIGHT_WORKER_COUNT` and `_INDEX_OFFSET` were written by two
  launchers. Every reader only checked that they were `1` and `0`, and the
  configuration already fixes one worker. The names, their readers and five
  Vitest cases that tested those readers are removed, and the configuration
  and parallel-index checks remain. The registry holds 477 names (480 before).
- **The check's blind spots.** The registry check now also counts as a write:
  - a quoted shell assignment word, such as `env "NAME=value"` or an array
    element, unless the line only prints it;
  - a Go or Node loop over a literal list of names that assigns through its
    loop variable.

  The loop rule found one real violation: the browser fixture cleared the
  input-sources name, which `run_context` owns, through a loop. It now calls
  `runcontext.InputSources`. Specification amended.
- **Validation.** All passed (`p75-*`):
  - `make generate`, `make format`;
  - `lint` for Go, scripts, shell, types and frontend;
  - `source-check` for surface (the registry check, with no findings),
    catalog, identity and generated;
  - the registry, browser-binding, planner and owned-stack lifecycle rows;
  - the test-services lifecycle contract, with the new argument rules;
  - the performance-fixture lifecycle unit and integration rows;
  - the trimmed Vitest fixture suite and the UI-review lifecycle, which runs
    the browser acquisition's retirement call;
  - the incidents browser row, which stops a real stack through the new
    cleanup argument;
  - `lint-markdown`.

  Planner equivalence: `release-measure` planned on the committed code and on
  this change has the same graph digest and the same semantic digest for all
  79 units, 62 of them fixture cohorts or builders.
- **Remaining.**
  - The five multi-writer mode switches, which leave with P5-3.
  - 183 names appear in only one file and 85 only in tests. Deleting them is
    a separate decision.

### 14.24 Thin Make (P5-3, planned)

Status: planned 2026-11-26 at the owner's request. Owner direction: retire as
much of the Makefile as needed; a thin wrapper is better than a complicated
one. Approved with D24 to D28 as recommended on 2026-11-26; P5-3a done
(14.25); P5-3b done (14.26); P5-3c done (14.27 to 14.30); P5-3d done (14.31); P5-3e done (14.32); its `ci` passed in P4-7 (13.16), so P5-3 is done.

**Problem (G44, G47).** Measured at `db2304ea9`:

- **Make runs before the graph four times.** One `make check` parses the
  Makefile once to take the workspace lock and re-execute itself. Under the
  lock it parses again for the target, then again for a nested `make` of the
  Node runtime and again for the harness binary. Each artifact unit in the
  graph parses it once more.
- **Most public targets do their work inside Make.** Of the 74 public targets,
  32 launch the graph and 42 run their leaf work in a Make recipe.
- **File rules always run.** 23 of the 25 file rules depend on `FORCE`, so
  freshness is decided inside `cache-artifact.sh`, the bootstrap scripts and
  the renderer store, not by Make.
- **26 operations re-enter Make.** The 20 artifact bindings run
  `make -- <files>`, and the 6 installations do the same for `make bootstrap`.
- **17 targets carry two recipes chosen by `GRAPH_CHILD`, and the graph uses
  neither child branch.** Graph units run the operation runner directly. Only
  the wrapper smoke reaches a child branch, and it expects a preflight failure.
- **Two owners for ordering, environment and freshness.**
  - Make file prerequisites repeat the policy units' `needs`.
  - Make strips 107 names and exports 61 bindings, then the planner builds the
    unit environment again.
  - Five toolchain units are both `same_run` in the planner and cached by
    `cache-artifact.sh`.
- **Freshness has five mechanisms and none is complete:**

  | Mechanism | Stores | Defect |
  | --- | --- | --- |
  | Planner unit cache | Row results and declared outputs | Its build profile is inert: every build unit has cache policy `none`. Unit digests include estimates and resource claims, so an estimate refresh or another host changes keys |
  | `cache-artifact.sh` | Digest records only; outputs stay at fixed paths | Keys hold absolute command lines and the whole Makefile. No Go binary key covers the `internal/gen` packages it imports, and the server key omits the migrations it embeds, so a migration-only change reuses a stale server (G47). Over 400 stale records per profile, never collected |
  | Renderer store | Immutable content-addressed roots and a receipt pointer | The right model, but its key includes `build-go-artifact.sh`, the whole pins file and package tests, and misses Go settings. Reuse re-hashes the installation (20 to 42 s); no lock |
  | Web build | A per-run private build, then a copy to `apps/web/dist` | No reuse: every run rebuilds. Publication leaves a window with no `dist`. Output depends on the unkeyed output mode, which adds sourcemaps |
  | Go binaries | Binary and `.crypto.json` receipt | Published by two separate renames; every hit rewrites the receipt outside the lock |

- **Builds and tests use different Go environments.**
  - Tests pin `GOENV`, `GOWORK`, `GOFLAGS`, `CGO_ENABLED=0` and `GOROOT`.
  - Builds inherit the user's values. Shipped binaries use Go's default cgo
    setting, on when a C compiler is present.
  - `GOTOOLCHAIN` becomes `local` under the installed-only policy.
  - The renderer and receipt subprocesses run without the configured caches.
- **Cost.** Artifact units took 78 s of unit work in a `check` with nothing to
  rebuild (`p66-check01`) and 201 s with a renderer rebuild (`p67-check02`).
  The pre-graph Make passes are not yet measured.

**Target.**

1. **Make is a thin generated wrapper.** One rule per public target records
   each input's origin and executes the harness. There are no file rules,
   prerequisites, mode switches or leaf recipes. The harness takes the
   workspace lock itself, so Make parses once. Public target names, command
   IDs, input contracts, outputs and exit statuses are unchanged.
2. **Builds are data.** A producer declares its kind (Go binary, web bundle,
   embedded assets, renderer installation, Node runtime, frontend install,
   Playwright, Go tool, ShellCheck, release inventory), its inputs, the
   environment that enters its key, and its outputs. Inputs are derived where a
   tool can derive them, such as `go list -deps` with embed files. The runtime
   runs producers itself, and no unit re-enters Make.
3. **One content-addressed store.**
   - It generalizes the renderer store: immutable roots keyed by declared inputs
     and toolchain identity, with a receipt as the only mutable pointer.
   - It publishes a multi-file output, such as a binary with its receipt, as
     one unit.
   - It takes a lock per key and collects unreferenced roots.
   - Conventional paths (`build/bin/*`, `apps/web/dist`, the toolbin) are
     published views of store roots.

   It replaces `cache-artifact.sh`, the renderer's private store, web
   publication and the readiness stamps.
4. **One toolchain environment.** The planner derives Go and Node settings from
   the pins for every build and test. The P5-0 overlay record,
   `NestedEnvironment`, the 20 mode switches and the 226 strip entries leave.

**Workstreams.**

| Step | Work | Exit |
| --- | --- | --- |
| P5-3a | Correctness and dead code, in the current structure. The server, operator and migrate keys gain `internal/gen`, and the server's gains `db/migrations` (G47). A binary and its receipt are published together, inside the lock. Remove what nothing reaches: the 17 child recipes, once the wrapper smoke stops depending on them; unused Makefile variables; switches with no reader or no writer (`TARGET_EVIDENCE_FINALIZE`, `DEFER_OBSERVABILITY_FINALIZE`, `DEFER_TOOL_SUMMARY`, `READINESS_CHECK_ONLY`). Measure the pre-graph Make passes | A test shows a migration-only change rebuilds the server; generated Make shrinks; segments, then one `check` |
| P5-3b | The store, in Go, with Go binaries as its first producer. Keys come from `go list -deps -json` (Go, embed and cgo files), the module files, the pinned Go settings and the producer's own declaration, not from launcher scripts. Unit keys drop scheduling-only fields (estimates, claims) | Go binaries reuse across runs with exact keys; binary and receipt are atomic; `cache-artifact.sh` serves no Go binary |
| P5-3c | Every other producer moves to the store: the renderer (its reuse check becomes a sealed-root identity check), embedded assets, the web bundles (cacheable; flags independent of output mode), the Node runtime, frontend install, Playwright, Go tools and ShellCheck. Artifact-binding and installation operations become producer operations, and `make bootstrap` runs them through the harness | `cache-artifact.sh` and the 25 file rules deleted; 26 Make re-entries become 0; one `check` |
| P5-3d | One toolchain environment from the pins for Go and Node builds and tests (D26, D27); `NestedEnvironment` and the overlay record removed | One environment table for builds and tests; release package rows pass |
| P5-3e | The thin wrapper. The 42 targets that run leaf work in Make run through the harness's command entry. The harness takes the workspace lock. The generated Make keeps only input-origin capture and one `exec`. The mode switches and strip entries are deleted | Make parses once per command; the generated include and Makefile are small; one `check`, then `ci` with P4-7 |

**Order.** P5-3a first: it fixes a correctness gap and shrinks what later
steps move. P5-3b and P5-3c depend on each other's store. P5-3d needs P5-3b's
producer environment. P5-3e needs P5-3c, because Make keeps its file rules
until no unit asks for them. Each step is proven on segments of the producers
and rows it touches; a build producer is also proven by planning `check`,
`ci` and `release-measure` before and after and by the digests of what it
publishes. `ci` folds into P4-7's final validation.

**Specification.** Amend, step by step:

- the producer clauses that distinguish direct and graph-child invocation
  (REQ-817, frontend producers): every invocation enters the graph;
- the renderer store clause (REQ-060) and AC-028: one store and its controls;
- the cache inputs in Section 5;
- the `builds` row, whose outputs come from Make variables, and the
  execution topology's `output_make_variable`;
- the task-surface Make binding profiles (REQ-069).

`CARTULARY_MAKE_INPUT_SOURCES` stays: only Make knows an input's origin.

**Risks.**

- **Breadth.** Every build path changes. Producers move one at a time, each
  with plan and output-digest equivalence.
- **Paths other tools read.** The container build, release packaging, the
  `CARTULARY_*_BIN` bindings and developers use `build/bin/*` and
  `apps/web/dist`. Those stay as published views (D25).
- **Developer commands.** `make dev`, `make services-up` and `make build` keep
  their names and behavior.
- **Bootstrap edits module files.** `install-go-dependencies.sh` can rewrite
  `go.mod` and `go.sum`, which every Go key reads. P5-3c makes bootstrap
  read-only, or makes the edit explicit.

### 14.25 Correctness and Dead Make (P5-3a)

Approved by the owner on 2026-11-26 with P5-3 and D24 to D28 as recommended.

- **Go build keys are the import closure (G47).**
  - **New option.** `cache-artifact.sh` takes `--go-package` (with `--go-tags`).
  - **What the key covers.** It keys every repository file the build reads:
    the non-test Go, cgo, assembly and C sources and the embedded files of each
    package that `go list -deps` reports. It runs under the build's own module
    and build caches, read-only.
  - **Which builds use it.** Every Go build Make runs: the server, harness
    server, migrate, operator, harness runtime, test services, source check and
    the embedded-asset generator. The hand-listed root sets and their discovery
    macro are gone.
  - **Effect.** The server's key now holds its 31 embedded migration files and
    40 generated files, and no test file. A test-only edit no longer rebuilds a
    binary. Listing a closure takes about 0.1 s.
- **Binary and receipt.**
  - The build helper writes the receipt for the staged binary, so the receipt
    check rejects a bad binary before anything is published.
  - It then renames the binary and the receipt into place back to back, inside
    the cache lock.
  - The seven Make rules no longer rewrite the receipt after the cache step,
    outside the lock. A cache hit already proves the receipt matches its
    record. One atomic pointer for both files waits for P5-3b's store.
- **Dead Make removed.**
  - **The 17 graph-child recipes.** The renderer emits only the graph launch for
    a graph-entry target, because the graph runs the operation through the
    operation runner. The generated include lost 195 lines and has no
    `GRAPH_CHILD` test. The wrapper smoke's two calls now reach the graph
    launch's preflight, which rejects their overrides with the same exit status.
  - **Eleven unused Makefile variables and one unused runtime macro.** The
    variables are the Go and pnpm environments, the owned-stack environment, the
    step macro, three tool flag sets, `comma` and a duplicate `Q`; the macro is
    `TASK_SURFACE_GO_ENV`.
  - **Four mode switches with no reader or no writer.**
    `TARGET_EVIDENCE_FINALIZE`, `DEFER_OBSERVABILITY_FINALIZE`,
    `DEFER_TOOL_SUMMARY` and `READINESS_CHECK_ONLY`, with the cache helper's
    inspect-only branch and its test. The registry holds 16 mode switches and
    473 names.
- **Measured pre-graph cost.** A small warm `test-slice` takes 1.3 s of wall time
  around a 0.2 s graph, so about 1.1 s goes to Make, admission and preflight. A
  `lint CHECK=go` that rebuilt the harness binary spent 5.5 s outside its graph.
- **Kept for P5-3c.** `list-build-inputs.sh` now has no production caller; its
  test, operation and row go with `cache-artifact.sh`.
- **Specification.** Amended: a Go binary's key covers its import closure, and
  a builder receipts the staged binary before publishing either file.
- **Validation.**
  - **Segments (`p77-*`).**
    - `make generate`, Go and script lint, and `source-check` for surface,
      catalog and generated all passed.
    - Nine command-surface rows passed, among them the wrapper smoke, generate
      drift, task-surface report and planner. So did two generated-artifact
      rows and three evidence-accounting rows.
    - `make build` rebuilt `migrate`, `operator` and `server` on their new
      keys, then reused all three. `build COMPONENT=server-harness` rebuilt it.
  - **Two failures, both repaired (`p78-*`).**
    - ShellCheck rejected the two intended single-quoted `$` strings (SC2016).
      The Go template now carries a disable directive with its reason, and the
      test's stub producer is a heredoc.
    - The cache-artifact row failed after every assertion had passed. Under the
      unit's `GOFIPS140` setting, `go list` downloaded the module snapshot into
      the test's empty module cache, read-only, and the cleanup could not delete
      it. The test now uses the build's caches and makes its scratch writable
      before removing it.
  - **`p79-check01`.** All 1,897 rows passed. The graph took 543 s against 577 s
    at P5-4b, and 617 and 674 s while the leaked PostgreSQL slot held a lane
    (14.18). Wall time was 555 s.
    - Artifact units took 87 s (78 s in `p66`). Every Go tool's key includes the
      whole Makefile, so this change rebuilt the seven tools once.
    - The renderer's reuse check took 25 s (41 s in `p66`).

### 14.26 The Artifact Store and Go Binaries (P5-3b)

- **The store.** `internal/testutil/artifactstore` generalizes the renderer
  store, at the layout's new `artifact_store` directory
  (`.cache/cartulary/store`, D24):
  - **Roots.** A producer's outputs are sealed read-only into one root, named
    by the digest of its manifest of paths, modes and digests.
  - **Key records.** A record maps a producer key to its root. A reused record
    is touched, and a root that no longer matches its manifest is rebuilt and
    quarantined, never reused.
  - **Views (D25).** The paths consumers read are single-link copies of the
    root's files. Each is swapped into place by rename under a lock per view,
    a receipt after its binary. A copy whose bytes miss the manifest digest
    is refused, and a current view (one link, the view mode and the manifest
    digest) is left in place, so a reuse hashes each file twice: the root and
    the view.
  - **Why copies.** The first full check published hard links. Two operator
    recovery rows then failed with `release_mismatch`: product code opens its
    own executable through `rootedfs`, which admits only single-link files.
    D25 now says copies.
  - **Controls (D28).** `CARTULARY_BUILD_CACHE_DISABLE` and
    `CARTULARY_FORCE_REBUILD` keep their meanings.
  - **Collection.** A build removes at most 16 entries: key records unused for
    30 days, then roots that no record names. A collected root's views are
    copies and stay readable.
- **The Go binary producer.**
  - **Key.** It covers the producer's declaration (package, tags and output
    names), its `go list -deps -json` closure of non-test, cgo, assembly, C,
    syso and embedded files, and `go.mod` and `go.sum`. It also covers the
    effective `go env` settings, the Node version, the pinned toolchain and
    cryptographic module, and the receipt writer and producer sources. No
    launcher script and no location enters it.
  - **Build.** It verifies the pinned module, builds into a staging root and
    writes the receipt there, so the store seals the binary and its receipt as
    one root.
- **The pair at its views.** The root holds the binary and its receipt
  atomically. Views at fixed paths remain two names: they are published under
  one lock, the receipt last, and the receipt's binary digest exposes a torn
  pair to any reader that checks it.
- **Make.** All seven Go binaries go through
  `go run ./tools/harnessbuild go-binary`: the harness runtime, test services,
  source check, server, harness server, migrate and operator.
  - **Bootstrap.** Go caches `go run` builds, so the harness runtime is built
    through the store without an existing binary. The CLI reads the store's
    location from the authored layout, because the first build precedes any
    regeneration of the Make include.
  - **What remains for P5-3c.** `cache-artifact.sh` builds no Go binary, but
    still keys the embedded web assets by their generator's closure.
    `build-go-artifact.sh` now serves only the report renderer's sandbox
    build, and the Makefile's unused `BUILD_GO_ARTIFACT_IMPL` is removed.
- **Unit keys.** The planner's cache key now uses a unit's result identity
  instead of its semantic digest: estimates, resource claims, residents, locks,
  the timeout and a Go unit's `GOMAXPROCS` and `-p` are left out. The graph's
  semantic digest is unchanged. Every cached unit misses once.
- **Specification.** Amended: the store and the Go binary key, and unit keys as
  result identities.
- **Validation.**
  - **Segments (`p80`, `p81`).** `p80` stopped at Go lint on formatting and
    one deprecated call (`runtime.GOROOT` in the producer test, now
    `exec.LookPath`). `p81` passed: generation, Go and script lint, the
    surface, catalog, identity and generated source checks, and ten
    command-surface rows, among them the new `artifact_store` row, the
    planner, cache-artifact and the wrapper smoke.
    - **Builds.** `make build` passed in 8.2 s, and a repeat that reused
      every binary in 6.4 s. `build COMPONENT=server-harness` took 16 s
      (43 s at P5-3a).
  - **`p82-check01`.** 1,896 of 1,898 rows passed in a 512 s graph (543 s in
    `p79`). The two failures were
    the operator recovery rows
    `canonical_operator_process_evidence_maps_the_imp_9808fdd4e9` and
    `portable_source_loss_restore`, both `release_mismatch`: the hard-link
    views broke `rootedfs`'s single-link rule. Views became copies.
  - **Segments after the repair (`p83`, `p84`).** Both recovery rows pass;
    every published view has one link. Each reuse now hashes a file twice
    instead of three times: the view is checked against the manifest digest,
    and a copy is checked while it is written. A new test,
    `TestPublishRefusesUnverifiedBytes`, joins the `artifact_store` row.
    A reused `make build` takes 6.4 s.
  - **`p85-check01`.** All 1,898 rows passed in a 518 s graph; wall time was
    530 s.
    - With every binary reused, the five Go binary build units took 9.3 s in
      all (11.4 s in `p82`; 20.8 s in `p79`, which rebuilt them).
    - The report renderer's reuse check took 21.6 s and is now the largest
      artifact unit; it moves to the store in P5-3c.
  - **After the check (`p86`).** Removing `BUILD_GO_ARTIFACT_IMPL`: the
    surface source check, `make build` and script lint passed.

### 14.27 Producers and Their Registry (P5-3c, step 1)

**Sub-steps.** P5-3c moves every remaining producer into the store. Its
survey found 20 artifact-binding operations and 6 installations that re-enter
Make, about 90 operations naming file-rule paths as prerequisites, and eight
producer scripts. It is split into four committed steps, each proven on
segments and then one `check`:

| Step | Producers | Deletes |
| --- | --- | --- |
| c1 | The producer registry and command; the seven Go binaries, the seven pinned Go tools and ShellCheck | 15 file rules, the Go tool and ShellCheck bootstrap scripts, their Makefile variables and pin-check duplicates |
| c2 | The web bundles and the embedded assets | Their file rules; `build-web-artifact.sh`, `embed-web-assets.sh` |
| c3 | The Node runtime, frontend toolchain and install, Playwright | Their file rules; the readiness controls (D28) |
| c4 | The report renderer and release inventory; `make bootstrap` through producers | `cache-artifact.sh`, `list-build-inputs.sh`, `build-go-artifact.sh`, the last file rules |

**Step 1.**

- **The registry.** `tools/harness_producers.json`
  (`cartulary.harness_producers.v1`, schema attached) declares each producer:
  its kind, the binding its output is published at, the layout directory of
  its default path, its run step, and its kind's fields. Go tool modules and
  the ShellCheck version come from the toolchain pins; the registry holds only
  ShellCheck's committed archive digests. It declares 15 producers: 7 Go
  binaries, 7 Go tools and ShellCheck.
- **One command.** `go run ./tools/harnessbuild produce <id>...` runs
  producers through the store. A cached `go run` costs about 0.03 s, so Make,
  the operation runner and bootstrap all use it, and no prebuilt binary is
  needed. It applies the Go toolchain readiness owner before a Go build.
- **New producers.**
  - **Go tools.** `go install` of the pinned module into staging, or, with a
    module directory (staticcheck, gosec), `go -C tools/go-analysis install
    -mod=readonly`. The key: module and version, that directory's go.mod and
    go.sum, the effective `go env` settings and the producer source.
  - **ShellCheck.** The release archive is kept under the layout's archive
    directory and used only with its committed digest; another digest is
    removed and never extracted. The key: archive name and digest and the
    producer source.
- **No Make re-entry for produced bindings.**
  - An artifact binding whose prerequisite is a registered binding, such as
    `$(SQLC_BIN)`, runs that producer; other files stay Make targets, made
    first. 13 of the 20 artifact-binding operations and the producer parts of
    two installations no longer re-enter Make. The authored prerequisite lists
    did not change.
  - The generated recipes do the same through `RUN_PRODUCERS`, among them the
    harness runtime before every graph launch.
  - The generated include defaults each binding to its producer's path, from
    the registry, pins and layout. A Go test checks those defaults against the
    producer's own. Every rendering of the Make includes reads the checkout's
    registry, so the task-surface report and the generator agree.
- **Caller-provided executables.** A producer publishes only at its default
  path. A caller that sets a binding to another path, as the shell-lint smoke
  does with a fake ShellCheck, provides that executable: it is checked and
  kept, never built or overwritten. The old scripts were inconsistent: the
  ShellCheck bootstrap kept any executable that reported the pinned version,
  while a Go tool overwrote it. Paths are compared after resolving links, so
  a checkout reached through a link still matches its defaults.
- **Make.** 15 file rules go: the seven Go binaries, the seven Go tools and
  ShellCheck. So do their variables, the `*_TOOL` and `SHELLCHECK_*`
  copies of pins, `TOOLBIN_DIR`, `GO_TOOLCHAIN_READY` and two prerequisite
  variables. The Makefile has 187 lines (278).
- **Deleted.** `bootstrap-go-tool.sh`, `bootstrap-shellcheck.sh` and the
  `harness-smoke-bootstrap-shellcheck` row, operation and target: their
  assertions are now Go tests in the `artifact_store` row. The Go toolchain
  readiness test loses its bootstrap cases. The pin check drops its Makefile
  tool and ShellCheck script comparisons and checks the pins' form instead.
  `doctor` reads ShellCheck's version from the pins. Three environment names
  had no reader left.
- **Earlier boundary findings repaired.** The `owner_boundaries` row, which
  is not in `check`, found two imports that bypass an owner's facade:
  `environment-registry.mjs` (P5-4a) and its test (P5-4d). Both now import
  the test-catalog and browser facades.
- **Kept on purpose.** Graph targets still make the frontend install before
  the harness runtime, as the old harness-runtime rule did; c3 settles it.
- **Specification.** Amended: registered producers, the registry, the one
  command, artifact bindings that run producers, and the Go tool and
  ShellCheck keys.
- **Validation.**
  - **First segment (`p88`).** Generation, lint (Go, scripts, shell) and the
    catalog, identity, generated, schema and toolchain source checks passed.
    It found four problems:
    - **The surface check.** The environment registry kept
      `CARTULARY_LAYOUT_SHELLCHECK_ARCHIVES`, now unread. The producer also
      wrote `CARTULARY_TEST_TARGET` directly; it now goes through
      `runcontext`.
    - **The task-surface report.** It rendered the Make includes without
      producers and called the generated file stale. Every rendering now reads
      the checkout's registry.
    - **The frontend producer test.** It asserted the dependencies of the
      deleted server rule. It now asserts that the three embedding binaries
      wait for the embedded assets in the graph.
    - **The shell-lint smoke.** It sets `SHELLCHECK_BIN` to a fake, which the
      producer overwrote. That led to caller-provided executables, above.
  - **`p88-build1`** failed because I edited a frontend build input mid-run;
    the web build refused the changed source. Not a defect; `p90` reran
    everything.
  - **Second segment (`p90`).** Every step passed except the shell-lint
    smoke. Its fake now reaches the graph unit, but the unit does not inherit
    the fake's own variables, so the fake carries them in its script. The
    smoke passed alone (`p91`). The smoke is `explicit_only` and had no
    recorded run; under default-deny inheritance (P5-4b) it could not have
    passed before either.
    - Rows: the `artifact_store` row (12 tests) and 14 more command-surface
      rows, the execution topology, routing contract and current-epoch
      evidence rows, both operator recovery rows.
    - `make build` reused everything in 6.7 s; `build COMPONENT=server-harness`
      took 9.5 s; `doctor` passed.
  - **`p92-check01`.** All 1,898 rows passed in a 510 s graph (518 s in
    `p85`); wall time was 522 s. Nothing was rebuilt.
    - The six Go binary units took 8.5 s in all (9.3 s in `p85`).
    - A Go tool unit's reuse takes 1.3 to 1.7 s alone. Two took 6 s while
      the graph's first units started together, so the six tool units took
      19.8 s in all (12.0 s).

### 14.28 Web Bundles and Embedded Assets (P5-3c, step 2)

- **The per-run artifact stays.** The spec admits one frontend producer per
  run and profile, building into a private staging directory sealed with a
  run-bound receipt, and browser consumers attach only that artifact. So the
  store supplies its content instead of replacing it.
  - `frontend-artifact.mjs build <target>` runs the target's web bundle
    producer through `harnessbuild produce --roots`, copies the sealed root
    into the run's private staging, and seals and receipts it as before. The
    claim, the source-snapshot checks before and after, and the conventional
    publication under its lock are unchanged.
  - The `--roots` option writes each producer's sealed root to a file.
- **The web bundle producer.** Two registered bundles, production and
  measurement, each naming its frontend target. A bundle publishes no view.
  - **Key.** Every tracked or untracked, non-ignored file under its inputs:
    `apps/web`, the four packages the web imports (`grid-adapter`,
    `protocol-ts`, `ui-contracts`, `view-contracts`), the root manifest,
    lockfile, workspace file and TypeScript configs. Documentation is left
    out. It also covers the build arguments, the Node and pnpm versions, the
    `VITE_` settings and `NODE_ENV`, and the producer source. Production code
    imports nothing outside those inputs and uses no glob imports.
  - **Build.** `pnpm --dir apps/web exec vite build --sourcemap --logLevel
    warn [--mode measurement]` into staging.
  - **Source maps (D29).** The flags no longer depend on the output mode.
    Before, summary, quiet, ci and machine modes added `--sourcemap` and
    verbose mode did not, so the server's embedded archive held 11 `.map`
    files or none depending on how `make` was run. Bundles now always carry
    source maps, as every default and ci build already did.
- **The embedded assets producer.** It packages the run's sealed production
  artifact, resolved by its receipt, and never rebuilds the bundle. Its six
  outputs form one root, published at the layout's embedded asset directory.
  - **Key.** The bundle's files, the authored client support source, the
    embedder's import closure, the module files, the effective `go env`
    settings and the producer source.
  - **Provenance.** The embedder's `generator_sources` named the deleted
    `embed-web-assets.sh`; they now name the producer source, which chooses
    the embedder's inputs (Extensions NLSpec: every byte-affecting generator
    input).
  - **Stamps.** The two scratch stamps only Make read are gone.
- **Store collection.** A root that no key record names is kept for an hour
  after sealing, so a root built with the cache disabled survives until its
  caller copies it. Quarantined roots go after 30 days; before, they were
  never collected.
- **Shared Go closure.** The Go binary and embedded asset producers share one
  `go list -deps` closure helper; every Go binary rebuilt once for it.
- **Operations.** `build_web` and `build_web_measurement` are run steps of
  `frontend-artifact.mjs build`; the embedded assets bind only their archive.
  The protocol reachability and OTel conformance operations lose prerequisite
  entries naming the bundle's conventional output; both already wait for the
  web build in the graph.
- **Make.** Three file rules go: the web bundle, the measurement bundle and
  the embedded assets, with `VITE_BUILD_FLAGS`, the `EMBEDDED_*` and
  `WEB_DIST_INDEX` variables and the graph-child prerequisite switch. The
  Makefile has 154 lines (187). `build-web-artifact.sh` and
  `embed-web-assets.sh` are deleted.
- **Tests.** Go tests cover the web key (inputs, documentation, ignored
  files, mode, `VITE_` settings, source maps) and the embedded key (bundle,
  client support, embedder, a linked entry refused). The compiler-failure
  case injects its failing stand-in through `GO`. The frontend producer graph
  test checks the producers and the graph edge instead of the deleted Make
  rule.
- **Specification.** Amended: frontend producers obtain bundles from the
  store, with fixed arguments; embedded asset preparation packages the run's
  artifact; collection grace.
- **Validation.**
  - **Segment (`p94`).** Every step passed:
    - generation, lint (Go, scripts, shell), and the surface, catalog,
      identity, generated and schema source checks;
    - `build COMPONENT=web` and `web-measurement` built through the store
      (a receipt bound to the run, a `web-bundle` key record, the
      conventional output published);
    - `make build` twice: the second reused the web bundle and the embedded
      assets, which leave an unchanged file in place;
    - 13 command-surface rows (with the producer lifecycle and graph tests and
      the web E2E lifecycle), the current-epoch evidence row, both browser
      artifact rows (frontend publication, artifact lifetime), the embedder's
      unit row and topology row, the protocol browser-bundle row, the routing
      contract and both operator recovery rows.
  - **`p95-check01`.** All 1,898 rows passed in a 513 s graph (510 s in
    `p92`); wall time was 525 s. The web unit took 3.5 s (6.7 s), reusing
    the bundle; its time is the run's source-snapshot checks and the copy
    into private staging. The embedded assets took 1.7 s (2.4 s).

### 14.29 Installations (P5-3c, step 3)

- **Installations are producers.** Three registered producers install in
  place: the Node runtime with the pinned pnpm, the workspace's frontend
  dependencies and the Playwright browsers. Tools write and read these at
  fixed paths, so they cannot be immutable store roots.
  - **Receipts.** A receipt written last beside each installation records
    what it was installed from, and it is the only key record. A receipt
    describes what is installed now. A store key record would not: after a
    switch to another lockfile and back, the old record would claim an
    installation that was replaced.
  - **Order.** The registry's new `requires` field orders them: the frontend
    dependencies need the Node runtime, and the browsers need the frontend
    dependencies. `produce` runs a selection's requirements first.
  - **Locks.** Each installs under a lock beside its layout directory. The
    lockfile update takes the frontend installation's lock.
  - **Installed-only.** Under the `installed_only` policy, an installation
    producer installs nothing, and a missing or stale installation fails.
- **The Node runtime.** A Go producer replaces `bootstrap-node-runtime.sh`
  and `frontend-toolchain.sh`, and pnpm is now part of the runtime.
  - **Key.** The release archive's name and committed digest, the pnpm
    version and the producer source. The digests moved from the script to the
    registry, Linux only.
  - **Install.** It extracts the verified archive beside the runtime,
    prepares pnpm through Corepack, checks both versions, writes the receipt
    and swaps the directory into place by rename. The archive download is
    shared with ShellCheck and retries network failures up to three times.
  - **First run.** The existing runtime had no receipt, so the first
    `produce` reinstalled it once from the kept archive.
- **The frontend dependencies.** A Go producer replaces `frontend-install.sh`.
  - **Receipt.** It is the specification's frontend installation receipt.
    Its owner, `installed-readiness.mjs`, decides whether it is current (a
    new `frontend-installation` probe) and publishes it.
  - **Flags.** The install flags no longer depend on the output mode: always
    `--reporter=append-only --loglevel=warn`. Before, a verbose run keyed and
    reinstalled separately.
  - **Errors.** An outdated lockfile names `make frontend-lockfile-update`.
- **The Playwright browsers.** `playwright-install.sh` keeps only the install
  action, which the producer runs as its step.
  - **Key.** The installed engine's package and browser revisions, the
    renderer profile, browser trust preparation, the installer and the
    producer. It no longer covers the whole lockfile, so an unrelated
    dependency change does not reinstall the browsers.
  - **Reuse.** It needs the browser readiness proof (Chromium's version,
    host locking and the renderer image), which replaces the stale-stamp
    invalidation mode.
- **Controls (D28).** Removed: `CARTULARY_READINESS_DISABLE_CACHE`,
  `CARTULARY_FORCE_REINSTALL`, `CARTULARY_READINESS_CACHE_DIR` and the
  static-analysis variants. Installations, test-service image readiness and
  the shell-lint cache now use `CARTULARY_BUILD_CACHE_DISABLE` and
  `CARTULARY_FORCE_REBUILD`.
- **Make re-entries.**
  - Public recipes and bootstrap run `$(PRODUCE) node-runtime` instead of
    `$(MAKE) $(NODE_BIN)`.
  - Every installation operation and the frontend and Playwright bindings
    run producers. Graph entry runs `node-runtime frontend-install
    harness-runtime`.
  - The browser stack's hidden `make $(FRONTEND_TOOLCHAIN_STAMP)` is gone,
    because the runtime is current before any graph launches.
  - Two generated recipes still re-enter Make: the foundation validators and
    the report renderer, which step 4 moves.
- **Frontend install before the harness runtime.** Settled: it is a real
  dependency. The harness's generated validators load `ajv` from the
  workspace's dependencies.
- **Source maps (D29).** The owner chose to keep source maps out of the
  server.
  - Bundles build with `--sourcemap hidden`. The protocol reachability check
    still reads the maps from the run's artifact, and the JavaScript no
    longer references them.
  - The embedder leaves `.map` files out of the production package, which
    EXT-REQ-220 permits, so the server no longer serves source code.
- **Make.** Four file rules go: the Node runtime, frontend toolchain,
  frontend install and Playwright rules, with 11 variables. The SBOM,
  validator and renderer rules run producers in their recipes. The Makefile
  has 133 lines (154). The `frontend_toolchain` layout directory is gone.
- **Deleted.** `bootstrap-node-runtime.sh`, `frontend-toolchain.sh` and
  `frontend-install.sh`, with their two shell tests. The
  `harness-smoke-bootstrap-node-runtime` row, operation and target are gone
  too.
  - Their cases are now Go tests in the `artifact_store` row (19 tests):
    archive verification, retries, reuse, force, concurrency and a failed
    install keeping the previous runtime; the frontend install's settings,
    frozen lockfile, receipt order and lockfile failure; Playwright reuse
    needing its proof.
  - The foundation validator test that the smoke also ran still runs through
    the boundary-contracts test.
  - The renderer identity test now exercises the readiness probe directly.
  - 14 environment names had no reader left, and the frontend installation's layout name is now registered.
- **Pin check.** It compares the registry's Node archives with the pinned
  version instead of the deleted script's default.
- **Specification.** Amended: installations as producers, their controls and
  the browser reuse proof; hidden source maps, which the production package
  leaves out; the frontend readiness boundary row; the Section 5 readiness
  row removed.
- **Validation.**
  - **Segment (`p97`).** These passed:
    - generation, lint (Go, scripts, shell), and the catalog, identity,
      generated and toolchain source checks;
    - `bootstrap PART=node` (0.3 s) and `PART=frontend` (0.4 s), which reused
      their installations;
    - `bootstrap PART=browser`, which installed once (2.0 s) and then reused
      the installation with its proof (0.7 s);
    - `doctor`;
    - both web builds, with 11 hidden source maps and no `sourceMappingURL`
      in the JavaScript;
    - `make build` twice; the server's archive holds 74 entries and no source
      map;
    - `build COMPONENT=server-harness`;
    - 13 of the 14 command-surface rows, the current-epoch evidence row, three
      browser rows (with the UI review contract and its renderer proof), the
      embedder's unit and topology rows, the protocol browser-bundle row
      (which reads the hidden maps), the routing contract and both operator
      recovery rows.
  - **Problems `p97` found.**
    - **The surface check.** The environment registry kept two names that
      nothing reads, and it lacked the frontend installation's layout name,
      which the lockfile update now reads.
    - **The schema check.** It saw my edit to that registry during its run
      and reported a stale validated context. Not a defect.
    - **The public-registry row.** Its bootstrap admission test wrote a fake
      Make rule for Node. Bootstrap now runs the Node runtime producer, so the
      fake now stands in for `PRODUCE`.
  - **`p98`.** The scripts, surface, schema and generated checks passed, and
    so did both affected command-surface rows.
  - **`p99-check01`.** All 1,898 rows passed in a 515 s graph (513 s in
    `p95`). The frontend installation unit took 0.46 s (0.63 s) and the
    Playwright unit 0.83 s (0.83 s), the browser readiness proof included.
    The renderer unit still took 20.3 s to reuse its installation (19.0 s),
    which step 4 addresses.

### 14.30 The Renderer, Release Inventory and Last File Rules (P5-3c, step 4)

- **No Make re-entry.** Every artifact prerequisite of an operation or public
  recipe now names a registered producer. The operation runner refuses one
  that does not, and refuses any operation that runs Make. The generated Make
  holds no `$(MAKE)`. This meets the P5-3c exit: 26 Make re-entries become 0.
  - **Prerequisites.**
    - The SBOM and license report pairs collapse to `$(SBOM_ARTIFACT)` in four
      operations.
    - The SeaweedFS release gate loses two plain source-file prerequisites,
      which never did anything.
    - `generate` loses its foundation validators prerequisite.
  - **Dead code.** `prerequisite_jobs`, which no recipe used, leaves rendering
    and validation.
- **Make has no file rules.** The SBOM/license, foundation validator and
  renderer rules go, with `FORCE`, `GO_TOOLCHAIN_READINESS`,
  `FOUNDATION_SCHEMA_VALIDATORS`, `REPORT_RENDERER_RECEIPT` and
  `CARTULARY_BUILD_CACHE_DIR`. The Makefile has 111 lines (133).
- **The report renderer.** It is now a registered producer, `report-renderer`,
  which requires the Playwright installation.
  - **Launcher.** The store builds its confinement launcher,
    `./cmd/render-sandbox`, as a Go binary. `build-go-artifact.sh` is deleted.
  - **Key.** The packaging script's key drops the shell build helper, the
    whole pins file and the package's tests. It gains the launcher's store
    root and the four pins the script reads.
  - **Reuse cost.** Reuse used to hash every file of a 1 GB, 31,205-file
    installation, one stream at a time: about 20 s in each check. The hashing
    itself takes 0.6 s; the cost was per-file overhead.
  - **The seal.** A key record now holds the root's seal: each entry's path,
    mode, size, inode, and modification and change times, taken when the
    root was sealed. Reuse checks the seal and then the copied host
    libraries. A root found with other files is set aside instead of failing
    the build.
  - **Collection.** It removes key records unused for 30 days, unnamed
    installations after an hour, and set-aside roots after 30 days. Its first
    run removed two old installations: 5.8 GB became 3.9 GB.
  - **Lock.** The producer holds a lock beside the installation directory.
  - **Measured.** A full build took 36.9 s and reproduced the existing
    installation's identity, whose root it kept. Reuse took 3.0 s in `build
    COMPONENT=report-renderer`; 3.1 s in the check (20.3 s).
- **The release inventory.** A registered producer, `release_inventory`,
  regenerates the SBOM and license report as a pair each time it is
  produced. It requires the frontend dependencies and the two pinned scanners.
  - **No store key.** Its inputs include every Go module's package graph and
    the installed frontend packages, which no file list captures. The unit's
    content-addressed planner cache reuses the outputs. The old Make rule
    keyed on a file list that missed the independent modules.
  - **Not yet run for real.** The generator needs a run-bound private
    runtime, so it runs only inside the release qualification graph and the
    SeaweedFS gate. A Go test covers how the producer invokes it. (Corrected
    2026-11-27: this said P4-7 validates it, but P4-7 ran only `check` and
    `ci`. It first ran in P6-1, 15.6.)
- **Test service images.** An installation producer now owns them.
  - **Key.** Its receipt is keyed by the test-services binary, which compiles
    in every image reference, and by the producer.
  - **Reuse.** It needs every pinned image present in Docker.
  - **Deleted.** `warm-test-service-images.sh`.
- **Foundation validators.** `generate` regenerates them first, in its own
  script, instead of through a Make rule.
- **Shell lint.** The wrapper's private result cache is gone; the lint unit
  already has a content-addressed planner cache. With the cache off, lint
  runs ShellCheck in full (15.4 s in the segment).
- **Bootstrap.** Every `make bootstrap` part now runs producers. Only `PART=go`
  and the full bootstrap still run a command afterwards: explicit Go
  dependency maintenance. It edits `go.mod` and `go.sum` on purpose and is no
  producer's output, which settles the plan's risk note.
- **Deleted.**
  - **Scripts.** `cache-artifact.sh`, `build-go-artifact.sh`,
    `list-build-inputs.sh`, `warm-test-service-images.sh` and
    `shellcheck-runner.sh`.
  - **Tests.** `test-cache-artifact.sh`, `test-bootstrap-cache.mjs`,
    `test-build-go-artifact.sh` and `test-build-input-discovery.sh`, with the
    `harness-smoke-cache-artifact` and `harness-smoke-build-input-discovery`
    rows, operations and targets.
  - **Make input syntax.** The `--lines` mode of `executable-files-cli.mjs`.
  - **Layout and environment.** The readiness, build-artifact and
    static-analysis cache directories leave the layout, and 7 environment
    names had no reader left. The old directories stay on disk (about 10 MB)
    until a distclean.
  - **Coverage moved.**
    - Go tests cover the launcher build and its receipt, which replaces the
      build helper test that the cryptographic policy assessment also ran.
    - They also cover the renderer's launcher wiring, the inventory's
      invocation and the images' reuse.
    - The renderer store tests cover seals and collection.
    - The `artifact_store` row has 22 tests.
- **Specification.** Amended:
  - the renderer clause (REQ-060) and AC-174;
  - test service images as an installation;
  - the release inventory, and no file rules;
  - the cache controls row and installed-only step 2.
- **P5-3c complete.** `cache-artifact.sh` and the 25 file rules are deleted,
  the 26 Make re-entries are 0, and one `check` passed.
- **Validation.**
  - **Segment (`p101`).** These passed:
    - generation, which now refreshes the foundation validators itself;
    - lint (Go, scripts, shell) and the catalog, identity, generated, schema
      and toolchain source checks;
    - `bootstrap PART=test-images`, which installed (1.3 s) and then reused
      (0.8 s), and `PART=browser`, which reused;
    - `doctor`;
    - `build COMPONENT=report-renderer`, a full build (36.9 s) and then
      reuse by seal (3.0 s);
    - `make build`;
    - the cryptographic policy assessment;
    - 13 command-surface rows, the release inventory contract row, four
      reporting renderer rows against the sealed installation, and the
      routing contract.
  - **Problems `p101` found.**
    - **The surface check.** The environment registry kept three names that
      nothing reads: the test-service image layout name and two names of the
      deleted lint runner.
    - **Two harness invocation errors of mine.** The browser slice reused a
      run ID. A direct `produce release-inventory` lacked `GO_TOOLCHAIN` and,
      once that was set, the run-bound runtime the generator requires.
  - **`p102`.** The surface and schema checks and both browser rows passed.
  - **`p103-check01`.** All 1,898 rows passed in a 514 s graph (515 s in
    `p99`).
    - **Faster.** The renderer unit took 3.1 s, down from 20.3 s.
    - **Slower.** Shell lint took 21.2 s (2.6 s): with the cache off it now
      runs ShellCheck in full, where the default cache mode reuses its unit.
      The test-service image unit took 1.3 s (0.6 s), which is its per-image
      presence proof.

### 14.31 One Toolchain Environment (P5-3d)

- **One table.** `tools/toolchain_pins.json` now declares the Go settings
  under `go_environment`: linux/amd64.v1, `CGO_ENABLED=0`, empty `GOFLAGS`
  and `GOEXPERIMENT`, `GOENV=off`, `GOWORK=off` and `GO111MODULE=on`. With
  the pinned `GOTOOLCHAIN` and the cryptographic module selector as
  `GOFIPS140`, this is the pinned Go environment.
  - **Readers.** A new package, `internal/testutil/goenv`, reads it for the
    planner and the store. `go-build-context.mjs` reads the same table for
    selector resolution, browser Go fixtures and the release scripts. Both
    readers refuse a table that does not declare exactly those settings.
  - **Before.** The planner, the Node build context and the Playwright
    runner test each carried their own copy. Three release scripts set
    `CGO_ENABLED`, `GOTOOLCHAIN` and `GOFIPS140` by hand. Store builds
    inherited whatever the caller had.
- **Tests.** Go units take the table from the pins, and race builds enable
  cgo. The planner's cache context reads `GOTOOLCHAIN` and `GOFIPS140` from
  the table instead of the caller's environment.
- **Builds (D26).** Every Go producer appends the table after the caller's
  environment, so a caller's own Go settings never change a build or its key.
  - **Before.** Every binary was built with `CGO_ENABLED=1` because a C
    compiler is present, the shipped server, migrate and operator included.
  - **Now.** Everything builds with cgo off. sqlc builds and generates
    without cgo; I checked that before applying the table to Go tools.
- **Checkout-independent binaries (D27).** Every Go binary the store builds
  passes `-trimpath`. I applied it to the harness binaries too, not only
  product binaries, because none reads its own source paths (no
  `runtime.Caller` or build-info path use) and one build rule is simpler.
  Every Go binary's digest changes once.
- **No overlay record.** Builds and tests now share the environment, and
  every build applies it last. A nested graph or `make` launched from a Go
  test therefore builds like a top-level invocation without undoing anything.
  - **Removed.** `CARTULARY_HARNESS_UNIT_OVERLAY`, its recording in the
    process runner, and `harnessruntime.NestedEnvironment` (`overlay.go`).
  - **Nested launches.** The three nested launch tests start from their own
    environment and drop only the fixture's master key.
- **Specification.** Amended:
  - the Go build context, which now names the pinned table and covers
    every build and test;
  - the Go build-artifact producers clause (D26, D27);
  - the nested-invocation clause, which no longer has an overlay record.
- **Not changed.**
  - The Makefile's `GOTOOLCHAIN` and `GOFIPS140` lines feed only Go commands
    Make runs directly, such as `go run ./tools/harnessbuild`; P5-3e thins
    them.
  - Node settings were already one runtime binding after P5-3c: one runtime,
    its pnpm, its Corepack home and its `PATH` entry.
- **Validation.**
  - **Segment (`p105`).** These passed:
    - generation, with sqlc rebuilt without cgo;
    - lint (Go, scripts, shell) and the catalog, identity, generated, schema
      and toolchain source checks;
    - `make build` twice, `build COMPONENT=server-harness` and the
      renderer, all rebuilt once under the new environment;
    - `doctor`;
    - 10 command-surface rows (the store, the new `go_environment` row, the
      native runtime and the planner among them);
    - the three nested-launch rows, which no longer use the overlay, and the
      Playwright adapter row;
    - the routing contract, the cryptographic policy assessment, two
      reporting renderer rows and both operator recovery rows;
    - the release package rows: `standup_package`,
      `operational_recovery_package`, `reference_pack_package` and
      `package_readiness_contract`, in a 480 s graph.
  - **Shipped binaries.** `server`, `migrate`, `operator` and
    `server-harness` report `CGO_ENABLED=0`, `-trimpath=true` and the pinned
    `GOFIPS140`, and so does the harness runtime. The release package rows
    passed with them, which meets D26's adoption condition.
  - **Problems.**
    - **The surface check.** My new runtime test named the removed overlay
      variable while asserting its absence, so the check counted it as an
      unregistered name. The assertion is gone, and the surface and catalog
      checks and the runtime row passed again (`p106`).
    - **`credential-capacity-assessment`.** It refuses to run without a
      release run's results directory, so it cannot run on its own. This is
      not a failure of this change.
  - **`p107-check01`.** All 1,899 rows passed (one more: the
    `go_environment` row), but in a 577 s graph against 514 s in `p103`.
    - **Cause.** A one-time cost. gosec, goose and govulncheck were first
      built under the new environment inside the check: gosec 24.5 s (1.9 s),
      goose 19.0 s (1.5 s). staticcheck's analysis cache was cold (43.0 s,
      against 6.7 s).
    - **Contention.** The Go test units overlapped those builds: the
      backend unit, integration, process and store suites took 15 to 63 s
      longer each. The critical path is unchanged.
    - **Next.** The next `check` will show the steady state.

### 14.32 The Thin Wrapper (P5-3e)

**Survey.** Measured after P5-3d:

- 74 public targets. 32 launch the graph and 42 run leaf work in a Make
  recipe: 26 step commands, 6 node tools, 4 owner commands, 7 UI review
  commands, bootstrap, help, test-run-status and two cleanups.
- A graph recipe is four shell steps: the Node runtime producer, the Node
  preflight, the target's producers, then the graph launch. Their environment
  is assembled in Make: a `-u` strip of every public input, the machine
  state, each forwarded input with its origin, and the runtime binding.
- `admission.mk` re-executes Make under the workspace lock, so every command
  parses Make twice. A Make parse costs about 40 ms. A one-row slice spends
  about 1 s before its 0.25 s graph starts; most of that is the two `go run`
  producer calls and the Node preflight.
- Nothing re-enters Make any more. The mode switches (`GRAPH_CHILD`,
  `SKIP_PREREQUISITES`, `SUPPRESS_CHILD_SUCCESS`) are still read by the
  runtime, the review recipes, the step runtime and output.

**Steps.** Each is proven on segments and then one `check`:

| Step | Work | Exit |
| --- | --- | --- |
| e1 | A harness command entry, `tools/harness/command-surface/command-entry.mjs`. Every graph target's recipe runs it once after the Node runtime: it admits the inputs (the preflight, in process), produces the target's producers and launches the graph with the environment Make used to assemble | The 32 graph recipes are two lines; no graph recipe assembles an environment |
| e2 | The other recipe families through the same entry: step commands and operations through the operation runner, node and owner tools, bootstrap, help, UI review, test-run-status and cleanup | Every public recipe is the Node runtime plus one entry call |
| e3 | The entry takes the workspace lock through `admission.sh`, and Make parses once. `admission.mk` stops re-executing Make. The strip lists, `TASK_SURFACE_PREREQUISITES_NEEDED` and the unread mode switches go. The renderer shrinks to one rule per target | Make parses once per command; generated Make is small; one `check`, then `ci` with P4-7 |

**Kept.** `CARTULARY_MAKE_INPUT_SOURCES`: only Make knows where an input
came from, so it still passes each public input's value and origin to the
entry. Public target names, command IDs, input contracts, outputs and exit
statuses are unchanged.

**Step e1.**

- **The entry.** `tools/harness/command-surface/command-entry.mjs` runs a
  public graph target.
  - **Admission.** It runs the shared public preflight in its own process:
    one Node start fewer than the separate preflight command.
  - **Producers.** It produces the target's registered producers, unless a
    graph child skips prerequisites.
  - **Launch.** It launches the graph with the environment the recipe used to
    assemble in Make: no public input but the target's forwarded ones, each
    with its origin (written through `run_context`'s
    `inputSourcesEnvironment`); the resolved machine state; and the `MAKE`,
    `NODE_BIN` and `TEST_SERVICES_BIN` bindings.
  - **Errors.** It reports configuration failures as the contract CLI did,
    with the same `[FAIL]` line and exit code 2.
- **Shared rules.** The renderer and the entry share one module,
  `task-surface/inputs.mjs`: the public and literal input names, the
  forwarded inputs, the canonical input paths and the machine-state names.
- **The 32 graph recipes** are now the Node runtime and one
  `$(call RUN_COMMAND_ENTRY,<target>,<expanded forwarded inputs>)`. The
  generated include adds `TASK_SURFACE_COMMAND_ENV`, which carries each
  public input's value and origin, and drops `TASK_SURFACE_GRAPH_RUNTIME`.
  The generated bindings file has 871 lines (968).
- **Manifest reads.** The entry reads the generated manifest without
  validating it again. Full validation costs 0.66 s, and generation and the
  source checks already own it.
- **Measured.** A one-row slice takes 0.9 s end to end (1.24 s); its graph
  takes 0.08 s.
- **Tests.** A command-entry test covers the launch environment (forwarded
  inputs and their origins, stripped inputs, machine state, bindings,
  selections, canonical paths, graph-entry producers) and the refusals. The
  task-surface report asserts the new recipe shape. An invalid `SUITE` is
  still refused with the same config error and exit code 2.
- **Specification.** Amended: a graph target's recipe is the Node readiness
  precondition and one command-entry call.
- **Validation.**
  - **Segment (`p110`).** These passed:
    - generation, lint (Go, scripts, shell), and the catalog, identity,
      generated and toolchain source checks;
    - `migration-drift` and `build COMPONENT=server-harness`, both graph
      targets now run through the entry;
    - nine command-surface rows (with the public registry parity, the
      wrapper smoke and the new entry tests), the routing contract and the
      nested-cancellation row.
  - **Problems `p110` found.**
    - **The surface check.** The single-writer rule flagged the entry for
      writing `CARTULARY_MAKE_INPUT_SOURCES`, which `run_context` owns. The
      entry now uses its `inputSourcesEnvironment`.
    - **The schema check.** It saw that edit made during its run (a stale
      validated context). Not a defect.
  - **`p111`.** The surface, schema and scripts checks and the two entry rows
    passed.
  - **`p112-check01`.** All 1,899 rows passed in a 559 s graph. The Go tools
    were reused again: gosec 2.0 s, goose 1.4 s, staticcheck 6.0 s.
  - **Finding: slower Go rows, not from this work.** Since P5-3d (`p107`,
    `p112`), Go rows in every module took 5 to 10% longer than in `p103`:
    543 s for the incident bundle rows against 494 s. That put the graph at
    about 559 s against 514 s. The isolated `module.incidentbundles` slice
    takes 140 s in all of these cases:
    - with the cgo-free test-services broker or one built with cgo;
    - with the cgo-free harness runtime or one built with cgo, without
      `-trimpath`.

    - at the pre-P5-3d commit (`28ebd924f`, checked out in place): 145.6 s
      and 141.8 s.

    So neither P5-3d nor this step slowed the Go rows. Go tests ran under
    the same Go settings before and after (`CGO_ENABLED=0`, and `GOFIPS140`
    was already inherited), and the same slice is as slow at the earlier
    commit. The machine ran slower in the evening than when `p103` ran.
    Graph-time comparisons need checks run close together.

**Step e2.**

- **Families.** 62 of the 74 public recipes are now the Node runtime and one
  entry call. They are the 32 graph targets, the step commands, the Node and
  owner tools, and bootstrap. The renderer and the entry classify a recipe
  with one shared function, `entryRecipeFamily` in `task-surface/inputs.mjs`.
  - **Step commands.** The entry builds the operation's argv with the
    operation runner's `operationArgv`. It runs that argv in a child that
    strips every public input and sets the machine state, the forwarded
    inputs and the recipe's own variables.
    - A recipe that reports a step runs under the step runner with its
      forwarded and literal inputs and their origins.
    - A summarized command keeps the public target that invoked it.
    - Other recipes run their child directly.
  - **Tools.** A Node or owner tool runs through `run-make-node-tool.sh`.
    It gets its inputs, every public input's origin and the target as its
    run context.
  - **Bootstrap.** Make still refuses undeclared inputs and admits the
    closed `PART` selector, because both happen before Node exists. Make
    then produces the Node runtime. The entry runs the operation the
    command-line selector names, then the target summary. An inherited
    `PART` selects nothing.
  - **Run context.** The entry writes the target through `run_context`'s
    `runContextEnvironment`, the single writer.
- **Kept in Make (12).** Help, `lint-markdown`, `test-run-status`, the seven
  UI review commands, `clean` and `distclean`. None of them prepares Node:
  - help prints the generated help projection;
  - the Markdown lint is the documentation-only check;
  - the status tool is the native runtime binary;
  - the review commands are the explicit-only agent skill;
  - cleanup can remove the Node runtime itself.

  The e2 exit said "every public recipe". These 12 are the exceptions, and
  the specification names them.
- **Generated Make.** The bindings file has 802 lines (871). The renderer's
  old step and tool branches are now unused for public targets. Step e3
  deletes them.
- **Tests.**
  - The command-entry test covers the step child, the step runner, inherited
    identity, the tool launcher and bootstrap selection.
  - The public-input tests follow the entry. Bootstrap checks the call order
    and the selected operation. The recovery literal-transport test runs the
    entry's step with the literal values.
  - The task-surface report asserts that lifecycle capture runs through the
    entry.
- **Specification.** Amended. Every family above runs through the entry, and
  the specification names the 12 kept recipes.
- **Validation.**
  - **Segment (`p116`).** These passed:
    - generation, lint (Go, scripts, shell), and the catalog, identity,
      generated, schema and toolchain source checks;
    - the converted targets run through the entry: `doctor`, the three
      `bootstrap` parts, `test-services-session-status`, `task-guide`,
      `target-plan`, `explain-run` and the cryptographic policy assessment;
    - ten command-surface rows, the native-session evidence row, the routing
      contract, both recovery process rows and the Markdown lint.
  - **Problems `p116` found.**
    - **The surface check.** The single-writer rule flagged two entry lines
      that wrote `CARTULARY_TEST_TARGET`, which `run_context` owns. They now
      call `runContextEnvironment`.
    - **The task-surface report.** It still asserted the old Make rendering
      of `services-up`'s inherited identity. It now asserts the entry call,
      and the entry test covers the identity.
    - **`reference_pack_package`.** The destination deployment's
      `package.sh start` failed at its migration gate, after nine scenarios
      had passed. This step does not touch that path, and the row passed when
      rerun (`p117`, 400 s).
  - **`p117`.** Generation, the scripts lint and the surface, generated and
    schema checks passed. Six command-surface rows passed, among them the
    report, the entry tests and the planner. The reference pack row passed.
  - **`p118-check01`.** All 1,899 rows passed in a 567 s graph (559 s in
    `p112-check01`). The command entry changes nothing inside the graph, so
    the difference is the machine (see e1's finding).

**Step e3.**

- **One parse.** Make parses once. `admission.mk` no longer re-executes Make
  under the workspace lock. It keeps only the goal rules:
  - `MAKECMDGOALS` cannot be overridden;
  - cleanup cannot be combined with managed work;
  - `test-run-status` must be the sole goal.

  The Makefile loses its admission branch, `PRODUCE`, the preflight and
  runner variables and `.SECONDEXPANSION`. It has 95 lines.
- **Admission per command.** Each managed recipe takes shared admission for
  its own command through `RUN_ADMITTED`
  (`bash tools/harness/workspace/admission.sh run --`), before that command
  prepares or writes anything:
  - the 62 entry targets;
  - the Markdown lint;
  - the seven UI review commands.

  Help and the run-status observer take no admission. Cleanup takes
  exclusive admission itself, as before.
- **The admitted launcher.** `tools/harness/command-surface/command-entry.sh`
  runs under admission:
  - It readies Node. It produces the pinned runtime, unless a graph child
    skips prerequisites. A target with a command-line selector or
    installed-only readiness requires the installed runtime instead.
  - It then runs `command-entry.mjs`.

  The Node producer still runs under admission, now inside the admitted
  command rather than in the re-executed Make.
- **One rule per target.** Each entry target is one rule with one line:
  `$(call RUN_COMMAND_ENTRY,<target>,install|installed,<expanded inputs>)`.
  The entry now sets what the target-scope variables set:
  - the recipe's exports (`CI=1` for `ci`, the existing-run-root flag for
    `seaweedfs-release-gate`);
  - the target as its run context, unless a public target invoked it.

  The per-target `CARTULARY_TEST_RUN_ID` freeze went: the Makefile computes
  and exports the identity once.
- **Deleted.**
  - From the generated include: the Node readiness, producer, preflight,
    target-summary and Make-tool macros, the argv and run environments, and
    `TASK_SURFACE_PREREQUISITES_NEEDED`.
  - From the renderer, which shrinks from 750 to 379 lines: the prerequisite,
    preflight and summary preludes, the step-command and tool renderers, the
    graph-child header and the `artifact_binding`, `aggregate`,
    `readiness_projection` and `summary_target` recipe types.
  - From validation: those four types, `graph_child_skips_prerequisites`,
    the `node` step mode and `failure_note`. No recipe used them.
- **Kept.**
  - The public-input strip list stays for the UI review recipes. Their shell
    launcher must report a missing Node as a structured receipt, so they
    cannot run through the entry.
  - The mode switches stay, because something still reads each of them:
    - `GRAPH_CHILD`: the step runtime and the runner;
    - `SUPPRESS_CHILD_SUCCESS`: output and test services;
    - `SKIP_PREREQUISITES`: the launcher and the entry's producers, which a
      nested `make` in the toolchain-pins test uses.
- **Generated Make.** The bindings file has 651 lines (802) and the runtime
  include 166 (174). Most of the rest is help text.
- **Measured.**
  - `make help` takes 8 ms (37 ms at the step 2 commit): one parse and no
    admission shell.
  - A one-row slice spends about 0.8 s before its graph starts, as after
    step 1. The two `go run` producer calls (the Node runtime, then the
    target's producers) dominate it. Replacing them is not part of this
    step.
- **Tests.**
  - **Task-surface report.** It asserts the admission macro, the admitted
    entry call and one rule per entry target with no target-scope variable.
  - **Cleanup contract.** It proves a recipe's admitted command excludes
    cleanup; this replaces the Make-prerequisite fixture. The identity probe
    no longer needs the admission branch.
  - **Public inputs.** The bootstrap and recovery tests run the real
    admission script and launcher; a fake `go` stands in for the Node
    producer.
  - **Command entry.** A new test covers the target exports and the run
    context.
- **Specification.** Amended:
  - the entry paragraph (admitted launcher, Node readiness, target exports;
    admission for the kept recipes);
  - TH-HARNESS-REQ-506 (admission per managed recipe command; help takes
    none);
  - the accounting scope (the admitted command, which Make parses before);
  - REQ-847 (each admitted recipe command is one outer invocation).
- **Validation.**
  - **Segment (`p120`).** These passed:
    - generation, lint (scripts, shell), and the surface, catalog, identity,
      generated, schema and toolchain source checks;
    - the converted targets: `doctor`, two `bootstrap` parts, `help`,
      `test-services-session-status`, `task-guide`, `target-plan`,
      `explain-run`, the cryptographic policy assessment and the Markdown
      lint;
    - 13 command-surface rows, among them the cleanup contract and the
      toolchain-pins row, which runs a nested `make` in a copied checkout;
    - the routing contract and both recovery process rows.
  - **Problem `p120` found: a P5-3d regression.**
    `harness.evidence_accounting.behavior.current_epoch_evidence` failed.
    Its selector-scope fixture wrote a pins file with only `go_version`.
    Since P5-3d, the Go build context requires the whole `go_environment`
    table. The row is in the `full` tier, so `check` never ran it. The
    fixture now writes this checkout's Go environment at the version under
    test.
  - **Owner slices (`p121`).** These cover the ci-only rows this work
    touches, without a `ci`. 70 rows passed:
    - every row of `harness.command_surface` (32),
      `harness.evidence_accounting` (15), `harness.generated_artifacts` (14)
      and `harness.test_catalog` (1);
    - the three release evidence contract rows;
    - five browser contract rows.
  - **UI review.** `ui-review-status` with a missing session still returns
    its structured error under admission.
  - **`p122-check01`.** All 1,899 rows passed in a 570 s graph (567 s in
    `p118-check01`). Its wrapper terminal receipt was published: basic
    diagnostics supervise the admitted recipe command as they supervised
    the re-executed Make.
  - **Not run.** `ci` folds into P4-7, as planned.

## 15. Phase 6 Plan — Phase 5 Residuals

Status: proposed 2026-11-27 at the owner's request; D30 to D34 approved as recommended the same day (15.5). P6-0 and P6-1 done (15.6); P6-2 done (15.7); P6-3 done (15.8); P6-4 done (15.9); P6-5 done (15.10); P6-6 done (15.11). It
removes the five items Phase 5 left open (G48 to G52). Each fix aims for the
cleanest lasting structure: behavior that exists only for compatibility goes,
rather than being carried forward.

### 15.1 Findings

Measured or traced on 2026-11-27 at `8f6a1ecc9`.

- **Mode switches.** The registry's `mode_switch` role holds 11 names.
  - The graph runtime sets four of them to `1` in every unit's environment:
    `GRAPH_CHILD`, `IDENTITY_PREPARED`, `SKIP_PREREQUISITES` and
    `SUPPRESS_CHILD_SUCCESS` (`run_linux.go`). Each `CARTULARY_HARNESS_` or
    `CARTULARY_` prefix is dropped here.
  - Because the switches are ambient, 30 assurance operations that start a
    real `make` begin their command with `env -u` for three of them. That is
    a strip list in the work graph owner.
  - The UI review starts operations through `operation-runner-cli.mjs` with
    `GRAPH_CHILD` and `SKIP_PREREQUISITES` set.
  - The readers implement three execution paths for one operation:
    - a graph unit, where the runner owns capture and the step runtime skips
      its own artifacts;
    - a public step target, which runs the step runtime with its own step and
      target artifacts;
    - the operation runner.
  - The specification still describes "a Make child selected as a graph
    unit" and its skipped prerequisites. Since P5-3e no unit re-enters Make.
  - The other seven are not structural:
    - `GENERATE_DRIFT_REFRESH` distinguishes two operations by an
      environment value.
    - `ALLOW_EXISTING_RUN_ROOT` has one writer and one reader.
    - `BUILD_CACHE_DISABLE` and `FORCE_REBUILD` are developer knobs that no
      public input declares.
    - `OUTPUT_MODE`, `PREPARATION_POLICY` and `EXECUTION_ENABLED` are real
      inputs or run context, filed under the wrong role.
- **The UI-review strip list.** The five UI-review recipes strip every public
  input in Make and run `ui-review/launch.sh`. The launcher scrubs
  `NODE_OPTIONS`, `NODE_PATH`, `DEBUG`, `PWDEBUG` and `OTEL_*`, checks the
  Node version and prints a structured `ui_review_command_result.v2` failure
  when Node is missing. The command entry checks only that `NODE_BIN` is
  executable and prints plain text. Node and owner tools launched by the
  entry inherit the entry's environment minus public inputs, so they are not
  default-deny either.
- **Environment names.** The registry holds 449 names. 165 appear in one file
  only, and 85 only in tests (83 of them `test_internal`).
  - 46 of the single-file names are in `start-web-e2e.sh`. That script
    passes values, including the restart secrets, through the environment to
    inline Node programs in the same file.
  - 68 are `test_internal` names owned by one test file.
  - About 40 are tool options, invocation context or step runtime names
    used by one program.
- **Startup.** A cached one-row `test-slice` takes 1.85 s outer, with a
  0.35 s graph. Four warm runs took 1.79 to 1.90 s.

  | Interval | Time |
  | --- | --- |
  | Make, admission, Node entry and preflight | 0.08 s |
  | `go run ./tools/harnessbuild produce frontend-install harness-runtime` | 0.43 s, of which `go list -deps` keying `harness-runtime` takes 0.17 s |
  | Graph `runtime_prepare` (planning and dead-runtime recovery) | 0.87 s |
  | Execution, including a second `go run … produce frontend-install` by the graph's own operation unit | 0.35 s, of which 0.10 s is the duplicate |
  | Publication and exit | 0.10 s |

  13.16 and 14.32 put the cost before the graph at about 0.8 s, dominated by
  `go run`. Planning is the larger cost, and the frontend installation is
  produced twice.
- **Release inventory.** The `release-inventory` producer runs only as
  `harness.release_inventory_artifacts`, which `harness.sbom` and
  `harness.license_report` need. Only `release-check` and the SeaweedFS gate
  reach them. No row or isolated command runs the producer. 14.30 says P4-7
  validated it, but P4-7 ran `check` and `ci`, so it has never run.

### 15.2 Gaps

| ID | Gap | Areas | Workstream | Priority |
| --- | --- | --- | --- | --- |
| G48 | Ambient mode switches select between three execution paths; four are set for every unit and 30 operations strip them again | Specification, implementation, tests | P6-2 | High |
| G49 | UI-review recipes bypass the command entry and keep a public-input strip list to report a missing Node; entry tools are not default-deny | Specification, implementation, tests | P6-3 | Medium |
| G50 | 449 registered names, many used in one file; secrets cross a shell boundary as environment variables | Implementation, tests, machine inputs | P6-4 | Medium |
| G51 | A one-row slice costs 1.85 s, mostly planning and a `go run` producer call; one producer runs twice | Implementation, specification | P6-5 | Medium |
| G52 | The release inventory producer has never run and has no isolated entry; 14.30 misstates its validation | Tests, documentation | P6-1 | High (release) |

#### G48 Ambient mode switches

- **Remediation.**
  - **One operation contract.** Every operation runs under an executor that
    owns prerequisites, run identity, output capture and the result: the
    graph runtime or the operation runner. A public step target runs its
    operation through the operation runner, as bootstrap does, instead of
    its own step and target artifacts. The step runtime has one behavior,
    and no child skips prerequisites or prepares identity.
  - **Delete** `GRAPH_CHILD`, `SKIP_PREREQUISITES` and `IDENTITY_PREPARED`,
    with every reader and writer. That includes the blanket in
    `run_linux.go`, the 30 `env -u` prefixes, the step runtime's
    legacy-artifact branch, the runner's `summary-target` branch and the
    UI review's two settings.
  - **Presentation belongs to the parent.** A parent that wants a quiet
    child captures its output and shows it on failure.
    `SUPPRESS_CHILD_SUCCESS` and `suppressChildSuccess` go.
  - **Arguments, not switches.**
    - `GENERATE_DRIFT_REFRESH` becomes `--refresh`.
    - `ALLOW_EXISTING_RUN_ROOT` becomes an argument of the contract command.
    - `BUILD_CACHE_DISABLE` and `FORCE_REBUILD` go (D31).
  - **Reclassify the real inputs.** `OUTPUT_MODE` is a declared public
    input. `PREPARATION_POLICY` becomes an argument of the producer command
    and a field of the review input. `EXECUTION_ENABLED` becomes a
    `run_context` field.

  Then the `mode_switch` role is deleted, and the registry check rejects a
  new one.
- **Areas.** Specification, implementation and tests:
  - The specification drops the graph-unit Make child paragraph and the
    entry's "unless a graph child skips prerequisites".
  - TH-HARNESS-REQ-158 is rewritten: identity comes only from the run
    context owner.
  - A new rule: no child's behavior depends on an ambient switch, and
    output suppression is the parent's.
- **Rationale.** The switches exist only to tell a child which of three
  paths it is on. One path makes them meaningless, and with them goes the
  machinery to stop them leaking, such as the 30 strip prefixes.
- **Long-term benefit.** One way to run an operation, so a fix or new
  operation is written once. No hidden coupling between a parent's
  environment and a child's behavior. The registry describes data, not
  control flow.
- **Compatibility and migration.**
  - The public step targets keep their names, inputs and exit codes. Their
    retained artifacts move from step-runtime files to the operation
    runner's result. Results readers already read that result, which the
    migration step confirms.
  - The developer knobs need no shim: the public cache mode and store
    cleanup replace them (D31).
- **Risks if unresolved.** Every new nested test needs the strip prefix or it
  silently skips prerequisites. The graph-unit and public paths diverge. The
  specification describes a mechanism that no longer exists.
- **Validation.**
  - The registry has no `mode_switch` role.
  - `git grep` finds none of the deleted names outside dated tracker
    history.
  - No operation command contains `env -u`.
  - `check`, `ci` and `release-check` plan the same units, and only the
    changed operations change digest.
  - Segments pass for `harness.command_surface`,
    `harness.evidence_accounting`, `harness.generated_artifacts`,
    `harness.browser` (the eight UI-review rows included) and the assurance
    operations.
  - Then one `check`.

#### G49 UI-review recipes outside the entry

- **Remediation.**
  - The entry reports Node unavailability as a structured result for every
    target. The shell checks the pinned version, not only that the file
    exists. It prints the target's declared envelope, which the generated
    recipe passes as a literal argument: the UI-review v2 result for review
    targets, the harness result line otherwise.
  - The UI-review commands become ordinary entry tools.
  - **Deleted:** `launch.sh`, `TASK_SURFACE_PUBLIC_INPUT_STRIP_ENV` and
    the renderer's review branch.
  - Entry tools get default-deny environments built from the registry, as
    units have since P5-4b. That replaces the launcher's scrub list with
    the general rule.
- **Areas.** Specification (the entry paragraph and the "stay Make recipes"
  list), implementation, tests.
- **Rationale.** The exception existed because one failure needed a
  structured report. Making that report a property of every target removes
  the exception and improves every target.
- **Long-term benefit.**
  - Only help, the Markdown lint, the run-status observer and cleanup
    stay Make recipes.
  - A missing or wrong Node reports the same way everywhere.
  - Tools inherit nothing undeclared.
- **Compatibility and migration.** Same command names, inputs and v2
  result. The UI-review skill documents no launcher path. A tool that relied
  on an inherited undeclared variable fails its segment and gets a
  declaration.
- **Risks if unresolved.** Two admission paths. A version-mismatched Node
  passes the entry's existence check. Tools inherit `NODE_OPTIONS` or debug
  flags from the shell.
- **Validation.**
  - A test runs each recipe family with Node absent and with the wrong
    version, and checks the structured result and exit 2.
  - The eight UI-review rows pass, the seeded review included.
  - The task-surface report asserts no strip variable.
  - A tool's captured environment holds only declared names.

#### G50 Environment-name sprawl

- **Remediation.** One rule: an environment name exists only where a value
  crosses a process boundary between different programs, with a declared
  writer and reader, or where it is a declared public, product or user
  input. Then:
  - **Browser stack.** The inline Node programs in `start-web-e2e.sh`
    become modules that take one JSON document on standard input. Secrets
    never enter an environment, and 46 names go.
  - **Test-local names (D32).** A name used only in test sources is owned
    by its test and needs no registry entry. The check rejects such a name
    in non-test code or in any unit environment grant. The 84
    `test_internal` entries go. A Go test that re-executes itself passes
    its mode as an argument where that is simpler.
  - **The rest, about 40.** Each is reviewed:
    - writer and reader in one process: a variable;
    - a harness parent and child: an argument;
    - a user knob: a documented tool option;
    - otherwise: deleted.
- **Areas.** Implementation, tests, the registry, its schema and check, and
  the specification's environment section.
- **Rationale.** The registry should describe the real interfaces. A name
  that never crosses a program boundary adds a registration, a check and a
  place for typos, with no isolation gain.
- **Long-term benefit.**
  - The registry roughly halves, and what remains is meaningful.
  - Secrets stop appearing in `/proc/<pid>/environ` of the browser stack.
  - New tests need no registry change unless they cross into harness code.
- **Compatibility and migration.** Internal names only. The browser stack's
  inline programs move into files that the catalog's shell coverage already
  scans.
- **Risks if unresolved.** Registry churn on every test change. Secrets in
  process environments. A shrinking signal-to-noise ratio that makes the
  check easy to ignore.
- **Validation.**
  - Single-file names are only public, product or documented user inputs,
    each with a reason in the registry.
  - No secret-bearing name is in any environment a launcher builds.
  - The browser rows pass, restart and SeaweedFS included.
  - The registry check rejects a test-local name placed in harness code.

#### G51 Startup cost

- **Remediation.**
  - **One owner per producer.** The entry produces only what launching the
    graph needs, the harness runtime binary. Operations the graph declares,
    such as the frontend installation, are produced by the graph alone.
  - **No `go run` on the hot path.** The entry runs a store-resident
    `harnessbuild` executable. A cheap check decides whether it and the
    harness runtime are current; recomputing `go list -deps` on every
    invocation is not cheap. The key design is chosen by measurement in P6-5
    and must stay exact, the G47 rule.
  - **Profile `runtime_prepare`** by phase: catalog load and validation,
    selector resolution, digests and dead-runtime recovery. Remove the
    dominant costs; for example, validate generated inputs once at
    generation and trust their digest at run time.
- **Areas.** Implementation and specification (the entry's producer step and
  the planner's trust of generated inputs), plus tests for the key.
- **Rationale.** Every agent and developer command pays this cost several
  times per task, and most of it is repeated work.
- **Long-term benefit.** Targeted segments and one-row loops become
  interactive. Removing the double production removes one more case of two
  owners for one output.
- **Compatibility and migration.** No interface change. The store gains one
  key record for the launcher.
- **Risks if unresolved.** Startup grows with the catalog. The double
  production hides ordering assumptions.
- **Validation.**
  - A cached one-row slice takes ≤ 0.8 s outer, measured over five runs.
    The interval targets are hypotheses to confirm: ≤ 0.15 s before the
    graph and ≤ 0.3 s `runtime_prepare`.
  - Plans are unchanged.
  - A stale-key test changes a harness source and sees the launcher
    rebuild.
  - One `check`.

#### G52 Release inventory unverified

- **Remediation.**
  - Give the producer an explicit-only row, owned by `harness.release`. Its
    unit runs the real producer in a private run-bound runtime and validates
    the pair: the CycloneDX schema, the license report and the semantic
    inputs.
  - Run it alone, fix what fails, and only then let the next
    `release-check` integrate it.
  - Correct 14.30.
- **Areas.** Tests (the row), documentation (14.30) and, if the run finds
  defects, implementation.
- **Rationale.** A release-only producer that has never run will fail at
  release time, the worst moment, and the memory rule forbids discovering
  that in `release-check`.
- **Long-term benefit.** The inventory can be proved on demand. Dependency
  changes that break it are found when they land, if D33 puts it in `ci`.
- **Compatibility and migration.** None. `release-check` keeps its edge
  through the same operation.
- **Risks if unresolved.** A failed release qualification. A false record of
  validation.
- **Validation.** The row passes alone twice: cold, and with the planner
  cache. Its outputs validate against their schemas. 14.30 is corrected.

### 15.3 Workstreams

| Step | Work | Depends on | Exit |
| --- | --- | --- | --- |
| P6-0 | Baselines: registry counts, plans and digests of `check`, `ci` and `release-check`, the startup breakdown (five runs) | — | Recorded here |
| P6-1 | G52: the inventory row, an isolated run and repairs; 14.30 corrected | P6-0 | The row passes alone, cold and cached |
| P6-2 | G48, in order: specification amendment; parent-owned presentation; one operation contract (public steps through the operation runner, single-behavior step runtime); delete the three structural switches, the blanket and the 30 prefixes; arguments for the single-pair switches; reclassify the real inputs; delete the role | P6-0 | 15.2 G48 validation; one `check` |
| P6-3 | G49: structured Node unavailability in the entry; default-deny tool environments; UI review through the entry; launcher and strip list deleted | P6-2 (the entry changes) | 15.2 G49 validation |
| P6-4 | G50: browser-stack JSON inputs; the test-local rule; the per-name review | P6-2, P6-3 (they delete names) | 15.2 G50 validation |
| P6-5 | G51: one producer owner; the store-resident launcher; `runtime_prepare` profiling and cuts | P6-2 (the entry's producer path) | 15.2 G51 validation |
| P6-6 | Validation and handoff: paired `check`; paired `ci` (or folded into the next planned `ci`); `release-check` once, only after every changed release row passed alone; Section 3 refreshed; G44, G45 and G48 to G52 closed | All | Section 9 protocol passes; the handoff written |

P6-1 is independent and smallest. It runs first because it guards the
release. P6-2 is the largest and carries the specification change. P6-3 and
P6-5 both change the entry, so they follow P6-2 and can run in either order.
P6-4 comes last of the code steps because the earlier steps delete names.

**Risks by step.**

- **P6-1.** The producer needs network access or scanner caches that the
  private runtime lacks. Mitigation: record the failure precisely and fix
  the producer's declared requirements.
- **P6-2.**
  - Retained artifacts that agents or reports read from step-runtime paths.
    Mitigation: inventory the readers before deleting.
  - Assurance tests that rely on public prerequisites inside a unit.
    Mitigation: their segment runs before the deletion lands.
- **P6-3.** Tools that needed an inherited variable. Mitigation: the
  default-deny change lands with segments for every tool target.
- **P6-4.** Inline browser-stack programs whose environment was read by
  their own children. Mitigation: trace children before converting.
- **P6-5.** A cheaper key that misses a dependency, which is G47 again.
  Mitigation: the key must be exact and a stale-key test proves it, or the
  step keeps `go list` and accepts the cost.

### 15.4 Validation Protocol

Section 9 applies.

- **Each step.** Segments in the run's exact configuration, then the step's
  own validation. A `check` only where 15.3 says so. Every `ci` is folded
  into P6-6 unless a step's risk needs one.
- **`release-check`.** Only after P6-1's row and every release row a step
  changed have passed alone (the memory rule).
- **Markdown.** `lint-markdown` for every tracker change.

### 15.5 Decisions

| ID | Decision | Recommendation |
| --- | --- | --- |
| D30 | Approve Phase 6 scope and order (P6-0 to P6-6) | Approve. **Approved by the owner 2026-11-27** |
| D31 | `BUILD_CACHE_DISABLE` and `FORCE_REBUILD` | Delete. The public cache mode and store cleanup cover both; if a measured need remains, add explicit producer arguments. **Approved 2026-11-27** |
| D32 | Test-local names | A location rule instead of 84 registry entries. **Approved 2026-11-27** |
| D33 | Where the inventory row runs | Explicit-only and `release-check` by default. Add it to `ci` if its cached cost is ≤ 15 s, to catch dependency drift when it lands. **Approved 2026-11-27; in `ci` (15.6)** |
| D34 | Startup targets | Adopt 15.2's targets as hypotheses; P6-5 confirms or revises them with measurements. **Approved 2026-11-27** |

### 15.6 Baselines and the Release Inventory (P6-0, P6-1)

- **Baselines (P6-0).** At `3ecad9938`, from `target-plan … DETAIL=graph`:

  | Target | Units | Rows |
  | --- | ---: | ---: |
  | `check` | 372 | 1,899 |
  | `ci` | 500 | 2,652 |
  | `release-check` | 26 | 5 |

  The registry holds 449 names in nine roles, 11 of them `mode_switch`. The
  startup breakdown is 15.1's.
- **The rows (P6-1).** `harness.release.behavior.release_sbom` and
  `harness.release.behavior.release_license_report` are shell rows bound to
  the existing `harness.sbom` and `harness.license_report` validations. They
  share a new verification, `harness.release.verification.release_inventory`.
  Release qualification now names the rows instead of the operations, as it
  does for the package rows.
- **First real run.** The producer had never run. Run alone, it generated and
  validated both outputs:
  - cold, cache off, basic diagnostics: a 10.9 s graph (`p6-1-cold`);
  - `ci`'s exact configuration (`p6-1-ciconf`);
  - with the planner cache: a 7.3 s miss, then a 1.2 s hit, 2.1 s outer
    (`p6-1-cached1`, `p6-1-cached2`).

  No repair was needed.
- **Placement (D33).** The cold cost is under 15 s, so the rows are in the
  `full` tier:
  - `check`'s plan is unchanged;
  - `ci` gains exactly the inventory's three units and two rows (503 units,
    2,654 rows);
  - `release-check` keeps its 26 units with 7 rows, and only the two bound
    validations change digest.
- **Specification.** The inventory paragraph names the rows and their tier
  (amended).
- **Checks.** `make generate` and `source-check` `catalog` and `generated`
  passed. 14.30's claim is corrected.

### 15.7 Mode Switches (P6-2, done)

- **P6-2a: dead step wrappers (`74ed3e48e`).** `run-vitest-step.sh` and
  `run-playwright-step.sh` had no caller except their own smoke tests; the
  graph runs both runners directly. Removed with them:
  - their tests, assurance operations, explicit-only rows and preset checks;
  - the shell Vitest watchdog that only the wrapper used, and two unused
    shell functions;
  - three environment names that nothing reads any more (the registry check
    found the third).

  Plans are unchanged. The segment `p6-2a` (6 rows) passed.
- **P6-2b: `GRAPH_CHILD` and `SKIP_PREREQUISITES` (`9ab95fa51`).**
  - **The operation runner owns output only on request.** It runs an
    operation's commands bare unless its caller passes `--report`, which
    bootstrap and agent-finalize do, since they own their capture and target
    summary. The graph, the shell runner and the UI review run operations
    bare, which is what the switch produced before.
  - **One step-runtime behavior.** The browser stack calls its own steps
    directly, as it did under the graph. Nothing read the step artifacts its
    nested steps produced outside the graph.
  - **The entry always produces its prerequisites.** Tests that needed a
    fixture Node runtime use a stand-in `go`, as the bootstrap test already
    did. The toolchain-pins test's nested `make` uses one that skips only
    producer runs.
  - **Deleted:**
    - the runner's dead `summary-target` command;
    - the unused `graph_child_skips_prerequisites` field and its schema
      property;
    - the 64 strip entries in 32 operations;
    - both registry names.
  - **Specification.** The graph-child Make paragraph and the entry's skip
    clauses are replaced by the rule: no unit or child changes behavior
    because of an inherited mode switch.
  - **Proof.**
    - Lint `go`, `scripts` and `shell`, and `source-check` `catalog`,
      `generated`, `surface` and `schema` passed. ShellCheck SC2016 on the
      first stand-in was fixed with a heredoc.
    - **Segment (`p6-2b`).** All 40 rows passed:
      - eight command-surface rows, toolchain pins and public inputs among
        them;
      - two evidence-accounting rows and the routing contract;
      - five release rows;
      - the eight UI-review rows, both seeded reviews included;
      - all 14 `harness.generated_artifacts` rows;
      - two Timeline browser rows.
    - A public step target and `bootstrap PART=node` passed through
      `--report`.
  - **Plans.** Same units and rows. Only the operations whose commands
    changed have new digests: 1 in `check`, 18 in `ci`, 2 in
    `release-check`.
- **P6-2c: `SUPPRESS_CHILD_SUCCESS` and `ALLOW_EXISTING_RUN_ROOT`.** The
  first switch did three jobs, and each now has an explicit owner:
  - **Presentation.** The process that owns the terminal captures its
    children's output. The entry buffers its producer runs and shows the
    output only on failure. Graph units and agent-finalize substeps were
    already captured. The output library always reports normally.
  - **Existing run roots.** A target whose run identity names an existing
    run declares `existing_run_root` in its recipe, as the SeaweedFS gate
    now does. The step runtime's identity query passes
    `--existing-run-root`. No environment value grants reuse.
  - **Test services.** They log a suite's child processes to the suite's
    runtime directory whenever one resolves.

  Removed: 32 more strip entries, both registry names and the gate's export.
  Specification amended (the presentation and existing-run-root rules).
  - **Proof.**
    - Lint `go`, `scripts` and `shell`, and `source-check` `catalog`,
      `generated`, `surface` and `schema` passed.
    - **Segment (`p6-2c`).** All rows passed except
      `ui_review_workflow`: 9 command-surface rows (with the public wrapper
      smoke), evidence accounting, routing, release, generated artifacts, two
      browser rows and a PostgreSQL row.
    - `bootstrap PART=node` passed.
    - A machine-mode slice printed exactly one JSON result.
    - With the scan fix below, all eight UI-review rows pass (`p6-2c-review2`).
  - **Plans.** Same units and rows. Changed digests: 0 in `check`, 15 in
    `ci`, 1 in `release-check`, all operations whose commands changed.
- **The scan race (G53, `7e639c3d2`).**
  - **Symptom.** `ui_review_workflow` failed once in the segment and 2 of 5
    under stress, with diagnostics failing as `target_unavailable`.
  - **Diagnosis.** Temporary instrumentation in the native scope scan logged
    341 unreadable processes. All were exiting: the executable link was
    missing and the state still `R`. They were the harness's own short-lived
    processes:
    - 313 Node `MainThread`;
    - `cartulary-harness` session calls, which the test's two concurrent
      workflows each make every 50 ms;
    - `git` and `sh`.

    The scan retried for 10 ms and then reported the scope unresolved.
  - **Not caused by P6-2c.** The committed P6-2b code passed 10 of 10
    normally but failed 1 of 5 with the same signature under a loop of
    short-lived Node processes. P6-2c failed 5 of 22 before the fix; no
    mechanism linking it to this path was found.
  - **Fix.** An unreadable process whose address space is released settles
    like a zombie, since it can no longer run user code. A live process
    whose proof is only inaccessible keeps its executable link and stays
    unresolved, as the non-dumpable fixture tests still require.
  - **Proof.**
    - A new unit case covers the settlement rule.
    - The native session row passed.
    - Under the same induced churn, the workflow row passes 10 of 10
      (`scan-churn`).
- **P6-2d: `IDENTITY_PREPARED` becomes run-context data.** This departs
  from 15.2, which planned to delete it.
  - **Why it stays.** It is not a path switch. It seals the
    `{result_root, run_id, target}` tuple an executor established, so a
    command nested in that run reuses it:
    - a tool launched by the entry resolves the run root the entry's preflight
      created;
    - a step's children do the same;
    - an assurance test's nested `make` writes into its unit's run.

    Deleting it would leave a nested public preflight no way to tell its own
    run from a fresh one with the same identity, and it would refuse its
    enclosing run root. Any replacement recreates the same field.
  - **What changed.** The seal is a typed field of both run-context owners:
    `runContextEnvironment({ prepared: true })` in Node, and
    `runcontext.Context{Prepared: true}` in Go. It is written only with the
    identity it vouches for. The graph runtime, the entry's tool launches and
    the UI review now write it through the owners. The shell step runtime is
    already an owner path.
  - **Registry.** It moved from `mode_switch` to `invocation_context` under
    the `run_context` owner, so the registry check rejects any other writer.
    TH-HARNESS-REQ-158 is amended to say so.
  - **Proof.**
    - A new Go owner test passed, and the Node owner rejects any value but
      `true`.
    - Generate, lint and source checks passed. The first generate caught the
      new Go test uncataloged; it joined the `run_context` row.
    - **Segment (`p6-2d`).** All 32 rows passed: run context, command surface,
      evidence accounting (with the native session row), the eight UI-review
      rows, all of `harness.generated_artifacts` and a browser row.
    - `task-guide` and `frontend-fallow-static` also passed.
- **P6-2e: the last six names; the role is deleted.**
  - **`GENERATE_DRIFT_REFRESH`.** It was the script's existing `--refresh`
    argument in disguise. `generated_refresh` passes `--refresh`;
    `source_generated` and agent-finalize set nothing.
  - **`BUILD_CACHE_DISABLE` and `FORCE_REBUILD` (D31).** D31's premise half
    held: `make distclean` forces a rebuild only coarsely, and nothing
    replaced "neither read nor record keys". So D31's own fallback applies.
    The store's controls are `harnessbuild produce --no-cache` and `--force`,
    and the producer passes them to the renderer build as arguments. Both
    were exercised on `node-runtime`. This supersedes D28's environment form.
  - **`HARNESS_EXECUTION_ENABLED`.** It is run-context data: `executionObserved`
    in Node and `ExecutionObserved` in Go. The runtime and the
    execution-channel fixture write it through the owners. The registry
    check caught the fixture's direct write.
  - **Reclassified, departing from 15.2.**
    - `OUTPUT_MODE` is a `tool_option`: an operator's presentation knob read
      with a default. Making it a task-surface global input would change
      public-input stripping for no gain.
    - `PREPARATION_POLICY` is single-writer `invocation_context`. The review
      decides it for its whole preparation subtree, including Make's
      `GOTOOLCHAIN` and `testcontainersx` library code, which an argument
      cannot reach.
  - **The `mode_switch` role is deleted** from the registry, its check and
    the specification, which now states that a behavior flag is an argument
    or single-owner run context.
  - **Residual test isolation.** 31 assurance operations still start with
    `env -u CARTULARY_TEST_TARGET VERBOSE CI_VERBOSE`. These are not
    switches: the target is run context and the other two are inherited
    presentation inputs. The tests strip them so a nested `make` behaves as
    if run standalone. Moving that into the tests that nest `make` is
    follow-up work.
- **P6-2 exit.**
  - Lint, source checks and the segment passed: 21 rows, including the whole
    `harness.evidence_accounting` owner.
  - **First `check` (`p6-2-check01`).** It failed two units: generated drift
    and the JSON-shape check. I had edited `run-context.mjs` and the fixture
    after the last `make generate`, so the topology index was stale. After
    regeneration, the 14 generated-artifact rows and both source checks
    passed. Its graph also rebuilt the report renderer once (129 s), because
    `build-runtime.mjs` is part of the renderer's key.
  - **Second `check` (`p6-2-check02`).** All 1,899 rows passed in a 579 s
    graph (589 s outer).
    - **Timing.** The critical path and slowest units match P4-7's 520 s
      pair. Unit time is about 8% higher across the board, including Go test
      units that P6-2 does not touch. One run cannot attribute that; P6-6's
      paired runs will.

### 15.8 UI Review Through the Entry (P6-3, done)

- **A structured unavailable Node, for every target.** In `installed` mode
  the admitted launcher checks that the runtime exists and runs the pinned
  version. Otherwise it fails with configuration exit 2 in the envelope the
  generated recipe passes:
  - the UI review gets its `ui_review_command_result.v2` result;
  - every other target gets
    `[FAIL] target=… failure_class=config failure_reason=configuration_error
    exit_code=2 subject=node condition=missing|incompatible`.

  Before, the launcher checked only that `NODE_BIN` existed and printed plain
  text.
- **The UI review is an entry family.** Its seven commands run as one entry
  call each. The entry runs the review client with a default-deny
  environment: its own inputs and their origins, the output mode, a caller's
  run identity and the names review preparation forwards. The client keeps
  validating its own inputs and identity.
  - **Deleted:** `ui-review/launch.sh`, `TASK_SURFACE_PUBLIC_INPUT_STRIP_ENV`
    and the renderer's review branch.
  - **Help text.** Help, the Markdown lint, the run-status observer and
    cleanup are the only Make recipes left.
  - **Run identity.** A caller's run identity now reaches the client as the
    entry received it. Before, the launcher passed it only when the user set
    it. A Make-generated run ID is as unique as one the client generates.
- **Default-deny tool environments.** Node and owner tools launched by the
  entry receive only declared names, by the rule units follow: registered
  harness names outside the product and test roles, and Make variables that
  operation executions name. They also get the process and tool basics.
  Before, a tool inherited the entry's whole environment minus the public
  inputs, including `NODE_OPTIONS`, `DEBUG` and `OTEL_*`.
- **Specification.** The entry paragraphs are amended: the review family,
  default-deny tools and the structured Node failure.
- **Tests.** The command-entry tests cover:
  - default-deny tool and review environments;
  - the review family;
  - both envelopes for a missing and an incompatible Node;
  - rejection of an undeclared envelope.

  The task-surface report asserts the review's entry calls.
- **Proof.**
  - Generate, lint and source checks passed.
  - **Segment (`p6-3`).** All 27 rows passed: five command-surface rows, all
    14 `harness.generated_artifacts` rows and the eight UI-review rows. The
    public-workflow test drives real `make ui-*` commands.
  - `task-guide`, `target-plan`, `explain-run` and `test-run-status` ran
    under the new environments.
  - A real `make ui-review-status` returned its single structured result.

### 15.9 Environment Names (P6-4, done)

The registry went from 398 names (449 before Phase 6) to 251. Every
remaining name crosses a process boundary with a writer and a reader, or is a
declared public, product or operator input.

- **Browser stack (P6-4a).** The four inline Node programs in
  `start-web-e2e.sh` became `web-e2e-session-cli.mjs`. The stack passes
  values on standard input as NUL-separated `key=value` records, so the
  restart secrets never enter a process environment. 40 transport-only names
  went.
- **Test-local names (P6-4b, D32).** A name that only test sources mention is
  owned by its tests and is not registered.
  - The registry gained `scopes.tests`: the test-file globs and `testdata`.
    They moved out of `scopes.harness`. The owner-write exemption for tests
    uses the same scope instead of a separate pattern.
  - The `test_internal` role is gone, from the registry, the planner's
    uninherited roles and the entry's undeclared roles. 83 names became
    test-local.
  - A name that harness code outside the tests mentions, a unit command in
    the work graph owner included, needs a role. A registered name that only
    tests mention is reported for removal.
  - The one test name a unit command set, the seeded review profile, became
    two test files, one per profile.
- **The per-name review (P6-4c).** 84 single-file names were reviewed.
  - **Dead code.** The Go, Vitest and Playwright step-output runners under
    `output/test-output/runners` had no caller: the step runtime's
    `emit_report_step_summary` was never called. They, their manifest
    adapter, the `playwright-artifacts.mjs` facade, `playwright-selection.mjs`
    and the unused `playwright.webserver-backed.config.ts` were deleted,
    about 3,000 lines. The shell step summary is the only one left.
  - **Unread names.** Writes nobody read were removed: the row list beside
    the row runner's `--row-ids`, the fixture builder's resource profile, the
    browser stack's database, frontend mode and command kind, restart secret
    path, server and web log paths and backend generation reference in its
    environment, and agent-finalize's retained-run names. A scrub of a name
    nobody sets went too.
  - **Options nobody set.** The runner script path, the scheduler progress
    bound, the task-surface runtime Make path, the shell step's failure note,
    accounting and counting modes, the inotify thresholds and seven derived
    or ineffective `dev-stack.sh` options were removed. The remaining
    `dev-stack.sh` options are documented in its header.
  - **Variables.** `process-lifecycle.sh` kept its state in five
    `CARTULARY_LIFECYCLE_*` globals; they are now `_lifecycle_*` shell
    variables.
  - **Excluded.** `tools/backend_module_boundaries.json` lists a retired
    variable as a forbidden product token; it never reads the environment and
    is excluded from the scan.
  - **Kept.** 34 names stay in one file. Most are Go constants used by other
    files through the constant, output markers, generated layout variables,
    or operator options that a test sets.
- **Specification.** The environment registry paragraph is amended: the
  test scope, the test-local rule and the crossing rule.
- **Not done.** The plan's validation asked for a reason per single-file name
  in the registry. The role and the tool's own documentation carry it; a
  reason field would change the role lists the Go planner and `childenv`
  decode, for little gain.
- **Proof.**
  - Generate, `lint CHECK=scripts` and `CHECK=shell`, `source-check`
    `generated`, `surface` and `catalog`, and `frontend-fallow-static`
    passed. The inspection reports no findings.
  - **Segment (`p6-4a-*`).** Passed: the browser artifact assurance, browser
    stack, development stack and environment registry rows, 10 browser rows
    across evidence, entities, timeline and network flow, the preparation
    contract, and the whole `module.timeline` owner (202 rows). This segment
    ran no backend reset. The `p6-4bc-*` segment below did: its native
    fixture lifecycle row resets one real stack ten times through the new
    lease update.
  - **Segment (`p6-4bc-*`, five owner slices).** All 17 rows passed: the
    environment registry, public registry parity, development services and
    stack, task-surface report, browser stack, work-graph planner and native
    runtime rows; current-epoch evidence and output accounting; browser
    artifact assurance, the UI-review contract, both seeded review profiles
    and the native fixture lifecycle; and one evidence and one timeline
    browser row on a real stack.

### 15.10 Startup (P6-5, done)

A cached one-row slice went from 1.79 s to 0.76 s outer (median of five warm
runs, `web.workbook.regression.timeline_capture_characterization`, the 15.1
row). Each interval meets its D34 target:

| Interval | Before | After | Target |
| --- | --- | --- | --- |
| Before the graph: Make, admission, entry, preflight, producers | 0.46 s | 0.14 s | ≤ 0.15 s |
| `runtime_prepare` | 0.90 s | 0.26 s | ≤ 0.3 s |
| Graph execution | 0.31 s | 0.26 s | — |
| Outer | 1.79 s | 0.76 s | ≤ 0.8 s |

Profiling showed a different cost split from 15.1: on this Vitest row
`runtime_prepare` was 0.85 s, almost all of it repeated whole-tree work.

- **Planner scan memo.** Each plan regex-scanned the JavaScript row
  runner's ~350 modules, the generated schema validators among them, to
  find their imports: 0.6 s on one core. The planner now keeps each scan by
  the file's content digest and the scanning rules' identity, so a closure
  reads only changed files. Prepare fell from 0.85 s to 0.23 s.
- **Source digest memo.** Every graph hashed all 9,600 snapshot files,
  1.76 GB, mostly reference-pack fixtures: 0.8 s of CPU, 0.1 s of wall. The
  snapshot now keeps each regular file's digest with its stat identity, as
  Git's index does, and uses it while the identity is unchanged. A digest is
  kept only for a file whose change time is two seconds older than the
  capture, so a later change always moves it. Capture fell to 0.065 s.
- Both memos live in the graph cache directory and are used only when Git
  ignores it, so a memo can never become a source input. A test checkout
  without that ignore keeps none.
- **Resident launcher.** `harnessbuild` is now the registered producer
  `harnessbuild`. A launcher runs its published executable. That executable
  checks that the store root for its current key holds its own bytes, and
  otherwise hands the same arguments to `go run`. A compiled run publishes it
  for the next one.
  - The Node callers (the entry, the operation runner and the frontend
    artifact) share `producerInvocation`.
  - A source change makes the next run rebuild and republish it (2.0 s
    once). Restoring the source reuses the earlier root with no build.
- **Go binary key memo.** A Go binary's key ran `go list -deps`, `go env` and
  `node --version` on every check, about 0.2 s. A memo per build environment
  now records what they read:
  - the executables' stat identities and the build variables;
  - the Go configuration and workspace files;
  - every closure directory's listing, test files aside, and each directory
    down to an embedded file;
  - the digest of every file in them.

  It answers the key while all of that is unchanged, and is kept only when it
  all settled before the commands ran. The key itself is unchanged.
  `--no-cache` and `--force` bypass it.
- **Lazy toolchain readiness.** Go toolchain readiness runs before a
  producer's first Go command, not before every Go producer, so an answered
  key runs no Go at all. The warm producer call is now 0.05 s, with no Go
  subprocess, against 0.37 s.
- **One producer owner.** Graph recipes and graph-entry operations no longer
  name the frontend installation receipt. The entry produces only the
  harness runtime; the graph's `harness.frontend_install` unit owns the
  frontend installation.
  - A new planner guard rejects an operation that names an artifact binding
    without waiting for its producer.
  - The guard found two real gaps that the entry's duplicate production had
    hidden: the seven UI-review operations never waited for the frontend
    installation (they now need it), and `credential_capacity_assessment`
    named the server, migrate, operator, renderer and Syft artifacts that its
    script never uses. Its declared design consumes release-check's package
    as a lone quiet unit, so the stale prerequisites were removed rather
    than built.
- **Plans.** `check`, `ci` and `release-check` keep their units, needs and
  structure. The only digest changes are the two Go units whose test lists
  gained the three new tests.
- **Specification.** Amended: the store section (the launcher, lazy
  readiness, the key memo), the command entry (one producer owner and the
  guard) and the cache paragraph (the planner memos).
- **Tests.**
  - `TestCacheFacts` adds file-scan memo reuse and invalidation;
    `TestSourceSnapshot` adds the digest memo and its absence where Git does
    not ignore the cache.
  - `TestOperationsWaitForTheirProducers` (new) covers the guard.
  - `TestGoBinaryKeyMemo` (new) covers source edits, constrained files,
    embedded files and directories, `go.sum`, `go.work` and the build
    environment, each with no command on the second check;
    `TestHoldsNamesTheCurrentRoot` (new) covers the launcher's self-check.
  - The installation test accepts both launcher forms.
  - Two fixtures follow the single owner: the command-entry test expects
    only the runtime from a graph launch, and the toolchain-pins fixture that
    runs the drift check alone drops the receipt with the need.
- **Proof.**
  - Generate, `lint CHECK=go`, `scripts` and `shell`, `source-check`
    `generated`, `surface`, `catalog` and `schema`, and the Markdown lint
    passed.
  - **Segment (`p6-5-*`, six owner slices).** 21 rows passed: the planner,
    artifact store and native runtime units; public registry parity; the
    task-surface report; the toolchain pins; the environment registry; the
    routing and current-epoch evidence contracts; all eight UI-review rows
    and the native fixture lifecycle; browser artifact assurance; the
    timing row; and one evidence browser row on a real stack. The first run
    failed the two fixture rows above; after the fixture updates both passed.
  - **`check` (`p6-5-check01`).** Passed: 372 units and 1,899 rows in a
    505 s graph, against 579 s for `p6-2-check02` and 520 s for P4-7.
  - Timing: six warm slices at 0.75 to 0.78 s. The stale-launcher probe
    rebuilt once and the restored source reused its root.

### 15.11 Validation and Handoff (P6-6, done)

P6-6 validated Phase 6 under the Section 9 protocol (`CARTULARY_OUTPUT_MODE=ci`,
basic diagnostics, cache off, sequential).

- **Paired `check`.** `p6-5-check01` (on the code committed as P6-5) and
  `p6-6-check02` passed all 1,899 rows in 505 s and 493 s graphs (517 s and
  504 s outer).
- **`p6-6-ci01`: one deterministic failure.** `owner_boundaries`, a `ci`-only
  row, rejected P6-3's import of the private `browser/review-recipes.mjs`
  from the command entry. P6-3's segment had not included it. Fixed by
  importing through the browser facade (`0a4bcb889`).
- **`p6-6-ci02`: three failures.**
  - **Generated drift.** The facade fix was committed without regenerating,
    so the render index was stale.
  - **The planner row's closure went broad.** Re-exporting through the facade
    pulled the whole review recipe graph into it. `reviewForwarded` now has
    its own module, which the facade, the recipes and the native review
    client import (`f0813155c`). The client's own import of the old export
    was found only by a full UI-review segment.
  - **`ordinary_shutdown_ac604`, a rare product flake (G55).** The server
    set no `ErrorLog`, so Go wrote a raw TLS handshake error to stderr ahead
    of the process's single JSON diagnostic. Its errors are now structured
    warnings in the server log; a new runtime test fails without the fix.
    Stress then exposed a second race (1 in 20): the test sent its stop
    before the server could have read the held request, so the drain found
    nothing in flight. The request now expects 100 Continue, so the stop
    follows the handler's first read. It passed 20 of 20 under mixed load
    (`p6-6-ac604-stress4`), and the `app.server` and
    `platform.httpruntime` owners passed (`3f9139070`).
- **Paired `ci` at `3f9139070`.** `p6-6-ci03` and `p6-6-ci04` passed all
  2,654 rows in 1,325 s and 1,310 s graphs.
- **`p6-6-release01`: the SeaweedFS gate blocked.** All seven release rows
  passed. The gate required its recovery row's unit to be uncacheable, which
  it had not been since G35 made service-backed integration rows cacheable
  on 2026-11-25; `release-check` had not run since.
  - **The key gap (G54).** The owner asked that the gate use the cache
    unless that weakens a guarantee. It did: the recovery row runs the
    built `operator`, and none of the operator's sources were in its key.
    26 cacheable rows run a server, operator or migrate binary.
  - **Fix (`2947948a4`).** A unit's closure now holds each consumed binary's
    Go import closure without tests, its module files, and, where that
    closure embeds a generated directory, the producing web bundle's
    declared inputs and client-support file, all from the producer registry
    and the workspace layout. The recovery unit's closure grew from 3,654 to
    5,725 files. The gate admits a result the cache reused under the plan's
    key for the unit and still rejects an unkeyed reuse.
  - **Proof.** A seeded cache entry flowed through
    `make seaweedfs-release-gate` as a real cache hit (`p6-6-key-gate`). A
    comment-only change in `internal/app/operator` made the next gate run
    execute the row instead (`p6-6-key-probe`).
- **`release-check` at `2947948a4` (`p6-6-release02`).** Passed in a 422 s
  graph: all seven release rows and the gate.
- **`ci` was not rerun after `2947948a4`.** The protocol runs with the cache
  off, so the new key code does not run in `ci`, and the gate is not a `ci`
  unit. Its rows were proven on segments and through the gate.
- **Section 3** is refreshed from these runs.
- **Gaps.** G44, G45, G48 to G53 and the new G54 and G55 are closed.
- **Handoff.**
  - `check` sits at about 500 s against its 500 s target; `ci` at about
    1,320 s meets the 1,450 s component target, not the 1,200 s G31 target.
  - Run roots are unchanged at about 320 MB for `check` and 790 MB for
    `ci`; the event log is most of each. The 150 MB target is not met.
  - The browser stack's backend reset path, rewritten in P6-4a, runs in
    `ci` through `harness.browser.integration.native_fixture_lifecycle`.
    `TestNativeFixturePhysicalLifecycle/owned` resets one real stack ten
    times through the native broker (`reset-route.sh`, then
    `start-web-e2e.sh --session-reset-backend` and the lease update). It
    fails unless each reset's lease records the next backend generation, and
    it passed in `p6-6-ci04`. The `ci` graph's own browser cohorts never
    reuse a stack (22 stacks in `p6-6-ci01`), and the row is not in `check`,
    so `check` does not exercise a reset. (Corrected 2026-11-27: an earlier
    version of this note counted only the graph's own stacks and said no row
    ran the path.)
  - The 26 binary-consuming rows now re-run when their binary's code
    changes, and the server and operator rows also when the frontend
    changes. That is the price of an exact key.
  - Follow-up noted in 15.7: 31 assurance operations still strip
    `CARTULARY_TEST_TARGET`, `VERBOSE` and `CI_VERBOSE` for test isolation.

## 16. Phase 7 Plan — Run-Root Size and Wall-Time Margin

Status: proposed 2026-11-27 at the owner's request; D35 to D41 approved as
recommended the same day (16.5). It addresses the two residuals of Phase 6's handoff (15.11):

- `check` is at its 500 s target with no margin, and `ci` (about 1,320 s)
  misses the 1,200 s G31 target;
- run roots are about 320 MB for `check` and 790 MB for `ci`, against
  150 MB.

### 16.1 Findings

Evidence: `p6-6-check02`, `p6-6-ci04` and a sampled `check`
(`p7-0-psi-check`, 496 s graph). The sampled run recorded host CPU, I/O and
memory pressure, disk writes and the PostgreSQL data size of every live
generation.

- **Run-root composition.**

  | Part | `check` | `ci` |
  | --- | ---: | ---: |
  | `unit-events.ndjson` | 257 MB | 512 MB |
  | Browser cohort reports (`playwright-report.json` and `playwright-checkpoint.json`) | — | about 120 MB |
  | Fixture materializations at the root's top level | 0.9 MB (38 dirs) | 38 MB (91 dirs) |
  | `diagnostics/` (resource samples 19 MB in `ci`) | 11 MB | 24 MB |
  | Raw Fallow reports (`dupes.json`, `health.json`) | — | 19 MB |
  | Everything else | about 50 MB | about 75 MB |

- **The event log is wait churn.** 99% of its bytes are `wait_started` and
  `wait_ended`: 136,794 pairs in `check` (368 per unit), 232,459 in `ci`.
  - REQ-371 opens a new segment whenever the blocking unit IDs change, and
    every segment carries the full blocker list. A waiting unit therefore
    restarts its segment about every 300 ms, whenever any holder finishes.
  - Segmenting on reason and blocking resources would keep 18% of the
    segments. Segmenting on reason alone keeps 725 in `check` and 1,268 in
    `ci`, so the log would be about 3 MB and 5 MB.
- **Post-graph time scales with root bytes.** `check` spends 11–12 s
  outside the graph and `ci` 27–30 s; both are about 27 MB/s of retained
  root. The runtime's own closing phases take 4 s, and the retained-root
  secret scan takes most of the rest: it reads every byte once for each
  registered secret (measured in P7-0, 16.6). A shrunk root removes most of
  it.
- **`check` is bound by PostgreSQL, and PostgreSQL by the disk.**
  - 122 PostgreSQL units hold 3,686 unit-seconds; eight generation slots
    make that about 461 s, close to the 493–505 s wall. The ten heaviest
    units are 50% of it. All eight slots are busy for the whole run (7.5 on
    average); compile, link and setup are only 6% of unit time.
  - In the last third of the run, CPU pressure is 0.2% and seven of 19 CPU
    tokens are claimed, while I/O full pressure rises to 6.8%.
  - The run wrote 68 GB to the virtual disk (137 MB/s), which was busy 85% of
    the time. PostgreSQL containers wrote 41.8 GB of it. 67 generations
    lived 12 to 230 s each, and each grew to 1–3 GB.
  - Live PostgreSQL data peaked at 9.5 GB across generations (2.8 GB for the
    largest), and available memory fell to 12.3 GB of 31 GB.
  - P4-1 found that ten generations gained nothing over eight, so adding
    slots does not help while the disk is the limit.
- **`ci` is bound by browser lanes, and its browser chain starts late.**
  - 26 browser cohorts hold 4,376 unit-seconds; four lanes make that about
    1,094 s.
  - 23 cohorts are eligible at 14 s but start at 180 to 195 s. Long Go and
    PostgreSQL units admitted at 6 to 9 s hold the object-store lanes, CPU
    and generations they need for up to 244 s. G31's reservation covers only
    units that are already waiting. Starting the cohorts at 14 s would make
    `ci` about 1,145 s.
  - `build_operator`, a 1 s unit that three cohorts need, waited 135 s for a
    CPU token.
  - Lanes default to 4 (maximum 6). `ci` claims 14.3 of 19 CPU tokens on
    average, nine in its last third, and at most 8 GB of memory.
- **Success-path bulk.**
  - Each browser cohort keeps both the Playwright report and its checkpoint.
    The checkpoint is the reporter's crash fallback and duplicates a report
    that parsed.
  - Raw Playwright reports are diagnostic-only and secret-bearing (the
    artifact table). The spec requires raw Fallow JSON to be retained as
    artifacts on success.
  - Network Flow fixture comparisons copy their committed inputs into
    `<run>/NF-FIX-…` at the root's top level. The artifact table places them
    under the target's run root.

### 16.2 Gaps

| Gap | Summary | Areas | Priority |
| --- | --- | --- | --- |
| G56 | Wait segments restart on every change of blocking holders and carry the full holder list: 99% of the event log | Specification, implementation, schemas, tests | High |
| G57 | Successful runs retain raw diagnostic bulk: duplicate Playwright checkpoints, raw Playwright and Fallow reports | Specification, implementation, tests | High |
| G58 | Fixture materializations land at the run root's top level and keep copies of committed inputs; the top level is an open namespace | Specification, implementation, tests | Medium |
| G59 | Post-graph time grows with retained bytes, so large roots slow every command | Implementation, measurement | Medium (mostly solved by G56 to G58) |
| G60 | Long units admitted before the critical browser chain is eligible starve it for about 170 s; reservation covers waiting units only | Specification, implementation, tests | High |
| G61 | Browser lane capacity is a fixed default of 4 with CPU and memory headroom | Measurement, machine inputs, specification | Medium |
| G62 | Harness PostgreSQL data lives on the virtual disk, which bounds `check` and the Go phase of `ci` | Specification, implementation, tests, machine inputs | High |
| G63 | The everyday metric, a `check` after a localized change, has not been measured since 2026-11-25 | Measurement | Low |
| G64 | Rank ignores the pool that bounds the run: bottleneck work and its short gates wait behind side work for CPU (found in P7-4, 16.11) | Specification, implementation, tests | High |

#### G56 Wait-segment churn

- **Remediation.** The canonical stream records a wait as segments that
  change only when the wait reason changes. Each `wait_ended` carries
  bounded attribution computed in the scheduler, rather than one segment per
  holder change:
  - the blocked duration per logical resource during the segment;
  - the eight holder units with the most overlap, and their overlap times.

  Unit event schema v5 replaces v4 (a cutover; v4 runs stay historical,
  Section 3 rule 3). The full holder timeline, if ever needed, is an optional
  diagnostic rather than canonical evidence.
- **Areas.** REQ-371 and REQ-372 amendment; the scheduler (`engine.go`) and
  the canonical validators in Go and Node (`canonical.go`,
  `canonical-unit-events.mjs`); critical path, live observation and the
  performance explanation; schemas and generated validators; tests.
- **Rationale.** A wait's meaning is its reason and duration, plus what it
  was blocked on. The holders at each moment are scheduler internals that
  the spec already tells reducers to compact. Recording them as segment
  boundaries turns every completion into an event for every waiter: O(units
  × completions).
- **Long-term benefit.** The event log grows with units, not with their
  square. Readers stream it cheaply, and attribution keeps its explanatory
  value.
- **Compatibility and migration.** It needs a schema cutover with every
  reader updated in one step. Retained v4 runs keep validating under v4
  readers until they age out.
- **Risks if unresolved.** Roots grow quadratically with graph size and the
  secret scan with them. Every reader pays for 280,000 lines it reduces
  away.
- **Validation.**
  - Every partition invariant of REQ-371 still holds on real runs.
  - The event log is ≤ 10 MB for `check` and ≤ 20 MB for `ci`.
  - Critical path, queue duration and resource-blocked totals match the v4
    reduction of the same run within rounding.
  - The performance explanation still names the top blockers.

#### G57 Raw diagnostic bulk on success

- **Remediation.** Retention follows the outcome:
  - successful units keep normalized evidence (row results, summaries,
    bounded reports);
  - raw tool output is kept for failures and for an explicit diagnostic
    request.

  In detail:
  - the Playwright checkpoint is removed once the final report parses, and
    is kept only when it was needed;
  - raw Playwright reports and raw Fallow JSON, SARIF and Markdown are kept
    for failed units, or when an explicit raw-diagnostics request asks for
    them. That request is not `HARNESS_DIAGNOSTICS=basic`, which every
    Section 9 run sets (16.6);
  - bounded summaries, such as the Fallow static summary and its totals,
    stay in every run.
- **Areas.** The artifact table and the Fallow output paragraph (line 4648);
  the browser group runner and cohort reporter; the Fallow tool; the
  retained-root validators.
- **Rationale.** Rule 2 of Section 3 already says retained data must earn its
  bytes. Raw Playwright reports are secret-bearing, so keeping fewer of them
  also shrinks the redaction surface.
- **Long-term benefit.** `ci` roots stop growing with browser and analysis
  volume. Failures keep everything needed to diagnose them.
- **Compatibility and migration.** Any reader that expects raw reports on
  success has to be found and changed first; the inventory comes before the
  change.
- **Risks if unresolved.** About 140 MB per `ci`, much of it secret-bearing
  and duplicated.
- **Validation.**
  - A passing `ci` retains no checkpoint and no raw Playwright or Fallow
    report.
  - A forced failure of each producer keeps its raw output.
  - Every retained-evidence reader passes on both.

#### G58 Fixture materializations and the run-root namespace

- **Remediation.**
  - One materialization owner for Network Flow fixtures in Go and Node
    places each copy under `<run>/<target>/fixtures/<fixture_id>/`.
  - On success only its comparison summary is kept; the full materialization
    is kept on failure.
  - The run root's top level becomes a closed set that the retained-root
    validation enforces.
- **Areas.** The artifact table; the Network Flow fixture support
  (`tools/harness/fixtures/network-flow.mts` and the Go comparisons); the
  retained-root validator; tests.
- **Rationale.** The inputs are committed and digest-pinned, so copying them
  into every run proves nothing. A closed top level stops new producers from
  scattering private directories.
- **Long-term benefit.** A predictable root layout that readers and cleanup
  can rely on.
- **Compatibility and migration.** Fixture paths move within the run root;
  their readers follow.
- **Risks if unresolved.** 38 MB per `ci` today, and growing with every
  fixture.
- **Validation.**
  - A passing `ci` root has only declared top-level entries.
  - A failing fixture comparison keeps its materialization.

#### G59 Post-graph time

- **Remediation.**
  - Measure the split of post-graph time (secret scan, publication, Make)
    after G56 to G58. P7-0 measured it before them (16.6): the scan is
    6.8 s of `check`'s 11 s, and its cost is bytes times registered secrets.
  - If either command still spends more than 15 s, first make the scan
    independent of the secret count: match every registered secret in one
    pass, for example with a multi-pattern automaton. Then, only if still
    needed, scan each artifact when it is published rather than the whole
    root at the end. Publication already owns atomic writes, so it can own
    the scan record too.
- **Areas.** Measurement first; the publication owner and the retained scan
  only if needed.
- **Rationale.** A full rescan duplicates the reads of publication. The
  measurement decides whether that matters once roots are small.
- **Long-term benefit.** Command overhead stays flat as runs grow.
- **Compatibility and migration.** None unless the second step runs.
- **Risks if unresolved.** 30 s on every `ci`.
- **Validation.** `check` and `ci` each spend ≤ 15 s outside the graph.

#### G60 The critical browser chain starts late

- **Remediation.** Extend REQ-802's reservation with a bounded look-ahead.
  - Consider a unit on the plan's critical path that is not yet eligible,
    but all of whose unfinished needs are running.
  - Its claims count as reserved against any admission whose estimated
    runtime would outlast the needs' expected completion.
  - The look-ahead covers a horizon such as 60 s (D39), and work that fits
    its own estimate is still admitted.
  - Estimates come from the existing per-unit estimates.
- **Areas.** REQ-802 amendment; the scheduler; engine tests for the
  look-ahead and its horizon; one diagnostic `ci`.
- **Rationale.** The critical path is known before the run starts. Admitting
  a 244 s unit at 7 s that blocks a lane the critical chain needs at 14 s is
  the ordering error that G31 fixed for waiting units.
- **Long-term benefit.** The browser phase begins when its prerequisites end,
  and the rule applies to any future critical chain.
- **Compatibility and migration.** It changes no interface; plans are
  unchanged and only admission order differs.
- **Risks if unresolved.** About 170 s of every `ci`.
- **Validation.**
  - The first browser cohort starts within 10 s of its eligibility.
  - `ci` ≤ 1,200 s on a pair.
  - `check` is unchanged within ±30 s.
  - Browser runner time grows ≤ 15%.

#### G61 Browser lane capacity

- **Remediation.**
  - Measure five and six lanes (the policy's maximum) after G60, on paired
    `ci` runs.
  - Adopt a higher default only through a gate: wall gain, per-cohort time
    growth ≤ 15%, no load-dependent failure, and peak available memory
    ≥ 4 GB.
- **Areas.** Measurement; the browser lane policy and the spec's capacity
  table if adopted.
- **Rationale.** Four lanes were chosen before G30 to G32 and G60 changed
  how the host is shared. The measured headroom is CPU in the last third and
  memory throughout.
- **Long-term benefit.** The lane count matches the host as measured, not as
  it was.
- **Compatibility and migration.** `BROWSER_LANES` already selects up to 6.
- **Risks if unresolved.** The browser phase stays about 1,090 s.
- **Validation.** The gate above on two `ci` runs per setting.

#### G62 PostgreSQL storage on the virtual disk

- **Remediation.** Broker-owned PostgreSQL generations keep their data
  directory in memory (tmpfs) instead of an anonymous Docker volume. Every
  durability setting stays as it is: `fsync`, full-page writes, synchronous
  commit, checksums, `wal_compression` and normal checkpoints. Only the
  medium changes.
  - The seed image's data directory is copied into the tmpfs when a
    generation starts; Docker does not fill a tmpfs mount from the image.
    The copy is 75 MB.
  - Each generation's tmpfs has a size cap, for example 4 GiB against the
    observed 2.8 GiB peak. Its resident memory claim rises from 256 MB to
    that cap, so host admission bounds live generations by memory, and the
    `volume` claim goes.
  - Seed builders and explicit lifecycle owners (`postgres_migration`,
    process and recovery suites that stop or restart clusters) stay on disk.
    No test restarts a broker generation's container, which a tmpfs would not
    survive.
  - The adoption gate: `check` wall and PostgreSQL unit work, minimum
    available memory ≥ 4 GB, no OOM or memory-pressure events, and the
    suite's acceptance (REQ-804's durable WAL progress and template/clone
    isolation) passing unchanged.
  - If the gate passes, eight versus ten generations is re-measured, since
    the disk limit that made ten useless is gone.
- **Areas.** The REQ-804 and clone paragraphs (they say the harness
  "preserves `fsync`, full-page writes, synchronous commit…"); the
  provisioning identity, since the storage medium keys seed images; the
  `pgtest` owned-cluster start; physical resource claims in the topology;
  tests.
- **Rationale.** The disk is the measured limit: 41.8 GB of PostgreSQL writes
  per `check`, an 85%-busy disk, and idle CPU in the tail. G28 already moved
  Go test temporary work to RAM on the same reasoning: data that never has
  to survive a restart loses no durability the harness relies on. Harness
  clusters are discarded after every run. With the settings unchanged, the
  product's WAL, full-page and checkpoint paths still run; only their cost
  changes.
- **Long-term benefit.** PostgreSQL-backed work, about half of `check`,
  stops depending on the host's disk, and capacity becomes a memory budget
  that admission already understands.
- **Compatibility and migration.**
  - The medium joins the provisioning identity, so seed images rebuild once.
  - Machines with less memory get fewer concurrent generations through
    admission, not failures. The cap and the claim live in the topology.
- **Risks if unresolved.** `check` keeps no margin against its target, and
  PostgreSQL work grows with the suite on a disk that is already 85% busy.
- **Risks of the change.**
  - Memory pressure: 9.5 GB of live data at the observed peak becomes
    unreclaimable. The claim and the gate bound it; generations that grow to
    their cap fail clearly (disk full) rather than slowly.
  - Timing-sensitive tests could behave differently with near-free
    `fsync`; the gate's paired runs and stress catch that.
- **Validation.**
  - The gate above on a paired `check`.
  - One `ci`.
  - The `pgtest` contract rows and the recovery owner pass alone.

#### G63 The everyday metric

- **Remediation.** Measure a `check` after a one-file product change and an
  unchanged `check`, in normal cache mode, at the end of Phase 7. Record them
  against the 300 s target (G35).
- **Areas.** Measurement only.
- **Rationale.** The full-run wall is a stress figure; developers pay for
  the localized one.
- **Validation.** The two figures recorded in Section 3.

### 16.3 Workstreams

| Step | Work | Depends on | Exit |
| --- | --- | --- | --- |
| P7-0 | Baselines: reuse `p6-6-check02`, `p6-6-ci04` and `p7-0-psi-check`; inventory the readers of raw Playwright, Fallow and fixture artifacts; split post-graph time | — | Recorded here |
| P7-1 | G56: amend REQ-371 and REQ-372; event schema v5; scheduler attribution; every reader; tests | P7-0 | 16.2 G56 validation on segments and one `check` |
| P7-2 | G57 and G58: retention by outcome; one fixture materialization owner; closed root top level | P7-0 (reader inventory) | 16.2 G57 and G58 validation |
| P7-3 | G59: measure; publication-time scanning only if still over 15 s | P7-1, P7-2 | ≤ 15 s outside the graph |
| P7-4 | G60: look-ahead reservation | — | 16.2 G60 validation |
| P7-5 | G62, then G61: RAM-backed generations through their gate, then lane counts through theirs | P7-4 (the browser start fix changes what lanes buy); P7-1 (smaller diagnostics) | Gates recorded; adopted defaults amended in the spec |
| P7-6 | Validation and handoff: paired `check`, paired `ci`, `release-check` once, G63, Section 3 refreshed, gaps closed | All | Section 9 protocol passes; handoff written |

- **Order.** P7-1 and P7-2 first, because they change what every later
  measurement retains, and P7-1 is the largest win. P7-4 can run in parallel
  with them. P7-5 last of the code steps, because its gates need the earlier
  changes in place.
- **Risks by step.**
  - **P7-1.** A reader that silently depends on per-holder segments.
    Mitigation: the v4 to v5 comparison on the same run, and the cutover in
    one step.
  - **P7-2.** A consumer that reads a raw report on success. Mitigation: the
    P7-0 inventory, and a forced-failure test per producer.
  - **P7-4.** Wrong estimates reserving capacity for nothing. Mitigation: the
    horizon bound; work that fits its own estimate still enters.
  - **P7-5.** Memory pressure or a timing-sensitive test. Mitigation: the
    claim, the cap, the gate and stress runs before adoption.

### 16.4 Validation Protocol

Section 9 applies.

- **Each step.** Segments in the run's exact configuration, including every
  `ci`-only row the change touches; then the step's own validation. A
  `check` only where 16.3 says so. Every `ci` folds into P7-6 except G60's
  and G61's own measurements.
- **Generation.** Regenerate after every change to authored inputs before
  any run; P6-6 lost a `ci` to a stale render index.
- **`release-check`.** Only after every release row a step changed has passed
  alone.
- **Markdown.** `lint-markdown` for every tracker change.

### 16.5 Decisions

| ID | Decision | Recommendation |
| --- | --- | --- |
| D35 | Phase 7 scope and order (16.3) | Approve. **Approved 2026-11-27** |
| D36 | Wait segments | Segment on reason only, with per-resource blocked time and the top eight holders on `wait_ended`; schema v5 cutover. The alternative, segmenting on reason and resources, keeps 18% of today's churn. **Approved 2026-11-27** |
| D37 | Retention by outcome | Raw Playwright, Fallow and fixture output only for failures or an explicit diagnostic request; checkpoints removed once the report parses; amend the Fallow output paragraph. **Approved 2026-11-27** |
| D38 | Run-root targets | `check` ≤ 150 MB (unchanged); `ci` ≤ 200 MB; event log ≤ 10 MB and ≤ 20 MB. **Approved 2026-11-27** |
| D39 | Look-ahead reservation | Critical-path units only, with a 60 s horizon. **Approved 2026-11-27** |
| D40 | RAM-backed broker PostgreSQL generations | Adopt through the G62 gate, with unchanged durability settings; reopens the REQ-804 wording on the storage medium. **Approved 2026-11-27** |
| D41 | Browser lanes | Measure 5 and 6 after G60; adopt through the G61 gate. **Approved 2026-11-27** |
| D42 | Pool-aware rank (G64) | A unit's rank adds the longer of its downstream path and the bound of the most loaded pool it claims, recomputed at each decision. **Approved 2026-11-27** |

### 16.6 Baselines and Inventory (P7-0, done)

- **Baselines.** `p6-6-check02`, `p6-6-ci04` and `p7-0-psi-check` stand
  (16.1).
- **Post-graph split.** `p7-0-split-check` (511.5 s graph, 522.7 s outer,
  317 MB root) ran with the runtime binary wrapped by a timer. The run's own
  terminal receipt gives the scan interval.

  | Interval | Time |
  | --- | ---: |
  | Make, admission and the entry, before the runtime | 0.2 s |
  | Runtime start to the graph | about 0.4 s |
  | Graph | 511.5 s |
  | Graph end to the last target summary, run summary and diagnostics index | about 3.6 s |
  | Retained secret scan (`scan_interval`) | 6.8 s |
  | Receipt publication and exit | 0.06 s |

  - The same scan on copies of `p6-6-check02` and `p6-6-ci04` with no
    registered secrets took 0.9 s and 2.2 s. So reading the bytes is cheap;
    the cost is `ScanRetained` running one substring search for each
    registered secret over each 64 KiB chunk. The run registers a secret for
    every credential it mints, PostgreSQL generations among them, so the
    cost is bytes times secrets.
  - The 3.6 s includes the Go reduction of the 257 MB event log, which G56
    shrinks.
  - `ci` was not re-measured; its 27–30 s fits 790 MB at the same rates.
    P7-3 measures both after G56 to G58, and G59's first remedy, if one is
    needed, is a scan whose cost does not depend on the secret count.
- **Wait-event readers (P7-1).**
  - The scheduler (`engine.go`) is the only writer.
  - The canonical reducers in Go (`canonical.go`: timing, resource pressure)
    and Node (`canonical-unit-events.mjs`, `performance-projection.mjs`)
    validate segments and reduce them to reason totals, resource-blocked
    unions, segment counts, blocked units and resource holders.
  - The critical-path `waits` view (`critical-path.mjs`, critical-path schema
    v5) returns each segment with its blockers.
  - The performance explanation shows the first 20 blocked units and holders
    (`performance-analysis.mjs`).
  - Live views (`live_linux.go`, `live-observation.mjs`, `observation.go`)
    show the scheduler's current blockers, not events, so v5 leaves them
    unchanged.
  - `explain-run` still falls back to `critical_path_blockers` and
    `top_blockers`, which nothing produces any more.
- **Playwright readers (P7-2).** The browser target finalizer
  (`browser-target-finalizer-cli.mjs`) reads every cohort's
  `playwright-report.json` for visual reconciliation after the cohorts
  finish. A successful report can therefore go only after that consumer, in
  the finalizer, not in the cohort producer. Nothing reads the checkpoint
  once the report parses.
- **Fallow readers (P7-2).** The static summary's `artifacts` list names
  every raw file: dead-code JSON, SARIF and Markdown, dupes, health and the
  package-surface report (`fallow-static.mjs`). The producer must therefore
  decide retention and list only what it keeps, which changes the summary
  schema.
- **Fixture materializers (P7-2).** Three owners write at the root's top
  level, and G58's single owner replaces all three:
  - Go `networkflowfixtures.Run` (`NF-FIX-…-<n>`) already releases inputs
    and produced bytes after a pass and keeps the summary;
  - Node `tools/harness/fixtures/network-flow.mts` (`NF-FIX-…-node-…`) keeps
    inputs and produced bytes after a pass, which is the 38 MB in `ci`;
  - Go `irfixtures.ForTest` (`ir-incident-…`) keeps only its record after a
    pass.
- **Diagnostics level (P7-2).** Section 9 runs set
  `HARNESS_DIAGNOSTICS=basic`. If `basic` kept raw output, every protocol
  run would keep it and D38's targets could not be met where they are
  measured. Raw output is therefore kept for failures and for a separate
  explicit raw request; P7-2 settles that request's form in the spec,
  within D37.

### 16.7 Wait Events v5 (P7-1, done)

- **Specification.** REQ-371 now opens a successor segment only when the
  reason changes. Blockers that change within a reason are attributed on
  `wait_ended`:
  - `blocked_resources`: every blocking resource, with its blocked
    milliseconds;
  - `blocking_units`: the eight units with the most overlap, with their
    overlap milliseconds;
  - `blocking_units_omitted`: how many more there were.

  The telemetry paragraph and the critical-path `waits` records follow it.
  The unit event schema is v5 and the critical-path response v6, both
  cutovers.
- **Scheduler.** `engine.go` keeps one open segment per waiting unit. Each
  decision boundary charges the blockers in force since the previous one, so
  attribution is exact at the scheduler's own decision resolution. Every
  boundary uses the instant the stream records, so attribution never
  exceeds the emitted segment. Live views still show the current blockers.
- **Readers.**
  - The Go and Node canonical reducers check attribution against its
    segment: resources sorted and covering the segment, units ordered and
    bounded, holders registered and not the waiter itself, and no
    attribution on `rank` or `scheduler_stop`.
  - The critical-path `waits` view returns the attribution.
  - `resource_holders` is now the union of attributed holders.
- **Same-run comparison.** The v4 logs of `p6-6-check02` and `p6-6-ci04`
  were converted offline to v5, the way the scheduler now records them, and
  both forms were reduced:

  | Measure | `check` v4 | `check` v5 | `ci` v4 | `ci` v5 |
  | --- | ---: | ---: | ---: | ---: |
  | Event log | 270 MB | 3.2 MB | 537 MB | 5.1 MB |
  | Wait segments | 136,794 | 725 | 232,459 | 1,268 |
  | Reason totals, resource-blocked intervals, blocked units, critical path | — | identical | — | identical |
  | Distinct attributed holders | 371 | 33 | 497 | 52 |

  Holders fall because each segment names only its eight largest overlaps.
  The performance explanation listed 20 holders by ID from the full set, so
  it never ranked them. The critical-path `waits` view now names each
  segment's top holders with their overlap.
- **Tests.**
  - `TestWaitSegmentAttribution` (new) covers charging, zero-length
    blockers, the bound and tie order.
  - A new engine case keeps a waiter in one attributed segment across a
    holder change.
  - The canonical mutation cases add unchanged-reason, over- and
    under-attribution, attribution on `rank`, and unbounded omission. The
    Node reducer case replaces the holder-churn test with the same
    mutations.
- **Proof.**
  - **Segments**, all passing:
    - `p7-1-seg-contract`: `harness-contract`, 12 units, among them the
      evidence, observation, boundary and browser-assurance contracts that
      hold the changed Node tests;
    - `p7-1-seg-cmd`: `scheduler_smoke` and `native_runtime`;
    - `p7-1-seg-ev`: `contract_evidence_writer`;
    - `p7-1-seg-browser`: the six non-explicit `harness.browser` rows that
      run the runtime package.
  - **Not run in the harness.** The fixture change in
    `test-real-command-output.mjs` is a schema ID only. Its file passed
    under `node --test`, which is not canonical verification; its `ci`-only
    operation, `harness.assurance_output_contract`, joins P7-6's `ci`.
  - **`p7-1-check01`.** 371 of 372 units passed in a 505 s graph.
    `lint_go_format` failed on my edits' blank lines and import order. The
    fix was `make format`, plus keeping `eligibleAt` at the raw decision time
    so rank aging is unchanged. `p7-1-seg-lintgo` (`lint CHECK=go`) and
    `p7-1-seg-cmd2` then passed. No second `check` was run.
  - **Real-run figures**, against `p7-0-split-check`:

    | Measure | Before | `p7-1-check01` |
    | --- | ---: | ---: |
    | `unit-events.ndjson` | 270 MB | 3.2 MB |
    | Wait segments | 136,794 pairs | 725 |
    | Run root | 317 MB | 65 MB |
    | Retained secret scan | 6.8 s | 1.7 s |
    | Outside the graph | 11.1 s | 4.5 s |

    The 725 segments match the offline estimate exactly. Both readers work
    on the run: the critical-path `waits` view names each segment's top
    holders, and the performance view gives reason totals and segment
    counts.
  - **Exits.** The `check` event log is under D38's 10 MB. Its root is now
    under the 150 MB target before G57 and G58. Its post-graph time is under
    G59's 15 s. `ci` is measured in P7-6.

### 16.8 Retention by Outcome (P7-2a, done)

P7-2 is split in two. P7-2a is G57; P7-2b is G58 (16.9).

- **The raw request.** `HARNESS_DIAGNOSTICS` gains a third level, `raw`,
  which is `basic` plus raw tool output on success. Every requirement on
  `basic` (required accounting, the envelope, execution evidence, Go test
  durations) accepts either level. The manifest and performance-explanation
  enums widen, with no version change because no earlier run records `raw`.
  Units learn the level from the run context (`CARTULARY_HARNESS_RAW_OUTPUT`),
  as they learn `basic` from `CARTULARY_HARNESS_EXECUTION_ENABLED`. One
  diagnostics input stays, rather than a second input on 33 targets.
- **Specification.** TH-HARNESS-REQ-873 (new) states the rule: a successful
  unit keeps normalized evidence, and raw output that the unit has
  normalized stays only for a failure, a declared later reader, or `raw`.
  Its owner applies it after its own last reader. AC-177 covers it.
  REQ-830, REQ-856 and REQ-869 name `raw`; the Fallow output paragraph and
  the Fallow and browser artifact rows follow.
- **Playwright.** The cohort runner removes `playwright-checkpoint.json`
  once the report parses. For a passing cohort it also removes
  `playwright-report.json` and `playwright-output/`, except in the `visual`
  and `measurement` stages: the visual reconciliation, the UI-review import
  and the measurement finalizer read those after the cohort.
  `cartulary.browser_group_result.v12` records a removed report as `null`;
  its two later readers require the report their stage keeps.
  `removePrivateTree` now reopens sealed fixture copies (directories 0500)
  without following links, because browser tests seal their IR inputs under
  `playwright-output/`.
- **Fallow.** A passing `frontend-fallow-static` removes the raw dead-code
  JSON, SARIF and Markdown, `dupes.json`, `health.json` and the
  package-surface report. It keeps the summary, counts, warnings and both
  resolved configurations. `cartulary.fallow_static_summary.v3` records
  `raw_reports` as `retained` or `discarded`, and a discarded report's
  `artifact` is `null`. No reader used the raw files.
- **Tests.**
  - The Fallow cases add success (discarded), raw request (retained) and the
    existing failure (retained); the fixture now writes reports privately,
    as Fallow does under the private umask.
  - The cohort rule is a pure function, `cohortRetainsRawOutput`, tested
    for every stage, outcome and request.
  - A sealed tree with a link to an outside directory is removed and the
    outside directory is untouched.
- **Proof.** Segments in the Section 9 configuration, all passing:
  - `p7-2a-seg-regression` (`harness-contract SUITE=regression`, which holds
    the `ci`-only Fallow assurance) and `p7-2a-seg-contract`
    (`SUITE=contract`: the boundary, evidence, observation and
    browser-assurance contracts);
  - `p7-2a-seg-adapter` (the `ci`-only Playwright adapter row) and
    `p7-2a-seg-uireview` (`SUITE=ui-review`, for the import's null guard);
  - `p7-2a-seg-cmd` and `p7-2a-seg-ev`, the Go rows of the run context,
    planner, runtime, accounting and diagnostics;
  - real producers, each in its default form and under `raw`:

    | Segment | Raw output kept | Root |
    | --- | --- | ---: |
    | `p7-2a-seg-browser` (three IR-corpus and keyboard rows) | none: no report, checkpoint or output; null report refs | 3.1 MB |
    | `p7-2a-seg-browser-raw` | report and 9.4 MB of output, sealed IR copies among it | 13 MB |
    | `p7-2a-seg-fallow` | none: `discarded`, logs and both resolved configurations only | 2.1 MB |
    | `p7-2a-seg-fallow-raw` | every report: `retained` | 23 MB |

  - **Not run.** No `visual` or `measurement` cohort ran. Their behaviour
    changes only in that the checkpoint is removed and the group result is
    v12; both stages keep their reports. No forced producer failure ran
    either: failures keep everything because the code path that removes raw
    output is skipped.

### 16.9 Closed Run-Root Layout (P7-2b, done)

- **Specification.** TH-HARNESS-REQ-874 (new) closes the top level. It holds:
  - seven run-level files and nine run-level directories;
  - a directory for each projected target, each unit's report target, and
    the first component of each declared unit evidence output.

  Everything else a unit writes lives in its own `unit-artifacts/<unit>/`, the
  directory the runtime already gives every unit in
  `CARTULARY_STEP_ARTIFACT_DIR`. AC-178 covers it, and the Network Flow
  fixture row follows.
- **Placement.** G58 proposed `<run>/<target>/fixtures/`. The unit directory
  is more exact: a unit, not a target, produces this evidence, and a unit can
  serve several targets.
- **One rule in each language.** `fixtureartifacts.SelectedUnitRoot` in Go
  and `selectedUnitRoot` in Node resolve the directory and reject a missing
  or foreign one. `SelectedRunRoot` is gone.
  - Network Flow comparisons in Go and Node now share one contract: they
    materialize under `fixtures/`, and after a pass they keep the summary
    with its digests and release inputs and produced bytes. The Node owner
    used to keep everything after a pass; that was 38 MB per `ci`, 35 MB of
    it NF-FIX-029.
  - The IR fixture owner follows the same rule.
  - Eleven test-level writers move under the unit directory: generic
    endpoints, job attempts, source-admission passes, scaling evidence,
    catalog state, revisions paging, physical fixtures, the Vitest
    diagnostics contract, and three nested-run probes.
  - Step runtime places a target-less step that runs inside a unit or step
    of the same run in that enclosing directory. This removes `adhoc/`,
    which the generated-artifact drift check's render wrote. The
    same-run condition matters: the run-step assurance runs target-less
    steps against its own results roots and expects `adhoc/` there.
- **Enforcement.** After evidence publication the runtime checks the top
  level (`checkRunRootLayout`) and fails an undeclared entry as
  `artifact/artifact_error`, naming up to eight. A simulation over the
  retained `check`, `ci` and `release-check` roots, applying the same rules,
  found nothing undeclared beyond the writers moved here.
- **P7-2a correction.** `CARTULARY_HARNESS_RAW_OUTPUT` was missing from the
  environment registry. P7-2a's segments did not include the registry check,
  which is a `check` unit; `p7-2-check01` found it, and it is now registered.
- **Tests.** `TestRunRootLayout` (new) accepts the declared names and rejects
  a fixture copy, `adhoc` and a test record. The Node fixture-support test
  checks sealing during the comparison and release after it.
- **Proof.**
  - **Segments**, all passing:
    - the shell and type lints;
    - owner slices for every Go and Node row that calls a moved helper:
      `harness.browser`, `module.database_migrations`, `module.imports`,
      `module.incidentbundles`, `module.networkflow` (with two browser rows,
      one of them NF-FIX-029), `module.recovery`, `module.reference_data`,
      `module.revisions`, `module.timeline`, `web.networkflow`,
      `harness.command_surface` and `harness.generated_artifacts`;
    - `harness-contract` `SUITE=contract`, `regression` and `execution`;
    - `source-check` `CHECK=surface` (the registry) and `CHECK=generated`
      (the drift render, now under its unit).

    No segment root had an undeclared entry. The only retained inputs were
    the five deliberate failure cases of the Node admission test.
  - **`p7-2-check01`.** 371 of 372 units passed in a 483 s graph, with a
    64 MB root. Its top level held only declared entries, and the layout
    check raised nothing. The one failure was the registry check's two
    findings: the unregistered name, and a first version of the drift fix
    that wrote a run-context name from a script. Both were fixed and
    rechecked alone; no second `check` was run.

### 16.10 Post-Graph Time (P7-3, done)

G59 measured after G56 to G58, with P7-0's method: the run's terminal
receipt gives the scan interval, and file times give the publication phases.

| Interval | `p7-0-split-check` | `p7-2-check01` |
| --- | ---: | ---: |
| Graph | 511.5 s | 482.9 s |
| Graph end to the run summary and invocation envelope | 3.6 s | 2.0 s |
| Retained secret scan | 6.8 s | 1.6 s |
| Everything else (Make, entry, prepare, receipt) | about 0.7 s | about 0.9 s |
| **Outside the graph** | **11.1 s** | **4.5 s** |
| Run root (bytes) | 313 MB | 48 MB |

- **`ci` projection.** `p6-6-ci04` spent 30.0 s outside the graph: 24.7 s
  scanning 787 MB, and 4.4 s of publication. The scan cost per byte is
  higher in `ci` (0.031 s per MB against `check`'s 0.022) because it
  registers more secrets. Removing what G56 to G58 remove from that root:
  - the event log falls from 537 MB to 5.1 MB, by the 16.7 conversion;
  - checkpoints, reports, Playwright output, top-level fixture copies and
    raw Fallow reports, 187 MB in all, are gone.

  That leaves about 68 MB: about 2.1 s of scan and 2.5 to 3 s of
  publication, so about 6 s outside the graph. The event log projection is
  under D38's 20 MB, and the root under its 200 MB, indeed under 150 MB.
- **Decision.** Both commands are well under the 15 s exit, so neither
  remedy runs. A scan independent of the secret count, and scanning at
  publication time, stay unneeded options; G59 records the measurement that
  would reopen them. P7-6's paired `ci` confirms the projection.

### 16.11 Look-Ahead and Pool-Aware Rank (P7-4, done)

- **Look-ahead (G60, D39).** REQ-802 step 5 reserves for imminent work.
  - A pending unit is imminent when its estimated eligibility falls within
    60 s. That estimate runs through its whole need chain: a running need
    ends at its admission plus its estimate, and a pending need starts when
    its own needs end.
  - A ready unit that an imminent unit outranks, and that would still run
    when that unit becomes eligible, waits when admitting it would leave the
    imminent unit no room then. Room is projected from the plan's
    capacities, the running units still expected then, and the imminent
    units reserved before it, highest rank first.
  - An imminent unit that could not fit even without the candidate reserves
    nothing, so capacity bounds the reservations: four lanes, four cohorts.
    Work expected to finish in time is still admitted.

  G60 said "all of whose unfinished needs are running". In `ci` the long Go
  units are admitted at 1 s, while the cohorts' asset build is still pending,
  so that rule never fires; hence the whole-chain estimate.
- **Stale estimates.** The first `ci` with the look-ahead (`p7-4-ci01`)
  changed nothing, and the cause was the estimates. They were last refreshed
  from Phase 4 runs, before P6-5's producer reuse. The cohorts' chain
  carried cold-build costs (`build_report_renderer` 97.8 s against 3.2 s
  actual, `build_server_harness` 59 s against 2.5 s), so the cohorts looked
  158 s away. `make estimate-refresh` folded `p7-4-check01` and
  `p7-4-ci01`. With current estimates the cancelled `p7-4-ci02` started its
  first four cohorts at 5.4 s instead of 168 s.
- **Pool-aware rank (G64, D42).** `p7-4-check02` showed what the look-ahead
  cannot fix:
  - CPU is truly saturated for `check`'s first 240 s: 19 of 19 tokens
    claimed, 12 to 17 cores busy.
  - Rank, the path length alone, put side work ahead of PostgreSQL work for
    those tokens. One of the eight PostgreSQL slots idled for 80 s, and
    PostgreSQL units spent about 225 s waiting on CPU alone.
  - Short gates waited behind long units: `build_operator` 79 to 217 s, and
    in `ci` `build_server` 421 s. Its dependent then aged less than its
    peers, ran last, and left a 40 to 50 s single-unit tail.

  REQ-802 step 2 now adds to a unit's work the longer of its downstream path
  and the bound of the most loaded pool it claims: that pool's remaining
  estimated work over its capacity, recomputed at each decision. On the real
  plans the binding pools stand out: PostgreSQL in `check` (470 s, against
  CPU's 374 s) and browser lanes in `ci` (1,175 s). The bound covers the
  whole pool, not the pool less the unit's own share; subtracting the share
  would rank a unit that needs the whole pool below tiny ones. Ancestors
  still outrank their dependents.
- **P7-2b correction.** When the runtime itself must be rebuilt, the command
  entry's producer writes `harness-runtime-build/` before the graph exists.
  The layout check rejected it (`p7-4-seg-cmd`). It is now a run-level
  family in the code and in REQ-874.
- **Results.**

  | Run | Graph | PostgreSQL idle lane-s | Gate CPU wait | First cohorts |
  | --- | ---: | ---: | ---: | ---: |
  | `p7-4-check02` (look-ahead, refreshed estimates) | 506 s | 367 | 1,572 s | — |
  | `p7-4-check03` (and pool-aware rank) | 477 s | 178 | 341 s | — |
  | `p7-4-ci01` (look-ahead, stale estimates) | 1,307 s | 1,880 | 7,957 s | 168 s |
  | `p7-4-ci03` (all three) | 1,219 s | 1,022 | 3,528 s | 5.8 s |

  - `check03`: outer 483 s, all eight PostgreSQL slots busy from 5 s. Its
    critical path now ends with a 2 s unit, not the 50 s tail.
  - The remaining gate waits all have slack. In `check` two side Go units
    wait behind PostgreSQL work for `otel_conformance`, which finishes at
    255 s of 477. In `ci`, `build_server` and the release inventory feed
    leaf checks done at 588 s of 1,217.
  - `ci03`: outer 1,227 s. Its 27 cohorts hold 4,665 s of runner time (6%
    more than `ci01`, within G60's 15%; the refresh re-packed one more
    cohort). On four lanes from 5.8 s that bounds the run at about 1,172 s;
    it ended at 1,217 s with 180 idle lane-seconds. So 1,200 s now depends on
    lanes and PostgreSQL cost, G61 and G62 in P7-5.
  - 16.10's projection holds for `ci`: a 68 MB root, a 5.0 MB event log and
    6.8 s outside the graph.
- **Tests.**
  - `TestPoolAwareRanks` (new): bottleneck order, longest first within a
    pool, gate inheritance, and draining.
  - Two engine cases cover the look-ahead, its horizon and its capacity
    bound, and `TestRuntimeLookAheadReservation` (new) covers the ledger
    path.
  - AC-179 and AC-180 cover REQ-802's two amendments.
- **Proof.**
  - Segments: `p7-4-seg-cmd3` (`scheduler_smoke` and `native_runtime`),
    `p7-4-seg-lintgo2`, `p7-4-seg-stress2` (ten repetitions under mixed
    load) and `p7-4-seg-contract`.
  - Then `p7-4-check03` and `p7-4-ci03`, both passing.
  - `p7-4-ci02` was cancelled at the owner's request with SIGINT to the
    graph, which drained cleanly; recovery status shows nothing stranded.

### 16.12 RAM-Backed PostgreSQL Generations (P7-5a, G62)

- **Host change.** The owner raised the WSL allotment to 47 GiB and 24 CPUs
  before this step. The capability snapshot now gives 48,172 MB of memory;
  CPU tokens stay at 19 and generations at 8. Every baseline was retaken on
  the new host: `p7-5-base-check01`, still disk-backed, runs a 481 s graph
  (487 s outer), with 3,689 PostgreSQL unit-seconds and at least 29.7 GB
  available.
- **Claim (D40).** On the old 31 GiB host, eight generations claiming a 4 GiB
  cap would have taken 32 GiB, so the step paused while the owner added
  memory. On 48 GiB the approved rule fits: each generation's resident
  claims its 4 GiB data cap plus the 256 MB server budget, 4,352 MB, and no
  disk volume. Eight claim 34.8 GB.
- **Change.**
  - A broker generation, the one `testservices` starts, mounts a 4 GiB
    tmpfs at `/pgmem`. Its entrypoint copies the 75 MB seed into it before
    the stock PostgreSQL entrypoint runs; Docker does not fill a tmpfs mount
    from the image.
  - Seed builders, whose data directory is committed, and tests that own a
    cluster directly keep a disk volume.
  - `fsync`, full-page writes, synchronous commit, checksums and
    `wal_compression=lz4` are unchanged, as verified on a live generation.
  - The medium does not enter the template digest: the seed is the same on
    both media, so no seed rebuilds. This departs from G62's text, which put
    the medium into the provisioning identity.
  - The spec's seed and clone paragraphs now describe both media.
    `TestPostgresResidentClaimCoversMemoryData` (new) ties the topology
    claim to `pgtest.GenerationMemoryDataBytes`; a new `pgtest` case covers
    each medium's mount and entrypoint.
- **Gate.**

  | Run | Graph | PostgreSQL unit-s | Minimum available | tmpfs peak | OOM kills |
  | --- | ---: | ---: | ---: | ---: | ---: |
  | `p7-5-base-check01` (disk) | 481 s | 3,689 | 29.7 GB | — | 0 |
  | `p7-5-check01` | 447 s | 3,402 | 22.5 GB | 13.3 GB | 0 |
  | `p7-5-check02` | 428 s | 3,266 | 19.1 GB | 13.2 GB | 0 |
  | `p7-5-ci01` | 1,167 s | 8,281 | 22.0 GB | 7.2 GB | 0 |

  - The REQ-804 acceptance rows passed alone: template preparation (durable
    WAL progress, template and clone isolation), transaction isolation,
    cleanup, native fixtures, the `pgtest` and `testservices` contracts,
    `platform.postgres`, `module.database_migrations` and all 50
    `module.recovery` rows.
  - `p7-5-ci01` failed one unit, and the cause was mine. The local-session
    contract's nested-startup case sized its private ledger for the old
    512 MB resident (1,536 MB), and the session's resident now claims
    4,608 MB. The test now derives its capacities from the topology claims,
    keeping its 256 MB of slack. It passed in `p7-5-seg-contract`. The P7-5
    segments had not included `harness-contract SUITE=contract`, which holds
    this `ci`-only test; that is the P6-3 lesson again.
  - All of `ci`'s 502 other units passed in a 1,167 s graph, under the
    1,200 s target for the first time.

### 16.13 P7-5 Continuation Plan — Memory Accounting, Slots and Lanes

Status: proposed 2026-11-28 after G62; D43 to D47 approved as recommended
the same day. It replaces the rest of P7-5 (16.3) and keeps G61 at its end.
P7-5b to P7-5d are done (16.14 to 16.18). P7-5e closed without a change:
P7-5b measured that the disk does not limit the object store (G68, 16.14),
and P7-5d's ten object-store lanes halved its blocked wait time without
moving `ci`. P7-5f kept four browser lanes, and P7-5g closed with G70
(16.19). P7-6 is done (16.20).

#### Findings

- **Where the disk actually cost time.** The run summaries split `check`
  wall time into fixture acquisition, which creates each unit's database
  clone, and test execution:

  | | Disk (`p7-5-base-check01`) | tmpfs (`p7-5-check01` / `-check02`) |
  | --- | ---: | ---: |
  | Fixture acquisition | 104 s | 76 / 73 s (−28%) |
  | Test execution | 376 s | 370 / 354 s (−2 to −6%) |
  | PostgreSQL unit-seconds | 3,689 | 3,402 / 3,266 |
  | Graph | 481 s | 447 / 428 s |

  - The clone copy and its flush were the disk-bound part, and the tmpfs
    removed most of it.
  - The tests themselves are bound by round trips, polling and timeouts.
    Late in `check`, eight PostgreSQL units run on 3 to 7 busy cores.
  - The 85% disk utilization of 16.1 was mostly background write-back that
    no test waited on.
- **The memory charge is the next limit.**
  - Each generation is charged 4,352 MB, 2.6 times its use: eight are
    charged 34.8 GB against a measured tmpfs peak of 13.3 GB across all
    eight.
  - In `p7-5-ci01` memory blocks 1,030 wait records, every one alongside a
    PostgreSQL resource.
  - At ten generations (`p7-5-gen10-check01` and `-check02`, slots and
    object-store lanes raised to 10 by override) memory blocks 343 waits per
    run, so only nine slots fill. `build_server` then waits about 85 s, and
    a heavy unit that needs the server binary runs its 90 s last.
  - The graph is 420 and 424 s, against 427 to 446 s at eight, while
    fixture acquisition rises from about 75 to 96 s.
- **`check` is bound by its slots, not by hardware.** 3,266 unit-seconds
  over eight slots is about 408 s, against a 428 s graph. P4-1's finding
  that ten slots gained nothing was measured while the disk was the limit.
- **CPU accounting is as designed, at eight.** 19 tokens on 24 CPUs is the
  policy's 25% margin (`capacity.go`). PostgreSQL and object-store servers
  are charged no tokens and run in that margin, which holds at eight
  generations; at more, it needs measuring.
- **Other disposable data still on disk.**
  - The object store (SeaweedFS `-dir=/data`, `owned_store.go`) is the same
    pattern, and its pool is near-binding in `ci`: about 995 s of work over
    eight lanes.
  - Direct-owner PostgreSQL suites (recovery, migrations, process tests)
    keep disk volumes.
  - Browser temporary data (Chromium profiles, Playwright output) is
    unmeasured.
- **Not worth moving.** The Go build cache is persistent and already in the
  page cache; Go test temporary work is already in `/dev/shm` (G28); run
  roots are 48 to 68 MB.

#### Gaps

| Gap | Problem | Areas | Severity |
| --- | --- | --- | --- |
| G65 | A generation is charged its whole 4 GiB cap, 2.6 times its use, so memory caps generations and lanes before the hardware does | Specification, implementation, topology, tests | High |
| G66 | The generation count (8) comes from a disk-bound measurement; `check` is now bound by it | Measurement, capacity policy, specification | High |
| G67 | Service CPU (PostgreSQL, SeaweedFS) is uncharged and lives in the 25% margin, untested beyond eight generations | Measurement; capacity policy if needed | Medium |
| G68 | Object-store data sits on disk, and its pool is near-binding in `ci` | Specification, implementation, topology, tests | Medium |
| G69 | Direct-owner PostgreSQL suites keep disk volumes without a per-suite reason | Audit; implementation if material | Low |
| G70 | Browser temporary data's disk cost is unmeasured | Measurement | Low |

##### G65 Memory charge sized to the workload

- **Remediation.**
  - Size each generation's tmpfs by its resident profile, and charge
    exactly that size plus the server budget, so the charge stays an upper
    bound on use and admission never overcommits.
  - Profiles follow the resident kinds the planner already distinguishes: a
    unit generation for a `postgres_heavy` unit, a unit generation for any
    other unit, the shared generation, and browser-stack and measurement
    generations.
  - Each profile's size is its measured peak times at least 1.5, rounded up
    to 512 MB. The 4 GiB cap stays for heavy units.
  - The topology names one PostgreSQL claim per profile. The planner picks
    the profile's claim for each resident, and the broker request carries
    the size, so the tmpfs and the charge come from one value.
- **Areas.** The REQ-804 seed paragraph and the topology's
  `physical_resource_claims`; the planner's resident construction
  (`compile.go`, `browser.go`); the fixture request and `testservices`;
  `pgtest`; the claim test; a per-profile size sampler.
- **Rationale.** Charging the cap was the safe first step, and it held: no
  OOM, at least 19 GB available. The claim is an admission fact, so it must
  bound real use, but not by 2.6 times.
  - Charging an expected size under one large cap (16.12's paused option)
    would make claims smaller than possible use. Admission would stop being
    a bound, and a growing suite would find out through host memory
    pressure.
  - Per-unit observed sizes, refreshed like the work estimates, would be the
    most exact. But they add a new observation channel and couple claims to
    history, and an outgrown estimate fails a run. Profile sizes hold most
    of the gain with a few reviewable numbers. Per-unit sizing can be added
    later without changing the profile contract.
- **Long-term benefit.** Memory admission reflects reality. More
  generations, lanes and object stores can share the host without
  overcommit, and a profile that grows is resized in one reviewed place.
- **Compatibility and migration.** Claims shrink for all but heavy units. A
  generation that outgrows its profile fails with a clear disk-full error,
  which names the profile to resize. No schema version changes; the
  topology gains named claims.
- **Risks if unresolved.** Memory blocks the next slots and lanes (343
  memory-blocked waits at ten) and wastes the larger host.
- **Validation.**
  - A sampler measures each generation's peak with its profile, on one
    `check` and one `ci`, before any size is chosen.
  - After the change, the same runs show no disk-full failure, every peak
    under its size, and memory-blocked waits near zero at eight
    generations.
  - A claim test ties each profile's topology claim to its broker size.

##### G66 Generation count by measurement

- **Remediation.** After G65, measure 8, 10 and 12 generations, raising
  PostgreSQL and object-store lanes with them, on paired `check` runs and
  one `ci`. Adopt the best count through a gate:
  - `check` wall time, PostgreSQL unit-seconds and fixture acquisition;
  - minimum available memory at least 8 GB, and no OOM;
  - CPU pressure no worse than at eight;
  - no new failures.

  The count changes in the scheduler resource registry's defaults and in
  the spec's capacity table.
- **Areas.** Measurement; `tools/scheduler_resource_registry.json`; the
  capacity section of the spec.
- **Rationale.** `check` is slot-bound (about 408 s of work over eight
  slots). The ten-slot pair already shows a small gain even with memory
  blocking the tenth slot.
- **Long-term benefit.** The count follows the host's real limits, and the
  gate says how to revisit it when the host changes.
- **Compatibility and migration.** Defaults only. Smaller hosts keep fewer
  generations through the existing CPU-bounded policy maximum.
- **Risks if unresolved.** `check` stays near 430 s with idle hardware.
- **Validation.** The gate above at each count; the adopted count's pair
  repeats within ±15 s.

##### G67 Service CPU accounting

- **Remediation.** Record each service container's CPU (the samples
  already carry `container_cpu_us`) at every count G66 measures. If the
  services' combined CPU exceeds the margin under load, either charge each
  generation resident CPU, or derive the margin from the service count,
  whichever the data favors. Otherwise record the headroom and leave
  accounting unchanged.
- **Areas.** Measurement; the capacity policy only if the margin fails.
- **Rationale.** Uncharged service CPU is sound only while it fits the
  margin, and more generations shrink that slack.
- **Long-term benefit.** CPU tokens stay a true bound as service counts
  grow.
- **Compatibility and migration.** None unless the charge is added, which
  then lowers token use by units slightly.
- **Risks if unresolved.** CPU oversubscription at higher counts would show
  up as unexplained slowdowns.
- **Validation.** The service CPU share at each count is recorded; the
  adopted count leaves the margin unexceeded.

##### G68 Object store in memory

- **Remediation.**
  - Measure first: SeaweedFS block writes, and the share of object-store
    unit time in `ci`.
  - Then mirror G62: a broker object store keeps `-dir` on a tmpfs sized by
    measurement, charged in its resident claim, and its durability flags are
    unchanged.
  - Stores that a test restarts, and the SeaweedFS compatibility and
    release-gate instances, which test persistence, stay on disk after a
    per-suite audit.
- **Areas.** The object-store paragraphs of the spec; `s3test` and
  `testservices`; the topology's `object_store` claim; tests.
- **Rationale.** The same disposable-data argument as G62, on a pool that is
  near-binding in `ci`.
- **Long-term benefit.** The second shared service stops depending on the
  disk.
- **Compatibility and migration.** It takes the larger object-store claim
  from G65's memory budget; no interface changes.
- **Risks if unresolved.** The object-store pool may bound `ci` once lanes
  rise.
- **Validation.** A gate like G62's on one `ci`: object-store unit time,
  available memory, no OOM, and the SeaweedFS gates still passing on their
  disk instances.

##### G69 Direct-owner clusters

- **Remediation.** Audit each direct `pgtest.StartOwned` owner for a
  container restart, and measure the owners' share of `check` and `ci`. If
  it is at least 5% of either command's wall time, move the owners that
  never restart to the memory medium through the same `StartOptions`.
- **Areas.** Audit; the owning tests.
- **Rationale.** The medium should follow from whether data must survive,
  not from which API started the cluster.
- **Long-term benefit.** One rule for every cluster.
- **Compatibility and migration.** Per suite.
- **Risks if unresolved.** Small; these are few rows.
- **Validation.** The audit table; moved suites pass alone and in a
  `check`.

##### G70 Browser temporary data

- **Remediation.** Profile browser and renderer write volume and I/O
  pressure in G68's `ci`. Act only if browser temporary I/O accounts for at
  least 5% of cohort time.
- **Areas.** Measurement.
- **Rationale.** Unmeasured; a change before measuring would be a guess.
- **Long-term benefit.** It closes the last unmeasured disk path.
- **Compatibility and migration.** None.
- **Risks if unresolved.** Low.
- **Validation.** The measurement is recorded, with a decision.

#### Workstreams

| Step | Work | Depends on | Exit |
| --- | --- | --- | --- |
| P7-5b | Measure: generation peak per profile, service CPU, object-store and browser I/O, direct-owner share; one diagnostic `check` and one `ci` | — | Numbers recorded here |
| P7-5c | G65: profile-sized generations; spec, topology, planner, broker, tests; G67 and D49 folded in | P7-5b | G65 validation on segments, a `check` pair and one `ci` (G67 confirmed by targeted tests) |
| P7-5d | G66 and G67: 8, 10 and 12 generations through their gate | P7-5c | Count adopted or kept, with its evidence |
| P7-5e | G68: object store in memory, through its gate | P7-5b, P7-5c | G68 validation |
| P7-5f | G61: browser lanes 5 and 6 through their gate (D41) | P7-5d, P7-5e | Lane default adopted or kept |
| P7-5g | G69 and G70, only where P7-5b shows a material share | P7-5b | Audit and measurement recorded |
| P7-6 | Validation and handoff, as in 16.3 | All | Section 9 protocol passes |

- **Order.** Measurement first, because every later size and gate depends
  on it. G65 before G66, because memory blocks the slots that G66
  measures. G68 before G61, because lanes compete with the object store for
  memory and lanes.
- **Risks by step.**
  - **P7-5c.** A profile sized from one run can be too small; the 1.5
    margin, the disk-full failure that names its profile, and the `ci` in
    the gate bound that.
  - **P7-5d.** More generations raise fixture contention (96 s at ten
    against 75 s); the gate counts fixture acquisition.
  - **P7-5e.** A suite that restarts its store loses data on tmpfs; the
    audit comes first.
  - **P7-5f.** Lanes compete for CPU with the PostgreSQL pool in `ci`
    (CPU's bound is about 1,050 s); the 15% per-cohort limit catches it.
- **Protocol.** Section 9 and 16.4 apply. Every step runs the `ci`-only
  suites it touches before any full run, including `harness-contract
  SUITE=contract`, which P7-5a missed.

#### Decisions

| ID | Decision | Recommendation |
| --- | --- | --- |
| D43 | Generation memory charge | Size by resident profile from measured peaks with a 1.5 margin, and charge exactly that size; no overcommit. Rejected: expected-size charges under one 4 GiB cap (admission stops bounding use), and per-unit observed sizes (more exact, but a new observation channel; it remains a later option). **Approved 2026-11-28**. **Revised by the owner the same day after P7-5b (16.14):** profiles for browser-stack, shared and measurement generations, and per-row observed footprints for unit generations; the charge still equals the tmpfs size. |
| D44 | Generation count | Measure 8, 10 and 12 after D43 and adopt through G66's gate; keep 8 until it passes. **Approved 2026-11-28** |
| D45 | Service CPU | Charge it only if G67's measurement shows the margin exceeded. **Approved 2026-11-28**. **Resolved 2026-11-28 (16.16):** `p7-5c-ci03` showed the margin exceeded while the host was never short of cores; renderers are charged to their cohorts and the analyzers claim and cap their cores (D48). |
| D46 | Object store | Move broker stores to tmpfs through G68's gate; restarting suites and SeaweedFS gate instances stay on disk. **Approved 2026-11-28** |
| D47 | Direct owners and browser data | Measure first; act only at 5% or more of a command's wall time. **Approved 2026-11-28** |
| D48 | Tool CPU and the gosec scanner | Charge each browser cohort its renderer core; give gosec and govulncheck measured profiles and cap them at their claim; run gosec through a single-load driver over its library, and update gosec to v2.30.0. **Approved by the owner 2026-11-28** (both fixes, driver now, latest gosec); confirmed by targeted tests only, at the owner's direction. |
| D49 | Unit-generation memory model | Model a unit generation as a base plus additive row shares divided by duration, and pack units on their own generation in time and memory. Supersedes the per-row maximum of unit peaks, which over-claimed light rows and could under-claim repacked rows because databases accumulate (REQ-357). **Approved by the owner 2026-11-28** |

### 16.14 Measurements (P7-5b, done)

`p7-5b-check01` (429 s graph) and `p7-5b-ci01` (1,175 s, passing, under
1,200 s) ran with three samplers. One recorded each generation's tmpfs use
every 5 s by suite, joined to its allocation through the suite's
`service-scope.json`. One recorded each object store's data size, and one
recorded each container's cgroup CPU and writes (`check` only; the `ci`
sampler did not start).

- **Generation peaks.**

  | Profile | Count | Largest | p95 | Median |
  | --- | ---: | ---: | ---: | ---: |
  | Unit generation, heavy | 13 | 2.2 GB | 1.9 GB | 1.1 GB |
  | Unit generation, standard | 58 to 66 | 2.8 GB | 1.0 to 1.1 GB | 88 MB |
  | Shared generation | 1 | 0.8 GB | — | — |
  | Browser-stack generations (`ci`) | 27 | 264 MB | 158 MB | 105 MB |

  - The largest generations are long packed Go units that run many
    integration tests in one cluster: `module.auth` at 2.8 GB and reference
    data at 2.2 GB. Size follows a unit's work, not its heavy or standard
    profile.
  - Each unit's peak is stable: 2,753 against 2,814 MB, and 2,136 against
    2,198 MB, between the two runs. So D43's profiles cannot shrink unit
    generations, and per-unit observation can.
  - Under per-unit sizing (1.5 times the peak in 512 MB steps, 768 MB to
    4,352 MB), the median unit claim falls from 4,352 MB to 768 MB. The eight
    largest together claim 29.2 GB instead of 34.8. Browser-stack
    generations fall to 768 MB and the shared one to 1,792 MB.
- **Service CPU at eight generations.** PostgreSQL servers average 1.9
  cores (p95 3.4, maximum 3.8), and the object store 0.2. Together they fit
  the five-core margin, so G67 needs only re-measuring at higher counts.
- **Object store.** It writes 0.5 GB per `check` and its data peaks at
  147 MB, so the disk does not limit it. Its pool's work is 2,655
  unit-seconds in `check` and 7,518 in `ci` (a 940 s bound over eight
  lanes), and that time is spent elsewhere. G68's remedy would not pay; it
  closes without a change, under D46's gate.
- **Direct owners.** No `check` units; two `ci` units, 14 unit-seconds. G69
  closes without a change (D47).
- **Browser data.** The `ci` cgroup sampler did not start, so G70 is
  measured in P7-5f's `ci` runs instead.
- **Memory.** At least 18 GB available, no OOM kills.

### 16.15 Sized PostgreSQL Generations (P7-5c, G65)

D43 as revised: the topology carries one claim per generation kind, and a
unit generation is sized from its rows' observed footprints. The claim and
the generation's `tmpfs` come from one value, so admission still bounds use. The per-row footprint model below was replaced by additive shares and
memory-aware packing in 16.17 (D49); the profiles, broker sizing and
footprint recording stand.

- **Topology v17.** `physical_resource_claims` gains `postgres_shared`
  (1,792 MB), `postgres_browser_stack` (768 MB) and `postgres_measurement`
  (4,352 MB). `postgres` (4,352 MB) stays the unit-generation ceiling and
  default, the review owner's claim and a persistent session's reservation.
  Every profile keeps the other quantities of `postgres` and no volume.
- **Planner.** A unit generation claims three halves of its rows' largest
  footprint, rounded up to 256 MB and held between 768 MB and 4,352 MB, when
  every row has one; otherwise 4,352 MB. Shared, browser-stack and
  measurement residents take their profiles. 256 MB steps, not 512, because
  the claim already holds a 1.5 margin and the floor covers small units.
- **Broker.** The fixture layer reads the resident's memory claim when it
  creates a generation's owner and passes the claim less the 256 MiB server
  budget as `CARTULARY_PGTEST_DATA_BYTES` (one new name, both writers).
  `testservices` sizes the `tmpfs` from it, 4 GiB when absent.
- **Footprints.** `terminate-suite` reads the container's
  `/sys/fs/cgroup/memory.peak` before removing it and writes
  `_shared/test-services/<suite>/postgres-footprint.json`
  (`cartulary.test_services.postgres_footprint.v1`). The peak includes server
  memory and page cache, so it bounds the data directory from above. A
  failed read is reported and never fails cleanup.
- **Estimates v2.** `generations` holds three peaks in MiB per row.
  `estimate-refresh` folds each unit generation's footprint into every row
  of that unit, skipping cached units and non-unit generations; a malformed
  footprint refuses the run.
- **Bound.** For a peak p, the data capacity is at least
  max(512 MiB, 1.5p − 256 MiB), which is at least p, so a generation that
  repeats its observed peak fits.
- **Spec.** REQ-804's seed paragraph, REQ-865 and AC-168, the schema and
  artifact tables.
- **Segments.** `source-check CHECK=surface` and `CHECK=generated`, `lint
  CHECK=go` and `CHECK=types`, the planner, suiteservices and
  browser/testservices slices, and `harness-contract SUITE=contract` pass.
  End to end, `p7-5c-seg-footprint` ran two `platform.jobs` rows in one unit
  generation: 4 GiB capacity (no observation), 198 MiB peak. Folded into a
  scratch copy of the estimates, the rerun `p7-5c-seg-footprint2` planned
  768 MB, ran on a 512 MiB `tmpfs` and passed; the scratch fold was then
  reverted.
- **First gate run.** `p7-5c-ci01` (1,202 s graph) failed one unit,
  `harness.json_shape_check`: the footprint schema's attachment entry was out
  of order. The segments had not included `source-check CHECK=schema`, which
  runs that check. The entry was moved, outputs regenerated, and
  `CHECK=schema`, `CHECK=generated` and `harness-contract SUITE=contract`
  passed. 126 of 127 suites recorded a footprint. A failed run cannot be
  folded, so a passing `ci` records the footprints instead.
- **Second gate run.** `p7-5c-ci02` (1,194 s graph) failed two timing
  rows under CPU pressure: `harnessredact`'s linearity case took 5.04 s
  against its 5 s wall-clock bound (it usually takes about 3 s; the row
  passed in seven earlier `ci` runs at 43 to 51 s), and the Mermaid
  renderer's SVG test hit its 30 s timeout (the row usually takes 15 s).
  During the Mermaid unit, `cpu some` pressure averaged 36% and exceeded
  50% for 25 of 66 s.
- **Mermaid timeout.** The render test checks every case, two inline and six
  fixture vectors, each rendered twice, inside one 30 s deadline. Under
  mixed load the row took 20.0 to 21.2 s in five repetitions (about 15 s
  idle), and it averages 1.37 running threads against its 1-token claim, so
  the claim was not the cause. The cases now load with the module and the
  deadline is 10 s per case (80 s), so a new vector widens it instead of
  narrowing every case's share.
- **What G65 changed in `ci`.** Memory no longer blocks any `ci` wait
  (198,481 blocked unit-seconds in `p7-5b-ci01`, none in `p7-5c-ci01` or
  `-ci02`). CPU now blocks most (213,064 and 162,547 unit-seconds). Graph
  time did not improve (1,172 s before, 1,201 and 1,194 s after), and more
  of that time is spent at full CPU. CPU tokens cover test processes only,
  so resident PostgreSQL servers and browser stacks use cores on top of the
  19 tokens (G67).
- **Redaction test.** The linearity cases now bound the redacting thread's
  CPU time (about 2.5 s idle against 5 s), not wall time; three mixed-load
  repetitions passed.
- **Measured `ci` (G67).** `p7-5c-ci03` passed (1,182 s graph) with host,
  container and pressure samplers, and its footprints were folded: 458 rows
  observed, and unit-generation claims fall from 426,496 to 121,600 MB in
  `ci` (median 768 MB; the eight largest 29,184 MB).
  - Services used 4.9 cores on average (p90 6.5, maximum 11.1), above the
    5-core margin in 136 of 233 intervals. Renderers are 3.7 of that, about
    one core per running browser cohort (p90 1.3); PostgreSQL 1.2 across
    seven or eight generations; the object store 0.1.
  - The host was not oversubscribed: 11.8 busy cores on average (p90 16.0,
    maximum 21.7 of 24, 8 performance and 16 efficiency cores), CPU pressure
    9% on average. Units held all 19 tokens half the time while using far
    less.
  - Pressure passed 30% in 8 of 233 intervals, all in the first 260 s. The
    worst (63 to 80%, 21 busy cores) came as both `gosec` operations
    started beside four browser cohorts and two Vitest units. Each `gosec`
    and `govulncheck` operation claims one token but analyzes the program
    on every core.
- **Gate (passed 2026-11-28).** `p7-5c-ci04` recorded shares under the D49
  model (base 156 MiB, 458 rows; median share 34 MiB, largest 1,755) and was
  folded. On sized claims:

  | Run | Graph | Memory-blocked waits | Lowest MemAvailable | Peaks over claim |
  | --- | ---: | ---: | ---: | ---: |
  | `p7-5c-check01` | 435 s | 0 | 22.4 GB | 0 of 86 |
  | `p7-5c-check02` | 439 s | 0 | 22.1 GB | 0 of 86 |
  | `p7-5c-ci05` | 1,187 s | 0 | 26.0 GB | 0 of 99 |

  No disk-full error and no OOM kill. The `check` plan claims 110,336 MB
  across 86 unit generations (median 768, largest 3,840, none at the cap),
  against 374,272 MB at the fixed claim. `check` time is unchanged (429 s
  before), as eight generations never waited on memory there; `ci`'s
  memory-blocked time went from 198,481 unit-seconds (`p7-5b-ci01`) to none.
- **CPU after G67.** In `p7-5c-ci05`, CPU pressure averaged 5.6% (p90 9.1%,
  maximum 53%) against 9.1% (16.6%, 80%) in `p7-5c-ci03`. Units held all 19
  tokens most of the time (mean 18.5) while the host averaged 11.3 busy
  cores, and CPU is now the most-blocked resource (425,127 unit-seconds).
  The 25% token margin was sized for uncharged service CPU; with renderers
  now charged, only PostgreSQL (1.1 cores, p90 1.7) and the object store
  remain outside it. Reviewing that margin belongs with P7-5d's capacity
  measurements.

### 16.16 CPU Claims That Cover Use (P7-5c, G67)

`p7-5c-ci03` showed services above the 5-core margin in 58% of intervals,
while the host never ran out of cores; the pressure spikes came from tools
using more cores than they claim. The owner chose both fixes.

- **Browser cohorts.** `browser_ordinary` and `browser_measurement_quiet`
  claim 3 CPU tokens instead of 2: the pooled renderer each cohort drives
  used about one core (p90 1.3).
- **Analyzer claims.** Profiles `go_security_analysis` (4 CPU, 2,304 MB) and
  `go_vulnerability_analysis` (4 CPU, 7,168 MB) replace `standard` (1 CPU,
  256 MB) for the `gosec` and `govulncheck` operations. The wrappers cap
  parallelism at the claim through `CARTULARY_UNIT_CPU_TOKENS`
  (`GOMAXPROCS`, and `-concurrency` for gosec); the unused
  `CARTULARY_SEQUENCE_HOST_CPU_LIMIT` is removed. Before: gosec 14 to 15
  cores on 1 token, govulncheck 9 cores and 6.1 GB on 1 token and 256 MB.
- **Why gosec could not be capped.** The gosec command loads each of about
  460 packages with its own `go list -deps -export`, about 0.27 CPU-s each,
  and runs `-concurrency` (default: every core) of them at once; each one
  takes `GOMAXPROCS` threads. Capped at 4 it still used 6.9 cores. One load
  of every package costs 3.6 CPU-s.
- **Scanner driver.** `tools/go-analysis/gosec` runs gosec's rules and
  analyzers through its library (`CheckRules`, `CheckAnalyzers`, `Report`)
  with one load per module, keeping the command's discovery, build-constraint
  filter, rule selection, suppressions, report and exit status for the
  wrappers' flags and refusing any other. The `gosec` producer builds it:
  a `go_tool` may now declare its own `./package` in its module directory,
  and its key covers that command's source closure.
  - Parity against the upstream v2.30.0 command on all three wrapper
    profiles: identical issues and order (0, 0 and 144 advisory), file,
    line and `#nosec` counts, and no errors.
  - Per profile: 6.6 s and 114 CPU-s before, 2.0 s and 6.9 CPU-s after
    (about 3.5 cores at a cap of 4); peak memory 1.5 GB, because one load
    holds every package.
  - Each wrapper first runs the driver's fixture proof (`go test` of
    `./gosec`, offline), which must report its seeded G401 finding, a rule
    no scan profile includes.
- **gosec v2.30.0.** Updated from v2.29.0 at the owner's request; no
  finding changed on any profile. `tools/go-analysis` no longer requires the
  CLI's AI-provider, cloud and gRPC dependencies (52 indirect modules to 12);
  `golang.org/x/tools` moves to v0.52.0 with it.
- **Launcher fix.** A published `harnessbuild` launcher validated the
  registry before it checked its own staleness, so a registry its older
  rules reject (here, the new `package` field) failed every stale launcher.
  It now hands the run to the current sources, as it already does for stale
  bytes.

### 16.17 Additive Generation Memory and Memory-Aware Packing (P7-5c, D49)

16.15's model recorded a unit generation's whole peak against each of its
rows and sized a unit by its rows' largest record. That rested on a wrong
premise: a single-unit generation keeps every database its tests create until
it retires (REQ-357), so its memory accumulates across its rows rather than
following its largest test.

- **Consequences of the old model.** Light rows packed with a heavy one
  inherited its peak (after `p7-5c-ci03`, many rows sat at 1,792 to
  4,352 MB). Worse, rows observed in different units and repacked together
  could exceed every peak they had recorded, so a claim could fall below
  use.
- **Measured shape.** In `p7-5c-ci03` the smallest unit generation peaked at
  156 MiB (p10 161, median 255, largest 3,280). Memory above that base
  tracks the rows' reported runtime (correlation 0.77) better than test
  count (0.71) or row count (0.69).
- **Model.** A refresh takes the run's base as its smallest uncached unit
  generation's peak and divides each unit's peak above the base among its
  rows by reported duration, as runner time is divided. Estimates v3 keep
  each row's last three shares (`generations`) and the last three bases
  (`generation_base`). A unit claims three halves of the largest base plus
  its rows' largest shares, in 256 MB steps between 768 MB and 4,352 MB; a
  row without a share, or no base, gives the full claim.
- **Packing.** Units on their own generation balance two loads: work against
  the target, and shares against the generation budget (two thirds of
  4,352 MB less the base, so a claim keeps its margin). The splitter opens
  enough units for both, places items largest-first where they least raise
  the larger normalized load, and adds units until no multi-row unit
  exceeds the memory budget. Other contracts pack exactly as before.
- **Migration.** v2's per-row peaks mean something else, so the v3 file
  starts with no shares and no base; the gate's first passing run
  re-observes them, and every unit claims 4,352 MB until then.

### 16.18 Generation Count and CPU Margin (P7-5d, G66, G67)

Status: measured 2026-11-28. D50 declined by the owner the same day: eight
generations stay, because `ci` gains 9 s for 2 to 3 GB less available
memory. D51's heavy-lane measurement at ten generations lapses with it. The
spec's stale capacity rows, part of D50's recommendation, were recorded as
G73 and repaired the same day.

Diagnostic `check` pairs ran at 10 and 12 generations, alternating, with
PostgreSQL and object-store lanes raised with them by capacity override;
heavy lanes stayed at 4. One `ci` ran at 10. Eight is P7-5c's gate on the
same code (`p7-5c-check01`, `-check02`, `-ci05`). The host ledger's charged
CPU was sampled every 0.5 s during the `check` runs, and process CPU by
command during the `ci`.

| `check` | 8 | 10 | 12 |
| --- | ---: | ---: | ---: |
| Graph | 435, 439 s | 405, 406 s | 407, 407 s |
| Fixture acquisition | 75, 76 s | 91, 91 s | 96, 94 s |
| Test execution | 360, 361 s | 314, 315 s | 311, 312 s |
| PostgreSQL unit-seconds | 3,303, 3,328 | 3,550, 3,583 | 3,642, 3,650 |
| Heavy lanes saturated | 322, 313 s | 354, 375 s | 372, 372 s |
| CPU tokens saturated | 242, 230 s | 289, 288 s | 307, 308 s |
| CPU pressure mean / p90 / max | 10.0 / 22.2 / 57%, 10.1 / 23.5 / 53% | 12.8 / 22.8 / 53%, 12.6 / 22.7 / 54% | 13.5 / 20.9 / 52%, 13.6 / 22.4 / 49% |
| Lowest available memory | 22.4, 22.1 GB | 19.3, 20.5 GB | 22.7, 21.3 GB |

| `ci` | 8 (`p7-5c-ci05`) | 10 (`p7-5d-gen10-ci01`) |
| --- | ---: | ---: |
| Graph | 1,187 s | 1,178 s |
| Fixture acquisition | 249 s | 234 s |
| Saturated: browser lanes, CPU tokens | 916 s, 953 s | 983 s, 872 s |
| Waits blocked by generations | 679 (54,890 unit-s) | 440 (22,449 unit-s) |
| Waits blocked by object stores | 689 (67,715 unit-s) | 455 (31,723 unit-s) |
| CPU pressure mean / p90 / max | 5.6 / 9.4 / 53% | 5.7 / 10.8 / 54% |
| Lowest available memory | 26.0 GB | 23.4 GB |
| Units | 504 of 504 passed | 503 of 504 passed (method failure, below) |

Saturation comes from the run summary's projection, which G71 shows
slightly overstates physical holds.

#### Generation count (G66)

- **Ten generations take 30 s (7%) off `check`**, all of it in test
  execution; fixture acquisition rises 15 s. The pair repeats within 1 s.
- **Twelve gain nothing.** Heavy work of 1,538 to 1,551 unit-seconds over
  four heavy lanes is 385 to 388 s, just under the 405 s graph: heavy lanes
  and CPU tokens now bound `check`, not generations.
- **`ci` is unchanged** (1,178 against 1,187 s). Browser lanes and CPU
  tokens bound it; waits for generations and object stores halve.
- **Gate.**
  - Memory: at least 19.3 GB available (gate 8 GB); no OOM kill, disk-full
    error or peak over its claim.
  - CPU pressure: p90 and maximum unchanged; the `check` mean rises 2.7
    points because the same work runs in less time, with test execution
    shorter, not slower.
  - Failures: none from the count. The `ci`'s one failure was the
    measurement method.
- **Method failure (G72).** `harness.assurance_toolchain_pins` runs a nested
  `make source-check` in a scratch copy of the repository, and Make passed
  it the caller's relative override, `tmp/p7-5d-gen10.json`, which does not
  exist in the copy. Reproduced alone: the row fails with that override
  (`p7-5d-pins-rel`) and passes without it (`p7-5d-pins-none`). The other
  503 units passed, none cancelled or skipped.

#### CPU at higher counts (G67)

- **The ledger never overcommits.** Across 2,912 samples it never charged
  more than 19 tokens; it was full in 67% of nonidle samples.
- **Run summaries overstate CPU use (G71).** They report peak use of 27 to
  30 tokens, because the projection holds each claim from `admitted` to the
  terminal event, while the worker releases its host lease after the runner
  and fixture release, before evidence write and cache publish
  (`harnessruntime/lifecycle.go`).
- **Use against claim** (process CPU mapped to units through the execution
  index):
  - Go test units use 48% of their token, Vitest 27 to 29% of two, and
    one-token policy operations 78 to 86%.
  - Browser cohorts hold 60% of `ci`'s token-seconds (13,310 of 21,980) at
    three tokens each, but use about 1.15 cores: runner 0.15,
    `server-harness` 0.1 and renderer 0.9 (p90 1.3).
- **Uncharged CPU fits the margin.** PostgreSQL averages 1.1 cores in `ci`
  and 2.0 in `check` (p90 2.4 and 3.0, maximum 7.7 and 3.9), the object
  store 0.1 to 0.2 and the harness runtime 0.3. Only brief maxima exceed the
  5-core margin. The host CPU not attributed earlier is short-lived unit
  processes reaped by the harness (5,307 CPU-s in `ci`).
- **Conclusion.** The 25% margin holds. Tokens bind while cores sit idle
  (11.3 busy in `ci`, 13.8 in `check`) because claims exceed use, chiefly the
  browser cohorts' third token.

#### Gaps

| Gap | Problem | Areas | Severity |
| --- | --- | --- | --- |
| G71 | The run summary's resource pressure holds physical claims until the terminal event, after the host lease is released, so peak use reads above capacity and saturation is overstated | Specification, implementation, tests | Medium (fixed in `609bd21ac`, 16.20) |
| G72 | A nested Make in a scratch copy inherits the caller's capacity override, so a relative override fails `assurance_toolchain_pins` | Implementation, tests | Low (fixed in `609bd21ac`, 16.20) |
| G73 | The spec's capacity rows are stale since P4-5: no `postgres_generation` resource or `postgres_generations` row, the registry named v8 (it is v10), the snapshot and override schemas named v1 (they are v2), and sixteen PostgreSQL lanes (the default is eight) | Specification | Low (repaired 2026-11-28) |

#### Decisions

| ID | Decision | Recommendation |
| --- | --- | --- |
| D50 | Generation count | Adopt ten generations, ten PostgreSQL lanes and ten object-store lanes as registry defaults, and repair the spec's capacity rows left stale by P4-5 (the `postgres_generation` resource, registry v10, snapshot and override v2, PostgreSQL lanes). Twelve is rejected: heavy lanes and CPU tokens bound it. **Declined by the owner 2026-11-28: eight stays.** |
| D51 | CPU margin | Keep 25%. Measure next where claims exceed use: browser cohorts at two tokens (renderer and runner) with P7-5f's lanes, and heavy lanes 5 and 6 at ten generations, the next `check` bound. |

### 16.19 Browser Lanes (P7-5f, G61, G70)

Status: measured 2026-11-28. Five lanes only, at the owner's direction; six
were not run. Four lanes stay (D52). The two-token browser claim was then
measured at four and five lanes, and three tokens stay (D53).

Two diagnostic `ci` runs ran at `BROWSER_LANES=5` (`p7-5f-lanes5-ci01`,
`-ci02`). Four lanes is P7-5c's gate `ci` (`p7-5c-ci05`); only documentation
changed since. Samplers recorded host memory, CPU and I/O pressure, and each
container's CPU and block I/O.

| `ci` | 4 (`p7-5c-ci05`) | 5 (`-ci01`) | 5 (`-ci02`) |
| --- | ---: | ---: | ---: |
| Graph | 1,187 s | 1,189 s | 1,185 s |
| Last browser cohort ends | 1,185 s | 1,088 s | 1,086 s |
| Ordinary cohorts | 27 | 29 | 29 |
| Cohort runner time | 4,107 s | 4,082 s | 4,119 s |
| Same 19 cohorts, runner time median / maximum ratio | — | 1.01 / 1.11 | 1.01 / 1.12 |
| CPU token-seconds claimed (share of 19 tokens over the graph) | 21,980 (97%) | 21,847 (97%) | 21,890 (97%) |
| Browser cohorts' token-seconds, lane-seconds | 13,310, 4,437 | 13,358, 4,453 | 13,426, 4,475 |
| Saturated: CPU tokens, browser lanes | 953 s, 916 s | 796 s, 362 s | 857 s, 478 s |
| CPU pressure mean / p90 / max | 5.6 / 9.4 / 53% | 5.2 / 8.5 / 38% | 5.2 / 8.4 / 42% |
| I/O pressure (some) mean / p90 | — | 1.3 / 2.2% | 1.1 / 1.9% |
| Lowest available memory | 26.0 GB | 26.8 GB | 27.0 GB |
| Units | 504 of 504 passed | 506 of 506 passed | 506 of 506 passed |

#### Browser lanes (G61)

- **No wall gain.** The browser cohorts finish about 100 s sooner, but `ci`
  does not. A fifth lane takes CPU tokens earlier, and Go units eligible in
  the first seconds are admitted in the last ten (at 1,181 to 1,184 s).
- **CPU tokens bound `ci`.** Claims total 21,850 to 21,980 token-seconds, a
  floor of 1,150 to 1,157 s at 19 tokens, and every run holds 97% of it. No
  lane count goes below that floor while claims stay as they are.
- **Browser cohorts hold 61% of those token-seconds** at three tokens each,
  and use about 1.15 cores (16.18).
- **Gate.** Same-cohort runner time grows at most 12% (limit 15%), nothing
  fails, and at least 26.8 GB stays available. Only the wall gain fails.
  Six lanes would meet the same floor.

#### Browser temporary data (G70)

- Playwright containers write 9.8 GiB per `ci` (at most 2.1 GiB each) and
  read almost nothing. I/O pressure is about 1% of the browser phase (p90
  1.6%), under the 5% threshold. G70 closes without a change, and P7-5g with
  it (G69 closed in 16.14).

#### Lanes and the browser claim together

The lane count and the browser CPU claim bound `ci` jointly. A projection from
these runs, which assumes cohort times do not grow:

| Browser claim | Four lanes | Five lanes |
| --- | --- | --- |
| Three tokens (now) | About 1,157 s, CPU tokens | About 1,157 s, CPU tokens |
| Two tokens | About 1,110 s, browser lanes (4,450 lane-seconds) | About 920 s, CPU tokens (about 17,500 token-seconds) |

The renderer's p90 of 1.3 cores (16.18) may slow cohorts at two tokens; the
gate's 15% per-cohort limit catches that.

#### Decisions

| ID | Decision | Recommendation |
| --- | --- | --- |
| D52 | Browser lanes | Keep four. Five lanes pass the per-cohort, failure and memory limits but gain nothing, because CPU token claims bound `ci`. Six are not measured, at the owner's direction. |
| D53 | Browser CPU claim | Measure browser cohorts at two tokens (renderer and runner), at four and then five lanes, through G61's gate. Lowering the claim is the only change that moves `ci`'s CPU floor (D51). **Measured 2026-11-28 at the owner's direction: three tokens stay**; neither lane count passes the gate. |

#### Two-token browser claim (D53)

At the owner's direction the claim was measured at two tokens, in a working
tree with `browser_ordinary` and `browser_measurement_quiet` at 2 CPU
(regenerated; generated, surface, planner and `harness-contract
SUITE=contract` segments passed). One `ci` ran at four lanes and one at five;
the change was then reverted.

| `ci` | 3 tokens, 4 lanes (`p7-5c-ci05`) | 2 tokens, 4 lanes (`p7-5f-tok2-l4-ci01`) | 2 tokens, 5 lanes (`p7-5f-tok2-l5-ci01`) |
| --- | ---: | ---: | ---: |
| Graph | 1,187 s | 1,180 s | 1,173 s |
| Last browser cohort ends | 1,185 s | 1,177 s | 1,117 s |
| Cohort runner time | 4,107 s | 4,206 s | 4,318 s |
| Same cohorts, runner time median / maximum ratio | — | 0.98 / 1.11 (27) | 1.05 / 1.22 (19) |
| CPU token-seconds claimed (share of 19 tokens over the graph) | 21,980 (97%) | 18,441 (82%) | 18,720 (84%) |
| Saturated: browser lanes, CPU tokens | 916 s, 953 s | 1,018 s, 606 s | 541 s, 500 s |
| Unit-seconds blocked by PostgreSQL generations | 54,890 | 114,412 | 122,153 |
| CPU pressure mean / p90 / max | 5.6 / 9.4 / 53% | 8.0 / 16.0 / 57% | 8.5 / 18.0 / 59% |
| Lowest available memory | 26.0 GB | 24.0 GB | 22.7 GB |
| Units | 504 of 504 passed | 504 of 504 passed | 503 of 506 passed |

- **Four lanes gain 7 s.** The CPU floor falls as projected (82% of
  tokens), but browser lanes take over: 4,520 lane-seconds over four lanes,
  and the last cohort ends at 1,177 s.
- **Five lanes gain 14 s and fail the gate.** Same-cohort runner time grows
  up to 22% (limit 15%), and one row fails under the load. With CPU tokens
  freed, the next bound is PostgreSQL generations and object stores: waits
  blocked by generations double, and browser cohorts' own waits on them rise
  from 1,157 to 7,635 unit-seconds.
- **The failure is a test race the load exposed.**
  `module.workbook.browser.assessment_timeline_support_enum_filtering_prese_9700791fe7`
  (`apps/web/e2e/authoring-candidates.spec.ts:776`) reopens the support
  chooser and presses Escape 170 ms later without waiting for the candidate
  list, which an earlier step does; the Escape closes the assessment draft.
  The row passed in all 40 other retained runs (at most 6.9 s).
- **Conclusion.** `ci` sits at 1,173 to 1,189 s in every configuration
  measured: tokens, lanes and generations trade the bound among themselves.
  A material gain needs more than one of them at once, and the owner has
  declined the memory that ten generations take (D50).


### 16.20 Validation and Handoff (P7-6, done)

P7-6 validated Phase 7 under the Section 9 protocol (`CARTULARY_OUTPUT_MODE=ci`,
basic diagnostics, cache off, sequential) at `609bd21ac`, after fixing G71
and G72 at the owner's direction.

- **G71 and G72 (`609bd21ac`).**
  - **G71.** A unit's host lease now spans its admitted lifetime. The worker
    settles the work's physical state (renderer slot, browser stack) before
    evidence write, and the scheduler returns the ledger reservation in the
    step that records the terminal event, so no admission falls between
    them; a ledger release failure fails the run. Go and Node project a
    physical claim from the host grant, which follows admission only when a
    worker waited in host admission. P7-5c's `check` summary reported CPU 27
    of 19 tokens, PostgreSQL 11 of 8 and heavy lanes 5 of 4; every P7-6 peak
    is at most its capacity. Review also found a leak: a quiet unit whose
    pause failed never released its granted lease. It now does.
  - **G72.** Preparation resolves the capacity override once and no longer
    forwards it to units; plan validation rejects a plan that forwards it.
    The toolchain-pins row passes with a relative override
    (`g71-pins-override`).
  - **Proof.** Ten segments (`g71-*`): generated, catalog and surface
    checks; Go and type lint; the runtime, scheduler and planner rows; the
    G72 repro; browser fixture lifecycles; a real browser row; and
    `harness-contract SUITE=contract`. `harness-observability-check` agrees
    with the browser row's pressure. Reverting either fix fails its new test.
- **Paired `check`.** `p7-6-check01` and `-check02` passed all 1,899 rows in
  427 s and 431 s graphs (434 s and 439 s outer).
- **Paired `ci`.** `p7-6-ci01` and `-ci02` passed all 2,654 rows in 1,194 s
  and 1,190 s graphs (1,204 s and 1,199 s outer).
- **`release-check`.** `p7-6-release01` passed all 7 release rows and the
  SeaweedFS gate in a 421 s graph.
- **G63, the everyday metric** (normal cache mode, after the runs above).
  - The warm-up, `p7-6-g63-warm`, failed one unit,
    `frontend_import_boundary_check`, on a reader race (G74, below).
  - Unchanged (`p7-6-g63-unchanged`): 63 s graph, 70 s outer. 317 units hit
    the cache; the 54 uncacheable units and the unit the warm-up failed ran,
    465 unit-seconds.
  - One comment line added to `internal/modules/assessments/create_service.go`
    (`p7-6-g63-change`): 391 s graph, 396 s outer, against the 300 s
    target. 137 of 304 cacheable Go units missed, because cache keys follow
    import closures and much of the backend imports `assessments`. The
    probe was reverted.
- **G74 (`654d908f5`).** The failing unit's own check passed. Its target
  summary then read every service journal in the run through the local-file
  guard, which rejected a journal another unit's fixture was appending to.
  Journals are now read as they stood when opened: later appends are
  accepted, while truncation, replacement and identity changes still fail,
  and an incomplete trailing record is dropped as before. A new test reads
  while a separate process appends; the old read fails it every time. The
  owning row and an uncached PostgreSQL slice pass (`g74-*`). This was its
  first occurrence in any retained run; full runs were not repeated for it.
- **Section 3** is refreshed from these runs.
- **Gaps.** Phase 7's gaps are closed:
  - Changed: G56 to G60, G62, G64, G65 and G67 (16.7 to 16.16), and G71,
    G72 and G74 here.
  - Measured, defaults kept: G61 (four browser lanes, D52) and G66 (eight
    generations, D50).
  - Closed without a change: G68 and G69 (16.14) and G70 (16.19).
  - G63 is measured above; its target is not met.

| Gap | Problem | Areas | Severity |
| --- | --- | --- | --- |
| G74 | Target summaries read service journals through a guard that rejects any concurrent append, so a passing unit can fail while another unit's fixture writes | Specification, implementation, tests | Medium (fixed in `654d908f5`) |

#### Handoff

- **Where the commands stand.** `check` runs in about 430 s against its
  500 s target (about 500 s in Phase 6). `ci` runs in about 1,190 s and
  meets the 1,200 s G31 target for the first time (1,310 to 1,325 s in
  Phase 6). Run roots are 64 MB for `check` and 93 to 94 MB for `ci`, with
  4 MB and 6 MB event logs, all inside D38's targets.
- **What bounds `ci`.** Every configuration measured lands between 1,173 s
  and 1,194 s (16.19). CPU tokens, browser lanes and PostgreSQL generations
  hand the bound to one another, so a gain needs more than one raised at
  once, and the owner declined the memory that ten generations take (D50).
- **What bounds the everyday `check`.** Cache-key breadth, not capacity: a
  comment in one module re-runs 45% of the cacheable Go units. Narrower keys
  are the next lever for G35; nothing is proposed or decided yet. The 54
  uncacheable units set the 63 s floor of an unchanged run.
- **Open follow-up.** The browser test race at
  `apps/web/e2e/authoring-candidates.spec.ts:776` (16.19) is offered as a
  separate task.

## 17. Phase 8 Plan — Cache Identity, Read Disciplines and Residuals

Status: proposed 2026-11-28 at the owner's request and approved the same day
(D54, 17.5). P8-0 to P8-2 and P8-4 to P8-7 are done (17.8 to 17.14), P8-3's
confinement gate has passed (17.15), the read boundary is enforced (P8-3b,
17.16), closures come from the Go command and from declared inputs (P8-3c,
17.17), and the blanket inputs and the literal rule are gone (P8-3d, 17.18).
The owner confirmed D55 to D61 as recommended on 2026-11-28 and decided D66
and D67 on 2026-11-29 (17.19). A residuals plan for six gaps left by P8-3
(G93 to G98) was approved as recommended on 2026-11-29 (17.20): its steps
P8-10 to P8-14 run before P8-8, which remains last. P8-10 to P8-14 are done
(17.21 to 17.25), and so is P8-15, which the reads audit added (G100, 17.26).
P8-8 validated the phase and handed it off (17.27).

Phase 7 met its targets: `check` runs in about 430 s, `ci` in about 1,190 s,
and run roots are within D38. Its handoff (16.20) left four items, and the
register still carried older open rows:

- **G63.** A `check` after a one-line change in `internal/modules/assessments`
  took 391 s against a 300 s target; 137 of 304 cacheable Go units re-ran.
- **G74.** The journal read race is fixed (`654d908f5`) but only proven on
  segments.
- **The browser race** at `apps/web/e2e/authoring-candidates.spec.ts:776`
  (16.19).
- **Older open rows.** G40 (broad cache inputs), G11 and G12 (retention, Go
  build cache), two owner reviews (A18, A19) and several stale register rows.

This phase traces each item to its cause. Its intended outcome is a unit cache
whose keys are provably the files a unit can read, an everyday metric measured
the same way each time, and no open row left in the register.

### 17.1 Findings

Evidence: the retained runs `p7-6-g63-unchanged`, `-change` and `-warm`, their
`plan.json` files, and source inspection.

- **What the 391 s run re-ran.** 138 units missed (137 Go units and
  `backend_module_boundary_check`), 3,200 unit-seconds in all. 92 are
  PostgreSQL-backed (2,757 unit-seconds).
  - About 100 units (2,817 unit-seconds) start the whole application through
    `appsupport` or `httptestx`.
  - About 24 units (220 unit-seconds) import the module or an assembly package
    directly.
  - About 13 units (144 unit-seconds) reach it only through shared helper
    packages and never start the application.
- **The probe did not measure the median.** The target reads "the median
  product change". P4-3's replay (13.13) put the median product commit at 6 of
  313 units; a change to a package the application links reaches 120 to 177.
  The P7-6 probe edited such a package; this section calls that a hub-module
  change.
- **Every Go unit's key holds 1,394 files it may never read.**
  `tools/harness_cache_registry.json` (`test_rows.unit_inputs`) adds
  `contracts` (796 files), `tools/schemas` (266),
  `tools/harness/contract/generated` (270), `Makefile`, `scripts`, `configs`,
  the task surface and the test catalog to every key. The smallest Go closure
  is 1,407 files, so this blanket is nearly all of a small unit's key. It is
  why 60 of the last 150 commits invalidated every unit (G40).
- **Nothing enforces the key.** Units run unconfined
  (`harnessruntime/process_linux.go`). Run-time inputs are found by scanning
  Go string literals that look like paths
  (`harnessplan/runner_closure.go:123-165`); the blanket covers what that scan
  cannot see. Tests find the repository three ways: walking up to `go.mod`,
  `runtime.Caller`, and local helpers.
- **Two closure derivations.** Build keys use `go list -deps`
  (`artifactstore/keymemo_linux.go:323`). Unit keys use the planner's own
  import parser, under every build constraint, and take each imported
  directory with everything beneath it (`harnessplan/cache.go:215-340`). A
  change in a module's `testsupport` subpackage therefore reaches every
  importer of the module root.
- **A miss explains nothing.** The event says `record_missing`. The replay
  figures in 13.1 and 13.13 came from scratch scripts that no longer exist.
- **The application cannot be assembled in part.**
  `internal/app/server/runtime_assembly.go` wires about 70 constructors by
  hand and requires a fixed set of 13 route contributions. The 34 modules form
  cycles through port packages, and `projections` depends on 13 of them. 39 of
  215 test packages reach `internal/app/server`; their median local closure is
  343 packages against 21 overall.
- **Light helpers share packages with the application starter.** `appsupport`
  holds `StartStore`, `OpenPostgres` and `OpenObjectStore` beside
  `StartServer`. `httptestx` holds JSON and poll helpers beside the code that
  imports `server`. Tests in `internal/platform/harnessruntime`,
  `internal/modules/artifacts`, `internal/app/importassembly`,
  `recovery/operatortest` and `projections/internal/runtime` link the whole
  application for one small helper.
- **G74's root.** A target summary reads every service journal in the run,
  three times (`target-summary.mjs`: lifecycle, fixture and janitorial
  passes), and filters by target afterwards. `frontend_import_boundary_check`
  uses no service and still read them all. Journals are named by producer
  process only (`suiteservices/diagnostics.go:326`).
- **The same class, unproven.** `readLocalFile` rejects a replaced file unless
  a caller passes `allowReplacement`; 4 call sites do, across 36 calling
  files. `service-lease.json` and the session descriptor are replaced by
  rename under a lock their readers do not take. REQ-289 already permits a
  reader to see the old or new snapshot.
- **Browser race.** `activateCandidateIdentities(candidates, [])` reads the
  checked boxes with `evaluateAll`, which does not wait
  (`e2e/support/workbook/references.ts:106`). On an unloaded list it unchecks
  nothing, focus stays on the "Choose support" button, and Escape reaches the
  draft instead of the chooser's `fieldset`
  (`AssessmentDiscovery.tsx:149-159`). So with the chooser open and focus on
  its trigger, Escape closes the whole assessment draft. That is a product
  question as well as a test fault. Line 514 has the same unguarded read.
- **Retention.** No prune command exists. `.cartulary/test-results` holds
  1,870 runs and 45 GB six days after the last `distclean`.
- **Stale rows.** G18 is fixed on `main` (`181413312`), the G22 regression is
  fixed (`259ade0ca`), G9 stage 2 is G56, and G26 was decided against. The
  register stops at G55; G56 to G74 live only in Section 16. Cache policy is
  stated in four places in the spec (REQ-807, REQ-060, 10.8 and the 2026-11-23
  planner amendment).

### 17.2 Gaps

| ID | Gap | Areas | Step | Priority |
| --- | --- | --- | --- | --- |
| G40 | Unit keys hold a 1,394-file blanket and a string-literal heuristic; no mechanism stops a unit reading an undeclared file | Specification, implementation, machine inputs, tests | P8-3 | High |
| G76 | Unit closures come from a second, over-approximate derivation (own parser, whole directory trees) | Specification, implementation, tests | P8-3 | High |
| G75 | No way to see what a change invalidates or why a unit missed | Implementation, schemas, task surface, specification, tests | P8-1 | High |
| G63 | The everyday target is unmet, and its probe does not measure what the target names | Measurement, documentation | P8-1, P8-8 | High |
| G77 | Light test helpers share packages with the application starter, so tests that never start the application link all of it | Implementation, tests, machine inputs | P8-2 | Medium |
| G78 | A hub-module change re-runs every unit that starts the application | Decision, documentation | P8-8 | Medium (decision) |
| G79 | A target summary depends on every journal in the run, read three times | Specification, implementation, schemas, tests | P8-4 | Medium |
| G80 | The strict read is the default for files that writers replace, against REQ-289 | Specification, implementation, tests | P8-4 | Medium |
| G74 | Fix not yet exercised by full runs | Tests | P8-8 | Low |
| G81 | Chooser test reads an unloaded list; Escape on the chooser's trigger closes the draft | Tests, product, possibly design | P8-5 | Medium |
| G11 | Retained results grow without a budget | Specification, task surface, implementation, tests | P8-6 | Medium |
| G12 | Go build cache has no maintenance command | Measurement, implementation, specification | P8-6 | Low |
| G82 | 16 analysis units re-run in every `check`, part of the 63 s floor | Measurement, machine inputs, specification | P8-7 | Low |
| G83 | Register, ledger and status text have drifted; cache policy has four homes in the spec | Documentation, specification | P8-0 | Medium |
| G84 | 31 assurance operations strip three environment names for the tests they run | Tests, machine inputs | P8-7 | Low |

#### G40 Unit keys are broad and unenforced

- **Remediation.** One closure object describes a unit's repository inputs,
  and both the key and a kernel-enforced read boundary are derived from it.
  - Packages declare the repository files they read at run time with a source
    directive beside the reading code. The planner collects directives through
    the import closure, so a helper package's inputs reach every unit that
    uses it without repetition.
  - Each unit with a narrow content-addressed key runs inside a Landlock
    domain that allows reads inside the checkout only for the files in its
    closure and the registered output and cache roots. Reads outside the
    checkout are unchanged. The host kernel reports Landlock ABI 3.
  - A unit that cannot run confined (rows that create mount namespaces, such
    as the renderer sandbox rows) is listed in the catalog and takes the
    registered broad closure, which REQ-807 already requires when dependency
    knowledge is incomplete.
  - The blanket (`unit_inputs.paths` and `prefixes`) and the string-literal
    scan are deleted. Tests find repository files through one helper.
- **Areas.** Specification (REQ-807, the planner amendment, the Section 14
  reference profile), `harnessplan`, `harnessruntime`,
  `tools/harness_cache_registry.json`, the test catalog's execution contexts,
  test support, tests.
- **Rationale.** A key is exact only if the unit cannot read what the key
  leaves out. Today that is asserted by a heuristic and paid for with a
  blanket. Unit environments are already default-deny (P5-4b); this applies
  the same rule to files.
- **Long-term benefit.** Tooling, catalog and contract commits stop
  invalidating product rows. An undeclared read fails at the read, naming the
  path, instead of producing a stale pass later.
- **Compatibility and migration.** Cache registry v5 and a plan schema bump,
  as a cutover; every existing cache record misses once. Tests that read
  undeclared files fail until they declare them, so the burn-down runs by
  owner slice before the blanket is removed. Landlock becomes a prerequisite
  of the reference profile, checked at readiness.
- **Risk if unresolved.** Two in five commits keep costing a full `check`. A
  computed path the scan cannot see can already yield a stale pass.
- **Validation.**
  - A test that reads an undeclared repository file fails with a diagnostic
    naming the path; changing a declared input misses; changing an undeclared
    file hits.
  - `cache-impact` over the last 150 change-sets: those that invalidate every
    unit fall from 60 to at most 10.
  - A paired `check` passes with every eligible unit confined; launch overhead
    is at most 50 ms a unit.

#### G76 One closure derivation

- **Remediation.** Unit closures use the Go toolchain's package graph, through
  the memoized resolver that build keys already use
  (`artifactstore/keymemo_linux.go`). An imported package contributes its
  compiled files and embeds; a selected package contributes its directory,
  tests and test data. The planner's import parser and the whole-tree rule go.
- **Areas.** `harnessplan/cache.go`, `binary_inputs.go`, specification
  (planner amendment), tests.
- **Rationale.** The confinement allow-list must equal what the toolchain
  reads, and only the toolchain knows that exactly. Two derivations can
  disagree.
- **Long-term benefit.** A change in a module's test-support subpackage
  reaches only its importers. Build-constraint and embed handling follow the
  toolchain as it changes.
- **Compatibility and migration.** Rides G40's cutover. No row changes.
- **Risk if unresolved.** Keys stay wider than the code they describe, and the
  allow-list cannot be exact.
- **Validation.** For every Go unit, the closure equals the file set `go list
  -deps -test` reports plus declared inputs; the cached one-row slice stays at
  or under 0.8 s; `cache-impact` records the narrowing separately from G40's.

#### G75 No cache-impact instrument or miss attribution

- **Remediation.**
  - A read-only public command, `make cache-impact`, reports the units a
    change-set invalidates and their observed unit-seconds. It takes the
    working tree's changes, a path list, or a commit range. A range is
    replayed as change-sets against the current plan, so old schemas are never
    parsed.
  - `explain-run DETAIL=cache` compares a run's retained plan with an earlier
    run's and names, for each miss, its cause and up to eight changed paths.
    As first proposed, the plan would have recorded a digest for each key
    component and the cache each unit's last digests, with new fields on the
    miss event. The owner chose the comparison instead (D62): both run roots
    already hold every unit's closure, so it needs no event-schema cutover and
    no new cache state.
- **Areas.** `harnessplan/cache.go`, `harnessruntime/cache_linux.go`,
  `tools/harness/diagnostics/explain-run-cli.mjs`, plan and unit-event
  schemas, task surface owner, specification command tables, tests.
- **Rationale.** Each cache conclusion so far cost a 400 s probe or a
  throwaway script. The steps below need their effect measured before and
  after.
- **Long-term benefit.** Key breadth becomes a measured property with a
  regression check. A developer can see what a change will re-run before
  running it.
- **Compatibility and migration.** Additive command; schema bumps cut over.
- **Risk if unresolved.** Later key changes are judged by anecdote, and
  breadth regresses unnoticed, as it did before G36.
- **Validation.** The P7-6 change-set reports the same 138 units and about
  3,200 unit-seconds; a re-run probe shows the changed path on each miss; the
  command writes nothing in the checkout.

#### G63 The everyday metric

- **Remediation.** Define the metric in Section 3 as two things measured the
  same way each phase:
  - from `cache-impact` over the last 150 change-sets: the share that
    invalidates every unit, and the median and 90th-percentile invalidated
    unit-seconds of product change-sets;
  - four probes in normal cache mode at phase end: unchanged, a leaf-module
    change, a hub-module change and a tooling-only change.
- **Areas.** Measurement; tracker Section 3.
- **Rationale.** Product changes are bimodal, so one probe cannot stand for
  them, and the P7-6 probe measured the heavy mode.
- **Long-term benefit.** The target can be met or missed for a stated reason.
- **Compatibility and migration.** None.
- **Risk if unresolved.** The target stays unmet on paper whatever is fixed.
- **Validation.** Section 3 carries the distribution and the four probes, each
  with its run ID.

#### G77 Light helpers share packages with the application starter

- **Remediation.** Split by what a helper needs.
  - `httptestx` keeps request, response and poll helpers and a server handle
    that holds no `*server.Runtime`; the code that starts a server moves to
    `appsupport`, which owns application test composition
    (`internal/testutil/OWNERSHIP.md`).
  - Store and platform helpers (`StartStore`, `OpenPostgres`,
    `OpenObjectStore`, `QueryCount`, `MustUUID`) move to a package that does
    not import the application. Owner constructors in `appsupport/workbook.go`
    move beside the assembly package they construct.
  - `tools/backend_module_boundaries.json` gains an allowlist for importers of
    `internal/app/server` and forbids `internal/platform/**` from reaching
    `appsupport`.
- **Areas.** `internal/testutil/appsupport`, `internal/testutil/httptestx`,
  their callers, the boundary rules, tests.
- **Rationale.** A platform package's tests should not depend on every product
  module. This is a cohesion fix that also narrows keys exactly.
- **Long-term benefit.** The units that never start the application (about 13,
  144 unit-seconds on the P7-6 change-set) leave the set a hub-module change
  re-runs; their test binaries stop linking the application; the rule keeps it
  so. The gain is small in seconds; the reason to do it is the layering.
- **Compatibility and migration.** Import paths change for test code only. No
  product code or row changes.
- **Risk if unresolved.** The coupling grows with each new helper, and
  unrelated tests keep re-running.
- **Validation.** `go list -deps -test` shows the named packages no longer
  reach `internal/app/server`; `cache-impact` on the P7-6 change-set shows the
  drop; `backend_module_boundary_check` fails on a seeded violation.

#### G78 Hub-module changes

- **Remediation.** Accept, and state the target per class: a leaf-module
  change and the median change-set at or under 300 s; a hub-module change at
  or under a full `check`. No key change is proposed. P8-2 removes only the
  units that never start the application, so the hub probe should stay near
  380 s.
- **Areas.** Decision (D55); tracker Section 3 and rejected alternatives.
- **Rationale.** About 100 units start the complete application, so any linked
  module can change their result, and an exact key must re-run them. Narrowing
  them would need the application assembled from module descriptors, and the
  module graph is cyclic with hubs of 13 to 17 dependents, so even that would
  narrow little.
- **Long-term benefit.** The target reflects what exact keys can deliver, and
  effort goes where it pays (G40).
- **Compatibility and migration.** None.
- **Risk if unresolved.** Pressure to weaken keys or to restructure the
  product for cache reasons alone.
- **Validation.** The four probes of G63 recorded against the per-class
  targets.

#### G79 Target summaries depend on every journal

- **Remediation.** Journals are written under their target
  (`journals/<target>/<producer>.ndjson`, journal event schema v3). A summary
  reads only its own target's journals, once, feeding the three reducers from
  one pass. A unit with no service dependency reads none.
- **Areas.** REQ-411 and the artifact table; `suiteservices/diagnostics.go`;
  `journal-reader.mjs`, `timing.mjs`, `fixture-reporting.mjs`,
  `target-summary.mjs`; schema; tests.
- **Rationale.** A unit's verdict should depend only on its own evidence. G74
  fixed the read; the dependency is still there.
- **Long-term benefit.** Another unit's journal can no longer fail an
  unrelated unit, and summary cost stops growing with the run.
- **Compatibility and migration.** Schema cutover; journals are kept only
  through suite finalization, so no retained run is affected.
- **Risk if unresolved.** The next malformed or replaced journal fails
  whichever unit summarizes at that moment.
- **Validation.** A summary for one target passes while another target's
  journal is corrupt; the `output_accounting` row and an uncached PostgreSQL
  slice pass; G74's regression test still passes.

#### G80 Read discipline follows write discipline

- **Remediation.** REQ-289 names three disciplines: immutable evidence
  (strict), replaced snapshot (old or new), and append-only stream (prefix).
  The artifact table states each artifact's discipline.
  `secure-local-files.mjs` exports one reader for each, with no default and no
  option flag, and each of the 36 calling files picks the one its artifact
  declares. The service lease and session descriptor readers become snapshot
  reads.
- **Areas.** REQ-289, REQ-281, REQ-411, artifact table;
  `tools/harness/runtime/secure-local-files.mjs` and callers; tests.
- **Rationale.** G74 was a strict read on a file that was never immutable. The
  choice should come from the artifact, not from each caller's guess.
- **Long-term benefit.** A new reader cannot pick the wrong guard by omission.
- **Compatibility and migration.** Internal API change, one step. No schema
  change.
- **Risk if unresolved.** A lease rewrite during a browser unit's read fails
  it the way G74 did.
- **Validation.** A test reads each replaced artifact while a second process
  replaces it by rename, 100 times, and passes; truncation and identity change
  still fail; no caller of the removed function remains.

#### G74 Full-run validation

- **Remediation.** No further change. Its full-run proof is P8-8's paired
  `check` and `ci`, which run after G79 and G80.
- **Areas.** Tests.
- **Rationale.** A separate full run for it would repeat P8-8.
- **Long-term benefit, compatibility.** None beyond G79 and G80.
- **Risk if unresolved.** Low: one occurrence in all retained runs, and the
  regression test fails against the old read every time.
- **Validation.** P8-8's four runs pass with no `changed local file` failure.

#### G81 Chooser race

- **Remediation.**
  - **Test.** The candidate selection exposes its loading state (`aria-busy`),
    and `activateCandidateIdentities` waits for it before reading, so no
    caller can forget. Audit `apps/web/e2e` for other snapshot reads
    (`evaluateAll`, `count`, `all`) with no web-first assertion before them;
    line 514 is one.
  - **Product.** Decide with the Workbook owner whether Escape on the trigger
    of an open chooser should close the chooser, not the draft (D58). If so,
    the open chooser owns Escape for its trigger as well, with a component
    test.
- **Areas.** `apps/web/e2e/support/workbook/references.ts`, the two spec
  lines, `AssessmentDiscovery.tsx` and the candidate selection component;
  `docs/design.md` if the dismissal rule needs stating.
- **Rationale.** The helper is where every caller's wait belongs. The race
  also showed that a quick Escape can discard a draft.
- **Long-term benefit.** One class of load-dependent browser failure is closed
  at its source.
- **Compatibility and migration.** Test helper behaviour only, unless D58
  changes the product.
- **Risk if unresolved.** The row fails again under load, and a keyboard user
  can lose a draft.
- **Validation.** The row passes `make test-stress` with `REPEAT=10` under its
  declared load; the browser group passes once; the component test covers
  Escape on the trigger.

#### G11 Retained results

- **Remediation.** As Section 5 proposed: a public prune command with an
  authored policy (age, total size, a minimum of recent runs per target),
  pinned roots protected, dry run by default, never automatic. A run records
  its size at publication, so the over-budget notice at run end costs no tree
  walk.
- **Areas.** Specification Section 13 (REQ-501 stays as it is), task surface,
  implementation, tests.
- **Rationale, benefit.** Evidence needs a lifecycle; all-or-nothing `make
  clean` pushes people to keep everything.
- **Compatibility and migration.** Additive. D4's one-time cleanup runs
  through the command.
- **Risk if unresolved.** 45 GB in six days.
- **Validation.** On a synthetic tree the dry run lists exactly the expected
  roots; pinned and referenced roots survive; the command refuses a root it
  cannot prove it owns.

#### G12 Go build cache

- **Remediation.** Measure bytes written per invocation and per build variant
  first. Then add an age-based trim command under the readiness-cache owner,
  separate from `make clean`.
- **Areas.** Measurement, implementation, specification Section 13.
- **Rationale.** Go trims only entries unused for five days; the right age
  here is a measured choice.
- **Compatibility and migration.** Additive.
- **Risk if unresolved.** Disk pressure on smaller hosts.
- **Validation.** Bytes per variant recorded; the cache stays under the chosen
  size across a week.

#### G82 Analysis units in the floor

- **Remediation.** Measure the unchanged run's 465 unit-seconds by reason.
  Where a verdict is a pure function of keyed inputs (format, vet,
  staticcheck, typecheck, shell and script lint), declare the verdict as the
  unit's reusable output. Generated-drift verdicts, vulnerability scans and
  builds stay as the spec has them. Adopt only if the unchanged probe gains at
  least 15 s.
- **Areas.** Measurement, `tools/harness_work_graph_owner.json`, specification
  cache policy.
- **Rationale.** Every everyday `check` pays the floor.
- **Compatibility and migration.** None for rows.
- **Risk if unresolved.** A fixed cost of about a minute.
- **Validation.** The unchanged probe, before and after.

#### G83 Register, ledger and spec drift

- **Remediation.** Bring G56 to G74 into the Section 4 register; correct G9,
  G18, G22 and G26; settle the "drafted, uncommitted" ledger rows against
  `main`; record whether `p7-5f-tok2-l5-ci01` exercised G38; replace the
  stacked status paragraph with a current one. In the spec, give unit cache
  identity one owner section and make the other three places refer to it, with
  no change of meaning.
- **Areas.** Tracker; `docs/testing-harness-nlspec.md`.
- **Rationale.** P8-3 amends cache identity; amending four copies invites the
  drift G73 repaired.
- **Compatibility and migration.** None.
- **Risk if unresolved.** The next reader acts on a stale row.
- **Validation.** `make lint-markdown`; no generated artifact changes.

#### G84 Environment strips in assurance operations

- **Remediation.** The tests that nest `make` clear `CARTULARY_TEST_TARGET`,
  `VERBOSE` and `CI_VERBOSE` themselves; the 31 operations lose their `env -u`
  prefix.
- **Areas.** Tests, `tools/harness_work_graph_owner.json`.
- **Rationale.** Isolation belongs to the test that needs it (15.7).
- **Compatibility and migration.** None.
- **Risk if unresolved.** Low; a recipe-level strip is easy to copy wrongly.
- **Validation.** The affected rows pass through `harness-contract`; the
  registry check shows no operation strips the names.

### 17.3 Workstreams

| Step | Work | Depends on | Exit |
| --- | --- | --- | --- |
| P8-0 | Record this plan as tracker Section 17; G83 register and ledger repair; consolidate cache identity in the spec; draft the REQ-289 disciplines | Approval | `lint-markdown` passes; no generated change |
| P8-1 | G75 instrument; G63 definition; baseline distribution | P8-0 | G75 validation; baseline in Section 3 |
| P8-2 | G77 helper split and boundary rule | P8-1 | G77 validation on segments |
| P8-4 | G79 and G80: journals by target, three read disciplines | P8-0 | G79 and G80 validation on segments, including browser fixture rows |
| P8-5 | G81 test fix; D58 product decision and fix | — | G81 validation |
| P8-6 | G11 command and policy; G12 measurement, then command | D59 | G11 validation; G12 figures recorded. **Confirmed by the owner 2026-11-28** |
| P8-7 | G82 measurement and decision; G84 | P8-1 | Each gap's validation |
| P8-3 | G40 and G76: (a) confinement spike and gate (done, 17.15), (b) the boundary enforced with today's keys and its burn-down by suite (done, 17.16), (c) one closure derivation and declared inputs (done, 17.17), (d) blanket and literal scan deleted (done, 17.18). Enforcement moved ahead of the derivation on 2026-11-28: it needs no new key and finds the undeclared reads the later steps must declare | P8-1, P8-2 | G40 and G76 validation; one `check` |
| P8-9 | Record the residuals plan (17.20); register G94 to G98 | Approval | `lint-markdown` passes |
| P8-10 | G96: the OpenAPI tooling moves beside its tools; no reads directive in product packages (done, 17.21) | P8-9 | G96 validation |
| P8-11 | G93: the Go and JavaScript row runners take their rows from the plan; no closure holds a catalog file (done, 17.22) | P8-9 | G93 validation; `frontend-unit` in cold mode |
| P8-12 | G95 and G98: object-store startup means first contact; diagnostic v2; fixture failures keep their class (done, 17.23) | P8-9 | Their validation; a stress run of the lifecycle row |
| P8-13 | G94: one Go package provider for build keys, binary inputs and unit closures (done, 17.24) | P8-11 | The equality gate, then G94 validation |
| P8-14 | G97: closure provenance, the read audit and the one-time review (done, 17.25) | P8-10, P8-11 | G97 validation; one `check` |
| P8-15 | G100: the facades that put two harness registries in every Vitest key (done, 17.26) | P8-14 | A planner test on the real repository; the Vitest units |
| P8-8 | Validation and handoff: paired `check`, the four probes, paired `ci`, `release-check` once, Section 3, D55 recorded (done, 17.27) | All | Section 9 protocol passes; handoff written |

- **Order.** P8-0 and P8-1 first, because every later step is measured with
  the instrument. P8-2, P8-4, P8-5, P8-6 and P8-7 are independent components
  and can proceed in any order. P8-3 is the last code step: it changes every
  key, and running it after P8-2 avoids declaring inputs on helpers that are
  about to move.
- **P8-3a gate.** The spike confines four real units (a PostgreSQL and
  object-store Go unit, a Vitest unit, a process test that launches product
  binaries, a renderer sandbox row) and must show: the Go toolchain, Node,
  Docker client and product binaries work inside the domain; the exempt set is
  known and small; overhead is at most 50 ms a unit. If it fails, P8-3 stops
  after G76 and the blanket stays, since narrowing without enforcement is not
  proposed.
- **Risks by step.**
  - **P8-1.** Replayed change-sets name paths that no longer exist.
    Mitigation: report them separately instead of dropping them.
  - **P8-2.** A moved helper changes a test's behaviour. Mitigation: moves
    only, no logic change; each owner slice re-run.
  - **P8-3.** A read the boundary does not mediate (file metadata, a container
    bind mount) hides a dependency. Mitigation: state the residual in the
    spec; service inputs stay keyed through the seed template and service
    paths. A long burn-down. Mitigation: owner slices, with the blanket
    removed only when a slice is clean.
  - **P8-4.** A reader given the wrong discipline. Mitigation: the artifact
    table decides, and the concurrent-writer test covers each replaced
    artifact.
  - **P8-5.** The product decision widens scope. Mitigation: the test fix
    lands first and does not wait for D58.
  - **P8-6.** Deleting evidence someone needs. Mitigation: dry run by default,
    pins, refusal of unowned roots.

- **Critical files.**
  - **Cache identity.** `internal/testutil/harnessplan/cache.go`,
    `runner_closure.go`, `binary_inputs.go`, `compile.go`;
    `internal/testutil/harnessruntime/cache_linux.go`, `process_linux.go`,
    `gorows.go`; `internal/testutil/artifactstore/keymemo_linux.go` (resolver
    to reuse); `tools/harness_cache_registry.json`;
    `tools/harness_work_graph_owner.json`;
    `tools/harness/diagnostics/explain-run-cli.mjs`;
    `tools/task_surface_owner.json`.
  - **Repository-root helpers to fold into one.**
    `internal/platform/harnessruntime/runevidence/runevidence.go`
    (`RepositoryRoot`), `internal/testutil/suiteservices/env.go`
    (`FindRepoRoot`), `internal/testutil/fixtures`,
    `internal/testutil/golden`.
  - **Composition.**
    `internal/testutil/appsupport/{runtime,store,scenario_fixtures,platform_settings,workbook}.go`;
    `internal/testutil/httptestx/`; `tools/backend_module_boundaries.json`;
    `internal/testutil/OWNERSHIP.md`.
  - **Reads and journals.** `tools/harness/runtime/secure-local-files.mjs`;
    `tools/harness/services/{journal-reader,local-session}.mjs`;
    `tools/harness/browser/browser-session-evidence.mjs`;
    `tools/harness/output/test-output/timing.mjs`;
    `tools/harness/diagnostics/fixture-reporting.mjs`; `target-summary.mjs`;
    `internal/testutil/suiteservices/diagnostics.go`.
  - **Browser.** `apps/web/e2e/support/workbook/references.ts`;
    `apps/web/e2e/authoring-candidates.spec.ts` (lines 514 and 776);
    `apps/web/src/workbook/features/assessments/AssessmentDiscovery.tsx`.
  - **Documents.** `docs/testing-harness-nlspec.md`;
    `docs/handoffs/test-efficiency-refactor-tracker.md`.

Generated outputs and `go.sum` are regenerated through Make, never edited by
hand.

### 17.4 Validation Protocol

Section 9 applies, with the owner's standing directions.

- **Each step.** Rows found with `make task-guide OWNER=<owner>` and run with
  `make test-slice`, in the exact configuration of the full runs.
  Authored-input changes: `make generate`, then `make source-check
  CHECK=generated`, and `CHECK=schema` for schema or structured-input changes.
  Go and script changes: the matching `make lint CHECK=...` (`CHECK=shell` for
  any `.sh`). Harness mechanics: `make harness-contract SUITE=contract`.
  Tracker and spec text: `make lint-markdown`.
- **Full runs.** One `check` after P8-3; nothing else before P8-8. P8-8 runs
  the paired `check` (cache off, basic diagnostics), then the four probes in
  normal cache mode, then the paired `ci` and one `release-check`. The `ci`
  pair is needed because P8-4 changes files browser cohorts read, and
  `release-check` because the SeaweedFS gate consumes unit keys (G54). Both
  run only after every affected row has passed alone.
- **Recording.** Run IDs, walls and deltas go to Section 11.

### 17.5 Decisions

| ID | Decision | Recommendation |
| --- | --- | --- |
| D54 | Phase 8 scope and order | Approve. **Approved by the owner 2026-11-28** |
| D55 | Everyday metric and hub-module changes (G63, G78) | Define the metric as the change-set distribution plus four probes; accept that a hub-module change costs up to a full `check`. **Confirmed by the owner 2026-11-28** |
| D56 | Enforcement (G40) | A Landlock read boundary for every narrow-keyed unit, required by the reference profile; exempt rows take the broad closure; adopted only through the P8-3a gate. **Confirmed by the owner 2026-11-28; the gate passed (17.15)** |
| D57 | Where run-time inputs are declared (G40) | A source directive beside the reading code, collected through imports; not per-row catalog entries, which would repeat a helper's inputs in every row that uses it. **Confirmed by the owner 2026-11-28; built in P8-3c (17.17)** |
| D58 | Escape on an open chooser's trigger (G81) | The chooser closes and the draft stays; Workbook owner decides. **Confirmed by the owner 2026-11-28** |
| D59 | Retention defaults (G11; restates D2 and D4) | Age 14 days, 30 GB, five newest per target, evidence-roots pinned; one-time cleanup through the command |
| D60 | A18 and A19 owner reviews | Adopt A18 (`wal_compression=lz4`), in every run since 2026-11-23; keep A19's redacted names unless the owner prefers digests. **Confirmed by the owner 2026-11-28** |
| D61 | Analysis verdict reuse (G82) | Decide on P8-7's measurement; adopt at 15 s or more. **Confirmed by the owner 2026-11-28** |
| D62 | How a cache miss is explained (G75) | Compare two retained plans, not new event fields and cache state. **Decided by the owner 2026-11-28** (17.9) |
| D63 | Scope of the helper split (G77) | The full split, not only the misplaced callers. **Decided by the owner 2026-11-28** (17.10) |
| D64 | Go build cache (G12) | Close without a trim command: the cache is 27.8 GiB, all of it used within two days, Go trims entries unused for five days, and a harness command that deletes it would need TH-HARNESS-REQ-501 amended. **Decided by the owner 2026-11-28** |
| D65 | Where a pin lives (G11) | A local pin list beside the results root, plus roots named by an evidence-roots file. **Decided by the owner 2026-11-28** (17.14) |
| D67 | What stays beside the directive (17.17) | Keep a row's `fixture_input_roots` for a fixture corpus that one row reads and its package's other rows do not: a directive is per package, so moving those roots into code would widen the other rows' keys. Fold the ways tests find the repository into one helper. **Decided by the owner 2026-11-29**: the fixture roots stay, and the helpers are folded, against the recommendation to leave them (17.19) |
| D66 | Scope of the boundary and the key of a row outside a narrow closure (G40, G92; 17.16) | Every cache-eligible unit stays confined, not only narrow-keyed ones. The three renderer-sandbox rows, which cannot be confined, keep a narrow key over their Go closure and declared renderer inputs as a registered exception; the eight process-inspection rows stay on the whole source snapshot. **Decided by the owner 2026-11-29** (17.19) |
| D68 | Scope and order of the residuals (17.20) | All six gaps before P8-8, in the order P8-10 to P8-14. G94 is the one to defer if P8-8 is wanted sooner. **Approved by the owner with the plan, 2026-11-29** |
| D69 | How a row runner gets its rows (G93) | The runtime hands the runner its unit's bindings in memory at launch; the runner does not read the plan file or the catalog. **Approved with the plan, 2026-11-29; done in P8-11 (17.22)**: the bindings are the runner's standard input, from an anonymous in-memory file |
| D70 | One Go package provider (G94) | A shared package that takes a small source view: the planner passes its snapshot, the artifact store a view over the working tree. Not a second snapshot in the store. **Approved with the plan, 2026-11-29; done in P8-13 (17.24)**: the provider also answers `go env`, and each view keeps its own answers, because an answer checked under one view cannot be trusted under the other |
| D71 | When an owned object-store container has started (G95) | At first contact, with the existing two startup attempts replacing a container that never accepts a connection. The 120 s window and its no-replacement rule are unchanged. The alternative is evidence only. **Approved with the plan, 2026-11-29; done in P8-12 (17.23)**: contact is the first connection the readiness client obtains under the fixture's TLS identity, the bound is 30 s an attempt, and a startup that ends without contact stays `infra/service_readiness_timeout` |
| D72 | Where the OpenAPI tooling lives (G96) | Beside its tools, and no reads directive in product packages. **Approved with the plan, 2026-11-29** |
| D73 | How directives are audited (G97) | By suppressing a directive and running the affected units inside the boundary; a redundant directive is reported, not gated, at first. Not a file-open tracer. **Approved with the plan, 2026-11-29; done in P8-14 (17.25)**: one audit run leaves every selected path out at once, and a finding fails nothing |
| D74 | Failure class of a fixture failure in a harness self-test (G98) | The fixture's class and reason. **Approved with the plan, 2026-11-29; done in P8-12 (17.23)** for the infrastructure and interruption reasons, through test-failure envelope v5; any other acquisition failure is `harness/fixture_error`, as for every setup source |

### 17.6 Specification Amendments

| ID | Clause | Change | Gap |
| --- | --- | --- | --- |
| A29 | REQ-807 with AC-187 to AC-190; REQ-060; 10.8; planner amendment | One owner section for unit cache identity; closures from the Go command's package answers; reads directives; Vitest closures follow imports; the blanket and literal scan removed; registry v5 (adopted, 17.8, 17.17, 17.18) | G40, G76, G83 |
| A30 | TH-HARNESS-REQ-876 (new) with AC-184 to AC-186; REQ-807; REQ-060; Section 14 table | Every cache-eligible unit runs inside a Landlock read boundary in every cache mode; row exceptions with three reasons, each deciding the key and the confinement of its unit; unkeyed reads; cache registry v5; Landlock ABI 2 is a host prerequisite; residuals stated (adopted, 17.16, 17.19) | G40 |
| A31 | Command, input and schema tables; Section 7.4; REQ-838; REQ-875 (new) | `cache-impact`; `explain-run DETAIL=cache` with `COMPARE_RESULTS_DIR`; two report schemas (adopted, 17.9) | G75 |
| A32 | REQ-289; REQ-411; artifact and schema tables | Three read disciplines with a table of the replaced and appended artifacts under REQ-289; journals by target, journal event schema v3 (adopted, 17.11) | G79, G80 |
| A33 | Section 13.4.1, TH-HARNESS-REQ-508 (new); command, input and schema tables | Retention policy and prune command with a local pin list (adopted, 17.14). No Go cache command; TH-HARNESS-REQ-501 is unchanged | G11, G12 |
| A34 | Cache policy | Not adopted (D61, 17.13) | G82 |
| A35 | TH-HARNESS-REQ-872; REQ-807; the selector clause of Section 10; graph and plan schema tables; AC-171, AC-185 | The Go and JavaScript row runners take their rows from the plan (graph and plan v11); no closure holds a catalog file; planning-validated paths and the row runner's private selector recheck are gone (adopted, 17.22) | G93 |
| A36 | The artifact store's key clause; REQ-807; TH-HARNESS-AC-191 | One package provider for build keys, runtime-binary inputs and unit closures; one rule for the Go command's kept answers, which replaces the store's key memo and the planner's own (adopted, 17.24) | G94 |
| A37 | The object-store readiness clause of Section 11.4; TH-HARNESS-REQ-414; the timing and retry tables; the test-failure envelope clause of Section 9; schema tables | Owned startup completes at first contact, bounded at 30 s an attempt; a lane that failed before publication gets no graceful stop; readiness diagnostic v2; test-failure envelope v5 with the fixture broker as a setup source (adopted, 17.23) | G95, G98 |
| A38 | REQ-807; TH-HARNESS-REQ-875; TH-HARNESS-REQ-877 (new); command and schema tables; TH-HARNESS-AC-192 | Where a reads directive may sit (adopted in REQ-807, 17.21); one origin for every closure member, recorded in plan v12 and reported by `cache-impact` v2 and the cache explanation v2; the reads audit (adopted, 17.25) | G96, G97 |
| A39 | REQ-807; TH-HARNESS-REQ-876; TH-HARNESS-AC-185 | Workspace code and the row runners import the module they use, not a facade that re-exports others (adopted, 17.26); a command a confined unit runs does not ask Git for the checkout's state (adopted, 17.27) | G100, G101 |
| A40 | Go work-graph planner amendment; command input table; TH-HARNESS-AC-193 | The work-graph owner (v15) declares derived selections in `aggregate_differences`: the reusable rows and operations one aggregate runs that a lower one does not, taken from the two compiled graphs; `test-slice SUITE=beyond-check` is the difference of `ci` and `check`, and a change to closures, the boundary or unit launch must pass it (adopted, 18.9) | G102 |
| A41 | TH-HARNESS-REQ-876; `test-slice` input rows and constraint; run manifest v4; TH-HARNESS-AC-194 | A failed confined unit that names no refused file gets a `[READ-BOUNDARY-HINT]` line, which `explain-run` repeats; `test-slice READ_BOUNDARY=off` runs exact rows or one operation outside the boundary, with no cache, marked `read_boundary=off` in manifest v4 and refused as evidence; `test-slice OPERATION=` selects one reusable operation (adopted, 18.10) | G103 |
| A42 | Section 3.3 Go environment; store build clause; unit environment clause; TH-HARNESS-REQ-876; TH-HARNESS-AC-195 | The pinned `GOFLAGS` are `-buildvcs=false`; the planner sets them in the command environment of every unit that runs a command; a tool that sets `GOFLAGS` extends them; a command under the pinned environment does not repeat the flag; tools that compose their own Go environment are outside the rule (adopted, 18.11) | G104 |
| A44 | TH-HARNESS-REQ-878 (new); run summary artifact row; TH-HARNESS-AC-196 | A service startup that needed more than one attempt is counted in an optional `service_startups` section of the run summary, announced in one `[SERVICE-STARTUP]` line after the status line and listed by `explain-run`; the section gates nothing (adopted, 18.12) | G99 |
| A45 | Nested lifecycle clause (Section 15); TH-HARNESS-AC-197 | A nested graph is registered only when it has said hello and the unit has answered registered, atomically with cancellation; a peer that leaves, stays silent or says anything else before that was never registered and is no failure; the channel names its handshake version (adopted, 18.13) | G106 |
| A46 | TH-HARNESS-REQ-879 (new); command, input and schema tables; TH-HARNESS-AC-198 | `cache-probe` runs a warm-up `check` and one `check` per probe registered in `tools/harness_cache_probes.json`, each a fresh top-level invocation; a probe's file gets one comment line for its own run and its exact bytes back afterwards; the command keeps no state and undoes a killed probe's line at its next start (adopted, 18.14) | G107 |
| A47 | REQ-807 (the facade rule); TH-HARNESS-AC-199 | Each generated validator is compiled alone with the schemas its own schema refers to, so its bytes change only with them, and names its schema ID; the row runners and every harness module a frontend workspace reaches validate with validators they import; the registry by schema ID is a module of its own that no Vitest key holds (adopted, 18.16) | G111 |

### 17.7 Rejected Alternatives

| Alternative | Reason |
| --- | --- |
| Assemble the application per module so tests link less | A rewrite of `runtime_assembly.go` and its fixed catalogs; the module graph is cyclic with hubs of 13 to 17 dependents, so closures would stay wide. Worth judging as product architecture, not as cache work |
| Key units by compiled binary identity | Any edit that shifts a line changes the binary's line tables; it needs a build before every decision and gains little on real edits |
| Select tests by coverage or declared module impact | Inexact; a cached pass would no longer be evidence |
| Run each unit from a copied or linked input tree | Go's build cache and `runtime.Caller` users depend on source paths; per-unit file churn |
| Mount-namespace sandbox | Nests badly with the renderer sandbox rows and Docker-backed fixtures |
| Trace file opens in every run (ptrace or seccomp) | Slow, and a seccomp listener already broke the renderer sandbox rows (G28) |
| More capacity for the hub-module case | D50 to D53 stand |
| Prune inside every run | Section 6 |
| Derive declarations from literal `checkout.Path` calls | A second declaration mechanism, for Go only; revisit if the audit shows directives drifting from code |
| Trace file opens for the read audit | `strace` is neither installed nor pinned, and tracing changes how process tests behave |
| Keep the JavaScript runner loading the catalog and key only its rows' slices | Still two row-delivery mechanisms, and catalog validation inside each unit |
| Replace an object-store container when the 120 s window expires | The specification forbids it deliberately; G95 moves the line for "started", not the rule |
| Raise the 120 s object-store window | The container never accepted a connection; more time changes nothing |
| Count a TCP connection to the published port as first contact | Where a proxy accepts for a published port, the connection succeeds although the store never listened. A connection under the store's TLS identity cannot be completed by a proxy |
| Use the container library's listening-port wait for first contact | It waits inside container start and fails with untyped text; nothing of it reaches the diagnostic, and a terminal rejection could not end the wait |
| Report a startup that ends without contact as `service_start_error` | The container is live and has missed a readiness deadline, which the specification already calls a readiness timeout; the class the gap was reported under stays the same |
| Ask the store a question from inside the container | It needs a TLS client in the image. The socket table needs only `cat`, and with the contact fact it separates the same two causes |
| Keep a replaced attempt's diagnostic under the scope's readiness extension | The extension holds one value, the failure's. The startup summary already keeps a message for each attempt |
| Let the test-failure envelope carry every failure class | The Go adapter settles every setup envelope as exit `3`; other classes need their exit codes there first |
| Leave the OpenAPI tooling in `internal/platform` and exempt it | An exception list |
| Hand the runner its rows in an environment variable or a file in the run root | One environment value is limited to 128 KiB, and the largest Vitest unit's bindings are 108 KiB (185 rows); a file would be one more artifact to place, bound and clean up |
| Replace `selectors` with the catalog's whole selector object on every binding | The runtime and both runners already attribute results by a list of exact names; a second shape for the same thing, and a Go binding would repeat its package |
| Keep each unit's own catalog families in its key | Nothing a unit runs reads them once the runner takes its rows from the plan, and the read boundary now proves it; keeping them re-ran every unit of an owner whenever one of its rows changed |
| Move the browser groups to plan-carried rows in the same step | Browser groups are never reused, so no key is at stake, and their runner uses most of a row's fields; `ci` would be the only proof |
| Keep one file of Go answers for the planner and the artifact store | The two views hold different files: the snapshot leaves out what Git ignores, and a build embeds some of it. An answer checked under one view cannot be trusted under the other, so each would discard the other's |
| Take the Go tool's identity from its caller | Two rules for one question: the planner used the pins' digest and the executable's path, the store the executables' stat data and 31 variables. The provider derives it from what it runs |
| Keep the search path in the tool's identity | It changes between a launcher and a graph unit, which gave the store 57 memo files for 9 binaries. It decides an answer only while it chooses cgo's default |
| Ask `go list -deps` once per producer inside the provider | The planner validates answers per package, and one changed package would ask again about a whole closure. The dependency list stays as the test's reference |
| Leave `go env` and `node --version` to a memo in the store | The settings are an answer of the Go command and need the toolchain readied, so the provider keeps them; Node answers in 4 ms and is asked each time |
| Follow every import through the module cache, as `go list -deps` does | It asks about every dependency of every variant to find a case the repository does not have. A test compares the provider with the dependency list for every registered build instead |
| Record every reason a file is in a closure | A file can have several, and counts would no longer add up to the closure. One origin each, in composition order, answers what a directive adds; the audit answers what it is needed for |
| Find redundant directives by counting each file's reasons | A declared Node module brings the modules it imports, and they can bring more. Planning again with the path left out is exact and takes 4 s for all 155 paths |
| Audit one directive path per run | 86 candidates would start 86 graphs and run shared units again and again. One run leaves every selected path out, and a path whose unit stopped at another refusal is run again alone |
| Run the audit inside `check` or `ci` | It runs units outside their keys on purpose and its findings are advice. D73 keeps it explicit |
| Fail a command on a redundant or unused directive | A redundant path still declares a read the code makes; D73 reports first |
| Keep the audit to the rows of `check` | A directive only a `ci` row needs would look unused. The audit plans every Go and Vitest row, wherever it is placed |

Not planned here: `ci`'s everyday cost (browser cohorts are uncached by
specification and bound it at about 1,100 s whatever changed) and further `ci`
capacity work.

### 17.8 Record and Consolidate (P8-0, done)

Documentation only: no code, machine input or generated artifact changed.

- **Tracker.** This section records the approved plan. The Section 4 register
  now carries G56 to G84. Corrected rows: G9 (stage 2 was G56), G18 (fixed in
  `181413312`), G22 (its regression was fixed in `259ade0ca`), G26 (decided
  against) and G38. The ledger rows marked "drafted, uncommitted" (A5, A6, A9,
  A11, A12 and A13) are on `main` in `a5df06952` and `fb5c7b63d`; A6's
  retention part moves to A33. The status paragraph is current, and the Phase
  4 to 7 summary is kept as history.
- **G38 is exercised.** `p7-5f-tok2-l5-ci01` is the first run since G38 in
  which a browser test failed. Of its 2,654 rows, 2,653 passed and one failed
  (the G81 race), and none was `infrastructure_failed`: the failing row's
  cohort ran to completion.
- **Spec (first part of A29).** Unit cache identity has one home, in
  TH-HARNESS-REQ-807: the policy, which units are cacheable, the closures, the
  registry's unit inputs, the planner's memos and the fixture roots.
  - The cacheable-row rule (G35) moved there from TH-HARNESS-REQ-060. The
    registry v3 and v4 paragraphs, the Vitest closure and the memos moved
    there from the 2026-11-23 planner amendment. Both places now refer to
    REQ-807.
  - REQ-807 said stateful tests stay uncached while REQ-060 carried the G35
    exception. The single statement now gives the rule with its exception.
  - Nothing else changed: compared sentence by sentence with the previous
    text, six sentences were removed or merged and every other sentence is
    identical. Section 10.8 holds only a rationale and is unchanged.
- **REQ-289 disciplines.** Drafted in G80 (17.2). The spec text lands with
  P8-4 and its code (A32).
- **Check.** `make lint-markdown` passes.

### 17.9 Cache Impact and Miss Explanation (P8-1, done)

- **What it does.** `make cache-impact` plans a command (`check` by default)
  and reports which of its cache-eligible units a change-set would re-run,
  with their estimated work. A change-set is the working tree's difference
  from HEAD, a file of paths (`INPUT`), or each first-parent commit of a range
  (`RANGE`), replayed against the current plan. It executes nothing, reads no
  cache record and takes about 4 s.
- **Where it lives.** The impact computation and the Git change-set readers
  are in the Go planner (`internal/testutil/harnessplan/impact.go` and
  `impact_linux.go`), and the harness binary gains a `cache-impact`
  subcommand. The Node side only forwards inputs and renders
  (`tools/harness/diagnostics/cache-impact.mjs` and its CLI). The report is
  `cartulary.harness_cache_impact.v1`. The spec's command, input and schema
  tables and Section 7.4 carry it (A31).
- **Validation.**
  - The P7-6 change-set (`internal/modules/assessments/create_service.go`)
    reports 138 of 318 eligible units, the same 138 the probe re-ran. Their
    estimated work is 3,708 s against the probe's measured 3,200 unit-seconds:
    estimates are medians of full cache-off runs, which run under more load.
  - A malformed range is a usage error. The text form of a 150-commit range is
    90 lines and 7.4 KB, inside the 120-line, 8 KB budget.
  - Segments, all passing: `source-check` with `generated`, `schema`,
    `catalog` and `surface`; `lint` with `go`, `scripts` and `types`; the
    planner, `make_node_tools`, `task_surface_report` and
    `public_wrapper_smoke` rows (`p8-1-rows`);
    `harness.test_catalog.behavior.routing_contract` (`p8-1-routing`); and
    `harness-contract SUITE=contract` (`p8-1-contract`). The first schema
    check failed because a test literal named a path under the restricted
    `docs` root; the literal was changed.
  - The command writes only the planner's memos under
    `.cache/cartulary/graph-v2`, as `target-plan` does. G75's criterion,
    "writes nothing in the checkout", is restated that way.
- **Baseline (G63).** The last 150 commits replayed against the current
  `check` plan, which has 318 eligible units holding 5,685 s of estimated
  work:

| Change-sets | Count | Invalidate every unit | Median units | 90th-percentile units | Median work | 90th-percentile work |
| --- | ---: | ---: | ---: | ---: | ---: | ---: |
| Documentation only (no path in the source snapshot) | 53 | 0 | 0 | 0 | 0 s | 0 s |
| Touching tooling roots (`tools`, `contracts`, `configs`, `scripts`, `Makefile`, manifests) | 85 | 66 | 318 | 318 | 5,685 s | 5,685 s |
| Product roots only | 12 | 0 | 12 | 183 | 949 s | 4,189 s |
| All | 150 | 66 | — | — | 3,869 s | 5,685 s |

  - 66 of 150 change-sets invalidate every eligible unit, all through the
    tooling roots the blanket holds (G40).
  - The product-only median is 12 units. The P7-6 probe's 138 units sit near
    the 90th percentile (183), which confirms that the probe measured the
    heavy case (G78).
  - Limits: a replay applies old change-sets to today's closures, so a path
    that no longer exists counts as outside; and "product roots only" is
    judged by top-level directory, so it includes harness Go code under
    `internal/testutil`.
- **Miss explanation (D62).** `make explain-run RESULTS_DIR=<run> DETAIL=cache
  COMPARE_RESULTS_DIR=<earlier run>` compares the two runs' retained plans and
  reports, for each unit that missed, why: its closure changed (with the
  paths), its key is unchanged (the earlier run stored no record), the unit is
  new, the earlier run did not make it eligible, or the toolchain or the unit
  itself changed. The report is `cartulary.harness_cache_explanation.v1`
  (`tools/harness/observability/cache-explanation.mjs`, TH-HARNESS-REQ-875).
  - The owner chose this over new fields on the miss event and last-key state
    in the cache. It needs no unit-event cutover, a day after v5, and no new
    mutable cache state. Its one requirement is that the earlier run be named
    and have planned with the cache on, since a plan keeps closures only for
    eligible units.
  - On the retained P7-6 pair it explains all 138 misses of `p7-6-g63-change`
    by one changed path, `internal/modules/assessments/create_service.go`.
    Against the warm-up, the single miss of `p7-6-g63-unchanged`
    (`frontend_import_boundary_check`) reads `same_key`: the warm-up failed
    that unit on G74 and stored no record.
  - Segments, all passing: `source-check` with `generated`, `schema`,
    `catalog` and `surface`; `lint` with `scripts` and `types`;
    `harness.evidence_accounting.behavior.current_epoch_evidence`, which runs
    the new test (`p8-1b-evidence`); the command-surface rows again
    (`p8-1b-rows`); the routing contract (`p8-1b-routing`); and
    `harness-contract SUITE=contract`, which runs the `explain-run` input and
    observation cases (`p8-1b-contract`).
- **P8-1 exit.** G75's validation is met: the P7-6 change-set reports the
  probe's 138 units, the retained probe pair shows the changed path on every
  miss, and neither command writes beyond the planner's memos. Section 3 takes
  the metric's definition and targets once D55 is confirmed; the baseline
  above is its first measurement.

### 17.10 Helper Split (P8-2, done)

The owner chose the full split over changing only the misplaced callers (D63).

- **Layout.**
  - `internal/testutil/appserver` is new and holds the in-process application
    test server that `httptestx` used to hold: `Server`, its capabilities, the
    test-route mode, `StartServer` and the test clock. 17.2 put this code in
    `appsupport`; it is a package of its own so that helper packages which
    take a `*Server` do not import `appsupport`, which imports some of them.
  - `httptestx` keeps the request, envelope, poll and lock-wait helpers and
    the test-route token, and no longer imports the application.
  - `internal/testutil/storesupport` is new: the transaction-scoped store,
    incident and membership seeding, counts, and the PostgreSQL and
    object-store settings helpers, moved from `appsupport`.
  - `internal/testutil/workbooksupport` is new: the owner constructors and the
    Links portability assertion, moved from `appsupport`.
  - `appsupport` keeps application composition: `StartRuntime`, `StartServer`,
    capture and restore, and the helpers that need a running application.
- **Size.** 264 Go files outside the moved packages changed. A line-level
  audit of the diff finds nothing in them beyond the renamed qualifiers and
  their imports. No product code changed.
- **Moved tests.** The server tests moved with the server. The test of a
  lifecycle fatal used two unexported `httptestx` helpers; it now asserts the
  same messages through the exported `ReadResponseBody` and `PollJob` with a
  recording `testing.TB`. Two catalog rows split, because their tests now sit
  in two packages: the lock-wait snapshot test has its own integration row in
  `httptestx`, and the test-route-mode and fatal-observer tests have their own
  unit row in `appserver`.
- **Boundary rules** (`tools/backend_module_boundaries.json`).
  - `application-server-importers`: `internal/app/server` may be imported only
    by `cmd/server` and by the tests of the six modules that configure the
    runtime (`imports`, `incidentbundles`, `networkflow`, `recovery`,
    `reference_data`, `reporting`).
  - `platform-no-application-test-composition`: nothing under
    `internal/platform` may import `appsupport` or `appserver`, except
    `internal/platform/httpapi/extensiondiscovery/routes_service_test.go`, a
    service test that starts the application and is named as the one
    exception.
  - A seeded violation of each fails the boundary check with its rule ID
    (`p8-2-boundary-seed`); the seeds were removed.
  - The checker scans `cmd`, `internal/app`, `internal/modules` and
    `internal/platform`, not `internal/testutil`, so the rules do not govern
    test utilities themselves.
- **Effect.**

| Measure | Before | After |
| --- | ---: | ---: |
| Test binaries that link the application | 40 of 221 | 30 of 222 |
| The `tools/testservices` binary links the application | Yes | No |
| Units a change to `internal/app/server` re-runs (`cache-impact`) | 122 of 318, 3,592 s | 110 of 319, 3,466 s |
| Units a change to `assessments` re-runs | 138 of 318, 3,708 s | 137 of 319, 3,703 s |

  - Eleven left: `internal/app/importassembly`, `internal/modules/artifacts`,
    `internal/modules/auth/testsupport/flowtest`,
    `internal/modules/incidents/testsupport/storetest`,
    `internal/modules/projections/internal/runtime`,
    `internal/modules/recovery/operatortest`,
    `internal/platform/harnessruntime`, the two performance-fixture packages,
    `tools/testservices` and `httptestx` itself. One joined: the new
    `appserver` package's own tests.
  - The gain in seconds is small, as 17.2 expected. A change in `assessments`
    still re-runs the tests that left the application, because they link that
    module through the owner constructors.
- **Validation.** Everything compiles and vets, with and without the harness
  build tag (under the harness tag, vet reports
  `internal/app/server/server_test.go` naming a type that only the production
  profile file defines; this step did not touch either file). Passing: `lint`
  with `go` and `backend-boundary`; `source-check` with `catalog`, `generated`
  and `schema`; the six rows whose tests moved (`p8-2-appserver`,
  `p8-2-browser-unit`); one `check`, run because the rename touches every Go
  unit's inputs across about 40 owners (`p8-2-check01`: 427 s, 373 units,
  1,900 rows); and the 69 rows outside `check` on changed packages, as 18
  owner slices (`p8-2-full-*`). No `ci` was run.

### 17.11 Journals by Target and Read Disciplines (P8-4, done)

- **Journals (G79).** A journal sits under the target its events belong to,
  `journals/<target>/<producer>.ndjson`: the target an event states, else the
  producer's, else `test-services`. The journal event schema is v3.
  - A target summary reads only its own target's journals, and reads them once
    for its lifecycle, fixture and janitorial reductions. A target that used
    no service reads nothing.
  - A whole-suite reader (the Go suite summary and resource ledger, and the
    whole-run fixture report) reads every target's journals and rejects a
    journal outside a target directory, so a session older than this layout
    fails loudly instead of losing resource records.
  - New tests: a summary for one target passes while another target's journal
    is corrupt; an event lands under the target it names; a stray journal is
    rejected.
- **Read disciplines (G80).** `secure-local-files.mjs` exports
  `readImmutableLocalFile`, `readReplacedLocalFile`, `readAppendedLocalFile`
  and `readImmutableLocalChunks`. `readLocalFile` and its `allowReplacement`
  option are gone, so every reader names its discipline. 43 files changed.
  - Replaced-discipline readers, 19 in all, now include the local session
    descriptor, the service lease and a browser acquisition's suite lease, the
    browser stack, reset-attempt and private state documents, the
    installed-readiness receipt, and the execution observation slots and open
    flag, besides the four that already tolerated replacement. Everything else
    stays immutable.
  - The spec states the three disciplines in a table under TH-HARNESS-REQ-289
    rather than as a new column of the artifact table: the table lists the
    replaced and appended artifacts, and every other artifact is immutable.
- **A defect in the replaced reader, found by the new test.** The reader that
  already claimed to tolerate replacement rejected one in progress. A rename
  updates the old file's change time before it drops its link, and the reader
  required an unchanged change time while the link count was still one.
  TH-HARNESS-REQ-289 does not require that of a snapshot. The reader now
  admits the link transitions 1 to 1, 1 to 0 and 0 to 0 and ignores the change
  time. The new test reads a file while a second process replaces it by
  rename: the old logic fails it in about half of its runs, and the fixed
  reader passed six of six and the harness row.
- **Validation.** Passing: the three evidence-accounting rows with the new
  tests; four `harness.browser` rows including `native_fixture_lifecycle`,
  which resets a real stack ten times through the replaced readers; four
  command-surface rows and one frontend-boundary row; an uncached PostgreSQL
  slice of 22 rows that writes and reads real journals (`p8-4b-pg-off`); one
  browser row (`p8-4b-browser-row`); `harness-contract SUITE=contract`;
  `source-check` with `generated`, `schema` and `catalog`; and `lint` with
  `go`, `scripts` and `types`. Full runs fold into P8-8.
- **Lesson repeated.** `source-check` with `generated` and `schema` failed
  until `make generate` re-rendered the topology index after the last harness
  edits. Regenerate after every harness module change, not only after
  owner-input changes.

### 17.12 Chooser Race (P8-5, done)

- **Test.** A candidate list now says when it is still being read: its
  `fieldset` carries `aria-busy` until the first page or a failure arrives and
  while a later read is pending (`candidatePagePending`, beside the discovery
  hook). `activateCandidateIdentities` waits for that before it reads what is
  checked, so no caller can forget; lines 514 and 776 of
  `authoring-candidates.spec.ts` needed no change. The attribute is present
  only while busy, so a loaded list's markup is unchanged.
- **Product (D58).** With the support chooser open and focus still on its
  trigger, Escape now closes the chooser and goes no further. Before, it
  reached the draft and closed it. `docs/design.md` already requires this
  (8.5: an owned child popup receives its dismissal before its parent closes,
  and no event may cascade), so the design text is unchanged.
- **Proof.** The existing component test for the chooser's Escape was
  extended, because Vitest rows select tests by exact title: it now asserts
  the busy state, Escape on the trigger with the list still loading, no key
  reaching the surrounding draft, and Escape passing through once the chooser
  is closed.
- **Snapshot-read scan.** `apps/web/e2e` holds 132 snapshot reads
  (`evaluateAll`, `count`, `all`); 103 have no retrying or web-first assertion
  within four lines. The 19 in the shared helper files were read: each probes
  whether an optional control is mounted after an awaited action, and none was
  changed. The 84 in spec files were not reviewed one by one.
- **Validation.** `lint` with `frontend` and `types`; `SUITE=frontend-unit`,
  757 rows (`p8-5-frontend-unit`); the nine browser rows of the spec file
  (`p8-5-browser-module-workbook`); and `make test-stress` with `REPEAT=10`
  under mixed load, 10 of 10 (`p8-5-stress`). Other browser specs that use the
  helper run in P8-8's `ci`.

### 17.13 Analysis Units, Environment Strips and a Umask Defect (P8-7, done)

- **G82, closed without a change (D61).** In the unchanged run
  (`p7-6-g63-unchanged`, 63 s) the 54 units that ran hold 465 unit-seconds: 38
  with policy `none` (297 s) and 16 with incomplete reusable outputs (155 s;
  the largest are the frontend typecheck, 42 s, the reference-pack runtime
  boundary, 42 s, and shell lint, 24 s). The wall is the critical path, which
  is the test-services build, the service images and the migration-assertion
  unit (53 s), uncached by specification. No analysis unit is on it, so
  reusing analysis verdicts would save processor time and no wall time. That
  is under D61's 15 s threshold; A34 is not adopted.
- **G84.** The 31 operations no longer start with `env -u
  CARTULARY_TEST_TARGET -u VERBOSE -u CI_VERBOSE`. Their 12 shell scripts
  unset the three names at the top, and their 13 Node test files import
  `tools/harness/test-support/standalone-environment.mjs` first, which clears
  them. Two of those Node files are also imported by aggregator tests; they
  clear the names only when run directly, so both uses behave as before.
- **G85, found here.** All 31 rows were run. 26 passed. The five that nest a
  real `check`, `test-fast` or `backend-unit` run failed, and in every nested
  run the one failing row was the planner row: `TestSourceSnapshot` wrote its
  fixture files with a mode and asserted it, which follows the process umask,
  and `test-tool-output-real-targets.sh` runs its nested commands under `umask
  077`. The test now sets the fixture modes explicitly. It fails under `umask
  077` before the fix and the whole planner package passes under it after.
  These five rows are explicit-only and had no observed estimate, so they had
  not run since the assertion was added on 2026-11-27.
- **Validation.** `source-check` with `generated`, `schema`, `surface` and
  `catalog`; `lint` with `shell`, `scripts` and `types`; the 31 rows by owner
  (`p8-7-rows-*`); and after the G85 fix the nested `test-fast` row, both
  nested `backend-unit` rows and the planner row (`p8-7c-real`). The two rows
  that nest a full `check` take about 17 minutes each under that load and were
  not rerun; their only failure was the same planner row.

### 17.14 Retention (P8-6, done)

- **Command (G11).** `make test-results-prune` applies
  `tools/harness_retention_policy.json` (14 days, 30 GiB, five newest per
  target; D59) to `.cartulary/test-results` and to nothing else. The planner
  is `internal/testutil/harnessretention`; the harness binary gains a
  `retention` subcommand, and the Node side forwards inputs and renders. The
  spec carries it as TH-HARNESS-REQ-508 in a new 13.4.1.
  - **Safe by default.** It previews unless
    `CARTULARY_DESTRUCTIVE_CONFIRM=test-results-prune` is on the Make command
    line, and `CARTULARY_CLEANUP_DRY_RUN=1` previews regardless, as Section
    13.4 requires. Nothing else in the harness prunes.
  - **Proof before removal.** It removes only a root it can prove the harness
    wrote and finished: a graph run whose manifest names the directory and
    whose summary and cleanup results exist, or a tool run. A run without its
    terminal publications is kept as incomplete, and anything else as
    unrecognized. Each root is proven again before removal, and a root that
    changed stops the run.
  - **Pins (D65).** A root is protected by a line in
    `.cartulary/test-results.pins`, or by an `EVIDENCE_ROOTS_FILE` (an
    evidence root manifest or release evidence roots) that names it. Inputs
    can only protect; there is no deletion list.
  - **Not built.** The notice at run end when the budget is exceeded. Section
    5 called it optional, and it would need a size field in the run summary;
    the preview itself takes 3.4 s.
- **Real preview.** On this checkout: 2,007 roots, 41.2 GiB. The plan removes
  160 roots (11.5 GiB), all for the budget since nothing is older than 14
  days, and keeps 115 as recent, 1,700 within policy, 10 incomplete and 22
  unrecognized. The output is 186 lines and 18 KB, inside the 200-line, 20 KB
  budget. Nothing was removed: D4's one-time cleanup is the owner's to run.
- **Go build cache (G12).** It is 27.8 GiB in 158,630 files, and every file
  was used within the last two days (22.1 GiB today). It was 182 GB on
  2026-11-22, before the cleanup and before Phase 5 removed build variants. Go
  itself trims entries unused for five days. TH-HARNESS-REQ-501 forbids any
  harness target from deleting the Go caches, so a trim command would need
  that rule amended for no measured need. The owner closed G12 without a command (D64). Bytes written per invocation and per
  variant were not measured.
- **Validation.** Go tests for the planner (three, in a new catalog row) pass,
  also under `umask 077`; a Node test covers confirmation and rendering.
  Passing: `source-check` with `generated`, `schema`, `catalog` and `surface`;
  `lint` with `go`, `scripts` and `types`; six command-surface rows
  (`p8-6-rows`); and `harness-contract SUITE=contract`. A wrong confirmation
  is a usage error, and a dry run with a valid confirmation still previews.

### 17.15 Confinement Spike (P8-3a, gate passed)

- **Method.** A throwaway launcher, kept outside the repository, applied a
  Landlock ruleset and then executed the unit in its place. The ruleset
  handles file reads and directory listing only. It allowed every file outside
  the checkout; inside it, the unit's closure from the plan, what Git ignores
  (outputs and caches) and `.git`; and directory listing everywhere. The unit
  launch in `harnessruntime/process_linux.go` was hooked for the spike behind
  a marker file and is reverted: no spike code remains in the tree.
- **Results.** Each row ran in `cold` cache mode, so it executed and its plan
  carried a closure.

| Unit | Closure files | Result confined |
| --- | ---: | --- |
| Go integration unit with PostgreSQL and object-store fixtures, starting the application (`module.evidence`) | 3,735 | Pass |
| Go process test launching the operator binary (`module.recovery`) | 5,628 | Pass |
| Go process test launching the server harness binary (`app.server`) | 5,765 | Pass |
| Vitest unit (`web.workbook.regression.assessment_discovery`) | 3,563 | Pass once eight undeclared inputs were allowed |
| Renderer sandbox row (`module.reporting.integration.renderer_installed_sandbox`) | 3,761 | Fail, as expected: `sandbox_setup_failed` |

- **Gate.** All three conditions of 17.3 hold, so D56 stands and P8-3
  proceeds.
  - The Go toolchain, Node, the Docker client and product binaries work inside
    the domain, and the boundary is inherited by every child.
  - The exempt set is known and small: units that start the production
    renderer sandbox, which cannot create its namespaces inside a Landlock
    domain. The catalog marks two rows with the `renderer_browser` resource
    profile, and six test files under `internal/modules/reporting` and two
    under `internal/platform/renderprocess` name the renderer process. The
    burn-down fixes the exact list.
  - Setup took 28 to 34 ms over 32 confined launches (median 30 ms) for
    closures of 3,563 to 5,765 files, against the 50 ms limit. That includes a
    Git call and a plan read the real implementation will not need.
- **What the boundary found (G86).** The confined Vitest unit was denied eight
  entries it reads today and its key did not hold.
  - Three harness modules it executes:
    `tools/harness/execution/vitest-invocation-cli.mjs`, which runs Vitest,
    `tools/harness/diagnostics/vitest-collector.mjs` and
    `tools/harness/execution/runners/vitest-worker-lifecycle.mjs`. They are
    reached by path, not by a static import from the row runner, so the runner
    closure missed them. Before the fix no Vitest unit's key held the first; a
    change to it now invalidates all 12 (`cache-impact`).
  - Four registries: `tools/test_runner_registry.json`,
    `tools/performance_fixture_snapshot_owner.json`,
    `tools/test_catalog_row_migrations.json` and
    `tools/postgres_fixture_policy_registry.json`.
  - The test catalog, `tools/test_families`, which the spec already leaves out
    of the key because planning validates it.
  - The seven missing inputs are now in the Vitest profile of
    `tools/harness_cache_registry.json`. The four Go units needed nothing
    beyond their present closures, which still hold the blanket.
- **Limits seen.** Landlock does not mediate metadata: `stat` on a file
  outside the closure still answers. Directory listing was allowed everywhere.
  Both are the residuals 17.3 named, and A30 will state them.
- **For P8-3b.** The launcher belongs in the harness binary and takes its
  allow-list from the runtime. Plans prepared with the cache off carry no
  closure, so confinement must not depend on cache eligibility being computed
  only in cache-on modes.
- **Validation of the key fix.** `source-check` with `generated`, `schema` and
  `catalog`; `SUITE=frontend-unit`, 757 rows, all 12 Vitest units missing and
  passing (`p8-3a-frontend-unit`).

### 17.16 Read Boundary with Today's Keys (P8-3b, done)

- **What is enforced (G40, D56).** Every cache-eligible unit now starts
  through `cartulary-harness confine`, which applies a Landlock domain and
  then becomes the unit. Inside the checkout the unit can read its dependency
  closure, a small set of unkeyed reads, the registered output and cache roots
  (`tools/workspace_layout.json`) and the run's results root. The spec carries
  it as TH-HARNESS-REQ-876 with AC-184 to AC-186.
  - **Every cache mode.** The planner computes closures also with the cache
    off, where it publishes none, so a paired `check` enforces the same
    boundary as an everyday one.
  - **Wider than D56 stated.** D56 named narrow-keyed units. The boundary
    covers every eligible unit, broad-keyed operations included: the rule is
    "a reusable result comes from a unit that could read only its key". In
    `check` that adds three units, and two of them had an incomplete key (see
    findings).
  - **No fallback.** A plan that confines a unit fails before any unit starts
    on a kernel without Landlock ABI 2 (Linux 5.19). The launcher exits 125
    without starting the unit if it cannot apply the boundary.
  - **No disk cost.** The read list reaches the launcher through an anonymous
    in-memory file.
- **Broad rows** (renamed row exceptions in 17.19). Cache registry v5 adds
  `broad_rows` to a profile: the rows
  a narrow closure cannot describe, each with one reason. A unit that holds
  one is keyed on the whole source snapshot, and a broad row runs alone. The
  plan said exempt rows take the registered broad closure; the whole snapshot
  is used instead, because a unit outside the boundary can read any source
  file, not only the registered roots.

| Reason | Meaning | Boundary | Rows |
| --- | --- | --- | ---: |
| `whole_repository` | Plans the real repository or scans every source file | Confined to the snapshot, with Git's metadata | 13 |
| `undeclared_inputs` | Reads files its closure cannot name yet (a directory, or a path the code computes) | Confined to the snapshot | 3 |
| `kernel_sandbox` | Builds its own sandbox, which the kernel refuses inside a Landlock domain | Outside | 3 |
| `process_inspection` | Inspects processes it did not start, which the kernel refuses across domains | Outside | 8 |

- **Findings.** The boundary refused reads in 18 of 229 backend-unit units,
  18 of 154 backend-integration units, 4 of 15 frontend-unit units once
  Vitest keys were narrow again, and both cache-eligible operations. Every
  refusal was a file the unit's key did not hold, so a change to it could
  replay a stale pass (G87 to G90).
  - **Architecture guards served from narrow keys.** 13 rows scan
    source files outside their own package: import-boundary guards, the audit
    and filesystem-effect guards, route inventories, the planner's own tests
    and the font-bundle check. Their keys held only their own package, so a violation added
    elsewhere would not have re-run them. They are `whole_repository` rows
    now.
  - **Fixture rows without fixture roots.** 43 rows read
    `fixtures/**` without declaring `fixture_input_roots`, in 10 owner
    families: the Network Flow comparison and validation rows, the
    reference-pack dataset rows and one imports row. They declare their roots now. Shared test
    support computes the dataset path, which is why the literal rule missed
    it; D57's directive is the durable fix.
  - **Three single files.** Two tests read
    `tools/schema_object_ownership_manifest.json` and one reads
    `tools/performance_fixture_snapshot_key_vectors.json` through joined path
    segments. They now name the file by its repository path, which today's
    literal rule keys.
  - **Two tests copied more than their corpus.** A Go test and a Vitest test
    copied `fixtures/ir-incident` and `fixtures/network-flow-orientation`
    whole, including two oracle scripts and a Git-ignored `__pycache__` file,
    while their rows declare only the `v1` directories. They copy the declared
    versions now and first prove an unchanged copy is admitted.
  - **Two broad-keyed operations.** `harness.frontend_import_boundary_check`
    and `harness.backend_module_boundary_check` read
    contract files outside their profiles' roots; the backend one also scans
    `db/queries`, and the frontend one reads the root TypeScript
    configuration. The two profiles gain `contracts`, and `db` or the two
    configuration files.
  - **Vitest keys had gone broad (my P8-3a error).** Adding
    `vitest-invocation-cli.mjs` to the Vitest runner entries in 17.15 made
    every Vitest unit fall back to the broad closure, because that module
    loads the installed Vitest by a computed path and was not declared
    external. 17.15 did not notice; a broad read list then hid what Vitest
    units read. With the module declared external the keys are narrow again,
    and the boundary showed that no Vitest key had held the harness modules
    that test files import or start from `tools/harness`, nor five registries
    and a recipe file.
    - The Vitest profile now lists six such modules as entries, whose module
      closures join the key, and the five registries and the recipe
      directory as paths. This is a registered list; closures that follow
      those imports themselves belong to P8-3c.
    - Two import shapes now resolve instead of forcing the broad closure: a
      computed import that names a module by its repository path, and an
      import of a TypeScript module by its compiled name.
    - The JavaScript row runner loads the whole test catalog, which planning
      validates and the key rightly leaves out. The profile lists it under
      `planning_validated_paths`: readable, not keyed.
    - A planner test on the real repository now fails when a Vitest or Go
      row falls back, so this cannot recur unnoticed.
- **What Landlock itself required.** Four things the spike did not show.
  - **Moves and links.** A domain refuses moving or linking a file into
    another directory unless a rule allows it. The boundary allows it
    everywhere; the kernel then still refuses a move or link that would make
    an unreadable file readable, which closes that bypass. This needs ABI 2.
  - **Toolchain reads.** The Go command reads the header of every Go file in
    a directory it loads, including an imported package's tests, which the key
    leaves out on purpose. Those files are unkeyed reads now: readable, not
    keyed.
  - **A refusal can be memoized.** Go keeps a package index by file names,
    sizes and modification times. An index built while a file was unreadable
    replayed the refusal in later runs, also for units that may read the
    file. Changing the file's modification time cleared it. The read list now
    holds what the toolchain reads, so the boundary no longer causes it.
  - **Process inspection.** The session runtime decides scope membership by
    reading the environment of every process started after the scope. The
    kernel refuses that across domains, so the harness's own in-process
    supervision tests waited out a 30 s deadline whenever other units ran
    beside them. Those rows are `process_inspection` rows. The runtime itself
    is not confined and is unaffected.
- **Residuals.** As TH-HARNESS-REQ-876 states them: file metadata and
  directory names, container reads through the Docker daemon, the content of
  unkeyed reads, and entries created during a unit directly inside a
  directory above the checkout.
- **Cost.** The launcher takes 13 ms with an empty list and 33 ms with 6,000
  entries, against the 50 ms limit. `p8-3b-check01`, with all 321 eligible
  units executing (cold cache, basic diagnostics), took 431 s; `p8-2-check01`
  took 427 s.
- **Everyday cost of broad rows (D66).** A broad row runs alone, so its key
  does not widen the keys of the rows that share its package. Even so, every
  source change re-runs the broad units. `cache-impact` over the last 150
  commits, against 17.9:

| Product-roots-only change-sets (12 of 150) | Before | Now |
| --- | ---: | ---: |
| Median units re-run | 12 | 31 |
| 90th-percentile units | 183 | 200 |
| Median estimated work | 949 s | 1,228 s |
| 90th-percentile estimated work | 4,189 s | 4,302 s |

  - The plan has 332 eligible units (318 before): broad rows became units of
    their own.
  - 66 of 150 change-sets still invalidate every unit. That is the blanket,
    which P8-3d removes.
  - Most of the 279 s is three renderer rows that cannot be confined (about
    177 s). Their earlier narrow keys were cheaper and not exact. D66 asks
    the owner which to keep.
- **Not done.** `ci` and `release-check` have not run with the boundary;
  browser cohorts are not cache-eligible, so they are not confined. Units
  that are not cache-eligible run unconfined. P8-3c replaces
  `undeclared_inputs` rows and per-row fixture roots with declared inputs;
  P8-3d removes the blanket.
- **Validation.** Go tests cover the launcher (two tests in a new catalog
  row, which itself runs confined), the planner's boundary, broad rows,
  unkeyed reads and import shapes, and the runtime's launch and refusal line.
  Passing after the last change:
  - `source-check` with `generated`, `schema` and `catalog`; `lint` with
    `go`, `frontend`, `scripts`, `types`, `frontend-boundary` and
    `backend-boundary`; `harness-contract SUITE=contract`.
  - In cold cache mode, so that every unit executes: `SUITE=backend-unit`,
    `backend-store`, `backend-integration`, `backend-process` and
    `frontend-unit` (`p8-3b-*-final`), and the launcher, planner and runtime
    rows (`p8-3b-rows-final`).
  - `p8-3b-check01` ran before the Vitest and operation fixes: 373 of 375
    units passed in 431 s, and the two failures are the operations of G89,
    which now pass through `lint`. `check` was not repeated after those
    fixes.

### 17.17 One Closure Derivation and Declared Inputs (P8-3c, done)

- **Go closures from the Go command (G76).** The planner no longer parses
  imports. It asks `go list` per package, under the pinned Go environment,
  with the race detector for a race unit and with a producer's build tags for
  a runtime binary. Unit closures, the row runner's packages and runtime-binary
  inputs all use the one provider (`harnessplan/gopackages.go`).
  - **What a package contributes.** A selected package: everything beneath
    its directory. An imported package: the files the Go command compiles and
    embeds, and no more. A file its build constraints exclude, a data file it
    does not embed, a package beneath it that nothing imports and its tests
    are out of the key. The Go files of its directory that are not compiled
    stay readable as unkeyed reads.
  - **Two corrections it brought.** The pinned reference-pack format module
    is built from the module cache, so the checkout's copy leaves the keys of
    its importers. The harness server binary is built with a tag, so units
    that run it now key the file the tag selects, which the old "every build
    constraint" rule held only by accident.
  - **Kept answers.** Answers are memoized by build variant and import path
    with the identity of the tool, the module manifest and the package's
    files. Listing all 468 packages takes 2.5 s and one package 41 ms; the
    cached one-row slice takes 0.56 s end to end (target 0.8 s). A first
    version re-checked every answer for every unit and planned `check` in
    48 s; answers are now checked once per plan.
- **Reads directive (D57).** `//cartulary:reads <path>...` beside the reading
  code, in Go, JavaScript or TypeScript, names repository files or
  directories. A unit's closure holds what the code it runs declares, so a
  helper's inputs reach every unit that uses it. A directive that names
  nothing fails planning and names the file.
  - **Used so far.** The shared `fixtures` and `golden` helpers declare their
    directories; with the narrower Go closures 14 units had been refused
    their data files. The three `undeclared_inputs` rows declare the
    migrations directory and the test catalog, and that reason is gone
    (G91). Seven frontend files and one harness module declare the registries
    and data they read.
- **Vitest closures follow imports (G90).** A workspace file's import of a
  repository module outside every workspace is followed, with that module's
  closure. The six harness modules and five registries that 17.16 listed in
  the Vitest profile are derived or declared now, and the list is back to the
  four runner modules.
- **No silent fallback.** A planner test on the real repository fails when a
  unit of `ci` falls back to a broad key without holding a broad row. It
  found the last one, the artifact-store row, whose closure names two modules
  with computed imports of installed packages and of a build output; they are
  declared external and the row is narrow.
- **Decisions taken, for the owner to confirm (D67).**
  - A row's `fixture_input_roots` stay. A directive is per package; moving a
    corpus that one row reads into code would widen its package's other
    rows.
  - The repository-root helpers were not folded into one. The boundary
    enforces declarations whichever helper finds the root.
  - `whole_repository` rows stay broad rows. A directive naming `internal`
    would do for most scanners, but it would also key the other rows of the
    scanner's package on all of `internal`.
- **Effect on keys.** `cache-impact` over the last 150 commits:

| Product-roots-only change-sets (12 of 150) | Before Phase 8 | After P8-3b | After P8-3c |
| --- | ---: | ---: | ---: |
| Median units re-run | 12 | 31 | 27 |
| 90th-percentile units | 183 | 200 | 196 |
| Median estimated work | 949 s | 1,228 s | 1,201 s |
| 90th-percentile estimated work | 4,189 s | 4,302 s | 4,274 s |

  - The floor is the 16 broad-row units of `check` (263 s of estimated work,
    177 s of it the three renderer rows), which re-run on every source change
    (D66). The narrower closures move little while every Go key still holds
    the 1,394-file blanket: the median Go closure is 1,831 files.
  - 66 of 150 change-sets still invalidate every unit. P8-3d removes the
    blanket and the literal rule; the boundary and the directive are what
    make that removal safe.
- **Not done.** `ci` and `release-check` have not run since the boundary.
  Build keys still use their own `go list -deps` memo
  (`artifactstore/keymemo_linux.go`): both derivations now come from the Go
  command, but through two memos.
- **Validation.** Planner tests cover the Go command's closures and kept
  answers, the directive in all three languages, the workspace reach, and the
  fallback guard over the real `ci` graph.
  - `p8-3c-check01`, in cold cache mode with basic diagnostics, passed all
    383 units and 1,902 rows in 433 s; every one of the 329 eligible units
    executed, confined. 299 Go units and 12 Vitest units have narrow keys;
    the 16 fallback units are the broad rows.
  - Before it, each suite passed in cold mode: `backend-unit`,
    `backend-store`, `backend-process`, `backend-integration` and
    `frontend-unit` (`p8-3c-*`). One unconfined lifecycle row met a
    service-readiness timeout inside the integration suite and passed alone
    (`p8-3c-native-fixture`).
  - `source-check` with `generated`, `schema` and `catalog`; `lint` with
    `go`, `frontend`, `scripts` and `types`; `harness-contract
    SUITE=contract`.

### 17.18 The Blanket and the Literal Rule Removed (P8-3d, done)

- **What went (G40).** `unit_inputs.paths` and `unit_inputs.prefixes` are
  deleted from the cache registry, its schema and the planner, and with them
  the rule that keyed any file a Go string literal happened to name. Nothing
  joins a key because every unit might read it. A unit-aware closure is now:
  what the unit's code is built from, what that code declares, the selected
  owners' manifests, the rows' fixture roots and the package manager's
  manifests. `unit_inputs` only says what the profile's runner is.
- **Effect on keys.** `cache-impact` over the last 150 commits, against the
  plan's target of at most 10 change-sets that invalidate every unit:

| Change-sets (150) | Before Phase 8 | After P8-3c | After P8-3d |
| --- | ---: | ---: | ---: |
| Invalidate every eligible unit | 66 | 66 | 2 |
| Median estimated work re-run, all change-sets | 3,869 s | 4,025 s | 492 s |
| Tooling-roots change-sets (85): median units | 318 (all) | 329 (all) | 37 |
| Tooling-roots change-sets: median work | 5,685 s | 5,746 s | 1,306 s |
| Product-roots-only change-sets (12): median units | 12 | 27 | 27 |
| Product-roots-only change-sets: median work | 949 s | 1,201 s | 1,201 s |

  - The two change-sets that still invalidate everything each touch about 195
    paths across `internal` and `tools`.
  - In `check`, the median Go closure fell from 1,831 files to 453 and the
    smallest holds 17. Units that link the whole application still hold up
    to 4,343.
  - Product-only change-sets do not move: their floor is the broad-row units
    (D66), which the blanket never affected.
- **What units really read from the blanket.** Removing it made the boundary
  name every read. They were declared beside the reading code:
  - **Go.** 99 directives in 81 files. 70 were inserted by a one-off script at
    file reads whose path literal names an existing repository path; the rest
    by hand where a helper, a constant or a tool computes the path. Most name
    contract files; the contract tools (`contractgen`, the OpenAPI
    assembler and its compatibility check, the operation catalog) declare the
    contract tree, and the child-environment helper declares the two
    registries it builds a process environment from.
  - **Vitest.** 26 directives in 20 files. The module that starts Vitest
    declares the web application's configuration and setup files. The
    JavaScript row runner's modules declare the registries they load.
- **The JavaScript row runner loads the harness model (G93, open).** Unlike
  the Go row runner, which takes its rows from the plan, it loads the test
  catalog, the verification contracts, the contract families and nine
  registries before it runs a row. The catalog and its owner file are
  planning-validated and unkeyed; the rest is declared in the runner's
  modules, so every Vitest key holds the contract tree and those registries.
  That is 12 units; making the runner take its rows from the plan would free
  them.
- **Registry and schema.** Cache registry v5 loses `paths` and `prefixes`.
  The Go profile lists two more modules whose computed imports load only
  installed packages or a build output. No plan schema change was needed: the
  published plan's shape is the same, and every key changed anyway.
- **Not done.** `ci` and `release-check` have not run since Phase 8 changed
  keys and launch; P8-8 runs them. Three directives sit in platform packages
  that are build-time tooling (`openapiassembly`, `openapicompat`), which the
  owner may prefer to keep free of harness comments.
- **Validation.** Planner tests assert that a narrow row's key holds no
  registry, contract or schema it does not declare, that a path in a string
  keys nothing, and that no unit of `ci` falls back.
  - `p8-3d-check01`, in cold cache mode with basic diagnostics, passed all
    383 units and 1,902 rows in 435 s, every eligible unit executing confined
    to its narrow key.
  - Before it, each suite passed in cold mode: `backend-unit`,
    `backend-store`, `backend-process`, `backend-integration` and
    `frontend-unit` (`p8-3d-*`).
  - `source-check` with `generated`, `schema` and `catalog`; `lint` with
    `go`, `frontend`, `scripts`, `types`, `frontend-boundary` and
    `backend-boundary`; `harness-contract SUITE=contract`
    (`p8-3d-contract`).

### 17.19 Row Exceptions and One Checkout Helper (D66, D67, done)

- **Decisions (owner, 2026-11-29).**
  - **D66.** Every cache-eligible unit stays confined. The three
    renderer-sandbox rows keep a narrow key and run outside the boundary, as
    a registered exception.
  - **D67.** A row's `fixture_input_roots` stay. The ways tests find the
    repository are folded into one helper; the recommendation had been to
    leave them.
- **Row exceptions (G92, closed).** The registry's `broad_rows` are now
  `row_exceptions`, because a listed row no longer always takes the broad
  key. The reason decides both the key and the confinement:

| Reason | Key | Unit | Rows |
| --- | --- | --- | ---: |
| `whole_repository` | Whole source snapshot | Confined, with Git's metadata | 13 |
| `process_inspection` | Whole source snapshot | Outside the boundary | 8 |
| `kernel_sandbox` | Narrow closure | Outside the boundary | 3 |

  - **Renderer rows.** Their Go closure does not reach the renderer they
    build and start, so the test declares it: the renderer package, its build
    tooling, the lockfile and the root manifest, in two reads directives in
    `internal/modules/reporting/render_stage_test.go`.
  - **What is not enforced.** No boundary refuses a read those three rows do
    not declare. That is the cost the owner accepted; the spec states it and
    admits the reason only for rows that declare their inputs.
- **Effect of D66.** `cache-impact` over the last 150 commits, against 17.18:

| Change-sets (150) | After P8-3d | After D66 |
| --- | ---: | ---: |
| Product-roots-only: median units | 27 | 24 |
| Product-roots-only: median work | 1,201 s | 1,024 s |
| Tooling-roots (85): median units | 37 | 34 |
| Tooling-roots: median work | 1,306 s | 1,135 s |
| All change-sets: median work | 492 s | 322 s |

  - The three renderer rows, about 177 s of work, leave the floor. 13 units
    of `check` still fall back to the whole snapshot (16 before).
  - A `check` after a one-line change to a leaf module's test took 63 s with
    15 units re-run (`p8-d66-leaf2`). Before the decision the same probe
    took 122 s with 18 units (`p8-d66-leaf`), its wall set by the
    installed-renderer sandbox row; an unchanged `check` took 62 s
    (`p8-d66-unchanged`).
- **One checkout helper (D67).** `internal/testutil/checkout` is the one way
  tests and test support find the repository: `Find` for support code that
  returns errors, `Root` and `Path` for a test, `Join` under a root already
  found. The checkout is the nearest ancestor of the working directory that
  holds `go.mod`, and there is no fallback outside one.
  - **What it replaced.** 138 Go files use it, 118 of them tests,
    through 100 `Path`, 68 `Root`, 12 `Find` and 3 `Join` calls. Four ways
    of finding the repository are gone:
    - 26 derivations from `runtime.Caller`, among them the shared `fixtures`
      and `golden` directories;
    - four walks up from the working directory to `go.mod` or to a named
      file;
    - twelve local helpers and wrappers (`repoRoot`, `repositoryRoot`,
      `RepoRoot`, `extensionsRepoRoot`, `repositoryRootForPlanner`,
      `observationRoot`, `resolveRepoRoot`, `suiteservices.FindRepoRoot`);
    - about 150 paths that climbed from the package directory
      (`"../../../contracts/…"`, `filepath.Join("..", "..", "..")`,
      `filepath.Abs("../../..")`).
  - **The fourth way.** The plan's finding named three ways and missed the
    climb, which was the most common. In test support it was also fragile:
    reference-pack support read `"../../../contracts/…"` and so worked only
    for callers three directories deep, and eleven of its functions took the
    root as a parameter that every caller passed as `"../../.."`. The
    parameter is gone.
  - **What a climb may still do.** Name a neighbour of the package
    (`"../testsupport"`). That is a package-relative path, not a repository
    path.
  - **One implementation.** `checkout.Find` calls
    `runevidence.RepositoryRoot`, which the in-process test server and the
    harness server binary also use; product-side code cannot import test
    support, so the walk lives there.
  - **What stays.** Three build-time tools keep their own finder
    (`contractgen`, `objectstoreprobe`, the OpenAPI assembler): they are not
    tests and take a manifest path or a working directory. Harness programs
    take the root from the directory Make starts them in.
  - **Not derived from source locations.** A path from `runtime.Caller` does
    not exist in a binary built without source paths, which is how the store
    builds product binaries; nothing in test code depends on one now.
- **Not done.** `ci` and `release-check` have not run since Phase 8 changed
  keys and launch; P8-8 runs them.
- **Validation.** `p8-d67-check01`, in cold cache mode with basic diagnostics,
  passed all 384 units and 1,903 rows in 447 s (435 s for `p8-3d-check01`).
  330 eligible units executed, and no unit reported a refused read.
  - Before it, six owner slices that hold the tests of the first three ways
    passed in cold mode (`p8-d67-*`: `harness.command_surface`,
    `module.database_migrations`, `app.operator`, `module.recovery`,
    `platform.jobs`, `platform.audit`). They ran before the climbing paths
    were converted; only the full `check` covers those.
  - `source-check` with `generated`, `schema` and `catalog`; `lint` with
    `go`, `backend-boundary`, `scripts` and `types`;
    `harness-contract SUITE=contract` (`p8-d67-contract`).
  - Planner tests assert the key and confinement of each reason, and that
    the renderer sandbox row of the real repository is unconfined, narrowly
    keyed and holds the renderer's sources. The `checkout` package has its
    own row, which also holds the no-fallback test that `processtest` had.
  - Not run: `frontend-unit` (no frontend change since `p8-3d`), `ci` and
    `release-check`.

### 17.20 Residuals Plan (P8-9, done)

Approved by the owner as recommended on 2026-11-29. The closing reports of
P8-3c and P8-3d listed five residuals; traced, they are six gaps.

- **Findings.**
  - **Vitest keys (G93).** The planner loads every field the JavaScript
    runner needs from a row (`project_id`, `file`, `titles`; an operation ID
    for a shell row), but a binding carries only the row ID, so the runner
    reloads the catalog, the verification contracts and the registries.
    The smallest narrow Vitest key holds 1,242 files: 796 under `contracts`
    and about 370 harness files. 15 narrowly keyed units of `check` hold the
    whole contract tree, the 12 Vitest units (about 600 rows) and 3 tool
    units, and 10 of the last 150 commits touch `contracts`.
  - **Two Go derivations (G94).** The artifact store runs in
    `tools/harnessbuild` and asks `go list -deps` per producer for binaries,
    Go tools and the web-asset embedder. Only binaries are memoized, per
    binary and environment, by re-digesting every file of every closure
    directory (`artifactstore/keymemo_linux.go`, 373 lines).
  - **The lifecycle timeout (G95).** In `p8-3c-backend-integration-01` the
    `failed_cleanup` variant of
    `harness.browser.integration.native_fixture_lifecycle` started its
    object-store container in 381 ms, and then all 240 readiness probes
    failed with `transport_unreachable` over the full 120 s while the
    container stayed `running`. Stall on the host was about 1% of CPU, and
    the row passes alone in 62 s (`p8-3c-native-fixture`). It is the one such
    failure in 16,812 retained service scopes. Startup counts as complete
    when a port mapping exists, and the retained diagnostic cannot tell a
    store that never listened from a published port that was not routed, so
    the cause is unknown.
  - **Its class (G98).** The same failure reached the run as
    `product/test_assertion_failure`, against TH-HARNESS-AC-013.
  - **OpenAPI tooling (G96).** `internal/platform/openapiassembly` and
    `internal/platform/openapicompat` are imported only by
    `tools/openapi-assemble` and `tools/openapi-compatibility`. Six catalog
    rows of one family select them.
  - **Directives (G97).** 126 directive lines in 101 files name 155 paths:
    123 files and 32 directories. 8 of the 22 distinct directories hold 50
    files or more, and `contracts` (797 files) is named at 4 sites. The
    boundary refuses an under-declaration; nothing reports an
    over-declaration or a directive whose read was removed.
- **Remediation by gap.**
  - **G93.** A Vitest or shell binding carries what the runner executes, and
    the runtime hands the runner its unit's bindings in memory at launch. The
    runner stops importing the catalog loader, the verification contracts and
    selector resolution; selector validation stays in planning. The
    `--row-ids` interface, the `contracts` directive and the Vitest profile's
    planning-validated paths are deleted. Graph and plan schemas cut over,
    and every Vitest and shell key misses once.
  - **G94.** One package owns the question to the Go command, the kept
    answers, their validity rule and closure composition, and takes a small
    source view. The store's own derivation and memo are deleted. No key
    changes while the closures are equal, which the gate requires.
  - **G95.** An owned container's startup attempt succeeds when its endpoint
    accepts a connection. No contact within the startup bound is a failed
    attempt, and the existing limit of two attempts replaces the container
    once. The 120 s window and its no-replacement rule start after first
    contact and are otherwise unchanged. Readiness diagnostic v2 adds two
    closed facts for an owned container: whether the endpoint ever accepted
    a connection, and whether the store answered inside the container. The
    probe-cleanup outcome, reported as failed although no probe object was
    created, is checked.
  - **G98.** Harness self-tests that acquire real fixtures report an
    acquisition failure through the `testfailure` contract.
  - **G96.** Each package moves under its tool, with the six rows'
    selectors, the task-surface owner and the drift inputs; row IDs stay.
    A reads directive in a product package then fails a check.
  - **G97.** The planner can say why each file is in a closure, and
    `cache-impact` and `explain-run DETAIL=cache` report it per source. An
    explicit `make reads-audit` plans with one directive path suppressed: no
    closure changes means redundant, with no run; otherwise the affected
    units run confined, where all passing means unused and a refusal means
    needed. It never runs inside `check` or `ci`. The one-time review takes
    all 32 directory names individually and the 123 file names by the audit.
- **Order and gates.** G96 and G93 go first because they remove the largest
  directory directives before the review. G97 is the last code step, so its
  audit sees the final set. In P8-13 a producer whose closure differs between
  the two derivations stops the step until the provider is right. P8-8 stays
  last, so one `ci` and one `release-check` validate everything.
- **Risks by step.**
  - **P8-11.** A row field the runner needs is missed. The confined suite in
    cold mode exposes it as a refused read.
  - **P8-12.** Replacing a container hides a real defect. Every replacement
    is counted and reported.
  - **P8-13.** The store runs before planning and has no snapshot. The
    source view covers that.
  - **P8-14.** An audit of helper-level directives runs many units. A dry
    mode prints the unit count before anything runs.
- **Validation by gap.**
  - **G93.** A planner test shows a narrow Vitest key holds nothing under
    `contracts` or `tools/test_families`; `cache-impact` for a contract path
    reports no Vitest unit; `frontend-unit` and the shell rows pass confined
    in cold mode.
  - **G94.** Old and new closures are equal for every registered producer on
    the real repository before the old path is deleted; a test asserts that
    runtime-binary inputs equal the store's closure; an unchanged `check`
    stays near 62 s and the cached one-row slice at or under 0.8 s.
  - **G95.** With a fake container, no contact fails the attempt within the
    bound and a second container is created; contact followed by failing
    probes still runs 120 s with no replacement; `make test-stress` on the
    lifecycle row with `REPEAT=10` passes.
  - **G98.** A seeded acquisition failure yields
    `failure_class=infra failure_reason=service_readiness_timeout`.
  - **G96.** `make generate` leaves the tools' outputs unchanged; the six
    rows pass; a seeded directive in a product package fails.
  - **G97.** Fixture tests cover a redundant, an unused and a needed
    directive; per-source totals equal each unit's closure size; the audit
    over the real repository completes with every finding resolved or
    recorded.
- **Protocol.** As 17.4. One `check` after P8-14; `ci` and `release-check`
  only in P8-8.

### 17.21 OpenAPI Tooling Beside Its Tools (P8-10, done)

- **The move (G96, D72).** `internal/platform/openapiassembly` and
  `internal/platform/openapicompat` are gone. Their files are part of
  `tools/openapi-assemble` and `tools/openapi-compatibility`, each one
  package with its tests, as `contractgen`, the operation catalog and the
  other tools already are. Their three reads directives moved with them.
  - **Why not a package under each tool.** That was the first attempt. A Go
    row may select a tool only by the tool's own directory, so a package
    beneath it is not selectable, and every other tool keeps its logic in its
    own package.
  - **What had to change with it.** Six selectors in the `platform.openapi`
    family (row IDs unchanged), the backing script of
    `openapi-compatibility-check`, and one entry of the drift-check copy
    list.
- **Admitting the two tools.** The Go runner's approved roots gained
  `tools/openapi-assemble` and `tools/openapi-compatibility`. That list is
  stated three times and all three had to be edited: the runner registry, the
  package pattern of the family-manifest schema, and a constant in the
  catalog loader that the registry must equal.
  - The schema pattern was widened in place, in v15, without a version bump:
    no existing manifest changes validity.
- **The guard.** `TestRuntimeGoFilesHoldNoReadsDirective` fails when a
  runtime Go file holds a reads directive. It uses the runtime scope of the
  existing import guards (`cmd` and `internal`, without tests, generated
  code, shared test support and a module's `testsupport`), and it joined
  their row, so the floor gains no unit.
  - The plan said a `source-check` check. A test in the guards' package
    reuses the one definition of a runtime file instead of adding a second.
  - TH-HARNESS-REQ-807 states the rule, and the backend instructions carry
    it for authors.
- **Validation.**
  - The six moved rows pass in cold mode (`p8-10-openapi`: both units
    executed), and so does the guard row (`p8-10-guard`). Its fixture
    subtest seeds a directive in a runtime file and proves it is reported,
    and that one in a string, after code, in a test or in test support is
    not.
  - `make generate` left the assembled OpenAPI document and the operation
    catalogs unchanged; `openapi-compatibility-check` passes
    (`p8-10-compat`).
  - `source-check` with `generated`, `schema` and `catalog`; `lint` with
    `go`, `backend-boundary` and `scripts`; `harness-contract SUITE=contract`
    (`p8-10-contract`), because the catalog loader's constant changed.
- **Noted, not changed.** The assembler's unit is keyed on the whole
  contract tree (821 files, 796 of them contracts), which it reads by
  design. P8-14's review looks at it with the others.

### 17.22 Row Runners Take Their Rows from the Plan (P8-11, done)

- **Decision (D69, approved with the plan).** The runtime hands the
  JavaScript row runner its unit's bindings in memory at launch; the runner
  reads neither the plan file nor the catalog.
- **What changed.**
  - **Bindings.** In graph v11 and plan v11 a Go, Vitest or shell binding
    states what its row selects (`selectors`): a Go row's tests, a Vitest
    row's exact full titles, a shell row's one operation. A Vitest binding
    also names its `project_id` and `file`. A Playwright binding states
    none.
  - **Handoff.** The runner's command names no row. The runtime writes the
    unit's bindings to an anonymous in-memory file and makes it the runner's
    standard input, the way it already passes the read list; one helper
    serves both.
  - **Runner.** `row-runner-cli.mjs` no longer imports the catalog loader,
    the verification contracts, selector resolution or the operation owner.
    Its module closure fell from 354 to 308 modules, and the directives it
    reaches now name two registry files instead of the contract tree, the
    verification contracts and nine registries. Any argument, or input that
    is not one runner's well-formed bindings, is a usage error.
  - **Keys.** No closure holds a catalog file. The planner no longer adds
    the selected owners' family manifests to a Go or Vitest closure, and
    `unit_inputs.planning_validated_paths` is deleted from the cache
    registry, its schema (v5, new in this phase) and the planner.
  - **Schemas.** `cartulary.harness_work_graph.v11` and
    `cartulary.harness_runtime_plan.v11` replace v10.
- **A second cause, found by the planner test.** After the runner change a
  web Vitest key still held 73 files under `contracts`, 69 of them the
  verification contracts, and the catalog's registries. `apps/web/e2e/restore.spec.ts` imports the browser facade,
  whose `fixture-process.mjs` imported the whole catalog facade for one
  function, and a workspace closure follows every import that leaves the
  workspace. The Go build context now has its own facade
  (`go_runner_build_context` in `tools/harness_helper_ownership.json`), and
  `fixture-process.mjs` imports only that.
- **The private recheck is gone.** The spec required a row-runner child to
  revalidate the catalog's metadata and resolve its selectors again before
  launching its adapter. It no longer does: public preflight and the complete
  catalog check own selector resolution, and a selector that no longer
  resolves when its unit runs fails its row as a missing result.
  `loadSelectedTestRows` left the catalog facade and stays as a contract-test
  seam beside `loadCatalogMetadata`, because it is the only way the tests
  reach overlap detection and metadata closure in a fixture checkout that
  holds one row's sources.
- **Limits.**
  - **Browser groups** still read the catalog. They are never reused, so no
    key is at stake; the step's title said every row runner, and it is every
    runner whose units are cached.
  - **Go units** lose their owners' manifests too, under the same rule, so
    every Go unit misses once.
  - **Contract files stay where code declares them.** Web keys hold 14: the
    clipboard contract and the timeline view schema, which workspace code
    declares, and the twelve the tests now declare. The other narrow keys hold
    the Mermaid and Slidev sources.
  - **Retained runs** planned before this step hold a v10 plan, which the
    retained-run readers no longer accept.
- **Effect.** Figures are from `p8-11-frontend2` and from
  `make cache-impact TARGET=check RANGE=HEAD~150..HEAD`, against the replay
  recorded after D66.
  - **Vitest keys.** The 12 narrowly keyed Vitest units hold 394 to 2,798
    files, down from 1,242 to 3,618. They hold 2 or 14 files under
    `contracts`, down from 796, and no catalog file.
  - **Change-sets.** 48 of the last 150 commits touch a catalog family and
    10 touch `contracts`; 43 of those now re-run fewer units, and no
    change-set re-runs more.

| Last 150 change-sets | After D66 | After P8-11 |
| --- | ---: | ---: |
| Invalidate every eligible unit | 2 | 1 |
| All change-sets: median work | 322 s | 266 s |
| All change-sets: 90th percentile | 5,010 s | 4,948 s |
| Tooling or contract change-sets: median | 34 units, 1,135 s | 29 units, 1,082 s |
| Product-roots-only: median | 24 units, 1,024 s | 24 units, 1,024 s |
| Invalidated units, summed | 8,302 | 7,532 |

  - **Single paths.** A change to the verification registry re-runs 18
    units (178 s) and a change to one catalog family 19 units (266 s): the
    Go tests that declare the catalog, the rows registered as row
    exceptions and two boundary checks. The only Vitest unit among them is
    the font-bundle row, which is registered as `whole_repository`.
- **Validation.**
  - **Rows in cold mode, confined.** `p8-11-frontend2`: `frontend-unit`, 16
    units and 757 rows, pass in 88 s. `p8-11-go3`: the planner and runtime
    rows (`work_graph_planner`, `native_runtime`), pass.
  - **The burn-down the plan expected.** The first cold run
    (`p8-11-frontend`) failed 7 of 757 rows with a refused read: six test
    files read contract files that only the runner's whole-tree declaration
    had made readable. Each now declares its files beside the read (seven
    files and one directory, in `apps/web` and `packages/report-renderer`).
  - **Shell rows.** `p8-11-contract2`: `harness-contract SUITE=contract`
    passes; its nine shell-row units ran through the runner on bindings from
    the plan. The first run (`p8-11-contract`) failed two units because two
    Node readers still named plan v10; both are fixed.
  - **Tests.** The planner asserts, on the real checkout, that a Vitest unit
    can read no catalog file and no verification contract, and that every
    binding carries its row's selection. The runtime asserts the handoff
    over a stand-in Node binary, and that a browser group and a unit without
    rows are given nothing. A Node contract test covers the runner's twelve
    refused inputs.
  - **Checks.** `make generate`; `source-check` `generated`, `schema` and
    `catalog`; `lint` `go`, `scripts`, `types` and `frontend`.
- **Not done.** No full `check`, `ci` or `release-check` ran. The Go suites
  other than the two rows above have not re-run since their keys changed;
  the `check` after P8-14 is the first run that confines every Go unit to a
  closure without its catalog family.

### 17.23 Object-Store Startup Means First Contact (P8-12, done)

- **Decisions (D71 and D74, approved with the plan).** An owned object-store
  container has started at first contact, and a harness self-test reports a
  fixture failure in the fixture's class.
- **What the retained failure also showed.** Re-read for this step,
  `p8-3c-backend-integration-01` holds two more facts.
  - **The container could not be stopped either.** The start span is 130.5 s:
    0.4 s of startup, the 120 s window and the whole 10 s cleanup bound. The
    suite ended with its physical settlement unresolved.
  - **The cleanup outcome was the container's.** `cleanup_outcome=failed`
    did not mean a probe object: an owned lane overwrote the probe's cleanup
    outcome with its container's. No probe object existed.
- **First contact (G95).**
  - **Definition.** Contact is the first connection the readiness client
    obtains to the mapped endpoint under the fixture's TLS identity, seen
    through the HTTP client's connection trace; an answer counts as well. A
    TCP connection alone does not: where a proxy accepts for a published
    port, it succeeds although the store never listened.
  - **The wait.** A startup attempt polls one read-only list request every
    500 ms for at most 30 s. It mutates nothing and does not judge the
    answer, so a store that answers with an error has started.
  - **The bound.** Of 16,812 retained service scopes, 778 started an owned
    store. Each was ready 2.7 to 5.6 s after its container started (median
    3.0 s, 99th percentile 4.0 s), which bounds first contact from above.
    30 s is five times the slowest.
  - **No contact.** The attempt fails, the container is abandoned, and the
    existing second attempt replaces it. A terminal rejection, a
    cancellation or a container that cannot be proved settled ends startup
    with no replacement. Two attempts without contact end startup as
    `infra/service_readiness_timeout` after 2 of 2 attempts, in about 60 s
    where the old path took 130 s.
  - **Abandoning a lane.** A lane that fails before it is published, at
    first contact, in the readiness window or at the broker's probe-bucket
    admission, is terminated with no graceful stop, as a failed PostgreSQL
    start already is. A published store keeps its 10 s.
  - **The 120 s window** and its rule against replacement are unchanged and
    begin at first contact.
- **Readiness diagnostic v2 (G95).**
  - **Two facts.** `store_contact` says whether the client ever obtained a
    connection (`made` or `never`). `store_listener` says whether a socket
    listened on the store's port inside an owned container (`present`,
    `absent` or `unavailable`), read from the container's socket table
    before the container is removed. Together they tell a store that never
    listened from a published port that did not reach it.
  - **Two cleanups.** `cleanup_outcome` is the probe object and namespace
    only; `lane_cleanup_outcome` is the container.
  - **A stuck container cannot hold the failure.** The container library
    waits for a command's output with no deadline, and the container asked
    may be the stuck one. The listener read runs beside its own 2 s bound and
    reports `unavailable` when the bound ends first.
  - **A new phase.** `first_contact`; the diagnostic is now retained for a
    startup that ends without contact as well.
  - **A replaced container.** A successful second attempt leaves no failure,
    so the first attempt's record in the scope's startup summary keeps the
    bounded diagnostic text as its message, and the summary counts the
    retry.
- **Fixture failures keep their class (G98).**
  - **Envelope v5.** `cartulary.harness_test_failure.v5` admits the fixture
    broker as a setup source (`harnessfixtures`, stage `acquire`), the
    `infra` reasons `service_start_error` and `preflight_error`, and the
    service `fixture` for a failure that concerns no single service. Only
    that source may state them.
  - **The helper.** `testfailure.FailAcquisition` maps the broker's typed
    failure. The broker's failure now names the service its validated
    service scope names.
  - **The self-test.** `TestNativeFixturePhysicalLifecycle` uses it at its
    three acquisitions. It is the one harness self-test that acquires
    service fixtures through the broker.
- **Limits.**
  - **The cause of the original failure is still unknown.** Nothing here
    explains it; the next occurrence states both facts.
  - **Not every class.** The envelope keeps the infrastructure and
    interruption reasons. A configuration, artifact or timing failure of an
    acquisition is still `harness/fixture_error`, because the Go adapter
    settles every setup envelope as exit `3`.
  - **"Listened", not "answered".** 17.20 planned a fact for whether the
    store answered inside the container. The socket table says whether it
    listened, and needs no TLS client in the image.
  - **Attempt durations grew.** A startup attempt now includes first
    contact: 2.8 s where it was 0.4 s. Time to a ready store is unchanged.
  - **Keys.** `testfailure`, `suiteservices` and `s3test` are imported by
    most service-backed test packages, so those Go units miss once.
  - **A replacement is recorded, not announced (G99).** The service scope
    counts the retry and keeps the first attempt's reason. No run summary,
    `explain-run` section or terminal line reports it, so a store that often
    needs its second attempt could go unnoticed in passing runs.
- **Validation.**
  - **A fake container.** No contact fails the attempt and creates exactly
    one replacement; two containers without contact fail startup after 2 of
    2 attempts with the first-contact diagnostic; contact followed by
    failing probes runs the window with no replacement; a terminal failure
    or an unsettled container is not replaced; an abandoned lane gets no
    graceful stop and a published store keeps its own.
  - **The wait itself.** With a fake client, no contact expires the bound
    and is replaceable; a connection is contact whatever the answer; an
    identity rejection and a cancellation are terminal; the readiness
    window keeps the lane's contact.
  - **A seeded acquisition failure.** A broker failure of
    `infra/service_readiness_timeout` on the object store, put through the
    Go row adapter, settles its row as that class and reason with exit `3`.
    It is seeded at the adapter, not in the real row.
  - **Rows in cold mode.** `p8-12-unit-browser2` (6 rows),
    `p8-12-unit-evidence2` (4 rows) and `p8-12-unit-rows2` (1 row) pass.
    The first evidence run (`p8-12-unit-evidence`) failed one row: a guard
    refuses the word "endpoint" anywhere in a retained scope, and the
    contact fact was first named `endpoint_contact`.
  - **Real stores.** `p8-12-integration`: the lifecycle row (67 s) and the
    two object-store integration rows pass. Its three owned stores made
    first contact in one attempt each, 2.8 s after startup began.
  - **Stress.** `p8-12-stress`: the lifecycle row passes 10 of 10
    repetitions beside the mixed synthetic load, 144 to 152 s each. Its 20
    owned stores made first contact in one attempt each, in 3.1 to 3.3 s.
  - **Contract suite.** `p8-12-contract`: `harness-contract SUITE=contract`
    passes.
  - **After the last two edits.** The listener bound and the probe-bucket
    abandonment came after the stress run. `p8-12-unit-browser3` (the two
    object-store unit rows and the service-broker row) and
    `p8-12-integration2` (the lifecycle row, 62 s, and the two object-store
    integration rows) pass. The stress run was not repeated: both edits are
    on failure paths that a passing run does not reach.
  - **The listener fact, by hand.** In a throwaway container of the pinned
    image the socket table shows no listener at start and two by 3 s. No
    test owns a real store in-process, so this is not automated.
  - **Checks.** `make generate`; `source-check` `generated`, `schema` and
    `catalog`; `lint` `go`; `make lint-markdown`.

### 17.24 One Go Package Provider (P8-13, done)

- **Decision (D70, approved with the plan).** One shared package takes a
  small source view: the planner passes its snapshot, the artifact store a
  view over the working tree.
- **The provider.** `internal/testutil/gopackages` owns four things.
  - **The questions.** `go list` for one package in one build variant, and
    `go env` for the effective settings.
  - **The kept answers.** One file per tool and view, in a directory its
    caller names.
  - **The validity rule.** A signature of everything an answer was made
    from, checked against the caller's view before the answer is used.
  - **Composition.** The import closure of the selected packages, with
    their tests when asked.
- **The views.**
  - **Snapshot.** The planner's view: each file is its snapshot entry.
  - **Working tree.** The store's view: every file on disk, by content. It
    reads each file once, so the digests a key takes are those the answers
    were checked against.
- **What was deleted.**
  - **The store's derivation and memo.** `artifactstore/keymemo_linux.go`
    (373 lines), the `go list -deps` call, the store's own `go env` call and
    the memo sweep in collection.
  - **The planner's own.** Its question to the Go command, its signature
    and its kept answers, which were part of the source-scan memo. That
    memo is now v5 and holds only file scans.
- **The rule is the stricter of the two.** Each derivation covered something
  the other did not; the provider covers both.
  - **From the store.** The Go configuration files (the workspace files the
    environment lets the Go command read, the toolchain's `go.env`, the
    user's `GOENV` file), the vendored module list, and the settle margin: an
    answer made from a file that changed within two seconds of the question
    is not kept.
  - **From the planner.** Answers per package, so one changed package asks
    about one package.
  - **The tool's identity.** The resolved executable and 30 variables that
    decide an answer. The search path counts only while it chooses cgo's
    default.
- **The equality gate.** Before the old path was deleted, the old
  derivation ran beside the provider for every registered Go producer on the
  repository.
  - **Closures.** 11 producers, 8,307 files, equal three times: with no
    kept answers, with kept answers cold, and with them warm.
  - **Settings.** Equal for each.
  - **Keys.** 16 keys (8 binaries, 7 Go tools, the embedded web assets)
    equal the old key functions' keys.
  - **How it ran.** As a direct `go test` with the checkout named in the
    environment, not through Make: the store's row is not a whole-repository
    row. The gate file is deleted with the old derivation.
- **What stays as tests.**
  - **Against the Go command.**
    `TestBuildClosuresEqualTheGoCommandsDependencyList` compares the
    provider's closure with `go list -deps` for all 11 registered builds. A
    module layout the provider's rule does not follow fails there.
  - **Planner against store.** `TestRuntimeBinaryInputsMatchTheBuildKey`
    checks the 5 runtime binaries: every build file the snapshot holds is a
    unit input, and every Go file among the unit's binary inputs is built.
    The server's build reads 1,707 snapshot files and 6 generated ones.
  - **The provider itself.** Six tests on fixture modules with a Go command
    that records each call.
- **Other changes.**
  - **Tools and the embedder.** Their keys take kept answers too, and they
    ready the toolchain before their own first Go command. The launcher
    readies it ahead only for the renderer and the release inventory.
  - **Composition.** An import is followed when its path is under the
    module being built or under the root module. A nested module built in a
    checkout with no root module is followed by its own path.
- **Effect.**
  - **One file each.** The store keeps one answers file (0.9 MB) where it
    held 57 memo files (8.6 MB) for 9 binaries; the planner keeps one
    (1.0 MB).
  - **A warm key.** 11 ms for the harness runtime and about 50 ms for the
    server, with no Go command.
  - **Cached one-row slice.** 0.55 s end to end, the median of five warm
    runs (target 0.8 s; 0.56 s in 17.17).
  - **Planning `check`.** `cache-impact` plans the whole graph in 1.1 s end
    to end.
- **Limits.**
  - **Two directories.** D70's amendment said one kept-answer store. It is
    one rule and one format, kept in the graph cache for the planner and in
    the store for build keys, each by view.
  - **A test file re-lists its package.** A package's tests are part of its
    answer, so a changed test file asks the Go command about that package
    once. The build key does not change.
  - **Every binary and Go tool built once more.** Each producer's own
    source is a key input, and three producers changed.
  - **Unit keys.** `cache-impact` for this step's 19 files: 22 of the 331
    cached units of `check` hold one, 288 of 5,758 unit-seconds. They are
    the harness rows, the whole-repository rows and the rows that declare
    the catalog family.
  - **Old memo files.** Removed from this checkout's store. Another
    checkout keeps its `memo/go-binary` files, which nothing reads, until
    `make distclean`.
  - **Not measured.** The unchanged `check` (62 s before). It needs two
    full runs, and the protocol schedules one `check` after P8-14.
- **Validation.**
  - **Rows in cold mode.** `p8-13-unit` and, after the last test was added,
    `p8-13-unit2`: the provider row, the artifact-store row and the planner
    row pass. `p8-13-runtime`: the native-runtime and scheduler rows pass.
  - **Built binaries.** `p8-13-server-process` and
    `p8-13-operator-process`: one process row each, which build and run the
    server and operator binaries, pass.
  - **Contract suite.** `p8-13-contract`: `harness-contract SUITE=contract`
    passes.
  - **No refused read** in any of these runs.
  - **Checks.** `make generate`; `source-check` `generated`, `schema` and
    `catalog`; `lint` `go`; `make lint-markdown`.
  - **Failures on the way.** The first `make generate` refused the new
    catalog row, which was out of order; the first `lint` refused one
    unformatted file.

### 17.25 Closure Origins and the Reads Audit (P8-14, done)

- **Decision (D73, approved with the plan).** A directive is audited by
  leaving it out and running the affected units inside the boundary. A
  redundant directive is reported, not gated.
- **Origins (G97).**
  - **One each.** Every member of a closure has one origin: the first
    contributor that brought it, in composition order. There are 13 kinds,
    from a selected package to a reads directive. Directives are followed
    last, so a directive's origin holds what it adds.
  - **In the plan.** Plan v12 records them beside each closure as runs over
    its members (`cache_origins`). No origin is part of a key.
  - **In the reports.** `cache-impact` v2 states the origin of each changed
    path and, for a change-set, the work each origin accounts for. The cache
    explanation v2 states them for each missed unit's changed paths.
  - **On the repository.** Of 316,000 closure members across the units of
    every Go and Vitest row, 30,487 have a reads directive as origin.
- **The audit (`make reads-audit`, TH-HARNESS-REQ-877).**
  - **Planning half.** It plans every Go and Vitest row, then plans again
    with each directive path left out. A path is `unobeyed` (no closure
    follows it), `redundant` (no closure changes) or a `candidate`. All 155
    paths take 4 s.
  - **Running half.** `RUN=1` runs the candidates' units with the paths left
    out. A unit that passes does not read the path; a unit refused a file
    under it does.
  - **Rounds.** A unit stops at its first refusal, so each round leaves out
    only the undecided paths, until a round decides nothing.
  - **Selection.** `DIRECTIVES` names paths on the command line and `INPUT`
    in a file: a command-line value is limited to 500 characters.
  - **Unconfined units.** The report counts the units outside the boundary
    that a path would widen. No audit run can confine them.
  - **Never automatic.** It is a public command with no aggregate, preset or
    gate, and a finding fails nothing.
- **Two defects in the refusal line, found by the audit.** A refused unit
  gets a `[READ-BOUNDARY]` line that names the denied file. It named only
  absolute paths found in the unit's own output.
  - **Paths relative to the checkout.** Go's rooted opens print
    `openat tools/toolchain_pins.json: permission denied`. Such a path is now
    named when it is a file of the source snapshot.
  - **Vitest tests.** A refused read inside a test went to the row runner's
    failure details and nowhere else, so the unit failed as a plain product
    assertion with no boundary line. The line now reads those details.
- **The one-time review.** The audit ran over the whole repository:
  `p8-14-audit-final` (five rounds, 705 s), then `p8-14-audit-rest3` (five
  rounds, 352 s) for the 20 Vitest paths the first could not decide before
  the refusal line read the row runner's details.
  - **Findings.** 155 paths: 86 candidates, 52 redundant, 17 unobeyed.
  - **Verdicts.** Of the 86 candidates, 65 are needed, 21 unused and none
    inconclusive.
  - **Nothing is stale.** The code beside all 21 `unused` paths was read.
    - **14 Go paths** are real reads on a path only an unconfined row or
      the tool itself takes: the renderer's installed-sandbox test, the
      recovery integrity test, the object-store probe run as a tool.
    - **5 Vitest paths** are compiler and package configuration
      (`tsconfig.json` and the like). The tests pass without them because
      the bundler tolerates a missing file; the results still depend on
      them.
    - **2 Vitest paths** are the registry readers of G100 below.
  - **Redundant and unobeyed paths stay.** They declare reads the code
    makes; the files are held for another origin, or the code runs only in
    whole-repository rows and unconfined units.
  - **Six directives carry the breadth.** Each sits in a helper that about
    130 units import and few of them read:

    | Directive | Names | Units widened | Units that read it |
    | --- | --- | --- | --- |
    | `referencetest/portable.go` | 164 files of reference-pack fixtures | 118 | 4 |
    | `golden/golden.go` | 102 golden files | 128 | 4 |
    | `fixtures/fixtures.go` | 13 fixture files | 134 | 61 |
    | `reference_data/testsupport/entra_expectations.go` | 9 files | 139 | 2 |
    | `reference_data/testsupport/windows_fixture.go` | 1 file | 132 | 2 |
    | `reference_data/testsupport/dataset_fixture.go` | 1 file | 130 | 4 |

  - **Their measured cost is zero.** None of the last 150 commits touched
    any file these six name, so splitting those helpers would narrow about
    130 keys each and save nothing the history shows.
  - **What the history does show.** `cache-impact` over the last 150 commits,
    by origin, counts the estimated work of the units that hold a changed
    path through each origin (at most eight origins a commit):

    | Origin | Unit-seconds | Commits |
    | --- | --- | --- |
    | Imported package | 178,304 | 45 |
    | Reads directive | 38,431 | 67 |
    | Workspace import | 26,492 | 41 |
    | Service path | 23,999 | 7 |
    | Runner | 15,302 | 24 |
    | Whole snapshot | 7,730 | 89 |

  - **The costly directives are not the broad ones.** Five paths account
    for 35,075 of the 38,431 unit-seconds:

    | Directive | Names | Unit-seconds | Commits | Read by |
    | --- | --- | --- | --- | --- |
    | `tools/harness/execution/operations.mjs` | `tools/harness_work_graph_owner.json` | 16,153 | 25 | 0 of 7 units |
    | `internal/testutil/childenv/childenv.go` | `tools/harness_environment_registry.json` | 6,580 | 25 | 1 of 7 |
    | `internal/modules/extensions/contract_test.go` | `tools/test_families` | 5,825 | 46 | 1 of 3 |
    | `internal/testutil/childenv/childenv.go` | `tools/task_surface_manifest.json` | 3,685 | 14 | 3 of 7 |
    | `tools/harness/contract/runtime-binary-registry.mjs` | `tools/execution_topology_manifest.json` | 2,832 | 4 | 0 of 12 |

  - **A new gap (G100).** The first and last rows are registry readers the
    JavaScript row runner's module closure reaches and no Vitest unit runs.
    Narrowing them means giving the runner import paths that do not reach
    those modules, as P8-11 did for the catalog. The owner approved it the
    same day and P8-15 closed it (17.26).
  - **Decision.** No directive is narrowed or removed in this step, so no
    key changes.
  - **The directory names.** 30 paths name a directory, 23 distinct: 22
    candidates, all needed or unused as above, 7 redundant and 1 unobeyed.
    The three that name the whole `contracts` tree are each followed by one
    unit.
- **Limits.**
  - **`unused` means unused by confined units.** A path only an unconfined
    unit or a tool run reads looks unused. The unconfined count says when a
    unit outside the boundary follows it; a tool's own run is not counted.
  - **A refusal the unit hides.** A test that swallows a permission error
    and fails with its own message leaves no refusal, and its path stays
    `inconclusive` unless it is the only one its unit lacks.
  - **Retained runs.** Plans before this step are v11, which the
    retained-run readers no longer accept.
  - **A full audit costs about a `check`.** Twelve minutes here.
  - **One reference escaped the schema cutover.** The harness binary's
    JavaScript wrapper still validated `cache-impact` against v1. No test
    runs the real command, so the first real `make cache-impact` failed and
    showed it.
  - **A direct-run flake, not from this step.** Run with `go test` outside
    the harness, the nested foreign-owner case of the runtime's process
    lifecycle test fails about half the time. It passes in every harness
    run retained. Not investigated.
- **Validation.**
  - **Planner.** Every closure member has one origin and the origins add up
    to the closure, for Go, Vitest and operation units; a declared module's
    imports take its directive as origin; a path the closure already holds
    is redundant, one in code nothing compiles is unobeyed, and a plan that
    leaves a path out changes only the closures that follow it.
  - **Audit.** With a fake planner and runner: a dry audit runs nothing; a
    run decides unused, needed and inconclusive, runs undecided paths again,
    decides a refused unit's only missing path, and forwards none of its own
    inputs; usage errors start nothing.
  - **Refusal line.** A checkout-relative source is named, a path relative
    to another directory is not, and a row runner's recorded refusal is
    named without its stack.
  - **Rows in cold mode.** `p8-14-unit3`: the audit, planner, native-runtime,
    stress, artifact-store and provider rows pass. `p8-14-unit` failed one
    row on the way: a plan fixture lacked the new `cache_origins`.
  - **Contract suite.** `p8-14-contract` passes.
  - **Checks.** `make generate`; `source-check` `generated`, `schema` and
    `catalog`; `lint` `go`, `scripts` and `types`; `make lint-markdown`.
  - **The planned `check`.** `p8-14-check01`, in cold mode with basic
    diagnostics: 385 of 386 units and all 1,905 rows passed in 433 s (447 s
    for `p8-d67-check01`), and no unit reported a refused read.
    - **The one failure was a stray file.** `harness.environment_registry_check`
      failed because a direct `go build` during this step left a
      `harnessruntime` binary in the checkout root, which the check read as
      product code. With the binary removed the check passes alone
      (`p8-14-surface`). The full `check` was not repeated.
    - **The real reports.** `make cache-impact` over the last 150 commits and
      `make explain-run DETAIL=cache` between two retained runs both print
      origins.
    - **After the last edits.** `lint` with `go`, `scripts` and `types`, and
      `p8-14-contract2`, pass.

### 17.26 Facades That Widened Vitest Keys (P8-15, done)

- **Decision.** The owner approved the fix for G100 on 2026-11-29, when the
  reads audit reported it.
- **The cause was two facades, not the runner alone.**
  - **The browser facade.** `apps/web/e2e/restore.spec.ts` imported
    `tools/harness/browser/index.mjs` for the fixture process. The facade
    also re-exports the review forwarder, which imports `operations.mjs`,
    which reads `tools/harness_work_graph_owner.json`. A workspace closure
    follows every import that leaves the workspace, so all seven web Vitest
    units held the graph owner.
  - **The contract facade.** `tools/harness/contract/index.mjs` re-exported
    one function of `runtime-binary-registry.mjs`, which reads
    `tools/execution_topology_manifest.json`. The row runner imports that
    facade, and so does `frontend-publication.mjs`, which
    `apps/web/e2e/support/runtime/frontendBuild.ts` imports. All twelve
    Vitest units held the topology.
- **What changed.**
  - **The spec imports the module it uses.** `restore.spec.ts` imports
    `tools/harness/browser/fixture-process.mjs`, as the other web files
    import their harness modules. The facade's type declarations were only
    the fixture process's and moved to `fixture-process.d.mts`.
  - **The contract facade re-exports no registry reader.** Its two users,
    the execution-topology loader and the catalog loader, import
    `runtime-binary-registry.mjs` themselves.
- **Effect.**
  - **The two registries.** A change to either file re-ran 7 to 12 Vitest
    units, 646 to 731 unit-seconds. It now re-runs none: `cache-impact` for
    both files lists 16 units and 117 unit-seconds, all whole-repository
    rows, registered-root operations and one Go directive.
  - **Replayed.** Over the last 150 commits the two directives accounted
    for 18,985 unit-seconds in 29 commits.
  - **Web closures.** The harness modules the web workspace reaches fell
    from 330 to 316.
- **Limits.**
  - **316 harness modules remain in web Vitest keys.** They come from the
    Playwright specs and support under `apps/web/e2e`, which no Vitest unit
    runs: a workspace is held whole, and everything its files import
    follows. `workspace_import` accounts for 26,492 replayed unit-seconds
    over 150 commits. Narrowing it needs a rule for which workspace files a
    Vitest unit can load, which is a closure change, not an import fix. Not
    planned.
  - **Every Vitest unit misses once.** The closures of all twelve changed.
- **Validation.**
  - **The planner.** Its real-repository test now requires that a web
    Vitest unit hold neither registry nor either reader. With the facade's
    re-export put back the test fails; the row passes (`p8-15-planner`).
  - **Vitest units.** `p8-15-frontend-unit`, in cold mode: all 16 units and
    757 rows pass, with no refused read.
  - **The restore spec.** `p8-15-restore`: one browser row of
    `restore.spec.ts`, which starts the fixture process through the new
    import, passes.
  - **Contract suite.** `p8-15-contract` passes.
  - **Checks.** `make generate`; `source-check` `generated`, `surface` and
    `catalog`; the whole of `make lint` (`p8-15-lint`), which type-checks
    the frontend and checks its import boundary; `make lint-markdown`.
  - **Not run.** `check`, `ci` and `release-check`; P8-8 runs them.

### 17.27 Validation and Handoff (P8-8, done)

P8-8 validated Phase 8 under the Section 9 protocol (`CARTULARY_OUTPUT_MODE=ci`,
basic diagnostics, cache off, sequential) on the Phase 8 tree over
`93410c90b`, which the owner committed afterwards as `f67cebedb`, and
measured the everyday metric D55 defines.

- **Runs.**

  | Run | Result | Graph | Notes |
  | --- | --- | ---: | --- |
  | `p8-8-check01`, `-check02` | Pass | 427 s, 429 s | 386 units, 1,905 rows; 65 MB roots |
  | `p8-8-ci01` | Fail | 1,177 s | Every row passed; one operation failed (G101) |
  | `p8-8-ci02`, `-ci03` | Pass | 1,179 s, 1,178 s | 519 units, 2,661 rows; 95 and 97 MB roots |
  | `p8-8-release01` | Pass | 428 s | 7 release rows and the SeaweedFS gate |

- **The everyday metric (D55, G63).** Normal cache mode, after a warm-up
  (`p8-8-probe-warm`); each change is one comment line, reverted after its
  run.

  | Probe | Graph | Units re-run | Target |
  | --- | ---: | ---: | --- |
  | Unchanged (`p8-8-probe-unchanged`) | 62 s | 0 of 332 | |
  | Leaf module, `internal/app/operator` (`p8-8-probe-leaf2`) | 167 s | 25 | ≤ 300 s, met |
  | Hub module, `internal/modules/assessments` (`p8-8-probe-hub`) | 386 s | 148 | ≤ a full `check`, met |
  | Tooling only, `internal/testutil/harnessplan` (`p8-8-probe-tooling`) | 64 s | 15 | |

  - **Distribution.** Over the last 150 commits, 1 invalidates every unit
    and 53 invalidate none; the median re-runs 266 s of estimated work.
  - **A leaf is rarer than the name suggests.** Of seven product files tried
    with `cache-impact` before choosing, five reach 125 to 170 units, because
    the application links their packages. The operator assembly reaches 25.
- **G101, found by the first `ci`.**
  - **What failed.** `harness.release_inventory_artifacts`, and with it the
    SBOM and license-report operations, which wait on it.
  - **Cause.** The inventory lists Go dependencies with VCS stamping left
    on, so the Go command asks Git for the checkout's state. The unit is
    cache-eligible and so confined, and the boundary refuses Git's directory.
    `ci` had not run since P8-3b enforced the boundary; `check` does not
    hold these rows.
  - **Fix.** The inventory's Go commands stamp no VCS state. Git state was
    never an input of the inventory, and no key holds it.
  - **Proof.** The three release-inventory rows pass alone
    (`p8-8-inventory`), then both `ci` runs and `release-check`.
- **G74.** No run reported a changed local file.
- **Pairs.** `explain-run DETAIL=performance COMPARISON=equivalent` finds
  each pair compatible: the `check` runs differ by 1.7 s and the `ci` runs by
  1.5 s.
- **No refused read** in any passing run.
- **Two failures were the session's own.**
  - **`p8-14-check01`.** A stray binary in the checkout root (17.25).
  - **`p8-8-probe-leaf`.** The probe's comment line was appended without the
    blank line `gofmt` requires, so the format check failed. The edit was
    corrected and the probe rerun.
- **What Phase 8 leaves.**
  - **Keys are what a unit can read.** A Landlock boundary confines every
    cache-eligible unit to its closure (P8-3). Closures come from the Go
    command and from declared reads; the blanket inputs are gone.
  - **One reader of the Go command.** The planner and the artifact store
    share one package provider (P8-13).
  - **Every key explains itself.** Each closure member has an origin, and
    `cache-impact`, the cache explanation and `reads-audit` report it
    (P8-1, P8-14).
  - **The numbers.** The share of commits that re-run everything fell from
    66 of 150 to 1, and the median change-set from 3,869 s of estimated work
    to 266 s.
- **Open or not done.**
  - **Phase 8 is one commit.** The owner committed the whole tree, 965
    files, as `f67cebedb` after this handoff was written. Its message,
    "Expand docs pipeline coverage and refresh generated artifacts", does not
    name Phase 8; this line is the pointer.
  - **G99.** A replaced object-store container is recorded, not announced.
    Unscheduled.
  - **Web Vitest keys hold 316 harness modules** that only Playwright files
    import (17.26). It needs a closure rule; not planned.
  - **Six helper directives** widen about 130 keys each and cost nothing in
    the last 150 commits (17.25). Recorded for the owner.
  - **Retention, applied.** The owner confirmed the prune on 2026-11-29.
    It removed 206 roots (13.5 GiB), all for budget and 4 to 6 days old,
    and left 29.9 GiB in 2,246 roots; a second preview removes nothing.
    - **What went.** Runs of Phases 4 to 6. 123 of them are cited by name in
      this tracker's earlier sections; their figures stay here, the roots
      do not. Current readers could not read them: their plans predate
      v12.
    - **What stayed.** Every Phase 7 and Phase 8 root, and the five newest
      of each target.
    - **Nothing is pinned.** A run to keep past the budget goes in
      `.cartulary/test-results.pins`.
  - **Retained runs before P8-14** hold plan v11 and cannot be read by the
    retained-run readers.
  - **A direct-run flake.** One nested-lifecycle case of the runtime tests
    fails about half the time under plain `go test`; it passes in the
    harness. Not investigated.
- **Handoff checklist for the next session.**
  - Read this section, Section 3 and the open rows of Section 4.
  - Use `make cache-impact` before a change and
    `make explain-run DETAIL=cache` after a run to see what re-ran and why.
  - Run `make reads-audit` after adding or moving a reads directive; a full
    audit run costs about a `check`.
  - Do not build a command package with a bare `go build` in the checkout
    root: the binary joins the source snapshot.
  - Keep measurement runs sequential, and record every run ID used as
    evidence in Section 11.

## 18. Phase 9 Plan — Boundary Coverage, Diagnosis and Web Closures

Status: proposed and approved by the owner as recommended on 2026-11-29
(D75, 18.5). P9-0 (18.8), P9-1 (18.9), P9-2 (18.10), P9-3 (18.11), P9-4
(18.12), P9-5 (18.13) and P9-7 (18.14) are done. P9-6 stopped at its gate
(18.15); the owner chose the root fix for G111, done in 18.16, and the
workspace split stays open. P9-8 validated the phase and handed it off
(18.17).

Phase 8 closed with every run passing (17.27). Its handoff left open items,
and its last `ci` found a defect that step validation could not have found.
Traced, they are seven gaps. One item needed no work: the owner committed
the Phase 8 tree as `f67cebedb`.

### 18.1 Findings

Evidence: the retained plans of `p8-8-ci03`, `p8-8-check01` and
`p8-8-release01`, the failure in `p8-8-ci01`, `cache-impact` over the last 150
commits, and source inspection.

- **Units `check` does not hold.** `ci` plans about 100 cacheable, and so
  confined, units that `check` lacks: 93 Go, 7 Vitest and 2 operations, about
  2,400 unit-seconds of estimated work. P8-3b changed what each may read,
  and none ran until P8-8. `release-check` adds one more.
- **The refusal was invisible.** G101 reached its run as
  `harness/tool_diagnostic_failure` with no `[READ-BOUNDARY]` line. Go
  printed only Git's exit status, and the line depends on the unit printing
  a permission error.
- **No rule stops the next one.** "No VCS stamping" lives in individual
  commands: the artifact store's builds, the package-recovery helper and now
  the inventory. The pinned Go environment sets no flags.
- **Web Vitest keys.** `apps/web/e2e` holds 589 files: 162 Playwright specs
  and 34 Vitest tests. Its files import 316 harness modules, and a Vitest
  unit holds its whole workspace and everything any file in it imports.
  - No file under `e2e` imports `src` by a relative path, and none under
    `src` imports `e2e`.
  - Imports that leave the workspace account for 26,492 replayed
    unit-seconds over the last 150 commits, in 41 of them.
- **The intermittent test is a real race.** A nested graph that rejects the
  scope's owner hangs up at once. The scope may by then have counted it as
  registered, and records its hang-up as a scope error. Which happens
  depends on timing (`harnessruntime/nested_linux.go`).
- **G99.** A replaced object-store container is in its service scope and
  nowhere else.
- **The probes.** Two Phase 8 runs failed on the session's own edits: a
  stray binary in the checkout root and a probe edit that was not
  formatted. The four probes are a hand procedure.
- **Not reopened.** Five of seven product files tried as a leaf probe reach
  125 to 170 units. That is the hub-module cost the owner accepted (D55,
  G78); the probes stay inside its target.

### 18.2 Gaps

| ID | Gap | Areas | Step | Priority |
| --- | --- | --- | --- | --- |
| G102 | Step validation never runs the confined units outside `check` | Machine inputs, implementation, documentation, tests | P9-1 | High |
| G103 | A refusal the unit does not print leaves no evidence | Specification, implementation, tests | P9-2 | High |
| G104 | No single rule keeps Go commands in units from asking Git | Specification, machine inputs, implementation, tests | P9-3 | Medium |
| G105 | Web Vitest keys hold 316 harness modules only Playwright files import | Specification, implementation, machine inputs, tests | P9-6 | Medium |
| G99 | A replaced container is recorded, not announced | Specification, implementation, schema, tests | P9-4 | Low |
| G106 | Nested registration records a scope error for a peer that rejected the scope | Specification, implementation, tests | P9-5 | Medium |
| G107 | The everyday probes are a hand procedure | Implementation, task surface, documentation | P9-7 | Low |
| G108 | The tracker contradicted the repository after `f67cebedb` | Documentation | P9-0 | Medium |

#### G102 — Confined units outside `check`

- **Remediation.** A named selection for the confined units `check` does
  not hold, derived by the planner from the catalog and the aggregates, not
  listed by hand. The tooling instructions and the test-operations skill
  name it as the targeted check for any change to closures, the boundary or
  unit launch.
- **Rationale.** The targeted-check rule worked as written; no targeted
  selection existed for this class.
- **Long-term benefit.** A boundary or closure change is proven on every
  confined unit in minutes, without a `ci`.
- **Compatibility and migration.** Additive.
- **Risk if unresolved.** The next closure change repeats G101: a defect
  found by the phase's last run.
- **Validation.** The selection plans exactly the cacheable units of `ci`
  that `check` lacks; with the inventory fix reverted, it fails.

#### G103 — Invisible refusals

- **Remediation.**
  - **Hint.** A confined unit that fails and names no refused file gets a
    line that says so and gives the command below.
  - **Diagnostic run.** An explicit input runs an exact row or operation
    selection outside the boundary. Such a run never reads or records the
    cache, is marked in its manifest, and is refused by aggregates and by
    release evidence.
- **Rationale.** The kernel here gives no signal for a refused read:
  Landlock audit needs Linux 6.15 and the host runs 6.6. The only exact test
  is the same unit outside the boundary.
- **Long-term benefit.** "Did the boundary cause this?" is one command,
  not a reading of tool source.
- **Compatibility and migration.** An additive input; a manifest schema
  bump.
- **Risk if unresolved.** Boundary failures read as tool or product defects.
- **Validation.** A unit that swallows a refusal fails confined, gets the
  hint, and passes in the diagnostic run; an aggregate with the input is a
  usage error; release evidence refuses such a root.

#### G104 — One rule for VCS stamping

- **Remediation.** The pinned Go environment carries `-buildvcs=false`, so
  every Go command in every unit and build inherits it. A tool that sets
  `GOFLAGS` itself extends the pinned value. Per-command flags that only
  repeat the pin are removed.
- **Rationale.** Git state is in no key. The invariant belongs where every
  Go command gets it, not in each caller.
- **Long-term benefit.** A new tool cannot reintroduce G101.
- **Compatibility and migration.** Every Go binary key and every unit key
  changes once, because the pins are in both.
- **Risk if unresolved.** The class recurs in `ci`-only code with an opaque
  message.
- **Validation.** A fixture unit that runs `go list -deps` of a command
  package passes confined with no flag of its own; the effective settings
  show the flag; the G102 selection passes.

#### G105 — Web Vitest closures

- **Remediation.** `apps/web/e2e` becomes its own workspace package, in
  place. The planner rule becomes: a workspace holds what lies beneath its
  root outside any workspace nested in it. The e2e support tests move to
  that package's own Vitest project.
- **Rationale.** The workspace is the planner's unit of closure, and the
  import-boundary check already forbids relative imports between
  workspaces. Splitting along a line no import crosses needs no new closure
  rule for Vitest.
- **Long-term benefit.** A harness module change re-runs the e2e support
  tests that import it, not every web unit.
- **Compatibility and migration.** Paths stay, so row selectors and visual
  golden paths stay. A new package manifest, a lockfile regenerated through
  Make, and Playwright and Vitest configuration move with it. Every web
  Vitest key changes once.
- **Risk if unresolved.** About a quarter of commits keep re-running 646
  unit-seconds of web tests for files they cannot load.
- **Validation.** A planner test shows a `src` Vitest unit holds no file
  under `apps/web/e2e`; `cache-impact` for a harness module only e2e
  imports lists no `src` unit; `frontend-unit` passes in cold mode, and one
  browser cohort passes.

#### G99 — Announced replacements

- **Remediation.** The run summary counts service startups that needed a
  second attempt. `explain-run` lists each with its service, suite and first
  attempt's reason, and a passing run prints one notice line.
- **Rationale.** P8-12 made a replacement cheap and silent; a store that
  often needs one is a defect signal.
- **Long-term benefit.** A degrading service image or host shows in passing
  runs.
- **Compatibility and migration.** A run summary schema bump.
- **Risk if unresolved.** A recurring startup defect stays hidden until it
  exhausts both attempts.
- **Validation.** A seeded replacement appears in the summary, in
  `explain-run` and on the terminal; a run without one prints nothing.

#### G106 — Nested registration

- **Remediation.** Registration completes only when the nested graph
  acknowledges it. A peer that leaves before that is not registered and
  leaves no error. Only a registered peer that fails to settle is an error.
- **Rationale.** A peer that rejected the scope acquired nothing. Treating
  its hang-up as a failure is wrong, and the timing dependence makes it
  nondeterministic.
- **Long-term benefit.** Deterministic scope outcomes, and a test that
  passes under plain `go test`.
- **Compatibility and migration.** One private handshake byte; both ends
  are the same binary.
- **Risk if unresolved.** A rare false scope failure in real nested runs,
  and a test trusted only inside the harness.
- **Validation.** The four rejection cases pass 200 repetitions under
  `go test -count`; a registered peer that dies still fails the scope.

#### G107 — Repeatable probes

- **Remediation.** One public command runs the four probes from a
  registered list of probe files. It refuses a modified probe file, applies
  a formatted no-op edit, runs `check`, and restores the file's exact bytes,
  also when interrupted.
- **Rationale.** D55 asks that the metric be measured the same way each
  phase.
- **Long-term benefit.** No hand edits of product files during measurement.
- **Compatibility and migration.** Additive.
- **Risk if unresolved.** Low: a wasted run each phase.
- **Validation.** A fixture run leaves the tree byte-identical after
  success, failure and interruption.

#### G108 — Tracker drift

- **Remediation.** Record `f67cebedb` as the Phase 8 commit in the status
  line, the handoff and the execution log, and record this plan.
- **Rationale.** The next reader would act on "nothing is committed".
- **Long-term benefit.** Phase 8's history can be found despite the
  commit's message.
- **Compatibility and migration.** None.
- **Risk if unresolved.** A stale handoff.
- **Validation.** `make lint-markdown` passes.

### 18.3 Workstreams

| Step | Work | Depends on | Exit |
| --- | --- | --- | --- |
| P9-0 | Record this plan; correct the tracker (G108) (done, 18.8) | Approval | `lint-markdown` passes |
| P9-1 | The selection of confined units outside `check` (G102) (done, 18.9) | P9-0 | G102 validation |
| P9-2 | Hint and diagnostic run (G103) (done, 18.10) | P9-1 | G103 validation |
| P9-3 | Pinned `-buildvcs=false` (G104) (done, 18.11) | P9-1 | G104 validation; the G102 selection |
| P9-4 | Announced replacements (G99) (done, 18.12) | P9-0 | G99 validation |
| P9-5 | Nested registration handshake (G106) (done, 18.13) | P9-0 | G106 validation |
| P9-6 | `apps/web/e2e` as a workspace (G105) (stopped at its gate, 18.15; replaced by the G111 root fix, 18.16) | P9-1 | G105 validation; one `check` |
| P9-7 | Probe command (G107) (done, 18.14) | P9-0 | G107 validation |
| P9-8 | Validation and handoff (done, 18.17) | All | Protocol passes; handoff written |

- **Order.** P9-1 is first because every later step is validated with it.
  P9-6 is the last code step: it is the largest, and it changes every web
  key.
- **Gate in P9-6.** A spike first shows that pnpm, Vite, Vitest and
  Playwright accept the nested package with paths unchanged. If not, the
  step stops and the owner chooses between a sibling directory and leaving
  it.
- **Risks by step.**
  - **P9-2.** A switch that turns a guarantee off. It is limited to exact
    selections, never cached, marked, and refused by aggregates and release
    evidence.
  - **P9-3.** Every key changes once.
  - **P9-6.** Configuration that assumes one web package. The spike covers
    it.

### 18.4 Validation Protocol

Section 9 applies, with the owner's standing directions.

- **Each step.** The rows it changes, in cold mode, plus the P9-1 selection
  for any closure, boundary or launch change. `make generate` with
  `source-check` for authored inputs; the matching `lint`;
  `harness-contract SUITE=contract` for harness mechanics.
- **Full runs.** One `check` after P9-6. P9-8 runs a paired `check`, the
  four probes through the new command, one `ci` and one `release-check`:
  P9-3 changes every binary key, and the SeaweedFS gate consumes unit keys.

### 18.5 Decisions

| ID | Decision | Outcome |
| --- | --- | --- |
| D75 | Phase 9 scope and order | As 18.3. G107 is the one to drop if less is wanted. **Approved by the owner with the plan, 2026-11-29** |
| D76 | Diagnostic run outside the boundary (G103) | Add it, restricted as 18.2 states. The alternative is the hint alone. **Approved with the plan, 2026-11-29; confirmed at the step's start** |
| D77 | Where "no VCS stamping" lives (G104) | The pinned Go environment. The alternative keeps it per command. **Approved with the plan, 2026-11-29; confirmed at the step's start** |
| D78 | Shape of the web split (G105) | A nested workspace at `apps/web/e2e` with the planner rule. The alternative moves 589 files to a sibling directory. **Approved with the plan, 2026-11-29** |
| D79 | Hub-module changes (G78) | No change; D55 stands. **Approved with the plan, 2026-11-29** |

Each decision is confirmed with the owner again before its step starts.

### 18.6 Specification Amendments

| ID | Clause | Change | Gap |
| --- | --- | --- | --- |
| A40 | Planner amendment; command input table; TH-HARNESS-AC-193; tooling instructions | The owner's derived `aggregate_differences` (owner v15) and `test-slice SUITE=beyond-check` (adopted, 18.9) | G102 |
| A41 | TH-HARNESS-REQ-876; `test-slice` inputs; manifest v4; TH-HARNESS-AC-194 | The hint line, the diagnostic run and the exact operation selector (adopted, 18.10) | G103 |
| A42 | Section 3.3 Go environment; store build clause; unit environment clause; TH-HARNESS-REQ-876; TH-HARNESS-AC-195 | `-buildvcs=false` is the pinned `GOFLAGS`, set in every unit's command environment; tools extend it (adopted, 18.11) | G104 |
| A43 | REQ-807 workspace rule | A workspace excludes workspaces nested in it (not adopted: P9-6 stopped at its gate, 18.15) | G105 |
| A44 | TH-HARNESS-REQ-878 (new); run summary schema; TH-HARNESS-AC-196 | Retried service startups are counted in the run summary and announced (adopted, 18.12) | G99 |
| A45 | Nested lifecycle clause (Section 15); TH-HARNESS-AC-197 | Registration completes on acknowledgement: hello, then the unit's answer (adopted, 18.13) | G106 |
| A46 | TH-HARNESS-REQ-879 (new); command, input and schema tables; TH-HARNESS-AC-198 | The probe command and its registry (adopted, 18.14; not in the plan's list, which expected no spec change) | G107 |
| A47 | REQ-807 facade rule; TH-HARNESS-AC-199 | Validators are compiled one schema at a time; modules in Vitest closures import the validators they use; the registry by ID is in no Vitest key (adopted, 18.16; replaces A43, which is not adopted) | G111 |

### 18.7 Rejected Alternatives

| Alternative | Reason |
| --- | --- |
| Run `ci` after every closure change | The owner limits `ci` runs; the P9-1 selection covers the confined units in minutes |
| Let every confined unit read Git's directory | Git state would be an input no key holds |
| Detect refusals from the kernel | Landlock audit needs a newer kernel than the host's; tracing was rejected in Phase 8 |
| Follow each Vitest test's own import graph | It needs alias and package resolution inside a workspace; a workspace line that no import crosses gives the same result with no new parser |
| Probe by forcing misses for a path, without an edit | It skips recompiling and relinking, which a real change pays for |
| Narrow hub modules by assembling the application per module | Rejected in Phase 8; D55 accepts the cost |

### 18.8 Record and Correct (P9-0, done)

- **The plan.** This section records the plan the owner approved.
- **The tracker (G108).** The status line, Section 3's note and the Phase 8
  handoff now name `f67cebedb` as the Phase 8 commit. G102 to G108 are in
  the Section 4 register, and G99 is scheduled as P9-4.
- **Validation.** `make lint-markdown`. No generated artifact, check or
  product file changed.

### 18.9 The Beyond-Check Slice (P9-1, done)

- **Decision.** The owner started the step on 2026-11-29. D75 covers it.
- **What it is.** `make test-slice SUITE=beyond-check` runs the reusable work
  that `ci` runs and `check` does not. A unit whose result can be reused runs
  inside the read boundary, so these are the confined units no `check`
  exercises.
- **Declared in the owner, derived by the planner.**
  - **Declaration.** The work-graph owner (v15) gains
    `aggregate_differences`. One entry, `harness.suite_beyond_check`, names
    `ci` and the aggregate it lies beyond, `check`.
  - **Derivation.** The planner compiles both aggregates and takes the
    reusable units of the first that the second lacks, by row and by
    operation. Nothing lists the members.
  - **Why from the graphs.** The release inventory, the unit G101 broke, is
    not a row or a policy root of `ci`: only an unreusable unit needs it. A
    selection built from `ci`'s rows and roots would have left it out.
  - **Binding.** A suite of `test-slice`, like the other five. The surface
    requires exactly one of `OWNER` and `SUITE`, so a scope value could not
    stand alone.
  - **Refusals.** A service-only scope of the suite is a usage error. A
    difference named as an existing operation or target, or whose
    aggregates are not in tier order, is a configuration error.
- **Size.** 184 rows and two operations (`harness.frontend_fallow_static`,
  `harness.release_inventory_artifacts`). Planned alone they are 108 units:
  92 Go, 3 Vitest, the two operations and 11 prerequisites. The estimate is
  about 1,000 unit-seconds, not the 2,400 the plan guessed.
- **Where it is named.** The tooling instructions and the test-operations
  command recipes name it as the targeted check for a change to closures,
  the boundary or unit launch. The spec requires it for such a change.
- **Limits.**
  - **Reusable, not confined.** The slice selects by cache policy. A
    reusable unit that holds an unconfined row exception is a member too.
    The slice is a superset of the confined units by those few.
  - **Unreusable work is not in it.** Browser cohorts, builds and the other
    uncached units of `ci` run outside the boundary and stay `ci`'s.
  - **It follows the aggregates.** A row moved into `check` leaves the slice
    with no edit, and a new `ci` row joins it.
  - **The reverted run shows G103.** The inventory failed with
    `reason=unknown_failure` and no refused file named. P9-2 addresses that.
- **Validation.**
  - **Planner.** Every reusable unit of `ci` whose rows or operation
    `check` lacks is in the slice, the release inventory among them; the
    slice selects nothing `check` holds and no explicit-only row; two host
    capacities select the same members; the refusals above.
  - **Rows in cold mode.** `p9-1-unit`: the planner row passes, 32 s.
  - **The slice.** `p9-1-beyond`, cold mode with basic diagnostics: pass,
    122 s.
  - **With the inventory fix reverted.** `p9-1-beyond-reverted`, normal
    cache mode: 90 units reused, and the run fails on
    `harness.release_inventory_artifacts` alone, in 73 s. The fix was then
    restored unchanged.
  - **Contract suite.** `p9-1-contract`, cold mode: pass, 50 s.
  - **Checks.** `make generate`; `source-check` `generated`, `schema`,
    `catalog` and `surface`; `lint` `go` and `scripts`; `make lint-markdown`.

### 18.10 The Hint and the Diagnostic Run (P9-2, done)

- **Decision (D76).** Approved with the plan and confirmed by the owner when
  the step started, on 2026-11-29: the diagnostic run is added, not the hint
  alone.
- **The hint.**
  - **When.** A confined unit fails and its output names no refused checkout
    file. The unit's log gains one `[READ-BOUNDARY-HINT] unit=<id>` line.
  - **What it gives.** The command that runs the same work outside the
    boundary: `make test-slice OPERATION=<id> READ_BOUNDARY=off` for an
    operation, or the unit's rows under their owner, 16 at most.
  - **Not a refusal.** The reads audit counts refusal lines; it does not
    match the hint. A named refusal gets no hint.
  - **Where it is seen.** `make explain-run` now repeats a failed run's
    refusal and hint lines under its `[FAILURE]` line, eight at most. Before
    this step neither kind of line left the unit's log.
- **The diagnostic run.**
  - **One input, one command.** `READ_BOUNDARY=off` on `test-slice`, from
    the Make command line only.
  - **Exact selection.** It needs exact `ROWS` or an `OPERATION`. With a
    suite or an owner's whole slice the planner refuses it.
  - **Aggregates.** No aggregate declares the input, so Make refuses
    `make check READ_BOUNDARY=off` as an undeclared input. A planner handed
    the variable anyway leaves the boundary enforced.
  - **No cache.** The run's cache mode is `off` whatever the command asked.
  - **Marked.** Run manifest v4 states `read_boundary`, `enforced` or `off`.
    The final `[GRAPH]` line of a diagnostic run carries
    `read_boundary=off`.
  - **Not evidence.** The release verifier and the owner evidence audit
    refuse a root that does not state `enforced`. Run comparison counts the
    mode as an incompatibility.
- **The exact operation selector.**
  - **Why it was needed.** Twelve of the 20 reusable operations have no
    public command of their own, the release inventory among them. An exact
    selection of such a unit did not exist.
  - **What it is.** `make test-slice OPERATION=<operation>`, a third
    alternative beside `OWNER` and `SUITE`, with a new input type,
    `operation_id`.
  - **What it admits.** Only an operation whose result can be reused, 20
    today. A build, a reset or any other state-changing operation is a
    usage error, so the selector cannot reach around another command's own
    confirmations.
- **Alternatives not taken.**
  - **A dedicated diagnostic command.** It would need its own surface entry,
    report and rows, and the plan approved an input.
  - **The input on every public operation command.** It would still miss
    the operations with no command.
  - **A mark in `declared_inputs` only.** No schema change, but every
    reader would depend on an input's spelling. The plan named a manifest
    schema change.
- **Limits.**
  - **Every unexplained and explained failure gets the line.** An ordinary
    assertion failure in a confined unit names no refused file either. The
    line says only that the boundary cannot be ruled out; the guidance says
    to read the failure first.
  - **The terminal still shows one status line.** The hint is read through
    `explain-run` or the unit's log.
  - **Rows of one owner.** A unit whose rows span owners gets a command for
    the first owner's rows.
  - **Retained runs before this step.** Their manifests are v3, which the
    retained-run readers no longer accept. That includes the Phase 8
    baselines and the P9-1 roots; their figures stay in Section 3.
  - **Plan v12 and the UI-review bundle v3 keep their versions.** They refer
    to the manifest schema by ID, and the manifest inside carries its own.
  - **A drift in the spec, not from this step (G109).** Its command table
    names `test_slice.v4`; the surface says `v5`. Registered for the owner.
- **Validation.**
  - **Planner.** A diagnostic run of exact rows plans the confined run's
    graph, confines no unit, has no cache-eligible unit and states `off`
    with cache mode `off`; a plan that states `off` and still caches is
    invalid; an exact operation is confined, and unconfined with the input;
    a suite, an owner's whole slice and the derived suite refuse the input;
    an inherited variable, an aggregate and another command leave the
    boundary enforced; unreusable, state-changing, unknown and malformed
    operations are usage errors.
  - **Runtime.** A unit that swallows a refused read fails confined with
    the hint and no refusal line, and passes outside the boundary; the hint's
    command for operation, row, two-owner, oversized and row-less units; a
    named refusal gets no hint; a hint read back from a run is no refusal.
  - **Readers.** Each release root and an owner-audit root that state `off`
    are refused; the surface offers the input on `test-slice` alone; a
    failed run's explanation repeats its boundary lines and a passing run's
    repeats none.
  - **The motivating case.** `p9-2-op`: the release inventory as an exact
    operation, confined, passes in 8 s. With the inventory fix reverted,
    `p9-2-op-reverted` fails with the hint, and the hint's command,
    `p9-2-op-diagnostic`, passes: manifest v4 states `off`, three units
    bypass the cache, and the final line carries `read_boundary=off`. The
    fix was then restored unchanged.
  - **Usage errors, run for real.** `make check READ_BOUNDARY=off` and
    `make test-slice SUITE=backend-unit READ_BOUNDARY=off` both exit 2
    before any unit starts.
  - **Rows in cold mode.** `p9-2-cs` (13 rows of `harness.command_surface`,
    59 s), `p9-2-ea` (4 rows of `harness.evidence_accounting`, 15 s),
    `p9-2-rel` (2 rows of `harness.release`, 90 s) and `p9-2-br` (4 rows of
    `harness.browser`, 35 s) pass.
  - **The boundary slice.** `p9-2-beyond`, `SUITE=beyond-check` in cold mode
    with basic diagnostics: pass, 125 s.
  - **Contract suite.** `p9-2-contract`, cold mode: pass, 50 s.
  - **Checks.** `make generate`; `source-check` `generated`, `schema`,
    `catalog` and `surface`; `lint` `go`, `scripts` and `shell`;
    `make lint-markdown`.
  - **Not run.** `check` and `ci`. The manifest change reaches browser
    cohorts and other uncached units of `ci` that no slice here runs; P9-8's
    `ci` covers them.

### 18.11 One Rule for VCS Stamping (P9-3, done)

- **Decision (D77).** Approved with the plan and confirmed by the owner when
  the step started, on 2026-11-29: the rule lives in the pinned Go
  environment, not in each command.
- **A premise that did not hold.** The plan said every Go command in every
  unit inherits the pinned Go environment. Only Go units and the artifact
  store's builds did. An operation, Vitest or browser unit received
  `GOTOOLCHAIN` and `GOFIPS140` from Make and no other Go setting, so a pin
  alone would not have reached the release inventory.
- **What changed.**
  - **The pin.** `go_environment.GOFLAGS` in `tools/toolchain_pins.json` is
    `-buildvcs=false`.
  - **Delivery.** The planner puts the pinned `GOFLAGS` in the command
    environment of every unit that runs a command. It comes from the pins,
    whatever the caller's environment holds.
  - **Tools extend it.** The four scanner wrappers and the release inventory
    set `GOFLAGS` for `-mod=readonly`. They now append to the value they
    start with.
  - **Repetitions removed.** Ten `-buildvcs=false` arguments in six files:
    the store's build, the browser Go fixture process, the two assessments
    and the two package tools. Each of those commands runs under the pinned
    environment.
- **What was left alone.**
  - **Six arguments stay.**
    - **Bootstrap, one.** It runs outside any unit, under the caller's
      environment.
    - **The reference-pack module tooling, five.** It is a separately
      specified qualification whose commands state their build flags in
      full. Three of the five run under an environment the tooling composes
      itself, with empty `GOFLAGS`. The other two run as units and do repeat
      the pin; they are left with the rest of that tooling.
  - **The rest of the pinned environment (G110).** An operation's own Go
    commands still run outside it. On this host that means cgo is on for
    static analysis, the vulnerability scan and the inventory, because the
    host has a C compiler, and a user's Go environment file can reach a
    cacheable operation. Giving every unit the whole environment is one more
    line in the same place, and it changes what those tools see. Registered
    for the owner; not done here.
- **Effect on keys.** The pins are in every unit key and every Go binary key,
  so every result and binary is produced once more.
- **Limits.**
  - **The cryptographic assessment relies on the unit's flags.** It does not
    read the shared build context, so it is covered because it runs only as
    a unit.
  - **Three release tools are not run by any slice.** The package platform
    probes, the portable recovery helper and the credential-capacity
    assessment get the pin through the shared build context by
    construction. Their first real run is P9-8's `release-check`.
  - **A tool that sets `GOFLAGS` to a fixed value still drops the pin.**
    Nothing detects that. The inventory would fail confined, as G101 did,
    now with the hint.
- **Validation.**
  - **The fixture.** A module with a command package beside a Git directory
    that Git rejects. `go list -deps`, `go list -deps -test` and `go build`
    each fail with Go's VCS error under no flags, and pass under the pinned
    flags, alone and extended by `-mod=readonly`.
  - **Planner.** Every unit that runs a command starts with the pinned
    `GOFLAGS`, over every row of the catalog: Go, operation and Vitest units
    among them.
  - **Store.** Its build passes `-trimpath` and no VCS argument, and builds
    under the pinned `GOFLAGS` whatever its caller set.
  - **Wrappers.** Each scanner wrapper's Go commands see the pinned flags
    followed by its own.
  - **The motivating case.** `p9-3-op`: the release inventory as an exact
    operation, with no flag of its own, passes confined in 17 s. With the
    pin set back to empty, `p9-3-op-unpinned` fails with Go's VCS error and
    the hint. The pin was then restored.
  - **Rows in cold mode.** `p9-3-cs` (the Go environment, planner, store,
    package provider, native runtime and scanner-wrapper rows, 36 s),
    `p9-3-rel` (the inventory and package-readiness contracts, 89 s) and
    `p9-3-br` (the Playwright adapter, 8 s) pass.
  - **The tools whose flags changed, run for real.** `go-gosec-targeted`,
    `go-error-declaration-check`, `go-gosec-audit`, `go-vulncheck` and
    `cryptographic-policy-assessment` pass; `lint CHECK=go` covers vet and
    Staticcheck.
  - **The boundary slice.** `p9-3-beyond`, `SUITE=beyond-check` in cold mode
    with basic diagnostics: pass, 130 s.
  - **Contract suite.** `p9-3-contract`, cold mode: pass, 50 s.
  - **Checks.** `make generate`; `source-check` `generated`, `schema`,
    `catalog`, `surface` and `toolchain`; `lint` `go`, `scripts` and
    `shell`; `make lint-markdown`.
  - **Not run.** `check`, `ci` and `release-check`.

### 18.12 Announced Startup Retries (P9-4, done)

- **Decision.** The owner started the step on 2026-11-29. D75 covers it.
- **What a run now reports.**
  - **Summary.** `run-summary.json` gains an optional `service_startups`
    section: how many service startups needed more than one attempt, up to
    eight of them, and how many were left out. Each names the service, the
    suite, the attempts, what the first attempt reported and the service
    scope that holds every attempt.
  - **Terminal.** One `[SERVICE-STARTUP]` line after the status line, with
    the count, the services and the `explain-run` command.
  - **Explanation.** `make explain-run` lists each startup.
  - **Nothing otherwise.** A run whose services started at once has no
    section and prints no line.
- **Both services, not the object store alone.** The service scope records
  attempts for PostgreSQL and for the object store alike, and a cluster that
  needs its second or third attempt is the same signal.
- **It reports and gates nothing.** No status, failure class or exit code
  changes. A scope that is missing or unreadable is left out.
- **Corrected in P9-5 (18.13).** As first written, a startup counted when
  its scope showed a scheduled retry. A run cancelled during a first attempt
  shows one that was never made, with one attempt. The section then broke
  its own schema and the cancelled run published no summary. A startup now
  counts when it made a second attempt.
- **Two deviations from the plan.**
  - **No schema ID change.** The plan expected a run-summary schema bump.
    The section is optional, as `contract_evidence` was when it was added to
    the same schema, so the ID stays `v1`, its 26 readers are untouched and
    every retained summary stays valid.
  - **The status lines moved.** The binary printed its status line, the
    boundary mark and the contract violations inline, with no test. They are
    now one function of the runtime, with the notice between the status line
    and the violations, and the test covers all four.
- **Limits.**
  - **No real retried startup was observed.** A service could not be made to
    need a second attempt on demand, and a run root seeded before the run is
    refused as non-empty, correctly. The path is proven on seeded scopes
    below the binary's printing, not through a real failing container.
  - **Owned services of this run only.** A borrowed persistent session's
    startups are in its own root.
  - **The count is per run.** Nothing tracks how often a store needs its
    second attempt across runs.
- **Validation.**
  - **Runtime.** No section without a retried startup; an object store's two
    attempts and a cluster's three are counted and listed in suite and
    service order; a long multi-line first message becomes one line of 240
    characters and a missing one the attempt's status; a scope that names
    another suite and a malformed one are left out; more startups than the
    list holds are counted as omitted; a graph published over a retried
    scope carries a valid summary whose status is unchanged.
  - **Status lines.** The status line, then one notice, then the violations;
    a run with nothing to announce prints the status line alone.
  - **Explanation and schema.** A retained run with the section lists each
    startup and the omitted count, and one without lists nothing; a section
    that is empty, lacks its list, names an unknown service or counts one
    attempt is rejected.
  - **Rows in cold mode.** `p9-4-cs` (the native runtime, scheduler,
    JSON-shape and five real-output rows of `harness.command_surface`,
    90 s) and `p9-4-ea` (the evidence, output-accounting and schema rows of
    `harness.evidence_accounting`, 16 s) pass.
  - **A real run with both services.** `p9-4-services`: one row that starts
    PostgreSQL and the object store, each at its first attempt. Its summary
    has no section, its terminal output is the one status line and
    `explain-run` lists nothing.
  - **Contract suite.** `p9-4-contract`, cold mode: pass, 50 s.
  - **Checks.** `make generate`; `source-check` `generated`, `schema` and
    `catalog`; `lint` `go` and `scripts`; `make lint-markdown`.
  - **Not run.** `check` and `ci`.

### 18.13 The Registration Handshake (P9-5, done)

- **Decision.** The owner started the step on 2026-11-29. D75 covers it.
- **The race, measured first.** Under plain `go test`, the `foreign_owner`
  case failed 62 of 200 repetitions. The other three rejection cases passed
  all 200.
- **The cause.** The scope registered every authenticated peer as soon as it
  accepted the connection. A nested graph that rejected the scope's owner
  hung up at once. If the scope had already registered it, the hang-up read
  as a graph that failed to settle; if the scope had not got to it yet, it
  read as nothing. Which happened was timing.
- **The handshake.**
  - **Hello.** A nested graph that accepts the scope's owner sends one byte.
    A graph that rejects the owner hangs up without it.
  - **Answer.** The scope answers a hello under its lock: registered, or
    cancelled if the scope was cancelled first. Registration still cannot
    cross cancellation.
  - **Registered means answered.** Only an answered graph is part of
    settlement. A peer that leaves, stays silent for a second or says
    anything else before that holds nothing and leaves no error.
  - **One new byte.** The scope's answer is the byte it sent before. The
    order changed: the graph now speaks first.
- **What else changed.**
  - **Handshakes run beside the accept loop.** A silent peer no longer
    holds up another's registration for its one-second bound.
  - **A failed answer is not an error.** If the scope cannot write its
    answer, the graph never received it and never started.
  - **The channel has a version.** It is 2. A graph of another build fails
    closed on it instead of misreading the first byte.
- **A defect of P9-4, found by this step's runs.**
  - **What failed.** `p9-5-boundary`, the `runtime-boundary` preset: the
    nested cancellation row cancels a nested run during its service startup
    and then reads the run's summary. There was none.
  - **Why.** The object store's scope showed one attempt and one scheduled
    retry. P9-4's section counted that as a retried startup with one
    attempt, which its schema refuses, so the summary was not written
    (18.12).
  - **Why P9-4 missed it.** Its rows did not include the nested
    cancellation row, and the case is timing-dependent: the same row passed
    alone in `p9-5-nested`.
  - **The fix.** A startup counts when it made a second attempt. A summary
    published over an interrupted scope is now a test case.
- **Limits.**
  - **A graph that says hello and then dies is still a scope error.** The
    scope cannot tell whether its answer was read. That is the intended
    rule: a registered graph that does not settle is a failure.
  - **Peers still shaking hands count toward the bound of 64.**
- **Validation.**
  - **Repetition, plain `go test`.** 200 repetitions of the rejection cases,
    the handshake cases and the two-graph cancellation case: every case
    passes every time. `foreign_owner` is 200 of 200.
  - **Race detector.** 50 repetitions of the same cases and of the
    child-process lifecycle cases: clean.
  - **Handshake cases.** A peer that connects and leaves, 16 times, leaves
    no registered graph and no error, and the scope drains at once; a peer
    that says something else registers nothing; a silent peer does not delay
    another's registration; a registered graph that leaves, or reports
    itself unsettled, fails the scope; a hello after cancellation is
    answered cancelled; a context of another version is refused.
  - **Real nested graphs, cold mode.** `p9-5-cs`: the native runtime row
    and four real-output rows, each of which runs a nested `make` inside a
    unit, pass in 86 s. `p9-5-nested`: the nested cancellation row passes.
    `p9-5-contract`: pass, 50 s.
  - **The `runtime-boundary` preset.** `p9-5-boundary` failed on the P9-4
    defect above. After the fix, `p9-5-boundary2` passes in 69 s, and its
    nested run met the same interrupted scope (one attempt, one scheduled
    retry) and published its summary. `p9-5-cs2`, `p9-5-nested2`,
    `p9-5-nested3` and `p9-5-contract2` pass.
  - **Checks.** `lint CHECK=go`; `make lint-markdown`. No authored input of
    generation changed.
  - **Not run.** `check` and `ci`.

### 18.14 The Probe Command (P9-7, done)

- **Decision.** The owner started the step on 2026-11-29, ahead of P9-6,
  which stays the last code step. D75 covers it.
- **What it is.** `make cache-probe` measures the everyday metric (D55) the
  same way every time.
  - **Registry.** `tools/harness_cache_probes.json` names `check` and four
    probes: `unchanged`, `leaf`, `hub` and `tooling`. The three files are
    the ones Phase 8 edited by hand.
  - **Sequence.** One warm-up `check`, then one `check` for each selected
    probe. `PROBE=all`, the default, is five runs; `PROBE=<id>` is two.
  - **Each run is the real command.** A fresh top-level `make check` in
    normal cache mode, under the run ID `<run ID>.<probe ID>`, with none of
    the probe command's own Make state. Its log is in the probe command's
    run root.
  - **The edit.** One fixed comment line after a blank line at the end of
    the probe's file, for that probe's run only.
  - **The report.** One `[CACHE-PROBE]` line a run: status, graph wall, the
    cached units that ran again and how many there are.
- **How the tree is kept whole.**
  - **A modified probe file refuses the command.** Every selected file is
    checked against Git before the first run, so nothing runs for an hour
    and then stops.
  - **Restoration.** The file's exact bytes go back when its run ends, fails
    or throws, and Git must then report it unchanged.
  - **Interruption.** The run leads its own process group. The command
    forwards an interrupt to it, waits for it to end, restores the file and
    exits 130.
  - **A kill.** The command keeps no state. A killed probe leaves exactly
    its comment line at the end of its file, and Git holds the original, so
    the next invocation removes the line and says so. A line beside other
    changes is refused and left as found.
- **Deviations from the plan.**
  - **A spec requirement was added (A46).** The plan listed implementation,
    task surface and documentation only. A public command with a registry
    and a schema needs its requirement, table rows and acceptance row.
  - **A warm-up run.** The plan's sentence names the four probes. Phase 8
    measured them after a warm-up, and the unchanged probe means nothing
    without one, so the command always runs it.
- **Limits.**
  - **A single probe still costs a warm-up.** The first `check` after a
    change to the tree re-runs whatever that change invalidated.
  - **Go files only.** The edit is a Go line comment, and the registry's
    schema admits no other file.
  - **A kill leaves the running `check` behind.** The command cannot stop
    what it started once it is dead. The next invocation restores the file;
    the orphaned `check` ends on its own.
  - **The orchestration is not observed as a run of its own.** Each `check`
    is its own retained invocation, as with `make release`.
- **Validation.**
  - **Fixture checkout.** A committed scratch repository with a registry
    and two probe files. Each probe's file carries the comment line during
    its own check only; the tree is byte-identical to the commit after
    success, a failed check and a thrown one; a file with local, staged or
    unterminated content refuses the command before any check, untouched.
  - **Real signals.** The command in a process of its own, with a check
    that runs until stopped: SIGTERM stops the check, restores the file and
    exits 130; SIGKILL leaves the line, and the next invocation removes it.
  - **Registry.** The repository's registry names tracked Go files with no
    probe line; untracked, missing, non-Go and outside paths, a repeated ID,
    a reserved ID and an empty list are refused.
  - **Rows in cold mode.** `p9-7-cs`: the command-surface contract row,
    which holds the tests above, and the JSON-shape and owner-boundary rows
    pass. `p9-7-contract` passes in 51 s.
  - **Usage errors, run for real.** An unknown probe and an undeclared
    input both exit 2 before any run.
  - **One real probe.** `p9-7-probe`, `PROBE=tooling`, 500 s in all. It was
    run because only a real `make check` exercises the command's public
    path: its run identity, a fresh top-level check, the log and the real
    summary's cache counts.
    - **Warm-up** (`p9-7-probe.warm`): pass, 421 s graph, 386 units; 174 of
      332 cached units ran again. It is the first full `check` over the
      Phase 9 tree.
    - **Tooling** (`p9-7-probe.tooling`): pass, 65 s graph; 15 of 332 ran
      again. Phase 8 measured 64 s and 15 by hand.
    - **Afterwards** the probe file is unchanged in Git.
  - **Checks.** `make generate`; `source-check` `generated`, `schema`,
    `catalog` and `surface`; `lint` `scripts` and `types`;
    `make lint-markdown`.

### 18.15 The P9-6 Gate (stopped for an owner decision)

- **Decision pending.** The owner started P9-6 on 2026-11-29. Before the
  spike, the split's effect was measured on today's tree. The measurement
  contradicts the plan's premise, so the step stopped here. No code, package
  manifest or lockfile was changed.
- **What the plan claimed.** Web Vitest keys hold 316 harness modules that
  only Playwright files import, and imports that leave the workspace account
  for 26,492 replayed unit-seconds in 41 of the last 150 commits (18.1).
- **Why that figure overstated the cost.** A closure member has one origin,
  the first contributor that brought it (17.25). For the web units that is
  the workspace import. The Vitest runner's own closure holds 295 of the
  same 317 files, and it is attributed nothing because it comes later.
  Removing the workspace route leaves those files in the key.
- **What the split would spare.** Evidence: the retained plan of
  `p9-7-probe.warm` and `git log` over the last 150 commits.
  - **The units.** Six web source Vitest units, 612 unit-seconds, hold the
    589 files under `apps/web/e2e` and the 317 imported files. One more
    unit runs the e2e support tests and keeps them either way.
  - **Why they re-ran.** 44 of the 150 commits re-ran the six units:

    | Cause | Commits | After the split |
    | --- | ---: | --- |
    | Only files the runner closure also holds | 27 | Still re-run |
    | Web source, packages or the package manager | 8 | Still re-run, correctly |
    | Only e2e files, or the 22 files only e2e imports reach | 8 | Spared |
    | Other declared inputs | 1 | Still re-run |

  - **So.** The split spares 8 commits in 150, about 4,900 unit-seconds,
    for the largest step of the phase.
- **The larger cause (G111).**
  - **What the runner closure is.** 314 files under `tools`. 39 are the
    runner's modules. 272 are generated schema validators, and 3 are other
    generated files.
  - **Why the validators are there.** The row runner imports the contract
    module. Its validator registry is one generated file that names every
    validator in a lazy `require`, and the planner follows each name.
  - **What it costs.** Any schema change rewrites validator files and
    re-runs all 13 Vitest units of `check`, 710 unit-seconds. 31 of the 150
    commits touched the runner closure: 13 only generated files, 8 generated
    files with other runner modules, 10 other runner modules only.
  - **Two routes, not one (corrected the same day).** The owner chose to
    narrow the runner first. Mapping it showed the validators reach the
    units by two routes. The five renderer units hold them through the
    runner. The seven web units hold them through the e2e files' imports,
    which reach the same contract module, and would keep them after the
    runner is narrowed. Narrowing the runner alone spares 59 unit-seconds.
  - **The root cause.** Validation goes through one registry by schema ID.
    Any module that validates anything is tied to every schema.
  - **What the root fix is.** A module imports the validators it uses. The
    registry by ID moves out of the contract module into a module of its
    own, for tools that validate documents they are handed. In the Vitest
    closures that means 15 modules that validate and 19 that import the
    contract facade, about 30 files, with a planner test that no Vitest
    closure holds the registry. The keys would then hold about 25
    validators, not 272.
- **Options for the owner (D78 reopened).**

  | Option | Spares | Size |
  | --- | --- | --- |
  | Direct validator imports on both routes (G111) | All 13 Vitest units, 710 unit-seconds, in up to 13 of 150 commits | Medium: about 30 harness modules, no package or configuration move |
  | Narrow the runner only | The five renderer units, 59 unit-seconds, in the same commits | Small; not worth doing alone |
  | The split as planned (G105) | Six units in 8 of 150 commits | Large: workspace, lockfile, Playwright, Vitest and TypeScript configuration |
  | Both, G111 first | The sum; the split's share shrinks no further | Both |
  | Neither | Nothing | None; G105 and G111 stay open as accepted costs |

- **Recommendation (revised).** The first recommendation, G111 first as a
  small change, rested on the runner being the only route. It is not. The
  root fix is a real refactor for about two minutes of `check` wall on one
  commit in twelve, most of them harness commits. Its case is structural:
  it removes a coupling between every validating module and every schema.
  Either do it for that reason or accept both gaps and go to P9-8.
- **Limits of this measurement.**
  - **Upper bounds.** The 8 commits the split spares assume no web source
    file imports any of the 22 files; some may. The 13 commits G111 spares
    are those that touched only generated files inside the runner closure;
    a commit among them that also changed web source still re-runs the web
    units.
  - **History is not the future.** 150 commits of harness work touch
    schemas more often than product work will.
  - **Unit-seconds, not wall.** These units run in parallel; the wall saved
    in a `check` is smaller.
  - **`check` only.** `ci` holds more Vitest units, which were not counted.

### 18.16 Validators in Vitest Keys (G111 root fix, done)

- **Decision.** At the P9-6 gate the owner chose the root fix for G111 over
  the workspace split, on 2026-11-29, after the correction in 18.15.
- **Two causes, both fixed.**
  - **Validator files changed together.** One compiler compiled every
    schema and numbered what it emitted across all of them. Changing one
    schema renumbered the rest: this phase's four schema edits rewrote 201
    of 272 validator files. Each validator is now compiled by a compiler of
    its own that holds only the schemas its schema refers to. Its bytes
    change with those and nothing else.
  - **Every validating module held every validator.** Validation went
    through one registry by schema ID inside the contract module, which the
    row runner and the e2e files' imports both reach. Modules now validate
    with the validators they import.
- **What changed.**
  - **Generator.** One compiler a schema; each validator module names its
    schema ID. Generation takes about 5 s longer.
  - **Two new modules.** `schema-validation.mjs` validates with a given
    validator, or with the one of a listed few that a value names.
    `schema-registry.mjs` holds the registry by ID, moved out of the
    contract module.
  - **The contract module names no validator.** Nine modules outside the
    Vitest closures that took validation from it now import the registry.
  - **In the Vitest closures.** 19 modules import the modules they use in
    place of the contract facade. 14 of them validate, and import 20
    validators between them. Where a value's own `schema_id` chose the
    schema, the module now lists the schemas it admits.
  - **Two modules the scan missed, and the boundary caught.** The IR and
    Network Flow fixture modules loaded the registry by a computed path,
    which the planner cannot follow. They had worked only because another
    route put the registry in the key. With that route gone the first
    frontend run refused the read and named the file (`g111-frontend`), and
    `explain-run` showed the line. Both now name the four validators they
    use.
  - **Guard.** A planner test over the `ci` plan fails when a Vitest key
    holds the registry, the registry module or the facade, or more than a
    quarter of the validators.
- **Effect, from the planner.**

  | | Before | After |
  | --- | ---: | ---: |
  | Validators in a renderer unit's key | 272 | 19 |
  | Validators in a web unit's key | 272 | 26 |
  | Files in a renderer unit's key | 394 | 134 |
  | Units an unrelated schema change re-runs in `check` | 28, 821 unit-seconds | 15, 111 unit-seconds |

  - **An unrelated schema change** means the registry file, another
    schema's validator and its schema. The 15 units left are
    whole-repository rows and operations keyed on `tools`.
  - **A validator the runner uses** still re-runs every Vitest unit, as it
    must: 27 units, 819 unit-seconds for the row-result validator.
- **The workspace split (G105) stays open.** After this step it would spare
  the six web source units only when e2e files, or the few modules only
  e2e reaches, change: 8 of the last 150 commits (18.15). Not scheduled.
- **Limits.**
  - **Every validator file was rewritten once,** and every key that holds
    one changes once.
  - **The registry stays.** Tools outside the Vitest closures still
    validate by ID through it: 211 call sites in 89 files were not
    converted. Operations keyed on the whole `tools` tree gain nothing from
    this.
  - **Nothing stops a new facade import** except the planner test, which
    names the unit and the file.
  - **A closed list replaces "whatever the value says".** A module that
    wrote a value under a schema it does not list now refuses it.
- **Validation.**
  - **Generator.** Every registered schema's validator agrees with the
    reference compiler on the probe values; probe schemas with shared,
    recursive, mutual and dynamic references produce byte-identical modules
    when compiled together, as a smaller set, reordered and alone with
    their references; a dangling reference is refused.
  - **Helpers and registry.** The helpers report the validator's own schema
    and refuse an unlisted one; the registry module runs with the generated
    validators and nothing else of the contract module.
  - **Planner.** The guard above; `cache-impact` for an unrelated schema
    change and for the row-result validator, as in the table.
  - **Frontend unit suite, cold.** `g111-frontend` failed: the boundary
    refused the registry file to the two fixture modules above. After their
    fix `g111-frontend2` passes in 70 s.
  - **Rows in cold mode.** `g111-cs` (15 rows of `harness.command_surface`,
    111 s), `g111-br` (5 rows of `harness.browser`), `g111-ea` (3 rows of
    `harness.evidence_accounting`), `g111-rel` (3 rows of
    `harness.release`), `g111-web` and `g111-gen` pass.
  - **Presets.** `g111-contract` (50 s) and `g111-boundary`, the
    `runtime-boundary` preset (72 s), pass.
  - **The boundary slice.** `g111-beyond`, `SUITE=beyond-check`, cold with
    basic diagnostics: pass, 114 s.
  - **The one `check`.** `g111-check01`, cold with basic diagnostics: pass,
    428 s graph, 386 units and 1,905 rows. Phase 8's pair ran in 427 s and
    429 s. It is the full `check` the plan scheduled after the last code
    step, run because this change touches the row runner and modules on
    every unit's launch path.
  - **Checks.** `make generate`; `source-check` `generated`, `schema` and
    `catalog`; `lint` `go`, `scripts`, `types` and `frontend-boundary`;
    `make lint-markdown`.

### 18.17 Validation and Handoff (P9-8, done)

P9-8 validated Phase 9 under the Section 9 protocol (`CARTULARY_OUTPUT_MODE=ci`,
basic diagnostics, cache off, sequential) on the Phase 9 tree, which was
then uncommitted over `f67cebedb` (the owner has since committed it as
`c140d8180`), and measured the everyday metric with
`make cache-probe`.

- **Runs.** Every run passed at its first attempt.

  | Run | Result | Graph | Notes |
  | --- | --- | ---: | --- |
  | `p9-8-restore`, `p9-8-support` | Pass | 50 s, 41 s | Browser isolation before `ci`: the three restore rows and the support suite |
  | `p9-8-check01`, `-check02` | Pass | 431 s, 434 s | 386 units, 1,905 rows; 65 MB roots; compatible, 2.8 s apart |
  | `p9-8-ci01` | Pass | 1,186 s | 519 units, 2,661 rows; 95 MB root |
  | `p9-8-release01` | Pass | 435 s | 26 units, 7 release rows and the SeaweedFS gate |

- **Why a browser segment first.** No browser cohort had run since Phase 8,
  and `ci` is the first aggregate that holds them. Phase 9 changed the
  manifest, the fixture process and the acquisition validators on that
  path. Two short runs stood in for a failed 20-minute one.
- **The everyday metric (D55).** `make cache-probe` (`p9-8-probe`), normal
  cache mode, 779 s for the warm-up and the four probes.

  | Probe | Graph | Units re-run | Phase 8 | Target |
  | --- | ---: | ---: | --- | --- |
  | Unchanged | 62 s | 0 of 332 | 62 s, 0 | |
  | Leaf module, `internal/app/operator` | 169 s | 25 | 167 s, 25 | ≤ 300 s, met |
  | Hub module, `internal/modules/assessments` | 390 s | 148 | 386 s, 148 | ≤ a full `check`, met |
  | Tooling only, `internal/testutil/harnessplan` | 63 s | 14 | 64 s, 15 | |

  - **The probe files** are unchanged in Git afterwards.
  - **Distribution.** Over the last 150 commits, 2 invalidate every unit
    and 52 invalidate none; the median re-runs 266 s of estimated work. The
    second commit that invalidates everything is `f67cebedb`, which the
    window now holds.
- **No refused read and no retried service startup** in any P9-8 run.
- **The walls did not move, and were not meant to.** Phase 9 added coverage
  and diagnosis and narrowed Vitest keys. `check` is 4 s slower than Phase
  8's pair and `ci` 7 s, both inside the run-to-run variation.
- **Failures on the way were the steps' own, each found on a segment.**

  | Run | What it found | Fixed in |
  | --- | --- | --- |
  | `p9-1-beyond-reverted`, `p9-2-op-reverted`, `p9-3-op-unpinned` | Intended: each reverted or removed a fix to prove a check catches it | Restored |
  | `p9-5-boundary` | P9-4's summary section broke its own schema for a run cancelled during service startup, which then published no summary | 18.13 |
  | `g111-frontend` | Two fixture modules loaded the validator registry by a computed path; the boundary refused it | 18.16 |

- **What Phase 9 leaves.**
  - **A targeted check for boundary changes.** `make test-slice
    SUITE=beyond-check` runs the reusable work `ci` holds and `check` does
    not, about two minutes (18.9).
  - **A boundary failure explains itself.** A confined failure that names
    no refused file gets a hint with the command to rerun it outside the
    boundary, and `explain-run` repeats boundary lines (18.10). It did so
    twice in this phase.
  - **One rule for VCS stamping.** The pinned `GOFLAGS`, in every unit's
    environment (18.11).
  - **Retried service startups are announced** (18.12).
  - **Nested registration is deterministic** (18.13).
  - **One command for the everyday metric** (18.14).
  - **Vitest keys hold the validators their modules import** (18.16).
- **Open, for the owner.**

  | Item | What it is | Recommendation |
  | --- | --- | --- |
  | G105 | The `apps/web/e2e` workspace split. It would spare the six web source units in about 8 of 150 commits (18.15) | Leave it unless e2e churn grows; it is the phase's largest change for its smallest gain |
  | G110 | Operations run Go outside most of the pinned environment: cgo follows the host's C compiler, and a user's Go environment file can reach a cacheable operation (18.11) | Do it as its own step: it changes what static analysis and the vulnerability scan see |
  | G109 | The spec names `test_slice.v4`; the surface says `v5` | Correct the spec to `v5` unless the bump was a mistake |
  | Retention | 30.6 GiB in 2,385 roots, 0.6 GiB over budget. The preview removes 28 roots, 1.2 GiB | Run `make test-results-prune CARTULARY_DESTRUCTIVE_CONFIRM=test-results-prune` |
  | Commit | Phase 9 was uncommitted over `f67cebedb` | Done: the owner committed it as `c140d8180` |

- **Limits a reader should know.**
  - **Retained runs before P9-2** hold manifest v3, which the retained-run
    readers no longer accept. That includes the Phase 8 baselines; their
    figures are in this tracker.
  - **Every key changed several times in this phase** (the pins, the
    validators). The next `check` in normal cache mode is warm only for the
    tree as it stands.
  - **The registry by schema ID is still used** by 211 call sites outside
    the Vitest closures (18.16).
  - **No real retried service startup was observed.** That report is proven
    on seeded scopes (18.12).
  - **One `ci`, not a pair.** The plan called for one; `ci`'s variation is
    about ±60 s.
- **Handoff checklist for the next session.**
  - Read this section, Section 3 and the open rows of Section 4.
  - After a change to closures, the read boundary or unit launch, run
    `make test-slice SUITE=beyond-check` before reporting it verified.
  - After a change to what a run publishes at its end, run
    `make harness-contract SUITE=runtime-boundary`: it holds the cancelled
    run that P9-4's rows missed.
  - When a confined unit fails with no named file, read
    `make explain-run`, then run the hint's command. Do not use
    `READ_BOUNDARY=off` as verification.
  - Measure the everyday metric with `make cache-probe`, not by editing
    files.
  - Size a closure change by what-if membership against history, not by
    `cache-impact`'s per-origin totals (18.15).
  - In a module the row runner or a frontend workspace reaches, import the
    validators you use; do not import the contract facade or the registry.
  - Keep measurement runs sequential, and record every run ID used as
    evidence in Section 11.

## 19. Phase 10 Plan — One Reuse Rule and One Home per Fact

Status: approved by the owner on 2026-11-29 (D80, 19.5), with the
direction to carry each step through as its own workstream, update this
tracker after each, and close with the validation and handoff step. In
progress; each step's record follows 19.7. It was written on `c140d8180`,
the owner's commit of the Phase 9 tree.

Phase 9 closed with every target in Section 3 met (18.17). This plan looks
for the next gains in the two places the owner named: duplication in the
harness, and efficiency methods not yet used. Most of what it finds has one
of two causes. A fact about the harness has more than one home, so a change
to it is made several times. And whether a result may be reused is decided
by a list of unit kinds, so work whose result is a function of its inputs
still runs every time.

It carries Phase 9's three open items. G109 and G110 are scheduled here.
G105 closes as a by-product of G115 if that step passes its gate, and stays
unscheduled otherwise.

### 19.1 Findings

Evidence: the retained plans and unit events of `p9-8-ci01`, `p9-8-check01`,
`p9-8-release01` and the probe runs `p9-8-probe.unchanged`, `.leaf` and
`.hub`; the last 150 and the last 600 commits (from 2026-11-24 and from
2026-08-28); and source inspection. Nothing was run. Figures marked as
estimates come from scripts written for this plan, not from `cache-impact`.
G112 exists so that the next plan does not need such scripts.

- **Where a full run's time goes** (cache off, unit-seconds).

  | Units | `check` (`p9-8-check01`) | `ci` (`p9-8-ci01`) |
  | --- | ---: | ---: |
  | Go units, content-addressed | 317 units, 4,092 s | 378 units, 4,478 s |
  | Browser groups, never reused | none | 27 units, 4,422 s |
  | Vitest units | 13 units, 765 s | 13 units, 713 s |
  | Operations that declare `content_addressed` or `same_run` | 18 units, 195 s | 20 units, 220 s |
  | Operations with policy `none` | 26 units, 127 s | 61 units, 573 s |
  | Go units with policy `none` | 12 units, 116 s | 16 units, 148 s |
  | All units | 5,296 s | 10,555 s |

- **`ci` costs the same whatever changed.** Its 27 browser groups (22
  web-server-backed, 3,790 s; 5 accessibility, 632 s; 535 rows) run from
  second 4 to second 1,118 of the 1,186 s run. `harnessplan/browser.go` gives
  them policy `none` in four places.
  - **How often nothing they read changes (estimate).** No cohort has a
    closure today, so two path sets bound the answer. The broad set is every
    product, web, contract, fixture and service root and every harness
    directory a browser run loads. The narrow set leaves out Go and web test
    files and harness directories outside the browser and service code.
  - Of the last 150 commits, 61 touch nothing in the broad set and 107
    nothing in the narrow set. Of the last 600, 128 and 241.
- **The unchanged `check` floor is three chains.** In `p9-8-probe.unchanged`
  (62 s), 54 units run every time and hold 452 unit-seconds.
  - **By reason.** 38 units have policy `none` (295 s: 26 operations, 160 s,
    and 12 Go units, 135 s). Nine operations declare `content_addressed` and
    are reported `reusable_outputs_incomplete` (141 s). Seven declare
    `same_run` and are reported the same way (16 s).
  - **By end time.** The migration unit
    (`module.database_migrations.integration.concurrent_apply_locking`,
    51 s) ends the run at 61.6 s. `reference_pack_runtime_boundary` (45 s)
    ends at 53.5 s and `frontend_typecheck` (42 s) at 50.3 s. Every other
    unit has ended by 36.7 s.
  - **So D61 measured one chain.** Phase 8 found that reusing analysis
    verdicts saves no wall time, because the migration unit is longer
    (17.13). That is still true of either change alone. Together they bring
    the floor to about 37 s, a gain of about 25 s against D61's threshold of
    15 s.
  - The same 54 units are about half of the leaf probe's work (470 of 962
    unit-seconds).
- **Cache policy has three homes, and they disagree.**
  - **Operations.** The owner file states a `cache_policy` for each of 133
    policy units: 113 `none`, 13 `content_addressed`, 7 `same_run`. The
    cache registry lists 27 operations in profiles. Seven of those the owner
    marks `none` (six builds and `frontend_install`). The planner computes a
    third answer: in `check`, 2 of the 27 are ever reused.
  - **`same_run`.** The seven units that declare it are never eligible in a
    plan, so the runtime's `same_run` branches (`cache_linux.go`) are not
    reached from one.
  - **Rows.** `rowCachePolicy` in `compile.go` lists the classes. The
    registry adds 24 row exceptions, the owner file three row execution
    contexts, and `browser.go` its four literals.
- **Vitest reuse is per workspace.** The seven web units (701 unit-seconds,
  the longest 132 s) each hold the whole `apps/web` workspace: 2,191 files,
  and 2,517 for the unit with a fixture root. Any change to a web file
  re-runs all seven.
  - **Imports need no alias resolution.** Under `apps/web/src`, 6,427
    import specifiers are relative and 710 name a workspace package. None
    uses a path alias.
  - **What per-file keys would re-run (estimate, from a regular-expression
    scan).** There are 385 test files. The median one reaches 37 of 1,280
    source files; the 90th percentile reaches 229. Over the 267 commits of
    the last 600 that touch `apps/web` or `packages`, per-file keys re-run a
    median of 60% of the test files and a mean of 50%. 99 commits re-run a
    quarter or less, 29 re-run none (they touch only `e2e`, which is G105),
    and 74 re-run 90% or more.
- **The metric's window now measures harness work.** Of the last 150
  commits, 126 touch only harness, tooling and document paths. Ten touch
  Go product code and six touch web source. Of the last 600, 136 and 236 do.
  Section 3's product figures rest on a few commits.
- **A partial run's wall is its longest unit.** The leaf probe's 169 s is
  one Go unit of 36 rows that takes 160 s. `cache-impact` reports
  unit-seconds, which say nothing about that.
- **Duplication.**
  - **Two validation styles.** 306 call sites in 118 files under `tools`,
    `apps` and `scripts` validate by schema ID through the registry. Sixteen
    files import the validators they use (18.16). 173 files import the
    contract facade. Which style a module must use is a convention, held by
    one planner test and one line of the tooling instructions.
  - **Schema IDs as literals.** 716 harness schema IDs are written as string
    literals in 235 authored files under `tools/harness`,
    `internal/testutil` and `scripts`. The run-manifest ID is in 28 files.
    P9-2's bump from v3 to v4 edited each one, with about eight manifests
    built by hand in tests.
  - **Input types in three places.** A task-surface input type is named in
    the generator's validation (`task-surface/input-validation.mjs`), in the
    JavaScript contract (`harness-contract.mjs`) and in the planner
    (`harnessplan/surface.go`). P9-2's `operation_id` needed all three.
  - **The Go environment** (G110). Thirteen authored scripts and modules
    under `tools` handle `GOFLAGS` or `GOTOOLCHAIN` themselves, where one
    reader of the pins would do. Six build commands still pass
    `-buildvcs=false` as an argument. The Makefile holds default values for
    three pins (`GOFIPS140`, `NODE_VERSION`, `PNPM_VERSION`).
- **Not reopened.** Hub-module changes (D55, D79), capacity (D50 to D53) and
  `release-check`. Its 435 s is a 95 s package build and then three
  stand-up smokes in parallel (336 s, 279 s, 239 s), and release evidence is
  fresh by rule.

### 19.2 Gaps

| ID | Gap | Areas | Step | Priority |
| --- | --- | --- | --- | --- |
| G112 | The everyday metric's window measures harness work, and the instrument cannot size a candidate | Implementation, specification, documentation, tests | P10-1 | High |
| G118 | Schema IDs are literals in 235 files; manifests are built by hand in tests | Implementation, generated artifacts, tests | P10-2 | Medium |
| G117 | Two validation styles and a facade, separated by convention | Implementation, specification, tests | P10-3 | Medium |
| G119 | A task-surface input type is implemented in three places | Machine inputs, implementation, tests | P10-4 | Low |
| G110 | Operations compose their own Go environment; the Makefile copies pins | Specification, implementation, tests | P10-5 | Medium |
| G113 | Cache policy has three homes that disagree, and reuse is decided by unit kind | Specification, machine inputs, implementation, tests | P10-6 | High |
| G114 | 54 units run in every `check`; the 62 s floor is three chains judged one at a time | Specification, machine inputs, implementation | P10-7 | Medium |
| G115 | Vitest reuse is all or nothing for a workspace (holds G105) | Specification, implementation, schemas, tests | P10-8 | Medium |
| G116 | `ci` costs about 1,190 s whatever changed: browser cohorts are never reused | Specification, implementation, tests | P10-9 | High |
| G109 | The spec names `test_slice.v4`; the surface says `v5` | Specification | P10-0 | Low |

#### G112 — The instrument cannot size a candidate

- **Remediation.** Four changes to `cache-impact`.
  - **Classes.** It reports the distribution by class, and a class comes
    from the owners of the units a change-set reaches, not from a path list:
    none, harness-owned units only, or product rows.
  - **Window.** The everyday metric reads the commits that hold the last
    100 product change-sets, however many commits that is.
  - **Exclusive cost.** Beside each origin's total it reports the
    unit-seconds that would be spared if that origin left the closure, which
    is what P9-6 needed (18.15).
  - **Candidate closures and wall.** The plan carries a closure for every
    unit kind, eligible or not, so reuse of a kind can be sized before its
    policy changes. Each change-set also reports its longest invalidated
    unit.
- **Rationale.** Phase 9 sized two changes wrongly by hand, and every
  efficiency step below is gated on a number.
- **Long-term benefit.** A proposal's gain is a command's output, not a
  script that is gone a week later.
- **Compatibility and migration.** Report schema bump, cut over. Section 3's
  distribution row is restated once under the new window.
- **Risk if unresolved.** Steps P10-7 to P10-9 are judged on this plan's
  estimates.
- **Validation.** On one retained plan, an origin's exclusive cost equals a
  hand what-if that removes the origin; the class totals sum to the whole;
  the command writes nothing in the checkout.

#### G118 — Schema IDs as literals

- **Remediation.** Generation emits each registered schema's current ID as a
  named constant, in one JavaScript module and one Go package. Authored code
  refers to the constant or to the validator's `schemaID`, which every
  generated validator has carried since 18.16. Each document family that
  tests build by hand gets one builder in test support. A check in
  `source-check` refuses a literal harness schema ID in authored code.
- **Rationale.** A version is one fact. Every efficiency step below bumps a
  schema, so this step goes first.
- **Long-term benefit.** A bump edits the schema, its attachment and one
  builder.
- **Compatibility and migration.** No behavior change. Fixture files that
  are data, not code, keep their literal and are listed.
- **Risk if unresolved.** Each bump stays a sweep of 25 or more files, and a
  missed one is found by a failing run.
- **Validation.** The check passes with no literal left in authored code; a
  trial bump of the run-manifest schema on a scratch branch changes three
  authored files.

#### G117 — Two validation styles

- **Remediation.** Every module imports the validators it uses and calls
  `assertSchema`. The registry by ID stays for the callers that receive a
  schema ID as data, and only for them. The contract facade is deleted; its
  importers name the leaf modules. The existing harness import-boundary
  check holds both rules, in place of the planner test's convention.
- **Rationale.** 18.16 fixed the modules inside Vitest closures and left two
  styles. The remaining one is the same defect waiting for the next module
  that a row runner reaches.
- **Long-term benefit.** What a module validates is visible in its imports,
  and so in its closure.
- **Compatibility and migration.** Mechanical; no schema or behavior
  change. The 173 facade importers change one import line each.
- **Risk if unresolved.** A new import of the facade widens every key that
  reaches it, and only a full run shows it.
- **Validation.** The import check fails on a seeded facade import and on a
  by-ID call with a literal ID; `SUITE=beyond-check`; operation closures are
  no larger than before.

#### G119 — Input types in three places

- **Remediation.** The task-surface owner defines each input type as data:
  its pattern, or the registry its values come from. Generation gives both
  languages the same table. Each keeps one small interpreter and names no
  type in code.
- **Rationale.** Adding `operation_id` was three edits that had to agree.
- **Long-term benefit.** A new input type is an owner edit.
- **Compatibility and migration.** Task-surface owner schema bump; no
  command changes.
- **Risk if unresolved.** Low. The two layers drift, and Make accepts what
  the planner refuses.
- **Validation.** One table of accepted and refused values is fed to both
  interpreters and they agree; a type added to the owner alone is accepted
  by both.

#### G110 — One Go environment

- **Remediation.** The planner gives every unit the whole pinned Go
  environment, as it already gives Go units. Tools extend it and never
  compose one. The six `-buildvcs=false` arguments go. The Makefile's three
  pin defaults come from a generated include.
- **Rationale.** Static analysis, the vulnerability scan and the inventory
  now see whatever the host's C compiler and the user's Go environment file
  make them see. That is an input no key holds.
- **Long-term benefit.** One statement of the environment; cacheable
  analysis (G114) is then exact.
- **Compatibility and migration.** With `CGO_ENABLED=0`, the analysis tools
  stop loading files that build only with cgo. The step lists them first,
  and the owner confirms (D86).
- **Risk if unresolved.** Analysis results differ between hosts, and G114
  would reuse them.
- **Validation.** No authored file outside `goenv` and its JavaScript
  reader names a Go environment variable to set it; each analysis operation
  passes; a seeded user `GOFLAGS` changes no unit's result.

#### G113 — One reuse rule, one home

- **Remediation.**
  - **The rule.** REQ-807 states reuse as a property. A unit's result is
    reusable when every repository file it reads is in its key and it runs
    inside the read boundary; when every service state it reads is one it
    owns and the key identifies; when it declares what a reuse replays (row
    results, artifacts or a verdict); and when its evidence is not
    measurement, visual review, release evidence or a scan against an
    unkeyed database.
  - **One home.** An operation names its cache profile in the owner file
    and nowhere else. The registry keeps what a profile holds, and loses its
    operation lists. A row that the rule cannot judge from its catalog
    properties carries one exemption with its reason, in the catalog. The
    registry's row exceptions and the owner's row contexts move there.
  - **No silent refusal.** A declared policy the planner cannot honor is a
    planning error. `same_run` is deleted unless the step finds a plan that
    reaches it.
- **Rationale.** The list of kinds has grown by amendment. Each new kind
  needs a clause, and three files must agree on it.
- **Long-term benefit.** Whether a new unit kind is reusable follows from
  what it declares. The next two steps become data changes.
- **Compatibility and migration.** Owner, registry and catalog schema
  bumps, cut over. The step changes no unit's eligibility, so no key changes
  for a reason other than the schemas. Every record misses once.
- **Risk if unresolved.** Sixteen declared policies and seven registry
  entries keep saying what does not happen.
- **Validation.** The plan's eligible set is identical before and after,
  unit for unit; a seeded profile without a reusable output fails planning;
  the owner, registry and catalog each state a fact the others do not.

#### G114 — The floor

- **Remediation.** Under G113's rule, two groups qualify.
  - **Analysis verdicts.** An operation whose verdict is a function of its
    closure declares the verdict as its reusable output: the eight of the
    nine that are not the vulnerability scan (132 s), and each
    policy-`none` check the step shows to be confined and closed over its
    inputs.
  - **Rows that own what they change.** The 12 uncached Go units (135 s)
    are rows the list excludes by class: migration, lifecycle and
    process-exclusive work, and rows with a `none` context. A migration row
    owns the database it changes, and its key can hold the migrations, the
    test code and the image digest. The step judges each class by the rule
    and records, with the reason, the ones that stay fresh.
  - Rows that inspect host processes, and the vulnerability scan, stay
    fresh.
- **Rationale.** D61's measurement was right and its scope was one chain.
- **Long-term benefit.** Every probe class loses the same fixed cost.
- **Compatibility and migration.** REQ-807 names migration work as
  uncached; this changes it, so it needs D82. Release evidence already
  refuses a root with reused results (AC-172).
- **Risk if unresolved.** About 25 s and 450 unit-seconds in every `check`.
- **Validation.** Adopted only if the unchanged probe gains 15 s or more. A
  changed migration, a changed analysed file and a changed image digest each
  miss; the diagnostic run of each newly reusable unit passes confined.

#### G115 — Vitest reuse per file

- **Remediation.**
  - **Records per item.** The cache keeps one record for each of the
    planner's indivisible items: a Go row, a Vitest file. A unit runs the
    items whose records are missing and replays the rest. The record per
    unit goes; there is one mechanism.
  - **A Vitest file's closure** is its import graph through relative
    specifiers and workspace packages, the read directives found on that
    graph, the workspace's configuration and the runner's closure. A Go
    row's closure is its package's, as now.
  - **Enforcement per item.** The spike must show a way to hold each file
    to its own closure: Node's permission model for the file's worker, or a
    confined worker per file. A unit-wide boundary is not enough, because
    one file could read what only another declares.
- **Rationale.** Go units are keyed by what a package imports and Vitest
  units by a directory. Phase 9 rejected a per-file graph because it would
  need alias resolution (18.7). The web source uses none.
- **Long-term benefit.** A web change re-runs the tests that import it.
  G105 needs no workspace split: nothing under `src` imports `e2e`.
  Identity stops depending on how items were packed.
- **Compatibility and migration.** Cache record and plan schema bumps, cut
  over; every record misses once.
- **Risk if unresolved.** 701 unit-seconds for every web change, in 236 of
  the last 600 commits.
- **Validation.** Gate first: P10-1 shows a mean re-run of 60% or less over
  the window's web change-sets, and the spike holds one file to its closure
  at a cost of 5% or less on the Vitest lane. Then: a file that imports or
  reads outside its closure fails, naming the path; an `e2e`-only change
  re-runs no source test; the cached one-row slice stays at or under 0.8 s.

#### G116 — Browser cohorts

- **Remediation.** A browser cohort becomes reusable under G113's rule.
  - **Its key** holds the store keys of the product binaries it starts, the
    web build's key, its spec files and what they import, the Playwright
    configuration and browser revision, the service image digests and the
    seed template.
  - **Its boundary** is the read boundary on the cohort's processes. If the
    browser cannot start inside it, the spike tries a browser started
    outside the unit and reached by connection, as services are.
  - **Its state** is already owned: a reused allocation is reset once
    before a cohort sees it (AC-034).
  - Visual rows stay fresh. A failed cohort is never recorded.
- **Rationale.** The cohorts are 42% of `ci`'s work and nearly all of its
  wall. Their inputs are enumerable, and most are already keyed for other
  units.
- **Long-term benefit.** `ci` after a change that no cohort reads costs
  about what `check` does. That is at least one commit in five by the
  estimate.
- **Compatibility and migration.** REQ-807 and the browser sections change;
  D84. Release evidence keeps refusing reused roots.
- **Risk if unresolved.** `ci` stays a 20-minute command for a
  documentation change.
- **Validation.** Gate first: the spike runs one web-server-backed and one
  accessibility cohort confined, and P10-1 shows that at least 20% of the
  window's change-sets leave every cohort reusable. Then: a changed spec
  re-runs only the cohorts that hold it; a changed server file re-runs all;
  an unchanged `ci` in normal cache mode is measured once.

#### G109 — The spec's command version

- **Remediation.** The spec's table and example say `v5`, as the surface
  and every manifest do (D87).
- **Validation.** `make lint-markdown`.

### 19.3 Workstreams

| Step | Work | Depends on | Exit |
| --- | --- | --- | --- |
| P10-0 | Record the approval; correct the spec's command version (G109) (done, 19.8) | Approval | `lint-markdown` passes |
| P10-1 | The instrument and the metric's window (G112) (done, 19.9) | P10-0 | G112 validation; gate figures for P10-7 to P10-9 recorded |
| P10-2 | Schema ID constants and fixture builders (G118) (done, 19.10) | P10-0 | G118 validation |
| P10-3 | One validation style; the facade removed (G117) (done, 19.11) | P10-2 | G117 validation |
| P10-4 | Input types as owner data (G119) (done, 19.12) | P10-0 | G119 validation |
| P10-5 | One Go environment (G110) (done, 19.13) | P10-0, D86 | G110 validation |
| P10-6 | One reuse rule and one home (G113) (done, 19.14) | P10-1, P10-2 | G113 validation; one `check` |
| P10-7 | The floor (G114) (done, 19.15) | P10-5, P10-6, D82 | G114 validation |
| P10-8 | Records per item; Vitest files (G115, G105) (stopped at its gate, 19.9) | P10-6, D83 | G115 validation |
| P10-9 | Browser cohorts (G116) (stopped at its spike, 19.16) | P10-6, D84 | G116 validation |
| P10-10 | Validation and handoff (done, 19.17) | All | Protocol passes; handoff written |

- **Order.** The duplication steps come first because each efficiency step
  bumps schemas and adds validators, and both cost less after P10-2 and
  P10-3. P10-6 changes every key once, so it takes the one `check`. P10-7,
  P10-8 and P10-9 are independent of each other.
- **Gates.** P10-7, P10-8 and P10-9 each start with a number from P10-1,
  and P10-8 and P10-9 with a spike. A step that fails its gate stops and
  goes back to the owner. Narrowing a key without enforcement is not
  proposed, as in Phase 8.
- **Risks by step.**
  - **P10-2, P10-3.** Wide mechanical edits. Each lands by harness
    directory, with that directory's rows.
  - **P10-5.** Analysis sees fewer files with cgo off. The step lists them
    before it changes anything.
  - **P10-6.** A schema cutover across three owner files. The eligible set
    must be identical before and after.
  - **P10-7.** A reused verdict from a tool whose inputs are not all
    files. Each operation runs confined before it qualifies.
  - **P10-8.** No way to hold one file to its closure at an acceptable
    cost. The gate stops the step, and G105's split is then the open
    alternative.
  - **P10-9.** The browser cannot run confined, or a cohort reads state no
    key holds. The spike covers both; a cohort that cannot be confined is
    not reused.

### 19.4 Validation Protocol

Section 9 applies, with the owner's standing directions.

- **Each step.** The rows it changes, in cold mode, with
  `SUITE=beyond-check` for any closure, boundary or launch change. `make
  generate` with `source-check` (`generated`, and `schema` for a schema or
  structured-input change); the matching `lint`; `harness-contract
  SUITE=contract` for harness mechanics, and `SUITE=runtime-boundary` for
  anything a run publishes at its end.
- **Full runs.** One `check` after P10-6. P10-10 runs the paired `check`,
  the probes through `make cache-probe` with a web-leaf probe added, one
  `ci` with the cache off, one unchanged `ci` in normal cache mode if P10-9
  landed, and one `release-check`.
- **Targets to confirm.** An unchanged `check` at or under 40 s (62 s now).
  An unchanged `ci` in normal cache mode at or under 180 s (about 1,190 s
  now). A harness schema bump that edits three authored files.

### 19.5 Decisions

| ID | Decision | Recommendation and outcome |
| --- | --- | --- |
| D80 | Phase 10 scope and order | Approve as 19.3. P10-4 is the one to drop if less is wanted. **Approved with the plan, 2026-11-29** |
| D81 | Reuse as a property, with one home (G113) | Adopt. The alternative keeps the list of kinds and adds exceptions for analysis and browser work. **Approved with the plan, 2026-11-29** |
| D82 | The floor (G114) | Reuse analysis verdicts, and rows that own what they change, migration rows included. Adopt at a gain of 15 s or more, D61's threshold applied to the chains together. **Approved with the plan, 2026-11-29** |
| D83 | Records per item and per-file Vitest keys (G115) | Adopt through the gate. It reopens an alternative Phase 9 rejected, on the evidence that no alias is used; G105's workspace split is the alternative. **Approved with the plan, 2026-11-29** |
| D84 | Reusable browser cohorts (G116) | Adopt through the gate. The alternative leaves `ci` at about 1,190 s for every change. **Approved with the plan, 2026-11-29** |
| D85 | One validation style (G117) | Direct imports everywhere; the registry by ID only where the ID is data. **Approved with the plan, 2026-11-29** |
| D86 | The whole pinned Go environment for every unit (G110) | Adopt, after the step lists what analysis stops seeing with cgo off. **Approved with the plan, 2026-11-29** |
| D87 | The spec's `test_slice` version (G109) | `v5`. **Approved with the plan, 2026-11-29** |
| D88 | The metric's window (G112) | The commits that hold the last 100 product change-sets, reported by class. **Approved with the plan, 2026-11-29** |

Each decision was to be confirmed with the owner again before its step
starts. The owner's direction of 2026-11-29 to carry the phase through to
its handoff stands as that confirmation for the recommendations above; a
step whose gate fails stops there, is recorded, and goes back to the owner
in the handoff. The retention prune (18.17) is not part of this plan and
still needs the owner's confirmation.

### 19.6 Specification Amendments

| ID | Clause | Change | Gap |
| --- | --- | --- | --- |
| A48 | Command and schema tables for `cache-impact`; Section 3 of this tracker | Classes, the window, exclusive origin cost, candidate closures, longest invalidated unit (adopted, 19.9; TH-HARNESS-AC-200) | G112 |
| A49 | Schema registry section | Generated constants for current schema IDs; no literal ID in authored code (adopted, 19.10: one name per schema, harness code only; TH-HARNESS-AC-201) | G118 |
| A50 | REQ-807 facade rule (A47) | One validation style; the import check holds it (adopted, 19.11, in the schema check; Section 4.1 amended) | G117 |
| A51 | Command input table | Input types are owner data (adopted, 19.12; TH-HARNESS-AC-202) | G119 |
| A52 | Section 3.3 Go environment | Every unit runs under the pinned environment; Make's pin defaults are generated (adopted, 19.13; TH-HARNESS-AC-203) | G110 |
| A53 | REQ-807 owner section; owner, registry and catalog schemas | Reuse as a property; one statement of a unit's profile; an undeliverable policy is a planning error; `same_run` removed (adopted, 19.14; REQ-060 and REQ-876 follow; TH-HARNESS-AC-204) | G113 |
| A54 | REQ-807; TH-HARNESS-AC-172 | Verdicts as reusable outputs; rows that own what they change (adopted, 19.15: also the `snapshot` strategy, REQ-876's Git row, TH-HARNESS-AC-205) | G114 |
| A55 | REQ-807; cache record and plan schemas | Records per item; a Vitest file's closure; enforcement per item (not adopted: P10-8 stopped at its gate, 19.9) | G115, G105 |
| A56 | REQ-807; browser sections; TH-HARNESS-AC-172 | Reusable browser cohorts and what their key holds (not adopted: P10-9 stopped at its spike, 19.16) | G116 |
| A57 | Command table and example | `test_slice.v5` (adopted, 19.8) | G109 |

### 19.7 Rejected Alternatives

| Alternative | Reason |
| --- | --- |
| Keep the list of unit kinds and add clauses for analysis and browser work | Each new kind needs another clause, and the three homes stay |
| Reuse browser cohorts or Vitest files without enforcement | A key is exact only if the unit cannot read what it leaves out (Phase 8) |
| Select tests by changed files (`vitest --changed`, Playwright's changed-only mode) | A test that was skipped is not evidence that it passes |
| Vitest records per test, not per file | Tests in a file share module state; the file is the runner's unit of isolation |
| Keep schema ID literals and add a check for stale ones | It guards the duplication instead of removing it |
| Leave input validation to the Go planner alone | Not every command reaches the planner |
| A lower Go packing bound, to shorten partial runs | Every full run would pay for more fixture generations. P10-1 reports the longest invalidated unit first |
| Reuse `release-check`'s stand-up smokes | Release evidence is fresh by rule |
| More browser lanes | D50 to D53 stand |

### 19.8 Record and Correct (P10-0, done)

- **The approval.** The owner approved the plan on 2026-11-29 and directed
  that each step run as its own workstream, that this tracker be updated
  after each step and before the next, and that the phase close with
  P10-10. D80 to D88 are recorded as approved in 19.5.
- **The spec's command version (G109, D87).** The command table and the
  internal-partition example in the Testing Harness NLSpec now name
  `cartulary.harness.command.test_slice.v5`, as the task surface and every
  run manifest have since `cc8c87c41`. No other spec line names a
  `test_slice` version.
- **Validation.** `make lint-markdown`. No code, generated artifact or
  product check changed.

### 19.9 The Instrument and the Window (P10-1, done)

- **Decision.** D88 (the window) and the step as planned; the owner's
  direction of 2026-11-29 covers its start.
- **What changed.** `make cache-impact` reports `cartulary.harness_cache_impact.v3`
  (cut over from v2). The spec's Section 7.4 paragraph, command and input
  tables, the closure-scan paragraph and TH-HARNESS-AC-200 state it (A48).
  - **Class by owner.** A change-set's class is `product` when it reaches,
    through any closure, a unit with a row a product owner owns (or an
    operation a product owner owns), `harness` when it reaches only the
    harness's units, and `none` otherwise. The old `class` is now `reach`
    (`none`, `some`, `all` of the eligible units).
  - **`WINDOW=<n>`** reads first-parent commits back from HEAD until it has
    `n` product change-sets, up to 2,000 commits, and reports them oldest
    first. The summary's product distribution is the everyday metric (D88).
  - **Exclusive cost.** Each origin reports the invalidated units, and their
    work, whose every changed path it alone brought. The planner recomputes
    the closures with every contributor of each member (`members` keeps the
    later contributors only when it tracks them, so planning a run pays
    nothing), and refuses a plan whose eligible closures it does not
    reproduce.
  - **Candidate closures.** A closure for every unit kind, reused or not:
    each Go row on its package's closure, each Vitest file on its import
    graph, each browser group on its specs' and the Playwright
    configuration's graphs, its runner and stack packages, the binaries and
    web bundle it serves, its fixtures and services, and each operation not
    reused today on its profile's roots. Visual and measurement cohorts,
    operations no profile lists and graphs that cannot be followed are fresh.
    No candidate closure is a key; planning a run computes none.
  - **Floors and the longest unit.** The units no change spares and the
    longest of them; the units that would still run if every candidate kind
    were reused; and each change-set's longest unit.
- **Two corrections the instrument needed.**
  - **The Vitest runner declared too much.** Its reads directive named the
    whole `apps/web/src/testing` directory; every Vitest invocation loads
    only the two setup files, which import only installed packages. The
    directive now names those two files. A file's candidate closure fell
    from 866 files to 115, and the read boundary of the package workspaces'
    Vitest units narrowed with it; their rows pass confined (below).
  - **The stack's Go code is a cohort input.** A cohort's result depends on
    the harness code that starts, resets and stops its stack
    (`internal/testutil/harnessfixtures`) as a Go row's depends on the Go
    row runner, so the candidate holds that package's closure.
- **Findings.**
  - **No change-set reaches only the harness's units.** Over 401 commits,
    101 reach no unit and 300 reach a product-owned unit: harness code
    reaches product rows through the row runners and shared test support.
    The product window is therefore the last change-sets that reach any
    unit, docs-only commits excluded.
  - **The everyday metric under the window** (`check`, 100 product
    change-sets in 153 commits): median 819 s and 90th percentile 5,023 s of
    invalidated work; median longest unit 137 s. Section 3 is restated.
- **Gate figures** (from the command's own output, `WINDOW=100` and
  `WINDOW=300`; the second reads 401 commits).

  | Step | Gate | Figure | Result |
  | --- | --- | --- | --- |
  | P10-7 | Unchanged `check` gains 15 s or more (measured after) | 54 units (417 s) always run; the longest is the migration unit, 61 s. If every candidate kind were reused, 20 units (129 s) would still run, the longest `harness.source_generated`, 23 s | Expected to pass; decided by `cache-probe` |
  | P10-8 | Mean re-run of 60% or less over the window's web change-sets | Per-file Vitest keys re-run a mean of 71.3% (median 100%) of today's Vitest work over the 41 change-sets of 153 that re-run a narrowly keyed Vitest unit, and 71.3% over 161 of 401. Over the change-sets that also touch `apps` or `packages`: 55% of 12, and 65% of 91. Harness changes reach every file through the runner and re-run all of them under either key. Over 401 commits per-file keys would spare 29,091 of 108,407 Vitest unit-seconds (27%) | **Fails** |
  | P10-9 | At least 20% of the window's change-sets leave every cohort reusable | 88 of 153 (57.5%) and 179 of 401 (44.6%) change-sets re-run no reusable cohort; among product change-sets, 35 of 100 and 78 of 300. The three visual and measurement cohorts stay fresh. Cohorts are invalidated all together or not at all: the server binary and the web bundle, whose declared inputs hold all of `apps/web`, are in every cohort's key | **Passes** |

  Per-row Go records (not a step of this plan) would re-run a mean of 80%
  to 87% of today's Go work over the change-sets that re-run a Go unit.
- **P10-8 stops at its gate.** The plan says a step that fails its gate
  stops and goes back to the owner; it does, with G105's workspace split as
  the open alternative (18.15). The figures above are the record for that
  decision.
- **Validation.**
  - **Planner tests** (`TestCacheImpact`, `TestPlanPreparation`): fixture
    classes, reach, exclusive cost, candidate impacts, floors and summary;
    the window over a fixture history; in the real repository every
    candidate row and file holds nothing its unit's closure lacks, most
    Vitest files hold under a quarter of it, and four directives' exclusive
    cost equals what a planner that leaves the directive out spares.
  - **Rows in cold mode.** `p10-1-planner`, `p10-1-planner2` (the planner
    row); `p10-1-package.grid_adapter`, `.ui`, `.view_contracts`,
    `.protocol_ts`, `.test_utils`, `p10-1-reporting`, `p10-1-workbook` (the
    Vitest units whose boundary narrowed); `p10-1-beyond`
    (`SUITE=beyond-check`, 111 s); `p10-1-contract`, `p10-1-contract2`. All
    pass.
  - **Checks.** `make generate`; `source-check` `generated`, `schema` and
    `surface`; `lint` `go` and `scripts`; `make lint-markdown`.

### 19.10 Schema IDs from One Home (P10-2, done)

- **Decision.** The step as planned, with one design change recorded here:
  generation emits one name per schema, not one module and one package for
  all of them.
- **Why not one module and one package.** A module or package that names
  every schema changes whenever any schema does, so every cache key that
  holds it would too: the G111 defect again for Vitest closures, and for Go
  a constants package that the Go row runner imports would put every
  schema's version into every Go unit's key. Of the last 401 commits, 95
  touch a schema; 86 of them re-run only part of `check` today, some as
  little as 19 of 332 units. With one shared package all 95 would re-run all
  332.
- **What generation emits** (A49, TH-HARNESS-AC-201).
  - **Go.** One package per registered schema,
    `internal/testutil/schemaids/<family>` (271 packages), each with
    `const ID`. A package that names one schema holds that schema's version
    and no other's.
  - **JavaScript.** The generated validators are named for the family, not
    the version (`validateCartularyHarnessRunSummary.cjs`), and carry
    `schemaID`. A bump changes the validator's bytes, never its name, so no
    importer changes.
  - **One version per family.** Generation refuses a second registered
    version of a family. The one family that had two,
    `postgres_readiness_diagnostic` (v3 and v6), had no reader of v3: v3 is
    retired.
- **What changed in harness code.** Every registered schema ID written as a
  string in Go, JavaScript or TypeScript under `tools`, `internal/testutil`
  and `scripts` now comes from the generated names: about 600 JavaScript
  and 300 Go string literals in about 250 files, including about 60 IDs
  inside longer strings (schema paths, fixture documents, child-process
  source), which now splice the constant in.
  - **By-ID validation with a literal ID** (124 call sites) became
    `assertSchema(<validator>, value)` with the validator imported, which is
    what P10-3 asks of every module; P10-3 takes the rest.
  - **The generator chain** (the foundation generator, the instrumentation
    definitions and the lifecycle policy) runs before the validators exist,
    so it reads the registry by family (`registeredSchema`) instead of
    naming a version.
  - **The run-document builder.** Seven JavaScript test modules built whole
    run manifests and capability snapshots by hand; they take them from
    `tools/harness/test-support/run-documents.mjs`.
- **The check.** `harness.json_shape_check` (`source-check CHECK=schema`)
  refuses a registered schema ID inside any string token of harness code,
  whole or embedded, and names the file and line. It reads Go with a small
  lexer and JavaScript and TypeScript with the TypeScript parser, so
  comments and regular expressions are not strings. Outside the rule: JSON
  data (a document names its own schema), shell scripts, the Go modules
  nested in the checkout (they cannot import the root module), generated
  paths and product code.
- **How the sweep was made.** A first regular-expression pass replaced IDs
  inside longer strings as if they were whole literals; Go vet and the
  parse check caught it, and a Go-scanner and TypeScript-AST pass put each
  string back. The conversion that stands was made by the lexer-based tools
  alone.
- **What the first segment round found** (`p10-2-contract-full`, 10 of 61
  units failed; three owner slices failed). All were defects of the
  conversion, fixed before the rerun:
  - **Imports in child-process source.** The regular-expression pass placed
    some validator imports after an `import` line inside a template string
    that is code for a child process: the module lacked the import and the
    child got a dangling one (four release-evidence test modules).
  - **Two builder imports** (one missing, one with a wrong relative path).
  - **A TypeScript type** that named a value (`ir-incident.mts`); a type
    names the schema field as a string.
  - **Product generators in scope.** The rule first covered all of `tools`.
    The reference-pack isolation step runs product generators in a
    hermetic copy of their declared inputs, which holds no harness
    validator. The rule now covers harness code, and the product
    generators' conversions are reverted.
  - **Reference-pack audit validators** share the validator compiler, and
    their loader names the version: they keep versioned names
    (`versionedValidatorFilename`).
  - **Stale generation.** The check module was edited after the last
    `make generate`; the nested real commands saw stale generated inputs.
  - One fix was applied while `p10-2-beyond` ran, so that run counts as
    discovery only; `p10-2-beyond2` is the evidence.
- **The trial bump.** On the working tree, the run manifest went from v4 to
  v5 and was restored afterwards (status and diff byte-identical). It edited
  four authored files: the schema (renamed), its registry entry, and the two
  schemas that refer to it by `$ref` (`harness_runtime_plan.v12`,
  `ui_review_bundle.v3`). No harness code changed. The literal check, Go vet,
  the planner tests and a manifest-building JavaScript test (57 of 57)
  passed on the bumped tree. The plan expected three files; the fourth is
  a second schema that embeds the manifest, which is a real dependency on
  its version, not duplication.
- **Validation.**
  - **First round** (cold): `p10-2-contract-full` failed 10 of 61 units, and
    `p10-2-harness.command_surface`, `.evidence_accounting` and
    `.generated_artifacts` failed, on the defects above;
    `p10-2-harness.release` and `.test_catalog` passed.
  - **After the fixes** (cold): `p10-2-types` (the frontend typecheck),
    `p10-2-cs2` (seven command-surface rows, the real-output, reference-pack
    and web-lifecycle rows among them), `p10-2-ea2`, `p10-2-ga2`,
    `p10-2-rel2`, `p10-2-beyond2` (`SUITE=beyond-check`, 115 s),
    `p10-2-contract` and, after the family helper, `p10-2-ga3` and
    `p10-2-contract2`. All pass.
  - **Not rerun:** the two real-output rows that run a whole nested `check`
    (`real_output_check`, `_machine`); P10-6's `check` covers them.
  - **Checks.** `make generate`; `source-check` `generated`, `schema` and
    `surface`; `lint` `go`, `scripts` and `types`; `make lint-markdown`;
    the unit tests of the family rule and the literal check.

### 19.11 One Validation Style (P10-3, done)

- **Decision.** D85 as planned: direct imports everywhere; the registry by ID
  only where the ID is data.
- **The facade is gone.** `tools/harness/contract/index.mjs` re-exported 20
  contract modules, the registry by ID among them, so every module that
  imported it held all of them in its key. Its 157 static importers (138 in
  `tools/harness`, 19 in `tools/release-evidence`, and three product-side
  tools) now import the module that defines each name, rewritten from the
  facade's own export list with the TypeScript parser. Four dynamic and two
  shell-embedded imports were pointed at their leaf modules by hand.
- **By-ID calls with a known schema are gone.** P10-2 turned the 124 calls
  that named a literal ID into `assertSchema(<validator>, value)`; this step
  turned 52 more whose ID was a validator's `schemaID`, directly, through a
  module constant, or through a document constant whose `schema_id` is one.
  What remains on the registry: 98 calls that validate a document against
  its own `schema_id`, which is data, and 26 calls in small helpers that are
  handed an ID (`writeValidatedJson(file, schemaID, value)` and the like).
  Some helpers' callers pass a document's own `schema_id` and others a
  validator's `schemaID`; turning their parameter into a validator is a
  signature change across files, left as a residual (below).
- **What the segments found.** One test imported the facade as
  `../index.mjs`, which the importer search and the check's prefilter both
  missed (`p10-3-contract-full`, 1 of 61 units failed; the nested real
  `check` passed). The test imports the artifact reader now, and the
  prefilter looks for any `index.mjs`. Two files were edited while
  `p10-3-beyond` ran; its one failure (a whole-snapshot row that compares
  the prepared frontend identity with the tree) and the generated drift in
  `p10-3-harness.generated_artifacts` came from those edits and passed on
  rerun.
- **The rules, in the schema check** (`harness.json_shape_check`, with the
  P10-2 literal rule): an import of the removed facade, and a registry call
  whose schema is an imported validator's own `schemaID`, directly or
  through a constant, are refused with file and line. A call on a
  document's own `schema_id` passes. The planner test keeps refusing a
  Vitest key that holds the registry.
- **Spec.** REQ-807's validation paragraph (A50), Section 4.1 (contract
  behavior has no facade) and TH-HARNESS-AC-199 and AC-201; the tooling
  instructions say the same.
- **Residual.** The 26 helper calls that take an ID parameter. They are not
  in any Vitest closure, and a helper whose callers all pass a validator's
  `schemaID` would read better taking the validator; that refactor is
  recorded for the next plan, not done here.
- **Validation** (cold). `p10-3-planner`; `p10-3-contract-full` (60 of 61
  units, the nested real `check` among them); `p10-3-harness.command_surface`,
  `.evidence_accounting`, `.release`, `.test_catalog`, `.browser`; after the
  fix and regeneration `p10-3-assurance`, `p10-3-ga2` and `p10-3-beyond2`
  (`SUITE=beyond-check`, 111 s). All pass. Checks: `make generate`;
  `source-check` `generated`, `schema`, `surface`; `lint` `go`, `scripts`,
  `types`; `make lint-markdown`; the style rule's unit cases.

### 19.12 Input Types as Owner Data (P10-4, done)

- **Decision.** The step as planned.
- **The table.** The task-surface owner (v5) gains `input_types`: 16 types,
  each a kind (`literal`, `enum`, `pattern`, `list`, `text`, `integer`,
  `target`, `path`, `build_output_path`, `url`) with the kind's parameters
  and the requirement a refusal states. The generated manifest (v17)
  carries it.
- **One interpreter per language, naming no type.** The JavaScript
  contract's per-type branches and the Go planner's switch (which knew only
  the seven types graph commands used) are replaced by interpreters of
  kinds. A type no table declares is refused; generation refuses an unknown
  kind, a missing parameter, a duplicate type and a pattern that ECMAScript
  or RE2 cannot compile.
- **Drift it removes.** The two layers disagreed on row IDs: the
  JavaScript pattern refused a `phaseN` or `fe_pN` segment by lookahead and
  the Go pattern did not check it. The table states the rule once, as a
  pattern and a forbidden pattern both engines compile.
- **Cleanups.** `OPERATOR_BIN`'s special case by input name is a type of
  its own (`build_output_path`); two types no input used
  (`positive_decimal`, `task_surface_report_args`) are gone; integers
  accept leading zeros and canonicalize, as positive integers already did.
- **Validation.** One case table (`input-type-cases.json`, 37 values) is
  checked against both interpreters, with a type added to the owner alone
  and an undeclared type; the generator's refusals have unit cases. Rows in
  cold mode: `p10-4-planner`, `p10-4-cs` (the command-surface slice, which
  runs the public-input tests), `p10-4-ga`, `p10-4-contract`. All pass.
  Checks: `make generate`; `source-check` `generated`, `schema`, `surface`;
  `lint` `go`, `scripts`; `make lint-markdown`.

### 19.13 One Go Environment (P10-5, done)

- **Decision (D86).** Adopted after the listing the plan asked for: no Go
  file in the repository builds only with cgo (no `import "C"`, no cgo
  build constraint), so with cgo off no analysis stops seeing a file.
- **Every unit gets the whole pinned environment.** The planner put only
  the pinned `GOFLAGS` into operations (P9-3); it now puts every pinned
  variable (`CGO_ENABLED`, `GOENV`, `GOWORK`, `GO111MODULE`, `GOOS`,
  `GOARCH`, `GOAMD64`, `GOEXPERIMENT`, `GOFLAGS`, `GOTOOLCHAIN`,
  `GOFIPS140`) into every unit that runs a command, unless the unit sets it
  (a race unit keeps cgo). Static analysis, the vulnerability scan and the
  inventory no longer see the host's C compiler or a user's Go environment
  file. Every key changes once.
- **Make states no pin.** The Makefile's five pin copies (Go toolchain,
  cryptographic module selector, Node, pnpm, testcontainers) are replaced by
  an include, `tools/toolchain_pins.generated.mk`, which generation renders
  from the pins. The check that compared the copies with the pins is
  deleted with them.
- **Tools.** The four static-analysis wrappers and the inventory stop
  setting `GOWORK=off`, which every unit now carries; they still extend
  `GOFLAGS`.
- **What stays, and why** (the plan's validation said no authored file
  outside `goenv` and its JavaScript reader names a Go variable to set it;
  three kinds remain, each on purpose):
  - toolchain readiness and qualification set `GOTOOLCHAIN=local` or vary
    `GOFIPS140` to probe or compare a setting;
  - installed-readiness checks set offline module sources;
  - the reference-pack builds compose a hermetic environment for product
    artifacts whose bytes are pinned. Changing their build environment is a
    product change, outside this plan, as their schema IDs were in P10-2.
- **Validation** (cold).
  - **The analysis operations, through their own targets** (the owner's
    standing direction for analyzer changes): `p10-5-lint-go`,
    `p10-5-backend-boundary`, `p10-5-gosec`, `p10-5-gosec-audit`,
    `p10-5-vuln`, `p10-5-errdecl`, and the inventory row
    (`p10-5-release`). All pass under the whole pinned environment.
  - **A seeded user Go environment file** (`p10-5-user-goenv`, `GOENV`
    naming a file that sets `GOFLAGS=-mod=vendor`): `lint CHECK=go`
    passes. What it proves is narrow: the caller's `GOENV` never reaches a
    unit, whose environment is default-deny. The user's default Go
    environment file is closed off by the pinned `GOENV=off` every unit now
    carries, which the planner test asserts.
  - **Fixtures.** The first contract run (`p10-5-contract`) failed: two
    fixture checkouts copied the Makefile without the new include, the
    foundation fixture lacked the pins, and the toolchain test still
    mutated a Makefile pin copy. Fixed; `p10-5-pins`, `p10-5-cs`,
    `p10-5-ea` and `p10-5-contract2` pass.
  - **Also:** `p10-5-planner` (the compile test now checks every pinned
    variable on every unit), `p10-5-toolchain`, `p10-5-beyond`
    (`SUITE=beyond-check`, 111 s); `source-check` `generated`, `schema`;
    `lint` `shell`; `make lint-markdown`.

### 19.14 One Reuse Rule and One Home (P10-6, done)

- **The rule** (A53, REQ-807). Reuse is a property: a unit's result may be
  reused when its reads are keyed, the service state it reads is its own,
  it declares what a reuse replays, and its evidence is not fresh by
  nature. The specification states it once; the list of uncached kinds and
  the vulnerability clause are folded into it, and TH-HARNESS-AC-204 holds
  it.
- **One home for each fact.**
  - **Owner** (`harness_work_graph_owner.v16`). An operation names its
    profile, `cache_profile`, and only the three that are reused do:
    `harness.backend_module_boundary_check`,
    `harness.frontend_import_boundary_check` and
    `harness.release_inventory_artifacts`. The per-operation `cache_policy`
    is gone (13 operations declared `content_addressed` and 3 of them were
    reused; 7 declared `same_run`), and so is the row execution contexts'.
  - **Registry** (`harness_cache_registry.v6`). It says what a profile holds
    and names no operation and no row: `operation_ids`, `policy`,
    `row_exceptions` and `requires_vulnerability_database_revision` are
    gone. So are three of its eight profiles, which no reused unit used:
    `build_outputs` (the artifact store keys builds), `run_setup` (setup
    always runs) and `go_vulnerability_scan` (the scan's database is in no
    key, so it always runs).
  - **Catalog** (`test_family_manifest.v16`). A row the rule cannot judge
    from its properties carries a `reuse_exception`: 27 rows, 13
    `whole_repository`, 8 `process_inspection`, 3 `kernel_sandbox`, and 3
    `host_state`, the rows the owner's contexts used to opt out.
- **Policy is derived.** A unit's policy is `content_addressed` or `none`.
  `same_run` is deleted from the work graph (v12), target plan (v8),
  runtime plan (v13) and cache record (v3), and the runtime's same-run store
  with it: identical units already run once per run by ID and digest.
- **No silent refusal.** Planning fails, naming the unit or profile, on a
  profile named by an operation with no reusable output or one that
  publishes evidence beyond its row and unit results, an unknown profile or
  a row profile on an operation, two profiles keying one runner, a reuse
  exception of an unknown reason or on a runner no profile keys, and a
  profile nothing uses (added during validation, when the scan's profile
  was found unused). The runtime plan's ineligibility reasons shrink to the
  two a plan can now hold, `policy_none` and `mode_off`, and its facts and
  the cache record lose `vulnerability_database_revision`.
- **Eligibility unchanged** (the plan's validation). Planned in normal
  mode before and after the cutover, `check` has 386 units, 332 eligible,
  and `ci` 519, 394 eligible: the same units under the same profiles. The
  16 units of `check` (17 of `ci`) that the planner refused silently as
  `reusable_outputs_incomplete` are now `policy_none`, because nothing
  claims they are reusable.
- **Validation** (cold).
  - **First pass.** `p10-6-src-schema`, `-src-generated`, `-src-catalog`,
    `-src-surface`, `-browser`, `-ea`, `-beyond` (`SUITE=beyond-check`)
    and `-contract` pass. `p10-6-lint-go` failed on the now unused
    vocabulary of declared policies, and `p10-6-cs` on a planner test that
    still expected the scan's silent refusal. Both were leftovers of the
    cutover; fixing them removed the scan's dead profile and fields.
  - **Second pass.** `p10-6b-src-schema`, `-src-generated`, `-src-catalog`,
    `-lint-go`, `-lint-scripts`, `-cs`, `-ea`, `-rel` (the SeaweedFS
    evidence row, whose fixture lost the dead field), `-contract` and `-rb`
    (`SUITE=runtime-boundary`) pass, and the planner package passes
    directly. The eligible sets, planned again on the final tree, are
    identical to those before the cutover.
  - **Also.** `cache-impact` no longer keys an operation on a profile that
    lists it, since none does: an operation not reused is fresh, and the
    specification's candidate paragraph says so. `make generate`;
    `make lint-markdown`.
  - **The one `check`** (`p10-6-check01`, cache off): passes, 437 s
    (about 430 s before).

### 19.15 The Floor (P10-7, done)

- **Decision (D82, approved with the plan).** Reuse analysis verdicts and
  rows that own what they change, migration rows included, if the
  unchanged probe gains 15 s or more.
- **Baseline** (`p10-7-probe-base`, `make cache-probe PROBE=unchanged` on
  the P10-6 tree): the unchanged `check` takes 61.6 s and re-runs none of
  its 332 eligible units. The gate is 46.6 s or less.
- **Verdicts are reusable outputs** (A54). An operation that names a
  profile declares that its verdict, and any artifacts it declares, are a
  function of the profile's closure; a reuse replays the verdict. The
  planner's refusal of a profile on an operation with no artifacts and no
  rows goes; the refusal of one that publishes fresh evidence stays. A
  diagnostic an operation writes beside its verdict (the shell check's file
  list) exists only in a run that executes it.
- **The `snapshot` strategy.** Four of the analyses list their files
  through Git, or through Git's ignore files (Biome), and the source checks
  read the checkout as a whole. The registry (v6, not yet committed, so no second bump) gains a
  `snapshot` strategy and a `repository_scan` profile: the key is the whole
  source snapshot, and the unit may read Git's metadata, as a
  `whole_repository` row's may. A deliberate whole-snapshot key, from a
  profile or a reuse exception, is now recorded as `snapshot`;
  `broad_fallback` means only a closure the planner could not resolve, and
  the planner test says no unit of `ci` has one. The runtime plan's
  strategies lose the unused `filesystem_broad`.
- **The operations that name a profile.**

  | Profile | Operations |
  | --- | --- |
  | `go_analysis` (gains `staticcheck.conf`) | `lint_go_vet`, `lint_go_staticcheck`; already `backend_module_boundary_check` |
  | `frontend_analysis` | `frontend_typecheck`; already `frontend_import_boundary_check` |
  | `repository_scan` | `lint_go_format`, `lint_shell`, `lint_scripts`, `lint_biome`, and nine source checks that publish only their verdict: `environment_registry_check`, `generated_artifact_policy_check`, `go_error_declaration_check`, `json_shape_check`, `otel_conformance`, `projection_sql_check`, `protocol_ts_browser_artifact_reachability`, `semantic_identity_check`, `test_catalog_check` |

- **Operations that stay fresh, and why.**
  - `go_vulncheck`: its database is in no key.
  - `go_gosec_targeted`: security evidence, and it writes security
    profiles.
  - `source_generated`, `migration_input_drift`: drift verdicts, fresh
    under the rule.
  - `frontend_fallow_static` (`ci` only): it publishes its own summary
    artifacts, which a reuse would not reproduce.
  - `public_wrapper_smoke`: it exercises Make and the shell themselves.
  - `reference_pack_runtime_boundary`, `reference_pack_module_boundaries`:
    each builds a `bwrap` sandbox of its own, which the kernel refuses
    inside a Landlock domain, as for a `kernel_sandbox` row. Operations
    have no such exception, so they run unconfined and fresh.
  - `visual_registry_check`: it publishes the visual fixture matrix as run
    evidence. Named on `repository_scan` in a trial, it failed planning, as
    the no-silent-refusal rule intends.
  - Builds, installs and toolchain setup: their effects are files other
    units use. The artifact store keys the builds already.
- **Rows that own what they change.** A migration row owns its scratch
  database, and its Go closure already holds the embedded migrations and
  the test support that pins the images, so `postgres_migration` joins the
  owned fixtures. Process exclusivity decides where a row runs, not what
  its result depends on, so it no longer keeps a row fresh. Newly reusable:
  15 rows (8 `module.database_migrations`, and one each of `app.operator`,
  `module.assessments`, `module.indicators`, `module.parties`, two of
  `module.entities`, and `platform.jobs.integration.operational_telemetry`).
  `harness.browser.integration.reset_checkpoint_characterization`
  (explicit only) would have joined; it records the database's WAL and
  vacuum observations each run, so it gets a `host_state` reuse exception.
- **Rows that stay fresh, and why.** The five security-class Go units of
  `check` (security evidence under the rule; 6 s to 11 s each, none on the
  floor), the two `host_state` smokes, managed processes and service-backed
  Vitest rows.
- **A leftover the confined trial found.** `reference-pack-modules/runtime-check.sh`
  reset `GOFLAGS`, `CGO_ENABLED`, `GOENV` and `GOWORK` for its two
  `go list` calls, which dropped the pinned `-buildvcs=false`; confined, Go
  then failed to ask Git for VCS status. The calls now run under the unit's
  pinned environment, as P10-5 made every analysis do; the hermetic product
  build inside it passes `-buildvcs=false` itself and is unchanged. The
  operation stays fresh (above), and `lint CHECK=backend-boundary` passes.
- **Validation** (cold; every newly reusable unit ran confined).
  - **First pass.** `p10-7-src-schema`, `-src-generated`, `-src-catalog`,
    `-migrations` (`module.database_migrations`, 39 s), `-cs`, `-beyond`
    and `-contract` pass. `p10-7-lint` passed every newly confined
    analysis and failed on the reference-pack runtime check (the `GOFLAGS`
    reset above); `p10-7-rows` named rows of several owners, which
    `test-slice` refuses.
  - **Second pass.** `p10-7b-src-generated`, `-lint-shell`, the nine
    source checks one operation each, and the seven other rows by owner
    (`-row-operator`, `-assessments`, `-entities`, `-indicators`,
    `-parties`, `-jobs`) pass confined. The reference-pack checks failed
    inside their own sandboxes, and the visual registry check failed
    planning, which also failed `p10-7b-cs` (every plan holds it).
  - **Third pass**, with those three fresh: `p10-7c-src-generated`,
    `-src-catalog`, `-lint-backend` (the reference-pack check, unconfined,
    under the pinned environment), `-cs` and `-contract` pass.
  - **Planner tests.** A verdict-only operation is eligible and one that
    publishes fresh evidence fails planning; a `snapshot` operation is
    keyed on the whole snapshot, recorded as `snapshot`, and alone with a
    `whole_repository` row may read Git; a broad key changes with a file
    beneath its roots and not with one outside; a `snapshot` profile that
    names roots is refused; migration and process-exclusive rows are
    cacheable, managed-process and `host_state` rows are not; no unit of
    `ci` falls back.
  - **Checks.** `make generate`; `make lint-markdown`.
- **The gate** (`p10-7-probe`, `make cache-probe PROBE=unchanged`). The
  warm-up `check` passes in normal mode, every eligible unit confined. The
  unchanged `check` takes 45.2 s and re-runs none of its 354 eligible units
  (332 before): a gain of 16.4 s, over the 15 s gate. Adopted.

  | Unchanged `check` | Graph | Eligible | Re-run |
  | --- | ---: | ---: | ---: |
  | Before (`p10-7-probe-base`) | 61.6 s | 332 | 0 |
  | After (`p10-7-probe`) | 45.2 s | 354 | 0 |

- **What bounds it now.** The critical path is `frontend_install`,
  `toolchain_drift`, `reference_pack_runtime_boundary` (36 s) and
  `backend_module_boundary_check`. The next longest units that always run
  are the other reference-pack check (21 s), `source_generated` (17 s),
  `public_wrapper_smoke` (16 s) and the four security Go units (11 s to
  14 s). The two reference-pack checks are fresh only because they cannot
  run confined; reusing them needs an unenforced key, which this step's
  risk control excludes. That is G120, for the owner (Section 4).

### 19.16 Browser Cohorts (P10-9, stopped at its spike)

- **The rule the step applies** (19.3, risks by step): a cohort that cannot
  be confined is not reused. The gate figure from P10-1 (57.5% of the
  window's change-sets leave every cohort reusable) assumed narrow cohort
  keys.
- **What the spike found** (a read of the runner, its reporter, the
  runtime and the finalizer; no code changed).
  - **The browser and the stack are already outside the unit.** Playwright
    connects to a pooled or dedicated renderer over `ws://127.0.0.1`
    (`apps/web/playwright.shared.config.ts`), started by the Go renderer
    owner; the server and `vite preview` are a resident the fixture broker
    starts. On a cache hit the runtime completes the unit at admission and
    tells the broker the consumer is cached, so a reused cohort would
    start no stack and borrow no renderer. Neither needs to change.
  - **The cohort runner reads the whole catalog.** The group CLI
    (`tools/harness/browser/browser-catalog-group-cli.mjs`) and the
    Playwright reporter call `loadTestCatalog`, whose selector resolution
    walks every test source of the checkout. Confined, a cohort could only
    be keyed on the whole snapshot, and every change-set would re-run every
    cohort. It also breaks REQ-807's rule that no row runner reads the
    catalog (G93), which left Playwright bindings without selectors because
    "a browser group is never reused" (`harnessplan/graph.go`). That is
    G121.
  - **The finalizer cannot take a replayed group.** It requires each
    group's `browser-group-result.json` with this run's renderer borrow
    and session evidence. A missing result fails the target
    ("launched browser group is missing required results"), and replaying
    the file would fail the run-ID checks. A replayed group needs its own
    entry in `browser_target_result`, a schema change.
  - **Residents read what the cohort's key must hold.** The renderer image
    and profile, the contracts and fixtures that spec helpers read
    (`reference-pack-fixture.mjs`, `incident-bundle.mjs`, `network-flow.mts`,
    which carry no reads directive), besides the binaries, web bundle and
    services the candidate closure already holds.
  - **Two specs change the checkout.** `visual-harness.spec.ts` runs
    `make build` and sits in an ordinary partition; `restore.spec.ts` runs
    `go run`. Each needs a reuse exception or its own partition.
- **Decision.** The step stops; G116 stays open and goes back to the owner
  with the design below. The remediation the plan approved (D84) did not
  describe the runner's selection contract or the finalizer's evidence,
  and both change what a browser target result proves.
- **The design for a follow-up**, in order, each validated alone:
  1. **Rows from the plan** (G121). Playwright bindings carry each row's
     file, project and titles (and scenario IDs); the runtime hands them
     to the group runner on its standard input, as it does for Vitest;
     the runner and reporter stop loading the catalog, and the cohort
     identity is recomputed from the bindings. The specification's G93
     paragraph then holds for every row runner.
  2. **Replayed groups.** The finalizer builds a replayed group's entry
     from its row results and unit result, without renderer or session
     evidence; `browser_target_result` gains that entry. Release evidence
     keeps refusing reused roots (AC-172).
  3. **Keys.** Reads directives on the spec helpers; the renderer profile
     and image in the cohort key; exceptions for the two specs that change
     the checkout.
  4. **The spike proper.** One web-server-backed and one accessibility
     cohort run confined; then the step's validation (a changed spec
     re-runs only its cohorts, a changed server file all of them, one
     unchanged `ci` in normal cache mode).
- **Validation.** None ran: the step changed nothing. P10-10's unchanged
  `ci` in normal cache mode is therefore not run (the plan runs it only if
  P10-9 landed).

### 19.17 Validation and Handoff (P10-10, done)

P10-10 validated Phase 10 under the Section 9 protocol (`CARTULARY_OUTPUT_MODE=ci`,
basic diagnostics, cache off, sequential) on the Phase 10 tree, uncommitted
over `c140d8180`, and measured the everyday metric with `make cache-probe`.

- **A web probe first.** The plan asked for a web-leaf probe. The probe
  registry admitted Go files only, although its marker is a line comment in
  TypeScript and JavaScript too. `cartulary.harness_cache_probes.v2` admits
  Go, TypeScript and JavaScript files, and the registry gains `web_leaf`
  (`apps/web/src/networkFlow/networkFlowImportBinding.ts`, a module one
  other module imports); REQ-879 and TH-HARNESS-AC-198 say so. The bump
  edited the schema, its attachment entry and the registry document; no
  harness code named its ID (A49). Validated on `p10-10-src-schema`,
  `-src-generated`, `-lint-scripts`, `-cs` (which holds the probe tests)
  and `-contract`.
- **Runs.** Every full run passed at its first attempt, and no run of the
  phase's validation refused a read or retried a service startup.

  | Run | Result | Graph | Notes |
  | --- | --- | ---: | --- |
  | `p10-10-check01`, `-check02` | Pass | 428 s, 429 s | 386 units, 1,905 rows; 65 MB roots, 3.3 MB event logs; same graph and source digests |
  | `p10-10-ci01` | Pass | 1,180 s | 519 units, 2,661 rows; 96 MB root, 7.2 MB event log |
  | `p10-10-release01` | Pass | 418 s | 26 units, 7 release rows and the SeaweedFS gate; 7.9 MB root |

- **The everyday metric (D55).** `make cache-probe`, normal cache mode, one
  probe per invocation (below). Each later warm-up re-ran nothing.

  | Probe | Graph | Units re-run | Phase 9 (`p9-8-probe`) |
  | --- | ---: | ---: | --- |
  | Unchanged (`p10-10-probe-unchanged`) | 44.8 s | 0 of 354 | 62 s, 0 of 332 |
  | Leaf module, `internal/app/operator` (`-leaf`) | 163 s | 41 | 169 s, 25 |
  | Hub module, `internal/modules/assessments` (`-hub`) | 383 s | 166 | 390 s, 148 |
  | Web leaf, `apps/web/src/networkFlow` (`-web_leaf`) | 140 s | 38 | not measured |
  | Tooling only, `internal/testutil/harnessplan` | not run | | 63 s, 14 |

  - **Why one probe at a time.** `PROBE=all` refused to start: the tooling
    probe's file, `harnessplan/impact.go`, holds this phase's uncommitted
    work, and a probe edits only a file Git holds unchanged. The command
    was right. The other probes ran one per invocation; after the first,
    each warm-up was a cache-hit `check` of about 45 s. The tooling probe
    runs after the commit.
  - **More units re-run, less wall.** A change now also re-runs the
    whole-snapshot source checks (about 1 s to 10 s each), so the leaf and
    hub probes re-run more units than in Phase 9 while their walls are
    6 s and 7 s shorter: the migration rows they no longer re-run were the
    long ones.
  - **The probe files** are unchanged in Git afterwards.
- **Targets** (19.4).

  | Target | Result |
  | --- | --- |
  | Unchanged `check` ≤ 40 s | Not met: 44.8 s. The floor is the two reference-pack checks, which cannot run confined (G120) |
  | Unchanged `ci` in normal cache mode ≤ 180 s | Not measured: P10-9 stopped at its spike, and the plan runs this only if it landed |
  | A harness schema bump edits three authored files | Met for a schema nothing refers to (the probe registry: schema, attachment, document); P10-2's trial bump edited four, one of them a schema that embeds the bumped one (19.10) |

- **What Phase 10 leaves.**
  - **One reuse rule** in REQ-807, stated as a property, with one home for
    each fact: the owner names an operation's profile, the registry says
    what a profile holds, the catalog carries a row's reuse exception, and
    a declaration the planner cannot honor fails planning (19.14).
  - **Verdicts and owned fixtures are reused**: 16 analysis operations and
    15 migration or process-exclusive rows; an unchanged `check` is 17 s
    faster (19.15).
  - **A `snapshot` strategy** for work that reads the checkout as a whole;
    `broad_fallback` now means only an unresolved closure, and no unit of
    `ci` has one (19.15).
  - **One name per schema** and no schema ID string in harness code
    (19.10); **one validation style**, the facade removed (19.11); **input
    types as owner data** (19.12); **the whole pinned Go environment** for
    every unit and generated Make pins (19.13).
  - **`cache-impact` v3** with the product window, exclusive cost per
    origin and candidate closures (19.9).
- **Open, for the owner.**

  | Item | What it is | Recommendation |
  | --- | --- | --- |
  | G120 | The unchanged `check`'s floor: two reference-pack checks that build their own sandboxes (36 s and 21 s) | Decide whether an operation may take a whole-snapshot key unconfined, as a `process_inspection` row does; that would meet the 40 s target |
  | G116, G121 | Browser cohorts, and the cohort runner's catalog read (19.16) | Take stage 1 (rows from the plan) as its own step: it is a conformance fix whatever is decided about reuse. Then decide on the finalizer's replayed group |
  | G115, G105 | Per-file Vitest keys stopped at their gate (19.9) | Leave both unless web churn grows |
  | Tooling probe | Not run on the uncommitted tree | Run `make cache-probe PROBE=tooling` after the commit |
  | Commit | Phase 10 is uncommitted over `c140d8180` | Commit it; nothing in this phase committed it |

- **Retention, applied.** The owner confirmed the prune on 2026-11-30. It
  removed the 60 roots the preview had selected (2.1 GiB, all runs of
  2026-11-25 past the budget, none of them Phase 10 evidence). 29.7 GiB in
  2,554 roots remain, within the 30 GiB budget, and a second preview
  removes nothing.
- **Limits a reader should know.**
  - **Every key changed in this phase**, more than once. The next `check`
    in normal cache mode is warm only for the tree as it stands.
  - **Reused verdicts carry no diagnostics.** A reused analysis publishes
    its verdict only; the shell check's file list exists only when it runs.
  - **Two decisions were taken inside steps, and are recorded there**: the
    reset-characterization row's `host_state` exception, and keeping
    security-class rows fresh under the rule (19.15).
  - **One `ci`, not a pair**, as the plan called for; `ci` varies by about
    ±60 s.
- **Handoff checklist for the next session.**
  - Read this section, Section 3 and the open rows of Section 4.
  - To make a unit reusable, name its profile in the owner (an operation)
    or let its catalog properties decide (a row); then run it in cold mode,
    which confines it, before calling it done. A planning error naming the
    unit is the rule working.
  - A schema bump edits the schema, its attachment entry and the documents
    that state its ID; regenerate; no harness code should change.
  - After a change to closures, the read boundary or unit launch, run
    `make test-slice SUITE=beyond-check`; after a change to what a run
    publishes at its end, `make harness-contract SUITE=runtime-boundary`.
  - Measure the everyday metric with `make cache-probe`; on an uncommitted
    tree, run the probes whose files are unchanged one at a time.
  - Keep measurement runs sequential, and record every run ID used as
    evidence in Section 11.
