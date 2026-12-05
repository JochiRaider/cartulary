# Closure follow-on remediation tracker

Status: planned 2026-12-04 against `main` at `67b299712`. Decisions D-1 to
D-10 accepted on 2026-12-04, and D-11 adopted with T1. Phase 0 and WS-A
committed in `5ff35ce45`; the W-02 seeded order moved into W-18. Phase 1
done: W-13 and W-19 measured, D-8 and D-10 confirmed, W-09 done, and T1 to T7
adopted on 2026-12-04 with Base and Import as the Network Flow Activity
prerequisite. Phase 2 done: W-11, W-12 and the G-5b row, with Testing
Harness companion C-1 and the §5.2 union rule adopted on 2026-12-04, and
the Phase 1 remainder and Phase 2 committed together as WS-B (`ee625c4a9`).
Phase 3: W-14 and the W-20 amendment done: companions C-3 to C-7 adopted on
2026-12-04 with the recommended answers to Q-1 to Q-4 and applied
(Network Flow 11.0.0, Extensions 0.14.11, Core statements, Testing Harness
§12.2.10). W-15 to W-18 done, with the seeded golden refreshed and validated
twice. C-7a, C-7b, C-6a and C-4a adopted on 2026-12-04 ("All four") and
applied, including Network Flow 11.0.1. W-20 done: the AC-639 row passes
without a response rewrite. Phase 3 committed in `bca1c2dd5`, and the C-7b
follow-on in `4f895465c`. Phase 4 done: W-21 passed one `make check` after
the last source change, and `beyond-check` failed only on two rows that
predate this work, one of them fixed; W-22 changed no README and drafted
Appendix E.1.6, adopted on 2026-12-04 ("Adopt it") as closure follow-on
unit E1; W-23 found every section 13 statement true. The owner keeps this
tracker and the companion drafts in `docs/handoffs/` ("Keep in handoffs").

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
| D-11 | Trailer of a requirement verified only through its profile gate | Write `Verified by: profile gate`. The checker reads the token as "no direct criterion" and Appendix F §F.4 shows it. Found by W-09: 79 requirements name only aggregate gates, and 68 of them would have an empty `Verified by:` after the union merge removes gates. | Omitting the line makes such a requirement indistinguishable from one with no trailer (SF-6). Keeping the gate identifier when it is the only entry states the gate twice, once through `Profiles:`, and both must change together. |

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
     `IterateRowsForTables`, and keep `network_flow_table_id = ANY(table_ids)`
     in the `WHERE` clause. W-13 showed that the join alone drops the table
     bound from the index condition and reads the whole incident. The keyset
     derives rank from the cursor's already-bound ordered `table_ids`, so the
     cursor position keeps its members.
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
  - Incident bundles: `incidentbundles` rejects Network Flow members exported
    at another major, so a major 11 destination rejects bundles exported at
    major 10 before publication. Found while drafting C-3 (question Q-1).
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
       reason `evidence_quarantined`, which the server selects for a
       quarantined lifecycle over an available blob (corrected while drafting
       C-7);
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
- **W-12. Appendix F.** Add the `<!-- spec-trace:F.n begin -->` and
  `<!-- spec-trace:F.n end -->` markers and the public regeneration target
  (moved here from W-09: the mode exists, and the target has nothing to
  rewrite until the markers do). Regenerate §F.4 to §F.6, fold §F.7 in, and
  switch the checker to enforce mode. `make lint-markdown`, plus the checker's
  test row.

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
| D-8 confirmation | W-13 passes with the table bound kept (section 14.2): workspace order holds, no index | 2026-12-04 | Measurement |
| D-10 confirmation | W-19 estimates about 20 s of imports at limit + 1: the first option holds | 2026-12-04 | Measurement |
| D-11 | Adopted with T1: a requirement verified only through its profile gate reads `Verified by: profile gate` | 2026-12-04 | Owner, "Yes, T1 to T7" |
| T1 to T7 | Adopted as placed and applied by W-11 and W-12 | 2026-12-04 | Owner, same answer |
| T3 prerequisite | Base and Import: §9.0.7 reads `prerequisite claim: Base, Import`, and AC-649 passes only when both claims pass | 2026-12-04 | Owner, "Base and import" |
| D-10 measured | The G-5b row measures about 29.8 s of imports at limit + 1 (section 14.2): within 30 s with no margin. The first option stands | 2026-12-04 | Measurement |
| C-1 | Adopted as drafted: REQ-608 admits the checker in `lint-markdown`, command ID `lint_markdown.v3`, and the TH-HARNESS-REQ-811 trailer gains AC-542. The separate public target is not used | 2026-12-04 | Owner, "Yes" |
| C-2 | Fourteen trailer pairs that name subsystem requirements recorded in the same draft file. Recommendation: Extensions and Network Flow Activity pairs with the Phase 3 D-8 unit, the TH pair with C-1, the Reporting pairs wait | 2026-12-04 | Settled except Reporting: the Extensions pairs applied with C-4 (Extensions 0.14.11), the Testing Harness pair with C-1, the Network Flow pairs retired (Q-2). The six Reporting pairs wait for a Reporting amendment; the proposed Appendix E.1.6 note records them (W-22) |
| Multi-requirement rows | Adopted: §5.2 states that a table row naming several requirements repeats the union of their statements, or `profile gate` when none names a criterion | 2026-12-04 | Owner, "Yes adopt the text" |
| C-3 to C-6 | Adopted: Network Flow 11.0.0 with the `network_flow_table_order` token, Extensions 0.14.11, the Core statements of the major, and the Network Flow identifier reconciliation | 2026-12-04 | Owner, "Yes, adopt C3 to C7" |
| C-7 | Adopted: Testing Harness Evidence custody fault fixture route | 2026-12-04 | Owner, same answer |
| Q-1 | Accepted: a major 11 destination rejects Network Flow members exported at major 10 | 2026-12-04 | Owner, same answer (recommendation) |
| Q-2 | Retired: the NF-REQ-182 and NF-REQ-224 pairs of C-2; the Network Flow document carries no trailers | 2026-12-04 | Owner, same answer (recommendation) |
| Q-3 | `target_table_schema_id`: text `network_flow_table.v3`, wire `network_flow_table.v2`, table object `network_flow.table.v3`. Recommendation taken: W-15 establishes what the member identifies before either side changes | 2026-12-04 | Closed: see Q-3 finding |
| Q-3 finding | W-15: the member names the approved-mapping target, and NF-REQ-042 digests it into `mapping_fingerprint_v2` (`UTF8(target_table_schema_id)`), which tables persist and bundles export. The wire value `cartulary.network_flow_table.v2` (`mapping-registry.v3.json`, `routes.v1.json`, `schemas.v5.json`) is therefore state: changing it changes every stored fingerprint. Recommendation: a Network Flow patch sets the three text rows (Table at NF line 1497, and the member tables at lines 1721 and 1737) to `cartulary.network_flow_table.v2`; no code change. Wire unchanged in Phase 3 | 2026-12-04 | Closed: C-6a adopted |
| Q-5 | TH §12.2.10 says "no other test writes Evidence custody state below the product boundaries". W-20 moved the AC-639 Go test to the control function, but about twenty other test sites still write Evidence lifecycle or blob state by SQL: `linkSeededBlob`, `updateEvidenceLifecycle` and `seedBlob` in `internal/modules/evidence`, `handle_state_test.go`, `lifecycle_test.go`, `quarantine_integration_test.go`, and seeds in `incidentbundles`, `links`, `recovery` and `revisions`. Most seed consistent states. Some persist states REQ-02-190 forbids that the fixture does not admit: `access_handle_integration_test.go:208` and `:215` link `available` Evidence to a `pending` or `failed` blob. Options: narrow the sentence to "no other test persists a state that violates REQ-02-190 below the product boundaries", widen the fixture's admitted values to every REQ-02-190 violation for the current blob, and move those seeds to it in a follow-on (recommended); or narrow the sentence only and record the remaining seeds as verification debt | 2026-12-04 | Closed: C-7b adopted; the seed count was understated, see C-7b survey |
| Q-4 | C-6 adopted with C-3 | 2026-12-04 | Owner, same answer (recommendation) |
| Q-6 | W-20 browser row: Workbook reads Evidence state from `evidence_grid_projection`, which only product writes refresh. Under §12.2.10 as adopted ("changes only the Evidence row's lifecycle state") the inspector renders `available` while preview and download refuse with `evidence_quarantined`, so the AC-639 row fails without a response rewrite. Drafted C-7a: the fixture also refreshes the record's grid projection row from the row in the same transaction, as product writes do. Recommendation: adopt C-7a. C-7b drafts Q-5 and C-6a drafts Q-3 | 2026-12-04 | Closed: C-7a adopted |
| C-4a | EXT-AC-064 still reads "Network Flow major 10/state 7"; C-4's table missed it. Proposed wording without a major. Adoption asked | 2026-12-04 | Closed: adopted |
| C-7a, C-7b, C-6a, C-4a | Adopted as drafted and applied: Testing Harness §12.2.10 (projection refresh, the REQ-02-190 test rule and the widened admitted values); Network Flow 11.0.1 (three `target_table_schema_id` rows, NF-REQ-181) with the §4.2 profile table and Extensions EXT-REQ-170 naming that version; EXT-AC-064 without a major, Extensions staying at 0.14.11; Core 00 §1 paragraph and ledger row | 2026-12-04 | Owner, "All four" |
| C-7b survey | The Q-5 note named two violating seeds. A full survey found 19 test sites that persist a REQ-02-190 violation on live Evidence below the product boundaries, listed in section 14.2 (C-7b survey). Three, the `linkSeededBlob` seeds, go through the fixture now. Of the 16 left, nine move or unlink the Blob under `available` Evidence, which the fixture cannot do, so each needs a consistent arrangement followed by the fixture; two of the nine are transient and unread. Seven write or insert the lifecycle directly. Deleted-Evidence cases are outside the rule (REQ-02-190: "For live Evidence") | 2026-12-04 | Closed: all 16 moved on 2026-12-04, see section 14.2 (C-7b follow-on) |
| E1 | Adopted: the W-22 note applied as Appendix E §E.1.6, with a Core 00 §1 paragraph and the ledger row "Closure follow-on Appendix E note" | 2026-12-04 | Owner, "Adopt it" |
| Archiving | Not archived: this tracker and the companion drafts stay in `docs/handoffs/` | 2026-12-04 | Owner, "Keep in handoffs" |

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
| 2026-12-04 | W-13 | Plan row `module.networkflow.integration.seeded_rows_plan_keeps_table_index_access_b87e583f99` (`seeded_rows_plan_test.go`; statements from `seeded_rows_plan_export_test.go`). `QueryRowsPage`'s statement construction moved unchanged into `rowsPageStatement` so the test plans the exact current statement. Fixture: one incident, 20 tables of 2,000 rows, a scope of the first 16, the seed endpoint in 8 rows of each table, `ANALYZE`, then `enable_seqscan = off` to show the plan a large row table gets. Current statement (identifier sort): `Bitmap Index Scan on network_flow_rows_direction_idx`, `Index Cond: incident_id AND network_flow_table_id = ANY(...)`, 32,000 index rows, endpoint filter on the heap, 6,441 shared buffers. Candidate (`unnest WITH ORDINALITY` join plus `network_flow_table_id = ANY($2)`, rank then default sort): the same index, the same index condition, 6,441 shared buffers, incremental sort presorted on rank. Both return the same 128 matches and a full page of 101. With sequential scans allowed, both plans scan the table (8,000 buffers): the fixture is small. D-8 holds, and no index is needed | `make lint CHECK=go`: pass. `make generate`, `make source-check CHECK=catalog` and `CHECK=generated`: pass. `make test-slice OWNER=module.networkflow ROWS=<row>`: pass. Plans captured by one run with a temporary failing assertion, then removed | `20261204T143904Z-p671780` (pass), `20261204T143936Z-p672659` (plan capture) | The first run used the join alone, as `IterateRowsForTables` does. Its plan read by `incident_id` only (`network_flow_rows_incident_default_keyset_idx`, 7,221 buffers against 6,441) and failed the same-index criterion. The candidate keeps the explicit table bound, and G-4 step 5 now says so. Neither plan uses an index for the endpoint filter; that is today's behavior and outside G-4 |
| 2026-12-04 | W-09 | Checker `tools/docs/spec-trace.mjs` with modules in `tools/docs/spec-trace/`. It reads Core 00 to Core 05: requirements in the four block shapes and in matrix rows whose last three header cells are `Requirement ID`, `Profiles`, `Verified by`; criteria with their `Verifies:` and `Claim:` lines; the claim manifests. It reads the subsystem NLSpecs for declared identifiers only, and Appendix F. Finding classes: `missing_trailer`, `reference_syntax`, `unknown_identifier`, `unknown_profile`, `gate_in_trailer`, `statement_mismatch`, `unverified_criterion`, `claim_line`, `verifies_line`, `range_list`, `manifest`, `appendix_f`. Modes: report (exit 0), enforce (exit 1, first 30 findings listed), regenerate (§F.4 to §F.6 between markers). `make lint-markdown` now runs Biome and then report mode (`tools/docs/lint-markdown.mjs`). Test operation `harness.assurance_spec_trace`, row `harness.command_surface.behavior.spec_trace_checker`: 23 node tests over in-memory fixtures, one per declaration shape and finding class, plus the proposed-declaration skip, projection, ranges and modes. AGENTS.md gained the D-6 sentence. Report-mode counts against W-02: 1,621 requirements, which are 1,562 block declarations plus 59 declared only in matrix rows. W-02 counted 1,563 block declarations; the checker leaves out REQ-03-287b, whose title says "proposed", and does not parse blockquoted proposed blocks; 650 AC and 6 PC criteria; 100 AC criteria in no manifest list, where the oracle has 106. The six lettered criteria (AC-151A, AC-264A to AC-264C, AC-467A, AC-480A) fall inside manifest ranges under "every declared identifier between its ends", while W-02's script expanded ranges by number. With numeric expansion the checker's parse gives exactly 544 listed and the oracle's 106. `missing_trailer` 11 is SF-6's eleven; `statement_mismatch` 19 rows cover exactly SF-9's thirteen requirements; `verifies_line` 648 is section 3.3's 642 plus 6; `unknown_identifier` 0. Others: `reference_syntax` 5 (the REQ-03-309 trailer and four prose tokens in Core 04 `Verifies:` lines, which the W-11 merge drops); `unknown_profile` 50 (`network_flow_activity`, cleared by §9.0.7); `gate_in_trailer` 1,282; `unverified_criterion` 10; `claim_line` 656; `range_list` 7; `appendix_f` 3 | `make format`, `make generate`: pass. `make source-check CHECK=catalog`, `CHECK=generated`, `CHECK=surface`: pass. `make lint CHECK=scripts`: pass, 585 files. Row: pass; with one assertion broken on purpose it failed, so the row runs the tests. `make lint-markdown`: pass, with the report line | `20261204T150920Z-p698506` (row), `20261204T150930Z-p698965` (scripts), rerun after the proposed-declaration skip | The public regeneration target moved to W-12 (see there). The test row runs the modules over in-memory fixtures and never reads `docs/`; the D-6 sentence's "no test may run it" is read as "no test runs it over `docs/` or reads its output". Pair counts differ from SF-8, which came from a one-off script with other rules: with gates excluded on both sides, suffixed identifiers inside ranges and matrix rows counted as trailers, the checker counts 490 trailer-only and 1,694 `Verifies`-only pairs, and 19 trailers naming 38 criteria of another document, not 33. New: 79 requirements name only aggregate gates, and 68 would have an empty trailer after the merge; this is decision D-11 |
| 2026-12-04 | W-19 measurement | Least-squares fit of the median passing duration of 37 claimed-stack browser rows against the number of UI CSV imports each performs (0 to 2): 1.2 s per import, intercept 5.0 s. The AC-646 row would perform limit + 1 = 17 imports at the default limit of 16, about 20 s of imports against today's two (about 2.4 s), within the 30 s budget. D-10's first option holds: read the effective limit and import limit + 1 tables | Scratchpad fit over `.cartulary/test-results/2026120*/rows/*.json` | | Measured from existing records, as W-19 step 1 says. Each import is small, so the fit cannot show growth with table count; the Phase 2 row records its own run time against the budget |
| 2026-12-04 | W-10 | Proposed blocks, each a blockquote headed "closure follow-on unit Tn", so the checker does not parse them. T1, Core 00 §5.2: single statements, table rows that repeat a trailer exactly, `profile gate` (D-11), inclusive ranges, generated Appendix F, the checker, and the `Verifies:` merge. T2, Core 04 §9.0: selector lines, gate rewordings, the gate paragraph, one `Claim:` line per criterion, AC-440 to Incident Portability, and the D-5 table of 106 (89 `base`, 4 `import`, 5 `incident_portability`, 8 `network_flow_activity`); its Core 05 §5 part does the same for PC-001 to PC-006. T3: §9.0.7 with AC-649, and a REQ-00-064 sentence in Core 00. T4: AC-627 wording. T5: §9.4 criteria move to new §9.16 and §9.17, to §9.2 and to §9.1B. T6: Appendix F §F.3 paragraph, markers, §F.7 folded in. T7: D-7 dispositions for the eleven SF-6 requirements with draft criteria AC-650 to AC-659 | `make lint-markdown`: pass, 128 files, report line unchanged from W-09. Checker row and `make lint CHECK=scripts` rerun first: pass | `20261204T150920Z-p698506` (row), `20261204T150930Z-p698965` (scripts) | The D-5 table departs from section headings twice: AC-525, AC-527 and AC-531 take `incident_portability` (bundle files), and AC-509 to AC-512 and AC-514 to AC-520 take `base` (Records, Revisions and Assessment ownership). AC-570 and AC-571 sit under "Inspector remediation acceptance" after §13, not §9.15 as section 3.2 says; they stay there. G-2 step 7 changes REQ-00-064, not the REQ-00-065 table row, which mirrors the typed recognition fragment. G-3 step 4 keeps the 34 table rows that repeat a block trailer (14 in the Core 00 §5.1 matrix, 20 in the Core 01 error and reason-code registries); T1 requires an exact repeat, which `statement_mismatch` already checks. D-7 covers eleven requirements (REQ-01-677 lacks only `Verified by:`) and adds ten criteria, not eight: REQ-04-163's service table needs AC-658 (`base`) and AC-659 (`enterprise_authentication`). Open owner choice in T3: prerequisite Base (D-4) or Base and Import (REQ-00-065 runtime dependency `import@1`). Found while drafting: some of the 68 future `profile gate` requirements, such as REQ-00-064, state runtime behavior that the gate rule says a gate may not verify alone; this predates the tracker and is reported, not changed |
| 2026-12-04 | W-10 adoption | The owner answered "Yes, T1 to T7" and, for the T3 choice, "Base and import". W-11 applied the blocks to the adopted text, and no closure follow-on proposed block remains | None (owner answer) | | T3's prerequisite line names two claims, so the Appendix F generator now expands a comma list of prerequisite claims (W-12) |
| 2026-12-04 | W-11 | Scripted application over a pre-merge snapshot (scratchpad `w11/merge.mjs` and `w11/adopt.py`). Trailers: 1,681 `Verifies:` pairs and 29 table-row pairs merged, gate identifiers stripped, 1,265 trailers and 80 table rows rewritten, 286 trailers unchanged, 55 statements reading `profile gate`, and every `Verifies:` line deleted. Claims: one `Claim:` line on each of the 656 existing criteria (`base` 501, `import` 30, `snapshot_reporting` 27, `reference_pack` 18, `enterprise_authentication` 17, `incident_portability` 49, `network_flow_activity` 8, `claim_publication` 6) and on the 11 new ones, 667 in all. Core 04 §9.0: range lists replaced by `claim:<profile>` selector lines, AC-231 to AC-236 reworded, the gate paragraph, and §9.0.7 with AC-649; AC-627 reworded. Moves: AC-444 to AC-462 to a new §9.16; AC-619 to AC-624, AC-627, AC-628, AC-630 to AC-642 and AC-648 to a new §9.17; AC-625, AC-626 and AC-629 to the end of §9.2; AC-643 to AC-647 to the end of §9.1B. D-7: trailers for REQ-01-640, REQ-01-677, REQ-01-685 to REQ-01-689 and REQ-04-163 to REQ-04-166, with criteria AC-650 to AC-659. The REQ-03-309 trailer names AC-262. REQ-00-064 names §9.0.7 and NF-REQ-179. Core 00: the T1 text in §5.2, the adoption paragraph in §1, the ledger row "Closure follow-on traceability and claims", and later-records cells on eight earlier rows | `make lint-markdown`: pass, Biome applied no fixes, checker line `requirements 1621 (block 1562, matrix 59); criteria 667 (AC 661, PC 6), Claim lines 667; pairs 11546; findings 0`. Checker row: pass, run fresh. `make lint CHECK=scripts`: pass | `20261204T175800Z-p749518` (row), `20261204T175821Z-p750238` (scripts) | (1) Core 05 §5: PC-001 to PC-005 move to a new §5.1 "Publication criteria", so PC-006 is the only criterion in the manifest list and the only Core 05 gate. (2) A table row that names several requirements repeats the union of their statements (section 14.1, open), so REQ-01-702's `network_flow_activity` row now repeats the block's `base`. (3) Four prose tokens in `Verifies:` lines named no identifier and were dropped: "design §8.5", "design §§7–8", "Graph Projection NLSpec 2.2.1" and "Network Flow Activity NLSpec 8.0.2". (4) AC-456's `Claim:` line moved to the end of its item. (5) 55 `profile gate` statements, where W-09 forecast 68 before T1's inclusive-range rule. By the checker's parse of the snapshot, 66 statements named only gates, and eleven gained criteria: four through direct pairs (REQ-00-022, REQ-02-007, REQ-02-008, REQ-02-242) and seven suffixed identifiers through ranges (REQ-02-143a, REQ-02-143a.1, REQ-02-143a.2, REQ-03-287a, REQ-04-046a to REQ-04-046c). (6) Fourteen pairs name subsystem requirements and could not join a Core trailer; they are C-2. (7) AC-537, the Network Flow lifecycle criterion, is claimed by `base`, as the D-5 table says. (8) The checker's transition metrics (range lists, `Verifies:`-only pairs) were removed once no `Verifies:` line remained |
| 2026-12-04 | W-12 | Appendix F: a §F.3 paragraph on the generated navigation, `spec-trace:F.4` to `F.6` markers, the "Each profile row expands" paragraph and §F.7 removed, and §F.4 to §F.6 regenerated with 1,621 requirement rows and 667 criterion rows. Checker: a `fix` mode regenerates Appendix F and then enforces over the regenerated text, `make lint-markdown` runs it after Biome, and the command writes Appendix F only when its text changes. New checks: a manifest with no criterion selector, a selector that names another profile, and the union rule for rows naming several requirements. Tests: 23 became 28 | Same as W-11: fix mode reports zero findings | Same as W-11 | No separate public regeneration target. TH-HARNESS-REQ-608 lets documentation be read only through `lint-markdown`, which "invokes the installed Biome CLI directly", and TH-HARNESS-REQ-809 fixes the public names at 62. The checker therefore runs inside `lint-markdown` and regenerates as a safe fix. The working tree is ahead of the adopted Testing Harness text until C-1 is adopted, and the command ID stays `lint_markdown.v2` until then. The end markers sit just before the next heading, because blank lines split the tables |
| 2026-12-04 | Companion drafts | `docs/handoffs/closure-follow-on-companion-drafts.md`: C-1 (Testing Harness, the checker in `lint-markdown`) and C-2 (the fourteen subsystem pairs) | `make lint-markdown`: pass | | Raised by W-12 (C-1) and W-11 (C-2) |
| 2026-12-04 | W-19 row | `apps/web/e2e/network-analysis-entry.spec.ts`: the AC-646 above-limit row no longer rewrites `/source-profiles`. A helper reads `effective_limits["network_flow.max_selected_tables_per_query"]` through the API. The row imports that many tables plus one, with the match only in the last, and asserts the scope copy, the empty-scope message and the "Search table N of N" button from the read limit; no constant 16 appears. `test.setTimeout(120_000)`. In the test and catalog titles, "second table" became "last table"; the row ID is unchanged | `make generate`: pass, no further tracked change. `make source-check CHECK=catalog`, `CHECK=generated`: pass. `make lint CHECK=types` failed first (`limit` possibly undefined under unchecked indexed access) and passed once the helper throws on a missing or invalid limit; `CHECK=frontend`: pass. `make test-slice OWNER=module.networkflow ROWS=<row>`: pass, 33.2 s (35.1 s wall) at the default limit of 16, so 17 imports | `20261204T180150Z-p752300` (generate), `20261204T180403Z-p761899` (row) | The earlier pass, with the rewrite and two imports, took 7.0 s (`20261204T081458Z-p4080770`). The difference, 26.3 s for fifteen more imports, gives about 1.75 s per import and about 29.8 s for all 17, against W-19's fit of 1.2 s and estimate of 20 s. That is within the 30 s budget with no margin. D-10's first option stands; G-5b's fallback applies if the default limit rises or imports slow |
| 2026-12-04 | C-1 and §5.2 adoption | Testing Harness: the second paragraph of TH-HARNESS-REQ-608 replaced by the C-1 text ("amended 2026-12-04, C-1"), the §4.3 `lint-markdown` row at `lint_markdown.v3`, and `AC-542` added to the TH-HARNESS-REQ-811 trailer. Projection: `tools/task_surface_owner.json` sets the command ID to v3 and names the Appendix F side effect; `make generate` refreshed `task_surface_manifest.json`, `task_surface.help-all.generated.json` and `internal/testutil/harnessruntime/policy_generated.go`. Core 00: the union sentence in §5.2's first bullet, the union finding in the checker paragraph, a §1 paragraph after the T1 to T7 one, and the follow-ups in the "Closure follow-on traceability and claims" ledger row. The companion drafts file marks C-1 adopted and its pair applied | `make generate`: pass. `make source-check CHECK=surface`, `CHECK=generated`, `CHECK=catalog`: pass. `git grep lint_markdown.v2` outside `docs/`: no match. `make lint-markdown`: pass, zero findings | `20261204T201803Z-p803977` (generate), `20261204T201906Z-p806985` (surface), `20261204T201916Z-p807543` (generated), `20261204T201931Z-p810287` (catalog) | None. Thirteen C-2 pairs still wait for their documents' amendments |
| 2026-12-04 | WS-B commit | Phase 1 remainder and Phase 2 committed to local `main` with explicit pathspecs; the three staged trackers stay staged and uncommitted | `git show --stat HEAD`: 34 files | `ee625c4a9` | None |
| 2026-12-04 | W-14 draft | Companions C-3 to C-6 in `closure-follow-on-companion-drafts.md`. C-3, Network Flow 11.0.0: sort token `network_flow_table_order` (rank in the resolved workspace-ordered `table_ids[]`, sort only, admitted on both query routes), `effective_sort_v2` replacing v1 with the same tail, rank derived for cursor positions, the seeded sort, NF-REQ-054c group order, NF-AC-129, seven new wire identifiers, and every statement of major 10 in the document. C-4, Extensions 0.14.11: Table 6-A, EXT-REQ-170, discovery baseline, EXT-AC-110, EXT-GATE-001 and 007, B.1, two major-free rewordings, and the five Extensions pairs of C-2. C-5: Core 00 §4.2, Core 01 REQ-01-267A, Core 04 AC-370, AC-568 and the portability amendment. C-6: ten Network Flow schema identifiers, in thirteen places, that lag the contracts | `make lint-markdown`: pass, zero findings | | Found while drafting: (1) bundles exported at major 10 are rejected at major 11 (Q-1, now in G-4's compatibility entry); (2) the Network Flow document has no trailers, so C-2's two Network Flow pairs cannot join one (Q-2); (3) the C-6 identifier lag; (4) the `target_table_schema_id` disagreement (Q-3); (5) Core 03 needs no change, since REQ-03-011A selects the major by reference |
| 2026-12-04 | W-20 draft | Companion C-7: TH-HARNESS-REQ-450 lists the fixture route `POST /api/v1/test/incidents/{incident_id}/evidence/{record_id}/custody-state`; new §12.2.10 with the closed body `cartulary.test.evidence_custody_fault.v1` (only lifecycle values that violate REQ-02-190 for the current blob), Evidence ownership through one harness control function and `RegisterTestRoutes`, errors `invalid_mutation_payload`, `incident_not_found` and `evidence_record_not_found`, a write that leaves row version, blob, history, audit and handles unchanged, and the result `cartulary.test.evidence_custody_fault_result.v1`; TH-HARNESS-AC-008 extended | `make lint-markdown`: pass | | G-5a named reason `evidence_inconsistent` for the preview refusal; the server and the Go test use `evidence_quarantined` for this state, and G-5a now says so |
| 2026-12-04 | W-14 and W-20 adoption | Applied C-3 and C-6 to the Network Flow document (11.0.0, with the adoption sentence in its new status paragraph and NF-AC-129), C-4 to Extensions (0.14.11, five trailers), C-5 to Core 00 §4.2, Core 01 REQ-01-267A and Core 04 AC-370, AC-568 and the portability amendment, and C-7 to Testing Harness TH-HARNESS-REQ-450, §12.2.10 and TH-HARNESS-AC-008. Core 00: §1 paragraph, ledger row "Closure follow-on Network Flow major 11", and later-records cells on the "Complete incident portability" and "Unit K" rows. Every replacement was matched exactly once by script | `make lint-markdown`: pass, zero findings | | C-4a: EXT-AC-064 was missed by C-4's table and is left unchanged until adopted. The remaining "major 10" mentions in Network Flow and Extensions are version-history paragraphs |
| 2026-12-04 | Phase 1 repair | Three defects from Phase 1 (`ee625c4a9`) found by Phase 3 checks and fixed. (1) `make source-check CHECK=schema` failed: the restricted-input scanner flagged `tools/docs/spec-trace.mjs`, its fixture module and the generated `lint-markdown` recipe for naming the documentation root. `tools/executable_input_policy.json` gains `documentation_only_sources` for the two modules, and the scanner (`restricted-input-boundary.mjs`) admits a literal repository path whose first segment is another top-level directory (`tools/<root>/` is not `<root>/`), with a new fixture test. (2) The Markdown Biome row failed on the deleted `tools/docs/lint-markdown.mjs`: the generated recipe now runs Biome and then `spec-trace.mjs --mode fix` as two lines, and the row's test stubs the checker and asserts one run after a pass and none after a Biome failure. (3) Row `harness.command_surface.behavior.spec_trace_checker` ran the checker's tests from a test row, which AGENTS.md and TH-HARNESS-REQ-608 forbid: the row and its `harness.assurance_spec_trace` operation are removed; the fixture modules stay but no target runs them | `make generate` twice, no diff; `make source-check CHECK=schema`, `CHECK=generated`, `CHECK=catalog`: pass; Markdown Biome, registry parity and task-surface rows: pass; `harness.test_catalog.behavior.routing_contract`: pass; `make lint-markdown`: pass, zero findings | `20261204T212810Z-p858591`, `20261204T212859Z-p870938` | Uncommitted until the Phase 3 commit. The spec-trace checker now has no test row: its behavior is exercised only by `make lint-markdown` |
| 2026-12-04 | W-15 | NF contract major 11 in `contracts/network-flow` (`schemas.v5.json` with `network_flow_table_order` in `SortFieldKey`; new IDs `sort.v3`, `table_query_request.v3`, `table_query_continuation.v3`, `table_query_result.v4`, `rows_query_request.v3`, `rows_query_continuation.v3`, `rows_query_result.v4`; `index.json`, `routes.v1.json`, `errors.v2.json`, `operation-policy.v3.json`, `import-facade-binding.v1.json` at major 11; `frontend-entrypoints.v10.json` renamed to `.v11`), their harness schemas and attachments, the protocol entrypoint list, the Extensions build inputs (`client-support.json`, `implementation-bindings.json` with `cartulary.network_flow_activity.builtin.v11`, `core00.recognition.json`) and `contracts/imports/index.json` (`network_flow_activity@11`). Go `contractMajor = 11` in `api.go` replaces six literals. 21 NF fixtures re-revisioned with their pins | `make generate`; `make source-check CHECK=schema`, `CHECK=generated`, `CHECK=catalog`: pass; `make lint CHECK=go`, `CHECK=types`, `CHECK=protocol`, `CHECK=frontend`: pass | | The ID rename missed two derived validator names in `packages/protocol-ts/src/entrypoints/network-flow.ts` (`...ResultV3`); `CHECK=types` and `CHECK=protocol` found them and they now read `V4`. Q-3 recorded in section 14.1; the wire keeps `network_flow_table.v2` |
| 2026-12-04 | W-15 Extensions differences | Member comparison of `internal/gen/contractextensions/artifacts_gen.go` against `HEAD` (148 artifacts each, none added or removed). Changed: `contract_major` 10 to 11 in `build/client-support.json`, `build/implementation-bindings.json` (with `implementation_id` `...builtin.v11`), `fragments/core00.recognition.json`, the NF descriptor, the NF implementation binding, `owner-input-registry.json`, `profile-registry.json` and `state-registry.json`; `supported_contract_majors` `[11]` in `client-support-registry.json`. The rest are digests of those: descriptor, binding, owner-fragment, owner-input-registry, registry and supporting-artifact digests in `registry-integrity.json`, and one `generator_sources` entry, the authored `implementation-bindings.json`. `extension-client-support-registry.ts` changes its asset digest and supported major | Scratchpad `extdiff.py` | | None: every difference follows from the major |
| 2026-12-04 | W-16 | `query.go`: `fieldTableOrder` (`network_flow_table_order`), sort-only, admitted by `isSortField`; a cursor position stores nil for it. `query_sql.go`: a table-order sort selects from `unnest($2::text[]) WITH ORDINALITY AS selected(selected_table_id, table_rank) JOIN network_flow_rows`, keeps `network_flow_table_id = ANY($2::text[])` in `WHERE`, and orders by `selected.table_rank`; the keyset derives the rank from the position's table in the cursor's bound `table_ids` and rejects a position outside them. The two statement shapes are separate literal templates, because the backend boundary checker requires literal relation names. `seeded_rows_plan_export_test.go` builds both plan statements with `rowsPageStatement` | `make lint CHECK=go`, `CHECK=backend-boundary`: pass | | The first version chose the `FROM` relation through a format argument; `CHECK=backend-boundary` refused it (`sql_construction_unresolved`). The W-18 continuation test then found that `splitTableIDs` (`table_query_application.go`) re-sorted a cursor's bound `table_ids` by identifier, so continuation pages reported, and would have ranked by, identifier order. It now keeps the stored workspace order |
| 2026-12-04 | W-17 | `networkAnalysisSeededQuery.ts` sends `[{field_key: "network_flow_table_order", direction: "asc"}]`; its node test, `NetworkAnalysisWorkspace.test.tsx` and `network-analysis-entry.spec.ts` expect it, and the entry row asserts that rows follow `table_scope.table_ids`. Design states no group order (§12.7A defers the seeded result and its grouping to NF-REQ-054g), so it needs no change | `make lint CHECK=types`, `CHECK=frontend`: pass | | None |
| 2026-12-04 | W-18 | `seeded_entry_rows_integration_test.go` builds three tables whose identifiers come from fixed entropy (`0xf0`, `0x80` and `0x10` blocks through `WithTableIDEntropy`), so the second table created sorts before the first by identifier. Matches sit at rows 1 and 3 of the first table and row 2 of the second. With `network_flow_table_order`, the first page and continuations at limits 1 and 2 (`rows_query_continuation.v3`) return first:1, first:3, second:2. On the same fixture the old identifier order gives second:2, first:1, first:3: this is the W-02 seeded-order record, derived from the fixture's identifiers rather than run on the old code. Above the limit a third table is refused with 400, and `selected(second, first)` resolves to workspace order. Major 11 pins: `v3_contract_projection_test.go`, `extensions/contract_test.go`, `extensions/coordinator_test.go`, `imports/module_composition_test.go` and `networkFlowContractAdapter.node.test.ts` (title and catalog row). `network-analysis.visual.spec.ts` gives the second table a match (`192.0.2.15`) and asserts the counterpart order 203.0.113.10, 192.0.2.14, 192.0.2.15, which flow-time order would interleave | `make test-slice OWNER=module.networkflow`: 158 rows (Go, vitest, browser functional and accessibility), pass. Rows of `app.server`, `harness.generated_artifacts`, `module.imports`, `module.incidentbundles`, `module.tasksdecisions`, `module.workbook`, `package.protocol_ts`, `web.application`, `web.networkflow` and `web.workbook`: pass. `module.extensions` 18 rows with 2 stateful browser rows: pass | `w18w20-nf-owner-2`, `w18w20-module-extensions-2`, the others `w18w20-<owner>-1` | `make test-affected TARGET=check` sized the change at 204 units, 1,191 rows and about 85 serial minutes, so owner rows replaced it. `w18w20-module-extensions-1` failed `coordinator_registry` on a major 10 pin, fixed with the other pins |
| 2026-12-04 | W-18 golden refresh | Trigger: an adopted UI contract changed. Network Flow 11.0.0 (NF-REQ-054c) orders seeded groups by workspace order, so the second table's match now renders under its own group. The same update refreshed seven inspector captures left stale by `6b95427fd`, which the owner confirmed against the Design party-pair contract: modes the current values make meaningless are no longer rendered. These fixtures' Evidence records carry no party values, so the party block in Relationships lost four disabled buttons. The Evidence and Workflow sections scrolled into view below it moved by a fraction of a pixel. Every changed pixel in six captures matches the old golden shifted 1 px vertically; the 43 remaining pixels in `contextual-decision-authoring-narrow` are the same shift at the scroll container's clip edge. The last passing visual validations (`20261204T085550Z-p64691`, `20261204T085858Z-p88508`, archived inspector tracker W-31) predate that commit. Rows: `module.networkflow.visual.capture_the_seeded_network_analysis_arrival_from_89d51000e6`, `module.workbook.visual.contextual_task_decision_creation`, `module.evidence.visual.capture_evidence_count_affordance_available_requ_cfada809e4`. Fixtures: `visual.fixture.evidence_affordance` (D-VFIX-006); the other captures are bound without registry entries (seeded arrival `visual.capture.d0eb7b27a350fba35580`). Goldens (`-linux.png`): `network-flow-analysis-seeded-arrival`, `evidence-affordance-states`, `contextual-task-request-authoring`, `contextual-task-request-authoring-narrow`, `contextual-task-request-references-narrow`, `contextual-decision-authoring`, `contextual-decision-authoring-narrow`, `contextual-decision-references-narrow`, and their manifest entries. Viewport, zoom, masks, scroll normalization and scope unchanged | Baseline `make browser-e2e SUITE=visual`: fail, only the three rows, each a pixel comparison and no functional failure. `make browser-e2e-visual-update`: pass, eight goldens. Review: seeded arrival adds the second group and row (y 564 to 627); the seven inspector captures show identical content. Two ordinary `make browser-e2e SUITE=visual` runs: pass, 44 of 44 rows fresh each time, `cartulary.frontend_visual_reconciliation.v4` pass | `w18-visual-baseline-1`, `w18-visual-update-1`, `w18-visual-validate-1`, `w18-visual-validate-2` | The seven inspector goldens are outside W-18. They were refreshed in the same update because the suite cannot pass without them, and their trigger is recorded here. Observation for the owner: the second group's label pill is cut at the Table column width with no ellipsis ("visual-seeded-sec"); existing presentation, and Design has no rule on group label width |
| 2026-12-04 | W-20 | Control function `SetCustodyFault` in `internal/modules/evidence/harnesscontrol/custody_fault.go`: one transaction checks the incident, locks the Evidence row, reads the linked Blob, admits only `quarantined` over an available Blob or `available` or `released` over no Blob or a quarantined Blob, and updates only `evidence.lifecycle_state`. Route `POST /api/v1/test/incidents/{incident_id}/evidence/{record_id}/custody-state` in `routes.go` (`RegisterTestRoutes`): the test-route guard runs first, the body is decoded as strict JSON (4,096-byte limit), and errors map to 400 `invalid_mutation_payload`, 404 `incident_not_found`, 404 `evidence_record_not_found` and 500 `internal_error`. Wired only in `server_profile_harness.go` (`//go:build cartulary_harness`), and listed in the harness-profile inventory of `TestEveryBoundPublicOperationIsAdmittedCentrally_Integration` (`app.server` rows pass, `w18w20-app-server-1`). Schemas `cartulary.test.evidence_custody_fault.v1` and `_result.v1` with attachments, generated schema-ID packages and validators. The AC-639 Go test calls the function. New row `module.evidence.integration.harness_custody_fault_route_guards_first_refuses_23bb274059` (`TestEvidenceCustodyFaultRoute_Integration`) covers the guard (no token, wrong token, admin session, malformed path), refusals, not-found cases, an unchanged footprint after refusals, and success changing only the lifecycle state, with both handles answering `evidence_quarantined`. Browser: `setEvidenceCustodyFault` in `e2e/support/evidence/fixtures.ts`; the AC-639 row drops `installOwnedRoute`, asserts the refused handles over the API, applies the Lifecycle edit and downloads the file. Production exclusion: rule `production-server-no-harness-contributors` in `tools/backend_module_boundaries.json` now forbids the package, and rule `records-current-envelope-access` lets it read envelopes | `make source-check CHECK=schema`, `CHECK=catalog`, `CHECK=generated`: pass. `make lint CHECK=backend-boundary`: pass. Evidence Go rows (route, AC-639, redeemed handle): pass. AC-639 browser row: fail on Q-6 | `w18w20-module-evidence-3` (Go rows), `w18w20-module-evidence-2` (browser failure), `20261204T214451Z-p919332` (`backend-boundary`) | The function first read `incidents.incident_id`; the column is `id`, and both new rows answered 500 (`w18w20-module-evidence-1`). The route test first validated responses with `harnessschema.Validate`, which does not cover test schemas, so the exact-member check stays. `make task-guide OWNER=module.evidence` selects no `runtime-boundary` row, so the boundary rule is the production-build evidence. The browser row is blocked on Q-6 (C-7a) |
| 2026-12-04 | Phase 3 checks | Closing checks after the last source edit (the W-18 visual spec and the W-20 route test) | `make lint CHECK=go`, `CHECK=frontend`; `make source-check CHECK=generated`, `CHECK=schema`, `CHECK=catalog`: pass | `20261204T222438Z-p1094810`, `20261204T222454Z-p1099409`, `20261204T222457Z-p1099610`, `20261204T222511Z-p1102264`, `20261204T222522Z-p1102457` | None |
| 2026-12-04 | C-7a to C-4a adoption and W-20 completion | Specification: Testing Harness §12.2.10 (C-7a, C-7b); Network Flow 11.0.1 (three rows, NF-REQ-181, status paragraph, which also restores `effective_sort_v1` in the 11.0.0 paragraph, a slip in the C-3 application); Extensions EXT-REQ-170 and EXT-AC-064 with its status paragraph; Core 00 §1, §4.2 row and ledger row; companions marked adopted. Code: `SetCustodyFault` takes a `ProjectionRefresher`, locks the envelope and Evidence row, then the incident (shared), then the Blob (REQ-02-190a), admits every REQ-02-190 violation (`IsCustodyFault`), and refreshes the grid projection row in its transaction. `Controls` carries the refresher; the harness profile passes `EvidenceMutationRows()` through `ObserveProjections`. Result schema `blob_upload_state` admits all four upload states. `linkSeededBlob` sends violating combinations through the function. The route test asserts the projection row and an `available`-over-`pending` fault; new unit row `module.evidence.unit.custody_fault_admits_exactly_req_02_190_violations` checks the full matrix. `records-current-envelope-access` gains the package in `lock_allowed_paths` | `make lint-markdown`: pass. `make generate`; `make source-check CHECK=schema`, `CHECK=catalog`, `CHECK=generated`: pass. `make lint CHECK=go`, `CHECK=types`, `CHECK=frontend`, `CHECK=backend-boundary`: pass. Six `module.evidence` rows, the AC-639 browser row among them, and the `app.server` admission row: pass, all fresh | `c7a-module-evidence-1`, `c7a-app-server-1`, `20261204T224021Z-p1117546` (`go`), `20261204T224315Z-p1135990` (`backend-boundary`) | The first `backend-boundary` run (`20261204T224132Z-p1123753`) refused the envelope lock (`sql_table_lock_access`), fixed by the lock allowance. G-5a is met: the AC-639 row rewrites no response |
| 2026-12-04 | C-7b survey | Read-only survey of every test that writes Evidence lifecycle, Blob link or Blob upload state by SQL (35 files). Sites that persist a REQ-02-190 violation on live Evidence below the product boundaries. Through the fixture now: `access_handle_integration_test.go:208`, `:215`, `:229` (via `linkSeededBlob`). Moving or unlinking the Blob under `available` Evidence: `access_handle_integration_test.go:278`, `:285`, `:292`, `:306` and `access_handle_lifecycle_integration_test.go:69`, `:83`, `:86`, `:89` (handle redemption re-checks), and `quarantine_integration_test.go:34` (transient, unread). Writing the lifecycle directly: `handle_state_test.go:45`, `:50`, `:55` (`linkEvidenceBlobInStore`), and `:20`/`:85` (transient, unread); `blob_quarantine_integration_test.go:21`; `lifecycle_test.go:207`; `links/route_projection_history_test.go:277`. Outside the rule: deleted Evidence in `revisions/source_owner_transition_test.go`; attempted writes the product refuses; violations inside rolled-back transactions | Explore agent report, spot-checked against the files | | The Q-5 note named two sites. Each remaining site needs either a consistent arrangement followed by the fixture or, in the DB-backed unit tests, a projection refresher for the fixture |
| 2026-12-04 | C-7b follow-on | Moved the 16 sites the C-7b survey left. Handle redemption scenarios in `access_handle_integration_test.go` and `access_handle_lifecycle_integration_test.go`: the new helper `degradeAvailableBlob` sets the record `received`, unlinks or moves the Blob, then calls `SetCustodyFault` with `available`, so the final state and the record row version are as before; the lifecycle test's scenario closures now take the subtest's `t`. `quarantine_integration_test.go`: one statement moves the Blob and its Evidence to `quarantined`. `handle_state_test.go`: seeds start `received`; `linkEvidenceBlobInStore` takes the incident and writes `available` over a Blob that is not available through the fixture (`setCustodyFaultInStore`, with the package's projection refresher), else by a plain update. `blob_quarantine_integration_test.go`: seeded `received` and made `available` after the product attach. `lifecycle_test.go`: `available` with no Blob through the fixture with `workbooksupport.EvidenceProjectionRows`. `links/route_projection_history_test.go`: the seed links an available `blobfixture` Blob and stays `available`. A sweep of test SQL found no other raw violating write | `make lint CHECK=go` pass (`20261204T232734Z-p1155021`; after the Links fix `20261204T233004Z-p1160458`); `make lint CHECK=backend-boundary` pass (`20261204T232747Z-p1156738`, `20261204T233008Z-p1161268`); `make test-slice OWNER=module.evidence` with the seven covering rows (redemption reasons `e4474a6987`, redemption invalidation `cbb006eb24`, handle revalidation `7f02f9ebce`, quarantine `f5c765cb0c` and `7d5c25603e`, lifecycle `df4f302819`, Blob link admission `14293e0ccf`) pass, cache miss; `make test-slice OWNER=module.links ROWS=module.links.integration.link_and_tag_mutations_atomically_update_project_03f8283906` fail, then pass after the fix, cache miss | `c7b-module-evidence-1`, `c7b-module-links-1` (fail), `c7b-module-links-2` | The Links seed's `available` was not incidental: Timeline counts attached Evidence whose upload state is available, so `c7b-module-links-1` failed on `timeline.evidence_count` when the seed dropped to `received`. The seed now links a real Blob instead |
| 2026-12-04 | W-21 sizing | `make test-affected TARGET=check CHANGES=<file>` and the default (`ci`) form over the 306 paths changed since `67b299712`, run nothing | `check`: 359 of 389 units affected (1,922 rows, about 103 min of work), no browser rows. `ci`: 486 of 524 units; beyond `check`, 28 browser cohorts (about 87 min of work), `ci`-only Go and Vitest units, and 32 `ci` aggregate operations. Compared by rows: `beyond-check` covers all but 31 rows; 19 of those belong to `always` operations (shell commands, `closure_unknown`) this work does not reach, and 12 harness contract rows are reached through the generated schema validators | | Affected set is almost all of `check`, so no separate `check` segment; `ci` itself not run |
| 2026-12-04 | W-21 harness segment | The 12 `ci`-only harness rows reached through the generated validators: `environment_registry`, the Markdown Biome row, the three `harness.release.behavior.*` contract rows, `browser_lane_policy`, `local_session`, `playwright_adapter`, the two `harness.browser.integration.postgres_*` rows, `routing_contract` and `observation_schema` | `make test-slice OWNER=<owner> ROWS=<rows>` per owner: pass, every unit `cache_bypass` (ran) | `p4-ci-only-cmdsurface-1`, `p4-ci-only-release-1`, `p4-ci-only-browser-1`, `p4-ci-only-catalog-1`, `p4-ci-only-accounting-1` | None |
| 2026-12-04 | W-21 browser and `ci`-only rows | `make test-slice SUITE=beyond-check`: every browser cohort and the reusable `ci`-only units, 750 rows | 748 pass, 2 fail. `module.workbook.browser.reference_target_eligibility`: the pre-existing REQ-02-273 failure (section 14.2, Pre-existing failure), same line 2100. `module.timeline.support_unit.unit_capture_state_and_payload_helpers_772e7f2e60`: `TestUnit_PayloadBuildersExposeStableShapes` lists the Timeline facade methods and lacked `AddAnchoredEvidenceTx`, which `27b22b4f2` (before `67b299712`) added for anchored Evidence; this `ci`-only row had not run since | `p4-beyond-check-1` | Both failures predate this work |
| 2026-12-04 | W-21 inventory fix | `internal/modules/timeline/support_test.go` lists `AddAnchoredEvidenceTx` | `make lint CHECK=go`: pass; the Timeline row: pass | `20261205T000441Z-p1322645`, `p4-timeline-inventory-1` | Outside this work's gaps; a one-line test inventory, fixed because it blocked W-21. `reference_target_eligibility` stays with its separate task |
| 2026-12-04 | W-21 `make check` | One `make check` after the last source change (the inventory fix) | Pass: 389 units, 1,936 rows, 5.5 min; 182 units exact-cache hits (175 Go row units, 3 Vitest, the three Go lint operations that ran fresh in this session, and the Reference Pack boundary operation), every record usable since the `c17389b4c` fix and audit. `make generate` afterwards: pass, no diff | `p4-check-1`, `20261205T001055Z-p1358063` | None |
| 2026-12-04 | W-22 | READMEs: no local link in the 75 tracked READMEs is broken, and the only README beside a file added or renamed since `67b299712` (`features/evidence`) already lists it, so none changed. Appendix E: a proposed E.1.6 note (blockquote, closure follow-on unit E1) records what this work closed and the one remaining traceability item, the six Reporting pairs of C-2, which AC-553's removed `Verifies:` line held and which now live only in C-2 because the Reporting document has no trailers. Section 14.1: C-2 settled except Reporting (Extensions pairs applied with C-4, Testing Harness pair with C-1, Network Flow pairs retired by Q-2); Q-3 closed by its finding | `make lint-markdown`: pass | | E.1.6 adopted by the owner the same day (section 14.1, E1) |
| 2026-12-04 | W-23 | Section 13 walk. (1) True: the picker boundary row `web.workbook.regression.inspector_client_selects_behavior_from_typed_reg_7eab014226` (`p4-check-1`) and `module.workbook.browser.ordinary_evidence_owner_picker` (`p4-beyond-check-1`) pass. (2) True: no `Verifies:` line remains in `docs/spec` or the NLSpecs; the checker in `make lint-markdown` reports 1,621 requirements and 0 findings. (3) True: 667 criteria and 667 `Claim:` lines; §9.0.7 and AC-649 adopted (Core 00 ledger, "Closure follow-on traceability and claims"); AC-627 claims `base`, AC-643 to AC-647 claim `network_flow_activity`. (4) True: Appendix F §F.4 to §F.6 between `spec-trace` markers, checker enforced in `make lint-markdown`. (5) True: W-11 applied the D-7 trailers to the eleven SF-6 requirements with AC-650 to AC-659, and the checker finds no statement mismatch, so each SF-9 row is one statement. (6) True: `seeded_rows_plan_keeps_table_index_access_b87e583f99`, `seeded_entry_rows_query_is_exact_and_bounded_by_a3b1f57a0f` and `network_analysis_workspace_seeded_entry_arrival_85d69220c9` pass in `p4-check-1`, and the two Network Analysis entry browser rows in `p4-beyond-check-1`; Network Flow 11.0.1 at major 11, Extensions 0.14.11 naming NF 11.0.1 (EXT-REQ-170), NF naming Extensions 0.14.11, and the Core 00 §4.2 row agree; `make generate` leaves no diff. (7) True: the AC-639 test (`seeded-related-create.spec.ts`) and the AC-646 test (`network-analysis-entry.spec.ts:429`) install no route; both rows pass in `p4-beyond-check-1`. (8) True: Core 00 ledger rows for T1 to T7 with C-1, C-3 to C-7, and C-7a, C-7b, C-6a and C-4a. (9) True: `p4-check-1` after the last source change, and this section records the work | Evidence above | | The owner adopted E.1.6 and kept this tracker in `docs/handoffs/` (section 14.1) |
