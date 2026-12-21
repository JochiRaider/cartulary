# Cartulary Repository Procedure

## Authority and editing safeguards

- Adopted subsystem NLSpecs and normative Core sections govern behavior under [Core 00 precedence](docs/spec/00_document_set_status_and_precedence.md). Typed contracts are downstream projections; tests and routing do not define requirements or prove specification completeness. Repair conflicting projections or implementation within the authorized scope; humans review projection fidelity.
- Tests, generators, runtime metadata, conformance, and release evidence must not read, stat, hash, or otherwise depend on Cartulary specification/adoption prose, `docs/`, or README. Offline source producers may acquire and parse explicitly pinned upstream Markdown datasets under an immutable source profile. Product tests consume canonical artifacts and machine-readable expectations, never upstream Markdown documents or live websites.
- Documentation tooling under `tools/docs/` may read and regenerate `docs/`; it runs only from documentation Make targets, and no test, generator, runtime metadata, conformance or release evidence may run it or read its output.
- Do not hand-edit paths covered by `generated_roots` or `generated_files` in the [generated-artifact policy](tools/generated_artifact_policy.json), outputs declared by the [execution topology](tools/execution_topology_manifest.json), or tool-managed dependencies such as `go.sum` and `pnpm-lock.yaml`. Update authored inputs and regenerate through Make.

## Load guidance when relevant

Before planning or editing a subtree, read its applicable nested `AGENTS.md` files. Load additional instruction chains when crossing directories; avoid unrelated guidance.

- Backend work in `cmd`, `db`, or `internal`: [backend instructions](internal/AGENTS.md).
- Harness or verification-routing development anywhere, including `internal/testutil` and `contracts/verification`: [tooling instructions](tools/AGENTS.md).
- Test selection, execution, observation, or diagnosis: [test-operations skill](.agents/skills/cartulary-test-ops/SKILL.md). Ordinary test execution does not require tooling-development guidance.
- Domain changes: relevant vocabulary and owner sections in [domain](docs/domain.md). Presentation changes: relevant [design](docs/design.md) sections.
- Use the [UI/UX refactor skill](.agents/skills/cartulary-ui-ux-refactor/SKILL.md) for design critique, UX planning, and interface refactors. Use the [UI-review skill](.agents/skills/cartulary-ui-review/SKILL.md) for rendered UI inspection.
- Browser visual golden changes: [maintenance guide](docs/guides/cartulary_visual_golden_maintenance.md).

## Workflow by task

- Review-only work does not authorize mutations.
- Documentation-only changes, wherever located, use `make lint-markdown`; skip `format`, generation, `agent-finalize`, and product verification. Do not change product checks, generated artifacts, conformance, or release evidence for documentation maintenance.
- Implementation work, including mixed code/documentation tasks, defaults to the smallest tests and checks covering the changed behavior and directly affected dependencies. Use `make task-guide OWNER=<owner-id>` to discover exact rows, and inspect what a selection executes before choosing a broad bundle. Stop when the relevant targeted checks pass. Broader commands suggested by discovery are options, not required follow-up work.
- Run broader checks only when the actual changes introduce a concrete risk that targeted checks cannot cover, or the user requests broader acceptance. State that reason before launching them. Investigate failures before rerunning; after a repair, recheck the affected behavior without automatically repeating a full suite.
- Generation and `make agent-finalize` are conditional maintenance. Regenerate when changed authored inputs affect generated outputs; use `agent-finalize` only when the change requires its refresh/validation actions or the user requests retained-run maintenance. Review any resulting changes before selecting affected checks. Reuse compatible completed validation instead of repeating it. Follow the test-operations skill for retained-run maintenance.

Use public Make targets from the repository root for managed development, build, dependency, generation, validation, and maintenance workflows. File inspection and ordinary Git operations are outside this requirement. Direct tool/script invocations are not canonical verification. Discover commands with `make help` / `make help ALL=1`; read versions from the [pin registry](tools/toolchain_pins.json).

## Completion reporting

Report substantive changes, verification commands/results, and skipped required checks with reasons. For failures, include the target, summary artifact or run root, and relationship to the change.
