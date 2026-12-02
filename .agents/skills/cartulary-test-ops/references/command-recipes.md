# Command recipes

Run public Make operations from the selected checkout. Discover changed inputs
with `make help ALL=1` and `make target-plan`; these examples are not a second
target registry. Values in angle brackets are placeholders. Pass literal values
as quoted arguments, without shell command substitution.

## Selection

```sh
make task-guide OWNER=<discovered-owner>
make task-guide DETAIL=rows OWNER=<discovered-owner> JSON=1
make target-plan TARGET=<target> DETAIL=rows JSON=1
make target-plan TARGET=<target> INPUTS=<selection-json-file> DETAIL=rows JSON=1
make target-plan JSON=1 TARGET=<target>
make cache-impact
make cache-impact RANGE=<revision>..<revision> JSON=1
make reads-audit
make reads-audit RUN=1 DIRECTIVES=<file>:<path>
make test-slice SUITE=beyond-check
make test-affected
make test-affected TARGET=check CHANGES=<paths-file>
make test-slice AFFECTED=ci CHANGES=<paths-file>
make cache-probe
make cache-probe PROBE=<probe-id>
make cache-probe TARGET=ci
```

`cache-probe` measures the everyday metric: a warm-up `check`, then one `check`
after each change registered in `tools/harness_cache_probes.json` (nothing, a
leaf package, a hub module, harness tooling). It appends one comment line to
the probe's file for that run and restores the file afterwards, also when the
run fails or is interrupted. Each line it prints gives the graph wall, the
cached units that ran again and the cache items they ran (a unit replays the
items whose records are valid). `PROBE=all`, the default, is five `check` runs;
use it for phase measurements, not as verification. `TARGET=ci` measures `ci`
the same way with the probes registered for it (nothing changed, and one
browser spec): its warm-up is a whole `ci` when the cache is cold. Never edit a product file
by hand to take this measurement.

`test-slice SUITE=beyond-check` runs the reusable work `ci` runs and `check`
does not: the units that run inside the read boundary and that no `check`
exercises. The planner derives its members from the two aggregates, so nothing
lists them. Use it, in cold mode, as the targeted check for a change to unit
closures, the read boundary or unit launch.

`test-affected` lists the units of `ci` (or `TARGET=check`) that a change
affects: the working tree's difference from HEAD, or the paths a `CHANGES` file
lists, one to a line. Every unit has a selection closure, reusable or not, so
it finds the `ci`-only rows a change reaches; units the planner cannot follow
(shell operations, `host_state` rows) are listed as `always`. It runs nothing.
`test-slice AFFECTED=<check|ci>` runs that set, with the aggregate's own units.
When the working tree holds other uncommitted work, list the step's own paths
in a `CHANGES` file. Use it, in cold mode, to select step segments; it does not
replace the step's own rows.

`make test-results-prune` previews which retained results the retention policy
would remove; it removes them only with
`CARTULARY_DESTRUCTIVE_CONFIRM=test-results-prune` on the command line. A run
named in `.cartulary/test-results.pins` is kept. Removal needs the same
authorization as any other destructive command.

`cache-impact` lists the cached units of `check` (or `TARGET=<target>`) that the
working tree's changes would re-run, with their estimated work; `RANGE` replays
each commit of a range and `INPUT=<file>` takes a list of paths. It runs nothing.
It also says why the units hold what changed: an `origin` line names the
package, runner, fixture or reads directive behind the changed paths.

`reads-audit` says what each `//cartulary:reads` path adds to cache keys. Alone
it only plans: a path is `unobeyed` (no confined unit runs the code that
carries it), `redundant` (it changes no closure) or a `candidate`, with the
units it widens. `RUN=1` runs those units once with the selected paths left
out: `unused` means every unit passed without the path, `needed` that a unit
was refused a file under it, and `inconclusive` that a unit failed for another
reason. Without `DIRECTIVES` it runs every candidate, which costs about as much
as a `check`. It is an explicit maintenance command; a finding fails nothing
and is not a reason to remove a directive without reading the code beside it.

For `target-plan`, put the planned target's selection in an `INPUTS` JSON object,
for example `{"SUITE":"visual"}` or `{"OWNER":"harness.browser","ROWS":"<row-id>"}`.
Do not pass the planned target's `SUITE`, `OWNER` or `ROWS` directly to
`target-plan`; its own input contract rejects them. Owner/row IDs
come from the current catalog. Omitted rows select the owner scope excluding
`explicit_only` rows, so supply exact rows for targeted changes. Inspect their
expanded work before choosing a large bundle. Exact rows authorize that subset,
including explicit-only work. A service-backed slice closes only its
service-backed dependency scope.

Graph-backed plans include every execution child projection under the same
inputs and capacity. For example, `browser-e2e` with `SUITE=visual` includes the
`browser-e2e-visual` child used by partition audits. Planning launches no fixture
or service work. A successful plan is selection evidence only. Complete-owner
audits apply only when that acceptance scope is requested or required by the
change; they are not a prerequisite for reporting targeted checks as passed.

Product visual validation is explicit-only even for releases:

```sh
make browser-e2e SUITE=visual
```

UI-Review is optional agent-skill tooling. `make harness-contract SUITE=ui-review`
is available for explicitly selected qualification of that tooling, including
native review checks. It is not part of the standard product, refactoring, CI or
release portfolio, and using the skill does not require running its self-tests.

Browser lanes default to four and accept `1..6`; six is an upper bound subject to
host admission. Each group uses one worker. `PLAYWRIGHT_WORKERS` and browser
`SUITE=all` are retired without aliases. Snapshot update selects only screenshot
rows and requires its existing authorization.

## Stop or expand verification

Stop after the smallest relevant selection passes. A broader command suggested
by `task-guide` is not a required next step. Before adding an invocation, identify
the changed behavior or dependency that remains uncovered. Broader suites are
appropriate only when that risk cannot be checked narrowly or the user requests
broader acceptance. For that scope, compare exact rows/cases, runtime and fixture
profiles, and required non-row checks to avoid duplicate execution. CI already
contains its check policy.

Run generation only for affected generated outputs. Run `make agent-finalize`
only when its refresh/validation actions are needed for the actual changes or
retained-run maintenance is requested. Review its changes before further checks;
reuse compatible validation it already performed. Neither finalization nor a
second testing stage is required merely because targeted tests passed.

For requested retained-run maintenance, pass `RESULTS_DIR` only for a compatible
successful full warm-check root; otherwise report that maintenance skipped.
Do not launch a broad check to obtain such a root. Evidence audits use explicit
compatible roots and do not execute missing tests. After a repair, reselect the
affected checks without repeating the historical portfolio by habit.

## Execution

```sh
CARTULARY_TEST_RUN_ID=<fresh-literal-id> CARTULARY_OUTPUT_MODE=machine \
  make test-slice OWNER=<owner> ROWS=<exact-row-ids>
```

`make test-slice OPERATION=<operation-id>` runs one reusable operation exactly,
such as `harness.lint_go_vet` or `harness.release_inventory_artifacts`. It
refuses an operation that builds, maintains or changes state.

```sh
make test-slice OWNER=<owner> ROWS=<exact-row-ids> READ_BOUNDARY=off
make test-slice OPERATION=<operation-id> READ_BOUNDARY=off
```

`READ_BOUNDARY=off` is a diagnostic run: the same work outside the read
boundary, to learn whether a confined failure is the boundary's. It needs exact
rows or an operation, uses no cache and proves nothing else. Take the command
from the failed unit's `[READ-BOUNDARY-HINT]` line; do not use it to make a
failing unit pass.

Use `test-slice SCOPE=services` for the corresponding authorized scope. Preserve
the native execution-session handle and its outer process exit. The default
result parent is `.cartulary/test-results`; `CARTULARY_TEST_RESULTS_DIR` overrides
the parent, not the joined run directory. Confirm the normalized emitted identity.

Machine output is one final JSON value, not progress. Use it with structured
observation; otherwise prefer supported bounded human output such as `ci` and
native-session observation. Do not pipe away Make's exit status or detach work
with shell jobs. A fresh-execution reproduction uses a fresh run ID and, when
required, supported `CARTULARY_HARNESS_CACHE_MODE=off`; preserve the old root.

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

`operation_exit_code` belongs to the reader. Failed test summaries still produce
successful observations. Wait expiry is not a test timeout. `not_published`
establishes neither failure nor process death; `unavailable` reports a producer's
explicit limitation. A stale snapshot remains only the last observation.
`paused_measurement` ends waiting immediately; use the native session instead
of another polling command during the known pause.

If the command is absent, do not call private scripts or create a replacement.
Use native execution observation and existing terminal operations.

## Terminal investigation

```sh
make explain-run RESULTS_DIR=<exact-run-dir>
make explain-run RESULTS_DIR=<exact-run-dir> TARGET=<target> DETAIL=children
make explain-run RESULTS_DIR=<exact-run-dir> TARGET=<target> DETAIL=accounting
```

Only invoke these with an exact, identified published run. Their existing result
parent discovery is not authority to attach to a newest run. Prefer bounded
inspection of returned artifact references over broad `DETAIL=logs` output.
Run evidence-audit gates only when the requested acceptance claim requires them.

## Opt-in instrumentation

Graph-backed Make targets accept command-line `HARNESS_DIAGNOSTICS=basic`;
`off` is the default. Use the same narrow owner/row selection and fresh run-ID
rules above. The setting does not enable application telemetry or network export.

```sh
make test-slice OWNER=<owner> ROWS=<exact-row-ids> HARNESS_DIAGNOSTICS=basic
make explain-run RESULTS_DIR=<exact-run-dir> DETAIL=performance
make explain-run RESULTS_DIR=<exact-run-dir> DETAIL=performance JSON=1
make harness-observability-check RESULTS_DIR=<exact-run-dir>
```

Performance detail, including resource observations, requires an exact run (or
parent plus RUN_ID). Use `JSON=1` with `DETAIL=performance`; there is no separate
`DETAIL=resources` selection in the current public command. These are current-epoch
readers; older schemas are historical evidence, not silently translated inputs.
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
Unavailable prerequisites fail the request; do not enable privileges or change
host settings merely to obtain a measurement. The performance view reports
cumulative charged CPU and peak cgroup memory, with controller and shared-host
exclusions stated. These differ from sampled CPU lower bounds and sampled RSS.
`CHECK=all` requires a passing run. Use `CHECK=diagnostics` for deliberately
failed or cancelled runs; that check does not establish passing test assurance.

Compare two exact runs without selecting newer directories implicitly:

```sh
make explain-run RESULTS_DIR=<current-run> DETAIL=performance JSON=1 \
  COMPARE_RESULTS_DIR=<reference-run> COMPARISON=equivalent
```

Use `COMPARISON=instrumentation` only for matched same-source off/basic treatments.
Incompatible inputs retain separate observations and reason codes, with a null
delta. The comparison is descriptive and never a qualifying performance gate.
