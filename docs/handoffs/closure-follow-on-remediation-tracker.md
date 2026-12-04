# Closure follow-on remediation tracker

Status: planned 2026-12-04 against `main` at `67b299712`. Decisions D-1 to
D-10 accepted on 2026-12-04. Phase 0 done except its commit; the W-02 seeded
order moved into W-18. WS-A (Phase 1) implemented and verified, not
committed. WS-B, WS-C and WS-D not started.

This tracker plans the fixes for the five gaps left open when the inspector
workflow connections closure finished. That work is recorded in the archived
`inspector-workflow-implementation-tracker.md` (`docs/archive/archive-3.tar`).
Section 5 holds one entry per gap. Each entry states the remediation, the areas
it changes, the rationale, the long-term benefit, the compatibility and
migration impact, the risk of leaving the gap, and the criteria that prove the
fix complete. Sections 6 to 9 give the workstreams, phases and work items.
Sections 10 to 13 give verification, compatibility, risks and completion
criteria. Section 14 is the ledger.

## 1. Scope

In scope, as reported at the end of the closure:

1. **G-1.** Hand-written client tables choose reference pickers by field key or
   reference contract. Examples are `referenceViews` in
   `coordinationCreateModel.ts` and the `referenceViews` functions of the
   ordinary-create contributions.
2. **G-2.** Criteria appear in no claim manifest. AC-627 and AC-643 to AC-647
   have no manifest because Core 04 §9.0 has none for Network Flow. The other
   100 are SF-7.
3. **G-3.** Spec traceability is inconsistent. This covers SF-6 (incomplete
   trailers), SF-8 (trailers and `Verifies` lines that disagree) and SF-9
   (smaller table differences).
4. **G-4.** Seeded Network Analysis results are grouped in table-identifier
   order, not workspace order.
5. **G-5.** Two browser rows rewrite a server response. G-5a is the AC-639
   Evidence row, and G-5b is the AC-646 above-limit row.

Found while planning and folded into a gap: AC-440 is listed in two
manifests, and range notation cannot express lettered criteria (both G-2).
Table 17-B3 names a stale schema (G-4).

Found while planning, reported, and outside this plan:

- **O-1.** Core 02 defines Blob quarantine entry and clear triggers. The
  triggers are `content_inspection_quarantine`, `admin_quarantine`,
  `content_inspection_clear` and `admin_clear`. No production code calls
  `QuarantineBlob`, and no code performs the clear transition. If a clear
  action is ever added, it must decide what happens to linked Evidence. If it
  leaves that Evidence `quarantined`, it produces exactly the inconsistent
  state of AC-639.
- **O-2.** EXT-REQ-170 and NF Table 1-B pin each other's exact document
  versions. Every NF patch therefore forces an Extensions edit. Pinning
  contract major and state would remove that coupling. This is a governance
  change for a separate proposal.

## 2. Authority and working rules

- Core 00 precedence governs. Typed contracts are projections. Tests and
  routing do not define requirements.
- Specification changes are drafted first as additive blocks labelled proposed
  and not adopted. An adopted line changes only after the owner explicitly
  approves that unit. Each adoption is recorded in the Core 00 §1 paragraph
  and in its ledger, including the "later records" cells. A subsystem NLSpec
  companion (NF, Extensions, testing harness) is drafted in a handoff draft
  file, not in the adopted document.
- For a mechanical change, the owner approves the rule and the script's
  output counts, not each line. The mechanical changes are the WS-B
  traceability and claim-line edits.
- Tests, generators, runtime metadata, conformance and release evidence never
  read `docs/`. The spec checker of D-6 is documentation tooling. It runs only
  from documentation targets, and nothing in product verification invokes it.
- Generated outputs are never hand-edited. Use public Make targets.
- No DDL or migration without fresh explicit authorization. If a measurement
  shows that an index is needed, that item stops and asks.
- No `make ci` and no `make release-check`. Never stop another session's
  harness run. Never edit source while a harness run is live (Markdown edits
  are allowed).
- Delegated agents do not run `make` or unfiltered `go test`, do not start
  containers, and do not edit catalogs.
- Commits use explicit file pathspecs. The staged
  `docs/handoffs/auth-module-refactor-tracker.md` is never committed by this
  effort. The two inspector trackers re-extracted into `docs/handoffs/` are
  left as they are.

## 3. Current state (measured 2026-12-04)

### 3.1 Reference pickers (G-1)

- The registry `contracts/view-references/index.json` declares every
  reference field. For each one it gives `identity_kind` (`record`, `party`
  or `incident_member`) and the target surfaces.
  `packages/view-contracts/src/references.ts` projects it as
  `getReferenceFieldContract` and `listReferenceFieldContracts`. Every field
  handled by the hand-written tables is in it, including the 17 surfaces
  targeted by `finding.supporting_refs` and `finding.contradictory_refs`.
- The inspector edit path already derives its picker from the registry
  (`WorkbookReferenceSelection.sources()`, `WorkbookReferenceSelection.ts:104`).
  The create paths do not:
  - `coordinationCreateModel.ts:83-103` has an 11-entry `referenceViews`
    table and `coordinationReferenceView()`. They are used at five sites in
    `WorkbookCoordinationCreateOwner.ts`, in `CoordinationCreateForm.tsx:99`
    and in `coordinationOrdinaryCreate.ts:40`.
  - `ordinaryCreateContract.ts:37` declares
    `referenceViews(field): readonly string[]` on each contribution. There
    are six: artifacts, coordination, entities (`fieldKey.endsWith("_party_ids")`),
    evidence (party only), indicators (none) and parties (none).
  - `contextualReferenceKind()` (`contextualCreateModel.ts:144`) maps fields
    to `members`, `parties`, `decisions` or `records`. For `records`,
    `ContextualReferenceControl.tsx:170-182` offers every view contract, not
    the registry targets.
- **A defect has already come from this drift:**
  `evidence.owner_user_id` is create-writable with
  `incident_member_user_ref_v1`, but `evidenceOrdinaryCreate.ts:6` gives it
  no picker.
- The string `"incident_members"` stands in for a view-schema ID in about ten
  production files. They include `WorkbookAuthoringReferencePicker.tsx:184,240`,
  `createWorkbookAuthoringReader.ts:113`, `useWorkbookAuthoringInventory.ts:15`,
  `workbookReferenceReader.ts:42,62`, `WorkbookReferenceControl.tsx:127` and
  `OrdinaryCreateControl.tsx:34`.
- Reference-contract literals select behavior in the anchored Evidence flow
  (`WorkbookAnchoredEvidenceOwner.ts:342,518`, `anchoredEvidenceModel.ts:164`,
  `AnchoredEvidenceForm.tsx:120`).

### 3.2 Claim manifests (G-2)

- Core 04 §9.0.1 to §9.0.6 define each claim's criteria as hand-written range
  lists. Of 650 declared criteria, 544 are listed and 106 are in no list.
- Range notation cannot name a lettered criterion. `AC-116..AC-163` does not
  include AC-151A. As a result AC-151A, AC-264A to AC-264C, AC-467A and
  AC-480A are unlisted.
- AC-440 is listed in both §9.0.1 Base and §9.0.6 Incident Portability.
- §9 section headings imply a claim, but they do not match the lists.
  AC-444 to AC-462 and AC-619 to AC-648 sit under "9.4 Reference Pack
  Extension Profile criteria", and most of them are listed in Base.
- No manifest exists for `network_flow_activity`, although Core requirements
  carry that profile. The NF claim itself is NF-REQ-179 with Table 23-A.
  NF-REQ-179 deliberately makes Table 23-A behavioral and not a per-criterion
  accounting surface.
- The 106 unlisted criteria, by current section heading:

| Section heading | Count | Criteria |
| --- | ---: | --- |
| 9.1 Base | 14 | AC-478, AC-521 to AC-533 |
| 9.1A Additional Base, runtime family | 9 | AC-534, AC-539 to AC-542, AC-552, AC-553, AC-568, AC-604 |
| 9.1B Network Flow Activity | 3 | AC-475 to AC-477 |
| 9.2 Import | 4 | AC-264A to AC-264C, AC-467A |
| 9.4 Reference Pack | 6 | AC-627, AC-643 to AC-647 |
| 9.9.0 Lifecycle fixture matrix | 1 | AC-543 |
| 9.10 Additional Base, public interface | 20 | AC-151A, AC-479, AC-480A, AC-569, AC-598, AC-603, AC-605 to AC-618 |
| 9.11 Incident Portability | 13 | AC-509 to AC-520, AC-544 |
| 9.14 Additional Base, backup and restore | 8 | AC-535 to AC-538, AC-599 to AC-602 |
| 9.15 Investigation workbench | 28 | AC-570 to AC-597 |

### 3.3 Traceability (G-3)

- Coverage is stated in three places. Requirements carry `Profiles:` and
  `Verified by:` trailers. Core 04 and Core 05 criteria carry `Verifies:`
  lines. Appendix F §F.4 to §F.7 copy both, and two one-off scripts refreshed
  them on 2026-12-03.
- Each document uses a different convention:

| Document | `Verified by:` trailers | `Verifies:` lines |
| --- | ---: | ---: |
| Core 00 to Core 03 | 1,377 | 0 |
| Core 04 | 162 | 642 |
| Core 05 | 14 | 6 |
| Extensions NLSpec | 224 | 0 |
| Testing harness NLSpec | 357 | 0 |
| NF NLSpec | 0 | 0 (NF-REQ-179 by design) |

- SF-8: excluding aggregate gates, 399 pairs are named only by a trailer and
  1,663 only by a `Verifies` line. 488 tagged requirements omit their
  profile's gate from the trailer. 33 Core trailers name EXT-AC, NF-AC or PC
  criteria in other documents.
- SF-6: REQ-01-677 lacks `Verified by`. Ten requirements lack both lines:
  REQ-01-640, REQ-01-685 to REQ-01-689 and REQ-04-163 to REQ-04-166. No
  criterion names the last nine. Nine criteria have no `Verifies` line:
  AC-264, AC-531, AC-536 to AC-538, AC-570, AC-571, AC-601 and AC-602.
- SF-9: thirteen requirements have a table row whose profile or criteria
  cells differ from their own trailer. One example is REQ-00-077, whose row
  says `AC-596` and whose trailer says `AC-572–597`. The REQ-03-309 trailer
  holds a phrase beside its identifier. The §9.4 heading placement is
  described in section 3.2.
- Core 00 §5.2 already classes these controls as editorial corpus
  maintenance. It says their failures "MAY still be enforced in CI, spec-lint,
  or editorial review". `make lint-markdown` runs only Biome's Markdown rules
  (`biome.markdown.json`), so nothing checks traceability today.

### 3.4 Seeded Network Analysis order (G-4)

- NF-REQ-054g (`network-flow-activity-nlspec.md:831-841`) has the seeded
  request sort by `network_flow_table_id` ascending.
  `networkAnalysisSeededQuery.ts:119-133` sends that sort.
  `buildSemanticGroupBuckets` (`semanticPresentation.ts:262-295`) creates
  groups in first-seen row order. Group order is therefore identifier order.
- Everywhere else, tables appear in workspace order:
  `network_flow_tables.created_at ASC, network_flow_table_id ASC`. That order
  is used by the tab strip, `GET /tables`, the `all_active_tables` scope,
  result `table_ids[]`, the contributors comparator, and the over-limit scope
  chunks of the seeded entry. Within one scope chunk, groups follow
  identifier order, not the order that formed the chunk.
- The `nf.rows.query` sort enum (`schemas.v5.json:4374-4398`) has no table
  attribute. `query_sql.go:22-83` does not join `network_flow_tables`.
  `resolveActiveTableScope` computes ranks, and the rows route discards them
  (`table_query_application.go:250`). Rank ordering already exists in
  `IterateRowsForTables`, which uses `unnest($2::text[]) WITH ORDINALITY`
  (`graph_source_read_store.go:55-62`).
- Under NF Table 1-A, a new closed sort token or a changed ordering is a
  contract major. NF is at document 10.1.0, contract major 10, state 7.
  Extensions EXT-REQ-170, NF Table 1-B and the Core 00 §4.2 profile row pin
  those values.
- Table 17-B3 (NF :3030) names `network_flow_table_list.v2`, but
  `routes.v1.json:116` names `.v3`.
- Tests that pin the current order: `seeded_entry_rows_integration_test.go:126-132`
  (`ordered()` uses identifier byte order), and the seeded visual golden.
  `network-analysis.visual.spec.ts:165-167` places every match in one table
  because of the current order.

### 3.5 Response-rewriting browser rows (G-5)

- **AC-639.** The row is
  `module.evidence.browser.inconsistent_evidence_names_the_lifecycle_edit_t_3988185cd6`,
  in `seeded-related-create.spec.ts:218-275`. It rewrites the Evidence view
  query so that the cell `evidence.lifecycle_state` reads `quarantined`. The
  server still holds a consistent record. The row therefore checks only the
  rendered message, the disabled controls and the absence of a repair command.
  It cannot check that preview and download fail closed on the server, and it
  does not perform the restoring lifecycle edit that AC-639 requires.
  - Every write path rejects the state through `ViolatesEvidenceBlobBridge`:
    lifecycle patch, create and import, `attach_blob`, revision rollback,
    delete-restore and bundle import.
  - The Go test
    `TestInconsistentEvidenceAccessIsRestoredByALifecycleEdit_Integration`
    produces the state with a raw `UPDATE` (`routes_integration_test.go:213-223`).
- **AC-646.** The row is
  `module.networkflow.browser.network_analysis_entry_above_the_table_limit_sta_79cfabc109`,
  in `network-analysis-entry.spec.ts:411-444`. It rewrites `effective_limits`
  from `/network-flow/source-profiles` to a limit of 1. The real limit
  defaults to 16 (`api.go:23`). Its key is
  `network_flow_activity.resource_limits.max_selected_tables_per_query`, set
  through TOML or `CARTULARY__…` and only when the profile is claimed.
- **Harness facts:**
  - Browser runtime profiles are `default` and `network_flow_claimed`. A new
    profile gets its own server and Postgres cluster.
  - Test routes exist only in the `cartulary_harness` build and are guarded
    by enablement, token and origin.
  - The testing-harness NLSpec lists test routes by name in TH §12, so a new
    route needs a TH amendment.
  - No fixture seeds ordinary browser rows through the database.
    TH-HARNESS-REQ-813 requires seed contributions to pass production
    boundaries.

## 4. Owner decisions

Each decision has a recommendation. Phase 0 records the answers in
section 14.1. Work that a decision does not block may proceed.

| ID | Decision | Recommendation | Alternatives and why not |
| --- | --- | --- | --- |
| D-1 | How far G-1 goes | Derive every create-path picker from the registry and replace the `"incident_members"` sentinel with a typed picker target. | Derivation alone removes the drift but keeps a string sentinel in a typed ID slot, and every picker consumer would still need guards against it. |
| D-2 | Which side states coverage | Requirement trailers are the single statement. `Verified by:` names non-aggregate criteria only, and the profile gate follows from `Profiles:`. Core 04 and Core 05 `Verifies:` lines are merged into trailers and then deleted. Appendix F §F.5 becomes their generated inverse. | Making criteria the single statement would need Verifies columns added to the Extensions and harness criterion tables, with version bumps, and the 33 cross-document links would have to move. Keeping both sides with a checker keeps two copies of 2,000 facts. |
| D-3 | How claim membership is stated | Each criterion carries one `Claim:` line naming one profile. The §9.0 manifests keep prerequisites and selectors and lose their range lists. | Range lists plus a checker would keep membership far from where criteria are written, and range notation would still be unable to express lettered criteria. |
| D-4 | Network Flow claim in the Core | Add §9.0.7 with prerequisite Base, selector `profile:network_flow_activity`, criteria carrying `Claim: network_flow_activity`, and the claim of NF-REQ-179. Add gate AC-649 for it. | Leaving the Core side unclaimed means a Network Flow claim requires none of AC-475 to AC-477 or AC-643 to AC-647. |
| D-5 | Claim of each unlisted criterion | Use the claim named by the criterion's current section heading, with these exceptions: AC-643 to AC-647 to `network_flow_activity`; AC-627 to Base, reworded to "with every profile the implementation claims"; AC-440 to Incident Portability only. The owner reviews section 3.2's table. | None. Membership is the owner's call, and the table gives a default. |
| D-6 | Enforcement and Appendix F | Add a documentation spec checker run by `make lint-markdown`, and one public Make target that regenerates Appendix F §F.4 to §F.6. Fold §F.7 into §F.4 and §F.5. Add an AGENTS.md sentence that admits documentation tooling (text in W-09). | Without a checker, the drift that produced SF-6 to SF-9 returns. Deleting Appendix F would lose navigation for readers outside the repository tooling. |
| D-7 | SF-6 requirements without criteria | For each of the ten, choose one: an existing criterion verifies it; a new criterion is drafted; or the text is informative and leaves the requirement set. | None. Each needs the owner's reading. |
| D-8 | Seeded result order | Group in workspace order through a new sort token in NF contract major 11. This holds only if the W-13 measurement passes. | Keeping identifier order leaves the only place where tables appear out of workspace order. The client cannot reorder groups, because rows arrive in pages and groups would move as pages load. |
| D-9 | AC-639 inconsistent state | Add a test-only Evidence custody fault route, owned by Evidence and defined by a TH amendment. The browser row and the Go test both use it, and the row covers the whole AC-639 path. | Keeping the rewrite leaves the client and server disagreeing and leaves server fail-closed behavior and the restoring edit untested in the browser. A real clear action belongs to O-1, not here. |
| D-10 | AC-646 limit | Test the real default. The row reads the effective limit and imports limit + 1 tables, if W-19 shows that costs at most 30 s. Otherwise add a declared config-override member to browser runtime profiles. | Keeping the rewrite tests a limit no server applies. Lowering the limit in `network_flow_claimed` would change 62 other rows. |

## 5. Gap register

### G-1. Create-path pickers do not come from the registry

- **Remediation:**
  1. Add one projection function to `packages/view-contracts/src/references.ts`:
     `getReferencePickerTarget(viewSchemaId, fieldKey)`. It returns a typed
     union, either `{identityKind: "record" | "party", viewSchemaIds}` or
     `{identityKind: "incident_member"}`, taken from the registry.
  2. The workbook limits record targets to surfaces present in discovery, in
     one adapter function.
  3. Delete `referenceViews` from `OrdinaryCreateContribution` and from all
     six contributions.
  4. Delete the `coordinationCreateModel.ts` table and
     `coordinationReferenceView`.
  5. Replace the kinds of `contextualReferenceKind` and
     `WorkbookReferenceSelection.sources()` with the shared target.
  6. Under D-1, pickers, readers and the authoring inventory take the typed
     target. The `"incident_members"` sentinel is removed.
  7. Behavior chosen by reference contract (the anchored Evidence party
     checks) reads `identityKind`.
  8. Extend the feature-key boundary test so that production code outside
     `packages/view-contracts` contains no `"incident_members"` literal and no
     comparison of `directReferenceContractId` with a registry contract
     literal. `isRecordReferenceField` stays as the one exception.
- **Areas:** implementation, tests and documentation (the affected feature
  READMEs).
- **Rationale:** The registry already holds the facts, and the inspector edit
  path already uses them. The create paths keep three more copies, and one of
  them has drifted. This plan derives at runtime from the projection that is
  already generated, instead of adding another generated table. That removes
  the copies without adding a generator output. A typed target makes "member
  versus record picker" a checked union instead of a string comparison.
- **Long-term benefit:** A new reference field, target domain or surface
  reaches every picker with no client edit. Pickers on the create and edit
  paths cannot diverge.
- **Compatibility and migration:** Client only, with no wire or contract
  change. Visible changes:
  - Evidence create gains an owner member picker. This fixes the defect.
  - The contextual `records` picker narrows from every view to the
    registry's targets. W-07 confirms this is identical for every current
    field, or records each difference as a fix.
- **Risk if left:** Each new reference field needs edits in up to eight
  places. A missed edit silently drops a picker, as happened to the Evidence
  owner.
- **Done when:**
  - `git grep` finds no `referenceViews` and no `coordinationReferenceView`.
  - A registry-derived node test passes. For every create-writable reference
    field rendered by an ordinary, coordination, contextual or anchored
    Evidence create flow, it asserts that the offered target equals the
    registry's target limited to discovered surfaces.
  - The boundary test rejects a planted sentinel and a planted literal
    comparison.
  - A browser row shows the Evidence owner picker.
  - Affected workbook rows pass.

### G-2. Criteria outside every claim manifest

- **Remediation:**
  1. Under D-3, add a `Claim: <profile_id>` line under every criterion,
     taken from its current manifest. The 106 take the D-5 table.
  2. Rewrite §9.0 so that each manifest states a prerequisite, a requirement
     selector `profile:<id>` and a criterion selector `claim:<id>`, and
     delete the range lists.
  3. Under D-4, add §9.0.7 Network Flow Activity: prerequisite Base,
     `profile:network_flow_activity`, `claim:network_flow_activity`, and the
     claim of NF-REQ-179. Add AC-649 as its aggregate gate.
  4. Reword AC-627 as D-5 states.
  5. Rewrite the gate paragraph after AC-231 for the selector form.
  6. Move AC-444 to AC-462 and AC-619 to AC-648 out of §9.4 under headings
     that name their claim. Identifiers do not change.
  7. Update the Core 00 §4.2 `network_flow_activity` row to point at §9.0.7.
- **Areas:** specification and documentation (Appendix F §F.6).
- **Rationale:** Membership lists live far from where criteria are added, and
  that is why 106 fell outside them. A line on the criterion is written when
  the criterion is written. It can name a lettered criterion, and it cannot
  place a criterion in two claims. This matches the requirement side, where
  `Profiles:` already selects requirements.
- **Long-term benefit:** A claim can no longer silently exclude new criteria,
  and the checker of D-6 can prove that every criterion has exactly one
  claim. Adding a profile means one manifest section and one gate.
- **Compatibility and migration:** Specification only. Criterion identifiers
  are unchanged, so test titles and catalog rows that name them stay valid.
  Base, Import and Incident Portability claims gain required criteria, all of
  which already have passing rows or are covered under G-3. AC-627's
  measurement contract stays the same, because every profile claimed is one
  instance of the reworded condition.
- **Risk if left:** A Base claim can pass without 81 of its criteria, and a
  Network Flow claim requires none of the Core criteria that exercise it.
- **Done when:**
  - The checker reports that every criterion has exactly one `Claim:` line
    naming a manifest that exists.
  - No range list remains in §9.0.
  - §9.0.7 and AC-649 are adopted.
  - The D-5 table is adopted.
  - §F.6 is regenerated.
  - Core 00 records the adoption.

### G-3. Traceability stated twice and inconsistently

- **Remediation:**
  1. Under D-2, merge every `Verifies:` pair into the requirement trailer as
     a union, so no pair is lost. Remove aggregate gates from trailers,
     because `Profiles:` implies them. Delete the `Verifies:` lines in
     Core 04 and Core 05.
  2. The 33 cross-document trailers stay as they are.
  3. SF-6: apply D-7 to each of the ten requirements. Name the requirements
     verified by each of the nine criteria that lacks a `Verifies` line.
     Their Appendix F rows show that seven already appear in trailers. A
     criterion that verifies nothing is reworded or retired, and retired
     identifiers are not reused.
  4. SF-9: state each requirement's profiles and criteria once. A
     contract-owner matrix row is the statement for a matrix-declared
     requirement, as Core 00 §5.2 requires. A block trailer is the statement
     for a block-declared one. The duplicate goes after a union merge.
     Reduce the REQ-03-309 trailer to identifiers.
  5. Amend Core 00 §5.2 to name the single statements: requirement trailers
     and `Claim:` lines. It also names the generated Appendix F and the spec
     checker.
  6. Under D-6, add the checker.
     - Location: `tools/docs/spec-trace.mjs`, run by `make lint-markdown`.
     - It reads the four requirement declaration shapes recorded in the
       archived tracker's G-S5 entry.
     - It enforces trailer completeness, unknown identifiers across all
       documents of the set, no gate IDs in trailers, every non-gate
       criterion named by at least one trailer, one `Claim:` line per
       criterion, and Appendix F equal to its projection.
     - A public target regenerates §F.4 to §F.6 between fixed markers.
- **Areas:** specification, documentation, tooling, and the repository
  procedure (`AGENTS.md`).
- **Rationale:** Two hand-kept copies of the same relation disagreed on 2,062
  pairs, and Appendix F was a third copy. Making the requirement side
  authoritative matches every other document of the set. It needs no
  subsystem version bump and keeps the cross-document links where they are.
  The criterion side's extra pairs survive the union merge. Core 00 §5.2
  already provides for a spec checker.
- **Long-term benefit:** One fact, one place, mechanically checked. Appendix F
  can no longer drift, and coverage holes such as SF-6 fail the lint as soon
  as they appear.
- **Compatibility and migration:** Specification and documentation only, plus
  one documentation tool. No product test, generator or release artifact
  reads any of it. The union merge can carry over-broad pairs from
  `Verifies:` ranges. Those pairs remain correct as navigation and can be
  narrowed later one at a time.
- **Risk if left:** Readers trust one side and miss the other. Requirements
  with no criterion (SF-6) stay invisible. Each adoption needs another
  one-off Appendix F refresh.
- **Done when:**
  - The checker reports zero findings in enforce mode.
  - No `Verifies:` line remains in Core 04 or Core 05.
  - Each SF-6 item has its D-7 outcome adopted.
  - The thirteen SF-9 duplicates are single statements.
  - §F.7 is folded in.
  - `make lint-markdown` passes.
  - Core 00 records the adoption.
  - The checker's own test row passes.

### G-4. Seeded groups follow identifier order

- **Remediation (D-8 adopted):**
  1. W-13 measures first.
  2. Draft an NF companion amendment for contract major 11:
     - add a sort token for workspace table order to Table 13-F, admitted in
       requests but not offered as a column sort;
     - define its term in the next `effective_sort` algorithm version;
     - make the NF-REQ-054g seeded sort that token;
     - state in NF-REQ-054c that groups appear in workspace order;
     - correct Table 17-B3 to `.v3`;
     - set NF-REQ-181 to 11.0.0, with state 7 unchanged.
  3. Update the Extensions pin (EXT-REQ-170) and its version, and the
     Core 00 §4.2 row, in the same adoption.
  4. Contracts: give new IDs to the affected schemas (sort, rows query
     request, continuation, result) and update `routes.v1.json` and the
     recognition fragment.
  5. Server: rank-order through `unnest(table_ids) WITH ORDINALITY`, following
     `IterateRowsForTables`. The keyset derives rank from the cursor's
     already-bound ordered `table_ids`, so the cursor position keeps its
     members.
  6. Client: send the token.
  7. Tests use a fixture whose identifier order differs from creation order.
- **Remediation (D-8 declined):**
  1. NF patch 10.1.1 adds an informative note to NF-REQ-054g stating why
     identifier order is kept, and corrects Table 17-B3.
  2. The paired Extensions pin bump and Core 00 row follow. No code changes.
- **Areas:**
  - Specification: NF, Extensions and Core 00.
  - Contracts.
  - Implementation: server and client.
  - Tests, including the visual golden.
- **Rationale:** Workspace order is the order a user sees everywhere else,
  including the over-limit scope chunks of this same feature. A server sort
  is the only correct place for it, because the client cannot reorder paged
  groups. A token makes the order a general capability of `nf.rows.query`, not
  a seeded special case. Relying on time-ordered identifiers would tie
  behavior to the identifier format.
- **Long-term benefit:** One table order across Network Analysis. Later
  multi-table views can reuse the token.
- **Compatibility and migration:**
  - The NF contract major goes from 10 to 11, and new schema IDs reach API
    callers.
  - The packaged client ships with the server. No persisted state changes and
    there is no DDL. If W-13 shows an index is needed, the item stops for
    authorization.
  - The Extensions minimum NF major moves.
  - The Extensions integrity artifact changes because its descriptor inputs
    change. This is expected and listed.
- **Risk if left:** Group order looks arbitrary and differs from the tab
  strip. Tests and golden comments encode a workaround.
- **Done when:**
  - The adoption is recorded in NF, Extensions and Core 00.
  - `make generate` leaves no diff.
  - The Go seeded test proves workspace order with a fixture whose
    identifier order differs from creation order.
  - A continuation across a group boundary returns no duplicate and no gap.
  - The W-13 plan row stays within the measured bound.
  - NF-AC-128 and AC-645 to AC-646 rows pass.
  - The seeded golden shows matches in two tables in workspace order.

### G-5a. AC-639 row rewrites the read model

- **Remediation:**
  1. Draft a testing-harness NLSpec amendment in a handoff draft. It adds a
     fixture route,
     `POST /api/v1/test/incidents/{incident_id}/evidence/{record_id}/custody-state`,
     with a closed `cartulary.test.evidence_custody_fault.v1` body. The body
     admits only legal lifecycle values that violate the REQ-02-190 bridge.
     The route has the same enablement, token and origin predicates as other
     test routes, and exists only in the harness build.
  2. Implement it in one Evidence-owned harness control function, registered
     as an owner test-route contribution in `server_profile_harness.go`.
  3. The Go integration test calls the same function in place of its raw
     `UPDATE`.
  4. The browser row drops `installOwnedRoute` and covers AC-639 end to end:
     - the message and disabled controls;
     - a preview request that returns `409 evidence_access_unavailable` with
       `evidence_inconsistent`;
     - a lifecycle edit to Available through the inspector;
     - preview and download succeeding afterwards.
- **Areas:** specification (TH NLSpec), implementation (harness build only)
  and tests.
- **Rationale:** No product path can produce the state, by design, so a
  harness fault is the honest source. It gives the browser one consistent
  world in which the server agrees with what the client renders. Defining the
  state once and owning it in Evidence means the Go and browser tests inject
  the same thing.
- **Long-term benefit:** AC-639 is proven in the browser, not only rendered.
  If O-1 ever adds a clear action, the row can switch to it without changing
  its assertions.
- **Compatibility and migration:** No production change. The route is
  compiled only with `cartulary_harness`.
- **Risk if left:** A client that rendered the state from a different field,
  or a server that stopped failing closed, would still pass the browser row.
- **Done when:**
  - The TH amendment is adopted.
  - The row passes without any response rewrite.
  - The Go test uses the shared function.
  - The production build's route inventory lacks the route, checked by the
    existing test-route boundary rows.
  - `make lint CHECK=go` passes.

### G-5b. AC-646 row rewrites the effective limit

- **Remediation:**
  1. W-19 measures the cost of one minimal import in the claimed stack.
  2. If limit + 1 imports cost at most 30 s, the row reads
     `effective_limits["network_flow.max_selected_tables_per_query"]` from
     `/source-profiles` and imports that many tables plus one. It places the
     match only in the last table in workspace order and asserts the scope
     copy from the read limit. No constant 16 appears in the test.
  3. Otherwise, add a declared `config_overrides` member to browser runtime
     profiles in `execution_topology_manifest.json`. It is projected to
     environment by `start-web-e2e.sh` and checked by
     `browser-runtime-profile.mjs`. Add one profile that claims Network Flow
     with a limit of 2.
- **Areas:** tests. The fallback adds harness tooling and topology.
- **Rationale:** The first option exercises the shipped default with no
  harness change. The fallback turns configuration into data, so later
  limit-dependent rows need no new code path.
- **Long-term benefit:** The row fails if the server's limit and the client's
  reading of it diverge, which the rewrite hid.
- **Compatibility and migration:** None for the product. The fallback adds
  one cohort, with its own server and Postgres cluster.
- **Risk if left:** The row tests a limit that no server applies.
- **Done when:**
  - The row passes with no response rewrite.
  - Its run time is recorded against the budget.
  - For the fallback: `make source-check CHECK=schema|catalog|generated`,
    `make lint CHECK=shell` and the browser runtime-profile tests pass.

## 6. Workstreams

| WS | Purpose | Gaps | Depends on | Main risk | Exit |
| --- | --- | --- | --- | --- | --- |
| WS-0 | Decisions and baseline | all | none | Decisions delayed | D-1 to D-10 recorded, baseline counts in section 14 |
| WS-A | Registry-derived pickers | G-1 | D-1 | Picker behavior change breaks rows | Section 5 G-1 done-when, committed |
| WS-B | Single-statement traceability and claims | G-2, G-3 | D-2 to D-7 | Mass edit errors | Checker zero in enforce mode, adoption recorded, committed |
| WS-C | Workspace-ordered seeded results | G-4 | D-8, W-13, WS-B adoption commit (Core 00 serialization) | Query plan regression; version ripple | Section 5 G-4 done-when, committed |
| WS-D | Honest fixtures for two browser rows | G-5a, G-5b | D-9, D-10, TH adoption | Route escapes into production | Both rows pass without rewrite, committed |
| WS-E | Validation and handoff | all | WS-A to WS-D | Late interaction failure | Section 13 all true |

WS-A, the WS-B drafting, W-13 and W-19 are independent and can overlap.
Only one harness run is live at a time. WS-B and WS-C both edit the Core 00
ledger and §4.2, so their adoptions are committed one after the other, WS-B
first, so that the checker also validates the WS-C Core edits.

## 7. Phases

### Phase 0: decisions and baseline

- **Items:** W-01, W-02.
- **Exit:** every decision answered, or deferred with the work it blocks
  named; baseline counts and the picker inventory recorded in section 14.2;
  `make lint-markdown` passes; this tracker committed.

### Phase 1: independent changes and drafts

- **Items:** WS-A (W-03 to W-08); W-09 in report mode; W-10 drafts; W-13;
  W-19 measurement.
- **Exit:**
  - WS-A meets G-1's done-when and is committed.
  - The proposed blocks are placed and the owner has been asked.
  - The checker's report-mode counts equal the W-02 baseline.
  - The W-13 and W-19 results are recorded, and D-8 and D-10 are confirmed
    against them.

### Phase 2: specification adoption and mechanical cleanup

- **Items:** W-11, W-12; the G-5b row change (W-19).
- **Exit:**
  - The checker reports zero findings in enforce mode.
  - Core 00 records the adoption.
  - Appendix F is regenerated.
  - The G-5b row passes.
  - WS-B is committed.

### Phase 3: contract major and harness route

- **Items:** W-14 to W-18 (or the W-14 patch alternative); W-20.
- **Exit:** G-4 and G-5a done-when met; the NF, Extensions, TH and Core 00
  adoptions recorded; committed.

### Phase 4: validation and handoff

- **Items:** W-21 to W-23.
- **Exit:** section 13 all true with evidence; the owner asked whether to
  archive this tracker.

## 8. Work items

### WS-0

- **W-01. Record decisions.** Ask D-1 to D-10 and record the answers in
  section 14.1. Record the D-5 table as the owner amends it.
- **W-02. Baseline.**
  - With a scratchpad script, record the traceability counts of section 3.3
    and the 106 unlisted criteria. These are the checker's acceptance oracle.
  - Record, for each surface and create flow, the picker offered for each
    create-writable reference field. W-07 compares against this.
  - Record the current seeded order on the W-18 fixture.

### WS-A (G-1)

Read `apps/web/src/workbook` READMEs and the test-operations skill first.

- **W-03. Shared target.**
  - Add `getReferencePickerTarget` and its type to
    `packages/view-contracts/src/references.ts`.
  - Add a workbook adapter that limits record targets to discovered surfaces.
  - `WorkbookReferenceSelection.sources()` uses it.
- **W-04. Remove the copies.**
  - Remove `referenceViews` from `ordinaryCreateContract.ts:37` and from the
    six contributions.
  - `OrdinaryCreateControl.tsx` uses W-03.
  - Delete `coordinationCreateModel.ts:83-103` and update its eight call
    sites.
  - Replace the `contextualReferenceKind` kinds and the
    `ContextualReferenceControl.tsx:170-182` view list with the target.
- **W-05. Typed target (D-1).** Pickers, `createWorkbookAuthoringReader`,
  `useWorkbookAuthoringInventory`, `workbookReferenceReader` and
  `WorkbookReferenceControl` take the union. Remove the sentinel.
- **W-06. Identity kind.** The anchored Evidence checks read `identityKind`.
  Review `partyLinkModel.ts:79`, and keep it only if it checks a declared pair
  contract and not a picker choice.
- **W-07. Tests.**
  - Add the registry-derived node test from G-1's done-when.
  - Extend `inspectorFeatureKeyBoundary.node.test.ts` with the sentinel and
    literal bans, including a planted-violation fixture.
  - Update `coordinationCreateAuthoring.test.tsx:209`.
  - Add an Evidence create vitest and a browser row for the owner picker.
  - Compare pickers with the W-02 inventory, and record each difference as
    a fix.
  - Catalog any new tests in `web.workbook`. New `.ts` files go in
    `tools/frontend_source_ownership.json`.
- **W-08. Documentation.** Update the file tables in the coordination,
  ordinary and evidence feature READMEs. `git grep` that no README names a
  deleted symbol.

### WS-B (G-2, G-3)

- **W-09. Spec checker (D-6).**
  1. Write `tools/docs/spec-trace.mjs` with fixtures for each declaration
     shape and each finding class.
  2. Add the report and enforce modes and the Appendix F regeneration mode.
  3. Wire it into `lint-markdown` through the authored task-surface input,
     then regenerate.
  4. Propose this AGENTS.md sentence to the owner: "Documentation tooling
     under `tools/docs/` may read and regenerate `docs/`; it runs only from
     documentation Make targets, and no test, generator, runtime metadata,
     conformance or release evidence may run it or read its output."
  5. Start in report mode and compare with W-02.
- **W-10. Proposed blocks.**
  - Core 00 §5.2: the single statements, the generated Appendix F and the
    checker.
  - Core 04 §9.0: the selector form, §9.0.7, AC-649, the gate paragraph,
    AC-627's wording and the §9 heading moves.
  - Appendix F §F.3: generated, §F.7 folded in.
  - The D-5 table and the D-7 dispositions.
  - Ask the owner unit by unit.
- **W-11. Mechanical application (after adoption).** Scripted. Each step is
  checked by the checker and by counts recorded in section 14.2.
  1. Union-merge `Verifies:` pairs into trailers. Strip gate IDs. Delete the
     `Verifies:` lines.
  2. Add the `Claim:` lines and delete the range lists.
  3. Apply the D-7 and SF-9 single statements and the REQ-03-309 trailer
     fix. Move the §9.4 criteria under their claim headings.
  4. Add the Core 00 §1 paragraph, ledger row and later-records cells.
  5. `make lint-markdown`.
- **W-12. Appendix F.** Regenerate §F.4 to §F.6, fold §F.7 in, and switch the
  checker to enforce mode. `make lint-markdown`, plus the checker's test row.

### WS-C (G-4)

- **W-13. Measure.**
  - Add a plan row modeled on `related_record_plan_test.go`
    (`EXPLAIN (ANALYZE, BUFFERS)`) for the rank-ordered seeded query and the
    current query, on the largest NF integration fixture.
  - Pass means no sequential scan of `network_flow_rows`, the same index
    access as the current plan, and shared buffers at most twice the
    current figure.
  - Record both plans. If an index would be needed, stop and ask.
- **W-14. Amendment.**
  - Draft the NF companion (handoff draft), the Extensions pin and version,
    and the Core 00 §4.2 row, as G-4 states.
  - For the declined case, draft the 10.1.1 patch instead.
  - Adopt them together and record in Core 00.
- **W-15. Contracts.**
  - New schema IDs in `contracts/network-flow`, `routes.v1.json` and the
    recognition fragment.
  - `make generate`, `make source-check CHECK=schema|generated|catalog`.
  - List the expected Extensions integrity differences.
- **W-16. Server.**
  - Rank term in `query_sql.go` through the ordinality join.
  - Keyset comparator with the derived rank.
  - Keep the ranks at `table_query_application.go:250`.
- **W-17. Client.**
  - Send the new sort token at `networkAnalysisSeededQuery.ts:119-133`.
  - Generated types follow.
  - Check whether Design states a group order, and update it if so.
- **W-18. Tests.**
  - Rewrite `seeded_entry_rows_integration_test.go:126-132` for workspace
    order, on a fixture whose identifier order differs from creation order.
  - Add a continuation across a group boundary.
  - Update the NF-AC-128 and AC-645 rows.
  - Seeded golden with matches in two tables, following the visual golden
    maintenance guide.

### WS-D (G-5)

- **W-19. AC-646 limit row (D-10).**
  1. Read the per-import time from existing claimed-stack run records.
  2. Apply the chosen option from G-5b and remove the rewrite.
  3. For the fallback, also update the topology, the runtime-profile checks,
     the `start-web-e2e.sh` branch and the schema enum, then regenerate.
- **W-20. AC-639 custody fault (D-9).**
  1. Draft and adopt the TH amendment.
  2. Add the Evidence harness control function and the route contribution.
  3. Switch the Go test to the function and rewrite the browser row.
  4. Confirm the route is absent from the production build through the
     test-route boundary rows (`make harness-contract SUITE=runtime-boundary`
     if task-guide selects it).

### WS-E

- **W-21. Validation.**
  1. Size with `make test-affected TARGET=check JSON=1`.
  2. Run the affected rows and browser suites by row.
  3. Run one `make check` after the last source change.
- **W-22. Documentation.**
  - Update READMEs whose file tables changed.
  - Add an Appendix E note if verification debt remains.
  - Record the final state here.
- **W-23. Completion.** Walk section 13 and record each item with evidence.
  Ask the owner about archiving.

## 9. Sequencing

```text
Phase 0  W-01 ─ W-02
Phase 1  WS-A: W-03 → W-04 → W-05 → W-06 → W-07 → W-08 → commit
         WS-B: W-09 (report) ─ W-10 (drafts, ask)
         WS-C: W-13            WS-D: W-19 measurement
Phase 2  WS-B: adoption → W-11 → W-12 → commit      WS-D: W-19 row
Phase 3  WS-C: W-14 → W-15 → W-16 → W-17 → W-18 → commit
         WS-D: W-20 (after TH adoption) → commit
Phase 4  W-21 → W-22 → W-23
```

## 10. Verification plan

Use `make task-guide OWNER=<owner> DETAIL=rows` to find rows. Run the
smallest covering rows first, then owner slices. Investigate a failure before
re-running it.

| Workstream | Checks |
| --- | --- |
| WS-A | `make lint CHECK=types`, `CHECK=frontend`; `web.workbook` and `module.evidence` rows for the changed files; the boundary node test; affected browser rows by row |
| WS-B | Checker fixture tests (`make lint CHECK=scripts` and its catalog row); `make lint-markdown` in report mode, then in enforce mode |
| WS-C | `make generate` twice with no diff; `make source-check CHECK=schema`, `CHECK=generated`, `CHECK=catalog`; `make lint CHECK=go`; `module.networkflow` and `module.extensions` slices; the W-13 plan row; claimed browser rows; visual update and two validation runs |
| WS-D | `make lint CHECK=go`; Evidence and NF rows; test-route boundary rows; fallback adds `make lint CHECK=shell` and the schema, catalog and generated checks |
| WS-E | `make test-affected`; affected suites; one `make check` |

`make ci` and `make release-check` are not run.

## 11. Compatibility summary

| Change | Who sees it | Migration |
| --- | --- | --- |
| Registry-derived pickers | Workbook users: Evidence owner picker added; contextual record picker limited to registry targets | None |
| Traceability and claim lines | Spec readers; claimants gain required criteria | None; identifiers stable |
| Network Flow manifest and AC-649 | Network Flow claimants | None |
| NF contract major 11 | `nf.rows.query` API callers; Extensions pin | New schema IDs; no persisted state; no DDL |
| Custody fault route | Harness build only | None |
| AC-646 row | Browser suite time, or one more cohort under the fallback | None |

## 12. Risk register

| ID | Risk | Likelihood | Impact | Mitigation |
| --- | --- | --- | --- | --- |
| R-1 | Mass spec edits introduce errors | Medium | High | Scripted, checked by the checker and by recorded counts; owner approves rule and counts |
| R-2 | Union merge keeps over-broad pairs | High | Low | Recorded; correct as navigation; narrowed one at a time later |
| R-3 | The checker becomes a product dependency | Low | Medium | AGENTS.md rule; not in `make check`; no row reads its output |
| R-4 | NF major ripples through Extensions integrity and pins | Medium | Medium | One coordinated adoption; expected differences listed before generating |
| R-5 | Rank ordering regresses the query plan | Medium | Medium | W-13 gate; declined path ready |
| R-6 | Test route reaches a production build | Low | High | Build tag, token and origin guards; boundary rows |
| R-7 | Limit + 1 imports slow the browser suite | Medium | Low | W-19 gate; fallback ready |
| R-8 | Picker changes break existing rows | Medium | Medium | W-02 inventory comparison; affected rows |
| R-9 | Another session edits Core 00 or Core 04 meanwhile | Medium | Medium | Check `git status` and `git log` before each adoption; serialize adoptions |
| R-10 | Moving §9 criteria breaks section references | Low | Low | `git grep` section references before moving; identifiers stable |

## 13. Completion criteria

1. No production client code chooses a reference picker from a field key or
   a reference contract literal. The boundary test enforces this, and the
   Evidence owner picker renders.
2. Every Core requirement states its profiles and criteria once. Every
   non-gate criterion is named by a trailer. No `Verifies:` line remains,
   unless D-2 chose otherwise.
3. Every criterion has exactly one `Claim:` line. §9.0 has no range list.
   §9.0.7 and AC-649 are adopted, and AC-627 and AC-643 to AC-647 are claimed.
4. Appendix F is generated. The checker passes in enforce mode inside
   `make lint-markdown`.
5. Each SF-6 item has an adopted D-7 outcome, and each SF-9 item is a single
   statement.
6. The seeded order matches D-8, and its tests prove the chosen order on a
   fixture whose identifier order differs from creation order. NF, Extensions
   and Core 00 versions agree, and `make generate` is clean.
7. Neither the AC-639 row nor the AC-646 row rewrites a server response,
   unless a decision kept one.
8. Core 00 records every adoption.
9. One `make check` passes after the last source change, and section 14 is
   complete.

## 14. Ledger

### 14.1 Decisions

| ID | Outcome | Date | Recorded by |
| --- | --- | --- | --- |
| D-1 | Accepted as written: registry-derived pickers and a typed picker target | 2026-12-04 | Owner, "accept the recommended decisions as written" |
| D-2 | Accepted as written: requirement trailers are the single coverage statement | 2026-12-04 | Owner, same answer |
| D-3 | Accepted as written: one `Claim:` line per criterion, no range lists | 2026-12-04 | Owner, same answer |
| D-4 | Accepted as written: Core 04 §9.0.7 and gate AC-649 | 2026-12-04 | Owner, same answer |
| D-5 | Accepted as written: section 3.2's headings decide, with the stated exceptions for AC-627, AC-643 to AC-647 and AC-440 | 2026-12-04 | Owner, same answer |
| D-6 | Accepted as written: spec checker in `make lint-markdown`, generated Appendix F, §F.7 folded in, and the W-09 AGENTS.md sentence | 2026-12-04 | Owner, same answer |
| D-7 | Procedure accepted. Each of the ten outcomes is drafted with a recommendation in W-10 and adopted item by item | 2026-12-04 | Owner, same answer |
| D-8 | Accepted as written: workspace order in NF contract major 11, if W-13 passes | 2026-12-04 | Owner, same answer |
| D-9 | Accepted as written: Evidence custody fault route under a TH amendment | 2026-12-04 | Owner, same answer |
| D-10 | Accepted as written: limit + 1 tables if W-19 shows at most 30 s, otherwise the config-override fallback | 2026-12-04 | Owner, same answer |

Accepting a decision settles the approach. Each specification change still
goes through its proposed block and its own adoption approval (section 2).

### 14.2 Work log

| Date | Item | Change | Commands and results | Run root | Deviation |
| --- | --- | --- | --- | --- | --- |
| 2026-12-04 | Planning | Tracker written from research on `67b299712` | `make lint-markdown` | | |
| 2026-12-04 | W-01 | D-1 to D-10 recorded in section 14.1 | None (owner answer) | | D-5 needed no amendment table: the owner accepted it as written |
| 2026-12-04 | W-02 traceability | Scratchpad `trace.py` over `docs/spec` at `67b299712` (no specification change since). 1,563 requirements, 650 criteria, 544 in a claim manifest. The section 3.3 counts reproduce. The 106 criteria in no manifest are AC-151A, AC-264A to AC-264C, AC-467A, AC-475 to AC-479, AC-480A, AC-509 to AC-544, AC-552, AC-553, AC-568 to AC-618, AC-627 and AC-643 to AC-647. This list is the W-09 acceptance oracle | `python3 trace.py` (scratchpad): `requirements: 1563 criteria: 650 listed: 544 unlisted: 106` | | None |
| 2026-12-04 | W-02 picker inventory | 36 create-writable reference fields across all surfaces, 34 registered. The two unregistered ones are `assessment.subject_ref` and `assessment.assessor`, served by the Assessments owner's own pickers and outside the four create flows. Old-table differences: `evidence.owner_user_id` had no picker; the contextual `records` picker offered every view contract; the entity Party fields matched by `fieldKey.endsWith("_party_ids")`; "any record" pickers listed surfaces in table order | Scratchpad `picker_inventory.py` over the generated projection | | None |
| 2026-12-04 | W-02 seeded order | Not recorded yet. The W-18 fixture, whose identifier order differs from creation order, does not exist until WS-C. Section 3.4 records the current rule (identifier order) | | | Moved into WS-C: W-18 records the fixture's order under the current code before W-16 changes it |
| 2026-12-04 | W-03 to W-06 | `getReferencePickerTarget` and `referencePickerSources` in `packages/view-contracts/src/references.ts`, with record surfaces in workbook order. The typed `ReferencePickerTarget` and `ReferencePickerSource` replace the `"incident_members"` sentinel in the pickers, `createWorkbookAuthoringReader`, `useWorkbookAuthoringInventory`, `workbookReferenceReader`, `WorkbookReferenceSelection` and `WorkbookReferenceControl`. Requests carry `source`; a member selection has `viewSchemaId: null`. `referenceViews` is gone from the ordinary contract and its six contributions, and `coordinationReferenceView` from the coordination model. `contextualReferenceKind` became `contextualReferenceTarget`. The anchored Evidence form, owner and model read `identityKind`, so the Evidence owner gets a member picker there too. `RelatedEvidencePartyControl.tsx` was renamed `RelatedEvidenceReferenceControl.tsx` (ownership manifest updated). `partyLinkModel.ts` now checks the registry identity kind instead of a contract literal | `make format`: pass; `make lint CHECK=types`: pass; `make lint CHECK=frontend`: pass (Biome checked 1,780 files) | `20261204T135721Z-p586877`, `20261204T135745Z-p587136` | W-03 has no separate adapter. `useWorkbookAuthoringInventory` limits the target to discovered surfaces and keeps the target's workbook order, not discovery order. `partyLinkModel.ts:79` compared a pair's declared reference field, not a picker choice; it now asks the registry for identity kind `party`, so no contract literal remains |
| 2026-12-04 | W-07 | New tests: a picker-target test in `references.node.test.ts`; a registry-derived ordinary test that opens every create-writable reference field on every ordinary surface and checks that the read source and surface list equal the registry target limited to discovered surfaces; an anchored Evidence test for the Owner member picker; a model test that every create-writable reference field of every contextual and coordination target gets the registry target, and that the coordination owner retains labels for exactly those fields; a browser row `module.workbook.browser.ordinary_evidence_owner_picker` that chooses the Evidence owner through the picker and checks the request and the saved row; a boundary rule with planted fixtures in `inspectorFeatureKeyBoundary.node.test.ts` that rejects the `"incident_members"` literal, the `referenceViews` name, and any equality or `switch` comparison of `directReferenceContractId` with a string literal. Five titles added to existing catalog rows, one browser row added. Stale request-shape assertions fixed in six test files | `make test-slice SUITE=frontend-unit`: 12 of 15 units passed. Three rows failed on assertions still expecting the old request and snapshot shapes, and the four new tests were `skipped` because they were not cataloged. After fixing and cataloging: the six affected `web.workbook` rows, `web.workbook.regression.contextual_task_decision_discovery` and `package.view_contracts.frontend_unit.references` pass, with every new test reported `passed`. `make generate`, `make source-check CHECK=catalog` and `CHECK=generated`: pass. Browser: the 39 `module.workbook` rows of the specs that drive these pickers ran; 38 passed, including the new owner-picker row. `reference_target_eligibility` failed, see the next row. The six rows of other owners whose specs drive these pickers (`harness.browser`, `module.assessments`, `module.entities`, `module.evidence`, `module.parties`, `module.tasksdecisions`) pass | `20261204T135138Z-p562255` (suite), `20261204T135456Z-p578362`, `20261204T135504Z-p579056`, `20261204T140243Z-p610655`, `20261204T135759Z-p587518` (browser), `20261204T140252Z-p611188` to `20261204T140457Z-p629947` (other owners) | The comparison with the W-02 inventory found only the expected differences, all now fixed: the Evidence owner picker; the contextual `records` picker narrowed to the registry's 17 record surfaces; "any record" pickers now open on Timeline, the first surface in workbook order. `git grep referenceViews` matches only the boundary rule and its fixtures |
| 2026-12-04 | Pre-existing failure | `module.workbook.browser.reference_target_eligibility` (`workbook-inspector-edit.spec.ts:2100`) expects a fresh link to a merged-away Host to succeed. The server answers `invalid_value` on `task.linked_record_ids`, as REQ-02-273 requires since `ecf69042b`. The client sent the action the test expects, so the picker change does not cause it. The last pass was 2026-12-03 15:56 UTC, before that commit | Trace response body in the browser run | `20261204T135759Z-p587518` | Outside G-1. Flagged as a separate task to bring the test to REQ-02-273 |
| 2026-12-04 | W-08 | Evidence README file table and picker paragraph; ordinary, coordination, services and components READMEs describe registry-derived targets | `git grep` finds no README naming `RelatedEvidencePartyControl`, `referenceViews`, `coordinationReferenceView` or `contextualReferenceKind` | | None |
