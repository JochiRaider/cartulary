# Report format

Use only fields relevant to the task. Do not generate a tracker or empty template.
Unknown, zero, passed and not applicable are different facts.

For an ordinary successful targeted run, report the command, selected behavior,
result and relevant limitations, then stop. Broader suites outside the required
scope are not missing verification. Use the detailed fields below when failures,
ongoing execution or a requested acceptance audit need them.

## Cache and execution claims

When freshness, reuse or cost matters, report the effective cache mode and
distinguish full hits, partial replay, fresh execution, bypasses and work
skipped or cancelled before launch. Keep unit, item, row and test counts
separate. A bypass means the harness skipped reuse. Confirm execution from
the unit and row evidence. Report unknown quantities as unknown.

For example, “The selected checks passed in normal mode. The Vitest unit
reported a miss. It ran one file and replayed three.” For a replayed browser
group, identify the replay without claiming a new browser session. See
[result analysis](result-analysis.md#what-executed-and-what-replayed) for
the evidence needed to support these statements.

Label planned invalidations and estimated work separately from actual results
and elapsed time. Identify both run roots and any omitted or incomparable work
when explaining a change in execution. Keep diagnostic reproductions, probes
and stress results separate from verification.

## Live and terminal reports

For a live update, identify the exact root/run/target and selection, native-session
observation, snapshot revision and progress cursor, known work-unit activity,
explicit waits, observed failures, and finalization state. Name limitations such
as absent capability, paused publication or truncated lists. Do not infer an ETA
or process death from unchanged publication.

Include the following details as applicable in a terminal report.

- Exact command, run root, selected scope and relevant source identity.
- Owning summary and reported outcome, plus the outer exit or signal.
  Say when the outer exit was unobserved.
- Normalized failure class/reason/code when available, separately from observer
  outcomes and the agent's causal hypothesis.
- Evidence inspected or audited, missing or incompatible facts, replayed or
  unexecuted work, and the same-run cleanup result.
- Relationship to the change, the smallest supported next action, and any
  required verification not performed with its reason.
- For a multi-command acceptance portfolio, which obligations each invocation
  adds, why any overlap is necessary, and whether the union closes the requested
  scope on compatible source. Keep earlier-source results identified separately.
- For browser preparation failure, the consuming cohort/allocation and observed
  phase, cases not launched, quarantine and cleanup outcome. Do not report a
  reset attempt for fresh initialization or count preparation as a product test.

Report planning success as compilation, retained-run validity as evidence
admission, and complete-owner acceptance only for a passing audit of the required
compatible union. A child projection's presence alone establishes none of the
latter claims. Correct historical diagnostic mistakes without rewriting outcomes.

State "summary reports pass" when that is all that is established. Claim complete
invocation success only after the owning command finishes and the required
evidence and cleanup obligations are satisfied.

Write a durable handoff only when requested or required by the parent task.
Store it outside canonical evidence. Include a still-running session's native
handle and last observation time, exact locator, unresolved questions and next
supported command. Do not imply continued monitoring after the active task ends.
