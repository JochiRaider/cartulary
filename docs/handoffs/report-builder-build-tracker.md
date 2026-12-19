# Report builder build tracker

Phases 0 to 9 are complete (§12). Appendix J records SU-1 through SU-27
and the subsequent FU-1 through FU-3. The original closing runs and the
2026-12-18 audit below describe the build at that time. For current results,
migration notes and owner follow-ups, use the [follow-on
tracker](report-builder-follow-on-remediation-tracker.md). The maintainer's
review of the builder (row 6 Review) remains open.
Finding F-33 (one source for the diagram frame's headers) was fixed after
Phase 9 closed. The source baseline is `main` at `73f1c06b3`; none
of the work is committed.

This tracker turned the report builder design draft into work that can be done
over several sessions. §13 maps each part of the draft to the requirements that
planned it; the draft itself was removed in BW-9.5 once its content lived in the
specifications. It covers specification,
design decisions, code, tests, documentation and final handoff.

## 1. How to use this tracker

1. Read §2 and §4. They hold the settled decisions and the target design. Do not
   reopen them without a new instruction from the maintainer.
2. Check §6. A phase cannot start while an open decision it needs is unanswered.
3. Open the phase in §9 and work through its items in order.
4. After each item, update its row in §12 and add a line to §14.
5. Before ending a session, update the status line above and the "Next" line in
   §14.

Rules that apply to every session:

- Adopted specification text changes only when the maintainer adopts the unit
  that changes it (§7).
- A database migration needs the maintainer's explicit authorization for that
  migration (§6, Q2).
- Nothing is committed or pushed unless the maintainer asks.
- If the code contradicts this file, trust the code, correct this file, and say
  so in §14.

Identifiers used here:

| Prefix | Meaning |
| --- | --- |
| `S-n` | Decision made by the maintainer |
| `A-n` | Architecture decision made by this plan |
| `Q-n` | Open decision |
| `SU-n` | Specification unit to adopt |
| `BR-p.n` | Requirement `n` of phase `p` |
| `BW-p.n` | Work item `n` of phase `p` |
| `K-n` | Risk |

## 2. Purpose and settled decisions

Help an analyst build a clear presentation of what happened, quickly, from the
incident they already have in Cartulary. The analyst decides what the slides say
and how they look. The builder saves work.

All of these came from the maintainer on 2026-12-16.

| ID | Decision |
| --- | --- |
| S-1 | Slides first. Written documents are not part of this build. |
| S-2 | Most of a deck explains what actually happened. Other topics share one or two slides. |
| S-3 | Evidence sits on the same slide as the events it belongs to. It is usually a screenshot, taken from evidence storage. |
| S-4 | Slide titles are typed by the analyst and may state what happened. |
| S-5 | The story slides use Mermaid diagrams inside Slidev. |
| S-6 | The slides are an informative, abstract picture. They are not a literal timeline. |
| S-7 | Incidents branch, fail, overlap and return. The builder must handle that and push what the medium can show. |
| S-8 | Slidev and Mermaid are used together for the best visual result. |
| S-9 | A step may stand on a slide without a linked workbook record. |
| S-10 | "The goal is to aid the analysts in building a presentation, not in strictly adhering to an imaginary framework." No required structure, required sources, source checks or markers. Where a rule gets in the way, change the rule. |
| S-11 | Prefer clean structural fixes. Remove behavior that only creates compatibility work. Carry a feature forward only when it improves the future product. |
| S-12 | The deck document replaces the composition document, and decks leave the release flow (A-1, A-2). Answer to Q1: "Yes, replace it". This settles the design. It does not adopt specification text (§7) or authorize a migration (Q2). |

S-10 decides every later question of taste. A rule may be added only when it
protects a person or a system. §4.9 is the complete list of such rules.

Not in this build: written documents, PowerPoint files, sharing outside the
organization, several people typing in the same slide at once, comments, custom
themes, a second window for speaker notes, and any change to how generated reports
are made or approved.

## 3. Where the code stands today

### 3.1 What exists

| Area | Today | Evidence |
| --- | --- | --- |
| Report Composition module | 23 source files and 19 test files. It stores drafts and frozen versions, and replays repeated requests safely. | `internal/modules/reportcomposition/` |
| What a composition can say | Eleven kinds of edit to a generated template deck, such as `exclude_section` or `insert_diagram_slide`. It cannot hold a slide. | `document.go`, Report Composition §11 |
| Screen for compositions | None. No web code calls the composition routes; one test lists the route name. | `git grep report-composition apps/web/src` |
| Reporting screen | A drawer that makes a snapshot and an internal draft, and shows their IDs | `apps/web/src/reporting/ReportingPanel.tsx` |
| Reporting pipeline | Snapshot, redaction, template sections, deck, Slidev or Mermaid, then PDF or SVG | `internal/modules/reporting/` |
| Link between the two | Reporting imports Composition's types. 24 of its non-test files do. Ten files (1,480 lines) exist only for compositions. | `internal/modules/reporting/composition_*.go`, `preview_*.go`, `diagram_layout.go` |
| Renderer | Slidev 53.0.0, Mermaid 12.2.0 with one patch, and Chromium, run in a sandbox with no network | `packages/report-renderer/`, `internal/platform/renderprocess/` |
| Rendered files | Stored in the database, one `bytea` value per file, up to 250 MiB for a PDF (Reporting Table 25-A). The schema also allows object storage, but nothing writes it. Imported artifacts use 64 KiB chunks instead. | `render_bundle.go:22`, migration `00023`, `portable_storage.go` |
| Evidence files | In object storage, each with a recorded SHA-256. Opened through short-lived handles. | `internal/modules/evidence/route_handle_handlers.go` |
| Extension workspace | One exists: Network Analysis. It shows how to add a full workspace. | `apps/web/src/networkFlow/`, Core 01 §3.3.10.1 |

### 3.2 What stands in the way

| ID | Problem | Why it matters | Closed in phase |
| --- | --- | --- | --- |
| G-1 | No route returns a rendered PDF, and no route lists an incident's releases | An analyst cannot open the report they just made | 2 |
| G-2 | A composition can only rearrange generated content (REQ-RC-060a, REQ-RC-062) | An analyst cannot add a slide, a box or an arrow of their own | 3, 6 |
| G-3 | Typed text may not state facts about the case (Composition Table 3-A, Reporting REQ-RPT-062e) | It contradicts S-4 and S-10 | 1, 3 |
| G-4 | Raw Mermaid may not be saved (REQ-RC-083a) | It contradicts S-5 | 1, 3 |
| G-5 | The renderer accepts only plain flowcharts and plain sequence messages (REQ-RPT-081, 084, 085) | No groups, colors, loops or Gantt charts | 1, 5 |
| G-6 | Slide layouts are `default`, `cover` and `section` only | No columns | 3, 5 |
| G-7 | A preview is a full render job with a 15-minute default limit, needs a snapshot, and needs a redaction profile digest the client cannot look up (Composition Table 6-F) | There is no way to see a slide while editing | 5, 6 |
| G-8 | Snapshots hold evidence titles but no reference to the file | Screenshots cannot reach a slide | 4 |
| G-9 | The evidence metadata route says whether a file can be previewed, but not whether it is an image | A picker cannot list only screenshots | 4 |
| G-10 | Compositions have no name, and old previews are never removed | A list of decks is unreadable, and storage only grows | 3, 5 |
| G-11 | The step that turns a Mermaid drawing into safe SVG refuses some normal drawings: dashes on a curve or a box border, shadows, and clipped shapes | Some diagrams that look fine in Mermaid would fail to export | 0, 5 |
| G-12 | A release file is one database value. Reading it means loading all of it. | A download of a large PDF holds the file in memory, about twice over. A few at once can exhaust the server. | 2 |

### 3.3 Facts measured for this plan

| Check, 2026-12-16 | Result |
| --- | --- |
| Five sample slides rendered with the pinned Slidev and Mermaid | A map with 11 boxes and 12 arrows reached 14 px text on a 1280 px slide. That is near the limit. |
| Diagrams at Mermaid's own size | They ran out of their column and pushed content to the next page. They must be fitted to their space. |
| Can a box be moved by hand and still be drawn by Mermaid? | Yes. Mermaid accepts a layout plug-in (`registerLayoutLoaders`). A 40-line plug-in placed four boxes and a group exactly where asked. Shapes, colors, arrows and labels stayed Mermaid's own. |
| Are two renders of that diagram identical? | Only with `handDrawnSeed` set. Without it, some shapes contain random numbers. The current profile does not set it. |
| Size of Mermaid in a browser | About 1.6 MB compressed for every diagram type together. It loads in parts, so a page needs only what it uses. |

These ran in a scratch folder, outside the product.

**Phase 0 results, 2026-12-16.** These also ran in a scratch folder, with the
pinned Slidev, Mermaid and Chromium from `packages/report-renderer`. The test deck
is the set of design samples from the first session, plus a text-only slide.

| Check | Result |
| --- | --- |
| Test deck (BW-0.1) | Six slides: a full map with a key row and numbered steps; a key step with two screenshots, number badges and a date strip; before and after as two sequence slides (`par`, `loop`, `rect`, `box`, notes); a Gantt chart with a callout; and text only. Two reveal steps, so 8 PDF pages. |
| Plain page against Slidev (BW-0.2) | One stylesheet and one drawing function drew both. Across 31 blocks and 69 text lines, the largest difference was 0.00 px for blocks and for line boxes, and no block broke into different lines. Each PDF page, turned back into pixels, lined up best with the plain page at offset 0,0; every 1 px shift matched worse. Both sides used Chromium and the same fonts, so the PDF stays the reference. |
| Refusals (BW-0.3) | With today's profile and `materializePassiveSVG`, 9 of 13 test diagrams were refused, and a state diagram changed between renders. Causes: dashed arrows, which Mermaid 12 draws with curves even when asked for straight lines; a zero-length marker line from sequence `autonumber`; fixed-angle markers on sequence participant types; shadow filters in timelines and sequence `rect`; and random numbers in state shapes. |
| Fixes for BW-0.3 | Keep `stroke-dasharray`, `stroke-dashoffset`, `stroke-linecap`, `stroke-linejoin` and `font-style` as attributes instead of turning dashes into shapes. Accept zero-length marker lines and fixed-angle markers. Switch the two shadow filters off in the profile, so the converter still refuses every filter. Set `handDrawnSeed` and deterministic IDs. With these, all 13 convert, and two renders of each are byte-identical. |
| Hand placement (BW-0.4) | A 60-line layout plug-in runs Mermaid's own layout, then moves the chosen boxes. Boxes land exactly where asked (largest error 0), groups follow their boxes, and arrows to moved boxes become straight, with two arrows between the same boxes bent apart. Output passes the deck converter and is byte-identical across renders. Mermaid's automatic layout of the full map was tall and tangled, so hand placement is needed (A-6). |
| Reveal steps (BR-0.5) | Each step is its own PDF page. The kit hides later blocks without moving anything else. Slidev's click system is not used. |
| Export time (BW-0.5) | Outside the sandbox, Mermaid drawn inside the export page, five runs each: 5 slides 3.4 s median (slowest 3.5), 25 slides 3.8 s (3.9), 60 slides 4.6 s (4.7). Starting the browser and page takes most of it; each slide adds about 20 ms. |
| Sandbox (BR-0.4) | The installed renderer accepts only restricted Markdown, so a deck cannot run there before Phase 5. The sandbox time is a Phase 5 exit item. |
| Small diagram text | The smallest text per page ran from 10.2 to 15.3 px. The full-map sample, which reads well, is 11.3 px. Wide maps in narrow columns reached 4.6 to 5.9 px. |
| Hostile diagrams | Configuration blocks and front matter can turn on HTML labels; the converter then refuses the drawing. `click`, `href` and sequence `link` produce links, which it also refuses. `img:` on a box makes Mermaid fetch the address while drawing, before any conversion. Icons from unregistered packs load nothing, and `url()` in `classDef` does not parse. No script or dialog ran. No product file sets a Content-Security-Policy for the web app. |
| Slide kit details | `@font-face` must be declared on the page, because fonts declared inside a shadow root do not load. An image's frame must take the picture's proportions, or its caption floats far below it. |
| Slidev's part | The kit draws every pixel inside a shadow root. Slidev supplies one page per slide and the print route (Q13). |

These results changed the plan: rows of columns, image badges, marks on diagrams,
three inline items and the sample profile (§4.3, §4.4); the deck converter list
and the drawing frame (G-11, §4.4, Phase 6); the small-text warning at 10 px; the
Phase 5 Slidev host; Q12 and Q13.

### 3.4 How each gap is closed

Each entry gives the fix, where it lands, why, the long-term benefit, the effect on
existing data and callers, the risk of leaving it, and how to tell it is done.
"Spec" means a unit in §7, which changes only on adoption.

**G-1. No route serves a rendered file or lists releases.**

- Fix: add `GET /api/v1/incidents/{incident_id}/releases` (newest first, paged)
  and `GET /api/v1/releases/{release_id}/content` (the main file). Both use one
  download helper that the retained-artifact route also moves onto, and that deck
  exports use in Phase 5. The reporting drawer lists reports with `Open` and
  `Download`.
- Where: spec (SU-3), contracts, Reporting, the drawer, tests.
- Why: the reports exist but cannot be reached. One helper means one set of
  headers, checks and streaming rules for every file Cartulary serves.
- Benefit: later downloads reuse a proven path instead of copying it.
- Compatibility: new routes only. SU-3 lifts the ban on download links in
  REQ-03-287b. The retained-artifact route keeps its contract.
- If left: analysts cannot open what they made, and Phase 5 writes a second
  download path.
- Done when: the Phase 2 exit items pass.

**G-2. A composition can only rearrange generated content.**

- Fix: replace the composition document with the deck document (§4.3), and
  delete the eleven operations, anchors and diagram declarations (A-1).
- Where: spec (SU-1, SU-4, SU-10), contracts, Composition, tests.
- Why: what the analyst makes is a slide. Edits against a generated template
  cannot express one, and keeping both models doubles the work.
- Benefit: one model, owned by Composition, with no tie to template internals.
- Compatibility: breaking. Schema `v2`, extension contract major 2, and existing
  compositions deleted by migration (Q2). No screen uses them today.
- If left: there is nothing for a builder to edit.
- Done when: the Phase 3 exit items pass, and `git grep` finds none of the old
  operation names outside migrations and history.

**G-3. Typed text may not state case facts.**

- Fix: remove the case-fact ban and template rows from Composition Table 3-A,
  narrow REQ-RPT-062e to generated reports, and scope REQ-01-395 to what the
  server generates (SU-5). Phase 3 removes the matching checks.
- Where: spec first, then Composition code.
- Why: S-4 and S-10. The rule was written for generated reports.
- Benefit: the rule set states only protections (§4.9), so later features do not
  inherit invented limits.
- Compatibility: none for generated reports, which keep the rule.
- If left: the builder either breaks an adopted rule or works around it in code.
- Done when: BR-1.2 holds, and no code path inspects what deck text says.

**G-4. Raw Mermaid may not be saved.**

- Fix: the Mermaid text is the stored form (A-5). Remove REQ-RC-083a. Safety
  moves to drawing time: the slide kit refuses the constructs in §4.9, in the
  browser and in the sandbox alike.
- Where: spec (SU-1), slide kit, tests.
- Why: S-5. Safety belongs where content becomes pixels, not where it is saved.
- Benefit: one stored form and one place that checks it.
- Compatibility: none. No stored composition holds Mermaid text.
- If left: the story slides cannot exist.
- Done when: every row of §11.3 for diagrams has a test that fails when the
  check is removed.

**G-5. The renderer accepts only plain flowcharts and sequence messages.**

- Fix: decks allow five types and everything the pinned Mermaid draws in them
  except §4.9 (§4.4). REQ-RPT-081, 084 and 085 are narrowed to generated reports.
- Where: spec (SU-1, SU-2), slide kit, renderer, tests.
- Why: those rules keep generated diagrams deterministic. They were never meant
  for an analyst's drawing.
- Benefit: adding a type later is one list entry and one test diagram.
- Compatibility: generated reports stay byte-identical.
- If left: no groups, colors, loops, notes or Gantt charts.
- Done when: a test diagram of each type exports, and generated-report goldens
  do not change.

**G-6. Only three slide layouts, none with columns.**

- Fix: one grid. One to three rows, each with one to four columns whose widths
  are in twelfths, and row and block heights as shares. The slide kit draws it;
  one Slidev host component gives the kit its page (Phase 0, §3.3).
- Where: spec (SU-1), slide kit, renderer, builder.
- Why: one grid covers every starter. Named layouts would keep growing.
- Benefit: a new starter is content, not code.
- Compatibility: generated reports keep their three layouts.
- If left: no columns, so evidence cannot sit beside its events (S-3).
- Done when: the six fixture slides match between browser and PDF within 1 px.

**G-7. Seeing a slide needs a full render job.**

- Fix: the browser draws slides live from the slide kit (A-4). The preview job,
  its storage and its routes are deleted. Export is the only sandbox render
  (A-9).
- Where: spec (SU-1, SU-4), Composition, Reporting, renderer, tests.
- Why: a render job is slow, and needs a snapshot and redaction inputs that a
  deck does not have.
- Benefit: instant feedback, and one job kind, two tables and one recovery path
  fewer.
- Compatibility: job kind `composition_preview_v4` and its rows are deleted by
  migration.
- If left: no way to see a slide while editing, and preview storage grows.
- Done when: the Phase 5 parity item and the Phase 6 typing item pass, and no
  preview names remain.

**G-8. Snapshots hold evidence titles but no reference to the file.**

- Fix: leave snapshots alone. A deck works on the live incident (A-3). An image
  block names its evidence record, and Composition reads the file through an
  Evidence reader port (A-7).
- Where: Evidence port, spec (SU-9).
- Why: adding file references to snapshots would change generated-report inputs
  for no user of them.
- Benefit: snapshots stay a generated-report concern, and Evidence stays the only
  owner of whether a file may be shown.
- Compatibility: none.
- If left: screenshots cannot reach a slide.
- Done when: the Phase 4 exit items pass.

**G-9. The evidence metadata route does not say whether a file is an image.**

- Fix: add `preview_kind` to each metadata item, from the classifier the access
  handles already use. The picker lists evidence through the workbook query route
  and keeps items whose kind is `image_inline`. The image step still checks the
  real bytes, so a wrong declared type cannot get through.
- Where: spec (SU-9), contracts, Evidence, tests.
- Why: the server's classifier stays the only authority. The client does not copy
  content-type rules.
- Benefit: any later picker gets the same answer.
- Compatibility: one new response member.
- If left: the picker cannot filter, or the client duplicates the classifier.
- Done when: a route test shows `preview_kind` for each media class.

**G-10. Compositions have no name, and stored previews are never removed.**

- Fix: a `title` on the deck resource, outside the document. Preview storage goes
  with previews (G-7). Each export holds its own document and PDF, and only the
  newest 20 per deck are kept (Q5). Images are not stored (R-5).
- Where: spec (SU-1), migrations, Composition.
- Why: every stored thing needs an owner-defined end.
- Benefit: storage grows with decks, not with clicks.
- Compatibility: `title` is added by migration. Old compositions are deleted
  anyway.
- If left: an unreadable deck list, and storage that only grows.
- Done when: the 21st export removes the oldest, and two exports of one image
  block hold the same image bytes.

**G-11. The safe-SVG step refuses some normal Mermaid drawings.**

- Fix: Phase 0 found five causes and a fix for each (§3.3). The converter moves
  into the slide kit with two allow-lists. The release list is today's, unchanged:
  Reporting Table 24-E excludes dash attributes, so generated reports keep
  turning dashes into shapes. The deck list adds dash and line-end attributes and
  `font-style`, zero-length marker lines and fixed-angle markers. Shadows are
  switched off in the deck profile, so both lists still refuse every filter, clip
  and mask, and neither allows an address.
- Where: spec (SU-1 defines the deck list), slide kit, renderer, tests.
- Why: the live view and the PDF use the same converted SVG, so a refusal shows
  while editing, not at export. Decks leave the release flow (A-2), so their list
  belongs to Report Composition, not to Table 24-E.
- Benefit: one converter and one test corpus for generated reports and decks,
  with the difference stated as data.
- Compatibility: the release list does not change, so generated reports do not
  change.
- If left: exports fail on diagrams that looked fine.
- Done when: the 13 Phase 0 diagrams convert under the deck list, two renders of
  each are byte-identical, and generated goldens are unchanged.

**G-12. A release file is one database value.**

- Fix: store report files as 64 KiB chunks, the form imported artifacts already
  use, written with `COPY` and read by one streaming reader that checks size and
  SHA-256 at the end. A Reporting migration moves existing release files into
  chunks and drops the object-storage branch that nothing writes. Composition's
  file store (Phases 4 and 5) uses the same form from its first migration. The
  render bundle manifest still says `database_inline`, which stays true, so
  release outputs do not change.
- Where: Reporting store, a small reader in `internal/platform`, a migration, the
  recovery catalog, tests.
- Why: a single value can only be read whole. Chunks are already the repository's
  answer for large stored files.
- Benefit: bounded memory for every download, and one storage form instead of
  three.
- Compatibility: the migration rewrites existing release files in place. Backups
  taken before a schema change need not stay restorable (maintainer decision,
  2026-12-06); the Phase 2 report says so.
- If left: large downloads can exhaust the server, and BR-2.6 cannot be met.
- Done when: downloading a 200 MiB file raises server memory by less than 10 MiB,
  and the migration runs up and down on a database with releases.

### 3.5 Review of this plan, 2026-12-16

The plan was checked against the code at `73f1c06b3`. Every count and path in §3.1
held. Four corrections were made, and R-5 and R-6 during Phase 1. Each removes
stored state or a cleanup rule rather than adding one.

| ID | Correction | Reason | Sections changed |
| --- | --- | --- | --- |
| R-1 | Report files are stored in chunks (G-12) | `BR-2.6` could not be met with one value per file | §3.2, §4.2 A-8, §6 Q2, Phase 2 |
| R-2 | An image block stores the evidence record, the crop and the covers. The image is a cache made from them. | An evidence record links one file for life, so "the file was replaced" cannot happen. Storing the crop only inside the copy meant it could not be widened later. A 24-hour sweep of unused copies could lose an image that an offline browser still held. A cache that can always be rebuilt needs no usage table and has no race. | §4.2 A-7, §4.3, §4.5, §4.7, Phase 4 |
| R-3 | An export holds the document it rendered. There are no separate frozen versions. | With preview gone, a version existed only to back an export. Two records for one fact need rules to keep them together. | §4.2 A-9, §5, Q3, Q5, Phases 3 and 5 |
| R-4 | G-8 is closed through Evidence, not snapshots | Decks do not use snapshots (A-3) | §3.4 |
| R-6 | Generated reports take one versioned step in Phase 3 instead of staying byte-identical. The redaction profile loses `allow_authored_presentation_text`, and the release inputs lose `preview_attempt_id`, `presentation_texts[]`, `layout_mode`, `composition_layout` and the slide member `speaker_notes`. The built-in profiles and affected schemas get new versions, and stored releases keep the bytes they recorded. | Each member exists only for compositions. Kept with fixed values, they would sit in every generated report from now on, meaning nothing. Removing them changes the profile digest and every manifest that carries it, so generated-report goldens change once. Every changed byte must be explained by the named members and versions. | Phases 3 and 5, SU-2, SU-7 |
| R-5 | Images have no route and no stored copy. The builder shows an image through Evidence's preview handle and applies the crop and covers to the pixels before showing them. The export Job makes the PDF's pixels from the file. | Core 01 REQ-01-452 requires preview generation to run in background Jobs, so a route that makes images while the browser waits broke an adopted rule. An Evidence preview handle is reusable for 5 minutes, so the builder needs nothing new. This drops two routes, an image table, a cache, a 30-day cleanup rule and one migration. | §4.1, §4.2 A-7 and A-8, §4.3, §4.5, §4.8, §4.9, Q2, SU-8, SU-9, Phases 4, 5, 8 and 9, §11.3 |

## 4. Target design

### 4.1 In one paragraph

A deck is a document the analyst owns. It holds slides, and each slide holds text,
Mermaid diagrams and images. The builder edits that document and shows it live in
the browser. When the analyst exports, the server freezes the document and one
sandboxed render job makes the PDF. Nothing in that path needs a snapshot, a
template or a redaction profile. Generated reports and their approval flow keep
working separately.

```text
 Incident records ──(copy text, remember the record)──┐
 Evidence files ───(preview; export covers a copy)──┐ │
                                                    v v
   Browser builder <── live view ──  Deck document (draft, autosaved)
                                          │ export
                                          v
                                    Export (document + PDF) <── sandbox: Slidev + Mermaid
```

### 4.2 Architecture decisions

| ID | Decision | Reason |
| --- | --- | --- |
| A-1 | Replace the composition document. Keep the module, its routes' base path and its lifecycle code. | No screen uses the old document, so nobody loses work. Adding slides beside eleven template edits would leave two models to maintain. |
| A-2 | Decks leave the release flow. Reporting stops importing Composition. | A deck is internal and needs no approval, redaction or recipient rules. This removes ten files, and the composition branches in the other files that import Composition. |
| A-3 | The builder works on the live incident. Inserted text is copied into the deck. | The deck then holds everything needed to render it, and cannot change behind the analyst's back. |
| A-4 | A new shared package, `packages/slide-kit`, draws a slide. The browser and the renderer both use it. | One set of layout rules, one text format and one Mermaid profile. Without it, the live view and the PDF drift apart. |
| A-5 | The Mermaid text is the only stored form of a diagram. The visual editor reads and writes that text. | Two stored forms would disagree sooner or later. |
| A-6 | Boxes moved by hand are stored as positions beside the text. Mermaid draws them through a layout plug-in. | Proven in §3.3. It replaces Cartulary's own SVG drawing code for hand-placed diagrams in decks. |
| A-7 | An image block names an evidence record, a crop and covered areas. The builder shows the file through Evidence's preview and applies the crop and covers to the pixels before showing them. The export Job makes the PDF's pixels from the file through an Evidence reader port. No image is stored. | The original never changes, a covered area is not hidden inside the PDF, a crop can be widened later, nothing needs cleaning up, and preview work stays in a background Job as Core 01 REQ-01-452 requires (R-2, R-5). |
| A-8 | Exported PDFs are stored in the database in 64 KiB chunks, like imported artifacts. | Saving, deleting and backup stay in one transaction, with no stray files, and every read streams (R-1). Limits in §4.8 keep sizes reasonable. |
| A-9 | An export stores the exact document it rendered, and its PDF. There is no separate freeze, version, validate or preview step. | The live view replaces preview, the export reports any problem with its slide number, and one record holds what was presented (R-3). |
| A-10 | Every member of the deck document is defined and rendered from the start, including reveal steps and image highlights. Later phases add only the controls. Exception found 2026-12-17: dimming (BR-8.4) has no member; SU-23 adds one. | A deck made in Phase 6 never needs converting. |
| A-11 | The renderer receives the deck document itself, not Slidev Markdown written by Go. | Slide drawing then lives in one language and one package. |

### 4.3 Deck document

Schema identifier: `cartulary.report_composition.v2`. The stored document has no
name in it; the deck's name belongs to the resource, so renaming does not create
new content.

```json
{
  "schema_id": "cartulary.report_composition.v2",
  "slides": [
    {
      "slide_id": "s_7f3a",
      "title": "One laptop held the key",
      "rows": [
        { "height": 1, "columns": [
          { "width": 7, "blocks": [ { "kind": "diagram" } ] },
          { "width": 5, "blocks": [ { "kind": "image" }, { "kind": "image" } ] }
        ] },
        { "columns": [ { "width": 12, "blocks": [ { "kind": "text" } ] } ] }
      ],
      "notes": "Pause here for questions."
    }
  ]
}
```

| Object | Member | Meaning |
| --- | --- | --- |
| Slide | `slide_id` | Stable for the life of the slide. Reordering does not change it. |
| Slide | `title` | Free text. May be empty. |
| Slide | `rows` | One to three rows, top to bottom |
| Slide | `notes` | Speaker notes. Never in the PDF's slides. |
| Row | `height` | Share of the slide's height, or automatic |
| Row | `columns` | One to four columns. Widths are whole numbers that add up to 12. |
| Any block | `block_id`, `kind` | `text`, `diagram` or `image` |
| Any block | `height` | Share of the column's height, or automatic |
| Any block | `step` | 0 shows at once. A higher number appears on that click. |
| Any block | `sources` | Where inserted content came from (§4.7). May be empty. |
| Text | `markdown`, `size` | Small, normal or large |
| Diagram | `mermaid` | The diagram text |
| Diagram | `positions` | Centre point per box that was moved by hand. Empty means Mermaid arranges everything. |
| Diagram | `reveals` | Which boxes and arrows appear on which step |
| Diagram | `marks` | Labels drawn over the drawing, in the drawing's own units, each with a step |
| Image | `evidence_record_id` | The evidence record whose file is shown |
| Image | `crop`, `covers` | Optional crop, and areas to cover, in the original's pixels. The builder and the export apply both to the pixels (A-7). |
| Image | `badge` | Optional short label beside the image, such as a step number, with a color |
| Image | `alt`, `caption` | Optional words |
| Image | `marks` | Boxes, arrows and labels drawn over the image, in the original's pixels, each with a step |

Text uses a small part of Markdown: paragraphs, bold, italic, inline code, code
blocks, bulleted lists, numbered lists and line breaks. HTML is shown as plain
characters. Web addresses are shown as text, not links, so that nobody clicks a
malicious address during a presentation.

Three inline items come from the design samples. Each takes a color name from
the theme, such as `red`, `blue`, `navy`, `grey` or `dashed`; colors carry no
meaning of their own.

- `:badge[3]{.red}` is a badge: round for one or two characters, a tag
  otherwise. A list item that starts with one hangs it in the margin.
- `:swatch[Compromised]{.red}` is a color sample with words, for a key.
- A line made only of `:seg[3 Nov]{.red}` items is a strip, such as a row of
  dates.

Steps only add. To replace one picture with another, copy the slide.

### 4.4 Diagrams

- Allowed types at first release: flowchart, sequence, Gantt, timeline and state.
  Adding a type means adding it to the list with a test diagram.
- Within a type, everything the pinned Mermaid draws is allowed except the
  constructs in §4.9.
- One Mermaid profile serves the browser and the PDF. It starts from the design
  samples' values (23 px text, curved flowchart arrows, wider spacing), uses
  Liberation Sans, sets `handDrawnSeed` and deterministic IDs, and switches off
  the shadow filters (§3.3).
- The drawing is converted to plain SVG by the `materializePassiveSVG` step with
  the deck allow-list (G-11). Both the live view and the PDF show that SVG.
- The builder draws diagrams in a sandboxed frame whose page may make no network
  request. Mermaid fetches `img:` addresses while drawing, before its output can
  be checked (§3.3). The text check of §4.9 gives the analyst a reason; the frame
  makes sure a missed case still loads nothing.
- Diagrams are scaled to fit their block. When the smallest text falls below
  10 px on the 1280 px slide, the builder says so and offers to split the slide.
  It never blocks. The full-map sample is 11.3 px and reads well; the drawings
  that do not are 4 to 6 px (§3.3).
- Text that does not parse keeps the last good drawing on screen and shows the
  error with its line. The deck still saves.
- The visual editor handles flowcharts. A diagram it cannot show fully stays
  editable as text, and the editor says why. It never rewrites text it did not
  understand.

### 4.5 Routes

All are under `/api/v1/incidents/{incident_id}`. Roles come from current incident
membership. Deployment administrators get no extra access.

| Route | Use | Lowest role |
| --- | --- | --- |
| `GET /report-compositions` | List decks by name and last change | viewer |
| `POST /report-compositions` | Create a deck, empty or with a document | editor |
| `GET /report-compositions/{id}` | Read a deck | viewer |
| `PATCH /report-compositions/{id}` | Save the name, the document or both | editor |
| `DELETE /report-compositions/{id}` | Retire a deck | editor |
| `POST /report-compositions/{id}/exports` | Freeze and render a PDF | editor |
| `GET /report-compositions/{id}/exports` | List exports | viewer |
| `GET /report-compositions/{id}/exports/{export_id}` | Read an export | viewer |
| `GET /report-compositions/{id}/exports/{export_id}/content` | Download a PDF | viewer |
| `DELETE /report-compositions/{id}/exports/{export_id}` | Delete an export | editor |
Removed: the `versions`, `validate` and `preview` routes. Images have no route of
their own: the builder uses Evidence's preview handles (R-5).

Generated reports gain two routes (G-1): `GET /api/v1/incidents/{incident_id}/releases`
and `GET /api/v1/releases/{release_id}/content`.

### 4.6 Saving and working together

- The builder saves by itself about two seconds after the last change. Only one
  save is in flight at a time.
- Each save names the draft version it started from. If someone else saved first,
  the server refuses with the current version number.
- The builder then merges by slide. When both people changed the same slide, it
  shows both and the analyst picks. Nothing is dropped silently.
- A save whose answer was lost is repeated with the same request ID, so it cannot
  apply twice.
- Undo and redo are local to the browser and cover at least 100 steps.
- Unsaved work survives a lost connection or a reload. It is kept in the tab's
  `sessionStorage`, keyed by account, incident and deck, and cleared on sign-out
  or a change of account (BW-6.2). This line first named a Network Analysis
  recovery pattern; Network Analysis keeps no unsaved work across a reload, so
  there was none to reuse.
- The server announces deck changes with the existing `extension_resource_changed`
  message.

### 4.7 Remembering where content came from

A `sources` entry holds the record ID, the field, a SHA-256 of the copied text and,
for a diagram, the box or arrow it belongs to. An image block needs none, because
it already names its evidence record.

It is a convenience. The server checks only that the entry is well formed. Nothing
on a slide or in the PDF shows it, and nothing depends on it. If the record changes
later, the builder offers `Update` or `Keep mine`.

### 4.8 Limits

These stop one deck from exhausting the server. They are proposals until SU-1 is
adopted. Where Reporting Table 25-A already has a limit, the number is the same.

| What | Limit |
| --- | --- |
| Slides in a deck | 120 |
| Blocks on a slide | 30 |
| Steps on a slide | 20 |
| Text block | 5,000 characters |
| Speaker notes on a slide | 10,000 characters |
| Mermaid text in a diagram | 64 KiB |
| Boxes and arrows in a diagram | As Reporting Table 16-A: 80 boxes and 160 arrows in a flowchart; 24 participants and 160 messages in a sequence |
| Whole document | 4 MiB |
| Source image | 40 million pixels, and Evidence's own preview size limit |
| An exported image after crop and covers | 10 MiB |
| Images in one export | 250, and 100 MiB together |
| Exports running per incident | 4 |
| Finished exports kept per deck | The newest 20 (Q5) |

### 4.9 The only fixed rules

| Rule | Who it protects |
| --- | --- |
| Slides cannot run scripts or load anything from a network. Mermaid `click`, `href` and `call`, configuration blocks and front matter, and remote images or icons are refused in diagrams. HTML and Vue are shown as plain characters, in text and in diagram labels. | Everyone who opens the deck |
| An image is shown only while Evidence would preview its file. A quarantined file cannot be put on a slide, and an image already on one is withheld until quarantine ends. | The viewer, and the incident |
| The original evidence file never changes. Covers are applied to the pixels: in the builder before an image is shown, and in the export before it is stored. | The evidence, and the people in it |
| An image can only come from the same incident. | Other incidents |
| A deck is internal. Sharing outside the organization needs its own design. | Affected parties |

## 5. What is kept, replaced and removed

### 5.1 Kept

- The `reportcomposition` module, its base route path and its place under Snapshot
  and Reporting.
- Draft versions, request replay, the single mutation runner, list paging,
  stored bytes with a digest, retirement, and the running-job limit. This work was
  hardened in RC-R1 to RC-R5 and stays valid.
- The render sandbox, the installed renderer, and the common job system.
- Snapshots, templates, redaction, releases and approvals, for generated reports.

### 5.2 Removed, and what replaces it

| Removed | Replaced by |
| --- | --- |
| The eleven edit operations and their anchors | The analyst edits slides directly |
| Diagram declarations, selection rules and manual routes | Mermaid text and box positions |
| Placeholders that swapped names for tokens in typed text | Nothing. Decks are internal. |
| The composition fields on a release, and the binding table | Nothing. Decks are exported, not released. |
| `versions`, `validate` and `preview` routes, and preview storage | Live view and exports |
| `allow_authored_presentation_text` in redaction profiles | Nothing. It only governed composition text in external releases. |
| Job kind `snapshot_reporting.composition_preview_v4` | `snapshot_reporting.composition_export_v1` |
| Reporting's ten composition-only files | `packages/slide-kit` and the export job |
| Frozen composition versions and their table | Each export holds the document it rendered (R-3) |
| The object-storage branch of report files, which nothing writes | Chunked storage in the database (R-1) |

Three abilities disappear, though no screen offers them today:

- placing a saved network graph in a composition (Q7);
- sending a composition through external release approval;
- rendering a composition with names masked.

### 5.3 Other places that must follow

| Place | Change |
| --- | --- |
| `contracts/extensions/` | `snapshot_reporting` contract major 2 (Phase 2, the release list) and 3 (Phase 3, SU-8), and the job kinds in Phases 3 to 5. The workspace entry comes with its screen in Phase 6, so that no earlier build offers an empty workspace. |
| `contracts/openapi-source/owners/module.reportcomposition`, `module.reporting` | New and removed operations, recorded in the unreleased 2.0.0 change set |
| `contracts/recovery/` and `recoveryassembly/state_catalog.go` | New and removed tables |
| `contracts/otel/cartulary_signal_registry.v2.json` | Job kinds |
| `contracts/security/threat-model.v1.json` | The removed `validate` route, and the new threats in §11.3 |
| `contracts/reporting/render-failure-record.v1.schema.json` | Composition failure codes |
| `contracts/verification/` and `tools/test_families/` | Test rows for both modules and the new packages |
| Tests that build a composition | `ir_reporting_lifecycle_test.go`, `reporting_frozen_restart_integration_test.go`, `portableInvestigation.ts` and the two conformance tests in `internal/app/serverprocess` |

## 6. Open decisions

Q1 and Q2 are answered. Q3 to Q13 were settled by their recommendation at the
phase that needed them, as the last column records. Q14 was settled by SU-26 (follow-on G-8).

| ID | Question | Recommendation | Needed by |
| --- | --- | --- | --- |
| Q1 | May the deck document replace the composition document, and may decks leave the release flow (A-1, A-2)? | **Answered 2026-12-16: yes** (S-12). | Phase 1 |
| Q2 | May three migrations run (§9)? 00053 (Phase 2) moves release files into chunks. 00054 (Phase 3) deletes existing compositions, their versions and their stored previews, and drops the composition fields from releases. 00055 (Phase 5) adds Composition's file store and exports. Numbers follow landing order. | **Answered 2026-12-16: yes, all three** (00053, 00054, 00055). | Phase 2 |
| Q3 | Should an exported PDF record an incident snapshot? | No. The export records the document it rendered, its SHA-256 and the export time. A snapshot would describe the incident, not the deck. | Phase 1. Settled: no snapshot. |
| Q4 | Who may download a PDF? | Anyone who may read the deck or the release. | Phase 1. Settled. AC-689 lets reviewers, as well as editors, export and delete exports; F-01 brought the code in line. |
| Q5 | How long are exports kept? | The newest 20 per deck, each with the document it rendered. | Phase 1. Settled: newest 20 per deck. |
| Q6 | How many visual themes? | One light theme first. The app's dark colors project poorly. | Phase 1. Settled: one light theme. |
| Q7 | Should a saved network graph be insertable? | Not in this build. Consider it after Phase 7, as Mermaid text the analyst can edit. | Phase 7. Settled: not in this build. |
| Q8 | Is a second window with speaker notes needed for presenting? | Not in this build. Notes are in the editor. | Phase 8. Settled: not in this build. |
| Q9 | Which image types? Evidence also treats WebP, BMP and TIFF as images, but Go's standard library cannot read them. | PNG, JPEG and GIF first. Add `golang.org/x/image` for WebP if analysts have WebP screenshots. | Phase 4. Settled: PNG, JPEG and GIF. |
| Q10 | Should making an image write an evidence custody event? | No. Opening or downloading a file writes none today, and an image is a derived view of a file the reader may already open. | Phase 4. Settled: no custody event. |
| Q11 | Are decks part of incident bundles? | No. Compositions are not exported today. | Phase 1. Settled: not in bundles. |
| Q12 | What is an acceptable export time? | In the installed sandbox, median of five: 25 slides within 30 seconds, and 60 slides within 60 seconds. Phase 0 measured 3.8 and 4.6 seconds outside the sandbox (§3.3); the margin covers the sandbox, slower hosts and image decoding. | Phase 5. Settled: Phase 5 measured, in the installed sandbox, median of five, 4.2 s for 25 slides and 5.7 s for 60. |
| Q13 | On the deck path, Slidev only hosts the pages; the slide kit draws everything (§3.3). Keep Slidev there? | Yes. Generated reports already print through Slidev, so decks add no second print path, and S-5 and S-8 stand. The deck document does not depend on Slidev, so this can change later without converting any deck. | Phase 5. Settled: Slidev stays the print host. |
| Q14 | Should an export bound a source image by its decoded size, and should an incident's kept exports have a byte cap (F-30)? | Decided 2026-12-18: SU-26 adopted ("Yes, adopt SU-26, including the one-export-per-process change, and then build it"). A 16-bit image is bounded at 20 million pixels (160 MiB decoded), the export worker runs one attempt per process, and a new export is refused while an incident's stored PDFs hold 5 GiB. | Phase 9 |

## 7. Specification units

Phase 1 drafts the exact text of each unit. The maintainer adopts units one by one
or together. Each adoption gets a paragraph and a row in
[Appendix J](../spec/J_adoption_records.md).

| ID | Document | Change | Needed by phase |
| --- | --- | --- | --- |
| SU-1 | [Report Composition](../report-composition-nlspec.md) 2.0.0 | Rewrite around the deck document. Keep the lifecycle, replay, paging and role rules. Rewrite REQ-RC-012 to 015. Remove §§8 to 11 and REQ-RC-077 to 083a. In Table 3-A, remove the ban on case facts and the template rows; keep the rule that a deck never changes workbook records. Add §4.3 to §4.9 of this tracker, including the deck SVG list (G-11). | 3 |
| SU-2 | [Reporting](../reporting-subsystem-nlspec.md) 2.0.0 | Remove composition input. The document mentions compositions on 174 lines, under 61 requirements. Keep generated reports. Narrow REQ-RPT-062e, 081, 084 and 085 to generated reports. | 3 |
| SU-3 | Reporting, [Core 01](../spec/01_architecture_storage_and_view_contracts.md) §17.3 and Core 03 | Add the release list and the release file route. It also lifts the ban on download links in REQ-03-287b. This unit stands alone, so Phase 2 can start first. | 2 |
| SU-4 | Core 01 | Route families (near line 1256), workspace mapping (1263), body sizes (4328), release errors (4959 to 4965), REQ-01-476 and its tables, the composition tuple rules, and REQ-01-479a | 3 |
| SU-5 | Core 01 §10.6 | REQ-01-395 covers what the server generates. It does not limit what an analyst writes in a deck. | 3 |
| SU-6 | [Core 03](../spec/03_workbook_interaction_collaboration_and_workflows.md) | §2 and REQ-03-287a: the report builder workspace | 3 |
| SU-7 | [Core 04](../spec/04_security_deployment_and_conformance.md) | REQ-04-046a: remove `allow_authored_presentation_text`. Add the rules of §4.9. Update the release tuple (near line 1141), AC-267, AC-268 and new acceptance criteria. | 3 |
| SU-8 | [Core 00](../spec/00_document_set_status_and_precedence.md) and [Extensions](../extension-subsystem-nlspec.md) | `snapshot_reporting` contract major 2, the deck invalidation stream, workspace `report_builder`, and the OTel and Reference Pack lines that name removed codes or previews | 3 (contract), 6 (workspace) |
| SU-9 | Core 01, Evidence operations | Add `preview_kind` to evidence metadata (G-9), and the rule that lets Evidence hand a checked image file to Report Composition's export Job | 4 |
| SU-10 | [Domain](../domain.md) | Replace the composition vocabulary. Add deck, slide, block, image and export. Remove operation, anchor, declaration, layout and preview. | 3 |
| SU-11 | [Design](../design.md) | §4.1: Cartulary is still not a long-form report editor, but it has a presentation builder. Add a §13 section for the workspace. Update §16.2 and §16.3. | 6 |
| SU-12 | [Design](../design.md), [Report Composition](../report-composition-nlspec.md), [Core 04](../spec/04_security_deployment_and_conformance.md) | Phase 7 only (adopted 2026-12-17): drawing editing on the canvas, the Incident panel with the screenshot picker as its Screenshots view, Escape rows and live-region rows (Design 0.9.0); three builder conformance bullets in REQ-RC-141 (Report Composition 2.2.0); the diagram frame may return box, group and arrow places (REQ-04-046e). Phase 8's tools move to SU-23. | 7 |
| SU-13 | Core 01, Core 03, Core 04, Reporting | Six wording corrections found while applying the other units | 1 (adopted) |
| SU-14 | Core 01, Core 04, Reporting | The content route serves the rendered PDF or SVG, not the manifest's `primary_path`, which is the source; a release rendered without that file answers `no_rendered_file`. Found while building Phase 2. | 2 (adopted) |
| SU-15 | Report Composition, Core 01, Core 04 | Crops, covers and marks use the image's stored pixel grid, with no orientation applied; a crop that keeps no pixel fails as `crop_outside_image`; the release list also returns `invalid_list_query`; the export worker and progress unit are named; Table 9-A names its 17 constructs. Found while building Phases 2, 4 and 5. | 5 (adopted 2026-12-17) |
| SU-16 | Core 04 | A diagram frame can navigate itself, which no browser mechanism prevents: REQ-04-046e admits that one request, forbids the frame's document from navigating, and makes the page discard a frame that loads again without redrawing that text; AC-684 checks it. Found while building BW-6.3. | 6 (adopted 2026-12-17) |
| SU-17 | Testing Harness NLSpec | The vendored font manifest lists the deck's Liberation fonts under a new status, `active_runtime`, declared by the slide kit; the visual renderer profile paragraph names the manifest's new SHA-256. Found while preparing BW-6.8. | 6 (adopted 2026-12-17) |
| SU-18 | Core 04, Core 05 | A criterion for typing in a large deck: REQ-04-157 gains fixture `cartulary.perf.report_deck_60.v1` for the `snapshot_reporting` claim, AC-693 bounds typing acknowledgment in slide 30 at 100 ms p95 over 40 keys, and Core 05 REQ-05-011 lists it. A performance contract, the text editor's two marks and a `release-measure` row keep the Phase 6 typing exit item. Found while closing BW-6.8. | 6 (adopted 2026-12-17) |
| SU-19 | Core 04 | AC-693 gains its REQ-04-158 predicate, `perf.report_builder_typing_ack.v1`, and follows REQ-04-159's sampling (one warm-up, 100 measured operations) instead of SU-18's 40 keys. Found while planning the typing measurement. | 6 (adopted 2026-12-17) |
| SU-20 | Core 04 | REQ-04-046e and AC-684: a navigated diagram frame's every asked text is refused for the builder session and any drawing of one is withdrawn, because the page cannot tell which text started the navigation. Found by the BW-6.8 stress run. | 6 (adopted 2026-12-17) |
| SU-21 | Design | §13.2: the open-deck paragraph for a slide-centric layout (ribbon row in the header band, a slide list of thumbnails offering its actions in its context menu or the ribbon, a canvas taking the remaining space, compact notes) and menu controls in the drag keyboard-path paragraph. Answers the review's first comment. | 6 (adopted 2026-12-17) |
| SU-22 | [Core 01](../spec/01_architecture_storage_and_view_contracts.md), [Core 04](../spec/04_security_deployment_and_conformance.md) | Search and read by ID in the workbook query (adopted 2026-12-17): REQ-01-719 generalizes `note.full_text` into a declared `<prefix>.full_text` predicate on Timeline, Hosts, Identities, Evidence, Notes and Findings; REQ-01-720 adds `<prefix>.record_id` taking 1 to 100 IDs; AC-694 and AC-695. Found by BW-7.5: only Notes can search today, and no schema filters by ID. | 7 |
| SU-23 | [Design](../design.md), [Report Composition](../report-composition-nlspec.md) | Phase 8's tools: drafted maps from recorded links only (lines without arrowheads, since events record no direction), steps for blocks, marks, boxes and arrows, `Copy slide and dim the rest` with the new `dimmed` and `dimmed_boxes` members, change offers with `Update` and `Keep mine` (no new member: `Keep mine` stores the current digest), image marks and covers on the canvas, and `file_sha256`, which ties an image block to the file its covers were set on. 200 sources per block. Pre-release cutover with migration 00056. Drafted and adopted 2026-12-18 with migration 00056; applied to Design 0.10.0 and Report Composition 2.3.0 and recorded in Appendix J. | 8 (adopted 2026-12-18) |
| SU-24 | [Report Composition](../report-composition-nlspec.md), [Design](../design.md) | REQ-RC-106 offers `Update` only where the record's text now has a place in the block (never a drafted map's numbered line or key, nor a deleted record), to editors only, for entries held when the deck opened and records whose read succeeded; the text block's entries become the new copy's. Report Composition 2.3.1, Design 0.10.1; wording only. Found while building BW-8.3. | 8 (adopted 2026-12-18) |
| SU-25 | [Core 01](../spec/01_architecture_storage_and_view_contracts.md), [Core 04](../spec/04_security_deployment_and_conformance.md), [Report Composition](../report-composition-nlspec.md), [Design](../design.md) | Phase 9 review corrections C1 to C16: F-04, F-09, F-19 and F-23 to F-29. | 9 (adopted 2026-12-18) |
| SU-26 | [Report Composition](../report-composition-nlspec.md), [Extensions](../extension-subsystem-nlspec.md) | Export memory and storage bounds (Q14, F-30): a 16-bit source image at most 20 million pixels; one export attempt per process; a new export refused while an incident's stored exports hold 5 GiB of PDF, with new code `composition_export_storage_exceeded`. | 9 (adopted 2026-12-18) |
| SU-27 | [Report Composition](../report-composition-nlspec.md) | Progressive JPEG bound (F-39): a progressive JPEG source image at most 30 million samples; a JPEG read by its marker segments. Report Composition 2.5.0 | 9 (adopted 2026-12-18) |

The word "deck" is used in the product and in this tracker. "Report composition"
stays the technical name, because renaming the module, routes and tables would
change many files and no behavior.

## 8. Workstreams

| Workstream | Phases | Owns |
| --- | --- | --- |
| W1 Specification | 0, 1, 9 | Units SU-1 to SU-11, Appendix J |
| W2 Backend | 2, 3, 4, 5 | Routes, storage, migrations, jobs |
| W3 Rendering | 0, 5, 8 | `packages/slide-kit`, `packages/report-renderer`, sandbox |
| W4 Builder | 2, 6, 7, 8 | `apps/web/src/reportBuilder/`, the reporting drawer |
| W5 Security | 1, 4, 5, 9 | §4.9, threat model, hostile-input tests |
| W6 Tests and release | All | Test rows, goldens, recovery, final validation |

```text
Phase 0 ──> Phase 1 ──> Phase 3 ──> Phase 4 ──┐
   proofs    specs    │  deck model  images     ├──> Phase 6 ──> Phase 7 ──> Phase 8 ──> Phase 9
                      │                         │     builder     drawing     extras     handoff
                      ├──> Phase 5 ─────────────┘
                      │     slide kit first, then export (needs Phases 3 and 4)
                      └──> Phase 2  open PDFs (needs only SU-3 and Q2 for 00053)
```

Analysts gain something at three points: after Phase 2 they can open generated
reports, after Phase 6 they can build real decks, and after Phase 7 drawing is
easy.

## 9. Phases

Each phase lists its scope, requirements, work, deliverables, dependencies, risks,
checks and exit criteria. "Exit" items are all measurable. A phase is done when
every exit item is met and recorded in §12.

### Phase 0: Proofs

**Scope.** Answer the technical questions that could change the design. Throwaway
code in a scratch folder only. No product file changes.

**Requirements**

| ID | Requirement |
| --- | --- |
| BR-0.1 | Show that the browser and the PDF can draw the same slide the same way |
| BR-0.2 | Find which normal Mermaid drawings the safe-SVG step refuses (G-11), and the smallest change that accepts them |
| BR-0.3 | Show hand-placed boxes passing through the safe-SVG step, with groups and dashed arrows |
| BR-0.4 | Measure export time for decks of 5, 25 and 60 slides. Corrected in Phase 0: measured outside the sandbox, because the installed renderer cannot take a deck before Phase 5. The sandbox time is a Phase 5 exit item. |
| BR-0.5 | Show reveal steps in the live view and as separate PDF pages |

**Work**

| ID | Item |
| --- | --- |
| BW-0.1 | Write six test slides: full map, key step with screenshot, before and after, overlap (Gantt), sequence with loops and notes, text only. Use an invented incident with branches, failures and a return. |
| BW-0.2 | Draw them twice from one shared stylesheet: in a plain browser page and through Slidev. Compare block positions and line breaks. Use Liberation Sans, the renderer's font, in both. |
| BW-0.3 | Run all five diagram types through `materializePassiveSVG`. List every refusal with its cause. |
| BW-0.4 | Turn the hand-placement probe into the same pipeline |
| BW-0.5 | Time the exports. Record the median and the slowest of five runs. |

**Deliverables.** A results table added to §3.3, and Q12 answered.

**Depends on.** Nothing. **Risks.** K-1, K-2, K-3.

**Validation.** The measurements themselves. `make lint-markdown` for this file.

**Exit**

- Every block in the six slides differs by at most 1 px between browser and PDF,
  and every text block breaks into the same lines.
- Every refusal from BW-0.3 is listed, and each has a fix or is excluded by name.
- Two renders of each diagram are byte-identical.
- Export times are recorded.

If the 1 px target cannot be met, stop and record the cause before Phase 1. The
fallback is to draw the live view with a fast one-slide render in the sandbox,
which keeps parity but costs speed.

### Phase 1: Specification cleanup

**Scope.** Units SU-1 to SU-11. Documentation only.

**Requirements**

| ID | Requirement |
| --- | --- |
| BR-1.1 | Every rule that blocks S-1 to S-10 is changed or removed at its owner. None is worked around in code. |
| BR-1.2 | The rewritten Report Composition document contains no rule about what a deck must say, cite or contain |
| BR-1.3 | The deck document of §4.3 is fully specified: types, limits, defaults and refusals, including rows, reveal steps, badges, marks on diagrams and images, and the inline items (A-10) |
| BR-1.4 | Each removed requirement has no remaining citation anywhere in the corpus |
| BR-1.5 | Security rules in the specifications are exactly those in §4.9 |

**Work**

| ID | Item |
| --- | --- |
| BW-1.1 | Settle Q3, Q4, Q5, Q6 and Q11. Use the recommendations unless the maintainer has said otherwise. |
| BW-1.2 | Draft SU-3 first. It is small and lets Phase 2 start. |
| BW-1.3 | Draft SU-1 as a full replacement, then SU-2, SU-4 to SU-9 |
| BW-1.4 | Draft SU-10 and SU-11 |
| BW-1.5 | Search all specifications for each removed identifier and table number |
| BW-1.6 | Present the units for adoption. Record each adoption in Appendix J. |

Drafts go in `docs/handoffs/report-builder-spec-drafts.md`. Adopted documents
change only after adoption.

**Deliverables.** The drafts file, the adopted documents and the Appendix J
records.

**Depends on.** Phase 0, except SU-3. **Risks.** K-4, K-5.

**Validation.** `make lint-markdown`. No product checks, because no product file
changes.

**Exit**

- Each unit is recorded as adopted or declined.
- A search for every removed requirement ID finds only Appendix J and history.
- A reader can write a valid deck document from SU-1 alone. Test this by writing
  the six Phase 0 slides as documents using only the adopted text.

### Phase 2: Open generated reports

**Scope.** Closes G-1 for today's generated reports. Independent of decks.

**Requirements**

| ID | Requirement |
| --- | --- |
| BR-2.1 | `GET /api/v1/releases/{release_id}/content` returns the release's main file: the PDF, or the SVG for a Mermaid release |
| BR-2.2 | An incident's releases can be listed, newest first, in pages |
| BR-2.3 | The file is sent as an attachment with its recorded type and size, `nosniff` and `no-store`. Its SHA-256 is checked against the record. |
| BR-2.4 | Anyone who may read the release may download it. Others get the same answer as for a release that does not exist. |
| BR-2.5 | A failed release answers with a clear "no file" error |
| BR-2.6 | The file is read in pieces. The server never holds a whole PDF in memory for a download. |
| BR-2.8 | Release files are stored as 64 KiB chunks. Existing files are moved by migration, and the unused object-storage branch is dropped (G-12). Generated release outputs, manifests included, do not change. |
| BR-2.7 | The reporting drawer lists reports and offers `Open` and `Download`. `Open` shows the file from browser memory. |

**Work**

| ID | Item |
| --- | --- |
| BW-2.1 | Add both operations to `contracts/openapi-source/owners/module.reporting`, the change set and `make generate` |
| BW-2.2 | Write the routes in Reporting. Move the streaming code in `retained_artifact_routes.go` into a helper that both use. Phase 5 uses it too. |
| BW-2.5 | A small chunk reader and writer in `internal/platform`: write with `COPY`, read one chunk at a time, check size and SHA-256 at the end. Each module keeps its own tables and SQL. |
| BW-2.6 | Migration 00053: release file chunks, with existing rows moved and `storage_kind`, `object_ref` and `inline_bytes` dropped. Move release writing, portable export and recovery onto chunks. Register the migration in `owner-allocation.mjs`. |
| BW-2.3 | Add the list and buttons to `ReportingPanel.tsx` |
| BW-2.4 | Tests: each role, another incident, failed release, closed incident, changed bytes, large file |

**Deliverables.** Two routes, chunked release storage, migration 00053 and an
updated drawer.

**Depends on.** SU-3 adopted, and Q2 for 00053. **Risks.** K-6, K-7, K-9.

**Validation.** §11.1 rows for Contract, Go module, Migration, Recovery and Web.
One browser test opens a PDF.

**Exit**

- A browser test creates a report, opens it, and the downloaded bytes match the
  recorded SHA-256.
- Role and cross-incident tests pass, and fail when the check is removed.
- Downloading a 200 MiB file raises server memory by less than 10 MiB.
- Migration 00053 runs up and down on a database with releases, and every
  release file reads back with its recorded SHA-256.
- Generated release outputs are byte-identical before and after.

### Phase 3: Deck resource, and retiring the old model

**Scope.** Replace the composition document in the backend, and remove everything
in §5.2. No screen yet.

**Requirements**

| ID | Requirement |
| --- | --- |
| BR-3.1 | A deck has a name, a draft document and a draft version. Names need not be unique. |
| BR-3.2 | The server accepts exactly the document in §4.3. It reports the first problem, with its member path in `field` (Report Composition REQ-RC-170, Table 15-B); the builder checks the document before saving. |
| BR-3.3 | The server does not check Mermaid syntax when saving, so half-finished diagrams can be saved. It checks size only. |
| BR-3.4 | Save, create and retire follow the existing replay and conflict rules |
| BR-3.5 | A save conflict returns the current draft version |
| BR-3.6 | A deck can be created from a full document, which is how the builder copies a deck or starts from a starter |
| BR-3.7 | Reporting imports nothing from Composition, and Composition imports nothing from Reporting. A boundary rule enforces both. Today Composition uses six Reporting packages, among them its JSON encoder. |
| BR-3.8 | A release carries no composition fields, in its request, resource, stored row or digest |
| BR-3.9 | Deck changes are announced with `extension_resource_changed` |
| BR-3.10 | No alias, old schema reader or compatibility route remains |

**Work**

| ID | Item |
| --- | --- |
| BW-3.1 | Run the Reporting and Composition owner slices as a baseline |
| BW-3.2 | Detach first: remove composition input from Reporting's release, redaction, deck, diagram, Slidev and recovery code, with its tests. Take the R-6 step: new built-in profile versions and schema versions, and the goldens regenerated once. |
| BW-3.3 | Delete Reporting's ten composition-only files, the preview job kind and its failure codes |
| BW-3.4 | Replace `document*.go`, `views.go` and the validation files in Composition. Delete `release_tuple_facade.go`, `render_source.go` and the preview files. Encode deck documents with `internal/platform/canonicaljson`, and keep the deck's limits in Composition. |
| BW-3.5 | Migration 00054 (Q2): delete composition, version, preview and preview-reveal rows and the retained preview jobs; drop the version, preview and binding tables; drop the composition columns on `reporting_releases`; drop the template and snapshot columns on `report_compositions`; add `title`. Register it in `owner-allocation.mjs`. |
| BW-3.6 | Update contracts: OpenAPI, extensions (contract major 2), recovery catalog, telemetry registry, failure record and threat model (§5.3) |
| BW-3.7 | Update the tests that build compositions (§5.3). The incident fixture and the Network Flow restart test keep their release part and lose their composition part. |
| BW-3.8 | Add the boundary rule to `tools/backend_module_boundaries.json` |

BW-3.2 comes before BW-3.4. The tree then builds after every item.

**Deliverables.** The new deck routes, migration 00054, and a smaller Reporting
module.

**Depends on.** Phase 1, and Q2 for BW-3.5. **Risks.** K-5, K-6, K-7.

**Validation.** §11.1 rows for Contract, Go module, Migration, Recovery and
Boundary. Because this phase removes shared code, finish with one `make check`.

**Exit**

- Generated reports differ from before BW-3.2 and BW-3.3, for the existing
  internal, review and external fixtures, only in the members and versions R-6
  names. Every changed golden byte is explained by them. Stored releases still
  open and download unchanged.
- `git grep` finds no import between the two modules, and none of the names in
  §5.2 outside migrations, history and release records.
- Migration 00054 runs up and down once on a database with old compositions, and
  the server starts afterwards.
- The six Phase 0 documents save and read back unchanged.
- Each limit in §4.8 is refused at one over and accepted at the limit.

### Phase 4: Screenshots from evidence

**Scope.** The Evidence reader port and the image functions the export Job calls
(A-7, R-5). Backend, tested directly. The builder shows images in Phase 6.

**Requirements**

| ID | Requirement |
| --- | --- |
| BR-4.1 | Evidence owns reading its file. The port applies the same availability checks as a preview, and compares the bytes with the recorded SHA-256. |
| BR-4.2 | The image's dimensions are read first; more than 40 million pixels is refused before decoding |
| BR-4.3 | The result is always a new PNG made from decoded pixels. Metadata in the original, such as location or author, is not carried over. |
| BR-4.4 | Crop and covers change pixels. Covered pixels are opaque black. |
| BR-4.5 | The same file, crop and covers always give the same bytes |
| BR-4.6 | A file Evidence would not preview as an image, for example during quarantine, and a record of another incident are refused with a reason. A file works again when quarantine ends. |
| BR-4.7 | Saving a deck checks only the shape of its image blocks. The export checks the evidence when it reads it. |
| BR-4.8 | Nothing is stored: no image table and no cache |
| BR-4.9 | The evidence metadata route reports `preview_kind` |
| BR-4.10 | Reading a file for an export writes no custody event (Q10) |

**Work**

| ID | Item |
| --- | --- |
| BW-4.1 | Evidence: a reader port that returns a checked file, and `preview_kind` in metadata |
| BW-4.2 | Composition: decode, crop, cover and encode, with the limits checked first |
| BW-4.3 | Hostile-file tests (§11.3) |

**Deliverables.** The Evidence port, `preview_kind` in metadata, and the image
functions. No route and no migration.

**Depends on.** Phase 3, SU-9, Q9 and Q10. **Risks.** K-8, K-10.

**Validation.** §11.1 rows for Contract (metadata) and Go module
(`module.evidence` and `module.reportcomposition`), and §11.3.

**Exit**

- A PNG, a JPEG and a GIF each round-trip, and the original's bytes and SHA-256
  are unchanged.
- No covered pixel's original value can be found in the encoded image.
- A file that claims 100,000 by 100,000 pixels is refused with less than 10 MiB of
  extra memory.
- The port refuses a quarantined file, and accepts it again when quarantine is
  cleared.
- Two runs on the same file, crop and covers give the same bytes.
- A record of another incident is refused as not found.

### Phase 5: Slide kit and PDF export

**Scope.** One shared package that draws slides, and the export job.

**Requirements**

| ID | Requirement |
| --- | --- |
| BR-5.1 | `packages/slide-kit` holds the slide stylesheet, text format, Mermaid profile, diagram checks, hand-placement layout and SVG conversion. It has no React, Slidev or network code. |
| BR-5.2 | The renderer uses the slide kit for decks. Generated reports keep their current profile and output. |
| BR-5.3 | The sandbox receives the deck document and its images. It checks them again before drawing. |
| BR-5.4 | An export stores the exact document it renders, with its SHA-256. There is no separate frozen version (A-9). |
| BR-5.5 | The export can give one page per slide, or one page per step |
| BR-5.6 | A slide that cannot be drawn fails the export with the slide's number, its title and a plain reason |
| BR-5.7 | The requester's access is checked again before the job reads the deck and before it saves the PDF |
| BR-5.8 | The export shows progress and can be cancelled, like other jobs |
| BR-5.9 | Exports beyond the kept number are removed, oldest first, with their document and PDF |
| BR-5.10 | Speaker notes are not in the PDF |
| BR-5.11 | The PDF has the expected number of pages, no scripts, and no links or addresses that a viewer would open |

**Work**

| ID | Item |
| --- | --- |
| BW-5.1 | Create the package. `pnpm-workspace.yaml` already picks up `packages/*`; add the package to linting, import boundaries, test owners and `build-runtime.mjs`. This can start right after Phase 1. |
| BW-5.2 | Move the Mermaid profile, the SVG conversion and the layout plug-in into it. Give the conversion the release list, unchanged, and the deck list from §3.3 (G-11). |
| BW-5.3 | Write the Slidev side: one host component that gives the kit a shadow root, with the fonts declared on the page. Each reveal step is its own page, drawn by the kit; Slidev's clicks are not used. |
| BW-5.4 | A deck stage request of its own, `cartulary.report_composition_deck_stage_request.v1`, beside Reporting's v5, which stays as it is (§14, 2026-12-17). |
| BW-5.5 | Open the renderer installation once at server start and give it to both modules |
| BW-5.6 | Migration 00055: the export Job's frozen input, the exports, and each PDF in 64 KiB chunks, as in BW-2.5 |
| BW-5.7 | Job kind `snapshot_reporting.composition_export_v1`, its worker and recovery checks |
| BW-5.8 | The five export routes, using the download helper from Phase 2 |

**Deck stage protocol.** The export Job and the installed renderer exchange one
request on standard input and one result on standard output, through
`renderprocess` as Reporting does. Both are closed JSON objects.

| Request member | Rule |
| --- | --- |
| `schema_id` | `cartulary.report_composition_deck_stage_request.v1` |
| `operation` | `deck_pdf` |
| `document` | The frozen document's canonical JSON text, at most 4 MiB |
| `document_sha256` | SHA-256 of `document`'s UTF-8 bytes; the renderer recomputes it |
| `pages` | `slides` or `steps` (Table 11-A) |
| `expected_pages` | Slides in `slides` mode; in `steps` mode the sum over slides of the highest step plus one (REQ-RC-104) |
| `images` | One `{ "block_id", "sha256", "bytes" }` per image block, sorted by `block_id`, where `bytes` is padded base64 of the PNG REQ-RC-124 made; at most 250 and 100 MiB in all |

| Result member | Rule |
| --- | --- |
| `schema_id` | `cartulary.report_composition_deck_stage_result.v1` |
| `operation` | `deck_pdf` |
| `document_sha256`, `images_sha256` | Echo the request; `images_sha256` is SHA-256 over `block_id` length, `block_id`, byte length and bytes of each image in order |
| `outcome` | `rendered` with the file `deck.pdf`, or `refused` with none |
| `page_count`, `pdf_sha256` | With `rendered`; otherwise `null` |
| `refusal` | With `refused`: `{ "reason_code", "slide_id", "block_id", "construct" }`, the reason one of Table 11-B's diagram reasons or `export_too_large`, the others `null` when they do not apply |

The renderer checks the document again before drawing (BR-5.3), refuses with the
first slide and block at fault, and fails as a process error only for faults that
are not the deck's. The Job recomputes the slide number from `slide_id`, checks
the PDF's digest, page count and safety (REQ-RC-133), and requires the same
single loopback network observation as Reporting's renders. `deck.pdf` is an
optional `renderprocess` output, present only with `rendered`.

**Deliverables.** The package, the export job and routes, migration 00055, and a
rebuilt renderer installation.

**Depends on.** Phases 3 and 4 for the job. BW-5.1 to BW-5.3 need only Phase 1.
**Risks.** K-1, K-2, K-3, K-9, K-11.

**Validation.** §11.1 rows for Contract, Go module, Migration, Recovery, Renderer
and Security.

**Exit**

- The six Phase 0 decks export through the installed sandbox, and the PDFs match
  the live drawings within 1 px.
- Generated reports are unchanged: Reporting's stage request stays v5, and its
  Mermaid SVGs and Slidev PDFs are byte-identical to the renderer before the
  slide kit.
- Two exports of one document have the same pages, text and drawing positions.
- The 25-slide deck meets the Q12 target.
- Each refused construct in §4.9 has a test that tries it.
- A broken diagram on slide 7 names slide 7 in the error.

### Phase 6: The first useful builder

**Scope.** The workspace screen. After this phase analysts can make real decks.

**Requirements**

| ID | Requirement |
| --- | --- |
| BR-6.1 | `Report builder` is a workspace in the incident, beside Network Analysis |
| BR-6.2 | Decks can be created, named, opened, copied and retired |
| BR-6.3 | A new deck can start from a starter deck, a single starter slide or nothing. Starters: full map, key step with evidence, before and after, overlap, sequence, text and blank. |
| BR-6.4 | A starter is ordinary content. Nothing in the deck records that it came from one. |
| BR-6.5 | Slides can be added, copied, deleted and reordered |
| BR-6.6 | Rows, columns, widths, heights and the order of blocks can be changed. Blocks can move between columns and rows. |
| BR-6.7 | Text, titles and notes are edited in place |
| BR-6.8 | Diagrams are edited as Mermaid text with the drawing beside it. The drawing updates within 500 ms of a pause in typing. |
| BR-6.9 | The screenshot picker shows the incident's images with small previews, loaded only as they scroll into view. Other evidence is hidden by default. |
| BR-6.10 | An image can be cropped. The builder loads it through an Evidence preview handle and applies the crop and covers to the pixels before showing it. |
| BR-6.11 | Saving, conflicts and recovery follow §4.6, and the save state is always visible |
| BR-6.12 | `Export PDF` shows progress, then `Open` and `Download`. Past exports are listed. |
| BR-6.13 | `Present` shows the deck full screen, with keyboard control |
| BR-6.14 | Every drag action has a keyboard way to do the same thing |
| BR-6.15 | Viewers can open, present and download, but not edit |
| BR-6.16 | The first screen is the deck list or the open deck, not a tour |

**Work**

| ID | Item |
| --- | --- |
| BW-6.0 | Apply the adopted Phase 6 workspace parts (SU-4's REQ-01-544 sentence, SU-6 part B, SU-8 part (b), SU-10 part (b)) and add their Appendix J record |
| BW-6.1 | Register the workspace: the extension contracts, the client support registry, `extensionWorkspaceIdentities.ts`, `WorkbookActiveSurfacePresentation.tsx`, and owner `web.report_builder` in `frontend_source_ownership.json` |
| BW-6.2 | Deck state: document edits, undo, autosave, conflict merge and recovery, without React, so it can be tested alone |
| BW-6.3 | The live slide view from the slide kit, with the renderer's fonts added to the web fonts. Diagrams are drawn in a sandboxed frame that may make no network request (§4.4). `contracts/security/threat-model.v1.json` says `apps/web/src` uses no `srcdoc` or `innerHTML`; the frame and the way converted SVG is inserted keep to that, or the entry changes with them. |
| BW-6.4 | Deck list, slide list, slide canvas and block controls |
| BW-6.5 | Mermaid text editor with error display and the small-text warning |
| BW-6.6 | Screenshot picker and crop tool |
| BW-6.7 | Export and presenting |
| BW-6.8 | Browser tests, accessibility tests and visual goldens |

**Deliverables.** The workspace, and a short analyst guide in
`docs/user_guides/`.

**Depends on.** Phases 3, 4 and 5, and SU-11. **Risks.** K-1, K-9, K-12.

**Validation.** §11.1 rows for Web, Browser and Visual, and the UI review skill.

**Exit**

- A browser test builds a five-slide deck with two diagrams, a cropped screenshot
  and three columns, exports it, and opens the PDF.
- Opening the workbook without the builder downloads no Mermaid code, and the
  first page load grows by at most 5 KB compressed.
- Typing in a 60-slide deck shows each key within 100 ms.
- Killing the connection or reloading during an edit loses nothing.
- Two browsers editing different slides both keep their work. Editing the same
  slide shows both versions.
- The accessibility suite passes, and every action works from the keyboard.
- The maintainer has built a deck from a real or realistic incident, and their
  comments are recorded in §14.

### Phase 7: Easier drawing

**Scope.** The visual diagram editor, and dragging in incident records.

**Requirements**

| ID | Requirement |
| --- | --- |
| BR-7.1 | Boxes, arrows and groups can be added, named, styled, connected and deleted in the drawing |
| BR-7.2 | Boxes can be moved by hand. `Arrange automatically` undoes that. |
| BR-7.3 | Every visual edit changes the Mermaid text and nothing else in it. Comments, order and spacing of untouched lines stay. |
| BR-7.4 | Text edits update the drawing. A position whose box is gone is dropped. |
| BR-7.5 | A diagram the editor cannot show fully opens as text, with the reason |
| BR-7.6 | A side panel finds events, hosts, accounts, findings, notes and screenshots by search |
| BR-7.7 | Dropping a record makes a box, an arrow, text or an image, whichever the analyst chooses. An event dropped between two boxes becomes a numbered arrow. |
| BR-7.8 | Inserted content is ordinary content with a `sources` entry |
| BR-7.9 | When the slide shows events, the screenshots attached to them come first in the picker |

**Work**

| ID | Item |
| --- | --- |
| BW-7.1 | A flowchart reader and writer in the slide kit that keeps the original text |
| BW-7.2 | The drawing canvas, with keyboard control |
| BW-7.3 | The incident panel, using the existing workbook query route |
| BW-7.4 | Insert rules for each record type |
| BW-7.5 | Find how to read many records by ID in one request. If the query route cannot, propose a small batch read. Phase 8 needs it. |

**Deliverables.** The visual editor and the incident panel.

**Depends on.** Phase 6. **Risks.** K-3, K-12.

**Validation.** §11.1 rows for Web, Browser and Visual. Generated test diagrams for
the reader and writer.

**Exit**

- For 1,000 generated flowcharts, reading and writing without a change returns the
  same text, byte for byte.
- For every visual action, only the expected lines of text differ.
- A hand-placed diagram exports with each box within 1 px of where it was put.
- The full-map sample from Phase 0 can be drawn from a blank slide without typing
  Mermaid.
- Dropping each record type in BR-7.6 works with the mouse and the keyboard.

### Phase 8: Extra help

**Scope.** Drafted maps, reveal steps, update offers, and image highlights and
covers. The document, routes and renderer already support all of them (A-10).

**Requirements**

| ID | Requirement |
| --- | --- |
| BR-8.1 | From selected events, the builder drafts a map. Hosts and accounts become boxes, and events become arrows numbered by time. |
| BR-8.2 | The draft uses only recorded links. An event without two ends becomes a box. The result is ordinary content to keep, change or delete. |
| BR-8.3 | Any block, box or arrow can be given a reveal step, and steps can be played in the builder |
| BR-8.4 | `Copy slide and dim the rest` fades everything that is not selected |
| BR-8.5 | When a record or screenshot used on a slide has changed, the builder shows a quiet mark with `Update` and `Keep mine` |
| BR-8.6 | `Keep mine` is remembered until the record changes again |
| BR-8.7 | Highlights, arrows and labels can be drawn on an image |
| BR-8.8 | Areas of an image can be covered. The builder draws the covered pixels, not a box over the original. |

**Work**

| ID | Item |
| --- | --- |
| BW-8.1 | Map drafting, in the browser, with no guessing |
| BW-8.2 | Step controls for blocks and diagram parts |
| BW-8.3 | Change checks when a deck opens, in one batch per record type |
| BW-8.4 | Image marks and covers |

**Deliverables.** The four tools, and an updated analyst guide.

**Depends on.** Phase 7. **Risks.** K-8, K-12.

**Validation.** §11.1 rows for Web, Browser and Visual. The covered-pixel test from
Phase 4 runs through the screen as well.

**Exit**

- Thirty events with branches, failures and a return give a map that contains every
  event once and no arrow without a recorded event.
- The same selection always gives the same draft.
- Steps look the same in `Present` and in the PDF with one page per step.
- Changing a record offers the update on the next open. No slide changes until the
  analyst chooses.

### Phase 9: Final validation and handoff

**Scope.** Prove the whole, finish the documents, and close the tracker.

**Requirements**

| ID | Requirement |
| --- | --- |
| BR-9.1 | Every requirement in this file is met, or recorded as dropped with the reason |
| BR-9.2 | The specifications, contracts and code agree |
| BR-9.3 | Decks and exports survive a backup and restore |
| BR-9.4 | The packaged application can export a deck under its deployed security settings |
| BR-9.5 | Someone new can continue from this file alone |

**Work**

| ID | Item |
| --- | --- |
| BW-9.1 | Compare each adopted unit with the code and tests. Fix or record each difference. |
| BW-9.2 | Run a security review of the branch against §4.9 and §11.3 |
| BW-9.3 | Back up and restore an incident with decks, image blocks and exports |
| BW-9.4 | Run one `make check`. Then run one `make release-check`, because this work changes the packaged renderer. Agree on the timing of that run with the maintainer. |
| BW-9.5 | Remove leftovers: unused code, test helpers, and the design draft once its content lives in the specifications |
| BW-9.6 | Finish the analyst guide, §12 and §14 |

**Deliverables.** Passing final runs, the completed tracker and the analyst guide.

**Depends on.** All phases. **Risks.** K-7, K-11.

**Validation.** §11.4.

**Exit**

- Both final runs pass on the same tree.
- A restored incident opens its decks, shows its images, and exports a PDF equal to
  the one before backup under the Phase 5 comparison.
- Every row in §12 is `DONE` or `DROPPED`.
- No open question in §6 lacks an answer.

**Review findings (BW-9.1, BW-9.2, BW-9.3).** Four read-only reviews on
2026-12-18 compared the adopted units with the code: Report Composition's server
side, the builder, the platform changes, and security against §4.9 and §11.3.
BW-9.3's restore run found F-02. Each finding was checked in the code before it
was listed. Kind: `code` means the code differs from adopted text, `test` means
no test would fail if the rule were removed, `spec` means the adopted text is
unclear or contradicts itself and needs the maintainer.

| ID | Finding | Kind | Action | Status |
| --- | --- | --- | --- | --- |
| F-01 | A `reviewer` is refused every deck write and export, which AC-689 grants; a test asserts the refusal, and the builder offers reviewers editing | code, test | Use the editor, reviewer and admin role set on the routes and in the export Job's checks; flip the test. Done: `editorRole` is editor, reviewer or admin, and the export Job checks the same set. | DONE |
| F-02 | A server holding any deck export Job cannot start again: Reporting's start-up Job inventory claims every Job of the `snapshot_reporting` profile and rejects Report Composition's | code, test | Reporting checks only the Jobs it registered; the Jobs reader already checks every Job against its registration. New Go test restores a deployment with a deck and an export | DONE |
| F-03 | Deleting an export replays through another deck of the incident: the receipt is keyed by the export only | code, test | Key the receipt by deck and export. Done: the receipt scope names the deck and the export; a replay through another deck finds nothing. | DONE |
| F-04 | The release content route serves a request with a query member other than pagination, which REQ-01-478b refuses | code, test | Refuse every query member. Superseded: the code follows Core 01's shared singleton-read rule; SU-25 C1 aligns REQ-01-478b. | DONE (SU-25 adopted 2026-12-18) |
| F-05 | The error registry lacks `no_rendered_file`, and two `release_state_conflict` summaries predate SU-14 | code | Update `contracts/errors/index.json`. Done: `no_rendered_file` added; both summaries now read as Core 01's registry. | DONE |
| F-06 | An image Evidence withholds after it was shown stays on the rail, and on the canvas until that slide reads it again | code, test | Drop kept images when Evidence withholds them, and read again before a thumbnail reuses one. Done: the image store forgets a record on `record_changed`, and every record on `reset_required`; reads in flight read again. | DONE |
| F-07 | While new covers are read, the slide holds the uncovered pixels under an SVG box (BW-8.4's kept pixels), against REQ-RC-122 and AC-687 | code, test | Paint the new covers into the kept pixels before they are drawn. Done: the slide copies its last picture into a canvas with the new covers painted in, in place of the picture. | DONE |
| F-08 | An animated PNG can show one picture in the builder and another in the export | code, test | The builder drops animation chunks, so both decode the PNG's default image. Done: the builder drops `acTL`, `fcTL` and `fdAT`, so it decodes the default image as the export does. | DONE |
| F-09 | A Gantt chart of under 100 bytes can hang the builder's frame and the renderer, against §11.3 row 4 | code, test | Refuse it before Mermaid computes its dates. Done in code: the kit refuses `excludes` (construct `excludes`); SU-25 C8 adds the Table 9-A row. | DONE (spec text by SU-25, adopted 2026-12-18) |
| F-10 | A diagram that is not drawn shows no reason on the canvas to a viewer, or to an editor without its drawer open | code | Show the reason on the block. Done: the canvas names the reason at the foot of the block, outside the slide, for every role; a writer's block control is described by it. | DONE |
| F-11 | Drawing editing is offered without comparing the reader's flowchart with Mermaid's (REQ-RC-141) | code | Compare before offering it. Done: the diagram frame compares the reader's chart with Mermaid's parse (`misreadLine` in the slide kit) on every fact, labels, shapes, colours and classes included, and returns the first line that differs; the builder offers drawing editing only when there is none. | DONE |
| F-12 | A deck title changed by another editor is overwritten without the analyst seeing it | code | Offer both titles, as slides are. Done: the merge holds the saved title and keeps this browser's for a pick ("Keep my title", "Keep the saved title") that survives a reload; a rename waits for the pick. | DONE |
| F-13 | The last good drawing stays for every refusal, not only text that does not parse, so the canvas shows a diagram the export refuses | code, test | Keep it only for `diagram_unparsable`. Done: a refusal other than `diagram_unparsable` drops the drawing. | DONE |
| F-14 | No announcement of changed records when a deck opens (Design §14.2) | code | Announce the number of slides once. Done: `Changed in the incident: N slides` once per opening. | DONE |
| F-15 | `Map drafted` is announced without its counts | code | Announce events, boxes and lines. Done: `Map drafted: N events, N boxes, N lines.` | DONE |
| F-16 | Arrow keys skip unavailable menu items, and Undo, Redo and Present leave the Tab order when unavailable (SU-21) | code | Keep them focusable and announced as unavailable. Done: builder menus reach unavailable items by arrow keys (an opt-in of the shared overlay navigation); Undo, Redo and Present stay in the Tab order as unavailable. | DONE |
| F-17 | The image tools leave the ribbon while an image is read or withheld | code | List them as unavailable. Done: Highlight, Arrow, Label and Cover stay listed as unavailable while the image is not drawn. | DONE |
| F-18 | The Incident panel offers no arrow from the focused box, and a drop on a box ignores the box | code | Offer the arrow from the focused or target box. Done: an event becomes an arrow from the focused box, or the box it is dropped on, to a box picked from a second menu. | DONE |
| F-19 | Presenting shows Evidence's reason on a slide, which REQ-RC-142 forbids; REQ-RC-121 asks for the reason | code, spec | No reason while presenting; SU-25 aligns REQ-RC-121. Done in code: a `present` view draws an empty placeholder; SU-25 C9 aligns REQ-RC-121. | DONE (spec text by SU-25, adopted 2026-12-18) |
| F-20 | The update and keep announcements differ from Design §14.2's words | code | Announce `Updated` or `Kept`. Done: `Updated` and `Kept`. | DONE |
| F-21 | Leaving the diagram text by Escape may skip dropping hand placements | code | Also drop them when the editor closes. Done: leaving the text by Escape, closing or another block drops placements once, joined to the typing's undo step. | DONE |
| F-22 | Tests missing: the export Job's first access check, the image count and size bounds, decks on a closed incident, download after retire, speaker notes left out of the PDF, hostile text in image and mark fields, the frame's own-origin and storage probes, a record of another incident for a member of both, quarantine during an export, nested repeated members, and the Mermaid and `pdf=false` content routes | test | Add each test. Done: ten Go tests in `export_access_integration_test.go`, `export_image_integration_test.go`, `deck_states_integration_test.go` and Reporting's `release_content_outputs_integration_test.go` (four new rows); the kit's hostile-text test also draws an image's alt text, caption, badge and label mark; the frame test also probes the frame's origin, cookie, storage, IndexedDB, parent document and the app's own server. Mutations made the browser-side checks fail (captions, labels and badges written as HTML; the frame given the app's origin); the Go tests passed as written and were not mutation-run. Speaker notes travel inside the frame-checked `document` by protocol, so the Go test asserts they appear nowhere outside it. | DONE |
| F-23 | REQ-01-479 lists the release family's codes without `invalid_list_query`, which §17.3 and AC-269 allow | spec | SU-25 | DONE (SU-25 adopted 2026-12-18) |
| F-24 | `dimmed_boxes` has a limit in code but no Table 13-A row; the deck title's over-length code is unclear | spec | SU-25 | DONE (SU-25 adopted 2026-12-18) |
| F-25 | AC-682 expects an export to refuse Mermaid text over the §13 limit, which saving already refuses | spec | SU-25 | DONE (SU-25 adopted 2026-12-18) |
| F-26 | Table 4-C says C0 and C1 controls, and the code also refuses DEL | spec | SU-25: Unicode `Cc` | DONE (SU-25 adopted 2026-12-18) |
| F-27 | REQ-RC-027 does not say whether an export running at retirement finishes | spec | SU-25: it finishes | DONE (SU-25 adopted 2026-12-18) |
| F-28 | REQ-RC-135's "progress in slides drawn": the renderer reports once, at the end | spec | SU-25: progress counts slides and moves when the render ends | DONE (SU-25 adopted 2026-12-18) |
| F-29 | Wording: REQ-RC-114's split offer for a diagram alone on its slide, REQ-RC-120's handle, REQ-RC-143's joining lines, Design §13.2's unreadable line for other diagram types | spec | SU-25 | DONE (SU-25 adopted 2026-12-18) |
| F-30 | An export Job can hold about 1 GB for one large 16-bit image, and stored exports have no per-incident limit | spec, code, tests, docs | SU-26 (adopted 2026-12-18, Report Composition 2.4.0, Extensions 0.14.15) built. A header declaring 16-bit samples is bounded at 20 million pixels: `deckimage.pixelLimit` reads the colour model Go's header reader returns (a palette compares unequal without a panic), and the builder reads the PNG header's sample depth into `StoredImage.sampleBits`, so both withhold the image as `too_large`. The export worker runs one attempt per process (contract fragment, regenerated; the three Go tests that pin EXT-AC-159's maxima name the worker). An export start refuses `composition_export_storage_exceeded` (409, new Table 15-A code in Go, the slide kit's code list and the export panel's message) while the incident's stored exports hold 5 GiB of PDF, read as the sum of `byte_size` under the incident's capacity lock. Tests: deck image units (16-bit bound for four colour types, 8-bit and paletted headers within it), the stored image and slide image builder tests, the export panel's refusal message, the Table 15-A code test, `TestCompositionExportStorageBound_Integration` (RC-FIX-124: refused at exactly 5 GiB on either deck with no frozen input, admitted after one export is deleted) and the held-export sequence, which now expects three exports queued behind the first. Mutations: two Go overlay mutations (16-bit bound ignored; palette counted as 16-bit), four builder mutations, and one harness run with the bound at `>` and the worker at eight, which failed the storage test (202 at exactly 5 GiB) and the held-export test (a second attempt ran); the tree was byte-identical after restoring. Analyst guide §8 and §10 updated. | DONE (2026-12-18) |
| F-31 | A release SVG opened in its own tab from the panel loads as a document of the application's origin | code | Serve the picture so it never loads as a document of this origin. Done: the drawer shows a release SVG from a `data:` URL, whose document has an opaque origin. | DONE |
| F-32 | The packaged renderer probe in `release-check` runs Reporting's two stages only, so no check exports a deck inside the deployed container (BR-9.4) | code | Add `deck_pdf` with a contract deck to `tools/renderprobe` and the package platform's expected operations | DONE in code; `make release-check` proves it |
| F-33 | The diagram frame document's response headers (`sandbox allow-scripts` and the rest of its CSP) are written twice: in `apps/web/vite.config.ts` for the dev and preview servers, and in `internal/platform/httpapi` for the packaged server. The browser tests run behind the preview server, so they never exercise the header production sends; only a Go unit test pins the Go copy, and nothing checks the two agree. A mutation run showed the browser tests pass with the Go copy widened. | code, test, docs | One source, served alike by every server. `apps/web/vite.config.ts` authors the frame's two headers once; the build emits them beside the frame as `assets/report-builder/diagram-frame.headers.json`, inside the verified asset set. The preview server and the Go server (`internal/platform/httpapi`, `registerAssets`) send exactly that file's headers with the frame; the dev server, which builds the frame itself, sends the same constant. The Go server refuses at start a build that holds the frame without the file, the file without the frame, or a file that is not one object of exactly those two printable headers. Tests: a new browser test fetches the emitted file and the frame from the preview server and from the application server behind it, which embeds the same build, and requires each to send exactly the emitted headers; it also states the policy the requirement demands. The Go test serves fixture headers that differ from the build's, and a second Go test covers the eight refusals. Mutation runs: widening the Go server's policy failed the Go test and the new browser test at the application origin; widening the preview server's failed the browser test at the preview origin; the isolation test passed under both, which is the gap this closes. Done on the maintainer's answer "Fix F-33 here". | DONE (2026-12-18) |
| F-34 | `make check` (BW-9.4): OpenTelemetry conformance refused the browser build, because the diagram frame page held the word "telemetry". The frame bundled every diagram type of Mermaid's ESM build, and the Langium parser that only refused types (pie, packet, git graph and others) use carries the language-server `telemetry/event` constant | code, test | Build the frame with the chunks of the five deck types only (`vite.config.ts`, REQ-RC-110); any other type's chunk becomes a module that fails as unparsable if reached, and the build stops if a kept chunk name stops matching, so a Mermaid upgrade cannot drop a deck type unnoticed. Done: the frame page is 5,899,272 bytes instead of 7,586,128 and holds none of the boundary's words; renaming a kept chunk fails the build; a new browser row draws a flowchart, a sequence, a Gantt chart, a timeline and a state diagram through the built frame and names a pie chart as not drawn. The renderer keeps the full build; the five types run the same chunks in both | DONE |
| F-35 | `make check` (BW-9.4): the public error code branch policy flagged eight builder comparisons. Composition's validation codes (Table 15-A) arrive in `error.details.code`, and the slide kit's document check carried the same codes under `code`; two local result types also used the name `code`; and `composition_export_failed` reaches the web only as a Job's error summary, which the policy had no list for | code, test | The kit owns the closed Table 15-A list and one typed reader of `details.code`, and its check's failure is the `details` object the server sends (REQ-RC-171); the builder reads server details through the reader, so a misspelt code is a type error; the policy checks every `details.code` comparison against the kit's list and every public code as before; `jobErrorSummaryCodes` sits beside `jobResultSummaryCodes` with a typed reader, and the policy checks each is a registered public code; `EditRefusal` and `SaveProblem` name their member `kind`. Done: four mutations (a misspelt detail code, a public code compared to a detail code, an unregistered Job error code, detail reads counted as public) each failed the policy | DONE |
| F-36 | The benchmark-claim checker (`tools/release-evidence/check-benchmark-claim.mjs`) read criteria only where a performance contract names them once for all its predicates. Revisions iteration 3 (0f44dc697, 2026-12-13) gave `contracts/performance/history.v3.json` a criterion on each predicate (AC-011 and AC-668), which its profile adapter already reads, so the checker skipped that contract and refused the profile's `perf.timeline_paste_envelope_rollback.rendered.v1` binding as "unresolved or duplicate current predicate binding". Every `release-check` since 2026-12-13 fails this row; the last retained one ran on 2026-12-01. Found by the first Phase 9 `release-check`; not caused by this effort. | tool | The checker takes each predicate's own `criterion_id` where it has one and the contract's otherwise. The checker test's first assertion runs the checker over the live registry, which holds the per-predicate contract, so it is the regression test: it failed in that `release-check` and passes now. Fixed here on the maintainer's answer "Fix both, rerun (Recommended)". | DONE (2026-12-18; the release row passed in the second `release-check`) |
| F-37 | The package's PostgreSQL health check ran `pg_isready` on the Unix socket. While `postgres-provision.sh` runs, the image's temporary server listens only on that socket (`listen_addresses=''`), so the check can report healthy before the server that `migrate` reaches over TCP is up. `package.sh start` then fails its migration gate with `postgres_admission_failed`. The operational recovery smoke hit this while the package and reference-pack smokes started beside it; a probe of the pinned image with a 15 s init script showed the socket ready throughout and TCP silent until the real server started. Not caused by this effort. | deploy | `deploy/mvp/docker-compose.yml` probes TCP loopback (`pg_isready -h 127.0.0.1`), which the temporary server never answers; a second probe showed a login the HBA rejects still reports the server as accepting. Fixed here on the same answer. | DONE (2026-12-18; the smoke passed in the second `release-check`) |
| F-38 | Audit: the deck export and release file downloads held a REPEATABLE READ transaction, and so a pool connection, for the whole stream, with no write deadline. About 32 slow or stalled downloads could take every runtime connection | code, test | Authorization and file selection end their transaction before the file streams; each 64 KiB chunk is then read in a statement of its own, so a paused stream holds no connection. Chunks never change and the stream checks size and digest, so an export deleted mid-download aborts the response before its last byte. `httpapi.WriteAttachment` gives each 32 KiB piece 30 s to reach the client and aborts a client that stops reading; net/http clears the deadline when the request ends. It also owns the stream: `Attachment.Body` is an `io.ReadCloser` that it closes however the stream ends, and a route that drops an opened body without writing it closes it. The Composition route had stopped closing its body; a mutation run that held a transaction in the body hung until the harness timeout, which is how this was found. Tests: paused downloads hold no `idle in transaction` session and resume to the exact file (both routes); a deletion mid-download never arrives whole; a stalled client is cut off; a kept-alive connection inherits no deadline. At F-38 both retained artifacts and committed sources still streamed inside a transaction. Only Reporting required this. Follow-on G-6 finished both routes and deck admission, including verification through EOF. | DONE (2026-12-18) |
| F-39 | Audit: SU-26's 160 MiB decoded-pixel bound does not bound a progressive JPEG, whose decoder keeps every coefficient until the last scan: 40 million pixels peaked at 766 MiB | spec, code, test | The export and the builder read the JPEG frame header and refuse a progressive JPEG of more than 30 million samples (over its components at their sampling) as `too_large`; both read a JPEG by its marker segments, so junk cannot hide a progressive frame. Measured at the bound: 192 to 278 MiB, below the 300 MiB a 40 million pixel baseline JPEG reaches. Needs SU-27 | DONE (2026-12-18; SU-27 adopted) |
| F-40 | Audit: `full_text` lowered stored text and split it on `[:alnum:]` of the database locale, while the query side folds tokens with full Unicode case folding and splits on Unicode letters and numbers (REQ-01-042, REQ-01-488): `Straße`, `ﬁle` and `İstanbul` could never be found | code, test | The row side splits on a bracket expression generated from the same Go predicate the query side tokenizes with (`viewquery.TokenSeparatorPattern`, 778 ranges), then folds each token with `casefold` under `pg_unicode_fast` plus migration 00030's Unicode 17 bridge (`queryengine.FoldedTokenSQL`). A new row checks every code point against Go's tables and fold. That row found one more defect, on the Go side: x/text's `cases.Fold()` folds the 86 Cherokee capitals (U+13A0..U+13F5) to their small letters, while CaseFolding.txt and PostgreSQL fold small letters to capitals, so the Go fold was not idempotent and Ꭰ and ꭰ got different tag keys. `fieldnorm.FoldCase` now corrects it, and view queries, list search, tag keys (`TextSortKey`) and mention auto-resolution all fold through it; its unit test checks idempotence on every scalar value. At the audit, legacy Cherokee keys could remain stale, text filters used `lower()` and sorts used raw values. Follow-on G-5 and G-7 added migration 00058 and unified these comparisons in `querypage.FoldSQL`. | DONE (2026-12-18) |
| F-41 | Audit: each opened release PDF's object URL lived until the incident closed, and the export panel's until it unmounted, keeping up to 250 MiB a file in the page | code, test | `TabFileURLs` (apps/web/src/services/storedFileContent.ts) revokes each URL 60 s after its tab was given it, and the rest when its owner closes; Reporting and the export panel both use it | DONE (2026-12-18) |
| F-42 | Audit: opening a release read the whole file under the 30 s observation deadline, so a large PDF on an ordinary link always failed; the export panel's read had no deadline at all | code, test | `readStoredFile` bounds the server's answer and then each piece of the body at 30 s, with no total, and stops its own body stream when a wait runs out; both content clients use it, and closing the export panel stops its reads | DONE (2026-12-18) |

**Requirement sweep (BR-9.1, 2026-12-18).** Each phase's requirements against
what was built. "Met" points to the phase's exit row in §12; "Changed" names
the adopted unit that changed the requirement, and the requirement as built.

| Requirements | Disposition |
| --- | --- |
| BR-0.1 to BR-0.5 | Met (Phase 0 exit). BR-0.4 was measured outside the sandbox, as its correction says; Q12 has the installed times. |
| BR-1.1 to BR-1.5 | Met (Phase 1 exit; Appendix J). |
| BR-2.1 to BR-2.8 | Met (Phase 2 exit). Changed by SU-14: the content route serves the rendered PDF or SVG, not the bundle's source, and a release rendered without that file answers `no_rendered_file`. |
| BR-3.1 to BR-3.10 | Met (Phase 3 exit). BR-3.2: a member repeated inside the document is refused by central admission before members are read, so its `composition_schema_invalid` names no `field` (Table 6-A2: "when attributable"). |
| BR-4.1 to BR-4.10 | Met (Phase 4 exit). F-08 makes the builder decode an animated PNG as the export does. |
| BR-5.1 to BR-5.11 | Met (Phase 5 exit). BR-5.8: progress counts slides and moves when the render ends (SU-25 C7, F-28). BR-5.7 and BR-5.10 gained Go tests in Phase 9 (F-22). |
| BR-6.1 to BR-6.7, BR-6.10 to BR-6.16 | Met (Phase 6 exit), with the PowerPoint-like layout of SU-21. BR-6.15: reviewers edit as editors do (F-01, AC-689). |
| BR-6.8 | Changed by SU-12: the drawing is on the slide and the drawer holds the text; the drawing updates within 500 ms of a pause. |
| BR-6.9 | Changed by SU-12: the screenshot picker is the Incident panel's Screenshots view. |
| BR-7.1 to BR-7.6, BR-7.8, BR-7.9 | Met (Phase 7 exit). BR-7.5 is now checked against Mermaid's own parse in the frame (F-11). |
| BR-7.7 | Changed by SU-12: an event becomes an arrow between two selected boxes; F-18 adds the focused box or the box dropped on, to a box picked from a menu. |
| BR-8.1, BR-8.2 | Changed by SU-23: events record no direction, so a two-ended event becomes a numbered line without arrowheads and any other event a numbered circle joined to its ends, with a key beside the map. |
| BR-8.3 to BR-8.8 | Met (Phase 8 exit). |
| BR-9.1 | This sweep. |
| BR-9.2 | Met once SU-25 is adopted: it aligns the specifications with F-04, F-09, F-19 and F-23 to F-29. |
| BR-9.3 | Met (Phase 9 restore row). |
| BR-9.4 | Built (F-32): the packaged renderer probe exports a deck. Proven only by `make release-check`. |
| BR-9.5 | This file, §6, §12 and §14. |

## 10. Risks

| ID | Risk | Effect | Plan |
| --- | --- | --- | --- |
| K-1 | The live view and the PDF differ | Analysts cannot trust the screen | One slide kit and the same fonts. Proven in Phase 0 and tested from Phase 5 on. |
| K-2 | Mermaid draws something the safe-SVG step refuses | An export fails on a diagram that looked fine | The live view uses the same step, so the problem shows while editing |
| K-3 | The layout plug-in uses Mermaid helpers marked as not for outside use | A Mermaid upgrade breaks hand-placed diagrams | The version is pinned. Tests on box positions must pass before any upgrade. |
| K-4 | A rewritten specification brings back rules that S-10 rejected | The builder gets in the analyst's way again | BR-1.2, and a check of each unit against S-10 before it is presented |
| K-5 | Recent composition work (RC-R1 to RC-R5) is thrown away by mistake | Solved bugs return | §5.1 lists what stays. Its tests stay, with new documents. |
| K-6 | Removing composition input changes generated reports | Reports or approvals break silently | Detach first, and compare bytes (Phase 3 exit) |
| K-7 | Old rows or jobs stop the server from starting after the migration | A broken deployment | Run the migration on a database with old data, and start the server |
| K-8 | An image leaks a covered area or hidden metadata | Sensitive data in a presentation | Exported images are made from pixels only, and the builder applies covers before showing. Tests search the PDF and the builder's drawn pixels. |
| K-9 | Large decks or PDFs use too much memory | A slow or failing server | Limits in §4.8, reads in pieces, and measured exit items |
| K-10 | A hostile image attacks the decoder | A crash or worse | Size check before decoding, Go's memory-safe decoders, and hostile-file tests |
| K-11 | Changing the renderer changes the packaged application | The release gate fails late | Run the installed-sandbox test in Phase 5. Leave only the full gate for Phase 9. |
| K-12 | The builder grows into a general slide editor | The work never ends | Anything not in §9 is a new request |

## 11. Validation plan

### 11.1 Which check to run

Use the smallest check that covers the change. `make task-guide OWNER=<owner>`
lists the exact rows. Each phase runs the rows below that match its changes.

| Row | Change | Check |
| --- | --- | --- |
| Documents | Only Markdown | `make lint-markdown` |
| Contract | OpenAPI or JSON contracts | `make generate`, `make openapi-compatibility-check`, `make source-check CHECK=schema` |
| Go module | Composition, Reporting or Evidence | `make test-slice OWNER=<owner>`, with `SCOPE=services` for database tests, and `make lint CHECK=go` |
| Migration | A new migration | The `module.database_migrations` slice, plus one proof of up and down with old data |
| Recovery | Tables added or removed | The `module.recovery` slice |
| Boundary | Imports between modules | `make lint CHECK=backend-boundary` or `CHECK=frontend-boundary` |
| Renderer | `slide-kit` or `report-renderer` | The renderer rows of `module.reporting`, including `renderer_installed_sandbox` |
| Web | TypeScript | `make lint CHECK=types`, and the new owner's unit rows |
| Browser | A screen or flow | `make browser-e2e` with the matching suite |
| Visual | Anything visible | Follow the [golden maintenance guide](../guides/cartulary_visual_golden_maintenance.md) |
| Security | Text, images or files from users | §11.3 |

New tests must fail when the code they protect is broken. Prove it once for each
security and data-loss test.

### 11.2 Shared test decks

Phase 3 stores six deck documents under `contracts/report-composition/fixtures/`,
for use by Go, the slide kit, the renderer and the browser tests. They come from BW-0.1.
They must include a branch, a failed attempt, parallel activity, a return, an
unlinked step, a hand-placed diagram, reveal steps and a covered screenshot.

### 11.3 Hostile input

| Try | Expect |
| --- | --- |
| `<script>`, `<img onerror>`, Vue `{{ }}` and Slidev components in every text field | Shown as plain characters |
| Mermaid configuration blocks, `click`, `href`, remote images and icons | The drawing is refused, with the reason |
| `img:` on a box, drawn in the builder's frame with the text check turned off | No request leaves the frame |
| A diagram made to hang the browser | Refused by size or arrow count |
| An image with huge dimensions, a wrong type, cut-off data or extra data at the end | Refused, or copied without the extra data |
| An evidence ID from another incident on an image block | Withheld in the builder; the export fails naming the slide |
| A quarantined file, before and after it is put on a slide | Withheld in the builder; the export fails naming the slide |
| Export after losing incident access, or while being removed from it | The job ends without a PDF |
| A deck document with repeated members, unknown members or deep nesting | Refused before any change |

### 11.4 Final validation

1. Every phase's exit items are recorded with their run names.
2. `make check` passes on the final tree.
3. `make release-check` passes on the same tree.
4. A backup and restore proof is recorded.

Fix a failure and recheck the affected part before repeating a full run.

## 12. Work tracker

Status values: `TODO`, `DOING`, `BLOCKED`, `DONE`, `DROPPED`.

| Phase | Items | Status | Waiting for | Evidence |
| --- | --- | --- | --- | --- |
| Plan | This tracker, and its review against the code | DONE | None | §3.4, §3.5 |
| 0 Proofs | BW-0.1 to BW-0.5 | DONE | None | §3.3 Phase 0 results: 0.00 px difference, all 13 diagrams convert with the deck list, hand placement exact, Q12 answered, Q13 added |
| 1 BW-1.1 | Settle Q3 to Q6, Q11 and Q13 | DONE | None | Drafts file, "Decisions settled by recommendation" |
| 1 BW-1.2 | Draft SU-3 | DONE | None | `report-builder-spec-drafts.md` SU-3 |
| 1 BW-1.3 | Draft SU-1, SU-2, SU-4 to SU-9 | DONE | None | SU-1 in `report-composition-nlspec-2.0.0-draft.md`; SU-2 to SU-11 in `report-builder-spec-drafts.md` |
| 1 BW-1.4 | Draft SU-10 and SU-11 | DONE | None | `report-builder-spec-drafts.md` SU-10 and SU-11; SU-12 (design for Phases 7 and 8) is drafted when Phase 7 starts |
| 1 BW-1.5 | Search for removed identifiers | DONE | None | 171 removed identifiers searched in `docs/` outside the replaced documents, archive, handoffs and Appendix J: every remaining citation is edited by a unit. Gaps found and closed: REQ-RPT-075 and the slide `speaker_notes` member (SU-2, R-6), REQ-02-143 (SU-2), the Table 6-B omissions (SU-2). No non-normative document cites a removed identifier. |
| 1 BW-1.6 | Present units; record adoptions in Appendix J | DONE | None | Maintainer answers "All units", "Adopt all six" (SU-13), Q2 all three, R-6 accepted, SU-11 choices kept. Applied to Core 00 to 04, Reporting 2.0.0, Report Composition 2.0.0, Extensions 0.14.13, OpenTelemetry, Reference Pack 0.7.1, Domain and Design 0.8.0; Appendix J §J.1 paragraph and §J.2 row. `make lint-markdown`: requirements 1640, criteria 700, findings 0. |
| 2 BW-2.1 | Both operations, the change set and generation | DONE | None | `listIncidentReleases` and `getReleaseContent` in the Reporting owner document; seven change-set entries; the `snapshot_reporting.incident_releases_route` contribution; implementation binding `cartulary.snapshot_reporting.builtin.v2` at major 2; both operations selected for the web client. `make generate` passes. |
| 2 BW-2.2 | Routes and the shared download helper | DONE | None | `release_reads.go`; `httpapi.WriteAttachment` holds the last piece back until the body ends, and the retained-artifact route now uses it. The content route serves the rendered PDF or SVG, as SU-14 (adopted 2026-12-16) corrects SU-3 to say. |
| 2 BW-2.5 | Chunk reader and writer | DONE | None | `internal/platform/chunkio`: `COPY` writer, one-chunk reader, size and SHA-256 checked at the end. Row `platform.postgres.unit.chunked_files_round_trip_and_every_stored_mismat_10cd073599` passes. |
| 2 BW-2.6 | Migration 00053 and every reader on chunks | DONE | None | Release writing, portable export, sensitive recovery, release recovery and the release-evidence standup read chunks; the object-store branch and the Reporting object family are gone; recovery fixtures rebound; the chunk table is on Reporting's SQL allowlist. A one-off probe in the traversal test, removed afterwards, seeded files of 0, 5, 65,536, 65,537 and 200,000 bytes: 00053 refused a size mismatch and an object-store file with nothing changed, moved every file into ordered chunks with the same bytes, and rolled back and reapplied to identical catalogs and rows. |
| 2 BW-2.3 | Report list in the drawer | DONE | None | List with paging, `Open` from memory (PDF in a new tab, SVG as an image), `Download` through the route, internal drafts labelled in every state. Controller and workflow rows pass. |
| 2 BW-2.4 | Tests | DONE | None | Browser row `module.reporting.browser.an_analyst_renders_an_internal_draft_and_opens_a_a2c0881ba2`: the drawer renders an internal draft with the installed renderer, labels it, downloads `release-<id>.pdf` and opens the same bytes. Slices pass: Reporting 52/52, Recovery 51/51, migrations 17/17. `TestReleaseListAndContentReads_Integration`: every member role, a non-member deployment admin, another incident's member, paging and cursor binding, failed, invalidated and source-only releases, a closed incident, a changed byte, and a 64 MiB file in bounded memory. A mutation run failed on the removed visibility check (200 for an outsider) and on whole-file buffering (heap +100 MB). |
| 3 BW-3.1 | Baseline slices | DONE | None | Reporting 52/52 and Report Composition 9/9 rows pass before any Phase 3 change. |
| 3 BW-3.2, BW-3.3 | Detach compositions from Reporting; R-6 step; delete composition-only files | DONE | None | Code done: 16 composition-only files deleted, Reporting imports nothing from Composition, R-6 versions taken (§9 Table 9-L). Releases recorded before the step are checked by digest only (`superseded_releases.go`). The retired v4 release Job definition stays recognized but never selected, so finished v4 Jobs remain catalog-backed (Core 01); `TestRetainedJobDefinitionsAreRecognizedButNeverSelected` checks its policy against the retired contract's digest. Reporting slice: 54 of 54 rows pass after two fixes: the two new retained-state tests now seed a Party before the snapshot (a tokenized release with no subject correctly stores no reveal map), and the private-backup helper now captures the export-output root. A mutation run (pre-step digest check always passes) fails `a_changed_recorded_byte_fails_readiness`. R-6 golden check: one throwaway probe rendered the same fixture snapshot with HEAD's code and the current code (internal Slidev, internal Mermaid with a graph diagram, tokenized review Slidev, external profile). `slides.md`, `deck.pdf` and the Mermaid source are byte-identical. Every other changed line is a digest, a size, a Table 9-L version step, or a member R-6 removes (`preview_attempt_id`, `allow_authored_presentation_text`, `presentation_texts`, the section summary's `presentation_text`, the slide `speaker_notes`, the diagram `layout_mode` and `composition_layout`). The external case is compared at its profile and profile view; both trees refuse the unit fixture's external render with the same reason. |
| 3 BW-3.4 | Deck document in Composition | DONE | BW-3.2 | The deck resource and document of Report Composition 2.0.0 §§4 to 8 and 12 to 15: list, create, read, save (title, document or both) and retire; first-failure validation with `field` (REQ-RC-170); Table 13-A limits in `document_limits.go`; deck changes announced as `extension_resource_changed`. 9 source and 9 test files deleted, 3 and 3 added. Canonical bytes come from the platform extension encoder, which writes `reporting_canonical_json_v1` bytes for every deck (see §14). The six shared test decks are in `contracts/report-composition/fixtures/`; `TestCompositionSharedTestDecks_Unit` and `TestCompositionSharedTestDecksRoundTrip_Integration` prove each saves and reads back byte-identical with its digest. `TestCompositionDocumentBounds_Unit` refuses each limit at one over and accepts it at the limit (mutation runs on three limits). Report Composition slice: 7 of 7 rows pass. |
| 3 BW-3.5 | Migration 00054 | DONE | None | Reporting part with BW-3.2: refuses to run while a v4 release Job is unfinished, and widens three checks (render recipe, redaction manifest, bundle model) so stored rows keep the old versions while new rows must use the new ones. Composition part with BW-3.4: also deletes the composition routes' idempotency receipts, and stores each deck as `title`, `document_bytes`, `document_sha256` and `updated_by_user_id`. A one-off probe on a database with old compositions, versions, bindings, previews, a preview Job and an old release: a queued v4 Job stops Up with nothing changed; Up removes every composition-era row, the preview Job and the receipts, and keeps the old release, its finished v4 Job and payload, bundle, chunk and release receipt; Down refuses while a new deck exists, and otherwise restores the catalog; Up again matches. The probe found that Down recreated two preview tables in the opposite order, which swapped two generated NOT NULL constraint names; Down now creates them in their original order. |
| 3 BW-3.6 | Contracts | DONE | None | OpenAPI (Composition keeps only the §6 deck routes; 182 stale change-set entries removed and 92 added), extensions (contract major 3, deck resource kind and change notices), recovery catalog, telemetry, failure record, errors index, threat model (B01-T1 no longer lists `validate`), release qualification (`composition.lifecycle` now names the deck lifecycle and stored-document rows), verification (`module.reportcomposition.verification.source_contracts` removed: no deck route reads another owner's source; Phase 5 adds verification for Evidence reads). |
| 3 BW-3.7 | Tests that build compositions | DONE | BW-3.4 | Non-member concealment, JSON body, publication catalog and operation catalog tests moved to the deck API. Six stale expectations fixed after the first run: two Job counts (11 to 10), the Reporting client-support major (1 to 3), the concealment cases for Phase 2's two release routes, and two Composition tests that sent a retire body with `title` and reused another actor's key. |
| 3 BW-3.8 | Boundary rule between the two modules | DONE | BW-3.4 | `reporting-no-report-composition-import` and `report-composition-no-reporting-import` in `tools/backend_module_boundaries.json`, tests included; policy test "Reporting and Report Composition never import each other". `git grep` finds no import between the modules. |
| 4 BW-4.1 | Evidence reader port and `preview_kind` in metadata | DONE | None | Q9 and Q10 are settled by adopted text: REQ-RC-123 limits exports to PNG, JPEG and GIF judged from the bytes, and REQ-01-465a and REQ-RC-125 say a read writes no custody event. The port contract is the Evidence-owned package `evidence/imageport`; `evidence.NewExportImageReader` implements it with an incident-scoped load, and `evidence-image-port-import` in `tools/backend_module_boundaries.json` limits its importers. The reader checks in preview-handle issuance's order, so each refusal carries issuance's reason. `TestEvidenceExportImageReaderAppliesPreviewRules_Integration` proves a whole unchanged read with no writes, another incident's and a deleted record as not found, `unsupported_preview`, `no_visible_blob`, `preview_payload_too_large`, quarantine refused and then accepted again, and altered or missing bytes as `blob_missing`; a mutation that drops the incident scope fails it. `preview_kind` is in the metadata items, their schema and the 2.0.0 change-set entry; the web fixtures carry it. `module.evidence` slice 119 of 119 (`20261217T062521Z-p58062`); `make openapi-compatibility-check` passes. |
| 4 BW-4.2 | Decode, crop, cover and encode in Composition | DONE | None | `reportcomposition/deckimage` reads the header first, decodes only PNG, JPEG and GIF (a GIF's first frame on its logical screen), clips the crop and covers to the image, and encodes a new PNG with only `IHDR`, `IDAT` and `IEND`. `export_images.go` maps the reader's reasons and the image errors onto Table 11-B; a crop that keeps no pixel fails as `render_failed` until SU-15 is adopted. |
| 4 BW-4.3 | Hostile-file and reader tests | DONE | None | Unit rows `exported_image_pixels_come_only_from_decoded_png_5ad1123749` and `export_image_failures_map_to_table_11_b_reasons_c8e72e3075`, and the reader's integration row. Exit items: PNG, JPEG and GIF round-trip with the original's bytes and digest unchanged; no covered value survives (an unfilled cover fails the test); 100,000 by 100,000 pixels in PNG, 65,000 squared in JPEG and 65,535 squared in GIF are refused allocating under 10 MiB; quarantine refused then accepted; two runs give the same bytes; another incident's record is not found. WebP, BMP, TIFF, SVG, empty and cut-off files are refused; data after the image is not copied; an encoded image over 10 MiB is refused. Report Composition slice 9 of 9. |
| 5 BW-5.1, BW-5.2 | `packages/slide-kit`: stylesheet, text format, Mermaid profile, diagram checks, layout plug-in, SVG conversion | DONE | None | `@cartulary/slide-kit` has no run-time imports; its only outside import is a Mermaid type. The release Mermaid profile and SVG list moved in unchanged; the deck profile and deck SVG list (Table 9-B) sit beside them. Registered in the Vitest `renderer-node` project, source discovery, the Biome scope and the frontend import boundaries, with rule `frontend-slide-kit-runtime-dependency-boundary` (no UI framework, Slidev or Node built-in). Five unit rows and one Chromium row under `module.reportcomposition`, whose verification contract now admits Vitest. |
| 5 BW-5.3 | Slidev host and the renderer's deck stage | DONE | BW-5.2 | `deck-stage.ts`, `deck-render.ts` and `deck-page.ts`: Slidev is only the print host, one page per slide or step, drawn by the kit in a shadow root. `stage-main.ts` sends a request with the deck schema to the deck decoder and every other request to Reporting's, unchanged. `normalizeDeckPDF` removes the dates, sets the file ID to `document_sha256` and refuses scripts, embedded files and address actions. `build-runtime.mjs` copies the kit's sources to `runtime/slide-kit/src`, keys the installation on them and smoke-imports the deck stage. The renderer declares the kit as a dev dependency so the planner keys renderer tests on it; the production deploy leaves it out. |
| 5 BW-5.4 | Deck stage protocol | DONE | None | Both halves check the same closed shapes. The request always carries `images` as an array (null refused), `expected_pages` follows REQ-RC-104, and both sides compute the images digest alike (empty set `ec8053f4…`; two images `4ee41fa6…`). A refusal is `export_too_large` naming nothing, or a diagram reason naming a slide and one of its diagram blocks, with a construct from the 17 names exactly when the reason is `diagram_construct_refused`. The supervisor classifies the seven new `deck_*` renderer reasons. |
| 5 BW-5.5 | One renderer installation for both modules | DONE | None | Composition runs the deck stage through `Renderer.SandboxRuntime()`, the sandbox Reporting already holds, so no second installation or configuration exists. Test `TestCompositionExportInstalledSandbox_Integration` runs the export Job's own `renderDeck` in the installed sandbox. |
| 5 BW-5.6 | Migration 00055 | DONE | None | Three tables: the frozen input beside its Job, the export, and its 64 KiB chunks; there is no files table (the PDF is the only file). Runtime may insert and delete inputs and exports and only append chunks. Down refuses while an export Job is unfinished. A one-off probe in the traversal test, removed afterwards, proved every check, the cascade from the deck, the grants, the refused Down with nothing changed, Down restoring the catalog and Up again matching. Recovery catalog and fixtures rebound (catalog digest `5a243529…`). |
| 5 BW-5.7 | Export Job, worker and recovery checks | DONE | BW-5.6 | Job kind `snapshot_reporting.composition_export_v1` with its own worker kind `snapshot_reporting.composition_export_worker_v1`, eight attempts per process as Extensions bounds existing workers, and four running exports per incident at admission. The frozen input is read and deleted at the end, images come through the Evidence image port, and the PDF is checked with `deckpdf`. Server faults go back to the Jobs runner; only the deck's own problems become `composition_export_failed`. A mutation run (retention 21, access check removed) failed both tests as intended. |
| 5 BW-5.8 | The five export routes | DONE | BW-5.6 | Start, list, read, download and delete, with REQ-RC-027's rule that a retired deck's exports stay readable and deletable. The non-member concealment and JSON body conformance matrices cover all five; both rows pass, as do the renderer process, Jobs composition, Extensions Job contract and publication catalog rows. |
| 6 BW-6.0 | Apply the Phase 6 workspace parts and their Appendix J record | DONE | BW-6.4 | Applied on 2026-12-17 by the checked script (every edit matched once): Core 01 REQ-01-544, Core 03 (SU-6 part B and five Profiles lines), Report Composition 2.1.0, Extensions 0.14.14 and Domain. Appendix J §J.1 and §J.2 record the application under the 2026-12-16 adoption. |
| 6 BW-6.1 | Register the workspace | DONE | None | The web imports `@cartulary/slide-kit` by name (new `exports` entry and facade rule `frontend-slide-kit-package-facade-boundary`; the renderer keeps its relative imports) and depends on the same patched Mermaid. The participation fragment declares `snapshot_reporting.report_builder_workspace`, with its discovery fact, client support key and implementation binding; the Extensions contract test and the web registry test now expect it (EXT-AC-156). The shell's Network Analysis-only branches became one list of extension workspaces (`extensionWorkspaceEntries`): Network Analysis closes with the incident, the builder does not (REQ-RC-020a); More views lists each under Extensions. The renderer props split into shared and Network Flow groups, and the builder loads lazily through `ReportBuilderFeature.tsx` behind rule `frontend-workbook-shell-report-builder-facade-boundary`. The ten deck operations joined the web's protocol operations. Every new web file has a source ownership row (owner `web.report_builder` for `reportBuilder/`). Corrected 2026-12-18: seven later Phase 6 files (`MenuButton.tsx`, `builderContext.test.tsx`, `typingAcknowledgement.ts`, the drawing cache and the slide image store with their tests) had no row; they and Phase 7's files now do, and `web.architecture.boundary_support.source_ownership_policy_suite_80cf87ef19` passes. |
| 6 BW-6.2 | Deck state without React | DONE | None | `apps/web/src/reportBuilder/model/` and `services/reportCompositionClient.ts`, 131 tests in nine rows of the new family `module.reportcomposition.frontend` (verification `browser_workflow`, as Reporting's web rows). Pure edits checked against the kit; a controller with `subscribe`/`getSnapshot`; a save about 2 s after the last change, one in flight, a lost answer repeated with the same `client_txn_id`; a three-way merge by slide that holds a slide both sides changed as a conflict until the analyst keeps a side; undo of 100 steps by slide; unsaved work in the tab's `sessionStorage`, keyed by account, incident and deck (REQ-RC-141 needs it across a reload; threat-model entry B01-I5 rules out localStorage and IndexedDB). Signing out or another account signing in clears it through `workbook/features/reportBuilderSession.ts`, which loads nothing of the builder; a lost session keeps it, so the same account recovers it. The two deck lists declared no Core paging members although Table 6-A and the server have them; both now take `limit` and `cursor_token` (two change-set fingerprints replaced). Starters hold no image block, since an image needs an evidence record (Table 7-F3). |
| 6 BW-6.3 | Live slide view | DONE | None | `apps/web/src/reportBuilder/view/`, `services/evidencePreviewClient.ts`, the kit's `admit-svg.ts`, a Vite plugin that builds `assets/report-builder/diagram-frame.html`, and its header in `internal/platform/httpapi`. The frame is one self-contained document (patched Mermaid, the kit's drawer and the Liberation faces as `data:` URLs) loaded by URL in `sandbox="allow-scripts"`, served with `sandbox allow-scripts; default-src 'none'; script-src 'unsafe-inline'; style-src 'unsafe-inline'; font-src data:` and `nosniff`. The page takes replies only from that window with origin `null` and passes every SVG through `admitDeckSVG` before showing it. In Chromium 153 the frame drew the same bytes as the kit's export page for five types and a placed flowchart, and a frame running Mermaid with no kit checks had all 22 request kinds it tried blocked. A frame can still navigate itself, which no browser control prevents; SU-16 (adopted) admits that one request and the page now discards a frame that loads again and never redraws that text. A frame that is not ready or does not answer within 30 s is discarded too. Images: Chromium applies Exif orientation even with `imageOrientation: "none"`, so `storedImage.ts` drops JPEG Exif and PNG eXIf before decoding and refuses a picture whose decoded size differs from its header. 45 tests in eleven rows (ten in `module.reportcomposition`, the Go header test in `platform.httpruntime`). Open for BW-6.8: the six Liberation faces under `public/assets/fonts/liberation/` are not yet in `FONT_MANIFEST.json`, whose digest the visual renderer profile pins, and the release licence evidence does not list them yet. The frame is 7.55 MB (2.5 MB gzip), loaded only when the builder opens; embedded assets carry no validators, so browsers do not cache a stale frame. |
| 6 BW-6.4 to BW-6.7 | Deck list, slide list, canvas, block controls, Mermaid editor, screenshot picker, crop tool, export panel and presenting | DONE | BW-6.1 to BW-6.3 | `apps/web/src/reportBuilder/` `list/`, `deck/`, `editor/` and `drawer/`, `services/evidenceImageCatalog.ts`, and the export Job's read and cancel in `reportCompositionClient.ts`. Four agents built the regions from one brief; every report was reviewed and corrected here. 325 web tests in 33 files pass, each file in a catalog row (`module.reportcomposition.frontend`, and `package.ui` for the selector vocabulary). Decisions: (a) access: the shell passes `authoritySuspended` to every extension workspace, the builder context carries it as `accessSuspended`, and decks stop saving while it holds and resume under the confirmed role; the deck list reads again then; a report the shell drops as obsolete starts the read at once (the shell first watched its wrapper's `hidden` attribute); `DeckController.setWritable` takes a role change while a deck is shown. (b) Each region shows its own refused edits; the line near the canvas shows only the deck's own actions (a refusal was read twice). (c) The drawer holds the block's content controls; its place, height and Delete are on the canvas, which the Design names for heights; the drawer has no viewer form, since viewers get no block controls. (d) Crop on the canvas has eight pointer handles; the drawer's fields are the keyboard path. (e) The deck list reads once announced changes pause for 1 s, shows `Refreshing decks…` only after 1 s, makes no announcement (§14.2 has no rows for its actions) and moves focus to the copy's Open after Copy. (f) Export runs live at workspace level, so an export continues and announces its end while the drawer shows something else; editors can delete a past export after an inline confirmation (the route exists; the Design lists only Open and Download). (g) Picker previews use the slide's Evidence image reader, with Exif dropped. (h) Presenting is a layer in `document.body` taken full screen; leaving full screen ends it. (i) New selectors `past-exports`, `block-open`, `refusal`, the block action `crop` and `reportBuilderStarterTestId`; the unused `picker-search` is removed. Lists written before the workspace existed, found by the owner rows: the workbook startup test, the publication catalog test and `extensions.stateful.spec.ts`, which now also checks that neither the builder's code nor its diagram frame loads at startup. Follow-on G-4 added shared verified sources, crop grids and a selected bitmap. New covers apply immediately. Only previously shown overlap remains visible while a paint waits for permission. |
| 6 BW-6.8 | Browser tests, accessibility tests and visual goldens | DONE | BW-6.4 to BW-6.7 | Font manifest done (SU-17, adopted 2026-12-17): `FONT_MANIFEST.json` lists family `Liberation` (role `report-deck`, status `active_runtime`, owner `packages/slide-kit/src/fonts.ts`); the font bundle check requires the owner to name every file literally and refuses the files in `fonts.css`, with two new fixture cases and catalog rows; the kit's face table names whole file names (its CSS output is byte-identical); NOTICE.fonts.md and the visual renderer profile follow (`c47e7d7e…`). Blocked in part: the visual baseline fails one pre-existing row, `module.workbook.visual.capture_inspector_details_relationships_evidence_a56cae74ea` (History shows five items, the normalization expects four; the row last passed 2026-12-09 and Revisions iteration 3, 0f44dc697, reworked History display and Mention creation). `make browser-e2e-visual-update` promotes nothing unless every group passes, so builder goldens wait for that fix, proposed as its own session. Bundle measured 2026-12-17: the same `vite build` of HEAD 73f1c06b3 and of the working tree, initial load (index.html entry, its static imports and `fonts.css`) gzip -9, grows 533,120 to 536,805 bytes (+3,685, under the 5,120 budget) for the whole uncommitted effort; the one builder file in it is the 220-byte sign-out cleanup; Mermaid appears only in `assets/report-builder/diagram-frame.html`. Browser rows done 2026-12-17: `apps/web/e2e/report-builder.spec.ts` with helpers under `e2e/support/reportBuilder/` and four `module.reportcomposition.browser` rows (five-slide deck to one PDF, opened, downloaded and listed; an edit kept across a lost connection and a reload, and a reload during a save; two analysts merged by slide with Conflict and Keep mine; the diagram frame reaches no network and a reloaded frame's text is never drawn again); the Job ownership fixture admits deck export Jobs. All four pass in run 20261217T153303Z-p37169 (`make test-slice OWNER=module.reportcomposition`). They found three product defects, all fixed: (1) the workspace put the workbook status strip, with More views, above the work area, so the upward menu ran under the top bar; it is now the last grid row, as on every workbook surface. (2) The shell hands a new `onAuthorizationDenied` on each render, so the builder's services changed on every shell render; the picker and export lists read again each time, and the shell's pointer-down render replaced the picker item mid-click, losing the click. `useLatestDenialReport` keeps one report that reaches the shell's latest; `ExportPanel`'s local workaround is gone; new unit row `builder_services_keep_one_denial_report_across_s_0e565f68be`. (3) The kit draws an empty automatic row zero high, as the export prints it, so its column controls had no area and an empty column could not be chosen by pointer; each column control now covers its share of the row's band, to the next row or the body's end (asserted in the registered overlay test). The agent's 60-slide typing measurement is held out of the tree pending the measurement decision. Accessibility row done 2026-12-17: `apps/web/e2e/report-builder.a11y.spec.ts`, row `module.reportcomposition.accessibility.report_builder_keyboard_paths_focus_return_annou_8bdd86d876`, passes in run 20261217T154402Z-p67598. It covers named controls, the Tab order, contrast and 200% reflow on the deck list and open deck; the create dialog's focus trap and Escape; slide order, a block move to the next column and a column width from buttons; the drawer opening from the keyboard and returning focus; the crop from its fields; and presenting by key with focus returned to Present. It found a fourth defect, fixed: save-state announcements (`Syncing changes`, `Saved`) shared the actions' polite region, so a save right after a move replaced `Slide 2 of 3`. The save state now has its own polite region (`report-builder-save-announcement`) outside the subtree that goes inert while presenting; Conflict stays assertive. Its image block builder moved into `e2e/support/reportBuilder/decks.ts` beside the text and diagram builders. Visual spec written 2026-12-17: `apps/web/e2e/report-builder.visual.spec.ts` captures the deck list, an open deck with text and a screenshot, and the diagram drawer at 1440 by 900; row `module.reportcomposition.visual.capture_report_builder_deck_list_open_deck_and_d_64c3e50c5b` (explicit only), fixture `visual.fixture.report_builder_workspace_states`, and normalization rules and bindings for the three captures. Product support: the deck row's change time and the export time carry `data-generated-metadata` markers, and the slide view marks its host `data-slide-state` `drawing` or `drawn` (fonts settled, no diagram waiting for newer text, every image answered and decoded), so a capture waits for a finished slide. Run 20261217T155008Z-p76279 passes every check before comparison and fails only for the three missing goldens. Reviewing the three candidates (update run 20261217T155111Z-p80644, which promotes nothing while the inspector row fails) found two product defects, both fixed. First, Mermaid 12.2.0 wraps flowchart and state labels at 120 px and splits a single word wider than that by characters, so at the deck's 23 px `Workstation` printed as `Workstatio` and `n`, and a host name in four pieces; the deck profile now sets `wrappingWidth` to `Number.POSITIVE_INFINITY` for both, so a box label breaks only at `<br>` (REQ-RC-112 leaves this to the kit). Mermaid gives arrow labels no setting (a fixed 200 px, about 17 characters, which every IPv4 address fits); the analyst guide says so. A kit test in the drawing row pins it, and a mutation run without the setting failed. Second, the drawer's drawing and the image controls' preview were empty: `oneBlockSlide` gave the block a share of the height but left its row automatic, and an automatic row with only a share block is 0 px high. The row now takes a share too. The browser helpers check the drawing's own box, because a label's box is non-empty even inside a 0 px drawing; the image preview has the selector `image-drawing`. With both views now drawing, test d failed: a stress run (`make test-stress`, eight repetitions, temporary logging) showed the frame answering the text that started its reload before the new document loaded, so the guard showed that drawing and refused the next text. The guard now refuses every text a navigated frame was asked to draw and tells each view, which withdraws any drawing of one (`DiagramFrame.refused` and `onRefusal`); SU-20 drafts the matching REQ-04-046e wording for the Phase 6 review. Left open: Reporting's release profile has the same 120 px wrap at 16 px, but its output is pinned byte for byte, so generated reports are unchanged; the Navigation API could cancel a frame's navigation before any request, but not every browser has it, so the guard does not rely on it. The Report Composition slice then passed 60 of 60 rows (run 20261217T184432Z-p20916), and test d passed 8 of 8 under CPU load (stress run 20261217T184632Z-p40144), where it had failed 8 of 8. The second visual update (run 20261217T185440Z-p79782) shows both fixes; its review also found the block drawer repeating the drawer heading ("Diagram block" twice), so `BlockDrawer` no longer prints the kind and its test checks that it does not. Still blocked by the pre-existing inspector row (`module.workbook.visual.capture_inspector_details_relationships_evidence_a56cae74ea`: History shows 5 entries where its normalization expects 4, since Revisions iteration 3 reworked History in 0f44dc697): the update promotes nothing while it fails, and `make source-check CHECK=schema` fails too, because each normalization binding must name a golden in the golden manifest. Resolved on 2026-12-17: the fifth History entry is correct. Since Revisions iteration 3 (0f44dc697) every Mention a write creates records its own create mutation (Core 02 Mention history), so a Timeline row created with a host Mention shows "Mention added" beside "Created". The inspector's four captures raise their nine per-entry counts by one (36 values in `tools/frontend_visual_normalization.json`); no inspector golden changes. A count mismatch now names every disagreeing rule in one error (`metadataNormalization.ts`). The golden update (run 20261217T192025Z-p96963) passed 46 of 46 rows and added the deck list, open deck and diagram drawer goldens, reviewed; two ordinary `make browser-e2e SUITE=visual` runs passed (20261217T192348Z-p14070, 20261217T192716Z-p32343). `make source-check CHECK=schema` then needed `internal/modules/reportcomposition/testsupport` in `tools/test_support_inventory.json` (BW-6.9's provider) and a regeneration after Biome reformatted the typing contract renderer; `CHECK=generated`, `schema` and `catalog` pass. `make frontend-fallow-static` fails on its `health` report as it did before this effort (95 findings on 2026-12-08, 97 now; the dead-code report passes). Its dead-code report named 17 builder exports that only their own module used; they are no longer exported, the drawer's test support takes the shared incident and account identifiers from `deckModelTestSupport`, and the unused `reportCompositionsRoute` constant is gone (builder unit tests 139 and 177 pass, `lint CHECK=types` and `frontend` pass). What it still names is used where it cannot see: `drawDeckPage` (imported by the generated Slidev page), `DeckController.subscribe` and `retryNow` (member access), the typing contract renderer and its proof test (a generator and a test entry, as for Evidence), and the renderer's `@cartulary/slide-kit` dev dependency (declared for the test planner in BW-5). |
| 6 BW-6.9 | Typing measurement for AC-693 (SU-18, SU-19) | DONE | BW-6.8 | Built on the Evidence inspector's pattern. Fixture: profile `report_deck_60_snapshot_v1` (fixture `cartulary.perf.report_deck_60.v1`) with four contributions in order: `auth.foreground_analyst.v1`, `incidents.report_deck_workspace.v1` (incident key `AC693-PERF-20260405`), `reportcomposition.deck_60.v1` and `collaboration.fixture_publications.v1`; its builder policy entry; production dispatch before the record owners are built (`report_deck.go`, with a validator that checks the stored deck's digest, draft version and 60 slides in SQL). Report Composition's `PerformanceFixtureContribution` creates the deck through the create route's body admission and mutation, so it is receipted and announced like any created deck; the provider in `reportcomposition/testsupport/performancefixture` builds the 60 slides from the contract's numbers. No harness schema closes the contributor owners, so no Testing Harness change. Contract `contracts/performance/ac693.v1.json` with its own schema `cartulary.performance_report_builder_typing_contract.v1` (the interaction contract schema is Timeline-only), rendered to `packages/ui-contracts/src/generated/report-builder-typing-contract.ts` by `report-builder-typing-contract.mjs`. The canvas editor marks `cartulary.report_builder.typing_ack_accepted` for an `x` typed at the end outside composition (`typingAcknowledgement.ts`, unit-tested against the contract's mark) and gained the selector `canvas-text-editor`; the measurement spec `apps/web/e2e/measurement/report-builder-typing.spec.ts` marks the paint after two consecutive frames inside the slide's frame. Harness: adapter `report-builder-typing.mjs` and proof test `test-report-builder-typing-proof.mjs` in `harness.browser_assurance_contract`; catalog row `module.reportcomposition.measurement.report_builder_typing_ack` (explicit only) with verification `module.reportcomposition.verification.typing_measurement`. `make generate`, `source-check CHECK=generated` and `CHECK=catalog` pass; `CHECK=schema` fails only on the BW-6.8 golden binding. Measured on run 20261217T191323Z-p77700 (`make test-slice OWNER=module.reportcomposition ROWS=module.reportcomposition.measurement.report_builder_typing_ack`, profile `browser_measurement_quiet`, host up 6 days, no other harness run): the fixture built once, 100 measured keys after one warm-up, p50 29.8 ms and p95 30.2 ms against 100 ms, aggregate `qualified`, outcome `passed`; the first run measured the same (p95 30.3 ms) but failed its cleanup because the spec closed a context the browser scope owns. Mutation runs: without the product mark the measurement times out ("typed x never painted") and the canvas unit test fails; without the seed check the Go contract test's `seed` subtest fails. Also passing: the Report Composition slice (60 rows), the selector row, `harness.browser.unit.source_owner_contribution_assembler`, `harness.browser.behavior.artifact_assurance` (the assurance contract with the new proof test), and `make lint` CHECK=types, frontend, frontend-boundary, scripts, go and backend-boundary. |
| 6 Guide | The analyst guide in `docs/user_guides/` | DONE | BW-6.7 | `docs/user_guides/report_builder_analyst_guide.md`, written from the builder's code and Report Composition 2.0.0: decks, slides, diagrams, screenshots, saving and conflicts, presenting, export, generated reports and limits. Phase 7 adds the visual editor and record dragging (BW-9.6 finishes it). |
| 6 Review | The maintainer builds a deck from a real or realistic incident | IN PROGRESS | BW-6.8 | First comment, 2026-12-17: "The builder is not good. Too much space is wasted on things around the slides as opposed to the slides themselves. The builder should be slide-centric. Use PowerPoint as an example." BW-6.10 answers it; the review continues on the reworked screen. |
| 6 BW-6.10 | Slide-centric open deck, after PowerPoint | DONE (pending the review) | Review | Reopens Phase 6 before Phase 7 (paused; nothing of it was built). Measured on the BW-6.8 goldens at 1440 by 900: the slide got 760 by 428 of the 1,220 by 768 between the shell bars (35% of the area); a canvas toolbar, three rows of block, column and row buttons and a 90 px notes box took the rest, and the slide list showed titles only. Design, within Design §13.2 as adopted (four regions, notes below the canvas, drawer beside it): (1) one deck band (Decks, title, save state, Undo, Redo, Present, Export PDF) and one ribbon row (Slide menu, Text, Diagram, Image, Format, Block, Column and Row menus, a height choice, steps); the slide editor puts its tools in the ribbon through a portal, so its state stays where it is; (2) the slide list becomes a rail of thumbnails drawn by the slide kit, numbered, with New slide and the starter choice at its top, drag to reorder, and the same Slide menu on right-click or the context-menu key; (3) the canvas fits the slide to everything left between the rail, the drawer and a two-line notes box that grows while focused; (4) every keyboard path stays, as menu items with the same test ids; (5) thumbnails draw only once scrolled into view and follow edits after a pause, take diagram drawings from a cache in the frame wrapper and images from a session store the canvas refreshes, so they add no Evidence read and do not slow typing. Built (2026-12-17): `MenuButton.tsx` (menu button and context menu on the shell's overlay navigation; unavailable items are announced and skipped by the arrows); `OpenDeck.tsx` ribbon (New slide, Starter slide, Slide menu, the canvas tools through a portal, refusals at its end); `SlideList.tsx` thumbnail rail (Up and Down between slides, Ctrl+Up and Ctrl+Down to reorder, a context menu with New slide and the Slide menu's items, the selected thumbnail kept in view); `canvasToolbar.tsx` `CanvasTools` (Text, Diagram, Image; Block, Column and Row menus with the same test ids as the buttons they replace; Block or Row height; Edit block; steps); choosing a selected diagram or image again opens its drawer; notes are two lines until focused; the drawer is 340 px. The thumbnail layer (subagent, reviewed): `diagramDrawingCache.ts` (256 settled drawings keyed by block, text, positions and reveals, answered in queue order; a navigated frame's texts are forgotten), `slideImageStore.ts` (one read per image shared by every view, kept PNGs up to 96 MiB, a record withheld for one block drops its other shown images, nothing persisted, closed with the builder), `SlideView` thumbnail mode (draws once first in view, follows changes after 300 ms, never reports). Selectors added: `ribbon`, `slide-menu`, `slide-context-menu`, `block-menu`, `column-menu`, `row-menu`. Design §13.2 wording for the ribbon and the rail's actions is SU-21, adopted 2026-12-17 (Design 0.8.1). Checks: builder unit tests 151 browser-unit and 178 node-unit pass, every title cataloged (two new node rows); tsc app and e2e clean; `make lint` CHECK=types, frontend, frontend-boundary (one import cycle between the drawing cache and the frame, fixed by making the cache generic) and scripts pass; `make generate` and `source-check` CHECK=generated, schema and catalog pass; `make test-slice OWNER=module.reportcomposition` 62 of 62 (run 20261217T212533Z-p26744), the keyboard accessibility walk included; the AC-693 typing measurement 100 samples, p50 29.8 ms, p95 30.3 ms against 100 ms (run 20261217T212726Z-p44626), unchanged with thumbnails; `make browser-e2e-visual-update` 46 of 46 (run 20261217T212758Z-p49497 failed first on a wrong slide id in the capture's new thumbnail wait, fixed): the open deck and diagram drawer goldens changed, the deck list did not; one ordinary `make browser-e2e SUITE=visual` passed (run 20261217T213514Z-p82601). Result at 1440 by 900: the slide is 1186 by 667 (was 760 by 428), about 2.4 times the area. Observed once in ten full builder browser-unit runs and not caused by this row: the screenshot picker test "reads a preview only once its item scrolls into view…" timed out under a cold first run. |
| 7 Easier drawing | BW-7.1 to BW-7.5 | DONE | Phase 6 | Started 2026-12-17 at the maintainer's request while the Phase 6 review continues. BW-7.5 finding: the query route searches text only on Notes (`note.full_text`; Timeline, Evidence and Findings have no text filter, Hosts and Identities filter only states by prefix) and no schema filters by `record_id`; the only batch read by ID is Evidence metadata, which fails on one missing ID. SU-12 and SU-22 adopted 2026-12-17; Phase 8's design moves to SU-23. |
| 7 Spec | SU-12 (Design 0.9.0, Report Composition 2.2.0, Core 04 REQ-04-046e) and SU-22 (Core 01 REQ-01-719 and REQ-01-720, Core 04 AC-694 and AC-695) | DONE | None | Adopted and applied 2026-12-17, recorded in Appendix J. `make lint-markdown` passes. |
| 7 BW-7.1 | Flowchart reader and writer in the slide kit, keeping the original text | DONE | None | Done 2026-12-17 by a subagent, reviewed. `packages/slide-kit/src/`: `flowchart-text.ts` (lexer, statement tree, reader and printer; `readFlowchart` gives the chart or the first line it cannot read with `not_flowchart`, `unread_statement`, `unread_label` or `unread_id`, never a guess), `flowchart-label.ts` (labels decoded as Mermaid 12.2 shows them: `#…;` codes, `<br>`, its HTML cleaning, markdown strings; `writableLabel`, `writtenLabel`), `flowchart-palette.ts` (deck colors as palette classes recognized by their styles, never by name), `flowchart-model.ts` (Mermaid db to model, first disagreement), `flowchart-edit.ts` (14 edit kinds, each changing only the statements naming what it edits plus new lines; `add_arrow` appends with an `id@`; `delete_box` takes its arrows; `linkStyle` indexes follow their arrows; new IDs `n`/`e`/`g` + number). `slide.ts` exports `ink`, `tint`, `paper` and `slideText` (style output unchanged). The test-only chart generator lives in `packages/slide-kit/test-support/` so the renderer's runtime copy of `src` never holds it. Tests: `flowchart-text.test.ts` (1,000 generated charts printed back byte for byte; refusals at their lines), `flowchart-edit.test.ts` (every edit kind on 300 charts changes only its lines; hostile labels; linkStyle; palette; 4.5:1 contrast), `flowchart-mermaid.test.ts` in Chromium (reader equals Mermaid's db on 300 charts, each edit's change in Mermaid's own model, palette inks in the passive SVG, the incident map built by edits alone draws byte-identical to the hand-written one). Agent checks beyond the catalog: 2,900 charts agree with Mermaid in Chromium, 4,000 more through the edit checks. Follow-on G-2 and G-3 added the full HTML reference table, pinned both layout engines and removed the failure allowance. The reported ELK failure did not recur on the pinned build. |
| 7 BW-7.5 | Text and record-ID predicates in the workbook query (SU-22) | DONE | Spec | Done 2026-12-17. Six view schemas declare `<prefix>.full_text` and `<prefix>.record_id`; contract validation holds one rule table for the three synthetic predicates (`related_record`, `full_text`, `record_id`); `viewschema` owns the only table of text sources; `viewquery` decodes a record-ID set (1 to 100, canonical, coalesced). The query engine replaces the `note.full_text` special case with one declared predicate (row tokens `@>` query tokens, same meaning as before) and adds record-ID membership on every surface, Hosts and Identities included. The workbook Filters control and the Linked Records filter offer text search but not the record-ID predicate. Checks: `make generate`; rows `module.projections.query.compiled_surface_iteration3`, `module.workbook.catalog.related_record_predicate_public_contract_f2dbf9f70d` (AC-694 and AC-695 against PostgreSQL), `platform.viewquery.unit.decode_defaults_to_schema_meta_0c64ab2f71`, `platform.viewschema.unit.source_and_public_projection`, `harness.generated_artifacts.unit.decode_contract_rejects_duplicate_jsonmembers_005d1b3b94`, `web.workbook.regression.grid_controls_component_a104000002`; `OPERATION=harness.projection_sql_check`; `lint CHECK=backend-boundary`. Follow-on G-1 moved FQDN into the projection in migration 00057. |
| 7 BW-7.2 | Drawing editing on the canvas, with keyboard control | DONE | BW-7.1 | Groundwork done 2026-12-17: the slide kit returns where a flowchart's boxes, groups and arrows were drawn (`diagram-places.ts`, names and view-box units read from Mermaid's ids before conversion); the frame asks for them, the page reads only names and finite numbers within Table 9-A's limits (SU-12 C7), and the live view reports each diagram's places with the text they came from. Moving and arranging done 2026-12-17: choosing a selected flowchart again, or the ribbon's Edit drawing, starts drawing editing when the drawing on the slide is of the block's current content and has places; each box, group and arrow gets a focusable control over the drawing (`drawingGeometry.ts` fits the view box as the kit does; `DrawingOverlay.tsx`), keyed by the drawing's names so focus survives redraws; dragging a box shows an outline and places it by hand (`placeBox`, one change), an arrow key moves the focused box 10 drawing units and Shift 50, stepping from a placement not yet drawn; the ribbon shows Arrange automatically (`arrangeAutomatically`) and Done; Escape cancels a drag, else leaves and returns focus to the block; changes are announced (`Box moved`). Controls are named by box and group IDs until the reader gives labels. Waiting on BW-7.1 for the reader check, labels, add box, group, connect, label, shape, color, line and delete. Editing done 2026-12-17 on the BW-7.1 kit: `editor/drawingEdits.ts` (one `DrawingAction` → new text through `editFlowchart`, hand placements of removed boxes dropped, sources naming a removed box or arrow dropped and a new part's copied sources targeted at it, labels cleaned of end and doubled spaces, a refused change says why); ribbon `drawingTools.tsx` (Add box, Add group, Connect menu of the other boxes, Label, Shape, Color, Line, Delete; then Arrange automatically and Done); `DrawingOverlay` adds a connector per box (drag to another box adds an arrow, dashed line while dragging), in-place labels (Enter, F2, double-click; Enter, Escape or blur keep the text), focus that follows a part once it is drawn, and a two-box selection (click, Shift-click or Space; `aria-pressed`); a new box opens its label for typing; deleting a group ungroups; the drawer names the first unreadable flowchart line (`diagram-text-only`, no announcement); drawing editing ends when the text stops being readable. The label field takes focus once its part is drawn, so a new box's label opens after the redraw that shows it. Tests: `drawingEdits.node.test.ts` (4), `drawingGeometry.node.test.ts`, four `slide canvas drawing tools` tests in `SlideEditor.test.tsx`, the drawer's text-only note in `DiagramEditor.test.tsx`, and the browser row `module.reportcomposition.browser.builder_draws_a_flowchart_without_typing_mermaid_6509a0cdb0`: on a blank slide's new diagram, boxes renamed by Enter and double-click, a box added from the ribbon, one arrow by a connector drag and one from the Connect menu, a shape and a color from the ribbon; the saved text is exactly the expected six lines; Mailbox dragged by hand is drawn at `translate(x, y)` of its saved position; Arrange automatically empties the positions. Found while checking the exit (2026-12-18): REQ-RC-141's third rule, dropping the hand placement of a box the text no longer holds once the analyst leaves the text, was not built; now the drawer's text field does it on leaving, in the typing's undo step, with the boxes from the reader, or from the drawing when it is of that text, and keeps every placement while neither knows them (`dropGonePlacements`; DiagramEditor test, three mutation runs failed it). Arrow controls were opaque discs over the arrow's middle, where Mermaid draws its label; they are clear until pointed at or focused. Mutation runs failed the right tests: a connector drag that adds nothing (browser row and unit test), a label that is not committed, positions of removed boxes kept, a selection that never adds, the box not first on a drop, sources left untargeted. |
| 7 BW-7.3 | Incident panel, with the screenshot picker as its Screenshots view | DONE | BW-7.5 | Built 2026-12-17: `services/incidentRecordCatalog.ts` (search by `<prefix>.full_text`, read by `<prefix>.record_id`, Findings only when the surface is offered); the evidence catalog gains search and read by ID; `drawer/IncidentPanel.tsx` (kind, search after a 250 ms pause or Enter, compact rows with time or detail, Insert menu, drag, results announced as number and kind); the picker lists screenshots attached to the slide's events first under a heading (events from the slide's `timeline.*` sources, read through `timeline.attached_evidence_ids`); a ribbon Incident button; Insert image opens the panel on Screenshots and the panel stays open after an insertion. Unit tests pass (167 browser-unit, 189 node-unit); browser e2e waits for BW-7.5 on a real server. Browser test added 2026-12-17 and passing against the full stack (row `module.reportcomposition.browser.builder_incident_panel_finds_inserts_and_lists_s_08482dacca`): search by the text predicate, an event inserted from the Insert menu by keyboard, a host by a drop on the slide, a note, the slide event's screenshot listed first by the record-ID predicate while the search narrows the rest, and the saved `sources` digests. The first golden showed results cut to a few characters beside their time in the drawer's width; a result now takes the row's width in up to two lines, its time or detail below. |
| 7 BW-7.4 | Insert rules for each record type | DONE | BW-7.2, BW-7.3 | Text and image done 2026-12-17: a record becomes a text block (an event's time in bold before its synopsis, a note's title over its body, else the main text), with one `sources` entry per copied field whose `text_sha256` is the field as read; a screenshot becomes an image block with no `sources` entry (no text is copied; `evidence_record_id` names it). A drop on the canvas offers the same menu at the drop point, the insertion for the spot first. Record text is copied as typed; the text format has no escape, so `*`, backticks or `:badge[` forms in a record show as formatting (visible and editable). Drawing insertions done 2026-12-17: while a flowchart is drawn, "Add as box in the drawing" adds the record's one-line name as a box in the focused group, placed by hand at a drop point; for an event with two boxes selected, "Add as numbered arrow" (next number after the arrows labelled with whole numbers) and "Add as arrow with its text" run from the first box to the second; the box or arrow is the `target` of the record's `sources`; a drop on the drawing lists the box first. `setDiagram` takes the block's new `sources` in the same undo step. Tested in `OpenDeck.test.tsx` (`open deck drawing insertions`: the box first on a drop on the drawing and placed there, numbered and labelled arrows from the first selected box to the second) and through `drawingEdits` for the sources' targets. In the browser drawing row, an account dropped on the drawing becomes a box there and an event inserted from the keyboard becomes arrow `1` between the two selected boxes, each named in `sources` with its box or arrow. |
| 7 Exit | Phase 7 exit checks | DONE | BW-7.1 to BW-7.5 | Checked 2026-12-17 or 18. (1) 1,000 generated flowcharts read and printed back byte for byte: row `module.reportcomposition.unit.slide_kit_flowchart_text_reads_1_000_generated_f_5f1b0b5004`. (2) Only the expected lines differ for every visual action: every edit kind on 300 generated charts in `module.reportcomposition.unit.slide_kit_flowchart_edits_change_only_the_lines_e2a3eaaa79`, each change confirmed in Mermaid's own model by `module.reportcomposition.integration.slide_kit_flowchart_editing_in_chromium_reads_30_1125c6e106`; the browser drawing row checks the exact saved text after nine actions. (3) A hand-placed box exports within 1 px of where it was put: the kit draws a placed box at exactly `translate(x, y)` of its saved position (`slide_kit_drawing_in_chromium_is_passive_and_rep_6c470ce0a7`, and the browser drawing row on a box dragged in the builder), and Phase 5's exit showed every sandbox PDF page of the six shared decks, the hand-placed full map among them, lines up with the live drawing within 1 px. (4) The full map drawn without typing Mermaid: the Chromium row builds the Phase 0 incident map from a blank chart by edits alone and draws it byte-identical to the hand-written one; the browser drawing row drives the same tools through the builder from a blank slide. (5) Each record kind inserted by mouse and keyboard: the Insert menu and the drag are the same for every kind (`IncidentPanel.test.tsx`); the copy rules cover every kind (`recordInsertion.test.ts`); in the browser an event and a note go in by keyboard, a host and an account by a drop, a screenshot from the Screenshots view, and an account and an event as a box and a numbered arrow in a drawing; search and read by ID on all six surfaces are AC-694 and AC-695 against PostgreSQL. Report Composition owner slice: 71 of 71 rows pass. Goldens: `report-builder-drawing` and `report-builder-incident-panel` added, `report-builder-diagram-drawer` changed (the drawer no longer draws a copy); a second refresh changed only the first two, after the arrow controls and result rows were fixed; two ordinary visual passes then passed. Final checks 2026-12-18: the owner slice again (72 of 72 rows), `make generate`, `source-check` generated, schema and catalog, `lint` types, frontend, frontend-boundary and scripts, `frontend-fallow-static`, and the source ownership row. |
| 8 Extra help | BW-8.1 to BW-8.4 | DONE | Phase 7 | Started and done 2026-12-18; exit checks in row 8 Exit. SU-23 drafted at the end of [the drafts](report-builder-spec-drafts.md) and adopted 2026-12-18 with migration 00056. Reading the adopted text found three things: dimming has no member (A-10's exception); an image block is not tied to its file, so after Evidence's attach-blob replaces a record's file the crop, covers and marks of the old file are applied to the new one in the builder and the export (a K-8 gap: a cover can land on the wrong spot); and Timeline events record their hosts and accounts without a direction, so a drafted map cannot draw arrowheads without guessing. SU-23 adds `dimmed`, `dimmed_boxes` and `file_sha256` under a pre-release cutover (v2 and major `3` have not been released) with migration 00056, which needs the maintainer's approval. |
| 8 SU-23 | Adopt SU-23; migration 00056 | DONE | Maintainer | Design 0.10.0 and Report Composition 2.3.0. Migration 00056 removes every stored deck and deck export saved before the new members. |
| 8 BW-8.0 | Document members: `dimmed`, `dimmed_boxes`, `file_sha256`, 200 sources; slide-kit dimming at 40% and arrows hidden with their ends; export Job `file_changed`; migration 00056 | DONE | SU-23 | Done 2026-12-18. The Go decoder, the slide kit's reader, the OpenAPI schemas (three change-set fingerprints moved), the six v2 fixtures and every hand-built test deck carry the three members; the canonical fixture digest is now `4d4ef873…`. The kit fades a dimmed block, and dimmed boxes with the arrows they touch and the groups they fill, to 40% before conversion; an arrow is hidden while either end is hidden. The builder ties an image to its file: insert and Replace take the SHA-256 Evidence names for the record, a block whose file differs is withheld as `file_changed` (carrying the new digest for BW-8.3), a record with no named digest as `file_unverified`, and read bytes that do not match the named digest as `evidence_inconsistent`; the export Job fails a changed file with `file_changed`. Migration 00056 refuses while an export Job is unfinished and otherwise deletes every deck, export, chunk, frozen input and deck-route receipt; a one-off probe proved both paths and that neither Up nor Down changes the schema. Checks: Report Composition slice 72 of 72, database migrations slice, source-ownership row, `make generate`, source checks `generated`, `schema` and `catalog`, lints `types`, `frontend`, `frontend-boundary`, `scripts` and `go`, `make frontend-fallow-static`; six kit mutations each failed a new test. |
| 8 BW-8.1 | Map drafting from selected events (REQ-RC-143), in the browser, with no guessing; `Arrowhead at the start` in the line tool | DONE | BW-8.0 | Done 2026-12-18. The record catalog reads an event's `timeline.activity_sort_ts` and its ends, the resolved items of `timeline.host_refs` then `timeline.identity_refs`, each record once. `drawer/eventMap.ts` drafts the `Event map` slide: ends as round boxes in order of first appearance labelled with the reference's display text, a two-ended event as a numbered line without arrowheads, any other event as a numbered circle joined to its ends, and a small-text key continued past a block's limits; every box, line and circle has a `sources` entry for its record (a host's or account's title field, an event's synopsis field) and the key's entries have `target` `null`. Events are ordered by sort time to the nanosecond across zones, untimed last, ties by record ID. The Events view has a checkbox per result, `Select all shown` and `Draft map`, a selection kept across searches and kinds, and past 50 events a further checkbox stays listed with `aria-disabled` and announces the limit. `Draft map` reads the events and their hosts and accounts afresh (one request per kind for each 100), refuses past 50 events or 150 boxes naming the limit, leaves out events no longer in the incident and says so, inserts after the selected slide and selects it. The slide kit's `set_arrow_style` gains `reverse`, which writes the arrow from its `to` box to its `from` box in place, keeping its ID, label and index; the Line menu offers the end, the start, both and none. Exit 1 and 2 checked by a thirty-event unit test (five selection orders) and a browser test through the stack; mutations failed each new test except one, an `item_kind` check no served input can reach. Checks: Report Composition slice, the selector row, source-ownership row, `make generate`, source checks, four lints, Fallow (one finding fixed: an export only its file used). |
| 8 BW-8.2 | Step controls for blocks, marks, boxes and arrows; multi-selection in drawing editing; Dim and `Copy slide and dim the rest` | DONE | BW-8.0 | Done 2026-12-18, marks excepted (their Step comes with the marks, BW-8.4); Present and the per-step PDF agreeing is a Phase 8 exit check. The ribbon's Step menu offers `Always shown` and steps 1 to one past the slide's last (at most 20), the current one checked as a radio item; Dim is a pressed toggle; both act on the selected block, or in drawing editing on the selection, a group counting as its boxes. Choosing a step shows the slide at that step. Drawing selection (`editor/drawingSelection.ts`): click alone, Shift-click or Space to toggle, any number of boxes, groups and arrows in order, an arrow bringing its two ends, held with its ends so a changed text never makes it another arrow; Connect first offers an arrow from the first selected box to the second, and the Incident panel uses the first two. A step for an arrow without an ID first names it: the slide kit's new `name_arrows` edit gives each the lowest free `e` ID in place (a shared link is written anew once), and the new text and reveals are one undo step; each name sits in one reveal, entries ordered by step with names in UTF-8 order, an emptied entry dropped. `Copy slide and dim the rest` is in the Slide menu and the thumbnail menu: every block of the copy but the selected one is dimmed and, in drawing editing with a selection, the flowchart dims exactly its unselected boxes. Step numbers (`editor/stepBadges.ts`) sit beside stepped blocks, boxes and arrows as builder controls, never drawn into the slide; controls' accessible names carry `from step N` and `dimmed`. `ToolButton` moved to its own module so the step tools import no cycle. Tests: model, selection, editor and deck tests plus the kit's 300-chart and Chromium checks cover `name_arrows`; 18 mutations each failed a test. Checks: Report Composition slice, selector and ownership rows, `make generate`, three source checks, four lints, Fallow (two exports made private). |
| 8 BW-8.3 | Change checks when a deck opens, one batch per record kind; markers, `Update` and `Keep mine`; `Use the new file` for a replaced screenshot | DONE | BW-8.0 | When a deck first shows, `deck/useRecordChecks.ts` reads every record its entries name through SU-22's record-ID predicate, one request per kind for each 100 records (`deck/recordChecks.ts`), and keeps the digest of each named field's text now; the Incident panel's record catalog now carries each copied field's text. Changed blocks follow the live document, so `Keep mine`, `Update` and Undo show or clear an offer with no new read. Only entries the deck held when it opened are checked; a record whose read fails is not offered. Editors see a `!` marker at the block's corner and beside the slide's thumbnail (accessible name `Changed in the incident`, caution border), and with the block selected a `Changed in the incident` ribbon menu (`editor/ChangedMenu.tsx`). `Update` replaces a text block that one record alone filled with the copy the Incident panel would insert now (its entries replaced by that copy's), or relabels a box or arrow named by `target` unless its label is a number; it is offered only where it changes the block, which SU-24 (drafted, awaiting adoption) writes into REQ-RC-106. `Keep mine` takes the current digests, or drops a deleted record's entries. A replaced screenshot file shows `Use the new file` on the block and in the drawer, which sets `file_sha256` and keeps crop, covers and marks. Tests: `recordChecks.node.test.ts` (4), OpenDeck, SlideEditor and ImageControls cases, and browser fixtures RC-FIX-120 (two records, Keep mine, reopen, change, Update, deleted note) and RC-FIX-121 (file replaced through attach-blob, export fails naming the replaced file, `Use the new file` keeps the cover); 15 of 15 mutations fail a test. Review removed the canvas marker's and button's own editor check, since viewers get no canvas overlay. Checks: `make generate`; lint types, frontend, frontend-boundary and scripts; source-check generated, schema and catalog; Report Composition slice 78 of 78; selector and ownership rows; Fallow (after making `changeItems` private). The services README now lists Phase 7's record catalog. |
| 8 BW-8.4 | Image marks and covers drawn on the canvas, with keyboard paths | DONE | BW-8.0 | Done 2026-12-18. With an image selected, the ribbon offers Highlight, Arrow, Label and Cover: a drag across the picture draws one (an arrow points the way it is drawn), a click adds one of a quarter of the picture there, and a keyboard press adds one, focused, in the middle. Each mark and cover is a focusable control on the canvas that moves and resizes by pointer (the handle at its far corner, an arrow's end) and by arrow keys (a hundredth of the image's longer side, ten times with Shift, Alt to resize), is removed with Delete, and returns to the block with Escape; Escape cancels a drag. A new label opens for its words; Enter, F2 or a double-click edits them. Color and Step act on the selected mark, and Step shows the slide at the mark's step; a mark of a later step than the one shown has a dashed outline. Every edit is announced. `setImageMarks` refuses a 51st mark and a label without words. While an image's pixels are drawn again after a change to its covers or marks, its picture keeps its place, so the selected control stays and keeps focus. Fixed a BW-8.2 slip: choosing Step 1 showed the view before step 1; the step control now names its views `Start`, then `Step 1 of N`, and a chosen step shows the view where the content appears. Checks: builder browser-unit 182/182 and node-unit 212/212 (including `imageParts.node.test.ts` and the picture kept while redrawn); 16 of 16 mutations caught. The Phase 4 covered-pixel test runs through the screen as browser row `module.reportcomposition.browser.report_builder_covers_a_screenshot_s_secret_draw_8ed28a8289`: the Cover tool drawn over a secret-coloured area removes its pixels from the builder's picture and from every image of the exported PDF (read with a new `pdfRGBImages` that accepts Chromium's ICC-profiled RGB), and a see-through cover makes it fail. `make generate`, lint types/frontend/frontend-boundary/scripts, source-check generated/schema/catalog, the Report Composition slice (80 rows), the selector and ownership rows and Fallow pass. |
| 8 Exit | Phase 8 exit checks | DONE | BW-8.1 to BW-8.4 | Done 2026-12-18. Each exit item has a passing check. Thirty events (RC-FIX-119): the browser row in which an analyst ticks thirty events, and the event map unit test over shuffled orders, which also proves that the same selection gives the same draft. Steps in `Present` and the PDF (RC-FIX-122): a new browser row (`..._8af3548609`) reads the words `Present` shows at each step and each page's text through a ToUnicode reader in `e2e/support/reportBuilder/pdf.ts`; a mutation that shows `Present` one step off is caught. Record changes (RC-FIX-120) and the replaced file (RC-FIX-121) have browser rows; the dimmed copy (RC-FIX-123) is covered by `OpenDeck.test.tsx` and the kit's drawing test. Covered pixels through the screen: a new browser row (`..._8ed28a8289`) draws a cover with the Cover tool and finds none of the secret's pixels in the builder's picture or in any PDF image; a see-through cover mutation is caught. Visual: a new capture, `report-builder-image-marks`; the update (run `20261218T041224Z-p68426`) changed only the six builder goldens, all new in this effort, and the manifest, and two ordinary passes passed 51 of 51 (`20261218T041547Z-p85551`, `20261218T041914Z-p6241`). The four earlier builder captures changed only by Phase 8's ribbon tools (`Step`, `Dim`) and the Incident panel's checkboxes, `Select all shown` and `Draft map`. Reporting's 13 renderer rows pass (`20261218T042219Z-p22185`), since the kit changed in BW-8.0. Chain: `make generate`, `lint` types, frontend, frontend-boundary and scripts, `source-check` generated, schema and catalog, the Report Composition slice 81 of 81 (`20261218T042509Z-p36928`), the selector and ownership rows, and Fallow. Builder unit tests: 180 browser and 211 Node. The visual check found two BW-8.4 bugs, both fixed. (a) The marks overlay focused its requested part on every render, taking focus from the ribbon; it now honours a request once. (b) A cover change reads the image again, and in a block of automatic height the picture vanished while it was read: the controls unmounted, focus dropped, quick key moves were lost and the image blinked on each nudge. The slide view now keeps the last pixels of the same record, file and crop with the new covers painted over them in black until the new pixels arrive, so the slide is never less covered than the deck (REQ-RC-122); it drops them at once when the store withdraws that record. This replaces the narrower `withRedrawnPictures` guard, now removed. Part moves now apply to the image as it is when they land (`shiftPart`), so quick presses add up. Five mutations of these fixes are caught. |
| 9 Restore | BW-9.3 | DONE | All | A restored incident reopens its deck, shows its screenshot with the secret covered (`restore.spec.ts`, fixture `deck_seed.go`), keeps its export byte for byte, and a new export equals it. The browser fixture renders with the synthetic `reportingfixture.Runtime`: its browser unit runs in a Landlock domain, where the kernel refuses the render sandbox; that the installed renderer gives one PDF for one document and its images is the Phase 5 sandbox rows' proof. New Go test `TestCompositionDecksSurviveRestore_Integration` (row `..._decks_and_exports_survive_backup_and_restore_e248a41359`) restores a deck and an export in process. Found and fixed F-02 (any server holding a deck export Job could not start again) and a harness defect: `support/jobs/ownership.ts` polled every owned Job at the ordinary deployment, so a Job admitted on another origin never settled; it now polls the admitting origin. Runs: restore row passed (20261218T053540Z-p21190); Go restore and export lifecycle rows passed (20261218T053245Z-p12558); Reporting inventory row passed (20261218T053305Z-p13834); with the F-02 fix reverted the Go restore test fails with the start-up error (mutation); harness cleanup unit tests 31 of 31. |
| 9 Handoff | BW-9.1, BW-9.2, BW-9.4 to BW-9.6 | DONE | All | Done 2026-12-18. BW-9.1 and BW-9.2: findings F-01 to F-37 under Phase 9; F-33 was finished after Phase 9 closed (§14). SU-25 and SU-26 carry their specification parts. BW-9.4: the first `make check` (`20261218T062804Z-p69058`) passed 2,068 of 2,069 rows; its two failed units became F-34 (OpenTelemetry boundary) and F-35 (error-code policy). After their fixes and SU-26, `make check` (`20261218T132619Z-p43354`) passed 2,069 of 2,069. The first `release-check` (`20261218T133349Z-p82729`) failed 2 of 7 rows on defects that predate this effort, F-36 (benchmark-claim checker) and F-37 (PostgreSQL health check). After their fixes, `make check` (`20261218T140054Z-p95310`, 2,069 of 2,069) and `release-check` (`20261218T140220Z-p11119`, 7 of 7) passed on the same tree, source digest `sha256:80354d0d3f0f…`. BW-9.5: the design draft was removed and Fallow passes. BW-9.6: the analyst guide follows Report Composition 2.4.0. Phase 9's exit holds except for row 6 Review, which waits for the maintainer. The [follow-on tracker](report-builder-follow-on-remediation-tracker.md) closes G-1 through G-8. Reporting retains its 120 px wrap. The builder does not rely on the Navigation API. |

When a phase starts, replace its row with one row per work item.

## 13. From the design draft to this plan

The design draft was removed in BW-9.5 (2026-12-18). Each of its parts lives in
the rows below and, through them, in the adopted specifications.

| Draft | Where it is planned |
| --- | --- |
| Starter decks and slide starters | BR-6.3 |
| Diagram editor, boxes moved by hand | BR-7.1, BR-7.2 |
| Mermaid text edited directly | BR-6.8 |
| Drag in incident data | BR-7.6 to BR-7.8 |
| Screenshots, attached ones first | BR-6.9, BR-7.9 |
| Crop, resize, highlight and cover | BR-6.6, BR-6.10, BR-8.7, BR-8.8 |
| Reveal steps, copy and dim | BR-8.3, BR-8.4 |
| Columns, sizes and order | BR-6.6 |
| Live view | BR-6.8, A-4 |
| Present, and export to PDF | BR-6.12, BR-6.13, Phase 5 |
| Drafted first map | BR-8.1, BR-8.2 |
| `Update` or `Keep mine` | BR-8.5, BR-8.6 |
| Small-text warning and offer to split | §4.4, BW-6.5 |
| The few fixed limits | §4.9 |
| Open: keeping the editor and the text in step | Settled by A-5 |
| Open: snapshot or live incident | Settled by A-3, to confirm in Q3 |
| Open: data format and owner wording | §4.3 and Phase 1 |

## 14. Session handoff log

Add one row per session, newest last.

| Date | Done | Next | Notes |
| --- | --- | --- | --- |
| 2026-12-16 | Design draft, sample slides and this tracker. No product file changed and no product test was run. | Maintainer answers Q1 and gives the go-ahead for Phase 0 | `make lint-markdown` is the only check run. The sample slides were made outside the product's renderer. |
| 2026-12-16 | Q1 answered: replace the composition document and take decks out of the release flow (S-12) | Maintainer gives the go-ahead for Phase 0 | Q2, the three migrations, is still open and is needed by Phase 3. |
| 2026-12-16 | Plan reviewed against the code at `73f1c06b3`. Added §3.4 (how each gap is closed) and §3.5 (corrections R-1 to R-4). New gap G-12. Phase 2 now needs migration 00053, so Q2 covers four migrations. | Phase 0 | Maintainer asked for execution of the whole tracker; that is the Phase 0 go-ahead. Spec adoption (§7) and Q2 still need the maintainer. |
| 2026-12-16 | Phase 0 done in a scratch folder with the renderer's pinned packages; results in §3.3. The design samples became the test deck. Plan changes: rows of columns, image badges, marks on diagrams, inline items, the sample Mermaid profile, the deck SVG list, a network-free drawing frame, a 10 px small-text warning, Q12 answered and Q13 added. | Phase 1 | The scratch code is in this session's scratchpad (`phase0/`), which a reboot may clear; §3.3 records everything Phase 5 needs. Corrections: BR-0.4 could not run in the installed sandbox (moved to Phase 5). No product file changed. |
| 2026-12-16 | Phase 1 drafted: SU-1 in `report-composition-nlspec-2.0.0-draft.md`, SU-2 to SU-11 in `report-builder-spec-drafts.md`, BW-1.5 sweep clean. Corrections R-5 (images through Evidence previews, no image route or store; Q2 is now three migrations) and R-6 (generated reports take one versioned step). Decisions taken while drafting: SU-3 takes `snapshot_reporting` major 2 and SU-8 major 3; deck invalidation kind `snapshot_reporting.report_composition`; HTML in diagram labels is drawn as typed; releases recorded before R-6 are checked by digest only, and portable import refuses them; Report Composition 2.1.0 declares the workspace in Phase 6. | BW-1.6: maintainer adopts units and answers Q2 | Only `make lint-markdown` was run. The drafts files are outside that lint's scope. Four agents drafted SU-2 and SU-4 to SU-11 from briefs; every report was reviewed and its open points settled here. |
| 2026-12-16 | Phase 1 done. The maintainer adopted SU-1 to SU-11 and SU-13 and authorized migrations 00053 to 00055. Four agents applied the units, one writer per document. Report Composition 2.0.0 replaced 1.6.0 whole. Two application slips were corrected: REQ-RPT-041a's counting paragraph was restored, and REQ-RPT-039a's member list was fixed. Appendix J records the adoption. | Phase 2: open generated reports | The Phase 6 workspace parts are adopted but not applied; BW-6.0 applies them. The specification now describes the code after Phases 2 to 5. |
| 2026-12-16 | Phase 2 done: the release list and file routes, chunked release storage (migration 00053), the shared attachment writer and the drawer's report list with `Open` and `Download`. SU-14 drafted and adopted. | Phase 3 | Findings and deviations: (1) SU-3 named the manifest's `primary_path`, which is the source; SU-14 corrects it, and the code already served the rendered file. (2) The large-file test uses 64 MiB, not 200 MiB, because the test PostgreSQL data directory is a 1 GiB memory disk; holding the whole file would raise the heap about 100 MB, ten times the 10 MiB bound, so the bound still separates the two designs. (3) Core 01's §17.3 route row for the release list omits `invalid_list_query`, which base REQ-01-583 requires; the code follows REQ-01-583. Needs a one-line correction in a later unit. (4) `contracts/extensions/build/client-support.json` is authored, not generated; its major moved by hand. (5) The browser test proves the downloaded bytes through the server's digest check, which withholds the last byte on a mismatch, and by equality between `Open` and `Download`; the integration test compares bytes with the stored digest directly. (6) Reporting's browser workflow verification now accepts Playwright evidence. Mutation proof: removing the visibility check let an outsider read (200), and buffering the whole file raised the heap by 100 MB; both failed the integration row. |
| 2026-12-17 | Phase 3 done: Reporting detached from compositions with the R-6 step, the deck document and routes in Composition, migration 00054, contract major 3 and the boundary rule both ways. `make check` passes, 1,996 of 1,996 rows (run `20261217T060116Z-p35703`). | Phase 4 | Findings and deviations: (1) Removing the v4 release Job kind from the Jobs catalog broke Core 01's rule that every retained Job has a recognized definition; Reporting now supplies the retired definition as history only (`RetainedJobDefinitions`), with the retired contract's policy and digest, recognized but never selected, and the release readiness path reads it through the catalog. (2) R-6 golden check by a HEAD-versus-current probe: rendered files byte-identical, every other change a digest, size, Table 9-L version or a member R-6 removes (BW-3.2 row). (3) BR-3.2 said every problem is reported at once; adopted REQ-RC-170 says the first, with its path in `field`. The code follows the specification and BR-3.2 is corrected. (4) REQ-RC-040 requires `reporting_canonical_json_v1`. Composition may not import Reporting, so it uses the platform extension encoder, which orders keys by UTF-8 bytes and writes exact integers: 4,585 probe values (every control character, escapes, astral characters, integer bounds) encode byte-identically, deck member names are ASCII, and a pinned vector guards drift. When Core adopts a shared canonical JSON owner (REQ-RC-019c), both modules should move to it. (5) Composition's `source_contracts` verification lost its only row with the release tuple; it is removed until Phase 5 reads Evidence. (6) Migration 00054's Down recreated two preview tables in the opposite order, swapping two generated NOT NULL constraint names; fixed and proved by the probe (BW-3.5). The list index on `composition_id` has no `COLLATE "C"`: the column is `uuid`, whose order is already its byte order. (7) Phase 2 left two stale tests that its targeted rows did not run: the non-member concealment matrix lacked the two release routes, and the Extensions client-support test expected Reporting major 1. Both fixed; later phases add `app.server` and `module.extensions` rows to their targeted runs when routes or contract majors change. (8) The exit item "the server starts afterwards" is covered by every integration test, which starts a server on a database migrated through 00054, and by the pre-step release test, which proves readiness, recovery and file reads accept a real release recorded before the step. The probe database holds synthetic digests, so no server was started on it. |
| 2026-12-17 | Phase 4 done: the Evidence reader port, `preview_kind` in metadata, and the image functions with hostile-file tests. | Phase 5 | Findings: (1) Q9 and Q10 needed no decision: the adopted REQ-RC-123, REQ-01-465a and REQ-RC-125 already answer them. (2) Two image questions the adopted text leaves open, drafted as SU-15 in `report-builder-spec-drafts.md` for adoption: which pixel grid a crop uses when a JPEG carries an orientation tag (a browser applies it, the export cannot, so a cover would land elsewhere; SU-15 fixes the stored grid and has the builder draw without the tag), and a crop that misses the image (no Table 11-B reason; it fails as `render_failed` until SU-15 adds `crop_outside_image`). SU-15 also corrects the release list's route-table row, which omits `invalid_list_query` (the Phase 2 open item). (3) Phase 5 design choice: decks get their own stage request, owned by Report Composition, instead of moving Reporting's stage request to version 6. REQ-RPT-021a gives Report Composition how a deck is drawn and Reporting the renderer and sandbox, and Reporting's adopted text names its protocol v5; a separate request leaves generated reports and Reporting's text untouched, and the installed renderer accepts both. BW-5.4 changes accordingly. |
| 2026-12-17 | Phase 5 done: the slide kit, the renderer's deck stage, migration 00055, the export Job and its five routes. `make check` passed 2,009 of 2,011 rows. The two failures were lists written before the export Job existed: the Extensions adoption matrix and the web client's known Job result codes. Both now include it, and both rows pass, as do `make lint CHECK=types` and `CHECK=go`. All eight lints, three source checks, OpenTelemetry conformance and Composition's 21 rows passed before that. | Phase 6. The maintainer adopted SU-15 (C1 to C7) on 2026-12-17, recorded in Appendix J; the export now fails a crop that keeps no pixel as `crop_outside_image` instead of returning a server fault, and its image reason row passes | Exit results: the six shared decks export through the installed sandbox in both page modes with the expected pages (`TestCompositionExportInstalledSandbox_Integration`); every sandbox PDF page lines up with the live kit drawing best at 0,0, every 1 px shift matching worse, and so does every 160 by 144 px region with content (one region holding only a vertical line cannot measure a vertical shift and matches by eye); Reporting's Mermaid SVGs and Slidev PDFs are byte-identical to before; two exports of one document are byte-identical; Q12 in the sandbox, median of five: 25 slides 4.2 s and 60 slides 5.7 s, with 16 and 36 images; every Table 9-A construct is tried by name; a link on slide 7 fails the export naming slide 7, `flow7` and `href`. Decisions and findings: (a) the frozen input is an owner table row beside its Job, deleted by the finalizer, and a start sweeps inputs of ended Jobs; (b) the PDF is the only file, so there is no files table; (c) the export Job has its own worker kind, at Extensions' bound of eight attempts per process (first written as four, which no adopted text allowed); (d) the Job kind was missing from contract major 3 and is added; (e) four running exports per incident use `HoldIncidentJobCapacityTx`; (f) `export_id` is allocated at start; (g) REQ-RC-133's safety check is the `deckpdf` lexer, and the renderer refuses the same names before saving; (h) the kit draws no links; (i) deleting an export needs no active deck (REQ-RC-027); (j) progress jumps to the total at success; (k) render 10 min, Job 15 min, a timeout is `render_failed`; (l) server faults go back to the Jobs runner, never `render_failed`; (m) Core 01 listed `composition_export` as a resource kind that Jobs did not know, fixed in code; (n) one renderer installation through `Renderer.SandboxRuntime()`; (o) the test renderer answers deck requests; (p) Table 9-A names no constructs, so the 17 names the renderer gives are drafted as SU-15 C7, and the Go side now refuses any other name or a diagram refusal that names no diagram block; (q) the renderer imports the kit by relative path because Node strips no types under `node_modules`, and declares it as a dev dependency so the planner keys renderer tests on it (the planner follows only declared workspace dependencies); (r) Composition's tests may import the server package, like Reporting's, to replace the renderer; (s) the lockfile update moved two Slidev build packages to magic-string 1.4.5, with no output change; (t) Extensions' adoption matrix and the web client's Job result codes gain the export Job; (u) this file's exit item said generated reports would change for stage request v6, but v5 stays unchanged, and BW-5.6 named a files table: both corrected. The open item about the release list's `invalid_list_query` is closed by SU-15 C4. Open: a Gantt chart still depends on the drawing date for dates without a year and tasks without a start; Phase 7 should pin or refuse those forms. |
| 2026-12-17 | BW-6.10: the open deck reworked after the review's first comment into a PowerPoint-like layout (deck band, one ribbon row, thumbnail rail, slide filling the rest, two-line notes); menus carry every drag's keyboard path; thumbnails share drawings and image reads with the canvas; tests, catalog, goldens and the analyst guide updated; SU-21 drafted. | The maintainer reviews the reworked screen (SU-21 adopted the same day); then Phase 7 (SU-12 draft, BW-7.1). | Before and after images sent in the session. Nothing committed. |
| 2026-12-18 | Phase 7 done: the slide kit's flowchart reader and writer (BW-7.1), drawing editing on the canvas (BW-7.2), the Incident panel (BW-7.3), insert rules including boxes and numbered arrows (BW-7.4), and the text and record-ID query predicates (BW-7.5). SU-12 and SU-22 adopted 2026-12-17. All five exit checks met (§12 row 7 Exit). Found and fixed while closing: the add-box label field took focus before its box was drawn; REQ-RC-141's rule to drop the hand placement of a box the text no longer holds was not built; arrow controls covered arrow labels; Incident panel results were cut to a few characters; catalog titles must be ASCII-sorted; four constants exported for nothing failed Fallow; 19 web files lacked source ownership rows (seven from Phase 6). | The maintainer reviews the builder (the Phase 6 review row stays open) and says whether Phase 8 starts; Phase 8 starts by drafting SU-23 for adoption. | Nothing committed. Open items carried: the host text predicate's correlated FQDN subquery; labels with HTML named references are refused by the reader; a reported ELK failure on an arrow to its own group was later investigated without reproduction (follow-on G-3). |
| 2026-12-18 | BW-8.0 done: the three SU-23 document members in every reader, slide-kit dimming, the image-to-file binding with `file_changed`, and migration 00056 (§12 row 8 BW-8.0). | BW-8.1: drafted maps from selected events, `Arrowhead at the start`. | Nothing committed. |
| 2026-12-18 | BW-8.1 done: drafted event maps from the Incident panel and the start arrowhead (§12 row 8 BW-8.1); analyst guide and drawer README updated. | BW-8.2: Step menu, multi-selection in drawing editing, Dim and `Copy slide and dim the rest`. | Nothing committed. |
| 2026-12-18 | BW-8.2 done: Step and Dim for blocks and drawing selections, multi-selection in drawing editing, `Copy slide and dim the rest`, step numbers, the kit's `name_arrows` (§12 row 8 BW-8.2); analyst guide and editor README updated. | BW-8.3: change checks at deck open with `Update` and `Keep mine`; `Use the new file`. | Nothing committed. |
| 2026-12-18 | BW-8.3 done: change checks when a deck opens with `Update` and `Keep mine`, markers on blocks and thumbnails, `Use the new file`, RC-FIX-120 and RC-FIX-121 browser fixtures (§12 row 8 BW-8.3); SU-24 drafted; analyst guide, deck, editor and services READMEs updated. | BW-8.4: highlights, arrows, labels and covers drawn on the canvas with keyboard paths and their Step and Color. | Nothing committed. SU-24 awaits adoption. |
| 2026-12-18 | BW-8.4 done: image marks and covers drawn and edited on the canvas by pointer and keyboard with Color and Step, the covered-pixel test through the screen, and the step control's `Start` naming (§12 row 8 BW-8.4); analyst guide and editor README updated. | Phase 8 exit: RC-FIX-119 to RC-FIX-123, Present against the per-step PDF, goldens. | Nothing committed. |
| 2026-12-18 | SU-24 adopted ("Adopt SU-24"): Report Composition 2.3.1 REQ-RC-106 and §1, Design 0.10.1 §13.2 changed-record paragraph and version history; recorded in Appendix J (§J.1 paragraph, §J.2 row, SU-23 row amended). | Phase 8 exit: RC-FIX-119 to RC-FIX-123, Present against the per-step PDF, goldens. | Nothing committed. The builder already behaved as SU-24 says; no code changed. |
| 2026-12-18 | Phase 8 exit done (§12 rows 8 Exit and 8 Extra help): RC-FIX-122 `Present` against the per-step PDF and the covered-pixel browser rows, the image-marks visual capture and golden refresh with two passes, Reporting's renderer rows and the check chain; two BW-8.4 bugs found by the visual check fixed (focus requests honoured once; last pixels kept under new covers while they are read, replacing `withRedrawnPictures`; part moves relative to the image as it is). View and editor READMEs updated. | Phase 9: validation and handoff. | Nothing committed. The Phase 6 maintainer review row is still open. |
| 2026-12-18 | Phase 9 done (§12 row 9 Handoff). SU-25 and SU-26 adopted and built: export images bounded at 20 million pixels for 16-bit samples, one export attempt per process, and new exports refused while an incident's stored PDFs hold 5 GiB. F-34 to F-37 fixed. Final `make check` (2,069 of 2,069) and `release-check` (7 of 7) passed on the same tree. | The maintainer's review of the builder (row 6 Review); F-33 as a task of its own; commit when the maintainer asks. | Nothing committed. F-36 and F-37 predate this effort: the benchmark-claim checker since Revisions iteration 3, and a race in the package's PostgreSQL health check. Both were fixed here on the maintainer's answer "Fix both, rerun (Recommended)". |
| 2026-12-18 | F-33 done: the diagram frame's response headers are authored once in `apps/web/vite.config.ts` and emitted beside the frame; the preview server and the Go server send exactly the emitted file's headers, and the Go server refuses a build whose frame lacks them. New browser test against both servers; second Go test for the refusals. | The maintainer's review of the builder (row 6 Review); commit when the maintainer asks. | Checks: frame browser row (both tests) and the HTTP runtime slice (15 of 15) pass; two mutation runs each failed the new browser test at the changed server; lints `go`, `backend-boundary`, `types`, `frontend`, `frontend-boundary`, `protocol`, source checks `generated` and `catalog`, and OpenTelemetry conformance pass. `make check` and `release-check` were not rerun: the change touches one Go handler, the web build's emitted files and two test files, all covered by the rows above. Nothing committed. |
| 2026-12-18 | Audit of the uncommitted work: five findings fixed as F-38 to F-42 (downloads hold no connection and cut off stalled clients; progressive JPEGs bounded by samples; full-text rows split and folded as the query does; tab file URLs revoked after 60 s; opening a file bounds each wait, not the whole read). The new code-point test found x/text's Cherokee fold defect, now corrected in `fieldnorm.FoldCase` for every Go fold; a mutation run found the Composition download no longer closed its body, now owned by `WriteAttachment`. Checks: lints `go`, `backend-boundary`, `types`, `frontend`, `frontend-boundary`; `source-check` `catalog` and `generated`; `make generate`; rows for all three download routes, the builder image, reader and export panel rows, `platform.viewquery`, the projections substrate and compiled-surface rows and the workbook text predicates row; four mutation runs (held transaction on each download route, `lower()` for `casefold`) each failed their tests. No `make check` rerun. | SU-27 adopted 2026-12-18 (Report Composition 2.5.0, Appendix J §J.1 and §J.2); the analyst guide's limits table names the progressive JPEG bound. At the audit, retained-artifact and Imports committed-source downloads streamed inside their snapshot. Prefix and equality used `lower()` and text sorts used raw values (follow-on G-7). The maintainer's review of the builder (row 6 Review) is still open. |
| 2026-12-18 | Adopted FU-1 through FU-3 and completed G-1 through G-8. [Follow-on ledger](report-builder-follow-on-remediation-tracker.md#142-work-log) records the probes, checks and migration decisions. | Maintainer review of the builder remains separate. | Keep both layouts. No new refusal, golden refresh or saved-view migration was needed. |
