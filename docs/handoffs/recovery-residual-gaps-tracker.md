# Recovery Iteration 8 residual gaps: remediation plan

Status: complete, 2026-12-11 (§10). The maintainer adopted RG-1, RG-2 and
RG-3 as drafted ("Adopt all three"), and RG-4 as drafted. G1 to G4, and the
two follow-ups the maintainer added during Phase 4 (object-store
initialization's reason and the harness diagnostics), are implemented. On the
final tree `beyond-check`, `make check` and `make release-check` pass. Nothing
is committed.
Specification changes in it are proposals: under
[Core 00 precedence](../spec/00_document_set_status_and_precedence.md) an
adopted sentence changes only when the maintainer adopts the unit that changes
it.

Scope: the four gaps left open when Recovery Iteration 8 closed (tracker
[§10](recovery-module-refactor-tracker.md), rows "2026-12-11, package smoke
migration reason" and "2026-12-11, side findings fixed"). The plan is end to
end: specification proposals, implementation, tests, documentation,
validation and handoff.

## 1. Summary

| ID | Gap | Root cause | Remediation in one line | Areas |
| --- | --- | --- | --- | --- |
| G1 | `internal/app/referenceassembly/operator_admission.go` builds its own generated coordinator and resolves the deployment itself | Two operator-side copies of "resolve the deployment the server would build" | Call `jobassembly.ResolveGeneratedDeployment`, and narrow the `extensions` import allowlist so the copy cannot return | Implementation, boundary manifest, tests |
| G2 | The evidence reader guard refuses any path whose absolute form has a segment named `docs` or `readme*`, or ending in `.md` | A second, lexical documentation rule applied to absolute paths, beside the policy-owned rule applied to repository-relative paths | One documentation classifier, owned by the executable-input policy, applied only to root-relative paths; `tools/docs` declared as a documentation-maintenance root | Specification (Testing Harness NLSpec), implementation, policy schema, tests |
| G3 | When the package stops at a migration step, the migrate command's other failure outputs are not kept | The migrate command has no single failure-output contract, and the package result line has no field for a reason, so evidence infers one from line order | A one-line closed failure contract for the migrate command, and a package operation result v2 that carries a closed `reason` | Specification (Core 04), implementation, schema, tests, deployment README |
| G4 | `package.sh restore-bundle` runs its migration while its gate still reads `dependencies` | Gates are assigned imperatively, so a step can run without naming its own gate | Every step runs through one gate helper, with a closed gate vocabulary per operation, checked by a table-driven test | Implementation, schema, tests, deployment README |

G3 and G4 share one fix: the package operation result contract. They are
planned as one workstream.

## 2. Principles applied

- One owner per rule. Each classification or vocabulary has one machine source
  that every consumer reads. A second copy is the defect, even when it is
  correct today.
- A contract replaces an inference. Evidence should read a closed field the
  producer writes, not reconstruct meaning from line order or free text.
- Versions move; nothing is emitted twice. Cartulary is pre-production, so a
  contract whose shape changes takes a new schema identifier, and the old one
  is retired in the same change. No dual emission, alias or compatibility
  reader is carried.
- Remove the workarounds a fix makes unnecessary. This plan retires three:
  - the SeaweedFS gate's `outsideReleaseSource` (RB-038);
  - the qualification tool's "reason token before a migration-gate result"
    heuristic;
  - the absolute-path guard in `tools/harness/contract/artifact-reader.mjs`.

## 3. Gap analysis

### G1. Operator import resolves its deployment by hand

**Facts.**
- `ResolveOperatorImport` calls `extensions.NewGeneratedCoordinator()`, then
  `jobassembly.ResolveDeployment(coordinator, claims, nil)`.
- `jobassembly.ResolveGeneratedDeployment` does exactly those two steps. It was
  added in WS-67 for the operator's Recovery telemetry
  (`internal/app/recoveryassembly/telemetry.go`), which is its only caller.
  Both the function and that caller are uncommitted.
- `tools/backend_module_boundaries.json` rule
  `extensions-facade-composition-import` allows
  `operator_admission.go` to import `internal/modules/extensions` for this one
  call.

**Remediation.**
1. In `ResolveOperatorImport`, replace the two calls with
   `jobassembly.ResolveGeneratedDeployment(requestedClaims)` and drop the
   `extensions` import.
2. Remove `internal/app/referenceassembly/operator_admission.go` from the rule's
   `allowed_importers`. A direct coordinator in that file then fails the
   backend-boundary lint.
3. State in the `jobassembly` package documentation that every operator-side
   process resolves its deployment through `ResolveGeneratedDeployment`.
   Only the server, which passes harness contributions, calls
   `ResolveDeployment` directly.

**Areas:** implementation and boundary manifest; the tests are existing rows.
No specification change: no adopted sentence names how the operator composes
its deployment.

**Rationale.** The server and operator must admit Jobs from the same catalog.
The `Deployment` type's documentation states this. Two hand-written operator
paths can diverge the next time resolution gains a step, for example a claim
validation, a coordinator option or a cache. One path, enforced by the import
allowlist, makes divergence a lint failure instead of a latent defect.

**Long-term benefit.**
- Every operator command resolves claims one way.
- The `extensions` import surface shrinks by one file.
- A future change to resolution lands once.

**Compatibility and migration.**
- Behavior is unchanged.
- Errors gain the wrapper `load extension coordinator: …`.
  `operator_reference_pack.go` must be checked to confirm it classifies by
  `errors.Is` or `errors.As`, not by message text.
- No data, contract or output change.

**Risk of leaving it.** Low today, rising over time:
- The two operator paths can drift silently.
- The allowlist stays wider than the design needs, so the next operator
  command is likely to copy the pattern.

**Validation.**
- `operator_admission.go` imports neither `internal/modules/extensions` nor
  calls `NewGeneratedCoordinator`.
- The allowlist entry is gone.
- `make lint CHECK=backend-boundary` passes.
- Mutation: restoring the direct coordinator call fails the boundary lint.
- The operator Reference Pack import rows (`make test-slice OWNER=app.operator`,
  selecting the reference rows) and the `referenceassembly` rows pass.

### G2. The evidence reader judges absolute paths

**Facts.**
- `assertMachineEvidencePath(file)` resolves the path to absolute and refuses
  it if any segment matches `docs` or `readme*` (case-insensitive), or ends in
  `.md` or `.markdown`.
- It runs inside every retained-artifact read
  (`readRetainedArtifactBytes`, `readRetainedTextBytes`,
  `assertRetainedArtifactFile`). It also runs directly in:
  - `evidence-accounting/canonical-unit-events.mjs`;
  - `finalization/agent-finalize-retained-run.mjs`;
  - `readExecutableRepositoryJSON`.

  Its callers span about 25 harness modules, including the browser
  finalizers and `explain-run`.
- Separately, `isDocumentationOnlyPath(relative, restrictedRoots)` in
  `tools/harness/test-catalog/restricted-input-boundary.mjs` applies the
  policy in `tools/executable_input_policy.json`
  (`cartulary.executable_input_policy.v1`, TH-HARNESS-REQ-606/607). It treats
  as documentation:
  - top-level restricted roots (`docs`);
  - Markdown and README files at any depth.
- The two rules disagree. The reader refuses a `docs` segment at any depth,
  including the checkout's and run root's own ancestors; the policy refuses
  only the top-level root.
- The policy's `documentation_only_sources` lists two files under `tools/docs`,
  but the tree has eight. The other six are classified by neither rule's
  intent: they pass the policy but fail the reader.
- RB-038 was this disagreement. The SeaweedFS gate listed `tools/docs/*.mjs`
  through the policy, then failed reading them through the reader. The fix
  added a third copy, `outsideReleaseSource`, which runs the reader's rule
  over repository-relative paths.

**Remediation.**
1. **Policy v2** (`cartulary.executable_input_policy.v2`), replacing v1 with no
   reader of v1 kept:
   - `restricted_roots`, as now;
   - `documentation_maintenance_roots`, replacing `documentation_only_sources`:
     repository-relative directories or files whose whole subtree is
     documentation tooling. Entries are `tools/docs` and
     `biome.markdown.json`;
   - `machine_evidence_roots`, as now;
   - the documentation file types (Markdown, README) stated in the schema's
     description and applied by the classifier, not listed per file.
2. **One classifier module** in the harness contract layer,
   `classifyRepositoryPath(relative)`. It returns `restricted`,
   `documentation_maintenance`, `documentation_file` or `admitted` from the
   policy alone. The following all import it:
   - `isDocumentationOnlyPath`;
   - `executableInputPathspec`;
   - `validateExecutableInputPolicy`;
   - the SeaweedFS gate lister and readers;
   - the license-input lister (`tools/release-evidence/license-inputs.mjs`);
   - repository readers.

   `outsideReleaseSource` is deleted, and so is the license-input lister's own
   `.mdown`/`.mkd` rule: the classifier owns the one Markdown extension set
   (found on 2026-12-11, §10).
3. **Root-relative evaluation only.**
   - The retained-artifact reader keeps its `(root, relative)` signature and
     applies only the documentation-file-type rule to `relative`. A run root
     is harness-owned machine evidence; its location is the caller's choice,
     not repository naming.
   - `assertMachineEvidencePath(absolute)` is removed. The direct callers pass
     `(root, relative)`.
   - `agent-finalize-retained-run.mjs` resolves its override against the
     repository root and classifies the relative remainder.
4. **The boundary validator** checks that every tracked file under a
   documentation-maintenance root is excluded from executable scans. Every
   other tracked file must pass the restricted-reference scan. A new tooling
   file under `tools/docs` is then classified without a policy edit.

**Areas:**
- *Specification:* a proposed block in the Testing Harness NLSpec amending
  TH-HARNESS-REQ-606 (policy v2 and its members) and REQ-607 (classification
  applies to repository-relative paths; ancestors of a root are never
  classified).
- *Implementation:* the classifier, the reader, the policy validator and the
  SeaweedFS gate.
- *Schema:* `tools/schemas/cartulary.executable_input_policy.v2.schema.json`,
  with the attachment updated and v1 retired.
- *Tests:* boundary and reader tests.

**Rationale.** The policy is the adopted owner of what documentation is
(REQ-606). A second lexical rule on absolute paths is the defect: it is wider
than the policy, and it depends on where the checkout or run root sits on the
host. Classifying root-relative paths from one owner makes the decision a
function of repository content alone. That is what the boundary is meant to
protect.

**Long-term benefit.**
- One answer to "is this documentation?" across discovery, scanning, release
  evidence and retained reads. RB-038-class disagreements cannot recur.
- Checkouts and result roots can live anywhere.
- New documentation tooling is classified by location, not by editing a file
  list.

**Compatibility and migration.**
- The policy file moves from v1 to v2 in one change: schema, attachment,
  generated validator through `make generate`, and every reader.
- The reader's public functions keep their signatures. The two direct callers
  of `assertMachineEvidencePath` change.
- The change re-keys many units. About 48 `check` units and 740 rows read
  `artifact-reader.mjs`, and the restricted-input module is in most catalog
  keys.
- No product behavior, data or release artifact changes.

**Risk of leaving it.**
- A checkout or results directory under any folder named `docs` or `Docs`,
  `README…`, or `*.md` fails every evidence read with "documentation is not an
  executable evidence input". That blocks `check`, `release-check` and browser
  finalization on such hosts, with a misleading message.
- The two rules keep drifting. RB-038 cost a failed `release-check` and a
  week-old gate defect.

**Validation.**
- A fixed path corpus is classified identically by the classifier, the
  pathspec, the boundary scan and the SeaweedFS lister:
  - `docs/x.json` and `docs` are restricted;
  - `tools/docs/spec-trace/run.mjs` is documentation maintenance;
  - `web/README.md` and `a/b.markdown` are documentation files;
  - `contracts/x.json` and `tools/x.mjs` are admitted.
- Retained reads succeed with the run root under ancestors named `docs`,
  `README` and `notes.md`, using neutral synthetic names per TH-HARNESS-REQ-608.
- A retained `x.md` is still refused.
- The policy validator rejects a v1 file, an unsorted root and an entry that
  does not exist.
- Mutations, each failing a registered test:
  - classify the absolute path again;
  - drop `tools/docs` from the policy;
  - restore `outsideReleaseSource`.
- Commands that pass:
  - `make source-check CHECK=schema` and `CHECK=generated`;
  - `make lint CHECK=scripts`;
  - `make harness-contract SUITE=regression`;
  - `make seaweedfs-release-gate`;
  - the restricted-input boundary rows.

  One `make check` runs because of the reach above.

### G3. Migration failures at a package step are not fully diagnosable

**Facts.**
- `cmd/migrate` (`internal/app/migrate/migrate.go`) writes one of five
  failure forms to stderr:
  - a closed PostgreSQL reason (Core 04 resolver precedence, items 1 to 12);
  - a closed migration reason (`internal/modules/database_migrations/failures.go`,
    partly named in Core 01);
  - the `cartulary.migration_remediation_report.v1` JSON (Core 01);
  - `migration_operation_failed`;
  - two English sentences, for `cryptography.ErrExecutionPolicy` and
    `database_migrations.ErrIncompatibleCryptoState`.

  Usage errors print `usage: migrate up`.
- `deploy/mvp/scripts/package.sh` runs migrate in two places: `start` (gate
  `migration`) and `restore-bundle` (gate `dependencies`, see G4).
  `package-verification.sh` runs `restore-verify-migrate up` inside due
  verification. Each sends stdout to `/dev/null`; stderr passes to the caller.
- The package writes one result line,
  `cartulary.package_operation_result.v1`, with `operation`, `gate`, exit codes,
  `restart` and `cleanup`. It has no schema, no specification text and no
  reason field. Consumers:
  - a regular expression in `tools/release-evidence/package-qualification.mjs`;
  - assertions in `tools/release-evidence/tests/test-package-operation.mjs`.
- On 2026-12-11 the qualification tool started keeping a migrate reason by
  inference: a lowercase underscore token on the line before a migration-gate
  result. That inference keeps codes only, misses the sentences, the
  remediation report and the usage line, and depends on line order.

**Remediation.**
1. **Migrate failure contract** (proposed Core 04 block, beside the resolver
   precedence). On failure `cmd/migrate` writes exactly one line to stderr
   and nothing else:
   - the remediation report v1 JSON, when the failure is a lineage failure
     (its `reason_code` is `historical_migration_lineage`); or
   - one reason code from a closed vocabulary.

   The vocabulary is the union of:
   - Core 04 resolver reasons;
   - the migration reasons, all listed in the block;
   - `migration_operation_failed`;
   - three new codes, proposed:
     - `cryptographic_execution_rejected`, for the execution policy;
     - `cryptographic_state_incompatible`, for incompatible retained state;
     - `migrate_invocation_invalid`, for any invocation other than
       `migrate up`.

   Exit families stay as Core 04 requires.
2. **Package operation result v2** (`cartulary.package_operation_result.v2`;
   proposed block in Core 04's deployment section; JSON schema under
   `contracts/`). Members:
   - `operation`, from a closed operation set;
   - `gate`, from the closed gate set for that operation (G4);
   - `reason`: the failing step's closed reason, or `null`. The package
     derives it only from the step's one-line failure output. The value
     must match the vocabulary's lexical form, or for a remediation report
     its `reason_code`; anything else becomes `unclassified`. No other child
     output is copied.
   - the exit codes, `restart` and `cleanup`, as now.

   v1 is retired; nothing emits both.
3. **Consumers.**
   - `package-qualification.mjs` retains the v2 line by validating it against
     the schema, not by a regular expression.
   - The 2026-12-11 inference (`migrationGateResult`, `closedReason`) is
     deleted. The reason is now in the line the tool already retains.
4. **Every step that can run migrate reports its reason:**
   - `start`;
   - `restore-bundle`;
   - due verification's `restore-verify-migrate`.

   `object-store-init` and the operator's Recovery commands can join later
   through the same field, because the reason is per step, not per migrate.
5. **Documentation.** `deploy/mvp/README.md` currently says "Failed startup
   reports its gate and cleanup outcome". It now describes the v2 line, its
   gates and its reason, and states that the line never carries secrets.

**Areas:**
- *Specification:* Core 04 (migrate failure contract; package operation
  result v2).
- *Implementation:* `internal/app/migrate`, `deploy/mvp/scripts`,
  `tools/release-evidence`.
- *Schema:* the package result schema.
- *Tests and documentation:* the deployment README.

**Rationale.**
- The fault is a missing contract, not a missing regular expression. Once
  the migrate command and the package each emit one closed, schema-checked
  line, operators and evidence read the same reason without inference.
- Sentences become codes. Free text was the only migrate output that was
  neither closed nor redaction-reviewed.
- Putting the reason in the package's own line gives operators and evidence
  the same fact. An operator running `package.sh start` by hand then sees why
  the migration step failed, not only that it did.

**Long-term benefit.**
- Every package failure is diagnosable from one line, without private logs.
- New steps and new reason producers join through a field, not a new parser.
- Operators can automate on a schema, not on stderr text.

**Compatibility and migration.**
- The migrate command's two sentences and usage line become codes. Only
  `package.sh` and tests consume them; `make dev` runs `migrate up` and shows
  its output to the developer, who sees a code instead of a sentence.
- The package result moves from v1 to v2. Consumers are the qualification
  tool, the package-operation test and any operator automation. Being
  pre-production, no v1 compatibility is kept.
- Release smokes rebuild the package, because `package.sh` is in the payload.
- No data, DDL or backup effect.

**Risk of leaving it.**
- A repeat of the 2026-12-11 package smoke failure for a cryptographic or
  lineage reason would again be undiagnosable.
- Evidence keeps depending on stderr line order.
- Operators keep parsing an unspecified line.

**Validation.**
- A table-driven migrate test covers every failure path:
  - each Core 04 resolver reason, each migration reason, the lineage report,
    both cryptographic failures, an invalid invocation and an unclassified
    error;
  - each yields exactly one stderr line, from the closed vocabulary or the
    report;
  - the unclassified error yields `migration_operation_failed`.
- The package-operation stub test injects each migrate failure form, plus a
  secret-looking line and a multi-line output, at `start`, `restore-bundle`
  and due verification. It asserts:
  - the v2 line validates against the schema;
  - the reason is the code, `historical_migration_lineage`, or
    `unclassified` respectively;
  - nothing else is copied.
- `package-qualification` retains the v2 line, and rejects a v2 line carrying
  an unknown member or a non-closed reason.
- Mutations, each failing a test:
  - restore a sentence for one cryptographic failure;
  - copy raw stderr into `reason`;
  - restore the line-order inference.
- Real package: the certificate-swap mutation used on 2026-12-11
  (`20261211T131721Z-p2459`) produces a v2 line with
  `"gate":"migration","reason":"postgres_admission_failed"` in `failure.json`,
  and the retained-secret scan passes.

### G4. Package steps run under another step's gate

**Facts.**
- In `restore-bundle`:
  - the conditional `migrate up` runs while `gate=dependencies`;
  - the Recovery `restore bundle` command runs while
    `gate=object_initialization`.
- `backup-create`, `backup-export` and `restore-verify-due` never leave
  `gate=admitted`.
- Due verification's own migrate has no gate of its own.
- Gate names appear only as shell assignments. One test asserts one gate
  (`object_initialization`).

**Remediation.**
1. **One helper** in `package-common.sh`: `package_step <gate> <command…>`. It
   sets the gate, runs the command, and records the step's reason for G3.
   Every child command of every operation runs through it. A bare child
   command at operation level is a lint finding: a ShellCheck-compatible
   grep rule in the package-operation test, or a small static check over the
   scripts.
2. **A closed gate set per operation**, in the v2 schema. A gate names the
   step that was running when the operation ended, and every operation's
   first gate is `admitted`, which covers argument, configuration, lock and
   preflight admission:
   - `start`: `admitted`, `quiesce`, `dependencies`, `migration`,
     `object_initialization`, `private_bootstrap`, `backup_freshness`,
     `verification_target`, `verification_object_initialization`,
     `verification`, `serving`, `public_readiness`, `complete`;
   - `restore-bundle`: `admitted`, `dependencies`, `target_inspection`,
     `migration`, `object_initialization`, `restore`, `complete`;
   - `backup-create`: `admitted`, `quiesce`, `capture`, `complete`;
   - `backup-export`: `admitted`, `export`, `complete`;
   - `restore-verify-due`: `admitted`, `verification_target`,
     `verification_object_initialization`, `verification`, `complete`;
   - `stop`: `admitted`, `quiesce`, `complete`.

   Due verification's three steps (`package_verify`) carry their own gates in
   both operations that run them, so its migration is reported as
   `verification_target` with the migrate reason. They replace today's single
   `due_verification` gate. Restarting a stopped container is a cleanup
   outcome (`restart`), not a gate.
3. **`restore-bundle` specifically:**
   - the `initialized` probe runs under `target_inspection`;
   - the conditional migrate runs under `migration`;
   - the Recovery command runs under `restore`.

**Areas:** implementation (`deploy/mvp/scripts`), schema (shared with G3),
tests, deployment README. The gate vocabulary is specified in the same
Core 04 unit as G3's package side (RG-3).

**Rationale.**
- The README promises that a failed gate "identifies the failed operation".
- Imperative assignments make that promise depend on each author remembering
  a line. A helper makes the gate part of running the step, and a closed set
  per operation makes an unknown or stale gate a schema failure.

**Long-term benefit.**
- Correct failure attribution for every operation, enforced.
- A new step cannot ship without a gate.
- Operators and evidence get the same step vocabulary.

**Compatibility and migration.**
- Lands with the v2 result line (G3).
- Gate values change for `restore-bundle`, `backup-create`, `backup-export`
  and `restore-verify-due`, which today report `admitted`, `dependencies` or
  `object_initialization` for steps that are none of those.
- No data effect.

**Risk of leaving it.**
- A restore that fails while applying migrations is reported as a dependency
  failure.
- A failed Recovery restore is reported as object initialization.
- Operators and evidence chase the wrong component, during a restore, when
  time matters most.

**Validation.**
- A table-driven stub test injects a failure at every step of every
  operation. For each case it asserts that the v2 line names that step's
  gate and nothing later ran.
- The `restore-bundle` cases cover an uninitialized target (migrate runs
  under `migration`) and an initialized one (migrate does not run).
- Mutation: removing one `package_step` wrapper, or one gate from the schema,
  fails the test.
- The operational recovery smoke passes in `release-check`.

## 4. Workstreams

| WS | Content | Depends on | Files (main) |
| --- | --- | --- | --- |
| WS-R1 | Specification proposals: Testing Harness NLSpec block (policy v2, root-relative classification); Core 04 block (migrate failure contract, package result v2, gate sets) | none | `docs/testing-harness-nlspec.md`, `docs/spec/04_security_deployment_and_conformance.md`, Core 00 records on adoption |
| WS-R2 | G1: operator deployment resolution | none | `internal/app/referenceassembly/operator_admission.go`, `tools/backend_module_boundaries.json`, `internal/app/jobassembly/deployment.go` (documentation only) |
| WS-R3 | G2: one documentation classifier, policy v2, root-relative reads | WS-R1 adoption of the harness block | `tools/executable_input_policy.json`, `tools/schemas/…executable_input_policy.v2…`, `tools/harness/contract/artifact-reader.mjs`, `tools/harness/test-catalog/restricted-input-boundary.mjs`, `tools/release-evidence/seaweedfs-release-evidence.mjs`, two direct callers |
| WS-R4 | G3, migrate side: one-line closed failure output | WS-R1 adoption of the Core 04 block | `internal/app/migrate/migrate.go`, its tests |
| WS-R5 | G3 and G4, package side: `package_step`, gate sets, result v2, schema, qualification retention, README | WS-R4 (reason vocabulary); WS-R1 | `deploy/mvp/scripts/*`, `contracts/…package_operation_result.v2…`, `tools/release-evidence/package-qualification.mjs`, their tests, `deploy/mvp/README.md` |
| WS-R6 | Validation and handoff | WS-R2 to WS-R5 | tracker, Core 00 records |

WS-R2 is independent and can start at once, alongside WS-R1. WS-R3 and WS-R4
touch disjoint files and can run in parallel after adoption. WS-R5 needs
WS-R4's vocabulary.

## 5. Phases

### Phase 0: baseline (no edits)

- Check for other sessions' harness runs on the host and for their uncommitted
  work in the touched files. The main checkout holds about 520 uncommitted
  entries from several sessions.
- Record the current behavior each gap describes as the "before" evidence:
  - the reader refusing a run root under `docs`, using a scratch copy;
  - `restore-bundle`'s gate on a stubbed migrate failure;
  - the migrate command's sentences.

**Exit:** before-evidence recorded; touched files confirmed free of other
sessions' edits.

**Risk:** overlapping edits. Mitigation: the files are listed per workstream
above; hold a file another session is editing.

### Phase 1: specification proposals (WS-R1) and G1 (WS-R2)

- Draft the proposals in this tracker (§9) as independently adoptable units.
  Nothing enters a specification until the maintainer adopts a unit; then the
  unit is applied in place and recorded in Core 00. Each unit states:
  - the vocabulary;
  - the per-operation gate sets;
  - the reason derivation rule;
  - the redaction guarantee;
  - the retirement of v1.
- Ask the maintainer one question per unit, offering the recommended form
  plus one realistic alternative:
  - RG-1 (G2): listing every `tools/docs` file under v1, instead of a v2
    root;
  - RG-2 (G3, migrate side): a JSON envelope for the migrate command,
    instead of one line;
  - RG-3 (G3, package side, and G4): fixing only the gates under v1,
    without a reason.
- In parallel, implement WS-R2 and prove it: the boundary lint, the mutation,
  and the operator and `referenceassembly` rows.

**Exit:**
- RG-1, RG-2 and RG-3 each adopted, or a recorded alternative chosen.
- WS-R2 merged into the working tree with its proofs recorded in a tracker
  row.

**Risks:**
- Adoption delay blocks WS-R3 to WS-R5. Mitigation: WS-R2 does not wait.
- A maintainer choice of the alternative changes only WS-R3's or WS-R4's
  shape, not the sequence.

### Phase 2: G2 (WS-R3) and the migrate contract (WS-R4), in parallel

- WS-R3, in this order:
  1. schema v2;
  2. the policy file;
  3. the classifier;
  4. the reader's root-relative check;
  5. the two direct callers;
  6. the SeaweedFS gate (delete `outsideReleaseSource`);
  7. the validator's subtree rule;
  8. `make generate`;
  9. the corpus test and the mutations.
- WS-R4: the closed vocabulary in `migrate.go`, then the table-driven test and
  the mutations.
- Run nothing while the other workstream's files are mid-edit. Prove each on
  its own rows first. Follow the order "segments before full suites".

**Exit:**
- Each workstream's validation list in §3 passes on targeted rows.
- Mutations fail as intended, with every file restored byte for byte.
- `make source-check CHECK=schema` and `CHECK=generated` pass.

**Risks:**
- G2's reach re-keys hundreds of units, so targeted runs are slow and cold.
- The browser finalizers read through the reader. Include one browser cohort
  row in the segment, because the affected set pulls browser cohorts.

### Phase 3: package contract (WS-R5)

Order:
1. `package_step` and the gate sets;
2. the v2 line and its schema;
3. reason derivation;
4. the qualification retention and deletion of the inference;
5. the README;
6. the stub tests;
7. `make lint CHECK=shell` and `CHECK=scripts`;
8. the real-package mutation on the package smoke row alone:
   `make test-slice OWNER=harness.release ROWS=harness.release.behavior.standup_package`.

**Exit:**
- G3's and G4's validation lists pass.
- The real-package mutation shows the reason in `failure.json`, and the
  retained-secret scan passes.

**Risk:** the package payload changes, so the next release smokes rebuild the
image. That takes about 30 seconds longer, and is expected.

### Phase 4: validation and handoff (WS-R6)

1. Rows reached only by `ci`, by owner, for the touched owners
   (`harness.release`, `harness.generated_artifacts`, the restricted-input
   owner).
2. `make test-slice SUITE=beyond-check`.
3. One `make check`. Needed because G2 reaches about 48 check units.
4. One `make release-check`. Needed because the package payload and the
   release-evidence gate changed. Check host uptime first.
5. The tracker:
   - one §10 row per workstream, with run roots;
   - retire this plan's IDs in §11 or §20.
6. Core 00 adoption records for the two blocks.
7. A final report:
   - changes;
   - each command with its result and run root;
   - skipped checks with reasons;
   - the effects listed in §6.

**Exit:**
- All of the above pass.
- Nothing is committed unless the maintainer asks.

**Risk:** a failure outside these changes, like RB-038. Mitigation: diagnose
before any rerun; never rerun a full suite until the failure passes in
isolation.

## 6. Effects to report at handoff

- Schema identifiers:
  - `cartulary.executable_input_policy.v1` becomes v2;
  - `cartulary.package_operation_result.v1` becomes v2.

  No dual emission.
- The migrate command prints codes where it printed two sentences and a usage
  line. A failed `operator object-store init` prints its reason code alone,
  where it printed a log line (`level=ERROR msg="operator command failed"
  error="object-store init failed: reason_code=…"`); incompatible application
  cryptographic state prints `cryptographic_state_incompatible` where it
  printed the sentence.
- `package.sh` failure lines carry gates that differ from today for
  `restore-bundle`, `backup-create`, `backup-export` and `restore-verify-due`,
  and for `start`'s due verification, whose single gate becomes three. They
  also carry a `reason`.
- Removed:
  - `assertMachineEvidencePath`;
  - `outsideReleaseSource`;
  - the qualification line-order inference;
  - raw-output reason scraping in three package diagnostics;
  - static-analysis source walks over documentation: the backend boundary,
    exact file set and projection SQL checks no longer list or read
    `tools/docs`, README or Markdown files, and naming one is an error;
  - the `extensions` allowlist entry for `operator_admission.go`.
- Fixed on the way: an interrupted package operation (SIGINT or SIGTERM)
  during object initialization, private bootstrap, backup freshness or due
  verification hung its cleanup; it now settles and reports that step.
- No DDL, data, backup or product API change.

## 7. Not carried forward

- The lexical absolute-path guard. Root-relative classification replaces it.
- A per-file list of documentation tooling. A declared root replaces it.
- Inferring a migrate reason from stderr line order. A closed field replaces
  it.
- Free-text migrate failure sentences. Closed codes replace them.
- `package_operation_result.v1`, with no reader kept.

## 8. Decisions needed from the maintainer

The draft text for each decision is in §9 (RG-1 to RG-3).

1. Adopt RG-1, the Testing Harness NLSpec unit (policy v2, root-relative
   classification). Recommended. The alternative keeps v1 and lists every
   `tools/docs` file; that keeps a list to maintain, and the reader still
   needs the root-relative sentence.
2. Adopt RG-2, the Core 04 migrate failure contract. Recommended. The
   alternative is a single JSON envelope from the migrate command; it is
   more extensible, but it re-specifies how the adopted remediation report
   v1 is surfaced.
3. Adopt RG-3, the Core 04 package result v2 with closed gate sets.
   Recommended. It does not depend on RG-2. The alternative fixes only the
   gates under v1 and leaves package failures without a reason.
4. If RG-2 is adopted, confirm its three new reason codes:
   - `cryptographic_execution_rejected`;
   - `cryptographic_state_incompatible`;
   - `migrate_invocation_invalid`.

## 9. Specification drafts

All three units were adopted as drafted on 2026-12-11, on the maintainer's
answer "Adopt all three", and applied in place. The record is the 2026-12-11
"Adopt all three" paragraph of Core 00 §1 and the ledger row "Residual gap
contracts". The Core 04 numbers REQ-04-176, AC-666 and AC-667 were confirmed
free when applied. The text below is kept as the drafting record; the adopted
text is in the specifications.

### RG-1. Executable-input policy v2 and root-relative classification (G2) — adopted 2026-12-11

Owner: Testing Harness NLSpec, §15 (TH-HARNESS-REQ-606, REQ-607), with
consequential edits to TH-HARNESS-REQ-275, the schema attachment table and
TH-HARNESS-AC-067.

On adoption, TH-HARNESS-REQ-606 reads:

> `tools/executable_input_policy.json` validates as
> `cartulary.executable_input_policy.v2`. It declares closed restricted roots,
> documentation-maintenance roots, and machine evidence roots. A
> documentation-maintenance root is a repository-relative directory or file
> whose whole subtree is documentation tooling; it is excluded from executable
> scans and is never executable evidence input. Product, catalog, security,
> release, conformance, and generation commands have no documentation-read
> exception mechanism.
> Verified by: TH-HARNESS-AC-067

On adoption, TH-HARNESS-REQ-607 gains, after "Direct and joined restricted
paths fail the gate.":

> Documentation classification is a function of a repository-relative path
> alone: a restricted root or a path below it, a documentation-maintenance
> root or a path below it, and a Markdown or README file at any depth. One
> classifier, read from the policy, serves discovery, the boundary scan,
> release evidence and repository reads. A retained-artifact reader classifies
> only the path relative to its run root, by documentation file type. The
> directories that contain a checkout or a run root are never classified.

On adoption, consequential edits:

- TH-HARNESS-REQ-275 and the schema attachment table row name
  `cartulary.executable_input_policy.v2` and
  `tools/schemas/cartulary.executable_input_policy.v2.schema.json`. v1 is
  retired under TH-HARNESS-AC-070, with no reader kept.
- TH-HARNESS-AC-067's fixture cell adds "a checkout and a run root below
  directories named like documentation"; its failure cell adds "or a machine
  evidence read is refused because of a directory that contains its root".

Questions for the maintainer:

- Adopt RG-1 as drafted (recommended).
- Alternative: keep v1 and list every file under `tools/docs` in
  `documentation_only_sources`. That needs no specification change for the
  policy, but a list that must be edited for each new tooling file. The
  root-relative sentence of REQ-607 is still needed to fix the reader.

### RG-2. The migrate command's failure output (G3, migrate side) — adopted 2026-12-11

Owner: Core 04, a new requirement after REQ-04-153, and a new criterion in
the Core 04 criteria list, claimed by `base`.

On adoption, Core 04 gains:

> **REQ-04-176**
> On failure, `cmd/migrate` writes exactly one line to standard error. Its
> exit statuses do not change, and REQ-04-153 keeps its configuration-failure
> exit families. The line
> is the `cartulary.migration_remediation_report.v1` document when the
> database is not a current-line upgrade source (Core 01 §2.1A), and otherwise
> one reason code from this closed set:
>
> - the resolver reasons of REQ-04-153;
> - the migration reasons `migration_context_invalid`,
>   `migration_source_invalid`, `migration_database_unavailable`,
>   `migration_lock_acquisition_failed`,
>   `schema_extension_prerequisite_invalid`,
>   `schema_migration_history_invalid`, `schema_migration_required`,
>   `schema_version_ahead`, `schema_migration_execution_failed`,
>   `schema_migration_cleanup_failed` and
>   `schema_migration_postcondition_failed`;
> - `cryptographic_execution_rejected`, when the cryptographic execution
>   policy refuses the process;
> - `cryptographic_state_incompatible`, when retained cryptographic state is
>   incompatible under REQ-04-164;
> - `migrate_invocation_invalid`, for any invocation other than `migrate up`;
> - `migration_operation_failed`, for any other failure.
>
> The line carries no cause text, path, DSN, host, credential or SQL.
> Profiles: base
> Verified by: AC-666
>
> - **AC-666**: Migrate failure-output evidence proves, for each resolver
>   reason, each listed migration reason, a database that is not a
>   current-line upgrade source, both cryptographic refusals, an invalid
>   invocation and an unclassified failure, exactly one standard-error line:
>   the remediation report v1 or the listed code, with no cause text, and an
>   unchanged exit status.
>   - Claim: `base`

Implementation note, not specification: the migration reason list mirrors
`internal/modules/database_migrations/failures.go`. On adoption, a test
compares the Go constants with a typed projection of this list, so neither
can drift.

Questions for the maintainer:

- Adopt RG-2 as drafted (recommended).
- Confirm the three new codes: `cryptographic_execution_rejected`,
  `cryptographic_state_incompatible`, `migrate_invocation_invalid`.
- Alternative: one JSON result object from `cmd/migrate` that embeds the
  remediation report. It is more extensible, but it re-specifies how the
  adopted remediation report v1 is surfaced.

### RG-3. Package operation result v2 and gate sets (G3, package side; G4) — adopted 2026-12-11

Owner: Core 04 REQ-04-167, the normative paragraph after AC-602, and a new
criterion claimed by `base`. RG-3 can be adopted without RG-2: until RG-2 is
implemented, the migrate command's two sentences and usage line are reported
as `unclassified`.

On adoption, REQ-04-167 gains a final paragraph, before its profile line:

> Every package operation ends by writing one result line to standard error,
> `cartulary.package_operation_result.v2`. It names the operation; the gate,
> which is the step that was running when the operation ended; that step's
> reason or `null`; the primary and final exit codes; and the restart and
> cleanup outcomes. Every child command runs under the gate of its step, and
> each operation's gates are a closed set: `start` (`admitted`, `quiesce`,
> `dependencies`, `migration`, `object_initialization`, `private_bootstrap`,
> `backup_freshness`, `verification_target`,
> `verification_object_initialization`, `verification`, `serving`,
> `public_readiness`, `complete`); `restore-bundle` (`admitted`,
> `dependencies`, `target_inspection`, `migration`, `object_initialization`,
> `restore`, `complete`); `backup-create` (`admitted`, `quiesce`, `capture`,
> `complete`); `backup-export` (`admitted`, `export`, `complete`);
> `restore-verify-due` (`admitted`, `verification_target`,
> `verification_object_initialization`, `verification`, `complete`); and
> `stop` (`admitted`, `quiesce`, `complete`). A failed step's reason is the
> closed reason its child reports: the code line of `cmd/migrate`
> (REQ-04-176), the `reason_code` of a migration remediation report, or the
> `error.reason_code` of a Recovery operator result (REQ-04-106). Any other
> child output yields `unclassified`, and no other child output is copied.
> The line carries no secret, path, host or configuration value.

On adoption, the paragraph after AC-602 replaces "Failed startup MUST identify
its gate separately from restart and cleanup outcomes and leave serving
stopped;" with:

> A failed operation MUST identify its gate and reason separately from
> restart and cleanup outcomes, and failed startup leaves serving stopped;

On adoption, REQ-04-167's trailer reads `Verified by: AC-602, AC-667`, and
Core 04 gains:

> - **AC-667**: Package result evidence injects a failure at every step of
>   every package operation and proves one schema-valid
>   `cartulary.package_operation_result.v2` line that names that step's gate
>   and the child's closed reason, a remediation report's reason code, or
>   `unclassified` for any other output; that no later step ran; and that no
>   child output beyond the reason reaches the line or retained evidence.
>   - Claim: `base`

Documentation on adoption, not specification: `deploy/mvp/README.md` describes
the v2 line, the gate sets and the reason.

Questions for the maintainer:

- Adopt RG-3 as drafted (recommended).
- Alternative: keep v1 and fix only the gate assignments (G4). That leaves
  package failures without a reason, so G3's evidence gap stays open.

### RG-4. Object-store initialization's failure line (follow-up to RG-2 and RG-3) — adopted 2026-12-11

Owner: Core 01 REQ-01-656 (the command's contract) and Core 04 AC-536 (its
criterion), plus the reason-source sentence of Core 04 REQ-04-167. No new
identifiers.

Why: under the adopted RG-3 text, a failed object-initialization step reads
`unclassified`, because `operator object-store init` reports its typed reason
inside a free-form log line (`level=ERROR msg="operator command failed"
error="object-store init failed: reason_code=…"`). The package also decides
whether to retry by searching that text for `retry_exhausted`.

On adoption, REQ-01-656's second paragraph gains a final sentence:

> On a failure after its arguments are accepted, the command writes exactly
> one standard-error line, the selected reason code, and nothing else;
> incompatible application cryptographic state writes
> `cryptographic_state_incompatible`. Exit statuses are unchanged.

AC-536 gains, before "and emits no endpoint":

> writes exactly one standard-error line, the reason code, for each such
> failure,

REQ-04-167's reason sentence becomes:

> A failed step's reason is the closed reason its child reports: the code
> line of `cmd/migrate` (REQ-04-176) or of `operator object-store init`
> (REQ-01-656), the `reason_code` of a migration remediation report, or the
> `error.reason_code` of a Recovery operator result (REQ-04-106).

Not covered, and unchanged: the flag parser's usage text for invalid
arguments (the package never passes them), and the operator-wide
cryptographic execution refusal, which precedes every operator command and
which the package smoke and the cryptographic-policy assessment expect as a
sentence. A package step that meets either still reads `unclassified`.

Implementation, not specification: the package retries object initialization
only when that line is exactly `retry_exhausted`, and the package smoke's
application-format check expects `cryptographic_state_incompatible` from
`object-store-init`.

## 10. Status

| Date | Phase | Step | Result | Evidence |
| --- | --- | --- | --- | --- |
| 2026-12-11 | 0 | Baseline | Done. No other harness run was active. G1's files carried no other session's edits; `tools/backend_module_boundaries.json` holds Iteration 8 Recovery entries in another region. | G2 reproduced in a scratch directory: the same retained file is read under a plain directory and refused ("documentation is not an executable evidence input") under directories named `docs`, `README` and `notes.md`. G3 and G4 from source: `internal/app/migrate/migrate.go:56` prints the two cryptographic sentences; `deploy/mvp/scripts/package.sh` runs `restore-bundle`'s migrate under `gate=dependencies` and its restore under `gate=object_initialization`. |
| 2026-12-11 | 1 | WS-R2 (G1) | Implemented. `ResolveOperatorImport` calls `jobassembly.ResolveGeneratedDeployment` and no longer imports `internal/modules/extensions`; the rule `extensions-facade-composition-import` no longer allows `internal/app/referenceassembly/operator_admission.go`; the `ResolveGeneratedDeployment` comment states the operator-side rule. | `make lint CHECK=backend-boundary` pass (`20261211T142508Z-p30729`). Mutation restoring the direct coordinator fails it with `owner_port_only_import` on `operator_admission.go` (`20261211T142556Z-p42517`); file restored byte for byte. Affected `check` work for the three files: 185 of 185 units passed (155 cache misses), including `app.operator.integration.reference_pack_retained_admission`, run fresh, whose "profile not claimed" case asserts `ErrImportNotAdmitted` through the new path (`20261211T142651Z-p54376`). |
| 2026-12-11 | 1 | WS-R1 | Drafted RG-1, RG-2 and RG-3 (§9). Awaiting the maintainer. | — |
| 2026-12-11 | 1 | WS-R1 adoption | Adopted as drafted on "Adopt all three". Testing Harness NLSpec: TH-HARNESS-REQ-606, REQ-607, REQ-275, the schema attachment table row and TH-HARNESS-AC-067. Core 04: REQ-04-176 at the end of §12.3.1A (after REQ-04-153's section text, not between its trailer and the object-storage paragraphs), AC-666 after AC-542, the REQ-04-167 paragraph and trailer, the sentence after AC-602, and AC-667 after that paragraph. Core 00: §1 paragraph and ledger row "Residual gap contracts". No ledger row after the 2026-11-09 trim holds REQ-04-167, AC-602 or the three harness requirements, so no later-records cell changed. | `make lint-markdown` pass; spec-trace requirements 1625 to 1626, criteria 673 to 675, pairs 11560 to 11562, findings 0; Appendix F rows for REQ-04-176, AC-666, AC-667 and REQ-04-167 regenerated. Sweep: no typed contract lists AC-602 or the migrate reasons. |
| 2026-12-11 | 1 | Found while adopting | Three items, none changed. (1) TH-HARNESS-REQ-153 lists the snapshot digest's exclusions as `docs/` and Markdown files. The code already uses the shared classifier, which also excludes extensionless README files, and after G2 it excludes the documentation-maintenance roots too. The list is not stated as exhaustive, so this is a restatement gap, not a contradiction; an editorial patch could cite REQ-607 instead. (2) `tools/release-evidence/license-inputs.mjs` adds its own `.mdown`/`.mkd` rule on top of the classifier; WS-R3 folds the Markdown extension set into the one classifier. (3) `deploy/mvp/README.md` still describes the v1 result line; WS-R5 updates it with the script. | — |
| 2026-12-11 | 2 | WS-R4 (G3, migrate side) | Implemented. `cmd/migrate` writes exactly one stderr line on failure (REQ-04-176): the remediation report, or a code. The codes are the resolver reasons, the 11 migration reasons from the new `database_migrations.FailureReasons()`, `cryptographic_execution_rejected`, `cryptographic_state_incompatible`, `migrate_invocation_invalid` and `migration_operation_failed`. `historical_migration_lineage` appears only inside the report. Exit statuses are unchanged. The cryptographic-policy assessment and the package smoke expect the code for migrate; the other binaries keep their sentence. The typed JSON projection of the reason list is deferred to Phase 3, where the package script consumes it. The package smoke's change is verified only by Phase 4's `release-check`. | Row `app.migrate.unit.migrate_facade_contract` pass, fresh, `20261211T152546Z-p4917`; `make cryptographic-policy-assessment` pass, fresh, `20261211T152605Z-p5873`; `make lint CHECK=shell` pass `20261211T152621Z-p7961`; `make lint CHECK=scripts` pass `20261211T152637Z-p8276`. Mutation (membership check replaced by a constant): fails "lineage outside a report" and "another module's reason" as intended, `20261211T152649Z-p8620`; file restored and compared. |
| 2026-12-11 | 2 | WS-R3 (G2) | Implemented. Policy v2 (`tools/executable_input_policy.json`, schema `cartulary.executable_input_policy.v2`) names `tools/docs` as a documentation-maintenance root; the v1 schema is deleted with no reader. One classifier, `tools/harness/contract/documentation-paths.mjs` in JavaScript and `internal/testutil/executableinput` in Go, judges repository-relative paths; both are checked against `tools/harness/tests/fixtures/documentation-path-corpus.json`, which uses neutral synthetic roots under TH-HARNESS-REQ-608 instead of the plan's `docs` names. The retained-artifact reader judges only the path below its run root; `assertMachineEvidencePath` and its 16 absolute-path callers are gone. A local file a command names (`INPUTS`, `HARNESS_OTLP_HEADERS_FILE`, `BENCHMARK_MANIFEST`, the capacity override, review inputs) goes through one helper, `assertLocalInputPath`: its own name first, then repository-relative classification inside the checkout, nothing above a path outside it; Go `harnessreview` applies the same rule. Deleted copies: `outsideReleaseSource`, the license lister's `.mdown`/`.mkd` rule, `harnessplan`'s `documentationName`, `harnessreview`'s leaf list, the ui-review rule. The policy validator also requires a machine-evidence root to be admitted and to hold no restricted or maintenance root, so the performance-fixture reader (pinned under `contracts`) needs only the file-type rule and no longer imports the catalog (that import closed a cycle). One helper, `task-surface/backing-scripts.mjs`, serves both backing-script checks and skips maintenance roots. `tools/generate_drift_scratch_inputs.json` copies the policy into generation scratch. `biome.markdown.json` stays admitted: a harness Markdown-lint row reads it. Tests changed to the adopted rule: run roots under `docs`, `README` or `human.Md` now validate; `docs` below a run root or inside `contracts` is ordinary; synthetic checkouts in seven fixtures now carry the policy. | `make generate` pass `20261211T153918Z-p23608`; `make source-check CHECK=schema` pass `20261211T154036Z-p30723`, `CHECK=generated` pass `20261211T154049Z-p31047`; `make lint CHECK=scripts` pass `20261211T155416Z-p13772`, `CHECK=shell` pass `20261211T154905Z-p28155`; `make harness-contract SUITE=regression` 44 of 44 `20261211T155418Z-p13969` (three earlier runs failed on the tests listed, see the Found row); rows `work_graph_planner` and `native_runtime` pass fresh `20261211T155627Z-p6917`, `native_review` pass fresh `20261211T155725Z-p10205`. |
| 2026-12-11 | 2 | Found while implementing | (1) `make generate` cannot carry a version bump of this policy by itself: its first run failed with the old v1 validator's message before the foundation step ran, because the command entry reads the policy through the generated validator. Running `tools/harness/generated-artifacts/generate-foundation-schema-validators.mjs` once regenerated the validator, and `make generate` then passed. Any later version bump of a policy the command entry reads meets the same wall; the entry should validate against the schema on disk, or the foundation step should run first. Not changed here. (2) With only the file-name rule, `INPUTS=docs/plan.json` inside the checkout would have been read; HEAD refused it only because its absolute-path check refused every `docs` segment. `assertLocalInputPath` closes this. (3) Every catalog read now loads and validates the policy (a few hundred bytes, compiled validator) instead of a lexical check; no cache was added, because a cache keyed on file timestamps would be inexact. (4) A `harnessreview` run ID named like a Markdown file under a results directory inside the checkout is now refused (HEAD admitted it); run IDs are generated, so no run is affected. (5) The plan underestimated G2's reach: about 20 callers of the old check rather than 3, Go copies in `harnessplan` and `harnessreview`, the ui-review copy, the task-surface backing-script checks and the generation copier. | Regression runs `20261211T154233Z-p36230` (5 failed), `20261211T154922Z-p28473` (2), `20261211T155157Z-p21317` (1): each failure was a test asserting the retired rule or a synthetic checkout without a policy. |
| 2026-12-11 | 2 | WS-R3 checks and mutations | `make seaweedfs-release-gate` 13 of 13 `20261211T155837Z-p13374`; `make harness-contract SUITE=ui-review` 10 of 10 `20261211T155938Z-p18569`; row `harness.release.behavior.seaweedfs_evidence_contract` (not in the gate or the regression suite) pass, run fresh, `20261211T160333Z-p56898`. A new `harnessreview` subtest, "input_paths_follow_the_executable_input_policy", is inside the registered `TestReviewPublication` and passed in `native_review` above. Mutations, each restored and compared byte for byte: (1) the reader classifies the absolute path again: fails the reader test, the agent-finalize preflight and the instrumentation test, `20261211T160049Z-p58549`; (2) `tools/docs` dropped from the policy: the JSON shape check reports the `tools/docs` scripts as unauthorized inputs, `20261211T160245Z-p52065`; (3) a second lister rule dropping any segment named like a restricted root (the adopted rule makes the old `docs`-anywhere function inexpressible with synthetic names): fails "release source admission prunes human inputs before probes", `20261211T160331Z-p56610`. A first attempt at mutation 1 through `OPERATION=` was refused as not reusable and ran nothing; a first attempt at mutation 3 through `make seaweedfs-release-gate` passed because that test is not one of the gate's units, so neither counts. One browser cohort row, `app.server.browser_support.zero_membership_landing`, passed with its cohort run fresh, because the browser finalizers read through the evidence reader. | Browser row `20261211T160350Z-p57386`. |
| 2026-12-11 | 3 | WS-R5 (G3 package side, G4) | Implemented. Every operation ends with one `cartulary.package_operation_result.v2` line (schema `tools/schemas/cartulary.package_operation_result.v2.schema.json`, registered as a public contract; v1 is gone with no reader). The schema closes the operation, each operation's gate set, the restart and cleanup outcomes and the reason: `null` exactly when the operation's own exit code is 0 (gate `complete`), otherwise `unclassified` or a code of one underscore-joined lowercase form of at most 80 characters. `package-common.sh` gains `package_step [--publish] <gate> <source> <command…>`: the child runs in the package shell (so errexit and assignments still work), standard error passes through live and is copied for the step, standard output stays private unless `--publish` makes it the operation's output. The reason source is declared per step: `migrate` (last error line is a code, or a remediation report v1 with one reason code), `recovery` (last output line is an operator Recovery result v2 with a well-formed `error.reason_code`) or `none`; anything else is `unclassified`. The exit trap derives the reason, so a step that ends the shell (`package_fail`, errexit) is reported too. The trap now starts right after the operation is recognised, so argument, settings, lock and preflight failures report gate `admitted`; cleanup touches containers and the pending record only after this operation recorded itself as pending. `package.sh` runs every child through `package_step`; due verification is three steps of its own in `package-verification.sh` (`verification_target`, `verification_object_initialization`, `verification`), used by `start` and, published, by `restore-verify-due`. `restore-bundle` checks the target under `admitted`, probes it under `target_inspection`, migrates under `migration` and restores under `restore`. `package-qualification.mjs` keeps a result line only when it validates against the schema and retains the validated value written again; the 2026-12-11 inference (`migrationGateResult`, `closedReason`) is deleted. The deployment README describes the line and each operation's gates. | Below |
| 2026-12-11 | 3 | Found while implementing | (1) Defect fixed: `package_running` runs inside a command substitution, where bash clears errexit, so a failed `compose ps` read as "not running" and quiesce went on; `backup-create` could then capture beside a live application. `package.sh` sets `shopt -s inherit_errexit`; the per-step test's quiesce case fails without it. (2) Due verification's database probe piped `psql` into `grep -qx 1`, so a failed query read as "database absent" and went on to `createdb`; the probe now prints a count and its failure ends the step. (3) `package_verify` re-checked settings that `package_load` already rejects (identifier form, unset or placeholder restore-verify settings); the duplicates are removed. (4) The schema sits in `tools/schemas/` beside the local release receipt, manifest and inspection schemas, not under `contracts/` as §4 listed: the package's other operator-facing documents live there, and a `contracts/` family would add an index and fixtures with no reader. (5) The typed JSON projection of the migrate reasons (deferred from Phase 2) is not built: the package checks the declared child's line by form, and the list's closure is already proved in Go, where `TestMigrateRunnerPrintsSafeMigrationReason` pins the adopted list against `FailureReasons()`. (6) Object-store initialization reports `object-store init failed: reason_code=…`, which is not a declared source under RG-3, so it reads `unclassified`; the operator could adopt a one-line code later through the same field. (7) `package-platform.mjs` and `standup-reference-pack-scenarios.mjs` still read `gate` from the line by pattern and gather `reason_code` tokens from raw output for their own failure messages; both work unchanged with v2 and could read the validated `reason` instead. (8) WS-R4 gap, found by the first real package run of Phase 3 (`20261211T163536Z-p9350`): the package smoke's application-format check still expected migrate's old sentence after an incompatible or missing format, though `cmd/migrate` now writes `cryptographic_state_incompatible`. The check now takes migrate's last non-empty line, after Compose's own "Container … Creating/Created" lines, and requires the code; `app` and `object-store-init` keep their sentence. The same run confirmed the disabled-mode check (log exactly `cryptographic_execution_rejected`) and that Compose writes its own lines and a blank line around a child's output, which is why `package_step` reads the last non-empty line. | Not changed: (6), (7) |
| 2026-12-11 | 3 | WS-R5 checks and mutations | Tests: `tools/release-evidence/tests/test-package-operation.mjs` now runs the real `package-verification.sh` against a fake Docker that can fail the n-th call matching a pattern with given output. "every package step fails under its own gate with only its declared reason" fails 46 steps across all six operations (every `package_step` call and preflight), plus 11 cases of reason forms, and checks: one schema-valid v2 line, last on standard error; its gate and reason; that only cleanup calls follow the failing call; that no child text reaches the line; that a published step's output, and only it, reaches standard output. It covers migrate codes, a remediation report, a multi-line output ending in a code, a sentence, a code-shaped first line, a two-reason report, an unknown report version, a Recovery result of another version, an oversized or secret-bearing reason and a code from a `none` step. It also proves each operation's gates in the schema are exactly the gates its steps report plus `complete`, the success line of every operation, and that an initialized restore target is not migrated. "package operations run every child through package_step" admits only steps, step output, flags, authored messages and `package_verify` at operation level, and only `package_step`/`package_complete` change the gate. The qualification test retains valid v2 lines as validated values and rejects extra members, a non-code reason, a null reason on failure, a gate outside the operation, a v1 line, trailing text, a duplicate member, and a code line just before a migration result. `make generate` `20261211T162153Z-p79469`; `make source-check CHECK=generated` `20261211T162439Z-p97502` and `CHECK=schema` `20261211T162521Z-p887` pass (an earlier schema run, `20261211T162453Z-p505`, refused the schema ID written as a string in both tests; they now take it from the validator); `make lint CHECK=shell` `20261211T162403Z-p92608` (after fixing three ShellCheck findings from `20261211T162330Z-p91875`) and `CHECK=scripts` `20261211T162531Z-p1092` pass; `make harness-contract SUITE=regression` 44 of 44, the package-test unit run fresh, `20261211T162539Z-p1392`. Mutations, all four applied together and each restored and compared: the `package_step` wrapper removed from `restore-bundle`'s migration ("operation-level statement outside a step"), raw child output copied into the reason (the result line is no longer JSON), the line-order inference restored ("package migration reason: postgres_admission_failed" retained), all failing `assurance_release_readiness_evidence` in `20261211T163137Z-p20064` (43 of 44 passed); and the cryptographic execution sentence restored in `cmd/migrate`, failing `TestMigrateRunnerPrintsSafeMigrationReason/cryptographic_execution` in row `app.migrate.unit.migrate_facade_contract`, `20261211T163323Z-p12999`. Each mutation was first run alone directly; the inference mutation then passed, which added the code-line case above. | Clean rerun and real package: below |
| 2026-12-11 | 3 | WS-R5 clean rerun and real package | `make harness-contract SUITE=regression` 44 of 44 with the final tests, package-test unit run fresh, `20261211T163347Z-p13613`. Package smoke row `harness.release.behavior.standup_package`: first run failed on the WS-R4 check in item (8) above after `start` reported `complete`, `20261211T163536Z-p9350`; after the fix, `make lint CHECK=shell` `20261211T164137Z-p70497` and the row passes, 14 of 14, retained-secret scan pass, `20261211T164157Z-p70956`. Real-package mutation (the 2026-12-11 certificate swap, runtime certificate copied over the migration one): the row fails as intended and `failure.json` keeps exactly `{"schema_id":"cartulary.package_operation_result.v2","operation":"start","gate":"migration","reason":"postgres_admission_failed","operation_exit_code":1,"exit_code":1,"restart":"not_required","cleanup":"succeeded"}` and the smoke's own failure line, retained-secret scan pass, `20261211T164643Z-p31910`; the smoke script restored and compared. Row `harness.release.behavior.operational_recovery_package`, which drives `backup-create`, `restore-verify-due`, `backup-export`, `stop`, `restore-bundle` (including the stale-backup rejection read from the published Recovery result, and a replay) and `start` on a real package: pass, 14 of 14, retained-secret scan pass, `20261211T164856Z-p62432`. Phase 3's exit criteria are met. Not run: the reference-pack package row (its scenarios use `start` and `stop` only, both proved above) and `make check`/`make release-check`, which are Phase 4. | Phase 3 complete |
| 2026-12-11 | 4 | Follow-up: package diagnostics read the result line | The maintainer asked that the two harness diagnostics that pulled reasons out of raw output read the result line instead. There were three: `package-platform.mjs`, `standup-reference-pack-scenarios.mjs` and `portable-package-recovery.mjs`, each with its own regular expression over a failed child's stdout and stderr. New `tools/release-evidence/package-operation-result.mjs` holds the one reader: `packageOperationResult(line)` returns the schema-validated v2 result or null, and `commandOutcome({stdout, stderr})` gives a failed command's gate and reason from the last valid result line on its stderr, else the closed `error.code` and reason of one structured result on its stdout, else "no structured outcome". All three diagnostics and the qualification retention use it; no reason is read from raw text any more. Tests build v2 results through a new `packageOperationResult` builder in `tools/harness/test-support/documents.mjs`, because `json_shape_check` refuses one family built by hand in two test modules. | Done |
| 2026-12-11 | 4 | Follow-up: RG-4 implemented | `operator object-store init` classifies a failure once, at the command boundary (`objectStoreInitFailureReason`, typed errors only, as before), and writes that code as its only stderr line; the per-step sanitizing inside `initialize` is gone. The package's object-initialization steps declare a new `objects` reason source (last non-empty stderr line, a code); `package_initialize_objects` retries only when that line is exactly `retry_exhausted`, where it searched for a sentence. The package smoke expects `cryptographic_state_incompatible` from `object-store-init`, as from `migrate`. `deploy/mvp/README.md` names the new source. | Done |
| 2026-12-11 | 4 | Defect found by mutation: interrupted cleanup deadlock | Mutating the retry to a substring match made a stub run outlive its 10-second kill, and the package shell then hung. Cause, introduced in Phase 3: when a step runs a shell function, bash points its own stdout and stderr at the step's pipes for the call; a signal trap that fires inside it closed the step's descriptors and waited for the `tee` copies, which never saw end of input through fd 2. An operator's Ctrl-C or `docker stop` of the caller during object initialization, private bootstrap, backup freshness or due verification would have hung the package. errexit inside a function is unaffected (bash undoes the redirection first); reproduced in isolation. Fix: `package.sh` saves its own streams at admission and `cleanup` takes them back before settling, which also keeps the result line on the operation's stderr. The stub test's first case now interrupts `start` inside `backup_freshness` and requires exit 143, gate `backup_freshness`, a clean capture directory and settlement within 10 s. | Fixed |
| 2026-12-11 | 4 | Harness timeout record (corrected) | The mutated regression run that hung (`20261211T175502Z-p12066`) ended on the unit timeout with "cartulary.harness_row_result.v6 validation failed: /exit_code must be integer" as the unit's only stderr. An earlier version of this row said the unit lost its test output; it did not: the row runner writes the child's captured output before it publishes, and the hung test had printed nothing. Fixed in the row below. | Corrected |
| 2026-12-11 | 4 | Follow-up checks and mutations | `make lint CHECK=shell` `20261211T181338Z-p93975`, `CHECK=scripts` `20261211T181356Z-p94485`; `make generate` `20261211T175115Z-p7523`, then `source-check CHECK=schema` `20261211T175131Z-p10194` and `CHECK=generated` `20261211T175141Z-p10544`; operator unit (six rows, including `app.operator.unit.object_store_init_typed_failure_transport_5cee6a5190`) pass, run fresh, `20261211T175238Z-p14574`; `make harness-contract SUITE=regression` pass with the final tests and fix, `20261211T181831Z-p85919`. Mutations, every file restored and compared: (M1) the operator writes its old log line: three operator tests fail, `20261211T181618Z-p91934` (a first form that did not compile, `20261211T181604Z-p91641`, does not count); (M4) `commandOutcome` falls back to scraping: the diagnostics test and the platform CLI test fail; (M5) `cleanup` does not take back its streams: the interruption case fails at its deadline; M4 and M5 together `20261211T181405Z-p94802`; (M2) retry on a substring and (M3) one object step reads no reason: the first stub case fails (the sentence case retries until killed) and the per-step test fails on `restore-bundle`'s object step, `20261211T181628Z-p92209`. | Done |
| 2026-12-11 | 4 | Follow-up real package | Row `harness.release.behavior.standup_package` pass, retained-secret scan pass, `20261211T182026Z-p82481`; the real `object-store-init` ends its incompatible and missing state cases with exactly `cryptographic_state_incompatible`. Row `harness.release.behavior.operational_recovery_package` pass, retained-secret scan pass, `20261211T182552Z-p44585`. | Done |
| 2026-12-11 | 4 | Rows only `ci` runs | With the follow-up files the change list is 96 paths: `check` reaches 295 of 397 units (1835 rows), `ci` 408 of 533 (2601 rows). Of the 766 rows only `ci` reaches, 32 are outside the last `beyond-check` (`20261211T135705Z-p38914`), the same 32 as at sizing; 19 run in `ci` whatever changes (`shell_command` or `closure_unknown`) and 13 are reached by changed paths. Those 13 pass, none cached (`policy_none`): `harness.browser` five rows `20261211T183157Z-p39386`; `harness.command_surface` environment registry and real output contract `20261211T183208Z-p43357`; `harness.release` package readiness, inventory and SeaweedFS evidence contracts `20261211T183210Z-p43745`; `harness.evidence_accounting` output accounting and observation schema `20261211T183347Z-p1886`; `harness.test_catalog` routing contract `20261211T183405Z-p5636`. | Done |
| 2026-12-11 | 4 | `beyond-check` | `make test-slice SUITE=beyond-check` pass, 754 of 754 rows, `20261211T183433Z-p6679`: 113 units ran (98 with no record, 15 never cached), 30 replayed exact cache records. | Done |
| 2026-12-11 | 4 | `make check` | Failed 396 of 397, `20261211T185135Z-p84565`: `harness.backend_module_boundary_check` read `tools/docs/spec-trace/appendix-f.mjs` and the confined unit refused it (EACCES). Cause, from WS-R3: the check's migration-source scan walks all of `tools` and reads every `.mjs`, `.go`, `.sh` and `.sql` file; under policy v1 the documentation tooling files counted as executable input, and v2 classifies `tools/docs` as documentation, outside every key. The Phase 2 targeted runs did not include this check. Fix: `createSourceAdmission` (`tools/harness/static-analysis/source-admission.mjs`, shared by the backend boundary, exact file set and projection SQL checks) takes the scanned root's executable-input policy; a directory walk never lists a path the shared classifier does not admit, and naming one (`file`, `entries`, `directory`) fails with "is not executable input" instead of a read. The static-analysis fixture helper and the exact-file-set test give their fixture roots the repository policy. The source admission test gains the documentation cases. Checks: `make test-slice OPERATION=harness.backend_module_boundary_check` pass `20261211T190134Z-p57862`; `OPERATION=harness.projection_sql_check` pass `20261211T190145Z-p58520`; row `harness.command_surface.behavior.owner_boundaries` (the boundary contract tests; only `ci` runs it) pass `20261211T190244Z-p72726`; `make lint CHECK=scripts` `20261211T190242Z-p72530`. Mutation, the walk's filter removed: the admission test fails (`20261211T190313Z-p85572`) and the real check fails on `tools/docs` (`20261211T190336Z-p98376`); file restored and compared. | Fixed |
| 2026-12-11 | 4 | Repair recheck | The repair's affected `check` work first failed on `json_shape_check` only (`20261211T190359Z-p99135`): the new admission test named the restricted root as a literal, which the check refuses in test sources; the test now takes both roots from the fixture's policy. `make source-check CHECK=schema` `20261211T190525Z-p10030`, `make lint CHECK=scripts` `20261211T190535Z-p10313`; `make test-slice AFFECTED=check` with the repair's four files, 48 units pass `20261211T190542Z-p10525`; row `harness.command_surface.behavior.owner_boundaries` pass `20261211T190649Z-p21106`. | Done |
| 2026-12-11 | 4 | `make check`, final tree | Pass, 397 of 397, `20261211T190721Z-p34141`: 366 units replayed exact records from the fresh run above and the repair rechecks, and the 31 never-cached units ran. | Done |
| 2026-12-11 | 4 | `make release-check` | Failed 26 of 27, `20261211T190755Z-p43907`; all three package smokes and the retained-secret scan passed. The failure, `harness.harness_benchmark_claim_contract` (row `harness.release.behavior.benchmark_claim`, which only `release-check` runs): its test still asserted the v1 rule, that a bundle path `<restricted root>/bundle.json` below a run root, and a manifest in a folder of that name outside the checkout, are documentation. Phase 2 moved `check-benchmark-claim.mjs` to the adopted TH-HARNESS-REQ-607 rule (below a run root only a documentation file type; the folders above a path outside the checkout never) but left its test unchanged. The test now asserts the adopted rule: README, `readme.json`, `.MD` and `.markdown` bundle paths are refused before any open; a folder named like the restricted root is not documentation; a named manifest inside the checkout's restricted root, or named `README.json`, is refused, and one in such a folder outside the checkout is read (and here reported missing). The root name comes from the policy. Checks: row pass `20261211T191615Z-p97067`; `make lint CHECK=scripts` `20261211T191611Z-p96863`; `make source-check CHECK=schema` `20261211T191639Z-p97584`. Mutation, the checker refuses folders named `docs` again: the row fails, `20261211T191658Z-p98049`; file restored and compared. | Fixed |
| 2026-12-11 | 4 | `make release-check` rerun | Pass, 27 of 27, retained-secret scan pass, `20261211T191732Z-p98753` (25 units never cached, one with no record, one exact replay). The benchmark test change is release-only, so the `make check` pass above stands. | Done |
| 2026-12-11 | 4 | Phase 4 complete | Exit criteria met: the rows only `ci` reaches through changed paths, `beyond-check`, `make check` and `make release-check` pass on the final tree, and the RG-1 to RG-4 adoptions are recorded in Core 00 (§1 paragraphs and ledger rows "Residual gap contracts" and "Object-store initialization failure line"). Retired in the Recovery module refactor tracker §10, row "2026-12-11, residual gaps closed". Not run: `make ci` (its rows are `check`, `beyond-check` and the 32 rows above, of which the 19 change-independent ones run in `ci` only). The harness timeout record defect above was fixed afterwards (next row). Nothing is committed. | Complete |
| 2026-12-11 | after 4 | Harness timeout record fixed | At the maintainer's "Yes, fix it here". Cause: `adaptShellInvocation` (`tools/harness/execution/runners/shell.mjs`) copied the child's exit status into the row's `exit_code`. When the unit timed out, the runtime's SIGTERM reached `row-runner-cli.mjs`, which interrupts its child; the child ended by a signal, its status was `null`, `publishRowResult` refused the row, and the runner reported `artifact/artifact_error` with no `[FAIL] row=` line. The runtime then wrote its own row, so the final accounting (`timing/timeout_failure`) was right, but the runner's record was lost and its own exit misclassified. The Vitest adapter already recorded a signal-ended child as interrupted. Fix: one rule, `interruptedRowResult` in `row-results.mjs`, the publication boundary both runners share: `cancelled`, `interrupted/cancelled_or_interrupted`, exit 143 for SIGTERM and 130 otherwise. The shell adapter uses it unless the operation reported its own failure first, and then takes that failure's public exit code; Vitest's private copy of the rule is gone. A runner row of `cancelled` is what the runtime already keeps for a timed-out Vitest unit; the unit result still says `timeout_failure`. Test: "shell classification preserves diagnostics and accounts for contradictory success" gains six cases, each published through the row-result schema. Checks: `make generate` `20261211T193059Z-p68116`, `make source-check CHECK=schema` `20261211T193117Z-p70858` and `CHECK=generated` `20261211T193128Z-p71141`, `make lint CHECK=scripts` `20261211T193143Z-p73912`; row `harness.command_surface.behavior.public_registry_parity` (runs the shell and Vitest adapter tests) pass `20261211T193145Z-p74107`; `make test-slice AFFECTED=check` with the four changed files, 62 units, 57 run fresh, all pass `20261211T193345Z-p98147`. Mutation, the signal branch removed: the shell test fails, `20261211T193246Z-p86135`; file restored and compared. Not run: a real 600-second unit timeout, and `beyond-check` (its browser cohorts use the Playwright reporter, which this does not change). | Fixed |
