# Command recipes

Use public Make targets from the checkout root. Check `make help ALL=1` for
current inputs and side effects. Choose the recipe that answers the task's
question. Replace angle-bracket placeholders with quoted literal values.
Avoid shell command substitution.

For an existing run, go to [observation](#observation) or
[terminal investigation](#terminal-investigation). New work for
[reproduction](#authorized-reproduction), [maintenance](#explicit-maintenance-and-measurement)
or [instrumentation](#opt-in-instrumentation) depends on the task's scope.

## Plan the selection

These commands launch no tests or services.

| Question | Command |
| --- | --- |
| Which rows cover this behavior? | `make task-guide OWNER=<owner> DETAIL=rows JSON=1` |
| What does a selection include? | `make target-plan TARGET=<target> INPUTS=<selection.json> DETAIL=rows` |
| Which units, dependencies and cache policies does it use? | `make target-plan TARGET=<target> INPUTS=<selection.json> DETAIL=graph` |
| Which CI rows and operations could the change affect? | `make test-affected TARGET=ci JSON=1` |
| How much eligible work would the change invalidate? | `make cache-impact TARGET=check` |
| Which recent product changes would cost the most today? | `make cache-impact WINDOW=<count> JSON=1` |
| Which declared reads widen cache keys? | `make reads-audit` |

### Exact rows and plans

Find active owner IDs in `tools/test_catalog_owner.json` and discover their
rows with `make task-guide OWNER=<owner>`.
Omitting `ROWS` selects the owner's scope excluding `explicit_only` rows.
Exact rows can include explicit-only work. Inspect expansion before choosing
a broad bundle.

For `target-plan`, put the planned target's inputs in a JSON file, for example
`{"OWNER":"harness.browser","ROWS":"<row-id>"}` for `test-slice` or
`{"SUITE":"visual"}` for `browser-e2e`. Passing those selectors directly to
`target-plan` is a usage error. Omit `INPUTS` for targets that need no selectors.
Use `JSON=1` for the full plan, including child projections under the selected
inputs and capacity. For example, the visual plan includes `browser-e2e-visual`.
A plan establishes selection only. Its cache policy indicates eligibility.

### Coverage and invalidation

`test-affected` defaults to `ci`. Use `TARGET=check` for the smaller aggregate.
The planner follows dependencies even for work that always executes fresh,
includes units it cannot trace as `always`, and considers neighboring files for
deleted paths. Use `JSON=1` for all affected units and row IDs. Review the
result alongside the change's own rows, policy guards and explicit-only work.

`cache-impact` defaults to `check`. Use the same target as `test-affected` when
comparing them. It estimates invalidation against the current plan without
reading cache records. Actual hits depend on available valid records. Deleted
paths absent from the snapshot count as outside, so zero invalidations cannot
establish coverage. Inspect `origin` and exclusive work to see which package,
runner, fixture or reads directive accounts for the cost.

Both default to the working tree's difference from HEAD. For unrelated local
edits or already committed changes, list the task's repository-relative paths,
one per line. The commands use different input names.

```sh
make test-affected TARGET=ci CHANGES=<paths-file> JSON=1
make cache-impact TARGET=ci INPUT=<paths-file> JSON=1
```

For historical estimates, choose either `RANGE=<revision>..<revision>` for
first-parent commits or `WINDOW=<count>` for the last N product change-sets.
These alternatives to `INPUT` apply historical paths to today's plan. They
estimate work without measuring historical wall time.

## Execution

Use a fresh explicit `CARTULARY_TEST_RUN_ID` for each new test invocation.
Keep the native session handle and collect Make's exit.
The default results parent is `.cartulary/test-results`. Set
`CARTULARY_TEST_RESULTS_DIR` to override the parent. Confirm the emitted run
identity and effective cache mode in the manifest.

```sh
CARTULARY_TEST_RUN_ID=<fresh-literal-id> CARTULARY_OUTPUT_MODE=machine \
  make test-slice OWNER=<owner> ROWS=<comma-separated-row-ids>
```

Machine mode emits a single final JSON value. Pair it with structured
observation or use bounded human output such as `CARTULARY_OUTPUT_MODE=ci`
and native-session observation. Do not pipe away Make's exit status or detach
work with shell jobs.

### Choose one selection

Use one of `OWNER`, `SUITE`, `OPERATION` or `AFFECTED` per `test-slice`.
Keep normal result reuse for routine work, including rechecks after a repair.

- For a service-backed subset, add `SCOPE=services` to a compatible owner or
  suite selection. Exact rows must all be service-backed. This closes only
  the selected service-backed scope.
- For one reusable operation, use `make test-slice OPERATION=<operation-id>`,
  for example `harness.lint_go_vet`. The planner includes prerequisites and
  rejects operations without a cache profile.
- When the reviewed affected set fits the requested scope, use
  `make test-slice AFFECTED=ci CHANGES=<paths-file>`. Match the preview's
  aggregate and paths. Omit `CHANGES` for the working tree. Check for any
  required rows outside that aggregate and avoid repeating covered work.

### Exercise changed harness behavior

For changes to unit cache closures, the read boundary or unit launch, select
the directly affected rows. Use `normal` for routine checks and `cold` for
rows that must actually exercise the changed behavior. Also run the following
selection cold so valid records cannot hide failures in the reusable work
that `ci` adds beyond `check`. The planner derives its membership.

```sh
make test-slice SUITE=beyond-check CARTULARY_HARNESS_CACHE_MODE=cold
```

Where the task requires fresh execution of an affected set, apply the same
mode explicitly, for example
`make test-slice AFFECTED=check CHANGES=<paths-file> CARTULARY_HARNESS_CACHE_MODE=cold`.
Use `CARTULARY_HARNESS_CACHE_MODE=off` when the execution must also leave no
new result records. Both modes retain normal read enforcement and allow
independent build and installation reuse.

### Browser selections

Product visual validation requires explicit selection even for releases.

```sh
make browser-e2e SUITE=visual
```

Browser lanes default to four and accept `1..6`, subject to host admission.
Each group uses one worker. `PLAYWRIGHT_WORKERS` and browser `SUITE=all` are
retired without aliases. Snapshot update selects only screenshot rows and
requires its existing authorization.

`make harness-contract SUITE=ui-review` explicitly qualifies the optional
UI-review tooling, including native review checks. Using the skill, ordinary
product verification, refactoring, CI and releases do not require that suite.

## Stop or expand verification

Stop once the smallest relevant selection, cleanup and owning command all
succeed. Before widening scope, state the risk the change introduces
that narrower checks cannot cover, or identify the requested broader acceptance.
Compare rows, cases, runtime and fixture profiles, and non-row checks to avoid
duplicate execution. CI already includes its check policy. Release evidence
requires a `ci` root with `cache_mode=off`, even if a normal run had zero hits.

Regenerate only affected outputs. Use `make agent-finalize` only for needed
refresh or validation actions or requested retained-run maintenance. Review
changes and reuse compatible checks. For retained-run maintenance, supply
`RESULTS_DIR` only for a compatible passing full `check` root in `normal` mode.
The finalizer checks that it is the latest qualifying root under that parent
unless an older root is explicitly selected with `ALLOW_OLDER_RESULTS_DIR=1`.
If no suitable root is available, report the skipped maintenance. Do not
launch a broad check just to obtain one. Evidence audits require explicit
compatible roots and never execute missing tests.

## Observation

First confirm the capability exists in the current public task surface.

```sh
make test-run-status RESULTS_DIR=<exact-run-dir> JSON=1
make test-run-status RESULTS_DIR=<exact-run-dir> \
  AFTER_REVISION=<last-revision> WAIT_SECONDS=30 JSON=1
```

Alternatively supply `RESULTS_DIR=<parent> RUN_ID=<exact-id>`. `TARGET` selects a
projection inside that invocation. Do not combine `JSON=1` with global machine
mode. Cursor zero waits for an initial publication. A future cursor is invalid.

`operation_exit_code` belongs to the reader. Failed test summaries can yield
successful observations. Wait expiry says nothing about test timeouts.
`not_published` establishes neither failure nor process death. `unavailable`
reports a producer's explicit limitation. A stale snapshot remains only the
last observation. `paused_measurement` ends waiting immediately. Use the
native session and suspend polling during the known pause.

If the command is absent, do not call private scripts or create a replacement.
Use native execution observation and existing terminal operations.

## Terminal investigation

Use an exact published run. Prefer bounded inspection of returned artifact
references over broad `DETAIL=logs` output. Choose a view of the existing
evidence before considering a new run.

```sh
make explain-run RESULTS_DIR=<exact-run-dir>
make explain-run RESULTS_DIR=<exact-run-dir> TARGET=<target> DETAIL=children
make explain-run RESULTS_DIR=<exact-run-dir> TARGET=<target> DETAIL=accounting
```

| Question | Arguments to `make explain-run RESULTS_DIR=<exact-run-dir>` |
| --- | --- |
| Why did eligible items run again? | `DETAIL=cache COMPARE_RESULTS_DIR=<earlier-run-dir>` |
| Which units, producer actions or durations changed? | `DETAIL=execution COMPARE_RESULTS_DIR=<other-run-dir>` |
| What determined the duration? | `DETAIL=critical-path` with optional `VIEW=waits`, `VIEW=allocations` or `VIEW=host-admission` |
| Which fixtures were expensive? | `DETAIL=fixtures` with optional `FIXTURE_TOP=<count>` |
| Do Go runner times match current estimates? | `DETAIL=estimates` |
| What resource and phase observations are available? | `DETAIL=performance JSON=1` |

Use exact comparison directories. Omit `COMPARISON` for cache and execution
views. For cache explanation, choose an earlier run with cache eligibility
retained (`normal` or `cold`). See [result analysis](result-analysis.md) for
partial replay, comparison limits and failure diagnosis. Only run evidence
audits when the requested acceptance claim requires them.

## Authorized reproduction

Preserve the original evidence and bind a fresh run ID. Observation and
diagnosis alone authorize none of the launches in this section.

For a suspected undeclared read, [check the failed selection](result-analysis.md#read-boundary-failures)
before using the hint. Reconstruct the command from verified row or operation
IDs. Choose the alternative that covers the actual failure.

```sh
make test-slice OWNER=<owner> ROWS=<exact-row-ids> READ_BOUNDARY=off
make test-slice OPERATION=<operation-id> READ_BOUNDARY=off
```

Only these exact selections accept `READ_BOUNDARY=off` on the Make command
line. It disables confinement and result-cache reads and writes. The run is
diagnostic only. Verify repairs with the boundary enforced.

For an authorized intermittent-failure investigation, repeat exact rows with a
deliberate count and load. This example adds no synthetic load.

```sh
make test-stress OWNER=<owner> ROWS=<exact-row-ids> REPEAT=<count> LOAD=none
```

The default load is `mixed` (CPU and I/O). Use `cpu`, `io` or `mixed` only
when that load is in scope. Each repetition forces the selected rows to
execute, has its own sibling run root and can reuse preparation work.
Repetitions continue after a failure. Read `test-stress/stress-summary.json`
under the parent invocation and follow the reported run IDs. Stress results
are diagnostic only.

## Explicit maintenance and measurement

### Reads audit

Start with `make reads-audit` to see what each `//cartulary:reads` path adds.
An `unobeyed` path has no applicable closure following it. A `redundant` path
changes no closure. A `candidate` widens the listed units' inputs.

For an authorized experiment, restrict execution to the candidates of interest.

```sh
make reads-audit RUN=1 DIRECTIVES=<file>:<path>
```

Use comma-separated candidates or `INPUT=<file>` with one candidate per line.
Omitting both selects every candidate. The audit suppresses selected reads
declarations with the result cache off. It can run up to eight rounds, retrying
only unresolved paths and their units until no more paths can be decided.
Read `reads-audit/reads-audit-summary.json` for all rounds and sibling run IDs.
`unused` means the exercised units passed without the path, `needed` indicates
an attributed refusal, and `inconclusive` leaves the question open. The
command can succeed with any verdict. Check the reading code and unconfined
consumers before considering removal.

### Cache probes

Use `make cache-probe PROBE=<probe-id>` only for authorized measurements.
It launches a full warm-up of `check` followed by one invocation per selected
probe in normal mode. `TARGET=ci` measures the larger aggregate. The default
`PROBE=all` selects every probe for that target in `tools/harness_cache_probes.json`.
Budget for the warm-up and all selected runs. Each reports graph wall time,
missed units and items that ran.

File probes temporarily append a comment to a clean tracked file and restore
its bytes when the run ends. Keep those files free of concurrent edits.
The command can recover a marker left by a killed probe. Never edit source
manually to simulate a probe. `PROBE=unchanged` compares its run with the
warm-up and can fail on inconsistent producer work or timing in units both
runs executed with the same cache outcome. A changed cache outcome alone
is allowed. Probe results serve measurement only.

### Retained results

`make test-results-prune` previews removals. Runs pinned in
`.cartulary/test-results.pins` are kept. Removal requires authorization for
destructive cleanup and the command-line confirmation
`CARTULARY_DESTRUCTIVE_CONFIRM=test-results-prune`.

## Opt-in instrumentation

Graph-backed Make targets accept command-line `HARNESS_DIAGNOSTICS=basic`.
`off` is the default. Use the same narrow owner/row selection and fresh run-ID
rules above. The setting does not enable application telemetry or network export.

```sh
make test-slice OWNER=<owner> ROWS=<exact-row-ids> HARNESS_DIAGNOSTICS=basic
make explain-run RESULTS_DIR=<exact-run-dir> DETAIL=performance
make explain-run RESULTS_DIR=<exact-run-dir> DETAIL=performance JSON=1
make harness-observability-check RESULTS_DIR=<exact-run-dir>
```

Use `DETAIL=performance JSON=1` for resource observations with an exact run or
parent plus `RUN_ID`. The public command has no separate `DETAIL=resources`
selection. Current readers do not translate historical schemas.
Live status includes the last resource sample when available, its graph-process
clock, age and staleness. Keep using the native session during measurement pause.

For explicitly requested invocation resource accounting, graph targets accept
`HARNESS_ACCOUNTING=required` together with `HARNESS_DIAGNOSTICS=basic` and
`CARTULARY_HARNESS_CACHE_MODE=off`. The prepared native harness requires a fresh
delegated cgroup v2 scope and provable local placement of owned service containers.
Prepare and execute with consistent native build settings. Workloads containing
nested ordinary Go-runner commands use `CGO_ENABLED=0` for preparation and the
outer command, matching the runner's existing cgo-disabled profile. A different
or stale controller executable fails required accounting before graph work.
Nested graphs inherit the proven outer accounting scope's basic diagnostics and
disabled execution-result reuse, including after an independent command clears
inherited environment variables. Unaccounted commands keep their normal defaults.
Unavailable prerequisites fail the request. Do not enable privileges or change
host settings merely to obtain a measurement. The performance view reports
cumulative charged CPU and peak cgroup memory, with controller and shared-host
exclusions stated. These differ from sampled CPU lower bounds and sampled RSS.
`CHECK=all` requires a passing run. Use `CHECK=diagnostics` for deliberately
failed or cancelled runs. That check validates diagnostics only.

Supply both exact roots for performance comparisons.

```sh
make explain-run RESULTS_DIR=<current-run> DETAIL=performance JSON=1 \
  COMPARE_RESULTS_DIR=<reference-run> COMPARISON=equivalent
```

Use `COMPARISON=instrumentation` only for matched same-source off/basic treatments.
Incompatible inputs retain separate observations and reason codes, with a null
delta. The comparison is descriptive and never a qualifying performance gate.
