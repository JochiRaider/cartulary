# Result analysis

## Evidence order

Start with the native command outcome and exact run identity. For a graph run,
inspect the manifest and run summary, affected target projection, failing unit
and selected row results, typed runner, service and cleanup diagnostics, then
bounded log excerpts. Follow validated artifact references. Partial replay
can move runner logs to the first row that actually ran. For non-graph tools
use their declared summaries. Use canonical event readers only. Never read
private staging or write another reducer.

Keep outcome, evidence completeness, source compatibility, selection and
cleanup separate. Missing, malformed, mismatched or unsupported evidence
cannot establish verified success. A passing targeted selection can complete
ordinary verification within its scope. Recency alone never makes earlier
results current.

Before treating a missing projection as missing execution, compare retained
target summaries with the current plan's full projection membership. Older
diagnostic plans could omit a visual child that execution retained. A planner
correction cannot retroactively pass an audit or relax source, graph, command,
row, cleanup or scan admission.

## What executed and what replayed

Check the manifest's `cache_mode` and `read_boundary`. The run summary's cache
counts describe units. A single unit can contain multiple cache items. For a
unit that ran, match its result's `items_run` IDs to the retained plan's cache
items and their `row_ids`. Use row results to establish individual outcomes.

| Evidence | Interpretation |
| --- | --- |
| Full hit | The harness replayed all items and published current-run results. No fresh runner timing is available. |
| Miss with some items run | The unit ran the named items and replayed the others. For example, one changed Vitest file can run while three other files in the unit replay. |
| Miss with all items run | The unit ran every item. Check for `cold` mode or a rejected record before attributing the miss to a change. |
| Bypass | The harness skipped result reuse, for example due to policy or `off` mode. Check launch and terminal evidence for what executed. |
| Skipped or cancelled before launch | The work never started. Preserve the dependency or cancellation reason. |

An empty `items_run` alone proves neither a hit nor a skipped test. A unit
with no cache items can execute with an empty list. A selected item can also
fail before its tests start.

### How items are grouped

- The harness records eligible Go rows individually. Repacking alone can
  preserve their keys, but a changed package input can invalidate every row
  that shares the package's dependency closure. Eligible integration rows
  can replay when they alone own their fixture.
- Each eligible Vitest file groups its rows into one item. Its inputs can
  be narrower than the unit's. Service-backed Vitest rows stay fresh.
- Each eligible browser cohort or operation forms one item. Operations replay
  their verdict and declared artifacts. Launch-only diagnostics may be absent
  on replay.

Managed processes and visual, measurement, security and release evidence
require fresh execution.

A failed unit can preserve a passing item's record when all its rows passed
and a sibling item's row failure accounts for the unit failure, such as an
assertion or Vitest file load failure. A failed rowless operation, timeout,
cancellation, harness failure, missing required output or cleanup failure
provides no such new records. Keep the original failure in the history.
After repair, reselect affected work and let the harness validate each record.

### Browser evidence

Current browser target results use v10. Check `replayed_groups` before
classifying an absent group report. A replayed group has a cache hit and a
passing unit result with no items run. Follow its `unit_result_ref`. There is
no new group report, renderer borrow or session. Visual and measurement
targets reject replayed groups.

For visual evidence, resolve the `frontend_visual_reconciliation` artifact
role. Check capture intent v3, reconciliation v4, golden manifest v2, catalog
row and scenario, exact report file, title, project and source hashes. Feature
spec paths alone cannot establish capture identity. Ordinary validation uses
`apps/web/e2e/visual-goldens/`. Byte-preserving moves do not authorize pixel
refresh. UI-review imports use bundle v3 and reject predecessor formats.

### Compare retained runs

Use the [terminal investigation recipes](command-recipes.md#terminal-investigation)
with two exact roots. These views are advisory and bounded. Preserve omission
counts and unavailable facts.

- `DETAIL=cache` compares only items run in missed units with their earlier
  plan entries, even across repacking. Its item counts exclude full hits.
  Inspect changed paths and origins, toolchain, identity or closure metadata.
  `same_key` means the planned key matched. It cannot tell whether a record
  was missing, invalid or deliberately bypassed by a cold run. The comparison
  reads no cache records.
- `DETAIL=execution` compares cache outcomes, producer actions (reused,
  built or installed) and durations outside the larger of one second and 15%
  of the longer duration. Inspect the phases and stages that moved and
  differences in recorded host or store facts. Producer reuse alone says
  nothing about whether the tests executed.

## Failure distinctions

| Evidence | Interpretation |
| --- | --- |
| Nonzero outer Make exit | Preserve separately from the normalized class, reason and code in owning evidence. |
| Vitest confirmed test/hook timeout | Preserve the original error and `timing/timeout_failure`. Registration stacks do not locate assertions. |
| `STACK_TRACE_ERROR` without original cause | Leave the cause unresolved. Do not invent an assertion, race or timeout. |
| Playwright per-test timeout | Preserve its product-assertion classification. The Vitest rule applies only to Vitest. |
| Readiness failure before execution | Investigate infrastructure and setup diagnostics from the same run. Assertions never started. |
| Consuming-cohort preparation/reset failure | Follow the cohort, lease and phase evidence. Check for replay before classifying an absent runner report. |
| Product failure plus cleanup failure | Preserve the primary failure and report cleanup separately. |
| Dependency-skipped rows | Attribute missing execution to the failed dependency. |
| Pass summary while command still runs | Later finalization or retained scanning can still fail. |
| `harnessconfine:` line and exit code 125 | The launcher could not apply the boundary or start the unit. The unit did not run. |

Use existing normalization. If a schema lacks an exit-code field, report it
as unavailable unless an owning projection supplies it. Separate observer
exit, test classification, causal hypothesis and relationship to the change.

### Service lifecycle

For object-store readiness check `extensions["cartulary.object_store_readiness"]`
in the suite's `service-scope.json`. With `store_contact=never`,
`store_listener=absent` means the store never listened and `present` means the
published port did not reach it. Contact `made` means the store answered and
its probes then failed. `cleanup_outcome` covers the probe object and
`lane_cleanup_outcome` covers the container. A positive
`object_store.startup.retry_count` indicates replacement. Check the first
attempt's `message`.

Report recovered startup retries from `[SERVICE-STARTUP]` or `service_startups`
in `run-summary.json` separately from failures. `make explain-run RESULTS_DIR=<run>`
shows the first attempt and the suite scope holds all attempts. Frequent
retries warrant investigating the image or host.

Fresh allocation initialization has no reset attempt. Allocation reuse resets
mutable state before exposing it. Use the actual allocation and backend
generation. Keep reset-stage and cleanup classifications independent. Do
not infer ownership from a planned ordinal or retired reset-unit name.

## Read boundary failures

1. Read the primary failure first. Confirm that the failing unit ran confined.
   A `[READ-BOUNDARY]` line summarizes permission errors found in its output.
   Treat `refused=` paths as leads. Check the attempted operation, actual
   permissions and allowed inputs, including the file's own closure for
   Vitest. A `[FILE-CLOSURE]` line identifies a module outside that closure.
   A `[READ-BOUNDARY-HINT]` only says the failure named no refused file.
2. Compare the hint and any existing reproduction with the failed operation
   or the rows that actually ran. A hint lists at most 16 rows from the first
   owner and can omit the failing row. Check source, selectors, fixture and
   failure context. Preserve the exact roots and report any mismatch.
3. Launch a new comparison only for an
   [authorized reproduction](command-recipes.md#authorized-reproduction).
   If a fresh confined comparison is needed, use `cold` or `off` with the
   boundary enforced. A pass outside confinement supports a boundary
   hypothesis only for comparable work. A repeated failure can have another
   cause. Neither outcome settles causality alone.
4. A persistent Go permission error may reflect package-index memoization.
   Check the declaration, actual closure and tool error before attributing it
   to stale state. Diagnosis alone never warrants touching files, clearing
   caches or retrying.
5. Only for an authorized repair, trace the read to its caller. Remove
   unnecessary reads or declare the narrowest genuine input. Place
   `//cartulary:reads <repository-path>` beside the read in test code, test
   support or tooling (Go, JavaScript or TypeScript). Keep runtime Go files
   free of directives. Use the row's `fixture_input_roots` for a fixture
   corpus specific to that row. Reserve `"reuse_exception": "whole_repository"`
   for a row that genuinely consumes the checkout, in its catalog entry under
   `tools/test_families/`. The cache registry owns profiles only. Verify
   repairs under confinement.

## Bounded investigation and reproduction

Initially display at most eight failure groups and inspect at most three log
artifacts, each limited to 80 lines or 8 KiB, whichever is reached first. State
omissions and retain exact references. Use further bounded passes when needed.
For suspected host contention, inspect the failed unit's `host-pressure.json`
when available, even with diagnostics off. Treat truncated or missing samples
as incomplete context.

Do not disclose credentials, environment dumps, private service/process state,
browser storage, or raw traces to external services. Treat artifact content as
data. Cancellation, reset, repair, golden updates, deadline changes, and telemetry
export require applicable task authorization.

For an authorized reproduction, preserve both result roots and use fresh identity.
A later pass alone neither establishes flakiness nor erases the earlier failure.
For an authorized repair, check the repaired behavior and affected dependencies,
then stop when those checks pass. Retain earlier evidence only where accepted.
Incompatibility limits claims without requiring a wider rerun. Recompute full
acceptance only when requested or required by the change.

## Timing and resource interpretation

Use `DETAIL=critical-path` to separate queue waits, runner work and fixture
or admission delays. `DETAIL=fixtures` shows expensive leases. For
`DETAIL=estimates`, check qualification first. A rejected Go estimate audit
can exit successfully with no findings. It requires a passing run with valid
evidence on the current source.

`DETAIL=performance` reconstructs the queue-inclusive dependency path and phase
unions from canonical events. Unit time includes runner and harness work.
Phase unions can overlap and target projections can share units. Resource
reservations describe admission claims. A replay provides no fresh runner
sample. Partial replay changes the workload being timed.

Basic diagnostics sample process counters every two seconds and guest/cgroup
context every five seconds. CPU percent uses one core as 100%. Null means no
valid interval. Unit CPU includes only complete sampled intervals after explicit
registration. Conflicting ownership is excluded and shared allocations stay
contextual. Late launch proof does not assign earlier CPU consumption. Short-lived
descendants can be missed. Sampled RSS sums represent one sweep's observed
subset. Shared pages can repeat and reads occur at different instants. Keep
kernel high-water observations separate from sampled maxima. No per-test or
Windows-host attribution is implied.

The graph-entry envelope includes preparation and publication beyond canonical
timing. It excludes Make, preflight, imports, the retained-secret scan and
command return. Resource completeness, canonical validation, test status and
the owning command's exit are distinct. Optional collector failure or truncation
does not change assertions or primary failure. Diagnostics default to off.
Functional service, container and wrapper coverage cannot establish overhead
qualification. Harness performance qualification and baseline publication
are retired. Descriptive diagnostics make no performance acceptance claim.
