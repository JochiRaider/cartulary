# Reference Data specification amendment drafts

Status: units U-1 to U-7 and the companion O-2 of unit U-6 are adopted.
Nothing in this file is proposed any longer. Units U-5 and U-6 start at "Units
and gate G2" below, and "Adoption record for gate G2" says where their adopted
text lives. Unit U-7 starts at "Unit drafted after gate G2", and "Adoption
record for U-7" says what its adoption did and did not change. "Adoption
record for O-2" at the end does the same for the companion.

Units U-1 to U-4 were adopted on 2026-12-06. At gate G1 the maintainer
answered "Yes, all four" to the question "Adopt amendment units U-1 to U-4 so
slices S23-S26 can run?". The units amend the Reference Pack NLSpec, the
OpenTelemetry NLSpec, Core 01 and Core 04 for iteration 3 of the Reference
Data refactor, which
[the refactor tracker](reference_data-module-refactor-tracker.md) controls
(section 14, slices S17 and S23, work items RD-031 and RD-037).

Slice S23 moved the text of U-1 to U-4 into the adopted documents, which now
govern. For those units this file stays as the record of what was proposed;
their quoted blocks are the drafts of 2026-12-05 and are not maintained.
"Adoption record" lists where the adopted text differs from a draft, and the
correction that closed question O-5.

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
drafts, so that adoption did not cover it. It was adopted later as the
companion of unit U-6 ("Adoption record for O-2" at the end). The text of each
question is kept as written on 2026-12-05.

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

Not adopted at this gate: O-2. This adoption left the Core 04 REQ-04-028
matrix unchanged. The companion was adopted later ("Adoption record for O-2"
at the end).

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

## Units and gate G2

Drafted on 2026-12-06 by slice S41 (work item RD-055) for iteration 4 of the
refactor (tracker section 15). At gate G2, on the same day, the maintainer
answered "Adopt U-5 and U-6" to the question "Gate G2: adopt U-5 and U-6 as
drafted so S42 and S43 can run?". Both units are adopted as drafted, and the
adopted documents now govern; the quoted blocks below are the drafts and are
not maintained. The answer does not name the O-2 companion, which stayed
proposed at that gate. The maintainer adopted it later the same day
("Adoption record for O-2" at the end).

| Unit | Closes | Documents | Version action | Needs | Slice it unblocks |
| --- | --- | --- | --- | --- | --- |
| U-5 Index-generation collection | Q-13 (finding R10) | Reference Pack: new RP-REQ-285 and RP-AC-057; the version paragraph of section 1 | Reference Pack 0.6.0 to 0.7.0 | None | S42 |
| U-6 Operator reason registry | Q-12 (finding R13) | Reference Pack RP-REQ-182; new RP-AC-058; the version paragraph of section 1 | Reference Pack minor, shared with U-5 when both are adopted | None | S43 |
| O-2, optional companion of U-6 | O-2 of iteration 3 | Core 04 REQ-04-028 and AC-427 | Core 04 amendment record | None | None |

The three are independent. U-5 and U-6 can each be adopted alone. O-2 can be
adopted with U-6, without it, or not at all: it records how the command is
authorized, which no slice changes.

Names to confirm at adoption. The drafts contain no number.

| Name | Draft value | Where |
| --- | --- | --- |
| Reason for a failed retained-state check | `retained_state_unavailable` | U-6, RP-REQ-182 |
| Reason for a Job that failed internally | `job_execution_failed` | U-6, RP-REQ-182 |
| Code for a deployment that does not claim the profile | `extension_profile_not_claimed`, an existing Core 01 code | U-6, RP-REQ-182 |

## U-5. Reference Pack: index-generation collection

Adopted 2026-12-06 as drafted. Slice S42 implements it.

Every verification builds a new derived index generation: an import, a
reverify, each member of a refresh, the startup reconciliation of a built-in
and the index rebuild of a restore. Publication points the version at the new
generation, and removal clears the pointer. Nothing deletes a generation. No
statement in the runtime or in a tool deletes from the generation, index or
lookup-key tables, although the schema already cascades a generation's rows
from it and already grants the runtime role the deletion. One generation may
hold 2,000,000 entries and 5,000,000 relationships. A deployment that
reverifies or refreshes on a schedule therefore grows by a full index of every
selected version each time, without limit. The partial generation of a failed
attempt stays as well.

The adopted text gives the collector bytes and scratch only. RP-REQ-200 has
removal "make derived indexes unavailable" and schedules "physical byte
garbage collection". RP-REQ-239 keeps the scratch sweep away from "indexes".
RP-REQ-078 says that an unsuccessful reconciliation transaction "MUST leave no
durable unfinished reconciliation operation or index generation", which
covers the one path that builds inside its publication transaction. No
requirement says who deletes a generation that a later verification
superseded, or one that a failed operation left behind. Decision D-29 of the
refactor corrects a behavior only where adopted text already requires the
correction, so the deletion waits for this unit.

Facts the draft relies on, read from the implementation on 2026-12-06:

- Every consumer read, readiness check, retention proof and historical
  validation reaches index rows through the version's current pointer, inside
  one statement.
- One reader keeps generation identifiers from one statement to the next: the
  registry-compatibility check of activation reads the current pointers of
  the target and of its predecessors, then compares their rows. It runs in
  the activation transaction, which holds the pack key's ordered guard.
  Publication and removal, the only ways a generation of that key stops
  being current, take the same guard, so the generations stay current until
  the check ends.
- A version comes to name a generation in one of two transactions only. Owner
  finalization of an import, reverify, refresh or portable retention publishes
  every prepared member and closes the operation in one transaction. Startup
  reconciliation and the restore rebuild create the generation and name it in
  one transaction.
- The prepared record of an attempt names its generation (`index_id`). Only
  the publication of the same operation reads it, and that operation is
  nonterminal then.
- The foreign key from a version's current pointer to its generation
  restricts deletion: the database itself refuses to delete a current
  generation.
- The proof that a generation is collectable is served by two existing
  indexes, generation by operation and version by current index. The unit
  needs no DDL.

**New requirement after RP-REQ-200, proposed as RP-REQ-285:**

> **RP-REQ-285**
> Every derived index generation belongs to the operation that built it. A
> generation is *current* while a candidate version names it as its current
> index, and *in preparation* while its operation is nonterminal. A
> generation that is neither is *collectable*: a later verification of the
> same version superseded it, its version was removed, or its operation ended
> without publishing it. No consumer operation, readiness check, retention
> proof or restore admission reads a collectable generation.
>
> A generation MUST become current only in the transaction that makes its
> operation terminal, or in the transaction that creates the generation. A
> collectable generation therefore never becomes current again; a later
> verification builds a new one. A generation MUST stop being current only
> under the ordered guard of its pack key, and a transaction that reads the
> rows of a current generation in a later statement than the one that
> resolved it MUST hold that guard.
>
> The RP-REQ-200 collector of the serving runtime MUST delete collectable
> generations with their index rows and lookup keys. It MUST NOT delete a
> current generation or a generation in preparation. Each deleting
> transaction MUST itself prove that the generation's operation is terminal
> and that no candidate names the generation.
>
> Index-generation collection is the last stage of each cadence sweep after
> serving readiness. It follows scratch reconciliation and published-object
> collection, takes what remains of the shared per-sweep budget, and is not
> skipped for an error in an earlier stage when budget remains. The
> pre-readiness sweep and the deployment-local operator command do not
> perform it: neither needs the space, and neither startup nor an import may
> wait on, or fail for, the deletion of derived rows.
>
> Deletion is bounded work. The collector deletes a generation's rows in
> bounded batches, each in its own transaction, and the generation itself
> last, so that no statement's duration grows with the size of a generation.
> A sweep that spends its budget stops. That is not a failed sweep; the next
> sweep continues, including with a generation whose rows are partly deleted.
> A database failure in this stage fails the sweep under RP-REQ-200: every
> current generation is preserved, no health or administrative outcome
> changes, and the next cadence retries.
>
> Deleting a generation changes no version, envelope, attestation, attempt,
> operation or validation-summary record and releases no retained byte. A
> retained prepared record keeps the identifier of a deleted generation as
> history, and its absence is not an integrity finding. A sweep remains one
> `reference_pack.collection` operation, and its result covers this stage.

**New acceptance criterion, proposed as RP-AC-057:**

> | `RP-AC-057` | After a cadence sweep with budget to spare, no index generation remains that is neither current nor in preparation: a superseded generation, the generation of a removed version, and a complete or partial generation that a terminal operation did not publish are deleted with their index rows and lookup keys. Every current generation and every generation of a nonterminal operation is intact, and every consumer answer is unchanged. A sweep that stops for its budget is not a failed sweep, and the next sweep continues it. |

**Version paragraph of section 1, to follow the 0.6.0 paragraph.** The
second sentence is for U-5 and the third for U-6; each moves with its unit.

> Version 0.7.0, adopted on the adoption date, changes runtime maintenance
> and the reasons of the deployment-local operator result, and nothing else.
> The collector deletes derived index generations that are neither current
> nor in preparation (RP-REQ-285). The local operator import names two more
> failing steps and answers a deployment that does not claim the profile with
> a typed code (RP-REQ-182). Contract major 4, pack contract v3, canonical
> bytes, identities, request and result shapes, public errors and every
> consumer answer are unchanged, which is why RP-REQ-019 permits a minor
> version.

Version action: Reference Pack `0.6.0` to `0.7.0`, a minor version under the
third sentence of RP-REQ-019 ("a change to runtime maintenance"). See O-7.

Restatements at adoption (`git grep`, 2026-12-06): none. No adopted document
outside the Reference Pack NLSpec speaks of index generations, and inside it
only RP-REQ-078 and the `index_id` rule of the prepared record do; both stand
unchanged. RP-REQ-200 item 4 stands: removal clears the pointer, and the
generation is then collectable. The persistence minimum "deterministic index
identity" of RP-REQ-232 stands: the current generation of every retained
version is kept. Derived indexes stay part of backup (section 23); a backup
taken between two batches holds a partly deleted collectable generation, which
nothing reads.

Typed projections: none. The telemetry registry is unchanged, because the
stage is part of `reference_pack.collection`. No schema changes.

What slice S42 does with the adopted text: one stage function that the
serving collector calls after the object sweep; a test that counts the rows
of the three tables before and after a sweep for a superseded, a partial, a
removed, a current and an in-preparation generation; a check that restore
admission and Recovery's integrity checks accept a backup that holds a partly
deleted collectable generation.

## U-6. Reference Pack: operator reason registry

Adopted 2026-12-06 as drafted. Slice S43 implements it.

RP-REQ-182 gives every `internal_error` of the local operator import
"exactly one reason from this closed registry", and each of the six rows
names one failing step. Three outcomes of the command have no row, so the
implementation files each under a row that means something else:

| Outcome | Filed today as | What that row means |
| --- | --- | --- |
| An operational failure of the read-only retained-state checks, for example a failed read of a required table after schema readiness | `internal_error` with `schema_not_ready` | "Reaching the database, or its cryptographic-state, lineage or migration-head admission." |
| An admitted Job that ends `failed` with its own code `internal_error`, which carries no reason | `internal_error` with `observation_failed` | "Reading the admitted Job." |
| A deployment whose claims do not admit the Reference Pack profile | `internal_error` with `admission_failed` | "An operational failure of import preparation or Job admission that is not a typed rejection." |

A script that acts on the reason is misled in each case. The first looks like
a migration problem and is a failed read. The second says the command could
not read the Job, when it read it and the Job is terminal; the operator's
next step differs, because a Job that could not be read may still be running.
The third is not an internal error at all: the configuration is valid and
does not claim the profile.

The draft gives the first two outcomes a reason of their own, so that each
reason still means one step, and answers the third with the code Core 01
already defines for an unclaimed profile. It changes three things in
RP-REQ-182 and adds one criterion. The result shape, the schema ID
`cartulary.reference_pack_operator_result.v1` and the exit codes are
unchanged; all three outcomes keep exit `3`.

**Replacement for the sentence of RP-REQ-182 "The command loads the
deployment configuration through the normal configuration mechanism and
requires the Reference Pack profile to be admitted.":**

> The command loads the deployment configuration through the normal
> configuration mechanism and requires the Reference Pack profile to be
> admitted. A deployment whose resolved claims do not admit the profile
> returns `error_code='extension_profile_not_claimed'` with a null
> `reason_code`, exit `3` and null Job and pack attribution. The command
> decides this from the configuration and the claim contracts alone, before
> it reaches the database, takes a lease or touches storage; it is a typed
> refusal and not an `internal_error`.

**Replacement for the sentence of RP-REQ-182 that begins "Configuration,
storage, schema-readiness, admission, observation, and process-lease failures
map to `internal_error`", and for the registry that follows it.** Two rows
are new, and no existing row changes.

> Configuration, schema-readiness, retained-state, process-lease, storage,
> admission, observation and Job-execution failures map to `internal_error`
> without raw error text. Every `internal_error` carries exactly one reason
> from this closed registry:
>
> | `reason_code` | Failing step |
> | --- | --- |
> | `configuration_unavailable` | Loading or validating the deployment configuration. |
> | `schema_not_ready` | Reaching the database, or its cryptographic-state, lineage or migration-head admission. |
> | `retained_state_unavailable` | An operational failure of the read-only retained-state checks that follow schema readiness. |
> | `process_lease_unavailable` | Acquiring the process or serving lease, or losing it before the command ends. |
> | `storage_unavailable` | Opening the reference-pack storage root, scratch reconciliation, object collection, or an operational failure reading the incoming file or publishing its input bytes. |
> | `admission_failed` | An operational failure of import preparation or Job admission that is not a typed rejection. |
> | `observation_failed` | Reading the admitted Job. |
> | `job_execution_failed` | The admitted Job ended `failed` with the error code `internal_error`. |

**Replacement for the sentence of RP-REQ-182 "A canceled terminal Job maps
to `job_canceled`.":**

> A canceled terminal Job maps to `job_canceled`. A terminal `failed` Job
> whose error code is `internal_error` maps to `internal_error` with
> `job_execution_failed`; the result keeps its `job_id`, and it is the Job,
> not the command's observation of it, that failed.

**New acceptance criterion, proposed as RP-AC-058:**

> | `RP-AC-058` | The local operator import returns `internal_error/retained_state_unavailable` for an operational failure of the retained-state checks and `internal_error/job_execution_failed`, with the `job_id`, for an admitted Job that ends `failed` with `internal_error`. On a deployment that does not claim the profile it returns `extension_profile_not_claimed` with a null reason and exit `3` before it reaches the database, takes a lease or touches storage. |

RP-AC-056 needs no change: "Every `internal_error` carries its closed step
reason" stays true with eight rows.

Version action: Reference Pack minor, shared with U-5, under the same
sentence of RP-REQ-019 ("deployment-local operator observation"). If U-6 is
the only unit adopted, the version paragraph drafted under U-5 moves with it,
without its second sentence. See O-7.

Restatements at adoption (`git grep`, 2026-12-06): none. The six reason
tokens appear in no adopted document outside RP-REQ-182. Core 01 REQ-01-714
and Core 04 AC-660 restate the deadline and cancellation codes only, and
REQ-01-714 leaves the error mapping to the Reference Pack NLSpec.
`extension_profile_not_claimed` is in the Core 01 public error registry
(section 3.3.6.1), where it answers a request path of an unclaimed profile;
see O-8.

Typed projections: none. `contracts/reference-packs/operator_result.v1.schema.json`
types `error_code` and `reason_code` as strings and lists no value, so the
schema is unchanged. The reasons are constants of the operator command.

What slice S43 does with the adopted text: the command classifies the three
outcomes as above, and subtests of the closed-transport unit test cover each.

### O-2 companion: the Core 04 authorization matrix

**Adopted on 2026-12-06 as drafted** ("Adoption record for O-2" at the end).
Core 04 now governs; the text below is the draft and is not maintained. The
companion is optional, and independent of the text above. Core
01 REQ-01-714 says the command "is authorized as the recovery CLI is: by local operator
authorization, not by `deployment_admin`". Core 04 REQ-04-028 calls its
matrix "exhaustive for current-profile public route families and
deployment-local operator families that reference `deployment_admin`", and
the matrix names only "Invoke recovery CLI". Since REQ-01-714 was adopted the
matrix has therefore been one row short of its own claim. The other
deployment-local command, the Collaboration requeue (REQ-01-655), does not
mention `deployment_admin` and needs no row.

The companion adds the row and extends the audit clause of AC-427. Until its
adoption it was in Core 04 as a labelled proposed block after REQ-04-028. It
was left out of the
iteration-3 drafts because it changes an adopted matrix that unit U-2 did not
otherwise touch; it is drafted now because the maintainer asked for it as the
optional companion of this unit.

**New matrix row of REQ-04-028, after "Invoke recovery CLI":**

> | Invoke `operator reference-pack import` when `reference_pack` is claimed | Not a runtime capability and not authorized by `deployment_admin`; local operator authorization applies. |

**Replacement for the clause of AC-427 "MUST prove that the recovery CLI is
`deployment_admin irrelevant` because local operator authorization
applies":**

> MUST prove that the recovery CLI and, when `reference_pack` is claimed, the
> Reference Pack operator import are `deployment_admin irrelevant` because
> local operator authorization applies

Typed projections: whichever artifact implements the AC-427 route-inventory
audit gains one deployment-local operator family. No slice of the refactor
plans that change; adopting O-2 adds it to the handoff.

## Open questions for gate G2

Adopting a unit "as drafted" takes the recommended answer of each question
that names it.

- **O-6 (U-5): which sweeps collect index generations?** The draft says the
  cadence sweeps after readiness only. The alternative is every sweep,
  including the pre-readiness sweep and the sweep the operator command runs
  before admission. Recommended answer: as drafted. RP-REQ-200 makes a
  failure of the pre-readiness sweep fail startup, and the first start after
  adoption may find a large backlog; startup should neither wait up to a
  sweep budget for it nor gain a way to fail. The operator command would file
  a database failure of this stage under `storage_unavailable`.
- **O-7 (U-5, U-6): is a Reference Pack minor version right?** Recommended
  answer: minor `0.7.0`, shared. RP-REQ-019 permits a minor version for "a
  change to runtime maintenance, integrity-detection timing or
  deployment-local operator observation" that leaves "errors" unchanged. U-5
  is runtime maintenance and changes no answer. U-6 changes values of the
  operator result's `error_code` and `reason_code`; version 0.6.0 introduced
  the reason registry itself under the same sentence, and no public or
  consumer error changes. The alternative for U-6 is to treat the operator
  result's reasons as "errors" in the sense of RP-REQ-019, which RP-REQ-018
  would turn into a new contract major for no pack byte.
- **O-8 (U-6): what does an unclaimed deployment return?** Recommended
  answer: `extension_profile_not_claimed`, as drafted. The code already means
  that the deployment does not claim the profile, the operator result already
  carries public codes for typed refusals, and its two public details,
  `profile_id` and `route_family`, have no member in the result object and
  nothing to add for a command that serves one profile. Alternatives: keep
  `internal_error` and widen the `configuration_unavailable` row to cover a
  valid configuration that does not claim the profile; or return
  `invalid_operator_request` with exit `2`, on the reading of REQ-01-714 that
  the command is not defined for such a deployment.
- **O-9 (U-6): new reasons, or wider rows?** The draft adds
  `retained_state_unavailable` and `job_execution_failed`. The alternative
  changes no token and no code: widen `schema_not_ready` to "… or an
  operational failure of the retained-state checks that follow" and
  `observation_failed` to "Reading the admitted Job, or a terminal Job whose
  own code is `internal_error`". Recommended answer: new reasons. With wider
  rows the registry would match the implementation, but `schema_not_ready`
  would still name a failed read after the schema is ready, and
  `observation_failed` would still not say whether the Job is terminal.
- **O-2 (carried from iteration 3): does the command need a Core 04
  REQ-04-028 row?** Recommended answer: yes, as drafted in the companion
  above. It is separate from U-6 and can be declined alone.

## Adoption record for gate G2

Adopted text and where it lives:

| Unit | Adopted text |
| --- | --- |
| U-5 | Reference Pack NLSpec `0.7.0`: new RP-REQ-285, after the RP-REQ-200 block; RP-AC-057; the 0.7.0 paragraph of section 1 |
| U-6 | Reference Pack NLSpec `0.7.0`: three places of RP-REQ-182 (the unclaimed-profile sentences, the registry with two new rows, the failed-Job sentence); RP-AC-058; the 0.7.0 paragraph of section 1 |

Core 00 records the adoption in its section 1, in the ledger row "Reference
Data amendment units U-5 and U-6" and in the section 4.2 profile table.

Differences from the drafts: one. The version paragraph says "adopted
2026-12-06" where the draft said "adopted on the adoption date". Every other
adopted sentence is the drafted sentence.

Questions settled by adoption "as drafted", each at its recommended answer:
O-6 (cadence sweeps after readiness only), O-7 (Reference Pack minor `0.7.0`,
shared), O-8 (`extension_profile_not_claimed`) and O-9 (two new reasons).

Not adopted at this gate: O-2. This adoption left the Core 04 REQ-04-028
matrix and AC-427 unchanged, and the labelled block after REQ-04-028 stayed
proposed. The maintainer adopted the companion later the same day ("Adoption
record for O-2" at the end).

## Unit drafted after gate G2

Drafted on 2026-12-06, after slice S45 of the refactor (tracker section 15,
work item RD-059), because the maintainer asked for it ("Draft it"). The same
day the maintainer answered "Adopt U-7" to the question "Adopt unit U-7 as
drafted?". The unit is adopted as drafted, and Core 04 now governs; the quoted
block below is the draft and is not maintained.

| Unit | Closes | Documents | Version action | Needs | Slice it unblocks |
| --- | --- | --- | --- | --- | --- |
| U-7 Runtime class without `DELETE` | Q-15 (kept item K31, finding L17 item 5) | Core 04 REQ-04-153: one new runtime class | Core 04 amendment record | To take effect: the projections and the migration listed under "Projections and what adoption does not do" | S48, which also needed Q-16 (done) |

Name to confirm at adoption. The draft contains no number.

| Name | Draft value | Where |
| --- | --- | --- |
| The new runtime class | `table_read_insert_update` | U-7, REQ-04-153 |

## U-7. Core 04: a runtime class for tables that are changed and never deleted

**Adopted 2026-12-06.** The class is in the runtime list of Core 04
REQ-04-153. The labelled proposed block that followed REQ-04-153 while the
unit was a draft is removed.

### Why

Core 04 REQ-04-153 says "Every grantable object MUST have exactly one runtime
and one Recovery access class in the adopted object-ownership manifest", and
it closes the list of classes. Three runtime classes let the serving role
write a table:

| Class | Privileges |
| --- | --- |
| `table_read_write` | `SELECT`, `INSERT`, `UPDATE`, `DELETE` |
| `table_immutable` | `SELECT`, `INSERT`, `DELETE` |
| `table_append_only` | `SELECT`, `INSERT` |

So `UPDATE` comes only with `DELETE`. A table whose rows the owner changes in
place and never deletes has no class of its own and carries a `DELETE` grant
that no statement uses.

Slice S45 met this limit. Migration 33 moved the four Reference Pack tables
whose statements fit a narrower class: `reference_pack_indexes` to
`table_immutable`, and `reference_pack_lookup_keys`, `reference_pack_pins` and
`reference_pack_version_pins` to `table_append_only`. Nine tables stayed
`table_read_write` (refactor tracker, kept item K31). The serving role
inserts and updates each of them, locks rows in seven, and deletes from none:

| Table | What the serving role does besides `INSERT` and `SELECT` |
| --- | --- |
| `reference_pack_attempts` | Updates the outcome of an attempt; locks rows |
| `reference_pack_candidates` | Updates the condition of a version; locks rows |
| `reference_pack_current_set` | Updates the one row that names the current set; locks it |
| `reference_pack_key_state` | Updates a key's revision; locks rows |
| `reference_pack_metadata_versions` | Updates on conflict |
| `reference_pack_objects` | Clears `available` when an object is retired |
| `reference_pack_operations` | Sets the terminal state of an operation; locks rows |
| `reference_pack_registry_usage` | Updates a key's usage revision; locks rows |
| `reference_pack_repositories` | Updates the revision and root version of a repository; locks rows |

A row lock (`FOR UPDATE`) needs the `UPDATE` privilege, so a table that is
only locked would need the class too.

What the unused grant allows today: a defect, or a statement injected into
the serving process, can delete operation history, version conditions and the
revision rows that admission compares. With the new class the database
refuses those deletes. The gain has a limit: the role keeps `UPDATE` on the
same tables, so their rows can still be changed. The class removes one verb;
it does not make the rows tamper-proof.

Other owners may have tables of the same kind. That was not surveyed, and the
unit assigns no table.

### Text

**New item in the runtime class list of REQ-04-153, after
`table_read_write`:**

> - `table_read_insert_update`: table `SELECT`, `INSERT`, `UPDATE`; state that
>   its owner changes in place and never deletes, with unchanged Recovery
>   authority;

Nothing else in REQ-04-153 changes:

- No Recovery class changes. A table of the new class keeps `table_restore`.
- The sentence that lists what runtime MUST NOT receive is unchanged. The new
  class grants a subset of `table_read_write`.
- "There is no default access class" still holds. A table gets the class only
  by an entry in the manifest.

### Restatements

Only REQ-04-153 lists the classes. Three other places refer to them without
listing them and need no change:

- Core 01 REQ-01-661: "per-purpose access classes MUST be authored machine
  contracts".
- Core 04 AC-542: "per-purpose access allocation".
- The Testing Harness NLSpec, in its role evidence: "every positive and
  negative operation matches the authored object access classes".

The unit adds no requirement and no acceptance criterion, so the Appendix F
traceability matrix is unchanged.

### Projections and what adoption does not do

Adoption changes the adopted list and nothing else. No table moves until all
four of these are done:

1. `tools/schemas/cartulary.schema_object_ownership_manifest.v2.schema.json`:
   the `runtime_access_class` enum gains the value, and the validator is
   regenerated.
2. `tools/database-migrations/generate-catalog-projections.mjs`: a name set
   for the class, beside the sets for `table_immutable` and
   `table_append_only`; `tools/schema_object_ownership_manifest.json` is
   regenerated.
3. The two tests that hold the classes: `assertTableAccessClass` in
   `internal/platform/postgres/postgres_role_integration_test.go` gains the
   class and its privileges, and `assertManifestAccessClass` in
   `internal/modules/database_migrations/rebaseline_manifest_integration_test.go`
   admits it for tables.
4. One migration with `REVOKE DELETE ... FROM cartulary_runtime` for each
   assigned table and a reversing Down. It needs its own DDL authorization:
   the migration-33 authorization is spent.

Items 1 to 3 change surfaces of other owners: the harness tooling,
`platform.postgres` and `module.database_migrations`. The refactor hands such
changes off (tracker decision D-34) unless the maintainer authorizes them
with the unit.

Compatibility: a backup captured before the migration restores after it. The
migration changes grants only, and Recovery restores rows under its own
class, which is unchanged.

### Open questions for U-7

Adopting the unit "as drafted" takes the recommended answer of each question.

- **O-10: what is the class called?** Recommended answer:
  `table_read_insert_update`, as drafted. It follows the Recovery class
  `table_read_update`, which is named by its verbs. Alternatives:
  `table_no_delete`, or a name for the kind of state, such as
  `table_retained`; "retained" already has a meaning in the Reference Pack
  NLSpec, so that name would mislead there.
- **O-11: does the class need a validity rule?** `table_rebuild` is "valid
  only for" rebuildable derived state. Recommended answer: no rule. The
  manifest names the class per table, and the role test holds the grants to
  it; a rule such as "valid only where no runtime statement deletes" would
  repeat what the grant enforces.
- **O-12: is the ownership-manifest schema edited in place?** Recommended
  answer: yes, as `v2`. The schema file has been edited in place before, and
  the manifest is a repository artifact with no stored instances outside the
  tree. The alternative is a `v3` schema ID. The tooling owner decides.
- **O-13: is the unit worth adopting for nine tables?** No recommendation;
  it is the maintainer's weighing. For: least privilege for the serving role
  on trust and history state, and a class other owners can use. Against: a
  change to an adopted Core 04 list, three projection changes in other
  owners' surfaces and one more migration, for a grant that nothing uses
  today and a role that keeps `UPDATE` on the same rows.

## Adoption record for U-7

Adopted text and where it lives:

| Unit | Adopted text |
| --- | --- |
| U-7 | Core 04 REQ-04-153: the item `table_read_insert_update` in the runtime class list, after `table_read_write` |

Core 00 records the adoption in its section 1, in the "Adopt U-7" paragraph
and the ledger row "Reference Data amendment unit U-7".

Differences from the draft: none. The adopted item is the drafted item.

Questions settled by adoption "as drafted", each at its recommended answer:
O-10 (the name `table_read_insert_update`), O-11 (no validity rule) and O-12
(the ownership-manifest schema is edited in place as `v2` when the projection
is made). O-13 was the adoption decision itself.

Not changed by the adoption:

- No table is assigned to the class. `tools/schema_object_ownership_manifest.json`
  and the grants of every table are as migration 33 left them.
- The four items of "Projections and what adoption does not do" are not done.
  The manifest schema does not yet admit the class. This is a projection that
  lags the adopted text, not a conflict: no manifest entry uses the class.
- The migration is not authorized. Refactor tracker question Q-16 asks for the
  DDL authorization and for the three projection changes in other owners'
  surfaces, and slice S48 waits for it.
- O-2 stayed proposed. It was adopted later the same day ("Adoption record
  for O-2" below).

Update of 2026-12-06, slice S48. The maintainer answered "Authorize S48" to
the question "Authorize migration 34 and the three class projections (slice
S48)?" (refactor tracker Q-16 and decision D-37). The four items are done:

- the manifest schema admits `table_read_insert_update`, in place as `v2`,
  and its validator is regenerated;
- the migration generator has the class set, and the regenerated manifest
  gives the nine tables the class;
- `assertTableAccessClass` and `assertManifestAccessClass` hold the class;
- migration 34 revokes the serving role's `DELETE` on the nine tables.

The first three bullets of "Not changed by the adoption" above describe the
state between the adoption and S48 and no longer hold. The fourth no longer
holds either: O-2 is adopted, as the next section records.

## Adoption record for O-2

On 2026-12-06 the maintainer answered "I approve O-2". The refactor tracker
had listed the companion as its last open item ("O-2: adopt or decline."). The
companion is adopted as drafted in "O-2 companion: the Core 04 authorization
matrix" above.

Adopted text and where it lives:

| Item | Adopted text |
| --- | --- |
| Matrix row | Core 04 REQ-04-028: the row "Invoke `operator reference-pack import` when `reference_pack` is claimed", after "Invoke recovery CLI" and with the same cell |
| Audit clause | Core 04 AC-427: "MUST prove that the recovery CLI and, when `reference_pack` is claimed, the Reference Pack operator import are `deployment_admin irrelevant` because local operator authorization applies" |

Core 00 records the adoption in its section 1, in the "I approve O-2"
paragraph and the ledger row "Reference Data amendment companion O-2". The
ledger row "Reference Data amendment units U-5 and U-6" names that row as a
later record.

Differences from the draft: none. The row and the clause are the drafted
text. The labelled proposed block after REQ-04-028 is removed from Core 04.

Not changed by the adoption:

- No authorization. Core 01 REQ-01-714 already authorizes the command by
  local operator authorization and not by `deployment_admin`. The matrix now
  says so too.
- No requirement identifier, acceptance-criterion identifier or version.
- No typed projection. On 2026-12-06 no tracked file outside `docs/` names
  AC-427 or holds a `deployment_admin` relevance classification of the
  deployment-local operator families (`git grep` over the whole tree). So no
  artifact implements the AC-427 route-inventory audit yet, and none had to
  change. When one is written it has two deployment-local operator families
  to classify as `deployment_admin irrelevant`: the recovery CLI and, when
  `reference_pack` is claimed, the Reference Pack operator import. The
  refactor tracker carries this as a handoff note.
