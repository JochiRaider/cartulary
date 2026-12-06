# Reference Data specification amendment drafts

Status: all four units were adopted on 2026-12-06. At gate G1 the maintainer
answered "Yes, all four" to the question "Adopt amendment units U-1 to U-4 so
slices S23-S26 can run?". The units amend the Reference Pack NLSpec, the
OpenTelemetry NLSpec, Core 01 and Core 04 for iteration 3 of the Reference
Data refactor, which
[the refactor tracker](reference_data-module-refactor-tracker.md) controls
(section 14, slices S17 and S23, work items RD-031 and RD-037).

Slice S23 moved the text into the adopted documents, which now govern. This
file stays as the record of what was proposed; the quoted blocks below are the
drafts of 2026-12-05 and are not maintained. "Adoption record" at the end
lists where the adopted text differs from a draft, and the correction that
closed question O-5.

## Units and gate G1

| Unit | Closes | Documents | Version action | Needs | Slice it unblocks |
| --- | --- | --- | --- | --- | --- |
| U-1 Integrity model | Q-1 (decision D-15) | Reference Pack RP-REQ-019, RP-REQ-092, RP-REQ-202, RP-REQ-205, RP-REQ-252; new RP-REQ-284 and RP-AC-055 | Reference Pack 0.5.0 to 0.6.0 | U-3 part (b) | S25 |
| U-2 Operator import observation | Q-3 (D-17) | Reference Pack RP-REQ-180, RP-REQ-182; new RP-AC-056; Core 01 REQ-01-714; Core 04 AC-660 | Reference Pack minor, shared with U-1 when both are adopted | None | S26 |
| U-3 Telemetry | Q-5, Q-1 (D-16, D-15) | OpenTelemetry OTEL-REQ-060 (Reference Pack paragraphs), OTEL-REQ-078 table; new OTEL-AC-026C | OpenTelemetry revision record (the document has no version field) | Part (b) needs U-1 | S23, S24, S25 |
| U-4 Maintenance failure | Q-5 (D-16) | Reference Pack RP-REQ-200; Core 04 REQ-04-174 and AC-661 | Reference Pack minor, shared | None; U-3 part (a) makes the failure visible as an age | S24 |

Combinations that hold together:

- U-1 with U-3 part (b). RP-REQ-252 requires the OpenTelemetry NLSpec to
  register exactly the Reference Pack operation names, so the scanner's
  operation cannot be adopted in one document only.
- U-4 with U-3 part (a). Either can be adopted alone. Without part (a) a failed
  sweep is visible only as a `failed` result of `reference_pack.collection`.
- U-2 alone.

Before adoption each unit kept its slice `BLOCKED: awaiting adoption`, with
this file as the reopen artifact.

Numbers confirmed at adoption, each at its draft value:

| Number | Draft value | Where |
| --- | --- | --- |
| Integrity-scan base cadence | 3600 seconds | U-1, RP-REQ-284 |
| Operator timeout, omitted default | `limits.reference_packs.max_verification_seconds` plus 60 (1860 with the default limit) | U-2, RP-REQ-180 |
| Operator timeout, supplied range | `1..86460` | U-2, RP-REQ-180 |

## U-1. Reference Pack: integrity model

Adopted 2026-12-06 and applied by slice S23. Implemented by slice S25.

RP-REQ-202 already names two detectors, "a consumer or integrity scanner", but
no requirement defines a scanner and the implementation has none. Detection
today rests on RP-REQ-205: every consumer read whose "required bytes or index
cannot be read" triggers invalidation. The implementation meets that by
running the whole retained-member check on every availability read: three
passes, an open of every object (at most 67) and a full SHA-256, although five
of the six consumer operations answer from the recorded condition and the
derived index and need no retained byte. Indicator evaluation does this once
per value while it holds the registry row locks. A pinned version that nothing
reads is checked only at startup.

The draft gives integrity one model with a stated bound:

- An operation that opens retained bytes verifies what it opens.
- An operation answered from the index opens nothing.
- A scanner checks every eligible version on a fixed cadence.

Observable change: loss of a version is published by the first byte read or by
the next scan, not by the first index-served lookup. Until then an
index-served answer is still the answer of the verified content, because the
index was built from those bytes and lives in the database. Request and result
shapes, error codes, attestations and every answer for a recorded condition
are unchanged.

**Replacement for the sentence of RP-REQ-092 that begins "Consumer-detected
integrity checks use":**

> Integrity checks started by a consumer byte read or by the integrity scanner
> (RP-REQ-284) use presence, length and digest order without performing fresh
> trust verification.

**New second paragraph of RP-REQ-202, after "…before another dependent
operation succeeds.":**

> Detection has two runtime sources besides reverify and refresh (amended
> 2026-12-05). A consumer operation that opens retained bytes, which in Table
> 21-A is `GetPackDescriptor`, and incident-bundle export of pack bytes MUST
> verify the recorded length and digest of every object they open before
> using it; a content failure there starts this invalidation. The integrity
> scanner of RP-REQ-284 checks every eligible version on a fixed cadence. A
> consumer operation answered from the recorded version condition and the
> derived index (`ResolveCurrentPackSet`, `GetPackEntry`, `LookupPackEntries`,
> `EvaluateIndicatorValue` and `GetPackProvenance`) MUST NOT open a retained
> object and is not a detection source. It returns `pack_unavailable` when the
> recorded condition does not permit the read, and otherwise answers from the
> index built from the verified bytes; between a loss and its detection that
> answer remains the answer of the verified content. This paragraph changes
> no check that another section requires of activation, dependency
> resolution, retention, startup admission or restore.

**Replacement for the last sentence of the first paragraph of RP-REQ-205,
"A set member whose required bytes or index cannot be read triggers RP-REQ-202
when current state has not already recorded the failure.":**

> An operation that opens retained bytes triggers RP-REQ-202 when a byte it
> requires is absent or fails its recorded length or digest and current state
> has not already recorded the failure. An operation answered from the
> recorded condition and the derived index opens no retained object; loss it
> does not touch is detected by the integrity scanner (RP-REQ-284). An
> unreadable index alone is the operational availability failure of
> RP-REQ-202.

**New requirement in §20.9, after RP-REQ-202:**

> **RP-REQ-284**
> The serving runtime MUST run one private Reference Pack integrity scanner.
> It is independent of the optional administration claim, because required
> Base versions are in its scope.
>
> A pass checks every eligible version: a non-removed version that is a
> member of the current pack set or of a retained pinned pack set and whose
> recorded condition still permits reads under RP-REQ-205. A version already
> recorded `missing`, or `failed` for content, is skipped. The pass
> enumerates the eligible set in pack-key and pack-version order with bounded
> keyset reads and checks one version at a time.
>
> Each check is the retained-member check of RP-REQ-092 over the entire
> logical inventory, in presence, length and digest order, outside
> publication locks. A content finding is published through
> `InvalidateUnavailablePack` under RP-REQ-202, with its classification,
> first-attestation and stale-observation rules. One check has the monotonic
> budget `limits.reference_packs.max_verification_seconds`.
>
> The first pass starts one base cadence after the atomic serving-readiness
> transition; startup admission has already checked the same set. Later
> passes use a base cadence of 3600 seconds, never overlap, and coalesce
> ticks received while a pass is active. An operational abort (RP-REQ-202)
> for one version changes no health and does not stop the pass. The pass
> then ends `failed` and the next pass retries at the base cadence. A pass
> that checked every eligible version without an operational abort ends
> `success`, whether or not it published an invalidation. Shutdown ends an
> active pass `canceled`. A failed pass is observable through the Reference
> Pack telemetry boundary and is not publication-component loss.
>
> While the runtime serves, loss of an eligible version that no byte read
> touches is therefore published no later than one base cadence plus one
> pass after it occurs. Each pass is one `reference_pack.integrity_scan`
> operation; each invalidation it publishes remains its own
> `reference_pack.invalidate` operation. The scanner exposes no public
> route, common Job or operator command, returns no pack payload, performs
> no trust or metadata-expiry evaluation, and stops with the owning runtime
> before the dependencies it borrows.

**Replacement for the operation list of RP-REQ-252:** the eleven adopted names
in their adopted order, then a twelfth line:

> ```text
> reference_pack.integrity_scan
> ```

**New row of Table 31-A (acceptance criteria), after RP-AC-054:**

> | `RP-AC-055` | An index-served consumer operation opens no retained object. Seeded loss or alteration of an eligible version is published once by the next integrity scan with the RP-REQ-202 classification and its active-set effects. A consumer byte read of a lost or altered object fails with `pack_unavailable`, aborts the source transaction and starts the same invalidation at once. An operational read fault changes no health on either path. |

**Version action, and a new sentence at the end of the first paragraph of
RP-REQ-019:**

> A change to runtime maintenance, integrity-detection timing or
> deployment-local operator observation that leaves canonical bytes,
> identities, request and result shapes, errors and every consumer answer
> for a recorded condition unchanged MAY increment the minor component.

`document_version` becomes `0.6.0`. `contract_major` stays `4` and the pack
contract stays `cartulary.reference_pack_contract.v3`. See open question O-1:
RP-REQ-018 requires a new major for a change to "consumer semantics", and
RP-REQ-019 today allows a minor only for additive content-profile
registrations.

Records and restatements at adoption:

- Core 00: a §1 paragraph quoting the adoption instruction, a ledger row, and
  the "later records" cell of the "Generic reference packs and independence"
  row.
- A dated sentence in Reference Pack §1 for version 0.6.0.
- Lines that state Reference Pack `0.5.0` as the current pin: the Core 00
  §4.2 `reference_pack` row. The sentences in Core 01, Core 02, Core 04,
  Extensions and Reporting that begin "Reference Pack 0.5.0 / profile major 4
  governs" or "adopts Reference Pack 0.5.0" record the 2026-11-08 cutover and
  stay as history. No typed contract carries the document version.
- No other document restates RP-REQ-092, RP-REQ-202 or RP-REQ-205
  (`git grep`, 2026-12-05).

Typed projections: only those of U-3 part (b).

## U-2. Reference Pack and Core 01: bounded operator import observation

Adopted 2026-12-06 and applied by slice S23. Implemented by slice S26.

RP-REQ-182 says the command "MUST wait for the admitted background job to
reach a terminal state". The wait has no bound, so a scripted import hangs
when the deployment's worker is stopped. The same requirement maps five
failure classes to one `internal_error` with no reason, so an operator cannot
tell a configuration fault from a storage fault without server logs.

Core 01 §12.2 already has the convention for both: `--timeout-seconds`,
`operation_timed_out` with `timeout_elapsed`, `operation_cancelled` with
`caller_cancelled`, `result='failed'` and exit code `4`. The draft applies it.
The result object keeps its members and its schema ID,
`cartulary.reference_pack_operator_result.v1`.

Finding: RP-REQ-180 says "Core 01 MUST bind the deployment-local command", and
Core 01 has no such binding (`git grep "reference-pack import" docs/spec`
finds only the HTTP route). The Core 01 block below supplies it.

**Replacement for the command block of RP-REQ-180:**

> ```text
> operator reference-pack import <bundle_name> [--timeout-seconds <seconds>]
> ```

**New paragraph at the end of RP-REQ-180:**

> `--timeout-seconds` is the only flag. It MAY precede or follow
> `bundle_name` and takes its value as `--timeout-seconds <seconds>` or
> `--timeout-seconds=<seconds>`. A supplied value MUST be an integer decimal
> in the inclusive range `1..86460`. When omitted it resolves to
> `limits.reference_packs.max_verification_seconds` plus 60. A duplicate or
> unknown flag, a missing or out-of-range value, or a second positional
> argument is invalid command use.

**Replacement for the first sentence of RP-REQ-182, "The command MUST wait …
to stdout.":**

> The command MUST observe the admitted background job until it reaches a
> terminal state, the command deadline expires, or the caller cancels the
> command. It MUST then write exactly one RFC 8785 canonical UTF-8 JSON
> object followed by LF to stdout.

**Replacement for the sentence of RP-REQ-182 that begins "Exit code is":**

> Exit code is `0` for `succeeded`, `2` for invalid command use, `3` for an
> admitted or pre-admission operation failure, and `4` when the command
> deadline expires or the caller cancels the command.

**Replacement for the three sentences of RP-REQ-182 from "Interruption of
command observation MUST NOT cancel or replay an admitted Job." to "…map to
`internal_error` without raw error text.":**

> The command deadline is monotonic. It starts when argument parsing
> succeeds and covers configuration load, retained-state checks, lease
> acquisition, admission and Job observation; Jobs queue time counts against
> it. Deadline expiry returns `error_code='operation_timed_out'` with
> `reason_code='timeout_elapsed'`. Caller cancellation returns
> `error_code='operation_cancelled'` with `reason_code='caller_cancelled'`
> and remains distinct from deadline expiry. Both use `result='failed'` and
> exit `4`, the Core 01 §12.2 convention. Neither cancels nor replays an
> admitted Job. The failed command result retains any known `job_id`,
> `container_sha256` and pack identity; the operator inspects that Job
> before deliberately admitting another import.
>
> Configuration, storage, schema-readiness, admission, observation, and
> process-lease failures map to `internal_error` without raw error text.
> Every `internal_error` carries exactly one reason from this closed
> registry:
>
> | `reason_code` | Failing step |
> | --- | --- |
> | `configuration_unavailable` | Loading or validating the deployment configuration. |
> | `schema_not_ready` | Reaching the database, or its cryptographic-state, lineage or migration-head admission. |
> | `process_lease_unavailable` | Acquiring the process or serving lease, or losing it before the command ends. |
> | `storage_unavailable` | Opening the reference-pack storage root, scratch reconciliation, object collection, or an operational failure reading the incoming file or publishing its input bytes. |
> | `admission_failed` | An operational failure of import preparation or Job admission that is not a typed rejection. |
> | `observation_failed` | Reading the admitted Job. |
>
> Classification uses the failing step and typed errors only. The command
> MUST NOT inspect, tokenize or pattern-match error message text.

**New row of Table 31-A, after RP-AC-055:**

> | `RP-AC-056` | The local operator import returns `operation_timed_out/timeout_elapsed` at its deadline and `operation_cancelled/caller_cancelled` on caller cancellation, each with exit `4` and every known `job_id`, digest and pack identity; the admitted Job is neither cancelled nor replayed. Every `internal_error` carries its closed step reason, and no result or stderr byte carries raw error text. |

**Core 01 companion.** New requirement in §12.2.1, after REQ-01-656. It is in
Core 01 as the proposed block REQ-01-714, with proposed criterion AC-660.

Version action: Reference Pack minor, the same `0.6.0` when U-1 is also
adopted, under the RP-REQ-019 sentence drafted in U-1. If U-2 is adopted
without U-1, that sentence moves with U-2. Core 01 and Core 04 record the
companion in the same Core 00 paragraph and ledger row.

Restatements at adoption: the operator usage text and
`contracts/reference-packs/operator_result.v1.schema.json` (no change: its
`error_code` and `reason_code` are open strings). No guide or README restates
the command (`git grep`, 2026-12-05). Open question O-2 covers the Core 04
REQ-04-028 matrix.

Typed projections: none. Implementation is slice S26.

## U-3. OpenTelemetry: Reference Pack maintenance signals

Adopted 2026-12-06, both parts, and applied by slice S23. Implemented by
slices S23 (registries), S24 and S25. The draft had two parts that could be
adopted together or separately.

The collector discards its sweep result after the operation span ends, and
nothing reports how long ago maintenance last succeeded. Network Flow cleanup
has that signal (`cartulary.network_flow.cleanup.last_success.age`, with the
freshness rule of OTEL-REQ-152). Part (a) gives collection the same signal.
Part (b) registers the integrity scan of U-1.

Two parity defects were found on the way. They change no emitted signal:

- `cartulary.reference_pack.operation.duration` is emitted, and is in the
  signal registry, but the OTEL-REQ-078 table has no row for it. OTEL-REQ-078
  says the implementation emits "only the metric instruments in this
  registry".
- The prose says "All five consumer operations use `reference_pack.lookup`".
  Reference Pack Table 21-A has six, and all six are observed as lookups.

### Part (a): collection freshness and the parity fixes

**New rows of the OTEL-REQ-078 table, after the Network Flow rows:**

> | `cartulary.reference_pack.operation.duration` | Histogram | `s` | Reference Pack operation duration by closed outcome. | `cartulary.operation`, `cartulary.result`. |
> | `cartulary.reference_pack.collection.last_success.age` | ObservableGauge | `s` | Elapsed time since the last successful collection sweep, without database reads. | No attributes. |

**Replacement for "All five consumer operations use `reference_pack.lookup`":**

> All six consumer operations of Reference Pack Table 21-A use
> `reference_pack.lookup`

**New paragraph after the paragraph that begins "The same boundaries emit
`cartulary.reference_pack.operation.duration`":**

> Reference Pack maintenance also exposes
> `cartulary.reference_pack.collection.last_success.age` through the same
> scope (amended 2026-12-05). It is absent before the first successful
> collection sweep of the process, uses elapsed monotonic time since that
> success, continues aging through failed sweeps, and resets on the next
> success. The startup sweep counts. Observation performs no database or
> storage reads, and an observer or exporter failure changes no maintenance
> outcome.

**New criterion after OTEL-AC-026B:**

> - **OTEL-AC-026C:** Reference Pack maintenance freshness gauges are absent
>   before the first success, age through failures and reset on success,
>   carry no attributes, and read no database or storage state when
>   observed; observer or exporter failure changes no maintenance outcome.

### Part (b): the integrity scan (effective only with U-1)

**Replacement for the operation list in the paragraph that begins "Reference
Pack instrumentation uses exactly":** the eleven adopted names, then
`reference_pack.integrity_scan`, twelve in all.

**New sentence after "Lifecycle and reconciliation spans cover their owner
operation.":**

> An integrity-scan span covers one pass; each invalidation the pass
> publishes is its own `reference_pack.invalidate` operation.

**New row of the OTEL-REQ-078 table:**

> | `cartulary.reference_pack.integrity_scan.last_success.age` | ObservableGauge | `s` | Elapsed time since the last successful integrity-scan pass, without database reads. | No attributes. |

**Extension of the part (a) paragraph:** one more sentence.

> `cartulary.reference_pack.integrity_scan.last_success.age` has the same
> shape and semantics for integrity-scan passes.

**Extension of OTEL-AC-026C:** one more clause.

> `reference_pack.integrity_scan` emits only `cartulary.operation` and
> `cartulary.result`.

### Classification, records and projections

Change class under OTEL-REQ-016: the two gauges and the operation name are
each `additive_non_breaking`. The two parity fixes are `registry_equivalent`:
the emitted telemetry is the same before and after.

Migration note for the revision: no existing span, metric, attribute or
result changes. Deployments may add an alert on either age; nothing needs to
be removed.

Records at adoption: the OpenTelemetry NLSpec has no version field, so its
revision is the dated "(amended …)" marks above plus a Core 00 §1 paragraph
and ledger row. OTEL-AC-046 is met by OTEL-AC-026C. RP-AC-053 already
requires the telemetry owner to register every required operation name and
needs no change.

Typed projections (slice S23, additions only):

- `contracts/otel/cartulary_signal_registry.v2.json`: the gauge rows under
  scope `cartulary.reference_pack`, and `reference_pack.integrity_scan` in the
  closed `operation` values.
- The Go telemetry registry and operation allow-list
  (`internal/platform/telemetry`), and `ReferenceOperationNames()` in
  `internal/modules/reference_data/observation.go`.
- The frozen operation-name vector of slice S6
  (`persisted_identity_vectors_test.go`) gains the twelfth name; every
  existing token keeps its position.
- `make generate`, then `make otel-conformance`.

## U-4. Reference Pack and Core 04: maintenance failure

Adopted 2026-12-06 and applied by slice S23. Implemented by slice S24.

RP-REQ-200 says a failed sweep "preserves bytes and cannot change an
acknowledged administrative outcome", and RP-REQ-239 that scratch maintenance
"reports failures through the existing safe collection observation boundary".
Neither says what a failed sweep means for the process, and neither covers a
collection loop that dies. In the implementation the loop has no panic
recovery, so a panic ends the process outside the fatal path, and a loop that
returned would stop collection silently for the life of the process.

Core 04 REQ-04-154 already settles both questions for the Network Flow
cleanup dispatcher: a transient failure is telemetry and a bounded retry, and
an unexpected loop return or panic is `published_component_lost`. The draft
applies the same rule. Optional-pack upkeep does not close readiness, so a
storage fault that affects only collection cannot take the workbook out of
rotation. The pre-readiness startup sweep is unchanged: its failure fails
startup.

**Replacement for the two sentences of RP-REQ-200 "The collector runs before
readiness … cannot change an acknowledged administrative outcome.":**

> The collector runs before readiness after terminal-Job reconciliation,
> then retries once per minute with a 30-second per-sweep budget. A failed
> sweep preserves bytes and cannot change an acknowledged administrative
> outcome. A failure of the pre-readiness sweep fails startup. After
> readiness a failed sweep is observable through the Reference Pack
> telemetry boundary and is retried at the next cadence; it is not
> publication-component loss and does not change readiness. Unexpected
> return or panic of the collection loop is `published_component_lost`
> under Core 04 REQ-04-174 (amended 2026-12-05).

RP-REQ-239 needs no change: it already places scratch maintenance on "the
existing RP-REQ-200 collector" with "the same cadence".

**With U-1:** RP-REQ-284 gains one sentence at the end of its fourth
paragraph.

> Unexpected return or panic of the scanner loop is
> `published_component_lost` under Core 04 REQ-04-174.

**Core 04 companion.** New requirement after REQ-04-154. It is in Core 04 as
the proposed block REQ-04-174, with proposed criterion AC-661.

Version action: Reference Pack minor, shared with U-1 and U-2, under the
RP-REQ-019 sentence drafted in U-1. If U-4 is the only Reference Pack unit
adopted, that sentence moves with it.

Restatements at adoption: none found for "once per minute" or the 30-second
budget outside RP-REQ-200 (`git grep`, 2026-12-05). The fatal reason
`published_component_lost` is already in Core 04 REQ-04-146 and the
Extensions fatal-reason registry; no registry changes.

Typed projections: none. Implementation is slice S24.

## Open questions

Adoption "as drafted" settled O-1, O-3 and O-4 at their recommended answers:
Reference Pack minor version `0.6.0`, a fixed 3600-second scan cadence, and
Jobs queue time counted against the command deadline. O-2 was left out of the
drafts, so it is not adopted and stays open. The text of each question is kept
as written on 2026-12-05.

- **O-1 (U-1, U-2, U-4): is a Reference Pack minor version right?**
  RP-REQ-018 requires a new pack contract identifier and `contract_major` for
  a change to "consumer semantics". Recommended answer: minor `0.6.0`, with
  the RP-REQ-019 sentence drafted in U-1. No signed byte, identity, digest,
  trust, dependency, activation or pack-set rule changes; consumer requests,
  results and errors are the same; only the time at which the runtime
  detects loss changes. A new major would require pack contract `v4` and
  every pack to be rebuilt and re-signed for no byte change. The alternative
  is major 5.
- **O-2 (U-2): does the command need a Core 04 REQ-04-028 row?** The matrix
  names "Invoke recovery CLI" as the only deployment-local operator family.
  The Reference Pack import command is one too and has no row, with or
  without this unit. Recommended answer: add a row with the same cell as the
  recovery CLI when U-2 is adopted, and extend AC-427's audit list. It is
  left out of the draft because it changes an adopted matrix that this unit
  does not otherwise touch.
- **O-3 (U-1): is hourly the right scan cadence?** A full pass reads every
  eligible version's bytes once. With the default 512 MiB extracted ceiling
  per version, a deployment that retains twenty versions reads at most about
  10 GiB an hour. Recommended answer: 3600 seconds as a fixed value, not a
  configuration key; a key can be added later if a deployment needs one.
- **O-4 (U-2): should Jobs queue time count against the default?** With the
  default the command gives up 60 seconds after one full verification budget.
  A worker that is busy with another import for longer than that makes the
  command return exit `4` while the Job is still queued. Recommended answer:
  yes, count it and keep the default; the result names the Job, and
  `--timeout-seconds` raises the bound for a busy deployment.

## Adoption record

Adopted text and where it lives:

| Unit | Adopted text |
| --- | --- |
| U-1 | Reference Pack NLSpec `0.6.0`: RP-REQ-019, RP-REQ-092, RP-REQ-202, RP-REQ-205, RP-REQ-252, new RP-REQ-284, RP-AC-055 |
| U-2 | Reference Pack NLSpec: RP-REQ-180, RP-REQ-182, RP-AC-056. Core 01: REQ-01-714. Core 04: AC-660 |
| U-3 | OpenTelemetry NLSpec: the Reference Pack paragraphs of OTEL-REQ-060, three OTEL-REQ-078 rows, OTEL-AC-026C |
| U-4 | Reference Pack NLSpec: RP-REQ-200 and the last paragraph of RP-REQ-284. Core 04: REQ-04-174, AC-661 |

Core 00 records the adoption in its section 1 and in the ledger row
"Reference Data amendment units".

Differences from the drafts:

- **Date marks.** The drafts mark amended paragraphs "(amended 2026-12-05)",
  the day they were written. The adopted text says "(amended 2026-12-06)", the
  day of adoption. Nothing else in the adopted text differs from a draft.
- **Typed projections.** U-3 lists the signal registry and the Go telemetry
  registry. Two more typed lists repeated the OTEL-REQ-078 metric names and
  lacked the duration metric that the unit's parity fix adds to the table:
  the conformance checker's expected names and corpus case OTEL-CORPUS-015.
  Both now hold the three Reference Pack metric names.

- **O-5 correction.** RP-REQ-202 and RP-AC-055 were corrected on the day of
  adoption for the generic-profile lookup (see O-5 below). The draft of U-1
  does not have that exception.

Not adopted: O-2. The Core 04 REQ-04-028 matrix is unchanged.

### O-5. A generic-profile lookup reads the retained descriptor

Closed on 2026-12-06 by the first option below, a correction of the adopted
text. Found while implementing U-1 (slice S25).

The RP-REQ-202 paragraph and RP-AC-055, as first adopted, named
`LookupPackEntries` among the operations that "MUST NOT open a retained
object" without exception. For a pack of the generic dataset profile that
could not hold. RP-REQ-277 and the request
rules after RP-REQ-205 make such a lookup "select components and normalizers
from the retained descriptor", and the descriptor is the retained object
`payload/descriptor.json`. It is not in the derived index: the index stores
entries, objects and relationships only. The draft of U-1 missed this.

What the implementation does: a generic-profile `LookupPackEntries` opens
that one object, verifies its recorded length and digest before use, and on a
content failure returns `pack_unavailable` and starts invalidation. That is
the behavior the same paragraph requires of `GetPackDescriptor`. Lookups of
every other profile, and the other four index-served operations, open
nothing. No availability read re-hashes a whole version any more.

Two ways to close it:

- **Correct the text (recommended).** One sentence in RP-REQ-202 and one
  clause in RP-AC-055: a generic-profile `LookupPackEntries` opens and
  verifies the retained descriptor as `GetPackDescriptor` does, and is a
  detection source for that object. No code change. Cost per lookup stays one
  small object read and digest.
- **Index the lookup definitions.** Store each generic version's descriptor
  in the database when the index is built, so the lookup reads no object. It
  needs a migration (a new column or table, or a wider `entry_kind` check),
  and DDL is not authorized. It also needs a rebuild path for versions
  indexed before the change.

Resolution: the text was corrected. RP-REQ-202 now states the exception in one
sentence, RP-AC-055 carries the same clause, and Core 00 records the
correction after its adoption paragraph. No code changed, and no DDL was
authorized. The refactor tracker records the maintainer's reply and how it was
read (section 10).
