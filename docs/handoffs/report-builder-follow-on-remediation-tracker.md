# Report builder follow-on remediation tracker

The [RD corrective review](#22-rd-corrective-review) closes RD-01 through
RD-08 on 2026-12-19 UTC. See [renewed validation](#224-acceptance-on-the-corrected-source)
and [staging and handoff](#225-staging-and-handoff) before using the candidate.

The [RA remediation](#19-ra-remediation) closed RA-01 through RA-08 on
2026-12-19 UTC. See the [integrated validation](#192-integrated-validation)
and [operator handoff](#193-operator-handoff).

The [prior residual re-audit remediation](#18-residual-re-audit-remediation)
records R-01 through R-08 and the [F-06 validation evidence](#182-candidate-scan-observations).

The [previous re-audit remediation](#17-re-audit-remediation) closed F-01
through F-08 on 2026-12-19 UTC. Its [deployment and rollback steps](#172-deployment-and-rollback)
still apply.

All eight original audit findings and the validation and handoff workstream closed
on 2026-12-18. [Section 16](#16-audit-remediation) records the fixes,
measurements, closing runs and [deployment guidance](#163-audit-handoff).

Initial effort completed 2026-12-18 from `73f1c06b3` plus the staged report builder.
All 21 workstreams are recorded in [the ledger](#142-work-log). The
[handoff](#15-handoff) covers upgrades, rollback and owner follow-ups.
Keep this tracker in `docs/handoffs/` under Q-6. No commit or deployment
was made.

This tracker records the fixes for the gaps left open when the report builder
build finished (`report-builder-build-tracker.md`, its §12 known limits and
the 2026-12-18 audit follow-ups). Research on 2026-12-18 confirmed each gap in
code and spec. It also showed that several gaps were wider than first reported;
section 3 records what was measured. Section 5 holds one entry per gap. Each
entry gives the remediation, the areas it changes, the rationale, the
long-term benefit, the compatibility and migration impact, the risk of leaving
it, and the criteria that prove it fixed. Sections 6 to 9 give the
workstreams, phases, work items and sequencing. Sections 10 to 13 give
verification, compatibility, risks and completion criteria. Section 14 is the
ledger.

## 1. Scope

In scope, as reported at the end of the build, with what research added:

1. **G-1. Host text search reads the FQDN outside its projection.** The host
   grid projection holds no FQDN, so `host.full_text` reads it from `hosts` by
   a correlated subquery under a projection SQL policy exception.
2. **G-2. The flowchart reader refuses HTML named references** in labels that
   also contain `<`, which ends drawing editing for the whole chart.
3. **G-3. Flowchart layout is unpinned and split across two engines.** A
   reported enclosing-group failure needs regression coverage (§3.9).
   Research added three related problems:
   - the deck profile never names a layout engine, so unplaced charts get
     Mermaid's default (ELK) while placed charts use the dagre-based placement
     plug-in;
   - a layout failure is reported as "does not parse";
   - an active drawing session survives a failed layout.
4. **G-4. Builder image reads repeat whole-file Evidence reads.** Every crop or
   cover change issues, redeems, hashes, parses and decodes the source file
   again. Research corrected the earlier note and added more:
   - the crop grid reads the file twice outside the shared store;
   - the crop handles still vanish during a crop change;
   - a thumbnail can briefly show fewer covers than the deck holds.
5. **G-5. Stored tag keys can drift from the fold.** A tag key written between
   migration 00030 and the Cherokee fix keeps the old form, and nothing in the
   schema prevents the next drift.
6. **G-6. Two stored-file downloads stream inside their read transaction.**
   They are the Reporting retained artifact and the Imports committed source.
   Research found that only Reporting's adopted text requires the held
   transaction. It also found that the Imports route bypasses
   `WriteAttachment`, so it has no write deadline, no held-back last piece and
   no sandbox policy.
7. **G-7. View-query text comparison does not follow REQ-01-488 and
   REQ-01-310.** Prefix and case-insensitive equality use `lower()`. Research
   added four more problems:
   - text sorts use raw byte order;
   - tag filters never fold the query value;
   - cursor positions carry display values, so a change of sort meaning would
     silently reinterpret old cursors;
   - the web orders groups by raw UTF-16 order, against REQ-03-229.
8. **G-8. Stale tracker text.** Several statements in the build tracker are no
   longer true, including one of mine: "the crop handles no longer vanish".

Found while planning, reported, and outside this plan (section 5.9 gives each
disposition):

- **O-1.** Case-insensitive identity rules differ by contract: `citext`
  (`lower()`) for `users.email`, `identities.email` and
  `entity_aliases.normalized_text`, and ASCII-only folding for Party email
  claims.
- **O-2.** `network_flow_graph_views.normalized_display_name` is keyed by Go
  `strings.ToLower`, and its index looks unused.
- **O-3.** It is unverified whether Recovery restore can run while the server
  is serving.

## 2. Authority and working rules

- Adopted NLSpecs govern ([Core 00 precedence](../spec/00_document_set_status_and_precedence.md)).
  Adopted text changes only when the owner adopts a unit. The adoption is
  recorded in Appendix J (§J.1 paragraph, §J.2 row) and in section 14.
- Units are drafted in `docs/handoffs/report-builder-follow-on-spec-drafts.md`,
  created in Phase 1. They are named FU-n, "report builder follow-on unit".
- A migration needs the owner's explicit authorization (section 4). The
  starting head was `00056`. This effort ends at `00058`.
- Never hand-edit generated outputs. Update the authored inputs and run
  `make generate`.
- Tests never read `docs/`.
- Each workstream runs the smallest targeted rows that cover it and proves
  each new test with a mutation run. One `make check` and one `make
  release-check` close the effort (Phase 4).
- No source edits while a harness run is in flight; Markdown edits are fine.
- Nothing is committed or pushed unless the owner asks.
- **Update this tracker after completing each workstream and before starting
  the next.** Record the status (TODO, DOING, BLOCKED, DONE, DROPPED), the
  checks run and their results, and any decision taken.
- If the code contradicts this file, trust the code and correct this file.

Identifiers: gaps G-n, outside-plan items O-n, owner decisions Q-n, spec units
FU-n with parts C-n, workstreams WS-x, work items W-nn, risks K-n.

## 3. Baseline before remediation (measured 2026-12-18)

### 3.1 Host text search (G-1)

- **Where the subquery is.** `hostTextExpr` in
  `internal/modules/projections/internal/queryengine/host.go:174-181` maps
  `host.fqdn` to
  `(SELECT h.fqdn FROM hosts h WHERE h.incident_id = p.incident_id AND
  h.record_id = p.record_id)`. `appendFullTextFilter` uses it through
  `fullTextSourceExprs` (`host.go:219-226`).
- **The policy exception.** It is bound in
  `tools/harness/static-analysis/projection-sql-policy.mjs:35-36`
  (`"hostTextExpr": "host"`) and allowed only because the `host` provider
  declares `entities` as a source authority.
- **The projection lacks the column.** `host_grid_projection`
  (`db/migrations/00021_projections.sql:154-171`) has no `fqdn`. It is
  maintained in the writer's transaction by `RefreshHostTx`, from
  `hostProjectionSourceSQL`
  (`entities/hostidentity/projectionprovider/host_source.go:140-180`) through
  `UpsertHostRowsTx` (`projections/internal/storage/host.go:16-58`). Restore
  rebuilds it, and the manifest class is `excluded_rebuildable`.
- **Hosts is the only exception.** Every other `full_text` source reads a
  plain projection column, so Hosts is the only surface whose text predicate
  leaves its projection.
- **No timed criterion covers host search.** AC-044 measures Timeline only.
- **No spec change is needed.** REQ-01-343 does not list projection columns,
  and REQ-01-358 already requires projection rows to carry the scalar fields
  that interactive filters need.

### 3.2 Flowchart reader and named references (G-2)

`purifiedLabel` (`packages/slide-kit/src/flowchart-label.ts:35-77`) models
DOMPurify only partly:

- A label with no `<` is returned untouched, as DOMPurify does.
- In a label with `<`, it decodes decimal references and only `amp`, `lt`,
  `gt`, `quot` and `apos`. Any other `&` followed by a letter, digit or `#`
  makes the reader fail with `unread_label`.

The pinned Mermaid 12.2.0 (patched) has no name table of its own beyond `amp`,
`lt` and `gt`. Named references are decoded by the browser's HTML parser
inside DOMPurify, using the full WHATWG table including legacy names without a
semicolon, and only when the sanitized string contains `<`. Box labels are
decoded and purified a second time, so Mermaid's `#name;` code also reaches
the parser in box labels.

When the reader fails, the drawer shows "Edited as text only: the drawing
editor cannot read line N.", and Edit drawing becomes unavailable for the
whole chart. The writer always escapes `&`, so labels the editor writes never
contain a named reference.

A WHATWG table is already in the dependency graph (`entities` 4.5.0 to 8.1.0),
but only as a transitive dependency.

### 3.3 Flowchart layout (G-3)

- **The engine is chosen by default, not by profile.**
  - `deckMermaidProfile` sets `layout` only for placed charts
    (`packages/slide-kit/src/mermaid-profile.ts:47-66`), and
    `releaseMermaidProfile` never sets it.
  - Mermaid 12.2.0's default is `"layout": "elk"`
    (`mermaid/dist/chunks/mermaid.esm/chunk-DLUCIBNR.mjs:5401`, verified).
  - So unplaced deck charts and every release flowchart use ELK. A chart with
    any placed box uses `cartulary-placed`, which runs Mermaid's dagre layout
    (`packages/slide-kit/src/layout.ts:1-6`, verified). Placing one box
    re-lays out the whole chart with another engine, although REQ-RC-115 says
    "Mermaid arranges every box first".
- **Suspected ELK failures across groups (unconfirmed, see §3.9).** For a group with a `direction`,
  Mermaid's ELK adapter separates the group's children. An arrow whose common
  ancestor is that group then makes ELK throw. This is inferred from
  `elk-*.mjs:99370-99374` and `:99889-99923`.
  - `flowchart-mermaid.test.ts:533-539` tolerates up to 1 in 50 of 300
    generated charts failing to draw.
  - The generator never writes an arrow to a group, so the tolerated failures
    come from box-to-box arrows. The trigger is therefore wider than the
    tracker says.
- **A layout failure is reported as a parse failure.**
  - `packages/slide-kit/src/diagram.ts:118-123` maps a `render` throw to
    `diagram_unparsable` (verified).
  - The builder says "Diagram not drawn. The text does not parse.", and an
    export fails with `diagram_unparsable` (Table 11-B: "The diagram text does
    not parse.").
- **An active drawing session survives a failed layout.** It is left only on a
  null chart or a misread line (`SlideEditor.tsx:576-582`), so editing
  continues against the stale drawing.
- **No editor path creates the failing arrow.** Connect, drag-to-connect and
  Incident panel arrows all target boxes, and the editor never writes a group
  `direction`. The case comes from typed text, and from the wider ELK trigger
  above.

### 3.4 Builder image reads (G-4)

- **What the store keeps.** `slideImageStore.ts` keys painted results by
  `[evidence_record_id, file_sha256, crop, covers]` (`:78-84`), with a 96 MiB
  least-recently-used budget of PNG bytes (`:33`). It keeps nothing else: no
  source bytes, no decoded pixels and no handles.
- **What a crop or cover change costs.** A new key makes the store run the
  whole read:
  1. issue a handle (`no-store`);
  2. redeem the whole file;
  3. hash it with SHA-256;
  4. parse its header and copy it;
  5. decode it in full;
  6. clip it, paint the covers and encode a PNG (`slideImages.ts:69-149`).
- **Fresh reads.** Canvas, drawer-preview and presenting views read fresh
  (`slideViewController.ts:282-283`, `:579-580`). Opening the drawer therefore
  makes another Evidence read even when a result is kept.
- **The crop grid reads outside the store.** `useImageGrid`
  (`editor/imageGrid.ts:20-45`) calls `readEvidenceImage` directly from
  `ImageControls.tsx:218` and `SlideEditor.tsx:475` (verified).
- **The crop handles vanish during a crop change.** After a cover change the
  view paints the last pixels under the new covers, so the picture stays
  (`slideViewController.ts:239-273`). After a crop change `sameGrid` is false
  (`:151-154`), the picture is gone until the new PNG arrives, and
  `cropTarget` needs a picture. The build tracker's statement that the
  handles no longer vanish is true only for cover changes.
- **Thumbnails lag the covers.** Thumbnails take new state only after a 300 ms
  `thumbnailPause` (`SlideView.tsx:82-95`). During that time a moved cover
  leaves its new area uncovered in the thumbnail. REQ-RC-122 forbids that in
  the builder.
- **Confirmed:** `authorization_revoked` and `authorization_lost` do not
  call the store's `forget` or `close`.
- **The spec requires a redeem per show.** REQ-RC-120 says the builder "issues
  a preview handle…, redeems it, and draws", and requires "the redeemed bytes
  have that SHA-256". Reusing bytes therefore needs a unit first.

### 3.5 Stored tag keys (G-5)

- **How keys are written and checked.**
  - `record_tags.normalized_tag_name` is written from Go's `TextSortKey`
    (`FoldCase(NFC(x))`).
  - No database CHECK recomputes it, and the only constraint is the unique
    index `record_tags_active_unique_idx`.
  - Go rejects a non-canonical key in bundle import, revisions and logical
    restore (`IsCanonicalTagLabel`). A drifted row would therefore block a
    restore of the deployment's own data.
- **Where the key is also stored.** Links history values
  (`links/history_projection.go:20`) and bundle identity
  (`sourcestate/manifest.go:106`).
- **What migration 00030 did.** Its audit compared keys with the SQL fold, then
  repaired only `tag_name` and the projection cells.
- **The Cherokee window.** Keys written after 00030 and before the Cherokee
  fix hold the small-letter form. None are expected.
- **Precedent for a fix.** The parties and entities claim keys are already
  checked by module-prefixed IMMUTABLE functions in CHECK constraints
  (`00009`, `00011`).

### 3.6 Stored-file downloads (G-6)

| Route | Transaction | Writer | Spec |
|---|---|---|---|
| `getReleaseContent` (Reporting) | ends before streaming (F-38) | `WriteAttachment` | REQ-01-478b |
| `getReportCompositionExportContent` (Composition) | none while streaming (F-38) | `WriteAttachment` | REQ-RC-136 |
| `getRetainedReportArtifactContent` (Reporting) | held for the whole download (`retained_artifact_routes.go:57`, `:106`) | `WriteAttachment` | REQ-RPT-046pb: "Authorization and file selection share one read transaction; closing the reader releases it." |
| `getCommittedImportSourceContent` (Imports) | held through `io.Copy` (`committed_source_reads.go:304-309`, verified) | hand-set headers and `io.Copy` (verified) | REQ-01-685 and AC-653: attachment, `no-store`, `nosniff`; no transaction rule |

- **Both stores fit `chunkio` exactly.** Each holds immutable 64 KiB chunks
  with ordinals from 0, and no production path deletes them.
- **The Imports route has three more defects:**
  - It sets no write deadline, and the server sets no `WriteTimeout`.
  - It holds no last piece back. The digest is checked when the last chunk is
    read, after `io.Copy` may already have written it. A corrupt source is
    then likely delivered in full before the abort, which a Phase 0 probe
    will confirm.
  - It sends no `Content-Security-Policy: sandbox`.
- **Duplicated readers.**
  - Reporting keeps its own `retainedArtifactReader`, a `verifiedMemberRead`
    wrapper, and a COPY chunk writer that duplicates `chunkio.Rows`.
  - Imports keeps `newCommittedBlobReader`, which has four callers. Three are
    transaction-bound and stay so: apply dedupe, bundle export and bundle
    import compare.
- **No test covers the hard cases.** Neither route has a test for a paused,
  stalled, deleted or corrupt download.

### 3.7 View-query text comparison (G-7)

**The spec already requires the fold.** REQ-01-488 requires the shared
substrate: the field contract's normalization, then locale-independent Unicode
case folding. REQ-01-042 (prefix, full_text), REQ-01-310 (text sorts) and
REQ-01-046 bind to it. REQ-01-504 keeps it from redefining collection
identity. The code departs from it in five places.

1. **Prefix and equality.** Paths are under
   `internal/modules/projections/internal/queryengine`.

   | Site | SQL | Query value |
   |---|---|---|
   | Generic engine, prefix (`engine.go:382-391`) | `lower(...)` | `FoldCase`, then `strings.ToLower` (verified) |
   | Generic engine, eq (`engine.go:575-610`, `:634-645`) | `lower(...)` | `comparableFilterValue` lowers every text value, including eq-only text (verified) |
   | Hosts and Identities, prefix and eq (`host.go:369-377`, `:396`, `:411`) | `lower(...)` | `FoldCase` with no `ToLower` |

   Folding the query value applies only to the `case_folded_string` kind,
   which `viewquery` assigns when a field allows `prefix`
   (`query.go:1045-1061`). The rule comes from a heuristic, not from the field
   contract.

   The mismatches:
   - `Straße` folds to `strasse`, but `lower()` keeps `straße`.
   - On Hosts and Identities a Cherokee query never matches.
   - On the generic engine, `ToLower` hides the Cherokee case by accident.
2. **Sorts.** Every text sort orders by the raw column in byte order
   (`engine.go:321-341`, `host.go:156-169`, `identity.go:155-168`), so "Zeta"
   sorts before "alpha". The one exception is `identity.email`, which is
   `citext` and so compares through `lower()`.
3. **Tag filters.** `contains_any` and `contains_all` compare
   `rt.normalized_tag_name` with values that are only `NormalizeLine`d
   (`engine.go:553-573`, `query.go:834-843`, verified). The filter `Rough`
   misses the tag `rough`.
4. **Continuation.** A cursor position stores the served cell value
   (`querypage/location.go:18-32`, verified), and the keyset compares
   `OrderExpr` with that raw value (`querypage.go:54-80`).
   - For enum fields `OrderExpr` is an integer `CASE`
     (`artifact.go:242-256`), but the bound value is the enum token. Page 2 of
     an enum sort is likely to fail; a Phase 0 test will confirm it.
   - A change to the sort's meaning would not invalidate old cursors.
     `CursorVersion` is `pagination.cursor.v2`.
   - The entity candidate route orders by raw `display_name`
     (`entities/candidates/reader.go:113-115`). REQ-01-676 says it follows the
     entity view's text comparison.
5. **The web's group order.**
   - `compareWorkbookGroupValues` (`apps/web/src/workbook/models/workbookQuery.ts:27-35`)
     uses JavaScript `<`, which is case-sensitive, in UTF-16 order, and
     ignores enum vocabulary order. REQ-03-229 requires the grouping key's
     normal sort comparator.
   - `canonicalStringValues` sorts filter values with `localeCompare`, while
     the server uses byte order. The low-risk drift is self-consistent on the
     client.

**Related facts:**
- No index or generated column uses `lower()`, `casefold()` or `normalize()`.
  The database collation is builtin `C.UTF-8`.
- AC-044 sorts `timeline.activity_synopsis_text` on the 20,000-row large-grid
  fixture: ≤250 ms p95 for the first useful viewport and ≤1.0 s for the
  stable one.
- `saved_views.query_json` stores canonical filter values. Saved-view bundle
  import re-normalizes them and requires exact equality
  (`savedviews/incident_bundle_portability.go:452-458`), so any change to a
  canonical form must rewrite the stored views.
- Whether `casefold()` and `normalize()` are IMMUTABLE on the pinned image is
  not yet verified (W-02).

### 3.8 Stale tracker text (G-8)

In `report-builder-build-tracker.md`:

- **§6 intro:** says "Q14 is open", but Q14 was settled by SU-26.
- **BW-6.4 to BW-6.7 row:** its note about up to three Evidence reads per image
  is outdated, and the corrected statement must keep the crop-change caveat
  from 3.4.
- **Phase 9 row:** still lists "repeated Evidence reads… (crop grid)" as open;
  this plan now carries it.
- **F-38 note:** says both routes stream inside their transaction "as their
  adopted text says", which is true only for Reporting.
- **BW-7.1 and BW-7.5 known limits:** should point to G-2, G-3 and G-1.

### 3.9 W-02 probe results (2026-12-18)

- PostgreSQL 18.6 reported immutable `casefold` and `normalize`. An index
  and CHECK with `pg_unicode_fast` both succeeded under the schema owner.
  The scratch table was rolled back. For finding.state, the first page
  ended on `open`. The second page failed with `integer > text`. Ranking
  the parameter with the same CASE returned `closed`.
- Chromium with the pinned deck profile rendered 300/300 (seed 7),
  both enclosing-group cases, a group pair, nested direction changes and
  a state diagram. Repeating with an explicit model parse also passed.
  Another 48 group and nested variants passed. The inferred ELK failure
  in §3.3 has no reproducer in these sets. Remove the tolerance and pin
  these cases. Only change layout logic for a demonstrated failure.
  Baseline frame size was 5,899,272 bytes.
- A scratch HTTP server with the committed reader's Read implementation,
  a corrupted final chunk and the existing copy/abort path reported
  `source_changed`. Its client received all 1,049,810 declared bytes
  without error. A held last piece is necessary.
- No affected stored values in saved-view, workbook and bundle fixtures
  (tag sets already lowercase, no stored enum prefixes). The developer
  database had zero saved views. Q-3 does not authorize a rewrite on these
  results. WS-B5 confirmed the same counts.
- AC-044 p95 in ms, first useful / stable, run `fu-base` passed all six
  rows. Filter 212.1 / 228.0, group 166.4 / 201.9, sort 214.2 / 215.0.
- Both authorization events produce `conceal`. Neither invalidates images.
  The workspace closes its store on effect cleanup only and omits account
  identity from its dependencies.

## 4. Owner decisions

| ID | Decision | Recommendation | Needed by |
|---|---|---|---|
| Q-1 | Authorize migration 00057 (Projections): add `fqdn text` to `host_grid_projection` and backfill it from `hosts`. | Approve. | Phase 2, WS-C |
| Q-2 | Authorize migration 00058 (Links): IMMUTABLE `links_tag_label_key_v1(text)`, audit and repair `record_tags.normalized_tag_name`, abort on a collision or a drifted history value, then add `CHECK (normalized_tag_name = links_tag_label_key_v1(tag_name))`. | Approve. | Phase 3, WS-B |
| Q-3 | Authorize migration 00059 (Saved views): rewrite the canonical filter values in `saved_views.query_json` whose form G-7 changes. W-02 measures whether any change. | Approve if W-02 finds affected forms; otherwise drop. | Phase 3, WS-B |
| Q-4 | Keep both deck layouts and release ELK. | Approved, see §14. | FU-3 |
| Q-5 | Apply FU-1 through FU-3 as scoped. | Approved. Review behavioral or scope changes. | WS-A |
| Q-6 | Keep O-1 separate and retain this tracker. | Approved. | WS-G |
| Q-7 | Remove unsupported enum prefixes. | Preserve equivalent stored views and stop on unrepresentable filters. | WS-B2, WS-B5 |
| Q-8 | Fix reproducible ELK failures while preserving successful layouts. | Review any new refusal rule first. | WS-E2 |

## 5. Gap register

### G-1. Host text search reads the FQDN outside its projection

**Remediation.**
- Add `fqdn text` to `host_grid_projection` (migration 00057, Q-1).
- Carry `FQDN` through `HostProjectionInput`, `hostProjectionSourceSQL` and
  `UpsertHostRowsTx`, so every refresh and rebuild writes it.
- Map `host.fqdn` to `p.fqdn` in a text-source map kept separate from
  `hostSortExpressions`, which is also the sort allow-list.
- Delete the subquery and the policy binding together.
- Add a structural test: every `full_text` source field of every surface
  resolves to a column of that surface's base projection, so no text
  predicate can leave its projection again without failing a test.

**Areas.** Implementation (migration, Entities projection provider,
Projections storage and query engine, projection SQL policy) and tests. No
spec change, because REQ-01-358 already requires it. The build tracker's
BW-7.5 note changes.

**Rationale.**
- A projection exists so that queries read one derived row. The subquery
  couples the query engine to the `hosts` table's shape.
- It also needs a policy exception that invites more.
- It runs an index probe per row on every host text search.

**Long-term benefit.**
- Every surface follows one pattern, so text search over projections has one
  rule and no exceptions.
- Host search cost no longer depends on another module's table.
- The policy file loses its only text-source exception.

**Compatibility and migration.**
- The new column is nullable and is backfilled in the migration under `LOCK`,
  as 00030 did.
- Restore rebuilds the table anyway, since it is `excluded_rebuildable`.
- Bundles do not carry projections.
- Down drops the column.
- No route, response or contract changes.

**Risk if left.**
- Host search slows as host counts grow.
- A change to `hosts` can break search with no projection-side test noticing.
- The exception sets a precedent for cross-module reads.

**Validation.**
- A host whose FQDN alone holds the term is found.
- After a source fixture changes only the create-only FQDN and refreshes the projection, the old term no longer finds the
  host and the new one does.
- A rebuilt projection matches a refreshed one.
- `EXPLAIN` of a host text query shows no subplan on `hosts`.
- `OPERATION=harness.projection_sql_check` passes with the binding removed.
- The structural text-source test fails when a subquery is put back (mutation
  run).
- The migration's Up/Down probe compares the catalog.
- `TestFullTextSubstrateMatchesTheQuery` and `TestTextPredicates_Integration`
  still pass.

### G-2. The flowchart reader refuses HTML named references

**Remediation.** Model the pinned DOMPurify decoding exactly, as follows.

- **When it applies:** to a label that contains `<`, the reader applies the
  HTML tokenizer's character-reference rules for text content.
- **Named references:** the full WHATWG named-reference table, including the
  legacy names that decode without a semicolon.
- **Numeric references:** hex as well as decimal, with the parser's
  replacements for null, out-of-range values, surrogates and the C1 range.
- **Serialization:** the serializer's re-escaping of `&`, `<`, `>` and NBSP.
- **Box labels:** the second decode and purify step applies to every name.
- **The table:** a generated, pinned artifact,
  `packages/slide-kit/src/generated/html-named-references.ts`.
  - `make generate` writes it from a declared, version-pinned dev dependency
    of the generator (`entities`).
  - It is listed in the generated-artifact policy.
- **Markdown labels** keep refusing a leftover `&`. Mermaid's markdown path is
  a separate decoder, and modeling it is not worth its cost; the drawer's
  "cannot read line N" message stays for them.
- The writer is unchanged: it keeps escaping `&`, so written labels never
  contain a reference.

**Areas.** Implementation (slide-kit reader, a generator under the existing
generate graph, the policy entry) and tests (Node unit tests and a
browser-side differential test). The build tracker's BW-7.1 note changes. No
spec change: Report Composition 2.2.0 already lets the builder keep text it
cannot read, so reading more of it is an implementation improvement.

**Rationale.**
- The reader's contract is to show exactly what Mermaid draws. A partial table
  is a guess.
- The exact rule is small and stable: the WHATWG table is frozen by design.
- It can be checked mechanically against the browser that draws the chart.

**Long-term benefit.**
- Pasted Mermaid that uses `&nbsp;`, `&rarr;` or `&copy;` with `<br>` stays
  editable as a drawing.
- One generated table replaces ad-hoc cases, and the differential test catches
  any drift after a DOMPurify or Chromium upgrade.

**Compatibility and migration.** None. More charts can be edited as drawings,
and stored text and bytes are unchanged.

**Risk if left.**
- Analysts lose drawing editing for a whole chart because of one reference.
- The muted message is easy to miss.
- The partial model invites further one-off additions.

**Validation.**
- A browser differential test sanitizes each entry of the table through the
  page's own DOMPurify: every name with and without its semicolon, in text
  with `<br>`. The kit's decode-and-serialize model must agree with it for
  every entry.
- A sample of full Mermaid renders per label kind (box, arrow, group) must
  draw the text the reader shows.
- `A[R&notes<br>x]` and `A["x&nbsp;<br>y"]` now read.
- The 1,000-chart byte-for-byte round trip still passes.
- Removing one table entry makes the differential test fail (mutation run).

**Rejected.** Decoding with the browser's `DOMParser` at run time: it is
environment-dependent and would break the Node tests' determinism. A
hand-picked subset of names: tactical.

### G-3. Flowchart layout is unpinned and split across two engines

**Remediation.**

1. **Pin both profiles.** Use ELK for unplaced flowcharts, state diagrams
   and generated release flowcharts. Hand placement uses the existing
   dagre-based plug-in. Correct reproducible failures in the pinned ELK
   integration without switching engines on failure.

2. **Split the failure reasons.** A chart that parses but cannot be laid out
   fails as `diagram_layout_failed`, not `diagram_unparsable`. This runs
   through the kit, the builder's drawer message and announcement, the
   export's refusal, `export_stage.go`'s accepted reasons, the web's list of
   export failure reasons and Table 11-B.
3. **Leave the drawing session on any fault.** An active session is left
   whenever the current text has no current drawing, not only on a null chart
   or a misread line.
4. Draw all 300 charts without a failure allowance. Exercise arrows to
   enclosing groups with and without direction, group pairs, nested directions
   and cross-group box edges. Preserve successful layouts. No new refusal
   without maintainer review.
5. Retain ELK inside the isolated frame. Keep it out of application startup.

**Areas.**
- Specification (FU-3):
  - Report Composition REQ-RC-115 and §9.3: the engine;
  - REQ-RC-111, Table 11-B and §12: the new reason;
  - conditionally, Table 9-A;
  - Design: the drawer message;
  - Reporting: a release-profile statement, if its text lists the profile's
    settings.
- Implementation: the slide-kit profile and `diagram.ts`, the frame bundle,
  the renderer's deck page, `SlideEditor`, the web reason list and Go
  `export_stage`.
- Tests and the analyst guide.

**Rationale.**
- Today the engine is whatever Mermaid's default happens to be.
- Placing one box switches engines and moves every other box, contradicting
  REQ-RC-115's "arranges every box first, then moves".
- Analysts are told a parsing chart "does not parse", and the editor can keep
  writing against a drawing that no longer exists.

**Long-term benefit.**
- A Mermaid upgrade can no longer silently change every deck and release
  layout; an engine change becomes a deliberate edit with visible goldens.
- Explicit profiles make placement transitions testable.
- Correct reasons make failures diagnosable.
- Successful layouts stay stable across the repair.

**Compatibility and migration.**
- The first and last placement still switch engines and may rearrange
  unplaced boxes. Existing successful drawings, state diagrams, releases
  and stored PDFs keep their output.

- The new failure reason is additive in a closed vocabulary, so clients must
  learn it, which W-10 does.
- No migration.

**Risk if left.**
- A dependency upgrade silently changes every deck and release layout.
- An undocumented engine transition surprises analysts.
- Wrong failure messages mislead analysts.
- A stale drawing session can save positions for boxes that are no longer
  drawn.

**Validation.**
- The profile test sees explicit engine names.
- Repeated drawings in each profile agree. First and last placements select
  the correct engine. Confirm hand placement and builder/PDF agreement.
- 300 of 300 generated charts draw, and each new fixture draws.
- Any refused construct reports its Table 9-A name.
- A forced layout failure shows `diagram_layout_failed` in the builder and in
  the export Job.
- The drawing session ends on a layout failure (browser unit test).
- Release goldens are byte-identical.
- ELK stays in the frame. No frame code enters application startup.
- Mutations fail tests: removing the deck engine name; mapping layout failures
  back to `diagram_unparsable`.

### G-4. Builder image reads repeat whole-file Evidence reads

**Remediation.** Restructure the image pipeline into a verified source layer
and a paint layer, with the Evidence decision kept per paint.

1. **Verified source cache.**
   - Keyed by `(evidence_record_id, file_sha256)`. It holds the redeemed,
     digest-checked, Exif-stripped bytes and their header grid.
   - It has its own byte budget, least-recently-used, bounded by the preview
     size ceiling.
   - It is dropped on `forget`, on any record-withholding result, on
     `file_changed`, on authorization loss and on `close`.
2. **A fresh Evidence decision per paint.**
   - Every show and every crop or cover change still issues a preview handle,
     and still checks the incident, the `image_inline` kind and that the
     handle's `sha256` equals the cached digest.
   - Only the redeem, hash and parse are skipped when the source is cached. A
     cache miss redeems as today.
3. **One decoded bitmap.** The block whose image controls are open keeps one
   decoded bitmap, closed on deselect or `forget`, so crop and cover edits
   repaint without decoding.
4. **The crop grid uses the store.** It reads its grid from the source layer,
   and its two direct `readEvidenceImage` calls go.
5. **Crop changes keep the handles.** Reuse only the already painted
   overlap with new covers applied while a fresh decision is pending.
   Keep newly exposed areas hidden until the approved repaint.
6. **Thumbnails never show fewer covers.** During `thumbnailPause` a thumbnail
   paints the new covers over its last pixels at once, or hides.
7. **Authorization loss closes the store.** Verify that `authorization_revoked`
   and `authorization_lost` close it, and fix it if they don't.

**Areas.**
- Specification (FU-3 C3): REQ-RC-120 allows reusing bytes redeemed in the
  same builder session under a handle naming the same `sha256`, with a handle
  issued for every paint.
- Implementation: `apps/web/src/reportBuilder/view` and `editor`.
- Tests, and the view README and the build tracker.
- REQ-RC-121, REQ-RC-122 and REQ-04-046f/g are unchanged.

**Rationale.**
- The per-paint handle keeps the security property ("shown exactly while
  Evidence would preview it"): every paint still asks Evidence.
- What repeats today is pure byte work on immutable content whose digest the
  handle already names.
- Splitting the source layer from the paint layer gives each a single job and
  makes the crop grid a store client rather than a second reader.

**Long-term benefit.**
- Crop and cover edits cost one small POST instead of a full download, hash
  and decode of up to 40 megapixels.
- Evidence load falls accordingly.
- The REQ-RC-122 guarantee holds in every view, thumbnails included.
- New image features (marks, rotation) reuse the same two layers.

**Compatibility and migration.**
- No server change and no stored data.
- The number of handle issues is unchanged, and redeems fall.
- Budget 32 MiB for source bytes plus one selected bitmap, in addition to the PNG store.
- Needs FU-3 C3.

**Risk if left.**
- Slow, heavy crop and cover edits.
- Handles vanish mid-edit.
- Thumbnails briefly less covered than the deck, a privacy-relevant breach of
  REQ-RC-122.
- Possibly images kept after authorization loss.

**Validation.** A counting test through the real Evidence client against a
mocked server:
- N crop or cover changes make N handle issues and one redeem;
- opening the drawer and the crop grid make no extra redeem;
- a record change notice makes the next paint redeem;
- a handle whose `sha256` differs withholds the image and drops the cache.

Browser tests:
- the crop handles stay through a crop change;
- a thumbnail is never less covered at any point of the pause;
- authorization loss clears shown images.

Unit tests cover the budget eviction.

Mutations that must fail a test:
- skipping the handle issue on a cached paint;
- not dropping the cache on withholding;
- removing the thumbnail cover paint.

### G-5. Stored tag keys can drift from the fold

**Remediation.** Migration 00058 (Links, Q-2):

1. **A key function.** Create an IMMUTABLE `links_tag_label_key_v1(text)` whose
   body applies NFC before the SQL fold used by the full-text substrate.
   `casefold(translate(normalize(x, NFC), capitals, lowercase) COLLATE pg_unicode_fast)
   COLLATE "C"`, with the bridge as literals.
2. **Audit and repair.** Recompute every `record_tags.normalized_tag_name`.
   Repair rows whose new key collides with no other active tag on the same
   record. Abort, with counts, if any collision remains or if a key stored in
   Links history values differs. History records are immutable, and none are
   expected.
3. **A check.** Add
   `CHECK (normalized_tag_name = links_tag_label_key_v1(tag_name))` to
   `record_tags`.
4. **A parity test.** Over every Unicode scalar value, Go `TextSortKey` must
   equal the SQL function.

A future fold change, whether a Unicode upgrade in Go or PostgreSQL or a fix
like Cherokee, then fails the parity test. It must ship as a versioned
`_v2` function with its own migration, not as silent drift.

**Areas.** Implementation (migration, schema ownership manifest entries for
the function and the constraint) and tests. No spec change: REQ-01-494 and
REQ-01-322 already define the key.

**Rationale.**
- The stored key is authoritative data, used by uniqueness, merge dedupe,
  history and bundles, but it is computed by code whose fold can change.
- An abort-only audit (00030's approach) catches drift once. A CHECK makes
  drift impossible to store.

**Long-term benefit.**
- Fold changes become explicit, versioned migrations.
- Restore and import can no longer meet the deployment's own data as
  non-canonical.

**Compatibility and migration.**
- No data change is expected; at most a few Cherokee keys are repaired.
- Go already writes canonical keys, so the CHECK adds only write-time
  validation.
- Down drops the constraint and the function.
- If W-02 finds `casefold` is not IMMUTABLE, the CHECK falls back as K-1
  describes.

**Risk if left.**
- Silent duplicate tags per record and failed dedupe after the next fold
  change.
- A refused logical restore of the deployment's own data, discovered only when
  it is needed.

**Validation.**
- A migration test seeds a Cherokee small-form key: it is repaired.
- It seeds a colliding pair: the migration aborts with its message.
- The CHECK rejects a non-canonical insert.
- The scalar parity test passes.
- The restore, bundle and revision round trips pass.
- An Up/Down probe compares the catalog.

### G-6. Stored-file downloads hold a read transaction

**Remediation.** Define the download pattern once and route all four
chunked-file downloads through it.

1. **Spec (FU-2).** A new Core 01 requirement, the next free number
   (REQ-01-721), says:
   - authorization and file selection share one read transaction, which ends
     before any byte streams;
   - each chunk is then read by its own statement and verified against the
     selected file's size and SHA-256;
   - the final piece is held back until the digest verifies, and a failure
     aborts the response;
   - each written piece has a deadline;
   - attachment disposition, `no-store`, `nosniff` and the sandbox policy
     apply.

   REQ-01-478b, REQ-RC-136, REQ-RPT-046pb and REQ-01-685 cite it, and
   REQ-RPT-046pb's held-transaction sentence goes.
2. **Reporting retained artifacts.** Admit and select in a short transaction,
   then stream through `chunkio.Open` over a pool source with
   `WriteAttachment`.
   - `retainedArtifactReader` and the redundant second digest pass are retired for this reader. Other member readers retain the fallback wrapper.
   - Bundle export and Recovery read through `chunkio` with a
     transaction-bound source, and `OpenMember` declares
     `VerifiesSealedContent`.
   - The COPY writer is replaced by `chunkio.Rows` if W-07 shows the two are
     equivalent.
3. **Imports committed sources.** The same, keyed by
   `(content_sha256, chunk_ordinal)`, with the stored media type kept.
   - The other transaction-bound callers of `newCommittedBlobReader` move to `chunkio`
     with transaction-bound sources.
   - The session-source `sourceReader` stays, because it reads different
     storage.
4. **The orphan-chunk `count(*)` check leaves the read path.** Contiguous chunk
   order is a write-time and admission-time property (REQ-RPT-046pa: checked
   "during publication, re-export and Recovery admission"). The read path
   verifies size and digest, which determine the served bytes.

**Areas.** Specification (FU-2: Core 01, Reporting, Report Composition, Core
04 acceptance), implementation (Reporting, Imports, Incident Bundles callers),
tests, and the build tracker's F-38 note.

**Rationale.**
- Four routes doing one thing three different ways is the defect.
- A held transaction pins a pool connection and a repeatable-read snapshot for
  as long as a client reads, so a slow client holds database resources.
- The Imports route can hand a client a complete corrupt file.

**Long-term benefit.**
- One rule and two primitives (`chunkio`, `WriteAttachment`) for every stored
  download.
- Each new file route inherits integrity, deadlines and sandboxing by
  construction.
- Less code: two readers, a wrapper and a writer are deleted.

**Compatibility and migration.**
- No route shape changes. Imports responses gain
  `Content-Security-Policy: sandbox; default-src 'none'`, which is harmless
  for an attachment.
- A corrupt file now fails before its last byte, so a client never sees it as
  complete.
- No migration.

**Risk if left.**
- Pool exhaustion and vacuum blocking from slow or paused downloads.
- Corrupt committed sources delivered as complete files.
- A route with no write deadline, open to slow-reader pinning.

**Validation.** For each of the two routes:
- a paused download leaves no `idle in transaction` session
  (`pg_stat_activity`);
- a corrupt or deleted chunk mid-stream ends the response before
  Content-Length bytes arrive;
- a stalled client is cut off by the deadline;
- the bytes and headers are otherwise unchanged.

The existing transfer and corpus tests pass. Mutations that must fail a test:
- holding the transaction;
- not holding back the last piece;
- bypassing `WriteAttachment` in Imports.

### G-7. View-query text comparison does not follow REQ-01-488

**Remediation.** Three parts share one fold: Go `fieldnorm.FoldCase` for query
values, and one SQL fold helper (`querypage.FoldSQL(expr)`, generalized from
F-40's `FoldedTokenSQL`) for column values. A scalar parity test across every
Unicode scalar value, including symbols with case folds such as Ⓐ that the
full-text test excludes, keeps the two equal.

**G-7a. Filters.**
- **The field contract decides the comparison.** Generated view-schema data
  says whether a field is enum, case-insensitive text or exact text; the
  "allows prefix" heuristic goes.
  - Enum fields compare exactly. Remove unsupported prefixes from discovery and validation. Rewrite equivalent saved prefixes as equality sets and stop on any non-equivalent conversion.
  - Case-insensitive text compares `FoldSQL(column)` with the `FoldCase`d
    value, for both `eq` and `prefix`.
- **Remove the extra lowering.** `strings.ToLower` and `comparableFilterValue`
  go from `engine.go`.
- **Replace `lower()`** in the generic engine and in `host.go`.
- **Tag members are keyed before comparison.** In `viewquery`, tag collection
  members are normalized with the `tag_label_v1` key (`TextSortKey`).

**G-7b. Sorts and continuation.**
- **Text sorts order by `FoldSQL(expr) COLLATE "C"`,** with the existing tuple
  tail ending in `record_id`.
- **One sort-key function per field.** Each `Field` gets one, which the keyset
  applies to both the column and the bound position value:
  - text: `FoldSQL($n)`;
  - enum: the vocabulary `CASE` applied to `$n`.

  Cursors keep carrying display values but compare in key space, which also
  fixes the enum continuation.
- **Old cursors are rejected.** The cursor scope of every route ordered by the
  text substrate gains a comparison-semantics identifier
  (`text_comparison: "fold.v1"`), so an old cursor is rejected and never
  reinterpreted. Those routes are the workbook view query, the Host and
  Identity readers, and entity candidates. A global `CursorVersion` bump was
  rejected: it would invalidate unrelated routes.
- **Entity candidates follow** (REQ-01-676).
- **Measure AC-044 before and after.** If the folded sort exceeds its budget,
  store rebuildable projection sort keys rather than indexing long text, whose
  btree key is limited to 2,704 bytes.

**G-7c. Web group order.**
- **A generated fold table.** `make generate` writes a compact,
  range-encoded table from Go `FoldCase`, the single authority, as it already
  generates the token separator pattern from `IsTokenRune`.
  - It is loaded lazily when grouping by a text field, to keep the first-load
    budget.
  - A parity test checks it against a Go-generated fixture over every scalar
    value.
- **`compareWorkbookGroupValues` takes the field's comparator:**
  - nulls last;
  - enums in vocabulary order;
  - text folded, with distinct keys that fold equal ordered by scalar order;
  - other types natural.
- **Code point order for set values.** `canonicalStringValues` sorts by code
  point, to match the server's canonical set order.

**Saved views.** W-02 counts the stored `query_json` values whose canonical
form changes; the tag members and the eq values of reclassified fields are
candidates. If any change, migration 00059 (Q-3) rewrites them with the SQL
fold. A Go integration test then reloads every saved view and asserts
canonical equality.

**Areas.**
- Specification (FU-1):
  - Core 01 REQ-01-488: names full default case folding, applied identically
    to stored and query values and compared by scalar order;
  - REQ-01-042: tag members keyed by `tag_label_v1`;
  - REQ-01-559: cursors bind comparison semantics;
  - Core 03 REQ-03-229: the group tie-break;
  - Core 04: new acceptance criteria.
- Implementation: `viewquery`, `queryengine`, `querypage`, `pagination`
  scope, entity candidates, web workbook models and grid adapter.
- A generated artifact, migration 00059 if needed, and tests.

**Rationale.**
- The spec already requires one comparison, but the code has three: `lower()`
  in SQL, `FoldCase` plus `ToLower` in Go, and raw order in sorts and on the
  web.
- Choosing the comparison by contract rather than by operator removes a
  heuristic.
- Applying one key function to both keyset sides makes continuation correct
  for every field kind.

**Long-term benefit.**
- Case-insensitive behaviour is the same in filters, sorts, groups, tags,
  candidates and full text.
- A fold change is detected by parity tests and versioned in the cursor scope.
- New fields get correct comparison from their contract, with no new SQL.

**Compatibility and migration.**
- **Results change.** Case variants and ß now match, and text sorts become
  case-insensitive.
- **Cursors.** Open cursors on the affected routes are rejected once, and the
  web restarts paging from the top; W-15 verifies that.
- **Saved views** may need migration 00059.
- No route shape changes.

**Risk if left.**
- Wrong results for non-ASCII case variants.
- A case-sensitive sort that contradicts the spec.
- Tag filters that miss differently cased input.
- A likely failure when paging an enum sort.
- Group order on the web that disagrees with the server's comparator.

**Validation.**
- The scalar parity test passes.
- Integration tests:
  - `Straße` and `STRASSE` match under `eq` and `prefix` on the generic,
    Host and Identity paths;
  - Cherokee matches on Hosts;
  - "alpha, Beta, gamma, Zeta" sort in that order;
  - page 2 and Locate work over case variants and over an enum sort;
  - an old cursor is rejected;
  - tag `Rough` matches tag `rough`, while enum operands remain exact;
  - candidates order like the entity view.
- Web unit tests cover group order and fold parity.
- The saved-view reload test passes.
- AC-044 stays within its limits.
- Mutations that must fail a test:
  - restoring `lower()`;
  - dropping the tag key;
  - dropping the keyset key function;
  - restoring the web's raw `<`.

### G-8. Stale tracker text

**Remediation.** Correct the five statements in 3.8, each pointing to the gap
that now carries the work.

**Areas.** Documentation only.

**Rationale.** The tracker is the handoff record; a false "done" or "open"
misleads the next session.

**Long-term benefit.** The build tracker states only true things, and every
open item has one home.

**Compatibility and migration.** None.

**Risk if left.** Work is repeated or skipped; the crop-handle claim would hide
a usability defect.

**Validation.** Each corrected line names its gap in this tracker, and `make
lint-markdown` passes.

### 5.9 Outside this plan

| Item | Disposition | Reason |
|---|---|---|
| O-1 Identity case-insensitivity rules differ (`citext` for `users.email`, `identities.email` and `entity_aliases.normalized_text`; ASCII for Party email claims; `rollbackprovider/collections.go:330-331` reads `lower(normalized_text::text)`) | Separate effort (Q-6). G-7 no longer depends on `citext` for queries, because `identity.email` sorts and filters through `FoldSQL`. | REQ-01-504 keeps identity apart from query folding. Unifying identity changes which values are duplicates, so it needs a collision audit and an email-semantics decision (SP-1 in the Parties tracker is still proposed). |
| O-2 `network_flow_graph_views.normalized_display_name` uses `strings.ToLower`, and its index looks unused | Report to the Network Flow owner. | It is not view-query comparison; it needs its own check of uses before dropping or re-keying. |
| O-3 Recovery restore while serving | Report to the Recovery owner. | The research could not verify it; G-6 does not depend on it, because restore runs on a target that is not serving by design. |

## 6. Workstreams

| WS | Gaps | Content | Depends on |
|---|---|---|---|
| WS-0 | G-8, all | Baseline, probes, owner decisions, tracker cleanup | none |
| WS-A | G-3, G-4, G-6, G-7 | Draft and adopt FU-1 to FU-3 | WS-0 |
| WS-C | G-1 | Host projection FQDN | WS-0 (Q-1) |
| WS-D | G-6 | Stored-file downloads | WS-A (FU-2) |
| WS-E | G-2, G-3 | Flowchart reader and layout | G-2: WS-0; G-3: WS-A (FU-3, Q-4) |
| WS-F | G-4 | Builder image pipeline | WS-A (FU-3) |
| WS-B | G-7, G-5 | Text comparison and tag keys | WS-A (FU-1), WS-C (shared `host.go`), Q-2, Q-3 |
| WS-G | all | Validation and handoff | all |

WS-B comes after WS-C because both edit `queryengine/host.go` and its tests.
It is also the widest change, so it lands after the others are settled.

Each row below is an independent workstream. Complete its regression tests
and mutation proof, then update §14 before starting the next row. The
parent IDs group related work and do not authorize overlapping edits.

| Order | Workstream | Acceptance focus |
|---|---|---|
| 1 | WS-0 | Baselines, G-8, owner decisions |
| 2 | WS-A | Specification and adoption |
| 3 | WS-C | Projection-local search |
| 4 | WS-D1 | Transfer primitives |
| 5 | WS-D2 | Retained artifacts and portability |
| 6 | WS-D3 | Committed sources and apply |
| 7 | WS-D4 | Deck admission and four-route proof |
| 8 | WS-E1 | HTML references |
| 9 | WS-E2 | Layout profiles and ELK repair |
| 10 | WS-E3 | Faults, editor lifecycle and visuals |
| 11 | WS-F1 | Verified sources |
| 12 | WS-F2 | Painting and editing |
| 13 | WS-F3 | Invalidation and authorization |
| 14 | WS-B1 | Shared comparison |
| 15 | WS-B2 | Filter contracts |
| 16 | WS-B3 | Ordering and cursors |
| 17 | WS-B4 | Stored tag integrity |
| 18 | WS-B5 | Conditional saved-view rewrite |
| 19 | WS-B6 | Web comparators |
| 20 | WS-B7 | AC-044 and integrated acceptance |
| 21 | WS-G | Final validation and handoff |

## 7. Phases

### Phase 0: decisions, baseline and probes

- **Entry:** this plan exists.
- **Work:** W-01 to W-03.
- **Exit:**
  - Q-1 to Q-5 are answered, or Q-3 is deferred to W-02's count.
  - Every probe in W-02 has a recorded result in section 3.
  - G-8 is done, and `make lint-markdown` passes.
- **Risk:** a probe overturns a recommendation (K-1, K-3). The affected gap
  entry is revised before Phase 1.

### Phase 1: specification

- **Entry:** Phase 0 exit.
- **Work:** W-04 and W-05. Implementation follows adoption.
- **Exit:**
  - FU-1 to FU-3 are adopted and applied.
  - Appendix J has their §J.1 paragraphs and §J.2 rows.
  - `make lint-markdown` passes.
- **Risk:** an anchor in the adopted text moved. Each part is dry-run against
  the live text before asking.

### Phase 2: independent implementation

- **Entry:** Phase 1 exit, and Q-1 for WS-C.
- **Work:** WS-C (W-06), WS-D (W-07, W-08), WS-E (W-09, W-10) and WS-F (W-11,
  W-12). Execute each numbered slice below sequentially. The tracker is updated after each workstream.
- **Exit:** each workstream's targeted rows, lints and source checks pass, and
  each new test is proven by a mutation run.
- **Risk:** an engine change could move the visual goldens. W-10 preserved
  successful layouts and verified the existing builder images twice.

### Phase 3: text comparison and tag keys

- **Entry:** Phase 2 WS-C done, FU-1 adopted, and Q-2 (with Q-3 if needed).
- **Work:** W-13 to W-19.
- **Exit:**
  - All G-7 and G-5 validation criteria are met.
  - AC-044 is measured within its limits.
  - The migrations' Up/Down probes pass.
- **Risk:** K-2 (sort cost) and K-6 (saved views).

### Phase 4: validation and handoff

- **Entry:** Phases 2 and 3 exit.
- **Work:** W-20 to W-23.
- **Exit:** section 13 is met.

## 8. Work items

### WS-0

- **W-01 (G-8).** Correct the five build tracker statements (3.8) and point
  each to its gap here. Markdown only.
- **W-02. Probes.** Run them from the scratchpad, with no tree edits; overlays
  and scratch tests only. Record each result in section 3.
  1. On the pinned PostgreSQL image, read `provolatile` for `casefold` and
     `normalize`, and confirm an index expression and a CHECK accept
     `casefold(… COLLATE pg_unicode_fast)`.
  2. Under the retained layout profiles, draw all 300 generated charts and the G-3
     fixtures. List any that fail.
  3. Write a scratch test that pages twice over an enum sort, to confirm or
     clear the keyset defect.
  4. Serve a committed source with a corrupted last chunk, and record whether
     the client receives Content-Length bytes.
  5. Count the stored saved-view values whose canonical form G-7 changes,
     across the fixture corpus and the dev database.
  6. Record AC-044's current numbers.
  7. Trace whether builder authorization loss reaches the image store.
- **W-03.** Ask Q-1 to Q-5 and record the answers in 14.1.

### WS-A

- **W-04.** Create `docs/handoffs/report-builder-follow-on-spec-drafts.md`
  and draft three units. Dry-run every anchor against the adopted text.
  - **FU-1, text comparison:**
    - C1: REQ-01-488 names the fold;
    - C2: REQ-01-310 says text sorts compare folded values by scalar order;
    - C3: REQ-01-042 says tag collection members are keyed by
      `tag_label_v1`;
    - C4: REQ-01-559 says a cursor binds its comparison semantics and a
      cursor issued under others is rejected;
    - C5: REQ-03-229 adds the tie-break for distinct keys that fold equal;
    - C6: Core 04 gets new acceptance criteria from AC-696, for comparison,
      continuation and group order.
  - **FU-2, stored-file streaming:**
    - C1: the new Core 01 requirement;
    - C2: REQ-01-478b, REQ-RC-136, REQ-RPT-046pb and REQ-01-685 cite it;
    - C3: Core 04 acceptance for paused, corrupt and stalled downloads on
      every route.
  - **FU-3, flowcharts and images:**
    - C1: REQ-RC-115 and §9.3 name the layout engines;
    - C2: REQ-RC-111 and Table 11-B add `diagram_layout_failed`;
    - C3: REQ-RC-120 allows source byte reuse;
    - C4: the Design drawer message;
    - C5 (conditional): Table 9-A construct;
    - C6 (conditional): the Reporting release profile statement.

  Each unit raises the version of every document it changes: Report
  Composition 2.6.0, and patch versions elsewhere.
- **W-05.** On adoption, apply the units, write the Appendix J records and
  the section 14 rows, and run `make lint-markdown`.

### WS-C (G-1)

- **W-06.**
  - Write migration 00057 with Up, Down and the backfill under `LOCK`.
  - Add `FQDN` to `HostProjectionInput`, the source SQL, the upsert and the
    rebuild.
  - Add the separate text-source map, then delete the subquery and the policy
    binding.
  - Add the structural text-source test.
  - Update `TestFullTextFilterSQL` and the `workbookscenariotest`
    serialization.
  - Checks:
    - the Projections and Entities owner rows;
    - the workbook text predicate row;
    - `OPERATION=harness.projection_sql_check`;
    - `make lint` with `CHECK=go` and `CHECK=backend-boundary`;
    - `source-check` with `CHECK=schema`;
    - the migration Up/Down probe;
    - mutation runs.

### WS-D (G-6)

- **W-07.** Retained artifacts and committed sources stream through
  `chunkio` and `WriteAttachment` after a short admission transaction. Move
  the transaction-bound callers, then delete the retired readers, wrapper and
  writer.
- **W-08.** Add the paused, corrupt and stalled tests for both routes, using
  `TestCompositionPausedExportDownload_Integration` as the template.
  - Register catalog rows.
  - Checks:
    - Reporting and Imports owner slices;
    - the Incident Bundles portability rows;
    - `make lint` with `CHECK=go` and `CHECK=backend-boundary`;
    - three mutation runs.

### WS-E (G-2, G-3)

- **W-09 (G-2).**
  - Generator, generated table, policy entry and reader change.
  - Node unit tests and the browser differential test, with catalog rows.
  - Checks: `make generate`, the slide-kit rows, the builder editor rows, and
    the table mutation.
- **W-10 (G-3).**
  - Profiles, the reason split through the kit, the builder, the export and
    the web, the session exit and the frame bundle.
  - Remove the generated-chart tolerance and add the fixtures.
  - Refresh only the builder visual goldens.
  - Checks:
    - the Report Composition and Reporting renderer rows (releases
      byte-identical);
    - the frame and bundle checks;
    - the visual pass twice;
    - mutation runs.

### WS-F (G-4)

- **W-11.** Source layer, per-paint handle issue, selected bitmap, crop grid
  through the store, crop repaint, thumbnail cover paint, and closing the
  store on authorization loss.
- **W-12.** Add the counting test, the browser tests and the eviction tests,
  with catalog rows.
  - Checks:
    - the builder view and editor rows;
    - the cover and PDF browser test;
    - `make lint` with `CHECK=types` and `CHECK=frontend`;
    - three mutation runs.

### WS-B (G-7, G-5)

- **W-13.** Add `FoldSQL` and the scalar parity test (Go `FoldCase`, the SQL
  fold, and later `links_tag_label_key_v1`), with catalog rows.
- **W-14 (G-7a).**
  - Choose the comparison by contract and remove `lower()` and `ToLower`.
  - Key tag members in `viewquery`.
  - Add the integration tests.
- **W-15 (G-7b).**
  - Folded text sorts and the per-field sort-key function in `querypage`.
  - The comparison-semantics identifier in the cursor scopes, and entity
    candidates.
  - Tests for continuation over case variants and enums, and for rejecting an
    old cursor.
  - Verify that the web restarts paging on a rejected cursor.
- **W-16 (G-5).** Migration 00058, with the repair and abort tests and the
  Up/Down probe.
- **W-17 (G-7, if Q-3).** Migration 00059 and the saved-view reload test.
- **W-18 (G-7c).** Fold table generator and loader, the web comparator, the
  `canonicalStringValues` order, the parity and group-order tests, and a
  first-load budget check.
- **W-19.** Measure AC-044 before and after, and take K-2's fallback if it is
  over its limits.
- Checks for the whole workstream:
  - the owner slices for Projections, workbook, Entities, Links, saved views
    and `platform.viewquery`;
  - the web workbook rows;
  - `make generate`;
  - the lints and source checks;
  - the mutation runs listed in G-7.

### WS-G

- **W-20.** Run one `make check` after the last source change. Investigate any
  failure before rerunning.
- **W-21.** Run one `make release-check`. The renderer profile, the migrations
  and the downloads changed, and the packaged probe exports a deck.
- **W-22.** Documentation:
  - the analyst guide (layout failure message, faster crops);
  - the slide-kit, view and storage READMEs;
  - the build tracker's known-limits lines.
- **W-23.** Write the handoff row in 14.2, and decide with the owner whether
  this tracker stays in `docs/handoffs/`.

## 9. Sequencing

```text
Phase 0  W-01  W-02  W-03
            |
Phase 1  W-04 -> W-05 (FU-1..FU-3)
            |
Phase 2  WS-C (G-1)  WS-D (G-6)  WS-E (G-3)  WS-F (G-4)   sequential slices per §6
            |
Phase 3  WS-B: W-13 -> W-14 -> W-15 -> W-16 -> W-17 -> W-18 -> W-19
            |
Phase 4  W-20 -> W-21 -> W-22 -> W-23
```

Ordering rules:
- Tracker updates are required between workstreams.
- No harness run is in flight while sources are edited.
- WS-B starts only after WS-C's `host.go` changes pass.

## 10. Verification plan

| Gap | Targeted proof | Mutation runs |
|---|---|---|
| G-1 | Host FQDN search, refresh and rebuild; `EXPLAIN` without a subplan; projection SQL check; migration probe | put the subquery back |
| G-2 | Table-wide DOMPurify differential test; label kinds; 1,000-chart round trip | remove a table entry |
| G-3 | Explicit engines; placement transitions; 300 of 300 charts; layout-failure reason; session exit; release goldens; frame bundle | drop the engine name; map back to unparsable |
| G-4 | Counting test; crop handles; thumbnail covers; authorization loss | skip the handle issue; keep the cache on withholding; drop the thumbnail cover paint |
| G-5 | Repair and abort migration tests; CHECK; scalar parity; restore and import round trips | remove the CHECK |
| G-6 | No idle-in-transaction session; corrupt and deleted chunks end early; deadline; exact bytes | hold the transaction; no held-back piece; bypass the writer |
| G-7 | Scalar parity; filters, sorts and continuation; tags; candidates; saved views; AC-044; web groups | restore `lower()`; drop the tag key; drop the keyset key; raw web `<` |
| G-8 | `make lint-markdown` | none |

Closing runs:
- one `make check` (W-20) and one `make release-check` (W-21) on the same
  tree;
- two visual passes with the existing goldens;
- AC-044 measured in W-19.

## 11. Compatibility summary

| Change | Who sees it | Migration |
|---|---|---|
| `host_grid_projection.fqdn` | nobody (internal) | 00057, with backfill |
| Named references read | analysts: more charts editable as drawings | none |
| Explicit layout profiles | Existing transitions retained. Repaired charts draw. | none |
| `diagram_layout_failed` reason | analysts and the export Job result | none; additive code |
| Image source reuse | analysts: faster crop and cover edits | none |
| Tag key CHECK and repair | Repairs current keys, aborts on active collisions or immutable history drift | 00058 |
| Downloads after a short transaction | clients: Imports adds a sandbox header; corrupt files fail before their last byte | none |
| Folded filters and sorts | analysts: case variants and ß match, case-insensitive order | none |
| Comparison-semantics cursor scope | clients: open cursors rejected once at deploy | none |
| Saved-view canonical values | No affected local views. Audit other deployments before upgrading. | 00059 skipped under Q-3 |
| Web group order | analysts: groups ordered case-insensitively, enums in vocabulary order | none |

No existing backup needs to stay restorable (owner decision of 2026-12-06),
and nothing here has been released.

## 12. Risk register

| ID | Risk | Mitigation |
|---|---|---|
| K-1 | `casefold` is not IMMUTABLE on the pinned image, so it cannot appear in a CHECK. | W-02 checks first. Stop for review if durable enforcement is infeasible. |
| K-2 | Folded sorts push AC-044 over its limits. | W-19 measures. Fallback: rebuildable projection sort-key columns written from Go `FoldCase`, never long-text indexes. |
| K-3 | An ELK failure cannot be fixed safely. | Stop for review before adding a refusal. |
| K-4 | Placement changes the engine. | Document and test the transition. |
| K-5 | The web fold table breaks the first-load budget. | Range encoding plus a lazy load on text grouping; W-18 measures. |
| K-6 | The saved-view rewrite misses a form. | The Go reload test asserts canonical equality for every stored view. |
| K-7 | A later Go `x/text` or PostgreSQL Unicode upgrade changes the fold. | Parity tests fail at the pinned image; the change ships as `_v2` functions and a new cursor comparison identifier. |
| K-8 | A rejected cursor strands a client. | W-15 verifies the web restarts paging; REQ-01-559 already allows rejection. |
| K-9 | Two writers on the shared query engine files. | WS-B waits for WS-C; one writer per file set in Phase 2. |
| K-10 | Migrations are not authorized. | Q-1 to Q-3. Without Q-1, G-1 stays open. Without Q-2, G-5 is audit-only through Go. |
| K-11 | Generated-artifact or catalog churn re-keys many units. | Batch the catalog edits per workstream, and run `make generate` once per workstream. |

## 13. Completion criteria

1. Every gap's validation criteria in section 5 are met and recorded in 14.2,
   with the checks and run roots.
2. FU-1 to FU-3 are adopted, applied and recorded in Appendix J.
3. Every authorized migration passed its Up/Down probe, and the schema source
   check passes.
4. One `make check` and one `make release-check` passed on the same final
   tree.
5. Each new test was proven by a mutation run, and the files were restored
   byte for byte.
6. The build tracker has no statement contradicted by the code (G-8), and its
   known limits point here.
7. O-1 to O-3 are handed to their owners, or recorded as declined.
8. Nothing is committed unless the owner asks.

## 14. Ledger

### 14.1 Decisions

| ID | Question | Answer | Date |
|---|---|---|---|
| Q-1 | Migration 00057 | Authorized | 2026-12-18 |
| Q-2 | Migration 00058 | Authorized | 2026-12-18 |
| Q-3 | Migration 00059 | Authorized only if W-02 finds affected values | 2026-12-18 |
| Q-4 | Layout | Keep ELK for unplaced charts, state and releases, dagre for placed charts | 2026-12-18 |
| Q-5 | FU-1 through FU-3 | Authorized within approved scope | 2026-12-18 |
| Q-6 | Identity | Separate follow-on, retain tracker | 2026-12-18 |
| Q-7 | Enum filters | Retire unsupported prefixes, convert equivalent saved filters, review exceptions | 2026-12-18 |
| Q-8 | ELK | Repair failures without changing successful layouts, review new refusals | 2026-12-18 |

### 14.2 Work log

| Date | Item | Status | Notes |
|---|---|---|---|
| 2026-12-18 | Plan | DONE | Written from three read-only research passes over code and spec. Key claims verified by direct reads: the subquery, the Imports writer, the tag filter value, cursor positions, the layout default, the failure mapping and the crop-grid reads. |
| 2026-12-18 | WS-0 | DONE | W-01 through W-03 complete. See §3.9 and §14.1. `make lint-markdown` clean. Run names here resolve under `.cartulary/test-results/`. AC-044 `fu-base` passed. Initial services-up `20261218T194934Z-p31564` lacked TLS configuration. Developer profile enabled the database probe, with all scratch writes rolled back. |
| 2026-12-18 | WS-A | DONE | W-04 and W-05 complete. [FU-1, FU-2 and FU-3](report-builder-follow-on-spec-drafts.md) applied within Q-5 and recorded in Appendix J. AC-696 through AC-700 added. No new refusal. `make lint-markdown` passed with zero trace findings. `fu-services` and `fu-cleanup` both exited successfully. |
| 2026-12-18 | WS-C | DONE | W-06. 00057 backfill and catalog traversal, provider, rebuild, projection-only FQDN and grant update. Workbook serialization already uses `to_jsonb(p)`. Shared token rules moved to fieldnorm to avoid importing pagination. One cache-maintenance error string fixed for ST1005. Original subquery failed `fu-cmut3` as intended. Corrected alias, fixture, grants and test transaction after `fu-cmut`, `fu-cmut2`, `fu-cwork`, `fu-cproj`, `fu-cproj2`, `fu-cbd`, `fu-cgo` and `fu-cgo2`. Passing runs under `fu-` include cgen, cdb, cproj3 (refresh, rebuild, EXPLAIN), csql, cquery, cwork2, cent, charness2 (owner row after invalid operation selection), cgo3, cbd2, cschema and cgenerated. |
| 2026-12-18 | WS-D1 | DONE | W-07 primitives. `Rows` preserves source errors including those delivered with the last bytes. Retained `WriteAttachment` deadlines and final holdback. Tests caught both losing the source error (`fu-d1bmut`) and sending the complete corrupt file (`fu-d1mut`). Writer restored byte for byte. `fu-d1a` and `fu-d1b` passed. |
| 2026-12-18 | WS-D2 | DONE | W-07 and W-08 retained artifacts. Pool-backed content after authorization, transaction-backed re-export and Recovery, common COPY and seal verification. `fu-d2mut` exposed the held transaction. Equality-only ordinal mutation missed a stray chunk (`fu-d2stray`), restored byte for byte. `fu-d2` passed exact, pause, corruption, deletion, stall, visibility and retention. `fu-d2bundle` passed. `fu-d2cat2` passed after sorting the row flagged by `fu-d2cat`. |
| 2026-12-18 | WS-D3 | DONE | W-07 and W-08 committed sources. Authorization, metadata and attribution share a snapshot, released before the HTTP stream. Apply deduplication, transfer and Recovery use bounded verified readers. Old writer failed the new sandbox assertion in `fu-d3mut`. `fu-d3`, `fu-d3bundle`, `fu-d3corpus` and `fu-d3cat` passed, including the four transfer scenarios and public bundle round trip. |
| 2026-12-18 | WS-D4 | DONE | W-07 and W-08 complete. Bound deck admission and selection to one short snapshot. Four routes now run the same HTTP proof, including 33 seconds of real backpressure, corrupted and missing final chunks, and byte-exact resume. Deck deletion and release heap checks retained. `fu-d4deck`, `fu-d4rel`, `fu-d4go` and `fu-d4bd` passed. Shared proof mutations recorded in WS-D1 through D3. |
| 2026-12-18 | WS-E1 | DONE | W-09. Generated 2,231 spellings from the pinned entities 8.1.0 dev dependency under Make. `fu-elock`, `fu-eboot`, `fu-egen2` and `fu-e1gen` passed after correcting the generator output path (`fu-egen`). Removing `copy;` in the generator (`fu-emutgen`) failed both tests (`fu-emut`). Restored all entries. `fu-e1` passed including 4,250 comparisons with Mermaid’s DOMPurify, box, edge and group renders, 1,000 round trips and editor tests. `fu-efmt`, `fu-e1types` and `fu-e1lint` passed. |
| 2026-12-18 | WS-E2 | DONE | W-10 profiles. Explicit ELK for unplaced charts, state and release, explicit placed dagre. Dropping the engine failed `fu-e2mut`. `fu-e2` and `fu-e2rel` passed, including first and last placement, zero failure allowance, five hierarchy fixtures, Mermaid and Slidev release output. All 305 probe hashes matched. No ELK failure reproduced, so no vendor change or new refusal. |
| 2026-12-18 | WS-E3 | DONE | W-10 complete. Added `diagram_layout_failed` from the renderer through export Jobs and the local and polite drawer messages. Settled faults end editing. `fu-e3mut` caught stale sessions, wrong messages and parse mapping. `fu-e3gen`, `fu-e3fmt`, `fu-e3type`, `fu-e3`, `fu-startup` and `fu-frame` passed. Frame 5,935,721 bytes, no startup frame request. `fu-visual1` pressed a disabled image tool. Waited for availability, then `fu-visual2` and uncached `fu-visual3` both matched all goldens. No image refresh needed. |
| 2026-12-18 | WS-F1 | DONE | W-11/12 source and grid. Separate 32 MiB verified source LRU, shared redemption, fresh decision before every paint, digest-bound grids. `fu-f1` exposed two bad refusal fixtures. Fixed their handle digests. Counting through the real client caught skipped decisions (`fu-f1mut`, three vs four) and retained bytes on withholding (`fu-f1mut2`, two vs three redeems). Restored fixes. `fu-f1fmt`, `fu-f1b` (seven view/editor rows) and `fu-f1type` passed. |
| 2026-12-18 | WS-F2 | DONE | Selected bitmap retained through edits and released on deselection. Only the overlap of previously covered pixels is available before the new decision. Crops keep their geometry and thumbnail image edits bypass the typing delay. `fu-f2cov` passed browser sampling, crop and PDF. Disabling the bypass exposed pixels in `fu-f2mut` and was reverted. `fu-f2` passed Chromium drawing and caught one obsolete hidden-image assertion. Fixed it and verified `fu-f2b`, `fu-f2fmt`, `fu-f2lint` and `fu-f2type`. |
| 2026-12-18 | WS-F3 | DONE | W-11/12 complete. Account and incident bound lifetime, explicit closure on both authorization events, cancellation and view clearing even after PNG eviction. `fu-f3` found a redundant re-read, fixed by delivering the refusal before invalidation. `fu-f3cov` passed file replacement and found the JSON test client could not read the membership DELETE’s 204. Checked that status directly. `fu-f3b`, `fu-f3cov2` (covered pixels, PDF, live viewer revocation), `fu-f3type`, `fu-f3lint` and `fu-f3fmt2` passed. |
| 2026-12-18 | WS-B1 | DONE | W-13. Shared `querypage.FoldSQL` available to every reader without an import of the Projections internal package. Quoted fixed Unicode bridge, byte comparison. `fu-b1` passed full-text SQL and parity for 1,112,063 PostgreSQL text scalars including non-token symbols. Links parity follows in W-16. |
| 2026-12-18 | WS-B2 | DONE | W-14. Removed prefixes on 18 advertised enums and projected the three closed workflow states as enums. Exact enum inclusion, shared text predicates, tag_label_v1 set keys. `fu-b2mut` reproduced all nine missing matches under the old SQL and raw tags. `fu-b2tag` rejected the old discovery and normalization. `fu-b2gen`, `fu-b2fmt`, `fu-b2p`, `fu-b2v`, `fu-b2w`, `fu-b2web` passed, including literal prefixes and HTTP 400 for an enum prefix. |
| 2026-12-18 | WS-B3 | DONE | W-15. One schema-derived key per field for ORDER BY, page position and Locate, folded candidate batches and fold.v1 scopes. `fu-b3w`, `fu-b3p`, `fu-b3e`, `fu-b3front`, `fu-b3sql` and `fu-b3page` passed. Workbook restarts on mismatch, candidate First clears the cursor. Omitting the bound key caused HTTP 500 in `fu-b3mut`. Restored. `fu-b3bd` found unresolved candidate SQL. Kept typed fragments to the query boundary. `fu-b3bd2`, `fu-b3e2` and `fu-b3fmt2` passed. |
| 2026-12-18 | WS-B4 | DONE | W-16. 00058 Links function and CHECK, active collision and both history images audited, repair of active and deleted keys, swaps and Timeline order. `fu-b4gen` caught the routine search path. `fu-b4gen2` and `fu-b4gen3` passed after correcting it and declaring application and recovery access. `fu-b4db`, `fu-b4catalog`, `fu-b4schema`, `fu-b4scalar`, `fu-b4link`, `fu-b4bundle` passed including rollback catalog parity and imported inverse history. |
| 2026-12-18 | WS-B5 | DONE | W-17 conditional disposition. Two read-only probes returned 0 saved views and 0 affected filters. No 00059. `fu-b5up` stopped during readiness. `fu-b5up2` succeeded with the second read before `fu-b5stop` released the proxy. A redundant read after shutdown could not connect. `fu-b5down2`, `fu-b5`, `fu-b5bundle` passed including persisted JSON reload of three populated views, tag canonicalization, export and import. Recheck other deployments before upgrade, convert only equivalent enum prefixes to exact sets and stop for review on any non-equivalent filter. |
| 2026-12-18 | WS-B6 | DONE | W-18. Independently generated scalar fixture and lazy range table from the same Go fold. `fu-b6gen` showed a generated-entity dependency, removed by isolating the fold. `fu-b6web` caught the Timeline activity-time override and stale enum assertion. `fu-b6type` caught a Node-only test dependency, replaced with the sparse fixture. `fu-b6mut` caught raw comparison. `fu-b6gen3`, `fu-b6fmt2`, `fu-b6front`, `fu-b6fold2`, `fu-b6lint`, `fu-b6type2`, `fu-b6start` passed including no fold request at startup. `fu-b6go` verified the W-14 correction allowing expanded tag keys to reload beyond the creation limit. |
| 2026-12-18 | WS-B7 | DONE | W-19 complete. `fu-b7go`, `fu-b7drift` passed. `fu-b7bd` identified undeclared fold outputs. Added both paths to the contract index, `fu-b7gen` and `fu-b7bd2` passed. `fu-after` qualified grouping at 173.9/200.9 ms p95. Filter input and a missed sort activation left three rows incomplete. Use the enum dropdown and header Enter. Skip Unicode translation on ASCII. `fu-b7fold`, `fu-b7type`, `fu-b7bd3` passed. Dropping the tag CHECK allowed the invalid insert in `fu-b7tagmut`. Restored byte for byte and `fu-b7tag` passed. `fu-after2` qualified filter at 171.3/154.7 and sort at 232.3/227.3 ms p95. All six predicates passed, 100 measured operations each, unchanged 250/1,000 ms limits. No sort-key migration. |
| 2026-12-18 | WS-G | DONE | W-20 through W-23. `fu-check3` passed `make check` (2,074 rows). `fu-release` passed `make release-check` (7 rows) on the same source. `make lint-markdown` and `git diff --check` passed. Updated the analyst guide, slide kit, builder view, view contracts, storage and build tracker. Retain the tracker under Q-6. Details and earlier failures in §15. |

## 15. Handoff

### Validation and corrections

All run names below resolve under `.cartulary/test-results/`. Both closing
commands exited zero for source
`sha256:6cd8135861c187116615b3bf3cb911d901831d51c7059b284eb0da5845a8a3ac`.
The counts include normal harness cache reuse.

| Invocation | Work units passed | Cache hits | Rows passed | Cleanup steps passed |
|---|---:|---:|---:|---:|
| `CARTULARY_TEST_RUN_ID=fu-check3 make check` | 408/408 | 353 | 2,074/2,074 | 66/66 |
| `CARTULARY_TEST_RUN_ID=fu-release make release-check` | 27/27 | 1 | 7/7 | 37/37 |

- `fu-check` failed 13 work units. Replaced invalid tag fixtures and
  retired enum prefixes, tested the actual projected supersession cell,
  corrected the canonical text fixture and updated enum controls and
  observation eligibility. The SQL policy now recognizes the UNIQUE keyword
  separately from an index identifier. Kept the comparison identifier in
  field normalization. Declared web source ownership and separate imports
  for the projection, lazy table and test fixture. Removed the image import
  cycle using a narrow interface. Passing targeted runs included `fu-gmig`,
  `fu-grev`, `fu-gtask`, `fu-gtim`, `fu-gentities`, `fu-gwb`, `fu-gfr`,
  `fu-gfacade` and `fu-gbd`.
- `fu-gmut` caught both a crop-grid refusal after source eviction that left
  visible pixels and a redemption continuing after its last consumer left.
  `fu-gview` still failed if cancellation occurred at request start. Register
  consumers first and share withdrawal across paint and grid. `fu-gfmt`,
  `fu-gview2`, `fu-gtype`, `fu-glint` and `fu-gcover` passed.
- `fu-check2` passed 406/408 units. The new test title had changed the
  topology inputs. `fu-ggen` refreshed the index through `make generate`.
  `fu-gjson` and `fu-gdrift` verified JSON shape and generated output
  before the closing runs. The AC-044 results and mutation evidence remain
  with their workstreams in §14.2.

### Upgrade and rollback

1. Check `saved_views.view_schema_id` and `query_json` on the target
   before upgrading. Inspect filters for changed tag keys, text operands,
   reclassified states and enum prefixes. Compare with canonical decode and
   reload for each schema. For each retired prefix compute the matching
   tokens under the old comparison and require a representable exact
   `eq` set with identical results. Stop for review if no equivalent
   exists. A rewrite requires affected data under Q-3. Both local probes
   found zero rows, so this tree contains no 00059.
2. Schedule migration locks with the owning operators. Keep old writers
   out of the cutover. Apply 00057 and then 00058 before the new readers
   and writers. Verify FQDN backfill against Hosts and projection rebuild.
   Migration 00058 audits active collisions and both images of tag history
   before repairing keys and refreshing affected Timeline rows. On an
   audit abort, retain the counts and refer conflicts to Links. Do not
   edit immutable history or silently discard tags.
3. Deploy matching API, client and renderer builds. Restart workbook and
   candidate paging from the first page when old cursors are rejected.
   Check a folded search, a second enum page, a saved view, a covered
   screenshot, a diagram and a downloaded PDF. A truncated download must
   be fetched again. A layout failure preserves the source for editing.
4. For rollback, stop new traffic, withdraw the new build and traverse
   Down in reverse order before enabling old writers. 00058 removes
   enforcement and leaves repaired keys canonical. 00057 removes only
   the projection column. Re-audit keys before another upgrade. Restore
   a pre-upgrade snapshot if exact prior values are required. The Up/Down
   tests ran on disposable databases. No live schema was changed.

### Owner follow-ups outside this delivery

- **O-1, Identity and Entities.** The [separate identity follow-on](identity-comparison-follow-on.md)
  records the decision and collision audit needed before any identity change.
- **O-2, Network Flow.** Trace all readers and uniqueness uses of
  `network_flow_graph_views.normalized_display_name` and its index.
  Verify lookup plans and a collision audit before removing or changing it.
- **O-3, Recovery.** Verify the operational exclusion between serving and
  restore against the same target, including an attempted concurrent start.
  Record the supported procedure and evidence. The package smoke test
  alone does not establish this property.

These are written handoffs. No external notices were sent. The separate
maintainer review in the [build tracker](report-builder-build-tracker.md)
remains with the maintainer.

## 16. Audit remediation

This extension supersedes the earlier closure for G-4, G-6 and G-7.
It also covers the entity candidate search used by the builder.
Keep the earlier results as historical evidence. Apply §§2, 4, 13 and
the upgrade safeguards in §15. Each row is a separate workstream, in order.
Each implementation row includes regression coverage and a negative
control. Record results before starting the next row. Run IDs below are
under `.cartulary/test-results/`.

| Phase and slice | Dependencies and decision | Risk and exit criteria |
|---|---|---|
| Contract review AS | Audit and FU-1 through FU-3. Clarify REQ-01-042 token storage and AC-696. Retain token membership, field contracts, exact enum sets, scoped recovery, bounded download and preview rules. | A canonical query must be valid input to itself without changing accents or interpreting arbitrary punctuation as part of a word. |
| Evidence A-01 | AS. Bind picker object URLs and pending reads to the existing slide invalidation signal. | Withdrawn pixels can survive quarantine. Forget, reset, withdrawal and close hide affected images and discard late completions. |
| Evidence A-04 | A-01. Distinguish authentication failure at issue and redemption and route through shell authority recovery. | Avoid stale account signals and false logout. A current 401 suspends protected images without waiting for collaboration. Ordinary refusal and network failure remain scoped. |
| Delivery A-02 | AS. End the visibility and selection snapshot before sliding the session. | Nested pool acquisition can starve downloads. A due renewal succeeds with one available connection and no transaction spans delivery. |
| Delivery A-06 | A-02. Require bounded ordered seeks for every stored chunk source. | A stray row after a gap can escape verification. Abort before the last piece for every affected route, retaining digest and exact length checks. |
| Queries A-03 | AS. Separate replayable wire tokens from comparison keys. | Reopening or transferring a view can change rows. Prove stable metadata, persistence, continuation and portable forms across Unicode expansions. |
| Queries A-05 | A-03. Classify the three Indicator scalars from their closed vocabularies, regenerate and review saved filters under Q-3 and Q-7. | Incorrect matching and paging. Independent fixtures must check operators, token order, rejection, sorting, grouping and continuation. Stop on a filter without an equivalent set. |
| Editing A-07 | A-01 and A-04. Retain selected dimensions with the bitmap, independently of byte eviction. | Lost crop handles or unauthorized reuse. Exercise eviction while selected, delayed approval, withdrawal and disposal. |
| Discovery A-08 | A-03. Measure sparse and unsuccessful candidate lookups for both types. Bound repeated database work while retaining ordered continuation and cancellation. | Avoid rescans and unbounded application memory. Record database plan, measurement and page correctness without adding speculative indexes. |
| Validation and handoff AV | All eight fixes. Review generated drift, behavior, documentation and operational risks. Run the closing gates on the same source. | Retain reproductions and results, include deployment and rollback advice, identify any outstanding review and keep this tracker. |

### 16.1 Audit work log

- **AS DONE.** Reviewed FU-1 through FU-3 against the audit. Clarified REQ-01-042 and AC-696 under the requested A-03 fix. Use a replayable spelling only for mark-bearing folded clusters. No change to raw token boundaries, comparison keys or access policy. Other findings already have governing rules. Q-3 remains conditional. A-01 next.
- **A-01 DONE.** Existing screenshot-picker test extended. `au8-pick-red` failed with the old component. `au8-pick` passed invalidation, reset while a read was pending, quarantine, replacement, URL revocation and closure. A-04 next.
- **A-04 DONE.** Routed HTTP 401 from both preview stages through the shell report captured at dispatch. The shell owns revision checks. Suspension drops bytes and blocks reads, recovery revalidates visible images. Aborted and ordinary failed requests do not trigger denial. `au8-auth-red` and `au8-suspend-red` caught missing reports and invalidation. `au8-auth` and restored `au8-suspend` passed. A-02 next.
- **A-02 DONE.** `au8-renew-red` timed out before headers with one free pool slot. Scoped the transaction to admission and selection. `au8-renew` passed constrained renewal, retired and closed deck delivery and request admission. No lease is required across renewal or streaming. A-06 next.
- **A-06 DONE.** Both `au8-gap-deck-red` and `au8-gap-rel-red` delivered the full 64 MiB with a stray row after a gap. Ordered one-row seeks and `chunkio.ScanChunk` now enforce the same ordinal check across all four stores including snapshot reads. `au8-gap-unit`, `au8-gap-deck`, `au8-gap-rel` and `au8-gap-imp` passed including truncated transfers, deadlines and exact resume. A-03 next.
- **A-03 DONE.** `au8-fold-red` found 27 expanding scalars. `au8-page-red` returned cursor_query_mismatch. `au8-bundle-red` rejected the bundle and changed a duplicate. `au8-fold`, `au8-page`, `au8-bundle` and `au8-foldsql` passed replay, real JSONB reload, peer duplication, cursor continuation, transfer and SQL parity. The wire spelling composes mark-bearing clusters only, preserving raw token boundaries and folded ordering. Inspect old persisted tokens before cutover as part of A-05.
- **A-05 DONE.** `au8-up` and `au8-down` passed. Before readiness a default socket and then the stopped TCP listener were unavailable. The login role alone lacked the application search path. A read-only transaction under the local runtime role found zero saved views, zero prefixes and zero full-text or affected Indicator filters. Rolled back. No 00059 under Q-3. `au8-enum-red`, `au8-enumQ-red`, `au8-enumweb-red` caught the old classification, prefix HTTP 200 and missing comparator binding. Changed the three authored scalars, regenerated Go and TypeScript (`au8-gen`, `au8-gencheck`) and bound each sorted enum vocabulary to the cursor. `au8-enum`, `au8-enumQ`, `au8-enumweb` and `au8-idir` passed. A-07 next.
- **A-07 DONE.** `au8-edit-red` exposed grid loss after eviction. The selected bitmap now owns only its verified dimensions and decoded pixels. It can repaint after a fresh matching handle, without a second redemption or decode. `au8-edit` passed delayed approval, eviction, crop and cover painting, deselection, refusal and controller tests. `au8-types` passed. A-08 next.
- **A-08 DONE.** `au8-scan-red` showed 32 or 31 repeated orders for a single sparse or empty page. `au8-scan-plan` and `au8-scan-bound` exposed a transaction interface mismatch. `au8-scan-plan2` and `au8-scan-plan3` intentionally emitted execution plans through failing diagnostics, since removed. `au8-scan` passed on the final reader including bounded fetch counts, ties, cancellation and exhaustion. `au8-scan-bound2` and `au8-portal-red` showed the missing SQL policy support. `au8-portal` skipped source inspection in a negative fixture. After correcting that fixture, `au8-portal2` and `au8-scan-bound3` passed, including exact fetch authority and rejection of locking, dynamic and writing declarations. No index or migration added. `au8-format` flagged frontend test and effect cleanup for AV. AV next.
- **AV DONE.** `au8-format2` passed after making suspension transitions explicit and tightening the preview and image test fixtures. `au8-avimg` passed seven frontend rows and two browser rows covering preview, refusal and editing. Both closing gates passed on the same source. See §16.4. The [FU-1 record](../spec/J_adoption_records.md) now links the A-03 clarification. Retain this tracker under Q-6.

### 16.2 Candidate measurements

The integration fixture adds 3,000 equal display names for each type. The
page size is one. Each timed read seeks the last match or exhausts the
incident. These are individual local observations from `au8-scan-red` and
`au8-scan-plan3`. They are useful for identifying repeated work. They do
not establish a production latency target.

| Source | Old ordered queries | Old last / absent | New ordered queries | New last / absent |
|---|---:|---:|---:|---:|
| Hosts | 32 | 8.95 s / 8.96 s | 1 | 14.4 ms / 13.0 ms |
| Identities | 31 | 21.48 s / 21.52 s | 1 | 14.5 ms / 15.1 ms |

The first cursor plan still repeatedly scanned incident records. The
revised plan used a primary-key lookup per candidate, checked incident
membership and deletion, sorted once and hydrated search identifiers
above the sort. A transaction-local forward-only cursor fetches at most
100 rows at a time. Dense reads stopped after two batches for hosts and
one for identities. Regression tests count operations and check row
identity, tie continuation and cancellation without a timing threshold.

A search holds one pool slot through its scan, released before the final
access check. An absent term can still scan every eligible record. Watch
pool waits and temporary sort space on large incidents. Keep raw queries
out of logs. Browsing needs only a limited read.

### 16.3 Audit handoff

1. Follow §15 on the actual target. The empty local probe does not clear
   other databases. Include `indicator.indicator_type`, `indicator.value_kind`
   and `indicator.lifecycle_summary` when checking saved and portable queries.
   Expand each retired prefix into the exact matching `eq.values` set, for
   example `ip` into `ipv4_addr` and `ipv6_addr`. Check existing text equalities
   against the exact vocabulary too. Stop for review if equivalent membership
   cannot be represented. Do not silently delete a predicate.
2. Check old canonical `full_text` values for marks introduced by folding.
   Convert known folded keys with `fieldnorm.TokenSpelling` before replay.
   Retokenizing the old serialization as raw text can split a token. Require
   the same folded keys, result IDs and a stable second serialization.
   Review ambiguous inputs. Preserve a snapshot before any rewrite. There
   is no data rewrite or migration 00059 in this delivery.
3. Roll out the API and web artifacts together. Restart paging on rejection
   of a pre-upgrade enum sort cursor. Verify a replayed saved search and a
   second enum page. Confirm that withdrawal hides a picker image and its
   slide, a current preview 401 triggers access recovery and crop edits
   survive cache eviction. Check a download during renewal and a sparse
   candidate search. Redownload truncated files from a verified source.
4. For rollback drain readers and writers, restore matching builds and
   reverse any target-specific query conversion from the snapshot. Restart
   affected pagination. This audit adds no database schema change. Retain
   the §15 migration rollback procedure if also reverting the initial work.
   The separate owner follow-ups and maintainer review remain open.

### 16.4 Closing evidence

The final commands exited zero with source digest
`sha256:5404687dd592e60fecd170ec366e83753bab3d0719f2b517de4c1248c36e9b19`.
These runs include normal cache reuse. Both retained-secret scans passed.
Each run root below is relative to `.cartulary/test-results/`. See
`run-manifest.json`, `run-summary.json`, `rows/` and `cleanup-results.json`
in the corresponding root.

| Invocation | Work units passed | Cache hits | Rows passed | Cleanup steps completed |
|---|---:|---:|---:|---:|
| `au8-avimg` with `make test-slice OWNER=module.reportcomposition` and the nine `ROWS` in the manifest | 14/14 | 0 | 9/9 | 25/25 |
| `CARTULARY_TEST_RUN_ID=au8-check make check` | 408/408 | 111 | 2,074/2,074 | 542/542 |
| `CARTULARY_TEST_RUN_ID=au8-release make release-check` | 27/27 | 1 | 7/7 | 37/37 |

The repository run included schema, generated output, migration drift,
catalog and SQL ownership checks. Release validation included package,
recovery and reference pack smoke tests. `make lint-markdown` passed with
zero traceability findings. `git diff --check` and `git diff --cached --check`
passed. No live target was migrated.
No commit, deployment or external notification was made.

## 17. Re-audit remediation

This section controls F-01 through F-08. The §16 results remain historical.
Work in table order. Record each slice here before starting the next. Run IDs
resolve under `.cartulary/test-results/`. Keep Q-3, Q-6 and Q-7 in force.

| Slice | Dependency and scope | Risk, compatibility and exit criteria |
| --- | --- | --- |
| RS | Review adopted image, authority, query, candidate and harness contracts. Reconcile any wording needed in the owning slice. | Avoid changing permissions, membership or ordering. Preserve existing flows except where the contracts require correction. |
| F-01 | RS. Share Evidence withdrawals between picker, file selection, paint and editor. | Quarantined pixels can survive. A hard refusal must clear affected consumers and prevent stale completion without a retry loop or widening transient failures. |
| F-02 | F-01. Bind catalog calls to dispatch authority and resume after revalidation. | A missed or stale refusal can expose or hide the wrong incident. Test linked reads, pages and recovery. |
| F-03 | F-02. Separate reporter changes from actual suspension. | An authorized render can lose a read. Test combined parent and child updates plus true suspension. |
| F-05 | F-01 through F-03. Narrow file-change eviction to superseded digests. | Losing a valid selection interrupts cropping. Exercise mixed revisions, pending approval and genuine withdrawal. |
| F-04 | RS. Reconcile folded scalar serialization and comparison across metadata, continuation and saved queries. | Reopening can change membership. Prove stable keys and rows for combining sequences. Document legacy inspection and reject lossy rewrites. |
| F-06 | RS. Stream entity identifiers with bounded matching state. | High fan-out can exhaust memory. Check late and absent matches, page boundaries, cancellation and single ordering for both kinds. |
| F-07 | F-06. Enforce deterministic list validation and exact wire tokens. | Padded filters previously accepted must fail. Check mixed invalid members, duplicate priority and public error details. |
| F-08 | F-06. Recognize cursor producers throughout SQL analysis. | Uninspected declarations can bypass ownership. Require positive and forbidden fixtures plus policy application on product sources. |
| RV | All preceding slices. Validate integrated behavior, source checks, release and handoff. | Cross-owner changes may escape isolated tests. Record results, deployment checks, rollback and residual risks here. |

### 17.1 Execution record

- **RS complete.** Reviewed REQ-RC-120/121, REQ-03-100, REQ-01-042/046/488,
  candidate discovery, REQ-01-582/583 and the harness SQL declaration rule.
  F-04 owns the distinction between serialized values and comparison keys.
  The other corrections implement existing requirements. F-01 next.
- **F-01 complete.** The workspace image store now owns picker reads,
  insertion and replacement checks. It publishes hard refusals from issuance,
  redemption and catalog metadata to every affected reader. Pending actions
  are canceled and picker URLs revoked. Transient failures remain local.
  `ra-f01` passed five frontend rows covering the picker, shared sources,
  controller, store and editing, including refusal during selection and late
  completion. F-02 next.
- **F-01 integration check.** Replaced the open-deck test's empty view cast
  with the shared image store fixture. `ra-f01-deck` passed.
- **F-02 complete.** The catalog binds each view and metadata call to the
  dispatch reporter. It handles linked and paged denials even if another read
  succeeds. Aborted calls stay silent. The picker stops on suspension and
  reloads both lists after recovery. `ra-f02` passed catalog and picker
  tests including changed authority, cancellation and in-place recovery.
  F-03 next.
- **F-03 complete.** `ra-f03-red` reproduced a missing reporter on a child
  layout read. The committed authority now reaches descendants before layout,
  with a separate layout effect for real suspension transitions. The first
  combined selection repeated a row and was rejected before execution.
  `ra-f03-auth` passed all three distinct rows, including same-commit reporter
  replacement, suspension, unmount and recovery checks. F-05 next.
- **F-05 complete.** `ra-f05-red` lost a 100 by 50 selected grid when a
  stale block named a different file on the same record. The same predicate
  now governs selected pixels, cached sources, pending redemptions, paints
  and listeners. `ra-f05` passed five rows including the mixed-digest case,
  delayed approval after eviction, genuine withdrawal and disposal. F-04 next.
- **F-04 complete.** Clarified REQ-01-042/046 and AC-696. Folded text and
  tag operands keep their NFC spelling only when replaying a folded key would
  change it. Set order, SQL and cursor scope use comparison keys. This leaves
  enum and full-text behavior intact. `ra-f04-red` reproduced key drift.
  `ra-f04`, `ra-f04-set`, `ra-f04-page`, `ra-f04-bundle` and `ra-f04-cursor`
  passed normalization, null exclusion, HTTP paging across equivalent
  spellings, saved JSONB duplication, bundle transfer and changed enum order
  rejection. Frontend type checking also passed in `ra-types`. Follow §17.2
  before reusing legacy filters. F-06 next.
- **F-06 complete.** The new test observed 1,026 fields on one host row in
  `ra-f06-red`. Search now streams one fixed-width field group and one row
  per alias or preserved identifier through the same ordered cursor. Only
  missing query tokens survive across fetches for the current entity.
  `ra-f06-unit` and `ra-f06` passed. Both types with 512 aliases and 512
  preserved identifiers each took 11 fetches, with at most six fields per
  row. Verified cancellation during hydration, isolation between records,
  sparse exhaustion, ties and one declaration. §16.2 times are historical.
  Extra wire rows for high fan-out are the tradeoff. F-07 next.
- **F-07 complete.** The list parser now checks duplicates, pagination
  aliases and unknown names in that order before values. Decoded exact
  operands are no longer trimmed. `ra-f07-unit` and `ra-f07` passed both
  unit and HTTP assertions for mixed failures, padded tokens, error codes
  and details. Candidate tests also passed cancellation on the first and
  second fetch. F-08 next.
- **F-08 complete.** `ra-f08-red` omitted a const declaration and variable
  fetch and prefixed a nested cursor with SELECT. Both collector recognition
  paths now include DECLARE and FETCH. Unsupported fetch modes reach the
  command validator. `ra-f08` passed the Go inspection and boundary fixture
  rows, including forbidden table reads and missing or changed grants.
  `ra-f08-boundary` passed the repository backend boundary check without
  adding authority. RV next.

### 17.2 Deployment and rollback

1. Use §15 and §16.3 for the base upgrade and saved-view inventory. This
   round needs no new schema, grant, index or generated contract. The
   earlier empty local inventory provides no assurance for another target.
   Check persisted and portable folded `eq.value`, `eq.values`, `prefix`,
   `contains_any` and `contains_all` operands as well as the full-text and
   enum cases. If a legacy stored key differs from its NFC-then-fold key,
   reconstruct the intended spelling from verified source data. A folded
   key alone may be ambiguous. Preserve a snapshot, verify equivalent
   membership, stable reload and continuation, and stop for owner review
   on any ambiguity. Q-3 still limits 00059 to a proven rewrite need.
2. Deploy matching server and client builds. Remove padding from exact
   list filters at the caller. Restart stale pagination. Verify an
   authorized screenshot, quarantine first observed on selection, the same
   record at two digests, and recovery after access confirmation. Check
   a combining-mark filter on a second page and after a saved-view reload.
3. Monitor search pool waits, temporary sort use and transferred rows on
   incidents with many identifiers. Fetches are bounded by source rows.
   An unsuccessful search can still scan the incident. No cutoff returns
   partial success. Avoid logging queries or Evidence data. Keep the exact
   FETCH grant scoped to its existing owner and command.
4. For rollback drain traffic and restore the previous matching artifacts.
   Reconcile any target-specific data changes against the snapshot and
   restart paging. Rolling back this round alone needs no database Down.
   Prior builds can retain withdrawn pixels or change replayed membership.
   Keep affected features unavailable until those risks are addressed.
   The independent identity, Network Flow, Recovery and maintainer items
   remain with the owners listed in §15.

### 17.3 Closing evidence

- `ra-format` and the 11 rows of `ra-ui` passed. The first `make check`
  (`ra-check`) exited 2 with one product assertion failure out of 2,074
  rows. All 499 cleanup steps completed. Importing the request decoder
  brought pagination and `encoding/base64` into the projection dependency
  closure. Moved the shared filter projection to `querypage` and its field
  classification to `viewschema`. No additional capability was granted.
  `ra-proj` passed SQL ownership and three query plan rows. `ra-decode`
  passed normalization. `ra-format2` passed. The closing portfolio below
  uses the corrected source.

The following three invocations exited zero on the same source fingerprint
`sha256:575420899600fb6266f612e48877da0b6448168f0187c8d94b64438736bf88b0`.
Each retained-secret scan passed. Each run ID is the value of
`CARTULARY_TEST_RUN_ID`. See `run-manifest.json` for the exact selection,
`run-summary.json`, `rows/`, `cleanup-results.json` and
`retained-secret-scan.json` under its run root.

| Run and command | Units passed | Cache hits | Rows passed | Cleanup completed |
| --- | ---: | ---: | ---: | ---: |
| `ra-ui2` with `make test-slice OWNER=module.reportcomposition` and the eleven manifest rows | 14/14 | 2 | 11/11 | 23/23 |
| `ra-check2` with `make check` | 408/408 | 159 | 2,074/2,074 | 480/480 |
| `ra-release` with `make release-check` | 27/27 | 0 | 7/7 | 40/40 |

**RV complete.** The builder slice covers nine frontend rows and two browser
scenarios. Repository checks include projection ownership, generated drift,
candidate discovery, workbook continuation and saved-view portability.
Release checks include packaged startup, operational recovery and reference
packs. `make lint-markdown` reported zero traceability findings.
`git diff --check` and `git diff --cached --check` passed. No new migration,
live data rewrite, deployment, commit or external notification was made.
Retain this tracker under Q-6.

## 18. Residual re-audit remediation

This section records R-01 through R-08, F-06 evidence and handoff. Sections
16 and 17 are historical. Preserve Q-3, Q-6 and Q-7. Work in table order,
recording each completed slice before starting its successor. Run IDs below
identify `.cartulary/test-results/<id>`. The run manifest records exact rows.

| Slice | Dependencies and change | Risk, compatibility and exit criteria |
|---|---|---|
| Review | Reconcile REQ-RC-120/121, REQ-03-100, REQ-01-042/046/494/583/676 and harness SQL discovery. | Keep access decisions with Evidence and incident authority. Preserve approved behavior, storage and grants. |
| R-01 | Review. Bind paint settlement and view delivery to the active read. | A late result can restore withdrawn pixels. Interleave refusal and delivery with revalidation pending. |
| R-02 | R-01. Distinguish a revoked redemption from expiry and transient failure. | Clear affected pixels until reapproved. Avoid global loss and repeated denial loops. |
| R-03 | Review. Observe catalog authorization status before decoding. | Check both operations with malformed bodies, cancellation and exactly one report per denial. |
| R-04 | R-03. Use the dispatch revision to discard obsolete picker outcomes. | A newer authorized view must remain usable without forcing suspension or replaying unrelated reads. |
| R-05 | Review. Preserve valid tag and text operands across browser editing, replay and persistence. | Prevent silent changes to membership. Test format characters, controls and combining sequences. |
| R-06 | R-01, R-02. Reconcile successful observations of changed digests across the workspace. | Remove old sources and paintings while retaining the verified current revision and rejecting stale approvals. |
| R-07 | Review. Classify query names before decoding values. | Preserve duplicate, alias and unknown precedence even for malformed values. Test the parser and public responses. |
| R-08 | Review. Reconcile cursor discovery with the shared classifier. | Reject unresolved cursor producers while allowing ordinary diagnostics. Check fixtures and both enforcing policies. |
| F-06 evidence | R-07, R-08. Measure the final candidate reader on both source families. | Confirm physical ordering, resource use, bounded hydration and cancellation on representative high fan-out data. |
| Validation and handoff | All slices. Check integration, source policies and documentation. | Record results, limitations, deployment and rollback. Retain this tracker with the working tree. |

### 18.1 Execution record

- **Review complete.** The adopted rules already require these corrections.
  No permission, schema, wire vocabulary, approval scope or migration changes
  are needed. Verify the edited working tree including previously untracked
  files. R-01 next.
- **R-01 complete.** Store settlement now shares the attempt validity check's
  turn. Every view retires its previous delivery on invalidation and joins the
  fresh read. `rr01` passed the store and controller rows, including a hard
  refusal queued between publication and delivery. R-02 next.
- **R-02 complete.** A validated 404 `handle_not_found_or_revoked` now
  withdraws the record's images and verified source. The opaque token cannot
  establish incident loss. Expiry stays local. `rr02` passed five rows,
  including real preview-client redemption with expired and revoked handles
  followed by fresh issuance and redemption. R-03 next.
- **R-03 complete.** Both catalog operations share a dispatch function
  that observes HTTP 401 and 403 before parsing and validates incident-specific
  404s separately. `rr03` passed the catalog and picker rows, including
  empty, truncated and HTML denials, cancellation and single reporting.
  R-04 next.
- **R-01 through R-03 evidence correction.** The original row passes above
  covered the previously registered tests only. Vitest skipped the three new
  titles in those runs. Registered them with the owning family and verified
  each individual paint, revoked-handle and malformed-denial test reported
  `passed` in `rr-routing`. This run supplies those regression results.
- **R-04 complete.** The workspace reporter now distinguishes superseded
  observations from current denials. The catalog retries only the affected
  operation once under fresh authority, with ordinary retry UI on repeated
  churn. `rr04` and `rr04-owner` passed. `rr04-types` exposed incompatible
  callback types for unrelated Timeline and incident controls and a mock.
  Scoped the new return contract to workspaces and corrected the fixture.
  `rr04-bound`, `rr04-bound-owner` and `rr04-types2` passed. R-05 next.
- **R-05 complete.** Browser text, prefix and tag members now normalize
  with NFC and Unicode White_Space. Format characters remain significant.
  `rr05` passed both workbook rows, including draft editing, saved query
  restoration, control rejection and wire replay. `rr05-http` confirmed
  distinct membership with U+FEFF followed by a combining sequence for both
  scalar forms, prefix and both tag predicates on PostgreSQL. R-06 next.
- **R-06 complete.** The store tracks the last approved digest even when
  bytes have been evicted. Verified source reads and both selection paths
  retire superseded digests. Pending work is bound to the approved digest
  before notification. Repeated confirmation by another stale block leaves
  the current selection alone. `rr06`, `rr06-types` and `rr06-confirm`
  passed, including delayed approval and all three replacement paths.
  R-07 next.
- **R-07 complete.** The common parser retains raw values while it
  classifies decoded member names, then reports malformed values under their
  owning filter or pagination reason. `rr07-unit` and `rr07` passed unit
  and HTTP assertions for duplicate precedence, malformed escapes, aliases,
  unknown names, padding and cursor errors. R-08 next.
- **R-08 complete.** Shared classification now recognizes unresolved
  cursor prefixes before checking for a complete declaration, and distinguishes
  standalone FETCH syntax from ordinary diagnostics. `rr08` exposed a
  fixture missing complete-source analysis. `rr08-proj` passed but
  `rr08-boundary` caught an overbroad rejection of Markdown front matter.
  Restricted the change to cursor candidates, added a front matter regression
  and fixed fixture admission. `rr08-fixtures`, `rr08-module` and
  `rr08-ownership` passed the checker tests, backend module and projection
  source checks without grant changes. F-06 evidence next.
- **F-06 evidence complete.** Measured exhaustion before and after 512
  aliases and 512 preserved identifiers were added to one tail record per
  type. `rr06-plan` exposed fractional JSON row counts in PostgreSQL's plan.
  Fixed decoding. `rr06-measure` passed. Added live heap sampling to separate
  retained data from allocation volume. `rr06-live` passed, including
  the original late matches, continuation, cancellation and isolation tests.
  Validation and handoff next.

### 18.2 Candidate scan observations

`CARTULARY_TEST_RUN_ID=rr06-live make test-slice OWNER=module.entities ROWS=module.entities.integration.candidate_discovery HARNESS_DIAGNOSTICS=basic`
ran without cache hits. Four numeric and plan-shape artifacts are under
`unit-artifacts/go-*/candidate-scan-*.json` in that run. The probe captures
the reader's actual DECLARE and arguments, runs EXPLAIN ANALYZE separately,
checks measured row counts and rejects repeated sorts or sorting over hydrated
identifiers. It retains no SQL, parameters, record values or identifiers.

| Type | Added rows | Rows read | Fetches | Rows sorted | Sort KiB | Largest batch payload in bytes | Sampled heap growth in bytes | Sampled live growth in bytes |
|---|---:|---:|---:|---:|---:|---:|---:|---:|
| Host | 0 | 3,114 | 32 | 3,111 | 461 | 8,000 | 675,928 | 1,464 |
| Host | 1,024 | 4,138 | 42 | 3,111 | 461 | 8,000 | 675,928 | 0 |
| Identity | 0 | 3,006 | 31 | 3,006 | 449 | 7,537 | 633,752 | 0 |
| Identity | 1,024 | 4,030 | 41 | 3,006 | 449 | 7,537 | 636,416 | 0 |

All four plans sorted once in memory before hydration, with zero temporary
blocks written. Each fetch held at most 100 source rows of at most four host
or six identity fields. Payload sums pgx field lengths excluding framing.
Go heap samples include the whole test process at fetch boundaries. Live
samples follow a forced collection every eight fetches. Growth is the maximum
positive delta from the initial post-collection baseline. Zero means no
observed growth above that baseline. These observations do not bound absolute
peak RSS, arbitrary field sizes or production latency. Keep monitoring pool
waits, temporary sort writes and wire volume under §17.2.

### 18.3 Integrated validation and handoff

**Regression coverage.** Negative controls were applied temporarily in
the working tree and restored before formatting. Each `rr-mut-*` command
was an intentionally failing `make test-slice` with a product assertion
failure. The assertions detected the following changes.

| Run | Mutation and result |
|---|---|
| `rr-mut-ui` | Removing the view generation check, revocation refusal, 403 observation, obsolete retry and digest reconciliation failed the five corresponding Vitest cases. |
| `rr-mut-wire` | Restoring JavaScript trim lost the saved literal. |
| `rr-mut-list`, `rr-mut-batch` | Eager value parsing returned invalid_search before duplicate detection in the unit and HTTP cases. The HTTP failure preceded the batch probe, so it supplies no batch evidence. |
| `rr-mut-sql` | Omitting unresolved DECLARE recognition failed both policy fixtures. |
| `rr-mut-plan` | Reversing the inner tie order forced two physical sorts and sorting over hydrated identifiers. The new plan assertions failed for both entity types. |

`rr-format` and `rr-gen` passed `make format` and `make generate`.
Generation refreshed the execution topology index for the authored test
titles. The closing checks use the restored tree. Exact row lists are in
`run-manifest.json` under `declared_inputs.ROWS`.

**Closing runs.** All five commands exited zero on source
`sha256:002299b571161c4bb37a4aae91a2a6aa76a91ed8822e23949f125ac873453f61`.
Each retained-secret scan passed. The run ID is the value of
`CARTULARY_TEST_RUN_ID`. See `run-manifest.json`, `run-summary.json`,
`rows/` for tests, `cleanup-results.json` and `retained-secret-scan.json`
in each run root.

| Run and command | Units passed | Cache hits | Rows passed | Cleanup completed |
|---|---:|---:|---:|---:|
| `rr-ui` with `make test-slice OWNER=module.reportcomposition` and the eleven manifest rows | 14/14 | 0 | 11/11 | 25/25 |
| `rr-final-fixtures` with `make test-slice OWNER=harness.command_surface` and the two manifest rows | 5/5 | 1 | 2/2 | 13/13 |
| `rr-schema` with `make source-check CHECK=schema` | 3/3 | 0 | n/a | 12/12 |
| `rr-check` with `make check` | 408/408 | 154 | 2,074/2,074 | 495/495 |
| `rr-release` with `make release-check` | 27/27 | 1 | 7/7 | 37/37 |

The builder slice covers nine frontend rows and two browser scenarios.
The checker fixtures exercise SQL discovery and the schema check verifies
source consistency. Repository checks cover shared consumers, generated
drift, projection ownership, HTTP and workbook behavior. Release checks
include packaged startup, recovery and reference packs.

The earlier `rr06-live` observations in §18.2 preceded final formatting
and generation. All four `rr-check` artifacts in
`unit-artifacts/go-16c854fca508144c-312ec10e2703/` reproduced those row
counts, fetch counts, fields, maximum payloads, sort sizes and zero temporary
writes. Sampled heap growth ranged from 635,664 to 682,440 bytes and
sampled live growth from 0 to 2,440 bytes on this closing run.

### 18.4 Operator handoff

Keep the deployment and rollback steps in [§17.2](#172-deployment-and-rollback)
and the owner follow-ups in [§15](#15-handoff). Apply these additional checks
with matching client and server builds.

1. Open a screenshot on a slide and in its thumbnail. Revoke the preview
   handle or replace the Evidence file. Check that the old image disappears
   from the canvas, thumbnail and picker, including after byte eviction.
   Confirm the new file independently. A revoked handle alone does not
   establish loss of incident access.
2. Confirm that a current catalog denial triggers an authority check even
   with an unreadable response. A superseded denial should retry just that
   operation once. After repeated changes, use the picker's retry action.
3. Include significant format characters and combining marks in the
   saved-view inventory. Earlier browser trimming can lose information.
   Do not guess missing characters. Recover intended values from verified
   sources and stop for owner review on ambiguity. Q-3 still governs
   00059. Check duplicate query members before diagnosing malformed values.
4. Monitor candidate reads as in §18.2. Keep the existing cursor grants.
   If rollback is required, drain, revert the paired builds and restart
   pagination. Keep affected workflows unavailable if the prior build
   could redisplay withdrawn images or change filter membership.

No new schema migration, live rewrite, deployment, commit or external
notification was performed. Retain this tracker in `docs/handoffs/` under
Q-6.

**Validation and handoff complete, 2026-12-19 UTC.** R-01 through R-08 and
the F-06 evidence gap are closed. `make lint-markdown` reported zero
traceability findings. `git diff --check` and `git diff --cached --check`
passed. Target inventory and deployment checks remain with the operator.

## 19. RA remediation

The subsequent audit reopened the §18 closure. This section controls execution.
Use the adopted requirements and preserve §§15, 17.2 and 18.4 for rollout.
Record each slice before the next. Run IDs locate `.cartulary/test-results/<id>`.

| Workstream | Dependencies and decision | Risk and exit criteria |
|---|---|---|
| Authority and errors, RA-01 and RA-04 | REQ-03-100 and 086a. Share protected read dispatch and validate binary errors by operation. | Avoid missed or stale suspensions and false withdrawals. Test malformed, obsolete, aborted and invalid status responses. |
| Image observations, RA-02 and RA-03 | Authority. REQ-RC-120/121. Order approvals and retire outdated offers. | A delayed observation must not replace a newer file. Check cold starts, successive replacements, refusals and adoption. |
| Attachments, RA-05 | Authority. Design §13.2 and REQ-01-720. Page linked records in source order. | Avoid incomplete groups and duplicate screenshots. Verify batching, partial failure and independent retry. |
| Operands, RA-06 | REQ-01-042/494. Separate tag control checks and numeric conversion. | Reject ambiguous input without breaking expanded keys, format characters or saved queries. |
| Names, RA-07 | REQ-01-583. Separate invalid name identity. | Preserve duplicate and alias precedence across permutations in unit and HTTP tests. |
| SQL, RA-08 | Harness SQL ownership. Distinguish diagnostic text from producer statements. | Avoid diagnostic failures without weakening execution checks. Verify both policies and fixtures. |
| Validation and handoff | All slices. Restore negative controls and check integrated source. | Verify targeted rows, type and policy checks, repository and release results, documentation, deployment and rollback. |

### 19.1 Execution record

- **Review complete.** The adopted contracts already govern the fixes.
  No new grants, schema migrations, data rewrites or feature adoption needed.
  Retain the F-06 measurements and R-01 guard. Authority and errors next.
- **Authority and errors complete, RA-01 and RA-04.** `rc-auth-red` failed
  product assertions for malformed incident-record denials and an invalid
  redemption response. Both catalogs now use one per-request reporter and
  bounded obsolete retry. Opening checks and map reads share the same client.
  Removed duplicate presentation reports. Binary redemption uses the generated
  operation's error table. `rc-auth` passed six frontend rows and
  `rc-auth-types` passed type checking. Image observations next.
- **Image observations complete, RA-02 and RA-03.** `rc-images-red`
  reproduced both the delayed cold read and the obsolete offer. All four
  read paths now compare the approval with the record observed at dispatch.
  Previously withheld views follow replacement, restoration and hard refusal.
  Both adoption commands confirm the offer and check the block before editing.
  `rc-images` caught a test clicking a removed offer. `rc-images2` reported
  a preflight error after a test listener quarantined the restored original
  and exhausted the mock. Isolated those cases. `rc-images3` passed six
  rows including canvas, drawer, grid and controller. Attachments next.
- **Attachments complete, RA-05.** `rc-linked-red` failed on missing retry.
  A shared linked-record hook now batches each lookup in groups of 100,
  deduplicates in slide order, discards partial output on cancellation and
  resumes the failed batch without restarting the ordinary list. `rc-linked`
  passed four rows including a 201-ID selection with a repeated attachment
  and a failed middle batch. `rc-linked-types` passed. Operands next.
- **Operands complete, RA-06.** `rc-numbers-red` reproduced a false zero
  and `rc-tags-red` accepted boundary controls on saved queries.
  Tag creation and predicates share raw control rejection. Only creation
  enforces the 64-scalar bound, preserving replay of expanded keys.
  Numeric scalar and set drafts require finite decimal input. `rc-numbers`,
  `rc-tags` and `rc-tags-http` passed browser-model, normalization and
  public PostgreSQL cases for both membership operators. Names next.
- **Names complete, RA-07.** `rc-names-red` returned duplicate_query_member
  for two distinct inputs. The common parser inventories malformed raw names
  separately, then applies alias and unknown-name precedence. `rc-names`
  and `rc-names-http` passed both orderings and genuine duplicate cases
  through the parser and candidate route. SQL next.
- **SQL complete, RA-08.** `rc-sql-red` caught both policies rejecting
  interpolated diagnostics. The shared standalone string filter now checks
  for extra prose after the cursor name. Execution sites retain strict
  classification. `rc-sql`, `rc-sql-module` and `rc-sql-ownership` passed
  positive and negative fixtures and both production policies without
  changing grants. Validation and handoff next.

### 19.2 Integrated validation

The seven `rc-*-red` runs in §19.1 exercised the new regression cases against
the earlier implementations. Each failed a product assertion. No negative
control remains in production code. The earlier targeted passes describe
their respective slices. The closing runs below cover the integrated tree.

- `rc-format` failed on the adoption hook's unused effect dependency.
  The hook now listens for withdrawals during confirmation and cancels a
  pending choice when the offered file is invalidated. `rc-format2` passed.
- `rc-ui` passed the three browser scenarios but failed a Vitest drawing
  assertion in `OpenDeck.test.tsx`. A zero-delay timer could finish before
  asynchronous record attribution. Both drawing tests now wait for the
  exact number of actions and still check their contents. `rc-format3`,
  `rc-ui2` (15 rows) and `rc-fixtures` (two rows) passed.
- `rc-check` failed one of 2,074 rows. The source ownership test caught
  three missing entries. Registered `catalogRead.ts` under `web.services`
  and `useImageAdoption.ts` and `useLinkedRecords.tsx` under
  `web.report_builder`. The policy and schema checks passed after that
  correction. No entry was exempted and no generated output changed.

The failed runs above and in §19.1 completed cleanup and passed their
retained-secret scans. Their run summaries distinguish product assertion
failures from the `rc-images2` preflight failure. The final UI slice reused
the frontend and browser work after the ownership-only correction.

Closing evidence uses source
`sha256:aa91768d8f8424d46d0d8d80fec705e44c2a57436112df0671906a6d68a6a3e8`.
Set `CARTULARY_TEST_RUN_ID` to a fresh value for a new run. The recorded
IDs locate `run-manifest.json` (including exact `declared_inputs.ROWS`
for slices), `run-summary.json`, test `rows/`, `cleanup-results.json`
and `retained-secret-scan.json` under the run roots defined in §19.

| Run and command | Units passed | Cache hits | Rows passed | Cleanup completed |
|---|---:|---:|---:|---:|
| `rc-ownership` with `make test-slice OWNER=web.architecture` and the manifest row | 2/2 | 0 | 1/1 | 11/11 |
| `rc-schema` with `make source-check CHECK=schema` | 3/3 | 0 | n/a | 12/12 |
| `rc-final-ui` with `make test-slice OWNER=module.reportcomposition` and the 15 manifest rows | 14/14 | 3 | 15/15 | 20/20 |
| `rc-final-fixtures` with `make test-slice OWNER=harness.command_surface` and the two manifest rows | 5/5 | 1 | 2/2 | 13/13 |
| `rc-check2` with `make check` | 408/408 | 351 | 2,074/2,074 | 68/68 |
| `rc-release` with `make release-check` | 27/27 | 1 | 7/7 | 37/37 |

All six closing commands exited zero. Their retained-secret scans passed.
The builder slice covers 12 frontend rows and three browser scenarios. The
harness fixtures cover SQL discovery and classification. The repository
run includes both production policies, type checking, generated drift,
parser and workbook tests, public saved queries and candidate discovery.
The release run covers packaged startup, operational recovery and reference
packs. Cache hits count work units and do not represent fresh measurements.
The candidate performance observations in §18.2 remain historical.

### 19.3 Operator handoff

Keep the upgrade and rollback steps in [§17.2](#172-deployment-and-rollback)
and [§18.4](#184-operator-handoff). The [analyst guide](../user_guides/report_builder_analyst_guide.md#screenshots)
covers attachment retry and confirmation of a replacement file.

1. Before rollout, include stored and portable queries in the target
   inventory. Check tag operands for controls even at the edges. Browser
   numeric drafts accept finite decimals including exponents. Replace
   nondecimal spellings with verified decimal equivalents. Do not infer
   characters previously trimmed away or assume that a saved zero was
   intended. Verify membership, reload and continuation. Stop for owner
   review if the original intent or equivalent filter is unclear.
   The existing Q-3 condition on 00059 still applies.
2. Deploy matching client and server builds. Exercise record search,
   opening checks, maps and attachments with authorized and suspended
   access. Check that a current denial triggers one authority report,
   an obsolete denial retries only that operation once, and an invalid
   redemption status and error pair cannot establish revocation.
3. Replace a displayed screenshot twice and then restore the original.
   Verify the canvas, thumbnail and picker follow the current decision.
   Try both replacement commands. A stale choice must leave the block
   unchanged. Quarantine must remove the offer. Verify the crop and
   covers on a confirmed replacement before export.
4. On a slide with more than 100 distinct attachments, interrupt a middle
   batch and retry it. Confirm that ordinary browsing stays available,
   the linked group is complete and ordered without duplicates, and
   switching slides discards pending results.
5. Keep SQL grants unchanged. During rollback drain traffic, restore
   matching builds and restart pagination. No database rollback is
   needed for this round. Keep affected features unavailable if the
   previous build could restore withdrawn pixels or silently change
   query membership.

No live inventory, deployment, data rewrite, new migration, commit or
external notification was performed. Include the new source files and
this retained tracker when packaging the working tree for review.

**Validation and handoff complete, 2026-12-19 UTC.** RA-01 through RA-08
are closed in the working tree. `make lint-markdown` reported zero
traceability findings. `git diff --check` and `git diff --cached --check`
passed. The operator retains target inventory, deployment and rollback
verification. Retain the tracker under Q-6.

## 20. RB remediation

The re-audit reopens the §19 closure. This section controls the work.
Keep §§15, 17.2, 18.4 and 19.3 for rollout. Each row owns implementation
and regression tests. Execute in order and record each exit below before
starting the next. No expansion of the adopted contracts is needed.

| Workstream and dependency | Decision and risk | Exit criteria |
|---|---|---|
| RB-01 after contract review | Bind report requests to dispatch authority under REQ-03-100. Late or missed denials can expose or conceal the wrong work. | Check both pages, malformed, cancelled, obsolete and concealed-incident responses and one report per denial. |
| RB-02 after RB-01 | Gate export commands and timers under the same authority. Retry during suspension can issue protected writes. | Preserve the attempt across suspension and verify poll, retry and role transitions with a controlled clock. |
| RB-03 after authority | Reconcile competing cold approvals under REQ-RC-120/121. Stale pixels can survive a replacement. | Exercise both orders, visible state, source reuse and cancellation. |
| RB-04 after RB-03 | Scope replacement to the live picker and original target. A late edit can erase covers. | Verify supersession, dismissal and intervening edits. |
| RB-05 after RB-03/04 | Keep reasons, offers and grid recovery coherent under design §13.2. Stale controls can prevent review. | Check successive files, hard refusal and restored editing without reselection. |
| RB-06 after authority and image recovery | Apply REQ-03-086a to binary reads. Distinguish temporary failure from contract failure. | Decode errors, preserve immediate reporting and expose local retry. |
| RB-07 after RB-06 | Preserve row revision independently of attachment order. Stale eligibility can enable insertion. | Test both arrival orders and insertion and drag availability. |
| RB-08 after RB-07 | Isolate linked results and retry by selection. Ordinary failures can hide attachments. | Verify independent progress, cancellation and selection changes. |
| RB-09 after contract review | Apply REQ-01-494 before browser trimming. Lost controls or format characters change identity. | Inspect both tag write payloads, NFC, control rejection and significant format characters. |
| RB-10 after contract review | Classify standalone diagnostics before interpolation loses context. Preserve strict SQL checks. | Exercise both policy fixtures and production policies with unchanged grants. |
| Validation and handoff after all ten | Check cross-component regressions and generated projections and document recovery. | Record results, limitations, compatibility and operator checks. |

### 20.1 Execution record

**Contract review complete.** The changes fit the existing behavior and
require no schema migration, data rewrite, grants or new adoption. Prior
measurements remain historical. Run IDs below locate the exact selection
in `.cartulary/test-results/<id>/run-manifest.json`.

- **RB-01 complete.** Dispatch now captures the committed shell report,
  observes raw denials and classified incident errors, retries an obsolete
  read once and blocks suspended requests. Stream events retain their own
  authority path. Paging cancels obsolete reads and clears denied history.
  `rb-authority` and `rb-types` caught a mutation payload shadowing the
  helper. After renaming it, `rb-authority2` passed the client row and
  `rb-types2` passed. The other seven authority rows passed in the first
  slice. Export timers next.
- **RB-02 complete.** Export runs retain their transaction and park the
  next dispatch until the observed role permits it. Read-only recovery
  allows polling but blocks starts, retries and cancellation. `rb-timers`
  passed both existing rows. The new clock case ran in `rb-ui`. Image ordering next.
- **RB-03 complete.** `rb-order-red` reproduced the newer selection
  returning unavailable when the cold paint finished first. Successful
  approvals now carry dispatch order per record, independent of the
  displayed digest and byte cache. Older approvals can only confirm a
  later one. `rb-order` passed three rows including both orders, cache
  eviction, replacement notification and the four read paths. Picker
  command ownership next.
- **RB-04 complete.** The picker cancels superseded work, including
  dismissal, navigation and suspension. The model requires the original
  immutable image before clearing any pixel edits. `rb-replace` passed
  the model and store rows and exposed a focus fixture replacing a text
  block. `rb-replace2` passed with an image fixture, including dismissal
  and reverse completion. Withheld views and editing recovery next.
- **RB-05 complete.** Any withheld reason can transition to a replacement
  offer or updated refusal. Restoring the selected digest reacquires the
  grid without reselecting. `rb-recovery` and `rb-canvas` passed controller,
  drawer and mounted editor coverage including a changed confirmation
  and withdrawal during confirmation. See §20.2 for the new grid test. Binary errors next.
- **RB-06 complete.** Binary errors use their generated operation
  tables, including unreadable denials. Temporary unavailability keeps a
  distinct result and offers retry through the picker, canvas, drawer
  and file Open actions. Updated the analyst guide. `rb-binary` passed
  nine rows, `rb-reporting` passed the shared release consumer and
  `rb-midtypes` passed. Evidence revision ordering next.
- **RB-07 complete.** The catalog carries Evidence row versions. Linked
  order now uses the latest observed metadata, including across searches
  and batches. Equal-version disagreement keeps restrictions. `rb-revision`
  passed the existing catalog, panel and picker cases. Both arrival
  orders, type, title, eligibility, drag and insertion passed in `rb-ui`. Independent
  loading and selection changes next.
- **RB-08 complete.** Attached results and retries render during ordinary
  loading or failure. Reads and published state are bound to the slide,
  IDs, reader and suspension state. `rb-linked` passed three existing
  rows. The new stalled list, retry and slide switch cases passed in
  `rb-ui`. Browser tag writes next.
- **RB-09 complete.** Bulk assignment and generic tag additions now
  apply raw control validation, Unicode whitespace, NFC and the creation
  bound before dispatch. Adapters, collection drafts and request decoding
  preserve format-only tags. Removal still uses the returned item ref.
  `rb-tags`, `rb-inspector`, `rb-decoder` and the follow-up
  `rb-tagmodels`, `rb-tagentry`, `rb-tagboundary` passed. Existing
  expanded predicate keys retain their original rules. SQL next.
- **RB-10 complete.** `rb-sql-red` reproduced both policies treating
  interpolated diagnostic text as unresolved SQL. The Go collector now
  preserves candidate text and the shared classifier handles a fixed
  prose prefix. Dynamic prefixes, separators, execution and unresolved
  cursor commands stay strict. `rb-sql` passed both fixture rows and
  `rb-module` and `rb-ownership` passed the production policies. No grants
  changed. Integrated validation and handoff next.

### 20.2 Integrated validation

**Selection correction.** The early slices ran previously catalogued
titles, including the cases extended in place. Seven new standalone
titles were initially skipped. Registered them in the Report Composition
test family. `rb-format` and `rb-generate` passed and regeneration updated
the execution topology render index. The `generate` target uses a tool
summary and has no graph for `target-plan` to display.

**Integrated results.** `rb-ui` ran all seven new cases and passed
22 of 23 rows, including all four browser scenarios. The drawer test
assumed disabled inputs when the grid was unknown. Manual coordinates
are allowed in that state. Changed the assertion to verify absent and
restored grid bounds and an actual edit. `rb-drawer` passed the repaired
row. The initial run recorded 283 passing tests and that one assertion
failure. The Timeline browser and three frontend rows passed in
`rb-timeline`.

**Policy follow-up.** Kept the SQL token classifier authoritative for
prose prefixes and added a negative formatted UPDATE case. Both
`rb-sql-final` fixture rows and the `rb-module-final` and
`rb-ownership-final` production checks passed. The remaining review
covers pending file reads during suspension and closing evidence.

**Closing checks.** A pending PDF could finish while the panel was
concealed. Suspension now closes its file URLs, aborts reads and prevents
late tab navigation even if transport ignores cancellation. An uncertain
deletion refreshes the list. `rb-format-end` passed. `rb-closure` passed
8/8 rows, including the export browser scenario and the pending PDF test,
with 14/14 units, one cache hit and 24/24 cleanups. The seven newly
registered tests have passing observations across `rb-ui` and `rb-drawer`.
The final export and lint commands used source
`sha256:ca5516f21dc9aacf5e3126bb9684bb6de85590e2693d6a64cdafbe9d677fd226`.
Earlier slices cover their respective inputs and include cache reuse.
The full repository and release suites were outside this targeted run.

| Public command | Passing runs and scope |
|---|---|
| `make test-slice OWNER=module.reportcomposition` | See the integrated run and repaired rows above. Browser coverage includes exports, the Incident panel, covers and replacement. |
| `make test-slice OWNER=module.timeline` | `rb-timeline` covers browser delivery, collection inspection, bulk planning and admission. |
| `make test-slice` for shared consumers | `rb-reporting` for module.reporting, `rb-tagmodels` for web.workbook, `rb-tagboundary` for module.workbook and `rb-web-policy` for web.architecture. |
| `make test-slice` for SQL | `rb-sql-final` for harness.command_surface, `rb-module-final` for module.records and `rb-ownership-final` for module.projections. |
| `make source-check` | `rb-catalog`, `rb-schema` and `rb-generated` passed the catalog, schema and generated checks. |
| `make lint` | `rb-ts`, `rb-web`, `rb-imports` and `rb-js` passed types, frontend, frontend-boundary and scripts respectively. |

For each slice use `declared_inputs.ROWS` in the named run manifest for
the complete selector. The listed passing commands exited zero. The
reviewed graph runs completed cleanup and passed retained-secret scans.
Earlier failures remain in their original run directories.

### 20.3 Operator handoff

Keep the previous deployment and rollback instructions. This round changes
client behavior and source analysis. There are no new wire fields, storage
changes or grant changes. No live inventory, migration, deployment, commit
or external notification was performed.

1. Exercise both history pages and open a PDF during an authority change.
   Confirm one check per applicable denial and no late tab navigation.
   Suspend between scheduled export requests. Confirm polling resumes
   for a reader and only an authorized writer can resume creation with
   its original transaction ID.
2. Verify concurrent image replacement in both completion orders. Dismiss
   one pick and supersede another. Restore the original while selected
   and check crop bounds, marks and covers. Retry a temporary failure
   from the affected preview. Review all redactions before export.
3. Verify attached screenshots remain usable while ordinary search fails.
   Change slides while loading and confirm a newly ineligible duplicate
   cannot be inserted or dragged. Verify bulk and inspector tag payloads
   with boundary controls and significant Unicode format characters.
4. Reconcile historical labels only against verified source data. Previous
   trimming cannot be reversed by inference. If rollback is needed, drain
   and restore matching builds. Keep affected actions unavailable while
   an older build could dispatch during suspension, show an obsolete
   image, lose covers or change tag identity. Follow Q-3 for any separate
   saved-view rewrite and Q-6 for tracker retention.

**Validation and handoff complete, 2026-12-19 UTC.** RB-01 through RB-10
are complete in the working tree. Operator rollout checks remain separate.

Documentation and whitespace checks passed. `make lint-markdown` reported
zero traceability findings. Both `git diff --check` and
`git diff --cached --check` passed. Include the retained tracker, which
is currently untracked, when packaging the working tree.

## 21. Commit candidate remediation

This section reopens §20.3 and controls RC-01 through RC-09. Keep prior
evidence and the operator obligations in §§15, 17.2, 18.4 and 19.3.
Each row is a separate workstream. Record its result before starting
the next. Validation closes the candidate assembled under RC-09.

### 21.1 Scope and sequence

**Specification review complete.** Core 00 precedence applies. Core 03
REQ-03-086a and REQ-03-100 govern public errors and incident recovery.
Report Composition REQ-RC-120 through 122 and 135 and design §13.2
govern images and export controls. The Testing Harness NLSpec section
on SQL architecture analysis completeness governs both policy consumers.
These requirements already cover the defects. No normative edits, adoption,
grants, wire changes, saved-view rewrite or additional migrations are needed.
The rows below state the behavior changes relative to §20.

| Phase and dependency | Areas and remedy | Rationale, durable benefit and risk if omitted | Compatibility and exit criteria |
|---|---|---|---|
| RC-06 after review | Clients, tests and view documentation. Use one dispatch-scoped denial observer for raw status and validated identity across reports, catalogs, previews and files. | Independent policies miss credential failures and can attribute late denials to a new session. Shared classification keeps local refusals local. | Some former generic failures now trigger recovery. Exercise malformed bodies, cancellation, obsolescence, local refusals and exactly one report. |
| RC-01 after RC-06 | Export controller and tests. Retain a confirmed job through poll-triggered uncertainty. | A failed read cannot establish the job's outcome. Preserving identity avoids duplicate exports and lost progress. | Resume observation for readers without restarting. Prove a denied poll, suspension, recovery and completion on one job. |
| RC-07 after RC-01 | Export requests, UI, tests and guide. Reconcile cancellation against job state and distinguish temporary failures on start, poll and history. | A stuck cancel flag or silent outage misleads analysts. Independent request state lets later operations recover safely. | Keep idempotent starts and page cursors. Test refusals, loss, terminal races, temporary errors, invalid envelopes and retry. |
| RC-03 after RC-06 | Image store, preview consumers and tests. Order replacement invalidation with approval dispatch. | An older mismatched paint can abort a newer choice. One order keeps choices and cache retirement consistent. | Keep immediate record withdrawal and explicit confirmation. Test three digests in both orders, visible offer, cancellation and source retirement. |
| RC-04 after RC-03 | Store, mounted views and tests. Distinguish first observation from renewed approval after withdrawal. | Without recovery notification a revoked handle can leave a permanent placeholder. Revalidate each consumer without trusting old pixels. | Preserve crop and covers. Recover canvas, thumbnail, picker and bounds without remount, collaboration event or reselection. |
| RC-05 after RC-04 | Grid API, canvas, drawer, tests and guide. Preserve temporary grid failure and retry at the affected controls. | A successful paint can hide missing editing bounds. Explicit state keeps the keyboard and pointer paths usable. | Preserve manual coordinates when dimensions are unknown. Fail only the grid, retry and verify restored editing. |
| RC-02 after review, before integration | SQL classifier and both fixture suites. Keep unknown construction visible until diagnostic text is established. | A hole after a relation can hide an entire write clause. A common rule protects future consumers. | Existing grants stay fixed. Reject unresolved producers and execution, accept ordinary diagnostics and pass production policies. |
| RC-09 after product and policy fixes | Git index, generated dependencies and handoff. Review scope, include imports, migrations and tracker, isolate independent work. | A partial snapshot loses implementation or includes unrelated work. A reproducible index makes verification meaningful. | Preserve existing staging intent and local work. Check manifest through 00058, required files, scope and whitespace. No commit or push. |
| RC-08 after RC-09 | Regression qualification, integrated checks, documentation and final readiness review. | Historical passes cannot establish the corrected candidate. Exercise failures with negative controls and review machine evidence. | Preserve historical results. Check the candidate with targeted rows, repository and release gates, cleanup, documentation and final index comparison. Record rollout limits and rollback. |

### 21.2 Execution record

- **Review complete.** The existing index stops at migration 00056.
  On entry 687 files had staged changes, 234 had unstaged changes and
  36 were untracked. RC-06 starts the implementation. Run IDs below use
  `.cartulary/test-results/<id>`. Each manifest records the exact selector.

- **RC-06 complete.** `cc-auth-red` failed the catalog and both preview
  operations on the previous implementation. One observer now handles
  immediate status, decoded denials, suspension and one obsolete read
  retry. Report writes retain owner-managed replay. Updated service and
  view documentation. `cc-auth` passed five targeted rows. RC-01 next.

- **RC-01 complete.** `cc-poll-red` reproduced the failed phase after
  an accepted job's poll was denied. Observation now backs off through
  the existing dispatch gate. `cc-poll` passed both session and credential
  denials, a suspended interval, reader recovery, original job identity
  and terminal success with one start. RC-07 next.

- **RC-07 complete.** `cc-export-red` caught the stuck cancellation,
  generic start failure and history error. `cc-export` passed the panel
  and controller rows with loss, refusal, poll retry, a late answer after
  termination and the same continuation cursor. The analyst guide covers
  recovery. `cc-types` passed. RC-03 next.

- **RC-03 complete.** `cc-order-red` reproduced the older mismatched
  paint canceling a later choice. Invalidation now compares outstanding
  selections and paints with the accepted decision, including picker and
  adoption lifetimes. A superseded offer cannot settle over a later digest.
  `cc-order`, `cc-order2` and `cc-order3` passed across store, views and
  controls, including both completion orders for three distinct digests.
  RC-04 next.

- **RC-04 complete.** `cc-recovery-red` exposed two failed UI assertions
  and a repeated refusal exhausting the thumbnail mock (harness classified
  the unhandled error as infrastructure preflight). A loading view can
  accept the refusal directly. `cc-recovery-view-red` then confirmed the
  stale placeholder. The store distinguishes cold from withdrawn records
  and wakes mounted consumers after a fresh decision, without treating
  an unredeemed preview as recovery. `cc-recovery` passed six rows including
  mounted canvas, thumbnail, picker and controls. RC-05 next.

- **RC-05 complete.** `cc-grid-red` failed the drawer and canvas
  controls with an otherwise visible image. The grid now returns its
  typed result. Each mounted consumer can retry its own temporary failure
  without invalidating other views. `cc-grid` passed all three selected
  rows, including later crop edits and manual entry. Updated the analyst
  guide. RC-02 next.

- **RC-02 complete.** Both fixture consumers failed as expected in
  `cc-sql-red`. The shared classifier keeps dynamic UPDATE targets and
  aliases under strict analysis unless a fixed prose delimiter rules out
  SQL. `cc-sql` passed the harness boundary and Go inspection fixtures.
  `cc-module` and `cc-projection` passed production checks with unchanged
  grants. RC-09 next.

- **RC-09 complete.** `cc-format` and `cc-docs` passed. Staged the
  report builder, follow-ons, shared dependencies, generated sources,
  tracker and migrations through 00058. The independent cache operator
  remains outside this candidate, including its admission, test catalog,
  artifact-store, harness prose and generated index delta. In an isolated
  detached checkout of the index, `cc-generate` failed on missing AJV.
  `cc-deps` installed pinned frontend dependencies through
  `make bootstrap PART=frontend`. `cc-generate2` succeeded and changed
  only the test family hash and enclosing digest in the generated render
  index. Staged that generated blob while preserving the combined working
  copy. Both indexes matched, no unmerged entries or whitespace errors.
  RC-08 validates this isolated source and reviews the final index.

### 21.3 RC-08 validation

Run IDs through `cc-mut` use the primary checkout's
`.cartulary/test-results/<id>`. From `cc-mut2`, use the same relative path
in the isolated worktree `rc-candidate-20261219/cartulary`. For a slice,
`run-manifest.json` records the exact `declared_inputs.ROWS`. For the
bootstrap and generation tools, use the target's `tool-run-summary.json`.
Markdown lint reports directly to the terminal.

**Regression qualification.** The seven new titles from §20 were registered
after the first RB runs. Exercised them with temporary changes confined
to the isolated worktree. The first `make test-slice` (`cc-mut`) exited 2
with `artifact/artifact_error`. Vitest rejected diagnostics outside the
checkout because the relative artifact root contained a parent traversal.
That run supplies no qualification. With a checkout-local result parent,
`cc-mut2` ran five frontend rows and exited 2 with
`product/test_assertion_failure`.

| Behavior deliberately removed | Observed failure in the registered case |
|---|---|
| Raw denial reporting | No authority observation for a protected operation |
| Temporary error classification on stored files | Missing temporary state on the export error |
| Suspension gate on export retries | A second dispatch during suspension |
| Grid reacquisition on restoration | The expected width of 800 was absent |
| Use of newer eligibility in the linked list | The duplicate had the wrong insertion control |
| Local preview retry | No preview retry button |
| Independent attachment retry | No linked recovery button, also caught by an existing ordering test |

Reviewed the individual Vitest observations for all seven failures and
their passes in `cc-restored` after restoring the six source files from
the index. Both runs completed cleanup and passed the retained-secret
scan. No mutation remains. The new RC assertions extend registered cases.
The earlier failed controls in §21.2 describe their own inputs.

**Repository check.** `cc-check` exited 2. The harness classified the
failure as `product/test_assertion_failure` in
`module.reference_data.integration.reference_pack_storage_schema`.
The unit's stderr (`go-499e70f744c87b86-6c80a7afa3f9`) records SQLSTATE
53100, no space left while cloning the PostgreSQL template. The schema
assertion never ran. The other 2,072 rows passed. All 672 cleanups
completed and the scan passed. After fixture release, `cc-check2` used
the same source and default cache policy. No check was suppressed and
no capacity, code or database setting was changed.

**Closing evidence.** The candidate is based on `73f1c06b3`. The isolated
checkout was intentionally dirty with the staged changes. Its tested Git
tree was `dd93b40b961ce4f6f2db1d4e0e164f5c73beaca9`. The following
manifests report the same source digest
`sha256:50e256c77229186e981dacd51933852b82af546343c8ee129eae50ccb0040f4f`.
Run IDs are the values of `CARTULARY_TEST_RUN_ID`. For each test slice
use the manifest's literal `ROWS` in addition to the owner.

| Run | Command | Passed units | Cache hits | Passed rows | Completed cleanup |
|---|---|---:|---:|---:|---:|
| `cc-restored` | `make test-slice OWNER=module.reportcomposition` for the affected frontend cases | 3/3 | 0 | 13/13 | 12/12 |
| `cc-lint-web` | `make lint CHECK=frontend` | 2/2 | 0 | n/a | 11/11 |
| `cc-lint-types` | `make lint CHECK=types` | 2/2 | 0 | n/a | 11/11 |
| `cc-check2` | `make check` | 407/407 | 375 | 2,073/2,073 | 45/45 |
| `cc-browser` | `make test-slice OWNER=module.reportcomposition` for all four browser scenarios | 13/13 | 0 | 4/4 | 26/26 |
| `cc-fixtures` | `make test-slice OWNER=harness.command_surface` for both SQL checker fixtures | 5/5 | 0 | 2/2 | 14/14 |
| `cc-release` | `make release-check` | 27/27 | 1 | 7/7 | 37/37 |

The seven listed commands exited zero. Reviewed their summaries, row
outcomes where applicable, cleanup and passing retained-secret scans.
The reference-data unit passed on the second check. The only difference
from the row inventory in §19's `rc-check2` is the excluded cache
maintenance row. The repository check includes generated drift, schema,
ownership, both production SQL policies and migration integration. The
separate fixtures test the checkers themselves. The browser slice covers
PDF export, incident-panel insertion, covers and replacement. The release
gate covers packaging, startup, recovery and reference packs. Cached
results are reused evidence. Earlier performance and visual refresh
records remain historical.

### 21.4 Commit review and operator handoff

Keep the staged snapshot together. The five remaining tracked deltas and
13 untracked files belong to independent cache maintenance. In particular,
the harness NLSpec and `tools/execution_topology_render_index.json` have
both staged and unstaged changes. Staging the entire directory or using
`git commit -a` would combine those efforts and invalidate this review.
The staged migration history includes 00053 through 00058 against the
base commit. No 00059 is included.

Follow §§15, 17.2, 18.4, 19.3 and 20.3 for target inventory, paired
deployment, protected data, saved views, rollback and owner follow-ups.
In particular, stop for owner review on any prefix that cannot be
represented exactly. Keep the conditional Q-3 decision on 00059.
The [analyst guide](../user_guides/report_builder_analyst_guide.md)
covers local recovery. Add these checks on the target.

1. Interrupt an accepted export's poll with a denial. Verify one authority
   check, no dispatch during suspension, read-only recovery of the same
   job and no duplicate start. Lose a cancellation response. Verify the
   next authoritative state, retry availability and a terminal result
   that survives late answers. Interrupt a history continuation and
   retry the same page.
2. Select a newer file while an older paint completes. Check both orders,
   quarantine and restoration across mounted views. Confirm replacement
   explicitly, verify covers, and retry a grid-only outage at the affected
   controls before editing or exporting.
3. If a regression appears, pause affected workflows and drain traffic.
   Restore the paired builds under the earlier migration safeguards.
   Reconcile outstanding exports and revalidate images and covers before
   resuming. Preserve the SQL ownership checks and existing grants.

No live inventory, migration, rollout, commit, push or external
notification was performed.

**RC-08 complete, 2026-12-19 UTC.** RC-01 through RC-09 are closed
for commit review. `make lint-markdown` reported zero traceability findings.
The 811-file staged candidate matches the isolated index. Only this tracker
changed after product validation. The staged, unstaged and combined
whitespace checks passed and there are no unmerged paths. The existing
index is ready to commit. Deployment remains subject to the target checks
above. Retain this handoff under Q-6.

## 22. RD corrective review

**Reopened after re-audit.** This section supersedes §21.4's readiness conclusion.
Its evidence remains historical. The isolated baseline at `73f1c06b3`
reproduced all 811 paths and tree
`cc3cdd8d731d29ae717f65bfbea7cee6939186cd`. Keep the primary index,
its separate cache work and the earlier validation checkout untouched.

### 22.1 Owner review

| Gap | Reopened work | Owner and acceptance condition |
|---|---|---|
| RD-01 | RC-06 | Core 03 REQ-03-100 and 287b. Every Reporting fetch observes its own dispatch authority once. |
| RD-07 | RC-06 and RC-07 | Core 03 REQ-03-086a and 301, Core 01 REQ-01-702. Offer retry for a decoded outage. Refusal of a replay leaves any earlier uncertain attempt unresolved. |
| RD-02 | RC-03 and RC-04 | Report Composition REQ-RC-120 through 122 and 126. A superseded approval cannot restore pixels, bounds or an offer. |
| RD-03 | RC-07 | Table 6-A2 and REQ-RC-130. Recover one creation intent to one Job. |
| RD-05 | RC-07 | Core 01 §3.3.9.1. Cancellation and polling accept monotonic observations of one Job. |
| RD-06 | RC-06 | Core 03 REQ-03-287b and Core 01 REQ-01-478b. Paging and refresh leave Open independent. |
| RD-08 | RC-07 | REQ-RC-033, 135, 136 and 140. Deleted and evicted exports lose file actions. |
| RD-04 | RC-02 | Testing Harness NLSpec, SQL architecture analysis completeness. Both policies reject unresolved producers without broader grants. |

Preserve the confirmed polling and independent grid recovery of RC-01 and
RC-05. Renew RC-08 and RC-09 on the corrected candidate. Design §§10.8,
12.8, 13.2 and 14.2 govern feedback and focus. The owners already define
these behaviors. No new profile, protocol, migration or adoption is needed.

### 22.2 What changed and why

- **RD-01 and RD-06.** Reporting uses the same dispatch observer as Report
  Composition. Release pages, transferred-file metadata, snapshot checks,
  both submissions, Job reads, cancellation and PDF or SVG Open all
  participate. Read requests can reissue once under newer authority.
  The owner of a write controls recovery. A transport denial is observed
  before decoding and a decoded incident or bootstrap denial is observed
  at most once. File-specific refusals stay local. Refresh and paging own
  the list. A separate abort signal owns Open through SVG conversion and
  PDF delivery. Suspension or retirement closes both lifetimes.
- **RD-07.** A decoded service outage reaches catalog pages, attached
  batches, change checks, map reads, the deck list and dialogs, draft
  synchronization, Reporting and export recovery. Keep the page or batch
  position for retry. Preserve an uncertain write through a refused replay.
  The retry policy stays with the operation. Malformed envelopes and
  transport failures cannot prove that an earlier write was refused.
- **RD-02.** A newly accepted digest retires incompatible source data and
  outstanding redemptions immediately. Verify the accepted decision again
  before retaining bytes, selecting a grid, delivering a preview, painting
  or publishing a replacement. A withdrawn record still needs a fresh
  decision. A stale result cannot restore its pixels or discard new work.
- **RD-03 and RD-05.** Keep only the frozen export start request in app
  memory while admission is unresolved. Account, incident and deck scope
  the record. Exhaustion, an unverifiable success or denial after a lost
  response offers **Recover export** to a writer. Reuse the transaction,
  page choice and saved version. An accepted Job or definitive rejection
  ends that retention. A validated Cancel response supersedes any pending
  poll. Require the same Job, actor and incident, monotonic progress and
  one canonical export reference on success. A terminal response settles
  immediately. An inconsistent receipt leaves progress subject to a fresh
  observation.
- **RD-08.** Suppress stale controls on deletion and reconcile history on
  refresh, reattachment and collaboration changes. A partial list needs
  a singleton check before declaring a retained result gone. Revoke
  matching object URLs and abort outstanding opens when the file goes
  away. A failed page provides no proof of removal.
- **RD-04.** The Go collector preserves possible embedded UPDATE statements
  even after an unknown prefix or unsupported format. Both architecture
  policies pass them to the shared classifier. Their grants are unchanged.
  The regression titles and source inventory are authored inputs.
  `make generate` refreshed the execution topology render index.

### 22.3 Regression qualification

Each control exercised the new tests against the original implementation
of the affected subsystem before its repair. Each control below exited 2 with
`product/test_assertion_failure`. The failures are positive evidence that
the regressions detect the gaps. Earlier RC evidence alone cannot close
these findings.

| Control | Scope and observed failures |
|---|---|
| `rd-reports-red` | One Reporting row. Missing denial callback, Open still busy after refresh and generic outage text. |
| `rd-builder-red` | Seven Report Composition rows. A stale paint was shown, the start became terminal, Cancel lost the Job, ready actions survived deletion and outage paths lost their distinction. |
| `rd-sql-red` | Both SQL fixture rows let unresolved standalone producers escape analysis. |

During implementation, the first catalog run (`rd-catalog1`) exposed an
old expectation that every 503 was a lost response. `rd-img1` exposed
the difference between a superseded paint and a paint with no recorded
approval in the component doubles. `rd-runs1` exhausted a mock poll queue
and reported `infra/preflight_error`. The corrected case advances through
the intended lost poll. `rd-panel1` exposed a standalone viewer fixture
missing its production provider. `rd-policies` caught the new module
missing from the source inventory. The two earlier type checks
(`rd-types1`, `rd-types2`) caught incomplete state types and optional map
construction. `rd-format` found three lint issues in the new retry effect
and recovery maps. Each command exited 2. The final runs below cover
the repaired paths. No regression mutation is part of the candidate.

All the runs described above completed cleanup and passed their retained
secret scans. Each run directory is under `.cartulary/test-results/<run-id>`
in the isolated checkout. Use the run ID as `CARTULARY_TEST_RUN_ID` to
locate evidence. For a new invocation choose a fresh ID. For each slice
the exact `ROWS` selection is in `run-manifest.json` under
`declared_inputs.ROWS`.

### 22.4 Acceptance on the corrected source

The staged tree before final documentation was
`5bcfb2a176eec261b963d3c552c983dda62f82d0`. The manifests below identify
base `73f1c06b32a4f964208b27435daa33c7c5ef1a09` and source digest
`sha256:09255161f6c502290f5ab2c392ed3a0d8b90712c2a7ba3346dcb6f5cae3ec545`.

| Run | Command and selected scope | Units passed | Cache hits | Rows passed | Cleanup completed |
|---|---|---:|---:|---:|---:|
| `rd-web` | `make test-slice OWNER=module.reportcomposition` for the affected frontend rows | 3/3 | 0 | 22/22 | 12/12 |
| `rd-reports` | `make test-slice OWNER=module.reporting` for the workflow, controller and progress | 4/4 | 1 | 3/3 | 12/12 |
| `rd-authority` | `make test-slice OWNER=web.workbook` for incident authority | 2/2 | 0 | 1/1 | 11/11 |
| `rd-errors` | `make test-slice OWNER=web.application` for public errors | 2/2 | 0 | 2/2 | 11/11 |
| `rd-policy` | `make test-slice OWNER=web.architecture` for error, ownership and transport policies | 2/2 | 0 | 3/3 | 11/11 |
| `rd-fixtures` | `make test-slice OWNER=harness.command_surface` for both SQL policy fixture rows | 5/5 | 1 | 2/2 | 13/13 |
| `rd-lint` | `make lint CHECK=frontend` | 2/2 | 0 | n/a | 11/11 |
| `rd-types` | `make lint CHECK=types` | 2/2 | 0 | n/a | 11/11 |
| `rd-browser` | `make test-slice OWNER=module.reportcomposition` for PDF, Incident, covers and replacement | 13/13 | 0 | 4/4 | 26/26 |
| `rd-rptbrowser` | `make test-slice OWNER=module.reporting` for the release list and PDF | 12/12 | 0 | 1/1 | 23/23 |
| `rd-a11y` | `make test-slice OWNER=module.reportcomposition` for keyboard, focus and announcements | 12/12 | 0 | 1/1 | 23/23 |
| `rd-check2` | `make check` | 407/407 | 375 | 2,073/2,073 | 45/45 |
| `rd-release` | `make release-check` | 27/27 | 0 | 7/7 | 40/40 |

All 13 commands exited zero. Reviewed the manifests, summaries, selected
rows, terminal outcomes, completed cleanup and passing retained-secret
scans. `rd-format3` also passed `make format` before this selection.
The release rows cover the benchmark claim, licenses, SBOM, standup,
reference packs, operational recovery and operator process evidence.

**First repository check.** `rd-check` exited 2 with
`product/test_assertion_failure` and 2,072 passing rows. In
`module.workbook.catalog.single_connection_rollback_assertions_for_manage_3c34c59fa8`
the seven failed cases all reported SQLSTATE 53100 during PostgreSQL
fixture writes. See `unit-logs/go-d189316d67be5624-bff7598540d4/stderr.log`.
All 673 cleanup actions completed and the retained-secret scan passed.
The second run reused 375 units and executed the affected unit again on
unchanged source. The workbook row passed with exit zero. Database capacity
under load remains an environment risk.

The browser export test admits a real start, drops the response, exhausts
the automatic retry budget, recovers the identical request and observes one
PDF. It compares Open and Download, then deletes the displayed export and
checks the list and controls. The Reporting browser test holds the PDF
request across Refresh, compares the opened bytes with the download and
verifies that Open becomes available again. These runs supersede
`rd-browser1`, `rd-rptbrowser1` and `rd-a11y1` from before the final
route, authority and lifecycle refinements. `rd-fixtures` exercises the
checkers themselves. Repository checks include both production consumers.
Cache hits count as reused evidence. The selections overlap and their rows
should not be added to the repository total.

### 22.5 Staging and handoff

Use the detached RD checkout for the candidate. Leave the primary checkout
and the earlier RC evidence intact. Keep the report portion of the generated
topology index separate from the primary checkout's cache maintenance work.
The latter and its separate fixtures tracker are outside this review.

The [analyst guide](../user_guides/report_builder_analyst_guide.md) covers
recovery. Pending starts survive same-account session expiry, navigation
and role changes within the tab. Signing out, changing accounts, losing
membership, reloading or closing the tab discards them. After a reload,
check **Past exports** and reconcile any work still running before starting
another export. Native attachment downloads remain browser managed. Their
responses cannot trigger the fetch observer. Open, list and reconciliation
requests can. On the target, repeat the checks in §21.4 with these cases.

1. Interrupt export admission after commit. Reopen the same deck as a viewer,
   restore edit access and recover the original request. Confirm one Job and
   one result. Exercise a cancellation that already returns the terminal Job.
2. Refresh while opening a release. Check PDF and SVG, then suspend access
   during a read. Confirm that the abandoned tab closes and protected
   content disappears. Verify local file refusals and a retryable outage.
3. Delete the displayed export from another session. Check retirement of
   its actions after reconciliation. Also test retention eviction and a
   partial or unavailable history page.
4. Restore a quarantined screenshot under competing requests and review
   the new file and covers at every mounted view before exporting.

Keep the deployment, drain, rollback and migration safeguards of §§19–21.
No target inventory, live migration, deployment, commit, push or external
notification was performed.

**Commit review.** The isolated candidate is ready for commit review
against RD-01 through RD-08. The index contains 813 paths relative to the
base. The two additions to the previous 811-path selection are
`apps/web/src/reportBuilder/exportRecovery.ts` and the existing
`apps/web/src/workbook/components/WorkbookIncidentControlsPresentation.tsx`.
After product validation only this tracker, the analyst guide and the
report builder source overview changed. The staged, unstaged and combined
whitespace checks passed. No unmerged or untracked paths remain in the
isolated checkout. Keep the paired release and target checks above.
