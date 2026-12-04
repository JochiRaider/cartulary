# Closure follow-on companion drafts

Status: drafts of 2026-12-04. C-1 was adopted on 2026-12-04 with the
answer "Yes" and is applied; C-2 is not adopted, except its Testing Harness
pair, which C-1 carries. They amend subsystem NLSpecs for the closure
follow-on remediation in
`closure-follow-on-remediation-tracker.md`. Under that tracker's section 2, a
subsystem companion is drafted here, not in the adopted document, and each
unit is adopted on its own by the maintainer. Phase 3 adds the Network Flow,
Extensions and Testing Harness units for decisions D-8 and D-9.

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
