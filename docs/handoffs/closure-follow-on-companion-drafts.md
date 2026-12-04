# Closure follow-on companion drafts

Status: drafts of 2026-12-04. C-1 was adopted on 2026-12-04 with the
answer "Yes" and is applied; C-2 is not adopted, except its Testing Harness
pair, which C-1 carries. They amend subsystem NLSpecs for the closure
follow-on remediation in
`closure-follow-on-remediation-tracker.md`. Under that tracker's section 2, a
subsystem companion is drafted here, not in the adopted document, and each
unit is adopted on its own by the maintainer. C-3 to C-7, drafted on
2026-12-04 for Phase 3, were adopted the same day with the answer "Yes, adopt
C3 to C7", together with the recommended answers to Q-1 to Q-4, and are
applied: C-3 to C-6 carry decision D-8 (Network Flow contract major 11) and
C-7 carries D-9 (the Evidence custody fault route). C-4a, found while
applying C-4, is proposed and not adopted.

## C-1. Testing Harness: the traceability checker in `lint-markdown`

Adopted 2026-12-04. The Testing Harness NLSpec carries the text below, and
the projection is applied: `tools/task_surface_owner.json` declares
`lint_markdown.v3` and the Appendix F side effect, and `make generate`
refreshed the task-surface projections.

Decision D-6 runs the specification checker from `make lint-markdown` and
gives Appendix F §F.4 to §F.6 one public regeneration target. Two adopted
Testing Harness rules stand in the way:

- TH-HARNESS-REQ-608 says the command "invokes the installed Biome CLI
  directly" and lets documentation be read only through `lint-markdown`.
- TH-HARNESS-REQ-809 fixes the public names at exactly 62.

W-09 already made `lint-markdown` run the checker after Biome, in report mode,
without amending REQ-608. That working-tree change is ahead of its owner, and
this unit closes the gap.

The draft makes `lint-markdown` the regeneration target. The checker
regenerates Appendix F as a safe fix, the way Biome applies its fixes, and
then fails on any finding that remains. A separate public target would need
REQ-608 to admit a second documentation reader and REQ-809's count to become
63, so it is the alternative, not the recommendation. The command's behavior
changes materially, so its command ID versions once (REQ-809).

**Replacement for the second paragraph of TH-HARNESS-REQ-608, from "The
command invokes":**

> The command invokes the installed Biome CLI directly with `--write`, using
> `biome.markdown.json` for scope and rules. It applies available safe fixes
> and returns failure for remaining diagnostics. When Biome succeeds, the
> command runs the documentation checker `tools/docs/spec-trace.mjs` over the
> Core and subsystem specification documents (amended 2026-12-04). The
> checker regenerates Appendix F §F.4 to §F.6 between their markers and
> returns failure for any remaining finding of the traceability rules in
> Core 00 §5.2. It writes only Appendix F, and no test, generator, runtime
> metadata, conformance or release evidence runs it or reads its output. This
> standalone maintenance command does not use harness preflight, tool
> preparation, file hashing, lint-result caches, success stamps, or retained
> reports. Biome and checker output and exit status pass through Make
> directly; harness input, output-mode, evidence and failure normalization
> contracts do not apply to it. Install its dependencies explicitly with
> `make bootstrap PART=frontend` when needed.

**Replacement row in §4.3:**

> | `lint-markdown` | `cartulary.harness.command.lint_markdown.v3` | `static_analysis_security` | `helper_only` | `human_summary` | none | `diagnostic_synthesis` (Section 4) | `authored_source_write` | `public_active` | Biome Markdown lint with safe automatic fixes, then the Core 00 §5.2 traceability checker, which regenerates Appendix F §F.4 to §F.6 and fails on remaining findings; other generated ledgers remain generator-owned. |

**Trailer:** the `Verified by:` trailer of TH-HARNESS-REQ-811 gains AC-542,
the Testing Harness pair of C-2.

**Projection on adoption:** `tools/task_surface_owner.json` sets the command
ID to `cartulary.harness.command.lint_markdown.v3`, its side-effect paths name
Appendix F, and `make generate` refreshes the task-surface projections. The
checker test row `harness.command_surface.behavior.spec_trace_checker` already
covers the fix mode with in-memory fixtures.

## C-2. Trailer pairs that name subsystem requirements

Before the Core 04 and Core 05 `Verifies:` lines were deleted, every pair that
named a Core requirement joined that requirement's trailer. Fourteen pairs
named subsystem requirements, whose trailers live in those documents. None of
those trailers names the Core criterion today:

| Subsystem requirement | Core criterion | Document |
| --- | --- | --- |
| EXT-REQ-141, EXT-REQ-198, EXT-REQ-222 | AC-544 | Extensions |
| EXT-REQ-213 | AC-404 | Extensions |
| EXT-REQ-237 | AC-568 | Extensions |
| NF-REQ-182, NF-REQ-224 | AC-544 | Network Flow Activity |
| REQ-RPT-025, REQ-RPT-026, REQ-RPT-026a to REQ-RPT-026d | AC-553 | Reporting |
| TH-HARNESS-REQ-811 | AC-542 | Testing Harness (applied with C-1) |

Recommendation: each subsystem requirement's `Verified by:` trailer gains the
Core criterion in that document's next adopted amendment. Extensions and
Network Flow Activity take theirs with the Phase 3 unit for D-8, and the
Testing Harness takes its pair with C-1. Reporting has no amendment planned,
so its six pairs wait. They are recorded here and in the tracker's work log,
so no pair is lost meanwhile. The pairs are navigation only, and no claim or
behavior depends on them.

## C-3. Network Flow 11.0.0: seeded groups in workspace order

Adopted 2026-12-04 and applied, with the adoption sentence added to the new
status paragraph.

Decision D-8 holds: W-13 measured a plan with the same index and index
condition as today's when the rank join keeps the explicit table bound. The
unit adds a closed sort token, and Network Flow Table 1-A classes a new closed
token as a contract major with new IDs for the affected schemas.

Design:

- The token is `network_flow_table_order`. It is a sort key only: it names no
  column, no presentation column offers it, and it is not a filter field. Its
  value for a row is the position of the row's table in the query's resolved
  `table_ids[]`, which NF-REQ-119 already puts in workspace order.
- Both `nf.tables.query` and `nf.rows.query` admit it, because Table 13-A is
  shared. On the single-table route every row has the same rank.
- `effective_sort_v2` replaces `effective_sort_v1` with the same algorithm.
  The default tail is unchanged, so a request that omits the token returns
  the order it returned before.
- A cursor position stores no rank. The rank comes from the position's
  `network_flow_table_id` and the cursor's bound `table_ids[]`.
- The seeded entry sends the token, so seeded groups follow workspace order
  with no client reordering.

**Substitutions:**

| Location | Now | Becomes |
| --- | --- | --- |
| Front matter | `document_version: 10.1.0`, `contract_major: 10` | `document_version: 11.0.0`, `contract_major: 11` |
| §1, the paragraph beginning "Version `10.1.0` is adopted/current" | "is adopted/current" | "was adopted" |
| §1, the paragraph beginning "This NLSpec defines" | "Public contract major is `10`"; "Clients without major 10 support" | "Public contract major is `11`"; "Clients without major 11 support" |
| NF-REQ-006a | `contract_major=10`; "does not support major `10`" | `contract_major=11`; "does not support major `11`" |
| Table 1-A, "New additive capability" row, and the paragraph after the table | "contract major `10`" (twice) | "contract major `11`" |
| Table 1-B, Extensions row | version `0.14.10` | version `0.14.11` |
| Table 3-A, NF-GATE-002 | major `10` | major `11` |
| NF-REQ-088d, `owner_contract_ref` row, and NF-REQ-212 | `network_flow_activity@10` | `network_flow_activity@11` |
| NF-REQ-124, NF-REQ-139, NF-REQ-141c, Tables 17-E1 and 17-E2, and NF-REQ-169 | every `effective_sort_v1` | `effective_sort_v2` |
| Table 13-A1 | `table_query_request.v2`, `table_query_continuation.v2`, `rows_query_request.v2`, `rows_query_continuation.v2` | `.v3` for each |
| Table 17-E1 and the `nf.tables.query` cell of Table 17-B | the result schema ID | `cartulary.network_flow.table_query_result.v4` |
| Table 17-E2 and the `nf.rows.query` cell of Table 17-B | the result schema ID | `cartulary.network_flow.rows_query_result.v4` |
| NF-AC-108, NF-AC-114, NF-BLOCK-002 | major `10` | major `11` |
| NF-REQ-181 | `cartulary.network_flow_activity.current.v10`, version `10.1.0`, contract major `10` | `cartulary.network_flow_activity.current.v11`, version `11.0.0`, contract major `11` |
| NF-REQ-187 | contract major `10` | contract major `11` |
| NF-REQ-188, paragraph "Current graph request and resource schemas" | "supports public major 10" | "supports public major 11" |
| NF-REQ-202 | "Public contract major is 10"; "entrypoint is major 10" | "Public contract major is 11"; "entrypoint is major 11" |
| §29.2, after NF-REQ-212: "For major 10 request admission (NFREQ-176)" | as quoted | "For request admission (NF-REQ-176)" |

**New §1 status paragraph, first in §1:**

> Version `11.0.0` is adopted/current. Contract major 11 adds the sort token
> `network_flow_table_order` (NF-REQ-123, Table 13-F), defines it in
> `effective_sort_v2`, which replaces `effective_sort_v1` (NF-REQ-124), and
> makes it the seeded sort of NF-REQ-054g, so that seeded groups appear in
> workspace order (NF-REQ-054c). The sort, query request, continuation and
> result schemas of `nf.tables.query` and `nf.rows.query` take new
> identifiers (Table 13-A1, Tables 17-B, 17-E1 and 17-E2). State 7, minimum
> migratable state 7, configuration major 2, every route path, error code and
> persisted resource are unchanged; there is no migration. Table 1-B names
> Extensions version `0.14.11`. A deployment at major 11 rejects, before
> publication, an incident bundle whose Network Flow members were exported at
> major 10, as Core 04's complete incident portability amendment requires.
> Clients without major 11 support omit the workspace.

**NF-REQ-054c, last sentence of the second paragraph, becomes:**

> Seeded flow results follow the same rendering and grouping rule and preserve
> the `nf.rows.query` server order, in which each table's rows are contiguous
> and tables follow workspace order.

**NF-REQ-054g, third paragraph, second sentence, becomes:**

> The workspace issues `nf.rows.query` with
> `table_scope.mode='all_active_tables'`, that one filter, and the caller sort
> `network_flow_table_order` ascending, so that each table's rows are
> contiguous and tables appear in workspace order.

**NF-REQ-123 becomes:**

> Only the fields in Table 13-D except `network_flow.endpoint_ip`, plus
> `network_flow_row_id`, `network_flow_table_id`, `source_row_number`, and
> `network_flow_table_order`, are sortable. `network_flow_table_order` is a
> sort key only: it names no column, no presentation column offers it, and it
> is not a filter field. The implementation MUST reject visible labels,
> unmapped raw fields, graph IDs, pseudo-field `network_flow.endpoint_ip`, and
> storage field names as sort keys.

**Table 13-F gains a last row:**

> | Table order (`network_flow_table_order`) | Position of the row's table in the query's resolved `table_ids[]`, which NF-REQ-119 puts in workspace order. | Never null. |

**NF-REQ-124 gains, after its omission paragraph:**

> `effective_sort_v2` replaces `effective_sort_v1` with the same algorithm and
> default tail, and admits `network_flow_table_order` as a caller item. A
> caller sort without that token yields the same order under both versions.
> No `effective_sort_v1` reader remains current.

**NF-REQ-126b gains, after its first paragraph:**

> A position stores no value for `network_flow_table_order`. Its rank is the
> position of the position's `network_flow_table_id` in the cursor's bound
> `table_ids[]`, so continuation compares rank without a separate member.

**Table 23-A gains:**

> | `NF-AC-129` | A row query sorted by `network_flow_table_order` returns each table's rows contiguously, with tables in workspace order, on a fixture whose table identifier order differs from its creation order. A continuation that crosses a table boundary returns no duplicate and no gap, and a seeded result groups its matches in that order. |

**Compatibility:**

- Seven wire identifiers change: `cartulary.network_flow.sort.v3`,
  `table_query_request.v3`, `table_query_continuation.v3`,
  `table_query_result.v4`, `rows_query_request.v3`,
  `rows_query_continuation.v3` and `rows_query_result.v4`. Every other
  schema keeps its identifier and bytes.
- Discovery reports major 11. The packaged client ships with the server, and
  a client without major 11 support omits the workspace.
- A cursor issued before the cutover fails with `network_flow_cursor_invalid`
  under Table 13-G.
- Incident bundles: `incidentbundles` compares each extension catalog's
  `contract_major` with the destination's, so Network Flow members exported at
  major 10 are rejected before publication. Owners export before upgrading
  and re-import original sources afterwards, as for major 10. The tracker's
  G-4 entry did not list this; see open question Q-1.
- No persisted state, state version, migration or DDL changes.

**Projection on adoption (W-15 to W-18):**

- `contracts/network-flow`: the token in `SortFieldKey`, the seven
  identifiers, `contract_major` 11 in every file that carries it, and the
  frontend entrypoints file for major 11.
- Extensions build inputs: client support, implementation bindings and the
  Core 00 recognition fragment at major 11; `contracts/imports/index.json`
  names `network_flow_activity@11`.
- Go: the portability export and prepare checks, the import facade reference,
  and the rank term in `rowsPageStatement` (ordinality join plus the explicit
  `network_flow_table_id = ANY($2)` bound, as W-13 measured).
- Client: the seeded query sends the token; generated types follow.
- `make generate` changes the Extensions integrity artifact through the
  Network Flow descriptor and fragments. Those differences are expected and
  are listed before generating.

## C-4. Extensions 0.14.11: Network Flow major 11

Adopted 2026-12-04 and applied.

EXT-REQ-170 requires the Network Flow major to move in Extensions, Core 00,
Core 01, Core 03 and Core 04 together. Core 03 states no literal major
(REQ-03-011A selects "the current contract major adopted by Network Flow
Activity NF-REQ-006a"), so it needs no change. Extensions keeps contract
major 2; precedent is a patch step (0.14.7 to 0.14.8 for major 10).

**Substitutions:**

| Location | Now | Becomes |
| --- | --- | --- |
| Front matter | `document_version: 0.14.10` | `document_version: 0.14.11` |
| §1, the paragraph beginning "Version `0.14.10` is adopted/current" | "is adopted/current" | "was adopted" |
| Table 6-A, `network_flow_activity` row | major `10` | major `11` |
| Discovery baseline paragraph ("For the coordinated adoption baseline") | `contract_major=10` | `contract_major=11` |
| EXT-REQ-142 | "Network Flow major 10 MUST use" | "Network Flow MUST use" |
| EXT-REQ-170 | "Network Flow `contract_major=10`, document version `10.1.0`" | "Network Flow `contract_major=11`, document version `11.0.0`" |
| EXT-AC-110 | "contract major 10" | "contract major 11" |
| EXT-GATE-001 | `network_flow_activity@10` | `network_flow_activity@11` |
| EXT-GATE-007 | "current major 10/state 7" | "current major 11/state 7" |
| §31 note "The 2026-11-05 coordinated incident-portability amendment" | "Network Flow major 10/state 7 declares" | "Network Flow state 7 declares" |
| Appendix B.1 example | `"contract_major": 10` | `"contract_major": 11` |

**New §1 status paragraph, first after the 2026-11-08 paragraph:**

> Version `0.14.11` is adopted/current. It is a coordinated patch: Table 6-A,
> the discovery baseline, EXT-REQ-170, EXT-AC-110, EXT-GATE-001, EXT-GATE-007
> and Appendix B.1 name Network Flow contract major `11` and document version
> `11.0.0`, and EXT-REQ-142 and the §31 portability note no longer name a
> Network Flow major. Five trailers gain Core 04 criteria that verified them
> through Core 04 `Verifies:` lines before those lines were removed.
> Extensions contract major 2 and every Extensions schema and algorithm are
> unchanged. The generated registry, owner-fragment and integrity artifacts
> change because the Network Flow descriptor's major changes.

**Trailers (the Extensions pairs of C-2):**

| Requirement | `Verified by:` now | Gains |
| --- | --- | --- |
| EXT-REQ-141 | EXT-AC-034, EXT-AC-064 | AC-544 |
| EXT-REQ-198 | EXT-AC-094 | AC-544 |
| EXT-REQ-213 | EXT-AC-104, EXT-AC-151 | AC-404 |
| EXT-REQ-222 | EXT-AC-118 | AC-544 |
| EXT-REQ-237 | EXT-AC-045, EXT-AC-086, EXT-AC-160 | AC-568 |

## C-5. Core statements of the Network Flow major

Adopted 2026-12-04 and applied; Core 00 records it in §1 and in the ledger row
"Closure follow-on Network Flow major 11".

| Location | Now | Becomes |
| --- | --- | --- |
| Core 00 §4.2 profile table, `network_flow_activity` row | major `10`; version `10.1.0` | major `11`; version `11.0.0` |
| Core 01 REQ-01-267A | "Network Flow Activity contract major 10 registers" | "Network Flow Activity registers" |
| Core 04 AC-370 | "`network_flow_activity` uses major `10`" | "`network_flow_activity` uses major `11`" |
| Core 04 AC-568, second paragraph | "Network Flow major 10/state 7 retains" | "Network Flow state 7 retains" |
| Core 04 "Complete incident portability security amendment (2026-11-05)" | "enabled Network Flow major 10/state 7 whenever that state is present." | "enabled Network Flow major 11/state 7 whenever that state is present. Network Flow members exported at another major are incompatible and are rejected before publication." |

Core 00 records the adoption in §1 and in its ledger, and the "Complete
incident portability" row's later-records cell names this adoption for the
Network Flow major.

## C-6. Network Flow schema identifiers that lag the contracts

Adopted 2026-12-04 with C-3 (Q-4) and applied.

Found while drafting C-3. Ten schema identifiers, in thirteen places in the
Network Flow document, differ from the identifiers the contracts declare and the
implementation serves. Each mapping below matches the same schema name. The
correction is editorial and fits in 11.0.0; no wire identifier changes. C-3's
result rows already take the major 11 identifiers.

| Location | Document now | Contract |
| --- | --- | --- |
| Table 14-H (NF-REQ-141) and the `nf.graphs.query` cell of Table 17-B | `network_flow_graph_query_result.v1` | `cartulary.network_flow.graph_query_result.v3` |
| Table 17-B, `nf.rejected_rows.query` cell, and Table 17-E3 | `network_flow_rejected_rows_query_result.v1` | `cartulary.network_flow.rejected_rows_query_result.v2` |
| Table 17-B, `nf.graphs.contributors.query` cell | `network_flow_graph_contributor_query_result.v1` | `cartulary.network_flow.graph_contributor_query_result.v3` |
| Table 17-B, `nf.indicator_links.create` cell | `network_flow_indicator_link_result.v1` | `cartulary.network_flow_indicator_link_result.v2` |
| Table 17-B3 | `cartulary.network_flow_table_list.v2` | `cartulary.network_flow_table_list.v3` |
| Table 17-B4 | `cartulary.network_flow_table_get.v2` | `cartulary.network_flow_table_get.v3` |
| Table 17-B5 | `cartulary.network_flow_table_mutation_result.v2` | `cartulary.network_flow_table_mutation_result.v3` |
| NF-REQ-170f | `cartulary.network_flow.reporting_graph_source.v2` | `cartulary.network_flow.reporting_graph_source.v3` (Table 1-B already names v3) |
| NF-REQ-183 | `cartulary.network_flow_activity.configuration_namespace.v1` | `cartulary.network_flow_activity.configuration_namespace.v2` |
| NF-REQ-184 (two places) | `cartulary.network_flow_activity.postgres_rows.v2` | `cartulary.network_flow_activity.postgres_rows.v3` |

The three `target_table_schema_id` rows are left out (open question Q-3).

## C-7. Testing Harness: Evidence custody fault fixture route

Adopted 2026-12-04 and applied (TH-HARNESS-REQ-450, §12.2.10,
TH-HARNESS-AC-008).

Decision D-9: AC-639 needs Evidence whose lifecycle and linked blob violate
Core 02 REQ-02-190, a state no product write can produce. Today the Go test
writes it with raw SQL and the browser row rewrites the view response. The
route gives both tests one Evidence-owned way to produce the state.

**TH-HARNESS-REQ-450, the "Fixture routes include" sentence, becomes:**

> Fixture routes include
> `POST /api/v1/test/incidents/{incident_id}/saved-views/system` and
> `POST /api/v1/test/incidents/{incident_id}/evidence/{record_id}/custody-state`.

**New §12.2.10, after §12.2.9:**

> ### 12.2.10 Evidence custody fault fixture
>
> `POST /api/v1/test/incidents/{incident_id}/evidence/{record_id}/custody-state`
> is a harness fixture route with the same enablement, host/origin, and token
> authorization predicates as the runtime identity route (amended on
> adoption, D-9). It persists one Evidence custody state that Core 02
> REQ-02-190 forbids every product write to produce, for scenarios that verify
> how the product reads, presents, refuses access to, and corrects such a row.
> It MUST NOT be exposed as production API behavior, MUST NOT be listed in
> production OpenAPI, MUST NOT accept ordinary session, role, CSRF, bearer,
> bootstrap-token, or `deployment_admin` authorization as a substitute for the
> test-route token, and MUST fail host/origin or token checks before decoding
> the body or reading the record.
>
> Evidence owns the route. One Evidence harness control function performs the
> write, and the harness server profile registers it as an Evidence test-route
> contribution; ordinary builds contain neither the route nor the function.
> Integration tests that need the state call the same function, and no other
> test writes Evidence custody state below the product boundaries.
>
> The request body is exactly `schema_id` and `lifecycle_state`. `schema_id`
> is `cartulary.test.evidence_custody_fault.v1`. `lifecycle_state` is a Core 02
> Evidence lifecycle value that, with the record's current linked blob,
> violates REQ-02-190: `quarantined` over a blob in `upload_state='available'`,
> or `available` or `released` over no blob or over a blob in
> `upload_state='quarantined'`. Any other value, a value that satisfies the
> bridge for the current blob, an unknown, duplicate, missing or null member,
> non-object JSON, invalid JSON, or trailing data fails with `400`,
> `error.code=invalid_mutation_payload`. An unknown incident fails with `404`,
> `error.code=incident_not_found`; a record that is not an active Evidence
> record of that incident fails with `404`,
> `error.code=evidence_record_not_found`.
>
> The write changes only the Evidence row's lifecycle state. It leaves the row
> version, the linked blob and its upload state, revisions, history, audit,
> collaboration events and access handles unchanged, and it runs no product
> validation or side effect. Success returns `200` in the standard success
> envelope with `data` exactly
> `schema_id='cartulary.test.evidence_custody_fault_result.v1'`, `record_id`,
> `lifecycle_state`, and `blob_upload_state`, which is null when no blob is
> linked.
>
> The route does not weaken REQ-02-190 for any product path. Every product
> write still rejects the state, and only an ordinary lifecycle edit that
> satisfies the bridge leaves it.

**TH-HARNESS-AC-008 row:** its input cell gains "and Evidence custody fault
fixture inputs"; its evidence cell gains "Evidence custody fault success and
rejection of a bridge-satisfying value"; its failure cell gains "custody fault
accepts a bridge-satisfying value or changes the row version".

**Projection on adoption (W-20):** an Evidence harness control function and
`evidence.RegisterTestRoutes()` beside `savedviews.RegisterTestRoutes()` in
`internal/app/server/server_profile_harness.go`; the route in the
test-route inventory and its boundary rows; the Go test
`TestInconsistentEvidenceAccessIsRestoredByALifecycleEdit_Integration` calls
the function in place of its raw `UPDATE`; the AC-639 browser row drops
`installOwnedRoute`, applies the fault through the route, and then checks the
message and disabled controls, a preview request answered `409`
`evidence_access_unavailable` with reason `evidence_quarantined`, the
lifecycle edit to Available through the inspector, and preview and download
succeeding afterwards.

## C-4a. EXT-AC-064 still names Network Flow major 10

Adopted 2026-12-04 ("All four"). C-4's table missed one statement of the major:
EXT-AC-064 reads "Network Flow major 10/state 7 instead participates
completely". EXT-REQ-170 makes a partial major update invalid. The proposal
words it without a major, as C-4 did for EXT-REQ-142 and the §31 note:
"Network Flow state 7 instead participates completely". No version changes
beyond 0.14.11.

## C-7a. Testing Harness: the custody fault keeps the Evidence read model current

Adopted 2026-12-04 ("All four"). Found by the W-20 browser row (Q-6). Workbook reads
Evidence state from the Evidence grid projection (`evidence_grid_projection`),
which every product write refreshes from the Evidence row in the same
transaction. A fixture that changes only the row leaves the projection at the
earlier state: the inspector renders `available` while preview and download
refuse with `evidence_quarantined`. The AC-639 browser row cannot show the
corrective message without rewriting a response, which G-5a removes.

**§12.2.10, the first sentence of its fourth paragraph becomes:**

> The write changes the Evidence row's lifecycle state and, in the same
> transaction, refreshes that record's Evidence grid projection row from the
> row, as every product write does, so every read of the record reflects the
> persisted state.

The rest of the paragraph is unchanged: row version, linked blob, revisions,
history, audit, collaboration events and access handles stay as they were,
and no product validation or other side effect runs.

**Projection on adoption:** the control function takes the Evidence
projection refresher (`RefreshEvidenceTx`, the port Evidence's product writes
use), and the harness server profile passes it to the route contribution.
The route test asserts that the grid row shows the fault; the AC-639 browser
row then passes as written.

**Alternative:** keep §12.2.10 as adopted and record the AC-639 browser
coverage as the server refusal only, without the rendered message. G-5a's
risk, a client that renders the state from a different field, then stays
open.

## C-7b. Testing Harness: which tests may write Evidence custody state

Adopted 2026-12-04 ("All four"). §12.2.10 says "no other test writes Evidence
custody state below the product boundaries", but about twenty test sites seed
Evidence lifecycle or blob state by SQL. Most seed consistent states; two
(`access_handle_integration_test.go:208` and `:215`) link `available` Evidence
to a `pending` or `failed` blob, a REQ-02-190 violation the fixture does not
admit.

**§12.2.10, the last sentence of its second paragraph becomes:**

> Integration tests that need such a state call the same function, and no
> other test persists a state that violates REQ-02-190 below the product
> boundaries.

**And the admitted values widen to every violation for the current blob:**

> `lifecycle_state` is a Core 02 Evidence lifecycle value that, with the
> record's current linked blob, violates REQ-02-190: `quarantined` over a blob
> in any `upload_state` other than `quarantined`, or `available` or `released`
> over no blob or over a blob in any `upload_state` other than `available`.

**Projection on adoption:** `violatesCustodyBridge` follows the widened
values, and a follow-on moves the two seeds to the function.

## C-6a. Network Flow 11.0.1: `target_table_schema_id` names the mapping target

Adopted 2026-12-04 ("All four"). The member names the
approved-mapping target. NF-REQ-042 digests it into `mapping_fingerprint_v2`
(`UTF8(target_table_schema_id)`), which tables persist and incident bundles
export, so the wire value `cartulary.network_flow_table.v2` is state:
changing it would change every stored fingerprint. The three text rows
(the approved-mapping table and the two member tables, at lines 1497, 1721
and 1737 of the Network Flow document) read `cartulary.network_flow_table.v3`.

**Patch 11.0.1:** the three rows read `cartulary.network_flow_table.v2`, and
the version history gains "11.0.1: `target_table_schema_id` restated as the
persisted mapping target identifier". No code, contract or fixture change.
On adoption, check whether Core 00 §4.2 or the Extensions pin states the
patch version; C-4 and C-5 name the major only.

## Open questions

Answered 2026-12-04 with the adoption: each question takes its
recommendation. Q-3 stays open for W-15 to investigate.

- **Q-1. Incident bundles across the major.** A major 11 destination rejects
  Network Flow members exported at major 10. Recommendation: accept it, as
  the current rules require and as major 10 did for major 9; no predecessor
  reader is added. The alternative, keying bundle compatibility to the content
  schema and state version instead of the public major, is an Extensions and
  Core 04 change outside this effort.
- **Q-2. The Network Flow pairs of C-2.** NF-REQ-182 and NF-REQ-224 were
  verified by AC-544, but the Network Flow document carries no requirement
  trailers: NF-REQ-179 makes Table 23-A a behavior list, not an accounting
  surface. Recommendation: retire the two pairs with this record. The
  alternative is a trailer convention for the whole Network Flow document.
  Answered: retired. C-2's table keeps them as the record.
- **Q-3. `target_table_schema_id`.** The document requires
  `cartulary.network_flow_table.v3` in three rows; the wire constant is
  `cartulary.network_flow_table.v2`, and the table object schema is
  `cartulary.network_flow.table.v3`. Recommendation: W-15 first establishes
  what the member identifies, then the owner chooses whether the text or the
  wire changes. Neither changes in this adoption.
- **Q-4. Scope of C-6.** Recommendation: adopt it with C-3, so 11.0.0 states
  the identifiers the implementation serves.
